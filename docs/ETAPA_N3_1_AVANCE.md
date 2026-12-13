# Etapa N3.1 — Identificador de la sucursal (contrato de la nube 1.1.1): avance

Especificación: [docs/etapas/ETAPA_N3_1_NUBE_BRANCH_ID.md](etapas/ETAPA_N3_1_NUBE_BRANCH_ID.md) (el propietario la
dejó sin seguimiento en `docs/etapas/`; se hizo commit sin cambios, md5 `2ffe914c…`, en el primer commit de la etapa,
`c84e2836`). Rama `etapa-n3-1`, creada desde `main` `d2b9d8ff` (igual a `origin/main`): servidor 0.22.0, esquema 35,
meseros 0.5.0 y cocina 0.1.0, confirmados en `config/product.json`. Al terminar: servidor **0.22.1** con su `.pkg`;
esquema 35 sin cambio; Android sin cambio.

**Forma de trabajo** (§0): un solo agente, sin subagentes ni emuladores, y un revisor independiente solo para la regla
de §2. Todo se hizo en un árbol de trabajo del directorio temporal de la sesión (`$SP/wt`), con las pruebas de Go en un
clúster aislado (127.0.0.1:55499, bases desechables) y la nube local 1.1.1 en sus propios puertos (API 8720, proxy 8721,
panel 8722 y clúster 55720; nunca el 55710 del propietario). Ninguna prueba llamó a `cloud.sicrat.com` ni a
`licensing.sicrat.com`, no se tocó la instalación real y no se abrió el archivo de códigos de licencia.

## 0. Verificación (13/12/2026)

| Comprobación (§0, «Verificación»)                  | Resultado real                                                                                                                                                                                                                                                                                                                                                                       |
| -------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| 1. Clon de la nube en `v1.1.1`, fuera de AD-EL POS | `$SP/nube`, clonado de `https://github.com/eliver-perez/adelpos-cloud`. Commit `be5509b94830fe3e7134178f4a92ca1e2641e2e6` (objeto de la etiqueta `032b8042…f050`) y SHA-256 del contrato `431519116899bde24acb97e002a16d277e62d30d7360e3d2396428be44588efb`: **coinciden** con la especificación                                                                                     |
| 2. `cd contracts/v1/reference && go test ./...`    | **`ok`** (0,43 s, Go 1.27.3 de `.tools`, sin red ni caché de módulos)                                                                                                                                                                                                                                                                                                                |
| 3. `git diff v1.1.0 v1.1.1 -- contracts/v1/`       | 12 archivos, +405 −50 (con la guía, 13 y +453 −64). **Solo agrega** `branch_id` (consulta y `200` de vincular), `expected_branch_id` (opcional, fuera de la firma, comprobación 6 bis) y `branch_mismatch` (409, `details` vacío). `messages.go` no cambia; en `vectors.json` solo cambian `fixture_version` y `contract`: `auto_link_proofs` queda idéntico. Lo demás es la versión |
| 4. La etiqueta `v1.1.0`                            | **Sigue en `01a39b761fea6fea00285164991a99ab4fc1b784`** (objeto de la etiqueta `0637a9b6…`), la que usó la N3                                                                                                                                                                                                                                                                        |

## A. Contrato y cliente (commits `592fc348` y `fb753390`)

- **La copia** (`592fc348`): `contracts/v1/` de `v1.1.1` **sin cambios** sobre `contracts/nube/v1/` (12 archivos
  cambiados; ninguno agregado ni borrado; `diff -r` contra un `git archive` de la etiqueta: idénticos) y la guía sobre
  `docs/nube/INTEGRACION.md`. `contracts/nube/ORIGEN.md` con la etiqueta, el commit, la fecha y los 93 SHA-256 (los 93
  **OK** con `shasum -c`). `ContractVersion` 1.1.1 (`cloudsync/contract/doc.go`) y la copia de `record-types.json`
  (`cloudsync/contract/record-types.json`; solo cambia `contract_version`). La referencia, desde la copia: **`ok`**.
