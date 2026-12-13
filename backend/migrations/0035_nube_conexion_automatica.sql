-- Etapa N3: la conexión automática con ADEL POS Cloud (contrato 1.1.0; esquema 35). Cada fase agrega su propia sección
-- al final, con el encabezado «Fase X», y nunca edita la de otra. Es transaccional (el migrador aplica todas las
-- pendientes en una sola transacción) y el servicio respalda la base antes de aplicarla. Solo agrega columnas: ninguna
-- fila existente cambia.

-- =====================================================================================================================
-- Fase B · La consulta de fondo de la conexión automática, en el estado del envío (decisiones N3-D7 y N3-D8;
--          especificación §2.1 y §2.3; contrato 5 bis; guía 1 bis.1)
-- =====================================================================================================================

-- 1. Lo que dijo la última consulta de fondo de la conexión automática (POST /api/v1/links/auto/check, que el servidor
--    principal hace solo después de aceptar en ese proceso una licencia nueva con «cloud» activa o en gracia, y nunca al
--    arrancar), en la fila única de cloud_state. Es parte del estado propio del trabajo de envío
--    (internal/cloudsync/store.go), pero con su propia lectura y escritura: vincular y desconectar, que guardan el resto
--    de ese estado desde cero, no la tocan.
--    - auto_check_license_sha256: el SHA-256 de la licencia que presentó esa consulta («una vez por revisión»: con la
--      misma licencia no se vuelve a consultar en el fondo, tampoco después de reiniciar);
--    - auto_check_ready: si la nube respondió «ready» (se puede conectar sin clave). Con él, la licencia vigente igual
--      a la consultada, la función «cloud» activa o en gracia y la instalación sin vincular (o con la vinculación cerrada
--      por la nube), la pantalla principal muestra «Tu sucursal ya puede conectarse a Reportes en línea». Vincular
--      (con clave o sin ella) lo apaga y conserva el SHA-256;
--    - auto_check_at: cuándo se hizo esa consulta (la hora del punto de venta al recibir la respuesta).
--    Se escriben solo con una respuesta de la nube, en una transacción corta con lock_timeout y sin ningún candado
--    consultivo; ninguna venta las toca. La hora de una solicitud de reemplazo **no** se guarda: la nube la da en
--    «replacement» de cada consulta. Ningún nombre empieza con «last_».
ALTER TABLE app.cloud_state
    ADD COLUMN auto_check_license_sha256 text CHECK (auto_check_license_sha256 ~ '^[0-9a-f]{64}$'),
    ADD COLUMN auto_check_ready boolean NOT NULL DEFAULT false,
    ADD COLUMN auto_check_at timestamptz,
    ADD CONSTRAINT cloud_state_auto_check_check CHECK (
        (auto_check_license_sha256 IS NULL) = (auto_check_at IS NULL)
        AND (NOT auto_check_ready OR auto_check_license_sha256 IS NOT NULL));
COMMENT ON COLUMN app.cloud_state.auto_check_license_sha256 IS
    'SHA-256 de la licencia de la última consulta de fondo de la conexión automática (etapa N3)';
