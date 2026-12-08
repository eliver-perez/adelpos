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

---

## Fase G: revisión independiente

Tres revisores independientes, uno por cada punto de la especificación, sobre `etapa-n1` con las fases A a E y los ajustes X (un primer intento se detuvo por el límite de uso sin dejar nada; los tres empezaron de nuevo). Resumen: **ningún defecto**; un riesgo de memoria (G3-H1) y un riesgo de ventana al volver a vincular (G1-R1), más observaciones. Las correcciones están en «Correcciones de la revisión», más abajo.

# Fase G · Revisor independiente 1: exactitud de la tabla de salida y de la carga inicial

Revisor G1, punto 1 de la especificación §0: «la exactitud de la tabla de salida (diferencia de instantáneas) y de la
carga inicial: no perder ni duplicar». Trabajé en el árbol de solo lectura `wt-g1` (rama `etapa-n1-g1`, con las fases A
a E fusionadas; la fase X no está). **No cambié el repositorio ni hice commits.** Las pruebas desechables las escribí en
el árbol, las corrí en el clúster aislado 55499 y después las borré.

### Resultado

**No encontré ninguna pérdida ni ningún duplicado.** La diferencia de instantáneas, la carga inicial por llave, la
época, la cola y el trabajo son exactos en todos los casos que revisé y que probé, también con reinicios y con épocas
nuevas a media carga. Hallazgos: **ningún defecto**, **un riesgo** (R1: su consecuencia la confirmé con una prueba; que
ocurra la ventana es plausible) y **cuatro observaciones** (O1 a O4).

### Hallazgos

### R1 · Riesgo (consecuencia confirmada con una prueba; la ventana, plausible): entre `Engine.Link` y `NewEpoch` al volver el mismo par

- **Dónde:** `backend/internal/cloudsync/operations.go:165-181` (`adoptLink`).
- **Qué pasa:** cuando la nube conserva la vinculación del mismo par y `data.epoch` es la época de la base (contrato
  5.5 y 5.7), el código hace pasos separados:
  1. `Engine.Link` confirma la época E con las dos secuencias en 1 (su propia transacción).
  2. `Engine.State` lee la época.
  3. `Engine.NewEpoch` cambia la semilla (otra transacción).
- **El escenario:** `State` o `NewEpoch` fallan (por ejemplo, `lock_timeout` de 5 s sobre la fila de
  `app.cloud_state`), o el programa se detiene entre el paso 1 y el 3. La instalación queda vinculada con la época E de
  la nube y las dos secuencias en 1. Pasa igual en `recoverLink`, que también usa `adoptLink`.
- **Lo que produce:**
  - Los siguientes lotes de cada flujo salen con la secuencia 1 en una época donde la nube ya aceptó otras, y la nube
    responde `409 sequence_conflict`.
  - Los flujos se detienen con «Contacta a soporte».
  - `Link` no deja volver a vincular sin desconectar antes (`ErrAlreadyLinked`, porque `StoppedCode` no es de
    desvinculación). Se sale con «Desconectar» y una clave nueva, o con una época nueva por indicación de soporte (la
    ruta de la fase X, que no está en este árbol).
- **Alcance:** no se pierde ningún dato, pero el envío se detiene hasta que alguien intervenga. La probabilidad es
  baja.
- **Confirmado:** la prueba desechable `TestG1RelinkWindowWithoutNewEpoch` usa el motor real, la nube de `cloudtest` y
  la licencia de `licensingtest`. Pasos:
  1. Vincula y termina la carga inicial.
  2. Hace el primer paso de `adoptLink` (`Engine.Unlink` local y `Engine.Link` con la misma vinculación) y no corre
     `NewEpoch`.
  3. Hace una venta y corre un ciclo.

  Resultado:
  - La época quedó igual, con las secuencias en 1.
  - `live_stopped_code` y `history_stopped_code` quedaron en `sequence_conflict`.
  - `Service.Link` responde «esta sucursal ya está conectada».

- **Lo que no confirmé:** que la ventana ocurra de verdad, es decir, un fallo de `State` o de `NewEpoch`, o una caída
  justo ahí.
- **Salida sin ventana:** decidir la semilla nueva dentro de la misma transacción de `startEpoch`, comparando ahí la
  época calculada con `data.epoch`.

### O1 · Observación: la lista de lotes completos puede estar vieja en una época nueva, sin consecuencia

- **Dónde:**
  - `backend/internal/cloudsync/worker.go:369`: solo se guarda `data.legacy_batches_complete` si la lista no viene
    vacía.
  - `worker.go:136-140`: `GET /status` se consulta una sola vez por proceso (`statusChecked`).
- **El escenario:** empieza una época nueva dentro del mismo proceso (`sequence_gap` o la semilla que cambia la
  importación). La carga inicial usa la última lista no vacía, que puede estar vieja.
- **Por qué no pierde nada:**
  - La lista solo contiene lotes que la nube tuvo completos, y la nube nunca borra filas `legacy_*`.
  - El renglón de `legacy_import_batches` se manda siempre, así que la nube vuelve a dejar vigente el lote al
    cerrar la carga (contrato 11.5).
  - Lo peor que pasa es que se reenvían filas de más.
- Lo anoto porque la guía (§5) pide consultar el estado antes de cada carga inicial.

### O2 · Observación: `Split` después de un 200 perdido

- **Dónde:** `backend/internal/cloudsync/engine/queue.go:88-190` y `react.go:129-143`.
- **Qué hace hoy:** `Split` vuelve a codificar los lotes posteriores con el mismo `batch_id`. Es correcto porque esos
  lotes nunca salieron: un flujo se envía de uno en uno.
- **El caso de borde:**
  1. Un lote recibió `200` en la nube, pero la respuesta se perdió.
  2. Al reenviarlo, un intermediario responde `413` (por ejemplo, porque su límite cambió entre los dos intentos).
  3. El código lo divide en dos lotes con `batch_id` nuevos y la misma secuencia.
  4. La nube responde `sequence_conflict`, y el flujo se detiene hasta soporte.
- **Alcance:** no pierde nada. Requiere un `413` que no venga de la nube (la nube no lo da con lotes de 4 MiB o
  menos).

### O3 · Observación: la prueba de las tablas que solo se agregan no vigila `DELETE`

- **Dónde:** `backend/internal/database/cloud_append_only_test.go`.
- **Qué vigila:** `TestCloudAppendOnlyTablesNeverUpdated` detecta `UPDATE` y `ON CONFLICT … DO UPDATE`. Su detector
  acepta `DELETE` a propósito: en la línea 158, `"DELETE FROM app.payments"` espera cero hallazgos.
- **Lo que no vigila:** las 14 tablas que solo se agregan (y `restaurant_item_units`, de donde sale
  `unit_cancellation`) no tienen disparador de `DELETE`, y su tipo no admite `deleted: true`. Un `DELETE` futuro
  dejaría el registro en la nube sin aviso; solo quedaría marcado en la siguiente época.
- **Hoy:** no hay ninguno. Lo busqué con `grep` en `internal/` y en `migrations/`: los únicos `DELETE` sobre tablas
  del contrato son los del catálogo (que tiene disparador de `DELETE`) y las filas `legacy_*` que borra la importación
  (con época nueva).

### O4 · Observación: el orden de las fuentes de la carga depende del binario

- **Dónde:** `backend/internal/cloudsync/engine/history.go:62-85` y `history.go:259-268`.
- **Cómo se guarda la posición:** la posición de la carga se guarda por nombre de fuente (`history_table`) y el orden
  sale de `record-types.json` del binario.
- **El caso:** se actualiza AD-EL POS a media carga a una versión 1.x que agrega un tipo **antes** de la fuente en
  curso. Esa carga no leería el tipo nuevo: solo saldría lo que pase por `live`.
- **Hoy:** no aplica (el contrato v1.0.0 es fijo). Para entonces conviene una época nueva al cambiar la lista de tipos
  (la guía §6 ya lo sugiere: «cuando lo que debe viajar por history cambió»).

### Lo que revisé y encontré correcto

**Migración 0033**

- Comparé con un script propio los disparadores contra `record-types.json` en las 41 tablas con tipo:
  - El `WHEN` del `UPDATE` es exactamente `columns`, con las mismas columnas en `OLD` y en `NEW`.
  - La función del id es la de la regla del tipo.
  - Los 27 tipos que cambian tienen `INSERT`, `UPDATE` y `DELETE`.
  - Los 14 que solo se agregan tienen solo `INSERT`.
  - Las once `legacy_*` no tienen disparador.
  - Resultado: cero diferencias.
- Formatos:
  - Los decimales tienen escala fija (todo `numeric(p,s)`), así que un `UPDATE` de `1.0` a `1.00` no cambia lo que
    viaja.
  - Las llaves nunca cambian: no hay `UPDATE` de `id`, de `code` de `establishment_features` ni de las llaves
    compuestas.
  - `users.support` y `roles.reserved` nunca cambian.
  - No hay `TRUNCATE` ni `session_replication_role` en el código.
  - `pg_current_xact_id()` es el de la transacción principal también dentro de un punto de guardado.

**Lectura `live`** (`engine/live.go`)

- Confirmé con una prueba que, en `REPEATABLE READ`, `pg_current_snapshot()` es la instantánea de la transacción
  aunque se pida después de otras consultas. La S guardada es exactamente la de la lectura.
- La diferencia `xid >= xmin(anterior) AND NOT visible(anterior)` no pierde nada: un `xid` menor que `xmin` ya terminó.
- Con lotes `live` pendientes no se lee, así que nunca hay dos lecturas sin enviar.
- La versión es la posición mayor más 1. Para un mismo renglón, las posiciones siguen el orden de confirmación (el
  candado de fila, o el índice único en un borrar y volver a crear).
- La versión de `history` es 1. `live` usa la posición más 1, que es al menos 2.
- Los varios renglones de un mismo registro se juntan en uno.
- Un registro que ya no existe:
  - De un tipo que cambia, sale con `deleted: true`.
  - De un tipo que solo se agrega, sale como renglón sin registro.
- La identidad de soporte va como `Withheld` (no se manda borrada).
- Los renglones sin registro van en el último lote, o se borran al guardar si no hubo lote.
- Al guardar se comprueba la época, la instantánea anterior y la secuencia.

**Carga inicial** (`engine/history.go`)

- Ninguna tabla se lee por `ctid`: todas van por su llave primaria, comparada como fila, o por `sequence` en los dos
  libros (identidad, nunca nula).
- La relectura de la página que no cabe usa la misma instantánea.
- El lote y la posición se guardan juntos.
- Hay un solo lote `history` a la vez.
- `complete: true` va solo cuando no queda ninguna fuente:
  - El lote `complete` nunca queda vacío (`payment_settings`).
  - Al dividirlo, `complete` se queda en la segunda mitad.
- Las fuentes leídas en más de una transacción quedan anotadas para el corte.

**`unit_cancellation`** (`records/cancellations.go`)

- Una sola fuente para todos los caminos: el disparador de la unidad que pasa a `cancelled`.
- Las uniones internas están garantizadas por llaves foráneas: ninguna unidad se cae.
- Las uniones laterales dan a lo más un renglón, así que `done` de la página es exacto.
- El contenido no cambia después de cancelar:
  - Las unidades canceladas no se transfieren ni se fusionan.
  - La cocina solo libera unidades activas.
- Lo que llega por `live` y por `history` en la misma época es igual. La prueba de la Fase D cubre los tres caminos,
  la cancelación anterior a la etapa y la de para llevar.

**El corte posterior a la carga**

- Va en una lectura `live` posterior al `200` del lote `complete`.
- Va después de todos los cambios de esa misma instantánea y al final de su último lote.
- `Split` lo deja al final.

**Época** (`engine/state.go`)

- S0, borrar lo que S0 ve, descartar la cola y reiniciar las secuencias y la carga ocurren en una sola transacción
  `REPEATABLE READ`. Un choque (40001) se reintenta.
- Los renglones de transacciones abiertas en S0 salen por `live`.
- La época se comprueba en la misma instantánea de cada armado.
- La importación cambia la semilla en su propia transacción.
- En la nube, la época es por vinculación (`ingest.epochs.link_id`): volver a vincular después de desconectar no deja
  versiones viejas vigentes.

**Cola y trabajo** (`engine/queue.go`, `worker.go`, `react.go`)

- Solo un `200` saca un lote de la cola (`Accepted`), y borra solo sus renglones.
- `Split` es una sola transacción.
- Ningún código de error borra un lote.
- `sequence_gap` empieza una época nueva solo si la nube espera un lote anterior al pendiente más antiguo.
- Un `Accepted` que falla deja el lote para reenviarlo (`duplicate`).
- Vincular, desconectar y el ciclo van con el turno, así que `PurgeUnlinked` no puede cruzarse con `Link` en el
  proceso.
- Una observación menor: el `200` no se compara con el flujo y la secuencia del lote. Con una nube que cumple el
  contrato no importa.

### Pruebas que corrí (clúster aislado 55499, `iso.sh … g1`, con `-race`)

| Prueba                                                                     | Resultado                            |
| -------------------------------------------------------------------------- | ------------------------------------ |
| `./internal/cloudsync/engine` completo (base)                              | ok, 33.9 s                           |
| `./internal/cloudsync/` y `./internal/cloudsync/records`                   | ok, 14.8 s y 13.6 s                  |
| `./internal/database -run 'TestCloudOutbox\|TestCloudAppendOnly\|StageN1'` | ok, 8.3 s                            |
| Desechable `TestG1CurrentSnapshotIsTransactionSnapshot`                    | PASS                                 |
| Desechable `TestG1EdgeCasesWithRestartsAndEpochs` (dos corridas)           | PASS y PASS, 11.2 s cada una         |
| Desechable `TestG1RelinkWindowWithoutNewEpoch` (paquete `cloudsync`)       | PASS; confirma la consecuencia de R1 |

**`TestG1CurrentSnapshotIsTransactionSnapshot`:** una transacción confirma entre la primera consulta y
`pg_current_snapshot()`, y no es visible en la S que se guarda.

**`TestG1EdgeCasesWithRestartsAndEpochs`:**

- **Escritores:** 8 durante 10 s, con:
  - puntos de guardado deshechos y confirmados;
  - registros creados y borrados en la misma transacción;
  - varios cambios del mismo registro en una transacción;
  - `inventory_stock` borrado y vuelto a crear (en la misma transacción y en otra);
  - `ON CONFLICT … DO UPDATE`;
  - cambios solo de columnas que no viajan y `UPDATE` sin ningún valor distinto;
  - 10 % de transacciones deshechas.
- **Vinculación y tamaños:** se vincula con los escritores activos (S0 con transacciones abiertas); páginas de 23
  registros y lotes de 31.
- **Reinicios del programa** (motor y pool nuevos):
  - entre armar y guardar;
  - entre enviar y confirmar: la nube ya aplicó el lote y el 200 se pierde. La nube simulada exige el mismo `batch_id`
    con los mismos bytes.
- **Épocas nuevas a media carga:** tres (dos por la semilla cambiada en otra transacción y una a propósito).

| Corrida | Transacciones confirmadas | Puntos de guardado deshechos | 200 perdidos y reenviados idénticos | Lecturas sin guardar |
| ------- | ------------------------- | ---------------------------- | ----------------------------------- | -------------------- |
| 1       | 3193                      | 694                          | 88                                  | 83                   |
| 2       | 3311                      | 725                          | 74                                  | 76                   |

En las dos corridas, al final:

- la nube simulada tiene exactamente la base (los mismos registros con el mismo contenido, y nada de más);
- nada llegó dos veces por `history` en la última época;
- la tabla de salida y la cola quedaron vacías.

### No comprobado

- De R1, que la ventana se abra en la práctica (un fallo de `State` o de `NewEpoch`, o una caída entre los dos pasos):
  lo simulé saltándome `NewEpoch`, no provocando el fallo.
- No probé contra la nube local real (`127.0.0.1:55710`) ni con los registros propios de verdad bajo escritores
  concurrentes: mis pruebas usan los registros simulados del paquete del motor. `unit_cancellation` real lo revisé
  leyendo el código y con la prueba existente de la Fase D.
- No probé dos procesos del servidor sobre la misma base. Por el código, las comprobaciones del estado antes de guardar
  lo cubren.
- No revisé la firma ni el efecto en la venta: son los puntos 2 y 3.

# Fase G, revisor 2: la función de firma

Revisión independiente del punto 2 de la Fase G (la función de firma de la nube). Árbol de solo lectura `wt-g2` (rama
`etapa-n1-g2`, último commit `0ae25ccb`, con los ajustes X). No se cambió código ni se commiteó nada; las pruebas propias
fueron archivos desechables (`g2_review_test.go` en `internal/licensing`, `internal/cloudsync/client` e
`internal/administration`, y una prueba de producción con un overlay en `g2-tmp/`), ya borrados.

Revisado: `licensing/cloudsign.go` (`SignCloud`, `CloudIdentity`, `cloudMessagePair`), `licensing/cloudlicense.go`
(`CloudLicense`, `OnLicenseAccepted`, `announceAccepted`), `signingIdentity()`, `Accept`, `Load`/`checkMachine` y
`SwitchInstallation` en `licensing/manager.go`, los otros mensajes que firma la misma llave (`protocol.go`, `offline.go`,
`machine_record.go`), todo `internal/cloudsync/client` (`client.go`, `address*.go`, `errors.go`, `responses.go`),
`cloudsync/contract/messages.go`, las llamadas al cliente en `cloudsync` (`service.go`, `operations.go`, `worker.go`,
`react.go`, `view.go`, `linkfile.go`), `administration/cloud.go` (incluida la ruta `POST cloud/new-epoch` de los ajustes X)
y la conexión en `cmd/ad-el-pos-server` (`cloud.go`, `license.go`, `main.go`). Contra el contrato §2.1, §3, §4, §5, §6 y
§16.1, la guía §1.2, §3 y §8 y la especificación §2.1, §7 y §8.

