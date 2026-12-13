import { randomBytes, randomUUID } from 'node:crypto';
import { expect, test } from '@playwright/test';
import type { Page, TestInfo } from '@playwright/test';
import { defaultTestLicense, installDriver } from './native-driver';
import {
  LocalCloud,
  cloudShot,
  failureShot,
  linkCodeField,
  localCloudAddress,
  localCloudFolder,
  screenDate,
  unlinkIfLinked,
} from './cloud-flow';
import type { CloudRequest, CloudSimulator } from './cloud-flow';
import {
  admin,
  call,
  dismissNotices,
  lightTheme,
  login,
  logout,
  otherTerminal,
  restoreTestLicense,
  sharedServerURL,
} from './license-flow';
import type { ControlTerminal, Driver } from './license-flow';
import { openAdministration, topBar } from './navigation';
import { notice } from './notices';

// Etapa N3, Fase D (§5 de la especificación; Fase 0 §6, N3-D14 a N3-D16): la conexión automática de Configuración ›
// Reportes en línea con Go, PostgreSQL y la nube local 1.1.0 reales (ADEL POS Cloud 1.1.0, API en 127.0.0.1:8720, por
// ADEL_BROWSER_CLOUD_DIR; sin ella, se omite). Corre en el Go temporal compartido, que debe haber arrancado con las dos
// variables de test_mode de N3-D14: ADEL_TEST_CLOUD_ADDRESS=http://127.0.0.1:8720 (la dirección de la consulta de fondo
// y de default_address) y ADEL_TEST_CLOUD_AUTO_REUSE corto (lo que Go reutiliza una consulta; con los 2 min de verdad
// cada «Volver a revisar» esperaría 2 min). Las ponen scripts/browser-tests.py con ADEL_NUBE_LOCAL y el arnés aislado
// con --nube.
//
// Cada prueba usa su propia cuenta y sucursal, con un license_id nuevo, e instala desde otra terminal de administración
// la licencia con «cloud» y ese license_id (license-test issue … --cloud plan --license-id … --revision …). Al terminar,
// también si falla, la sucursal queda desconectada y el Go con la licencia de las demás especificaciones.
//
// 1. Conectar automáticamente: la sucursal ya existe al aceptar la licencia, así que la consulta de fondo dice
//    «ready» (sin vincular nada) y aparece el aviso de la pantalla principal, solo para quien administra Reportes en
//    línea; «Abrir Reportes en línea», «Lista para conectar» con el destino y el aviso versión 2, la clave detrás de
//    «Usar una clave de conexión» (con el aviso sin destino), «Aceptar y conectar» y, con «Desconectar» (el texto
//    nuevo), vuelve «Lista para conectar» (guía 1 bis.6).
// 2. Recuperar la conexión: con la nube detenida, «Desconectar» → «Desconectar solo en esta computadora»; la nube sigue
//    con la vinculación, así que la consulta dice «already_linked» → «Recuperar la conexión».
// 3. Pedir el cambio: la otra computadora es el simulador de la nube (N3-D15), conectado con la misma licencia y una
//    revisión menor; «Pedir el cambio» (409, el botón se apaga), «Pediste el cambio» con el código de esta computadora,
//    el administrador de la nube lo rechaza, se pide otra vez, lo aprueba y «Aceptar y conectar»; el simulador queda
//    desconectado (installation_unlinked, replaced).
// 4. La bandera «Conexión automática» apagada: el texto de la nube y la clave a la vista.
// 5. La sucursal suspendida (y después la cuenta): solo el texto de la nube, sin la clave ni ningún botón.
// 6. La sucursal que todavía no existe: el texto, «Volver a revisar» y la clave; al crearla, «Volver a revisar» dice
//    «Lista para conectar».
//
// Los límites por dirección de la nube (10 vinculaciones y 5 rechazadas por hora, 60 consultas automáticas) viven en la
// memoria de su API: se vacían al empezar (nube.sh api-reiniciar, N3-D15). Ninguna prueba pide códigos de emparejamiento
// (las terminales de administración entran con una invitación). La conexión automática no usa clave; la de la sección
// de la clave nunca se escribe, y las capturas la tapan de todos modos (cloudShot).

test.use({ screenshot: 'off' });

const skipReason =
  'Sin la nube local (ADEL_BROWSER_CLOUD_DIR): se omite la prueba de la conexión automática contra la nube.';

