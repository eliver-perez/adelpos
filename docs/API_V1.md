# API v1 para clientes · Etapa 9G

Contrato de la API que usan la aplicación de escritorio y las terminales y la **aplicación Android de meseros**
(carpeta `android/`, etapa A1). Fase D de la etapa 9G (§5 de [etapas/ETAPA_9G.md](etapas/ETAPA_9G.md)); la etapa A1
agregó la versión mínima por tipo de cliente, la entrada con PIN y la credencial de envío
([etapas/ETAPA_A1_ANDROID.md](etapas/ETAPA_A1_ANDROID.md), §3) y, para el modo Mesero (§6–§8), las mesas, cancelar y
modificar unidades, el evento de preparación, el motivo de una cuenta que ya no está abierta, el borrador en el pedido
sin conexión y el cursor de eventos de la recuperación (ver «Modo Mesero»). La etapa A2
([etapas/ETAPA_A2_ANDROID.md](etapas/ETAPA_A2_ANDROID.md)) agregó **Para llevar** (servidor 0.13.0, ver «Para llevar») e
**imprimir la precuenta** desde el dispositivo en su impresora (esquema 26, ver «Imprimir la precuenta») y los
**avisos de platillos listos** (ver «Avisos de platillos listos»). La etapa K1
([etapas/ETAPA_K1_KDS_ANDROID_v3.md](etapas/ETAPA_K1_KDS_ANDROID_v3.md)) agregó la **pantalla de cocina para Android**
(servidor 0.16.0, esquema 29, ver «Pantalla de cocina»). La etapa K1.1
([etapas/ETAPA_K1_1_COCINA_AJUSTES.md](etapas/ETAPA_K1_1_COCINA_AJUSTES.md)) agregó la **cobertura del enrutamiento**,
**«Productos sin ruta»** y los dos 409 del panel de cocina (servidor 0.17.0, esquema 30, ver «Configuración guiada de
cocina»). La etapa M1 ([etapas/ETAPA_M1_MESAS.md](etapas/ETAPA_M1_MESAS.md)) agregó las **uniones de mesas y las mesas
divisibles**, `preparation_required` y quitar la hora que envía a cocina (servidor 0.18.0, esquema 31, ver «Uniones de
mesas y mesas divisibles · etapa M1»). La etapa L2 ([etapas/ETAPA_L2_LICENCIAS_V1_1.md](etapas/ETAPA_L2_LICENCIAS_V1_1.md))
adoptó el contrato de licencias v1.1.1: **`license.cloud`** («Reportes en línea») en `getLicenseStatus`, el cupo de caja
también al cobrar en otra terminal del mismo turno y, solo para el escritorio, el archivo de desbloqueo `.unlock` y
«Comprobar la hora con internet» que solo avisa (servidor 0.19.0, esquema 32, ver «"Reportes en línea": la función
`cloud` de la licencia (etapa L2, Fase E)» y «Licencia: estado, hora del equipo y rechazos»). La etapa N1
([etapas/ETAPA_N1_NUBE_ENVIO.md](etapas/ETAPA_N1_NUBE_ENVIO.md)) agregó, solo para el escritorio, las rutas `cloud/*`
para vincular la sucursal con ADEL POS Cloud, ver el estado del envío, desconectarla y empezar una época nueva por
indicación de soporte (servidor 0.20.0, esquema 33, ver «"Reportes en línea": vincular, estado del envío y desconectar
(etapa N1, Fase E)»); cómo está hecho el envío está en [nube/ENVIO.md](nube/ENVIO.md). La etapa N2
([etapas/ETAPA_N2_NUBE_PANTALLA.md](etapas/ETAPA_N2_NUBE_PANTALLA.md)) agregó a esas rutas, para la pantalla
Configuración › Reportes en línea, la versión del aviso aceptado (`notice_version`, obligatoria y auditada) y el último
corte de control comparado (`checkpoint`), con la misma capacidad `cloud-link-v1` (esquema 34). La etapa N3
([etapas/ETAPA_N3_NUBE_CONEXION_AUTOMATICA.md](etapas/ETAPA_N3_NUBE_CONEXION_AUTOMATICA.md)) agregó la **conexión
automática** del contrato de la nube 1.1.0: la consulta (`cloud/auto-check`), vincular sin clave (`cloud/auto-link`) y
desconectar la vinculación de esta computadora en otra sucursal (`cloud/unlink` con `elsewhere`), con la capacidad
`cloud-auto-link-v1` (servidor 0.22.0, esquema 35, ver «"Reportes en línea": la conexión automática (etapa N3)»). La
etapa N3.1 ([etapas/ETAPA_N3_1_NUBE_BRANCH_ID.md](etapas/ETAPA_N3_1_NUBE_BRANCH_ID.md)) adoptó el contrato de la nube
1.1.1: la consulta trae el `branch_id` de la sucursal y `cloud/auto-link` confirma el destino por él (servidor 0.22.1,
esquema 35 sin cambio, la misma capacidad).

- **Contrato OpenAPI 3.1**: [`backend/internal/apicontract/openapi.json`](../backend/internal/apicontract/openapi.json)
  es la fuente. El servidor lo publica en `GET /api/v1/openapi.json` (sin sesión) y está incrustado en el binario.
- **Pruebas de contrato**: `internal/apicontract` comprueba la estructura del documento y que este archivo explique
  cada operación (pruebas unitarias) y, contra PostgreSQL, recorre cada operación documentada con el servidor real y
  valida cada cuerpo enviado y cada respuesta contra su esquema (`TestContractV1`, integración). Un cambio que rompa
  la v1 —una ruta que desaparece o cambia de estado, una propiedad obligatoria que se quita o cambia de tipo— hace
  fallar las pruebas.
- Para ampliar el contrato: documentar la operación en `openapi.json`, explicarla aquí (con su `operationId` y su
  ruta) y agregar su paso en el recorrido de `contract_integration_test.go`. Agregar propiedades a una respuesta no
  rompe la v1 (los esquemas no prohíben propiedades nuevas); quitar o cambiar una obligatoria sí.

## Reglas para cualquier cliente

1. **Go es la única autoridad** de precios, impuestos, permisos y estados. El cliente muestra lo que devuelve el
   servidor y nunca decide una regla de negocio. Los importes viajan como cadenas decimales con dos decimales
   (`"130.00"`, IVA incluido); nunca como números de punto flotante.
2. **Identificación del cliente**: cada petición lleva `X-Client-Version` (la versión de la aplicación,
   `MAJOR.MINOR.PATCH`) y `X-Client-Kind` (`desktop`, `android` o, desde la etapa K1, `kitchen`). Si la versión es
   anterior a la mínima **de su tipo de cliente** (`min_client_versions` de `getVersion`, desde la etapa A1: `desktop`
   0.10.0 y `android` 0.1.0, porque la aplicación Android numera sus versiones aparte; desde la etapa K1, `kitchen`
   0.1.0, la aplicación de cocina), las rutas de la aplicación responden **426
   `CLIENT_UPDATE_REQUIRED`** («Actualiza esta terminal») con `details.min_client_version` (la mínima de ese tipo).
   Sin `X-Client-Kind` se exige la general, `min_client_version`, que es la del escritorio y se conserva para los
   clientes que solo leen esa propiedad. **Por la escucha de red** (HTTPS, la única que usan las terminales y
   el teléfono) `X-Client-Version` es **obligatoria**: sin ella la respuesta también es 426 (fase C; todo cliente que
   llega por la red es de la 9G o posterior). Por la escucha local de la computadora principal una petición sin
   `X-Client-Version` se acepta como «cliente sin identificar» (herramientas, pruebas automáticas y aplicaciones
   anteriores a la 9G, que solo existen en esa computadora). Con la credencial de un dispositivo, `X-Client-Kind` debe
   coincidir con el tipo con que se emparejó (`android` en un teléfono o tableta de meseros, `desktop` en una terminal
   de escritorio y, desde la etapa K1, `kitchen` en una pantalla de cocina; etapa A1, revisión R3): si no, **400
   `CLIENT_KIND_MISMATCH`**, para que nadie tome la mínima de otro tipo de cliente. Una versión o un tipo que el
   servidor no reconoce es 400
   (`CLIENT_VERSION_INVALID`, `CLIENT_KIND_INVALID`).
3. **Servidor más viejo que el cliente**: el cliente lee `GET /api/v1/version` (siempre responde, sin sesión ni
   cabeceras) y compara `server_version` con la versión mínima de servidor que necesita (en el escritorio,
   `min_server_version` de `config/product.json`); si es menor, avisa «Actualiza el servidor» en lugar de fallar en
   cada operación. `capabilities` dice qué funciones existen (`catalog-sync-v1`, `catalog-sold-out`,
   `offline-orders-v1`, `state-recovery-v1`, `client-version-check`, `openapi-v1`…; desde la etapa A1,
   `client-versions-by-kind`, `waiter-pin-v1` (entrada con PIN, credencial de envío y su administración) y
   `waiter-mode-v1` (lo del modo Mesero de la sección «Modo Mesero»); desde la etapa A2, `takeaway-v1` (lo de la
   sección «Para llevar»), `device-precheck-printer-v1` (lo de «Imprimir la precuenta») y `ready-alerts-v1` (lo de
   «Avisos de platillos listos»); desde la etapa A3, `permission-groups-v1`, que solo usa el escritorio (permisos
   agrupados y roles de fábrica, `API_CONTRACTS.md`); desde la etapa L1, `license-v1` (lo de la sección «Licencia del
   servidor principal»); desde la etapa K1, `kitchen-display-v1` (lo de la sección «Pantalla de cocina»); desde la
   etapa K1.1, `kitchen-coverage-v1` (lo de «Configuración guiada de cocina», que solo usa el escritorio); desde la
   etapa M1, `table-unions-v1` (lo de «Uniones de mesas y mesas divisibles · etapa M1»); desde la etapa L2,
   `license-unlock-v1` («Importar el archivo de desbloqueo (`.unlock`) desde la etapa L2», solo del escritorio en la
   computadora principal) y `license-cloud-v1` (`license.cloud` de «"Reportes en línea": la función `cloud` de la
   licencia»); desde la etapa N1, `cloud-link-v1` (las rutas `cloud/*` de «"Reportes en línea": vincular, estado del
   envío y desconectar», solo del escritorio; desde la N2, con `notice_version` y `checkpoint`); desde la etapa N3,
   `cloud-auto-link-v1` (la conexión automática de «"Reportes en línea": la conexión automática (etapa N3)», solo del
   escritorio)). La aplicación
   Android 0.1.0 exige un servidor 0.12.0 o posterior; el escritorio 0.12.0 sigue
   funcionando con un servidor 0.11.0 y solo muestra lo del PIN si el servidor anuncia `waiter-pin-v1`. La aplicación de
   cocina 0.1.0 exige `kitchen-display-v1` (servidor 0.16.0); el escritorio esconde lo de las pantallas de cocina si el
   servidor no la anuncia.
4. **Credenciales**: la terminal (o el teléfono) emparejada envía `X-Device-ID` y `X-Device-Token`; con sesión,
   además `Authorization: Bearer <token>` (desde la etapa A1, en `submitOfflineOrder` el teléfono puede enviar en su
   lugar la credencial de envío del mesero, `X-Offline-Credential`; ver «Entrada con PIN y credencial de envío»). Los tokens se guardan en el almacén seguro del sistema. Go valida terminal,
   sesión y permisos en cada petición. **Una sesión activa por usuario y por dispositivo** (desde la etapa 9H, decisión
   del propietario; en la 9G era una sola por usuario en todo el sistema, decisión D9): el mismo usuario puede tener
   sesión a la vez en varios dispositivos (por ejemplo, una caja y un teléfono). Iniciar sesión **de nuevo en el mismo
   dispositivo** cierra la sesión anterior de ese dispositivo (`SESSION_REPLACED`); en otro dispositivo, no. Cerrar
   sesión cierra solo la de ese dispositivo; cambiar la contraseña, revocar el dispositivo, desactivar al usuario o el
   restablecimiento de soporte siguen cerrando las suyas como antes (`SESSION_REVOKED`; revocar el dispositivo,
   `DEVICE_REVOKED`). Lo que depende del dispositivo sigue siendo de cada uno: su caja física y el turno de caja, la
   pantalla de inicio, las estaciones de cocina que ve, el canal de eventos (hasta 2 conexiones por dispositivo) y
   `restaurant/state`. «Sesiones activas por tipo de terminal» (`devices/sessions-summary`, de administración, fuera de
   este contrato) cuenta sesiones, no usuarios.
5. **Errores**: `{"error": {"code", "message", "request_id", "details"?}}`. `message` está en español para mostrarse
   tal cual; el cliente decide por `code`. 401 `DEVICE_*` / `SESSION_*` borra la sesión (y con `DEVICE_REVOKED` o
   `DEVICE_REQUIRED`, la credencial de la terminal: hay que emparejar otra vez).
6. **Idempotencia** (§5.2): ver abajo. Toda escritura de pedidos, cuentas, cocina, cobros y «Agotado» lleva
   `operation_id`.

## Operaciones

| `operationId`                       | Método y ruta (bajo `/api/v1`)                                | Para qué                                                                       |
| ----------------------------------- | ------------------------------------------------------------- | ------------------------------------------------------------------------------ |
| `getVersion`                        | `GET /version`                                                | Versión del servidor, `min_client_version`, tipos de cliente y funciones.      |
| `getReadiness`                      | `GET /health/ready`                                           | Servidor y base de datos listos (200) o no (503).                              |
| `getOpenAPI`                        | `GET /openapi.json`                                           | Este contrato.                                                                 |
| `login`                             | `POST /auth/login`                                            | Iniciar sesión en una terminal emparejada.                                     |
| `logout`                            | `POST /auth/logout`                                           | Cerrar la sesión.                                                              |
| `getIdentity`                       | `GET /auth/me`                                                | Usuario, permisos vigentes, preferencias, terminal y establecimiento.          |
| `listPinUsers`                      | `GET /auth/pin-users`                                         | Meseros que pueden entrar con PIN en el dispositivo (sin sesión, etapa A1).    |
| `pinLogin`                          | `POST /auth/pin-login`                                        | Entrar con PIN: sesión y credencial de envío (etapa A1).                       |
| `streamEvents`                      | `GET /events`                                                 | Eventos en tiempo real (SSE).                                                  |
| `getReadyAlerts`                    | `GET /ready-alerts`                                           | Avisos de platillos listos desde un cursor (credencial del dispositivo, A2).   |
| `streamReadyAlerts`                 | `GET /ready-alerts/stream`                                    | Canal SSE de los avisos de platillos listos (credencial del dispositivo, A2).  |
| `getCatalogSync`                    | `GET /catalog/sync`                                           | Catálogo descargable completo o «solo cambios desde la versión X».             |
| `listCatalogProducts`               | `GET /catalog/products`                                       | Productos para la captura con disponibilidad, «Agotado» y precio de una lista. |
| `getCatalogImage`                   | `GET /catalog/images/{id}`                                    | Imagen en JSON base64 (la usa el escritorio).                                  |
| `getCatalogImageContent`            | `GET /catalog/images/{id}/content`                            | Imagen binaria con `ETag` (304 con `If-None-Match`).                           |
| `setProductSoldOut`                 | `POST /catalog/products/{id}/sold-out`                        | «Agotado» y «Disponible otra vez».                                             |
| `getRecoveryState`                  | `GET /restaurant/state`                                       | Estado al reconectar: permisos, mesas, cuentas, preparación y cursor.          |
| `getRestaurantOverview`             | `GET /restaurant/overview`                                    | Áreas, mesas (lista y mapa) y umbrales de tiempo (etapa A1).                   |
| `listAccounts`                      | `GET /restaurant/accounts`                                    | Cuentas con sus estados.                                                       |
| `openAccount`                       | `POST /restaurant/accounts`                                   | Abrir una cuenta con su primer producto.                                       |
| `getAccount`                        | `GET /restaurant/accounts/{id}`                               | Cuenta con su borrador y sus partidas confirmadas.                             |
| `saveDraft`                         | `PUT /restaurant/accounts/{id}/draft`                         | Guardar el borrador.                                                           |
| `previewDraft`                      | `GET /restaurant/accounts/{id}/preview`                       | Calcular el borrador y obtener su huella.                                      |
| `confirmDraft`                      | `POST /restaurant/accounts/{id}/confirm`                      | Confirmar (enviar a cocina) el borrador.                                       |
| `cancelUnits`                       | `POST /restaurant/accounts/{id}/cancel`                       | Cancelar unidades enviadas, con motivo (etapa A1 en el contrato).              |
| `previewEdit`                       | `POST /restaurant/accounts/{id}/edit-preview`                 | Calcular la modificación de una partida enviada y su huella.                   |
| `editUnits`                         | `POST /restaurant/accounts/{id}/edit`                         | Modificar una partida enviada, con motivo.                                     |
| `updateTakeawayCustomer`            | `POST /restaurant/accounts/{id}/customer`                     | Nombre del cliente y teléfono de un pedido para llevar (etapa A2).             |
| `discardAccount`                    | `POST /restaurant/accounts/{id}/discard`                      | Descartar sin motivo una cuenta vacía (etapa A3 en el contrato).               |
| `submitOfflineOrder`                | `POST /restaurant/offline-orders`                             | Pedido capturado sin conexión (Android; con sesión o credencial de envío).     |
| `printPrecheck`                     | `POST /payments/accounts/{id}/precheck/print`                 | Imprimir la precuenta (etapa A2 en el contrato).                               |
| `getDocumentStatus`                 | `GET /payments/accounts/{id}/documents/status`                | Estado de impresión de una precuenta, sin importes (etapa A2).                 |
| `retryDocument`                     | `POST /payments/accounts/{id}/documents/retry`                | Reintentar sin motivo una precuenta que no salió (etapa A2 en el contrato).    |
| `deliverTakeaway`                   | `POST /payments/accounts/{id}/deliver`                        | Marcar entregado un pedido para llevar ya pagado (etapa A2 en el contrato).    |
| `createPairingRequest`              | `POST /pairing/requests`                                      | Pedir un código de emparejamiento (sin credencial).                            |
| `revealPairingNonce`                | `POST /pairing/requests/{id}/reveal`                          | Revelar el número de la terminal después de recibir el del servidor.           |
| `getPairingRequest`                 | `GET /pairing/requests/{id}`                                  | Consultar si la computadora principal ya aprobó el código.                     |
| `renamePairingRequest`              | `POST /pairing/requests/{id}/name`                            | Corregir el nombre propuesto mientras espera.                                  |
| `cancelPairingRequest`              | `POST /pairing/requests/{id}/cancel`                          | Dejar de esperar la aprobación.                                                |
| `claimPairingCredential`            | `POST /pairing/requests/{id}/claim`                           | Recibir una sola vez la credencial de la terminal.                             |
| `getLicenseStatus`                  | `GET /license/status`                                         | Estado de la licencia del servidor principal (etapa L1; también sin sesión).   |
| `setKitchenDisplayMode`             | `POST /kitchen/display-mode`                                  | Entrar o salir de Preparación: ocupa o libera el cupo de cocina (etapa L1).    |
| `connectKitchenDisplay`             | `POST /kitchen-display/connect`                               | Pantalla de cocina: ocupar su cupo y leer su configuración (etapa K1).         |
| `getKitchenDisplayOrders`           | `GET /kitchen-display/orders`                                 | Pantalla de cocina: tarjetas, configuración, licencia y cursor (etapa K1).     |
| `markKitchenDisplayItemsReady`      | `POST /kitchen-display/items/ready`                           | Pantalla de cocina: marcar platillos como listos (etapa K1).                   |
| `markKitchenDisplayOrderReady`      | `POST /kitchen-display/orders/ready`                          | Pantalla de cocina: marcar el pedido completo como listo (etapa K1).           |
| `getKitchenDisplayRecent`           | `GET /kitchen-display/recent`                                 | Pantalla de cocina: lo marcado en los últimos 30 minutos (etapa K1).           |
| `recoverKitchenDisplayItems`        | `POST /kitchen-display/recover`                               | Pantalla de cocina: regresar lo marcado por error (etapa K1).                  |
| `acknowledgeKitchenDisplayReceipts` | `POST /kitchen-display/receipts`                              | Pantalla de cocina: confirmar que ya muestra unas comandas (etapa K1).         |
| `checkKitchenDisplaySettingsAccess` | `POST /kitchen-display/settings-access`                       | Pantalla de cocina: contraseña de un administrador para los ajustes (K1).      |
| `unpairKitchenDisplay`              | `POST /kitchen-display/unpair`                                | Pantalla de cocina: «Volver a emparejar», se revoca y suelta su cupo (K1).     |
| `getKitchenCoverage`                | `GET /kitchen/coverage`                                       | Qué llega a cada estación y pantalla, lo sin ruta y sus avisos (etapa K1.1).   |
| `saveKitchenUnrouted`               | `PUT /kitchen/unrouted`                                       | Guardar «Productos sin ruta» (etapa K1.1).                                     |
| `releaseKitchenOrder`               | `POST /kitchen/releases/{id}/release`                         | «Enviar a cocina ahora» un pedido pendiente (etapa K1.1 en el contrato).       |
| `retryKitchenChange`                | `POST /kitchen/changes/{event_id}/retry`                      | «Volver a avisar» un cambio pendiente (etapa K1.1 en el contrato).             |
| `getKitchenBoard`                   | `GET /kitchen/board`                                          | Preparación y «Por enviar a cocina» (etapa K1.1 en el contrato).               |
| `previewTableUnion`                 | `POST /restaurant/table-unions/preview`                       | Nombre, capacidad y problemas de una unión de mesas, sin escribir (etapa M1).  |
| `createTableUnion`                  | `POST /restaurant/table-unions`                               | Unir mesas desde una mesa ocupada (etapa M1).                                  |
| `addTableToUnion`                   | `POST /restaurant/table-unions/{id}/tables`                   | Agregar una mesa libre a una unión (etapa M1).                                 |
| `removeTableFromUnion`              | `POST /restaurant/table-unions/{id}/tables/{table_id}/remove` | Quitar una mesa de una unión (etapa M1).                                       |
| `getTableUnion`                     | `GET /restaurant/table-unions/{id}`                           | Una unión (también deshecha) con sus mesas y su historial (etapa M1).          |
| `createTableGroup`                  | `POST /restaurant/table-groups`                               | Crear una mesa divisible (grupo predefinido; etapa M1).                        |
| `updateTableGroup`                  | `PATCH /restaurant/table-groups/{id}`                         | Cambiar o quitar una mesa divisible (etapa M1).                                |

## Encontrar el servidor y emparejarse (fases B y C)

1. **Buscar** (fase C): el servidor se anuncia en la red local por mDNS/DNS-SD como `_adelpos._tcp` (dominio
   `local`). El nombre de la instancia es legible («Fonda Doña Ñeli — Mac de caja», hasta 63 bytes UTF-8) y el TXT
   lleva `txtvers=1`, `server_id` (UUID), `api=v1`, `port` (el de la escucha HTTPS, 8443 por omisión) y `fp` (los
   primeros 8 bytes de la huella SPKI en hexadecimal). El cliente hace una consulta PTR de una sola vez desde un puerto
   efímero a `224.0.0.251:5353` y lee las respuestas unicast (PTR, y en los adicionales SRV, TXT y A); elige por
   `server_id`, nunca por el nombre. Si la red bloquea el descubrimiento, el usuario escribe la dirección (IP privada o
   nombre `.local`; el puerto por omisión es 8443). El anuncio no es una prueba de identidad: solo da la dirección.
