import { execFileSync } from 'node:child_process';
import {
  closeSync,
  existsSync,
  mkdirSync,
  mkdtempSync,
  openSync,
  readSync,
  rmSync,
  statSync,
} from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { expect } from '@playwright/test';
import type { Locator, Page, TestInfo } from '@playwright/test';
import { admin } from './license-flow';
import type { ControlTerminal } from './license-flow';
import { acceptanceTimezone } from './native-driver';

// Etapa N2 (Fase B, N2-D10): la nube local de la N1 (ADEL POS Cloud 1.0.0 con su propio clúster, API en
// 127.0.0.1:8720) para la especificación de Configuración › Reportes en línea. La carpeta llega por
// ADEL_BROWSER_CLOUD_DIR (la ponen scripts/browser-tests.py con ADEL_NUBE_LOCAL y el arnés aislado con --nube, que
// también la arrancan y al final la dejan vacía y detenida); sin ella la especificación se omite. Todo pasa por su guion
// nube.sh (manual de la nube local, §4 y §6): crear la cuenta, la sucursal con el license_id de la licencia del Go
// temporal y la clave de conexión, ver lo que recibió y apagar o encender su API para «sin conexión».
//
// La clave de conexión nunca se imprime: no va en los mensajes de error (solo se repite stderr, nunca la salida de
// nube.sh), ni en la bitácora de la prueba, ni en los adjuntos de Playwright (las capturas la tapan con `mask`).
// Nunca se habla con cloud.sicrat.com: la dirección es siempre la de loopback de la nube local.
//
// Etapa N3 (Fase D, N3-D15 y N3-D16): la nube local es ADEL POS Cloud 1.1.0 (los mismos puertos, más su panel en 8722)
// y su guion agrega lo que pide la conexión automática: la bandera «Conexión automática» de la sucursal, aprobar o
// rechazar una solicitud de reemplazo por la API del panel (como el propietario), suspender o reactivar la sucursal
// (por SQL) y la cuenta, vaciar los límites por dirección (api-reiniciar) y el simulador de punto de venta de la nube
// como «la otra computadora» (CloudSimulator). La conexión automática no usa clave: ninguna de estas órdenes la imprime.
//
// Etapa N3.1: la nube local es ADEL POS Cloud 1.1.1 (los mismos puertos), con dos órdenes más para confirmar el destino
// por el branch_id: renombrar la sucursal (por SQL) y cambiar la licencia registrada en una sucursal.

export const localCloudAddress = 'http://127.0.0.1:8720';

export const localCloudSkipReason =
  'Sin la nube local (ADEL_BROWSER_CLOUD_DIR): se omite la prueba de Reportes en línea contra la nube.';

export function localCloudFolder() {
  const folder = process.env.ADEL_BROWSER_CLOUD_DIR;
  return folder ? folder : null;
}

const uuidPattern = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/;

export interface CloudRequest {
  method: string;
  path: string;
  status: string;
  serverID: string;
}

export class LocalCloud {
  readonly folder: string;
  private readonly script: string;
  private readonly apiLog: string;

  constructor(folder: string) {
    this.folder = folder;
    this.script = join(folder, 'nube.sh');
    this.apiLog = join(folder, 'registros/api.log');
    if (!existsSync(this.script)) {
      throw new Error(
        `ADEL_BROWSER_CLOUD_DIR no es la carpeta de la nube local: falta ${this.script}`,
      );
    }
  }

  // Una orden de nube.sh. Si falla, el error lleva solo el final de stderr: la salida puede traer una clave.
  private run(args: string[]) {
    try {
      return execFileSync(this.script, args, {
        cwd: this.folder,
        encoding: 'utf8',
        stdio: ['ignore', 'pipe', 'pipe'],
        timeout: 120000,
      });
    } catch (error) {
      const stderr = String((error as { stderr?: unknown }).stderr ?? '').trim();
      throw new Error(`nube.sh ${args.slice(0, 2).join(' ')} falló: ${stderr.slice(-400)}`);
    }
  }

