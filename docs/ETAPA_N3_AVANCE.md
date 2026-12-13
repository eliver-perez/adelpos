# Etapa N3 — Conexión automática con ADEL POS Cloud: avance

Especificación: [docs/etapas/ETAPA_N3_NUBE_CONEXION_AUTOMATICA.md](etapas/ETAPA_N3_NUBE_CONEXION_AUTOMATICA.md) (el
propietario la dejó en `docs/`; se movió a `docs/etapas/` sin cambios, md5 `e31b11f8…`, en el primer commit de la
etapa). Rama `etapa-n3`, creada desde `main` `7fedabe6`: servidor 0.21.0, esquema 34, meseros 0.5.0 y cocina 0.1.0,
confirmados en `config/product.json` y `CLAUDE.md`. Al terminar: servidor 0.22.0 con su `.pkg`; Android sin cambio.

**Límite de agentes:** la especificación pide un máximo de 2 agentes a la vez (§0), y se respeta. Es más reciente que
el permiso del 02/12/2026 de usar más. Los subagentes no lanzan otros.

## Decisiones del coordinador sobre la Fase 0 (12/12/2026)

- **N3-D1 a N3-D22**: aceptadas como se proponen abajo.
- **P1 · El aviso sin destino (la clave)**: se usa **literal**, como dice la §3.1 («la primera frase se omite y el
  resto queda igual»). En la pantalla de la clave, el título «Conectar esta sucursal» da a qué se refiere «Al
  conectarla». No se pregunta al propietario: su redacción es explícita.
- **P2 · «Recuperar la conexión» en la Fase E**: se prueba el caso de verdad, en la instancia A de desarrollo y con
  datos sintéticos. Se respalda la base de A antes de vincular. Después de vincular se detiene A, se aparta su archivo
  de la vinculación y se restaura ese respaldo. La consulta debe decir `already_linked`, y entonces se presiona
  «Recuperar la conexión». Además va el paso de la guía 1 bis.6: «Desconectar», la consulta dice `ready` y se presiona
  «Aceptar y conectar» (N3-D21).
- **P3 · La transferencia de «n2»**: la autoriza la §6, paso 5. Suspender la cuenta (paso 6) se le pregunta al
  propietario en la Fase E.
- **N3-D23 · Cómo se acepta el aviso en los tres botones automáticos**: el botón es la aceptación (guía 1 bis.4). En
  «Recuperar la conexión» y «Pedir el cambio» el nombre del botón no dice «Aceptar», así que debajo del aviso va una
  línea «Al presionar «…» aceptas este aviso.». Con «Aceptar y conectar» no hace falta. Los tres mandan
  `notice_accepted: true` y `notice_version`. Con la clave se queda la casilla «Entendido» de la N2.

---

## Fase 0 · Verificación y plan (12/12/2026)

Un solo agente, en el árbol `$SP/wt-0` (rama `etapa-n3-0`, igual a `etapa-n3` `87b4b26f`). **Esta fase no cambió
código del repositorio** (ningún commit): leyó, corrió las pruebas que ya existen, armó la nube local fuera del
repositorio y escribió este plan. No se llamó a `cloud.sicrat.com` ni a `licensing.sicrat.com`, no se tocaron la
instalación real ni el clúster 55710, y no se abrió el archivo de códigos de licencia.

`$SP` es el directorio temporal de la etapa. «Nube:» antecede a las rutas del clon de ADEL POS Cloud (`$SP/nube`,
etiqueta `v1.1.0`); las demás son de AD-EL POS (`backend/internal/` si no se dice otra carpeta).

### 1. Lo verificado

| Comprobación                                                                                                                          | Resultado real                                                                                                                                                                                                                                                                                                               |
| ------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Clon `v1.1.0`, commit y SHA-256 del contrato                                                                                          | Ya comprobado por el coordinador: commit `01a39b761fea6fea00285164991a99ab4fc1b784`, objeto de la etiqueta `0637a9b62e326aa72317e8682e587d152fbe40cb`, SHA-256 `2404c173…2dfe`. Coinciden                                                                                                                                    |
| Referencia de la nube: `cd contracts/v1/reference && GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off go test ./...` (Go 1.27.3 de `.tools`) | **`ok`** (0,37 s). 32 pruebas de primer nivel, todas `PASS`, entre ellas `TestAutoLinkProofs`, `TestLinkProofs` y `TestContractReplacementCheckTexts`. El módulo no tiene dependencias: no hizo falta la caché de módulos (con `GOFLAGS=-mod=readonly` de `env.sh` también pasa)                                             |
| `git diff v1.1.0-rc.1 v1.1.0 -- contracts/v1/ docs/INTEGRACION_ADEL_POS.md`                                                           | 13 archivos, +626 −108. Las seis correcciones y las dos precisiones, y nada más que lo que lista `CAMBIOS.md` §9.2 (tabla del punto 2)                                                                                                                                                                                       |
| La copia 1.0.0 de AD-EL POS                                                                                                           | `contracts/nube/ORIGEN.md`: los 93 archivos con su SHA-256 **OK**. De la `1.0.0` a la `1.1.0` cambian 17 archivos de `contracts/v1/` y la guía (18 en total, +2182 −76)                                                                                                                                                      |
| Línea base de Go (`$SP/iso.sh $SP/wt-0 f0… …`, clúster 55499, `-race -tags=integration`, 22:13–22:17)                                 | `licensing -run 'Cloud\|Sign'`: **10 PASS** (35 s). `cloudsync/...`: **102 PASS y 1 SKIP** (`TestLongPauseBoundedMemory`, solo medición con `ADEL_N1_PAUSE_RECORDS`), por paquete `cloudsync` 43, `client` 8, `contract` 27, `engine` 19, `records` 5 (132 s). `administration -run Cloud`: **7 PASS** (31 s). Ninguna falla |
| La nube local 1.1.0 (`$SP/nube-local`)                                                                                                | Arranca en 2 s; recorrido completo de la conexión automática con su simulador (punto 5). Quedó **detenida y vacía**                                                                                                                                                                                                          |

### 2. El cambio desde la candidata (`v1.1.0-rc.1` → `v1.1.0`)

| Corrección de la respuesta                                                                     | Dónde quedó en la 1.1.0                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | ¿Completa?                                                                                                                                                       |
| ---------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **1.** La consulta con `replacement_pending_approval`: destino, texto y estado de la solicitud | Contrato 5 bis.6 (`link` también con ese código y `replaces_installation: true`; campo nuevo `replacement` con `status`, `requested_at`, `decided_at`; los dos textos de la consulta en una tabla; ejemplo JSON), 5 bis.8 («Pedir el cambio» vincula si la otra se desconectó) y 7.2. Esquema: `AutoLinkReplacement` nuevo y las reglas `if/then` de `link` y `replacement`. OpenAPI: `autoLinkCheckReplacementPending` corregido, `…Requested` y `…Rejected` nuevos. Referencia: `AutoLinkReplacement`, `Replacement`, `ReplacementStatus*`, `ReplacementCheckMessage`, `ReplacementCheckPendingMessage`, `ReplacementCheckText` y su prueba. Guía 1 bis.2, 1 bis.3, 1 bis.4 (los **tres** botones llevan el aviso con _Cuenta — Sucursal_) y 1 bis.5 (no se anota nada: la hora sale de `replacement`) | **Sí**                                                                                                                                                           |
| **2.** `branch_not_ready` salía con la sucursal o la cuenta suspendidas                        | Con la **segunda opción** de la respuesta: comprobación 6 con dos resultados (no existe: `404 branch_not_ready`; suspendida ella o su cuenta: **`403 account_suspended`**), en la consulta y en la vinculación. 7.2 y `reference/errors.go` (la acción de `branch_not_ready`). OpenAPI: `autoLinkCheckAccountSuspended`, la respuesta 403 de `POST /links/auto`. Guía 1 bis.3 (renglón nuevo de `account_suspended`). El texto de `branch_not_ready` no cambia (ya solo sale cuando no existe)                                                                                                                                                                                                                                                                                                           | **Sí**                                                                                                                                                           |
| **3.** `cloud_inactive` pedía entregar la licencia sin estar vinculada                         | Guía 1 bis.3: «La consulta ya presenta la licencia vigente… buscar actualización de la licencia… y volver a revisar»                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | **Sí**                                                                                                                                                           |
| **4.** Con `installation_linked_elsewhere` y `license_invalid` la clave no sirve               | Contrato 5 bis.5 (la clave se ofrece salvo con **tres** códigos: esos dos y `account_suspended`), guía 1 bis (introducción), 1 bis.3, 1 bis.5 y 9; descripciones de las dos rutas en OpenAPI                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | **Sí**                                                                                                                                                           |
| **5.** Cuándo consultar y quién ve el aviso                                                    | Guía 1 bis.1 (el límite se comparte «con cualquier otra instalación que salga a internet por la misma dirección»; el aviso de la pantalla principal «solo a quien puede conectar»), 16.4 pregunta 1 sin «y al arrancar» y con la respuesta de AD-EL POS («No se consulta al arrancar»)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | **Sí**. Detalle de redacción: el cuerpo de 1 bis.1 no repite «no se consulta al arrancar» (lo dicen 16.4 y 1 bis.4 para vincular). No cambia nada para AD-EL POS |
| **6.** Errata en `reference/messages.go`                                                       | «secciones 5, 5 bis y 6»                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | **Sí**                                                                                                                                                           |

**Otros cambios** (todos listados en `CAMBIOS.md` §9.2 como «la versión» o «el texto de la guía»): las cadenas de versión
(`1.1.0` en el contrato, `README.md`, `openapi.yaml`, `record-types.json`, `vectors.json` —solo `fixture_version` y
`contract`— y `reference/doc.go`), el contrato 17.4 reescrito (la tabla de las seis correcciones y la compatibilidad de
un punto de venta hecho con la candidata), la guía 15.3 (lista de pruebas más larga) y 16.4 reescrita (correcciones,
precisiones y las cuatro respuestas de AD-EL POS), y el encabezado de la guía (cita «RESPUESTA 1.1»). **Nada más.**
`auto_link_proofs` y los mensajes firmados quedaron idénticos.