2. **Emparejar** (fase B): HTTPS a esa dirección. El cliente fija la huella SPKI (SHA-256 de la llave pública del
   certificado) del primer certificado que ve, comprueba que su prefijo coincide con `fp` si vino de la búsqueda e
   ignora nombre, IP, cadena y vigencia del certificado. `createPairingRequest` con el compromiso
   `SHA-256(nT)` de su número aleatorio de 32 bytes → `server_nonce` (nS), `pairing_secret` (para las demás llamadas,
   en `X-Pairing-Secret`) y vencimiento a 5 minutos. Después `revealPairingNonce` con nT. El código de 6 dígitos que
   muestra el teléfono es `SHA-256(huella ‖ nT ‖ nS ‖ id de la solicitud en 16 bytes)`, primeros 8 bytes big-endian
   módulo 10⁶ (vector de prueba en `administration/pairing_test.go`: `166101`). `createPairingRequest` dice el tipo de
   dispositivo, `device_kind` (`desktop`, `android` o, desde la etapa K1, `kitchen`), que debe coincidir con
   `X-Client-Kind` cuando llega la cabecera (400 `CLIENT_KIND_MISMATCH`, K1-D29).
3. Un administrador escribe ese código en la computadora principal (Sistema › Terminales; solo ahí se aprueba). El
   cliente consulta `getPairingRequest` cada 2 s; con `approved`, `claimPairingCredential` entrega una sola vez
   `device_id` y `device_token`, que se guardan en el almacén seguro junto con `server_id` y la huella.
4. **Desde entonces** el cliente solo se conecta a un servidor que presente esa huella. Si no logra conectar con la
   última dirección (cambio de IP por DHCP), vuelve a buscar por `server_id`, se conecta a la dirección nueva
   comprobando la huella completa (sin emparejarse de nuevo) y la guarda como última dirección. Un servidor con el
   mismo nombre o `server_id` pero otra huella nunca se acepta. Errores del emparejamiento: `PAIRING_*` (por ejemplo
   `PAIRING_EXPIRED`, `PAIRING_REJECTED`, `PAIRING_ALREADY_CLAIMED`, 429 `PAIRING_RATE_LIMITED` y `PAIRING_LIMIT_REACHED`); detalle en
   [API_CONTRACTS.md](../API_CONTRACTS.md), «Etapa 9G · emparejamiento de terminales».

## Sesión y recuperación del estado

1. `getVersion` → si `server_version` es menor que lo que necesita la aplicación, avisar «Actualiza el servidor».
2. `login` con usuario y contraseña → token de sesión (12 h). `getIdentity` da los permisos vigentes.
3. Al reconectar después de perder la red, **`getRecoveryState`** (`GET /restaurant/state`) es la garantía: no se
   depende de haber recibido todos los eventos. Responde a cualquier sesión válida, aunque el usuario ya no pueda
   consultar cuentas, para que el cliente sepa qué permisos perdió:
   - `user.permissions`: permisos vigentes (leídos de PostgreSQL en esa petición);
   - `terminal`: la terminal (una terminal revocada no llega aquí: 401 `DEVICE_REVOKED`); desde la etapa A2, con
     `precheck_printer_id` y `precheck_printer` (`{id, name, terminal_name}` o `null`), la impresora de precuentas del
     dispositivo (ver «Imprimir la precuenta»), y `ready_alerts_enabled`, `ready_alerts_sound` y
     `ready_alerts_vibration` (ver «Avisos de platillos listos»);
   - `catalog_version` y `catalog_epoch`: si la época es otra, descargar todo; si no y la versión es mayor que la del
     catálogo guardado, descargar los cambios;
   - `tables` (con `restaurant.tables.read`) con su estado (`free`, `occupied`, `awaiting_payment`,
     `partial_payment`, `out_of_service`) y `accounts` (con `accounts.read`; las de para llevar con `takeaway.read`):
     cuentas abiertas con su **revisión** y sus estados de preparación, pago y entrega. Sin el permiso, la lista es
     `null`;
   - `event_cursor` (desde la etapa A1): el cursor del canal de eventos **en el momento de la lectura**. Go lo lee con
     el lock de la operación ya tomado y antes que las mesas y las cuentas, así que ningún cambio de cuentas, cocina o
     cobros queda entre el cursor y el estado. El cliente abre `streamEvents` con `?after=<event_cursor>` y no pierde
     nada; a lo más recibe un evento de algo que ya ve (y vuelve a leer de más).
4. `streamEvents` (`GET /events`, con `events.read`): mensajes «changes» cada 750 ms con `cursor`, `reset` y
   `events` (tipo, ámbito y agregado, nunca importes). El flujo dura 30 s; el cliente se reconecta con
   `?after=<cursor>` (o `Last-Event-ID`). **Ese fin a los 30 s es normal y no es una falla** (etapa K1, K1-D10): Go lo
   renueva a propósito para volver a revisar sesión, permisos y estaciones, y el cliente vuelve a abrir el canal al
   momento desde su cursor, sin avisar nada ni esperar. Solo cuenta como falla no conectar, no recibir la respuesta, un
   cuerpo cortado, un canal sin mensajes durante varios segundos (Go manda uno cada 750 ms), un 5xx o `interrupted`.
   Fuera de la ventana de 5000 eventos llega `reset: true` y el cliente vuelve a
   consultar todo. Desde la 9G existe el ámbito **`catalog`**: `catalog.changed` (cualquier cambio del catálogo),
   `catalog.product.sold_out` y `catalog.product.available` (con el producto como agregado). Desde la etapa A1,
   **`restaurant.account.preparation_changed`** (ver «Estados de preparación»). Un cliente ignora los tipos que no
   conoce.
5. **Orden recomendado al volver de segundo plano o recuperar la red** (etapa A1): `getVersion` → `getRecoveryState`
   (permisos, terminal, mesas, cuentas con su revisión, versión y época del catálogo y `event_cursor`) → catálogo
   completo si cambió la época o por cambios si subió la versión → `streamEvents?after=<event_cursor>`. Con
   `reset: true` en el canal, repetir desde `getRecoveryState`. Cada evento solo dice qué volver a pedir: con la cuenta
   como agregado, esa cuenta; `restaurant.*.changed` sin agregado (mesas, áreas…), `getRestaurantOverview`; en
   transferir, dividir o combinar (`restaurant.items.transferred`, `restaurant.account.split`,
   `restaurant.account.merged`) el agregado es la cuenta de **origen**: la de destino se reconoce por su revisión en
   `getRecoveryState`.

## Entrada con PIN y credencial de envío (etapa A1, fase B)

Los teléfonos y tabletas de meseros se comparten: cada mesero entra con su **PIN** de 4 a 6 dígitos. Solo un
dispositivo emparejado de tipo `android` usa estas rutas (en otro tipo, **403 `PIN_DEVICE_NOT_ALLOWED`**; las
terminales de escritorio siguen con usuario y contraseña). Llevan la credencial del dispositivo y **no** una sesión.

1. **`listPinUsers`** (`GET /auth/pin-users`): `{"device": {"id", "name", "idle_lock_seconds"}, "users": [...]}`.
   Cada usuario: `id`, `name` (nombre corto o, si no tiene, el visible), `initial`, `color` (hexadecimal de la paleta
   que elige el administrador, o `null`), `pin_version`, `locked_until` (hasta cuándo dura un bloqueo por tiempo, o
   `null`) y `requires_unlock` (siempre presente: `true` si el PIN espera a que un administrador lo desbloquee; entonces
   `locked_until` es `null`). Solo usuarios
   activos, no de soporte, con PIN y con el permiso **`waiter_devices.use`** («Entrar con PIN en teléfonos y tabletas
   de meseros»; lo tienen el administrador y el rol Mesero). `idle_lock_seconds` es el bloqueo por inactividad del
   dispositivo (120 por omisión; se cambia en Administración › Terminales y también llega en `terminal` de
   `getIdentity` y `getRecoveryState`).
2. **`pinLogin`** (`POST /auth/pin-login`, `{"user_id", "pin"}`) → `{"session_token", "pin_version",
"offline_credential"}`:
   - PIN incorrecto (o un usuario que no puede entrar): **401 `PIN_INVALID`**. Un PIN sin forma de PIN: 400.
   - **5 fallos en 15 minutos**, desde cualquier dispositivo, bloquean el PIN de ese usuario **5 minutos**: **429
     `PIN_LOCKED`** con `details.locked_until` (RFC 3339) y `details.requires_unlock: false` (también si se intenta
     durante el bloqueo, aunque el PIN sea correcto). Un administrador lo desbloquea en Personal › Usuarios. Queda en
     el Registro de movimientos.
   - **Bloqueo largo** (A1-D16, decisión del propietario): el **tercer bloqueo seguido en 24 horas** (contadas desde el
     primero de la serie) **sin una entrada correcta** deja el PIN bloqueado **hasta que un administrador lo
     desbloquee**: **429 `PIN_LOCKED`** con `details.locked_until: null` y `details.requires_unlock: true`. Ni el tiempo
     ni que el propio usuario cambie su PIN en «Mi PIN» lo quitan. Una entrada correcta borra la serie. Esquema
     `PinLockedError` del contrato.
   - PIN correcto sin `waiter_devices.use`: **403 `PERMISSION_DENIED`**.
   - Pocas entradas con PIN se verifican a la vez en el servidor (revisión R3): si no hay turno en unos segundos,
     **503 `PIN_LOGIN_BUSY`**; reintentar.
   - La sesión es como la de `login` (12 h) y **reemplaza solo la sesión anterior de ese usuario en ese
     dispositivo**: el cambio rápido de mesero no cierra las de los demás meseros del mismo dispositivo.
   - `offline_credential` es la **credencial de envío** del mesero en ese dispositivo: se entrega **una sola vez**,
     se guarda cifrada (Android Keystore) y la nueva sustituye a la anterior de ese mesero en ese dispositivo.
   - **Solo permisos de mesero** (A1-D17, decisión del propietario): la sesión abierta con PIN y la credencial de
     envío tienen los permisos del usuario **que están en la lista cerrada de permisos de mesero**, aunque la persona
     sea administrador o supervisor (lo administrativo sigue con contraseña en la computadora): `waiter_devices.use`,
     `restaurant.tables.read`, `restaurant.areas.read`, `accounts.read`, `accounts.open`, `orders.capture`,
     `orders.confirm`, `orders.edit`, `orders.cancel`, `catalog.read`, `catalog.prices.read`, `events.read` y, desde la
     etapa A2, `takeaway.read`, `takeaway.manage` y `takeaway.deliver` (Para llevar) y `payments.tickets.print`
     (imprimir la precuenta), y desde la etapa M1, `restaurant.tables.join` («Unir mesas»). `getIdentity` y
     `getRecoveryState` informan ya los permisos acotados; cualquier otra ruta responde 403 como sin el permiso. La
     lista vive en un solo lugar del servidor (`administration/waiter_scope.go`) y solo crece con las funciones de la
     aplicación (en la A2: Para llevar e impresión de la precuenta). Cambiar la contraseña desde esa sesión no la
     amplía.
3. **Verificador local y `pin_version`**: el dispositivo guarda el verificador del PIN de cada mesero con su
   `pin_version`. Al reconectarse (y al abrir la aplicación) pide `listPinUsers` y borra el verificador de quien ya no
   aparece (desactivado, sin PIN o sin permiso) o tiene otra `pin_version`. Cambiar o quitar el PIN (o que el propio
   usuario lo cambie en «Mi PIN») sube `pin_version`, **cierra sus sesiones en dispositivos android**
   (`SESSION_REVOKED`) y revoca su credencial de envío; desactivar al usuario también.
4. **Credencial de envío en `submitOfflineOrder`**: WorkManager entrega la cola **sin sesión** con las cabeceras del
   dispositivo y **`X-Offline-Credential: <offline_credential>`** (sin `Authorization`; las dos juntas son 400). Go
   valida al recibir, sin caché: dispositivo no revocado (si no, `DEVICE_REVOKED`), usuario activo, su PIN vigente con
   la misma `pin_version` con que se emitió, `waiter_devices.use` y **los permisos vigentes** de la operación (sin
   `orders.confirm`, 403 como con una sesión). El pedido queda a nombre del mesero y del dispositivo, igual que con su
   sesión, y la misma `operation_id` sirve en los reintentos aunque uno haya ido con sesión y otro con la credencial.
   - Credencial que ya no vale (PIN cambiado o quitado, usuario desactivado o sin `waiter_devices.use`, credencial
     reemplazada por una entrada posterior): **401 `OFFLINE_CREDENTIAL_INVALID`**. El dispositivo **conserva el
     pedido** en «Por enviar» y pide al mesero que entre con su PIN con conexión (eso emite una credencial nueva).
   - **Solo sirve en esa ruta**: en cualquier otra (o con otro método), **también las que no piden credencial**
     (versión, salud, contrato, asistente, emparejamiento, `login`, `listPinUsers`, `pinLogin`) y el canal de eventos,
     la petición se rechaza con **401 `OFFLINE_CREDENTIAL_NOT_ALLOWED`** antes de atenderla, aunque traiga sesión
     (revisión R3). «Requiere tu revisión» siempre necesita al mesero con su PIN y conexión.
   - No es una sesión: no cuenta en «Sesiones activas por tipo de terminal» y no vence por tiempo.

La administración del PIN (asignar, cambiar, quitar y desbloquear, nombre corto y color del distintivo, «Mi PIN» y el
bloqueo por inactividad de cada dispositivo) es de la computadora principal y está en
[API_CONTRACTS.md](../API_CONTRACTS.md), «Etapa A1 · PIN de los meseros».

## Catálogo descargable por versión (§5.3)

- **Versión**: un número que aumenta con cada transacción que cambia el catálogo (categorías, productos, presentaciones,
  ingredientes, complementos, porciones, grupos y sus opciones, combos, listas y precios, indicaciones rápidas,
  imágenes, «Agotado» y la tasa general de IVA). Sale de la bitácora `app.catalog_change_log` (migración 0023), que
  llenan disparadores en todas las tablas del catálogo.
- **`getCatalogSync`** (`GET /catalog/sync`, con `catalog.read` y `catalog.prices.read`):
  - sin `since` (o `since=0`): **catálogo completo** (`full: true`): el cliente reemplaza lo guardado. No incluye
    productos archivados;
  - `?since=X&epoch=E`: **solo los cambios** posteriores a la versión X (`full: false`): los registros cambiados de
    cada lista, los productos archivados con `archived: true` y los registros borrados en `deleted` (`entity`, `id`).
    Si cambió una categoría, llegan también sus productos; si cambió la lista predeterminada o la tasa general de
    IVA, llegan todos los productos vigentes **y los archivados que cambiaron**; un producto que cambió (por ejemplo,
    agotado) trae también **los combos que lo ofrecen y los grupos cuyos complementos lo usan**, con la
    disponibilidad de cada opción (`available_now`, `sold_out`) y el combo no disponible si una ranura obligatoria
    se quedó sin opciones;
  - **época** (`catalog_epoch`, en cada descarga y en `getRecoveryState`): cambia cuando la base se restaura de un
    respaldo o pasa a otro clúster, porque entonces los números de versión se repiten con otro contenido. La descarga
    de cambios exige `epoch` (sin ella, 400); con otra época, o con una `since` mayor que la versión vigente, se
    entrega todo con `reset: true`. **El cliente guarda la versión y la época de cada descarga; con `reset: true`
    borra lo guardado y lo reemplaza por la respuesta** (también sus imágenes en caché, que se vuelven a pedir con su
    `ETag`).
- **Precios con IVA**: `price` de cada producto y `effective_price` de cada presentación son los de la lista
  predeterminada, calculados por Go con las mismas reglas de la cotización (`catalog.Calculate`); `effective_tax_rate`
  es la tasa propia o la general. Si la lista no le da precio, `price` es `null` y `pricing_error` lo explica. Los
  complementos y sus valores (`reference_value`, `extra_price`, tramos) sirven para mostrar; el precio que cuenta es el
  que calcula el servidor al recibir el pedido.
- **Disponibilidad**: `available_now`, `availability_reason`, `sold_out`, `sold_out_indefinite` y `sold_out_until` se
  calculan al momento de la descarga. Los horarios (`availability`) cambian con la hora sin cambiar la versión: el
  cliente puede usarlos para mostrar, y el servidor decide al recibir el pedido.
- **Imágenes aparte**: la descarga solo lleva su referencia (`images`: `id`, `checksum`, tipo y tamaño).
  **`getCatalogImageContent`** (`GET /catalog/images/{id}/content`) entrega el PNG o JPEG con `ETag` = checksum y
  caché larga (el contenido de una imagen nunca cambia: una imagen nueva tiene otro `id`); con `If-None-Match` igual a
  la etiqueta responde **304** sin contenido. `getCatalogImage` (`GET /catalog/images/{id}`, JSON base64) sigue para
  el escritorio.
- `listCatalogProducts` (`GET /catalog/products`) es el listado paginado que usa la captura del escritorio, con
  disponibilidad, «Agotado» y, con `price_list_id`, el precio efectivo de esa lista.

## «Agotado» (§5.4, decisión D8)

- **`setProductSoldOut`** (`POST /catalog/products/{id}/sold-out`, permiso propio `catalog.sold_out.manage`, distinto
  de «Pausar» y de los horarios): `{"operation_id", "sold_out": true}` lo marca agotado **hasta el inicio del día
  comercial siguiente** («Hora de inicio del día», 05:00 por omisión, en la zona del establecimiento); con
  `"indefinite": true`, **hasta nuevo aviso**. `{"sold_out": false}` es «Disponible otra vez». Responde el estado
  vigente (`SoldOutState`) con la versión nueva del catálogo; es idempotente, se registra en el Registro de movimientos
  y se avisa en tiempo real.
- Un producto agotado **no se puede capturar ni confirmar**: 409 **`PRODUCT_SOLD_OUT`** («Hamburguesa está agotado…»),
  tampoco como complemento de otro producto ni como componente de un combo, ni al guardar el borrador o abrir una
  cuenta con él (una partida que ya estaba guardada cuando se agotó se puede conservar o reducir, pero no aumentar; la
  confirmación la rechaza). Ninguna excepción de disponibilidad lo pasa
  por alto. Marcarlo no cambia la revisión del producto.
- Aplica a **productos** (también a los que se usan como complemento o componente). Los complementos que son
  ingredientes y las porciones no se agotan desde la captura: se desactivan en Catálogo.
- Un trabajador de Go limpia las marcas vencidas cada 30 s (sube la versión del catálogo y avisa a las terminales);
  la lectura ya ignora una marca vencida aunque el trabajador no haya pasado.

## Cuentas y pedidos

- `listAccounts` (`GET /restaurant/accounts`), `getAccount` (`GET /restaurant/accounts/{id}`): cuentas con su
  **revisión** y sus estados (`preparation_state`, `payment_state`, `delivery_state`); las partidas confirmadas traen
  su `preparation_state`. Desde la etapa A3 el contrato documenta además `discardable` y `releasable` (Go ya los
  enviaba): ver «Descartar una cuenta vacía».
- `openAccount` (`POST /restaurant/accounts`): abre la cuenta con su primer producto (ninguna cuenta se guarda sin
  productos). Con `seen_account_ids` (las cuentas que el cliente veía en la mesa) responde 409 `TABLE_HAS_ACCOUNT` si
  otra terminal ya abrió una.
- `saveDraft` (`PUT /restaurant/accounts/{id}/draft`) guarda el borrador con la revisión vigente (409
  `ACCOUNT_CONFLICT` si otra terminal cambió la cuenta: recargar y comparar). `previewDraft`
  (`GET /restaurant/accounts/{id}/preview`) lo cotiza y devuelve la huella; `confirmDraft`
  (`POST /restaurant/accounts/{id}/confirm`) lo confirma solo si la huella sigue igual (409 `QUOTE_CHANGED` si cambió un
  precio o el borrador). Cocina recibe el pedido confirmado.

## Modo Mesero (etapa A1, fase E)

Lo que usa el modo Mesero además de las cuentas y pedidos de arriba (todo ya existía en el servidor y la etapa A1 lo
agregó al contrato; el escritorio no cambió). Capacidad `waiter-mode-v1`.

### Mesas

- **`getRestaurantOverview`** (`GET /restaurant/overview`, permisos `restaurant.tables.read` y
  `restaurant.areas.read`) → `{"areas", "tables", "settings", "timezone"}`:
  - `areas`: `id`, `name`, `description`, `sort_order` (orden visual), `active`, `revision`, `table_count`;
  - `tables`: además del estado, `shape` (`rectangle` o `round`), `x`, `y`, `width` y `height` en un **lienzo lógico
    de 1000 × 560 por área** (el cliente escala), `seats`, `occupied_since`, `occupied_seconds` (según la hora del
    servidor), `account_count`, `balance` y `long_open`;
  - `settings`: `warning_minutes`, `overdue_minutes` (la `urgency` de cada cuenta: `normal`, `warning`, `overdue`) y
    `long_open_hours`.
- El servidor **no restringe mesas ni cuentas por mesero**: con `restaurant.tables.read` se ven todas y con
  `accounts.open` se abre en cualquiera (`assigned_user_id` es informativo). El cliente deshabilita acciones según
  `user.permissions` de `getRecoveryState`.

### Cancelar y modificar unidades enviadas

Las partidas confirmadas (`lines` de la cuenta) se identifican por `version_id`; todas las escrituras llevan
`operation_id` y la `revision` vigente de la cuenta (409 `ACCOUNT_CONFLICT` si otra terminal la cambió), quedan
registradas con quién las hizo y cocina recibe su aviso (cancelación o modificación) como en el escritorio.

- **`cancelUnits`** (`POST /restaurant/accounts/{id}/cancel`, permiso **`orders.cancel`**; desde la 9H sin
  autorización de supervisor): `{"operation_id", "revision", "version_id", "quantity", "reason"}` (motivo de 5 a 500
  caracteres) → la cuenta (`Bill`).
- **`previewEdit`** (`POST /restaurant/accounts/{id}/edit-preview`, permiso **`orders.edit`**, sin escribir nada):
  `{"revision", "version_id", "line"}` con la solicitud nueva (`LineRequest`: **mismo producto**, otra cantidad o
  personalización) → `QuoteResult` con `fingerprint` y `pricing_policy`. Cambiar solo observaciones o reducir la
  cantidad conserva los importes históricos; aumentar o cambiar la receta recalcula esa partida con el catálogo
  vigente. **Reducir la cantidad exige además `orders.cancel`** (403).
- **`editUnits`** (`POST /restaurant/accounts/{id}/edit`): lo mismo con `"operation_id"`, `"expected_fingerprint"`
  (la de `previewEdit`; 409 `QUOTE_CHANGED` si cambió) y `"reason"` (5 a 500) → la cuenta.
- Errores propios: 409 `UNIT_HAS_PAYMENT` o `UNIT_HAS_DISCOUNT` (unidades con pago o descuento manual: primero la
  devolución o quitar el descuento) y 409 `ACCOUNT_BELOW_PAYMENTS`; con un producto agotado o no disponible al
  recalcular, los del catálogo (`PRODUCT_SOLD_OUT`…).

### Descartar una cuenta vacía (etapa A3 en el contrato, A3-D8)

Existe desde la etapa 9D y el escritorio y la aplicación la usaban; la etapa A3 la agrega al contrato sin cambiar su
comportamiento.

- **`discardable`** y **`releasable`** de cada cuenta los calcula Go en cada lectura: `discardable` es `true` si la
  cuenta está abierta y **sin productos enviados, pagos, ajustes, documentos ni registros de cocina**, aunque tenga un
  borrador sin enviar; `releasable` es lo mismo y además sin borrador (la cuenta vacía en sentido estricto, «Liberar
  mesa» del escritorio). El cliente no los deduce.
- **`discardAccount`** (`POST /restaurant/accounts/{id}/discard`, permisos **`accounts.open`** y `accounts.read`; en
  un pedido para llevar, además `takeaway.manage`): `{"operation_id", "revision"}` → la cuenta (`Bill`) anulada
  (`state` `voided`) y sin borrador, que se borra en la misma transacción. **No es una cancelación**: no pide motivo ni
  autorización y no aparece en «Cuentas canceladas» ni en otros reportes. Se publica `restaurant.account.discarded`.
