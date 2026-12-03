# Licencias en AD-EL POS · cómo está hecha la integración

Qué hace AD-EL POS 0.19.0 con la licencia: cómo está construido, qué decide por su cuenta, los estados y los cupos, los
códigos de error y las herramientas de prueba. Es la integración de la etapa L1, puesta al día en la etapa L2 con el
contrato **v1.1.1**.

**Manda el contrato.** Las reglas están en el [contrato de licencias v1.1.1](CONTRATO_LICENCIAS_ADEL_POS.md), copiado
sin cambios de la etiqueta `v1.1.1` (commit `52537a2`) del servidor de licencias, junto con su
[guía](INTEGRACION_ADEL_POS.md) y `contracts/licencias/v1/` (origen y SHA-256 en `contracts/licencias/ORIGEN.md`). Este
documento solo explica cómo lo aplica AD-EL POS y lo que el contrato le deja decidir. Las decisiones `L1-Dn` están en el
[avance de la etapa L1](../ETAPA_L1_AVANCE.md) y las `L2-Dn` en el [de la L2](../ETAPA_L2_AVANCE.md); las
especificaciones, en [etapas/ETAPA_L1_LICENCIAS_v2.md](../etapas/ETAPA_L1_LICENCIAS_v2.md) y
[etapas/ETAPA_L2_LICENCIAS_V1_1.md](../etapas/ETAPA_L2_LICENCIAS_V1_1.md).

Otros documentos de la carpeta:

- [ROTAR_LLAVES.md](ROTAR_LLAVES.md): cambiar las llaves con que el servidor de licencias firma.
- [DESBLOQUEO_SOPORTE.md](DESBLOQUEO_SOPORTE.md): quitar el bloqueo por la hora con el archivo de desbloqueo `.unlock`
  del panel de licencias.
- [PASO_A_PRODUCCION.md](PASO_A_PRODUCCION.md): qué falta para la versión del restaurante.

### Qué cambió con la v1.1.1 (etapa L2)

Resumen; el detalle de cada punto está en su sección:

- **El contenido 1.1** de la licencia: `feature_terms` y la función `cloud` («Reportes en línea»). Las licencias 1.0 se
  siguen aceptando.
- **El desbloqueo de la hora** es el archivo `.unlock` firmado por el servidor de licencias (§9.3), que se genera en el
  panel. La herramienta propia de la L1 (código de solicitud, respuesta firmada con una llave de soporte) **se retiró**.
- **La hora**: el `server_time` del desafío es solo un aviso (§8.1); «Comprobar la hora con internet» ya no cambia la
  última hora confiable; solo el `.unlock` la baja (§5.6).
- **«Hora no confiable»** es el nombre del estado de la §6 para la protección de la hora de la L1 (antes, «Hora del
  equipo incorrecta»). Las operaciones y los textos visibles no cambiaron.
- **El cupo de caja** se cuenta por terminal también cuando varias cobran sobre el mismo turno (§7, L2-D2).
- **El código comercial** se valida exactamente con el `pattern` del contrato (§8.3).
- **`request_id`**: AD-EL POS ya cumplía la §8.7; el defecto G-1 del servidor de licencias está corregido en la v1.1.1.

---

## 1. Cómo está hecho

### Quién hace qué

- **Solo el servidor Go de la computadora principal** habla con el servidor de licencias (contrato §1). Las terminales
  de escritorio y Android **solo muestran** el estado y los rechazos que Go les da, por su código de error.
- **Go es la única autoridad** de la licencia, los cupos, la hora y lo que se permite en cada estado. La regla se aplica
  en el backend, en cada operación, para el escritorio, la API v1 y Android.
- Los textos que ve el restaurante salen de los códigos de error de AD-EL POS, **nunca** del `message` del servidor de
  licencias.

### Las piezas

| Dónde                                                                                                        | Qué hace                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| ------------------------------------------------------------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `backend/internal/licensing/`                                                                                | El núcleo. `verify.go` y `protocol.go` (la §10 del contrato, adaptada del verificador de referencia), `features.go` (`feature_terms` y la función `cloud`, §4.1), `unlockverify.go` (la verificación del `.unlock`, §9.3) y `unlockaccept.go` (aceptarlo y guardarlo), `state.go` y `status.go` (los seis estados y la §5.6), `store.go` (los archivos de `identity/licencia/`), `machine*.go` (la huella del equipo), `manager.go` (el gestor), `client.go` y `worker.go` (en línea y la consulta diaria), `offline.go` (`.licreq` y `.lic`), `keyformat.go` (el código comercial), `operations.go` (la tabla de la §6), `clock.go` (la hora) y `datapresence.go` (las segundas copias en la base) |
| `backend/internal/licenseseats/`                                                                             | Los cupos: qué ocupa cada operación (`operations.go`), qué cuenta como «en uso» y la asignación atómica (`store.go`), con el lock 7820148311                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| `backend/internal/administration/license*.go`                                                                | Las rutas `license/*` (`license.go`), la puerta de cada operación (`license_gate.go`), «Comprobar la hora con internet» (`license_clock.go`), el `.unlock` (`license_unlock.go`), el vigilante (`license_monitor.go`) y los cupos en el despacho (`license_seats.go`)                                                                                                                                                                                                                                                                                                                                                                                                                               |
| `backend/cmd/ad-el-pos-server/license.go`                                                                    | El arranque: carga el gestor después de la identidad, conecta los cupos y el cliente y arranca los trabajadores, en `serve` y en el `host` de macOS y Windows                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       |
| `backend/cmd/license-test/`                                                                                  | Herramientas de prueba (§5 de este documento). Nunca llegan a un instalador                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| `config/licencias/`                                                                                          | Las llaves públicas por entorno: `llaves-test.json`, que firman las licencias y también los `.unlock`. `scripts/sync-metadata.mjs` las copia a `backend/internal/licensing/` y `sync-check` lo vigila                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| `backend/migrations/0028_licencias.sql` y `0032_licencias_v1_1.sql`                                          | La de la L1 (esquema 28): segundas copias de las revisiones y de la hora confiable, el permiso `license.manage` y `app.license_seats`. La de la L2 (esquema 32): `app.license_used_unlocks`, la segunda copia de los `.unlock` ya usados                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| `desktop/src/pages/license/` y `desktop/src/services/license*.ts`                                            | Primer arranque, Configuración › Licencia (con «Reportes en línea» y «Desbloqueo de la fecha y hora»), avisos, la pantalla de la fecha y hora (con «Importar archivo de desbloqueo», `UnlockFileImport.tsx`) y los textos de cada código. Se esconde por las capacidades `license-v1`, `license-unlock-v1` y `license-cloud-v1`                                                                                                                                                                                                                                                                                                                                                                     |
| `desktop/src-tauri/src/license_files.rs`                                                                     | Guardar el `.licreq` y abrir el `.lic` o el `.unlock` con los diálogos nativos (`license_import_unlock_file`, hasta 16 KiB)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| Android (meseros 0.5.0 y cocina 0.1.0; `android-core/model/…/error/LicenseMessages.kt`, `LicenseSummary.kt`) | Los mensajes de los rechazos, el aviso fijo de la hora y el aviso de tolerancia. La etapa L2 no los cambió. Ver [ANDROID_INSTALAR.md](../ANDROID_INSTALAR.md), sección 11                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |

