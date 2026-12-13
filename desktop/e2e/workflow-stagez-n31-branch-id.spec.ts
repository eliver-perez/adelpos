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
  unlinkIfLinked,
} from './cloud-flow';
import type { CloudRequest } from './cloud-flow';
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
import type { ControlTerminal, Driver } from './license-flow';
import { openAdministration, topBar } from './navigation';
import { notice } from './notices';

// Etapa N3.1 (docs/etapas/ETAPA_N3_1_NUBE_BRANCH_ID.md §3; contrato 1.1.1, secciones 5 bis.3, 5 bis.5 a 5 bis.7): el
// destino de la conexión automática se confirma por el branch_id de la consulta, no por el nombre. Con Go, PostgreSQL y
// la nube local 1.1.1 reales (ADEL POS Cloud 1.1.1, API en 127.0.0.1:8720, por ADEL_BROWSER_CLOUD_DIR; sin ella, se
// omite), en el Go temporal compartido arrancado con ADEL_TEST_CLOUD_ADDRESS y ADEL_TEST_CLOUD_AUTO_REUSE, como la
// especificación de la N3 (workflow-stagez-n3-autolink).
//
// 1. Renombrar la sucursal entre la consulta y el botón: el mismo branch_id, así que «Aceptar y conectar» conecta y la
//    pantalla muestra el nombre nuevo; la auditoría guarda el branch_id aceptado.
// 2. Cambiar la sucursal de la licencia entre la consulta y el botón: la nube responde branch_mismatch (no vincula ni
//    escribe nada), la pantalla lo dice, vuelve a consultar y muestra el destino nuevo con su aviso; nada se conecta
//    hasta que la persona presiona el botón otra vez, y entonces conecta a la sucursal nueva.
//
// Cada prueba usa su propia cuenta y sucursales, con un license_id nuevo. Al terminar, también si falla, la sucursal
// queda desconectada y el Go con la licencia de las demás especificaciones. La conexión automática no usa clave.

test.use({ screenshot: 'off' });

const skipReason =
  'Sin la nube local (ADEL_BROWSER_CLOUD_DIR): se omite la prueba del identificador de la sucursal contra la nube.';

// Los textos de la pantalla (services/cloud.ts) y el «message» de branch_mismatch (contrato 1.1.1, 7.2), tal cual.
const texts = {
  ready: (name: string) => `Tu sucursal está lista para conectarse a Reportes en línea: ${name}.`,
  noticeTarget: (name: string) => `Vas a conectar esta computadora a ${name}.`,
  linked: (name: string) => `Sucursal conectada a ADEL POS Cloud: ${name}.`,
  branchMismatch: 'La sucursal cambió desde que revisaste. Vuelve a revisar antes de conectar.',
  branchChanged:
    'La sucursal cambió desde que revisaste. Revisa a dónde se conectará esta computadora antes de aceptar.',
};

interface AutoCheck {
  state: string;
  target: {
    branch_id?: string;
    account_name: string;
    branch_name: string;
    replaces_installation: boolean;
  } | null;
}

interface AutoStatus {
  default_address: string | null;
  server_id: string | null;
  linked: boolean;
  check: AutoCheck | null;
}

interface AuditItem {
  actor_username: string;
  after_state: Record<string, unknown>;
}

async function autoStatus(control: ControlTerminal) {
  return (await control.expectOK('GET', 'cloud/auto-check')) as unknown as AutoStatus;
}

// La licencia con «cloud» por plan, con el license_id de la sucursal y su revisión.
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

// La consulta de fondo que hace Go después de aceptar la licencia (N3-D7), con ese estado.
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
}

function screen(page: Page) {
  const section = page.getByRole('region', { name: 'Conexión automática' });
  return {
    section,
    lines: section.getByTestId('cloud-auto-lines'),
    privacy: section.getByRole('note', { name: 'Aviso' }),
    changed: section.getByRole('status'),
    connect: section.getByRole('button', { name: /^(Aceptar y conectar|Conectando…)$/ }),
  };
}

async function expectState(page: Page, state: string) {
  await expect(screen(page).section).toHaveAttribute('data-state', state, { timeout: 90000 });
  await expect(screen(page).section).not.toHaveAttribute('aria-busy', 'true', { timeout: 90000 });
}

