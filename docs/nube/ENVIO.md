# Envío a ADEL POS Cloud · cómo está hecho

Qué hace AD-EL POS desde la 0.20.0 (esquema 33) para enviar sus datos a ADEL POS Cloud, el servicio donde el dueño
consulta sus reportes en línea: cómo está construido el envío, qué decidió AD-EL POS en lo que el contrato le deja
decidir, cómo se prueba y dónde quedó en el código cada cambio que AD-EL POS propuso al contrato. Es para quien mantenga
AD-EL POS. Lo construyó la etapa N1; la pantalla «Reportes en línea», la prueba contra `cloud.sicrat.com` y el `.pkg`
son de la N2 (servidor 0.21.0), que agregó al envío el último corte de control comparado en el
estado (migración 0034, esquema 34; §7 y §8) y la excepción de la guarda de red para esa prueba
(`ADEL_CLOUD_ALLOW_REMOTE`, §8), y a las rutas la versión del aviso aceptado (`notice_version`, §10). Las decisiones
`N2-…` están en el [avance de la N2](../ETAPA_N2_AVANCE.md); lo que ve el dueño, en su guía
[REPORTES_EN_LINEA.md](../REPORTES_EN_LINEA.md). La etapa N3 (servidor 0.22.0, esquema 35) adoptó el contrato 1.1.0 y
agregó la **conexión automática**: la consulta, la vinculación sin clave, la consulta de fondo y la migración 0035
(§15); sus decisiones `N3-…`, en el [avance de la N3](../ETAPA_N3_AVANCE.md). La etapa N3.1 (servidor 0.22.1, el
mismo esquema 35) adoptó el contrato 1.1.1: el destino de la conexión automática se confirma por el `branch_id` de la
sucursal y no por su nombre (§15); sus decisiones `N31-…`, en el [avance de la N3.1](../ETAPA_N3_1_AVANCE.md).

**Manda el contrato.** Las reglas están en el
[contrato de la nube v1.1.1](../../contracts/nube/v1/CONTRATO_NUBE_ADEL_POS.md), copiado sin cambios de la etiqueta
`v1.1.1` del repositorio de la nube (`contracts/nube/v1/`, con su origen y SHA-256 en `contracts/nube/ORIGEN.md`; la
N1 y la N2 usaron la `v1.0.0`, que la 1.1.0 solo amplía con la conexión automática, y la N3 la `v1.1.0`, que la 1.1.1
solo amplía con el identificador de la sucursal), y en
su [guía de integración](INTEGRACION.md) (también sin cambios). Ninguno de los dos se edita. Este documento solo explica
cómo los aplica AD-EL POS. Las decisiones `N1-…` están en el [avance de la etapa](../ETAPA_N1_AVANCE.md) y la
especificación en [etapas/ETAPA_N1_NUBE_ENVIO.md](../etapas/ETAPA_N1_NUBE_ENVIO.md). Las rutas de la API están en
[API_V1.md](../API_V1.md), sección «"Reportes en línea": vincular, estado del envío y desconectar».

En este documento, «guía» es `docs/nube/INTEGRACION.md` y «contrato» es `CONTRATO_NUBE_ADEL_POS.md`, con sus números de
sección.

---

## 1. Quién hace qué

- **Solo el servidor Go de la computadora principal envía.** Las terminales de escritorio y Android no hablan con la
  nube ni tienen la llave. La pantalla del escritorio (Configuración › Reportes en línea, etapa N2) solo muestra lo que
  responden las rutas `cloud/*` (§10).
- **El envío nunca toca una venta.** Una venta solo inserta renglones en la tabla de salida con sus disparadores, dentro
  de su propia transacción y con los candados que ya tenía. Todo lo demás (leer, armar, firmar, enviar, borrar) lo hace
  un trabajo en segundo plano con su propio pool de conexiones. Si la nube no responde, el restaurante no se entera:
  los lotes esperan en la cola.
- **Ningún error borra un lote: solo un `200`.**

### Las piezas

| Dónde                                                                                       | Qué hace                                                                                                                                                                                                                                                                                                                                                                                                                            |
| ------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `contracts/nube/v1/`, `contracts/nube/ORIGEN.md`, `docs/nube/INTEGRACION.md`                | El contrato, sus esquemas, vectores y referencia en Go, y la guía, copiados sin cambios de la etiqueta `v1.1.0` (etapa N3; antes, `v1.0.0`). Están en `.prettierignore` y `.editorconfig`                                                                                                                                                                                                                                           |
| `backend/internal/cloudsync/contract/`                                                      | `record-types.json` embebido (`recordtypes.go`; la copia la escribe `scripts/sync-metadata.mjs` byte por byte y `--check` la vigila), el serializador único de lista blanca (`serializer.go`, `values.go`), los formatos (`encoding.go`, `decimal.go`), el sobre (`batch.go`), la revisión de un registro como la hace la nube (`check.go`), los mensajes firmados (`messages.go`), la clave (`linkcode.go`) y la hora (`clock.go`) |
| `backend/internal/licensing/cloudsign.go`, `cloudlicense.go`                                | `(*Manager).SignCloud` y `CloudIdentity` (la firma, §8 de este documento); `CloudLicense` (la licencia vigente del gestor) y `OnLicenseAccepted` (el aviso de cada revisión nueva)                                                                                                                                                                                                                                                  |
| `backend/migrations/0033_nube_envio.sql`                                                    | La única migración de la etapa, con una sección por fase (B, C, E y G): la tabla de salida, sus 7 funciones y 97 disparadores en 42 tablas, el estado, la cola de lotes, la historia de las cancelaciones y el permiso `cloud.manage`                                                                                                                                                                                               |
| `backend/migrations/0034_nube_pantalla.sql`                                                 | Etapa N2, sección «Fase A»: las cuatro columnas del último corte de control comparado en `app.cloud_state` (§7), que aceptan vacío, con sus `CHECK` (el resultado, la forma de la época y «las cuatro o ninguna»). Solo agrega                                                                                                                                                                                                      |
| `backend/migrations/0035_nube_conexion_automatica.sql`                                      | Etapa N3, sección «Fase B»: lo que dijo la última consulta de fondo de la conexión automática en `app.cloud_state` (`auto_check_license_sha256`, `auto_check_ready`, `auto_check_at`; §15). Solo agrega                                                                                                                                                                                                                             |
| `backend/internal/operations/cancellation_lines.go`                                         | La fila de la historia de cada cancelación, que escriben `cancellations.go` (`item.cancelled`), `amendments.go` (`item.modified`) y `account_cancellation.go` (`account.cancelled`); `reports/cancellations.go` (`changedPlaceSQL`) toma de ahí la mesa de «Modificaciones de cantidades»                                                                                                                                           |
| `backend/internal/cloudsync/epoch/`                                                         | `Compute` (la época) y `RenewSeed` (una semilla nueva). Pequeño y sin ciclos: lo usan el motor y la importación del historial (`legacyimport/write.go`)                                                                                                                                                                                                                                                                             |
| `backend/internal/cloudsync/engine/`                                                        | El motor: el estado y la época (`state.go`), `live` (`live.go`), la carga inicial (`history.go`) y la cola (`queue.go`). No llama a la red ni firma                                                                                                                                                                                                                                                                                 |
| `backend/internal/cloudsync/records/`                                                       | Los tres registros que arma el punto de venta: `unit_cancellation` (`cancellations.go`), `open_accounts` (`open_accounts.go`), `ledger_checkpoint` (`checkpoint.go`) y cuándo toca cada corte (`schedule.go`). Solo leen con la transacción que reciben                                                                                                                                                                             |
| `backend/internal/cloudsync/client/`                                                        | El cliente HTTP del contrato: salud, desafío, vincular, estado, `PUT /license`, lotes con gzip y desvincular y, desde la N3, la consulta y la vinculación automáticas (`AutoLinkCheck`, `AutoLink`), firmado con `SignCloud`; la dirección por compilación (`address*.go`)                                                                                                                                                          |
| `backend/internal/cloudsync/` (`service.go`, `worker.go`, `react.go`, `store.go`, …)        | El trabajo de envío (ciclo, candado, pool propio), la tabla de respuestas, el estado propio, la entrega de la licencia, vincular, desconectar, la época nueva por soporte, el estado para la pantalla (`view.go`), `cloud-link.json` (`linkfile.go`) y, desde la N3, la conexión automática (`autolink.go`, §15)                                                                                                                    |
| `backend/internal/cloudsync/engineapi/`, `realengine.go`                                    | La interfaz del motor que usa el trabajo (N1-E-D1) y el adaptador del motor real (`cloudsync.NewEngine`)                                                                                                                                                                                                                                                                                                                            |
| `backend/internal/cloudsync/cloudsynctest/`, `cloudtest/`                                   | Solo pruebas: el motor simulado y la nube simulada (en loopback; verifica cada desafío y cada firma). No entran en el binario del servidor                                                                                                                                                                                                                                                                                          |
| `backend/internal/administration/cloud.go`                                                  | Las rutas `cloud/*`. El permiso está en `permissions.go` y `permission_catalog_entries.go`; la clase de la licencia en `licensing/operations.go`; las capacidades `cloud-link-v1` y (N3) `cloud-auto-link-v1` en `httpapi/router.go`                                                                                                                                                                                                |
| `backend/cmd/ad-el-pos-server/cloud.go` (+ `main.go`)                                       | El pool propio, el motor real y el trabajo en `serveHTTP` (en `serve` y en el `host` de macOS y Windows), que se espera al apagar                                                                                                                                                                                                                                                                                                   |
| `desktop/src/pages/cloud/`, `desktop/src/services/cloud.ts`, `desktop/src-tauri/src/api.rs` | La pantalla Configuración › Reportes en línea (etapa N2; la conexión automática y el aviso de la pantalla principal desde la N3): solo lee y muestra lo que responde Go y llama a las rutas; todos sus textos y el aviso con su versión en `services/cloud.ts`; Rust las tiene en su lista cerrada con un plazo de 155 s (§10)                                                                                                      |

### Dónde se guarda

En la base (todo en `app.`, de la migración 0033; ninguna venta escribe en estas tablas salvo la tabla de salida):

- **`cloud_outbox`** (la tabla de salida, 0033 §1): `position` (identidad), `xid xid8 DEFAULT pg_current_xact_id()`,
  `record_type`, `record_id` y `deleted`; índice por `xid`. Sin candado, sin `CHECK` ni llaves foráneas (N1-B-D5): un
  valor que la nube no aceptara se resuelve al enviarlo, nunca haciendo fallar la venta.
