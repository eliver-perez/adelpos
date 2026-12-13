import { randomBytes } from 'node:crypto';
import { expect, test } from '@playwright/test';
import type { Locator, Page, TestInfo } from '@playwright/test';
import { defaultTestLicense, installDriver } from './native-driver';
import {
  LocalCloud,
  cloudShot,
  failureShot,
  linkCodeField,
  localCloudAddress,
  localCloudFolder,
  localCloudSkipReason,
  screenDate,
  unlinkIfLinked,
} from './cloud-flow';
import {
  admin,
  call,
  dismissNotices,
  lightTheme,
  login,
  otherTerminal,
  restoreTestLicense,
  sharedServerURL,
} from './license-flow';
import type { ControlTerminal } from './license-flow';
import { openAdministration, topBar } from './navigation';
import { notice } from './notices';

// Etapa N2, Fase B (§3 de la especificación; N2-D10): Configuración › Reportes en línea con Go, PostgreSQL y la nube
// local de la N1 reales (ADEL POS Cloud 1.0.0, API en 127.0.0.1:8720, por ADEL_BROWSER_CLOUD_DIR; sin ella, se omite).
// Corre en el Go temporal compartido: vincular no cambia la operación y al terminar la sucursal queda desconectada y con
// la licencia de las demás especificaciones, también si la prueba falla.
//
// 1. La licencia con «cloud» (license-test issue … --cloud plan, instalada desde otra terminal de administración, como en
//    workflow-stagez-l2-cloud.spec.ts) y, en la nube local, la cuenta, la sucursal con ese license_id y la clave.
// 2. Sin vincular: el aviso antes de todo; con «Entendido» sin marcar no se puede conectar (ni con Intro: la nube no
//    recibe nada). Se reemplaza la dirección prellenada por la de la nube local, se pega la clave, se marca «Entendido»
//    y «Conectar»; el aviso aceptado queda auditado con quién y la versión del texto.
// 3. Vinculada: «Conectado a Cuenta — Sucursal», el avance del historial hasta «Historial completo», «Al día», la
//    función en la nube y la última sincronización con las fechas que da Go; la nube dice lo mismo («admin listar»).
// 4. Sin conexión: con la API de la nube detenida, «Actualizar» dice que los datos esperan; vuelve sola al encenderla.
// 5. «Desconectar» con su confirmación («Seguir conectado» no hace nada); vuelve «Conectar esta sucursal», la nube cierra
//    la vinculación y ya no recibe nada de esta computadora.
//
// La clave nunca se imprime ni queda en un adjunto: ninguna comprobación muestra el valor del campo, las capturas lo
// tapan (cloudShot, solo con ADEL_BROWSER_CLOUD_SHOTS) y la captura automática de Playwright está apagada (podría
// mostrarla); al fallar, el campo se vacía y la captura del fallo también lo tapa.
//
// Etapa N3 (Fase D): el servidor anuncia cloud-auto-link-v1, así que sin vincular va primero la sección «Conexión
// automática» (workflow-stagez-n3-autolink.spec.ts la prueba entera). Aquí la sucursal ya existe cuando se abre la
// pantalla, la consulta dice «ready» (o todavía «branch_not_ready», si Go reutiliza la consulta de fondo que hizo al
// aceptar la licencia, antes de crear la sucursal) y la clave queda detrás de «Usar una clave de conexión». Lo demás es
// lo de la N2, con el aviso versión 2 sin destino («Al conectarla, …», notice_version 2) y el texto de «Desconectar»
// de la conexión automática. Sin ADEL_TEST_CLOUD_ADDRESS en el Go compartido, la consulta no tiene dirección y la clave
// queda a la vista, como en la N2: la prueba acepta los dos caminos.

test.use({ screenshot: 'off' });

