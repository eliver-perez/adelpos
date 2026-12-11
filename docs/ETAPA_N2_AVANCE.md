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