- **Los vectores de la 1.1.1**: `TestVectors…` del paquete `contract` (con `vectors.json` 1.1.1 y `fixture_version`
  igual a `ContractVersion`): **aprobados**, `auto_link_proofs` incluido, byte por byte.
- **El cliente** (`cloudsync/client/`):
  - `AutoLinkTarget.BranchID`: lee `link.branch_id` de la consulta. Si viene, debe ser un UUID en minúsculas (si no,
    la consulta es `invalid_response`, que se presenta como `unexpected_response`: un `branch_id` mal formado nunca se
    manda). Sin él (una nube 1.1.0), se tolera.
  - `AutoLink(ctx, licencia, expectedBranchID)`: manda `expected_branch_id` (fuera del mensaje firmado) cuando no está
    vacío; uno que no sea un UUID en minúsculas no sale (error sin llamar a la nube). Devuelve `AutoLinkResponse`, con
    `link.branch_id` (validado igual) y `LinkResponse()` para seguir como con la clave.
  - `CodeBranchMismatch` (`branch_mismatch`).

## B. La regla de §2 en Go (commit `fb753390`)

`cloudsync/autolink.go` (`AutoLink`, `sameAutoTarget`, `linkedAcceptedTarget`, `autoStateOf`) y
`administration/cloud.go` (la ruta `cloud/auto-link`, su auditoría y `cloudFault`):

1. **Guarda el `link.branch_id`** de la consulta: `AutoTargetView.BranchID`, en la consulta guardada por llave y en
   `target.branch_id` de `POST` y `GET cloud/auto-check` (la pantalla lo recibe con el destino que muestra).
2. **Lo manda como `expected_branch_id` en los tres botones** («Aceptar y conectar», «Recuperar la conexión» y «Pedir
   el cambio»): `AutoLink` llama a `POST /links/auto` con el `branch_id` de la consulta guardada, que debe ser el mismo
   que manda la pantalla en `target.branch_id`.
3. **El destino se confirma por `branch_id`, no por el nombre**:
   - antes de llamar a la nube (`sameAutoTarget`): si la consulta guardada trae `branch_id`, la pantalla debe mandar
     ese mismo y los nombres no cuentan; un `branch_id` de un lado y no del otro es otro destino
     (`CLOUD_AUTO_TARGET_CHANGED`, `target`);
   - después del `200` (`linkedAcceptedTarget`, la revisión R-1 de la N3): si se mandó `expected_branch_id`, el `200`
     debe traer ese mismo `branch_id`, con cualquier nombre; con otro, o sin él, no se adopta y se cierra en la nube;
   - con el mismo `branch_id` y otro nombre se vincula, y lo local queda con los nombres del `200` (los nuevos): la
     pantalla muestra «Conectado a _Cuenta — Sucursal nueva_». Se quitó la comparación por nombre de la N3.
4. **Con `branch_mismatch`** no se vincula ni se reintenta: se olvida la consulta y la ruta responde **409
   `CLOUD_AUTO_TARGET_CHANGED`** con el texto de la nube («La sucursal cambió desde que revisaste. Vuelve a revisar
   antes de conectar.») y `details: {reason: "branch_mismatch", cloud_code: "branch_mismatch"}`. El mismo botón sin
   volver a consultar responde `no_check` sin llamar a la nube, y lo aceptado antes ya no coincide con la consulta
   nueva: solo una aceptación del destino nuevo vincula.
5. **La auditoría** de la vinculación guarda el `branch_id` aceptado en `target.branch_id` (junto con los nombres que
   vio la persona) y el que respondió la nube en `branch_id`; `cloud.link_failed` con `cloud_code: branch_mismatch`;
   con la R-1, `cloud_target.branch_id`.
6. **Contra una nube 1.1.0** (la consulta sin `branch_id`, contrato 17.5): no se manda `expected_branch_id` y el
   destino se confirma por los dos nombres, como en la N3 (antes del botón y después del `200`).

### Decisiones

