# Reportes en línea (ADEL POS Cloud)

Guía corta para conectar la sucursal con **ADEL POS Cloud** y entender lo que dice la pantalla **«Reportes en línea»**.
Desde la versión 0.21.0 (etapa N2).

Con Reportes en línea, la computadora principal del restaurante envía sus datos a ADEL POS Cloud para que puedas
consultar tus reportes desde cualquier lugar. **El restaurante sigue trabajando igual**: cobrar, enviar a cocina o cerrar
la caja nunca esperan a ADEL POS Cloud. Si no hay internet, los datos esperan en la computadora principal y se envían
solos cuando vuelve.

## 1. Qué datos suben

Antes de conectar, la pantalla muestra este aviso, y para poder conectar hay que marcar **«Entendido»**:

> **Al conectar esta sucursal, sus datos se guardan en ADEL POS Cloud** para que puedas consultar tus reportes desde
> cualquier lugar: ventas, cobros, cortes de caja, cancelaciones, inventario, y las cuentas con el nombre, el teléfono y
> las notas del cliente cuando se capturan, además de las indicaciones de preparación de los productos. Solo tú y los
> usuarios que des de alta en ADEL POS Cloud pueden verlos. Puedes desconectar la sucursal cuando quieras; los datos que
> ya subieron se conservan en la nube.

- **También suben** el catálogo (productos, categorías y precios), los nombres de usuario de tu personal, los textos
  que escribe (motivos, referencias y comentarios) y, si lo importaste, el historial del sistema anterior.
- **Nunca suben** contraseñas ni PIN, ni las llaves de seguridad de la computadora.
- Al conectar, el **Registro de movimientos** anota «Sucursal conectada a Reportes en línea» con quién lo hizo, cuándo
  y la versión del aviso que aceptó.
- Lo que ya subió **se queda en ADEL POS Cloud** aunque desconectes la sucursal o dejes de pagar la función.

## 2. Antes de empezar

- **La clave de conexión**: tiene la forma `CLD-XXXX-XXXX-XXXX` (CLD y 12 letras y números). La genera ADEL POS Cloud:
  pídesela a soporte de AD-EL POS, que da de alta tu cuenta y tu sucursal con la licencia de tu computadora principal.
  **Dura 24 horas y sirve una sola vez**: si se vence, pide otra.
- **Internet en la computadora principal**: es la única que habla con ADEL POS Cloud. Las cajas y los teléfonos no lo
  necesitan para esto.
- **La licencia**: en Configuración › Licencia, la línea «Reportes en línea» dice si tu licencia la incluye. Puedes
  conectar aunque diga «No incluido»: los datos esperan en la computadora y empiezan a subir solos cuando la licencia la
  incluya (sección 6).
- **Un usuario con el permiso «Administrar Reportes en línea»** (de fábrica, el rol Administrador). Sin ese permiso el
  botón no aparece.

## 3. Conectar la sucursal

1. Abre **Administración › Sistema › Configuración** y toca **«Reportes en línea»** (arriba, junto a «Licencia»). También
   puedes escribir «Reportes en línea» (o «nube») en la paleta de comandos (⌘K en la Mac, Ctrl+K en Windows).
2. Debajo del título, **«En tu licencia:»** dice «Incluido en el plan», «Agregado activo hasta el …» o «No incluido».
   Con «No incluido» la pantalla explica: «Puedes conectar la sucursal desde ahora: los datos esperan en esta computadora
   y empiezan a subir solos cuando tu licencia incluya Reportes en línea.».
3. En **«Conectar esta sucursal»**, lee el aviso y marca **«Entendido»**. Mientras no lo marques, el botón «Conectar» no
   funciona y la pantalla dice «Marca «Entendido» para poder conectar.».
4. **«Dirección de ADEL POS Cloud»**: ya viene escrita («Ya viene escrita: cámbiala solo si soporte te lo pide.»). Si
   está vacía, escribe la que te dé soporte.