- Errores: 409 `ACCOUNT_NOT_EMPTY` si la cuenta ya tiene productos enviados, pagos, ajustes, documentos o registros
  de cocina (se cancela con su motivo desde el escritorio); 409 `ACCOUNT_CONFLICT` si la revisión cambió; 400
  `OPERATION_VALIDATION` con `details.reason` `account_not_open` si la cuenta ya no está abierta (§6.4, abajo).
  Idempotente con `operation_id`.

### Estados de preparación

- `preparation_state` de la cuenta: `without_items`, `draft` (solo borrador), `pending_release`, `scheduled`,
  `released`, `preparing`, `ready`, `change_pending` o `cancelled`; de cada partida confirmada (por versión y estado de
  sus unidades), los mismos desde `pending_release`. Son los del escritorio y la pantalla de cocina, calculados por Go.
- **`restaurant.account.preparation_changed`** (decisión A1-D11): en la misma transacción en que cambian los registros
  de cocina de una cuenta (avance a En preparación o Listo, liberar o programar un pedido, la liberación automática,
  un aviso de cambio pendiente o resuelto, y la integración con cocina de confirmar, modificar, cancelar o reprogramar)
  se publica **un solo evento por cuenta y por transacción** (aunque cambien muchas unidades o estaciones) en el
  ámbito **`restaurant`** (o `takeaway` si la cuenta es para llevar), con la cuenta como agregado. Lo recibe quien
  tiene `accounts.read` (o `takeaway.read`), **sin permisos de cocina**: el mesero vuelve a leer la cuenta y ve
  «Preparando» o «Listo» al momento. Las operaciones de la cuenta (confirmar, cancelar…) publican además su propio
  evento `restaurant.*`.

### Cuenta que ya no está abierta (§6.4)

Si la cuenta se cobró, se canceló o liberó, o se combinó con otra mientras se capturaba, `saveDraft`, `previewDraft`,
`confirmDraft`, `cancelUnits`, `previewEdit` y `editUnits` responden como siempre **400 `OPERATION_VALIDATION`**
(compatible con el escritorio), con el mensaje en español («La cuenta «Mesa 4» ya se cobró. No admite nuevas
operaciones.») y, desde la etapa A1, `error.details`:

```json
{
  "reason": "account_not_open",
  "account_id": "…",
  "account_state": "closed",
  "merged_into_id": null
}
```

`account_state` es `closed` (cobrada), `voided` (cancelada o liberada) o `merged` (con `merged_into_id`, la cuenta en
que se combinó). El cliente lleva el pedido a «Requiere tu revisión» por `details.reason`, no por el texto. En
`submitOfflineOrder` el mismo caso es el cambio `account_closed` (con `now` = el estado de la cuenta).

## Idempotencia (§5.2)

- Toda escritura de pedidos, cuentas, cocina, cobros y «Agotado» exige `operation_id`: un **UUID que genera el
  cliente** una vez por operación y **conserva en cada reintento** (nunca se genera otro después de una respuesta
  incierta).
- Si la misma clave llega otra vez con el mismo usuario, la misma terminal y el mismo contenido, el servidor
  **devuelve la respuesta guardada sin repetir la operación** (también si los reintentos llegan a la vez: las
  escrituras toman un lock exclusivo y el segundo encuentra la respuesta del primero). Con otro contenido, otro usuario
  u otra terminal responde **409 `IDEMPOTENCY_CONFLICT`** sin hacer nada.
- La huella es SHA-256 del método, la ruta y el cuerpo en JSON canónico (sin la contraseña de una autorización de
  supervisor). Un error no guarda la clave: reintentar después de un error vuelve a ejecutar.
- **Conservación**: las claves y sus respuestas (`app.restaurant_operations`) **se conservan para siempre** (la
  especificación pide al menos 7 días).

## Pedido capturado sin conexión (§5.5)

La aplicación Android podrá capturar sin señal con el catálogo guardado y una cola de pedidos. Cada pedido de la cola
se envía con **`submitOfflineOrder`** (`POST /restaurant/offline-orders`; permisos `orders.confirm`, `orders.capture`,
`accounts.read`, `catalog.read`, `catalog.prices.read`, para abrir una cuenta en una mesa `accounts.open` y, para un
pedido para llevar nuevo o una cuenta para llevar, además `takeaway.manage`):

```json
{
  "operation_id": "una por pedido de la cola, la misma en todos sus reenvíos",
  "catalog_version": 41,
  "captured_at": "2026-11-13T20:15:00Z",
  "destination": { "table_id": "…", "seen_account_ids": [] },
  "items": [
    {
      "id": "…",
      "product_id": "…",
      "variant_id": null,
      "quantity": 2,
      "customization": { "ingredients": [], "groups": [], "components": [], "notes": "" },
      "seen_unit_price": "120.00"
    }
  ]
}
```

- `destination`: **uno solo de** una cuenta abierta (`account_id`), una mesa donde abrir una cuenta nueva (`table_id`,
  con las cuentas que el mesero veía abiertas en ella y un `name` opcional) o, desde la etapa A2, un pedido para
  llevar nuevo (`takeaway`, con `customer_name` y `phone` opcionales; ver «Para llevar»). Dos destinos, ninguno, o
  `seen_account_ids`/`name` sin `table_id`: 400.
- `replaces_draft_items` (desde la etapa A1, opcional y **solo con `account_id`**; ver «Borrador del servidor y pedido
  sin conexión»): los renglones del borrador que el pedido sustituye, como `DraftItem`.
- `seen_unit_price`: el precio por unidad (con su personalización, antes de promociones) que vio el mesero; para un
  producto sin personalizar es el `price` de la descarga.
- **Sin cambios** → **200** `status: "accepted"`: el pedido se confirma en una sola operación idempotente con los
  precios del servidor, como «Enviar» en la captura (no toca el borrador de la cuenta) y cocina lo recibe. La respuesta
  trae la cuenta completa (`bill`).
- **Con cambios** → **409 `ORDER_REQUIRES_CONFIRMATION`**, sin guardar nada, con `details.changes`: por cada cambio,
  el producto (`product_id`, `product_name`), `before`, `now`, el motivo (`kind`, `message`, p. ej. «Hamburguesa:
  $120.00 → $130.00», «Malteada de fresa: agotado. Quítalo del pedido.») y si el mesero puede aceptarlo
  (`acceptable`), además de la `catalog_version` vigente. Motivos:
  - aceptables con la confirmación del mesero: `price_changed`, `table_has_account` (la mesa ya tiene una cuenta que
    el mesero no veía: confirmar abre otra);
  - aceptables también (etapa A1): `draft_item_changed`, `draft_item_removed` y `draft_item_sent` (un renglón del
    borrador que el pedido sustituye ya no está como lo vio el dispositivo, o una partida ya se envió a cocina; ver
    abajo);
  - que exigen corregir el pedido (`requires_changes: true`): `product_sold_out`, `product_unavailable`,
    `product_removed`, `complement_unavailable`, `item_unavailable`, `item_invalid`, `account_closed` (la cuenta ya se
    cobró, se canceló o se combinó; desde la etapa A1, `now` dice cuál: `closed`, `voided` o `merged`),
    `table_unavailable` y, desde A1-D18, `items_in_account` (ver abajo). El cliente quita o cambia la partida (o el
    destino) y reenvía.
- **Confirmación**: el cliente reenvía el pedido con **la misma `operation_id`** y
  `"confirmation": {"catalog_version": <la del rechazo>, "changes": <los cambios que vio el mesero>}`. Se acepta solo
  si esa es la versión vigente del catálogo y los cambios cubren todos los de ese momento; entra **siempre con los
  precios del servidor**. Una confirmación con un catálogo que ya cambió otra vez se rechaza de nuevo con los cambios
  actuales.
- **Doble envío**: un pedido ya aceptado reenviado con la misma clave devuelve la misma respuesta. Un envío con la
  misma clave y otro contenido después de aceptado (por ejemplo, el original sin confirmación que llegó tarde y entró
  porque el precio volvió, y después el reenvío con la confirmación) responde **409 `OFFLINE_ORDER_ALREADY_ACCEPTED`**
  con `details.result`, el resultado que sí entró (`order_id`, `account_id`, cuenta completa): nunca entra dos veces y
  **el teléfono no debe capturarlo de nuevo**; marca el pedido de su cola como aceptado con ese resultado. Desde otro
  usuario u otra terminal, la misma clave es `IDEMPOTENCY_CONFLICT` sin datos. Desde la etapa A1, `details.origin`
  dice qué entró con esa clave (`offline_order` o `confirm_draft`; ver «El servidor nunca repite lo que ya entró»).
- **Registro de movimientos**: `restaurant.offline_order.accepted` (hora de captura, hora de llegada, versiones del
  catálogo y cambios aceptados) y, en cada rechazo, `restaurant.offline_order.requires_confirmation` (con los cambios);
  ambos con la clave de operación como identificador. La historia de la cuenta marca el pedido (`order.confirmed` con
  `offline`).

### Borrador del servidor y pedido sin conexión (etapa A1, decisión A1-D6)

En línea, el teléfono captura como el escritorio: la cuenta nace con el primer producto (`openAccount`), el borrador se
guarda en Go (`saveDraft`, uno por cuenta, que cada guardado reemplaza completo) y «Enviar a cocina» es `confirmDraft`.
Si la red se corta después de guardar, el pedido que el mesero termina sin conexión ya contiene esos renglones:
enviarlo tal cual los duplicaría. Por eso, con `destination.account_id`, el pedido lleva en **`replaces_draft_items`**
los renglones del borrador que **ese dispositivo** había guardado y que el pedido sustituye, **tal como los vio** (`id`,
`product_id`, `variant_id`, `quantity`, `customization`; hasta 20, únicos; sin `account_id`, 400):

- **Al aceptar el pedido**, en la misma transacción, Go quita del borrador los que siguen exactamente así (producto,
  presentación, cantidad y personalización) y lo publica como un guardado del borrador (`restaurant.draft.saved`, con
  su historia y su Registro de movimientos), para que las demás terminales se enteren. **Lo demás del borrador** (lo
  que capturaron otras terminales) **no se toca**. La respuesta trae `removed_draft_item_ids` (los quitados) y la cuenta
  con su borrador restante.
- **Un renglón que ya no está como el dispositivo lo vio** no se quita ni se acepta en silencio: es un cambio más de
  `details.changes` (con `item_id` = el id del renglón, `product_id` y `product_name` del renglón que vio):
  - `draft_item_changed`: otra terminal lo cambió («Tacos al pastor: lo cambiaron en otra terminal. Si confirmas, tu
    pedido entra como lo capturaste y el cambio de la otra terminal se queda sin enviar en la cuenta.»);
  - `draft_item_removed`: lo quitaron del borrador («…: lo quitaron de la cuenta en otra terminal…»);
  - `draft_item_sent`: **ya se envió a cocina** («Tacos al pastor: ya se envió a cocina desde otra terminal y no se
    vuelve a enviar. Si confirmas, se envía lo demás del pedido.»; si lo envió el mismo dispositivo, «ya se había
    enviado a cocina desde este dispositivo…»). Go lo sabe porque cada partida confirmada guarda el id del renglón con que se capturó
    (`restaurant_items.draft_item_id`, migración 0025, sección E).
- Los tres son **aceptables**: el mesero los confirma como un cambio de precio (misma `operation_id`, `confirmation`
  con los cambios del rechazo) y su pedido entra como lo capturó; el renglón de la otra terminal se queda como está.
  O corrige su pedido (quita la partida, y el renglón de `replaces_draft_items`) y lo reenvía. Desde A1-D18,
  confirmar `draft_item_sent` **envía lo demás**: lo ya enviado nunca se vuelve a enviar (ver abajo).
- Idempotencia y doble envío como cualquier pedido sin conexión (un reintento después de aceptado devuelve la misma
  respuesta y no quita nada más; `OFFLINE_ORDER_ALREADY_ACCEPTED` con otro contenido). Funciona igual con la sesión o
  con la credencial de envío.
- Recomendación para la aplicación: guardar con cada renglón el contenido con que el servidor lo aceptó en el último
  `saveDraft` correcto (eso es lo que «vio») y enviar en `replaces_draft_items` solo esos; los renglones nuevos
  capturados sin conexión van solo en `items`. **Cada partida del pedido usa el id de su renglón** (el que generó el
  dispositivo al capturarlo): es lo que permite reconocerlo en el borrador o entre lo ya enviado.

### El servidor nunca repite lo que ya entró (etapa A1, decisión A1-D18)

Después de la revisión independiente de la cola sin conexión (R6), `submitOfflineOrder` reconoce lo que ya entró aunque
la respuesta de la operación anterior se haya perdido:

1. **La misma clave que un «Enviar a cocina» ya aplicado**: si `confirmDraft` entró con la `operation_id` K y su
   respuesta se perdió, el dispositivo manda el pedido de la cola con **la misma K** (A1-D19). Si K entró como
   `confirmDraft` **en la misma cuenta** (`destination.account_id`), **del mismo usuario y el mismo dispositivo**
   (sesión o credencial de envío), la respuesta es **409 `OFFLINE_ORDER_ALREADY_ACCEPTED`** sin mandar nada:

   ```json
   {
     "error": {
       "code": "OFFLINE_ORDER_ALREADY_ACCEPTED",
       "message": "Este pedido ya había entrado al enviarlo a cocina y no se volvió a registrar.",
       "details": {
         "status": "already_accepted",
         "origin": "confirm_draft",
         "result": {
           "status": "accepted",
           "operation_id": "K",
           "order_id": "pedido de la confirmación",
           "account_id": "la cuenta",
           "catalog_version": 52,
           "captured_catalog_version": 51,
           "captured_at": "la del pedido",
           "received_at": "cuando entró la confirmación",
           "accepted_changes": [],
           "removed_draft_item_ids": [],
           "already_sent_item_ids": ["partidas del pedido que estaban en esa confirmación"],
           "bill": { "…": "la cuenta vigente" }
         }
       }
     }
   }
   ```

   El dispositivo marca el pedido «Recibido por el restaurante» con ese resultado. La misma K **hacia otra cuenta o a
   una mesa, desde otro usuario u otro dispositivo, o guardada por otra operación** (guardar el borrador, abrir la
   cuenta…) sigue siendo **409 `IDEMPOTENCY_CONFLICT`** sin datos de nadie.

2. **Renglones del borrador con el id de una partida**: se tratan como sustituidos aunque no vengan en
   `replaces_draft_items` (por ejemplo, un guardado que entró en Go sin que el dispositivo recibiera la respuesta). Si
   el renglón está igual que la partida, o lo guardó por última vez **el mismo mesero desde el mismo dispositivo**
   (entonces lo que hay en Go es suyo, aunque lo cambiara después sin conexión), se quita en la misma transacción y
   aparece en `removed_draft_item_ids`; si otra terminal lo dejó distinto, `draft_item_changed` (aceptable, como antes).
   La misma regla del «último guardado propio» aplica a los renglones de `replaces_draft_items`.
3. **Partidas ya enviadas** (`draft_item_sent`): una partida del pedido —o un renglón de `replaces_draft_items`— cuyo
   id ya está en una partida confirmada (`restaurant_items.draft_item_id`) es `draft_item_sent`, aceptable, con el
   mensaje «Papas: ya se envió a cocina desde otra terminal y no se vuelve a enviar. Si confirmas, se envía lo demás del
   pedido.» (o «ya se había enviado a cocina desde este dispositivo…»). **Confirmarlo envía lo demás**: esas partidas
   no se cotizan ni se vuelven a enviar y la respuesta 200 las lista en **`already_sent_item_ids`**. Si **no queda
   nada**, la respuesta sigue siendo 200 `status: "accepted"`, sin pedido nuevo: `already_sent_item_ids` trae todas las
   partidas y **`order_id` es el pedido en que ya habían entrado**; la cuenta no cambia (ni su revisión).
4. **Pedido a una mesa cuyas partidas ya están en una cuenta abierta de esa mesa** (en su borrador o ya enviadas; por
   ejemplo, la apertura con el primer producto entró y su respuesta se perdió): en lugar del 400 genérico, 409
   `ORDER_REQUIRES_CONFIRMATION` (`requires_changes: true`) con el cambio **`items_in_account`** (`acceptable:
false`, **`account_id`** = esa cuenta, `now` = su folio, `item_id` y `product_id` en `null`), sin
   `table_has_account`. El dispositivo reenvía **con la misma `operation_id`** a `destination.account_id` = esa
   cuenta; ahí aplican los puntos 2 y 3. Desde la etapa A2, lo mismo con un **pedido para llevar nuevo**
   (`destination.takeaway`) cuyas partidas ya están en un pedido para llevar abierto (ver «Para llevar»).

## Para llevar (etapa A2, parte B)

Capacidad **`takeaway-v1`** (servidor 0.13.0). Un pedido para llevar es **una cuenta con `mode: "takeaway"` y sin
mesa** (`table_id: null`; no hay mesa ficticia): las mismas rutas de cuentas, borrador, «Enviar a cocina», cancelar y
modificar unidades valen para él. En una cuenta para llevar toda lectura exige además **`takeaway.read`** y toda
escritura **`takeaway.manage`** (403 sin ellos); la lista cerrada de permisos de mesero los incluye desde esta etapa
(ver «Entrada con PIN y credencial de envío»). El rol Mesero de una instalación no los trae: los marca el
administrador (`docs/ANDROID_INSTALAR.md`).

1. **«Nuevo pedido» con conexión** (como la caja): `openAccount` con `mode: "takeaway"`, `origin: "Para llevar"`,
   `customer_name` y `phone` (opcionales) e `items` con el primer producto (sin `table_id` ni `seen_account_ids`; sin
   `name`, Go pone «Pedido para llevar»). Exige `accounts.open`, `takeaway.manage`, `orders.capture`, `catalog.read` y
   `catalog.prices.read`. El responsable (`assigned_user_id`) es quien lo abre. Después, `saveDraft`, `previewDraft` y
   `confirmDraft` como cualquier cuenta.
2. **Sin conexión**: `submitOfflineOrder` con **`destination.takeaway`**:

   ```json
   {
     "operation_id": "una por pedido de la cola",
     "catalog_version": 41,
     "captured_at": "2026-11-18T20:15:00Z",
     "destination": { "takeaway": { "customer_name": "Juan", "phone": "5551234567" } },
     "items": [
       {
         "id": "…",
         "product_id": "…",
         "variant_id": null,
         "quantity": 1,
         "customization": {},
         "seen_unit_price": "95.00"
       }
     ]
   }
   ```

   - `customer_name` (hasta 100) y `phone` (hasta 40) son opcionales y se recortan; más largos, 400. `takeaway` excluye
     `account_id`, `table_id`, `seen_account_ids`, `name` y `replaces_draft_items` (400).
   - Exige además **`accounts.open`** y **`takeaway.manage`** (403 sin ellos, antes de revisar el pedido). Con la
     credencial de envío valen los permisos de mesero vigentes del usuario.
   - Aceptado (200, `OfflineOrderResult`): abre la cuenta para llevar (`mode: "takeaway"`, `origin: "Para llevar"`,
     el cliente y el teléfono del destino, `name: "Pedido para llevar"`, responsable = el mesero de la sesión o de la
     credencial) y la confirma en la misma operación; cocina la recibe. `bill.account` trae su `folio`.
   - **La misma clave nunca abre dos pedidos**: un reintento con la misma `operation_id` y el mismo contenido (con la
     sesión o con la credencial) devuelve la misma respuesta; con otro contenido, `409 OFFLINE_ORDER_ALREADY_ACCEPTED`
     (`details.origin: "offline_order"`, `details.result` con el pedido que entró); desde otro usuario o dispositivo,
     `409 IDEMPOTENCY_CONFLICT`. Los cambios de precio o de catálogo se confirman igual que en una mesa.
   - **Apertura en línea sin respuesta** (A1-D18): si las partidas ya están en un pedido para llevar abierto (en su
     borrador o ya enviadas), `409 ORDER_REQUIRES_CONFIRMATION` con `requires_changes: true` y el cambio
     **`items_in_account`** (`acceptable: false`, `account_id`, `now: "folio 12"`, `message: "Lo que capturaste ya está
en el pedido para llevar de Juan (folio 12). Envía el pedido a esa cuenta."`; sin nombre del cliente, «…en el pedido
     para llevar (folio 12)…»). El dispositivo lo reenvía **con la misma `operation_id`** a
     `destination.account_id` = esa cuenta (ahí aplican `replaces_draft_items`, el último guardado propio y
     `draft_item_sent`).

3. **Nombre y teléfono en cualquier momento** (decisión A2-D1): **`updateTakeawayCustomer`**
   (`POST /restaurant/accounts/{id}/customer`, `takeaway.manage`) `{"operation_id", "customer_name", "phone"}` → la
   cuenta (`Bill`).
   - **Sin revisión**: no la pide ni la sube (solo cambia esos dos datos), así que no choca con el borrador que se
     guarda al mismo tiempo; si se editan en dos lugares, gana la última edición.
   - Los dos campos son obligatorios (vacío **quita** el dato; sin uno de los dos, 400); se recortan y caben 100 y 40
     caracteres (400 si no). Un campo de más (por ejemplo `revision`): 400.
   - Solo pedidos para llevar abiertos: una cuenta de salón, `400 OPERATION_VALIDATION`; un pedido cobrado y
     entregado, cancelado o combinado, `400 OPERATION_VALIDATION` con `details.reason: "account_not_open"`
     (`AccountNotOpenDetails`).
   - Idempotente con `operation_id` (otro contenido con la misma clave: `409 IDEMPOTENCY_CONFLICT`). Publica
     `restaurant.account.updated` en el ámbito `takeaway` y queda en la historia de la cuenta y en el Registro de
     movimientos (`restaurant.account.updated`); si los datos ya eran esos, no registra nada.
   - Editados sin conexión en un pedido que ya está en Go, el dispositivo los guarda y los manda al volver la conexión
     con su propia `operation_id`.
4. **Pendientes**: `listAccounts?mode=takeaway&state=open` (con `takeaway.read`; sin él, 403) o las cuentas de
   `getRecoveryState`, que incluyen los pedidos para llevar abiertos solo con `takeaway.read`. Cada cuenta trae
   `folio`, `customer_name`, `phone`, `origin`, `elapsed_seconds` y `urgency` (con la hora del servidor), y los tres
   estados, independientes y calculados por Go:
   - `preparation_state`: «Pendiente» = `pending_release`, `scheduled` o `released`; «En preparación» = `preparing`;
     «Listo» = `ready` (más `without_items`, `draft`, `change_pending` y `cancelled`, como en «Estados de
     preparación»);
   - `payment_state`: `not_recorded` (sin pagar), `partial` (con abonos) o `paid` (pagado);
   - `delivery_state`: `not_delivered` o `delivered`. Un pedido pagado y entregado (sin nada por enviar) se cierra y
     sale de la lista.

   Los cambios llegan por `streamEvents` en el ámbito **`takeaway`** (que exige `takeaway.read`), con la cuenta como
   agregado: `restaurant.account.opened`, `restaurant.order.confirmed`, `restaurant.account.updated`,
   `restaurant.draft.saved`, `restaurant.account.preparation_changed`, `takeaway.delivered`, `restaurant.account.closed`,
   etc. El cliente vuelve a leer la cuenta (o la lista).

5. **«Entregado»** (decisión A2-D2): **`deliverTakeaway`** (`POST /payments/accounts/{id}/deliver`,
   `{"operation_id"}`; permisos `takeaway.deliver`, `accounts.read` y `takeaway.read`). **Go no entrega un pedido sin
   pagar**:
   - con saldo pendiente: **`409 BALANCE_PENDING`** («El pedido tiene saldo pendiente. Cóbralo antes de marcarlo como
     entregado.») y no registra nada;
   - ya entregado: **`409 ALREADY_DELIVERED`**; una cuenta de salón: 400;
   - entregado: `200 {"delivered": true, "closed": <bool>, "finance": <estado financiero completo o null>}`. Pagado,
     entregado y sin nada por enviar en su borrador, la cuenta se cierra (`closed: true`; con borrador queda abierta
     y entregada). **`finance` solo llega con `payments.read`**: a la sesión con PIN
     de un mesero (que nunca lo tiene) llega `null`, para no exponer los pagos;
   - idempotente con `operation_id` (el reintento devuelve lo mismo). Publica `takeaway.delivered` (y, al cerrarse,
     `restaurant.account.closed`) en el ámbito `takeaway`.

   El dispositivo ofrece «Entregado» solo con el permiso y `payment_state == "paid"`; sin pagar muestra «Cobrar en caja
   antes de entregar» (también si llega `BALANCE_PENDING` porque otra caja dejó saldo). El mesero no cobra: el cobro
   sigue en la caja.