**Las dos precisiones (`CAMBIOS.md` §9.3) sirven a AD-EL POS; no hace falta una `1.1.x`:**

- _`replacement` trae la abierta o la más reciente; la que ya sirvió para vincular es `null`._ Comprobado en la nube
  local: B se conectó con una aprobación, la nube lo desconectó, A se volvió a conectar, y la consulta de B dio
  `replacement_pending_approval` con «Esta computadora no tiene una solicitud de reemplazo en curso» (`null`). Así la
  pantalla ofrece «Pedir el cambio» en lugar de mostrar una aprobación vieja. Con `expired`, `decided_at` es la hora de
  la aprobación: alcanza para decir «la aprobación venció».
- _Con `account_suspended` no se ofrece la clave._ Es lo que ya pedía la especificación §3.2.

**Notas para una `1.1.x` (texto, no urgentes):** la tabla de la guía 15.1 («las secciones que no necesitan un
servidor») no nombra `auto_link_proofs`; y la nube no tiene orden ni ruta del panel para suspender **una sucursal**
(solo la cuenta), aunque el contrato habla de las dos (la nube local lo hace por SQL).

**Contra la especificación de la N3 (manda el contrato):** ningún nombre de código, campo ni estado de la §3.2
contradice la 1.1.0 (la especificación ya usa `account_suspended` para la sucursal suspendida). Hay tres diferencias
menores: `cloud_inactive` (N3-D2), «recuperar la conexión» en la Fase E (N3-D21) y la licencia de la Fase E (N3-D22).

### 3. Lo que hay hoy en AD-EL POS (para planear)

**La firma.** `licensing/cloudsign.go`: prefijos y renglones en 27-32 (`ADELPOS-CLOUD-V1-LINK` 10, `-REQ` 12),
`ErrNotCloudMessage` en 35, `SignCloud` en 65-82 (par del mensaje contra la identidad: `ErrCloudPairMismatch`),
`cloudMessagePair` en 86-103 (sin salto final, sin `\r`, sin renglones vacíos; comparación completa con `==`). Se
agrega un caso: `ADELPOS-CLOUD-V1-AUTOLINK-CHECK` o `ADELPOS-CLOUD-V1-AUTOLINK` con **9** renglones → renglones 6 y 7.
Pruebas: `licensing/cloudsign_test.go` (`TestSignCloudReproducesTheContractVectors` 88, `…RejectsAnythingElse` 133,
`…RefusesWithoutAValidIdentity` 214, `TestSigningRefusedBeforeLoad` 256, `…FollowsTheCurrentIdentity` 322).

**Los vectores hoy.** `cloudsync/contract/vectors_test.go` (normalización, `link_proofs`, `request_signatures`,
`signature_negative`, decimales, sobres, `record_cases`, `clock_cases`) y `signing_test.go` (las firmas con
`licensing.SignProof`); el directorio es `contracts/nube/v1` (`recordtypes_test.go:12`). Las secciones de escenarios
(`sequence/version/epoch/checkpoint/link_scenarios`) no se prueban: la guía 15.1 las da como recorridos contra una
nube. Para la 1.1.0 hay que agregar **`auto_link_proofs`** (8 casos: 3 válidos `check_installation_a`,
`link_installation_a`, `link_installation_b`; 5 inválidos `check_signature_used_to_link`,
`link_signature_used_to_check`, `manual_link_signature_used`, `signed_by_another_key`, `signed_for_another_license`):

1. en `cloudsync/contract`: los mensajes armados con los dos armadores nuevos, iguales al vector y a su
   `message_sha256`, y la verificación Ed25519 de cada `proof` contra el mensaje presentado da su `valid` (8 de 8);
2. en `signing_test.go`: la firma con `licensing.SignProof`, reconstruyendo lo que se firmó en cada caso (como nube:
   `contracts/v1/generate-fixtures/signatures.go`, `autoLinkProofCases`), igual byte por byte (8 de 8);
3. en `licensing/cloudsign_test.go`: `SignCloud` firma las 3 válidas con las identidades `installation-fixture-a` y
   `-b` y devuelve su par; B se niega a firmar el mensaje de A (`ErrCloudPairMismatch`); sin la huella se niega; y
   **las 19 variantes** dan `ErrNotCloudMessage`. Son exactamente las de la prueba desechable de la revisión
   (recuperadas de su sesión), sobre `checkMessage`/`linkMessage` de los vectores:

| #   | Variante                                               | Cómo se arma                           |
| --- | ------------------------------------------------------ | -------------------------------------- |
| 1   | autolink con 8 renglones                               | `linkMessage` sin su último renglón    |
| 2   | autolink con 10 renglones                              | `linkMessage + "\nx"`                  |
| 3   | check con 8 renglones                                  | `checkMessage` sin su último renglón   |
| 4   | check con 10 renglones                                 | `checkMessage + "\nx"`                 |
| 5   | autolink con salto final                               | `linkMessage + "\n"`                   |
| 6   | check con salto final                                  | `checkMessage + "\n"`                  |
| 7   | `ADELPOS-CLOUD-V1-AUTOLINK-CHECKX`                     | en el primer renglón de `checkMessage` |
| 8   | `ADELPOS-CLOUD-V1-AUTOLINKX`                           | en `linkMessage`                       |
| 9   | `ADELPOS-CLOUD-V1-AUTO`                                | en `linkMessage`                       |
| 10  | `adelpos-cloud-v1-autolink` (minúsculas)               | en `linkMessage`                       |
| 11  | `ADELPOS-CLOUD-V2-AUTOLINK`                            | en `linkMessage`                       |
| 12  | `ADELPOS-CLOUD-V1-LINK` con 9 renglones (sin la clave) | en `linkMessage`                       |
| 13  | `ADELPOS-CLOUD-V1-REQ` con 9 renglones                 | en `linkMessage`                       |
| 14  | `ADELPOS-LIC-V1` con 9 renglones                       | en `linkMessage`                       |
| 15  | `ADELPOS-LICREQ-V1` con 9 renglones                    | en `linkMessage`                       |
| 16  | autolink con un renglón vacío                          | `"\ntest\n"` → `"\n\n"`                |
| 17  | autolink con retorno de carro                          | `"\ntest\n"` → `"\ntest\r\n"`          |
| 18  | autolink con un espacio antes del prefijo              | `" " + linkMessage`                    |
| 19  | check con `ADELPOS-CLOUD-V1-AUTOLINK-` (guion final)   | en `checkMessage`                      |

Las pruebas que ya existen (por ejemplo, «vinculación con 9 renglones» rechazada) deben seguir pasando sin cambios.

**Los mensajes.** `cloudsync/contract/messages.go`: prefijos 16-21, renglones 24-27, `LinkProof`/`LinkMessage`
42-79, `joinMessageLines` 131-141 (ya rechaza vacíos y saltos). Van `AutoLinkCheckMessagePrefix`,
`AutoLinkMessagePrefix`, `AutoLinkMessageLines = 9`, `AutoLinkProof` (como `LinkProof` sin la clave) y
`AutoLinkCheckMessage`/`AutoLinkMessage` (como nube: `reference/messages.go:98-123`, con `joinMessageLines`).
`contract/doc.go:22` `ContractVersion = "1.0.0"` y la copia embebida `contract/record-types.json`
(`TestEmbeddedRecordTypesIsTheContractCopy`) pasan a `1.1.0`.

**El cliente.** `cloudsync/client/client.go`: rutas 61-68, `Options` (`TestMode`, `AllowRemote`) 86-112, las guardas
`loopbackGuard`/`testRemoteGuard`/`hostAllowed` 164-197 (en `New`: un destino no permitido es un `TransportError`
`remote_not_allowed` sin red; dentro de `go test`, ni con `AllowRemote` pasa de loopback), `Link`/`linkOnce` 281-347,
`withChallengeRetry` 422 (un `challenge_invalid`, un reintento), `requestChallenge` 489, `do` 529 (un 200 se decodifica;
cualquier otro estado es `*APIError`, que se decide por `Code`, `errors.go:3-11`). `AutoLinkCheck` y `AutoLink` se
agregan como `Link`: `requestChallenge(PurposeLink)` → el mensaje → `SignCloud` → el cuerpo de `/links` sin
`link_code` → `POST /links/auto/check` (200 → `AutoLinkCheckResponse`) o `POST /links/auto` (200 → `LinkResponse`,
igual que vincular), con `withChallengeRetry`. Las guardas no cambian: valen para las rutas nuevas porque están en
`New` y en el `Dialer`. `errors.go:23-48` agrega `branch_not_ready`, `auto_link_disabled` y
`replacement_pending_approval`. `responses.go` agrega `AutoLinkTarget`, `AutoLinkReplacement` y
`AutoLinkCheckResponse` (un 200 con `result` desconocido, o `ready`/`already_linked` sin `link`, o `rejected` sin
`error.code`, es `invalid_response`). La nube simulada `cloudsync/cloudtest/cloudtest.go` (761 renglones; rutas en
359-366) necesita las dos rutas, con la verificación del desafío y de la firma con el prefijo de **cada** ruta.

**El servicio.**

- `cloudsync/service.go`: `LicenseSource` 35-48 (`CloudLicense`, `Status`, `SigningProblem`, `ServerID`,
  `OnLicenseAccepted`), `Service` 105-143 (`turn`, `wake`, `remote`), `New` 151-186 (registra
  `OnLicenseAccepted(service.Wake)` en 180-184), `acquireTurn` 202, `clientFor` 215 (un cliente por entorno y
  dirección), `Run` 250.
