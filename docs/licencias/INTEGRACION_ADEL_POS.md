# Integración de licencias en AD-EL POS — guía de orientación

Para la etapa de integración de licencias en el **servidor Go del restaurante** de AD-EL POS. Dice qué leer, dónde está cada archivo, cómo obtener las llaves y qué probar contra `licensing.sicrat.com`.

**No sustituye al contrato.** Las reglas están en [`CONTRATO_LICENCIAS_ADEL_POS.md`](CONTRATO_LICENCIAS_ADEL_POS.md), **versión 1.1** (SHA-256 `4c9ca4f6fea4e35c2c09549d6772a9c3e807aa8a778e47a921faeedad4459ef0`). Sus cambios desde la 1.0 están en el Anexo B del contrato, y su **revisión editorial** (Anexo C) precisa qué es una condición bien formada y que una `source` desconocida no apaga la función (C1 y C2) y escribe el `400` de un código comercial vacío, demasiado largo o con caracteres de control (C8), sin cambiar el formato firmado ni la API. Si esta guía y el contrato difieren, manda el contrato. Si la integración encuentra una incompatibilidad, se registra una propuesta para la versión siguiente y se sigue con la 1.1 hasta que el propietario la apruebe: ningún proyecto cambia el contrato por su cuenta.

ADEL POS Cloud, que solo verifica licencias, tiene su propia guía: [`INTEGRACION_CLOUD.md`](INTEGRACION_CLOUD.md).

---

## 1. Qué leer del contrato

| Sección | Para qué sirve en la integración |
| --- | --- |
| §1 Responsabilidades | Quién hace qué. La licencia es de la computadora principal; las terminales nunca hablan con el servidor de licencias. |
| §2 Identificadores | `server_id` (el de `identity/`) y la **llave Ed25519 de licencias** que el servidor Go genera una sola vez, aparte del certificado de la red local. |
| §3 Formatos y criptografía | JSON, base64url sin relleno, instantes en UTC, JWS Compact con su encabezado exacto, los entornos `test` y `production`, y el `typ` que separa una licencia (`adelpos-lic+jws`) de un desbloqueo de hora (`adelpos-unlock+jws`). |
| §4 Contenido de la licencia | Todos los campos de la licencia firmada, con `feature_terms` (nuevo en 1.1), y la compatibilidad entre 1.0 y 1.1. |
| §4.1 Funciones y sus condiciones | Cuándo está activa una función como ADEL POS Cloud (`cloud`). |
| §5.6 Estado temporal | **Lo único de fechas que calcula AD-EL POS:** vigente, tolerancia o vencida, con la última hora confiable, y su única excepción, el desbloqueo de hora. Las §5.1 a 5.5 son del servidor: no se recalculan. |
| §6 Estados | Los siete estados, con «hora no confiable», y qué operaciones permite cada uno, con sus reglas firmes. |
| §7 Cupos | Cajas, comanderos y pantallas de cocina: se cuentan **por terminal**, y cuándo se ocupa y se libera cada cupo. |
| §8 API en línea | Las cinco rutas, el `server_time` del desafío, el formato del código comercial, la prueba de posesión, los reintentos y los errores. |
| §9 Sin internet | Las solicitudes `.licreq`, las respuestas `.lic` y el desbloqueo de hora `.unlock` (§9.3). |
| §10 Verificación | Lo que el servidor Go comprueba antes de aceptar una licencia. |
| §12 Privacidad y seguridad | Qué no se guarda ni se registra. |
| §13 Archivos de prueba | Qué casos hay y para qué sirven. |
| Anexo B | Qué cambió de la 1.0 a la 1.1. |
| Anexo C | La revisión editorial de la 1.1: no cambia el formato firmado, la API ni el comportamiento ya implementado. |

La §11 (planes y ciclo comercial) es del servidor de licencias. Para AD-EL POS basta saber que una renovación, una conversión, un cambio de plan, una reducción o un cambio de ADEL POS Cloud llegan como **una revisión nueva** de la misma licencia (§8.5).

---

## 2. Dónde está cada archivo

