import { execFileSync } from 'node:child_process';
import { createHash, randomUUID } from 'node:crypto';
import { existsSync, mkdtempSync, readFileSync, rmSync, statSync, writeFileSync } from 'node:fs';
import { request as httpsRequest } from 'node:https';
import { tmpdir } from 'node:os';
import { basename, dirname, extname, isAbsolute, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import type { Page } from '@playwright/test';
import {
  cancelPairingRequest,
  claimPairing,
  pairingState,
  renamePairingRequest,
  requestPairingCode,
  serverIdentifier,
  validPairingAddress,
} from './pairing';
import type { PairingSession } from './pairing';

// Servidor Go temporal de la aceptación. Por omisión el puerto 8183; ADEL_BROWSER_SERVER_URL permite
// ejecutar dos aceptaciones aisladas a la vez con servidores temporales en otros puertos locales.
const defaultServerURL = process.env.ADEL_BROWSER_SERVER_URL ?? 'http://127.0.0.1:8183';

// Zona horaria del establecimiento que el puente configura en cada base temporal nueva (POST setup).
export const acceptanceTimezone = 'America/Monterrey';

// Etapa 9G (§5.1): el puente se identifica como lo hace Rust (with_client_headers de api.rs): la versión de la
// aplicación (la de config/product.json, que sync-metadata copia a Cargo.toml) y el tipo de cliente.
const clientHeaders = {
  'X-Client-Version': (
    JSON.parse(readFileSync(new URL('../src/generated/product.json', import.meta.url), 'utf8')) as {
      version: string;
    }
  ).version,
  'X-Client-Kind': 'desktop',
};

// Terminal temporal que esta misma corrida de Playwright configuró, una por Go temporal (por su token de
// aprovisionamiento). La aceptación corre con un solo worker: cuando varias especificaciones comparten la base temporal
// (por ejemplo restaurant.spec.ts e inventory.spec.ts en la corrida completa), la primera configura el establecimiento
// y el catálogo mínimo, y las siguientes reutilizan esa terminal en lugar de rechazar la base. Una base configurada por
// otra corrida se sigue rechazando.
//
// Etapa M1 (Fase E, §5.8): la terminal se guarda en un archivo junto al token de aprovisionamiento del Go temporal
// (en la carpeta de esa corrida, que el arranque de las pruebas borra al terminar), con el PID del proceso principal de
// Playwright. Cuando una prueba falla, Playwright descarta su proceso de trabajo y abre otro, hijo del mismo proceso
// principal: con la terminal solo en memoria, el proceso nuevo no la conocía y todas las especificaciones siguientes
// fallaban en cascada con «La aceptación debe comenzar con una base sin configurar», aunque no tuvieran nada mal.
// `ready` dice si la primera especificación terminó de preparar la base (la licencia de prueba y el catálogo mínimo).
interface PreparedTerminal {
  runner: number;
  device_id: string;
  device_token: string;
  ready: boolean;
}

function preparedTerminalFile(provisioningFile: string) {
  return join(dirname(provisioningFile), 'terminal-aceptacion.json');
}

function savedTerminal(provisioningFile: string): PreparedTerminal | undefined {
  let saved: PreparedTerminal;
  try {
    saved = JSON.parse(
      readFileSync(preparedTerminalFile(provisioningFile), 'utf8'),
    ) as PreparedTerminal;
  } catch {
    return undefined;
  }
  // Solo la terminal de esta corrida: el proceso de trabajo es hijo del proceso principal de Playwright.
  return saved.runner === process.ppid && saved.device_id && saved.device_token ? saved : undefined;
}

function saveTerminal(
  provisioningFile: string,
  terminal: { deviceID: string; deviceToken: string },
  ready: boolean,
) {
  const saved: PreparedTerminal = {
    runner: process.ppid,
    device_id: terminal.deviceID,
    device_token: terminal.deviceToken,
    ready,
  };
  writeFileSync(preparedTerminalFile(provisioningFile), JSON.stringify(saved), { mode: 0o600 });
}

// Exportación de reportes (etapa 9A, parte C1): simulación de la operación cerrada export_report de
// src-tauri/src/export.rs. Usa la misma lista cerrada de reportes (leída de export.rs) y la misma
// lista blanca de parámetros que Rust (la de reports_* en api.rs, sin paginación ni búsqueda, más
// paper para el PDF); pide el archivo a Go desde Node con las credenciales que solo conoce Node,
// valida el tipo exacto y la firma como Rust y simula el diálogo «Guardar como». Los bytes se quedan
// en Node (exports): el navegador recibe solo {result, file_name, size}, como con Rust.
const exportFormats: Record<string, { contentType: string; signature: Buffer; extension: string }> =
  {
    pdf: { contentType: 'application/pdf', signature: Buffer.from('%PDF-'), extension: '.pdf' },
    xlsx: {
      contentType: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
      signature: Buffer.from([0x50, 0x4b, 0x03, 0x04]),
      extension: '.xlsx',
    },
  };

export interface SimulatedExport {
  report: string;
  format: string;
  fileName: string;
  contentType: string;
  bytes: Buffer;
}

// Port de sanitize_file_name de export.rs: nombre base ASCII, sin punto inicial, extensión forzada
// y hasta 100 caracteres.
function sanitizeFileName(name: string, extension: string) {
  const base = name.split(/[/\\]/).pop() ?? '';
  let cleaned = base.replace(/[^A-Za-z0-9._ -]/g, '_');
  if (cleaned.toLowerCase().endsWith(extension)) {
    cleaned = cleaned.slice(0, cleaned.length - extension.length);
  }
  let stem = cleaned.replace(/^[. ]+|[. ]+$/g, '');
  if (/^[_-]*$/.test(stem)) stem = 'reporte';
  stem = stem.slice(0, 100 - extension.length).replace(/[. ]+$/, '');
  return `${stem}${extension}`;
}

// Menú nativo (etapa 9C, fase C): simulación de las operaciones cerradas menu_subscribe y
// menu_set_state de src-tauri/src/menu.rs. Lee la misma lista cerrada MENU_ACTIONS de menu.rs (las
// entradas conservan la forma `MenuAction { id: "…", … }`), rechaza como Rust cualquier
// identificador fuera de ella y entrega los eventos por el canal con el mismo mensaje
// `{ action }`. La prueba «elige» una opción con clickMenu(id): como en el menú real, una opción
// deshabilitada no se puede elegir.
function readMenuActions() {
  const source = readFileSync(new URL('../src-tauri/src/menu.rs', import.meta.url), 'utf8');
  const start = source.indexOf('pub const MENU_ACTIONS');
  const block = source.slice(start, source.indexOf('];', start));
  return new Set(
    [...block.matchAll(/MenuAction\s*\{\s*id:\s*"([a-z_.]+)"/g)].map((match) => match[1]!),
  );
}

// Etapa 9F (§3): las pruebas solo corren contra un servidor que se declara en modo de pruebas
// (`test_mode` de la configuración, que exige una base desechable adel_pos_test_*). Así un
// ADEL_BROWSER_SERVER_URL equivocado nunca escribe en una instalación real. Se exporta solo para
// probar el rechazo con un servidor simulado (src/testing/requireTestServer.test.ts).
export async function requireTestServer(url = defaultServerURL) {
  let testMode = false;
  try {
    const response = await fetch(`${url}/api/v1/version`);
    const version = (await response.json()) as { test_mode?: unknown };
    testMode = response.ok && version.test_mode === true;
  } catch {
    testMode = false;
  }
  if (!testMode) {
    throw new Error('Las pruebas solo corren contra un servidor en modo de pruebas');
  }
}

// Etapa 9G, fase C (§4.3): una segunda terminal en otro contexto del navegador usa su propia credencial de
// dispositivo (enrolada por la prueba) en lugar de la terminal que configuró la base.
export interface DriverOptions {
  terminal?: { deviceID: string; deviceToken: string };
  // Etapa 9H (fase D): otro servidor temporal (la base limpia de ADEL_BROWSER_CLEAN_SERVER_URL, para la
  // importación completa del sistema anterior) con su propio token de aprovisionamiento. Sin catálogo mínimo
  // (`catalog: false`), la base queda como la deja el asistente inicial.
  server?: { url: string; provisioning: string };
  catalog?: boolean;
  // Etapa L1 (Fase E): con `license: false` la base nueva queda sin activar (la especificación de la activación).
  license?: boolean;
}

// Servidor temporal con una base limpia (etapa 9H, fase D): solo lo usa workflow-stage9h-migration.spec.ts para el
// camino completo de la importación. Lo arrancan scripts/browser-tests.py, scripts/windows/dev.mjs y el arnés aislado.
export function cleanServer(): { url: string; provisioning: string } | null {
  const url = process.env.ADEL_BROWSER_CLEAN_SERVER_URL;
  const provisioning = process.env.ADEL_BROWSER_CLEAN_PROVISIONING;
  return url && provisioning ? { url, provisioning } : null;
}

// --- Etapa L1 (Fase E): la licencia del Go temporal ---------------------------------------------------------------
//
// Con la puerta de la licencia (Fase C), un Go temporal sin licencia queda «Sin activar»: rechaza la captura, la
// administración y emparejar. Este es **el único lugar** donde las pruebas lo activan: al configurar una base nueva,
// installDriver entra como el administrador del asistente e importa una licencia de prueba (POST license/import), antes
// de preparar el catálogo. La licencia la firma `license-test issue` (Fase B) con las llaves de prueba de vectors.json
// para la identidad de ese Go temporal; nunca se llama a un servidor de licencias real. El Go temporal debe confiar en
// esas llaves (ADEL_TEST_LICENSE_TRUST, que ponen scripts/browser-tests.py y el arnés aislado); si no, la importación
// falla y la prueba lo dice.
//
// La licencia de las especificaciones es perpetua y con cupos holgados (20 de cada uno): las que no tratan de la
// licencia nunca se quedan sin cupo. Las de la etapa L1 importan otras y al terminar dejan una así.

const repositoryRoot = fileURLToPath(new URL('../../', import.meta.url));
export const licenseVectors = join(repositoryRoot, 'contracts/licencias/v1/fixtures/vectors.json');
export const defaultTestLicense = [
  '--type',
  'perpetual',
  '--plan',
  'premium',
  '--cash-registers',
  '20',
  '--order-takers',
  '20',
  '--kitchen-displays',
  '20',
  '--licensee',
  'Restaurante de aceptación',
];
const licenseCapability = 'license-v1';
let builtLicenseTool = '';

// licenseTool es la orden license-test: la que indica ADEL_BROWSER_LICENSE_TOOL o, si no, una compilada una sola vez por
// proceso en una carpeta temporal (solo de pruebas: nunca llega a un instalador).
function licenseTool() {
  const configured = process.env.ADEL_BROWSER_LICENSE_TOOL;
  if (configured) return configured;
  if (builtLicenseTool === '') {
    const folder = mkdtempSync(join(tmpdir(), 'adel-license-tool-'));
    const output = join(folder, process.platform === 'win32' ? 'license-test.exe' : 'license-test');
    execFileSync('go', ['build', '-o', output, './cmd/license-test'], {
      cwd: join(repositoryRoot, 'backend'),
      stdio: ['ignore', 'pipe', 'pipe'],
    });
    builtLicenseTool = output;
  }
  return builtLicenseTool;
}

// issueTestLicense firma un .lic de prueba para la instalación de esa carpeta identity y devuelve su texto (JWS).
export function issueTestLicense(identityDirectory: string, args: string[] = defaultTestLicense) {
  const output = execFileSync(
    licenseTool(),
    ['issue', '--identity', identityDirectory, '--fixtures', licenseVectors, ...args],
    { env: { ...process.env, ADEL_TEST_MODE: '1' }, stdio: ['ignore', 'pipe', 'pipe'] },
  ).toString();
  const line = output.trim().split('\n').pop() ?? '';
  const event = JSON.parse(line) as { event?: string; output?: string; message?: string };
  if (event.event !== 'issued' || !event.output) {
    throw new Error(`license-test issue no emitió la licencia: ${event.message ?? line}`);
  }
  return event.output;
}

// Etapa L2 (Fase B): issueTestUnlock firma un desbloqueo de hora (.unlock, contrato de licencias §9.3) con
// `license-test unlock` para la instalación de esa carpeta identity y su licencia vigente (la de licencia/estado.json),
// con las llaves de prueba de vectors.json. args son las opciones de la orden: --issued-at (RFC 3339 o un desfase desde
// la hora real, por ejemplo «-3h»), --unlock-id o --case (valid, other-installation, other-activation, expired,
// untrusted-key, altered o invalid-content). Devuelve el texto del archivo y su unlock_id.
export function issueTestUnlock(identityDirectory: string, args: string[] = []) {
  const output = execFileSync(
    licenseTool(),
    ['unlock', '--identity', identityDirectory, '--fixtures', licenseVectors, ...args],
    { env: { ...process.env, ADEL_TEST_MODE: '1' }, stdio: ['ignore', 'pipe', 'pipe'] },
  ).toString();
  const line = output.trim().split('\n').pop() ?? '';
  const event = JSON.parse(line) as {
    event?: string;
    output?: string;
    unlock_id?: string;
    message?: string;
  };
  if (event.event !== 'unlock' || !event.output || !event.unlock_id) {
    throw new Error(`license-test unlock no firmó el desbloqueo: ${event.message ?? line}`);
  }
  return { text: event.output, unlockID: event.unlock_id };
}

// Reloj simulado del Go temporal (ADEL_TEST_CLOCK_FILE, Fase A): un desfase con formato de duración de Go («-2h»). Nunca
// se cambia la hora de la Mac. Vacío: sin desfase.
export function setServerClockOffset(offset: string) {
  const filename = process.env.ADEL_BROWSER_CLOCK_FILE;
  if (!filename) {
    throw new Error('El Go temporal no tiene reloj simulado (ADEL_BROWSER_CLOCK_FILE).');
  }
  writeFileSync(filename, offset);
}

export function serverClockAvailable() {
  return !!process.env.ADEL_BROWSER_CLOCK_FILE;
}

// Servidor de licencias simulado (license-test server, en loopback y con TLS): sus controles de prueba (§ «Fase B» del
// avance), por ejemplo `/_prueba/hora` o `/_prueba/siguiente-error`.
export function simulatedLicenseServer() {
  const url = process.env.ADEL_BROWSER_LICENSE_SERVER_URL;
  const ca = process.env.ADEL_BROWSER_LICENSE_CA;
  return url && ca ? { url, ca } : null;
}

export function licenseServerControl(path: string, body?: unknown) {
  const server = simulatedLicenseServer();
  if (!server) {
    throw new Error('No hay servidor de licencias simulado (ADEL_BROWSER_LICENSE_SERVER_URL).');
  }
  const target = new URL(path, server.url);
  if (target.hostname !== '127.0.0.1' && target.hostname !== '::1' && target.hostname !== '[::1]') {
    throw new Error('El servidor de licencias simulado solo escucha en loopback.');
  }
  const payload = body === undefined ? undefined : JSON.stringify(body);
  return new Promise<{ status: number; body: unknown }>((resolve, reject) => {
    const outgoing = httpsRequest(
      target,
      {
        method: payload === undefined ? 'GET' : 'POST',
        ca: readFileSync(server.ca),
        headers: payload === undefined ? {} : { 'Content-Type': 'application/json' },
      },
      (response) => {
        const chunks: Buffer[] = [];
        response.on('data', (chunk: Buffer) => chunks.push(chunk));
        response.on('end', () => {
          const text = Buffer.concat(chunks).toString('utf8');
          let parsed: unknown = text;
          try {
            parsed = text === '' ? null : JSON.parse(text);
          } catch {
            parsed = text;
          }
          resolve({ status: response.statusCode ?? 0, body: parsed });
        });
      },
    );
    outgoing.on('error', reject);
    if (payload !== undefined) outgoing.write(payload);
    outgoing.end();
  });
}

// Tercer Go temporal, con una base limpia y **sin activar** (etapa L1): solo lo usa la especificación de la activación
// (installDriver con `license: false`). Lo arrancan scripts/browser-tests.py y el arnés aislado; sin él, esas pruebas se
// omiten.
export function unlicensedServer(): { url: string; provisioning: string } | null {
  const url = process.env.ADEL_BROWSER_UNLICENSED_SERVER_URL;
  const provisioning = process.env.ADEL_BROWSER_UNLICENSED_PROVISIONING;
  return url && provisioning ? { url, provisioning } : null;
}

// Port de suggested_request_name de license_files.rs.
function suggestedRequestName(filename: string) {
  const base = filename.split(/[/\\]/).pop() ?? '';
  const cleaned = base.replace(/[^A-Za-z0-9._-]/g, '_');
  let stem = cleaned.endsWith('.licreq') ? cleaned.slice(0, -'.licreq'.length) : cleaned;
  stem = stem.replace(/^[._]+|[._]+$/g, '');
  if (stem === '') stem = 'solicitud-licencia';
  return `${stem.slice(0, 100 - '.licreq'.length)}.licreq`;
}

export interface SavedLicenseRequest {
  action: string;
  fileName: string;
  content: string;
}

export async function installDriver(page: Page, options: DriverOptions = {}) {
  const serverURL = options.server?.url ?? defaultServerURL;
  await requireTestServer(serverURL);
  let fullscreen = true;
  const menuActions = readMenuActions();
  let menuChannel: number | null = null;
  let menuIndex = 0;
  let menuEnabled = new Set<string>(['view.fullscreen', 'help.shortcuts', 'help.about']);
  let menuPrecheckName = 'precheck';
  // Etapa 9G (fase A): modalidad de la computadora que simulan installation_state,
  // set_installation_mode (la misma lista cerrada que installation.rs) y restart_application (recarga
  // la página, como el reinicio de la aplicación). setInstallation la cambia desde la prueba.
  const installationModes = ['server-terminal', 'server-only', 'terminal-only'] as const;
  type InstallationMode = (typeof installationModes)[number];
  const installation = {
    chosen: true,
    mode: 'server-terminal' as InstallationMode,
    serverDataKept: false,
    // Etapa 9G (fase B): terminal emparejada con el servidor temporal por pairing_* (abajo).
    paired: false,
    serverName: '',
  };
  function installationState() {
    const server = installation.mode !== 'terminal-only';
    return {
      chosen: installation.chosen,
      mode: installation.mode,
      server_configured: server || installation.paired,
      can_change: true,
      service_installed: true,
      service_enabled: server,
      server_data_kept: !server && installation.serverDataKept,
      paired: installation.paired,
      server_name: installation.paired ? installation.serverName : null,
    };
  }
  // Etapa 9G (fase B): simulación de pairing_start, pairing_status, pairing_rename, pairing_cancel y
  // pairing_forget de src-tauri/src/pairing.rs contra el servidor temporal (e2e/pairing.ts): misma lista
  // cerrada de direcciones, mismo compromiso y código. Aprobada la solicitud, la credencial reclamada
  // sustituye a la del puente (como el almacén seguro con la llave del servidor emparejado) y la
  // terminal queda emparejada.
  let pairingSession: PairingSession | null = null;
  // Etapa 9G (fase C): búsqueda en la red simulada (discovery_search y pairing_start_found de discovery.rs y
  // pairing.rs). «server» encuentra el servidor temporal con su identificador real; «none», nada; «blocked», la
  // red no permite buscar. La lista conserva las «direcciones» del lado del puente, como Rust.
  let discoveryMode: 'server' | 'none' | 'blocked' = 'server';
  let discovered: { id: string; name: string; paired: boolean }[] = [];
  function simulateDiscovery() {
    if (discoveryMode === 'blocked') {
      return {
        __bridgeRejection:
          'No se pudo buscar en la red local. Revisa que esta computadora esté conectada a la red del restaurante y que AD-EL POS tenga permiso de usar la red local; también puedes escribir la dirección.',
      };
    }
    discovered =
      discoveryMode === 'server'
        ? [
            {
              id: serverIdentifier(),
              name: 'Aceptación temporal — Computadora de pruebas',
              paired: installation.paired,
            },
          ]
        : [];
    return discovered;
  }
  function pairingView(session: PairingSession, state: string) {
    return {
      state,
      code: session.code,
      name: session.name,
      server_name: session.serverName,
      expires_at: session.expiresAt,
    };
  }
  async function simulatePairing(command: string, args: Record<string, unknown>) {
    if (command === 'pairing_start' || command === 'pairing_start_found') {
      if (installation.mode !== 'terminal-only' || installation.paired) {
        return { __bridgeRejection: 'Esta terminal ya está emparejada con un servidor.' };
      }
      const name = String(args.name ?? '').trim();
      // Elegida de la búsqueda: solo un identificador de la última lista (React nunca manda una dirección).
      if (command === 'pairing_start_found') {
        if (!discovered.some((server) => server.id === String(args.serverId ?? ''))) {
          return { __bridgeRejection: 'Esa computadora ya no aparece en la red. Vuelve a buscar.' };
        }
      } else if (!validPairingAddress(String(args.address ?? ''))) {
        return {
          __bridgeRejection:
            'La dirección debe ser de la red local del restaurante (por ejemplo 192.168.1.20 o caja.local).',
        };
      }
      if (name === '' || name.length > 80) {
        return {
          __bridgeRejection: 'Escribe un nombre para esta terminal (máximo 80 caracteres).',
        };
      }
      try {
        pairingSession = await requestPairingCode(name, 'macOS');
      } catch (error) {
        return { __bridgeRejection: error instanceof Error ? error.message : String(error) };
      }
      return pairingView(pairingSession, 'pending');
    }
    const session = pairingSession;
    if (command === 'pairing_forget') {
      installation.paired = false;
      installation.serverName = '';
      return null;
    }
    if (!session) {
      if (command === 'pairing_cancel') return null;
      return { __bridgeRejection: 'No hay un emparejamiento en curso. Pide un código nuevo.' };
    }
    if (command === 'pairing_cancel') {
      pairingSession = null;
      await cancelPairingRequest(session);
      return null;
    }
    if (command === 'pairing_rename') {
      const reply = await renamePairingRequest(session, String(args.name ?? ''));
      if (reply.status !== 200) {
        const error = reply.body.error as { message?: string } | undefined;
        return { __bridgeRejection: error?.message ?? 'No se pudo cambiar el nombre.' };
      }
      session.name = String(reply.body.name);
      return pairingView(session, 'pending');
    }
    const state = await pairingState(session);
    if (state !== 'approved') {
      return pairingView(session, state);
    }
    const claimed = await claimPairing(session);
    pairingSession = null;
    if (claimed.status !== 200) {
      const error = claimed.body.error as { message?: string } | undefined;
      return { __bridgeRejection: error?.message ?? 'No se pudo emparejar esta terminal.' };
    }
    deviceID = String(claimed.body.device_id);
    deviceToken = String(claimed.body.device_token);
    sessionToken = '';
    installation.paired = true;
    installation.serverName = String(claimed.body.server_name);
    session.name = String(claimed.body.name);
    return pairingView(session, 'paired');
  }
  let streamGeneration = 0;
  const streams = new Map<number, AbortController>();
  page.on('close', () => {
    for (const stream of streams.values()) stream.abort();
  });
  // Sustitución exclusiva de IPC para la aceptación del WebView. Los secretos se quedan
  // en Node; el navegador recibe el mismo contrato saneado que devuelve Rust.
  let deviceID = '';
  let deviceToken = '';
  let sessionToken = '';
  const provisioningFile = options.server?.provisioning ?? process.env.ADEL_BROWSER_PROVISIONING!;
  const provisioning = readFileSync(provisioningFile, 'utf8').trim();
  // Etapa L1: la carpeta identity del Go temporal (junto a su token, como en e2e/pairing.ts), para firmarle licencias.
  const identityDirectory = join(dirname(provisioningFile), 'identity');
  const rust = readFileSync(new URL('../src-tauri/src/api.rs', import.meta.url), 'utf8');
  // pair: los dos nombres de una ruta con dos identificadores (etapa M1, «Quitar mesa» de una unión: la unión y la
  // mesa viajan juntas como «unión/mesa», resource_pair de api.rs).
  const routes = new Map<string, { method: string; path: string; pair?: [string, string] }>();
  for (const match of rust.matchAll(
    /"([a-z_]+)"\s*=>\s*\{?\s*Some\(\(\s*Method::(\w+),\s*"([^"]+)"\s*\)\)/g,
  )) {
    const [, operation, method, route] = match;
    if (!operation || !method || !route) continue;
    routes.set(operation, { method, path: route });
  }
  // rustfmt escribe algunas entradas con llaves (`"op" => { (Method::GET, format!(…)) }` o
  // `"op" => { Some((Method::POST, "…")) }`): las dos expresiones aceptan ambas formas para que el
  // puente conozca todas las rutas de la lista cerrada.
  for (const match of rust.matchAll(
    /"([a-z_]+)"\s*=>\s*\{?\s*\(\s*Method::(\w+),\s*format!\("([^"]+)"\)/g,
  )) {
    const [, operation, method, route] = match;
    if (!operation || !method || !route) continue;
    routes.set(operation, { method, path: route });
  }
  for (const match of rust.matchAll(
    /operation == "([a-z_]+)" \{\s*let \((\w+), (\w+)\) = resource_pair\(id\)\?;\s*return Ok\(\(\s*Method::(\w+),\s*format!\("([^"]+)"\)/g,
  )) {
    const [, operation, first, second, method, route] = match;
    if (!operation || !first || !second || !method || !route) continue;
    routes.set(operation, { method, path: route, pair: [first, second] });
  }
  const exportSource = readFileSync(new URL('../src-tauri/src/export.rs', import.meta.url), 'utf8');
  const exportableStart = exportSource.indexOf('const EXPORTABLE_REPORTS');
  const exportable = new Set(
    [
      ...exportSource
        .slice(exportableStart, exportSource.indexOf('];', exportableStart))
        .matchAll(/"([a-z_.]+)"/g),
    ].map((match) => match[1]),
  );
  // La lista blanca de reports_* dentro de allowed_query_keys (api_request también menciona el
  // prefijo para su tiempo de espera, antes de esa función).
  const reportKeysStart = rust.indexOf(
    'operation.starts_with("reports_")',
    rust.indexOf('fn allowed_query_keys'),
  );
  const reportQueryKeys = new Set(
    [...rust.slice(reportKeysStart, rust.indexOf(']', reportKeysStart)).matchAll(/"([a-z_]+)"/g)]
      .map((match) => match[1])
      .filter((key) => key !== 'reports_'),
  );
  // Cola de respuestas del diálogo «Guardar como» que controla la prueba; sin respuesta, guarda.
  const saveDialogChoices: ('save' | 'cancel')[] = [];
  const exports: SimulatedExport[] = [];
  async function exportReport(args: Record<string, unknown>) {
    const report = String(args.report);
    const format = String(args.format);
    const kind = exportFormats[format];
    if (!kind || !exportable.has(report))
      throw new Error('El reporte no se puede exportar desde el puente nativo.');
    const query = (args.query ?? {}) as Record<string, string>;
    for (const [key, value] of Object.entries(query)) {
      const accepted =
        key === 'paper'
          ? format === 'pdf' && (value === 'letter' || value === 'a4')
          : !['page', 'page_size', 'search', 'format'].includes(key) && reportQueryKeys.has(key);
      if (!accepted || value.length > 120 || /[\u0000-\u001f\u007f]/.test(value))
        throw new Error('Parámetros de exportación no autorizados.');
    }
    const response = await fetch(
      `${serverURL}/api/v1/reports/export/${report}?${new URLSearchParams({ ...query, format })}`,
      {
        headers: {
          ...clientHeaders,
          'X-Device-ID': deviceID,
          'X-Device-Token': deviceToken,
          Authorization: `Bearer ${sessionToken}`,
        },
      },
    );
    if (response.status !== 200) {
      const body = await response.json();
      const code = String(body?.error?.code ?? '');
      if (response.status === 401 && (code.startsWith('SESSION_') || code.startsWith('DEVICE_')))
        sessionToken = '';
      delete body.device_token;
      delete body.session_token;
      return { status: response.status, body };
    }
    const bytes = Buffer.from(await response.arrayBuffer());
    const contentType = (response.headers.get('content-type') ?? '').trim().toLowerCase();
    if (contentType !== kind.contentType)
      throw new Error('El servidor no respondió con el tipo de archivo esperado.');
    if (
      bytes.length > 32 * 1024 * 1024 ||
      !bytes.subarray(0, kind.signature.length).equals(kind.signature)
    )
      throw new Error('El archivo recibido no es válido.');
    const disposition = response.headers.get('content-disposition') ?? '';
    const suggested = /filename="?([^";]*)"?/i.exec(disposition)?.[1] ?? '';
    const fileName = sanitizeFileName(suggested, kind.extension);
    if ((saveDialogChoices.shift() ?? 'save') === 'cancel') {
      return { status: 200, body: { result: 'cancelled' } };
    }
    exports.push({ report, format, fileName, contentType, bytes });
    return { status: 200, body: { result: 'saved', file_name: fileName, size: bytes.length } };
  }
  function nextSaveDialog(choice: 'save' | 'cancel') {
    saveDialogChoices.push(choice);
  }
  // Etapa 9G (fase F): carpeta de los respaldos. Simula la operación cerrada choose_backup_directory de
  // src-tauri/src/backup_folder.rs: solo con el servidor de la propia computadora; la prueba decide qué devuelve el
  // diálogo nativo de carpeta (nextBackupFolder con una ruta absoluta o «cancel»; sin respuesta, se cancela) y el
  // puente envía a Go esa ruta con PUT maintenance/backups/directory, que no está en la lista cerrada de api.rs: el
  // navegador nunca envía una ruta.
  const backupFolderChoices: string[] = [];
  async function chooseBackupDirectory() {
    if (!/^https?:\/\/(127\.0\.0\.1|localhost|\[::1\])(:\d+)?$/.test(serverURL)) {
      throw new Error(
        'La carpeta de los respaldos solo se puede elegir en la computadora principal.',
      );
    }
    const choice = backupFolderChoices.shift() ?? 'cancel';
    if (choice === 'cancel') {
      return { status: 200, body: { result: 'cancelled' } };
    }
    if (!isAbsolute(choice)) {
      throw new Error('Elige una carpeta de esta computadora.');
    }
    const response = await request('PUT', 'maintenance/backups/directory', { directory: choice });
    if (response.status !== 200) {
      return response;
    }
    return { status: 200, body: { result: 'saved', state: response.body } };
  }
  function nextBackupFolder(choice: string) {
    backupFolderChoices.push(choice);
  }
  async function request(method: string, route: string, body?: unknown) {
    // Como Rust (main.rs y api.rs): 12 s de plazo, más en los reportes, el mantenimiento, la licencia y Reportes en
    // línea (etapa N2, CLOUD_TIMEOUT_SECONDS: Go da 150 s a cloud/*); sin respuesta, la operación falla como sin conexión.
    // Etapa N3 (N3-D10, cloud_online de api.rs): cloud_auto_check (POST cloud/auto-check) y cloud_auto_link (POST
    // cloud/auto-link) esperan a la nube como las demás cloud/*; cloud_auto_status (GET cloud/auto-check) solo lee lo
    // guardado y se queda con los 12 s.
    const cloudOnline =
      route.startsWith('cloud/') && !(method === 'GET' && route === 'cloud/auto-check');
    const seconds = route.startsWith('reports/')
      ? 45
      : route.startsWith('maintenance/')
        ? 130
        : route.startsWith('license/')
          ? 80
          : cloudOnline
            ? 155
            : 12;
    const response = await fetch(`${serverURL}/api/v1/${route}`, {
      signal: AbortSignal.timeout(seconds * 1000),
      method,
      headers: {
        ...clientHeaders,
        'Content-Type': 'application/json',
        'X-Provisioning-Token': provisioning,
        'X-Device-ID': deviceID,
        'X-Device-Token': deviceToken,
        Authorization: `Bearer ${sessionToken}`,
      },
      body: body === undefined || method === 'GET' ? undefined : JSON.stringify(body),
    });
    const result = await response.json();
    // Como Rust (api.rs): una terminal revocada o desconocida pierde su credencial y su sesión.
    const failure = String(result?.error?.code ?? '');
    if (
      response.status === 401 &&
      (failure === 'DEVICE_REVOKED' || failure === 'DEVICE_REQUIRED')
    ) {
      deviceID = '';
      deviceToken = '';
      sessionToken = '';
    }
    if (response.ok) {
      if (result.device_token) {
        deviceID = result.device_id;
        deviceToken = result.device_token;
        sessionToken = '';
      }
      if (result.session_token) sessionToken = result.session_token;
      if (route === 'auth/logout') sessionToken = '';
    }
    delete result.device_token;
    delete result.session_token;
    return { status: response.status, body: result };
  }
  // Etapa M1 (Fase E, §5.8): la página y la prueba comparten la única sesión de esta terminal (sessionToken), y Go
  // tiene una sola sesión por terminal. Si la prueba vuelve a entrar (auth/login con driver.request) mientras una
  // petición de la página va en camino con la sesión anterior, Go le responde SESSION_REPLACED y la página cierra su
  // sesión («…inició sesión de nuevo en esta terminal»): una carrera de la prueba (K1-D39, K11-D24), no de la
  // aplicación. Lo correcto es entrar por la API antes de entrar por la página (después, la prueba ya usa la sesión de
  // la página); cuando la prueba vuelve a entrar a propósito, ese inicio de sesión espera a que terminen las peticiones
  // de la página en camino y detiene las nuevas hasta tener la sesión nueva.
  const pageRequests = new Set<Promise<unknown>>();
  let sessionChange: Promise<unknown> | null = null;
  async function pageRequest(method: string, route: string, body?: unknown) {
    while (sessionChange) await sessionChange;
    const pending = request(method, route, body);
    pageRequests.add(pending);
    try {
      return await pending;
    } finally {
      pageRequests.delete(pending);
    }
  }
  async function testRequest(method: string, route: string, body?: unknown) {
    if (method !== 'POST' || route !== 'auth/login') return request(method, route, body);
    while (sessionChange) await sessionChange;
    const change = (async () => {
      // Con un límite, por si la página tiene una operación larga en camino (por ejemplo un respaldo).
      let timer: ReturnType<typeof setTimeout> | undefined;
      await Promise.race([
        Promise.allSettled([...pageRequests]),
        new Promise((resolve) => {
          timer = setTimeout(resolve, 15000);
        }),
      ]);
      clearTimeout(timer);
      return request(method, route, body);
    })();
    sessionChange = change.catch(() => undefined);
    try {
      return await change;
    } finally {
      sessionChange = null;
    }
  }
  // Etapa L1: el servidor aplica la licencia (capacidad license-v1).
  async function serverLicensed() {
    const version = await request('GET', 'version');
    const capabilities = (version.body as { capabilities?: unknown }).capabilities;
    return Array.isArray(capabilities) && capabilities.includes(licenseCapability);
  }
  async function activateTestLicense() {
    await request('POST', 'auth/login', { username: 'admin', password: 'admin' });
    const imported = await request('POST', 'license/import', {
      license: issueTestLicense(identityDirectory),
    });
    await request('POST', 'auth/logout');
    if (imported.status !== 200) {
      throw new Error(
        `No se pudo activar el Go temporal con la licencia de prueba (¿arrancó con ADEL_TEST_LICENSE_TRUST?): ${JSON.stringify(imported.body?.error ?? imported.body)}`,
      );
    }
  }
  const setup = await request('GET', 'setup/status');
  let prepared: { deviceID: string; deviceToken: string } | undefined = undefined;
  if (setup.body.configured && options.terminal) {
    prepared = options.terminal;
  } else if (setup.body.configured) {
    const saved = savedTerminal(provisioningFile);
    if (saved && !saved.ready) {
      throw new Error(
        'La preparación de la base temporal (la licencia de prueba o el catálogo mínimo) falló en una especificación anterior de esta corrida: revisa la primera falla.',
      );
    }
    if (saved) {
      prepared = { deviceID: saved.device_id, deviceToken: saved.device_token };
    }
  }
  if (!setup.body.configured) {
    if (options.terminal) {
      throw new Error('La segunda terminal necesita una base ya configurada');
    }
    await request('POST', 'setup', {
      name: 'Aceptación temporal',
      timezone: acceptanceTimezone,
      currency: 'MXN',
      theme: 'light',
      terminal_name: 'WebView temporal',
    });
    saveTerminal(provisioningFile, { deviceID, deviceToken }, false);
    // Etapa L1: activar va antes de administrar (tabla de la §6 del contrato de licencias).
    if (options.license !== false && (await serverLicensed())) {
      await activateTestLicense();
    }
  } else if (prepared) {
    deviceID = prepared.deviceID;
    deviceToken = prepared.deviceToken;
  } else {
    throw new Error(
      'La aceptación debe comenzar con una base sin configurar (esta base la configuró otra corrida de Playwright o algo que no es la aceptación).',
    );
  }
  // Catálogo mínimo, solo al configurar la base: una especificación posterior lo encuentra hecho.
  async function prepareCatalog() {
    await request('POST', 'auth/login', { username: 'admin', password: 'admin' });
    // Catálogo mínimo de la base temporal: una categoría con color de la paleta, un producto que se
    // agrega con un toque y otro con una elección obligatoria (guarnición, con papas incluidas y
    // aros de cebolla con cargo extra) para el recorrido de la captura táctil.
    const category = (
      await request('POST', 'catalog/categories', {
        name: 'Platillos',
        active: true,
        color: '#d64545',
      })
    ).body;
    const product = (
      await request('POST', 'catalog/products', {
        name: 'Filete de prueba',
        active: true,
        category_id: category.id,
        code: 'FILETE',
        kind: 'product',
        base_price: '150',
      })
    ).body;
    const complements: { id: string }[] = [];
    for (const name of ['Papas a la francesa', 'Aros de cebolla']) {
      complements.push(
        (
          await request('POST', 'catalog/complements', {
            name,
            active: true,
            product_id: null,
            ingredient_id: null,
          })
        ).body,
      );
    }
    const garnish = (
      await request('POST', 'catalog/groups', {
        name: 'Guarnición',
        active: true,
        pricing_mode: 'value',
        min_quantity: '1',
        max_quantity: '1',
        options: complements.map((complement, index) => ({
          complement_id: complement.id,
          portion_id: null,
          reference_value: '0',
          extra_price: index === 0 ? '0' : '10',
          max_quantity: null,
          active: true,
          tiers: [],
        })),
      })
    ).body;
    const fries = garnish.options?.find(
      (option: { complement_id: string }) => option.complement_id === complements[0]?.id,
    );
    const burger = (
      await request('POST', 'catalog/products', {
        name: 'Hamburguesa de prueba',
        active: true,
        category_id: category.id,
        code: 'HAMBURGUESA',
        kind: 'product',
        base_price: '120',
        groups: [
          {
            group_id: garnish.id,
            min_quantity: null,
            max_quantity: null,
            included: [{ option_id: fries?.id, quantity: '1' }],
          },
        ],
      })
    ).body;
    if (!product.id || !fries || !burger.id)
      throw new Error('No se pudo preparar el catálogo temporal');
    await request('POST', 'auth/logout');
  }
  if (!prepared && options.catalog !== false) {
    await prepareCatalog();
  }
  if (!prepared) {
    saveTerminal(provisioningFile, { deviceID, deviceToken }, true);
  }

  // Canal de eventos con las mismas reglas que Rust (src-tauri/src/realtime.rs, etapa K1, K1-D10): el fin normal de un
  // canal que respondió 200 (Go lo renueva cada 30 s) se vuelve a abrir al momento desde el mismo cursor, sin mensajes;
  // solo una falla real (sin respuesta en 10 s, cuerpo cortado, canal mudo 10 s, un 5xx, «interrupted» de Go o un fin en
  // menos de 5 s) manda «reconnecting» y espera (0,5 a 15 s); «connected», al abrir por primera vez y después de cada
  // falla; 401 y 403, «unauthorized».
  async function streamEvents(
    identifier: number,
    callbackID: number,
    after: number,
    controller: AbortController,
  ) {
    let cursor = after;
    let index = 0;
    let announced = false;
    let delay = 500;
    const deliver = async (message: unknown) => {
      if (controller.signal.aborted || page.isClosed()) return;
      await page.evaluate(
        ({ callbackID, index, message }) => {
          const native = window as unknown as {
            __TAURI_INTERNALS__: { runCallback: (id: number, message: unknown) => void };
          };
          native.__TAURI_INTERNALS__.runCallback(callbackID, { index, message });
        },
        { callbackID, index: index++, message },
      );
    };
    const stalled = Symbol('stalled');
    try {
      while (!controller.signal.aborted && !page.isClosed()) {
        let outcome: 'renewed' | 'failed' | 'stop' = 'failed';
        const attempt = new AbortController();
        const stop = () => attempt.abort();
        controller.signal.addEventListener('abort', stop);
        try {
          const headTimer = setTimeout(() => attempt.abort(), 10000);
          const response = await fetch(`${serverURL}/api/v1/events?after=${cursor}`, {
            headers: {
              ...clientHeaders,
              'X-Device-ID': deviceID,
              'X-Device-Token': deviceToken,
              Authorization: `Bearer ${sessionToken}`,
            },
            signal: attempt.signal,
          });
          clearTimeout(headTimer);
          if (response.status === 401 || response.status === 403) {
            await deliver({ connection: 'unauthorized', status: response.status });
            outcome = 'stop';
          } else if (response.ok && response.body) {
            if (!announced) {
              announced = true;
              await deliver({ connection: 'connected' });
            }
            delay = 500;
            const started = Date.now();
            let interrupted = false;
            const reader = response.body.getReader();
            const decoder = new TextDecoder();
            let buffer = '';
            for (;;) {
              let timer: ReturnType<typeof setTimeout> | undefined;
              const part = await Promise.race([
                reader.read(),
                new Promise<typeof stalled>((resolve) => {
                  timer = setTimeout(() => resolve(stalled), 10000);
                }),
              ]);
              clearTimeout(timer);
              if (part === stalled) {
                attempt.abort();
                outcome = 'failed';
                break;
              }
              if (part.done) {
                outcome = interrupted || Date.now() - started < 5000 ? 'failed' : 'renewed';
                break;
              }
              buffer += decoder.decode(part.value, { stream: true });
              let end = buffer.indexOf('\n\n');
              while (end >= 0) {
                const frame = buffer.slice(0, end);
                buffer = buffer.slice(end + 2);
                const data = frame.split('\n').find((line) => line.startsWith('data: '));
                if (data) {
                  const message = JSON.parse(data.slice(6)) as { cursor?: number; error?: string };
                  if (message.cursor !== undefined) cursor = message.cursor;
                  if (message.error !== undefined) interrupted = true;
                  await deliver(message);
                }
                end = buffer.indexOf('\n\n');
              }
            }
          }
        } catch {
          // Sin respuesta, cuerpo cortado o una vista que se cierra (entonces el bucle termina abajo).
          outcome = 'failed';
        } finally {
          controller.signal.removeEventListener('abort', stop);
        }
        if (outcome === 'stop' || controller.signal.aborted || page.isClosed()) break;
        if (outcome === 'renewed') continue;
        announced = false;
        await deliver({ connection: 'reconnecting' });
        await new Promise((resolve) => setTimeout(resolve, delay));
        delay = Math.min(delay * 2, 15000);
      }
    } catch {
      // Cerrar una vista o terminar la prueba cancela la conexión, igual que Rust.
    } finally {
      streams.delete(identifier);
    }
  }
  // Etapa 9H (fase D): migración del sistema anterior. Simula las operaciones cerradas de
  // src-tauri/src/legacy_migration.rs. Los diálogos nativos los decide la prueba (nextBackup, nextOutput y
  // nextPackage con un nombre, una ruta o «cancel»; sin respuesta, se cancela) y las rutas se quedan del lado
  // del puente, como en Rust: el navegador solo recibe el nombre y el tamaño. La preparación es simulada (sin
  // Docker): sus eventos de avance y su resultado, o un error como DOCKER_MISSING (nextPreparation), y para el
  // resultado escribe un paquete sintético real con `ADEL_TEST_MODE=1 ad-el-pos-server legacy-synthetic` y la
  // misma frase de paso, que queda elegido para importarlo. Como Rust, anota cada preparación en Go (POST
  // maintenance/legacy/preparations). La subida usa las mismas rutas por partes que Rust (POST
  // maintenance/legacy/uploads y …/parts, que no están en la lista cerrada de api.rs) y el informe en PDF se
  // «guarda» con la cola nextSaveDialog.
  const legacyFolder = mkdtempSync(join(tmpdir(), 'adel-legacy-e2e-'));
  page.on('close', () => {
    rmSync(legacyFolder, { recursive: true, force: true });
  });
  const legacyChoices = {
    backup: [] as string[],
    output: [] as string[],
    package: [] as string[],
    preparation: [] as string[],
  };
  const legacySelection: {
    backup: { file_name: string; size: number } | null;
    output: { path: string; file_name: string } | null;
    package: { path: string; file_name: string; size: number } | null;
  } = { backup: null, output: null, package: null };
  const legacyPreparation = {
    running: false,
    cancelled: false,
    channel: null as number | null,
    events: [] as Record<string, unknown>[],
  };
  const channelIndexes = new Map<number, number>();
  const legacyRecords: Record<string, unknown>[] = [];
  let legacyCleanups = 0;
  let legacyUploadCancel = false;
  let legacyUploading = false;
  const serverBinary =
    process.env.ADEL_BROWSER_SERVER_BINARY ??
    fileURLToPath(
      new URL(
        process.platform === 'win32'
          ? '../../bin/ad-el-pos-server.exe'
          : '../../bin/ad-el-pos-server',
        import.meta.url,
      ),
    );
  function localServer() {
    return /^https?:\/\/(127\.0\.0\.1|localhost|\[::1\])(:\d+)?$/.test(serverURL);
  }
  async function sendToChannel(channel: number, message: unknown) {
    const index = channelIndexes.get(channel) ?? 0;
    channelIndexes.set(channel, index + 1);
    if (page.isClosed()) return;
    await page.evaluate(
      ({ channel, index, message }) => {
        const native = window as unknown as {
          __TAURI_INTERNALS__: { runCallback: (id: number, message: unknown) => void };
        };
        native.__TAURI_INTERNALS__.runCallback(channel, { index, message });
      },
      { channel, index, message },
    );
  }
  // Paquete sintético real (el de la Fase B), cifrado con la frase de paso indicada.
  function syntheticPackage(passphrase: string, name = `sintetico-${randomUUID()}.adelmig`) {
    const output = join(legacyFolder, name);
    execFileSync(serverBinary, ['legacy-synthetic', '--output', output], {
      input: `${passphrase}\n`,
      env: { ...process.env, ADEL_TEST_MODE: '1' },
      stdio: ['pipe', 'pipe', 'pipe'],
    });
    return output;
  }
  function chosenFile(path: string) {
    return { file_name: basename(path), size: statSync(path).size };
  }
  async function legacyDeliver(event: Record<string, unknown>) {
    if (event.event === 'progress' || event.event === 'table') {
      legacyPreparation.events = legacyPreparation.events.filter(
        (previous) => previous.event !== event.event,
      );
    }
    legacyPreparation.events.push(event);
    if (legacyPreparation.channel !== null) {
      await sendToChannel(legacyPreparation.channel, event);
    }
  }
  // Resumen que Rust anota en Go (preparation_record de legacy_migration.rs).
  function preparationRecord(event: Record<string, unknown>) {
    if (event.event !== 'result') {
      return { succeeded: false, error_code: event.code, tables: {}, timings_ms: {} };
    }
    const tables = Object.fromEntries(
      (event.tables as { name: string; rows: number }[]).map((table) => [table.name, table.rows]),
    );
    const sales = event.sales as { first: string; last: string };
    return {
      succeeded: true,
      error_code: '',
      backup_taken_at: (event.backup as { finished_at: string }).finished_at,
      sales_first: sales.first,
      sales_last: sales.last,
      package_bytes: event.package_bytes,
      format_version: 1,
      fingerprint: '',
      tables,
      timings_ms: { read: 1200, write: 300 },
    };
  }
  async function simulatePreparation(passphrase: string) {
    const scenario = legacyChoices.preparation.shift() ?? 'success';
    const output = legacySelection.output!;
    const pause = () => new Promise((resolve) => setTimeout(resolve, 120));
    let final: Record<string, unknown>;
    if (scenario !== 'success') {
      final = {
        event: 'error',
        code: scenario,
        message:
          scenario === 'DOCKER_MISSING'
            ? 'Para preparar el paquete hace falta Docker Desktop. Instálalo desde docker.com (es gratuito), ábrelo y vuelve a intentarlo.'
            : 'No se pudo preparar el paquete.',
      };
    } else {
      final = {
        event: 'error',
        code: 'CANCELLED',
        message: 'Se canceló la preparación del paquete.',
      };
      const steps = ['image', 'start', 'restore', 'read', 'write', 'cleanup'];
      let cancelled = false;
      for (const step of steps) {
        if (legacyPreparation.cancelled) {
          cancelled = true;
          break;
        }
        await legacyDeliver({ event: 'step', step, status: 'started' });
        if (step === 'restore') {
          await legacyDeliver({ event: 'progress', step, current: 50, total: 100 });
        }
        if (step === 'read') {
          for (let done = 1; done <= 3; done += 1) {
            await pause();
            await legacyDeliver({
              event: 'table',
              status: 'done',
              done,
              total: 3,
              rows: done * 10,
            });
          }
        }
        if (step === 'write') {
          syntheticPackage(passphrase, output.file_name);
        }
        await pause();
        await legacyDeliver({ event: 'step', step, status: 'finished', seconds: 0.1 });
      }
      if (!cancelled) {
        final = {
          event: 'result',
          package_bytes: statSync(output.path).size,
          verified: true,
          package_file_name: output.file_name,
          backup: {
            started_at: '2026-11-12T22:05:31.000',
            finished_at: '2026-11-12T22:05:33.000',
            sets: 1,
          },
          sales: { first: '2019-10-01T09:00:00.000', last: '2026-11-12T21:00:00.000' },
          tables: [
            { name: 'productos', rows: 12 },
            { name: 'mesas', rows: 6 },
            { name: 'usuarios', rows: 4 },
            { name: 'ventas', rows: 240 },
            { name: 'pagos', rows: 242 },
          ],
          timings: { read: 1.2, write: 0.3 },
        };
        legacySelection.package = { path: output.path, ...chosenFile(output.path) };
        legacySelection.output = null;
      }
    }
    const record = preparationRecord(final);
    legacyRecords.push(record);
    const response = await request('POST', 'maintenance/legacy/preparations', record);
    final.recorded = response.status === 200;
    legacyPreparation.running = false;
    await legacyDeliver(final);
  }
  async function uploadPackage(channel: number) {
    const chosen = legacySelection.package;
    if (!chosen) throw new Error('Elige primero el paquete de migración.');
    if (legacyUploading) throw new Error('Ya se está subiendo un paquete.');
    legacyUploading = true;
    legacyUploadCancel = false;
    try {
      const bytes = readFileSync(chosen.path);
      const digest = createHash('sha256').update(bytes).digest('hex');
      const created = await request('POST', 'maintenance/legacy/uploads', {
        size: bytes.length,
        sha256: digest,
      });
      if (created.status !== 200) return created;
      const {
        id,
        part_size: partSize,
        parts,
      } = created.body as {
        id: string;
        part_size: number;
        parts: number;
      };
      let last: { status: number; body: unknown } = created;
      for (let index = 0; index < parts; index += 1) {
        if (legacyUploadCancel) {
          await request('POST', `maintenance/legacy/uploads/${id}/cancel`, {});
          return { status: 200, body: { result: 'cancelled' } };
        }
        const data = bytes.subarray(index * partSize, (index + 1) * partSize);
        last = await request('POST', `maintenance/legacy/uploads/${id}/parts`, {
          index,
          data: data.toString('base64'),
          sha256: createHash('sha256').update(data).digest('hex'),
        });
        if (last.status !== 200) {
          await request('POST', `maintenance/legacy/uploads/${id}/cancel`, {});
          return last;
        }
        const sent = Math.min(bytes.length, (index + 1) * partSize);
        await sendToChannel(channel, {
          sent,
          total: bytes.length,
          percent: Math.floor((sent * 100) / bytes.length),
        });
      }
      return { status: 200, body: { result: 'uploaded', upload: last.body } };
    } finally {
      legacyUploading = false;
    }
  }
  async function saveLegacyReport(batchID: string) {
    if (!/^[0-9a-f-]{36}$/i.test(batchID))
      throw new Error('El identificador del registro no es válido.');
    const response = await fetch(
      `${serverURL}/api/v1/maintenance/legacy/batches/${batchID}/report.pdf`,
      {
        headers: {
          ...clientHeaders,
          'X-Device-ID': deviceID,
          'X-Device-Token': deviceToken,
          Authorization: `Bearer ${sessionToken}`,
        },
      },
    );
    if (response.status !== 200) {
      return { status: response.status, body: await response.json() };
    }
    const bytes = Buffer.from(await response.arrayBuffer());
    const contentType = (response.headers.get('content-type') ?? '').trim().toLowerCase();
    if (contentType !== 'application/pdf' || !bytes.subarray(0, 5).equals(Buffer.from('%PDF-')))
      throw new Error('El archivo recibido no es válido.');
    const disposition = response.headers.get('content-disposition') ?? '';
    const fileName = sanitizeFileName(
      /filename="?([^";]*)"?/i.exec(disposition)?.[1] ?? '',
      '.pdf',
    );
    if ((saveDialogChoices.shift() ?? 'save') === 'cancel') {
      return { status: 200, body: { result: 'cancelled' } };
    }
    exports.push({ report: 'legacy.report', format: 'pdf', fileName, contentType, bytes });
    return { status: 200, body: { result: 'saved', file_name: fileName, size: bytes.length } };
  }
  const legacyCommands = [
    'legacy_choose_backup',
    'legacy_choose_package_output',
    'legacy_choose_package',
    'legacy_selection',
    'legacy_prepare_start',
    'legacy_prepare_watch',
    'legacy_prepare_cancel',
    'legacy_prepare_cleanup',
    'legacy_upload_package',
    'legacy_upload_cancel',
    'legacy_save_report',
  ];
  async function simulateLegacy(command: string, args: Record<string, unknown>) {
    if (!legacyCommands.includes(command)) throw new Error('Comando de prueba no autorizado');
    if (!localServer()) {
      return {
        __bridgeRejection:
          'La migración del sistema anterior solo se hace en la computadora principal del restaurante.',
      };
    }
    const reject = (message: string) => ({ __bridgeRejection: message });
    switch (command) {
      case 'legacy_choose_backup': {
        const name = legacyChoices.backup.shift() ?? 'cancel';
        if (name === 'cancel') return { result: 'cancelled' };
        if (!name.toLowerCase().endsWith('.bak'))
          return reject('Elige el respaldo del sistema anterior (un archivo terminado en .bak).');
        legacySelection.backup = { file_name: name, size: 6_100_000 };
        return { result: 'chosen', file: legacySelection.backup };
      }
      case 'legacy_choose_package_output': {
        let name = legacyChoices.output.shift() ?? 'cancel';
        if (name === 'cancel') return { result: 'cancelled' };
        if (!name.toLowerCase().endsWith('.adelmig')) name = `${name}.adelmig`;
        const path = join(legacyFolder, name);
        if (existsSync(path))
          return reject('Ya existe un archivo con ese nombre. Elige otro nombre para el paquete.');
        legacySelection.output = { path, file_name: name };
        return { result: 'chosen', file: { file_name: name } };
      }
      case 'legacy_choose_package': {
        const path = legacyChoices.package.shift() ?? 'cancel';
        if (path === 'cancel') return { result: 'cancelled' };
        if (!isAbsolute(path) || !path.endsWith('.adelmig') || !existsSync(path))
          return reject(
            'Elige el paquete de migración (un archivo terminado en .adelmig) que preparó AD-EL POS.',
          );
        legacySelection.package = { path, ...chosenFile(path) };
        return { result: 'chosen', file: chosenFile(path) };
      }
      case 'legacy_selection':
        return {
          backup: legacySelection.backup,
          output: legacySelection.output ? { file_name: legacySelection.output.file_name } : null,
          package: legacySelection.package
            ? {
                file_name: legacySelection.package.file_name,
                size: legacySelection.package.size,
              }
            : null,
        };
      case 'legacy_prepare_start': {
        const passphrase = String(args.passphrase ?? '');
        if ([...passphrase].length < 8 || /[\r\n\0]/.test(passphrase))
          return reject('La frase de paso debe tener al menos 8 caracteres.');
        if (legacyPreparation.running)
          return reject('Ya se está preparando un paquete. Espera a que termine.');
        if (!legacySelection.backup)
          return reject('Elige primero el respaldo del sistema anterior.');
        if (!legacySelection.output) return reject('Elige primero dónde guardar el paquete.');
        legacyPreparation.running = true;
        legacyPreparation.cancelled = false;
        legacyPreparation.channel = Number(args.channel);
        legacyPreparation.events = [];
        void simulatePreparation(passphrase);
        return { started: true };
      }
      case 'legacy_prepare_watch':
        legacyPreparation.channel = Number(args.channel);
        return { running: legacyPreparation.running, events: legacyPreparation.events };
      case 'legacy_prepare_cancel': {
        const cancelling = legacyPreparation.running;
        legacyPreparation.cancelled = cancelling;
        return { cancelling };
      }
      case 'legacy_prepare_cleanup':
        if (legacyPreparation.running) return { result: 'skipped' };
        legacyCleanups += 1;
        return {
          result: 'cleaned',
          removed: { folders: 0, partials: 0, containers: 0, volumes: 0 },
          docker: 'unavailable',
        };
      case 'legacy_upload_package':
        try {
          return await uploadPackage(Number(args.channel));
        } catch (error) {
          return reject(error instanceof Error ? error.message : String(error));
        }
      case 'legacy_upload_cancel':
        legacyUploadCancel = legacyUploading;
        return { cancelling: legacyUploading };
      case 'legacy_save_report':
        try {
          return await saveLegacyReport(String(args.batchId ?? ''));
        } catch (error) {
          return reject(error instanceof Error ? error.message : String(error));
        }
    }
    throw new Error('Comando de prueba no autorizado');
  }
  // Etapa L1 (Fase E): archivos de la licencia. Simula las operaciones cerradas de src-tauri/src/license_files.rs:
  // license_save_request pide a Go la solicitud .licreq (POST license/offline-request, fuera de la lista cerrada de
  // api.rs) y la «guarda» según la cola nextLicenseSave ('save' | 'cancel'; sin respuesta, guarda); license_import_file
  // «elige» el archivo de la cola nextLicenseFile (una ruta o 'cancel'; sin respuesta, se cancela), lo lee con las mismas
  // comprobaciones que Rust y lo envía a Go. El navegador nunca recibe una ruta ni el contenido, como con Rust. (Etapa
  // L2, Fase R: la respuesta del desbloqueo de soporte de la L1 se retiró.) Etapa L2, Fase B: license_import_unlock_file
  // hace lo mismo con el archivo de desbloqueo .unlock de la cola nextUnlockFile (POST license/time-unlock).
  const licenseFolder = mkdtempSync(join(tmpdir(), 'adel-license-e2e-'));
  page.on('close', () => {
    rmSync(licenseFolder, { recursive: true, force: true });
  });
  const licenseChoices = { save: [] as string[], license: [] as string[] };
  const savedLicenseRequests: SavedLicenseRequest[] = [];
  const unlockChoices: string[] = [];
  function readChosenFile(path: string, extension: string, limit: number, wrongFile: string) {
    if (!isAbsolute(path) || extname(path).toLowerCase() !== extension || !existsSync(path)) {
      return { problem: wrongFile };
    }
    const size = statSync(path).size;
    if (size === 0 || size > limit) return { problem: wrongFile };
    const bytes = readFileSync(path);
    const text = new TextDecoder('utf-8', { fatal: false }).decode(bytes);
    if (text.includes('\uFFFD') || text.trim() === '') return { problem: wrongFile };
    return { text };
  }
  async function simulateLicenseFiles(command: string, args: Record<string, unknown>) {
    const reject = (message: string) => ({ __bridgeRejection: message });
    if (command === 'license_save_request') {
      const action = String(args.action ?? '');
      if (!['activate', 'renew', 'deactivate'].includes(action))
        return reject('Elige activar, renovar o liberar.');
      const key = typeof args.licenseKey === 'string' ? args.licenseKey.trim() : '';
      const body: Record<string, string> = { action };
      if (key !== '') {
        if (action !== 'activate')
          return reject('El código de la licencia solo va en la solicitud de activación.');
        if ([...key].length > 64)
          return reject('El código de la licencia no tiene el formato correcto.');
        body.license_key = key;
      }
      const response = await request('POST', 'license/offline-request', body);
      if (response.status !== 200) return response;
      if ((licenseChoices.save.shift() ?? 'save') === 'cancel') {
        return { status: 200, body: { result: 'cancelled' } };
      }
      const fileName = suggestedRequestName(String(response.body.filename ?? ''));
      savedLicenseRequests.push({ action, fileName, content: String(response.body.content) });
      return { status: 200, body: { result: 'saved', file_name: fileName } };
    }
    if (command === 'license_import_file') {
      const path = licenseChoices.license.shift() ?? 'cancel';
      if (path === 'cancel') return { status: 200, body: { result: 'cancelled' } };
      const chosen = readChosenFile(
        path,
        '.lic',
        64 * 1024,
        'Elige el archivo de licencia (un archivo terminado en .lic) que te enviaron.',
      );
      if ('problem' in chosen) return reject(chosen.problem!);
      const response = await request('POST', 'license/import', { license: chosen.text });
      if (response.status !== 200) return response;
      return { status: 200, body: { result: 'imported', license: response.body } };
    }
    if (command === 'license_import_unlock_file') {
      const path = unlockChoices.shift() ?? 'cancel';
      if (path === 'cancel') return { status: 200, body: { result: 'cancelled' } };
      const chosen = readChosenFile(
        path,
        '.unlock',
        16 * 1024,
        'Elige el archivo de desbloqueo (un archivo terminado en .unlock) que te envió soporte.',
      );
      if ('problem' in chosen) return reject(chosen.problem!);
      const response = await request('POST', 'license/time-unlock', { unlock: chosen.text });
      if (response.status !== 200) return response;
      return { status: 200, body: { result: 'unlocked', unlock: response.body } };
    }
    throw new Error('Comando de prueba no autorizado');
  }
  // Escribe un archivo en la carpeta temporal de la prueba (por ejemplo, un .lic de license-test) y devuelve su ruta.
  function writeLicenseFile(name: string, content: string) {
    const path = join(licenseFolder, name);
    writeFileSync(path, content);
    return path;
  }
  await page.exposeFunction(
    '__nativeTestBridge',
    async (command: string, args: Record<string, unknown> = {}) => {
      if (command === 'window_fullscreen_state') return fullscreen;
      if (command === 'window_set_fullscreen') {
        fullscreen = !!args.fullscreen;
        return;
      }
      if (command === 'events_start') {
        const identifier = ++streamGeneration;
        const controller = new AbortController();
        streams.set(identifier, controller);
        void streamEvents(identifier, Number(args.channel), Number(args.after ?? 0), controller);
        return identifier;
      }
      if (command === 'events_stop') {
        streams.get(Number(args.subscriptionId))?.abort();
        return;
      }
      if (command === 'menu_subscribe') {
        // Una suscripción nueva sustituye a la anterior, como en Rust.
        menuChannel = Number(args.channel);
        menuIndex = 0;
        return menuChannel;
      }
      if (command === 'menu_set_state') {
        const enabled = args.enabled;
        if (!Array.isArray(enabled) || enabled.length > menuActions.size) {
          return { __bridgeRejection: 'Estado del menú no válido.' };
        }
        if (enabled.some((id) => typeof id !== 'string' || !menuActions.has(id))) {
          return { __bridgeRejection: 'Opción de menú no reconocida.' };
        }
        // Etapa 9F (§4.5): el nombre visible de la precuenta, de la misma lista cerrada que menu.rs.
        const precheckName = args.precheckName;
        if (
          precheckName !== undefined &&
          precheckName !== null &&
          !['precheck', 'sales_ticket', 'bill'].includes(String(precheckName))
        ) {
          return { __bridgeRejection: 'Nombre de la precuenta no reconocido.' };
        }
        menuEnabled = new Set(enabled as string[]);
        if (typeof precheckName === 'string') {
          menuPrecheckName = precheckName;
        }
        return;
      }
      if (command === 'authentication_state')
        return {
          enrolled: !!deviceID,
          has_session: !!sessionToken,
          local_setup_available: false,
          local_enrollment_available: false,
          paired: installation.paired,
        };
      if (command === 'connection_config')
        return {
          installation_mode: installation.mode,
          server_url:
            installation.mode === 'terminal-only' && !installation.paired ? '' : serverURL,
        };
      if (command.startsWith('pairing_')) {
        if (
          ![
            'pairing_start',
            'pairing_start_found',
            'pairing_status',
            'pairing_rename',
            'pairing_cancel',
            'pairing_forget',
          ].includes(command)
        ) {
          throw new Error('Comando de prueba no autorizado');
        }
        return simulatePairing(command, args);
      }
      if (command === 'discovery_search') return simulateDiscovery();
      if (command === 'installation_state') return installationState();
      if (command === 'set_installation_mode') {
        const mode = String(args.mode) as InstallationMode;
        if (!installationModes.includes(mode)) {
          return { __bridgeRejection: 'Modalidad desconocida.' };
        }
        if (installation.mode !== 'terminal-only' && mode === 'terminal-only') {
          installation.serverDataKept = true;
        }
        installation.mode = mode;
        installation.chosen = true;
        return null;
      }
      if (command === 'restart_application') {
        setTimeout(() => {
          if (!page.isClosed()) void page.reload();
        }, 50);
        return null;
      }
      if (command === 'server_snapshot')
        return {
          live: await request('GET', 'health/live'),
          ready: await request('GET', 'health/ready'),
          version: await request('GET', 'version'),
        };
      if (command === 'export_report') {
        // Como en Tauri, un rechazo del puente llega al WebView como texto (no como Error).
        try {
          return await exportReport(args);
        } catch (error) {
          return { __bridgeRejection: error instanceof Error ? error.message : String(error) };
        }
      }
      if (command === 'choose_backup_directory') {
        try {
          return await chooseBackupDirectory();
        } catch (error) {
          return { __bridgeRejection: error instanceof Error ? error.message : String(error) };
        }
      }
      if (command.startsWith('legacy_')) return simulateLegacy(command, args);
      if (command.startsWith('license_')) return simulateLicenseFiles(command, args);
      if (command !== 'api_request') throw new Error('Comando de prueba no autorizado');
      const operation = String(args.operation);
      const entry = routes.get(operation);
      if (!entry) throw new Error(`Ruta nativa no reconocida: ${operation}`);
      let route = entry.path.replace('{identifier}', String(args.resourceId));
      if (entry.pair) {
        // Como resource_pair de Rust: «primero/segundo», cada uno con su forma de identificador.
        const parts = String(args.resourceId).split('/');
        if (parts.length !== 2 || parts.some((part) => !/^[0-9a-f-]{36}$/i.test(part))) {
          return { __bridgeRejection: 'El identificador del registro no es válido.' };
        }
        route = entry.path
          .replace(`{${entry.pair[0]}}`, parts[0]!)
          .replace(`{${entry.pair[1]}}`, parts[1]!);
      }
      if (args.query) route += `?${new URLSearchParams(args.query as Record<string, string>)}`;
      return pageRequest(entry.method, route, args.body ?? undefined);
    },
  );
  await page.addInitScript(() => {
    const bridge = window as unknown as {
      isTauri: boolean;
      __TAURI_INTERNALS__: unknown;
      __nativeTestBridge: (command: string, args?: unknown) => Promise<unknown>;
    };
    bridge.isTauri = true;
    let nextCallback = 0;
    const callbacks = new Map<number, (message: unknown) => void>();
    bridge.__TAURI_INTERNALS__ = {
      invoke: (command: string, args?: Record<string, unknown>) => {
        const body = { ...args };
        if (body.channel && typeof body.channel === 'object' && 'id' in body.channel)
          body.channel = body.channel.id;
        return bridge.__nativeTestBridge(command, body).then((result) => {
          if (result && typeof result === 'object' && '__bridgeRejection' in result) {
            throw (result as { __bridgeRejection: string }).__bridgeRejection;
          }
          return result;
        });
      },
      transformCallback: (callback: (message: unknown) => void) => {
        callbacks.set(++nextCallback, callback);
        return nextCallback;
      },
      unregisterCallback: (id: number) => callbacks.delete(id),
      runCallback: (id: number, message: unknown) => callbacks.get(id)?.(message),
    };
  });
  // Elige una opción del menú nativo simulado. Devuelve false si la opción está deshabilitada (no
  // se envía nada); una opción fuera de la lista cerrada es un error de la prueba.
  async function clickMenu(action: string) {
    if (!menuActions.has(action)) {
      throw new Error(`Opción de menú desconocida: ${action}`);
    }
    if (!menuEnabled.has(action) || menuChannel === null) {
      return false;
    }
    const channel = menuChannel;
    await page.evaluate(
      ({ channel, index, message }) => {
        const native = window as unknown as {
          __TAURI_INTERNALS__: { runCallback: (id: number, message: unknown) => void };
        };
        native.__TAURI_INTERNALS__.runCallback(channel, { index, message });
      },
      { channel, index: menuIndex++, message: { action } },
    );
    return true;
  }
  function menuState() {
    return [...menuEnabled].sort();
  }
  // Clave del nombre de la precuenta que la interfaz informó al menú nativo (etapa 9F).
  function menuPrecheck() {
    return menuPrecheckName;
  }
  // Etapa 9G: estado de la modalidad simulada (antes de abrir la página o entre recargas).
  function setInstallation(next: { chosen?: boolean; mode?: InstallationMode; paired?: boolean }) {
    Object.assign(installation, next);
  }
  // Etapa 9G (fase C): qué encuentra la búsqueda simulada en la red.
  function setDiscovery(mode: 'server' | 'none' | 'blocked') {
    discoveryMode = mode;
  }
  // Etapa 9G (fase E): agente de impresión simulado de esta terminal (src-tauri/src/print_agent.rs). Como Rust,
  // usa solo la credencial de la terminal (sin sesión de usuario), informa las impresoras de su computadora
  // (PUT print-agent/printers), reclama cada trabajo con una clave de reclamo nueva (POST print-agent/jobs/claim),
  // lo «entrega» a un lp simulado que nunca imprime ni ejecuta nada (registra los mismos argumentos separados que
  // Rust: -d cola -o raw -n 1 -t título archivo) y confirma el resultado que elige la prueba (POST
  // print-agent/jobs/{id}/result). La aplicación real lo hace sola en segundo plano mientras está abierta; aquí la
  // prueba decide cuándo: mientras no se ejecuta, la terminal está «desconectada» para la cola de impresión.
  const printAgentCalls: string[][] = [];
  let printAgentReference = 100;
  async function agentRequest(method: string, route: string, body: unknown) {
    const response = await fetch(`${serverURL}/api/v1/${route}`, {
      method,
      headers: {
        ...clientHeaders,
        'Content-Type': 'application/json',
        'X-Device-ID': deviceID,
        'X-Device-Token': deviceToken,
      },
      body: JSON.stringify(body),
    });
    return { status: response.status, body: await response.json() };
  }
  async function reportLocalPrinters(
    printers: { queue: string; model: string; connection: string; printer_type: number | null }[],
  ) {
    const response = await agentRequest('PUT', 'print-agent/printers', { printers });
    if (response.status !== 200) {
      throw new Error(`Informe de impresoras rechazado: ${JSON.stringify(response.body)}`);
    }
    return response.body as { printers: { queue: string; usable: boolean; reason?: string }[] };
  }
  async function runPrintAgent(
    result: { outcome: 'submitted' | 'error' | 'uncertain'; code?: string } = {
      outcome: 'submitted',
    },
  ) {
    const processed: { id: string; drawer: boolean; size: number; state: string }[] = [];
    for (let index = 0; index < 20; index += 1) {
      const claimed = await agentRequest('POST', 'print-agent/jobs/claim', {
        claim_id: randomUUID(),
      });
      if (claimed.status !== 200) {
        throw new Error(`Reclamo rechazado: ${JSON.stringify(claimed.body)}`);
      }
      const job = claimed.body.job as {
        id: string;
        attempt_id: string;
        queue: string;
        title: string;
        data: string;
        drawer: boolean;
      } | null;
      if (!job) {
        break;
      }
      const data = Buffer.from(job.data, 'base64');
      printAgentCalls.push([
        '-d',
        job.queue,
        '-o',
        'raw',
        '-n',
        '1',
        '-t',
        job.title,
        `adel-agent-${job.id}.bin`,
      ]);
      printAgentReference += 1;
      const body =
        result.outcome === 'submitted'
          ? {
              attempt_id: job.attempt_id,
              outcome: 'submitted',
              reference: `${job.queue}-${printAgentReference}`,
            }
          : result.outcome === 'error'
            ? { attempt_id: job.attempt_id, outcome: 'error', code: result.code ?? 'unreachable' }
            : { attempt_id: job.attempt_id, outcome: 'uncertain' };
      const reported = await agentRequest('POST', `print-agent/jobs/${job.id}/result`, body);
      if (reported.status !== 200) {
        throw new Error(`Resultado rechazado: ${JSON.stringify(reported.body)}`);
      }
      processed.push({
        id: job.id,
        drawer: job.drawer,
        size: data.length,
        state: reported.body.state,
      });
    }
    return processed;
  }
  return {
    // La prueba entra por aquí (driver.request): un auth/login espera a las peticiones de la página (testRequest).
    request: testRequest,
    nextSaveDialog,
    nextBackupFolder,
    exports,
    clickMenu,
    menuState,
    menuPrecheck,
    menuActions,
    setInstallation,
    setDiscovery,
    printAgent: { report: reportLocalPrinters, run: runPrintAgent, calls: printAgentCalls },
    // Etapa L1 (Fase E): la licencia del Go temporal (firmar e importar con la sesión de la página) y los diálogos de
    // license_files.rs.
    license: {
      identity: identityDirectory,
      issue: (args: string[] = defaultTestLicense) => issueTestLicense(identityDirectory, args),
      install: async (args: string[] = defaultTestLicense) =>
        request('POST', 'license/import', { license: issueTestLicense(identityDirectory, args) }),
      writeFile: writeLicenseFile,
      nextSave: (choice: 'save' | 'cancel') => licenseChoices.save.push(choice),
      nextLicenseFile: (path: string) => licenseChoices.license.push(path),
      requests: savedLicenseRequests,
      // Etapa L2 (Fase B): firmar un .unlock para este Go temporal y «elegirlo» en el diálogo de desbloqueo.
      issueUnlock: (args: string[] = []) => issueTestUnlock(identityDirectory, args),
      nextUnlockFile: (path: string) => unlockChoices.push(path),
    },
    // Etapa 9H (fase D): diálogos, preparación simulada, paquetes sintéticos y lo anotado en Go.
    legacy: {
      nextBackup: (name: string) => legacyChoices.backup.push(name),
      nextOutput: (name: string) => legacyChoices.output.push(name),
      nextPackage: (path: string) => legacyChoices.package.push(path),
      nextPreparation: (scenario: 'success' | 'DOCKER_MISSING' | string) =>
        legacyChoices.preparation.push(scenario),
      syntheticPackage,
      records: legacyRecords,
      cleanups: () => legacyCleanups,
    },
  };
}
