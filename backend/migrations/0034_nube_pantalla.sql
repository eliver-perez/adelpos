-- Etapa N2: la pantalla «Reportes en línea» (esquema 34). Cada fase agrega su propia sección al final, con el
-- encabezado «Fase X», y nunca edita la de otra. Es transaccional (el migrador aplica todas las pendientes en una sola
-- transacción) y el servicio respalda la base antes de aplicarla. Solo agrega columnas: ninguna fila existente cambia.

-- =====================================================================================================================
-- Fase A · El último corte de control comparado, en el estado del envío (decisión N2-D3; especificación §1.3, «un
--          corte de control que no cuadró»; contrato 8.7 y 12.4; guía 1.3)
-- =====================================================================================================================

-- 1. El resultado del último corte de control que la nube comparó, en la fila única de cloud_state, para que la
--    pantalla avise «un corte de control que no cuadró» también después de reiniciar el servidor (antes solo quedaba
--    en la bitácora, cloud_checkpoint_mismatch). Es parte del estado propio del trabajo de envío
--    (internal/cloudsync/store.go), como las columnas de la sección «Fase E» de la 0033:
--    - compared_checkpoint_id: el id del corte (el UUID del registro ledger_checkpoint, contrato 12.2), tal como lo
--      devolvió la nube en «checkpoints» de la respuesta 200 de un lote (contrato 8.7);
--    - compared_checkpoint_result: «match» o «mismatch»;
--    - compared_checkpoint_at: cuándo llegó ese resultado (la hora del punto de venta al recibir el 200; no es la hora
--      del corte, taken_at). No es «Última sincronización» (last_accepted_at) ni la hora del último corte armado
--      (last_checkpoint_at, del motor);
--    - compared_checkpoint_epoch: la época del lote que trajo el resultado (data_epoch, contrato 11).
--    Las cuatro van juntas (todas o ninguna). La regla (revisión independiente R-1, decisión del coordinador): un
--    «not_compared» no cambia nada; un «mismatch» reemplaza siempre al resultado guardado; un «match» reemplaza a un
--    «match» o a nada, pero **no a un «mismatch» de la misma época**: los cortes no cubren las mismas tablas (el del
--    historial anterior, el posterior a la carga, el diario), y dentro de una época lo perdido no se vuelve a enviar,
--    así que un «mismatch» no se corrige solo. Lo quita el primer resultado de una época posterior (la que pide soporte
--    con «Empezar de nuevo el envío», o una restauración), y vincular y desconectar, que vacían las cuatro. Solo las
--    escribe el trabajo de envío, en su transacción corta con lock_timeout y sin ningún candado consultivo; ninguna
--    venta las toca.
ALTER TABLE app.cloud_state
    ADD COLUMN compared_checkpoint_id uuid,
    ADD COLUMN compared_checkpoint_result text CHECK (compared_checkpoint_result IN ('match', 'mismatch')),
    ADD COLUMN compared_checkpoint_at timestamptz,
    ADD COLUMN compared_checkpoint_epoch text CHECK (compared_checkpoint_epoch ~ '^[A-Za-z0-9._:-]{1,128}$'),
    ADD CONSTRAINT cloud_state_compared_checkpoint_check CHECK (
        (compared_checkpoint_id IS NULL) = (compared_checkpoint_result IS NULL)
        AND (compared_checkpoint_id IS NULL) = (compared_checkpoint_at IS NULL)
        AND (compared_checkpoint_id IS NULL) = (compared_checkpoint_epoch IS NULL));
COMMENT ON COLUMN app.cloud_state.compared_checkpoint_result IS
    'Resultado del último corte de control que comparó la nube (etapa N2): match o mismatch';
