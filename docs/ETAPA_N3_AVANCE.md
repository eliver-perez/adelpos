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

---

## Fase A · Contrato 1.1.0, firma y cliente (12/12/2026)

Un agente (Go), en el árbol `$SP/wt-ab`, rama `etapa-n3-ab` (desde `etapa-n3` `bc6b6a22`). Commit **`bd7a4591`**. No
se llamó a `cloud.sicrat.com` ni a `licensing.sicrat.com`, no se tocaron la instalación real ni el clúster 55710 y no
se abrió el archivo de códigos de licencia.

### Qué se hizo

- **El contrato.** `contracts/v1/` de la etiqueta `v1.1.0` (`$SP/nube`, commit `01a39b76…`, objeto `0637a9b6…`)
  copiado **sin cambios** sobre `contracts/nube/v1/` (cambian 17 archivos; ninguno se agrega ni se borra: las dos
  listas tienen los mismos 92) y la guía sobre `docs/nube/INTEGRACION.md` (`diff -r` y `cmp`: iguales).
  `contracts/nube/ORIGEN.md`: etiqueta, objeto, commit, fecha (12/12/2026, etapa N3), SHA-256 del contrato
  `2404c173…2dfe` y la tabla de los 93 archivos regenerada. `cloudsync/contract/doc.go`: `ContractVersion = "1.1.0"`;
  la copia embebida `cloudsync/contract/record-types.json` con `node scripts/sync-metadata.mjs` (solo cambió
  `contract_version`). `database/cloud_outbox_test.go` esperaba `"1.0.0"` del `record-types.json` del contrato: ahora
  `"1.1.0"` (los 55 tipos no cambian).
- **Los armadores** (`cloudsync/contract/messages.go`): `AutoLinkCheckMessagePrefix`, `AutoLinkMessagePrefix`,
  `AutoLinkMessageLines = 9`, `AutoLinkProof` (los campos de `LinkProof` sin la clave) y `AutoLinkCheckMessage` /
  `AutoLinkMessage` (como la referencia `reference/messages.go`, con `joinMessageLines`: sin licencia, con un renglón
  vacío o con un salto dentro de un valor, no se arman).
- **La firma** (`licensing/cloudsign.go`): `SignCloud` acepta además `ADELPOS-CLOUD-V1-AUTOLINK-CHECK` y
  `ADELPOS-CLOUD-V1-AUTOLINK` **comparados completos** (`==`), con **9 renglones** y el par en los renglones 6 y 7.
  Lo demás igual: sin salto final, sin `\r`, sin renglones vacíos, la llave de `signingIdentity()` y el par de la
  identidad que firma (`ErrCloudPairMismatch`). `ErrNotCloudMessage` nombra los cuatro mensajes.
- **El cliente** (`cloudsync/client`): `AutoLinkCheck(ctx, licenseJWS)` → `POST /links/auto/check` y
  `AutoLink(ctx, licenseJWS)` → `POST /links/auto`, cada intento con **su propio** desafío `link`, el mensaje de su
  ruta, la firma de `SignCloud` y el cuerpo de `POST /links` sin `link_code` (7 campos); con `challenge_invalid`, un
  reintento con otro desafío (`withChallengeRetry`). Respuestas (`responses.go`): `AutoLinkTarget` (`account_name`,
  `branch_name`, `replaces_installation`), `AutoLinkReplacement` (`status`, `requested_at`, `decided_at`),
  `AutoLinkError` (con `DetailString`) y `AutoLinkCheckResponse`; la vinculación responde `LinkResponse` (igual que
  `/links`). Códigos nuevos (`errors.go`): `branch_not_ready`, `auto_link_disabled`, `replacement_pending_approval`.
  Las guardas de `test_mode`/`AllowRemote` no cambian (están en `New` y en la conexión).
- **La nube simulada** (`cloudsync/cloudtest`): las dos rutas, con el formato del cuerpo (un `link_code` es un error),
  el desafío `link` de un solo uso de ese par y la firma con el prefijo de **cada** ruta (lo que no cuadra queda en
  `Failures`). Una sucursal de la conexión automática (`SetAutoBranch`, `SetAutoLinkEnabled`, `SetBranchSuspended`,
  `LinkOther` para «la otra computadora», `DecideReplacement`, `ExpireReplacement`, `ReplacementStatus`,
  `UnlinkReason`) que decide como la nube (comprobaciones 5 a 9 de 5 bis.5, el mismo par ya vinculado pasa la 7 y la 9,
  la vinculación con `replacement_pending_approval` guarda la solicitud, aprobada reemplaza con `replaced`, la que
  sirvió deja `replacement: null`), con los textos de la nube; `Unlink` con `by_admin`/`by_owner` apaga la bandera.

### Decisiones

- **N3-A-D1. Qué no acepta el cliente de la consulta.** Un 200 con `result` desconocido, `ready`/`already_linked` sin
  `link` con sus dos nombres, `rejected` sin `error.code`, **y `replacement_pending_approval` sin `link` con sus dos
  nombres** es `invalid_response`. Motivo: es lo que el esquema exige (reglas `if/then` de `AutoLinkCheckResponse`) y
  lo que la pantalla necesita para mostrar el destino antes de «Pedir el cambio». Lo demás se tolera (17.1): un código
  desconocido en `error`, campos de más, `cloud: null`.
- **N3-A-D2. `AutoLinkError` es su propio tipo**, no un `*APIError`: la consulta respondió 200; el rechazo es un dato
  de la respuesta. La vinculación sí devuelve `*APIError` (un 4xx de verdad), y así la ruta usa `cloudRejection` sin
  cambios.
- **N3-A-D3. La nube simulada modela la sucursal** en lugar de solo ganchos: las pruebas de la Fase B (estados, reemplazo,
  «una vez por revisión») recorren la conexión automática contra algo que se comporta como la nube y verifica cada
  firma. Los ganchos (`SetHook`) siguen para los errores raros.

### Pruebas (resultados reales)

- La orden de `contracts/nube/ORIGEN.md`: **93 OK**, ninguna diferencia. `prettier --check` de `ORIGEN.md`: OK.
- La referencia: `env GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off go test -C contracts/nube/v1/reference ./...` →
  **`ok`** (0,34 s).
- `node scripts/sync-metadata.mjs --check`: «Metadatos coherentes».
- `gofmt -l` vacío, `go vet ./...` sin avisos, `GOOS=windows GOARCH=amd64 go build ./...` OK.
- Nuevas: `contract/TestVectorsAutoLinkProofs` (los 8 mensajes armados por AD-EL POS iguales al vector y a su
  `message_sha256`, 9 renglones con el prefijo de la ruta, el par en 6 y 7, la verificación da `valid` en los 8: 3
  válidas y 5 inválidas), `contract/TestVectorsAutoLinkProofsSignedWithLicensing` (lo que se firmó en cada caso,
  reconstruido como `autoLinkProofCases` de la nube, firmado con `licensing.SignProof`: **8 de 8 iguales byte por
  byte**; contra el mensaje presentado solo verifican las 3 válidas), `TestMessagesRejectLineBreaksAndEmptyValues`
  (también los dos mensajes nuevos), `licensing/TestSignCloudSignsTheAutoLinkVectors` (`SignCloud` da las 3 firmas
  válidas con su par; la otra identidad se niega con `ErrCloudPairMismatch`; sin la huella, `ErrMachineUnverified`;
  las 5 inválidas no salen de `SignCloud`), `licensing/TestSignCloudRejectsTheAutoLinkVariants` (**las 19 variantes
  exactas** de la Fase 0 §3 dan `ErrNotCloudMessage`; los dos mensajes sin alterar sí se firman), y del cliente
  `TestClientAutoLink`, `TestClientAutoLinkReplacement`, `TestClientAutoLinkErrors` y `TestClientLoopbackGuard` (con
  las dos rutas nuevas). Las pruebas que ya existían (p. ej., «vinculación con 9 renglones» rechazada) pasan sin
  cambios.
- **Mutación** (a mano, revertida): con `bytes.HasPrefix` en lugar de `==` para los prefijos nuevos,
  `TestSignCloudRejectsTheAutoLinkVariants` falla en las variantes 7, 8 y 19.
- Integración con `$SP/iso.sh` (clúster 55499, `-race -tags=integration`), 22:55–23:00:
  `./internal/licensing ./internal/cloudsync/...` → `licensing` **106 PASS**, `cloudsync` **43 PASS**, `client`
  **11 PASS**, `contract` **29 PASS**, `engine` **19 PASS y 1 SKIP** (`TestLongPauseBoundedMemory`, solo medición),
  `records` **5 PASS**; `./internal/administration ./internal/database -run 'Cloud|Outbox|StageN1|StageN2'` →
  `administration` **7 PASS**, `database` **6 PASS**. Ninguna falla.

### No comprobado

- Nada contra una nube real ni contra la nube local 1.1.0 en esta fase (la nube local va en la Fase B).

---

## Fase B · Servicio, rutas y migración (12/12/2026)

El mismo agente (Go) de la Fase A, en `$SP/wt-ab`, rama `etapa-n3-ab`. Commits `0a5d6378` … `a91a3f12` (nueve, el
último es el formato). No se llamó a `cloud.sicrat.com` ni a `licensing.sicrat.com`, no se tocaron la instalación real
ni el clúster 55710 y no se abrió el archivo de códigos de licencia. La nube local 1.1.0 (`$SP/nube-local`) se usó en
sus puertos (55720, 8720–8722) y quedó **vacía y detenida**.

### Qué se hizo

- **Migración `0035_nube_conexion_automatica.sql`** (sección «Fase B», solo agrega): `auto_check_license_sha256`
  (`^[0-9a-f]{64}$`), `auto_check_ready` (`NOT NULL DEFAULT false`) y `auto_check_at` en `app.cloud_state`, con
  `cloud_state_auto_check_check` (SHA-256 y hora juntos; `ready` solo con SHA-256). Ningún nombre `last_*`.
  `config/product.json` `schema_version` 35 y `node scripts/sync-metadata.mjs` (`backend/internal/product/metadata.json`,
  `desktop/src/generated/product.json`). `database/stagen2_upgrade_test.go`: el filtro `compared\_checkpoint\_%`.
  `database/stagen3_upgrade_test.go` (nuevo).
- **El estado** (`cloudsync/store.go`): `autoCheckState` con su propia lectura y escritura (`LoadAutoCheck`,
  `SaveAutoCheck`: transacción corta del pool propio, `lock_timeout` 5 s, sin candado consultivo). `Save` no toca esas
  columnas (vincular y desconectar guardan el resto desde cero).
- **El servicio** (`cloudsync/autolink.go`, nuevo; cambios en `service.go`, `operations.go`, `worker.go`, `view.go`):
  - la **consulta compartida** (`sharedAutoCheck`/`flyAuto`/`queryAuto`): salud (entorno de la licencia) + desafío +
    `POST /links/auto/check` (+ `GET /status` con `installation_linked_elsewhere`), una a la vez por dirección, SHA-256
    de la licencia y `server_id`, con su propio plazo (60 s) e independiente de la petición; reutilizada 2 min (200 o
    error que respondió la nube; el `Retry-After` si es mayor, hasta 1 h), 10 s sin respuesta; olvidada al vincular
    (con clave o sin ella) o al rechazar la nube una vinculación, y al desconectar. Los 17 estados de la Fase 0 §4
    (`autoStateOf`, `failedAuto`), con `link_code` e `intent`.
  - `AutoCheck` (la ruta), `AutoStatus` (lo guardado: `notice` y `check`, sin red), `AutoLink` (compara con la última
    consulta, N3-D5; después la salud, `POST /links/auto` y, con el 200, **`completeLink`**, lo mismo que la clave:
    archivo de la vinculación, turno y `adoptLink`), `UnlinkElsewhere` (N3-D13: `POST /unlink` firmado sin tocar lo
    local ni adoptar la otra vinculación).
  - la **consulta de fondo** (`backgroundAutoCheck`, en las dos salidas sin vinculación de `runCycle`: sin vincular y
    con la vinculación cerrada por la nube), solo con la bandera `autoPending` que pone un segundo oyente de
    `OnLicenseAccepted` (nace apagada: nunca al arrancar), `cloud` activa o en gracia, dirección permitida, firma
    posible y un SHA-256 distinto del guardado; guarda la respuesta de la nube. Nunca llama a `POST /links/auto`.
  - `adoptLink` apaga `auto_check_ready` (vincular con clave, sin ella o al recuperar); `Link` (clave) olvida la consulta
    con una respuesta de la nube; `CheckLinkInput`, `Status` y la consulta usan la dirección por omisión
    (`ADEL_TEST_CLOUD_ADDRESS` con `test_mode`, o la de la compilación).
- **Las rutas** (`administration/cloud.go`): `GET`/`POST cloud/auto-check` y `POST cloud/auto-link` (N3-D4); el orden de
  `cloud/auto-link`: permiso → cuerpo (`VALIDATION_ERROR`, sin campos desconocidos) → **el aviso**
  (`CLOUD_NOTICE_REQUIRED`, en los tres `intent`, sin tocar la nube) → `intent` y `target` → `CLOUD_NOT_AVAILABLE`;
  después, fuera de la transacción, `CLOUD_ALREADY_LINKED`, la firma, `CLOUD_LICENSE_REQUIRED`, la dirección y
  `CLOUD_AUTO_TARGET_CHANGED` (`details.reason` `no_check`/`state`/`target`). `cloud/unlink` con `elsewhere` y
  `address`. Auditoría (N3-D12): `cloud.linked` con `method: "auto"`, `intent`, `notice_version`, `target`,
  `cloud_url`, `link_id`, los nombres, `replaced_installation`, `cloud_active` y `new_epoch`;
  `cloud.replacement_requested` (con `server_id`) con el 409 `replacement_pending_approval`; `cloud.link_failed` con
  `method: "auto"` en lo demás; `cloud/link` agrega `method: "link_code"`; `cloud.unlinked`/`unlink_failed` con
  `elsewhere: true` y los nombres. La consulta no se audita.
- **La tabla de la licencia** (`licensing/operations.go`): `POST cloud/auto-check` es una lectura (F6), como el estado;
  `cloud/auto-link`, administración (como `cloud/link`).
- **Capacidad** `cloud-auto-link-v1` (`httpapi/router.go`, prueba en `capability_n1_cloud_test.go`).
- **Variables de `test_mode`** (`cmd/ad-el-pos-server/cloud.go`, N3-D14): `ADEL_TEST_CLOUD_ADDRESS` (solo loopback,
  `client.LoopbackAddress`) y `ADEL_TEST_CLOUD_AUTO_REUSE` (1 s a 2 min); sin `test_mode` no hacen nada (y
  `cloudsync.New` las vuelve a ignorar sin `TestMode`).
- **Rust** (`desktop/src-tauri/src/api.rs`, N3-D10): `cloud_auto_status` (`GET cloud/auto-check`, plazo normal de
  12 s), `cloud_auto_check` y `cloud_auto_link` (155 s, `cloud_online`), con su prueba en `cloud_routes_are_closed`.
- **Escritorio**: `cloud.replacement_requested` en `desktop/src/services/auditActions.ts`.
- **Cliente** (`cloudsync/client`): `Problem()` y `LoopbackAddress`. **Nube simulada**: `Challenges()`.
- **`scripts/nube-local-e2e.py`**: escenario nuevo `automatica` (no corre por omisión: `--escenarios automatica`, sola
  o después de las demás); otro servidor de prueba en `--puerto + 2` con las dos variables de prueba; los escenarios que
  ya existían no cambian (solo `Pos.start` quita además las dos variables nuevas del entorno heredado).

### Decisiones

- **N3-B-D1. Lo de la consulta de fondo tiene su propia lectura y escritura** (`LoadAutoCheck`/`SaveAutoCheck`). Motivo:
  `adoptLink` y `Unlink` guardan `syncState{}` desde cero; con las columnas dentro de `Save`, vincular o desconectar
  borrarían «una vez por revisión».
- **N3-B-D2. `notice` solo lo enciende la consulta de fondo, y vincular lo apaga.** La consulta de la pantalla no lo
  toca (especificación §3.3: «cuando la consulta de fondo dijo `ready`»). Vincular (con clave, sin ella o al recuperar)
  apaga `auto_check_ready` y conserva el SHA-256: después de desconectar, el aviso no reaparece con la misma revisión.
- **N3-B-D3. La revisión se da por consultada solo con una respuesta que no cambia al repetirla**: un 200 de la
  consulta, `404 not_found` (nube anterior), otro entorno o un error no reintentable. Con un error reintentable (5xx,
  `rate_limited`, `challenge_invalid` dos veces) o sin respuesta, el ciclo lo vuelve a intentar cuando vence la
  reutilización (a lo más una vez por ciclo, cada 5 min). Motivo: si un 503 diera por consultada la revisión, el aviso
  de inicio nunca aparecería.
- **N3-B-D4. La consulta compartida guarda una sola respuesta** (la última llave). `GET cloud/auto-check` da en `check`
  la guardada si es de la licencia y el par de ahora, con cualquier dirección. `cloud/auto-link` exige la de la llave
  exacta (dirección, licencia y par), aunque ya no se reutilice: la nube vuelve a comprobar todo.
- **N3-B-D5. Un estado de la solicitud de reemplazo desconocido** (una 1.x posterior) es `rejected_other`: el texto de
  la nube y la clave, sin botón que escriba en la nube.
- **N3-B-D6. `POST cloud/auto-check` es una lectura en la tabla de la licencia** (F6, sin fecha), como `GET
cloud/status`. Motivo: no cambia nada aquí ni en la nube, y con el prefijo `cloud/` quedaba como administración con
  fecha (se negaría con la hora no confiable).
- **N3-B-D7. `target` acepta `replaces_installation`** (se ignora), para que la pantalla pueda devolver el destino tal
  como lo dio la consulta (`$SP/forma-cambios.md`).
- **N3-B-D8. `ADEL_TEST_CLOUD_ADDRESS` es «la dirección por omisión» en todo** (`default_address` de las dos rutas, la
  consulta de fondo y `cloud/link` sin dirección), no solo en la consulta. Motivo: que la pantalla de la clave y la
  automática digan lo mismo en Playwright; sin `test_mode` no existe.

### Pruebas (resultados reales)

- Nuevas en `cloudsync` (sin base, `-race`): `TestAutoCheckOnlyInTheThreeMoments` (New + Run con 5+ ciclos, 20 `Status(ctx,
true)` y 20 `AutoStatus`: **cero** peticiones y cero desafíos; la aceptación de una licencia nueva: una consulta en
  el ciclo [salud 1, desafío 1, consulta 1] y se guarda; más ciclos: ninguna; la pantalla dentro de los 2 min: la
  guardada; al vencer, otra; vincular con clave apaga el aviso y desconectar no lo enciende; **cero `POST
/links/auto`**), `TestAutoCheckOneAtATimeAndReused` (16 llamadas a la vez → `[consultas 1, vinculaciones 0, saludes 1,
desafíos 1]`, las 16 con la misma respuesta y 120 s de espera; a 119 s la guardada con 1 s; al vencer, otra;
  `rate_limited` con `Retry-After` 300 → 300 s; sin respuesta → 10 s; `ADEL_TEST_CLOUD_AUTO_REUSE` 5 s solo con
  `test_mode`), `TestAutoCheckOncePerRevision` (la misma licencia otra vez, ciclos después de vencer la reutilización o
  un reinicio: ninguna; revisión nueva: una; con 503: no se guarda y se reintenta al vencer; con la bandera apagada se
  guarda sin aviso; una licencia sin `cloud`: ninguna), `TestBackgroundCheckAfterTheCloudClosedTheLink`,
  `TestAutoCheckStates` (los 17 estados con su `link_code`, `intent`, destino y textos; «Pedir el cambio» vincula si la
  otra se desconectó), `TestAutoCheckPreconditions`, `TestAutoLinkComparesAndUsesTheLinkPath`, `TestUnlinkElsewhere`.
  Con PostgreSQL: `TestPostgresAutoCheckState` (`Save` no toca la consulta de fondo; la base rechaza `ready` sin
  SHA-256), `database/TestStageN3Upgrade` (la 0035 sobre el esquema 34 con datos de la 0.21.0: solo agrega, repetible,
  las tres columnas exactas, vacías, y sus `CHECK`).
- Nueva en `administration` (integración): `TestCloudAutoLinkRoutes` (sin `cloud.manage`: 403 en `GET`/`POST
cloud/auto-check`, `POST cloud/auto-link` y `cloud/unlink` con `elsewhere`, cuatro `access.denied` y **cero**
  peticiones; **8 variantes del aviso en cada uno de los tres `intent` (24)** → 400 `CLOUD_NOTICE_REQUIRED`, también con un
  `intent` o un destino inválidos, cero peticiones y ninguna auditoría `cloud.*`; la consulta reutilizada; aceptar y
  conectar con su auditoría; pedir el cambio → `cloud.replacement_requested` con el `server_id`; el reemplazo aprobado
  con `replaced_installation: true`; el método con la clave; desconectar en otra sucursal; el aviso de inicio tras
  aceptar una licencia y un ciclo; ninguna `POST /links/auto` del ciclo).
- `httpapi/TestCloudAutoLinkCapability`, `cmd/TestCloudTestAddress` y `TestCloudTestAutoReuse`,
  `licensing/TestClassify…` (las tres rutas nuevas en la tabla), `administration/TestEveryOperationHasItsLicenseClass`
  (430 operaciones, con las tres nuevas del puente).
- **Mutaciones** (a mano, revertidas): sin la bandera `autoPending`, `TestAutoCheckOnlyInTheThreeMoments` falla («lo
  guardado al arrancar» con aviso); sin la reutilización ni el vuelo compartido, `TestAutoCheckOneAtATimeAndReused` falla
  (`[16 0 16 16]`); sin la comprobación del aviso en `cloud/auto-link`, `TestCloudAutoLinkRoutes` falla (409 en lugar
  de 400).
- `cargo fmt --check` OK; `cargo test --locked` (con `CARGO_TARGET_DIR=$SP/cache/target-ab`): **125 passed, 0 failed,
  4 ignored** (entre ellas `cloud_routes_are_closed`). `npm test -- src/services/auditActions.test.ts` (corre toda la
  carpeta `src`): **118 archivos, 1144 pruebas, todas bien**.
- `gofmt -l` vacío, `go vet ./...` sin avisos, `GOOS=windows GOARCH=amd64 go build ./...` OK,
  `node scripts/sync-metadata.mjs --check` «Metadatos coherentes», `./scripts/dev.sh format` (solo
  `auditActions.ts`) y `./scripts/dev.sh format-check` OK.
- **Contra la nube local 1.1.0** (`scripts/nube-local-e2e.py --escenarios vincular,desvincular,automatica`, servidor y
  `license-test` compilados del árbol en `$SP/ab-bin`, clúster 55499, 23:24–23:25): **«PRUEBA CONTRA LA NUBE LOCAL: TODO
  BIEN»** (antes, una corrida de solo `automatica`, también bien). `vincular` y `desvincular` (los de la N1) sin
  cambios, bien. `automatica`: sin sucursal, la consulta de fondo y la de la pantalla dicen `branch_not_ready` (con la
  clave, sin aviso); con la sucursal y otra revisión, la de fondo dice `ready` y aparece el aviso con la `license_id` y
  la revisión 3; sin el aviso, `CLOUD_NOTICE_REQUIRED` en los tres `intent`; «Aceptar y conectar» → vinculada (una
  vinculación activa de ese `server_id` en `core.links`), auditada `method: auto`, al día en 1,1 s; `already_linked`
  (desconectar solo aquí con la API detenida) → «Recuperar la conexión» con **el mismo `link_id`**; desconectar →
  `ready` otra vez; bandera apagada → `auto_link_disabled` con la clave; cuenta suspendida y sucursal suspendida →
  `account_suspended` sin la clave; el simulador conectado (revisión 4) y el POS con la revisión 5 →
  `replacement_available` → pedir el cambio (409, `cloud.replacement_requested`) → `replacement_pending` →
  `reemplazo-rechazar` → `replacement_rejected` con `decided_at` → pedirlo otra vez → `reemplazo-aprobar` →
  `ready_replacing` → conectar; el simulador queda `installation_unlinked` y la auditoría dice
  `replaced_installation: true`. Lo que pidió ese servidor (registro de la API, por su `server_id`): 15 consultas
  (6 sin rechazo —`ready`, `already_linked`, `ready_replacing`—, 2 `branch_not_ready`, 1 `auto_link_disabled`, 2
  `account_suspended` y 4 `replacement_pending_approval`, todas `200`) y 5 `POST /links/auto` (3 `200` y 2
  `409 replacement_pending_approval`). Ninguna `CLD-` en `registros/` ni en `server.log`. Al final:
  `reiniciar-base --si` («vacía y migrada»), `detener`; 55720, 8720–8722, 8730 y 8732 libres; 0 bases
  `adel_pos_test_*` en 55499.
- Integración completa de lo tocado con `$SP/iso.sh` (`licensing`, `cloudsync/...`, `administration`, `database`,
  `httpapi`, `apicontract`, `cmd/ad-el-pos-server`; `-race -tags=integration`, 23:28–23:38, sobre `a91a3f12`):
  **ninguna falla**. `licensing` 106 PASS, `cloudsync` 52, `client` 11, `contract` 29, `engine` 19 PASS y 1 SKIP
  (`TestLongPauseBoundedMemory`, solo medición), `records` 5, `administration` 50 (325 s), `database` 33, `httpapi` 14,
  `apicontract` 6 y `cmd/ad-el-pos-server` 13 (pruebas de primer nivel).

### No comprobado

- Nada contra `cloud.sicrat.com` ni `licensing.sicrat.com` (Fase E).
- La pantalla (Fase C) contra estas rutas: la forma se cumplió según la Fase 0 §4 con las precisiones de
  `$SP/forma-cambios.md`; la unión A+B+C la hace el coordinador.
- Playwright (Fase D). El peor caso de la consulta por hora está calculado (pantalla: a lo más 30 por llave con la
  reutilización de 2 min; fondo: una por revisión, reintentada a lo más cada ciclo mientras la nube falle con un error
  reintentable), no medido con relojes reales largos.

### Para el revisor

- **La firma**: `licensing/cloudsign.go` `cloudMessagePair` (el caso de los dos prefijos nuevos, comparados con `==`, 9
  renglones, par en 6 y 7; lo de antes sin cambios). Los armadores: `cloudsync/contract/messages.go` `autoLinkMessage`
  (con `joinMessageLines`). Pruebas: `licensing/cloudsign_test.go` `TestSignCloudSignsTheAutoLinkVectors` y
  `TestSignCloudRejectsTheAutoLinkVariants` (las 19), `cloudsync/contract/vectors_test.go` `TestVectorsAutoLinkProofs`,
  `signing_test.go` `TestVectorsAutoLinkProofsSignedWithLicensing`.