  private identifier(output: string, what: string) {
    const value = /Identificador:\s*([0-9a-f-]{36})/.exec(output)?.[1];
    if (!value || !uuidPattern.test(value)) {
      throw new Error(`La nube local no devolvió el identificador de ${what}.`);
    }
    return value;
  }

  // La API responde y es la de pruebas (entorno test).
  async expectRunning() {
    let health: unknown = null;
    try {
      const response = await fetch(`${localCloudAddress}/api/health`, {
        signal: AbortSignal.timeout(5000),
      });
      health = await response.json();
    } catch {
      health = null;
    }
    const answer = health as { status?: string; environment?: string } | null;
    if (answer?.status !== 'ok' || answer.environment !== 'test') {
      throw new Error(
        `La nube local de ADEL_BROWSER_CLOUD_DIR no responde en ${localCloudAddress} (nube.sh iniciar).`,
      );
    }
  }

  createAccount(name: string) {
    return this.identifier(
      this.run(['admin', 'cuenta-crear', '--nombre', name, '--correo', 'pruebas@example.com']),
      'la cuenta',
    );
  }

  // Solo la instalación con esa licencia (license_id) puede vincularse a la sucursal.
  createBranch(account: string, name: string, licenseID: string) {
    return this.identifier(
      this.run([
        'admin',
        'sucursal-crear',
        '--cuenta',
        account,
        '--nombre',
        name,
        '--licencia',
        licenseID,
      ]),
      'la sucursal',
    );
  }

  // La clave de conexión de la sucursal (un solo uso, 24 h). Nunca se imprime ni se guarda en un archivo.
  linkCode(branch: string) {
    const output = this.run(['admin', 'clave-generar', '--sucursal', branch]);
    const code = /Clave de conexión:\s*(CLD-[0-9A-Z]{4}-[0-9A-Z]{4}-[0-9A-Z]{4})/.exec(output)?.[1];
    if (!code) {
      throw new Error('La nube local no dio una clave de conexión.');
    }
    return code;
  }

  // El bloque de la sucursal en «admin listar» (vinculación, carga inicial, cuarentena), sin claves.
  branchListing(branch: string) {
    const listing = this.run(['admin', 'listar']);
    const block = listing
      .split(/\n(?=\s*Sucursal: |Cuenta: )/)
      .find(
        (part) =>
          new RegExp(`Identificador:\\s+${branch}\\b`).test(part) && part.includes('Sucursal: '),
      );
    if (!block) {
      throw new Error(`La sucursal ${branch} no aparece en «admin listar».`);
    }
    return block.trim();
  }

  // «admin registros»: los registros que recibió la sucursal, por tipo.
  records(branch: string) {
    return this.run(['admin', 'registros', '--sucursal', branch]).trim();
  }

  // La nube «se cae» (conexión rechazada al instante) y vuelve (manual de la nube local, §5).
  stopAPI() {
    this.run(['api-detener']);
  }

  startAPI() {
    this.run(['api-iniciar']);
  }

  // Etapa N3 (N3-D15): reinicia la API para vaciar sus límites por dirección (viven en su memoria; todas las pruebas
  // salen de 127.0.0.1 y una corrida con dos motores pasaría de 10 vinculaciones por hora). Los datos se quedan.
  restartAPI() {
    this.run(['api-reiniciar']);
  }

  // La bandera «Conexión automática» de la sucursal (nace encendida).
  setAutoLink(branch: string, enabled: boolean) {
    this.run([
      'admin',
      'sucursal-auto',
      '--sucursal',
      branch,
      '--estado',
      enabled ? 'encendida' : 'apagada',
    ]);
  }

  // Etapa N3.1: el nombre de la sucursal cambia y su branch_id no (por SQL, como las pruebas de la nube 1.1.1).
  renameBranch(branch: string, name: string) {
    this.run(['sucursal-renombrar', '--sucursal', branch, '--nombre', name]);
  }

