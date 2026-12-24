---
id: backups
title: Copias de seguridad, copias remotas y tareas programadas
roles: [admin, reseller, customer]
topics: [domain.backups#backups, domain.advanced#cron-logs]
keywords: [copia de seguridad, restaurar, remota, s3, sftp, backblaze, wasabi, gpg, frase de contraseña, cron, tarea programada, registros]
---

Las copias de seguridad de un dominio están en su sección **Copias de seguridad**. **Tareas programadas** y **Registros** están en su sección **Avanzado**, y el análisis de software malicioso está en **Seguridad** (consulte [Análisis de software malicioso](guide:apps-wordpress#malware)).

## Hacer una copia de seguridad {#backups}

En **Crear una copia de seguridad nueva**, elija:

- **Copia de archivos**: solo los archivos del sitio web;
- **Copia de base de datos**: una base de datos vinculada al dominio;
- **Copia completa**: los archivos y todas las bases de datos vinculadas.

Después pulse **Crear copia de seguridad**. **Copias de seguridad existentes** las muestra con **Restaurar**, **Descargar** y **Eliminar**. Se guardan en una zona protegida de este servidor y no cuentan para su límite de disco.

El correo no está en estas copias de seguridad: cada buzón tiene sus propias copias nocturnas; consulte [Copias nocturnas del correo](guide:mail-backups#nightly).

**Copias de seguridad automáticas** hace las copias por sí solo: elija la **Frecuencia** (**Diaria** o **Semanal**), **Qué incluir en la copia** y **Copias que se conservan**, y después pulse **Activar**. Las copias más antiguas que superen ese número se eliminan.

## Restaurar {#restore}

Pulse **Restaurar** junto a una copia de seguridad y confirme. Los archivos y datos actuales se sustituyen. Antes, CelikPanel guarda una copia de seguridad previa del estado actual, que aparece en la lista; si el resultado no es el que quería, restaure esa. Una restauración que no cabe en su límite de disco se rechaza antes de sustituir nada.

## Copias remotas {#remote}

Una copia de seguridad guardada en este servidor no sobrevive a la pérdida del servidor. Un destino remoto es un almacenamiento que usted controla en otro lugar: almacenamiento compatible con S3 (AWS, Backblaze B2, Wasabi, MinIO, Cloudflare R2) o un servidor SFTP.

**Añadir un destino.** Los clientes y los revendedores lo hacen en **Mi cuenta**, **Destinos de copias remotas**, si su plan lo incluye; el administrador, en **Ajustes**, donde además puede ofrecer un destino a todas las cuentas.

1. Pulse **Añadir un destino**, póngale un **Nombre** y elija el **Tipo**.
2. Introduzca la dirección y las credenciales del almacenamiento.
3. Elija una **Frase de contraseña** de al menos 12 caracteres o **Generar una frase de contraseña fuerte**. Cada copia se cifra con ella antes de salir del servidor.
4. Marque que la ha anotado y guarde. El panel prueba primero la conexión escribiendo, leyendo y eliminando un archivo pequeño. En SFTP, confirme la huella de la clave del servidor solo si coincide con la de ese servidor.

:::warning
Guarde la frase de contraseña en un lugar seguro, lejos de este servidor. Sin ella, nadie puede abrir estas copias de seguridad, y CelikPanel no puede devolvérsela si se pierde el servidor. No se puede cambiar después; para usar una nueva, añada un destino nuevo.
:::

**Usarlo.** En **Copias de seguridad**, la sección **Copias remotas** muestra los destinos que puede usar este sitio:

- **Enviar también a…**, junto a una copia de seguridad, envía esa copia. La copia local se conserva.
- **Añadir una programación** envía una copia de seguridad nueva cada día o cada semana y conserva las copias diarias y semanales que usted establezca. Solo quita sus propias copias antiguas.
- **Mostrar las copias de seguridad en el destino** enumera lo que hay guardado allí; **Restaurar** trae una de vuelta a este sitio.

Al quitar un destino se deja de enviar a él; lo que hay guardado allí permanece.

## Abrir una copia remota sin el panel {#gpg}

Una copia remota es un archivo cifrado estándar (`.cpbak.gpg`), acompañado de una descripción `.json` sin cifrar. En cualquier equipo con `gpg` y `tar`:

```
gpg --output site.cpbak --decrypt backup.cpbak.gpg
mkdir restore && tar -xzf site.cpbak -C restore
```

`gpg` pide la frase de contraseña. Los archivos del sitio quedan entonces en `restore/payload/files.tar.gz`, y el volcado de cada base de datos, en `restore/payload/databases/`.

Una copia remota del correo se abre [con otros comandos](guide:without-panel#mail-remote-copies).

## Tareas programadas y registros {#cron-logs}

**Tareas programadas** ejecuta un comando a horas fijas, con la cuenta propia del sitio. Pulse **Añadir tarea**, escriba la **Programación** en los cinco campos habituales (minuto, hora, día del mes, mes, día de la semana) y el **Comando**, y guarde.

**Registros** muestra el **Registro de accesos**, el **Registro de errores** y el **Registro de errores de PHP** del sitio, con un filtro y una opción de descarga.