### Dónde se guarda

En `identity/`, junto a `server.json`, que **nunca viaja en un respaldo** (L1-D9):

- `license-key.pem`: la llave Ed25519 de licencias de la instalación (contrato §2), PKCS#8, 0600. Se crea una sola vez,
  aparte del certificado ECDSA de la red local. Sin ella no se regenera sola.
- `license-machine.json`: la huella del equipo, firmada con esa llave y atada al `server_id` (L1-D29).
- `licencia/estado.json`: la licencia vigente (su JWS), la revisión más alta de cada licencia, la última hora confiable
  con su fuente y, desde la L2, los `.unlock` ya usados (`used_unlocks`, con su licencia, activación, fechas y la hora
  confiable que reemplazaron). Es el punto de confirmación: archivo temporal, `fsync` y renombrado. La solicitud del
  desbloqueo de soporte de la L1 (`support_unlock`) que haya quedado guardada se ignora sin error y desaparece con la
  siguiente escritura.
- `licencia/vigente.lic`: la copia de la licencia tal como viaja.

En la base, solo segundas copias que protegen contra borrar o editar `estado.json` (L1-D31 y L1-D44): la revisión más
alta (`app.license_revisions`) y la última hora confiable (`app.license_trusted_time`), de las que vale el máximo, y desde
la L2 los `.unlock` usados (`app.license_used_unlocks`), de los que vale la unión (D-4 y L2-D13). Así restaurar un
respaldo viejo de la base no devuelve una revisión superada, no baja la hora ni vuelve a habilitar un `.unlock`. También
están el permiso «Administrar la licencia» y los cupos ocupados (`app.license_seats`).

Al arrancar, la licencia guardada vuelve a pasar la §10 completa (L1-D20). Un archivo alterado, firmado con una llave no
confiable o de otra instalación se ignora y queda la última licencia válida.

### El contenido 1.1 y las licencias 1.0

- **El verificador** acepta `schema_version` `1.*`. Desde `"1.1"`, `feature_terms` es obligatorio y debe ser un objeto
  (si falta, es `null` o una lista: `invalid_content`); en una `"1.0"` se trata como `{}` aunque llegue. Dentro de
  `feature_terms` nunca se rechaza: una condición mal formada solo deja inactiva su función y queda en cero (L2-D7).
- **Las licencias 1.0 se siguen aceptando**: una licencia ya activada no deja de valer al actualizar a la 0.19.0.
- **El `typ` separa los dos archivos firmados** (contrato §3): quien espera una licencia (`adelpos-lic+jws`) rechaza un
  `.unlock` (`adelpos-unlock+jws`) con `invalid_header`, y al revés.
- `features` sigue en `license/status` tal como se firmó (D-10), pero la única autoridad de la función es
  `license.cloud.active` (ver «La función `cloud`»).

### El entorno, fijado al compilar (L1-D18)

- **Desarrollo** (sin etiqueta): confía en las llaves del entorno `test` (`config/licencias/llaves-test.json`) y apunta a
  `https://licensing.sicrat.com`. Es la versión de los `.pkg` 0.15.0 (etapa L1), 0.16.0 (K1), 0.17.0 (K1.1), 0.18.0
  (M1) y 0.19.0 (L2).
- **Producción** (`-tags adelpos_production`): confía en `llaves-production.json`, que todavía no existe, así que **no
  compila** (`TestProductionBuildFailsWithoutProductionKeys`). Desde la L2 no hay una segunda llave: la de soporte se
  retiró. Ver [PASO_A_PRODUCCION.md](PASO_A_PRODUCCION.md).
- `CheckStartup` exige que `server.json` diga el mismo entorno: una versión de desarrollo solo arranca con `environment`
  y `license_mode` `development`.
- `license_server_url` en `server.json` cambia la dirección (https). En `test_mode` el cliente solo habla con loopback,
  salvo `ADEL_LICENSE_ALLOW_REMOTE=1`, que solo usaron la Fase G de la L1 y la Fase F de la L2.

### En línea y sin internet

- **En línea** (contrato §8): activar, transferir, buscar actualización y liberar, cada una con su desafío y su prueba de
  posesión. Se decide por `error.code`, nunca por el HTTP. Un `Retry-After` de más de 5 s se devuelve como
  `LICENSE_SERVER_BUSY`. Una falla de red, de TLS o del servidor nunca toca la licencia instalada.
- **`request_id`** (§8.7): cada operación pide **un** desafío y lleva un `request_id` nuevo (UUID v4); sus reintentos
  (hasta tres, ante una falla de red, TLS o plazo, `TEMPORARY_UNAVAILABLE` o `RATE_LIMITED` con `Retry-After` ≤ 5 s)
  reenvían el mismo cuerpo byte por byte. Nunca se pide otro desafío dentro de una operación: «Inténtalo de nuevo» es
  otra operación, con desafío y `request_id` nuevos. La L1 ya lo hacía así; la L2 solo agregó las pruebas (Fase D).
  `REQUEST_CONFLICT` se publica como `LICENSE_SERVER_ERROR` sin reintentar; no puede ocurrir, porque AD-EL POS nunca
  reusa un `request_id` con otro contenido.
- **El `server_time` del desafío** (§8.1, nuevo en la 1.1) es solo orientativo y no va firmado: solo lo lee «Comprobar la
  hora con internet» (§2, «La hora»). Es opcional para el cliente: un servidor 1.0 no lo envía y una forma inválida
  cuenta como ausente.
- **El código comercial** (§8.3, D-13): Go acepta exactamente el `pattern` y el `maxLength` de 256 de `license_key` en
  `contracts/licencias/v1/openapi.yaml` (15 símbolos de `23456789ABCDEFGHJKMNPQRSTUVWXYZ`, en grupos 3-4-4-4 con guiones
  o seguidos, mayúsculas o minúsculas ASCII y solo espacios U+0020 en los extremos) y lo envía normalizado
  («K7M-9R3X-6TVP-8CHD»). El escritorio valida lo mismo al escribirlo (`licenseKeyProblem`) y explica el problema.