  // Etapa N3.1: el license_id registrado en la sucursal (adelcloud admin sucursal-licencia). Mover una licencia a otra
  // sucursal es quitársela a la suya (con otro license_id) y registrarla en la otra.
  setBranchLicense(branch: string, licenseID: string) {
    this.run(['admin', 'sucursal-licencia', '--sucursal', branch, '--licencia', licenseID]);
  }

  // Las solicitudes de reemplazo abiertas de la sucursal (pendientes o aprobadas sin vencer; una rechazada ya no sale),
  // como las ve el propietario en su panel: estado, server_id y cuántas veces se pidió.
  replacements(branch: string) {
    const output = this.run(['reemplazos', '--sucursal', branch]);
    const items: { status: string; serverID: string; requests: number }[] = [];
    for (const block of output.split(/\n(?=Solicitud: )/)) {
      const status = /^Solicitud: (\w+)/m.exec(block)?.[1];
      const serverID = /server_id: ([0-9a-f-]{36})/.exec(block)?.[1];
      const requests = Number(/veces: (\d+)/.exec(block)?.[1] ?? '0');
      if (status && serverID) items.push({ status, serverID, requests });
    }
    return items;
  }

  // Aprueba o rechaza la solicitud pendiente por la API del panel, como el propietario (aprobar confirma con el nombre).
  approveReplacement(branch: string) {
    this.run(['reemplazo-aprobar', '--sucursal', branch]);
  }

  rejectReplacement(branch: string) {
    this.run(['reemplazo-rechazar', '--sucursal', branch]);
  }

  // La sucursal suspendida o activa (por SQL: la nube 1.1.0 no tiene orden para eso) y la cuenta (su orden de admin).
  suspendBranch(branch: string) {
    this.run(['sucursal-suspender', '--sucursal', branch]);
  }

  reactivateBranch(branch: string) {
    this.run(['sucursal-reactivar', '--sucursal', branch]);
  }

  suspendAccount(account: string) {
    this.run(['admin', 'cuenta-suspender', '--cuenta', account]);
  }

  reactivateAccount(account: string) {
    this.run(['admin', 'cuenta-reactivar', '--cuenta', account]);
  }

  // «La otra computadora» (N3-D15): una instalación del simulador de punto de venta de la nube, en una carpeta
  // temporal propia, con la licencia de desarrollo de ese license_id y esa revisión. La revisión debe ser menor que la de
  // la licencia del Go que pedirá el cambio (si no, la nube le respondería license_invalid, stale_revision).
  simulator(licenseID: string, revision: number) {
    const folder = mkdtempSync(join(tmpdir(), 'adel-nube-sim-'));
    const installation = join(folder, 'instalacion');
    const simulate = (args: string[]) =>
      this.run(['sim', args[0]!, ...args.slice(1), '--carpeta', installation]);
    try {
      const created = this.run(['sim', 'identidad', 'crear', '--carpeta', installation]);
      const serverID = /server_id:\s+([0-9a-f-]{36})/.exec(created)?.[1];
      if (!serverID) throw new Error('El simulador no dio su server_id.');
      simulate([
        'licencia-dev',
        '--cloud-dias',
        '30',
        '--licencia',
        licenseID,
        '--revision',
        String(revision),
      ]);
      return new CloudSimulator(serverID, simulate, () =>
        rmSync(folder, { recursive: true, force: true }),
      );
    } catch (error) {
      rmSync(folder, { recursive: true, force: true });
      throw error;
    }
  }

  // El tamaño del registro de peticiones de la API: el punto desde el que se leen las peticiones nuevas.
  logPosition() {
    return existsSync(this.apiLog) ? statSync(this.apiLog).size : 0;
  }