// El aviso versión 2 con el destino: la primera frase en negritas y el destino en cursivas.
async function expectTargetNotice(page: Page, name: string) {
  const { privacy } = screen(page);
  await expect(privacy.locator('strong')).toHaveText(texts.noticeTarget(name));
  await expect(privacy.locator('em')).toHaveText(name);
}

interface Context {
  cloud: LocalCloud;
  driver: Driver;
  control: ControlTerminal;
  identity: string;
  suffix: string;
  serverID: string;
}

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

// Una cuenta nueva con una sucursal registrada con un license_id nuevo; la licencia con ese license_id ya aceptada en
// Go (la consulta de fondo dice «ready») y la pantalla abierta en «Lista para conectar».
async function readyToConnect(page: Page, context: Context, branchName: string) {
  const { cloud, control, identity } = context;
  const licenseID = randomUUID();
  const accountName = 'Restaurante La Esquina';
  const account = cloud.createAccount(accountName);
  const branch = cloud.createBranch(account, branchName, licenseID);
  const name = `${accountName} — ${branchName}`;
  await control.installLicense(identity, cloudLicense(licenseID, 1));
  await backgroundCheck(control, 'ready');
  expect((await autoStatus(control)).check?.target?.branch_id).toBe(branch);
  await login(page, admin.username, admin.password);
  await expect(topBar(page)).toBeVisible();
  await dismissNotices(page);
  await openCloudPage(page);
  await expectState(page, 'ready');
  await expect(screen(page).lines).toHaveText(texts.ready(name));
  await expectTargetNotice(page, name);
  return { licenseID, accountName, account, branch, name };
}