- **Transferir** solo después de `ACTIVATION_LIMIT` con `transfer_available: true` y la confirmación de la persona.
- **La consulta en segundo plano** (`worker.go`): la primera entre 1 y 5 minutos después de arrancar y después cada
  24 h ± 1 h; si falla, en 1 hora o lo que pida `Retry-After`. Solo con una activación vigente y nunca en una instalación
  copiada. No bloquea nada. Cada vuelta es una operación nueva (desafío y `request_id` nuevos).
- **Sin internet** (contrato §9): el `.licreq` de `activate` (código opcional), `renew` y `deactivate`, idéntico byte por
  byte a los de `vectors.json`, y el `.lic` que se verifica igual que una respuesta en línea. El `.unlock` (§9.3) tiene su
  propia sección (§2, «El desbloqueo de la hora»).
- Las operaciones en línea corren **después** de confirmar la autenticación (`completeDeferred`): la red nunca retiene
  una conexión de la base ni un lock. El plazo de las rutas `license/*` es de 75 s.

### Los trabajadores

- **El gestor** (`Manager.Run`): cada minuto sube la última hora confiable con el reloj local y la guarda en las dos
  copias (y completa en la base un `.unlock` usado que solo esté en `estado.json`); también al apagar.
- **El vigilante** (`license_monitor.go`): cada 15 s revisa la hora y el estado. Audita cada bloqueo y desbloqueo por la
  hora (`license.clock_blocked` y `license.clock_unblocked`, con las dos fechas) y cada cambio de estado
  (`license.state_changed`), y publica `license.changed` para todas las terminales. Desde la L2 también publica
  `license.changed` cuando la función `cloud` cambia solo por el paso del tiempo (L2-D12), sin auditarlo como cambio de
  estado. Escribe en su propia transacción corta.
- **La consulta diaria** del cliente (arriba).

---

## 2. Lo que decide AD-EL POS

El contrato deja a AD-EL POS estas reglas (§15 del contrato). Son las de las especificaciones (L1 §5 y §6; L2 §2 a §5),
con las decisiones de los avances.

### Los 15 minutos del comandero

- Una terminal que captura sin turno de caja abierto ocupa un **cupo de comandero** (L1-D3 y L1-D13). Es **por
  terminal**: varios meseros con su PIN en una tableta ocupan uno (L1-D2).
- **Cuenta por actividad** (L1-D36): ocupa el cupo durante **15 minutos desde su última captura**, tenga o no una sesión
  vigente. Lo renuevan abrir una cuenta, el borrador, confirmar, modificar lo enviado y el pedido sin conexión; las
  previas solo renuevan si la terminal ya tiene el cupo (L1-D39).
- **Se libera antes**: al cerrarse la última sesión de esa terminal, al abrir turno en ella, cuando cobra o registra
  efectivo y pasa a ser caja (L2-D2), con «Liberar cupo» en Terminales o al revocar la terminal.
- El valor es una constante del backend (`licenseseats.OrderTakerIdle`), no un ajuste de la interfaz.
- **Una actividad con fecha futura** (la hora saltó adelante y se capturó) cuenta como de ahora: se baja a la hora
  actual y vence 15 minutos reales después (L1-D43), **solo con la hora confiable** (L1-D49). Con la hora en «Hora no
  confiable», el «ahora» de Go es el equivocado.

### Los 7 días del aviso

- **7 días antes del vencimiento** de una suscripción o una prueba, el escritorio muestra un aviso al entrar, una vez al
  día, a quien tiene «Administrar la licencia»; los demás ven un indicador discreto. Se cierra con «Entendido» y no vuelve
  ese día, por usuario y en esa computadora (L1-D51).
- **En Tolerancia**, un aviso diario para todos con los días que quedan antes de que se bloquee la captura. En Android,
  un aviso discreto en la barra.
- **Vencida o Revocada**: un aviso fijo con lo que sí y lo que no se puede hacer.
- Go da `days_until_expiry` y `grace_days_remaining` ya calculados con la hora confiable; el umbral de 7 días está en el
  escritorio.

### La hora

- **La regla** (L1 §6.1): la hora de la computadora principal no puede estar más de **10 minutos**
  (`licensing.ClockMargin`) antes de la **última hora confiable**. Se revisa al arrancar, cada 15 s y en cada operación
  protegida, solo en el servidor principal; las terminales usan la hora de Go. Cuándo la hora es «no confiable» lo define
  AD-EL POS (contrato §15).
- **La última hora confiable** solo sube, con lo que cuenta la §5.6 (L1-D15, L1-D44, L1-D45 y L2-D1): el `server_time`
  de una respuesta correcta de activar, transferir, consultar o liberar **con su licencia verificada y aceptada**, el
  `issued_at` de una licencia aceptada, el reloj local cada minuto y cada operación con fecha aceptada. Si falta
  cualquiera de las dos copias, la inicia la última actividad de la auditoría (la semilla, L1-D55).
- **El `server_time` del desafío nunca la toca** (§8.1): ni la sube, ni la baja, ni saca de «Hora no confiable».
  - La especificación de la L2 (§3) pedía quitar también el de las respuestas; el contrato (§5.6 y la guía, §6) lo
    cuenta, así que manda el contrato (L2-D1).
  - El riesgo que queda: una respuesta falsa con una licencia válida (TLS comprometido) podría adelantar la hora y
    detener el restaurante; se arregla con un `.unlock`. Que ninguna hora sin firma entre es una propuesta para la V1.2
    (§6).
- **Solo el `.unlock` la baja** (§5.6: es la única excepción a «el valor más reciente»). Se audita **antes** de
  aplicarse y baja las dos copias (L1-D42); si no se puede guardar, no cambia nada.
- **Una instalación que ya bajó su hora** con «Comprobar la hora con internet» de la L1 (fuente `internet_check`)
  conserva lo que tiene: la etapa no reescribe la hora guardada, y esa fuente se sigue leyendo (especificación L2 §3).
- **«Hora no confiable»** (el estado de la §6 del contrato, B4) es la protección local de la L1 (L1-D1), que hasta la
  0.18.0 se llamaba «Hora del equipo incorrecta». **No es un valor más de `state`** (D-5): sigue siendo `clock.blocked` y
  `SYSTEM_CLOCK_INVALID`, con prioridad sobre el estado de la licencia en la puerta (un séptimo `state` lo mostraría
  como desconocido Android 0.5.0). Se rechaza todo lo que registra con fecha, **también cobrar**; siguen las lecturas,
  los reportes, el historial, los respaldos, la licencia (también importar un `.unlock`), la sesión, el canal de eventos
  y el agente de impresión (L1-D14). Se quita solo en cuanto el reloj se corrige.
