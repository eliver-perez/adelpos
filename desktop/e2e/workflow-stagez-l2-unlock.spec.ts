import { randomBytes } from 'node:crypto';
import { expect, test } from '@playwright/test';
import { installDriver, serverClockAvailable, setServerClockOffset } from './native-driver';
import {
  admin,
  call,
  dismissNotices,
  lightTheme,
  login,
  openLicense,
  otherTerminal,
  sharedServerURL,
  shot,
} from './license-flow';
import { notice } from './notices';
import { topBar } from './navigation';

// Etapa L2, Fase B (especificación §2.1 y §7; contrato de licencias §9.3), con Go y PostgreSQL reales: «Importar archivo
// de desbloqueo». El archivo .unlock lo firma `license-test unlock` con las llaves de prueba de vectors.json para la
// identidad y la licencia vigente del Go temporal (nunca un servidor de licencias real); el diálogo nativo lo simula
// native-driver.ts (license_import_unlock_file), que lo envía a POST license/time-unlock como Rust.
//
// El reloj del Go temporal solo va hacia atrás (un salto al futuro detendría las especificaciones siguientes, como en
// workflow-stagez-l2-clock): con el reloj 3 horas atrás, la última actividad (la hora real) queda «adelantada» y el
// sistema se detiene. El desbloqueo se emite 3 horas atrás, a la hora de ese reloj: al aceptarlo, la última actividad
// baja a su emisión y el sistema se desbloquea sin mover el reloj. Al terminar, el reloj vuelve a la hora real.
//
// 1. La pantalla de la fecha y hora: el paso 3 dice «comunícate con soporte», que soporte envía un archivo de
//    desbloqueo y que primero se corrige la fecha y hora; con el botón «Importar archivo de desbloqueo».
// 2. Un archivo emitido a la hora real (después del reloj de la computadora): «primero corrige la fecha y hora…», sin
//    cambiar nada.
// 3. Un archivo de otra computadora: su propio texto.
// 4. El válido: se desbloquea.
// 5. Configuración › Licencia, en la computadora principal: el mismo archivo otra vez se rechaza («ya se usó»).

type Me = { license: { clock: { blocked: boolean; last_activity_time: string | null } } };

