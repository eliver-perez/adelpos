-- Etapa N1: la única migración de la etapa (envío a ADEL POS Cloud, contrato de la nube v1.0.0; esquema 33). Cada fase
-- agrega su propia sección al final, con el encabezado «Fase X», y nunca edita la de otra. Es transaccional (el migrador
-- aplica todas las pendientes en una sola transacción) y el servicio respalda la base antes de aplicarla. Solo agrega
-- tablas, funciones, índices y disparadores AFTER: ninguna fila existente cambia.

-- =====================================================================================================================
-- Fase B · Tabla de salida, disparadores, estado, cola de lotes e historia de las cancelaciones (§3 y §5 de la
--          especificación; guía 4.2, 4.3, 4.5, 4.7 y 12.1; contrato 8.5, 9 y 10.1; decisiones N1-B-D1 a N1-B-D8)
-- =====================================================================================================================

-- 1. La tabla de salida (guía 4.2, cambio C1). Cada renglón dice qué registro del contrato cambió (su tipo, su id con la
--    regla de su tipo y si se borró), nunca su contenido: el envío lo lee después, en su propia instantánea, con el
--    serializador de lista blanca. La posición la da la identidad y el envío lee por diferencia de instantáneas con xid
--    (la transacción que escribió el renglón): **sin ningún candado**. Sin restricciones CHECK a propósito: un id que la
--    nube no aceptara se resuelve al enviarlo, nunca haciendo fallar la venta que lo escribió. Mientras la instalación
--    no está vinculada, el trabajo de envío la vacía en cada ciclo (sugerencia 2); al fijar S0 se borra lo que S0 ve
--    (sugerencia 4); con el 200 de un lote se borran solo los renglones de ese lote (C14).
CREATE TABLE app.cloud_outbox (
    position bigint GENERATED ALWAYS AS IDENTITY CONSTRAINT cloud_outbox_pkey PRIMARY KEY,
    xid xid8 NOT NULL DEFAULT pg_current_xact_id(),
    record_type text NOT NULL,
    record_id text NOT NULL,
    deleted boolean NOT NULL DEFAULT false
);
CREATE INDEX cloud_outbox_xid_idx ON app.cloud_outbox (xid);
COMMENT ON TABLE app.cloud_outbox IS
    'Tabla de salida del envío a la nube (etapa N1): qué registro del contrato cambió, sin candado ni contenido';

-- 2. Las funciones de los disparadores, una por regla de id (record-types.json, id.kind y id.columns). Hacen lo mínimo:
--    un INSERT en la tabla de salida con el tipo (primer argumento), el id del renglón nuevo (o del viejo, al borrar) y
--    el borrado. Sin búsquedas, sin candados y sin formatos: solo ::text de la llave (un UUID sale en su forma canónica)
--    y ':' entre las partes de una llave compuesta (contrato 8.5).
CREATE FUNCTION app.cloud_outbox_fixed_id() RETURNS trigger
    LANGUAGE plpgsql AS $$
BEGIN
    -- id fijo (configuración de una sola fila): el segundo argumento.
    INSERT INTO app.cloud_outbox (record_type, record_id, deleted) VALUES (TG_ARGV[0], TG_ARGV[1], TG_OP = 'DELETE');
    RETURN NULL;
END;
$$;

CREATE FUNCTION app.cloud_outbox_by_id() RETURNS trigger
    LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        INSERT INTO app.cloud_outbox (record_type, record_id, deleted) VALUES (TG_ARGV[0], OLD.id::text, true);
    ELSE
        INSERT INTO app.cloud_outbox (record_type, record_id) VALUES (TG_ARGV[0], NEW.id::text);
    END IF;
    RETURN NULL;
END;
$$;

CREATE FUNCTION app.cloud_outbox_by_code() RETURNS trigger
    LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        INSERT INTO app.cloud_outbox (record_type, record_id, deleted) VALUES (TG_ARGV[0], OLD.code, true);
    ELSE
        INSERT INTO app.cloud_outbox (record_type, record_id) VALUES (TG_ARGV[0], NEW.code);
    END IF;
    RETURN NULL;
END;
$$;

CREATE FUNCTION app.cloud_outbox_by_account_id() RETURNS trigger
    LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        INSERT INTO app.cloud_outbox (record_type, record_id, deleted) VALUES (TG_ARGV[0], OLD.account_id::text, true);
    ELSE
        INSERT INTO app.cloud_outbox (record_type, record_id) VALUES (TG_ARGV[0], NEW.account_id::text);
    END IF;
    RETURN NULL;
END;
$$;

CREATE FUNCTION app.cloud_outbox_by_adjustment_id() RETURNS trigger
    LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        INSERT INTO app.cloud_outbox (record_type, record_id, deleted) VALUES (TG_ARGV[0], OLD.adjustment_id::text, true);
    ELSE
        INSERT INTO app.cloud_outbox (record_type, record_id) VALUES (TG_ARGV[0], NEW.adjustment_id::text);
    END IF;
    RETURN NULL;
END;
$$;

CREATE FUNCTION app.cloud_outbox_by_shift_id() RETURNS trigger
    LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        INSERT INTO app.cloud_outbox (record_type, record_id, deleted) VALUES (TG_ARGV[0], OLD.shift_id::text, true);
    ELSE
        INSERT INTO app.cloud_outbox (record_type, record_id) VALUES (TG_ARGV[0], NEW.shift_id::text);
    END IF;
    RETURN NULL;
END;
$$;

CREATE FUNCTION app.cloud_outbox_by_item_warehouse() RETURNS trigger
    LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        INSERT INTO app.cloud_outbox (record_type, record_id, deleted)
            VALUES (TG_ARGV[0], OLD.item_id::text || ':' || OLD.warehouse_id::text, true);
    ELSE
        INSERT INTO app.cloud_outbox (record_type, record_id)
            VALUES (TG_ARGV[0], NEW.item_id::text || ':' || NEW.warehouse_id::text);
    END IF;
    RETURN NULL;
END;
$$;