Todo está en `contracts/v1/` de este repositorio, en la etiqueta **`v1.1.1`**:

| Archivo | Qué es |
| --- | --- |
| `contracts/v1/openapi.yaml` | La API en línea (§8) en OpenAPI 3.1: rutas, peticiones, respuestas, errores y ejemplos, con el `server_time` del desafío, el formato de `license_key` y el `409 REQUEST_CONFLICT` |
| `contracts/v1/license.schema.json` | El contenido de la licencia (§4 y §4.1) en JSON Schema 2020-12, para `"1.0"` y `"1.1"` |
| `contracts/v1/unlock.schema.json` | El contenido del desbloqueo de hora (§9.3) |
| `contracts/v1/fixtures/vectors.json` | Todos los casos de prueba con su resultado esperado: los de la 1.0 y los de la 1.1 (funciones evaluadas en instantes exactos, desbloqueos, el reintento con otro desafío y la compatibilidad con la 1.0) |
| `contracts/v1/fixtures/licenses/*.lic` | Las licencias de prueba, tal como viajan |
| `contracts/v1/fixtures/unlocks/*.unlock` | Los desbloqueos de hora de prueba, tal como viajan |
| `contracts/v1/fixtures/requests/*.licreq` | Las solicitudes sin internet de las tres acciones |
| `contracts/v1/verify/` | El **verificador de referencia** en Go, sin dependencias externas: aplica la §10, la §5.6, la regla de función activa (§4.1, `EvaluateFeature`) y la verificación de un desbloqueo (§9.3, `VerifyUnlock`) |
| `contracts/v1/README.md` | Qué contiene cada sección de `vectors.json` |

El verificador ejecuta todos los casos:

```sh
env GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off go run -C contracts/v1/verify . ../fixtures/vectors.json
```

**La base de la verificación en AD-EL POS es el verificador de referencia de la etiqueta `v1.1.1`** (`contracts/v1/verify/`, contrato §10). Copia `contracts/v1/` al proyecto de AD-EL POS desde esa etiqueta, sin cambios, y anota de dónde salió. Si ya copiaste la de la `v1.1.0`, cámbiala: aquel verificador daba por bien formada una condición con `source` vacía, y su esquema solo admitía `plan` o `addon`. Las pruebas de AD-EL POS deben pasar los mismos casos que el verificador de referencia. Si algo no coincide, el error está en la integración o hay que proponer una versión nueva del contrato; los archivos no se editan.

---

## 3. Contenido 1.1 y compatibilidad con la 1.0

Lo dice la §4 del contrato, en «Compatibilidad entre 1.0 y 1.1».

- Las licencias nuevas llevan `schema_version: "1.1"` y un campo nuevo, **`feature_terms`**: la condición de cada función, con las mismas claves que `features`. Sin funciones, los dos son `{}`.
- Las licencias 1.0 ya instaladas siguen siendo válidas.

**Una versión de AD-EL POS que solo conoce la 1.0 sigue funcionando.** Acepta las licencias 1.1: ignora la clave `cloud` de `features`, porque no la conoce, e ignora `feature_terms`, por ser un campo desconocido. El verificador de la etiqueta `v1.0.0` acepta las licencias 1.1, con y sin ADEL POS Cloud; lo comprueba una prueba automatizada del servidor, `tests/Unit/LegacyVerifierCompatibilityTest.php` (`contracts/v1/README.md`, «Compatibilidad con el verificador de la 1.0»).

**Una versión que conoce la 1.1:**

- acepta cualquier `schema_version` que empiece con `1.` (§4);
- con `"1.0"`, trata `feature_terms` como `{}` aunque llegue: ninguna función está activa;
- desde `"1.1"`, `feature_terms` es obligatorio y debe ser un objeto; si falta o no es un objeto, rechaza la licencia;
- **un problema dentro de `feature_terms` no rechaza la licencia:** una clave sin pareja o una condición mal formada solo dejan **inactiva** esa función;
- un valor de `features` distinto de `true` sí rechaza la licencia, igual que en la 1.0;
- ignora las claves de `features` que no conoce, sin habilitarlas para nada.