- **Ningún camino vincula sin la aceptación**: la única llamada a `POST /links/auto` es `client.AutoLink`
  (`cloudsync/client/client.go`, `routeAutoLink`); su único llamador es `cloudsync.(*Service).AutoLink`
  (`cloudsync/autolink.go`); el suyo, `completeCloudAutoLink` (`administration/cloud.go`), que solo se alcanza desde el
  caso `"cloud/auto-link"` de `cloudRoutes`, que exige `cloudNoticeAccepted` antes de leer `intent` o `target` y antes
  de mirar el servicio (`grep -rn '\.AutoLink(' backend --include='*.go'` sin las pruebas da esas dos llamadas). La
  consulta de fondo (`backgroundAutoCheck`) solo llega a `sharedAutoCheck` → `queryAuto` (salud, consulta y `GET
/status`). `UnlinkElsewhere` solo llama a `POST /unlink` y no escribe nada local. La clave (`cloud/link`) sigue con el
  mismo aviso (ahora por `cloudNoticeAccepted`). Pruebas: `TestCloudAutoLinkRoutes` y la mutación anotada arriba;
  `Count(RouteAutoLink) == 0` en `TestAutoCheckOnlyInTheThreeMoments` y `TestAutoCheckOncePerRevision`.
- **La consulta no satura la nube**: `cloudsync/autolink.go` `sharedAutoCheck`/`flyAuto` (un vuelo por llave, la
  respuesta guardada hasta `until`), `queryAuto`/`failedAuto` (2 min, `Retry-After` hasta 1 h, 10 s sin respuesta,
  `answered`), `backgroundAutoCheck` (bandera `autoPending` de `noteLicenseAccepted`, registrada en `cloudsync/service.go`
  `New`; SHA-256 guardado), llamada solo desde `runCycle` (`cloudsync/worker.go`, las dos salidas sin vinculación).
  `Status` y `AutoStatus` no la llaman. Pruebas: `TestAutoCheckOneAtATimeAndReused`, `TestAutoCheckOncePerRevision`,
  `TestAutoCheckOnlyInTheThreeMoments` y sus mutaciones.
- **Lo que reutiliza la clave**: `cloudsync/operations.go` `completeLink` (extraído de `Link` sin cambios de orden:
  primero el archivo de la vinculación, luego el turno y `adoptLink`).

### Precisiones a la forma de la Fase 0 §4 (agente de Go)

Ninguno rompe la forma acordada; la Fase C puede seguir tal cual. El punto 1 desde el commit `b541adf3` de
`etapa-n3-ab`; lo demás desde `572f04af` (precisiones de lo que ya hacía Go).

1. **`target` de `POST cloud/auto-link` acepta también `replaces_installation`** (opcional, se ignora). La pantalla
   puede mandar el destino tal como lo dio `cloud/auto-check` o solo los dos nombres. Lo que se compara (N3-D5) son
   `account_name` y `branch_name`, exactos, más la intención contra el estado guardado. Cualquier otro campo de más
   (en el cuerpo o en `target`) sigue siendo `VALIDATION_ERROR` (el cuerpo se lee sin campos desconocidos).
2. **`default_address` de `GET cloud/auto-check` es la misma cadena que la de `GET cloud/status`**: la dirección de la
   compilación tal como está (`"https://cloud.sicrat.com"`, sin `/api/v1`), o la de `ADEL_TEST_CLOUD_ADDRESS` tal como
   se dio (p. ej. `"http://127.0.0.1:8720"`); `null` en la compilación de producción. El ejemplo de §4 decía
   `".../api/v1"`: es solo el ejemplo. `address` de `POST cloud/auto-check` sí es la dirección base normalizada (termina
   en `/api/v1`). Con `ADEL_TEST_CLOUD_ADDRESS` (solo `test_mode`), `GET cloud/status` también da esa dirección en
   `default_address`, y `cloud/link` sin dirección la usa.
3. **`error` de un `failed`**: `{code, message}` siempre; `cloud_code` y `retry_after_seconds` solo cuando aplican
   (se omiten, no van en `null`). `message` del estado `failed` es el mismo `error.message`.
4. **`check` de `GET cloud/auto-check`** es la última consulta guardada para la licencia y el par de ahora (con cualquier
   dirección), con `fresh: false` y `recheck_wait_seconds` calculado al momento (0 si ya venció). Vincular, desconectar
   o una vinculación rechazada por la nube la olvidan: entonces `check` es `null`.
5. **`notice`** sale solo de la consulta de fondo (no de la que hace la pantalla). Vincular (con clave, sin ella o al
   recuperar la vinculación) lo apaga, y desconectar no lo vuelve a encender hasta otra revisión de la licencia.
6. **`not_applicable`**: `checked_at` y `recheck_after` son la hora de la llamada, `recheck_wait_seconds` 0, `fresh`
   `false`, `link_code` `true`.
7. **`cloud/unlink` con `elsewhere: true`** con una vinculación vigente aquí responde `409 CLOUD_AUTO_TARGET_CHANGED`
   (`details.reason: "state"`), como sin la consulta `linked_elsewhere` (`"no_check"` si no hay consulta guardada).

---

## Fase C · La pantalla «Reportes en línea» con la conexión automática y el aviso versión 2 (12/12/2026)

Un agente (React), en el árbol `$SP/wt-c` (rama `etapa-n3-c`, desde `etapa-n3` `bc6b6a22`), en paralelo con el agente
de Go (fases A y B). Trabajó contra la forma de la Fase 0 (§4) con `invoke` simulado. `$SP/forma-cambios.md` no
existía al empezar ni al terminar, así que no hubo cambios de forma. Esta fase **no pidió ningún cambio de forma**. No
se tocaron `backend/**`, `contracts/**`, `desktop/src-tauri/**`, `auditActions.ts` ni `config/product.json`. Tampoco se
tocaron la instalación real, los servidores reales ni el archivo de licencias.

### Qué se hizo (archivos)

| Archivo                                               | Qué                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| ----------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `desktop/src/services/api.ts`                         | Las operaciones `cloud_auto_status`, `cloud_auto_check` y `cloud_auto_link`. El plazo de Rust lo pone la Fase B en `api.rs`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| `desktop/src/services/cloud.ts`                       | `cloudAutoLinkCapability = 'cloud-auto-link-v1'`. **El aviso versión 2** (`cloudNoticeVersion = '2'`): `cloudNoticeTargetParts`, `cloudNoticeTargetLead` y `cloudNoticeTargetText(nombre)` con destino; `cloudNoticeLead` y `cloudNoticeRest` sin destino. Los tipos de `GET`/`POST cloud/auto-check`. `cloudAutoTexts`, con todos los textos nuevos. `cloudAutoView(check, zona)`, que traduce cada estado en sus renglones, el botón, «Volver a revisar», «Buscar actualización», «Desconectar» y la clave (`direct`, `alternative` o `none`). Las llaves del cierre del aviso de inicio, con `try/catch`. Las operaciones `readCloudAutoStatus`, `checkCloudAuto`, `autoLinkCloud` (siempre con `notice_accepted: true`, `notice_version`, `intent` y `target`) y `unlinkCloudElsewhere` (`elsewhere: true`). Los textos de «Desconectar» con la conexión automática |
| `desktop/src/pages/cloud/CloudAutoLink.tsx` (nuevo)   | La sección «Conexión automática»: lo guardado y **una** consulta al montarse, cada estado y sus botones, las esperas, lo que pasa después de cada acción, la confirmación de «Desconectar» con `linked_elsewhere` y la clave (`CloudLinkForm`) como alternativa                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| `desktop/src/pages/cloud/CloudAutoNotice.tsx` (nuevo) | El aviso «Tu sucursal ya puede conectarse a Reportes en línea» (`useLiveResource('cloud_auto_status', 60 s)`), con «Abrir Reportes en línea» y «Cerrar»                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `desktop/src/pages/cloud/CloudPage.tsx`               | Con la capacidad, sin vincular (o con la vinculación cerrada por la nube) muestra `CloudAutoLink`; sin ella, `CloudLinkForm`, como la N2. Recibe `canManageLicense` y vuelve a leer la línea «En tu licencia» después de buscar la actualización                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| `desktop/src/pages/cloud/CloudStatusPanel.tsx`        | `automatic`: los textos de «Desconectar» con la conexión automática (N3-C-D8)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| `desktop/src/pages/cloud/CloudLinkForm.tsx`           | Solo el comentario: el aviso que muestra ya es la versión 2 sin destino (sale de `cloud.ts`)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| `desktop/src/App.tsx`                                 | `CloudPage` con `canManageLicense={can('license.manage')}`. El aviso de inicio si `canOpen('cloud')` (`cloud.manage` y `cloud-link-v1`) y `serverHas('cloud-auto-link-v1')`: en la pantalla de inicio sin la barra reducida, debajo del de respaldos, y en «Solo servidor»                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
| `desktop/src/pages/server/ServerOnlyPage.tsx`         | `cloudNotice?: ReactNode`, debajo del aviso de respaldos                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| `desktop/src/styles.css`                              | `.cloud-auto-lines`, solo con tokens. El aviso con destino usa `.cloud-privacy` y el de inicio, `.license-notice-info`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `desktop/src/pages/stageN3Cloud.test.tsx` (nuevo)     | 45 pruebas (abajo)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| `desktop/src/services/cloud.test.ts`                  | La tabla de las versiones publicadas del aviso, con y sin destino: la 1 se queda y se agrega la 2. La 2 se compara con la §3.1 de la especificación de la N3, y sin destino es la misma cita sin la primera frase. La regla de textos también revisa `cloudAutoTexts`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| `desktop/src/pages/stageN2Cloud.test.tsx`             | La clave con el aviso versión 2: lo que va en negritas («Al conectarla, sus datos se guardan en ADEL POS Cloud») y `notice_version: '2'`. Estas pruebas no anuncian `cloud-auto-link-v1`, así que siguen probando la pantalla de la N2                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `desktop/src/App.test.tsx`                            | El aviso de inicio: quién lo ve, que abre la pantalla y que esta consulta una vez; sin el permiso o sin la capacidad no aparece y no se pide `cloud_auto_status`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |

Commits en `etapa-n3-c`: `19553186`, `23a59c28`, `eaf70f8d`, `93abf786`, `0cdfc2ee`, `b84aee17` (el último commit de código).

### Cómo se comporta la pantalla (resumen para la revisión)

- **Cuándo consulta.** `CloudAutoLink` pide lo guardado (`cloud_auto_status`) y, si hay `default_address` y la
  instalación sigue sin vincular, **una** consulta (`cloud_auto_check` con `{address: default_address}`). Lo hace solo
  al montarse. Después consulta solo con «Volver a revisar», o cuando la vinculación (o «Desconectar» la otra) responde
  `CLOUD_AUTO_TARGET_CHANGED`. La relectura de 30 s y «Actualizar» solo releen `cloud_status`. El componente no se
  vuelve a montar con ellas: ocupa siempre el mismo lugar en `CloudPage`. Al desconectar, la pantalla sin vincular
  aparece y consulta una vez (es «abrir la pantalla sin vincular»; guía 1 bis.6).
- **Los tres botones** (por el `intent` que da Go: `connect` «Aceptar y conectar», `recover` «Recuperar la conexión» y
  `replace` «Pedir el cambio»). Cada uno va con el aviso con destino, y en `recover` y `replace` también con la línea
  «Al presionar «…» aceptas este aviso.» (N3-D23). Mandan `{address: check.address, intent, notice_accepted: true,
notice_version: '2', target: {account_name, branch_name}}`. Mientras vinculan, el botón se apaga y dice
  «Conectando…».
- **Las respuestas de vincular.** Con 200, el mismo aviso de éxito que con la clave, y el estado que respondió Go.
  `CLOUD_AUTO_TARGET_CHANGED`: el texto y otra consulta. `CLOUD_BUSY`: todos los botones apagados `retry_after_seconds`
  (60 si no vienen), con la hora. `CLOUD_REJECTED` con `replacement_pending_approval`: el texto de la nube en un aviso
  que no se cierra solo; «Pedir el cambio» se apaga (N3-D18) y «Volver a revisar» queda encendido. Con otro
  `CLOUD_REJECTED` o `CLOUD_LOCAL_SAVE_FAILED`, el botón se apaga y «Volver a revisar» queda encendido. `CLOUD_ALREADY_LINKED`
  vuelve a leer el estado. Lo demás (`CLOUD_UNREACHABLE`, `CLOUD_UNAVAILABLE`, `CLOUD_NOTICE_REQUIRED`…) va a la pila de
  avisos con su texto, y el botón sigue encendido.

### Decisiones

- **N3-C-D1. La clave, a la vista o detrás de «Usar una clave de conexión».** Con `link_code: true`, si el estado tiene
  botones propios (que vinculen, «Volver a revisar», «Buscar actualización» o «Desconectar»), la clave va detrás del
  botón «Usar una clave de conexión», que la muestra y la oculta (`aria-expanded`). Si no los tiene
  (`auto_link_disabled`, `rejected_other`, `failed` por un error del programa), la clave queda a la vista. Con
  `unsupported` y `not_applicable` no hay sección propia: solo la clave, como la N2. Con `link_code: false`, nada.
  Motivo: la guía 1 bis.3 nombra ese botón y la tabla de la §4 dice «sí (alternativa)». Así la pantalla no muestra dos
  caminos completos a la vez.
- **N3-C-D2. Sin dirección no se consulta.** Si `default_address` de `GET cloud/auto-check` es `null` (la compilación de
  producción, hasta que exista su nube), se muestra solo la clave, donde se escribe la dirección. Motivo: la §2.1 pide
  que haya dirección, y sin ella Go respondería `CLOUD_ADDRESS_REQUIRED`.
- **N3-C-D3. Las direcciones.** La consulta manda la `default_address` de lo guardado. La vinculación y «Desconectar»
  con `elsewhere` mandan el `address` de la consulta, que es la que Go guardó. Motivo: Go normaliza las dos igual, y así
  la comparación con la última consulta (N3-D5) usa la misma dirección.
- **N3-C-D4. Después de una acción, «Volver a revisar» sin espera, y nada que vincule.** Pasa después del 409 de «Pedir
  el cambio», de otro `CLOUD_REJECTED` o `CLOUD_LOCAL_SAVE_FAILED` al vincular, de buscar la actualización de la
  licencia y de desconectar la otra vinculación: lo que se ve ya no es lo último de la nube. Entonces el botón que
  vincula (o «Desconectar») se apaga, «Volver a revisar» aparece encendido aunque el estado no lo tuviera y una línea
  dice por qué. La pantalla **no consulta sola**, porque son los tres momentos de la §2.1. Si nada cambió, Go reutiliza
  la respuesta y no llama a la nube. La única consulta sin botón es la de `CLOUD_AUTO_TARGET_CHANGED`, que pide la
  forma.
- **N3-C-D5. «Buscar actualización»** llama a `license_refresh` (cuerpo `{}`), solo con «Administrar la licencia»; sin
  ese permiso se ve un texto (N3-D19). No consulta a la nube por la conexión automática (N3-C-D4). Vuelve a leer la
  línea «En tu licencia».
- **N3-C-D6. La espera.** «Volver a revisar» se apaga lo que diga el mayor de `recheck_wait_seconds` y
  `error.retry_after_seconds`. El tiempo se mide con el reloj de esta computadora desde que llegó la respuesta, y la
  hora que se muestra es la de `recheck_after` («Podrás volver a revisar a las …», en la zona del establecimiento).
  Un `CLOUD_BUSY` al vincular apaga además el botón que vincula y «Desconectar».
- **N3-C-D7. La primera consulta.** Mientras se hace, la sección muestra «Revisando con ADEL POS Cloud si esta sucursal
  puede conectarse sola…» y el botón «Usar una clave de conexión», porque el plazo de Rust llega a 155 s. Al volver a
  revisar, se queda lo anterior con los botones apagados y «Revisando…».
- **N3-C-D8. Los textos de «Desconectar» con la conexión automática.** Con la capacidad, la confirmación dice
  «…Para volver a conectar tendrás que aceptar otra vez el aviso.». Lo mismo dice la explicación de «Desconectar solo
  en esta computadora». Antes decían «necesitarás una clave nueva». Motivo: por la guía 1 bis.6, después de
  «Desconectar» la consulta dice `ready`, y después de desconectar solo aquí dice `already_linked`. Las dos vuelven sin
  clave, pero siempre con el aviso. Sin la capacidad se quedan los textos de la N2. **Cambia la guía del dueño
  (Fase D).**
- **N3-C-D9. Los títulos.** La sección se llama «Conexión automática», con las mismas palabras que la nube («no admite
  la conexión automática»). El formulario de la clave conserva «Conectar esta sucursal» (o «Conectar de nuevo»): por
  P1, ese título da a qué se refiere «Al conectarla».
- **N3-C-D10. El aviso de inicio** aparece si `canOpen('cloud')` y el servidor anuncia `cloud-auto-link-v1`. Va en la
  pantalla de inicio sin la barra reducida, debajo del aviso de respaldos, y en «Solo servidor» en la pantalla de
  estado. Es una tarjeta `license-notice-info` (`role="status"`, «Aviso de Reportes en línea») con «Abrir Reportes en
  línea» y «Cerrar». No aparece con `linked: true`. El cierre se guarda con la llave
  `adel-cloud-auto-notice:<usuario>:<license_id>:<license_revision>`; si no hay almacén, vuelve a aparecer, aunque se
  puede cerrar en la sesión.
- **N3-C-D11. El `server_id`** solo se muestra con la solicitud pendiente, con el rótulo «Código de esta computadora»
  y la explicación del panel (§3.2 y §3.4). Sale del `server_id` de la consulta.
- **N3-C-D12. «Desconectar» con `linked_elsewhere`** pide confirmación: «Desconectar esta computadora», con el nombre si
  `GET /status` respondió, y «Seguir conectado». Manda `{confirmed: true, elsewhere: true, address}`.
- **N3-C-D13. Un estado que este escritorio no conoce** (de un servidor posterior) se trata como «otro rechazo»: su
  `message` y la clave si `link_code`.
- **N3-C-D14. Un rechazo HTTP de Go a la consulta** (`CLOUD_LICENSE_REQUIRED`, los de la identidad…) se muestra con su
  texto encima de la clave. `CLOUD_ALREADY_LINKED` vuelve a leer el estado.
- **N3-C-D15. `StrictMode` en desarrollo** monta dos veces y hace dos consultas al abrir. No se evita: Go las hace una
  a la vez, las llamadas simultáneas esperan la misma respuesta y luego la reutiliza, así que a la nube llega una. En la
  compilación de producción no pasa.

### Pruebas (resultados reales)

- `npm test` en `desktop/`: **119 archivos, 1193 pruebas, todas pasan** (eran 118 y 1144 antes de la fase).
  `stageN3Cloud.test.tsx` tiene 45 pruebas:
  - cada estado de la §3.2 con su texto exacto y sus botones;
  - el aviso con destino, con su texto exacto, las negritas y las cursivas;
  - los tres botones con el cuerpo exacto;
  - «Conectando…»;
  - el 409 de «Pedir el cambio» seguido de «Volver a revisar» con la solicitud pendiente;
  - otro rechazo, `CLOUD_LOCAL_SAVE_FAILED`, `CLOUD_AUTO_TARGET_CHANGED` (que vuelve a consultar) y
    `CLOUD_NOTICE_REQUIRED`;
  - con relojes simulados: la relectura de 30 s (tres veces) y «Actualizar» nunca llaman a `cloud_auto_check` ni a
    `cloud_auto_status`; «Volver a revisar» se enciende exactamente a los 120 s; `CLOUD_BUSY` apaga los botones 90 s;
  - desconectar y que vuelva a consultar, con los textos nuevos de desconectar;
  - el aviso de inicio: su texto; que abre la pantalla sin consultar; sin `notice` no aparece; cerrado no vuelve en la
    misma revisión, sí para otro usuario y sí con la revisión siguiente; sin almacén; la lectura cada 60 s; en «Solo
    servidor»;
  - la regla de textos en los 19 estados: sin códigos, sin inglés y sin identificadores, salvo el `server_id`.

  `App.test.tsx` agrega 2 pruebas y `cloud.test.ts` 2. En `stageN2Cloud.test.tsx` se actualizaron 2 expectativas.

- **Las pruebas fallan cuando deben.** Se rompió el código a propósito, se corrió `npm test` y se restauró con
  `git checkout`:
  - `notice_accepted: false` en `autoLinkCloud` y «Volver a revisar» sin la espera: 8 pruebas fallaron;
  - el aviso de inicio sin revisar el permiso ni la capacidad: falló 1 prueba de `App.test.tsx`.
- `npx tsc --noEmit`: salida 0. `npm run build`: correcto. El aviso de un bloque de más de 500 kB ya existía.
- `./scripts/dev.sh format`: solo cambió archivos de esta fase. `./scripts/dev.sh format-check`: salida 0.

### No comprobado

- **Nada contra Go**: las rutas `cloud/auto-*` no existían en `wt-c`, así que todo se probó con respuestas simuladas
  que siguen la forma de la §4. La unión A+B+C lo comprueba.
- **La ventana real (Tauri/WebKit) y Playwright**: corresponden a la Fase D. No se vio la pantalla en un navegador ni
  se midió el diseño a 1024 px o en el tema oscuro (los estilos nuevos son una regla con tokens y clases que ya
  existían).
- Los textos de Go o de la nube que se usaron en las pruebas para `CLOUD_AUTO_TARGET_CHANGED`, `CLOUD_LICENSE_REQUIRED`
  y los de la nube son los de la forma, `administration/cloud.go` y el contrato 7.2. Los de `CLOUD_LOCAL_SAVE_FAILED`,
  `CLOUD_NOTICE_REQUIRED`, `CLOUD_BUSY` y el error del programa son de ejemplo. La pantalla muestra el `message` que
  llegue.

### Lo que deben saber el coordinador y las otras fases

- **Fase B / unión**: la pantalla espera exactamente la forma de la §4. Toma `state`, `message`, `target`,
  `replacement.requested_at` y `decided_at`, `elsewhere`, `error.code`, `error.message` y `error.retry_after_seconds`,
  `link_code`, `intent`, `server_id`, `address`, `recheck_after` y `recheck_wait_seconds`. De `GET` toma
  `default_address`, `linked` y `notice`, con `license_id` y `license_revision`. Los rechazos de vincular los lee de
  `details.cloud_code` y `details.retry_after_seconds`. Si Go cambia un nombre, hay que revisar `CloudAutoCheck` y
  `CloudAutoStatus` en `cloud.ts`.
- **Fase D (Playwright)**:
  - Con un servidor 0.22.0 la capacidad está anunciada, así que **la pantalla sin vincular de
    `workflow-stagez-n2-cloud.spec.ts` cambia**. Si la consulta contra la nube local dice `ready` o `branch_not_ready`,
    la clave queda detrás de «Usar una clave de conexión». Con `not_applicable`, `unsupported` o `auto_link_disabled`
    queda a la vista.
  - La confirmación de «Desconectar» ahora dice «tendrás que aceptar otra vez el aviso».
  - El aviso de la clave es la versión 2 y `notice_version` vale `'2'`.
  - `native-driver.ts` debe conocer `cloud_auto_status` (12 s), `cloud_auto_check` y `cloud_auto_link` (155 s).
  - Selectores útiles:
    - la región «Conexión automática» (con `data-state`) y `data-testid="cloud-auto-lines"`;
    - `cloud-auto-hint` y `cloud-auto-server-id`;
    - el aviso de inicio, `role=status` con el nombre «Aviso de Reportes en línea».
- **Fase D (guía del dueño)**: los textos van abajo, tal cual. Cambian los dos de desconectar (N3-C-D8).
- **Revisor**: los botones que mandan la aceptación están en `CloudAutoLink.tsx` (`link`) y `cloud.ts`
  (`autoLinkCloud`). El cuerpo exacto se prueba en «los tres botones mandan la aceptación del aviso».

### Textos de la pantalla

Cada texto nuevo, tal cual. _Cuenta — Sucursal_ es `account_name — branch_name` del destino. Lo que va entre ‹ › lo pone
la pantalla. Los `message` de la nube y de Go se muestran como llegan.

**El aviso versión 2** (`notice_version: "2"`):

- Con destino (los tres botones), la primera frase en negritas y el destino en cursivas: «**Vas a conectar esta
  computadora a _Cuenta — Sucursal_.** Al conectarla, sus datos se guardan en ADEL POS Cloud para que puedas consultar
  tus reportes desde cualquier lugar: ventas, cobros, cortes de caja, cancelaciones, inventario, el catálogo de
  productos, los nombres de tus usuarios, el historial importado del sistema anterior, y las cuentas con el nombre, el
  teléfono y las notas del cliente cuando se capturan, además de las indicaciones de preparación de los productos. Solo
  tú y los usuarios que des de alta en ADEL POS Cloud pueden verlos. Puedes desconectar la sucursal cuando quieras; los
  datos que ya subieron se conservan en la nube.»
- Sin destino (la clave, con la casilla «Entendido»): «**Al conectarla, sus datos se guardan en ADEL POS Cloud** para
  que puedas consultar tus reportes desde cualquier lugar: ventas, cobros, cortes de caja, cancelaciones, inventario, el
  catálogo de productos, los nombres de tus usuarios, el historial importado del sistema anterior, y las cuentas con el
  nombre, el teléfono y las notas del cliente cuando se capturan, además de las indicaciones de preparación de los
  productos. Solo tú y los usuarios que des de alta en ADEL POS Cloud pueden verlos. Puedes desconectar la sucursal
  cuando quieras; los datos que ya subieron se conservan en la nube.»
- Debajo del aviso, con «Recuperar la conexión» y con «Pedir el cambio»: «Al presionar «Recuperar la conexión» aceptas
  este aviso.» / «Al presionar «Pedir el cambio» aceptas este aviso.»

**La sección «Conexión automática»** (título):

- Revisando: «Revisando con ADEL POS Cloud si esta sucursal puede conectarse sola…»
- `ready`: «Tu sucursal está lista para conectarse a Reportes en línea: **_Cuenta — Sucursal_**.»
- `ready_replacing`: «El administrador aprobó conectar esta computadora a **_Cuenta — Sucursal_** en lugar de la que
  estaba conectada. Esa computadora dejará de enviar datos.»
