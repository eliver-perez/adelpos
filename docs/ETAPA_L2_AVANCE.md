# Avance · Etapa L2: contrato de licencias v1.1.1

Especificación del propietario: [docs/etapas/ETAPA_L2_LICENCIAS_V1_1.md](etapas/ETAPA_L2_LICENCIAS_V1_1.md) (solo
lectura). Rama `etapa-l2`, creada el 02/12/2026 desde `main` (`d4a6310`: servidor 0.18.0, esquema 31, meseros 0.5.0 y
cocina 0.1.0, con la M1 fusionada). La 0.18.0 ya está instalada en la Mac del propietario (la aplicación de
`/Applications` dice 0.18.0), así que la `0031` es inmutable y, si la etapa necesita migración, es una `0032` nueva.

El contrato que se adopta es el **v1.1.1** del repositorio de licencias
(`https://github.com/eliver-perez/adelpos-license-server`, etiqueta `v1.1.1`, commit
`52537a23a533b8ea4f7f87ae0d203f39a9e5eb41`), clonado fuera del repositorio de AD-EL POS. SHA-256 del contrato:
`4c9ca4f6fea4e35c2c09549d6772a9c3e807aa8a778e47a921faeedad4459ef0` (coincide con la especificación).

Forma de trabajo: la de `CLAUDE.md` §0 y la §0 de la especificación:

- un solo agente en la Fase 0 y, como mucho, dos a la vez;
- pruebas aisladas en el clúster temporal 55499 y Go temporales; ninguna prueba automática llama a
  `licensing.sicrat.com`;
- los códigos de prueba nunca se escriben aquí: se nombran «la Perpetua», «la Mensual» y «la Prueba»;
- `$SP` es la carpeta temporal de la sesión del coordinador
  (`/private/tmp/claude-501/-Users-eliver-Documents-ADEL-POS/a756c685-a456-4137-aec9-414aff7097a2/scratchpad`).

## Decisiones

Numeradas `L2-Dn`. Mandan sobre las propuestas de los agentes. Las de la Fase 0 resuelven sus contradicciones y
preguntas (§8 de la Fase 0) con la regla de la especificación: **«El contrato manda. Si algo de aquí contradice el
contrato v1.1.1, manda el contrato: anótalo en el avance y sigue con el contrato.»**

- **L2-D1 · El `server_time` de las respuestas sigue alimentando la última hora confiable; el del desafío nunca (C-1,
  P-1).** La especificación §3 pide quitar `server_time` como fuente porque lee la §8.1 como si hablara de todos. Pero
  la §8.1 solo trata el `server_time` **del desafío** (nuevo en 1.1, «solo orientativo»), mientras que la §5.6 define
  la última hora confiable como el valor más reciente entre «el `server_time` de las respuestas», el `issued_at` de las
  licencias aceptadas y la hora local, y la guía (§6, paso 4) dice expresamente que se actualiza con el `issued_at` y
  «el `server_time` de esa respuesta», y que el del desafío no cuenta. Es una contradicción con el contrato, así que
  manda el contrato:
  - el `server_time` de una respuesta correcta de activar, transferir, consultar o liberar, **con su licencia firmada
    verificada y aceptada**, sigue subiendo la hora confiable (como en la L1, `client.go:489`);
  - el `server_time` del desafío **nunca** la toca: ni la sube, ni la baja, ni saca del estado «hora no confiable»;
  - «Comprobar la hora con internet» ya no la baja (también lo prohíbe la §5.6: la única excepción a «el más
    reciente» es el `.unlock`, C-3);
  - la prueba de la especificación §7 «un `server_time` en el futuro ya no la sube» se hace con el del desafío y con
    «Comprobar la hora»; otra prueba deja claro que el de una respuesta con licencia aceptada sí la sube.
    Se avisa al propietario en la entrega. Si prefiere que ninguna hora sin firma entre (la opción de su especificación),
    es una propuesta para la V1.2 del contrato.
- **L2-D2 · Una terminal que cobra sobre un turno compartido ocupa su propio cupo de caja (C-5, P-3).** La §7 de la
  v1.1 (B6, «Integración L1 y propietario») y la prueba n.º 23 de la guía lo dicen expresamente; la L1 (L1-D3) no se lo
  pedía. Manda el contrato. Alcance: solo las operaciones con las que una terminal **opera como caja** (registrar un
  cobro y las operaciones de efectivo del turno desde esa terminal); entregar, imprimir la precuenta o un documento,
  cancelar y descontar no piden cupo de caja. Sin cupo: `409 LICENSE_SEAT_UNAVAILABLE` con `cash_registers`, como hoy.
  Quien ya tiene su cupo lo conserva; una licencia con menos cupos no interrumpe nada. La Fase D lo implementa con la
  liberación de la propuesta D-8 (al revocar la terminal o al dejar de estar en la caja de ese turno).
- **L2-D3 · Textos de «Reportes en línea» (P-2).** Los tres de la especificación y, para los casos que no lista:
  - el agregado en su tolerancia (pasó su `until` y la función sigue activa): «Agregado activo hasta el <fin de la
    tolerancia>»;
  - un agregado activo sin fecha de fin: «Agregado activo»;
  - un `source` desconocido con la función activa: se trata como agregado (C1 del Anexo C: la función se evalúa igual);
  - la función inactiva por cualquier motivo (licencia vencida, revocada o cerrada, función vencida, condición mal
    formada): «No incluido».
- **L2-D4 · El motivo del desbloqueo no viene en el `.unlock` (C-2).** El archivo tiene exactamente los 10 campos de
  la §9.3 (`additionalProperties: false`). La auditoría registra lo que trae el archivo (`unlock_id`, licencia,
  activación, `issued_at`, `expires_at`) y la hora confiable anterior y la nueva; el motivo se consulta en el panel por
  el `unlock_id`.
- **L2-D5 · La línea se llama «Reportes en línea» (C-4)**, como pide la especificación; el contrato no fija los textos
  de AD-EL POS y el proyecto no muestra textos en inglés.
- **L2-D6 · Se aceptan las decisiones técnicas propuestas D-1 a D-14 de la Fase 0** (orden y paralelismo; todas las
  herramientas de prueba en la Fase A; `support_unlock` como fuente; los `unlock_id` en dos copias; «hora no confiable»
  sigue siendo `clock.blocked`, sin un `state` nuevo; el `.unlock` solo como archivo; `LICENSE_UNLOCK_INVALID` 400;
  liberar el cupo de caja; «Comprobar la hora» solo con un desafío; `features` tal como se firmó; las capacidades
  `license-unlock-v1` y `license-cloud-v1`; sin consulta extra antes del `until`; el código comercial con el `pattern`
  de `openapi.yaml`; el `.unlock` se rechaza en una instalación copiada o sin huella).

- **L2-D7 · Se aceptan las decisiones propuestas de la Fase A**: una condición mal formada queda en cero (no cambia
  ninguna evaluación y la Fase E no muestra datos de una condición que no vale); `Unlock` lleva `Kid` y `SHA256` y
  `openJWS` devuelve el `kid`, para la auditoría; `licensingtest` firma 1.1 por omisión (la 1.0 sigue cubierta por los
  vectores y por `SchemaVersion: "1.0"`); la prueba R1 «schema 1.7» de la L1 lleva ahora `feature_terms`, que el
  contrato exige desde la 1.1.
- **L2-D8 · Cómo se agrupan los rechazos del `.unlock` en los mensajes** (D-7 de la Fase 0, sugerencia de la Fase A):
  un archivo editado a mano casi siempre falla la firma, así que «el archivo fue alterado» cubre `invalid_signature` y
  los rechazos de contenido o formato; «firmado con una llave no confiable» cubre `unknown_kid` y
  `environment_mismatch`; «de otra computadora», «vencido» (y «antes de corregir el reloj»), «ya usado» y los de D-14
  tienen su propio mensaje.

## Fase 0 · Verificación y diferencias con la L1

Árbol `$SP/wt/l2-0` (rama `etapa-l2-0`, desde `d4a6310`), `ISO_TAG=Z`. Fase de solo lectura: **sin cambios de código ni
commits**. Las rutas de archivo son relativas a la raíz del repositorio; `archivo:línea` se refiere a `d4a6310`.

### 0. Qué se hizo

- Comprobé la etiqueta, el commit y el SHA-256 del contrato del repositorio de licencias clonado en `$SP/l2/licencias`.
- Leí completos la especificación de la etapa, el contrato v1.1.1 (936 líneas), `docs/INTEGRACION_ADEL_POS.md` y
  `contracts/v1/README.md`, y los diffs `v1.0.0..v1.1.1` del contrato, la guía, `openapi.yaml` y el verificador.
- Comparé `contracts/v1/` de la `v1.1.1` con `contracts/licencias/v1/` de AD-EL POS, sección por sección de
  `vectors.json`, con las llaves de prueba.
- Corrí las pruebas del verificador de AD-EL POS con los `fixtures` de la `v1.1.1` en una copia temporal fuera del
  repositorio (`$SP/l2/fase0-prueba`, ya borrada) y pasé los casos nuevos por el verificador de la L1.
- Revisé el código de la L1 (hora confiable, «Comprobar la hora con internet», desbloqueo de soporte, reintentos, la
  puerta, cupos, `features`, Android) y armé la tabla de diferencias, el plan por fase, la lista de la Fase F y las
  preguntas.

### 1. Verificación del contrato

| Dato                                             | Valor                                                                                                                                                                                              |
| ------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Repositorio                                      | `https://github.com/eliver-perez/adelpos-license-server` (clon en `$SP/l2/licencias`)                                                                                                              |
| Etiqueta                                         | `v1.1.1` (objeto de la etiqueta `414d1eedaaebee60abdfce8f2ee3c6a8c3a21dbf` → commit `52537a23a533b8ea4f7f87ae0d203f39a9e5eb41`, 02/12/2026, «Etapa 7, Fase 3: cierre de la etapa y versión 1.1.1») |
| SHA-256 de `docs/CONTRATO_LICENCIAS_ADEL_POS.md` | `4c9ca4f6fea4e35c2c09549d6772a9c3e807aa8a778e47a921faeedad4459ef0` (**coincide**; empieza con `4c9ca4f6` y termina con `ef0`)                                                                      |
| SHA-256 de `docs/INTEGRACION_ADEL_POS.md`        | `137b89e62eb2ac479f6330739c76e04b1e81382cba0f5372f9d09236d3b98dfc`                                                                                                                                 |
| Contrato                                         | 936 líneas, «V1.1» con la revisión editorial del 1 y 2/12 (Anexo C)                                                                                                                                |

La copia actual de AD-EL POS es **exactamente** la `v1.0.0`: `contracts/licencias/v1/` (`diff -r` contra
`git archive v1.0.0`), `docs/licencias/CONTRATO_LICENCIAS_ADEL_POS.md` y `docs/licencias/INTEGRACION_ADEL_POS.md`
(`cmp`). `md5` de la especificación: `0ab8633ab14a76c149337b83c97fe880` (sin cambios).

### 2. `contracts/v1/`: v1.0.0 (AD-EL POS hoy) contra v1.1.1

#### Archivos

| Cambio      | Archivos                                                                                                                                                                                                                                                                                          |
| ----------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Nuevos**  | `unlock.schema.json`; `verify/features.go` (`EvaluateFeature`, `featureTerms`); `verify/unlock.go` (`VerifyUnlock`, `TrustedTimeAfterUnlock`); `fixtures/unlocks/valid.unlock`; 18 `.lic` en `fixtures/licenses/` (`cloud-*`, `malformed-terms`, `unknown-feature`, `v1-0-*`, `without-features`) |
| Cambiados   | `README.md`, `fixtures/vectors.json` (175 749 → 368 065 bytes), `generate-fixtures.php`, `license.schema.json` (1.0 y 1.1), `openapi.yaml` (1.1), `verify/license.go` (`openJWS` con el `typ`; `feature_terms`), `verify/main.go`, `verify/state.go` (solo un comentario)                         |
| Sin cambios | `verify/go.mod`, `verify/protocol.go`, los 20 `.lic` de la 1.0 y los 3 `.licreq`                                                                                                                                                                                                                  |
| Quitados    | Ninguno                                                                                                                                                                                                                                                                                           |