5. **«Clave de conexión»**: pega o escribe la clave. Puedes escribirla en minúsculas, con espacios o sin guiones: la
   pantalla la ordena sola (también cambia la O por 0 y la I o la L por 1). Mientras le falte algo te lo dice («Faltan 3
   caracteres.», «La clave empieza con CLD.»…), sin llamar a ADEL POS Cloud; cuando está completa dice «La clave tiene el
   formato correcto.».
6. Toca **«Conectar»**. Al terminar aparece «Sucursal conectada a ADEL POS Cloud: _Cuenta — Sucursal_.» y la pantalla
   cambia a **«Estado de la conexión»**.

Enseguida empieza a subir lo que ya tenías registrado («Subiendo historial: N %»). Puede tardar un rato, varios minutos
si tienes años de historial; mientras tanto el restaurante sigue trabajando y puedes salir de la pantalla.

Si no se pudo conectar, aparece un aviso con el motivo y **la clave se queda escrita** para que corrijas y lo intentes
otra vez:

| Si el aviso dice…                                                                                             | Qué hacer                                                                                                                                                                   |
| ------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| «No se pudo conectar con ADEL POS Cloud. Revisa la conexión a internet y la dirección, e inténtalo de nuevo.» | Revisa el internet de la computadora principal y que la dirección sea la que viene escrita; vuelve a tocar «Conectar».                                                      |
| «Esta dirección es de otro entorno.»                                                                          | La dirección es de otro ADEL POS Cloud que el de tu licencia (por ejemplo, el de pruebas). Pide a soporte la dirección correcta. La clave **no se gastó**: sigue sirviendo. |
| «La clave de conexión no es válida o ya venció. Pide una nueva.»                                              | Revisa que la escribiste bien; si ya pasaron 24 horas o ya se usó, pide otra a soporte.                                                                                     |
| «La licencia de esta computadora no corresponde a la sucursal de esta clave de conexión.»                     | La sucursal se dio de alta con otra licencia: avisa a soporte.                                                                                                              |
| «Esta computadora ya está conectada a otra sucursal de ADEL POS Cloud. Desconéctala primero.»                 | Avisa a soporte: la computadora sigue conectada a otra sucursal.                                                                                                            |
| «Para conectar Reportes en línea, esta computadora necesita una licencia activada.»                           | Activa primero la licencia en Configuración › Licencia.                                                                                                                     |

Cualquier otro motivo viene de ADEL POS Cloud, ya en español: haz lo que diga o avisa a soporte.

## 4. Qué muestra la pantalla

Con la sucursal conectada, **«Estado de la conexión»** dice:

- **«Conectado a _Cuenta — Sucursal_»**: los nombres de tu cuenta y tu sucursal en ADEL POS Cloud.
- **Una línea con cómo va el envío**:
  - «Al día: todo lo registrado ya está en ADEL POS Cloud.»;
  - «Enviando los datos a ADEL POS Cloud.»;
  - «No hay conexión con ADEL POS Cloud. Los datos esperan y se enviarán solos.» (sección 6);
  - «ADEL POS Cloud no recibe datos en este momento. Los datos esperan y se enviarán solos.», o el motivo que mande ADEL
    POS Cloud (por ejemplo, que tu licencia no incluye la función o que tu cuenta está suspendida);
  - «El envío está detenido.»: mira el aviso de abajo (sección 5).
- **«Función en la nube»**: si ADEL POS Cloud está recibiendo los datos de esta sucursal y hasta cuándo: «Activa hasta
  el …», «Activa en su tolerancia, hasta el …» (ya venció, pero sigue unos días más) o «No activa: …» con el motivo (por
  ejemplo, «No activa: la licencia no incluye Reportes en línea»). Con la función no activa: «Los datos esperan en esta
  computadora y empiezan a subir solos cuando la función esté activa.».