-- 3. Los disparadores: AFTER … FOR EACH ROW en las 42 tablas de la Fase 0 (docs/ETAPA_N1_AVANCE.md, «Tablas con
--    disparador»). Se llaman cloud_outbox_insert, cloud_outbox_update y cloud_outbox_delete en cada tabla.
--    - Las 27 de tipos que cambian: INSERT y DELETE siempre; UPDATE solo si cambió alguna columna de su lista columns en
--      record-types.json (la cláusula WHEN se evalúa sin llamar a la función: un UPDATE de devices.last_seen_at, o uno
--      que no cambia ningún valor, no escribe nada). En users y roles, nunca el renglón de la identidad reservada de
--      soporte (users.support, roles.reserved: una columna del propio renglón, no una búsqueda).
--    - Las 14 de tipos que solo se agregan, salvo las once legacy_*: solo INSERT (nunca reciben UPDATE ni DELETE; lo
--      fija TestCloudAppendOnlyTablesNeverUpdated).
--    - restaurant_item_units (no es un tipo del contrato): un renglón unit_cancellation con el id de la unidad cuando
--      pasa a cancelled (guía 4.5). Así ningún camino de cancelación, actual o futuro, puede olvidarlo.
--    - Ninguno en las once legacy_* que solo se agregan (sugerencia 3); legacy_import_batches sí lleva, porque cambia.
--    TestCloudOutboxTriggersMatchRecordTypes compara estos disparadores con record-types.json: falla si cambia el
--    contrato o una de estas tablas sin cambiar aquí el disparador.
-- establishment: cambia.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.establishment
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_fixed_id('establishment', 'establishment');
CREATE TRIGGER cloud_outbox_update AFTER UPDATE ON app.establishment
    FOR EACH ROW WHEN ((OLD.name, OLD.timezone, OLD.currency, OLD.phone, OLD.email, OLD.address,
        OLD.updated_at)
        IS DISTINCT FROM (NEW.name, NEW.timezone, NEW.currency, NEW.phone, NEW.email, NEW.address,
        NEW.updated_at))
    EXECUTE FUNCTION app.cloud_outbox_fixed_id('establishment', 'establishment');
CREATE TRIGGER cloud_outbox_delete AFTER DELETE ON app.establishment
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_fixed_id('establishment', 'establishment');
-- inventory_settings: cambia.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.inventory_settings
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_fixed_id('inventory_settings', 'inventory_settings');
CREATE TRIGGER cloud_outbox_update AFTER UPDATE ON app.inventory_settings
    FOR EACH ROW WHEN ((OLD.operating_day_cutoff, OLD.revision, OLD.updated_at)
        IS DISTINCT FROM (NEW.operating_day_cutoff, NEW.revision, NEW.updated_at))
    EXECUTE FUNCTION app.cloud_outbox_fixed_id('inventory_settings', 'inventory_settings');
CREATE TRIGGER cloud_outbox_delete AFTER DELETE ON app.inventory_settings
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_fixed_id('inventory_settings', 'inventory_settings');
-- payment_settings: cambia.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.payment_settings
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_fixed_id('payment_settings', 'payment_settings');
CREATE TRIGGER cloud_outbox_update AFTER UPDATE ON app.payment_settings
    FOR EACH ROW WHEN ((OLD.tax_rate, OLD.shared_shifts, OLD.refund_authorization_threshold, OLD.revision,
        OLD.updated_at, OLD.cash_limit_mxn, OLD.cash_limit_usd)
        IS DISTINCT FROM (NEW.tax_rate, NEW.shared_shifts, NEW.refund_authorization_threshold, NEW.revision,
        NEW.updated_at, NEW.cash_limit_mxn, NEW.cash_limit_usd))
    EXECUTE FUNCTION app.cloud_outbox_fixed_id('payment_settings', 'payment_settings');
CREATE TRIGGER cloud_outbox_delete AFTER DELETE ON app.payment_settings
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_fixed_id('payment_settings', 'payment_settings');
-- establishment_features: cambia.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.establishment_features
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_code('establishment_features');
CREATE TRIGGER cloud_outbox_update AFTER UPDATE ON app.establishment_features
    FOR EACH ROW WHEN ((OLD.code, OLD.enabled, OLD.revision, OLD.updated_at, OLD.enabled_at)
        IS DISTINCT FROM (NEW.code, NEW.enabled, NEW.revision, NEW.updated_at, NEW.enabled_at))
    EXECUTE FUNCTION app.cloud_outbox_by_code('establishment_features');
CREATE TRIGGER cloud_outbox_delete AFTER DELETE ON app.establishment_features
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_code('establishment_features');
-- users: cambia.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.users
    FOR EACH ROW WHEN (NOT NEW.support) EXECUTE FUNCTION app.cloud_outbox_by_id('users');
CREATE TRIGGER cloud_outbox_update AFTER UPDATE ON app.users
    FOR EACH ROW WHEN (NOT NEW.support AND (OLD.id, OLD.username, OLD.display_name, OLD.role_id, OLD.active,
        OLD.created_at, OLD.updated_at, OLD.short_name)
        IS DISTINCT FROM (NEW.id, NEW.username, NEW.display_name, NEW.role_id, NEW.active, NEW.created_at,
        NEW.updated_at, NEW.short_name))
    EXECUTE FUNCTION app.cloud_outbox_by_id('users');
CREATE TRIGGER cloud_outbox_delete AFTER DELETE ON app.users
    FOR EACH ROW WHEN (NOT OLD.support) EXECUTE FUNCTION app.cloud_outbox_by_id('users');
-- roles: cambia.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.roles
    FOR EACH ROW WHEN (NOT NEW.reserved) EXECUTE FUNCTION app.cloud_outbox_by_id('roles');
CREATE TRIGGER cloud_outbox_update AFTER UPDATE ON app.roles
    FOR EACH ROW WHEN (NOT NEW.reserved AND (OLD.id, OLD.code, OLD.name)
        IS DISTINCT FROM (NEW.id, NEW.code, NEW.name))
    EXECUTE FUNCTION app.cloud_outbox_by_id('roles');
CREATE TRIGGER cloud_outbox_delete AFTER DELETE ON app.roles
    FOR EACH ROW WHEN (NOT OLD.reserved) EXECUTE FUNCTION app.cloud_outbox_by_id('roles');