Total en la `v1.1.1`: 55 archivos bajo `contracts/v1/` (hoy, 34). `docs/licencias/` recibe además el contrato y la guía
nuevos (los de hoy son los de la `v1.0.0`, SHA `e3435f16…` y `15a19069…`).

#### `fixtures/vectors.json`

- `fixture_version` pasa de `"1.0"` a `"1.1"`; `contract`, a «…V1.1».
- **Las 9 secciones de la 1.0 son idénticas** (`signing_keys`, `installations`, `licenses` 20, `negative_licenses` 17,
  `revision_cases` 10, `dates`, `credits`, `temporal_states` 13, `proofs` 4, `offline_requests` 3).
- **Secciones nuevas** (9):

| Sección                     | Casos       | Para AD-EL POS                                                                                                                                                                                                                                                                                                                                               |
| --------------------------- | ----------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `feature_licenses`          | 8           | Licencias 1.1 que firma el servidor (cloud por plan, por agregado en suscripción y en perpetua, sin funciones, en tolerancia, vencida, función desconocida, cierre). Se aceptan                                                                                                                                                                              |
| `feature_edge_licenses`     | 10          | Lo que el servidor nunca firma pero el cliente acepta: 1.0 con `cloud` sin `feature_terms`, 1.0 con `feature_terms` (se ignora), claves sin pareja, condiciones mal formadas, `source` desconocida o vacía, campo de más, `grace_days` fuera de rango. Se aceptan                                                                                            |
| `feature_negative_licenses` | 6           | Se rechazan con `invalid_content`: `features.cloud` `false` o `"true"`; 1.1 y 1.2 sin `feature_terms`; `feature_terms` lista o `null`                                                                                                                                                                                                                        |
| `feature_cases`             | 39          | `EvaluateFeature` en instantes exactos, con `expected_active` y `expected_reason` (`active`, `grace`, `license_revoked`, `license_expired`, `not_in_features`, `without_terms`, `malformed_terms`, `expired`)                                                                                                                                                |
| `legacy_compatibility`      | 18+3        | Las 18 licencias 1.1 que acepta el verificador `v1.0.0`, y 3 que rechaza (incluido un `.unlock` presentado como licencia: `invalid_header`)                                                                                                                                                                                                                  |
| `unlocks`                   | 1           | El `.unlock` válido, con la licencia para la que es (`cloud-by-plan`)                                                                                                                                                                                                                                                                                        |
| `unlock_cases`              | 23          | Bordes de la hora local (`issued_at − 10 min` incluido, `expires_at` excluido), firma alterada, otra instalación, otra activación, otra licencia, sin licencia aceptada, `unlock_id` repetido, llave de prueba en producción, entorno, producto, campo de más o de menos, hora con desfase, `schema_version` 1.0 y 2, y el `typ` cruzado en los dos sentidos |
| `request_conflicts`         | 1 (4 pasos) | El reintento de la §8.7 paso por paso, con el `server_time` del desafío                                                                                                                                                                                                                                                                                      |
| `cloud_charges`             | 25          | Cobros del agregado: solo el servidor (AD-EL POS no los ejecuta)                                                                                                                                                                                                                                                                                             |

#### Llaves de prueba: **las mismas**

`signing_keys` (`adelpos-test-fixture-a`, `adelpos-test-fixture-b` y `adelpos-prod-fixture-a`, con sus semillas y
públicas) e `installations` (`installation-fixture-a` `22222222-…` e `installation-fixture-b` `66666666-…`) son
idénticas. Consecuencias:

- `config/licencias/llaves-test.json` **no cambia**: no es una llave de los `fixtures`, es la del entorno `test` de
  `licensing.sicrat.com` (`adelpos-test-202611-1`), y la guía §5 dice que la actualización a 1.1.1 no cambia las llaves.
  Las mismas llaves firman los `.unlock`: no hay otra exportación.
- `ADEL_TEST_LICENSE_TRUST` / `ISO_LICENSE_TRUST` siguen funcionando: `TrustSet.WithTestKeys`
  (`backend/internal/licensing/trust.go:108-141`) solo lee `signing_keys`, no mira `fixture_version` y lee hasta 4 MiB
  (el archivo nuevo pesa 368 KB).
- **Lo que sí se rompe** con el `vectors.json` nuevo es la comprobación `fixture_version == "1.0"` en dos lugares:
  `backend/internal/licensing/vectors_test.go:124` y `backend/internal/licensetest/fixtures.go:62`. La segunda la usan el
  simulador y `license-test issue` (`backend/cmd/license-test`), y por ellos Playwright (`installDriver`,
  `scripts/browser-tests.py`, `ISO_LICENSE_SIM=1`), las pruebas de integración de Go y Android (`LicenseOnGoTest.kt`).
  **Es lo primero que corrige la Fase A**, en el mismo commit que copia los archivos.

#### Lo que cambia en `openapi.yaml` (1.0 → 1.1)

- `ChallengeResponse` exige `server_time` (nuevo; «solo orientativo»).
- `license_key` con `pattern` (15 símbolos, grupos 3-4-4-4 o seguidos, solo espacios ASCII en los extremos) y sin
  `minLength`; mal formado → `404 LICENSE_NOT_FOUND`; más de 256 → `400` (C8).
- `REQUEST_CONFLICT` se responde antes de verificar la prueba y sin consumir el desafío (B9).
- `UnlockContent` (`unlock.schema.json`) documentado: no viaja por la API.
- **Ningún código de error nuevo**: la lista de `knownServerCode` (`client.go:663-671`) sigue completa.

### 3. Los vectores nuevos contra el verificador de hoy

Copia temporal (`git archive` del árbol, con `contracts/licencias/v1` reemplazado por el de la `v1.1.1`), entorno del
arnés (`GOTOOLCHAIN=local GOPROXY=off GOFLAGS=-mod=readonly`, Go 1.27.3).

| Prueba                                                                        | Resultado                                                                                                                        |
| ----------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------- |
| `go test ./internal/licensing/...` tal cual                                   | **47 de 67** pruebas de primer nivel fallan, **todas** por «vectors.json no es la versión 1.0» (`vectors_test.go:124`)           |
| `go test ./internal/licensetest/... ./cmd/license-test/...` tal cual          | Fallan `TestSimulatedServerFollowsTheContract`, `TestLicenseTestIssue` y `TestLicenseTestServer` por lo mismo (`fixtures.go:62`) |
| Las mismas, aceptando `"1.0"` o `"1.1"` solo en esas dos líneas               | **Todo pasa** (`licensing`, `licensetest`, `cmd/license-test`): los casos de la 1.0 son idénticos                                |
| Prueba temporal propia: casos nuevos por el `Verifier` de la L1 (`verify.go`) | 28 coinciden, 4 no, 62 no se pueden evaluar (detalle abajo)                                                                      |

Detalle de la prueba temporal (el resultado completo quedó en `$SP/l2/fase0-resultado.txt`):

- **Coinciden (28)**: las 8 `feature_licenses` y las 10 `feature_edge_licenses` se aceptan (la L1 ignora
  `feature_terms` por ser un campo desconocido y conserva `features.cloud`); los 2 negativos de `features.cloud` con
  `false` y `"true"` se rechazan con `invalid_content`; los 3 `legacy_compatibility.rejected_licenses` (incluido el
  `.unlock` como licencia → `invalid_header`); el caso `unlock-presented-as-license`; y los 4 pasos de
  `request_conflicts`: `ProofMessage`/`SignProof` de AD-EL POS dan el mismo mensaje y la misma prueba.
- **No coinciden (4)**: `v1-1-without-feature-terms`, `v1-2-without-feature-terms`, `feature-terms-is-a-list` y
  `feature-terms-is-null` deben rechazarse con `invalid_content` y la L1 **los acepta** (`parseContent`,
  `verify.go:227-288`, no lee `feature_terms`).
- **Sin implementar (62)**: los 22 `unlock_cases` presentados como `.unlock` y el `unlocks` válido (no hay
  `VerifyUnlock`), y los 39 `feature_cases` (no hay `EvaluateFeature`).

**Compatibilidad hacia atrás comprobada**: la 0.18.0 instalada (verificador de la L1) acepta las licencias 1.1 que ya
firma el VPS, con y sin `cloud`. La actualización a la 0.19.0 no es urgente por eso.

### 4. Tabla de diferencias (L1 hoy contra v1.1.1)

Riesgo: **A** alto (seguridad, bloqueo del restaurante o licencia que deja de valer), **M** medio, **B** bajo.

