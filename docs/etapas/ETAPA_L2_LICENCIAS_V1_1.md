# AD-EL POS — ETAPA L2: CONTRATO DE LICENCIAS V1.1.1

Se ejecuta **en la Mac**, sobre `main`.

- **Parte de:** servidor 0.18.0 (esquema 31), meseros 0.5.0 y cocina 0.1.0. Confirma los valores reales en `config/product.json`, `CLAUDE.md`, `android/CLAUDE.md` y `cocina/CLAUDE.md`.
- **Al terminar:** servidor **0.19.0**. Las aplicaciones Android solo cambian de versión si cambia su código.

**Contenido:** AD-EL POS adopta el contrato de licencias **v1.1.1**, que ya está en el VPS (`licensing.sicrat.com`):

- el desbloqueo de la hora con el archivo **`.unlock`** firmado desde el panel de licencias, en lugar de la herramienta propia de la L1;
- `server_time` **solo como aviso**;
- un `request_id` nuevo con cada desafío;
- el estado «hora no confiable» y los cupos según el contrato;
- la función **`cloud`** (Reportes en línea) leída y mostrada.

**Fuera de esta etapa:** el envío de datos a la nube, que será una etapa propia cuando exista el contrato de la nube.

**El contrato manda.** Si algo de aquí contradice el contrato v1.1.1, manda el contrato: anótalo en el avance y sigue con el contrato.

---

## 0. FORMA DE TRABAJO

### Rama y especificaciones

- Rama **`etapa-l2`** desde `main`. Las especificaciones en `docs/etapas/` son de solo lectura.
- Lee este documento, `CLAUDE.md`, `docs/licencias/INTEGRACION.md` y el avance de la L1 (`docs/ETAPA_L1_AVANCE.md`), en especial las decisiones de la hora y del desbloqueo de soporte.
- **Repositorio del servidor de licencias:** `https://github.com/eliver-perez/adelpos-license-server`, en la etiqueta **`v1.1.1`** (commit `52537a2`). Clónalo **fuera** del repositorio de AD-EL POS. De ahí salen:
  - el contrato v1.1.1, en especial su **Anexo B** (los cambios desde la V1.0);
  - `contracts/v1/` en esa etiqueta;
  - **`docs/INTEGRACION_ADEL_POS.md`**, la guía para esta etapa.

### Eficiencia

- La Fase 0 la hace **un solo agente**.
- **Máximo 2 agentes en total trabajando al mismo tiempo. Los subagentes no pueden lanzar otros subagentes.**
- En cada fase, solo las pruebas de lo que cambió. La regresión completa, **una sola vez**, en la Fase G. Si una corrección de la regresión toca `backend/`, `config/` o código compartido, repite la regresión completa; si no, solo las suites afectadas.
- **Revisor independiente** solo para: la verificación del `.unlock` y los cambios a la última hora confiable (§2 y §3). Son seguridad.
- **Android en dos emuladores** (`Pixel_Tablet` y `ADEL_A1_Tablet_API26`), solo si cambia algo que llegue a las aplicaciones.
- **Capturas:** solo de las pantallas nuevas o cambiadas, en tema claro.

### Autonomía

Aplica la regla de autonomía de `CLAUDE.md` §0, la protección contra el servicio real y las reglas de la L1:

- ninguna prueba automática llama a `licensing.sicrat.com`;
- los códigos de prueba siguen en `~/.adel-pos-dev/licencias-prueba.txt` y nunca se escriben en el repositorio, en commits, en el avance, en registros ni en capturas.

**El propietario autoriza** usar `licensing.sicrat.com` (entorno `test`) para las pruebas de la Fase F, con instancias de desarrollo separadas del servicio instalado.

**Paradas:**

- instalar el `.pkg` (contraseña de administrador);
- lo que necesite el panel de licencias: lo hace el propietario (lista de la Fase F).

Nunca cambies el contrato ni los archivos copiados del repositorio de licencias.

### Fases

| Fase | Contenido |
| ---- | --------- |
| **0** | Verificación y diferencias con la L1. |
| **A** | Contrato v1.1.1 en el repositorio y verificador (§1). |
| **B** | El `.unlock` y el retiro de la herramienta propia (§2). |
| **C** | La hora: `server_time` solo como aviso (§3). |
| **D** | `request_id`, estados, cupos y código comercial (§4). |
| **E** | La función `cloud` (§5). |
| **F** | Pruebas contra `licensing.sicrat.com` y lista del propietario (§6). |
| **G** | Regresión completa, documentación, `.pkg`, fusión y push (§8). |

**Al terminar cada fase:** ejecuta sus pruebas, registra un resumen en `docs/ETAPA_L2_AVANCE.md`, haz un commit y continúa.

### Fase 0: verificación

