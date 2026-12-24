---
id: without-panel
title: Gestionar el servidor sin CelikPanel
roles: [admin]
topics: []
keywords: [independencia, nativo, systemd, nginx, postfix, bind, powerdns, clamav, virus, clamd, cron, certbot, licencia, fuera del panel, copia del correo, doveadm import, restic, unlock, desbloquear]
---

CelikPanel gestiona el servidor por usted; no es el propietario de sus servicios. Son los servicios corrientes del sistema operativo, con sus archivos de configuración habituales, y usted puede ocuparse de ellos con las herramientas estándar.

## Qué sigue funcionando {#keeps-running}

Cuando el panel está detenido, no se puede acceder a él o espera su licencia, sigue funcionando lo siguiente:

- los sitios web (nginx, PHP-FPM) y las aplicaciones Node.js;
- el correo (Postfix, Dovecot) y el correo web;
- el DNS (BIND o PowerDNS), incluida la copia a un servidor DNS secundario;
- las bases de datos (MariaDB, PostgreSQL);
- las tareas programadas, que son archivos crontab corrientes del usuario del sistema de cada sitio;
- la renovación de los certificados de los sitios, mediante el temporizador de certbot del propio sistema.

## Qué depende todavía del panel {#needs-panel}

- la renovación de los certificados propios del panel y del servidor de correo, y de los certificados de sitios de versiones anteriores hasta que se vuelvan a emitir;
- el restablecimiento de las reglas del cortafuegos al arrancar;
- las copias de seguridad programadas de los sitios, las copias nocturnas del correo y el envío de unas y otras a una ubicación remota.

Todavía no se admite quitar CelikPanel de un servidor. No elimine sus archivos a mano.

## Cambios que hace usted mismo {#own-changes}

CelikPanel detecta las modificaciones que usted hace y no las sobrescribe sin avisar:

- El archivo de configuración de un sitio muestra **Editado fuera de CelikPanel** en su página **Archivo de configuración**: elija **Usar el texto de CelikPanel**, **Conservar el mío** o **Combinar a mano**.
- Si el archivo de un componente cambió después de que la página lo leyera, no se sobrescribe al guardar; recárguelo y decida.
- El DNS que se cambió en el servidor se conserva (consulte [DNS y servidores asociados](guide:dns-servers#outside)).
- Los ajustes de búsqueda del servidor de correo, `/etc/dovecot/conf.d/95-celikpanel-search.conf`, se conservan una vez que usted los edita; **Buscar dentro de los mensajes** lo indica entonces y no cambia nada. Mueva el archivo a otro lugar para que el panel lo escriba de nuevo.

El análisis del correo en busca de virus también continúa sin el panel: los servicios `celikpanel-virus-scan@smtp` y `celikpanel-virus-scan@local` consultan a ClamAV sobre cada mensaje. Para desactivarlo de forma definitiva, ejecute el comando de abajo; el correo se sigue entregando, sin analizar. El panel lo deja desactivado, también cuando vuelve a iniciarse o se actualiza, y lo indica en la página del servidor de correo; **Conectar**, en esa página, lo activa de nuevo.

```
sudo systemctl disable --now celikpanel-virus-scan@smtp celikpanel-virus-scan@local
```

Mientras se analiza el correo, solo root y el grupo `clamav` pueden acceder a ClamAV. El programa de un sitio web obtiene su acceso en su propia página: marque **Este programa puede hacer analizar los archivos subidos en busca de virus** (consulte [Analizar los archivos subidos en busca de virus](guide:domains-websites#program-scan)). No añada la cuenta de un sitio web al grupo `clamav`: quien está en él puede detener el antivirus o hacerle leer otros archivos.

Ese acceso es un servicio propio, `celikpanel-virus-door`, y funciona sin el panel. Solo deja pasar el análisis de un archivo enviado, y solo para las cuentas que figuran en `/etc/celikpanel-virus-door/list/accounts`, un nombre por línea; un cambio allí vale al momento. Solo root puede leer esa lista; el propio sistema rechaza cualquier otra cuenta. Un programa que se ejecuta fuera del panel obtiene el mismo acceso: añada el nombre de su cuenta en una línea propia y haga que el programa consulte en `/run/celikpanel-virus-door/scan.sock`. El panel solo cambia las líneas que terminan con su nombre y quita el servicio cuando desaparece el último nombre. Para ver cómo está, desactivarlo de forma permanente y volver a activarlo:

```
sudo systemctl status celikpanel-virus-door.path celikpanel-virus-door.service
sudo systemctl disable --now celikpanel-virus-door.path celikpanel-virus-door.service
sudo systemctl enable --now celikpanel-virus-door.path
```

El panel lo deja desactivado si usted lo desactivó, y lo indica en la página del programa.

La búsqueda dentro de los mensajes es un índice del propio servidor de correo y funciona sin el panel. Mientras está activada, para indexar un buzón o eliminar su índice a mano:

```
sudo doveadm index -u info@example.com '*'
sudo doveadm -o mail_plugins/fts=yes -o mail_plugins/fts_flatcurve=yes fts flatcurve remove -u info@example.com '*'
```

Para desactivarla a mano, ponga ambos complementos en `no`, ya sea en el archivo del panel `/etc/dovecot/conf.d/95-celikpanel-search.conf` (el panel conserva entonces el archivo que usted editó y lo indica) o en `/etc/dovecot/local.conf`; compruebe los ajustes y recargue:

```
mail_plugins {
  fts = no
  fts_flatcurve = no
}
```

```
sudo doveconf -n > /dev/null && sudo systemctl reload dovecot
```

Antes de quitar el paquete del índice (`dovecot-flatcurve`), mueva a otro lugar tanto el archivo del panel `95-celikpanel-search.conf` como el del propio paquete, `/etc/dovecot/conf.d/90-fts-flatcurve.conf`, que activa el índice por sí solo. El archivo 90 permanece en el disco incluso después de purgar el paquete, porque está registrado a nombre de otro paquete del servidor de correo (dovecot-ldap); si se queda, el servidor de correo hace referencia a un módulo que ya no existe y no arranca. Después compruebe y recargue:

```
sudo mv /etc/dovecot/conf.d/95-celikpanel-search.conf /etc/dovecot/conf.d/90-fts-flatcurve.conf /root/
sudo apt-get remove dovecot-flatcurve
sudo doveconf -n > /dev/null && sudo systemctl reload dovecot
```

El propio panel se ejecuta como dos servicios; reiniciarlos no detiene los servicios alojados:

```
sudo systemctl status celikpanel-panel celikpanel-agent
```

## Las copias nocturnas del correo {#mail-copies}

Las copias son carpetas corrientes situadas junto al correo y se pueden leer sin el panel: `/var/mail/vhosts/.celikpanel-mail-nights/d<domain>/m<mailbox>/<copy>/`. En cada copia, `mail` es el buzón tal como lo guarda el servidor de correo, `account.json` indica su dirección y sus ajustes, `night.json` dice cuándo se hizo y `webmail` contiene los contactos y los ajustes del correo web. Solo root puede abrirlas. Para encontrar las copias de un buzón:

```
sudo -i
cd /var/mail/vhosts
sudo grep -rl --include=account.json '"info@example.com"' .celikpanel-mail-nights
```

Un número mayor en el nombre de una copia indica una copia más reciente. Para recuperar sus mensajes en el buzón, en carpetas dentro de **Restored**, trabaje sobre una segunda copia, porque el servidor de correo escribe en lo que lee; necesita tanto espacio libre como ocupan los mensajes:

```
sudo cp -a .celikpanel-mail-nights/d12/m34/000021-20261222T023011Z-night/mail back
sudo chown -R vmail:vmail back
sudo doveadm import -u info@example.com maildir:/var/mail/vhosts/back Restored all
sudo rm -r back
```

`all` recupera todos los mensajes; `mailbox Sent` en su lugar recupera una sola carpeta. Sin el panel no se hacen copias nuevas ni se elimina ninguna. Junto a las copias solo queda una carpeta `.celikpanel-mail-back` cuando se interrumpió una recuperación de correo en el panel; contiene segundos nombres de mensajes y se puede eliminar.

Cuando los datos del panel se devolvieron a un estado anterior, un buzón nuevo puede recibir un número que tuvo otro buzón. En ese caso, el panel no copia nada de él e indica la carpeta de las copias del otro buzón. Mueva esa carpeta a otro lugar, y las copias del buzón nuevo empezarán por sí solas:

```
sudo mv /var/mail/vhosts/.celikpanel-mail-nights/d12/m34 /var/mail/vhosts/.celikpanel-mail-nights/kept-m34
```

## Las copias remotas del correo {#mail-remote-copies}

Las copias que hay en una [ubicación remota](guide:mail-backups#mail-remote) son almacenes corrientes del programa `restic`, uno por cada buzón. Se pueden abrir en cualquier equipo que tenga `restic` 0.14 o posterior (`sudo apt install restic`), el acceso a la ubicación y su frase de contraseña. Este servidor no hace falta.

El almacén de un buzón es la carpeta `SERVER/mail-NUMBER/DOMAIN-dNUMBER/box-NAME-mNUMBER`, dentro de la carpeta que usted indicó para la ubicación. Búsquela en la página web del proveedor o con `sftp`; un nombre que termina en `-2` es el segundo almacén del mismo buzón. En un servidor SFTP:

```
P='sftp:backup@storage.example.com:/backups/panel.example.com/mail-0a1b2c3d/example.com-d12/box-info-m34'
```

Cuando el servidor usa otro puerto, escriba en su lugar `sftp://backup@storage.example.com:2222//backups/…`, con dos barras antes de la carpeta. En un almacenamiento compatible con S3, con la dirección, el bucket y la carpeta de la ubicación:

```
read -r -p 'Access key ID: ' AWS_ACCESS_KEY_ID
read -r -s -p 'Secret: ' AWS_SECRET_ACCESS_KEY
export AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY
P='s3:https://s3.example.com/BUCKET/panel.example.com/mail-0a1b2c3d/example.com-d12/box-info-m34'
```

Después muestre la lista de copias y recupere la más reciente. `restic` pide la frase de contraseña:

```
restic -r "$P" snapshots
restic -r "$P" restore latest --target mail-back
```

Para una copia más antigua, escriba su ID de la lista en lugar de `latest`. En `mail-back` encontrará lo que contiene una copia nocturna: `mail` es el buzón tal como lo guarda el servidor de correo, con un archivo por mensaje, que también se abre como texto sin formato. Para poner los mensajes en un buzón de un servidor, en carpetas dentro de **Restored**:

```
sudo mv mail-back/mail /var/mail/vhosts/back
sudo chown -R vmail:vmail /var/mail/vhosts/back
sudo doveadm import -u info@example.com maildir:/var/mail/vhosts/back Restored all
sudo rm -r /var/mail/vhosts/back
```

Cuando se interrumpió `restic`, puede quedar su bloqueo, y el panel dice que otro programa ha bloqueado las copias. El panel solo quita sus propios bloqueos. Cuando nadie esté trabajando con las copias, quite usted el otro. `restic` quita un bloqueo cuya ejecución ya terminó en el mismo equipo, y cualquier bloqueo de más de media hora:

```
restic -r "$P" unlock
```

Cuando alguien puso a las copias otra frase de contraseña, el panel no puede abrirlas. Quien la conozca vuelve a ponerles la frase de contraseña de la ubicación; `restic` pide la actual y después dos veces la nueva:

```
restic -r "$P" key passwd
```
