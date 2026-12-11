# Etapa N2 — Pantalla «Reportes en línea» y prueba contra cloud.sicrat.com: avance

Especificación: [docs/etapas/ETAPA_N2_NUBE_PANTALLA.md](etapas/ETAPA_N2_NUBE_PANTALLA.md). Rama `etapa-n2`, creada desde
`origin/main` `e31c312b` (servidor 0.20.0, esquema 33, sin `.pkg`; meseros 0.5.0 y cocina 0.1.0, confirmados en
`config/product.json` y `CLAUDE.md`). Al terminar: servidor 0.21.0 con su `.pkg`; Android sin cambio.

**Etapa terminada (11/12/2026).** Servidor **0.21.0** (`b4349416`), esquema **34** (la 0034), `min_client_versions` sin
cambio y ninguna capacidad nueva; meseros 0.5.0 y cocina 0.1.0 sin cambio. Fases: 0, A1, A2, B, la revisión
independiente de N2-D3 y N2-D4 con sus correcciones, C (la guía del dueño y la documentación), D (contra
`cloud.sicrat.com` con el propietario: 16 522 registros confirmados en el VPS, cuarentena 0, el corte en `match`; ningún
defecto) y E (la regresión completa, aprobada salvo `workflow-stagez-m1-unions` en Chromium, una prueba de la M1 frágil
por tiempos y ajena a la N2). El `.pkg` 0.21.0 se armó sobre `873635c2` (SHA-256
`6dbecd1710f292449c4c1befeec05235f8178792572d2f8be07484f57ad95f43`) y aplica la 0033 y la 0034; lo instala el
propietario. Fusionada en `main` el 11/12/2026. Ver «Fase E» y «`.pkg` 0.21.0» al final.

**Límite de agentes:** la especificación vuelve a pedir un máximo de 2 agentes a la vez (§0), más reciente que el
permiso del 02/12/2026 de usar más: se respeta. Los subagentes no lanzan otros.

## Decisiones del coordinador sobre la Fase 0 (10/12/2026)

- **N2-D1 a N2-D10 y N2-D12**: aceptadas como se proponen abajo.
- **N2-D3 y N2-D4 pasan por un revisor independiente**: tocan el envío (el corte de control en el estado propio, con la
  migración 0034) y la guarda de red del cliente de la nube. Es lo que pide la misma §0 de la especificación («si hay
  que corregir algo del envío, la corrección sí pasa por un revisor»). Con la 0034, el `.pkg` 0.21.0 aplica la 0033 y
  la 0034 (esquema 34).
- **P1 · El texto del aviso**: se usa **tal cual** el de la especificación (§1.2), que es la redacción del propietario
  (la guía 1.4 deja la redacción final al propietario). Versión del texto: `1`.
- **P2 · N2-D11, el orden de la Fase D**: aceptado. El historial sintético y un día con volumen se cargan antes de
  vincular, para que la carga inicial tenga varios lotes y el reinicio caiga de verdad a la mitad; después de vincular,
  la operación en vivo con las tres cancelaciones y el corte de caja. Cubre todos los pasos de la §4.1.

---

## Fase 0 · Verificación y plan (10/12/2026)

Árbol `$SP/wt-0`, rama `etapa-n2-0` (igual a `etapa-n2`, `8e739793`). **Sin cambios de código ni commits**: solo lectura,
pruebas que ya existían y este plan. Sin datos reales ni secretos; no se abrió `~/.adel-pos-dev/licencias-prueba.txt`;
ningún servidor real (`cloud.sicrat.com`, `licensing.sicrat.com`), ni 55432, 8181, 8443 ni 55710.

### 1. Lo verificado

#### 1.1 Las rutas `cloud/*` de la N1 (`administration/cloud.go`, `cloudsync/view.go`, `operations.go`, `docs/API_V1.md`)

Comunes a las cuatro: permiso `cloud.manage` (sin él, 403 `PERMISSION_DENIED`, auditado como denegación); ruta
desconocida 404 `NOT_FOUND`, otro método 405 `METHOD_NOT_ALLOWED`; cuerpo vacío, inválido o con propiedades desconocidas,
400 `VALIDATION_ERROR`. En la transacción de la petición solo se valida; la red y lo local van después de confirmarla
(`completeDeferred`), con un plazo de **150 s** en Go (`cloudTimeout`, `http.go:103`). `GET cloud/status` es lectura (F6
de la tabla de la licencia); vincular, desconectar y la época nueva son administración (F7): sin activar o con la hora no
confiable responde antes la puerta de la licencia.

**`GET cloud/status`** (`StatusView`, `view.go:39`). Lo local siempre al momento; con vinculación vigente y sin
`stopped`/`identity`, además `GET /api/v1/status` de la nube, reutilizado 30 s (un error, 10 s o su `Retry-After` hasta
1 min; N1-Y).

| Campo                                         | Valores y cuándo aparece                                                                                                                                                                                                                 |
| --------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `available`                                   | `false` solo si la versión no trae el motor (`state: unavailable`, todo lo demás vacío salvo `default_address`)                                                                                                                          |
| `state`                                       | `unavailable`, `not_linked`, `stopped`, `identity`, `paused`, `sending`, `up_to_date` (en ese orden de prioridad)                                                                                                                        |
| `linked`                                      | bool                                                                                                                                                                                                                                     |
| `cloud_url`                                   | la dirección guardada (termina en `/api/v1`); `null` sin vincular                                                                                                                                                                        |
| `default_address`                             | **la de la compilación**: `"https://cloud.sicrat.com"` en desarrollo, `null` en producción; **siempre presente**, también sin vincular                                                                                                   |
| `link`                                        | `{link_id, branch_name, account_name, linked_at}` (lo guardado al vincular); `null` sin vincular                                                                                                                                         |
| `last_accepted_at`                            | «Última sincronización» (último lote con 200); `null` si ninguno                                                                                                                                                                         |
| `last_contact_at`                             | última respuesta 200 de la nube a cualquier llamada                                                                                                                                                                                      |
| `history`                                     | `{started, sent_records, total_records, complete, percent}`; `percent` entero 0–100 calculado en Go (99 máximo sin cerrar; 100 con `complete`)                                                                                           |
| `pending_batches`                             | `{live, history}`: lotes armados que esperan su 200                                                                                                                                                                                      |
| `pause`                                       | `{reason, until}` o `null`. `reason`: `network`, `timeout`, `tls`, `invalid_response` (sin respuesta de la nube); `rate_limited`, `internal_error`, `unavailable`, `challenge_invalid`; `cloud_inactive`, `account_suspended` (una hora) |
| `stopped`                                     | `{scope: all                                                                                                                                                                                                                             | live               | history, code, message}`o`null`. `installation_not_linked`/`installation_unlinked`→ «Esta sucursal ya no está conectada a ADEL POS Cloud.»;`sequence_conflict`, `batch_id_conflict`, `epoch_superseded`→ el`message` de la nube + «Contacta a soporte.»; errores del programa con su texto |
| `last_error`                                  | `{code, message, at}` o `null` (el texto de la nube cuando lo mandó)                                                                                                                                                                     |
| `identity`                                    | `{reason: copied                                                                                                                                                                                                                         | machine_unverified | identity_unavailable, message}`o`null` (la firma se niega)                                                                                                                                                                                                                                 |
| `clock`                                       | `{warning, message}`; `message` = «La fecha u hora de esta computadora está mal. Corrígela para que tus reportes en línea sean correctos.» solo con `warning`                                                                            |
| `cloud`                                       | el objeto `cloud` **de la nube** tal como llegó (`active, reason, license_id, license_revision, until, grace_ends_at, evaluated_at`), de la respuesta más reciente (trabajo o consulta); `null` sin vincular                             |
| `quarantined_records`                         | entero (`data.quarantined_records`)                                                                                                                                                                                                      |
| `delayed`, `delayed_since`                    | una transacción de la base lleva más de 10 min abierta                                                                                                                                                                                   |
| `license`                                     | `{delivered, rejected_reason}`                                                                                                                                                                                                           |
| `remote`, `remote_error`, `remote_checked_at` | la respuesta de `GET /status` (o el error `{code, message, at}`, con códigos de transporte `network`, `timeout`, `tls`…) y la hora de esa consulta                                                                                       |

**`POST cloud/link`** `{address?, link_code, notice_accepted: true}` → 200 con el `StatusView` local (sin otra consulta).
Orden de los rechazos:

| Caso                                                               | Código                                                                                                                                                                                                                   | Texto (Go)                                                                                                                                       |
| ------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------ |
| Sin `notice_accepted: true`                                        | 400 `CLOUD_NOTICE_REQUIRED`                                                                                                                                                                                              | «Antes de conectar, lee y acepta el aviso de qué datos se guardan en Reportes en línea.»                                                         |
| Sin motor                                                          | 503 `CLOUD_NOT_AVAILABLE`                                                                                                                                                                                                | «Reportes en línea no está disponible en esta versión.»                                                                                          |
| Sin dirección (producción) / mal formada                           | 400 `CLOUD_ADDRESS_REQUIRED` / `CLOUD_ADDRESS_INVALID`                                                                                                                                                                   | «Escribe la dirección…» / «…no es válida: debe empezar con https://.» (`http://` solo de loopback en desarrollo)                                 |
| **Clave mal formada** (sin red)                                    | 400 `CLOUD_LINK_CODE_INVALID`                                                                                                                                                                                            | «La clave de conexión no tiene el formato correcto: CLD-XXXX-XXXX-XXXX.»                                                                         |
| Firma negada por la identidad                                      | 409 `LICENSE_INSTALLATION_COPIED` / 503 `IDENTITY_UNAVAILABLE`                                                                                                                                                           | textos de la licencia (`licenseErrorText`)                                                                                                       |
| **Sin licencia**                                                   | la puerta (F7) o 409 `CLOUD_LICENSE_REQUIRED`                                                                                                                                                                            | «…esta computadora necesita una licencia activada.»                                                                                              |
| Ya vinculada                                                       | 409 `CLOUD_ALREADY_LINKED`                                                                                                                                                                                               | (se puede volver a vincular si la nube ya la cerró: `installation_unlinked`/`not_linked`)                                                        |
| **Sin conexión** / plazo                                           | 503 `CLOUD_UNREACHABLE`, `details.reason`                                                                                                                                                                                | «No se pudo conectar con ADEL POS Cloud. Revisa la conexión a internet y la dirección, e inténtalo de nuevo.» / «…tardó demasiado en responder…» |
| **Otro entorno** (solo `GET /api/health`, la clave no se presenta) | 409 `CLOUD_OTHER_ENVIRONMENT`, `details.cloud_environment`, `details.license_environment`                                                                                                                                | «Esta dirección es de otro entorno.»                                                                                                             |
| **Clave ya usada, vencida o inexistente**                          | 409 `CLOUD_REJECTED`, `details.cloud_code: link_code_invalid`                                                                                                                                                            | el de la nube: «La clave de conexión no es válida o ya venció. Pide una nueva.» (un solo código, contrato 5.4)                                   |
| Otros rechazos de la nube                                          | 409 `CLOUD_REJECTED` (`license_invalid` + `reason`, `license_not_assigned`, `installation_linked_elsewhere`, `relink_too_soon` + `retry_after_seconds`, `signature_invalid`…); 429 `CLOUD_BUSY`; 503 `CLOUD_UNAVAILABLE` | siempre el `message` de la nube                                                                                                                  |
| La nube vinculó pero no se guardó aquí                             | 503 `CLOUD_LOCAL_SAVE_FAILED`                                                                                                                                                                                            | se recupera solo con `cloud-link.json`                                                                                                           |
| Identidad cambió / error de firma                                  | 409 `CLOUD_IDENTITY_CHANGED` / 500 `CLOUD_SIGNATURE_FAILED`                                                                                                                                                              | textos propios                                                                                                                                   |

Auditoría (transacción aparte, nunca la clave): `cloud.linked` (`cloud_url`, `link_id`, `branch_name`, `account_name`,
`cloud_active`, `new_epoch`) o `cloud.link_failed` (`code`, `cloud_code`). **Hoy no se audita el aviso**: solo se exige el
booleano, sin versión del texto.

**`POST cloud/unlink`** `{confirmed: true, force?}` → `{cloud_unlinked, already_unlinked, status}`. Sin `confirmed`, 400
`VALIDATION_ERROR`; sin vinculación, 409 `CLOUD_NOT_LINKED`; si la nube no responde o rechaza, ese código
(`CLOUD_UNREACHABLE`, `CLOUD_UNAVAILABLE`, `CLOUD_BUSY`, `CLOUD_REJECTED`) **salvo con `force`**: entonces se desconecta
solo aquí (`cloud_unlinked: false`, auditado con `cloud_error`). Si la nube ya la había cerrado, solo lo local. Borra la
vinculación, los lotes, la salida y `cloud-link.json`; conserva dirección y época. Auditoría `cloud.unlinked` /
`cloud.unlink_failed`.

**`POST cloud/new-epoch`** `{confirmed: true}` → `{released: [{scope, code}], status}`. Sin red; sin vinculación (o ya
cerrada en la nube), 409 `CLOUD_NOT_LINKED`. Sin `confirmed`: 400 con un texto que dice «época» (la pantalla siempre
manda `confirmed: true`, así que no se muestra). Auditoría `cloud.new_epoch` / `cloud.new_epoch_failed`.

#### 1.2 Pruebas que ya existían (resultado real, 10/12/2026)

| Prueba                                                                                                                                           | Resultado                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| ------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `go test -race -count=1 ./internal/cloudsync/... ./internal/administration/ ./cmd/ad-el-pos-server/ ./internal/apicontract/ ./internal/httpapi/` | **ok**, los 9 paquetes con pruebas (28 s)                                                                                                                                                                                                                                                                                                                                                                                                                     |
| `iso.sh … f0a ./internal/administration -run Cloud -count=1 -v` (clúster aislado 55499)                                                          | **ok**, 7 de 7: `TestCloudFaultForSignatureRefusals`, `TestLicenseStatusViewCloud`, `TestLicenseSnapshotFollowsTheCloudFeature`, `TestCloudRoutes`, `TestCloudRoutesWithTheRealEngine`, `TestCloudRoutesWithoutTheEngine`, `TestStageL2CloudFeatureFromTheLicensePanel` (30 s). Cubren `CLOUD_ADDRESS_INVALID`, `ALREADY_LINKED`, `LINK_CODE_INVALID`, `NOTICE_REQUIRED`, `NOT_AVAILABLE`, `NOT_LINKED`, `OTHER_ENVIRONMENT`, `REJECTED`, 403, 404, 405 y 400 |
| `iso.sh … f0b ./internal/cloudsync -count=1 -v`                                                                                                  | **ok**, 33 de 33 (25 s), entre ellas `TestLinkChecksTheEnvironmentFirst`, `TestUnlink`, `TestStatusView`, `TestNewEpochBySupport`, `TestStatusReusesTheRemoteQuery`, `TestRealEngineEndToEnd`                                                                                                                                                                                                                                                                 |
| Vitest (`npm test` en `desktop/`)                                                                                                                | **ok**, 116 archivos y 1110 pruebas (19 s): la base de la que parte la N2                                                                                                                                                                                                                                                                                                                                                                                     |
| `./scripts/dev.sh format-check`                                                                                                                  | **ok** (23 s); árbol sin cambios                                                                                                                                                                                                                                                                                                                                                                                                                              |
| `go build -trimpath ./cmd/ad-el-pos-server` (compilación de desarrollo, como el `.pkg`)                                                          | `strings -a` encuentra `https://cloud.sicrat.com` 1 vez; `go version -m` sin línea `-tags` (la de producción la mostraría). Con `-tags adelpos_production` **no compila** (falta `llaves-production.json`, lo esperado)                                                                                                                                                                                                                                       |

Las bases `adel_pos_test_f0a_*` y `_f0b_*` se borraron al terminar (`iso.sh`).

#### 1.3 La nube local de la N1 todavía arranca

`nube.sh iniciar` (1 s): clúster 127.0.0.1:55720 y API 127.0.0.1:8720; `estado`: modo directo, host
`127.0.0.1:8720`; `curl /api/health` → `{"status":"ok","environment":"test"}`. **Estaba vacía**: `admin listar` sin
cuentas; 0 cuentas, 0 sucursales, 0 registros y 0 lotes. `nube.sh detener`: API y clúster detenidos; **8720, 8721 y
55720 libres** (comprobado otra vez al final de la fase). No hizo falta `reiniciar-base`.

### 2. Cada elemento de la §1 contra lo que ya da Go

| Elemento                                                                                   | Lo da Go                                                                                                                                                  | Cambio mínimo propuesto                                                                                                                                          |
| ------------------------------------------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| En Configuración junto a «Licencia», solo con `cloud.manage` y la capacidad                | `cloud-link-v1` en `GET version`; `cloud.manage` en los permisos de la sesión                                                                             | React: sección `cloud` y botón (N2-D1)                                                                                                                           |
| Línea de la licencia: «Incluido en el plan» / «Agregado activo hasta el …» / «No incluido» | `license.cloud` de `GET license/status` (capacidad `license-cloud-v1`) y `cloudText` de `services/license.ts` (L2-D3)                                     | React: reutilizar `cloudText`; ninguno en Go                                                                                                                     |
| Con «No incluido» se vincula igual y se explica                                            | Go vincula sin `cloud`; luego `pause.reason: cloud_inactive` y `cloud.active: false`                                                                      | React: el texto                                                                                                                                                  |
| Aviso + «Entendido»                                                                        | `notice_accepted` obligatorio                                                                                                                             | React; Go: ver la fila siguiente                                                                                                                                 |
| **Aviso auditado: quién, cuándo y versión**                                                | quién y cuándo: el actor y la hora de la fila de auditoría; **versión: falta**                                                                            | Go: `notice_version` en `cloud/link` y en los detalles de `cloud.linked`/`cloud.link_failed` (N2-D2). **Ruta y auditoría: sin revisor**                          |
| Dirección prellenada con la de la compilación                                              | `default_address` (`client.DefaultAddress`: `address_development.go` = `https://cloud.sicrat.com`; `address_production.go` = vacía), en todos los estados | ninguno                                                                                                                                                          |
| Clave normalizada al escribir; mal formada sin llamar a la nube                            | `contract.NormalizeLinkCode` + `CLOUD_LINK_CODE_INVALID` antes de la red                                                                                  | React: puerto en TS probado con `link_code_normalization` de `contracts/nube/v1/fixtures/vectors.json`                                                           |
| «Esta dirección es de otro entorno» sin gastar la clave                                    | `CLOUD_OTHER_ENVIRONMENT` (solo `/api/health`)                                                                                                            | ninguno                                                                                                                                                          |
| «Conectado a _Cuenta — Sucursal_»                                                          | `link.account_name`, `link.branch_name` (más recientes en `remote.link`)                                                                                  | ninguno                                                                                                                                                          |
| Función en la nube activa o no, y hasta cuándo                                             | `cloud` (objeto de la nube: `active`, `reason`, `until`, `grace_ends_at`; sin `source`)                                                                   | React: texto por `reason`                                                                                                                                        |
| Última sincronización                                                                      | `last_accepted_at`                                                                                                                                        | ninguno                                                                                                                                                          |
| «Subiendo historial: 45 %» / «Historial completo»                                          | `history.started`, `percent`, `complete`                                                                                                                  | ninguno                                                                                                                                                          |
| Pendientes por enviar                                                                      | `pending_batches.live + history` (y `state: sending`)                                                                                                     | ninguno (decirlo como «envíos»)                                                                                                                                  |
| «No hay conexión con ADEL POS Cloud. Los datos esperan y se enviarán solos.»               | `pause.reason` o `remote_error.code` ∈ `network`, `timeout`, `tls`                                                                                        | React: el texto de la especificación (Go dice otro)                                                                                                              |
| Aviso de hora                                                                              | `clock.warning`, `clock.message`                                                                                                                          | ninguno                                                                                                                                                          |
| Cuarentena, «Avisa a soporte»                                                              | `quarantined_records > 0`                                                                                                                                 | ninguno                                                                                                                                                          |
| **Corte de control que no cuadró (`mismatch`)**                                            | **falta**: solo la bitácora `cloud_checkpoint_mismatch` (`worker.go:439`); ni el estado propio ni `StatusView` lo guardan                                 | Go: `checkpoint` en el estado (N2-D3). **Toca el envío (trabajo y estado propio): revisor independiente**                                                        |
| Envío detenido con el `message` de la nube                                                 | `stopped` (`sequence_conflict`, `epoch_superseded`, desvinculada…) e `identity` (instalación copiada)                                                     | ninguno                                                                                                                                                          |
| (Guía 1.3) Envío retrasado                                                                 | `delayed`, `delayed_since`                                                                                                                                | React: un quinto aviso (N2-D8)                                                                                                                                   |
| «Desconectar» con confirmación                                                             | `POST cloud/unlink`                                                                                                                                       | ninguno (React; `force` en N2-D9)                                                                                                                                |
| «Empezar de nuevo el envío» en «Soporte técnico»                                           | `POST cloud/new-epoch`                                                                                                                                    | ninguno                                                                                                                                                          |
| Errores con su `message`                                                                   | `Fault.message` de Go (los de la nube, tal cual en `CLOUD_REJECTED`); `api.ts` ya usa `message` cuando `licenseErrorText` no conoce el código             | ninguno                                                                                                                                                          |
| El estado se actualiza solo sin saturar la nube                                            | la parte remota se reutiliza 30 s (N1-Y-D1)                                                                                                               | React + plazo en Rust (N2-D5, N2-D6)                                                                                                                             |
| **Fase D desde una instancia en `test_mode`**                                              | **falta**: en `test_mode` el cliente de la nube solo habla con loopback (`client.New`, `loopbackOnly`), sin excepción como `ADEL_LICENSE_ALLOW_REMOTE`    | Go: `ADEL_CLOUD_ALLOW_REMOTE=1` (N2-D4). No toca motor, trabajo, cola, firma ni registros, pero sí la guarda de red del cliente: **que lo vea el mismo revisor** |

### 3. El escritorio

- **Dónde**: `navigation/sections.ts` tiene `license` como hija de `settings` con `hiddenTile` y `capability:
'license-v1'`; se abre con el botón «Licencia» de `SettingsPage.tsx` (`PageTitle`, `button-row`) y `App.tsx`
  (`case 'license'`). La pantalla nueva sigue el mismo patrón: `ScreenID 'cloud'`, `parent: 'settings'`, `hiddenTile`,
  `capability: 'cloud-link-v1'`, `permission: 'cloud.manage'` (`screenAuthorized` ya revisa las dos), y un botón
  «Reportes en línea» entre «Licencia» y «Ver estado del sistema». La capacidad se lee con `serverHas` y el permiso con
  `can('cloud.manage')`.
- **React → Rust → Go**: `api()` → `invoke('api_request')` → `route()` de `api.rs`. Hacen falta **4 operaciones nuevas** en
  la lista cerrada: `cloud_status` (GET `cloud/status`), `cloud_link`, `cloud_unlink` y `cloud_new_epoch` (POST). **No
  hacen falta comandos ni permisos de Tauri nuevos** (`api_request` ya está en `permissions/diagnostics.toml`). **El
  plazo importa**: Rust corta a los **12 s** (`main.rs:220`) y Go da 150 s a estas rutas (el estado puede esperar 20 s a la
  nube): sin un plazo propio, un `cloud_status` lento terminaría en `CONNECTION_ERROR` y contaría para «Sin conexión»
  (`serverLink.noAnswer()`). Propuesta: `CLOUD_TIMEOUT_SECONDS = 155` para las cuatro (N2-D5).
- **Puente de Playwright**: `native-driver.ts` lee las rutas de `api.rs` con expresiones regulares (no hay que
  declararlas si conservan el formato `"op" => Some((Method::X, "ruta"))`); solo hay que copiar el plazo en `request()`
  (`route.startsWith('cloud/') ? 155`).
- **Auditoría**: `auditActions.ts` ya tiene las seis `cloud.*` (`59ba215d`). Con N2-D2 (la versión en los detalles) **no
  falta ninguna**; una acción nueva solo si se decidiera auditar el aviso aparte.
- **Actualización periódica**: `hooks/useLiveResource.ts` (intervalo, sin peticiones encimadas con `inFlight`, se salta
  con la ventana oculta y recarga con `adel-server-change`); lo usan `StatusPage` (30 s), Caja (10–60 s) y otras. Para el
  estado: 30 s más un botón «Actualizar» (N2-D6).
- **Textos**: el lugar único sería `services/cloud.ts`, como `services/license.ts` para la licencia.

### 4. Las pruebas de la Fase B

- **Vitest**: las de pantallas parecidas están en `desktop/src/pages/stageL2Cloud.test.tsx`, `stageL1License.test.tsx`
  y `stageL2Unlock.test.tsx` (mock de `@tauri-apps/api/core` con `vi.hoisted`, `rememberServerCapabilities`). Propuesta:
  `desktop/src/pages/stageN2Cloud.test.tsx` (los estados de la §3: sin vincular con la casilla, la dirección prellenada
  y vacía en producción, la clave normalizada y la mal formada sin llamar a `invoke`; vinculada al día; cargando
  historial 45 %; sin conexión; cada aviso, incluido el corte que no cuadró; función no incluida; otro entorno;
  desconectar con su confirmación; «Empezar de nuevo el envío» escondido en «Soporte técnico»; la actualización cada
  30 s con temporizadores falsos; ningún texto con «época», «lote», «flujo», «cuarentena» ni códigos en inglés) y
  `desktop/src/services/cloud.test.ts` (normalización contra los vectores del contrato, como `licenseKeyPattern.test.ts`
  lee `contracts/licencias`; el texto del aviso fijado con su versión). Rust: `cloud_routes_are_closed` en `api.rs`.