Los casos exactos están en `feature_licenses`, `feature_edge_licenses` y `feature_negative_licenses` de `vectors.json`.

---

## 4. Evaluar una función (ADEL POS Cloud)

En V1.1 la única función es `cloud`, **ADEL POS Cloud**: le permite a la instalación enviar sus datos al servicio en la nube. **No cambia nada de la operación local:** ningún estado ni cupo depende de ella (§4.1).

Una función está activa en el instante `ahora` si se cumplen las cuatro condiciones de la §4.1:

1. la licencia es válida (§10) y su `license_status` es `active`;
2. su estado temporal (§5.6) es vigente o tolerancia;
3. la clave está en `features` con `true` **y** en `feature_terms` con una condición bien formada: un objeto con **exactamente** `source` (texto no vacío, con cualquier valor), `until` (instante de la §3) y `grace_days` (entero de 0 a 30); un campo de más o de menos la deja mal formada;
4. `ahora < until + grace_days × 86 400 s`.

**En AD-EL POS, `ahora` es el `ahora_efectivo` de la §5.6**, el mismo con el que calcula el estado de la licencia: el máximo entre el reloj local y la última hora confiable. Así, atrasar el reloj no prolonga la función.

Con el verificador de referencia, sobre una licencia ya verificada:

```go
now := EffectiveNow(localClock, lastTrusted)
result := EvaluateFeature(license, "cloud", now)
// result.Active: activa o no. result.Reason: qué condición lo decidió ("active", "grace", "expired"…).
```

- `source` es **informativo**: no cambia cómo se evalúa. El servidor solo firma `plan` o `addon`, pero con cualquier otro texto no vacío la función se evalúa igual; si está vacío o no es texto, la condición está mal formada (§4.1; casos `source_otro_texto`, `source_vacia` y `source_numero`).
- Una condición mal formada deja **inactiva** solo esa función: la licencia se acepta y se verifica con las reglas de siempre (§4). Los casos `cloud-source-empty`, `cloud-terms-extra-field` y `cloud-grace-out-of-range` lo comprueban en la condición de `cloud` misma, y `cloud-source-unknown`, que una `source` desconocida la deja activa.
- La función tiene su propia tolerancia (`grace_days`), independiente de la de la licencia: una licencia vencida apaga la función aunque su `until` no haya llegado (condición 2).
- Los 39 casos de `feature_cases` de `vectors.json` traen el instante exacto y el resultado esperado de cada condición.

---

## 5. Llaves públicas

Hay tres juegos de llaves y cada versión de AD-EL POS confía **solo en las de su entorno** (§3):

| Llaves | De dónde salen | Quién confía en ellas |
| --- | --- | --- |
| De los archivos de prueba | `signing_keys` de `vectors.json`, con semillas públicas | Solo las pruebas automáticas de AD-EL POS |
| Del entorno `test` de `licensing.sicrat.com` | La exportación del paso 8 de `DEPLOY_UBUNTU_24_04.md` | Las versiones de **desarrollo** de AD-EL POS |
| De producción | Otro servidor, con otra base y otras llaves (todavía no existe) | Solo las versiones de producción |

**Cómo obtener las del entorno `test`.** En el VPS, el propietario las exporta con:

```sh
cd /srv/adelpos-license/app
sudo -u adelpos-license env ADELPOS_LICENSE_CONFIG=/srv/adelpos-license/shared/config.php \
    php8.3 bin/signing-key.php --action=export | sudo tee /srv/adelpos-license/shared/llaves-publicas-test.json
```

El resultado es público y no lleva nada privado:

```json
{
    "environment": "test",
    "keys": [
        {
            "kid": "adelpos-test-202611-1",
            "environment": "test",
            "public_key": "base64url de 32 bytes"
        }
    ]
}
```

