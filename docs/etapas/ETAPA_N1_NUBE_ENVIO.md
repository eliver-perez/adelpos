# AD-EL POS — ETAPA N1: ENVÍO A ADEL POS CLOUD

Se ejecuta **en la Mac**, sobre `main`.

- **Parte de:** servidor 0.19.0 (esquema 32), meseros 0.5.0 y cocina 0.1.0. Confirma los valores reales en `config/product.json` y `CLAUDE.md`.
- **Al terminar:** servidor **0.20.0** (esquema 33). Las aplicaciones Android no cambian.

**Qué es:** la primera de dos etapas para conectar AD-EL POS con ADEL POS Cloud, el servicio donde el dueño consulta sus reportes en línea (`cloud.sicrat.com`).

- **Esta etapa (N1)** construye todo el envío en el servidor Go:
  - la tabla de salida y sus disparadores;
  - el armado de lotes y la carga inicial;
  - la época;
  - la firma;
  - el trabajo de envío;
  - los tres registros propios (`unit_cancellation`, `open_accounts`, `ledger_checkpoint`);
  - la entrega de la licencia;
  - las rutas de la API para vincular, ver el estado y desconectar.
  - Se prueba contra los vectores del contrato y contra una **nube local**.
- **La siguiente (N2):** la pantalla «Reportes en línea» del escritorio, la prueba contra `cloud.sicrat.com`, la documentación para el dueño y el `.pkg`.

**El contrato manda.** El contrato de la nube v1.0.0 y su guía de integración dicen **qué** hacer y **cómo**. Este documento solo fija la forma de trabajo y las decisiones que ya se tomaron.

- Si algo de aquí contradice al contrato, manda el contrato: anótalo en el avance y sigue con el contrato.
- **Nunca cambies los archivos del contrato.**

---

## 0. FORMA DE TRABAJO

### Rama y especificaciones

- Rama **`etapa-n1`** desde `main`. Las especificaciones en `docs/etapas/` son de solo lectura.
- **Repositorio de la nube:** `https://github.com/eliver-perez/adelpos-cloud`, etiqueta **`v1.0.0`**:
  - commit `a2ae0a33fe2a387890fee3a4366c100d2db7b679`;
  - SHA-256 de `contracts/v1/CONTRATO_NUBE_ADEL_POS.md`: `ea3f29541c81f5d70553d312bf70275ad1138119495ef0164a5c599473ac4417`.
  - Clónalo **fuera** del repositorio de AD-EL POS.
- **Lee:**
  - el contrato completo;
  - `contracts/v1/CAMBIOS.md`;
  - `docs/INTEGRACION_ADEL_POS.md` (la guía);
  - `docs/RESPUESTAS_CONTRATO_NUBE.md` y la respuesta a la candidata 2 (`~/Documents/ADEL-POS-Cloud/RESPUESTA_CONTRATO_NUBE_RC2.md`), que son las decisiones de AD-EL POS ya aceptadas por la nube.

### Eficiencia

- La Fase 0 la hace **un solo agente**.
- **Máximo 2 agentes en total trabajando al mismo tiempo. Los subagentes no pueden lanzar otros subagentes.** El propietario puede quitar el límite si quiere ir más rápido.
- En cada fase, solo las pruebas de lo que cambió. La regresión completa, **una sola vez**, en la Fase H.
- **Revisor independiente** solo para tres cosas:
  1. la exactitud de la tabla de salida (diferencia de instantáneas) y de la carga inicial: no perder ni duplicar;
  2. la función de firma (que solo firme mensajes de la nube y pase por `signingIdentity()`);
  3. que nada del envío pueda detener, hacer fallar ni volver más lenta una venta.
- **Sin emuladores:** esta etapa no toca Android.

### Autonomía

Aplica la regla de autonomía de `CLAUDE.md` §0 y la protección contra el servicio real:

- **Ninguna prueba llama a `cloud.sicrat.com`** (ni a `licensing.sicrat.com`). Esa prueba es de la N2.
- **La nube local** del repositorio de la nube (`scripts/dev-db.sh`, en su propio clúster, `127.0.0.1:55710`, y `scripts/e2e-local.sh`) **sí se puede usar**: es de pruebas y no toca la instalación de AD-EL POS. Levántala y apágala al terminar.
- **Nunca** la instalación real (PostgreSQL 55432, el servicio instalado).
- **No hay `.pkg` en esta etapa:** la función no se ve hasta la N2.

### Fases

| Fase | Contenido |
| ---- | --------- |
| **0** | Verificación y plan. |
| **A** | Contrato en el repositorio, firma y serializador (§1, §2). |
| **B** | Tabla de salida, disparadores, estado y cola de lotes: la migración 0033 (§3). |
| **C** | Lectura por diferencia de instantáneas, carga inicial por partes y época (§4, §5). |
| **D** | Registros propios: `unit_cancellation`, `open_accounts` y el corte de control diario (§6). |
| **E** | Trabajo de envío, entrega de la licencia y rutas de la API (§7, §8). |
| **F** | Pruebas contra la nube local (§9). |
| **G** | Revisión independiente y sus correcciones. |
| **H** | Regresión completa, documentación, versión, fusión y push (§10). |

**Al terminar cada fase:** ejecuta sus pruebas, registra un resumen en `docs/ETAPA_N1_AVANCE.md`, haz un commit y continúa.

### Fase 0: verificación

1. **Clona** la nube en `v1.0.0`:
   - comprueba el commit y el SHA-256 del contrato (si no coinciden, para y avisa);
   - corre `cd contracts/v1/reference && go test ./...`.
2. **Comprueba el cambio desde la candidata 2:** `git diff v1.0.0-rc.2 v1.0.0 -- contracts/v1/`. Según la nube, solo cambian:
   - el texto de las correcciones 1 y 2;
   - las columnas excluidas (secciones 8.6 y 8.7, anexo A, la alerta, el conteo y seis vectores nuevos);
   - `contract_version`.
   - Si cambió algo más, anótalo y revísalo antes de seguir.
3. **Compara las columnas** de `schemas/record-types.json` con el esquema 32 de `main`, en una base temporal del clúster aislado. Debe haber cero diferencias, como en la revisión.
4. **Plan por fase** en el avance, con:
   - la lista exacta de tablas con disparador (las 27 que cambian, más las que solo se agregan, **salvo** las once `legacy_*`);
   - los candados que ya existen y que el envío no debe tomar.

---

## 1. EL CONTRATO EN EL REPOSITORIO

- Copia `contracts/v1/` de la etiqueta `v1.0.0` **sin cambios** a `contracts/nube/v1/`, con `contracts/nube/ORIGEN.md` (repositorio, etiqueta, commit, SHA-256).
- Copia `docs/INTEGRACION_ADEL_POS.md` de la nube a `docs/nube/INTEGRACION.md`, también sin cambios.
- **Pruebas de vectores** (guía §15.1), con el código de AD-EL POS, byte por byte:
  - normalización de la clave;
  - firmas de vinculación y de petición, y los casos negativos;
  - decimales e instantes;
  - lotes;
  - `record_cases`, incluidos los seis nuevos de columnas excluidas;
  - la hora.

---

## 2. FIRMA Y SERIALIZADOR

### 2.1 La firma (guía §3, cambio C15)

- Una función nueva en `licensing`, por ejemplo `(*Manager).SignCloud(message)`:
  - pide la llave a `signingIdentity()`, que ya se niega con `ErrIdentityUnavailable`, `ErrCopiedInstallation` o `ErrMachineUnverified`;
  - **firma solo** si el primer renglón es exactamente `ADELPOS-CLOUD-V1-LINK` o `ADELPOS-CLOUD-V1-REQ` y el mensaje tiene 10 o 12 renglones, sin salto final;
  - devuelve la firma **y** el par (`server_id`, llave pública) de la misma identidad;
  - la llave privada nunca sale de `licensing`.