### Hallazgos

**No encontré ningún defecto ni ningún riesgo en la función de firma.** Solo dos observaciones:

### G2-O1 (observación, confirmada): antes de `Load`, una instalación copiada sí firmaría

- **Dónde:** `backend/internal/licensing/manager.go:1025-1037` (`signingIdentity`) y `manager.go:200-231` (`NewManager`).
  `copied` y `machineUnverified` empiezan en falso y solo los pone `checkMachine` (`manager.go:323-350`), que corre
  dentro de `Load`.
- **Escenario:** un gestor creado con la identidad y la llave de una carpeta copiada (otra huella), sin llamar todavía
  a `Load`. `SignCloud` (y `CloudIdentity`) firman. Después de `Load`, se niegan con `ErrCopiedInstallation`.
- **Por qué no es un defecto hoy:** en producción no hay ningún camino que firme antes de `Load`. `loadLicense`
  (`cmd/ad-el-pos-server/license.go:59-63`) llama a `Load` antes de devolver el gestor, y el envío se conecta después
  (`main.go:277` y luego `main.go:294`). Además, `Load` llama siempre a `checkMachine`, aunque falle a medias. Viene
  de la L1 (también vale para el cliente de licencias); lo anoto porque la garantía «una copia no firma» depende de
  ese orden y no del gestor mismo.
- **Cómo lo confirmé:** prueba desechable `TestG2SignCloudBeforeLoad` (huella simulada de otro equipo). Antes de
  `Load`: `<nil>`. Después de `Load`: `esta instalación se copió de otra computadora…`

### G2-O2 (observación, confirmada): una firma negada por el par o por el formato se informa como falla del servidor de licencias

- **Dónde:** `backend/internal/administration/cloud.go:285-286` (`cloudFault` → `licenseFault(signature.Err)`) y
  `backend/internal/administration/license.go:578` (el caso por omisión). También `backend/internal/cloudsync/view.go:310-318`
  (`identityView`) y `view.go:336-339` (`errorView`).
- **Escenario:** `SignCloud` responde `ErrCloudPairMismatch`, porque la identidad cambió entre `CloudIdentity` y la
  firma, o `ErrNotCloudMessage`, que sería un error del programa. Entonces `POST cloud/link` responde
  **503 `LICENSE_SERVER_UNAVAILABLE`**, «No se pudo completar la operación de la licencia. Inténtalo de nuevo.», con
  `details.reason: unexpected`. Ese código no está en la lista de `cloud/*` de `docs/API_V1.md:1367`, que solo trae
  `LICENSE_INSTALLATION_COPIED` e `IDENTITY_UNAVAILABLE`. En el estado remoto, la misma negativa sale como
  «La identidad de esta computadora no está disponible».
- **Alcance:** en la práctica es casi inalcanzable. `license/identity/regenerate` solo se permite con la instalación
  copiada (`administration/license.go:474`), y entonces `CloudIdentity` ya se niega antes. El resultado es seguro:
  no se firma nada con otra llave y no sale ninguna petición. Solo el texto confunde.
- **Cómo lo confirmé:** prueba desechable `TestG2CloudFaultForSignatureRefusals`, que llama a `cloudFault` con
  `&client.SignatureError{Err: licensing.ErrCloudPairMismatch}` y `ErrNotCloudMessage`. Las dos dan
  `503 LICENSE_SERVER_UNAVAILABLE map[reason:unexpected]`. `ErrCopiedInstallation` da `409 LICENSE_INSTALLATION_COPIED`.

### Revisado y correcto

- **Solo firma los dos mensajes de la nube** (`cloudsign.go:86-103`). El primer renglón debe ser exactamente
  `ADELPOS-CLOUD-V1-LINK` con 10 renglones, o `ADELPOS-CLOUD-V1-REQ` con 12. Rechaza un salto final, un `\r` en
  cualquier parte, renglones vacíos y las combinaciones cruzadas (LINK con 12 renglones o REQ con 10).
  - Las pruebas del repositorio (`TestSignCloudRejectsAnythingElse`) cubren 22 casos más los vectores negativos.
  - Agregué los otros dos mensajes que firma la misma llave: el registro de la huella
    (`ADELPOS-EQUIPO-REGISTRO-V1`, también relleno hasta 12 renglones) y el mensaje exacto de un `.licreq`
    (`ADELPOS-LICREQ-V1\n` + payload). Los dos dan `ErrNotCloudMessage` (`TestG2SignCloudRejectsOtherOwnMessages`,
    `PASS`).
  - Los cuatro formatos que firma la llave tienen primeros renglones distintos y fijos: `ADELPOS-LIC-V1`,
    `ADELPOS-LICREQ-V1`, `ADELPOS-EQUIPO-REGISTRO-V1` y los dos de la nube. Ninguna firma de la nube puede servir para
    otro protocolo, ni al revés.
- **Siempre pasa por `signingIdentity()`.** `SignCloud` y `CloudIdentity` piden la identidad y la llave en la misma
  toma del mutex. El cliente solo conoce la interfaz `Signer`, así que en el envío no hay otro camino a la llave.
  - El cliente llama a `CloudIdentity` antes de pedir el desafío, así que una copia ni siquiera pide un desafío.
  - Fuera de las pruebas, ningún código llama a `SignProof` ni a `ed25519.Sign` para la nube. `cloudtest`,
    `cloudsynctest` y `licensingtest` no entran en el binario del servidor; solo los mencionan comentarios.
- **El par de los encabezados es el de la identidad que firmó** (`client.go:270-279` y `412-418`). `SignCloud` compara
  el par del mensaje (renglones 6-7 en LINK, 9-10 en REQ, que son los del contrato) con la identidad del mismo
  momento, y devuelve ese par.
  - Prueba de carrera `TestG2SignCloudRaceWithSwitch` con `-race`: 4 hilos firmando mientras `SwitchInstallation`
    alterna A↔B 80 veces. Resultado: 322 firmas, todas verifican con la llave del par del mensaje y devuelven ese par;
    62 negadas con `ErrCloudPairMismatch`; sin carreras; `PASS`.
- **La llave privada no sale de `licensing`.** `signingIdentity` no se exporta y `Options` vive dentro del gestor.
  `Installation` solo tiene `ServerID` y `PublicKey`, y `CloudSignature` solo la firma y el par. Los errores son
  textos fijos, y las bitácoras del cliente y del envío solo registran método, ruta, código y motivo. La auditoría de
  `cloud/*` no guarda la clave de conexión. La llave pública sale de la privada (`localsetup/license_key.go:114`), así
  que el par y la llave siempre corresponden.
- **Lo firmado es lo que viaja** (§5.3, §6.1, §6.2, §6.3 paso 1). Prueba `TestG2IndependentVerifier`:
  - Usé un servidor en loopback con un verificador propio escrito desde el contrato, sin usar
    `cloudsync/contract`. Arma el mensaje con lo que llega: la línea de la petición (`RequestURI`), los bytes crudos
    del cuerpo, `Content-Encoding`, los encabezados y el host calculado según §3.3.
  - Corrí vincular, estado, licencia, lote con gzip y desvincular: todas las firmas verifican. La firma del lote cubre
    los bytes comprimidos, y el lote descomprimido es el original.
  - Variantes de la dirección: sin prefijo, `LOCALHOST` en mayúsculas, prefijo `/preña` escapado y sin escapar,
    `; = : @ + ! $`, `%2F` y `//`. Resultado: `PASS` 7/7.
  - El desafío de vincular es `link` y el de las peticiones es `request`, siempre con el par de la identidad.
    Vincular no lleva encabezados de firma. Sin cuerpo no hay `Content-Type`; con cuerpo es `application/json`.
  - El reintento con `challenge_invalid` pide otro desafío y vuelve a firmar con otra hora (`client.go:359-374`). Lo
    cubren las pruebas del repositorio.
  - Los límites de tamaño (4 MiB del lote tal como viaja, 32 MiB descomprimido, 64 KiB del resto, 16 KiB de
    `license_jws`) son los de §16.1.
- **La guarda de loopback en `test_mode`** (`client.go:115-190`).
  - `New` rechaza un host que no sea `localhost` ni una IP de loopback (`remote_not_allowed`), y el `Control` de la
    conexión revisa la IP ya resuelta. No hay proxy y no se siguen las redirecciones, así que la firma nunca viaja a
    otro host.
  - Una dirección vacía nunca toma la de la compilación dentro del cliente (`not_configured`).
  - `test_mode` llega de `cfg.TestMode`/`ADEL_TEST_MODE` a `serveHTTP` → `newCloudSync` → `Options.TestMode` → cada
    cliente. Todas las pruebas del repositorio que crean el servicio o el cliente usan `TestMode: true`.
  - En la compilación de producción, que probé con llaves simuladas por overlay sin tocar la carpeta
    (`TestG2ProductionAddress`, `PASS`): una dirección vacía da `ErrAddressRequired`; `http://localhost`,
    `http://127.0.0.1` y `http://[::1]` se rechazan; y en `test_mode` un https remoto da `remote_not_allowed`.
- **`CloudLicense`** devuelve `state.License`, que siempre se asigna junto con `manager.license`: en `loadLicense`,
  `Accept` y `SwitchInstallation`. No lee `vigente.lic`, y da falso con la instalación copiada, sin huella o sin
  identidad.
- **`OnLicenseAccepted`** solo se llama desde `Accept` (en línea y con archivo), después de guardar. Una licencia
  rechazada, la misma otra vez o una que no se pudo guardar no avisa. El aviso es `Service.Wake`, que nunca bloquea
  ni llama al gestor, y los avisos se copian fuera de su mutex.
- **`POST cloud/new-epoch`** (ajustes X) no firma ni llama a la red.

### Pruebas corridas (resultado real)

- `go test -race ./internal/cloudsync/client/ ./internal/cloudsync/contract/ ./internal/licensing/` (con mis pruebas
  desechables): `ok`.
- `iso.sh … g2 ./internal/cloudsync -run 'TestRealEngineEndToEnd|TestRealEngineNewEpochBySupport'`: `PASS` (la nube
  simulada verifica cada firma).
- `iso.sh … g2 ./internal/administration -run TestCloudRoutes`: `TestCloudRoutes`,
  `TestCloudRoutesWithTheRealEngine` y `TestCloudRoutesWithoutTheEngine` dan `PASS`.
- `GOOS=windows GOARCH=amd64 go vet ./internal/cloudsync/client/ ./internal/licensing/`: sin avisos.
- Bases del clúster 55499 borradas por `iso.sh`: comprobé que no quedó ninguna `adel_pos_test_g2_*`.

### No comprobado

- No probé contra una nube real ni contra la referencia del contrato corriendo como servidor. El verificador propio
  sigue el texto del contrato.
- No probé con TLS el caso de `test_mode` con `localhost` resuelto a una dirección que no es de loopback: el código lo
  cubre con el `Control` de la conexión, pero no lo simulé.

# Fase G · Revisor independiente 3: que nada del envío detenga, haga fallar o vuelva más lenta una venta

Revisor: G3 (punto 3 de la especificación §0). Árbol de solo lectura `wt-g3` (rama `etapa-n1-g3`, último commit
`0ae25ccb`, con las fases A a E y X fusionadas). Sin cambios en el repositorio: las pruebas desechables
(`zz_g3_*_integration_test.go`) se escribieron en el árbol del revisor sin commitear y se borraron al terminar.

### Qué revisé y encontré correcto

- **Los disparadores** (0033, secciones 1 a 3): las siete funciones solo hacen un `INSERT` en `app.cloud_outbox` con
  `TG_ARGV[0]`, el id del renglón (`::text` de una llave primaria, `code` con su `CHECK`, o `item_id:warehouse_id`) y el
  borrado. Todas las columnas que usan son llaves primarias (`NOT NULL`), así que `record_id NOT NULL` no puede fallar;
  sin `EXCEPTION` (no abren subtransacciones), sin búsquedas, sin candados, con el esquema calificado (no dependen de
  `search_path`) y sin `SECURITY DEFINER` (el rol de la aplicación es el dueño de todo; no hay `GRANT` ni otro rol). La
  tabla de salida no tiene `CHECK` ni llaves foráneas, y su posición es una identidad (sin espera). `pg_current_xact_id()`
  da el xid de la transacción de nivel superior también dentro de un `SAVEPOINT` (`runProtected`), y el renglón se
  deshace con él. Los `WHEN` de los `UPDATE` se evalúan sin llamar a la función. Una venta solo puede esperar en la tabla
  de salida a un candado `ACCESS EXCLUSIVE`: no hay `TRUNCATE`, `LOCK TABLE` ni DDL en tiempo de ejecución en todo
  `backend/` (búsqueda), y el motor vacía con `DELETE`.
- **La historia de las cancelaciones** (`operations/cancellation_lines.go` y sus tres llamadores): una sola sentencia
  en la transacción que ya tiene 7820148305; ningún candado nuevo. Revisé que sus restricciones no puedan fallar en los
  tres caminos: `quantity_before` es el número de unidades activas de la versión (`heldUnits` exige al menos una;
  `cancelledLines` agrupa por versión, así que la llave `(event_id, version_id)` no se repite y cada versión trae al
  menos una unidad); `unit_ids` nunca es `nil` (se arma con `make`) ni pasa de `quantity_before`; el evento se inserta
  antes; `item_id` sale de la misma versión (la llave foránea compuesta coincide); el nombre de la unión solo existe si
  existe su id (`UnionNameSQL` es `UnionIDSQL` más `state='open'`, y el índice único parcial de miembros impide dos
  filas). Las tablas a las que apunta nunca se borran (búsqueda de `DELETE` en `backend/`). Son los únicos tres caminos
  que cancelan unidades (búsqueda de `state='cancelled'`).
- **La semilla en la importación** (`legacyimport/write.go:270-279`, `epoch.RenewSeed` en la `:276`): va **antes** de
  `takeOperationLocks` (`:282`). Mientras espera la fila de `cloud_state` (si el motor la tiene), la importación solo tiene
  7820148310, la fila de su lote vigente, `ShareUpdateExclusive` de las `legacy_*` (por `ANALYZE`) y renglones sin
  confirmar: nada que pida una venta. Después tiene la fila y espera 7820148305 (30 s, como antes de la N1); el motor y
  el estado propio la esperan a ella con `lock_timeout` de 5 s y no tienen nada que ella pida. Ningún ciclo de espera.
- **El pool propio y 7820148312** (`store.go:140-213`): dos conexiones copiadas de la configuración del pool de las
  peticiones (que no cambia); `pg_try_advisory_lock` de sesión, sin esperar, en una conexión que se retiene todo el
  ciclo y se cierra (no vuelve al pool) si no se puede soltar. Nada en el envío pide otro candado consultivo, y nada más
  pide 7820148312. Nadie retiene una conexión del pool propio mientras espera otra (el motor usa una conexión a la vez;
  las rutas usan una y la sueltan), así que el pool de dos no se interbloquea.
- **Las escrituras del estado y de la cola**: el motor escribe solo `app.cloud_*` en transacciones cortas con
  `lock_timeout` de 5 s; `pgStore.Save` igual; sus lecturas son `REPEATABLE READ READ ONLY` (solo `AccessShareLock`,
  que no choca con ninguna escritura de una venta). Una venta nunca toca `cloud_state` ni `cloud_batches`, y nunca
  modifica un renglón de salida (solo inserta), así que los `DELETE` del motor no la hacen esperar ni ella a ellos.
  Ninguna transacción del motor queda abierta durante una llamada a la red (el motor no llama a la red; el trabajo
  llama al motor entre peticiones).
- **Las rutas `cloud/*`** (`administration/cloud.go`): dentro de la transacción de la petición solo se valida (sin red
  ni base); la red va en `completeDeferred`, después de confirmar (`http.go:130-131`), y la auditoría en una
  transacción corta aparte con un `INSERT` simple. `cloud/link` llama a la red sin el turno; `cloud/unlink` la llama con
  el turno local tomado (un canal en memoria, no un candado de la base); `cloud/new-epoch` no llama a la red. La clase
  de la licencia (`licensing/operations.go`) no pide cupo (7820148311).
- **La entrega de la licencia**: `Accept` llama a `announceAccepted` con el mutex del gestor tomado, que copia los avisos
  con otro mutex y llama a `Service.Wake`, un envío sin espera a un canal de uno. No puede bloquear la aceptación ni
  invierte el orden de los dos mutex. Lo que el trabajo pide al gestor (`SigningProblem`, `CloudLicense`, `ServerID`,
  `SignCloud`, `Status`) son lecturas cortas en memoria con su mutex, sin disco ni red.
- **El orden de los candados** frente a `CLAUDE.md` §3: el envío no toma 7820148301–7820148311; las únicas esperas que
  agrega son de la fila de `cloud_state` (motor, estado propio, importación) y de renglones de `cloud_batches` (solo el
  motor), con el orden de arriba. Las tablas del contrato solo reciben `AccessShareLock` del motor. No encontré ningún
  ciclo con una venta, un cobro, la cocina, el inventario, la importación, los respaldos ni «Quitar datos de prueba».
- **Las variables del `Service` sin mutex** (`identityProblem`, `startupCheckpoint`, `statusChecked`): solo se escriben y
  leen con el turno tomado (el ciclo, `Link` y la recuperación); `Status` lee `SigningProblem()` del gestor, no esas
  variables. Sin carreras.
- **El apagado**: el trabajo usa el contexto de los trabajadores; lo que guarda al final usa `WithoutCancel` con 10 s.

### Hallazgos