- **Playwright contra la nube local**:
  - **Licencia con `cloud`**: como `workflow-stagez-l2-cloud.spec.ts`: una terminal de control (`otherTerminal`) instala
    con `license-test issue … --cloud plan` (`control.installLicense`), cuyo estado devuelve el `license_id`; al final
    `restoreTestLicense`. La nube local confía en `fixture-a` y `fixture-b`, así que acepta esas licencias.
  - **La clave `CLD-…`**: un ayudante nuevo `desktop/e2e/cloud-flow.ts` corre `<carpeta>/nube.sh admin cuenta-crear`,
    `sucursal-crear --licencia <license_id>` y `clave-generar` con `execFileSync` (como `Nube` de
    `scripts/nube-local-e2e.py`) y saca la clave con una expresión regular. La carpeta llega por
    **`ADEL_BROWSER_CLOUD_DIR`**. La clave nunca se imprime ni sale en capturas (`mask` del campo).
  - **Puertos**: los de la nube local (API 8720, proxy 8721, clúster 55720); el Go es el compartido del arnés.
  - **Host**: el Go en `test_mode` **acepta `http://127.0.0.1:8720`** (desarrollo: `http` de loopback; `TestNormalizeBaseURL`
    lo prueba con `127.0.0.1:8710`) y la nube local publica `127.0.0.1:8720`, así que firman el mismo host; la N1 Fase F
    vinculó así. **No hace falta `localhost`** (MANUAL §4 solo aplica si se cambia el host de la nube).
  - **Sin la nube local** (`scripts/browser-tests.py` normal del propietario, Windows con `dev.mjs`): la especificación
    hace `test.skip` con «Sin la nube local (ADEL_BROWSER_CLOUD_DIR): se omite la prueba de Reportes en línea contra la
    nube». Con **`ADEL_NUBE_LOCAL=<carpeta>`**, `browser-tests.py` revisa 8720/8721/55720, la arranca (`nube.sh
iniciar`), pasa `ADEL_BROWSER_CLOUD_DIR` y al final `reiniciar-base --si` y `detener`. `browser-tests.py` usa el
    clúster real (`database.py`, 55432): **los agentes no lo corren**; se valida en el arnés aislado.
  - **Arnés aislado**: copia de `…/n1/reg-scripts/pw-iso.py` a `$SP/pw-iso.py` (árbol de la fase, `iso-n2-app`, puertos
    **8611–8615**, `--nube` que arranca y deja vacía y detenida la nube local, y quita del entorno
    `ADEL_LICENSE_ALLOW_REMOTE` y `ADEL_CLOUD_ALLOW_REMOTE`). Usa `./scripts/dev.sh build-server` (permitido).
  - **Por qué el Go compartido**: Playwright corre con `workers: 1`; vincular no cambia la operación; después de
    vincular, `Wake()` envía la carga inicial completa en el mismo ciclo (no hace falta `ADEL_TEST_CLOUD_INTERVAL`); el
    `finally` desconecta con `force` si quedó vinculado.

### 5. La Fase D (solo plan)

- **La guarda**: en `test_mode` el cliente de la nube **no puede** hablar con `https://cloud.sicrat.com`
  (`remote_not_allowed`, sin red) y no hay excepción. Opciones: (a) `ADEL_CLOUD_ALLOW_REMOTE=1` solo con `test_mode`,
  como `ADEL_LICENSE_ALLOW_REMOTE` (L1-D18; N2-D4); (b) la instancia sin `test_mode`, pero entonces `native-driver.ts`
  se niega a mostrar la pantalla (`requireTestServer`) y se pierde la guarda de la base `adel_pos_test_*`. Se propone (a).
- **La instancia** (como la Fase F de la L2): copia adaptada de `~/.adel-pos-dev/instancias-l2/herramientas/levantar.sh`
  y `g.py` a `$SP/d/` (lectura de los códigos dentro del proceso, salida redactada; `scan.py` para buscarlos), identidad
  nueva, base `adel_pos_test_d_*` en 55499, puertos **8411/8412**, `test_mode`, `license_server_url
https://licensing.sicrat.com`, `ADEL_LICENSE_ALLOW_REMOTE=1`, `ADEL_CLOUD_ALLOW_REMOTE=1` y
  `ADEL_TEST_CLOUD_INTERVAL=5s`. **Hace falta una orden `reiniciar`** que conserve la base: `down` de la L2 la borra. La
  Mensual quedó liberada al cerrar la L2, así que se puede activar en la instancia nueva.
- **La pantalla**: Playwright con `native-driver.ts` contra la instancia (`ADEL_BROWSER_SERVER_URL`,
  `ADEL_BROWSER_PROVISIONING`), con una especificación solo de la fase, sin commit. `installDriver({ license: false,
catalog: false })` configura la base nueva; las corridas siguientes pasan `terminal` desde `terminal-aceptacion.json`
  (si no, «La aceptación debe comenzar con una base sin configurar»). `tauri dev` no sirve: usaría la configuración y el
  Keychain reales. Capturas en tema claro y con el campo de la clave enmascarado.
- **Los datos sintéticos**: los ayudantes de `scripts/nube-local-e2e.py` (lo que usó la Fase F de la N1): `Restaurante`
  (`seed`, `open_shift`, `account` de mesa y para llevar, `join`, `pay` con efectivo y débito, `cancel_units`,
  `reduce`, `cancel_account` —los tres caminos—, `partial_cut`, `close_shift`) e `import_package`, cargados con `runpy`
  sobre un adaptador HTTP de la instancia. El historial: `ADEL_TEST_MODE=1 ad-el-pos-server legacy-synthetic --output …`
  (tamaño fijo, ~32 KB, ~2000 registros; la frase por la entrada estándar).
- **El orden** (N2-D11): la importación exige una instalación limpia (`LEGACY_INSTALLATION_NOT_CLEAN`) y el historial
  sintético cabe en 1–2 lotes, así que «reiniciar a media carga inicial» sería una carrera. Propuesta: importar el
  historial y hacer un día grande (unas 1500 cuentas, ~11 000 registros) **antes de vincular**, para que la carga inicial
  tenga varios lotes; después de vincular, operación en vivo con las tres cancelaciones y el corte. Alternativa sin
  reordenar: «Empezar de nuevo el envío» después del día, que reenvía todo (pero deja la alerta `data_restored`).
- **Reiniciar a media carga**: un vigilante lee la base de la instancia (`app.cloud_state.history_sent_records > 0` y
  `history_completed_at IS NULL`, cada 50–100 ms), manda SIGTERM, espera y vuelve a arrancar `serve` con la misma base.
  «Sin perder ni duplicar»: secuencias seguidas en `cloud_batch_accepted` (un `duplicate: true` está permitido), los
  conteos por tipo de la instancia (`pos_ids`/`record_types` del guion de la N1) contra `admin registros` del
  propietario, sin `cloud_batch_records_rejected` ni `cloud_checkpoint_mismatch` en la bitácora y el corte `match`
  (con N2-D3, en el estado).

### 6. La Fase E

- **Versión 0.21.0**: `config/product.json` y `./scripts/dev.sh sync` (escribe `backend/internal/product/metadata.json`,
  `desktop/src/generated/product.json`, `desktop/package.json`, `desktop/src-tauri/tauri.conf.json` y `Cargo.toml`), y a
  mano `desktop/package-lock.json` (2 lugares) y `desktop/src-tauri/Cargo.lock` **solo en `ad-el-pos-desktop` (línea 6)**:
  la otra `0.20.0` del archivo (línea 1897) es la dependencia `muda` y no se toca. `node scripts/sync-metadata.mjs
--check`.
- **El `.pkg`**: `./scripts/dev.sh build-macos-pkg` sobre una copia `git archive` (como la L2). Comprobar con
  `pkgutil --expand-full`: ningún `*.pem`, `*.key`, `*.lic`, `*.licreq`, `*.unlock`, `*.adelmig`, `vectors.json`,
  carpeta `identity`, `license-test`, `cloud-link.json` ni archivo de prueba; `scan.py` de la L2 (autorizado en ese
  encargo) sin los códigos; ninguna `CLD-XXXX-XXXX-XXXX`. **La dirección de desarrollo**: el servidor de
  `Contents/MacOS/ad-el-pos-server` contiene `https://cloud.sicrat.com` (`strings -a`) y `go version -m` no muestra
  `-tags=adelpos_production` (así se ve hoy una compilación de desarrollo; ver 1.2).
- Si entra la 0034 (N2-D3), el `.pkg` aplica 0033 y 0034.

### 7. Contradicciones y preguntas

- **Aviso (para el propietario, P1)**: el texto de la especificación dice «Solo tú y los usuarios que des de alta en ADEL
  POS Cloud pueden verlos» y lista ventas, cobros, cortes, cancelaciones, inventario, datos del cliente e indicaciones;
  la guía 1.4 dice «el dueño del negocio, y el personal que administra el servicio», y agrega el historial del sistema
  anterior, el catálogo, los nombres de usuario de los empleados, los textos libres del personal y «nunca contraseñas
  ni PIN». La redacción final es del propietario (guía 1.4): **¿se usa tal cual o se agrega el personal de soporte y lo
  que falta?** Cambia el texto y su versión. Mientras no conteste, tal cual.
- **El orden de la §4.1 (P2, coordinador o propietario)**: N2-D11 cambia el orden de los pasos 3 y 4 para que el
  reinicio caiga de verdad a media carga.
- **«Sin revisor independiente»** (§0) contra N2-D3 y N2-D4: la especificación misma pide revisor si se toca el envío.
- «Cargando historial» (guía 1.3) contra «Subiendo historial» (especificación): se usa el de la especificación.
- El «envío retrasado» de la guía 1.3 no está en los cuatro avisos de la especificación, que pide «lo de la guía §1.3»:
  se agrega (N2-D8).
- La especificación (§5) dice que el `.pkg` «aplica la 0033»; con N2-D3 aplicaría también la 0034.
- `records.excluded_columns_dropped` y el `match` del corte no se guardan: la Fase D los comprobaría por la bitácora
  (solo escribe cuando hay algo mal). Con N2-D3, la línea `cloud_batch_accepted` los escribiría siempre.

### 8. Decisiones propuestas

- **N2-D1 · La pantalla**: `ScreenID 'cloud'`, «Reportes en línea», hija de `settings`, `hiddenTile`, `capability:
'cloud-link-v1'`, `permission: 'cloud.manage'`; botón junto a «Licencia». Motivo: el patrón de la L1 y la §1.1.
- **N2-D2 · El aviso auditado**: `notice_version` **obligatorio** en `POST cloud/link` (`^[A-Za-z0-9._-]{1,32}$`; sin él,
  `CLOUD_NOTICE_REQUIRED`), en los detalles de `cloud.linked` y `cloud.link_failed`; quién y cuándo son el actor y la
  hora de la fila. Sin acción nueva y con la misma capacidad `cloud-link-v1` (la 0.20.0 nunca se instaló: no hay
  clientes viejos). El texto y su versión (`'1'`) viven en `services/cloud.ts`, con una prueba que fija el par. Motivo:
  §1.2; la nube no guarda la aceptación (guía 1.4). Ruta y auditoría: **sin revisor**.
- **N2-D3 · El corte de control en el estado**: campo nuevo `checkpoint: {result: 'match'|'mismatch', at, id} | null`,
  el último corte comparado (`not_compared` no lo cambia), guardado en `app.cloud_state` (migración **0034**, solo
  agrega tres columnas; esquema 34), escrito por el trabajo con el 200 del lote (`sendBatch`/`logBatchResult`) y
  guardado por `store.Save` al final del ciclo. Desconectar y vincular lo limpian (estado propio nuevo); un `match`
  posterior lo reemplaza. De paso, `cloud_batch_accepted` escribe siempre `quarantined` y `excluded_columns_dropped`.
  Motivo: la §1.3 pide el aviso y hoy solo está en la bitácora; en memoria se perdería con cada reinicio. **Toca el
  envío: revisor independiente.** Alternativa sin migración: en memoria.
- **N2-D4 · `ADEL_CLOUD_ALLOW_REMOTE=1`**: solo con `test_mode`, con el aviso `cloud_remote_allowed_in_test_mode` en la
  bitácora (`cmd/ad-el-pos-server/cloud.go` → `cloudsync.Options.AllowRemote` → `client.Options.AllowRemote`, que quita
  la comprobación de `New` y el `loopbackOnly` del marcador). Prueba de que sin la variable sigue igual
  (`TestClientLoopbackGuard`). Los arneses y `nube-local-e2e.py` la quitan del entorno. Motivo: la Fase D con la
  pantalla y `test_mode`. Lo revisa el mismo revisor (es la guarda de red de las pruebas).
- **N2-D5 · Rust**: las 4 operaciones en la lista cerrada y `CLOUD_TIMEOUT_SECONDS = 155` para las cuatro
  (`cloud_online`, como `license_online`), con su prueba; el puente, 155 s para `cloud/`. Motivo: el plazo de 150 s de
  Go y los 12 s por omisión de Rust.
- **N2-D6 · Actualización**: `useLiveResource('cloud_status', { interval: 30000 })` más «Actualizar». Motivo: N1-Y-D1;
  lo local siempre es del momento, así que el botón muestra enseguida el avance del historial.
- **N2-D7 · Textos**: todos en `services/cloud.ts`; los rechazos con el `message` de Go; «Subiendo historial: N %»;
  «No hay conexión…» por `pause.reason`/`remote_error.code` ∈ `network`, `timeout`, `tls`; la función en la nube por
  `reason` (`active`, `grace`, `expired`, `license_expired`, `license_revoked`, `not_in_features`, `without_terms`,
  `malformed_terms`, `license_missing`) con las fechas de `licenseDate`; los pendientes como «envíos».
- **N2-D8 · Avisos de la guía**: además de los cuatro, `identity` (dentro de «envío detenido») y `delayed`.
- **N2-D9 · Desconectar sin respuesta de la nube**: si `cloud/unlink` responde `CLOUD_UNREACHABLE`, `CLOUD_UNAVAILABLE`
  o `CLOUD_BUSY`, se ofrece «Desconectar solo en esta computadora» (`force: true`) con una segunda confirmación que
  explica que en ADEL POS Cloud seguirá apareciendo conectada. Motivo: si no, un dueño sin nube no puede desconectar.
- **N2-D10 · Playwright**: `desktop/e2e/workflow-stagez-n2-cloud.spec.ts` (después de las de la L2, antes de
  `workflow-zz-test-data`) en el Go compartido, con `ADEL_BROWSER_CLOUD_DIR` (sin ella, `test.skip`) y dirección
  `http://127.0.0.1:8720`; `browser-tests.py` con `ADEL_NUBE_LOCAL`. Motivo: §3 y lo de la sección 4.
- **N2-D11 · Orden de la Fase D**: historial y día grande antes de vincular; en vivo después (sección 5). Pendiente de
  confirmar (P2).
- **N2-D12 · Fase E**: los 8 archivos de la versión (con `Cargo.lock` solo en `ad-el-pos-desktop`) y las
  comprobaciones del `.pkg` de la sección 6.

### 9. Plan por fase y reparto (máximo 2 agentes a la vez)

El contrato entre A1 y A2 queda fijado aquí: `StatusView` (1.1) más `checkpoint` (N2-D3), y el cuerpo de `cloud/link`
con `notice_version` (N2-D2).

**Ola 1 (en paralelo, sin archivos en común)**

- **A1 · Go + Rust + puente** (`etapa-n2-a1`):
  - Ruta y auditoría (sin revisor): `backend/internal/administration/cloud.go`, `cloud_acceptance_test.go`;
    `scripts/nube-local-e2e.py` (`notice_version` en sus 4 llamadas a `cloud/link`; quitar `ADEL_CLOUD_ALLOW_REMOTE`).
  - Envío (con revisor): `backend/migrations/0034_*.sql` (nueva), `backend/internal/cloudsync/store.go`, `worker.go`,
    `view.go` y sus pruebas (`worker_test.go`, `store_integration_test.go`, `operations_test.go`), la prueba de
    actualización 33 → 34 en `internal/database`, `config/product.json` (`schema_version` 34) y `./scripts/dev.sh sync`
    (solo A1 lo corre).
  - Guarda (con revisor): `backend/internal/cloudsync/client/client.go` (+ prueba), `cloudsync/service.go`,
    `backend/cmd/ad-el-pos-server/cloud.go` (+ `cloud_test.go`).
  - Rust: `desktop/src-tauri/src/api.rs`. Puente: `desktop/e2e/native-driver.ts` (plazo).
  - Documentos de lo que cambia: `docs/API_V1.md` (`notice_version`, `checkpoint`), `docs/nube/ENVIO.md` (§8–§11).
  - Pruebas: `gofmt`, `go vet`, Windows, unitarias, `iso.sh` de `administration`, `cloudsync`, `cloudsync/engine` y
    `database`; `cargo test --locked`, `cargo fmt --check`.
- **A2 · React + Vitest** (`etapa-n2-a2`): `desktop/src/services/cloud.ts` (nuevo) y `cloud.test.ts` (nuevo);
  `desktop/src/pages/cloud/CloudPage.tsx` (nuevo; puede partirse en `CloudLinkForm.tsx` y `CloudStatusPanel.tsx`);
  `desktop/src/pages/stageN2Cloud.test.tsx` (nuevo); `desktop/src/navigation/sections.ts`, `App.tsx`,
  `pages/SettingsPage.tsx`, `services/api.ts` (`Operation`), `components/Icon.tsx` (un ícono `cloud`, opcional),
  `styles.css` si hace falta, y `navigation/navigation.test.tsx` si cambia. Sin `invoke` real: todo simulado. No corre
  `dev.sh sync`.

**Ola 2** (con A1 y A2 fusionadas en `etapa-n2`):

- **Revisor independiente** de N2-D3 y N2-D4 (solo lectura y pruebas).
- **B · Playwright** (`etapa-n2-b`): `desktop/e2e/workflow-stagez-n2-cloud.spec.ts` y `desktop/e2e/cloud-flow.ts`
  (nuevos), `scripts/browser-tests.py` (`ADEL_NUBE_LOCAL`); `$SP/pw-iso.py` fuera del repositorio. Corre la
  especificación sola en Chromium y WebKit contra la nube local, `nube-local-e2e.py --escenarios vincular,desvincular`,
  Vitest completo y `cargo test`. Deja la nube local detenida y vacía.

**Ola 3**: las correcciones del revisor (A1 o quien diga el coordinador) y **C · la guía**: `docs/REPORTES_EN_LINEA.md`
(nuevo), `CLAUDE.md` (§6, §11–12 «Reportes en línea en la interfaz (etapa N2)», reglas permanentes, §13–14, §19),
`docs/API_V1.md` y `docs/nube/ENVIO.md` (§14).

**D · cloud.sicrat.com** (un agente con el coordinador y el propietario). Puede empezar antes de la Ola 3 lo que no
necesita la N2: la instancia, activar la Mensual, la parada del propietario para agregar `cloud` y darle el
`license_id`; **la clave se pide hasta tener fusionados A1 (con la revisión) y A2**, porque dura 24 horas.

**E · regresión, versión y `.pkg`**: completa una sola vez (con la nube local en el arnés y `reports/operational`
fuera de 00:00–05:00), 0.21.0, `.pkg` con su parada, fusión y push.

### 10. No comprobado

- Rust (`cargo test`) y Playwright: no se corrieron en esta fase (no cambió nada que les toque).
- `scripts/browser-tests.py` y `scripts/windows/dev.mjs`: solo se leyeron (el primero usa el clúster real).
- Que la carga inicial del Go compartido de Playwright termine en el mismo ciclo después de vincular: se dedujo del
  código (`Wake()` y los lotes pendientes sin espera) y de la N1, no se corrió aquí.
- La duración de la ventana entre lotes de la carga inicial contra `cloud.sicrat.com` (para N2-D11).
- La compilación de producción: no compila sin `llaves-production.json` (lo esperado; no se fue más allá).

---

## Fase A1 · Go, Rust y puente (10/12/2026)

Árbol `$SP/wt-a1`, rama `etapa-n2-a1` desde `etapa-n2` `bac8aa75`; último commit `81f88580`. Sin datos reales ni
secretos; no se abrió `~/.adel-pos-dev/licencias-prueba.txt`; ningún servidor real (`cloud.sicrat.com`,
`licensing.sicrat.com`), ni 55432, 8181, 8443 ni 55710. Pruebas de integración en el clúster aislado 55499 (`iso.sh`);
la nube local de la N1 solo para `nube-local-e2e.py`, y quedó vacía y detenida.

### Qué se hizo (commits y archivos)

| Commit     | Qué                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| ---------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `51e8a29c` | **N2-D2 · el aviso auditado.** `administration/cloud.go`: `notice_version` obligatorio en `POST cloud/link` (`^[A-Za-z0-9._-]{1,32}$`; sin él, vacío o mal formado, el mismo 400 `CLOUD_NOTICE_REQUIRED`), guardado en los detalles de `cloud.linked` y `cloud.link_failed`. `cloud_acceptance_test.go` (7 casos del aviso, la versión y el actor en la auditoría). `scripts/nube-local-e2e.py`: `NOTICE_VERSION = "1"` en sus 4 llamadas y quita `ADEL_CLOUD_ALLOW_REMOTE` del entorno                                                                                                                                                                                 |
| `7f25d297` | **N2-D4 · `ADEL_CLOUD_ALLOW_REMOTE=1`.** `client/client.go` (`Options.AllowRemote`, `loopbackGuard`), `client/errors.go` (comentario), `cloudsync/service.go` (`Options.AllowRemote` → `clientFor`), `cmd/ad-el-pos-server/cloud.go` (`cloudRemoteAllowed`, aviso `cloud_remote_allowed_in_test_mode`), `cloudtest` (`Options.AnyAddress`, `AnyAddressURL`), pruebas en `client_test.go`, `operations_test.go` y `cmd/…/cloud_test.go`; `scripts/browser-tests.py` y `scripts/windows/dev.mjs` quitan las dos variables (licencia y nube) del entorno                                                                                                                   |
| `c5c6fbd7` | **N2-D3 · el corte comparado en el estado.** `backend/migrations/0034_nube_pantalla.sql` (sección «Fase A», solo agrega 3 columnas a `app.cloud_state`), `config/product.json` `schema_version` 34 y `./scripts/dev.sh sync` (`backend/internal/product/metadata.json`, `desktop/src/generated/product.json`), `store.go`, `worker.go` (`noteCheckpoints`; `cloud_batch_accepted` con `quarantined` y `excluded_columns_dropped`), `view.go` (`checkpoint`), `cloudtest` (`SetCheckpoints`, `AnswerCheckpoints`), pruebas `checkpoint_state_test.go` (nuevo), `store_integration_test.go`, `realengine_integration_test.go`, `database/stagen2_upgrade_test.go` (nuevo) |
| `07c27a4a` | `cloud_acceptance_test.go`: `checkpoint` presente y `null` en `GET cloud/status` (sin vincular y al día sin cortes comparados)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| `26939591` | **N2-D5 · Rust y puente.** `desktop/src-tauri/src/api.rs`: `cloud_status` (GET), `cloud_link`, `cloud_unlink`, `cloud_new_epoch` (POST) en la lista cerrada, `CLOUD_TIMEOUT_SECONDS = 155` con `cloud_online()`, prueba `cloud_routes_are_closed`. `desktop/e2e/native-driver.ts`: 155 s para `cloud/`                                                                                                                                                                                                                                                                                                                                                                  |
| `2d798f0d` | `docs/API_V1.md` (`notice_version`, `checkpoint`, la capacidad) y `docs/nube/ENVIO.md` (§1 la 0034, §7 el resultado del corte, §8 `cloud_batch_accepted` y `ADEL_CLOUD_ALLOW_REMOTE`, §11 las pruebas)                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `d16b90e7` | `scripts/nube-local-e2e.py`: «vincular» comprueba la versión del aviso en la auditoría, el corte en `match` en `GET cloud/status` y `quarantined`/`excluded_columns_dropped` en 0 en cada `cloud_batch_accepted`; «desvincular» abre el turno si nadie lo abrió (para correr `vincular,desvincular` solos)                                                                                                                                                                                                                                                                                                                                                              |
| `81f88580` | **Corrección pedida por el coordinador** (vista del estado, no el envío): `view.go`, `supportMessage` ya no agrega «Contacta a soporte.» si el `message` de la nube ya termina así (sin contar espacios finales), como los del contrato para `sequence_conflict`, `batch_id_conflict` y `epoch_superseded` (`contracts/nube/v1/openapi.yaml`). Prueba `stopmessage_test.go` (nuevo) y una línea en `API_V1.md`                                                                                                                                                                                                                                                          |

