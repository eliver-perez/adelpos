// @vitest-environment jsdom

import { act, cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
  cloudAutoLinkCapability,
  cloudAutoTexts,
  cloudBusyUntilText,
  cloudLinkCapability,
  cloudNoticeTargetText,
  cloudNoticeText,
  cloudRecheckAtText,
  cloudRefreshInterval,
  cloudTime,
} from '../services/cloud';
import type { CloudAutoCheck, CloudAutoStatus, CloudStatus } from '../services/cloud';
import { licenseCapability, licenseCloudCapability, licenseDate } from '../services/license';
import type { LicenseStatus } from '../services/license';
import { rememberServerCapabilities } from '../services/serverCapabilities';
import { CloudAutoNotice } from './cloud/CloudAutoNotice';
import { CloudPage } from './cloud/CloudPage';
import { ServerOnlyPage } from './server/ServerOnlyPage';

// Etapa N3 (Fase C; §3 de la especificación, la forma de la Fase 0 §4 y N3-D1 a N3-D23): la conexión automática en
// Configuración › Reportes en línea con las respuestas simuladas de Go. Solo se sustituye el transporte nativo; los
// textos salen de services/cloud.ts. Cada estado de la §3.2 con su texto, sus botones y la clave donde corresponde; el
// aviso versión 2 con destino (texto exacto); que cada botón automático manda la aceptación, su versión, la intención y
// el destino; cuándo se consulta (al abrir y con «Volver a revisar», nunca en la relectura de 30 s); y el aviso de la
// pantalla principal (quién lo ve, que abre la pantalla y que cerrado no vuelve hasta la siguiente revisión).
//
// Etapa N3.1 (docs/etapas/ETAPA_N3_1_NUBE_BRANCH_ID.md §3): el destino trae su `branch_id` (contrato 1.1.1) y los tres
// botones lo mandan; con CLOUD_AUTO_TARGET_CHANGED por `branch_mismatch`, el destino nuevo con su aviso y otra
// aceptación; con el mismo `branch_id` y otro nombre, el nombre nuevo; y una nube 1.1.0, sin `branch_id`.

const native = vi.hoisted(() => ({ invoke: vi.fn() }));
vi.mock('@tauri-apps/api/core', () => ({ invoke: native.invoke, isTauri: () => true }));

const timezone = 'America/Monterrey';

function textOf(element: Element | null | undefined) {
  return (element?.textContent ?? '').replace(/\s+/g, ' ').trim();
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

// --- Respuestas simuladas -------------------------------------------------------------------------------------------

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
  linked_at: '2026-12-13T18:01:00.000000Z',
};

const activeCloud = {
  active: true,
  reason: 'active',
  license_id: '10000000-0000-4000-8000-000000000101',
  license_revision: 3,
  until: '2026-12-16T06:30:00.000000Z',
  grace_ends_at: '2026-12-21T06:30:00.000000Z',
  evaluated_at: '2026-12-13T18:00:00.000000Z',
};

const linked: CloudStatus = {
  ...notLinked,
  state: 'sending',
  linked: true,
  cloud_url: 'https://cloud.sicrat.com/api/v1',
  link,
  history: { started: true, sent_records: 0, total_records: 2000, complete: false, percent: 0 },
  cloud: activeCloud,
  remote: { link, cloud: activeCloud },
};

const closedInCloud: CloudStatus = {
  ...linked,
  state: 'stopped',
  stopped: {
    scope: 'all',
    code: 'installation_unlinked',
    message: 'Esta sucursal ya no está conectada a ADEL POS Cloud.',
  },
  remote: null,
};

const serverID = '4f0c2a51-7d3e-4b8a-9c1f-2e6d8a0b5c73';
const address = 'https://cloud.sicrat.com';
const branchID = 'b7e3c1a2-5d4f-4e6a-9b8c-0d1e2f3a4b5c';
const target = {
  branch_id: branchID,
  account_name: 'Restaurante de Pruebas',
  branch_name: 'Sucursal Norte',
  replaces_installation: false,
};
const targetName = 'Restaurante de Pruebas — Sucursal Norte';

const autoStatus: CloudAutoStatus = {
  available: true,
  server_id: serverID,
  default_address: address,
  linked: false,
  notice: null,
  check: null,
};

// Los textos de la nube (contrato 7.2 y 5 bis.6), que la pantalla muestra tal cual (§3.4).
const messages = {
  replacementAvailable:
    'Esta sucursal ya está conectada desde otra computadora. Puedes pedirle al administrador que conecte esta en su lugar, o usar una clave de conexión.',
  replacementPending:
    'Ya pediste conectar esta computadora en lugar de la otra. Espera la aprobación del administrador o usa una clave de conexión.',
  replacementRequested:
    'Esta sucursal ya está conectada desde otra computadora. Pedimos la aprobación del administrador para cambiarla; intenta de nuevo cuando la apruebe o usa una clave de conexión.',
  branchNotReady:
    'Tu servicio está contratado; tu cuenta aún se está preparando. Intenta más tarde o usa una clave de conexión.',
  accountSuspended:
    'Tu cuenta de ADEL POS Cloud está suspendida. Los datos se guardan en el restaurante y se enviarán cuando se reactive.',
  autoLinkDisabled: 'Esta sucursal no admite la conexión automática. Pide una clave de conexión.',
  cloudInactive:
    'Tu licencia no incluye ADEL POS Cloud o ya venció. Los datos se guardan en el restaurante y se enviarán cuando se active.',
  linkedElsewhere:
    'Esta computadora ya está conectada a otra sucursal de ADEL POS Cloud. Desconéctala primero.',
  licenseInvalid:
    'ADEL POS Cloud no pudo comprobar la licencia de esta computadora. Actualiza tu licencia e intenta de nuevo.',
  unreachable:
    'No se pudo conectar con ADEL POS Cloud. Revisa la conexión a internet y la dirección, e inténtalo de nuevo.',
  busy: 'ADEL POS Cloud recibió demasiadas solicitudes. Espera un momento e inténtalo de nuevo.',
  targetChanged: 'Lo que dice ADEL POS Cloud cambió. Revisa otra vez antes de conectar.',
  // Contrato 1.1.1, 7.2: el texto de branch_mismatch, que Go responde con CLOUD_AUTO_TARGET_CHANGED.
  branchMismatch: 'La sucursal cambió desde que revisaste. Vuelve a revisar antes de conectar.',
};

function checkOf(state: string, overrides: Partial<CloudAutoCheck> = {}): CloudAutoCheck {
  return {
    state,
    message: '',
    target: null,
    replacement: null,
    elsewhere: null,
    license_reason: null,
    cloud: activeCloud,
    error: null,
    link_code: true,
    intent: null,
    server_id: serverID,
    address: 'https://cloud.sicrat.com/api/v1',
    checked_at: '2026-12-13T18:00:00.000000Z',
    recheck_after: '2026-12-13T18:02:00.000000Z',
    recheck_wait_seconds: 120,
    fresh: true,
    ...overrides,
  };
}

const ready = checkOf('ready', { target, intent: 'connect' });

const readyReplacing = checkOf('ready_replacing', {
  target: { ...target, replaces_installation: true },
  intent: 'connect',
});

const alreadyLinked = checkOf('already_linked', { target, link_code: false, intent: 'recover' });

const replacementAvailable = checkOf('replacement_available', {
  message: messages.replacementAvailable,
  target: { ...target, replaces_installation: true },
  intent: 'replace',
});

const replacementRejected = checkOf('replacement_rejected', {
  message: messages.replacementAvailable,
  target: { ...target, replaces_installation: true },
  replacement: {
    status: 'rejected',
    requested_at: '2026-12-13T17:40:00.000000Z',
    decided_at: '2026-12-13T17:55:00.000000Z',
  },
  intent: 'replace',
});