- **N31-D1 · Un `branch_id` de un lado y no del otro es otro destino.** La consulta que vio la persona y la guardada
  serían de nubes distintas (una 1.1.0 y una 1.1.1). Responde `CLOUD_AUTO_TARGET_CHANGED` (`target`) y la pantalla
  vuelve a consultar: la persona acepta lo que dice la nube de ahora. Consecuencia: un escritorio 0.22.0 (que no manda
  `branch_id`) con un servidor 0.22.1 y una nube 1.1.1 no puede conectar automáticamente (le queda la clave). La 0.22.0
  nunca se instaló fuera de las pruebas (el propietario instalará directamente la 0.22.1, que trae los dos), así que se
  prefirió la regla estricta de §2.2 («Ninguno vincula sin él»).
- **N31-D2 · Si se mandó `expected_branch_id` y el `200` no trae `branch_id`, no se adopta.** Solo pasaría si una nube
  1.1.0 respondiera la vinculación de una consulta hecha por una 1.1.1: esa nube no comprobó el destino. Se cierra en la
  nube como en la R-1, y la consulta siguiente (ya de la 1.1.0) usa la regla por nombre. No se cae a los nombres a
  medias.
- **N31-D3 · `branch_mismatch` se responde como `CLOUD_AUTO_TARGET_CHANGED`** (con `reason` y `cloud_code`), no como
  `CLOUD_REJECTED`: la pantalla ya vuelve a consultar con ese código, y es lo que pide el contrato (5 bis.5 y 7.2: volver
  a consultar y mostrar el destino nuevo con su aviso). El texto es el de la nube.
- **N31-D4 · El `branch_id` no se guarda en la base ni en `cloud-link.json`.** Solo hace falta entre la consulta y el
  botón (la consulta guardada en memoria) y en la auditoría. No hay migración: el esquema sigue en 35.
- **N31-D5 · Sin capacidad nueva.** `target.branch_id` es opcional en la ruta, y el escritorio 0.22.1 lo manda solo si
  la consulta lo trajo. Un escritorio 0.22.1 con un servidor 0.22.0 recibiría `VALIDATION_ERROR` (la ruta no admite
  campos de más); no se da, porque el `.pkg` instala los dos juntos y la 0.22.0 nunca se instaló.
- **N31-D6 · La ruta valida la forma de `target.branch_id`** (UUID en minúsculas; si no, `VALIDATION_ERROR` sin tocar
  la nube), igual que el cliente nunca manda uno mal formado.
- **N31-D7 · Después de `branch_mismatch`, la pantalla nunca reintenta sola** y muestra una línea fija que dice que la
  sucursal cambió (solo si la consulta nueva tiene un botón que vincule; si dice otra cosa, basta su texto). El aviso
  emergente desaparece solo; la línea se queda hasta la siguiente consulta o el siguiente botón, para que la persona vea
  por qué el destino es otro antes de aceptarlo.
- **N31-D8 · La guía del dueño** también corrige un dato que había quedado viejo de la N3 (la prueba contra el ADEL POS
  Cloud de pruebas en internet ya se hizo el 13/12/2026 y comprobó el cambio de computadora completo).

### Pruebas de Go (resultados reales, 13/12/2026)

- Nuevas, `cloudsync/branch_n31_test.go`: `TestAutoLinkSendsTheBranchIDInTheThreeButtons` (los tres botones mandan el
  `branch_id` de la consulta y ninguna `POST /links/auto` llega sin él), `TestAutoLinkBranchMismatchNeverLinks` (con la
  licencia movida a otra sucursal **con los mismos nombres**: no vincula ni escribe nada, olvida la consulta, el mismo
  botón no vuelve a la nube, lo aceptado antes no vincula con la consulta nueva y solo la aceptación del destino nuevo
  vincula; con «Pedir el cambio», tampoco guarda la solicitud), `TestAutoLinkSameBranchIDOtherName` (renombrada entre la
  consulta y el botón, y con la consulta guardada ya renombrada por otra terminal: vincula con el nombre nuevo, sin
  cerrar nada), `TestAutoLinkWithACloudWithoutBranchID` (una nube 1.1.0: sin `expected_branch_id`, la regla por nombre,
  un `branch_id` que la consulta no trajo es otro destino, el cambio de nombre se cierra como en la N3, y un `200` sin
  `branch_id` después de una consulta 1.1.1 no se adopta) y `TestAutoLinkRefusesAnotherBranchIDFromTheCloud` (una nube
  que no hiciera la comprobación 6 bis y respondiera otro `branch_id` con los mismos nombres: no se adopta, se cierra y
  la auditoría tiene los dos). El cliente: `TestClientAutoLinkBranchID` (`branch_mismatch` como `*APIError` 409; un
  `expected_branch_id` mal formado no sale; un `branch_id` mal formado en la consulta o en el `200` es
  `invalid_response`; una nube 1.1.0 se tolera). Todas **PASS**.