**El contrato con A2** (sin cambios respecto del plan): `GET cloud/status` trae `checkpoint: {result: "match" |
"mismatch", at, id} | null` (`at` con el formato de instante del resto del estado); `POST cloud/link` exige
`{…, notice_accepted: true, notice_version: "1"}`. Las operaciones de Rust se llaman `cloud_status`, `cloud_link`,
`cloud_unlink` y `cloud_new_epoch`.

### Decisiones

- **N2-A1-D1 · Las columnas se llaman `compared_checkpoint_id` (uuid), `compared_checkpoint_result` (`match` |
  `mismatch`) y `compared_checkpoint_at`**, con un `CHECK` de «las tres o ninguna». Motivo: `last_checkpoint_at` ya
  existe (la hora del último corte **armado**, del motor) y `TestStageN1Upgrade` exige que las columnas `last_*` de
  `cloud_state` sean exactamente cuatro; «comparado» dice lo que es.
- **N2-A1-D2 · `at` es la hora en que llegó el resultado** (el reloj del servicio al recibir el `200`), no `taken_at`
  del corte (que habría que leer del cuerpo del lote). El mismo corte con el mismo resultado (un lote repetido: la nube
  devuelve lo ya comparado) **conserva su hora**.
- **N2-A1-D3 · De la lista `checkpoints` de un lote, el último `match`/`mismatch` en su orden**; `not_compared` se
  ignora. Un `id` que no es un UUID en minúsculas (`contract.IsUUID`) o un resultado desconocido **no se guardan** y
  quedan en la bitácora (`cloud_checkpoint_id_invalid`, `cloud_checkpoint_result_unknown`). Motivo: una respuesta fuera
  del contrato nunca debe hacer fallar el `CHECK` del `UPDATE` y perder el resto del estado del ciclo.
- **N2-A1-D4 · Vincular (también `recoverLink`) y desconectar vacían el corte; la época nueva no** (ni la de soporte ni
  la automática). Motivo: el encargo; y un `mismatch` no se esconde hasta que el corte posterior a la carga inicial de
  la época nueva diga otro resultado.
- **N2-A1-D5 · `ADEL_CLOUD_ALLOW_REMOTE` solo con `test_mode` y el valor exacto `"1"`**; con él, un `Warn`
  `cloud_remote_allowed_in_test_mode` al arrancar; sin `test_mode` no hace nada ni se registra (como la de la
  licencia). Quita las dos guardas del cliente (la dirección en `New` y `loopbackOnly` en la conexión); `https`
  verificado, sin proxy ni redirecciones siguen igual (y `http` fuera de loopback sigue sin aceptarse).
- **N2-A1-D6 · La guarda se prueba sin ningún servidor real** con `https://0.0.0.0:<puerto>`: para la guarda no es
  loopback, pero en macOS y Linux llega a la nube simulada (que con `AnyAddress` sirve con un certificado propio válido
  para 0.0.0.0) sin salir de la computadora. Si el sistema no conecta 0.0.0.0 con loopback (Windows), esas pruebas se
  omiten; nunca se intenta otra dirección.
- **N2-A1-D7 · `notice_version` mal formado o ausente responde el mismo `CLOUD_NOTICE_REQUIRED`** (sin código nuevo:
  la pantalla siempre lo manda); de otro tipo (número), `VALIDATION_ERROR` por la decodificación estricta. Va en los
  detalles de `cloud.link_failed` solo en los fallos después de confirmar (los de la red), como hoy: los rechazos previos
  (clave o dirección mal formadas) no se auditan como `cloud.link_failed`, igual que en la N1.
- **N2-A1-D8 · Los tres arneses quitan las dos variables** (`ADEL_LICENSE_ALLOW_REMOTE` y `ADEL_CLOUD_ALLOW_REMOTE`):
  `nube-local-e2e.py`, `browser-tests.py` (servidores y Playwright, que hereda a los servidores que arrancan las
  especificaciones) y también `scripts/windows/dev.mjs` (`withoutRemoteExceptions`). Antes `browser-tests.py` no
  quitaba la de la licencia.
- **N2-A1-D9 · Rust: `cloud_online()` aparte de `license_online()`**; las cuatro rutas son fijas (un identificador no
  cambia la ruta) y sin parámetros de consulta.
- **N2-A1-D10 · «Contacta a soporte.» una sola vez** (corrección del coordinador): se compara el sufijo exacto
  `MessageContactSupport` después de quitar los espacios finales; un texto sin el punto final no cuenta como el del
  contrato y se completa.

### Pruebas (resultado real)

| Prueba                                                                                                                                                                                                        | Resultado                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `gofmt -l backend`, `go vet ./...`, `go vet -tags=integration` (cloudsync/…, administration, database, cmd), `GOOS=windows GOARCH=amd64 go build ./...` y `go vet -tags=integration` de los mismos en Windows | **ok** (sin archivos sin formato)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| `go test -race -count=1` de `cloudsync/...`, `cmd/ad-el-pos-server`, `administration`, `httpapi`, `apicontract`, `database`, `licensing`                                                                      | **ok**, los 11 paquetes con pruebas                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| `iso.sh … ./internal/administration -run Cloud`                                                                                                                                                               | **ok**, 7 de 7 (25 s), después de N2-D2 y otra vez después de N2-D3                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| `iso.sh … ./internal/database` (paquete completo)                                                                                                                                                             | **ok**, 32 PASS (30 s), entre ellas `TestStageN1Upgrade` y `TestStageN2Upgrade` (de 33 a 34)                                                                                                                                                                                                                                                                                                                                                                                                                             |
| `iso.sh … ./internal/cloudsync`                                                                                                                                                                               | **ok**, 39 PASS (24 s; última corrida, con las nuevas `TestCheckpointResultInTheState`, `TestLinkClearsTheCheckpoint`, `TestCheckpointInTheDatabase`, `TestAllowRemoteReachesTheClient`, `TestSupportMessageNeverRepeatsTheSuffix`, `TestStoppedMessageWithTheContractText`)                                                                                                                                                                                                                                             |
| `iso.sh` de `cloudsync/engine`, `records`, `contract` y `client` (uno por invocación)                                                                                                                         | **ok**: engine 19 PASS + 1 SKIP (`TestLongPauseBoundedMemory`, la medición opcional) en 54 s; records 5; contract 27; client 7 (con `TestClientAllowRemote`)                                                                                                                                                                                                                                                                                                                                                             |
| `cargo test --locked` (`CARGO_TARGET_DIR=$SP/cache/target-a1`) y `cargo fmt --check`                                                                                                                          | **ok**: 125 pasaron, 4 ignoradas (con `cloud_routes_are_closed`)                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| `npx tsc --noEmit` en `desktop/` (incluye `e2e/`)                                                                                                                                                             | **ok**                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| Las expresiones de `native-driver.ts` sobre `api.rs` (guion fuera del repositorio)                                                                                                                            | leen las 4 rutas nuevas (`GET cloud/status`, `POST cloud/link`, `POST cloud/unlink`, `POST cloud/new-epoch`) sin declararlas; 202 rutas en total                                                                                                                                                                                                                                                                                                                                                                         |
| `npm test` (Vitest) en el árbol de A1 (solo cambió `src/generated/product.json`)                                                                                                                              | **ok**, 116 archivos y 1110 pruebas                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| `nube-local-e2e.py --escenarios vincular,desvincular` contra la nube local (binarios de este árbol en `$SP/tmp-a1/`, clúster 55499)                                                                           | 1.ª corrida: «vincular» bien, «desvincular» falló con `409 SHIFT_REQUIRED` (dependía del turno de «dia»; se corrigió en `d16b90e7`). 2.ª: **«PRUEBA CONTRA LA NUBE LOCAL: TODO BIEN»**: la versión del aviso auditada, carga inicial de 65 registros, el corte posterior en **`match`** en el estado, 3 lotes aceptados con cuarentena y columnas descartadas en 0, y desvincular desde la nube. La nube quedó vacía (`reiniciar-base --si`, «Todavía no hay cuentas») y detenida; 8720, 8721, 55720, 8730 y 8739 libres |
| `./scripts/dev.sh format` y `format-check`                                                                                                                                                                    | **ok** (prettier solo reacomodó los dos documentos)                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |

Registros en `$SP/logs-a1/`.

### No comprobado

- `scripts/browser-tests.py` y `scripts/windows/dev.mjs` no se corrieron (el primero usa el clúster real; el segundo es
  de Windows): solo `ast.parse` y `node --check`.
- Las pruebas de `AllowRemote` en Windows (se omiten allí por diseño) y el arranque real con `ADEL_CLOUD_ALLOW_REMOTE=1`
  contra `cloud.sicrat.com` (es de la Fase D).
- Un `mismatch` de una nube real: la nube local solo dio `match`; el `mismatch` se probó con la nube simulada (y en la
  base con `TestCheckpointInTheDatabase`).
- Playwright: no se corrió (no hay pantalla todavía; la Fase B).

### Para el revisor (N2-D3 y N2-D4)

**Lo que toca el envío (N2-D3):**

| Archivo                                                                              | Función / lugar                                        | Qué cambió y por qué                                                                                                                                                                                                                                                                                              |
| ------------------------------------------------------------------------------------ | ------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `backend/migrations/0034_nube_pantalla.sql`                                          | sección «Fase A»                                       | `ALTER TABLE app.cloud_state ADD COLUMN compared_checkpoint_id uuid, … _result text CHECK (IN ('match','mismatch')), … _at timestamptz` + `CHECK` «las tres o ninguna» y un `COMMENT`. Solo agrega columnas anulables sin valor por omisión (sin reescribir la tabla); ninguna fila cambia (`TestStageN2Upgrade`) |
| `backend/internal/cloudsync/store.go`                                                | `syncState`, `pgStore.Load`, `pgStore.Save`            | Tres campos nuevos (`CheckpointID`, `CheckpointResult`, `CheckpointAt`) leídos y escritos en el **mismo** `UPDATE` de siempre (mismos `lock_timeout` 5 s, transacción corta del pool propio, sin candado consultivo, sin tocar otra tabla). `compared_checkpoint_id=NULLIF($18,'')::uuid`                         |
| `backend/internal/cloudsync/worker.go`                                               | `sendBatch` → `noteCheckpoints` (nueva)                | Después de `Engine.Accepted` y de `logBatchResult`, solo cambia `run.state` (memoria del ciclo) y `run.dirty`; se guarda con el `store.Save` diferido del final del ciclo, como lo demás. No llama a la red, al motor ni a la base. Reglas en N2-A1-D2 y D3                                                       |
| `backend/internal/cloudsync/worker.go`                                               | `logBatchResult`                                       | `cloud_batch_accepted` lleva siempre `quarantined` y `excluded_columns_dropped` (solo bitácora)                                                                                                                                                                                                                   |
| `backend/internal/cloudsync/view.go`                                                 | `StatusView.Checkpoint`, `CheckpointView`, `fillLocal` | Expone lo guardado (solo con vinculación); no escribe nada                                                                                                                                                                                                                                                        |
| `backend/internal/cloudsync/view.go`                                                 | `supportMessage`                                       | (Corrección del coordinador, solo vista) no repite «Contacta a soporte.»                                                                                                                                                                                                                                          |
| `operations.go` (sin cambios)                                                        | `adoptLink`, `Unlink`, `NewEpoch`                      | Ya guardaban `syncState{…}` nuevo (vincular, recuperar) / `syncState{}` (desconectar) / el `stored` leído (época nueva): por eso vincular y desconectar vacían el corte y la época nueva lo conserva, sin código nuevo                                                                                            |
| `config/product.json`, `product/metadata.json`, `desktop/src/generated/product.json` | `schema_version` 34                                    | `./scripts/dev.sh sync`. `pos_schema_version` de los lotes pasa a 34 (informativo, contrato 8.2)                                                                                                                                                                                                                  |

**La guarda de red (N2-D4):**

| Archivo                                       | Función                                                        | Qué cambió                                                                                                                                                       |
| --------------------------------------------- | -------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `backend/internal/cloudsync/client/client.go` | `Options.AllowRemote`, `loopbackGuard`, `New`, `newHTTPClient` | `loopbackGuard = TestMode && !AllowRemote` decide las dos guardas (la dirección en `New` y `dialer.Control = loopbackOnly`). Sin `AllowRemote`, idéntico a la N1 |
| `backend/internal/cloudsync/service.go`       | `Options.AllowRemote`, `clientFor`                             | Lo pasa al cliente (el único lugar que crea clientes de la nube)                                                                                                 |
| `backend/cmd/ad-el-pos-server/cloud.go`       | `newCloudSync`, `cloudRemoteAllowed`                           | `AllowRemote = testMode && os.Getenv("ADEL_CLOUD_ALLOW_REMOTE") == "1"`, con el `Warn` al arrancar                                                               |
| `cloudtest/cloudtest.go` (solo pruebas)       | `AnyAddress`, `SetCheckpoints`                                 | La nube simulada por 0.0.0.0 y los resultados de los cortes que decide la prueba                                                                                 |

**Riesgos que veo:**

1. Un `Save` con el corte incompleto violaría el `CHECK` y se perdería **todo** el estado de ese ciclo (queda
   `cloud_sync_state_not_saved` en la bitácora). Hoy los tres campos solo se escriben juntos (`noteCheckpoints`) o se
   vacían juntos (`syncState{}`); `TestPostgresStoreAndLock` comprueba que un `Save` roto no cambia nada.
2. La hora del corte (`at`) es la del reloj del punto de venta al recibir el `200`; si la hora de la computadora está
   mal, también lo estará esa hora (igual que `last_contact_at`).
3. Un lote repetido de un corte **anterior** con otro resultado podría regresar el estado a ese resultado; no debería
   pasar porque la cola manda siempre el pendiente más antiguo de cada flujo y los cortes comparables van solo por
   `live`.
4. `ADEL_CLOUD_ALLOW_REMOTE` en una compilación de **producción** con `test_mode` también quitaría la guarda; sin
   `test_mode` no hay guarda, así que no la hace más permisiva que sin `test_mode` (y `test_mode` exige una base
   `adel_pos_test_*`).
5. Las pruebas por `0.0.0.0` dependen de que el sistema lleve esa dirección a loopback (macOS y Linux sí; si no, se
   omiten y la guarda queda probada solo por la negativa de `TestClientLoopbackGuard`).

### Para el coordinador y las otras fases

- **A2**: `desktop/src/generated/product.json` cambió a `schema_version: 34` (lo escribe `dev.sh sync`): no lo edites; al
  fusionar, toma el de A1. El contrato de `checkpoint` y de `notice_version` quedó como en el plan.
- **B**: `nube-local-e2e.py --escenarios vincular,desvincular` ya corre solo (abre el turno) y comprueba el `match`;
  `browser-tests.py` ahora quita las dos variables `*_ALLOW_REMOTE` del entorno (cambio de pocas líneas en
  `start_server` y antes de `npm run test:browser`: posible conflicto menor con `ADEL_NUBE_LOCAL`).
- **C**: `CLAUDE.md` no se tocó: falta mencionar la 0034 (esquema 34), `notice_version`, `checkpoint`,
  `ADEL_CLOUD_ALLOW_REMOTE` (reglas de `test_mode`) y el plazo de 155 s de Rust.
- **D**: con `test_mode`, arrancar la instancia con `ADEL_CLOUD_ALLOW_REMOTE=1` y buscar `cloud_remote_allowed_in_test_mode`
  en la bitácora; `cloud_batch_accepted` ya trae `quarantined` y `excluded_columns_dropped`, y `GET cloud/status` el
  `checkpoint`.
- **E**: el `.pkg` aplicará 0033 y 0034.

---

## Fase A2 · La pantalla «Reportes en línea» (React + Vitest) (10/12/2026)

Árbol `$SP/wt-a2`, rama `etapa-n2-a2` desde `etapa-n2` `bac8aa75`; último commit `f38e3939`. Solo `desktop/src`: sin
`backend/`, `desktop/src-tauri/`, `desktop/e2e/`, `scripts/`, `config/` ni `docs/`; sin `dev.sh sync`. Todo con
`invoke` simulado: ninguna llamada a Go, a la nube local ni a `cloud.sicrat.com`. Sin datos reales ni secretos.

### Qué se hizo

- **`desktop/src/services/cloud.ts`** (nuevo): la capacidad `cloud-link-v1`, el permiso `cloud.manage`, el intervalo
  de 30 s, el **aviso tal cual la §1.2 con su versión `"1"`** (`cloudNoticeLead` en negritas + `cloudNoticeRest`), la
  clave (`normalizeLinkCode`, puerto exacto de `contract.NormalizeLinkCode`; `formatLinkCode` para el campo;
  `linkCodeProblem`), los tipos de `GET cloud/status` (sección 1.1 de la Fase 0 más `checkpoint`), **todos los textos**
  (`cloudTexts` y las funciones `cloudFunctionText`, `cloudSummary`, `cloudNotices`, `historyText`, `pendingText`,
  `lastSyncText`, `cloudLinkedText`, `unlinkedText`) y las cuatro operaciones (`linkCloud`, `unlinkCloud`,
  `startCloudOver`, `readCloudStatus`).
- **`desktop/src/pages/cloud/`** (nuevo): `CloudPage.tsx` (título, «Actualizar», la línea de la licencia, y el estado
  con `useLiveResource('cloud_status', {interval: 30000})`), `CloudLinkForm.tsx` (§1.2) y `CloudStatusPanel.tsx`
  (§1.3, los avisos, «Desconectar» con N2-D9 y «Soporte técnico»).
- **Navegación**: `navigation/sections.ts` (sección `cloud`, hija de `settings`, `hiddenTile`, `capability:
'cloud-link-v1'`, `permission: 'cloud.manage'`), `App.tsx` (`case 'cloud'` y `onOpenCloud`), `pages/SettingsPage.tsx`
  (botón «Reportes en línea» entre «Licencia» y «Ver estado del sistema», con la capacidad y el permiso),
  `commands/actions.ts` (sinónimos de la paleta: «adel pos cloud», «nube», «conectar sucursal», «sincronización»,
  «reportes desde internet»).
- `services/api.ts`: `cloud_status`, `cloud_link`, `cloud_unlink` y `cloud_new_epoch` en `Operation` (los mismos
  nombres que A1 puso en `api.rs`, `26939591`). `components/Icon.tsx`: ícono `cloud`. `styles.css`: clases `cloud-*`
  solo con tokens.
- **Pruebas**: `services/cloud.test.ts` y `pages/stageN2Cloud.test.tsx` (nuevos); `navigation/navigation.test.tsx` (la
  ruta y que no es mosaico) y `App.test.tsx` (`version` responde `capabilities`, vacías por omisión; la pantalla desde
  Sistema › Configuración y que no aparece sin la capacidad o sin el permiso).

### Decisiones

- **N2-A2-D1 · La clave**: se normaliza como Go (solo `a`–`z` a mayúsculas; se quitan espacio, tabulador, salto de
  línea, retorno de carro y guion; `O`→`0`, `I`/`L`→`1` solo después de `CLD`). El campo la muestra al escribir como la
  nube (`CLD-7K9M-2XQ4-HT6B`, con las letras ya corregidas) y se envía la forma normalizada sin guiones
  (`CLD7K9M2XQ4HT6B`). Nunca cambia si una clave es válida: `normalizeLinkCode(formatLinkCode(x)) ===
normalizeLinkCode(x)`, probado con los 17 vectores. Motivo: guía 1.1 y contrato 5.1.
- **N2-A2-D2 · «Conectar»** está deshabilitado sin «Entendido», con la clave mal formada o con la dirección vacía (Intro
  tampoco llama: el envío revisa lo mismo). Debajo del botón, «Marca «Entendido» para poder conectar.». La dirección se
  manda siempre (recortada); vacía se dice «Escribe la dirección de ADEL POS Cloud.» (el texto de Go para
  `CLOUD_ADDRESS_REQUIRED`) sin llamar. Motivo: §1.2 («se dice sin llamar a la nube»); en desarrollo, mandar sin
  `address` usaría en silencio la de la compilación aunque el dueño la haya borrado.
- **N2-A2-D3 · Los rechazos** de vincular, desconectar y empezar de nuevo van a la pila de avisos (`notifyError`, no se
  cierra sola) con el `message` de Go o de la nube (`api.ts` ya lo pone: `licenseErrorText` solo conoce los de la
  licencia). La clave escrita se conserva para corregir la dirección y reintentar («Esta dirección es de otro entorno»
  no gasta la clave). Motivo: regla de la 7.1 (el resultado de una acción es un aviso).
- **N2-A2-D4 · El aviso y su versión**: la prueba guarda una tabla de versiones publicadas con su texto exacto; el
  texto mostrado debe ser el de su versión, así que cambiar una letra obliga a subir la versión (y la v1 queda). Además
  la v1 se compara con la cita de la §1.2 de `docs/etapas/ETAPA_N2_NUBE_PANTALLA.md` leída del archivo.
- **N2-A2-D5 · Después de una operación** se muestra enseguida el estado que respondió Go (vincular, desconectar,
  empezar de nuevo) hasta que llega la consulta siguiente, que se pide en el momento. Motivo: `GET cloud/status`
  consulta la nube y puede tardar; sin esto el formulario volvía a verse y se podía pulsar «Conectar» otra vez.
- **N2-A2-D6 · La línea del estado** (debajo de «Conectado a …»), en este orden: detenido (`stopped` o `identity`) →
  «El envío está detenido.»; sin conexión (`pause.reason` o `remote_error.code` ∈ `network`, `timeout`, `tls`) → el
  texto de la especificación; otra pausa → el `message` de la nube de `last_error` (mismo código que la pausa:
  `cloud_inactive`, `account_suspended`, `rate_limited`…) o «ADEL POS Cloud no recibe datos en este momento. Los datos
  esperan y se enviarán solos.»; `sending` → «Enviando los datos a ADEL POS Cloud.»; `up_to_date` → «Al día: …».
  `invalid_response` no cuenta como «sin conexión» (la nube sí respondió; Go tiene su texto).
- **N2-A2-D7 · La función en la nube** por `reason` (los 9 del contrato 15.3; uno desconocido, solo «Activa»/«No
  activa»); `cloud: null` → «Sin respuesta de ADEL POS Cloud todavía»; inactiva → «Los datos esperan en esta computadora
  y empiezan a subir solos cuando la función esté activa.». Los nombres de la cuenta y la sucursal, los de
  `remote.link` si los hay (más recientes) y si no los de `link`.
- **N2-A2-D8 · Los avisos**, en una sección «Avisos» y en este orden: envío detenido (`stopped.message` tal cual),
  envío detenido por la identidad (`identity.message`), la hora (`clock.message`), registros que la nube no pudo leer,
  el corte de control que no cuadró (con la hora del resultado) y el envío retrasado (con `delayed_since`). «Avisa a
  soporte.» es texto: la aplicación no tiene un canal de soporte.
- **N2-A2-D9 · La nube cerró la vinculación** (`stopped.code` `installation_unlinked` o `installation_not_linked`):
  «Estaba conectado a …», su aviso y, debajo, el formulario «Conectar de nuevo» con el mismo aviso (Go permite volver a
  vincular en ese estado). «Desconectar» sigue disponible (Go solo limpia lo local).
- **N2-A2-D10 · Rojo**: «Desconectar» y «Empezar de nuevo el envío» con `danger-button` y su confirmación con `tone:
'danger'` (no se deshacen). «Soporte técnico» es un `Accordion` cerrado; ahí también la dirección guardada
  (`cloud_url`), el único dato técnico de la pantalla.
- **N2-A2-D11 · Pendientes e historial**: «Pendientes por enviar» solo si hay (`live + history` como «N envíos»);
  «Historial»: «Preparando el historial para subirlo» (sin empezar), «Subiendo historial: N %» con una barra de avance
  (`role="progressbar"`), «Historial completo».

### Pruebas (resultado real)

| Prueba                                             | Resultado                                                                                                                                                         |
| -------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `npm test` en `desktop/` (completo)                | **ok**: 118 archivos y **1144 pruebas** (antes 116 y 1110: +9 de `cloud.test.ts`, +23 de `stageN2Cloud.test.tsx`, +1 de navegación, +1 de `App.test.tsx`), 16.6 s |
| `npx tsc --noEmit`                                 | **ok**                                                                                                                                                            |
| `npm run build` (escribe `desktop/dist` del árbol) | **ok** (el aviso de siempre del tamaño del bloque)                                                                                                                |
| `./scripts/dev.sh format` y `format-check`         | **ok** (`format` solo reacomodó 4 archivos míos)                                                                                                                  |

`stageN2Cloud.test.tsx` cubre: sin vincular (el aviso antes de todo, la dirección prellenada, la casilla sin marcar no
deja conectar ni con Intro, el cuerpo exacto `{address, link_code, notice_accepted: true, notice_version: '1'}`); la
dirección vacía de producción; la clave normalizada y la mal formada sin `invoke`; otro entorno y `CLOUD_REJECTED` con
su texto; vinculada al día; los nombres de `remote.link`; cargando historial (45 %, la barra, «3 envíos» y «1 envío»);
sin conexión (por `pause` network/timeout/tls y por `remote_error` network/timeout) y otra pausa con el texto de la
nube; cada aviso y su orden, el singular, la identidad; la nube cerró la vinculación; función no incluida (sin
vincular y vinculada), en tolerancia y vencida; desconectar con la confirmación exacta (cancelar y confirmar),
`CLOUD_UNREACHABLE` → «Desconectar solo en esta computadora» con `force: true`, `CLOUD_UNAVAILABLE` sin forzar y
`CLOUD_REJECTED` solo dicho; «Empezar de nuevo el envío» escondido, su texto y su confirmación; la actualización cada
30 s con temporizadores falsos, «Actualizar» y que deja de consultar al salir; el botón de Configuración y
`canOpen` con y sin capacidad o permiso; y que ningún estado (ni «Soporte técnico» ni los diálogos) muestra «época»,
«lote», «flujo», «cuarentena», códigos ni inglés.