const replacementExpired = checkOf('replacement_expired', {
  message: messages.replacementAvailable,
  target: { ...target, replaces_installation: true },
  replacement: {
    status: 'expired',
    requested_at: '2026-12-03T17:40:00.000000Z',
    decided_at: '2026-12-04T10:00:00.000000Z',
  },
  intent: 'replace',
});

const replacementPending = checkOf('replacement_pending', {
  message: messages.replacementPending,
  target: { ...target, replaces_installation: true },
  replacement: { status: 'pending', requested_at: '2026-12-13T17:40:00.000000Z', decided_at: null },
});

const branchNotReady = checkOf('branch_not_ready', { message: messages.branchNotReady });

const accountSuspended = checkOf('account_suspended', {
  message: messages.accountSuspended,
  link_code: false,
});

const autoLinkDisabled = checkOf('auto_link_disabled', { message: messages.autoLinkDisabled });

const cloudInactive = checkOf('cloud_inactive', {
  message: messages.cloudInactive,
  cloud: { ...activeCloud, active: false, reason: 'expired' },
});

const linkedElsewhere = checkOf('linked_elsewhere', {
  message: messages.linkedElsewhere,
  elsewhere: { account_name: 'Otra Cuenta', branch_name: 'Centro' },
  link_code: false,
});

const licenseInvalid = checkOf('license_invalid', {
  message: messages.licenseInvalid,
  license_reason: 'revision_older',
  link_code: false,
});

const rejectedOther = checkOf('rejected_other', {
  message: 'ADEL POS Cloud no permite conectar esta sucursal por ahora.',
});

const unsupported = checkOf('unsupported', { cloud: null });

const notApplicable = checkOf('not_applicable', { cloud: null, recheck_wait_seconds: 0 });

const failedNetwork = checkOf('failed', {
  message: messages.unreachable,
  cloud: null,
  error: { code: 'CLOUD_UNREACHABLE', message: messages.unreachable },
  recheck_wait_seconds: 10,
  recheck_after: '2026-12-13T18:00:10.000000Z',
});

const failedBusy = checkOf('failed', {
  message: messages.busy,
  cloud: null,
  error: {
    code: 'CLOUD_BUSY',
    message: messages.busy,
    cloud_code: 'rate_limited',
    retry_after_seconds: 300,
  },
  recheck_wait_seconds: 300,
  recheck_after: '2026-12-13T18:05:00.000000Z',
});

const failedProgram = checkOf('failed', {
  message: 'ADEL POS Cloud no aceptó la consulta. Avisa a soporte.',
  cloud: null,
  error: {
    code: 'CLOUD_REJECTED',
    message: 'ADEL POS Cloud no aceptó la consulta. Avisa a soporte.',
    cloud_code: 'invalid_request',
  },
});

function licenseStatus(): LicenseStatus {
  const cloud = {
    active: true,
    reason: 'active',
    source: 'addon' as const,
    until: '2026-12-16T06:30:00Z',
    grace_days: 5,
    grace_ends_at: '2026-12-21T06:30:00Z',
  };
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
      license_revision: 3,
      plan: { plan_id: 'premium', name: 'Plan premium', custom: false },
      limits: { cash_registers: 3, order_takers: 3, kitchen_displays: 3 },
      features: { cloud: true },
      issued_at: '2026-11-23T16:00:00Z',
      period_starts_at: '2026-11-23T16:00:00Z',
      updates_until: '2026-12-23T16:00:00Z',
      perpetual: false,
      expires_at: '2026-12-23T16:00:00Z',
      grace_days: 5,
      grace_ends_at: '2026-12-28T16:00:00Z',
      cloud,
    },
    server_id: serverID,
    effective_now: '2026-12-13T18:00:00Z',
    can_manage: true,
    identity_regeneration_available: false,
  };
}