| N.º | Tema                                                     | AD-EL POS hoy (L1)                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | Qué pide la v1.1.1 (§)                                                                                                                                                                                                                                                           | Cambio necesario                                                                                                                                                                                                                                                                                                                                | Fase             | Riesgo                                                |
| --- | -------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------- | ----------------------------------------------------- |
| D1  | Copia del contrato                                       | `contracts/licencias/v1/` y `docs/licencias/` = `v1.0.0`; `contracts/licencias/ORIGEN.md` con sus SHA                                                                                                                                                                                                                                                                                                                                                                                    | Guía §2: copiar `contracts/v1/` de la `v1.1.1` sin cambios                                                                                                                                                                                                                       | Reemplazar las copias, `ORIGEN.md` con etiqueta, commit y los 55+2 SHA-256; `.prettierignore`/`.editorconfig` ya cubren las rutas                                                                                                                                                                                                               | A                | B                                                     |
| D2  | `fixture_version`                                        | `vectors_test.go:124` y `licensetest/fixtures.go:62` exigen `"1.0"`                                                                                                                                                                                                                                                                                                                                                                                                                      | `"1.1"` (README)                                                                                                                                                                                                                                                                 | Aceptar `"1.1"`; los conteos de `TestContractVectors` (`vectors_test.go:210-235`, 67 casos) crecen con las secciones nuevas                                                                                                                                                                                                                     | A                | M (rompe todas las pruebas y Playwright si se olvida) |
| D3  | `schema_version`                                         | Acepta `1.*` (`verify.go:237-240`)                                                                                                                                                                                                                                                                                                                                                                                                                                                       | §4: igual                                                                                                                                                                                                                                                                        | Ninguno                                                                                                                                                                                                                                                                                                                                         | —                | —                                                     |
| D4  | `feature_terms`                                          | No se lee; campo desconocido (`verify.go:264`, `License` sin `FeatureTerms`, `verify.go:81-106`)                                                                                                                                                                                                                                                                                                                                                                                         | §4 y §4.1: `"1.0"` → `{}` aunque llegue; desde `"1.1"` obligatorio y objeto (si falta, `null` o lista → `invalid_content`); dentro, nunca rechaza                                                                                                                                | `parseContent` como la referencia (`features.go`, comparación exacta `== "1.0"`); `License.FeatureTerms`                                                                                                                                                                                                                                        | A                | A (hoy acepta 4 negativos)                            |
| D5  | Condición bien formada (C1, C2)                          | —                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | §4.1: exactamente `source` (texto no vacío, cualquier valor), `until` (instante §3), `grace_days` (0–30); campo de más o de menos → mal formada; `source` vacía → mal formada; `source` desconocida → se evalúa igual                                                            | `parseFeatureTerm` y `EvaluateFeature` de la referencia `v1.1.1` (no la `v1.1.0`, guía §2)                                                                                                                                                                                                                                                      | A                | M                                                     |
| D6  | `features`                                               | Valor distinto de `true` rechaza (`verify.go:476-490`); `Status.Features` copia **todas** las claves y `license/status` las expone tal cual (`administration/license.go:106`, `:189`)                                                                                                                                                                                                                                                                                                    | §4: ignorar claves desconocidas sin habilitarlas                                                                                                                                                                                                                                 | Mantener `features` como dato firmado (compatibilidad) y documentar que solo `license.cloud.active` decide (D16)                                                                                                                                                                                                                                | E                | B                                                     |
| D7  | Función activa (`cloud`)                                 | No existe                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | §4.1: licencia `active` + estado vigente/tolerancia + par bien formado + `ahora < until + grace × 86 400 s`, con `ahora = ahora_efectivo`                                                                                                                                        | `EvaluateFeature` (A, con los 39 `feature_cases`); `Status.Cloud` y `license/status` (E)                                                                                                                                                                                                                                                        | A, E             | M                                                     |
| D8  | `typ` licencia / desbloqueo                              | Encabezado exacto con `adelpos-lic+jws` (`verify.go:24`, `:168`): un `.unlock` como licencia ya da `invalid_header`                                                                                                                                                                                                                                                                                                                                                                      | §3: quien espera licencia rechaza un desbloqueo, **y al revés**                                                                                                                                                                                                                  | Separar `openJWS(jws, typ)` como la referencia, para que el `.unlock` exija su `typ`                                                                                                                                                                                                                                                            | A                | M                                                     |
| D9  | `.unlock`: verificación                                  | No existe. El desbloqueo de la L1 usa **el mismo `typ`** `adelpos-unlock+jws` con otro contenido y otra llave (`unlock.go:30-31`, `:51`)                                                                                                                                                                                                                                                                                                                                                 | §9.3 reglas 1–4: encabezado/llave/firma/entorno; producto, instalación, licencia y activación de la **licencia aceptada más reciente**; `unlock_id` nunca usado; **reloj local** en `[issued_at − 10 min, expires_at)`; contenido exacto de 10 campos y `schema_version` `"1.1"` | `VerifyUnlock` de la referencia, con los 23 `unlock_cases` (A); la respuesta vieja de soporte se rechaza sola (`unknown_kid`: su `kid` no es de licencias; firmada con una llave de licencias, `invalid_content`)                                                                                                                               | A, B             | **A** (seguridad: revisor)                            |
| D10 | `.unlock`: qué hace                                      | La §6.4 de la L1 reemplaza la hora por `new_trusted_time` de la respuesta de soporte (`unlock.go:503-564`, `ReplaceBySupportUnlock`, `status.go:146-147`)                                                                                                                                                                                                                                                                                                                                | §5.6 y §9.3: hora confiable := `issued_at` aunque sea menor (única excepción); reevaluar la hora; guardar el `unlock_id` de forma persistente; no cambia la licencia                                                                                                             | Aceptar con el patrón R2-1/R2-3 de la L1 (auditoría antes de aplicar; dos copias de la hora). `unlock_id` usados en `estado.json` **y** en la base (0032)                                                                                                                                                                                       | B                | **A** (revisor)                                       |
| D11 | `.unlock`: dónde y quién                                 | Rutas de la hora solo por la escucha local y con cualquier sesión (L1-D54, `license_clock.go:64-84`)                                                                                                                                                                                                                                                                                                                                                                                     | §6: importar `.unlock` en todos los estados salvo «Sin activar», también en «Hora no confiable»                                                                                                                                                                                  | Ruta nueva `POST license/time-unlock` (nombre propuesto), local y con cualquier sesión; `license/*` ya es `RowLicense` sin fecha (`operations.go:161-162`); la pantalla de la hora y Configuración › Licencia (en la computadora principal)                                                                                                     | B                | M                                                     |
| D12 | Rechazos del `.unlock`                                   | `SUPPORT_UNLOCK_INVALID` 400 con `used`, `other_installation`, `expired`, `altered`, `not_requested` (`license_clock.go:430-436`)                                                                                                                                                                                                                                                                                                                                                        | Motivos del verificador: `invalid_signature`/`unknown_kid`/`environment_mismatch`, `other_installation`, `other_activation`, `unlock_reused`, `unlock_not_yet_valid`, `unlock_expired`, `invalid_header`/`invalid_content`/`incompatible_schema`/`other_product`/`malformed_jws` | Código nuevo (propuesta `LICENSE_UNLOCK_INVALID`, 400 como `LICENSE_FILE_INVALID`) con `details.reason` agrupado: `signature`, `other_installation`, `other_license`, `not_yet_valid` («primero corrige la hora»), `expired`, `used`, `altered`, `not_activated`; instalación copiada → `LICENSE_INSTALLATION_COPIED` (L1-D46)                  | B                | M                                                     |
| D13 | Auditoría del desbloqueo                                 | `license.support_requested`, `license.support_unlocked`, `license.support_unlock_rejected` (`license_clock.go:52-57`)                                                                                                                                                                                                                                                                                                                                                                    | §9.3 no lo pide; la especificación §2.1 pide motivo, fecha y las dos horas                                                                                                                                                                                                       | Acciones nuevas (propuesta `license.time_unlocked` y `license.time_unlock_rejected`) con `unlock_id`, `license_id`, `activation_id`, `kid`, `issued_at`, `expires_at`, la hora local y las dos horas confiables. **El archivo no trae motivo** (contradicción C-2). Las etiquetas viejas de `auditActions.ts:25-29` se quedan para el historial | B                | B                                                     |
| D14 | `server_time` como fuente de la hora confiable           | `acceptResponse` sube la hora con el `server_time` de **toda respuesta 200 con licencia aceptada** de activar, transferir, consultar y liberar (`client.go:474-492`, `:489`; L1-D15). El del desafío no existe en 1.0                                                                                                                                                                                                                                                                    | §8.1: el `server_time` **del desafío** nunca alimenta la hora ni saca de «hora no confiable». §5.6 (igual que en 1.0) sigue listando «el `server_time` de las respuestas»; la guía §6 paso 4 dice usar el de la respuesta                                                        | **Contradicción C-1**: la especificación §3 pide quitarlo del todo. Decide el propietario (P-1). Con cualquier respuesta, el del desafío nunca entra                                                                                                                                                                                            | C                | **A** (revisor)                                       |
| D15 | Bajar la hora con «Comprobar la hora con internet»       | Con activación hace `refresh` (que además puede instalar una revisión) y, si el reloj coincide (±10 min), **reemplaza** la hora confiable por ese `server_time` (`license_clock.go:196-299`, `:277`; `client.go:409-437`; L1-D5, L1-D53, L1-D57); sin activación usa `expires_at − 300 s` del desafío (`client.go:432-436`)                                                                                                                                                              | §5.6: la única excepción a «el más reciente» es el `.unlock`; §8.1: `server_time` solo para avisar                                                                                                                                                                               | Solo compara y avisa: pide un desafío y lee su `server_time` (respaldo `expires_at − 300 s` si falta); difiere → `LICENSE_TIME_MISMATCH` con la hora de internet (igual que hoy); coincide pero sigue bloqueado → «hace falta un archivo de desbloqueo»; nunca sube ni baja la hora                                                             | C                | **A** (revisor)                                       |
| D16 | Instalaciones que ya bajaron su hora                     | `app.license_trusted_time.source` admite `internet_check` y `support_unlock` (0028:43-44); `knownTrustedSources` (`manager.go:57-61`)                                                                                                                                                                                                                                                                                                                                                    | —                                                                                                                                                                                                                                                                                | No se reescribe nada (especificación §3): se siguen leyendo esas fuentes; la 0032 no toca la tabla                                                                                                                                                                                                                                              | C                | B                                                     |
| D17 | «Hora no confiable»                                      | Protección local fuera de los estados (L1-D1), nombrada «Hora del equipo incorrecta» en el código y la documentación (`clock.go:16-19`, `license_gate.go:285-286`); `SYSTEM_CLOCK_INVALID` 409; `clock.blocked` en `LicenseSummary`                                                                                                                                                                                                                                                      | §6 (B4): séptimo estado, con prioridad sobre los demás; «cuándo» lo define AD-EL POS (§15)                                                                                                                                                                                       | Mismas operaciones bloqueadas (ver §5.5: coinciden, también el cobro); renombrar a «Hora no confiable» en código y documentación; **no** agregar un séptimo valor a `state` (Android 0.5.0 lo mostraría como desconocido); textos visibles de la L1 v2 sin cambio (propuesta D-5)                                                               | C                | B                                                     |
| D18 | Última hora confiable: demás fuentes                     | `issued_at` de cada licencia aceptada (`manager.go:594`, `:894`), reloj local cada minuto (`manager.go:980`), cada operación con fecha aceptada (`license_gate.go:145`), semilla de la auditoría si falta una copia (`manager.go:372-408`)                                                                                                                                                                                                                                               | §5.6: `issued_at`, «la última hora local registrada mientras el sistema funcionaba»                                                                                                                                                                                              | Ninguno (la operación y la semilla son actividad local)                                                                                                                                                                                                                                                                                         | —                | —                                                     |
| D19 | Cupo de caja al **cobrar**                               | Cobrar y el efectivo nunca piden cupo (L1-D3; `licenseseats/operations.go:10-13`, `ForOperation` `:82-110` da `None` a `payments/*` salvo abrir y cerrar turno). Una segunda terminal que solo cobra sobre el turno compartido no ocupa cupo                                                                                                                                                                                                                                             | §7 (B6): «si varias terminales **cobran** sobre el mismo turno o el mismo cajón, cada una ocupa su propio cupo»; guía §11 n.º 23: con `cash_registers: 1`, la segunda no obtiene cupo                                                                                            | Diferencia real con L1-D3 (P-3): cobrar en una terminal cuya caja tiene turno activo ocuparía su cupo de caja                                                                                                                                                                                                                                   | D                | M (puede impedir cobrar en una segunda terminal)      |
| D20 | Liberar el cupo de caja                                  | Solo al cerrar el turno: una terminal revocada o que cambia de caja lo conserva hasta el cierre (`licenseseats/store.go:26-36`, `ReleaseDevice` `:307-316`)                                                                                                                                                                                                                                                                                                                              | §7: «al cerrar ese turno, **o cuando la terminal deja de operar como caja**» (nuevo en 1.1)                                                                                                                                                                                      | Contar la fila de caja solo mientras la terminal no esté revocada y siga en la caja del turno (propuesta D-8)                                                                                                                                                                                                                                   | D                | B                                                     |
| D21 | Comandero y cocina                                       | Por terminal (L1-D2), 15 min sin actividad (`OrderTakerIdle`), cocina por modo                                                                                                                                                                                                                                                                                                                                                                                                           | §7: igual                                                                                                                                                                                                                                                                        | Ninguno                                                                                                                                                                                                                                                                                                                                         | —                | —                                                     |
| D22 | Código comercial (B7, C8)                                | `NormalizeLicenseKey` (`keyformat.go:25-45`): mismo alfabeto de 31 símbolos y grupos; `TrimSpace` quita **cualquier** espacio Unicode en los extremos y `ToUpper` es Unicode (`ſ` → `S`); el comentario dice «ni U» por error (`keyformat.go:8-11`). Escritorio: `licenseKeyProblem` (`desktop/src/services/license.ts:436-480`)                                                                                                                                                         | §8.3 y `pattern` de `openapi.yaml`: solo espacios U+0020 en los extremos, ASCII, con o sin guiones en 3-4-4-4; vacío, >256 o control → 400 (lo evita la validación)                                                                                                              | Alinear exactamente con el `pattern` (Go y escritorio) y una prueba que compare con el `pattern` de `openapi.yaml`; corregir el comentario                                                                                                                                                                                                      | D                | B                                                     |
| D23 | `request_id` y reintentos (§8.7, B9)                     | Un `request_id` nuevo por operación, y cada operación pide **un solo** desafío (`client.go:312`, `:447`); los reintentos (3 intentos, red, `TEMPORARY_UNAVAILABLE`, `RATE_LIMITED` con espera ≤5 s) reenvían el mismo cuerpo (`client.go:506-557`, `:614-628`); un desafío vencido o usado da `INVALID_PROOF` sin reintento y la persona vuelve a intentar con desafío y `request_id` nuevos; el trabajador también (`worker.go:52-78`). `.licreq`: uno nuevo cada vez (`offline.go:79`) | §8.7: reintento idéntico → misma respuesta; desafío nuevo → `request_id` nuevo; `REQUEST_CONFLICT` antes de verificar la prueba                                                                                                                                                  | **Ya cumple.** Pruebas con el simulador de los dos casos (el simulador ya responde `REQUEST_CONFLICT` antes de la prueba, `licensetest/server.go:351-368`). `REQUEST_CONFLICT` sigue como `LICENSE_SERVER_ERROR` (no puede ocurrir)                                                                                                             | D                | B                                                     |
| D24 | Defecto G-1 (L1-D40)                                     | Documentado como defecto del servidor                                                                                                                                                                                                                                                                                                                                                                                                                                                    | B9: corregido en el servidor 1.1                                                                                                                                                                                                                                                 | Solo documentación (INTEGRACION.md §6) y el caso en la Fase F                                                                                                                                                                                                                                                                                   | D, F             | B                                                     |
| D25 | `server_time` en el desafío                              | `challengeResponse` no lo lee (`client.go:716-720`); se ignora sin error                                                                                                                                                                                                                                                                                                                                                                                                                 | §8.1: viene siempre (requerido en `openapi.yaml`)                                                                                                                                                                                                                                | Leerlo sin exigirlo en las operaciones (compatibilidad); usarlo en «Comprobar la hora» (D15); el simulador debe enviarlo (`licensetest/server.go:446-454`)                                                                                                                                                                                      | A (simulador), C | B                                                     |
| D26 | Simulador e `issue`                                      | Firman `schema_version` `"1.0"` con `features: {}` (`licensetest/issue.go:159`, `:174`; `licensingtest/licensingtest.go:260`); el desafío sin `server_time`                                                                                                                                                                                                                                                                                                                              | Contenido 1.1                                                                                                                                                                                                                                                                    | Firmar `"1.1"` con `feature_terms`, opciones de `cloud` (`plan`/`addon`, `until`, `grace_days`); `server_time` en el desafío; `license-test unlock` para firmar un `.unlock` de prueba para un Go temporal                                                                                                                                      | A                | M                                                     |
| D27 | `cloud` en la API y el escritorio                        | No existe                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | Especificación §5; §4.1 y §11.5                                                                                                                                                                                                                                                  | `license.cloud` en `license/status` (`active`, `source`, `until`, `grace_days`, `active_until`, `reason`), capacidad propia; Configuración › Licencia «Reportes en línea»                                                                                                                                                                       | E                | B                                                     |
| D28 | Consulta antes del `until` de `cloud`                    | Consulta 1–5 min tras arrancar y cada 24 h ± 1 h (`worker.go:30-41`)                                                                                                                                                                                                                                                                                                                                                                                                                     | §8.5 y guía §6.4: con ADEL POS Cloud **vinculado**, conviene consultar antes del `until`                                                                                                                                                                                         | Nada en esta etapa (no hay vinculación; la especificación dice que llega con «Buscar actualización» o la diaria). Para la etapa de la nube                                                                                                                                                                                                      | —                | B                                                     |
| D29 | Herramienta de soporte propia                            | `tools/soporte-desbloqueo`, `backend/cmd/soporte-desbloqueo`, llave `adelpos-soporte-development-20261123` embebida, rutas y pantalla (lista en §5.3)                                                                                                                                                                                                                                                                                                                                    | §9.3 y §15: en V1.1 solo existe el `.unlock`                                                                                                                                                                                                                                     | Retirar todo (decisión del propietario, especificación §2.2)                                                                                                                                                                                                                                                                                    | B                | M (mucho código y pruebas que se van)                 |
| D30 | Errores de la API en línea                               | `knownServerCode` con los 10 códigos (`client.go:663-671`); se decide por `code`                                                                                                                                                                                                                                                                                                                                                                                                         | `openapi.yaml` 1.1: los mismos códigos                                                                                                                                                                                                                                           | Ninguno                                                                                                                                                                                                                                                                                                                                         | —                | —                                                     |
| D31 | Claves repetidas y datos después del objeto (L1-D33)     | Propuesto para la V1.1                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | No se incorporó (la referencia sigue igual)                                                                                                                                                                                                                                      | Solo documentar en INTEGRACION.md §6 qué propuestas entraron (L1-D1, D2, D3, D4, D5, D40 y el desbloqueo en el panel) y cuáles no (L1-D33, L1-D50)                                                                                                                                                                                              | G                | B                                                     |
| D32 | Verificación en ADEL POS Cloud (B3, §10.1) y cobros (B2) | —                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | Del Cloud y del servidor                                                                                                                                                                                                                                                         | Nada en AD-EL POS                                                                                                                                                                                                                                                                                                                               | —                | —                                                     |