### Textos de la pantalla (para la guía de la Fase C)

- Título: «Reportes en línea» — «Consulta los reportes de esta sucursal desde cualquier lugar con ADEL POS Cloud.»;
  botón «Actualizar». Línea de la licencia: «En tu licencia: Incluido en el plan / Agregado activo hasta el … / No
  incluido»; con «No incluido»: «Puedes conectar la sucursal desde ahora: los datos esperan en esta computadora y
  empiezan a subir solos cuando tu licencia incluya Reportes en línea.».
- **Sin vincular**: «Conectar esta sucursal»; el aviso (§1.2, tal cual); casilla «Entendido»; «Dirección de ADEL POS
  Cloud» («Ya viene escrita: cámbiala solo si soporte te lo pide.» / «Escribe la dirección que te dio soporte.»);
  «Clave de conexión» («La clave que te dan en ADEL POS Cloud: CLD y 12 letras y números. Dura 24 horas y sirve una sola
  vez.» / «La clave tiene el formato correcto.» / «Faltan N caracteres.» / «La clave no usa U: revisa ese carácter.» /
  «La clave empieza con CLD.» / «La clave tiene caracteres de más: son CLD y 12 letras y números.»); «Marca «Entendido»
  para poder conectar.»; botón «Conectar». Al conectar: «Sucursal conectada a ADEL POS Cloud: Cuenta — Sucursal.».
- **Vinculada**: «Estado de la conexión»; «Conectado a Cuenta — Sucursal» (o «Estaba conectado a …»); la línea: «Al
  día: todo lo registrado ya está en ADEL POS Cloud.» / «Enviando los datos a ADEL POS Cloud.» / «No hay conexión con
  ADEL POS Cloud. Los datos esperan y se enviarán solos.» / «ADEL POS Cloud no recibe datos en este momento. Los datos
  esperan y se enviarán solos.» (o el texto de la nube) / «El envío está detenido.». Datos: «Función en la nube»
  («Activa hasta el …», «Activa en su tolerancia, hasta el …», «No activa: venció el …», «No activa: la licencia
  venció», «No activa: la licencia ya no está vigente», «No activa: la licencia no incluye Reportes en línea», «No
  activa: la licencia no dice hasta cuándo incluye Reportes en línea», «No activa: la vigencia de Reportes en línea en
  la licencia no es válida», «No activa: ADEL POS Cloud espera la licencia de esta computadora, que se le envía sola»,
  «Sin respuesta de ADEL POS Cloud todavía»), «Última sincronización» (fecha y hora, o «Todavía ninguna»),
  «Historial» («Preparando el historial para subirlo» / «Subiendo historial: N %» / «Historial completo»),
  «Pendientes por enviar» («N envíos»). Con la función inactiva: «Los datos esperan en esta computadora y empiezan a
  subir solos cuando la función esté activa.».
- **Avisos**: «El envío está detenido» + el texto de Go o de la nube; «La fecha u hora de esta computadora está mal.
  Corrígela para que tus reportes en línea sean correctos.»; «ADEL POS Cloud no pudo leer N registros de esta sucursal
  — No es un error tuyo y no se perdió nada: los datos siguen guardados en esta computadora. Avisa a soporte.»; «Un
  corte de control no cuadró — Los totales que tiene ADEL POS Cloud no coinciden con los de esta computadora (revisado
  el …). Avisa a soporte.»; «El envío va retrasado — Hay una operación sin terminar en esta computadora desde el …: lo
  que registró se enviará cuando termine. Si sigue así, avisa a soporte.».
- **Desconectar**: botón «Desconectar»; diálogo «Desconectar esta sucursal» — «Dejarás de enviar datos. Los que ya
  subieron se quedan en la nube. Para volver a conectar necesitarás una clave nueva.» — «Seguir conectado» /
  «Desconectar»; resultado «Sucursal desconectada de ADEL POS Cloud. Los datos que ya subieron se quedan en la nube.»
  (o «Sucursal desconectada. ADEL POS Cloud ya la tenía desconectada.»). Sin respuesta de la nube: diálogo «ADEL POS
  Cloud no respondió» — el texto de Go y «Puedes desconectar solo en esta computadora: deja de enviar datos ahora, pero
  en ADEL POS Cloud la sucursal seguirá apareciendo conectada. Para volver a conectar necesitarás una clave nueva.» —
  «Desconectar solo en esta computadora»; resultado «Sucursal desconectada solo en esta computadora. En ADEL POS Cloud
  seguirá apareciendo conectada.».
- **Soporte técnico** («Solo si soporte te lo pide»): «Usa estas opciones solo si soporte te lo pide.», «Dirección de
  ADEL POS Cloud», «Vuelve a enviar a ADEL POS Cloud todos los datos de esta sucursal, desde el principio. Solo se usa
  si soporte lo pide.», botón «Empezar de nuevo el envío»; diálogo con «Solo hazlo si soporte te lo pidió. Todos los
  datos de esta sucursal se vuelven a enviar a ADEL POS Cloud desde el principio, sin duplicarse; puede tardar un
  rato.» — «No hacer nada» / «Empezar de nuevo el envío»; resultado «Se empezó de nuevo el envío: los datos de esta
  sucursal se vuelven a enviar a ADEL POS Cloud.».
- Conectada de nuevo después de que la nube la cerró: «Conectar de nuevo» — «Para volver a conectar esta sucursal
  necesitas una clave de conexión nueva.».

### Para la Fase B (Playwright)

- Entrada: en «Configuración general», `getByRole('button', { name: 'Reportes en línea' })` (también la paleta).
  Título `getByRole('heading', { name: 'Reportes en línea' })`; `getByRole('button', { name: 'Actualizar' })`.
- Sin vincular: `getByRole('region', { name: 'Conectar esta sucursal' })` (o «Conectar de nuevo»); el aviso
  `getByRole('note', { name: 'Aviso' })`; `getByRole('checkbox', { name: 'Entendido' })`; `getByLabel('Dirección de
ADEL POS Cloud')` (viene con `https://cloud.sicrat.com`: para la nube local hay que **reemplazarla** con
  `http://127.0.0.1:8720`); `getByLabel('Clave de conexión')` = `getByTestId('cloud-link-code')` (para `mask`);
  `getByRole('button', { name: 'Conectar' })`, deshabilitado sin la casilla (mientras espera se llama «Conectando…»).
- Vinculada: `getByRole('region', { name: 'Estado de la conexión' })` con `getByTestId('cloud-connected')`,
  `cloud-summary`, `cloud-function`, `cloud-last-sync`, `cloud-history` («Subiendo historial: N %» → «Historial
  completo»), `cloud-pending` (solo si hay); `getByRole('progressbar', { name: 'Avance del historial' })`; avisos en
  `getByRole('region', { name: 'Avisos' })`, cada `li[data-kind]` (`stopped`, `identity`, `clock`, `unreadable`,
  `checkpoint`, `delayed`); `getByTestId('cloud-license-line')`.
- La pantalla se actualiza sola cada 30 s; para esperar «Historial completo» conviene pulsar «Actualizar» o esperar con
  un plazo mayor de 30 s.
- Desconectar: `getByRole('button', { name: 'Desconectar' })` → `getByRole('alertdialog', { name: 'Desconectar esta
sucursal' })` → dentro del diálogo, botón «Desconectar» (afuera hay otro con el mismo nombre: usar el del diálogo).
  Después vuelve la región «Conectar esta sucursal».
- «Soporte técnico»: `getByRole('button', { name: /Soporte técnico/ })` (`aria-expanded`) y luego el botón «Empezar de
  nuevo el envío».

### Para el coordinador y A1

- **Texto repetido en Go (N1)**: `cloudsync/view.go` `supportMessage` agrega « Contacta a soporte.» al `message` de la
  nube, y los de `sequence_conflict`, `batch_id_conflict` y `epoch_superseded` (contrato 7.2) **ya terminan** en
  «Contacta a soporte.»: la pantalla mostraría «… Contacta a soporte. Contacta a soporte.». React muestra
  `stopped.message` tal cual (no lo corrige); la corrección es de una línea en Go (no agregarlo si el texto ya lo dice).
  No toca el envío, solo el texto del estado.
- Los nombres de las operaciones y la forma de `checkpoint` coinciden con lo que A1 dejó en `wt-a1` (`api.rs`
  `26939591`, `view.go` `CheckpointView`), revisado leyendo, sin correr.

### No comprobado

- Contra Go real, Rust y la nube local: nada (fases B y D). Todo con `invoke` simulado.
- WebKit: no. Una vista previa aislada (la pantalla con el transporte simulado, compilada con Vite fuera del
  repositorio) se miró en Chromium a 1280 px en tema claro y oscuro; esas capturas no son de la aplicación y no van al
  repositorio.
- `license.rejected_reason` (la nube no aceptó la licencia) no se muestra: no está en la §1.3.

---

## Unión de la Fase A (coordinador, 10/12/2026)

`etapa-n2-a1` (`81f88580`) y `etapa-n2-a2` (`f38e3939`) no comparten archivos (ensayo con `git merge-tree`); se fusionaron
en `etapa-n2` con `--no-ff` (`32c3c2f5` y `ef6f3310`). El hallazgo de A2 sobre el texto de soporte repetido
(`supportMessage` de `cloudsync/view.go`) lo corrigió A1 en `81f88580`.

Pruebas sobre la rama fusionada (resultado real): `sync-metadata.mjs --check` y `./scripts/dev.sh format-check`
aprobados; `go vet ./...` y `GOOS=windows GOARCH=amd64 go build ./...` aprobados; `go test -race` de `cloudsync/...`,
`administration`, `database`, `cmd/ad-el-pos-server`, `apicontract`, `httpapi` y `product` aprobado; Vitest 118 archivos
y 1 144 pruebas; `tsc --noEmit` aprobado; `cargo test --locked` 125 aprobadas y 4 ignoradas. Las de integración de Go ya
se corrieron en la rama de A1 (el Go no cambió al unir).

**Pausa pedida por el propietario** (10/12/2026): al cerrar la Fase A el trabajo se detiene antes de lanzar otra fase.
Lo siguiente, cuando el propietario diga: la revisión independiente de N2-D3 y N2-D4 (encargo listo) y la Fase B en
paralelo.

---

## Fase B · Playwright de «Reportes en línea» contra la nube local (11/12/2026)

Árbol `$SP/wt-b`, rama `etapa-n2-b` desde `etapa-n2` `22e9bc9b` (con A1 y A2); último commit `06ee7341`. Sin datos
reales ni secretos: la clave `CLD-…` de cada corrida la genera la nube local y nunca se imprimió (ni en la bitácora,
ni en los JSON de Playwright, ni en las capturas, ni en este documento); no se abrió
`~/.adel-pos-dev/licencias-prueba.txt`; ningún servidor real (`cloud.sicrat.com`, `licensing.sicrat.com`), ni 55432,
8181, 8443 ni 55710. Bases en el clúster aislado 55499; la nube local de la N1 solo por el arnés, y quedó **vacía y
detenida** (8720, 8721 y 55720 libres).

### Qué se hizo (commits y archivos)

| Commit     | Qué                                                                                                                                                                                                                                                                                                                                                                                |
| ---------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `219a6962` | `desktop/e2e/cloud-flow.ts` (nuevo): `LocalCloud` sobre `nube.sh` (`expectRunning`, `createAccount`, `createBranch`, `linkCode`, `branchListing`, `records`, `stopAPI`/`startAPI`, `logPosition`/`requestsSince` del registro de peticiones), `cloudShot` y `failureShot` con la clave tapada. `desktop/e2e/workflow-stagez-n2-cloud.spec.ts` (nuevo): el camino completo de la §3 |
| `c41e8ebd` | La ruta de vincular de la nube es `/api/v1/links`; los avisos de la pantalla se buscan en `.cloud-notices` (N2-B-D9)                                                                                                                                                                                                                                                               |
| `f8265ebd` | `scripts/browser-tests.py`: `ADEL_NUBE_LOCAL=<carpeta>` (N2-B-D10)                                                                                                                                                                                                                                                                                                                 |
| `06ee7341` | Capturas: la sucursal desconectada con su aviso y el puntero fuera de los botones                                                                                                                                                                                                                                                                                                  |

Fuera del repositorio: **`$SP/pw-iso.py`** (el arnés aislado, copia adaptada del de la N1) y
`$SP/tmp-b-check/check-browser-tests.py` (el ensayo de la parte nueva de `browser-tests.py`).

**La especificación** (`workflow-stagez-n2-cloud.spec.ts`, ordena después de `workflow-stagez-m1-*` y antes de
`workflow-zz-test-data.spec.ts`), en el Go temporal compartido:

1. Licencia `defaultTestLicense` + `--cloud plan` instalada desde otra terminal de administración (`otherTerminal`,
   como `workflow-stagez-l2-cloud.spec.ts`); su `license_id` y el `server_id` de `license/status`. En la nube local:
   `admin cuenta-crear` («Restaurante N2 <sufijo>»), `sucursal-crear` («Sucursal Centro», con ese `license_id`) y
   `clave-generar`.
2. Configuración › «Reportes en línea»: la ruta `Administración›Sistema›Configuración›Reportes en línea`, «En tu
   licencia: Incluido en el plan», la región «Conectar esta sucursal», el aviso (`note` «Aviso», la primera frase en
   negritas y el final del texto v1), «Entendido» sin marcar, «Conectar» deshabilitado y «Marca «Entendido» para poder
   conectar.»; la dirección prellenada igual a `default_address` de Go (`https://cloud.sicrat.com`).
3. Se reemplaza la dirección por `http://127.0.0.1:8720` y se pega la clave (`keyboard.insertText`): «La clave tiene el
   formato correcto.», pero **sin «Entendido» no se puede conectar**: el botón sigue deshabilitado, Intro no hace nada,
   Go sigue sin vincular y **la nube no recibe ninguna petición** (su registro, desde ese punto, vacío).
4. «Entendido» y «Conectar»: el aviso «Sucursal conectada a ADEL POS Cloud: Restaurante N2 … — Sucursal Centro.»,
   «Conectado a Restaurante N2 … — Sucursal Centro», el formulario y el campo de la clave desaparecen; la nube anotó
   `POST /api/v1/links` 200 con el `server_id` de este Go; la auditoría `cloud.linked` tiene actor `admin` y
   `notice_version` `1`.
5. El historial, con «Actualizar», hasta «Historial completo» (se anota cada texto visto y si apareció la barra);
   después «Al día: todo lo registrado ya está en ADEL POS Cloud.», sin barra, sin «Pendientes por enviar» y sin
   avisos. Contra `GET cloud/status`: carga completa, sin pendientes ni cuarentena, `cloud_url` de la nube local;
   «Función en la nube» = «Activa hasta el <cloud.until>» y «Última sincronización» = `last_accepted_at`, con la fecha
   como la pantalla (zona del restaurante). Contra la nube (`admin listar`): vinculada con este `server_id`, «Carga
   inicial: completa (N registros)» con el mismo N que `history.sent_records` de Go, «En cuarentena: 0»; `admin
registros` con registros.
6. **Sin conexión**: `nube.sh api-detener`; «Actualizar» hasta «No hay conexión con ADEL POS Cloud. Los datos esperan y
   se enviarán solos.» (Go reutiliza 30 s la última respuesta), sigue «Conectado a …»; `api-iniciar` y vuelve «Al día».
7. **Desconectar**: el diálogo «Desconectar esta sucursal» con el texto de la §1.3; «Seguir conectado» no cambia nada;
   otra vez y «Desconectar» del diálogo: «Sucursal desconectada de ADEL POS Cloud. Los datos que ya subieron se quedan
   en la nube.», vuelve «Conectar esta sucursal» con «Entendido» sin marcar; Go `not_linked`; la nube anotó
   `POST /api/v1/unlink` 200 de este Go y `admin listar` dice «Vinculación: ninguna»; **ya no envía**: después de
   «Actualizar» y 3 s, ninguna petición más con su `server_id`.
8. `finally`: vacía el campo de la clave si se ve, captura del fallo tapada, enciende la API si quedó apagada,
   desconecta por la API si quedó vinculada (`force: true` si la nube no responde) y `restoreTestLicense`.

Sin `ADEL_BROWSER_CLOUD_DIR`: `test.skip` con «Sin la nube local (ADEL_BROWSER_CLOUD_DIR): se omite la prueba de
Reportes en línea contra la nube.» (así en Windows, con `dev.mjs`, que no cambia).

### Decisiones

- **N2-B-D1 · La clave nunca sale en los adjuntos.** `test.use({ screenshot: 'off' })` en la especificación: la captura
  automática al fallar y el `error-context.md` (Playwright 1.65 guarda al fallar un resumen ARIA de la página, con los
  valores de los campos) podrían mostrarla. En su lugar, el `finally` vacía el campo antes de que se cierre la página y
  `failureShot` toma la captura del fallo con `mask`. Ninguna comprobación lee el valor del campo (un `toHaveValue`
  que falla lo imprimiría): la clave se comprueba por «La clave tiene el formato correcto.». El reportero JSON solo
  guarda los pasos `test.step` (no `fill` ni `insertText`) y `list` no imprime los pasos. Los errores de `nube.sh`
  llevan solo el final de stderr, nunca su salida.
- **N2-B-D2 · La clave se pega** con `keyboard.insertText` (un solo evento `input`, como pegar), no se teclea.
- **N2-B-D3 · «Sin conexión» va en la corrida normal**, no solo en las capturas: es un texto de la §1.3 con la red real
  y cuesta unos 35 s. La espera de vuelta a «Al día» es de hasta 150 s por si el envío intentó en ese rato (la espera
  creciente empieza en 30 s).
- **N2-B-D4 · Capturas solo con `ADEL_BROWSER_CLOUD_SHOTS=<carpeta>`** (`cloudShot`): con la clave tapada y el
  puntero fuera de los botones. La corrida normal no deja ninguna captura (ni en `.local/browser-artifacts`, a
  diferencia de `shot` de `license-flow.ts`).
- **N2-B-D5 · Lo que dice la nube** se lee por `nube.sh admin listar` y `admin registros` y por su registro de
  peticiones (`registros/api.log`: método, ruta, código y `server_id`; nunca el contenido). Así se comprueba que
  «Entendido» sin marcar no llamó a nada, que vinculó y desconectó este Go y que después ya no envía.
- **N2-B-D6 · La licencia** es la de siempre más `--cloud plan` (los mismos cupos holgados: las especificaciones que
  siguen no se enteran) y al final `restoreTestLicense`; vincular y desconectar van por la pantalla, la limpieza por la
  API de la terminal de control.
- **N2-B-D7 · Nombres en la nube** con un sufijo al azar por corrida: la nube puede tener cuentas de otro motor sin
  chocar (`browser-tests.py` la arranca una sola vez para los dos).
- **N2-B-D8 · El avance del historial** no se exige a la mitad (con la base de una corrida aislada son 46 registros en
  3 envíos y casi siempre se ve solo «Subiendo historial: 0 %»): se exige llegar a «Historial completo» y se anota lo
  visto (`testInfo.annotations`, tipo `historial`) y el corte de control (tipo `envío`).
- **N2-B-D9 · Los avisos de la pantalla se buscan en `.cloud-notices`**: `getByRole('region', { name: 'Avisos' })`
  (la guía de A2) también encuentra la pila de avisos de la aplicación (`AppToaster.tsx`, `containerAriaLabel="Avisos"`).
- **N2-B-D10 · `browser-tests.py` con `ADEL_NUBE_LOCAL`**: antes de tocar nada revisa que exista `nube.sh` y que 8720,
  8721 y 55720 estén libres (con un socket, sin `lsof`); si alguno está ocupado se detiene sin tocar la nube. La
  arranca **una vez** para los dos motores (`iniciar` y `reiniciar-base --si`), pasa `ADEL_BROWSER_CLOUD_DIR` a
  Playwright y en el `finally` la deja vacía y detenida (`reiniciar-base --si` y `detener`), también si Playwright
  falla. Sin la variable, igual que antes, y quita del entorno un `ADEL_BROWSER_CLOUD_DIR` que traiga la terminal (la
  nube solo llega por `ADEL_NUBE_LOCAL`).
- **N2-B-D11 · El arnés aislado** (`$SP/pw-iso.py`): `SP` de la N2, árbol `ADEL_PW_ROOT` (por omisión `$SP/wt-b`,
  para la Fase E), registros `ADEL_PW_LOGS` (por omisión `$SP/logs-b`), nube `ADEL_PW_NUBE` (por omisión la de la N1),
  contraseña `iso-n2-app`, bases `adel_pos_test_n2b_*`, carpeta `$SP/tmp-b-pw`, puertos 8611–8615; quita
  `ADEL_LICENSE_ALLOW_REMOTE`, `ADEL_CLOUD_ALLOW_REMOTE` y `ADEL_BROWSER_CLOUD_DIR`; se niega a correr en el repositorio
  principal. Con `--nube` hace lo de N2-B-D10 (empieza con la base vacía) y copia a los registros solo las líneas del
  `api.log` de la nube de esa corrida (`pw-<etiqueta>-nube-api.log`).

### Cómo correr la especificación

- **Con `browser-tests.py`** (el propietario; usa el clúster real 55432, como siempre):
  `ADEL_NUBE_LOCAL=<carpeta de la nube local> ./scripts/dev.sh test-browser` (en esta etapa la carpeta es
  `…/3b1d3ed2-…/scratchpad/n1/nube-local`; ver su `MANUAL.md`). Sin la variable, la especificación se omite.
- **Con el arnés aislado** (agentes; clúster 55499, puertos 8611–8615), dentro de `caffeinate -di`:
  `python3 $SP/pw-iso.py --nube <chromium|webkit> <etiqueta> e2e/workflow-stagez-n2-cloud.spec.ts
[e2e/workflow-zz-test-data.spec.ts]`; sin archivos, la corrida completa. Capturas:
  `ADEL_BROWSER_CLOUD_SHOTS=$SP/capturas python3 $SP/pw-iso.py --nube chromium <etiqueta>
e2e/workflow-stagez-n2-cloud.spec.ts`. Para la Fase E: `ADEL_PW_ROOT=<árbol> ADEL_PW_LOGS=<carpeta>`.

### Pruebas (resultado real)

| Prueba                                                                                                                                                   | Resultado                                                                                                                                                                                                                                                                  |
| -------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| La especificación sola, Chromium, arnés `--nube` (`b-final-sola-chromium`, commit `06ee7341`)                                                            | **pasó** (51.5 s). Historial: «Subiendo historial: 0 %» → «Historial completo» con la barra; 46 registros en la carga inicial; corte de control `match`                                                                                                                    |
| La especificación sola, WebKit (`b-final-sola-webkit`)                                                                                                   | **pasó** (51.7 s), lo mismo                                                                                                                                                                                                                                                |
| La especificación + `workflow-zz-test-data.spec.ts`, Chromium (`b-final-zz-chromium`)                                                                    | **pasaron las 2** (51.5 s y 1.5 s): «Quitar datos de prueba» no tropieza con lo que deja la nube                                                                                                                                                                           |
| Lo mismo en WebKit (`b-final-zz-webkit`)                                                                                                                 | **pasaron las 2** (51.6 s y 1.6 s); aquí se vio también «Subiendo historial: 99 %»                                                                                                                                                                                         |
| Corridas anteriores con el commit `c41e8ebd` (sola y con `zz` en los dos motores)                                                                        | **pasaron** las 6 pruebas (la nueva, de 51.6 a 52.2 s); también la primera corrida de capturas (53.2 s). Las dos primeras corridas en Chromium fallaron por la propia prueba (la ruta `/api/v1/link` en vez de `/api/v1/links`, y la región «Avisos» de N2-B-D9)           |
| Sin `--nube` (`b-sin-nube-chromium-1`)                                                                                                                   | **omitida** con el mensaje de la especificación                                                                                                                                                                                                                            |
| Capturas (`b-capturas-chromium-2`, `ADEL_BROWSER_CLOUD_SHOTS=$SP/capturas`)                                                                              | **pasó** (54.6 s), 7 capturas                                                                                                                                                                                                                                              |
| `browser-tests.py`: la parte nueva con `check-browser-tests.py` (sus definiciones y su bloque final con `run_browser` simulado; sin Playwright ni 55432) | **bien los 5 casos**: sin la variable, nada; carpeta equivocada, se detiene; la nube local, arranca, los dos motores reciben la carpeta con la nube sana y queda vacía y detenida; 8721 ocupado, se detiene sin tocar nada; Playwright falla, igual queda vacía y detenida |
| `npx tsc --noEmit` (incluye `e2e/`)                                                                                                                      | **ok**                                                                                                                                                                                                                                                                     |
| `npm test` (Vitest completo; no se tocó `desktop/src`)                                                                                                   | **ok**: 118 archivos, 1144 pruebas                                                                                                                                                                                                                                         |
| `./scripts/dev.sh format` y `format-check`                                                                                                               | **ok** (`format` no cambió nada)                                                                                                                                                                                                                                           |
| Al terminar                                                                                                                                              | La nube local detenida y vacía (`reiniciar-base --si`); 8720, 8721, 55720 y 8611–8615 libres; ninguna base `adel_pos_test_n2b_*` en 55499; ningún `CLD-` en `$SP/logs-b` ni en `.local/browser-artifacts`                                                                  |