- `already_linked`: «Esta computadora ya está conectada a **_Cuenta — Sucursal_** en la nube.»
- `replacement_available`, `replacement_rejected` y `replacement_expired`, después del `message`: «Si el administrador
  lo aprueba, esta computadora reemplazará a la que está conectada a **_Cuenta — Sucursal_**.»
- `replacement_rejected`: «El administrador rechazó el cambio el ‹fecha›.» (sin `decided_at`: «El administrador rechazó
  el cambio.»)
- `replacement_expired`: «La aprobación del cambio venció sin usarse.»
- `replacement_pending`: «Pediste el cambio el ‹fecha›.» (sin `requested_at`: «Ya pediste el cambio.»). Después,
  «Código de esta computadora»: ‹server_id› y «Así aparece esta computadora en el panel del administrador de ADEL POS
  Cloud, para que apruebe el cambio de esta y no de otra.»
- `linked_elsewhere`, después del `message`: «Esta computadora está conectada a **_Cuenta — Sucursal_**.» (solo si
  `GET /status` respondió).
- `failed` sin texto: «No se pudo consultar ADEL POS Cloud.»
- La fecha va como en Configuración › Licencia, por ejemplo «13 de diciembre de 2026, 11:40 a.m.» (formato `es-MX`
  largo, en la zona del establecimiento).

**Botones**: «Aceptar y conectar», «Recuperar la conexión», «Pedir el cambio», «Conectando…» (mientras vincula),
«Volver a revisar», «Revisando…» (mientras consulta), «Usar una clave de conexión», «Buscar actualización», «Buscando…»
y «Desconectar».

**Líneas debajo de los botones**:

- «Podrás volver a revisar a las ‹hora›.»
- «ADEL POS Cloud pidió esperar: podrás intentarlo de nuevo a las ‹hora›.»
- «Ya pediste el cambio. Presiona «Volver a revisar» para ver si el administrador lo aprobó.»
- «Presiona «Volver a revisar» para ver lo que dice ahora ADEL POS Cloud.»
- «Presiona «Volver a revisar» para consultar otra vez con la licencia actualizada.»
- «Esta computadora ya no está conectada a la otra sucursal. Presiona «Volver a revisar» para conectarla aquí.»
- Sin «Administrar la licencia»: «Pide a quien administra la licencia que busque su actualización en Configuración ›
  Licencia.»

**Mensajes de la pila de avisos**:

- «Sucursal conectada a ADEL POS Cloud: ‹Cuenta — Sucursal›.» (el de la N2, también con la conexión automática)
- «Licencia consultada: tiene la información más reciente.»
- «No se pudo buscar la actualización de la licencia.»
- «Esta computadora se desconectó de la otra sucursal en ADEL POS Cloud.»
- «ADEL POS Cloud ya tenía desconectada esta computadora.»
- Los rechazos, con el `message` de Go o de la nube (sin él: «No se pudo conectar la sucursal.» o «No se pudo
  desconectar la sucursal.», que son de la N2).

**«Desconectar» con `linked_elsewhere`**: el título es «Desconectar esta computadora», el texto es «Esta computadora
dejará de estar conectada a ‹Cuenta — Sucursal› en ADEL POS Cloud. Los datos que ya subieron se quedan en la nube.»
(sin nombres: «…a la otra sucursal en ADEL POS Cloud. …») y los botones son «Desconectar» y «Seguir conectado».

**«Desconectar» de la sucursal vinculada, con la conexión automática (N3-C-D8; sin ella siguen los de la N2)**:

- Confirmación: «Dejarás de enviar datos. Los que ya subieron se quedan en la nube. Para volver a conectar tendrás que
  aceptar otra vez el aviso.»
- «Desconectar solo en esta computadora»: «Puedes desconectar solo en esta computadora: deja de enviar datos ahora, pero
  en ADEL POS Cloud la sucursal seguirá apareciendo conectada. Para volver a conectar tendrás que aceptar otra vez el
  aviso.»

**El aviso de la pantalla principal** («Aviso de Reportes en línea»): el título es «Tu sucursal ya puede conectarse a
Reportes en línea», el texto es «Abre Reportes en línea para ver a qué cuenta y sucursal se conectaría. No se conecta
hasta que aceptes el aviso.» y los botones son «Abrir Reportes en línea» y «Cerrar».

---

## Fase D · Playwright contra la nube local, capturas, guía del dueño y documentación (12/12/2026)

Un agente, en el árbol `$SP/wt-d` (rama `etapa-n3-d`), que empezó sobre la Fase C completa y las fases A y B a medias
(`d57fe6fb`); el coordinador unió la rama final de Go (`a91a3f12`) en `10ad0574` a las 23:40, y las corridas finales y
la revisión de los documentos son sobre ese árbol. No se tocaron archivos de Go, Rust ni de la pantalla (`backend/**`,
`contracts/**`, `desktop/src-tauri/**`, `desktop/src/**`, `scripts/nube-local-e2e.py`): los defectos van en
`$SP/defectos-d.md`. No se llamó a `cloud.sicrat.com` ni a `licensing.sicrat.com`, no se tocaron la instalación real ni
el clúster 55710 y no se abrió el archivo de códigos de licencia. Ninguna clave `CLD-…` en los registros de las corridas
(0 coincidencias en `$SP/logs-d/`).

### Qué se hizo (archivos)

| Archivo                                           | Qué                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| ------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `desktop/e2e/workflow-stagez-n3-autolink.spec.ts` | Nuevo. Seis pruebas contra la nube local 1.1.0, en el Go compartido (abajo). Se ordena después de `workflow-stagez-n2-cloud` y antes de `workflow-zz-test-data`. Sin `ADEL_BROWSER_CLOUD_DIR` se omite («Sin la nube local (ADEL_BROWSER_CLOUD_DIR): se omite la prueba de la conexión automática contra la nube.»); con la nube y un Go compartido sin `ADEL_TEST_CLOUD_ADDRESS`, falla con un mensaje claro. `screenshot: 'off'`; captura del fallo con `mask` (como la N2)                                                                                                       |
| `desktop/e2e/cloud-flow.ts`                       | Ayudantes de la 1.1.0: `restartAPI` (`api-reiniciar`), `setAutoLink` (la bandera), `replacements` (las solicitudes abiertas como las lista el panel: estado, `server_id` y veces), `approveReplacement`/`rejectReplacement` (por la API del panel), `suspendBranch`/`reactivateBranch` (SQL) y `suspendAccount`/`reactivateAccount`, y `simulator(licenseID, revision)` → `CloudSimulator` (la otra computadora: identidad, licencia de desarrollo, `vincular-auto`, `estado`, borrar su carpeta). `screenDate` y `unlinkIfLinked` se mudaron aquí desde la especificación de la N2 |
| `desktop/e2e/native-driver.ts`                    | Las tres operaciones ya las toma de `api.rs` (comprobado: `cloud_auto_status` GET, `cloud_auto_check` y `cloud_auto_link` POST); el plazo ahora es como `cloud_online`: `GET cloud/auto-check` 12 s y las demás `cloud/*` 155 s                                                                                                                                                                                                                                                                                                                                                     |
| `desktop/e2e/workflow-stagez-n2-cloud.spec.ts`    | Con la capacidad anunciada: espera la consulta de la sección «Conexión automática» (acepta `ready`, `branch_not_ready` o, sin dirección de prueba, la clave a la vista) y abre la clave con «Usar una clave de conexión»; el aviso versión 2 sin destino («Al conectarla, …»), `notice_version` `"2"` y `method: "link_code"` en la auditoría; el texto nuevo de «Desconectar»; después de desconectar, la sección vuelve a consultar y la clave queda detrás de su botón. Lo demás no cambió                                                                                       |
| `scripts/browser-tests.py`                        | Con `ADEL_NUBE_LOCAL`, el servidor compartido (solo ese) arranca con `ADEL_TEST_CLOUD_ADDRESS=http://127.0.0.1:8720` y `ADEL_TEST_CLOUD_AUTO_REUSE=5s`; ningún otro las hereda (se quitan del entorno); revisa también el puerto 8722 (el panel)                                                                                                                                                                                                                                                                                                                                    |
| `docs/REPORTES_EN_LINEA.md`                       | La guía del dueño: el aviso versión 2 (con y sin destino), §2 (la sucursal dada de alta, la clave sigue), §3.1 «Se conecta sola» (con el aviso de la pantalla principal), §3.2 la clave, §3.3 la tabla de lo que puede decir la conexión automática, §6 «Cambias de computadora» pidiendo el cambio, §7 «Desconectar» con los textos nuevos y «Recuperar la conexión», y lo comprobado. Las mismas palabras que la pantalla (de `doc-c.md` y de las capturas)                                                                                                                       |
| `docs/API_V1.md`                                  | Sección nueva «"Reportes en línea": la conexión automática (etapa N3)» (las tres rutas, la capacidad, las operaciones de Rust, la clase de la licencia, la forma de `GET`/`POST cloud/auto-check` con sus tablas, el orden de `cloud/auto-link`, los rechazos, la auditoría, `cloud/unlink` con `elsewhere`, la consulta de fondo, los códigos nuevos), y en la de la N1 `notice_version` `"2"`, `method: "link_code"`, `default_address` con la variable de prueba y `elsewhere`                                                                                                   |
| `docs/nube/ENVIO.md`                              | El contrato 1.1.0, las piezas (0035, `autolink.go`, el cliente), lo guardado, los prefijos nuevos de `SignCloud`, el segundo oyente de `OnLicenseAccepted`, `ADEL_TEST_CLOUD_ADDRESS` en §9, las rutas nuevas en §10, las pruebas en §11, la N3 en §14 y la sección nueva **§15 «La conexión automática (etapa N3)»**                                                                                                                                                                                                                                                               |
| `CLAUDE.md`                                       | La «Última revisión» con la N3 en curso (la N2 pasa a «La etapa anterior» y la N1 a «Antes»; se quitó el resumen de la L2), el contrato 1.1.0 en las reglas de la N1 (y la nota en §15), las pruebas de la N3 en §6, «Reportes en línea en la interfaz (etapa N3)», «Reglas permanentes desde la etapa N3» y la fila N3 de §13–14 («En curso»)                                                                                                                                                                                                                                      |
| `$SP/pw-iso.py` (fuera del repositorio)           | El arnés aislado desde el modelo de la N2: árbol `$SP/wt-d`, registros `$SP/logs-d`, carpetas `$SP/tmp-d-pw`, bases `adel_pos_test_n3d_*` en 55499 (`adel_app`/`iso-n3-app`), puertos 8611–8615; con `--nube`, revisa 8720–8722 y 55720, arranca la nube vacía, `api-reiniciar`, da las dos variables solo al Go compartido y al final la deja vacía y detenida (también si falla). `$SP/d-scripts/corrida.sh`: una corrida por motor (`CAPTURAS=1` para Chromium)                                                                                                                  |

Commits en `etapa-n3-d`: `c7e10d7e`, `422e5078`, `89d8d56a` y `6258f1c7` (Playwright y ayudantes), `7215f4de` y
`547dae27` (API_V1 y ENVIO, el segundo contra el código final de Go), `07cc79bb` (la guía) y `f4226061` (CLAUDE.md).

### Los seis escenarios (lo que comprueba cada prueba)

Cada prueba crea su cuenta («Restaurante La Esquina») y su sucursal (Centro, Norte, Sur, Poniente, Oriente o Aeropuerto)
con un `license_id` nuevo, instala desde otra terminal de administración la licencia con `--cloud plan --license-id …
--revision …` y, al final (también si falla), desconecta por la API si quedó vinculada y deja la licencia de las demás
especificaciones. Antes de todas, `nube.sh api-reiniciar` (N3-D15).

1. **Conectar automáticamente**: la sucursal existe antes de la licencia → la consulta de fondo dice `ready` y `notice`
   trae el `license_id` y la revisión; la nube recibió **una** consulta y **ninguna** vinculación; un mesero sin
   `cloud.manage` no ve el aviso de inicio y `GET cloud/auto-check` le responde 403 `PERMISSION_DENIED`; el
   administrador lo ve («Tu sucursal ya puede conectarse a Reportes en línea» y su texto) → «Abrir Reportes en línea» →
   «Tu sucursal está lista…» con el destino en negritas, el aviso v2 con el destino en negritas y cursivas, sin la línea
   «aceptas este aviso», «Aceptar y conectar», la clave detrás de «Usar una clave de conexión» (`aria-expanded`);
   abierta, el aviso sin destino y «Entendido» sin marcar; abrir la pantalla consultó a lo más una vez y no vinculó →
   «Aceptar y conectar» → «Sucursal conectada…», «Conectado a …», un `POST /links/auto` 200, `cloud.linked` con
   `method: auto`, `intent: connect`, `notice_version: 2`, el destino y `replaced_installation: false`; la nube lo lista
   vinculado; `linked: true` y `notice: null` → «Desconectar» con «…tendrás que aceptar otra vez el aviso.» → la sección
   vuelve a decir «Lista para conectar» y la nube «Vinculación: ninguna».
2. **Recuperar la conexión**: vinculada por la API (`cloud/auto-check` y `cloud/auto-link` con el aviso) → con la API de
   la nube detenida, «Desconectar» → «ADEL POS Cloud no respondió» con el texto nuevo → «Desconectar solo en esta
   computadora» → la consulta sin respuesta (`failed`, «No se pudo conectar con ADEL POS Cloud…», «Volver a revisar») →
   la nube sigue vinculada → con la API encendida, «Volver a revisar» (después de los 10 s sin respuesta) →
   `already_linked`: «Esta computadora ya está conectada a … en la nube.», el aviso, «Al presionar «Recuperar la
   conexión» aceptas este aviso.», sin la clave → «Recuperar la conexión» → conectada, `intent: recover`.
3. **Pedir el cambio** (rechazo y aprobación): el simulador conectado con la revisión 1; el Go con la revisión 2 →
   fondo `replacement_available` (sin aviso de inicio) → los dos textos, el aviso, «Al presionar «Pedir el cambio»
   aceptas este aviso.», la clave detrás → «Pedir el cambio» → el aviso de la nube «…Pedimos la aprobación…», el botón
   apagado, «Ya pediste el cambio. Presiona «Volver a revisar»…» y «Volver a revisar» encendido;
   `cloud.replacement_requested` con el `server_id`; el panel lista una solicitud pendiente de esta computadora →
   «Volver a revisar» → «Ya pediste conectar…», «Pediste el cambio el ‹fecha de `requested_at`›.», «Código de esta
   computadora» = el `server_id` y su explicación, sin aviso ni botón que vincule → `reemplazo-rechazar` (el panel ya no
   la lista) → «Volver a revisar» → «El administrador rechazó el cambio el ‹fecha de `decided_at`›.» y «Pedir el
   cambio» → otra vez (la nube abre una solicitud nueva, con 1 vez) → `reemplazo-aprobar` (aprobada) → «Volver a
   revisar» → «El administrador aprobó conectar…» → «Aceptar y conectar» → conectada con `replaced_installation: true`;
   el simulador dice `installation_unlinked` y `replaced`.
4. **La bandera apagada**: `sucursal-auto --estado apagada` antes de la licencia → «Esta sucursal no admite la conexión
   automática. Pide una clave de conexión.», ningún botón en la sección, la clave a la vista con el aviso sin destino.
5. **Suspendida**: la sucursal suspendida (SQL) → «Tu cuenta de ADEL POS Cloud está suspendida…», sin botones ni clave;
   reactivada la sucursal y suspendida la cuenta → al volver a abrir la pantalla (otra consulta, `checked_at` distinto)
   lo mismo.
6. **La sucursal que no existe**: sin sucursal → `branch_not_ready` (sin aviso de inicio), «Tu servicio está
   contratado…», «Volver a revisar», «Usar una clave de conexión», sin aviso ni botón que vincule → se crea la sucursal
   → «Volver a revisar» → «Lista para conectar» (sin conectar).

### Decisiones

- **N3-D-D1. Seis pruebas independientes**, cada una con su sucursal y un `license_id` nuevo (no una sola prueba
  encadenada). Motivo: un fallo no arrastra a las demás, y con un `license_id` por prueba la regla de la revisión de la
  nube (`stale_revision`) nunca cruza escenarios.
- **N3-D-D2. «Recuperar la conexión» se prueba como en la guía 1 bis.6**: «Desconectar solo en esta computadora» con la
  API detenida deja la vinculación en la nube; de paso se comprueba el `failed` con «Volver a revisar» y su espera de
  10 s. Motivo: es la forma real de llegar a `already_linked` sin restaurar un respaldo (P2 lo deja para la Fase E).
- **N3-D-D3. La suspendida es la sucursal** (lo que dice la §5 de la especificación) **y después la cuenta**. Como
  `account_suspended` no tiene «Volver a revisar», la segunda consulta se hace volviendo a abrir la pantalla cuando Go
  ya no reutiliza la primera (6 s con `ADEL_TEST_CLOUD_AUTO_REUSE=5s`).
- **N3-D-D4. Con la nube dada y un Go sin `ADEL_TEST_CLOUD_ADDRESS`, la especificación falla** con un mensaje que dice
  cómo arrancarlo, en lugar de omitirse. Motivo: es un error del arnés, no una nube ausente.
- **N3-D-D5. La especificación de la N2 acepta tres estados al abrir** (`ready`, `branch_not_ready` o la clave a la
  vista). Motivo: la consulta de fondo de la licencia recién instalada (antes de crear la sucursal) dice
  `branch_not_ready` y Go la reutiliza 5 s; en las corridas finales se vio `branch_not_ready`. En los dos, la clave va
  detrás de «Usar una clave de conexión».
- **N3-D-D6. Las solicitudes de reemplazo se comprueban como las lista el panel**: solo las abiertas (pendientes o
  aprobadas sin vencer); una rechazada desaparece y pedirla otra vez abre una nueva (1 vez). Lo aprendido en las
  corridas 1 a 3 (`admin/reports.go` de la nube, `Replacements`).
- **N3-D-D7. Nombres legibles** («Restaurante La Esquina — Sucursal …», no sufijos hexadecimales): salen en las
  capturas de la guía. La nube no exige nombres de cuenta únicos.
- **N3-D-D8. Solo el Go compartido recibe las dos variables de N3-D14** (en `browser-tests.py` y en el arnés), y se
  quitan del entorno de los demás y de los Go que arrancan las especificaciones.
- **N3-D-D9. En la guía, la conexión automática entra como §3.1–§3.3** sin renumerar las secciones; en `ENVIO.md`, como
  **§15**, después de «Lo que falta» (§14), porque `CLAUDE.md` cita «§14».
- **N3-D-D10. El plazo del puente se decide por método y ruta** (`GET cloud/auto-check` → 12 s), como `cloud_online`
  de `api.rs` decide por operación: el puente recibe la ruta, no el nombre de la operación.

### Pruebas (resultados reales)

Todas con `$SP/pw-iso.py --nube` dentro de `caffeinate -di`, la pantalla sin bloquear (`ioreg` sin
`CGSSessionScreenIsLocked`), una corrida por motor (cada una arranca la nube vacía y la deja vacía y detenida):

| Corrida (hora de Monterrey)                                 | Árbol                      | Resultado                                                                                                                                                        |
| ----------------------------------------------------------- | -------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| N3 sola, Chromium (23:29)                                   | antes de la fusión de Go   | 5 de 6: la 3 esperaba la solicitud rechazada en la lista del panel (supuesto de la prueba; corregido)                                                            |
| N3 sola, Chromium y WebKit (23:31–23:34)                    | ídem                       | 5 de 6 en cada motor: la misma expectativa (el panel solo lista las abiertas; corregido)                                                                         |
| N3 sola, Chromium y WebKit (23:35–23:38)                    | ídem                       | 5 de 6 en cada motor: la solicitud nueva tiene 1 vez, no 2 (corregido)                                                                                           |
| N3 sola, Chromium y WebKit (23:38–23:41)                    | ídem (la fusión fue 23:40) | **6 de 6** en Chromium (1,2 min) y en WebKit (1,1 min)                                                                                                           |
| **N3 sola, Chromium (con capturas) y WebKit** (23:41–23:44) | **unido** (`10ad0574`)     | **Chromium 6 de 6** (1,2 min) y **WebKit 6 de 6** (1,1 min)                                                                                                      |
| **N2 + N3, Chromium y WebKit** (23:44–23:48)                | **unido**                  | **Chromium 7 de 7** (1,9 min) y **WebKit 7 de 7** (1,9 min); la de la N2 vio `branch_not_ready` al abrir, 46 registros en la carga inicial y el corte en `match` |
| **Sin la nube** (N2 + N3, Chromium, sin `--nube`)           | **unido**                  | **7 omitidas**, salida 0; el Go compartido sin `cloud_test_address_enabled` en su bitácora                                                                       |
| **N3 sola, Chromium y WebKit** (23:55–23:57), cierre        | **unido** + `6258f1c7`     | **Chromium 6 de 6** (1,1 min) y **WebKit 6 de 6** (1,1 min)                                                                                                      |

- Lo que recibió la nube en la corrida N3 sola sobre el árbol unido (su registro, por motor, igual en los dos): 15
  `POST /links/auto/check` 200, 5 `POST /links/auto` 200 y 2 `409` (los dos «Pedir el cambio»), 41 desafíos, 32
  saludes, 12 lotes, 4 `GET /status`, 3 `POST /unlink` y 1 desafío `403 installation_unlinked` (el `estado` del
  simulador después del reemplazo). Ningún `429`. En la bitácora del Go compartido: `cloud_test_address_enabled` y
  `cloud_test_auto_reuse_enabled` (5 s); los otros dos Go, sin ellas.
- `npx tsc --noEmit` (incluye `e2e/`): salida 0 (también después de la fusión). `prettier --check` de los archivos
  tocados: bien. `./scripts/dev.sh format`: solo reacomodó la fila nueva de `CLAUDE.md`; `./scripts/dev.sh
format-check`: salida 0. `node scripts/sync-metadata.mjs --check`: «Metadatos coherentes». md5 de `docs/etapas/*.md`
  antes y después: iguales.
- Al final: la nube local detenida («Clúster: detenido. API: detenida. Panel: detenido.»), 8611–8615, 8720–8722 y 55720
  libres, 0 bases `adel_pos_test_n3d_*` en 55499.
- Vitest no se corrió: la fase no tocó `desktop/src/`.

### Cómo correr la especificación

- **El propietario**: `ADEL_NUBE_LOCAL=<carpeta de la nube local 1.1.0> ./scripts/dev.sh test-browser` (todas las
  especificaciones, los dos motores; el servidor compartido arranca con las dos variables de prueba). Sin la variable,
  las dos de Reportes en línea se omiten.
- **Los agentes** (sin tocar la instalación real): `caffeinate -di python3 $SP/pw-iso.py --nube <chromium|webkit>
<etiqueta> e2e/workflow-stagez-n3-autolink.spec.ts` (o con `e2e/workflow-stagez-n2-cloud.spec.ts` antes); con
  `ADEL_BROWSER_CLOUD_SHOTS=$SP/capturas` guarda las capturas (con la clave tapada). O `CAPTURAS=1
$SP/d-scripts/corrida.sh <etiqueta> chromium,webkit <especificaciones…>`. Registros en `$SP/logs-d/run-<etiqueta>-*.txt`
  y `pw-<etiqueta>-*` (los Go, el simulador de licencias y lo que anotó la API de la nube en esa corrida).
- Con dos motores en la misma nube (`browser-tests.py`), la especificación vacía los límites de la nube al empezar en
  cada motor; la de la N2 (1 vinculación) corre antes.

### Capturas (`$SP/capturas/`, Chromium, 1280 px, tema claro, la clave tapada)

Revisadas una por una: textos completos, nada en inglés ni identificadores internos salvo el `server_id` donde se pide,
nada cortado (salvo D-1 y D-2 de abajo). El aviso «Recomendamos cambiar tu contraseña inicial» es de la base de prueba
(administrador con la contraseña de fábrica).

| Archivo                                    | Qué muestra                                                                       |
| ------------------------------------------ | --------------------------------------------------------------------------------- |
| `chromium-n3-aviso-pantalla-principal.png` | El aviso de la pantalla principal en Mesas                                        |
| `chromium-n3-lista-para-conectar.png`      | «Lista para conectar» con el aviso v2 con destino                                 |
| `chromium-n3-clave-aviso-v2.png`           | La clave abierta debajo, con el aviso v2 sin destino y «Entendido» (campo tapado) |
| `chromium-n3-desconectar-confirmacion.png` | La confirmación de «Desconectar» con el texto nuevo                               |
| `chromium-n3-desconectar-solo-aqui.png`    | «ADEL POS Cloud no respondió» con el texto nuevo de desconectar solo aquí         |
| `chromium-n3-ya-vinculada.png`             | «Ya vinculada en la nube» con «Recuperar la conexión»                             |
| `chromium-n3-pedir-el-cambio.png`          | «Pedir el cambio» (antes)                                                         |
| `chromium-n3-pediste-el-cambio.png`        | «Pediste el cambio» con el código de esta computadora                             |
| `chromium-n3-cambio-rechazado.png`         | El cambio rechazado, con «Pedir el cambio» otra vez                               |
| `chromium-n3-cambio-aprobado.png`          | El cambio aprobado, con «Aceptar y conectar»                                      |
| `chromium-n3-bandera-apagada.png`          | La conexión automática apagada y la clave a la vista                              |
| `chromium-n3-sucursal-suspendida.png`      | La sucursal suspendida, solo el texto                                             |
| `chromium-n3-sucursal-no-existe.png`       | La sucursal que no existe, «Volver a revisar» y «Usar una clave de conexión»      |

### Defectos encontrados (en `$SP/defectos-d.md`, para el agente de la pantalla o de Go)

- **D-1** (pantalla, texto, menor): doble punto después de la hora: «Pediste el cambio el … 11:39 p.m..», «El
  administrador rechazó el cambio el … p.m..», «Podrás volver a revisar a las … p.m..» (y el de `CLOUD_BUSY`).
  `cloud.ts` (`cloudAutoView`, `cloudRecheckAtText`, `cloudBusyUntilText`). La guía cita esos textos sin la fecha.
- **D-2** (pantalla, diseño, menor): el «Código de esta computadora» se parte en dos renglones en 1280 px
  (`CloudAutoLink.tsx`, `dl.license-facts`).
- **O-1** (Go, observación sin efecto visto): `cloudsync.New` registra `Wake` antes que `noteLicenseAccepted`; en teoría
  el ciclo despertado podría llegar a la consulta de fondo antes de que se encienda la bandera (se consultaría en el
  ciclo siguiente). En las corridas la consulta de fondo llegó siempre en menos de 1 s.

