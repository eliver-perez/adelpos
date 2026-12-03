// @vitest-environment jsdom

import { cleanup, fireEvent, render, screen, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { auditActionLabels } from '../services/auditActions';
import {
  licenseCapability,
  licenseErrorText,
  licenseUnlockCapability,
  unlockFileAppliedStillBlockedText,
  unlockFileAppliedText,
  unlockFileButtonLabel,
  unlockFileClockText,
  unlockFileHelpText,
  unlockFileProblem,
} from '../services/license';
import type { LicenseClock, LicenseStatus, LicenseSummary } from '../services/license';
import { rememberServerCapabilities } from '../services/serverCapabilities';
import { ClockBlockPage } from './license/ClockBlockPage';
import { LicensePage } from './license/LicensePage';

// Etapa L2, Fase B (especificación §2.1; contrato de licencias §9.3): «Importar archivo de desbloqueo» en la pantalla de
// la fecha y hora y en Configuración › Licencia (computadora principal), escondido sin license-unlock-v1. Rust elige y
// envía el archivo (license_import_unlock_file): aquí solo se sustituye el transporte nativo. Cada rechazo con su texto,
// armado por el código y el motivo (services/license.ts), nunca con el message de Go.

const native = vi.hoisted(() => ({ invoke: vi.fn() }));
vi.mock('@tauri-apps/api/core', () => ({ invoke: native.invoke, isTauri: () => true }));

function textOf(element: Element) {
  return (element.textContent ?? '').replace(/\s+/g, ' ').trim();
}

type Reply = { status: number; body: unknown };

let unlockReply: Reply;
let licenseStatus: LicenseStatus;

const blockedClock: LicenseClock = {
  blocked: true,
  local_time: '2026-11-30T18:05:00Z',
  last_activity_time: '2026-12-05T12:00:00Z',
  margin_minutes: 10,
  timezone: 'America/Monterrey',
  local_time_text: 'lunes 30 nov 2026, 12:05',
  last_activity_time_text: 'sábado 5 dic 2026, 06:00',
  license_state: 'active',
  license_ok: true,
};

const blockedSummary: LicenseSummary = {
  state: 'active',
  environment: 'test',
  copied: false,
  machine_unverified: false,
  revocation_reason: null,
  license_type: 'perpetual',
  perpetual: true,
  expires_at: null,
  grace_days: 0,
  grace_ends_at: null,
  days_until_expiry: null,
  grace_days_remaining: null,
  clock: blockedClock,
};

const perpetual: LicenseStatus = {
  state: 'active',
  environment: 'test',
  copied: false,
  machine_unverified: false,
  identity_unavailable: false,
  revocation_reason: null,
  license: {
    license_id: '7a0c5a4e-0000-4000-8000-000000000001',
    activation_id: '7a0c5a4e-0000-4000-8000-000000000002',
    licensee_name: 'Restaurante de prueba',
    license_type: 'perpetual',
    billing_period: null,
    license_revision: 1,
    plan: { plan_id: 'elemental', name: 'Plan elemental', custom: false },
    limits: { cash_registers: 3, order_takers: 2, kitchen_displays: 1 },
    features: {},
    issued_at: '2026-11-23T16:00:00Z',
    period_starts_at: '2026-11-23T16:00:00Z',
    updates_until: '2027-11-23T16:00:00Z',
    perpetual: true,
    expires_at: null,
    grace_days: 0,
    grace_ends_at: null,
  },
  server_id: '00000000-0000-4000-8000-0000000000aa',
  effective_now: '2026-11-30T18:05:00Z',
  can_manage: false,
  identity_regeneration_available: false,
};

function unlocked(blocked: boolean): Reply {
  return {
    status: 200,
    body: {
      result: 'unlocked',
      unlock: {
        accepted: true,
        unlock_id: '77777777-7777-4777-8777-000000000001',
        issued_at: '2026-11-30T18:00:00.000000Z',
        previous_last_activity_time: blockedClock.last_activity_time,
        last_activity_time: '2026-11-30T18:00:00Z',
        clock: { ...blockedClock, blocked },
      },
    },
  };
}

function rejected(reason: string): Reply {
  return {
    status: 400,
    body: {
      error: {
        code: 'LICENSE_UNLOCK_INVALID',
        message: 'mensaje de Go que no se muestra',
        details: { reason },
      },
    },
  };
}

beforeEach(() => {
  rememberServerCapabilities(['restaurant-operations', licenseCapability, licenseUnlockCapability]);
  licenseStatus = perpetual;
  native.invoke.mockImplementation(async (command: string, args: Record<string, unknown> = {}) => {
    if (command === 'license_import_unlock_file') return unlockReply;
    if (command === 'api_request' && args.operation === 'license_status') {
      return { status: 200, body: licenseStatus };
    }
    return { status: 200, body: [] };
  });
});

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
  rememberServerCapabilities([]);
});