- **`cloud_state`** (una fila, 0033 §4 y las secciones C, E y G): la dirección y la vinculación; la **semilla** y la
  última época calculada, con cuándo y por qué empezó; la instantánea anterior de `live` y el recorrido por partes
  (`live_target_snapshot`, `live_target_after`); el avance de la carga inicial; la siguiente secuencia de cada flujo;
  `legacy_batches_complete`; el último corte y la foto de las cuentas abiertas; `last_accepted_at` (la «Última
  sincronización»). La sección «Fase E» agrega el estado propio del trabajo: `last_contact_at`, el último error, la
  espera (`paused_until`, `pause_reason`, `retry_attempts`), las paradas (`stopped_code`, `live_stopped_code`,
  `history_stopped_code`, `streams_stopped_epoch`), el objeto `cloud` y su aviso de hora, `quarantined_records` y la
  entrega de la licencia (`license_delivered_sha256`, `license_rejected_*`). La sección «Fase A» de la 0034 (etapa
  N2, N2-D3) agrega el último corte de control comparado (`compared_checkpoint_id`, `compared_checkpoint_result`:
  `match` o `mismatch`, `compared_checkpoint_at` y `compared_checkpoint_epoch`, la época del lote que lo trajo; los
  cuatro juntos), también del estado propio (§7). La sección «Fase B» de la 0035 (etapa N3, N3-D8) agrega lo que dijo
  la última consulta de fondo de la conexión automática (`auto_check_license_sha256`, `auto_check_ready` y
  `auto_check_at`), con su propia lectura y escritura (§15). Vive en la base a propósito: al restaurar un respaldo vuelve
  el estado de entonces, y la época lo nota.
- **`cloud_batches`** (la cola, 0033 §5 y «Fase C»): cada lote armado con su flujo, secuencia, `batch_id`, época, cuerpo
  exacto sin comprimir, posiciones de sus renglones de salida, número de registros y `complete`. Se reenvía idéntico en
  cada intento hasta su `200`.
- **`cancellation_lines`** (0033 §6): la historia de las cancelaciones (§6 de este documento).

Fuera de la base: **`cloud-link.json`** junto a la configuración (§9). La llave que firma es la de licencias
(`identity/license-key.pem`, [licencias/INTEGRACION.md](../licencias/INTEGRACION.md)); el envío no tiene llaves ni
secretos propios.

---

## 2. La tabla de salida y sus disparadores

Guía 4.2 con el cambio C1. Cada renglón dice **qué registro cambió** (tipo, id con la regla de su tipo y si se borró),
nunca su contenido: el envío lo lee después, en su propia instantánea, con el serializador de lista blanca.

- **Siete funciones**, una por regla de id de `record-types.json` (0033 §2: `cloud_outbox_fixed_id`, `_by_id`,
  `_by_code`, `_by_account_id`, `_by_adjustment_id`, `_by_shift_id` y `_by_item_warehouse`), con el tipo como
  argumento. Solo hacen un `INSERT` con `::text` de la llave (y `:` entre las partes de una llave compuesta): sin
  búsquedas, sin candados, sin formatos, sin `to_jsonb(NEW)` ni SQL dinámico (N1-B-D1).
- **97 disparadores `AFTER … FOR EACH ROW` en 42 tablas** (0033 §3; la lista exacta está en la Fase 0 del avance):
  - **Las 27 de tipos que cambian:** `INSERT` y `DELETE` siempre; `UPDATE` solo si cambió una columna de `columns`,
    con una cláusula `WHEN ((OLD.c1, …) IS DISTINCT FROM (NEW.c1, …))` que PostgreSQL evalúa sin llamar a la función
    (N1-B-D2; no `UPDATE OF`, que no ve lo que cambia un disparador `BEFORE`). Un `UPDATE` de `devices.last_seen_at` o
    uno sin cambios no escribe nada. En `users` y `roles` el `WHEN` deja fuera la identidad reservada de soporte
    (`NOT NEW.support`, `NOT NEW.reserved`; N1-B-D3).
  - **Las 14 de tipos que solo se agregan, sin las once `legacy_*`:** solo `INSERT`.
  - **`restaurant_item_units`** (no es un tipo): un renglón `unit_cancellation` con el id de la unidad cuando pasa a
    `cancelled`, en `UPDATE` y en `INSERT` (N1-B-D4). Así ningún camino de cancelación, actual o futuro, lo olvida.
  - **Ninguno en las once `legacy_*`** que solo se agregan (sugerencia 3). `legacy_import_batches` sí lleva: cambia.
  - `open_accounts` y `ledger_checkpoint` no tienen renglón de salida: los arma el envío.
- **Costo** (Fase B, `TestStageN1TriggerCost`, opcional con `ADEL_N1_TRIGGER_COST=1`): unos 11 renglones de salida por
  venta típica; dentro de PostgreSQL, 3.9 µs por `INSERT`, 5.5 µs por `UPDATE` que viaja y 0.5 µs por `UPDATE` sin
  cambios; la venta completa (~26 ms en esta Mac) no cambió fuera del ruido. Con 2 millones de renglones acumulados, un
  `INSERT` con disparador pasó de 66 a 81 µs de mediana (revisión G3).
- **Las pruebas que lo vigilan** (`internal/database`): `TestCloudOutboxTriggersMatchRecordTypes` compara los
  disparadores de `pg_trigger` (y las columnas de cada tabla) con `record-types.json`;
  `TestCloudAppendOnlyTablesNeverUpdated` y `TestCloudAppendOnlyTablesNeverDeleted` fallan si el código de `backend/` o
  una migración desde la 0033 hace `UPDATE`, `MERGE`, `ON CONFLICT … DO UPDATE`, `DELETE` o `TRUNCATE` sobre una tabla
  que solo se agrega (o `restaurant_item_units`).

---

## 3. `live`: la lectura por diferencia de instantáneas

Guía 4.2 y 4.3; `engine/live.go` (la explicación completa está en su encabezado).

1. Una transacción `REPEATABLE READ READ ONLY` toma su instantánea `S` (`pg_current_snapshot()`) y lee los renglones de
   salida visibles en `S` que no lo eran en la instantánea anterior `P` (`diffSQL`). Cada transacción confirmada se
   vuelve visible en exactamente una de las instantáneas sucesivas: sus renglones salen una vez; una deshecha, nunca.
2. En esa misma transacción comprueba la época (en su instantánea, N1-C-D1), junta los renglones por registro y arma
   cada uno con `contract.ReadByID`. **Versión:** en los tipos que cambian, la posición mayor del registro más 1 (C2;
   `live.go:435`); en los que solo se agregan, 1. Un registro de un tipo que cambia que ya no existe sale
   `deleted: true` sin `data`; la identidad de soporte no sale ni como borrada (`Withheld`). Agrega
   `unit_cancellation`, la foto de las cuentas abiertas si cambió su huella y, al final, el corte que toque (§7).
3. **En otra transacción** guarda juntos los lotes y `S` como la nueva instantánea anterior, solo si el estado sigue
   como se leyó: época, instantánea anterior, secuencia y recorrido (N1-C-D2). Si cambió (vincular, desvincular, otra
   época, otro proceso), lo armado se descarta y el ciclo siguiente vuelve a leer. Las posiciones que no dieron
   registro van en el último lote o se borran al guardar (N1-C-D9).
4. Con el `200` de un lote, `Engine.Accepted` borra el lote y **solo sus** renglones de salida (C14; `queue.go`).

Con lotes `live` pendientes no se lee otra diferencia: nunca hay dos lecturas sin enviar.

**Por partes, con tope (N1-GF1-D1, hallazgo H1 de la revisión).** Un armado nunca arma más de 20 000 renglones de
salida ni más de 8 MiB de registros, leídos de 1000 en 1000 (`engine.go`: `liveRowsPerBuild`, `liveBytesPerBuild`,
`liveStepRows`). Si la diferencia `D` entre `P` y `S` es mayor (después de una pausa larga: la nube caída, la función
`cloud` sin pagar, la firma negada), el armado arma sus primeros renglones por posición y guarda `S` en
`live_target_snapshot` y la última posición en `live_target_after` (0033, sección «Fase G»), sin cambiar `P`. Los
armados siguientes, cada uno en su propia instantánea y solo cuando la parte anterior recibió todos sus `200`, siguen
con el resto de `D`; al terminar, `P` pasa a ser `S`. Cada renglón de `D` está en exactamente una parte; la versión
sigue creciendo por registro (un contenido leído después de `S` llega otra vez en la diferencia siguiente con una
versión mayor); **ningún corte sale a media recorrida** (contrato 12.3). La cola `live` queda con a lo más un armado, y
el trabajo arma la parte siguiente en el mismo ciclo (`State.LiveBacklog`). Medido: 300 000 registros acumulados
pasaron de un pico de 1.19 GiB de memoria a 64 MiB (600 000: 63.5 MiB).

**Una transacción larga solo retrasa sus propios renglones.** `State.Transactions` da el inicio de la transacción
abierta más vieja que ya escribió (`pg_stat_activity`); si pasa de 10 minutos, el estado lo dice (`delayed`,
`delayed_since`).

---

## 4. La carga inicial por llave (`history`)

Guía 5 con el cambio C4 y la regla de la respuesta a la candidata 2 (sugerencia 1); `engine/history.go`.

- **`S0`** lo fija `startEpoch` (`state.go`) en una transacción `REPEATABLE READ` que, en esa misma transacción, borra lo
  que `S0` ve de la tabla de salida, descarta la cola, guarda `S0` como instantánea anterior de `live`, pone las dos
  secuencias en 1 y reinicia el avance (sugerencia 4). Lo confirmado antes de `S0` lo trae la carga; lo de después,
  `live`.
- **Un lote por transacción corta** `REPEATABLE READ READ ONLY`, armado justo antes de enviarse, y nunca más de un lote
  `history` en la base: el siguiente se arma cuando el anterior recibió su `200` (N1-C-D5). El lote y la posición nueva
  (`history_table`, `history_after`) se guardan juntos.
- **Todo por su llave, nunca por `ctid`** (N1-C-D3): las 27 tablas que cambian por su llave primaria (las compuestas
  `inventory_stock` e `inventory_stock_levels` comparadas como fila), y las que solo se agregan también (los dos libros
  de ventas por `sequence`). Un renglón que existía en `S0` se lee exactamente una vez aunque cambie de página.
- **Orden de las fuentes** (`historySources`, N1-C-D6): los tipos que copian una tabla en el orden del contrato (sin los
  de una fila ni las once `legacy_*`), `unit_cancellation`, las once `legacy_*` y al final `establishment`,
  `inventory_settings` y `payment_settings`, que siempre tienen fila: el último lote nunca queda vacío.
- **Versión 1** en todo; **`complete: true`** solo en el último lote. Hasta 4999 registros de datos y 4 MiB sin
  comprimir por lote (N1-C-D4), con 16 KiB reservados para el corte del historial anterior, que va al final del último.
- **El historial anterior** (N1-C-D7): si todos los lotes de `legacy_import_batches` están en `legacy_batches_complete`,
  las once tablas se saltan sin leerse; si no, se omiten fila por fila las de los lotes completos.
  `legacy_import_batches` viaja siempre. La lista se consulta con `GET /status` antes de la carga de cada época
  (`worker.go`, `ensureLegacyList`; N1-GF1-D3).
- **El avance para la pantalla:** `total_records` se calcula una vez por carga (conteo exacto, salvo tablas de más de
  200 000 renglones según las estadísticas; N1-C-D8); el porcentaje lo calcula Go.
- **Los tipos leídos en más de una transacción** quedan en `history_multi_page`: su conteo va en el corte posterior a la
  carga (regla 5 de la candidata 2).
- **`payload_too_large`** (en los dos flujos): `Engine.Split` (`queue.go`) divide el lote en dos con `batch_id`
  nuevos, la secuencia del lote y la siguiente, y vuelve a codificar los pendientes posteriores de uno en uno con su
  secuencia + 1 y el mismo `batch_id` (nunca salieron). El segundo se queda con `complete` y con el corte. Un lote de un
  solo registro no se divide: es un error del programa en su flujo.