beforeEach(() => {
  rememberServerCapabilities([
    licenseCapability,
    licenseCloudCapability,
    cloudLinkCapability,
    cloudAutoLinkCapability,
  ]);
  window.localStorage.clear();
  calls = [];
  replies = {
    cloud_status: { status: 200, body: notLinked },
    cloud_auto_status: { status: 200, body: autoStatus },
    cloud_auto_check: { status: 200, body: ready },
    license_status: { status: 200, body: licenseStatus() },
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
  window.localStorage.clear();
});

function answer(check: CloudAutoCheck) {
  replies.cloud_auto_check = { status: 200, body: check };
}

async function renderCloud(canManageLicense = true) {
  render(<CloudPage timezone={timezone} canManageLicense={canManageLicense} />);
  await screen.findByRole('heading', { name: 'Reportes en línea' });
  await waitFor(() =>
    expect(screen.queryByText('Consultando el estado de Reportes en línea…')).toBeNull(),
  );
  await waitFor(() => expect(screen.queryByText(cloudAutoTexts.checking)).toBeNull());
}

function autoSection() {
  return screen.getByRole('region', { name: 'Conexión automática' });
}

function lines() {
  return Array.from(screen.getByTestId('cloud-auto-lines').querySelectorAll('p')).map(textOf);
}

// Los botones del renglón de botones de la sección, por su texto.
function buttons() {
  return Array.from(autoSection().querySelectorAll('.button-row button')).map(textOf);
}

function keyForm() {
  return screen.queryByRole('region', { name: /^Conectar (esta sucursal|de nuevo)$/ });
}

function hint() {
  return textOf(screen.queryByTestId('cloud-auto-hint'));
}

// Una frase que termina con una fecha u hora: en es-MX, «a.m.» y «p.m.» ya traen su punto (defecto D-1).
function sentence(text: string) {
  return text.endsWith('.') ? text : `${text}.`;
}

function recheckAt(check: CloudAutoCheck) {
  return sentence(`Podrás volver a revisar a las ${cloudTime(check.recheck_after, timezone)}`);
}

// El aviso con destino: el texto exacto de la versión 2, la primera frase en negritas y el destino en cursivas.
function expectTargetNotice() {
  const note = within(autoSection()).getByRole('note', { name: 'Aviso' });
  expect(textOf(note)).toBe(cloudNoticeTargetText(targetName));
  expect(textOf(note.querySelector('strong'))).toBe(
    `Vas a conectar esta computadora a ${targetName}.`,
  );
  expect(textOf(note.querySelector('strong em'))).toBe(targetName);
  return note;
}

const linkBody = (intent: string) => ({
  address: 'https://cloud.sicrat.com/api/v1',
  intent,
  notice_accepted: true,
  notice_version: '2',
  target: {
    branch_id: branchID,
    account_name: 'Restaurante de Pruebas',
    branch_name: 'Sucursal Norte',
  },
});

describe('cada estado de la §3.2', () => {
  it('lista para conectar: el destino, el aviso con destino y «Aceptar y conectar»; la clave como alternativa', async () => {
    replies.cloud_auto_link = { status: 200, body: linked };
    await renderCloud();
    expect(sent('cloud_auto_status')).toHaveLength(1);
    expect(sent('cloud_auto_check')).toHaveLength(1);
    expect(sent('cloud_auto_check')[0]!.args.body).toEqual({ address });
    expect(lines()).toEqual([
      `Tu sucursal está lista para conectarse a Reportes en línea: ${targetName}.`,
    ]);
    const note = expectTargetNotice();
    // Con «Aceptar y conectar» no hace falta la línea de la aceptación (N3-D23).
    expect(textOf(autoSection())).not.toContain('aceptas este aviso');
    expect(buttons()).toEqual(['Aceptar y conectar', 'Usar una clave de conexión']);
    const connect = within(autoSection()).getByRole('button', { name: 'Aceptar y conectar' });
    expect(connect.getAttribute('aria-describedby')).toBe(note.id);
    // La clave está detrás de su botón, con el aviso sin destino y su casilla «Entendido».
    expect(keyForm()).toBeNull();
    const useKey = within(autoSection()).getByRole('button', {
      name: 'Usar una clave de conexión',
    });
    expect(useKey.getAttribute('aria-expanded')).toBe('false');
    fireEvent.click(useKey);
    expect(useKey.getAttribute('aria-expanded')).toBe('true');
    const form = keyForm()!;
    expect(within(form).getByRole('heading', { name: 'Conectar esta sucursal' })).toBeTruthy();
    expect(textOf(within(form).getByRole('note', { name: 'Aviso' }))).toBe(cloudNoticeText);
    expect(within(form).getByRole('checkbox', { name: 'Entendido' })).toBeTruthy();
    fireEvent.click(useKey);
    expect(keyForm()).toBeNull();

    fireEvent.click(connect);
    await waitFor(() => expect(sent('cloud_auto_link')).toHaveLength(1));
    expect(sent('cloud_auto_link')[0]!.args.body).toEqual(linkBody('connect'));
    await screen.findByText(`Sucursal conectada a ADEL POS Cloud: ${targetName}.`);
    expect(textOf(await screen.findByTestId('cloud-connected'))).toBe(`Conectado a ${targetName}`);
    expect(screen.queryByRole('region', { name: 'Conexión automática' })).toBeNull();
  });

  it('lista con el cambio aprobado: que reemplaza a la otra computadora, el aviso y «Aceptar y conectar»', async () => {
    answer(readyReplacing);
    await renderCloud();
    expect(lines()).toEqual([
      `El administrador aprobó conectar esta computadora a ${targetName} en lugar de la que estaba conectada. Esa computadora dejará de enviar datos.`,
    ]);
    expectTargetNotice();
    expect(buttons()).toEqual(['Aceptar y conectar', 'Usar una clave de conexión']);
  });

  it('ya vinculada en la nube: el destino, el aviso, la línea de la aceptación y «Recuperar la conexión», sin la clave', async () => {
    answer(alreadyLinked);
    await renderCloud();
    expect(lines()).toEqual([`Esta computadora ya está conectada a ${targetName} en la nube.`]);
    expectTargetNotice();
    expect(
      within(autoSection()).getByText('Al presionar «Recuperar la conexión» aceptas este aviso.'),
    ).toBeTruthy();
    expect(buttons()).toEqual(['Recuperar la conexión']);
    expect(keyForm()).toBeNull();
  });

  it('otra computadora conectada, sin solicitud: el destino, que la reemplazará, el aviso y «Pedir el cambio»', async () => {
    answer(replacementAvailable);
    await renderCloud();
    expect(lines()).toEqual([
      messages.replacementAvailable,
      `Si el administrador lo aprueba, esta computadora reemplazará a la que está conectada a ${targetName}.`,
    ]);
    expectTargetNotice();
    expect(
      within(autoSection()).getByText('Al presionar «Pedir el cambio» aceptas este aviso.'),
    ).toBeTruthy();
    expect(buttons()).toEqual(['Pedir el cambio', 'Usar una clave de conexión']);
  });

  it('el cambio rechazado o vencido se dice con palabras sencillas y se puede pedir otra vez', async () => {
    answer(replacementRejected);
    await renderCloud();
    expect(lines()).toEqual([
      messages.replacementAvailable,
      sentence(
        `El administrador rechazó el cambio el ${licenseDate('2026-12-13T17:55:00.000000Z', timezone)}`,
      ),
      `Si el administrador lo aprueba, esta computadora reemplazará a la que está conectada a ${targetName}.`,
    ]);
    expectTargetNotice();
    expect(buttons()).toEqual(['Pedir el cambio', 'Usar una clave de conexión']);
    cleanup();
    answer(replacementExpired);
    await renderCloud();
    expect(lines()).toEqual([
      messages.replacementAvailable,
      'La aprobación del cambio venció sin usarse.',
      `Si el administrador lo aprueba, esta computadora reemplazará a la que está conectada a ${targetName}.`,
    ]);
    expectTargetNotice();
    expect(buttons()).toEqual(['Pedir el cambio', 'Usar una clave de conexión']);
  });

  it('con solicitud pendiente: «Pediste el cambio el …», el código de esta computadora y «Volver a revisar» con su espera', async () => {
    answer(replacementPending);
    await renderCloud();
    expect(lines()).toEqual([
      messages.replacementPending,
      sentence(`Pediste el cambio el ${licenseDate('2026-12-13T17:40:00.000000Z', timezone)}`),
    ]);
    // El server_id es el único identificador que se muestra (§3.2 y §3.4).
    expect(textOf(screen.getByTestId('cloud-auto-server-id'))).toBe(serverID);
    expect(textOf(autoSection())).toContain('Código de esta computadora');
    expect(within(autoSection()).queryByRole('note', { name: 'Aviso' })).toBeNull();
    expect(buttons()).toEqual(['Volver a revisar', 'Usar una clave de conexión']);
    // Apagado mientras Go reutiliza la respuesta, con la hora en que se podrá.
    expect(disabled(within(autoSection()).getByRole('button', { name: 'Volver a revisar' }))).toBe(
      true,
    );
    expect(hint()).toBe(recheckAt(replacementPending));
  });

  it.each([
    ['de la mañana', '2026-12-13T15:10:00.000000Z'],
    ['de la tarde', '2026-12-14T05:39:00.000000Z'],
  ])(
    'ninguna línea con fecha u hora termina en «..», con una hora %s (defecto D-1)',
    async (_, at) => {
      const time = cloudTime(at, timezone);
      for (const check of [
        {
          ...replacementPending,
          replacement: { status: 'pending', requested_at: at, decided_at: null },
          recheck_after: at,
        },
        {
          ...replacementRejected,
          replacement: { status: 'rejected', requested_at: at, decided_at: at },
          recheck_after: at,
        },
        { ...failedBusy, recheck_after: at },
      ]) {
        answer(check);
        await renderCloud();
        const shown = [...lines(), hint()].filter((line) => line !== '');
        expect(
          shown.some((line) => line.includes(time)),
          check.state,
        ).toBe(true);
        for (const line of shown) {
          expect(line, line).toMatch(/[^.]\.$/);
        }
        cleanup();
      }
      // La espera de un CLOUD_BUSY al vincular y la de «Volver a revisar», con la misma hora.
      for (const text of [
        cloudRecheckAtText(at, timezone),
        cloudBusyUntilText(Date.parse(at), timezone),
      ]) {
        expect(text).toContain(time);
        expect(text, text).toMatch(/[^.]\.$/);
      }
    },
  );

  it('la sucursal todavía no existe: su texto, «Volver a revisar» y la clave', async () => {
    answer({ ...branchNotReady, recheck_wait_seconds: 0 });
    await renderCloud();
    expect(lines()).toEqual([messages.branchNotReady]);
    expect(buttons()).toEqual(['Volver a revisar', 'Usar una clave de conexión']);
    expect(disabled(within(autoSection()).getByRole('button', { name: 'Volver a revisar' }))).toBe(
      false,
    );
    expect(hint()).toBe('');
  });

  it('suspendida: solo su texto, sin la clave ni nada que vincule', async () => {
    answer(accountSuspended);
    await renderCloud();
    expect(lines()).toEqual([messages.accountSuspended]);
    expect(buttons()).toEqual([]);
    expect(keyForm()).toBeNull();
    expect(screen.queryByRole('button', { name: /Conectar|Usar una clave/ })).toBeNull();
  });

  it('conexión automática apagada: su texto y la clave a la vista', async () => {
    answer(autoLinkDisabled);
    await renderCloud();
    expect(lines()).toEqual([messages.autoLinkDisabled]);
    expect(buttons()).toEqual([]);
    expect(
      within(keyForm()!).getByRole('heading', { name: 'Conectar esta sucursal' }),
    ).toBeTruthy();
  });

  it('función inactiva en la nube: «Buscar actualización», «Volver a revisar» y la clave (N3-D2, N3-D19)', async () => {
    answer(cloudInactive);
    replies.license_refresh = { status: 200, body: licenseStatus() };
    await renderCloud();
    expect(lines()).toEqual([messages.cloudInactive]);
    expect(buttons()).toEqual([
      'Buscar actualización',
      'Volver a revisar',
      'Usar una clave de conexión',
    ]);
    expect(disabled(within(autoSection()).getByRole('button', { name: 'Volver a revisar' }))).toBe(
      true,
    );
    fireEvent.click(within(autoSection()).getByRole('button', { name: 'Buscar actualización' }));
    await waitFor(() => expect(sent('license_refresh')).toHaveLength(1));
    expect(sent('license_refresh')[0]!.args.body).toEqual({});
    await screen.findByText('Licencia consultada: tiene la información más reciente.');
    // Buscar la actualización no consulta a la nube por sí misma: «Volver a revisar» queda encendido.
    await waitFor(() =>
      expect(hint()).toBe(
        'Presiona «Volver a revisar» para consultar otra vez con la licencia actualizada.',
      ),
    );
    expect(sent('cloud_auto_check')).toHaveLength(1);
    expect(disabled(within(autoSection()).getByRole('button', { name: 'Volver a revisar' }))).toBe(
      false,
    );
    // La línea «En tu licencia» se vuelve a leer.
    expect(sent('license_status').length).toBeGreaterThanOrEqual(2);
  });

  it('sin «Administrar la licencia», «Buscar actualización» es solo un texto (N3-D19)', async () => {
    answer(cloudInactive);
    await renderCloud(false);
    expect(buttons()).toEqual(['Volver a revisar', 'Usar una clave de conexión']);
    expect(
      within(autoSection()).getByText(
        'Pide a quien administra la licencia que busque su actualización en Configuración › Licencia.',
      ),
    ).toBeTruthy();
  });

  it('conectada a otra sucursal: la otra vinculación y «Desconectar» solo en la nube, sin la clave (N3-D13)', async () => {
    answer(linkedElsewhere);
    replies.cloud_unlink = {
      status: 200,
      body: { cloud_unlinked: true, already_unlinked: false, status: notLinked },
    };
    await renderCloud();
    expect(lines()).toEqual([
      messages.linkedElsewhere,
      'Esta computadora está conectada a Otra Cuenta — Centro.',
    ]);
    expect(buttons()).toEqual(['Desconectar']);
    expect(keyForm()).toBeNull();
    fireEvent.click(within(autoSection()).getByRole('button', { name: 'Desconectar' }));
    let dialog = await screen.findByRole('alertdialog', { name: 'Desconectar esta computadora' });
    expect(textOf(dialog.querySelector('.dialog-message'))).toBe(
      'Esta computadora dejará de estar conectada a Otra Cuenta — Centro en ADEL POS Cloud. Los datos que ya subieron se quedan en la nube.',
    );
    fireEvent.click(within(dialog).getByRole('button', { name: 'Seguir conectado' }));
    await waitFor(() => expect(screen.queryByRole('alertdialog')).toBeNull());
    expect(sent('cloud_unlink')).toHaveLength(0);
    fireEvent.click(within(autoSection()).getByRole('button', { name: 'Desconectar' }));
    dialog = await screen.findByRole('alertdialog', { name: 'Desconectar esta computadora' });
    fireEvent.click(within(dialog).getByRole('button', { name: 'Desconectar' }));
    await waitFor(() => expect(sent('cloud_unlink')).toHaveLength(1));
    expect(sent('cloud_unlink')[0]!.args.body).toEqual({
      confirmed: true,
      elsewhere: true,
      address: 'https://cloud.sicrat.com/api/v1',
    });
    await screen.findByText(
      'Esta computadora se desconectó de la otra sucursal en ADEL POS Cloud.',
    );
    // Lo que se mostraba ya no es lo último de la nube: «Volver a revisar», encendido, y nada que vincule.
    expect(hint()).toBe(
      'Esta computadora ya no está conectada a la otra sucursal. Presiona «Volver a revisar» para conectarla aquí.',
    );
    expect(buttons()).toEqual(['Desconectar', 'Volver a revisar']);
    expect(disabled(within(autoSection()).getByRole('button', { name: 'Desconectar' }))).toBe(true);
    expect(disabled(within(autoSection()).getByRole('button', { name: 'Volver a revisar' }))).toBe(
      false,
    );
    answer({ ...ready, recheck_wait_seconds: 0 });
    fireEvent.click(within(autoSection()).getByRole('button', { name: 'Volver a revisar' }));
    await waitFor(() => expect(sent('cloud_auto_check')).toHaveLength(2));
    await waitFor(() =>
      expect(buttons()).toEqual(['Aceptar y conectar', 'Usar una clave de conexión']),
    );
  });

  it('conectada a otra sucursal que no respondió: el texto y la confirmación sin nombres', async () => {
    answer({ ...linkedElsewhere, elsewhere: null });
    await renderCloud();
    expect(lines()).toEqual([messages.linkedElsewhere]);
    fireEvent.click(within(autoSection()).getByRole('button', { name: 'Desconectar' }));
    const dialog = await screen.findByRole('alertdialog', { name: 'Desconectar esta computadora' });
    expect(textOf(dialog.querySelector('.dialog-message'))).toBe(
      'Esta computadora dejará de estar conectada a la otra sucursal en ADEL POS Cloud. Los datos que ya subieron se quedan en la nube.',
    );
  });

  it('licencia no válida: su texto y «Buscar actualización», sin la clave ni el motivo en inglés', async () => {
    answer(licenseInvalid);
    await renderCloud();
    expect(lines()).toEqual([messages.licenseInvalid]);
    expect(buttons()).toEqual(['Buscar actualización']);
    expect(keyForm()).toBeNull();
    expect(textOf(document.body)).not.toContain('revision_older');
  });

  it('otro rechazo: su texto y la clave a la vista', async () => {
    answer(rejectedOther);
    await renderCloud();
    expect(lines()).toEqual(['ADEL POS Cloud no permite conectar esta sucursal por ahora.']);
    expect(buttons()).toEqual([]);
    expect(keyForm()).toBeTruthy();
  });

  it('una nube anterior a la 1.1.0 o una licencia sin la función: solo la clave, como la N2', async () => {
    for (const check of [unsupported, notApplicable]) {
      answer(check);
      await renderCloud();
      expect(screen.queryByRole('region', { name: 'Conexión automática' })).toBeNull();
      expect(
        within(keyForm()!).getByRole('heading', { name: 'Conectar esta sucursal' }),
      ).toBeTruthy();
      expect(textOf(within(keyForm()!).getByRole('note', { name: 'Aviso' }))).toBe(cloudNoticeText);
      cleanup();
    }
  });

  it('la consulta falló sin respuesta: su texto, «Volver a revisar» y la clave detrás de su botón', async () => {
    answer(failedNetwork);
    await renderCloud();
    expect(lines()).toEqual([messages.unreachable]);
    expect(buttons()).toEqual(['Volver a revisar', 'Usar una clave de conexión']);
    expect(hint()).toBe(recheckAt(failedNetwork));
  });

  it('con CLOUD_BUSY, «Volver a revisar» se apaga lo que pide la nube', async () => {
    answer(failedBusy);
    await renderCloud();
    expect(lines()).toEqual([messages.busy]);
    expect(disabled(within(autoSection()).getByRole('button', { name: 'Volver a revisar' }))).toBe(
      true,
    );
    expect(hint()).toBe(recheckAt(failedBusy));
  });

  it('con un error del programa: su texto, sin «Volver a revisar», y la clave a la vista', async () => {
    answer(failedProgram);
    await renderCloud();
    expect(lines()).toEqual(['ADEL POS Cloud no aceptó la consulta. Avisa a soporte.']);
    expect(buttons()).toEqual([]);
    expect(keyForm()).toBeTruthy();
  });

  it('un rechazo de Go a la consulta (sin licencia vigente): su texto y la clave', async () => {
    replies.cloud_auto_check = rejection(
      409,
      'CLOUD_LICENSE_REQUIRED',
      'Para conectar Reportes en línea, esta computadora necesita una licencia activada.',
    );
    await renderCloud();
    expect(screen.queryByRole('region', { name: 'Conexión automática' })).toBeNull();
    expect(
      screen.getByText(
        'Para conectar Reportes en línea, esta computadora necesita una licencia activada.',
      ),
    ).toBeTruthy();
    expect(keyForm()).toBeTruthy();
  });

  it('sin dirección de la compilación no se consulta: solo la clave (§2.1)', async () => {
    replies.cloud_auto_status = { status: 200, body: { ...autoStatus, default_address: null } };
    show({ ...notLinked, default_address: null });
    await renderCloud();
    expect(sent('cloud_auto_status')).toHaveLength(1);
    expect(sent('cloud_auto_check')).toHaveLength(0);
    expect(screen.queryByRole('region', { name: 'Conexión automática' })).toBeNull();
    expect(keyForm()).toBeTruthy();
  });

  it('sin la capacidad cloud-auto-link-v1 la pantalla es la de la N2 y no pide nada nuevo', async () => {
    rememberServerCapabilities([licenseCapability, licenseCloudCapability, cloudLinkCapability]);
    render(<CloudPage timezone={timezone} canManageLicense />);
    await screen.findByRole('heading', { name: 'Conectar esta sucursal' });
    expect(screen.queryByRole('region', { name: 'Conexión automática' })).toBeNull();
    expect(sent('cloud_auto_status')).toHaveLength(0);
    expect(sent('cloud_auto_check')).toHaveLength(0);
  });

  it('la nube cerró la vinculación: el estado, la conexión automática y la clave para conectar de nuevo', async () => {
    show(closedInCloud);
    answer(autoLinkDisabled);
    await renderCloud();
    expect(textOf(screen.getByTestId('cloud-connected'))).toBe(`Estaba conectado a ${targetName}`);
    expect(lines()).toEqual([messages.autoLinkDisabled]);
    expect(within(keyForm()!).getByRole('heading', { name: 'Conectar de nuevo' })).toBeTruthy();
  });

  it('vinculada: no hay conexión automática ni consultas', async () => {
    show(linked);
    render(<CloudPage timezone={timezone} canManageLicense />);
    await screen.findByTestId('cloud-connected');
    expect(screen.queryByRole('region', { name: 'Conexión automática' })).toBeNull();
    expect(sent('cloud_auto_status')).toHaveLength(0);
    expect(sent('cloud_auto_check')).toHaveLength(0);
  });
});

function show(status: CloudStatus) {
  replies.cloud_status = { status: 200, body: status };
}

describe('los tres botones mandan la aceptación del aviso (N3-D23, N3-D5)', () => {
  it.each([
    ['Aceptar y conectar', 'connect', ready],
    ['Recuperar la conexión', 'recover', alreadyLinked],
    ['Pedir el cambio', 'replace', replacementAvailable],
  ] as const)(
    '«%s» manda notice_accepted, notice_version 2, el intent (%s) y el destino',
    async (label, intent, check) => {
      answer(check);
      replies.cloud_auto_link = { status: 200, body: linked };
      await renderCloud();
      const button = within(autoSection()).getByRole('button', { name: label });
      fireEvent.click(button);
      await waitFor(() => expect(sent('cloud_auto_link')).toHaveLength(1));
      expect(sent('cloud_auto_link')[0]!.args.body).toEqual(linkBody(intent));
      await screen.findByText(`Sucursal conectada a ADEL POS Cloud: ${targetName}.`);
    },
  );

  it('mientras vincula, el botón se apaga y dice «Conectando…»', async () => {
    let release: (reply: Reply) => void = () => undefined;
    native.invoke.mockImplementation(
      async (command: string, args: Record<string, unknown> = {}) => {
        calls.push({ command, args });
        const key = command === 'api_request' ? String(args.operation) : command;
        if (key === 'cloud_auto_link') {
          return new Promise<Reply>((resolve) => {
            release = resolve;
          });
        }
        const reply = replies[key];
        if (typeof reply === 'function') return reply(args);
        return reply ?? { status: 200, body: [] };
      },
    );
    await renderCloud();
    fireEvent.click(within(autoSection()).getByRole('button', { name: 'Aceptar y conectar' }));
    const busy = await within(autoSection()).findByRole('button', { name: 'Conectando…' });
    expect(disabled(busy)).toBe(true);
    await act(async () => release({ status: 200, body: linked }));
    await screen.findByTestId('cloud-connected');
  });

  it('«Pedir el cambio» se apaga después del 409; «Volver a revisar» trae la solicitud pendiente (N3-D18)', async () => {
    answer(replacementAvailable);
    replies.cloud_auto_link = rejection(409, 'CLOUD_REJECTED', messages.replacementRequested, {
      cloud_code: 'replacement_pending_approval',
    });
    await renderCloud();
    fireEvent.click(within(autoSection()).getByRole('button', { name: 'Pedir el cambio' }));
    await screen.findByText(messages.replacementRequested);
    await waitFor(() =>
      expect(disabled(within(autoSection()).getByRole('button', { name: 'Pedir el cambio' }))).toBe(
        true,
      ),
    );
    expect(buttons()).toEqual([
      'Pedir el cambio',
      'Volver a revisar',
      'Usar una clave de conexión',
    ]);
    expect(hint()).toBe(
      'Ya pediste el cambio. Presiona «Volver a revisar» para ver si el administrador lo aprobó.',
    );
    // Go olvidó lo guardado: «Volver a revisar» consulta enseguida.
    const recheck = within(autoSection()).getByRole('button', { name: 'Volver a revisar' });
    expect(disabled(recheck)).toBe(false);
    answer(replacementPending);
    fireEvent.click(recheck);
    await waitFor(() => expect(sent('cloud_auto_check')).toHaveLength(2));
    await waitFor(() => expect(lines()[0]).toBe(messages.replacementPending));
    expect(textOf(screen.getByTestId('cloud-auto-server-id'))).toBe(serverID);
    expect(sent('cloud_auto_link')).toHaveLength(1);
  });

  it('otro rechazo de la nube al vincular: su texto, el botón apagado y «Volver a revisar» encendido', async () => {
    replies.cloud_auto_link = rejection(409, 'CLOUD_REJECTED', messages.autoLinkDisabled, {
      cloud_code: 'auto_link_disabled',
    });
    await renderCloud();
    fireEvent.click(within(autoSection()).getByRole('button', { name: 'Aceptar y conectar' }));
    await screen.findByText(messages.autoLinkDisabled);
    await waitFor(() =>
      expect(
        disabled(within(autoSection()).getByRole('button', { name: 'Aceptar y conectar' })),
      ).toBe(true),
    );
    expect(hint()).toBe('Presiona «Volver a revisar» para ver lo que dice ahora ADEL POS Cloud.');
    expect(disabled(within(autoSection()).getByRole('button', { name: 'Volver a revisar' }))).toBe(
      false,
    );
  });

  it('vinculada en la nube pero sin guardarse aquí (CLOUD_LOCAL_SAVE_FAILED): «Volver a revisar» encendido', async () => {
    replies.cloud_auto_link = rejection(
      503,
      'CLOUD_LOCAL_SAVE_FAILED',
      'ADEL POS Cloud conectó la sucursal, pero esta computadora no pudo guardarlo. Inténtalo de nuevo.',
    );
    await renderCloud();
    fireEvent.click(within(autoSection()).getByRole('button', { name: 'Aceptar y conectar' }));
    await screen.findByText(
      'ADEL POS Cloud conectó la sucursal, pero esta computadora no pudo guardarlo. Inténtalo de nuevo.',
    );
    await waitFor(() =>
      expect(hint()).toBe('Presiona «Volver a revisar» para ver lo que dice ahora ADEL POS Cloud.'),
    );
    expect(disabled(within(autoSection()).getByRole('button', { name: 'Volver a revisar' }))).toBe(
      false,
    );
    answer({ ...alreadyLinked, recheck_wait_seconds: 0 });
    fireEvent.click(within(autoSection()).getByRole('button', { name: 'Volver a revisar' }));
    await waitFor(() => expect(buttons()).toEqual(['Recuperar la conexión']));
  });

  it('CLOUD_AUTO_TARGET_CHANGED: lo dice y vuelve a consultar', async () => {
    replies.cloud_auto_link = rejection(409, 'CLOUD_AUTO_TARGET_CHANGED', messages.targetChanged, {
      reason: 'target',
    });
    await renderCloud();
    answer(
      checkOf('ready', {
        target: { ...target, branch_name: 'Sucursal Norte (renombrada)' },
        intent: 'connect',
      }),
    );
    fireEvent.click(within(autoSection()).getByRole('button', { name: 'Aceptar y conectar' }));
    await screen.findByText(messages.targetChanged);
    await waitFor(() => expect(sent('cloud_auto_check')).toHaveLength(2));
    await waitFor(() =>
      expect(lines()).toEqual([
        'Tu sucursal está lista para conectarse a Reportes en línea: Restaurante de Pruebas — Sucursal Norte (renombrada).',
      ]),
    );
    // El aviso nombra el destino nuevo: es el que se aceptará.
    expect(textOf(within(autoSection()).getByRole('note', { name: 'Aviso' }))).toBe(
      cloudNoticeTargetText('Restaurante de Pruebas — Sucursal Norte (renombrada)'),
    );
  });

  it('el rechazo del aviso (CLOUD_NOTICE_REQUIRED) y los demás errores se dicen con su texto', async () => {
    replies.cloud_auto_link = rejection(
      400,
      'CLOUD_NOTICE_REQUIRED',
      'Lee el aviso y acéptalo para conectar la sucursal.',
    );
    await renderCloud();
    fireEvent.click(within(autoSection()).getByRole('button', { name: 'Aceptar y conectar' }));
    await screen.findByText('Lee el aviso y acéptalo para conectar la sucursal.');
    expect(
      disabled(within(autoSection()).getByRole('button', { name: 'Aceptar y conectar' })),
    ).toBe(false);
  });
});

// Avanza los relojes simulados y deja correr las promesas de las respuestas simuladas.
async function flush(milliseconds = 0) {
  await act(async () => {
    await vi.advanceTimersByTimeAsync(milliseconds);
  });
  await act(async () => {
    await vi.advanceTimersByTimeAsync(0);
  });
}

describe('cuándo se consulta (§2.1, N3-D20)', () => {
  it('una vez al abrir; la relectura de 30 s nunca llama a la consulta ni a lo guardado', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: false });
    answer(branchNotReady);
    render(<CloudPage timezone={timezone} canManageLicense />);
    await flush();
    await flush();
    expect(sent('cloud_status')).toHaveLength(1);
    expect(sent('cloud_auto_status')).toHaveLength(1);
    expect(sent('cloud_auto_check')).toHaveLength(1);
    expect(lines()).toEqual([messages.branchNotReady]);
    await flush(cloudRefreshInterval * 3);
    expect(sent('cloud_status')).toHaveLength(4);
    expect(sent('cloud_auto_status')).toHaveLength(1);
    expect(sent('cloud_auto_check')).toHaveLength(1);
    // «Actualizar» relee el estado, tampoco consulta.
    fireEvent.click(screen.getByRole('button', { name: 'Actualizar' }));
    await flush();
    expect(sent('cloud_status')).toHaveLength(5);
    expect(sent('cloud_auto_check')).toHaveLength(1);
  });

  it('«Volver a revisar» se enciende al terminar la espera y consulta una vez', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: false });
    answer(replacementPending);
    render(<CloudPage timezone={timezone} canManageLicense />);
    await flush();
    await flush();
    const recheck = () => within(autoSection()).getByRole('button', { name: 'Volver a revisar' });
    expect(disabled(recheck())).toBe(true);
    await flush(119_000);
    expect(disabled(recheck())).toBe(true);
    await flush(1_000);
    expect(disabled(recheck())).toBe(false);
    expect(hint()).toBe('');
    answer({ ...replacementPending, fresh: false });
    fireEvent.click(recheck());
    await flush();
    expect(sent('cloud_auto_check')).toHaveLength(2);
    expect(disabled(recheck())).toBe(true);
  });

  it('con CLOUD_BUSY al vincular, los botones se apagan el tiempo que pide la nube', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: false });
    answer({ ...ready, recheck_wait_seconds: 0 });
    replies.cloud_auto_link = rejection(429, 'CLOUD_BUSY', messages.busy, {
      cloud_code: 'rate_limited',
      retry_after_seconds: 90,
    });
    render(<CloudPage timezone={timezone} canManageLicense />);
    await flush();
    await flush();
    const connect = () => within(autoSection()).getByRole('button', { name: 'Aceptar y conectar' });
    fireEvent.click(connect());
    await flush();
    expect(sent('cloud_auto_link')).toHaveLength(1);
    expect(disabled(connect())).toBe(true);
    expect(hint()).toMatch(/^ADEL POS Cloud pidió esperar: podrás intentarlo de nuevo a las /);
    await flush(89_000);
    expect(disabled(connect())).toBe(true);
    await flush(1_000);
    expect(disabled(connect())).toBe(false);
    expect(hint()).toBe('');
  });

  it('al desconectar, la pantalla sin vincular vuelve a consultar una vez (guía 1 bis.6)', async () => {
    show(linked);
    replies.cloud_unlink = {
      status: 200,
      body: { cloud_unlinked: true, already_unlinked: false, status: notLinked },
    };
    render(<CloudPage timezone={timezone} canManageLicense />);
    await screen.findByTestId('cloud-connected');
    fireEvent.click(screen.getByRole('button', { name: 'Desconectar' }));
    const dialog = await screen.findByRole('alertdialog', { name: 'Desconectar esta sucursal' });
    // Con la conexión automática ya no siempre hace falta una clave nueva: el aviso, sí.
    expect(textOf(dialog.querySelector('.dialog-message'))).toBe(
      'Dejarás de enviar datos. Los que ya subieron se quedan en la nube. Para volver a conectar tendrás que aceptar otra vez el aviso.',
    );
    show(notLinked);
    fireEvent.click(within(dialog).getByRole('button', { name: 'Desconectar' }));
    await screen.findByRole('region', { name: 'Conexión automática' });
    await waitFor(() => expect(sent('cloud_auto_check')).toHaveLength(1));
    await waitFor(() =>
      expect(buttons()).toEqual(['Aceptar y conectar', 'Usar una clave de conexión']),
    );
  });

  it('sin respuesta de la nube al desconectar, la explicación también dice que se acepta el aviso otra vez', async () => {
    show(linked);
    replies.cloud_unlink = rejection(503, 'CLOUD_UNREACHABLE', messages.unreachable, {
      reason: 'network',
    });
    render(<CloudPage timezone={timezone} canManageLicense />);
    await screen.findByTestId('cloud-connected');
    fireEvent.click(screen.getByRole('button', { name: 'Desconectar' }));
    let dialog = await screen.findByRole('alertdialog', { name: 'Desconectar esta sucursal' });
    fireEvent.click(within(dialog).getByRole('button', { name: 'Desconectar' }));
    dialog = await screen.findByRole('alertdialog', { name: 'ADEL POS Cloud no respondió' });
    expect(textOf(dialog.querySelector('.dialog-message'))).toBe(
      `${messages.unreachable}Puedes desconectar solo en esta computadora: deja de enviar datos ahora, pero en ADEL POS Cloud la sucursal seguirá apareciendo conectada. Para volver a conectar tendrás que aceptar otra vez el aviso.`,
    );
  });
});

