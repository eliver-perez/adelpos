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