function renderClock(onChanged = vi.fn(async () => undefined)) {
  render(
    <ClockBlockPage
      license={blockedSummary}
      canOpenReports
      canOpenBackups
      onOpenReports={vi.fn()}
      onOpenBackups={vi.fn()}
      onOpenLicense={vi.fn()}
      onHome={vi.fn()}
      onChanged={onChanged}
    />,
  );
  return onChanged;
}

function importFrom(container: HTMLElement) {
  fireEvent.click(within(container).getByRole('button', { name: unlockFileButtonLabel }));
}

describe('«Importar archivo de desbloqueo» en la pantalla de la fecha y hora', () => {
  it('va en el paso 3, con «comunícate con soporte» y «primero corrige la fecha y hora»', () => {
    renderClock();
    const how = screen.getByRole('group', { name: 'Cómo resolverlo' });
    const steps = within(how)
      .getAllByRole('listitem')
      .filter((item) => item.parentElement?.tagName === 'OL');
    expect(steps).toHaveLength(3);
    const step = steps[2]!;
    const third = textOf(step);
    expect(third).toContain(
      'Si la hora de la computadora es correcta y el problema sigue, comunícate con soporte.',
    );
    expect(third).toContain(unlockFileClockText);
    expect(unlockFileClockText).toContain('Soporte te enviará un archivo de desbloqueo');
    expect(unlockFileClockText).toContain(
      'Primero corrige la fecha y hora de la computadora; después importa el archivo',
    );
    within(step).getByRole('button', { name: unlockFileButtonLabel });
  });

  it('se desbloquea: lo dice y vuelve a leer la sesión; Rust elige el archivo, React no ve la ruta', async () => {
    unlockReply = unlocked(false);
    const onChanged = renderClock();
    importFrom(screen.getByRole('group', { name: 'Archivo de desbloqueo' }));
    expect(await screen.findByText(unlockFileAppliedText)).toBeTruthy();
    expect(onChanged).toHaveBeenCalled();
    const call = native.invoke.mock.calls.find(
      ([command]) => command === 'license_import_unlock_file',
    );
    expect(call).toBeTruthy();
    expect(call?.[1] ?? {}).toEqual({});
  });

  it('aplicado pero el reloj sigue atrás: pide corregir la hora', async () => {
    unlockReply = unlocked(true);
    renderClock();
    importFrom(screen.getByRole('group', { name: 'Archivo de desbloqueo' }));
    expect(await screen.findByText(unlockFileAppliedStillBlockedText)).toBeTruthy();
  });

  it('cancelar el diálogo no dice nada', async () => {
    unlockReply = { status: 200, body: { result: 'cancelled' } };
    const onChanged = renderClock();
    importFrom(screen.getByRole('group', { name: 'Archivo de desbloqueo' }));
    await vi.waitFor(() => {
      expect(native.invoke).toHaveBeenCalledWith('license_import_unlock_file', {});
    });
    expect(screen.queryByRole('alert')).toBeNull();
    expect(onChanged).not.toHaveBeenCalled();
  });

  it.each([
    ['used', 'ya se usó'],
    ['other_installation', 'es de otra computadora'],
    ['other_license', 'de otra licencia o de una activación anterior'],
    ['not_activated', 'no tiene una licencia activada'],
    ['not_yet_valid', 'Primero corrige la fecha y hora de la computadora y después importa'],
    ['expired', 'venció: vale 24 horas'],
    ['untrusted_key', 'firmado con una llave que esta computadora no reconoce'],
    ['altered', 'está alterado o dañado'],
  ])('rechazo %s: su texto queda junto al botón', async (reason, fragment) => {
    unlockReply = rejected(reason);
    const onChanged = renderClock();
    const group = screen.getByRole('group', { name: 'Archivo de desbloqueo' });
    importFrom(group);
    const alert = await within(group).findByRole('alert');
    expect(textOf(alert)).toBe(unlockFileProblem(reason));
    expect(textOf(alert)).toContain(fragment);
    expect(textOf(alert)).not.toContain('mensaje de Go');
    expect(onChanged).not.toHaveBeenCalled();
  });

  it('un archivo con la extensión equivocada lo rechaza Rust con su texto', async () => {
    native.invoke.mockImplementation(async (command: string) => {
      if (command === 'license_import_unlock_file') {
        throw 'Elige el archivo de desbloqueo (un archivo terminado en .unlock) que te envió soporte.';
      }
      return { status: 200, body: [] };
    });
    renderClock();
    const group = screen.getByRole('group', { name: 'Archivo de desbloqueo' });
    importFrom(group);
    expect(textOf(await within(group).findByRole('alert'))).toContain('terminado en .unlock');
  });

  it('sin license-unlock-v1 (un servidor anterior) no se muestra', () => {
    rememberServerCapabilities(['restaurant-operations', licenseCapability]);
    renderClock();
    expect(screen.queryByRole('button', { name: unlockFileButtonLabel })).toBeNull();
    expect(screen.getByText(/comunícate con soporte\./)).toBeTruthy();
  });
});

