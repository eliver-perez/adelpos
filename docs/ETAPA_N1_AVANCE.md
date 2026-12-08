# Etapa N1 — Envío a ADEL POS Cloud: avance

Especificación: [docs/etapas/ETAPA_N1_NUBE_ENVIO.md](etapas/ETAPA_N1_NUBE_ENVIO.md). Rama `etapa-n1`, creada desde
`origin/main` `0b96cb53` (servidor 0.19.0, esquema 32, meseros 0.5.0 y cocina 0.1.0, confirmados en
`config/product.json` y `CLAUDE.md`). Al terminar: servidor 0.20.0, esquema 33, sin `.pkg` (sale en la N2).

**Límite de agentes:** el propietario lo quitó para esta etapa («ignora el límite de 2 agentes», 07/12/2026). Los
subagentes siguen sin poder lanzar otros.

---

## Fase 0: verificación y plan

### Verificación

| Comprobación                                                                               | Resultado                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| ------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Clon de `https://github.com/eliver-perez/adelpos-cloud` en `v1.0.0`, fuera del repositorio | Hecho, en el directorio temporal de la sesión                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       |
| Commit                                                                                     | `a2ae0a33fe2a387890fee3a4366c100d2db7b679` es el **objeto de la etiqueta anotada** `v1.0.0`; apunta al commit `1c2b66fc87bd44b5f23b5f422a1fe62870d7e6d8` («Etapa 2, cierre: contrato v1 definitivo (1.0.0)»). Coincide con lo que dice la especificación                                                                                                                                                                                                                                                                                                            |
| SHA-256 de `contracts/v1/CONTRATO_NUBE_ADEL_POS.md`                                        | `ea3f29541c81f5d70553d312bf70275ad1138119495ef0164a5c599473ac4417`: coincide                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| `cd contracts/v1/reference && go test ./...`                                               | `ok adelpos.example/cloud-contract`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `git diff v1.0.0-rc.2 v1.0.0 -- contracts/v1/`                                             | 13 archivos. Solo lo anunciado: el texto de las correcciones 1 (`quantity_before` por versión, §10.1) y 2 (`quote_line` trae las indicaciones de preparación, §9.5 y §9.8); las columnas excluidas (§8.6, `records.excluded_columns_dropped` en §8.7 y en `responses.schema.json`, la alerta `excluded_columns_dropped` del anexo A, `RecordType.ExcludedIn` y `Checked.Dropped` en la referencia y seis casos nuevos en `record_cases`); `contract_version` `1.0.0` en `record-types.json`, `openapi.yaml`, `doc.go` y los vectores; y el texto de §17.3. Nada más |
| La guía (`docs/INTEGRACION_ADEL_POS.md`)                                                   | Trae las decisiones de AD-EL POS sobre las seis sugerencias (con su «Decisión de AD-EL POS»), la regla de la carga inicial por llave en las 27 tablas que cambian y las dos correcciones                                                                                                                                                                                                                                                                                                                                                                            |
| Columnas de `schemas/record-types.json` contra el esquema 32 de `main`                     | Las 32 migraciones en una base temporal del clúster aislado (55499): `columns` más `excluded` de cada uno de los 52 tipos que copian una tabla coinciden con las columnas reales en nombre, tipo, precisión, escala y obligatoriedad. **Cero diferencias**                                                                                                                                                                                                                                                                                                          |

### La copia del contrato (§1, adelantada a la Fase 0)

`contracts/v1/` de la etiqueta `v1.0.0` se copió sin cambios a `contracts/nube/v1/` (92 archivos) y
`docs/INTEGRACION_ADEL_POS.md` a `docs/nube/INTEGRACION.md`, con `contracts/nube/ORIGEN.md` (repositorio, etiqueta,
commit, SHA-256 del contrato y de cada archivo: 93 de 93 comprobados con `shasum -a 256 -c`). Las dos rutas están en
`.prettierignore` y `.editorconfig`. La referencia pasa en su lugar nuevo (`go test -C contracts/nube/v1/reference
./...`). Se adelantó a la Fase 0 para que las fases A y B, que corren a la vez, partan del mismo `record-types.json`.

### Tablas con disparador (§3)

**42 tablas**, todas con `AFTER … FOR EACH ROW`:

- **Las 27 de tipos que cambian** (`INSERT`, `UPDATE` solo si cambió una columna de `columns`, y `DELETE`):
  `establishment`, `inventory_settings`, `payment_settings`, `establishment_features`, `users`, `roles`, `devices`,
  `registers`, `restaurant_areas`, `restaurant_tables`, `catalog_categories`, `catalog_products`, `catalog_variants`,
  `catalog_price_lists`, `payment_methods`, `discount_reasons`, `account_cancel_reasons`, `cash_expense_categories`,
  `restaurant_accounts`, `cash_shifts`, `inventory_warehouses`, `inventory_units`, `inventory_categories`,
  `inventory_items`, `inventory_stock`, `inventory_stock_levels` y `legacy_import_batches`. En `users` y `roles` el
  disparador no escribe el renglón de la identidad reservada de soporte (`users.support`, `roles.reserved`): es una
  columna del propio renglón, no una búsqueda.
- **Las 14 de tipos que solo se agregan, salvo las once `legacy_*`** (solo `INSERT`): `sales_recognitions`,
  `takeaway_deliveries`, `payments`, `payment_refunds`, `account_adjustments`, `account_adjustment_voids`,
  `payment_authorizations`, `account_cancellations`, `cash_movements`, `cash_operations`, `cash_shift_closures`,
  `cash_closure_comments`, `restaurant_item_versions` y `cash_shift_reports`.
- **`restaurant_item_units`**, que no es un tipo del contrato: escribe un renglón de `unit_cancellation` (con el `id`
  de la unidad) cuando una unidad pasa a `cancelled` (guía 4.5). Así ningún camino futuro de cancelación puede
  olvidarlo.
- **Sin disparador:** las once `legacy_*` que solo se agregan (sugerencia 3). `open_accounts` y `ledger_checkpoint`
  no tienen renglón de salida: los arma el envío.

### Candados

**El envío no toma ninguno de los candados que ya existen** (`CLAUDE.md` §3): 7820148301 (migrador), 7820148302
(asistente y `sa`), 7820148303 (usuarios y sesiones), 7820148304 (catálogo), 7820148305 (operación, cocina y cobros),
7820148306 (eventos), 7820148307 (impresoras y agente), 7820148308 (inventario), 7820148309 (respaldos), 7820148310
(migración del sistema anterior) y 7820148311 (cupos de la licencia). Lee en transacciones `REPEATABLE READ READ ONLY`
y escribe solo sus tablas propias (`app.cloud_*`).

- **Los disparadores** no toman ningún candado: corren dentro de la transacción de la venta con los candados que esa
  venta ya tenía.
- **Las filas de la historia de las cancelaciones** (§5) se escriben dentro de las tres operaciones que cancelan, que
  ya tienen 7820148305 exclusivo.
- **La semilla nueva de la importación del historial** (§4.3) se escribe dentro de su transacción, que ya tiene
  7820148305 → 7820148304 → 7820148308.
- **N1-D1. Un candado nuevo, solo para el envío: 7820148312.** `pg_try_advisory_lock` **de sesión** en una conexión
  del pool propio del envío mientras dura cada ciclo, para que dos servidores que compartan la base nunca envíen a la
  vez (dos remitentes usarían las mismas secuencias y la nube detendría el flujo con `sequence_conflict`). Como
  7820148309 y 7820148310: se toma **solo**, sin esperar (ocupado → ese ciclo no envía), nunca junto con otro
  candado, y nadie más lo pide. Ninguna venta lo toca.

### Plan por fase

**Paquetes nuevos** (N1-D2):

| Paquete                         | Fase                                           | Qué                                                                                                                                                                                                                                                                                                                                |
| ------------------------------- | ---------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `internal/cloudsync/contract`   | A                                              | `record-types.json` embebido (copia que escribe `scripts/sync-metadata.mjs` desde `contracts/nube/v1/schemas/`; `go:embed` no lee fuera de `backend/`), el serializador único de lista blanca, los formatos de §2.4, el sobre del lote, los dos mensajes firmados, la normalización de la clave y la hora; las pruebas de vectores |
| `licensing`                     | A                                              | `(*Manager).SignCloud`                                                                                                                                                                                                                                                                                                             |
| migración `0033_nube_envio.sql` | B, y una sección por cada fase que la necesite | La tabla de salida, los 42 disparadores, el estado, la cola de lotes y la historia de las cancelaciones                                                                                                                                                                                                                            |
| `operations`, `reports`         | B                                              | Las tres cancelaciones escriben su fila de historia; «Modificaciones de cantidades» lee la mesa de ahí                                                                                                                                                                                                                             |
| `internal/cloudsync/engine`     | C                                              | La época, la lectura por diferencia de instantáneas, el armado y la cola de lotes, la carga inicial por partes; la semilla en la importación del historial (`legacyimport`)                                                                                                                                                        |
| `internal/cloudsync/records`    | D                                              | `unit_cancellation`, `open_accounts` y `ledger_checkpoint` (y cuándo toca cada corte)                                                                                                                                                                                                                                              |
| `internal/cloudsync/client`     | E                                              | El cliente HTTP del contrato (salud, desafío, vincular, lotes con gzip, estado, licencia, desvincular), firmado con `SignCloud`                                                                                                                                                                                                    |
| `internal/cloudsync`            | E                                              | El trabajo de envío (pool propio de dos conexiones, 7820148312), la entrega de la licencia y lo que usan las rutas                                                                                                                                                                                                                 |
| `administration/cloud.go`       | E                                              | Las rutas `cloud/*`, el permiso «Administrar Reportes en línea» y la capacidad                                                                                                                                                                                                                                                     |

**Orden** (sin límite de agentes, N1-D3):

1. **Ola 1, en paralelo:** Fase A, Fase B y la preparación de la nube local de la Fase F (levantarla, sus llaves de
   prueba y su manual; sin código de AD-EL POS).
2. **Ola 2, en paralelo, sobre A + B fusionadas:** Fase C, Fase D y Fase E. Las interfaces entre ellas las fija el
   coordinador en los encargos; E termina el trabajo de envío cuando C y D se fusionan.
3. **Fase F** con todo fusionado; **Fase G** (revisor independiente de los tres puntos de la especificación);
   **Fase H** (regresión completa una sola vez, documentación, versión, fusión y push).

**Migración 0033** (N1-D4): una sola para toda la etapa, `0033_nube_envio.sql`. La Fase B la crea con su sección; las
demás fases agregan la suya **al final** (`ALTER TABLE` o `CREATE`) y nunca editan la de otra fase. No se aplica a
ninguna instalación hasta el `.pkg` de la N2.

**Pruebas aisladas:** clúster temporal en 127.0.0.1:55499 (solo TCP), una base `adel_pos_test_*` desechable por
corrida. Nunca 55432, 8181 ni 8443, ni `cloud.sicrat.com` ni `licensing.sicrat.com`.

**N1-D5. La nube local va en otro puerto.** El clúster de la nube local del propietario (su proyecto de la nube, en
otra carpeta) ya escucha en 127.0.0.1:55710, el puerto fijo de `scripts/dev-db.sh`. La de esta etapa se levanta desde
el clon temporal con su propio clúster en otro puerto, sin tocar la del propietario.

---

## Fase A: contrato en el repositorio, firma y serializador (§1 y §2)

Rama `etapa-n1-a` (último commit `4728c52c`). Sin datos reales: solo las bases desechables del clúster aislado y las
instalaciones de prueba públicas de los vectores.

### Qué se hizo

| Archivo                                                                          | Qué                                                                                                                                                                                                                                                                                                                                                                                              |
| -------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `scripts/sync-metadata.mjs`                                                      | Copia `contracts/nube/v1/schemas/record-types.json` **byte por byte** (sin Prettier) a `backend/internal/cloudsync/contract/record-types.json`; `--check` falla si la copia falta o difiere (comprobado: sale con 1 en los dos casos)                                                                                                                                                            |
| `.prettierignore`, `.editorconfig`                                               | La copia embebida nunca se formatea                                                                                                                                                                                                                                                                                                                                                              |
| `backend/internal/cloudsync/contract/recordtypes.go`                             | Los 55 tipos desde el JSON embebido (`go:embed`): nombre, tabla, cambia o solo se agrega, `columns` (tipo, precisión, escala, nulo, campos de las listas), `excluded`, la regla del `id` y las columnas prohibidas (§9.2). Al cargar comprueba la forma del archivo (ninguna columna prohibida ni excluida entre las que viajan, nombres que son identificadores simples)                        |
| `…/contract/values.go`                                                           | El único código que escribe `data` (§2.4): `EncodeData` para los tres tipos propios y el mismo camino para las tablas                                                                                                                                                                                                                                                                            |
| `…/contract/serializer.go`                                                       | El serializador de lista blanca: `ReadByID` (para `live`, en la instantánea del envío) y `ReadPage` (por la llave primaria comparada como fila, o por `sequence` en los dos libros de ventas). Cada consulta nombra solo las columnas del tipo; nunca `SELECT *`, `to_jsonb` ni `row_to_json`. `users.support` y `roles.reserved` solo filtran: la identidad de soporte no viaja ni como borrada |
| `…/contract/batch.go`                                                            | El sobre (§8.1): `EncodeBatch` determinista y `ParseBatch` con las reglas de la nube                                                                                                                                                                                                                                                                                                             |
| `…/contract/check.go`                                                            | `CheckRecord`: la revisión de un registro como la hace la nube (motivos de cuarentena, columnas excluidas descartadas, forma canónica)                                                                                                                                                                                                                                                           |
| `…/contract/messages.go`, `linkcode.go`, `clock.go`, `encoding.go`, `decimal.go` | Los dos mensajes firmados (§5.3 y §6.2), la clave de conexión (§5.1), el host y la dirección de salud (§3.3 y §6.4), la hora (§14) y los formatos básicos (§2.2 y §2.3)                                                                                                                                                                                                                          |
| `backend/internal/licensing/cloudsign.go`                                        | `(*Manager).SignCloud` y `(*Manager).CloudIdentity` (guía §3, C15)                                                                                                                                                                                                                                                                                                                               |
| `scripts/database.py`, `scripts/windows/dev.mjs`                                 | `./internal/cloudsync/contract` en las listas de paquetes de integración                                                                                                                                                                                                                                                                                                                         |