describe('el aviso de la pantalla principal (§3.3, N3-D9)', () => {
  const notice = {
    license_id: '10000000-0000-4000-8000-000000000101',
    license_revision: 3,
    checked_at: '2026-12-13T16:00:00.000000Z',
  };
  const userID = '00000000-0000-0000-0000-000000000001';

  function withNotice(value: CloudAutoStatus['notice']) {
    replies.cloud_auto_status = { status: 200, body: { ...autoStatus, notice: value } };
  }

  function homeNotice() {
    return screen.queryByRole('status', { name: 'Aviso de Reportes en línea' });
  }

  it('con `notice` dice que la sucursal ya puede conectarse y abre la pantalla, sin vincular', async () => {
    withNotice(notice);
    const onOpen = vi.fn();
    render(<CloudAutoNotice userID={userID} onOpen={onOpen} />);
    const element = await screen.findByRole('status', { name: 'Aviso de Reportes en línea' });
    expect(textOf(element.querySelector('strong'))).toBe(
      'Tu sucursal ya puede conectarse a Reportes en línea',
    );
    expect(textOf(element.querySelector('p'))).toBe(
      'Abre Reportes en línea para ver a qué cuenta y sucursal se conectaría. No se conecta hasta que aceptes el aviso.',
    );
    fireEvent.click(within(element).getByRole('button', { name: 'Abrir Reportes en línea' }));
    expect(onOpen).toHaveBeenCalledTimes(1);
    // Lo guardado es local: nunca consulta a la nube ni vincula.
    expect(sent('cloud_auto_check')).toHaveLength(0);
    expect(sent('cloud_auto_link')).toHaveLength(0);
  });

  it('sin `notice` no aparece', async () => {
    withNotice(null);
    render(<CloudAutoNotice userID={userID} onOpen={() => undefined} />);
    await waitFor(() => expect(sent('cloud_auto_status')).toHaveLength(1));
    await act(async () => undefined);
    expect(homeNotice()).toBeNull();
  });

  it('cerrado no vuelve en la misma revisión de la licencia, y sí con la siguiente', async () => {
    withNotice(notice);
    render(<CloudAutoNotice userID={userID} onOpen={() => undefined} />);
    const element = await screen.findByRole('status', { name: 'Aviso de Reportes en línea' });
    fireEvent.click(within(element).getByRole('button', { name: 'Cerrar' }));
    expect(homeNotice()).toBeNull();
    expect(
      window.localStorage.getItem(
        `adel-cloud-auto-notice:${userID}:${notice.license_id}:${notice.license_revision}`,
      ),
    ).toBe('1');
    // Otra vez en la pantalla de inicio, misma revisión: no vuelve.
    cleanup();
    render(<CloudAutoNotice userID={userID} onOpen={() => undefined} />);
    await waitFor(() => expect(sent('cloud_auto_status')).toHaveLength(2));
    await act(async () => undefined);
    expect(homeNotice()).toBeNull();
    // Otro usuario sí lo ve.
    cleanup();
    render(
      <CloudAutoNotice userID="00000000-0000-0000-0000-000000000009" onOpen={() => undefined} />,
    );
    expect(await screen.findByRole('status', { name: 'Aviso de Reportes en línea' })).toBeTruthy();
    // La siguiente revisión de la licencia: vuelve.
    cleanup();
    withNotice({ ...notice, license_revision: 4 });
    render(<CloudAutoNotice userID={userID} onOpen={() => undefined} />);
    expect(await screen.findByRole('status', { name: 'Aviso de Reportes en línea' })).toBeTruthy();
  });

  it('sin almacén vuelve a aparecer, pero se puede cerrar en la sesión', async () => {
    withNotice(notice);
    const getItem = vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
      throw new Error('sin almacén');
    });
    const setItem = vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
      throw new Error('sin almacén');
    });
    try {
      render(<CloudAutoNotice userID={userID} onOpen={() => undefined} />);
      const element = await screen.findByRole('status', { name: 'Aviso de Reportes en línea' });
      fireEvent.click(within(element).getByRole('button', { name: 'Cerrar' }));
      expect(homeNotice()).toBeNull();
      cleanup();
      render(<CloudAutoNotice userID={userID} onOpen={() => undefined} />);
      expect(
        await screen.findByRole('status', { name: 'Aviso de Reportes en línea' }),
      ).toBeTruthy();
    } finally {
      getItem.mockRestore();
      setItem.mockRestore();
    }
  });

  it('se vuelve a leer cada 60 s (local) y desaparece al vincular', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: false });
    withNotice(notice);
    render(<CloudAutoNotice userID={userID} onOpen={() => undefined} />);
    await flush();
    expect(homeNotice()).toBeTruthy();
    replies.cloud_auto_status = {
      status: 200,
      body: { ...autoStatus, linked: true, notice: null },
    };
    await flush(59_000);
    expect(sent('cloud_auto_status')).toHaveLength(1);
    await flush(1_000);
    expect(sent('cloud_auto_status')).toHaveLength(2);
    expect(homeNotice()).toBeNull();
    expect(sent('cloud_auto_check')).toHaveLength(0);
  });

  it('en «Solo servidor» va en la pantalla de estado', async () => {
    withNotice(notice);
    render(
      <ServerOnlyPage
        canManage={false}
        canAdminister={false}
        onAdministration={() => undefined}
        cloudNotice={<CloudAutoNotice userID={userID} onOpen={() => undefined} />}
      />,
    );
    await screen.findByRole('heading', { name: 'Servidor del restaurante' });
    expect(await screen.findByRole('status', { name: 'Aviso de Reportes en línea' })).toBeTruthy();
  });
});