En la bitácora de Go de cada corrida: `cloud_linked`, 3 `cloud_batch_accepted`, `cloud_unreachable` (el paso sin
conexión) y `cloud_unlinked`; ningún `ERROR`. Registros en `$SP/logs-b/` (`run-*.log`, `pw-<etiqueta>.json`,
`pw-<etiqueta>-go-861x.log`, `pw-<etiqueta>-nube-api.log`).

### Capturas (tema claro, Chromium 1280 px, aplicación real: Go temporal + puente; `$SP/capturas/`, fuera del repositorio)

| Archivo                                          | Qué muestra                                                                                                                                                                                                                                                                |
| ------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `chromium-reportes-sin-vincular.png`             | Sin vincular: «En tu licencia: Incluido en el plan», el aviso con su primera frase en negritas, «Entendido» sin marcar, la dirección prellenada (`https://cloud.sicrat.com`), la clave vacía (tapada), «Marca «Entendido» para poder conectar.» y «Conectar» deshabilitado |
| `chromium-reportes-listo-para-conectar.png`      | «Entendido» marcado, la dirección de la nube local, la clave pegada (tapada) con «La clave tiene el formato correcto.» y «Conectar» habilitado                                                                                                                             |
| `chromium-reportes-vinculada-subiendo.png`       | Recién vinculada: el aviso «Sucursal conectada a ADEL POS Cloud: …», «Conectado a …», «Enviando los datos a ADEL POS Cloud.», «Activa hasta el …», «Todavía ninguna», «Subiendo historial: 0 %» con la barra vacía                                                         |
| `chromium-reportes-vinculada-al-dia.png`         | Vinculada al día: «Al día: todo lo registrado ya está en ADEL POS Cloud.», la función activa, la última sincronización e «Historial completo»                                                                                                                              |
| `chromium-reportes-sin-conexion.png`             | Con la API de la nube detenida y «Actualizar»: «No hay conexión con ADEL POS Cloud. Los datos esperan y se enviarán solos.» (en ámbar), lo demás igual                                                                                                                     |
| `chromium-reportes-desconectar-confirmacion.png` | El diálogo «Desconectar esta sucursal» con el texto de la §1.3, «Seguir conectado» y «Desconectar» en rojo (solo la ventana)                                                                                                                                               |
| `chromium-reportes-desconectada.png`             | Después de desconectar: el aviso «Sucursal desconectada de ADEL POS Cloud. Los datos que ya subieron se quedan en la nube.» y otra vez «Conectar esta sucursal»                                                                                                            |

No hay captura del historial a la mitad (N2-B-D8): con la base de la prueba la carga inicial dura menos de un segundo.

### No comprobado

- `scripts/browser-tests.py` completo (usa el clúster real 55432): solo `ast.parse` y el ensayo de su parte nueva.
  `scripts/windows/dev.mjs` no cambió (en Windows la especificación se omite).
- La especificación dentro de la corrida completa (con los datos de todas las demás en el Go compartido y una carga
  inicial más grande): es de la Fase E. Los plazos son de 120 s para «Historial completo» y «Al día».
- Capturas en WebKit y en tema oscuro (no se pidieron).
- `nube-local-e2e.py` y `cargo test` (no los pide el encargo; A1 los corrió y no cambió Go ni Rust).
- WebKit nunca falló con «intercepts pointer events»: no hizo falta revisar el bloqueo de la pantalla.

### Para el coordinador y las otras fases

- **A2 / la guía de selectores**: hay dos regiones llamadas «Avisos» en la página (la pila de Sonner y la sección de
  avisos de la pantalla). Para Playwright se usa `.cloud-notices`; quizá convenga otro nombre accesible para la sección
  (por ejemplo «Avisos de Reportes en línea»), decisión de quien toque `desktop/src`.
- **C**: `CLAUDE.md` (pruebas de navegador) puede mencionar `ADEL_NUBE_LOCAL` y la especificación nueva; las capturas
  de `$SP/capturas/` sirven para la guía.
- **E**: `ADEL_PW_ROOT=<árbol> ADEL_PW_LOGS=<carpeta> caffeinate -di python3 $SP/pw-iso.py --nube <motor> <etiqueta>`
  corre la completa con la nube local.
- Al probar con `npx eslint` (no existe en el proyecto) `npx` bajó eslint a su caché fuera del repositorio y falló por
  falta de configuración; no cambió `package.json` ni `package-lock.json` y no se usó.

---

## Revisión independiente de lo que toca el envío (10–11/12/2026)

Revisor independiente, 11/12/2026. Revisé el diff `bac8aa75..22e9bc9b` (rama `etapa-n2-rev` en `$SP/wt-rev`, igual a
`etapa-n2`) en lo que toca el envío a ADEL POS Cloud. Lo comparé con el contrato v1.0.0 (§8.7, §12, §13), la guía
(§1.3, §11), `CLAUDE.md` §3/§4 y `docs/nube/ENVIO.md`. No cambié código de nadie. Mis pruebas propias están solo en mi
rama, en el commit `705bf171` (`backend/internal/cloudsync/revisor_n2_test.go`). **Fallan a propósito** y no se
fusionan.

Severidades: **importante** = un defecto que esta etapa agrega o empeora; **previo** = ya estaba; **menor** = poco
probable o sin efecto en la operación.

### Hallazgos

#### R-1 · importante · Un `match` de otro corte borra un `mismatch` que sigue sin resolver: el del historial anterior no se ve nunca

**Dónde:** `backend/internal/cloudsync/worker.go:463-490` (`noteCheckpoints`: «el último gana»), junto con
`worker.go:422-426`, `engine/history.go:361` y `engine/live.go:237-260`.

Los cortes no cubren las mismas tablas:

- el del historial anterior (`LegacyCheckpoint`) lleva `legacy_sales_recognitions` y `legacy_payments` con sus sumas
  y su `batch_id`. Viaja al final del último lote `history`;
- el posterior a la carga lleva las cuatro tablas de dinero más el conteo de las tablas que se leyeron en varias partes;
- el diario y el de arranque llevan solo las cuatro tablas de dinero.

`noteCheckpoints` no distingue entre ellos: cualquier `match` posterior reemplaza a cualquier `mismatch`.

**Caso 1 (el historial anterior), seguro en un restaurante que importó su historial.** El último lote `history`
(`complete: true`) trae el corte del historial anterior y la nube responde `mismatch`. Después de ese 200,
`sendBatch` pone `*builtLive = false` (`worker.go:426`). En el mismo ciclo sale el lote `live` con el corte posterior
a la carga, que no lleva las tablas `legacy_*`, y la nube responde `match`.

El estado del ciclo solo se guarda al terminar el ciclo, así que la base solo recibe el `match`. La pantalla nunca
muestra el aviso, ni siquiera por un momento. La nube sí creó su alerta `control_mismatch`. El dueño no ve «Avisa a
soporte» justo para el historial importado del primer restaurante.

**Caso 2.** El corte posterior a la carga no cuadra por un conteo, por ejemplo una tabla de varias partes que perdió
renglones. El siguiente corte diario solo lleva las tablas de dinero, así que cuadra y quita el aviso al día
siguiente, aunque la pérdida sigue en la nube.

**Lo demuestra** `TestRevisorLegacyMismatchHiddenByPostLoadMatch`, con el motor simulado y una página de carga
inicial. La nube simulada responde `mismatch` al lote `history` completo y `match` al `live`. Después de un solo ciclo
(`history:1`, `live:1`), el estado dice `match bbbb…`. Falla con: «el mismatch del corte del historial anterior
(aaaa…) se perdió en el mismo ciclo».

**Corrección propuesta.** La 0034 no está en `main`, así que todavía se puede ajustar sin otra migración. Hay dos
opciones:

- **(a), la más simple.** Un `mismatch` se queda hasta que llegue un resultado de una época posterior, o hasta
  vincular o desconectar. Para eso se guarda también la época del corte (`compared_checkpoint_epoch`, de
  `batch.Epoch`). Dentro de una época, un `match` no reemplaza a un `mismatch`; un `mismatch` siempre reemplaza. Dentro
  de una época un `mismatch` no se corrige solo: el punto de venta no reenvía lo perdido, y el corte se calcula en la
  misma instantánea, así que no hay `mismatch` pasajeros. La salida es la época nueva que pide soporte, y el corte
  posterior a su carga dice el resultado nuevo.
- **(b)** Un resultado por tipo de corte. Como mínimo: `history`, que es el del historial anterior, y `live`. Un `match`
  solo reemplaza al `mismatch` del mismo tipo, y la pantalla avisa si cualquiera de los dos es `mismatch`.

Con cualquiera de las dos, conviene una prueba con los dos casos de arriba. También hay que corregir el texto de la
0034, de `ENVIO.md` §7 y de `API_V1.md` («un `match` quita el aviso de un `mismatch`»).

#### R-2 · menor · El resultado del corte solo se guarda al terminar el ciclo: si ese guardado falla, se pierde para siempre

**Dónde:** `worker.go:89-96` (el `defer` de `runCycle`) y `worker.go:422`.

`Engine.Accepted` saca el lote de la cola en su propia transacción. `noteCheckpoints` solo cambia `run.state`, que se
escribe al final del ciclo. Un ciclo dura hasta unos 30 s de `cycleBudget`, más el último envío.

El resultado se pierde en dos casos:

- `store.Save` falla, por ejemplo con un `lock_timeout` de 5 s mientras la importación del historial tiene la fila;
- el proceso se cae a la mitad del ciclo (`kill -9`, un corte de luz).

En los dos casos el lote ya salió de la cola, así que la nube no vuelve a mandar ese resultado: un `mismatch` queda sin
aviso. Un apagado ordenado sí guarda, porque el `Save` usa `WithoutCancel`. Después de una importación también se
salva, porque la época nueva vuelve a comparar.

El mismo patrón ya existía para el resto del estado (último contacto, pausa…). Lo nuevo es que este dato no se
reconstruye.

**Lo demuestra** `TestRevisorMismatchLostWhenTheCycleSaveFails`: un estado que rechaza un `Save` y dos ciclos. Falla
con: «el mismatch de un lote ya aceptado se perdió con un Save fallido».

**Corrección propuesta.** Cuando `noteCheckpoints` cambie el corte, hacer un `store.Save(ctx, run.state)` enseguida,
dentro de `sendBatch`. Es la misma transacción corta con `lock_timeout` y sin candado consultivo; el ciclo ya tiene el
turno. Son unas pocas escrituras al día. Otra forma es escribirlo en la misma transacción que `Engine.Accepted`, pero
cruza la frontera motor/estado.

#### R-3 · menor · Un arnés de Go no quita `ADEL_CLOUD_ALLOW_REMOTE` del entorno

**Dónde:** `backend/cmd/ad-el-pos-server/host_unix_integration_test.go:98`:
`cmd.Env = append(os.Environ(), "ADEL_HOST_TEST_MAIN=1", "ADEL_TEST_MODE=1")`.

Esta prueba arranca el `host` de verdad, con `test_mode`. Si quien corre `dev.sh test-integration` tiene exportada la
variable, por ejemplo después de la prueba a mano de la Fase D en la misma terminal, ese servidor arranca sin la guarda
de loopback.

Hoy no llama a nada, porque la carpeta temporal no tiene vinculación ni `cloud-link.json`. Aun así rompe «ningún arnés
puede llamar a un servidor real», que los arneses de `scripts/` sí cumplen. Lo mismo pasa con
`ADEL_LICENSE_ALLOW_REMOTE`, que ya ocurría antes de esta etapa.

**Corrección propuesta.** En `serverCommand`, filtrar las dos variables de `os.Environ()`.

#### R-4 · menor · Falta una prueba que impida activar la excepción en una prueba automática

La licencia tiene `TestNoAutomatedTestCallsTheRealLicenseServer`, que busca el nombre del servidor real en los
archivos de prueba. La nube no puede usar la misma búsqueda, porque las pruebas de direcciones nombran
`cloud.sicrat.com` sin llamarlo. Nada impide que una prueba o un guion ponga `ADEL_CLOUD_ALLOW_REMOTE=1` o
`AllowRemote: true` con una dirección real.

**Corrección propuesta.** Una prueba que recorra los archivos de prueba y los guiones, como la de la licencia. Debe
rechazar que se asigne `ADEL_CLOUD_ALLOW_REMOTE` con valor `1` (`Setenv`, `env=`, `environ[...]`, `export`) y que se
use `AllowRemote: true` fuera de `cloudtest.AnyAddressURL()`.

### Lo que revisé y quedó bien

- **Migración 0034.** Solo agrega: tres columnas que aceptan vacío y sin valor por omisión (sin reescribir la tabla),
  el `CHECK` de `match`/`mismatch` y el `CHECK` de las tres juntas. No toca ninguna migración de 0001 a 0033 (la única
  agregada es `A 0034_nube_pantalla.sql`). El esquema 34 coincide en `config/product.json`, `metadata.json` y
  `generated/product.json`. `TestStageN2Upgrade` prueba de 33 a 34 con una sucursal vinculada: ninguna fila cambia, las
  restricciones funcionan y la migración es repetible.
- **Estado y vista.** `Load` y `Save` cubren las tres columnas: `::text` en minúsculas contra `IsUUID`, por lo que la
  comparación del lote repetido funciona, y `NULLIF(..)::uuid`. `fillLocal` solo expone el corte si está vinculada.
  `checkpoint` vale `null` sin vincular, sin motor (`Cloud == nil`) y sin cortes.
- **Cada resultado se guarda como dice el contrato:**
  - se guarda con el 200 correcto, después de `Engine.Accepted`;
  - `not_compared` no cambia nada;
  - con varios cortes en un lote, gana el último;
  - en un lote repetido (`duplicate`) se conserva la hora;
  - un id o un resultado fuera del contrato se registra y no se guarda;
  - sobrevive a un reinicio, lo comprobé en memoria y en PostgreSQL;
  - vincular, la recuperación con `cloud-link.json` y desconectar lo vacían;
  - la época nueva lo conserva.

  Todo esto se cumple, salvo R-1 y R-2.

- **Carreras con las rutas `cloud/*`.** Vincular, desconectar y empezar una época nueva toman el turno. El `Save` del
  ciclo corre dentro de `runCycle`, antes de soltar el candado y el turno, así que ninguna ruta pisa el estado a la
  mitad de un ciclo ni al revés. `GET cloud/status` no escribe el estado.
- **El envío no cambia.** En `worker.go` solo hay bitácora (`cloud_batch_accepted` con `quarantined` y
  `excluded_columns_dropped`) y `noteCheckpoints`, que solo toca `run.state`. `react.go`, el motor, la cola, la firma y
  los reintentos no cambian. Ningún candado consultivo nuevo. El estado se sigue escribiendo en su transacción corta con
  `lock_timeout` de 5 s. Ninguna venta toca `cloud_state`. `TestSlowCloudNeverDelaysASale` aprobó.
- **`ADEL_CLOUD_ALLOW_REMOTE`:**
  - `cloudRemoteAllowed` solo devuelve `true` con `test_mode` y el valor exacto `"1"`, y solo entonces lo registra;
  - `serve` y el `host` de macOS y Windows pasan por `serveHTTP → newCloudSync(testMode)`, con `testMode` de
    `cfg.TestMode` o de `hostTestMode`;
  - sin `test_mode` no había guarda, así que la variable no cambia nada;
  - con `test_mode` y sin la variable, `loopbackGuard` sigue negando la dirección y la conexión (`loopbackOnly`);
  - con la excepción, `https` sigue verificado con las autoridades del sistema (`RootCAs` vacío en `newCloudSync`), sin
    proxy ni redirecciones, y `http` fuera de loopback sigue rechazado;
  - las pruebas usan `https://0.0.0.0:<puerto>` con un servidor que escucha solo en 127.0.0.1, así que nada sale de la
    computadora. En macOS corren, no se omiten;
  - `browser-tests.py` (servidores y Playwright), `nube-local-e2e.py` y `windows/dev.mjs` quitan las dos variables;
  - la compilación de producción compila con el cambio: `TestProductionBuildFailsWithoutProductionKeys` aprobó, y arma
    `cmd/ad-el-pos-server` con `adelpos_production` y llaves simuladas.
- **`POST cloud/link` con `notice_version`.** El patrón `^[A-Za-z0-9._-]{1,32}$` se revisa antes de cualquier red. Se
  audita en `cloud.linked` y en `cloud.link_failed` dentro de `after_state`, con el actor y la hora de la fila, y nunca
  con la clave. Las pruebas cubren ausente, vacío, con espacios, salto de línea, 33 caracteres y número.
  Observación sin defecto: el servidor acepta cualquier versión bien formada, no solo `"1"`. La especificación solo
  pide auditarla.
- **Rust y el puente.** `api.rs` agrega las cuatro operaciones a su lista cerrada, sin identificador ni parámetros de
  consulta, con 155 s (más que los 150 s de Go) y sin chocar con `license_online`. `native-driver.ts` lee las rutas de
  `api.rs` y usa los mismos 155 s para `cloud/`.
- **`supportMessage`.** Solo cambia el texto de la vista: no repite «Contacta a soporte.».

### Pruebas que corrí (resultado real)

- **Unitarias con `-race`** de `./internal/cloudsync/...`, `./internal/administration`, `./cmd/ad-el-pos-server` y
  `./internal/database`: todos `ok`. Las nuevas (`TestClientAllowRemote`, `TestAllowRemoteReachesTheClient`,
  `TestCloudRemoteAllowed`, `TestCheckpointResultInTheState`, `TestLinkClearsTheCheckpoint`, `TestSupportMessage…`,
  `TestStoppedMessage…`) aprobaron con `-v`; ninguna se omitió en macOS.
- **Integración con `$SP/iso.sh $SP/wt-rev rev …`.** Clúster aislado 55499, un paquete por invocación, sobre
  `22e9bc9b` sin mis pruebas:

  | Paquete                              | `=== RUN` | Resultado                                                                                  |
  | ------------------------------------ | --------- | ------------------------------------------------------------------------------------------ |
  | `internal/cloudsync`                 | 66        | todas aprobadas                                                                            |
  | `cloudsync/client`                   | 7         | todas aprobadas                                                                            |
  | `cloudsync/contract`                 | 27        | todas aprobadas                                                                            |
  | `cloudsync/engine`                   | 20        | 19 aprobadas; 1 omitida, `TestLongPauseBoundedMemory`, opcional                            |
  | `cloudsync/records`                  | 15        | todas aprobadas                                                                            |
  | `internal/administration -run Cloud` | 7         | todas aprobadas, entre ellas `TestCloudRoutes`, `…WithTheRealEngine` y `…WithoutTheEngine` |
  | `internal/database`                  | 46        | todas aprobadas, entre ellas `TestStageN2Upgrade`                                          |

  Ninguna base `adel_pos_test_rev*` quedó en 55499.

- **Revisiones de código Go.** `gofmt -l` vacío. `go vet ./...` aprobó, también con `-tags=integration` en los paquetes
  tocados. `GOOS=windows GOARCH=amd64 go build ./...` y `go vet` de Windows de los paquetes tocados, con y sin
  `integration`, aprobaron. `TestProductionBuildFailsWithoutProductionKeys` aprobó.
- **Rust**, en `desktop/src-tauri`: `cargo test --locked` dio 125 aprobadas y 4 ignoradas, entre ellas
  `cloud_routes_are_closed`. `cargo fmt --check` aprobó.
- **Mis pruebas** (`revisor_n2_test.go`, commit `705bf171`, sin fusionar): `TestRevisorLegacyMismatchHiddenByPostLoadMatch`
  y `TestRevisorMismatchLostWhenTheCycleSaveFails` fallan como se esperaba, y demuestran R-1 y R-2.

Los registros están en `$SP/logs-rev/`.

### No comprobado

- La prueba contra la nube local (`nube-local-e2e.py`): no la corrí. La nube local no se tocó.
- R-1 con el motor real y un historial importado contra la nube local. Lo demostré con el motor simulado, y el orden
  (lote `history` completo → `live` con el corte posterior en el mismo ciclo) sale del código y de
  `TestRealEngineEndToEnd`.
- Vitest, Playwright y la pantalla: fuera del alcance de esta revisión.

---

### Segunda revisión: las correcciones de A1 (11/12/2026)

Revisé `etapa-n2-a1` `22e9bc9b..79e10e83`:

- `66f9fc93`: R-1 y R-2;
- `c1643c59`: R-3;
- `0acabc92`: R-4;
- `79e10e83`: documentos.

La fusioné en mi rama (`a5c6c050`) y le agregué solo mi prueba de R-5 (`5a45b9a7`, falla a propósito). La rama
`etapa-n2-rev` **no se fusiona**. Para R-1, el coordinador eligió la opción (a).

#### Lo que cierra cada hallazgo

- **R-1: cerrado.** La regla está en `noteCheckpoints`, `worker.go`:
  - `not_compared` no cambia nada;
  - un `mismatch` reemplaza siempre;
  - un `match` reemplaza a un `match` o a nada, pero no a un `mismatch` de la misma época (`batch.Epoch`). Deja
    `cloud_checkpoint_mismatch_kept` en la bitácora;
  - lo quitan el primer resultado de otra época, vincular y desconectar.

  La época se guarda en `compared_checkpoint_epoch`. El `CHECK` de la columna es `^[A-Za-z0-9._:-]{1,128}$`, el mismo
  conjunto que `contract.ValidDataEpoch`, que se revisa antes: un corte nunca hace que `Save` falle por la época. La
  restricción pasa a «las cuatro o ninguna».

  Los dos casos de la primera revisión quedan cubiertos:
  - el del historial anterior: mi `TestRevisorLegacyMismatchHiddenByPostLoadMatch` ahora **pasa**, y A1 agregó
    `TestLegacyMismatchKeptOverPostLoadMatch`;
  - el posterior a la carga seguido del diario: `TestCheckpointResultInTheState`.

  La forma de `checkpoint` en `cloud/status` no cambia. La 0034 sigue fuera de `main`, así que se ajustó sin otra
  migración. `TestStageN2Upgrade` revisa las cuatro columnas y los casos nuevos (época sola, sin época, época
  inválida).

- **R-2: cerrado.** Si el corte cambió, `noteCheckpoints` hace un `store.Save` **antes** de `Engine.Accepted`. Revisé
  lo siguiente:
  - **La transacción.** Es la misma de `store.Save`: corta, con `lock_timeout` de 5 s y plazo de 10 s, solo
    `app.cloud_state` y sin candado consultivo. Usa la segunda conexión del pool propio, porque la primera la tiene el
    candado del ciclo. Corre en orden con el motor, así que no hay espera circular. Ninguna venta toca esa fila.
  - **El orden.** Guardar antes de sacar el lote de la cola es lo correcto. Si el proceso cae entre el guardado y
    `Accepted`, el lote se reenvía, la nube responde lo que ya comparó (contrato 12.4) y, con el mismo id, resultado y
    época, se conserva la hora. Si `Accepted` falla, pasa lo mismo.
  - **Si el guardado inmediato falla.** Queda en la bitácora (`cloud_sync_state_not_saved` con `after=checkpoint`),
    `run.dirty` sigue en verdadero y el guardado del final del ciclo lo reintenta. Solo se pierde si fallan los dos y
    además el proceso cae.
  - **Lo que escribe.** Guarda todo `run.state` antes de que el 200 limpie la pausa y el último error. Es lo mismo que
    quedaba antes en la base, y el guardado del final del ciclo deja el estado final: no empeora nada.
  - **El costo.** Una espera de hasta 10 s entre el 200 y `Accepted`, solo cuando el corte cambia (pocas veces al
    día). No afecta a una venta.

  El orden de los lotes, la cola, los reintentos, la reacción a los errores y la firma no cambian.
  `TestCheckpointSavedRightAway` comprueba que el guardado inmediato ocurre antes de `Accepted` y que el `mismatch` queda
  guardado si falla cualquiera de los dos guardados. Mi `TestRevisorMismatchLostWhenTheCycleSaveFails` ahora **pasa**.

- **R-3: cerrado.** `serverCommand` quita `ADEL_CLOUD_ALLOW_REMOTE` y `ADEL_LICENSE_ALLOW_REMOTE` del entorno
  heredado (`withoutRemoteExceptions`) y conserva lo demás. `TestServerCommandDropsTheRemoteExceptions` aprobó con
  `-tags=integration`. La prueba de red del `host` usa el mismo `serverCommand`.
- **R-4: cerrado en lo que pedía.** `TestNoAutomatedTestEnablesTheRealCloud` y `TestCloudRemoteDetector` aprobaron, y
  la búsqueda revisa bastantes archivos (más de 200, más de 100 de Go). Los falsos positivos posibles son conservadores
  y hoy no aparece ninguno:
  - un texto de ayuda de un guion que diga `ADEL_CLOUD_ALLOW_REMOTE=1`;
  - una función auxiliar de Go que ponga `AllowRemote` y reciba la dirección como parámetro.

  Los huecos están en R-5.