- **La pantalla** «Sistema detenido por la fecha y hora de la computadora» se abre sola en la computadora principal, una
  vez por bloqueo, con las dos fechas de Go, por qué se detiene, qué sí se puede hacer y cómo resolverlo: corregir el
  reloj, «Comprobar la hora con internet» y, en el paso 3, «Si la hora de la computadora es correcta y el problema sigue,
  comunícate con soporte.» con «Soporte te enviará un archivo de desbloqueo. Primero corrige la fecha y hora de la
  computadora; después importa el archivo.» y el botón «Importar archivo de desbloqueo». Las terminales muestran un aviso
  fijo y, al registrar, «No se puede registrar: la computadora principal tiene la fecha y hora incorrectas. Avisa al
  encargado.». Los textos visibles de la L1 no cambiaron.
- **La aclaración de la licencia**: «Tu licencia está bien…» solo en Vigente o Tolerancia. Como el estado se calcula con
  la hora confiable (§5.6 del contrato), un salto al futuro también puede poner una suscripción en Tolerancia o Vencida:
  en esos dos estados la pantalla dice que corregir la fecha y hora puede resolver también el aviso de la licencia
  (L1-D58). En Revocada y Sin activar dice que es otro problema.
- **«Comprobar la hora con internet»** (D-9 y L2-D10) **solo compara y avisa**:
  - pide un solo desafío, que no se usa (`refresh` con una activación vigente, `activate` sin ella o en una instalación
    copiada), y lee su `server_time` o, de un servidor 1.0, `expires_at − 300 s`. Ya no hace la consulta completa: no
    instala revisiones ni sube la hora con su respuesta;
  - si no coincide con el reloj (± 10 min): `409 LICENSE_TIME_MISMATCH` con la hora de internet, para corregir el reloj
    a esa hora;
  - si coincide: `200` con `matches: true`, `replaced: false` (siempre, por compatibilidad) y `unlock_required`, que es
    `true` si el sistema sigue detenido. Entonces la pantalla dice que la hora es correcta pero hace falta un archivo de
    desbloqueo; si ya no está detenido, «La hora de esta computadora coincide con la de internet. El sistema ya funciona
    con normalidad.»;
  - conserva el piso firmado: un `server_time` anterior a la emisión de la licencia vigente menos 10 minutos responde
    `502 LICENSE_RESPONSE_INVALID`;
  - cada comprobación se audita como `license.clock_internet_check`, con `success` igual a `matches`.
    `license.clock_corrected` ya no se escribe: solo queda en las auditorías anteriores.
- **Las dos rutas de la hora** (`license/time-check` y `license/time-unlock`) solo van por la escucha local y con
  cualquier sesión: quien esté en la caja debe poder resolverlo. Desde otra terminal, `409 LICENSE_LOCAL_ONLY` (L1-D54).
  Las del desbloqueo de soporte de la L1 (`license/support-request` y `license/support-unlock`) ya no existen: responden
  `404 NOT_FOUND`, como cualquier ruta `license/*` desconocida (R-7).

### La huella del equipo

- Se lee el `IOPlatformUUID` en macOS (`/usr/sbin/ioreg`) y el `MachineGuid` en Windows; se guarda solo su SHA-256 con
  prefijo, en `license-machine.json`, firmado (L1-D10 y L1-D29). Si no se puede leer tras tres intentos, falla cerrada
  con su propio mensaje.
- **Una carpeta de datos que aparece en otra computadora** (huella distinta, registro faltante o alterado) queda como
  copiada: la licencia guardada se ignora sin borrarla y el estado es «Sin activar con datos», o «Sin activar» si la base
  no tiene operaciones (L1-D26), con el mensaje «Esta instalación se copió de otra computadora. Actívala o transfiere la
  licencia.».
- **Qué cuenta como operación** (L1-D25): una fila en `app.restaurant_accounts`, `app.cash_shifts`, `app.payments`,
  `app.inventory_movements` o `app.legacy_sales`.
- **La identidad nueva** (L1-D11): solo en una instalación copiada, en la computadora principal, con «Administrar la
  licencia» y con confirmación (`POST license/identity/regenerate`). Revoca las terminales emparejadas por red, aparta
  `identity/` a `identity-reemplazada-AAAAMMDD-HHMMSS/`, crea `server_id`, certificado, llave de licencias y huella
  nuevos y conserva la última hora confiable. No toca ningún dato. Pide reiniciar el servidor. Desde otra terminal,
  `409 LICENSE_IDENTITY_LOCAL_ONLY` (L1-D56).
- **Un respaldo restaurado en otra computadora** también queda «Sin activar con datos»: la llave y la licencia no viajan
  en el respaldo, así que se activa o se transfiere ahí (§1.1 de la especificación de la L1).

### El desbloqueo de la hora (`.unlock`)

Para un restaurante cuyo reloj ya es correcto pero sigue en «Hora no confiable» porque la última hora confiable quedó en
el futuro. El procedimiento completo, para el propietario y soporte, está en [DESBLOQUEO_SOPORTE.md](DESBLOQUEO_SOPORTE.md).

- **El archivo** (§9.3): lo genera el propietario en el panel de licencias, en el detalle de la licencia, con un motivo.
  Lo firma el servidor de licencias con las mismas llaves que las licencias; vale 24 horas, una sola vez y solo para la
  instalación (`server_id` y llave), la licencia y la activación que tiene aceptadas. Trae exactamente 10 campos: **el
  motivo no viene** (L2-D4), se consulta en el panel por el `unlock_id`.
- **Se importa** solo como archivo (D-6), en la computadora principal y con cualquier sesión: «Importar archivo de
  desbloqueo» en el paso 3 de la pantalla de la hora y en Configuración › Licencia, sección «Desbloqueo de la fecha y
  hora» (con una licencia; no pide «Administrar la licencia»). Rust lo lee con el diálogo nativo (`.unlock`, hasta
  16 KiB) y lo envía a `POST license/time-unlock`; React solo recibe la respuesta de Go. Se esconde sin la capacidad
  `license-unlock-v1`. Se acepta aunque el reloj no esté bloqueado (el contrato lo permite).
- **La verificación** (`VerifyUnlock`, `unlockverify.go`, igual a la referencia): el `typ` `adelpos-unlock+jws`, una
  llave de confianza del entorno y la firma; el contenido exacto con `schema_version` `"1.1"`; el producto; el
  `server_id` y la llave de la instalación; la licencia y la activación de la **licencia aceptada más reciente**; el
  `unlock_id` nunca usado (la unión de las dos copias, leída de la base en cada importación: sin la base no se acepta
  nada); y el **reloj local** (no la hora confiable) dentro de `[issued_at − 10 min, expires_at)`.
- **Una instalación copiada o sin huella** lo rechaza antes de mirar el archivo (D-14): `LICENSE_INSTALLATION_COPIED` o
  `IDENTITY_UNAVAILABLE`, como el desbloqueo de la L1 (L1-D46).