---

## 5. La época, la semilla y la importación del historial

Guía 6 con los cambios C5 y C6; `cloudsync/epoch/epoch.go` y `engine/state.go`.

- **La época** es `md5(semilla ‖ ':' ‖ OID de la base ‖ ':' ‖ system_identifier)` con forma de UUID, con la semilla
  propia de `cloud_state.seed`. **Nunca toca `catalog_epoch`**: cambiarla obligaría a todas las terminales a descargar
  el catálogo otra vez.
  - Restaurar un respaldo (otro OID) o reinstalar PostgreSQL (otro `system_identifier`) la cambia sola.
  - Restaurar la carpeta de datos completa **no** la cambia: la nube responde `sequence_conflict` y la salida, si
    soporte lo indica, es `POST cloud/new-epoch`.
- **Se comprueba** al arrancar y antes de armar lotes (`CheckEpoch`), y además en la instantánea de cada armado
  (N1-C-D1). Si cambió, `startEpoch` hace todo en una transacción: descarta los lotes pendientes, secuencias a 1, `S0`,
  borra lo que `S0` ve y reinicia la carga inicial. El motivo queda en `epoch_reason`: `link` (la primera de una
  vinculación), `epoch_changed` (restauración, PostgreSQL nuevo o la semilla que cambió la importación), `sequence_gap`,
  `support_request` (`POST cloud/new-epoch`) o `relink_same_epoch`.
- **Época nueva a propósito = semilla nueva** (`epoch.RenewSeed`):
  - **En la importación del historial**, en su misma transacción, esté o no vinculada (sugerencia 5;
    `legacyimport/write.go:276`), **antes** de `takeOperationLocks` (N1-C-D12): mientras espera la fila del estado, la
    importación todavía no tiene 7820148305/04/08.
  - **`sequence_gap`** sin los lotes que faltan (`react.go`, N1-E-D8): la cola siempre envía primero el pendiente más
    antiguo, así que si la nube espera uno anterior, ya no está.
  - **Por indicación de soporte** (`POST cloud/new-epoch`, `Service.NewEpoch`; N1-X-D2 y N1-X-D3): quita las paradas
    del flujo, `epoch_superseded` y las del programa; no llama a la red ni toma candados.
  - **Al vincular otra vez el mismo par** (N1-GF1-D2, riesgo R1 de la revisión): si la nube devuelve en `data.epoch` la
    época de la base (contrato 5.5), `Engine.Link` pone la semilla nueva en la misma transacción que empieza la época de
    la vinculación (`relink_same_epoch`, contrato 5.7). Nunca queda la base con la época de la nube y las secuencias
    en 1.
- **Sin vinculación**, `CheckEpoch` solo guarda la época calculada. **Desvincular** borra la vinculación, la cola y la
  tabla de salida y reinicia el avance, pero conserva la dirección y la época (N1-C-D13).

---

## 6. La historia de las cancelaciones y los tres registros propios

### La historia de las cancelaciones (sugerencia 6, corrección 1)

`app.cancellation_lines` (0033 §6), una fila por **(evento, versión)**: `event_id`, `version_id` (en `item.modified`,
la versión **anterior**), `item_id`, `account_id`, `quantity_before` (las unidades activas **de esa versión** antes del
cambio), `unit_ids` y la mesa y la unión con sus nombres de ese momento (`table_*`, `table_union_*`, sin llave).

- La escriben los tres caminos que cancelan unidades, **en su misma transacción** (que ya tiene 7820148305), con un solo
  `INSERT` después del evento (`operations/cancellation_lines.go`): `item.cancelled` (`cancellations.go`),
  `item.modified` solo si retiró unidades (`amendments.go`) y `account.cancelled`, una fila por versión de
  `before.lines` (`account_cancellation.go`). Ningún candado nuevo.
- Una unidad llega a su fila por `version_id` y su id en `unit_ids` (una unidad cancelada no vuelve a cambiar).
- **«Modificaciones de cantidades»** toma de ahí la mesa y la unión (`reports/cancellations.go`, `changedPlaceSQL`), para
  que el punto de venta y la nube digan lo mismo; las cantidades siguen con la receta de siempre, que coincide con
  `quantity_before` (N1-B-D7). Sin fila (una cancelación anterior a la etapa), la receta de siempre.

### `unit_cancellation` (contrato 10.1; `records/cancellations.go`)

Uno por unidad cancelada, con los 28 campos del contrato. Producto, código, variante y categoría con la receta del libro
de ventas (`payments/recognition.go`); `event_id`, `quantity_before`, la mesa y la unión de `cancellation_lines`. Sin
fila, la receta de «Modificaciones de cantidades» (guía 12.1): el último evento de la cuenta que nombra la unidad, la
mesa actual de la cuenta y la unión de la hora del evento (`tableunions.UnionIDAtSQL`, N1-D-D2). Una unidad sin evento
viaja con esos campos en `null` y la nube la pone en cuarentena: es la señal del defecto (N1-D-D3). Llega por `live` con
el renglón de la unidad y, en la carga inicial, por su propia fuente.

### `open_accounts` (contrato 10.2; `records/open_accounts.go`)

La foto de «En curso»: `total`, `paid`, `balance` y unidades con `payments.AccountStandingSQL`, sin recalcular;
«Reabierta» y «Pagada sin entregar» con las reglas de `reports/sales_progress.go`, copiadas y comparadas en la prueba
(N1-D-D4). Viaja en un armado `live` solo si cambió su huella (SHA-256 de `data` con `taken_at` fijo; N1-D-D8). Su
versión es un contador propio que nunca baja (`open_accounts_version`, N1-C-D10); al empezar una época se borra la
huella para que la primera foto salga siempre.

### `ledger_checkpoint` (contrato 12; `records/checkpoint.go`)

Las cuatro tablas de dinero con sus sumas exactas (`sales_recognitions` `net` y `tax` con `max_sequence`, `payments`
`amount` y `tip`, `payment_refunds` `amount`, `cash_movements` `net_amount`) más el conteo de los tipos que pida el
motor, siempre contando solo lo que viaja (sin la identidad de soporte; las `legacy_*` del lote vigente; N1-D-D5). El
del historial anterior lleva el `batch_id` del lote vigente (N1-D-D6). Se calcula **sin candado, en la misma instantánea
del armado en que viaja**, y es el último registro del último lote de esa instantánea (C3).

---

## 7. Los cortes

Cambio C3; `records/schedule.go` y `engine/live.go` (N1-C-D11, N1-D-D7).

- **Uno al día:** en el primer ciclo después de la hora de inicio del día comercial (`businessday`, en la zona del
  restaurante) más un retraso fijo por instalación de 0 a 119 minutos (`DailyOffset`: los primeros 4 bytes del
  SHA-256 del `server_id` módulo 120, la fórmula del simulador de la nube). Toca si el último corte de cualquier clase
  es anterior al momento diario más reciente que ya pasó.
- **Uno al terminar la carga inicial:** queda pendiente con el `200` del lote `complete: true` y sale en el siguiente
  armado `live`, con el conteo de los tipos leídos en más de una transacción.
- **Uno al arrancar** si el último tiene más de 24 horas (`StartupCheckpointDue`).
- **Ninguno** mientras la carga no termina, ninguno a media recorrida de una diferencia grande y a lo más uno por
  armado.

**El resultado** (contrato 8.7 y 12.4; etapa N2, N2-D3, con las correcciones R-1 y R-2 de su revisión). La respuesta
`200` de cada lote trae en `checkpoints` el resultado de los cortes que llevaba. El trabajo de envío (`worker.go`,
`noteCheckpoints`) guarda en su estado propio el corte comparado que importa, con su `id`, la hora en que llegó el
resultado (no la del corte) y la época del lote. Recorre la lista en su orden:

- `not_compared` no cambia nada;
- un **`mismatch` reemplaza siempre** al resultado guardado;
- un **`match` reemplaza a un `match` o a nada, pero no a un `mismatch` de la misma época.** Los cortes no cubren las
  mismas tablas: el del historial anterior (al final del último lote `history`) lleva las tablas `legacy_*`, el
  posterior a la carga (por `live`, en el mismo ciclo) las de dinero y el conteo de las leídas en varias partes, y el
  diario y el de arranque solo las de dinero. Un `match` de otro corte no prueba que lo que no cuadró se arregló, y
  dentro de una época lo perdido no se vuelve a enviar: un `mismatch` no se corrige solo. Lo quita **el primer
  resultado de una época posterior** (la que pide soporte con «Empezar de nuevo el envío», o una restauración), o
  vincular y desconectar, que vacían el estado. Una época nueva sin resultados todavía lo conserva.

El mismo corte con el mismo resultado en la misma época (un lote repetido) conserva su hora; un `id` que no es un UUID
en minúsculas o un resultado desconocido no se guardan y quedan en la bitácora (`cloud_checkpoint_id_invalid`,
`cloud_checkpoint_result_unknown`), y un `match` que no quitó un `mismatch` deja `cloud_checkpoint_mismatch_kept`. **Si
el corte cambió, el estado se guarda enseguida**, antes de `Engine.Accepted` (que saca el lote de la cola): una vez fuera
de la cola, la nube no vuelve a mandar ese resultado, así que ni un fallo del guardado del final del ciclo ni una caída
pierden un `mismatch`; si `Accepted` falla, el lote se reenvía y la nube responde lo que ya comparó, que no cambia nada.
Es la misma transacción corta de `store.Save`, con `lock_timeout` y sin candado consultivo, unas pocas veces al día; si
falla, queda en la bitácora y el guardado del final del ciclo lo vuelve a intentar. Con un `mismatch` el envío sigue
igual (lo registra, `cloud_checkpoint_mismatch`, y soporte ve la alerta `control_mismatch` en la nube); la pantalla lo
lee en `checkpoint` de `GET cloud/status` y avisa «Avisa a soporte».

**La consecuencia aceptada** (revisión N2, R-6): dentro de una época, un `mismatch` también puede dejar de serlo (una
cuarentena que se resuelve con una versión válida del mismo registro, contrato 8.6, o un renglón que vuelve a viajar al
cambiar otra vez), y los cortes siguientes cuadran; aun así el aviso se queda hasta una época posterior o hasta
desconectar. La salida de soporte es «Empezar de nuevo el envío» (`POST cloud/new-epoch`), que vuelve a subir todo. La
guía del dueño lo dice ([REPORTES_EN_LINEA.md](../REPORTES_EN_LINEA.md), «Un corte de control que no cuadró»). Afinarlo
(que un `match` quite un `mismatch` del mismo tipo de corte) exigiría guardar el tipo, que hoy solo conoce el motor.

---

## 8. El trabajo de envío

Especificación §7; guía 2, 7, 8 y 9; `cloudsync/service.go`, `worker.go` y `react.go`.

### Dónde corre

- `serveHTTP` (`cmd/ad-el-pos-server/main.go` y `cloud.go`) abre **su propio pool de dos conexiones**
  (`cloudsync.OpenPool`, copia la configuración del pool de las peticiones, como el de la licencia desde L2-D18), crea el
  motor real sobre él y arranca `Service.Run` con el contexto de los trabajadores; al apagar lo espera y después cierra
  el pool. Una conexión la ocupa el candado del ciclo y el motor usa una a la vez: dos bastan.