### Decisiones

- **N1-A-D1. `SignCloud` exige que el par del mensaje sea el de la identidad que firma.** Además del primer renglón
  exacto con su número de renglones (LINK con 10, REQ con 12; sin salto final, sin renglones vacíos ni `\r`), compara
  `server_id` y la llave pública del mensaje (renglones 6–7 de LINK, 9–10 de REQ) con los de `signingIdentity()`; si no
  coinciden, `ErrCloudPairMismatch`. Motivo: la identidad puede cambiar en caliente (`SwitchInstallation`, «crear una
  identidad nueva»); así la firma, el par devuelto y el par dentro del mensaje son siempre de la misma identidad, y
  nunca se gasta un desafío en una firma que la nube rechazaría. `CloudIdentity()` da ese par (también por
  `signingIdentity()`) para pedir el desafío y armar el mensaje.
- **N1-A-D2. `licensing` no importa `cloudsync`.** Repite los dos prefijos y los números de renglones: decide solo qué
  firma, sin depender del código del envío. Las pruebas de los dos lados usan los mismos vectores.
- **N1-A-D3. Un valor de la base se escribe tal como es.** Si PostgreSQL guardara algo que el contrato no admite
  (`NaN` en un `numeric`, `infinity` en un instante o una fecha, `24:00:00`, un `bigint` mayor que 2^53 − 1), viaja
  así y la nube manda ese registro a cuarentena (§8.6) sin detener el envío. El serializador solo devuelve error por
  fallas del programa (una columna de más o de menos, un tipo de Go que no corresponde, un `id` mal formado) o de la
  base. `CheckRecord` permite al envío registrar el registro que iría a cuarentena.
- **N1-A-D4. Cómo se lee cada tipo.** `uuid` y `numeric` con `::text` en la consulta (minúsculas; siempre los `s`
  decimales de la columna, sin exponente, `-0.00` sale `0.00`); lo demás con su tipo en `pgx` y el formato en Go:
  instantes con `FormatInstant` (UTC, seis decimales y `Z`, aunque `pgx` los entregue en la zona del proceso), fechas
  `AAAA-MM-DD`, horas `hh:mm:ss` (sin la fracción, que el contrato no admite), `jsonb` compactado con `json.Compact`
  (no cambia claves, orden ni números), `text[]` como lista.
- **N1-A-D5. `data` lleva siempre todas las columnas del tipo, en el orden del contrato**, con `null` donde la base
  tiene NULL (el contrato admite las dos formas). Es determinista y es la prueba de la lista blanca: las claves son
  exactamente las de `columns`.
- **N1-A-D6. `EncodeBatch` revisa cada lote con `ParseBatch` (las reglas del sobre de la nube) antes de devolverlo:** un
  sobre inválido no se guarda ni se envía (error con el mismo `details.field` que daría la nube). También rechaza,
  como error del programa, un borrado con `data`, un registro sin borrar sin `data` y un `data` que no es un objeto
  JSON. Escribe `"history": null` en `live`, `"deleted": true` solo en los borrados y nunca `data` en ellos.
- **N1-A-D7. Las llaves de las páginas.** La llave primaria en todos; en las tres tablas de una fila es `singleton`
  (una columna excluida que solo ordena); en `legacy_sales_recognitions` es `sequence`, no las columnas de su `id`
  (`batch_id:sequence`). `OrderSequence` solo en `sales_recognitions` (llave única) y `legacy_sales_recognitions`. La
  prueba de integración las compara con `pg_index`.
- **N1-A-D8. `ReadByID` separa lo borrado de lo que no viaja**: `Rows`, `Missing` (sin renglón: viaja como borrado si
  el tipo cambia) y `Withheld` (la identidad de soporte: no viaja nunca, ni como borrado). Un `id` que no tiene la
  forma exacta que escribe el serializador es `ErrInvalidRecordID`, nunca un borrado.
- **N1-A-D9. Un texto con UTF-8 inválido se escribe con U+FFFD**, como `encoding/json`: un cuerpo con UTF-8 inválido
  rechazaría el lote completo (§8.1).
- **N1-A-D10. La prueba de integración exige que `columns` más `excluded` sean exactamente las columnas de cada
  tabla**, con su tipo y su obligatoriedad. Si una migración posterior (también la 0033) agrega una columna a una tabla
  del contrato, la prueba falla y obliga a decidir: hoy no viajaría (lista blanca), pero tampoco estaría en `excluded`.
- **N1-A-D11.** `HostFromBaseURL` y `HealthURL` (§3.3 y §6.4) quedan en `contract` para la Fase E.

### Pruebas (resultados reales)

| Prueba                                                                                                                                                        | Resultado                                                                                                                                                                                                                                                                                                                                                                       |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `go test -race -count=1 ./internal/cloudsync/... ./internal/licensing/`                                                                                       | `ok` los dos paquetes                                                                                                                                                                                                                                                                                                                                                           |
| `iso.sh … fa ./internal/cloudsync/contract -count=1 -v` (con `-tags=integration`, 32 migraciones, clúster aislado 55499)                                      | `ok`: 27 pruebas, incluidas las 4 de integración                                                                                                                                                                                                                                                                                                                                |
| `link_code_normalization`                                                                                                                                     | 17 de 17                                                                                                                                                                                                                                                                                                                                                                        |
| `link_proofs`: mensaje byte por byte y firma con `licensing.SignProof` y las llaves de los vectores                                                           | 6 mensajes iguales; 3 de 3 firmas válidas iguales byte por byte, las 3 inválidas no coinciden                                                                                                                                                                                                                                                                                   |
| `request_signatures` (estado, lote sin y con gzip, licencia, desvinculación)                                                                                  | 5 de 5 mensajes y firmas iguales byte por byte; el lote descomprimido pasa `ParseBatch`                                                                                                                                                                                                                                                                                         |
| `SignCloud` con los mensajes de los vectores                                                                                                                  | 8 de 8 firmas iguales byte por byte, con el par devuelto y verificadas con su llave pública                                                                                                                                                                                                                                                                                     |
| `signature_negative`                                                                                                                                          | 14 de 14: el mensaje que arma AD-EL POS cambia con cada campo alterado (o la firmó otra llave) y no verifica                                                                                                                                                                                                                                                                    |
| `decimal_cases`                                                                                                                                               | 29 de 29; el serializador nunca escribe un importe desde un número                                                                                                                                                                                                                                                                                                              |
| `batch_envelopes`                                                                                                                                             | 42 de 42 con `ParseBatch`; los 7 válidos, vueltos a armar con `EncodeBatch`, siguen válidos y son deterministas; 22 inválidos hacen fallar `EncodeBatch` con el mismo campo; 13 no se pueden expresar con los tipos de Go de `Batch` (texto donde va un número, registro que no es objeto, cuerpo que no es JSON, `schema_version` faltante que `EncodeBatch` siempre escribe…) |
| `record_cases` con `CheckRecord`                                                                                                                              | 100 de 100: mismo resultado, motivo, columna, columnas descartadas y forma canónica que la nube                                                                                                                                                                                                                                                                                 |
| `record_cases` con el serializador (incluidos los 6 de columnas excluidas)                                                                                    | Cada registro válido de un tipo conocido, vuelto a armar: mismo `id`, claves = `columns`, sin cuarentena ni columnas descartadas, y la forma canónica del vector sin lo que no viaja (en los de columnas excluidas, la del registro sin ellas)                                                                                                                                  |
| `clock_cases`                                                                                                                                                 | 11 de 11                                                                                                                                                                                                                                                                                                                                                                        |
| Lista blanca sin base: consultas de los 52 tipos                                                                                                              | Solo nombran sus columnas (más `singleton`, `support` o `reserved`), en el orden del contrato; sin `*`, `to_jsonb` ni `row_to_json`                                                                                                                                                                                                                                             |
| Integración: columnas contra el esquema                                                                                                                       | 52 tablas: `columns` + `excluded` = columnas reales, con tipo y obligatoriedad                                                                                                                                                                                                                                                                                                  |
| Integración: llaves                                                                                                                                           | La llave de `ReadPage` = la llave primaria de `pg_index` en las 52; `sequence` única en los dos libros                                                                                                                                                                                                                                                                          |
| Integración: cada columna se convierte                                                                                                                        | 104 copias (`CREATE TEMP TABLE … LIKE`, llenas y con nulos, con las excluidas y prohibidas también llenas): 1350 columnas comprobadas una por una con su formato; por página, por `sequence` y por `id` (incluido `Missing` y la identidad de soporte en `Withheld`)                                                                                                            |
| Integración: instalación de prueba                                                                                                                            | 45 registros de 18 tipos, por páginas de 2 y por `id`, iguales; ningún secreto (contraseña, PIN, secreto de la terminal) en `data`; el usuario y el rol de soporte no viajan                                                                                                                                                                                                    |
| `SignCloud`: rechazos                                                                                                                                         | 24 mensajes que no son de la nube (22 armados y los 2 de licencias de los vectores negativos) → `ErrNotCloudMessage`; par de otra instalación → `ErrCloudPairMismatch`; copiada, sin huella, sin llave y sin identidad → sus tres errores; después de `SwitchInstallation`, firma con la identidad nueva y rechaza el mensaje de la anterior                                    |
| `gofmt`, `go vet ./...`, `go vet -tags=integration` (paquetes tocados), `GOOS=windows GOARCH=amd64 go build ./...` y `go vet` (con y sin `-tags=integration`) | Sin hallazgos                                                                                                                                                                                                                                                                                                                                                                   |
| `./scripts/dev.sh format` y `format-check`; `node scripts/sync-metadata.mjs --check`                                                                          | Sin cambios; salida 0                                                                                                                                                                                                                                                                                                                                                           |

### No comprobado

- El serializador contra datos de operación reales (ventas, cobros, cortes, historial importado): la prueba usa
  copias de cada tabla con valores de ejemplo y una instalación de prueba. Lo cubren las fases C y F.
- El costo de `ReadByID` y `ReadPage` en tablas grandes y en una computadora de restaurante.
- Los valores fuera del contrato (N1-A-D3) no existen en la base de prueba: su forma se probó en memoria.

---

## Fase B: tabla de salida, disparadores, estado, cola de lotes e historia de las cancelaciones (§3 y §5)

Rama `etapa-n1-b`. Sin datos reales: todo corre en bases desechables.

### Qué se hizo

**Migración `backend/migrations/0033_nube_envio.sql`, sección «Fase B»** (las demás fases agregan la suya al final):

| Objeto                             | Qué es                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| ---------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `app.cloud_outbox`                 | La tabla de salida (guía 4.2, C1): `position bigint GENERATED ALWAYS AS IDENTITY` (llave), `xid xid8 NOT NULL DEFAULT pg_current_xact_id()`, `record_type text`, `record_id text`, `deleted boolean NOT NULL DEFAULT false`; índice `cloud_outbox_xid_idx (xid)`. Sin candado y sin CHECK                                                                                                                                                  |
| 7 funciones `app.cloud_outbox_*()` | Una por regla de id de `record-types.json`: `cloud_outbox_fixed_id(tipo, id)`, `cloud_outbox_by_id(tipo)` (`NEW.id::text`), `cloud_outbox_by_code`, `cloud_outbox_by_account_id`, `cloud_outbox_by_adjustment_id`, `cloud_outbox_by_shift_id` y `cloud_outbox_by_item_warehouse` (`item_id::text                                                                                                                                           |     | ':' |     | warehouse_id::text`). Solo un INSERT en la tabla de salida, con el id del renglón viejo al borrar |
| 97 disparadores en 42 tablas       | `cloud_outbox_insert`, `cloud_outbox_update` y `cloud_outbox_delete`, todos `AFTER … FOR EACH ROW`. 27 tablas que cambian × 3; 14 que solo se agregan × 1 (solo INSERT); `restaurant_item_units` × 2 (`unit_cancellation`). Ninguno en las once `legacy_*` que solo se agregan                                                                                                                                                             |
| `app.cloud_state`                  | Una fila (`singleton`): `cloud_url`, `link_id`, `branch_name`, `account_name`, `linked_at`, `seed uuid NOT NULL DEFAULT gen_random_uuid()`, `epoch` (CHECK con la forma del contrato), `previous_snapshot pg_snapshot`, `history_started_at`, `history_table`, `history_after jsonb`, `history_sent_records`, `history_completed_at`, `live_next_sequence` y `history_next_sequence` (desde 1), `updated_at`. La migración inserta la fila |
| `app.cloud_batches`                | La cola de lotes: `stream` (`live`/`history`), `sequence` (llave con `stream`), `batch_id uuid` único, `epoch`, `body bytea` (los bytes exactos sin comprimir), `outbox_positions bigint[]`, `created_at`                                                                                                                                                                                                                                  |
| `app.cancellation_lines`           | La historia de las cancelaciones: una fila por cancelación y por versión. Ver el diseño abajo                                                                                                                                                                                                                                                                                                                                              |

