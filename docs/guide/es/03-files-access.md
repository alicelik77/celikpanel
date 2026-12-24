---
id: files-access
title: Archivos: administrador de archivos, FTP, SFTP y SSH
roles: [admin, reseller, customer]
topics: [domain.files#file-manager, domain.files.access#ftp-sftp]
keywords: [ftp, sftp, ssh, filezilla, subir, descargar, public_html, clave, línea de comandos, terminal]
---

Hay tres maneras de llegar a los archivos de su sitio: el administrador de archivos del panel, un programa como FileZilla por FTP o SFTP, y una línea de comandos por SSH. Las tres ven solo la carpeta de su propio sitio; el resto del servidor permanece cerrado.

## Dónde se encuentran {#where}

Abra **Dominios**, elija el dominio y abra su sección **Archivos**. Tiene dos partes:

- **Administrador de archivos** trabaja con los archivos en el navegador.
- **FTP, SFTP y SSH** activa el acceso desde el exterior y muestra cómo conectarse.

Los archivos de su sitio web están en la carpeta `public_html`. Un miembro del equipo (usuario) ve el administrador de archivos si el cliente le dio acceso, pero nunca **FTP, SFTP y SSH**.

## El administrador de archivos {#file-manager}

El **Administrador de archivos** muestra las carpetas y los archivos del sitio. Con él puede:

- abrir una carpeta y volver atrás con **Subir un nivel**;
- **Subir** archivos desde su equipo (de uno en uno, hasta 10 MB; los más grandes, por SFTP);
- crear una **Nueva carpeta** o un **Nuevo archivo**;
- **Editar** un archivo de texto de hasta 1 MB, como un archivo de configuración, y guardarlo;
- **Descargar** o **Eliminar** un archivo.

Las imágenes, los archivos comprimidos y otros archivos binarios se pueden subir y descargar, pero no editar en el panel. Para muchos archivos a la vez, FTP o SFTP es más rápido.

:::warning
Un archivo eliminado no se recupera. Antes de cambiar o eliminar algo importante, descargue una copia o haga una copia de seguridad en la sección **Copias de seguridad** de la página del dominio.
:::

## FTP y SFTP {#ftp-sftp}

Al principio de **FTP, SFTP y SSH**, el bloque **Datos de conexión** muestra todo lo que necesita un programa, incluso mientras el acceso sigue cerrado: si el acceso está abierto, el nombre de usuario, si hay una contraseña establecida (nunca la contraseña misma), el servidor y el puerto de SFTP, el servidor y el puerto de FTP y la carpeta inicial. Cada valor tiene su propio botón **Copiar**. Si FTP no está instalado en el servidor, la línea de FTP lo indica; en ese caso, use SFTP.

Para abrir el acceso, en el formulario que hay debajo del bloque:

1. Active **Acceso a archivos (FTP y SFTP)**.
2. En **Contraseña de**, seguido de su nombre de usuario, elija una contraseña de 8 a 128 caracteres, o añada una clave SSH (consulte [Claves SSH](#keys)).
3. Pulse **Revisar el cambio**. El panel enumera en frases sencillas lo que cambiará en el servidor.
4. Pulse **Aplicar el cambio**. Después conéctese con los datos que aparecen al principio de esta parte.

La carpeta propia de su sitio lleva el nombre de su dominio, por ejemplo `/magaza.celikpanel.net`: los archivos que muestra el servidor web están dentro, en `public_html`, y los de un programa, en `app/bin`. SFTP la abre por sí solo. FTP, y también SFTP en un sitio con línea de comandos, abren la carpeta superior `/`, donde aparece la carpeta de su sitio (con la línea de comandos, la carpeta inicial que se muestra es `/`): ábrala allí o guárdela en su programa como carpeta remota predeterminada. El cuadro **Conectarse con FileZilla**, más abajo, muestra los mismos valores paso a paso. FTP va siempre cifrado (FTP sobre TLS); no se ofrece FTP sin cifrar. SFTP usa el mismo nombre de usuario y la misma contraseña.

CelikPanel no guarda su contraseña y no puede volver a mostrarla. Si la olvida, establezca una nueva en el mismo lugar.

:::note
La primera vez que se conecte por FTP, es posible que FileZilla le pregunte si confía en el certificado del servidor. Confíe en él solo si la huella SHA-256 es la que se muestra en **FTP, SFTP y SSH**.
:::

## Claves SSH {#keys}

Una clave es más segura que una contraseña. En **Claves SSH**, pegue una clave pública, es decir, el contenido de su archivo `.pub`, por ejemplo:

```
ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAA… you@laptop
```

No pegue nunca la clave privada, el archivo sin `.pub`. Algunos servidores solo aceptan claves para SFTP y SSH; **FTP, SFTP y SSH** le avisa cuando es así, y en ese caso FTP sigue usando la contraseña.

## La línea de comandos (SSH) {#ssh}

**Línea de comandos (SSH)** abre un terminal limitado a la carpeta de su sitio, solo con herramientas básicas de archivos. Actívela solo si la necesita, igual que el acceso a archivos: márquela y pulse **Revisar el cambio** y **Aplicar el cambio**. Conéctese con el mismo nombre de usuario y su contraseña o clave:

```
ssh -p 22 user@magaza.celikpanel.net
```

Use el servidor, el puerto y el nombre de usuario que muestra **FTP, SFTP y SSH**; pueden ser distintos de los de este ejemplo. Si **Línea de comandos (SSH)** no forma parte del plan de su suscripción, la página lo indica. El acceso a archivos no se ve afectado, y su proveedor puede añadirla.

## Cuando SSH todavía no se puede activar {#ssh-tools}

La línea de comandos toma sus herramientas del servidor. Si faltan algunas en el servidor, **FTP, SFTP y SSH** indica cuáles, y la opción de SSH permanece oculta hasta que estén. Mientras tanto, FTP y SFTP siguen funcionando.

- **Clientes:** las herramientas tiene que instalarlas el administrador del servidor. Pídaselo a su proveedor; la opción aparece allí cuando están instaladas.
- **El administrador** ve las herramientas que faltan, con el nombre oficial de sus paquetes, y un botón **Instalar las herramientas**. La opción aparece en cuanto están instaladas.

Una cuenta que ya tenía la línea de comandos la conserva mientras tanto, sin las herramientas que faltan.

## Mensajes habituales {#messages}

| La página dice | Qué hacer |
|---|---|
| El acceso a archivos no forma parte del plan de esta suscripción | Use el administrador de archivos o pida a su proveedor que añada el acceso a archivos. |
| Esta suscripción no está activa | Por ahora, el acceso solo se puede cerrar. Su proveedor renueva la suscripción. |
| Este servidor solo acepta claves SSH | Añada una clave en **Claves SSH**. FTP sigue usando su contraseña. |
| FTP no está instalado en este servidor | Use SFTP; funciona con el mismo nombre de usuario y la misma contraseña. |
| Este dominio no tiene archivos de un sitio web | Primero dé al dominio un sitio web en su sección **Sitio**. |

Cualquier otro mensaje léalo como explica [Entender un estado y obtener ayuda](guide:reading-states#problem): dice quién tiene que actuar y qué hacer a continuación.
