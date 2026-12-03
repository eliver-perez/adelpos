import { randomBytes } from 'node:crypto';
import { expect, test } from '@playwright/test';
import {
  defaultTestLicense,
  installDriver,
  licenseServerControl,
  serverClockAvailable,
  setServerClockOffset,
  simulatedLicenseServer,
} from './native-driver';
import {
  admin,
  call,
  lightTheme,
  login,
  otherTerminal,
  restoreTestLicense,
  sharedServerURL,
  shot,
} from './license-flow';
import { notice } from './notices';
import { topBar } from './navigation';

// Etapa L2, Fase C (especificación §3 y §7; decisiones L2-D1 y D-9), con Go y PostgreSQL reales y el servidor de
// licencias simulado: «Comprobar la hora con internet» solo compara y avisa. La hora de internet es el server_time del
// desafío (contrato 1.1, §8.1; de un servidor 1.0, su expires_at menos 5 minutos), que es solo orientativo: nunca sube
// ni baja la última hora confiable ni quita el bloqueo. La hora de la computadora principal se mueve con el reloj
// simulado del Go temporal (ADEL_TEST_CLOCK_FILE) y la de «internet» con el server_time del desafío del simulador
// (/_prueba/hora-desafio de la Fase A), que no mueve la hora de sus licencias ni de sus demás respuestas: nunca se
// cambia la hora de la Mac ni se llama a un servidor de licencias real.
//
// El reloj del Go temporal solo va hacia atrás: un salto al futuro subiría la última actividad del Go compartido y
// detendría las especificaciones siguientes. Por lo mismo no se activa en línea con el simulador ni se adelanta su hora:
// una consulta de actualización aceptada sí sube la última actividad con su server_time (L2-D1). La licencia de prueba
// se instala con su emisión un día atrás, para que la hora de internet atrasada pase el piso firmado de la §6.3. Al
// terminar, los relojes vuelven a la hora real y queda la licencia de las demás especificaciones, también si la prueba
// falla.
//
// 1. Con el reloj 3 horas atrás y un desafío sin server_time (un servidor 1.0: su expires_at menos 5 minutos, la hora
//    real): no coincide, dice a qué hora corregir el reloj y la última actividad no cambia.
// 2. El server_time del desafío 5 horas adelante: no coincide (otra hora), y la última actividad no sube.
// 3. El server_time del desafío 3 horas atrás, igual que el reloj (el simulador sigue con la hora real: solo coincide si
//    se lee el server_time): coincide, pero sigue detenido. Dice que hace falta un archivo de desbloqueo de soporte, y
//    la última actividad no baja.
// 4. Corregir el reloj quita el bloqueo solo: ninguna hora de internet subió la última actividad.

const unlockNeededText =
  'La hora de esta computadora es correcta: coincide con la de internet. El sistema sigue detenido porque la última actividad quedó registrada con una fecha adelantada. Para quitar el bloqueo hace falta un archivo de desbloqueo de soporte: comunícate con soporte.';

type Me = { license: { clock: { blocked: boolean; last_activity_time: string | null } } };

