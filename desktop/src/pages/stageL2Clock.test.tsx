// @vitest-environment jsdom

import { cleanup, fireEvent, render, screen, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
  clockCheckMatchesText,
  clockCheckNeedsUnlock,
  clockCheckUnlockText,
  licenseCapability,
} from '../services/license';
import type { LicenseClock, LicenseSummary } from '../services/license';
import { rememberServerCapabilities } from '../services/serverCapabilities';
import { ClockBlockPage } from './license/ClockBlockPage';

// Etapa L2, Fase C (especificación §3; D-9): «Comprobar la hora con internet» solo compara y avisa. Si no coincide, la
// hora de internet a la que corregir el reloj; si coincide y sigue detenido, que hace falta un archivo de desbloqueo; si
// coincide y ya no está detenido, que todo funciona. Solo se sustituye el transporte nativo; los textos salen de
// services/license.ts.

const native = vi.hoisted(() => ({ invoke: vi.fn() }));
vi.mock('@tauri-apps/api/core', () => ({ invoke: native.invoke, isTauri: () => true }));

function textOf(element: Element) {
  return (element.textContent ?? '').replace(/\s+/g, ' ');
}

type Reply = { status: number; body: unknown };

let timeCheck: Reply;

const blockedClock: LicenseClock = {
  blocked: true,
  local_time: '2026-11-23T16:15:00Z',
  last_activity_time: '2026-11-25T16:40:00Z',
  margin_minutes: 10,
  timezone: 'America/Monterrey',
  local_time_text: 'lunes 23 nov 2026, 10:15',
  last_activity_time_text: 'miércoles 25 nov 2026, 10:40',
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

// matches es la respuesta 200 de license/time-check (Go 0.19.0): replaced siempre es false.
function matches(unlockRequired: boolean | undefined, blocked: boolean): Reply {
  const body: Record<string, unknown> = {
    matches: true,
    replaced: false,
    server_time: '2026-11-23T16:16:00Z',
    server_time_text: 'lunes 23 nov 2026, 10:16',
    previous_last_activity_time: blockedClock.last_activity_time,
    clock: { ...blockedClock, blocked },
  };
  if (unlockRequired !== undefined) body.unlock_required = unlockRequired;
  return { status: 200, body };
}

beforeEach(() => {
  rememberServerCapabilities(['restaurant-operations', licenseCapability]);
  native.invoke.mockImplementation(async (command: string, args: Record<string, unknown> = {}) => {
    if (command === 'api_request' && args.operation === 'license_time_check') return timeCheck;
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

function check() {
  const how = screen.getByRole('group', { name: 'Cómo resolverlo' });
  fireEvent.click(within(how).getByRole('button', { name: /Comprobar la hora con internet/ }));
  return how;
}

describe('«Comprobar la hora con internet» solo compara y avisa (etapa L2)', () => {
  it('coincide pero sigue detenido: hace falta un archivo de desbloqueo de soporte', async () => {
    timeCheck = matches(true, true);
    const onChanged = renderClock();
    const how = check();
    expect(textOf(await within(how).findByRole('alert'))).toBe(clockCheckUnlockText);
    expect(clockCheckUnlockText).toContain('coincide con la de internet');
    expect(clockCheckUnlockText).toContain('hace falta un archivo de desbloqueo de soporte');
    expect(onChanged).toHaveBeenCalled();
    // Nunca dice que se desbloqueó: nada cambió.
    expect(screen.queryByText(/se desbloqueó/)).toBeNull();
  });

  it('no coincide: la hora de internet a la que corregir el reloj, sin el aviso del archivo', async () => {
    timeCheck = {
      status: 409,
      body: {
        error: {
          code: 'LICENSE_TIME_MISMATCH',
          message: 'mensaje de Go que no se muestra',
          details: { server_time_text: 'miércoles 25 nov 2026, 10:45' },
        },
      },
    };
    renderClock();
    const how = check();
    const alert = textOf(await within(how).findByRole('alert'));
    expect(alert).toBe(
      'La fecha y hora de esta computadora no coinciden con la de internet. Corrígela a miércoles 25 nov 2026, 10:45 y vuelve a comprobar.',
    );
    expect(alert).not.toContain('archivo de desbloqueo');
  });

  it('coincide y ya no está detenido: lo dice, sin avisos en la pantalla', async () => {
    timeCheck = matches(false, false);
    const onChanged = renderClock();
    const how = check();
    await screen.findByText(clockCheckMatchesText);
    expect(within(how).queryByRole('alert')).toBeNull();
    expect(onChanged).toHaveBeenCalled();
  });

  it('cada comprobación reemplaza el aviso anterior', async () => {
    timeCheck = matches(true, true);
    renderClock();
    const how = check();
    await within(how).findByRole('alert');
    timeCheck = matches(false, false);
    check();
    await screen.findByText(clockCheckMatchesText);
    expect(within(how).queryByRole('alert')).toBeNull();
  });

  it('se decide por unlock_required y, sin él, por clock.blocked', () => {
    expect(clockCheckNeedsUnlock({ unlock_required: true, clock: blockedClock })).toBe(true);
    expect(clockCheckNeedsUnlock({ unlock_required: false, clock: blockedClock })).toBe(false);
    expect(clockCheckNeedsUnlock({ clock: blockedClock })).toBe(true);
    expect(clockCheckNeedsUnlock({ clock: { ...blockedClock, blocked: false } })).toBe(false);
  });
});