describe('«Importar archivo de desbloqueo» en Configuración › Licencia', () => {
  function renderLicense(mainComputer: boolean) {
    render(
      <LicensePage
        timezone="America/Monterrey"
        mainComputer={mainComputer}
        canReadDevices={false}
        onChanged={vi.fn(async () => undefined)}
      />,
    );
  }

  it('en la computadora principal, con cualquier sesión (sin «Administrar la licencia»)', async () => {
    unlockReply = unlocked(false);
    renderLicense(true);
    const section = await screen.findByRole('region', { name: 'Desbloqueo de la fecha y hora' });
    expect(textOf(section)).toContain(unlockFileHelpText);
    importFrom(section);
    expect(await screen.findByText(unlockFileAppliedText)).toBeTruthy();
  });

  it('no en otra terminal, ni sin licencia, ni sin la capacidad', async () => {
    renderLicense(false);
    await screen.findByRole('region', { name: 'Estado de la licencia' });
    expect(screen.queryByRole('region', { name: 'Desbloqueo de la fecha y hora' })).toBeNull();
    cleanup();

    licenseStatus = { ...perpetual, state: 'not_activated_with_data', license: null };
    renderLicense(true);
    await screen.findByRole('region', { name: 'Estado de la licencia' });
    expect(screen.queryByRole('region', { name: 'Desbloqueo de la fecha y hora' })).toBeNull();
    cleanup();

    licenseStatus = perpetual;
    rememberServerCapabilities(['restaurant-operations', licenseCapability]);
    renderLicense(true);
    await screen.findByRole('region', { name: 'Estado de la licencia' });
    expect(screen.queryByRole('region', { name: 'Desbloqueo de la fecha y hora' })).toBeNull();
  });
});

describe('textos del archivo de desbloqueo', () => {
  it('LICENSE_UNLOCK_INVALID sale del motivo; uno desconocido es «alterado»', () => {
    expect(licenseErrorText('LICENSE_UNLOCK_INVALID', { reason: 'used' })).toBe(
      unlockFileProblem('used'),
    );
    expect(licenseErrorText('LICENSE_UNLOCK_INVALID', { reason: 'otro' })).toBe(
      unlockFileProblem('altered'),
    );
    expect(licenseErrorText('LICENSE_UNLOCK_INVALID', null)).toBe(unlockFileProblem('altered'));
  });

  it('la auditoría tiene nombre para el desbloqueo aplicado y el rechazado', () => {
    expect(auditActionLabels['license.time_unlocked']).toBe('Archivo de desbloqueo aplicado');
    expect(auditActionLabels['license.time_unlock_rejected']).toBe(
      'Archivo de desbloqueo rechazado',
    );
  });
});