- Incluye las llaves preparadas, la activa y las anteriores del entorno: guarda **todas** en AD-EL POS, asociadas a su `kid`, para que las licencias firmadas con una llave anterior sigan valiendo.
- Las mismas llaves firman los desbloqueos de hora (§3 y §9.3): no hay otra exportación.
- La actualización del servidor a la versión 1.1.1 (y la de la 1.1.0) **no cambia las llaves**.
- **Al rotar la llave:** el propietario genera la nueva, la exporta, AD-EL POS publica una versión de desarrollo que confía en ella y solo entonces el propietario la activa (`--trust-confirmed`).
- Una versión de producción nunca incluye estas llaves, ni las de los archivos de prueba.

---

## 6. Flujos en línea

La dirección base es configurable; para pruebas, `https://licensing.sicrat.com`. Todas las peticiones son `POST` por HTTPS con TLS verificado, `Content-Type: application/json` y un cuerpo de hasta 16 KiB (§8).

Toda operación empieza igual:

1. Pide un **desafío** (`POST /v1/activations/challenge`) para la acción. Dura 5 minutos y es de un solo uso.
2. Firma la **prueba de posesión** con la llave privada de licencias de la instalación (§8.2).
3. Envía la operación con un `request_id` nuevo.
4. **Verifica** el `license_jws` de la respuesta como dice la §10 antes de aceptarlo. Después actualiza la última hora confiable con el `issued_at` de la licencia aceptada y el `server_time` de esa respuesta (§5.6). El `server_time` del desafío **no** cuenta (sección 6.1).

| Operación | Ruta | Cuándo |
| --- | --- | --- |
| Activar | `POST /v1/activations` | La primera vez, con el código comercial que escribe el usuario. Si la misma instalación ya está activa, recibe su revisión vigente. |
| Transferir | `POST /v1/activations/transfer` | Cuando activar responde `409 ACTIVATION_LIMIT` con `details.transfer_available: true` y el usuario confirma que quiere mover la licencia a esta computadora. Mismos campos que activar. |
| Consultar actualización | `POST /v1/activations/refresh` | En segundo plano, con internet: como valor orientativo, al arrancar y una vez al día, y con ADEL POS Cloud, también antes de que venza su `until` (sección 6.4). Trae la revisión vigente, que puede ser más nueva. No es obligatoria para operar. |
| Liberar | `POST /v1/activations/deactivate` | Cuando el usuario quiere usar la licencia en otra computadora. Devuelve la revisión de cierre. |

**Cosas que conviene tener presentes:**

- **Transferencia.** La computadora nueva queda activa al instante, con las mismas fechas, cupos, plan, funciones y condiciones de las funciones. La anterior se entera en su siguiente consulta (o al liberar, o con un `.licreq`): recibe su revisión de cierre `revoked` / `transferred`, y eso **confirma** la transferencia. Mientras no se confirme, otra transferencia por autoservicio responde `409 TRANSFER_LIMIT`: AD-EL POS muestra «Comunícate con soporte» (§8.4).
- **Cierres.** Una revisión con `license_status: revoked` deja la licencia en el estado «Revocada». El motivo está en `status_reason` (`deactivated`, `transferred` o `revoked`), y el mensaje al usuario depende de él. En la liberación, el `status` de la respuesta siempre es `"deactivated"`: el motivo real va en la licencia (§8.6).
- **Errores.** AD-EL POS decide por `error.code`, no por el código HTTP, y muestra sus propios textos. `TEMPORARY_UNAVAILABLE` y los errores de red nunca afectan a una licencia válida ya instalada.
- **Límites de intentos.** El servidor limita las peticiones por dirección y por código comercial (`429 RATE_LIMITED`, con `Retry-After`). Las consultas en segundo plano deben espaciarse y respetar esa espera.
- **Privacidad.** El servidor de licencias solo recibe el `server_id`, la llave pública, la versión de la aplicación y el código comercial, y los códigos comerciales nunca se escriben en registros (§8.7 y §12). AD-EL POS tampoco debe escribirlos en los suyos.

### 6.1 El `server_time` del desafío

Desde la 1.1, la respuesta del desafío trae `server_time`, la hora del servidor al responder (§8.1):

