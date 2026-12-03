# Desbloqueo de la fecha y hora con el archivo `.unlock`

Para el **propietario de AD-EL POS** y **soporte**. Desde la versión 0.19.0 (etapa L2, [especificación](../etapas/ETAPA_L2_LICENCIAS_V1_1.md)
§2), la única forma de quitar a mano el bloqueo «Sistema detenido por la fecha y hora de la computadora» es un **archivo
de desbloqueo** (`.unlock`) que el propietario genera en el **panel de licencias**. Lo define la §9.3 del
[contrato de licencias v1.1.1](CONTRATO_LICENCIAS_ADEL_POS.md) (y la sección 8 de su [guía](INTEGRACION_ADEL_POS.md)).

Reemplaza al desbloqueo de soporte de la etapa L1 (código de solicitud y respuesta firmada con una herramienta propia),
que se retiró: ver [Lo que se retiró](#lo-que-se-retiró).

## Cuándo hace falta

La computadora principal se detiene cuando su reloj queda más de **10 minutos antes de la última actividad registrada**
(la «última hora confiable»). Es el estado **«hora no confiable»** de la §6 del contrato: se bloquea todo lo que
registra algo con fecha, **también cobrar**; reportes, historial, respaldos y la pantalla de la licencia siguen.

- **Casi siempre basta con corregir la fecha y hora de la computadora**: el bloqueo se quita solo en cuanto el reloj
  queda bien. No hace falta ningún archivo.
- **El archivo hace falta cuando el bloqueo sigue con el reloj ya correcto.** Pasa cuando la computadora tuvo la fecha
  en el futuro, se registró actividad con esa fecha y después se corrigió la hora: ahora la hora real queda «antes» de la
  última actividad y AD-EL POS no puede salir de ese estado por sí solo.
- «Comprobar la hora con internet» ayuda a distinguir los dos casos: si el reloj no coincide con el de internet, dice a
  qué hora corregirlo; si coincide y el sistema sigue detenido, dice que hace falta un archivo de desbloqueo. Ya no
  cambia la última hora confiable (especificación §3).

Si la computadora tiene la fecha adelantada, un salto así también puede mostrar una suscripción en Tolerancia o Vencida:
al aceptar el archivo, Go vuelve a calcular el estado de la licencia con la hora corregida.

## Primero se corrige la fecha y hora

El archivo solo se acepta si la **hora actual de la computadora** está entre la hora en que se generó (menos 10
minutos) y su vencimiento, 24 horas después. Por eso, **primero se corrige la fecha y hora de la computadora** (en Mac:
Configuración del Sistema › General › Fecha y hora, «Ajustar la hora automáticamente»; en Windows: Configuración › Hora
e idioma › Fecha y hora, «Establecer la hora automáticamente») y **después** se genera e importa el archivo. Si se
importa con el reloj todavía atrasado, se rechaza y se puede volver a importar en cuanto la hora esté bien, mientras no
pasen las 24 horas.

## Cómo se genera (en el panel de licencias, lo hace el propietario)

1. En el panel, abrir el **detalle de la licencia** del restaurante. La licencia debe tener una **activación vigente**
   (la computadora principal activada); no se puede para una licencia revocada ni sin activar.
2. **«Generar desbloqueo de hora»**.
3. Leer lo que hace, marcar «Entiendo que el archivo solo sirve para esta computadora y vence en 24 horas.», escribir el
   **motivo del desbloqueo** (obligatorio) y **volver a autenticarse**.
4. **«Generar y descargar el archivo»**: se descarga `adelpos-desbloqueo-<primeros 8 del server_id>-<AAAAMMDD-HHMM>.unlock`
   (la fecha en la zona horaria del cliente). El panel **no guarda una copia**: si se pierde, se genera otro. Queda en su
   auditoría y en la sección «Desbloqueos de hora» de la licencia, con quién lo generó, cuándo, para qué computadora,
   el motivo y su identificador (`unlock_id`).
5. **Enviar el archivo al restaurante** (correo, mensaje o memoria USB). El trato con el cliente y la entrega los hace el
   equipo de AD-EL POS.

El archivo:

- **vale 24 horas** desde que se generó;
- es **de un solo uso**: la computadora recuerda su `unlock_id` para siempre;
- está **ligado a la computadora**: a su identidad (`server_id` y llave de la instalación) y a la licencia y la
  activación que tiene aceptadas. Si la licencia se transfirió o se volvió a activar después de generarlo, hay que
  generar otro;
- lo **firma el servidor de licencias** con las mismas llaves que las licencias de ese entorno (`test` o `production`):
  no hay otra llave ni otra herramienta;
- **no cambia la licencia** ni alarga ninguna licencia ni función.

## Cómo se importa (en el restaurante)

En la **computadora principal** (la que tiene el servidor), con la sesión de cualquier usuario: quien esté en la caja
debe poder resolverlo, y la seguridad está en la firma del archivo.

1. Corregir la fecha y hora de la computadora (ver arriba).
2. Elegir **«Importar archivo de desbloqueo»**:
   - en la pantalla «Sistema detenido por la fecha y hora de la computadora», en «Cómo resolverlo», paso 3: debajo de
     «Si la hora de la computadora es correcta y el problema sigue, comunícate con soporte.» dice «Soporte te enviará
     un archivo de desbloqueo. Primero corrige la fecha y hora de la computadora; después importa el archivo.», o
   - en **Configuración › Licencia**, sección «Desbloqueo de la fecha y hora» (solo en la computadora principal y con
     una licencia activada; no pide «Administrar la licencia»). Sirve también si la pantalla de la hora ya se cerró.
3. Elegir el archivo `.unlock` que envió soporte (el diálogo solo muestra archivos `.unlock`, de hasta 16 KiB).

Si se acepta y el reloj ya está bien, dice «Se aplicó el archivo de desbloqueo: el sistema ya funciona con
normalidad.» y la pantalla de la hora pasa a «La fecha y hora de la computadora es correcta». Si se acepta pero el
reloj sigue atrasado respecto de la hora nueva, dice «Se aplicó el archivo de desbloqueo, pero la fecha y hora de la
computadora sigue siendo anterior a la última actividad. Corrígela.». Si se rechaza, el motivo
queda escrito debajo del botón (ver [Rechazos](#rechazos)). El archivo se importa en la computadora principal: desde
otra terminal, Go lo rechaza («El archivo de desbloqueo se importa en la computadora principal.»). Con un servidor
anterior a la 0.19.0 (sin la capacidad `license-unlock-v1`), el escritorio no muestra el botón.

## Qué pasa al aceptarlo

- La última hora confiable pasa a ser la hora en que se generó el archivo (`issued_at`), **aunque sea anterior** a la
  guardada: es la única excepción a «solo sube» (§5.6 del contrato).
- AD-EL POS vuelve a revisar la hora: si el reloj ya está bien, **el bloqueo se quita en ese momento**, en la computadora
  principal y en las terminales.
- El `unlock_id` queda como usado, en la carpeta de la identidad (`estado.json`) y en la base
  (`app.license_used_unlocks`, migración 0032). Vale la unión de las dos copias: ni reiniciar, ni borrar `estado.json`,
  ni restaurar un respaldo anterior de la base vuelven a habilitar el archivo. **Límite conocido** (decisión L2-D13):
  quien borra `estado.json` **y** además vacía esa tabla, o restaura una instantánea completa de la computadora, puede
  volver a usar el archivo dentro de sus 24 horas; con eso solo vuelve a poner la última hora confiable en la hora en
  que se generó el archivo.
- **Las operaciones registradas con fecha futura no se modifican**: el propietario las revisa en el Registro de
  movimientos.
- **La auditoría** («Archivo de desbloqueo aplicado», `license.time_unlocked`) registra el desbloqueo con los datos del
  archivo (`unlock_id`, licencia, activación, cuándo se generó y cuándo vence, y la llave que lo firmó) y la última hora
  confiable anterior y la nueva. Se escribe antes de aplicarlo: si después no se pudo guardar, queda otra igual con
  «no se aplicó» y el archivo sigue sin usar. El archivo **no trae el motivo** (decisión L2-D4): el
  motivo se consulta en el panel, en «Desbloqueos de hora», por el `unlock_id`.

## Rechazos

Un archivo rechazado **no cambia nada** y queda en la auditoría («Archivo de desbloqueo rechazado»,
`license.time_unlock_rejected`) con su motivo. Cada rechazo tiene su mensaje (decisión L2-D8: un archivo editado a mano
casi siempre falla la firma, así que la firma inválida se dice «alterado»):

| Qué pasó                            | Por qué                                                                                                                                                       | Qué hacer                                                                              |
| ----------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- |
| Alterado                            | La firma no corresponde (el archivo se editó o se dañó) o no es un archivo de desbloqueo (por ejemplo, un `.lic`)                                             | Volver a descargarlo o generar otro, sin abrirlo ni editarlo                           |
| Llave no confiable                  | No lo firmó el servidor de licencias de este entorno (un archivo del panel de pruebas en una versión de producción, o algo de la herramienta vieja)           | Generarlo en el panel del entorno correcto                                             |
| De otra computadora                 | Es para otra instalación                                                                                                                                      | Generar otro para esta computadora                                                     |
| De otra licencia o activación       | Es para otra licencia, o para una activación anterior de esta computadora (por ejemplo, la licencia se transfirió o se volvió a activar después de generarlo) | Generar otro para la licencia y la activación vigentes                                 |
| Sin licencia activada               | La computadora no tiene una licencia activada                                                                                                                 | Activar la licencia; si después sigue detenido, generar el archivo                     |
| Vencido                             | Pasaron más de 24 horas desde que se generó (o el reloj de la computadora está adelantado)                                                                    | Revisar la fecha y hora; si es correcta, generar otro                                  |
| Antes de corregir la fecha y hora   | El reloj de la computadora sigue antes de la hora en que se generó (menos 10 minutos)                                                                         | Corregir la fecha y hora y volver a importarlo dentro de las 24 horas                  |
| Ya usado                            | Ese archivo ya se importó en esta computadora                                                                                                                 | Si el sistema sigue detenido, generar otro                                             |
| Instalación copiada o sin comprobar | La carpeta de datos se copió de otra computadora, o no se pudo comprobar este equipo                                                                          | Primero crear una identidad nueva en Configuración › Licencia, o reiniciar el servidor |

Los códigos de error y sus detalles para la API los documenta [docs/API_V1.md](../API_V1.md) (Fase B).

## Lo que se retiró

Hasta la versión 0.18.0, el desbloqueo sin internet era el de la §6.4 de la etapa L1 (L1-D19): la pantalla de la hora
mostraba un **código de solicitud** de 24 caracteres, el propietario lo respondía con una herramienta de línea de
órdenes y una **llave de soporte** guardada en su computadora, y el restaurante **pegaba la respuesta** o la importaba
como archivo `.desbloqueo`. **El propietario decidió retirarlo** (especificación L2 §2.2): una segunda llave y una
herramienta fuera del panel son una puerta más para un ataque. Desde la 0.19.0:

- ya no existen la herramienta, la llave pública de soporte que llevaba el servidor, las rutas
  `license/support-request` y `license/support-unlock` (responden 404) ni las pantallas
  del código y de la respuesta;
- **un código o una respuesta de la herramienta vieja ya no se acepta** por ningún camino: ni con esas rutas, ni como
  archivo de licencia, ni como archivo de desbloqueo (su llave no es de confianza);
- una solicitud pendiente que haya quedado guardada en una instalación se ignora sin error y desaparece la siguiente vez
  que se guarda el estado de la licencia;
- el Registro de movimientos conserva las acciones de antes («Código de desbloqueo de soporte pedido», «Desbloqueo de
  soporte aplicado» y «Desbloqueo de soporte rechazado») con sus nombres;
- **la llave privada de desarrollo** que está en `~/.adel-pos-dev/soporte/` de la computadora del propietario, fuera del
  repositorio, **ya no se usa**: el propietario puede borrarla cuando quiera (ningún proceso la borra);
- en producción no hay que generar ninguna llave de soporte ([PASO_A_PRODUCCION.md](PASO_A_PRODUCCION.md)).

Lo vigilan las pruebas de Go de `backend/internal/licensing/support_retired_test.go` (la herramienta, la llave y sus
rutas no vuelven al código, al escritorio, a los scripts ni al servidor compilado) y, en cada entrega, la comprobación
del `.pkg`: el servidor que va dentro de la aplicación no lleva la llave pública de soporte ni la herramienta.
