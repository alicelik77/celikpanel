---
id: databases
title: Bases de datos
roles: [admin, reseller, customer]
topics: [domain.databases#domain-databases, databases#databases-page]
keywords: [base de datos, mysql, mariadb, postgresql, usuario, contraseña, phpmyadmin, phppgadmin, privilegios, permisos]
---

Un sitio web como WordPress guarda su contenido en una base de datos. CelikPanel crea en el servidor bases de datos de MariaDB (MySQL) y PostgreSQL, con un usuario para cada una. Un servidor MySQL local que funcione en lugar de MariaDB no se gestiona: CelikPanel no cambia sus cuentas de base de datos; de eso se encarga el administrador en el propio servidor.

## En la sección Bases de datos del dominio {#domain-databases}

Lo más rápido es hacerlo desde el propio dominio. Abra el dominio, después su sección **Bases de datos**, y pulse **Crear base de datos**:

1. Escriba un **Nombre de la base de datos**. El panel le antepone el dominio: para `magaza.celikpanel.net` y `shop`, el nombre completo es `magaza_celikpanel_net_shop`.
2. Elija el **Motor de base de datos**.
3. Elija una **Contraseña**.
4. Pulse **Crear base de datos**.

Se crea un usuario con el mismo nombre y `_user` al final, aquí `magaza_celikpanel_net_shop_user`, con acceso completo. Su aplicación se conecta a `localhost` con ese nombre, usuario y contraseña.

## La página Bases de datos {#databases-page}

**Bases de datos**, en el menú, muestra todas las bases de datos que usted puede ver: un administrador ve todas las del servidor con su **Propietario**; un revendedor, las de sus clientes; un cliente, las suyas, agrupadas por dominio. Aquí nunca se muestran las contraseñas ni el contenido de una base de datos.

- **Abrir** abre la base de datos en CelikDBManager, en una ventana nueva y con la sesión iniciada como el usuario de la base de datos. Cuando la herramienta no puede abrirla (está desactivada, la contraseña del usuario no se guarda en el panel o el navegador bloqueó la ventana), Abrir le lleva al dominio de la base de datos, a su sección **Bases de datos**, que dice por qué y qué hacer.
- El nombre de la base de datos le lleva a su dominio, a la sección **Bases de datos**, con sus datos de conexión y sus usuarios.
- **Más › Nueva contraseña…** da una contraseña nueva a uno de los usuarios de la base de datos. Los programas que usan la anterior dejan de conectarse hasta que reciben la nueva; una aplicación instalada por CelikPanel la recibe automáticamente.
- **Más › Eliminar…** elimina la base de datos y todos sus datos después de que usted escriba su nombre. Sus usuarios no se eliminan; si elimina la base de datos en la sección **Bases de datos** de su dominio, se quita también el usuario que se creó con ella.
- **Añadir base de datos** pregunta **¿Para qué dominio?** y abre la sección **Bases de datos** de ese dominio con su formulario.

Lo que pertenece al servidor no está en esta página. Un administrador activa o desactiva las conexiones desde el exterior en **Seguridad**, en **Abierto al exterior**, y encuentra la cuenta con la que CelikPanel se conecta a MariaDB o PostgreSQL en la página de ese servicio, en **Componentes**.

## phpMyAdmin y phpPgAdmin, donde sigan instalados {#web-tools}

phpMyAdmin y phpPgAdmin ya no se instalan de nuevo: los sustituye CelikDBManager, que viene con CelikPanel. En un servidor donde uno de ellos sigue instalado, funciona como antes: **Herramientas web de bases de datos**, en la sección **Bases de datos** del dominio, tiene **Abrir phpMyAdmin** (MariaDB) o **Abrir phpPgAdmin** (PostgreSQL). La herramienta se abre en su propia ventana, en la dirección del panel pero en su propio puerto (1924): el botón crea un pase de un solo uso que vale durante un minuto y funciona solo en este navegador, con la sesión del panel iniciada. Mientras la herramienta está abierta, se vuelven a comprobar en cada solicitud su sesión del panel, la licencia, una posible suspensión y su rol; cuando termina su sesión del panel, la herramienta también se cierra. Usar una herramienta cuenta como usar el panel: un clic, una tecla o un desplazamiento en la ventana de la herramienta mantiene su sesión del panel, como máximo una vez por minuto. Una página de la herramienta que se actualiza o comprueba algo por sí sola no la mantiene, así que una ventana que se quede abierta termina con el tiempo de inactividad fijado en el panel. En un navegador antiguo o poco común que no envíe las cabeceras que indican de dónde viene una solicitud (fetch metadata), la sesión se cierra al cumplirse el tiempo de inactividad aunque usted esté trabajando en una herramienta. La ventana de la herramienta solo funciona desde la dirección de red desde la que se abrió. Inicie sesión con el usuario de la base de datos y su contraseña. phpMyAdmin muestra solo las bases de datos de ese usuario; phpPgAdmin muestra el nombre de todas las bases de datos del servidor y abre solo aquellas a las que el usuario puede conectarse.

Si el navegador bloquea la ventana nueva, debajo del botón aparece un enlace válido durante un minuto. Importe los archivos grandes con el botón **Importar** de la base de datos, en el panel: las herramientas solo admiten archivos más pequeños, y la página de importación de phpMyAdmin indica su límite. El cuadro comprueba por sí solo si el puerto 1924 responde desde este navegador. Si no responde, o bien lo cierra un cortafuegos situado delante del servidor (el propietario del servidor permite allí la entrada a TCP 1924), o bien este navegador todavía no ha aceptado el certificado del panel para ese puerto (abra una vez la dirección que enlaza el cuadro y acéptelo).

La página **Bases de datos** del administrador nombra la herramienta que sigue instalada y lleva a su entrada en **Componentes**, donde se quita cuando ya nadie la usa. Si el cuadro dice que el puerto 1924 no está libre (lo usa el propio panel, un sitio de Node.js u otro programa), allí y en **Problemas actuales** se indica qué hacer.

## Contraseñas {#passwords}

CelikPanel guarda cifradas las contraseñas de las bases de datos y no las vuelve a mostrar nunca. Si perdió una, dé al usuario una contraseña nueva y póngala en el archivo de configuración de su aplicación. Cuando se alcanza el número de bases de datos de su plan o se llena el disco, se rechazan las bases de datos nuevas; consulte [Límites y suspensión](guide:limits#disk).

:::warning
Al eliminar una base de datos se eliminan todos sus datos. Haga primero una copia de seguridad en la sección **Copias de seguridad** del dominio.
:::

## Un usuario que es propietario de tablas {#user-owns-objects}

En PostgreSQL, es posible que se rechace quitar un usuario que usted añadió a una base de datos: el usuario es propietario de tablas u otros objetos de esa base de datos, así que no se quitó y no se cambió nada. Esto ocurre en bases de datos que pertenecen a la propia cuenta de base de datos de CelikPanel, que nunca se apropia de lo que creó un usuario.

El administrador del servidor cede primero esos objetos al usuario propio de la base de datos, el que se creó con ella (para `example_com_shop`, `example_com_shop_user`), con un solo comando en el servidor, y después vuelve a quitar el usuario desde el panel. Para el usuario `example_com_shop_reader`:

```
sudo -u postgres psql -d example_com_shop -c 'REASSIGN OWNED BY "example_com_shop_reader" TO "example_com_shop_user";'
```

Un cliente o un revendedor se lo pide al administrador del servidor.
