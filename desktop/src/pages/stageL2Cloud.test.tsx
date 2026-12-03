// @vitest-environment jsdom

import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
  cloudText,
  licenseCapability,
  licenseCloudCapability,
  licenseDate,
} from '../services/license';
import type { LicenseCloud, LicenseStatus } from '../services/license';
import { rememberServerCapabilities } from '../services/serverCapabilities';
import { LicensePage } from './license/LicensePage';

// Etapa L2 (Fase E, §5 de la especificación y L2-D3): «Reportes en línea» en Configuración › Licencia. Go evalúa la
// función (license.cloud); el escritorio solo elige el texto y formatea la fecha como el resto de la pantalla.

const native = vi.hoisted(() => ({ invoke: vi.fn() }));
vi.mock('@tauri-apps/api/core', () => ({ invoke: native.invoke, isTauri: () => true }));

const timezone = 'America/Monterrey';

function cloud(partial: Partial<LicenseCloud>): LicenseCloud {
  return {
    active: true,
    reason: 'active',
    source: 'addon',
    until: '2026-12-16T06:30:00Z',
    grace_days: 5,
    grace_ends_at: '2026-12-21T06:30:00Z',
    ...partial,
  };
}

const inactive = {
  active: false,
  source: null,
  until: null,
  grace_days: null,
  grace_ends_at: null,
};

describe('textos de «Reportes en línea» (L2-D3)', () => {
  it('por plan: «Incluido en el plan», también en su tolerancia', () => {
    expect(cloudText(cloud({ source: 'plan' }), timezone)).toBe('Incluido en el plan');
    expect(cloudText(cloud({ source: 'plan', reason: 'grace' }), timezone)).toBe(
      'Incluido en el plan',
    );
  });

  it('agregado vigente: «Agregado activo hasta el <until>», con la fecha de la pantalla', () => {
    expect(cloudText(cloud({}), timezone)).toBe(
      `Agregado activo hasta el ${licenseDate('2026-12-16T06:30:00Z', timezone)}`,
    );
    expect(cloudText(cloud({}), timezone)).toMatch(
      /^Agregado activo hasta el 16 de diciembre de 2026/,
    );
  });

  it('agregado en su tolerancia: la fecha es el fin de la tolerancia', () => {
    expect(cloudText(cloud({ reason: 'grace' }), timezone)).toBe(
      `Agregado activo hasta el ${licenseDate('2026-12-21T06:30:00Z', timezone)}`,
    );
  });

  it('agregado activo sin fecha: «Agregado activo»', () => {
    expect(cloudText(cloud({ until: null, grace_ends_at: null }), timezone)).toBe(
      'Agregado activo',
    );
  });

  it('un origen desconocido y activo se trata como agregado', () => {
    expect(cloudText(cloud({ source: 'promocion' }), timezone)).toMatch(
      /^Agregado activo hasta el 16 de diciembre de 2026/,
    );
  });

  it('inactiva por cualquier motivo: «No incluido»', () => {
    for (const reason of [
      'not_in_features',
      'without_terms',
      'malformed_terms',
      'license_revoked',
      'license_expired',
    ]) {
      expect(cloudText(cloud({ ...inactive, reason }), timezone)).toBe('No incluido');
    }
    // Con la condición firmada (función vencida o licencia revocada), igual.
    expect(cloudText(cloud({ active: false, reason: 'expired' }), timezone)).toBe('No incluido');
    expect(
      cloudText(cloud({ active: false, reason: 'license_revoked', source: 'plan' }), timezone),
    ).toBe('No incluido');
    expect(cloudText(undefined, timezone)).toBe('No incluido');
  });
});

// --- La línea en la pantalla -------------------------------------------------------------------------------------

const status = (licenseCloud: LicenseCloud | undefined): LicenseStatus => ({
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
    license_type: 'subscription',
    billing_period: 'monthly',
    license_revision: 3,
    plan: { plan_id: 'premium', name: 'Plan premium', custom: false },
    limits: { cash_registers: 3, order_takers: 3, kitchen_displays: 3 },
    features: licenseCloud ? { cloud: true } : {},
    issued_at: '2026-11-23T16:00:00Z',
    period_starts_at: '2026-11-23T16:00:00Z',
    updates_until: '2026-12-23T16:00:00Z',
    perpetual: false,
    expires_at: '2026-12-23T16:00:00Z',
    grace_days: 5,
    grace_ends_at: '2026-12-28T16:00:00Z',
    ...(licenseCloud ? { cloud: licenseCloud } : {}),
  },
  server_id: '00000000-0000-4000-8000-0000000000aa',
  effective_now: '2026-11-23T16:15:00Z',
  can_manage: true,
  identity_regeneration_available: false,
});

let current: LicenseStatus;

beforeEach(() => {
  current = status(cloud({ source: 'plan', until: '2026-12-23T16:00:00Z' }));
  native.invoke.mockImplementation(async (command: string, args: Record<string, unknown> = {}) => {
    if (command === 'api_request' && args.operation === 'license_status') {
      return { status: 200, body: current };
    }
    return { status: 200, body: [] };
  });
});

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
  rememberServerCapabilities([]);
});

async function cloudLine() {
  render(
    <LicensePage timezone={timezone} mainComputer canReadDevices={false} onChanged={vi.fn()} />,
  );
  const details = await screen.findByRole('region', { name: 'Estado de la licencia' });
  await screen.findByText('Plan premium');
  const term = Array.from(details.querySelectorAll('dt')).find(
    (element) => element.textContent === 'Reportes en línea',
  );
  return term?.nextElementSibling?.textContent ?? null;
}

describe('Configuración › Licencia: la línea «Reportes en línea»', () => {
  it('con la capacidad muestra el texto que corresponde', async () => {
    rememberServerCapabilities([licenseCapability, licenseCloudCapability]);
    expect(await cloudLine()).toBe('Incluido en el plan');
    cleanup();
    current = status(cloud({ ...inactive, reason: 'not_in_features' }));
    expect(await cloudLine()).toBe('No incluido');
    cleanup();
    current = status(cloud({}));
    expect(await cloudLine()).toMatch(/^Agregado activo hasta el 16 de diciembre de 2026/);
  });

  it('sin la capacidad (un servidor anterior) no se muestra', async () => {
    rememberServerCapabilities([licenseCapability]);
    expect(await cloudLine()).toBeNull();
    cleanup();
    current = status(undefined);
    rememberServerCapabilities([licenseCapability, licenseCloudCapability]);
    expect(await cloudLine()).toBeNull();
  });
});
