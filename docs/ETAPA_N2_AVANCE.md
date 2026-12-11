# Etapa N2 — Pantalla «Reportes en línea» y prueba contra cloud.sicrat.com: avance

Especificación: [docs/etapas/ETAPA_N2_NUBE_PANTALLA.md](etapas/ETAPA_N2_NUBE_PANTALLA.md). Rama `etapa-n2`, creada desde
`origin/main` `e31c312b` (servidor 0.20.0, esquema 33, sin `.pkg`; meseros 0.5.0 y cocina 0.1.0, confirmados en
`config/product.json` y `CLAUDE.md`). Al terminar: servidor 0.21.0 con su `.pkg`; Android sin cambio.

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
