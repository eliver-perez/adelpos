# AD-EL POS — ETAPA N3: CONEXIÓN AUTOMÁTICA CON ADEL POS CLOUD

Se ejecuta **en la Mac**, sobre `main`.

- **Parte de:** servidor 0.21.0 (esquema 34), meseros 0.5.0 y cocina 0.1.0. Confirma los valores reales en `config/product.json` y `CLAUDE.md`.
- **Al terminar:** servidor **0.22.0** con su `.pkg`. Las aplicaciones Android no cambian.

**Contenido:** la conexión automática del contrato **1.1.0**.

- **Cuándo aplica:** si la licencia de la instalación trae `cloud` y el propietario ya creó la sucursal en la nube con ese `license_id`.
- **Qué hace:** el punto de venta se vincula **sin clave**, después de que una persona con permiso acepta el aviso con el destino.
- **La clave de conexión** sigue siendo el camino manual.

Además, el aviso de «Reportes en línea» pasa a su **versión 2** (§3).

**El contrato manda:** el contrato 1.1.0 y su guía §1 bis. Este documento solo fija la forma de trabajo y las decisiones ya tomadas. Lee también `~/Documents/ADEL-POS-Cloud/RESPUESTA_CONTRATO_NUBE_1_1_RC1.md`: es el diseño que AD-EL POS propuso y la nube aceptó, en especial sus secciones 3 a 6. Si algo de aquí contradice al contrato, manda el contrato: anótalo y sigue.

---

## 0. FORMA DE TRABAJO

### Rama, contrato y eficiencia

- Rama **`etapa-n3`** desde `main`. Las especificaciones en `docs/etapas/` son de solo lectura.
- **Repositorio de la nube**, clonado **fuera** de AD-EL POS, en la etiqueta **`v1.1.0`**:
  - commit `01a39b761fea6fea00285164991a99ab4fc1b784`;
  - SHA-256 de `contracts/v1/CONTRATO_NUBE_ADEL_POS.md`: `2404c17374c9f78f48757bbb4b6e88a7f77b4723b27e86688fa3c2d7fb502dfe`.
- **Lee:** `contracts/v1/CAMBIOS.md` §8 y §9, el contrato §5 bis, §7.2, §16.2 y §17.4, y la guía §1 bis, 9, 15.3 y 16.4.
- **Agentes:**
  - la Fase 0, un solo agente;
  - **máximo 2 agentes en total trabajando al mismo tiempo; los subagentes no pueden lanzar otros subagentes.**
- **Revisor independiente** solo para:
  - la firma (los prefijos nuevos de `SignCloud`);
  - que **ningún** camino vincule sin la aceptación del aviso;
  - que la consulta no sature la nube.
- **La regresión completa, una sola vez,** en la Fase F. Sin emuladores.
- **Capturas:** solo de las pantallas nuevas o cambiadas, en tema claro.

### Autonomía

Aplica `CLAUDE.md` §0 y la protección contra el servicio real.

- **El propietario autoriza** usar `https://cloud.sicrat.com` (ya en la 1.1.0) y `licensing.sicrat.com` (entorno `test`) **solo en la Fase E**, con **instancias de desarrollo separadas** del servicio instalado.
- **Las pruebas automáticas** no llaman a ningún servidor real. Usan la nube local en sus propios puertos, sin tocar el clúster del propietario en 55710: si está ocupado, usa otro puerto.
- **A `cloud.sicrat.com` solo suben datos sintéticos.**
- **Paradas** (las hace el propietario o la conversación de la nube): lo que necesite el panel de la nube o el de licencias (lista de la Fase E) e instalar el `.pkg`.
- Los códigos de licencia siguen en `~/.adel-pos-dev/licencias-prueba.txt` y nunca se escriben en el repositorio, en commits, en el avance ni en capturas.

### Fases