## Imprimir la precuenta (etapa A2, parte C)

Capacidad **`device-precheck-printer-v1`** (servidor 0.13.0, esquema 26; decisión A2-D3). El mesero imprime la
precuenta de una mesa o de un pedido para llevar **en la impresora asignada a su dispositivo** en Administración ›
Sistema › Terminales › Editar («Impresora de precuentas»: una de red o la USB de una terminal con agente de impresión).
Permiso **`payments.tickets.print`** («Imprimir tickets y precuentas»; está en la lista de permisos de mesero), además
de `accounts.read` (y `takeaway.read` en un pedido para llevar). **Imprimir requiere conexión**: nunca entra en la cola
sin conexión.

1. **La impresora del dispositivo**: `terminal.precheck_printer` de `getIdentity` y `getRecoveryState` (`null` si no
   tiene). Un dispositivo `android` imprime **solo** en ella: sin ella **no** pasa a la impresora de tickets de Cobros ni
   a la de una caja. Las terminales de escritorio siguen como hasta ahora (la de su caja o la general).
2. **El nombre visible**: el botón dice «Imprimir precuenta», «Imprimir ticket de venta» o «Imprimir cuenta» según
   `establishment.precheck_name` de `getIdentity` (`precheck`, `sales_ticket` o `bill`); el impreso lo pone Go con el
   mismo nombre (PRECUENTA, TICKET DE VENTA o CUENTA), con la misma plantilla y el mismo renderizador de la caja, y
   «Atendió: <quien la imprime>».
3. **`printPrecheck`** (`POST /payments/accounts/{id}/precheck/print`, `{"operation_id"}`) → **200**
   `{"requested": true, "status", "job_id", "ticket_id", "message", "problem", "printer_name", "terminal_name"}`.
   Cada toque arma **una precuenta nueva** con el estado vigente de la cuenta (como en la caja): no hay «copia» ni
   motivo. `problem` es lo que Go ya sabe al encolar: **`agent_offline`** si la impresora es la USB de una terminal cuyo
   agente no consulta desde hace más de 30 s (el trabajo espera y sale cuando vuelve) o `null`. `printer_name` es la
   impresora y `terminal_name` su terminal (si es la USB de una terminal; `null` en una de red). Rechazos (no se encola
   nada, esquema `PrinterRejection`):
   - **409 `PRINTER_NOT_CONFIGURED`** con `details: {"document": "precheck", "problem": "missing", "scope": "device"}` y
     el mensaje «Este dispositivo no tiene impresora asignada. Pide al administrador que la elija en Terminales.»;
   - **409 `PRINTER_UNAVAILABLE`** con `details: {"document", "problem": "inactive" | "unsupported", "printer_name",
"scope": "device"}` si la impresora asignada dejó de servir;
   - 403 sin `payments.tickets.print`; 409 `IDEMPOTENCY_CONFLICT` con la misma clave y otro contenido.
4. **`getDocumentStatus`** (`GET /payments/accounts/{id}/documents/status?ticket_id=<de printPrecheck>`, permiso
   `payments.tickets.print`; **sin importes ni pagos**) → `{"ticket_id", "kind", "payment_id", "created_at", "job_id",
"job_state", "job_problem", "printer_name", "copies", "terminal_name"}`. Para seguir la precuenta unos segundos
   después de mandarla (el trabajador de la cola intenta cada segundo y tarda unos 4 s en saber que una impresora de red
   no responde): `job_problem` `unreachable` («La impresora no responde»), `agent_offline` («La Caja 2 está
   desconectada», con `terminal_name`), `uncertain` (revisar el papel antes de pedir otra), `not_found`, `inactive`,
   `unsupported` o `setup`; `job_state` `submitted` es que la impresora o su cola lo aceptó. 404 si el documento no es de
   esa cuenta; 400 si `ticket_id` no es un identificador.
5. **`retryDocument`** (`POST /payments/accounts/{id}/documents/retry`, `{"operation_id", "ticket_id", "job_id"?}`, permiso
   `payments.tickets.print`): reintenta **sin motivo** una precuenta cuyo último trabajo nunca salió en papel (`error` o
   `intervention`; regla de la 9F), en la impresora del dispositivo (la misma resolución: sin ella, el mismo 409
   `PRINTER_NOT_CONFIGURED` con `scope: "device"`). Responde como `printPrecheck`. Sin un trabajo fallido, 409
   `PRINT_NOT_FAILED`. Con `uncertain` no se reintenta: se revisa el papel y, si hace falta, se pide otra precuenta.

## Avisos de platillos listos (etapa A2, parte D)

Capacidad **`ready-alerts-v1`** (servidor 0.13.0, esquema 26; decisiones A2-D4 y A2-D9, con las correcciones de la
revisión independiente). Cuando cocina marca «Listo» en el KDS (una unidad, el pedido de una estación o la cuenta
completa), o cuando una unidad queda con todas sus partes listas porque en esa misma operación se canceló la que
faltaba, Go registra cada unidad que pasó a «Listo» en la misma transacción que el evento
`restaurant.account.preparation_changed` (tabla `app.ready_notices`, una vez por unidad y versión) con el **responsable
de la cuenta en ese momento**. El dispositivo los lee con **solo su credencial** (`X-Device-ID` y `X-Device-Token`, sin
sesión: llegan aunque esté en «¿Quién eres?» o con la aplicación cerrada, desde su servicio en primer plano). Si la
cocina no usa el KDS, no hay avisos.

1. **A quién llega** (lo decide Go). El mesero M **está en** el dispositivo D si tiene en D una sesión con PIN
   **creada desde el inicio del día comercial en curso** (la «Hora de inicio del día» de Administración), o una de
   antes que **sigue vigente y se usó (alguna petición con esa sesión) en los últimos 30 minutos** (decisión A2-D12: cubre al mesero que trabaja justo en
   el cambio de día sin que la última entrada de la noche, que dura 12 h, mantenga el servicio activo hasta la mañana);
   es la misma regla que `active`. Un aviso de M llega a D si:
   - M está en D y el aviso es **posterior a la entrada de M en D** (su primera sesión con PIN en D que cuente): un
     dispositivo nuevo, o una lectura sin cursor, no recibe lo que se marcó «Listo» antes de que M entrara en él;
   - y el aviso quedó **para D o para todos**: al registrar el «Listo», Go lo fija al dispositivo de la sesión con PIN
     vigente de actividad más reciente de M que cuente (con la misma regla), pero solo entre dispositivos `android` no
     retirados, con «Avisar platillos listos» activado y, si Go conoce su versión, 0.2.0 o posterior. Si ninguno sirve (por ejemplo, M cerró su sesión
     con `logout` o su dispositivo tiene el aviso apagado), el aviso es para todos los dispositivos donde M está.

   Cerrar la sesión con `logout` hace que los «Listo» siguientes ya no se fijen a ese dispositivo; como M entró en él
   hoy, sigue recibiendo los que quedan para todos hasta el fin del día comercial. Una entrada con PIN **sin conexión**
   no le dice nada a Go: ese mesero no recibe avisos en ese dispositivo hasta su primera entrada con conexión.
   Transferir la cuenta cambia el destinatario de lo que todavía no estaba listo.

2. **`getReadyAlerts`** (`GET /ready-alerts?after=<cursor>`) → **`ReadyAlertsBatch`**:

   ```json
   {
     "cursor": 812,
     "active": true,
     "day_ends_at": "2026-11-19T11:00:00Z",
     "settings": { "enabled": true, "sound": true, "vibration": false },
     "alerts": [
       {
         "id": 812,
         "key": "5f0c2d6e-3b1a-4c8e-9f27-6d4b1a0e7c35",
         "account_id": "…",
         "mode": "dine_in",
         "table_name": "Mesa 4",
         "folio": 31,
         "customer_name": "",
         "waiter_user_id": "…",
         "waiter_short_name": "Ana",
         "items": [{ "product_name": "Filete · Grande", "quantity": 2 }],
         "ready_at": "2026-11-18T20:41:07.12Z"
       }
     ]
   }
   ```

   - Un aviso es lo que cocina marcó «Listo» en una cuenta **en una misma operación**, agrupado por platillo
     (`product_name` es el nombre visible del producto con su presentación, `quantity` las unidades). En un pedido para
     llevar `table_name` es `null` y `customer_name` el nombre capturado. **Nunca trae precios ni importes.**
   - **`key`** es la clave del aviso: única y **nunca se reutiliza**, ni siquiera tras restaurar un respaldo. El
     dispositivo descarta por `key` los que ya avisó (guarda las del día).
   - **`id`** es solo el cursor (crece con él; tras restaurar un respaldo un número puede repetirse con otro aviso).
     **`cursor`** es el último aviso que Go revisó para el dispositivo, le corresponda o no: el dispositivo lo guarda y
     vuelve con `after=<cursor>`; lo que se registró mientras no estuvo llega entonces. Hasta 50 avisos por respuesta
     (con más, `cursor` es el del último entregado y el resto llega en la siguiente). Un cursor mayor que el último
     aviso registrado (la base volvió atrás) se lee desde el inicio del día comercial; `key` evita los repetidos.
   - **`account_id`** es la cuenta vigente: si la cuenta se combinó en otra, la de destino. Las unidades que se
     cancelaron después del «Listo» ya no aparecen en `items`, y un aviso cuyas unidades se cancelaron todas no se
     manda (el cursor avanza igual). Al tocar un aviso de una cuenta que ya se cerró o se canceló, la aplicación muestra
     «Esta cuenta ya no está abierta».
   - **`active`**: `true` si «Avisar platillos listos» está activado y algún mesero está en el dispositivo (sesión con
     PIN creada desde el inicio del día comercial, o de antes pero vigente y usada en los últimos 30 minutos); si no, `false`, sin avisos (no es un error) y el cursor
     avanza (al volver a activarse no llegan avisos viejos). El servicio en primer plano se detiene con
     `active: false`.
   - **`day_ends_at`**: fin del día comercial en curso. Los avisos cuentan en el día comercial de su `ready_at`: al
     llegar la hora de inicio del día siguiente dejan de contar los meseros que entraron en el día anterior (salvo que
     su sesión siga vigente y la usen en los últimos 30 minutos; después, `active` pasa a `false` sola) y **los avisos del día anterior que no se entregaron ya no llegan**. Un corte de red que
     cruza esa hora pierde lo que se marcó «Listo» en los últimos minutos del día anterior (con la hora de inicio de
     madrugada casi nunca pasa); es la regla del día comercial.
   - **`settings`**: «Avisar platillos listos», «Sonido» y «Vibración» de Terminales › Editar (también en
     `terminal.ready_alerts_*` de `getIdentity` y `getRecoveryState`).
   - Errores: **401 `DEVICE_REVOKED`** (retirado; dejar de escuchar), 401 `DEVICE_REQUIRED`, **403
     `READY_ALERTS_DEVICE_NOT_ALLOWED`** (no es un teléfono o tableta de meseros), 400 con un cursor inválido o un
     parámetro desconocido, 401 `OFFLINE_CREDENTIAL_NOT_ALLOWED` con la credencial de envío.

3. **`streamReadyAlerts`** (`GET /ready-alerts/stream?after=<cursor>` o con `Last-Event-ID`): SSE con la misma lectura.
   Go revisa la base cada 750 ms, pero **solo manda** `event: alerts` (con `id: <cursor>` y `data: <ReadyAlertsBatch>`)
   al abrir y cuando hay avisos nuevos o cambian `active`, `settings` o `day_ends_at`; en silencio manda el comentario
   SSE `: ping` cada **15 s** (para saber que la conexión sigue viva). El canal dura **5 minutos** y el dispositivo lo
   vuelve a abrir de inmediato con `Last-Event-ID`. **Un canal nuevo del mismo dispositivo reemplaza al anterior** (el
   viejo se cierra): tras un cambio de red no hay que esperar. Cada lectura revalida el dispositivo: si falla, manda
   `event: interrupted` **sin `id`** (el cursor no cambia) con `data: {"code": "…"}` y termina. Solo
   **`DEVICE_REVOKED`** (o un 401 `DEVICE_REVOKED` al abrir) significa que el dispositivo se retiró; con cualquier otro
   código (`TEMPORARY` si la base no respondió a tiempo, o el código del rechazo) se reconecta con espera creciente.
   Al abrir, los errores son los de `getReadyAlerts`.

## Cupos de la licencia (etapa L1, Fase D)

El servidor Go aplica los cupos de sesiones simultáneas de la licencia (§7 del contrato de licencias, §5 de
[etapas/ETAPA_L1_LICENCIAS_v2.md](etapas/ETAPA_L1_LICENCIAS_v2.md)): **cajas** (`cash_registers`), **comanderos**
(`order_takers`) y **pantallas de cocina** (`kitchen_displays`). Cuentan **lo que hace cada terminal**, no su tipo. Go
decide; el cliente solo muestra el mensaje o arma el suyo con `details`.

| Cupo               | Lo ocupa                                                                                                                                                                                                                                                                                                                                                                                                                         | Se libera                                                                                                                                                                                                                                                                                      |
| ------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `cash_registers`   | La terminal que abre un turno de caja, y la terminal que crea o modifica un pedido, cobra o registra efectivo con un turno activo en su caja aunque lo abriera otra (dos terminales con la misma caja física ocupan dos cupos, L1-D3; desde la etapa L2, también al cobrar, L2-D2). Cambiar de cajero en la misma terminal no ocupa otro.                                                                                        | Al cerrar ese turno (confirmar el arqueo), también desde otra computadora: se liberan todas las terminales que lo usaban. Desde la etapa L2 (D-8), también al revocar la terminal o si deja de estar en la caja de ese turno. Si la terminal solo se cae, el cupo sigue hasta cerrar el turno. |
| `order_takers`     | La **terminal** (no el usuario) que crea o modifica un pedido sin turno activo en su caja: varios meseros con su PIN en una tableta ocupan uno, y volver a «Selecciona tu usuario» no lo libera. El pedido que entrega la cola de una tableta sin sesión (con la credencial de envío) también lo ocupa. Cuenta por actividad. Consultar no ocupa nada; las previas (`previewEdit` y la del borrador) solo renuevan su actividad. | A los **15 minutos** sin crear ni modificar pedidos (valor del servidor), cuando se cierra la última sesión de esa terminal (cerrar sesión, revocarla, vencer), al revocar la terminal, al abrir turno en su caja o desde Terminales («Liberar cupo», `devices.manage`).                       |
| `kitchen_displays` | La terminal de escritorio en Cocina › Preparación: `setKitchenDisplayMode` con `active: true`, ligado a la sesión que entra. Desde la etapa K1, la pantalla de cocina Android al conectarse (`connectKitchenDisplay`), ligado al dispositivo.                                                                                                                                                                                    | Con `active: false`, al cerrar esa sesión o desde Terminales. La de una pantalla Android, al revocarla, desde Terminales («Liberar cupo») o con «Volver a emparejar» (`unpairKitchenDisplay`); nunca por la red.                                                                               |

- **Qué ocupa cupo**: `openAccount`, `saveDraft`, `confirmDraft`, `editUnits` y `submitOfflineOrder` (crear o modificar
  un pedido); abrir turno; `setKitchenDisplayMode`; y, desde la etapa L2 (L2-D2, §7 del contrato v1.1.1), operar como
  caja sobre el turno de su caja: cobrar, devolver, los ingresos, retiros, gastos, sus correcciones, los cortes
  parciales y abrir el cajón a mano (rutas del escritorio, fuera de este contrato). **No piden cupo** entregar
  (`deliverTakeaway`), la precuenta y los documentos (`printPrecheck`, `retryDocument`), cancelar, descontar, corregir
  un pago, cerrar el turno, reorganizar cuentas, la cocina ya enviada, las lecturas ni la administración.
- **Sin cupo**: **409 `LICENSE_SEAT_UNAVAILABLE`** (`LicenseSeatUnavailable`) con `details.seat` (el cupo que falta),
  `details.in_use` (los que usan otras terminales) y `details.limit` (el de la licencia). `message` ya lo dice en
  español, por ejemplo «No hay cupo de comandero libre (3 de 3 en uso). Pide que se cierre la sesión de otra terminal.»;
  si la licencia no trae ese cupo (límite 0), «La licencia no incluye comanderos (0 de 0): solo se capturan pedidos en
  una terminal con el turno de caja abierto.». La operación **no se aplica**: no se guarda el pedido, el cobro ni el
  movimiento de efectivo, ni su `operation_id`.
- **El pedido sin conexión** (`submitOfflineOrder`) rechazado por cupo: el mismo 409 con `details.seat:
"order_takers"`. Es **definitivo para ese envío**: el dispositivo lo marca rechazado con el mensaje y no lo reintenta
  solo (la aplicación 0.3.0 ya trata un 409 con código propio como rechazo). Como la clave no quedó registrada, si el
  mesero lo vuelve a enviar a propósito con la misma `operation_id`, Go lo evalúa otra vez.
- **Lo que ya entró no vuelve a pedir cupo**: un reintento con una `operation_id` ya registrada (la respuesta se perdió)
  recibe su resultado guardado aunque el cupo de esa terminal haya vencido mientras tanto.
- **Licencia nueva con menos cupos**: nadie se interrumpe (quien tiene su cupo lo conserva y sigue capturando); no se
  ocupan cupos nuevos hasta quedar dentro del límite.
- **Reloj que saltó al futuro y se corrigió** (L1-D43): la actividad de un comandero registrada con la fecha adelantada
  cuenta como de ahora y vence **15 minutos reales** después del primer intento de captura o previa con la hora
  corregida (también si ese intento recibe `LICENSE_SEAT_UNAVAILABLE`); nunca espera a que el reloj real alcance la
  fecha del salto. Con «Hora no confiable» (en la L1, «Hora del equipo incorrecta») no se cambia.
- **Sin licencia válida**: 409 `LICENSE_NOT_ACTIVATED` (la puerta de la licencia rechaza antes esas operaciones).
- **`setKitchenDisplayMode`** (`POST /kitchen/display-mode`, `{active: boolean}` → `{active}`): lo llama la terminal al
  entrar a Preparación y al salir. Requiere `kitchen.states.read`; repetirlo no ocupa otro cupo; salir nunca falla por
  la licencia. En un teléfono o tableta de meseros, 400. Si la sesión se cerró mientras llegaba la petición, 401
  `SESSION_REVOKED`.
- **Terminales y `sessions-summary`** (administración, en `API_CONTRACTS.md`): `GET devices` dice en `seats` qué cupo
  ocupa cada terminal; `POST devices/{id}/seat/release` libera su comandero o su cocina y cierra sus sesiones;
  `devices/sessions-summary` conserva `by_kind` y agrega `seats` con `in_use` y `limit` por cupo (`limited: true`).

## Pantalla de cocina (etapa K1)

Capacidad `kitchen-display-v1` (servidor 0.16.0, esquema 29). La aplicación de cocina para Android (`cocina/`) funciona
**solo como pantalla de cocina**: un dispositivo `kind = "kitchen"` sin usuario ni sesión, siempre abierto en modo
cocina. Go es la única autoridad de las tarjetas, las estaciones, el cupo y la licencia; la tableta solo calcula el color
por tiempo con `server_time`, los límites y su reloj monotónico. Decisiones K1-D3 a K1-D35 en
[ETAPA_K1_AVANCE.md](ETAPA_K1_AVANCE.md).

- **Emparejar**: el flujo de siempre (`createPairingRequest` … `claimPairingCredential`) con `device_kind: "kitchen"` y
  `X-Client-Kind: kitchen`. Con la cabecera, `device_kind` debe ser el de la aplicación en los tres tipos (`desktop`,
  `android`, `kitchen`; revisión R1, K1-D29); si no, 400 `CLIENT_KIND_MISMATCH`. Un servidor 0.15.0 responde
  400 `CLIENT_KIND_INVALID` al tipo `kitchen`: la aplicación lo explica como «Actualiza el servidor del restaurante».
- **Solo su lista cerrada**: con la credencial de un dispositivo `kitchen` Go atiende solo `connectKitchenDisplay`,
  `getKitchenDisplayOrders`, `markKitchenDisplayItemsReady`, `markKitchenDisplayOrderReady`, `getKitchenDisplayRecent`,
  `recoverKitchenDisplayItems`, `acknowledgeKitchenDisplayReceipts`, `checkKitchenDisplaySettingsAccess`,
  `unpairKitchenDisplay`, el canal de eventos (`streamEvents`) y `getLicenseStatus` (el resumen). Todo lo demás —sesión,
  PIN, pedidos, cobros, cocina del
  escritorio, administración, mantenimiento, avisos de platillos listos, agente de impresión, licencia salvo el estado—
  responde **403 `KITCHEN_DISPLAY_ONLY`** y queda en el Registro de movimientos, aunque la petición lleve el
  `Authorization` de otra sesión (nunca se valida). Sus permisos son una lista cerrada en código: ver y avanzar la
  preparación y recibir eventos. Al revés, `kitchen-display/*` con otro tipo de dispositivo: **403
  `KITCHEN_DISPLAY_REQUIRED`**.
- **Orden de arranque**: `getVersion` (con `kitchen-display-v1`) → `connectKitchenDisplay` → `getKitchenDisplayOrders`
  (su `cursor`) → `streamEvents?after=<cursor>`; con **cualquier** evento o `reset: true`, volver a leer
  `getKitchenDisplayOrders`, que reemplaza todo lo que se muestra. El canal se renueva cada 30 s en silencio. Al
  reconectar, repetir desde `connectKitchenDisplay`: el estado completo nunca pierde ni duplica una tarjeta.
- **`connectKitchenDisplay`** (`POST /kitchen-display/connect`, `{}` o `{take_seat: true}`): ocupa el cupo
  `kitchen_displays` ligado al dispositivo (un corte de red no lo libera) y devuelve `display` (nombre, `text_size`
  `normal`/`large`, `theme` `dark`/`light`, `sound_enabled`, `sound_volume` `low`/`medium`/`high`, `warning_minutes` y
  `late_minutes` —los límites de color generales, 10 y 20 por omisión—, `all_stations` y `stations` con su `tracking`
  efectivo, solo las de recepción «pantalla» o «impresora y pantalla»), `establishment`, `license` (`LicenseSummary`),
  `seat` y `server_time`. Sin cupo, 409 `LICENSE_SEAT_UNAVAILABLE` con «No hay cupo de pantalla de cocina libre (N de N
  en uso). Revoca otra pantalla en Terminales o amplía tu licencia.». Después de «Liberar cupo» en Terminales responde
  **409 `KITCHEN_DISPLAY_SEAT_RELEASED`** («Esta pantalla dejó su cupo de cocina.») y no lo vuelve a ocupar sola; solo
  con `take_seat: true` («Usar esta pantalla»).
- **`getKitchenDisplayOrders`** (`GET /kitchen-display/orders`): `cursor` (leído en la misma transacción y antes que
  las tarjetas), `server_time`, `display`, `establishment`, `license`, `orders` y `receipts_pending`. Una **tarjeta** es
  una cuenta en las estaciones de la pantalla, en su ronda en curso (una ronda nueva empieza cuando llega algo y todo lo
  anterior ya estaba listo o cancelado): `title` (la mesa o «Para llevar»), `subtitle` (la cuenta o el cliente),
  `waiter_name`, `sent_at`, `elapsed_seconds`, `status` (`open`, o `cancelled` si se cerró por una cancelación y nadie
  la ha marcado, hasta 30 minutos) e `items`: cada platillo con `quantity`, `status` (`pending`, `ready`, `cancelled`),
  `is_new` («NUEVO»), `pending_change`, `tracking`, `notes`, `parts` (los renglones de la comanda impresa, sin precios) y
  sus `tasks` (`{id, version_id}`). Sin el cupo: `KITCHEN_DISPLAY_SEAT_RELEASED` o **409
  `KITCHEN_DISPLAY_NOT_CONNECTED`** (volver a conectar).
