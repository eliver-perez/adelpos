# AD-EL POS — ETAPA N2: PANTALLA «REPORTES EN LÍNEA» Y PRUEBA CONTRA CLOUD.SICRAT.COM

Se ejecuta **en la Mac**, sobre `main`.

- **Parte de:** servidor 0.20.0 (esquema 33, sin `.pkg`), meseros 0.5.0 y cocina 0.1.0. Confirma los valores reales en `config/product.json` y `CLAUDE.md`.
- **Al terminar:** servidor **0.21.0** con su `.pkg`. Las aplicaciones Android no cambian.

**Contenido:** la segunda y última etapa de la conexión con ADEL POS Cloud. La N1 dejó el envío completo en el servidor Go y las rutas `cloud/*`. Esta etapa agrega:

- la pantalla **«Reportes en línea»** del escritorio;
- la **prueba real contra `https://cloud.sicrat.com`**, el entorno de prueba de la nube, ya en la versión 1.0.0 (`GET /api/health` responde `{"status":"ok","environment":"test"}`);
- la guía para el dueño;
- el instalador.

**El contrato manda:** `contracts/nube/v1/` (v1.0.0) y `docs/nube/INTEGRACION.md`, como en la N1. Lee también `docs/ETAPA_N1_AVANCE.md` y `docs/nube/ENVIO.md`.

---

## 0. FORMA DE TRABAJO

### Rama y eficiencia

- Rama **`etapa-n2`** desde `main`. Las especificaciones en `docs/etapas/` son de solo lectura.
- La Fase 0 la hace **un solo agente**.
- **Máximo 2 agentes en total trabajando al mismo tiempo. Los subagentes no pueden lanzar otros subagentes.**
- **Sin revisor independiente:** esta etapa no cambia el envío. Si hay que corregir algo del envío, la corrección sí pasa por un revisor.
- **La regresión completa, una sola vez,** en la Fase E. Sin emuladores: Android no cambia.
- **Capturas:** solo de las pantallas nuevas, en tema claro.

### Autonomía

Aplica `CLAUDE.md` §0 y la protección contra el servicio real.

- **El propietario autoriza** usar `https://cloud.sicrat.com` y `licensing.sicrat.com` (entorno `test`) **solo en la Fase D**, con **instancias de desarrollo separadas** del servicio instalado, como en la L1 y la L2.
- **Las pruebas automáticas** siguen sin llamar a ningún servidor real.
- **Usa solo la sucursal que crea el propietario para esta prueba.** La sucursal «Centro» de «Restaurante de prueba» que existe en la nube es del simulador: **no la uses**.
- **A `cloud.sicrat.com` solo suben datos sintéticos.** Nada del historial real del restaurante ni de su respaldo.
- **Paradas** (las hace el propietario):
  - activar la función `cloud` en la licencia de prueba desde el panel de licencias;
  - crear la cuenta y la sucursal en la nube y darte la clave `CLD-…`, que dura 24 horas;
  - instalar el `.pkg` (contraseña de administrador).
- Los códigos de licencia siguen en `~/.adel-pos-dev/licencias-prueba.txt`, nunca en el repositorio, en commits, en el avance ni en capturas. La clave `CLD-…` tampoco.

### Fases

| Fase | Contenido |
| ---- | --------- |
| **0** | Verificación: las rutas `cloud/*` de la N1, lo que falta para la pantalla y el plan. |
| **A** | La pantalla «Reportes en línea» (§1). |
| **B** | Pruebas de la pantalla (§3). |
| **C** | La guía para el dueño (§2). |
| **D** | La prueba contra `cloud.sicrat.com`, con el propietario (§4). |
| **E** | Regresión completa, versión, `.pkg`, fusión y push (§5). |

**Al terminar cada fase:** ejecuta sus pruebas, registra un resumen en `docs/ETAPA_N2_AVANCE.md`, haz un commit y continúa.

---

## 1. LA PANTALLA «REPORTES EN LÍNEA»

### 1.1 Dónde y quién