- Adaptadas: `TestAutoLinkComparesAndUsesTheLinkPath` (otro `branch_id` con los mismos nombres, y sin `branch_id`, es
  otro destino), `TestAutoLinkRefusesAnotherDestinationFromTheCloud` (ahora con la nube simulada como 1.1.0: la R-1 por
  nombre), `TestRevisionN3R1AutoLinkAdoptsAnotherDestination` (con la 1.1.1, `branch_mismatch`), `TestClientAutoLink`
  (el cuerpo con y sin `expected_branch_id`) y `TestCloudAutoLinkRoutes` (el `branch_id` en la consulta, en el cuerpo y
  en la auditoría; `branch_mismatch` con su texto, su auditoría y sin cerrar nada; la R-1 con otro `branch_id` y los
  mismos nombres; un `branch_id` mal formado es `VALIDATION_ERROR`).
- La nube simulada (`cloudsync/cloudtest`) ahora decide como la 1.1.1: cada sucursal con su `branch_id`
  (`SetAutoBranch` crea otra, aunque tenga los mismos nombres), `RenameAutoBranch`, la comprobación 6 bis con
  `expected_branch_id` (y su forma: `400 invalid_request`), `SetWithoutBranchID` (una 1.1.0) y
  `SetIgnoreExpectedBranch`.
- Corridas (clúster 55499, `-race -tags=integration`): `cloudsync`, `cloudsync/client` y `cloudsync/contract`
  **ok** (33,6 s, 2,5 s y 6,1 s); `administration -run 'Cloud|Revision'` **ok** (32,3 s). `gofmt`, `go vet` (con y sin
  `integration`) y `GOOS=windows GOARCH=amd64 go build ./...`: sin observaciones.

## C. La pantalla (commit `956daefa`)

- `services/cloud.ts`: `CloudAutoTarget.branch_id` (opcional: no viene con una nube 1.1.0) y `autoLinkCloud` manda
  `target.branch_id` cuando la consulta lo trajo (los tres botones pasan por ahí).
- `pages/cloud/CloudAutoLink.tsx`: con `CLOUD_AUTO_TARGET_CHANGED` sigue el aviso con el texto de Go y la consulta
  nueva; si el motivo es `branch_mismatch`, además una línea fija en la sección, **«La sucursal cambió desde que
  revisaste. Revisa a dónde se conectará esta computadora antes de aceptar.»** (`cloudAutoTexts.branchChanged`), solo
  si la consulta nueva tiene un botón que vincule, hasta la siguiente consulta o el siguiente botón. **Nunca vuelve a
  conectar sola**: el botón espera a que la persona lo presione otra vez (N31-D7).
- Con el mismo `branch_id` y otro nombre, la pantalla no hace nada especial: al conectar, el aviso «Sucursal conectada
  a ADEL POS Cloud: …» y «Conectado a …» salen del estado que responde Go, con el nombre nuevo.