- **`markKitchenDisplayItemsReady`** (`POST /kitchen-display/items/ready`) y **`markKitchenDisplayOrderReady`**
  (`POST /kitchen-display/orders/ready`), con `{tasks: [{id, version_id}]}` (1 a 1000): idempotentes por estado y
  versión (sin `operation_id`; repetir responde `updated: 0` con `skipped` `already_ready`); lo cancelado o cambiado
  (`cancelled`, `changed`) se informa y no impide lo demás. El pedido completo marca lo pendiente (en una estación «por
  pedido», el pedido de esa estación) y da por vistas las cancelaciones (`dismissed`); en `items/ready`, una estación
  «por pedido» es 400 `KITCHEN_VALIDATION`. Una tarea de otra estación: 403 `STATION_SCOPE_DENIED` sin marcar nada.
  **Marcar listo dispara el aviso de platillos listos** al mesero, como desde el escritorio.
- **`getKitchenDisplayRecent`** (`GET /kitchen-display/recent`) y **`recoverKitchenDisplayItems`**
  (`POST /kitchen-display/recover`): lo marcado en los últimos 30 minutos se puede regresar a su estado anterior; no
  avisa al mesero y borra el aviso que todavía no le llegaba (volver a marcar sí avisa). Fuera de la ventana: 409
  `KITCHEN_NOT_RECOVERABLE`. El modo Cocina del escritorio sigue sin poder retroceder un «Listo».
- **`acknowledgeKitchenDisplayReceipts`** (`POST /kitchen-display/receipts`, `{receipts: [{ticket_id, station_id}]}`):
  el acuse de recepción de la 9F con el dispositivo y sin usuario, para las comandas de `receipts_pending`. Idempotente.
- **`checkKitchenDisplaySettingsAccess`** (`POST /kitchen-display/settings-access`, `{username, password}`): la
  contraseña de quien puede administrar terminales (`devices.manage`), sin crear sesión ni devolver token:
  `{authorized: true}`, 401 `AUTHORIZATION_INVALID`, 429 `AUTHORIZATION_THROTTLED` (comparte el límite del inicio de
  sesión) o 403 `PERMISSION_DENIED`. El usuario o la contraseña vacíos responden 400 `VALIDATION_ERROR`; un usuario de
  más de 40 caracteres o una contraseña de más de 256, 401 `AUTHORIZATION_INVALID` sin contar un intento (revisión R1,
  K1-D29).
- **`unpairKitchenDisplay`** (`POST /kitchen-display/unpair`, `{username, password}`, K1-D32): «Volver a emparejar» en
  la tableta. Las mismas validaciones y respuestas de error que `checkKitchenDisplaySettingsAccess`, con el mismo límite
  de intentos (compartido entre las dos rutas). Con el administrador responde 200 `{}` y revoca la propia pantalla igual
  que «Revocar» en Terminales (`POST devices/{id}/revoke`): suelta su cupo de pantalla de cocina, el canal de eventos se
  corta con `interrupted`
  `DEVICE_REVOKED` y desde entonces toda petición de la pantalla responde 401 `DEVICE_REVOKED`. La auditoría
  `kitchen_display.unpaired` lleva al administrador como autor y a la pantalla como dispositivo. No exige cupo (también
  sin cupo o con el cupo liberado) y se permite en cualquier estado de la licencia y con la hora incorrecta. Así la
  pantalla nueva encuentra libre el cupo de la vieja.
- **Licencia y hora**: Vencida y Revocada muestran y marcan; Sin activar responde `LICENSE_NOT_ACTIVATED` en todo menos
  el canal de eventos, `getLicenseStatus`, los ajustes y «Volver a emparejar»; con la hora no confiable se lee,
  pero marcar, recuperar y el acuse responden `SYSTEM_CLOCK_INVALID`.
- **Eventos de la pantalla** (`streamEvents` con su credencial; solo `after`): `license.changed`,
  `kitchen_display.configuration.changed` (ámbito `configuration`, con la pantalla o sin agregado: sus estaciones, letra,
  tema, sonido o cupo, o la configuración general de cocina), los eventos de cocina de sus estaciones
  (`kitchen.ticket.created`, `kitchen.state.changed`, `kitchen.change.pending`, `kitchen.kds.received`) y los cambios de
  encabezado de las cuentas con tareas en sus estaciones (`restaurant.account.updated`, `.move`, `.assign`, `.merged`,
  `.split`, `.cancelled` y `restaurant.items.transferred`). Ninguno lleva datos. **Revocar** la pantalla manda
  `interrupted` con `DEVICE_REVOKED` en menos de un segundo, y una petición suya que todavía esperaba responde 401
  `DEVICE_REVOKED` (revisión R1, K1-D29).
- **Versión instalada** (para los tres tipos): Go guarda `X-Client-Version` de cada petición autenticada; Terminales
  muestra la instalada aunque se haya actualizado encima.
- **Terminales** (administración, en `API_CONTRACTS.md`): `GET devices` y `devices/{id}/configuration` traen
  `kitchen_display` (letra, tema, sonido, volumen y `seat_released_at`), `online`, `app_version` y `seats`; la
  configuración, además, `kitchen_display_station_options`. `PATCH devices/{id}` acepta `kitchen_display_text_size`,
  `kitchen_display_theme`, `kitchen_display_sound` y `kitchen_display_volume` (solo en una pantalla de cocina); las
  estaciones se eligen con `PUT kitchen/access` (solo las de recepción «pantalla» o «impresora y pantalla»); los límites
  de color con `PUT kitchen/timing` (`display_warning_minutes`, `display_late_minutes`, con `kitchen.timing.manage`).
  Cada cambio llega a la pantalla al momento. `GET kitchen/access` (Cocina › Estaciones › Computadoras en modo Cocina; hasta la K1.1, «Terminales de cocina») ya no
  lista las pantallas: sus estaciones se eligen en Terminales. «Liberar cupo» (`POST devices/{id}/seat/release`) **no
  es definitivo** (K1-D30): la pantalla lo puede pedir otra vez con «Usar esta pantalla» (`take_seat: true`); para que
  deje de usarse, «Revocar» (`POST devices/{id}/revoke`).

## Configuración guiada de cocina (etapa K1.1)

Capacidad `kitchen-coverage-v1` (servidor 0.17.0, esquema 30). Sin ella el escritorio esconde el asistente al emparejar
una pantalla de cocina, el diagnóstico de Terminales, «Productos sin ruta» y la lista «Sin ruta» de Enrutamiento, y deja
el panel de cocina como antes. Decisiones K11-D1 a K11-D14 en [ETAPA_K1_1_AVANCE.md](ETAPA_K1_1_AVANCE.md).

- **Un envío nunca se detiene por la configuración** (K11-D1). Lo que tiene ruta llega a sus estaciones activas aunque
  el mismo pedido lleve productos sin ruta; de una ruta se omiten las estaciones desactivadas; una impresora
  desactivada no detiene nada (el trabajo espera en «Requiere intervención» y con «Impresora y pantalla» la pantalla lo
  recibe igual). Un producto sin ruta (o cuya ruta solo va a estaciones desactivadas) sigue **«Productos sin ruta»**:
  «No necesitan preparación» (por omisión: sin tarea, no detiene nada ni cierra sola una tarjeta) o «Enviar a una
  estación». Toda unidad del envío se libera una vez, con o sin tarea. Ningún envío nuevo queda `blocked`; la cuenta
  casi nunca dice «Enviado · sin confirmar en cocina» (`pending_release`).
- **`getKitchenCoverage`** (`GET /kitchen/coverage`, `kitchen.stations.read`): solo lectura. Go resuelve cada producto
  activo con la misma función que el envío (el cliente no calcula rutas) y responde `KitchenCoverage`:
  - `unrouted` (`KitchenUnrouted`): `station_id`, `station_name`, `station_active` (null sin estación elegida) y
    `effective` (`none`: no necesitan preparación; `station`: van a esa estación, activa).
  - `stations`: todas, activas o no, en el orden de Estaciones, con `reception`, `printer` (`{id, name, active}` o
    null), `categories` (las de su ruta de categoría, con cuántos productos llegan por ella), `products` (las
    excepciones por producto), `receives_unrouted` y `display_ids` (las pantallas que la muestran). A una estación
    desactivada no le llega nada.
  - `no_preparation` (rutas «Sin preparación»), `unrouted_items` (lo que no va a ninguna estación por una ruta, por
    categoría, con `whole_category` y el `reason` de cada producto: `no_route` o `inactive_station`; un combo con
    componentes no se lista), `categories` (todas las activas con su ruta de categoría: `route_id`, `route_revision`,
    `route_mode` y `station_ids`, para crearla con `POST kitchen/routes` o cambiarla con `PATCH kitchen/routes/{id}`) y
    `displays` (las pantallas de cocina no revocadas con las estaciones activas de pantalla que muestran).
  - `warnings` (`KitchenCoverageWarning`), con el texto listo y los ids de lo que hay que corregir: `display_without_stations`
    («Esta pantalla no tiene estaciones.»), `display_no_screen_stations` («Ninguna de sus estaciones recibe comandas en
    pantalla.»), `station_without_routes` («La estación Cocina no tiene categorías ni productos asignados.»),
    `route_station_inactive` («Extras va a Barra, que está desactivada: sus productos se tratan como productos sin
    ruta.»), `unrouted_station_inactive` («Los productos sin ruta iban a Barra, que está desactivada. Mientras siga así,
    no necesitan preparación.») y `station_printer_inactive` («La impresora Comandas de Cocina está desactivada: sus
    comandas esperan en la cola.»).
- **`saveKitchenUnrouted`** (`PUT /kitchen/unrouted`, `kitchen.routing.manage`):
  `{operation_id, station_id: uuid|null, expected_station_id: uuid|null}`. Responde el mismo `KitchenUnrouted`. Si lo
  guardado no es `expected_station_id`, **409 `KITCHEN_UNROUTED_CHANGED`** (volver a leer); una estación que no existe o
  está desactivada, 400 `KITCHEN_VALIDATION` («Elige una estación activa.»). Historial `unrouted.saved` y evento
  `kitchen.unrouted.changed` (ámbito `configuration`). `GET kitchen/settings` lo trae como `unrouted_station_id`; `PUT
kitchen/settings` y `PUT kitchen/timing` lo aceptan en el cuerpo y no lo cambian.
- **Pendientes de cuentas que ya no están abiertas** (K11-D4): al cerrar una cuenta (el cobro o la entrega que la
  liquida) o al cancelarla, Go da por terminado lo que la cocina nunca recibió: la liberación pasa a `cancelled`
  (historial `release.dismissed`) y el aviso pendiente recibe `dismissed_at` (`change.dismissed`), con el motivo y el
  actor de la operación, y publica `kitchen.releases.changed`. La pertenencia es la actual de las unidades: lo combinado,
  dividido o transferido a una cuenta abierta sigue pendiente, y un pedido para llevar cobrado y sin entregar sigue
  abierto (su pedido programado llega a la cocina a su hora). Reabrir una cuenta no revive lo terminado. La 0030 aplica
  lo mismo a lo que ya existía. Los motivos (`after_value.reason` del historial y `dismissed_reason`) son una lista
  cerrada: `account_not_open` (la 0030), `account_closed` (al cerrar) y `account_cancelled` (al cancelar).
- **`getKitchenBoard`** (`GET /kitchen/board`, `kitchen.states.read`; ya existía, la etapa K1.1 lo agrega al
  contrato): las tareas de Preparación y, con `kitchen.stations.all`, el panel «Por enviar a cocina». `releases` trae
  solo lo que sigue esperando de cuentas abiertas (`pending`, `scheduled` o, solo de antes de la 0.17.0, `blocked`) con
  `folio` y `account_name`; `pending_changes`, solo los avisos no terminados, cada uno con **`inactive_stations`**
  (`[{id, name}]`, opcional): las estaciones desactivadas que tienen la comanda y a las que no se pudo avisar. Sin ese
  campo (un servidor anterior), el escritorio muestra las advertencias de Go tal cual.
- **`releaseKitchenOrder`** (`POST /kitchen/releases/{id}/release`, `{operation_id, revision}`; `kitchen.release` y
  `kitchen.stations.all`, y `kitchen.release_early` antes de su hora): «Enviar a cocina ahora». Responde la liberación
  (`KitchenRelease`), ya `released` (o `cancelled` si no le queda nada). Con una ya enviada, cancelada o de una cuenta que
  ya no está abierta, **409 `KITCHEN_RELEASE_NOT_PENDING`** («Este pedido ya no está pendiente.»). Repetir con el mismo
  `operation_id` devuelve la respuesta guardada.
- **`retryKitchenChange`** (`POST /kitchen/changes/{event_id}/retry`, `{operation_id, revision}`; `kitchen.release` y
  `kitchen.stations.all`): «Volver a avisar» a la estación que tenía la comanda, si ya está activa (`{reviewed: true}`).
  Con un aviso ya terminado, **409 `KITCHEN_CHANGE_NOT_PENDING`** («Este aviso ya no está pendiente.»).

## Uniones de mesas y mesas divisibles · etapa M1

Capacidad `table-unions-v1` (servidor 0.18.0, esquema 31). Sin ella el escritorio y Android esconden «Unir con…», el
contorno de la unión, el marco y el atajo de una mesa divisible y la administración de grupos. Decisiones M1-D1 a M1-D43
y el contrato de la etapa en [ETAPA_M1_AVANCE.md](ETAPA_M1_AVANCE.md). Go decide todo (el nombre, la capacidad, qué
mesas se pueden unir y qué pasa con las cuentas); el cliente solo muestra lo que responde.

- **Modelo** (M1-D1): una unión es un conjunto de mesas del mismo área que se comporta como una sola mesa. Una cuenta es
  de la unión porque su `table_id` es una mesa de la unión; `table_id` y `table_name` de la cuenta siguen siendo los de
  su mesa (la 0.4.1 los entiende igual) y `Account.table_union` (`{id, name, table_ids}` o null) dice su unión. Una mesa
  nunca está en dos uniones abiertas (lock 7820148305 y un índice único).
- **Nombre** (M1-D2): las mesas en orden natural del nombre (sin distinguir mayúsculas: «2 + 10»); «Mesa 5 + 6» si todas
  empiezan con la palabra «Mesa», «5 + 6» si no; una unión con todas las secciones de un grupo, y nada más, se llama
  como el grupo («Mesa 3», con `group_id`). La capacidad es la suma. Una cuenta sin nombre propio en una unión se llama
  como la unión, toma el nombre nuevo al agregar o quitar mesas y vuelve al de su mesa al deshacerse (sin subir su
  revisión: un cambio de mesas no es una edición de la cuenta). **El nombre de una cuenta admite hasta 100 caracteres**
  (M1-D29): si el de la unión pasa de ahí, la referencia de la cuenta se recorta en el último « + » que quepa, sin partir
  el nombre de una mesa, y termina en « + …» («Terraza 1 + Terraza 2 + … + Terraza 8 + …»). La unión conserva su nombre
  completo en el mapa, la lista, los documentos, la comanda y el KDS (que no repite la referencia como subtítulo).
- **Lecturas**: `getRestaurantOverview` y `getRecoveryState` agregan `unions` (`TableUnion`, solo abiertas) y `groups`
  (`TableGroup`, solo activos; en el estado, null sin `restaurant.tables.read`). Cada `Table` agrega `union_id` y
  `group_id`; **una mesa unida tiene el estado, las cuentas, el saldo, el tiempo y `long_open` de la unión** (M1-D10), así
  que no se desactiva, no se pone fuera de servicio y no cambia de área (`TABLE_IN_UNION`). `listAccounts?table_id=X`
  de una mesa unida devuelve las cuentas abiertas de toda la unión. `getTableUnion` (`GET
/restaurant/table-unions/{id}`, `restaurant.tables.read`) es la unión (también deshecha, `state: dissolved`) con sus
  mesas y su historial: `joined` (una fila por mesa inicial), `table_added`, `table_removed` y `dissolved`, con
  `user_name` y `device_name`. Las horas de una unión (apertura, entrada y salida de mesas, deshacerse y su historial)
  son las del orden en que Go aplicó los cambios (`clock_timestamp()` con el lock tomado, M1-D30) y el historial va en
  el orden de su secuencia.
- **`previewTableUnion`** (`POST /restaurant/table-unions/preview`, `restaurant.tables.join`, sin `operation_id`, no
  escribe): `{table_ids}` (todas, al menos dos; la primera es la mesa de inicio), `{group_id}` (el atajo del grupo) o
  `{union_id, table_ids}` (las que se agregan) → `{name, seats, table_ids, problems: [{code, message, table_id}]}`.
  `problems` vacío = se puede; cada problema es el rechazo que daría unir.
- **Unir** (§1.1 y M1-D9): con todas las mesas libres, **la unión vive solo en la pantalla** hasta el primer producto y
  nace en **`openAccount`** con `union_table_ids` (las otras mesas) o `union_group_id` (`table_id` es una sección del
  grupo), en la misma operación que la cuenta; si una mesa se ocupó mientras tanto, 409 sin guardar nada (el cliente
  conserva lo capturado). Desde una mesa ocupada, **`createTableUnion`** (`POST /restaurant/table-unions`,
  `{operation_id, start_table_id, table_ids | group_id}`) une al momento: sus cuentas quedan en la unión; las que se
  agregan deben estar libres. Con todas libres responde **409 `TABLE_UNION_DEFERRED`** («La unión se guarda con el primer
  producto.»). Para crecer se empieza desde la ocupada; dos ocupadas no se unen («Combinar cuentas»).
- **`addTableToUnion`** (`POST /restaurant/table-unions/{id}/tables`, `{operation_id, revision, table_id}`) y
  **`removeTableFromUnion`** (`POST /restaurant/table-unions/{id}/tables/{table_id}/remove`, `{operation_id,
revision}` → `{union, dissolved}`): agregar una mesa libre del mismo área; quitar una mesa no saca ninguna cuenta de la
  unión (las de esa mesa pasan a la primera que queda). Si queda una sola mesa, la unión se deshace (`dissolved: true`,
  `union.state: dissolved`) y las cuentas quedan en esa mesa.
- **Se deshace sola** (M1-D7) al quedarse sin cuentas abiertas: cobrar, cancelar, descartar, liberar, combinar en otra
  mesa o mover la última cuenta fuera de la unión. Una cuenta que una devolución reabre vuelve a su mesa; si esa mesa
  está en una unión abierta, queda en esa unión.
- **`seen_union_id`** en `openAccount` (opcional): la unión que la terminal veía en la mesa (null si ninguna). Si viene y
  la mesa está en otra unión, **409 `TABLE_IN_UNION`** con `details.union` y `details.accounts`. Si la mesa ya no está
  unida y **la unión vista sigue abierta** (otra terminal quitó la mesa mientras tanto), **409 `TABLE_UNION_CONFLICT`**
  con `details.union` (la vigente), sin guardar nada: el cliente conserva lo capturado (M1-D32). Si la unión vista ya se
  deshizo y la mesa está libre, la cuenta se abre como siempre. Sin el campo (la 0.4.1), `seen_account_ids` se revisa
  contra todas las cuentas de la unión (`TABLE_HAS_ACCOUNT`, como hoy). La cola sin conexión no cambia (su tabla de
  abajo).
- **Mesas divisibles** (§3 y M1-D4): **`createTableGroup`** (`POST /restaurant/table-groups`, `{operation_id, area_id,
name, table_ids}`) y **`updateTableGroup`** (`PATCH /restaurant/table-groups/{id}`, `{operation_id, revision, name?,
table_ids?, active?}`; `active: false` lo quita y su nombre vuelve a estar libre), con `restaurant.tables.manage`.
  Responden `{group}`. Cada sección es una mesa normal. El atajo del grupo es `union_group_id`; una sección ocupada lo
  impide (`TABLE_GROUP_SECTION_OCCUPIED`) y se crece desde ella con `createTableUnion` (si une todas, se llama como el
  grupo). Un grupo con una sección unida no se cambia (`TABLE_GROUP_IN_USE`) y una sección no cambia de área
  (`TABLE_GROUP_SECTION_AREA`).
- **Rechazos** (409 salvo que se diga, `{error: {code, message, details}}`; `message` exacto, para mostrarse; `{mesa}`
  es «Mesa 6» con una mesa «6» o «Mesa 6»; `details.table_id` y `details.union_id` cuando aplica):

  | Código                         | Cuándo                                                                                                                                                                    | Texto                                                                                                |
  | ------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
  | `TABLE_UNION_AREA`             | Mesas de áreas distintas (también en grupos)                                                                                                                              | «Las mesas deben ser de la misma área.»                                                              |
  | `TABLE_UNION_OCCUPIED`         | Una mesa que se agrega tiene cuentas abiertas                                                                                                                             | «Solo se pueden unir mesas libres: la {mesa} ya está ocupada.»                                       |
  | `TABLE_UNION_BOTH_OCCUPIED`    | La de inicio y otra tienen cuentas abiertas                                                                                                                               | «La {mesa A} y la {mesa B} tienen cuentas abiertas. Para juntar sus cuentas usa «Combinar cuentas».» |
  | `TABLE_UNION_UNAVAILABLE`      | Mesa inactiva o fuera de servicio                                                                                                                                         | «La {mesa} está fuera de servicio o desactivada.»                                                    |
  | `TABLE_IN_UNION`               | La mesa ya está unida (también si lo detecta el índice único de la base, M1-D31); `seen_union_id` distinto; cambiar de área                                               | «La {mesa} ya está unida con otras mesas ({unión}).»                                                 |
  | `TABLE_GROUP_SECTION_OCCUPIED` | Atajo del grupo con una sección ocupada                                                                                                                                   | «La sección {nombre} está ocupada. Únela con las secciones libres para crecer.»                      |
  | `TABLE_UNION_NOT_OPEN`         | La unión ya se deshizo                                                                                                                                                    | «Esta unión de mesas ya se deshizo.»                                                                 |
  | `TABLE_UNION_CONFLICT`         | Revisión distinta; `openAccount` con `seen_union_id` de una unión abierta que ya no tiene la mesa (M1-D32)                                                                | «La unión cambió en otra terminal. Revisa las mesas e inténtalo otra vez.»                           |
  | `TABLE_UNION_DEFERRED`         | `createTableUnion` con todas libres                                                                                                                                       | «La unión se guarda con el primer producto.»                                                         |
  | `TABLE_GROUP_NAME_TAKEN`       | Nombre de grupo repetido en el área (mesas y grupos activos); también al crear, renombrar o cambiar de área una mesa con el nombre de un grupo activo de su área (M1-D33) | «Ya hay una mesa o un grupo con ese nombre en esta área.»                                            |
  | `TABLE_GROUP_SECTION_TAKEN`    | La mesa ya es sección de otro grupo                                                                                                                                       | «La {mesa} ya es parte del grupo {grupo}.»                                                           |
  | `TABLE_GROUP_IN_USE`           | Cambiar o quitar un grupo con una sección unida                                                                                                                           | «El grupo tiene mesas unidas. Cámbialo cuando se liberen.»                                           |
  | `TABLE_GROUP_SECTION_AREA`     | Cambiar de área una sección                                                                                                                                               | «Quita la mesa del grupo antes de cambiarla de área.»                                                |

  Menos de dos mesas, una mesa repetida o un identificador inválido: 400 `OPERATION_VALIDATION`. Sin «Unir mesas»: 403
  `PERMISSION_DENIED`.