- **«Última sincronización»**: la última vez que ADEL POS Cloud recibió datos de esta sucursal («Todavía ninguna» al
  principio).
- **«Historial»**: «Preparando el historial para subirlo», «Subiendo historial: N %» con una barra de avance, o
  «Historial completo».
- **«Pendientes por enviar»**: solo si hay envíos listos que esperan a que ADEL POS Cloud los reciba («3 envíos»).

La pantalla se actualiza sola cada 30 segundos mientras está abierta; **«Actualizar»** la pone al día en ese momento.

## 5. Los avisos y qué hacer

Si hay algo que atender, aparece la sección **«Avisos de la conexión»**. Ningún aviso detiene el restaurante.

### La fecha u hora de la computadora

«La fecha u hora de esta computadora está mal. Corrígela para que tus reportes en línea sean correctos.»

La hora de la **computadora principal** tiene una diferencia grande (de más de un día) con la de ADEL POS Cloud. Los
datos siguen subiendo, pero tus reportes en línea pueden salir con fechas equivocadas. Corrige la fecha y hora de la
computadora principal (en Mac: Configuración del Sistema › General › Fecha y hora, «Ajustar la hora automáticamente»;
en Windows: Configuración › Hora e idioma › Fecha y hora, «Establecer la hora automáticamente»). El aviso se quita solo.

### Registros que ADEL POS Cloud no pudo leer

«ADEL POS Cloud no pudo leer N registros de esta sucursal — No es un error tuyo y no se perdió nada: los datos siguen
guardados en esta computadora. Avisa a soporte.»

Es un error del programa, no de quien usa la caja. El resto sigue subiendo normalmente. **Avisa a soporte.**

### Un corte de control que no cuadró

«Un corte de control no cuadró — Los totales que tiene ADEL POS Cloud no coinciden con los de esta computadora (revisado
el …). Avisa a soporte.»

Por lo menos una vez al día, y al terminar de subir el historial, ADEL POS Cloud compara sus totales de dinero (ventas,
cobros, devoluciones y movimientos de efectivo) con los de la computadora principal. No tiene que ver con los cortes de
caja. Si no coinciden, a ADEL POS Cloud le falta algo o tiene algo de más: tus reportes en línea podrían no cuadrar con
los de AD-EL POS. Tus datos en AD-EL POS no cambian. **Avisa a soporte.**

**Este aviso no se quita solo**, aunque las revisiones de los días siguientes sí cuadren: se queda hasta que soporte lo
resuelva o hasta que desconectes la sucursal. Lo normal es que soporte te pida **«Empezar de nuevo el envío»** (sección
8): todo se vuelve a subir y el aviso se quita cuando termina y la siguiente revisión cuadra.

### El envío está detenido

Aparece «El envío está detenido» con el motivo. Mientras tanto no se pierde nada: los datos esperan en la computadora
principal.

| Si dice…                                                                                                                                                                                          | Qué pasó y qué hacer                                                                                                                                                                                                                                                                    |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| «Esta sucursal ya no está conectada a ADEL POS Cloud.»                                                                                                                                            | Se desconectó desde ADEL POS Cloud, o se conectó otra computadora a la sucursal. La pantalla dice «Estaba conectado a …» y abajo aparece **«Conectar de nuevo»**: «Para volver a conectar esta sucursal necesitas una clave de conexión nueva.». Si no esperabas esto, avisa a soporte. |
| «ADEL POS Cloud ya recibió un envío distinto con este número. Puede haber una copia de esta computadora enviando datos. Contacta a soporte.» (u otro motivo que termina en «Contacta a soporte.») | Puede haber dos computadoras enviando los mismos datos, o se restauró una copia completa de la computadora o de su carpeta de datos (sección 6). **Avisa a soporte**; no uses «Empezar de nuevo el envío» sin que te lo pida.                                                           |
| «Esta instalación se copió de otra computadora: no se envía nada a ADEL POS Cloud hasta crear una identidad nueva para esta computadora.»                                                         | Es el mismo aviso de la pantalla «Licencia» («Crear una identidad nueva para esta computadora»): resuélvelo ahí o avisa a soporte. Con la identidad nueva, para volver a enviar desde esta computadora hace falta una clave de conexión nueva.                                          |
| «No se pudo comprobar esta computadora: no se envía nada a ADEL POS Cloud. Reinicia el servidor; si sigue igual, comunícate con soporte.»                                                         | Reinicia el servidor (en Mantenimiento, «Reiniciar», o reiniciando la computadora principal); si sigue, avisa a soporte.                                                                                                                                                                |