- **Cada 5 minutos** (`DefaultInterval`), y sin esperar mientras haya lotes pendientes. `Wake` lo despierta antes (una
  licencia nueva, vincular, desconectar, la época nueva). Un ciclo deja de empezar envíos a los 30 s (`cycleBudget`) y,
  con trabajo pendiente, el siguiente empieza enseguida: vincular o desconectar nunca esperan una carga larga.

### Los candados

- **7820148312 (N1-D1)** es el único candado del envío: `pg_try_advisory_lock` **de sesión**, **solo** y **sin
  esperar**, en una conexión del pool propio que se retiene todo el ciclo (`store.go`, `pgLocker`). Ocupado, ese ciclo
  no envía: dos servidores que compartan la base nunca envían a la vez (usarían las mismas secuencias). Si
  `pg_advisory_unlock` falla, la conexión se cierra en lugar de volver al pool. Nadie más lo pide, ninguna venta lo toca
  y nunca se combina con otro.
- **El envío no toma ninguno de los candados de la operación** (7820148301–7820148311). El motor lee en `REPEATABLE READ
READ ONLY` y escribe solo `app.cloud_*` en transacciones cortas con `lock_timeout` de 5 s, sin ningún candado
  consultivo tomado (N1-E-D13; el ciclo tiene 7820148312, pero en otra conexión). Lo único que el envío espera es la
  fila de `cloud_state`. Fuera del envío, solo la importación del historial la escribe (la semilla), con su propio
  7820148310 y **antes** de 7820148305 → 7820148304 → 7820148308: nunca hay un ciclo de espera con una venta.
- **Dentro del proceso**, un turno (un canal) deja una sola cosa a la vez sobre el estado local: un ciclo, vincular,
  desconectar o la época nueva (N1-E-D2). No es un candado de la base.

### Un ciclo

1. El turno y 7820148312.
2. Sin vinculación: recuperarla con `cloud-link.json` (§9) o vaciar la tabla de salida con `DELETE`, nunca `TRUNCATE`
   (`Engine.PurgeUnlinked`, sugerencia 2).
3. Si dejó de enviar, la firma se niega o hay una espera vigente, no envía (durante la pausa de una hora, la licencia
   nueva se entrega igual).
4. La época (`CheckEpoch`); la primera vez después de arrancar, `GET /status` (la revisión de la licencia que tiene la
   nube y la lista de lotes completos).
5. La licencia vigente si la nube no la tiene (`PUT /license`).
6. **`live` primero**, de uno en uno; cuando `live` está al día, el siguiente lote de la carga inicial, y otra vez
   `live`. Cada intento pide su propio desafío, firma y comprime con gzip.

### La tabla de respuestas (`react.go`, contrato 7.2, guía 9)

| Qué hace                                 | Códigos                                                                                                                                                                                                                                                          |
| ---------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Espera lo que diga `Retry-After`         | `rate_limited` (60 s si no vino), sin subir la espera creciente                                                                                                                                                                                                  |
| Espera creciente, 30 s → 30 min          | `internal_error`, `unavailable`, 5xx sin la forma del contrato, sin red, plazo agotado, TLS, un `200` ilegible, `challenge_invalid` después de su reintento; o `Retry-After` si es mayor                                                                         |
| Pausa de una hora                        | `cloud_inactive` y `account_suspended`; la licencia nueva se entrega en cuanto llega y, si la nube responde `cloud.active`, la pausa de `cloud_inactive` se quita                                                                                                |
| Corrige y sigue                          | `sequence_gap` (época nueva), `payload_too_large` (`Split`)                                                                                                                                                                                                      |
| Detiene ese flujo («Contacta a soporte») | `sequence_conflict`, `batch_id_conflict`: `live_stopped_code` o `history_stopped_code` hasta una época nueva (`streams_stopped_epoch`); el otro flujo sigue                                                                                                      |
| Deja de enviar                           | `epoch_superseded` («Contacta a soporte»), `installation_not_linked`, `installation_unlinked` («Esta sucursal ya no está conectada»): `stopped_code` hasta vincular otra vez o desconectar; `epoch_superseded` también se quita con la época nueva por soporte   |
| Error del programa, sin reintento        | `invalid_request`, `invalid_batch` (ese flujo), `unsupported_media_type`, `method_not_allowed`, `not_found`, `signature_invalid`, una respuesta sin la forma del contrato que no es 5xx ni 413: solo en la memoria del proceso; al reiniciar se intenta otra vez |
| Firma negada                             | Pausa; el estado lo dice en `identity` (copiada, sin huella, sin identidad) o en `last_error` (`identity_changed`, `signature_failed`)                                                                                                                           |

Un código desconocido con `retryable` va a la espera creciente; sin él, como error del programa. Un `200` reinicia la
espera. El trabajo despierta al menos cada 5 minutos aunque la espera sea mayor (N1-E-D10).

Con cada `200` de un lote, la bitácora lleva la línea `cloud_batch_accepted` con el flujo, la secuencia, los registros,
`duplicate`, `applied` y, desde la N2, **siempre** `quarantined` y `excluded_columns_dropped` (también en cero, para
revisarlos lote por lote en la prueba contra la nube real); con algo en cuarentena o columnas descartadas, además
`cloud_batch_records_rejected` (un error del programa). El resultado de los cortes va al estado (§7).

### La firma y el cliente

- **`(*Manager).SignCloud`** (`licensing/cloudsign.go`; C15, N1-A-D1, N1-GF2-D1) pide la llave a `signingIdentity()`,
  que se niega sin identidad, con la instalación copiada o sin la huella comprobada (también antes de `Load`); solo firma
  si el primer renglón es exactamente `ADELPOS-CLOUD-V1-LINK` (10 renglones) o `ADELPOS-CLOUD-V1-REQ` (12) y, desde la
  etapa N3 (contrato 1.1.0), `ADELPOS-CLOUD-V1-AUTOLINK-CHECK` o `ADELPOS-CLOUD-V1-AUTOLINK` (9 renglones, el par en el
  6 y el 7), comparados completos, sin salto final; exige que el par dentro del mensaje sea el de la identidad que firma
  (`ErrCloudPairMismatch`); y devuelve la firma con ese par. La llave privada nunca sale de `licensing`, que no importa `cloudsync` (N1-A-D2).
- **El cliente** (`cloudsync/client/client.go`; N1-E-D12): gzip siempre en los lotes, firmado tal como viaja; un lote de
  más de 32 MiB sin comprimir o de más de 4 MiB comprimido no se envía (`payload_too_large` local, y se divide); 75 s
  por petición; sin proxy ni redirecciones; TLS verificado. En `test_mode` solo habla con loopback, también al conectar
  (`remote_not_allowed`): **ninguna prueba llega a `cloud.sicrat.com`**. Nunca registra una licencia, una clave ni un
  cuerpo.
- **`ADEL_CLOUD_ALLOW_REMOTE=1`** (etapa N2, N2-D4; como `ADEL_LICENSE_ALLOW_REMOTE`, L1-D18): solo con `test_mode` y el
  valor exacto `1`, el servidor deja que el cliente hable con una dirección que no es de loopback
  (`cmd/ad-el-pos-server/cloud.go`, `cloudRemoteAllowed` → `cloudsync.Options.AllowRemote` →
  `client.Options.AllowRemote`, que quita las dos guardas: la de la dirección en `New` y el control de la conexión,
  `loopbackOnly`) y lo dice la bitácora al arrancar (`cloud_remote_allowed_in_test_mode`). Es para la prueba a mano de la
  N2 contra `https://cloud.sicrat.com` desde una instancia de desarrollo en `test_mode`. Sin `test_mode` la variable no
  hace nada (no hay guarda que quitar). Lo demás no cambia: `https` verificado (`http` solo de loopback), sin proxy ni
  redirecciones. Ninguna prueba automática la usa (`TestNoAutomatedTestEnablesTheRealCloud`, §11):
  `scripts/nube-local-e2e.py`, `scripts/browser-tests.py`, `scripts/windows/dev.mjs` y el arnés de Go del `host`
  (`host_unix_integration_test.go`) la quitan del entorno, junto con la de la licencia. Y aunque una prueba de Go la
  pusiera, **dentro de una prueba de Go** (`testing.Testing()`, revisión N2, R-5) `client.New` con `AllowRemote` solo
  acepta loopback o `0.0.0.0` (la nube simulada con `AnyAddress`), en la dirección y en la conexión: ni la dirección de
  la compilación ni ninguna otra llegan a una nube real. Un servidor de verdad (`serve`, el servicio) no es una prueba
  de Go, así que la Fase D la usa igual.

### La entrega de la licencia (guía 10, C15, N1-E-D3)

- **Encolada sin escribir nada dentro de la aceptación:** `OnLicenseAccepted` (llamado desde `Accept`, en línea o con
  archivo, después de guardar) solo despierta al trabajo (`Service.Wake`, que nunca bloquea). Desde la N3, antes de ese,
  otro oyente solo enciende la bandera de la consulta de fondo de la conexión automática (§15): primero la bandera y
  después despertar, para que el ciclo despertado ya la vea. Cada ciclo compara el SHA-256 de la licencia vigente del
  gestor (`CloudLicense`, el JWS de `estado.json`, **nunca `vigente.lic`**) con `license_delivered_sha256` y, si es
  otra, `PUT /license`.
- **Al arrancar**, `GET /status`: si la nube tiene una revisión menor, ninguna o de otro `license_id`, se entrega otra
  vez.
- **Con `license_rejected`** se guardan su SHA-256 y su motivo, esa no se reintenta y la licencia del restaurante no
  cambia.

---

## 9. La dirección por compilación y `cloud-link.json`

- **La dirección por omisión es de la compilación** (`client/address_development.go` y `address_production.go`, con las
  mismas etiquetas que `licensing/trust_*.go`): `https://cloud.sicrat.com` (hoy el entorno `test`) en la de desarrollo,
  que es la que generan hoy el `.pkg` y el instalador de Windows; **vacía** en la de producción hasta que exista esa
  nube (vincular pide escribirla). La que se guarda termina en `/api/v1` (`NormalizeBaseURL`) y, desde la revisión de la
  N3 (R-2), sin el puerto normal (`:443` con `https`, `:80` con `http`); una guardada antes con el puerto firma el mismo
  host. Siempre `https`; `http` solo en loopback y solo en la compilación de desarrollo (la nube local de pruebas).
- **Antes de vincular, `GET /api/health`** (C10): si el entorno de la nube no es el de la licencia, «Esta dirección es de
  otro entorno» sin presentar la clave (`cloudsync/operations.go`, `Link`).