### No comprobado

- La suite completa de Playwright con la especificación nueva (es de la Fase F), Windows (`dev.mjs` no pasa la nube:
  se omite) y la aplicación nativa (Tauri/WebKit real).
- El tema oscuro y 1024 px (las capturas son en claro y 1280 px, como pide la especificación).
- `cloud_inactive`, `license_invalid`, `linked_elsewhere`, `replacement_expired` y `unsupported` en Playwright (no están
  entre los seis escenarios de la §5; los cubren Vitest y las pruebas de Go); `CLOUD_BUSY` tampoco.
- Nada contra `cloud.sicrat.com` (Fase E). Los textos de la guía para los estados que no se vieron en Playwright salen
  del contrato 1.1.0 (`reference/errors.go`) y de `doc-c.md`.

### Lo que deben saber el coordinador y las otras fases

- La guía y `CLAUDE.md` dicen «en curso»: la Fase F cambia la fila de §13–14, la versión 0.22.0 y la «Última revisión»
  al cerrar. Si la Fase E cambia algo de lo que ve el dueño, la guía (§3.3, §6, §7 y «Lo que ya se comprobó») se ajusta.
- Si se corrige D-1 o D-2, ninguna expectativa de Playwright cambia: las frases con fecha se comparan sin el punto
  final (`texts.requestedOn` y `rejectedOn`, commit `6258f1c7`), así que pasan con el punto de más y sin él.
- La Fase F corre la especificación en la suite con `--nube` (o `ADEL_NUBE_LOCAL`); el arnés de esta fase es
  `$SP/pw-iso.py` (por omisión `$SP/wt-d`; `ADEL_PW_ROOT` para otro árbol).

### Defectos y observaciones de la Fase D (para otros agentes)

final, así que sigue pasando cuando se corrija D-1.

## D-1 (pantalla, texto; menor): doble punto después de una hora «p.m.»/«a.m.»

- **Qué**: las frases que terminan con una fecha u hora ponen un punto después de la hora, que en `es-MX` ya termina en
  punto: «Pediste el cambio el 12 de diciembre de 2026 a las 11:39 p.m..», «El administrador rechazó el cambio el 12 de
  diciembre de 2026 a las 11:39 p.m..» y «Podrás volver a revisar a las 11:39 p.m..» (también «ADEL POS Cloud pidió
  esperar: podrás intentarlo de nuevo a las … p.m..», por la misma forma).
- **Cómo se ve**: las capturas `$SP/capturas/chromium-n3-pediste-el-cambio.png`, `chromium-n3-cambio-rechazado.png` y
  `chromium-n3-sucursal-no-existe.png` (Chromium, 1280 px).
- **Dónde**: `desktop/src/services/cloud.ts`: `cloudAutoView` (`Pediste el cambio el ${requested}.` y `El administrador
rechazó el cambio el ${decided}.`), `cloudRecheckAtText` y `cloudBusyUntilText` (la hora de `cloudTime`). Las pruebas
  de Vitest no lo ven porque comparan con la misma fecha armada.
- **Propuesta**: no agregar el punto final cuando el texto ya termina en «.» (o quitarlo de la hora), y que
  `stageN3Cloud.test.tsx` revise que ninguna línea termine en «..». La guía del dueño cita los textos sin la fecha.

## D-2 (pantalla, diseño; menor): el «Código de esta computadora» se parte en dos renglones

- **Qué**: con la solicitud pendiente, el `server_id` (36 caracteres, en `font-mono`) va dentro de `dl.license-facts`
  y en 1280 px se parte en dos renglones («7447735a-d741-4d8b-963e-» / «422a52cbd004»). No se corta, pero el dueño lo
  compara con el del panel de la nube y partido es más fácil leerlo mal.
- **Cómo se ve**: `$SP/capturas/chromium-n3-pediste-el-cambio.png`.
- **Dónde**: `desktop/src/pages/cloud/CloudAutoLink.tsx` (el bloque `view.serverID`, `data-testid="cloud-auto-server-id"`)
  y el ancho de la columna de `.license-facts` en `styles.css`.
- **Propuesta**: que ese `dd` ocupe el renglón completo (o `white-space: nowrap` con desbordamiento visible en pantallas
  angostas).

## O-1 (Go; observación, sin efecto visto): el orden de los dos oyentes de `OnLicenseAccepted`

- `cloudsync/service.go` (`New`) registra primero `service.Wake` y después `service.noteLicenseAccepted`. Las dos se
  llaman seguidas dentro de `Accept`, pero el trabajo despertado podría llegar a `backgroundAutoCheck` antes de que la
  bandera `autoPending` se encienda; entonces esa licencia se consultaría en el ciclo siguiente (hasta 5 min después)
  en lugar de enseguida. En la práctica el ciclo lee la base y la licencia (con el mutex del gestor, que `Accept` tiene
  tomado) antes de llegar ahí, y en las corridas de Playwright de esta fase la consulta de fondo siempre llegó en menos
  de 1 s. Registrar `noteLicenseAccepted` antes que `Wake` lo cerraría sin costo.

---

## Revisión independiente de la etapa N3 (12 y 13/12/2026)

Árbol `$SP/wt-rev`, rama `etapa-n3-rev`, sobre `858717a8` (A+B `a91a3f12` y C `b84aee17` unidas). Solo lo que pide la
§0 de la especificación: **la firma**, que **ningún camino vincule sin la aceptación del aviso** y que **la consulta no
sature la nube**. No se cambió código de producción. Commits de la revisión (solo pruebas):

- `89dc5162` pruebas de R-1 a R-4 (`cloudsync/review_n3_test.go`) y el barrido de `SignCloud`
  (`licensing/review_n3_cloudsign_test.go`, pasa);
- `5597b3c3` pruebas de R-7 (Go) y R-9 (Vitest, al final de `desktop/src/pages/stageN3Cloud.test.tsx`);
- `29b164fd` prueba de R-5 (`administration/review_n3_notice_test.go`).

**Las pruebas de R-1, R-2, R-3, R-4, R-5, R-7 y R-9 fallan con el código revisado a propósito**: cada una afirma lo
que debería pasar y su mensaje de falla dice lo que pasa. El coordinador decide si se quedan (con la corrección) o se
quitan (si el hallazgo se documenta sin corregir).

No se llamó a `cloud.sicrat.com` ni a `licensing.sicrat.com`, no se tocó la nube local `$SP/nube-local`, ni la
instalación real, ni el clúster 55710, ni el archivo de códigos de licencia. No se lanzaron subagentes.

### Hallazgos

| #   | Gravedad   | En corto                                                                                                                                                                      |
| --- | ---------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| R-1 | importante | `AutoLink` adopta la vinculación aunque el 200 de la nube sea de **otra cuenta o sucursal** que la del aviso aceptado; la consulta con que compara no tiene vigencia          |
| R-2 | menor      | Lo guardado de la consulta es **una sola llave**: dos formas de escribir la misma nube se desalojan y saltan la reutilización, el `Retry-After` y «una a la vez»              |
| R-3 | menor      | Un 429 de `POST /links/auto` **olvida la consulta** y Go no guarda la espera: otra terminal (o la misma al volver a abrir) vuelve a llegar a la nube dentro del `Retry-After` |
| R-4 | aviso      | Un 200 ilegible de la consulta se reutiliza **10 s** como «sin respuesta» y dice «revisa el internet» con «Volver a revisar» encendido                                        |
| R-5 | aviso      | `cloud/auto-link` acepta `notice_version` **«1»** (el aviso de la N2, sin destino)                                                                                            |
| R-6 | aviso      | `recoverLink` (N1) adopta una vinculación con el archivo de fuera de la base sin pedir el aviso: no es de la N3, se anota                                                     |
| R-7 | aviso      | Dos «Aceptar y conectar» a la vez hacen **dos** `POST /links/auto` y **dos** vinculaciones locales                                                                            |
| R-8 | aviso      | Con `CLOUD_LOCAL_SAVE_FAILED` la auditoría dice `cloud.link_failed` sin `link_id` ni el destino real, aunque la nube vinculó y luego se recupera sin auditar                  |
| R-9 | aviso      | La pantalla deja «Volver a revisar» apagado más de lo que pide el `Retry-After` cuando Go da la consulta guardada de un `CLOUD_BUSY`                                          |

#### R-1 (importante): se vincula a un destino que nadie aceptó

- **Escenario.** La pantalla consulta y muestra «Tu sucursal está lista…: _Restaurante de Pruebas — Centro_» con el
  aviso «Vas a conectar esta computadora a _Restaurante de Pruebas — Centro_». La pantalla se queda abierta (por diseño
  no vuelve a consultar: N3-D20). Mientras, el propietario registra ese `license_id` en otra sucursal u otra cuenta
  (corrige un error, o se equivoca de cliente). Horas después la persona presiona «Aceptar y conectar».
  **Resultado:** Go responde 200 y la sucursal queda vinculada a «_Otra Cuenta — Norte_»; el ciclo despierta y empieza
  la carga inicial hacia esa cuenta. El aviso aceptado decía otra. Prueba: `TestRevisionN3R1AutoLinkAdoptsAnotherDestination`
  («aceptó «Restaurante de Pruebas, S.A. de C.V. — Centro» y quedó vinculada a «Otra Cuenta, S.A. de C.V. — Norte»
  (motor: vinculada=true, sucursal "Norte")»).
- **Dónde.** `backend/internal/cloudsync/autolink.go`: la comparación (líneas 617–626) usa `autoAnswerFor`
  (383–391), que devuelve la consulta guardada **sin mirar su antigüedad**; después del 200 (637), `completeLink`
  (648) adopta `response.Link` sin compararlo con `target`. La auditoría sí deja los dos (`target` y
  `account_name`/`branch_name`), pero ya vinculada.
- **Por qué importa.** Es la garantía de §0 y de la guía 1 bis.4: el aviso lleva _Cuenta — Sucursal_ «así el dueño ve
  a dónde irán sus datos antes de aceptar». La nube vuelve a comprobar todo, pero vincula a la sucursal que tenga el
  `license_id` **ahora**. La probabilidad es baja (hace falta un cambio en la nube entre la consulta y el botón), pero
  la ventana no tiene límite de tiempo y el efecto es enviar datos a otra cuenta.
- **Corrección propuesta.** (1) En `AutoLink`, después del 200: si `response.Link.AccountName`/`BranchName` no son los
  de `target`, no llamar a `completeLink`; cerrar en la nube con `POST /unlink` (motivo `by_installation`, no apaga la
  bandera), olvidar la consulta, responder 409 `CLOUD_AUTO_TARGET_CHANGED` (`reason: target`) y auditar
  `cloud.link_failed` con los dos destinos y si se cerró. Si el `POST /unlink` falla, la consulta siguiente dirá
  `already_linked` o `linked_elsewhere` con el destino real, y la pantalla pide el aviso de ese. (2) Además, rechazar
  con `CLOUD_AUTO_TARGET_CHANGED` (`reason: stale`) una consulta guardada más vieja que su reutilización (`until`): la
  pantalla ya vuelve a consultar con ese código y el costo es una consulta por botón presionado.

#### R-2 (menor): la reutilización, el `Retry-After` y «una a la vez» son por dirección, con una sola llave guardada

- **Escenario.** `POST cloud/auto-check` con `{"address":"https://cloud.sicrat.com"}` y luego con
  `{"address":"https://cloud.sicrat.com:443"}`, alternando: las dos firman el mismo host (`HostFromBaseURL` quita
  `:443`), pero `NormalizeBaseURL` deja `:443` en la dirección base, así que son dos llaves. Cada llamada desaloja lo
  guardado de la otra y **cada una llega a la nube** (salud, desafío y consulta), aunque la nube haya pedido esperar
  con `Retry-After` y aunque no hayan pasado los 2 minutos. Con llaves distintas, además, puede haber dos consultas en
  curso a la vez. Prueba: `TestRevisionN3R2ReuseAndRetryAfterArePerAddress` (127.0.0.1 y localhost con el mismo
  puerto; 429 con `Retry-After: 300`): «20 llamadas … llegaron 20 veces a la nube; se esperaban a lo más 2».
- **Dónde.** `autolink.go`: `autoCache` guarda una sola llave (194–201) y `sharedAutoCheck` reemplaza el vuelo y lo
  guardado cuando la llave cambia (420, 447); el `Retry-After` vive en esa respuesta (`failedAuto`, 512).
  `client/address.go` 60 (el puerto normal no se quita de la dirección base).
- **Alcance real.** La pantalla siempre manda `default_address` y la consulta de fondo usa la misma, así que con el
  escritorio no pasa: hace falta llamar a la ruta a mano con una sesión con `cloud.manage`. Se anota como defensa: los
  límites de la nube son por IP, no por dirección escrita.
- **Corrección propuesta.** Guardar el `Retry-After` por host (o para todas las llaves) y no por llave; guardar lo
  consultado en un mapa pequeño por llave (que venza con `until`) en lugar de una sola; y quitar `:443`/`:80` en
  `NormalizeBaseURL` para que las direcciones equivalentes den la misma llave (también ayuda a `cloud/link`).

#### R-3 (menor): el `Retry-After` de `POST /links/auto` no se guarda en Go

- **Escenario.** La terminal A presiona «Aceptar y conectar» y la nube responde 429 (`Retry-After: 600`; vinculaciones
  por IP). A apaga sus botones 600 s (`blockedUntil` de `CloudAutoLink`), pero Go **olvidó la consulta** (cualquier
  `*APIError`, también `rate_limited`) y no guarda ninguna espera. La terminal B abre la pantalla 10 s después: la
  consulta es nueva (cuesta una consulta) y «Aceptar y conectar» vuelve a llegar a la nube. Lo mismo en A si sale y
  vuelve a entrar (la espera estaba en el estado de React). Prueba: `TestRevisionN3R3LinkRetryAfterIsNotKeptInGo`:
  «dentro del Retry-After de 600 s de POST /links/auto, el segundo botón llegó otra vez a la nube (2 vinculaciones)».
- **Dónde.** `autolink.go` 637–644 (`forgetAutoCheck` con cualquier `APIError`); `CloudAutoLink.tsx` `linkFailed`,
  caso `CLOUD_BUSY` (la espera solo local).
- **Corrección propuesta.** Con `rate_limited` en `POST /links/auto` (o en su desafío), no olvidar la consulta y guardar
  en el servicio una espera de vinculación por host; mientras dure, `AutoLink` (y `Link`, que comparte los dos límites
  según el contrato 16.2) responde `CLOUD_BUSY` con `retry_after_seconds` sin llamar a la nube.

#### R-4 (aviso): un 200 ilegible de la consulta se trata como «sin respuesta»

- **Escenario.** La consulta responde 200 con un cuerpo que `AutoLinkCheckResponse.valid()` no acepta (un `result`
  desconocido, una respuesta truncada de un proxy…). El cliente devuelve `*TransportError` `invalid_response`
  (`client.go` 381) y `failedAuto` lo reutiliza 10 s (`autolink.go` 501) y no lo da por respondido. La pantalla
  muestra `CLOUD_UNREACHABLE` («No se pudo conectar… Revisa la conexión a internet») con «Volver a revisar»
  encendido a los 10 s; la consulta de fondo lo reintenta cada ciclo. Cada intento **sí llega a la nube** y cuenta
  para las 60 consultas por hora. Prueba: `TestRevisionN3R4UnreadableAnswerIsReusedOnlyTenSeconds`: «se reutilizó 10 s
  y en un minuto llegaron 7 consultas».
- **Corrección propuesta.** En `failedAuto`, un `invalid_response` de la consulta (la nube contestó) se reutiliza como
  una respuesta (`autoReuse`), se da por respondido para la consulta de fondo y la ruta lo presenta como error del
  programa (el texto de `unexpected_response`), sin «Volver a revisar».

#### R-5 (aviso): `cloud/auto-link` acepta el aviso versión 1

- **Escenario.** `POST cloud/auto-link` con `notice_accepted: true` y `notice_version: "1"` pasa la comprobación del
  aviso (la prueba llega hasta `CLOUD_NOT_AVAILABLE`). La versión 1 es el aviso de la N2, **sin destino**; los tres
  botones automáticos solo existen en un escritorio que muestra la versión 2 con _Cuenta — Sucursal_ (N3-D11), así que
  una aceptación «1» en esta ruta no es la del aviso que exige la §2.2. Solo la manda un cliente hecho a mano. Prueba:
  `TestRevisionN3R5AutoLinkNeedsTheNoticeWithTheTarget`.
- **Dónde.** `administration/cloud.go` 94 (`noticeVersionPattern`) y 166.
- **Corrección propuesta.** En `cloud/auto-link`, exigir una versión del conjunto que lleva el destino (hoy `"2"`);
  `cloud/link` sigue aceptando cualquiera bien formada (un escritorio 0.21.0 manda «1» con la clave).

#### R-6 (aviso, de la N1): `recoverLink` adopta sin pedir el aviso

- `cloudsync/operations.go` 222–252: sin vinculación en la base pero con `cloud-link.json`, el ciclo hace `GET /status`
  y `adoptLink` sin que nadie acepte nada. Es el único camino a `adoptLink` sin aviso. **No llama a `POST /links/auto`**
  y solo recupera una vinculación que este mismo par tiene en la nube y cuyo archivo escribió `completeLink` después de
  un 200 aceptado (con clave o automático). Con la N3 conviven dos salidas para el mismo caso (restaurar un respaldo
  anterior a la vinculación): con el archivo, en silencio; sin él, `already_linked` con el aviso y «Recuperar la
  conexión». No pide cambio; se anota para que la guía y el avance digan que es así a propósito.

#### R-7 (aviso): dos vinculaciones automáticas a la vez

- **Escenario.** Dos terminales con la pantalla abierta presionan «Aceptar y conectar» casi a la vez (o un cliente
  repite la petición). Las dos pasan la comparación (la consulta se olvida solo al volver la primera), las dos llegan a
  `POST /links/auto` (la segunda del mismo par conserva la de la nube) y las dos hacen `completeLink`: `engine.Link` dos
  veces. Si el ciclo alcanzó a enviar en la época de la primera, la segunda empieza otra época con la carga inicial
  completa (contrato 5.7). Prueba: `TestRevisionN3R7TwoAutoLinksAtOnce`: «2 POST /links/auto y 2 vinculaciones
  locales». `Link` con clave tiene el mismo patrón desde la N1.
- **Corrección propuesta.** Un candado del servicio (un `sync.Mutex` o un indicador) para `AutoLink` y `Link`: la segunda
  espera y después falla en `autoReadiness` con `CLOUD_ALREADY_LINKED`, o con `CLOUD_AUTO_TARGET_CHANGED` porque la
  consulta ya se olvidó.

#### R-8 (aviso): auditoría de `CLOUD_LOCAL_SAVE_FAILED` (N3-D12)

- Con el 200 de la nube y la parte local fallida, `AutoLink` devuelve `nil, attempt, err` (`autolink.go` 648–651) y
  `completeCloudAutoLink` audita `cloud.link_failed` con `code: CLOUD_LOCAL_SAVE_FAILED` y el destino visto, sin
  `link_id` ni los nombres que respondió la nube. Después `recoverLink` completa la vinculación sin auditar: en la
  bitácora no queda ningún `cloud.linked` de una vinculación que sí ocurrió. Igual que `cloud/link` desde la N1.
- **Corrección propuesta.** Llevar en `AutoLinkAttempt` el `link_id` y los nombres del 200 cuando la nube vinculó, y
  ponerlos en el detalle (o auditar `cloud.linked` con `local_saved: false`).

#### R-9 (aviso): «Volver a revisar» apagado de más con la consulta guardada de un `CLOUD_BUSY`

- **Escenario.** La terminal A recibe la consulta con 429 y `Retry-After: 300` a las 18:00. La terminal B abre la
  pantalla a las 18:04: Go le da la guardada con `recheck_wait_seconds: 60` (lo que falta) y
  `error.retry_after_seconds: 300` (el `Retry-After` original, que `fillAutoProblem` vuelve a calcular). `consult()` usa
  el mayor (`CloudAutoLink.tsx` 114–117): el botón queda apagado hasta las 18:09 mientras el texto dice «Podrás volver
  a revisar a las 18:05». No satura (al contrario), pero se contradice. Prueba Vitest
  `revisión N3 › R-9 …`: «apagado 240 s más de lo que falta del Retry-After».
- **Corrección propuesta.** Usar solo `recheck_wait_seconds` (Go ya le suma el `Retry-After`, `failedAuto` 508–512), o
  `retry_after_seconds` solo cuando `fresh` es verdadero.

### Peor caso de peticiones a la nube por hora (contrato 16.2)

Una instalación (un servidor principal), la dirección por omisión, la nube respondiendo. «Consulta» = `GET /api/health`

- un desafío `link` + `POST /links/auto/check` (+ `GET /status` firmado con su desafío si dice
  `installation_linked_elsewhere`).

| Petición                      | Límite de la nube                           | Peor caso de AD-EL POS por hora                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| ----------------------------- | ------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `POST /links/auto/check`      | 60 por IP                                   | **30**: la pantalla (cualquier número de terminales) y la consulta de fondo comparten una reutilización de 2 min. Más una por cada «olvido» (vincular, desconectar, una vinculación rechazada: cada uno ya es una petición de la persona, ≤ 10 por hora por el límite de vinculaciones). Sin respuesta que llegó a la nube y venció: ≤ 1 cada 70 s (60 s de plazo + 10 s) ≈ 51 si alguien presiona en cada oportunidad. **Sin límite** con R-2 (llamadas hechas a mano) y hasta 360 con R-4 si alguien presiona cada 10 s |
| Desafíos (`POST /challenges`) | 60/min por IP; 120/min por instalación      | ≤ 2 por consulta (la de `challenge_invalid` y la de `GET /status`) + 1–2 por vinculación ≈ 70–80 por **hora** (≈ 1,3 por minuto)                                                                                                                                                                                                                                                                                                                                                                                          |
| `GET /api/health`             | sin límite en 16.2                          | 1 por consulta o vinculación; sin internet (falla rápida) la pantalla puede repetir cada 10 s (≤ 360) y la de fondo cada ciclo (≤ 12)                                                                                                                                                                                                                                                                                                                                                                                     |
| `POST /links/auto`            | 10 por IP (con `POST /links`); 5 rechazadas | Solo con un botón: se apaga mientras vincula y después de un rechazo hasta otra consulta, y la siguiente consulta ya no ofrece «Pedir el cambio» (dice `replacement_pending`). Acotado por la persona; con R-3, otra terminal puede repetir dentro del `Retry-After`                                                                                                                                                                                                                                                      |
| Peticiones firmadas           | 120/min por instalación                     | `GET /status` solo con `linked_elsewhere` (≤ 30) y `POST /unlink` con «Desconectar» en otra sucursal (persona)                                                                                                                                                                                                                                                                                                                                                                                                            |

- **La consulta de fondo:** 1 por revisión de la licencia cuando la nube contesta algo que no cambia; si no contesta o
  responde un error que se reintenta, lo intenta otra vez en cada ciclo en que ya venció la reutilización: con el
  intervalo normal (5 min) son ≤ 12 por hora, dentro de las 30 compartidas, y para con la primera respuesta.
  Revisiones nuevas: la revisión automática de la licencia corre 1–5 min después de arrancar y cada 23–25 h (1 h si
  falla), y «Buscar actualización» (persona): ≈ 1 por día. **Nunca al arrancar**: la bandera `autoPending` nace apagada
  y solo la enciende `Accept` (que solo avisa con un SHA-256 nuevo); la primera revisión automática puede traer una
  revisión nueva a los 1–5 min, y entonces sí consulta (es «al aceptar una licencia nueva»).
- **Con `ADEL_TEST_CLOUD_INTERVAL=1s`** (solo `test_mode` y solo loopback): con la nube local fallando con errores que
  se reintentan, una consulta cada 2 min (o cada 1 s con `ADEL_TEST_CLOUD_AUTO_REUSE=1s`): hasta ≈ 3600 por hora contra
  la nube local, hasta que su límite responde 429 (y el `Retry-After` se respeta, hasta 1 h). Sin respuesta: una cada
  10 s más el plazo. No llega a una nube real: las dos variables y la guarda de loopback solo existen con `test_mode`.
- **Varias instalaciones detrás de la misma IP:** cada una reutiliza aparte (30·N por hora); desde N = 2 se puede llegar
  a las 60 por IP y la nube responde 429, que se respeta. Un restaurante tiene un solo servidor principal.

### Lo que revisé y quedó bien

**La firma**

- `licensing/cloudsign.go` `cloudMessagePair`: rechaza salto final y `\r` sobre el mensaje entero y renglones vacíos,
  compara el primer renglón **completo** con `==` y exige el número exacto de renglones de cada prefijo (`LINK` 10, `REQ`
  12, `AUTOLINK-CHECK` y `AUTOLINK` 9); el par sale de los renglones 6 y 7 en las tres de vincular y de 9 y 10 en `REQ`, y
  `SignCloud` lo compara con el de `signingIdentity()` antes de firmar (`ErrCloudPairMismatch`). La llave nunca sale del
  paquete. Barrido propio (pasa): 27 primeros renglones (los 4 de la nube; espacio antes y después, tabulador, BOM, NUL,
  mayúsculas y minúsculas, `V2`, sin guion, guion bajo, `-CHECK-`, `-CHECK-V2`, letra de ancho completo, `ADELPOS-LIC-V1`,
  `ADELPOS-LICREQ-V1`…) × 1 a 14 renglones, con el par en 6/7 **y** 9/10 para que un error de clasificación no se salve
  por el par: solo firman las 4 formas del contrato; y esas 4 con salto final, `\r\n`, un renglón vacío, uno de más o
  uno de menos, tampoco. Ningún mensaje del servidor de licencias pasa (su prueba de posesión tiene 7 renglones y otro
  primer renglón).
- `cloudsync/contract/messages.go` `autoLinkMessage`: los 9 renglones de 5 bis.4 en su orden (prefijo, entorno, host,
  desafío, nonce, par, SHA-256 de `license_jws` tal como viaja, `pos_time`) con `joinMessageLines` (sin vacíos ni
  saltos). `TestVectorsAutoLinkProofs` reproduce byte por byte los 8 casos de `auto_link_proofs` (3 válidas, 5 que deben
  fallar) y `TestSignCloudSignsTheAutoLinkVectors` los firma con `licensing`.
