// @vitest-environment jsdom

import { act, cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { canOpen, sectionByID, tilesOf } from '../navigation/sections';
import {
  cloudLinkCapability,
  cloudNoticeText,
  cloudRefreshInterval,
  cloudTexts,
} from '../services/cloud';
import type { CloudStatus } from '../services/cloud';
import { licenseCapability, licenseCloudCapability, licenseDate } from '../services/license';
import type { LicenseCloud, LicenseStatus } from '../services/license';
import { rememberServerCapabilities } from '../services/serverCapabilities';
import { CloudPage } from './cloud/CloudPage';
import { SettingsPage } from './SettingsPage';

// Etapa N2 (Fase A; §1 y §3 de la especificación): Configuración › Reportes en línea con el estado simulado. Solo se
// sustituye el transporte nativo; los textos salen de services/cloud.ts. Cada estado de la §3: sin vincular (con la
// casilla sin marcar no se puede conectar), vinculada al día, cargando historial, sin conexión, cada aviso, función no
// incluida, otro entorno, desconectar (también sin respuesta de la nube, N2-D9) y «Empezar de nuevo el envío»
// escondido; la actualización cada 30 s, que la pantalla no aparece sin la capacidad o sin el permiso, y que ningún
// texto mostrado dice «época», «lote», «flujo» ni «cuarentena».

const native = vi.hoisted(() => ({ invoke: vi.fn() }));
vi.mock('@tauri-apps/api/core', () => ({ invoke: native.invoke, isTauri: () => true }));

const timezone = 'America/Monterrey';

// Sin jest-dom: el texto visible y el estado deshabilitado se leen del DOM.
function textOf(element: Element | null | undefined) {
  return (element?.textContent ?? '').replace(/\s+/g, ' ').trim();
}

// El texto de un bloque con sus párrafos separados por un espacio (textContent los junta).
function blockText(element: Element | null | undefined) {
  return element ? Array.from(element.children).map(textOf).join(' ') : '';
}

function disabled(element: Element) {
  return (element as HTMLButtonElement).disabled;
}

type Reply = { status: number; body: unknown };
type Call = { command: string; args: Record<string, unknown> };

let replies: Record<string, Reply | ((args: Record<string, unknown>) => Reply)>;
let calls: Call[];

function sent(operation: string) {
  return calls.filter(
    (call) => call.command === 'api_request' && call.args.operation === operation,
  );
}

function rejection(status: number, code: string, message: string, details: unknown = {}): Reply {
  return { status, body: { error: { code, message, details } } };
}

// --- Estados simulados (la forma de GET cloud/status: sección 1.1 de la Fase 0 y N2-D3) --------------------------

const notLinked: CloudStatus = {
  available: true,
  state: 'not_linked',
  linked: false,
  cloud_url: null,
  default_address: 'https://cloud.sicrat.com',
  link: null,
  last_accepted_at: null,
  last_contact_at: null,
  history: { started: false, sent_records: 0, total_records: 0, complete: false, percent: 0 },
  pending_batches: { live: 0, history: 0 },
  pause: null,
  stopped: null,
  last_error: null,
  identity: null,
  clock: { warning: false, message: null },
  cloud: null,
  quarantined_records: 0,
  delayed: false,
  delayed_since: null,
  license: { delivered: false, rejected_reason: null },
  remote: null,
  remote_error: null,
  remote_checked_at: null,
  checkpoint: null,
};

const link = {
  link_id: 'a0185c08-b83c-4e78-94a2-83f3de89736c',
  account_name: 'Restaurante de Pruebas',
  branch_name: 'Sucursal Norte',
  linked_at: '2026-12-10T18:00:00.000000Z',
};

const activeCloud = {
  active: true,
  reason: 'active',
  license_id: '10000000-0000-4000-8000-000000000101',
  license_revision: 1,
  until: '2026-12-16T06:30:00.000000Z',
  grace_ends_at: '2026-12-21T06:30:00.000000Z',
  evaluated_at: '2026-12-10T18:03:00.000000Z',
};

const upToDate: CloudStatus = {
  ...notLinked,
  state: 'up_to_date',
  linked: true,
  cloud_url: 'https://cloud.sicrat.com/api/v1',
  link,
  last_accepted_at: '2026-12-10T18:05:00.000000Z',
  last_contact_at: '2026-12-10T18:05:00.000000Z',
  history: { started: true, sent_records: 2000, total_records: 2000, complete: true, percent: 100 },
  cloud: activeCloud,
  license: { delivered: true, rejected_reason: null },
  remote: { link, cloud: activeCloud },
  remote_checked_at: '2026-12-10T18:05:30.000000Z',
  checkpoint: { result: 'match', at: '2026-12-10T18:05:00.000000Z', id: 'checkpoint-1' },
};

const loadingHistory: CloudStatus = {
  ...upToDate,
  state: 'sending',
  last_accepted_at: '2026-12-10T18:04:00.000000Z',
  history: { started: true, sent_records: 900, total_records: 2000, complete: false, percent: 45 },
  pending_batches: { live: 1, history: 2 },
  checkpoint: null,
};

const unreachable = {
  code: 'network',
  message:
    'No se pudo conectar con ADEL POS Cloud. Tus datos están a salvo en el restaurante y se enviarán más tarde.',
  at: '2026-12-10T18:06:00.000000Z',
};

const offline: CloudStatus = {
  ...upToDate,
  state: 'paused',
  pause: { reason: 'network', until: '2026-12-10T18:07:00.000000Z' },
  last_error: unreachable,
  pending_batches: { live: 4, history: 0 },
};

const sequenceConflict =
  'ADEL POS Cloud ya recibió un envío distinto con este número. Puede haber una copia de esta computadora enviando datos. Contacta a soporte.';

// Todos los avisos a la vez (§1.3 y N2-D8).
const withNotices: CloudStatus = {
  ...upToDate,
  state: 'stopped',
  stopped: { scope: 'live', code: 'sequence_conflict', message: sequenceConflict },
  last_error: { code: 'sequence_conflict', message: sequenceConflict, at: '2026-12-10T18:06:00Z' },
  clock: {
    warning: true,
    message:
      'La fecha u hora de esta computadora está mal. Corrígela para que tus reportes en línea sean correctos.',
  },
  quarantined_records: 3,
  checkpoint: { result: 'mismatch', at: '2026-12-10T18:05:00.000000Z', id: 'checkpoint-2' },
  delayed: true,
  delayed_since: '2026-12-10T17:40:00.000000Z',
};

const copiedInstallation: CloudStatus = {
  ...upToDate,
  state: 'identity',
  identity: {
    reason: 'copied',
    message:
      'Esta instalación se copió de otra computadora: no se envía nada a ADEL POS Cloud hasta crear una identidad nueva para esta computadora.',
  },
};

const inactiveCloud = {
  ...activeCloud,
  active: false,
  reason: 'not_in_features',
  until: null,
  grace_ends_at: null,
};

const notIncluded: CloudStatus = {
  ...upToDate,
  state: 'paused',
  history: { started: true, sent_records: 0, total_records: 2000, complete: false, percent: 0 },
  pending_batches: { live: 0, history: 1 },
  pause: { reason: 'cloud_inactive', until: '2026-12-10T19:05:00.000000Z' },
  last_error: {
    code: 'cloud_inactive',
    message:
      'Tu licencia no incluye ADEL POS Cloud o ya venció. Los datos se guardan en el restaurante y se enviarán cuando se active.',
    at: '2026-12-10T18:05:00.000000Z',
  },
  cloud: inactiveCloud,
  remote: { link, cloud: inactiveCloud },
  checkpoint: null,
};

const closedInCloud: CloudStatus = {
  ...upToDate,
  state: 'stopped',
  stopped: {
    scope: 'all',
    code: 'installation_unlinked',
    message: 'Esta sucursal ya no está conectada a ADEL POS Cloud.',
  },
  remote: null,
};

// --- La licencia (license/status, para la línea de debajo del nombre) ---------------------------------------------

function licenseStatus(cloud: LicenseCloud): LicenseStatus {
  return {
    state: 'active',
    environment: 'test',
    copied: false,
    machine_unverified: false,
    identity_unavailable: false,
    revocation_reason: null,
    license: {
      license_id: '10000000-0000-4000-8000-000000000101',
      activation_id: '10000000-0000-4000-8000-000000000102',
      licensee_name: 'Restaurante de prueba',
      license_type: 'subscription',
      billing_period: 'monthly',
      license_revision: 1,
      plan: { plan_id: 'premium', name: 'Plan premium', custom: false },
      limits: { cash_registers: 3, order_takers: 3, kitchen_displays: 3 },
      features: { cloud: cloud.active },
      issued_at: '2026-11-23T16:00:00Z',
      period_starts_at: '2026-11-23T16:00:00Z',
      updates_until: '2026-12-23T16:00:00Z',
      perpetual: false,
      expires_at: '2026-12-23T16:00:00Z',
      grace_days: 5,
      grace_ends_at: '2026-12-28T16:00:00Z',
      cloud,
    },
    server_id: '00000000-0000-4000-8000-0000000000aa',
    effective_now: '2026-12-10T18:00:00Z',
    can_manage: true,
    identity_regeneration_available: false,
  };
}

const addon: LicenseCloud = {
  active: true,
  reason: 'active',
  source: 'addon',
  until: '2026-12-16T06:30:00Z',
  grace_days: 5,
  grace_ends_at: '2026-12-21T06:30:00Z',
};

const withoutCloud: LicenseCloud = {
  active: false,
  reason: 'not_in_features',
  source: null,
  until: null,
  grace_days: null,
  grace_ends_at: null,
};

beforeEach(() => {
  rememberServerCapabilities([licenseCapability, licenseCloudCapability, cloudLinkCapability]);
  calls = [];
  replies = {
    cloud_status: { status: 200, body: notLinked },
    license_status: { status: 200, body: licenseStatus(addon) },
  };
  native.invoke.mockImplementation(async (command: string, args: Record<string, unknown> = {}) => {
    calls.push({ command, args });
    const key = command === 'api_request' ? String(args.operation) : command;
    const reply = replies[key];
    if (typeof reply === 'function') return reply(args);
    if (reply) return reply;
    return { status: 200, body: [] };
  });
});

afterEach(() => {
  cleanup();
  vi.useRealTimers();
  vi.clearAllMocks();
  rememberServerCapabilities([]);
});

function show(status: CloudStatus) {
  replies.cloud_status = { status: 200, body: status };
}

async function renderCloud() {
  render(<CloudPage timezone={timezone} />);
  await screen.findByRole('heading', { name: 'Reportes en línea' });
  await waitFor(() => expect(screen.queryByText(cloudTexts.loading)).toBeNull());
}

function linkSection() {
  return screen.getByRole('region', { name: /^Conectar/ });
}

function statusSection() {
  return screen.getByRole('region', { name: 'Estado de la conexión' });
}

// El dato de una fila «dt / dd» de la sección.
function fact(section: HTMLElement, term: string) {
  const dt = Array.from(section.querySelectorAll('dt')).find((element) => textOf(element) === term);
  return dt ? textOf(dt.nextElementSibling) : null;
}

function notices() {
  const section = screen.queryByRole('region', { name: 'Avisos de la conexión' });
  return section ? Array.from(section.querySelectorAll('li')) : [];
}

function notice(kind: string) {
  return notices().find((element) => element.getAttribute('data-kind') === kind) ?? null;
}

const validKey = 'CLD-7K9M-2XQ4-HT6B';

describe('sin vincular (§1.2)', () => {
  it('el aviso va antes de todo y «Entendido» habilita «Conectar»; vincula con el aviso y su versión', async () => {
    replies.cloud_link = { status: 200, body: upToDate };
    await renderCloud();
    const section = linkSection();
    expect(within(section).getByRole('heading', { name: 'Conectar esta sucursal' })).toBeTruthy();
    const note = within(section).getByRole('note', { name: 'Aviso' });
    expect(textOf(note)).toBe(cloudNoticeText);
    // Etapa N3: la versión 2 sin destino (con la clave el destino no se conoce; decisión P1: literal).
    expect(textOf(note.querySelector('strong'))).toBe(
      'Al conectarla, sus datos se guardan en ADEL POS Cloud',
    );
    const accept = within(section).getByRole('checkbox', { name: 'Entendido' });
    const address = within(section).getByLabelText('Dirección de ADEL POS Cloud');
    const key = within(section).getByLabelText('Clave de conexión');
    // El aviso es lo primero del formulario: antes de la casilla, la dirección y la clave.
    for (const control of [accept, address, key]) {
      expect(note.compareDocumentPosition(control) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    }
    expect((address as HTMLInputElement).value).toBe('https://cloud.sicrat.com');
    expect((accept as HTMLInputElement).checked).toBe(false);
    const connect = within(section).getByRole('button', { name: 'Conectar' });
    expect(disabled(connect)).toBe(true);

    // Con la clave bien escrita y la casilla sin marcar no se puede conectar, ni con Intro.
    fireEvent.change(key, { target: { value: 'cld 7k9m 2xq4 ht6b' } });
    expect((key as HTMLInputElement).value).toBe(validKey);
    expect(within(section).getByText('La clave tiene el formato correcto.')).toBeTruthy();
    expect(within(section).getByText('Marca «Entendido» para poder conectar.')).toBeTruthy();
    expect(disabled(connect)).toBe(true);
    fireEvent.submit(connect.closest('form')!);
    await act(async () => undefined);
    expect(sent('cloud_link')).toHaveLength(0);

    fireEvent.click(accept);
    expect(disabled(connect)).toBe(false);
    fireEvent.click(connect);
    await waitFor(() => expect(sent('cloud_link')).toHaveLength(1));
    expect(sent('cloud_link')[0]!.args.body).toEqual({
      address: 'https://cloud.sicrat.com',
      link_code: 'CLD7K9M2XQ4HT6B',
      notice_accepted: true,
      notice_version: '2',
    });
    await screen.findByText(
      'Sucursal conectada a ADEL POS Cloud: Restaurante de Pruebas — Sucursal Norte.',
    );
    // Se muestra enseguida el estado que respondió Go.
    expect(textOf(await screen.findByTestId('cloud-connected'))).toBe(
      'Conectado a Restaurante de Pruebas — Sucursal Norte',
    );
    expect(screen.queryByRole('region', { name: /^Conectar/ })).toBeNull();
  });

  it('en la versión de producción la dirección viene vacía y hay que escribirla', async () => {
    show({ ...notLinked, default_address: null });
    replies.cloud_link = { status: 200, body: upToDate };
    await renderCloud();
    const section = linkSection();
    const address = within(section).getByLabelText('Dirección de ADEL POS Cloud');
    expect((address as HTMLInputElement).value).toBe('');
    expect(within(section).getByText('Escribe la dirección que te dio soporte.')).toBeTruthy();
    fireEvent.click(within(section).getByRole('checkbox', { name: 'Entendido' }));
    fireEvent.change(within(section).getByLabelText('Clave de conexión'), {
      target: { value: validKey },
    });
    const connect = within(section).getByRole('button', { name: 'Conectar' });
    expect(disabled(connect)).toBe(true);
    fireEvent.change(address, { target: { value: '   ' } });
    expect(within(section).getByText('Escribe la dirección de ADEL POS Cloud.')).toBeTruthy();
    expect(disabled(connect)).toBe(true);
    fireEvent.change(address, { target: { value: ' https://nube.ejemplo.mx ' } });
    expect(disabled(connect)).toBe(false);
    fireEvent.click(connect);
    await waitFor(() => expect(sent('cloud_link')).toHaveLength(1));
    expect((sent('cloud_link')[0]!.args.body as { address: string }).address).toBe(
      'https://nube.ejemplo.mx',
    );
  });

  it('la clave se normaliza al escribirla y la mal formada se dice sin llamar a la nube', async () => {
    await renderCloud();
    const section = linkSection();
    fireEvent.click(within(section).getByRole('checkbox', { name: 'Entendido' }));
    const key = within(section).getByLabelText('Clave de conexión') as HTMLInputElement;
    const connect = within(section).getByRole('button', { name: 'Conectar' });
    expect(
      within(section).getByText(
        'La clave que te dan en ADEL POS Cloud: CLD y 12 letras y números. Dura 24 horas y sirve una sola vez.',
      ),
    ).toBeTruthy();
    fireEvent.change(key, { target: { value: 'cld 7k9m-2xqo' } });
    expect(key.value).toBe('CLD-7K9M-2XQ0');
    expect(within(section).getByText('Faltan 4 caracteres.')).toBeTruthy();
    expect(key.getAttribute('aria-invalid')).toBe('true');
    expect(disabled(connect)).toBe(true);
    fireEvent.change(key, { target: { value: 'CLD-7K9M-2XQU-HT6B' } });
    expect(within(section).getByText('La clave no usa U: revisa ese carácter.')).toBeTruthy();
    fireEvent.change(key, { target: { value: 'C1D-7K9M-2XQ4-HT6B' } });
    expect(within(section).getByText('La clave empieza con CLD.')).toBeTruthy();
    fireEvent.submit(connect.closest('form')!);
    await act(async () => undefined);
    expect(disabled(connect)).toBe(true);
    expect(sent('cloud_link')).toHaveLength(0);
    // La I y la L después del prefijo se leen como 1, y la O como 0.
    fireEvent.change(key, { target: { value: 'cld-ok9m-ixq4-htlb' } });
    expect(key.value).toBe('CLD-0K9M-1XQ4-HT1B');
    expect(disabled(connect)).toBe(false);
  });

  it('otro entorno y los rechazos de la nube se dicen con su texto, sin perder la clave escrita', async () => {
    replies.cloud_link = rejection(
      409,
      'CLOUD_OTHER_ENVIRONMENT',
      'Esta dirección es de otro entorno.',
      {
        cloud_environment: 'production',
        license_environment: 'test',
      },
    );
    await renderCloud();
    const section = linkSection();
    fireEvent.click(within(section).getByRole('checkbox', { name: 'Entendido' }));
    const key = within(section).getByLabelText('Clave de conexión') as HTMLInputElement;
    fireEvent.change(key, { target: { value: validKey } });
    fireEvent.click(within(section).getByRole('button', { name: 'Conectar' }));
    await screen.findByText('Esta dirección es de otro entorno.');
    expect(key.value).toBe(validKey);
    expect(linkSection()).toBeTruthy();

    replies.cloud_link = rejection(
      409,
      'CLOUD_REJECTED',
      'La clave de conexión no es válida o ya venció. Pide una nueva.',
      { cloud_code: 'link_code_invalid' },
    );
    fireEvent.click(within(section).getByRole('button', { name: 'Conectar' }));
    await screen.findByText('La clave de conexión no es válida o ya venció. Pide una nueva.');
    expect(sent('cloud_link')).toHaveLength(2);
  });
});

describe('vinculada (§1.3)', () => {
  it('al día: cuenta y sucursal, la función, la última sincronización y «Historial completo»', async () => {
    show(upToDate);
    await renderCloud();
    const section = statusSection();
    expect(textOf(within(section).getByTestId('cloud-connected'))).toBe(
      'Conectado a Restaurante de Pruebas — Sucursal Norte',
    );
    expect(textOf(within(section).getByTestId('cloud-summary'))).toBe(
      'Al día: todo lo registrado ya está en ADEL POS Cloud.',
    );
    expect(fact(section, 'Función en la nube')).toBe(
      `Activa hasta el ${licenseDate(activeCloud.until, timezone)}`,
    );
    expect(fact(section, 'Función en la nube')).toMatch(/^Activa hasta el 16 de diciembre de 2026/);
    expect(fact(section, 'Última sincronización')).toBe(
      licenseDate('2026-12-10T18:05:00.000000Z', timezone),
    );
    expect(fact(section, 'Historial')).toBe('Historial completo');
    expect(fact(section, 'Pendientes por enviar')).toBeNull();
    expect(within(section).queryByRole('progressbar')).toBeNull();
    expect(notices()).toHaveLength(0);
    // Debajo del nombre, lo que dice la licencia (L2-D3).
    expect(textOf(screen.getByTestId('cloud-license-line'))).toMatch(
      /^En tu licencia: Agregado activo hasta el 16 de diciembre de 2026/,
    );
    expect(screen.queryByRole('region', { name: /^Conectar/ })).toBeNull();
  });

  it('los nombres más recientes son los de la consulta a la nube', async () => {
    show({ ...upToDate, remote: { link: { ...link, branch_name: 'Norte (renombrada)' } } });
    await renderCloud();
    expect(textOf(screen.getByTestId('cloud-connected'))).toBe(
      'Conectado a Restaurante de Pruebas — Norte (renombrada)',
    );
  });

  it('cargando historial: «Subiendo historial: 45 %» y los pendientes como envíos', async () => {
    show(loadingHistory);
    await renderCloud();
    const section = statusSection();
    expect(fact(section, 'Historial')).toBe('Subiendo historial: 45 %');
    const progress = within(section).getByRole('progressbar', { name: 'Avance del historial' });
    expect(progress.getAttribute('aria-valuenow')).toBe('45');
    expect(fact(section, 'Pendientes por enviar')).toBe('3 envíos');
    expect(textOf(within(section).getByTestId('cloud-summary'))).toBe(
      'Enviando los datos a ADEL POS Cloud.',
    );
    cleanup();
    show({ ...loadingHistory, pending_batches: { live: 1, history: 0 } });
    await renderCloud();
    expect(fact(statusSection(), 'Pendientes por enviar')).toBe('1 envío');
  });

  it('sin conexión: «No hay conexión con ADEL POS Cloud…» por la pausa o por la consulta a la nube', async () => {
    const offlineText =
      'No hay conexión con ADEL POS Cloud. Los datos esperan y se enviarán solos.';
    show(offline);
    await renderCloud();
    expect(textOf(screen.getByTestId('cloud-summary'))).toBe(offlineText);
    expect(fact(statusSection(), 'Pendientes por enviar')).toBe('4 envíos');
    for (const [pause, remote] of [
      ['timeout', null],
      ['tls', null],
      [null, 'network'],
      [null, 'timeout'],
    ] as const) {
      cleanup();
      show({
        ...upToDate,
        state: pause ? 'paused' : 'up_to_date',
        pause: pause ? { reason: pause, until: '2026-12-10T18:07:00Z' } : null,
        remote: remote ? null : upToDate.remote,
        remote_error: remote ? { ...unreachable, code: remote } : null,
      });
      await renderCloud();
      expect(textOf(screen.getByTestId('cloud-summary'))).toBe(offlineText);
    }
    // Otra pausa (la nube responde, pero no recibe): su texto, que ya viene en español.
    cleanup();
    show({
      ...upToDate,
      state: 'paused',
      pause: { reason: 'rate_limited', until: '2026-12-10T18:07:00Z' },
      last_error: {
        code: 'rate_limited',
        message: 'Se hicieron demasiados intentos. Espera un momento.',
        at: null,
      },
    });
    await renderCloud();
    expect(textOf(screen.getByTestId('cloud-summary'))).toBe(
      'Se hicieron demasiados intentos. Espera un momento.',
    );
  });

  it('cada aviso con su texto: la hora, lo que la nube no pudo leer, el corte que no cuadró, el envío detenido y el retrasado', async () => {
    show(withNotices);
    await renderCloud();
    expect(notices().map((element) => element.getAttribute('data-kind'))).toEqual([
      'stopped',
      'clock',
      'unreadable',
      'checkpoint',
      'delayed',
    ]);
    expect(blockText(notice('stopped'))).toBe(`El envío está detenido ${sequenceConflict}`);
    expect(textOf(notice('clock'))).toBe(
      'La fecha u hora de esta computadora está mal. Corrígela para que tus reportes en línea sean correctos.',
    );
    expect(blockText(notice('unreadable'))).toBe(
      'ADEL POS Cloud no pudo leer 3 registros de esta sucursal No es un error tuyo y no se perdió nada: los datos siguen guardados en esta computadora. Avisa a soporte.',
    );
    expect(blockText(notice('checkpoint'))).toBe(
      `Un corte de control no cuadró Los totales que tiene ADEL POS Cloud no coinciden con los de esta computadora (revisado el ${licenseDate('2026-12-10T18:05:00.000000Z', timezone)}). Avisa a soporte.`,
    );
    expect(blockText(notice('delayed'))).toBe(
      `El envío va retrasado Hay una operación sin terminar en esta computadora desde el ${licenseDate('2026-12-10T17:40:00.000000Z', timezone)}: lo que registró se enviará cuando termine. Si sigue así, avisa a soporte.`,
    );
    expect(notice('stopped')!.className).toContain('cloud-notice-danger');
    expect(textOf(screen.getByTestId('cloud-summary'))).toBe('El envío está detenido.');

    // Un solo registro, en singular; el corte que sí cuadró no avisa nada.
    cleanup();
    show({ ...upToDate, quarantined_records: 1 });
    await renderCloud();
    expect(notices().map((element) => element.getAttribute('data-kind'))).toEqual(['unreadable']);
    expect(textOf(notice('unreadable'))).toMatch(/^ADEL POS Cloud no pudo leer 1 registro de esta/);

    // La firma negada por la identidad (instalación copiada) es otro envío detenido, con su texto (N2-D8).
    cleanup();
    show(copiedInstallation);
    await renderCloud();
    expect(blockText(notice('identity'))).toBe(
      `El envío está detenido ${copiedInstallation.identity!.message}`,
    );
  });

  it('la nube cerró la vinculación: lo dice y ofrece conectar de nuevo con una clave nueva', async () => {
    show(closedInCloud);
    await renderCloud();
    expect(textOf(screen.getByTestId('cloud-connected'))).toBe(
      'Estaba conectado a Restaurante de Pruebas — Sucursal Norte',
    );
    expect(blockText(notice('stopped'))).toBe(
      'El envío está detenido Esta sucursal ya no está conectada a ADEL POS Cloud.',
    );
    const section = linkSection();
    expect(within(section).getByRole('heading', { name: 'Conectar de nuevo' })).toBeTruthy();
    expect(
      within(section).getByText(
        'Para volver a conectar esta sucursal necesitas una clave de conexión nueva.',
      ),
    ).toBeTruthy();
    expect(textOf(within(section).getByRole('note', { name: 'Aviso' }))).toBe(cloudNoticeText);
  });
});

describe('función no incluida (§1.1)', () => {
  it('sin vincular: «No incluido» y la explicación de que se puede conectar igual', async () => {
    replies.license_status = { status: 200, body: licenseStatus(withoutCloud) };
    await renderCloud();
    const line = screen.getByTestId('cloud-license-line');
    expect(textOf(line.querySelector('p'))).toBe('En tu licencia: No incluido');
    expect(textOf(line)).toContain(
      'Puedes conectar la sucursal desde ahora: los datos esperan en esta computadora y empiezan a subir solos cuando tu licencia incluya Reportes en línea.',
    );
    expect(linkSection()).toBeTruthy();
  });

  it('vinculada: la función no activa, por qué, y que los datos esperan', async () => {
    replies.license_status = { status: 200, body: licenseStatus(withoutCloud) };
    show(notIncluded);
    await renderCloud();
    const section = statusSection();
    expect(fact(section, 'Función en la nube')).toBe(
      'No activa: la licencia no incluye Reportes en línea',
    );
    expect(
      within(section).getByText(
        'Los datos esperan en esta computadora y empiezan a subir solos cuando la función esté activa.',
      ),
    ).toBeTruthy();
    expect(textOf(within(section).getByTestId('cloud-summary'))).toBe(
      'Tu licencia no incluye ADEL POS Cloud o ya venció. Los datos se guardan en el restaurante y se enviarán cuando se active.',
    );
    expect(fact(section, 'Historial')).toBe('Subiendo historial: 0 %');
  });

  it('en su tolerancia o vencida, con su fecha', async () => {
    show({ ...upToDate, cloud: { ...activeCloud, reason: 'grace' } });
    await renderCloud();
    expect(fact(statusSection(), 'Función en la nube')).toBe(
      `Activa en su tolerancia, hasta el ${licenseDate(activeCloud.grace_ends_at, timezone)}`,
    );
    cleanup();
    show({ ...upToDate, cloud: { ...activeCloud, active: false, reason: 'expired' } });
    await renderCloud();
    expect(fact(statusSection(), 'Función en la nube')).toBe(
      `No activa: venció el ${licenseDate(activeCloud.grace_ends_at, timezone)}`,
    );
  });
});

describe('desconectar (§1.3 y N2-D9)', () => {
  it('pide la confirmación exacta y desconecta', async () => {
    show(upToDate);
    replies.cloud_unlink = {
      status: 200,
      body: { cloud_unlinked: true, already_unlinked: false, status: notLinked },
    };
    await renderCloud();
    fireEvent.click(within(statusSection()).getByRole('button', { name: 'Desconectar' }));
    let dialog = await screen.findByRole('alertdialog', { name: 'Desconectar esta sucursal' });
    expect(textOf(dialog.querySelector('.dialog-message'))).toBe(
      'Dejarás de enviar datos. Los que ya subieron se quedan en la nube. Para volver a conectar necesitarás una clave nueva.',
    );
    fireEvent.click(within(dialog).getByRole('button', { name: 'Seguir conectado' }));
    await waitFor(() => expect(screen.queryByRole('alertdialog')).toBeNull());
    expect(sent('cloud_unlink')).toHaveLength(0);

    fireEvent.click(within(statusSection()).getByRole('button', { name: 'Desconectar' }));
    dialog = await screen.findByRole('alertdialog', { name: 'Desconectar esta sucursal' });
    fireEvent.click(within(dialog).getByRole('button', { name: 'Desconectar' }));
    await waitFor(() => expect(sent('cloud_unlink')).toHaveLength(1));
    expect(sent('cloud_unlink')[0]!.args.body).toEqual({ confirmed: true });
    await screen.findByText(
      'Sucursal desconectada de ADEL POS Cloud. Los datos que ya subieron se quedan en la nube.',
    );
    expect(await screen.findByRole('region', { name: 'Conectar esta sucursal' })).toBeTruthy();
  });

  it('sin respuesta de la nube ofrece desconectar solo en esta computadora, con otra confirmación', async () => {
    show(upToDate);
    const unreachableMessage =
      'No se pudo conectar con ADEL POS Cloud. Revisa la conexión a internet y la dirección, e inténtalo de nuevo.';
    replies.cloud_unlink = (args) =>
      (args.body as { force?: boolean }).force
        ? {
            status: 200,
            body: { cloud_unlinked: false, already_unlinked: false, status: notLinked },
          }
        : rejection(503, 'CLOUD_UNREACHABLE', unreachableMessage, { reason: 'network' });
    await renderCloud();
    fireEvent.click(within(statusSection()).getByRole('button', { name: 'Desconectar' }));
    let dialog = await screen.findByRole('alertdialog', { name: 'Desconectar esta sucursal' });
    fireEvent.click(within(dialog).getByRole('button', { name: 'Desconectar' }));
    dialog = await screen.findByRole('alertdialog', { name: 'ADEL POS Cloud no respondió' });
    expect(blockText(dialog.querySelector('.dialog-message'))).toBe(
      `${unreachableMessage} Puedes desconectar solo en esta computadora: deja de enviar datos ahora, pero en ADEL POS Cloud la sucursal seguirá apareciendo conectada. Para volver a conectar necesitarás una clave nueva.`,
    );
    fireEvent.click(
      within(dialog).getByRole('button', { name: 'Desconectar solo en esta computadora' }),
    );
    await waitFor(() => expect(sent('cloud_unlink')).toHaveLength(2));
    expect(sent('cloud_unlink')[1]!.args.body).toEqual({ confirmed: true, force: true });
    await screen.findByText(
      'Sucursal desconectada solo en esta computadora. En ADEL POS Cloud seguirá apareciendo conectada.',
    );
  });

  it('se puede no forzar, y los demás rechazos solo se dicen', async () => {
    show(upToDate);
    replies.cloud_unlink = rejection(
      503,
      'CLOUD_UNAVAILABLE',
      'ADEL POS Cloud no está disponible en este momento.',
    );
    await renderCloud();
    fireEvent.click(within(statusSection()).getByRole('button', { name: 'Desconectar' }));
    let dialog = await screen.findByRole('alertdialog', { name: 'Desconectar esta sucursal' });
    fireEvent.click(within(dialog).getByRole('button', { name: 'Desconectar' }));
    dialog = await screen.findByRole('alertdialog', { name: 'ADEL POS Cloud no respondió' });
    fireEvent.click(within(dialog).getByRole('button', { name: 'Seguir conectado' }));
    await waitFor(() => expect(screen.queryByRole('alertdialog')).toBeNull());
    expect(sent('cloud_unlink')).toHaveLength(1);

    replies.cloud_unlink = rejection(
      409,
      'CLOUD_REJECTED',
      'Esta computadora ya está conectada a otra sucursal de ADEL POS Cloud. Desconéctala primero.',
      { cloud_code: 'installation_linked_elsewhere' },
    );
    fireEvent.click(within(statusSection()).getByRole('button', { name: 'Desconectar' }));
    dialog = await screen.findByRole('alertdialog', { name: 'Desconectar esta sucursal' });
    fireEvent.click(within(dialog).getByRole('button', { name: 'Desconectar' }));
    await screen.findByText(
      'Esta computadora ya está conectada a otra sucursal de ADEL POS Cloud. Desconéctala primero.',
    );
    expect(screen.queryByRole('alertdialog')).toBeNull();
    expect(sent('cloud_unlink')).toHaveLength(2);
  });
});

describe('«Empezar de nuevo el envío» (§1.3)', () => {
  it('está escondido en «Soporte técnico», dice que solo es si soporte lo pide y se confirma', async () => {
    show(upToDate);
    replies.cloud_new_epoch = { status: 200, body: { released: [], status: loadingHistory } };
    await renderCloud();
    expect(screen.queryByRole('button', { name: 'Empezar de nuevo el envío' })).toBeNull();
    const support = screen.getByRole('button', { name: /Soporte técnico/ });
    expect(support.getAttribute('aria-expanded')).toBe('false');
    expect(textOf(support)).toContain('Solo si soporte te lo pide');
    fireEvent.click(support);
    const panel = screen.getByRole('region', { name: /Soporte técnico/ });
    expect(textOf(panel)).toContain('Usa estas opciones solo si soporte te lo pide.');
    expect(textOf(panel)).toContain('Solo se usa si soporte lo pide.');
    // La dirección guardada solo se ve aquí, para soporte.
    expect(textOf(panel)).toContain('https://cloud.sicrat.com/api/v1');
    expect(textOf(statusSection())).not.toContain('https://');
    fireEvent.click(within(panel).getByRole('button', { name: 'Empezar de nuevo el envío' }));
    const dialog = await screen.findByRole('alertdialog', { name: 'Empezar de nuevo el envío' });
    expect(textOf(dialog.querySelector('.dialog-message'))).toBe(
      'Solo hazlo si soporte te lo pidió. Todos los datos de esta sucursal se vuelven a enviar a ADEL POS Cloud desde el principio, sin duplicarse; puede tardar un rato.',
    );
    fireEvent.click(within(dialog).getByRole('button', { name: 'Empezar de nuevo el envío' }));
    await waitFor(() => expect(sent('cloud_new_epoch')).toHaveLength(1));
    expect(sent('cloud_new_epoch')[0]!.args.body).toEqual({ confirmed: true });
    await screen.findByText(
      'Se empezó de nuevo el envío: los datos de esta sucursal se vuelven a enviar a ADEL POS Cloud.',
    );
    await waitFor(() =>
      expect(fact(statusSection(), 'Historial')).toBe('Subiendo historial: 45 %'),
    );
  });

  it('sin vincular no existe', async () => {
    await renderCloud();
    expect(screen.queryByRole('button', { name: /Soporte técnico/ })).toBeNull();
  });
});

describe('actualización (N2-D6)', () => {
  it('se vuelve a leer cada 30 s mientras la pantalla está abierta, y con «Actualizar»', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: false });
    show(loadingHistory);
    render(<CloudPage timezone={timezone} />);
    await act(async () => {
      await vi.advanceTimersByTimeAsync(0);
    });
    expect(sent('cloud_status')).toHaveLength(1);
    expect(fact(statusSection(), 'Historial')).toBe('Subiendo historial: 45 %');
    show(upToDate);
    await act(async () => {
      await vi.advanceTimersByTimeAsync(cloudRefreshInterval - 1);
    });
    expect(sent('cloud_status')).toHaveLength(1);
    await act(async () => {
      await vi.advanceTimersByTimeAsync(1);
    });
    expect(sent('cloud_status')).toHaveLength(2);
    expect(fact(statusSection(), 'Historial')).toBe('Historial completo');
    await act(async () => {
      await vi.advanceTimersByTimeAsync(cloudRefreshInterval);
    });
    expect(sent('cloud_status')).toHaveLength(3);

    // «Actualizar» consulta en el momento.
    show(loadingHistory);
    fireEvent.click(screen.getByRole('button', { name: 'Actualizar' }));
    await act(async () => {
      await vi.advanceTimersByTimeAsync(0);
    });
    expect(sent('cloud_status')).toHaveLength(4);
    expect(fact(statusSection(), 'Historial')).toBe('Subiendo historial: 45 %');

    // Al salir de la pantalla deja de consultar.
    cleanup();
    await act(async () => {
      await vi.advanceTimersByTimeAsync(cloudRefreshInterval * 3);
    });
    expect(sent('cloud_status')).toHaveLength(4);
  });
});