```json
{ "challenge_id": "UUID", "nonce": "base64url de 32 bytes", "expires_at": "RFC 3339", "server_time": "RFC 3339" }
```

**Es solo orientativo, porque no va firmado.** AD-EL POS puede usarlo para avisar que la hora del equipo está mal, pero **nunca** para actualizar la última hora confiable, corregir su reloj ni salir del estado «hora no confiable».

**Por qué.** Un valor sin firma no prueba nada sobre la hora. Si contara, una respuesta alterada o imitada podría adelantar la hora confiable (y vencer antes una licencia o una función) o hacer pasar por buena una hora incorrecta. Lo que sí está firmado es el `issued_at` de cada licencia, y la única forma de corregir una hora confiable adelantada es un desbloqueo firmado (sección 8).

Un cliente 1.0 lo ignora.

### 6.2 El código comercial

Formato del `license_key` (§8.3):

- **15 símbolos** del alfabeto `23456789ABCDEFGHJKMNPQRSTUVWXYZ` (31 símbolos: sin `0`, `1`, `I`, `L` ni `O`);
- se muestra en grupos de **3, 4, 4 y 4**, separados por guiones: `K7M-9R3X-6TVP-8CHD`;
- **no lleva dígito de control**.

**Entrada aceptada:** con guiones (exactamente en esa agrupación) o los 15 símbolos seguidos, en mayúsculas o minúsculas, con espacios al inicio o al final. El servidor lo normaliza antes de buscarlo. Cualquier otro texto es un código mal formado y recibe la misma respuesta que un código desconocido: `404 LICENSE_NOT_FOUND`.

**Excepción, error de forma de la petición (C8):** un `license_key` vacío, de más de 256 caracteres o con caracteres de control recibe `400 INVALID_REQUEST`, como cualquier campo con formato incorrecto (§8.7). El servidor cuenta esos 256 en bytes UTF-8, y los caracteres de control son U+0000 a U+001F y U+007F; con texto ASCII, que es lo único que puede ser un código válido, bytes y caracteres son lo mismo.

AD-EL POS puede validar el formato antes de enviarlo, para avisar de un error de captura (el patrón está en `openapi.yaml`). Pero nunca puede saber si un código existe sin preguntarle al servidor.

### 6.3 Reintentos y `request_id` (G-1)

- **Una operación sin respuesta** (por ejemplo, se cortó la red) se reintenta con **el mismo cuerpo**, incluido su `request_id`, su desafío y su prueba: recibe exactamente la misma respuesta (§8.7).
- **Un desafío nuevo es una petición nueva.** Si hay que pedir otro desafío (porque el anterior venció o ya se usó), la operación lleva un **`request_id` nuevo**.
- **Reutilizar un `request_id` con otro contenido** (otro `challenge_id`, otra `proof` o cualquier otro campo) recibe `409 REQUEST_CONFLICT`. El servidor compara el contenido **antes de verificar la prueba** y **no consume** el desafío nuevo: AD-EL POS puede usarlo enseguida con un `request_id` nuevo.

El caso paso por paso está en `request_conflicts` de `vectors.json`.

### 6.4 ADEL POS Cloud: consultar antes de que venza

ADEL POS Cloud no habla con el servidor de licencias: solo conoce la licencia que le entrega la instalación (§10.1). Cuando el propietario registra una renovación o un pago del agregado, el servidor firma una revisión con un `until` posterior, pero la nube no la ve hasta que AD-EL POS la recoge y se la entrega.

Por eso, con ADEL POS Cloud vinculado, AD-EL POS **consulta la actualización poco antes de que venza el `until` de `cloud`** (§8.5), además de al arrancar y una vez al día, y le entrega a la nube la revisión nueva. Así el envío no se interrumpe por una renovación ya pagada. El momento exacto lo decide la integración; la tolerancia propia de la función (`grace_days`) da margen. Cómo se le entrega la licencia a la nube lo define el proyecto de la nube (§15).

---

## 7. Flujo sin internet

Para una computadora que no tiene internet (§9):