### H1 · Riesgo (crecimiento confirmado; la caída, extrapolada): después de una pausa larga, `BuildLive` arma en memoria todo lo acumulado

- **Dónde:** `backend/internal/cloudsync/engine/live.go:88` (`BuildLive`) → `:122` (`readLive`): `:149` `readChanges`
  lee **todos** los renglones nuevos sin límite, `:153` `changedRecords` arma cada registro y `:212` `liveBatches`
  codifica **todos** los lotes en memoria; `:424-465` (`saveLive`) los guarda todos en **una** transacción. Mientras haya
  un lote `live` sin 200, `readLive` no lee nada (`:135`), y el trabajo no llega a `BuildLive` con una pausa vigente, la
  firma negada o el envío detenido (`worker.go:95`, `:105`, `:115`, `:269`). Con vinculación nadie vacía la tabla de
  salida (`PurgeUnlinked` solo sin vinculación, `worker.go:72`; `state.go:432`).
- **Escenario:** la sucursal sigue vinculada y la nube deja de aceptar lotes por mucho tiempo **sin que empiece otra
  época**: `cloud_inactive` o `account_suspended` (el dueño deja de pagar la función: pausa de una hora que se repite
  indefinidamente, `react.go:97-100`), la nube caída o sin internet en el restaurante por días o semanas (espera
  creciente), o la firma negada hasta reiniciar (`machine_unverified`). La tabla de salida crece sin tope. Cuando la nube
  vuelve a aceptar el lote pendiente, el siguiente `BuildLive` lo arma todo de una vez. (Con `sequence_conflict`,
  `epoch_superseded` o una desvinculación desde la nube también crece, pero la salida es una época nueva o vincular otra
  vez, que la vacía con S0.)
- **Medido** (prueba desechable `TestG3LongPauseBuildLive`, sin `-race`, esta Mac; registros de `catalog_categories`
  con ~800 bytes de `data`; la vinculación y la carga inicial hechas antes):

  | Registros acumulados | Lotes | Cuerpos guardados en **una** transacción | `BuildLive` | Pico del montón |
  | -------------------- | ----- | ---------------------------------------- | ----------- | --------------- |
  | 20 000               | 5     | 16.5 MiB                                 | 0.34 s      | 99 MiB          |
  | 100 000              | 22    | 82.3 MiB                                 | 1.6 s       | 388 MiB         |
  | 300 000              | 64    | 247.3 MiB                                | 5.6 s       | **1.33 GiB**    |

  Unos 4.4 KiB de montón por registro, lineal. En esta Mac una «venta» concurrente (7820148305 y un `INSERT` con
  disparador cada 20 ms) **no** se retrasó (p99 3.5 ms contra 3.9 ms sin envío).

- **Por qué importa para una venta:** ese montón es el del servidor Go que atiende todas las ventas. Con ~11 renglones de
  salida por venta típica (medición de la Fase B; unos 10 registros distintos por cuenta), 300 000 registros son unos
  dos o tres meses de un restaurante de ~300 cuentas al día, y un año se acerca al millón (~4 GiB extrapolando). En una
  computadora de restaurante de 4–8 GiB eso es intercambio a disco (todas las peticiones más lentas mientras dura) o el
  proceso terminado por falta de memoria; y entonces el servicio lo relanza, el primer ciclo arranca enseguida y vuelve
  a armar lo mismo, porque nada se consume hasta que `saveLive` confirma: un ciclo de caídas que deja sin servidor a las
  terminales. Escribir cientos de MiB en una transacción también pesa en un disco lento.
- **Agravante (plausible, no medido):** con cientos de lotes `live` en la cola, un `payload_too_large` (un límite menor
  en el camino, N1-C-D4) hace que `Split` (`queue.go:120-150`) lea, decodifique y vuelva a codificar **todos** los lotes
  posteriores de ese flujo en una transacción; si el límite afecta a todos, eso se repite por cada lote (trabajo
  cuadrático, del orden de GiB escritos).
- **Crecimiento en disco, sin costo para la venta** (medido, `TestG3BigOutboxTriggerCost`): con 2 000 000 renglones en
  la tabla de salida (264 MB con índices) un `INSERT` con disparador tardó una mediana de 81 µs contra 66 µs con la
  tabla vacía (p99 209 µs contra 178 µs): los dos índices crecen por la derecha. Solo el disco y los respaldos crecen.

### O1 · Observación (descartada en la prueba): el truncado de `VACUUM` sobre la tabla de salida

Al vaciarse la tabla de salida, `autovacuum` intenta truncar las páginas finales con `ACCESS EXCLUSIVE`, que un
`INSERT` de un disparador tendría que esperar. En la prueba desechable `TestG3VacuumTruncateStall` (300 000 renglones
borrados y `VACUUM` con 1 o 4 «ventas» concurrentes, cinco vueltas cada una) el truncado **nunca ocurrió** (las ventas
ocupan la última página) y ninguna venta pasó de 46 ms (p99 entre 1.5 y 14 ms). PostgreSQL además lo intenta sin
esperar y lo suelta cada 20 ms si alguien espera. No lo considero un riesgo.

### Pruebas que corrí

Todas en el clúster aislado 127.0.0.1:55499, base desechable `adel_pos_test_g3_*` (borrada al terminar).

| Prueba                                                                                                             | Cómo                                     | Resultado               |
| ------------------------------------------------------------------------------------------------------------------ | ---------------------------------------- | ----------------------- |
| `TestEngineTakesNoLocks`, `TestOpenTransactionAcrossS0` (engine)                                                   | `iso.sh` (`-race`)                       | PASS, `ok` 3.4 s        |
| `TestSlowCloudNeverDelaysASale`, `TestRealEngineSlowCloudNeverDelaysASale`, `TestPostgresStoreAndLock` (cloudsync) | `iso.sh` (`-race`)                       | PASS, `ok` 9.9 s        |
| `TestLegacyImportRenewsCloudEpoch` (legacyimport)                                                                  | `iso.sh` (`-race`)                       | PASS, `ok` 2.1 s        |
| `TestCloudOutboxTriggerBehavior`, `TestCloudOutboxTriggersMatchRecordTypes` (database)                             | `iso.sh` (`-race`)                       | PASS, `ok` 2.8 s        |
| `TestG3LongPauseBuildLive` (desechable) con 20 000, 100 000 y 300 000 registros                                    | copia de `iso.sh` sin `-race` (medición) | PASS; cifras en H1      |
| `TestG3BigOutboxTriggerCost` (desechable)                                                                          | copia de `iso.sh` sin `-race`            | PASS; cifras en H1      |
| `TestG3VacuumTruncateStall` (desechable), con 4 y con 1 escritor                                                   | copia de `iso.sh` sin `-race`            | PASS; sin truncado (O1) |

Las mediciones van sin `-race` (con él las cifras de memoria y tiempo no dicen nada); la copia de `iso.sh` solo quitaba
`-race` y usaba el mismo clúster, el mismo nombre de base y el mismo borrado. Al terminar: ninguna base
`adel_pos_test_g3_*` en el clúster, el árbol `wt-g3` sin cambios (`git status` limpio) y solo queda el reproductor de H1
en `g3-tmp/reproductor/zz_g3_pause_integration_test.go` (paquete `engine`; se corre con `G3_N=<registros>`), para quien
corrija H1; se puede borrar.

### No comprobado

- H1 en una computadora de restaurante (memoria, disco lento, Windows) y por encima de 300 000 registros: la caída por
  falta de memoria y el ciclo de caídas están extrapolados de la medición lineal y de la lectura del código.
- El agravante de `Split` con muchos lotes en la cola: solo leído.
- El costo de la carga inicial completa (CPU de gzip y lecturas continuas) en una computadora lenta mientras se vende:
  no se midió; en el código, el trabajo usa una sola rutina y una conexión a la vez.
- La importación del historial esperando la fila de `cloud_state` mientras el motor la tiene: comprobado solo por
  lectura del código (qué candados tiene cada uno en ese momento), no con una prueba.

### Correcciones de la revisión

#### Fase G, corrección 1: el armado live por partes con tope (H1), la vinculación sin ventana (R1) y la lista de lotes completos por época (O1)

Rama `etapa-n1-gf1` (con todo lo de la etapa fusionado, incluida la ruta `cloud/new-epoch`). Corrige el hallazgo H1 del
revisor 3, el riesgo R1 y la observación O1 del revisor 1. Sin datos reales: las pruebas usan bases desechables del
clúster aislado 127.0.0.1:55499 (etiqueta `gf1`), la nube simulada del paquete del motor y la de `cloudtest`.

#### Qué se hizo (archivos)

| Archivo                                                                                         | Qué                                                                                                                                                                                                                                                                                                                                  |
| ----------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `backend/migrations/0033_nube_envio.sql`, sección nueva «Fase G» (al final)                     | `app.cloud_state.live_target_snapshot pg_snapshot` y `live_target_after bigint` (`>= 0`), con `cloud_state_live_target_check` (las dos juntas o ninguna): el recorrido por partes de una diferencia grande                                                                                                                           |
| `backend/internal/cloudsync/engine/live.go`                                                     | El armado por partes (`readPart`, `lookupRecords`, `assembleRecords`; `diffSQL` con la instantánea objetivo, la posición y `LIMIT`); el corte solo en un armado que cubre toda su diferencia; la explicación de por qué es exacto en el encabezado                                                                                   |
| `backend/internal/cloudsync/engine/engine.go`                                                   | Los topes `liveRows` (20 000 renglones de salida), `liveBytes` (8 MiB de registros) y `liveStep` (1000 renglones por lectura; reemplaza a `lookupChunk`)                                                                                                                                                                             |
| `backend/internal/cloudsync/engine/state.go`                                                    | El recorrido en la fila del estado y `State.LiveBacklog`; `startEpoch` y `Unlink` lo vacían. R1: `Link(ctx, baseURL, link, legacyComplete, cloudEpoch) (bool, error)` y `ReasonRelinkSameEpoch`; `startEpochOnce` pone la semilla nueva en su misma transacción si la época calculada es `cloudEpoch`                                |
| `backend/internal/cloudsync/engine/queue.go`                                                    | `Split` lee y vuelve a codificar los lotes posteriores de uno en uno                                                                                                                                                                                                                                                                 |
| `backend/internal/cloudsync/engineapi/engineapi.go`, `realengine.go`, `cloudsynctest/engine.go` | La firma nueva de `Link` y `State.LiveBacklog`; el motor simulado imita al real (`SetLinkError`, `SetLiveParts`)                                                                                                                                                                                                                     |
| `backend/internal/cloudsync/operations.go`                                                      | `adoptLink` pasa `data.epoch` a `Engine.Link` (ya no llama a `NewEpoch` en otra transacción) y anota la época de la lista de lotes completos                                                                                                                                                                                         |
| `backend/internal/cloudsync/worker.go`, `service.go`                                            | O1: la lista se guarda también vacía; `Service.legacyEpoch` y `ensureLegacyList` (GET /status antes de la carga de una época cuya lista no se ha consultado). H1: el trabajo vuelve a armar live en el mismo ciclo mientras `State.LiveBacklog`                                                                                      |
| Pruebas                                                                                         | `engine/traversal_integration_test.go`, `engine/pause_memory_integration_test.go`, `engine/helpers_integration_test.go` (la nube simulada), `cloudsync/relink_integration_test.go`, `cloudsync/worker_review_test.go`, `cloudsync/operations_test.go`, `database/stagen1_phase_g_test.go` (+ una línea en `stagen1_upgrade_test.go`) |

#### Decisiones

- **N1-GF1-D1 · live se arma por partes, con tope (H1).**
  - Un armado nunca arma más de 20 000 renglones de salida ni más de 8 MiB de registros (dos lotes llenos); lee los
    registros de 1000 en 1000 renglones, así que puede pasar del tope de bytes a lo más en lo de una lectura.
  - Si la diferencia D entre la instantánea anterior P y la del armado S es mayor, el armado arma los primeros renglones
    de D por posición y guarda S en `live_target_snapshot` y la última posición armada en `live_target_after`, sin
    cambiar P. Los armados siguientes, cada uno en su propia instantánea Sk y solo cuando la parte anterior recibió
    todos sus 200, siguen con los renglones de D de posición mayor. D queda fija: los renglones cuyo `xid` es visible en
    S y no en P. Al terminar D, P pasa a ser S y las dos columnas vuelven a `NULL`. Cada parte guarda sus lotes y su
    avance en una sola transacción, con la comprobación del estado de siempre (que ahora incluye el recorrido).
  - **Exactitud.** Cada renglón de D está en exactamente una parte (tramos de posición consecutivos de un conjunto
    fijo), y lo que confirma después de S está en la diferencia siguiente, que empieza en S. **La versión siempre crece
    por registro (contrato 8.5)**: en una parte, el registro lleva su posición mayor en esa parte más 1, como siempre;
    se lee en Sk, así que su contenido puede incluir un cambio X confirmado después de S (más nuevo que su versión). X
    está en la diferencia siguiente con una posición mayor que la de cualquier renglón del registro en D (los cambios de
    un mismo registro se ordenan por el candado de su fila o su índice único, y X confirmó después), así que llega
    después con una versión mayor y la nube lo reemplaza. Sk es anterior a la instantánea de ese armado, así que la nube
    nunca tiene un contenido posterior al del último armado. Una versión no se repite con otro contenido: sale de una
    posición, que está en una sola parte.
  - **Ningún corte a media recorrida (contrato 12.3).** Un corte va solo en un armado que cubre toda la diferencia de su
    propia instantánea (sin recorrido y dentro del tope). El diario, el de arranque y el posterior a la carga esperan al
    primero así. En él, la nube tiene exactamente la base de esa instantánea: lo de D llegó con contenido de una Sk
    anterior, y todo lo que cambió después de S llega en esa misma diferencia. `open_accounts` puede ir en cualquier
    parte (su versión es propia y crece con cada foto).
  - **La cola y `Split` quedan acotados.** Una parte se arma solo sin lotes live pendientes, así que la cola live tiene a
    lo más los lotes de un armado (unos 8 MiB). `Split` vuelve a codificar a lo más eso, y ahora lee cada lote posterior
    por separado (la memoria es la de unos pocos lotes).
  - **El trabajo no espera un ciclo entre partes.** Con `State.LiveBacklog` (lo lee después de un armado con lotes),
    arma la parte siguiente en cuanto salió la anterior, dentro del presupuesto de 30 s del ciclo; sin recorrido, live
    se sigue armando una vez por ciclo. Una parte sin ningún registro que enviar (solo renglones de la identidad de
    soporte) no deja lotes: la siguiente sale en otro ciclo.
  - **Alternativa descartada:** guardar los lotes en varias transacciones de un solo armado. No acota la memoria del
    armado (lee y arma todo D) ni la cola (cientos de lotes pendientes para `Split`).
- **N1-GF1-D2 · La época de la vinculación se decide en su misma transacción (R1).** `Engine.Link` recibe `data.epoch`
  (`cloudEpoch`). Si la época calculada en la transacción que empieza la época de la vinculación es esa (el mismo par
  vuelve a su sucursal y la nube conserva su época y sus secuencias, contrato 5.5), pone una semilla nueva ahí mismo,
  vuelve a calcular y empieza la época con el motivo `relink_same_epoch` (contrato 5.7). Devuelve si fue así
  (`LinkResult.NewEpoch`). Ya no existe el paso aparte `State` + `NewEpoch`: si algo falla, la transacción se deshace
  entera y la base queda como estaba; si el programa se detiene después, la época ya es otra. La interfaz `engineapi`
  cambió de firma (la usan el motor real, el simulado y `adoptLink`).
- **N1-GF1-D3 · La lista de lotes completos, por época (O1).** La respuesta de un lote la guarda también vacía (si el
  campo no viene, se conserva la anterior). El trabajo recuerda en qué época guardó la última lista
  (`Service.legacyEpoch`: GET /status, vincular o recuperar la vinculación, o un lote con 200). Antes de armar un lote
  `history` de una época cuya lista no se ha consultado (una época nueva dentro del mismo proceso: `sequence_gap`, la
  importación del historial, soporte), consulta GET /status. Si el primer 200 de la época nueva es de un lote live, la
  lista llega en su respuesta y no hace falta.

#### Pruebas (resultados reales)

Todas en bases desechables del clúster aislado 127.0.0.1:55499 con `iso.sh` (`-race`), salvo las mediciones (sin
`-race`, con una copia de `iso.sh` que solo lo quita).

| Prueba                                                                                                                                        | Resultado                                                                                                                                                                                                                                                                                                                          |
| --------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `./internal/cloudsync/engine` completo                                                                                                        | `ok` 51.1 s (20 pruebas; la medición se salta sin su variable). La primera corrida falló en `TestLiveTraversalAfterLongPauseWithWriters`: su pausa de 2 s fijos dejó solo 276 renglones con la máquina cargada (en la corrida aislada, 1162). Ahora la pausa dura hasta acumular 15 partes (`pauseUntil`); la segunda corrida pasó |
| `./internal/cloudsync` completo                                                                                                               | `ok` 22.4 s                                                                                                                                                                                                                                                                                                                        |
| `./internal/cloudsync/records` completo                                                                                                       | `ok` 13.6 s                                                                                                                                                                                                                                                                                                                        |
| `./internal/database -run 'StageN1\|TestCloud'`                                                                                               | `ok` 8.8 s (`TestStageN1Upgrade` comprueba la sección «Fase G»)                                                                                                                                                                                                                                                                    |
| `./internal/administration -run Cloud` (usa el motor simulado)                                                                                | `ok` 26.0 s                                                                                                                                                                                                                                                                                                                        |
| `go test -race ./internal/cloudsync/...` (sin base)                                                                                           | `ok` en todos los paquetes                                                                                                                                                                                                                                                                                                         |
| `gofmt`, `./scripts/dev.sh format` (sin cambios) y `format-check`                                                                             | sin diferencias                                                                                                                                                                                                                                                                                                                    |
| `go vet ./...` y `go vet -tags=integration ./...`                                                                                             | sin avisos                                                                                                                                                                                                                                                                                                                         |
| `GOOS=windows GOARCH=amd64 go build ./...`; `go vet` (con y sin `integration`) de `cloudsync/...`, `database` y `administration` para Windows | sin errores                                                                                                                                                                                                                                                                                                                        |