**Go:**

- `operations/queries.go`: `recordEvent` (lo que hacía `event`, y devuelve el id del evento); `event` lo llama.
- `operations/cancellation_lines.go` (nuevo): `recordCancellationLines(eventID, accountID, []cancelledVersion)`, un solo
  INSERT con la mesa y la unión leídas en la misma transacción (`tableunions.UnionIDSQL`/`UnionNameSQL`).
- `operations/cancellations.go` (`item.cancelled`), `amendments.go` (`item.modified`, solo si retiró unidades) y
  `account_cancellation.go` (`account.cancelled`, una fila por versión de `before.lines`, antes de `SettleEmpty`).
- `reports/cancellations.go`: «Modificaciones de cantidades» toma la mesa y la unión de la fila (`changedPlaceSQL`);
  sin fila, la receta de siempre (`placeAt`).
- Esquema 33 en `config/product.json`, `backend/internal/product/metadata.json` y `desktop/src/generated/product.json`.

**Pruebas nuevas:**

- `database/stagen1_upgrade_test.go` (`TestStageN1Upgrade`): de 32 a 33 con los datos de la K1.1, la M1 y la L2; nada
  de lo anterior cambia, todo existe, las restricciones de las cuatro tablas, y un cambio después de migrar escribe su
  renglón. `stage9h_upgrade_test.go` excluye las cuatro tablas nuevas de su conteo.
- `database/cloud_outbox_test.go`: `TestCloudOutboxTriggersMatchRecordTypes` (introspección de `pg_trigger` contra
  `record-types.json`) y `TestCloudOutboxTriggerBehavior` (14 casos con SQL directo).
- `database/cloud_append_only_test.go` (sin base): `TestCloudAppendOnlyTablesNeverUpdated` y
  `TestAppendOnlyWritesDetector`.
- `operations/stagen1_cancellation_history_test.go` (`TestStageN1CancellationHistory`).
- `operations/stagen1_trigger_cost_test.go` (`TestStageN1TriggerCost`, opt-in con `ADEL_N1_TRIGGER_COST=1`).

### La historia de las cancelaciones (para las fases C y D)

`app.cancellation_lines`, una fila por **(evento, versión)**:

| Columna                                                                     | Qué es                                                                                           |
| --------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------ |
| `event_id uuid` → `restaurant_events(id)`                                   | El evento que canceló (`item.cancelled`, `item.modified` o `account.cancelled`)                  |
| `version_id uuid`, `item_id uuid` → `restaurant_item_versions(id, item_id)` | La versión con que se cancelaron las unidades (en `item.modified`, la **anterior**) y su partida |
| `account_id uuid` → `restaurant_accounts(id)`                               | La cuenta                                                                                        |
| `quantity_before integer`                                                   | Unidades activas **de esa versión** en la cuenta antes del cambio (corrección 1)                 |
| `unit_ids uuid[]`                                                           | Las unidades canceladas de esa versión en ese evento (1 ≤ cuántas ≤ `quantity_before`)           |
| `table_id`, `table_name`, `table_union_id`, `table_union_name`              | La mesa y la unión de ese momento, sin llave (NULL si no había)                                  |
| `created_at`                                                                | La hora de la transacción                                                                        |

Llave `(event_id, version_id)`; índice `cancellation_lines_version_idx (version_id)`.

**De la unidad a su fila:** `JOIN app.cancellation_lines l ON l.version_id = u.version_id AND u.id = ANY(l.unit_ids)`.
Una unidad cancelada conserva su `version_id` (no vuelve a cambiar), y una versión tiene pocas filas, así que basta el
índice por versión; no hace falta un índice GIN ni tocar `restaurant_item_units`. Una unidad cancelada sin fila es
anterior a la etapa: la Fase D usa la receta de la guía 12.1 (los eventos y `placeAt`).

**El renglón de salida de la unidad:** `restaurant_item_units` escribe `('unit_cancellation', <id de la unidad>)` al
pasar a `cancelled`, en la misma transacción que la fila de la historia: la misma instantánea del envío ve las dos.

### Decisiones

- **N1-B-D1. Una función por regla de id, con el tipo como argumento.** El id se arma con acceso directo a la columna
  (`NEW.id::text`, `NEW.code`, `NEW.item_id::text || ':' || NEW.warehouse_id::text`): sin `to_jsonb(NEW)` ni SQL
  dinámico, que costarían en cada venta y podrían fallar. `restaurant_item_units` reutiliza `cloud_outbox_by_id` con
  el tipo `unit_cancellation`.
- **N1-B-D2. El filtro de UPDATE es la cláusula WHEN, sin `UPDATE OF`.** `WHEN ((OLD.c1, …) IS DISTINCT FROM (NEW.c1,
…))` con exactamente las `columns` del tipo: PostgreSQL la evalúa sin llamar a la función, sobre el renglón final.
  `UPDATE OF` se descartó porque no dispara si un disparador BEFORE cambia una columna que viaja sin que esté en el
  SET. La comparación es por valor: en `jsonb`, 1.0 y 1.00 son iguales (solo importaría en `legacy_import_batches.counts`,
  que son enteros); los `numeric` del contrato tienen escala fija.
- **N1-B-D3. La identidad de soporte** se filtra en el WHEN de los tres disparadores de `users` y `roles`
  (`NOT NEW.support`, `NOT OLD.support` al borrar; `reserved` en `roles`): es una columna del propio renglón.
- **N1-B-D4. `restaurant_item_units` lleva dos disparadores:** UPDATE con `OLD.state <> 'cancelled' AND NEW.state =
'cancelled'` e INSERT con `NEW.state = 'cancelled'` (hoy ninguna unidad nace cancelada; así ningún camino futuro lo
  olvida). Una unidad que ya estaba cancelada no vuelve a escribir.
- **N1-B-D5. La tabla de salida no tiene CHECK** (ni de forma del id ni del tipo): un valor que la nube no aceptara se
  resuelve al enviarlo, nunca haciendo fallar la venta.
- **N1-B-D6. La historia, por evento y versión con `unit_ids`**, como pide el encargo: es el renglón de «Modificaciones
  de cantidades» y el par que agrupa la nube (contrato 10.1). Se guardan `item_id` y `account_id` (deducibles, pero
  baratos) para que la Fase D y el reporte no busquen. Llaves foráneas solo hacia el evento, la cuenta y la versión,
  que nunca se borran: «Quitar datos de prueba» busca llaves hacia productos, variantes, categorías, estaciones e
  impresoras, así que no la encuentra. Se escribe con un solo INSERT (`jsonb_array_elements` de las versiones) después
  del evento (`recordEvent` devuelve su id); en `item.modified` solo si retiró unidades.
- **N1-B-D7. El reporte toma de la fila solo la mesa y la unión.** Las cantidades siguen con la receta de siempre:
  coinciden con `quantity_before` por construcción (la prueba lo comprueba: 3, 4, 3 y 2). La fila se busca por
  `event_id` y la versión de las unidades retiradas: en `item.modified` es `before.version_id` (el `after.version_id`
  del evento es la versión nueva).
- **N1-B-D8. El esquema 33 se fija ya** en los tres metadatos, como la Fase B de la L2: las pruebas de subida exigen
  que la última migración sea la del producto. La versión 0.20.0 queda para la Fase H.
- **N1-B-D9. El estado y la cola, con lo mínimo y sus invariantes:** `epoch` y `cloud_batches.epoch` con la forma del
  contrato (`[A-Za-z0-9._:-]{1,128}`), secuencias desde 1, `batch_id` único, una sola fila. La dirección y la
  vinculación sin CHECK cruzados (la Fase E decide cómo guarda el estado «desvinculada»). Las fases C, D y E agregan
  sus columnas.
- **N1-B-D10. La guarda de los que solo se agregan revisa el código de `backend/` sin las pruebas** (que fechan hacia
  atrás filas de su base desechable, por ejemplo `UPDATE app.payments SET created_at`) **y las migraciones desde la
  0033**. Busca `UPDATE`/`MERGE INTO` y `INSERT … ON CONFLICT … DO UPDATE` sobre las 25 tablas, sin comentarios.
- **N1-B-D11. La prueba de introspección también compara `columns` más `excluded` con las columnas reales** de cada
  una de las 52 tablas: una columna nueva en una tabla del contrato obliga a decidir si viaja.
- **N1-B-D12. El costo «sin la 0033» se mide con los disparadores desactivados** (`ALTER TABLE … DISABLE TRIGGER`),
  alternando bloques en la misma base: una venta no toca la historia de las cancelaciones, lo único más de la 0033 en
  su camino.

### Pruebas (resultado real)

Todas con `iso.sh` (clúster aislado 55499, base desechable, `-race`) salvo donde se dice.

| Prueba                                                                                                                                                        | Resultado                                                                                                                                                                                                                                |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `TestCloudAppendOnlyTablesNeverUpdated` y `TestAppendOnlyWritesDetector` (`go test`, sin base)                                                                | PASS (revisó más de 300 archivos de Go y las migraciones desde la 0033; ningún hallazgo)                                                                                                                                                 |
| `TestStageN1Upgrade`, `TestCloudOutboxTriggersMatchRecordTypes`, `TestCloudOutboxTriggerBehavior` (14 casos) y `TestStage9HUpgrade`                           | PASS                                                                                                                                                                                                                                     |
| La prueba de introspección contra una migración alterada a propósito (sin `short_name` en el filtro de `users`; un disparador en `legacy_sales`)              | Falla en los dos casos, con el mensaje de cada uno; la migración se restauró                                                                                                                                                             |
| Paquete `internal/database` completo (todas las subidas desde esquemas viejos)                                                                                | `ok` 24.7 s                                                                                                                                                                                                                              |
| `TestStageN1CancellationHistory` (operations)                                                                                                                 | PASS                                                                                                                                                                                                                                     |
| Paquete `internal/operations` completo                                                                                                                        | `ok` 962.8 s                                                                                                                                                                                                                             |
| Paquete `internal/reports`                                                                                                                                    | `ok` 152.4 s                                                                                                                                                                                                                             |
| Paquete `internal/reports/operational`, solo                                                                                                                  | `ok` 43.5 s. Falló (503 en `devices/invitations`) solo cuando corrió con `./internal/reports/...`, a la vez que `reports` en la misma base: las dos borran el esquema                                                                    |
| Paquete `internal/administration` (incluye «Quitar datos de prueba»)                                                                                          | `ok` 323.0 s                                                                                                                                                                                                                             |
| Paquete `internal/legacyimport`                                                                                                                               | La primera corrida falló en `TestLegacyManagerAnalyzesAndImportsPackages` (`LEGACY_UPLOAD_BUSY` al cancelar una carga, con operations corriendo en paralelo); la segunda, `ok` 14.3 s. No se investigó más: no escribe nada de la Fase B |
| Paquetes `internal/payments` y `internal/catalog`                                                                                                             | `ok` 2.1 s y 20.6 s                                                                                                                                                                                                                      |
| `gofmt`, `go vet ./...`, `GOOS=windows GOARCH=amd64 go build ./...` y `GOOS=windows go vet` (con y sin `-tags=integration`) de operations, reports y database | Sin hallazgos                                                                                                                                                                                                                            |
| `./scripts/dev.sh format` y `format-check`                                                                                                                    | Sin cambios; «All matched files use Prettier code style!»                                                                                                                                                                                |

**El costo** (`TestStageN1TriggerCost`, sin `-race`, en un clúster propio en 127.0.0.1:55498 con `fsync`,
`synchronous_commit` y `full_page_writes` encendidos, PostgreSQL 18.6, esta Mac; borrado al terminar). Una venta
típica con la API real (abrir la cuenta en una mesa con 2 hamburguesas y 2 refrescos, enviarla a cocina y cobrarla
completa), 240 ventas por modo en 12 bloques alternados, después de 20 de calentamiento. Deja **11 renglones de
salida por venta**.