-- devices: cambia.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.devices
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('devices');
CREATE TRIGGER cloud_outbox_update AFTER UPDATE ON app.devices
    FOR EACH ROW WHEN ((OLD.id, OLD.name, OLD.register_id, OLD.created_at, OLD.revoked_at, OLD.kind)
        IS DISTINCT FROM (NEW.id, NEW.name, NEW.register_id, NEW.created_at, NEW.revoked_at, NEW.kind))
    EXECUTE FUNCTION app.cloud_outbox_by_id('devices');
CREATE TRIGGER cloud_outbox_delete AFTER DELETE ON app.devices
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('devices');
-- registers: cambia.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.registers
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('registers');
CREATE TRIGGER cloud_outbox_update AFTER UPDATE ON app.registers
    FOR EACH ROW WHEN ((OLD.id, OLD.name, OLD.description, OLD.active, OLD.created_at)
        IS DISTINCT FROM (NEW.id, NEW.name, NEW.description, NEW.active, NEW.created_at))
    EXECUTE FUNCTION app.cloud_outbox_by_id('registers');
CREATE TRIGGER cloud_outbox_delete AFTER DELETE ON app.registers
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('registers');
-- restaurant_areas: cambia.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.restaurant_areas
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('restaurant_areas');
CREATE TRIGGER cloud_outbox_update AFTER UPDATE ON app.restaurant_areas
    FOR EACH ROW WHEN ((OLD.id, OLD.name, OLD.description, OLD.sort_order, OLD.active, OLD.revision,
        OLD.updated_at)
        IS DISTINCT FROM (NEW.id, NEW.name, NEW.description, NEW.sort_order, NEW.active, NEW.revision,
        NEW.updated_at))
    EXECUTE FUNCTION app.cloud_outbox_by_id('restaurant_areas');
CREATE TRIGGER cloud_outbox_delete AFTER DELETE ON app.restaurant_areas
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('restaurant_areas');
-- restaurant_tables: cambia.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.restaurant_tables
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('restaurant_tables');
CREATE TRIGGER cloud_outbox_update AFTER UPDATE ON app.restaurant_tables
    FOR EACH ROW WHEN ((OLD.id, OLD.area_id, OLD.name, OLD.seats, OLD.active, OLD.out_of_service, OLD.revision,
        OLD.updated_at)
        IS DISTINCT FROM (NEW.id, NEW.area_id, NEW.name, NEW.seats, NEW.active, NEW.out_of_service,
        NEW.revision, NEW.updated_at))
    EXECUTE FUNCTION app.cloud_outbox_by_id('restaurant_tables');
CREATE TRIGGER cloud_outbox_delete AFTER DELETE ON app.restaurant_tables
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('restaurant_tables');
-- catalog_categories: cambia.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.catalog_categories
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('catalog_categories');
CREATE TRIGGER cloud_outbox_update AFTER UPDATE ON app.catalog_categories
    FOR EACH ROW WHEN ((OLD.id, OLD.name, OLD.description, OLD.active, OLD.sort_order, OLD.revision,
        OLD.updated_at)
        IS DISTINCT FROM (NEW.id, NEW.name, NEW.description, NEW.active, NEW.sort_order, NEW.revision,
        NEW.updated_at))
    EXECUTE FUNCTION app.cloud_outbox_by_id('catalog_categories');
CREATE TRIGGER cloud_outbox_delete AFTER DELETE ON app.catalog_categories
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('catalog_categories');
-- catalog_products: cambia.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.catalog_products
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('catalog_products');
CREATE TRIGGER cloud_outbox_update AFTER UPDATE ON app.catalog_products
    FOR EACH ROW WHEN ((OLD.id, OLD.category_id, OLD.name, OLD.description, OLD.code, OLD.barcode, OLD.kind,
        OLD.base_price, OLD.active, OLD.archived, OLD.temporary_unavailable, OLD.sort_order, OLD.revision,
        OLD.updated_at, OLD.tax_rate, OLD.price_can_decrease, OLD.sold_out_at, OLD.sold_out_until,
        OLD.sold_out_by)
        IS DISTINCT FROM (NEW.id, NEW.category_id, NEW.name, NEW.description, NEW.code, NEW.barcode, NEW.kind,
        NEW.base_price, NEW.active, NEW.archived, NEW.temporary_unavailable, NEW.sort_order, NEW.revision,
        NEW.updated_at, NEW.tax_rate, NEW.price_can_decrease, NEW.sold_out_at, NEW.sold_out_until,
        NEW.sold_out_by))
    EXECUTE FUNCTION app.cloud_outbox_by_id('catalog_products');
CREATE TRIGGER cloud_outbox_delete AFTER DELETE ON app.catalog_products
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('catalog_products');
-- catalog_variants: cambia.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.catalog_variants
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('catalog_variants');
CREATE TRIGGER cloud_outbox_update AFTER UPDATE ON app.catalog_variants
    FOR EACH ROW WHEN ((OLD.id, OLD.product_id, OLD.name, OLD.code, OLD.barcode, OLD.price, OLD.active)
        IS DISTINCT FROM (NEW.id, NEW.product_id, NEW.name, NEW.code, NEW.barcode, NEW.price, NEW.active))
    EXECUTE FUNCTION app.cloud_outbox_by_id('catalog_variants');
CREATE TRIGGER cloud_outbox_delete AFTER DELETE ON app.catalog_variants
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('catalog_variants');
-- catalog_price_lists: cambia.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.catalog_price_lists
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('catalog_price_lists');
CREATE TRIGGER cloud_outbox_update AFTER UPDATE ON app.catalog_price_lists
    FOR EACH ROW WHEN ((OLD.id, OLD.name, OLD.active, OLD.is_default, OLD.updated_at, OLD.revision)
        IS DISTINCT FROM (NEW.id, NEW.name, NEW.active, NEW.is_default, NEW.updated_at, NEW.revision))
    EXECUTE FUNCTION app.cloud_outbox_by_id('catalog_price_lists');