- `cloudsync/worker.go`: `runCycle` 66; **sin vinculación** (73-84) intenta `recoverLink` y, si no, `PurgeUnlinked` y
  termina; con la vinculación cerrada por la nube termina en 99-102 (`StoppedCode`). **La consulta de fondo va ahí**
  (al final de esas dos salidas), en el ciclo, con el turno ya tomado y nunca dentro de `Accept`.
- `licensing/manager.go:954`: `announceAccepted()` solo se llama al final de `Accept` (una licencia nueva u otra
  revisión; la misma otra vez no avisa), en línea o con `.lic`. `licensing/cloudlicense.go:36-53` (`CloudLicense`:
  JWS, `LicenseID`, `Revision`, `SHA256`, `Environment`), 59-66 (`OnLicenseAccepted`: no debe bloquear).
  `licensing/status.go:92-96`: `Status.Cloud` (`Active` vale `true` en `active` y en `grace`).
- `cloudsync/operations.go`: `CheckLinkInput` 60, `Link` 93-153 (salud y entorno → `api.Link` → **primero el archivo
  de la vinculación** → con el turno, `adoptLink`; «no vinculada» también si `StoppedCode` es `installation_unlinked`
  o `installation_not_linked`, 106-110), `adoptLink` 156-203 (época nueva y carga inicial si la nube ya tenía la de la
  base; `forgetRemoteStatus`; `Wake`), `recoverLink` 206-249, `Unlink` 252, plazos `remoteTimeout` 20 s y
  `localTimeout` 3 min (409-411). `AutoLink` reutiliza todo esto tal cual.
- `cloudsync/remotestatus.go`: el patrón de N1-Y-D1 (una consulta a la vez con `remoteFlight`, la respuesta guardada con
  su `until`, `generation` que sube con vincular/desconectar, y la consulta con su propio plazo, independiente de la
  petición) en 1-16 y 54-150; `remoteErrorWait` respeta `Retry-After` hasta 1 min. **La consulta automática se hace
  con el mismo patrón**, en su propio archivo.
- `cloudsync/view.go`: `Status` 166 (sin vinculación responde en 189-193 **sin llamar a la nube**: la relectura de
  30 s nunca consulta), `DefaultAddressValue()` 412 (la de la compilación: `https://cloud.sicrat.com` en desarrollo,
  vacía con `adelpos_production`; `client/address_*.go`).
- `cloudsync/store.go:20-62`: `syncState` (las columnas de la 0033 «Fase E» y de la 0034 «Fase A» en
  `app.cloud_state`), con `pgStore` (transacción corta, `lock_timeout` 5 s, sin candados consultivos).

**Las rutas.** `administration/cloud.go`: permiso `cloud.manage` (40, exigido en 81 antes de todo), rutas 51-56 (un
método por ruta: `cloud/auto-check` con GET y POST necesita cambiar el mapa), `cloud/link` exige
`notice_accepted: true` y `notice_version` (`^[A-Za-z0-9._-]{1,32}$`) **antes** de cualquier otra cosa (97-102,
`CLOUD_NOTICE_REQUIRED`), la red va después de confirmar la transacción (`completeCloudOperation` 145), la auditoría
aparte (`auditCloud` 250: `cloud.linked`/`cloud.link_failed` con `notice_version`, 158-175), `cloudFault` 275-310 y
`cloudRejection` 337-373 (`CLOUD_BUSY` 429 con `retry_after_seconds`, `CLOUD_UNAVAILABLE`, `CLOUD_REJECTED` con
`details.cloud_code`). `decodeLicenseBody` (`license.go:311`) usa `DisallowUnknownFields`. Las acciones `cloud.*` en
Go (`cloud.go:34-36`, `cloudsync/react.go`) y en `desktop/src/services/auditActions.ts:332-338`; `auditActions.test.ts`
exige un nombre para cada acción que Go escribe. La capacidad `cloud-link-v1` en `httpapi/router.go:97-102` (prueba
`httpapi/capability_n1_cloud_test.go`). Rust: `desktop/src-tauri/src/api.rs` (155 s en 32, las cuatro operaciones
`cloud_*` en 189-194, `cloud_online` 1053-1058, `cloud_routes_are_closed` 2862-2905). `desktop/e2e/native-driver.ts`
lee la lista de `api.rs` (514) y da 155 s a todo `cloud/` por prefijo (650-659): **no cambia**.

**La pantalla de la N2.** `desktop/src/pages/cloud/CloudPage.tsx` (sin vincular o con la vinculación cerrada por la
nube: `CloudLinkForm`; vinculada: `CloudStatusPanel`; `useLiveResource('cloud_status', 30 s)`),
`CloudLinkForm.tsx` (casilla «Entendido», dirección prellenada con `default_address`, clave),
`desktop/src/services/cloud.ts` (el único lugar de los textos; `cloudLinkCapability` 15, `cloudNoticeVersion = '1'` 29,
`cloudNoticeLead`/`cloudNoticeRest` 32-40), `services/api.ts:57-61` (los nombres de las operaciones), pruebas
`pages/stageN2Cloud.test.tsx` y `services/cloud.test.ts`; la pantalla en `navigation/sections.ts:304-312`. **Modelo
del aviso de la pantalla principal**: `pages/maintenance/BackupAlert.tsx` (`BackupAlertBanner`, en `App.tsx:854-857`
solo con `settings.manage`, en la pantalla de inicio y sin la barra reducida; también en `ServerOnlyPage.tsx:160`) y,
para cerrarlo, `pages/license/LicenseNotices.tsx:14-43` (L1: el cierre se recuerda en `localStorage` por usuario y por
día; sin almacén, el aviso vuelve).

**Migraciones.** La última es `backend/migrations/0034_nube_pantalla.sql`. La 0035 va en `app.cloud_state` (la fila
única del estado del envío, que el trabajo de envío escribe en transacciones cortas sin candado consultivo; CLAUDE.md,
«Reglas permanentes desde la etapa N1»: **ninguna escritura de `app.cloud_state` con un lock consultivo tomado**, solo
`app.cloud_*` con `lock_timeout`, la red nunca dentro de una transacción). Cuidado con las pruebas de actualización:
`database/stagen2_upgrade_test.go` migra de 33 a la última y `checkStageN2PhaseA` (103-118) exige que las columnas
nuevas de `cloud_state` sean **exactamente** las cuatro del corte: con la 0035 hay que filtrarla a `compared_checkpoint_%`;
`stagen1_upgrade_test.go:286-293` exige que las columnas `last_*` con hora sean exactamente cuatro (las de la 0035 no
pueden empezar con `last_`). Las dos comparan la última migración con `schema_version` de `config/product.json`: la
Fase B sube ese número a 35.

### 4. La forma exacta de lo nuevo (para que A/B y C trabajen en paralelo)

**Capacidad `cloud-auto-link-v1`** (junto a `cloud-link-v1`). Sin ella, el escritorio muestra solo la clave (como la
N2); un escritorio 0.21.0 con un servidor 0.22.0 no la conoce y muestra solo la clave. **Operaciones de Rust**:

| Operación           | Ruta                    | Plazo                        |
| ------------------- | ----------------------- | ---------------------------- |
| `cloud_auto_status` | `GET cloud/auto-check`  | 12 s (nunca llama a la nube) |
| `cloud_auto_check`  | `POST cloud/auto-check` | 155 s (`cloud_online`)       |
| `cloud_auto_link`   | `POST cloud/auto-link`  | 155 s (`cloud_online`)       |

Las tres piden `cloud.manage` (Go: `PERMISSION_DENIED` 403 antes de todo, sin tocar la nube). `cloud_unlink` gana dos
campos opcionales (abajo). **`GET cloud/status` no cambia**: así la relectura de 30 s sigue sin consultar nada nuevo.

#### `GET cloud/auto-check`: lo guardado (nunca llama a la nube)

```json
{
  "available": true,
  "server_id": "8eab346f-…",
  "default_address": "https://cloud.sicrat.com/api/v1",
  "linked": false,
  "notice": {
    "license_id": "8851c61d-…",
    "license_revision": 2,
    "checked_at": "2026-12-13T16:00:00.000000Z"
  },
  "check": null
}
```

- `available`: el envío existe (con `false`, lo demás vacío). `server_id`: el de esta computadora (para mostrarlo con
  una solicitud pendiente). `default_address`: la de la compilación (o la de `ADEL_TEST_CLOUD_ADDRESS`, N3-D14), `null`
  en producción. `linked`: vinculada y no cerrada por la nube.
- `notice`: **el aviso de la pantalla principal**. No es `null` solo si la última consulta de fondo dijo `ready` para
  la licencia vigente (su SHA-256, 0035), la instalación sigue sin vincular (o cerrada por la nube) y la licencia sigue
  con `cloud` activa o en gracia. `license_id` y `license_revision` sirven para recordar el cierre (N3-D9).
- `check`: la última respuesta de `POST cloud/auto-check` para la dirección, la licencia y el par de ahora (aunque ya
  no se reutilice), o `null`.

#### `POST cloud/auto-check`: la consulta

Cuerpo: `{ "address": "http://127.0.0.1:8720" }` (opcional; vacío o sin cuerpo, la de la compilación; se normaliza como
en `cloud/link`). Una consulta = `GET /api/health` (el entorno debe ser el de la licencia) + desafío `link` +
`POST /api/v1/links/auto/check`. **Una a la vez** (las llamadas que llegan mientras otra está en curso esperan esa
misma respuesta) y **reutilizada** (N3-D6): 200 de la nube → 2 min; un error que respondió la nube → 2 min, o su
`Retry-After` si es mayor; sin respuesta (red, plazo, TLS) → 10 s. La llave de lo guardado es la dirección, el SHA-256
de la licencia y el `server_id`; se olvida al vincular (con clave o automática, si la nube respondió), al desconectar y
al aceptar otra licencia.