const texts = {
  // El aviso versión 2 sin destino (etapa N3, §3.1): la primera frase se omite.
  noticeLead: 'Al conectarla, sus datos se guardan en ADEL POS Cloud',
  noticeEnd:
    'Puedes desconectar la sucursal cuando quieras; los datos que ya subieron se conservan en la nube.',
  noticeRequired: 'Marca «Entendido» para poder conectar.',
  historyComplete: 'Historial completo',
  upToDate: 'Al día: todo lo registrado ya está en ADEL POS Cloud.',
  offline: 'No hay conexión con ADEL POS Cloud. Los datos esperan y se enviarán solos.',
  // Con la conexión automática (etapa N3, N3-C-D8).
  unlinkConfirm:
    'Dejarás de enviar datos. Los que ya subieron se quedan en la nube. Para volver a conectar tendrás que aceptar otra vez el aviso.',
  unlinked:
    'Sucursal desconectada de ADEL POS Cloud. Los datos que ya subieron se quedan en la nube.',
};

interface CloudStatus {
  linked: boolean;
  state: string;
  default_address: string | null;
  cloud_url: string | null;
  last_accepted_at: string | null;
  history: {
    started: boolean;
    sent_records: number;
    total_records: number;
    complete: boolean;
    percent: number;
  };
  pending_batches: { live: number; history: number };
  cloud: { active: boolean; reason: string; until: string | null } | null;
  quarantined_records: number;
  checkpoint?: { result: string } | null;
}

async function cloudStatus(control: ControlTerminal) {
  return (await control.expectOK('GET', 'cloud/status')) as unknown as CloudStatus;
}

// «Actualizar» (o «Actualizando…» mientras consulta): la pantalla vuelve a leer el estado sin esperar sus 30 s.
function refreshButton(page: Page) {
  return page.getByRole('button', { name: /^(Actualizar|Actualizando…)$/ });
}

// Pulsa «Actualizar» hasta que el texto sea el esperado; anota en `seen` cada texto que mostró la pantalla.
async function refreshUntil(
  page: Page,
  target: Locator,
  expected: string,
  options: { timeout?: number; seen?: string[] } = {},
) {
  const refresh = refreshButton(page);
  await expect
    .poll(
      async () => {
        const text = ((await target.textContent()) ?? '').trim();
        if (options.seen && options.seen[options.seen.length - 1] !== text) options.seen.push(text);
        if (text !== expected && (await refresh.isEnabled())) await refresh.click();
        return text;
      },
      { timeout: options.timeout ?? 120000, intervals: [2000] },
    )
    .toBe(expected);
}

// Etapa N3: con la capacidad cloud-auto-link-v1, la sección «Conexión automática» consulta al abrirse. Espera a que
// termine y, si deja la clave detrás de «Usar una clave de conexión», la abre. Devuelve el estado de la consulta (o
// «sin consulta» si la clave quedó a la vista, como en la N2).
async function showLinkForm(page: Page) {
  const auto = page.getByRole('region', { name: 'Conexión automática' });
  const linkForm = page.getByRole('region', { name: 'Conectar esta sucursal' });
  await expect(auto.or(linkForm).first()).toBeVisible({ timeout: 90000 });
  if ((await auto.count()) === 0) return 'sin consulta';
  await expect(auto).toHaveAttribute('data-state', /.+/, { timeout: 90000 });
  await expect(auto).not.toHaveAttribute('aria-busy', 'true', { timeout: 90000 });
  const state = (await auto.getAttribute('data-state')) ?? '';
  const toggle = auto.getByRole('button', { name: 'Usar una clave de conexión', exact: true });
  if ((await toggle.count()) > 0 && (await toggle.getAttribute('aria-expanded')) !== 'true') {
    await toggle.click();
  }
  await expect(linkForm).toBeVisible();
  return state;
}

