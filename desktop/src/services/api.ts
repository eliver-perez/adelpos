import { invoke, isTauri } from '@tauri-apps/api/core';
import { changesLicenseState, licenseChangeEvent, licenseErrorText } from './license';
import { serverLink } from '../navigation/serverLink';

export type Operation =
  | 'kitchen_outputs'
  | 'kitchen_stations'
  | 'kitchen_create_station'
  | 'kitchen_printers'
  | 'kitchen_create_printer'
  // Etapa 9G (fase E): las terminales con las impresoras que informó cada una.
  | 'kitchen_terminal_printers'
  | 'kitchen_discovery'
  | 'kitchen_routes'
  | 'kitchen_targets'
  | 'kitchen_create_route'
  | 'kitchen_settings'
  | 'kitchen_save_settings'
  | 'kitchen_save_timing'
  | 'kitchen_access'
  | 'kitchen_save_access'
  | 'kitchen_board'
  | 'kitchen_releases'
  | 'kitchen_tickets'
  | 'kitchen_jobs'
  | 'kitchen_history'
  | 'kitchen_save_states'
  | 'kitchen_test_print'
  | 'kitchen_reprint'
  | 'kitchen_save_station'
  | 'kitchen_save_printer'
  | 'kitchen_printer_width_test'
  | 'kitchen_save_route'
  | 'kitchen_release'
  | 'kitchen_schedule'
  | 'kitchen_retry_change'
  | 'kitchen_ticket'
  | 'kitchen_ack_ticket'
  | 'kitchen_job'
  | 'kitchen_retry_job'
  | 'kitchen_resolve_job'
  // Etapa L1 (Fase E): Preparación avisa al entrar y al salir (cupo de pantalla de cocina).
  | 'kitchen_display_mode'
  // Etapa K1.1 (kitchen-coverage-v1): qué recibe cada estación según Go y el ajuste «Productos sin ruta».
  | 'kitchen_coverage'
  | 'kitchen_save_unrouted'
  // Etapa L1 (Fase E): licencia del servidor principal (services/licenseOperations.ts). La solicitud sin internet y
  // los archivos de la licencia (.lic) son operaciones propias de Rust (license_files.rs), no rutas. (Etapa L2, Fase R:
  // el desbloqueo de soporte de la L1 se retiró.)
  | 'license_status'
  | 'license_activate'
  | 'license_transfer'
  | 'license_refresh'
  | 'license_deactivate'
  | 'license_identity_regenerate'
  | 'license_time_check'
  // Etapa N2 (N2-D5): «Reportes en línea» (services/cloud.ts), las rutas cloud/* de la N1 con su plazo propio en Rust.
  | 'cloud_status'
  | 'cloud_link'
  | 'cloud_unlink'
  | 'cloud_new_epoch'
  // Etapa N3 (N3-D4, N3-D10; capacidad cloud-auto-link-v1): la conexión automática. cloud_auto_status es lo guardado
  // (GET cloud/auto-check, nunca llama a la nube); cloud_auto_check, la consulta (POST cloud/auto-check), y
  // cloud_auto_link, vincular sin clave (POST cloud/auto-link), las dos con el plazo de 155 s de Rust.
  | 'cloud_auto_status'
  | 'cloud_auto_check'
  | 'cloud_auto_link'
  | 'restaurant_draft_preview'
  | 'setup_status'
  // Etapa 9G (§5.1): versión del servidor, para avisar si es más viejo de lo que necesita la aplicación.
  | 'version'
  | 'setup'
  | 'enroll'
  | 'enroll_local'
  | 'login'
  | 'logout'
  | 'me'
  | 'change_password'
  | 'users'
  | 'create_user'
  | 'update_user'
  // Etapa 9H: «Asignar contraseña» a un usuario sin contraseña (los importados del sistema anterior).
  | 'assign_user_password'
  // Etapa A1 (fase B): PIN de los meseros para los teléfonos y tabletas, su distintivo y «Mi PIN».
  | 'user_badge_colors'
  | 'set_user_pin'
  | 'remove_user_pin'
  | 'unlock_user_pin'
  | 'set_own_pin'
  | 'user_permissions'
  | 'save_user_permissions'
  | 'user_preferences'
  | 'save_user_preferences'
  // Etapa 9F: «Estaciones que puede atender» del usuario.
  | 'user_kitchen_stations'
  | 'save_user_kitchen_stations'
  | 'roles'
  | 'create_role'
  | 'update_role'
  | 'permissions'
  // Etapa A3 (§3): catálogo agrupado de permisos y «Restablecer permisos predeterminados» (vista previa y confirmación).
  | 'permission_catalog'
  | 'role_defaults'
  | 'restore_role_defaults'
  | 'settings'
  | 'save_settings'
  | 'settings_features'
  | 'save_settings_feature'
  // Etapa 9A: «Hora de inicio del día» y reportes (services/reports.ts).
  | 'settings_business_day'
  | 'save_settings_business_day'
  // Etapa 9D: umbral de cuenta abierta por mucho tiempo («Funciones del establecimiento»).
  | 'settings_long_open_hours'
  | 'save_settings_long_open_hours'
  // Etapa 9F: «Quitar datos de prueba» en el Mantenimiento del administrador (services/maintenance.ts).
  | 'maintenance_test_data'
  | 'maintenance_remove_test_data'
  // Etapa 9G (fase A): estado y reinicio del servicio del servidor (services/serverService.ts).
  | 'maintenance_service'
  | 'maintenance_service_restart'
  // Etapa 9G (fase F): respaldos programados y «Respaldar ahora» (services/backups.ts). La carpeta se elige con
  // el diálogo nativo (choose_backup_directory), nunca con una ruta enviada desde aquí.
  | 'maintenance_backups'
  | 'maintenance_backups_status'
  | 'maintenance_save_backup_settings'
  | 'maintenance_backup_default_directory'
  | 'maintenance_backup_now'
  // Etapa 9H (fase D): migración del sistema anterior (services/legacyMigration.ts). La subida del paquete,
  // la preparación y el informe en PDF son operaciones propias de Rust (legacy_migration.rs), no rutas.
  | 'maintenance_legacy'
  | 'maintenance_legacy_analyze'
  | 'maintenance_legacy_import'
  | 'maintenance_legacy_run'
  | 'maintenance_legacy_batch'
  | 'maintenance_legacy_cancel_upload'
  | 'reports_catalog'
  | 'reports_run'
  | 'reports_dashboard'
  | 'reports_filters'
  // Etapa 9B (fase B2): identidad del establecimiento y logotipo (services/documentIdentity.ts).
  | 'documents_identity'
  | 'documents_save_identity'
  | 'documents_upload_identity_logo'
  | 'documents_remove_identity_logo'
  | 'documents_preview_identity_logo'
  | 'registers'
  | 'create_register'
  | 'update_register'
  | 'devices'
  | 'invite_device'
  | 'update_device'
  | 'revoke_device'
  // Etapa 9G (fase B): emparejamiento, configuración de una terminal y sesiones por tipo.
  | 'devices_pairing_requests'
  | 'approve_device_pairing'
  | 'reject_device_pairing'
  | 'device_configuration'
  | 'devices_sessions_summary'
  // Etapa L1 (Fase E): «Liberar cupo» de comandero o de pantalla de cocina en Terminales.
  | 'devices_seat_release'
  | 'sessions'
  | 'revoke_session'
  | 'audit'
  | 'preferences'
  | 'save_preferences'
  | 'save_terminal_preferences'
  | 'catalog_categories'
  | 'catalog_create_categories'
  | 'catalog_get_categories'
  | 'catalog_save_categories'
  | 'catalog_products'
  | 'catalog_create_products'
  | 'catalog_get_products'
  | 'catalog_save_products'
  | 'catalog_ingredients'
  | 'catalog_create_ingredients'
  | 'catalog_get_ingredients'
  | 'catalog_save_ingredients'
  | 'catalog_complements'
  | 'catalog_create_complements'
  | 'catalog_get_complements'
  | 'catalog_save_complements'
  | 'catalog_portions'
  | 'catalog_create_portions'
  | 'catalog_get_portions'
  | 'catalog_save_portions'
  | 'catalog_groups'
  | 'catalog_create_groups'
  | 'catalog_get_groups'
  | 'catalog_save_groups'
  | 'catalog_price_lists'
  | 'catalog_create_price_lists'
  | 'catalog_get_price_lists'
  | 'catalog_save_price_lists'
  | 'catalog_promotions'
  | 'catalog_create_promotions'
  | 'catalog_get_promotions'
  | 'catalog_save_promotions'
  | 'catalog_lookups'
  | 'catalog_preview'
  | 'catalog_upload_image'
  | 'catalog_reorder_categories'
  | 'catalog_create_quick_note'
  | 'catalog_save_quick_note'
  | 'catalog_image'
  | 'catalog_configuration'
  | 'catalog_product_state'
  | 'catalog_product_availability'
  // Etapa 9G (§5.4): «Agotado» y «Disponible otra vez» desde la captura.
  | 'catalog_product_sold_out'
  | 'catalog_duplicate_product'
  | 'payments_settings'
  | 'payments_save_settings'
  | 'payments_save_tax'
  | 'payments_methods'
  | 'payments_create_method'
  | 'payments_current_shift'
  | 'payments_open_shift'
  | 'payments_shift_usd_rate'
  | 'payments_save_usd_settings'
  | 'payments_save_method'
  | 'payments_discount_reasons'
  | 'payments_create_discount_reason'
  | 'payments_save_discount_reason'
  | 'payments_shift_movements'
  | 'payments_account'
  | 'payments_preview'
  | 'payments_pay'
  | 'payments_deliver'
  // Operaciones de fases posteriores (6C y 6D): declaradas para el puente, aún sin uso en la interfaz.
  | 'payments_discount_preview'
  | 'payments_discount'
  | 'payments_charge'
  | 'payments_void_adjustment'
  | 'payments_refund_preview'
  | 'payments_refund'
  | 'payments_correct'
  | 'payments_precheck'
  | 'payments_print_precheck'
  | 'payments_reprint'
  | 'payments_retry_document'
  | 'payments_print_receipt'
  // Administración de caja (etapa 7, fase A): contratos para las pantallas de la fase B.
  | 'payments_shifts'
  | 'payments_cash_catalog'
  | 'payments_cash_registers'
  | 'payments_create_denomination'
  | 'payments_create_category'
  | 'payments_shift'
  | 'payments_shift_operations'
  | 'payments_shift_income'
  | 'payments_shift_withdrawal'
  | 'payments_shift_expense'
  | 'payments_shift_correction'
  | 'payments_shift_partial_cut'
  | 'payments_shift_start_closing'
  | 'payments_shift_closing'
  | 'payments_shift_save_count'
  | 'payments_shift_cancel_closing'
  | 'payments_shift_confirm_closing'
  | 'payments_shift_closure'
  | 'payments_shift_comment_closure'
  | 'payments_cash_report'
  | 'payments_save_denomination'
  | 'payments_save_category'
  // Consultas de solo lectura de la interfaz de caja (etapa 7, fase B).
  | 'payments_cash_count_preview'
  | 'payments_shift_summary'
  // Impresión de documentos de caja, cajón de dinero y tope de caja (etapa 7, fase C).
  | 'payments_cash_limit'
  | 'payments_save_cash_limit'
  | 'payments_cash_drawers'
  | 'payments_save_cash_drawer'
  | 'payments_open_drawer'
  | 'payments_cash_report_preview'
  | 'payments_print_cash_report'
  | 'payments_cash_operation_preview'
  | 'payments_print_cash_operation'
  | 'payments_reprint_cash_document'
  | 'payments_retry_cash_document'
  | 'payments_shift_documents'
  // Etapa 7.1 (fase C): «Probar apertura» del cajón e intentos rechazados por efectivo insuficiente.
  | 'payments_test_cash_drawer'
  | 'payments_shift_rejected_outflows'
  | 'restaurant_overview'
  | 'restaurant_areas'
  | 'restaurant_create_area'
  | 'restaurant_tables'
  | 'restaurant_create_table'
  | 'restaurant_save_layout'
  | 'restaurant_settings'
  | 'restaurant_save_settings'
  | 'restaurant_staff'
  | 'restaurant_accounts'
  | 'restaurant_open_account'
  | 'restaurant_save_area'
  | 'restaurant_save_table'
  | 'restaurant_table_service'
  | 'restaurant_account'
  | 'restaurant_save_account'
  | 'restaurant_save_draft'
  | 'restaurant_preview'
  | 'restaurant_history'
  | 'restaurant_confirm'
  | 'restaurant_edit_preview'
  | 'restaurant_edit'
  | 'restaurant_cancel'
  | 'restaurant_split'
  | 'restaurant_transfer'
  | 'restaurant_merge'
  | 'restaurant_move'
  | 'restaurant_assign'
  | 'restaurant_release_account'
  // Etapa 9D: descartar cuentas vacías, cancelar cuentas y catálogo de motivos de cancelación.
  | 'restaurant_discard_account'
  | 'restaurant_cancel_account'
  | 'restaurant_cancel_reasons'
  | 'restaurant_create_cancel_reason'
  | 'restaurant_save_cancel_reason'
  // Etapa M1 (capacidad table-unions-v1): uniones de mesas y mesas divisibles (services/restaurant.ts).
  // restaurant_remove_union_table lleva la unión y la mesa como «unión/mesa» (resource_pair de api.rs).
  | 'restaurant_preview_union'
  | 'restaurant_create_union'
  | 'restaurant_union'
  | 'restaurant_add_union_table'
  | 'restaurant_remove_union_table'
  | 'restaurant_create_table_group'
  | 'restaurant_save_table_group'
  // Etapa 8 (fase A): inventario.
  | 'inventory_summary'
  | 'inventory_settings'
  | 'inventory_save_settings'
  | 'inventory_units'
  | 'inventory_create_unit'
  | 'inventory_save_unit'
  | 'inventory_categories'
  | 'inventory_create_category'
  | 'inventory_save_category'
  | 'inventory_items'
  | 'inventory_create_item'
  | 'inventory_item'
  | 'inventory_item_code'
  | 'inventory_save_item'
  | 'inventory_create_presentation'
  | 'inventory_save_presentation'
  | 'inventory_warehouses'
  | 'inventory_create_warehouse'
  | 'inventory_save_warehouse'
  | 'inventory_station_warehouses'
  | 'inventory_assign_station_warehouse'
  | 'inventory_stock'
  | 'inventory_movements'
  | 'inventory_record_initial_balances'
  // Etapa 8 (fase B): recetas, porciones, cancelaciones, elaboraciones y diagnóstico del consumo.
  | 'inventory_recipes'
  | 'inventory_create_recipe'
  | 'inventory_recipe'
  | 'inventory_save_recipe'
  | 'inventory_recipe_version'
  | 'inventory_recipe_targets'
  | 'inventory_ingredient_portions'
  | 'inventory_save_ingredient_portion'
  | 'inventory_cancellations'
  | 'inventory_classify_cancellation'
  | 'inventory_productions'
  | 'inventory_record_production'
  | 'inventory_consumption_requests'
  | 'inventory_unit_consumption'
  // Etapa 8 (fase C): proveedores, órdenes de compra, recepciones, devoluciones y gastos de caja.
  | 'inventory_suppliers'
  | 'inventory_create_supplier'
  | 'inventory_supplier'
  | 'inventory_save_supplier'
  | 'inventory_save_supplier_item'
  | 'inventory_remove_supplier_item'
  | 'inventory_purchase_orders'
  | 'inventory_create_purchase_order'
  | 'inventory_purchase_order'
  | 'inventory_save_purchase_order'
  | 'inventory_issue_purchase_order'
  | 'inventory_cancel_purchase_order'
  | 'inventory_close_purchase_order'
  | 'inventory_receipts'
  | 'inventory_record_receipt'
  | 'inventory_receipt'
  | 'inventory_supplier_returns'
  | 'inventory_record_supplier_return'
  | 'inventory_supplier_return'
  | 'inventory_cash_expenses'
  | 'inventory_link_cash_expense'
  | 'inventory_unlink_cash_expense'
  // Etapa 8 (fase D): ajustes, mermas, transferencias, conteos, niveles, alertas y sugerencias.
  | 'inventory_adjustments'
  | 'inventory_record_adjustment'
  | 'inventory_adjustment'
  | 'inventory_authorize_adjustment'
  | 'inventory_reject_adjustment'
  | 'inventory_transfers'
  | 'inventory_record_transfer'
  | 'inventory_transfer'
  | 'inventory_counts'
  | 'inventory_create_count'
  | 'inventory_count'
  | 'inventory_save_count'
  | 'inventory_capture_count_lines'
  | 'inventory_submit_count'
  | 'inventory_approve_count'
  | 'inventory_apply_count'
  | 'inventory_cancel_count'
  | 'inventory_stock_levels'
  | 'inventory_save_stock_level'
  | 'inventory_alerts'
  | 'inventory_purchase_suggestions'
  | 'inventory_draft_order_from_suggestions'
  // Etapa 9B (fase A): diseñador de documentos e impresión con la plantilla vigente
  // (services/documents.ts).
  | 'documents_catalog'
  | 'documents_templates'
  | 'documents_create_template'
  | 'documents_template'
  | 'documents_save_template'
  | 'documents_rename_template'
  | 'documents_activate_template'
  | 'documents_template_versions'
  | 'documents_version'
  | 'documents_restore_default'
  | 'documents_preview'
  | 'documents_recent'
  | 'documents_print_sample'
  | 'documents_printers'
  | 'kitchen_rerender'
  | 'payments_rerender'
  | 'payments_rerender_cash_document';