- El cliente: `AutoLinkCheck` firma con `AutoLinkCheckMessage` y va a `/links/auto/check`; `AutoLink` con
  `AutoLinkMessage` y va a `/links/auto`; cada intento pide **su** desafío `link`, usa el entorno de la licencia, el host
  de la dirección base y el SHA-256 de la misma `license_jws` que va en el cuerpo, sin `link_code` y sin encabezados de
  firma; `challenge_invalid` se reintenta una vez. La nube simulada arma el mensaje con el prefijo **de la ruta** y lo
  verifica (`Failures` en cero en todas las pruebas que la usan).
- La copia `contracts/nube/v1/` y `docs/nube/INTEGRACION.md` son iguales a la etiqueta `v1.1.0` (`diff -r` sin
  diferencias; commit `01a39b76…`; SHA-256 del contrato `2404c173…`).

**Ningún camino vincula sin la aceptación**

- La única llamada a `POST /links/auto` es `client.AutoLink`; su único llamador es `cloudsync.(*Service).AutoLink`; el
  suyo, `completeCloudAutoLink`, que solo se alcanza con la operación `auto_link` que arma el caso `cloud/auto-link` de
  `cloudRoutes`. Ese caso pide `cloud.manage` antes de leer el cuerpo y `cloudNoticeAccepted` antes de mirar `intent`,
  `target` o el servicio: sin aviso, `CLOUD_NOTICE_REQUIRED` sin tocar la nube ni auditar, en los tres `intent`
  (comprobado en `TestCloudAutoLinkRoutes`). `cloudOperation` solo se construye en `cloudRoutes`.
- `completeLink`/`adoptLink`: los llaman `Link` (la clave, con `cloudNoticeAccepted` en `cloud/link`), `AutoLink` y
  `recoverLink` (R-6). La consulta de fondo (`backgroundAutoCheck` → `sharedAutoCheck` → `queryAuto`) solo hace salud,
  desafío, consulta y `GET /status`. `OnLicenseAccepted` solo enciende `autoPending` y despierta al ciclo. `Status`,
  `AutoStatus` y el arranque no consultan ni vinculan. `UnlinkElsewhere` solo llama a `POST /unlink` y no escribe nada
  local. `challenge_invalid` en la vinculación: un reintento dentro del mismo botón (guía 1 bis.5).
- La pantalla: los tres botones («Aceptar y conectar», «Recuperar la conexión», «Pedir el cambio») aparecen solo con
  `intent` y destino de Go, siempre con el aviso v2 con destino visible (la primera frase en negritas con el nombre en
  cursivas, luego el texto sin destino) y la línea «Al presionar «…» aceptas este aviso» en los dos que no dicen
  «Aceptar»; `autoLinkCloud` manda `notice_accepted: true`, `notice_version: "2"`, el `intent` y el destino que se
  mostró. `link()` solo corre con `onClick`: nada vincula al abrir, al volver a revisar, al recibir `ready` ni desde el
  aviso de la pantalla principal (que solo lee `GET cloud/auto-check` y abre la pantalla). Con la clave, la casilla
  «Entendido» y la v2 sin destino.
- Auditoría (N3-D12): `cloud.linked` con `method: "auto"`, `intent`, `notice_version`, el destino visto, `cloud_url`,
  `link_id`, los nombres de la nube, `replaced_installation`, `cloud_active` y `new_epoch`; el 409
  `replacement_pending_approval` como `cloud.replacement_requested` con el `server_id`; lo demás `cloud.link_failed` con
  `code` y `cloud_code`; `cloud/link` agrega `method: "link_code"`; la consulta no se audita; en transacción aparte con
  `WithoutCancel`. Salvo R-8.

**Que la consulta no sature la nube**

- Una a la vez por llave: las llamadas durante una consulta esperan ese vuelo (16 a la vez = 1 salud, 1 desafío, 1
  consulta); el vuelo tiene su plazo de 60 s y no depende de la petición que lo empezó. Reutilización 2 min (200 o error
  que respondió la nube), el `Retry-After` si es mayor (hasta 1 h) y 10 s sin respuesta; se olvida al vincular,
  desconectar, con una respuesta de la nube a una vinculación y con otra licencia (otra llave). Salvo R-2 a R-4.
- Nunca al arrancar (la bandera nace apagada; probado con `Run` y muchos ciclos); nunca en `GET cloud/status`,
  `GET cloud/auto-check` ni en la relectura de 30 s (`CloudAutoLink` consulta solo al montarse, con `[]`, y con «Volver a
  revisar»; `useLiveResource` conserva los datos al fallar, así que no se vuelve a montar). Una vez por revisión (el
  SHA-256 en la 0035, sobrevive a reinicios). La consulta de fondo corre con el turno del ciclo (≤ 60 s): `completeLink`
  espera el turno hasta 3 min, así que no choca.
- «Volver a revisar» apagado mientras se reutiliza y durante el `Retry-After` (de Go, en `recheck_wait_seconds`, que es
  relativo); «Pedir el cambio» y los demás botones apagados después de un rechazo hasta la siguiente consulta; otra
  terminal con la pantalla vieja no puede repetir la solicitud: Go ya olvidó la consulta y responde
  `CLOUD_AUTO_TARGET_CHANGED` sin llamar a la nube.
- Las variables de `test_mode`: `cloudTestAddress` y `cloudTestAutoReuse` no hacen nada sin `test_mode`, y `New` las
  vuelve a revisar (solo con `TestMode`, `LoopbackAddress` y de 1 s a 2 min). `LoopbackAddress` exige una dirección que
  `NormalizeBaseURL` acepte y un host `localhost` o IP de loopback (rechaza `0.0.0.0`, `127.0.0.1.nip.io`, usuario en la
  dirección); la conexión real la guarda además el marcador de loopback de `test_mode`, salvo con
  `ADEL_CLOUD_ALLOW_REMOTE=1` (prueba a mano de la N2).

### Pruebas que corrí (resultados reales)

Todas en `$SP/wt-rev` con `source $SP/env.sh` (`TMPDIR=$SP/tmp-rev`); las de PostgreSQL con
`$SP/iso.sh $SP/wt-rev rev …` (clúster aislado 55499, base borrada al terminar).

- `go test ./internal/licensing -run SignCloud`: ok. `go test ./internal/cloudsync/contract ./internal/cloudsync/client`:
  ok. `go test ./internal/cloudsync -run Auto -v`: 7 pruebas de la Fase B, todas PASS (`TestAutoCheckOnlyInTheThreeMoments`,
  `…OneAtATimeAndReused`, `…OncePerRevision`, `…States`, `…Preconditions`, `TestAutoLinkComparesAndUsesTheLinkPath`,
  `TestNoAutomatedTestEnablesTheRealCloud`); con `TestBackgroundCheckAfterTheCloudClosedTheLink` y
  `TestUnlinkElsewhere`: ok.
- `iso.sh … ./internal/administration -run TestCloudAutoLinkRoutes -count=1 -v`: PASS (6,45 s).
- `go test ./cmd/ad-el-pos-server -run 'TestCloudTest|TestCloudRemote' -v`: 4 PASS.
- Barrido propio `TestRevisionN3SignCloudOnlyTheFourShapes` (con `-race`): PASS.
- Demostraciones (con `-race`, sin carreras): `TestRevisionN3R1…`, `R2…`, `R3…`, `R4…`, `R7…` FAIL y
  `TestRevisionN3R5…` FAIL, cada una con el mensaje citado en su hallazgo.
- `npm test` (antes de agregar R-9): 119 archivos, 1193 pruebas, todas pasan. `npm test -- src/pages/stageN3Cloud.test.tsx`
  con R-9: 1 falla (R-9) y 1193 pasan.
- `gofmt -l` sin salida en los archivos nuevos; `go vet` de `cloudsync`, `licensing` y `administration`: sin avisos;
  `./scripts/dev.sh format-check`: limpio.

### No comprobado

- Nada contra la nube local 1.1.0 (`$SP/nube-local`, en uso por la Fase D) ni contra `cloud.sicrat.com`: todo con la
  nube simulada de Go y con `invoke` simulado en Vitest. En particular, que la nube real vincule al destino nuevo en
  R-1 (lo dice el contrato 5 bis.5–5 bis.7: la vinculación vuelve a comprobar y vincula a la sucursal que tenga el
  `license_id`), que `https://cloud.sicrat.com:443` llegue a la misma nube con el mismo host firmado (R-2) y que un 429
  de `POST /links/auto` no cuente como vinculación rechazada.
- R-1: no se probó la corrección propuesta (cerrar con `POST /unlink` después del 200), ni qué hace la nube real con un
  cambio de nombre de la cuenta o la sucursal entre la consulta y el botón.
- La doble pulsación en un mismo botón (React 18 apaga el botón antes del segundo clic; no se midió en WebKit).
- Playwright y WebKit: no se corrieron (Fase D).
- El peor caso por hora está calculado sobre el código, no medido contra una nube con límites.

### Decisiones del coordinador sobre la revisión (13/12/2026)

- **Se corrigen en Go** (el agente de las fases A y B): R-1 (comparar el 200 con el destino aceptado; si no coincide,
  no adoptar, cerrar en la nube y responder `CLOUD_AUTO_TARGET_CHANGED` con `reason: "target"`; sin vigencia máxima de
  la consulta guardada, porque la comparación del 200 es la garantía), R-2 (puertos por omisión fuera de la dirección;
  `Retry-After` y «una a la vez» por host), R-3 (la espera de un 429 de `POST /links/auto`, compartida), R-4 (un 200
  ilegible, 2 min), R-5 (`cloud/auto-link` solo con `notice_version` 2; la clave sigue aceptando 1 por los escritorios
  0.21.0), R-7 (las vinculaciones, en serie y en memoria) y R-8 (la auditoría de `CLOUD_LOCAL_SAVE_FAILED` y de la
  recuperación), más O-1 de la Fase D.
- **Se corrige en la pantalla** (el agente de la Fase C): R-9.
- **R-6, solo documentación**: `recoverLink` (N1) recupera sin aviso una vinculación que ya se aceptó, y no llama a
  `POST /links/auto`. Va en `docs/nube/ENVIO.md`.
- Las pruebas de demostración del revisor se quedan, adaptadas por quien corrige.

---

## Correcciones de Go de la revisión independiente (13/12/2026)

El agente Go de las fases A y B, en `$SP/wt-ab`, rama `etapa-n3-ab`. Commit **`5b2bf79c`** (sobre `a91a3f12`). Encargo:
`$SP/briefs/correcciones-go.md`; hallazgos: `$SP/doc-rev.md`. Las pruebas de la revisión
(`cloudsync/review_n3_test.go`, `licensing/review_n3_cloudsign_test.go`, `administration/review_n3_notice_test.go`)
vienen de `etapa-n3-rev` y ahora pasan. No se tocó `docs/nube/ENVIO.md` ni `docs/API_V1.md`, ni el escritorio, ni la
instalación real, ni el clúster 55710; no se llamó a ningún servidor real.

### Qué cambió, por hallazgo

- **R-1 (importante).** `cloudsync/autolink.go` `AutoLink`: después del 200 de `POST /links/auto`, si `account_name` o
  `branch_name` no son los del destino aceptado, **no se adopta nada** (ni el archivo de la vinculación, ni el turno, ni
  `adoptLink`), se cierra en la nube con `POST /unlink` firmado (`closeUnacceptedLink`: motivo `by_installation`, con su
  plazo de 20 s y sin depender de la petición; «cerrada» también si la nube ya la había cerrado), se olvida la consulta y
  se responde `*AutoTargetChangedError{Reason: "target"}` → **409 `CLOUD_AUTO_TARGET_CHANGED`** con
  `details.reason: "target"`. `AutoLinkAttempt` lleva `CloudLinkID`, `CloudPlace` y `CloudClosed`; la ruta audita
  **`cloud.link_failed`** con `target` (el aceptado), `cloud_target` (el que respondió la nube), `link_id` y
  `cloud_closed`. Sin vigencia máxima de la consulta guardada (decisión del coordinador). **Si el cierre falla**, no se
  adopta de todos modos y la consulta siguiente dice `already_linked` con el destino real: recuperarla pide aceptar el
  aviso con ese destino (probado).
- **R-2 (menor).** `cloudsync/client/address.go` `NormalizeBaseURL` quita `:443` con https y `:80` con http (como
  `HostFromBaseURL`). Una dirección guardada con el puerto (`cloud_url` de la base o el archivo de la vinculación) se
  vuelve a normalizar en `client.New` y firma el mismo host: nada depende de lo contrario (solo cambió la expectativa de
  `TestNormalizeBaseURL`). La caché de la consulta (`autolink.go`): lo consultado **por llave** en un mapa pequeño (hasta
  8, se descarta la más vieja, sin vencer por tiempo: `cloud/auto-link` sigue comparando con la última de su llave); el
  vuelo en curso **por host** (con la consulta de otra llave del mismo host en curso, se espera a que termine y se vuelve
  a ver); y el `Retry-After` como **espera del host** (`autoBusy`), que olvidar lo consultado no quita.
- **R-3 (menor).** Un `rate_limited` de `POST /links/auto` (o de su desafío) ya no olvida la consulta: guarda la espera
  del host (`noteLinkBusy`; sin `Retry-After`, 1 min; hasta 1 h). Mientras dura, **`POST cloud/auto-check`** responde
  `200` con `state: "failed"`, `error.code: "CLOUD_BUSY"`, `retry_after_seconds` y `recheck_wait_seconds` con **lo que
  falta**, y **`POST cloud/auto-link`** responde **429 `CLOUD_BUSY`** con `details.retry_after_seconds` (lo que falta),
  ninguno de los dos sin llamar a la nube, para cualquier terminal. La espera de un `Retry-After` de la consulta hace lo
  mismo (R-2). `cloud/link` (la clave) no la mira (decisión: solo la conexión automática).
- **R-4 (aviso).** `failedAuto`: un 200 ilegible de la consulta (`invalid_response`) pasa a ser
  `unexpected_response` (`client.UnexpectedResponse()`, nuevo), que la nube respondió y no se reintenta: se reutiliza
  2 min, la consulta de fondo lo da por respondido y la ruta lo presenta como `CLOUD_REJECTED` con
  `cloud_code: "unexpected_response"` y el texto «ADEL POS Cloud respondió algo inesperado…» (sin «Volver a revisar»).
- **R-5 (aviso).** `administration/cloud.go`: `cloud/auto-link` exige `notice_version` del conjunto con destino
  (`cloudTargetNoticeVersions`, hoy solo **«2»**); con otra (también «1» y «3») responde **400 `CLOUD_NOTICE_REQUIRED`**
  antes de mirar nada más y sin tocar la nube. `cloud/link` sigue aceptando cualquier versión bien formada («1» del
  escritorio 0.21.0).
- **R-6 (aviso).** Sin cambio de código (lo documenta el coordinador).
- **R-7 (aviso).** `cloudsync/service.go`: `linking`, un turno en memoria (canal de uno) para `Link`, `AutoLink`,
  `Unlink` y `UnlinkElsewhere`, que se espera con el contexto y **siempre antes del turno del ciclo** (nunca con él): el
  ciclo y las ventas no lo esperan, sin candados consultivos ni transacciones. La segunda operación ve lo que dejó la
  primera (`CLOUD_ALREADY_LINKED`).
- **R-8 (aviso).** `LocalSaveError` lleva la vinculación que respondió la nube (`Link`); las dos rutas (`cloud/link` y
  `cloud/auto-link`) auditan `cloud.link_failed` con `code: CLOUD_LOCAL_SAVE_FAILED`, `local_saved: false`, `link_id`,
  `account_name` y `branch_name`. **`recoverLink` no audita**: la auditoría sí admite un registro sin persona
  (`actor_kind: process`, como el vigilante de la licencia), pero la regla permanente de la N1 dice que el trabajo del
  envío **escribe solo `app.cloud_*`**; auditar desde el ciclo la rompería. Se anota: la recuperación queda en la bitácora
  del servidor (`cloud_link_recovered`), y la falla original ya queda auditada con el `link_id`.
- **O-1.** `New` registra primero `noteLicenseAccepted` y después `Wake`.

### Pruebas (resultados reales)

- Las de la revisión: `TestRevisionN3R1…`, `R2…`, `R7…` pasan tal cual; **`R3…` y `R4…` adaptadas** a las decisiones
  (R-3: la otra terminal recibe la espera con 590 s y nada llega a la nube, y al terminar la espera la consulta y el botón
  vuelven a la nube; R-4: el problema es `unexpected_response`, no reintentable; las dos siguen exigiendo una sola
  consulta o vinculación dentro de la espera). `TestRevisionN3R5…` y `TestRevisionN3SignCloudOnlyTheFourShapes` pasan.
- Nuevas (`cloudsync`, `-race`): `TestAutoLinkRefusesAnotherDestinationFromTheCloud` (no adopta, ni el archivo; cerrada
  en la nube `by_installation`; consulta olvidada; la siguiente dice el destino real; con el cierre fallido tampoco
  adopta y dice `already_linked` con «Norte»), `TestAutoCheckOneAtATimePerHost` (dos llaves del mismo host: a lo más 1 a
  la vez), `TestTwoKeyLinksAtOnce`, `TestAutoLinkLocalSaveErrorCarriesTheCloudLink`, `TestLicenseAcceptedFlagBeforeWake`.
  `TestNormalizeBaseURL` con `:443`, `:8443`, `:80` (también IPv6) y `http://127.0.0.1:443`.
- `TestCloudAutoLinkRoutes` (integración) con: las versiones «1» y «3» → `CLOUD_NOTICE_REQUIRED` en los tres intent; R-1
  por la ruta (409 `target`, auditado con `cloud_target` «Sur», `target` «Norte», `cloud_closed: true` y `link_id`; sin
  vincular); R-3 por la ruta (429 `CLOUD_BUSY` 600; 100 s después la consulta da `failed`/`CLOUD_BUSY` con 500 y la
  vinculación 429 con 500, sin peticiones nuevas a la nube); R-8 (503 `CLOUD_LOCAL_SAVE_FAILED` auditado con
  `local_saved: false`, `link_id` y «Cuenta Tres — Sur»).
- **Mutación** (a mano, revertida): sin la espera por host, `TestAutoCheckOneAtATimePerHost` falla («2 a la vez»).
- `gofmt -l` vacío, `go vet ./...`, `GOOS=windows GOARCH=amd64 go build ./...` OK; `./scripts/dev.sh format` (no cambió
  nada) y `format-check` OK. Sin `-tags`: `cloudsync/...`, `licensing`, `httpapi`, `cmd/ad-el-pos-server` ok.
- **Nube local 1.1.0** (`scripts/nube-local-e2e.py --escenarios vincular,desvincular,automatica`, 00:15–00:16, con
  `$SP/nube-local.en-uso` «fase AB» mientras se usó): **TODO BIEN**. Ese servidor pidió 14 consultas (6 sin rechazo, 2
  `branch_not_ready`, 1 `auto_link_disabled`, 2 `account_suspended`, 3 `replacement_pending_approval`) y 5 `POST
/links/auto` (3 `200`, 2 `409`). Ninguna `CLD-` en los registros. Al terminar: `reiniciar-base --si`, `detener`,
  archivo de uso borrado, puertos libres y 0 bases `adel_pos_test_*` en 55499.
- Integración completa con `$SP/iso.sh` (`licensing`, `cloudsync/...`, `administration`, `httpapi`, `database`,
  `cmd/ad-el-pos-server`; `-race -tags=integration`, 00:16–00:26, sobre `5b2bf79c`): **ninguna falla**. `licensing`
  107 PASS, `cloudsync` 62, `client` 11, `contract` 29, `engine` 19 y 1 SKIP (`TestLongPauseBoundedMemory`, solo
  medición), `records` 5, `administration` 51, `httpapi` 14, `database` 33 y `cmd/ad-el-pos-server` 13.

### Lo que cambia en `docs/API_V1.md` y `docs/nube/ENVIO.md` (para el coordinador al unir)

1. **`POST cloud/auto-link`**:
   - `notice_version` debe ser **«2»** (una versión del aviso con destino); con otra, aunque esté bien formada (también
     «1»), **400 `CLOUD_NOTICE_REQUIRED`** antes de mirar nada más. `cloud/link` sigue aceptando cualquier versión bien
     formada.
   - Nuevo caso de **409 `CLOUD_AUTO_TARGET_CHANGED` con `details.reason: "target"` después de llamar a la nube**: el
     200 de la nube trae otra cuenta o sucursal que la aceptada; no se vincula aquí, se cierra en la nube (`POST /unlink`,
     `by_installation`) y se olvida la consulta. Auditoría `cloud.link_failed` con `target`, `cloud_target`, `link_id` y
     `cloud_closed`. Si el cierre falla, la consulta siguiente dice `already_linked` con el destino real.
   - **429 `CLOUD_BUSY`** con `details.retry_after_seconds` (lo que falta) **sin llamar a la nube** mientras dure la
     espera del host (un `rate_limited` anterior de `POST /links/auto`, de su desafío o un `Retry-After` de la consulta).
   - `CLOUD_LOCAL_SAVE_FAILED` se audita con `local_saved: false`, `link_id`, `account_name` y `branch_name` (también en
     `cloud/link`).
   - Las vinculaciones (con clave o sin ella) y desconectar van de una en una en el servidor: la segunda espera y, si la
     primera vinculó, responde `CLOUD_ALREADY_LINKED`.
2. **`POST cloud/auto-check`**:
   - Durante la espera del host: `200` con `state: "failed"`, `error: {code: "CLOUD_BUSY", message, cloud_code:
"rate_limited", retry_after_seconds}` y `recheck_wait_seconds` (los dos con lo que falta), `fresh: false`, sin
     llamar a la nube, para todas las terminales.
   - Un 200 ilegible de la nube: `state: "failed"`, `error.code: "CLOUD_REJECTED"`, `cloud_code:
"unexpected_response"`, el texto «ADEL POS Cloud respondió algo inesperado. Revisa la dirección en Configuración o
     contacta a soporte.», reutilizado 2 min (antes: `CLOUD_UNREACHABLE` y 10 s).
3. **Direcciones**: la dirección base normalizada ya no lleva el puerto normal (`https://cloud.sicrat.com:443` →
   `https://cloud.sicrat.com/api/v1`; `http://…:80` → sin puerto). Vale para `cloud/link`, `cloud/auto-*`, `address` de
   la consulta y `cloud_url` de las vinculaciones nuevas.
4. **`docs/nube/ENVIO.md`, la consulta compartida**: lo consultado se guarda por llave (dirección, licencia y par; hasta
   8, sin vencer para la comparación de `cloud/auto-link`); **una a la vez por host**; el `Retry-After` de la consulta y
   el `rate_limited` de la vinculación son **una espera del host** compartida (olvidar lo consultado no la quita); un 200
   ilegible cuenta como respuesta. Los dos oyentes de `OnLicenseAccepted`: primero la bandera de la consulta de fondo,
   después despertar al trabajo. `recoverLink` no audita (la regla de la N1: el trabajo escribe solo `app.cloud_*`); con
   R-6, que adopta sin pedir el aviso, a propósito.

### No comprobado

- Nada contra `cloud.sicrat.com`. Que la nube real vincule al destino nuevo (R-1) y que un 429 de `POST /links/auto` no
  cuente como vinculación rechazada: no se pudieron provocar contra la nube local (sus límites son 10 por hora y la
  corrida no los alcanza); se probaron con la nube simulada.
- La pantalla (R-9 es de la Fase C) contra las respuestas nuevas de `CLOUD_BUSY` y `unexpected_response`.

---

## Correcciones de la pantalla (agente de la Fase C, 13/12/2026)

#### Correcciones de la Fase D (D-1 y D-2, commit `f6d036dc`)

La Fase D las vio en sus capturas de Playwright (`$SP/defectos-d.md`). O-1 es de Go y no se tocó.

- **D-1. El doble punto después de la hora.** En `es-MX` la hora termina en «a.m.» o «p.m.», y se le agregaba otro
  punto: «… a las 11:42 p.m..». `endSentence` (en `cloud.ts`) cierra con punto solo si la frase no termina ya en «.».
  Se usa en «Pediste el cambio el …», «El administrador rechazó el cambio el …», «Podrás volver a revisar a las …» y
  «ADEL POS Cloud pidió esperar: …». Las palabras no cambian. `stageN3Cloud.test.tsx` comprueba que ninguna línea
  mostrada termine en «..», con una hora de la mañana (9:10 a.m.) y otra de la tarde (11:39 p.m.), y la regla de
  textos rechaza «..» en todos los estados.
- **D-2. El «Código de esta computadora» partido en dos renglones.** El `dl` lleva además `cloud-auto-server`: una sola
  columna a todo el ancho y el `dd` con `white-space: nowrap`. En pantallas de 480 px o menos se parte donde haga falta
  (`overflow-wrap: anywhere`), sin salirse. Solo con reglas, sin colores. Se midió con Playwright fuera del repositorio,
  sobre una página con el CSS compilado (`npm run build`) y el `dl` de la pantalla. En Chromium y en WebKit, a 1280 y
  1024 px queda en **1 renglón** (antes eran 2, con 272 px de ancho). A 375 y 320 px son 2 renglones, sin desbordar.
  No se midió en la pantalla completa de la aplicación: eso queda para la Fase D.

#### Corrección R-9 de la revisión independiente (commit `d2f21831`)

- **Qué pasaba.** Una terminal abría la pantalla durante el `Retry-After` que recibió otra. Go le daba la consulta
  guardada con `recheck_wait_seconds`, que es lo que falta (por ejemplo, 60 s), y `error.retry_after_seconds`, que es
  el `Retry-After` completo (por ejemplo, 300 s). `consult()` tomaba el mayor, así que «Volver a revisar» quedaba
  apagado 240 s más de lo que decía «Podrás volver a revisar a las …».
- **Corrección** (`CloudAutoLink.tsx`, `consult`). La espera es solo `recheck_wait_seconds`; si falta o no es un número
  positivo, es 0. Go ya incluye el `Retry-After` en ese valor, y la pantalla cuenta desde que llega la respuesta, sin
  comparar relojes. Un `CLOUD_BUSY` al **vincular** (429 de `cloud/auto-link`) sigue apagando los botones durante su
  `retry_after_seconds`, porque es del momento.
- **Prueba.** La del revisor (rama `etapa-n3-rev`, commit `5597b3c3`, «revisión N3 › R-9»), traída sin cambios con
  `git show 5597b3c3 -- desktop/src/pages/stageN3Cloud.test.tsx | git apply -3`. Sin la corrección falla (1 fallo, se
  restauró el archivo y se volvió a correr); con ella pasa.