Las pruebas nuevas:

- **`TestLiveTraversalAfterLongPauseWithWriters`** (motor, topes de prueba: 60 renglones y 6000 bytes por armado). La
  pausa: escritores sin envío hasta 1069 renglones de salida. Después el envío recorre por partes mientras 6 escritores
  siguen, con una transacción de 1.5 s que cruza varias partes, y con el diario pedido en cada armado completo.
  Resultado: 89 partes, 1842 transacciones confirmadas y 209 deshechas, 239 lotes, 86 cortes. Cada renglón confirmado
  está en exactamente un lote con la versión de su posición, lo deshecho no viajó, y todos los cortes salieron fuera
  de un recorrido, se compararon y cuadraron. La nube simulada quedó igual que la base, y la tabla de salida, la cola y
  el recorrido quedaron vacíos. El vigilante tomó 1106 muestras: ninguna escritura esperó al envío. Después de cada
  armado se comprueba que la cola tiene a lo más un armado, dentro de los topes, y ningún corte si fue una parte.
- **`TestLiveTraversalContentNewerThanItsVersion`** (paso a paso, 30 categorías, partes de 10). La primera parte fija
  la instantánea objetivo y la posición del renglón 10. Después de S cambia la categoría 25, se borra la 28 y cambia la
  5, ya enviada. Resultados:
  - La 25 viajó en la tercera parte con la versión de su renglón de D y el contenido posterior a S.
  - La 28 viajó como borrada con la versión de D.
  - Ningún corte salió en las tres partes, aunque tocaba el diario y se pidió el de arranque.
  - El armado siguiente cubrió toda su diferencia: llevó los tres cambios con versiones mayores y un corte, que cuadró.
  - La nube quedó igual que la base.
- **`TestLiveTraversalSurvivesRestarts`** (escritores durante el recorrido). Rondas que reinician el motor entre armar
  y guardar, después de guardar sin enviar y con el 200 perdido (la nube aplicó el lote); en otras rondas un `Split` a
  media recorrida. Resultado: 114 partes, 24 reinicios de cada clase, 24 divisiones, 24 lotes repetidos (mismo
  `batch_id` y mismos bytes), 226 lotes, 2 cortes. Cada renglón confirmado está en exactamente un lote aplicado, la nube
  quedó igual que la base y no quedó nada.
- **La nube simulada del motor** ahora reconoce un lote repetido (el mismo `batch_id`: con los mismos bytes no lo aplica
  otra vez; con otros, falla). Por live exige que la versión de un registro que cambia crezca siempre (y por lo tanto
  nunca se repita con otro contenido). Todas las pruebas del motor pasan con esa regla.
- **`TestRealEngineRelinkSamePairWithoutWindow`** (`cloudsync`, motor real y `cloudtest`):
  - El caso del revisor: `Engine.Unlink` y `Engine.Link` con la misma vinculación y `data.epoch`, sin nada más. La época
    queda otra, con el motivo `relink_same_epoch` y las secuencias en 1. Una venta y un ciclo salen sin
    `sequence_conflict`.
  - El fallo provocado: la nube cierra la vinculación y el dueño vincula otra vez con el renglón de `cloud_state`
    ocupado por otra transacción. Resultado: `LocalSaveError` (lock_timeout de 5 s), y la época, la vinculación, la
    secuencia y el motivo quedan como estaban.
  - Vincular otra vez: la nube devuelve `data.epoch` igual a la época de la base, y la época empieza con otra semilla.
    Una venta y un ciclo salen sin ninguna parada.
- **`TestRelinkSameEpochStartsANewOne`** (motor simulado): un fallo del motor al vincular da `LocalSaveError` sin cambiar
  nada. Al vincular otra vez, la época nueva la decide `Link` (sin llamar a `NewEpoch:relink_same_epoch`).
- **`TestEmptyLegacyListIsSaved`**, **`TestLegacyListConsultedBeforeEachLoad`** y **`TestLiveBacklogIsSentInTheSameCycle`**
  (motor simulado):
  - La lista vacía se guarda.
  - Con una época nueva sin lotes live, se consulta GET /status y la lista se guarda antes del primer `BuildHistory`.
    Si el primer 200 es de un lote live, su lista basta y no se consulta.
  - A media recorrida, un ciclo arma 4 partes y envía 8 lotes. Sin recorrido, live se arma una vez por ciclo.
- **Mutaciones** (cada una se deshizo después): cada prueba falla sin su corrección.
  - Permitir el corte en la última parte: falla `TestLiveTraversalContentNewerThanItsVersion` («un corte salió a media
    recorrida»).
  - Quitar la comparación con `data.epoch`: falla `TestRealEngineRelinkSamePairWithoutWindow`.
  - Guardar solo listas no vacías: falla `TestEmptyLegacyListIsSaved`.
  - No consultar antes de la carga: falla `TestLegacyListConsultedBeforeEachLoad`.
  - No volver a armar a media recorrida: falla `TestLiveBacklogIsSentInTheSameCycle`.

#### Cifras de memoria (H1)

Esta Mac, sin `-race`; categorías con 600 caracteres de descripción; la vinculación y la carga inicial hechas antes.

|                                                                     | Antes (reproductor del revisor, un `BuildLive`)                                                          | Después (`TestLongPauseBoundedMemory`, el recorrido completo)                                                                                             |
| ------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 300 000 registros acumulados                                        | 64 lotes y 247.3 MiB guardados en **una** transacción; `BuildLive` 6.5 s; **pico del montón 1190.3 MiB** | 31 armados de a lo más 10 000 registros y 8.3 MiB cada uno (el primero: 3 lotes, 8.2 MiB, 250 ms); recorrido completo 6.5 s; **pico del montón 63.8 MiB** |
| 600 000 registros acumulados                                        | (lineal: unos 2.4 GiB)                                                                                   | 61 armados, 13.2 s; **pico 63.5 MiB** (no crece con lo acumulado)                                                                                         |
| «Venta» concurrente (7820148305 + INSERT con disparador cada 20 ms) | p99 16.7 ms, máx 21.6 ms (sin envío: p99 3.4 ms)                                                         | 300 000: p99 4.7 ms, máx 11.8 ms (sin envío: p99 2.4 ms); 600 000: p99 4.4 ms, máx 21.1 ms (sin envío: p99 4.5 ms, máx 16.2 ms)                           |

La medición se repite con `ADEL_N1_PAUSE_RECORDS=300000` en una copia de `iso.sh` sin `-race`
(`-run TestLongPauseBoundedMemory`); `ADEL_N1_PAUSE_PAD` cambia el tamaño de cada registro.

#### No comprobado

- Contra la nube local real ni con la red de verdad (la Fase F prueba contra la nube local en otra rama): cada parte
  espera los 200 de sus lotes. 300 000 registros son unas 31 partes y unos 93 lotes.
- La memoria en una computadora de restaurante o en Windows: medido solo en esta Mac. Tampoco registros más grandes que
  los de la medición; el tope de bytes (8 MiB por armado) solo se probó con los topes bajos de las pruebas.
- Un restaurante que escribiera más de 20 000 renglones de salida entre dos armados de forma sostenida quedaría siempre
  recorriendo por partes y sin cortes. No es realista: el trabajo arma cada parte en cuanto sale la anterior, así que la
  diferencia que queda al terminar un recorrido es la de unos segundos o minutos.
- R1: solo se provocó el fallo como `lock_timeout` dentro de la transacción. Matar el proceso en medio de ella no se
  probó (PostgreSQL deshace igual una transacción sin confirmar).
- O1: la consulta de la lista antes de cada carga se probó con el motor simulado. Con el motor real solo corren las
  pruebas de siempre de `cloudsync` (todas pasan).

# Fase G, correcciones 2: licencia, rutas y guarda (G2-O1, G2-O2 y G1-O3)

Rama `etapa-n1-gf2` (base `0ae25ccb`, con los ajustes X). Commits: `c7b06e46` (G2-O1), `6c79dc8b` (G2-O2), `150ca0c5`
(G1-O3) y `8221e969` (formato de la tabla de `API_V1.md`). No se tocaron `internal/cloudsync/engine`,
`cloudsync/operations.go` ni `cloudsync/worker.go`.

#### Qué se hizo

#### G2-O1: la firma falla cerrada antes de `Load`

- `backend/internal/licensing/manager.go`: campo nuevo `machineChecked`, que `checkMachine` pone al empezar (corre
  completo bajo el mutex de `Load`). `signingIdentity()` se niega con `ErrMachineUnverified` mientras sea falso. Así
  la garantía «una copia no firma» ya no depende de que el arranque llame a `Load` antes de firmar.
- Vale para todo lo que firma la llave: `SignCloud`, `CloudIdentity`, `SigningProblem`, los `.licreq`
  (`OfflineRequest`) y el cliente de licencias (activar, transferir, renovar, liberar y `shouldRefresh`). Todos pasan
  por `signingIdentity()`. En producción `loadLicense` llama a `Load` antes de devolver el gestor, así que no cambia
  nada. `SwitchInstallation` ya exigía la huella leída (`manager.machine`), que solo pone `checkMachine`.
- `backend/internal/licensing/cloudsign.go`: el comentario lo dice.

#### G2-O2: la firma negada tiene códigos propios

- `backend/internal/administration/cloud.go`: `cloudFault` llama a `cloudSignatureFault`, que da:
  - sin identidad, copiada o sin huella comprobada: los códigos de la licencia, igual que antes
    (`IDENTITY_UNAVAILABLE` 503, `LICENSE_INSTALLATION_COPIED` 409);
  - `licensing.ErrCloudPairMismatch`: **`CLOUD_IDENTITY_CHANGED` (409)**, «La identidad de esta computadora cambió
    durante la operación de Reportes en línea. No se envió nada; inténtalo de nuevo.», `details.reason: pair_mismatch`;
  - `licensing.ErrNotCloudMessage` o cualquier otra negativa: **`CLOUD_SIGNATURE_FAILED` (500)**, «No se pudo firmar
    la operación de Reportes en línea por un error del programa. No se envió nada; comunícate con soporte.»,
    `details.reason`: `not_cloud_message` o `unexpected`.
  - Ninguna firma negada responde ya `503 LICENSE_SERVER_UNAVAILABLE`.
- `backend/internal/cloudsync/view.go`: `signatureProblem` da el código y el texto de la firma negada en el estado.
  - `remote_error.code` es `identity` (con el texto de `identityView`), `identity_changed` o `signature_failed`.
  - Antes, cualquier negativa salía como `identity` con «La identidad de esta computadora no está disponible».
- `backend/internal/cloudsync/react.go`: con una firma negada que no es de la identidad, el ciclo la anota en
  `last_error` con ese código y texto (constantes `MessageIdentityChanged` y `MessageSignatureFailed`).
  - Antes no quedaba nada en el estado.
  - `state` e `identity` no cambian: siguen saliendo solo de `SigningProblem`.
- `docs/API_V1.md`: dos filas nuevas en la tabla de códigos de `cloud/*`, la fila de los códigos de la identidad
  aclarada y el párrafo de `identity`/`last_error`/`remote_error` de `GET cloud/status`.

#### G1-O3: la guarda también falla con `DELETE` (y `TRUNCATE`)

- `backend/internal/database/cloud_append_only_test.go`:
  - `TestCloudAppendOnlyTablesNeverDeleted` falla con un `DELETE` o un `TRUNCATE` sobre las 15 tablas vigiladas:
    - las 14 tablas de los tipos que solo se agregan sin las `legacy_*` (se sacan de `record-types.json`);
    - `restaurant_item_units`, de donde sale `unit_cancellation`.
  - Revisa el código de `backend/` sin pruebas y las migraciones desde la 0033, igual que la guarda de `UPDATE`. El
    recorrido ahora es compartido (`backendSources`).
  - Un `DELETE` con la tabla armada en tiempo de ejecución (`"DELETE FROM app."+tabla`,
    `fmt.Sprintf("DELETE FROM app.%s", …)`) no se puede revisar por nombre. Solo se admiten los tres que existen hoy
    (`allowedDynamicDeletes`, con el número exacto por archivo). La prueba lee del mismo archivo las tablas a las que
    puede ir cada uno y comprueba que ninguna sea de las vigiladas:
    - `legacyimport/write.go`: `historyTables` (las `legacy_*` y `legacy_price_history`), al reemplazar un lote;
      contrato §9.7;
    - `legacyimport/write_live.go`: `liveTables` (catálogo, áreas, mesas y usuarios: tipos que cambian);
    - `catalog/persistence.go`: las tres relaciones de una promoción.
  - `TestAppendOnlyDeletesDetector`: 16 casos del detector.
- **Casos que existen hoy: ninguno.**
  - Busqué con `grep` en todo `backend/` (Go sin pruebas y `migrations/`). Los `DELETE` son de otras tablas o son los
    tres dinámicos de arriba.
  - Ninguna llave foránea `ON DELETE CASCADE` apunta a las 15 tablas. En las migraciones 0001 a 0033 solo hay tres
    cascadas, todas de `license_seats`.
  - Ningún `TRUNCATE` en el código. En las migraciones solo hay disparadores `BEFORE TRUNCATE` que lo impiden.
- Las once `legacy_*` quedan fuera, como dice el contrato §9.7.

#### Decisiones

- **N1-GF2-D1 (G2-O1):** antes de `Load` se responde con `ErrMachineUnverified`, el error que ya existe, y no con uno
  nuevo.
  - Motivo: es literal («no se pudo comprobar la huella de esta computadora»).
  - Las rutas ya lo traducen (`IDENTITY_UNAVAILABLE` con `reason: machine_unverified`) y el estado de la nube también
    (`identity.reason: machine_unverified`). No hay que tocar ningún consumidor.
  - La marca está solo en `signingIdentity()`, como pedía el encargo. `Accept` sigue revisando solo `copied` y
    `machineUnverified` (ver «No comprobado»).
- **N1-GF2-D2 (G2-O2):** dos códigos en lugar de uno con `details.reason`.
  - `CLOUD_IDENTITY_CHANGED` (409) se arregla reintentando: al reintentar se usa la identidad vigente, y una identidad
    nueva sin licencia responde `CLOUD_LICENSE_REQUIRED`.
  - `CLOUD_SIGNATURE_FAILED` es un error del programa que reintentar no arregla. Por eso es **500**, el primero de la
    API: 503 invitaría a reintentar.
  - Las negativas de la identidad conservan los códigos de la licencia, porque es el mismo estado que impide usarla
    (como ya documentaba `API_V1.md`).
- **N1-GF2-D3 (G2-O2):** en el estado, la firma negada que no es de la identidad va a `last_error`/`remote_error` con
  su código, no a `identity`.
  - Motivo: `identity` (y `state: identity`) describe una identidad que no puede firmar. Un cambio a media operación o
    un error del programa no lo es.
- **N1-GF2-D4 (G1-O3):** la guarda incluye `TRUNCATE` sobre las mismas tablas.
  - Motivo: tiene el mismo efecto que un `DELETE` y no dispara ningún disparador de renglón.
  - Los `DELETE` con la tabla armada se admiten solo con el número exacto por archivo y con sus tablas leídas del mismo
    archivo. Si aparece uno nuevo, o uno de los de hoy puede llegar a una tabla vigilada, la prueba falla.

#### Pruebas (resultado real)

| Prueba                                                                                                                                                                         | Resultado                                                                                                                           |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------- |
| `go test -race -count=1 ./internal/licensing/` (unitarias)                                                                                                                     | ok, 21.7 s                                                                                                                          |
| `TestSigningRefusedBeforeLoad` (nueva)                                                                                                                                         | PASS. Sin la corrección (`manager.go` de `HEAD~`) falla: las 8 comprobaciones de «antes de Load» dan `<nil>`.                       |
| `TestCloudFaultForSignatureRefusals` (nueva, `administration`)                                                                                                                 | PASS. Con `licenseFault` en lugar de `cloudSignatureFault` falla con `LICENSE_SERVER_UNAVAILABLE`.                                  |
| `TestSignatureRefusedForOtherReasons` (3 subpruebas) y `TestSignatureProblemOfTheIdentity` (nuevas, `cloudsync`)                                                               | PASS. Sin el `noteError` de `react.go` falla: el último error queda vacío.                                                          |
| `TestCloudAppendOnlyTablesNeverDeleted` y `TestAppendOnlyDeletesDetector` (nuevas)                                                                                             | PASS.                                                                                                                               |
| Guarda de `DELETE` contra un archivo de Go temporal (`DELETE FROM app.payments`, `app.restaurant_item_units`, `TRUNCATE app.cash_movements` y un `DELETE` con la tabla armada) | FAIL con los 4 hallazgos. El archivo se borró.                                                                                      |
| Guarda de `DELETE` con `"payments"` agregado a `historyTables`                                                                                                                 | FAIL: «puede ir a app.payments». Se restauró.                                                                                       |
| `iso.sh … gf2 ./internal/licensing -count=1`                                                                                                                                   | ok, 25.2 s                                                                                                                          |
| `iso.sh … gf2 ./internal/administration -run 'Cloud\|License' -count=1 -v`                                                                                                     | ok, 49.3 s: 14 pruebas PASS, entre ellas `TestCloudRoutes`, `TestCloudRoutesWithTheRealEngine` y `TestCloudRoutesWithoutTheEngine`. |
| `iso.sh … gf2 ./internal/database -count=1`                                                                                                                                    | ok, 30.7 s                                                                                                                          |
| `iso.sh … gf2 ./internal/cloudsync -count=1`                                                                                                                                   | ok, 15.9 s                                                                                                                          |
| `go test -count=1 ./...` (unitarias de todo `backend/`, al final)                                                                                                              | todo ok                                                                                                                             |
| `go test ./internal/apicontract/` (`API_V1.md` sigue explicando cada operación)                                                                                                | ok                                                                                                                                  |