#### Hallazgos nuevos

##### R-5 · menor · El detector de R-4 no ve la dirección por omisión, que es la nube real

**Dónde:** `backend/internal/cloudsync/no_real_cloud_test.go`, `goNodeProblems`.

Una función de prueba que pone `AllowRemote` y llama a `AnyAddressURL` pasa, aunque la dirección que usa sea `""` o
`client.DefaultAddress`. `NormalizeBaseURL("")` da la de la compilación, que en desarrollo es
`https://cloud.sicrat.com`. Lo mismo pasa con `service.Link(ctx, "", …)` en un `Service` con `AllowRemote`. El detector
también deja pasar estos casos, menos probables:

- `Setenv` con una constante en lugar del texto;
- en los guiones, una asignación partida en dos renglones.

**Lo demuestra** `TestRevisorDetectorMissesTheDefaultAddress` (`5a45b9a7`). Falla en los tres casos: dirección vacía,
`DefaultAddress` y vincular sin dirección.

**Corrección propuesta**, de más a menos sólida:

1. Una guarda en tiempo de ejecución en `client.New`: con `AllowRemote` y `testing.Testing()`, aceptar solo loopback o
   `0.0.0.0` (`remote_not_allowed` para lo demás). Así ninguna prueba de Go puede llegar a una nube real, la escriba
   como la escriba. Cubre también el servidor que arranca la prueba del `host`, que es el mismo binario de pruebas.
2. Además, o en su lugar: que el detector marque `DefaultAddress` y los textos vacíos como dirección o como argumento de
   `Link` y `clientFor` dentro de una función que pone `AllowRemote`.

##### R-6 · menor (consecuencia del diseño elegido) · Con la opción (a), un `mismatch` que ya se corrigió dentro de la época solo se quita empezando de nuevo

En la primera revisión escribí que dentro de una época un `mismatch` «no se corrige solo». **Eso fue demasiado
fuerte.** Puede corregirse de dos formas:

- la cuarentena se resuelve cuando llega una versión válida del mismo registro (contrato 8.6);
- un renglón que faltaba en la nube vuelve a viajar en cuanto cambia otra vez, por los disparadores de la tabla de
  salida.

En esos casos los cortes siguientes cuadran, pero con (a) el aviso sigue hasta una época nueva o hasta desconectar. Una
época nueva vuelve a subir todo el historial, y desconectar pide otra clave. Soporte no tiene otra forma de quitar un
aviso que ya no aplica. No es un defecto del código, que hace exactamente la regla decidida.

**Propuesta:**

- Por ahora, decirlo en la guía del dueño (Fase C) y en las notas de soporte: el aviso se queda hasta «Empezar de nuevo
  el envío».
- Si se quiere afinar después: que un `match` quite un `mismatch` de la misma época solo cuando sea del mismo tipo de
  corte (el diario después del diario, por ejemplo). Para eso habría que guardar el tipo, que hoy solo conoce el motor.

##### R-7 · menor (documento) · `docs/nube/ENVIO.md` todavía dice «tres columnas»

En `docs/nube/ENVIO.md:459`, la tabla de §11 dice «`TestStageN2Upgrade` (de 33 a 34: solo las tres columnas del corte
comparado…)». Ahora son cuatro.

#### Avisos (no son defectos)

- **Bases con la 0034 vieja.** El migrador compara la suma de comprobación de cada migración aplicada
  (`database/migrate.go`), así que una base que ya aplicó la versión anterior de la 0034 (sin la época) **no arranca**:
  da un error claro de migración. Hay que volver a crear las bases de desarrollo o de pruebas que la aplicaron, por
  ejemplo si la fase B conserva bases entre corridas. La instalación del propietario sigue en el esquema 33 y no se ve
  afectada.
- **Fase D.** Si la prueba contra la nube real usa un guion en `scripts/` u `ops/` que ponga `ADEL_CLOUD_ALLOW_REMOTE=1`,
  `TestNoAutomatedTestEnablesTheRealCloud` falla. Hay dos salidas:
  - poner la variable a mano en la terminal, como en la Fase G de la L1;
  - agregar una excepción explícita, con su motivo, a la lista de la prueba.

#### Pruebas de la segunda revisión (resultado real, sobre `a5c6c050` = `79e10e83` + mis pruebas)

- **Unitarias con `-race`** de `./internal/cloudsync/...`, `./internal/administration`, `./cmd/ad-el-pos-server`,
  `./internal/database` y `./internal/licensing`, sin contar mi prueba de R-5 (`-skip`): todos `ok`. Aprobaron
  `TestCheckpointResultInTheState`, `TestLegacyMismatchKeptOverPostLoadMatch`, `TestCheckpointSavedRightAway`,
  `TestNoAutomatedTestEnablesTheRealCloud`, `TestCloudRemoteDetector` y mis `TestRevisorLegacy…` y
  `TestRevisorMismatchLost…`.
- **Integración con `$SP/iso.sh $SP/wt-rev rev …`**, un paquete por invocación, en el clúster 55499:

  | Paquete                                                                                         | `=== RUN` | Resultado                                                                                                                                               |
  | ----------------------------------------------------------------------------------------------- | --------- | ------------------------------------------------------------------------------------------------------------------------------------------------------- |
  | `internal/cloudsync` (con `-skip` de mi R-5)                                                    | 74        | todas aprobadas, entre ellas `TestCheckpointInTheDatabase`, `TestPostgresStoreAndLock`, `TestRealEngineEndToEnd` y las dos `…SlowCloudNeverDelaysASale` |
  | `client`                                                                                        | 7         | todas aprobadas                                                                                                                                         |
  | `contract`                                                                                      | 27        | todas aprobadas                                                                                                                                         |
  | `engine`                                                                                        | 20        | 19 aprobadas; 1 omitida, `TestLongPauseBoundedMemory`, opcional                                                                                         |
  | `records`                                                                                       | 15        | todas aprobadas                                                                                                                                         |
  | `administration -run Cloud`                                                                     | 7         | todas aprobadas                                                                                                                                         |
  | `database`                                                                                      | 46        | todas aprobadas, entre ellas `TestStageN2Upgrade`                                                                                                       |
  | `cmd/ad-el-pos-server -run 'TestServerCommandDropsTheRemoteExceptions\|TestCloudRemoteAllowed'` | 2         | las dos aprobadas                                                                                                                                       |

  Ninguna base `adel_pos_test_rev*` quedó en 55499.

- **Revisiones de código Go.** `gofmt -l` vacío en todo `backend`. `go vet ./...` aprobó, también con
  `-tags=integration` en los paquetes tocados. `GOOS=windows GOARCH=amd64 go build ./...` y `go vet` de Windows de
  `cloudsync/...` y `cmd`, con y sin `integration`, aprobaron.
- **Mi prueba de R-5** (`TestRevisorDetectorMissesTheDefaultAddress`, `5a45b9a7`) falla como se esperaba en sus tres
  casos.
- **No corrí** la nube local ni Playwright: la fase B los está usando.

---

## Correcciones de la revisión (A1, 11/12/2026)

**Decisión del coordinador para R-1:** la opción (a) del revisor. Un corte que no cuadró se queda en la pantalla hasta un resultado de una época posterior, hasta vincular o hasta desconectar; un `match` de la misma época no lo borra. Motivo: los cortes cuentan todos los renglones en la misma instantánea, así que un `mismatch` es un error del programa que resuelve soporte (normalmente con «Empezar de nuevo el envío»); comparar el conjunto de tablas de cada corte obligaba a tocar más el motor. La consecuencia (R-6) se explica en la guía del dueño.

Hallazgos R-1 a R-4 de `$SP/doc-rev.md`. Árbol `$SP/wt-a1` avanzado sin fusión a `etapa-n2` `22e9bc9b` (`git merge
--ff-only`); commits `66f9fc93`, `c1643c59`, `0acabc92` y `79e10e83`. No se tocó nada de `desktop/e2e/` ni
`scripts/browser-tests.py` (fase B).

| Hallazgo                                                                  | Qué cambió                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| ------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| **R-1** (importante), opción (a) del revisor por decisión del coordinador | `0034_nube_pantalla.sql` (todavía no está en `main`: se ajustó sin otra migración): columna nueva `compared_checkpoint_epoch text` con la forma de época del contrato (`^[A-Za-z0-9._:-]{1,128}$`) y el `CHECK` pasa a «las cuatro o ninguna». `store.go`: `CheckpointEpoch` en `Load`/`Save`. `worker.go` (`noteCheckpoints`): `not_compared` no cambia nada; un `mismatch` reemplaza siempre; un `match` reemplaza a un `match` o a nada, **pero no a un `mismatch` de la misma época** (queda `cloud_checkpoint_mismatch_kept` en la bitácora); lo quita el primer resultado de una época posterior, o vincular/desconectar. Un lote con una época inválida no guarda su corte (`cloud_checkpoint_epoch_invalid`). La forma de `checkpoint` en `cloud/status` no cambia (`{result, at, id}`)                                                                                                                                                                    |
| **R-2** (menor)                                                           | `worker.go` (`sendBatch`): el resultado del corte se anota y, **si cambió, el estado se guarda enseguida** (`store.Save`: la misma transacción corta con `lock_timeout` 5 s, solo `app.cloud_state`, sin candado consultivo), **antes de `Engine.Accepted`**, que saca el lote de la cola. Así ni un fallo del guardado del final del ciclo ni una caída pierden un `mismatch`; si `Accepted` falla, el lote se reenvía y la nube responde lo que ya comparó, que no cambia nada. Si el guardado inmediato falla, queda en la bitácora y lo reintenta el del final del ciclo                                                                                                                                                                                                                                                                                                                                                                                       |
| **R-3** (menor)                                                           | `cmd/ad-el-pos-server/host_unix_integration_test.go`: `serverCommand` quita `ADEL_CLOUD_ALLOW_REMOTE` y `ADEL_LICENSE_ALLOW_REMOTE` del entorno heredado (`withoutRemoteExceptions`), con la prueba `TestServerCommandDropsTheRemoteExceptions`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| **R-4** (menor)                                                           | `internal/cloudsync/no_real_cloud_test.go` (nuevo): `TestNoAutomatedTestEnablesTheRealCloud` recorre las pruebas (Go, escritorio, Android, Rust), los paquetes de ayudas de prueba (`*test`), `scripts/`, `ops/`, `desktop/e2e`, `tests/` y `config/*.json`. Falla si alguno pone `ADEL_CLOUD_ALLOW_REMOTE` en `1` (en Go con el árbol de sintaxis: `Setenv`, una entrada `NOMBRE=1`, un mapa; en lo demás por renglón sin contar comentarios: `export`, `env=`, `environ[...]`, objetos), salvo `TestServerCommandDropsTheRemoteExceptions` (lista con su motivo), o si una función de prueba de Go pone `AllowRemote` (con cualquier valor que no sea `false`) sin la dirección de la nube simulada (`AnyAddressURL`) o escribiendo una dirección que no es de loopback. `TestCloudRemoteDetector` comprueba que el detector encuentra los casos malos y deja pasar los buenos. Se comprobó a mano que falla con un guion y una prueba sembrados (y se quitaron) |
| Documentos                                                                | Texto de la 0034, `docs/nube/ENVIO.md` (§1, §7 «El resultado», §8 la variable, §11 las pruebas) y `docs/API_V1.md` (`checkpoint`) con la regla nueva                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |

Pruebas nuevas o cambiadas: `TestCheckpointResultInTheState` (rehecha con la regla nueva: el `match` de la misma época
no quita el `mismatch`, el `mismatch` nuevo sí, la época nueva lo conserva hasta su primer resultado, un `match` de la
época nueva lo quita y un `match` reemplaza a un `match`); `TestLegacyMismatchKeptOverPostLoadMatch` (el caso del
revisor: el corte del historial anterior en `mismatch` y el posterior a la carga en `match` en el mismo ciclo → queda
`mismatch`; después la época nueva por soporte lo conserva y sus cortes, que cuadran, lo quitan);
`TestCheckpointSavedRightAway` (falla el guardado del final del ciclo / falla el inmediato: el `mismatch` queda
guardado; el guardado inmediato ocurre antes de `Accepted`); `TestCheckpointInTheDatabase` y `TestPostgresStoreAndLock`
(con la época, en PostgreSQL; un corte sin época o con una época inválida no se guarda); `TestStageN2Upgrade` (cuatro
columnas y sus `CHECK`). Las dos pruebas del revisor (`705bf171`), copiadas sin cambios en un archivo temporal, **pasan**
con la corrección (el archivo se quitó; no se fusionó).

**Pruebas de las correcciones (resultado real, 11/12/2026):**

| Prueba                                                                                                                                                                   | Resultado                                                                                           |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | --------------------------------------------------------------------------------------------------- |
| `gofmt -l backend`, `go vet ./...`, `go vet -tags=integration` (cloudsync/…, administration, database, cmd), lo mismo con `GOOS=windows` y `GOOS=windows go build ./...` | **ok**                                                                                              |
| `go test -race -count=1` de `cloudsync/...`, `cmd/ad-el-pos-server`, `administration`, `database`, `licensing`                                                           | **ok**, los 9 paquetes con pruebas                                                                  |
| `go test -race -tags=integration ./cmd/ad-el-pos-server -run TestServerCommandDropsTheRemoteExceptions`                                                                  | **ok**                                                                                              |
| `iso.sh … ./internal/cloudsync`                                                                                                                                          | **ok**, 43 PASS (con las nuevas y `TestRealEngineEndToEnd`, `TestCheckpointInTheDatabase`)          |
| `iso.sh` de `cloudsync/engine`, `records`, `contract` y `client`                                                                                                         | **ok**: 19 PASS + 1 SKIP (la medición opcional), 5, 27 y 7                                          |
| `iso.sh … ./internal/database`                                                                                                                                           | **ok**, 32 PASS, entre ellas `TestStageN1Upgrade` y `TestStageN2Upgrade` (cuatro columnas)          |
| `iso.sh … ./internal/administration -run Cloud`                                                                                                                          | **ok**, 7 de 7                                                                                      |
| Las dos pruebas del revisor (`705bf171`) en un archivo temporal                                                                                                          | **pasan** con la corrección (el archivo se quitó)                                                   |
| `TestNoAutomatedTestEnablesTheRealCloud` con un guion y una prueba sembrados a mano                                                                                      | **falla** como debe, con los dos renglones; sin ellos, pasa (se quitaron)                           |
| `./scripts/dev.sh format` y `format-check`                                                                                                                               | **ok**                                                                                              |
| `nube-local-e2e.py --escenarios vincular,desvincular`                                                                                                                    | **No se corrió**: 55720 estaba ocupado (el clúster de la nube local, que usa otra fase); no se tocó |

Ninguna base `adel_pos_test_r1*` quedó en 55499. Registros en `$SP/logs-a1/rev-*`.

### Uniones del coordinador (11/12/2026)

- **Fase B** (`etapa-n2-b`, `06ee7341`) fusionada en `etapa-n2` (`d6b07640`). Después, a propuesta de B, la sección de
  avisos de la pantalla se llama «Avisos de la conexión» (`6edb51d6`): la pila de avisos de la aplicación ya usa el
  nombre accesible «Avisos». Vitest 118 archivos y 1 144 pruebas; `format-check` aprobado.
- **Correcciones R-1 a R-4** (`etapa-n2-a1`, `79e10e83`) fusionadas en `etapa-n2` (`4c7c194c`) después de la segunda
  revisión; sobre la fusión, `go test -race` de `cloudsync/...`, `cmd/ad-el-pos-server` y `database`, `sync --check` y
  `format-check` aprobados.
- **R-5 y R-7** (menores) van en un ajuste aparte de A1; **R-6** en la guía del dueño (Fase C).

### Ajuste de la segunda revisión (A1, R-5 y R-7)

Árbol avanzado sin fusión a `etapa-n2` `4c7c194c`; commits `91fc054e` (R-5) y `72463cf8` (R-7). No se tocó la 0034
ni el envío.

- **R-5 (menor).** `client/client.go`: con `AllowRemote` **dentro de una prueba de Go** (`testing.Testing()`, en la
  variable `insideGoTest` para poder probarlo), `client.New` solo acepta loopback o `0.0.0.0`/`::` (`hostAllowed`; lo
  demás, `remote_not_allowed` sin conectarse) y la conexión usa `loopbackOrUnspecifiedOnly`. Un servidor de verdad
  (`serve`, el servicio, la instancia de la Fase D con `ADEL_CLOUD_ALLOW_REMOTE=1`) no es un binario de `go test`: no
  cambia nada para él. El detector de R-4 marca además, en una función que pone `AllowRemote`, `DefaultAddress` /
  `DefaultAddressValue` y la dirección vacía en `BaseURL`, `Link`, `clientFor`, `NormalizeBaseURL` o `CheckLinkInput`.
  Prueba nueva `TestAllowRemoteInsideGoTests` (`client`, interna: solo arma clientes, sin ninguna petición, y está en la
  lista de excepciones del detector con su motivo): dentro de una prueba se niegan la dirección de la compilación,
  `192.0.2.10`, un nombre y `127.0.0.1.nip.io`, y se aceptan loopback y `0.0.0.0`; simulando un servidor de verdad se
  aceptan todas; sin `AllowRemote`, `0.0.0.0` sigue negada. Los tres casos de `TestRevisorDetectorMissesTheDefaultAddress`
  (`5a45b9a7`) están en `TestCloudRemoteDetector`, y la prueba del revisor, copiada sin cambios en un archivo temporal
  (ya fuera del árbol), **pasa**, igual que sus dos de R-1 y R-2.
- **R-7 (menor, documento).** `docs/nube/ENVIO.md` §11: «cuatro columnas del corte comparado, con su época»; §8 y §11
  explican la guarda de R-5. No queda otra mención a tres columnas ni a «un `match` quita el `mismatch`».
- **R-6** (consecuencia del diseño): sin cambio de código; es para la guía del dueño (Fase C).

Pruebas (resultado real): `gofmt` limpio; `go vet ./...` y con `-tags=integration` (cloudsync/…, cmd); Windows `go
build ./...` y `go vet` (con y sin `integration`): **ok**. `go test -race -count=1 ./internal/cloudsync/...
./cmd/ad-el-pos-server/`: **ok** (6 paquetes con pruebas); `TestServerCommandDropsTheRemoteExceptions` con
`-tags=integration`: **ok**. `dev.sh format` y `format-check`: **ok**.

Fusionado en `etapa-n2` (`a1fea8af`); sobre la fusión, `go test -race` de `cloudsync/...` y `cmd/ad-el-pos-server`, `go vet` y la compilación de Windows aprobados.

---

## Fase C · La guía del dueño y la documentación (11/12/2026)

Árbol `$SP/wt-c`, rama `etapa-n2-c` desde `etapa-n2` `5b7f6c7e`; último commit `7b723d74`. **Solo documentos**
(Markdown): sin código, sin `docs/etapas/`, `contracts/nube/v1/` ni `docs/nube/INTEGRACION.md`. Sin datos reales ni
secretos; no se abrió `~/.adel-pos-dev/licencias-prueba.txt`; ningún servidor real ni la nube local.

### Qué se hizo

| Commit     | Qué                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
| ---------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `f4e3b055` | **`docs/REPORTES_EN_LINEA.md`** (nuevo), para el dueño, con las palabras de la pantalla: 1 qué datos suben (el aviso tal cual, lo que también sube y que nunca suben contraseñas ni PIN); 2 antes de empezar (la clave de 24 horas y un solo uso, internet en la computadora principal, la licencia, el permiso); 3 conectar (paso a paso y los rechazos con qué hacer); 4 qué muestra la pantalla; 5 cada aviso y qué hacer (la hora, registros no leídos, el corte que no cuadró —se queda hasta que soporte lo resuelva o hasta desconectar, R-6—, el envío detenido con sus textos, el retrasado); 6 sin internet, restaurar un respaldo, cambiar de computadora, dejar de pagar; 7 desconectar (y «Desconectar solo en esta computadora»); 8 «Empezar de nuevo el envío»; «Pendiente de comprobar»                                                          |
| `e3ff70c0` | **`docs/API_V1.md`**: la capacidad con `notice_version` y `checkpoint`; la pantalla y la guía; los **155 s** del escritorio (`CLOUD_TIMEOUT_SECONDS`) y del puente; «Subiendo historial» en lugar de «Cargando historial»; el corte guardado enseguida (R-2); Go acepta cualquier versión bien formada y la pantalla siempre manda la dirección; «Desconectar solo en esta computadora» (N2-D9) y «Empezar de nuevo el envío»; la L2 ya no dice que el envío «será de otra etapa». **`docs/nube/ENVIO.md`**: encabezado (servidor 0.21.0 al terminar la etapa, la guía), §1 (la pantalla ya existe; filas de la 0034 y de la pantalla en «Las piezas»), §7 (la consecuencia R-6), §10 (la versión del aviso y el plazo de 155 s), §11 (las pruebas de la pantalla y `ADEL_NUBE_LOCAL`/`ADEL_BROWSER_CLOUD_DIR`/`ADEL_BROWSER_CLOUD_SHOTS`), §14 (la N2 en curso) |
| `6cc75105` | **`CLAUDE.md`**: encabezado (la revisión de la N2; la N1 pasa a «La etapa anterior» y la L2 se conserva como «Antes, la L2»), §3 (el corte en el estado; bullet «Etapa N2»: `notice_version`, `checkpoint`, `ADEL_CLOUD_ALLOW_REMOTE` solo con `test_mode`, Rust 155 s, **ningún lock nuevo: el siguiente libre sigue siendo 7820148313**), §4 (cloudsync, la 0034 y la siguiente 0035, `pages/cloud/` y `services/cloud.ts`, `api.rs`, la especificación y `cloud-flow.ts`, `browser-tests.py`, `REPORTES_EN_LINEA`, `ETAPA_N2_AVANCE` y la especificación N2), §5 (`ADEL_NUBE_LOCAL`, `ADEL_BROWSER_CLOUD_DIR`, `ADEL_BROWSER_CLOUD_SHOTS`, `ADEL_CLOUD_ALLOW_REMOTE` y los puertos de la nube local), §6 (bullet «Etapa N2»), §7 (bullet «Reportes en línea»)                                                                                                 |
| `8bb91912` | **`CLAUDE.md`**: §11–12 «Reportes en línea en la interfaz (etapa N2)» y «Reglas permanentes desde la etapa N2» (textos en `services/cloud.ts`, el aviso con su versión, los 155 s de Rust, el estado con moderación, R-1, la clave nunca impresa), §13–14 (fila N2 «En curso»), §15 (decisiones de la N2), §16, §18, §19 («Etapa N2 sin verificar y limitaciones»), §20 (la 0034 y la siguiente 0035; el plazo propio de una operación lenta). **`README.md`**: la guía en «Documentación»                                                                                                                                                                                                                                                                                                                                                                       |
| `7b723d74` | `./scripts/dev.sh format` (solo alineó tablas)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |

**No puse la versión 0.21.0 ni el `.pkg`** (Fase E): donde hacía falta dice «servidor 0.21.0 al terminar la etapa».

### Decisiones

- **N2-C-D1 · La guía dice todo lo que sube**, no solo lo del aviso: además, el catálogo, los nombres de usuario, los
  textos del personal y el historial del sistema anterior (guía de la nube 1.4 y §14). Motivo: el encargo pide «qué
  datos suben» y el aviso v1 (P1) no los nombra. No cambia el aviso ni su versión. Lo de quién ve los datos se deja como
  dice el aviso (P1); la guía de la nube 1.4 menciona también al personal que administra el servicio (anotado en §19).
- **N2-C-D2 · El encabezado de CLAUDE.md conserva las tres etapas** (N2, «La etapa anterior, N1» y «Antes, la L2»): la N1
  quitó la M1 al escribir la suya, pero el encargo pide no borrar lo de las etapas anteriores.
- **N2-C-D3 · Las variables de la N2 en §5** (la lista de variables y los puertos), con su detalle en §6: la L1 las había
  puesto solo en §6; el encargo pide §5.
- **N2-C-D4 · La guía no lleva número de versión**: «Desde la etapa N2 (servidor 0.21.0 al terminar la etapa)». La Fase
  E puede dejarlo como las otras guías («Desde la versión 0.21.0 (etapa N2)»).
- **N2-C-D5 · Lo deducido del código va en palabras prudentes**: en la computadora nueva «puede aparecer «Conectar de
  nuevo»» (el respaldo trae la vinculación anterior y la nube responde que el par nuevo no está vinculado); con una
  identidad nueva «hace falta una clave de conexión nueva»; «Reiniciar» del servidor «en Mantenimiento o reiniciando la
  computadora principal».

### Pruebas (resultado real)