- **Si se niega** (instalación copiada), el envío se pausa y el estado lo dice.

### 2.2 El serializador (guía §4.3, cambio C16)

- **Un solo serializador en Go** para todos los tipos.
- **Lista blanca:** cada registro se arma **solo** con las `columns` de su tipo en `record-types.json`. Nunca `SELECT *`, `to_jsonb` ni `row_to_json`.
- **Formatos del contrato:**
  - importes como texto decimal exacto, a la escala de su columna;
  - instantes en UTC con seis decimales y `Z`.
- **No viajan:**
  - la identidad reservada de soporte (`users.support`) ni el rol reservado (`roles.reserved`), como dice el contrato;
  - nada de lo que el contrato §9.8 lista como «nunca se envía».
- **Prueba:** para cada tipo, las claves de `data` son exactamente las de `columns`. La respuesta de la nube con `records.excluded_columns_dropped` debe ser siempre 0.
- **Los datos de clientes sí viajan** (nombre, teléfono, notas de la cuenta e indicaciones de preparación en `quote_line`), por decisión del propietario.

---

## 3. TABLA DE SALIDA, DISPARADORES, ESTADO Y COLA (MIGRACIÓN 0033)

Como dice la guía §4.2 con el cambio C1.

- **La tabla de salida:**
  - posición con `GENERATED ALWAYS AS IDENTITY`;
  - `xid xid8 DEFAULT pg_current_xact_id()`;
  - tipo, identificador y borrado;
  - **sin candado**.
- **Disparadores `AFTER … FOR EACH ROW`** en cada tabla del contrato:
  - **mínimos:** solo insertan tipo, identificador y borrado. Sin formatos ni búsquedas, para que nunca puedan hacer fallar una venta;
  - un `UPDATE` escribe **solo si cambió una columna que viaja**;
  - `INSERT` y `DELETE`, siempre;
  - **sin disparador** en las once tablas `legacy_*` que solo se agregan (sugerencia 3). `legacy_import_batches` sí lleva.
- **La tabla de estado** (una fila):
  - la dirección y la vinculación;
  - la **semilla** y la época;
  - la instantánea anterior;
  - el avance de la carga inicial;
  - la siguiente secuencia de cada flujo.
- **La cola de lotes:** guarda cada lote armado (flujo, secuencia, `batch_id`, época y cuerpo exacto) hasta su `200`, para reenviarlo idéntico.
- **Sin vincular:** el trabajo de fondo vacía la tabla de salida en cada ciclo, para que no crezca (sugerencia 2).
- **Costo:** mide el costo del disparador en una venta típica (la revisión midió unos 36 µs por renglón). Una venta no debe tardar perceptiblemente más.

---

## 4. LECTURA POR DIFERENCIA DE INSTANTÁNEAS Y CARGA INICIAL

### 4.1 Envío `live` (guía §4.2)

1. Transacción `REPEATABLE READ READ ONLY` con `pg_current_snapshot()`.
2. Leer los renglones visibles ahora y no en la instantánea anterior.
3. Armar cada registro **en esa misma instantánea**.
4. Guardar el lote y la nueva «instantánea anterior» en otra transacción.
5. **Borrar los renglones de ese lote** con su `200`, no «hasta su posición» (C14).

- **Versiones:** los tipos que cambian llevan la posición + 1 (C2); los que solo se agregan, `1`.

### 4.2 Carga inicial por partes (guía §5, cambio C4, regla de la candidata 2)

- **Al empezar:**
  - fijar la instantánea `S0`;
  - en esa misma transacción, **vaciar lo que `S0` ve de la tabla de salida** y reemplazar la «instantánea anterior» (sugerencia 4).
  - `live` sale desde `S0`.