1. AD-EL POS genera una solicitud **`.licreq`** firmada con su llave de licencias: `activate` (con el código comercial, opcional), `renew` o `deactivate`.
2. El usuario se la hace llegar al propietario (correo, USB…).
3. El propietario la importa en el panel, en **Sin internet**, revisa a qué licencia corresponde y la aprueba. **Recibir una solicitud no concede nada.**
4. El propietario descarga la respuesta **`.lic`** (el mismo JWS de la API en línea) y se la entrega al usuario.
5. AD-EL POS importa el `.lic` y lo verifica igual que una respuesta en línea (§10).

- `renew` entrega la revisión vigente. Si la computadora sigue activa, el propietario puede registrar ahí mismo una renovación con su pago.
- `deactivate` entrega el cierre `deactivated` y libera la licencia.
- Si la activación ya terminó (por ejemplo, la licencia se transfirió), `renew` y `deactivate` entregan la revisión de cierre: así la computadora se entera sin internet, y si sale de la computadora anterior de una transferencia pendiente, la confirma.
- Una copia que sigue desconectada no se puede borrar a distancia: sigue funcionando hasta su vencimiento, o indefinidamente si es perpetua. Es una limitación aceptada del contrato.

Los ejemplos de las tres acciones están en `contracts/v1/fixtures/requests/`.

---

## 8. Desbloqueo de hora (`.unlock`)

Sirve para recuperar una instalación en estado «hora no confiable» cuya **última hora confiable quedó adelantada**; por ejemplo, porque el equipo tuvo la fecha en el futuro (§9.3). Con la hora del equipo ya corregida, la hora confiable sigue en el futuro y la instalación no puede salir de ese estado por sí sola.

- El propietario lo genera en el panel, en el detalle de la licencia, solo para una licencia **con activación vigente**. **El trato con el cliente y la entrega del archivo los hace el equipo de AD-EL POS.**
- Es un JWS Compact con `"typ":"adelpos-unlock+jws"`, firmado con la llave activa del entorno (las mismas llaves de la sección 5). Vale **24 horas** desde su emisión.
- No cambia la licencia ni prolonga ninguna licencia ni función.

**AD-EL POS lo acepta solo si se cumplen las cuatro condiciones de la §9.3:**

1. encabezado, firma, `kid` y `environment` como los de una licencia, pero con `typ` `adelpos-unlock+jws`;
2. `product_id` es `adel_pos`; `server_id` e `installation_public_key` son exactamente los suyos; `activation_id` y `license_id` son los de su licencia aceptada más reciente;
3. su `unlock_id` nunca se ha usado en esa instalación;
4. la **hora local actual del equipo** está entre `issued_at − 10 minutos` y `expires_at`.

La condición 4 usa el **reloj local**, no el `ahora_efectivo`: la hora confiable es justo lo que el desbloqueo corrige. Por eso, **primero se corrige la hora del equipo y después se importa el archivo**. AD-EL POS debe decírselo así al usuario.

**Al aceptarlo, AD-EL POS:**

- reemplaza la última hora confiable por el `issued_at` del desbloqueo, **aunque sea menor** que la guardada. Es la única excepción a «el más reciente» de la §5.6;
- vuelve a evaluar la hora y, si ya es confiable, sale del estado «hora no confiable»;
- guarda el `unlock_id` como usado, de forma persistente.

Con el verificador de referencia: `Verifier.VerifyUnlock(jws, latest, usedIDs, localClock)` aplica las cuatro condiciones, y `TrustedTimeAfterUnlock` da la nueva hora confiable. Un desbloqueo presentado como licencia se rechaza, y al revés (§3). Los 23 casos de `unlock_cases` de `vectors.json` cubren los bordes de la hora local, la firma alterada, otra instalación, otra activación, el vencido, el `unlock_id` repetido y el `typ` cruzado.

La tabla de la §6 permite importarlo en todos los estados salvo «sin activar», también en «hora no confiable». Como debe ser de la licencia aceptada más reciente (condición 2), sin ninguna licencia aceptada se rechaza.

---

## 9. Estados