CREATE TRIGGER cloud_outbox_delete AFTER DELETE ON app.catalog_price_lists
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('catalog_price_lists');
-- payment_methods: cambia.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.payment_methods
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('payment_methods');
CREATE TRIGGER cloud_outbox_update AFTER UPDATE ON app.payment_methods
    FOR EACH ROW WHEN ((OLD.id, OLD.code, OLD.name, OLD.icon, OLD.active, OLD.sort_order, OLD.is_cash,
        OLD.reference_mode, OLD.allows_tip, OLD.allows_refund, OLD.revision, OLD.created_at, OLD.updated_at)
        IS DISTINCT FROM (NEW.id, NEW.code, NEW.name, NEW.icon, NEW.active, NEW.sort_order, NEW.is_cash,
        NEW.reference_mode, NEW.allows_tip, NEW.allows_refund, NEW.revision, NEW.created_at, NEW.updated_at))
    EXECUTE FUNCTION app.cloud_outbox_by_id('payment_methods');
CREATE TRIGGER cloud_outbox_delete AFTER DELETE ON app.payment_methods
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('payment_methods');
-- discount_reasons: cambia.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.discount_reasons
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('discount_reasons');
CREATE TRIGGER cloud_outbox_update AFTER UPDATE ON app.discount_reasons
    FOR EACH ROW WHEN ((OLD.id, OLD.name, OLD.requires_description, OLD.active, OLD.sort_order, OLD.revision,
        OLD.created_at, OLD.updated_at)
        IS DISTINCT FROM (NEW.id, NEW.name, NEW.requires_description, NEW.active, NEW.sort_order, NEW.revision,
        NEW.created_at, NEW.updated_at))
    EXECUTE FUNCTION app.cloud_outbox_by_id('discount_reasons');
CREATE TRIGGER cloud_outbox_delete AFTER DELETE ON app.discount_reasons
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('discount_reasons');
-- account_cancel_reasons: cambia.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.account_cancel_reasons
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('account_cancel_reasons');
CREATE TRIGGER cloud_outbox_update AFTER UPDATE ON app.account_cancel_reasons
    FOR EACH ROW WHEN ((OLD.id, OLD.name, OLD.requires_description, OLD.prepared_is_waste, OLD.active,
        OLD.sort_order, OLD.revision, OLD.created_at, OLD.updated_at)
        IS DISTINCT FROM (NEW.id, NEW.name, NEW.requires_description, NEW.prepared_is_waste, NEW.active,
        NEW.sort_order, NEW.revision, NEW.created_at, NEW.updated_at))
    EXECUTE FUNCTION app.cloud_outbox_by_id('account_cancel_reasons');
CREATE TRIGGER cloud_outbox_delete AFTER DELETE ON app.account_cancel_reasons
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('account_cancel_reasons');
-- cash_expense_categories: cambia.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.cash_expense_categories
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('cash_expense_categories');
CREATE TRIGGER cloud_outbox_update AFTER UPDATE ON app.cash_expense_categories
    FOR EACH ROW WHEN ((OLD.id, OLD.name, OLD.active, OLD.sort_order, OLD.revision, OLD.updated_at)
        IS DISTINCT FROM (NEW.id, NEW.name, NEW.active, NEW.sort_order, NEW.revision, NEW.updated_at))
    EXECUTE FUNCTION app.cloud_outbox_by_id('cash_expense_categories');
CREATE TRIGGER cloud_outbox_delete AFTER DELETE ON app.cash_expense_categories
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('cash_expense_categories');
-- restaurant_accounts: cambia.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.restaurant_accounts
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('restaurant_accounts');
CREATE TRIGGER cloud_outbox_update AFTER UPDATE ON app.restaurant_accounts
    FOR EACH ROW WHEN ((OLD.id, OLD.folio, OLD.mode, OLD.name, OLD.table_id, OLD.price_list_id,
        OLD.customer_name, OLD.phone, OLD.origin, OLD.notes, OLD.scheduled_at, OLD.schedule_kind, OLD.state,
        OLD.merged_into_id, OLD.opened_by, OLD.assigned_user_id, OLD.device_id, OLD.created_at, OLD.updated_at,
        OLD.revision, OLD.closed_at)
        IS DISTINCT FROM (NEW.id, NEW.folio, NEW.mode, NEW.name, NEW.table_id, NEW.price_list_id,
        NEW.customer_name, NEW.phone, NEW.origin, NEW.notes, NEW.scheduled_at, NEW.schedule_kind, NEW.state,
        NEW.merged_into_id, NEW.opened_by, NEW.assigned_user_id, NEW.device_id, NEW.created_at, NEW.updated_at,
        NEW.revision, NEW.closed_at))
    EXECUTE FUNCTION app.cloud_outbox_by_id('restaurant_accounts');
CREATE TRIGGER cloud_outbox_delete AFTER DELETE ON app.restaurant_accounts
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('restaurant_accounts');
-- sales_recognitions: solo se agrega.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.sales_recognitions
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('sales_recognitions');
-- takeaway_deliveries: solo se agrega.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.takeaway_deliveries
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_account_id('takeaway_deliveries');
-- payments: solo se agrega.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.payments
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('payments');
-- payment_refunds: solo se agrega.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.payment_refunds
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('payment_refunds');
-- account_adjustments: solo se agrega.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.account_adjustments
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('account_adjustments');
-- account_adjustment_voids: solo se agrega.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.account_adjustment_voids
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_adjustment_id('account_adjustment_voids');
-- payment_authorizations: solo se agrega.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.payment_authorizations
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('payment_authorizations');
-- account_cancellations: solo se agrega.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.account_cancellations
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_account_id('account_cancellations');
-- cash_shifts: cambia.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.cash_shifts
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('cash_shifts');
CREATE TRIGGER cloud_outbox_update AFTER UPDATE ON app.cash_shifts
    FOR EACH ROW WHEN ((OLD.id, OLD.register_id, OLD.state, OLD.opening_float, OLD.opened_by,
        OLD.opened_device_id, OLD.opened_at, OLD.operation_id, OLD.closed_at, OLD.closed_by, OLD.revision,
        OLD.usd_rate, OLD.usd_rate_set_by, OLD.usd_rate_set_at, OLD.opening_float_usd, OLD.opening_notes,
        OLD.business_date, OLD.closing_started_by, OLD.closing_started_at, OLD.closing_device_id,
        OLD.closing_movement_count, OLD.closing_operation_count, OLD.closed_device_id)
        IS DISTINCT FROM (NEW.id, NEW.register_id, NEW.state, NEW.opening_float, NEW.opened_by,
        NEW.opened_device_id, NEW.opened_at, NEW.operation_id, NEW.closed_at, NEW.closed_by, NEW.revision,
        NEW.usd_rate, NEW.usd_rate_set_by, NEW.usd_rate_set_at, NEW.opening_float_usd, NEW.opening_notes,
        NEW.business_date, NEW.closing_started_by, NEW.closing_started_at, NEW.closing_device_id,
        NEW.closing_movement_count, NEW.closing_operation_count, NEW.closed_device_id))
    EXECUTE FUNCTION app.cloud_outbox_by_id('cash_shifts');