- **Permiso «Unir mesas»** (`restaurant.tables.join`, grupo «Mesas y cuentas», `requires: accounts.open,
restaurant.tables.read`; M1-D8): lo piden la vista previa, unir, agregar, quitar y la unión con el primer producto. Está
  en los roles de fábrica Mesero, Cajero y Supervisor (el Administrador recibe todos), en «Restablecer permisos
  predeterminados», en la vista sencilla («Atender mesas») y en la lista de permisos de mesero (sesión con PIN). La
  migración 0031 lo concede a los roles existentes Administrador, Mesero, Cajero y Supervisor que ya abren cuentas y ven
  las mesas.
- **Idempotencia y eventos**: cada escritura con su `operation_id` (otra petición con la misma clave y otro cuerpo, 409
  `IDEMPOTENCY_CONFLICT`). En la misma transacción: `restaurant.table-unions.changed` o `restaurant.table-groups.changed`
  y, por cada cuenta abierta afectada, `restaurant.account.table_union` (también en su historial, con quién y la
  terminal); la pantalla de cocina lo recibe y vuelve a leer el encabezado de la tarjeta.
- **Cola sin conexión** (M1-D13): `destination.seen_union_id` (opcional; la 0.4.1 no lo manda). Un pedido a una mesa que
  al llegar está en una unión va a la unión: las partidas ya recibidas (`items_in_account`) y las cuentas no vistas
  (`table_has_account`, aceptable: «La {mesa} ahora está unida con otras mesas ({unión}) y tiene cuentas abiertas.
  Confirma para abrir otra cuenta en la unión o envía el pedido a esa cuenta.») se buscan en todas sus mesas; sin
  cuentas no vistas, la cuenta nueva queda en la unión. Si la unión que vio el mesero ya no existe y la mesa está libre,
  o la mesa salió de la unión, cuenta nueva en la mesa; si la ocupó otra cuenta, `table_has_account` como siempre. Con
  `destination.account_id`, a esa cuenta esté donde esté (o `account_closed`). No hay tipos de cambio nuevos, y una
  unión que solo estaba en la pantalla nunca entra en la cola.
- **El nombre en los lectores** (M1-D14): la precuenta, el ticket y el comprobante («Mesa 5 + 6»), la comanda («Salón ·
  Mesa 5 + 6»), el `title` del KDS, Preparación, los avisos de platillos listos, «En curso» y las cancelaciones de los
  reportes, y la venta: `sales_recognitions` guarda la unión al reconocer (`table_union_id`, `table_union_name`,
  `table_union_tables`); «Ventas de salón» la muestra en un solo renglón sin repartirla y el filtro de una mesa incluye
  las uniones en las que estuvo (M1-D3). **Lo cerrado no compara horas** (M1-D30): los documentos de una cuenta
  cobrada (también `finance.table_name` y la reimpresión) leen el lugar de su venta, escrita en la misma transacción que
  el cierre, y una cuenta cancelada guarda su unión al cancelarse (`account_cancellations.table_union_id` y
  `table_union_name`), que leen «Cuentas canceladas» y sus documentos. Así el ticket dice lo mismo que la venta aunque
  otra terminal cambie la unión con milisegundos de diferencia.
- **Preparación sin etiqueta** (§5.2; no depende de la capacidad): `ConfirmedLine.preparation_required` es false si el
  renglón ya se liberó y ninguna de sus unidades generó tarea de preparación (producto sin ruta con «No necesitan
  preparación», ruta «Sin preparación»); antes de liberarse es true, y un combo con algún componente con tarea también.
  `Account.preparation_required` es true si algún renglón vigente lo es (sin productos enviados, true). Con false, el
  cliente no pone ninguna etiqueta de cocina; un cliente que no recibe el campo lo trata como true.
- **Quitar la hora envía** (§5.3, M1-D17): quitar la hora a un pedido programado (`PATCH restaurant/accounts/{id}` sin
  `scheduled_local`) lo envía a cocina en la misma transacción, como un pedido sin hora; la respuesta ya trae la
  preparación vigente. Antes quedaba «Por enviar a cocina» (K11-D9).
- **Licencia**: la vista previa y `getTableUnion` son lecturas; unir, agregar y quitar son «reorganizar lo capturado»
  (como mover y combinar); los grupos son administración (como las mesas y el plano). Sin cambio de cupos.

## Licencia del servidor principal (etapa L1, fase B)

Capacidad `license-v1` (servidor 0.15.0). La licencia es de la computadora principal: solo Go habla con el servidor de
licencias (contrato de licencias §1). El escritorio y Android **solo muestran** el estado y los códigos de error.

- **`getLicenseStatus`** (`GET /license/status`):
  - **Con sesión**, el estado completo (`LicenseStatus`). Ver el estado no pide permiso.
    - `state`: `active` (vigente), `grace` (tolerancia), `expired` (vencida), `revoked` (revocada; el motivo va en
      `revocation_reason`: `deactivated`, `transferred` o `revoked`), `not_activated` o `not_activated_with_data`
      (sin activar, con datos).
    - `license`: plan, cliente, cupos (`limits`), vencimiento (`expires_at`, o `perpetual`), `grace_days` y
      `grace_ends_at`; `null` sin licencia válida. También `license_id`, `activation_id`, `licensee_name`,
      `license_type` (`perpetual`, `subscription` o `trial`), `billing_period`, `license_revision`, `plan`
      (`plan_id`, `name` y `custom`), `features`, `issued_at`, `period_starts_at` y `updates_until`, tal como los firmó
      el servidor de licencias. Desde la etapa L2, `cloud`: «Reportes en línea» (ver la sección siguiente).
    - `copied`: la instalación se copió de otra computadora. `machine_unverified` e `identity_unavailable`: no se pudo
      comprobar la computadora o falta su identidad.
    - `environment`: `test` en las versiones de desarrollo (servidor de licencias de pruebas).
    - `server_id`; `effective_now`, la hora con que Go calculó el estado (el máximo del reloj de la computadora
      principal y la última hora confiable, §5.6 del contrato de licencias); `can_manage`, si quien consulta tiene
      «Administrar la licencia», e `identity_regeneration_available`, si esa persona puede crear una identidad nueva (una
      instalación copiada, en la computadora principal).
  - **Con solo la credencial del dispositivo** (sin `Authorization`), el resumen `LicenseDeviceSummary`: `state`,
    `environment` y `copied`. Sirve al teléfono o la tableta en «¿Quién eres?».
- **La gestión** (activar, transferir, buscar actualización, liberar, la solicitud y el archivo sin internet, y la
  identidad nueva de una instalación copiada) es del escritorio, con el permiso «Administrar la licencia»
  (`license.manage`, solo el rol Administrador de fábrica). No es de este contrato: va en `API_CONTRACTS.md`.
- **Códigos de las rutas de la licencia** (los da Go, con su texto en español; nunca el mensaje del servidor de
  licencias):

  | Código                        | Estado | Caso                                                                                                                                                                                        |
  | ----------------------------- | ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
  | `LICENSE_KEY_INVALID_FORMAT`  | 400    | El código no tiene el formato: 15 símbolos en grupos de 3, 4, 4 y 4 (desde la etapa L2, exactamente el `pattern` y el `maxLength` de `license_key` del contrato de licencias v1.1.1, §8.3). |
  | `LICENSE_KEY_NOT_FOUND`       | 404    | No existe una licencia con ese código.                                                                                                                                                      |
  | `LICENSE_SERVER_REVOKED`      | 409    | La licencia fue revocada.                                                                                                                                                                   |
  | `LICENSE_ACTIVATION_LIMIT`    | 409    | Activa en otra computadora; `details.transfer_available` dice si se puede transferir.                                                                                                       |
  | `LICENSE_TRANSFER_LIMIT`      | 409    | Tiene una transferencia pendiente: «Comunícate con soporte».                                                                                                                                |
  | `LICENSE_INSTALLATION_COPIED` | 409    | La instalación se copió de otra computadora: antes hay que crear una identidad nueva.                                                                                                       |
  | `LICENSE_NOT_ACTIVATED`       | 409    | Buscar actualización, liberar o la solicitud de renovar o liberar sin una licencia activada.                                                                                                |
  | `LICENSE_SERVER_BUSY`         | 429    | Demasiados intentos; `details.retry_after_seconds`.                                                                                                                                         |
  | `LICENSE_SERVER_UNAVAILABLE`  | 503    | Sin conexión, falla temporal o TLS; `details.reason`. La licencia instalada no cambia.                                                                                                      |
  | `LICENSE_SERVER_ERROR`        | 502    | El servidor de licencias rechazó la operación o respondió algo inesperado.                                                                                                                  |
  | `LICENSE_RESPONSE_INVALID`    | 502    | La licencia recibida no pasó la verificación y no se instaló; `details.reason`.                                                                                                             |
  | `LICENSE_FILE_INVALID`        | 400    | El archivo `.lic` no es válido para esta computadora; `details.reason`.                                                                                                                     |
  | `LICENSE_STATE_NOT_SAVED`     | 503    | No se pudo guardar la licencia; no cambió nada.                                                                                                                                             |
  | `IDENTITY_UNAVAILABLE`        | 503    | Falta la identidad o no se pudo comprobar la computadora (`details.reason`).                                                                                                                |

## «Reportes en línea»: la función `cloud` de la licencia (etapa L2, Fase E)

Capacidad `license-cloud-v1` (servidor 0.19.0). El contrato de licencias v1.1.1 agrega funciones a la licencia (§4.1 y
§11.5); la única es `cloud` (ADEL POS Cloud), que en AD-EL POS se llama «Reportes en línea». Go la evalúa y los clientes
solo la muestran. No cambia nada de la operación: ningún estado, cupo ni operación depende de ella (el envío de datos a
la nube llegó en la etapa N1: sección siguiente).

- **`license.cloud`** (`LicenseCloud`) en `getLicenseStatus` con sesión (y en las respuestas de las rutas de la licencia
  del escritorio que devuelven el estado). No va en el resumen sin sesión (`LicenseDeviceSummary`) ni en `license` de
  `getIdentity` y `getRecoveryState` (`LicenseSummary`), que siguen igual.
  - `active`: la función está activa en `effective_now`, el ahora efectivo de la §5.6 (atrasar el reloj no la
    prolonga). **Es lo único que decide**: `features` es solo lo que se firmó.
  - `reason`: qué condición lo decidió: `active`, `grace` (activa, dentro de su propia tolerancia), `license_revoked`
    (licencia revocada, liberada o transferida), `license_expired`, `not_in_features`, `without_terms` (por ejemplo,
    una licencia 1.0), `malformed_terms` o `expired` (pasó `until` más su tolerancia).
  - `source` (`plan`, `addon` u otro texto, solo informativo), `until`, `grace_days` y `grace_ends_at` (`until` más
    `grace_days` días, exclusivo): la condición firmada, en UTC; `null` sin la función o con una condición mal formada.
- **Activa** solo si la licencia está `active` y vigente o en tolerancia, la trae en `features` y en `feature_terms`
  con una condición bien formada, y `effective_now` es anterior a `grace_ends_at`. La «hora no confiable» no la apaga.
- **Cambios**: un cambio en el panel de licencias llega con una revisión nueva, por «Buscar actualización» o por la
  consulta diaria, como cualquier cambio de la licencia. Ese cambio, y que la función entre en su tolerancia o la
  termine, publica `license.changed`.
- **Textos del escritorio** (Configuración › Licencia, línea «Reportes en línea»): «Incluido en el plan» (activa con
  `source: plan`); «Agregado activo hasta el <fecha>» (activa con otro `source`: la fecha es `until` o, en su
  tolerancia, `grace_ends_at`); «Agregado activo» (sin fecha); «No incluido» (inactiva por cualquier motivo). Sin la
  capacidad, la línea no se muestra. Android no la muestra.

## «Reportes en línea»: vincular, estado del envío y desconectar (etapa N1, Fase E)

Capacidad `cloud-link-v1` (servidor 0.20.0; desde la etapa N2, con `notice_version` obligatorio en `cloud/link` y
`checkpoint` en `cloud/status`: la 0.20.0 nunca se instaló, así que no hay escritorios que vinculen sin la versión del
aviso). Es del escritorio, con el permiso «Administrar Reportes en línea» (`cloud.manage`, solo el rol Administrador de
fábrica): no es de este contrato (`openapi.json`) y Android no la usa. La pantalla Configuración › Reportes en línea es
de la etapa N2 (`desktop/src/pages/cloud/`, con todos sus textos en `desktop/src/services/cloud.ts`; la guía del dueño
es [REPORTES_EN_LINEA.md](REPORTES_EN_LINEA.md)). El contrato con la nube es [nube/INTEGRACION.md](nube/INTEGRACION.md)
y `contracts/nube/v1/`; cómo está hecho el envío, [nube/ENVIO.md](nube/ENVIO.md); aquí solo las rutas de AD-EL POS
(`backend/internal/administration/cloud.go`).

Las cuatro piden `cloud.manage` (sin él, 403 `PERMISSION_DENIED`, auditado como denegación). Una ruta `cloud/*` que no
existe es 404 `NOT_FOUND` y otro método, 405 `METHOD_NOT_ALLOWED`. Los cuerpos no admiten propiedades desconocidas: un
cuerpo vacío o inválido, o sin `confirmed: true` en desconectar y en la época nueva, es 400 `VALIDATION_ERROR`. Dentro
de la transacción de la petición solo se valida; la red y lo local van después de confirmarla, con un plazo de 150 s.
El escritorio las espera hasta **155 s** (`CLOUD_TIMEOUT_SECONDS` de `api.rs`, operaciones `cloud_status`, `cloud_link`,
`cloud_unlink` y `cloud_new_epoch`; etapa N2), un poco más que Go, para que la respuesta de Go llegue siempre antes: con
los 12 s de siempre, un estado que espera a la nube terminaría como «Sin conexión con el servidor». El puente de
Playwright usa los mismos 155 s.

- **`GET cloud/status`**: el estado (`StatusView` de `internal/cloudsync`). Lo local, siempre el del momento, y, con
  una vinculación vigente, lo que responde `GET /api/v1/status` de la nube (con su propio plazo de 20 s: si la nube tarda
  o falla, responde lo local con `remote: null` y `remote_error`). Con el envío detenido (`stopped`) o la identidad
  negada (`identity`) no se consulta a la nube.
  - **La consulta a la nube se reutiliza** (N1-Y-D1): cada una gasta un desafío, y la nube admite 60 por minuto por
    dirección (contrato §16.2), los mismos que necesitan los lotes del envío. Una respuesta `200` se reutiliza **30 s**;
    un error, 10 s, o lo que pida su `Retry-After` (`rate_limited`, `unavailable`) hasta un minuto. Se guarda en la
    memoria del servidor por vinculación y época: vincular, desconectar, una época nueva (la de soporte o cualquier
    otra) y reiniciar el servidor la olvidan. Las llamadas que llegan mientras una consulta está en curso esperan esa
    misma respuesta, así que por muchas veces que se pida el estado la nube recibe a lo más una consulta por
    intervalo. No hay un parámetro para forzar la consulta: la pantalla puede pedir el estado tan seguido como quiera
    (lo local siempre es el del momento); la de la N2 lo pide al abrirse, cada 30 s mientras está abierta y con
    «Actualizar».
  - `available` (falso si la versión no tiene el envío: `state: unavailable` y todo lo demás vacío, salvo
    `default_address`), `state` (`unavailable`, `not_linked`, `stopped`, `identity`, `paused`, `sending` o
    `up_to_date`), `linked`, `cloud_url` (la dirección guardada, termina en `/api/v1`; desde la revisión de la N3, sin
    el puerto normal: `:443` con `https`, `:80` con `http`) y `default_address` (la de la compilación:
    `https://cloud.sicrat.com` en la de desarrollo y `null` en la de producción; desde la etapa N3, con `test_mode`, la
    de `ADEL_TEST_CLOUD_ADDRESS` si se dio, N3-D14).
  - `link` (`link_id`, `branch_name`, `account_name`, `linked_at`): «Conectado a _Cuenta — Sucursal_».
  - `last_accepted_at` («Última sincronización»: el último lote con `200`, que el motor anota al confirmarlo) y
    `last_contact_at` (la última respuesta `200` de la nube a cualquier llamada).
  - `history` (`started`, `sent_records`, `total_records`, `complete` y `percent`, entero de 0 a 100 calculado en Go):
    en la pantalla, «Subiendo historial: 45 %» o «Historial completo». `pending_batches` (`live`, `history`): en la
    pantalla, «Pendientes por enviar» como envíos.
  - `pause` (`reason`, `until`): el envío espera (la nube no responde, `rate_limited`, `cloud_inactive`,
    `account_suspended`). `stopped` (`scope`: `all`, `live` o `history`; `code`; `message`): dejó de enviar; con
    `installation_not_linked` o `installation_unlinked` el texto es «Esta sucursal ya no está conectada a ADEL POS
    Cloud.» y para volver hace falta otra clave; con `sequence_conflict`, `batch_id_conflict` o `epoch_superseded`, el
    texto de la nube y «Contacta a soporte.», sin repetirlo si el texto ya termina así, como los del contrato (etapa
    N2); la salida, si soporte lo indica, es `POST cloud/new-epoch`. `last_error`
    (`code`, `message`, `at`): el último error, con el texto de la nube.
  - `identity` (`reason`: `copied`, `machine_unverified` o `identity_unavailable`; `message`): la firma se niega y no
    se envía nada (el mismo estado que impide usar la licencia). En `remote_error`, la misma negativa lleva el código
    `identity`. Una firma negada por algo que no es la identidad no cambia `state` ni `identity`: queda en
    `last_error` (y en `remote_error` si fue al consultar) con su propio código, `identity_changed` (la identidad
    cambió a media operación; se reintenta en el siguiente ciclo) o `signature_failed` (un error del programa: avisar a
    soporte). No se envía nada.
  - `clock` (`warning`, `message`): «La fecha u hora de esta computadora está mal. Corrígela para que tus reportes en
    línea sean correctos.».
  - `cloud`: el objeto `cloud` de la respuesta más reciente de la nube (contrato §15.3): la última que recibió el
    trabajo de envío (un lote, la licencia) o la de `remote`, la que sea posterior; en esta pantalla manda sobre
    `license.cloud`. `clock` sale de la misma respuesta. `quarantined_records`: registros que la nube no pudo leer (un error del programa: avisar a
    soporte). `delayed` y `delayed_since`: una transacción de la base lleva más de 10 minutos abierta y retrasa el envío.
    `license` (`delivered`, `rejected_reason`): si la nube ya tiene la licencia vigente.
  - **`checkpoint`** (etapa N2, N2-D3): `{result, at, id}` o `null`. El **último corte de control que la nube comparó**
    (contrato §8.7 y §12.4), guardado en el estado del envío (`app.cloud_state`, migración 0034), así que sigue después
    de reiniciar el servidor. `result` es `match` (cuadró) o `mismatch` (no cuadró: la pantalla lo avisa con «Avisa a
    soporte»; soporte ve la alerta `control_mismatch` en la nube); `at`, cuándo llegó ese resultado (no es la hora del
    corte); `id`, el del corte, para soporte. Un `not_compared` no lo cambia; un `mismatch` reemplaza siempre al
    guardado; un `match` reemplaza a un `match`, pero **no a un `mismatch` de la misma época**: el aviso se queda hasta
    el primer resultado de una época posterior (la de «Empezar de nuevo el envío» por indicación de soporte, o una
    restauración), o hasta vincular o desconectar, que lo vacían (revisión N2, R-1: los cortes no cubren las mismas
    tablas, y dentro de una época lo que no cuadró no se corrige solo). Si el corte cambió, el estado se guarda en
    cuanto llega el resultado, antes de sacar el lote de la cola (revisión N2, R-2): ni un reinicio ni un guardado
    fallido al final del ciclo lo pierden. `null` sin vincular o mientras ningún corte se haya comparado (los cortes se
    comparan cuando termina la carga inicial).
  - `remote`: la respuesta de la nube (`link`, `cloud`, `data`, `last_contact_at`, `clock`, `server_time`).
    `remote_checked_at`: la hora de la consulta que se muestra, nueva o reutilizada (`null` si no se consultó);
    `remote_error.at` es la misma hora.
- **`POST cloud/link`** `{address?, link_code, notice_accepted: true, notice_version}`: vincular. `notice_accepted` es
  el aviso de qué datos se guardan en la nube (guía 1.4), que el dueño acepta en la pantalla, y **`notice_version`**
  (etapa N2, N2-D2) la versión de ese texto que mostró la pantalla (`^[A-Za-z0-9._-]{1,32}$`; hoy `"2"`, el aviso de la
  etapa N3 sin destino; la N2 mandaba `"1"`, que se sigue aceptando: un escritorio 0.21.0 con un servidor 0.22.0 la
  manda): sin cualquiera de los dos, o con una versión mal formada, `CLOUD_NOTICE_REQUIRED`. Go acepta cualquier versión
  bien formada; el texto de cada versión lo fija `desktop/src/services/cloud.ts`. Sin `address`, la de la compilación
  (la pantalla siempre la manda: la que ya viene escrita o la que escribió el dueño, N2-A2-D2). Go revisa la dirección,
  la clave (`CLD-XXXX-XXXX-XXXX`, en cualquier forma que normalice), la licencia vigente y la identidad sin llamar a la
  nube; confirma la transacción y después consulta `GET /api/health`: si la nube es de otro entorno que la licencia
  responde `CLOUD_OTHER_ENVIRONMENT` («Esta dirección es de otro entorno.») sin presentar la clave. Si es el mismo, pide
  el desafío, firma y vincula con la licencia vigente del gestor. Se puede vincular sin la función `cloud`: queda
  conectada y los lotes esperan a una licencia que la incluya. Solo se vincula sin una vinculación local o si la nube ya
  cerró la anterior (`installation_not_linked` o `installation_unlinked`); si no, `CLOUD_ALREADY_LINKED`. Si la nube
  conserva la época de este mismo par (vuelve a su sucursal), empieza una época nueva en la misma transacción que guarda
  la vinculación (motivo `relink_same_epoch`, contrato 5.7). Responde el estado (sin otra consulta a la nube). Se audita
  `cloud.linked` (dirección, `link_id`, sucursal, cuenta, `cloud_active`, `new_epoch` y `notice_version`) o
  `cloud.link_failed` (el código, `cloud_code` y `notice_version`), nunca la clave: el aviso aceptado queda auditado con
  quién (el actor de la fila) y cuándo (su hora). Desde la etapa N3, los dos llevan `method: "link_code"` (la conexión
  automática audita `method: "auto"`), con una respuesta de la nube vincular olvida la consulta guardada de la conexión
  automática, con `CLOUD_LOCAL_SAVE_FAILED` (la nube vinculó y aquí no se pudo guardar) `cloud.link_failed` lleva además
  `local_saved: false`, `link_id`, `account_name` y `branch_name` (revisión R-8), y las vinculaciones y desconectar van
  de una en una en el servidor (revisión R-7: la segunda espera y, si la primera vinculó, responde
  `CLOUD_ALREADY_LINKED`).
- **`POST cloud/unlink`** `{confirmed: true, force?}`: desconectar (`POST /api/v1/unlink`; la nube conserva los datos).
  Si la nube ya la había cerrado, solo se borra lo local. Si la nube no responde no se desconecta, salvo con
  `force: true`: entonces se desconecta solo aquí (la pantalla lo ofrece como «Desconectar solo en esta computadora»
  cuando desconectar responde `CLOUD_UNREACHABLE`, `CLOUD_UNAVAILABLE` o `CLOUD_BUSY`, N2-D9). Lo local borra la
  vinculación, los lotes pendientes, la tabla de salida y `cloud-link.json`, y conserva la dirección y la época.
  Responde `{cloud_unlinked, already_unlinked, status}`.
  Se audita `cloud.unlinked` (`force`, `cloud_unlinked`, `already_unlinked` y, si solo se desconectó aquí,
  `cloud_error`) o `cloud.unlink_failed` (el código). Desde la etapa N3 acepta además `elsewhere` y `address` (ver la
  sección de la conexión automática); sin `elsewhere`, nada cambia.