**Estados (§6).** Después de verificar, el estado sale así:

1. Con cualquier licencia, si AD-EL POS detecta que la hora del equipo no es confiable: **Hora no confiable**. Tiene prioridad sobre los demás estados. **Cuándo** la hora no es confiable lo define AD-EL POS (§6 y §15).
2. Sin ninguna licencia válida aceptada: **Sin activar**, o **Sin activar con datos** si la base tiene operaciones (por ejemplo, un respaldo restaurado).
3. Con `license_status: revoked`: **Revocada**.
4. Si no, el estado temporal de la §5.6: **Vigente**, **Tolerancia** o **Vencida**.

Un archivo alterado, de una llave no confiable o de otra instalación se ignora y se sigue usando la última licencia válida. La tabla de operaciones de la §6 se aplica **en el backend**, en cada operación protegida; las terminales solo muestran el estado.

**«Hora no confiable» en la tabla de la §6.** Con la hora en duda, AD-EL POS solo permite: mostrar en el KDS los pedidos ya enviados; reportes, historial y respaldos; activar, transferir, renovar o importar un `.lic`; e importar un desbloqueo de hora. **No** permite crear pedidos, agregar productos, abrir ni cerrar turno, administración, y **tampoco cobrar, cancelar ni aplicar descuentos** a lo ya capturado.

**Reglas firmes (§6):** ningún estado borra datos ni bloquea reportes o historial. Ningún estado impide cobrar una cuenta ya abierta en una instalación activada, **salvo «hora no confiable»**: con la hora en duda no se registran cobros, porque sus fechas no serían confiables. Se sale de ese estado corrigiendo la hora del equipo y, si hace falta, importando un desbloqueo de hora (sección 8).

**Lo que el contrato deja a la etapa de integración (§15):** cuándo la hora es «no confiable», el periodo sin actividad que libera un cupo de comandero, los días de aviso antes del vencimiento, y las protecciones contra cambios de reloj y copias de la base, además de la última hora confiable (§5.6).

---

## 10. Cupos por terminal

Los cupos cuentan **lo que hace cada terminal**, no qué tipo de dispositivo es ni cuántos usuarios hay (§7). El servidor de licencias solo firma los números (`limits`); los aplica el servidor Go del restaurante.

| Cupo | Lo ocupa | Se libera |
| --- | --- | --- |
| `cash_registers` | Una **terminal** que opera como caja, con un turno de caja abierto | Al cerrar ese turno (también desde otra computadora) o cuando la terminal deja de operar como caja |
| `order_takers` | Una **terminal** que captura pedidos sin operar como caja. Varias sesiones o usuarios en la misma terminal ocupan un solo cupo | Al cerrar la sesión, al salir de ese modo o tras un periodo sin actividad |
| `kitchen_displays` | Una terminal en modo Cocina | Al salir del modo o al cerrar la sesión |

- **Cajas que comparten turno:** si varias terminales cobran sobre el **mismo turno** o el **mismo cajón**, **cada una ocupa su propio cupo**. Una caja no es una computadora, un usuario, un turno ni un cajón.
- Cambiar de cajero en la misma terminal no consume otro cupo. Si la terminal se cae, el turno sigue abierto y el cupo sigue ocupado.
- La asignación debe ser atómica, para que dos terminales no obtengan el mismo cupo al mismo tiempo.
- Una licencia nueva con menos cupos no interrumpe nada: solo impide ocupar cupos nuevos hasta quedar dentro del límite.
- El conteo actual de AD-EL POS (`sessions-summary`, por `desktop`, `android` y `kitchen`) cuenta tipos de dispositivo: tiene que cambiar a este modelo.

Es una decisión del propietario para la versión 1.1 del contrato (§14, n.º 19): no cambia nada del servidor de licencias.

---

## 11. Qué probar contra licensing.sicrat.com

`licensing.sicrat.com` firma con el entorno `test`: solo lo usan versiones de **desarrollo** que confían en la llave exportada (sección 5). Para empezar, el propietario registra en el panel un cliente de prueba y emite una licencia de cada tipo (perpetua, suscripción mensual y prueba).