describe('dónde y quién (§1.1, N2-D1)', () => {
  const settingsReplies = () => {
    // Configuración general sin sus datos: aquí solo importan los botones del título.
    for (const operation of [
      'settings',
      'settings_business_day',
      'settings_features',
      'settings_long_open_hours',
    ]) {
      replies[operation] = rejection(500, 'TEST_NOT_NEEDED', 'Sin datos en esta prueba.');
    }
  };

  function renderSettings(permissions: string[], onOpenCloud = vi.fn()) {
    render(
      <SettingsPage
        can={(key) => permissions.includes(key)}
        onSaved={async () => undefined}
        onOpenStatus={() => undefined}
        onOpenLicense={() => undefined}
        onOpenCloud={onOpenCloud}
      />,
    );
    return onOpenCloud;
  }

  it('en Configuración, junto a «Licencia», con la capacidad y «Administrar Reportes en línea»', async () => {
    settingsReplies();
    const onOpenCloud = renderSettings(['settings.read', 'cloud.manage']);
    await screen.findByRole('heading', { name: 'Configuración general' });
    const buttons = Array.from(document.querySelectorAll('.page-title button')).map(textOf);
    expect(buttons).toEqual(['Licencia', 'Reportes en línea', 'Ver estado del sistema']);
    fireEvent.click(screen.getByRole('button', { name: 'Reportes en línea' }));
    expect(onOpenCloud).toHaveBeenCalledTimes(1);
  });

  it('sin el permiso o sin la capacidad no aparece', async () => {
    settingsReplies();
    renderSettings(['settings.read', 'settings.manage']);
    await screen.findByRole('heading', { name: 'Configuración general' });
    expect(screen.queryByRole('button', { name: 'Reportes en línea' })).toBeNull();
    cleanup();
    rememberServerCapabilities([licenseCapability, licenseCloudCapability]);
    renderSettings(['settings.read', 'cloud.manage']);
    await screen.findByRole('heading', { name: 'Configuración general' });
    expect(screen.queryByRole('button', { name: 'Reportes en línea' })).toBeNull();
  });

  it('la sección pide la capacidad y el permiso, y no es un mosaico', () => {
    const entry = sectionByID('cloud');
    expect(entry).toMatchObject({
      label: 'Reportes en línea',
      parent: 'settings',
      permission: 'cloud.manage',
      capability: 'cloud-link-v1',
      hiddenTile: true,
    });
    expect(canOpen('cloud', ['settings.read', 'cloud.manage'])).toBe(true);
    expect(canOpen('cloud', ['settings.read', 'settings.manage'])).toBe(false);
    expect(tilesOf('settings', ['settings.read', 'cloud.manage'])).toEqual([]);
    rememberServerCapabilities([licenseCapability]);
    expect(canOpen('cloud', ['settings.read', 'cloud.manage'])).toBe(false);
  });
});