describe('regla de textos (§3.4)', () => {
  // Nada en inglés, ningún código ni identificador interno (salvo el server_id con la solicitud pendiente).
  const forbidden =
    /\b(épocas?|lotes?|flujos?|cuarentenas?|epoch|batch(es)?|stream|quarantine|ready|replacement|pending|rejected|expired|already_linked|branch_not_ready|account_suspended|auto_link_disabled|cloud_inactive|linked_elsewhere|license_invalid|revision_older|not_found|unsupported|not_applicable|failed|intent|connect|recover|replace|server_id|link_code|notice|target|elsewhere|CLOUD_[A-Z_]+|undefined|null|NaN|true|false)\b/i;

  it('ningún estado muestra códigos, identificadores internos ni inglés', async () => {
    for (const check of [
      ready,
      readyReplacing,
      alreadyLinked,
      replacementAvailable,
      replacementRejected,
      replacementExpired,
      replacementPending,
      branchNotReady,
      accountSuspended,
      autoLinkDisabled,
      cloudInactive,
      linkedElsewhere,
      licenseInvalid,
      rejectedOther,
      unsupported,
      notApplicable,
      failedNetwork,
      failedBusy,
      failedProgram,
    ]) {
      answer(check);
      await renderCloud();
      const useKey = screen.queryByRole('button', { name: 'Usar una clave de conexión' });
      if (useKey) fireEvent.click(useKey);
      const text = textOf(document.querySelector('body'));
      expect(text.length, check.state).toBeGreaterThan(50);
      expect(text.replace(serverID, ''), check.state).not.toMatch(forbidden);
      // Ningún punto repetido (defecto D-1: «p.m..»).
      expect(text, check.state).not.toContain('..');
      cleanup();
    }
  });
});

