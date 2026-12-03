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

- **L2-D9 · La Fase R se separó de la B** cuando el propietario quitó el límite de 2 agentes (02/12/2026): R retira la
  herramienta propia y la B solo agrega la importación del `.unlock`. Se aceptan sus decisiones propuestas: R-1 (el
  coordinador quitó `SupportKey`, `NewSupportKey` y `Respond` de `licensingtest` y los cascarones de
  `support_retired.go` al unir con la Fase A, y la guardia busca también esos nombres); R-2 (el comando de Rust
  `license_import_unlock_file` se quitó y la Fase B lo vuelve a agregar para el `.unlock`); R-3
  (`supportInstallationFault` se conserva para D-14); R-4 (los comentarios compartidos con la Fase C los termina la
  Fase G); R-5 (las pruebas R2-1 y R2-5 del desbloqueo viejo se fueron con él; sus equivalentes para el `.unlock` son de
  la Fase B); R-6 (las acciones `license.support_*` se quedan en `auditActions.ts` para leer la auditoría anterior);
  R-7 (una ruta `license/*` desconocida responde 404 en lugar de 400 `VALIDATION_ERROR`).
- **L2-D10 · Se aceptan las decisiones propuestas de la Fase C**: `unlock_required` = coincide y sigue detenido, con
  `replaced` siempre `false` y `previous_last_activity_time` conservado; el piso firmado se conserva; un `server_time`
  del desafío mal formado cuenta como ausente (`expires_at − 300 s`); cada comprobación se audita con `success` igual a
  `matches` y `license.clock_corrected` queda solo en las auditorías anteriores; `ReplaceTrustedTime` solo acepta el
  desbloqueo y la fuente `internet_check` solo se lee; en Playwright el reloj del Go compartido solo va hacia atrás.
- **L2-D11 · Se aceptan las decisiones propuestas de la Fase D**: «operar como caja» (L2-D2) es cobrar, devolver, los
  ingresos, retiros y gastos del turno y sus correcciones, los cortes parciales y abrir el cajón a mano (efecto
  `licenseseats.CashOperation`); no lo son corregir un pago (actúa sobre el turno del pago desde cualquier terminal),
  el tipo de cambio, los cargos y anular ajustes, ni el arqueo y el cierre del turno; la liberación de D-8 se calcula
  (la caja solo cuenta si la terminal no está revocada y sigue en la caja del turno), no se escribe; el `message` de Go
  del cupo de caja no cambia (Android lo comparte y no cambia de versión) y solo cambia el texto del escritorio; el
  código comercial respeta el `pattern` y el `maxLength` de 256 de `license_key`; `formatLicenseKey` sigue quitando
  espacios al escribir, sin pasar a mayúsculas con reglas de Unicode.

- **L2-D12 · Se aceptan las decisiones propuestas de la Fase E**: `license.cloud = {active, reason, source, until,
grace_days, grace_ends_at}` dentro de `license`, solo en `license/status` (no en `auth/me`, `restaurant/state` ni el
  resumen de la licencia, que Android lee); los datos de la condición en `null` si la función falta o está mal formada;
  `license.changed` también cuando la función cambia solo por el paso del tiempo (sin auditarlo como
  `license.state_changed`); la «hora no confiable» no apaga la función (la condición 2 de la §4.1 es el estado temporal
  de la §5.6, y la función todavía no se usa); el plan muestra «Incluido en el plan» sin fecha, también en su
  tolerancia, y «cerrada» es revocada por `deactivated` o `transferred`.
- **L2-D13 · Se aceptan las decisiones propuestas de la Fase B**: el orden de escritura del desbloqueo (1. la copia de
  la hora en la base; 2. `estado.json` en una sola escritura atómica con la hora nueva y el `unlock_id` usado, que es el
  punto de confirmación; 3. la fila de `app.license_used_unlocks`, que si falla queda pendiente y la completan `Flush`
  o `Load`); cada importación vuelve a leer la copia de la base y sin base no se acepta nada (503
  `LICENSE_STATE_NOT_SAVED`), y vale la unión de las dos copias; los motivos de L2-D8 más `other_license`,
  `not_activated` y `untrusted_key` (que incluye `environment_mismatch`); la auditoría `license.time_unlocked` y
  `license.time_unlock_rejected` con los datos del archivo, `kid`, `sha256`, la hora local y, en los rechazos, el
  motivo exacto; una importación a la vez en la ruta; `new_trusted_time` no va en la tabla (siempre es `issued_at`).
  **Límite conocido** (como R2-3 de la L1): quien borra `estado.json` y además vacía la tabla, o restaura una instantánea
  completa de la computadora, puede volver a usar el archivo dentro de sus 24 horas; solo vuelve a poner la hora en el
  mismo `issued_at`.
- **L2-D14 · Fase F**: se usaron identidades nuevas (`prueba` y `mensual`) en lugar de copias de las instancias de la
  L1, que quedaron intactas (una copia tendría el mismo `server_id` y la misma llave); la instancia `mensual` (con la
  Mensual activada para la lista del propietario) se conservó en `~/.adel-pos-dev/instancias-l2/` (0700) con su
  binario y sus ayudantes, para que un reinicio de la Mac no la pierda. `Load` no rellena `app.license_used_unlocks`
  desde `estado.json` en una base nueva: vale la unión de las dos copias (L2-D13), así que el `.unlock` sigue gastado.

- **L2-D15 · Revisión independiente** (sin hallazgos de severidad alta ni media): se aplican sus dos parches de
  severidad baja. **REV-1**: si `estado.json` se pierde después de un desbloqueo, la semilla de la auditoría (L1-D15) ya
  no vuelve a poner la hora en el futuro con la actividad que un `.unlock` aceptado ya corrigió (no pasa del mayor
  `previous_trusted_time` de `app.license_used_unlocks`); no abre ninguna puerta porque exige un desbloqueo firmado y
  aceptado. **REV-2**: `Manager.ReplaceTrustedTime` pasa a un archivo de pruebas y una guardia comprueba que en el código
  que se compila solo `AcceptUnlock` puede bajar la hora. Las observaciones O-1 a O-6 quedan como límites documentados:
  O-1 (una respuesta que repite la licencia instalada también sube la hora con su `server_time`; solo lo protege el
  TLS; es parte del riesgo de L2-D1), O-2 (las escrituras de la base con el candado del gestor tomado; ver la Fase X),
  O-3 (restaurar un respaldo hecho con la fecha adelantada vuelve a detener el sistema después de un desbloqueo: diseño
  de la R2 de la L1), O-4 (la ventana de 24 h permite atrasar la hora hasta el `issued_at` una vez, como el contrato),
  O-5 (`expires_at > issued_at` no se comprueba al verificar, como la referencia; la `0032` lo exige) y O-6 (la
  auditoría se confirma antes de aplicar, patrón R2-1).
- **L2-D16 · Lista del propietario (Fase F) completa** el 03/12/2026: el propietario agregó `cloud` (agregado) a la
  Mensual («Antojos Doña Chole») y la instancia mostró «Agregado activo hasta el 23 de diciembre de 2026 a las
  3:26 p.m.»; generó el `.unlock` y la instancia lo aceptó, se desbloqueó y lo rechazó la segunda vez; quitó `cloud` y
  la instancia volvió a «No incluido» (revisión 5); al final se liberó la Mensual (revisión 6, `revoked`/`deactivated`).
- **L2-D17 · Documentación y versión (Fase G)**: versión 0.19.0 (esquema 32, `min_client_versions` sin cambio,
  Android sin versión nueva); la lista de capacidades de `docs/API_V1.md` incluye también `kitchen-coverage-v1` y
  `table-unions-v1`, que faltaban desde la K1.1 y la M1; `CLAUDE.md` remite las cifras al avance. Quedan sin tocar, para
  no cambiar el código de las aplicaciones: la KDoc de `LicenseSummary.kt` («Hora del equipo incorrecta») y el texto del
  cupo de caja de `LicenseMessages.kt` (L2-D11).
- **L2-D18 · Fase X** (dos fallas de las uniones, cada una demostrada antes de corregirla): (1) el 503
  `LICENSE_STATE_NOT_SAVED` al importar una licencia era una espera circular que ya existía desde la L1: el gestor
  escribía en la base con su candado tomado por el pool de las peticiones, y las peticiones esperaban ese candado con
  una conexión tomada; con todas las conexiones ocupadas, todo el servidor se detenía 5 s. El gestor usa ahora su propio
  pool de 3 conexiones (`licensing.OpenPoolProbe`, en `serveHTTP`: `serve` y el `host` de macOS y Windows), con la misma
  configuración y sin cambiar el orden ni la atomicidad de sus escrituras; `TestManagerWritesDoNotWaitForRequestConnections`
  lo prueba. Atiende también la observación O-2 de la revisión. (2) `workflow-stage9g-two-terminals` tenía una carrera
  de la propia prueba (también en la 0.18.0): «Conservar mis productos nuevos» podía llegar antes de que la terminal A
  recibiera por su canal de eventos (cada 750 ms) la cuenta que guardó B; la prueba ahora espera esa revisión. Las
  corridas largas de la Fase X durante la noche no valen (la Mac se durmió); la regresión final corre con `caffeinate`.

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

## Fase C · La hora: `server_time` solo como aviso (02/12/2026)

Árbol `$SP/wt/l2-c`, rama `etapa-l2-c` (desde `473c67b7`), `ISO_TAG=C`, puertos 8341–8346. Manda **L2-D1**; también
D-5, D-9 y D16/D17 de la Fase 0. Contrato v1.1.1 §5.6, §6 y §8.1; guía §6 y §6.1.

### Qué se hizo

**Fuentes de la última hora confiable (L2-D1).**

- El cliente lee el `server_time` **del desafío** (`challengeResponse.ServerTime`,
  `backend/internal/licensing/client.go:720`). Es opcional: un servidor 1.0 no lo envía y una forma inválida no cambia
  el desafío. Solo lo lee `Client.ServerTime` (`client.go:405`); nunca llega a `ObserveTime`.
- El `server_time` de una respuesta correcta de activar, transferir, consultar o liberar, con su licencia verificada y
  aceptada, sigue subiendo la hora (`acceptResponse`, `client.go:487`, sin cambios; comentario con L2-D1). El de una
  licencia rechazada, no.
- El `issued_at` de las licencias aceptadas y la actividad local siguen igual (D18).
- **Nada la baja salvo el desbloqueo**: `ReplaceTrustedTime` solo acepta `ReplaceBySupportUnlock`
  (`manager.go:826`). La Fase B lo usará para el `.unlock` (fuente `support_unlock`, D-3). Se quitó
  `ReplaceByInternetCheck`.
- **Instalaciones que ya bajaron su hora con la L1** (D16): la fuente `internet_check` queda como
  `legacyInternetCheckSource` (`manager.go:60`), solo para leer. Está en `knownTrustedSources`, así que la copia de la
  base la conserva (la CHECK de la 0028 la permite). No se reescribe nada: ni `estado.json` ni la copia de la base, y la
  semilla de la auditoría no la vuelve a subir. Sin migración.

**«Comprobar la hora con internet» solo compara y avisa (D-9).**

- `Client.ServerTime` pide **un solo desafío**, que no se usa: `refresh` con activación y `activate` sin ella o con la
  instalación copiada. Lee su `server_time` o, si falta o no tiene forma válida, `expires_at − 300 s`
  (`ServerTimeFromChallenge` / `ServerTimeFromChallengeExpiry`). Ya no hace la consulta de actualización, así que no
  instala revisiones ni sube la hora con su respuesta.
- `completeTimeCheck` (`backend/internal/administration/license_clock.go:198`) ya no escribe la hora:
  - **No coincide** (± 10 min): `409 LICENSE_TIME_MISMATCH` con la hora del servidor, como antes.
  - **Coincide**: `200` con `matches: true`, `replaced: false` (siempre) y el campo nuevo `unlock_required`, que es
    `matches && clock.blocked` (`:220`). Conserva `server_time`, `server_time_text`, `previous_last_activity_time` (la
    hora confiable, que no cambió) y `clock`.
  - Se conserva el piso firmado: un `server_time` anterior al `issued_at` de la licencia vigente menos 10 min responde
    `502 LICENSE_RESPONSE_INVALID`.
  - La auditoría es `license.clock_internet_check`, con `success = matches` y `matches`, `blocked` y
    `unlock_required` en los detalles. Ya no hay `license.clock_corrected`, `futureOperations` ni el `Flush` previo.
    La ruta y su capacidad no cambian (es local).
- **«Hora no confiable»** (D17, D-5): mismo bloqueo, misma puerta y mismas operaciones (también cobrar). Sin `state`
  nuevo y sin cambiar los textos visibles de la L1 v2. Se renombró en comentarios de Go (`clock.go`, `operations.go`,
  `license_gate.go`, `license_monitor.go`), en el comentario de `LicenseClock` de `desktop/src/services/license.ts`, en
  la descripción de `LicenseClock` de `openapi.json` y en el punto `SYSTEM_CLOCK_INVALID` de `docs/API_V1.md`.

**Escritorio.**

- `ClockBlockPage.tsx`, paso 2 de «Cómo resolverlo»: el resultado queda a la vista.
  - Si coincide y sigue detenido, un aviso (`role="alert"`, el estilo del de la hora que no coincide):
    «La hora de esta computadora es correcta: coincide con la de internet. El sistema sigue detenido porque la última
    actividad quedó registrada con una fecha adelantada. Para quitar el bloqueo hace falta un archivo de desbloqueo de
    soporte: comunícate con soporte.»
  - Si ya no está detenido, el mensaje de éxito «La hora de esta computadora coincide con la de internet. El sistema
    ya funciona con normalidad.», sin decir que «se desbloqueó».
  - Si no coincide, la hora de internet, como antes.
- Los textos y `clockCheckNeedsUnlock` están en `license.ts`, en un bloque propio junto a `clockWhatHappened`.
  `clockCheckNeedsUnlock` usa `unlock_required` y, si falta, `clock.blocked`.
- En `licenseOperations.ts`, `TimeCheck` tiene `unlock_required?`.
- No se tocó nada del desbloqueo de soporte: el estado `unlockNeeded` va antes de `mismatch` para no quedar junto a la
  línea `support` que quita la Fase R.

**Documentación.** En `docs/API_V1.md` hay una subsección nueva, «"Comprobar la hora con internet" desde la etapa
L2», al final de la sección de la licencia, solo de esa ruta.

### Decisiones propuestas

1. **`unlock_required` en la respuesta 200** de `license/time-check`, igual a `matches && clock.blocked`.
   `replaced` siempre es `false` y `previous_last_activity_time` se conserva con la hora actual, por compatibilidad.
   Por qué: la Fase 0 lo propuso así y el escritorio de la computadora principal viaja en el mismo `.pkg`.
2. **Se conserva el piso firmado** (`LICENSE_RESPONSE_INVALID`), aunque ya no se baje nada. Por qué: así no se
   aconseja corregir el reloj a una hora que el propio servidor contradice con una licencia firmada.
3. **Un `server_time` del desafío con forma inválida cuenta como ausente**: se usa `expires_at − 300 s` y queda
   `license_server_invalid_server_time` en la bitácora. No invalida el desafío para activar, consultar o liberar.
   Por qué: es solo orientativo (§8.1) y un cliente 1.0 lo ignora.
4. **Auditoría** de cada comprobación: `license.clock_internet_check` con `success = matches`.
   `license.clock_corrected` ya no se escribe; su etiqueta en `desktop/src/services/auditActions.ts` se queda para los
   registros anteriores.
5. **`ReplaceTrustedTime` solo con `ReplaceBySupportUnlock`**, e `internet_check` solo para leer.
6. **El aviso «hace falta un archivo de desbloqueo» pide «comunícate con soporte»**, porque el botón de importar
   todavía no existe. La Fase B puede agregar «o impórtalo con "Importar archivo de desbloqueo"» cuando ponga el
   botón.
7. **En `workflow-stagez-l2-clock` el reloj del Go compartido solo va hacia atrás, no se activa en línea con el
   simulador y no se adelanta su hora.** Si el reloj se adelanta, o si una consulta aceptada llega con la hora del
   simulador adelantada (L2-D1), sube la última actividad del Go compartido y detiene las especificaciones siguientes.
   La hora de internet se mueve solo con el `server_time` del desafío, con `/_prueba/hora-desafio` de la Fase A. Así,
   «coincide» en el paso 3 solo sale si se lee el `server_time`: el simulador sigue con la hora real. El paso 1 usa
   `{"omitir": true}`, el camino de un servidor 1.0. Por el piso firmado, la licencia se instala con `--issued-at -1d`.

### Commits (rama `etapa-l2-c`)

- `f44cdeef` el `server_time` del desafío solo como aviso y «Comprobar la hora con internet» que solo compara (Go y
  sus pruebas)
- `827432a7` la pantalla de la hora dice qué hacer después de «Comprobar la hora con internet» (escritorio y Vitest)
- `aed4a984` `license/time-check` en `API_V1.md` y «Hora no confiable» en la descripción de `LicenseClock`
- `3eb6bc72` Playwright `workflow-stagez-l2-clock` y el paso 5b de `workflow-stagel1-clock`
- `4054e40a` unión de `etapa-l2` (Fase A)
- `64bb85af` la especificación mueve el `server_time` del desafío con `/_prueba/hora-desafio`

### Archivos

- Go:
  - `backend/internal/licensing/client.go`, `status.go`, `manager.go`, `clock.go`, `datapresence.go` y
    `operations.go` (comentarios);
  - `backend/internal/administration/license_clock.go`, `license_gate.go` y `license_monitor.go` (comentarios).
- Pruebas de Go:
  - nuevas: `licensing/client_time_test.go` (con un servidor httptest propio que cambia el `server_time`),
    `licensing/clock_l2_test.go` y `administration/license_clock_l2_acceptance_test.go`;
  - ajustadas: `licensing/client_test.go` (solo `TestClientServerTime`), `manager_test.go`,
    `review_r2_fixes_test.go`, `review_r2_fixes_unix_test.go`, `store_unix_test.go`,
    `datapresence_integration_test.go`, `administration/license_clock_acceptance_test.go`,
    `operations/stagel1_license_gate_test.go` (subprueba de la §6.3) y
    `operations/review_r2_clock_integration_test.go` (subprueba de la §6.3).
- Escritorio: `desktop/src/pages/license/ClockBlockPage.tsx`, `desktop/src/services/license.ts`,
  `desktop/src/services/licenseOperations.ts` y la prueba nueva `desktop/src/pages/stageL2Clock.test.tsx`.
- Playwright: la especificación nueva `desktop/e2e/workflow-stagez-l2-clock.spec.ts` y el paso 5b de
  `desktop/e2e/workflow-stagel1-clock.spec.ts`.
- Documentación: `docs/API_V1.md` y `backend/internal/apicontract/openapi.json` (solo la descripción de
  `LicenseClock`).

### Pruebas (lo que realmente se ejecutó)

| Prueba                                                                                                                                                   | Resultado                                                                                                                                   |
| -------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------- |
| `go-unit` (vet normal e integration, `test -race`, build y vet de Windows)                                                                               | Aprobado                                                                                                                                    |
| `go-int ./internal/licensing`                                                                                                                            | OK (21 s)                                                                                                                                   |
| `go-int ./internal/administration` (todo el paquete)                                                                                                     | OK (332 s)                                                                                                                                  |
| `go-int ./internal/administration`, `ISO_RUN=TestStageL2TimeCheckOnlyWarns\|TestStageL1LicenseNoticesAndTimeCheckWithLicenseServer`                      | OK                                                                                                                                          |
| `go-int ./internal/operations`, `ISO_RUN=TestStageL1LicenseGate\|TestReviewR2DefectClockLoweringIsNotAtomicWithItsAudit`                                 | `TestStageL1LicenseGate` OK. La R2 falló la primera vez por un error de la prueba: comparaba `estado.json` sin guardar antes. Corregida, OK |
| Mutación: `activateOrTransfer` con el `server_time` del desafío como hora confiable                                                                      | `TestL2ChallengeServerTimeNeverFeedsTrustedTime` falla, como debe (revertido)                                                               |
| Vitest completo (`tsc` + 113 archivos, 1080 pruebas)                                                                                                     | OK                                                                                                                                          |
| Playwright Chromium y WebKit: `workflow-stagez-l2-clock` y `workflow-stagel1-clock`, antes de unir la Fase A (simulador sin `server_time` en el desafío) | 2 pasan en cada motor                                                                                                                       |
| Unión de `etapa-l2` (`141f7267`, con la Fase A) en `etapa-l2-c` (`4054e40a`, sin conflictos)                                                             | OK                                                                                                                                          |
| Después de unir: `go build`, vet con integración, `go test` de `licensing`, `licensetest` y `cmd/license-test`                                           | OK                                                                                                                                          |
| Después de unir: `go-int ./internal/licensing` y las pruebas de la hora de `administration` y `operations` (`ISO_RUN` de arriba)                         | OK                                                                                                                                          |
| Después de unir: Playwright Chromium y WebKit, `workflow-stagez-l2-clock` (ya con `/_prueba/hora-desafio`) y `workflow-stagel1-clock`                    | 2 pasan en cada motor                                                                                                                       |
| `format`, `fmt-check` y `sync-check`                                                                                                                     | OK                                                                                                                                          |
| md5 de la especificación, antes y después                                                                                                                | `0ab8633ab14a76c149337b83c97fe880` las dos veces                                                                                            |
| `git merge-tree` contra una simulación aproximada del retiro de R                                                                                        | Choca solo `license_clock.go`, en dos lugares triviales (ver abajo)                                                                         |

**No verificado o pendiente.**

- **Después de unir la Fase A no se repitieron** `go-unit`, Vitest ni `go-int` completo de `administration`. Antes de
  unir pasaron enteros. Después de unir solo se repitió lo de la hora: la Fase A no toca estos archivos.
- No se corrieron:
  - `cargo`: no cambió Rust;
  - `build` aparte: lo compiló el servidor web de Playwright;
  - `go-int ./cmd/ad-el-pos-server`: no cambió el arranque;
  - el paquete `operations` completo: solo sus dos pruebas de la hora;
  - Android: sin cambios.

### Para la unión y la Fase G

- **Choques esperados con R** en `backend/internal/administration/license_clock.go`. Las dos ramas borran código
  vecino, así que se resuelven borrando las dos partes:
  1. el bloque `const` de las acciones: C quita `timeCorrectedAction` y R, las de soporte;
  2. el final del archivo: C quita `futureOperation*` y R, `supportRequest…supportUnlockFault`.
- **Comentarios que todavía describen la baja de la L1** y que hay que reescribir al unir con R:
  - el encabezado de `license_clock.go` (líneas 13–30);
  - el de `operations/review_r2_clock_integration_test.go` (16–34; se dejaron así para no chocar con R);
  - en `docs/API_V1.md`, el punto viejo de las rutas del escritorio (líneas 1281–1291), que sigue diciendo que la
    comprobación que coincide baja la hora. La subsección nueva aclara que la reemplaza.
- **Para la Fase G** (documentación que esta fase no toca):
  - `docs/licencias/INTEGRACION.md`: 144, 146, 158–160, 274 y 361, sobre la baja con «Comprobar la hora» y el nombre
    «Hora del equipo incorrecta»;
  - `docs/licencias/DESBLOQUEO_SOPORTE.md`: 16 y 52–53 (lo reescribe R);
  - `CLAUDE.md`: 613 y 887;
  - `docs/API_V1.md`: 906 y 989;
  - comentarios de la Fase D: `licenseseats/seats.go:132`, `licenseseats/store.go:68`,
    `licenseseats/clock_jump_integration_test.go:18,134` y `administration/license_seats_clock_test.go:12,24`;
  - la KDoc de Android `android-core/.../LicenseSummary.kt:23`, sin cambio de código.
- **Para el revisor independiente.** Debe mirar:
  - `client.go`: que el `server_time` del desafío nunca llegue a `ObserveTime` ni a nada persistente (solo a la
    respuesta y a la auditoría) y que `ServerTime` nunca llame a `refresh`;
  - `completeTimeCheck`: que no escriba la hora por ningún camino;
  - `ReplaceTrustedTime` con un solo motivo;
  - que una instalación con `internet_check` arranque, guarde y suba sin reescribirse (`TestL2LegacyInternetCheckTimeIsKept`).
  - **El riesgo que deja L2-D1**: una respuesta de activar, consultar o liberar con TLS comprometido y una licencia
    válida puede adelantar la hora. Se resuelve con el `.unlock` y queda como propuesta para la V1.2 del contrato.

## Fase D · `request_id`, estados, cupos y código comercial

Árbol `$SP/wt/l2-d`, rama `etapa-l2-d` (desde `473c67b7`), `ISO_TAG=D`, puertos 8311–8316. En paralelo con la Fase A.
Sin migración, sin capacidad nueva, sin lock nuevo y sin cambios en Android. Las rutas son relativas a la raíz del
repositorio; `archivo:línea` se refiere a la punta de `etapa-l2-d`.

Commits (sin líneas de atribución):

- `002fb2fe` etapa L2 fase D: pruebas del request_id por desafío, los reintentos con el mismo cuerpo y REQUEST_CONFLICT
  (§8.7)
- `5598c9a4` etapa L2 fase D: la columna «Hora no confiable» de la §6 v1.1.1, operación por operación, y el desbloqueo
  de hora en todos los estados
- `23ce7786` etapa L2 fase D: cada terminal que cobra o registra efectivo sobre un turno compartido ocupa su propio
  cupo de caja (L2-D2), y la caja deja de contar al revocar la terminal o al dejar su caja (D-8)
- `cd7c0759` etapa L2 fase D: el código comercial se valida exactamente con el pattern y el maxLength de license_key del
  contrato v1.1.1, en Go y al escribirlo en el escritorio (D-13)
- `53d17f1a` etapa L2 fase D: Playwright de la caja por terminal al cobrar en otra terminal del mismo turno (prueba
  n.º 23 de la guía)

### 1. `request_id` y reintentos (§8.7, B9; D23 de la Fase 0)

**AD-EL POS ya cumplía; no cambió código.** Se comprobó en todos los caminos y se agregaron las pruebas:

- **Activar, transferir, consultar y liberar** (`backend/internal/licensing/client.go`): cada operación pide **un**
  desafío y arma **un** cuerpo con un `request_id` nuevo (`newRequestID`, UUID v4 en minúsculas); los reintentos de
  `post` (red, TLS, plazo, `TEMPORARY_UNAVAILABLE` y `RATE_LIMITED` con `Retry-After` ≤ 5 s) reenvían ese mismo cuerpo.
  Nunca se pide otro desafío dentro de una operación.
- **La consulta diaria** (`worker.go`, `RunBackground`) llama a `Refresh`: cada vuelta es una operación nueva.
- **«Comprobar la hora con internet»** (`ServerTime`): con activación es un `Refresh` (mismas reglas); sin ella, solo un
  desafío, que no lleva `request_id`. (La Fase C cambia este camino; la prueba no depende de cuál use.)
- **El `.licreq`** (`offline.go`): cada solicitud lleva un `request_id` nuevo y su `created_at`; un mismo archivo enviado
  dos veces es idéntico. Ya lo prueba `TestManagerOfflineRequests` (`offline_test.go:75`).
- **`409 REQUEST_CONFLICT`**: el cliente lo devuelve como `*ServerError{Code: REQUEST_CONFLICT}` sin reintentar (no está
  en `retryWait`) y sin instalar nada; la API lo publica como `502 LICENSE_SERVER_ERROR` con `details.server_code` y su
  texto propio («El servidor de licencias rechazó la operación. Inténtalo de nuevo; si sigue igual, comunícate con
  soporte.», `administration/license.go:577`; el escritorio arma el mismo por el código, `license.ts`). El `message` del
  servidor de licencias nunca se conserva. «Inténtalo de nuevo» es otra operación: otro desafío y otro `request_id`.

Pruebas nuevas (`backend/internal/licensing/client_request_id_test.go`): un servidor `httptest` propio
(`contractRecorder`) delante del simulado de `licensetest` guarda cada petición **tal como llegó** (byte por byte) y
puede perder una respuesta o responder un error con un `message` en inglés; el simulado firma con las llaves de
`vectors.json` y aplica la regla de los reintentos (mismo `request_id` con otro contenido → `REQUEST_CONFLICT`).

- `TestClientRequestIDPerChallenge`: activar, volver a activar, consultar dos veces, la hora, `ACTIVATION_LIMIT`,
  transferir, el cierre de la anterior, la consulta diaria (`RunBackground` con esperas cortas) y liberar. Sobre todas
  las peticiones: cada desafío tiene un solo cuerpo y un solo `request_id`, ninguno se repite entre desafíos, y el
  simulado nunca respondió `REQUEST_CONFLICT` ni una respuesta guardada. Con un `request_id` fijo a propósito (mutación
  temporal de `client.go`, revertida) la prueba falla.
- `TestClientRetryKeepsTheSameBodyAndRequestID`: la respuesta perdida de activar, consultar, transferir y liberar se
  recupera con el mismo cuerpo byte por byte, sin otro desafío, y recibe la respuesta guardada; una falla temporal y un
  `Retry-After` de 2 s, tres intentos con el mismo cuerpo.
- `TestClientRequestConflictIsNotRetried`: `REQUEST_CONFLICT` en activar, consultar y liberar: una sola petición, el
  código propio, sin el `message`, la licencia instalada sin cambios; el siguiente intento lleva desafío y `request_id`
  nuevos.
- `TestRequestConflictKeepsItsOwnText` (`administration/license_contract_v11_test.go`): el 502 y su texto.

### 2. Estados (§6 v1.1.1)

**La tabla coincide fila por fila; no cambió código.** `licensing/operations.go` (filas F1 a F8) y la puerta
(`administration/license_gate.go`) ya daban lo que pide la v1.1.1 en los seis estados (lo prueba
`TestOperationTableOfTheContract`). La columna nueva **«Hora no confiable»** (B4) es en AD-EL POS la protección de la
hora (`clock.blocked` y `409 SYSTEM_CLOCK_INVALID`, sin un `state` nuevo ni cambio de nombre visible, L2-D6 y D-5), que
la puerta revisa **primero** en toda operación que registra con fecha (`Dated`): así tiene prioridad sobre los demás.

| Fila de la §6                                     | «Hora no confiable»     | AD-EL POS                                                                                                                                                                                                                           |
| ------------------------------------------------- | ----------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Crear pedidos                                     | No                      | `RowCapture`, siempre `Dated`                                                                                                                                                                                                       |
| Cobrar, cancelar y descontar                      | **No** (también cobrar) | `RowCaptured`, siempre `Dated`                                                                                                                                                                                                      |
| Abrir turno                                       | No                      | `RowOpenShift`, `Dated`                                                                                                                                                                                                             |
| Cerrar turno y corte                              | No                      | `RowCloseShift`, `Dated` (con el efectivo del turno y abrir el cajón)                                                                                                                                                               |
| KDS: mostrar pedidos ya enviados                  | Sí                      | `RowKitchen`: leer, entrar a Preparación y conectar la pantalla de cocina sin fecha; marcar y avanzar con fecha (L1-D14)                                                                                                            |
| Reportes, historial y respaldos                   | Sí                      | `RowRecords`, nunca `Dated`                                                                                                                                                                                                         |
| Administración                                    | No                      | `RowAdministration`, siempre `Dated`                                                                                                                                                                                                |
| Activar, transferir, renovar o importar un `.lic` | Sí                      | `RowLicense`, nunca `Dated`, se permite en todos los estados                                                                                                                                                                        |
| **Importar un desbloqueo de hora** (fila nueva)   | Sí                      | Toda ruta `license/*` es `RowLicense`: la ruta del `.unlock` de la Fase B pasa la puerta en todos los estados, también con la hora no confiable. En «Sin activar» (celda «—») la rechazará la propia ruta, porque no hay activación |

`TestUntrustedClockColumnOfTheContract` (`administration/license_contract_v11_test.go:42`) lo comprueba operación por
operación sobre las 424 del puente del escritorio, del contrato `openapi.json` y de las rutas locales (la lista
`localRoutes` de `license_gate_test.go`, a la que la Fase B agregará la suya), con cobrar y devolver por nombre y dos
nombres posibles de la ruta del `.unlock`.

### 3. Cupos de caja (§7 v1.1.1, B6; L2-D2 y D-8; D19 y D20 de la Fase 0)

**Qué cambió**:

- **Efecto nuevo `licenseseats.CashOperation`** (`backend/internal/licenseseats/operations.go:25`): la terminal **opera
  como caja** sobre el turno activo de su caja física. Lo clasifica `ForOperation` (`operations.go:104-110`):
  - `POST payments/accounts/{id}/payments` (registrar un cobro) y `…/refunds` (devolver);
  - `POST payments/shifts/{id}/income`, `withdrawals`, `expenses`, `corrections` y `partial-cuts` (`cashMovement`);
  - `POST payments/cash/open-drawer` (abrir el cajón a mano).
    Ocupa el cupo de caja **de esa terminal** (o lo conserva si ya lo tiene), aunque el turno o el cajón sean compartidos,
    y deja de ser comandero. Sin turno activo en su caja no pide nada. **No piden cupo de caja**: entregar, la precuenta y
    los documentos, cancelar, descontar y los cargos, anular un ajuste, corregir un pago, el tipo de cambio, el arqueo y
    el cierre del turno (lo prueba `TestForOperation`).
- **`Manager.CashOperation`** (`licenseseats/store.go:216`) y `claimRegister` (`:226`), que también usa `Capture`: el
  mismo `claim` atómico con 7820148311.
- **`withSeats`** (`administration/license_seats.go:52`) aplica `CashOperation` como la captura y abrir turno: después
  del manejador, con 7820148311 como último lock y sin publicar nada con él tomado; sin cupo, `409
LICENSE_SEAT_UNAVAILABLE` (`cash_registers`, `in_use`, `limit`) y la transacción se revierte entera (ni el cobro, ni el
  movimiento, ni la clave de operación); una operación ya registrada no vuelve a pedir cupo; los errores propios de la
  operación (sin turno, cajón sin configurar, efectivo insuficiente…) van antes.
- **La caja deja de contar** (D-8, `inUseCondition`, `licenseseats/store.go:31`): además de con el turno activo, solo
  mientras la terminal **no está revocada** y **sigue en la caja física del turno**. Es derivado, como el resto del
  conteo: revocar no escribe nada y el barrido de la siguiente asignación borra la fila. Una terminal revocada no vuelve,
  y Terminales no deja cambiar de caja a una terminal con el turno de su caja activo (`SHIFT_OPEN`), así que una fila
  que dejó de contar no vuelve a contar sin pasar por el límite. «Liberar cupo» sigue sin liberar la caja.
- **Quien ya tiene su cupo lo conserva** y una licencia con menos cajas no interrumpe a nadie (el `held` de `claim`).
- **Texto del escritorio** (`desktop/src/services/license.ts:400`): «No hay cupo de caja libre (1 de 1 en uso): cada
  terminal que trabaja como caja ocupa uno. Usa una terminal que ya sea caja o cierra un turno de caja.» (antes: «… Se
  libera al cerrar un turno de caja.»). El `message` de Go no cambió (lo comparte Android, que no cambia).
- **Documentación**: `docs/API_V1.md` (fila `cash_registers` de «Cupos de la licencia» y qué ocupa cupo; las rutas de
  cobro son del escritorio y no están en `openapi.json`, así que el contrato v1 no cambia) y los comentarios de
  `seats.go`, `store.go`, `operations.go`, `license_seats.go` y `devices.go`.

**Pruebas**: `licenseseats/cash_operation_integration_test.go` (`TestCashOperationSeats`: la segunda terminal del mismo
turno sin cupo, dos cajas, la terminal que pasa de comandero a caja, licencia con menos cajas, revocar, dejar la caja y
volver, cerrar el turno; `TestCashOperationSeatIsAtomic`: ocho terminales cobran a la vez por el último cupo, gana una);
`administration/license_cash_seats_acceptance_test.go` (`TestStageL2CashSeatsPerTerminal`, por la API real con la
licencia firmada y `LicenseSeats` como en `main.go`: prueba n.º 23, el error del cajón antes que el cupo, más y menos
cajas, revocar la segunda y la que abrió el turno, `SHIFT_OPEN` y cerrar desde otra computadora);
`operations/stagel1_seats_test.go` actualizado (la terminal compañera ya no cobra ni registra efectivo sin cupo; la caja
sí); la prueba de completitud (`license_gate_test.go`) acepta `CashOperation` solo en las filas de cobrar y de cerrar
turno.

### 4. Código comercial (§8.3, B7 y C8; D22 de la Fase 0)

- **Go** (`backend/internal/licensing/keyformat.go:44`): `NormalizeLicenseKey` acepta exactamente el esquema de
  `license_key` de `contracts/licencias/v1/openapi.yaml`: el `pattern` (`LicenseKeyPattern`, sin cambios) y `maxLength` 256. Antes aceptaba cualquier espacio de Unicode en los extremos (`strings.TrimSpace`: tabulador, salto de línea,
  espacio de no separación, espacio ideográfico) y mayúsculas de Unicode (`strings.ToUpper`: «ſ» → «S»). Se sigue
  enviando normalizado («K7M-9R3X-6TVP-8CHD»). El comentario decía «sin 0, 1, I, L, O ni U»: la U sí es del alfabeto;
  corregido.
- **Escritorio** (`desktop/src/services/license.ts:434-506`): `licenseKeyProblem` devuelve `null` exactamente cuando el
  texto cumple el mismo `pattern` (`licenseKeyPatternSource`) y mide hasta 256; si no, explica el problema (símbolo que no
  es del alfabeto, espacio que no va, faltan o sobran caracteres, guiones fuera de lugar). El texto decía «(los códigos no
  llevan 0, 1, I, L, O ni U)»: ahora «… 0, 1, I, L ni O». `formatLicenseKey` sigue ordenando lo que se escribe (quita
  espacios y guiones y los pone en su lugar), pero solo pasa a mayúsculas las letras ASCII: «ſ» ya no se vuelve «S» y se
  señala.
- **Pruebas**: `licensing/keyformat_test.go` (el `pattern` es el del contrato v1.1.1 y, cuando la copia del repositorio
  lo trae, el de `openapi.yaml`; el alfabeto es exactamente la clase del `pattern`; 34 casos de borde contra el
  `pattern` + `maxLength`; con el `keyformat.go` anterior fallan 9) y `desktop/src/services/licenseKeyPattern.test.ts`
  (31 casos en Vitest, más los mensajes y el formateo).
- La copia de `openapi.yaml` en esta rama es todavía la v1.0 (sin `pattern`): las dos pruebas aceptan solo ese caso sin
  comparar con el archivo y, al unirse con la Fase A (v1.1.1), comparan con el `pattern` del archivo. Se comprobó la
  lectura contra el `openapi.yaml` de la v1.1.1 de `$SP/l2/licencias` (coincide).

### Decisiones propuestas

- **Decisión propuesta · Qué es «operar como caja» (alcance de L2-D2).** Ocupan el cupo de caja: registrar un cobro,
  devolver, ingresos, retiros, gastos, sus correcciones, cortes parciales y abrir el cajón a mano, siempre sobre el turno
  activo de la caja de esa terminal (los manejadores ya exigen que el turno sea el de su caja: `usableShiftFor`,
  `operableShift`, `deviceRegister`). **No** lo ocupan: corregir un pago (actúa sobre el turno del pago, desde cualquier
  terminal y con autorización), el tipo de cambio del turno (un ajuste del administrador), los cargos y anular ajustes
  (como descontar), el arqueo y el cierre (el contrato permite cerrar desde otra computadora y cerrar libera). Porqué:
  la §7 cuenta a la terminal «que cobra sobre el mismo turno o el mismo cajón»; devolver y el efectivo del turno mueven
  dinero de ese cajón desde esa terminal; lo demás no la convierte en caja.
- **Decisión propuesta · La liberación por D-8 es derivada.** La fila de caja cuenta solo si la terminal no está
  revocada y sigue en la caja del turno; no se escribe nada al revocar (ni lock nuevo, ni cambio en `revokeDevice` más que
  su comentario). Porqué: el conteo de cupos ya es derivado (L1-D13) y así no hay una escritura más con 7820148311 en
  Terminales.
- **Decisión propuesta · El `message` de Go del cupo de caja no cambia; cambia el texto del escritorio.** Porqué:
  Android (`LicenseMessages.kt`) tiene el mismo texto y no cambia de versión en esta etapa (no cobra); el escritorio arma
  el suyo por el código.
- **Decisión propuesta · El código comercial respeta también `maxLength` 256** del esquema, no solo el `pattern`.
  Porqué: D-13 pide validar «exactamente» como el esquema de `openapi.yaml`; con un texto que cumple el `pattern` (ASCII)
  bytes y caracteres son lo mismo.
- **Decisión propuesta · `formatLicenseKey` sigue quitando cualquier espacio** (también de Unicode) mientras se escribe.
  Porqué: lo que valida `licenseKeyProblem` y lo que se envía es siempre el texto ya ordenado, que cumple el `pattern`; un
  espacio de no separación pegado desde un correo no debe dejar un código bien escrito como inválido. Lo que ya no hace es
  pasar a mayúsculas con las reglas de Unicode. Go, la autoridad, valida exactamente.

### Para el coordinador y la Fase G

- **`CLAUDE.md`** (Fase G): en «Licencia (etapa L1…)» y en «Reglas permanentes desde la etapa L1» («si captura o abre
  turno, a `licenseseats.ForOperation`» → «si captura, abre turno o cobra o registra efectivo»), y en §3 la fila de
  7820148311 no cambia. **`docs/licencias/INTEGRACION.md`** (no la toqué: `docs/licencias/` es de la Fase A): la fila de
  `cash_registers` (`:237`) y la de G-1 (D24: B9 corregido en el servidor 1.1). **`API_CONTRACTS.md`** («Etapa L1 · cupos
  de la licencia»): la caja también al cobrar y al revocar.
- **Rust** (`desktop/src-tauri/src/license_files.rs:70`) recorta el código del `.licreq` con `str::trim` (espacios de
  Unicode); el escritorio solo le pasa el código ya ordenado y Go valida exactamente, así que no cambió (sin `cargo`).
- **Fusión**: `license.ts` (dos bloques: el texto del cupo de caja y el del código comercial) lo tocarán también B, C y
  E en otros bloques; `docs/API_V1.md` solo en la sección de cupos; `licensing/*` solo `keyformat.go` y pruebas nuevas.
- **Con la Fase A**: `client_request_id_test.go` usa `licensetest.LoadFixtures`, `NewServer`, `Server.ServeHTTP` y
  `Server.Calls` y los ayudantes de `client_test.go` (`clientHarness.station`); si la Fase A cambia esas firmas, hay que
  ajustarla al unir.

### 5. Playwright: `desktop/e2e/workflow-stagez-l2-cash-seat.spec.ts` (nueva)

Con Go y PostgreSQL reales y la licencia firmada por `license-test`: una barra y otra terminal en una caja física nueva;
la barra captura y envía un pedido para llevar sin turno en su caja; la otra terminal abre el turno (ocupa una caja) y la
licencia queda con todas sus cajas en uso; la barra cobra en efectivo y ve en la pila de avisos «No hay cupo de caja
libre (N de N en uso): cada terminal que trabaja como caja ocupa uno. Usa una terminal que ya sea caja o cierra un turno
de caja.» sin que se registre nada; con una caja más en la licencia, el mismo cobro se registra y la barra ocupa su caja.
Al terminar deja la licencia de las demás especificaciones y cierra el turno de la prueba (también si falla).

Captura (tema claro, la pantalla cuyo texto cambió): `$SP/l2/capturas-D/chromium-cupo-caja-al-cobrar.png`.

### Pruebas

| Prueba                                                                                                                                                | Resultado                                                                                                                         |
| ----------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------- |
| `go test ./internal/licensing -run 'TestClientRequest\|TestClientRetryKeeps'` (iterando)                                                              | Pasan; con un `request_id` fijo a propósito (mutación temporal de `client.go`, revertida) `TestClientRequestIDPerChallenge` falla |
| `go test ./internal/licensing` con el `keyformat.go` anterior (mutación temporal, revertida)                                                          | `TestNormalizeLicenseKeyFollowsTheContract` falla en 9 casos (tabulador, salto de línea, espacios de Unicode, «ſ», más de 256)    |
| `ISO_TAG=D iso.sh go-unit` (vet normal e `integration`, `test -race`, `GOOS=windows`), con `cd7c0759`                                                 | Aprobado (40 paquetes `ok`)                                                                                                       |
| `ISO_TAG=D iso.sh go-int ./internal/licenseseats ./internal/administration ./internal/licensing ./internal/operations`, con `23ce7786`                | Los cuatro, estado 0 (7 s, 315 s, 16 s y 1012 s)                                                                                  |
| `go-int ./internal/licensing` y `go-int ./internal/administration` (`ISO_RUN='TestLicense\|TestStageL1\|TestStageL2'`), con `cd7c0759`                | Estado 0 los dos                                                                                                                  |
| `ISO_TAG=D iso.sh vitest` (`tsc --noEmit` y 113 archivos)                                                                                             | 1079 pruebas, todas pasan                                                                                                         |
| Playwright Chromium, `workflow-stagez-l2-cash-seat` sola (`ISO_LICENSE_SIM=1`, puertos 8311/8313/8314/8315)                                           | Pasa (la primera corrida falló por el localizador del aviso, que es un aviso de la pila; corregido)                               |
| Playwright Chromium, `workflow-stage9g-two-terminals`, `workflow-stagel1-*` (activación, hora, avisos, cupos) y `workflow-stagez-l2-cash-seat` juntas | 8 de 8 pasan (1,6 min)                                                                                                            |
| `iso.sh format`, `fmt-check` y `sync-check` antes de cada commit                                                                                      | Sin cambios pendientes; «Metadatos coherentes»                                                                                    |
| `md5 -q docs/etapas/ETAPA_L2_LICENCIAS_V1_1.md` antes y después                                                                                       | `0ab8633ab14a76c149337b83c97fe880` las dos veces                                                                                  |

No verificado: WebKit (el encargo pide Chromium), `cargo` (no se tocó Rust), `go-int ./cmd/ad-el-pos-server` (no se tocó
el arranque ni `cmd`), Android (no cambia: no cobra y los textos de Android no cambiaron). Ninguna prueba habló con
`licensing.sicrat.com` ni se leyó el archivo de códigos de prueba. No quedó ningún Go temporal ni servidor simulado en
los puertos 8311–8316.

## Fase R · Retiro de la herramienta propia de desbloqueo de soporte (especificación §2.2)

Árbol `$SP/wt/l2-r`, rama `etapa-l2-r` (desde `473c67b7`), `ISO_TAG=R`, puertos 8351–8356. Es la mitad de la Fase B de
la especificación que quita el desbloqueo de soporte de la L1; la importación del `.unlock` es de la Fase B. Las rutas
`archivo:línea` son de la punta de `etapa-l2-r`.

### Qué se hizo

**Servidor Go** (commit `51492473`):

- Se borraron `tools/soporte-desbloqueo/` (envoltura y `README.md`; la carpeta `tools/` queda vacía y desaparece),
  `backend/cmd/soporte-desbloqueo/` (`main.go`, `main_test.go`), el `unlock.go` viejo con `unlock_test.go`,
  `support_trust.go`, `support_development.go`, `support_production.go`, la llave pública
  `config/licencias/soporte-development.pub.json` **y su copia** `backend/internal/licensing/soporte-development.pub.json`.
- `scripts/sync-metadata.mjs:31-35`: ya no copia `soporte-*.pub.json` (solo `llaves-*.json`). `sync --check` pasa.
- `administration/license_clock.go`: `licenseClockRoute` solo reconoce `license/time-check` (`:59-62`);
  `license/support-request` y `license/support-unlock` responden `404 NOT_FOUND` desde el bloque nuevo de
  `routes.go:171-176` (R-7, commit `2e3b027b`), como cualquier ruta `license/*` desconocida, también desde otra
  terminal. Se quitaron `supportRequest`, `supportUnlock`, `completeSupportUnlock`, `supportUnlockFailed`, `supportUnlockFault`, `supportUnlockMessages`, `supportTrust` y las tres acciones
  `license.support_*` (ya no se escriben). `supportInstallationFault` (`:90-110`) **se conserva** para el `.unlock`
  (D-14), sin el texto «pide el código de desbloqueo».
- `administration/reports.go` (ya no difiere `supportUnlockAttempt`), `service.go` (sin el campo `SupportTrust`),
  `routes.go:44-46` y `license.go:19-20` (comentarios).
- `licensing/store.go:73-76` (comentario): `storedState` ya no tiene `Support`. Un `estado.json` con la clave
  `support_unlock` se lee sin error (`json.Unmarshal` ignora la clave) y la clave desaparece con la siguiente escritura. Sin migración.
- **No se tocó**: la fuente `support_unlock` de `app.license_trusted_time` (0028) ni `ReplaceBySupportUnlock`
  (`status.go:146-147`), que reutiliza la Fase B (D-3); `manager.go`, `status.go`, `clock.go` y `operations.go` (ver
  R-4); `auditActions.ts:27-29` (historial).
- `licensing/support_retired.go` (nuevo): **solo** los nombres que todavía usa `licensingtest` (archivo de la Fase A):
  `SupportTrust`, `SupportCode`, `EncodeSupportPublicKey`, `ParseSupportCode` y `SignSupportResponse`. No firma, no
  verifica ni acepta nada: los dos últimos siempre fallan. Ver la decisión R-1.

**Escritorio, Rust y Playwright** (commit `77138ace`):

- `ClockBlockPage.tsx`: se quitaron el botón «Desbloqueo de soporte» y `SupportUnlockPanel` completo (código de
  solicitud, «Pedir otro código», respuesta pegada, «Desbloquear» e «Importar la respuesta»). El paso 3 de «Cómo
  resolverlo» queda con «Si la hora de la computadora es correcta y el problema sigue, comunícate con soporte.»: la Fase
  B agrega ahí «Importar archivo de desbloqueo». El cuerpo de `check()` («Comprobar la hora con internet») no se tocó:
  es de la Fase C.
- `licenseOperations.ts` (`SupportRequest`, `requestSupportCode`, `SupportUnlock`, `unlockWithSupportText`,
  `UnlockImport`, `importSupportResponse`), `api.ts` (`license_support_request`, `license_support_unlock`),
  `license.ts` (`supportUnlockProblems`, `SUPPORT_UNLOCK_INVALID`, `SUPPORT_UNLOCK_UNAVAILABLE`, `supportCodeGroups`),
  `styles.css` (`.support-unlock`, `.support-code`) y el comentario de `navigation/sections.ts:302-303`.
- Rust: `api.rs` (las dos rutas y su prueba), `license_files.rs` (`UNLOCK_EXTENSION`, `MAX_UNLOCK_FILE_BYTES`,
  `UNLOCK_FILE` y el comando `license_import_unlock_file` con su prueba), `main.rs`, `build.rs` y
  `permissions/diagnostics.toml` (el comando y su descripción). Ver la decisión R-2.
- Playwright: `native-driver.ts` (la cola `nextUnlockFile` y la simulación de `license_import_unlock_file`) y
  `workflow-stagel1-clock.spec.ts` (el paso 3 ahora comprueba que el botón, la región y el código **no** están; título y
  encabezado sin el desbloqueo de soporte; sin la captura `hora-desbloqueo-soporte`).
- Vitest: `stageL1License.test.tsx` (la prueba del panel se reemplaza por una que comprueba que no está y que no se
  llama a nada) y `license.test.ts:157-158` (`SUPPORT_UNLOCK_INVALID` ya no tiene texto: `null`).

**Pruebas del retiro** (commits `2cbac678` y `a1a579e7`), `backend/internal/licensing/support_retired_test.go`:

- `TestOldSupportResponseUnlocksNothing`: con el reloj bloqueado, una respuesta con el **formato exacto** de la
  herramienta vieja (encabezado `adelpos-unlock+jws` y contenido de la §6.4 de la L1), firmada **en la prueba** con una
  llave de soporte de prueba (`kid` `adelpos-soporte-development-20261123`, llave generada en la prueba; nunca la de
  `~/.adel-pos-dev/soporte/`) o con la llave de licencias de prueba de `vectors.json`, se rechaza con `Accept` y con
  `ImportLicense` (`*VerifyError`); la hora confiable, el bloqueo, `estado.json` y `vigente.lic` no cambian, tampoco
  después de reiniciar.
- `TestOldSupportStateIsStillRead`: un `estado.json` con `support_unlock` (solicitud pendiente y números usados) arranca
  sin apartarse como dañado, con su licencia y su hora; la siguiente escritura ya no lleva la clave.
- `TestRetiredSupportToolLeavesNoTrace` (la guardia): falla si vuelven `tools/soporte-desbloqueo`,
  `backend/cmd/soporte-desbloqueo` o una `soporte-*` en `config/licencias` o `backend/internal/licensing`; si algún
  archivo que no es prueba de `backend/`, `config/`, `scripts/`, `ops/`, `desktop/src`, `desktop/e2e`,
  `desktop/src-tauri/{src,permissions,capabilities,build.rs}` nombra `adelpos-soporte-`, la pública vieja,
  `soporte-desbloqueo`, `ADELPOS-SOPORTE-V1`, las dos rutas entre comillas, `license_support_*`, `.desbloqueo` o
  `soporte-*.pub`; si `sync-metadata.mjs` vuelve a nombrar `soporte-`; y **compila el servidor como el `.pkg`**
  (`go build -trimpath ./cmd/ad-el-pos-server`) y falla si el binario lleva `adelpos-soporte`, la pública vieja,
  `soporte-desbloqueo`, `ADELPOS-SOPORTE-V1`, las rutas o `SUPPORT_UNLOCK_INVALID`. Comprobé que falla con un archivo
  plantado (`zz-prueba-guardia.json` con `adelpos-soporte-prueba`, borrado después).
- Integración: `license_gate_acceptance_test.go` (las dos rutas viejas responden 404 `NOT_FOUND` por `Execute` local y
  desde la red, y por HTTP, con la hora bloqueada, sin escribir en la auditoría) y `operations/stagel1_license_gate_test.go`
  (la subprueba «El desbloqueo de soporte de la L1 ya no desbloquea nada»: con el reloj bloqueado, la respuesta vieja
  —con la llave de soporte de prueba y con la de licencias— da 404 en las dos rutas y 400 `LICENSE_FILE_INVALID` como
  `license/import`; la hora confiable y el bloqueo no cambian; ninguna acción `license.support%` en la auditoría; al
  corregir el reloj se desbloquea solo).
- Se quitaron las pruebas del desbloqueo viejo: `unlock_test.go`, `main_test.go` de la herramienta,
  `TestReviewR2DefectCopiedFolderAcceptsTheSameSupportResponse` y `TestReviewR2SupportUnlockRejectsForgeries`
  (`review_r2_clock_test.go`), `TestSupportUnlockIsNotSpentWhenNotSaved` y `TestSupportUnlockOnlyInTheOriginalInstallation`
  (`review_r2_fixes_test.go`), la subprueba §6.4 de `review_r2_clock_integration_test.go`, la de
  `stagel1_license_gate_test.go` y las filas de las rutas en `license_gate_test.go` (lista de rutas locales) y `operations_test.go` (tabla de filas).
  `production_build_test.go` exige solo `llaves-production.json`.

**Documentación** (commit `da4f45ef`):

- `docs/licencias/DESBLOQUEO_SOPORTE.md` reescrito para el propietario y soporte: cuándo hace falta («hora no
  confiable» que sigue con el reloj ya correcto), que primero se corrige la fecha y hora, cómo se genera en el panel
  (detalle de la licencia → «Generar desbloqueo de hora», motivo obligatorio, volver a autenticarse, «Generar y
  descargar el archivo», `adelpos-desbloqueo-<8 del server_id>-<AAAAMMDD-HHMM>.unlock`; vale 24 horas, de un solo uso y
  ligado a la computadora; los textos salen del panel `v1.1.1`, `templates/license-confirm.php` y
  `TimeUnlocks::filename`), cómo se importa (pantalla de la hora o Configuración › Licencia; la Fase B ajusta los
  detalles), qué hace al aceptarlo (L2-D4: el motivo no viene en el archivo), los rechazos (firma inválida o llave no
  confiable, de otra computadora, vencido, antes de corregir la hora, ya usado, alterado, instalación copiada) y lo que
  se retiró (la llave privada de `~/.adel-pos-dev/soporte/` ya no se usa y el propietario puede borrarla).
- `docs/licencias/PASO_A_PRODUCCION.md`: sin `support_*.go` ni la fila de la llave de soporte (ahora «Desbloqueo de la
  hora (`.unlock`)»: lo firma el panel con las llaves de licencias); el paso 3 dice que no hay llave que generar; una
  instalación de desarrollo que pase a producción no acepta un `.unlock` de `test`. `ROTAR_LLAVES.md:59-62`: sin la
  llave de soporte.
- `docs/API_V1.md` (sección de la hora, `:1281-1292`, viñeta nueva en `:1288`): `license/support-request` y `license/support-unlock` ya no
  existen y responden 404; el resto de esa sección (la comprobación con internet) no cambió de contenido.

Commits en `etapa-l2-r`: `51492473` (servidor), `77138ace` (escritorio, Rust y Playwright), `2cbac678` (pruebas del
retiro), `a1a579e7` (error en lenguaje sencillo), `da4f45ef` (documentación), `2e3b027b` (404 para `license/*`
desconocida) y `8ad88544` (comentario de `main.rs`).

### Comprobación del `.pkg` para la Fase G

Guion listo: **`$SP/l2/comprobar-pkg-soporte.sh "<ruta>/AD-EL POS_0.19.0.pkg"`** (solo lee el `.pkg`: `pkgutil
--expand-full` en una carpeta temporal que borra al salir). Busca el servidor `Contents/MacOS/ad-el-pos-server` dentro de
la aplicación y sale con 1 si `strings -a` encuentra
`adelpos-soporte…|soporte-desbloqueo|k4dgb1b8apc8QfDQparWJ2ZgZOxjmE_CNUvj64hwb5c|ADELPOS-SOPORTE-V1|license/support-(request|unlock)|SUPPORT_UNLOCK_INVALID`,
o si el `.pkg` trae algún archivo `*soporte*` o `*desbloqueo*`. El núcleo, por si se quiere a mano:

```bash
X="$(mktemp -d)"; pkgutil --expand-full "<ruta>/AD-EL POS_0.19.0.pkg" "$X/pkg"
S="$(find "$X/pkg" -type f -path '*/Contents/MacOS/ad-el-pos-server')"
strings -a "$S" | grep -E 'adelpos-soporte|soporte-desbloqueo|k4dgb1b8apc8QfDQparWJ2ZgZOxjmE_CNUvj64hwb5c|ADELPOS-SOPORTE-V1|license/support-(request|unlock)|SUPPORT_UNLOCK_INVALID' \
  && echo "FALLA" || echo "OK: sin llave pública ni herramienta de soporte"
find "$X/pkg" \( -iname '*soporte*' -o -iname '*desbloqueo*' \); rm -rf "$X"
```

Validado: con el `.pkg` 0.18.0 del propietario da **FALLA** (encuentra `adelpos-soporte-development-20261123`, la pública,
`ADELPOS-SOPORTE-V1` y `SUPPORT_UNLOCK_INVALID`); el servidor compilado de esta rama (`go build -trimpath`) da 0
coincidencias y el de la base `473c67b7`, 3.

### Decisiones propuestas

- **R-1 · `licensingtest.go` (de la Fase A) no se tocó; `support_retired.go` deja solo lo que necesita para compilar.**
  El encargo dice no tocar las herramientas de prueba y avisar; pero `licensingtest.go:176` usa
  `licensing.EncodeSupportPublicKey` y `:340-372` (`SupportKey`, `NewSupportKey`, `Respond`, en la lista de la §5.3)
  usan `SupportTrust`, `ParseSupportCode` y `SignSupportResponse`, que vivían en los archivos borrados: sin ellos no
  compilaría ninguna prueba que use `licensingtest`. Por eso `support_retired.go` conserva esos nombres como cascarones
  que siempre fallan (nada firma ni acepta). **Seguimiento, después de unir A**: el parche
  `$SP/l2/R-seguimiento-licensingtest.patch` (comprobado con `git apply --check` sobre `etapa-l2-r` y con `go vet`
  normal e `integration` y `go test ./internal/licensing/...` en una copia) quita `SupportKey`/`NewSupportKey`/`Respond`,
  cambia `:176` a `base64.RawURLEncoding.EncodeToString` (ya importado), borra `support_retired.go` y agrega esos
  nombres a la guardia. Si A cambió esas líneas, se hace a mano igual.
- **R-2 · El comando de Rust `license_import_unlock_file` se quitó completo** (con su permiso en
  `diagnostics.toml` y `build.rs`), en lugar de dejarlo apuntando a una ruta que ya no existe. La Fase B lo vuelve a
  agregar con el mismo nombre (D-6), la extensión `.unlock` y su ruta nueva; `FileKind` sigue en `license_files.rs`
  para eso.
- **R-3 · `supportInstallationFault` se conserva sin usar** para la Fase B (D-14), con el mensaje sin «pide el código de
  desbloqueo».
- **R-4 · Los comentarios de los archivos compartidos con la Fase C que nombran a la vez la §6.3 y la §6.4 no se
  tocaron**, para que las ramas se unan sin pisarse. Quedan (los ajusta B al agregar su aceptación, o G):
  `licensing/manager.go:39-41` (nombra `AcceptSupportUnlock`, que ya no existe), `:813-819`; `status.go:138-147`;
  `clock.go:12-14`; `operations.go:52-54`; `license_clock.go:26-36` y `:184`; el encabezado de
  `operations/review_r2_clock_integration_test.go:16-32`.
- **R-5 · Las pruebas de seguridad del desbloqueo viejo (R2-1 y R2-5) se borraron con él.** Sus equivalentes para el
  `.unlock` (falla al guardar sin gastar el archivo, instalación copiada o sin huella, auditoría antes de aplicar) ya
  están en el encargo de la Fase B y deberían quedar en la revisión independiente.
- **R-6 · Las acciones `license.support_*` siguen en `auditActions.ts:27-29`** (historial), como dice la §5.3.
- **R-7 · Una ruta `license/*` desconocida responde 404 `NOT_FOUND`** (`administration/routes.go:171-176`). El encargo
  dice que las rutas viejas «pasan a responder 404 como cualquier ruta desconocida», pero en AD-EL POS una ruta
  desconocida de dos partes respondía 400 `VALIDATION_ERROR` («El identificador no es válido», la comprobación genérica
  de `routes.go:221-223`, que toma la segunda parte como un id). Ninguna ruta `license/*` lleva identificador y todas se
  atienden antes de ese punto, así que el bloque nuevo, justo después de `isLicenseCoreRoute`, responde 404 a cualquier
  otra. La Fase B debe registrar su ruta nueva (`license/time-unlock`) **antes** de ese bloque (por ejemplo, en
  `licenseClockRoute`, como `license/time-check`); si no, respondería 404. No cambia nada para los clientes: ninguno
  llama a una ruta `license/*` desconocida.

### Lo que se espera al unir con la Fase C (mismos archivos, bloques vecinos)

Conflictos pequeños, de unir a mano: `ClockBlockPage.tsx` (importaciones y el punto 4 del comentario del encabezado),
`license.ts` (el final de `licenseErrorText`, justo después de `LICENSE_TIME_MISMATCH`), `license.test.ts:157-158`,
`workflow-stagel1-clock.spec.ts` (encabezado, título y el paso 3, entre los pasos 2 y 5b de C),
`operations/review_r2_clock_integration_test.go` (el final del archivo), `operations/stagel1_license_gate_test.go` (la
subprueba siguiente a la §6.3), `administration/license_clock.go` (encabezado, `licenseClockRoutes` y las acciones) y
`docs/API_V1.md:1281-1292`. El texto de `check()` en `ClockBlockPage.tsx:147` («…Usa el desbloqueo de soporte.») es de
la Fase C y no se tocó. Con la Fase B no debería haber conflictos si parte de `etapa-l2` con R unida (ver R-7 para su
ruta).

### Para el propietario (entrega)

La llave privada de desarrollo de `~/.adel-pos-dev/soporte/` **ya no se usa**: no se borró ni se movió; la puede borrar
cuando quiera.

### Pruebas

| Prueba                                                                                                                        | Resultado                                                                                                                                                                                 |
| ----------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `go vet` normal e `integration` (en `go-unit`)                                                                                | Aprobado                                                                                                                                                                                  |
| `go-unit` completo (`vet`, `test -race`, `GOOS=windows` build y vet)                                                          | Aprobado en la punta (39 paquetes `ok`). La primera corrida falló solo en `TestPlainLanguageMessages` por la palabra «etapa» en el error de `support_retired.go`; corregido en `a1a579e7` |
| `support_retired_test.go` (respuesta vieja, estado viejo y guardia con el binario compilado)                                  | Aprobadas; la guardia falla con un archivo plantado (comprobado y borrado)                                                                                                                |
| `TestProductionBuildFailsWithoutProductionKeys` (solo `llaves-production.json`)                                               | Aprobada                                                                                                                                                                                  |
| `go-int ./internal/licensing`                                                                                                 | Aprobado (33 s)                                                                                                                                                                           |
| `go-int ./internal/administration`                                                                                            | Aprobado (301 s) tras `2e3b027b`. Antes falló `TestStageL1LicenseGateWithoutSession`: las rutas viejas respondían 400 `VALIDATION_ERROR` (ver R-7)                                        |
| `go-int ./internal/operations` con `ISO_RUN='TestStageL1LicenseGate\|TestReviewR2DefectClockLoweringIsNotAtomicWithItsAudit'` | Aprobado (40 s) tras `2e3b027b` (antes, el mismo 400)                                                                                                                                     |
| `go-int ./cmd/ad-el-pos-server`                                                                                               | No se corrió: no se tocó el arranque ni `cmd/ad-el-pos-server`                                                                                                                            |
| Vitest (`iso.sh vitest`)                                                                                                      | 112 archivos, 1 075 pruebas aprobadas                                                                                                                                                     |
| `build` (tsc, que incluye `e2e/`, y vite)                                                                                     | Aprobado                                                                                                                                                                                  |
| `cargo test`                                                                                                                  | 123 aprobadas, 4 ignoradas (dos corridas; la última después de `8ad88544`)                                                                                                                |
| Playwright Chromium `workflow-stagel1-` (`ISO_LICENSE_SIM=1`, puertos 8351/8353/8354/8355)                                    | 5 de 5 (activation ×2, clock, notices, seats)                                                                                                                                             |
| Playwright WebKit `workflow-stagel1-` (mismos puertos)                                                                        | 5 de 5                                                                                                                                                                                    |
| `format`, `fmt-check` (Prettier, gofmt, `cargo fmt`), `sync-check`                                                            | Aprobados («Metadatos coherentes»)                                                                                                                                                        |
| Comprobación del `.pkg` (`comprobar-pkg-soporte.sh`) sobre el `.pkg` 0.18.0                                                   | Detecta lo retirado (FALLA, como debe)                                                                                                                                                    |
| `strings` del servidor compilado de la base `473c67b7` y de `etapa-l2-r`                                                      | 3 coincidencias y 0                                                                                                                                                                       |
| `git apply --check` del parche de seguimiento de R-1                                                                          | Aplica; en una copia, `go vet` normal e `integration` y `go test ./internal/licensing/...` aprobados                                                                                      |

Capturas (tema claro, Chromium) en `$SP/l2/capturas-R/`: `chromium-hora-pantalla-bloqueo.png` (la pantalla de la hora
sin «Desbloqueo de soporte») y `chromium-hora-y-licencia.png`.

No se llamó a `licensing.sicrat.com`, no se leyó el archivo de códigos y no se tocó `~/.adel-pos-dev/soporte/`. MD5 de la
especificación antes y después: `0ab8633ab14a76c149337b83c97fe880`.

### Pendiente

- La Fase B: «Importar archivo de desbloqueo» (ruta, `.unlock`, Rust, pantallas) y el texto del paso 3.
- El seguimiento de R-1 después de unir la Fase A.
- La Fase G: `INTEGRACION.md` (`:36`, `:41-45`, `:72`, `:141-165`, `:186-192`, `:280-305`, `:349-350`, `:357-369`),
  `CLAUDE.md` (`:125`, `:144`, `:180`, `:209`, `:222`, `:224`, `:363`, `:613`, `:894`, `:948`: entre otros, la §948 dice
  todavía que producción no compila sin `soporte-production.pub.json`) y la comprobación del `.pkg` con el guion.

## Fase B · Importar el archivo de desbloqueo `.unlock`

Árbol `$SP/wt/l2-b`, rama `etapa-l2-b`, `ISO_TAG=B`, puertos 8321–8326. Por aviso del coordinador, la rama avanzó primero
(avance rápido, sin commits propios todavía) a `etapa-l2-merge` (`da31145c`: A + R + C); cuando `etapa-l2` llegue ahí,
`git merge etapa-l2` no trae nada nuevo. En paralelo con la Fase E. Las rutas son relativas a la raíz del repositorio.

### Qué se hizo

1. **El gestor acepta el `.unlock`** (`backend/internal/licensing/unlockaccept.go`, nuevo):
   - `CheckUnlock` (`:237`, sin cambiar nada) y `AcceptUnlock` (`:250`) con `VerifyUnlock` de la Fase A, la licencia
     aceptada más reciente (`manager.license`), la hora local del reloj del gestor (no el ahora efectivo) y los
     `unlock_id` usados = **unión** de `estado.json` y `app.license_used_unlocks` (D-4), leída de la base **en cada
     importación** (sin la base no se acepta nada: `ErrStateNotSaved`).
   - D-14: sin identidad, instalación copiada o sin huella → `ErrIdentityUnavailable`, `ErrCopiedInstallation`,
     `ErrMachineUnverified` (`unlockInstallationProblemLocked`, `:276`), antes de mirar el archivo.
   - Al aceptarlo: la última hora confiable pasa a su `issued_at` aunque sea menor, en sus dos copias, con la fuente
     `support_unlock` (D-3; la usa ya `replaceTrustedTimeLocked` y la permite la CHECK de la 0028); el bloqueo se vuelve
     a calcular solo (Clock/Status); la licencia no cambia.
   - **Orden de escritura** (comentario de `unlockaccept.go:12-46`): (1) la copia de la hora en la base baja;
     (2) `estado.json` se reemplaza de forma atómica **con la hora nueva y el `unlock_id` usado en la misma escritura**
     (punto de confirmación); (3) la fila de `app.license_used_unlocks`. Falla en 1 → nada cambia; falla en 2 → la copia
     de la base vuelve a subir y, como vale la mayor, nada cambió y el archivo no se gastó; falla en 3 → ya aplicado y
     gastado (estado.json), la fila queda pendiente y `Flush` (cada minuto) o `Load` la completan. Un corte de luz en
     medio deja lo mismo. `timeMutex` se toma durante toda la importación (lectura de la base incluida): dos
     importaciones del mismo archivo no se cruzan.
   - Rechazos: `*UnlockError{Code, Reason, Unlock}` (`:74`). `Code` es el motivo exacto del verificador; `Reason`, el
     grupo de L2-D8 (`unlockReason`, `:181`): `altered` (firma inválida, formato o contenido), `untrusted_key`
     (`unknown_kid`, `environment_mismatch`), `other_installation`, `other_license` (`other_activation` con licencia),
     `not_activated` (`other_activation` sin licencia), `not_yet_valid`, `expired`, `used`. `Unlock` lleva el contenido
     solo si la firma es de confianza (`readSignedUnlock`, `:219`), para la auditoría.
   - Texto del archivo: sin BOM ni espacios en los extremos, hasta 16 KiB (`unlockFileContent`, `:205`).
   - `estado.json`: `used_unlocks` (`store.go:77-81`), un mapa por `unlock_id` con licencia, activación, `issued_at`,
     `expires_at`, `accepted_at` y la hora confiable anterior; `clone` y `validate` (uno mal formado aparta el estado como
     dañado, como cualquier otro campo; la base lo repone).
   - Las dos copias se reconcilian: `Load` lee la base y completa `estado.json` con lo que le falte
     (`loadDatabaseUnlocksLocked`, `manager.go:290`); `Flush` (`manager.go:978`, `syncUnlockCopies`) reintenta la lectura
     si no se pudo y copia a la base lo que solo está en `estado.json`.
   - `DatabaseProbe` suma `UsedUnlocks` y `RecordUsedUnlock` (`manager.go:42-46`); `PoolProbe` los implementa al final
     de `datapresence.go` (`:234`, `:275`: transacción corta con `lock_timeout`, `ON CONFLICT DO NOTHING`, nunca cambia
     ni borra una fila).
2. **Migración `0032_licencias_v1_1.sql`** (nueva, una para la etapa; sección «Fase B»; solo agrega):
   `app.license_used_unlocks` (`unlock_id` PK, `license_id`, `activation_id`, `issued_at`, `expires_at`, `accepted_at`
   NOT NULL, `previous_trusted_time` NULL, `recorded_at`, CHECK `expires_at > issued_at`). Esquema **32** en
   `config/product.json` con `sync` (`backend/internal/product/metadata.json`, `desktop/src/generated/product.json`).
   `stage9h_upgrade_test.go` excluye la tabla nueva; `stagel2_upgrade_test.go` (nuevo) prueba la 0032 sobre el esquema 31.