- **Vitest** (`stageN3Cloud.test.tsx`, bloque «etapa N3.1»): el destino nuevo después de `branch_mismatch` (el cuerpo
  con el `branch_id` viejo, el aviso, la consulta nueva, el destino nuevo con su aviso, la línea, ningún segundo
  intento solo y, al presionar otra vez, el `branch_id` nuevo); «Volver a revisar» y otro motivo quitan la línea; el
  nombre nuevo con el mismo `branch_id`; una nube 1.1.0 sin `branch_id`. Los datos simulados de la N3 traen ahora
  `branch_id`. **119 archivos y 1 200 pruebas aprobadas** (`npm test`); `tsc --noEmit` sin errores.

## D. Playwright contra la nube local 1.1.1 (commit `3a4c7932`)

- **La nube local 1.1.1** (`$SP/nube-local`, fuera del repositorio): `adelcloud` 1.1.1, `panel-client` y
  `pos-simulator` compilados del clon sin cambios, y el `nube.sh` y el `proxy-lento` de la N3, con una orden más,
  **`sucursal-renombrar --sucursal <id> --nombre <texto>`** (por SQL, como las pruebas de la propia nube). Mover la
  licencia a otra sucursal usa la orden de la nube `admin sucursal-licencia`. `cloud-flow.ts` tiene `renameBranch` y
  `setBranchLicense`.
- **`desktop/e2e/workflow-stagez-n31-branch-id.spec.ts`** (después de la de la N3 y antes de `workflow-zz-test-data`):
  1. **La sucursal renombrada entre la consulta y el botón**: «Lista para conectar» con «Sucursal Centro», el
     propietario la renombra a «Sucursal Centro Histórico» con la pantalla abierta, «Aceptar y conectar» conecta a la
     primera (una sola `POST /links/auto`, `200`, ningún `POST /unlink`) y la pantalla dice «Conectado a Restaurante La
     Esquina — Sucursal Centro Histórico»; la auditoría tiene el `branch_id` y el nombre aceptados y lo que respondió
     la nube (el mismo `branch_id`, el nombre nuevo).
  2. **La licencia pasa a otra sucursal entre la consulta y el botón**: «Aceptar y conectar» con «Sucursal Norte» da
     `branch_mismatch` (una `POST /links/auto` con `409`), la pantalla dice «La sucursal cambió desde que revisaste.
     Vuelve a revisar antes de conectar.», vuelve a consultar y muestra «Sucursal Sur» con su aviso y la línea fija;
     ninguna sucursal queda vinculada y no hay otro intento en 3 s; la auditoría `cloud.link_failed` con
     `cloud_code: branch_mismatch` y el `branch_id` de «Norte»; al presionar otra vez, conecta a «Sur».
- La especificación de la N3 manda en su llamada directa a `cloud/auto-link` el destino de la consulta (con su
  `branch_id`), y `scripts/nube-local-e2e.py` (escenario `automatica`) manda el `branch_id` y revisa que la auditoría lo
  guarde.
- **Corridas** (13/12/2026, arnés aislado con `--nube`: Go en 8611–8615 con el clúster 55499, la nube local vacía al
  empezar y vacía y detenida al terminar): las de la N3 y la N3.1 juntas, **Chromium 8 de 8** (1,3 min) y **WebKit 8 de
  8** (1,3 min), con la pantalla de la Mac sin bloquear.

## Documentación y versión (commits `add12352` y `c5095d90`)

- **Versión 0.22.1** en `config/product.json` y, con `node scripts/sync-metadata.mjs`, en sus copias; a mano en
  `desktop/package-lock.json` y `desktop/src-tauri/Cargo.lock` (el paquete propio). `sync-metadata --check`: coherentes.
- [API_V1.md](API_V1.md) («"Reportes en línea": la conexión automática»): `target.branch_id` en la consulta y en
  `cloud/auto-link`, la comparación por `branch_id`, `expected_branch_id`, `branch_mismatch` y la auditoría.
- [nube/ENVIO.md](nube/ENVIO.md): el contrato 1.1.1 y §15 (la regla, la limitación R-11 de la N3 resuelta, cómo se
  prueba).