Errores HTTP de Go (no se guardan): 403 `PERMISSION_DENIED`; 503 `CLOUD_NOT_AVAILABLE` (sin motor); 400
`CLOUD_ADDRESS_REQUIRED`/`CLOUD_ADDRESS_INVALID`; 409 `CLOUD_ALREADY_LINKED` (vinculada y no cerrada por la nube);
409 `CLOUD_LICENSE_REQUIRED` (sin licencia vigente); los de la identidad (`IDENTITY_UNAVAILABLE`,
`LICENSE_INSTALLATION_COPIED`… como `cloudSignatureFault`). Todo lo demás es un **200** con esta forma:

```json
{
  "state": "replacement_pending",
  "message": "Ya pediste conectar esta computadora en lugar de la otra. Espera la aprobación del administrador o usa una clave de conexión.",
  "target": {
    "account_name": "AD-EL POS desarrollo",
    "branch_name": "Pruebas",
    "replaces_installation": true
  },
  "replacement": {
    "status": "pending",
    "requested_at": "2026-12-13T17:40:00.000000Z",
    "decided_at": null
  },
  "elsewhere": null,
  "license_reason": null,
  "cloud": {
    "active": true,
    "reason": "active",
    "license_id": "8851c61d-…",
    "license_revision": 3,
    "until": "…",
    "grace_ends_at": "…",
    "evaluated_at": "…"
  },
  "error": null,
  "link_code": true,
  "intent": null,
  "server_id": "4f0c…",
  "address": "https://cloud.sicrat.com/api/v1",
  "checked_at": "2026-12-13T18:00:00.000000Z",
  "recheck_after": "2026-12-13T18:02:00.000000Z",
  "recheck_wait_seconds": 120,
  "fresh": true
}
```

| Campo                                                 | Qué es                                                                                                                                                                                                                                            |
| ----------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `state`                                               | El estado de la §3.2, calculado por Go (tabla de abajo). La pantalla no calcula nada                                                                                                                                                              |
| `message`                                             | El `error.message` de la nube tal cual (§3.4); con `failed`, el de Go; vacío con `ready`, `ready_replacing`, `already_linked`, `unsupported` y `not_applicable`                                                                                   |
| `target`                                              | `link` de la consulta (con `ready`, `ready_replacing`, `already_linked` y los cuatro `replacement_*`), o `null`                                                                                                                                   |
| `replacement`                                         | `replacement` de la consulta, tal cual (`null` con `replacement_available`; ausente o `null` en los demás)                                                                                                                                        |
| `elsewhere`                                           | Con `linked_elsewhere`: `{account_name, branch_name}` de `GET /api/v1/status` en esa dirección (firmado; responde a cualquier par vinculado), o `null` si no respondió                                                                            |
| `license_reason`                                      | Con `license_invalid`: `details.reason` (se registra; no se muestra en inglés)                                                                                                                                                                    |
| `cloud`                                               | El objeto `cloud` de la consulta, o `null`                                                                                                                                                                                                        |
| `error`                                               | Con `failed`: `{code, message, cloud_code?, retry_after_seconds?}` con los códigos de `cloudFault` (`CLOUD_UNREACHABLE`, `CLOUD_OTHER_ENVIRONMENT`, `CLOUD_BUSY`, `CLOUD_UNAVAILABLE`, `CLOUD_REJECTED`)                                          |
| `link_code`                                           | Si se ofrece la clave (Go lo decide; `false` con `already_linked`, `account_suspended`, `linked_elsewhere` y `license_invalid`)                                                                                                                   |
| `intent`                                              | Lo que puede mandar `cloud/auto-link`: `connect`, `recover` o `replace`; `null` si no hay botón que vincule                                                                                                                                       |
| `checked_at`, `recheck_after`, `recheck_wait_seconds` | Cuándo se consultó y **hasta cuándo «Volver a revisar» queda apagado** (la reutilización o el `Retry-After`). La pantalla usa `recheck_wait_seconds` (relativo: los relojes de las terminales pueden diferir) y muestra `recheck_after` como hora |
| `fresh`                                               | Si se consultó ahora o es la guardada                                                                                                                                                                                                             |

| `state`                 | De dónde sale                                                                                                                                                                                                       | Lo que muestra la pantalla                                                                                                                                        | Botones                                                                             | `link_code`      | `intent`  |
| ----------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------- | ---------------- | --------- |
| `ready`                 | `ready`, `replaces_installation: false`                                                                                                                                                                             | «Tu sucursal está lista para conectarse a Reportes en línea: _Cuenta — Sucursal_.» y el aviso v2 con destino                                                      | «Aceptar y conectar»                                                                | sí (alternativa) | `connect` |
| `ready_replacing`       | `ready`, `replaces_installation: true`                                                                                                                                                                              | «El administrador aprobó conectar esta computadora a _Cuenta — Sucursal_ en lugar de la que estaba conectada. Esa computadora dejará de enviar datos.» y el aviso | «Aceptar y conectar»                                                                | sí               | `connect` |
| `already_linked`        | `already_linked`                                                                                                                                                                                                    | «Esta computadora ya está conectada a _Cuenta — Sucursal_ en la nube.» y el aviso                                                                                 | «Recuperar la conexión»                                                             | no (N3-D3)       | `recover` |
| `replacement_available` | `replacement_pending_approval`, `replacement: null`                                                                                                                                                                 | `message`, que reemplazará a la otra computadora (_Cuenta — Sucursal_), y el aviso                                                                                | «Pedir el cambio» (se apaga después del 409)                                        | sí               | `replace` |
| `replacement_rejected`  | …, `replacement.status: rejected`                                                                                                                                                                                   | `message` y «El administrador rechazó el cambio el _fecha_ (`decided_at`).», el destino y el aviso                                                                | «Pedir el cambio»                                                                   | sí               | `replace` |
| `replacement_expired`   | …, `replacement.status: expired`                                                                                                                                                                                    | `message` y «La aprobación del cambio venció sin usarse.», el destino y el aviso                                                                                  | «Pedir el cambio»                                                                   | sí               | `replace` |
| `replacement_pending`   | …, `replacement.status: pending`                                                                                                                                                                                    | `message`, «Pediste el cambio el _fecha_ (`requested_at`).» y el `server_id` de esta computadora                                                                  | «Volver a revisar»                                                                  | sí               | `null`    |
| `branch_not_ready`      | `branch_not_ready`                                                                                                                                                                                                  | `message`                                                                                                                                                         | «Volver a revisar»                                                                  | sí               | `null`    |
| `account_suspended`     | `account_suspended`                                                                                                                                                                                                 | `message`                                                                                                                                                         | ninguno                                                                             | **no**           | `null`    |
| `auto_link_disabled`    | `auto_link_disabled`                                                                                                                                                                                                | `message`                                                                                                                                                         | —                                                                                   | sí               | `null`    |
| `cloud_inactive`        | `cloud_inactive`                                                                                                                                                                                                    | `message`                                                                                                                                                         | «Buscar actualización» (N3-D19) y «Volver a revisar»                                | sí (N3-D2)       | `null`    |
| `linked_elsewhere`      | `installation_linked_elsewhere`                                                                                                                                                                                     | `message` y, si respondió, «Esta computadora está conectada a _Cuenta — Sucursal_.»                                                                               | «Desconectar» (N3-D13)                                                              | **no**           | `null`    |
| `license_invalid`       | `license_invalid`                                                                                                                                                                                                   | `message`                                                                                                                                                         | «Buscar actualización»                                                              | **no**           | `null`    |
| `rejected_other`        | otro código con `rejected`                                                                                                                                                                                          | `message`                                                                                                                                                         | —                                                                                   | sí               | `null`    |
| `unsupported`           | `404 not_found` en la consulta (nube anterior a la 1.1.0)                                                                                                                                                           | nada propio: la clave, como la N2                                                                                                                                 | —                                                                                   | sí               | `null`    |
| `failed`                | la consulta no respondió 200 (red, plazo, TLS, 5xx, `unavailable`, `internal_error`, `rate_limited`, otro entorno, `challenge_invalid` dos veces, `signature_invalid`, `invalid_request`, una respuesta inesperada) | `error.message` (con `CLOUD_BUSY`, que espere)                                                                                                                    | «Volver a revisar» con red, 5xx o `rate_limited`; nada con los errores del programa | sí               | `null`    |
| `not_applicable`        | no se consultó: la licencia no trae `cloud` activa o en gracia (`error: null`, `message` vacío)                                                                                                                     | nada propio: la clave, como la N2                                                                                                                                 | —                                                                                   | sí               | `null`    |

#### `POST cloud/auto-link`: vincular sin clave

```json
{
  "address": "https://cloud.sicrat.com",
  "intent": "connect",
  "notice_accepted": true,
  "notice_version": "2",
  "target": { "account_name": "AD-EL POS desarrollo", "branch_name": "Pruebas" }
}
```

- **Orden**: permiso (`PERMISSION_DENIED`) → cuerpo (`VALIDATION_ERROR`) → **el aviso**: sin `notice_accepted: true` o
  con `notice_version` mal formada, **400 `CLOUD_NOTICE_REQUIRED`** con el texto de `cloud/link`, para los tres
  `intent` y sin tocar la nube → `intent` en `connect`/`recover`/`replace` y `target` con los dos nombres
  (`VALIDATION_ERROR`) → `CLOUD_NOT_AVAILABLE`. Después, ya fuera de la transacción: `CLOUD_ALREADY_LINKED`,
  `CLOUD_LICENSE_REQUIRED`, la identidad, la dirección.
- **Contra la última consulta** (N3-D5): debe haber una respuesta guardada para la dirección, la licencia y el par de
  ahora, con el `intent` que corresponde a su `state` y el mismo `target` (cuenta y sucursal); si no, **409
  `CLOUD_AUTO_TARGET_CHANGED`** («Lo que dice ADEL POS Cloud cambió. Revisa otra vez antes de conectar.»,
  `details.reason`: `no_check`, `state` o `target`) y la pantalla vuelve a consultar. La nube vuelve a comprobar todo de
  todos modos.
