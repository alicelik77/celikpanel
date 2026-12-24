---
id: mail-backups
title: Copias del correo
roles: [admin, reseller, customer]
topics: [mail-backups#nightly]
keywords: [copia nocturna, mensaje eliminado, recuperar, restaurar correo, restic, copia remota del correo]
---

Las copias de un buzón son independientes de las del sitio: copias nocturnas en este servidor y, cuando usted la activa, una copia en una ubicación fuera de él. Ambas están en la sección **Correo** del dominio, en **Copias del correo**.

## Copias nocturnas del correo {#nightly}

Cada buzón se copia por sí solo una vez por noche, a partir de las 02:30 aproximadamente, hora del servidor, un buzón tras otro. No hay nada que activar. Se conservan las últimas 14 noches; el administrador puede elegir de 3 a 60 en **Copias del correo**, en el menú Servidor. El correo sigue llegando mientras se hace una copia.

:::warning
Las copias están en el mismo servidor y en el mismo disco que el correo. Un mensaje eliminado se puede recuperar; si se pierde el disco, se pierden a la vez el correo y estas copias. Para protegerse de eso, [envíe además una copia a otro lugar](#mail-remote).
:::

Una copia contiene todos los mensajes de todas las carpetas, los filtros, los ajustes del buzón en este servidor (la contraseña como hash, el tamaño, el reenvío y la respuesta automática) y, cuando está instalado el correo web, sus contactos y ajustes. Las copias no cuentan para el plan. Un mensaje que sigue en el buzón no ocupa espacio dos veces; el espacio de un mensaje eliminado se libera solo cuando desaparece la última copia que lo contiene.

En la sección **Correo** del dominio, **Copias del correo** muestra de cada buzón cuántas copias hay, la más reciente y la más antigua, y cuánto espacio ocupan. **Crear copia ahora** hace al momento una copia más de todos los buzones del dominio. Las tres más recientes hechas así se conservan junto a las de las noches. Un buzón copiado de esta manera se puede volver a copiar con el botón al cabo de una hora.

Cuando no se pudo copiar un buzón, su fila dice por qué, quién actúa y cuándo se intentará de nuevo; las copias anteriores se conservan. Con menos de 2 GB libres en el disco, o cuando al disco casi no le quedan números de archivo (inodos), no se hace ninguna copia, porque el correo se detendría: primero se eliminan las copias más antiguas y se conservan las tres más recientes de cada buzón. El disco se revisa cada hora. Si eso no basta, el administrador encuentra el botón **Eliminar todas las copias salvo la más reciente…** en **Copias del correo** mientras el disco esté casi lleno. Eliminar correo no libera por sí solo espacio mientras una copia lo siga conteniendo.

Cuando se elimina un buzón o un dominio, sus copias nocturnas se conservan 30 días, como su correo, en **Mantenimiento**, **Restos de eliminaciones**.

## Una copia remota del correo {#mail-remote}

En **Copias del correo**, pulse **Añadir una ubicación remota…**, marque **Enviar una copia del correo de este dominio a una ubicación remota**, elija la ubicación y cuántas copias conservar, y guarde. Las ubicaciones son las mismas que para [las copias de seguridad del sitio](guide:backups#remote). El administrador puede activarla para todos los dominios en **Copias del correo**, en el menú Servidor.

Una vez al día, después de la noche, se envía la copia nocturna más reciente de cada buzón, un buzón tras otro. La primera vez se envía todo; después, solo lo nuevo. **Enviar ahora** lo hace al momento.

:::warning
Las copias se cifran con la frase de contraseña de la ubicación antes de salir de este servidor. Sin ella nadie puede abrirlas, y nosotros tampoco. Pulse **Mostrar la frase de contraseña…** antes de la primera copia y anótela fuera de este servidor.
:::

- **Qué hace el trabajo.** El programa `restic`, de los paquetes propios del sistema. Se instala cuando se activa por primera vez la copia remota y necesita Debian 13, Ubuntu 26.04 o posterior. Si se quita, solo se detiene la copia remota, hasta que el administrador pulse **Instalar de nuevo**.
- **Qué se conserva.** Las copias diarias y semanales que usted establezca. Una copia antigua se elimina solo después de que haya llegado una más reciente y se haya comprobado que las copias están en buen estado. Una vez por semana se vuelve a leer una parte de las copias como comprobación. Cuando el administrador también envía este correo a la misma ubicación, cuenta el número mayor de cada tipo.
- **Una programación que ya existía** no empieza a enviar correo por sí sola: **Copias del correo** lo pregunta una vez e indica el tamaño.
- **Cuando algo va mal.** La fila del buzón indica el motivo y el siguiente paso. Cuando se cortó la conexión durante un envío, se comprueban las copias que hay allí antes de volver a dar el buzón por actualizado. Un buzón sin una copia nueva allí desde hace dos días aparece también en **Problemas actuales**.
- **Un almacén que desapareció o está dañado.** CelikPanel nunca inicia uno nuevo por sí solo: vuelva a ponerlo en su lugar o pulse **Iniciar un almacén nuevo…**. Cuando solo está vacío su archivo de ajustes, lo que ocurre si la ubicación se queda sin corriente mientras escribe, el botón es **Eliminar allí y empezar de nuevo…**: ese almacén se elimina tras su confirmación y el buzón se envía una vez más.
- **Un servidor clonado.** Una copia de este servidor envía al mismo almacén que este. CelikPanel ve allí copias que este servidor no envió, no elimina ninguna copia antigua y lo indica, mientras los envíos continúan. El administrador pulsa entonces **Este servidor continúa allí…** cuando el otro ya no envía, o **Iniciar un almacén nuevo…** cuando ambos continúan. El mismo aviso puede aparecer después de devolver el servidor a un estado anterior.
- **Copias que se quedan allí.** Cuando se elimina un buzón, o su correo va a otra ubicación, sus copias permanecen hasta que usted pulse **Eliminar allí…**. Cuando otra de las ubicaciones añadidas lleva al mismo almacenamiento, u otro servidor envió algunas de ellas, el botón es **Quitar de la lista…**: solo desaparece la línea, y allí no se elimina nada.

## Recuperar correo {#bring-back}

En la sección **Correo** del dominio, **Copias del correo**, pulse **Recuperar correo…**.

1. Elija el buzón, o todos los buzones del dominio, y una copia de un día en el que el mensaje aún estuviera allí. Cuando hay también una copia remota, elija en **Dónde están las copias** si procede de este servidor o de la ubicación remota.
2. Pulse **Mostrar lo que falta**. La página compara la copia con el buzón y enumera, carpeta por carpeta, los mensajes que están en la copia y ya no están en el buzón, con remitente, asunto y fecha. El texto de los mensajes no se muestra, y cada consulta se anota en el registro de actividad.
3. Marque mensajes, carpetas enteras o todo, y pulse **Reponer**.

Un mensaje vuelve a la carpeta en la que estaba, con su fecha y sus marcas; una carpeta eliminada se crea de nuevo. No se cambia, sustituye ni elimina nada de lo que hay en el buzón, y un mensaje que ya está allí no se trae por segunda vez, así que pulsar dos veces no añade nada dos veces. De una ubicación remota solo se trae lo que falta en el buzón, y solo mientras queden libres unos 3 GB del disco. Un mensaje cuenta como presente cuando está en cualquier carpeta del buzón, también en la **Papelera**: mire primero allí si no aparece en la lista.

Puede salir de la página mientras se recupera el correo, o detenerlo; lo que ya volvió se conserva. Los mensajes deben caber en el límite de tamaño del buzón, con una pequeña parte reservada para el correo nuevo, y en el disco deben quedar libres 2 GB. Un programa de correo los muestra la próxima vez que lee el buzón.

Quien puede gestionar el correo del dominio y sus copias de seguridad puede recuperar correo; un miembro del equipo necesita el permiso para gestionar ambas cosas. El servidor necesita Dovecot 2.4 (Debian 13, Ubuntu 26.04 o posterior). En un sistema más antiguo, las copias nocturnas se siguen haciendo, y el administrador extrae los mensajes de una copia con [comandos](guide:without-panel#mail-copies).

Cómo extrae el administrador del servidor un mensaje de una copia sin el panel se explica en [Gestionar el servidor sin CelikPanel](guide:without-panel#mail-copies).