- [REPORTES_EN_LINEA.md](REPORTES_EN_LINEA.md) (la guía del dueño): qué pasa si le cambian el nombre a la sucursal o si
  la licencia pasa a otra sucursal con la pantalla abierta, el renglón nuevo de la tabla 3.3 y lo comprobado. Además se
  corrigió un dato viejo: la guía decía que la prueba de la N3 contra el ADEL POS Cloud de pruebas en internet «va
  después», y se hizo el 13/12/2026 (N31-D8).

## Revisión independiente (§0: solo la regla de §2)

Un agente revisor, sin subagentes, en su propio árbol (`$SP/wt-rev`, rama `etapa-n3-1-rev`, sobre `3a4c7932`), con el
código y la especificación y sin las conclusiones del coordinador. Buscó de forma adversarial cualquier camino que
vinculara a una sucursal distinta de la aceptada, o que vinculara sin una aceptación nueva después de `branch_mismatch`.
Ni servidores reales ni la nube local de la etapa.

**Un hallazgo, R-1 (menor), en un camino que la etapa no había cambiado**: `recoverLink` (`cloudsync/operations.go`,
la recuperación con `cloud-link.json` de la N1) adoptaba lo que respondiera `GET /status` para el par **sin comparar su
`link_id` con el del archivo**. Escenario, probado con la nube simulada:

1. La persona acepta «Centro» y la nube vincula, pero la parte local falla (`CLOUD_LOCAL_SAVE_FAILED`): queda el
   archivo con esa vinculación y la base sin vincular (lo mismo deja restaurar un respaldo anterior).
2. `GET /status` no responde un rato, así que el archivo se queda.
3. La licencia pasa a «Norte»: la consulta dice `linked_elsewhere` y «Desconectar» la cierra en la nube sin tocar el
   archivo.
4. La persona acepta «Norte», pero antes del botón la licencia pasa a «Sur»; la nube vincula a «Sur». Go no lo adopta
   (R-1 de la N3), pero el cierre en la nube falla.
5. En el ciclo siguiente, `recoverLink` adoptaba «Sur» y la nube recibía el primer lote.

Solo puede pasar con una nube 1.1.0 (la regla por nombre que §2.6 conserva) o con una que no haga la comprobación 6
bis; con la 1.1.1 no. Contradecía `docs/nube/ENVIO.md` («`recoverLink` solo vuelve a una vinculación ya aceptada»).

- **Corrección** (commit `dca8eb09`, la propuesta del revisor): `recoverLink` solo adopta si el `link_id` de
  `GET /status` es el del archivo, que solo se escribe con una vinculación aceptada. Con otro, no adopta, borra el
  archivo y lo dice en la bitácora (`cloud_link_not_recovered`, `reason: other_link`); la consulta de la conexión
  automática dirá `already_linked` con su destino y recuperarla pide aceptar el aviso. El caso normal (un respaldo
  anterior restaurado, la misma vinculación en la nube) no cambia: `TestLinkRecoveredAfterRestoringAnOlderBackup`
  sigue pasando.
- **La prueba del revisor**, `TestRevisionN31R1RecoverLinkAdoptsAnUnacceptedBranch` (`cloudsync/review_n31_test.go`, dos
  casos: nube 1.1.0 y nube 1.1.1 sin la 6 bis), fallaba con `3a4c7932` («recoverLink adoptó la vinculación a
  «Restaurante de Pruebas, S.A. de C.V. — Sur» …, que nadie aceptó …; lotes que la nube recibió después: [live:1]») y
  **pasa con la corrección**.
- `docs/nube/ENVIO.md` §9 y §15 dicen ahora que se compara el `link_id`.