- **Al aceptarlo**: la última hora confiable pasa a su `issued_at`, aunque sea menor, en las dos copias, con la fuente
  `support_unlock` (D-3: la permite la 0028); el bloqueo se vuelve a calcular en ese momento; la licencia no cambia.
- **El orden** (patrón R2-1 de la L1 y L2-D13): se comprueba todo sin cambiar nada; la auditoría `license.time_unlocked`
  (los datos del archivo, el `kid`, el SHA-256, la hora local y la hora confiable anterior y la nueva) se confirma en su
  transacción corta; después se aplica: (1) baja la copia de la hora en la base; (2) `estado.json` se reemplaza en una
  sola escritura con la hora nueva **y** el `unlock_id` usado (el punto de confirmación); (3) la fila de
  `app.license_used_unlocks`, que si falla queda pendiente y la completan `Flush` o `Load`. Ninguna falla ni corte deja
  la hora baja sin el archivo gastado, ni el archivo gastado sin la hora baja. Si la aplicación falla, se audita la misma
  acción con «no se aplicó» y el archivo sigue sin usar. Las importaciones van de una en una.
- **Un rechazo** no gasta nada y se audita como `license.time_unlock_rejected`, con el motivo exacto del verificador.
- **Límite conocido** (L2-D13, como R2-3 de la L1): quien borra `estado.json` **y** vacía `app.license_used_unlocks`, o
  restaura una instantánea completa de la computadora, puede volver a usar un archivo dentro de sus 24 horas; con eso
  solo vuelve a poner la hora en el mismo `issued_at`.

**Lo que se retiró** (especificación L2 §2.2, decisión del propietario): el desbloqueo de soporte de la L1 (L1-D19:
código de solicitud de 24 caracteres y respuesta firmada con una llave de soporte), su herramienta
(`tools/soporte-desbloqueo` y `backend/cmd/soporte-desbloqueo`), la llave pública de soporte embebida, sus rutas y sus
pantallas. Un código o una respuesta de la herramienta vieja ya no se acepta por ningún camino.
`support_retired_test.go` vigila que nada de eso vuelva (también en el servidor compilado) y la entrega comprueba el
`.pkg`. Las acciones `license.support_*` siguen con su nombre en el Registro de movimientos, para leer el historial.

### La función `cloud` («Reportes en línea»)

- **El backend la lee** de la licencia vigente (§4.1): `EvaluateFeature` con el ahora efectivo de la §5.6, así que
  atrasar el reloj no la prolonga. Está activa solo con la licencia vigente o en tolerancia, `features.cloud`, una
  condición bien formada y `ahora < until + grace_days`. Una instalación copiada o sin licencia válida la tiene inactiva.
  **Todavía no se usa para nada más**: el envío de datos a la nube es una etapa futura (especificación L2 §5).
- **API v1**: `license.cloud` = `{active, reason, source, until, grace_days, grace_ends_at}` dentro de `license`, solo en
  `GET license/status` (y en las respuestas de las rutas de la licencia que devuelven el estado), con la capacidad
  `license-cloud-v1` (L2-D12). `reason` es el motivo de la referencia (`active`, `grace`, `license_revoked`,
  `license_expired`, `not_in_features`, `without_terms`, `malformed_terms`, `expired`); los datos de la condición van en
  `null` si la función falta o está mal formada. No está en `auth/me`, `restaurant/state` ni el resumen que lee Android.
- **Configuración › Licencia** muestra «Reportes en línea» (L2-D3 y L2-D5):
  - «Incluido en el plan» si viene del plan (también en su tolerancia);
  - «Agregado activo hasta el …» si es un agregado (o un origen desconocido): hasta su `until` o, en su tolerancia,
    hasta el fin de la tolerancia; «Agregado activo», sin fecha, solo como defensa;
  - «No incluido» si está inactiva por cualquier motivo (sin la función, licencia vencida, revocada o cerrada, función
    vencida o condición mal formada).
- **Un cambio en el panel** llega con «Buscar actualización» o con la consulta diaria, como cualquier cambio de la
  licencia: una revisión nueva. No hay una consulta extra antes del `until` (D-12; la guía, §6.4, la pide solo con ADEL
  POS Cloud vinculado).
- **La «hora no confiable» no la apaga** (L2-D12): la condición 2 de la §4.1 es el estado temporal de la §5.6, no el de
  la §6. La etapa de la nube puede decidir no enviar mientras la hora esté en duda.

---

## 3. Estados y cupos

### Los estados

`licensing.Status` calcula el estado en memoria, sin base ni internet:

1. Sin licencia válida aceptada: **Sin activar** (`not_activated`), o **Sin activar con datos**
   (`not_activated_with_data`) si la base tiene operaciones.
2. Con `license_status: revoked`: **Revocada** (`revoked`), con el motivo (`deactivated`, `transferred` o `revoked`).
3. Si no, la §5.6: **Vigente** (`active`), **Tolerancia** (`grace`) o **Vencida** (`expired`), con
   `ahora_efectivo = máximo(reloj local, última hora confiable)`.

El séptimo estado de la §6 del contrato, **«Hora no confiable»**, no es un valor de `state`: es `clock.blocked` y tiene
prioridad sobre los demás en la puerta (§2, «La hora»).

### Qué se permite en cada estado

La tabla de la §6 del contrato, en `licensing/operations.go`, con una fila por `(método, ruta)`. Una prueba de
completitud la compara con `api.rs`, `openapi.json` y las rutas locales; una escritura que no está en la tabla toma la
fila más restrictiva (solo Vigente y Tolerancia, y con fecha). `TestUntrustedClockColumnOfTheContract` comprueba la
columna «Hora no confiable» operación por operación (Fase D de la L2).

| Operación                                                               | Vigente / Tolerancia      | Vencida / Revocada                      | Sin activar (con o sin datos) | Hora no confiable               |
| ----------------------------------------------------------------------- | ------------------------- | --------------------------------------- | ----------------------------- | ------------------------------- |
| Capturar: abrir cuenta, borrador, enviar, modificar, sin conexión       | Sí, con cupo              | No                                      | No                            | No                              |
| Cobrar, cancelar, descuentos y reorganizar lo capturado                 | Sí (cobrar, con cupo)     | Sí (cobrar, con cupo)                   | No                            | No                              |
| Abrir turno                                                             | Sí, con cupo              | Solo con cuentas pendientes, y con cupo | No                            | No                              |
| Cerrar turno y corte                                                    | Sí                        | Sí                                      | No                            | No                              |
| Cocina y Preparación                                                    | Sí (Preparación con cupo) | Sí                                      | No                            | Mostrar sí; marcar y avanzar no |
| Administración (usuarios, catálogo, configuración, emparejar)           | Sí                        | Sí                                      | No                            | No                              |
| Reportes, historial y respaldos                                         | Sí                        | Sí                                      | Sí                            | Sí                              |
| La licencia, la sesión, las preferencias, «Reiniciar» y liberar un cupo | Sí                        | Sí                                      | Sí                            | Sí                              |
| Importar un desbloqueo de hora (`.unlock`)                              | Sí                        | Sí                                      | No (no hay activación)        | Sí                              |