- Luego: salud y entorno (`CLOUD_OTHER_ENVIRONMENT`), un desafío nuevo, `POST /links/auto` y, con el 200, **lo mismo
  que con la clave**: el archivo de la vinculación, el turno y `adoptLink` (época y carga inicial). Respuesta 200: el
  estado local, como `cloud/link` (`StatusView`).
- Rechazos: 503 `CLOUD_UNREACHABLE`; 429 `CLOUD_BUSY` (`retry_after_seconds`: la pantalla apaga los botones ese tiempo);
  503 `CLOUD_UNAVAILABLE`; **409 `CLOUD_REJECTED` con `details.cloud_code`**: `replacement_pending_approval` (la nube
  guardó la solicitud; `message` «…Pedimos la aprobación…»), `auto_link_disabled`, `branch_not_ready`,
  `account_suspended`, `cloud_inactive`, `license_invalid` (con `details.reason`), `installation_linked_elsewhere`,
  `not_found`…; 503 `CLOUD_LOCAL_SAVE_FAILED`. Después de una respuesta de la nube (200 o rechazo), lo guardado de la
  consulta se olvida: «Volver a revisar» consulta enseguida (y dirá `replacement_pending`).
- **Auditoría** (N3-D12), en su transacción aparte: 200 → `cloud.linked` con `method: "auto"`, `intent`,
  `notice_version`, el destino que vio la persona, `cloud_url`, `link_id`, los nombres que respondió la nube,
  `replaced_installation`, `cloud_active` y `new_epoch`; 409 `replacement_pending_approval` →
  **`cloud.replacement_requested`** con `notice_version`, el destino y el `server_id`; cualquier otro error →
  `cloud.link_failed` con `method: "auto"`, `intent`, `notice_version`, `code` y `cloud_code`. `cloud/link` (clave)
  agrega `method: "link_code"`. La consulta **no** se audita (no cambia nada). `CLOUD_NOTICE_REQUIRED` no audita
  (como hoy en `cloud/link`).

#### `POST cloud/unlink` con `linked_elsewhere`

`{ "confirmed": true, "elsewhere": true, "address": "…" }`: solo sin vinculación local y si la última consulta de esa
dirección dijo `linked_elsewhere` (si no, 409 `CLOUD_AUTO_TARGET_CHANGED`). Llama a `POST /api/v1/unlink` firmado en
esa dirección (motivo `by_installation`; la bandera sigue encendida) **sin tocar lo local** y sin adoptar la otra
vinculación; olvida la consulta. Responde como hoy (`cloud_unlinked`, `already_unlinked`, `status`); audita
`cloud.unlinked`/`cloud.unlink_failed` con `elsewhere: true` y los nombres. Sin `elsewhere`, nada cambia.

#### La consulta de fondo (sin ruta)

Va en `runCycle`, en las dos salidas sin vinculación (punto 3), **solo si** un aviso de `OnLicenseAccepted` llegó en
este proceso (una bandera que pone un segundo oyente, sin bloquear, y que nace apagada: **nunca al arrancar**), la
licencia vigente trae `cloud` activa o en gracia, hay dirección **permitida** (la de la compilación o la de
`ADEL_TEST_CLOUD_ADDRESS`; en `test_mode`, `cloud.sicrat.com` no está permitida y no se consulta) y su SHA-256 es otro
que `auto_check_license_sha256`. Usa la misma consulta compartida (llena la reutilización de 2 min). Con una respuesta
de la nube guarda `auto_check_license_sha256`, `auto_check_ready` y `auto_check_at`. **Nunca llama a
`POST /links/auto`.** Nunca en `Status` ni en la relectura de 30 s.

#### Migración `0035_nube_conexion_automatica.sql` (sección «Fase B»)

```sql
ALTER TABLE app.cloud_state
    ADD COLUMN auto_check_license_sha256 text CHECK (auto_check_license_sha256 ~ '^[0-9a-f]{64}$'),
    ADD COLUMN auto_check_ready boolean NOT NULL DEFAULT false,
    ADD COLUMN auto_check_at timestamptz,
    ADD CONSTRAINT cloud_state_auto_check_check CHECK (
        (auto_check_license_sha256 IS NULL) = (auto_check_at IS NULL)
        AND (NOT auto_check_ready OR auto_check_license_sha256 IS NOT NULL));
```

Solo agrega (ninguna fila cambia). La hora de la solicitud de reemplazo **no** se guarda (sale de `replacement`).

#### El aviso versión 2 (`notice_version: "2"`, los dos caminos)

- **Con destino** (los tres botones automáticos), la primera frase en negritas:
  «**Vas a conectar esta computadora a _Cuenta — Sucursal_.** Al conectarla, sus datos se guardan en ADEL POS Cloud
  para que puedas consultar tus reportes desde cualquier lugar: ventas, cobros, cortes de caja, cancelaciones,
  inventario, el catálogo de productos, los nombres de tus usuarios, el historial importado del sistema anterior, y las
  cuentas con el nombre, el teléfono y las notas del cliente cuando se capturan, además de las indicaciones de
  preparación de los productos. Solo tú y los usuarios que des de alta en ADEL POS Cloud pueden verlos. Puedes
  desconectar la sucursal cuando quieras; los datos que ya subieron se conservan en la nube.»
- **Con la clave** (`CloudLinkForm`): **el contrato no da el destino antes de vincular con clave** (no hay ruta que lo
  diga; el nombre llega en el 200 de `POST /links`, ya vinculada; una consulta automática no sirve porque la clave
  puede ser de otra sucursal). Se omite la primera frase: «Al conectarla, sus datos se guardan…» hasta el final (ver la
  pregunta P1). La casilla «Entendido» se queda en la clave; en la conexión automática **el botón es la aceptación**
  (guía 1 bis.4: «Aceptar el aviso y conectar es un solo botón»).
- `cloudNoticeVersion = '2'`; `cloud.test.ts` agrega la versión 2 con su texto exacto, con y sin destino (la 1 se
  queda).

#### El aviso de la pantalla principal

«Tu sucursal ya puede conectarse a Reportes en línea», con un botón que abre Configuración › Reportes en línea y otro
para cerrarlo. Se muestra con `notice` de `GET cloud/auto-check`, solo con `cloud.manage` y la capacidad, en la
pantalla de inicio (como el de respaldos, sin la barra reducida) y en «Solo servidor». El cierre se recuerda en esta
computadora por usuario y revisión de la licencia (`localStorage`, llave con `user.id`, `license_id` y
`license_revision`; sin almacén, vuelve a aparecer). Se consulta al mostrar la pantalla de inicio y cada 60 s (es
local: no llama a la nube).

### 5. La nube local 1.1.0 (`$SP/nube-local`)

- **Qué es**: `bin/adelcloud` 1.1.0, `bin/panel-client` y `bin/pos-simulator` compilados del clon sin cambios (con la
  caché de módulos del usuario, como N1-F0-D6), y `bin/proxy-lento` (un reenviador nuevo, solo biblioteca estándar, en
  `herramientas/proxy-lento/`: el de la N1 perdió su fuente). Clúster propio en **127.0.0.1:55720** (base
  `adelcloud_local`), API en **8720** (`http://127.0.0.1:8720/api/v1` para AD-EL POS), proxy en 8721 y **panel en
  8722**. Llaves **públicas** `test` `fixture-a` y `-b`. `MANUAL.md` dice todo.
- **`nube.sh`**: `iniciar`, `estado`, `detener`, `reiniciar-base --si`, `destruir --si`, `api-detener`/`api-iniciar`/
  `api-reiniciar`, `admin …` (todos los comandos de `adelcloud admin`: `cuenta-crear`, `sucursal-crear`,
  `clave-generar`, `sucursal-auto`, `cuenta-suspender`/`-reactivar`, `desvincular`, `listar`, `registros`, `alertas`),
  **`reemplazos`, `reemplazo-aprobar`, `reemplazo-rechazar`** (por la API del panel, con su segundo factor calculado por
  `panel-client`; es lo que hace el propietario), **`sucursal-suspender`/`-reactivar`** (por SQL: la 1.1.0 no tiene
  orden ni ruta para la sucursal), `panel …`, `sql …`, `url owner|app`, `sim …` (el simulador) y los modos de red
  `lenta`, `cortar`, `colgar` y `normal` (los usa `scripts/nube-local-e2e.py` de la regresión). Es compatible con
  `desktop/e2e/cloud-flow.ts`, `scripts/browser-tests.py` y `scripts/nube-local-e2e.py` **sin cambiarlos** (mismos
  puertos, mismas órdenes y salidas: `Identificador:`, `Clave de conexión:`, `registros/api.log`).
- **Cómo hace la 1.1.0 lo que piden las pruebas**: crear cuenta y sucursal con `license_id` (CLI); encender/apagar la
  bandera (CLI `sucursal-auto`); aprobar/rechazar un reemplazo (**solo** por el panel: `POST
/api/admin/branches/{id}/replacements/{id}/approve|reject`, aprobar con `confirm_name` = nombre de la sucursal);
  suspender/reactivar la cuenta (CLI y panel); la sucursal (ni CLI ni panel: SQL); desvincular (CLI, apaga la bandera);
  la clave (CLI, se imprime una vez). La nube local nunca escribe una clave en `registros/`.
