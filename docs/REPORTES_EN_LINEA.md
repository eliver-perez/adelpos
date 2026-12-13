# Reportes en línea (ADEL POS Cloud)

Guía corta para conectar la sucursal con **ADEL POS Cloud** y entender lo que dice la pantalla **«Reportes en línea»**.
Desde la versión 0.21.0 (etapa N2); la **conexión automática**, que conecta la sucursal sin clave, desde la 0.22.0
(etapa N3). Desde la 0.22.1 (etapa N3.1), la conexión automática reconoce tu sucursal aunque en ADEL POS Cloud le
cambien el nombre.

Con Reportes en línea, la computadora principal del restaurante envía sus datos a ADEL POS Cloud para que puedas
consultar tus reportes desde cualquier lugar. **El restaurante sigue trabajando igual**: cobrar, enviar a cocina o cerrar
la caja nunca esperan a ADEL POS Cloud. Si no hay internet, los datos esperan en la computadora principal y se envían
solos cuando vuelve.

## 1. Qué datos suben

Antes de conectar, la pantalla muestra siempre este aviso, con el nombre de tu cuenta y tu sucursal en ADEL POS Cloud:

> **Vas a conectar esta computadora a _Cuenta — Sucursal_.** Al conectarla, sus datos se guardan en ADEL POS Cloud para
> que puedas consultar tus reportes desde cualquier lugar: ventas, cobros, cortes de caja, cancelaciones, inventario, el
> catálogo de productos, los nombres de tus usuarios, el historial importado del sistema anterior, y las cuentas con el
> nombre, el teléfono y las notas del cliente cuando se capturan, además de las indicaciones de preparación de los
> productos. Solo tú y los usuarios que des de alta en ADEL POS Cloud pueden verlos. Puedes desconectar la sucursal
> cuando quieras; los datos que ya subieron se conservan en la nube.

- En la **conexión automática** (sección 3), el botón que conecta es la aceptación del aviso: «Aceptar y conectar», o
  «Recuperar la conexión» y «Pedir el cambio», que llevan debajo «Al presionar «Recuperar la conexión» aceptas este
  aviso.» o «Al presionar «Pedir el cambio» aceptas este aviso.».
- **Con la clave de conexión** la pantalla todavía no sabe a qué sucursal vas a conectar, así que el aviso empieza en
  «**Al conectarla, sus datos se guardan en ADEL POS Cloud** para que puedas…» (lo demás es igual), y para poder
  conectar hay que marcar **«Entendido»**.
- El aviso se acepta **cada vez** que conectas: nunca queda aceptado de una vez para siempre.
- **También suben** los textos que escribe tu personal (motivos, referencias y comentarios).
- **Nunca suben** contraseñas ni PIN, ni las llaves de seguridad de la computadora.
- Al conectar, el **Registro de movimientos** anota «Sucursal conectada a Reportes en línea» con quién lo hizo, cuándo
  y la versión del aviso que aceptó; al pedir el cambio de computadora (sección 6), «Se pidió conectar esta computadora
  a Reportes en línea en lugar de la otra».
- Lo que ya subió **se queda en ADEL POS Cloud** aunque desconectes la sucursal o dejes de pagar la función.

## 2. Antes de empezar

- **La licencia**: en Configuración › Licencia, la línea «Reportes en línea» dice si tu licencia la incluye. Para que la
  sucursal se conecte sola, la licencia debe incluirla. Con la clave puedes conectar aunque diga «No incluido»: los
  datos esperan en la computadora y empiezan a subir solos cuando la licencia la incluya (sección 6).
- **Tu sucursal en ADEL POS Cloud**: la da de alta tu proveedor (soporte de AD-EL POS), con la licencia de tu
  computadora principal. Con eso, la sucursal se puede **conectar sola, sin clave** (sección 3.1).
- **La clave de conexión** sigue funcionando: tiene la forma `CLD-XXXX-XXXX-XXXX` (CLD y 12 letras y números) y la
  genera ADEL POS Cloud; pídesela a soporte. **Dura 24 horas y sirve una sola vez**: si se vence, pide otra.
- **Internet en la computadora principal**: es la única que habla con ADEL POS Cloud. Las cajas y los teléfonos no lo
  necesitan para esto.