- **`cloud-link.json`** (`cloudsync/linkfile.go`; respuesta a la candidata 1, §3.12.6; N1-E-D11): junto a la
  configuración (la carpeta de datos del servicio; `.local` en desarrollo), 0600, con `cloud_url`, `link_id` y
  `server_id`, nunca la clave ni la licencia. Se escribe **antes** de guardar la vinculación en la base, se mantiene
  igual a la base en cada ciclo y se borra al desconectar o cuando la nube dice que el par ya no está vinculado. Sirve
  para un caso: **restaurar un respaldo anterior a la vinculación**. Sin vinculación en la base y con el archivo de este
  mismo `server_id`, el ciclo llama a `GET /status`: con `200` adopta la vinculación sin otra clave (época nueva y carga
  completa, la licencia se entrega otra vez), **solo si es la misma del archivo** (el mismo `link_id`; etapa N3.1,
  revisión R-1): si la nube tiene a este par en otra vinculación, no la adopta y borra el archivo, y la consulta de la
  conexión automática dice `already_linked` con su destino; con `installation_not_linked`/`unlinked` lo borra; uno de
  otra identidad se borra sin llamar a la nube. **Recupera sin pedir el aviso a propósito** (revisión R-6 de la N3): solo vuelve a una
  vinculación que este mismo par tiene en la nube y que ya se aceptó (el archivo lo escribe `completeLink` después de un
  `200` con la clave o con la conexión automática), y nunca llama a `POST /links/auto`. **No audita**: es el trabajo del
  envío, que solo escribe `app.cloud_*` (regla de la N1); queda en la bitácora del servidor (`cloud_link_recovered`, con
  el `link_id`). Con la N3 conviven dos salidas para restaurar un respaldo anterior a la vinculación: con el archivo,
  esta recuperación en silencio; sin él, la consulta dice `already_linked` y «Recuperar la conexión» pide el aviso
  (§15).
- **Etapa N3 (N3-D14):** con `test_mode`, `ADEL_TEST_CLOUD_ADDRESS` (solo loopback) reemplaza a la dirección de la
  compilación como dirección por omisión: la de `default_address`, la de la consulta de fondo y la de una vinculación
  sin dirección (§15). Sin `test_mode` no hace nada.

---

## 10. Las rutas `cloud/*`, el permiso y la capacidad

El detalle (cuerpos, respuestas, códigos y auditoría) está en [API_V1.md](../API_V1.md); `administration/cloud.go`.

- **`GET cloud/status`**, **`POST cloud/link`**, **`POST cloud/unlink`** y **`POST cloud/new-epoch`**. Dentro de la
  transacción de la petición solo se valida; la red y lo local van en `completeDeferred`, ya confirmada, y la auditoría
  (`cloud.linked`, `cloud.unlinked`, `cloud.new_epoch` y sus `*_failed`) en una transacción corta aparte, nunca con la
  clave. Ninguna toma un candado consultivo ni pide 7820148312, y su transacción no escribe `app.cloud_state`.
- **El permiso `cloud.manage`** («Administrar Reportes en línea», N1-E-D4): solo el rol Administrador de fábrica (0033,
  sección «Fase E», y el asistente), en «Terminales y sistema». Lo piden las cuatro rutas, también el estado.
- **El estado consulta la nube con moderación** (`cloudsync/remotestatus.go`, N1-Y-D1): cada `GET /api/v1/status` gasta
  un desafío del mismo límite que los lotes (contrato 16.2), así que `GET cloud/status` reutiliza la respuesta 30 s (un
  error, 10 s o su `Retry-After` hasta un minuto), en la memoria del proceso y por vinculación y época, con su hora en
  `remote_checked_at`. Una sola consulta a la vez: las llamadas que llegan mientras tanto esperan la misma. Vincular,
  desconectar y la época nueva la olvidan. Lo local se lee siempre, y `cloud` y `clock` son los de la respuesta más
  reciente (la del trabajo o la de la consulta). La pantalla de la N2 lo pide al abrirse, cada 30 s mientras está abierta
  y con «Actualizar» (N2-D6).
- **El aviso aceptado** (etapa N2, N2-D2): `POST cloud/link` exige `notice_accepted: true` y `notice_version` (la versión
  del texto que mostró la pantalla, `^[A-Za-z0-9._-]{1,32}$`; hoy `"1"`, en `desktop/src/services/cloud.ts`, donde una
  prueba fija cada versión con su texto); sin cualquiera de los dos, `CLOUD_NOTICE_REQUIRED` antes de la red. La versión
  va en los detalles de `cloud.linked` y `cloud.link_failed`; quién y cuándo son el actor y la hora de la fila.
- **El plazo del escritorio** (etapa N2, N2-D5): Rust lleva las cuatro rutas en su lista cerrada (`cloud_status`,
  `cloud_link`, `cloud_unlink` y `cloud_new_epoch` de `api.rs`, sin identificador ni consulta) con
  `CLOUD_TIMEOUT_SECONDS = 155` (`cloud_online`), un poco más que los 150 s de Go, para que la respuesta de Go llegue
  siempre antes; con los 12 s de siempre, un estado que espera a la nube terminaría como «Sin conexión con el servidor».
  El puente de Playwright (`desktop/e2e/native-driver.ts`) usa los mismos 155 s para `cloud/`.
- **La clase en la tabla de la licencia** (`licensing/operations.go`): el estado es una lectura (F6); vincular,
  desconectar y la época nueva son administración (F7). Desde la N3, la consulta de la conexión automática
  (`POST cloud/auto-check`) también es una lectura y vincular sin clave, administración. El envío en segundo plano no
  pasa por la puerta ni ocupa cupo.
- **La capacidad `cloud-link-v1`** en `GET version` (N1-E-D5). Las rutas son del escritorio: no van en `openapi.json`.
- **Etapa N3: la conexión automática** (§15), con el mismo permiso y la capacidad `cloud-auto-link-v1`:
  `GET cloud/auto-check` (lo guardado; nunca llama a la nube), `POST cloud/auto-check` (la consulta, una a la vez y
  reutilizada; no se audita y, como el estado, es una lectura en la tabla de la licencia), `POST cloud/auto-link`
  (vincular sin clave; exige el aviso aceptado y su versión antes de todo) y `elsewhere` en `POST cloud/unlink`. Rust:
  `cloud_auto_status` (12 s), `cloud_auto_check` y `cloud_auto_link` (155 s). `cloud/link` audita además
  `method: "link_code"` y el aviso de la clave es la versión 2 (`notice_version` `"2"`; `cloud/link` sigue aceptando
  `"1"`, la del escritorio 0.21.0, y `cloud/auto-link` solo `"2"`). Vincular (con clave o sin ella), desconectar y
  desconectar la otra vinculación van **de una en una** (revisión R-7: `acquireLinking`, un turno en memoria que se toma
  siempre antes del turno del ciclo; ni el ciclo ni las ventas lo esperan). Con `CLOUD_LOCAL_SAVE_FAILED`,
  `cloud.link_failed` lleva `local_saved: false`, `link_id` y los nombres (R-8).
- **La firma negada** responde los códigos de la licencia si es por la identidad (`LICENSE_INSTALLATION_COPIED`,
  `IDENTITY_UNAVAILABLE`), y `CLOUD_IDENTITY_CHANGED` (409) o `CLOUD_SIGNATURE_FAILED` (500) si no (N1-GF2-D2).

---

## 11. Cómo se prueba

Todas las pruebas de integración llevan `//go:build integration` y leen `ADEL_TEST_DATABASE_URL`. Los cuatro paquetes
nuevos están en la tupla `packages` de `scripts/database.py` y en la lista de `scripts/windows/dev.mjs`. Con una base
desechable por paquete: **un paquete por invocación** (dos en la misma base se borran el esquema uno al otro).
**Ninguna prueba llama a `cloud.sicrat.com`** ni a `licensing.sicrat.com`: la nube es la simulada, en loopback.

| Paquete o prueba                                            | Qué comprueba                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| ----------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `internal/cloudsync/contract` (sin base y con base)         | Los vectores del contrato byte por byte (clave, firmas de vinculación y de petición, negativos, decimales, sobres, los 100 `record_cases`, la hora); la lista blanca (claves de `data` = `columns`); `columns` + `excluded` = las columnas reales de cada tabla, con su tipo; las llaves de `ReadPage`                                                                                                                                                                                                                                                                                                        |
| `internal/licensing` (`cloudsign_test.go`)                  | `SignCloud` con los vectores; rechazos (otros mensajes, par de otra instalación, copiada, sin huella, antes de `Load`); con `SwitchInstallation`                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
| `internal/database`                                         | `TestStageN1Upgrade` (de 32 a 33, cada sección de la 0033); `TestStageN2Upgrade` (de 33 a 34: solo las cuatro columnas del corte comparado, con su época, vacías y con sus restricciones, con una sucursal vinculada); `TestCloudOutboxTriggersMatchRecordTypes` y `TestCloudOutboxTriggerBehavior`; las guardas de las tablas que solo se agregan (sin base)                                                                                                                                                                                                                                                 |
| `internal/operations`                                       | `TestStageN1CancellationHistory` (los tres caminos); `TestStageN1TriggerCost` (opcional, `ADEL_N1_TRIGGER_COST=1`)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| `internal/cloudsync/engine`                                 | Exactitud con escritores concurrentes (nada se pierde ni se repite), la carga mientras se opera, los cortes cuadran, el `ctid` contra la llave en `devices`, la época al restaurar con `pg_dump`/`pg_restore`, el recorrido por partes con reinicios y `200` perdidos, que el motor no toma candados; la medición de memoria (opcional, `ADEL_N1_PAUSE_RECORDS`, `ADEL_N1_PAUSE_PAD`)                                                                                                                                                                                                                         |
| `internal/cloudsync/records`                                | `unit_cancellation` contra «Modificaciones de cantidades» y «Productos cancelados»; `open_accounts` contra «En curso»; el corte contra conteos y sumas a mano; la hora del corte diario                                                                                                                                                                                                                                                                                                                                                                                                                       |
| `internal/cloudsync`                                        | El trabajo y la tabla de respuestas con el motor simulado y la nube simulada; de punta a punta con el motor real (`TestRealEngine*`); la nube colgada sin retrasar una venta; volver a vincular sin ventana; la época nueva por soporte; el estado reutiliza su consulta a la nube; el corte comparado en el estado y en la base (`TestCheckpointResultInTheState`, `TestLegacyMismatchKeptOverPostLoadMatch`, `TestCheckpointSavedRightAway`, `TestCheckpointInTheDatabase`, N2); `AllowRemote` (N2) y que ninguna prueba ni guion lo active contra una nube real (`TestNoAutomatedTestEnablesTheRealCloud`) |
| `internal/administration` (`cloud_acceptance_test.go`)      | Las rutas `cloud/*` con el motor simulado, con el real y sin motor: permiso, auditoría, otro entorno sin gastar la clave, ninguna transacción abierta durante la red                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| `internal/legacyimport` (`cloud_epoch_integration_test.go`) | La importación cambia la época; una que falla, no                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |

En cada cambio de Go del envío: `gofmt`, `go vet ./...`, `GOOS=windows GOARCH=amd64 go build ./...` y `GOOS=windows go
vet` de los paquetes tocados (también con `-tags=integration`).