- **Comprobado (resultado real)**: `iniciar` (2,0 s), `estado`, salud `{"status":"ok","environment":"test"}`; con el
  simulador: `branch_not_ready` → cuenta y sucursal → `ready` → vincular → `already_linked`; B con la misma licencia
  (revisión mayor): `replacement_pending_approval` + destino + `replacement: null` → pedir el cambio (409, solicitud
  guardada) → `pending` («Ya pediste…») → rechazar por el panel → `rejected` con su hora → pedir otra vez → aprobar →
  `ready` «reemplazará» → vincular → A: `installation_unlinked` (`replaced`); A con la licencia vieja:
  `license_invalid`; `auto_link_disabled` (desvincular desde la nube y con la bandera apagada); `account_suspended`
  (cuenta y sucursal); `replacement: null` tras servir. Registro de la API a mitad del recorrido: 3 `links/auto` 200,
  2 `409 replacement_pending_approval` y 20 consultas, cada una con su código. Modos de red: `lenta 1s` (salud en 2,01 s), `cortar` (curl 56),
  `colgar` (curl 28), `api-detener` (curl 7, también con el proxy). La sesión del panel vencida se recupera sola.
  Al final: `reiniciar-base --si` («Base adelcloud_local vacía y migrada»), `detener`; 55720, 8720, 8721 y 8722 libres;
  ninguna `CLD-…` en `registros/` ni en `postgres.log`.
- **Límites por dirección** (en la memoria de la API, no configurables): 10 vinculaciones por hora (clave o
  automáticas), **5 rechazadas** por hora (un 409 de reemplazo cuenta), 60 consultas automáticas por hora. Todo sale de
  127.0.0.1: `nube.sh api-reiniciar` los pone en cero (N3-D15).

### 6. Las pruebas de la Fase D

- **Vitest** (Fase C, `npm test`): `desktop/src/pages/stageN3Cloud.test.tsx` (nuevo; mock de `@tauri-apps/api/core`
  con `vi.hoisted` y `rememberServerCapabilities`, como `stageN2Cloud.test.tsx`): cada `state` de la tabla del punto 4;
  el aviso v2 con destino (y en la clave, sin destino); los tres botones mandan `notice_accepted: true`,
  `notice_version: '2'`, `target` e `intent`; «Pedir el cambio» apagado después del 409; «Volver a revisar» apagado
  `recheck_wait_seconds` (temporizadores falsos); el `server_id` con la solicitud pendiente; sin la clave con
  `already_linked`, `account_suspended`, `linked_elsewhere` y `license_invalid`; sin la capacidad, solo la clave; el
  aviso de la pantalla principal (solo con `cloud.manage` y la capacidad, abre la pantalla, se cierra y no vuelve con la
  misma revisión, vuelve con otra); ningún código interno ni inglés salvo el `server_id`. `services/cloud.test.ts` (la
  versión 2) y `stageN2Cloud.test.tsx` (el texto v2 en la clave).
- **Go** (Fase B; integración con `$SP/iso.sh`, la nube simulada `cloudtest` con contadores por ruta):
  1. `administration`: **ningún camino vincula sin la aceptación** — para `connect`, `recover` y `replace`, sin
     `notice_accepted`, con `false`, sin versión o mal formada → 400 `CLOUD_NOTICE_REQUIRED` y la nube simulada recibe
     **cero** peticiones; y el ciclo, con licencias aceptadas, nunca llama a `/links/auto`;
  2. `cloudsync`: **solo en los tres momentos** — `New` + `Run` con una licencia cuyo SHA-256 no está guardado: cero
     consultas; muchas `Status(ctx, true)`: cero; `OnLicenseAccepted` → una en el ciclo; la ruta → una;
  3. **una a la vez y reutilizada** — N llamadas a la vez: una salud, un desafío y una consulta; dentro de los 2 min,
     la guardada (`fresh: false`); después, otra; el `Retry-After`; 10 s sin respuesta;
  4. **una vez por revisión** — otra aceptación sin revisión nueva, o reiniciar: ninguna; revisión nueva: una; la 0035
     guarda el SHA-256 (con PostgreSQL);
  5. `administration`: **sin permiso, ni consulta ni vínculo** — sin `cloud.manage`, 403 en las tres rutas y cero
     peticiones.
     Más: `database/stagen3_upgrade_test.go` (la 0035 sobre el esquema 34, solo agrega, sus `CHECK`), la capacidad, las
     variables de prueba en `cmd/ad-el-pos-server`, y `cargo test` de `api.rs`.
- **Playwright contra la nube local** (Fase D): `desktop/e2e/workflow-stagez-n3-autolink.spec.ts` (después de
  `workflow-stagez-n2-cloud` y antes de `workflow-zz-test-data`), Chromium y WebKit, en el Go compartido como la N2:
  - **La licencia** con `cloud` y un `license_id` conocido: `control.installLicense(identity, [...defaultTestLicense,
'--cloud', 'plan', '--license-id', <uuid>, '--revision', 'N'])` desde otra terminal (`license-test issue` ya acepta
    `--license-id` y `--revision`); al final `restoreTestLicense`.
  - **La consulta de fondo**: el Go compartido arranca con `ADEL_TEST_CLOUD_ADDRESS=http://127.0.0.1:8720` y
    `ADEL_TEST_CLOUD_AUTO_REUSE=5s` solo cuando hay nube local (N3-D14); crear la sucursal **antes** de instalar la
    licencia hace que el aviso de la pantalla principal aparezca.
  - **La «otra computadora» es el simulador de la nube** (`nube.sh sim`, N3-D15), con la misma `license_id` y una
    revisión **menor** que la del Go (si no, `license_invalid` `stale_revision`). No hace falta un segundo Go.
  - **Los seis escenarios**: (1) conectar automáticamente: sucursal → licencia → el aviso de inicio (y un usuario sin
    `cloud.manage` no lo ve) → «Lista para conectar» con el destino y el aviso → «Aceptar y conectar» → conectada,
    `cloud.linked` con `method: auto`, la nube lo dice (`admin listar`); (2) recuperar: `nube.sh api-detener`,
    «Desconectar» → «Desconectar solo en esta computadora» (N2-D9), `api-iniciar`, la consulta dice `already_linked` →
    «Recuperar la conexión»; (3) el simulador conectado → «Pedir el cambio» (409; el botón se apaga) → «Volver a
    revisar»: «Pediste el cambio el…» con el `server_id` → `nube.sh reemplazo-rechazar` → «rechazó» → pedirlo otra vez
    → `reemplazo-aprobar` → «El administrador aprobó…» → «Aceptar y conectar»; el simulador queda `installation_unlinked`;
    (4) la bandera apagada (`admin sucursal-auto --estado apagada`): el texto y la clave; (5) la cuenta suspendida
    (`admin cuenta-suspender`): solo el texto, sin la clave; (6) la sucursal que no existe: `branch_not_ready`,
    «Volver a revisar» y la clave.
  - `cloud.restartAPI()` (`nube.sh api-reiniciar`) al empezar la especificación (los límites por IP; con dos motores la
    corrida se pasaría de 10 vinculaciones por hora).
  - **Sin la nube local** (`browser-tests.py` normal, Windows): `test.skip` con `localCloudSkipReason`, y sin
    `ADEL_TEST_CLOUD_ADDRESS` el Go no consulta nada (la dirección de la compilación no está permitida en `test_mode`).
  - **Arnés de los agentes**: `$SP/pw-iso.py` desde `$SP/pw-iso.py.n2-modelo` con `ADEL_PW_NUBE=$SP/nube-local` y las
    dos variables nuevas en el Go compartido; puertos 8611–8615.

### 7. La Fase E (solo plan; nada contra servidores reales hasta entonces)

- **Instancias** (como la Fase D de la N2): copiar `~/.adel-pos-dev/instancias-n2/herramientas/` (`levantar.sh`,
  `g.py`, `scan.py`, `resumen.py`, `datos.py`) a `~/.adel-pos-dev/instancias-n3/herramientas/`, con `levantar.sh
--instancia a|b`: **A** en 8411/8412 y **B** en 8421/8422, bases `adel_pos_test_n3a_*`/`n3b_*` en 55499, identidades
  **nuevas** (`instancias-n3/a`, `instancias-n3/b`), binario de desarrollo del árbol de la etapa, `test_mode`,
  `license_server_url https://licensing.sicrat.com`, `--en-linea --nube --intervalo 5s`; `levantar.sh` quita
  `ADEL_TEST_CLOUD_ADDRESS` y `ADEL_TEST_CLOUD_AUTO_REUSE` (contra la nube real, los 2 min de verdad). `g.py` solo
  acepta `n2` (`ALLOWED = {"n2"}`) y redacta toda salida; `scan.py` busca los códigos al final de cada parte.
- **La pantalla contra ellas**: Playwright con `native-driver.ts` (`ADEL_BROWSER_SERVER_URL`,
  `ADEL_BROWSER_PROVISIONING`), una especificación solo de la fase y sin commit, capturas en tema claro.
- **La licencia**: el avance de la N2 (Fase D, Parte 1) ya identificó que `8851c61d-…` es **«n2»** (N3-D22). Se
  confirma activándola en A y comparando el `license_id` que devuelve `g.py status` (nunca se escribe un código).
