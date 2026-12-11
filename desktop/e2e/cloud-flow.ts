import { execFileSync } from 'node:child_process';
import { closeSync, existsSync, mkdirSync, openSync, readSync, statSync } from 'node:fs';
import { join } from 'node:path';
import type { Locator, Page, TestInfo } from '@playwright/test';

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