### El envío va retrasado

«El envío va retrasado — Hay una operación sin terminar en esta computadora desde el …: lo que registró se enviará cuando
termine. Si sigue así, avisa a soporte.»

Algo lleva más de 10 minutos sin terminar en la computadora principal, y lo que registró espera a que termine. Lo demás
sigue subiendo. Si el aviso no se quita, avisa a soporte.

## 6. Qué pasa si…

### No hay internet

La línea del estado dice «No hay conexión con ADEL POS Cloud. Los datos esperan y se enviarán solos.». El restaurante
sigue trabajando normalmente y **no se pierde nada**, aunque pase mucho tiempo: los datos esperan en la computadora
principal. Cuando vuelve el internet se envían solos; como la computadora vuelve a intentarlo cada vez con más espera
(hasta media hora entre intentos), puede tardar un poco en notarlo. No hace falta tocar nada.

### Restauras un respaldo

Al restaurar un respaldo de AD-EL POS (lo hace soporte; ver [INSTALAR_EN_RED.md](INSTALAR_EN_RED.md), «Restaurar un
respaldo»), la computadora lo nota sola y **vuelve a subir todo** desde el principio («Subiendo historial: N %»).
**Nada se duplica**: cada dato reemplaza al que ADEL POS Cloud ya tenía. Lo que se había registrado después de la fecha
del respaldo y ya había subido, ADEL POS Cloud no lo borra: lo marca como que ya no está en el punto de venta. En la
misma computadora no hace falta otra clave, aunque el respaldo sea de antes de conectar la sucursal (en otra
computadora, ver «Cambias de computadora»).

Restaurar **una copia completa de la computadora o de su carpeta de datos**, en lugar de un respaldo de AD-EL POS, es
distinto: la computadora no lo nota y el envío se detiene con un aviso que pide contactar a soporte (sección 5). Soporte
lo resuelve con «Empezar de nuevo el envío».

### Cambias de computadora

La computadora nueva necesita **una clave de conexión nueva**:

1. Soporte instala AD-EL POS en la computadora nueva y restaura en ella el respaldo del restaurante.
2. Activa la licencia en la computadora nueva (Configuración › Licencia; si ya estaba activada en la anterior, ofrece
   «Transferir a esta computadora»).
3. Pide a soporte una clave nueva y conecta desde «Reportes en línea» de la computadora nueva (sección 3). Como el
   respaldo trae la conexión de la computadora anterior, ahí puede aparecer «Conectar de nuevo» en lugar de «Conectar
   esta sucursal»: es lo mismo.

La computadora anterior deja de enviar: su pantalla dice «Esta sucursal ya no está conectada a ADEL POS Cloud.». La nueva
vuelve a subir todo, sin duplicar nada, y el historial del sistema anterior que ya estaba completo en ADEL POS Cloud no
vuelve a subir.

### Dejas de pagar la función

Cuando la función vence puede pasar unos días en tolerancia («Activa en su tolerancia, hasta el …») y después ADEL POS
Cloud deja de recibir datos: «Función en la nube» dice «No activa: …» y la línea del estado, el motivo que manda ADEL POS Cloud.