### 5. Revisión del código de la L1

#### 5.1 De dónde se alimenta la última hora confiable

Vive en `identity/licencia/estado.json` (`storedState.TrustedTime`/`TrustedSource`, `backend/internal/licensing/store.go:70-72`)
y tiene una segunda copia en `app.license_trusted_time` (0028:38-48; vale el **máximo** de las dos,
`manager.go:346-360`). Solo sube (`storedState.raiseTrustedTime`, `store.go:124-133`).

| Fuente                                                                                                                                 | Dónde                                                                                                                             | Comentario                                                                                        |
| -------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------- |
| `server_time` de una respuesta 200 de `activate`, `transfer`, `refresh` y `deactivate`, solo si la licencia de esa respuesta se aceptó | `client.go:489` (`acceptResponse`, `:474-492`), llamado en `:325`, `:354` y `:387`; se guarda de inmediato (`manager.go:808-810`) | **Es lo que la especificación §3 manda quitar** (C-1). El del desafío no existe en 1.0 y no entra |
| `issued_at` de cada licencia aceptada                                                                                                  | `manager.go:894` (`Accept`) y `:594` (`loadLicense`, al arrancar)                                                                 | Firmado: se queda                                                                                 |
| Reloj local cada minuto                                                                                                                | `manager.go:980` (`tick`), al apagar con `Flush`                                                                                  | Se queda                                                                                          |
| Cada operación con fecha que acepta la puerta                                                                                          | `administration/license_gate.go:145` (`TimeFromOperation`)                                                                        | Actividad local: se queda                                                                         |
| Semilla: `max(audit_events.occurred_at)` si falta una copia                                                                            | `manager.go:372-408` (`readDatabaseTime`, L1-D15, L1-D45)                                                                         | Se queda                                                                                          |
| **Bajan**: «Comprobar la hora con internet» y el desbloqueo de soporte                                                                 | `manager.go:817-846` (`ReplaceTrustedTime`, solo `ReplaceByInternetCheck` y `ReplaceBySupportUnlock`, `status.go:140-148`)        | La primera se quita (C); la segunda se reemplaza por el `.unlock` (B)                             |

Ninguna otra hora del servidor de licencias entra: el `expires_at − 300 s` del desafío (`client.go:432-436`) solo lo
usa «Comprobar la hora» sin activación, y nunca alimenta la hora (L1-D26, comentario de `client.go:405-408`).

#### 5.2 «Comprobar la hora con internet»

- Ruta `POST license/time-check` (`administration/license_clock.go:78-79`, `:174-184`), solo por la escucha local
  (`:70-73`, `LICENSE_LOCAL_ONLY`), con cualquier sesión. La consulta corre fuera de la transacción
  (`reports.go:75-77` → `completeTimeCheck`).
- `completeTimeCheck` (`license_clock.go:196-299`):
  1. pide la hora con `LicenseClientClock` → `Client.ServerTime` (`client.go:409-437`): **con activación hace un
     `refresh` completo** (puede instalar una revisión nueva y sube la hora con su `server_time`); sin activación, un
     desafío de `activate` y `expires_at − 300 s`;
  2. piso: un `server_time` anterior a la emisión de la licencia vigente menos 10 min → `LICENSE_RESPONSE_INVALID`
     (`:210-215`);
  3. si no coincide (±10 min, `clock.go:62-70`) → `409 LICENSE_TIME_MISMATCH` con `server_time`, `server_time_text`,
     `local_time_text` y `difference_minutes` (`:238-258`), y audita `license.clock_internet_check`;
  4. si coincide y la hora confiable va adelante, **la reemplaza** por el `server_time` (`:260-281`, `:277`) después de
     auditar `license.clock_corrected` con las operaciones de fecha futura (`futureOperations`, `:359-388`).
- El escritorio (`desktop/src/pages/license/ClockBlockPage.tsx:140-225`, `ClockSolutions`): «Comprobar la hora con
  internet»; si después sigue `clock.blocked`, dice «coincide con la de internet, pero sigue siendo anterior a la
  última actividad. Usa el desbloqueo de soporte.» (`:151-155`); con `LICENSE_TIME_MISMATCH` muestra el mensaje con la
  hora a la que corregir (`:161-164`, texto en `services/license.ts:606-609`).

#### 5.3 Desbloqueo de soporte: lo que la Fase B quita (lista completa)

**Se borran completos**

- `tools/soporte-desbloqueo/README.md` y `tools/soporte-desbloqueo/soporte-desbloqueo` (envoltura).
- `backend/cmd/soporte-desbloqueo/main.go` y `main_test.go`.
- `backend/internal/licensing/unlock.go` (564 líneas: código de solicitud, `SupportResponse`, `SignSupportResponse`,
  `SupportTrust.VerifySupportResponse`, `supportState`, `Manager.SupportRequest`, `CheckSupportUnlock`,
  `AcceptSupportUnlock`) y `unlock_test.go`.
- `backend/internal/licensing/support_trust.go`, `support_development.go`, `support_production.go`.
- `config/licencias/soporte-development.pub.json` y su copia `backend/internal/licensing/soporte-development.pub.json`
  (`sync-metadata.mjs` **no** borra una copia huérfana de `soporte-*`: su limpieza `:41-45` solo mira `llaves-*`; hay que
  borrarla a mano y quitar el filtro `:31-34`).

**Se editan (Go)**

- `backend/internal/licensing/store.go:73-74` (`Support` en `storedState`), `clone` `:93`, y su `validate`. Un
  `estado.json` viejo con `support_unlock` se sigue leyendo: `json.Unmarshal` ignora la clave (`store.go:217`).
- `backend/internal/licensing/manager.go:39-41` (comentario), `:57-61` (fuentes: conservar `support_unlock` e
  `internet_check` para leer lo guardado), `:813-819` (`ReplaceTrustedTime`: motivo nuevo del `.unlock`; quitar
  `ReplaceByInternetCheck` en C).
- `backend/internal/licensing/status.go:139-148` (`ReplaceReason`).
- `backend/internal/licensing/clock.go:8-22` (comentario de fuentes) y `operations.go:52-54` (comentario de `RowLicense`).
- `backend/internal/licensing/licensingtest/licensingtest.go:340-370` (`SupportKey`, `NewSupportKey`, `Respond`).
- `backend/internal/licensing/production_build_test.go:40-82`: hoy exige `soporte-production.pub.json`; queda solo
  `llaves-production.json`.
- Pruebas que usan el soporte: `review_r2_clock_test.go` (`:70-225`), `review_r2_fixes_test.go` (`:120-208`),
  `manager_test.go:711`, `operations_test.go:132`.
- `backend/internal/administration/license_clock.go`: `:13-30` (comentario), `:50-62` (acciones y rutas), `:80-83`,
  `:96-115` (`supportInstallationFault`: se reutiliza para el `.unlock`), `:390-558` (todo el soporte).
- `backend/internal/administration/routes.go:44-47` (comentario), `service.go:80-87` (`SupportTrust`),
  `reports.go:78-82` (`supportUnlockAttempt`), `license.go:20` (comentario).
- `backend/internal/administration/license_gate_test.go:111-113` (rutas locales de la prueba de completitud) y
  `license_gate_acceptance_test.go:143-158`.
- `backend/internal/operations/stagel1_license_gate_test.go` (`:27`, `:204-213`, `:551-585`) y
  `review_r2_clock_integration_test.go` (`:19-136`).
- `backend/internal/database/stagel1_upgrade_test.go:115`: sigue valiendo (comprueba la 0028, que no cambia).

**Se editan (escritorio y Rust)**

- `desktop/src/pages/license/ClockBlockPage.tsx`: `:14`, `:18-23`, `:26-37`, `:144`, `:210-221`, y `SupportUnlockPanel`
  `:227-365` completo. En su lugar, «Importar archivo de desbloqueo».
- `desktop/src/services/licenseOperations.ts:61-80` (`SupportRequest`, `requestSupportCode`, `SupportUnlock`,
  `unlockWithSupportText`) y `:151-156` (`importSupportResponse`, el `.desbloqueo`).
- `desktop/src/services/license.ts:520-526` (`supportUnlockProblems`), `:610-617` (`SUPPORT_UNLOCK_*`), `:668-671`
  (`supportCodeGroups`).
- `desktop/src/services/api.ts:46-57` (`license_support_request`, `license_support_unlock`).
- `desktop/src/navigation/sections.ts:302-305` (comentario), `desktop/src/styles.css:10133-10145` (`.support-unlock`,
  `.support-code`).
- `desktop/src/services/auditActions.ts:27-29`: **se quedan** (historial de la auditoría).
- Pruebas: `desktop/src/pages/stageL1License.test.tsx:420-524`, `desktop/src/services/license.test.ts:157`.
- `desktop/src-tauri/src/api.rs:174-186` (`license_support_request`/`license_support_unlock`) y su prueba `:2808-2818`,
  `:2848`.