CREATE TRIGGER cloud_outbox_delete AFTER DELETE ON app.cash_shifts
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('cash_shifts');
-- cash_movements: solo se agrega.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.cash_movements
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('cash_movements');
-- cash_operations: solo se agrega.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.cash_operations
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('cash_operations');
-- cash_shift_closures: solo se agrega.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.cash_shift_closures
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_shift_id('cash_shift_closures');
-- cash_closure_comments: solo se agrega.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.cash_closure_comments
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('cash_closure_comments');
-- restaurant_item_versions: solo se agrega.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.restaurant_item_versions
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('restaurant_item_versions');
-- cash_shift_reports: solo se agrega.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.cash_shift_reports
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('cash_shift_reports');
-- inventory_warehouses: cambia.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.inventory_warehouses
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('inventory_warehouses');
CREATE TRIGGER cloud_outbox_update AFTER UPDATE ON app.inventory_warehouses
    FOR EACH ROW WHEN ((OLD.id, OLD.name, OLD.description, OLD.active, OLD.is_default, OLD.revision,
        OLD.updated_at)
        IS DISTINCT FROM (NEW.id, NEW.name, NEW.description, NEW.active, NEW.is_default, NEW.revision,
        NEW.updated_at))
    EXECUTE FUNCTION app.cloud_outbox_by_id('inventory_warehouses');
CREATE TRIGGER cloud_outbox_delete AFTER DELETE ON app.inventory_warehouses
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('inventory_warehouses');
-- inventory_units: cambia.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.inventory_units
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('inventory_units');
CREATE TRIGGER cloud_outbox_update AFTER UPDATE ON app.inventory_units
    FOR EACH ROW WHEN ((OLD.id, OLD.code, OLD.name, OLD.dimension, OLD.factor, OLD.system, OLD.active,
        OLD.revision, OLD.updated_at)
        IS DISTINCT FROM (NEW.id, NEW.code, NEW.name, NEW.dimension, NEW.factor, NEW.system, NEW.active,
        NEW.revision, NEW.updated_at))
    EXECUTE FUNCTION app.cloud_outbox_by_id('inventory_units');
CREATE TRIGGER cloud_outbox_delete AFTER DELETE ON app.inventory_units
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('inventory_units');
-- inventory_categories: cambia.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.inventory_categories
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('inventory_categories');
CREATE TRIGGER cloud_outbox_update AFTER UPDATE ON app.inventory_categories
    FOR EACH ROW WHEN ((OLD.id, OLD.name, OLD.active, OLD.sort_order, OLD.revision, OLD.created_at,
        OLD.updated_at)
        IS DISTINCT FROM (NEW.id, NEW.name, NEW.active, NEW.sort_order, NEW.revision, NEW.created_at,
        NEW.updated_at))
    EXECUTE FUNCTION app.cloud_outbox_by_id('inventory_categories');
CREATE TRIGGER cloud_outbox_delete AFTER DELETE ON app.inventory_categories
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('inventory_categories');
-- inventory_items: cambia.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.inventory_items
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('inventory_items');
CREATE TRIGGER cloud_outbox_update AFTER UPDATE ON app.inventory_items
    FOR EACH ROW WHEN ((OLD.id, OLD.code, OLD.barcode, OLD.name, OLD.description, OLD.category_id,
        OLD.base_unit_id, OLD.kind, OLD.active, OLD.reference_cost, OLD.min_stock, OLD.reorder_point,
        OLD.revision, OLD.created_by, OLD.updated_by, OLD.created_at, OLD.updated_at)
        IS DISTINCT FROM (NEW.id, NEW.code, NEW.barcode, NEW.name, NEW.description, NEW.category_id,
        NEW.base_unit_id, NEW.kind, NEW.active, NEW.reference_cost, NEW.min_stock, NEW.reorder_point,
        NEW.revision, NEW.created_by, NEW.updated_by, NEW.created_at, NEW.updated_at))
    EXECUTE FUNCTION app.cloud_outbox_by_id('inventory_items');
CREATE TRIGGER cloud_outbox_delete AFTER DELETE ON app.inventory_items
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('inventory_items');
-- inventory_stock: cambia.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.inventory_stock
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_item_warehouse('inventory_stock');
CREATE TRIGGER cloud_outbox_update AFTER UPDATE ON app.inventory_stock
    FOR EACH ROW WHEN ((OLD.item_id, OLD.warehouse_id, OLD.quantity, OLD.updated_at)
        IS DISTINCT FROM (NEW.item_id, NEW.warehouse_id, NEW.quantity, NEW.updated_at))
    EXECUTE FUNCTION app.cloud_outbox_by_item_warehouse('inventory_stock');
CREATE TRIGGER cloud_outbox_delete AFTER DELETE ON app.inventory_stock
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_item_warehouse('inventory_stock');
-- inventory_stock_levels: cambia.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.inventory_stock_levels
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_item_warehouse('inventory_stock_levels');
CREATE TRIGGER cloud_outbox_update AFTER UPDATE ON app.inventory_stock_levels
    FOR EACH ROW WHEN ((OLD.item_id, OLD.warehouse_id, OLD.min_stock, OLD.reorder_point, OLD.revision,
        OLD.updated_by, OLD.updated_at)
        IS DISTINCT FROM (NEW.item_id, NEW.warehouse_id, NEW.min_stock, NEW.reorder_point, NEW.revision,
        NEW.updated_by, NEW.updated_at))
    EXECUTE FUNCTION app.cloud_outbox_by_item_warehouse('inventory_stock_levels');