- **Un usuario con el permiso «Administrar Reportes en línea»** (de fábrica, el rol Administrador). Sin ese permiso el
  botón no aparece, ni el aviso de la pantalla principal.

## 3. Conectar la sucursal

Abre **Administración › Sistema › Configuración** y toca **«Reportes en línea»** (arriba, junto a «Licencia»). También
puedes escribir «Reportes en línea» (o «nube») en la paleta de comandos (⌘K en la Mac, Ctrl+K en Windows). Debajo del
título, **«En tu licencia:»** dice «Incluido en el plan», «Agregado activo hasta el …» o «No incluido».

### 3.1 Se conecta sola (conexión automática)

1. Cuando la computadora principal recibe una licencia que incluye Reportes en línea, pregunta sola a ADEL POS Cloud si
   tu sucursal ya está dada de alta. Si lo está, en la **pantalla principal** aparece el aviso **«Tu sucursal ya puede
   conectarse a Reportes en línea»**: «Abre Reportes en línea para ver a qué cuenta y sucursal se conectaría. No se
   conecta hasta que aceptes el aviso.». **«Abrir Reportes en línea»** abre la pantalla; **«Cerrar»** lo quita en esta
   computadora (no vuelve hasta la siguiente actualización de la licencia). Solo lo ven los usuarios con «Administrar
   Reportes en línea».
2. En «Reportes en línea», la sección **«Conexión automática»** dice «Revisando con ADEL POS Cloud si esta sucursal
   puede conectarse sola…» y después **«Tu sucursal está lista para conectarse a Reportes en línea: _Cuenta —
   Sucursal_.»**, con el aviso de la sección 1.
3. Revisa que la cuenta y la sucursal sean las tuyas y toca **«Aceptar y conectar»** (mientras conecta dice
   «Conectando…»). Al terminar aparece «Sucursal conectada a ADEL POS Cloud: _Cuenta — Sucursal_.» y la pantalla cambia
   a **«Estado de la conexión»**. **Solo se conecta a la sucursal que aceptaste**:
   - Si desde que abriste la pantalla en ADEL POS Cloud **solo le cambiaron el nombre** a tu sucursal, es la misma: se
     conecta y verás el nombre nuevo.
   - Si tu licencia **pasó a otra sucursal**, no se conecta: aparece «La sucursal cambió desde que revisaste. Vuelve a
     revisar antes de conectar.», la pantalla vuelve a revisar sola y muestra la sucursal nueva con la línea «La
     sucursal cambió desde que revisaste. Revisa a dónde se conectará esta computadora antes de aceptar.». Revisa la
     cuenta y la sucursal nuevas y, si son las tuyas, toca otra vez **«Aceptar y conectar»**.
   - Si cambió otra cosa, aparece «Lo que dice ADEL POS Cloud cambió. Revisa otra vez antes de conectar.» y la pantalla
     también vuelve a revisar sola.

**Nada se conecta solo**: la computadora solo pregunta. Pregunta al recibir una licencia nueva, al abrir la pantalla y
cuando tocas **«Volver a revisar»**; después de preguntar, ese botón queda apagado un par de minutos («Podrás volver a
revisar a las …»). Si prefieres la clave, **«Usar una clave de conexión»** muestra el formulario de la sección 3.2.

Enseguida empieza a subir lo que ya tenías registrado («Subiendo historial: N %»). Puede tardar un rato, varios minutos
si tienes años de historial; mientras tanto el restaurante sigue trabajando y puedes salir de la pantalla.

### 3.2 Con la clave de conexión

Si la conexión automática no aplica (por ejemplo, la sucursal no la admite), el formulario **«Conectar esta sucursal»**
aparece directamente; si no, está detrás de **«Usar una clave de conexión»**.

1. Lee el aviso y marca **«Entendido»**. Mientras no lo marques, el botón «Conectar» no funciona y la pantalla dice
   «Marca «Entendido» para poder conectar.».
2. **«Dirección de ADEL POS Cloud»**: ya viene escrita («Ya viene escrita: cámbiala solo si soporte te lo pide.»). Si
   está vacía, escribe la que te dé soporte.
3. **«Clave de conexión»**: pega o escribe la clave. Puedes escribirla en minúsculas, con espacios o sin guiones: la
   pantalla la ordena sola (también cambia la O por 0 y la I o la L por 1). Mientras le falte algo te lo dice («Faltan 3
   caracteres.», «La clave empieza con CLD.»…), sin llamar a ADEL POS Cloud; cuando está completa dice «La clave tiene el
   formato correcto.».