- `desktop/src-tauri/src/license_files.rs:12-13`, `:28` (`UNLOCK_EXTENSION = "desbloqueo"`), `:165` (texto del archivo
  equivocado), `:315-350` (`license_import_unlock_file` → `license/support-unlock`), y la prueba `:455`. Propuesta:
  **conservar el nombre del comando** `license_import_unlock_file` (ya está en `permissions/diagnostics.toml:3` y en
  `main.rs:353`) y cambiar la extensión a `unlock` y la ruta.
- Playwright: `desktop/e2e/native-driver.ts:1401-1425` (lee `.desbloqueo` y llama a `license/support-unlock`),
  `desktop/e2e/workflow-stagel1-clock.spec.ts:35-58`, `:142-171`, `:210-220`.

**Documentación**

- `docs/licencias/DESBLOQUEO_SOPORTE.md` (se reescribe para el `.unlock` del panel), `docs/licencias/PASO_A_PRODUCCION.md`
  (`:15`, `:47-56`: ya no hay llave de soporte de producción), `docs/licencias/INTEGRACION.md` (`:36`, `:41-45`, `:72`,
  `:141-165`, `:186-192`, `:280-305`, `:349-350`, `:357-369`), `CLAUDE.md` (`:125`, `:144`, `:180`, `:209`, `:222`, `:224`,
  `:363`, `:613`, `:894`, `:948`), `docs/API_V1.md:1281-1291`.
- `openapi.json`: **no** tiene las rutas de la hora ni del soporte (son del escritorio); no cambia por la Fase B.
- `scripts/build-macos-pkg.sh:66` y `scripts/build-windows.ps1:84` solo compilan `./cmd/ad-el-pos-server`: la
  herramienta nunca entró a un instalador. Lo que sí viaja hoy es la **pública de soporte embebida** en el binario
  (`go:embed`, `support_development.go:11`): la Fase G comprueba con `strings` sobre el binario del `.pkg` que no
  aparezcan `adelpos-soporte-development` ni `k4dgb1b8apc8QfDQparWJ2ZgZOxjmE_CNUvj64hwb5c`.
- Las decisiones viejas (L1-D19, L1-D46, L1-D53, L1-D57) quedan en el avance de la L1 como historia; el de la L2 dice
  cuáles reemplaza.

#### 5.4 Reintentos, desafíos y `request_id`

- `request_id`: UUID v4 nuevo **por operación** (`newRequestID`, `client.go:264-274`; `activateOrTransfer` `:312`,
  `existingActivationRequest` `:447`). Cada operación pide **un** desafío y firma **una** prueba, así que en la práctica es
  uno por desafío.
- Reintentos dentro de la operación (`post`, `client.go:506-557`): hasta 3 intentos **con el mismo cuerpo** (mismo
  `request_id`, desafío y prueba) ante red, TLS o plazo, y ante `TEMPORARY_UNAVAILABLE` o `RATE_LIMITED` con
  `Retry-After` ≤ 5 s (`retryWait`, `:614-628`). Nunca se pide otro desafío dentro de una operación.
- Un desafío vencido o usado → `INVALID_PROOF` → `LICENSE_SERVER_ERROR` sin reintento; la persona (o el trabajador, en
  1 hora) vuelve a empezar con desafío y `request_id` nuevos.
- `REQUEST_CONFLICT` → `LICENSE_SERVER_ERROR` 502 con `details.server_code` (`license.go:576-577`). Como AD-EL POS nunca
  reusa un `request_id` con otro contenido, no puede ocurrir.
- **Conclusión**: la L1 ya cumple §8.7 y B9; la Fase D solo agrega las pruebas de los dos casos con el simulador
  (reintento con respuesta perdida, `DropNext`; operación nueva con `request_id` nuevo) y una con `REQUEST_CONFLICT`.

#### 5.5 «Sistema detenido por la fecha y hora de la computadora» y qué bloquea

- Regla: `CheckClock` (`clock.go:40-48`): bloqueado si `reloj_local < hora_confiable − 10 min` (`ClockMargin`, `:25`).
- La puerta (`administration/license_gate.go:108-150`) revisa **primero la hora** en toda operación `Dated`
  (`:118-128`) y responde `409 SYSTEM_CLOCK_INVALID` con `ClockDetails` (`:287-294`, mensaje `:229`) antes del estado de
  la licencia. Es la «prioridad» que pide la §6.
- Qué es `Dated` (`licensing/operations.go`): capturar, **cobrar, cancelar y descuentos** (`RowCaptured` con fecha),
  abrir y cerrar turno y el efectivo, administración, inventario, catálogo, emparejar, avanzar cocina, marcar listo en
  la pantalla de cocina (`:470-488`). Siguen: lecturas, reportes y exportaciones, respaldos, toda `license/*`
  (`:161-162`, sin fecha), la sesión, preferencias, SSE, agente de impresión; la pantalla de cocina lee y se conecta.
- Contra la columna «Hora no confiable» de la §6: crear pedidos **No** ✓; cobrar/cancelar/descuentos **No** ✓; abrir
  turno **No** ✓; cerrar turno y corte **No** ✓; KDS mostrar **Sí** ✓ (marcar listo se bloquea: registra con fecha);
  reportes **Sí** ✓; administración **No** ✓; activar/importar `.lic` **Sí** ✓; importar `.unlock` **Sí** (la ruta nueva
  caerá en `license/*`, sin fecha) ✓. **Coincide; bloquea el cobro.**
- Se quita solo al corregir el reloj (cada revisión vuelve a comparar). El vigilante (`license_monitor.go`) audita
  `license.clock_blocked`/`license.clock_unblocked` y publica `license.changed`.

#### 5.6 `features` y `feature_terms` en el verificador

`parseContent` (`verify.go:227-288`) lee `features` (`:264`, `features` `:476-490`: clave `^[a-z][a-z0-9_]{1,63}$` y valor
exactamente `true`, si no `invalid_content`). `feature_terms` no se lee: como cualquier campo desconocido, se ignora,
también en `"1.1"`. `Status.Features` (`manager.go:767-770`) copia todas las claves, conocidas o no, y `license/status`
las devuelve (`administration/license.go:106`, `:189`). Nada del backend las usa.

#### 5.7 Android

- Lo que lee: `LicenseSummary` de `auth/me` y `restaurant/state` (`state`, `grace_days_remaining`, `clock.blocked`,
  `clock.local_time_text`, `clock.last_activity_time_text`;
  `android-core/network/.../license/LicenseStatusRepository.kt:21-31`), el resumen de `license/status` con la
  credencial (cocina), y los códigos de rechazo (`android-core/model/.../error/LicenseMessages.kt`). JSON con
  `ignoreUnknownKeys = true` (`android-core/network/.../api/ApiJson.kt:11`).
- Un `state` desconocido se vuelve `UNKNOWN` y apaga los avisos (`LicenseSummary.kt:37-51`): por eso no se agrega un
  séptimo valor (D17).
- Android **no cobra** (`android/core/domain/.../waiter/Takeaway.kt:6`, «nunca cobra»): de `payments/*` solo entrega
  pedidos para llevar ya pagados (`payments/accounts/{id}/deliver`), imprime la precuenta y consulta o reintenta
  documentos (`android/core/data/.../waiter/WaiterApi.kt:257-311`). No usa las rutas de la hora ni lee `features`.
  Si P-3 se aprueba, solo las operaciones de cobro piden el cupo de caja, no `deliver`, la precuenta ni los documentos.
- **Conclusión**: nada de lo que cambia en la etapa llega a las aplicaciones si se siguen las propuestas (campos nuevos
  ignorados, mismos códigos, mismo `SYSTEM_CLOCK_INVALID`). **Meseros 0.5.0 y cocina 0.1.0 no cambian**; sin APK ni
  emuladores, salvo que el propietario pida mostrar «Reportes en línea» en Android (no lo pide).

### 6. Plan por fase

Seguridad (revisor independiente, especificación §0): la verificación del `.unlock` (A), su aplicación y la
persistencia del `unlock_id` (B) y los cambios de la hora confiable (C). Propongo **una sola revisión** al terminar B
y C, que cubra también el `VerifyUnlock` de A.

#### Fase A · Contrato v1.1.1 y verificador

- **Archivos**:
  - `contracts/licencias/v1/**` ← `contracts/v1/` de la `v1.1.1` (copia exacta, `git archive`);
    `docs/licencias/CONTRATO_LICENCIAS_ADEL_POS.md` e `INTEGRACION_ADEL_POS.md` ← los de la `v1.1.1`;
    `contracts/licencias/ORIGEN.md` (etiqueta, objeto `414d1ee…`, commit `52537a2…`, fecha, y la tabla de SHA-256 de los
    57 archivos).
  - `backend/internal/licensing/verify.go`: `openJWS(jws, typ)`, `FeatureTerms`, `parseContent` como la referencia.
  - Nuevos: `backend/internal/licensing/features.go` (`FeatureTerm`, `parseFeatureTerm`, `EvaluateFeature`, motivos) y
    `unlockverify.go` (`Unlock`, `VerifyUnlock`, `parseUnlock`, `TrustedTimeAfterUnlock`; nombre a elegir para no chocar
    con el `unlock.go` viejo hasta la Fase B).
  - `vectors_test.go`: versión `"1.1"` y **todas** las secciones nuevas (`feature_licenses`, `feature_edge_licenses`,
    `feature_negative_licenses`, `feature_cases`, `legacy_compatibility.rejected_licenses`, `unlocks`, `unlock_cases`,
    pruebas de posesión de `request_conflicts`), con los conteos nuevos.
  - Herramientas de prueba (todo aquí para que B, C y E no se pisen): `licensetest/fixtures.go:62`; `issue.go` firma
    `"1.1"` con `feature_terms` y opciones de `cloud`; `server.go` envía `server_time` en el desafío; orden nueva
    `license-test unlock --identity <dir>` (lee la licencia vigente de `identity/licencia/estado.json` y firma un
    `.unlock` con la llave de prueba, con `--issued-at`/`--unlock-id` opcionales); `licensingtest.go` con 1.1.
- **Migración**: no. **API**: no. **Pantallas**: no.
- **Pruebas**: `go-unit` (vectores completos), `go test ./internal/licensetest/... ./cmd/license-test/...`; correr también
  el verificador de referencia copiado (`go run -C contracts/licencias/v1/verify . ../fixtures/vectors.json`).
- **Android**: no.

#### Fase B · El `.unlock` y el retiro de la herramienta propia

- **Archivos**: `licensing/manager.go` (aceptar el `.unlock`: verificación con `manager.license` como la licencia
  aceptada más reciente, rechazo en instalación copiada o sin huella, `ReplaceTrustedTime` con el motivo nuevo y el
  `unlock_id` usado en la misma escritura), `store.go` (`used_unlock_ids` en lugar de `support_unlock`), `status.go`,
  `datapresence.go` (copia de la base de los `unlock_id`), `administration/license_clock.go` (ruta nueva, auditoría
  antes de aplicar, códigos), `routes.go`, `reports.go`, `service.go`, `httpapi/router.go` (capacidad), y todo lo de
  §5.3.
- **Migración 0032, sección «Fase B»** (solo agrega): `app.license_used_unlocks` (propuesta: `unlock_id uuid PRIMARY KEY`,
  `license_id`, `activation_id`, `issued_at`, `expires_at`, `accepted_at`, `previous_trusted_time`,
  `new_trusted_time`). Para la fuente de `app.license_trusted_time` propongo **reutilizar `support_unlock`** (ya
  permitido por la CHECK de la 0028) y no tocar esa restricción (D-3). Esquema 32.
- **API**: `POST license/time-unlock` (`{ "unlock": "<jws>" }`), solo por la escucha local, cualquier sesión, en
  `RowLicense`; `LICENSE_UNLOCK_INVALID` 400 con `details.reason`; `LICENSE_INSTALLATION_COPIED`,
  `IDENTITY_UNAVAILABLE`, `LICENSE_STATE_NOT_SAVED`. Quitar `license/support-request` y `license/support-unlock` (404).
  Capacidad `license-unlock-v1`. Documentado en `docs/API_V1.md` (sección de la hora, como hoy; no va en `openapi.json`).
- **Pantallas**: la de la hora con «Importar archivo de desbloqueo» (paso 3 de «Cómo resolverlo», con el texto
  «Si la hora de la computadora es correcta y el problema sigue, comunícate con soporte; soporte te enviará un archivo
  de desbloqueo» y «Primero corrige la fecha y hora; después importa el archivo»); Configuración › Licencia, el mismo
  botón en la computadora principal. Rust: `license_import_unlock_file` con `.unlock`.