- `gofmt -l` vacío.
- `go vet ./...` y `go vet -tags=integration` de los 4 paquetes tocados: sin avisos.
- `GOOS=windows GOARCH=amd64 go build ./...`: ok. `GOOS=windows GOARCH=amd64 go vet` de los 4 paquetes, con y sin
  `-tags=integration`: sin avisos.
- `./scripts/dev.sh format` y `format-check`: ok. Las filas nuevas de la tabla caben en el ancho que ya tenía, así que
  no se realineó.

#### No comprobado

- `Accept` antes de `Load` (G2-O1) **no** falla cerrada. Solo revisa `copied` y `machineUnverified`. Hoy ningún
  camino lo llama antes de `Load` (el gestor sale de `loadLicense` ya cargado) y no firma nada. No lo cambié porque
  queda fuera del encargo.
- `CLOUD_IDENTITY_CHANGED` no lo provoqué de punta a punta (una identidad nueva entre el desafío y la firma de un
  `POST cloud/link` real). Lo probé con `cloudFault` y con un firmante que niega `SignCloud` dentro del ciclo y de
  `GET cloud/status` (motor simulado y nube simulada).
- La pantalla del escritorio para los dos códigos nuevos es de la N2.

---

#### Preparación de la Fase F (F0): la nube local y el paquete del historial real

Hecha el 7/12/2026 en la ola 1, sin código de AD-EL POS ni cambios en el repositorio o los árboles de trabajo. Todo
quedó fuera del repositorio, en el directorio temporal de la etapa (`<directorio temporal>/nube-local/` y `<directorio temporal>/legacy-data/`).

**Qué quedó**

- **La nube local** (`<directorio temporal>/nube-local/`): ADEL POS Cloud 1.0.0 compilada del clon de la etiqueta `v1.0.0` (commit
  `1c2b66f`, sin cambiar sus archivos versionados), con su propio clúster de PostgreSQL 18 en **127.0.0.1:55720**
  (base `adelcloud_local`, usuarios `adelcloud_local_owner` y `adelcloud_local_app`) y la API en **127.0.0.1:8720**,
  entorno `test`. Dirección para AD-EL POS: `http://127.0.0.1:8720/api/v1`. Se maneja con `nube.sh` (iniciar,
  detener, estado, reiniciar la base, simular red, `admin`, `sim`, `license-test`, `sql`, `cifras` y la prueba de
  punta a punta). Quedó **detenida**.
  - `MANUAL.md`: cómo arrancar y detener, emitir las licencias de prueba, crear cuenta, sucursal y clave, simular
    «sin internet» y «nube lenta», ver lo recibido y comparar cifras.
  - `bin/`: `adelcloud` y `pos-simulator` (del clon), `license-test` (de `etapa-n1`, `dbc49394`) y `proxy-lento`.
  - `config/llaves-test.json`: las llaves **públicas** `test` de los vectores de licencias (`adelpos-test-fixture-a`
    y `-b`), con el formato de la exportación del servidor de licencias (`ADELCLOUD_LICENSE_KEYS_FILE`), y
    `config/vectors-licencias.json`, copia exacta de `contracts/licencias/v1/fixtures/vectors.json`.
  - `consultas/cifras.sql`: ventas, cobros, movimientos y cortes de caja, cancelaciones e historial anterior de una
    sucursal en un rango de instantes, más cuarentena, columnas descartadas y cortes de control.
  - `e2e-local.sh`: copia adaptada de `scripts/e2e-local.sh` de la nube (los programas ya compilados, el clúster
    55720, base `adelcloud_e2e`, API en 8720).
  - `herramientas/proxy-lento/`: un reenviador TCP con retardo, límite de velocidad y modos «cortar» y «colgar»
    (solo biblioteca estándar).
- **El paquete del historial real** (`<directorio temporal>/legacy-data/`, 0700): `historial-real.adelmig` y su frase de paso
  `frase.txt` (0600, generada al azar), para la carga inicial de la Fase F. **No se importó.**

**Decisiones**

- **N1-F0-D1. Un guion propio en lugar de `dev-db.sh`.** `scripts/dev-db.sh` y `e2e-local.sh` de la nube fijan el
  puerto 55710 (el de la nube local del propietario, N1-D5) y la carpeta `.local/` del clon. `nube.sh` es una copia
  adaptada: otro puerto (55720), otra carpeta, otros usuarios y una sola base, con las mismas reglas (solo
  127.0.0.1, sin sockets de Unix, `scram-sha-256`, contraseñas al azar en un archivo 0600). Se niega a arrancar si
  el puerto ya está ocupado y nunca usa 55710, 55432, 8181 ni 8443.
- **N1-F0-D2. La nube confía en las dos llaves `test` de los vectores de licencias**, no solo en la de
  `pos-simulator llaves-dev` (`fixture-a`): así también sirven las licencias de `license-test --kid
adelpos-test-fixture-b`. Solo llaves públicas. La nube solo arranca con ellas porque su host público es local
  (`config.CheckKeys`).
- **N1-F0-D3. Host público `127.0.0.1:8720`, con cambio a `localhost:8720`.** Es la dirección que pide el encargo.
  El contrato (§2.1) nombra `http://localhost:8710` como la excepción de una nube local de pruebas: si AD-EL POS
  admite `http` solo con `localhost`, `nube.sh host localhost` cambia `ADELCLOUD_PUBLIC_HOST` y reinicia la API. La
  nube rechaza una firma hecha para otro host (`401 signature_invalid`).
- **N1-F0-D4. «Nube lenta» con un proxy delante, en el mismo puerto.** El host entra en cada firma, así que el proxy
  ocupa 8720 y la API pasa a 8721 por dentro con el mismo `ADELCLOUD_PUBLIC_HOST`: AD-EL POS no cambia de dirección.
  «Sin internet» de tres formas: detener la API (conexión rechazada), congelarla con SIGSTOP (conexión aceptada sin
  respuesta) o el proxy en «cortar» o «colgar».
- **N1-F0-D5. Las cifras se comparan con SQL.** ADEL POS Cloud 1.0.0 no tiene reportes todavía (son una etapa
  posterior de la nube). `consultas/cifras.sql` lee `facts.records` contando solo lo que un reporte contaría: no
  borrados, que siguen en el POS (`missing_in_pos = false`) y, del historial anterior, solo los lotes vigentes
  (completos y no reemplazados); el rango es `[desde, hasta)` en instantes, el mismo del reporte de AD-EL POS.
- **N1-F0-D6. La nube se compila con la caché de módulos del usuario** (`GOMODCACHE=~/go/pkg/mod`): `pgx v5.13.0` no
  está en la del proyecto. Con `GOPROXY=off`, sin descargar nada.
- **N1-F0-D7. La preparación del paquete, toda dentro de la carpeta 0700.** El servidor se compiló desde una copia
  `git archive` de `etapa-n1` (`dbc49394`) dentro de `<directorio temporal>/legacy-data/`; `legacy-prepare` corrió con `TMPDIR` en esa
  carpeta (ahí van su carpeta de trabajo y su bloqueo) y la frase por la entrada estándar. Su salida JSON se guardó
  0600 solo para sacar conteos, tiempos y tamaños, y se borró con todo lo demás.

**Pruebas (resultado real, 7/12/2026)**

- **Arranque**: `nube.sh iniciar` creó el clúster, aplicó las 2 migraciones de la nube y levantó la API
  (`/api/health` → `{"status":"ok","environment":"test"}`, `license_keys=2`), en 1.8 s. Detener y volver a iniciar,
  `reiniciar-base --si` y el modo proxy, también bien.
- **Licencias de `license-test` aceptadas por la nube** (con identidades del simulador, `--server-id` y
  `--public-key`): una suscripción con `--cloud plan` (llave `fixture-a`) vinculó con la función `cloud` «activa»;
  una perpetua **sin** `cloud` (llave `fixture-b`) vinculó «inactiva (not_in_features)» y la carga inicial se
  rechazó; su revisión 2 con `--cloud plan` (mismo `license_id` y `activation_id`), entregada, quedó «activa» y la
  carga inicial pasó; una suscripción con `--cloud addon` vinculó por `http://localhost:8720` con
  `nube.sh host localhost`, y la misma clave por `http://127.0.0.1:8720` dio `401 signature_invalid`.
- **Simulador y `admin`**: carga inicial de 14 261 registros en 8 lotes (909 ms) con su corte de control posterior
  que cuadra; `operar` (30 y 5 cuentas, con cierre de turno) y `corte-control` que cuadra; `admin listar`,
  `registros` (14 568 registros por tipo), `cuarentena` (ninguno) y `alertas` (solo `link_created`);
  `admin desvincular` → la instalación ve `installation_unlinked` con motivo `by_admin`.
- **Red simulada**: `lenta 1s` → `/api/health` en 2.0 s y un `operar` en 6.2 s; `lenta 0s 100000` → una carga
  inicial de 3 656 registros sin comprimir en 30.3 s; `cortar` → `connection reset` (el simulador: `broken pipe`);
  `colgar` y `pausar` → sin respuesta hasta el plazo (`curl --max-time 3`); `api-detener` → conexión rechazada; al
  volver, el lote pendiente salió primero y en orden.
- **Prueba de punta a punta** (copia adaptada): **23 pasos en 20 s, «TODO BIEN»**, sin cuarentena, sin columnas
  descartadas ni `control_mismatch`.
- **`consultas/cifras.sql`** corrió sobre los datos del simulador (todas sus secciones, con 3 cortes de control que
  cuadran, 0 en cuarentena y 0 columnas descartadas).
- **El paquete del historial real**: `legacy-prepare` leyó el respaldo (126 MiB, SQL Server 2012) y escribió un
  paquete **verificado** de 16.6 MiB (17 418 042 bytes): 50 tablas y 1 536 808 filas (2 tablas y 3 columnas
  omitidas por el lector). Tiempos: 40.1 s en total (arranque de SQL Server 11.0 s, restauración
  2.5 s, lectura 22.3 s, escritura 3.3 s, verificación 2.0 s, limpieza 0.3 s; la imagen ya estaba descargada). Sin
  restos de una preparación anterior; al terminar, 0 contenedores y 0 volúmenes. Docker Desktop lo abrió esta
  preparación y quedó cerrado.
- Al terminar: la nube local detenida (55720, 8720 y 8721 libres), su base vacía; el clúster 127.0.0.1:55710 siguió
  con el mismo proceso de antes, sin tocarse; el clon de la nube sin cambios en sus archivos versionados.

**No comprobado**

- AD-EL POS de verdad contra la nube local: su cliente todavía no existe (Fases C a E). Todo se probó con el
  simulador de la nube y licencias de `license-test`.
- `license-test issue --identity` con la carpeta `identity` de un Go temporal (se usaron `--server-id` y
  `--public-key`).
- La alerta `excluded_columns_dropped` no se provocó (el simulador nunca manda columnas excluidas); su consulta lee
  `detail.count` según el código de la nube.
- La importación del paquete real (es de la Fase F) y las cifras de un día real comparadas con los reportes de
  AD-EL POS.
- Los modos «colgar» y «pausar» con un cliente que no sea `curl`.

## Fase F: pruebas contra la nube local (§9)

Rama `etapa-n1-f` (con A a E fusionadas). Un AD-EL POS de prueba **de verdad** —el servidor Go compilado de la rama,
en `test_mode`, con su base en un clúster aislado, su identidad y licencias de prueba de `cmd/license-test`— habló con
la nube local de la Fase F0 (ADEL POS Cloud 1.0.0, clúster 127.0.0.1:55720 y API 127.0.0.1:8720) solo por sus rutas
`cloud/*` y su trabajo de envío; la operación del restaurante, por la API real (`/api/v1`), como el escritorio. Ninguna
prueba llamó a `cloud.sicrat.com` ni a `licensing.sicrat.com` (el servidor de licencias del Go de prueba es un puerto de
loopback sin nadie); no se tocó el clúster 55710 ni la instalación real (55432, 8181, 8443).

### Qué se hizo (archivos)

| Archivo                                                     | Qué                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| ----------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `scripts/nube-local-e2e.py`                                 | El guion reproducible (Python, solo biblioteca estándar; no corre en ninguna suite). Crea una base `adel_pos_test_ff_*` en un clúster aislado, escribe la configuración con `test_mode`, migra, arranca el binario (`serve`), configura con `POST setup`, activa con una licencia de `license-test`, siembra catálogo, mesas y turno y recorre los escenarios contra una nube local manejada con su `nube.sh` (`--nube <carpeta>`). Comprueba con la base de la nube (solo lectura), con la base de prueba y con los reportes de AD-EL POS por HTTP. Deja `<trabajo>/resumen.json` (conteos, tiempos y cifras agregadas) y borra su base al terminar (salvo `--conservar`). Se niega a los puertos prohibidos y a una nube que no sea de loopback |
| `backend/cmd/ad-el-pos-server/cloud.go` (+ `cloud_test.go`) | `ADEL_TEST_CLOUD_INTERVAL`, solo con `test_mode`: la espera entre ciclos sin nada pendiente (de 1 s a 5 min; inválida, se ignora y lo dice la bitácora). No cambia la espera creciente ni ninguna otra regla del envío                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| `backend/internal/licensing/no_real_server_test.go`         | El guion entra en la lista de archivos de pruebas que no pueden nombrar el servidor de licencias real                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |

Escenarios (`--escenarios`): `vincular`, `dia`, `respaldo`, `historial`, `latencia`, `atraso`, `desvincular` y
`historial-paquete` (la carga inicial con un paquete `.adelmig`, la frase por la entrada estándar). Uso típico:

```sh
./nube.sh iniciar        # en la carpeta de la nube local
ADEL_E2E_APP_PASSWORD=… python3 scripts/nube-local-e2e.py --nube <carpeta de nube.sh> --trabajo <carpeta nueva> \
    --servidor <bin/ad-el-pos-server> --license-test <bin/license-test> [--pg-port 55499] [--escenarios …]
```

### Decisiones

- **N1-F-D1 · Un guion en Python que maneja el binario de verdad**, no una prueba de Go: la especificación pide un
  AD-EL POS de prueba real (`serve` con su configuración, su identidad y su pool propio del envío) y la nube local se
  maneja con su propio guion. Va en `scripts/` porque es genérico y sin datos reales; necesita la nube local (un clon
  de ADEL POS Cloud con `nube.sh`, como la de F0).
- **N1-F-D2 · `ADEL_TEST_CLOUD_INTERVAL`.** Con los 5 minutos de la guía, cada comprobación esperaría un ciclo. Solo
  con `test_mode` (que ya exige una base `adel_pos_test_*`) se acorta la espera entre ciclos sin nada pendiente; la
  espera creciente (30 s a 30 min), `Retry-After` y las pausas de una hora no cambian, así que las pruebas de la nube
  caída esperan lo mismo que en producción.
- **N1-F-D3 · El guion sondea el estado en la base de prueba, no `GET cloud/status`.** Esa ruta consulta la nube cada
  vez (un desafío y un `GET /status` firmados) y comparte con el envío el límite de desafíos de la nube (contrato
  16.2: 60 por minuto por dirección). Consultarla cada segundo hizo que la nube respondiera `429 rate_limited` a los
  lotes y frenó la primera carga con el historial real (se abortó y se repitió; ver «Pruebas»). El guion lee
  `app.cloud_state`, `app.cloud_batches` y `app.cloud_outbox` y llama a la ruta una sola vez al final de cada espera.
- **N1-F-D4 · «Otro entorno»** con una nube de mentira en loopback que responde `/api/health` con `production`: así se
  comprueba que AD-EL POS no presenta la clave (la nube de mentira solo recibió `GET /api/health`) y que la misma clave
  vincula después con la nube local.
- **N1-F-D5 · El mismo lote dos veces** sin tocar código: con la nube lenta (4 s por bloque en cada sentido), el guion
  mira el registro de la API y, en cuanto la nube responde `200` a un lote, apaga el POS de golpe (`SIGKILL`) antes de
  que le llegue la respuesta; al arrancar, el POS reenvía el lote idéntico y la nube responde `duplicate: true`.
- **N1-F-D6 · Restaurar un respaldo** con el formato de los respaldos de AD-EL POS (`pg_dump -Fc`) y `pg_restore` en la
  base borrada y creada otra vez con el mismo nombre (otro OID: otra época).
- **N1-F-D7 · El historial se importa en una instalación limpia aparte.** La importación exige una instalación sin
  operación ni catálogo propio (9H, `LEGACY_INSTALLATION_NOT_CLEAN`), así que el escenario `historial` usa un segundo
  POS limpio, lo vincula a otra sucursal y después importa el historial sintético con la sucursal vinculada (época
  nueva a propósito), cortando la conexión con el último lote pendiente.
- **N1-F-D8 · Las cifras se comparan por instantes**: la nube como `consultas/cifras.sql` (no borrados y que siguen en
  el POS) en el rango `[from, until)` que devuelve el propio reporte de AD-EL POS. Los cierres se comparan con los
  cortes definitivos de «Cortes parciales y cierres» (`cash.cuts`, por el instante del corte): «Turnos de caja»
  agrupa por la fecha comercial del turno, que es la fecha de apertura sin la hora de inicio del día (diseño de la
  etapa 7), y pasada la medianoche cae en otro día que el periodo. El historial se compara por año redondeado a
  centavos: la nube suma a la escala de la columna (el IVA del anterior trae 4 decimales) y el reporte muestra
  centavos.
