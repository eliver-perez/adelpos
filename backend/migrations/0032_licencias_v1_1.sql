-- Etapa L2: la única migración de la etapa (contrato de licencias v1.1.1; esquema 32). Cada fase agrega aquí su propia
-- sección con el encabezado «Fase X». Es transaccional (el migrador aplica todas las pendientes en una sola transacción)
-- y el servicio respalda la base antes de aplicarla. Solo agrega: no toca ventas, pagos, cortes, cuentas, pedidos,
-- sesiones, usuarios, roles, terminales ni ninguna tabla de la licencia que ya existía (la fuente support_unlock de
-- app.license_trusted_time ya la permite la 0028, decisión D-3).

-- =====================================================================================================================
-- Fase B · Los desbloqueos de hora ya usados (archivo .unlock, contrato v1.1.1 §9.3; decisiones D-4 y L2-D4)
-- =====================================================================================================================

-- 1. Un desbloqueo de hora vale una sola vez en cada instalación: su unlock_id se guarda de forma persistente (§9.3,
--    regla 3). La primera copia está en identity/licencia/estado.json (used_unlocks) y esta tabla es la segunda: vale la
--    unión de las dos (D-4). Borrar o editar estado.json no quita los de aquí, y restaurar un respaldo viejo de la base
--    no quita los de identity/. El servidor solo agrega filas (internal/licensing, RecordUsedUnlock) después de guardar
--    estado.json con la hora nueva y el unlock_id; nada las cambia ni las borra. Guarda lo que trae el archivo, cuándo se
--    aceptó (con el reloj local) y la última hora confiable que reemplazó; la nueva es su issued_at (§5.6). El motivo no
--    viene en el archivo: se consulta en el panel de licencias por el unlock_id (L2-D4).
CREATE TABLE app.license_used_unlocks (
    unlock_id uuid CONSTRAINT license_used_unlocks_pkey PRIMARY KEY,
    license_id uuid NOT NULL,
    activation_id uuid NOT NULL,
    issued_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL,
    accepted_at timestamptz NOT NULL,
    previous_trusted_time timestamptz,
    recorded_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT license_used_unlocks_validity_check CHECK (expires_at > issued_at)
);
COMMENT ON TABLE app.license_used_unlocks IS
    'Segunda copia de los desbloqueos de hora (.unlock) ya usados (etapa L2, Fase B; la primera está en identity/licencia)';