**La guarda de red sin llamar a ningún servidor real** (N2-D4): `TestClientAllowRemote` (`client`) y
`TestAllowRemoteReachesTheClient` (`cloudsync`) usan la nube simulada con `AnyAddress`, que también responde por
`https://0.0.0.0:<puerto>`: para la guarda no es loopback, pero en macOS y Linux llega a la nube simulada sin salir de la
computadora (en Windows, que no lo permite, se omiten). Sin `AllowRemote`, `remote_not_allowed` sin conectarse; con él,
la salud responde. `TestCloudRemoteAllowed` (`cmd/ad-el-pos-server`) revisa la variable con y sin `test_mode`.
`TestNoAutomatedTestEnablesTheRealCloud` (`cloudsync`; revisión N2, R-4) recorre las pruebas, los paquetes de ayudas de
prueba, `scripts/`, `ops/` y las configuraciones: falla si alguno pone `ADEL_CLOUD_ALLOW_REMOTE` en `1` (`Setenv`, una
entrada de un entorno, un diccionario u objeto, `export`), salvo la prueba que comprueba que el arnés del `host` la
quita (`serverCommand` de `host_unix_integration_test.go` quita las dos variables `*_ALLOW_REMOTE`, R-3), o si una
función de prueba de Go pone `AllowRemote` sin la dirección de la nube simulada (`AnyAddressURL`), escribiendo una
dirección que no es de loopback o usando la de la compilación (`DefaultAddress`, o la dirección vacía en `BaseURL`,
`Link`, `clientFor` o `NormalizeBaseURL`; R-5). `TestAllowRemoteInsideGoTests` (`client`) comprueba la guarda de
`client.New` dentro de las pruebas (y que fuera de ellas no cambia nada) sin hacer ninguna petición.

**La pantalla** (etapa N2): Vitest `desktop/src/services/cloud.test.ts` (la clave contra `link_code_normalization` de
los vectores del contrato y el aviso fijado con su versión) y `desktop/src/pages/stageN2Cloud.test.tsx` (cada estado y
cada aviso con el estado simulado); Rust `cloud_routes_are_closed` (`api.rs`); y Playwright
`desktop/e2e/workflow-stagez-n2-cloud.spec.ts` en Chromium y WebKit **contra la nube local** (aceptar el aviso, vincular,
la carga inicial hasta «Historial completo», sin conexión y desconectar), con el ayudante `desktop/e2e/cloud-flow.ts`.
La carpeta de la nube local llega por `ADEL_BROWSER_CLOUD_DIR` (sin ella, la especificación se omite);
`scripts/browser-tests.py` la arranca y la deja vacía y detenida con `ADEL_NUBE_LOCAL=<carpeta>`, y
`ADEL_BROWSER_CLOUD_SHOTS=<carpeta>` guarda capturas con la clave tapada. La clave `CLD-…` nunca se imprime ni sale en
una captura o un adjunto.

**La conexión automática** (etapa N3, §15): Vitest `desktop/src/pages/stageN3Cloud.test.tsx`, y Playwright
`desktop/e2e/workflow-stagez-n3-autolink.spec.ts` en Chromium y WebKit contra la nube local **1.1.0** (los mismos puertos
más su panel en 8722), con seis escenarios: conectar automáticamente (con el aviso de la pantalla principal antes, que
no ve quien no tiene el permiso), recuperar la conexión (`already_linked`, después de «Desconectar solo en esta
computadora» con la nube detenida), pedir el cambio con rechazo y con aprobación (la otra computadora es el simulador
de punto de venta de la nube, y el administrador de la nube decide por la API de su panel), la bandera «Conexión
automática» apagada, la sucursal suspendida (y la cuenta) y la sucursal que no existe. Con `ADEL_NUBE_LOCAL`,
`scripts/browser-tests.py` arranca el servidor compartido con `ADEL_TEST_CLOUD_ADDRESS` y `ADEL_TEST_CLOUD_AUTO_REUSE=5s`
(§15); la especificación vacía los límites por dirección de la nube al empezar (`nube.sh api-reiniciar`). La
especificación de la N2 sigue probando la clave, ahora detrás de «Usar una clave de conexión».

**Contra la nube local** (Fase F, opcional y nunca en una suite): `scripts/nube-local-e2e.py` arranca el servidor Go
compilado en `test_mode`, con una base `adel_pos_test_*` en un clúster aislado y licencias de `license-test`, y lo hace
hablar con la nube local por sus rutas `cloud/*` y su trabajo de envío; la operación va por la API real. La nube local
es un clon del repositorio de ADEL POS Cloud manejado con su `nube.sh`, en sus propios puertos (su clúster y su API en
loopback, nunca los de AD-EL POS); el guion se niega a una nube que no sea de loopback y a los puertos prohibidos
(55432, 55710, 8181 y 8443). Escenarios: `vincular`, `dia`, `respaldo`, `historial`, `latencia`, `atraso`,
`desvincular` e `historial-paquete`; el uso, en su encabezado y en la Fase F del avance. Para no esperar cinco minutos
por ciclo, el servidor de prueba lee `ADEL_TEST_CLOUD_INTERVAL` (**solo con `test_mode`**; una duración de 1 s a 5 min):
acorta solo la espera entre ciclos sin nada pendiente; la espera creciente, `Retry-After` y las pausas de una hora no
cambian. El guion sondea el avance en la base de prueba, no con `GET cloud/status`.

---

## 12. Las decisiones de la candidata 1 (C1 a C16)

Propuestas en `RESPUESTAS_CONTRATO_NUBE.md` §4 (en el repositorio de la nube) y aceptadas en el contrato `v1.0.0` como
se propusieron, salvo C13.

| Cambio                                     | Qué dice                                                                                                                                                   | Dónde quedó                                                                                                                                          |
| ------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------- |
| **C1.** Tabla de salida sin candado        | Posición de una identidad, `xid xid8`, disparadores mínimos que escriben solo si cambió una columna que viaja; el envío lee por diferencia de instantáneas | 0033 §1–§3 (`app.cloud_outbox`, las 7 funciones, los 97 disparadores); `engine/live.go` (`diffSQL`, `readLive`)                                      |
| **C2.** Versión por registro               | `live`: la posición más 1; la carga: 1. Un registro puede llegar por los dos flujos                                                                        | `engine/live.go:435` (y 437, 440); `engine/history.go` (`Version = 1`)                                                                               |
| **C3.** Un corte al día, sin candado       | En la instantánea del envío en que viaja, al final; diario con retraso por instalación, al terminar la carga y al arrancar                                 | `records/schedule.go`, `records/checkpoint.go`; `engine/live.go` (el corte al final del último lote, solo con la diferencia completa)                |
| **C4.** Carga inicial por partes           | `S0`, páginas en transacciones cortas, versión 1, `complete: true` al final, cortes después, historial omitido si ya está completo                         | `engine/state.go` (`startEpochOnce`: `S0`), `engine/history.go`                                                                                      |
| **C5.** Época con semilla propia           | `md5(semilla ‖ OID ‖ system_identifier)`; época nueva a propósito = semilla nueva; la carpeta de datos restaurada no la cambia                             | `cloudsync/epoch/epoch.go`; `cloud_state.seed` (0033 §4); `catalog_epoch` intacta                                                                    |
| **C6.** El historial importado dos veces   | Época nueva al importar o reemplazar el historial; `replaced_by`; la nube respeta el `status`                                                              | `legacyimport/write.go:276` (`RenewSeed`); `legacy_import_batches` con disparador y siempre en la carga (`engine/history.go`)                        |
| **C7.** Campos de `unit_cancellation`      | `event_id`, `item_id`, `version_id`, `quantity_before`, la mesa y la unión de ese momento; la receta de `pricing_snapshot`                                 | `app.cancellation_lines` (0033 §6), `operations/cancellation_lines.go`; `records/cancellations.go`                                                   |
| **C8.** El tipo `restaurant_item_versions` | Solo se agrega; sin `request`                                                                                                                              | Disparador de `INSERT` (0033 §3); el serializador lo arma con sus `columns` de `record-types.json`                                                   |
| **C9.** El tipo `cash_shift_reports`       | Solo se agrega; sin `snapshot`                                                                                                                             | Disparador de `INSERT` (0033 §3); el serializador, con sus `columns`                                                                                 |
| **C10.** Entorno y dirección               | `GET /api/health` antes de vincular; otro entorno sin gastar la clave                                                                                      | `cloudsync/operations.go` (`Link`, `OtherEnvironmentError`); `client/address*.go`; `CLOUD_OTHER_ENVIRONMENT`                                         |
| **C11.** Quién genera la clave             | La nube; «la clave de conexión de la sucursal»                                                                                                             | Nada que generar: `contract/linkcode.go` la normaliza y la valida (`CLOUD_LINK_CODE_INVALID` sin llamar a la nube)                                   |
| **C12.** Lo que nunca se envía             | Esquema 32; `license_used_unlocks`; ni `users.support` ni `roles.reserved`                                                                                 | Lista blanca (`contract/serializer.go`, columnas prohibidas en `recordtypes.go`); el `WHEN` de `users` y `roles` (0033 §3); `Withheld` en `ReadByID` |
| **C13.** Las notas de las cuentas          | Excluir `restaurant_accounts.notes`                                                                                                                        | **No se aplicó** (decisión del propietario): los datos de clientes viajan, también `notes`                                                           |
| **C14.** Borrar solo lo confirmado         | Con el `200`, los renglones de ese lote                                                                                                                    | `cloud_batches.outbox_positions` (0033 §5); `engine/queue.go` (`Accepted`)                                                                           |
| **C15.** La firma y la licencia            | Primer renglón exacto y 10 o 12 renglones, devuelve el par; la licencia del gestor; entrega encolada                                                       | `licensing/cloudsign.go`, `licensing/cloudlicense.go`; `cloudsync/worker.go` (`deliverLicense`, `checkCloudStatus`)                                  |
| **C16.** Formatos                          | Nunca `to_jsonb` ni `row_to_json`; instantes en UTC con seis decimales; importes a la escala de su columna                                                 | `contract/serializer.go`, `values.go`, `encoding.go`, `decimal.go` (N1-A-D3 a N1-A-D5)                                                               |

---

## 13. Las decisiones de la candidata 2

De `RESPUESTA_CONTRATO_NUBE_RC2.md` (repositorio de la nube), aceptadas en la `v1.0.0`.

**Las dos correcciones** (solo de texto en el contrato):

| Corrección                                               | Dónde quedó                                                                                                                                                                                                               |
| -------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **1.** `quantity_before` se cuenta **por versión**       | `cancellation_lines` tiene una fila por (evento, versión) con `quantity_before` de esa versión (0033 §6, N1-B-D6); `records/cancellations.go` da un renglón por `event_id` y `version_id`, también con la receta sin fila |
| **2.** `quote_line` trae las indicaciones de preparación | Viaja tal como está en la base (`restaurant_item_versions.quote_line`, con `notes` y `quick_notes`), por decisión del propietario: los datos de clientes viajan (especificación §2.2)                                     |

**La corrección a la respuesta de la candidata 1:** leer por rangos de `ctid` **no** es exacto con el filtro del
disparador. Por eso la carga lee todo por su llave (sugerencia 1).

**Las seis sugerencias de la guía:**