CREATE TRIGGER cloud_outbox_delete AFTER DELETE ON app.inventory_stock_levels
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_item_warehouse('inventory_stock_levels');
-- legacy_import_batches: cambia.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.legacy_import_batches
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('legacy_import_batches');
CREATE TRIGGER cloud_outbox_update AFTER UPDATE ON app.legacy_import_batches
    FOR EACH ROW WHEN ((OLD.id, OLD.status, OLD.format_version, OLD.backup_taken_at, OLD.timezone,
        OLD.started_at, OLD.completed_at, OLD.replaced_at, OLD.replaced_by, OLD.sales_first_at,
        OLD.sales_last_at, OLD.counts, OLD.has_differences)
        IS DISTINCT FROM (NEW.id, NEW.status, NEW.format_version, NEW.backup_taken_at, NEW.timezone,
        NEW.started_at, NEW.completed_at, NEW.replaced_at, NEW.replaced_by, NEW.sales_first_at,
        NEW.sales_last_at, NEW.counts, NEW.has_differences))
    EXECUTE FUNCTION app.cloud_outbox_by_id('legacy_import_batches');
CREATE TRIGGER cloud_outbox_delete AFTER DELETE ON app.legacy_import_batches
    FOR EACH ROW EXECUTE FUNCTION app.cloud_outbox_by_id('legacy_import_batches');
-- restaurant_item_units: la unidad cancelada (unit_cancellation; su id es el de la unidad). Una unidad cancelada no
-- vuelve a cambiar, así que se escribe una sola vez. Hoy ninguna unidad nace cancelada; el de INSERT lo cubre igual.
CREATE TRIGGER cloud_outbox_insert AFTER INSERT ON app.restaurant_item_units
    FOR EACH ROW WHEN (NEW.state = 'cancelled') EXECUTE FUNCTION app.cloud_outbox_by_id('unit_cancellation');
CREATE TRIGGER cloud_outbox_update AFTER UPDATE ON app.restaurant_item_units
    FOR EACH ROW WHEN (OLD.state <> 'cancelled' AND NEW.state = 'cancelled')
    EXECUTE FUNCTION app.cloud_outbox_by_id('unit_cancellation');

-- 4. El estado del envío (guía 4.7 y 6), una sola fila: la dirección y la vinculación (lo que devuelve vincular, contrato
--    5.6), la semilla de la época (un UUID propio, nunca catalog_epoch; nace con un valor al azar y se cambia para
--    empezar una época nueva a propósito) y la última época calculada, la instantánea anterior de live, el avance de la
--    carga inicial y la siguiente secuencia de cada flujo. Las fases C, D y E agregan sus columnas en su sección. Vive en
--    la base a propósito: al restaurar un respaldo vuelve el estado de entonces, y la época calculada lo nota.
CREATE TABLE app.cloud_state (
    singleton boolean CONSTRAINT cloud_state_pkey PRIMARY KEY DEFAULT true CHECK (singleton),
    -- La dirección de la nube, terminada en /api/v1 (null: no configurada).
    cloud_url text,
    -- La vinculación vigente (null: sin vincular), con lo que devolvió vincular.
    link_id uuid,
    branch_name text,
    account_name text,
    linked_at timestamptz,
    -- La época: md5(semilla ‖ ':' ‖ OID de la base ‖ ':' ‖ system_identifier) (guía 6); epoch es la última calculada
    -- (null hasta el primer cálculo).
    seed uuid NOT NULL DEFAULT gen_random_uuid(),
    epoch text CHECK (epoch ~ '^[A-Za-z0-9._:-]{1,128}$'),
    -- La instantánea del envío anterior de live (al empezar una época, S0).
    previous_snapshot pg_snapshot,
    -- El avance de la carga inicial de la época: cuándo empezó y terminó (el 200 del lote con complete: true), la tabla
    -- que se lee, la última llave leída en ella (un arreglo JSON con las partes de la llave) y lo enviado.
    history_started_at timestamptz,
    history_table text,
    history_after jsonb,
    history_sent_records bigint NOT NULL DEFAULT 0 CHECK (history_sent_records >= 0),
    history_completed_at timestamptz,
    -- La siguiente secuencia de cada flujo (contrato 8.4): vuelven a 1 en cada época.
    live_next_sequence bigint NOT NULL DEFAULT 1 CHECK (live_next_sequence >= 1),
    history_next_sequence bigint NOT NULL DEFAULT 1 CHECK (history_next_sequence >= 1),
    updated_at timestamptz NOT NULL DEFAULT now()
);
INSERT INTO app.cloud_state DEFAULT VALUES;
COMMENT ON TABLE app.cloud_state IS
    'Estado del envío a la nube (etapa N1): una sola fila con la vinculación, la semilla, la época y el avance';

-- 5. La cola de lotes (guía 4.7 y 8): cada lote armado se guarda con su flujo, su secuencia, su batch_id, su época y su
--    cuerpo exacto (los bytes sin comprimir del sobre, contrato 8.1), para reenviarlo idéntico en cada intento, y con las
--    posiciones de sus renglones de salida, para borrar solo esos con su 200 (C14). Sale de la cola solo con su 200;
--    ningún error lo borra. Al cambiar la época se descartan los pendientes.
CREATE TABLE app.cloud_batches (
    stream text NOT NULL CHECK (stream IN ('live', 'history')),
    sequence bigint NOT NULL CHECK (sequence >= 1),
    batch_id uuid NOT NULL CONSTRAINT cloud_batches_batch_id_key UNIQUE,
    epoch text NOT NULL CHECK (epoch ~ '^[A-Za-z0-9._:-]{1,128}$'),
    body bytea NOT NULL,
    outbox_positions bigint[] NOT NULL DEFAULT '{}',
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT cloud_batches_pkey PRIMARY KEY (stream, sequence)
);
COMMENT ON TABLE app.cloud_batches IS
    'Cola de lotes armados del envío a la nube (etapa N1): cuerpo exacto hasta su 200';