- **N1-F-D9 · La corrida con el historial real**, con todas las reglas de `CLAUDE.md` §0: una copia `git archive` de
  la rama compilada dentro de la carpeta 0700 del paquete, un clúster propio en 127.0.0.1:55497 creado ahí (solo TCP,
  sin sockets de Unix), el Go de prueba con `TMPDIR` y su carpeta de trabajo ahí, la frase solo por la entrada
  estándar. Primero se importa el paquete (sin vincular) y después se vincula: la carga inicial lleva todo el
  historial. Al terminar se borró todo (ver «Limpieza»).

### Pruebas (resultado real)

Todo con el binario de la rama (`go build ./cmd/ad-el-pos-server`, compilación de desarrollo) en `test_mode` con
`ADEL_TEST_CLOUD_INTERVAL=5s`, contra la nube local de F0 en el modo directo o con su proxy (`nube.sh lenta`, `cortar`,
`colgar`, `api-detener`). Bases `adel_pos_test_ff_*` en el clúster aislado 55499 (sintéticas) y en un clúster propio
55497 (el historial real). La corrida sintética completa (`vincular,dia,respaldo,historial,latencia,atraso,
desvincular`, 8/12/2026 00:32–00:39) terminó **«PRUEBA CONTRA LA NUBE LOCAL: TODO BIEN»** en 7 min 38 s. Las tablas
de la venta medida y del atraso salen de corridas aparte en servidores nuevos (`vincular,latencia`, `vincular,atraso`
con 1500 y con 4000 cuentas, 00:40–00:49), también «TODO BIEN».

**1. Vincular.** `POST cloud/link` con una dirección de **otro entorno** (una nube de loopback que responde
`production`): `409 CLOUD_OTHER_ENVIRONMENT`, y esa dirección solo recibió `GET /api/health` (la clave nunca se
presentó). Con la **misma clave** vinculó después con la nube local, con una suscripción **sin `cloud`**: quedó
vinculada y en pausa `cloud_inactive` (`cloud.active: false`), sin ningún lote aceptado. La revisión 2 de la misma
licencia **con `cloud`** (mismo `license_id` y `activation_id`), importada con `POST license/import`: el aviso
despertó al trabajo, la entregó (`cloud_license_delivered`, `cloud_active: true`; la nube guardó la revisión 2) y la
carga inicial (65 registros en 1 lote) quedó completa en 2.2 s.

**2 y 7. Un día de operación por la API real, y las cifras.** 200 cuentas (mesa, unión de mesas y para llevar), 203
cobros en efectivo y con tarjeta de débito (parciales y totales, con cambio), propinas, 4 devoluciones, descuentos y
cargos de cuenta, las **cancelaciones por los tres caminos** (`item.cancelled`, `item.modified` reduciendo una partida
con variante y `account.cancelled` de una cuenta en una **unión** de mesas), un turno con ingreso, retiro, **corte
parcial** y **cierre**, y catálogo y configuración que cambian (el precio de un producto; el nombre y el teléfono del
restaurante, con `PUT settings`: la nube tiene los nuevos —comprobado en otra corrida `vincular,dia`, 00:51–00:54,
«TODO BIEN»—). La nube terminó con **exactamente** los
registros del POS (1152 vigentes, comparados por tipo e identificador contra las tablas de la base: ninguno de más ni
de menos), 0 en cuarentena, 0 columnas descartadas y el corte de control `match`. Cifras del día comercial (el rango
`[from, until)` del propio reporte), iguales en los dos lados:

| Cifra                                                                      | AD-EL POS (reporte)            | Nube (`facts.records`)                                                                         |
| -------------------------------------------------------------------------- | ------------------------------ | ---------------------------------------------------------------------------------------------- |
| Venta neta / IVA (`sales.summary`)                                         | 4271.50 / 589.22               | 4271.50 / 589.22 (53 renglones de `sales_recognitions`)                                        |
| Descuentos / cargos                                                        | 120.00 / 60.00                 | 120.00 / 60.00                                                                                 |
| Cobros e importe cobrado (`payments.by_method`)                            | 203 / 27586.50                 | 203 / 27586.50                                                                                 |
| Por forma: efectivo / tarjeta de débito                                    | 25172.50 / 2414.00             | 25172.50 / 2414.00                                                                             |
| Propinas / devoluciones                                                    | 180.00 / 80.00                 | 180.00 / 80.00                                                                                 |
| Cortes de caja (`cash.cuts`): parciales / definitivos                      | 1 / 1                          | 1 / 1 (`cash_shift_reports`)                                                                   |
| Cierre: esperado / contado / diferencia                                    | 25722.50 / 1500.00 / −24222.50 | igual (`cash_shift_closures`)                                                                  |
| Cuentas canceladas: cuentas / unidades / importe (`sales.voided_accounts`) | 1 / 4 / 316.00                 | 1 / 4 / 316.00                                                                                 |
| Unidades canceladas por los tres caminos (`products.cancelled`)            | 8 / 804.00                     | 8 / 804.00: `account.cancelled` 4, `item.cancelled` 1, `item.modified` 3 (`unit_cancellation`) |

La venta neta es menor que lo cobrado porque las ventas medidas (abajo) son para llevar, cobradas y no entregadas:
los dos lados las reconocen al entregarse.

**3. La red.** Con operación entre medias, cada vez:

| Estado                                                   | Qué pasó                                                                                                                                                                                                                                                                                        |
| -------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Nube caída (`api-detener`), con un lote `live` pendiente | El envío quedó en pausa `network` (espera creciente); al volver, retomó y quedó al día en 30.3 s, sin perder ni duplicar (la comparación por identificador lo confirma)                                                                                                                         |
| Conexión cortada (`cortar`, `connection reset`)          | Igual: al día 30.3 s después de `normal`                                                                                                                                                                                                                                                        |
| Nube lenta (3 s por bloque en cada sentido)              | Siguió enviando; al día en 15.7 s                                                                                                                                                                                                                                                               |
| Nube colgada (`colgar`: acepta y nunca responde)         | El ciclo esperó su plazo; al día 31.3 s después de `normal`                                                                                                                                                                                                                                     |
| El mismo lote dos veces                                  | El POS se apagó de golpe (`SIGKILL`) justo después del `200` de la nube, antes de recibirlo; al arrancar reenvió el lote idéntico: `duplicate: true`, la nube lo tiene una sola vez (`ingest.batches`) y la respuesta repite los conteos de la primera vez (5 aplicados), como dice el contrato |
| Carga inicial cortada                                    | Historial sintético: la nube se detuvo 40 s con el último lote pendiente; historial real: al 30 % (abajo). Las dos retomaron y terminaron completas                                                                                                                                             |

**Una venta no se detiene, no falla ni tarda más** (escenario `latencia`, una venta completa para llevar: abrir,
enviar a cocina, cobrar; 30 por estado, alternando con la nube normal y midiendo **mientras el envío espera a la
nube**: con la nube colgada y la lenta, el ciclo tenía su candado 7820148312 al terminar de medir):

| Estado       | Mediana | p95     | Máximo   |
| ------------ | ------- | ------- | -------- |
| Normal (150) | 34.6 ms | 50.0 ms | 106.5 ms |
| Colgada      | 31.4 ms | 47.6 ms | 111.6 ms |
| Caída        | 36.3 ms | 46.9 ms | 47.7 ms  |
| Lenta        | 36.8 ms | 56.3 ms | 105.2 ms |
| Cortada      | 35.8 ms | 55.8 ms | 81.3 ms  |

Ninguna venta falló (cada una con su `200`) y todas llegaron después a la nube: un error del envío nunca deshizo una
venta. En la corrida completa (sin alternar) las medianas fueron 30.5–36.0 ms en todos los estados.

**4a. Restaurar un respaldo.** Respaldo (`pg_dump -Fc`) después del cierre; después, un turno nuevo y dos ventas (que
llegaron a la nube); se restauró (0.8 s) y al arrancar el POS calculó otra época: la nube abrió la época 2, la carga
inicial se repitió completa (al día en 1.1 s) y los **11 registros** posteriores al respaldo quedaron «ya no están en
el POS» (`missing_in_pos`), con las alertas `data_restored` y `records_missing_after_restore`. La nube volvió a tener
exactamente lo del POS y las cifras del día volvieron a cuadrar; 2 cortes, los dos `match`.

**4b. Importar el historial con la sucursal vinculada** (instalación limpia aparte, N1-F-D7): el paquete sintético
(32 664 bytes) se importó en 1.0 s con la sucursal vinculada y empezó una **época nueva a propósito** (época 2 en la
nube); la carga inicial (2061 registros en 2 lotes `history`) se cortó 40 s con el último lote pendiente y terminó al
volver. Registros del historial: `legacy_sales` 240, `legacy_sale_lines` 503, `legacy_payments` 242,
`legacy_sales_recognitions` 508, `legacy_line_complements` 364 y los demás tipos `legacy_*`; 3 cortes `match` (8
tablas y las 2 del historial). Las cifras por año de la nube (lotes vigentes, zona del lote) y los reportes de
AD-EL POS con «Datos: Solo sistema anterior» (`sales.summary` y `payments.by_method`, `data_source=legacy`, un año a la
vez) cuadran en los 8 años (2019–2026).

**5. Desvincular desde la nube** (`admin desvincular`): el siguiente ciclo recibió `installation_unlinked`; el estado
dice `stopped` con «Esta sucursal ya no está conectada a ADEL POS Cloud.», y una venta posterior no salió: 0 lotes
más en la nube.

**6. Recepción**, en cada escenario: `admin cuarentena` 0, `records.excluded_columns_dropped` nunca mayor que 0 (la
bitácora del POS no tiene `cloud_batch_records_rejected` ni `cloud_checkpoint_mismatch`) y ninguna alerta
`excluded_columns_dropped`, `control_mismatch`, `record_quarantined`, `record_changed_same_version` ni
`batch_id_conflict`; todos los cortes de control `match`.

**8. Un atraso largo** (escenario `atraso`, cada uno en un POS nuevo y vinculado; ventas sintéticas para llevar
(efectivo y débito), 4 a la vez, con la nube detenida; `GODEBUG=gctrace=1` en el servidor para ver el montón de Go):

|                                                                                                               | 1500 cuentas (≈ 12 días del restaurante)                                         | 4000 cuentas (≈ 1 mes)              |
| ------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------- | ----------------------------------- |
| Ventas con la nube caída                                                                                      | 53.1 s, ninguna falló                                                            | 156.3 s, ninguna falló              |
| Renglones en la salida al volver                                                                              | 10 876                                                                           | 29 001                              |
| Lotes `live` al volver                                                                                        | el pendiente (228 registros) + 5000 + 2653                                       | el pendiente (216) + 4 × 5000 + 788 |
| **Primer armado `live`** (de la respuesta al lote pendiente al primer desafío siguiente, visto desde la nube) | **0.23 s** (7653 registros)                                                      | **0.6 s** (20 788 registros)        |
| Montón de Go mientras se ponía al día: máximo al empezar una recolección / máximo vivo                        | 50 MB / 23 MB                                                                    | 93 MB / 46 MB                       |
| Memoria del proceso (RSS) antes → pico                                                                        | (el servidor ya tenía 232 MB de las ventas)                                      | 60.9 → 156.6 MB                     |
| Al día desde que volvió la nube                                                                               | 41.1 s (casi todo es la espera creciente que estaba corriendo; enviar tomó ~1 s) | 59.0 s (ídem; enviar ~1.5 s)        |
| Completo                                                                                                      | La nube con exactamente lo del POS, 1 corte `match`                              | Ídem (21 068 registros)             |

El armado de una sola vez crece lineal: unos 2.2 KB vivos por registro pendiente (unos 4.5 KB contando la basura
antes de recolectar) y ~30 000 registros por segundo. Para días o un mes de atraso **no es un riesgo** (decenas de MB,
menos de un segundo). Para un atraso de muchos meses sí crece: con el volumen de este restaurante (~5 registros por
cuenta, ~120 cuentas por día), unos 125 MB vivos por trimestre (~250 MB de montón) y del orden de 0.5 GB vivos (~1 GB
de montón) por año; si eso preocupa, armar `live` por partes sería un cambio del motor (Fase C), no de esta fase. No se midió más allá de 21 000 registros (No comprobado).

**La carga inicial con el historial del primer restaurante** (8/12/2026, clúster propio 55497, N1-F-D9). Solo
conteos, tiempos, tamaños y cifras agregadas por año.

- **Importación** (en la instalación limpia, sin vincular): paquete de 17 418 042 bytes subido en 17 partes (0.2 s),
  analizado en 4.1 s e importado en 32.5 s, sin diferencias.
- **Vincular y carga inicial completa: 511.2 s** desde `POST cloud/link` hasta «al día», con un **corte a propósito
  al 30 %** (685 317 de 2 258 487 registros enviados): la nube estuvo detenida 40.6 s y el envío retomó 50.2 s después
  de que volvió (su espera creciente); 90.9 s perdidos, así que la carga en sí tomó **420.3 s (7.0 min)**, unos
  5400 registros por segundo.
- **Lotes y volumen:** 521 lotes `history` (de 545 a 4999 registros, 4335 en promedio; los de renglones grandes
  llegan antes a los 4 MiB sin comprimir) más 2 `live` de un registro cada uno;
  2 258 488 registros de la carga; 85.7 MB comprimidos guardados por la nube (`ingest.batches.raw`, 164 KB por lote en
  promedio). La nube procesó cada lote en 259 ms en promedio (máximo 6.0 s) y respondió **215 veces `429
rate_limited`** a los 740 desafíos de la ventana: el límite de desafíos por dirección de la nube (contrato 16.2) es
  lo que marca el ritmo (unos 75 lotes por minuto); el envío esperó cada `Retry-After` sin perder nada. En la base de
  la nube, `facts.records` ocupó 2.9 GB.
- **Registros por tipo** (la nube, igual a la base por identificador, 2 258 490 vigentes): `legacy_sales` 226 170,
  `legacy_sale_lines` 722 400, `legacy_sales_recognitions` 722 174, `legacy_line_complements` 328 489,
  `legacy_payments` 225 810, `legacy_quantity_changes` 31 563, `legacy_cancellations` 1119, `legacy_cash_withdrawals`
  269, `legacy_cash_shifts` 256, `legacy_discounts` 50, `legacy_import_batches` 1; catálogo y configuración que crea la
  importación (`catalog_products` 107, `restaurant_tables` 24, `users` 8, `roles` 7 y los demás de una instalación
  nueva); `ledger_checkpoint` 2 y `open_accounts` 1.
- **Cuarentena 0, columnas descartadas 0** (ninguna alerta salvo `link_created`), **2 cortes `match`** (el posterior a
  la carga con sus 11 tablas y **el corte del historial** con las 2 tablas por lote, todas `match`).
- **Cifras por año** (nube: lotes vigentes, en la zona del lote, redondeadas a centavos; AD-EL POS: «Datos: Solo
  sistema anterior»): **iguales en los 8 años**.

  | Año  | Renglones de venta | Venta neta    | IVA      | Pagos  | Importe pagado |
  | ---- | ------------------ | ------------- | -------- | ------ | -------------- |
  | 2019 | 11 223             | 843 332.00    | 13.79    | 2 412  | 845 157.00     |
  | 2020 | 43 753             | 3 852 167.00  | 1 192.09 | 12 186 | 3 860 066.00   |
  | 2021 | 113 824            | 10 850 250.68 | 4 791.90 | 35 847 | 10 861 796.68  |
  | 2022 | 113 873            | 11 166 597.93 | 4 131.68 | 35 230 | 11 176 782.93  |
  | 2023 | 118 969            | 11 603 695.53 | 2 827.55 | 38 575 | 11 616 875.53  |
  | 2024 | 115 937            | 11 670 078.02 | 0.00     | 36 966 | 11 683 268.02  |
  | 2025 | 109 819            | 11 587 899.67 | 11.20    | 34 591 | 11 605 829.67  |
  | 2026 | 94 776             | 10 449 847.50 | 46.80    | 30 003 | 10 462 322.50  |

- **Una primera corrida se abortó** a la mitad: el guion consultaba `GET cloud/status` cada segundo y eso gastaba el
  límite de desafíos de la nube (N1-F-D3); la carga avanzaba a 5–12 lotes por minuto. Se interrumpió (el guion borró su
  base), se borró lo que había recibido la nube (`reiniciar-base`) y se repitió con el sondeo por la base.
- **Volumen diario del restaurante** (para el atraso): de 2021 a 2026, 114 a 130 ventas por día en promedio; el día
  más alto, 271.

**Limpieza** (8/12/2026 00:28): el guion borró la base del Go de prueba; después se detuvo y se borró el clúster
55497 y **toda** la carpeta 0700 del paquete (paquete, frase, copia `git archive`, binarios, carpeta de trabajo con el
respaldo previo a la importación, registros) y lo que recibió la nube local, con `nube.sh destruir --si` (su clúster
con el WAL y sus registros), que después se volvió a crear vacía para las corridas sintéticas. Nada salió de esa
carpeta ni del clúster: ni al repositorio ni al clúster compartido 55499.

**Pruebas de Go de lo que cambió:** `go test ./cmd/ad-el-pos-server` ok (con `TestCloudTestInterval`: vacía, 1 s, 5 s,
5 min, y rechazo de 500 ms, 6 min, negativa y texto); `TestNoAutomatedTestCallsTheRealLicenseServer` ok con el guion en
la lista. `gofmt`, `go vet ./...`, `GOOS=windows GOARCH=amd64 go build ./...` y `go vet` (también `-tags=integration` y
para Windows) de `cmd/ad-el-pos-server` e `internal/licensing`: sin hallazgos. `./scripts/dev.sh format-check`: ok.