| Corrida | Con disparadores (mediana / media) | Sin disparadores (mediana / media) | Diferencia de la mediana |
| ------- | ---------------------------------- | ---------------------------------- | ------------------------ |
| 1       | 26.24 / 26.57 ms                   | 26.23 / 26.55 ms                   | +10 µs (0.0 %)           |
| 2       | 25.90 / 27.45 ms                   | 25.74 / 25.95 ms                   | +160 µs (0.6 %)          |
| 3       | 26.08 / 25.79 ms                   | 26.19 / 26.13 ms                   | −110 µs (−0.4 %)         |

La diferencia queda dentro del ruido de la medición. Por renglón, dentro de PostgreSQL (5000 renglones por sentencia,
mediana de 7, igual en las tres corridas): **INSERT 3.9 µs, UPDATE de una columna que viaja 5.5 µs, UPDATE sin
cambios 0.5 µs** (solo la cláusula WHEN). Unos 11 × 5 µs ≈ 55 µs por venta, contra unos 26 ms.

### No comprobado

- El costo en una computadora de restaurante (más lenta, o con disco mecánico) y con varias terminales escribiendo a
  la vez: solo se midió en esta Mac, una venta a la vez.
- La fila de la historia y el renglón de salida con un respaldo restaurado (`pg_dump`/`pg_restore` de la 0033): la
  restauración crea los disparadores después de los datos, así que no deberían dispararse, pero no se probó aquí.
- Las pruebas de integración en Windows (solo se compiló y se pasó `go vet` con `GOOS=windows`).
- La falla intermitente de `TestLegacyManagerAnalyzesAndImportsPackages` no se reprodujo sobre `main`.
- `cloud_state` y `cloud_batches` solo se probaron con SQL directo (sus restricciones): ningún código los usa todavía
  (fases C, D y E).
- La guarda de los que solo se agregan busca SQL literal: no ve una sentencia armada por partes en tiempo de ejecución.

### Fusión de las fases A y B (coordinador)

- `etapa-n1-a` (`4728c52c`) entró en `etapa-n1` por avance rápido y `etapa-n1-b` (`62b97bdf`) con la fusión `f7f812c8`. Después de fusionar: `sync-metadata --check` coherente, `go build ./...` y `go vet` de los paquetes tocados limpios, y con `iso.sh` `cloudsync/contract` y `database` pasan.
- **N1-D6. Una prueba de la L2 con fecha fija.** `TestAcceptUnlockWithTheDatabase` (`internal/licensing`) falla también en `main` (`0b96cb53`), sin ningún cambio de la N1: usa una hora fija, el 5/12/2026, que ya pasó en el reloj real. Se corrige aparte en la Fase T (solo las pruebas, si el producto es correcto).

## Fase T · La prueba con fecha fija de la L2 (`TestAcceptUnlockWithTheDatabase`)

Rama `etapa-n1-t`, commit `508c203b` (solo pruebas; los tres archivos tocados eran iguales a `main`, `0b96cb53`, antes
del commit).

### La causa

`TestAcceptUnlockWithTheDatabase` (`backend/internal/licensing/unlockaccept_integration_test.go`, etapa L2) fallaba
también en `main`: el `previous_trusted_time` guardado salía con la hora real (07/12/2026) en lugar de `unlockFuture`
(05/12/2026 12:00 UTC, `unlockaccept_test.go:94`).

- La migración 0002 deja un registro en `app.audit_events` (`support.identity_reserved`) con
  `occurred_at DEFAULT now()`: la hora real de PostgreSQL al migrar la base de la prueba.
- En el primer arranque el gestor no tiene `estado.json` ni la copia de la base, así que toma la última actividad de la
  auditoría (`latestActivityQuery`, `max(occurred_at)`) como semilla de la última hora confiable (L1-D15;
  `readDatabaseTime` y `applyDatabaseTimeLocked` en `manager.go`).
- La prueba adelanta la hora confiable a `unlockFuture` con el reloj simulado y la hora confiable es el máximo: hasta el
  04/12 la semilla (hora real) era menor y la hora confiable quedaba en `unlockFuture`; desde el 05/12 a las 12:00 UTC
  la semilla es mayor, la hora confiable queda en la hora real y eso es lo que el desbloqueo reemplaza y guarda.

El producto es correcto: la semilla de la auditoría es la regla L1-D15 y lo guardado es la hora que de verdad se
reemplazó. Es la misma causa que K11-D23 (`TestDatabaseTrustedTimeCopy`, caducada el 26/11/2026).

### La corrección (solo pruebas)

- `datapresence_integration_test.go`: `testDatabaseInHarnessTime` es `testDatabase` con la actividad de la migración
  en el tiempo simulado del arnés (`harnessMigratedAt`, 21/11/2026 11:00 UTC: una hora antes del primer arranque de
  `newHarness`). Comprueba con `LatestActivity` que la base no queda con ninguna hora real.
- `unlockaccept_integration_test.go` (`TestAcceptUnlockWithTheDatabase`) y el subtest «importar un desbloqueo de hora»
  de `TestManagerWritesDoNotWaitForRequestConnections` (`manager_pool_integration_test.go`) la usan. Ese subtest no
  fallaba (no compara la hora reemplazada), pero desde el 05/12 su preparación ya no era la que describe: la hora
  confiable adelantada era la real, no `unlockFuture`. Las dos preparaciones comprueban ahora también que la hora
  confiable quedó en `unlockFuture`.

**N1-T-D1. La actividad de la migración pasa al tiempo simulado, en lugar de fechas relativas.** La regla de K11-D23
(CLAUDE.md, «Fechas en las pruebas») pide horas relativas a la hora actual cuando una prueba se compara con la actividad
real de la base. Aquí no sirve sin rehacer el arnés: la licencia `cloud-by-plan` y los desbloqueos de prueba tienen
fechas firmadas fijas (`vectors.json` y `unlockIssuedAt`) que comparten las pruebas unitarias. Quitar la hora real de
la base cumple el mismo fin (la prueba ya no se compara con la hora real) y deja la prueba determinista. Sugerencia
para el coordinador: la regla de CLAUDE.md podría admitir esta segunda forma.

### Otras fechas fijas revisadas (`licensing`, `licenseseats`, `administration`)

Ninguna otra prueba de licencia combina una fecha fija con una fuente de la hora real:

- Las de integración de `administration` (`license_*_acceptance_test.go`, `license_acceptance_test.go`) y de
  `licenseseats` ya usan horas relativas a `time.Now()`; `licenseseats` no tiene fechas fijas.
- Las fechas de diciembre de 2026 a 2027 de las pruebas unitarias van con el reloj simulado (`harness`,
  `licensingtest.Clock`) y sin base o con la base simulada (`fakeDatabase`): `features_test.go:34` (16/12/2026),
  `manager_test.go:626-629` (16 y 21/12/2026), `review_l2_test.go:27-83` (01/12/2026 a 20/01/2027),
  `review_r1_defects_unix_test.go:29` (10/01/2027), `clock_test.go:72` (formato de 03/01/2027),
  `unlockaccept_test.go:94` y `:335-338` (01 a 05/12/2026), `administration/license_cloud_test.go:64` (23 y
  28/12/2026), `administration/review_l2_unlock_test.go:26` (01/12/2026). No caducan.
- Los gestores de prueba sin `Now` (`manager_test.go:601`, `:755`, `:786`, `client_test.go:73`) esperan errores que no
  dependen de la hora; el servidor simulado (`licensetest`) firma con fechas relativas a su reloj.
- En el código del producto de `licensing` y `licenseseats` la hora real solo se lee en `parseRetryAfter`
  (`client.go:681`, la espera de un `Retry-After` con fecha HTTP, correcto) y en el reloj con desfase de las pruebas
  (`testclock.go`).

### Pruebas (resultados reales, clúster aislado 55499, etiqueta `ft`)

- Antes de la corrección, `licensing` completo: falla solo `TestAcceptUnlockWithTheDatabase` (línea 87,
  `PreviousTrustedTime` con la hora real); `licenseseats`: `ok`.
- Con la corrección, quitándola a propósito (cambio temporal, no commiteado): las dos preparaciones reforzadas fallan
  con la hora real (`unlockaccept_integration_test.go:75` y `manager_pool_integration_test.go:183`). Restaurada.
- Con la corrección (`508c203b`), cada paquete en su propia base: `licensing` completo `ok` (23,5 s); `licenseseats`
  completo `ok` (5,6 s); `administration -run 'License|Seat|Unlock|Clock'` `ok`, 13 pruebas de primer nivel, todas
  PASS (38,3 s).
- `gofmt -l` vacío, `go vet ./...`, `go vet -tags=integration ./internal/licensing/`, `GOOS=windows GOARCH=amd64 go
build ./...` y `GOOS=windows` vet de `licensing` (con y sin `-tags=integration`): sin errores.
- `./scripts/dev.sh format` (sin cambios) y `./scripts/dev.sh format-check`: correctos.
- Nota para otras fases: `iso.sh` crea una sola base por invocación. Dos paquetes de integración en la misma invocación
  corren en paralelo sobre esa base y cada uno la borra y la vuelve a migrar (`DROP SCHEMA app`); salen fallas falsas
  («relation app.devices does not exist», «deadlock detected»). Un paquete por invocación, o `-p 1`.

### No comprobado

- No se corrió el resto de los paquetes de integración ni las pruebas de Windows (solo `GOOS=windows` build y vet).

---

## Fase D: registros propios (`unit_cancellation`, `open_accounts`, `ledger_checkpoint`) y cuándo toca cada corte

Rama `etapa-n1-d` (sobre A + B fusionadas, `f7f812c8`), último commit `52f2eb62`. Sin sección en la migración 0033: el
paquete solo lee.

### Qué se hizo

| Archivo                                          | Qué                                                                                                                                                                                                                           |
| ------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `backend/internal/cloudsync/records/doc.go`      | Reglas del paquete: solo lee con la `pgx.Tx` que recibe (la `REPEATABLE READ READ ONLY` del envío), ningún candado, ninguna escritura, nada de red; «data» solo con `contract.EncodeData`; no importa `engine` ni `cloudsync` |
| `records/cancellations.go`                       | `UnitCancellations`, `UnitCancellationPage`, `CountUnitCancellations`: un `unit_cancellation` por unidad cancelada, con los 28 campos del contrato §10.1                                                                      |
| `records/open_accounts.go`                       | `OpenAccounts`: la foto de «En curso» con `payments.AccountStandingSQL` y su huella                                                                                                                                           |
| `records/checkpoint.go`                          | `Checkpoint` (cuatro tablas de dinero más el conteo que pida el motor) y `LegacyCheckpoint` (lote vigente del historial)                                                                                                      |
| `records/schedule.go`                            | `DailyOffset`, `DailyCheckpointDue`, `StartupCheckpointDue`                                                                                                                                                                   |
| `backend/internal/tableunions/sql.go`            | `UnionIDAtSQL`: el id de la unión de una mesa en un instante, con la misma regla que `UnionNameAtSQL`                                                                                                                         |
| `records/schedule_test.go`                       | Retraso fijo contra los tres ejemplos del simulador de la nube; la hora del corte diario (zona, inicio a las 23:30, adelanto de horario); el de arranque                                                                      |
| `records/fixture_integration_test.go`            | Fixture propio: base desde cero y la API real (`administration.Service` por HTTP), como el de `reports`                                                                                                                       |
| `records/cancellations_integration_test.go`      | Los tres caminos, dos versiones activas, uniones, la receta sin historia, los dos reportes y la unidad sin evento                                                                                                             |
| `records/snapshot_integration_test.go`           | `open_accounts` contra «En curso» y el cajero, la huella, el corte contra conteos y sumas a mano, su instantánea, el historial y el corte diario desde la base                                                                |
| `scripts/database.py`, `scripts/windows/dev.mjs` | `./internal/cloudsync/records` en las listas de integración                                                                                                                                                                   |

**`unit_cancellation`.** Producto, código, variante y categoría con la receta del libro de ventas
(`payments/recognition.go`: `quote_line` de la versión de la unidad y `pricing_snapshot` del pedido de esa versión, leído
una vez por pedido y producto); importes, `cancelled_at` y `released_to_kitchen` de las tablas; motivo, autor, terminal,
`authorized_by` y `event_kind` del evento. `event_id`, `quantity_before` (por versión), la mesa y la unión salen de
`app.cancellation_lines` (Fase B, unida por `version_id` y la unidad en `unit_ids`); sin fila, de la receta de
«Modificaciones de cantidades»: el último evento de la cuenta que nombra la unidad, `before.units` (`item.modified`), el
renglón de `before.lines` de su versión (`account.cancelled`) o `restaurant_operations.response` más las retiradas
(`item.cancelled`); la mesa actual de la cuenta y la unión de la hora del evento.

### Decisiones

- **N1-D-D1. Las firmas son las de `interfaces.md`, sin cambios.** Todas reciben `pgx.Tx`. `UnitCancellations`,
  `Checkpoint` y `LegacyCheckpoint` devuelven registros con `Version: 1` (solo se agregan); `OpenAccounts`, con
  `Version: 0` (la pone el motor).