// Evento de ventana con el que una operación rechazada por «Actualiza esta terminal» (426 CLIENT_UPDATE_REQUIRED)
// avisa a la sesión (etapa 9G).
export const clientUpdateEvent = 'adel-client-update-required';

export class APIError extends Error {
  constructor(
    public code: string,
    message: string,
    public status = 0,
    // Datos públicos opcionales del rechazo (error.details de Go), por ejemplo las cuentas que otra
    // terminal abrió en la mesa (TABLE_HAS_ACCOUNT, etapa 7.1).
    public details: unknown = undefined,
  ) {
    super(message);
    this.name = 'APIError';
  }
}

export interface LocalAuthentication {
  enrolled: boolean;
  has_session: boolean;
  local_setup_available: boolean;
  local_enrollment_available: boolean;
  // Etapa 9G (fase B): terminal emparejada con la computadora principal.
  paired?: boolean;
}

export async function localAuthentication(): Promise<LocalAuthentication> {
  if (!isTauri()) {
    throw new APIError(
      'DESKTOP_REQUIRED',
      'Abre la aplicación de escritorio para acceder de forma segura.',
    );
  }
  try {
    return await invoke<LocalAuthentication>('authentication_state');
  } catch (error) {
    throw new APIError(
      'SECURE_STORAGE_UNAVAILABLE',
      typeof error === 'string' ? error : 'El almacén seguro no está disponible.',
    );
  }
}