- **Las reglas firmes** salen de la tabla: la puerta solo rechaza antes de escribir, ningún estado borra datos, cobrar lo
  abierto sigue en Vencida y Revocada, y reportes, historial y respaldos siempre.
- **«Cuentas pendientes de cobro»** (L1-D6): al menos una cuenta abierta con unidades activas.
- **En el arranque** se permiten el asistente (`setup`) y el alta local (`devices/enroll`), solo sin establecimiento y por
  la escucha local.
- **La puerta** (`administration/license_gate.go`) se llama en `Service.dispatch`, antes de las rutas públicas y en
  cuanto se autentica la terminal. **Primero la hora y después el estado.** El cupo se pide después del manejador.
- **Importar un `.unlock`** pasa la puerta en todos los estados (toda ruta `license/*` es la fila de la licencia, sin
  fecha); en «Sin activar» lo rechaza la propia ruta (`not_activated`).

### Los cupos (contrato §7)

| Cupo               | Lo ocupa                                                                                                                                                                                             | Se libera                                                                                                                                                                                     |
| ------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `cash_registers`   | Cada **terminal** que opera como caja sobre el turno activo de su caja física: la que abre el turno, la que captura con él (L1-D3) y, desde la L2, la que cobra o registra efectivo (L2-D2 y L2-D11) | Al cerrar el turno, también desde otra computadora: se liberan todas sus terminales. Desde la L2 también deja de contar al revocar la terminal o cuando ya no está en la caja del turno (D-8) |
| `order_takers`     | La terminal que captura sin turno activo en su caja, durante 15 minutos desde su última captura                                                                                                      | Arriba, «Los 15 minutos del comandero»                                                                                                                                                        |
| `kitchen_displays` | La terminal que entra a Preparación (`POST kitchen/display-mode`, L1-D7 y L1-D28) o una pantalla de cocina Android conectada (K1)                                                                    | Al salir de Preparación, al cerrar esa sesión o con «Liberar cupo»                                                                                                                            |

- **«Operar como caja»** (L2-D2, L2-D11; efecto `licenseseats.CashOperation`): registrar un cobro, devolver, los
  ingresos, retiros y gastos del turno con sus correcciones, los cortes parciales y abrir el cajón a mano, siempre sobre
  el turno activo de la caja de esa terminal. Ocupa el cupo de caja **de esa terminal** aunque el turno o el cajón sean
  compartidos (si ya lo tiene, lo conserva) y deja de ser comandero. Sin turno activo en su caja no pide nada.
- **No piden cupo de caja**: entregar, la precuenta y los documentos, cancelar, descontar y los cargos, anular un
  ajuste, corregir un pago (actúa sobre el turno del pago, desde cualquier terminal), el tipo de cambio, el arqueo y el
  cierre del turno. Una `operation_id` ya registrada tampoco vuelve a pedir cupo.
- **Hasta la 0.18.0** (L1-D3) cobrar y el efectivo nunca pedían cupo. Desde la 0.19.0, con `cash_registers: 1`, **una
  segunda terminal de la misma caja física ya no cobra** mientras la primera tenga su cupo: recibe
  `LICENSE_SEAT_UNAVAILABLE` con `cash_registers`, sin registrar nada (prueba n.º 23 de la guía).
- **La liberación de D-8 se calcula, no se escribe**: la fila de caja cuenta solo mientras la terminal no está revocada
  y sigue en la caja del turno. Terminales no deja cambiar de caja a una terminal con el turno de su caja activo.
  «Liberar cupo» sigue sin liberar la caja.
- **Asignación atómica** (`licenseseats/store.go`, `claim`): con `pg_advisory_xact_lock(7820148311)`, una sola sentencia
  borra lo que ya no está en uso y cuenta lo que sí, con la hora de Go. 7820148311 es siempre el último lock de la
  transacción y, con él tomado, no se publica ningún evento ni se pide otro lock (`CLAUDE.md` §3). Sin cupo, la
  transacción se revierte entera (ni el cobro, ni el movimiento, ni la clave de operación).
- **Una licencia nueva con menos cupos** no interrumpe a nadie: quien ya tiene su cupo lo conserva y solo se impide
  ocupar cupos nuevos hasta quedar dentro del límite.
- **Sin licencia válida**, los tres límites valen 0 y nada que pida cupo procede (falla cerrada). En Vencida o Revocada
  los cupos siguen siendo los de la licencia.
- **El escritorio** muestra los cupos en Configuración › Licencia y en Terminales (la columna «Cupo» y «Liberar cupo» de
  comandero o de cocina, que cierra las sesiones de esa terminal). Las cajas se liberan cerrando el turno o revocando la
  terminal. El mensaje sin cupo de caja dice «No hay cupo de caja libre (1 de 1 en uso): cada terminal que trabaja como
  caja ocupa uno. Usa una terminal que ya sea caja o cierra un turno de caja.»; el `message` de Go y el texto de Android
  no cambiaron (L2-D11: Android no cobra y no cambia de versión).
- `GET devices/sessions-summary` conserva `by_kind` para el escritorio 0.14.0 y agrega `seats` con `in_use` y `limit`
  (L1-D22).
- **Plan básico** (1 caja, 0 comanderos, 0 pantallas de cocina): solo se captura y se cobra en la terminal con el turno
  de caja abierto. Ni tabletas ni Preparación.

**Limitación conocida (L1-D28).** Un escritorio 0.14.0 conectado a un servidor 0.15.0 o posterior entra a Preparación
sin ocupar cupo de cocina, porque el cupo se pide con `POST kitchen/display-mode` y no con la lectura del tablero. Las
versiones mínimas de cliente no cambiaron (L1-D22): cada terminal debe actualizarse para que se respete.

---

## 4. Los códigos de error

### La puerta (todos 409)

Ninguno es un 403: así no quedan como `access.denied` en la auditoría.