- **`POST cloud/new-epoch`** `{confirmed: true}`: empezar una **época nueva por indicación de soporte** (contrato §8.4 y
  §11.2): la salida de `sequence_conflict` (o `batch_id_conflict`) cuando soporte confirma que se restauró la carpeta de
  datos completa, que regresa las secuencias sin cambiar la época. Solo se usa si soporte lo pide: sin esa indicación,
  el mismo código avisa de una copia del equipo. En la pantalla es «Empezar de nuevo el envío», en la sección
  «Soporte técnico»; también es la salida de un corte de control que no cuadró (`checkpoint` en `mismatch`).
  - Pone una semilla nueva y hace lo mismo que una restauración: descarta los lotes pendientes, las dos secuencias
    vuelven a 1 y la carga inicial se envía completa otra vez. La nube lo ve como una base nueva (la alerta
    `data_restored`). La «Última sincronización» (`last_accepted_at`) no cambia hasta el siguiente `200`.
  - Quita las paradas de la época anterior: el flujo detenido por el conflicto, `epoch_superseded` y los errores del
    programa de este proceso.
  - No llama a la nube: el trabajo de envío despierta y envía en su ciclo. No toma ningún candado consultivo.
  - Sin vinculación, o si la nube ya la cerró (`installation_not_linked` o `installation_unlinked`: hace falta otra
    clave), responde `CLOUD_NOT_LINKED` sin cambiar nada.
  - Responde `{released, status}`: `released` son las paradas que quitó (`scope`: `live`, `history` o `all`; `code`),
    vacía si no había ninguna.
  - Se audita `cloud.new_epoch` (el motivo `support_request`, la época anterior y la nueva, y `released`) o
    `cloud.new_epoch_failed` (el código).
- **Clase en la tabla de la licencia**: `GET cloud/status` es una lectura (F6); vincular, desconectar y la época nueva
  son administración (F7): no se permiten sin activar ni con la hora no confiable. El envío en segundo plano no pasa por
  la puerta ni ocupa cupo.
- **Códigos** (con su texto en español; los rechazos de la nube traen `details.cloud_code` y su `message`, ya para
  mostrarse; con `installation_not_linked` e `installation_unlinked` el texto es «Esta sucursal ya no está conectada a
  ADEL POS Cloud.»):

  | Código                                                | Estado   | Caso                                                                                                                                                                                            |
  | ----------------------------------------------------- | -------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
  | `CLOUD_NOTICE_REQUIRED`                               | 400      | Falta aceptar el aviso, o su versión (`notice_version`) falta o está mal formada.                                                                                                               |
  | `CLOUD_ADDRESS_REQUIRED`                              | 400      | Sin dirección (la compilación de producción no trae una).                                                                                                                                       |
  | `CLOUD_ADDRESS_INVALID`                               | 400      | La dirección no es `https://` (o `http://` de loopback en la compilación de desarrollo), o trae usuario, consulta o fragmento.                                                                  |
  | `CLOUD_LINK_CODE_INVALID`                             | 400      | La clave no tiene la forma `CLD-XXXX-XXXX-XXXX` (se dice sin llamar a la nube).                                                                                                                 |
  | `CLOUD_LICENSE_REQUIRED`                              | 409      | Sin una licencia activada no hay nada que presentar.                                                                                                                                            |
  | `CLOUD_ALREADY_LINKED`                                | 409      | Ya está conectada: primero se desconecta.                                                                                                                                                       |
  | `CLOUD_NOT_LINKED`                                    | 409      | Desconectar o empezar una época nueva sin vinculación (o con la vinculación ya cerrada en la nube).                                                                                             |
  | `CLOUD_OTHER_ENVIRONMENT`                             | 409      | «Esta dirección es de otro entorno.» (`details.cloud_environment`, `details.license_environment`).                                                                                              |
  | `CLOUD_REJECTED`                                      | 409      | La nube rechazó: `link_code_invalid`, `license_invalid` (con `details.reason`), `license_not_assigned`, `installation_linked_elsewhere`, `relink_too_soon` (con `details.retry_after_seconds`)… |
  | `CLOUD_BUSY`                                          | 429      | `rate_limited`: esperar `details.retry_after_seconds`.                                                                                                                                          |
  | `CLOUD_UNAVAILABLE`                                   | 503      | La nube falló y se puede reintentar (`internal_error`, `unavailable`), o un error local inesperado (sin `details.cloud_code`).                                                                  |
  | `CLOUD_UNREACHABLE`                                   | 503      | Sin conexión, plazo agotado o TLS (`details.reason`).                                                                                                                                           |
  | `CLOUD_LOCAL_SAVE_FAILED`                             | 503      | La nube vinculó pero esta computadora no lo pudo guardar: el trabajo de envío la recupera solo con la dirección guardada.                                                                       |
  | `CLOUD_NOT_AVAILABLE`                                 | 503      | La versión no tiene el envío.                                                                                                                                                                   |
  | `CLOUD_IDENTITY_CHANGED`                              | 409      | La identidad cambió entre pedir el desafío y firmar (`details.reason: pair_mismatch`): no se firmó con otra llave ni salió nada; al reintentar se usa la vigente.                               |
  | `CLOUD_SIGNATURE_FAILED`                              | 500      | La firma se negó por un error del programa (`details.reason`: `not_cloud_message` o `unexpected`): no se envió nada; avisar a soporte.                                                          |
  | `LICENSE_INSTALLATION_COPIED`, `IDENTITY_UNAVAILABLE` | 409, 503 | La firma se niega por la identidad (los mismos de la licencia; `details.reason: machine_unverified` sin huella). Ninguna firma negada responde `LICENSE_SERVER_UNAVAILABLE`.                    |

- **El envío** (para entender el estado): solo en la computadora principal, en segundo plano, cada 5 minutos y sin
  esperar mientras haya lotes; `live` primero y la carga inicial entre envíos; espera creciente de 30 s a 30 min,
  `Retry-After`, una hora con `cloud_inactive` o `account_suspended`; ningún error borra un lote: solo un `200`. Cada
  licencia nueva aceptada (en línea o con archivo) se entrega a la nube en el siguiente ciclo, y al arrancar si la nube
  tiene una revisión menor. La dirección también se guarda fuera de la base (`cloud-link.json`, junto a la
  configuración) para recuperar la vinculación después de restaurar un respaldo anterior a ella.

## «Reportes en línea»: la conexión automática (etapa N3)

Capacidad `cloud-auto-link-v1` (servidor 0.22.0, esquema 35), junto a `cloud-link-v1`. Es la conexión automática del
contrato de la nube 1.1.0 (`contracts/nube/v1/`, §5 bis; guía [nube/INTEGRACION.md](nube/INTEGRACION.md) §1 bis) y,
desde la etapa N3.1 (servidor 0.22.1, la misma capacidad), del 1.1.1, que confirma el destino por el `branch_id` de la
sucursal (contrato §5 bis.3, 5 bis.5 a 5 bis.7 y 17.5; guía §1 bis.2 a 1 bis.5): si la
licencia de la computadora principal trae `cloud` y el propietario ya creó en ADEL POS Cloud la sucursal con ese
`license_id`, el punto de venta se vincula **sin clave**, después de que una persona con permiso acepta el aviso con el
destino. La clave de conexión (`cloud/link`) sigue igual. Sin la capacidad, el escritorio muestra solo la clave, como la
N2 (un escritorio 0.21.0 con un servidor 0.22.0 no la conoce y muestra solo la clave; `min_client_versions` no cambia).
Es del escritorio: no es de `openapi.json` y Android no la usa. Rutas en `backend/internal/administration/cloud.go`;
el servicio en `backend/internal/cloudsync/autolink.go`; la pantalla en `desktop/src/pages/cloud/CloudAutoLink.tsx` y
`CloudAutoNotice.tsx`, con sus textos en `desktop/src/services/cloud.ts`; lo que ve el dueño en
[REPORTES_EN_LINEA.md](REPORTES_EN_LINEA.md).

Lo común con las rutas de la N1: piden `cloud.manage` (sin él, 403 `PERMISSION_DENIED` antes de mirar el cuerpo y sin
tocar la nube); otra ruta `cloud/*` es 404 y otro método, 405; los cuerpos no admiten propiedades desconocidas (400
`VALIDATION_ERROR`); dentro de la transacción de la petición solo se valida y la red va después de confirmarla, con 150
s. Operaciones de Rust (`api.rs`): **`cloud_auto_status`** (`GET cloud/auto-check`, el plazo normal de 12 s: nunca llama
a la nube), **`cloud_auto_check`** (`POST cloud/auto-check`) y **`cloud_auto_link`** (`POST cloud/auto-link`), las dos
con los 155 s de `cloud_online`; el puente de Playwright usa los mismos plazos. En la tabla de la licencia, `GET` y
`POST cloud/auto-check` son lecturas (F6, como `GET cloud/status`: la consulta no cambia nada aquí ni en la nube, así
que también se puede con la hora no confiable) y `POST cloud/auto-link` es administración (F7), como `cloud/link`
(N3-B-D6).

- **`GET cloud/auto-check`**: lo guardado, **sin llamar a la nube** (`AutoStatusView`). Lo lee el aviso de la pantalla
  principal cada 60 s.
  - `available` (falso si la versión no tiene el envío; lo demás vacío), `server_id` (el de esta computadora),
    `default_address` (la misma cadena que la de `GET cloud/status`: la de la compilación tal como está, sin `/api/v1`,
    o con `test_mode` la de `ADEL_TEST_CLOUD_ADDRESS` tal como se dio; `null` en la compilación de producción) y
    `linked` (vinculada y no cerrada por la nube).
  - **`notice`** `{license_id, license_revision, checked_at}` o `null`: el aviso «Tu sucursal ya puede conectarse a
    Reportes en línea». No es `null` solo si la última consulta de fondo dijo `ready` para la licencia vigente (su
    SHA-256, migración 0035), la instalación sigue sin vincular (o con la vinculación cerrada por la nube) y la licencia
    sigue con `cloud` activa o en gracia. Vincular (con clave o sin ella) lo apaga. `license_id` y `license_revision`
    sirven para recordar en la computadora que se cerró (hasta la siguiente revisión).
  - `check`: la última respuesta de `POST cloud/auto-check` para la licencia y el par de ahora (con cualquier dirección
    y aunque ya no se reutilice), con `fresh: false` y `recheck_wait_seconds` calculado al momento (0 si ya venció);
    `null` si no hay, y después de vincular, desconectar o una vinculación que la nube rechazó, que la olvidan.
- **`POST cloud/auto-check`** `{address?}` (el cuerpo es opcional; sin dirección, la por omisión; se normaliza como en
  `cloud/link`): **la consulta**. Una consulta es `GET /api/health` (el entorno de la nube debe ser el de la licencia),
  un desafío `link` y `POST /api/v1/links/auto/check` (y, con `installation_linked_elsewhere`, `GET /api/v1/status`).
  No vincula ni se audita: no cambia nada. Sin la función `cloud` activa o en gracia no consulta (`not_applicable`).
  - **Reutilizada por llave y una a la vez por host** (N3-D6; revisión R-2): lo consultado se guarda por llave (la
    dirección base, el SHA-256 de la licencia y el `server_id`; hasta 8 llaves, sin vencer para la comparación de
    `cloud/auto-link`), y hay **una consulta a la vez por host**: las llamadas de la misma llave que llegan mientras
    está en curso esperan esa respuesta, y las de otra llave del mismo host esperan a que termine. La consulta tiene su
    propio plazo (60 s), independiente de la petición que la empezó. Una respuesta `200` de la nube, o un error que la
    nube respondió (también un `200` que no se pudo leer, revisión R-4), se reutiliza **2 minutos** (o lo que pida su
    `Retry-After`, si es mayor, hasta una hora); sin respuesta (red, plazo, TLS), 10 s. Con `test_mode`,
    `ADEL_TEST_CLOUD_AUTO_REUSE` (de 1 s a 2 min) cambia los 2 minutos. Lo guardado se olvida al vincular (con clave o
    sin ella) o al rechazar la nube una vinculación, al desconectar (también solo aquí) y al desconectar la otra
    vinculación; otra licencia es otra llave. Una firma negada no se guarda.
  - **La espera del host** (revisiones R-2 y R-3): el `Retry-After` de una consulta y el `rate_limited` de
    `POST /links/auto` o de su desafío (sin `Retry-After`, 1 minuto; hasta una hora) son una espera del host, compartida
    por todas las llaves y todas las terminales. Mientras dura, la consulta responde `200` con `state: "failed"`,
    `error` con `code: "CLOUD_BUSY"` y `retry_after_seconds`, y `recheck_wait_seconds`, los dos con lo que falta, y
    `fresh: false`, **sin llamar a la nube**; y `cloud/auto-link`, 429 `CLOUD_BUSY` (abajo). Las dos dicen `CLOUD_BUSY`
    sea cual sea el origen de la espera, también si la pidió un `503 unavailable` con `Retry-After` (revisión R-12): es
    una espera de Go, no una respuesta nueva de la nube. Olvidar lo consultado no la quita. `cloud/link` (la clave) no
    la mira.
  - **Errores de Go** (no se guardan): 403 `PERMISSION_DENIED`; 503 `CLOUD_NOT_AVAILABLE`; 400
    `CLOUD_ADDRESS_REQUIRED` o `CLOUD_ADDRESS_INVALID`; 409 `CLOUD_ALREADY_LINKED` (vinculada y no cerrada por la nube);
    409 `CLOUD_LICENSE_REQUIRED`; los de la identidad (`LICENSE_INSTALLATION_COPIED`, `IDENTITY_UNAVAILABLE`,
    `CLOUD_IDENTITY_CHANGED`, `CLOUD_SIGNATURE_FAILED`). Todo lo demás, también lo que pasó con la nube, es un **200**
    (`AutoCheckView`):

  | Campo                                                 | Qué es                                                                                                                                                                                                                                                                                                                                   |
  | ----------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
  | `state`                                               | El estado (tabla de abajo), calculado por Go: la pantalla no calcula nada                                                                                                                                                                                                                                                                |
  | `message`                                             | El `error.message` de la nube tal cual (ya para mostrarse); con `failed`, el texto del código de Go; vacío con `ready`, `ready_replacing`, `already_linked`, `unsupported` y `not_applicable`                                                                                                                                            |
  | `target`                                              | `{branch_id, account_name, branch_name, replaces_installation}`: el `link` de la consulta, con `ready`, `ready_replacing`, `already_linked` y los cuatro `replacement_*`; si no, `null`. `branch_id` (etapa N3.1, contrato 1.1.1) es el identificador de la sucursal, el que debe mandar `cloud/auto-link`; no viene si la nube es 1.1.0 |
  | `replacement`                                         | `{status, requested_at, decided_at}`: la solicitud de reemplazo de esta computadora, tal como la da la nube (`null` con `replacement_available`)                                                                                                                                                                                         |
  | `elsewhere`                                           | Con `linked_elsewhere`: `{account_name, branch_name}` de `GET /api/v1/status` en esa dirección, o `null` si no respondió                                                                                                                                                                                                                 |
  | `license_reason`                                      | Con `license_invalid`: `details.reason` de la nube (se registra; la pantalla no lo muestra)                                                                                                                                                                                                                                              |
  | `cloud`                                               | El objeto `cloud` de la consulta, o `null`                                                                                                                                                                                                                                                                                               |
  | `error`                                               | Con `failed`: `{code, message}` con los códigos de las rutas (`CLOUD_UNREACHABLE`, `CLOUD_OTHER_ENVIRONMENT`, `CLOUD_BUSY`, `CLOUD_UNAVAILABLE`, `CLOUD_REJECTED`), más `cloud_code` y `retry_after_seconds` solo cuando aplican (si no, no van); si no, `null`                                                                          |
  | `link_code`                                           | Si se ofrece la clave: siempre, salvo con `already_linked`, `account_suspended`, `linked_elsewhere` y `license_invalid`                                                                                                                                                                                                                  |
  | `intent`                                              | Lo que puede mandar `cloud/auto-link`: `connect`, `recover` o `replace`; `null` si no hay botón que vincule                                                                                                                                                                                                                              |
  | `server_id`, `address`                                | El de esta computadora (la pantalla lo muestra con una solicitud pendiente) y la dirección base consultada, normalizada (termina en `/api/v1`; la que debe mandar `cloud/auto-link`)                                                                                                                                                     |
  | `checked_at`, `recheck_after`, `recheck_wait_seconds` | Cuándo se consultó y hasta cuándo «Volver a revisar» queda apagado (la reutilización o el `Retry-After`); `recheck_wait_seconds` es relativo, porque los relojes de las terminales pueden diferir                                                                                                                                        |
  | `fresh`                                               | Si se consultó durante esta llamada o es la guardada                                                                                                                                                                                                                                                                                     |

  | `state`                 | De dónde sale (la consulta de la nube)                                                                                                                                                            | `link_code` | `intent`  |
  | ----------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------- | --------- |
  | `ready`                 | `ready` con `replaces_installation: false`                                                                                                                                                        | sí          | `connect` |
  | `ready_replacing`       | `ready` con `replaces_installation: true` (el propietario aprobó el reemplazo)                                                                                                                    | sí          | `connect` |
  | `already_linked`        | `already_linked` (este par sigue vinculado a la sucursal en la nube)                                                                                                                              | no          | `recover` |
  | `replacement_available` | `replacement_pending_approval` con `replacement: null`                                                                                                                                            | sí          | `replace` |
  | `replacement_rejected`  | … con `replacement.status: rejected`                                                                                                                                                              | sí          | `replace` |
  | `replacement_expired`   | … con `replacement.status: expired`                                                                                                                                                               | sí          | `replace` |
  | `replacement_pending`   | … con `replacement.status: pending`                                                                                                                                                               | sí          | `null`    |
  | `branch_not_ready`      | `branch_not_ready` (no hay una sucursal con ese `license_id`)                                                                                                                                     | sí          | `null`    |
  | `account_suspended`     | `account_suspended` (la cuenta o la sucursal suspendidas)                                                                                                                                         | **no**      | `null`    |
  | `auto_link_disabled`    | `auto_link_disabled` (la bandera «Conexión automática» de la sucursal apagada)                                                                                                                    | sí          | `null`    |
  | `cloud_inactive`        | `cloud_inactive`                                                                                                                                                                                  | sí          | `null`    |
  | `linked_elsewhere`      | `installation_linked_elsewhere` (este par está vinculado a otra sucursal)                                                                                                                         | **no**      | `null`    |
  | `license_invalid`       | `license_invalid`                                                                                                                                                                                 | **no**      | `null`    |
  | `rejected_other`        | Otro código con `rejected` (o un estado de la solicitud que esta versión no conoce)                                                                                                               | sí          | `null`    |
  | `unsupported`           | `404 not_found` (una nube anterior a la 1.1.0): la clave, como la N2                                                                                                                              | sí          | `null`    |
  | `failed`                | No respondió `200` (red, plazo, TLS, 5xx, `rate_limited`, otro entorno…), la espera del host (`CLOUD_BUSY`) o un `200` ilegible (`CLOUD_REJECTED` con `cloud_code: unexpected_response`): `error` | sí          | `null`    |
  | `not_applicable`        | No se consultó: la licencia no trae `cloud` activa o en gracia                                                                                                                                    | sí          | `null`    |

- **`POST cloud/auto-link`**
  `{address?, intent, notice_accepted: true, notice_version, target: {branch_id?, account_name, branch_name, replaces_installation?}}`:
  **vincular sin clave**. `target` puede ir tal como lo dio la consulta: `replaces_installation` se acepta y no se usa;
  cualquier otro campo de más es `VALIDATION_ERROR`. **`branch_id`** (etapa N3.1) es el de la consulta que mostró la
  pantalla: si viene, debe ser un UUID en minúsculas (si no, `VALIDATION_ERROR`); solo falta si esa consulta no lo trajo
  (una nube 1.1.0).
  - **El orden**: el permiso; el cuerpo (`VALIDATION_ERROR`); **el aviso**: sin `notice_accepted: true` o con una
    `notice_version` que no es una versión del aviso con destino (hoy solo `"2"`; también con `"1"` u otra bien formada,
    revisión R-5), **400 `CLOUD_NOTICE_REQUIRED`** con el texto de `cloud/link`, en los tres `intent`, sin mirar nada
    más, sin tocar la nube y sin auditar (`cloud/link` sigue aceptando cualquier versión bien formada); el `intent`
    (`connect`, `recover` o `replace`) y el `target` con los dos nombres (`VALIDATION_ERROR`); `CLOUD_NOT_AVAILABLE`.
    Después, fuera de la transacción y **una vinculación a la vez** en el servidor (revisión R-7: con la clave, sin ella
    o desconectar; la segunda espera y ve lo que dejó la primera): la dirección, `CLOUD_ALREADY_LINKED`, la identidad,
    `CLOUD_LICENSE_REQUIRED` y, con la espera del host vigente (sea cual sea su origen, R-12), **429 `CLOUD_BUSY`** con
    `details.retry_after_seconds` (lo que falta) **sin llamar a la nube**.
  - **Contra la última consulta** (N3-D5): debe haber una respuesta guardada para la dirección, la licencia y el par de
    ahora, con el `intent` que corresponde a su `state` y el mismo destino; si no, **409 `CLOUD_AUTO_TARGET_CHANGED`**
    («Lo que dice ADEL POS Cloud cambió. Revisa otra vez antes de conectar.», `details.reason`: `no_check`, `state` o
    `target`) y la pantalla vuelve a consultar. La nube vuelve a comprobar todo. **El mismo destino** (etapa N3.1): si la
    consulta guardada trae `branch_id`, el mismo `target.branch_id`, sin mirar los nombres (una sucursal renombrada es
    la misma); un `branch_id` de un lado y no del otro es otro destino. Solo si ninguno lo trae (una nube 1.1.0,
    contrato 17.5), la cuenta y la sucursal por su nombre, como en la N3.
  - Luego, la salud y el entorno (`CLOUD_OTHER_ENVIRONMENT`), un desafío nuevo y `POST /api/v1/links/auto` **con el
    `branch_id` de la consulta en `expected_branch_id`** (etapa N3.1; en los tres `intent`; sin él solo con una nube
    1.1.0). Con **409 `branch_mismatch`** (la sucursal de la licencia ya es otra; la nube no escribió nada) no se
    vincula ni se reintenta: se olvida la consulta y responde **409 `CLOUD_AUTO_TARGET_CHANGED`** con el `message` de
    la nube («La sucursal cambió desde que revisaste. Vuelve a revisar antes de conectar.») y
    `details: {reason: "branch_mismatch", cloud_code: "branch_mismatch"}`; la pantalla vuelve a consultar, muestra el
    destino nuevo con su aviso y la persona acepta otra vez. **Con el `200`, el destino que respondió la nube debe ser
    el aceptado** (revisión R-1; desde la N3.1, el mismo `branch_id` que se mandó, con cualquier nombre: con otro, o sin
    él, no se adopta; con una nube 1.1.0, la cuenta y la sucursal por su nombre): si no lo es (la nube cambió el
    destino entre la consulta y el botón), no se adopta nada (ni `cloud-link.json`), se cierra en la
    nube (`POST /api/v1/unlink` firmado, motivo `by_installation`, con su propio plazo), se olvida la consulta y
    responde **409 `CLOUD_AUTO_TARGET_CHANGED`** con `details.reason: "target"`; si el cierre falla, la consulta
    siguiente dice `already_linked` con el destino real, y recuperarla pide aceptar el aviso con ese destino. Si es el
    aceptado, **lo mismo que con la clave**: `cloud-link.json`, el turno del ciclo y la adopción de la vinculación con
    su época y su carga inicial, con los nombres del `200` (los nuevos, si el propietario renombró la sucursal); el
    aviso de la pantalla principal se apaga. Responde el estado local, como `cloud/link`.
  - **Rechazos**: 503 `CLOUD_UNREACHABLE`; 429 `CLOUD_BUSY` (`details.retry_after_seconds`); 503 `CLOUD_UNAVAILABLE`;
    **409 `CLOUD_REJECTED` con `details.cloud_code`**: `replacement_pending_approval` (la nube **guardó la solicitud de
    reemplazo** y avisó al propietario; su `message` dice «…Pedimos la aprobación del administrador…»),
    `auto_link_disabled`, `branch_not_ready`, `account_suspended`, `cloud_inactive`, `license_invalid` (con
    `details.reason`), `installation_linked_elsewhere`, `not_found`…; 503 `CLOUD_LOCAL_SAVE_FAILED`. Después de una
    respuesta de la nube (`200` o rechazo), la consulta guardada se olvida: «Volver a revisar» consulta enseguida; con
    `rate_limited` no se olvida y queda la espera del host.
  - **Auditoría** (N3-D12), en su transacción aparte: con el `200`, `cloud.linked` con `method: "auto"`, `intent`,
    `notice_version`, `target` (el destino que vio la persona: desde la N3.1, `{branch_id, account_name, branch_name}`,
    con el `branch_id` aceptado), `cloud_url`, `link_id`, el `branch_id` y los nombres que respondió la nube
    (`branch_id`, `account_name`, `branch_name`), `replaced_installation`, `cloud_active` y `new_epoch`; con el
    `409 replacement_pending_approval`, **`cloud.replacement_requested`** con `method`, `intent`, `notice_version`,
    `target`, `cloud_url`, `code`, `cloud_code` y el `server_id` de esta computadora (el que ve el propietario en su
    panel); con cualquier otro error, `cloud.link_failed` con `method: "auto"`, `intent`, `notice_version`, `target`,
    `code` y `cloud_code` (también `branch_mismatch`, con `code: CLOUD_AUTO_TARGET_CHANGED`), más `cloud_target` (el
    destino que respondió la nube, con su `branch_id`), `link_id` y `cloud_closed` con el 409 `target` después del `200`
    (R-1), y `local_saved: false`, `link_id`, `account_name` y `branch_name` con `CLOUD_LOCAL_SAVE_FAILED` (R-8).