-- 6. La historia de las cancelaciones (§5 de la especificación; guía 12.1, sugerencia 6 y corrección 1): una fila por
--    cancelación y por versión, escrita por las tres operaciones que cancelan unidades (item.cancelled, item.modified y
--    account.cancelled) en su misma transacción, que ya tiene 7820148305 exclusivo; ningún candado nuevo. Guarda lo
--    que cambia después y unit_cancellation necesita «del momento»: el evento que canceló (event_id), las unidades
--    activas de esa versión en la cuenta antes del cambio (quantity_before, por versión), la mesa y la unión con sus
--    nombres de ese momento (NULL si la cuenta no estaba en una mesa o en una unión) y las unidades canceladas de esa
--    versión (unit_ids). Es el mismo renglón de «Modificaciones de cantidades», que lee de aquí la mesa.
--    - Una unidad llega a su fila por su versión: una unidad cancelada conserva su version_id (no vuelve a cambiar), así
--      que su fila es la de cancellation_lines_version_idx con su id en unit_ids. No se toca restaurant_item_units.
--    - Las llaves foráneas apuntan solo a la cuenta, al evento y a la versión de la partida, que nunca se borran: ni
--      «Quitar datos de prueba» (internal/maintenance, que busca llaves hacia productos, variantes, categorías,
--      estaciones e impresoras) ni nada más la encuentra en su camino. La mesa y la unión van sin llave, como en
--      account_cancellations: son el lugar de ese momento.
--    - Las cancelaciones anteriores a esta etapa no tienen fila: su mesa sale de la receta del reporte (placeAt).
CREATE TABLE app.cancellation_lines (
    event_id uuid NOT NULL REFERENCES app.restaurant_events(id),
    version_id uuid NOT NULL,
    item_id uuid NOT NULL,
    account_id uuid NOT NULL REFERENCES app.restaurant_accounts(id),
    quantity_before integer NOT NULL CHECK (quantity_before > 0),
    unit_ids uuid[] NOT NULL,
    table_id uuid,
    table_name text,
    table_union_id uuid,
    table_union_name text,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT cancellation_lines_pkey PRIMARY KEY (event_id, version_id),
    FOREIGN KEY (version_id, item_id) REFERENCES app.restaurant_item_versions(id, item_id),
    CHECK (cardinality(unit_ids) BETWEEN 1 AND quantity_before),
    CHECK (table_id IS NOT NULL OR table_name IS NULL),
    CHECK (table_union_id IS NOT NULL OR table_union_name IS NULL)
);
CREATE INDEX cancellation_lines_version_idx ON app.cancellation_lines (version_id);
COMMENT ON TABLE app.cancellation_lines IS
    'Historia de las cancelaciones de unidades (etapa N1): una fila por evento y versión, con la mesa de ese momento';

-- =====================================================================================================================
-- Fase C · Lectura por diferencia de instantáneas, carga inicial por partes y época (§4 de la especificación; guía 4.2,
--          4.7, 5, 6, 11 y 12.2; contrato 8, 11 y 12.3; decisiones N1-C-D1 en adelante)
-- =====================================================================================================================

-- 7. Lo que el motor del envío (internal/cloudsync/engine) guarda además en el estado. Ninguna columna toma un candado ni
--    la toca una venta: solo el motor y, la semilla, la importación del historial.
ALTER TABLE app.cloud_state
    -- data.legacy_batches_complete de la última respuesta de la nube (guía 5, paso 6): las filas legacy_* de esos lotes
    -- no se vuelven a mandar en la carga inicial. Texto, tal como lo da la nube.
    ADD COLUMN legacy_batches_complete text[] NOT NULL DEFAULT '{}',
    -- Cuándo y por qué empezó la época vigente (vincular, una restauración, sequence_gap…), para el estado.
    ADD COLUMN epoch_started_at timestamptz,
    ADD COLUMN epoch_reason text,
    -- El total aproximado de la carga inicial (contrato 8.2, total_records), calculado una vez al empezarla.
    ADD COLUMN history_total_records bigint CHECK (history_total_records >= 0),
    -- Los tipos que la carga leyó en más de una transacción (regla 5 de la respuesta a la candidata 2): su conteo va en
    -- el corte posterior a la carga.
    ADD COLUMN history_multi_page text[] NOT NULL DEFAULT '{}',
    -- Cuándo se armó el último lote de la carga (el de complete: true); history_completed_at es su 200.
    ADD COLUMN history_last_page_at timestamptz,
    -- El corte posterior a la carga (contrato 12.3) queda pendiente con el 200 del lote complete: true y sale en el
    -- siguiente envío live, en una instantánea posterior a la última página.
    ADD COLUMN checkpoint_after_history boolean NOT NULL DEFAULT false,
    -- La hora (taken_at) del último corte armado: para el diario y el de arranque.
    ADD COLUMN last_checkpoint_at timestamptz,
    -- open_accounts (contrato 10.2, guía 12.2): su versión crece con cada foto (no tiene renglón de salida del que
    -- tomarla) y la huella de la última foto dice si cambió algo.
    ADD COLUMN open_accounts_version bigint NOT NULL DEFAULT 0 CHECK (open_accounts_version >= 0),
    ADD COLUMN open_accounts_hash text,
    -- La hora del último 200 de un lote («Última sincronización», guía 1.3).
    ADD COLUMN last_accepted_at timestamptz;

-- 8. Lo que el motor guarda además de cada lote: un id propio del renglón (el lote se reconoce por él al confirmar o
--    dividir), cuántos registros trae y si es el último de la carga inicial (complete: true).
ALTER TABLE app.cloud_batches
    ADD COLUMN id bigint GENERATED ALWAYS AS IDENTITY CONSTRAINT cloud_batches_id_key UNIQUE,
    ADD COLUMN record_count integer NOT NULL DEFAULT 0 CHECK (record_count BETWEEN 0 AND 5000),
    ADD COLUMN complete boolean NOT NULL DEFAULT false CHECK (NOT complete OR stream = 'history');