- **Resultados.**
  - `npm test`: 119 archivos y 1196 pruebas, todas pasan.
  - `npx tsc --noEmit`: salida 0. `npm run build`: correcto.
  - `./scripts/dev.sh format-check`: salida 0.

### Unión de todo (coordinador, 13/12/2026)

Árbol `$SP/wt-merge`, rama `etapa-n3-merge`, desde `etapa-n3` `a23e4de1`: `etapa-n3-ab` `5b2bf79c`, `etapa-n3-c`
`d2f21831` y `etapa-n3-d` `6258f1c7` (`26e08f98`), sin conflictos (`git merge-tree` antes de cada una). R-8: se acepta
que `recoverLink` no audite (la regla de la N1: el trabajo del envío solo escribe `app.cloud_*`); queda en
`docs/nube/ENVIO.md`. La segunda revisión de las correcciones corre en `$SP/wt-rev2` (rama `etapa-n3-rev2`, desde
`26e08f98`).

---

## Segunda revisión: las correcciones (13/12/2026)

Árbol `$SP/wt-rev2`, rama `etapa-n3-rev2` (= `etapa-n3-merge` `26e08f98`: Go `5b2bf79c`, pantalla `f6d036dc` y
`d2f21831`, y la Fase D). Mismo alcance (§0) y mismo criterio. Leí el diff de `5b2bf79c` completo, `d2f21831`, el
cambio de pantalla de `f6d036dc` (solo textos y estilo: no toca la vinculación ni la consulta),
`$SP/doc-correcciones-go.md` y las decisiones de `$SP/briefs/correcciones-go.md`. Commit de esta revisión (solo
pruebas): `895247f3` (`backend/internal/cloudsync/review_n3_second_test.go`). La nube local no se tocó (Fase E).

### Las pruebas de la primera revisión no se debilitaron

`git diff 29b164fd 26e08f98` de los tres archivos de Go: `review_n3_cloudsign_test.go` y `review_n3_notice_test.go`
sin cambios; en `review_n3_test.go`, R-1, R-2 y R-7 sin cambios, y R-3 y R-4 adaptadas a las decisiones **y más
estrictas**: R-3 ahora exige además que la otra terminal reciba la espera (590 s) sin que la consulta llegue a la nube y
que al terminar la espera la consulta y el botón vuelvan a funcionar; R-4 exige `unexpected_response` no reintentable y
sigue exigiendo una sola consulta en un minuto y la reutilización de 120 s. R-9 (Vitest) quedó tal cual. **Mutaciones**
(cada corrección quitada a mano con `$SP/rev2-scripts/mutar.sh`, que revierte con `git checkout`): sin la comparación
del 200 fallan `TestRevisionN3R1…` y `TestAutoLinkRefusesAnotherDestinationFromTheCloud`; sin el turno de vinculación
en `AutoLink`, `TestRevisionN3R7…`; sin mirar la espera en `AutoLink`, `TestRevisionN3R3…`; sin convertir el 200
ilegible, `TestRevisionN3R4…`; sin quitar `:443`, `TestNormalizeBaseURL`; con «1» en las versiones con destino,
`TestRevisionN3R5…`. Las seis, detectadas.

### Lo que cierra cada hallazgo

| #   | Estado                             | Cómo quedó (código leído y prueba)                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
| --- | ---------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| R-1 | **Cerrado**                        | `AutoLink` (`autolink.go` 819–831): después del 200 compara cuenta y sucursal con las aceptadas; si no coinciden, no escribe el archivo, no toma el turno ni llama a `adoptLink`, cierra en la nube (`closeUnacceptedLink`, `POST /unlink` firmado con 20 s propios y `WithoutCancel`, también si la petición ya se canceló) y responde 409 `CLOUD_AUTO_TARGET_CHANGED` (`target`), auditado con los dos destinos, `link_id` y `cloud_closed`. Sin vigencia de la consulta (decisión). Ver R-11 |
| R-2 | **Cerrado**                        | `NormalizeBaseURL` quita `:443`/`:80` (el host firmado no cambia: `HostFromBaseURL` ya lo quitaba); lo consultado por llave (hasta 8); un vuelo por host; el `Retry-After` como espera del host que olvidar no quita. Una dirección guardada con `:443` se vuelve a normalizar en el cliente y firma igual. Ver R-10                                                                                                                                                                            |
| R-3 | **Cerrado**                        | Un `rate_limited` de `POST /links/auto` o de su desafío guarda la espera del host y ya no olvida lo consultado; durante la espera `AutoLink` responde 429 `CLOUD_BUSY` con lo que falta y la consulta un `failed`/`CLOUD_BUSY` con lo que falta, sin llamar a la nube, desde cualquier terminal; la consulta de fondo no la da por respondida (no guarda nada y no llama). `cloud/link` no la mira (decisión). Ver R-12                                                                         |
| R-4 | **Cerrado**                        | Un 200 ilegible (de la salud, el desafío o la consulta) es `unexpected_response`: 2 min, respondido, `CLOUD_REJECTED` sin «Volver a revisar»                                                                                                                                                                                                                                                                                                                                                    |
| R-5 | **Cerrado**                        | `cloud/auto-link` exige `notice_version` en `cloudTargetNoticeVersions` (hoy «2») antes de mirar nada; «1» y «3» → `CLOUD_NOTICE_REQUIRED` sin tocar la nube (también por la ruta en `TestCloudAutoLinkRoutes`). `cloud/link` sigue aceptando «1»                                                                                                                                                                                                                                               |
| R-6 | Documentación pendiente            | Decisión: solo documentación, la agrega el coordinador al unir. En `26e08f98`, `docs/nube/ENVIO.md` todavía no lo dice (tampoco las demás correcciones: lista en `$SP/doc-correcciones-go.md`)                                                                                                                                                                                                                                                                                                  |
| R-7 | **Cerrado**                        | `linking`, un canal de uno, en `Link`, `AutoLink`, `Unlink` y `UnlinkElsewhere`, siempre **antes** del turno del ciclo y nunca con él; ninguna ruta del ciclo, de `Status`, de la consulta ni de las ventas lo toma (`grep acquireLinking`). Ver abajo                                                                                                                                                                                                                                          |
| R-8 | **Cerrado** (con la nota aceptada) | `LocalSaveError` lleva la vinculación; las dos rutas auditan `local_saved: false`, `link_id` y los nombres. `recoverLink` no audita (regla de la N1: el envío solo escribe `app.cloud_*`; aceptado por el coordinador)                                                                                                                                                                                                                                                                          |
| R-9 | **Cerrado**                        | `consult()` usa solo `recheck_wait_seconds`; Go devuelve lo que falta también en la espera del host. Mi prueba pasa sin cambios                                                                                                                                                                                                                                                                                                                                                                 |

**R-7, lo que preguntaste.** El turno de las vinculaciones no puede bloquear el ciclo ni una venta: el ciclo solo toma
`turn` (nunca `linking`) y las ventas no llaman a `cloudsync` (solo `administration/cloud.go` usa el servicio, y el motor arma la salida en el ciclo). Orden de
toma siempre `linking` → `turn` (en `completeLink` y `Unlink`); nadie toma `turn` → `linking`, así que no hay espera
cruzada. **No queda tomado si la red se cuelga**: cada petición tiene su plazo de 75 s y la ruta 150 s; lo que sigue
con `WithoutCancel` también tiene plazo (el cierre de R-1, 20 s; la parte local de `completeLink`, hasta 3 min
esperando el turno), y se suelta con `defer`. Peor caso de retención: unos 150 s de red + 20 s del cierre o + 180 s de
la parte local. Prueba nueva, pasa: `TestRevisionN3R7LinkingTurnIsReleasedAndNeverBlocksTheCycle` (la nube cuelga
`POST /links/auto` un minuto: con el turno tomado, un ciclo termina en menos de 1 s; la vinculación termina con el
plazo de su petición sin vincular y suelta el turno; otra lo toma enseguida). Lo que sí cambia: otra operación de
vinculación que llega mientras tanto espera con su contexto y, si se le acaba, responde `CLOUD_UNREACHABLE` («tardó
demasiado»), no «hay otra operación en curso»; es raro (dos personas a la vez) y no satura.

**R-1, lo que preguntaste.** No puede vincular: el cierre solo llama a `POST /unlink` (motivo `by_installation`) con el
par de esta instalación, que en la nube tiene a lo más una vinculación activa (la recién hecha); nunca se escribe el
archivo de la vinculación, así que `recoverLink` tampoco puede adoptarla después; con la vinculación local cerrada por
la nube («volver a conectar»), lo local no cambia. Si la petición se cancela después del 200, el cierre corre igual
(20 s propios). Mientras dura el cierre, otra terminal puede consultar y ver `already_linked` con el destino nuevo; si
esa persona presiona «Recuperar la conexión», acepta el aviso **con ese destino**, espera el turno de vinculación y
vincula a lo que aceptó: correcto. Lo que puede quedar «a medias» está en R-11.

### Hallazgos nuevos

| #    | Gravedad | En corto                                                                                                                                                                                                                                                                                                             |
| ---- | -------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| R-10 | aviso    | Olvidar lo consultado con una consulta en curso deja empezar otra contra la misma nube: «una a la vez por host» se rompe por una consulta                                                                                                                                                                            |
| R-11 | aviso    | La comparación de R-1 es por nombres: un cambio de nombre entre la consulta y el botón cierra en la nube una vinculación **conservada** (`recover`) o deja la sucursal sin computadora después de un reemplazo aprobado (`ready_replacing`); y si el cierre falla, la nube queda vinculada a otro destino sin enviar |
| R-12 | aviso    | Durante una espera del host que vino de un `Retry-After` que no es `rate_limited` (un 503 `unavailable`), la vinculación responde 503 `CLOUD_UNAVAILABLE`, no 429 `CLOUD_BUSY`, y la pantalla no apaga el botón                                                                                                      |

#### R-10 (aviso): olvidar con una consulta en curso permite dos a la vez por host

- **Escenario.** La terminal A presiona «Volver a revisar» y la nube tarda. Mientras, en la terminal B la nube responde
  a una vinculación (aquí, una clave rechazada; también `AutoLink` con respuesta, desconectar o desconectar en otra
  sucursal) y Go olvida lo consultado. La terminal C abre la pantalla: empieza otra consulta contra la misma nube
  mientras la de A sigue en curso. Prueba `TestRevisionN3R10ForgetDuringAFlightAllowsTwoChecksPerHost` (falla con
  `26e08f98`): «olvidar lo consultado dejó 2 consultas a la vez contra la misma nube; se esperaba una».
- **Dónde.** `autolink.go` `forgetAutoCheck` (313–320) vacía `flights`, y `sharedAutoCheck` (543–558) solo espera un
  vuelo que esté en el mapa. Ya pasaba antes de las correcciones (se vaciaba `flight`); se anota porque la corrección de
  R-2 promete «una a la vez por host». Una consulta de más por cada olvido; los olvidos ya son peticiones de una persona.
- **Corrección propuesta.** En `forgetAutoCheck`, subir `generation` y vaciar `answers`, pero **no** quitar los vuelos;
  en `sharedAutoCheck`, tratar un vuelo de otra generación como el de otra llave (esperar a que termine y volver a ver).
  Así la respuesta vieja no se guarda (ya lo impide la generación) y la nueva consulta sale cuando termina la anterior.

#### R-11 (aviso): los costos de comparar por nombres (R-1)

- El contrato no da un identificador de la sucursal en la consulta ni en el 200 (solo `account_name` y
  `branch_name`), así que la comparación de R-1 no distingue un cambio de destino de un **cambio de nombre**. Con un
  cambio de nombre entre la consulta y el botón:
  - con `recover` (`already_linked`), la nube **conservó** la vinculación con su época y sus secuencias (5 bis.5) y Go
    la cierra; al volver a conectar es una vinculación nueva y, si la nube ya tenía esa época, otra época con la carga
    inicial completa (contrato 5.7). Seguro, pero costoso;
  - con `ready_replacing` (reemplazo aprobado), la nube **ya cerró** la vinculación de la otra computadora (`replaced`,
    5 bis.7) antes de que Go cierre la suya: la sucursal queda sin computadora conectada hasta el siguiente botón (la
    consulta dirá `ready`), y la otra computadora ya recibió `installation_unlinked`.
- Si el cierre falla, la nube queda con este par vinculado al otro destino sin que se envíe nada (decisión del
  coordinador: la consulta siguiente dice `already_linked` con el destino real y recuperarla pide el aviso de ese
  destino; probado en `TestAutoLinkRefusesAnotherDestinationFromTheCloud`). Mientras tanto, el panel muestra esa
  sucursal conectada a esta computadora, y otra computadora de esa sucursal recibiría `replacement_pending_approval`.
- Dos cuentas o sucursales **con el mismo nombre** no se distinguen (la comparación pasa).
- **Propuesta.** Sin cambio de código (no hay identificador en el contrato). Documentarlo en `docs/nube/ENVIO.md` junto
  a R-1 y, si se quiere, pedir a la nube un identificador de la sucursal en `link` para una 1.x (17.1 permite campos
  nuevos). Con cambios de nombre poco frecuentes, el costo es aceptable.
- No comprobado: la nube simulada no puede cambiar el nombre de una sucursal conservando su identidad (cambiarla con
  `SetAutoBranch` crea otra), así que estos dos casos salen del contrato, no de una prueba.

#### R-12 (aviso): la espera del host que no vino de `rate_limited`

- **Escenario.** La consulta recibe 503 `unavailable` con `Retry-After: 300`. `failedAuto` guarda la espera del host con
  ese error. Una terminal con la pantalla vieja (todavía «Aceptar y conectar») presiona: `busyError` copia el error
  `unavailable` y la ruta responde **503 `CLOUD_UNAVAILABLE`** (`retry_after_seconds` con lo que falta), sin llamar a la
  nube. La pantalla trata `CLOUD_UNAVAILABLE` como un error común (`linkFailed`, caso por omisión): el botón sigue
  encendido y cada pulsación vuelve a Go (que vuelve a negarse sin llamar a la nube: **no satura**). Comprobado con una
  prueba temporal que no se guardó: «vincular durante la espera: code=unavailable retryable=true retry=5m0s nube=0».
- **Por qué se anota.** `$SP/doc-correcciones-go.md` (lista para `docs/API_V1.md`) dice «429 `CLOUD_BUSY` … mientras dure
  la espera del host (… o un `Retry-After` de la consulta)»: para un 503 no es así.
- **Corrección propuesta.** O la documentación dice «`CLOUD_BUSY` o `CLOUD_UNAVAILABLE`, con `retry_after_seconds`», o
  `busyError` responde siempre `rate_limited` (es una espera de Go, no una respuesta nueva de la nube) para que la
  pantalla apague los botones lo que falta.

### Los tres temas, otra vez

- **La firma:** ninguna corrección la toca. El cierre de R-1 es un `POST /unlink` firmado con el mensaje `REQ` de
  siempre; quitar `:443` de la dirección base no cambia el host firmado ni la ruta (`HostFromBaseURL` ya lo quitaba).
  El barrido `TestRevisionN3SignCloudOnlyTheFourShapes` y los vectores pasan.
- **Ningún camino vincula sin el aviso:** sigue habiendo una sola llamada a `POST /links/auto` (`client.AutoLink` ←
  `Service.AutoLink` ← `completeCloudAutoLink` ← `cloud/auto-link` con el aviso «2»). Lo nuevo (`closeUnacceptedLink`,
  `noteLinkBusy`, `linking`) no vincula. R-1 además impide vincular a un destino distinto del aceptado.
- **La consulta no satura:** la espera del host ahora cubre la consulta y la vinculación para todas las terminales (R-3),
  la reutilización no se salta con otra forma de la dirección (R-2), un 200 ilegible ya no se repite cada 10 s (R-4),
  y la consulta de fondo no llama durante la espera. Lo nuevo que llega a la nube: un `POST /unlink` (con su desafío)
  por cada 200 de otro destino (R-1), acotado por las vinculaciones. El peor caso por hora de la primera revisión queda
  igual o menor, salvo una consulta de más por olvido con R-10. La consulta de fondo puede retener el turno del ciclo
  hasta ≈ 120 s (antes ≈ 60 s) si espera la consulta de otra llave del mismo host (por ejemplo, una licencia aceptada
  durante una consulta de la pantalla): `completeLink` espera el turno hasta 3 min, así que no choca.

### Pruebas de la segunda revisión (resultados reales)

En `$SP/wt-rev2` con `source $SP/env.sh` (`TMPDIR=$SP/tmp-rev2`):

- `go test -race ./internal/cloudsync/ -run '…Auto…|TestRevisionN3|…'`: 18 PASS (las 8 de la Fase B, las 5 nuevas de
  las correcciones —`TestAutoLinkRefusesAnotherDestinationFromTheCloud`, `TestAutoCheckOneAtATimePerHost`,
  `TestTwoKeyLinksAtOnce`, `TestAutoLinkLocalSaveErrorCarriesTheCloudLink`, `TestLicenseAcceptedFlagBeforeWake`— y las
  5 de la revisión).
- `go test -race ./internal/cloudsync/... ./internal/licensing ./internal/httpapi ./cmd/ad-el-pos-server`: todo ok
  salvo `TestRevisionN3R10…`, que falla a propósito.
- `iso.sh $SP/wt-rev2 rev2 ./internal/administration -run 'TestCloudAutoLinkRoutes|TestRevisionN3|TestCloud'`:
  `TestCloudAutoLinkRoutes`, `TestCloudRoutes`, `TestCloudRoutesWithTheRealEngine`, `TestCloudRoutesWithoutTheEngine`,
  `TestCloudFaultForSignatureRefusals` y `TestRevisionN3R5…`: PASS.
- `go test ./internal/licensing -run 'TestRevisionN3|SignCloud'`, `./internal/cloudsync/client`,
  `./internal/cloudsync/contract`: ok.
- Mutaciones M1–M6 (arriba): las seis detectadas; el árbol quedó limpio.
- `TestRevisionN3R7LinkingTurnIsReleasedAndNeverBlocksTheCycle` (nueva, `-race`): PASS (2,1 s).
  `TestRevisionN3R10…` (nueva, `-race`): FAIL («2 consultas a la vez»).
- `npm test`: 119 archivos, 1196 pruebas, todas pasan (R-9 incluida).
- `gofmt -l` vacío en el archivo nuevo, `go vet ./internal/cloudsync/` sin avisos, `./scripts/dev.sh format-check` limpio.

### No comprobado (segunda revisión)

- Nada contra la nube local ni contra `cloud.sicrat.com` (la nube local la usa la Fase E). R-1 con la nube real
  (que el 200 traiga el destino nuevo y que `POST /unlink` lo cierre) y los dos casos de R-11 (cambio de nombre
  conservando la sucursal) salen del contrato, no de una prueba.
- La pantalla con las respuestas nuevas (`CLOUD_BUSY` de la espera del host, `unexpected_response`,
  `CLOUD_AUTO_TARGET_CHANGED` después de un 200) solo por lectura del código: `linkFailed` y `cloudAutoView` ya tratan
  esos códigos; no corrí Playwright.
- No corrí la integración completa con `-tags=integration` de todos los paquetes (la corrió el agente Go sobre
  `5b2bf79c`); solo `administration` con `iso.sh` y el resto sin la etiqueta.

### Decisiones del coordinador sobre la segunda revisión (13/12/2026)

- **R-10, se corrige en Go**: `forgetAutoCheck` no quita los vuelos en curso, y una consulta nueva espera al vuelo de
  la generación anterior del mismo host. Así siempre hay una a la vez por host.
- **R-11, solo documentación** (`docs/nube/ENVIO.md` y los riesgos de `CLAUDE.md`). La comparación del destino es por
  nombres, porque el contrato 1.1.0 no da un identificador de la sucursal. Se pedirá a la nube en una 1.x.
- **R-12, se corrige en Go**: durante cualquier espera del host, `cloud/auto-link` responde `429 CLOUD_BUSY` con lo
  que falta, y la consulta `failed` con `CLOUD_BUSY`, sea cual sea el origen de la espera. Así la pantalla apaga el
  botón y la documentación dice lo mismo.

---

## Segunda revisión: R-10 y R-12 (13/12/2026)

Commit **`2c7a07d4`** (sobre `5b2bf79c`). R-11 no lleva código (lo documenta la Fase D). La nube local no se usó.

- **R-10.** `forgetAutoCheck` sube la generación y vacía lo consultado, pero **ya no quita los vuelos en curso**; en
  `sharedAutoCheck`, un vuelo del mismo host de otra llave **o de otra generación** se espera y después se vuelve a ver
  (la respuesta de antes de olvidar no se guarda ni se entrega a la llamada nueva, que consulta otra vez). Una a la vez
  por host, siempre.
- **R-12.** Nuevo `cloudsync.HostBusyError` (lo que falta y el error con que la nube pidió esperar; `Unwrap` da ese
  error). `cloudFault` lo responde siempre como **429 `CLOUD_BUSY`** con `details.retry_after_seconds` (lo que falta) y
  `details.cloud_code` (el código original: `rate_limited`, `unavailable`…), con el texto de la nube. La consulta lo da
  como `failed` con `error.code: "CLOUD_BUSY"`. Vale para cualquier espera del host, venga de donde venga.
- **Pruebas** (reales): `TestRevisionN3R10ForgetDuringAFlightAllowsTwoChecksPerHost` y
  `TestRevisionN3R7LinkingTurnIsReleasedAndNeverBlocksTheCycle` (del commit `895247f3` del revisor, sin cambios) pasan;
  nuevas `TestAutoCheckAfterForgetWaitsAndAsksAgain` (con la consulta de antes de olvidar en curso no empieza otra, y al
  terminar se consulta otra vez: `branch_not_ready` y después `ready`, 2 consultas, 1 a la vez),
  `TestHostWaitFromAnUnavailableAnswer` (un 503 con `Retry-After` 300: 60 s después, vincular y consultar dan la espera
  con 240 s sin llamar a la nube; al terminar, `ready`) y `administration/TestCloudFaultForAHostBusyWait` (429
  `CLOUD_BUSY` con `rate_limited`, `unavailable` e `internal_error`; un 503 sin espera sigue `CLOUD_UNAVAILABLE`).
  **Mutaciones** (revertidas): sin mirar la generación, falla `TestAutoCheckAfterForgetWaitsAndAsksAgain` (entrega la
  respuesta vieja); vaciando los vuelos al olvidar, fallan esa y la R-10 del revisor. `gofmt`, `vet`, Windows y
  `format-check` OK. Integración (`cloudsync/...`, `administration`, `cmd`; `-race -tags=integration`, 00:46–00:55, sobre `2c7a07d4`):
  **ninguna falla**: `cloudsync` 66 PASS, `client` 11, `contract` 29, `engine` 19 y 1 SKIP (el de siempre), `records` 5,
  `administration` 52 y `cmd/ad-el-pos-server` 13.
- **Para la documentación** (además de la lista de arriba): durante **cualquier** espera del host, `POST cloud/auto-link`
  → 429 `CLOUD_BUSY` (`retry_after_seconds` = lo que falta, `cloud_code` = el código con que la nube pidió esperar) y
  `POST cloud/auto-check` → `failed` con `error.code: "CLOUD_BUSY"`; lo que dice el punto 1 de la lista ya es exacto.
  En `ENVIO.md`: olvidar lo consultado no corta una consulta en curso; la siguiente la espera.

### Documentación de las correcciones (13/12/2026)

Encargo corto del coordinador sobre `etapa-n3-merge` `26e08f98` (Go `5b2bf79c`, pantalla `f6d036dc` y `d2f21831`), con
los agregados de la segunda revisión (R-11 y R-12). Commit **`03c6916b`** (solo documentación; ningún archivo de
código). Lo dicho sale del código de ese árbol (`cloudsync/autolink.go`, `service.go`, `operations.go`,
`client/address.go` y `errors.go`, `administration/cloud.go`) y de `$SP/doc-correcciones-go.md`.

- **`docs/API_V1.md`**: `cloud/auto-link` exige `notice_version` «2» (una versión con destino; «1» u otra bien formada →
  400 `CLOUD_NOTICE_REQUIRED`), y `cloud/link` sigue aceptando «1» (escritorio 0.21.0); una vinculación a la vez (R-7);
  la espera del host (el `Retry-After` de la consulta y el `rate_limited` de la vinculación): la consulta responde
  `failed` con `CLOUD_BUSY` y la vinculación 429 `CLOUD_BUSY`, con lo que falta y sin llamar a la nube, **sea cual sea el
  origen de la espera** (decisión R-12); el 409 `CLOUD_AUTO_TARGET_CHANGED` `target` después del 200 con el cierre en la
  nube (R-1); `unexpected_response` (R-4); la auditoría de R-1 y de `CLOUD_LOCAL_SAVE_FAILED` (R-8, también en
  `cloud/link`); las direcciones sin el puerto normal (R-2, también en `cloud_url`); lo consultado por llave y una a la
  vez por host.
- **`docs/nube/ENVIO.md`**: lo mismo en §15 (por llave, una a la vez por host, la espera del host, `unexpected_response`,
  la comparación del destino con su **limitación conocida** de comparar por nombres, R-11), el orden de los oyentes en
  §8 y §15 (primero la bandera, después despertar; O-1), la dirección sin el puerto normal en §9, las vinculaciones de
  una en una y la auditoría de R-8 en §10, las pruebas de la revisión en §15 y **R-6** en §9: `recoverLink` recupera sin
  aviso una vinculación ya aceptada, nunca llama a `POST /links/auto` y no audita (la regla de la N1: el trabajo del
  envío solo escribe `app.cloud_*`; queda `cloud_link_recovered` en la bitácora).
- **`docs/REPORTES_EN_LINEA.md`**: en §3.1, que solo se conecta al destino aceptado y el texto «Lo que dice ADEL POS
  Cloud cambió. Revisa otra vez antes de conectar.» (R-1 cambió lo que ve el dueño); en §3.3, la fila de «ADEL POS Cloud
  respondió algo inesperado…» (R-4). D-1 y R-9 no cambiaron ningún texto de la guía (cita las frases con fecha sin la
  fecha, y «Volver a revisar» sigue diciendo «Podrás volver a revisar a las …»).
- **`CLAUDE.md`**: las dos reglas permanentes de la N3 (la versión «2» y el destino aceptado; la espera del host y las
  vinculaciones de una en una) y la limitación R-11 en §19, en un renglón.
- `./scripts/dev.sh format` (sin cambios de más) y `format-check`: salida 0; `sync-metadata --check`: coherentes; md5 de
  `docs/etapas/*.md` antes y después: iguales.