1. **Clona** el repositorio de licencias en `v1.1.1`. Comprueba el SHA-256 del contrato: debe empezar con `4c9ca4f6` y terminar con `ef0`. Anota el valor completo. Si no coincide, para y avisa.
2. **Lee** el Anexo B y `INTEGRACION_ADEL_POS.md`.
3. **Haz una tabla de diferencias** entre lo que hace AD-EL POS hoy (L1) y lo que pide la v1.1.1, punto por punto. Incluye lo que esta especificación no menciona.
4. **Revisa** en el código de la L1:
   - de dónde se alimenta la última hora confiable;
   - cómo baja con «Comprobar la hora con internet»;
   - el desbloqueo de soporte (`tools/soporte-desbloqueo`, su llave pública embebida, sus rutas y pantallas);
   - cómo se reintenta una operación en línea y cuándo se pide un desafío nuevo.
5. Anota el plan por fase en el avance.

---

## 1. CONTRATO V1.1.1 EN EL REPOSITORIO

- Reemplaza `contracts/licencias/v1/` con la copia **sin cambios** de `contracts/v1/` de la etiqueta `v1.1.1`, y `docs/licencias/` con el contrato y la guía de esa etiqueta. Actualiza `contracts/licencias/ORIGEN.md` con el repositorio, la etiqueta, el commit y los SHA-256.
- El verificador de AD-EL POS **pasa todos los casos** de la v1.1.1:
  - las licencias 1.1 con funciones;
  - las condiciones mal formadas (por ejemplo, una `source` vacía);
  - los casos del `.unlock`.
- **Las licencias 1.0 se siguen aceptando.** Una licencia ya activada en una instalación no deja de valer al actualizar AD-EL POS.

---

## 2. EL `.unlock` Y EL RETIRO DE LA HERRAMIENTA PROPIA

### 2.1 Importar el `.unlock`

- Implementa el **§9.3 del contrato:** archivo `.unlock` firmado por el servidor de licencias, de un solo uso, válido 24 horas y ligado a la computadora. El propietario lo genera en el panel de licencias, en el detalle de la licencia, con un motivo.
- **Dónde se importa:**
  - en la pantalla «Sistema detenido por la fecha y hora de la computadora»: un botón «Importar archivo de desbloqueo»;
  - en Configuración › Licencia.
- **Qué hace al aceptarlo:** lo que dice el contrato. Corrige la última hora confiable al valor que trae el archivo, firmado, y quita el bloqueo si el reloj ya está bien.
- **La auditoría** registra el desbloqueo con los datos del archivo (motivo, fecha y la hora anterior y la nueva).
- **Rechazos**, cada uno con su mensaje claro:
  - firma inválida o llave no confiable;
  - de otra computadora;
  - vencido;
  - ya usado;
  - alterado.
- **Textos de la pantalla de bloqueo** (§6.2 de la L1): «Si la hora de la computadora es correcta y el problema sigue, comunícate con soporte»; soporte te enviará un archivo de desbloqueo.

### 2.2 Retirar la herramienta propia (decisión del propietario)

**El propietario decidió retirarla:** una segunda llave y una herramienta fuera del panel son una puerta más para un ataque.

- Quita `tools/soporte-desbloqueo`, la llave pública de soporte embebida (`adelpos-soporte-development-…`), las rutas y pantallas del código de solicitud y de la respuesta pegada, y sus pruebas.
- **Un código de desbloqueo de la herramienta vieja ya no se acepta** en ninguna versión nueva. Una prueba lo comprueba.
- **Documentación:**
  - `docs/licencias/DESBLOQUEO_SOPORTE.md` pasa a describir el `.unlock` desde el panel de licencias;
  - `docs/licencias/PASO_A_PRODUCCION.md` ya no pide generar una llave de soporte de producción.
- **La llave privada de desarrollo** de `~/.adel-pos-dev/soporte/` está fuera del repositorio: **no la borres**. Dile al propietario en la entrega que ya no se usa y que puede borrarla.
- Comprueba en el `.pkg` final que no lleva la llave pública de soporte ni la herramienta.

---

## 3. LA HORA: `server_time` SOLO COMO AVISO

El contrato v1.1.1 (§8.1) dice que `server_time` **es solo orientativo, no va firmado y nunca sirve como hora confiable**. La L1 lo usa de dos formas que ya no valen:

- **Como fuente de la última hora confiable** (L1 §6.1). Se quita: un `server_time` falso (por ejemplo, de alguien que intercepta la conexión) podría **subirla** al futuro y bloquear el restaurante.
  - La última hora confiable se alimenta solo de lo que el contrato permite (por ejemplo, el `issued_at` de licencias firmadas y aceptadas, o un `.unlock`) y de la actividad local, como diga el contrato.
- **Para bajarla con «Comprobar la hora con internet»** (L1 §6.3). Se quita. El botón ahora **solo compara y avisa**:
  - si el reloj difiere de `server_time`, muestra la hora del servidor y pide corregir el reloj de la computadora;
  - si el reloj coincide pero el sistema sigue bloqueado (la última actividad quedó en el futuro por una falla), dice que hace falta un archivo de desbloqueo de soporte (§2).