test.describe('Reportes en línea: el destino se confirma por el identificador de la sucursal', () => {
  test.skip(!localCloudFolder(), skipReason);

  // Los límites por dirección de la nube (vinculaciones rechazadas por hora: branch_mismatch cuenta) en cero.
  test.beforeAll(() => {
    new LocalCloud(localCloudFolder()!).restartAPI();
  });

  test('1. La sucursal renombrada entre la consulta y el botón: se conecta y muestra el nombre nuevo', async ({
    page,
  }, testInfo) => {
    test.setTimeout(300000);
    let context: Context | null = null;
    let passed = false;
    try {
      context = await prepare(page, 'Administración sucursal renombrada');
      const { cloud, control, serverID } = context;
      const ui = screen(page);
      const target = await readyToConnect(page, context, 'Sucursal Centro');

      // El propietario renombra la sucursal mientras la pantalla sigue mostrando el nombre de antes.
      const renamedBranch = 'Sucursal Centro Histórico';
      const renamed = `${target.accountName} — ${renamedBranch}`;
      cloud.renameBranch(target.branch, renamedBranch);
      await expect(ui.lines).toHaveText(texts.ready(target.name));

      const beforeLink = cloud.logPosition();
      await ui.connect.click();
      await expect(notice(page, texts.linked(renamed))).toBeVisible({ timeout: 90000 });
      await expect(page.getByTestId('cloud-connected')).toHaveText(`Conectado a ${renamed}`);
      await expect(ui.section).toHaveCount(0);
      await dismissNotices(page);
      await cloudShot(page, testInfo, 'n31-sucursal-renombrada-conectada');
      // Una sola vinculación, aceptada a la primera, y ningún cierre: es la misma sucursal.
      const sent = cloud.requestsSince(beforeLink);
      expect(requestsOf(sent, serverID, '/api/v1/links/auto', '200').length).toBe(1);
      expect(requestsOf(sent, serverID, '/api/v1/links/auto').length).toBe(1);
      expect(requestsOf(sent, serverID, '/api/v1/unlink')).toEqual([]);
      expect(cloud.branchListing(target.branch)).toMatch(
        new RegExp(`Vinculación:\\s+instalación ${serverID},`),
      );
      // La auditoría: el branch_id y el nombre aceptados, y lo que respondió la nube (el mismo branch_id, el nombre
      // nuevo).
      const linkedAudit = await lastAudit(control, 'cloud.linked');
      expect(linkedAudit?.actor_username).toBe('admin');
      expect(linkedAudit?.after_state).toMatchObject({
        method: 'auto',
        intent: 'connect',
        notice_version: '2',
        target: {
          branch_id: target.branch,
          account_name: target.accountName,
          branch_name: 'Sucursal Centro',
        },
        branch_id: target.branch,
        account_name: target.accountName,
        branch_name: renamedBranch,
      });
      passed = true;
    } finally {
      await finish(page, testInfo, context, passed);
    }
  });

  test('2. La licencia pasa a otra sucursal entre la consulta y el botón: branch_mismatch, el destino nuevo y otra aceptación', async ({
    page,
  }, testInfo) => {
    test.setTimeout(300000);
    let context: Context | null = null;
    let passed = false;
    try {
      context = await prepare(page, 'Administración sucursal cambiada');
      const { cloud, control, serverID } = context;
      const ui = screen(page);
      const target = await readyToConnect(page, context, 'Sucursal Norte');

      // Otra sucursal de la misma cuenta, y el propietario le pasa la licencia mientras la pantalla sigue abierta.
      const southBranch = 'Sucursal Sur';
      const southName = `${target.accountName} — ${southBranch}`;
      const south = cloud.createBranch(target.account, southBranch, randomUUID());
      cloud.setBranchLicense(target.branch, randomUUID());
      cloud.setBranchLicense(south, target.licenseID);
      await expect(ui.lines).toHaveText(texts.ready(target.name));

      // «Aceptar y conectar» con el destino de antes: branch_mismatch. Se dice, se vuelve a consultar y se muestra el
      // destino nuevo con su aviso y la línea que lo dice; no se conecta.
      const beforeLink = cloud.logPosition();
      await ui.connect.click();
      await expect(notice(page, texts.branchMismatch)).toBeVisible({ timeout: 90000 });
      await expectState(page, 'ready');
      await expect(ui.lines).toHaveText(texts.ready(southName), { timeout: 90000 });
      await expectTargetNotice(page, southName);
      await expect(ui.changed).toHaveText(texts.branchChanged);
      await expect(ui.connect).toBeEnabled();
      await dismissNotices(page);
      await cloudShot(page, testInfo, 'n31-sucursal-cambiada-destino-nuevo');
      // Esperar un poco más: la pantalla no vuelve a conectar sola.
      await page.waitForTimeout(3000);
      const rejected = cloud.requestsSince(beforeLink);
      expect(requestsOf(rejected, serverID, '/api/v1/links/auto').length).toBe(1);
      expect(requestsOf(rejected, serverID, '/api/v1/links/auto', '409').length).toBe(1);
      expect(
        requestsOf(rejected, serverID, '/api/v1/links/auto/check', '200').length,
      ).toBeGreaterThanOrEqual(1);
      expect((await autoStatus(control)).linked).toBe(false);
      expect(cloud.branchListing(target.branch)).toMatch(/Vinculación:\s+ninguna/);
      expect(cloud.branchListing(south)).toMatch(/Vinculación:\s+ninguna/);
      const failedAudit = await lastAudit(control, 'cloud.link_failed');
      expect(failedAudit?.after_state).toMatchObject({
        method: 'auto',
        intent: 'connect',
        code: 'CLOUD_AUTO_TARGET_CHANGED',
        cloud_code: 'branch_mismatch',
        target: { branch_id: target.branch, branch_name: 'Sucursal Norte' },
      });
      expect((await autoStatus(control)).check?.target?.branch_id).toBe(south);

      // La persona acepta el destino nuevo: conecta a la sucursal nueva.
      const beforeAccept = cloud.logPosition();
      await ui.connect.click();
      await expect(notice(page, texts.linked(southName))).toBeVisible({ timeout: 90000 });
      await expect(page.getByTestId('cloud-connected')).toHaveText(`Conectado a ${southName}`);
      expect(
        requestsOf(cloud.requestsSince(beforeAccept), serverID, '/api/v1/links/auto', '200').length,
      ).toBe(1);
      expect(cloud.branchListing(south)).toMatch(
        new RegExp(`Vinculación:\\s+instalación ${serverID},`),
      );
      expect((await lastAudit(control, 'cloud.linked'))?.after_state).toMatchObject({
        method: 'auto',
        target: { branch_id: south, branch_name: southBranch },
        branch_id: south,
        branch_name: southBranch,
      });
      passed = true;
    } finally {
      await finish(page, testInfo, context, passed);
    }
  });
});