- **N1-D-D2. La unión de la hora del evento con un fragmento nuevo, `tableunions.UnionIDAtSQL`.** Para que el id y el
  nombre de la unión de una cancelación anterior a la etapa digan la misma unión que `UnionNameAtSQL` (la que muestra el
  reporte). Solo se agrega una función; nada existente cambia.
- **N1-D-D3. Una unidad cancelada sin evento viaja igual, con los campos del evento en null.** No la deja ningún camino
  (RC2 §3), pero si existiera, omitirla haría que el conteo del corte no cuadrara por una razón invisible, e inventar
  los campos está prohibido. Así la nube la pone en cuarentena (`missing_column`), que es la señal del defecto, y el
  conteo sigue siendo el de las unidades canceladas (barato y exacto).
- **N1-D-D4. «Reabierta» y «Pagada sin entregar» se copian de `reports/sales_progress.go`** en lugar de importar el
  paquete de reportes desde el envío. La prueba compara la foto con los filtros «Reabiertas» y «Pagadas sin entregar» del
  reporte, así que una divergencia falla. `total`, `paid`, `balance` y `units` sí son `payments.AccountStandingSQL`.
- **N1-D-D5. El corte lleva las sumas que sugiere la guía §11**: `sales_recognitions` `net` y `tax` con
  `max_sequence` (0 con el libro vacío, como lo calcula la nube), `payments` `amount` y `tip`, `payment_refunds`
  `amount` y `cash_movements` `net_amount`. Las sumas son la suma de PostgreSQL con `::text` (exactas, sin exponente).
  `countTypes` son nombres de tipos del contrato: los repetidos y las cuatro de dinero cuentan una vez; se acepta
  cualquier tipo que copie una tabla y `unit_cancellation`; `open_accounts`, `ledger_checkpoint` o un nombre
  desconocido son un error del programa. `users` y `roles` sin la identidad de soporte (la regla del serializador del
  contrato, copiada porque es interna de `contract`; la prueba la compara con `ReadPage`). Una tabla `legacy_*` con
  `batch_id` se cuenta solo en el lote vigente (`status = 'completed'`), contra lo que la nube la compara.
- **N1-D-D6. El corte del historial lleva el `batch_id` del lote vigente** (como el simulador de la nube): la nube
  compara exactamente las filas de ese lote, aunque no se hayan reenviado en esta época. Sumas `net` y `tax`
  (`legacy_sales_recognitions`) y `amount` (`legacy_payments`); sin `max_sequence`. `ok=false` si no hay lote vigente.
- **N1-D-D7. El corte diario toca si el último corte (de cualquier clase) es anterior al momento diario más reciente
  que ya pasó**: el inicio del día comercial de ahora (`businessday`, con los cambios de horario) más el retraso, o el
  del día anterior si el de hoy no ha llegado. Así un corte de arranque o de carga después de esa hora cuenta como el
  del día, y uno que no salió ayer sale en cuanto se puede. Sin ningún corte, los dos (`DailyCheckpointDue` y
  `StartupCheckpointDue`) dicen que toca; el de arranque, solo con más de 24 horas exactas.
- **N1-D-D8. La huella de `open_accounts`** es el SHA-256 de «data» con `taken_at` fijo en el instante cero; las cuentas
  van por apertura y id, así que la misma foto da los mismos bytes.
- **N1-D-D9. Ids y páginas de `unit_cancellation`.** Un id que no es un UUID en minúsculas es `ErrInvalidRecordID`
  (como `ReadByID`); los repetidos cuentan una vez, en el orden pedido. La página sigue la llave primaria desde el
  cursor (dos consultas, sin `$1 IS NULL OR`); cada unidad leída produce un registro, así que una página corta es la
  última. Sin índice nuevo: el recorrido completo pasa una vez por la llave primaria.

### Pruebas (resultados reales)

- `go test -count=1 ./internal/cloudsync/records`: `ok` (`TestDailyOffsetMatchesTheCloudSimulator` con 14, 107 y 7
  minutos del simulador, `TestDailyCheckpointDue`, `TestStartupCheckpointDue`). `./internal/tableunions` y
  `./internal/cloudsync/contract`: `ok`.
- `iso.sh … fd ./internal/cloudsync/records -count=1 -v` (con `-race`, clúster aislado 55499): **PASS**, 12.8 s.
  - `TestStageN1UnitCancellations`: los tres caminos por las rutas reales (cancelar en una unión y mover la cuenta;
    reducir hamburguesas con variante y mover la cuenta; cancelar una cuenta con la misma partida en dos versiones
    activas, 3 y 2, en una unión); una cancelación sin fila de historia; una para llevar programada (sin liberar a
    cocina). Todos los campos contra la base; por id (repetidas, inexistente, activa) y por páginas de 4 con el mismo
    resultado; ninguno a cuarentena ni con columnas descartadas. Coinciden renglón por renglón con «Modificaciones de
    cantidades» (un renglón por `event_id` y `version_id`: cantidad anterior, nueva, diferencia, importe, lugar,
    motivo, quién, terminal, liberadas) y con «Productos cancelados». Sin ninguna fila de historia, la receta da el
    mismo evento, versión y cantidad anterior en los tres caminos, la mesa actual y la unión de la hora del evento, y
    sigue coincidiendo con el reporte. La unidad sin evento viaja con null y cae en `missing_column`.
  - `TestStageN1OpenAccountsAndCheckpoint`: foto vacía (`"accounts":[]`); cinco cuentas abiertas (abonada, en una
    unión, para llevar pagada sin entregar, reabierta por una devolución, para llevar sin cobro) y una cerrada fuera;
    lugar, unidades, total, pagado y saldo iguales a «En curso» y a `payments/accounts/{id}`; los filtros «Reabiertas»
    y «Pagadas sin entregar» dan las mismas cuentas. La huella no cambia con otra hora ni con cambios ajenos, sí con un
    abono y al cerrar una cuenta. El corte cuadra con conteos y sumas hechos en Go renglón por renglón, `max_sequence`
    y el conteo de `users`, `roles` y `restaurant_accounts` igual a lo que viaja por `ReadPage` (sin `sa`); en la misma
    transacción no ve un pago ni una cancelación de otra terminal, y en una nueva sí. El historial: sin lote,
    `ok=false`; con un lote reemplazado (sus filas dejadas a propósito) y uno vigente, cuenta y suma solo el vigente con
    su `batch_id`. El corte diario lee la hora de inicio y la zona: 06:47 en Monterrey por omisión; 08:17 en Tijuana con
    inicio a las 06:30. Ninguna llamada tomó candados consultivos (comprobado en `pg_locks` dentro de cada transacción).
- `go vet ./...`, `GOOS=windows GOARCH=amd64 go build ./...`, `GOOS=windows go vet` de `records` y `tableunions` (con y
  sin `-tags=integration`): sin errores. `./scripts/dev.sh format` y `format-check`: limpios; md5 de `docs/etapas/`
  igual antes y después.

### No comprobado

- El rendimiento con volumen: una página de 5000 `unit_cancellation` lee el `pricing_snapshot` una vez por pedido
  distinto; el corte recorre las cuatro tablas completas (la guía midió 0.25 a 0.64 s con 2.85 millones de renglones,
  no aquí).
- El atraso de horario (la hora repetida) en el corte diario: solo se probó el adelanto; la regla es la de
  `businessday`.
- El uso desde el motor (Fase C) y el trabajo de envío (Fase E), y la comparación real de la nube (resultado `match`):
  queda para la Fase F contra la nube local.
- Windows: solo compilación y `vet` desde macOS.

---

## Fase C: lectura por diferencia de instantáneas, carga inicial por partes y época (§4)

Rama `etapa-n1-c` (con `etapa-n1` fusionada después de la Fase D). Sin datos reales: todas las pruebas usan una
instalación de prueba en bases desechables del clúster aislado 127.0.0.1:55499.

### Qué se hizo

| Archivo                                                                              | Qué                                                                                                                                                                                                                                                                                                                                                                                          |
| ------------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `backend/migrations/0033_nube_envio.sql`, sección «Fase C»                           | `cloud_state`: `legacy_batches_complete text[]`, `epoch_started_at`, `epoch_reason`, `history_total_records`, `history_multi_page text[]`, `history_last_page_at`, `checkpoint_after_history`, `last_checkpoint_at`, `open_accounts_version`, `open_accounts_hash`, `last_accepted_at`. `cloud_batches`: `id` (identidad, única), `record_count` (0 a 5000) y `complete` (solo en `history`) |
| `internal/cloudsync/epoch`                                                           | `Compute` (la receta de `catalog.Epoch` con la semilla de `cloud_state`, sin tocar `catalog_epoch`) y `RenewSeed`                                                                                                                                                                                                                                                                            |
| `internal/legacyimport/write.go`                                                     | `epoch.RenewSeed` en la transacción de la importación, antes de los locks de la operación (sugerencia 5)                                                                                                                                                                                                                                                                                     |
| `internal/cloudsync/engine`                                                          | El motor: `State`, `Link`, `Unlink`, `SetLegacyComplete`, `CheckEpoch`, `NewEpoch`, `PurgeUnlinked`, `BuildLive`, `BuildHistory`, `Pending`, `Accepted`, `Split`. Usa por omisión los registros de la Fase D (`records_default.go`, un adaptador de `internal/cloudsync/records`)                                                                                                            |
| `internal/database/stagen1_phase_c_test.go` y una línea en `stagen1_upgrade_test.go` | La subida de 32 a 33 comprueba la sección «Fase C» y que la época se calcula sobre la base actualizada                                                                                                                                                                                                                                                                                       |
| `internal/legacyimport/cloud_epoch_integration_test.go`                              | La importación cambia la época; una que falla no                                                                                                                                                                                                                                                                                                                                             |
| `scripts/database.py`, `scripts/windows/dev.mjs`                                     | `./internal/cloudsync/engine` en las listas de integración                                                                                                                                                                                                                                                                                                                                   |

**Cómo funciona el motor** (guía 4.2, 5 y 6):

- **live:** una transacción `REPEATABLE READ READ ONLY` lee el estado, comprueba la época **en su instantánea**, toma
  `S = pg_current_snapshot()`, lee los renglones de salida visibles en `S` y no en la instantánea anterior (la consulta
  de la guía), los junta por registro y arma cada uno en esa misma instantánea con el serializador de la Fase A
  (`ReadByID`): versión = posición mayor + 1 en los tipos que cambian, 1 en los que solo se agregan; los que ya no
  existen, `deleted: true` sin `data` (solo en los que cambian). `unit_cancellation` con `records.UnitCancellations`;
  la foto de las cuentas abiertas si cambió su huella; el corte que toque al final. Se parte en lotes y, **en otra
  transacción**, se guardan juntos los lotes y `S`, si el estado sigue como se leyó.
- **history:** cada lote se arma en su propia transacción `REPEATABLE READ READ ONLY` corta, cuando no hay otro lote
  `history` pendiente: páginas por llave (`ReadPage`) desde la posición guardada, de una o más fuentes, hasta 4999
  registros de datos y 4 MiB. Versión 1 en todo. El lote y la posición nueva se guardan juntos en otra transacción.
- **época:** `startEpoch` fija `S0` en una transacción `REPEATABLE READ` que en esa misma transacción calcula la época,
  descarta los lotes, borra lo que `S0` ve de la tabla de salida, guarda `S0` como la instantánea anterior, regresa
  las secuencias a 1 y reinicia la carga (sugerencia 4). La usan `Link`, `CheckEpoch` (solo si cambió), `NewEpoch`
  (con semilla nueva) y los armados cuando notan otra época en su instantánea.
- **cola:** `Accepted` borra el lote y **solo sus** renglones de salida (C14); con el lote `complete: true` cierra la
  carga y deja pendiente el corte posterior. `Split` divide para `payload_too_large`.

### Decisiones

- **N1-C-D1. La época se comprueba en la instantánea del armado.** La semilla se lee en la misma instantánea con que
  se leen los registros (live y cada página de la carga); si la época calculada no es la guardada, no se arma nada y
  empieza la época nueva. Así ningún lote sale con la época anterior y datos de una importación que ya cambió la
  semilla. `startEpoch` calcula la época en la misma transacción que fija `S0`.
- **N1-C-D2. Guardar solo si el estado no cambió.** El paso de guardar (otra transacción, como pide la guía) toma la
  fila del estado `FOR UPDATE` y compara la época, la instantánea anterior y la secuencia (live) o la posición de la
  carga (history); si cambió (vincular, desvincular, otra época, otro proceso), descarta lo armado y el ciclo
  siguiente vuelve a leer. Las transacciones que escriben llevan `lock_timeout = 5s`; un mutex ordena las operaciones
  del motor dentro del proceso. Ninguna operación abre una segunda conexión con otra transacción abierta (el pool
  del envío tiene dos y una la ocupa el candado de sesión del trabajo).
- **N1-C-D3. La carga lee todo por su llave, nunca por `ctid`.** Las 27 que cambian por su llave primaria (obligatorio);
  las 25 que solo se agregan también (los dos libros por `sequence`): es exacto, ya lo da el serializador de la Fase A
  y las llaves del historial anterior (`batch_id`, `legacy_id`/`position`) siguen el orden de la importación. No se
  midió el costo de leer por llave UUID una tabla que solo se agrega con millones de renglones (por ejemplo `payments`);
  la guía midió de 28 a 46 ms por página con 400 000 renglones y unos 0.5 s con 5 millones (No comprobado).