-- =====================================================================================================================
-- Fase E · Estado del trabajo de envío y permiso «Administrar Reportes en línea» (§7 y §8 de la especificación; guía
--          1.3, 2, 9 y 10; contrato 7.2, 14 y 15; decisiones N1-E-D1 a N1-E-D13)
-- =====================================================================================================================

-- 1. El estado propio del trabajo de envío (internal/cloudsync/store.go), en la fila única de cloud_state. El resto de la
--    fila (la vinculación, la época, las secuencias y la carga inicial) es del motor. Vive en la base, como el del motor:
--    al restaurar un respaldo vuelve el de entonces.
--    - last_contact_at: la última respuesta 200 de la nube a cualquier llamada. La «Última sincronización» (guía 1.3, el
--      último lote con 200) es last_accepted_at de la sección «Fase C», que escribe el motor al confirmar el lote.
--    - last_error_*: el último error (su código, el texto que mandó la nube, ya para mostrarse, y cuándo).
--    - paused_until y pause_reason: la espera vigente (espera creciente de 30 s a 30 min, Retry-After, una hora con
--      cloud_inactive o account_suspended); retry_attempts cuenta las fallas seguidas de la espera creciente.
--    - stopped_code: dejó de enviar del todo (installation_not_linked, installation_unlinked o epoch_superseded) hasta
--      vincular otra vez o desconectar; live_stopped_code e history_stopped_code: ese flujo está detenido
--      (sequence_conflict o batch_id_conflict) hasta una época nueva (streams_stopped_epoch es la época en que se
--      detuvo: con otra ya no aplica; soporte puede pedirla con POST cloud/new-epoch). Ningún error borra un lote: solo
--      un 200.
--    - cloud_status: el objeto «cloud» de la última respuesta (contrato 15.3), tal como llegó; clock_warning, su aviso
--      de hora (contrato 14); quarantined_records, data.quarantined_records.
--    - license_delivered_sha256: la licencia que la nube ya tiene (la presentada al vincular, o un 200 de PUT /license);
--      la vigente del gestor se entrega cuando es otra. license_rejected_*: la última que la nube rechazó
--      (license_rejected), que no se vuelve a intentar; la licencia del restaurante no cambia.
ALTER TABLE app.cloud_state
    ADD COLUMN last_contact_at timestamptz,
    ADD COLUMN last_error_code text,
    ADD COLUMN last_error_message text,
    ADD COLUMN last_error_at timestamptz,
    ADD COLUMN paused_until timestamptz,
    ADD COLUMN pause_reason text,
    ADD COLUMN retry_attempts integer NOT NULL DEFAULT 0 CHECK (retry_attempts >= 0),
    ADD COLUMN stopped_code text,
    ADD COLUMN live_stopped_code text,
    ADD COLUMN history_stopped_code text,
    ADD COLUMN streams_stopped_epoch text,
    ADD COLUMN cloud_status jsonb CHECK (jsonb_typeof(cloud_status) = 'object'),
    ADD COLUMN clock_warning boolean NOT NULL DEFAULT false,
    ADD COLUMN quarantined_records bigint NOT NULL DEFAULT 0 CHECK (quarantined_records >= 0),
    ADD COLUMN license_delivered_sha256 text CHECK (license_delivered_sha256 ~ '^[0-9a-f]{64}$'),
    ADD COLUMN license_rejected_sha256 text CHECK (license_rejected_sha256 ~ '^[0-9a-f]{64}$'),
    ADD COLUMN license_rejected_reason text,
    ADD CONSTRAINT cloud_state_pause_check CHECK ((paused_until IS NULL) = (pause_reason IS NULL)),
    ADD CONSTRAINT cloud_state_error_check CHECK ((last_error_at IS NULL) = (last_error_code IS NULL));

-- 2. «Administrar Reportes en línea» (N1-E-D4): vincular la sucursal con ADEL POS Cloud, ver el estado del envío y
--    desconectarla (rutas cloud/*, administration/cloud.go). Solo lo recibe el rol Administrador de fábrica
--    (administrator), como license.manage: ningún otro rol de fábrica lo lleva, tampoco el alcance de mesero. En una
--    instalación nueva los roles nacen en el asistente, después de las migraciones, y el asistente le da al
--    administrador todos los permisos (setup.go). Se registra también en Go (administration.Permissions) con la misma
--    descripción.
INSERT INTO app.permissions(key, description) VALUES
    ('cloud.manage', 'Administrar Reportes en línea');
INSERT INTO app.role_permissions(role_id, permission_key)
SELECT id, 'cloud.manage' FROM app.roles WHERE code = 'administrator';

-- =====================================================================================================================
-- Fase G · Correcciones de la revisión: el armado live por partes, con tope (hallazgo H1 del revisor 3; guía 4.2 y 11;
--          contrato 8.5 y 12.3; decisiones N1-GF1-D1 en adelante)
-- =====================================================================================================================

-- 1. El recorrido por partes de una diferencia grande. Después de una pausa larga del envío (la nube caída, la función
--    cloud sin pagar, la firma negada), la diferencia D entre la instantánea anterior P y la de un armado S puede tener
--    cientos de miles de renglones. El motor no la arma de una vez: guarda S como la instantánea objetivo y arma D por
--    partes en orden de posición, cada parte en su propia instantánea y con su propio tope de renglones y de bytes; D
--    queda fija (los renglones visibles en S y no en P). live_target_after es la última posición de D ya armada. Al
--    terminar D, P pasa a ser S y las dos columnas vuelven a NULL. Mientras se recorre D no sale ningún corte de control
--    (contrato 12.3). Solo las escribe el motor; empezar una época o desvincular las vacía.
ALTER TABLE app.cloud_state
    ADD COLUMN live_target_snapshot pg_snapshot,
    ADD COLUMN live_target_after bigint CHECK (live_target_after >= 0),
    ADD CONSTRAINT cloud_state_live_target_check CHECK ((live_target_snapshot IS NULL) = (live_target_after IS NULL));