describe('regla de textos (§1.4)', () => {
  // Lo que nunca se muestra: las palabras del contrato, los códigos y el inglés.
  const forbidden =
    /\b(épocas?|lotes?|flujos?|cuarentenas?|epoch|batch(es)?|stream|quarantine|live|history|not_linked|up_to_date|sending|paused|stopped|sequence_conflict|installation_unlinked|cloud_inactive|network|timeout|mismatch|link_code|notice|undefined|null|NaN)\b/i;

  async function visibleText(status: CloudStatus) {
    show(status);
    await renderCloud();
    const parts = [textOf(document.querySelector('main') ?? document.body)];
    // También el contenido de «Soporte técnico» y los diálogos.
    const support = screen.queryByRole('button', { name: /Soporte técnico/ });
    if (support) {
      fireEvent.click(support);
      parts.push(textOf(screen.getByRole('region', { name: /Soporte técnico/ })));
      fireEvent.click(screen.getByRole('button', { name: 'Empezar de nuevo el envío' }));
      parts.push(textOf(await screen.findByRole('alertdialog')));
      fireEvent.click(screen.getByRole('button', { name: 'No hacer nada' }));
      fireEvent.click(within(statusSection()).getByRole('button', { name: 'Desconectar' }));
      parts.push(textOf(await screen.findByRole('alertdialog')));
      fireEvent.click(screen.getByRole('button', { name: 'Seguir conectado' }));
    }
    cleanup();
    return parts.join(' ');
  }

  it('ningún estado muestra «época», «lote», «flujo», «cuarentena», códigos ni inglés', async () => {
    replies.license_status = { status: 200, body: licenseStatus(withoutCloud) };
    for (const status of [
      notLinked,
      upToDate,
      loadingHistory,
      offline,
      withNotices,
      copiedInstallation,
      notIncluded,
      closedInCloud,
      { ...notLinked, available: false, state: 'unavailable' as const },
    ]) {
      const text = await visibleText(status);
      expect(text.length).toBeGreaterThan(50);
      // La dirección de soporte (/api/v1) se quita: es el dato técnico que se muestra a propósito.
      expect(text.replace(/https:\/\/\S+/g, ''), status.state).not.toMatch(forbidden);
    }
  });
});