- **La lista (guía 15.3 y especificación §6), con cada parada del propietario:** 0. **Parada P0 (antes de empezar).** Al propietario: «En el panel de ADEL POS Cloud, en la cuenta "AD-EL POS
  desarrollo", abre la sucursal "Pruebas" y confirma: licencia `8851c61d-…`, "Conexión automática" encendida, sin
  computadora conectada y sin solicitudes de reemplazo. En el panel de licencias, confirma que la licencia "n2"
  trae Reportes en línea (cloud) vigente, que no está activa en ninguna computadora y que le queda al menos una
  transferencia.» (Se comprueba que `cloud.sicrat.com` ya es 1.1.0 sin firmar: `POST /api/v1/links/auto/check` con
  un cuerpo vacío da `400 invalid_request`, no `404 not_found`.)
  1. A activa «n2» (`g.py activate n2`): la consulta de fondo → el aviso de inicio y «Lista para conectar: AD-EL POS
     desarrollo — Pruebas».
  2. Datos sintéticos en A (`datos.py`), «Aceptar y conectar»: suben (historial completo) y el corte cuadra
     (`checkpoint.result: match`).
  3. «Desconectar» en A → la consulta dice `ready` otra vez → «Aceptar y conectar» (guía 1 bis.6). «Recuperar la
     conexión» (`already_linked`) se prueba en Playwright; en la real, solo si el coordinador lo decide (P2 abajo).
  4. **Parada P1.** «En el panel, sucursal "Pruebas", apaga "Conexión automática".» B no existe aún: A se desconecta
     y su consulta da `auto_link_disabled` con la clave. «Vuelve a encenderla.» A se conecta otra vez.
  5. **Cambio de computadora.** B activa «n2» → `409 LICENSE_ACTIVATION_LIMIT` (`transfer_available`) →
     `license/transfer` en B (**usa una transferencia**, autorizada por la §6). La consulta de fondo de B:
     `replacement_available` → «Pedir el cambio» → 409. **Parada P2**: «En el panel, sucursal "Pruebas", en
     "Solicitudes de reemplazo" aparece la computadora `<server_id de B>`: presiona "Rechazar".» B, «Volver a revisar»:
     «rechazó». B pide otra vez. **Parada P3**: «Aprueba esa solicitud (escribe "Pruebas" para confirmar).» B, «Volver
     a revisar»: «El administrador aprobó…» → «Aceptar y conectar» → B sube sus datos. A deja de enviar con
     `installation_unlinked` (su pantalla: «Estaba conectado a…»).
  6. Si el propietario quiere (**parada P4**): B «Desconectar»; «En el panel, suspende la cuenta "AD-EL POS
     desarrollo" (escribe su nombre).» B consulta: solo el texto de la cuenta suspendida, sin la clave. «Reactívala.»
     B consulta: `ready`. (A no sirve aquí: su licencia vieja da `license_invalid` antes.)
  7. Al terminar: B desconecta y libera «n2» (`g.py deactivate`); se anota la transferencia usada, que la sucursal
     queda sin vincular con «Conexión automática» encendida y con las épocas de A y B, y las solicitudes de reemplazo
     (rechazada y usada). **Parada P5**: el propietario decide qué borrar.
- Si la nube no se comporta como el contrato: se anota como defecto con la petición y la respuesta (sin códigos ni
  claves), no se rodea.

### 8. La Fase F

- **Revisión independiente** (un agente): la firma (los dos prefijos de `SignCloud`, los 19 rechazos, que ningún
  mensaje de licencias pase), que **ningún camino vincule sin la aceptación** (rutas, servicio, ciclo de fondo,
  `cloud/unlink elsewhere`, la clave) y que **la consulta no sature la nube** (una a la vez, 2 min, `Retry-After`,
  nunca al arrancar, nunca en `Status`, una vez por revisión; peor caso 30 por hora).
- **Regresión completa, una sola vez**, como la Fase E de la N2 (ORIGEN de los dos contratos, la referencia, el
  verificador de licencias, `format`/`format-check`/`sync-metadata.mjs --check`, Go con `-race` y Windows, los 20
  paquetes de integración con `$SP/iso.sh`, `test-scripts.sh` del `.pkg`, `tsc` y `npm run build`, Vitest, `cargo
test`, Playwright completo Chromium y WebKit con `--nube` y `scripts/nube-local-e2e.py` contra `$SP/nube-local`).
  `reports/operational` **no puede caer entre 00:00 y 05:00**: la de la N2 duró 1 h 20 min (09:48–11:09, con la
  integración y Chromium a la vez); empezarla entre las 06:00 y las 21:00 de Monterrey, con `caffeinate -di`, la pantalla
  sin bloquear y la Mac conectada a la corriente.
- **Versión 0.22.0**: `config/product.json` (`version`; `schema_version` ya en 35 desde la Fase B) y `./scripts/dev.sh
sync` (escribe `backend/internal/product/metadata.json`, `desktop/src/generated/product.json`,
  `desktop/package.json`, `tauri.conf.json`, `Cargo.toml`), y a mano `desktop/package-lock.json` (2 lugares) y
  `desktop/src-tauri/Cargo.lock` solo en `ad-el-pos-desktop`. **`min_client_versions` no cambia**: la capacidad nueva
  decide qué ve cada escritorio (uno 0.21.0 con el servidor 0.22.0 ve solo la clave, que no cambió).
- **`.pkg` 0.22.0** sobre una copia `git archive`: comprobar con `pkgutil --expand-full` que no lleva `*.pem`, `*.key`,
  `*.lic`, `*.licreq`, `*.unlock`, `*.adelmig`, `vectors.json`, `identity/`, `license-test`, `cloud-link.json` ni
  archivos de prueba; ninguna `CLD-…`; `scan.py` sin los códigos; `strings` del servidor con `https://cloud.sicrat.com`
  y sin `-tags=adelpos_production`. Las dos variables nuevas solo actúan con `test_mode`. Aplica la 0035. **Parada**: lo
  instala el propietario; después, solo lectura: versión 0.22.0, esquema 35 y su `…-antes-de-migrar.dump`.
- Fusión en `main` y push.

### 9. Contradicciones y preguntas

| Dónde                                         | Qué                                                                                                                                                                                                                                                                                             | Propuesta                                                                 |
| --------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------- |
| Especificación §3.2 contra contrato 5 bis.5   | Con `cloud_inactive`, la especificación no nombra la clave; el contrato la ofrece con cualquier error salvo tres                                                                                                                                                                                | Manda el contrato: también la clave (N3-D2)                               |
| Especificación §6, paso 3 contra guía 1 bis.6 | «Desconectar» (`by_installation`) cierra la vinculación en la nube: la consulta dice `ready`, no `already_linked`; «Recuperar la conexión» solo aparece si la nube sigue vinculada y aquí no (restaurar un respaldo sin el archivo de la vinculación, o «Desconectar solo en esta computadora») | N3-D21 y la pregunta P2                                                   |
| Especificación §6 contra el avance de la N2   | Dice «si no es ninguna de las tres, para»; la de `8851c61d-…` es la cuarta, «n2», ya identificada en la N2                                                                                                                                                                                      | N3-D22: se usa «n2» y se confirma activándola                             |
| Especificación §3.1                           | Sin destino «la primera frase se omite y el resto queda igual»: el resto empieza «Al conectarla», que ya no tiene a qué referirse                                                                                                                                                               | Pregunta P1                                                               |
| Especificación §2.1 contra guía 1 bis.6       | «Solo si la instalación no está vinculada»: con la vinculación cerrada por la nube (`installation_unlinked`/`not_linked`) cuenta como no vinculada, como en `Link`                                                                                                                              | Incluido en N3-D7                                                         |
| Guía 1 bis.1                                  | Permite consultar «a lo más una vez por hora» con la pantalla abierta                                                                                                                                                                                                                           | AD-EL POS no consulta en ningún ciclo (la especificación es más estricta) |

**Preguntas para el propietario** (solo las que cambian algo):

- **P1. El aviso sin destino (la clave).** ¿Se queda «Al conectarla, sus datos se guardan…» (literal) o «Al conectar
  esta computadora, sus datos se guardan…»? Mientras no conteste, se usa el literal (y la parte en negritas es «Al
  conectarla, sus datos se guardan en ADEL POS Cloud», como en la v1).
- **P2. «Recuperar la conexión» en la prueba real.** ¿Basta con desconectar y volver a conectar (lo que dice la guía), o
  quiere también el caso de verdad (restaurar en A un respaldo anterior a la vinculación, sin su archivo de la
  vinculación)? En Playwright se prueba de todos modos.
- **P3. La Fase E usa una transferencia de «n2»** (paso 5) y, si quiere, suspende la cuenta (paso 6). ¿Confirmado?

### 10. Decisiones propuestas

- **N3-D1. Manda el contrato 1.1.0**: la sucursal o la cuenta suspendidas dan `account_suspended` (en la consulta y en
  la vinculación); con él, solo el `message`, sin la clave ni nada que vincule. Motivo: corrección 2 (segunda opción) y
  precisión 2.
- **N3-D2. `cloud_inactive` ofrece también la clave**, además de «Buscar actualización» y «Volver a revisar». Motivo:
  contrato 5 bis.5 (la clave con cualquier error, salvo tres) y guía 1 bis.3 (se puede vincular sin `cloud`; los lotes
  esperan).
- **N3-D3. `already_linked` no ofrece la clave**: el destino, el aviso y «Recuperar la conexión». Motivo: no es un
  error; ni la especificación ni la guía la ponen, y recuperar conserva la época y las secuencias.
- **N3-D4. Tres rutas**: `GET cloud/auto-check` (lo guardado, local), `POST cloud/auto-check` (la consulta) y `POST
cloud/auto-link`; `GET cloud/status` no cambia. Motivo: la relectura de 30 s y el aviso de inicio nunca deben llamar a
  la nube; `cloud/status` vinculada sí llama a `GET /status`.
- **N3-D5. `cloud/auto-link` se compara con la última consulta guardada** (intención y destino) y responde
  `CLOUD_AUTO_TARGET_CHANGED` si no coincide. Motivo: «el destino que vio la persona» solo se puede comprobar contra lo
  que se le mostró; la nube vuelve a comprobar todo.
- **N3-D6. La reutilización**: 200 → 2 min; error de la nube → 2 min o `Retry-After` si es mayor; sin respuesta →
  10 s; se olvida al vincular, desconectar, después de una vinculación automática con respuesta de la nube y con otra
  licencia. Motivo: especificación §2.1 y peor caso de 30 consultas por hora (la mitad del límite), sin hacer esperar
  2 min a quien recuperó el internet.
- **N3-D7. La consulta de fondo** solo después de `OnLicenseAccepted` en este proceso (bandera que nace apagada), en el
  ciclo sin vinculación (o cerrada por la nube), con `cloud` activa o en gracia, dirección permitida, entorno igual y
  un SHA-256 distinto del guardado; nunca llama a `POST /links/auto`. Motivo: §2.1 («nunca al arrancar»; «nunca se
  vincula en segundo plano»).