- **N1-C-D4. Lotes de hasta 4 MiB sin comprimir.** Un lote de más de un registro no pasa de 4 MiB **sin comprimir**
  (el límite del contrato para el cuerpo tal como viaja): cabe aunque se mandara sin gzip, y un 413 solo puede venir de
  un límite menor en el camino. Un registro que solo pasara de ese tamaño va solo en su lote (hasta 32 MiB). Con el
  libro de ventas (~1.2 KB por registro) un lote `history` lleva unos 3400 registros en lugar de 5000.
- **N1-C-D5. Un lote `history` por transacción corta, con una o más fuentes.** «Una página es un lote» se tomó como
  un lote por transacción: las tablas pequeñas comparten lote (menos lotes con el límite de uno por segundo). «Leída en
  más de una página» = su lectura cruzó de una transacción a otra; esos tipos van en el corte posterior a la carga
  (sin los cuatro de dinero, que ya van con sus sumas).
- **N1-C-D6. El último lote nunca queda vacío.** Orden de la carga: los tipos que copian una tabla en el orden del
  contrato (sin los de una fila ni los once `legacy_*`), `unit_cancellation`, los once `legacy_*` y al final
  `establishment`, `inventory_settings` y `payment_settings` (las dos últimas las crean las migraciones 0006 y 0010).
  Cuando un lote se llena, el motor mira si queda algo (lecturas de un registro en la misma instantánea): si no queda,
  ese lote es el último (`complete: true`). Si aun así el último quedara vacío (un borrado entre dos transacciones),
  vuelve a llevar la fila de `payment_settings` (repetida con versión 1 y el mismo contenido, no cambia nada).
- **N1-C-D7. El historial anterior.** Si todos los lotes de `legacy_import_batches` están en `legacy_batches_complete`,
  las once tablas se saltan sin leerse; si no, se leen y se omiten fila por fila las de los lotes completos (con un
  tope de 50 páginas sin registros por transacción). `legacy_import_batches` viaja siempre. El corte del historial
  (`records.LegacyCheckpoint`) va al final del último lote `history`, con 16 KiB reservados para él.
- **N1-C-D8. `total_records`:** se calcula una vez por carga en su propia transacción: conteo exacto, salvo las tablas
  con más de 200 000 renglones según las estadísticas (`reltuples`); `users` y `roles` sin soporte; las `legacy_*` solo
  de los lotes que hay que mandar. Nunca menor que lo enviado; en el último lote, igual a lo enviado (100 %).
- **N1-C-D9. Posiciones de salida.** Cada lote live guarda las posiciones de los registros que lleva; las de cambios
  sin registro (la identidad de soporte, un tipo que no se envía, un registro que solo se agrega y ya no está) van en el
  último lote, o se borran al guardar si no hubo lote. `Split` deja todas las posiciones y `complete` en la segunda
  mitad (se borran cuando las dos se aceptaron), recodifica los pendientes posteriores con su secuencia + 1 conservando
  su `batch_id` (nunca se enviaron: los lotes de un flujo salen de uno en uno) y no divide un lote de un registro.
- **N1-C-D10. `open_accounts`:** versión = contador propio + 1 en cada foto incluida; el contador nunca baja (tampoco
  al cambiar la época, que en la nube reemplaza sin comparar); la huella se borra al empezar una época para que la
  primera foto salga siempre.
- **N1-C-D11. Cortes, uno por armado como máximo:** el posterior a la carga (pendiente desde el 200 del lote
  `complete: true`, en un armado live posterior), el de arranque (`BuildLive(startup=true)` lo pide; se recuerda en
  memoria hasta el primer armado que se guarda y se evalúa con `records.StartupCheckpointDue`) o el diario
  (`records.DailyCheckpointDue` con el último corte de cualquier clase). Ninguno mientras la carga no termina. El corte
  es siempre el último registro del último lote de su instantánea.
- **N1-C-D12. La semilla de la importación va antes de los locks de la operación.** Si el motor tiene un momento la
  fila del estado, la importación lo espera sin tener tomados 7820148305/04/08; desde ahí hasta confirmar, el motor (o
  quien escriba en `cloud_state`) espera a la importación, con su `lock_timeout`, y reintenta.
- **N1-C-D13. Sin vinculación:** `CheckEpoch` solo guarda la época calculada (devuelve `false`); `NewEpoch` cambia la
  semilla y la guarda; `Unlink` borra la vinculación, los lotes y la salida y reinicia el avance, pero conserva la
  dirección y la época; `PurgeUnlinked` borra con `DELETE` (nunca `TRUNCATE`) los renglones confirmados.
- **N1-C-D14. Lo pendiente se mira en la época vigente:** `Pending` y los armados ignoran lotes de otra época, y al
  guardar se borran (solo podrían quedar si otro proceso guardó justo al cambiar la época).
- **N1-C-D15. `State.Transactions`:** el inicio de la transacción abierta más vieja de la base y el de la más vieja que
  ya escribió (`pg_stat_activity`, sesiones del mismo usuario, sin permisos especiales); solo esta última puede tener
  renglones de salida sin confirmar.

### API para el coordinador y la Fase E (cambios respecto de `interfaces.md`)

Las firmas de `interfaces.md` se respetan. Además: `Options.Records` (nil = el paquete `records`), la interfaz
`Records`, `State` con `HistoryProgress` y `OpenTransactions`, las constantes `ReasonLink` y `ReasonRestore`, y
`epoch.Querier` (`QueryRow`).

### Pruebas (resultado real)

Con `iso.sh` (clúster aislado 55499, base desechable, `-race`) salvo donde se dice.

| Prueba                                                                                                                                                                                                                                                         | Resultado                                                                                                                                                                                                                                                                        |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `TestHistorySources`, `TestPartition`, `TestNewUUID`, `TestSameJSON` (sin base)                                                                                                                                                                                | PASS                                                                                                                                                                                                                                                                             |
| `TestEngineLinkLoadAndLive`: sin vincular no sale nada; carga en varias páginas, la identidad de soporte no viaja, el corte posterior a la carga cuenta los tipos leídos en varias páginas y cuadra; cambios con su versión; lo deshecho no viaja; desvincular | PASS                                                                                                                                                                                                                                                                             |
| `TestOutboxExactWithConcurrentWriters`: 10 escritores 5 s (catálogo, terminales, inventario con llave compuesta, operaciones de caja), una transacción larga de 2 s, 10 % deshechas                                                                            | PASS: 1309 confirmadas, 139 deshechas, 1956 renglones de salida confirmados en 256 lotes; cada uno en exactamente un lote con su registro y la versión correcta; ninguno deshecho; la nube igual a la base; 2089 muestras del vigilante sin ninguna escritura esperando al motor |
| `TestInitialLoadWhileOperating`: carga de 2053 registros en 56 lotes con 6 escritores, cambios que viajan y que no, bajas y `VACUUM` entre lotes                                                                                                               | PASS: ningún registro dos veces por history, la nube igual a la base, ninguna escritura esperó                                                                                                                                                                                   |
| `TestCheckpointMatchesWhatWasSent`: un corte por armado con escritores concurrentes                                                                                                                                                                            | PASS: 414 cortes comparados, todos cuadran; ninguno antes de cerrar la carga                                                                                                                                                                                                     |
| `TestKeyReadingSurvivesCtidMoves` (`devices`, 6000 renglones)                                                                                                                                                                                                  | PASS: por llave 0 perdidos y 0 leídos dos veces; por rangos de `ctid` 603 perdidos y 15 dos veces (586 en otra corrida)                                                                                                                                                          |
| `TestEpochRestoreFromBackup` (`pg_dump` y `pg_restore` a una base nueva del clúster aislado)                                                                                                                                                                   | PASS: la época cambia; se descartan el lote pendiente y los renglones del respaldo; carga completa con la época nueva; la base original conserva la suya                                                                                                                         |
| `TestNewEpochAndSeedChangedByOthers`                                                                                                                                                                                                                           | PASS: `NewEpoch`; una semilla cambiada por otra transacción la nota el armado sin sacar lotes con la época anterior; un 200 de un lote descartado no hace nada; una semilla deshecha no cambia nada; `catalog_epoch` intacta                                                     |
| `TestHistoryLegacyBatches`                                                                                                                                                                                                                                     | PASS                                                                                                                                                                                                                                                                             |
| `TestSplitPayloadTooLarge`, `TestEngineTakesNoLocks` (con los once candados tomados por otra sesión y una venta abierta), `TestOpenTransactionAcrossS0`                                                                                                        | PASS                                                                                                                                                                                                                                                                             |
| `TestEngineWithRealRecords` (registros de la Fase D: revisión de la nube de todos los registros, corte posterior a la carga y de arranque)                                                                                                                     | PASS                                                                                                                                                                                                                                                                             |
| Paquete `internal/cloudsync/engine` completo                                                                                                                                                                                                                   | `ok` 35.7 s                                                                                                                                                                                                                                                                      |
| `TestLegacyImportRenewsCloudEpoch` y el paquete `internal/legacyimport` completo                                                                                                                                                                               | PASS; `ok` 15.0 s                                                                                                                                                                                                                                                                |
| `TestStageN1Upgrade`, `TestCloudOutboxTriggerBehavior`; `TestCloudAppendOnlyTablesNeverUpdated` (sin base)                                                                                                                                                     | PASS                                                                                                                                                                                                                                                                             |
| `gofmt`, `go vet ./...`, `GOOS=windows GOARCH=amd64 go build ./...`, `GOOS=windows go vet` (con y sin `-tags=integration`) de `cloudsync/...`, `legacyimport` y `database`; `./scripts/dev.sh format` y `format-check`                                         | Sin hallazgos ni cambios                                                                                                                                                                                                                                                         |

### No comprobado

- El costo de leer por llave UUID una tabla grande que solo se agrega (N1-C-D3).
- La memoria de un armado live después de una caída larga de la nube: todos los registros de la diferencia se arman y
  se guardan en una sola transacción (lo pide la guía); con cientos de miles de cambios pendientes puede ocupar cientos
  de MiB.
- `unit_cancellation` de verdad a través del motor (con unidades canceladas reales): el motor se probó con registros de
  prueba; la Fase D probó los registros.
- Las sumas de los cortes en la nube simulada: compara solo conteos (las pruebas no tienen dinero); las sumas las probó
  la Fase D.
- Reinstalar PostgreSQL (otro `system_identifier`): solo se probó la restauración en el mismo clúster.
- Todo contra la nube local (Fase F).

---

## Fase E: trabajo de envío, entrega de la licencia y rutas de la API (§7 y §8)

Rama `etapa-n1-e` (desde `f7f812c8`, A + B fusionadas). La Fase C (motor) y la D (registros) corrían a la vez: todo se
programó contra la interfaz del motor de `interfaces.md` y se probó con un **motor simulado**. Después se fusionó
`etapa-n1` con C y D (`16103c85`) y se conectó **el motor real** (`cloudsync.NewEngine`, con los registros reales de D):
las pruebas del trabajo y de las rutas se repitieron con él.

### Qué se hizo (archivos)

| Archivo                                                                                           | Qué                                                                                                                                                                                                                                                                        |
| ------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `backend/internal/licensing/cloudlicense.go` (+ `manager.go`, dos renglones)                      | `(*Manager).CloudLicense()`: la licencia vigente del gestor (JWS de `estado.json`, nunca `vigente.lic`), con `license_id`, revisión, SHA-256 y entorno; `(*Manager).OnLicenseAccepted(func())`: aviso, dentro de `Accept`, de cada revisión nueva (en línea o `.lic`)      |
| `backend/internal/cloudsync/client/`                                                              | El cliente HTTP del contrato: salud (`/api/health`), desafío, vincular, estado, `PUT /license`, lotes con gzip y desvincular; firma con `SignCloud`; errores del contrato y respuestas sin su forma (guía 9); guarda de loopback en `test_mode`; dirección por compilación |
| `backend/internal/cloudsync/cloudtest/`                                                           | Nube simulada para las pruebas (httptest en loopback) que verifica cada desafío y cada firma Ed25519 como la nube                                                                                                                                                          |
| `backend/internal/cloudsync/engineapi/`                                                           | La interfaz del motor (`Engine`, `State`, `LinkInfo`, `Batch`) con las firmas de `interfaces.md`                                                                                                                                                                           |
| `backend/internal/cloudsync/cloudsynctest/`                                                       | El motor simulado (cola en memoria con lotes reales de `contract.EncodeBatch`)                                                                                                                                                                                             |
| `backend/internal/cloudsync/{service,worker,react,store,linkfile,operations,view,engine}.go`      | El trabajo de envío, la tabla de respuestas, el estado propio, el candado, el archivo de la vinculación, vincular, desconectar, el estado para la pantalla y la recuperación de la vinculación                                                                             |
| `backend/migrations/0033_nube_envio.sql`, sección «Fase E»                                        | 18 columnas del estado del envío en `app.cloud_state` (con sus CHECK) y el permiso `cloud.manage` concedido al rol `administrator`                                                                                                                                         |
| `backend/internal/administration/cloud.go` (+ `routes.go`, `http.go`, `reports.go`, `service.go`) | Rutas `GET cloud/status`, `POST cloud/link`, `POST cloud/unlink`; la red en `completeDeferred`; auditoría aparte                                                                                                                                                           |
| `administration/permissions.go`, `permission_catalog_entries.go`, `setup.go`                      | El permiso en Go y en el catálogo (grupo «Terminales y sistema»)                                                                                                                                                                                                           |
| `backend/internal/licensing/operations.go`                                                        | Clase de `cloud/*` en la tabla de la §6                                                                                                                                                                                                                                    |
| `backend/internal/httpapi/router.go`                                                              | Capacidad `cloud-link-v1`                                                                                                                                                                                                                                                  |
| `backend/cmd/ad-el-pos-server/cloud.go` (+ `main.go`)                                             | El pool propio, el motor real sobre él y el trabajo en `serveHTTP` (se espera al apagar)                                                                                                                                                                                   |
| `backend/internal/cloudsync/realengine.go`                                                        | El adaptador del motor real (`engine.Engine`) a la interfaz del envío: `NewEngine(pool, engine.Options)` y `FromEngine`                                                                                                                                                    |
| `docs/API_V1.md`                                                                                  | Sección «Reportes en línea»: vincular, estado del envío y desconectar                                                                                                                                                                                                      |
| `scripts/database.py`, `scripts/windows/dev.mjs`                                                  | `./internal/cloudsync` en las listas de integración                                                                                                                                                                                                                        |
| Pruebas de `internal/database`                                                                    | `checkStageN1PhaseE` en `TestStageN1Upgrade`; `cloud.manage` en los filtros de permisos de las pruebas de subida anteriores                                                                                                                                                |