| Prueba                                                                                                                                                                                  | Resultado                                                                             |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------- |
| `./scripts/dev.sh format`                                                                                                                                                               | **ok**; solo realineó tablas de `CLAUDE.md`, la guía y `ENVIO.md` (`7b723d74`)        |
| `./scripts/dev.sh format-check`                                                                                                                                                         | **ok** («All matched files use Prettier code style!», sin datos del sistema anterior) |
| `md5` de todos los archivos de `docs/etapas/` antes y después                                                                                                                           | **igual** (`31fcd4196da7c4225002c3e3bebba61e`)                                        |
| `go test -count=1 ./internal/apicontract/ ./internal/legacypkg/ ./internal/cloudsync/` y `./internal/administration -run 'Waiter\|Scope'` (leen `API_V1.md`, `README.md` y los guiones) | **ok** los cuatro                                                                     |
| Búsqueda de «época», «lote», «flujo» y «cuarentena» en la guía                                                                                                                          | **ninguna**                                                                           |

Cada afirmación de la guía se comparó con `desktop/src/services/cloud.ts`, `pages/cloud/*.tsx`,
`administration/cloud.go`, `cloudsync/view.go` y `react.go`, el contrato (§5.1, §5.4, §5.5, §7.2, §11.3–11.4, §14,
§15.3–15.5), la guía de la nube (§1, §6, §10, §13, §14) y el avance.

### No comprobado

- No se abrió la aplicación: la guía se comprobó leyendo el código y el avance, no en la pantalla.
- **El cambio de computadora de punta a punta** y la **identidad nueva** (que la nube responda al par nuevo que no está
  vinculado y la pantalla muestre «Conectar de nuevo»): deducido del contrato y del código, no probado.
- **Si con la función inactiva el dueño todavía puede consultar** lo que ya subió: es de la nube; la guía solo dice que
  lo ya subido se queda.
- **El aviso de la hora** sale con más de 24 horas de diferencia: es el umbral por omisión del contrato (§14), que la
  nube puede cambiar.
- **«Reiniciar»** de Mantenimiento en Windows (Fase W).
- **Para el coordinador**: después de las fases D y E, actualizar «Pendiente de comprobar» de la guía, la fila N2 de
  §13–14, el encabezado y §19 de `CLAUDE.md` (hoy dicen que faltan la D y la E).

Fusionada en `etapa-n2` (`caf49ca7`); sobre la fusión, `format-check` y `go test` de `apicontract` y `cloudsync` aprobados.

---

## Fase D · Prueba contra `cloud.sicrat.com` con el propietario (11/12/2026)

Lo hace el agente de la Fase D, con el árbol `$SP/wt-d` (rama `etapa-n2-d`, en `etapa-n2` `4c7c194c`: fases A y B y las
correcciones de la revisión) y **sin commits**: las herramientas y la instancia viven fuera del repositorio. Autorizado
por el propietario solo para esta fase (especificación §0 y §4), con una instancia de desarrollo separada del servicio
instalado.

### Reglas de la fase (cumplidas hasta aquí)

- **Los códigos** solo los lee `g.py` dentro de su proceso (como en la L1 y la L2): nunca se abrieron, imprimieron,
  copiaron ni escribieron. Aquí se nombra «la Mensual». **La Perpetua y la Prueba no se usan** (`g.py` solo acepta la
  Mensual).
- **La clave `CLD-…`**: la lee solo el programa que la pega en la pantalla (Parte 2); `g.py` y `scan.py` la buscan para
  redactarla si aparece. Nunca en la bitácora, capturas, informe ni avance.
- **Nunca se tocó** el servicio instalado (8181, 8443, 55432, `/Library/Application Support/AD-EL POS`), la hora de la
  Mac, el panel de licencias, el VPS ni el clúster 55710.
- **Solo datos sintéticos**: la base de la instancia es nueva (`adel_pos_test_n2d_*` del clúster aislado 55499).

### Instancia y binario

- **Binario**: `$SP/d/bin/ad-el-pos-server`, de desarrollo (sin etiquetas), compilado con el entorno de `$SP/env.sh`
  (Go 1.27.3 de `.tools`, `GOFLAGS=-mod=readonly`, `GOPROXY=off`) desde `$SP/wt-d`, commit
  **`4c7c194c3d4a7ea22c2bdeeced580ddc1596ad84`**. SHA-256
  `c5f3e7615426f2c53a24f244391cb877f8ddebbc6f69e18c333097f692f03b8d`. Dice versión 0.20.0 (la sube la Fase E).
- **Carpeta**: `~/.adel-pos-dev/instancias-n2/mensual` (0700), identidad **nueva** creada en el primer arranque
  (`server_id` `8eab346f-…`); las de la L1 y la L2 no se copiaron ni se tocaron.
- **Configuración**: `test_mode`, `license_server_url https://licensing.sicrat.com`, local `127.0.0.1:8411`, red
  `127.0.0.1:8412`, `allow_lan: false`, base `adel_pos_test_n2d_eade002710` en 127.0.0.1:55499 (rol `adel_app`).

#### Herramientas (en `~/.adel-pos-dev/instancias-n2/herramientas/`)

| Archivo       | Qué hace                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| ------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `levantar.sh` | Copia adaptada de la L2: `nueva`, `up` (base nueva, `migrate`, `prepare-setup`, `serve`), **`reiniciar`** (SIGTERM, espera a que salga y vuelve a arrancar con **la misma base**), `detener`, `arrancar`, `down` (borra la base) y `estado`. Opciones `--en-linea` (`ADEL_LICENSE_ALLOW_REMOTE=1`), `--nube` (`ADEL_CLOUD_ALLOW_REMOTE=1`) e `--intervalo` (`ADEL_TEST_CLOUD_INTERVAL`); sin opciones, `reiniciar` usa las del último arranque. Solo los puertos 8411/8412; quita del entorno las demás variables `ADEL_*`. Deja `arranques` con cada arranque y parada |
| `g.py`        | Copia adaptada de la L2: `setup`, `status` (con `server_id`, `license.cloud` y el texto de «Licencia»), `licinfo`, `activate mensual`, `refresh`, `deactivate`, `cloud-status`, `auditoria` (`license.*` y `cloud.*`), `esperar-arranque` y `raw`. Lee los códigos (y la clave, si existe) dentro del proceso, redacta toda salida y termina con error si encontrara uno. Salida en `$SP/d/resultados.jsonl`                                                                                                                                                            |
| `scan.py`     | Busca los códigos y la clave (sin mostrarlos) en archivos, carpetas y bases del clúster 55499                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| `resumen.py`  | Resumen corto en español de una línea de `g.py`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |

### Lo que se ejecutó contra los servidores reales (redactado)

Horas UTC del 11/12/2026.

| Hora     | Servidor               | Operación                                                                                                                                                                                                                                                                     | Respuesta                                                                                                                                                                                                                                                                                                    |
| -------- | ---------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| 15:08:19 | `licensing.sicrat.com` | Activar la Mensual (`license/activate`, `g.py activate mensual`), después de esperar 310 s desde el arranque (15:03:02) a que pasara el primer turno de la consulta automática, como en la L1 y la L2 (no hubo consultas automáticas: sin licencia no hay nada que consultar) | **409 `LICENSE_ACTIVATION_LIMIT`** (`details.transfer_available: true`), «La licencia ya está activa en otra computadora. Puedes transferirla a esta computadora.»; bitácora `license_server_error` `ACTIVATION_LIMIT`, intento 1; auditoría `license.activation_failed`. La instancia sigue `not_activated` |

#### Parte 1: la Mensual está activa en otra computadora (parada)

- La Fase 0 y la memoria daban la Mensual por **libre**: la L2 la liberó el 03/12/2026 (la bitácora de
  `~/.adel-pos-dev/instancias-l2/mensual` termina en `license_server_ok` `deactivate`, rev. 6, `revoked`; solo se leyó la
  bitácora, la identidad de la L2 no se usó). Entre el 03/12 y hoy **alguien la activó en otra computadora**: no se sabe
  cuál (puede ser el simulador de la nube, la instalación real o una prueba del propietario).
- **No se transfirió**: `license/transfer` le quitaría la activación a esa computadora, y eso no está autorizado. Lo
  decide el propietario (liberarla desde donde está, revocar esa activación en el panel, o autorizar la transferencia
  sabiendo qué computadora la pierde).
- La instancia quedó **detenida con su base** (`levantar.sh detener`): identidad `8eab346f-…`, `not_activated`, solo
  la configuración inicial (`setup`). Un respaldo automático de esa base sintética quedó en `mensual/backups/`.
- `scan.py` sobre `~/.adel-pos-dev/instancias-n2/`, `resultados.jsonl`, este fragmento, el estado y la base de la
  instancia: **ningún código** (3 códigos buscados; la clave aún no existe).
- **Decisión del propietario (11/12/2026, por el coordinador)**: la Mensual ya no se toca (sigue activa en la otra
  computadora) y **nunca se transfiere**. Primero indicó usar la Prueba (`g.py` se ajustó para aceptarla); enseguida el
  coordinador mandó **parar**: el propietario dará **una licencia nueva**. **La Prueba no se activó**: desde las
  15:08:19 no hubo ninguna otra llamada a `licensing.sicrat.com` y la instancia no se volvió a arrancar. `g.py` quedó
  sin ninguna licencia permitida hasta que llegue la nueva. La Perpetua nunca (está activa en la instalación real).
- **La licencia N2** (11/12/2026): el propietario dio una licencia nueva para esta prueba, en el archivo de códigos con el
  nombre `n2`. `g.py` solo acepta esa (`ALLOWED = {"n2"}`; la Mensual, la Prueba y la Perpetua no), y `scan.py` busca los
  cuatro códigos del archivo y exige que esté la línea `n2`.

| Hora     | Servidor               | Operación                                                                                                               | Respuesta                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| -------- | ---------------------- | ----------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| 15:33:23 | —                      | `levantar.sh arrancar … --en-linea --nube --intervalo 5s` (la misma base, sin licencia)                                 | La bitácora dice `license_remote_allowed_in_test_mode`, `cloud_test_interval_enabled` (5s) y **`cloud_remote_allowed_in_test_mode`**. Sin vincular no hay llamadas a la nube (el ciclo solo busca `cloud-link.json`, que no existe)                                                                                                                                                                                                                                                                                      |
| 15:38:42 | `licensing.sicrat.com` | Activar la licencia N2 (`g.py activate n2`), después de esperar 310 s desde el arranque (no hubo consultas automáticas) | **200, «Vigente»** (`state: active`), **rev. 1**, `subscription`/`monthly` (no es `trial`), **Plan elemental** (3 cajas / 3 meseros / 3 cocinas), `period_starts_at` y `issued_at` 11/12/2026 15:38:42Z, **vence 11/01/2027 15:38:42Z**, tolerancia 5 días, `environment: test`, `features: {}`. `license_id` **`8851c61d-…`**, `activation_id` `080257c2-…`. `license.cloud`: `{active: false, reason: not_in_features}` → «Licencia» dice «No incluido». Bitácora: `license_accepted` y `license_server_ok` `activate` |

- `vigente.lic`: `typ` `adelpos-lic+jws`, `kid` `adelpos-test-202611-1`, `schema_version` 1.1. `estado.json`: rev. 1
  aceptada; la última hora confiable sale del `server_time` (15:38:42Z).
- `GET cloud/status`: `not_linked`, `default_address` `https://cloud.sicrat.com`.
- `scan.py` sobre `~/.adel-pos-dev/instancias-n2/`, `resultados.jsonl`, este fragmento, el estado y la base de la
  instancia: **ningún código** (4 buscados).
- **Parte 1 terminada**: la instancia quedó **encendida** con `--en-linea --nube --intervalo 5s`, sin vincular, para
  que el propietario agregue `cloud` a la licencia N2 y cree la cuenta y la sucursal con su `license_id`.

### Parte 2 (11/12/2026): el propietario agregó `cloud` a la licencia N2, creó la cuenta y la sucursal y generó la clave (hacia las 15:42 UTC)

#### Paso 3 · «Buscar actualización» y la línea de la licencia

| Hora     | Servidor               | Operación                                                  | Respuesta                                                                                                                                                                                     |
| -------- | ---------------------- | ---------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 15:42:45 | `licensing.sicrat.com` | «Buscar actualización» (`license/refresh`, `g.py refresh`) | 200, **rev. 2**, `features: {cloud: true}`; `license.cloud`: `{active: true, reason: active, source: addon, until: 2027-01-11T15:38:42Z, grace_days: 5, grace_ends_at: 2027-01-16T15:38:42Z}` |

- **En la pantalla** (Playwright, `$SP/d/fase-d-paso3.spec.ts`, Chromium, terminal «Pantalla Fase D»): «Licencia» dice
  en «Reportes en línea» **«Agregado activo hasta el 11 de enero de 2027 a las 9:38 a.m.»** y «Reportes en línea» dice la
  misma línea («En tu licencia: …»; la prueba compara los dos textos). Sin vincular, la dirección viene escrita con
  `https://cloud.sicrat.com`. Capturas `paso3-licencia.png` y `paso3-reportes-sin-vincular.png`.
- Cómo corre la pantalla: el escritorio de `$SP/wt-d` compilado (`npm run build`) y servido con `vite preview` en
  127.0.0.1:1431; `$SP/d/playwright.config.ts` (sin capturas, trazas ni videos automáticos) con
  `desktop/e2e/native-driver.ts` contra la instancia (`installDriver` con `server` = 8411 y `terminal` = la credencial de
  «Pantalla Fase D», dada de alta con una invitación por `datos.py terminal-pantalla`: la página no comparte sesión con
  `g.py` ni `datos.py`, que usan la «Caja principal»). Las capturas tapan siempre el campo de la clave (`mask`).

#### Paso 4 · Datos sintéticos antes de vincular (N2-D11)

- **Historial anterior** (`datos.py historial`, 15:49:53–55): `legacy-synthetic` (32 664 bytes; la frase de paso al azar,
  nunca impresa; el paquete se borró después) importado con `import_package` de `scripts/nube-local-e2e.py` sobre la
  instalación limpia: 1 parte, analizado e importado en 1 s cada uno, **sin diferencias**. 1931 renglones: 1 lote, 240
  ventas, 503 renglones de venta, 242 cobros, 11 cancelaciones, 8 turnos, 7 retiros, 364 complementos, 33 cambios de
  cantidad, 12 descuentos, 2 gastos y 508 reconocimientos de venta.
- **Día con volumen** (`datos.py dia-grande 2000`, 15:50:00–15:51:20): `Restaurante.seed` (3 categorías, 3 productos, un
  área con 16 mesas), un turno con **2000 cuentas** (la mitad de mesa y la mitad para llevar; efectivo, débito, crédito
  y transferencia, algunas con pago parcial en efectivo y propina; 4 hilos, 80 s), un corte parcial y el cierre del turno.
- Antes de vincular la instancia tenía **16 446 registros** de los tipos del contrato (`datos.py conteos`,
  `$SP/d/conteos-antes.json`): suficientes para una carga inicial de 5 lotes.

#### Pasos 5 y 6 · Vincular desde la pantalla y reiniciar a media carga inicial

| Hora                  | Servidor           | Operación                                                                                                                                                                                                                         | Respuesta                                                                                                                                                                                                                                                                |
| --------------------- | ------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| 15:51:46.6            | `cloud.sicrat.com` | «Conectar» en la pantalla (Playwright `fase-d-paso5.spec.ts`): dirección `https://cloud.sicrat.com` (la que ya viene escrita), la clave pegada por el programa (nunca impresa; campo tapado en las capturas), «Entendido» marcado | 15:51:47.07 `cloud_linked` (`link_id` `f3f92ee6-…`, `cloud_active: true`); aviso «Sucursal conectada a ADEL POS Cloud: **AD-EL POS desarrollo — Pruebas**.»; «Conectado a AD-EL POS desarrollo — Pruebas». Auditoría `cloud.linked` de `admin` con `notice_version: "1"` |
| 15:51:47.4            | `cloud.sicrat.com` | Lote `live` 1 (1 registro)                                                                                                                                                                                                        | 200, `applied` 1, `duplicate: false`, `quarantined` 0, `excluded_columns_dropped` 0                                                                                                                                                                                      |
| 15:51:47.7            | —                  | **El vigilante** (`datos.py vigilar`, lee `app.cloud_state` cada 50 ms) vio la carga a medias (`history_sent_records` 3519 de 16 445, 1 lote `history` pendiente) y mandó `levantar.sh reiniciar` (SIGTERM, la misma base)        | El lote `history` 1 iba en camino: `cloud_unreachable` (`POST`, `network`) al apagar; `server_shutdown_complete` 15:51:47.77; arrancó otra vez a las 15:51:48.66 con la misma base y las mismas opciones. Quedó la pausa `network` de ese corte                          |
| 15:52:18.7–15:52:21.4 | `cloud.sicrat.com` | Al terminar la pausa: lotes `history` 1 a 5 (1 = **el mismo lote guardado**, reenviado)                                                                                                                                           | Los cinco 200: 3519, 2397, 4973, 4999 y 558 registros, todos `duplicate: false`, `applied` = registros, `quarantined` 0, `excluded_columns_dropped` 0. El último trajo el corte de control: **`match`** (`ede145e7-…`, 15:52:21.5)                                       |
| 15:52:21.5            | `cloud.sicrat.com` | Lote `live` 2 (1 registro)                                                                                                                                                                                                        | 200, igual que arriba                                                                                                                                                                                                                                                    |

- **Sin perder ni duplicar**: `history` con secuencias **1–5 seguidas** y `live` 1–2, ninguna repetida, ningún
  `duplicate: true`; 16 446 registros aplicados en el historial (uno más que el `total_records` de la carga, 16 445: el
  corte de control que viaja en el último lote, deducido de `ENVIO.md` y no comprobado aparte). La nube dice lo mismo en
  `remote.data.streams` de `cloud/status`: `history` con `last_sequence` 5 y `sent_records` 16 445 = `total_records`;
  `quarantined_records` 0. Ni `cloud_batch_records_rejected` ni `cloud_checkpoint_mismatch` en la bitácora.
- **Lo que mostró la pantalla** (`$SP/d/paso5-pantalla.json`): «Subiendo historial: 0 %» con «Enviando los datos…»
  (15:51:48.0) → **«Subiendo historial: 21 %» con «No hay conexión con ADEL POS Cloud. Los datos esperan y se enviarán
  solos.»** (15:51:51, el reinicio y su pausa) → «Subiendo historial: 66 %» con «Enviando…» (15:52:21.7) → **«Historial
  completo»** y **«Al día: todo lo registrado ya está en ADEL POS Cloud.»** (15:52:23.7). La sesión de la página siguió
  después del reinicio (no pidió entrar otra vez). «Función en la nube: Activa hasta el 11 de enero de 2027 a las 9:38
  a.m.»; sin avisos.
- **Observaciones (no son defectos)**:
  - `history_sent_records` sube cuando el lote se arma y se guarda, no con su `200`: el vigilante disparó con el
    primer lote **en camino**, así que el reinicio cortó una petición a la nube y el mismo lote se reenvió después (la
    nube no lo había aplicado: `duplicate: false`). No hubo reinicio con un lote ya aceptado y otros por armar.
  - Tras el reinicio la pausa `network` guardada (espera creciente de N1) retrasó el envío unos 30 s y la pantalla dijo
    «No hay conexión» mientras tanto, lo que es fiel al estado.

#### Paso 7 · El día de operación en vivo (después de vincular)

`datos.py dia-vivo` (15:53:01–03), un turno nuevo: mesa 1 en efectivo con propina; mesa 2 con efectivo parcial y
débito con propina; para llevar en efectivo con devolución de 20; mesa 3 con descuento, cargo y crédito con propina; para
llevar con transferencia; **`item.cancelled`** (mesa 4: 1 refresco cancelado por unidades); **`item.modified`** (mesa 5:
hamburguesa doble de 4 a 3); **`account.cancelled`** (mesas 6 y 7 unidas, la cuenta cancelada); ingreso de caja 200 y
retiro 150; un corte parcial y el **cierre del turno (corte de caja)**. Todo viajó en el lote `live` 3 (15:53:07.4: 200,
75 registros, `applied` 75, `quarantined` 0, `excluded_columns_dropped` 0); al día otra vez a las 15:53:17.

#### Paso 8 · Comprobaciones

- **Bitácora** (`datos.py bitacora`, `$SP/d/bitacora-paso8.txt`): 8 lotes aceptados, todos con `quarantined` 0 y
  `excluded_columns_dropped` 0; `live` 1–3 (77 registros) e `history` 1–5 (16 446), sin huecos ni repetidas ni
  `duplicate: true`. **Cero** líneas `ERROR` en toda la bitácora de la instancia; los únicos avisos son los de las
  opciones de prueba (`*_remote_allowed_in_test_mode`, `cloud_test_interval_enabled`), el `ACTIVATION_LIMIT` de la Mensual
  y el `cloud_unreachable` del lote cortado por el reinicio.
- **`cloud/status`** (15:53:35): `up_to_date`; `history` completo (100 %, 16 445 de 16 445); `pending_batches` 0 y 0;
  `pause`, `stopped`, `last_error`, `identity` y `remote_error` nulos; `clock.warning: false`; `quarantined_records` 0;
  `delayed: false`; `license.delivered: true`; **`checkpoint: {result: match, id: ede145e7-…}`**; `cloud` de la nube
  activo (`addon`… hasta el 11/01/2027, `license_revision` 2).
- **La pantalla** (`fase-d-paso8.spec.ts`): «Conectado a AD-EL POS desarrollo — Pruebas», «Al día…», «Historial
  completo», «Última sincronización: 11 de diciembre de 2026 a las 9:53 a.m.», sin pendientes y **sin avisos**.

**Conteos por tipo de registro de la instancia** (`datos.py conteos`: los renglones vigentes de cada tipo del contrato,
lo que la nube debe tener; `$SP/d/conteos-final.json`), para compararlos con `admin registros`:

| Tipo                    | Registros | Tipo                      | Registros |
| ----------------------- | --------: | ------------------------- | --------: |
| establishment           |         1 | restaurant_accounts       |      2008 |
| inventory_settings      |         1 | sales_recognitions        |      3517 |
| payment_settings        |         1 | payments                  |      2208 |
| establishment_features  |         3 | payment_refunds           |         1 |
| users                   |         5 | account_adjustments       |         2 |
| roles                   |         7 | account_cancellations     |         1 |
| devices                 |         2 | cash_shifts               |         2 |
| registers               |         1 | cash_movements            |      2209 |
| restaurant_areas        |         2 | cash_operations           |         2 |
| restaurant_tables       |        31 | cash_shift_closures       |         2 |
| catalog_categories      |         7 | restaurant_item_versions  |      4515 |
| catalog_products        |        23 | cash_shift_reports        |         4 |
| catalog_variants        |         1 | inventory_warehouses      |         1 |
| catalog_price_lists     |         1 | inventory_units           |         6 |
| payment_methods         |         5 | unit_cancellation         |         6 |
| discount_reasons        |         5 | open_accounts             |         1 |
| account_cancel_reasons  |         4 | legacy_import_batches     |         1 |
| cash_expense_categories |         4 | legacy_sales              |       240 |
| legacy_sale_lines       |       503 | legacy_payments           |       242 |
| legacy_cancellations    |        11 | legacy_cash_shifts        |         8 |
| legacy_cash_withdrawals |         7 | legacy_line_complements   |       364 |
| legacy_quantity_changes |        33 | legacy_discounts          |        12 |
| legacy_cash_expenses    |         2 | legacy_sales_recognitions |       508 |

En cero: `takeaway_deliveries`, `account_adjustment_voids`, `payment_authorizations`, `cash_closure_comments` y los
cuatro de inventario (`inventory_categories`, `inventory_items`, `inventory_stock`, `inventory_stock_levels`). Total
16 520. `ledger_checkpoint`: al menos el corte `ede145e7-…` (`match`). Enviado en total: 16 523 registros en 8 lotes.

#### Capturas (`$SP/capturas-d/`, Chromium, tema claro, el campo de la clave tapado)

`paso3-licencia.png`, `paso3-reportes-sin-vincular.png`, `paso5-listo-para-conectar.png`, `paso5-conectada.png`,
`paso6-subiendo-historial.png` («Subiendo historial: 0 %»: la primera vez que la pantalla lo mostró),
`paso6-historial-completo.png`, `paso6-al-dia.png` y `paso8-al-dia-despues-del-dia-en-vivo.png`.

#### Defectos

- **De la nube**: ninguno visto; todo como dice el contrato.
- **De AD-EL POS**: ninguno.

#### No comprobado (hasta el paso 8)

- Lo que tiene la nube por dentro (`admin registros`, `admin cuarentena`, `admin alertas`): lo confirma el propietario en
  el VPS (paso 9). El identificador (UUID) de la sucursal no sale en `cloud/status`: allí solo están el `link_id`
  `f3f92ee6-755c-4383-95fc-eaf5cf026e47`, la cuenta «AD-EL POS desarrollo» y la sucursal «Pruebas».
- Un reinicio con un lote del historial ya aceptado y otros por armar (el vigilante cortó el primero en camino).
- La pantalla en WebKit (solo Chromium).

#### Paso 9 · Confirmación del propietario en el VPS (11/12/2026, por el coordinador)

- `admin registros` de la sucursal «Pruebas»: **16 522 registros vigentes**, 0 borrados, 0 «ya no están en el POS». La
  diferencia con los 16 520 de la tabla son los **2 `ledger_checkpoint`** que la nube cuenta como tipo; todos los demás
  tipos que se ven coinciden con la tabla. El lote del historial anterior aparece «vigente» con **1 930 filas** (los 11
  tipos `legacy_*` suman 1 930).