- **Páginas en transacciones cortas:**
  - **las 27 tablas de tipos que cambian, siempre por su llave primaria, nunca por `ctid`.** Las llaves compuestas se comparan como fila;
  - las que solo se agregan, por su llave de orden (`sequence` o la llave primaria) o por rangos de `ctid`.
  - **Una prueba falla** si aparece un `UPDATE` o `ON CONFLICT … DO UPDATE` sobre una tabla que solo se agrega.
- **Versión `1`** en todo lo de la carga.
- **`complete: true`** solo en el último lote.
- **El historial anterior** se omite si su lote ya está en `legacy_batches_complete`.
- **El conteo de comprobación** de cada tabla leída en más de una página va en el corte posterior a la carga (regla 5 de la candidata 2).

### 4.3 La época (guía §6, cambios C5 y C6)

- `md5(semilla ‖ ':' ‖ OID de la base ‖ ':' ‖ system_identifier)`, con la semilla propia de la tabla de estado. **Sin tocar `catalog_epoch`.**
- **Se revisa** al arrancar y antes de armar cada lote. **Si cambió:**
  - descartar los lotes pendientes;
  - secuencias a 1;
  - carga inicial completa;
  - `live` desde su `S0`.
- **Época nueva a propósito** (semilla nueva):
  - en la **misma transacción de la importación** del historial, esté o no vinculada (sugerencia 5);
  - y como salida de `sequence_gap` sin los lotes que faltan, o de `sequence_conflict` por indicación de soporte.

---

## 5. LA HISTORIA DE LAS CANCELACIONES

- Para que `unit_cancellation` tenga los datos «del momento» (sugerencia 6): los tres caminos que cancelan unidades guardan, **en la misma transacción**, una fila pequeña por cancelación con:
  - `event_id`;
  - `quantity_before` **por versión** (corrección 1);
  - la mesa y la unión con sus nombres de ese momento.
  - Es una tabla nueva de la 0033.
- **Los tres caminos:** `item.cancelled`, `item.modified` y `account.cancelled`.
- **«Modificaciones de cantidades» de AD-EL POS** lee la mesa de esa fila nueva, para que el punto de venta y la nube muestren lo mismo.
- **Las cancelaciones anteriores a esta etapa** (en la carga inicial) usan la receta del reporte, como dice la respuesta a la candidata 2 (sección 3 y sugerencia 6).

---

## 6. REGISTROS PROPIOS (CONTRATO §10 Y §12)

- **`unit_cancellation`:**
  - una por unidad cancelada, con todos los campos del contrato §10.1;
  - la receta de código, variante y categoría de `payments/recognition.go`;
  - un renglón por cada `event_id` y `version_id`.
- **`open_accounts`:**
  - en cada ciclo, si alguna cuenta abierta cambió desde la foto anterior;
  - `total`, `paid` y `balance` con `payments.AccountStandingSQL`, **sin recalcular**;
  - `reopened`, `paid_not_delivered` y el nombre de la unión con las reglas de «En curso».
- **`ledger_checkpoint`:**
  - **uno al día:** el primer ciclo después de la hora de inicio del día, en la zona del restaurante, más un retraso fijo por instalación de 0 a 119 minutos calculado con el `server_id`;
  - uno al terminar la carga inicial;
  - uno al arrancar si el último tiene más de 24 horas.
  - **Sin candado**, en la misma instantánea del envío en que viaja (C3).

---

## 7. TRABAJO DE ENVÍO EN SEGUNDO PLANO

- **Solo el servidor principal envía.** Cada 5 minutos, y sin esperar mientras haya lotes pendientes.
- **Su propio pool de conexiones** (dos), como el gestor de la licencia desde la L2 (L2-D18): nunca quita conexiones a la venta.
- **Cómo envía:**
  - un lote a la vez por flujo, `live` primero y `history` entre envíos;
  - desafío y firma en cada intento, y gzip;
  - hasta 5000 registros y 4 MiB por lote.
- **Respuestas:**
  - la tabla de códigos del contrato §7.2 y la guía §9;
  - `Retry-After`;
  - espera creciente de 30 s a 30 min;
  - **ningún error borra un lote**: solo un `200`.