- Revisa el estado **«hora no confiable»** del contrato (§6) contra el bloqueo de la L1: mismo nombre, mismas operaciones bloqueadas (también el cobro) y mismos textos claros de la L1 v2.
- **Una instalación que ya bajó su hora** con la versión anterior conserva lo que tiene: esta etapa no reescribe la hora guardada.

---

## 4. `request_id`, ESTADOS, CUPOS Y CÓDIGO COMERCIAL

- **`request_id`** (§8.7): cada desafío nuevo usa un `request_id` nuevo. Un reintento del **mismo** desafío conserva el mismo cuerpo y el mismo `request_id`, como en la L1. Revisa todos los reintentos y prueba los dos casos con el simulador.
- **Cupos por terminal** (§7): la L1 ya los cuenta así (L1-D2, L1-D3: comanderos por terminal, cajas compartidas). Compruébalo contra el texto nuevo y anota cualquier diferencia.
- **Código comercial** (§8.3): valida el formato al escribirlo como dice el contrato.
- **Lo que dice el Anexo B y no está en esta lista:** aplícalo si toca a AD-EL POS y anótalo en el avance.

---

## 5. LA FUNCIÓN `cloud` (REPORTES EN LÍNEA)

- **El backend lee la función `cloud`** de la licencia vigente con su origen (`plan` o `addon`) y su vigencia, según el contrato. Todavía no se usa para nada más: el envío a la nube es una etapa futura.
- **Configuración › Licencia** muestra una línea nueva, «Reportes en línea», con uno de estos textos:
  - «Incluido en el plan»;
  - «Agregado activo hasta el …»;
  - «No incluido».
- **API v1:** `license/status` informa si la función está activa, para la etapa futura y para cualquier terminal que lo quiera mostrar. Documéntalo en `docs/API_V1.md`.
- Un cambio de la función en el panel llega con «Buscar actualización» o con la consulta automática diaria, como cualquier cambio de licencia.

---

## 6. PRUEBAS CONTRA `licensing.sicrat.com` (FASE F)

- Corre con instancias de desarrollo **separadas del servicio instalado**, como en la L1 (`~/.adel-pos-dev/instancias-l1/` o nuevas), con los códigos de `~/.adel-pos-dev/licencias-prueba.txt`.
- **Lo que haces tú:**
  - activar, consultar y liberar con el contrato nuevo;
  - un `request_id` nuevo por desafío;
  - una licencia 1.1 recibida y verificada.
  - **Al terminar, libera las licencias que uses.**
- **Lista para el propietario**, con pasos concretos y en este orden, porque él hace la parte del panel:
  1. **La función `cloud`:** en el panel, activar el agregado o un plan con la nube en la licencia que uses (por ejemplo, la Mensual); después, en la instancia, «Buscar actualización» y ver «Reportes en línea» con el texto correcto.
  2. **El `.unlock`:** con la instancia bloqueada por la hora (con el reloj simulado, nunca cambiando la hora de la Mac), el propietario genera el archivo en el detalle de la licencia, con un motivo. La instancia lo importa y se desbloquea. Importar el mismo archivo otra vez se rechaza.
  3. Volver a quitar la función `cloud` si el propietario lo pide.
- **Las pruebas automáticas** usan solo los casos del contrato y el simulador, nunca el servidor real.

---

## 7. PRUEBAS AUTOMÁTICAS

- Todos los casos del contrato v1.1.1, incluidas las licencias 1.0 que siguen valiendo.
- **`.unlock`:** válido, de otra computadora, vencido, repetido, alterado y con una llave no confiable, en el backend y desde la pantalla de bloqueo.
- **Un código de la herramienta vieja** se rechaza.
- **La última hora confiable:** un `server_time` en el futuro ya **no** la sube; «Comprobar la hora con internet» ya **no** la baja; un `.unlock` válido sí la corrige.
- `request_id` nuevo por desafío y reintentos con el mismo.
- La función `cloud` en sus tres textos.
- **Playwright** (Chromium y WebKit): la pantalla de bloqueo con «Importar archivo de desbloqueo», Configuración › Licencia con «Reportes en línea» y el nuevo comportamiento de «Comprobar la hora con internet».
- **Ninguna prueba automática llama a `licensing.sicrat.com`.**

---

## 8. DOCUMENTACIÓN Y ENTREGA

- Actualiza `docs/licencias/INTEGRACION.md`, `DESBLOQUEO_SOPORTE.md`, `PASO_A_PRODUCCION.md`, `docs/API_V1.md` y `CLAUDE.md`.
- **Entregables:**
  - `.pkg` **0.19.0** con su parada;
  - APK solo de la aplicación que haya cambiado.
- Fusiona en `main` y haz push.
- **Entrega final breve:**
  - Tabla de diferencias de la Fase 0 y cómo quedó cada una.
  - Cambios por fase.
  - Resultado de la lista del propietario.
  - Pruebas.
  - Lo que el propietario puede borrar: la llave de `~/.adel-pos-dev/soporte/`.
  - Limitaciones.