### Decisiones

- **N1-E-D1 · La interfaz del motor en su propio paquete, y el adaptador del real.** `internal/cloudsync/engineapi` tiene `Engine` (las 12
  firmas de `interfaces.md`) y sus tipos `State`, `LinkInfo` y `Batch` (mismos campos que `engine.*`); `cloudsync` usa
  alias. Motivo: el trabajo y las rutas se prueban con el motor simulado (`cloudsynctest`) sin ciclos de importación, y
  conectar el real es un adaptador pequeño (o que el motor use estos tipos). `State` (que `interfaces.md` dejó abierto)
  quedó con: `Linked`, `CloudURL`, `Link`, `Epoch`, `LiveNextSequence`, `HistoryNextSequence`, `HistoryStarted`,
  `HistorySent`, `HistoryTotal`, `HistoryComplete`, `PendingLive`, `PendingHistory`, `LastCheckpointAt` y
  `OldestTransactionAt`, más `LastAcceptedAt`, `OutboxRows`, `EpochStartedAt` y `EpochReason` del real.
  `BuildHistory` devuelve verdadero si armó un lote. `realengine.go` traduce `engine.State` (`History.*`,
  `Transactions.OldestWriterStartedAt`: solo una transacción que escribe retrasa sus renglones de salida) y los lotes.
- **N1-E-D13 · Candados.** Ninguna ruta `cloud/*` toma un candado consultivo (no tienen efecto de cupo) y su
  transacción no escribe `app.cloud_state`: todo lo que escribe el envío va por el pool propio, fuera de la petición. El
  estado propio se escribe en una transacción corta con `SET LOCAL lock_timeout = '5s'` y sin candados consultivos (la
  importación del historial toma esa fila y después pide 7820148305 → 7820148304 → 7820148308). Mientras dura un ciclo
  el envío tiene 7820148312 en otra conexión, pero nadie espera ese candado (solo `pg_try_advisory_lock`), así que no
  puede formar un ciclo de espera con nadie.
- **N1-E-D2 · Un turno local y el candado 7820148312.** Dentro del proceso, un «turno» (un canal) deja una sola cosa a la
  vez sobre el estado local: un ciclo, vincular o desconectar. Entre procesos, solo el ciclo toma 7820148312
  (`pg_try_advisory_lock` de sesión en su pool propio, sin esperar; ocupado, el ciclo no envía; si `pg_advisory_unlock`
  falla, se cierra la conexión). Las rutas nunca lo piden (N1-D1). Un ciclo deja de empezar envíos a los 30 s
  (`cycleBudget`); con trabajo pendiente, el siguiente empieza enseguida: vincular o desconectar nunca esperan una carga
  inicial larga.
- **N1-E-D3 · La entrega de la licencia.** «Encolada» es durable sin escribir nada dentro de la aceptación: el aviso de
  `OnLicenseAccepted` solo despierta al trabajo, y cada ciclo compara el SHA-256 de la licencia vigente del gestor con
  `license_delivered_sha256` (la que la nube ya tiene: la presentada al vincular o un `200` de `PUT /license`). Al
  arrancar, `GET /status`: si `cloud.license_revision` es menor, nula o de otro `license_id`, se entrega otra vez. Con
  `license_rejected` se guardan su SHA-256 y su motivo, esa no se reintenta y la licencia del restaurante no cambia.
  Durante la pausa de `cloud_inactive` una licencia nueva se entrega igual, y si la nube responde `cloud.active` la pausa
  se quita y los lotes salen en el mismo ciclo.
- **N1-E-D4 · El permiso `cloud.manage`** («Administrar Reportes en línea»): solo el rol Administrador de fábrica (0033 y
  el asistente), en «Terminales y sistema», en ningún conjunto de fábrica ni capacidad de la vista sencilla. Lo piden las
  tres rutas, también el estado (es la pantalla del administrador y consulta la nube).
- **N1-E-D5 · La capacidad `cloud-link-v1`** en `GET version`.
- **N1-E-D6 · Las rutas.** `GET cloud/status`; `POST cloud/link {address?, link_code, notice_accepted: true}` (el aviso
  de la guía 1.4 es obligatorio: `CLOUD_NOTICE_REQUIRED`; sin `address`, la de la compilación); `POST cloud/unlink
{confirmed: true, force?}` (con `force`, si la nube no responde se desconecta solo aquí). En la tabla de la licencia,
  el estado es una lectura (F6) y vincular y desconectar son administración con fecha (F7). Códigos `CLOUD_*` con los
  textos de la nube en sus rechazos (`details.cloud_code`); la firma negada responde los mismos códigos de la licencia.
  No van en `openapi.json` (son del escritorio, como la gestión de la licencia): van en `docs/API_V1.md` y en
  `localRoutes` de `license_gate_test.go`.
- **N1-E-D7 · Vincular otra vez.** Solo sin vinculación local o si la nube ya la cerró (`CLOUD_ALREADY_LINKED`). Si la
  respuesta trae `data.epoch` igual a la época de la base (el mismo par vuelve a su sucursal, que conserva época y
  secuencias, contrato 5.5), se empieza una época nueva (`relink_same_epoch`): la salida segura del contrato 5.7.
- **N1-E-D8 · `sequence_gap`.** La cola siempre envía primero el pendiente más antiguo de su flujo, así que si la nube
  espera una secuencia anterior a la del lote, ese lote ya no está: época nueva (`sequence_gap`). Si espera una posterior
  (no debería pasar), error del programa en ese flujo.
- **N1-E-D9 · Paradas.** Persistentes: `stopped_code` (`installation_not_linked`, `installation_unlinked`,
  `epoch_superseded`) hasta vincular otra vez o desconectar; `live_stopped_code` / `history_stopped_code`
  (`sequence_conflict`, `batch_id_conflict`) hasta una época nueva, y el otro flujo sigue. La época de la parada queda en
  `streams_stopped_epoch`: con cualquier otra época (la empiece el ciclo, el motor al armar, la importación del
  historial o vincular) la parada ya no aplica. Un lote de un solo registro con `payload_too_large` no se puede dividir:
  error del programa en su flujo. Los errores del programa
  (`invalid_request`, `invalid_batch` —solo su flujo—, `unsupported_media_type`, `method_not_allowed`, `not_found`,
  `signature_invalid`, una respuesta sin la forma del contrato que no es 5xx ni 413, un código desconocido sin
  `retryable`) solo en la memoria del proceso: al reiniciar se intenta otra vez. `challenge_invalid`: el cliente pide
  otro desafío y reintenta una vez; si vuelve, espera creciente.
- **N1-E-D10 · Esperas.** Espera creciente guardada (`retry_attempts`, `paused_until`, `pause_reason`): 30 s y al doble
  hasta 30 min, o `Retry-After` si es mayor (sin red, plazo agotado, TLS, 200 ilegible, `internal_error`, `unavailable`,
  5xx sin forma). `rate_limited`: solo `Retry-After` (60 s si no vino), sin subir la espera creciente. `cloud_inactive` y
  `account_suspended`: una hora. Un `200` lo reinicia todo. El trabajo despierta al menos cada 5 minutos aunque la espera
  sea mayor (y no hace nada mientras no venza).
- **N1-E-D11 · La dirección fuera de la base.** `cloud-link.json` junto a la configuración (la carpeta de datos del
  servicio; `.local` en desarrollo), 0600, con `cloud_url`, `link_id` y `server_id` (nunca la clave ni la licencia). Se
  escribe **antes** de `Engine.Link` (si la parte local falla, el trabajo la recupera: `CLOUD_LOCAL_SAVE_FAILED`), se
  mantiene igual a la base en cada ciclo, y se borra al desconectar o cuando la nube dice que el par ya no está
  vinculado. Sin vinculación en la base y con el archivo de este mismo `server_id`, el ciclo llama a `GET /status`: con
  `200` adopta la vinculación (`Engine.Link`, época nueva si hace falta, la licencia se entrega otra vez); con
  `installation_not_linked`/`unlinked` lo borra; uno de otra identidad se borra sin llamar a la nube.
- **N1-E-D12 · El cliente.** Gzip siempre en los lotes (firmado tal como viaja); un lote de más de 32 MiB, o de más de
  4 MiB ya comprimido, no se envía: `payload_too_large` local y se divide. 75 s por petición (el contrato recomienda al
  menos 60); las rutas `cloud/*`, 150 s. Sin proxy ni redirecciones. `http` solo a loopback y solo en la compilación de
  desarrollo (la nube local); `DefaultAddress` por etiqueta (`https://cloud.sicrat.com` / vacía en `adelpos_production`).

### Pruebas (resultados reales)

Con el motor real (después de fusionar C y D):

- `iso.sh … fe ./internal/cloudsync -run TestRealEngine`: `TestRealEngineEndToEnd` ok (vincular, la carga inicial
  completa y el corte posterior por live, un cambio por live con versión mayor, la nube caída y de vuelta, live detenido
  por `sequence_conflict` hasta una época nueva, un lote real dividido por `payload_too_large`, `sequence_gap` que
  empieza la época «sequence_gap», la vinculación cerrada en la nube y desconectar; 19 lotes y 220 registros de 17 tipos,
  ninguno iría a cuarentena ni trae columnas excluidas, ninguna firma falló) y `TestRealEngineSlowCloudNeverDelaysASale`
  ok.
- `iso.sh … fe ./internal/administration -run TestCloudRoutes`: `TestCloudRoutes` (simulado),
  `TestCloudRoutesWithTheRealEngine` y `TestCloudRoutesWithoutTheEngine` ok.

- Después de la fusión, con `iso.sh … fe`: `./internal/cloudsync` (21 pruebas), `./internal/database`,
  `./internal/cloudsync/engine`, `./internal/cloudsync/records`, `./internal/apicontract`, `./cmd/ad-el-pos-server` (sus
  pruebas del host arrancan el trabajo con el motor real) y `./internal/legacyimport`: ok. `./internal/licensing`: ok
  corrido solo (en la corrida en serie falló una vez `TestClientBackgroundRefresh`, que depende de tiempos de 10 ms y
  coincidió con otras pruebas en la misma computadora; corrido solo, tres veces aparte y el paquete completo, pasa).
  `TestAcceptUnlockWithTheDatabase`, que fallaba antes de fusionar por la fecha, ya pasa con lo fusionado.
  `./internal/administration` (paquete completo, con las rutas `cloud/*` con los dos motores): ok (318 s).

Con el motor simulado (antes de fusionar):

- `go test -race ./internal/cloudsync/...`: ok (cliente 6 pruebas; trabajo y operaciones 17, una con 21 casos de la
  tabla de respuestas: ningún error borra un lote; espera creciente 30 s → 30 min; `sequence_gap` y `payload_too_large`;
  candado ocupado; sin vincular vacía la salida; firma negada; `cloud_inactive` y la licencia nueva entregada fuera de su
  aceptación; `license_rejected`; la revisión menor al arrancar; `Run` se detiene al apagar; vincular con el entorno
  primero sin gastar la clave; la misma época; la recuperación con el archivo; desconectar; el estado).
- `iso.sh … fe ./internal/cloudsync`: 19 pruebas ok, con `TestPostgresStoreAndLock` (estado en `cloud_state`, el
  candado de sesión en el pool de 2) y `TestSlowCloudNeverDelaysASale` (con la nube colgada y el envío con su candado,
  una escritura con 7820148305 y un disparador de la salida confirma en menos de 2 s; el lote sigue en la cola).