- **Dónde:** en Configuración, junto a «Licencia», con el nombre **«Reportes en línea»**.
- **Quién la ve:** quien tiene el permiso «Administrar Reportes en línea» (N1; rol Administrador de fábrica).
- **Sin la capacidad** de la N1 en el servidor, la pantalla no aparece.
- **Debajo del nombre**, lo que dice la licencia: «Incluido en el plan», «Agregado activo hasta el …» o «No incluido» (L2). Con «No incluido» se puede vincular igual (contrato §5.4), pero la pantalla explica que los datos empiezan a subir cuando la licencia incluya la función.

### 1.2 Sin vincular

**El aviso, antes de todo**, con una casilla «Entendido» que hay que marcar para poder vincular:

> **Al conectar esta sucursal, sus datos se guardan en ADEL POS Cloud** para que puedas consultar tus reportes desde cualquier lugar: ventas, cobros, cortes de caja, cancelaciones, inventario, y las cuentas con el nombre, el teléfono y las notas del cliente cuando se capturan, además de las indicaciones de preparación de los productos. Solo tú y los usuarios que des de alta en ADEL POS Cloud pueden verlos. Puedes desconectar la sucursal cuando quieras; los datos que ya subieron se conservan en la nube.

- **Dirección:** prellenada con la de la compilación (`https://cloud.sicrat.com` en desarrollo). En producción está vacía hasta que exista.
- **Clave de conexión** (`CLD-XXXX-XXXX-XXXX`): se normaliza al escribirla (guía §1.1). Si no tiene la forma correcta, se dice sin llamar a la nube.
- **«Conectar».** Si la dirección es de otro entorno que la licencia, la N1 ya lo detecta: se muestra «Esta dirección es de otro entorno» sin gastar la clave.
- **El aviso aceptado se audita:** quién, cuándo y la versión del texto.

### 1.3 Vinculada

Lo de la guía §1.3, en lenguaje sencillo:

- **Estado:** «Conectado a *Cuenta — Sucursal*».
- **La función en la nube:** activa o no, y hasta cuándo.
- **Última sincronización:** la hora del último lote aceptado.
- **Avance del historial** mientras dura la carga inicial: «Subiendo historial: 45 %». Al terminar: «Historial completo».
- **Pendientes por enviar**, si los hay, con un texto claro cuando la nube no responde: «No hay conexión con ADEL POS Cloud. Los datos esperan y se enviarán solos.».
- **Avisos**, cada uno con su texto:
  - **la hora de la computadora** (`clock.warning`);
  - **registros que la nube no pudo leer** (cuarentena), con «Avisa a soporte»;
  - **un corte de control que no cuadró** (`mismatch`), también con «Avisa a soporte»;
  - **envío detenido** (por ejemplo, `sequence_conflict`, `epoch_superseded` o una instalación copiada), con el `message` de la nube.
- **«Desconectar»**, con confirmación: «Dejarás de enviar datos. Los que ya subieron se quedan en la nube. Para volver a conectar necesitarás una clave nueva.».
- **«Empezar de nuevo el envío»** (la ruta de época nueva por indicación de soporte, de la N1): escondida en una sección «Soporte técnico», con confirmación y un texto que diga que solo se usa si soporte lo pide.
- **Los mensajes de error** de la nube se muestran con su `message`, que ya viene en español.
- **El estado se actualiza solo** mientras la pantalla está abierta, sin saturar la nube: la N1 ya reutiliza 30 s su consulta.

### 1.4 Regla de textos

Ningún texto provisional, identificadores internos ni nada en inglés. «Época», «lote», «flujo» y «cuarentena» no se muestran: se dicen con palabras del dueño.

---

## 2. GUÍA PARA EL DUEÑO

`docs/REPORTES_EN_LINEA.md`:

- **Qué es** ADEL POS Cloud y qué datos suben.
- **Cómo conectar** una sucursal: la clave de 24 horas y dónde se pega.
- **Qué significa cada aviso** y qué hacer.
- **Qué pasa:**
  - si no hay internet;
  - si se restaura un respaldo (vuelve a subir todo, sin duplicar);
  - si se cambia de computadora (clave nueva);
  - si se deja de pagar la función.
- **Cómo desconectar.**

Actualiza también `CLAUDE.md` y `docs/API_V1.md` si cambió algo.