4. Toca **«Conectar»**. Al terminar aparece «Sucursal conectada a ADEL POS Cloud: _Cuenta — Sucursal_.» y la pantalla
   cambia a **«Estado de la conexión»**.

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

### 3.3 Lo que puede decir la conexión automática

Los textos que vienen de ADEL POS Cloud se muestran tal cual. La clave queda siempre como alternativa, salvo donde se
dice lo contrario.

| La sección «Conexión automática» dice…                                                                                                                     | Qué significa y qué hacer                                                                                                                                                                                                                          |
| ---------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| «Tu sucursal está lista para conectarse a Reportes en línea: _Cuenta — Sucursal_.»                                                                         | Revisa que sea tu sucursal y toca **«Aceptar y conectar»** (sección 3.1).                                                                                                                                                                          |
| «La sucursal cambió desde que revisaste. Revisa a dónde se conectará esta computadora antes de aceptar.»                                                   | Mientras tenías la pantalla abierta, tu licencia pasó a otra sucursal en ADEL POS Cloud. No se conectó nada. Revisa la cuenta y la sucursal que se muestran ahora: si son las tuyas, toca **«Aceptar y conectar»**; si no, habla con tu proveedor. |
| «Esta computadora ya está conectada a _Cuenta — Sucursal_ en la nube.»                                                                                     | ADEL POS Cloud la tiene conectada, pero esta computadora no (por ejemplo, después de «Desconectar solo en esta computadora», sección 7). Toca **«Recuperar la conexión»**: la vuelve a conectar sin clave. Aquí no se ofrece la clave.             |
| «Esta sucursal ya está conectada desde otra computadora. Puedes pedirle al administrador que conecte esta en su lugar, o usar una clave de conexión.»      | Otra computadora está conectada a tu sucursal. Si esta la reemplaza, toca **«Pedir el cambio»** (sección 6, «Cambias de computadora»).                                                                                                             |
| «Ya pediste conectar esta computadora en lugar de la otra. Espera la aprobación del administrador o usa una clave de conexión.» y «Pediste el cambio el …» | La solicitud espera a tu proveedor. Abajo aparece el **«Código de esta computadora»**: dáselo para que apruebe esta y no otra. Después toca **«Volver a revisar»**.                                                                                |
| «El administrador rechazó el cambio el …»                                                                                                                  | Tu proveedor no aprobó el cambio. Puedes **«Pedir el cambio»** otra vez (después de hablar con él) o usar una clave.                                                                                                                               |
| «La aprobación del cambio venció sin usarse.»                                                                                                              | La aprobación vence si no se usa en unos días. Pide el cambio otra vez.                                                                                                                                                                            |
| «El administrador aprobó conectar esta computadora a _Cuenta — Sucursal_ en lugar de la que estaba conectada. Esa computadora dejará de enviar datos.»     | Toca **«Aceptar y conectar»**. La otra computadora deja de enviar.                                                                                                                                                                                 |
| «Tu servicio está contratado; tu cuenta aún se está preparando. Intenta más tarde o usa una clave de conexión.»                                            | Tu sucursal todavía no está dada de alta en ADEL POS Cloud con esta licencia. Avisa a tu proveedor y, cuando te diga que ya está, toca **«Volver a revisar»**.                                                                                     |
| «Esta sucursal no admite la conexión automática. Pide una clave de conexión.»                                                                              | En ADEL POS Cloud tu sucursal tiene apagada la conexión automática (por ejemplo, porque se desconectó desde ahí). Usa la clave: el formulario aparece abajo.                                                                                       |
| «Tu cuenta de ADEL POS Cloud está suspendida. Los datos se guardan en el restaurante y se enviarán cuando se reactive.»                                    | La cuenta o la sucursal están suspendidas en ADEL POS Cloud. Habla con tu proveedor. **No se ofrece la clave** ni ningún botón: tampoco serviría.                                                                                                  |
| «Tu licencia no incluye ADEL POS Cloud o ya venció. Los datos se guardan en el restaurante y se enviarán cuando se active.»                                | ADEL POS Cloud ve tu licencia sin Reportes en línea. Si ya la renovaste, toca **«Buscar actualización»** (solo con «Administrar la licencia»; si no, la pantalla te dice que se lo pidas a quien la administra) y después **«Volver a revisar»**.  |
| «ADEL POS Cloud no pudo comprobar la licencia de esta computadora. Actualiza tu licencia e intenta de nuevo.»                                              | Toca **«Buscar actualización»**; si sigue igual, avisa a soporte. Aquí no se ofrece la clave.                                                                                                                                                      |
| «Esta computadora ya está conectada a otra sucursal de ADEL POS Cloud. Desconéctala primero.» y «Esta computadora está conectada a _Cuenta — Sucursal_.»   | Esta computadora quedó conectada a **otra** sucursal. **«Desconectar»** (con su confirmación) la desconecta de esa sucursal en ADEL POS Cloud; después toca «Volver a revisar». Aquí no se ofrece la clave.                                        |
| «No se pudo conectar con ADEL POS Cloud. Revisa la conexión a internet y la dirección, e inténtalo de nuevo.»                                              | Sin internet o ADEL POS Cloud no respondió. Revisa el internet y toca **«Volver a revisar»** (se enciende en unos segundos).                                                                                                                       |
| «ADEL POS Cloud pidió esperar: podrás intentarlo de nuevo a las …»                                                                                         | Se hicieron muchos intentos seguidos. Espera a esa hora.                                                                                                                                                                                           |
| «ADEL POS Cloud respondió algo inesperado. Revisa la dirección en Configuración o contacta a soporte.»                                                     | La respuesta de ADEL POS Cloud no se pudo leer (por ejemplo, la dirección no es la de ADEL POS Cloud). Avisa a soporte; mientras, puedes usar la clave.                                                                                            |