- **Aviso de transacción larga:** si una transacción queda abierta mucho tiempo, solo retrasa sus propios renglones; el estado lo informa.
- **Si la nube no responde,** el restaurante no se entera: los lotes esperan.

---

## 8. LICENCIA Y RUTAS DE LA API

### 8.1 Entrega de la licencia (guía §10, C15)

- `PUT /license`, firmada, **encolada** para el trabajo de fondo, nunca dentro de la aceptación de la licencia:
  - al aceptar cada revisión nueva, en línea o con archivo;
  - al arrancar, si la nube tiene una revisión menor.
- **Se envía la licencia vigente del gestor**, no `vigente.lic`.
- Con `license_rejected`, AD-EL POS conserva su licencia y lo registra.

### 8.2 Rutas para el escritorio (la pantalla es de la N2)

- **Rutas de API v1:**
  - **vincular:** consulta `GET /api/health` antes y, si el entorno no es el de la licencia, avisa «Esta dirección es de otro entorno» sin gastar la clave (C10);
  - **estado:** lo de la guía §1.3, desde `GET /api/v1/status` y lo local;
  - **desconectar.**
- **Permiso nuevo «Administrar Reportes en línea»**, solo en el rol Administrador de fábrica, con su auditoría.
- **Capacidad** nueva para el escritorio.
- Documéntalas en `docs/API_V1.md`.
- **La dirección por compilación:**
  - en desarrollo, `https://cloud.sicrat.com`;
  - en producción, **vacía** hasta que exista, como la del servidor de licencias.
  - La que se guarda termina en `/api/v1`.
- **La dirección se guarda también fuera de la base**, para recuperar la vinculación con `GET /status` después de restaurar un respaldo anterior a ella (respuesta a la candidata 1, §3.12.6).

---

## 9. PRUEBAS

- **Vectores** (§1).
- **Exactitud,** con escritores concurrentes:
  - la tabla de salida y la carga inicial no pierden ni duplican;
  - la prueba del `ctid` de la candidata 2, ahora contra las tablas reales;
  - el corte de control coincide.
- **Ninguna venta se detiene:**
  - el costo del disparador;
  - el envío corriendo con la nube lenta o caída, sin afectar una venta;
  - un error en el envío nunca deshace una venta.
- **Contra la nube local** (`scripts/e2e-local.sh` como ejemplo, guía §15.2):
  - vincular, incluso sin `cloud`, y después entregar una licencia que la tenga;
  - la carga inicial con el historial del primer restaurante, cargado en una copia aislada, como en las tareas anteriores;
  - operar (ventas, cobros, cancelaciones por los tres caminos, cortes);
  - cortar la conexión a media carga, reenviar un lote, restaurar un respaldo (época nueva) e importar el historial vinculado;
  - desvincular desde la nube.
  - Comprueba con `admin registros`, `admin cuarentena` y `admin alertas` de la nube: **cero en cuarentena y cero columnas descartadas.**
- **Las cifras cuadran:** para un día de prueba, los reportes de la nube y los de AD-EL POS dan lo mismo, por lo menos en ventas, cobros, corte de caja y cancelaciones.
- **Regresión completa** una sola vez en la Fase H.

---

## 10. DOCUMENTACIÓN Y ENTREGA

- **Documentación:**
  - `docs/nube/ENVIO.md`: cómo está hecho, con las decisiones de la candidata 1 y la 2;
  - actualiza `CLAUDE.md` (candados, tablas nuevas, el pool propio) y `docs/API_V1.md`.
- **Versión:** servidor **0.20.0**, esquema 33. **Sin `.pkg`:** sale en la N2.
- Fusiona en `main` y haz push.
- **Entrega final breve:**
  - Cambios por fase.
  - Resultado de la revisión independiente.
  - Las pruebas contra la nube local, con las cifras que cuadran.
  - El costo medido en una venta.
  - Lo «No comprobado».
  - Lo que queda para la N2.