export async function api<T>(
  operation: Operation,
  options: {
    id?: string;
    body?: unknown;
    query?: Record<string, string>;
  } = {},
): Promise<T> {
  if (!isTauri()) {
    throw new APIError(
      'DESKTOP_REQUIRED',
      'Esta operación requiere la aplicación de escritorio AD-EL POS.',
    );
  }
  let response: { status: number; body: unknown };
  try {
    response = await invoke('api_request', {
      operation,
      resourceId: options.id ?? null,
      body: options.body ?? null,
      query: options.query ?? null,
    });
  } catch (error) {
    // Etapa K1 (Fase E, K1-D10): no llegar al servidor es una falla del estado único de conexión, que solo dice «Sin
    // conexión» tras varias seguidas durante unos 20 s (navigation/serverLink.ts).
    serverLink.noAnswer();
    const message = typeof error === 'string' ? error : 'No se pudo comunicar con el servidor.';
    throw new APIError('CONNECTION_ERROR', message);
  }
  // Cualquier respuesta del servidor, también un rechazo, dice que la conexión funciona.
  serverLink.answer();
  if (response.status >= 400) {
    throw rejectionOf(response);
  }
  return response.body as T;
}

// rejectionOf convierte una respuesta de error de Go (de api_request o de una operación propia de Rust que devuelve
// {status, body}) en el APIError de la aplicación y avisa a la sesión si corresponde.
export function rejectionOf(
  response: { status: number; body: unknown },
  fallback = 'No se pudo completar la operación.',
) {
  const body = (response.body ?? {}) as {
    error?: { code?: string; message?: string; details?: unknown };
  };
  const code = body.error?.code ?? 'API_ERROR';
  // Etapa L1 (Fase E): los rechazos de la licencia, de los cupos y de la hora se dicen con los textos de
  // services/license.ts, a partir del código y de sus details (nunca con el message del servidor de licencias).
  const message = licenseErrorText(code, body.error?.details) ?? body.error?.message ?? fallback;
  const error = new APIError(code, message, response.status, body.error?.details);
  const invalidatesSession = error.code.startsWith('SESSION_') || error.code.startsWith('DEVICE_');
  if (response.status === 401 && invalidatesSession) {
    window.dispatchEvent(new CustomEvent('session-invalid', { detail: error }));
  }
  // Etapa 9G (§5.1): el servidor ya no acepta esta versión de la aplicación; useSession muestra el aviso.
  if (response.status === 426 && error.code === 'CLIENT_UPDATE_REQUIRED') {
    window.dispatchEvent(new CustomEvent(clientUpdateEvent, { detail: error }));
  }
  // Etapa L1: un rechazo por la hora o por el estado de la licencia hace que la sesión vuelva a leer el estado, para
  // que el aviso fijo (o la pantalla de la fecha y hora) aparezca enseguida.
  if (changesLicenseState(error.code)) {
    window.dispatchEvent(new CustomEvent(licenseChangeEvent, { detail: error }));
  }
  return error;
}