| # | Prueba | Resultado esperado |
| --- | --- | --- |
| 1 | Activar en línea por primera vez | Revisión 1 con las fechas que calculó el servidor y `schema_version: "1.1"`; la computadora aparece en el detalle de la licencia, sección **Computadoras y transferencias** |
| 2 | Activar otra vez desde la misma instalación | La misma revisión, sin otra activación |
| 3 | Activar desde otra instalación (otra identidad) | `409 ACTIVATION_LIMIT` con `transfer_available: true` |
| 4 | Transferir a la otra instalación | La nueva queda activa con las mismas fechas, cupos, plan, funciones y condiciones; la transferencia queda pendiente |
| 5 | Transferir otra vez antes de que la anterior consulte | `409 TRANSFER_LIMIT` y una alerta en el panel |
| 6 | Consultar desde la computadora anterior | Su cierre `revoked` / `transferred`; la transferencia queda confirmada |
| 7 | Renovar, convertir o cambiar de plan en el panel y consultar | Una revisión mayor, que AD-EL POS acepta |
| 8 | Revocar en el panel y consultar | El cierre `revoked`; estado «Revocada» |
| 9 | Liberar y activar en otra computadora con el mismo código | El cierre `deactivated`; la otra activa sin soporte |
| 10 | Sin internet: `.licreq` de `activate`, `renew` y `deactivate` | El propietario los aprueba en **Sin internet**; AD-EL POS importa cada `.lic` |
| 11 | Un código inexistente o mal escrito (por ejemplo, con otra agrupación) | `404 LICENSE_NOT_FOUND`, igual en todos los casos |
| 12 | El código en minúsculas, sin guiones y con espacios al inicio y al final | Activa igual que escrito en grupos |
| 13 | Reintentar una operación con el mismo cuerpo | La misma respuesta |
| 14 | Pedir otro desafío y reutilizar el `request_id` anterior con él | `409 REQUEST_CONFLICT`; con un `request_id` nuevo, ese mismo desafío funciona |
| 15 | Pedir un desafío con el reloj del equipo muy atrasado | La respuesta trae `server_time`; AD-EL POS puede avisar, pero su última hora confiable no cambia por eso |
| 16 | Importar un `.lic` alterado, de otra instalación o con una revisión menor | Se ignora; sigue la última licencia válida |
| 17 | Atrasar el reloj de la computadora | La licencia no se prolonga, ni ADEL POS Cloud |
| 18 | Incluir ADEL POS Cloud (agregado o por plan) en el panel y consultar | Una revisión mayor con `features.cloud` y `feature_terms.cloud`; `EvaluateFeature` la da por activa. Al quitarla, otra revisión sin la función |
| 19 | Adelantar la fecha del equipo, usar AD-EL POS y regresarla | Estado «hora no confiable», según la regla que defina AD-EL POS (§15): no se puede cobrar |
| 20 | En ese estado, corregir la hora e importar un `.unlock` que generó el propietario | Sale de «hora no confiable»; la hora confiable pasa al `issued_at` del desbloqueo |
| 21 | Importar otra vez el mismo `.unlock`, uno de otra instalación o un `.unlock` como si fuera `.lic` | Se rechazan |
| 22 | Una versión de AD-EL POS que solo conoce la 1.0, con una licencia 1.1 con ADEL POS Cloud | Funciona igual que con una licencia 1.0 |
| 23 | Dos terminales que cobran sobre el mismo turno, con `cash_registers: 1` | La segunda no obtiene cupo |

- La tolerancia y el vencimiento no se esperan en tiempo real: se prueban con los casos `temporal_states` y `feature_cases` de `vectors.json`, que tienen los límites exactos.
- Una versión de producción **nunca** apunta a `licensing.sicrat.com` ni confía en sus llaves.
- Ante un resultado distinto del esperado, primero se comprueba contra el contrato y el verificador de referencia. Si el servidor de licencias no cumple el contrato, es un defecto del servidor; si el contrato no alcanza, es una propuesta para la versión siguiente.