Si la sección no aparece y solo está «Conectar esta sucursal», la conexión automática no aplica (por ejemplo, la
licencia no incluye Reportes en línea): usa la clave.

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

| Si dice…                                                                                                                                                                                          | Qué pasó y qué hacer                                                                                                                                                                                                                                                                   |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| «Esta sucursal ya no está conectada a ADEL POS Cloud.»                                                                                                                                            | Se desconectó desde ADEL POS Cloud, o se conectó otra computadora a la sucursal. La pantalla dice «Estaba conectado a …» y abajo aparece la **conexión automática** (sección 3.3) o, si no aplica, **«Conectar de nuevo»** con una clave nueva. Si no esperabas esto, avisa a soporte. |
| «ADEL POS Cloud ya recibió un envío distinto con este número. Puede haber una copia de esta computadora enviando datos. Contacta a soporte.» (u otro motivo que termina en «Contacta a soporte.») | Puede haber dos computadoras enviando los mismos datos, o se restauró una copia completa de la computadora o de su carpeta de datos (sección 6). **Avisa a soporte**; no uses «Empezar de nuevo el envío» sin que te lo pida.                                                          |
| «Esta instalación se copió de otra computadora: no se envía nada a ADEL POS Cloud hasta crear una identidad nueva para esta computadora.»                                                         | Es el mismo aviso de la pantalla «Licencia» («Crear una identidad nueva para esta computadora»): resuélvelo ahí o avisa a soporte. Con la identidad nueva, para volver a enviar desde esta computadora hace falta una clave de conexión nueva.                                         |
| «No se pudo comprobar esta computadora: no se envía nada a ADEL POS Cloud. Reinicia el servidor; si sigue igual, comunícate con soporte.»                                                         | Reinicia el servidor (en Mantenimiento, «Reiniciar», o reiniciando la computadora principal); si sigue, avisa a soporte.                                                                                                                                                               |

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

La computadora nueva se conecta **pidiendo el cambio**; tu proveedor lo aprueba en ADEL POS Cloud. No hace falta una
clave (aunque también sirve).

1. Soporte instala AD-EL POS en la computadora nueva y restaura en ella el respaldo del restaurante.
2. Activa la licencia en la computadora nueva (Configuración › Licencia; si ya estaba activada en la anterior, ofrece
   «Transferir a esta computadora»).