3. **Ruta `POST license/time-unlock`** (`backend/internal/administration/license_unlock.go`, nuevo):
   - `licenseClockRoute` la reconoce (`license_clock.go`), así que va antes del 404 de las `license/*` desconocidas de R.
     Solo por la escucha local (`409 LICENSE_LOCAL_ONLY`, «El archivo de desbloqueo se importa en la computadora
     principal.»), con cualquier sesión, en todos los estados (license/* es `RowLicense` sin fecha). Cuerpo
     `{"unlock": "<texto>"}` sin campos de más.
   - Patrón R2-1 de la L1: corre en `completeDeferred` (`reports.go`); `CheckUnlock` → auditoría
     `license.time_unlocked` (datos del archivo, `kid`, `sha256`, hora local, hora confiable anterior y nueva) confirmada
     en su transacción → `AcceptUnlock`; si falla después, `auditNotApplied` (misma acción, `success=false`,
     `applied=false`, `reason`) y el error. Rechazo → `license.time_unlock_rejected` con `reason`, `code`, hora local y
     los datos del archivo si la firma vale. `service.timeUnlockMutex` (`service.go`) las hace de una en una para que la
     auditoría quede en orden. Después, `notifyLicense` (clock_unblocked y `license.changed` en el momento).
   - `400 LICENSE_UNLOCK_INVALID` con `details.reason` y su mensaje (`timeUnlockMessages`); `409
LICENSE_INSTALLATION_COPIED` con un texto del archivo; `503 IDENTITY_UNAVAILABLE` / `LICENSE_STATE_NOT_SAVED` con
     `supportInstallationFault` (lo dejó R para D-14).
   - Respuesta 200: `accepted`, `unlock_id`, `issued_at`, `previous_last_activity_time`, `last_activity_time`, `clock`.
   - Capacidad **`license-unlock-v1`** en `httpapi/router.go:74` (justo después de `license-v1`).
   - `docs/API_V1.md`: subsección «Importar el archivo de desbloqueo (`.unlock`) desde la etapa L2», al final de la
     sección de la hora (antes de «Códigos de error más frecuentes»).
4. **Rust** (`desktop/src-tauri/src/license_files.rs`): vuelve `license_import_unlock_file` (mismo nombre, pedido del
   coordinador y D-6), con `UNLOCK_EXTENSION = "unlock"`, `MAX_UNLOCK_FILE_BYTES = 16 KiB` y `UNLOCK_FILE`; envía
   `{"unlock": …}` a `license/time-unlock`; React recibe solo la respuesta de Go. Registrado en `build.rs`, `main.rs` y
   `permissions/diagnostics.toml` (mismo permiso `allow-diagnostics`). Prueba nueva
   `unlock_files_are_checked_before_reaching_go`.
5. **Escritorio**:
   - `desktop/src/pages/license/UnlockFileImport.tsx` (nuevo): el botón «Importar archivo de desbloqueo», escondido sin
     `license-unlock-v1`; el rechazo queda escrito junto al botón (`role="alert"`), el éxito como aviso
     («Se aplicó el archivo de desbloqueo: el sistema ya funciona con normalidad.») y vuelve a leer la sesión.
   - `ClockBlockPage.tsx`: en el **paso 3** de «Cómo resolverlo», debajo de «Si la hora de la computadora es correcta y
     el problema sigue, comunícate con soporte.»: «Soporte te enviará un archivo de desbloqueo. Primero corrige la fecha y
     hora de la computadora; después importa el archivo.» y el botón.
   - `LicensePage.tsx`: sección «Desbloqueo de la fecha y hora» solo en la computadora principal, con una licencia y con
     la capacidad; con cualquier sesión (no pide «Administrar la licencia»).
   - `services/license.ts`: `licenseUnlockCapability`, los textos y `unlockFileProblem` (texto de cada motivo; uno
     desconocido es «alterado»); `LICENSE_UNLOCK_INVALID` en `licenseErrorText`. `licenseOperations.ts`:
     `importUnlockFile`. `auditActions.ts`: «Archivo de desbloqueo aplicado» y «Archivo de desbloqueo rechazado».
6. **Playwright**: `desktop/e2e/workflow-stagez-l2-unlock.spec.ts` y, en `native-driver.ts`, `issueTestUnlock`
   (`license-test unlock` de la Fase A), `license.issueUnlock`, `license.nextUnlockFile` y la simulación de
   `license_import_unlock_file`. Con el reloj del Go temporal 3 horas atrás (solo hacia atrás, como la de la Fase C):
   el paso 3 con su texto; un archivo emitido a la hora real → «primero corrige…»; uno de otra computadora; el válido
   (emitido 3 h atrás) desbloquea; en Configuración › Licencia el mismo archivo → «ya se usó»; la auditoría tiene el
   aplicado y los rechazos.
7. **Documentación**: `docs/licencias/DESBLOQUEO_SOPORTE.md` (la de R) ajustada a lo que hace la pantalla: dónde está el
   botón, la sección de Configuración › Licencia, los mensajes, la auditoría y la tabla de rechazos con los grupos de
   L2-D8.
8. **Seguimiento de la unión R + C** (`3fc5db55`): `workflow-stagel1-clock.spec.ts` quedó con una importación sin uso
   (`notice`) y `tsc --noEmit` (y por tanto `build`) fallaba en `da31145c`. Se quitó la línea.

### Decisiones propuestas

- **El punto de confirmación es `estado.json`, que lleva a la vez la hora nueva y el `unlock_id`**, y la fila de la base
  va después (paso 3, reintentable). Si la fila de la base fuera en la misma transacción que la baja de la copia de la
  hora (paso 1), una falla de `estado.json` dejaría el archivo gastado (unión) sin bajar la hora (máximo). Si fuera
  antes, igual. Con este orden ninguna falla ni corte deja una cosa sin la otra.
- **La copia de la base de los usados se lee en cada importación y, si no responde, no se acepta** (503
  `LICENSE_STATE_NOT_SAVED`): sin ella no se puede saber si el archivo ya se usó (por ejemplo, con `estado.json` borrado).
- **`Load` completa `estado.json` con los de la base, y `Flush` copia a la base los que solo están en `estado.json`**: así
  borrar `estado.json` y después restaurar un respaldo viejo de la base tampoco vuelve a habilitar un archivo.
- **`used_unlocks` en `estado.json` guarda también los datos del archivo** (no solo el id), para poder reponer la fila de
  la base. Uno mal formado aparta `estado.json` como dañado, como cualquier campo inválido.
- **La tabla no tiene `new_trusted_time`** (la propuesta de la Fase 0): siempre es `issued_at`. Sí `previous_trusted_time`
  y `recorded_at`; CHECK `expires_at > issued_at`; sin llave foránea (las licencias no viven en la base).
- **Motivos agrupados**: los de L2-D8 más `other_license` (otra licencia u otra activación: el panel lo genera para la
  activación vigente; después de transferir hay que generar otro) y `not_activated` (sin licencia, la puerta deja pasar
  la ruta en «Sin activar» y el verificador responde `other_activation`). `untrusted_key` incluye `environment_mismatch`
  (un archivo de pruebas en una versión de producción). D-12 de la Fase 0 proponía `signature`; se siguió L2-D8.
- **Acciones de la auditoría**: `license.time_unlocked` y `license.time_unlock_rejected` (D13 de la Fase 0); además de
  los datos de L2-D4 llevan `kid`, `sha256`, la hora local y, en el rechazo, el motivo exacto (`code`).
- **Una importación a la vez en la ruta** (`timeUnlockMutex`): el gestor ya garantiza el uso único por sí solo, pero así la
  segunda de dos importaciones simultáneas queda como rechazo «ya usado» y no como un desbloqueo auditado que no se aplicó.
- **El botón va dentro del paso 3** de la pantalla de la hora (no un paso 4), justo debajo de «comunícate con soporte»,
  como lo escribe la especificación §2.1; en Configuración › Licencia es una sección aparte, con cualquier sesión, solo
  en la computadora principal y con una licencia (sin licencia no hay a qué aplicarlo).
- **`LICENSE_LOCAL_ONLY` de esta ruta** dice «El archivo de desbloqueo se importa en la computadora principal.»; el
  escritorio sigue mostrando su texto fijo de ese código (no cambia: el botón solo aparece en la computadora principal).
- **Capacidad en `router.go` justo después de `license-v1`** (y no al final), para no chocar con la línea de la Fase E.

### Para el revisor independiente (seguridad: §2 y §3)

- `unlockaccept.go` completo, en especial `prepareUnlockLocked` (la unión, la licencia aceptada más reciente y el reloj
  usado), `AcceptUnlock` (orden 1-2-3 con `replaceTrustedTimeLocked` de la L1) y `syncUnlockCopies`/`applyDatabaseUnlocksLocked`
  (que nunca quiten un usado y que no puedan bajar la hora).
- Que ningún camino deje la hora baja sin el `unlock_id` en `estado.json`, ni el `unlock_id` en alguna copia sin la hora
  baja: pruebas `TestAcceptUnlockIsNotSpentWhenNotSaved`, `TestAcceptUnlockNotSavedKeepsTheFileUnused` (unix) y la
  subprueba de la ruta con `identity/licencia` de solo lectura.
- Carreras: dos importaciones a la vez (`TestAcceptUnlockTwiceAtTheSameTime`, y por la API en
  `TestStageL2LicenseTimeUnlock`); una licencia aceptada entre `CheckUnlock` y `AcceptUnlock` (se vuelve a verificar; se
  audita «no se aplicó» con el motivo).
- Reinicios y copias: `estado.json` borrado, respaldo viejo de la base, `estado.json` con un usado mal formado
  (`TestAcceptUnlockReplacesTheTrustedTimeOnce`, `TestUsedUnlocksInTheStateAreValidated`, `TestAcceptUnlockWithTheDatabase`).
- Límite que sigue (§12 del contrato, como R2-3 de la L1): quien borra `estado.json` **y** vacía `app.license_used_unlocks`
  (o restaura una instantánea completa de la computadora) puede volver a usar un archivo dentro de sus 24 horas; con eso
  solo vuelve a bajar la hora al mismo `issued_at`.
- `license_unlock.go`: auditoría antes de aplicar, rechazos auditados, `LICENSE_LOCAL_ONLY` sin `access.denied`.

### Archivos

- Go: `backend/internal/licensing/unlockaccept.go` (nuevo), `store.go`, `manager.go`, `datapresence.go`;
  `backend/internal/administration/license_unlock.go` (nuevo), `license_clock.go`, `reports.go`, `service.go`;
  `backend/internal/httpapi/router.go`; `backend/migrations/0032_licencias_v1_1.sql` (nuevo).
- Pruebas Go: `licensing/unlockaccept_test.go`, `unlockaccept_unix_test.go`, `unlockaccept_integration_test.go`,
  `manager_test.go` (campos del falso); `administration/license_unlock_acceptance_test.go`, `license_gate_test.go`
  (ruta local); `httpapi/capability_l2_unlock_test.go`; `database/stagel2_upgrade_test.go`, `stage9h_upgrade_test.go`.
- Rust: `desktop/src-tauri/src/license_files.rs`, `main.rs`, `build.rs`, `permissions/diagnostics.toml`.
- Escritorio: `desktop/src/pages/license/UnlockFileImport.tsx` (nuevo), `ClockBlockPage.tsx`, `LicensePage.tsx`,
  `desktop/src/services/license.ts`, `licenseOperations.ts`, `auditActions.ts`, `desktop/src/pages/stageL2Unlock.test.tsx`
  (nuevo); `desktop/e2e/native-driver.ts`, `workflow-stagez-l2-unlock.spec.ts` (nuevo).
- Documentación: `docs/API_V1.md`, `docs/licencias/DESBLOQUEO_SOPORTE.md`.
- Metadatos: `config/product.json` (esquema 32), `backend/internal/product/metadata.json`,
  `desktop/src/generated/product.json`.

### Pruebas

| Prueba                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | Resultado                                                                                  |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------ |
| `go test -race -run Unlock ./internal/licensing/` (nuevas: válido y una sola vez —reinicio, `estado.json` borrado, base restaurada—, 15 rechazos con su motivo y sin cambios —otra computadora, otra licencia/activación, alterado, llave no confiable, de más, de menos, otro entorno, una licencia, texto, vacío, grande, código y respuesta de la L1—, antes/después de la ventana y su extremo, sin licencia, copiada/sin huella/sin identidad, base caída, copia de la hora que falla, segunda copia que falla y Flush, 8 a la vez, `estado.json` inválido, grupos) | Pasan                                                                                      |
| `ISO_TAG=B iso.sh go-unit` (vet normal e integración, `test -race` de todo el backend, Windows)                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | Estado 0, 40 paquetes `ok` (incluye `support_retired_test` de R con el servidor compilado) |
| `go-int ./internal/administration` (completo, con `TestStageL2LicenseTimeUnlock`), `./internal/licensing` (completo, con `TestDatabaseUsedUnlocksCopy` y `TestAcceptUnlockWithTheDatabase`), `./internal/database` (completo, con `TestStageL2Upgrade`)                                                                                                                                                                                                                                                                                                                  | Estado 0 (327 s, 17 s, 20 s)                                                               |
| `go-int ./internal/operations` con `ISO_RUN='TestStageL1LicenseGate                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | TestReviewR2                                                                               | TestStageK1KitchenDisplay'` | Estado 0 |
| Vitest completo (`iso.sh vitest`, con `stageL2Unlock.test.tsx`: 18 casos)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | 114 archivos, 1098 pruebas, todas pasan                                                    |
| `iso.sh cargo` (con `unlock_files_are_checked_before_reaching_go`)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | 124 pasan, 4 ignoradas                                                                     |
| `iso.sh build` (`tsc --noEmit` y Vite)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | Estado 0 (después de `3fc5db55`)                                                           |
| Playwright `workflow-stagez-l2-unlock` Chromium y WebKit (simulador 8324, Go 8321, vista previa 8323, sin activar 8325)                                                                                                                                                                                                                                                                                                                                                                                                                                                  | 1/1 y 1/1                                                                                  |
| Playwright Chromium `workflow-stagel1-` + `workflow-stagez-l2-` juntas                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | 7/7 (activación ×2, hora L1, avisos, cupos, hora L2, desbloqueo)                           |
| `format`, `fmt-check`, `sync-check`; `md5` de la especificación antes y después                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | Sin diferencias; «Metadatos coherentes»; `0ab8633a…`                                       |
| `git merge-tree` de `etapa-l2-b` con `etapa-l2-e` (`1636be1d`) y `etapa-l2-d` (`53d17f1a`)                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | Sin conflictos                                                                             |

Capturas (tema claro) en `$SP/l2/capturas-B/`: `{chromium,webkit}-desbloqueo-l2-pantalla-de-la-hora.png`,
`-antes-de-corregir-la-hora.png` y `-configuracion-licencia-ya-usado.png`.

**No verificado**: `go-int ./cmd/ad-el-pos-server` (no se tocó el arranque: el gestor carga la copia nueva dentro de
`Load`), el resto de `go-int ./internal/operations`, WebKit de las especificaciones de la L1, Android (no cambia nada que
llegue a las aplicaciones) y la regresión completa (Fase G). No se llamó a `licensing.sicrat.com` ni se leyó el archivo de
códigos.

### Para el coordinador

- **Posibles choques con la Fase E** al unir: `httpapi/router.go` (mi línea va después de `license-v1`),
  `desktop/src/services/license.ts` (mi bloque va después de `licenseErrorText`, más el caso `LICENSE_UNLOCK_INVALID`),
  `LicensePage.tsx` (mi sección va después del bloque de «Administrar la licencia», más dos importaciones) y
  `docs/API_V1.md` (subsección nueva al final de la sección de la hora). Con la E de ahora, `merge-tree` no da conflictos.
- **Fase G**: la lista de capacidades de `docs/API_V1.md` (cerca de la línea 62) y `CLAUDE.md` / `INTEGRACION.md` no
  mencionan todavía `license-unlock-v1`, la 0032 ni la pantalla: se dejaron para la documentación de la etapa.
- El texto de escritorio de `LICENSE_STATE_NOT_SAVED` dice «No se pudo guardar la licencia…»; con el desbloqueo se
  entiende, pero dice «licencia». No lo cambié (es de la L1).

## Fase E · La función `cloud` («Reportes en línea»)

Árbol `$SP/wt/l2-e`, rama `etapa-l2-e` (desde `141f7267`, con la Fase A), `ISO_TAG=E`, puertos 8331–8336. En paralelo con
la Fase B. Las rutas son relativas a la raíz del repositorio y las líneas, de `1636be1d`.

### Qué se hizo

1. **El backend lee la función** (`e84f850c`).
   - `backend/internal/licensing/features.go:141` `FeatureStatus` (`Active`, `Reason`, `Term`) y `:152`
     `EvaluateFeatureStatus`: usa el `EvaluateFeature` de la Fase A y agrega la condición firmada solo si la clave está
     en `features` y su condición está bien formada (L2-D7: de una condición mal formada no se muestra nada). Con la
     licencia revocada o vencida la condición se conserva (informativa; la función está inactiva).
   - `licensing/status.go:96` `Status.Cloud`, y `manager.go:773` la calcula en `statusLocked` con el mismo
     `EffectiveNow` que el estado (§5.6): atrasar el reloj no la prolonga. Sin licencia válida, en una instalación
     copiada o sin huella queda en cero (inactiva). Todavía no se usa para nada más.
2. **API v1** (`d6def4b9`).
   - `administration/license.go:115` `license.cloud` (`licenseCloudView`, `:124`; `cloudView`, `:134`) en
     `GET license/status` con sesión y en las respuestas de las rutas de la licencia que devuelven el estado:
     `{active, reason, source, until, grace_days, grace_ends_at}`. `reason` es el motivo de `EvaluateFeature`;
     `grace_ends_at` = `until` + `grace_days` × 86 400 s; los cuatro de la condición son `null` sin la función o con una
     condición mal formada. Fechas en UTC con el formato de las demás de la licencia.
   - Capacidad **`license-cloud-v1`** (`httpapi/router.go:92`, y `clientversion_test.go`).
   - OpenAPI: `LicenseStatus.license.cloud` (obligatorio) → `#/components/schemas/LicenseCloud`
     (`apicontract/openapi.json:8061`, `additionalProperties: false`), la descripción de `features` (D-10: solo
     `cloud.active` decide) y la de `getLicenseStatus`. `docs/API_V1.md:1243`, sección «Reportes en línea»: la función
     `cloud` de la licencia (etapa L2, Fase E)», y una línea en la de `getLicenseStatus`.
   - **Vista coherente** (revisión pedida): `license.cloud` va **solo** en `license/status`. `LicenseSummary` (`auth/me`,
     `restaurant/state`, la pantalla de cocina) y `LicenseDeviceSummary` (sin sesión) no cambian. El vigilante sí la
     considera: `licenseSnapshot.CloudReason` (`administration/license_monitor.go:60` y `:73`) hace que un cambio de la
     función **sin revisión nueva** (el agregado pasa su `until` y entra en su tolerancia, o la termina) publique
     `license.changed`, como cualquier cambio de la licencia; un cambio con revisión nueva ya avisaba (por `Revision`).
     No se audita como `license.state_changed`: no es un estado de la licencia.
3. **Escritorio** (`387a1430`).
   - `desktop/src/services/license.ts:240` `licenseCloudCapability`, `LicenseCloud` y `:261` `cloudText` (L2-D3):
     inactiva por cualquier motivo → «No incluido»; activa con `source: plan` → «Incluido en el plan» (también en su
     tolerancia); activa con otro `source` (agregado, o un origen desconocido, que se trata como agregado) → «Agregado
     activo hasta el <until>» o, con `reason: grace`, «… hasta el <grace_ends_at>»; sin fecha, «Agregado activo». La
     fecha usa `licenseDate`, el formato de «Vencimiento» y «Fin de la tolerancia» en la misma pantalla.
   - `desktop/src/pages/license/LicensePage.tsx:171`: la línea «Reportes en línea» en los datos de la licencia, después
     de «Fin de la tolerancia», solo con la capacidad y con `license.cloud` (escondida con un servidor anterior y sin
     licencia).
4. **Android no cambia** (comprobado en el código):
   - todo el JSON de la API v1 se lee con `ApiJson`, que ignora los campos desconocidos
     (`android-core/network/src/main/kotlin/com/adelpos/core/network/api/ApiJson.kt:11`; lo usan `ServerApi.kt:62` y
     `android/core/data/.../waiter/WaiterApi.kt:395`);
   - `LicenseSummaryDto` solo lee `state`, `grace_days_remaining` y `clock`
     (`android-core/network/.../license/LicenseStatusRepository.kt:20-25`), en `auth/me`, `restaurant/state`
     (`android/core/data/.../waiter/WaiterDtos.kt:154`, `PrecheckRepository.kt:41`) y la pantalla de cocina
     (`cocina/app/.../board/KitchenDisplayDtos.kt:46`, `:114`); de todos modos esos objetos no cambian;
   - un `license.changed` de más (solo cuando la función cambia con el tiempo) solo hace volver a leer el estado.
5. **Pruebas** (`e84f850c`, `d6def4b9`, `387a1430`, `1636be1d`): ver la tabla.

### Decisiones propuestas

- **Forma de `license.cloud`**: `{active, reason, source, until, grace_days, grace_ends_at}` dentro de `license` (que es
  `null` sin licencia válida), siempre presente con licencia. `reason` expone el motivo estable de la referencia
  (`active`, `grace`, `license_revoked`, `license_expired`, `not_in_features`, `without_terms`, `malformed_terms`,
  `expired`) para la etapa de la nube y para elegir la fecha del agregado en su tolerancia. `grace_ends_at` lo calcula
  Go (como `license.grace_ends_at`): el escritorio no suma días. _Porqué_: Go es la única autoridad de las fechas; el
  contrato no fija la forma y es lo mínimo para los textos de L2-D3.
- **Solo en `license/status`**: ni en `LicenseSummary` (`auth/me`, `restaurant/state`, cocina) ni en el resumen sin
  sesión. _Porqué_: la especificación lo pide en `license/status`; ninguna terminal lo muestra y agregarlo a respuestas
  que se leen cada 5 s no sirve a nadie. Una terminal que quiera mostrarlo lee `license/status` con sesión (no pide
  permiso).
- **`license.changed` también cuando la función cambia con el tiempo** (`CloudReason` en el vigilante), para que
  Configuración › Licencia no quede con un texto viejo; no es un `license.state_changed`.
- **La «hora no confiable» no apaga la función**: la condición 2 de la §4.1 es el estado temporal de la §5.6 (vigente o
  tolerancia), no el estado de la §6; el ahora efectivo ya impide prolongarla atrasando el reloj. No cambia nada hoy
  (la función no se usa); la etapa de la nube puede decidir no enviar mientras la hora esté en duda.
- **«Incluido en el plan» sin fecha**, también cuando la función por plan está en su tolerancia o tiene un `until`
  anterior al vencimiento (catálogo que quitó `cloud` del plan, §11.5): es el texto de la especificación; la fecha solo
  la lleva el agregado (L2-D3). **«Agregado activo» sin fecha** queda solo como defensa: Go siempre informa `until` de
  una función activa (el contrato nunca firma `until` nulo).
- **Licencia «cerrada»** (L2-D3) se tomó como revocada por `deactivated` (liberada) o `transferred`: las tres dan
  `license_revoked` y «No incluido» (probadas).

### Archivos

- Backend: `backend/internal/licensing/features.go`, `status.go`, `manager.go`, `cloud_status_test.go` (nuevo);
  `backend/internal/administration/license.go`, `license_monitor.go`, `license_cloud_test.go` y
  `license_cloud_acceptance_test.go` (nuevos); `backend/internal/httpapi/router.go`, `clientversion_test.go`;
  `backend/internal/apicontract/openapi.json`, `contract_license_integration_test.go`.
- Documentación: `docs/API_V1.md`.
- Escritorio: `desktop/src/services/license.ts`, `desktop/src/pages/license/LicensePage.tsx`,
  `desktop/src/pages/stageL2Cloud.test.tsx` (nuevo), `desktop/e2e/workflow-stagez-l2-cloud.spec.ts` (nuevo).
- **Archivos compartidos con la Fase B** (bloques propios, para la fusión): `licensing/status.go` (un campo después de
  `Features`), `manager.go` (tres líneas en `statusLocked` después de copiar `Features`), `features.go` (bloque al
  final), `administration/license.go` (campo de `licenseView`, tipo nuevo y una línea), `router.go` (al final de la
  lista), `openapi.json` (`license.cloud` y `LicenseCloud` después de `LicenseStatus`), `docs/API_V1.md` (sección
  nueva antes de «Licencia: estado, hora del equipo y rechazos»), `license.ts` (un campo de `LicenseDetails` y un bloque
  después de `environmentLabel`), `LicensePage.tsx` (importaciones y la línea en los datos de la licencia).
- No se tocó la hora, el `.unlock`, la herramienta de soporte, la migración, las versiones ni las herramientas de
  prueba de la Fase A.

### Pruebas

| Prueba                                                                                                                                                                                                                                                                                                                                                                                                                                                           | Resultado                                                                                          |
| ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- |
| `TestStatusCloud` (`licensing`, 15 casos): por plan; por plan con la licencia en tolerancia; agregado vigente, en su tolerancia y vencido (límite exclusivo); licencia vencida (con la tolerancia de la función sin agotar); revocada, liberada y transferida; condición mal formada (`source` vacía y tolerancia 31); `source` desconocida; 1.1 sin la función; 1.0 sin funciones; 1.0 con `features.cloud`                                                     | Pasa                                                                                               |
| `TestStatusCloudFollowsTheEffectiveNowAndNewRevisions`: sin licencia, revisión nueva, reloj atrasado (no la prolonga) e instalación copiada                                                                                                                                                                                                                                                                                                                      | Pasa                                                                                               |
| `TestLicenseStatusViewCloud` y `TestLicenseSnapshotFollowsTheCloudFeature` (`administration`, unidad): el JSON exacto de `license.cloud` y el aviso con la misma revisión y el mismo estado                                                                                                                                                                                                                                                                      | Pasan                                                                                              |
| `TestStageL2CloudFeatureFromTheLicensePanel` (`administration`, integración, simulador con TLS): sin la función → el panel agrega el agregado → «Buscar actualización» (`license/refresh`) lo muestra y publica `license.changed`; el panel lo quita → la consulta diaria (`Client.RunBackground`) trae la revisión y el vigilante avisa; agregado por un día → entra en su tolerancia y la termina, cada vez con `license.changed`, sin `license.state_changed` | Pasa                                                                                               |
| `TestContractV1License` (`apicontract`): `license/status` con la licencia vencida, por plan, agregado en su tolerancia y mal formada, contra `getLicenseStatus`, `LicenseStatus` y `LicenseCloud` exactos                                                                                                                                                                                                                                                        | Pasa                                                                                               |
| `TestClientMinimumVersionByKind` (`httpapi`, anuncia `license-cloud-v1`), `TestDocumentStructure` y `TestDocumentedInAPIV1` (`apicontract`)                                                                                                                                                                                                                                                                                                                      | Pasan                                                                                              |
| `ISO_TAG=E iso.sh go-unit` (vet normal e integración, `test -race` de todo el backend, compilación y vet para Windows)                                                                                                                                                                                                                                                                                                                                           | Aprobado (41 paquetes `ok`)                                                                        |
| `go-int ./internal/licensing ./internal/apicontract ./internal/administration` (completos)                                                                                                                                                                                                                                                                                                                                                                       | Estado 0 (15 s, 55 s y 323 s), incluidos `TestContractV1` y todas las pruebas de la licencia de L1 |
| `go-int ./internal/operations` con las tres pruebas que usan `licensingtest` (`TestReviewR2DefectClockLoweringIsNotAtomicWithItsAudit`, `TestStageL1LicenseGate`, `TestStageK1KitchenDisplay`)                                                                                                                                                                                                                                                                   | Estado 0 (74 s)                                                                                    |
| Vitest completo (`iso.sh vitest`: `tsc --noEmit` y 113 archivos), con `stageL2Cloud.test.tsx` (los textos de L2-D3 y la línea con y sin la capacidad)                                                                                                                                                                                                                                                                                                            | 1083 de 1083 pasan                                                                                 |
| Playwright `workflow-stagez-l2-cloud.spec.ts` sola, Chromium y WebKit (`ISO_LICENSE_SIM=1`, simulador 8334, sin activar 8335, Go 8331, vista previa 8333)                                                                                                                                                                                                                                                                                                        | Pasa en los dos                                                                                    |
| La misma junto con `workflow-stagel1-` (activación ×2, hora, avisos, cupos), Chromium y WebKit                                                                                                                                                                                                                                                                                                                                                                   | 6 de 6 en cada motor                                                                               |
| `format`, `fmt-check`; `md5` de la especificación antes y después                                                                                                                                                                                                                                                                                                                                                                                                | Sin diferencias; «All matched files use Prettier code style!»; `0ab8633ab14a76c149337b83c97fe880`  |

La especificación de Playwright: 1) por plan, «Incluido en el plan»; 2) agregado vigente, «Agregado activo hasta el
<until>» con la fecha formateada en el navegador igual que la pantalla; 3) agregado en su tolerancia, con el fin de la
tolerancia; 4) sin la función y con la licencia vencida (firmada por plan), «No incluido»; 5) con el simulador,
`/_prueba/nube` y «Buscar actualización» lo agregan y lo quitan. Capturas en tema claro (solo la pantalla cambiada):
`$SP/l2/capturas-E/{chromium,webkit}-reportes-en-linea-{plan,agregado,no-incluido}.png`.

No verificado aquí: `go-int ./cmd/ad-el-pos-server` (no cambió nada que use), el resto de `go-int ./internal/operations`,
`cargo` (sin cambios en Rust), la suite completa de Playwright y Android (sin cambios). No se llamó a
`licensing.sicrat.com` ni se leyó el archivo de códigos.

### Observación sobre el arnés (no se cambió)

`iso.sh <árbol> browser` necesita la ruta **absoluta** del árbol con `ISO_LICENSE_SIM=1`: con `wt/l2-e` relativa,
`go build -o "$TREE/bin/license-test"` corre dentro de `backend/` y deja el binario en `backend/wt/l2-e/bin/`, y el
simulador no arranca («el servidor de licencias simulado no arrancó»). Con `$SP/wt/l2-e` funciona. Se borró la carpeta
que quedó por error.

### Commits

| Commit     | Título                                                                                                             |
| ---------- | ------------------------------------------------------------------------------------------------------------------ |
| `e84f850c` | la función cloud en el estado de la licencia (Status.Cloud con el ahora efectivo)                                  |
| `d6def4b9` | license.cloud en license/status, capacidad license-cloud-v1 y aviso license.changed de la función                  |
| `387a1430` | línea «Reportes en línea» en Configuración › Licencia con los textos de L2-D3                                      |
| `1636be1d` | prueba de Playwright de «Reportes en línea» (license-test issue con cloud y Buscar actualización con el simulador) |

## Uniones del coordinador (A, R, C y D)

- **Fase A**: avance rápido de `etapa-l2` (`141f7267`, con su avance).
- **Fase R** en `etapa-l2-merge` (`f22d2800`), sin conflictos. Después, el seguimiento R-1 (`54a407e6`): fuera
  `SupportKey`, `NewSupportKey` y `Respond` de `licensingtest` y `support_retired.go`; la guardia busca también esos
  nombres. El parche de R no aplicaba tal cual porque la Fase A ya había cambiado la línea 176; se hizo a mano.
- **Fase C** (`da31145c`): dos conflictos, resueltos conservando lo de las dos partes:
  - `administration/license_clock.go`: el bloque de acciones queda solo con `timeCheckAction` y el final del archivo
    sin `futureOperations*` (C) ni el desbloqueo viejo (R);
  - `operations/review_r2_clock_integration_test.go`: las importaciones.
  - Además, un `import` sin uso en `workflow-stagel1-clock.spec.ts` que dejó la unión (`780f37da`).
- **Fase D** (`a30023af`), sin conflictos.
- **Pruebas sobre la unión** (`ISO_TAG=M`, registros en `$SP/l2/merge-logs/`):

| Prueba                                                                                                        | A+R+C                                                                                                                                 | A+R+C+D                                                                                                                                                                                                     |
| ------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `fmt-check` y `sync-check`                                                                                    | Aprobado                                                                                                                              | Aprobado                                                                                                                                                                                                    |
| `go-unit`                                                                                                     | Falló solo `TestCatalogImageCountsScansAfterStrayByteAfterSOI` (mide tiempo: 552 ms con seis agentes trabajando; no la toca la etapa) | Aprobado                                                                                                                                                                                                    |
| `go-int` de `licensing`, `administration` y `licenseseats`                                                    | Aprobado                                                                                                                              | Falló una vez `TestStage9HLegacyMigrationRoutes/reemplazo_confirmado` (lee la auditoría justo después de ver la corrida terminada); sola, aprobó 2 de 2. La etapa no toca la migración del sistema anterior |
| `go-int ./internal/operations` (pruebas de licencia y hora)                                                   | Aprobado                                                                                                                              | Aprobado                                                                                                                                                                                                    |
| Vitest                                                                                                        | Falló por el `import` sin uso                                                                                                         | 1084 de 1084                                                                                                                                                                                                |
| `npm run build`                                                                                               | Falló por el mismo `import`                                                                                                           | Aprobado                                                                                                                                                                                                    |
| `cargo`                                                                                                       | 123 aprobadas                                                                                                                         | No se repitió (D no toca Rust)                                                                                                                                                                              |
| Playwright Chromium (`workflow-stagel1-*`, `workflow-stagez-l2-*` y, con D, `workflow-stage9g-two-terminals`) | No arrancó (`import`)                                                                                                                 | 8 de 9: falló `workflow-stage9g-two-terminals` (esperaba «2 × Caldo 9G-C» tras resolver el conflicto); sola, con el simulador, aprobó 2 de 2. Queda para la regresión de la Fase G                          |
| Playwright WebKit (lo mismo)                                                                                  | No arrancó (`import`)                                                                                                                 | 9 de 9                                                                                                                                                                                                      |

## Fase F · Pruebas contra `licensing.sicrat.com` y lista del propietario (03/12/2026)

Lo hizo el agente de la Fase F, sin árbol de trabajo propio y **sin commits**: todo vive en `$SP/l2/f/`. Autorizado
por el propietario para esta fase (especificación §0 y §6), solo con instancias de desarrollo separadas del servicio
instalado.

### Reglas de la fase (cumplidas)

- **Los códigos** solo los leyó `g.py` dentro de su proceso (como en la L1): nunca se abrieron, imprimieron, copiaron ni
  escribieron. Aquí se nombran «la Mensual» y «la Prueba». **La Perpetua no se usó** (`g.py` la rechaza).
- **Nunca se tocó** el servicio instalado (8181, 8443, 55432, `/Library/Application Support/AD-EL POS`), la hora de la
  Mac ni el panel de licencias. El reloj de cada instancia es el simulado (`ADEL_TEST_CLOCK_FILE=<instancia>/reloj`).
- **Instancias**: Go temporales en `test_mode`, con `ADEL_LICENSE_ALLOW_REMOTE=1`, una base `adel_pos_test_f_…` del
  clúster 55499 por cada encendido (se borra al apagar) y su `identity/` propia. Puertos de `ISO_TAG=F` (8381–8388).
- **Binario**: `$SP/l2/f/bin/ad-el-pos-server`, compilado con el entorno de `iso.sh` (Go de `.tools`,
  `GOFLAGS=-mod=readonly`, `GOPROXY=off`) desde `$SP/wt/l2-merge`, rama `etapa-l2-merge`, commit
  **`ad3609802176851c0d6a1af9b87308151216510d`** (A, B, C, D, E y R unidas). SHA-256
  `741ec23cf75773ae7af69be6511ccf614614aa7d6378508cfef4c514ccb117ce`. Dice versión 0.18.0 (la sube la Fase G).

### Instancias

| Nombre    | Carpeta                       | `ISO_TAG` · puertos | `server_id`  | Licencia                                 | Estado final                                                                                                                                                                                                                                                                            |
| --------- | ----------------------------- | ------------------- | ------------ | ---------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `prueba`  | `$SP/l2/f/instancias/prueba`  | F · 8381 / 8382     | `924f7b56-…` | La Prueba, `activation_id` `131b7176-…`  | La Prueba **liberada**: rev. 8, `revoked` / `deactivated`. Apagada, base borrada                                                                                                                                                                                                        |
| `mensual` | `$SP/l2/f/instancias/mensual` | F · 8383 / 8384     | `eba11c89-…` | La Mensual, `activation_id` `e75a4afe-…` | La Mensual **activada** (rev. 4, con el agregado `cloud`); el `.unlock` del propietario (`c1c1fc1b-…`) ya importado: hora confiable en el `issued_at` (06:11:20Z) y luego la real, sin bloqueo. Queda **para los pasos 3 y 4 de la lista**. Apagada, base borrada, reloj simulado vacío |

- Las dos son **identidades nuevas** (decisión propuesta F-1). Las de la L1 (`~/.adel-pos-dev/instancias-l1/`) no se
  tocaron.
- La Mensual se activó primero, por prioridad del coordinador (el propietario esperaba para el panel), y se avisó en
  `$SP/l2/f/mensual-activada.txt`.
- Antes de activar se esperó a que pasara el primer turno de la consulta automática (1 a 5 min después de arrancar),
  como en la L1: en ninguna hubo consultas automáticas (`server.log` solo tiene las operaciones de abajo).

### Lo que se ejecutó contra `licensing.sicrat.com` (redactado)

Todas las horas son UTC del 03/12/2026.

| Hora        | Instancia | Operación                                                                                      | Respuesta                                                                                                                                                                                                                                                                                                                                                     |
| ----------- | --------- | ---------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 06:05:59    | `mensual` | Activar la Mensual (`license/activate`)                                                        | 200, «Vigente», **rev. 3**, `subscription`/`monthly`, Plan premium (5 / 10 / 5), `period_starts_at` 23/11/2026 21:26:46Z, vence 23/12/2026 21:26:46Z, tolerancia 5 días (28/12), `features: {}`                                                                                                                                                               |
| 06:06:35    | `prueba`  | Activar la Prueba                                                                              | 200, «Vigente», **rev. 7**, `trial`, Plan elemental (3 / 3 / 3), vence 23/02/2027 21:24:07Z, `features: {}`                                                                                                                                                                                                                                                   |
| 06:06:42    | `prueba`  | «Buscar actualización» (`license/refresh`)                                                     | 200, la misma rev. 7, aceptada                                                                                                                                                                                                                                                                                                                                |
| 06:06:48    | `prueba`  | «Comprobar la hora con internet», reloj en la hora real                                        | 200 `matches: true`, `unlock_required: false`, `replaced: false`; `server_time` del desafío 06:06:48.29Z; la última hora confiable **se quedó** en 06:06:42.27Z (antes y después, en memoria y en `estado.json`)                                                                                                                                              |
| 06:07:13    | —         | (el propietario agregó `cloud` en el panel)                                                    | El servidor firmó la rev. 4 de la Mensual                                                                                                                                                                                                                                                                                                                     |
| 06:07:14    | `prueba`  | Lo mismo con el reloj simulado **−2 h** (prueba 15 de la guía)                                 | 409 `LICENSE_TIME_MISMATCH`, «Corrígela a jueves 3 dic 2026, 00:07…», `difference_minutes: -119`; detenida antes y después, la hora confiable **sin cambio** (06:06:49.58Z). Con el reloj de regreso, el bloqueo se quitó solo (`license.clock_unblocked`)                                                                                                    |
| 06:07:39–41 | `prueba`  | Programa propio `raw serie` y `raw desafio` (abajo)                                            | Todo como dice la §8.7                                                                                                                                                                                                                                                                                                                                        |
| 06:07:58    | `prueba`  | «Liberar» (`license/deactivate`, con `propietario.sh liberar`)                                 | 200, «Revocada» `deactivated`, **rev. 8** (cierre firmado)                                                                                                                                                                                                                                                                                                    |
| 06:08:17    | `mensual` | «Buscar actualización» (`propietario.sh nube`)                                                 | 200, **rev. 4**, `features: {cloud: true}`, `feature_terms.cloud: {source: addon, until: 2026-12-23T21:26:46.934800Z, grace_days: 5}`; `license.cloud.active: true`                                                                                                                                                                                           |
| 06:09:58    | `mensual` | «Comprobar la hora con internet» bloqueada (`propietario.sh bloquear 20m`, prueba sin archivo) | 200 `matches: true`, **`unlock_required: true`**, la hora confiable sin cambio                                                                                                                                                                                                                                                                                |
| 06:11:20    | —         | (el propietario generó el `.unlock` en el panel y lo dejó en `~/.adel-pos-dev/unlock/`)        | `adelpos-desbloqueo-eba11c89-20261203-0011.unlock`: `typ` `adelpos-unlock+jws`, `kid` `adelpos-test-202611-1`, `schema_version` 1.1, `environment` test, los 10 campos de la §9.3; `unlock_id` `c1c1fc1b-…`, la licencia `1ffc30d7-…`, la activación `e75a4afe-…` y el `server_id` `eba11c89-…` de la instancia; `issued_at` 06:11:20.73Z, `expires_at` +24 h |
| 06:13:46    | `mensual` | `propietario.sh bloquear` (reloj +24 h, de regreso a la real) y «Comprobar la hora»            | Hora confiable 04/12 06:13:41Z, `clock.blocked: true`; 200 `matches: true`, `unlock_required: true`                                                                                                                                                                                                                                                           |

Además, sin servidor de licencias (en la instancia):

- un `.lic` importado como `.unlock` → 400 `LICENSE_UNLOCK_INVALID`, motivo `altered` (auditoría: `code:
invalid_header`, el `typ` cruzado), en `prueba` y en `mensual` (bloqueada). No gasta nada;
- **el `.unlock` real del propietario** (`propietario.sh desbloquear`, 06:13:54Z), con la instancia detenida y su reloj
  en la hora real:
  - **aceptado** (200, `accepted: true`): la hora confiable pasó de 04/12 06:13:41Z (adelantada) a **03/12
    06:11:20.73Z**, el `issued_at` del archivo, aunque es menor (§9.3); `clock.blocked: false` al instante; fuente
    `support_unlock`; `used_unlocks: [c1c1fc1b-…]`;
  - **el mismo archivo otra vez** → 400 `LICENSE_UNLOCK_INVALID`, motivo `used` («Este archivo de desbloqueo ya se usó
    en esta computadora…»; auditoría `code: unlock_reused`);
  - **el mismo archivo como `.lic`** (`license/import`) → 400 `LICENSE_FILE_INVALID` (`invalid_header`), «Tu licencia
    actual no cambió»: sigue la rev. 4;
  - auditoría: `license.clock_blocked`, **`license.time_unlocked`** (antes `last_activity_time` 04/12 06:13:41Z;
    después `unlock_id`, `license_id`, `activation_id`, `issued_at`, `expires_at`, `kid`, `sha256` del archivo,
    `local_time` y la hora nueva; **sin motivo**, L2-D4), `license.clock_unblocked`,
    `license.time_unlock_rejected` (`used`) y `license.import_rejected`;
  - **después de apagar y volver a levantar** (base nueva, solo queda `estado.json`): importarlo otra vez sigue
    rechazado como `used` (06:14:07Z);
  - **`estado.json`**: `last_trusted_time` 06:11:20.73Z con fuente `support_unlock` justo después de aceptarlo, y
    `used_unlocks` con `c1c1fc1b-…` (licencia, activación, `issued_at`, `expires_at`, `accepted_at` 06:13:54.52Z y
    `previous_trusted_time` 04/12 06:13:41Z);
  - **`app.license_used_unlocks`** (la segunda copia, en la base): **no se consultó** en la base de esa corrida, que
    `propietario.sh` borró al apagar antes de que el coordinador lo pidiera. En una base nueva la tabla está vacía:
    `Load` no la rellena desde `estado.json` (solo completa una fila que quedó pendiente), lo que es lo esperado en
    estas instancias que estrenan base en cada encendido (en una instalación real la base no se cambia). El rechazo
    `used` tras reiniciar sale de `estado.json`. Ahora `propietario.sh desbloquear` y `estado` muestran las dos copias
    (orden `desbloqueos` de `g.py`), así que un `.unlock` nuevo lo dejaría comprobado (ver «Lo no verificado»).

#### La licencia 1.1 recibida y verificada

- `identity/licencia/vigente.lic`: encabezado `{"alg":"EdDSA","typ":"adelpos-lic+jws","kid":"adelpos-test-202611-1"}`,
  `schema_version: "1.1"`, `environment: test`, con `features` y `feature_terms` (vacíos en la rev. 3 y la 7; con
  `cloud` en la rev. 4). Firma de 64 bytes.
- `estado.json`: la revisión aceptada de cada `license_id` con su SHA-256 (Mensual rev. 4, Prueba rev. 8), la última
  hora confiable y su fuente.
- `license/status`: `state: active`, la licencia completa y `license.cloud`:
  - sin la función: `{active: false, reason: not_in_features, source/until/grace_days/grace_ends_at: null}` → «No
    incluido»;
  - con el agregado: `{active: true, reason: active, source: addon, until: 2026-12-23T21:26:46Z, grace_days: 5,
grace_ends_at: 2026-12-28T21:26:46Z}` → **«Agregado activo hasta el 23 de diciembre de 2026 a las 3:26 p.m.»**;
  - la Prueba liberada: `{active: false, reason: license_revoked}` → «No incluido».
    El texto se calculó con la regla de `cloudText` (`desktop/src/services/license.ts`, L2-D3) y el mismo
    `Intl.DateTimeFormat('es-MX', {dateStyle: 'long', timeStyle: 'short'})` en la zona del restaurante
    (`America/Monterrey`), con el Node de `.tools`; no se vio en la pantalla del escritorio.
- `server.log`: `license_server_ok` con la acción, el estado y la revisión de cada operación (5 en total).
- Copias redactables (sin códigos) en `$SP/l2/f/lic/`: `mensual-rev3.lic`, `mensual-rev4-cloud.lic`,
  `prueba-rev7.lic` y `prueba-rev8-cierre.lic` (0600).

#### Un `request_id` nuevo por desafío (§8.7)

La instancia no deja el `request_id` en la auditoría ni en la bitácora (`licenseAuditDetails` solo guarda estado,
licencia y revisión), así que se comprobó con el programa propio `$SP/l2/f/raw/main.go` (solo la biblioteca estándar;
binario `$SP/l2/f/bin/raw`), que repite el flujo de `refresh` con la llave de licencias de la instancia `prueba`
(`identity/license-key.pem`) sin instalar nada. Resultado (`$SP/l2/f/raw-resultados.jsonl`):

| Paso | Envío                                                            | Respuesta                                                          |
| ---- | ---------------------------------------------------------------- | ------------------------------------------------------------------ |
| 1    | Desafío 1 + `refresh` con R1                                     | 200, `request_id` R1, rev. 7                                       |
| 2    | Desafío 2 + `refresh` con R2 (nuevo)                             | 200, `request_id` R2, rev. 7 (desafíos y `request_id` distintos)   |
| 3    | El cuerpo de R1 otra vez, byte por byte (el desafío 1 ya se usó) | 200, **exactamente la misma respuesta** (mismo SHA-256 del cuerpo) |
| 4    | Desafío 3 con R1 (otro contenido)                                | **409 `REQUEST_CONFLICT`**, `error.request_id` = R1                |
| 5    | Desafío 3 con R4 (nuevo)                                         | 200, R4: el conflicto **no consumió** el desafío 3                 |

`raw desafio`: el desafío trae `server_time` (a −0.18 s del reloj de la Mac) y dura 300 s. **El defecto G-1 de la L1
(L1-D40: `INVALID_PROOF` en vez de `REQUEST_CONFLICT`) ya está corregido en el servidor v1.1.1.** Que AD-EL POS use un
`request_id` nuevo en cada operación (con su desafío) y el mismo en los reintentos lo cubren el código
(`newRequestID` en cada `activateOrTransfer` y `existingActivationRequest`) y las pruebas de la Fase D; contra el
servidor real no se observó desde dentro de la instancia (ver «Lo no verificado»).

#### La hora

- «Comprobar la hora con internet» compara con el `server_time` del desafío y **no** cambia la última hora confiable:
  con el reloj real, el `server_time` (06:06:48.29Z) era **posterior** a la hora confiable (06:06:42.27Z) y esta no
  subió; con el reloj −2 h, avisó con la hora del servidor, siguió detenida y no cambió nada; detenida con el reloj ya
  correcto, respondió `unlock_required: true`.
- El `server_time` de las **respuestas** con licencia aceptada sí sube la hora confiable (L2-D1): tras la activación y
  el `refresh` la fuente quedó `server_time`.
- «Hora no confiable» con el reloj simulado (`propietario.sh bloquear 20m`): reloj +20 min, la actividad subió la hora
  confiable a 06:29:53Z en 1 min, reloj de regreso → `clock.blocked: true` y `license.clock_blocked` en la auditoría.
  Ese bloqueo de prueba **se quita solo** a las 06:19:53Z (hora confiable − 10 min); no hace falta hacer nada.

### Scripts (en `$SP/l2/f/`)

| Archivo                                            | Qué hace                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| -------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `propietario.sh`                                   | **La parte de la instancia de la lista del propietario**, cada paso con una orden: `estado`, `nube`, `bloquear [desfase]`, `desbloquear [archivo]`, `liberar` y `apagar`. Cada orden enciende la Mensual (8383/8384, en línea, base nueva), hace lo suyo, muestra un resumen redactado y la apaga (la base se borra; la identidad y la licencia se quedan). Variables `INSTANCIA`, `PUERTO` y `PUERTO_RED` para usarlo con otra instancia (así se liberó la Prueba) |
| `herramientas/levantar.sh`                         | Copia adaptada de la L1: `nueva <carpeta>`, `up <carpeta> <puerto> <puerto de red> [--en-linea] [--reloj …] [--bin …]` y `down`. Solo puertos 8381–8388, binario de la fase, bases `adel_pos_test_f_*`, reloj simulado siempre (`<carpeta>/reloj`)                                                                                                                                                                                                                  |
| `herramientas/g.py`                                | Copia adaptada de la L1: `setup`, `status` (con `license.cloud`, el texto de «Reportes en línea», `license.clock` de `auth/me` y la hora confiable de `estado.json`), `licinfo`, `activate`, `refresh`, `deactivate`, **`timecheck`**, **`unlock <archivo>`**, `import`, `auditoria`, `esperar-arranque`, `esperar-actividad` y `raw`. Lee los códigos dentro del proceso, redacta toda salida y **termina con error** si encontrara uno. Rechaza la Perpetua       |
| `herramientas/resumen.py`                          | El resumen en español de cada línea de `g.py` para `propietario.sh`                                                                                                                                                                                                                                                                                                                                                                                                 |
| `herramientas/scan.py`                             | Busca los códigos sin mostrarlos en archivos, carpetas y bases (`pg_dump` en memoria); solo dice «encontrado / no encontrado»                                                                                                                                                                                                                                                                                                                                       |
| `raw/main.go` (`bin/raw`)                          | El programa de la §8.7 (`serie`, `desafio`)                                                                                                                                                                                                                                                                                                                                                                                                                         |
| `resultados.jsonl`, `raw-resultados.jsonl`, `lic/` | Lo obtenido, redactado, y las copias de los `.lic`                                                                                                                                                                                                                                                                                                                                                                                                                  |

Las herramientas originales de la L1 (`~/.adel-pos-dev/instancias-l1/herramientas/`) no se modificaron. La única
carpeta nueva fuera del scratchpad es `~/.adel-pos-dev/unlock/` (0700), para el `.unlock` del propietario.

### Lista para el propietario (en este orden)

Se ejecuta con `P=$SP/l2/f/propietario.sh`. Cada orden tarda menos de un minuto, salvo `bloquear` (unos 2 min). Nunca
toca el servicio instalado ni la hora de la Mac.

**Hecho ya:** la Mensual está activada en la instancia `mensual` (`server_id` `eba11c89-…`, activación
`e75a4afe-…`), con el agregado `cloud` y con el `.unlock` del propietario ya importado. **Pasos 1 y 2: hechos y
comprobados.** Quedan el 2.4 (ver el panel), el 3 (si se pide) y el 4.

1. **La función `cloud` — HECHO y comprobado.** El propietario agregó el agregado en el panel (06:07Z) y `$P nube`
   trajo la rev. 4: `license.cloud.active: true`, `source: addon`, `until` 23/12/2026 21:26:46Z (el corte de la
   licencia, que es también su `expires_at`), «Reportes en línea»: «Agregado activo hasta el 23 de diciembre de 2026 a
   las 3:26 p.m.». Para volver a verlo: `$P nube`.
2. **El `.unlock` — HECHO y comprobado** (el archivo llegó mientras trabajaba y lo importé con el script; resultado
   arriba). Para otro desbloqueo haría falta **un archivo nuevo** del panel: este ya se usó. Los pasos, por si se
   repite:
   1. _(agente)_ `$P bloquear` — adelanta el reloj simulado 24 h, espera a que suba la hora confiable, lo regresa a la
      hora real y comprueba que queda «Hora no confiable» (`clock.blocked: true`) y que «Comprobar la hora con
      internet» responde `unlock_required: true`. Deja la instancia detenida y apagada. (Se probó con `$P bloquear 20m`.)
   2. _(propietario, en el panel)_ Detalle de la Mensual → «Desbloqueo de hora»: escribir un **motivo**, volver a
      autenticarse y descargar el archivo (`adelpos-desbloqueo-eba11c89-<AAAAMMDD-HHMM>.unlock`). Guardarlo en
      **`~/.adel-pos-dev/unlock/`**. Vale **24 horas** desde que se emite. Puede generarse antes o después del paso 2.1
      (no depende del reloj de la instancia), pero se importa dentro de esas 24 horas.
   3. _(agente)_ `$P desbloquear` (toma el `.unlock` más reciente de esa carpeta; o `$P desbloquear <archivo>`). Con
      el reloj de la instancia en la hora real (condición 4 de la §9.3: entre `issued_at − 10 min` y `expires_at`), se
      espera:
      - **aceptado**: `unlock_id`, la hora confiable baja de la adelantada al `issued_at` del archivo y
        `clock.blocked: false`;
      - **el mismo archivo otra vez**: 400 `LICENSE_UNLOCK_INVALID`, motivo `used` («Este archivo de desbloqueo ya se
        usó…»);
      - **el mismo archivo como `.lic`**: rechazado por `license/import` (sigue la rev. 4);
      - auditoría: `license.time_unlocked` (con `unlock_id`, licencia, activación, `issued_at`, `expires_at`, `kid`,
        `sha256` y las dos horas; **sin motivo**, L2-D4), `license.clock_unblocked` y `license.time_unlock_rejected`
        (`used`).
   4. _(propietario, en el panel)_ La sección «Desbloqueos de hora» de la Mensual muestra el desbloqueo con su motivo
      (se cruza por el `unlock_id`).
3. **Quitar `cloud`, si el propietario lo pide:** en el panel, retirar el agregado (firma una revisión sin la función);
   después `$P nube`: se espera la **rev. 5** (o mayor), `features: {}`, `license.cloud.active: false` (`reason:
not_in_features`) y «No incluido».
4. **Liberar la Mensual, cuando lo diga el coordinador:** `$P liberar` → «Revocada» `deactivated` con su cierre
   firmado; la Mensual queda libre en el servidor de licencias.

Si algo se corta: `$P apagar`. Si una orden dice «el reloj simulado tenía el desfase…», es que un `bloquear` se cortó:
la orden lo regresa sola a la hora real.

### Para el coordinador

- **El `.unlock` ya se usó** (lo pidió el coordinador y llegó mientras trabajaba): para repetir el paso 2, el
  propietario tiene que generar otro en el panel. Resumen en `$SP/l2/f/desbloqueo-resultado.txt`.
- **Observación (no es decisión):** la segunda copia de los `.unlock` usados (`app.license_used_unlocks`) no se
  reconstruye desde `estado.json` en una base nueva. Con la regla de L2-D13 (vale la unión de las dos copias) no cambia
  nada mientras exista `estado.json`; si se quisiera que la base también lo recupere (como la copia de la hora
  confiable), sería un ajuste del `Load`, a decidir.

### Decisiones propuestas

- **F-1 · Identidades nuevas para las dos instancias** (el encargo permitía una copia de `mensual/` de la L1). Una
  copia tendría el mismo `server_id` y la misma llave que la original, y dos carpetas con la misma identidad confunden
  el panel y el `.unlock` (que se liga al `server_id`). Las de la L1 se quedan como estaban.
- **F-2 · Dónde vive la Mensual preparada.** Como dice el encargo, en `$SP/l2/f/instancias/mensual` (el scratchpad, en
  `/private/tmp`). **Riesgo**: si la Mac se reinicia o se limpia `/private/tmp` antes de terminar la lista, se pierden
  su identidad (y con ella la activación de la Mensual, que tendría que recuperar el propietario desde el panel), el
  clúster 55499 y el binario. Si la lista se va a alargar, el coordinador puede conservarla como en la L1: copiar la
  carpeta apagada (con `identity/`) a `~/.adel-pos-dev/instancias-l2/mensual` (0700), el binario a
  `~/.adel-pos-dev/instancias-l2/bin/` y usar `INSTANCIA=…`; ojo, `levantar.sh` usa el clúster de `$SP/pg`. No lo hice
  porque el encargo pide dejarla en `$SP/l2/f/`.

### Pruebas (lo que realmente se ejecutó)

| Prueba                                                                                                                                                                                                                                                                                    | Resultado                                                                            |
| ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------ |
| Activar la Prueba y la Mensual en instancias nuevas (contrato 1.1)                                                                                                                                                                                                                        | Aprobada: 200, rev. 7 y rev. 3, «Vigente»                                            |
| Licencia 1.1 recibida y verificada (`vigente.lic`, `estado.json`, `license/status` con `license.cloud`)                                                                                                                                                                                   | Aprobada                                                                             |
| «Buscar actualización»                                                                                                                                                                                                                                                                    | Aprobada (Prueba: misma rev. 7; Mensual: rev. 4 con `cloud`)                         |
| «Comprobar la hora con internet» con el reloj real, −2 h y detenida                                                                                                                                                                                                                       | Aprobada: compara con el `server_time` del desafío y nunca cambia la hora confiable  |
| §8.7: dos desafíos → dos `request_id`; reintento idéntico; `REQUEST_CONFLICT` sin consumir el desafío                                                                                                                                                                                     | Aprobada (programa propio)                                                           |
| `cloud` agregado en el panel → `license.cloud` y «Reportes en línea»                                                                                                                                                                                                                      | Aprobada: «Agregado activo hasta el 23 de diciembre de 2026 a las 3:26 p.m.»         |
| «Hora no confiable» con el reloj simulado (`bloquear 20m`)                                                                                                                                                                                                                                | Aprobada: `clock.blocked: true`, `unlock_required: true`                             |
| Un `.lic` como `.unlock` (en `prueba` y en `mensual` bloqueada)                                                                                                                                                                                                                           | Aprobada: 400 `LICENSE_UNLOCK_INVALID` `altered` (`invalid_header`), sin gastar nada |
| Liberar la Prueba (`propietario.sh liberar` con `INSTANCIA`)                                                                                                                                                                                                                              | Aprobada: rev. 8 `revoked`/`deactivated`                                             |
| `propietario.sh estado`, `nube`, `bloquear 20m`, `bloquear` (24 h), `desbloquear` (con un `.lic` y con el real) y `liberar`                                                                                                                                                               | Probadas                                                                             |
| **El `.unlock` real del propietario** (pruebas 19, 20 y 21 de la guía): «hora no confiable» con el reloj simulado, importar → se desbloquea y la hora confiable pasa al `issued_at`; el mismo otra vez → `used`; como `.lic` → rechazado; otra vez tras reiniciar con base nueva → `used` | **Aprobada**                                                                         |
| Búsqueda de códigos (`scan.py`): las dos bases con activación (antes de borrarlas), `$SP/l2/f` completo (instancias, bitácoras, identidades, `lic/`, resultados), `doc-F.md`, `estado-F.md` y las salidas de las tareas                                                                   | **No encontrado** en ninguno                                                         |
| Puertos 8381–8388 y bases `adel_pos_test_f_*` al terminar                                                                                                                                                                                                                                 | Ninguno encendido, ninguna base                                                      |

### Lo no verificado

- **La sección «Desbloqueos de hora» del panel** (paso 2.4): la ve el propietario (`unlock_id` `c1c1fc1b-…`, con su
  motivo).
- **La fila de `app.license_used_unlocks`** del desbloqueo real: la base de esa corrida se borró sin consultarla (ver
  arriba). La cubren las pruebas de integración de la Fase B; para verla con el servidor real hace falta un `.unlock`
  nuevo y `propietario.sh bloquear` + `desbloquear`.
- **Quitar `cloud`** (paso 3) y **liberar la Mensual** (paso 4): esperan al propietario y al coordinador.
- **El `request_id` que manda AD-EL POS** contra el servidor real no se vio desde dentro (la instancia no lo registra);
  lo cubren el código y las pruebas de la Fase D, y el servidor se comprobó con el programa propio.
- **Los textos en la pantalla del escritorio** (Configuración › Licencia, la pantalla de la hora): solo se calcularon
  con la misma regla; no se abrió el escritorio.
- **El panel** (la computadora en «Computadoras y transferencias», la auditoría del agregado): lo ve el propietario.
- La consulta automática diaria no se esperó.

## Revisión independiente · El `.unlock` y la última hora confiable (02–03/12/2026)

Revisor independiente de la §0 de la especificación («la verificación del `.unlock` y los cambios a la última hora
confiable»). Árbol `$SP/wt/l2-rev`, rama `etapa-l2-rev` desde `etapa-l2-merge` `ad360980` (A, B, C, D, E y R unidas);
`ISO_TAG=V`. No corregí código del producto: cada hallazgo tiene su prueba que falla y su parche en `$SP/l2/revisor/`.
En la rama solo quedan pruebas que pasan.

Leí la especificación, el contrato v1.1.1 (§3, §5.6, §6, §8.1, §9.3 y §10), el verificador de referencia
`contracts/licencias/v1/verify/unlock.go` y solo la sección «Decisiones» del avance (L2-D1 a L2-D13 y D-1 a D-14 de la
Fase 0). No leí los resúmenes de las fases antes de revisar el código.

### Hallazgos

| Id    | Severidad | Resumen                                                                                                                                             | Prueba (falla sin el parche)                                            | Parche                                |
| ----- | --------- | --------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------- | ------------------------------------- |
| REV-1 | Baja      | Perder `estado.json` después de un desbloqueo lo deshace: la semilla de la auditoría vuelve a poner la hora adelantada y el archivo ya está gastado | `review_l2_rev1_test.go` · `TestReviewL2LostStateDoesNotUndoTheUnlock`  | `REV-1-semilla-tras-desbloqueo.patch` |
| REV-2 | Baja      | `Manager.ReplaceTrustedTime` sigue exportado sin ningún uso: baja la hora a cualquier instante sin `.unlock` y sin las comprobaciones de D-14       | `review_l2_rev2_test.go` · `TestReviewL2OnlyTheUnlockLowersTrustedTime` | `REV-2-replace-trusted-time.patch`    |

No encontré ningún caso de severidad alta ni media: ningún `.unlock` se acepta cuando no debe, nada sin firma sube o
baja la hora fuera de lo que decidió L2-D1 y no encontré fallas de atomicidad ni de concurrencia en la importación.

#### REV-1 (baja) · Perder `estado.json` después de un desbloqueo lo deshace

- **Qué pasa**:
  - Mientras la computadora tuvo la fecha adelantada, todo lo que registró quedó en `app.audit_events` con
    `occurred_at` en el futuro.
  - El desbloqueo corrige las dos copias de la hora, pero esa actividad sigue en la auditoría.
  - Al arrancar, si `estado.json` falta, se apartó como dañado o no se pudo leer, `Load` usa la semilla
    `max(audit_events.occurred_at)` (L1-D15, `manager.go:394` `readDatabaseTime` con `stateMissing` y `:416` `applyDatabaseTimeLocked`).
  - Esa semilla vuelve a subir la última hora confiable a la fecha adelantada, y el sistema queda otra vez en «Hora no
    confiable».
  - El `unlock_id` ya está gastado en la base, así que el mismo archivo ya no sirve. En la práctica, el archivo quedó
    gastado sin cambiar la hora: hace falta pedir otro al propietario.
- **Cómo se reproduce**: `unlockHarness`, actividad de la auditoría en la fecha adelantada, desbloqueo aceptado y un
  minuto del trabajador. Después hay dos casos:
  - se borra `estado.json` y se reinicia;
  - `estado.json` es ilegible al arrancar (`chmod 0`) y vuelve a ser legible en el siguiente minuto (camino R1-1). En
    este caso la hora adelantada de la semilla se une además al `estado.json` recuperado (`ensureStateLocked`).

  En los dos casos falla con «la hora confiable volvió a 2026-12-05 12:00:00».

- **Parche** (`manager.go`, solo `readDatabaseTime` y `applyDatabaseTimeLocked`):
  - cuando se lee la semilla, se leen también los desbloqueos usados de la base;
  - la semilla no sube la hora si no pasa del mayor `previous_trusted_time` de los desbloqueos aceptados (la unión de
    las dos copias). Ese valor es la actividad que un desbloqueo ya corrigió.
- **Por qué este parche y no otro**:
  - Una actividad posterior a esa hora sigue contando. La actividad legítima de después del desbloqueo ya está en la
    copia de la base, que sube cada minuto.
  - No cambia nada en una instalación que nunca aceptó un desbloqueo.
  - No abre una forma nueva de bajar la hora: para que la semilla importe, hay que perder `estado.json` y además tener
    la copia de la base atrasada. Eso ya es el límite conocido de L2-D13 y R2-3 (borrar `estado.json` y restaurar la
    base).
  - Descarté ignorar también la copia de la base con la misma regla: dejaría bajar la hora a quien pone un
    `estado.json` viejo.
- **Verificado con el parche**:
  - `go-int ./internal/licensing` completo pasa;
  - `go-int ./internal/administration` y `./internal/operations` pasan con
    `ISO_RUN='TestStageL2|TestStageL1License|TestReviewR2'` (desbloqueo, «Comprobar la hora», R2 de la hora).
- **Decisión para el coordinador**: el parche cambia la regla de la semilla de la R2 de la L1 («se usa solo si falta
  alguna de las dos copias») solo para la actividad que ya corrigió un desbloqueo. Si se prefiere no tocarla, hay que
  documentarlo como límite conocido en `DESBLOQUEO_SOPORTE.md`: no se debe borrar `estado.json` después de un
  desbloqueo.

#### REV-2 (baja) · Un camino exportado para bajar la hora sin `.unlock`

- **Qué pasa**:
  - `Manager.ReplaceTrustedTime(instant, ReplaceBySupportUnlock)` (`manager.go:838-872`) era la mitad «aplicar» de la
    §6.3 y del desbloqueo de soporte de la L1. Desde la L2 nadie la llama fuera de las pruebas (`manager_test.go`,
    `review_r2_fixes*_test.go`, `store_unix_test.go`).
  - Sigue exportada en el código que se compila. Baja las dos copias a **cualquier** instante, sin archivo firmado y
    sin las comprobaciones de D-14: no mira `copied` ni `machineUnverified`.
  - Es justo el tipo de puerta que la §2.2 de la especificación pide quitar: «que no quede ningún camino del
    desbloqueo viejo».
  - Además, el comentario de `DatabaseProbe.ReplaceTrustedTimeCopy` (`manager.go:39-40`) todavía nombra
    `AcceptSupportUnlock`.
- **Prueba**: una guardia que analiza el código que se compila con `go/parser` (sin los `_test.go`). Solo
  `AcceptUnlock` puede llamar a `replaceTrustedTimeLocked`, y solo esta a `ReplaceTrustedTimeCopy`. Hoy falla con
  `[AcceptUnlock ReplaceTrustedTime]`.
- **Parche**: mueve `ReplaceTrustedTime` sin cambios a `replace_trusted_time_test.go`, porque las pruebas de la R2 la
  siguen usando para preparar una hora baja. También corrige los dos comentarios de `manager.go`.
- **Verificado**:
  - compila para macOS y Windows (`go vet` con y sin `integration`);
  - `go-int ./internal/licensing` completo pasa, con los dos parches juntos;
  - los dos parches se aplican en cualquier orden.

### Observaciones sin parche (para decidir o documentar)

- **O-1 · L2-D1: «con su licencia aceptada» no protege el `server_time`**.
  - `Manager.Accept` devuelve sin error cuando llega otra vez la licencia ya instalada («un reintento: no cambia nada»).
  - Por eso una respuesta que **repite** la licencia vigente, copiada de `vigente.lic` o de una respuesta anterior,
    cuenta como aceptada, y su `server_time` sube la hora.
  - Lo demostré con un servidor intermedio que repite la licencia de la activación con `server_time` +30 días: la hora
    confiable sube 30 días y el sistema queda detenido. La prueba es `$SP/l2/revisor/demo/review_l2_o1_replay_test.go`
    y no va en la rama.
  - La firma no cubre el `server_time`: solo lo protege el TLS. Lo mismo vale para quien cambie `license_server_url` en
    `server.json` a un servidor con un certificado público válido. Pero quien puede editar `server.json` ya puede
    adelantar el reloj y detener el sistema igual.
  - El contrato lo permite (§5.6 y la guía, §6 paso 4) y L2-D1 aceptó el riesgo. Propongo que el aviso al propietario
    lo diga así: «cualquiera que pueda responder en lugar del servidor de licencias puede adelantar la hora; se
    resuelve con un `.unlock`; la protección completa es la propuesta de firmar el `server_time` en la V1.2».
- **O-2 · `AcceptUnlock` escribe en la base con `manager.mutex` tomado**.
  - Lo hace en los pasos 1 y 3, cada uno con hasta 5 s de plazo, como `Accept` desde la L1. Mientras tanto,
    `Status`/`Clock`, y con ellas la puerta de todas las terminales, esperan.
  - Es raro, y casi siempre ocurre con el sistema detenido (nada pasa la puerta), así que no lo corregí.
- **O-3 · Restaurar un respaldo de la base hecho mientras la fecha estaba adelantada vuelve a detener el sistema**
  después de un desbloqueo.
  - Pasa porque vale la mayor de las dos copias (R2-3: un respaldo nunca baja la hora), y el archivo ya está gastado.
  - Es el diseño, y no se puede distinguir de forma segura de un `estado.json` viejo puesto a propósito (ver REV-1).
  - Conviene una línea en `DESBLOQUEO_SOPORTE.md`: «después de restaurar un respaldo puede hacer falta otro archivo».
- **O-4 · Ventana de 24 horas**.
  - Un archivo emitido a la hora R e importado más tarde, dentro de sus 24 h, deja la hora confiable en R. Así permite
    atrasar el reloj hasta R una vez, y registrar con fecha hasta 24 h atrás o alargar 24 h una licencia que vence en
    ese lapso.
  - Lo permiten el contrato (§9.3, «nunca a un momento anterior al de su emisión») y D-6: se importa aunque el reloj no
    esté detenido y con cualquier sesión.
  - Lo anoto para el aviso al propietario: el archivo se entrega solo a quien lo va a usar en el momento.
- **O-5**:
  - `VerifyUnlock`, igual que la referencia, no comprueba `expires_at = issued_at + 24 h` ni `expires_at > issued_at`.
  - La `0032` sí exige `expires_at > issued_at` (CHECK). Con un archivo firmado así, que el servidor nunca emite, la
    importación se aplicaría en `estado.json`, pero la fila de la base fallaría en cada `Flush`, para siempre y solo en
    la bitácora.
  - Sin parche: el contrato manda y la referencia acepta lo mismo.
- **O-6 · Patrón R2-1 de la L1**. La auditoría `license.time_unlocked` (`success=true`) se confirma antes de aplicar. Un
  corte justo en medio deja una auditoría de un desbloqueo que no se aplicó, aunque el archivo sigue sin usar. Es un
  riesgo ya aceptado en la L1.

### Lo que revisé y está bien

- **`VerifyUnlock` / `parseUnlock` contra la §9.3 y la referencia** (`unlockverify.go`). Son iguales a la referencia
  línea por línea:
  - el orden de las comprobaciones y los códigos;
  - el encabezado exacto con `typ` `adelpos-unlock+jws`: una licencia como desbloqueo y un desbloqueo como licencia dan
    `invalid_header`;
  - el `kid` de confianza **para el entorno de la versión**, y `environment` igual al de la llave;
  - el contenido exacto de 10 campos: uno de más o de menos es `invalid_content`;
  - `schema_version` exactamente `1.1` (`1.0` inválido y `2` incompatible);
  - los UUID en minúsculas y el `server_id` v4;
  - los instantes UTC con `Z` y de 0 a 9 decimales, sin desfase;
  - la ventana `[issued_at − 10 min, expires_at)` con la **hora local**, no el ahora efectivo;
  - `latest` nil da `other_activation`.

  Los 23 `unlock_cases` de `vectors.json` pasan (`vectors_test.go`). `openJWS` es la misma, base64url canónico
  incluido.

- **La aceptación en el gestor** (`unlockaccept.go`):
  - D-14 se comprueba primero: identidad, instalación copiada, huella sin comprobar y estado del disco. La licencia
    aceptada más reciente es `manager.license`.
  - Los usados son la unión de `estado.json` y la base, y la base se vuelve a leer en **cada** importación. Sin base no
    se acepta nada (503).
  - El orden de escritura es: copia de la base → `estado.json` atómico, con la hora y el `unlock_id` juntos → fila de
    la base. Revisé cada falla y cada corte. `writeAtomic` no tiene ningún error después del `rename`, así que no puede
    quedar escrito y «fallado».
  - La vuelta atrás de la copia de la base, y el caso en que también falla (prueba nueva).
  - `Flush`/`Load` completan la fila pendiente.
- **Concurrencia**:
  - `timeMutex` → `mutex` es el mismo orden en `Load`, `Flush`, `retryDatabaseTime`, `CheckUnlock`, `AcceptUnlock` y
    `ReplaceTrustedTime`. `Accept` y `Status` solo toman `mutex`, y ningún camino toma `mutex` → `timeMutex`.
  - Dos importaciones a la vez dan una aceptada y otra «ya usado», en el gestor y en la ruta (`timeUnlockMutex`).
  - Prueba nueva con `-race`: una subida de la copia de la base que quedó pendiente con la fecha adelantada corre a la
    vez que el desbloqueo, el trabajador, la puerta, `Accept` y otras importaciones. Esa subida nunca llega después del
    desbloqueo. Comprobé que la prueba detecta el defecto: con `AcceptUnlock` sin `timeMutex`, falla.
- **Quién sube y quién baja la hora**:
  - Suben `ObserveTime` y la carga de la base.
  - `ObserveTime` tiene tres fuentes:
    - el `server_time` de `acceptResponse` (solo después de `Accept` sin error, L2-D1);
    - la puerta, con la hora local de una operación con fecha;
    - el trabajador, con el reloj local.
  - `Accept` sube con el `issued_at` firmado. `Load` sube con la copia de la base y la semilla.
  - El `server_time` del desafío solo lo lee `Client.ServerTime`, y `completeTimeCheck` solo escribe la auditoría: ni
    sube, ni baja, ni quita el bloqueo.
  - Las respuestas de error y las cabeceras (`Retry-After`, `Date`) nunca llegan a la hora.
  - Bajar la hora solo lo hace `replaceTrustedTimeLocked`, desde `AcceptUnlock`, más el resto de REV-2.
- **Un `.unlock` no alarga nada** (prueba nueva):
  - con una suscripción vencida y un archivo emitido después, sigue «Vencida» y `cloud` sigue inactiva, también con el
    reloj 10 minutos atrás (el ahora efectivo nunca baja de `issued_at`);
  - un desbloqueo aceptado nunca deja el sistema detenido por sí mismo, en los extremos de la ventana (prueba nueva).
- **La instalación que bajó su hora con la 0.18.0 conserva lo que tiene**:
  - `validate()` no revisa la fuente, y `internet_check` sigue en `knownTrustedSources`;
  - la clave `support_unlock` vieja se ignora sin error y desaparece en la siguiente escritura;
  - con las dos copias, la semilla no se lee (prueba de la Fase C, `TestL2LegacyInternetCheckTimeIsKept`).
- **El desbloqueo de soporte viejo**:
  - no quedan rutas: `license/support-*` responde 404 por R-7;
  - no quedan ni la llave pública, ni la herramienta, ni la verificación;
  - `licensetest` y `licensingtest` solo los importan las pruebas y `cmd/license-test`, nunca el servidor;
  - la respuesta vieja se rechaza (`unknown_kid` o `invalid_content`).

  Solo quedan `ReplaceTrustedTime` y un comentario (REV-2).

- **La ruta `license/time-unlock`**:
  - Solo atiende la escucha local: `Request.Local` es loopback y no `FromNetwork`. Desde la red responde 409
    `LICENSE_LOCAL_ONLY` sin `access.denied`.
  - El cuerpo se lee con `DisallowUnknownFields`, y el archivo se limita a 16 KiB.
  - Corre después de confirmar la transacción de la petición, así que no tiene ningún lock consultivo tomado. La
    auditoría va en su propia transacción corta, y con 7820148311 nunca se publica nada, porque la ruta no lo toma.
  - Los rechazos solo publican `details.reason` agrupado y un mensaje fijo, aunque el gestor entregue el contenido
    firmado para la auditoría (prueba nueva).
- **`0032`**:
  - solo agrega `app.license_used_unlocks`;
  - `ON CONFLICT DO NOTHING`, sin actualizar ni borrar filas;
  - Mantenimiento («Quitar datos de prueba») no la toca.
- **Los locks de la Fase D** (vistazo): `CashOperation` toma 7820148311 después del manejador, como `Capture`, y con él
  tomado solo borra el comandero de la terminal, sin eventos ni otro lock.

### Lo que no pude verificar

- **Las pantallas**, Playwright y el comando de Rust. Estaban fuera del alcance: el comando solo lo leí por encima.
- **El `.pkg`** (Fase G): que no lleve la llave ni la herramienta.
- **Una restauración real de un respaldo de PostgreSQL** (O-3 y REV-1): lo simulé con la base simulada del gestor. El
  parche REV-1 sí corrió contra PostgreSQL en `go-int`.
- **Windows en ejecución**: solo `go vet` con `GOOS=windows`.

### Pruebas que se ejecutaron

| Prueba                                                                                                                         | Resultado                                                                                                    |
| ------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------ |
| `go test -race -count=5 -run TestReviewL2Unlock ./internal/licensing` (las 4 nuevas de `review_l2_test.go`)                    | Pasan                                                                                                        |
| Mutación: `AcceptUnlock` sin `timeMutex`, `TestReviewL2UnlockAgainstConcurrentTimeWriters` `-count=3`                          | Falla (rondas 0 y 5: «una subida vieja dejó la copia de la base en el futuro»), como debe; código restaurado |
| `TestReviewL2UnlockRejectionsLeakNothing` (`./internal/administration`)                                                        | Pasa                                                                                                         |
| `TestReviewL2LostStateDoesNotUndoTheUnlock` sin parche / con REV-1                                                             | Falla (los 2 casos) / pasa                                                                                   |
| `TestReviewL2OnlyTheUnlockLowersTrustedTime` sin parche / con REV-2                                                            | Falla / pasa                                                                                                 |
| `go-int ./internal/licensing` con REV-1                                                                                        | Pasa (24 s)                                                                                                  |
| `go-int ./internal/administration ./internal/operations`, `ISO_RUN='TestStageL2\|TestStageL1License\|TestReviewR2'`, con REV-1 | Pasan (46 s y 118 s)                                                                                         |
| `go-int ./internal/licensing` con REV-1 y REV-2 juntos                                                                         | Pasa (25 s)                                                                                                  |
| `go vet` con `GOOS=windows` y `-tags=integration` con REV-2                                                                    | Pasa                                                                                                         |
| Demostración O-1 (`demo/review_l2_o1_replay_test.go`, fuera de la rama)                                                        | Se reproduce: hora +30 días, sistema detenido                                                                |
| `iso.sh go-unit` en `etapa-l2-rev` con las pruebas nuevas                                                                      | Aprobado                                                                                                     |
| `go-int ./internal/licensing`, `ISO_RUN=TestReviewL2` (con la etiqueta `integration`)                                          | Pasa                                                                                                         |
| `format` / `fmt-check`                                                                                                         | Sin cambios / pasa; md5 de la especificación igual antes y después                                           |

No usé Go temporal, emuladores ni el servidor de licencias real. No leí los códigos de prueba.

### Commits (rama `etapa-l2-rev`)

- `95ff7099` etapa L2 revisión: pruebas del desbloqueo de hora (ventana sin bloqueo, no alarga la licencia ni cloud,
  doble falla al guardar y concurrencia con las subidas de la hora). Archivo:
  `backend/internal/licensing/review_l2_test.go`.
- `876d6335` etapa L2 revisión: el rechazo de un archivo de desbloqueo solo publica el motivo agrupado. Archivo:
  `backend/internal/administration/review_l2_unlock_test.go`.

### Decisiones propuestas

- **Decisión propuesta (REV-1)**: aplicar el parche. La semilla de la auditoría no vuelve a subir la hora con la
  actividad que ya corrigió un desbloqueo aceptado, es decir, hasta el mayor `previous_trusted_time`. Así perder
  `estado.json` no deshace un desbloqueo ya gastado. Si no se aplica, documentarlo como límite conocido.
- **Decisión propuesta (REV-2)**: aplicar el parche. Solo `AcceptUnlock` baja la última hora confiable en el código que
  se compila, y lo vigila una guardia.
- **Decisión propuesta (O-1, O-3 y O-4)**: agregar al aviso de L2-D1 para el propietario que la licencia repetida cuenta
  como aceptada, y que la protección del `server_time` es solo el TLS. Agregar a `DESBLOQUEO_SOPORTE.md` dos cosas:
  - el archivo se entrega para usarse en el momento, por la ventana de 24 h;
  - después de restaurar un respaldo de cuando la fecha estaba adelantada puede hacer falta otro archivo.

## Fase X · Dos fallas de la unión (03/12/2026)

Árbol `$SP/wt/l2-x`, rama `etapa-l2-x` (desde `etapa-l2-merge` `ad360980`: A, B, C, D, E y R unidas). `ISO_TAG=X`,
puertos 8391–8396. Registros de esta fase en `$SP/l2/x-logs/`; scripts en `$SP/l2/x-scripts/`.

### Falla 1 · `POST license/import` respondió 503 `LICENSE_STATE_NOT_SAVED` (WebKit, `workflow-stagez-l2-cash-seat`)

**Causa (demostrada).** Es un interbloqueo entre el mutex del gestor de la licencia y el pool de conexiones de las
peticiones, que dura hasta el plazo de 5 s de la escritura del gestor:

1. Toda petición abre su transacción en `Service.Execute` (toma una conexión del pool, `max_connections` 8 en
   desarrollo y en el `host` instalado, `standalone/bootstrap.go:61`) y después, dentro de ella, pide el estado al
   gestor: la puerta (`administration/license_gate.go`, `manager.Clock()` y `manager.Status()`) y los cupos
   (`LicenseSeats`, `Status()` con 7820148311 tomado). Las dos toman `Manager.mutex`.
2. El gestor escribe en la base **con ese mutex tomado**: `Accept` (`licensing/manager.go`, `RecordAcceptedRevision`, la
   copia del historial de R1-3), `AcceptUnlock` (`ReplaceTrustedTimeCopy` y `RecordUsedUnlock`, L2-D13) y, en el
   arranque, `Load`. Hasta hoy lo hacía por el **mismo pool** (`licensing.PoolProbe{Pool: pool}` en `main.go`).
3. `license/import` llega con su propia conexión tomada; el gestor toma el mutex y pide **otra** conexión. Si en ese
   instante las demás conexiones las tienen peticiones que ya esperan el mutex (el escritorio recarga varias cosas a la
   vez), nadie avanza: la escritura del gestor espera conexión hasta su plazo (`databaseTimeout`, 5 s), falla con
   `context deadline exceeded`, la licencia no se acepta (503) y todas esas peticiones salen juntas a los ~5 s.

Evidencia del registro de la unión (`$SP/run-browser-M-adel_pos_test_m_1a4dc9b978/server.log`, 00:11:05–00:11:10): el
`POST` tardó 5010 ms con `license_revision_not_saved` `context deadline exceeded` y **nueve** `GET` que empezaron en el
mismo instante terminaron entre 5039 y 5112 ms (más que las 8 conexiones: la novena esperaba conexión). La prueba de
regresión lo reproduce de forma determinista (abajo): con el pool compartido, `Accept` y `AcceptUnlock` fallan con
`ErrStateNotSaved` en **5,00 s** exactos (`x-logs/f1-antes.log`).

El patrón ya existía en la 0.18.0 (L1: `Accept` con la copia del historial); la etapa agregó más escrituras con el
mutex tomado (el `.unlock` de la Fase B) y más pruebas que importan licencias con el escritorio abierto, por eso se vio
ahora.

**Corrección.** El gestor tiene **su propio pool pequeño** (3 conexiones) y nunca usa el de las peticiones:

- `licensing.OpenPoolProbe(shared)` (`backend/internal/licensing/datapresence.go`, bloque «El pool propio del gestor»):
  copia la configuración del pool de las peticiones (`shared.Config()`: base, usuario, TLS, zona horaria UTC, vida y
  ocio de las conexiones) con `MaxConns` 3 y `MinConns` 0; `PoolProbe.Close` lo cierra.
- `serveHTTP` (`backend/cmd/ad-el-pos-server/main.go`, junto a `loadLicense`) lo abre y se lo da al gestor; se cierra al
  final con un `defer` registrado antes que la espera de los trabajadores, así que el último `Flush` de `Run` todavía lo
  tiene. `serveHTTP` es el camino común de `serve`, del `host` de macOS (`host_unix.go`) y del de Windows
  (`host_windows.go`), así que cubre los tres.
- **No cambia nada del orden ni de la atomicidad** (R1-3, R2-3 y L2-D13): las mismas consultas, en el mismo orden y con
  los mismos mutex; solo cambia de dónde sale la conexión. No hay migración ni cambio de API.

Por qué 3: lo más que el gestor habla con la base a la vez es quien tiene `timeMutex` (`Flush`, la semilla de la hora o
la lectura de los `unlock_id` de un desbloqueo, sin el mutex), quien tiene solo `mutex` (`Accept`) y la consulta de
operaciones del trabajador (`tick`, sin ningún mutex). Además, una consulta de `PoolProbe` nunca espera un mutex del
gestor con la conexión tomada (no llama al gestor), así que aunque ese pool se llenara solo habría una espera corta,
nunca circular. Con `MinConns` 0 no abre conexiones hasta usarlas; en uso normal la del trabajador de cada minuto
mantiene una viva.

Caminos revisados (todos pasan ahora por el pool propio, porque toda la base del gestor va por `Options.Database`):
aceptar una licencia (`license/import` y la activación, transferencia, renovación y liberación en línea, que llaman a
`Accept`), el desbloqueo (`CheckUnlock` y `AcceptUnlock`), `ReplaceTrustedTime`, `Load`, `Flush` (la copia de la hora y
la de los `unlock_id`), la semilla pendiente (`retryDatabaseTime`) y la consulta de operaciones del trabajador. El
**vigilante** (`administration/license_monitor.go`) no tiene el problema: lee `Status` y `Clock` y suelta el mutex
antes de abrir su transacción corta en el pool de las peticiones, y `notifyLicense` siempre corre después de confirmar la
transacción de la petición (`completeDeferred`), sin conexión tomada.

**Límite que queda (no es un interbloqueo).** Mientras el gestor escribe con el mutex tomado, las peticiones que piden
`Status` esperan esa escritura (milisegundos; como mucho el `lock_timeout` de 2 s o el plazo de 5 s si PostgreSQL no
responde). Era así desde la L1 y solo pasa al aceptar una licencia o un desbloqueo.

**Prueba de regresión.** `TestManagerWritesDoNotWaitForRequestConnections`
(`backend/internal/licensing/manager_pool_integration_test.go`): un pool de las peticiones de 3 conexiones, las 3
tomadas por transacciones que, en cuanto el gestor empieza a escribir, piden `Status` y `Clock` (como la puerta), y el
gestor armado como en `main.go` (`OpenPoolProbe` sobre ese pool):

- «aceptar una licencia»: `Accept` en menos de 2 s y la copia del historial escrita;
- «importar un desbloqueo de hora»: `AcceptUnlock` en menos de 2 s, la hora baja y las dos copias de la base (hora y
  `unlock_id`) quedan escritas;
- «el pool del gestor es otro y se cierra aparte».

Sin la corrección (con `OpenPoolProbe` devolviendo el pool de las peticiones, que es lo que hacía `main.go`) las tres
fallan: las dos primeras con «no se pudo guardar el estado de la licencia en 5.00 s» (`x-logs/f1-antes.log`); con ella
pasan (`x-logs/f1-despues.log`).

**Decisión propuesta X-1.** El gestor de la licencia habla con la base solo por su pool propio
(`licensing.OpenPoolProbe`), nunca por el de las peticiones, porque las peticiones esperan su mutex con una conexión
tomada. Regla permanente sugerida para `CLAUDE.md` («Reglas permanentes desde la etapa L1»): «**El gestor de la licencia
nunca usa el pool de las peticiones**: escribe en la base con su mutex tomado y las peticiones piden ese mutex con su
transacción abierta; usa su pool propio (`licensing.OpenPoolProbe`, 3 conexiones). Nada que tenga ese mutex pide una
conexión del pool de las peticiones.»

### Falla 2 · `workflow-stage9g-two-terminals` («Dos terminales a la vez…», línea 344) en las corridas combinadas

**Causa (demostrada): una carrera de la prueba, que ya existía en la 0.18.0; no es un cambio de la etapa.**

El paso 4 retiene el guardado del borrador de la terminal A, deja que B guarde primero, suelta el de A (Go responde
`409` y A muestra el aviso de conflicto), toma las dos capturas del aviso y toca «Conservar mis productos nuevos». Ese
botón (`draftSync.keepMine`) vuelve a guardar los productos de A **sobre la última cuenta que A recibió del servidor**
(`entry.latest`). A se entera del guardado de B por su canal de eventos: Go revisa cada **750 ms** (`serveEvents`,
`administration/events.go`), el escritorio espera 75 ms (`useLiveResource`) y vuelve a leer la cuenta. Entre el guardado
de B y el toque pasan solo **~0,7 s** (el sondeo de la prueba lo ve en ~0,15 s, el `409` de A llega en ~0,17 s y las
dos capturas toman ~0,55 s). Si el tic del canal de A cae justo **antes** del guardado de B, A se entera ~0,7 s después:
«Conservar» se guarda sobre la revisión que A conocía, Go responde otro `409`, el aviso vuelve, la cuenta de A se queda
con su vista vieja (`1 × Caldo` + `1 × Agua`, «Total: Calculando…», la captura de la falla) y la línea 344 no encuentra
`2 × Caldo 9G-C`. Nada se sobrescribe: la protección funciona; lo que falla es el momento del toque de la prueba.

Evidencia (instrumentación **temporal**, que no se confirmó: la ruta y la terminal en el registro de cada petición y una
línea cada vez que el canal entrega eventos; `$SP/l2/x-scripts/diag.patch` y `timeline.py`). Tiempos desde que se
confirma el guardado de B:

| Corrida                                         | `409` de A | El canal de A entrega el cambio | A termina de leer la cuenta | «Conservar» | Resultado        |
| ----------------------------------------------- | ---------- | ------------------------------- | --------------------------- | ----------- | ---------------- |
| L2, combinación, WebKit 1                       | 166 ms     | 669 ms                          | 790 ms                      | 710 ms      | otro 409 · falla |
| L2, combinación, WebKit 2                       | 170 ms     | 706 ms                          | 810 ms                      | 733 ms      | otro 409 · falla |
| L2, combinación, Chromium 1                     | 142 ms     | 705 ms                          | 814 ms                      | 692 ms      | otro 409 · falla |
| L2, combinación, Chromium 2                     | 190 ms     | 49 ms                           | 146 ms                      | 721 ms      | 200 · aprueba    |
| L2, sola, WebKit 1–3                            | 162–175 ms | 656–676 ms                      | 777–798 ms                  | 710–726 ms  | 3 de 3 fallan    |
| **0.18.0 (`main` `d4a6310`)**, sola, WebKit 1–2 | 152–183 ms | 719–731 ms                      | 834–844 ms                  | 684–740 ms  | 2 de 2 fallan    |
| 0.18.0, sola, WebKit 3                          | 188 ms     | 8 ms                            | 115 ms                      | 729 ms      | 200 · aprueba    |

En todas las fallas hay **dos** `PUT …/draft` con `409` seguidos (~0,5 s); en todas las que aprueban, uno. También en
los registros de la unión (`run-browser-M-…983e164e29` y `…1a4dc9b978`). El resultado es casi binario porque los dos
canales se abren al entrar, uno tras otro, y la prueba sincroniza los pasos de B con la pantalla de B: el guardado de B
cae siempre cerca del tic de A, unos milisegundos antes o después. Por eso un cambio pequeño de tiempos en cualquier
parte (la carga de la Mac con varios agentes, el motor, otra especificación antes) cambia de «siempre aprueba» a «casi
siempre falla». La 0.18.0 de `main`, exportada aparte (`$SP/l2/x-main`, sin tocar el repositorio) y con la misma
instrumentación, falla igual (2 de 3 en WebKit): no lo causa la etapa. La etapa no cambió la captura, el borrador, el
canal de eventos (Go, Rust y los hooks del escritorio) ni esta especificación (`git diff d4a6310 ad360980` de esos
archivos: vacío); en el puente de Playwright (`native-driver.ts`) solo cambió lo de los archivos de la licencia.
Tampoco hubo un `license.changed` durante esta prueba.

**Corrección (solo la prueba, sin quitarle lo que comprueba).** `desktop/e2e/workflow-stage9g-two-terminals.spec.ts`:

- el puente de la prueba (`controllableBridge`) anota, dos cuadros después de cada respuesta de `restaurant_account`, la
  revisión más alta de cada cuenta que la pantalla ya recibió (`__adelAccountRevisions`; dos cuadros: para entonces la
  pantalla ya concilió esa cuenta con su borrador);
- antes de «Conservar», la prueba espera (`expect.poll`, 15 s) a que la terminal A haya recibido una revisión mayor que
  la de antes del guardado de B: como quien lee el aviso antes de decidir.

Sigue comprobando todo: el aviso claro, que A conserva sus productos, que no se sobrescribe nada, que la vista de A queda
con el producto de B más el suyo y que B también lo ve.

**Decisión propuesta X-2.** La intermitencia de `workflow-stage9g-two-terminals` se corrige en la prueba (esperar a que
la terminal haya recibido la cuenta nueva antes de decidir), no en la aplicación. **Para el propietario (no se hizo):**
en la aplicación real, tocar «Conservar mis productos nuevos» en el primer segundo después de que aparece el aviso puede
mostrar el aviso otra vez (el segundo toque funciona y nada se pierde ni se sobrescribe). Si se quiere evitar, una
mejora futura sería que el escritorio vuelva a leer la cuenta en cuanto Go responde el conflicto y que «Conservar» espere
esa lectura; queda fuera del alcance de la etapa L2.

## Fase G · Documentación y versión (03/12/2026)

Árbol `$SP/wt/l2-g`, rama `etapa-l2-g` (desde `etapa-l2-merge` `ad360980`: A, B, C, D, E y R unidas), `ISO_TAG=G`.
Sin Go temporal, sin Playwright, sin emuladores. **No cambió código del producto**: solo la versión, documentación y
comentarios que describían comportamiento ya cambiado. No se tocaron `android/`, `android-core/`, `cocina/`,
`docs/ETAPA_L2_AVANCE.md`, `docs/etapas/` ni los archivos copiados del contrato.

### Qué se hizo

1. **Versión 0.19.0** (`b9232bca`): `config/product.json` (`version` 0.19.0; `schema_version` ya era 32 por la Fase B;
   `min_client_versions` sin cambio) y `node scripts/sync-metadata.mjs` con el Node de `.tools` (el arnés no tiene
   `sync`): `backend/internal/product/metadata.json`, `desktop/src/generated/product.json`, `desktop/package.json`,
   `tauri.conf.json` y `Cargo.toml`. Los dos lockfile (`desktop/package-lock.json` y la entrada `ad-el-pos-desktop` de
   `desktop/src-tauri/Cargo.lock`) a mano, como en la M1 (`d4963a7b`). Meseros 0.5.0 y cocina 0.1.0 sin cambio. Ninguna
   prueba fija el número de versión (las de Go y los `.test.ts*` leen la metadata o no la miran).
2. **Comentarios de Go** (`3139d5dd`, solo comentarios):
   - `administration/license_clock.go:13-38`: el encabezado ya describe `time-check` que solo avisa, `time-unlock`
     como lo único que baja la hora y las rutas de soporte retiradas con 404;
   - `operations/review_r2_clock_integration_test.go:16-30`: R2-1 como historia de la L1 y qué comprueba hoy la
     subprueba; dónde están las equivalentes del `.unlock`;
   - `licensing/manager.go:39-40` (`ReplaceTrustedTimeCopy`, nombraba `AcceptSupportUnlock`): **con el texto exacto del
     parche REV-2 del revisor** (`$SP/l2/revisor/REV-2-replace-trusted-time.patch`, primer bloque), para que no choquen.
     La Fase X todavía no había tocado `manager.go` (su árbol `l2-x` seguía en `ad360980` sin cambios);
   - `licensing/status.go:150-152` (`ReplaceBySupportUnlock` como fuente del `.unlock`, D-3),
     `licensing/operations.go:52-54` (`RowLicense` con el `.unlock`), `administration/routes.go:44-46` y
     `administration/license.go:18-19` (la ruta `license/time-unlock`);
   - «Hora no confiable» en lugar de «Hora del equipo incorrecta» en los comentarios de los cupos que listó la Fase C:
     `licenseseats/seats.go:133-137`, `licenseseats/store.go:68-77` y `:267`,
     `licenseseats/clock_jump_integration_test.go:18` y `:134`, `administration/license_seats_clock_test.go:12` y `:24`;
     `store.go:68` ya no dice «el caso de la §6.3».
3. **`docs/licencias/INTEGRACION.md`** (`e5010a87`), de la L1/V1.0 a la 0.19.0 y el contrato v1.1.1: «Qué cambió con la
   v1.1.1»; las piezas (sin `unlock.go`, `support_*.go`, `cmd/soporte-desbloqueo` ni la llave de soporte; con
   `features.go`, `unlockverify.go`, `unlockaccept.go`, `license_unlock.go` y la 0032); el contenido 1.1 y las licencias
   1.0; `request_id` (§8.7), el `server_time` del desafío y el código comercial (D-13); la hora (L2-D1, D-9, D-5, las
   instalaciones que bajaron su hora con la L1); el `.unlock` (verificación, D-14, orden de escritura de L2-D13,
   auditoría, el límite conocido) y lo que se retiró; la función `cloud`; la columna «Hora no confiable» de la §6 y la
   fila del `.unlock`; la tabla de cupos con `cash_registers` (L2-D2, L2-D11, D-8; la fila de la línea 237); los códigos
   (`LICENSE_UNLOCK_INVALID` en lugar de `SUPPORT_UNLOCK_*`); las herramientas de prueba nuevas; **G-1 corregido en el
   servidor v1.1.1 según la Fase F**; y qué propuestas de la L1 entraron en la v1.1 (Anexo B) y cuáles no (L1-D33,
   L1-D50), más dos para la V1.2 (L2-D1 y la llave comprometida).
4. **Revisión de `DESBLOQUEO_SOPORTE.md`, `PASO_A_PRODUCCION.md` y `ROTAR_LLAVES.md`** (mismo commit). Lo que no
   cuadraba, corregido:
   - `ROTAR_LLAVES.md` y `PASO_A_PRODUCCION.md` citaban la «§3 de la guía»: en la guía v1.1.1 las llaves son la **§5**;
   - `PASO_A_PRODUCCION.md` no nombraba la 0.19.0 como versión de desarrollo;
   - `ROTAR_LLAVES.md` decía que retirar una llave comprometida «es una propuesta para la V1.1»: no entró, sigue
     propuesta;
   - `DESBLOQUEO_SOPORTE.md`: faltaban el límite conocido de L2-D13 y el texto de la pantalla cuando se acepta el
     archivo con el reloj todavía atrasado («Se aplicó el archivo de desbloqueo, pero…»). Lo demás coincide con la
     pantalla (`ClockBlockPage.tsx`, `LicensePage.tsx`, `UnlockFileImport.tsx`, `services/license.ts`) y con los otros
     dos documentos.
5. **`docs/API_V1.md` y `API_CONTRACTS.md`** (`4d2970a1`):
   - `API_V1.md`: la etapa L2 en el encabezado; la lista de capacidades de `GET version` (línea 62) con
     `license-unlock-v1` y `license-cloud-v1` y, porque también faltaban, `kitchen-coverage-v1` (K1.1) y
     `table-unions-v1` (M1); «Hora no confiable» en las líneas que dejó la Fase C (cupos, ~906, y pantalla de cocina,
     ~989); el formato del código comercial; el punto de las rutas de la hora del escritorio (~1311-1319), que ya no dice
     que la comprobación que coincide baja la hora y nombra `time-unlock`;
   - `API_CONTRACTS.md`: sección nueva «Etapa L2 · contrato de licencias v1.1.1» (cupo de caja al operar como caja,
     `time-unlock`, `time-check`, rutas de soporte retiradas, `license.cloud`, código comercial, sin locks nuevos) y las
     notas de la L1 que cambiaron (cobrar sin cupo, la caja de una terminal revocada, el formato del código).
6. **`CLAUDE.md`** (`c0bec451`), por secciones, sin reformatear lo demás:
   - encabezado: «Última revisión» del 03/12/2026 en la L2 con su resumen y las versiones al terminar (servidor 0.19.0,
     API v1, esquema 32 con `0032_licencias_v1_1.sql`, `license-unlock-v1` y `license-cloud-v1`, Android sin cambio) y
     **la M1 como «la etapa anterior»** (sale la K1.1);
   - §3: el punto de la licencia (desde la L2 solo el `.unlock` baja la hora) y un punto nuevo «Licencia desde la etapa
     L2» (contrato v1.1.1, `.unlock`, `server_time` del desafío solo como aviso y el de las respuestas según L2-D1,
     «Comprobar la hora» que solo compara, «hora no confiable», `cloud`, cupo de caja por terminal); en «Composición del
     backend», la nota de las rutas retiradas en el punto L1 y el punto «Etapa L2» (rutas, archivos, ninguna
     `license/*` desconocida pasa de 404, capacidades y **ningún lock nuevo**: el siguiente libre sigue siendo
     7820148312; se comprobó con `git diff d4a6310` de `backend/`);
   - §4: sin `tools/soporte-desbloqueo` ni `cmd/soporte-desbloqueo`, `licensing/` sin `unlock.go`/`support_*.go`,
     `contracts/licencias/` en `v1.1.1`, `config/licencias/` sin la llave de soporte, migraciones hasta la 0032 («la
     siguiente es 0033»), `docs/` con el avance y la especificación de la L2;
   - §6: punto «Etapa L2» (pruebas de Go por tema, herramientas, `workflow-stagez-l2-clock`, `-unlock`, `-cloud` y
     `-cash-seat`, el reloj solo hacia atrás, Android sin correr, la comprobación del `.pkg`);
   - §7: la llave de soporte ya no se usa; las reglas del `.unlock`;
   - §11–12: la línea de la hora de «Licencia en la interfaz (etapa L1)» y la regla de `ForOperation`; subsecciones
     nuevas **«Licencia en la interfaz (etapa L2)»** y **«Reglas permanentes desde la etapa L2»**;
   - §13–14: la fila L2; §15: la etapa L2 (L2-D1 a L2-D14 y D-1 a D-14) y notas en las decisiones de la L1 que
     cambiaron (V1.0, «Hora del equipo incorrecta», cobrar sin cupo, la baja de la hora, L1-D19, G-1, L1-D53);
   - §16–17: el contrato v1.1.1; **la línea de producción que pedía `soporte-production.pub.json`** (§17, antes línea 948) ya dice que no hay llave de soporte;
   - §19: «Etapa L2 sin verificar y limitaciones» (L2-D1, L2-D13, L2-D2, lo no verificado, la lista del propietario, la
     llave de soporte que puede borrar, la instalación real); la 0.19.0 como versión de desarrollo; §20: la 0032.
7. **Guía del propietario** (`804627ad`). No hay una guía general de la licencia para el propietario en `docs/`: la
   única sección de licencia para él es la 11 de `docs/ANDROID_INSTALAR.md` (y `licencias/DESBLOQUEO_SOPORTE.md`, para
   el propietario y soporte, que ya describe el `.unlock`). Ahí se agregó, en lenguaje sencillo, qué hacer si el aviso de
   la hora sigue con la hora ya correcta (el archivo de desbloqueo en la computadora principal) y que cada computadora
   que cobra ocupa su cupo de caja (los teléfonos no cobran). «Reportes en línea» no se agregó ahí porque Android no lo
   muestra.

### Decisiones propuestas

- **El comentario de `manager.go:39-40` usa el texto exacto del parche REV-2.** Porqué: el mismo renglón lo cambia el
  revisor; con el mismo texto, una unión de ramas no choca. Si se aplica el parche REV-2 con `git apply` después de unir
  esta rama, su primer bloque ya estará aplicado: usar `git apply --3way` (o saltar ese bloque). Si REV-2 no se acepta,
  el texto sigue siendo cierto («solo la usa el desbloqueo»).
- **La lista de capacidades de `API_V1.md` incluye también `kitchen-coverage-v1` y `table-unions-v1`**, que faltaban
  desde la K1.1 y la M1. Porqué: la lista es la que leen los clientes para saber qué existe; documentar solo las de la
  L2 la dejaría incompleta.
- **El encabezado y la fila L2 de `CLAUDE.md` no traen cifras de la regresión ni el SHA del `.pkg`**: dicen «en el
  avance». Porqué: la regresión completa y el `.pkg` 0.19.0 no son de este encargo; el coordinador los completa.

### Para el coordinador

- **Completar en `CLAUDE.md`** (encabezado y fila L2 de §13–14) los resultados de la regresión completa y el `.pkg`
  0.19.0 (SHA-256 y la comprobación con `comprobar-pkg-soporte.sh`) cuando existan; no se creó un
  `docs/VERIFICATION_STAGEL2.md` (no lo pide la especificación).
- **REV-1 y REV-2** del revisor siguen pendientes de decisión; ver la nota de `manager.go` arriba.
- **`docs/ETAPA_L2_AVANCE.md`** no se tocó: este resumen es para unirlo.

### Pendiente (no se toca en esta etapa)

- **KDoc de Android**: `android-core/model/src/main/kotlin/com/adelpos/core/model/license/LicenseSummary.kt:23` dice
  todavía «Hora del equipo incorrecta». Cambiarlo obligaría a subir la versión de las aplicaciones; queda para la
  próxima etapa que toque `android-core/`.
- **El texto del cupo de caja en Android** (`LicenseMessages.kt`) sigue con el de la L1 (L2-D11: Android no cobra y no
  cambia de versión).
- **Nombres de subpruebas de Go** que dicen «Hora del equipo incorrecta» (`operations/stagel1_license_gate_test.go:407`,
  `operations/stagek1_kitchen_display_test.go:324` y el comentario `:1293`): son nombres de pruebas, no se cambiaron.
- **`README.md:303`** («La distribución comercial sigue bloqueada hasta integrar licenciamiento») es anterior a la L1;
  no lo cambia la L2 (sigue sin servidor de licencias de producción), se dejó igual.

### Pruebas (lo que realmente se ejecutó)

| Prueba                                                                                                                    | Resultado                                                                                                                                                                                                                       |
| ------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `iso.sh format`, `fmt-check` y `sync-check` antes de cada commit                                                          | Sin cambios pendientes; «All matched files use Prettier code style!»; «Metadatos coherentes»                                                                                                                                    |
| `ISO_TAG=G iso.sh go-unit` después de la versión y los comentarios (`3139d5dd`)                                           | Aprobado (40 paquetes `ok`; vet normal e `integration`, `test -race`, Windows)                                                                                                                                                  |
| `ISO_TAG=G iso.sh go-unit` al final, con `API_V1.md` cambiado (lo leen `TestDocumentStructure` y `TestDocumentedInAPIV1`) | Aprobado (40 paquetes `ok`)                                                                                                                                                                                                     |
| `gofmt -l` de los paquetes con comentarios cambiados                                                                      | Sin salida                                                                                                                                                                                                                      |
| Búsqueda de pruebas que fijen la versión (`0.18.0`, `generated/product` en pruebas del escritorio)                        | Ninguna fija el número: Playwright (`license-flow.ts`, `native-driver.ts`…) y Rust (`include_str!` en `vault.rs`, `installation.rs`…) leen `desktop/src/generated/product.json` al compilar o al correr; Go lee `metadata.json` |
| `md5 -q docs/etapas/ETAPA_L2_LICENCIAS_V1_1.md` antes, durante y después                                                  | `0ab8633ab14a76c149337b83c97fe880` siempre                                                                                                                                                                                      |

No se corrieron: Vitest (ninguna prueba del escritorio fija la versión; solo cambiaron archivos generados y
documentación), `go-int` (solo comentarios en Go), `cargo` (solo el número de versión de `Cargo.toml`/`Cargo.lock`),
Playwright ni Android. No se llamó a `licensing.sicrat.com` ni se leyó el archivo de códigos.

### Commits (rama `etapa-l2-g`, sin líneas de atribución)

| Commit     | Título                                                                                                 |
| ---------- | ------------------------------------------------------------------------------------------------------ |
| `b9232bca` | versión 0.19.0 del servidor y el escritorio                                                            |
| `3139d5dd` | comentarios de Go que describían la baja de la hora y el desbloqueo de soporte de la L1                |
| `e5010a87` | INTEGRACION.md al contrato v1.1.1 y coherencia de DESBLOQUEO_SOPORTE, PASO_A_PRODUCCION y ROTAR_LLAVES |
| `4d2970a1` | API_V1.md y API_CONTRACTS.md con la etapa L2                                                           |
| `c0bec451` | CLAUDE.md con la etapa L2                                                                              |
| `804627ad` | la guía de Android explica el archivo de desbloqueo y el cupo de caja por terminal                     |

## Fase G · Regresión completa (03/12/2026)

Árbol `$SP/wt/l2-reg`, rama `etapa-l2-reg`, en la punta final de la etapa (`6dc522ad`: todas las fases, la revisión y
la Fase X unidas; servidor **0.19.0**, esquema **32**). `ISO_TAG=R2`; puertos: Go compartido de Playwright 8411, red
8412, vista previa 8413, simulador de licencias 8414, Go sin activar 8415 y Go con base limpia 8416. Registros en
`$SP/l2/reg-logs/` (`resumen.txt`: cada paso con su estado y su hora) y scripts en `$SP/l2/reg-scripts/` (`reg.sh`,
`go-rest.sh` y `count-tests.sh`).

**Condiciones.** Todo dentro de `caffeinate -di`. La Mac **no se durmió** ni tuvo la pantalla bloqueada durante
ninguna corrida (`pmset -g log` sin «Sleep», «Wake» ni «DarkWake» desde las 08:35; `ioreg` sin
`CGSSessionScreenIsLocked`). Corrió con batería, sin conectar (66 % a las 08:35 y 32 % a las 09:35). Carga: al
principio, el Chromium sin ventana del otro proyecto del propietario (≈ 800 % de CPU, no se tocó) más `go-int`,
Playwright y el agente de Android (`ISO_TAG=AN`, sus emuladores) a la vez: carga de la Mac hasta **99** a las 08:39;
desde las 08:50 ese Chromium ya no estaba y la carga bajó a 4–25. Lejos de las 05:00 (M1-D23 y
`TestOperationalReports`).

**Ningún servidor de licencias real.** Los seis Go temporales de Playwright (dos corridas × compartido, sin activar y
base limpia) tenían `license_server_url` = `https://127.0.0.1:8414` (el simulador `license-test`) y `test_mode: true`;
ningún registro de la regresión ni de esos Go nombra `sicrat`. Las pruebas de Go usan los vectores del contrato y
`licensetest`. No se leyó el archivo de códigos de prueba.

### Resultados

| Suite                                                                                                                                                 | Motor    | Pruebas                                                                                                                                                                                                                           | Resultado                                                                                                                         | Tiempo                 |
| ----------------------------------------------------------------------------------------------------------------------------------------------------- | -------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------- | ---------------------- |
| Verificador de referencia copiado (`go run -C contracts/licencias/v1/verify . ../fixtures/vectors.json`, `GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off`) | Go       | 20 licencias, 17 negativos, 10 de revisión, 13 estados, 4 posesión, 3 `.licreq`; V1.1: 8 + 10 licencias, 6 negativos de funciones, 39 evaluaciones, 21 casos v1.0.0, 1 desbloqueo válido, 23 casos de desbloqueo y 1 de reintento | **OK**                                                                                                                            | 5 s                    |
| Comprobación de `contracts/licencias/ORIGEN.md` (`shasum -a 256 -c`)                                                                                  | —        | 57 archivos copiados                                                                                                                                                                                                              | **57 OK**                                                                                                                         | (en el anterior)       |
| `format` (no cambió nada), `fmt-check` (con `check-legacy-data`, Prettier, `gofmt`, `cargo fmt`) y `sync-check`                                       | —        | —                                                                                                                                                                                                                                 | **Aprobados**; árbol sin cambios; md5 de la especificación `0ab8633a…` sin cambio                                                 | 72 s, 66 s y 0 s       |
| `go-unit` (vet normal e `integration`, `go test -race ./...`)                                                                                         | Go       | 40 paquetes, 631 pruebas de primer nivel                                                                                                                                                                                          | **39/40** a la primera: fallaron por tiempo las dos de barridos JPEG de `catalog` (abajo)                                         | 77 s                   |
| Las dos de `catalog`, solas (`-race`), tres veces                                                                                                     | Go       | 2 × 3                                                                                                                                                                                                                             | **6/6** (0,21–0,28 s cada una)                                                                                                    | 30 s con lo siguiente  |
| `GOOS=windows` build, vet y vet `integration` (el `go-unit` se detuvo antes por `set -e`; corridos aparte con `go-rest.sh`)                           | Go       | —                                                                                                                                                                                                                                 | **Aprobados**                                                                                                                     | (en el anterior)       |
| `go-unit` completo otra vez al final, con menos carga (carga 3)                                                                                       | Go       | 40 paquetes, 631                                                                                                                                                                                                                  | **40/40**, con los pasos de `GOOS=windows` («go-unit aprobado»)                                                                   | 27 s (09:35)           |
| `go-int ./internal/database`                                                                                                                          | Go + PG  | 24                                                                                                                                                                                                                                | aprobado                                                                                                                          | 64 s                   |
| `go-int ./internal/administration` (con `TestStage9HLegacyMigrationRoutes`)                                                                           | Go + PG  | 45                                                                                                                                                                                                                                | aprobado                                                                                                                          | 479 s                  |
| `go-int ./internal/catalog`                                                                                                                           | Go + PG  | 38                                                                                                                                                                                                                                | aprobado                                                                                                                          | 37 s                   |
| `go-int ./internal/operations`                                                                                                                        | Go + PG  | 43                                                                                                                                                                                                                                | aprobado                                                                                                                          | 974 s                  |
| `go-int ./internal/payments`, `reports`, `reports/operational` (a las 09:04)                                                                          | Go + PG  | 39, 37 y 2                                                                                                                                                                                                                        | aprobados                                                                                                                         | 3, 151 y 46 s          |
| `go-int ./internal/designer`, `identity`, `apicontract` (`TestContractV1`), `backupschedule`                                                          | Go + PG  | 6, 9, 6 y 24                                                                                                                                                                                                                      | aprobados                                                                                                                         | 25, 23, 55 y 10 s      |
| `go-int ./internal/discovery`, `legacyimport`, `licensing`, `licenseseats`                                                                            | Go + PG  | 8, 29, 98 y 10                                                                                                                                                                                                                    | aprobados                                                                                                                         | 6, 15, 24 y 7 s        |
| `go-int ./cmd/ad-el-pos-server` (con el candado `$SP/l2/candado-cmd`, liberado al terminar)                                                           | Go + PG  | 8                                                                                                                                                                                                                                 | aprobado                                                                                                                          | 67 s                   |
| **Integración: 16 de 16 paquetes de la tupla** de `scripts/database.py`, todos a la primera                                                           | Go + PG  | **426** pruebas de primer nivel                                                                                                                                                                                                   | **16/16**                                                                                                                         | ≈ 33 min (08:35–09:09) |
| `scripts/macos-pkg/test-scripts.sh` (destino falso, sin root)                                                                                         | —        | 31 comprobaciones                                                                                                                                                                                                                 | **31 ok**, 0 fallas («Scripts del instalador: todo correcto»)                                                                     | 5 s                    |
| Vitest (con `tsc --noEmit`)                                                                                                                           | Node     | 116 archivos, **1 110** pruebas                                                                                                                                                                                                   | **0 fallas**                                                                                                                      | 58 s                   |
| `npm run build`                                                                                                                                       | Node     | —                                                                                                                                                                                                                                 | aprobado                                                                                                                          | 26 s                   |
| `cargo test --locked --offline`                                                                                                                       | Rust     | 124 aprobadas, 4 ignoradas                                                                                                                                                                                                        | **0 fallas**                                                                                                                      | 75 s                   |
| **Playwright, suite completa** con los cuatro servidores (`ISO_LICENSE_SIM=1`, 8414, 8415 y 8416), sin filtros                                        | Chromium | 62 (50 especificaciones)                                                                                                                                                                                                          | **62/62** a la primera                                                                                                            | 28,2 min (08:38–09:06) |
| **Playwright, suite completa**, lo mismo                                                                                                              | WebKit   | 62 (50 especificaciones)                                                                                                                                                                                                          | **62/62** a la primera                                                                                                            | 28,1 min (09:06–09:35) |
| Lector del sistema anterior con Docker real (`ADEL_TEST_DOCKER=1`)                                                                                    | —        | —                                                                                                                                                                                                                                 | **No corrido**: Docker Desktop no estaba en marcha (`docker info`: sin `docker.sock`) y no se arrancó; la etapa no toca el lector | —                      |

Los números de pruebas de Go son las de primer nivel que lista `go test -list` con las mismas banderas (`-race`, y
`-tags=integration` en `go-int`); las subpruebas no se cuentan.

### Fallas y cómo se resolvieron

- **`TestCatalogImageRejectsProgressiveJPEGWithTooManyScans` y `TestCatalogImageCountsScansAfterStrayByteAfterSOI`**
  (`backend/internal/catalog/images_test.go:89` y `:110`) fallaron en el primer `go-unit` (08:37–08:38) con «El rechazo
  tardó 571 ms / 558 ms» contra su límite de 500 ms, con la carga de la Mac cerca de 99 (el Chromium del otro proyecto,
  `go-int` de `administration` y Playwright a la vez). Solas, tres veces seguidas con `-race`: 6/6 (0,21–0,28 s); y el
  `go-unit` completo repetido al final, 40/40. Miden tiempo de reloj; la etapa no las toca (último cambio en la 9C,
  `eb148c95`). **No son de la etapa**: es la misma falla por carga que ya vio la unión A+R+C. Como ese `go-unit` se
  detuvo en `go test` (`set -e` del arnés), los pasos de `GOOS=windows` se corrieron aparte (`go-rest.sh`) y otra vez
  dentro del `go-unit` final: aprobados.
- **`TestStage9HLegacyMigrationRoutes`** (`administration`) y **`workflow-stage9g-two-terminals`** (las dos pruebas de
  la especificación, la de «Dos terminales a la vez…» con la corrección de la Fase X) **aprobaron a la primera** en
  esta regresión: `go-int ./internal/administration` aprobado; en Playwright, 4,7 s y 28,0 s en Chromium, y 4,7 s y
  28,7 s en WebKit.
- Nada más falló: no hubo que corregir nada ni repetir ninguna otra suite.

### No verificado

- **El lector del sistema anterior con Docker real** (`ADEL_TEST_DOCKER=1 … TestLegacyPrepareWithDocker`): no se corrió
  porque Docker Desktop no estaba en marcha y el encargo pide correrlo solo si está disponible sin pedir nada. La etapa
  no toca el lector; las demás pruebas del lector (con `docker` simulado) sí corrieron en `go-unit` (`legacyread`,
  `legacypkg`, `legacysynth`) y en `go-int ./internal/legacyimport`.
- **Android** no es de esta regresión (lo corre el otro agente, `ISO_TAG=AN`).
- **El `.pkg` 0.19.0** no se compiló aquí: solo se probaron sus scripts con destino falso (`test-scripts.sh`).

### Commits

Ninguno: la regresión no encontró defectos del producto ni de las pruebas de la etapa.

## Fase G · Android contra el servidor 0.19.0 (03/12/2026)

Árbol `$SP/wt/l2-an`, rama `etapa-l2-an` en `6dc522ad` (la punta de la etapa: servidor **0.19.0**, esquema **32**),
`ISO_TAG=AN`, puertos 8421 (HTTP local) y 8422 (HTTPS de red). **Sin cambios de código ni commits**: meseros **0.5.0**
(versionCode 6) y cocina **0.1.0** (versionCode 1), como dice L2-D17. `android/`, `android-core/`, `cocina/` y
`scripts/android-e2e.sh` no cambian desde `main` (`d4a6310`), comprobado con `git diff --stat`.

### Qué se hizo

1. **Pruebas JVM** de los tres proyectos Gradle con el arnés (`iso.sh <árbol> gradle`, `ISO_GRADLE_DIR`). La primera
   corrida salió de la caché de compilación de Gradle (`FROM-CACHE`: las pruebas no se ejecutaron), así que no cuenta;
   se repitió con `--rerun` en cada tarea de prueba y se copiaron y contaron los XML de cada proyecto.
2. **APK debug y de pruebas** de meseros y cocina compilados en el árbol (no son de entrega; `aapt`: `com.adelpos.meseros`
   0.5.0/6 y `com.adelpos.cocina` 0.1.0/1), antes de encender los emuladores (nada de Gradle mientras corren).
3. **De extremo a extremo** con `scripts/android-e2e.sh` contra un **Go temporal nuevo por suite** (`iso.sh server-up`
   en modo de pruebas, con `ISO_LICENSE_TRUST` = `vectors.json` y `ISO_CLOCK_FILE`; sin `ISO_LICENSE_URL`), uno a la vez
   en cada emulador (`iso.sh - emu-up`, sin ventana y de solo lectura; `ANDROID_SERIAL` siempre puesto):
   - `Pixel_Tablet` (del propietario, solo lectura) en 5580: Android 17, API 37;
   - `ADEL_A1_Tablet_API26` en 5582: Android 8.0, API 26.

   Suites: `license` (l1–l8, con `ADELPOS_E2E_CLOCK_FILE`), `kitchen` (k1–k13 sin k12, con
   `ADELPOS_E2E_DATABASE_URL` para los avisos de k4 y k5) y `access` 1–5 y, con **otro** Go temporal (otra identidad,
   sin reinstalar), 6–7, como la suite `all`. Cada suite desinstala la aplicación y sus pruebas (también
   `local.adel.pos.android` y su `.test`) e instala con `adb install --no-streaming -r -t`; el guion corre con
   `--no-install` (ver la decisión propuesta).

4. Cada orden larga corrió dentro de `caffeinate -di`. `pmset -g log`: la última suspensión de la Mac fue a las 08:24,
   antes de empezar; ninguna durante las corridas (de las 08:33 a las 09:02, más o menos).

### Pruebas (lo que realmente se ejecutó)

#### JVM (Mac, con `--rerun`)

| Proyecto (tareas)                                    | XML | Pruebas | Resultado                       | Tiempo |
| ---------------------------------------------------- | --- | ------- | ------------------------------- | ------ |
| `android-core` (`:model:test`, `testDebugUnitTest`)  | 15  | **93**  | 0 fallas, 0 errores, 0 omitidas | 16 s   |
| `android` (`:core:domain:test`, `testDebugUnitTest`) | 50  | **350** | 0 fallas, 0 errores, 0 omitidas | 54 s   |
| `cocina` (`testDebugUnitTest`)                       | 6   | **56**  | 0 fallas, 0 errores, 0 omitidas | 7 s    |

Las mismas cifras que la regresión de la M1 (93, 350 y 56). Lint no se corrió (no lo pide el encargo).

#### De extremo a extremo contra el Go temporal 0.19.0

| Suite (pasos)                                                  | `Pixel_Tablet` · Android 17 (5580) | `ADEL_A1_Tablet_API26` · Android 8 (5582) |
| -------------------------------------------------------------- | ---------------------------------- | ----------------------------------------- |
| `license` (l1–l8)                                              | **8/8** (197 s)                    | **8/8** (136 s)                           |
| `kitchen` (k1–k11 y k13, más los avisos de k4 y k5 en la base) | **14/14** (322 s)                  | **14/14** (282 s)                         |
| `access` 1–5                                                   | **5/5** (44 s)                     | **5/5** (59 s)                            |
| `access` 6–7 (otro Go temporal, sin reinstalar)                | **2/2** (18 s)                     | **2/2** (13 s)                            |

- Cada paso con su salida de `am instrument` y «OK (1 test)»: 27 por emulador (8 + 12 + 5 + 2), más las 2 comprobaciones
  de `ready_notices` (k4: mesa 6 y para llevar 2; k5: 2 antes de recuperar y 0 después) en los dos.
- Capturas de la propia prueba: 12 de `license` y 14 de `kitchen` por emulador (no son pantallas nuevas: la etapa no
  cambia ninguna pantalla de Android, así que no hay capturas de la etapa que entregar).
- `k10` (lo que tarda Android en volver a tener red tras cortes de 1, 3, 5 y 35 s): Android 17 [2930, 4112, 6159,
  36165] ms; Android 8 [1279, 3311, 5283, 35321] ms; en los dos el aviso salió solo con el corte largo.
- Tiempos parecidos a los de la M1 (`license` 144/123 s, `kitchen` 317/285 s, `access` 46+18 / 69+18 s).
- Registros del Go temporal (`go-server.log` de cada suite en Android 8 y de `access-6y7` en Android 17): **0 ERROR**;
  los únicos WARN son `license_test_trust_enabled`, `license_test_clock_enabled` y `license_server_disabled` con
  `reason: remote_not_allowed` (en modo de pruebas el cliente de licencias solo habla con loopback: **no se llamó a
  `licensing.sicrat.com`**).

#### Lo que la etapa cambió y llegó a las aplicaciones (comprobado)

- **Licencias 1.1**: `license-test issue` firma 1.1 por omisión (L2-D7); todas las suites corrieron con licencias 1.1
  aceptadas por el verificador nuevo (premium, 0 comanderos, en tolerancia y vencida).
- **`license.cloud`** (Fase E): en el Go temporal de la última corrida, `GET license/status` trae `license.cloud`
  (`active: false`, `reason: not_in_features`) y `GET auth/me` trae el resumen de siempre, sin `cloud` (L2-D12). Meseros
  y cocina leen ese resumen; los campos nuevos no les llegan y, si llegaran, `ApiJson` los ignora.
- **La hora** (Fase C): `l5` (reloj del Go 2 h atrás) muestra el aviso fijo con `LicenseMessages.CLOCK_INVALID`, el
  detalle «La computadora principal tiene la hora…» y el rechazo del pedido; `l6` (reloj corregido) lo quita y el pedido
  sale. Mismo `clock.blocked` y mismos textos: sin cambios para Android.
- **Cupos** (Fase D): el cupo de comanderos (`l1`, `l3`, `l4`) y el de cocina (`k2`, `k13`) funcionan igual; el cupo de
  caja al cobrar no toca a Android, que no cobra.
- **Rutas `license/*` desconocidas → 404** (Fase R): `GET license/no-existe` responde 404. Ninguna aplicación llama a
  rutas `license/*` (búsqueda en el código principal de `android/`, `android-core/` y `cocina/`: ninguna), así que no les
  afecta.

Detalle en `$SP/l2/g-android/resultados/comprobacion-api.txt`.

### Lo que falló y por qué

- **Nada del producto.**
- Una primera corrida en `Pixel_Tablet` se detuvo antes de empezar `license`: **error de mi guion**, que contaba también
  el «Success» de la desinstalación y creyó que la instalación había fallado (las dos instalaciones decían «Success»).
  Se corrigió el guion, se apartó esa carpeta (`resultados/descartadas-guion/`) y se repitió todo desde el principio.
- La primera corrida JVM salió de la caché de Gradle (ver arriba); se repitió con `--rerun`.

### No verificado

- **Instrumentadas** (`connectedDebugAndroidTest`) de los tres proyectos: no se corrieron (no las pide el encargo; el
  código de las aplicaciones no cambió).
- Las demás suites de extremo a extremo (`catalog`, `waiter`, `field`, `takeaway`, `precheck`, `alerts`, `adjustments`,
  `unions`, `legacy`, `connection` y `endtoend`): fuera del encargo.
- La instalación con Gradle (`installDebug`) que hace el guion por omisión: no se usó en ningún emulador (ver la decisión
  propuesta).
- Teléfono (`Pixel_8` o `ADEL_M1_Phone_API37`), dispositivos físicos y wifi real: fuera del encargo.
- Los registros del Go de `license`, `kitchen` y `access` 1–5 en `Pixel_Tablet` no se guardaron (el guion los copia desde
  la corrida de Android 8); los pasos sí quedaron.
- La aplicación normal con la búsqueda automática nunca se abrió (los emuladores ven el anuncio mDNS del servicio real):
  solo los ejecutores de prueba, con el tipo `_adelpostest._tcp`.

### Decisión propuesta

- **Instalar con adb y correr el guion con `--no-install` en los dos emuladores** (no solo en Android 8). _Porqué_: en
  Android 8 la instalación por Gradle se colgaba (A3-D33; así se hizo en la K1 y la M1) y, con los APK compilados antes,
  ninguna corrida usa Gradle mientras el emulador trabaja. Se desinstalan los mismos paquetes que `install_app` del guion
  (la aplicación, sus pruebas y los de la 0.1.0), así que cada suite empieza igual que con la instalación del guion.

### Observación sobre el arnés (no se cambió)

- `iso.sh - emu-up`, si el emulador no responde la primera vez, hace `adb kill-server`: con otro agente usando emuladores
  a la vez, cortaría su adb. Aquí no pasó (los dos arrancaron a la primera y no había otros emuladores).

### Archivos

- Guiones: `$SP/l2/g-android/scripts/jvm.sh` (JVM con `--rerun` y conteo de XML), `e2e.sh` (Go temporal nuevo, instalación
  con adb, `android-e2e.sh` con tiempo límite de 100 minutos y copia del registro del Go), `emulador.sh` (las cuatro
  corridas de un emulador) y `vigilar.sh`.
- Resultados: `$SP/l2/g-android/resultados/jvm/` (registros, `resumen.txt` y `xml/`, 71 XML),
  `resultados/Pixel_Tablet/` y `resultados/ADEL_A1_Tablet_API26/` (`resumen.txt`; por corrida `summary.txt`,
  `corrida.txt`, `instalacion.txt`, `servidor.txt`, la salida de cada paso, su logcat y `screens/`) y
  `resultados/comprobacion-api.txt`.
- Al terminar: emuladores 5580 y 5582 apagados, Go temporal `AN` detenido y su base borrada, puertos 8421 y 8422 libres,
  árbol sin cambios. md5 de la especificación: `0ab8633ab14a76c149337b83c97fe880`.

## Fase G · Entrega (03/12/2026)

- **`etapa-l2`** avanzó a `6dc522ad` (todas las fases, la revisión, la Fase X y la documentación) después de la
  regresión completa y de las pruebas de Android, las dos aprobadas sobre ese mismo commit.
- **`.pkg` 0.19.0**: `./scripts/dev.sh build-macos-pkg` sobre una copia exacta (`git archive`) de `6dc522ad` (2 217
  archivos, los mismos del commit), en `$SP/build-l2/` con `$SP/l2/build-final.sh`, dentro de `caffeinate -di`; tardó
  127 s y verificó la firma ad hoc. Copiado a
  `desktop/src-tauri/target/release/bundle/macos-pkg/AD-EL POS_0.19.0.pkg`: **24 161 560 bytes**, SHA-256
  `69f450d15f69fdc889af0892686d24800244aa0c566f684e8494551e9aacf83f`. Servidor y aplicación 0.19.0.
- **Sin la herramienta de soporte** (especificación §2.2): `$SP/l2/comprobar-pkg-soporte.sh` sobre ese `.pkg` dio «OK:
  el .pkg no lleva la llave pública de soporte ni la herramienta» (expande el `.pkg`, pasa `strings` al servidor de
  `Contents/MacOS` y busca archivos `*soporte*` o `*desbloqueo*`; contra el `.pkg` 0.18.0 da FALLA, como debe).
- **Sin APK nuevo**: meseros 0.5.0 y cocina 0.1.0 no cambian (Fase G de Android).
- **Para el propietario**:
  - instalar el `.pkg` con «Servidor del restaurante» marcada (contraseña de administrador): el `host` respalda
    (`…-antes-de-migrar.dump`) y aplica la `0032` al arrancar; desde entonces la `0032` es inmutable;
  - la llave privada de desarrollo de soporte de `~/.adel-pos-dev/soporte/` ya no se usa: puede borrarla;
  - la carpeta `~/.adel-pos-dev/unlock/` (el `.unlock` ya usado de la Fase F) y la instancia conservada
    `~/.adel-pos-dev/instancias-l2/` (la Mensual ya liberada) se pueden borrar cuando quiera.
- **Licencias de prueba al terminar**: la Prueba y la Mensual quedaron liberadas (Fase F); la Perpetua no se usó.