// Los textos de la pantalla (services/cloud.ts) y los «message» de la nube 1.1.0 (contrato 7.2), tal cual.
const texts = {
  homeTitle: 'Tu sucursal ya puede conectarse a Reportes en línea',
  homeDescription:
    'Abre Reportes en línea para ver a qué cuenta y sucursal se conectaría. No se conecta hasta que aceptes el aviso.',
  ready: (name: string) => `Tu sucursal está lista para conectarse a Reportes en línea: ${name}.`,
  readyReplacing: (name: string) =>
    `El administrador aprobó conectar esta computadora a ${name} en lugar de la que estaba conectada. Esa computadora dejará de enviar datos.`,
  alreadyLinked: (name: string) => `Esta computadora ya está conectada a ${name} en la nube.`,
  replaces: (name: string) =>
    `Si el administrador lo aprueba, esta computadora reemplazará a la que está conectada a ${name}.`,
  // Sin el punto final: la hora de es-MX ya termina en «p.m.» o «a.m.» y la pantalla le agrega otro (defecto D-1 de la
  // Fase D de la N3); así la prueba sigue sirviendo cuando se corrija.
  requestedOn: (date: string) => `Pediste el cambio el ${date}`,
  rejectedOn: (date: string) => `El administrador rechazó el cambio el ${date}`,
  noticeTarget: (name: string) => `Vas a conectar esta computadora a ${name}.`,
  keyNoticeLead: 'Al conectarla, sus datos se guardan en ADEL POS Cloud',
  noticeEnd:
    'Puedes desconectar la sucursal cuando quieras; los datos que ya subieron se conservan en la nube.',
  acceptRecover: 'Al presionar «Recuperar la conexión» aceptas este aviso.',
  acceptReplace: 'Al presionar «Pedir el cambio» aceptas este aviso.',
  afterRequested:
    'Ya pediste el cambio. Presiona «Volver a revisar» para ver si el administrador lo aprobó.',
  serverIdLabel: 'Código de esta computadora',
  serverIdHint:
    'Así aparece esta computadora en el panel del administrador de ADEL POS Cloud, para que apruebe el cambio de esta y no de otra.',
  linked: (name: string) => `Sucursal conectada a ADEL POS Cloud: ${name}.`,
  unlinkConfirm:
    'Dejarás de enviar datos. Los que ya subieron se quedan en la nube. Para volver a conectar tendrás que aceptar otra vez el aviso.',
  forceExplanation:
    'Puedes desconectar solo en esta computadora: deja de enviar datos ahora, pero en ADEL POS Cloud la sucursal seguirá apareciendo conectada. Para volver a conectar tendrás que aceptar otra vez el aviso.',
  forced:
    'Sucursal desconectada solo en esta computadora. En ADEL POS Cloud seguirá apareciendo conectada.',
  unlinked:
    'Sucursal desconectada de ADEL POS Cloud. Los datos que ya subieron se quedan en la nube.',
  unreachable:
    'No se pudo conectar con ADEL POS Cloud. Revisa la conexión a internet y la dirección, e inténtalo de nuevo.',
  // De la nube (contrato 7.2 y la consulta de 5 bis.6).
  replacementCheck:
    'Esta sucursal ya está conectada desde otra computadora. Puedes pedirle al administrador que conecte esta en su lugar, o usar una clave de conexión.',
  replacementPending:
    'Ya pediste conectar esta computadora en lugar de la otra. Espera la aprobación del administrador o usa una clave de conexión.',
  replacementRequested:
    'Esta sucursal ya está conectada desde otra computadora. Pedimos la aprobación del administrador para cambiarla; intenta de nuevo cuando la apruebe o usa una clave de conexión.',
  branchNotReady:
    'Tu servicio está contratado; tu cuenta aún se está preparando. Intenta más tarde o usa una clave de conexión.',
  autoLinkDisabled: 'Esta sucursal no admite la conexión automática. Pide una clave de conexión.',
  suspended:
    'Tu cuenta de ADEL POS Cloud está suspendida. Los datos se guardan en el restaurante y se enviarán cuando se reactive.',
};

interface AutoCheck {
  state: string;
  message: string;
  target: {
    branch_id?: string;
    account_name: string;
    branch_name: string;
    replaces_installation: boolean;
  } | null;
  replacement: { status: string; requested_at: string | null; decided_at: string | null } | null;
  link_code: boolean;
  intent: string | null;
  server_id: string;
  address: string;
  checked_at: string;
  recheck_wait_seconds: number;
  fresh: boolean;
}

interface AutoStatus {
  available: boolean;
  server_id: string | null;
  default_address: string | null;
  linked: boolean;
  notice: { license_id: string; license_revision: number; checked_at: string } | null;
  check: AutoCheck | null;
}

interface AuditItem {
  actor_username: string;
  after_state: Record<string, unknown>;
}

async function autoStatus(control: ControlTerminal) {
  return (await control.expectOK('GET', 'cloud/auto-check')) as unknown as AutoStatus;
}

// La licencia con «cloud» por plan, con el license_id de la sucursal y su revisión (los mismos cupos que la de las
// demás especificaciones).
function cloudLicense(licenseID: string, revision: number) {
  return [
    ...defaultTestLicense,
    '--cloud',
    'plan',
    '--license-id',
    licenseID,
    '--revision',
    String(revision),
  ];
}

// La consulta de fondo que hace Go después de aceptar la licencia (N3-D7): termina con la respuesta de la nube guardada
// para la licencia y el par de ahora.
async function backgroundCheck(control: ControlTerminal, state: string) {
  await expect
    .poll(async () => (await autoStatus(control)).check?.state ?? 'sin consulta', {
      timeout: 60000,
      intervals: [500, 1000, 2000],
    })
    .toBe(state);
}

async function lastAudit(control: ControlTerminal, action: string) {
  const audit = (await control.expectOK('GET', `audit?action=${action}&page_size=5`)) as {
    items: AuditItem[];
  };
  return audit.items[0];
}