- `admin cuarentena` y `admin alertas`: el propietario **no los mandó todavía** (no comprobado desde aquí).

### Parte 3 (11/12/2026)

| Hora       | Servidor               | Operación                                                                                                                                                                                                                                              | Respuesta                                                                                                                                                                                                                                                                                                    |
| ---------- | ---------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| 15:55:54   | `licensing.sicrat.com` | Consulta automática de la licencia (la instancia, sola)                                                                                                                                                                                                | 200, `refresh`, `active`, rev. 2                                                                                                                                                                                                                                                                             |
| 16:05:27.6 | `cloud.sicrat.com`     | **«Desconectar» en la pantalla** (`fase-d-paso10.spec.ts`): el diálogo «Desconectar esta sucursal» («Dejarás de enviar datos. Los que ya subieron se quedan en la nube. Para volver a conectar necesitarás una clave nueva.») y su botón «Desconectar» | 200: aviso «Sucursal desconectada de ADEL POS Cloud. Los datos que ya subieron se quedan en la nube.»; vuelve «Conectar esta sucursal» con «Entendido» sin marcar. Bitácora `cloud_unlinked` (`cloud_unlinked: true`, `already: false`); auditoría `cloud.unlinked` (`force: false`, `cloud_unlinked: true`) |
| 16:06:05   | `licensing.sicrat.com` | **Liberar la licencia N2** (`license/deactivate`, `g.py deactivate`)                                                                                                                                                                                   | 200, **rev. 3, `revoked`/`deactivated`** (el cierre firmado, guardado en `identity/licencia/vigente.lic`); `license.cloud` → `license_revoked`, «Licencia» dice «No incluido». Bitácora `license_accepted` y `license_server_ok` `deactivate`                                                                |

- **Paso 10, ya no envía**: `cloud/status` dice `not_linked`, `linked: false`, `cloud_url: null`, sin `link` ni lotes
  pendientes; `cloud-link.json` se borró; la salida y los lotes quedaron vacíos (la época se conserva, como dice
  `API_V1.md`). En los 30 s siguientes, con ciclos cada 5 s, no hubo ninguna línea `cloud_*` en la bitácora. Capturas
  `paso10-desconectar-confirmacion.png` y `paso10-desconectada.png`.
- **Paso 11, libre**: el servidor de licencias firmó el cierre (rev. 3, `deactivated`). Que la activación quedó libre
  en el servidor se deduce de ese cierre firmado; no se comprobó activándola en otro lado.
- **Paso 12 (por ahora)**: la instancia quedó **detenida con su base** (`levantar.sh detener`; por indicación del
  coordinador no se usó `down`) y la vista previa del escritorio (1431) apagada; 8411, 8412 y 1431 libres. Falta
  `levantar.sh down` cuando lo diga el coordinador; la identidad se queda en `~/.adel-pos-dev/instancias-n2/mensual`.
- `scan.py` final sobre `~/.adel-pos-dev/instancias-n2/`, `$SP/d/`, `$SP/capturas-d/`, este fragmento, el estado y la
  base de la instancia: el único archivo con un secreto es **`~/.adel-pos-dev/instancias-n2/clave-cld`**, el que dejó el
  coordinador con la clave (ya gastada: es de un solo uso). Se puede borrar.

#### Lo que quedó en la nube (para que decida el propietario)

- La cuenta **«AD-EL POS desarrollo»** y su sucursal **«Pruebas»** (creadas por el propietario con la licencia N2,
  `license_id` `8851c61d-…`), ya **desconectada** (vinculación `f3f92ee6-…` cerrada por la nube). Conserva lo recibido:
  16 522 registros vigentes (la carga inicial con el historial anterior sintético y el día de 2000 cuentas, y el día en
  vivo), todos sintéticos, de la instalación `8eab346f-…`, época `35450c62-…`.
- **Le toca al propietario**: quitar `cloud` de la licencia N2 en el panel si no lo quiere dejar (la licencia ya está
  liberada, rev. 3), y decidir si borra la cuenta y la sucursal de prueba.

#### Defectos

- **De la nube**: ninguno. **De AD-EL POS**: ninguno.

#### No comprobado (al cierre)

- `admin cuarentena` y `admin alertas` del VPS (no llegaron); lo demás de la nube por dentro lo confirmó el propietario
  con `admin registros`.
- Un reinicio con un lote del historial ya aceptado y otros por armar (el vigilante cortó el primero en camino).
- Que la licencia N2 quedó libre, comprobado activándola en otra instancia (solo el cierre firmado).
- La pantalla en WebKit (solo Chromium).

### Cierre de la Fase D (coordinador, 11/12/2026)

- **El propietario confirmó en el VPS** también `admin cuarentena` («No hay registros en cuarentena sin resolver.») y
  `admin alertas`: una sola sin atender, `link_created` (informativa: la vinculación de la instancia `8eab346f-…`, con
  `replaced: false` y `app_version` 0.20.0, porque el binario de la instancia es de antes de subir la versión). Ninguna
  alerta de corte que no cuadró ni de columnas descartadas.
- La base de la instancia se borró (`levantar.sh down`); la identidad sigue en `~/.adel-pos-dev/instancias-n2/`. El
  archivo con la clave de conexión (ya gastada) se borró.
- Queda en la nube la cuenta «AD-EL POS desarrollo» con la sucursal «Pruebas» (desconectada, 16 522 registros
  sintéticos); quitar `cloud` de la licencia N2 y borrar la cuenta y la sucursal lo decide el propietario.

---

## Fase E · Versión 0.21.0 y regresión completa (11/12/2026)

Árbol `$SP/wt-e`, rama `etapa-n2-e`, sobre `etapa-n2` `c0c7c70d` (las fases A, B y C y las correcciones de la revisión).
Un solo commit propio, la versión; la regresión corrió una sola vez sobre él (`b4349416`: servidor **0.21.0**, esquema
**34**). Registros en `$SP/logs-e/`; guiones en `$SP/e-scripts/` (`go-unit.sh`, `go-int.sh`, `count-int.sh` y
`e2e.sh`); Playwright con el arnés de la Fase B (`$SP/pw-iso.py --nube`: Go compartido 8611, limpio 8612, sin activar
8613, simulador de licencias 8614 y vista previa 8615, bases `adel_pos_test_n2b_*` en el clúster aislado 55499); la
prueba contra la nube local, Go en 8730 y licencias en 8739 (loopback sin nadie). Etiqueta de la integración: `e`
(bases `adel_pos_test_e_*`).

### Qué se hizo

| Commit     | Archivos                                                                                                                                                         | Qué                                                                                                                                                                                                                                                                                                                                                                                   |
| ---------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `b4349416` | `config/product.json`, `metadata.json`, `desktop/src/generated/product.json`, `package.json`, `tauri.conf.json`, `Cargo.toml`, `package-lock.json`, `Cargo.lock` | `etapa N2 fase E: versión 0.21.0`. `config/product.json` a 0.21.0 y `./scripts/dev.sh sync`; a mano los dos lugares de `desktop/package-lock.json` y en `Cargo.lock` solo la entrada `ad-el-pos-desktop` (la otra `0.20.0`, la dependencia `muda`, no se tocó). `schema_version` sigue en 34 y `min_client_versions` sin cambio. `sync-metadata.mjs --check`: «Metadatos coherentes». |

Las demás `0.20.0` del repositorio no cambian: en las pruebas de Go son valores de prueba (`AppVersion` de los lotes y
del motor), `X-Client-Version` de `scripts/nube-local-e2e.py` es la versión de un cliente de prueba (mayor que el mínimo
0.10.0), el comentario de `desktop/src/services/cloud.ts` dice desde qué versión existe la capacidad, y los documentos de
etapas y avances son historia. `CLAUDE.md` lo actualiza el coordinador.

### Decisiones

- **N2-E-D1 · La versión en un commit aparte y la regresión sobre ese commit**, como la N1: ninguna suite corrió sobre
  otro código, y la regresión no cambió código (ni pruebas).
- **N2-E-D2 · La falla de Playwright de las uniones de la M1 no se corrige aquí.** Es una prueba de la M1 frágil por
  tiempos (abajo); el encargo prohíbe cambiar código de producto y la N2 no toca ese código. Se informa al coordinador
  con la causa y una corrección posible.

### Condiciones

Todo dentro de `caffeinate -di`, del **11/12/2026 09:48 al 11:09 de Monterrey** (la hora local de la Mac). **Con
corriente**: `pmset -g log` la muestra conectada desde las 09:44:09 (14 %) y sin cambio de fuente después (21 % a las
09:48, 81 % a las 10:30 y 98 % a las 11:01, cargando). La Mac **no se durmió**: ningún «Sleep», «Wake» ni «DarkWake»
después de las 08:19:37 (el último despertar, antes de empezar). Pantalla **desbloqueada** durante WebKit (`ioreg -n
Root -d1 -a` sin `CGSSessionScreenIsLocked` al empezar, 10:30, y al terminar, 10:59). **A la vez**: la integración
(09:53–10:28) con Playwright Chromium (09:56–10:26); WebKit y la prueba contra la nube local, cada una sola. En el mismo
clúster 55499 estaba la base de la Fase D, con su instancia en 8411/8412 detenida desde las 10:06 (ver abajo).

**Ningún servidor real.** Los Go temporales de Playwright tenían `test_mode: true` y `license_server_url` =
`https://127.0.0.1:8614` (el simulador `license-test`), y el arnés quita `ADEL_LICENSE_ALLOW_REMOTE` y
`ADEL_CLOUD_ALLOW_REMOTE`; la nube de la especificación nueva es la local (8720). El Go de la prueba contra la nube
local, `test_mode` con licencias en un puerto de loopback sin nadie (8739). `grep -r sicrat` (y `cloud_remote_allowed`)
en `$SP/logs-e/` —registros de todas las suites, de los seis Go temporales de Playwright, del simulador, de la API de la
nube local en cada corrida— y en la carpeta de trabajo de la prueba contra la nube local (`$SP/tmp-e-e2e/`): **ninguna
coincidencia**. No se tocó 55432, 8181, 8443, 55710 ni la instancia de la Fase D (8411/8412,
`~/.adel-pos-dev/instancias-n2/`, solo se leyó su bitácora de arranques para el aviso de abajo).

### Resultados

| Suite                                                                                                                                                                                                            | Motor     | Pruebas                                                                                                                                                                                                                           | Resultado                                                                                                                            | Tiempo                    |
| ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------ | ------------------------- |
| `contracts/nube/ORIGEN.md` y `contracts/licencias/ORIGEN.md` (la orden `sed … \| shasum -a 256 -c` de cada `ORIGEN.md`)                                                                                          | —         | 93 + 57 archivos                                                                                                                                                                                                                  | **93 OK y 57 OK**                                                                                                                    | < 1 s                     |
| Referencia de la nube (`go test -C contracts/nube/v1/reference -count=1 ./...`, `GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off`)                                                                                     | Go        | 1 paquete, 30 de primer nivel                                                                                                                                                                                                     | **ok**                                                                                                                               | 0,5 s                     |
| Verificador de licencias (`go run -C contracts/licencias/v1/verify . ../fixtures/vectors.json`, mismas variables)                                                                                                | Go        | 20 licencias, 17 negativos, 10 de revisión, 13 estados, 4 posesión, 3 `.licreq`; V1.1: 8 + 10 licencias, 6 negativos de funciones, 39 evaluaciones, 21 casos v1.0.0, 1 desbloqueo válido, 23 casos de desbloqueo y 1 de reintento | **OK**                                                                                                                               | 1 s                       |
| `format` (no cambió nada), `format-check` (con `check-legacy-data`, Prettier, `gofmt`, `cargo fmt`) y `sync-metadata.mjs --check`                                                                                | —         | —                                                                                                                                                                                                                                 | **Aprobados**; árbol sin cambios; md5 de los 24 `docs/etapas/*.md` igual antes y después                                             | 33 s, 26 s y < 1 s        |
| Go: `go vet ./...` y `-tags=integration`; `go test -race -count=1 ./...`; `GOOS=windows GOARCH=amd64` build, vet y vet `integration`; `TestProductionBuildFailsWithoutProductionKeys` (-v)                       | Go        | 45 paquetes con pruebas, **719** de primer nivel                                                                                                                                                                                  | **Aprobados**, 0 hallazgos y 0 fallas; la compilación de producción sigue fallando solo por las llaves (PASS, 1,2 s)                 | 77 s                      |
| Integración `database` (con `TestStageN2Upgrade`), `administration`, `catalog`, `operations`                                                                                                                     | Go + PG   | 32, 49, 38 y 45 (2 omitidas: mediciones)                                                                                                                                                                                          | aprobados                                                                                                                            | 50, 408, 35 y 982 s       |
| Integración `payments`, `reports` (2 omitidas), `designer`, `identity`, `apicontract`, `backupschedule`                                                                                                          | Go + PG   | 39, 37, 6, 9, 6 y 24                                                                                                                                                                                                              | aprobados                                                                                                                            | 4, 160, 29, 26, 61 y 13 s |
| Integración `reports/operational` (**10:20:46–10:21:35 de Monterrey**, fuera de la franja de 00:00 a 05:00)                                                                                                      | Go + PG   | 2 (1 omitida: medición)                                                                                                                                                                                                           | **aprobado**: `TestOperationalReports` con sus 16 subpruebas                                                                         | 49 s                      |
| Integración `cmd/ad-el-pos-server` (con `TestServiceHostOnMacOS`), `discovery` (1 omitida: mDNS), `legacyimport` (1 omitida: medición), `licensing`, `licenseseats`                                              | Go + PG   | 11, 8, 30, 104 y 10                                                                                                                                                                                                               | aprobados                                                                                                                            | 76, 6, 23, 31 y 11 s      |
| Integración `cloudsync/contract`, `cloudsync/records`, `cloudsync/engine` (1 omitida: medición), `cloudsync`                                                                                                     | Go + PG   | 27, 5, 20 y 43                                                                                                                                                                                                                    | aprobados (`TestOutboxExactWithConcurrentWriters`: 1191 confirmadas, 132 deshechas)                                                  | 9, 20, 65 y 32 s          |
| **Integración: los 20 paquetes de la tupla** de `scripts/database.py`, uno por invocación de `$SP/iso.sh`                                                                                                        | Go + PG   | **545** de primer nivel (537 aprobadas, 8 omitidas)                                                                                                                                                                               | **20/20 a la primera**                                                                                                               | ≈ 35 min (09:53–10:28)    |
| `scripts/macos-pkg/test-scripts.sh` (destino falso, sin root)                                                                                                                                                    | —         | 31 comprobaciones                                                                                                                                                                                                                 | **31 ok**, 0 fallas                                                                                                                  | 3 s                       |
| `tsc --noEmit` y `npm run build`                                                                                                                                                                                 | Node      | —                                                                                                                                                                                                                                 | aprobados                                                                                                                            | 14 s y 14 s               |
| **Vitest** (`npm test`)                                                                                                                                                                                          | Node      | 118 archivos, **1144** pruebas                                                                                                                                                                                                    | **0 fallas**                                                                                                                         | 29 s                      |
| `cargo test --locked --offline` (`CARGO_TARGET_DIR=$SP/cache/target-e`)                                                                                                                                          | Rust      | 125 aprobadas, 4 ignoradas                                                                                                                                                                                                        | **0 fallas**                                                                                                                         | 45 s                      |
| **Playwright, suite completa** (`pw-iso.py --nube`: Go compartido, limpio y sin activar, el simulador y la nube local), sin filtros                                                                              | Chromium  | 63 (51 especificaciones)                                                                                                                                                                                                          | **62/63**: falla `workflow-stagez-m1-unions` (de la M1, por tiempos; abajo); **`workflow-stagez-n2-cloud` corrió y aprobó** (51,8 s) | 29,4 min (09:56–10:26)    |
| `workflow-stagez-m1-unions` sola, tres veces (`--repeat-each=3`, el mismo arnés sin la nube)                                                                                                                     | Chromium  | 3                                                                                                                                                                                                                                 | **3/3**                                                                                                                              | 48,5 s (10:28–10:29)      |
| **Playwright, suite completa**, lo mismo                                                                                                                                                                         | WebKit    | 63 (51 especificaciones)                                                                                                                                                                                                          | **63/63** a la primera (`workflow-stagez-n2-cloud` 50,9 s; `m1-unions` aprobada)                                                     | 29,1 min (10:30–10:59)    |
| **Prueba contra la nube local** (`scripts/nube-local-e2e.py`, escenarios `vincular,dia,respaldo,historial,latencia,atraso,desvincular`, `--atraso-cuentas 1500`, binarios de `b4349416`, la nube local de la N1) | Go + nube | 7 escenarios                                                                                                                                                                                                                      | **«PRUEBA CONTRA LA NUBE LOCAL: TODO BIEN»**                                                                                         | 9,4 min (10:59–11:09)     |

Los números de pruebas de Go son las de primer nivel que lista `go test -list` con las mismas banderas (`-race`, y
`-tags=integration` en la integración); las subpruebas no se cuentan. Las omitidas son solo las opcionales de siempre:
las mediciones (`TestOperationalVolume`, `TestReportsVolumeMeasurement`, `TestStage9HLegacyReportsVolume`,
`TestLegacyImportVolume`, `TestStageN1TriggerCost` y `TestLongPauseBoundedMemory`), la impresora física
(`TestControlledCUPSPrinter`) y la búsqueda mDNS en vivo (`TestHoldAnnouncementForLiveSearch`). Contra la Fase H de la
N1: Go unitarias 707 → 719, integración 532 → 545, Vitest 116/1110 → 118/1144, cargo 124 → 125 y Playwright 62 → 63.

**La prueba contra la nube local pasó igual que en la N1** (solo datos sintéticos): los mismos conteos —1152 registros
vigentes después del día, 1153 después de restaurar el respaldo (11 marcados), 2022 con el historial sintético (8 años
que cuadran) y 10 712 después del atraso de 1500 cuentas—, cortes `match` (1, 2, 3 y 2), cuarentena 0 y columnas
descartadas 0 en cada escenario; vincular rechazó el otro entorno (`CLOUD_OTHER_ENVIRONMENT`) sin gastar la clave;
nube caída, al día en 30,5 s; lote repetido `duplicate`; desvincular detuvo el envío (`installation_unlinked`). Venta
medida (mediana / p95 / máximo, ms, sin otra suite a la vez): normal 24,9 / 31,0 / 68,6 (150), colgada 23,9 / 25,7 /
39,3, caída 24,1 / 47,6 / 97,4, lenta 26,0 / 54,4 / 94,7 y cortada 24,8 / 42,8 / 96,5 (30 cada una): ninguna venta
falló. Atraso: 1500 cuentas en 38,9 s con la nube caída, al día 56,2 s después de volver (7879 registros en 3 lotes
`live`; memoria 91 936 → pico 130 496 KiB). La API de la nube local anotó 129 peticiones en la corrida (55 desafíos, 35
lotes, 20 `health`, 16 `status`, 2 `links` y 1 `license`). Al terminar, `nube.sh reiniciar-base --si` («Base
adelcloud_local vacía y migrada») y `nube.sh detener`: clúster 55720 y API 8720 detenidos; ninguna base
`adel_pos_test_ff_*`, `adel_pos_test_e_*` ni `adel_pos_test_n2b_*` quedó en 55499; 8611–8615, 8720, 8721, 8730, 8731 y
8739 libres.

### Fallas y cómo se resolvieron

- **Playwright Chromium, `workflow-stagez-m1-unions.spec.ts:86` (prueba de la M1, paso «5b. Unir dos mesas ocupadas»,
  línea 325): frágil por tiempos, no es de la N2.** Esperaba en el diálogo «Unir Mesa 54 con…» el rechazo de Go («La
  Mesa 54 y la Mesa 58 tienen cuentas abiertas…»); en su lugar el diálogo se cerró y quedó una unión **en la pantalla**
  («Mesa 54 + 58 · 8 lugares · sin guardar», «La unión se guarda con el primer producto», en la captura de la falla; la repetición
  la borró al limpiar la carpeta de artefactos). Causa:
  `confirmJoin` (`desktop/src/pages/restaurant/OperationalPage.tsx:474`) toma el camino de la unión diferida cuando
  `request.start.account_count === 0`, y `request.start` es la Mesa 54 **del mapa en la pantalla**. La prueba, después
  de «Enviar solo a la Mesa 54» (paso 5a, que crea la cuenta de la Mesa 54), sale de la captura y abre «Unir con…» en
  seguida, sin esperar a que el mapa muestre la Mesa 54 ocupada; con la Mac cargada (la integración corría a la vez),
  el mapa todavía no tenía esa cuenta y el escritorio ni siquiera llamó a Go (el registro del Go compartido no tiene
  ningún `POST` con 409 después del del paso 5a, a las 10:24:58). Sola, tres veces seguidas: **3/3**; en WebKit, dentro
  de la suite completa: aprobada. La N2 no toca nada de esto: `git diff e31c312b..b4349416` de
  `desktop/src/pages/restaurant/`, `desktop/src/hooks/`, la especificación, `license-flow.ts` y
  `backend/internal/operations` está vacío. La regresión no cambió código. **Corrección posible (de la M1, para el
  coordinador):** en la prueba, antes de «Unir con…» del paso 5b, esperar a que el panel o el mapa muestren la Mesa 54
  ocupada (su cuenta); y, si se quiere blindar el producto, que `confirmJoin` mande a Go la unión cuando la mesa de
  inicio cambió desde que se abrió el diálogo (Go ya responde `TABLE_UNION_DEFERRED` cuando la mesa se liberó).
- Nada más falló: la integración (20/20), Vitest, cargo, WebKit y la prueba contra la nube local, a la primera.

### No comprobado

- **La falla de las uniones en `main`**: no se corrió `main` con la misma carga (la N2 no toca ese código: arriba);
  solo se comprobó que sola aprueba 3/3 y que en WebKit aprobó.
- **El lector del sistema anterior con Docker real** (`ADEL_TEST_DOCKER=1`): no se corrió (la N2 no toca el lector).
- **Android**: no es de esta regresión (la N2 no cambia `android/`, `android-core/` ni `cocina/`).
- **El `.pkg` 0.21.0** no se compiló aquí (lo arma el coordinador): solo sus scripts con destino falso.
- Las mediciones opcionales, la impresora física y la búsqueda mDNS en vivo (arriba).
- `./scripts/dev.sh sync --check` **no comprueba**: `dev.sh sync` ignora `--check` y escribe (no cambió nada); la
  comprobación es `node scripts/sync-metadata.mjs --check`, que sí corrió (y también dentro de `dev.sh test`).

### Para el coordinador

1. **La versión 0.21.0** está en `b4349416` (8 archivos, como la N1); `CLAUDE.md` no se tocó.
2. **Un solo hallazgo, y no es de la N2**: la prueba de Playwright de la M1 `workflow-stagez-m1-unions` (paso 5b) es
   frágil por tiempos con la Mac cargada (causa y corrección posible arriba). Decidir si se corrige en la N2 o se anota
   para después.
3. **`reports/operational` ya corrió fuera de la franja** (10:20 de Monterrey): `TestOperationalReports` aprobó con
   sus 16 subpruebas. Queda cerrado el pendiente de la N1.
4. **La base de la Fase D** `adel_pos_test_n2d_eade002710` ya no está en 55499: la carpeta de su instancia perdió el
   archivo `db-name` hacia las 10:14 (lo que hace `levantar.sh down`), después de que la Fase D la dejó conservada
   (10:06). Ninguno de los arneses de esta fase borra bases ajenas (`iso.sh` solo la suya `adel_pos_test_e_*`,
   `pw-iso.py` solo sus `adel_pos_test_n2b_*` y el guion de la nube local solo sus `adel_pos_test_ff_*`); confírmalo
   con la Fase D si no fue una orden tuya.
5. La nube local de la N1 quedó **vacía y detenida**.

---

## `.pkg` 0.21.0 (coordinador, 11/12/2026)

- **Cómo**: `./scripts/dev.sh build-macos-pkg` sobre una copia exacta (`git archive`) de `873635c2` (2 425 archivos; el
  código es el de `b4349416`, después solo cambió Markdown), en 119 s.
- **Resultado**: `desktop/src-tauri/target/release/bundle/macos-pkg/AD-EL POS_0.21.0.pkg`, **24 586 869 bytes**, SHA-256
  `6dbecd1710f292449c4c1befeec05235f8178792572d2f8be07484f57ad95f43`.
- **Comprobado**: servidor y aplicación 0.21.0; firma ad hoc verificada (`codesign --verify --deep --strict`); sin llaves
  privadas, `.lic`, `.unlock`, `vectors.json` ni archivos de prueba; ninguno de los códigos de licencia; el servidor
  lleva `https://cloud.sicrat.com` (la dirección de desarrollo) y no muestra `-tags` (compilación de desarrollo).
- **Al instalarlo**, el servidor respalda la base y aplica la 0033 y la 0034 (esquema 34). La sucursal no se conecta
  sola: para conectar su Mac real, el propietario activa `cloud` en su licencia, pide la clave y la conecta desde
  Configuración › Reportes en línea ([REPORTES_EN_LINEA.md](REPORTES_EN_LINEA.md)).
- **Lo instala el propietario** (parada: contraseña de administrador).