| Fase | Contenido |
| ---- | --------- |
| **0** | Verificación: contrato 1.1.0 y plan. |
| **A** | Contrato en el repositorio, firma y cliente (§1). |
| **B** | Servicio, rutas y migración (§2). |
| **C** | Pantalla y aviso versión 2 (§3). |
| **D** | Guía del dueño y pruebas automáticas (§4, §5). |
| **E** | Prueba contra `cloud.sicrat.com`, con el propietario (§6). |
| **F** | Revisión independiente, regresión, versión, `.pkg`, fusión y push (§7). |

**Al terminar cada fase:** ejecuta sus pruebas, registra un resumen en `docs/ETAPA_N3_AVANCE.md`, haz un commit y continúa.

### Fase 0: verificación

1. Clona la nube en `v1.1.0`. Comprueba el commit y el SHA-256; si no coinciden, para y avisa.
2. Corre `cd contracts/v1/reference && go test ./...`.
3. Revisa el cambio desde la candidata: `git diff v1.1.0-rc.1 v1.1.0 -- contracts/v1/`.
   - Deben estar las seis correcciones y las dos precisiones de `CAMBIOS.md` §9.3, y nada más.
   - **Las dos precisiones** («`replacement` trae la solicitud abierta o la más reciente; la que ya sirvió para vincular es `null`» y «con `account_suspended` no se ofrece la clave»): confirma que sirven a AD-EL POS. Si no, anótalo para una `1.1.x` y sigue.
4. Haz el plan por fase en el avance.

---

## 1. CONTRATO, FIRMA Y CLIENTE

- **Copia** `contracts/v1/` de la etiqueta `v1.1.0` **sin cambios** sobre `contracts/nube/v1/`, y la guía sobre `docs/nube/INTEGRACION.md`. Actualiza `contracts/nube/ORIGEN.md`, `ContractVersion` y la copia de `record-types.json`.
- **`SignCloud`** (respuesta, sección 3):
  - agrega `ADELPOS-CLOUD-V1-AUTOLINK-CHECK` y `ADELPOS-CLOUD-V1-AUTOLINK`, comparados **completos**, con **9 renglones** y el par en los renglones 6 y 7;
  - todo lo demás queda igual: sin salto final, sin renglones vacíos, sin `\r`, la llave de `signingIdentity()` y el par de la identidad que firma;
  - los dos armadores de mensajes van en `cloudsync/contract`.
- **Pruebas:**
  - **todos los vectores** de la 1.1.0, incluidos los 8 de `auto_link_proofs` (las 5 firmas que deben fallar);
  - las 19 variantes que deben rechazarse de la revisión.
- **El cliente:** la consulta y la vinculación automática, sus respuestas (incluidos `link` con `replaces_installation` y `replacement`) y los códigos nuevos.

---

## 2. SERVICIO, RUTAS Y MIGRACIÓN

### 2.1 Cuándo se consulta (guía 1 bis.1)

- **Solo el servidor principal** habla con la nube.
- **Solo si:** la instalación no está vinculada, la función `cloud` está activa o en gracia, hay dirección y el entorno coincide.
- **Tres momentos, nada más:**
  - cuando el gestor acepta una **licencia nueva** con `cloud`, una vez por revisión (se guarda el SHA-256 de la ya consultada);
  - al **abrir la pantalla** sin vincular;
  - con **«Volver a revisar»**.
- **Nunca** al arrancar ni en la relectura de 30 s.
- **Una consulta a la vez,** reutilizada 2 minutos. «Volver a revisar» queda apagado mientras se reutiliza la respuesta y mientras dure un `Retry-After`.
- **Nunca se vincula en segundo plano.** La consulta de fondo solo prepara lo que mostrará la pantalla.

### 2.2 Rutas (bajo `cloud/*`, con «Administrar Reportes en línea»)

- **`cloud/auto-check`:** la consulta y su respuesta guardada para la pantalla.
- **`cloud/auto-link`:**
  - exige **la aceptación del aviso y su versión** (sin ella, `CLOUD_NOTICE_REQUIRED`), el destino que vio la persona y la intención: conectar, recuperar la conexión o pedir el cambio;
  - los tres botones pueden vincular, así que **los tres exigen el aviso**.