function requestsOf(requests: CloudRequest[], serverID: string, path: string, status?: string) {
  return requests.filter(
    (request) =>
      request.serverID === serverID &&
      request.method === 'POST' &&
      request.path === path &&
      (status === undefined || request.status === status),
  );
}

async function openCloudPage(page: Page) {
  await openAdministration(page, 'Configuración');
  await page.getByRole('button', { name: 'Reportes en línea', exact: true }).click();
  await expect(page.getByRole('heading', { name: 'Reportes en línea', level: 1 })).toBeVisible();
  await expect(page.getByRole('navigation', { name: 'Ruta de navegación' })).toHaveText(
    'Administración›Sistema›Configuración›Reportes en línea',
  );
}

// Lo que se ve de la conexión automática.
function screen(page: Page) {
  const section = page.getByRole('region', { name: 'Conexión automática' });
  return {
    section,
    lines: section.getByTestId('cloud-auto-lines'),
    privacy: section.getByRole('note', { name: 'Aviso' }),
    connect: section.getByRole('button', { name: /^(Aceptar y conectar|Conectando…)$/ }),
    recover: section.getByRole('button', { name: /^(Recuperar la conexión|Conectando…)$/ }),
    replace: section.getByRole('button', { name: /^(Pedir el cambio|Conectando…)$/ }),
    recheck: section.getByRole('button', { name: /^(Volver a revisar|Revisando…)$/ }),
    keyToggle: section.getByRole('button', { name: 'Usar una clave de conexión', exact: true }),
    hint: section.getByTestId('cloud-auto-hint'),
    serverID: section.getByTestId('cloud-auto-server-id'),
    linkForm: page.getByRole('region', { name: 'Conectar esta sucursal' }),
    statusPanel: page.getByRole('region', { name: 'Estado de la conexión' }),
    homeNotice: page.getByRole('status', { name: 'Aviso de Reportes en línea' }),
  };
}

// El estado que dice la sección, cuando terminó la consulta.
async function expectState(page: Page, state: string) {
  await expect(screen(page).section).toHaveAttribute('data-state', state, { timeout: 90000 });
  await expect(screen(page).section).not.toHaveAttribute('aria-busy', 'true', { timeout: 90000 });
}

// El aviso versión 2 con el destino: la primera frase en negritas, el destino en cursivas y el final del texto.
async function expectTargetNotice(page: Page, name: string) {
  const { privacy } = screen(page);
  await expect(privacy.locator('strong')).toHaveText(texts.noticeTarget(name));
  await expect(privacy.locator('em')).toHaveText(name);
  await expect(privacy).toContainText(texts.keyNoticeLead);
  await expect(privacy).toContainText(texts.noticeEnd);
}

// «Volver a revisar» cuando Go deja de reutilizar la respuesta (ADEL_TEST_CLOUD_AUTO_REUSE) y el estado que dice.
async function recheckUntil(page: Page, state: string) {
  const { recheck } = screen(page);
  await expect(recheck).toBeEnabled({ timeout: 30000 });
  await recheck.click();
  await expectState(page, state);
}

interface Context {
  cloud: LocalCloud;
  driver: Driver;
  control: ControlTerminal;
  identity: string;
  suffix: string;
  serverID: string;
}

// Entra por la API, el tema claro y una terminal de administración propia; revisa que el Go compartido tenga la
// dirección de la nube local (N3-D14).
async function prepare(page: Page, label: string): Promise<Context> {
  const cloud = new LocalCloud(localCloudFolder()!);
  await cloud.expectRunning();
  await page.setViewportSize({ width: 1280, height: 900 });
  const driver = await installDriver(page);
  await call(driver, 'POST', 'auth/login', admin);
  await lightTheme(driver);
  const suffix = randomBytes(3).toString('hex');
  const control = await otherTerminal(driver, sharedServerURL, `${label} ${suffix}`);
  const identity = driver.license.identity;
  await call(driver, 'POST', 'auth/logout');
  const auto = await autoStatus(control);
  if (auto.default_address !== localCloudAddress || !auto.server_id) {
    throw new Error(
      `El Go temporal compartido no tiene ADEL_TEST_CLOUD_ADDRESS=${localCloudAddress} (solo con test_mode): arráncalo como scripts/browser-tests.py con ADEL_NUBE_LOCAL.`,
    );
  }
  return { cloud, driver, control, identity, suffix, serverID: auto.server_id };
}

// Al terminar (también si falla): la clave fuera de la página, la captura del fallo con la clave tapada, la sucursal
// desconectada y la licencia de las demás especificaciones.
async function finish(page: Page, testInfo: TestInfo, context: Context | null, passed: boolean) {
  const codeField = linkCodeField(page);
  if (await codeField.isVisible().catch(() => false)) {
    await codeField.fill('').catch(() => undefined);
  }
  if (!passed) {
    await failureShot(page, testInfo).catch(() => undefined);
  }
  if (!context) return;
  await unlinkIfLinked(context.control);
  await restoreTestLicense(context.control, context.identity);
}