- **Pruebas**: Go (los 23 casos ya en A; aquí la aceptación en el gestor: válido, otra computadora, vencido, repetido
  —también tras reiniciar y con `estado.json` borrado—, alterado, llave no confiable, antes de corregir el reloj, sin
  licencia, instalación copiada, falla al guardar sin gastar el archivo; **un código o respuesta de la herramienta vieja
  se rechaza**; `POST license/support-unlock` → 404); `go-int ./internal/licensing ./internal/administration
./internal/operations ./internal/database` (0032); Vitest; `cargo`; Playwright
  `workflow-stagez-l2-unlock.spec.ts` (Chromium y WebKit) con `license-test unlock`; capturas.
- **Android**: no.

#### Fase C · La hora: `server_time` solo como aviso

- **Archivos**: `licensing/client.go` (`challengeResponse.ServerTime`; `ServerTime()` solo con un desafío, sin
  `refresh`; según P-1, quitar o no el `ObserveTime` de `:489`), `clock.go`, `status.go`/`manager.go` (sin
  `ReplaceByInternetCheck`; conservar la fuente al leer), `administration/license_clock.go` (`completeTimeCheck` que
  compara y avisa; sin `license.clock_corrected` ni `futureOperations`), `license_gate.go`/`license_monitor.go`
  (nombre «Hora no confiable» en comentarios), escritorio (`ClockBlockPage.tsx`, `licenseOperations.ts`, `license.ts`).
- **Migración**: no. **API**: `license/time-check` sigue igual por fuera (`LICENSE_TIME_MISMATCH`; 200 con `matches`,
  `blocked` y un campo nuevo, p. ej. `unlock_required`; `replaced` siempre `false` por compatibilidad). Sin capacidad
  nueva: la ruta es local y el escritorio de la computadora principal viaja en el mismo `.pkg`.
- **Pruebas**: Go: un `server_time` del desafío en el futuro no sube la hora; «Comprobar la hora» ya no la baja (ni
  con activación); según P-1, el de la respuesta sí o no; mismo bloqueo y mismas operaciones (también cobrar). Simulador
  con `/_prueba/` de la hora. Vitest; Playwright `workflow-stagez-l2-clock.spec.ts` y la vieja
  `workflow-stagel1-clock.spec.ts` ajustada.
- **Android**: no.

#### Fase D · `request_id`, estados, cupos y código comercial

- **Archivos**: `licensing/client_test.go` (los dos casos de §8.7 y `REQUEST_CONFLICT`), `keyformat.go` (+prueba contra
  el `pattern` de `openapi.yaml`), `desktop/src/services/license.ts` (`licenseKeyProblem`), y según P-3 y D-8:
  `licenseseats/operations.go`, `licenseseats/store.go`, `administration/license_seats.go`.
- **Migración**: no (la caja usa `app.license_seats` con `shift_id`). **API**: si P-3 = sí, cobrar puede responder
  `LICENSE_SEAT_UNAVAILABLE` `cash_registers` (código ya existente; documentarlo en `docs/API_V1.md`).
- **Pruebas**: Go unitarias e integración (`./internal/licenseseats`, `./internal/administration`); Vitest; Playwright
  `workflow-stagel1-seats.spec.ts` si cambia la caja.
- **Android**: no (no cobra).

#### Fase E · La función `cloud`

- **Archivos**: `licensing/status.go` (`Status.Cloud`), `manager.go` (`statusLocked`: `EvaluateFeature(license, "cloud",
EffectiveNow)`), `administration/license.go` (`licenseView.Cloud`), `httpapi/router.go` (capacidad
  `license-cloud-v1`), `apicontract/openapi.json` (`LicenseStatus.license.cloud`) y `docs/API_V1.md`, escritorio
  (`LicensePage.tsx`, `license.ts`).
- **Migración**: no. **API**: `license/status` con `license.cloud`; `TestContractV1`.
- **Pantallas**: Configuración › Licencia, línea «Reportes en línea» con los tres textos.
- **Pruebas**: Go (los 39 `feature_cases` ya en A; aquí el estado y la vista: plan, agregado, en su tolerancia,
  vencido, licencia vencida o revocada, mal formado, `source` desconocida); Vitest de los tres textos; Playwright
  `workflow-stagez-l2-cloud.spec.ts` con `license-test issue` y `license/import`.
- **Android**: no.

#### Fase F · Pruebas contra `licensing.sicrat.com` (ver §7)

#### Fase G · Regresión, documentación y entrega

- Versión 0.19.0 y esquema 32 (`config/product.json`, `sync`), `CLAUDE.md`, `docs/licencias/INTEGRACION.md`,
  `DESBLOQUEO_SOPORTE.md`, `PASO_A_PRODUCCION.md`, `docs/API_V1.md`, avance; regresión completa una vez; `.pkg` 0.19.0
  (con la comprobación de que el binario no lleva la pública de soporte, §5.3); fusión y push.

#### Paralelismo (máximo 2 agentes)

| Momento | Agente 1                                                                                                                                                                       | Agente 2 | Archivos compartidos                                                                                                                                                                                                                                                        |
| ------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | -------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1       | **A**                                                                                                                                                                          | **D**    | Ninguno de peso: A toca `verify.go`, `vectors_test.go`, `licensetest/*`, `cmd/license-test`, `contracts/`, `docs/licencias/` copiados; D toca `client_test.go`, `keyformat.go`, `licenseseats/*`, `license.ts` (validación del código). Si D toca `license.ts`, A no        |
| 2       | **B y C** (un solo agente, en ese orden: los dos tocan `license_clock.go`, `ClockBlockPage.tsx`, `licenseOperations.ts`, `license.ts`, `manager.go`, `status.go`, `client.go`) | **E**    | `httpapi/router.go` (una línea de capacidad cada una), `docs/API_V1.md` (secciones distintas), `status.go`/`manager.go` (bloques distintos), `license.ts` (bloques distintos), `LicensePage.tsx` (B agrega el botón; E la línea: avisar al coordinador del orden de fusión) |
| 3       | Revisor independiente sobre A (unlock) + B + C                                                                                                                                 | —        | —                                                                                                                                                                                                                                                                           |
| 4       | **F** (con el propietario)                                                                                                                                                     | —        | —                                                                                                                                                                                                                                                                           |
| 5       | **G**                                                                                                                                                                          | —        | —                                                                                                                                                                                                                                                                           |

Si P-3 no se decide a tiempo, D puede hacer primero lo de `request_id` y el código comercial y dejar la caja.

### 7. Lista preliminar de la Fase F (para el propietario)

Antes de empezar:

- Confirmar que el VPS está en la `v1.1.1` (la guía dice que la actualización no cambió las llaves).
- **Decir qué licencia está activada en la Mac real** (la 0.18.0 instalada): esa **no se usa** en las instancias de
  desarrollo (activarla ahí daría `ACTIVATION_LIMIT` y transferirla se la quitaría a la Mac). Propuesta: la Mensual para
  `cloud` y el `.unlock`; la Prueba solo si hace falta.
- Instancias de desarrollo separadas (`~/.adel-pos-dev/instancias-l1/` o nuevas), `test_mode`,
  `ADEL_LICENSE_ALLOW_REMOTE=1` y `ADEL_TEST_CLOCK_FILE`; nunca el servicio instalado ni la hora de la Mac.

Pasos, en este orden:

1. **`cloud`** (agente → propietario → agente):
   - el agente activa la instancia con la Mensual y lee «Reportes en línea» («No incluido», o «Incluido en el plan» si
     su plan ya trae la nube);
   - el propietario, en el panel, activa el **agregado** en esa licencia (posible solo si el plan **no** incluye la
     nube; con fecha de pago y monto) o cambia a un plan que la incluya. Necesita: sesión de superadministrador y, si es
     agregado, registrar un pago (puede ser de prueba);
   - el agente pulsa «Buscar actualización» y comprueba «Agregado activo hasta el …» (fecha = el siguiente corte de la
     licencia) o «Incluido en el plan», y `license/status` con `license.cloud.active: true`.
   - Recordatorio del contrato: la Perpetua solo admite el agregado; la Prueba solo por plan.
2. **`.unlock`** (agente → propietario → agente):
   - el agente pone la instancia en «Hora no confiable» con el reloj simulado (adelanta el desfase unas horas o días,
     deja que suba la hora confiable, regresa el desfase a 0) y lo muestra;
   - el propietario abre el detalle de la Mensual en el panel → «Desbloqueo de hora», escribe un **motivo**, se
     **vuelve a autenticar** y descarga `adelpos-desbloqueo-<8 del server_id>-<AAAAMMDD-HHMM>.unlock`. Necesita que la
     licencia tenga **activación vigente** (la instancia activada) y dejar el archivo donde el agente lo lea (por
     ejemplo `~/.adel-pos-dev/`), **dentro de las 24 horas**;
   - el agente lo importa: se desbloquea y la hora confiable pasa al `issued_at`; importarlo otra vez da «ya se usó»;
     también prueba importarlo como `.lic` (rechazado). Comprueba la auditoría (sin motivo, ver C-2) y la sección
     «Desbloqueos de hora» del panel (la ve el propietario).
3. **Quitar `cloud`** si el propietario lo pide (en el panel; después «Buscar actualización» → «No incluido»; la
   revisión nueva llega sin la función).
4. El agente, además: activar, consultar y liberar con el contrato nuevo; `request_id` nuevo por desafío (bitácora);
   licencia 1.1 recibida y verificada; caso 15 de la guía (`server_time` del desafío con el reloj simulado atrasado:
   aviso sin cambiar la hora confiable). **Al terminar, libera las licencias usadas.**

### 8. Contradicciones y preguntas

#### 8.1 Contradicciones entre la especificación y el contrato (manda el contrato)

- **C-1 · El `server_time` de las respuestas.** La especificación §3 dice que el contrato (§8.1) prohíbe usar
  `server_time` como hora confiable y pide quitarlo «como fuente». Pero §8.1 habla **solo del `server_time` del
  desafío** (nuevo en 1.1). La §5.6, sin cambios desde la 1.0, sigue definiendo la última hora confiable como el máximo
  entre «el `server_time` de las respuestas», los `issued_at` y la hora local, y la guía §6 paso 4 dice expresamente
  «actualiza la última hora confiable con el `issued_at` de la licencia aceptada y el `server_time` de esa respuesta…
  El `server_time` del desafío no cuenta». Ver P-1.
- **C-2 · El motivo en la auditoría.** La especificación §2.1 pide registrar «los datos del archivo (motivo, …)», pero
  el `.unlock` tiene exactamente 10 campos y **ninguno es el motivo** (§9.3, `unlock.schema.json` con
  `additionalProperties: false`); el motivo queda en el panel, ligado por `unlock_id`. **Decisión propuesta**: auditar
  lo que trae el archivo (`unlock_id`, licencia, activación, `kid`, `issued_at`, `expires_at`) y las dos horas; el
  motivo se consulta en el panel por el `unlock_id`.
- **C-3 · «Bajarla con Comprobar la hora con internet».** Además de la especificación, ahora lo prohíbe el contrato:
  la §5.6 dice que la **única** excepción a «el más reciente» es el `.unlock`. Sin decisión pendiente: se quita.
- **C-4 · Nombre visible de `cloud`.** El contrato §4.1 da como nombre visible «ADEL POS Cloud»; la especificación
  pide la línea «Reportes en línea». **Decisión propuesta**: «Reportes en línea» (AD-EL POS muestra sus propios textos
  y la regla del proyecto prohíbe textos en inglés); el contrato no fija los textos de AD-EL POS.
- **C-5 · Cupos de caja.** La especificación §4 da por hecho que la L1 ya cuenta como el contrato; la §7 nueva y la
  guía (n.º 23) cuentan también a la terminal que **cobra** sobre un turno compartido, y la L1 no (D19). Ver P-3.

#### 8.2 Preguntas al propietario (funcionales)