| Código                     | Caso                                                                                   | `details`                                                                                                                   |
| -------------------------- | -------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------- |
| `LICENSE_NOT_ACTIVATED`    | Sin activar o Sin activar con datos                                                    | `operation`, `state`, `copied` y `machine_unverified`                                                                       |
| `LICENSE_EXPIRED`          | Vencida (también abrir turno sin cuentas pendientes)                                   | `operation`, `expires_at` y `grace_ended_at`; al abrir turno, `pending_accounts`                                            |
| `LICENSE_REVOKED`          | Revocada                                                                               | `operation` y `reason`; al abrir turno, `pending_accounts`                                                                  |
| `LICENSE_SEAT_UNAVAILABLE` | Sin cupo (desde la L2, también al cobrar o registrar efectivo en otra terminal)        | `seat` (`cash_registers`, `order_takers` o `kitchen_displays`), `in_use` y `limit`                                          |
| `SYSTEM_CLOCK_INVALID`     | «Hora no confiable» (en la L1, «Hora del equipo incorrecta»; no empieza con `LICENSE`) | `blocked`, `local_time`, `last_activity_time`, `margin_minutes`, `timezone`, los dos textos, `license_state` y `license_ok` |

Estos cinco son parte del contrato v1 para clientes (`docs/API_V1.md`, «Licencia: estado, hora del equipo y rechazos» y
«Cupos de la licencia»). Android muestra «La licencia del sistema no permite capturar pedidos. Avisa al encargado.» con
los tres primeros y el mensaje de §5 con el de cupo, con los números de `details`.

### La gestión de la licencia y la hora

| Código                             | HTTP | Caso                                                                                                                                                                                                                      |
| ---------------------------------- | ---- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `LICENSE_KEY_INVALID_FORMAT`       | 400  | El código no cumple el `pattern` y el `maxLength` de `license_key` del contrato (§8.3, L1-D4 y D-13): 15 símbolos de `23456789ABCDEFGHJKMNPQRSTUVWXYZ` en grupos 3-4-4-4                                                  |
| `LICENSE_KEY_NOT_FOUND`            | 404  | `LICENSE_NOT_FOUND` del servidor de licencias                                                                                                                                                                             |
| `LICENSE_SERVER_REVOKED`           | 409  | `REVOKED`: la licencia fue revocada                                                                                                                                                                                       |
| `LICENSE_ACTIVATION_LIMIT`         | 409  | Activa en otra computadora; `details.transfer_available`                                                                                                                                                                  |
| `LICENSE_TRANSFER_LIMIT`           | 409  | Transferencia pendiente: «Comunícate con soporte»                                                                                                                                                                         |
| `LICENSE_INSTALLATION_COPIED`      | 409  | La instalación se copió de otra computadora: primero la identidad nueva (también para importar un `.unlock`)                                                                                                              |
| `LICENSE_NOT_ACTIVATED`            | 409  | Buscar actualización, liberar o pedir `renew`/`deactivate` sin una activación                                                                                                                                             |
| `LICENSE_TIME_MISMATCH`            | 409  | «Comprobar la hora con internet» no coincide; `details.server_time` y su texto                                                                                                                                            |
| `LICENSE_LOCAL_ONLY`               | 409  | Una ruta de la hora (`time-check` o `time-unlock`) desde otra terminal (L1-D54)                                                                                                                                           |
| `LICENSE_IDENTITY_LOCAL_ONLY`      | 409  | La identidad nueva desde otra terminal (L1-D56)                                                                                                                                                                           |
| `IDENTITY_REGENERATION_NOT_NEEDED` | 409  | La identidad nueva en una instalación que no se copió                                                                                                                                                                     |
| `LICENSE_SEAT_NOT_HELD`            | 409  | «Liberar cupo» en una terminal sin cupo de comandero ni de cocina; `details.seats`                                                                                                                                        |
| `LICENSE_SERVER_BUSY`              | 429  | `RATE_LIMITED`; `details.retry_after_seconds`                                                                                                                                                                             |
| `LICENSE_SERVER_ERROR`             | 502  | `INVALID_REQUEST`, `INVALID_PROOF`, `REQUEST_CONFLICT`, `INCOMPATIBLE_SCHEMA` u otra respuesta inesperada; `details.server_code`, nunca el `message`                                                                      |
| `LICENSE_RESPONSE_INVALID`         | 502  | La licencia recibida no pasó la §10 y no se instaló; `details.reason`. También «Comprobar la hora» con un `server_time` anterior a la emisión de la licencia vigente                                                      |
| `LICENSE_SERVER_UNAVAILABLE`       | 503  | Sin conexión, falla temporal o TLS; `details.reason`. La licencia instalada no cambia                                                                                                                                     |
| `LICENSE_STATE_NOT_SAVED`          | 503  | No se pudo guardar la licencia, la hora o un `.unlock`, o no se pudo leer la copia de la base de los `.unlock` usados; no cambió nada                                                                                     |
| `IDENTITY_UNAVAILABLE`             | 503  | Falta la identidad o la llave, o no se pudo comprobar la computadora (`details.reason`)                                                                                                                                   |
| `LICENSE_FILE_INVALID`             | 400  | El `.lic` no vale para esta computadora; `details.reason` es el motivo del verificador (un `.unlock` importado como `.lic`: `invalid_header`)                                                                             |
| `LICENSE_UNLOCK_INVALID`           | 400  | El `.unlock` no vale (D-7, L2-D8 y L2-D13); `details.reason`: `altered`, `untrusted_key`, `other_installation`, `other_license`, `not_activated`, `not_yet_valid` («primero corrige la fecha y hora»), `expired` o `used` |

`SUPPORT_UNLOCK_INVALID` y `SUPPORT_UNLOCK_UNAVAILABLE`, del desbloqueo de soporte de la L1, ya no existen.

Las rutas de la gestión son del escritorio y no son parte del contrato v1 para clientes: están en `API_CONTRACTS.md`,
«Etapa L1», y las de la hora en `docs/API_V1.md` («"Comprobar la hora con internet" desde la etapa L2» e «Importar el
archivo de desbloqueo (`.unlock`) desde la etapa L2»). Los textos de cada código están en
`desktop/src/services/license.ts` y, en Android, en `android-core/model/…/error/LicenseMessages.kt`.

---

## 5. Las herramientas de prueba

**Ninguna prueba automática llama a `licensing.sicrat.com`** (§9.1 de la especificación de la L1 y §7 de la de la L2).
`TestNoAutomatedTestCallsTheRealLicenseServer` busca el nombre en todos los archivos de pruebas del repositorio y en las
configuraciones de ejemplo, y en `test_mode` el cliente rechaza cualquier destino que no sea loopback, empezando por la
dirección compilada (en la bitácora queda `license_server_disabled` con `remote_not_allowed`). Las pruebas usan **solo**
las llaves de `contracts/licencias/v1/fixtures/vectors.json`.