- **N3-D8. La 0035** agrega `auto_check_license_sha256`, `auto_check_ready` y `auto_check_at` a `app.cloud_state`.
  Motivo: §2.3 (el SHA-256) más lo justo para que el aviso de inicio sobreviva a un reinicio sin volver a consultar;
  ningún nombre empieza con `last_` (prueba de la N1).
- **N3-D9. El aviso de inicio** sale de `notice` de `GET cloud/auto-check` y se cierra en esta computadora por usuario
  y revisión (`localStorage`). Motivo: el modelo de la L1 (avisos diarios) y el de respaldos; no hace falta otra ruta
  ni otra columna.
- **N3-D10. Capacidad `cloud-auto-link-v1`; operaciones `cloud_auto_status` (12 s), `cloud_auto_check` y
  `cloud_auto_link` (155 s)**; `min_client_versions` sin cambio. Motivo: §2.2 y N2-D5.
- **N3-D11. El aviso v2** con destino en los tres botones automáticos (el botón es la aceptación) y sin la primera
  frase en la clave, `notice_version` 2 en los dos caminos. Motivo: §3.1; el contrato no da el destino antes de
  vincular con clave.
- **N3-D12. Auditoría**: `cloud.linked`/`cloud.link_failed` con `method` (`auto` o `link_code`), `intent` y el destino
  visto; `cloud.replacement_requested` con el 409; la consulta no se audita. Motivo: §2.2; la consulta no cambia nada y
  se repite al abrir la pantalla.
- **N3-D13. `installation_linked_elsewhere`**: se muestra la vinculación (de `GET /status`) y «Desconectar» llama a
  `POST /unlink` de la nube por `cloud/unlink` con `elsewhere`, **sin adoptarla**. Motivo: contrato 5 bis.5; adoptarla
  enviaría datos a otra sucursal sin que nadie aceptara el aviso.
- **N3-D14. Dos variables solo con `test_mode`**: `ADEL_TEST_CLOUD_ADDRESS` (solo loopback; reemplaza la dirección de
  la compilación en `default_address` y en la consulta de fondo) y `ADEL_TEST_CLOUD_AUTO_REUSE` (de 1 s a 2 min).
  Motivo: sin la primera, en `test_mode` la consulta de fondo nunca puede probarse (la dirección de la compilación está
  prohibida); sin la segunda, cada «Volver a revisar» de Playwright esperaría 2 min. Como `ADEL_TEST_CLOUD_INTERVAL`.
- **N3-D15. En Playwright, la otra computadora es el simulador de la nube** y la especificación reinicia la API de la
  nube local al empezar. Motivo: no hace falta un segundo Go con su licencia; los límites por IP de una corrida con dos
  motores.
- **N3-D16. La nube local usa los puertos de la N1 y la N2** (55720, 8720, 8721) más el panel en 8722. Motivo:
  `cloud-flow.ts`, `browser-tests.py` y `nube-local-e2e.py` no cambian.
- **N3-D17. Las pruebas de la firma**: los 8 casos de `auto_link_proofs` en tres niveles y las 19 variantes exactas del
  punto 3. Motivo: §1 y la revisión de la candidata.
- **N3-D18. «Pedir el cambio» se apaga después del 409** hasta la siguiente consulta. Motivo: cada intento cuenta para
  los 5 rechazos por hora (contrato 16.2).
- **N3-D19. «Buscar actualización»** es `license_refresh` (la misma de Configuración › Licencia), solo con
  `license.manage`; sin ese permiso, solo el texto. Motivo: no hay otra forma de traer una revisión nueva.
- **N3-D20. Sin consultas periódicas** con la pantalla abierta. Motivo: §2.1 es más estricta que la guía 1 bis.1.
- **N3-D21. Fase E, paso 3**: «Desconectar» → `ready` → «Aceptar y conectar»; «Recuperar la conexión» en Playwright (y
  en E solo si el propietario lo pide, P2). Motivo: guía 1 bis.6.
- **N3-D22. La licencia de la Fase E es «n2»**, identificada en la Fase D de la N2; se confirma activándola. Motivo: la
  especificación asumía una de las tres anteriores.

### 11. Plan por fase, archivos y reparto (máximo 2 agentes a la vez)

| Fase          | Archivos                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | Pruebas                                                                                                                                                       |
| ------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **A** (Go)    | `contracts/nube/v1/**` (los 17 que cambian, copiados sin cambios de `v1.1.0`), `docs/nube/INTEGRACION.md`, `contracts/nube/ORIGEN.md` (etiqueta, objeto `0637a9b6…`, commit `01a39b76…`, fecha, SHA-256 del contrato `2404c173…` y la tabla regenerada); `cloudsync/contract/doc.go`, `record-types.json` (con `./scripts/dev.sh sync`), `messages.go`, `vectors_test.go`, `signing_test.go`; `licensing/cloudsign.go`, `cloudsign_test.go`; `cloudsync/client/client.go`, `responses.go`, `errors.go`, `client_test.go`, `guard_internal_test.go`; `cloudsync/cloudtest/cloudtest.go`                   | `go test -C contracts/nube/v1/reference ./...`; la orden de `ORIGEN.md`; `contract`, `licensing`, `client`, `cloudsync` con `iso.sh`; `gofmt`, `vet`, Windows |
| **B** (Go)    | `backend/migrations/0035_nube_conexion_automatica.sql`; `config/product.json` (`schema_version` 35) y `dev.sh sync`; `cloudsync/autolink.go` (nuevo), `service.go`, `worker.go`, `operations.go`, `view.go`, `store.go` y sus pruebas (`autolink_test.go` nuevo); `administration/cloud.go` y `cloud_autolink_test.go` (nuevo); `httpapi/router.go` y su prueba; `cmd/ad-el-pos-server/cloud.go` y su prueba; `database/stagen3_upgrade_test.go` (nuevo) y `stagen2_upgrade_test.go` (el filtro); `desktop/src-tauri/src/api.rs`; `desktop/src/services/auditActions.ts` (`cloud.replacement_requested`) | Las cinco de la §5 y las de arriba con `iso.sh`; `cargo test --locked`/`cargo fmt --check`; `npm test -- src/services/auditActions.test.ts`                   |
| **C** (React) | `desktop/src/services/cloud.ts`, `services/api.ts`, `pages/cloud/CloudPage.tsx`, `CloudLinkForm.tsx`, `CloudAutoLink.tsx` (nuevo), `CloudAutoNotice.tsx` (nuevo), `App.tsx`, `pages/server/ServerOnlyPage.tsx`, estilos si hacen falta; pruebas `pages/stageN3Cloud.test.tsx` (nuevo), `services/cloud.test.ts`, `pages/stageN2Cloud.test.tsx`, `App.test.tsx` si toca                                                                                                                                                                                                                                   | `npm test`, `tsc --noEmit`, `npm run build`                                                                                                                   |
| **D**         | `desktop/e2e/cloud-flow.ts`, `workflow-stagez-n3-autolink.spec.ts` (nuevo), `workflow-stagez-n2-cloud.spec.ts` (texto v2), `scripts/browser-tests.py` (las dos variables con `ADEL_NUBE_LOCAL`); `docs/REPORTES_EN_LINEA.md`, `CLAUDE.md`, `docs/API_V1.md`, `docs/nube/ENVIO.md`; `$SP/pw-iso.py` (fuera)                                                                                                                                                                                                                                                                                               | Playwright Chromium y WebKit con la nube local (y sin ella: se omite); la especificación sola y en la suite                                                   |
| **E**         | Nada del repositorio (`~/.adel-pos-dev/instancias-n3/`)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | La lista del punto 7 con el propietario                                                                                                                       |
| **F**         | `config/product.json` y lo que escribe `sync`, `package-lock.json`, `Cargo.lock`; correcciones de la revisión                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | Revisión, regresión completa, `.pkg`                                                                                                                          |

**Reparto propuesto:**

1. **Ola 1 (en paralelo):** agente **Go: A y luego B** (un árbol desde `etapa-n3`; commit al cerrar A) ∥ agente
   **React: C** (otro árbol; trabaja contra la forma del punto 4 con `invoke` simulado). No comparten archivos: B toca
   de `desktop/` solo `src-tauri/src/api.rs` y `src/services/auditActions.ts` (y lo generado por `sync`), que C no
   toca; C agrega los nombres de las operaciones en `services/api.ts`. Si C necesita cambiar la forma, lo dice al
   coordinador en lugar de suponer.
2. **Unión A+B+C** (coordinador): `npm test` y las pruebas de Go en el árbol unido.
3. **Ola 2 (en paralelo):** agente **D** (Playwright y documentación) ∥ **revisor independiente** de A y B (y de los
   botones de C que mandan la aceptación). Las correcciones vuelven al agente Go.
4. **Fase E**: el coordinador con un agente (instancias A y B) y el propietario.
5. **Fase F**: correcciones, la regresión (un agente, una vez), la versión, el `.pkg` (coordinador) y la fusión.

Tamaño estimado: A 1–1,5 h, B 3–4 h, C 3–4 h, D 3 h, E 2–3 h con el propietario, F 4–5 h.

### 12. No comprobado

- **Nada contra `cloud.sicrat.com` ni `licensing.sicrat.com`** (Fase E). Que el servidor real ya sea 1.1.0 lo dice la
  especificación; se comprueba en P0.
- **La forma del punto 4 es diseño**: no existe código todavía. Lo comprobado es lo de hoy (N1 y N2, línea base) y la
  nube 1.1.0 con su simulador.
- De la nube solo se corrió la referencia (`go test ./...` del contrato) y el recorrido manual del punto 5; no su suite
  completa ni `scripts/e2e-local.sh` (usa 55710).
- El panel solo por su API (`panel-client`), no en un navegador.
- Los límites por IP con dos motores de Playwright están calculados, no medidos.