- **Lo que ya subió se queda** en ADEL POS Cloud.
- **Lo nuevo no se pierde**: espera en la computadora principal.
- Cuando vuelves a pagarla, la licencia cambia en el panel de licencias; la computadora se entera en su revisión diaria o
  cuando tocas **«Buscar actualización»** en Configuración › Licencia, se lo dice a ADEL POS Cloud y **todo lo que
  esperaba sube solo**.

## 7. Desconectar

1. En «Reportes en línea», toca **«Desconectar»** (en rojo).
2. Lee la confirmación: «Dejarás de enviar datos. Los que ya subieron se quedan en la nube. Para volver a conectar
   necesitarás una clave nueva.». **«Seguir conectado»** no cambia nada; **«Desconectar»** desconecta.
3. Aparece «Sucursal desconectada de ADEL POS Cloud. Los datos que ya subieron se quedan en la nube.» y la pantalla
   vuelve a «Conectar esta sucursal».

Lo que todavía no había subido no se pierde: sigue en la computadora principal y, si conectas otra vez (con una clave
nueva), se vuelve a subir todo, sin duplicar nada.

**Si ADEL POS Cloud no responde** (por ejemplo, sin internet), aparece **«ADEL POS Cloud no respondió»** con la opción
**«Desconectar solo en esta computadora»**: deja de enviar datos en ese momento, pero en ADEL POS Cloud la sucursal
seguirá apareciendo conectada. Al terminar dice «Sucursal desconectada solo en esta computadora. En ADEL POS Cloud
seguirá apareciendo conectada.». Avisa a soporte para que la desconecte también allá. Para volver a conectar necesitarás
una clave nueva.

## 8. Soporte técnico: «Empezar de nuevo el envío»

Al final de la pantalla, la sección **«Soporte técnico»** («Solo si soporte te lo pide») está cerrada; ábrela solo si
soporte te lo pide. Tiene la dirección de ADEL POS Cloud que usa la sucursal y el botón **«Empezar de nuevo el envío»**
(en rojo): «Vuelve a enviar a ADEL POS Cloud todos los datos de esta sucursal, desde el principio. Solo se usa si soporte
lo pide.».

Al tocarlo pide confirmar: «Solo hazlo si soporte te lo pidió. Todos los datos de esta sucursal se vuelven a enviar a
ADEL POS Cloud desde el principio, sin duplicarse; puede tardar un rato.» (**«No hacer nada»** o **«Empezar de nuevo el
envío»**). Después dice «Se empezó de nuevo el envío: los datos de esta sucursal se vuelven a enviar a ADEL POS Cloud.» y
el historial vuelve a subir con su avance. Soporte lo usa, por ejemplo, para quitar un envío detenido después de
restaurar una copia completa de la computadora o para resolver un corte de control que no cuadró.

## Lo que ya se comprobó y lo que falta

**Ya se comprobó contra el ADEL POS Cloud de pruebas en internet**, con datos inventados y una computadora de pruebas
separada del restaurante: conectar desde esta pantalla con una clave nueva y la dirección que ya viene escrita; subir el
historial con su avance (unos 16 500 registros, incluido un historial del sistema anterior) hasta «Historial completo» y
«Al día»; apagar y volver a encender el servidor a media subida sin perder ni duplicar nada (mientras tanto la pantalla
dijo «No hay conexión con ADEL POS Cloud…» y después siguió sola); un día de operación con ventas de mesa y para llevar,
varias formas de pago, productos cancelados, una cantidad reducida, una cuenta cancelada y el corte de caja; que ADEL POS Cloud tenía lo mismo que la
computadora (lo revisó soporte en el servidor de ADEL POS Cloud), sin registros que no pudiera leer y con el corte de
control cuadrado; y desconectar desde la pantalla.

**Falta comprobar** la aplicación instalada en el restaurante, el cambio de computadora completo, un corte de control
que no cuadre en un ADEL POS Cloud real y **todo en Windows**.