- **P-1 · ¿El `server_time` de las respuestas de activar, consultar y liberar sigue subiendo la última hora
  confiable?**
  - (a) **Sí, como dice el contrato** (§5.6 y la guía): se quita solo el uso del desafío y la baja de «Comprobar la
    hora». Protege mejor contra «congelar» el reloj con la computadora apagada; el riesgo es que una respuesta falsa
    con TLS comprometido adelante la hora y bloquee (se resuelve con un `.unlock`).
  - (b) **No, como pide la especificación**: ninguna hora sin firma entra. Más estricto, pero deja de usar una fuente
    que la §5.6 define; convendría proponerlo para la V1.2 del contrato.
  - Mi recomendación, si no hay respuesta: **(a)**, por la regla «manda el contrato» que la misma especificación fija.
    Cambia la prueba de la especificación §7 a «un `server_time` **del desafío** en el futuro no la sube».
- **P-2 · Textos de «Reportes en línea» en los casos que la especificación no lista**: el agregado **en su
  tolerancia** (ya pasó el `until` y sigue activo); la licencia vencida o revocada con la función firmada (inactiva por
  la condición 2); un origen distinto de `plan`/`addon`. **Propuesta**: en tolerancia, «Agregado activo hasta el
  <fin de la tolerancia>»; inactiva por cualquier motivo, «No incluido»; un origen desconocido y activo, «Agregado
  activo hasta el …». ¿Está bien, o prefiere un texto como «Vencido» para la licencia vencida?
- **P-3 · ¿Una terminal que solo cobra sobre un turno compartido ocupa su propio cupo de caja?** El contrato y la guía
  dicen que sí; la L1 (L1-D3) dijo que cobrar nunca pide cupo. Con «sí», con `cash_registers: 1` una segunda terminal
  de la misma caja física no podría cobrar (`LICENSE_SEAT_UNAVAILABLE`), aunque la licencia esté vencida (los cupos
  siguen siendo los de la licencia). **Recomendación**: sí, por el contrato; quien ya tiene su cupo lo conserva y nada
  se interrumpe con una licencia con menos cupos.

#### 8.3 Decisiones propuestas (técnicas)

- **D-1 · Orden de las fases y paralelismo**: A ∥ D; después B+C (un agente) ∥ E; revisión; F; G (§6).
- **D-2 · Todas las herramientas de prueba en la Fase A** (`issue` 1.1 con `cloud`, `server_time` en el desafío,
  `license-test unlock`), para que B, C y E no editen `licensetest`.
- **D-3 · La fuente de `app.license_trusted_time` para el `.unlock` es `support_unlock`** (permitida por la CHECK de la
  0028): no se toca esa restricción. La auditoría distingue el `.unlock` por su acción.
- **D-4 · Los `unlock_id` usados se guardan en dos copias**, `estado.json` y `app.license_used_unlocks` (0032), y vale
  la unión, como la revisión aceptada y la hora (L1-D31, L1-D44). El revisor comprueba que una falla entre las dos
  escrituras no deje el archivo gastado ni la hora a medias (patrón R2-1/R2-3).
- **D-5 · «Hora no confiable» no es un valor nuevo de `state`**: sigue siendo `clock.blocked` y
  `SYSTEM_CLOCK_INVALID`, con prioridad en la puerta; se renombra en código y documentación; los textos visibles de la
  L1 v2 no cambian (especificación §3).
- **D-6 · El `.unlock` se importa solo como archivo**, por Rust (`license_import_unlock_file`, mismo comando y
  permiso, extensión `.unlock`, 16 KiB, sin espacios al final), por la escucha local y con cualquier sesión (L1-D54),
  desde la pantalla de la hora y desde Configuración › Licencia en la computadora principal. Se acepta aunque el reloj
  no esté bloqueado (el contrato lo permite).
- **D-7 · `LICENSE_UNLOCK_INVALID` es 400** (como `LICENSE_FILE_INVALID` y el `SUPPORT_UNLOCK_INVALID` que reemplaza),
  con `details.reason` agrupado (D12); «antes de corregir el reloj» tiene su propio texto.
- **D-8 · Un cupo de caja deja de contar** cuando la terminal se revoca o ya no está en la caja de ese turno (§7, «deja
  de operar como caja»).
- **D-9 · «Comprobar la hora con internet»** usa solo un desafío (`refresh` con activación, `activate` sin ella), lee
  su `server_time` y, si falta, `expires_at − 300 s`; nunca instala una revisión ni toca la hora confiable.
- **D-10 · `features` sigue en `license/status` tal como se firmó**; la única autoridad es `license.cloud.active`.
- **D-11 · Capacidades**: `license-unlock-v1` (B) y `license-cloud-v1` (E). La Fase C no anuncia nada.
- **D-12 · Sin consulta extra antes del `until` de `cloud`** hasta que exista la vinculación con la nube (D28).
- **D-13 · El código comercial** se valida exactamente con el `pattern` de `openapi.yaml` (solo espacios ASCII en los
  extremos, sin mayúsculas Unicode); se sigue enviando normalizado.
- **D-14 · Un `.unlock` en una instalación copiada o sin huella se rechaza** (`LICENSE_INSTALLATION_COPIED` /
  `IDENTITY_UNAVAILABLE`), como el desbloqueo de la L1 (L1-D46): su licencia aceptada se ignora.

### 9. Pruebas de esta fase

| Prueba                                                                              | Resultado                                                                                                              |
| ----------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------- |
| `shasum -a 256` del contrato `v1.1.1`                                               | `4c9ca4f6…ef0`, coincide                                                                                               |
| `diff -r` de `contracts/licencias/v1` contra `v1.0.0` y `cmp` de los dos documentos | Idénticos (la copia actual es la `v1.0.0`)                                                                             |
| Comparación de `vectors.json` 1.0/1.1 (Python, sección por sección)                 | Llaves e instalaciones iguales; 9 secciones de la 1.0 iguales; 9 nuevas                                                |
| `go test ./internal/licensing/...` con los `fixtures` 1.1.1 (copia temporal)        | 47/67 fallan por `fixture_version`                                                                                     |
| Lo mismo con `licensetest`, `cmd/license-test`                                      | Fallan por `fixture_version` (y `TestTestToolsNeverShip` solo por faltar `scripts/` en la copia; con `scripts/`, pasa) |
| Las tres, aceptando `"1.1"` en las dos líneas                                       | Pasan                                                                                                                  |
| Prueba temporal de los casos nuevos con el verificador L1                           | 28 coinciden, 4 no (`feature_terms` obligatorio), 62 sin implementar                                                   |
| `git -C $SP/wt/l2-0 status` al terminar                                             | Limpio                                                                                                                 |

No se corrieron pruebas de integración, Playwright, Vitest, `cargo` ni Android (fase de lectura). No se llamó a
`licensing.sicrat.com` ni se leyó el archivo de códigos. La copia temporal `$SP/l2/fase0-prueba` se borró.

### 10. Archivos de trabajo

- `$SP/l2/estado-0.md` (punto de control) y `$SP/l2/fase0-resultado.txt` (salida de la prueba temporal).
- Las copias temporales `$SP/l2/fase0-prueba/` y `$SP/l2/v100/` (la `v1.0.0` para comparar) ya se borraron. La caché
  de Go de la prueba quedó en `$SP/cache/go-Z`.

## Fase A · Contrato v1.1.1 y verificador

Árbol `$SP/wt/l2-a`, rama `etapa-l2-a` (desde `473c67b7`), `ISO_TAG=A`, puertos 8301–8306. En paralelo con la Fase D.
Las rutas son relativas a la raíz del repositorio.

### Qué se hizo

1. **Copia exacta del contrato v1.1.1** (`f3fec620`).
   - `contracts/licencias/v1/` reemplazada completa por `contracts/v1/` de la etiqueta `v1.1.1` (`git archive`): 55
     archivos, 21 nuevos (`unlock.schema.json`, `verify/features.go`, `verify/unlock.go`, `fixtures/unlocks/valid.unlock`
     y 18 `.lic`), ninguno quitado. `docs/licencias/CONTRATO_LICENCIAS_ADEL_POS.md` (SHA-256 `4c9ca4f6…ef0`) e
     `INTEGRACION_ADEL_POS.md` (`137b89e6…8dfc`) de la misma etiqueta.
   - Idénticos byte por byte: `diff -r`/`cmp` contra el `git archive`, y el blob de git de cada uno de los 57 archivos
     (en el árbol y en el índice) contra el de la etiqueta. Sin CR ni cambios de fin de línea (`.gitattributes`).
   - `contracts/licencias/ORIGEN.md`: repositorio, etiqueta `v1.1.1` (objeto `414d1eed…`), commit `52537a23…`
     (02/12/2026, «Etapa 7, Fase 3: cierre de la etapa y versión 1.1.1»), copia del 02/12/2026 en la Fase A de la L2, que
     reemplaza a la `v1.0.0`, y la tabla de bytes y SHA-256 de los 57 archivos con el mismo formato: su comando de
     comprobación da 57 «OK».
   - `.prettierignore`: solo el comentario (ya no dice «v1.0.0»); las exclusiones de `.prettierignore` y `.editorconfig`
     ya cubrían las rutas, y `fmt-check` solo pasa `gofmt` por `backend/` (además, `gofmt -l` de
     `contracts/licencias/v1/verify/` no reporta nada). `format` no tocó ningún archivo copiado.
   - `vectors_test.go` y `licensetest/fixtures.go` exigen `fixture_version` `"1.1"` en el mismo commit.
2. **Verificador de funciones** (`edc0ba63`), tomado de la referencia `verify/license.go` y `verify/features.go`:
   - `backend/internal/licensing/verify.go:142` `openJWS(jws, typ)`: los pasos 1 a 4 de la §10 con el `typ` esperado
     (licencia o desbloqueo); devuelve también el `kid`.
   - `verify.go:286-295`: `feature_terms` se trata como `{}` en una licencia `"1.0"` (comparación exacta, como la
     referencia) y desde `"1.1"` es obligatorio y objeto (falta, `null` o lista → `invalid_content`); adentro nunca
     rechaza. `License.FeatureTerms`.
   - `backend/internal/licensing/features.go`: `FeatureTerm` (bien formada solo con exactamente `source` no vacía,
     `until` de la §3 y `grace_days` 0–30, C1 y C2 del Anexo C), `EvaluateFeature` (`features.go:105`) con los mismos
     motivos que la referencia (`active`, `grace`, `license_revoked`, `license_expired`, `not_in_features`,
     `without_terms`, `malformed_terms`, `expired`), `FeatureCloud`, `FeatureSourcePlan`/`FeatureSourceAddon` y
     `FeatureTerm.GraceLimit()`.
   - Las licencias 1.0 se siguen aceptando (los 20 casos 1.0 y `legacy_compatibility`).
3. **Verificación pura del `.unlock`** (`33c36f7b`), `backend/internal/licensing/unlockverify.go` (el `unlock.go` de la
   L1 sigue: lo quita la Fase B):
   - `VerifyUnlock(jws, latest, usedIDs, localClock)` (`unlockverify.go:72`), en el orden de la referencia: `typ`
     `adelpos-unlock+jws`, encabezado exacto, llave de confianza del entorno y firma; contenido exacto de 10 campos con
     `schema_version` `"1.1"` (otra `1.x` → `invalid_content`, otra mayor → `incompatible_schema`); `product_id`;
     entorno de la llave; `server_id` e `installation_public_key`; `license_id` y `activation_id` de la licencia aceptada
     más reciente (`nil` → `other_activation`); `unlock_id` no usado (recibido como dato); hora local en
     `[issued_at − 10 min, expires_at)`.
   - `TrustedTimeAfterUnlock` (su `issued_at`, aunque sea menor). `Unlock.Kid` y `Unlock.SHA256` para la auditoría.
   - Constantes `UnlockJWSType`, `UnlockEarliness` y los motivos `ErrOtherActivation`, `ErrUnlockReused`,
     `ErrUnlockNotYetValid`, `ErrUnlockExpired`.
   - La herramienta de soporte de la L1 no pasa: el código de solicitud → `malformed_jws`; la respuesta firmada con la
     llave de soporte → `unknown_kid`; la misma firmada con una llave de licencias → `invalid_content`
     (`unlockverify_test.go`, sin usar el código de la L1, para que siga valiendo cuando la Fase B lo quite).