| Sugerencia                                            | Decisión | Dónde quedó                                                                                                                                                                                                                                                                                                                                      |
| ----------------------------------------------------- | -------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| **1.** `ctid` y el filtro del disparador              | Adaptada | Las 27 que cambian por su llave primaria y también las que solo se agregan (`engine/history.go`, N1-C-D3); `TestKeyReadingSurvivesCtidMoves`; las guardas de `UPDATE`, `ON CONFLICT … DO UPDATE`, `DELETE` y `TRUNCATE` (`database/cloud_append_only_test.go`); el conteo de los tipos leídos en varias páginas en el corte posterior a la carga |
| **2.** Que la tabla de salida no crezca sin vincular  | Adaptada | El trabajo la vacía en cada ciclo sin vinculación (`Engine.PurgeUnlinked`, `DELETE` de lo confirmado); los disparadores no consultan el estado                                                                                                                                                                                                   |
| **3.** Sin disparador en las once `legacy_*`          | Adoptada | 0033 §3; `legacy_import_batches` sí lleva                                                                                                                                                                                                                                                                                                        |
| **4.** Vaciar la tabla de salida al empezar una época | Adoptada | `engine/state.go` (`startEpochOnce`): en la misma transacción `REPEATABLE READ` que fija `S0`, junto con la instantánea anterior                                                                                                                                                                                                                 |
| **5.** La semilla en la transacción de la importación | Adoptada | `legacyimport/write.go:276`, esté o no vinculada, antes de los candados de la operación (N1-C-D12)                                                                                                                                                                                                                                               |
| **6.** Los datos «del momento» de una cancelación     | Adaptada | `app.cancellation_lines` en los tres caminos (`operations/cancellation_lines.go`); «Modificaciones de cantidades» lee de ahí la mesa (`reports/cancellations.go`); las anteriores a la etapa, con la receta del reporte (`records/cancellations.go`)                                                                                             |

---

## 14. Lo que falta

- **La etapa N3 está en curso** (servidor 0.22.0): la conexión automática (§15). La prueba contra `cloud.sicrat.com` es
  su Fase E y la regresión, la versión y el `.pkg`, su Fase F; el resultado, en el [avance de la N3](../ETAPA_N3_AVANCE.md).
- **La etapa N2 terminó** (servidor 0.21.0): la pantalla Configuración › Reportes en línea, sus pruebas, la guía del
  dueño ([REPORTES_EN_LINEA.md](../REPORTES_EN_LINEA.md)) y la prueba contra `cloud.sicrat.com` con la licencia de
  prueba N2 (vincular desde la pantalla, un reinicio a media carga inicial sin perder ni duplicar, un día en vivo con las
  tres cancelaciones, 16 522 registros confirmados por el propietario en la nube, cuarentena 0, el corte en `match` y
  desconectar; ningún defecto de la nube ni del envío; detalle en el [avance de la N2](../ETAPA_N2_AVANCE.md), «Fase
  D»). Las migraciones 0033 y 0034 llegan a la instalación real con el `.pkg` 0.21.0, que instala el propietario.
- **Lo que no vio la N2** contra la nube real: un reinicio con un lote del historial ya aceptado y otros por armar (el
  reinicio cortó el primero en camino, que se reenvió sin duplicar) y un corte en `mismatch`.
- **Lo «No comprobado»** de cada fase está en el [avance](../ETAPA_N1_AVANCE.md): entre otros, el costo y la memoria en
  una computadora de restaurante y en Windows, y leer por llave una tabla muy grande que solo se agrega.

**Para la N2 y la nube** (lo que encontró la Fase F contra la nube local; ningún defecto del envío):

- **El estado se consulta con moderación.** `GET cloud/status` consulta la nube, y cada consulta gasta un desafío del
  límite que comparten los lotes (60 por minuto por dirección): consultado cada segundo, la carga inicial bajó a 5–12
  lotes por minuto por las respuestas `429`. Ahora reutiliza su consulta 30 s (§10), y la pantalla de la N2 lo pide al
  abrirse, cada 30 s y con «Actualizar».
- **El ritmo de la carga inicial lo marca el límite de desafíos** de la nube, no AD-EL POS: unos 75 lotes por minuto
  (unos 5400 registros por segundo con el historial real; la nube tarda unos 0.26 s por lote). Los `429` son normales y
  el envío espera cada `Retry-After`.
- **«Turnos de caja» agrupa por la fecha comercial del turno**: la fecha de apertura sin la hora de inicio del día
  (diseño de la etapa 7), así que un turno que pasa de la medianoche cae en otro día que el periodo. `business_date` de
  `cash_shifts` viaja a la nube, que puede agrupar igual. Las demás cifras (ventas, cobros, cortes, cancelaciones) son
  por instante y cuadran con el día comercial.
- **El IVA del historial anterior llega con 4 decimales** (la escala de su columna): un reporte de la nube debe sumar
  primero y redondear al final, como AD-EL POS, para dar los mismos centavos.

---

## 15. La conexión automática (etapa N3)

Contrato 1.1.0, §5 bis (y §7.2, §16.2 y §17.4); guía 1 bis; especificación de la N3 §2; las decisiones `N3-…` en el
[avance de la N3](../ETAPA_N3_AVANCE.md). Desde la etapa N3.1, contrato 1.1.1 (§5 bis.3, 5 bis.5 a 5 bis.7, 7.2 y 17.5;
guía 1 bis.2 a 1 bis.5 y 16.5; especificación de la N3.1 §2; las decisiones `N31-…` en el
[avance de la N3.1](../ETAPA_N3_1_AVANCE.md)): el destino se confirma por el `branch_id`. El código está en `cloudsync/autolink.go` (el servicio), `worker.go` (la
consulta de fondo), `store.go` (lo guardado de la 0035), `administration/cloud.go` (las rutas) y
`cloudsync/client/` (`AutoLinkCheck` y `AutoLink`); la pantalla, en `desktop/src/pages/cloud/CloudAutoLink.tsx` y
`CloudAutoNotice.tsx`. Las rutas, sus cuerpos y sus códigos están en [API_V1.md](../API_V1.md), «"Reportes en línea":
la conexión automática (etapa N3)».

- **Qué es.** Si la licencia trae `cloud` y el propietario ya creó en la nube la sucursal con ese `license_id`, la nube
  responde a la consulta con el destino (la cuenta y la sucursal) y el punto de venta se puede vincular **sin clave**
  (`POST /api/v1/links/auto`), siempre después de que una persona con «Administrar Reportes en línea» acepta el aviso
  versión 2 con ese destino. La clave de conexión (§9 y §10) sigue siendo el camino manual. Cada consulta y cada
  vinculación automática piden su propio desafío `link` y se firman con `SignCloud` y los prefijos
  `ADELPOS-CLOUD-V1-AUTOLINK-CHECK` y `ADELPOS-CLOUD-V1-AUTOLINK` (§8; mensajes de 9 renglones en
  `cloudsync/contract/messages.go`).
- **Nunca se vincula sin la aceptación del aviso.** `POST /links/auto` solo lo llama `Service.AutoLink`, y a este solo
  la ruta `cloud/auto-link` después de comprobar `notice_accepted: true` y una `notice_version` del aviso con destino
  (`cloudTargetNoticeVersions`, hoy solo `"2"`; revisión R-5) en los tres `intent` (conectar, recuperar la conexión y
  pedir el cambio: los tres pueden vincular). **Y solo al destino aceptado**, que desde la N3.1 es el `branch_id` de la
  consulta que mostró la pantalla: los tres botones lo mandan y Go lo manda a la nube como `expected_branch_id`; con
  `branch_mismatch` no se vincula, y si el `200` de la nube trae otra sucursal (revisión R-1), no se adopta nada y se
  cierra en la nube. La consulta de fondo nunca vincula, y `recoverLink` (§9) solo vuelve a la vinculación del archivo
  `cloud-link.json`, que se aceptó (desde la N3.1 compara su `link_id`: revisión R-1 de la N3.1).
- **La consulta** (`Service.AutoCheck`, ruta `POST cloud/auto-check`): `GET /api/health` (el entorno de la nube debe
  ser el de la licencia), un desafío y `POST /api/v1/links/auto/check`; con `installation_linked_elsewhere`, también
  `GET /api/v1/status` para decir a qué otra sucursal está vinculada. Go calcula el estado que muestra la pantalla
  (`ready`, `ready_replacing`, `already_linked`, los cuatro `replacement_*`, `branch_not_ready`, `account_suspended`,
  `auto_link_disabled`, `cloud_inactive`, `linked_elsewhere`, `license_invalid`, `rejected_other`, `unsupported`,
  `failed` y `not_applicable`), si se ofrece la clave y qué `intent` puede vincular; la pantalla no calcula nada.
- **Cuándo se consulta** (especificación §2.1; N3-D7 y N3-D20): solo el servidor principal, sin vinculación vigente (o
  con la vinculación cerrada por la nube), con la función `cloud` activa o en gracia y con dirección. **Tres momentos**:
  al abrir la pantalla sin vincular, con «Volver a revisar» y la consulta de fondo después de aceptar una licencia
  nueva. **Nunca** al arrancar, en `GET cloud/status`, en `GET cloud/auto-check` ni en la relectura de 30 s de la
  pantalla, y ningún ciclo consulta mientras la pantalla está abierta (la guía permitía una por hora; la especificación es
  más estricta).
- **Por llave, una a la vez por host y reutilizada** (N3-D6 y revisión R-2; `sharedAutoCheck`): lo consultado se guarda
  **por llave** (la dirección base, el SHA-256 de la licencia y el `server_id`; un mapa pequeño de hasta 8, que descarta
  la más vieja y no vence para la comparación de `cloud/auto-link`). Hay **una consulta a la vez por host**: las
  llamadas de la misma llave que llegan mientras está en curso esperan esa respuesta, y las de otra llave del mismo host
  esperan a que termine y vuelven a ver. Olvidar lo consultado (vincular, desconectar, otra licencia) no corta una
  consulta en curso: la siguiente espera a que termine y vuelve a consultar, y la respuesta de antes de olvidar no se
  guarda ni se entrega (revisión R-10). La consulta tiene su propio plazo de 60 s, independiente de la petición que la
  empezó (si esa se cancela, la respuesta sirve a las demás y queda guardada). Se reutiliza: un `200` de la nube o un
  error que la nube respondió, **2 minutos** (`AutoCheckReuse`) o lo que pida su `Retry-After` si es mayor (hasta una
  hora); sin respuesta (red, plazo, TLS), 10 s. Un `200` que no se pudo leer es una respuesta (`unexpected_response`,
  que no se reintenta; revisión R-4): se reutiliza 2 minutos, la consulta de fondo lo da por respondido y la ruta lo
  presenta como `CLOUD_REJECTED`. Una firma negada no se guarda.
- **La espera del host** (revisiones R-2 y R-3; `autoBusy`): el `Retry-After` de una consulta y el `rate_limited` de
  `POST /links/auto` o de su desafío (`noteLinkBusy`; sin `Retry-After`, 1 minuto; hasta una hora) se guardan como una
  espera del host, compartida por todas las llaves y todas las terminales. Mientras dura, la consulta responde `failed`
  con `CLOUD_BUSY` y lo que falta, y `cloud/auto-link` responde 429 `CLOUD_BUSY` con lo que falta, **los dos sin llamar
  a la nube** y con `CLOUD_BUSY` sea cual sea el origen de la espera (revisión R-12). Olvidar lo consultado no la quita;
  un `rate_limited` de la vinculación tampoco olvida lo consultado (no cambió nada en la nube). La clave no la mira.
  Así, por la pantalla, a lo más 30 consultas por hora: la mitad de las 60 que la nube admite por dirección (contrato
  16.2). Se olvida al vincular con clave o sin ella, cuando la nube rechaza una vinculación (también el
  `409 replacement_pending_approval`, con el que guardó la solicitud: «Volver a revisar» consulta enseguida), al
  desconectar y al desconectar la otra vinculación; otra licencia es otra llave.