### Hallazgos para el coordinador y la N2 (sin defectos del envío)

No se encontró ningún defecto en el envío: no se cambió `internal/cloudsync` ni `administration/cloud.go`.

- **`GET cloud/status` gasta el límite de desafíos de la nube.** Cada llamada con vinculación consulta la nube (un
  desafío y un `GET /api/v1/status` firmados, con su plazo de 20 s) y el límite de la nube es por dirección y por
  instalación (contrato 16.2: 60 desafíos por minuto por dirección). Consultada cada segundo, la carga inicial bajó a
  5–12 lotes por minuto por las respuestas `429 rate_limited` (el envío esperó bien cada `Retry-After`). La pantalla
  «Reportes en línea» de la N2 no debe consultarla en un ciclo corto (por ejemplo, al abrir y cada 30–60 s, o con un
  botón), o la ruta podría guardar unos segundos la parte remota. Es una decisión de la Fase E y de la N2: aquí no se
  cambió.
- **El ritmo de la carga inicial lo marca la nube:** con el límite de desafíos, ~75 lotes por minuto (unos 5400
  registros por segundo con el historial real); la nube tarda ~0.26 s por lote.
- **«Turnos de caja» agrupa por la fecha comercial del turno** (la fecha de apertura sin la hora de inicio del día,
  diseño de la etapa 7); `cash_shifts.business_date` viaja, así que la nube puede hacer lo mismo en sus reportes. Las
  demás cifras (ventas, cobros, cortes y cancelaciones) son por instante y cuadran con el día comercial.
- **El IVA del historial anterior** llega con 4 decimales (la escala de su columna): un reporte de la nube debe sumar
  y redondear al final, como AD-EL POS, para dar los mismos centavos.
- La nube local de F0 sirve tal cual: el guion solo necesita su `nube.sh` y su registro `registros/api.log`.

### No comprobado

- Windows: solo se compiló y se revisó con `vet` (el guion es de macOS y Linux: usa `ps` y `nube.sh`).
- El corte de control **diario** y el **de arranque** (más de 24 h): las corridas duraron minutos; solo se vieron el
  posterior a la carga y el del historial.
- Contra la nube local, con el AD-EL POS de verdad: `sequence_conflict` (copia del equipo), la hora mal puesta, la
  transferencia, `epoch_superseded` y reinstalar PostgreSQL (otro `system_identifier`); los recorre la prueba de punta a
  punta de la nube con su simulador (F0) y las pruebas de las fases C y E con la nube simulada.
- El historial real **importado con la sucursal ya vinculada** (con datos reales se importó y después se vinculó; con
  la sucursal vinculada se probó el historial sintético) y la operación diaria sobre la base con el historial real.
- Un atraso de más de 21 000 registros (meses sin internet): la memoria se extrapoló, no se midió.
- La nube por HTTPS (la local es `http` de loopback) y el modo `pausar` (SIGSTOP) del proxy.
- La pausa de una hora de `cloud_inactive` más allá de la entrega inmediata de la licencia nueva.

---

## Fase H: documentación y versión (§10)

Rama `etapa-n1-hd` (sobre `6999f243`, con las fases 0, A a E, T, X y las correcciones de la revisión). Sin datos reales
y sin tocar código de Go: solo documentos y metadatos de la versión.

### Qué se hizo

| Commit                  | Archivos                                                                                                                                                         | Qué                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| ----------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `31032396`              | `config/product.json`, `metadata.json`, `desktop/src/generated/product.json`, `package.json`, `tauri.conf.json`, `Cargo.toml`, `package-lock.json`, `Cargo.lock` | Servidor **0.20.0** con `./scripts/dev.sh sync` y los dos lockfile a mano, los mismos 8 archivos que la L2 (`b9232bca`). Esquema 33 (ya estaba), `min_client_versions` sin cambio                                                                                                                                                                                                                                                                                                                            |
| `93fa8f3c`              | `docs/API_V1.md`                                                                                                                                                 | La etapa N1 en el encabezado y `cloud-link-v1` en la lista de capacidades (regla 3), que faltaban. Contra `administration/cloud.go` y `cloudsync/view.go`: 403 `PERMISSION_DENIED`, 404/405, 400 `VALIDATION_ERROR` sin `confirmed`; el estado no consulta la nube con `stopped` o `identity`; vincular otra vez y `relink_same_epoch`; los detalles de la auditoría; lo que borra y conserva desconectar; `CLOUD_UNAVAILABLE` también por un error local; el texto con `installation_not_linked`/`unlinked` |
| `397cfd1a`              | `docs/nube/ENVIO.md` (nuevo)                                                                                                                                     | Cómo está hecho el envío: las piezas y dónde se guarda, la tabla de salida, `live` por partes, la carga por llave, la época, la historia de las cancelaciones y los tres registros, los cortes, el trabajo (pool, 7820148312, ciclo, tabla de respuestas, firma, licencia), la dirección y `cloud-link.json`, las rutas, cómo se prueba, y C1 a C16 y las decisiones de la candidata 2 con dónde quedó cada una                                                                                              |
| `80874373` y `1078e86a` | `CLAUDE.md`                                                                                                                                                      | Encabezado N1 (0.20.0, esquema 33, meseros y cocina sin cambio, sin `.pkg` hasta la N2) con la L2 como etapa anterior (sale la M1, como hizo la L2 con la K1.1); §3 (el envío, la composición, la fila 7820148312 y el orden); §4 (`internal/cloudsync`, `contracts/nube`, `docs/nube`, la 0033, la copia de `record-types.json`); §6; §7; «Reglas permanentes desde la etapa N1»; §13–14 (filas N1 y N2); §15; §16 (ADEL POS Cloud); §18; §19; §20                                                          |

### Decisiones

- **N1-H-D1. El encabezado de `CLAUDE.md` sigue el patrón de las etapas anteriores:** la N1 arriba, la L2 como «la etapa
  anterior» con su texto sin cambios, y la M1 sale (la L2 hizo lo mismo con la K1.1).
- **N1-H-D2. La fila N1 de §13–14 no menciona la Fase F** (corría en paralelo en otra rama): el coordinador la agrega al
  fusionar, junto con `scripts/nube-local-e2e.py` y `ADEL_TEST_CLOUD_INTERVAL`, que ningún documento de esta fase cita.
- **N1-H-D3. `ENVIO.md` cita archivos y funciones, y renglones solo donde no cambian de sentido** (`live.go:435`,
  `legacyimport/write.go:276`); el detalle de cada decisión sigue en el avance.

### Pruebas (resultado real)

- `node scripts/sync-metadata.mjs --check`: «Metadatos coherentes.» (salida 0).
- `./scripts/dev.sh format` (sin cambios en el árbol) y `./scripts/dev.sh format-check`: salida 0.
- `go build ./...` y `GOOS=windows GOARCH=amd64 go build ./...`: sin errores.
- `go test -count=1 ./internal/apicontract/ ./internal/httpapi/` (la prueba de que `API_V1.md` explica cada operación y
  las capacidades): `ok`.
- md5 de `docs/etapas/*.md` (23 archivos) igual antes y después.

### No comprobado

- La regresión completa de la etapa no es de esta parte de la Fase H.
- Los enlaces de los documentos se revisaron a mano (rutas relativas), no con una herramienta.

---

## Ajuste Y: el estado reutiliza su consulta a la nube, y la documentación de la Fase F

Rama `etapa-n1-y` (con todo lo de la etapa fusionado, desde `15447474`). Un ajuste pequeño sobre la Fase E, pedido por
lo que encontró la Fase F: `GET cloud/status` consultaba la nube en cada llamada y gastaba el límite de desafíos que
necesitan los lotes. Además, la documentación de la Fase F que la H dejó pendiente (N1-H-D2). Sin datos reales: bases
desechables del clúster aislado 127.0.0.1:55499 (etiqueta `fy`) y la nube simulada.

### Qué se hizo (archivos)

| Commit     | Archivos                                                                        | Qué                                                                                                                                                                                                                                                                                                        |
| ---------- | ------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `39d567ac` | `backend/internal/cloudsync/remotestatus.go` (nuevo)                            | Lo guardado de `GET /status` para la pantalla: `RemoteStatusReuse` (30 s), `remoteErrorReuse` (10 s), `remoteRetryAfterMax` (1 min); la llave (dirección, `link_id`, época); la generación; una sola consulta a la vez (`remoteFlight`); `forgetRemoteStatus`                                              |
|            | `backend/internal/cloudsync/view.go`                                            | `Status` lee la generación antes de lo local y toma la parte remota de `remoteStatus`; campo nuevo `remote_checked_at`; `remote_error.at` con la hora de la consulta; `cloud` y `clock` de la respuesta más reciente                                                                                       |
|            | `backend/internal/cloudsync/service.go`, `operations.go`                        | El campo `remote` del servicio; `adoptLink` (vincular y la recuperación con `cloud-link.json`), `Unlink` y `NewEpoch` olvidan lo guardado                                                                                                                                                                  |
|            | `backend/internal/cloudsync/remotestatus_test.go` (nuevo), `operations_test.go` | `TestStatusReusesTheRemoteQuery`, `TestStatusShowsTheNewestCloudObject`, `TestStatusForgetsTheRemoteQuery`; `TestStatusView` adelanta el reloj antes de su caso de la nube caída                                                                                                                           |
| `d80ac28f` | `backend/internal/administration/cloud_acceptance_test.go`                      | En `cloudRoutesScenario` (motor simulado y real): cinco `GET cloud/status` seguidos, ninguna consulta nueva y la misma `remote_checked_at`, con `cloud.active` el más reciente (el de la licencia entregada); al vencer, una consulta                                                                      |
| `33d76fb0` | `docs/API_V1.md`                                                                | `GET cloud/status`: la consulta se reutiliza (30 s; un error, 10 s o su `Retry-After` hasta un minuto), qué la olvida, una sola a la vez, sin parámetro para forzar; `remote_checked_at`, `remote_error.at`; `cloud` y `clock` de la respuesta más reciente                                                |
|            | `docs/nube/ENVIO.md`                                                            | §10: el estado consulta con moderación; §11: `scripts/nube-local-e2e.py` (opcional, nunca en una suite; la nube local con su `nube.sh` en sus propios puertos) y `ADEL_TEST_CLOUD_INTERVAL` (solo `test_mode`), y la prueba nueva en la fila de `internal/cloudsync`; §14: la lista «Para la N2 y la nube» |
|            | `CLAUDE.md`                                                                     | §6: la nube local y `ADEL_TEST_CLOUD_INTERVAL`, y las pruebas nuevas en el renglón de Go; §13–14: la F y este ajuste en la fila N1; §19: «Para la N2 y la nube» (cuatro avisos de la Fase F)                                                                                                               |

### Decisiones

- **N1-Y-D1 · La parte remota de `GET cloud/status` se reutiliza 30 s**, en la memoria del proceso, por vinculación y
  época (la llave es la dirección, el `link_id` y la época del motor). Motivo: cada consulta gasta un desafío y la nube
  admite 60 por minuto por dirección (contrato 16.2), los mismos que necesitan los lotes; con 30 s la pantalla gasta a lo
  más 2 por minuto, por muchas veces que pida el estado, y lo que muestra tiene como mucho medio minuto. Lo local (el
  motor y el estado propio) se lee siempre en cada llamada. La respuesta lleva `remote_checked_at` (la hora de la
  consulta que se muestra, nueva o reutilizada; `null` si no se consultó) y `remote_error.at` (la misma hora). Al
  reiniciar el servidor se pierde (no hace falta guardarla).
- **N1-Y-D2 · Un error se reutiliza menos: 10 s**, o lo que pida su `Retry-After` (`rate_limited`, `unavailable`)
  hasta un minuto. Motivo: la pantalla ve pronto que la nube volvió, sin consultar en cada llamada a una nube que falla
  o que ya pidió esperar (contrato 7.2); el tope de un minuto evita que un error viejo se quede en la pantalla.
- **N1-Y-D3 · Una sola consulta a la vez.** Las llamadas que llegan mientras una consulta está en curso esperan esa
  misma respuesta (sin esto, una pantalla con varias peticiones a la vez al vencer haría varias consultas). La consulta
  tiene su propio plazo de 20 s y no depende de la petición que la empezó (`context.WithoutCancel`): si esa se cancela,
  la respuesta sirve a las demás y queda guardada. **Cambio pequeño**: si el contexto de la llamada termina mientras
  espera, `Status` devuelve ese error (la ruta responde `CLOUD_UNREACHABLE`, como cuando el contexto termina en la parte
  local); antes respondía lo local con un `remote_error`.
- **N1-Y-D4 · Qué olvida lo guardado.** Vincular (`adoptLink`: también la recuperación con `cloud-link.json`),
  desconectar y la época nueva por indicación de soporte llaman a `forgetRemoteStatus`, que sube una generación:
  aunque la llave no cambiara (desconectar solo aquí con `force` y vincular otra vez con la misma vinculación de la
  nube), la siguiente llamada consulta. Una consulta que estaba en curso cuando se olvidó responde a quien la pidió, pero
  no se guarda; y una llamada que leyó lo local antes de olvidar consulta solo para ella. Las demás épocas nuevas (la
  del ciclo, `sequence_gap`, la importación del historial) cambian la llave, así que tampoco se reutiliza.
- **N1-Y-D5 · `cloud` y `clock` son los de la respuesta más reciente.** Antes, la consulta de la pantalla siempre era
  la más reciente; ahora una guardada puede ser anterior a lo que el trabajo de envío recibió después (un lote, la
  licencia entregada: por ejemplo, `cloud.active` que cambió). Se usa la de la consulta si se hizo durante esta
  llamada o es posterior a `last_contact_at` del estado propio; si no, la del trabajo. `remote` sigue siendo la
  respuesta tal como llegó, con su hora.
- **N1-Y-D6 · Sin un parámetro para forzar la consulta.** Motivo: un parámetro así devolvería el problema a una pantalla
  que lo usara en un ciclo corto; 30 s es poco para el dueño; lo local siempre es el del momento, y vincular,
  desconectar y la época nueva ya olvidan lo guardado. Si la N2 necesita un botón «Comprobar ahora», le basta con pedir
  el estado: a lo más espera 30 s la respuesta nueva.
- **N1-Y-D7 · La consulta del ciclo** (`checkCloudStatus`, al arrancar y antes de la carga de cada época) no comparte lo
  guardado: es del trabajo, una vez por arranque o época, y necesita la lista de lotes completos de ese momento.

### Pruebas (resultados reales)

- `iso.sh … fy ./internal/cloudsync -count=1 -v`: ok (33 pruebas, 22.9 s), entre ellas:
  - `TestStatusReusesTheRemoteQuery` (motor simulado y nube simulada): 21 llamadas seguidas, una sola consulta a
    `GET /status`, con la misma `remote_checked_at`, mientras lo local cambia (un lote nuevo mueve `last_accepted_at`);
    a 1 s de vencer, la misma; al vencer, **16 llamadas a la vez** con la nube tardando 200 ms: una sola consulta para
    todas; un `500 internal_error` se reutiliza hasta los 10 s, con `remote_error.at` igual a `remote_checked_at`, y a
    los 10 s se consulta otra vez; `429 rate_limited` con `Retry-After: 45` se reutiliza 45 s y con `Retry-After: 300`,
    60 s; sin la parte remota, ninguna consulta.
  - `TestStatusShowsTheNewestCloudObject`: una consulta con `cloud.active: false`; la nube la activa y un lote recibe
    `200` después; el estado reutiliza la consulta (`remote.cloud.active` falso) pero `cloud` es el del lote (activo);
    al vencer, la consulta nueva.
  - `TestStatusForgetsTheRemoteQuery`: la época nueva de soporte, desconectar y vincular olvidan lo guardado (sube la
    generación) y la siguiente llamada consulta; una consulta en curso cuando se olvida no se guarda; una llamada
    cancelada mientras espera devuelve `context.Canceled` enseguida y su consulta sirve a la siguiente sin otra.
  - `TestStatusView` (ajustada: adelanta el reloj 30 s antes del caso de la nube caída) y las demás de la Fase E y X,
    con el motor real (`TestRealEngine*`): ok.
- `iso.sh … fy ./internal/administration -run Cloud -count=1 -v`: ok (7 pruebas, 25.8 s); `TestCloudRoutes` y
  `TestCloudRoutesWithTheRealEngine` con el caso nuevo por la ruta: cinco `GET cloud/status` seguidos sin ninguna
  consulta nueva y con `cloud.active` el más reciente; al adelantar el reloj 30 s, una consulta y otra
  `remote_checked_at`.
- `go test -race -count=10 -run 'TestStatus(Reuses|Shows|Forgets)' ./internal/cloudsync/`: ok.
- **Las pruebas detectan el defecto**: con cinco cambios a propósito, cada uno restaurado después (sin reutilizar; guardar
  la consulta en curso aunque se olvide; vincular sin olvidar; tomar siempre el `cloud` de la guardada; sin una sola
  consulta a la vez —16 llamadas, 16 consultas—), la prueba correspondiente falló.
- Unitarias con `-race`: `./internal/cloudsync/...`, `./internal/administration`, `./internal/apicontract` y
  `./internal/httpapi` (la prueba de que `API_V1.md` explica cada operación): ok.
- `gofmt` (sin hallazgos), `go vet ./...`, `go vet -tags=integration` de `./internal/cloudsync/...` y
  `./internal/administration`, `GOOS=windows GOARCH=amd64 go build ./...` y `go vet` para Windows de esos paquetes
  (también `-tags=integration`): ok. `./scripts/dev.sh format` y `format-check`: salida 0.