3. En «Reportes en línea» de la computadora nueva, la conexión automática dice «Esta sucursal ya está conectada desde
   otra computadora. Puedes pedirle al administrador que conecte esta en su lugar, o usar una clave de conexión.» y
   «Si el administrador lo aprueba, esta computadora reemplazará a la que está conectada a _Cuenta — Sucursal_.». Toca
   **«Pedir el cambio»** (es la aceptación del aviso). Aparece «Esta sucursal ya está conectada desde otra computadora.
   Pedimos la aprobación del administrador para cambiarla; intenta de nuevo cuando la apruebe o usa una clave de
   conexión.» y el botón se apaga.
4. Toca **«Volver a revisar»**: «Pediste el cambio el …» y el **«Código de esta computadora»** («Así aparece esta
   computadora en el panel del administrador de ADEL POS Cloud, para que apruebe el cambio de esta y no de otra.»).
   Avisa a tu proveedor y dale ese código.
5. Cuando lo apruebe, toca «Volver a revisar»: «El administrador aprobó conectar esta computadora a _Cuenta —
   Sucursal_ en lugar de la que estaba conectada. Esa computadora dejará de enviar datos.». Toca **«Aceptar y
   conectar»**.

Si lo rechaza, la pantalla dice «El administrador rechazó el cambio el …» y puedes pedirlo otra vez; si la aprobación no
se usa en unos días, «La aprobación del cambio venció sin usarse.». Con una clave nueva también se puede conectar
(sección 3.2). Como el respaldo trae la conexión de la computadora anterior, arriba puede aparecer «Estaba conectado a
…»: es lo mismo.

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
   tendrás que aceptar otra vez el aviso.». **«Seguir conectado»** no cambia nada; **«Desconectar»** desconecta.
3. Aparece «Sucursal desconectada de ADEL POS Cloud. Los datos que ya subieron se quedan en la nube.» y la pantalla
   vuelve a la conexión automática: «Tu sucursal está lista para conectarse a Reportes en línea: _Cuenta — Sucursal_.».
   Para conectar otra vez basta **«Aceptar y conectar»**, sin clave (o la clave, con «Usar una clave de conexión»).

Lo que todavía no había subido no se pierde: sigue en la computadora principal y, si conectas otra vez, se vuelve a
subir todo, sin duplicar nada.

**Si ADEL POS Cloud no responde** (por ejemplo, sin internet), aparece **«ADEL POS Cloud no respondió»** con la opción
**«Desconectar solo en esta computadora»**: «Puedes desconectar solo en esta computadora: deja de enviar datos ahora,
pero en ADEL POS Cloud la sucursal seguirá apareciendo conectada. Para volver a conectar tendrás que aceptar otra vez el
aviso.». Al terminar dice «Sucursal desconectada solo en esta computadora. En ADEL POS Cloud seguirá apareciendo
conectada.». Cuando vuelva el internet, la conexión automática dice «Esta computadora ya está conectada a _Cuenta —
Sucursal_ en la nube.»: **«Recuperar la conexión»** la vuelve a conectar. Si lo que querías era dejarla desconectada,
avisa a soporte para que la desconecte también allá.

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

**La conexión automática** (versión 0.22.0) se comprobó con pruebas automáticas contra una copia de ADEL POS Cloud en la
computadora de desarrollo, con datos inventados: el aviso de la pantalla principal, conectar sola, recuperar la
conexión, pedir el cambio con el rechazo y la aprobación del administrador (la «otra computadora» era un simulador), la
conexión automática apagada, la sucursal y la cuenta suspendidas y la sucursal que todavía no existe. El 13/12/2026 se
comprobó también contra el ADEL POS Cloud de pruebas en internet, con el propietario y dos computadoras de pruebas:
conectar sola, recuperar la conexión con un respaldo restaurado, desconectar y volver a conectar, la conexión automática
apagada y encendida, el cambio de computadora rechazado y después aprobado, y la cuenta suspendida y reactivada.

**Que reconozca la sucursal aunque le cambien el nombre** (versión 0.22.1) se comprobó con pruebas automáticas contra
una copia de ADEL POS Cloud 1.1.1 en la computadora de desarrollo: la sucursal renombrada mientras la pantalla estaba
abierta (se conecta con el nombre nuevo) y la licencia pasada a otra sucursal (no se conecta, muestra la sucursal nueva
y pide aceptar otra vez).

**Falta comprobar** la aplicación instalada en el restaurante, un corte de control que no cuadre en un ADEL POS Cloud
real y **todo en Windows**.