// Una cuenta y una sucursal nuevas en la nube local, con un license_id nuevo. Los nombres son legibles (salen en las
// capturas de la guía del dueño): la nube no exige que el de la cuenta sea único y cada prueba usa otra sucursal.
function newBranch(cloud: LocalCloud, branchName: string, options: { create?: boolean } = {}) {
  const licenseID = randomUUID();
  const accountName = 'Restaurante La Esquina';
  const name = `${accountName} — ${branchName}`;
  const create = () => {
    const account = cloud.createAccount(accountName);
    const branch = cloud.createBranch(account, branchName, licenseID);
    return { account, branch };
  };
  return {
    licenseID,
    accountName,
    branchName,
    name,
    create,
    ...(options.create === false ? { account: '', branch: '' } : create()),
  };
}

test.describe('Reportes en línea: la conexión automática contra la nube local', () => {
  test.skip(!localCloudFolder(), skipReason);

  // N3-D15: los límites por dirección en cero al empezar (con dos motores, la corrida pasaría de 10 vinculaciones por
  // hora).
  test.beforeAll(() => {
    new LocalCloud(localCloudFolder()!).restartAPI();
  });

  test('1. Conectar automáticamente: el aviso de la pantalla principal, «Lista para conectar», la clave con el aviso v2, «Aceptar y conectar» y «Desconectar»', async ({
    page,
  }, testInfo) => {
    test.setTimeout(300000);
    let context: Context | null = null;
    let passed = false;
    try {
      context = await prepare(page, 'Administración conexión automática');
      const { cloud, driver, control, identity, suffix, serverID } = context;
      const ui = screen(page);
      // La sucursal existe antes de la licencia: la consulta de fondo dirá «ready».
      const target = newBranch(cloud, 'Sucursal Centro');
      const position = cloud.logPosition();
      await control.installLicense(identity, cloudLicense(target.licenseID, 1));
      await expect
        .poll(async () => (await autoStatus(control)).notice?.license_id ?? 'sin aviso', {
          timeout: 60000,
          intervals: [500, 1000, 2000],
        })
        .toBe(target.licenseID);
      const auto = await autoStatus(control);
      expect(auto.linked).toBe(false);
      expect(auto.notice?.license_revision).toBe(1);
      expect(auto.check?.state).toBe('ready');
      // La consulta de fondo llegó a la nube y no vinculó nada (nunca se vincula en segundo plano).
      const background = cloud.requestsSince(position);
      expect(requestsOf(background, serverID, '/api/v1/links/auto/check', '200').length).toBe(1);
      expect(requestsOf(background, serverID, '/api/v1/links/auto')).toEqual([]);
      expect(requestsOf(background, serverID, '/api/v1/links')).toEqual([]);

      // Quien no administra Reportes en línea no ve el aviso (ni Go le responde lo guardado).
      const role = (await control.expectOK('POST', 'roles', {
        name: `Mesero N3 ${suffix}`,
        permissions: [
          'accounts.read',
          'accounts.open',
          'restaurant.tables.read',
          'restaurant.areas.read',
          'orders.capture',
          'catalog.read',
          'catalog.prices.read',
          'events.read',
        ],
      })) as { id: string };
      const waiter = { username: `meseron3${suffix}`, password: 'clave-mesero-n3' };
      await control.expectOK('POST', 'users', {
        username: waiter.username,
        display_name: 'Mesero de la conexión automática',
        role_id: role.id,
        active: true,
        password: waiter.password,
      });
      await login(page, waiter.username, waiter.password);
      await expect(topBar(page)).toBeVisible();
      await page.waitForTimeout(2000);
      await expect(ui.homeNotice).toHaveCount(0);
      const denied = await driver.request('GET', 'cloud/auto-check');
      expect(denied.status).toBe(403);
      expect((denied.body as { error?: { code?: string } }).error?.code).toBe('PERMISSION_DENIED');
      await logout(page);

      // El administrador lo ve en la pantalla principal.
      await login(page, admin.username, admin.password);
      await expect(topBar(page)).toBeVisible();
      await expect(ui.homeNotice).toBeVisible({ timeout: 30000 });
      await expect(ui.homeNotice.locator('strong')).toHaveText(texts.homeTitle);
      await expect(ui.homeNotice).toContainText(texts.homeDescription);
      await dismissNotices(page);
      await cloudShot(page, testInfo, 'n3-aviso-pantalla-principal');

      // «Abrir Reportes en línea»: «Lista para conectar» con el destino y el aviso versión 2.
      const beforeOpen = cloud.logPosition();
      await ui.homeNotice.getByRole('button', { name: 'Abrir Reportes en línea' }).click();
      await expect(
        page.getByRole('heading', { name: 'Reportes en línea', level: 1 }),
      ).toBeVisible();
      await expectState(page, 'ready');
      await expect(ui.lines).toHaveText(texts.ready(target.name));
      await expect(ui.lines.locator('strong')).toHaveText(target.name);
      await expectTargetNotice(page, target.name);
      await expect(ui.section).not.toContainText('aceptas este aviso');
      await expect(ui.connect).toBeEnabled();
      await expect(ui.recheck).toHaveCount(0);
      // La clave queda como alternativa, detrás de su botón.
      await expect(ui.keyToggle).toHaveAttribute('aria-expanded', 'false');
      await expect(ui.linkForm).toHaveCount(0);
      await dismissNotices(page);
      await cloudShot(page, testInfo, 'n3-lista-para-conectar');

      // «Usar una clave de conexión»: el formulario de la clave con el aviso versión 2 sin destino.
      await ui.keyToggle.click();
      await expect(ui.keyToggle).toHaveAttribute('aria-expanded', 'true');
      await expect(ui.linkForm).toBeVisible();
      const keyNotice = ui.linkForm.getByRole('note', { name: 'Aviso' });
      await expect(keyNotice.locator('strong')).toHaveText(texts.keyNoticeLead);
      await expect(keyNotice).toContainText(texts.noticeEnd);
      await expect(keyNotice).not.toContainText('Vas a conectar');
      await expect(ui.linkForm.getByRole('checkbox', { name: 'Entendido' })).not.toBeChecked();
      await cloudShot(page, testInfo, 'n3-clave-aviso-v2');
      await ui.keyToggle.click();
      await expect(ui.linkForm).toHaveCount(0);

      // Nada se vinculó todavía: abrir la pantalla solo consulta (una vez a lo más; Go reutiliza la de fondo).
      const opened = cloud.requestsSince(beforeOpen);
      expect(requestsOf(opened, serverID, '/api/v1/links/auto/check').length).toBeLessThanOrEqual(
        1,
      );
      expect(requestsOf(opened, serverID, '/api/v1/links/auto')).toEqual([]);
      expect((await autoStatus(control)).linked).toBe(false);

      // «Aceptar y conectar» (el botón es la aceptación del aviso).
      const beforeLink = cloud.logPosition();
      await ui.connect.click();
      await expect(notice(page, texts.linked(target.name))).toBeVisible({ timeout: 90000 });
      await expect(page.getByTestId('cloud-connected')).toHaveText(`Conectado a ${target.name}`);
      await expect(ui.section).toHaveCount(0);
      expect(
        requestsOf(cloud.requestsSince(beforeLink), serverID, '/api/v1/links/auto', '200').length,
      ).toBe(1);
      const linkedAudit = await lastAudit(control, 'cloud.linked');
      expect(linkedAudit?.actor_username).toBe('admin');
      expect(linkedAudit?.after_state).toMatchObject({
        method: 'auto',
        intent: 'connect',
        notice_version: '2',
        target: { account_name: target.accountName, branch_name: target.branchName },
        account_name: target.accountName,
        branch_name: target.branchName,
        replaced_installation: false,
      });
      expect(cloud.branchListing(target.branch)).toMatch(
        new RegExp(`Vinculación:\\s+instalación ${serverID},`),
      );
      const linked = await autoStatus(control);
      expect(linked.linked).toBe(true);
      expect(linked.notice).toBeNull();

      // «Desconectar» con el texto de la conexión automática; la consulta vuelve a decir «ready» (guía 1 bis.6).
      const dialog = page.getByRole('alertdialog', { name: 'Desconectar esta sucursal' });
      await ui.statusPanel.getByRole('button', { name: 'Desconectar', exact: true }).click();
      await expect(dialog).toContainText(texts.unlinkConfirm);
      await dismissNotices(page);
      await cloudShot(page, testInfo, 'n3-desconectar-confirmacion', { fullPage: false });
      await dialog.getByRole('button', { name: 'Desconectar', exact: true }).click();
      await expect(notice(page, texts.unlinked)).toBeVisible({ timeout: 60000 });
      await expectState(page, 'ready');
      await expect(ui.lines).toHaveText(texts.ready(target.name));
      expect(cloud.branchListing(target.branch)).toMatch(/Vinculación:\s+ninguna/);
      passed = true;
    } finally {
      await finish(page, testInfo, context, passed);
    }
  });

  test('2. Recuperar la conexión: desconectada solo en esta computadora, la nube sigue vinculada', async ({
    page,
  }, testInfo) => {
    test.setTimeout(300000);
    let context: Context | null = null;
    let passed = false;
    let apiStopped = false;
    try {
      context = await prepare(page, 'Administración recuperar');
      const { cloud, control, identity, serverID } = context;
      const ui = screen(page);
      const target = newBranch(cloud, 'Sucursal Norte');
      // Vinculada sin clave por la API, como si se hubiera conectado antes (con el aviso aceptado).
      await control.installLicense(identity, cloudLicense(target.licenseID, 1));
      await backgroundCheck(control, 'ready');
      const check = (await control.expectOK(
        'POST',
        'cloud/auto-check',
        {},
      )) as unknown as AutoCheck;
      expect(check.state).toBe('ready');
      // Etapa N3.1: el destino de la consulta, con su branch_id (Go confirma el destino por él).
      expect(check.target?.branch_id).toBe(target.branch);
      await control.expectOK('POST', 'cloud/auto-link', {
        intent: 'connect',
        notice_accepted: true,
        notice_version: '2',
        target: check.target,
      });
      expect(cloud.branchListing(target.branch)).toMatch(
        new RegExp(`Vinculación:\\s+instalación ${serverID},`),
      );

      await login(page, admin.username, admin.password);
      await expect(topBar(page)).toBeVisible();
      await openCloudPage(page);
      await expect(page.getByTestId('cloud-connected')).toHaveText(`Conectado a ${target.name}`);

      // Con la nube detenida, «Desconectar» no la alcanza: «Desconectar solo en esta computadora» (N2-D9, con el texto
      // de la conexión automática).
      cloud.stopAPI();
      apiStopped = true;
      await ui.statusPanel.getByRole('button', { name: 'Desconectar', exact: true }).click();
      await page
        .getByRole('alertdialog', { name: 'Desconectar esta sucursal' })
        .getByRole('button', { name: 'Desconectar', exact: true })
        .click();
      const force = page.getByRole('alertdialog', { name: 'ADEL POS Cloud no respondió' });
      await expect(force).toBeVisible({ timeout: 60000 });
      await expect(force).toContainText(texts.forceExplanation);
      await dismissNotices(page);
      await cloudShot(page, testInfo, 'n3-desconectar-solo-aqui', { fullPage: false });
      await force.getByRole('button', { name: 'Desconectar solo en esta computadora' }).click();
      await expect(notice(page, texts.forced)).toBeVisible({ timeout: 60000 });
      // Sin la nube, la consulta no responde: el texto y «Volver a revisar».
      await expectState(page, 'failed');
      await expect(ui.lines).toHaveText(texts.unreachable);
      await expect(ui.recheck).toBeVisible();
      expect((await autoStatus(control)).linked).toBe(false);
      cloud.startAPI();
      apiStopped = false;
      expect(cloud.branchListing(target.branch)).toMatch(
        new RegExp(`Vinculación:\\s+instalación ${serverID},`),
      );

      // La nube dice que esta computadora sigue vinculada: «Ya vinculada en la nube», sin la clave.
      await recheckUntil(page, 'already_linked');
      await expect(ui.lines).toHaveText(texts.alreadyLinked(target.name));
      await expectTargetNotice(page, target.name);
      await expect(ui.section.getByText(texts.acceptRecover)).toBeVisible();
      await expect(ui.recover).toBeEnabled();
      await expect(ui.keyToggle).toHaveCount(0);
      await expect(ui.linkForm).toHaveCount(0);
      await dismissNotices(page);
      await cloudShot(page, testInfo, 'n3-ya-vinculada');

      const beforeRecover = cloud.logPosition();
      await ui.recover.click();
      await expect(notice(page, texts.linked(target.name))).toBeVisible({ timeout: 90000 });
      await expect(page.getByTestId('cloud-connected')).toHaveText(`Conectado a ${target.name}`);
      expect(
        requestsOf(cloud.requestsSince(beforeRecover), serverID, '/api/v1/links/auto', '200')
          .length,
      ).toBe(1);
      expect((await lastAudit(control, 'cloud.linked'))?.after_state).toMatchObject({
        method: 'auto',
        intent: 'recover',
        notice_version: '2',
      });
      expect(cloud.branchListing(target.branch)).toMatch(
        new RegExp(`Vinculación:\\s+instalación ${serverID},`),
      );
      passed = true;
    } finally {
      if (apiStopped && context) context.cloud.startAPI();
      await finish(page, testInfo, context, passed);
    }
  });

  test('3. Pedir el cambio de computadora: rechazado y después aprobado por el administrador de la nube', async ({
    page,
  }, testInfo) => {
    test.setTimeout(420000);
    let context: Context | null = null;
    let passed = false;
    let simulator: CloudSimulator | null = null;
    try {
      context = await prepare(page, 'Administración cambio');
      const { cloud, control, identity, serverID } = context;
      const ui = screen(page);
      const target = newBranch(cloud, 'Sucursal Sur');
      // La otra computadora (el simulador) ya está conectada a la sucursal, con la revisión 1 de la licencia.
      simulator = cloud.simulator(target.licenseID, 1);
      simulator.linkAutomatically();
      expect(cloud.branchListing(target.branch)).toMatch(
        new RegExp(`Vinculación:\\s+instalación ${simulator.serverID},`),
      );
      // Esta computadora recibe la licencia (revisión 2: una transferencia).
      await control.installLicense(identity, cloudLicense(target.licenseID, 2));
      await backgroundCheck(control, 'replacement_available');
      expect((await autoStatus(control)).notice).toBeNull();

      await login(page, admin.username, admin.password);
      await expect(topBar(page)).toBeVisible();
      await openCloudPage(page);
      await expectState(page, 'replacement_available');
      await expect(ui.lines).toContainText(texts.replacementCheck);
      await expect(ui.lines).toContainText(texts.replaces(target.name));
      await expectTargetNotice(page, target.name);
      await expect(ui.section.getByText(texts.acceptReplace)).toBeVisible();
      await expect(ui.replace).toBeEnabled();
      await expect(ui.keyToggle).toBeVisible();
      await dismissNotices(page);
      await cloudShot(page, testInfo, 'n3-pedir-el-cambio');

      // «Pedir el cambio»: la nube guarda la solicitud (409) y el botón se apaga hasta volver a revisar (N3-D18).
      await ui.replace.click();
      await expect(notice(page, texts.replacementRequested)).toBeVisible({ timeout: 90000 });
      await expect(ui.replace).toBeDisabled();
      await expect(ui.hint).toHaveText(texts.afterRequested);
      await expect(ui.recheck).toBeEnabled();
      expect((await lastAudit(control, 'cloud.replacement_requested'))?.after_state).toMatchObject({
        method: 'auto',
        intent: 'replace',
        notice_version: '2',
        server_id: serverID,
      });
      expect(cloud.replacements(target.branch)).toEqual([
        { status: 'pending', serverID, requests: 1 },
      ]);
      await dismissNotices(page);

      // «Volver a revisar»: «Pediste el cambio» con la fecha y el código de esta computadora.
      await ui.recheck.click();
      await expectState(page, 'replacement_pending');
      const pending = (await autoStatus(control)).check!;
      expect(pending.replacement?.status).toBe('pending');
      await expect(ui.lines).toContainText(texts.replacementPending);
      await expect(ui.lines).toContainText(
        texts.requestedOn(await screenDate(page, pending.replacement!.requested_at!)),
      );
      await expect(ui.section.getByText(texts.serverIdLabel)).toBeVisible();
      await expect(ui.serverID).toHaveText(serverID);
      await expect(ui.section.getByText(texts.serverIdHint)).toBeVisible();
      await expect(ui.replace).toHaveCount(0);
      await expect(ui.privacy).toHaveCount(0);
      await cloudShot(page, testInfo, 'n3-pediste-el-cambio');

      // El administrador lo rechaza en el panel: «rechazó el cambio» y se puede pedir otra vez.
      cloud.rejectReplacement(target.branch);
      // El panel solo lista las solicitudes abiertas (pendientes o aprobadas sin vencer).
      expect(cloud.replacements(target.branch)).toEqual([]);
      await recheckUntil(page, 'replacement_rejected');
      const rejected = (await autoStatus(control)).check!;
      await expect(ui.lines).toContainText(texts.replacementCheck);
      await expect(ui.lines).toContainText(
        texts.rejectedOn(await screenDate(page, rejected.replacement!.decided_at!)),
      );
      await expect(ui.lines).toContainText(texts.replaces(target.name));
      await expectTargetNotice(page, target.name);
      await expect(ui.replace).toBeEnabled();
      await cloudShot(page, testInfo, 'n3-cambio-rechazado');
      await ui.replace.click();
      await expect(notice(page, texts.replacementRequested)).toBeVisible({ timeout: 90000 });
      await dismissNotices(page);
      await ui.recheck.click();
      await expectState(page, 'replacement_pending');
      // La rechazada quedó cerrada: la nube abre una solicitud nueva de esta computadora.
      expect(cloud.replacements(target.branch)).toEqual([
        { status: 'pending', serverID, requests: 1 },
      ]);

      // Lo aprueba: «El administrador aprobó…» y «Aceptar y conectar».
      cloud.approveReplacement(target.branch);
      expect(cloud.replacements(target.branch)).toEqual([
        { status: 'approved', serverID, requests: 1 },
      ]);
      await recheckUntil(page, 'ready_replacing');
      await expect(ui.lines).toHaveText(texts.readyReplacing(target.name));
      await expectTargetNotice(page, target.name);
      await expect(ui.connect).toBeEnabled();
      await cloudShot(page, testInfo, 'n3-cambio-aprobado');
      const beforeLink = cloud.logPosition();
      await ui.connect.click();
      await expect(notice(page, texts.linked(target.name))).toBeVisible({ timeout: 90000 });
      await expect(page.getByTestId('cloud-connected')).toHaveText(`Conectado a ${target.name}`);
      expect(
        requestsOf(cloud.requestsSince(beforeLink), serverID, '/api/v1/links/auto', '200').length,
      ).toBe(1);
      expect((await lastAudit(control, 'cloud.linked'))?.after_state).toMatchObject({
        method: 'auto',
        intent: 'connect',
        notice_version: '2',
        replaced_installation: true,
      });
      expect(cloud.branchListing(target.branch)).toMatch(
        new RegExp(`Vinculación:\\s+instalación ${serverID},`),
      );
      // La otra computadora dejó de estar vinculada: la reemplazó esta.
      const other = simulator.status();
      expect(other).toContain('installation_unlinked');
      expect(other).toContain('replaced');
      passed = true;
    } finally {
      simulator?.remove();
      await finish(page, testInfo, context, passed);
    }
  });

  test('4. La bandera «Conexión automática» apagada: el texto de la nube y la clave', async ({
    page,
  }, testInfo) => {
    test.setTimeout(240000);
    let context: Context | null = null;
    let passed = false;
    try {
      context = await prepare(page, 'Administración bandera');
      const { cloud, control, identity } = context;
      const ui = screen(page);
      const target = newBranch(cloud, 'Sucursal Poniente');
      cloud.setAutoLink(target.branch, false);
      await control.installLicense(identity, cloudLicense(target.licenseID, 1));
      await backgroundCheck(control, 'auto_link_disabled');
      expect((await autoStatus(control)).notice).toBeNull();

      await login(page, admin.username, admin.password);
      await expect(topBar(page)).toBeVisible();
      await openCloudPage(page);
      await expectState(page, 'auto_link_disabled');
      await expect(ui.lines).toHaveText(texts.autoLinkDisabled);
      await expect(ui.section.getByRole('button')).toHaveCount(0);
      await expect(ui.privacy).toHaveCount(0);
      // La clave, a la vista, con el aviso versión 2 sin destino.
      await expect(ui.linkForm).toBeVisible();
      const keyNotice = ui.linkForm.getByRole('note', { name: 'Aviso' });
      await expect(keyNotice.locator('strong')).toHaveText(texts.keyNoticeLead);
      await expect(keyNotice).toContainText(texts.noticeEnd);
      await expect(ui.linkForm.getByRole('checkbox', { name: 'Entendido' })).not.toBeChecked();
      await dismissNotices(page);
      await cloudShot(page, testInfo, 'n3-bandera-apagada');
      passed = true;
    } finally {
      await finish(page, testInfo, context, passed);
    }
  });

  test('5. La sucursal suspendida (y después la cuenta): solo el texto de la nube, sin la clave', async ({
    page,
  }, testInfo) => {
    test.setTimeout(240000);
    let context: Context | null = null;
    let passed = false;
    let target: ReturnType<typeof newBranch> | null = null;
    try {
      context = await prepare(page, 'Administración suspendida');
      const { cloud, control, identity } = context;
      const ui = screen(page);
      target = newBranch(cloud, 'Sucursal Oriente');
      cloud.suspendBranch(target.branch);
      await control.installLicense(identity, cloudLicense(target.licenseID, 1));
      await backgroundCheck(control, 'account_suspended');

      await login(page, admin.username, admin.password);
      await expect(topBar(page)).toBeVisible();
      await openCloudPage(page);
      await expectState(page, 'account_suspended');
      await expect(ui.lines).toHaveText(texts.suspended);
      await expect(ui.section.getByRole('button')).toHaveCount(0);
      await expect(ui.privacy).toHaveCount(0);
      await expect(ui.linkForm).toHaveCount(0);
      await dismissNotices(page);
      await cloudShot(page, testInfo, 'n3-sucursal-suspendida');

      // Con la sucursal activa y la cuenta suspendida, lo mismo (la consulta otra vez al abrir la pantalla, cuando Go ya
      // no reutiliza la anterior).
      const before = (await autoStatus(control)).check!.checked_at;
      cloud.reactivateBranch(target.branch);
      cloud.suspendAccount(target.account);
      await page.waitForTimeout(6000);
      await openCloudPage(page);
      await expect
        .poll(async () => (await autoStatus(control)).check?.checked_at, { timeout: 60000 })
        .not.toBe(before);
      await expectState(page, 'account_suspended');
      await expect(ui.lines).toHaveText(texts.suspended);
      await expect(ui.section.getByRole('button')).toHaveCount(0);
      await expect(ui.linkForm).toHaveCount(0);
      passed = true;
    } finally {
      if (context && target) {
        context.cloud.reactivateAccount(target.account);
        context.cloud.reactivateBranch(target.branch);
      }
      await finish(page, testInfo, context, passed);
    }
  });

  test('6. La sucursal que todavía no existe: el texto, «Volver a revisar» y la clave', async ({
    page,
  }, testInfo) => {
    test.setTimeout(240000);
    let context: Context | null = null;
    let passed = false;
    try {
      context = await prepare(page, 'Administración sin sucursal');
      const { cloud, control, identity } = context;
      const ui = screen(page);
      const target = newBranch(cloud, 'Sucursal Aeropuerto', { create: false });
      await control.installLicense(identity, cloudLicense(target.licenseID, 1));
      await backgroundCheck(control, 'branch_not_ready');
      expect((await autoStatus(control)).notice).toBeNull();

      await login(page, admin.username, admin.password);
      await expect(topBar(page)).toBeVisible();
      await expect(ui.homeNotice).toHaveCount(0);
      await openCloudPage(page);
      await expectState(page, 'branch_not_ready');
      await expect(ui.lines).toHaveText(texts.branchNotReady);
      await expect(ui.recheck).toBeVisible();
      await expect(ui.keyToggle).toBeVisible();
      await expect(ui.connect).toHaveCount(0);
      await expect(ui.privacy).toHaveCount(0);
      await expect(ui.linkForm).toHaveCount(0);
      await dismissNotices(page);
      await cloudShot(page, testInfo, 'n3-sucursal-no-existe');

      // El propietario crea la sucursal: «Volver a revisar» dice «Lista para conectar» (sin conectar).
      target.create();
      await recheckUntil(page, 'ready');
      await expect(ui.lines).toHaveText(texts.ready(target.name));
      await expect(ui.connect).toBeEnabled();
      expect((await autoStatus(control)).linked).toBe(false);
      passed = true;
    } finally {
      await finish(page, testInfo, context, passed);
    }
  });
});