- **Auditoría:**
  - `cloud.linked`, indicando el método automático;
  - `cloud.link_failed`;
  - `cloud.replacement_requested`.
- La lista de operaciones de Rust y una **capacidad nueva**, para que un escritorio o un servidor anteriores solo muestren la clave.
- **Después de vincular**, se reutiliza lo que ya hace la vinculación con clave: el archivo de la vinculación, el turno del ciclo y `adoptLink` con su época y su carga inicial.

### 2.3 Migración 0035

- Lo ya consultado (el SHA-256 de la licencia).
- La hora de la solicitud de reemplazo **no** se guarda: la nube la da en `replacement`.

---

## 3. LA PANTALLA Y EL AVISO VERSIÓN 2

### 3.1 El aviso versión 2 (`notice_version` 2)

Vale para la conexión con clave y para la automática:

> **Vas a conectar esta computadora a *Cuenta — Sucursal*.** Al conectarla, sus datos se guardan en ADEL POS Cloud para que puedas consultar tus reportes desde cualquier lugar: ventas, cobros, cortes de caja, cancelaciones, inventario, el catálogo de productos, los nombres de tus usuarios, el historial importado del sistema anterior, y las cuentas con el nombre, el teléfono y las notas del cliente cuando se capturan, además de las indicaciones de preparación de los productos. Solo tú y los usuarios que des de alta en ADEL POS Cloud pueden verlos. Puedes desconectar la sucursal cuando quieras; los datos que ya subieron se conservan en la nube.

- **Con la clave,** el destino todavía no se conoce: la primera frase se omite y el resto queda igual. Si el contrato da el destino antes de vincular con clave, úsalo.
- **El aviso se pide en cada intento,** nunca «queda aceptado».

### 3.2 Los estados (guía 1 bis.3 a 1 bis.5, con las correcciones aceptadas)

- **Lista para conectar** (`ready`): el destino, el aviso y **«Aceptar y conectar»**. El camino de la clave queda como alternativa.
- **Ya vinculada en la nube** (`already_linked`): el destino, el aviso y **«Recuperar la conexión»**.
- **Otra computadora conectada** (`replacement_pending_approval`):
  - **sin solicitud:** el destino, que reemplazará a la otra computadora, el aviso y **«Pedir el cambio»**. Después del 409, ese botón se apaga;
  - **con solicitud pendiente:** «Pediste el cambio el *fecha*», el `server_id` de esta computadora (para que el propietario la reconozca en su panel), «Volver a revisar» y la clave;
  - **rechazada o vencida:** dilo con palabras sencillas y ofrece pedirlo otra vez o usar la clave.
- **La sucursal todavía no existe** (`branch_not_ready`): su `message`, «Volver a revisar» y la clave.
- **Suspendida** (`account_suspended`): solo su `message` («Tu cuenta de ADEL POS Cloud está suspendida. Los datos se guardan en el restaurante y se enviarán cuando se reactive.»), **sin la clave ni nada que vincule**.
- **Conexión automática apagada** (`auto_link_disabled`): su `message` y la clave.
- **Función inactiva en la nube** (`cloud_inactive`): «Buscar actualización» de la licencia y «Volver a revisar».
- **`installation_linked_elsewhere`:** recuperar la vinculación con `GET /api/v1/status` y ofrecer «Desconectar», sin la clave.
- **`license_invalid`:** «Buscar actualización» de la licencia, sin la clave.
- **Una nube anterior a la 1.1.0** (`not_found`) o cualquier otro error: la clave, como hasta hoy.

### 3.3 Aviso en la pantalla principal

**«Tu sucursal ya puede conectarse a Reportes en línea»**, solo para quien tiene «Administrar Reportes en línea» y solo cuando la consulta de fondo dijo `ready`. Al tocarlo abre la pantalla. Se puede cerrar y no vuelve hasta la siguiente revisión de la licencia.

### 3.4 Regla de textos

Se muestran los `message` de la nube. Ningún texto provisional, identificador interno ni nada en inglés, salvo el `server_id` donde se pide.

---

## 4. GUÍA DEL DUEÑO