- `iso.sh … fe ./internal/administration -run TestCloudRoutes`: `TestCloudRoutes` y `TestCloudRoutesWithoutTheEngine` ok
  (permiso y auditoría de la denegación, otro entorno sin presentar la clave, rechazo de la nube con su texto, vincular
  sin la función y después entregar la licencia con ella, ninguna transacción abierta mientras se habla con la nube,
  estado, desconectar, la auditoría nunca lleva la clave).
- `iso.sh … fe ./internal/database` (paquete completo, con `TestStageN1Upgrade` y su `checkStageN1PhaseE`): ok.
- `iso.sh … fe ./internal/apicontract` (`TestContractV1`): ok. `iso.sh … fe ./cmd/ad-el-pos-server`: ok.
- `iso.sh … fe ./internal/licensing` (antes de fusionar): falló `TestAcceptUnlockWithTheDatabase`, que no es de esta
  fase: dependía de la fecha (`unlockFuture` es 2026-12-05 12:00 y hoy es posterior). Fallaba igual con el `manager.go`
  de la base (`f7f812c8`) y sin `cloudlicense.go`; con `etapa-n1` fusionada pasa.
- `iso.sh … fe ./internal/administration` (paquete completo, antes de fusionar): ok (324 s).
- Unitarias: `./cmd/...`, `./internal/administration`, `./internal/licensing/...`, `./internal/httpapi`,
  `./internal/apicontract`: ok.
- `go vet ./...`, `go vet -tags=integration` de los paquetes tocados, `GOOS=windows GOARCH=amd64 go build ./...` y
  `go vet` (también `-tags=integration`) para Windows de los paquetes tocados: ok. `./scripts/dev.sh format` y
  `format-check`: ok.

### No comprobado

- El motor real se probó con datos sembrados y los del asistente, no con el historial del primer restaurante ni con
  operación real (eso es de la Fase F).
- Nada contra la nube local de la Fase F ni contra `cloud.sicrat.com` (ninguna prueba la llama).
- La compilación de producción (`adelpos_production`) no compila a propósito (faltan las llaves de licencias), así que
  `client/address_production.go` no se compiló.
- Windows solo se compiló y se revisó con `vet`; no se ejecutó.
- No hay una ruta para «época nueva por indicación de soporte» (`sequence_conflict` después de restaurar la carpeta de
  datos): hoy la salida es desconectar y vincular con otra clave (que empieza otra época). Si soporte la necesita, es un
  `POST cloud/new-epoch` pequeño sobre `Engine.NewEpoch`.

---

## Fase X: una sola «Última sincronización» y la época nueva por indicación de soporte

Rama `etapa-n1-x` (con todo lo de la etapa fusionado). Dos ajustes pequeños sobre las fases C y E. Sin datos reales:
todas las pruebas usan bases desechables del clúster aislado 127.0.0.1:55499 (etiqueta `fx`) y la nube simulada.

### Qué se hizo (archivos)

| Archivo                                                                                                                                                                                 | Qué                                                                                                                                                                                                                                                  |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `backend/migrations/0033_nube_envio.sql`, sección «Fase E»                                                                                                                              | Sin `last_sync_at` (repetía `last_accepted_at` de la sección «Fase C»); el comentario dice que la «Última sincronización» es `last_accepted_at` y que soporte puede pedir una época nueva con `POST cloud/new-epoch`                                 |
| `backend/internal/cloudsync/{store,worker,view}.go`                                                                                                                                     | El estado propio ya no guarda la última sincronización; el estado la toma de `EngineState.LastAcceptedAt` (que el motor escribe en `Accepted`, en la misma transacción que saca el lote). El campo de `GET cloud/status` se llama `last_accepted_at` |
| `backend/internal/cloudsync/operations.go`                                                                                                                                              | `(*Service).NewEpoch(ctx) (*NewEpochResult, error)`, `EpochReasonSupport = "support_request"`, `ReleasedStop`                                                                                                                                        |
| `backend/internal/cloudsync/cloudsynctest/engine.go`                                                                                                                                    | El motor simulado imita al real: anota `LastAcceptedAt` en `Accepted`, la limpia en `Link` y guarda `EpochReason` (`link`, `epoch_changed` o el motivo de `NewEpoch`)                                                                                |
| `backend/internal/administration/cloud.go`                                                                                                                                              | Ruta `POST cloud/new-epoch {confirmed: true}` (`completeCloudNewEpoch`), auditoría `cloud.new_epoch` / `cloud.new_epoch_failed`                                                                                                                      |
| `backend/internal/licensing/operations.go` (+ `operations_test.go`)                                                                                                                     | El comentario de la clase de `cloud/*` incluye la época nueva (ya era F7 por el prefijo); la fila en la prueba de clases                                                                                                                             |
| `backend/internal/administration/license_gate_test.go`                                                                                                                                  | `POST cloud/new-epoch` en `localRoutes`                                                                                                                                                                                                              |
| `backend/internal/httpapi/router.go` (+ `capability_n1_cloud_test.go`)                                                                                                                  | La ruta en el comentario de la capacidad `cloud-link-v1` (sin capacidad nueva)                                                                                                                                                                       |
| Pruebas: `cloudsync/{operations_test,worker_test,store_integration_test,realengine_integration_test}.go`, `administration/cloud_acceptance_test.go`, `database/stagen1_upgrade_test.go` | Ver «Pruebas»                                                                                                                                                                                                                                        |
| `docs/API_V1.md`                                                                                                                                                                        | `last_accepted_at` en el estado; `POST cloud/new-epoch` (qué hace, qué quita, respuesta, auditoría); su clase; `CLOUD_NOT_LINKED`                                                                                                                    |

### Decisiones

- **N1-X-D1 · Una sola «Última sincronización»: `last_accepted_at`.** La escribe el motor en `Accepted`, en la misma
  transacción que saca el lote de la cola. Se quitó `last_sync_at` de la sección «Fase E» de la 0033 (no se ha aplicado
  en ninguna instalación), del estado propio, del trabajo, de las pruebas y de `docs/API_V1.md`. El campo de
  `GET cloud/status` también cambió de nombre, de `last_sync_at` a `last_accepted_at`, para que no queden dos nombres para lo mismo. Motivo: la
  capacidad `cloud-link-v1` es nueva en 0.20.0 y todavía no tiene consumidores (la pantalla es de la N2).
  - Consecuencia: un `200` de un lote que ya no está en la cola (una época nueva lo descartó) no mueve la última
    sincronización.
  - Al desconectar, el motor no limpia la columna, pero el estado sin vinculación no la muestra, y al vincular otra vez
    `Engine.Link` la pone en `NULL`.
  - La prueba de subida comprueba que las horas `last_*` de `cloud_state` son exactamente `last_accepted_at`,
    `last_checkpoint_at`, `last_contact_at` y `last_error_at`.
- **N1-X-D2 · `POST cloud/new-epoch {confirmed: true}`.**
  - El permiso es `cloud.manage`, y en la tabla de la licencia es administración (F7, por el prefijo `cloud`).
  - Va en `completeDeferred`, ya confirmada la transacción de la petición, con el turno local del envío y sin ningún
    candado consultivo: no pide 7820148312, y el motor y el estado propio escriben `app.cloud_state` en sus
    transacciones cortas del pool propio. Desde que empieza la época, lo local sigue con su propio plazo aunque la
    petición se cancele.
  - No llama a la red: despierta al trabajo.
  - Usa el motivo `support_request` (queda en `epoch_reason`).
  - Responde `{released, status}`.
  - Se audita `cloud.new_epoch`, con `reason`, `previous_epoch`, `epoch` y `released`, o `cloud.new_epoch_failed`, con
    `code`. Las épocas no son secretas (viajan en cada lote) y sirven para compararlas con la alerta `data_restored` de
    la nube.
  - No lleva capacidad nueva: entra en `cloud-link-v1`, que todavía no se publica.
- **N1-X-D3 · Qué quita la época nueva.**
  - Quita los flujos detenidos por `sequence_conflict` o `batch_id_conflict` (`live_stopped_code` y
    `history_stopped_code`, con `streams_stopped_epoch`) y las paradas del programa en memoria, igual que
    `sequence_gap`.
  - Quita también **`epoch_superseded`** (`stopped_code`). La época nueva es una que la vinculación no vio, y con su
    primer lote aceptado pasa a ser la vigente (contrato 11.3). Sin esto, la ruta empezaría una época que nunca se
    enviaría. **Amplía N1-E-D9**: `epoch_superseded` duraba hasta vincular otra vez o desconectar, y ahora también
    hasta una época nueva por indicación de soporte.
  - Con `installation_not_linked` o `installation_unlinked` (la nube cerró la vinculación y hace falta otra clave), o
    sin vinculación, responde `CLOUD_NOT_LINKED` sin cambiar nada (ni la semilla).
  - No exige que haya una parada: soporte puede pedirla antes, por ejemplo justo después de restaurar la carpeta de
    datos.

### Pruebas (resultados reales)

- `iso.sh … fx ./internal/cloudsync` (24 pruebas): ok.
  - `TestNewEpochBySupport` (motor simulado): sin vincular, `ErrNotLinked` sin tocar el motor. Con live detenido por
    `sequence_conflict`, devuelve `released` `live:sequence_conflict` y la época cambia con el motivo `support_request`.
    El estado queda `sending` sin parada y con la última sincronización, y el ciclo siguiente envía live y la carga
    inicial desde la secuencia 1 con la época nueva. Con `epoch_superseded`, lo quita y el envío queda al día. Con la
    vinculación cerrada en la nube, `ErrNotLinked` sin época nueva.
  - `TestRealEngineNewEpochBySupport` (motor real y nube simulada): se simula restaurar la carpeta de datos completa
    regresando `live_next_sequence` a 1. La nube simulada responde `sequence_conflict` por sus propias reglas y live
    se detiene. Con otra conexión que tiene el candado 7820148312, `NewEpoch` termina sin esperarlo y quita la parada:
    época nueva con el motivo `support_request`, cola vacía, secuencias en 1 y la misma `last_accepted_at`. El ciclo
    siguiente manda todo desde 1 con la época nueva, incluida la venta del lote descartado. Termina al día, con una
    `last_accepted_at` nueva y sin cuarentena ni firmas fallidas.
  - `TestPostgresStoreAndLock`: el estado propio guarda y lee todas sus columnas (también `streams_stopped_epoch`) y
    nunca toca `last_accepted_at`.
- `iso.sh … fx ./internal/administration -run 'Cloud'`: ok (6 pruebas). `TestCloudRoutes` (motor simulado) y
  `TestCloudRoutesWithTheRealEngine` comprueban lo siguiente:
  - `POST cloud/new-epoch` responde 405 con GET, 400 sin `confirmed`, 403 sin el permiso (auditado como denegación) y
    409 `CLOUD_NOT_LINKED` sin vinculación (auditado como `cloud.new_epoch_failed`, sin época nueva).
  - Con live detenido por `sequence_conflict` responde 200, con `released` y el estado `sending` sin parada y con
    `last_accepted_at`. La auditoría lleva el motivo, las dos épocas y el código. Después del ciclo el envío queda
    `up_to_date` y el último lote lleva la época nueva.
  - Después de desconectar responde 409.
  - `TestCloudRoutesWithoutTheEngine` responde 503 `CLOUD_NOT_AVAILABLE`.
- `iso.sh … fx ./internal/database` (paquete completo, con `TestStageN1Upgrade`): ok.
- `iso.sh … fx ./internal/apicontract`: ok. `iso.sh … fx ./internal/licensing`: ok. `iso.sh … fx ./internal/httpapi`:
  ok. `iso.sh … fx ./cmd/ad-el-pos-server`: ok.
- Unitarias: `./internal/administration` (con `TestEveryOperationHasItsLicenseClass`), `./internal/licensing`,
  `./internal/httpapi` y `./internal/cloudsync`: ok.
- `gofmt`, `go vet ./...`, `go vet -tags=integration` de los paquetes tocados, `GOOS=windows GOARCH=amd64 go build ./...`
  y `go vet` para Windows (también `-tags=integration`) de los paquetes tocados: ok. `./scripts/dev.sh format` y
  `format-check`: ok.

### No comprobado

- La nube real: la nube simulada no implementa `epoch_superseded` ni la alerta `data_restored`. Que la época nueva
  pase a ser la vigente después de `epoch_superseded` sale del contrato (11.3), no de una prueba contra la nube.
- Dos procesos con la misma base. Un ciclo de otro proceso que guarde su estado viejo justo después podría devolver
  `epoch_superseded`. Las paradas de flujo se quitan solas en el ciclo siguiente, por `streams_stopped_epoch`.
- Si el motor empieza la época pero el estado propio no se puede guardar, la ruta responde un error (y lo audita como
  fallido) aunque la época ya empezó. Las paradas de flujo se quitan solas en el ciclo siguiente; `epoch_superseded`
  no.
- La pantalla (N2) y Windows (solo se compiló y se revisó con `vet`).