- `docs/etapas/`, `contracts/`, `docs/nube/INTEGRACION.md` y `docs/ETAPA_N1_AVANCE.md`: sin cambios
  (`git diff --quiet 15447474..HEAD`).

### No comprobado

- Contra la nube local de la Fase F (no se repitió la carga inicial con una pantalla que consulte cada segundo): que la
  carga ya no baje es lo que se espera de a lo más dos desafíos por minuto, no una medición.
- La pantalla de la N2 (no existe) y Windows (solo se compiló y se revisó con `vet`).
- Dos procesos del servidor: lo guardado es de cada proceso (solo el principal atiende las rutas).

---

## Fase H · Regresión completa (08/12/2026)

Árbol `$SP/wt-reg`, rama `etapa-n1-reg`, en la punta final de la etapa (`98e7c6bc`: todas las fases, la revisión, la
Fase F, la documentación, los ajustes X e Y y la versión 0.20.0; servidor **0.20.0**, esquema **33**). Etiqueta `reg`.
Registros en `$SP/reg-logs/`; scripts en `$SP/reg-scripts/` (`pw-iso.py`, el arnés aislado de Playwright;
`e2e.sh`, la prueba contra la nube local; `count-int.sh`, el conteo de las de integración) y en `$SP/reg-logs/`
(`go-unit.sh` y `go-int.sh`). Al final, el árbol avanzó con `merge --ff-only` a **`59ba215d`** (la corrección del
coordinador, abajo) y se repitieron solo Vitest y `cloudsync/engine`. Puertos: Go compartido de Playwright 8511, Go con base limpia 8512, Go sin activar 8513,
simulador de licencias 8514 y vista previa 8515; la prueba contra la nube local, 8730/8731 (Go) y 8720 (nube). Sin
commits propios: la regresión no cambió código.

**Condiciones.** Todo dentro de `caffeinate -di`. Corrió **con batería, sin conectar** (46 % a la 01:09, 29 % a la
01:45, 20 % a las 02:13). La Mac **no se durmió**: `pmset -g log` sin «Sleep», «Wake» ni «DarkWake» desde las 22:39
del 7/12 (el último despertar, antes de empezar). La pantalla estuvo desbloqueada durante WebKit (`ioreg -n Root -d1 -a` sin
`CGSSessionScreenIsLocked` al empezar y al terminar). Carga de la Mac de 9 a 18 (10 núcleos): integración, Playwright
Chromium y la prueba contra la nube local corrieron a la vez (01:15–01:43), además del Safari del propietario.
**Dentro de la franja de 00:00 a 05:00 de Monterrey** (la regresión empezó a la 01:09): por eso falló
`TestOperationalReports` (abajo).

**Ningún servidor real.** Los seis Go temporales de Playwright tenían `test_mode: true` y `license_server_url` =
`https://127.0.0.1:8514` (el simulador `license-test`), bases `adel_pos_test_reg_*` en el clúster aislado 55499; el de
la nube local, un puerto de loopback sin nadie (8739). `grep -r sicrat` en `$SP/reg-logs/` (registros de todas las
suites, de los Go temporales, del simulador y de la API de la nube local) y en la carpeta de trabajo de la prueba
contra la nube local: **ninguna coincidencia**. No se tocó 55432, 8181, 8443 ni 55710.

### Resultados

| Suite                                                                                                                                                                                                                     | Motor     | Pruebas                                                                                                                                                                                                                           | Resultado                                                                                                                                                                        | Tiempo                    |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------- |
| `contracts/nube/ORIGEN.md` y `contracts/licencias/ORIGEN.md` (`shasum -a 256 -c`)                                                                                                                                         | —         | 93 + 57 archivos                                                                                                                                                                                                                  | **93 OK y 57 OK**                                                                                                                                                                | < 1 s                     |
| Referencia de la nube (`go test -C contracts/nube/v1/reference -count=1 ./...`, `GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off`)                                                                                              | Go        | 1 paquete, 30 de primer nivel                                                                                                                                                                                                     | **ok**                                                                                                                                                                           | 0,4 s                     |
| Verificador de licencias (`go run -C contracts/licencias/v1/verify . ../fixtures/vectors.json`)                                                                                                                           | Go        | 20 licencias, 17 negativos, 10 de revisión, 13 estados, 4 posesión, 3 `.licreq`; V1.1: 8 + 10 licencias, 6 negativos de funciones, 39 evaluaciones, 21 casos v1.0.0, 1 desbloqueo válido, 23 casos de desbloqueo y 1 de reintento | **OK**                                                                                                                                                                           | 5 s                       |
| `format` (no cambió nada), `format-check` (con `check-legacy-data`, Prettier, `gofmt`, `cargo fmt`) y `sync-metadata.mjs --check`                                                                                         | —         | —                                                                                                                                                                                                                                 | **Aprobados**; árbol sin cambios; md5 de los 23 `docs/etapas/*.md` igual antes y después (y contra `main` solo se agrega `ETAPA_N1_NUBE_ENVIO.md`, sin cambios desde `5b70b383`) | 27 s, 26 s y 0 s          |
| Go: `go vet ./...` y `-tags=integration`; `go test -race -count=1 ./...`; `GOOS=windows GOARCH=amd64` build, vet y vet `integration`                                                                                      | Go        | 45 paquetes con pruebas, **707** de primer nivel                                                                                                                                                                                  | **Aprobados**, 0 hallazgos y 0 fallas                                                                                                                                            | 61 s                      |
| Integración `database`, `administration`, `catalog`, `operations`                                                                                                                                                         | Go + PG   | 31, 49, 38 y 45 (2 omitidas: mediciones)                                                                                                                                                                                          | aprobados                                                                                                                                                                        | 35, 341, 32 y 966 s       |
| Integración `payments`, `reports` (2 omitidas), `designer`, `identity`, `apicontract`, `backupschedule`                                                                                                                   | Go + PG   | 39, 37, 6, 9, 6 y 24                                                                                                                                                                                                              | aprobados                                                                                                                                                                        | 4, 156, 27, 24, 58 y 10 s |
| Integración `cmd/ad-el-pos-server` (con `TestServiceHostOnMacOS`), `discovery` (1 omitida: mDNS), `legacyimport` (1 omitida: medición), `licensing`, `licenseseats`                                                       | Go + PG   | 9, 8, 30, 104 y 10                                                                                                                                                                                                                | aprobados                                                                                                                                                                        | 70, 6, 18, 28 y 8 s       |
| Integración `cloudsync/contract`, `cloudsync/records`, `cloudsync`                                                                                                                                                        | Go + PG   | 27, 5 y 33                                                                                                                                                                                                                        | aprobados                                                                                                                                                                        | 8, 18 y 26 s              |
| Integración `reports/operational`                                                                                                                                                                                         | Go + PG   | 2 (1 omitida: medición)                                                                                                                                                                                                           | **falla** `TestOperationalReports` (4 subpruebas, franja de 00:00–05:00; **igual en `main`**, abajo)                                                                             | 44 s                      |
| Integración `cloudsync/engine`                                                                                                                                                                                            | Go + PG   | 20 (1 omitida: medición)                                                                                                                                                                                                          | **falla** `TestOutboxExactWithConcurrentWriters` por carga (abajo); sola **3/3** y el paquete completo otra vez **ok**                                                           | 55 s; 48 s                |
| **Integración: 20 paquetes de la tupla** de `scripts/database.py`, uno por invocación de `$SP/iso.sh`                                                                                                                     | Go + PG   | **532** de primer nivel                                                                                                                                                                                                           | **18/20 a la primera; 19/20 con la repetición de `engine`** (y con 59ba215d); `reports/operational`: No comprobado fuera de la franja (igual en `main`)                          | ≈ 32 min (01:11–01:43)    |
| `scripts/macos-pkg/test-scripts.sh` (destino falso, sin root)                                                                                                                                                             | —         | 31 comprobaciones                                                                                                                                                                                                                 | **31 ok**, 0 fallas                                                                                                                                                              | 4 s                       |
| `tsc --noEmit` y `npm run build`                                                                                                                                                                                          | Node      | —                                                                                                                                                                                                                                 | aprobados                                                                                                                                                                        | 12 s y 12 s               |
| **Vitest**                                                                                                                                                                                                                | Node      | 116 archivos, **1110** pruebas                                                                                                                                                                                                    | **1 falla, de la N1** (`auditActions.test.ts`, abajo); repetida sola, igual                                                                                                      | 19 s                      |
| `cargo test --locked --offline`                                                                                                                                                                                           | Rust      | 124 aprobadas, 4 ignoradas                                                                                                                                                                                                        | **0 fallas**                                                                                                                                                                     | 24 s                      |
| **Playwright, suite completa** (arnés aislado `pw-iso.py`: Go compartido, limpio y sin activar más el simulador), sin filtros                                                                                             | Chromium  | 62 (50 especificaciones)                                                                                                                                                                                                          | **62/62** a la primera                                                                                                                                                           | 27,9 min (01:15–01:43)    |
| **Playwright, suite completa**, lo mismo                                                                                                                                                                                  | WebKit    | 62 (50 especificaciones)                                                                                                                                                                                                          | **62/62** a la primera                                                                                                                                                           | 27,8 min (01:45–02:13)    |
| **Vitest, después de la corrección 59ba215d**                                                                                                                                                                             | Node      | 116 archivos, **1110** pruebas                                                                                                                                                                                                    | **0 fallas**                                                                                                                                                                     | 16 s (02:13)              |
| **Integración `cloudsync/engine` completo, después de la corrección 59ba215d**                                                                                                                                            | Go + PG   | 20 (1 omitida: medición)                                                                                                                                                                                                          | **ok** (`TestOutboxExactWithConcurrentWriters`: 1481 confirmadas, 184 deshechas)                                                                                                 | 55 s (02:14)              |
| **Prueba contra la nube local** (`scripts/nube-local-e2e.py`, escenarios `vincular,dia,respaldo,historial,latencia,atraso,desvincular`, `--atraso-cuentas 1500`, binarios de `98e7c6bc`, nube local de `$SP/nube-local/`) | Go + nube | 7 escenarios                                                                                                                                                                                                                      | **«PRUEBA CONTRA LA NUBE LOCAL: TODO BIEN»**                                                                                                                                     | 9,4 min (01:16–01:25)     |

Los números de pruebas de Go son las de primer nivel que lista `go test -list` con las mismas banderas (`-race`, y
`-tags=integration` en la integración); las subpruebas no se cuentan. Las omitidas son solo las opcionales de siempre:
las mediciones (`TestOperationalVolume`, `TestReportsVolumeMeasurement`, `TestStage9HLegacyReportsVolume`,
`TestLegacyImportVolume` y las dos de la N1, `TestStageN1TriggerCost` y `TestLongPauseBoundedMemory`), la impresora
física (`TestControlledCUPSPrinter`) y la búsqueda mDNS en vivo (`TestHoldAnnouncementForLiveSearch`).

**La prueba contra la nube local pasó igual que en la Fase F** (sobre el código final, solo datos sintéticos): los
mismos conteos —1152 registros vigentes después del día, 1153 después de restaurar el respaldo (11 marcados), 2022 con
el historial sintético (8 años que cuadran) y 10 712 después del atraso de 1500 cuentas—, cortes `match` (1, 2, 3 y
2), cuarentena 0 y columnas descartadas 0 en cada escenario; vincular rechazó el otro entorno sin gastar la clave; nube
caída, al día en 31,1 s; lote repetido `duplicate`; desvincular detuvo el envío. Venta medida (mediana / p95 / máximo,
ms; con la integración y Playwright corriendo a la vez): normal 36,4 / 58,1 / 89,7 (150), colgada 36,9 / 47,4 / 48,7,
caída 35,6 / 56,8 / 77,8, lenta 34,9 / 52,9 / 61,3 y cortada 42,5 / 76,9 / 115,3 (30 cada una): ninguna venta falló.
Atraso: 1500 cuentas en 59,6 s con la nube caída, al día 35,7 s después de volver (7879 registros en 3 lotes `live`).
Al terminar, `nube.sh reiniciar-base --si` («Base adelcloud_local vacía y migrada») y `nube.sh detener`: clúster 55720
y API 8720 detenidos; ninguna base `adel_pos_test_ff_*` quedó en 55499.

### Fallas y cómo se resolvieron

- **Vitest, `src/services/auditActions.test.ts` › «toda acción que escribe Go tiene un nombre en palabras del
  restaurante»: defecto de la N1.** La prueba recorre el Go y exige que cada acción de auditoría tenga su nombre en
  `desktop/src/services/auditActions.ts` (el Registro de movimientos). Faltan las **6 acciones nuevas de la N1**:
  `cloud.linked` y `cloud.link_failed` (`administration/cloud.go:161`), `cloud.unlinked` y `cloud.unlink_failed`
  (`:182`), de la Fase E (`91e0fdfb`), y `cloud.new_epoch` y `cloud.new_epoch_failed` (`:214`), de la Fase X
  (`f316e957`). `cloud.go` no existe en `main` y ninguna fase de la N1 corrió Vitest. Determinista (repetida sola:
  igual). La regresión no cambió código: lo informó al coordinador, que agregó los seis nombres en `auditActions.ts`
  (**`59ba215d`**). **Después de la corrección**, en este árbol: Vitest 116 archivos y **1110/1110**.
- **`TestOperationalReports`** (`reports/operational`): las 4 subpruebas de siempre (`turno_en_arqueo…`,
  `cierre_definitivo…`, `esperado_y_diferencias…` y `compras_por_periodo…`) fallaron a la 01:37 por la dependencia de
  la hora conocida desde la 9H (falla entre las 00:00 y las 05:00 de Monterrey: el turno abierto queda fuera de los
  días comerciales consultados). **No es de la N1**: el `backend` de `main` (`0b96cb53`, `git archive` en
  `$SP/tmp-reg-main`, borrado al terminar) corrido en el mismo momento con el mismo arnés falla **igual, las mismas 4**
  (`int_operational_main.log`), y la N1 repetida sola, también. Las otras 12 subpruebas aprobaron.
- **`TestOutboxExactWithConcurrentWriters`** (`cloudsync/engine`, prueba de la N1, Fase C): «muy poca carga: 151
  confirmadas, 20 deshechas». La prueba exige al menos 200 transacciones confirmadas en 5 s de 10 escritores para que
  la comprobación de exactitud valga; corrió a las 01:42, con batería y con Playwright Chromium a la vez (en la Fase C
  dio 1309 y en la GF1 1152). El vigilante no vio ninguna escritura esperar al envío. Sola, tres veces seguidas:
  **3/3** (1137, 631 y 1845 confirmadas; cada renglón en exactamente un lote); el paquete `engine` completo otra vez:
  **ok** (1533 confirmadas). No es un defecto del producto: es un mínimo de carga que depende de la máquina; frágil
  con carga. El coordinador lo ajustó en **`59ba215d`** (escribe 8 s y exige al menos 100 confirmadas y 5 deshechas, antes
  5 s y 200/10); **después de la corrección**, el paquete `engine` completo: **ok** (1481 confirmadas).
- Nada más falló.

### No comprobado

- **`TestOperationalReports` fuera de la franja: No comprobado (franja 00:00–05:00, igual en `main`).** Toda la
  regresión corrió de madrugada (la última repetición, a las 02:14 de Monterrey); se comprobó que `main` falla igual a
  la misma hora, no que la N1 apruebe después de las 05:00.
- **El lector del sistema anterior con Docker real** (`ADEL_TEST_DOCKER=1`): no se corrió (la N1 no toca el lector).
- **Android**: no es de esta regresión (la N1 no cambia `android/`, `android-core/` ni `cocina/`).
- **El `.pkg` 0.20.0** no se compiló aquí: solo sus scripts con destino falso.
- Las mediciones opcionales (arriba) y la impresora física.
- **Después de `59ba215d`** solo se repitieron Vitest y `cloudsync/engine` (lo que cambia el commit); las demás
  suites corrieron sobre `98e7c6bc`. El commit solo toca `auditActions.ts` y una prueba de integración.

### Para el coordinador

1. Las dos fallas atribuibles a la N1 quedaron resueltas con `59ba215d` y comprobadas aquí.
2. Repetir `reports/operational` una vez después de las 05:00 de Monterrey (falla igual en `main` dentro de la
   franja; no es de la N1).

### Correcciones de la regresión (coordinador)

- `59ba215d`: los nombres de las seis acciones de auditoría `cloud.*` en `desktop/src/services/auditActions.ts` (el único defecto de la N1 que encontró la regresión: ninguna fase había corrido Vitest) y `TestOutboxExactWithConcurrentWriters` con 8 s de escritura y un mínimo de 100 confirmadas y 5 deshechas (con la Mac cargada y con batería, 5 s dieron 151 contra un mínimo de 200; sola, de 631 a 1845). Después de la corrección: Vitest 1 110 de 1 110 y `cloudsync/engine` completo, ok.

## Cierre de la etapa

- `etapa-n1` se fusiona en `main` con `--no-ff` y se hace push (8/12/2026). Servidor 0.20.0, esquema 33; meseros 0.5.0 y cocina 0.1.0 sin cambio; sin `.pkg` (sale en la N2), así que la 0033 todavía no se aplica a la instalación real.
- **Para la N2:** la pantalla «Reportes en línea» (la ruta de estado ya reutiliza 30 s su consulta a la nube), la prueba contra `cloud.sicrat.com`, la documentación para el dueño, el `.pkg`, y los avisos de la Fase F para la nube (el ritmo de la carga inicial, «Turnos de caja» por fecha de apertura y el IVA del historial con 4 decimales). Repetir una vez `reports/operational` fuera de la franja de 00:00–05:00.