test('«Comprobar la hora con internet» solo compara y avisa, sin cambiar la última actividad', async ({
  page,
}, testInfo) => {
  test.skip(
    !serverClockAvailable() || !simulatedLicenseServer(),
    'Sin el reloj simulado del Go temporal ni el servidor de licencias simulado.',
  );
  test.setTimeout(240000);
  await page.setViewportSize({ width: 1280, height: 900 });
  const driver = await installDriver(page);
  await call(driver, 'POST', 'auth/login', admin);
  await lightTheme(driver);
  const suffix = randomBytes(3).toString('hex');
  const control = await otherTerminal(driver, sharedServerURL, `Administración hora L2 ${suffix}`);
  const identity = driver.license.identity;
  await call(driver, 'POST', 'auth/logout');
  const screenTitle = page.getByRole('heading', {
    name: 'Sistema detenido por la fecha y hora de la computadora',
    level: 1,
  });
  const how = page.getByRole('group', { name: 'Cómo resolverlo' });
  const check = how.getByRole('button', { name: /Comprobar la hora con internet/ });
  const lastActivity = async () =>
    ((await control.expectOK('GET', 'auth/me')) as Me).license.clock.last_activity_time;

  try {
    await control.installLicense(identity, [...defaultTestLicense, '--issued-at', '-1d']);
    await login(page, admin.username, admin.password);
    await expect(topBar(page)).toBeVisible();

    // 1. El reloj 3 horas atrás y un servidor 1.0 con la hora real: no coincide y dice a qué hora corregirlo.
    expect((await licenseServerControl('/_prueba/hora-desafio', { omitir: true })).status).toBe(
      200,
    );
    setServerClockOffset('-3h');
    await expect(screenTitle).toBeVisible({ timeout: 30000 });
    const blockedAt = await lastActivity();
    expect(blockedAt).not.toBeNull();
    await check.click();
    await expect(how.getByRole('alert')).toHaveText(
      /^La fecha y hora de esta computadora no coinciden con la de internet\. Corrígela a \S+ \d{1,2} \S+ \d{4}, \d{2}:\d{2} y vuelve a comprobar\.$/,
      { timeout: 60000 },
    );
    expect(await lastActivity()).toBe(blockedAt);
    const realTimeText = (await how.getByRole('alert').textContent()) ?? '';
    await shot(page, testInfo, 'hora-l2-no-coincide');

    // 2. El server_time del desafío 5 horas adelante: tampoco coincide (pide corregir el reloj a otra hora), y no sube la
    // última actividad (L2-D1).
    expect((await licenseServerControl('/_prueba/hora-desafio', { desfase: '5h' })).status).toBe(
      200,
    );
    await check.click();
    await expect(how.getByRole('alert')).not.toHaveText(realTimeText, { timeout: 60000 });
    await expect(how.getByRole('alert')).toContainText('no coinciden con la de internet', {
      timeout: 60000,
    });
    expect(await lastActivity()).toBe(blockedAt);

    // 3. El server_time del desafío con la misma hora que el reloj: coincide, pero la última actividad quedó adelante.
    // Solo avisa que hace falta un archivo de desbloqueo de soporte; nada cambia y la pantalla sigue.
    expect((await licenseServerControl('/_prueba/hora-desafio', { desfase: '-3h' })).status).toBe(
      200,
    );
    await check.click();
    await expect(how.getByRole('alert')).toHaveText(unlockNeededText, { timeout: 60000 });
    await expect(screenTitle).toBeVisible();
    await expect(notice(page, /se desbloqueó/)).toHaveCount(0);
    expect(await lastActivity()).toBe(blockedAt);
    const me = (await control.expectOK('GET', 'auth/me')) as Me;
    expect(me.license.clock.blocked).toBe(true);
    await shot(page, testInfo, 'hora-l2-hace-falta-desbloqueo');

    // 4. Corregir el reloj quita el bloqueo solo: ninguna hora de internet subió la última actividad.
    setServerClockOffset('');
    await licenseServerControl('/_prueba/hora-desafio', {});
    await expect(
      page.getByRole('heading', { name: 'La fecha y hora de la computadora es correcta' }),
    ).toBeVisible({ timeout: 30000 });
  } finally {
    setServerClockOffset('');
    await licenseServerControl('/_prueba/hora-desafio', {});
    await licenseServerControl('/_prueba/hora', { desfase: '0s' });
    await restoreTestLicense(control, identity);
    // Go vuelve a leer el reloj simulado cada segundo: la especificación siguiente empieza sin el bloqueo.
    await expect
      .poll(async () => ((await control.expectOK('GET', 'auth/me')) as Me).license.clock.blocked, {
        timeout: 15000,
      })
      .toBe(false);
  }
});