- **No comprobado**: R-12 está documentado según la decisión del coordinador; en `26e08f98` una espera que vino de un
  `503 unavailable` todavía hace responder a la vinculación 503 `CLOUD_UNAVAILABLE` (`busyError` copia el error); el
  cambio de Go que estaba en curso lo alinea con la documentación. R-10 (un olvido con una consulta en curso deja empezar
  otra contra el mismo host) no se documentó: no lo pidió el encargo.

### Unión final antes de la Fase E (coordinador, 13/12/2026)

`etapa-n3-merge` = `etapa-n3-ab` `2c7a07d4` (R-10, R-12) + la documentación de la Fase D `03c6916b` + una frase de R-10
en `docs/nube/ENVIO.md` (`4363b97e`). Comprobación rápida sobre ese árbol: `go build`, `go vet` y la compilación de
Windows bien; `tsc` bien; Vitest **1196 de 1196** (119 archivos); `sync-metadata --check` coherente; `format-check`
bien. La regresión completa es de la Fase F.

**La Fase E, Parte 2 (con el propietario), queda para más tarde** por decisión del propietario (13/12/2026, 01:15).

## Fase E · Prueba contra `cloud.sicrat.com` con el propietario (13/12/2026)

Lo hizo el agente de la Fase E, **sin commits**: las herramientas, las instancias, los guiones y los registros viven
fuera del repositorio. El propietario autorizó `https://cloud.sicrat.com` (ya en la 1.1.0) y `licensing.sicrat.com`
(entorno `test`) solo para esta fase (especificación §0 y §6), con dos instancias de desarrollo separadas del servicio
instalado. Horas en UTC (Monterrey = UTC−6).

### Reglas de la fase (cumplidas)

- **Los códigos de licencia** solo los leyó `g.py` (y `scan.py`, para buscarlos) dentro de su proceso: nunca se abrieron,
  imprimieron, copiaron ni escribieron. `g.py` solo acepta la línea `n2` del archivo de códigos (`ALLOWED = {"n2"}`) y
  solo en las instancias del modo real con el marcador `$SP/e-parte2-autorizada` (lo creó el coordinador después de P0
  y se borró al terminar). En el panel de licencias esa licencia se llama **«La fondita»**.
- La conexión automática no usa clave `CLD-…`: no hubo ninguna en esta fase.
- **Nunca se tocó** la instalación real (55432, 8181, 8443, el servicio, `/Library/Application Support/AD-EL POS`,
  `.local/`, el Keychain), el clúster 55710 ni la sucursal «Centro». No se lanzaron subagentes.
- **Solo datos sintéticos**: bases nuevas `adel_pos_test_n3a_*`/`n3b_*` del clúster aislado 55499.
- Contra la nube real **no** se pusieron `ADEL_TEST_CLOUD_ADDRESS` ni `ADEL_TEST_CLOUD_AUTO_REUSE` (los 2 min de verdad);
  solo `ADEL_LICENSE_ALLOW_REMOTE=1`, `ADEL_CLOUD_ALLOW_REMOTE=1` y `ADEL_TEST_CLOUD_INTERVAL=5s`.

### Parte 1 · Preparación y ensayo local (13/12, 00:10–00:45 de Monterrey)

- **Herramientas** en `~/.adel-pos-dev/instancias-n3/herramientas/`, copiadas de las de la N2 y adaptadas:
  `levantar.sh` (`compilar <árbol> <etiqueta>`; `simulador …`; `[--ensayo] --instancia a|b
nueva|up|reiniciar|arrancar|detener|down|estado|respaldar|restaurar`; A en 8411/8412 y B en 8421/8422; el modo de
  ensayo en `instancias-n3/ensayo/{a,b}` con el simulador de `license-test` y la nube local; el modo real en
  `instancias-n3/{a,b}`, identidades nuevas, solo con el marcador), `g.py` (con `transfer`, `auto-status`,
  `auto-check`, `unlink` y las órdenes del ensayo), `datos.py` (`venta` nueva; sin el vigilante), `scan.py` y
  `resumen.py`. La pantalla: `$SP/e-scripts/pw/fase-e.spec.ts` (un paso por prueba: `[aviso]`, `[conectar]`,
  `[desconectar]`, `[recuperar]`, `[revisar]`, `[pedir-cambio]`, `[estado]`), `pantalla.sh` y `preview.sh`.
- **Ensayo completo** (pasos 1 a 7 con las paradas simuladas por `nube.sh`) contra la nube local 1.1.0 y el simulador
  de licencias, con el árbol `$SP/wt-d` (`6258f1c7`): 17 de 17 pasos de pantalla, 8 min 40 s. Corrigió tres cosas de las
  herramientas y mostró D-1 y D-2 en ese árbol (ya corregidos en el final). La nube local quedó vacía y detenida y las
  bases del ensayo se borraron. Detalle en `$SP/e-listo.md`.
- **Punto 4** (confirmado después en el árbol final): en `test_mode` con `ADEL_CLOUD_ALLOW_REMOTE=1` y la dirección
  real, la consulta de fondo **sí corre** (`backgroundAutoCheck`, `autolink.go:950`; dirección `https://cloud.sicrat.com`
  de la compilación de desarrollo; con `AllowRemote` el cliente no la prohíbe fuera de `go test`), y O-1 ya está
  corregido (`service.go:215`: `noteLicenseAccepted` se registra antes que `Wake`).

### Parte 2 · Instancias y binario

- **Árbol**: `$SP/wt-merge`, rama `etapa-n3-merge`, commit **`61eb976a2b558a1f592527de780dc4fab7b1009e`** (todas las
  correcciones: R-1 a R-12, O-1, D-1, D-2 y R-9), sin cambios sin commit. Versión 0.21.0, esquema 35.
- **Binario** de desarrollo (sin etiquetas, `go build -trimpath`, entorno de `$SP/env.sh`):
  `$SP/e-bin/real/ad-el-pos-server`, SHA-256 `13215bdc8e9ab798340444b0919b8f2279f40d6c1e4b4031817d1bb80d170182`.
- **Instancia A**: `~/.adel-pos-dev/instancias-n3/a` (0700), identidad nueva **`43f9a66f-a905-4d0c-9669-e419743a8917`**,
  127.0.0.1:8411/8412, `test_mode`, `license_server_url https://licensing.sicrat.com`; bases
  `adel_pos_test_n3a_4d791700ec` (la primera) y `adel_pos_test_n3a_760b004b59` (la del respaldo restaurado).
- **Instancia B**: `~/.adel-pos-dev/instancias-n3/b`, identidad nueva **`6e38d176-50b6-4444-b31e-2d9cc2392822`**,
  127.0.0.1:8421/8422; base `adel_pos_test_n3b_c506347a48`.
- **La pantalla**: el escritorio del mismo árbol (`vite build` en `$SP/e-dist`, `vite preview` en 127.0.0.1:1441),
  Playwright Chromium 1280 px, tema claro, el campo de la clave siempre tapado; la terminal «Pantalla Fase E» de cada
  instancia.

### Parte 2 · La lista, paso a paso (resultados reales)

| Hora        | Paso   | Lo que se hizo                                                                                                 | Resultado                                                                                                                                                                                                                                                                                                                                                                               |
| ----------- | ------ | -------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| —           | P0     | El propietario revisó los dos paneles                                                                          | La sucursal «Pruebas» con la licencia `8851c61d-…`, «Conexión automática» encendida, sin computadora ni solicitudes, cuenta y sucursal activas. La licencia es «La fondita» (suscripción mensual, Plan elemental, «ADEL POS Cloud», vigente hasta el 11/01/2027 15:38:42Z, sin computadora activa). Se puede transferir (por autoservicio, una vez, hasta que la anterior confirme)     |
| 14:37:36    | P0     | `POST https://cloud.sicrat.com/api/v1/links/auto/check` con `{}` (`curl`)                                      | **400 `invalid_request`** (`details.field: server_id`): la nube ya es 1.1.0. `GET /api/health`: `{status: ok, environment: test}`                                                                                                                                                                                                                                                       |
| 14:38:06    | 1      | `g.py a activate n2`                                                                                           | **200**, `active`, **revisión 4**, `license_id` **`8851c61d-36a0-4cce-8af5-e5b642671062`**, `activation_id` `29b498f7-…`, **`features {cloud: true}`**, `cloud` addon activo hasta el 11/01/2027 15:38:42Z (tolerancia 5 días). Se cumple la condición para seguir (N3-D22 confirmada)                                                                                                  |
| 14:38:06.9  | 1      | La consulta de fondo (sola, 0,3 s después de `license_accepted`)                                               | `cloud_auto_check_background {state: ready}`; `GET cloud/auto-check`: `notice` con la licencia y la revisión 4, destino «AD-EL POS desarrollo — Pruebas», `replaces_installation: false`. Pantalla `[aviso]`: «Tu sucursal ya puede conectarse a Reportes en línea» y, al abrirla, «Lista para conectar» con el aviso v2 con destino                                                    |
| 14:38:43    | 2      | `datos.py a historial` (1931 renglones del historial anterior sintético) y `dia-grande 300`                    | 4207 registros de los tipos del contrato                                                                                                                                                                                                                                                                                                                                                |
| 14:39:13    | 2      | `levantar.sh --instancia a respaldar antes-de-vincular`                                                        | 2,2 MB (SHA-256 `29dd3353…`)                                                                                                                                                                                                                                                                                                                                                            |
| 14:39:19    | 2      | «Aceptar y conectar» (`[conectar]`)                                                                            | Vinculada (link `9668f5e9-…`); auditoría `cloud.linked` (`method auto`, `intent connect`, `notice_version 2`); lotes `live` 1–2 y `history` 1 (4207 registros, `applied` 4207, `quarantined` 0); **historial 4206/4206** y **`checkpoint.result: match`** (14:39:21); `up_to_date`                                                                                                      |
| 14:39:41    | 3a     | `levantar.sh --instancia a restaurar …/antes-de-vincular.dump` (detiene, aparta `cloud-link.json`, base nueva) | Arranca sin vinculación y sin consulta guardada (el aviso de la pantalla principal vuelve a salir: la base restaurada guarda el `ready` de antes de vincular)                                                                                                                                                                                                                           |
| 14:39:53–55 | 3a     | `[recuperar]`                                                                                                  | La consulta: **`already_linked`**; «Recuperar la conexión»: el mismo link `9668f5e9-…`, auditoría `intent recover`, época nueva `a0a7af42-…`, historial 2276/2276 (las `legacy_*` no viajan otra vez: la nube ya tiene ese lote), **`match`**                                                                                                                                           |
| 14:40:12–20 | 3b     | `[desconectar] ready` y `[conectar]`                                                                           | «Desconectar» (la nube cerró la vinculación) → la consulta dice **`ready`** (guía 1 bis.6) → «Aceptar y conectar» (link `8f7fd1de-…`), `match`                                                                                                                                                                                                                                          |
| —           | P1     | El propietario apagó «Conexión automática»                                                                     |                                                                                                                                                                                                                                                                                                                                                                                         |
| 14:44:20    | 4      | `[desconectar] auto_link_disabled`                                                                             | Desconectada; la consulta (olvidada al desconectar, sin espera): **`auto_link_disabled`**: «Esta sucursal no admite la conexión automática. Pide una clave de conexión.», sin botones de la conexión automática y con el formulario de la clave                                                                                                                                         |
| —           | P1-bis | El propietario la volvió a encender                                                                            |                                                                                                                                                                                                                                                                                                                                                                                         |
| 14:46:23    | 4      | `[revisar] ready`                                                                                              | La pantalla se reabrió cada 10 s y dijo `auto_link_disabled` mientras Go reutilizaba la respuesta; a los 2 min 3 s de la anterior, una consulta nueva: **`ready`**                                                                                                                                                                                                                      |
| 14:46:36    | 4      | `[conectar]`                                                                                                   | Vinculada (link `6adda557-…`), `match`                                                                                                                                                                                                                                                                                                                                                  |
| 14:47:00    | 5      | `g.py b activate n2`                                                                                           | **409 `LICENSE_ACTIVATION_LIMIT`** (`details.transfer_available: true`)                                                                                                                                                                                                                                                                                                                 |
| 14:47:17    | 5      | `g.py b transfer n2` (**usa la transferencia**, autorizada por la §6 y confirmada por el propietario)          | **200**, revisión 6, `activation_id` `dc4447fc-…`, `cloud` activo. Consulta de fondo de B 0,2 s después: **`replacement_available`** (destino con `replaces_installation: true`; sin aviso de la pantalla principal)                                                                                                                                                                    |
| 14:47:25    | 5      | `datos.py b terminal-pantalla`, `dia-grande 50`                                                                |                                                                                                                                                                                                                                                                                                                                                                                         |
| 14:47:33    | 5      | `[pedir-cambio]`                                                                                               | **409 `replacement_pending_approval`**; auditoría `cloud.replacement_requested` (`method auto`, `intent replace`, `notice_version 2`, `server_id` de B); «Pedir el cambio» apagado; «Volver a revisar» → **`replacement_pending`**: «Pediste el cambio el 13 de diciembre de 2026 a las 8:47 a.m.» y el «Código de esta computadora» en un renglón                                      |
| —           | P2     | El propietario rechazó la solicitud de `6e38d176-…`                                                            |                                                                                                                                                                                                                                                                                                                                                                                         |
| 14:52:56    | 5      | `[revisar] replacement_rejected`                                                                               | «El administrador rechazó el cambio el 13 de diciembre de 2026 a las 8:50 a.m.» con «Pedir el cambio» encendido                                                                                                                                                                                                                                                                         |
| 14:53:10    | 5      | `[pedir-cambio]` otra vez                                                                                      | 409 → `replacement_pending` («… a las 8:53 a.m.»)                                                                                                                                                                                                                                                                                                                                       |
| —           | P3     | El propietario aprobó la segunda solicitud                                                                     |                                                                                                                                                                                                                                                                                                                                                                                         |
| 14:55:13    | 5      | `[revisar] ready_replacing`                                                                                    | Esperó 18 s a que se encendiera «Volver a revisar»: «El administrador aprobó conectar esta computadora a AD-EL POS desarrollo — Pruebas en lugar de la que estaba conectada. Esa computadora dejará de enviar datos.»                                                                                                                                                                   |
| 14:55:26    | 5      | `[conectar]` en B                                                                                              | Vinculada (link `20239ef8-…`), auditoría `replaced_installation: true`, época `ab5f639c-…`, historial 430/430, `match`                                                                                                                                                                                                                                                                  |
| 14:55:44    | 5      | `datos.py a venta` en A                                                                                        | El lote de A: **403 `installation_unlinked`** (`reason: replaced`) → `cloud_sync_stopped`. Pantalla de A (`[estado]`): «Estaba conectado a AD-EL POS desarrollo — Pruebas», «El envío está detenido.», el aviso «Esta sucursal ya no está conectada a ADEL POS Cloud.»; su conexión automática dice `license_invalid` con «Buscar actualización» (su licencia, revisión 4, ya es vieja) |
| 14:56:16    | 6      | `[desconectar] ready` en B                                                                                     | La nube cerró la vinculación; la consulta: **`ready`**                                                                                                                                                                                                                                                                                                                                  |
| —           | P4     | El propietario suspendió la cuenta                                                                             |                                                                                                                                                                                                                                                                                                                                                                                         |
| 14:59:02    | 6      | `[revisar] account_suspended`                                                                                  | **`account_suspended`**: solo «Tu cuenta de ADEL POS Cloud está suspendida. Los datos se guardan en el restaurante y se enviarán cuando se reactive.», sin botones ni la clave (`link_code: false`)                                                                                                                                                                                     |
| —           | P4-bis | El propietario la reactivó                                                                                     |                                                                                                                                                                                                                                                                                                                                                                                         |
| 15:01:09    | 6      | `[revisar] ready`                                                                                              | **`ready`** (la reutilización ya había vencido)                                                                                                                                                                                                                                                                                                                                         |
| 15:01:20    | 7      | `g.py a refresh`                                                                                               | 200: **revisión 5, `revoked`/`transferred`** (el cierre de A). Es la consulta de la computadora anterior que, según el panel, confirma la transferencia por autoservicio. A no había consultado sola desde las 14:42:51 (antes de transferir)                                                                                                                                           |
| 15:01:31    | 7      | `g.py b deactivate`                                                                                            | 200: **revisión 7, `revoked`/`deactivated`**: «La fondita» liberada                                                                                                                                                                                                                                                                                                                     |
| 15:02       | 7      | `levantar.sh … detener` (A y B), `preview.sh detener`                                                          | Las dos instancias detenidas **con sus bases**; 8411, 8412, 8421, 8422 y 1441 libres                                                                                                                                                                                                                                                                                                    |

Además, B consultó sola la licencia a las 14:51:20 (`refresh`, revisión 6, `active`) y A a las 14:42:51 (`refresh`,
revisión 4). Las capturas de la pantalla confirman que D-1 y D-2 ya no aparecen.

### Panel de licencias, «La fondita», pestaña «Computadoras y transferencias», justo después de transferir (lo vio el propietario, por el coordinador)

- **Computadora activa**: B, `6e38d176-50b6-4444-b31e-2d9cc2392822`, activada el 13/12/2026 a las 08:47 de Monterrey,
  versión 0.21.0.
- **Transferencia por autoservicio**: recuadro amarillo «Transferencia por autoservicio pendiente de confirmar»: «Desde
  el 13/12/2026 · 08:47 America/Monterrey. Se confirma cuando la computadora anterior consulta o se desactiva, en línea o
  con una solicitud sin internet. Mientras tanto, otra transferencia por autoservicio recibe «Comunícate con soporte».»;
  origen `43f9a66f-…` (A), destino `6e38d176-…` (B); botón «Liberar el contador de autoservicio» (no se usó).
- **Historial de computadoras**:

| Computadora     | Estado        | Desde       | Hasta       | Versión |
| --------------- | ------------- | ----------- | ----------- | ------- |
| B `6e38d176-…`  | «Activa»      | 13/12 08:47 |             | 0.21.0  |
| A `43f9a66f-…`  | «Transferida» | 13/12 08:38 | 13/12 08:47 | 0.21.0  |
| N2 `8eab346f-…` | «Liberada»    | 11/12 09:38 | 11/12 10:06 | 0.20.0  |

- **La confirmación**: A consultó el servidor de licencias a las **15:01:20 UTC (09:01 de Monterrey)** con `g.py a
refresh` y recibió su cierre `transferred` (revisión 5). Según el texto del panel, eso confirma la transferencia. **No se
  comprobó en el panel** (se le pide al propietario en P5).

### Peticiones reales a la nube, contra los límites del contrato (16.2)

Contadas en las bitácoras de A y B (y la de P0), todas desde la misma dirección y entre las 14:37 y las 15:01 (24 min):

| Qué                                                       |                                                                                     Cuántas | Límite por dirección      |
| --------------------------------------------------------- | ------------------------------------------------------------------------------------------: | ------------------------- |
| `POST /links/auto/check` (la consulta)                    |                         **15**: 1 de P0 (`curl`), 6 de A (1 de fondo) y 8 de B (1 de fondo) | 60 por hora               |
| `POST /links/auto` (vincular sin clave)                   | **7**: 5 aceptadas (A: conectar, recuperar, conectar, conectar; B: conectar) y 2 rechazadas | 10 vinculaciones por hora |
| De ellas, rechazadas (`409 replacement_pending_approval`) |                                                                                       **2** | 5 por hora                |
| `POST /unlink`                                            |                                                                                3 (A 2, B 1) | —                         |
| Lotes (`POST` de lotes)                                   |               16: 15 aceptados (A 12, B 3) y 1 rechazado (`403 installation_unlinked` de A) | —                         |

No se contaron por separado las `GET /api/health` (una antes de cada consulta y cada vinculación) ni las `GET /status`
de la pantalla con la sucursal vinculada: la bitácora no las anota una por una. Ninguna respuesta `429` ni
`Retry-After` en toda la prueba. **Servidor de licencias**: 7 operaciones (A: `activate`, 2 `refresh`; B: `activate`
409, `transfer`, `refresh` automático, `deactivate`), cada una con su desafío; una sola transferencia.

### Lo que quedó (para que decida el propietario)

- **En la nube**, cuenta «AD-EL POS desarrollo», sucursal «Pruebas»: **sin computadora conectada** (B se desconectó; la
  vinculación de A la cerró la nube al aprobar el cambio), «Conexión automática» **encendida**, cuenta **activa**. Los
  datos sintéticos de la N2 (`8eab346f-…`), de A (`43f9a66f-…`, épocas `a3059d34-…` y `a0a7af42-…`) y de B
  (`6e38d176-…`, época `ab5f639c-…`). Las dos solicitudes de reemplazo de B: la rechazada y la aprobada (ya usada).
- **En el servidor de licencias**: «La fondita» liberada (revisión 7, `deactivated`), sin computadora activa; **1
  transferencia usada** (de A a B), confirmada por la consulta de A a las 15:01:20 (falta verlo en el panel).
- **En esta Mac**: A y B detenidas con sus bases (`adel_pos_test_n3a_4d791700ec`, `adel_pos_test_n3a_760b004b59`,
  `adel_pos_test_n3b_c506347a48`); se borran con `levantar.sh --instancia a down` y `b down` cuando lo diga el
  coordinador. Las identidades se quedan en `~/.adel-pos-dev/instancias-n3/{a,b}`; el respaldo sintético
  `a/respaldos/antes-de-vincular.dump` también.

### Capturas (`$SP/capturas-e/`, 40, Chromium, 1280 px, tema claro, el campo de la clave tapado)

A: `paso1-aviso-pantalla-principal`, `paso1-lista-para-conectar`; `paso2-antes-de-conectar`, `-conectada`,
`-subiendo-historial`, `-al-dia`; `paso3a-ya-vinculada`, `-conectada`, `-subiendo-historial`, `-al-dia`;
`paso3b-desconectar-confirmacion`, `-desconectada-ready`, `-antes-de-conectar`, `-conectada`, `-subiendo-historial`,
`-al-dia`; `paso4-desconectar-confirmacion`, `-desconectada-auto_link_disabled`, `-revisar-ready`,
`-antes-de-conectar`, `-conectada`, `-subiendo-historial`, `-al-dia`; `paso5-a-estado-license_invalid`. B:
`paso5-pedir-el-cambio-replacement_available`, `-cambio-pedido`, `-pediste-el-cambio`;
`paso5-rechazo-revisar-replacement_rejected`; `paso5-otra-vez-pedir-el-cambio-replacement_rejected`, `-cambio-pedido`,
`-pediste-el-cambio`; `paso5-aprobado-revisar-ready_replacing`; `paso5-antes-de-conectar`, `-conectada`,
`-subiendo-historial`, `-al-dia`; `paso6-desconectar-confirmacion`, `-desconectada-ready`;
`paso6-suspendida-revisar-account_suspended`; `paso6-reactivada-revisar-ready`. Cada nombre lleva antes `a-` o `b-`.

### Defectos

- **De la nube**: ninguno. Todo respondió como dice el contrato 1.1.0 (códigos, `message`, `replacement`, el destino, la
  revisión de la licencia).
- **De AD-EL POS**: ninguno.

### Decisiones

- **N3-E-D1. Dos modos fijos por carpeta y un marcador para el real.** Las carpetas del ensayo (`ensayo/{a,b}`) nunca
  hablan con un servidor real; las reales solo arrancan con `$SP/e-parte2-autorizada`, que creó el coordinador después
  de P0. Motivo: que ninguna orden de la Parte 1 pudiera llegar a los servidores reales por error.
- **N3-E-D2. El respaldo de A antes de vincular y la restauración en una base nueva** (P2 del coordinador). Motivo: es
  el caso real de «Recuperar la conexión» (la nube vinculada, la instalación no).
- **N3-E-D3. B con sus propios datos sintéticos**, no con el respaldo de A. Motivo: es lo que se ensayó; la otra opción
  daría menos alertas en la nube, pero no cambia lo que se prueba.
- **N3-E-D4. Que A dejó de enviar se mostró con una venta nueva.** Motivo: sin nada pendiente, el ciclo de A no habla con
  la nube; con la venta, el lote recibe `installation_unlinked` enseguida.
- **N3-E-D5. Las esperas de la reutilización se respetan reabriendo la pantalla cada 10 s** (los estados sin «Volver a
  revisar») o esperando a que se encienda el botón. Motivo: no rodear los 2 min; mientras Go reutiliza la respuesta no se
  llama a la nube.
- **N3-E-D6. `ADEL_TEST_CLOUD_INTERVAL=5s` también en la Parte 2.** Motivo: no es una de las dos variables prohibidas
  contra la nube real y acorta a 5 s la espera del ciclo (la consulta de fondo y el envío de la venta de A).

### Pruebas que corrí (resultados reales)

- Parte 1: el ensayo completo, 17 de 17 pasos de pantalla, contra la nube local y el simulador.
- Parte 2: 17 pasos de pantalla contra las instancias reales, **17 de 17** pasaron (`$SP/logs-e/pantalla-{a,b}-*.json`
  y `.txt`; bitácora UTC en `$SP/logs-e/parte2-bitacora.txt`; registros de las instancias en
  `$SP/logs-e/parte2-instancias/`).
- `scan.py` al terminar: carpetas de las instancias y de las herramientas, `$SP/logs-e`, `$SP/capturas-e`,
  `$SP/e-scripts`, este fragmento, `estado-e.md`, las paradas y las 3 bases: **ningún código** (4 buscados; sin clave
  CLD).

### No comprobado

- **Lo que tiene la nube por dentro** (registros, alertas, cuarentena): no hay acceso al panel desde aquí. Por el ensayo
  se esperan alertas `link_created` (4: A tres veces y B; recuperar no crea otra), `data_restored` (3a), `link_replacement_requested` (2),
  `replaced_installation_active` (A) y, al vincular A y B con otros datos, `records_missing_after_restore` y
  `legacy_batch_replaced`; lo confirma el propietario.
- **Que el servidor de licencias marcó la transferencia como confirmada**: se deduce de que A recibió su cierre
  `transferred` a las 15:01:20 y del texto del panel; lo confirma el propietario.
- El número exacto de `GET /api/health` y `GET /status` a la nube.
- La pantalla en WebKit (solo Chromium).

## Fase F · Regresión completa (13/12/2026)