**Lo que el revisor comprobó y quedó bien**: la consulta guarda el `branch_id` y uno mal formado nunca sale; los tres
botones lo mandan y Go primero lo compara con la consulta guardada (un lado con `branch_id` y el otro sin él nunca
coincide: una pantalla anterior a la N3.1 nunca vincula); el `200` se confirma por `branch_id` (sin él o con otro, no se
adopta y se cierra) y una sucursal renombrada se adopta con sus nombres nuevos; solo sin `branch_id` en ningún lado se
compara por nombre; con `branch_mismatch`, Go olvida la consulta, no adopta, no escribe el archivo, no cierra nada, el
mismo botón responde `no_check` sin llegar a la nube y lo aceptado antes no vincula contra una consulta nueva; la ruta
da `CLOUD_AUTO_TARGET_CHANGED` con `reason: branch_mismatch`; la pantalla vuelve a consultar, muestra el destino nuevo
con su aviso y la línea, y solo el clic llama a `autoLinkCloud`, con el `check.target` que se muestra; varias
terminales, el turno de las vinculaciones, la auditoría, la consulta de fondo, el aviso de la pantalla principal,
`UnlinkElsewhere` y la clave no rompen la regla.

**Sus pruebas** (resultados reales): `go test ./internal/cloudsync/...` ok antes de su prueba; integración de
`./internal/cloudsync/...` con `-race`, solo su prueba fallando a propósito y sin `DATA RACE`; `./internal/administration
-run Cloud` ok; con la corrección aplicada a mano (y revertida), `./internal/cloudsync` y `administration -run Cloud`
ok; Vitest 119 archivos y 1 200 pruebas; `gofmt` y `go vet` sin observaciones. **No comprobó**: Playwright (no debía
arrancar la nube local); dos variantes que la misma corrección cubre (un `200` perdido con un archivo viejo, y la
carrera entre `recoverLink` y una vinculación automática en curso); y si la nube puede pasar una sucursal a otra cuenta
conservando su `branch_id` (el contrato solo habla de renombrarla).

## Regresión final (una sola vez, 13/12/2026)

Sobre `ac118cfd` (el árbol limpio, con la corrección de la revisión), de **16:36 a 17:01 de Monterrey**, fuera de la
franja de 00:00 a 05:00, dentro de `caffeinate -di` y con la pantalla sin bloquear; con batería (del 53 % al 44 %). Las
suites que pide §0: `cloudsync`, `licensing`, la pantalla y la nube local; además, por las rutas (`administration`) y
por la versión de `Cargo`, las de esos dos. No se corrió la completa: la etapa no tocó código compartido (solo
`cloudsync`, la ruta `cloud/auto-link`, la pantalla de Reportes en línea y sus pruebas). **Todo aprobó a la primera.**

| Suite                                                                                                    | Resultado real                                                                                                    |
| -------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------- |
| Contratos: `ORIGEN.md` de la nube y de licencias, la referencia de la nube y el verificador de licencias | 93 OK y 57 OK; la referencia, 32 de 32; el verificador, «OK» (20 licencias, 17 casos negativos… y los de la V1.1) |
| `format` (no cambió nada), `format-check` y `sync-metadata --check`; md5 de `docs/etapas/`               | Aprobados; `git status` vacío después de `format`; `docs/etapas/` sin cambios                                     |
| Go: `vet` (con y sin `integration`), `go test -race ./...` y Windows (`build`, `vet`)                    | Aprobados: 45 paquetes `ok`, ninguno con falla                                                                    |
| Integración (clúster 55499, `-race`): `cloudsync/contract`, `records`, `engine`, `client` y `cloudsync`  | 29, 5, 19 (y la omitida de siempre, `TestLongPauseBoundedMemory`), 12 y 72 aprobadas, ninguna falla               |
| Integración: `licensing` y `administration`                                                              | 107 y 52 aprobadas, ninguna falla (329 s)                                                                         |
| La pantalla: `tsc`, `npm run build`, Vitest                                                              | Aprobados; Vitest **119 archivos y 1 200 pruebas**                                                                |
| Rust: `cargo test --locked --offline` y `cargo fmt --check`                                              | **125 aprobadas y 4 ignoradas**; formato correcto                                                                 |
| Playwright con la nube local 1.1.1 (`workflow-stagez-n`: N2, N3 y N3.1)                                  | **Chromium 9 de 9** y **WebKit 9 de 9** (2,1 min cada uno)                                                        |
| `scripts/nube-local-e2e.py` con sus 8 escenarios (`automatica` incluido), contra la nube local 1.1.1     | **«PRUEBA CONTRA LA NUBE LOCAL: TODO BIEN»** (602 s)                                                              |

