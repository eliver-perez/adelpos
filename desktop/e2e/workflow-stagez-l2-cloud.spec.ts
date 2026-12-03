import { randomBytes } from 'node:crypto';
import { expect, test } from '@playwright/test';
import type { Page } from '@playwright/test';
import {
  acceptanceTimezone,
  installDriver,
  licenseServerControl,
  simulatedLicenseServer,
} from './native-driver';
import {
  admin,
  call,
  dismissNotices,
  lightTheme,
  login,
  openLicense,
  otherTerminal,
  restoreTestLicense,
  sharedServerURL,
  shot,
} from './license-flow';
import type { ControlTerminal } from './license-flow';
import { topBar } from './navigation';

// Etapa L2, Fase E (§5 y §7 de la especificación; textos de L2-D3), con Go y PostgreSQL reales: la línea «Reportes en
// línea» de Configuración › Licencia. La función cloud la firma `license-test issue` (licencias 1.1 con --cloud, de la
// Fase A, con las llaves de vectors.json) y se instala con POST license/import desde otra terminal de administración,
// sin tocar la sesión de la página; nunca se llama a un servidor de licencias real. Al terminar queda la licencia de las
// demás especificaciones (restoreTestLicense), también si la prueba falla.
//
// 1. Por plan: «Incluido en el plan».
// 2. Agregado vigente: «Agregado activo hasta el <until>», con la fecha completa como el resto de la pantalla.
// 3. Agregado en su tolerancia: la fecha es el fin de la tolerancia.
// 4. Sin la función, o con la licencia vencida: «No incluido».
// 5. Con el servidor de licencias simulado: el panel agrega el agregado (/_prueba/nube) y «Buscar actualización» lo trae;
//    el panel lo quita y vuelve «No incluido».

// La fecha que muestra la pantalla para ese instante (licenseDate de services/license.ts), en el navegador de la prueba.
function screenDate(page: Page, instant: string) {
  return page.evaluate(
    ([value, timezone]) =>
      new Intl.DateTimeFormat('es-MX', {
        dateStyle: 'long',
        timeStyle: 'short',
        timeZone: timezone,
      }).format(new Date(value)),
    [instant, acceptanceTimezone] as const,
  );
}

// license.cloud de license/status, leído por la terminal de administración.
async function cloudOf(control: ControlTerminal) {
  const status = (await control.expectOK('GET', 'license/status')) as {
    license: {
      cloud: {
        active: boolean;
        source: string | null;
        until: string | null;
        grace_ends_at: string | null;
      };
    };
  };
  return status.license.cloud;
}

test('Configuración › Licencia: «Reportes en línea» por plan, como agregado, en su tolerancia y no incluido', async ({
  page,
}, testInfo) => {
  test.setTimeout(240000);
  await page.setViewportSize({ width: 1280, height: 900 });
  const driver = await installDriver(page);
  await call(driver, 'POST', 'auth/login', admin);
  await lightTheme(driver);
  const suffix = randomBytes(3).toString('hex');
  const control = await otherTerminal(driver, sharedServerURL, `Administración nube ${suffix}`);
  const identity = driver.license.identity;
  const install = (args: string[]) =>
    control.installLicense(identity, [
      ...args,
      '--plan',
      'premium',
      '--licensee',
      'Restaurante de aceptación',
    ]);
  await call(driver, 'POST', 'auth/logout');

  const line = page
    .locator('.license-facts > div')
    .filter({ has: page.locator('dt', { hasText: /^Reportes en línea$/ }) })
    .locator('dd');

  try {
    // 1. Por plan (una suscripción con la función incluida).
    await install(['--type', 'subscription', '--expires-at', '30d', '--cloud', 'plan']);
    await login(page, admin.username, admin.password);
    await expect(topBar(page)).toBeVisible();
    await openLicense(page);
    await expect(line).toHaveText('Incluido en el plan');
    await dismissNotices(page);
    await shot(page, testInfo, 'reportes-en-linea-plan');

    // 2. Agregado vigente en una perpetua: la fecha de su until. La página se entera sola (license.changed).
    await install(['--type', 'perpetual', '--cloud', 'addon', '--cloud-until', '20d']);
    let cloud = await cloudOf(control);
    expect(cloud.active && cloud.source === 'addon' && cloud.until).toBeTruthy();
    await expect(line).toHaveText(
      `Agregado activo hasta el ${await screenDate(page, cloud.until!)}`,
      {
        timeout: 15000,
      },
    );
    await shot(page, testInfo, 'reportes-en-linea-agregado');

    // 3. El agregado pasó su until hace 2 días y tiene 5 de tolerancia: la fecha es el fin de la tolerancia.
    await install([
      '--type',
      'perpetual',
      '--cloud',
      'addon',
      '--cloud-until',
      '-2d',
      '--cloud-grace-days',
      '5',
    ]);
    cloud = await cloudOf(control);
    expect(cloud.active && cloud.grace_ends_at).toBeTruthy();
    await expect(line).toHaveText(
      `Agregado activo hasta el ${await screenDate(page, cloud.grace_ends_at!)}`,
      { timeout: 15000 },
    );

    // 4. Sin la función: «No incluido»; igual con la licencia vencida aunque la firmó por plan.
    await install(['--type', 'perpetual']);
    await expect(line).toHaveText('No incluido', { timeout: 15000 });
    await shot(page, testInfo, 'reportes-en-linea-no-incluido');
    await install(['--type', 'subscription', '--expires-at', '-6d', '--cloud', 'plan']);
    await expect(page.locator('.license-state')).toContainText('Vencida', { timeout: 15000 });
    await expect(line).toHaveText('No incluido');

    // 5. Con el servidor de licencias simulado: un cambio en el panel llega con «Buscar actualización».
    if (simulatedLicenseServer()) {
      const alphabet = '23456789ABCDEFGHJKMNPQRSTUVWXYZ';
      const group = () =>
        Array.from(randomBytes(4), (byte) => alphabet[byte % alphabet.length]).join('');
      const licenseKey = `PRP-${group()}-${group()}-${group()}`;
      await control.expectOK('POST', 'license/activate', { license_key: licenseKey });
      await expect(page.locator('.license-state')).toContainText('Vigente', { timeout: 15000 });
      await expect(line).toHaveText('No incluido');
      const search = page.getByRole('button', { name: /Buscar actualización/ });
      expect(
        (await licenseServerControl('/_prueba/nube', { license_key: licenseKey, origen: 'addon' }))
          .status,
      ).toBe(200);
      await search.click();
      // La consulta es en línea: la respuesta tarda un poco.
      await expect(
        page.getByText('Licencia consultada: tiene la información más reciente.'),
      ).toBeVisible({
        timeout: 30000,
      });
      cloud = await cloudOf(control);
      expect(cloud.active && cloud.until).toBeTruthy();
      await expect(line).toHaveText(
        `Agregado activo hasta el ${await screenDate(page, cloud.until!)}`,
        {
          timeout: 15000,
        },
      );
      // El panel lo quita.
      expect(
        (await licenseServerControl('/_prueba/nube', { license_key: licenseKey })).status,
      ).toBe(200);
      await search.click();
      await expect(line).toHaveText('No incluido', { timeout: 15000 });
    } else {
      testInfo.annotations.push({
        type: 'omitido',
        description:
          'Sin el servidor de licencias simulado: «Buscar actualización» no se probó aquí.',
      });
    }
  } finally {
    await restoreTestLicense(control, identity);
  }
});