- **Las pruebas de Go**: `vectors_test.go` recorre todos los casos de `vectors.json` (`fixture_version` `"1.1"`), como
  el verificador de referencia: los 67 de la 1.0 y los 109 de la 1.1 (`feature_licenses`, `feature_edge_licenses`,
  `feature_negative_licenses`, los 39 `feature_cases`, `legacy_compatibility`, `unlocks`, los 23 `unlock_cases` y
  `request_conflicts`); los 25 `cloud_charges` solo se cuentan (son del servidor). `licensing/licensingtest` (licencias
  1.1 por omisión, `Claims.Cloud` y `SignUnlock`) y `licenseseats/seatstest` dan gestores, cupos y relojes simulados
  (solo los importan pruebas). Los paquetes de integración `./internal/licensing` y `./internal/licenseseats` están en
  la tupla de `scripts/database.py`.
- **Las ayudas del servidor**, solo con `test_mode` y en una compilación de desarrollo (L1-D25):
  - `ADEL_TEST_LICENSE_TRUST=<ruta de vectors.json>`: confía en las llaves de prueba (también para los `.unlock`);
  - `ADEL_TEST_CLOCK_FILE=<archivo>`: un reloj simulado, con un desfase con formato de duración de Go (`-36h`), que se
    lee cada segundo. Nunca se cambia la hora de la computadora;
  - `ADEL_TEST_LICENSE_CA=<PEM>`: la autoridad del servidor de licencias simulado.
- **`backend/cmd/license-test`**, un programa aparte del servidor, con `ADEL_TEST_MODE=1`:
  - `issue`: firma un `.lic` de prueba para la identidad de un Go temporal (`--identity`), con el tipo, las fechas, el
    plan, los cupos, la revisión y el estado que se pidan. Desde la L2 firma el contenido `"1.1"` con `feature_terms`
    (`--schema-version 1.0` para una 1.0) y la función con `--cloud plan|addon|<origen>`, `--cloud-until` y
    `--cloud-grace-days`. Se importa con `POST license/import`;
  - `unlock` (etapa L2): firma un `.unlock` de prueba para la licencia vigente de esa identidad, con
    `--case valid|other-installation|other-activation|expired|untrusted-key|altered|invalid-content`, `--issued-at`,
    `--expires-at` y `--unlock-id`. Se importa con `POST license/time-unlock`;
  - `server`: un servidor de licencias simulado, con TLS y solo en loopback, que cumple la API del contrato v1.1.1
    (también `REQUEST_CONFLICT` antes de verificar la prueba y el `server_time` del desafío). El primer grupo del
    código comercial decide el comportamiento (`PRP` perpetua 3/3/3, `BSC` plan básico, `MNS` mensual, `GRC` en
    tolerancia, `VNC` vencida, `ACT` activa en otra computadora…), y `/_prueba/*` controla el siguiente error, la hora,
    una revocación o una renovación; desde la L2, `/_prueba/hora-desafio` mueve, fija u omite el `server_time` de los
    desafíos y `/_prueba/nube` agrega, cambia o quita la función `cloud` como el panel. Son códigos inventados del
    simulador, no licencias reales.
  - Nunca llega a un instalador: sus fuentes llevan `//go:build !adelpos_production`, `guard_test.go` comprueba que el
    servidor no depende de ella y que los guiones de los instaladores solo compilan el servidor, y nunca se compila en
    `bin/` (L1-D51). Opciones y ejemplos: el avance de la L1, Fase B, y el de la L2, Fase A («Guía de uso»).
- **Playwright** (L1-D51): `installDriver` (`desktop/e2e/native-driver.ts`) activa cada base nueva del Go temporal con
  una perpetua de prueba de 20 cupos de cada tipo, firmada con `license-test issue`. Es **el único lugar** donde las
  pruebas activan. Las especificaciones de las etapas (`workflow-stagel1-*` y, desde la L2, `workflow-stagez-l2-clock`,
  `-unlock`, `-cloud` y `-cash-seat`) cambian la licencia y la hora y, al terminar, dejan esa misma licencia y el reloj en
  la hora real. Las de la hora de la L2 solo mueven el reloj del Go compartido hacia atrás (L2-D10).
  - `scripts/browser-tests.py` arranca el simulador en 8189 y un tercer Go temporal sin activar en 8187 (solo para
    `workflow-stagel1-activation`). `scripts/windows/dev.mjs` solo pasa la confianza en las llaves de prueba (L1-D52).
  - En el arnés aislado de las etapas, `ISO_LICENSE_SIM=1` hace lo mismo, con `ISO_LICENSE_PORT` y
    `ISO_UNLICENSED_PORT`. **Sin `ISO_LICENSE_SIM=1`, el Go temporal no se activa y todas las especificaciones fallan.**
- **Android** pone el estado del Go temporal con `license-test issue` y `license/import` desde la computadora principal
  (`android/CLAUDE.md`).
- **La herramienta vieja de soporte** solo aparece en las pruebas que comprueban que ya no se acepta
  (`support_retired_test.go`, `unlockverify_test.go`), con una llave de soporte generada en la prueba: la privada de
  desarrollo de `~/.adel-pos-dev/soporte/` nunca está en las pruebas y ya no se usa.

Las pruebas contra `licensing.sicrat.com` (Fase G de la L1 y Fase F de la L2, con las licencias de prueba y, en la L2,
el `.unlock` y la función `cloud` generados por el propietario en el panel) se hicieron a mano, con instancias de
desarrollo separadas y `ADEL_LICENSE_ALLOW_REMOTE=1`. No son una prueba automática. En la Fase F de la L2 se comprobó
que el defecto G-1 de la L1 (L1-D40) ya está corregido en el servidor v1.1.1.

---

## 6. Propuestas para el contrato

**Lo que entró en la v1.1** (Anexo B del contrato), de las propuestas de la L1:

- la columna «Hora no confiable» de la §6, que también impide cobrar (L1-D1 → B4);
- el cupo de comandero por terminal y el de caja por terminal, también con turno compartido (L1-D2 y L1-D3 → B6);
- el formato del código comercial (L1-D4 → B7);
- el `server_time` orientativo en el desafío (L1-D5 y L1-D53 → B8);
- el defecto G-1: `REQUEST_CONFLICT` antes de verificar la prueba (L1-D40 → B9);
- el desbloqueo de la hora en el panel del servidor de licencias, con el `.unlock` (→ B5).

**Lo que no entró** y sigue propuesto:

- que el contenido firmado rechace claves repetidas y datos después del objeto (L1-D33);
- las sesiones emitidas durante un salto del reloj conservan su vencimiento largo (L1-D50).

**Para la V1.2**, de la etapa L2:

- que ninguna hora sin firma alimente la última hora confiable, tampoco el `server_time` de las respuestas (L2-D1: la
  especificación de la L2 lo pedía y la §5.6 lo cuenta);
- qué hacer con una llave de firma comprometida ([ROTAR_LLAVES.md](ROTAR_LLAVES.md), «Retirar una llave»).