---

## 3. PRUEBAS DE LA PANTALLA

- **Vitest:** cada estado de §1.2 y §1.3, con el estado simulado: sin vincular, vinculada al día, cargando historial, sin conexión, cada aviso, función no incluida, otro entorno y desconectar.
- **Playwright (Chromium y WebKit), contra la nube local de la N1** (en sus propios puertos), para el camino completo:
  - aceptar el aviso;
  - vincular;
  - ver el avance hasta «Historial completo» y la última sincronización;
  - desconectar.
  - Con la casilla sin marcar, no se puede conectar.

---

## 4. PRUEBA CONTRA `cloud.sicrat.com` (FASE D, CON EL PROPIETARIO)

**Usa una instancia de desarrollo separada** del servicio instalado, con su propia carpeta, su base temporal y su identidad, como en la L2.

### 4.1 Pasos en orden

1. **Licencia:**
   - activa en la instancia la **Mensual** (de `~/.adel-pos-dev/licencias-prueba.txt`);
   - el propietario le agrega la función `cloud` en el panel de licencias. Detente y pídeselo;
   - comprueba en la pantalla «Licencia» que diga «Agregado activo hasta…»;
   - **dale al propietario el `license_id`** de esa licencia (no el código).
2. **El propietario crea en la nube** una cuenta y una sucursal con ese `license_id`, y te da la clave `CLD-…`. Detente y espera. La clave dura 24 horas.
3. **Vincula desde la pantalla,** con la dirección `https://cloud.sicrat.com`.
4. **Datos sintéticos:**
   - un día de operación de prueba: ventas de mesa y para llevar, cobros con varias formas de pago, una cancelación por cada uno de los tres caminos y un corte de caja;
   - un historial anterior sintético pequeño, para ver la carga inicial con su avance.
5. **Comprueba en las respuestas de la nube** (y en el estado de la pantalla):
   - todo aceptado;
   - cero registros en cuarentena;
   - `records.excluded_columns_dropped` en 0;
   - el corte de control en `match`.
   - **Pide al propietario que confirme en el VPS** con `sudo adelcloud-test admin registros --sucursal <id>`, `admin cuarentena` y `admin alertas` que la nube tiene lo mismo. Detente y espera.
6. **Reinicia el servidor de la instancia a media carga inicial:** debe seguir sin perder ni duplicar nada.
7. **Desconecta desde la pantalla.** El estado debe decir que ya no envía.
8. **Al terminar:**
   - libera la Mensual;
   - pide al propietario que quite la función `cloud` si no la quiere dejar;
   - anota en el avance qué quedó en la nube (la cuenta y la sucursal de prueba) para que él decida si las borra.

### 4.2 Si falla

- Si algo de la nube no se comporta como dice el contrato, **no lo rodees en AD-EL POS:** anótalo como defecto de la nube, con la petición y la respuesta, para la conversación de la nube.
- Si es de AD-EL POS, corrígelo; y si toca el envío, pasa por un revisor.

---

## 5. REGRESIÓN, VERSIÓN Y ENTREGA

- **Regresión completa,** una sola vez. Incluye repetir `reports/operational` **fuera de la franja de 00:00 a 05:00** (pendiente de la N1).
- **Versión:** servidor **0.21.0**.
- **`.pkg` 0.21.0** con su parada. Al instalarlo, el servidor respalda la base y aplica la 0033 (de la N1). Comprueba en el `.pkg`:
  - que no lleva llaves privadas, códigos ni archivos de prueba;
  - que la dirección de la nube es la de desarrollo.
- **Windows:** solo compila, como siempre; se prueba en la Fase W.
- Fusiona en `main` y haz push.
- **Entrega final breve:**
  - Cambios por fase.
  - Capturas de la pantalla en sus estados principales.
  - El resultado de la prueba contra `cloud.sicrat.com` (lo que cuadró y lo que confirmó el propietario).
  - Defectos de la nube, si los hubo.
  - Lo que el propietario debe hacer después de instalar si quiere conectar su Mac real: activar `cloud` en su licencia, pedir la clave y vincular.
  - Limitaciones.