Al terminar: la nube local, vacía y detenida; 0 bases de prueba en 55499; los puertos 8611–8615, 8720–8722, 8730 y
55720 libres; y `sicrat` no aparece en ningún registro de la regresión (ninguna prueba habló con un servidor real).

## `.pkg` 0.22.1 (13/12/2026)

- **Cómo**: `./scripts/dev.sh build-macos-pkg` sobre una copia exacta (`git archive`) de `ac118cfd`, con los mismos
  2 445 archivos del commit, en `$SP/build-n31/`, dentro de `caffeinate -di`: 132 s. Después solo cambió Markdown.
- **Resultado**: `desktop/src-tauri/target/release/bundle/macos-pkg/AD-EL POS_0.22.1.pkg`, de **24 650 259 bytes**, con
  SHA-256 `a6f24bd27321493426a071ba1ae3fb93ff17097d7e52d7b7510e4f45c9ba489a` (copiado al repositorio principal; git lo
  ignora, como los anteriores).
- **Comprobado** con `pkgutil --expand-full` (20 archivos):
  - la aplicación, el servidor (`ad-el-pos-server version`) y los tres paquetes son 0.22.1;
  - la firma ad hoc pasa `codesign --verify --deep --strict`;
  - no lleva `*.pem`, `*.key`, `*.lic`, `*.licreq`, `*.unlock`, `*.adelmig`, `vectors.json`, `identity/`,
    `license-test`, `cloud-link.json` ni archivos de prueba;
  - **ningún código de licencia**: un escáner que nunca los imprime leyó los 4 códigos de prueba y no encontró ninguno en
    los 20 archivos expandidos ni en el `.pkg`;
  - ningún bloque `-----BEGIN … PRIVATE KEY-----`: las «PRIVATE KEY» de los binarios son los nombres de tipo de PEM de
    las bibliotecas de Go y de Rust;
  - las únicas `CLD-` del servidor son el formato de ejemplo de dos mensajes («CLD-XXXX-XXXX-XXXX») y el prefijo `CLD-`
    pegado a `POST` en la tabla de cadenas;
  - el servidor lleva `https://cloud.sicrat.com` una vez y `go version -m` no muestra `-tags` ni `-ldflags`: es la
    compilación de desarrollo, como en la N2 y la N3.
- **La instalación real**: al revisar (solo lectura) se vio que el propietario **ya instaló la 0.22.0** hoy, 13/12/2026,
  a las 11:39 de Monterrey: la aplicación dice 0.22.0, el esquema está en 35 (35 migraciones) y está su respaldo
  `adel_pos-20261213T173915Z-1bf55d-antes-de-migrar.dump`. La especificación suponía que no; no cambia nada de la
  etapa. **El `.pkg` 0.22.1 no aplica ninguna migración** (el esquema sigue en 35) y solo cambia el servidor y la
  aplicación.
- **Lo instala el propietario** (parada: contraseña de administrador), con «Servidor del restaurante» marcada. Después,
  solo lectura: versión 0.22.1 y esquema 35.

## Cierre de la etapa (13/12/2026)

- **La prueba real de §3 no se hizo**: es opcional y solo si el propietario la pide; no la pidió. Bastó la nube local
  1.1.1. Si la quiere, es una conexión automática contra `cloud.sicrat.com` con la sucursal «Pruebas», como en la N3, y
  requiere que active `cloud` en la licencia.
- **Agentes**: un solo agente y el revisor independiente, como pide §0.
- **En esta Mac**: el clúster 55499 de la etapa se detiene y se borra al terminar; la nube local 1.1.1 quedó vacía y
  detenida; los árboles `$SP/wt` y `$SP/wt-rev` (ramas `etapa-n3-1` y `etapa-n3-1-rev`) se quedan
  (`git worktree prune` cuando se borre el directorio temporal).