  // Las peticiones que recibió la API desde esa posición (método, ruta, código y server_id; el registro nunca guarda
  // el contenido de lo que llega).
  requestsSince(position: number): CloudRequest[] {
    if (!existsSync(this.apiLog)) return [];
    const size = statSync(this.apiLog).size;
    if (size <= position) return [];
    const buffer = Buffer.alloc(size - position);
    const descriptor = openSync(this.apiLog, 'r');
    try {
      readSync(descriptor, buffer, 0, buffer.length, position);
    } finally {
      closeSync(descriptor);
    }
    const requests: CloudRequest[] = [];
    for (const line of buffer.toString('utf8').split('\n')) {
      if (!line.includes('msg=petición')) continue;
      const field = (name: string) =>
        (new RegExp(`(?:^|\\s)${name}=("[^"]*"|\\S+)`).exec(line)?.[1] ?? '').replace(/"/g, '');
      requests.push({
        method: field('method'),
        path: field('path'),
        status: field('status'),
        serverID: field('server_id'),
      });
    }
    return requests;
  }
}

// Una instalación del simulador de la nube (LocalCloud.simulator): se conecta sola a la sucursal de su license_id y
// después dice lo que le reporta la nube (por ejemplo, que otra computadora la reemplazó).
export class CloudSimulator {
  constructor(
    readonly serverID: string,
    private readonly simulate: (args: string[]) => string,
    private readonly cleanup: () => void,
  ) {}

  // vincular-auto: consulta, da el aviso por aceptado y vincula sin clave.
  linkAutomatically() {
    const output = this.simulate(['vincular-auto', '--url', localCloudAddress]);
    if (!output.includes('Instalación vinculada con la sucursal')) {
      throw new Error('El simulador no se conectó a la sucursal.');
    }
  }

  // «estado»: lo local y lo que reporta la nube (sin claves: la conexión automática no las usa).
  status() {
    return this.simulate(['estado']);
  }

  remove() {
    this.cleanup();
  }
}

// Captura de la pantalla con la clave tapada, solo si ADEL_BROWSER_CLOUD_SHOTS dice dónde (fuera del repositorio): la
// corrida normal no deja capturas. Con un diálogo abierto, solo la ventana (`fullPage: false`).
export async function cloudShot(
  page: Page,
  testInfo: TestInfo,
  name: string,
  options: { fullPage?: boolean } = {},
) {
  const directory = process.env.ADEL_BROWSER_CLOUD_SHOTS;
  if (!directory) return;
  mkdirSync(directory, { recursive: true });
  // El puntero fuera de los botones (sin el resaltado de «Conectar» o «Desconectar» que se acaban de pulsar).
  await page.mouse.move(4, (page.viewportSize()?.height ?? 900) - 4);
  await page.evaluate(() => window.scrollTo(0, 0));
  // Los avisos entran con una animación corta.
  await page.waitForTimeout(400);
  await page.screenshot({
    path: join(directory, `${testInfo.project.name}-${name}.png`),
    fullPage: options.fullPage ?? true,
    mask: [linkCodeField(page)],
  });
}

// La captura de una prueba que falló, también con la clave tapada (la automática de Playwright está apagada en la
// especificación: podría mostrar la clave escrita).
export async function failureShot(page: Page, testInfo: TestInfo) {
  const path = testInfo.outputPath('fallo.png');
  await page.screenshot({ path, fullPage: true, mask: [linkCodeField(page)] });
  await testInfo.attach('fallo', { path, contentType: 'image/png' });
}

export function linkCodeField(page: Page): Locator {
  return page.getByTestId('cloud-link-code');
}

// La fecha que muestra la pantalla para ese instante (licenseDate de services/license.ts), en el navegador de la prueba.
export function screenDate(page: Page, instant: string) {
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

// Si la prueba se quedó a medias con la sucursal vinculada, la desconecta por la API (solo aquí si la nube no responde).
export async function unlinkIfLinked(control: ControlTerminal) {
  await control.expectOK('POST', 'auth/login', admin);
  const status = await control.request('GET', 'cloud/status');
  if (status.status !== 200 || !(status.body as { linked?: boolean }).linked) return;
  let result = await control.request('POST', 'cloud/unlink', { confirmed: true });
  if (result.status !== 200) {
    result = await control.request('POST', 'cloud/unlink', { confirmed: true, force: true });
  }
  expect(result.status, `POST cloud/unlink: ${JSON.stringify(result.body)}`).toBe(200);
}
