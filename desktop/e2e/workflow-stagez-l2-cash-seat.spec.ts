import { randomBytes, randomUUID } from 'node:crypto';
import { expect, test } from '@playwright/test';
import { installDriver } from './native-driver';
import {
  admin,
  call,
  captureTakeaway,
  enrollTerminal,
  lightTheme,
  login,
  otherTerminal,
  restoreTestLicense,
  seatUsage,
  sharedServerURL,
  shot,
  simpleProduct,
  terminalPage,
} from './license-flow';
import { openSection, topBar } from './navigation';

// Etapa L2, Fase D (L2-D2; §7 del contrato de licencias v1.1.1 y prueba n.º 23 de su guía de integración), con Go y
// PostgreSQL reales: una terminal que cobra sobre el turno de su caja ocupa su propio cupo de caja, aunque el turno lo
// haya abierto otra terminal de la misma caja física. La licencia de prueba la firma license-test (POST license/import
// desde otra terminal de administración) con todas sus cajas en uso. Al terminar queda la licencia de las demás
// especificaciones y el turno de la prueba cerrado, también si la prueba falla.
//
// 1. La barra (con su página) captura un pedido para llevar y lo envía antes de que haya turno en su caja.
// 2. Otra terminal de la misma caja abre el turno (ocupa una caja) y la licencia queda sin cajas libres.
// 3. La barra intenta cobrar: «No hay cupo de caja libre (N de N en uso): cada terminal que trabaja como caja ocupa
//    uno…», y no se registra nada. Con una caja más en la licencia, el mismo cobro se registra.

test('caja por terminal: cobrar en otra terminal del mismo turno pide su propio cupo de caja', async ({
  page,
  browser,
}, testInfo) => {
  test.setTimeout(300000);
  await page.setViewportSize({ width: 1280, height: 900 });
  const driver = await installDriver(page);
  await call(driver, 'POST', 'auth/login', admin);
  await lightTheme(driver);
  const suffix = randomBytes(3).toString('hex');
  const item = await simpleProduct(driver, `Agua caja ${suffix}`, `AGUA-CAJA-${suffix}`);
  const register = (await call(driver, 'POST', 'registers', {
    name: `Caja L2 ${suffix}`,
    description: '',
    active: true,
  })) as { id: string };
  const control = await otherTerminal(driver, sharedServerURL, `Administración cajas ${suffix}`);
  const holderName = `Caja que abre el turno ${suffix}`;
  const holder = await otherTerminal(driver, sharedServerURL, holderName);
  const barName = `Barra que cobra ${suffix}`;
  const barCredentials = await enrollTerminal(driver, sharedServerURL, barName);
  // Las dos terminales en la misma caja física.
  await call(driver, 'PATCH', `devices/${holder.id}`, {
    name: holderName,
    register_id: register.id,
    keyboard_mode: 'disabled',
  });
  await call(driver, 'PATCH', `devices/${barCredentials.device_id}`, {
    name: barName,
    register_id: register.id,
    keyboard_mode: 'disabled',
  });
  const identity = driver.license.identity;
  await call(driver, 'POST', 'auth/logout');
  const bar = await terminalPage(browser, barCredentials, { main: false });
  let shiftID = '';

  try {
    // 1. La barra captura y envía el pedido sin turno en su caja (ocupa un comandero).
    await login(bar.page, admin.username, admin.password);
    await expect(topBar(bar.page)).toBeVisible();
    await openSection(bar.page, 'Para llevar');
    await captureTakeaway(bar.page, item);
    const bill = bar.page.getByRole('complementary', { name: 'Cuenta actual' });
    await expect(bill.locator('.capture-sync-status')).toHaveText('Guardado', { timeout: 15000 });
    await bill.getByRole('button', { name: /^Enviar a cocina · 1/ }).click();
    const collect = bill.getByRole('button', { name: /^Cobrar · \$/ });
    await expect(collect).toBeEnabled({ timeout: 15000 });

    // 2. La otra terminal de la caja abre el turno y ocupa una caja; la licencia queda sin cajas libres.
    const current = (await holder.expectOK('GET', 'payments/shifts/current')) as {
      usd_cash?: boolean;
    };
    const opening: Record<string, unknown> = { operation_id: randomUUID(), opening_float: '0' };
    if (current.usd_cash) {
      opening.usd_rate = '18.50';
      opening.confirm_rate_difference = true;
    }
    shiftID = ((await holder.expectOK('POST', 'payments/shifts', opening)) as { id: string }).id;
    const cash = (await seatUsage(control)).cash_registers.in_use;
    const license = (cashRegisters: number) => [
      '--type',
      'perpetual',
      '--plan',
      'premium',
      '--cash-registers',
      String(cashRegisters),
      '--order-takers',
      '20',
      '--kitchen-displays',
      '20',
      '--licensee',
      'Restaurante de aceptación',
    ];
    await control.installLicense(identity, license(cash));

    // 3. La barra cobra sobre el turno compartido: sin su propio cupo de caja, no se registra nada.
    await collect.click();
    await bar.page
      .getByRole('group', { name: 'Métodos de pago disponibles' })
      .getByRole('button', { name: 'Efectivo', exact: true })
      .click();
    const registerPayment = bar.page.locator('.checkout-register');
    await expect(registerPayment).toHaveText(/Registrar \$[\d.,]+ · Efectivo/);
    await registerPayment.click();
    const noCash = `No hay cupo de caja libre (${cash} de ${cash} en uso): cada terminal que trabaja como caja ocupa uno. Usa una terminal que ya sea caja o cierra un turno de caja.`;
    // El cobro rechazado se avisa en la pila de avisos (el mismo texto que arma license.ts por el código).
    await expect(
      bar.page.locator('[data-sonner-toast]').filter({ hasText: noCash }).first(),
    ).toBeVisible({ timeout: 15000 });
    await shot(bar.page, testInfo, 'cupo-caja-al-cobrar');
    expect((await seatUsage(control)).cash_registers.in_use).toBe(cash);
    await expect(bar.page.getByText(/^Pago registrado:/)).toHaveCount(0);

    // Con una caja más en la licencia, el mismo cobro se registra y la barra ocupa su caja.
    await control.installLicense(identity, license(cash + 1));
    await registerPayment.click();
    await expect(bar.page.getByText(/^Pago registrado: \$[\d.,]+ con Efectivo/)).toBeVisible({
      timeout: 15000,
    });
    expect((await seatUsage(control)).cash_registers.in_use).toBe(cash + 1);
  } finally {
    await restoreTestLicense(control, identity);
    // La base es la compartida: el turno de la prueba se cierra (libera sus dos cajas).
    if (shiftID) {
      const route = `payments/shifts/${shiftID}`;
      await holder.request('POST', `${route}/closing`, { operation_id: randomUUID() });
      const closing = (await holder.request('GET', `${route}/closing`)).body as {
        count?: { revision?: number };
      };
      await holder.request('PUT', `${route}/closing/count`, {
        operation_id: randomUUID(),
        revision: closing.count?.revision,
        lines: [],
        extra_mxn: '20',
        extra_note: 'Conteo de la prueba de cajas',
        notes: '',
      });
      const counted = (await holder.request('GET', `${route}/closing`)).body as {
        count?: { revision?: number };
      };
      await holder.request('POST', `${route}/closing/confirm`, {
        operation_id: randomUUID(),
        count_revision: counted.count?.revision,
      });
    }
    await holder.request('POST', 'auth/logout');
    await control.request('POST', 'auth/logout');
    await bar.driver.request('POST', 'auth/logout');
    await bar.context.close();
  }
});