// Etapa N3, revisión independiente (R-9 de $SP/doc-rev.md; falla con 858717a8): una terminal que abre la pantalla
// durante el Retry-After que recibió otra recibe de Go la consulta guardada, con lo que falta de la espera
// (recheck_wait_seconds) y el Retry-After completo de la nube (error.retry_after_seconds). La pantalla usa el mayor de
// los dos: deja «Volver a revisar» apagado más de lo que pide la nube, mientras el texto dice la hora correcta.
describe('revisión N3', () => {
  it('R-9: con la consulta guardada de un CLOUD_BUSY, «Volver a revisar» se enciende a la hora que dice el texto', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: false });
    answer({
      ...failedBusy,
      fresh: false,
      recheck_wait_seconds: 60,
      recheck_after: '2026-12-13T18:05:00.000000Z',
    });
    render(<CloudPage timezone={timezone} canManageLicense />);
    await flush();
    await flush();
    const recheck = () => within(autoSection()).getByRole('button', { name: 'Volver a revisar' });
    expect(disabled(recheck())).toBe(true);
    await flush(61_000);
    expect(disabled(recheck()), 'apagado 240 s más de lo que falta del Retry-After').toBe(false);
  });
});

describe('etapa N3.1: el identificador de la sucursal', () => {
  const southID = '0c9d8e7f-6a5b-4c3d-8e2f-1a0b9c8d7e6f';
  const south = {
    branch_id: southID,
    account_name: 'Restaurante de Pruebas',
    branch_name: 'Sucursal Sur',
    replaces_installation: false,
  };
  const southName = 'Restaurante de Pruebas — Sucursal Sur';

  it('branch_mismatch: vuelve a consultar, muestra el destino nuevo con su aviso y no conecta hasta presionar otra vez', async () => {
    replies.cloud_auto_link = rejection(409, 'CLOUD_AUTO_TARGET_CHANGED', messages.branchMismatch, {
      reason: 'branch_mismatch',
      cloud_code: 'branch_mismatch',
    });
    await renderCloud();
    expectTargetNotice();
    answer(checkOf('ready', { target: south, intent: 'connect' }));
    fireEvent.click(within(autoSection()).getByRole('button', { name: 'Aceptar y conectar' }));
    await waitFor(() => expect(sent('cloud_auto_link')).toHaveLength(1));
    // El botón mandó el branch_id de la consulta que se veía.
    expect(sent('cloud_auto_link')[0]!.args.body).toEqual(linkBody('connect'));
    await screen.findByText(messages.branchMismatch);
    await waitFor(() => expect(sent('cloud_auto_check')).toHaveLength(2));
    await waitFor(() =>
      expect(lines()).toEqual([
        `Tu sucursal está lista para conectarse a Reportes en línea: ${southName}.`,
      ]),
    );
    // El destino nuevo con su aviso y la línea que dice que cambió; el botón espera otra aceptación.
    const note = within(autoSection()).getByRole('note', { name: 'Aviso' });
    expect(textOf(note)).toBe(cloudNoticeTargetText(southName));
    expect(textOf(note.querySelector('strong em'))).toBe(southName);
    expect(textOf(within(autoSection()).getByRole('status'))).toBe(cloudAutoTexts.branchChanged);
    const connect = within(autoSection()).getByRole('button', { name: 'Aceptar y conectar' });
    expect(disabled(connect)).toBe(false);
    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 50));
    });
    expect(sent('cloud_auto_link')).toHaveLength(1);

    // La persona acepta el destino nuevo: el botón manda su branch_id.
    replies.cloud_auto_link = {
      status: 200,
      body: {
        ...linked,
        link: { ...link, branch_name: 'Sucursal Sur' },
        remote: { link: { ...link, branch_name: 'Sucursal Sur' }, cloud: activeCloud },
      },
    };
    fireEvent.click(connect);
    await waitFor(() => expect(sent('cloud_auto_link')).toHaveLength(2));
    expect(sent('cloud_auto_link')[1]!.args.body).toEqual({
      ...linkBody('connect'),
      target: {
        branch_id: southID,
        account_name: 'Restaurante de Pruebas',
        branch_name: 'Sucursal Sur',
      },
    });
    await screen.findByText(`Sucursal conectada a ADEL POS Cloud: ${southName}.`);
  });

  it('«Volver a revisar» quita la línea del destino cambiado', async () => {
    replies.cloud_auto_link = rejection(409, 'CLOUD_AUTO_TARGET_CHANGED', messages.branchMismatch, {
      reason: 'branch_mismatch',
      cloud_code: 'branch_mismatch',
    });
    answer(alreadyLinked);
    await renderCloud();
    answer({ ...alreadyLinked, target: south, recheck_wait_seconds: 0 });
    fireEvent.click(within(autoSection()).getByRole('button', { name: 'Recuperar la conexión' }));
    await screen.findByText(cloudAutoTexts.branchChanged);
    expect(sent('cloud_auto_link')[0]!.args.body).toEqual(linkBody('recover'));
    expect(lines()).toEqual([`Esta computadora ya está conectada a ${southName} en la nube.`]);
    // Otro motivo de CLOUD_AUTO_TARGET_CHANGED (la consulta de otra nube) no la muestra.
    replies.cloud_auto_link = rejection(409, 'CLOUD_AUTO_TARGET_CHANGED', messages.targetChanged, {
      reason: 'target',
    });
    fireEvent.click(within(autoSection()).getByRole('button', { name: 'Recuperar la conexión' }));
    await screen.findByText(messages.targetChanged);
    await waitFor(() => expect(sent('cloud_auto_check')).toHaveLength(3));
    await waitFor(() => expect(screen.queryByText(cloudAutoTexts.branchChanged)).toBeNull());
  });

  it('el mismo branch_id con otro nombre: conecta y muestra el nombre nuevo', async () => {
    const renamed = { ...link, branch_name: 'Sucursal Norte Centro' };
    replies.cloud_auto_link = {
      status: 200,
      body: { ...linked, link: renamed, remote: { link: renamed, cloud: activeCloud } },
    };
    await renderCloud();
    expectTargetNotice();
    fireEvent.click(within(autoSection()).getByRole('button', { name: 'Aceptar y conectar' }));
    await waitFor(() => expect(sent('cloud_auto_link')).toHaveLength(1));
    expect(sent('cloud_auto_link')[0]!.args.body).toEqual(linkBody('connect'));
    await screen.findByText(
      'Sucursal conectada a ADEL POS Cloud: Restaurante de Pruebas — Sucursal Norte Centro.',
    );
    expect(textOf(await screen.findByTestId('cloud-connected'))).toBe(
      'Conectado a Restaurante de Pruebas — Sucursal Norte Centro',
    );
    expect(screen.queryByText(cloudAutoTexts.branchChanged)).toBeNull();
  });

  it('una nube 1.1.0 (la consulta sin branch_id): los botones no lo mandan', async () => {
    const withoutID = {
      account_name: target.account_name,
      branch_name: target.branch_name,
      replaces_installation: false,
    };
    answer(checkOf('ready', { target: withoutID, intent: 'connect' }));
    replies.cloud_auto_link = { status: 200, body: linked };
    await renderCloud();
    fireEvent.click(within(autoSection()).getByRole('button', { name: 'Aceptar y conectar' }));
    await waitFor(() => expect(sent('cloud_auto_link')).toHaveLength(1));
    expect(sent('cloud_auto_link')[0]!.args.body).toEqual({
      ...linkBody('connect'),
      target: { account_name: 'Restaurante de Pruebas', branch_name: 'Sucursal Norte' },
    });
  });
});