- **La consulta de fondo** (`backgroundAutoCheck`, N3-D7): `OnLicenseAccepted` tiene otro oyente (`noteLicenseAccepted`)
  que solo enciende una bandera del proceso, que nace apagada; se registra **antes** del que despierta al trabajo
  (`Wake`), para que el ciclo despertado ya vea la bandera (observación O-1 de la Fase D). En el ciclo, en las dos
  salidas sin vinculación (y con `installation_unlinked` o `installation_not_linked`), si la bandera está encendida, la
  licencia trae `cloud` activa o en gracia, se puede firmar, hay una dirección por omisión **permitida** (en
  `test_mode`, sin `ADEL_CLOUD_ALLOW_REMOTE`, solo loopback: solo con `ADEL_TEST_CLOUD_ADDRESS`) y el SHA-256 de la
  licencia no es el de `auto_check_license_sha256`, hace la misma consulta compartida (llena la reutilización). Con una
  respuesta que no cambia al repetirla (un `200`, una nube anterior a la 1.1.0, otro entorno o un error que no se
  reintenta) guarda en la 0035 la licencia consultada, si dijo `ready` y cuándo: **una vez por revisión**, también
  después de reiniciar. Con un error que se reintenta (5xx, `rate_limited`) o sin respuesta no la da por consultada y lo
  vuelve a intentar en un ciclo, cuando vence la reutilización (N3-B-D3): si no, el aviso de la pantalla principal nunca
  aparecería. **Nunca llama a `POST /links/auto`.**
- **La migración 0035** (`0035_nube_conexion_automatica.sql`, sección «Fase B»; esquema 35; N3-D8): agrega a
  `app.cloud_state` `auto_check_license_sha256` (64 hexadecimales), `auto_check_ready` (falso por omisión) y
  `auto_check_at`, con un `CHECK` (la licencia y la hora juntas; `ready` solo con licencia). Solo agrega columnas:
  ninguna fila cambia. Tiene su propia lectura y escritura (`LoadAutoCheck` y `SaveAutoCheck`, en una transacción corta
  con `lock_timeout`, sin candado consultivo): vincular y desconectar, que guardan el resto del estado desde cero, no
  la tocan. La hora de una solicitud de reemplazo **no** se guarda: la nube la da en `replacement` de cada consulta.
- **El aviso de la pantalla principal** (N3-D9): `GET cloud/auto-check` (local, nunca llama a la nube) da `notice` solo
  si la consulta de fondo dijo `ready` para la licencia vigente, la instalación sigue sin vincular y la licencia sigue
  con `cloud` activa o en gracia. Vincular (con clave, sin ella o al recuperar la vinculación con `cloud-link.json`)
  apaga `auto_check_ready` (`clearAutoReady`), y no vuelve hasta otra revisión de la licencia. La consulta de la
  pantalla no lo enciende (N3-B-D2). El escritorio recuerda en la computadora, por usuario y revisión, que se cerró.
  `check` de `GET cloud/auto-check` es la última consulta guardada para la licencia y el par de ahora (`null` después de
  vincular, desconectar o una vinculación rechazada por la nube).
- **Vincular sin clave** (`Service.AutoLink`): de una en una con las demás vinculaciones (revisión R-7); con la espera
  del host vigente, `CLOUD_BUSY` sin llamar a la nube (R-3). Luego compara lo que pide la pantalla con la última
  consulta guardada para la dirección, la licencia y el par de ahora (N3-D5: el `intent` que corresponde a su estado y
  el mismo destino; si no, `CLOUD_AUTO_TARGET_CHANGED` y la pantalla vuelve a consultar; `target` puede traer
  `replaces_installation`, que no se usa). **El mismo destino es el mismo `branch_id`** (etapa N3.1, `sameAutoTarget`):
  si la consulta guardada lo trae, la pantalla debe mandar ese mismo, y los nombres no cuentan (una sucursal renombrada
  es la misma; la pantalla muestra el nombre nuevo cuando vuelve a consultar o al conectar); un `branch_id` de un lado y
  no del otro es otro destino. Solo si ninguno lo trae (una nube 1.1.0, contrato 17.5) se comparan los dos nombres, como
  en la N3. Luego la salud y el entorno, un desafío nuevo y `POST /links/auto` con **ese `branch_id` en
  `expected_branch_id`**, en los tres botones (sin él solo con una nube 1.1.0; el cliente nunca manda uno que no sea un
  UUID en minúsculas, y una consulta o un `200` con un `branch_id` mal formado son `invalid_response`). Con
  **`409 branch_mismatch`** (la sucursal de la licencia cambió entre la consulta y el botón; la nube no escribió nada:
  ni vinculación, ni solicitud de reemplazo, ni alerta) **no se vincula ni se reintenta**: se olvida la consulta y
  responde `CLOUD_AUTO_TARGET_CHANGED` (`branch_mismatch`, con el texto de la nube); el mismo botón sin consultar otra
  vez responde `no_check`, y lo aceptado antes ya no coincide con la consulta nueva. La pantalla vuelve a consultar,
  muestra el destino nuevo con su aviso y una línea que dice que cambió, y la persona vuelve a presionar el botón. Con
  el `200`, **el destino que respondió la nube debe ser el aceptado** (revisión R-1; `linkedAcceptedTarget`): si se
  mandó `expected_branch_id`, el mismo `branch_id` (con cualquier nombre; sin `branch_id`, la nube no lo comprobó y no
  se adopta); con una nube 1.1.0, la cuenta y la sucursal por su nombre. Si no lo es, nada se adopta (ni el archivo, ni
  el turno, ni `adoptLink`), la vinculación se cierra en la nube (`closeUnacceptedLink`: `POST /unlink` firmado, motivo
  `by_installation`, con su propio plazo de 20 s), se olvida la consulta y responde `CLOUD_AUTO_TARGET_CHANGED`
  (`target`); si el cierre falla, la consulta siguiente dice `already_linked` con el destino real y recuperarla pide
  aceptar el aviso con ese destino. Con la 1.1.1 solo pasaría con una nube que no hiciera la comprobación 6 bis. **La
  limitación de la N3** (revisión R-11: la comparación por nombre cancelaba un cambio de nombre y no distinguía dos
  sucursales con el mismo nombre) **queda resuelta con la 1.1.1** y solo sigue contra una nube 1.1.0. Si el destino es
  el aceptado, **lo mismo que con la clave** (`completeLink`, con los nombres del `200`): `cloud-link.json`, el turno
  del ciclo, la adopción de la vinculación con su época y su carga inicial, y la licencia se entrega en el siguiente
  ciclo. Con `ready_replacing` la nube cierra la vinculación de la otra computadora, que recibe `installation_unlinked`
  (motivo `replaced`) y deja de enviar (§8, la tabla de respuestas). La auditoría distingue `cloud.linked`
  (`method: "auto"`, con el `branch_id` aceptado en `target.branch_id` y el que respondió la nube en `branch_id`),
  `cloud.replacement_requested` (el `409 replacement_pending_approval`, con el `server_id` que ve el propietario en su
  panel) y `cloud.link_failed` (con `cloud_code: branch_mismatch`; con `cloud_target`, `link_id` y `cloud_closed` en el
  caso de R-1, y con `local_saved: false`, `link_id` y los nombres con `CLOUD_LOCAL_SAVE_FAILED`, R-8); con la clave,
  `method: "link_code"`.
- **`installation_linked_elsewhere`** (N3-D13): esta computadora está vinculada a otra sucursal. `POST cloud/unlink` con
  `elsewhere` cierra esa vinculación en la nube (`POST /api/v1/unlink` firmado, motivo `by_installation`) **sin tocar lo
  local y sin adoptarla**: adoptarla enviaría datos a otra sucursal sin que nadie aceptara el aviso.
- **La capacidad y las operaciones** (N3-D10): `cloud-auto-link-v1` en `GET version`; sin ella, el escritorio muestra
  solo la clave. Rust tiene `cloud_auto_status` (`GET cloud/auto-check`, 12 s), `cloud_auto_check` y `cloud_auto_link`
  (155 s, `cloud_online`) en su lista cerrada; el puente de Playwright usa los mismos plazos. `min_client_versions` no
  cambia.
- **Las variables de prueba** (N3-D14; `cmd/ad-el-pos-server/cloud.go`), **solo con `test_mode`** y como
  `ADEL_TEST_CLOUD_INTERVAL`: `ADEL_TEST_CLOUD_ADDRESS` (solo una dirección de loopback; reemplaza a la de la
  compilación en `default_address`, en la consulta de fondo y en una vinculación sin dirección: sin ella, en `test_mode`
  la consulta de fondo nunca consulta, porque la dirección de la compilación no se permite) y
  `ADEL_TEST_CLOUD_AUTO_REUSE` (de 1 s a 2 min, lo que se reutiliza la consulta). Sin `test_mode` no hacen nada; con un
  valor que no sirve se ignoran y lo dice la bitácora (`cloud_test_address_ignored`, `cloud_test_auto_reuse_ignored`).
  Las pone `scripts/browser-tests.py` al servidor compartido solo con `ADEL_NUBE_LOCAL`.
- **Cómo se prueba**: Vitest `desktop/src/pages/stageN3Cloud.test.tsx` (cada estado, el aviso versión 2 con y sin
  destino, los tres botones con la aceptación, cuándo se consulta y el aviso de la pantalla principal), `App.test.tsx` y
  `services/cloud.test.ts`; Rust `api.rs` (las tres operaciones y sus plazos); las pruebas de Go de la Fase B (en
  `administration`, `cloudsync`, `database` y `cmd/ad-el-pos-server`), las de la revisión independiente
  (`cloudsync/review_n3_test.go`, `licensing/review_n3_cloudsign_test.go`, `administration/review_n3_notice_test.go`) y
  las de sus correcciones (`TestAutoLinkRefusesAnotherDestinationFromTheCloud`, `TestAutoCheckOneAtATimePerHost`,
  `TestTwoKeyLinksAtOnce`, `TestAutoLinkLocalSaveErrorCarriesTheCloudLink`, `TestLicenseAcceptedFlagBeforeWake`); y
  Playwright `desktop/e2e/workflow-stagez-n3-autolink.spec.ts` en Chromium y WebKit contra la nube local 1.1.0 (§11).
  Etapa N3.1: Go `cloudsync/branch_n31_test.go` (el `branch_id` en los tres botones, `branch_mismatch` sin vincular y
  con otra aceptación, el mismo `branch_id` con otro nombre, una nube 1.1.0 y un `200` con otro `branch_id`), el cliente
  (`TestClientAutoLinkBranchID`) y las rutas (`TestCloudAutoLinkRoutes`), con la nube simulada de `cloudtest` (que ahora
  tiene `branch_id`, `RenameAutoBranch`, `SetWithoutBranchID` y `SetIgnoreExpectedBranch`); Vitest, el bloque «etapa
  N3.1» de `stageN3Cloud.test.tsx`; y Playwright `workflow-stagez-n31-branch-id.spec.ts` contra la nube local 1.1.1 (la
  sucursal renombrada y la licencia movida a otra sucursal entre la consulta y el botón).