test('Configuración › Reportes en línea contra la nube local: el aviso, conectar, el historial completo, sin conexión y desconectar', async ({
  page,
}, testInfo: TestInfo) => {
  const folder = localCloudFolder();
  test.skip(!folder, localCloudSkipReason);
  test.setTimeout(420000);
  const cloud = new LocalCloud(folder!);
  await cloud.expectRunning();
  await page.setViewportSize({ width: 1280, height: 900 });
  const driver = await installDriver(page);
  await call(driver, 'POST', 'auth/login', admin);
  await lightTheme(driver);
  const suffix = randomBytes(3).toString('hex');
  const control = await otherTerminal(
    driver,
    sharedServerURL,
    `Administración Reportes en línea ${suffix}`,
  );
  const identity = driver.license.identity;
  await call(driver, 'POST', 'auth/logout');

  const codeField = linkCodeField(page);
  const linkForm = page.getByRole('region', { name: 'Conectar esta sucursal' });
  const statusPanel = page.getByRole('region', { name: 'Estado de la conexión' });
  const accept = page.getByRole('checkbox', { name: 'Entendido' });
  const address = page.getByLabel('Dirección de ADEL POS Cloud');
  const connect = page.getByRole('button', { name: /^(Conectar|Conectando…)$/ });
  const summary = page.getByTestId('cloud-summary');
  const history = page.getByTestId('cloud-history');
  let apiStopped = false;
  let passed = false;

  try {
    // 1. La licencia con «cloud» por plan (los mismos cupos que la de las demás especificaciones) y, en la nube local,
    //    la cuenta y la sucursal con ese license_id.
    await control.installLicense(identity, [...defaultTestLicense, '--cloud', 'plan']);
    const license = (await control.expectOK('GET', 'license/status')) as unknown as {
      server_id: string;
      license: { license_id: string; cloud: { active: boolean } };
    };
    expect(license.license.cloud.active).toBe(true);
    const serverID = license.server_id;
    const accountName = `Restaurante N2 ${suffix}`;
    const branchName = 'Sucursal Centro';
    const account = cloud.createAccount(accountName);
    const branch = cloud.createBranch(account, branchName, license.license.license_id);
    const linkName = `${accountName} — ${branchName}`;

    // 2. Configuración › Reportes en línea, sin vincular.
    await login(page, admin.username, admin.password);
    await expect(topBar(page)).toBeVisible();
    await openAdministration(page, 'Configuración');
    await page.getByRole('button', { name: 'Reportes en línea', exact: true }).click();
    await expect(page.getByRole('heading', { name: 'Reportes en línea', level: 1 })).toBeVisible();
    await expect(page.getByRole('navigation', { name: 'Ruta de navegación' })).toHaveText(
      'Administración›Sistema›Configuración›Reportes en línea',
    );
    await expect(page.getByTestId('cloud-license-line')).toContainText('Incluido en el plan');
    // Etapa N3: la conexión automática primero; la clave detrás de «Usar una clave de conexión».
    const autoState = await showLinkForm(page);
    expect(['ready', 'branch_not_ready', 'sin consulta']).toContain(autoState);
    testInfo.annotations.push({ type: 'conexión automática', description: autoState });
    const privacy = linkForm.getByRole('note', { name: 'Aviso' });
    await expect(privacy).toContainText(texts.noticeLead);
    await expect(privacy).toContainText(texts.noticeEnd);
    await expect(privacy.locator('strong')).toHaveText(texts.noticeLead);
    await expect(accept).not.toBeChecked();
    await expect(connect).toBeDisabled();
    await expect(linkForm.getByText(texts.noticeRequired)).toBeVisible();
    // La dirección viene prellenada con la de la compilación (la de desarrollo).
    const initial = await cloudStatus(control);
    expect(initial.linked).toBe(false);
    expect(initial.default_address).toBeTruthy();
    await expect(address).toHaveValue(initial.default_address!);
    await dismissNotices(page);
    await cloudShot(page, testInfo, 'reportes-sin-vincular');

    // La dirección de la nube local en lugar de la prellenada, y la clave pegada, con «Entendido» sin marcar: no se
    // puede conectar, ni con Intro, y la nube no recibe ninguna petición.
    const position = cloud.logPosition();
    await address.fill(localCloudAddress);
    await codeField.click();
    await page.keyboard.insertText(cloud.linkCode(branch));
    await expect(linkForm.getByText('La clave tiene el formato correcto.')).toBeVisible();
    await expect(connect).toBeDisabled();
    await codeField.press('Enter');
    await page.waitForTimeout(1500);
    await expect(linkForm).toBeVisible();
    expect((await cloudStatus(control)).linked).toBe(false);
    expect(cloud.requestsSince(position)).toEqual([]);

    // Con «Entendido», «Conectar».
    await accept.check();
    await expect(linkForm.getByText(texts.noticeRequired)).toHaveCount(0);
    await expect(connect).toBeEnabled();
    await cloudShot(page, testInfo, 'reportes-listo-para-conectar');
    await connect.click();
    await expect(notice(page, `Sucursal conectada a ADEL POS Cloud: ${linkName}.`)).toBeVisible({
      timeout: 60000,
    });
    await expect(statusPanel).toBeVisible();
    await expect(page.getByTestId('cloud-connected')).toHaveText(`Conectado a ${linkName}`);
    await expect(linkForm).toHaveCount(0);
    await expect(codeField).toHaveCount(0);
    const firstSeen = ((await history.textContent()) ?? '').trim();
    const progressSeen = await page
      .getByRole('progressbar', { name: 'Avance del historial' })
      .isVisible();
    await cloudShot(page, testInfo, 'reportes-vinculada-subiendo');
    const linkedRequests = cloud.requestsSince(position);
    expect(
      linkedRequests.some(
        (request) =>
          request.method === 'POST' &&
          request.path === '/api/v1/links' &&
          request.status === '200' &&
          request.serverID === serverID,
      ),
      'La nube local recibió la vinculación de este Go',
    ).toBe(true);

    // El aviso aceptado quedó auditado: quién y la versión del texto (la hora es la de la fila).
    const audit = (await control.expectOK('GET', 'audit?action=cloud.linked&page_size=5')) as {
      items: {
        actor_username: string;
        after_state: { notice_version?: string; method?: string };
      }[];
    };
    expect(audit.items[0]?.actor_username).toBe('admin');
    // Etapa N3: la versión 2 del aviso y el método de la clave.
    expect(audit.items[0]?.after_state?.notice_version).toBe('2');
    expect(audit.items[0]?.after_state?.method).toBe('link_code');

    // 3. El avance hasta «Historial completo» y «Al día».
    const seen = [firstSeen];
    await refreshUntil(page, history, texts.historyComplete, { seen });
    testInfo.annotations.push({
      type: 'historial',
      description: `${seen.join(' → ')}${progressSeen ? ' (con la barra de avance)' : ''}`,
    });
    await refreshUntil(page, summary, texts.upToDate);
    await expect(page.getByRole('progressbar', { name: 'Avance del historial' })).toHaveCount(0);
    await expect(page.getByTestId('cloud-pending')).toHaveCount(0);
    // Ningún aviso de la pantalla (la pila de avisos de la aplicación también se llama «Avisos»).
    await expect(page.locator('.cloud-notices li')).toHaveCount(0);

    // La función en la nube y la última sincronización, con las fechas del estado de Go (en la zona del restaurante).
    const synced = await cloudStatus(control);
    expect(synced.linked).toBe(true);
    expect(synced.history.complete).toBe(true);
    expect(synced.history.sent_records).toBeGreaterThan(0);
    expect(synced.pending_batches).toEqual({ live: 0, history: 0 });
    expect(synced.quarantined_records).toBe(0);
    expect(
      synced.cloud?.active && synced.cloud.reason === 'active' && synced.cloud.until,
    ).toBeTruthy();
    expect(synced.cloud_url).toBe(`${localCloudAddress}/api/v1`);
    await expect(page.getByTestId('cloud-function')).toHaveText(
      `Activa hasta el ${await screenDate(page, synced.cloud!.until!)}`,
    );
    await expect
      .poll(async () => {
        const status = await cloudStatus(control);
        const expected = status.last_accepted_at
          ? await screenDate(page, status.last_accepted_at)
          : 'sin lote aceptado';
        const shown = ((await page.getByTestId('cloud-last-sync').textContent()) ?? '').trim();
        if (shown !== expected && (await refreshButton(page).isEnabled())) {
          await refreshButton(page).click();
        }
        return shown === expected ? 'igual' : `${shown} ≠ ${expected}`;
      })
      .toBe('igual');
    testInfo.annotations.push({
      type: 'envío',
      description: `${synced.history.sent_records} registros en la carga inicial; corte de control: ${
        synced.checkpoint?.result ?? 'todavía sin comparar'
      }`,
    });

    // Lo que dice la nube: vinculada con este Go, la carga inicial completa con los mismos registros y sin cuarentena.
    const listing = cloud.branchListing(branch);
    expect(listing).toMatch(new RegExp(`Vinculación:\\s+instalación ${serverID},`));
    const loaded = /Carga inicial:\s+completa \(([^)]*) registros\)/.exec(listing);
    expect(loaded, 'La nube tiene la carga inicial completa').not.toBeNull();
    expect(Number((loaded?.[1] ?? '').replace(/\D/g, ''))).toBe(synced.history.sent_records);
    expect(listing).toMatch(/En cuarentena:\s+0 registro\(s\)/);
    expect(cloud.records(branch)).not.toContain('todavía no tiene registros');
    await dismissNotices(page);
    await cloudShot(page, testInfo, 'reportes-vinculada-al-dia');

    // 4. Sin conexión: con la API de la nube detenida, «Actualizar» lo dice en cuanto Go deja de reutilizar la última
    //    respuesta (30 s); al encenderla vuelve «Al día».
    cloud.stopAPI();
    apiStopped = true;
    await refreshUntil(page, summary, texts.offline, { timeout: 90000 });
    await expect(page.getByTestId('cloud-connected')).toHaveText(`Conectado a ${linkName}`);
    await cloudShot(page, testInfo, 'reportes-sin-conexion');
    cloud.startAPI();
    apiStopped = false;
    await refreshUntil(page, summary, texts.upToDate, { timeout: 150000 });

    // 5. «Desconectar»: la confirmación; «Seguir conectado» no cambia nada.
    const unlinkButton = statusPanel.getByRole('button', { name: 'Desconectar', exact: true });
    const dialog = page.getByRole('alertdialog', { name: 'Desconectar esta sucursal' });
    await unlinkButton.click();
    await expect(dialog).toBeVisible();
    await expect(dialog).toContainText(texts.unlinkConfirm);
    await cloudShot(page, testInfo, 'reportes-desconectar-confirmacion', { fullPage: false });
    await dialog.getByRole('button', { name: 'Seguir conectado', exact: true }).click();
    await expect(dialog).toHaveCount(0);
    await expect(statusPanel).toBeVisible();
    expect((await cloudStatus(control)).linked).toBe(true);

    const beforeUnlink = cloud.logPosition();
    await unlinkButton.click();
    await dialog.getByRole('button', { name: 'Desconectar', exact: true }).click();
    await expect(notice(page, texts.unlinked)).toBeVisible({ timeout: 60000 });
    // Etapa N3: la sección sin vincular consulta otra vez al aparecer (guía 1 bis.6: la nube cerró la vinculación y la
    // bandera sigue encendida, así que dice «ready»); la clave, detrás de su botón.
    const afterState = await showLinkForm(page);
    expect(['ready', 'sin consulta']).toContain(afterState);
    await expect(statusPanel).toHaveCount(0);
    await expect(accept).not.toBeChecked();
    await cloudShot(page, testInfo, 'reportes-desconectada');
    const unlinked = await cloudStatus(control);
    expect(unlinked.linked).toBe(false);
    expect(unlinked.state).toBe('not_linked');
    expect(
      cloud
        .requestsSince(beforeUnlink)
        .some(
          (request) =>
            request.method === 'POST' &&
            request.path === '/api/v1/unlink' &&
            request.status === '200' &&
            request.serverID === serverID,
        ),
      'La nube local recibió la desconexión de este Go',
    ).toBe(true);
    expect(cloud.branchListing(branch)).toMatch(/Vinculación:\s+ninguna/);

    // Ya no envía: «Actualizar» no consulta a la nube y esta computadora no le manda nada más.
    const afterUnlink = cloud.logPosition();
    await refreshButton(page).click();
    await expect(page.getByRole('button', { name: 'Actualizar', exact: true })).toBeEnabled();
    await page.waitForTimeout(3000);
    expect(
      cloud.requestsSince(afterUnlink).filter((request) => request.serverID === serverID),
    ).toEqual([]);
    passed = true;
  } finally {
    // La clave no se queda en la página (la captura del fallo y el resumen de la página que Playwright guarda al fallar).
    if (await codeField.isVisible().catch(() => false)) {
      await codeField.fill('').catch(() => undefined);
    }
    if (!passed) {
      await failureShot(page, testInfo).catch(() => undefined);
    }
    if (apiStopped) cloud.startAPI();
    await unlinkIfLinked(control);
    await restoreTestLicense(control, identity);
  }
});