4. **`vectors_test.go`** con `fixture_version` `"1.1"` y todas las secciones, con sus conteos exactos: las 67 de la 1.0 y
   109 de la 1.1 (8 `feature_licenses`, 10 `feature_edge_licenses`, 6 `feature_negative_licenses`, 39
   `feature_cases`, 18 + 3 de `legacy_compatibility`, 1 `unlocks`, 23 `unlock_cases`, 1 `request_conflicts` con 4
   pasos); los 25 `cloud_charges` solo se cuentan (son del servidor). El contenido verificado se compara también en
   `features`, `schema_version` y las condiciones bien formadas (`source`, `until`, `grace_days`).
5. **Herramientas de prueba** (`d1e94a97`, decisión D-2: todas aquí):
   - `licensetest.Issue` (`issue.go`) firma `"1.1"` siempre con `feature_terms`, o `"1.0"` (`SchemaVersion`), y la
     función `cloud` con `CloudOptions{Source, Until, GraceDays}` (`issue.go:282`, valores por omisión de la §11.5: por
     plan `until` = `expires_at` y la tolerancia de la licencia; agregado u otro origen, 5 días; en perpetua `until` =
     emisión + 1 mes). Una `source` vacía o una tolerancia fuera de rango firman una condición mal formada.
   - Simulador (`server.go`): el desafío trae `server_time` (`server.go:521-529`); `SetChallengeTime` lo desfasa, lo fija o
     lo quita sin mover la hora de las licencias ni de las demás respuestas; `SetCloud` (`server.go:224`) agrega, cambia o
     quita `cloud` con una revisión nueva (el agregado sin `until` toma un mes, sin pasar del vencimiento); `Snapshot`
     informa `cloud_source`. La §8.7 **ya se cumplía** (la búsqueda del `request_id` va antes de verificar la prueba y
     de consumir el desafío): ahora hay una prueba paso por paso como `request_conflicts`.
   - Controles nuevos (`control.go`): `POST /_prueba/hora-desafio` (`{"desfase":"72h"}`, `{"instante":"<RFC 3339>"}`,
     `{"omitir":true}`, `{}` para volver) y `POST /_prueba/nube` (`{"license_key","origen","hasta","tolerancia"}`; sin
     `origen`, la quita; `hasta` en RFC 3339 o duración desde la hora del servidor).
   - `licensetest.IssueUnlock` (`unlock.go:89`) y la orden **`license-test unlock`** (`cmd/license-test/main.go:217`).
   - `license-test issue`: `--schema-version 1.1|1.0`, `--cloud plan|addon|<texto>`, `--cloud-until`,
     `--cloud-grace-days`.
   - `licensingtest` (`internal/licensing/licensingtest`): licencias 1.1 por omisión (o `SchemaVersion: "1.0"`), con
     `Claims.Cloud`; `SignUnlock(UnlockClaims)` (`licensingtest.go:364`) para la instalación y la licencia de la
     prueba (`LicenseID`/`ActivationID` exportados), con otro destinatario, fechas o una llave no confiable; ya no usa
     `licensing.EncodeSupportPublicKey` (la Fase B puede quitarla sin tocar `New`).

### Guía de uso para las fases B, C y E

```sh
# Licencia 1.1 con «Reportes en línea» por plan (suscripción que vence en 30 días) para un Go temporal
ADEL_TEST_MODE=1 license-test issue --identity <identity> --fixtures <vectors.json> \
  --type subscription --expires-at 30d --cloud plan
# Agregado en su tolerancia (until hace 2 días, 5 de tolerancia) y licencia 1.0
license-test issue --identity <identity> --cloud addon --cloud-until -2d --cloud-grace-days 5
license-test issue --identity <identity> --schema-version 1.0

# Desbloqueo de hora para la licencia vigente de esa instalación (lee identity/licencia/estado.json)
ADEL_TEST_MODE=1 license-test unlock --identity <identity> --fixtures <vectors.json> --output prueba.unlock
#   --issued-at <RFC 3339 | 2h | -1d>   --expires-at …   --unlock-id <uuid>
#   --case valid | other-installation | other-activation | expired | untrusted-key | altered | invalid-content
#   (o --server-id --public-key --license-id --activation-id en lugar de --identity)
```

La línea JSON de `unlock`: `{"event":"unlock","output":…,"license_id":…,"unlock_id":…,"issued_at":…,"expires_at":…,
"expected":…}`; `expected` es lo que respondería `VerifyUnlock` con la hora local real de ahora (`accepted` o el
motivo). «Repetido» se prueba importando el mismo archivo dos veces (o con el mismo `--unlock-id`).

| `--case`             | Qué tiene                                                            | Motivo de `VerifyUnlock` |
| -------------------- | -------------------------------------------------------------------- | ------------------------ |
| `valid`              | Instalación y licencia vigente; `issued_at` = ahora; 24 h            | `accepted`               |
| `other-installation` | Otro `server_id` y otra llave                                        | `other_installation`     |
| `other-activation`   | Otra `activation_id`                                                 | `other_activation`       |
| `expired`            | `issued_at` = ahora − 25 h                                           | `unlock_expired`         |
| `untrusted-key`      | Firmado con una llave que nadie conoce (`adelpos-test-no-confiable`) | `unknown_kid`            |
| `altered`            | Vencimiento cambiado a mano después de firmar                        | `invalid_signature`      |
| `invalid-content`    | Bien firmado con un campo de más (`motivo`)                          | `invalid_content`        |

Simulador (Playwright: `licenseServerControl` de `desktop/e2e/native-driver.ts`):
`/_prueba/hora-desafio {"desfase":"72h"}` (un desafío con la hora en el futuro, para la Fase C);
`/_prueba/nube {"license_key":"MNS-…","origen":"addon"}` y después «Buscar actualización» (Fase E).

### Decisiones propuestas

- **Una condición mal formada queda en cero** (`FeatureTerm{}`), mientras que la referencia conserva lo que pudo leer.
  No cambia ninguna evaluación (los 39 casos pasan) y evita que la Fase E muestre un `until` de una condición que no
  vale.
- **`Unlock` lleva `Kid` y `SHA256`**, y `openJWS` devuelve el `kid`: no son del contenido, pero la auditoría de la Fase B
  (D13 de la Fase 0) los pide. El orden y los motivos de la referencia no cambian.
- **`licensingtest` firma 1.1 por omisión**: todas las pruebas de Go de otros paquetes usan desde ahora licencias como las
  de la v1.1.1; la 1.0 sigue cubierta por los vectores y por `SchemaVersion: "1.0"`.
- **La prueba R1 «`schema_version` 1.7 con un campo desconocido»** (`review_r1_test.go:224-239`) ahora lleva
  `feature_terms`, y la misma sin él se rechaza: lo exige el contrato (`feature_terms` obligatorio desde la 1.1; vector
  `v1-2-without-feature-terms`). No es un cambio de comportamiento para las licencias reales: el servidor siempre lo
  firma.
- **Para la Fase B (observación, no decido)**: un `.unlock` editado a mano da `invalid_signature`, no `invalid_content`.
  Si la Fase B agrupa `invalid_signature` con «firma inválida» (D12 de la Fase 0), el texto «alterado» solo saldría con
  un archivo dañado o mal formado. Sugerencia: «alterado» para `invalid_signature` y los de contenido o formato, y
  «llave no confiable» para `unknown_kid` y `environment_mismatch`. `license-test unlock` fabrica los dos casos
  (`altered` e `invalid-content`).

### Pruebas

| Prueba                                                                                                                                                                                                     | Resultado                                                                                                                                                                                                                                                                                                                                                                                                                  |
| ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `diff -r`/`cmp` de la copia contra `git archive v1.1.1`, y blob de git de los 57 archivos (árbol e índice) contra la etiqueta                                                                              | Idénticos                                                                                                                                                                                                                                                                                                                                                                                                                  |
| Comando de comprobación de `ORIGEN.md` (`shasum -a 256 -c`)                                                                                                                                                | 57 «OK»                                                                                                                                                                                                                                                                                                                                                                                                                    |
| Verificador de referencia copiado (`go run -C contracts/licencias/v1/verify . ../fixtures/vectors.json`, `GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off`, Go 1.27.3 de `.tools`)                               | OK: 20 licencias, 17 negativos, 10 revisiones, 13 estados, 4 pruebas, 3 `.licreq`; de la V1.1: 8, 10, 6, 39, 21, 1, 23 y 1                                                                                                                                                                                                                                                                                                 |
| `TestContractVectors` (`internal/licensing`)                                                                                                                                                               | 176 casos (67 de la 1.0 y 109 de la 1.1) + 25 `cloud_charges` contados: pasa                                                                                                                                                                                                                                                                                                                                               |
| `ISO_TAG=A iso.sh go-unit` (vet normal e integración, `test -race` de todo el backend, compilación y vet para Windows)                                                                                     | Aprobado (41 paquetes con pruebas, `ok`)                                                                                                                                                                                                                                                                                                                                                                                   |
| `go test -race` de `./internal/licensing/...`, `./internal/licensetest/...` y `./cmd/license-test/...` (dentro de go-unit y aparte)                                                                        | Pasan, incluidas las nuevas: `TestVerifyUnlockRejectsTheL1SupportTool`, `TestVerifyUnlockKeepsTheLicenseUntouched`, `TestFeatureTermsAsSigned`, `TestFixtureSignsContractV11`, `TestIssueContractV11`, `TestIssueUnlockCases`, `TestSimulatedServerRequestConflict`, `TestSimulatedServerChallengeServerTime`, `TestSimulatedServerCloud`, `TestLicenseTestIssueCloud`, `TestLicenseTestUnlock` y `TestTestToolsNeverShip` |
| `go-int ./internal/licensing`                                                                                                                                                                              | Estado 0 (14 s)                                                                                                                                                                                                                                                                                                                                                                                                            |
| `go-int ./internal/apicontract` y `./internal/administration` (usan `licensingtest`, que ahora firma 1.1)                                                                                                  | Estado 0 (57 s y 309 s)                                                                                                                                                                                                                                                                                                                                                                                                    |
| `go-int ./internal/operations` con `ISO_RUN` = las tres pruebas que usan `licensingtest` (`TestReviewR2DefectClockLoweringIsNotAtomicWithItsAudit`, `TestStageL1LicenseGate`, `TestStageK1KitchenDisplay`) | Estado 0 (75 s)                                                                                                                                                                                                                                                                                                                                                                                                            |
| Playwright Chromium `workflow-stagel1-` con `ISO_LICENSE_SIM=1` (simulador 8304, sin activar 8305, Go 8301, vista previa 8303)                                                                             | 5 de 5 pasan (activación ×2, hora, avisos, cupos), 1,1 min                                                                                                                                                                                                                                                                                                                                                                 |
| `format`, `fmt-check`, `sync-check`                                                                                                                                                                        | Sin cambios en los archivos copiados; «All matched files use Prettier code style!»; «Metadatos coherentes»                                                                                                                                                                                                                                                                                                                 |
| `md5 -q docs/etapas/ETAPA_L2_LICENCIAS_V1_1.md` antes y después                                                                                                                                            | `0ab8633ab14a76c149337b83c97fe880` las dos veces                                                                                                                                                                                                                                                                                                                                                                           |

No verificado aquí: WebKit (Fase G), `go-int ./cmd/ad-el-pos-server` (no cambió nada que use; `license_test.go` de ese
paquete es unitario y pasó en go-unit), el resto de `go-int ./internal/operations`, Vitest, `cargo` y Android (sin
cambios de escritorio ni de las aplicaciones). No se llamó a `licensing.sicrat.com` ni se leyó el archivo de códigos.

### Commits

| Commit     | Título                                                                                              |
| ---------- | --------------------------------------------------------------------------------------------------- |
| `f3fec620` | copia exacta del contrato de licencias v1.1.1 (contracts/licencias/v1, contrato y guía) y ORIGEN.md |
| `edc0ba63` | verificador de funciones (contrato v1.1.1 §4 y §4.1)                                                |
| `33c36f7b` | verificación pura del desbloqueo de hora .unlock (contrato v1.1.1 §9.3)                             |
| `d1e94a97` | herramientas de prueba del contrato v1.1.1 (issue 1.1 con cloud, simulador y license-test unlock)   |
| `060ef171` | comentario del server_time omitido en el desafío del simulador                                      |

### Lo que no se hizo (de otras fases)

Aceptar el `.unlock` en el gestor, guardarlo, la ruta, quitar `unlock.go`/la herramienta (B); el `server_time` del
cliente (C); `license/status` con `cloud` (E); documentación (`INTEGRACION.md`, `CLAUDE.md`: G); versiones.