Árbol `$SP/wt-f`, rama `etapa-n3-f`, commit **`f542fb01`** (`etapa-n3-merge` con todas las fases y las correcciones de
las dos revisiones, el avance de la Fase E y el commit de la versión: servidor **0.22.0**, esquema **35**). La regresión
corrió **una sola vez sobre ese commit exacto** y no cambió código, pruebas ni documentos: ningún commit propio, el árbol
quedó limpio (`git status` vacío al terminar). Registros en `$SP/logs-f/`; guiones en `$SP/f-scripts/`
(`s1-contratos.sh`, `s2-formato.sh`, `s3-go-unit.sh`, `s4-go-int.sh`, `s4-count-int.sh`, `s5-s6.sh`, `s7-pw.sh`,
`s8-e2e.sh` y `pw-resumen.py`). Integración con `$SP/iso.sh` y la etiqueta `f` (bases `adel_pos_test_f_*` en el clúster
aislado 55499); Playwright con el arnés `$SP/pw-iso.py --nube <motor> f` (Go compartido 8611, limpio 8612, sin activar
8613, simulador de licencias 8614, vista previa 8615, bases `adel_pos_test_n3d_*`, y la nube local 1.1.0 de
`$SP/nube-local`: API 8720, proxy 8721, panel 8722, clúster 55720); la prueba contra la nube local, Go en 8730, 8731
(«limpio») y 8732 («automatica»), licencias en 8739 (loopback sin nadie), bases `adel_pos_test_ff_*`.

### Qué se hizo

| Commit    | Archivos | Qué                                                                                                    |
| --------- | -------- | ------------------------------------------------------------------------------------------------------ |
| (ninguno) | —        | Solo se corrieron las suites sobre `f542fb01` y se registraron sus resultados (fuera del repositorio). |

El commit de la versión (`f542fb01`, «etapa N3 fase F: versión 0.22.0») lo dejó el coordinador: 8 archivos
(`config/product.json`, `metadata.json`, `desktop/src/generated/product.json`, `package.json`, `tauri.conf.json`,
`Cargo.toml`, `package-lock.json` y `Cargo.lock`), 9 líneas; `schema_version` 35. `sync-metadata.mjs --check` lo da por
coherente (abajo).

### Decisiones

- **N3-F-D1 · Ningún cambio, ni siquiera de pruebas.** El encargo lo prohíbe; no hubo fallas que pidieran otra cosa.
- **N3-F-D2 · La etiqueta `f` en los dos motores y los registros apartados por motor.** La orden del encargo usa la
  misma etiqueta (`pw-iso.py --nube <motor> f`) y `pw-iso.py` escribe `pw-f.json` y `pw-f-*.log`: `s7-pw.sh` los movió a
  `$SP/logs-f/pw-<motor>/` al terminar cada motor (con la salida, las condiciones y una copia de
  `.local/browser-artifacts/<motor>` del árbol), para que WebKit no pisara los de Chromium.
- **N3-F-D3 · El orden.** Contratos, formato, Go unitarias, el `.pkg` y el escritorio primero (09:09–09:14, ≈ 5 min, cada
  uno solo); después la integración **en paralelo** con Chromium (como la N2); el conteo de la integración (`go test
-list`, sin base, 71 s) entre Chromium y WebKit, para no cargar a WebKit; WebKit **sola**; la prueba contra la nube
  local **sola** al final.
- **N3-F-D4 · Cómo se buscó `sicrat`.** `grep -rIl sicrat` (archivos de texto) en `$SP/logs-f/`, `$SP/tmp-f-e2e/`,
  `$SP/tmp-f/` y `$SP/tmp-d-pw/` (la carpeta de trabajo de `pw-iso.py`). Los binarios compilados de `f542fb01`
  (`$SP/tmp-f-e2e/bin/`) se revisaron aparte con `strings`: traen las direcciones por omisión de la compilación de
  desarrollo (`https://cloud.sicrat.com` y `https://licensing.sicrat.com`), lo esperado y no una llamada (el `grep -r` de
  macOS no las encuentra en el binario; `strings` sí).
- **N3-F-D5 · La nube local, en cero antes de la prueba contra ella.** `s8-e2e.sh`, como el `e2e.sh` de la N2, la
  arranca y la vacía (`iniciar`, `reiniciar-base --si`) y además pone en cero los límites por dirección
  (`api-reiniciar`, N3-D15), revisa que no exista `$SP/nube-local.en-uso` y que 8720–8722, 55720, 8730–8732 y 8739 estén
  libres, crea el marcador «fase F» y lo borra al terminar. Contraseña de `adel_app`: `ADEL_E2E_APP_PASSWORD` (la del
  clúster aislado). `s7-pw.sh` hace lo mismo con el marcador alrededor de cada motor.

### Condiciones

- Todo dentro de `caffeinate -di`, del **13/12/2026 09:09 al 10:30 de Monterrey** (la hora local de la Mac): uno global
  (`caffeinate -di -t 21600`, 09:09–10:29, detenido al terminar) y cada suite envuelta además en el suyo.
- **La corriente**: al empezar (09:08:51), **con batería**, 72 % y descargando. `pmset -g log` muestra el cargador
  conectado a las **09:11:15** («Using AC (Charge: 71)», `chimeOnAttach`), durante la suite de Go, y **ningún regreso a la
  batería** después. `pmset -g batt`: 09:14:10, 72 % cargando; 09:44:45 (a la mitad, fin de Chromium), 96 %; 10:18:05,
  100 %; **10:28:42 (al terminar), «AC Power», 100 %**. Contratos y formato (09:09–09:10) corrieron con batería; todo lo
  demás, con corriente.
- **El sueño**: ningún «Sleep», «Wake» ni «DarkWake» en `pmset -g log` desde las 09:00 (el último, un «Wake» a las
  08:13:40, antes de empezar).
- **La pantalla**, desbloqueada (`ioreg -n Root -d1 -a` sin `CGSSessionScreenIsLocked`) al empezar y al terminar
  Chromium, y al empezar (09:48:15) y al terminar (10:18:05) WebKit, y a las 10:00 y 10:30.
- **A la vez**: solo la integración (09:14–09:47) con Playwright Chromium (09:14–09:45). WebKit (09:48–10:18) y la prueba
  contra la nube local (10:18–10:28), cada una sola.
- **Ningún servidor real.** Los Go temporales de Playwright tenían `test_mode: true` y `license_server_url` =
  `https://127.0.0.1:8614` (el simulador `license-test`); el arnés quita `ADEL_LICENSE_ALLOW_REMOTE`,
  `ADEL_CLOUD_ALLOW_REMOTE` y las `ADEL_TEST_CLOUD_*` heredadas, y solo el Go compartido recibe
  `ADEL_TEST_CLOUD_ADDRESS=http://127.0.0.1:8720` y `ADEL_TEST_CLOUD_AUTO_REUSE=5s` (N3-D14); `s7-pw.sh` y `s8-e2e.sh`
  quitan además esas variables antes de llamar. El Go de la prueba contra la nube local, `test_mode` con licencias en
  8739 (nadie escucha). `grep -rIl sicrat` en `$SP/logs-f/` (todas las suites, los seis Go temporales de Playwright, el
  simulador, el registro de la API de la nube local de cada corrida) y en `$SP/tmp-f-e2e/` y `$SP/tmp-f/`: **ninguna
  coincidencia**; en `$SP/tmp-d-pw/`, solo la caché de transformación de Playwright de `desktop/e2e/cloud-flow.ts` (el
  comentario «Nunca se habla con cloud.sicrat.com…», 2 versiones del archivo: código, no una llamada). Tampoco
  `cloud_remote_allowed` ni `ALLOW_REMOTE=1` en los registros, ni ninguna `CLD-` en `$SP/logs-f/`, `$SP/tmp-f-e2e/` ni en
  `nube-local/registros/`.
- No se tocó 55432, 8181, 8443, el servicio, `/Library/Application Support/AD-EL POS`, 55710, `cloud.sicrat.com`,
  `licensing.sicrat.com` ni `~/.adel-pos-dev/licencias-prueba.txt`. No se lanzaron subagentes.
- **Al terminar**: **0 bases `adel_pos_test_*`** en 55499 (ni `f_*`, ni `ff_*`, ni `n3*`; también había 0 al empezar);
  8611–8615, 8720–8722, 8730–8732, 8739 y 55720 **libres**; la nube local **vacía y detenida** («Base adelcloud_local
  vacía y migrada», «Nube local detenida»; `nube.sh estado`: clúster, API y panel detenidos); `$SP/nube-local.en-uso` no
  existe; el árbol sin cambios; md5 de los 25 `docs/etapas/*.md` igual antes, después del formato y al terminar.

### Resultados

| Suite                                                                                                                                                                                                                          | Motor     | Pruebas                                                                                                                                                                                                                    | Resultado                                                                                                                                                                                           | Tiempo                                            |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | --------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------- |
| `contracts/nube/ORIGEN.md` y `contracts/licencias/ORIGEN.md` (la orden `sed … \| shasum -a 256 -c` de cada uno; la nube en `v1.1.0`, `01a39b76…`)                                                                              | —         | 93 + 57 archivos                                                                                                                                                                                                           | **93 OK y 57 OK**                                                                                                                                                                                   | < 1 s                                             |
| Referencia de la nube (`go test -C contracts/nube/v1/reference -count=1 ./...`, `GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off`)                                                                                                   | Go        | 1 paquete, **32** de primer nivel                                                                                                                                                                                          | **ok** (0,4 s de prueba)                                                                                                                                                                            | 3 s                                               |
| Verificador de licencias (`go run -C contracts/licencias/v1/verify . ../fixtures/vectors.json`)                                                                                                                                | Go        | 20 licencias, 17 negativos, 10 de revisión, 13 estados, 4 posesión, 3 `.licreq`; V1.1: 8 + 10 licencias, 6 negativos de funciones, 39 evaluaciones, 21 casos v1.0.0, 1 desbloqueo válido, 23 de desbloqueo, 1 de reintento | **OK**                                                                                                                                                                                              | < 1 s                                             |
| `format` (no cambió nada: `git status` vacío antes y después), `format-check` (`check-legacy-data`, Prettier, `gofmt`, `cargo fmt`) y `sync-metadata.mjs --check`                                                              | —         | —                                                                                                                                                                                                                          | **Aprobados**; «Metadatos coherentes»; md5 de los 25 `docs/etapas/*.md` igual                                                                                                                       | 28 s, 26 s y < 1 s                                |
| Go: `go vet ./...` y `-tags=integration`; `go test -race -count=1 ./...`; `GOOS=windows GOARCH=amd64` build, vet y vet `integration`; `TestProductionBuildFailsWithoutProductionKeys` (-v)                                     | Go        | 45 paquetes con pruebas, **754** de primer nivel                                                                                                                                                                           | **Aprobados**, 0 hallazgos (vet sin salida), 0 fallas; la compilación de producción sigue fallando solo por las llaves (PASS, 1,16 s)                                                               | 4 + 5 s, 40 s, 4 + 2 + 5 s, 13 s                  |
| Integración `database` (con `TestStageN2Upgrade` y `TestStageN3Upgrade`), `administration`, `catalog`, `operations`                                                                                                            | Go + PG   | 33, 52, 38 y 45 (2 omitidas)                                                                                                                                                                                               | aprobados                                                                                                                                                                                           | 54, 345, 31 y 964 s                               |
| Integración `payments`, `reports` (2 omitidas), `designer`, `identity`, `apicontract`, `backupschedule`                                                                                                                        | Go + PG   | 39, 37, 6, 9, 6 y 24                                                                                                                                                                                                       | aprobados                                                                                                                                                                                           | 4, 151, 26, 22, 57 y 12 s                         |
| Integración `reports/operational` (**09:40:03–09:40:49 de Monterrey**, fuera de la franja de 00:00 a 05:00)                                                                                                                    | Go + PG   | 2 (1 omitida: medición)                                                                                                                                                                                                    | **aprobado**: `TestOperationalReports` con sus 16 subpruebas                                                                                                                                        | 46 s                                              |
| Integración `cmd/ad-el-pos-server` (con `TestServiceHostOnMacOS`), `discovery` (1 omitida: mDNS), `legacyimport` (1 omitida: medición), `licensing`, `licenseseats`                                                            | Go + PG   | 13, 8, 30, 107 y 10                                                                                                                                                                                                        | aprobados                                                                                                                                                                                           | 68, 6, 17, 28 y 7 s                               |
| Integración `cloudsync/contract`, `cloudsync/records`, `cloudsync/engine` (1 omitida: medición), `cloudsync`                                                                                                                   | Go + PG   | 29, 5, 20 y 66                                                                                                                                                                                                             | aprobados (`TestOutboxExactWithConcurrentWriters`: 3119 confirmadas, 334 deshechas, 2 choques; ninguna escritura esperó al envío)                                                                   | 8, 15, 57 y 35 s                                  |
| **Integración: los 20 paquetes de la tupla** de `scripts/database.py`, uno por invocación de `$SP/iso.sh $SP/wt-f f <paquete> -count=1` (`-race -tags=integration -p 1`)                                                       | Go + PG   | **579** de primer nivel (571 aprobadas, 8 omitidas)                                                                                                                                                                        | **20/20 a la primera**, 0 fallas                                                                                                                                                                    | 32,5 min (09:14–09:47)                            |
| `scripts/macos-pkg/test-scripts.sh` (destino falso en `$SP/tmp-f`, sin root)                                                                                                                                                   | —         | 31 comprobaciones                                                                                                                                                                                                          | **31 ok**, 0 fallas («Scripts del instalador: todo correcto»)                                                                                                                                       | 3 s                                               |
| `tsc --noEmit` y `npm run build`                                                                                                                                                                                               | Node      | —                                                                                                                                                                                                                          | aprobados (solo el aviso de siempre de los trozos de más de 500 kB)                                                                                                                                 | 11 s y 11 s                                       |
| **Vitest** (`npm test`)                                                                                                                                                                                                        | Node      | **119** archivos, **1196** pruebas                                                                                                                                                                                         | **0 fallas**                                                                                                                                                                                        | 19 s                                              |
| `cargo test --locked --offline` y `cargo fmt --check` (`CARGO_TARGET_DIR=$SP/cache/target-f`, compilación nueva)                                                                                                               | Rust      | 125 aprobadas, 4 ignoradas                                                                                                                                                                                                 | **0 fallas**; `fmt` sin salida                                                                                                                                                                      | 34 s y < 1 s                                      |
| **Playwright, suite completa sin filtros** (`pw-iso.py --nube chromium f`: Go compartido, limpio y sin activar, el simulador y la nube local)                                                                                  | Chromium  | **69** (52 especificaciones)                                                                                                                                                                                               | **69/69 a la primera** (0 omitidas, 0 frágiles); `workflow-stagez-n2-cloud` 50,7 s y las 6 de `workflow-stagez-n3-autolink` (5,8 + 12,6 + 15,2 + 2,1 + 8,5 + 6,9 s) aprobadas; `m1-unions` aprobada | 30,2 min (09:14:35–09:44:45; Playwright 29,7 min) |
| **Playwright, suite completa**, lo mismo (`--nube webkit f`)                                                                                                                                                                   | WebKit    | **69** (52 especificaciones)                                                                                                                                                                                               | **69/69 a la primera**; `n2-cloud` 51,4 s y las 6 de `n3-autolink` (6,1 + 12,7 + 15,5 + 2,1 + 8,5 + 7,0 s) aprobadas                                                                                | 29,8 min (09:48:15–10:18:05; Playwright 29,6 min) |
| **Prueba contra la nube local 1.1.0** (`scripts/nube-local-e2e.py`, escenarios `vincular,dia,respaldo,historial,latencia,atraso,desvincular,automatica`, `--atraso-cuentas 1500`, binarios `go build -trimpath` de `f542fb01`) | Go + nube | 8 escenarios                                                                                                                                                                                                               | **«PRUEBA CONTRA LA NUBE LOCAL: TODO BIEN»**                                                                                                                                                        | 10,0 min (10:18:20–10:28:22)                      |

Los números de pruebas de Go son las de primer nivel que lista `go test -list` con las mismas banderas (`-race`, y
`-tags=integration` en la integración); las subpruebas no se cuentan. Las 8 omitidas son las opcionales de siempre: las
mediciones (`TestOperationalVolume`, `TestReportsVolumeMeasurement`, `TestStage9HLegacyReportsVolume`,
`TestLegacyImportVolume`, `TestStageN1TriggerCost` y `TestLongPauseBoundedMemory`), la impresora física
(`TestControlledCUPSPrinter`) y la búsqueda mDNS en vivo (`TestHoldAnnouncementForLiveSearch`).

**Contra la Fase E de la N2**: Go unitarias 719 → **754**, integración 545 → **579**, Vitest 118/1144 → **119/1196**,
cargo 125 → **125**, Playwright 63 → **69** (51 → 52 especificaciones), la referencia de la nube 30 → **32**. Lo nuevo
corrió y aprobó a la primera; nada de antes se rompió. La N2 tuvo una falla frágil de Playwright
(`workflow-stagez-m1-unions` en Chromium con la integración a la vez); esta vez aprobó en los dos motores.

**La prueba contra la nube local** (solo datos sintéticos) dio los mismos conteos que en la N1 y la N2 —1152 registros
vigentes después del día, 1153 después de restaurar el respaldo (11 marcados, 2 épocas), 2022 con el historial
sintético (8 años que cuadran) y 10 712 después del atraso de 1500 cuentas—, cortes `match` (1, 2, 3 y 2), cuarentena 0 y
columnas descartadas 0 en cada escenario; vincular rechazó el otro entorno (`CLOUD_OTHER_ENVIRONMENT`) sin gastar la
clave, carga inicial en 2,2 s; nube caída o cortada, al día en 30,8 s (lenta 19,0 s, colgada 31,7 s); lote repetido
`duplicate`; desvincular detuvo el envío (`installation_unlinked`, 0 lotes después). Venta medida (mediana / p95 / máximo,
ms, sin otra suite a la vez): normal 28,5 / 37,8 / 81,9 (150), colgada 28,2 / 35,1 / 45,4, caída 27,9 / 53,0 / 58,7, lenta
27,7 / 41,0 / 59,8 y cortada 27,8 / 46,8 / 91,0 (30 cada una): ninguna venta falló. Atraso: 1500 cuentas en 43,2 s con la
nube caída, al día 50,8 s después de volver (7879 registros en 3 lotes `live`; memoria 51 664 → pico 112 912 KiB).
**`automatica`** (lo nuevo de la N3): sin sucursal, `branch_not_ready` (con la clave); con la sucursal, `ready` →
«Aceptar y conectar» → una vinculación activa con `method: auto`, al día en 1,1 s; `already_linked` → «Recuperar la
conexión» con la misma vinculación; bandera apagada `auto_link_disabled` (con la clave); cuenta y sucursal suspendidas
`account_suspended` (sin la clave); reemplazo: `replacement_pending` → `replacement_rejected` → otra vez →
`ready_replacing` → conectar, y la otra (el simulador) `installation_unlinked`. Ese servidor hizo 14 consultas
(`links/auto/check`: 6 sin rechazo, 2 `branch_not_ready`, 1 `auto_link_disabled`, 2 `account_suspended`, 3
`replacement_pending_approval`) y 5 `POST /links/auto` (3 `200`, 2 `409 replacement_pending_approval`), lo mismo que en
las correcciones de Go. La API de la nube local anotó 226 peticiones en toda la corrida (92 desafíos, 45 lotes, 44
`health`, 19 `status`, 15 `links/auto/check`, 6 `links/auto`, 2 `links`, 2 `unlink` y 1 `license`; las de más en
`links/auto*` son del simulador). En Playwright, la API anotó 150 peticiones por motor (21 `links/auto/check` y 7
`links/auto` en cada uno).

### Fallas y su causa

- **Ninguna.** Todas las suites aprobaron a la primera; no hubo nada que repetir.
- **Observación (no es falla, ya pasaba en la N2): el orden real de Playwright.** `workflow-zz-test-data` corre
  **antes** que `workflow-stagez-n2-cloud` y `workflow-stagez-n3-autolink` (en los dos motores: la prueba 62 es
  `zz-test-data`, la 63 `n2-cloud` y las 64–69 `n3-autolink`), aunque la Fase 0 (§6) dice «antes de
  `workflow-zz-test-data`». Causa: las dos especificaciones de la nube tienen `test.use({ screenshot: 'off' })`
  (`workflow-stagez-n2-cloud.spec.ts:58`, `workflow-stagez-n3-autolink.spec.ts:64`), una opción de trabajador que les da otra
  configuración de trabajador; por lo visto, Playwright con un solo trabajador lo reutiliza para todas las de la
  configuración por omisión y deja al final las de otra. En la N2 pasó igual
  (`pw-e-chromium.out` y `pw-e-webkit.out`, líneas 92–93). Las dos aprueban en ese orden, así que no depende de él.
  **Propuesta (opcional, del coordinador)**: corregir el texto de la Fase 0 (corren al final, después de
  `workflow-zz-test-data`); no hace falta cambiar las pruebas.

### No comprobado

- **El `.pkg` 0.22.0** no se compiló aquí (lo arma el coordinador): solo sus scripts con destino falso.
- **El lector del sistema anterior con Docker real** (`internal/legacyread`, `ADEL_TEST_DOCKER=1`): no está en la tupla
  de `scripts/database.py` y no se corrió (la N3 no toca el lector).
- **Android**: no es de esta regresión (la N3 no cambia `android/`, `android-core/` ni `cocina/`).
- Las mediciones opcionales, la impresora física y la búsqueda mDNS en vivo (arriba).
- **Windows de verdad**: solo `GOOS=windows` build, vet y vet `integration`; ni el escritorio ni Playwright en Windows.
- `./scripts/dev.sh sync --check` **no comprueba** (`dev.sh sync` ignora `--check` y escribe): la comprobación fue
  `node scripts/sync-metadata.mjs --check`.
- La nube real: no es de esta fase (la Fase E la probó con el propietario).

### Para el coordinador

1. **Todo aprobó a la primera sobre `f542fb01`** (0.22.0, esquema 35): contratos, formato, Go (754), integración 20/20
   (579), `.pkg` scripts (31), `tsc`/build, Vitest (1196), cargo (125), Playwright 69/69 en Chromium y en WebKit, y la
   prueba contra la nube local con `automatica`. Sin fallas frágiles ni reales.
2. Una observación sin efecto: el orden real de `n2-cloud`/`n3-autolink` frente a `zz-test-data` (arriba).
3. La nube local quedó **vacía y detenida**; 0 bases de prueba en 55499; puertos libres; el marcador borrado.
4. Sigue el `.pkg` 0.22.0 (Fase 0 §8): no se armó aquí.

## `.pkg` 0.22.0 (coordinador, 13/12/2026)

- **Cómo**: `./scripts/dev.sh build-macos-pkg` sobre una copia exacta (`git archive`) de `f542fb01`, con los mismos
  2 440 archivos del commit. Corrió en `$SP/build-n3/`, dentro de `caffeinate -di`, y tardó 123 s.
- **Resultado**: `desktop/src-tauri/target/release/bundle/macos-pkg/AD-EL POS_0.22.0.pkg`, de **24 649 009 bytes**, con
  SHA-256 `722f6b90294232282fef53714ba1d2c7dc34fa7ac065b3184ef1438a45b7e87d`.
- **Comprobado** con `pkgutil --expand-full`:
  - el servidor y la aplicación son 0.22.0;
  - la firma ad hoc pasa `codesign --verify --deep --strict`;
  - no lleva `*.pem`, `*.key`, `*.lic`, `*.licreq`, `*.unlock`, `*.adelmig`, `vectors.json`, `identity/`,
    `license-test`, `cloud-link.json` ni archivos de prueba;
  - `scan.py` no encontró ninguno de los 4 códigos de licencia en los 20 archivos del paquete expandido ni en el `.pkg`;
  - las únicas `CLD-` del servidor son el formato de ejemplo de dos mensajes de error («CLD-XXXX-…»);
  - el servidor lleva `https://cloud.sicrat.com` una vez y `go version -m` no muestra `-tags`: es la compilación de
    desarrollo, como en la N2.
- `ADEL_TEST_CLOUD_ADDRESS` y `ADEL_TEST_CLOUD_AUTO_REUSE` solo actúan con `test_mode`, y la dirección solo si es
  loopback. Lo cubren las pruebas de la Fase B y de la revisión, que aprobaron en la regresión.
- **Al instalarlo**: la instalación real tiene la aplicación 0.18.0 (esquema 31). El `host` respalda la base
  (`…-antes-de-migrar.dump`) y aplica de una vez la 0032 a la 0035; la 0035 solo agrega tres columnas a
  `app.cloud_state`. Desde entonces son inmutables. La sucursal no se conecta sola: ver «Para conectar la Mac real».
- **Lo instala el propietario** (parada: contraseña de administrador).

## Cierre de la etapa (coordinador, 13/12/2026)

- **Lo que quedó en los servidores de prueba** después de la Fase E:
  - En ADEL POS Cloud, cuenta «AD-EL POS desarrollo», sucursal «Pruebas»: sin computadora conectada, con «Conexión
    automática» encendida y la cuenta activa. Guarda los datos sintéticos de la N2 y de las computadoras A y B, y las dos
    solicitudes de reemplazo.
  - En el servidor de licencias, «La fondita» quedó liberada (revisión 7), con una transferencia usada.
  - El propietario decide si borra la cuenta, si atiende las alertas y si le quita `cloud` a la licencia.
- **En esta Mac**:
  - Las bases de A y B se borraron; las identidades se quedan en `~/.adel-pos-dev/instancias-n3/{a,b}`.
  - Los registros y las capturas de la Fase E están en `~/.adel-pos-dev/instancias-n3/respaldo-coordinador/fase-e/`.
  - La nube local quedó vacía y detenida.
  - El clúster aislado 55499 se detiene al terminar.
- **Una corrección al texto de la Fase 0, §6**: decía que las especificaciones de la nube corren antes de
  `workflow-zz-test-data`. En realidad corren después, en los dos motores, porque `test.use({ screenshot: 'off' })`
  les da otra configuración de trabajador. No cambia ninguna prueba: aprueban en ese orden, igual que en la N2.
- **Para conectar la Mac real**, después de instalar el `.pkg` 0.22.0:
  1. que la licencia traiga Reportes en línea (`cloud`);
  2. que en el panel de ADEL POS Cloud una sucursal tenga esa licencia;
  3. que esa sucursal tenga «Conexión automática» encendida;
  4. en Configuración › Reportes en línea, aceptar el aviso con el destino.

  Si la sucursal no admite la conexión automática, se usa la clave `CLD-…`, como en la N2
  ([REPORTES_EN_LINEA.md](REPORTES_EN_LINEA.md)).
