import { invoke, isTauri } from '@tauri-apps/api/core';
import { api, APIError, rejectionOf } from './api';
import type { LicenseClock, LicenseStatus, SeatUsage } from './license';

// Operaciones de la licencia del escritorio (etapa L1, Fase E). Las rutas están en la lista cerrada de api.rs; la
// solicitud sin internet y los archivos (.lic y, desde la etapa L2, el .unlock) los manejan las operaciones propias de
// Rust de license_files.rs: React nunca recibe una ruta ni el contenido de un archivo. Los textos de cada rechazo los pone
// services/api.ts con services/license.ts.

export function readLicenseStatus() {
  return api<LicenseStatus>('license_status');
}

// activateLicense es «Activar» en línea (§8.3 del contrato). Con ACTIVATION_LIMIT y transfer_available, la pantalla
// ofrece «Transferir a esta computadora».
export function activateLicense(licenseKey: string) {
  return api<LicenseStatus>('license_activate', { body: { license_key: licenseKey } });
}

// transferLicense se pide solo después de que el usuario lo confirmó (confirmed: true, también en Go).
export function transferLicense(licenseKey: string) {
  return api<LicenseStatus>('license_transfer', {
    body: { license_key: licenseKey, confirmed: true },
  });
}

export function refreshLicense() {
  return api<LicenseStatus>('license_refresh', { body: {} });
}

// deactivateLicense es «Liberar esta licencia», después de su confirmación.
export function deactivateLicense() {
  return api<LicenseStatus>('license_deactivate', { body: { confirmed: true } });
}

export interface IdentityRegeneration {
  server_id: string;
  revoked_terminals: number;
  restart_required: boolean;
  status: LicenseStatus;
}

// regenerateIdentity es «Crear una identidad nueva para esta computadora» en una instalación copiada (L1-D11).
export function regenerateIdentity() {
  return api<IdentityRegeneration>('license_identity_regenerate', { body: { confirmed: true } });
}

// --- La fecha y hora (Fase C) ----------------------------------------------------------------------------------------

// «Comprobar la hora con internet» (etapa L2, Fase C: solo compara y avisa). replaced siempre es false desde la L2;
// unlock_required dice que la hora coincide pero sigue detenido y hace falta un archivo de desbloqueo.
export interface TimeCheck {
  matches: boolean;
  replaced: boolean;
  unlock_required?: boolean;
  server_time_text: string;
  clock: LicenseClock;
}

export function checkTimeWithInternet() {
  return api<TimeCheck>('license_time_check', { body: {} });
}

// --- Cupos (Fase D) --------------------------------------------------------------------------------------------------

export function releaseDeviceSeat(deviceID: string) {
  return api<{ released: string[]; sessions_closed: number }>('devices_seat_release', {
    id: deviceID,
    body: {},
  });
}

export function setKitchenDisplayMode(active: boolean) {
  return api<{ active: boolean }>('kitchen_display_mode', { body: { active } });
}

export interface SessionsSeats {
  seats?: SeatUsage;
  limited?: boolean;
}

// --- Operaciones propias de Rust (license_files.rs) ------------------------------------------------------------------

function requireDesktop() {
  if (!isTauri()) {
    throw new APIError(
      'DESKTOP_REQUIRED',
      'Los archivos de la licencia requieren la aplicación de escritorio.',
    );
  }
}

// Un rechazo del puente llega como texto (Rust) y uno de Go como {status, body}, igual que api_request.
async function bridge(command: string, args: Record<string, unknown> = {}) {
  requireDesktop();
  let response: { status: number; body: unknown };
  try {
    response = await invoke<{ status: number; body: unknown }>(command, args);
  } catch (error) {
    const message =
      typeof error === 'string' && error.length > 0
        ? error
        : 'No se pudo completar la operación en esta computadora.';
    throw new APIError('BRIDGE_ERROR', message);
  }
  if (response.status >= 400) {
    throw rejectionOf(response);
  }
  return response.body;
}

export type OfflineAction = 'activate' | 'renew' | 'deactivate';

export type RequestSave = { result: 'cancelled' } | { result: 'saved'; file_name: string };

// saveOfflineRequest es «Solicitud sin internet»: Go arma la solicitud y Rust la guarda con el diálogo «Guardar como».
export async function saveOfflineRequest(action: OfflineAction, licenseKey?: string) {
  const args: Record<string, unknown> = { action };
  if (action === 'activate' && licenseKey && licenseKey.trim() !== '') {
    args.licenseKey = licenseKey.trim();
  }
  return (await bridge('license_save_request', args)) as RequestSave;
}

export type LicenseImport =
  { result: 'cancelled' } | { result: 'imported'; license: LicenseStatus };

// importLicenseFile es «Importar archivo de licencia»: Rust abre el diálogo, lee el .lic y lo envía a Go.
export async function importLicenseFile() {
  return (await bridge('license_import_file')) as LicenseImport;
}

// Etapa L2, Fase B: «Importar archivo de desbloqueo» (POST license/time-unlock, capacidad license-unlock-v1). Rust abre el
// diálogo, lee el .unlock y lo envía a Go, que lo verifica y lo aplica (contrato de licencias §9.3).
export interface TimeUnlock {
  accepted: boolean;
  unlock_id: string;
  issued_at: string;
  previous_last_activity_time: string | null;
  last_activity_time: string;
  clock: LicenseClock;
}

export type TimeUnlockImport = { result: 'cancelled' } | { result: 'unlocked'; unlock: TimeUnlock };

export async function importUnlockFile() {
  return (await bridge('license_import_unlock_file')) as TimeUnlockImport;
}