test('«Importar archivo de desbloqueo» desbloquea la fecha y hora una sola vez', async ({
  page,
}, testInfo) => {
  test.skip(!serverClockAvailable(), 'Sin el reloj simulado del Go temporal.');
  test.setTimeout(240000);
  await page.setViewportSize({ width: 1280, height: 900 });
  const driver = await installDriver(page);
  await call(driver, 'POST', 'auth/login', admin);
  await lightTheme(driver);
  const suffix = randomBytes(3).toString('hex');
  const control = await otherTerminal(
    driver,
    sharedServerURL,
    `Administración desbloqueo L2 ${suffix}`,
  );
  await call(driver, 'POST', 'auth/logout');
  const screenTitle = page.getByRole('heading', {
    name: 'Sistema detenido por la fecha y hora de la computadora',
    level: 1,
  });
  const how = page.getByRole('group', { name: 'Cómo resolverlo' });
  const unlockGroup = how.getByRole('group', { name: 'Archivo de desbloqueo' });
  const importButton = unlockGroup.getByRole('button', { name: 'Importar archivo de desbloqueo' });
  const blocked = async () =>
    ((await control.expectOK('GET', 'auth/me')) as Me).license.clock.blocked;
  const lastActivity = async () =>
    ((await control.expectOK('GET', 'auth/me')) as Me).license.clock.last_activity_time;

  try {
    await login(page, admin.username, admin.password);
    await expect(topBar(page)).toBeVisible();

    // 1. El reloj 3 horas atrás: la pantalla se abre sola, con el paso 3 y su botón.
    setServerClockOffset('-3h');
    await expect(screenTitle).toBeVisible({ timeout: 30000 });
    const steps = how.locator('ol.clock-steps > li');
    await expect(steps).toHaveCount(3);
    await expect(steps.nth(2)).toContainText(
      'Si la hora de la computadora es correcta y el problema sigue, comunícate con soporte.',
    );
    await expect(steps.nth(2)).toContainText(
      'Soporte te enviará un archivo de desbloqueo. Primero corrige la fecha y hora de la computadora; después importa el archivo.',
    );
    await expect(importButton).toBeVisible();
    await shot(page, testInfo, 'desbloqueo-l2-pantalla-de-la-hora');
    const blockedAt = await lastActivity();
    expect(blockedAt).not.toBeNull();

    // 2. Emitido a la hora real, después del reloj de la computadora: primero se corrige la hora.
    const early = driver.license.issueUnlock();
    driver.license.nextUnlockFile(driver.license.writeFile('anticipado.unlock', early.text));
    await importButton.click();
    await expect(unlockGroup.getByRole('alert')).toHaveText(
      'Primero corrige la fecha y hora de la computadora y después importa el archivo de desbloqueo: la hora de la computadora es anterior a la fecha en que se emitió.',
      { timeout: 30000 },
    );
    await expect(screenTitle).toBeVisible();
    expect(await lastActivity()).toBe(blockedAt);
    await shot(page, testInfo, 'desbloqueo-l2-antes-de-corregir-la-hora');

    // 3. De otra computadora.
    const other = driver.license.issueUnlock([
      '--case',
      'other-installation',
      '--issued-at',
      '-3h',
    ]);
    driver.license.nextUnlockFile(driver.license.writeFile('otra.unlock', other.text));
    await importButton.click();
    await expect(unlockGroup.getByRole('alert')).toHaveText(
      'El archivo de desbloqueo es de otra computadora y no se aplicó. Pide a soporte uno para esta computadora.',
      { timeout: 30000 },
    );
    expect(await blocked()).toBe(true);

    // 4. El válido, emitido a la hora del reloj de la computadora: se desbloquea.
    const valid = driver.license.issueUnlock(['--issued-at', '-3h']);
    const validPath = driver.license.writeFile('desbloqueo.unlock', valid.text);
    driver.license.nextUnlockFile(validPath);
    await importButton.click();
    await expect(
      notice(page, 'Se aplicó el archivo de desbloqueo: el sistema ya funciona con normalidad.'),
    ).toBeVisible({ timeout: 30000 });
    await expect(
      page.getByRole('heading', { name: 'La fecha y hora de la computadora es correcta' }),
    ).toBeVisible({ timeout: 30000 });
    expect(await blocked()).toBe(false);
    expect(new Date((await lastActivity()) ?? '').getTime()).toBeLessThan(
      new Date(blockedAt ?? '').getTime(),
    );

    // 5. Configuración › Licencia (computadora principal): el mismo archivo otra vez ya no vale.
    await openLicense(page);
    const section = page.getByRole('region', { name: 'Desbloqueo de la fecha y hora' });
    await expect(section).toContainText('Cada archivo sirve una sola vez');
    driver.license.nextUnlockFile(validPath);
    await section.getByRole('button', { name: 'Importar archivo de desbloqueo' }).click();
    await expect(section.getByRole('alert')).toHaveText(
      'Este archivo de desbloqueo ya se usó en esta computadora: cada archivo sirve una sola vez. Si el sistema sigue detenido, pide uno nuevo a soporte.',
      { timeout: 30000 },
    );
    await dismissNotices(page);
    await shot(page, testInfo, 'desbloqueo-l2-configuracion-licencia-ya-usado');
    // La auditoría tiene el desbloqueo aplicado y los rechazos, con su motivo.
    const audit = (await control.expectOK('GET', 'audit?action=license.time_unlock_rejected')) as {
      items?: { after_state?: { reason?: string } }[];
    };
    const reasons = (audit.items ?? []).map((item) => item.after_state?.reason);
    expect(reasons).toEqual(
      expect.arrayContaining(['not_yet_valid', 'other_installation', 'used']),
    );
    const applied = (await control.expectOK('GET', 'audit?action=license.time_unlocked')) as {
      items?: { success?: boolean; after_state?: { unlock_id?: string } }[];
    };
    expect(
      (applied.items ?? []).some(
        (item) => item.success === true && item.after_state?.unlock_id === valid.unlockID,
      ),
    ).toBe(true);
  } finally {
    setServerClockOffset('');
    // Go vuelve a leer el reloj simulado cada segundo: la especificación siguiente empieza sin el bloqueo.
    await expect.poll(blocked, { timeout: 15000 }).toBe(false);
  }
});