- **`POST cloud/unlink`** `{confirmed: true, elsewhere: true, address?}`: con `installation_linked_elsewhere` (esta
  computadora está vinculada a **otra** sucursal), cierra esa vinculación en la nube (`POST /api/v1/unlink` firmado en
  esa dirección; motivo `by_installation`, la bandera de esa sucursal sigue encendida) **sin tocar lo local y sin
  adoptarla** (N3-D13: adoptarla enviaría datos a otra sucursal sin que nadie aceptara el aviso). Solo sin una
  vinculación vigente aquí y si la última consulta de esa dirección dijo `linked_elsewhere`; si no, 409
  `CLOUD_AUTO_TARGET_CHANGED` (`no_check` o `state`). Si la nube ya la había cerrado, `already_unlinked: true`. Olvida
  la consulta guardada. Responde `{cloud_unlinked, already_unlinked, status}` y audita `cloud.unlinked` o
  `cloud.unlink_failed` con `elsewhere: true`, `cloud_url` y los nombres de esa vinculación. Con `elsewhere`, `force`
  no se usa.
- **La consulta de fondo** (sin ruta; N3-D7): en el ciclo del trabajo de envío, sin vinculación (o con la vinculación
  cerrada por la nube), **solo si en este proceso el gestor aceptó una licencia nueva** (nunca al arrancar), la licencia
  trae `cloud` activa o en gracia, se puede firmar, hay una dirección por omisión permitida (en `test_mode`, solo la de
  `ADEL_TEST_CLOUD_ADDRESS`) y esa licencia no se consultó ya (`auto_check_license_sha256`: **una vez por revisión**,
  también después de reiniciar). Usa la misma consulta compartida. Con una respuesta que no cambia al repetirla (un
  `200`, una nube anterior a la 1.1.0, otro entorno o un error que no se reintenta) guarda la licencia, si dijo `ready`
  y cuándo (migración 0035); eso enciende `notice`, que solo enciende esta consulta (la de la pantalla no). Con un error
  que se reintenta o sin respuesta no la da por consultada: lo intenta otra vez en un ciclo, cuando vence la
  reutilización (N3-B-D3). **Nunca llama a `POST /api/v1/links/auto`**, y ni `GET cloud/status` ni la relectura de 30 s
  de la pantalla consultan nada de la conexión automática.
- **Códigos nuevos**: 409 `CLOUD_AUTO_TARGET_CHANGED` (desde la N3.1, también con `reason: "branch_mismatch"` y
  `cloud_code: "branch_mismatch"`, el `409` de la nube 1.1.1); en `CLOUD_REJECTED`, los `cloud_code` de la 1.1.0
  `branch_not_ready`, `auto_link_disabled` y `replacement_pending_approval`, y el propio `unexpected_response` (un `200`
  de la consulta que no se pudo leer: «ADEL POS Cloud respondió algo inesperado. Revisa la dirección en Configuración o
  contacta a soporte.», reutilizado 2 minutos, sin «Volver a revisar»; revisión R-4).
- **Las direcciones** (revisión R-2): la dirección base normalizada no lleva el puerto normal
  (`https://cloud.sicrat.com:443` → `https://cloud.sicrat.com/api/v1`; `:80` con `http`), en `cloud/link`,
  `cloud/auto-*`, `address` de la consulta y `cloud_url` de las vinculaciones nuevas; una guardada con el puerto firma
  el mismo host.

## Licencia: estado, hora del equipo y rechazos (etapa L1, Fase C)

Go es la única autoridad de la licencia y de la hora: las terminales y Android solo muestran lo que responde, por el
código de error y nunca por el `message` del servidor de licencias (Android no habla con él). La tabla de la §6 del
contrato de licencias ([licencias/CONTRATO_LICENCIAS_ADEL_POS.md](licencias/CONTRATO_LICENCIAS_ADEL_POS.md)) se aplica
en el servidor, en cada operación, antes que los cupos.

- **El estado** llega en `license` (`LicenseSummary`) de `getIdentity` (`GET /auth/me`) y `getRecoveryState`
  (`GET /restaurant/state`); un servidor anterior no lo envía.
  - `state`: `active` (Vigente), `grace` (Tolerancia), `expired` (Vencida), `revoked` (Revocada, con
    `revocation_reason`), `not_activated` (Sin activar) o `not_activated_with_data` (Sin activar con datos). `copied`:
    la carpeta de datos se copió de otra computadora.
  - `license_type`, `perpetual`, `expires_at`, `grace_days` y `grace_ends_at` describen el vencimiento.
    `days_until_expiry` (Vigente con vencimiento) y `grace_days_remaining` (Tolerancia: días antes de que se bloquee la
    captura) ya vienen calculados.
  - `clock` (`LicenseClock`): la hora de la computadora principal. Con `blocked: true` el cliente muestra el aviso fijo
    «No se puede registrar: la computadora principal tiene la fecha y hora incorrectas. Avisa al encargado.». Trae
    `local_time` y `last_activity_time` (la última hora confiable; `null` si todavía no hay), `margin_minutes` (10),
    `timezone`, las dos fechas en texto para la pantalla (`local_time_text` y `last_activity_time_text`, por ejemplo
    «lunes 23 nov 2026, 10:15»), `license_state` y `license_ok` (Vigente o Tolerancia).
- **El aviso**: cuando cambia el estado o el bloqueo por la hora, el canal de eventos (`streamEvents`) publica
  `license.changed` (ámbito `configuration`, sin agregado) a **todas** las personas que lo leen, sin importar sus
  permisos; el cliente vuelve a leer `getIdentity` o `getRecoveryState`.
- **Qué se permite en cada estado** (tabla de la §6): capturar (abrir cuenta, borrador, enviar, modificar lo enviado y
  el pedido sin conexión) solo en Vigente y Tolerancia; cobrar, cancelar y descuentos sobre lo capturado, cerrar turno,
  cocina y administración también en Vencida y Revocada; abrir turno en Vencida y Revocada solo con cuentas pendientes
  de cobro; sin activar, nada de lo anterior. Reportes, historial, respaldos, la sesión y la licencia, siempre.
- **Rechazos de la licencia**: **409** `LICENSE_NOT_ACTIVATED`, `LICENSE_EXPIRED` o `LICENSE_REVOKED`
  (`LicenseRejection`), con `details.operation` (la fila de la tabla) y, según el código, `details.state` y
  `details.copied`, `details.expires_at` y `details.grace_ended_at`, o `details.reason`. Android muestra «La licencia
  del sistema no permite capturar pedidos. Avisa al encargado.». No se guardó nada: un pedido de la cola queda
  rechazado con su motivo y no se reintenta sin fin.
- **Hora no confiable** (§6 del contrato; en la L1, «hora incorrecta»): **409** `SYSTEM_CLOCK_INVALID` (`SystemClockInvalid`): la computadora principal tiene la fecha y
  hora más de 10 minutos antes de la última actividad registrada. Se rechaza todo lo que registra con fecha, **también
  cobrar**; reportes, historial, respaldos, la sesión, la entrada con PIN, los avisos de platillos listos y el canal
  de eventos siguen. `details` es `LicenseClock`, con las dos fechas completas en la zona horaria del restaurante. No
  empieza con `LICENSE`: no es un problema de licencia. Se puede reenviar cuando el reloj se corrija (el bloqueo se
  quita solo).
- **Escritorio, solo en la computadora principal** (no son parte del contrato de Android): `POST license/time-check`
  («Comprobar la hora con internet»; `409 LICENSE_TIME_MISMATCH` con `details.server_time` si no coincide) y, desde la
  etapa L2, `POST license/time-unlock` («Importar archivo de desbloqueo»).
  - Desde otra terminal responden **409** `LICENSE_LOCAL_ONLY` («Esto se hace en la computadora principal…»): no es un
    problema de permisos y no queda como acceso denegado.
  - Hasta la etapa L1, la comprobación que coincidía bajaba la última hora confiable. **Desde la etapa L2 (0.19.0) solo
    compara y avisa** (ver «"Comprobar la hora con internet" desde la etapa L2», abajo) y lo único que baja la hora es
    el archivo `.unlock`: se audita antes de aplicarse y, si después no se puede guardar, responde **503**
    `LICENSE_STATE_NOT_SAVED`, la hora no cambia y la auditoría registra la misma acción con `success: false` y
    `applied: false` (ver «Importar el archivo de desbloqueo (`.unlock`) desde la etapa L2»).
  - **Etapa L2 (0.19.0)**: el desbloqueo de soporte de la L1 se retiró. `POST license/support-request` y
    `POST license/support-unlock` ya no existen y responden **404** `NOT_FOUND`, como cualquier ruta `license/*` desconocida (antes:
    el código de solicitud y la respuesta firmada con la llave de soporte, con `400 SUPPORT_UNLOCK_INVALID`). El
    desbloqueo de la hora es el archivo `.unlock` del panel de licencias: ver
    [licencias/DESBLOQUEO_SOPORTE.md](licencias/DESBLOQUEO_SOPORTE.md).

### «Comprobar la hora con internet» desde la etapa L2

`POST license/time-check` (escritorio, solo en la computadora principal y con cualquier sesión) **solo compara y avisa**
(contrato 1.1, §8.1 y §5.6; decisiones L2-D1 y D-9 de la etapa L2). Reemplaza lo que hacía en la L1 la comprobación
que coincidía: ya no baja la última hora confiable, ni la sube, ni quita el bloqueo.

- Pide al servidor de licencias un solo desafío, que no se usa (`refresh` con activación y `activate` sin ella), y lee su
  `server_time` (de un servidor de licencias 1.0, sin ese campo, su `expires_at` menos 5 minutos). No hace la consulta de
  actualización ni instala una revisión.
- **No coincide** (más de 10 minutos de diferencia con el reloj de la computadora principal): **409**
  `LICENSE_TIME_MISMATCH`, como antes, con `details.server_time`, `server_time_text`, `local_time`, `local_time_text`,
  `difference_minutes` y `timezone`. La pantalla pide corregir el reloj a esa hora.
- **Coincide**: **200** con `matches: true`, `replaced: false` (siempre desde la L2; se conserva por compatibilidad),
  `unlock_required` (nuevo), `server_time`, `server_time_text`, `previous_last_activity_time` (la última hora confiable,
  que no cambió) y `clock` (`LicenseClock`). Con `unlock_required: true` el reloj está bien, pero sigue bloqueado: la
  última actividad quedó con una fecha adelantada y hace falta un archivo de desbloqueo de soporte. Con `false`, ya no
  hay nada que hacer.
- Un `server_time` anterior a la emisión de la licencia vigente (menos 10 minutos) no se usa ni para avisar: **502**
  `LICENSE_RESPONSE_INVALID`. Los errores del servidor de licencias llegan con los códigos de las demás rutas
  `license/*`.
- Cada comprobación queda en la auditoría como `license.clock_internet_check` (`success` solo si coincide, con
  `matches`, `blocked` y `unlock_required`). `license.clock_corrected` ya no se escribe: solo queda en auditorías
  anteriores. Una instalación que ya bajó su hora con la L1 la conserva tal cual.

### Importar el archivo de desbloqueo (`.unlock`) desde la etapa L2

Capacidad `license-unlock-v1` (servidor 0.19.0, esquema 32). `POST license/time-unlock` (escritorio, solo en la
computadora principal y con cualquier sesión, sin permiso especial; no es parte del contrato de Android) importa el
desbloqueo de hora que el propietario genera en el panel de licencias (contrato de licencias §9.3; decisiones D-6, D-7,
D-14, L2-D4 y L2-D8). El escritorio no lee el archivo: Rust lo elige con el diálogo nativo y envía su texto.

- **Cuerpo**: `{"unlock": "<texto del archivo .unlock>"}` (sin otros campos). Se aceptan la marca de orden de bytes y los
  espacios o saltos de línea de los extremos; hasta 16 KiB.
- **La puerta la deja pasar en todos los estados**, también con la hora no confiable y sin activar (fila «Importar un
  desbloqueo de hora» de la §6). Desde otra terminal responde **409** `LICENSE_LOCAL_ONLY`, sin acceso denegado.
- **Se acepta** solo si está firmado por el servidor de licencias con una llave de confianza de esta versión, es para
  esta computadora (`server_id` y llave) y para su licencia aceptada más reciente (`license_id` y `activation_id`), su
  `unlock_id` no se ha usado aquí y la hora de la computadora principal está entre `issued_at` − 10 minutos y
  `expires_at` (24 horas): **primero se corrige la fecha y hora y después se importa**. Se acepta aunque el sistema no
  esté detenido.
- **Al aceptarlo** (200): la última hora confiable pasa a ser su `issued_at`, aunque sea menor; el bloqueo se vuelve a
  calcular en ese momento (si el reloj ya está bien, se quita y se publica `license.changed`); el `unlock_id` queda
  usado para siempre. No cambia la licencia ni ninguna función. La respuesta trae `accepted: true`, `unlock_id`,
  `issued_at`, `previous_last_activity_time` (la hora confiable que tenía; `null` si no había), `last_activity_time` (la
  nueva) y `clock` (`LicenseClock`).
- **Rechazos del archivo**: **400** `LICENSE_UNLOCK_INVALID` con `details.reason`. No se cambia nada ni se gasta el
  archivo:

  | `details.reason`     | Caso                                                                                                       |
  | -------------------- | ---------------------------------------------------------------------------------------------------------- |
  | `altered`            | Firma inválida, no es un archivo de desbloqueo o su contenido no es el del contrato (alterado o dañado).   |
  | `untrusted_key`      | Firmado con una llave que esta versión no reconoce, o de otro entorno (pruebas o producción).              |
  | `other_installation` | Es de otra computadora.                                                                                    |
  | `other_license`      | Es de otra licencia o de una activación anterior de esta computadora.                                      |
  | `not_activated`      | La computadora no tiene una licencia activada.                                                             |
  | `not_yet_valid`      | La hora de la computadora es anterior a su emisión (menos 10 minutos): primero se corrige la fecha y hora. |
  | `expired`            | Venció (vale 24 horas desde su emisión).                                                                   |
  | `used`               | Ya se usó en esta computadora.                                                                             |

- **Otros**: una instalación copiada de otra computadora, **409** `LICENSE_INSTALLATION_COPIED`; sin identidad o sin la
  computadora comprobada, **503** `IDENTITY_UNAVAILABLE` (`details.reason: machine_unverified`); si no se pudo guardar,
  **503** `LICENSE_STATE_NOT_SAVED` (la hora no cambió y el archivo sigue sin usar: se puede volver a importar).
- **Auditoría**: el desbloqueo se audita **antes** de aplicarse como `license.time_unlocked`, con lo que trae el archivo
  (`unlock_id`, `license_id`, `activation_id`, `issued_at`, `expires_at`, `kid` y `sha256`), la hora local y las dos
  horas confiables (`before_state.last_activity_time` y `after_state.last_activity_time`). Si después no se aplica, se
  registra la misma acción con `success: false`, `applied: false` y `reason`. Cada rechazo queda como
  `license.time_unlock_rejected` con `reason`, el motivo exacto del verificador (`code`) y, si la firma es válida, los
  datos del archivo. El motivo del desbloqueo no viene en el archivo: se consulta en el panel por el `unlock_id`.
- **Un solo uso**: el `unlock_id` se guarda en `identity/licencia/estado.json` y en `app.license_used_unlocks` (0032), y
  vale la unión de las dos copias: ni un reinicio, ni borrar `estado.json`, ni restaurar un respaldo anterior de la base
  vuelven a habilitar el archivo.

## Códigos de error más frecuentes

| Código                                                   | Estado | Qué hacer                                                                                                                  |
| -------------------------------------------------------- | ------ | -------------------------------------------------------------------------------------------------------------------------- |
| `CLIENT_UPDATE_REQUIRED`                                 | 426    | Actualizar la aplicación de este equipo.                                                                                   |
| `DEVICE_REVOKED`, `DEVICE_REQUIRED`                      | 401    | Emparejar la terminal otra vez.                                                                                            |
| `PAIRING_EXPIRED`, `PAIRING_REJECTED`                    | 409    | Pedir otro código de emparejamiento.                                                                                       |
| `PAIRING_RATE_LIMITED`, `PAIRING_LIMIT_REACHED`          | 429    | Esperar unos minutos: límite por origen o tope global de solicitudes (30 cada 10 min).                                     |
| `SESSION_REPLACED`, `SESSION_EXPIRED`, `SESSION_REVOKED` | 401    | Iniciar sesión otra vez.                                                                                                   |
| `PERMISSION_DENIED`                                      | 403    | El usuario no tiene el permiso.                                                                                            |
| `OPERATION_VALIDATION`                                   | 400    | Datos inválidos; con `details.reason: account_not_open`, la cuenta ya no está abierta.                                     |
| `ACCOUNT_CONFLICT`                                       | 409    | Otra terminal cambió la cuenta: recargarla.                                                                                |
| `QUOTE_CHANGED`                                          | 409    | El cálculo cambió: volver a calcular y confirmar.                                                                          |
| `UNIT_HAS_PAYMENT`, `UNIT_HAS_DISCOUNT`                  | 409    | Las unidades tienen pago o descuento: no se cancelan ni modifican desde el dispositivo.                                    |
| `TABLE_HAS_ACCOUNT`                                      | 409    | La mesa ya tiene una cuenta abierta: elegir.                                                                               |
| `PRODUCT_SOLD_OUT`                                       | 409    | El producto está agotado.                                                                                                  |
| `PRODUCT_UNAVAILABLE`                                    | 409    | El producto no está disponible (pausado, fuera de horario o inactivo).                                                     |
| `ORDER_REQUIRES_CONFIRMATION`                            | 409    | Mostrar los cambios al mesero y reenviar con su confirmación.                                                              |
| `IDEMPOTENCY_CONFLICT`                                   | 409    | La clave ya se usó con otro contenido: consultar el resultado.                                                             |
| `OFFLINE_ORDER_ALREADY_ACCEPTED`                         | 409    | El pedido sin conexión (o su «Enviar a cocina», `details.origin`) ya entró: usar `details.result`, no capturarlo otra vez. |
| `PRINTER_NOT_CONFIGURED`, `PRINTER_UNAVAILABLE`          | 409    | Sin impresora válida para la precuenta; con `details.scope: "device"`, la del dispositivo (se elige en Terminales).        |
| `READY_ALERTS_DEVICE_NOT_ALLOWED`                        | 403    | Los avisos de platillos listos solo llegan a teléfonos y tabletas de meseros.                                              |
| `PRINT_NOT_FAILED`                                       | 409    | La precuenta no tiene una impresión fallida que reintentar.                                                                |
| `BALANCE_PENDING`                                        | 409    | El pedido para llevar tiene saldo: cobrarlo en la caja antes de marcarlo como entregado.                                   |
| `ALREADY_DELIVERED`                                      | 409    | El pedido para llevar ya estaba entregado: volver a leerlo.                                                                |
| `LOGIN_THROTTLED`                                        | 429    | Esperar 15 minutos.                                                                                                        |
| `PIN_INVALID`                                            | 401    | PIN incorrecto: volver a escribirlo.                                                                                       |
| `PIN_LOCKED`                                             | 429    | PIN bloqueado hasta `details.locked_until`, o hasta que un administrador lo desbloquee (`details.requires_unlock`).        |
| `PIN_LOGIN_BUSY`                                         | 503    | Muchas entradas con PIN a la vez: reintentar en unos segundos.                                                             |
| `CLIENT_KIND_MISMATCH`                                   | 400    | `X-Client-Kind` no es el tipo con que se emparejó el dispositivo.                                                          |
| `PIN_DEVICE_NOT_ALLOWED`                                 | 403    | La entrada con PIN solo existe en dispositivos `android` emparejados.                                                      |
| `OFFLINE_CREDENTIAL_INVALID`                             | 401    | Conservar el pedido y pedir al mesero que entre con su PIN con conexión.                                                   |
| `OFFLINE_CREDENTIAL_NOT_ALLOWED`                         | 401    | La credencial de envío solo se usa en `submitOfflineOrder`.                                                                |
| `LICENSE_SEAT_UNAVAILABLE`                               | 409    | Sin cupo de la licencia (`details.seat`, `in_use`, `limit`): mostrar el mensaje; en la cola, marcar el pedido rechazado.   |
| `LICENSE_NOT_ACTIVATED`                                  | 409    | La licencia no está activada: mostrar «La licencia del sistema no permite capturar pedidos.».                              |
| `LICENSE_EXPIRED`, `LICENSE_REVOKED`                     | 409    | Licencia vencida o revocada: el mismo mensaje; lo abierto se sigue cobrando en la caja.                                    |
| `SYSTEM_CLOCK_INVALID`                                   | 409    | Hora incorrecta en la computadora principal: mostrar su mensaje y el aviso fijo.                                           |
| `KITCHEN_DISPLAY_ONLY`, `KITCHEN_DISPLAY_REQUIRED`       | 403    | La ruta no es de este tipo de dispositivo (pantalla de cocina o terminal con sesión).                                      |
| `KITCHEN_DISPLAY_SEAT_RELEASED`                          | 409    | La pantalla dejó su cupo de cocina: mostrar «Usar esta pantalla».                                                          |
| `KITCHEN_DISPLAY_NOT_CONNECTED`                          | 409    | La pantalla no ocupa su cupo: volver a `connectKitchenDisplay`.                                                            |
| `KITCHEN_NOT_RECOVERABLE`                                | 409    | Lo marcado ya no se puede regresar a la pantalla (más de 30 minutos, cancelado o cambiado).                                |
| `KITCHEN_UNROUTED_CHANGED`                               | 409    | Otra persona cambió «Productos sin ruta»: volver a leer la cobertura antes de guardar.                                     |
| `KITCHEN_RELEASE_NOT_PENDING`                            | 409    | El pedido ya se envió, se canceló o su cuenta ya no está abierta: volver a leer el panel.                                  |
| `KITCHEN_CHANGE_NOT_PENDING`                             | 409    | El aviso ya se dio por terminado: volver a leer el panel.                                                                  |