Actualiza `docs/REPORTES_EN_LINEA.md`:

- cómo se conecta sola una sucursal, y el aviso;
- qué hacer al cambiar de computadora: pedir el cambio y que el proveedor lo apruebe;
- qué significa cada mensaje nuevo;
- que la clave sigue funcionando.

Actualiza también `CLAUDE.md` y `docs/API_V1.md`.

---

## 5. PRUEBAS AUTOMÁTICAS

- **Vectores** (§1).
- **Vitest:** cada estado de §3.2, el aviso versión 2 con y sin destino, el aviso de la pantalla principal y quién lo ve.
- **Go:**
  - ningún camino vincula sin la aceptación (`CLOUD_NOTICE_REQUIRED`);
  - la consulta solo en los tres momentos y nunca al arrancar;
  - una a la vez y reutilizada;
  - una vez por revisión de la licencia;
  - sin permiso, ni consulta ni vínculo.
- **Playwright (Chromium y WebKit), contra la nube local,** en sus propios puertos:
  - conectar automáticamente;
  - recuperar la conexión;
  - pedir el cambio con aprobación y con rechazo, usando el administrador local de la nube;
  - la bandera apagada;
  - la sucursal suspendida;
  - la sucursal que no existe.

---

## 6. PRUEBA CONTRA `cloud.sicrat.com` (FASE E, CON EL PROPIETARIO)

- **La sucursal:** la de la N2, cuenta «AD-EL POS desarrollo», sucursal «Pruebas», ligada a la licencia con `license_id` `8851c61d-36a0-4cce-8af5-e5b642671062`, con «Conexión automática» encendida.
  - **No uses** la sucursal «Centro» del simulador.
  - Identifica en `~/.adel-pos-dev/licencias-prueba.txt` cuál licencia es (activándola en una instancia y comparando su `license_id`). Si no es ninguna de las tres, para y pregúntale al propietario.
- **Instancias de desarrollo separadas**, como en la L2 y la N2.
- **La lista de la guía 15.3**, en este orden. **Cada vez que haga falta el panel de la nube o el de licencias, detente y pídeselo al propietario,** diciendo exactamente qué hacer:
  1. activar la licencia en la instancia A, con `cloud`, y ver «Lista para conectar» con el destino;
  2. aceptar el aviso y conectar sin clave. Comprobar que suben los datos sintéticos y el corte cuadra;
  3. desconectar desde la pantalla y **recuperar la conexión**;
  4. el propietario **apaga la bandera**: la consulta da `auto_link_disabled` y se ofrece la clave. Después la vuelve a encender;
  5. **cambio de computadora:**
     - la licencia pasa a la instancia B con una transferencia en el servidor de licencias;
     - B pide el cambio;
     - el propietario lo **rechaza**, y B lo muestra;
     - B lo pide otra vez, el propietario lo **aprueba**, y B se conecta;
     - A deja de enviar con `installation_unlinked`;
  6. si el propietario quiere probarlo: **suspender la cuenta**, ver el mensaje sin la clave y reactivarla.
- **Al terminar:**
  - desconecta;
  - libera la licencia;
  - anota qué quedó en la nube y en el servidor de licencias (transferencias usadas) para que el propietario decida.
- **Si algo de la nube** no se comporta como dice el contrato, no lo rodees: anótalo como defecto de la nube, con la petición y la respuesta.

---

## 7. REVISIÓN, REGRESIÓN Y ENTREGA

- **Revisión independiente** de lo que dice §0, con sus correcciones.
- **Regresión completa,** una sola vez, fuera de la franja de 00:00 a 05:00.
- **Versión:** servidor **0.22.0**.
- **`.pkg` 0.22.0** con su parada. Comprueba que no lleva llaves privadas, códigos ni archivos de prueba.
- Fusiona en `main` y haz push.
- **Entrega final breve:**
  - Cambios por fase.
  - Capturas de los estados principales.
  - El resultado de la lista de la Fase E.
  - Defectos de la nube, si los hubo.
  - Qué hacer para conectar tu Mac real.
  - Limitaciones.
