---
id: components
title: Componentes: instalar y ofrecer software
roles: [admin]
topics: [components]
keywords: [instalar, desinstalar, php, node.js, versiones, conjunto, repositorio, nginx, mariadb, postgresql]
---

**Componentes** muestra los servicios del servidor, los entornos de ejecución como PHP y Node.js, y herramientas como CelikDBManager, la herramienta de bases de datos del panel. El software procede de los paquetes propios del sistema operativo; CelikDBManager viene con el propio CelikPanel, y para él no se descarga nada.

## Una sola lista {#views}

Todos los componentes que ofrece el servidor aparecen en su categoría, con los instalados en primer lugar. Una fila instalada muestra su estado, con **Iniciar**, **Detener**, **Reiniciar**, **Reparar e iniciar** y **Gestionar**. Una fila que dice **No instalado** tiene **Instalar** o explica en una línea por qué no se puede instalar aquí, por ejemplo **Incompatible con Nginx** junto a Apache. Los programas de correo, como Postfix y Dovecot, se instalan con una configuración de correo al principio de la categoría de correo: su fila dice **Instalar con el correo**. Los motores DNS se eligen en la página de DNS.

En la primera visita, todas las categorías están abiertas. **Contraer todo**, **Expandir todo** o el encabezado de una categoría pliegan y despliegan las categorías; este navegador recuerda lo que usted plegó. El buscador encuentra cualquier componente. **Analizar de nuevo** vuelve a leer el servidor, por ejemplo después de que usted haya instalado algo por su cuenta.

Cuando otra página dice que falta un componente, como Fail2ban, ClamAV, vsftpd, Python, Node.js o WireGuard, su enlace **Instalar** abre aquí la ventana de instalación de ese componente. Nada empieza hasta que usted lo confirma.

## Instalar y desinstalar {#install}

**Instalar** muestra en **Requisitos** lo que necesita el componente antes de que cambie nada: cada requisito está **Instalado**, se instala antes junto con él, o falta, con el motivo y el lugar donde se resuelve (los programas de correo, por ejemplo, vienen con una configuración de correo). Las partes que faltan y se pueden instalar aquí, como Nginx y PHP-FPM para Roundcube, se instalan primero en la misma operación; si un paso falla, lo que ya se instaló antes se conserva. Para Roundcube se elige aquí la versión instalada de PHP con la que funciona. Una vez instalado, el panel asigna por sí solo una dirección al correo web: el nombre del servidor de correo guardado en el panel o, si no lo hay, `webmail.` y un dominio que el panel sabe que es suyo. La página de Roundcube dice a qué espera (el DNS, el certificado o algo que debe hacer usted, con el registro que hay que añadir) y mantiene **Cambiar dirección…** y **Quitar dirección…**; cuando espera por usted, ofrece también **Dejar el correo web sin dirección**. A una dirección que usted quite, o a un correo web que deje sin ella, no se le vuelve a asignar otra por sí solo. phpMyAdmin y phpPgAdmin ya no se instalan de nuevo: su fila dice que CelikDBManager los sustituye. Donde uno de ellos sigue instalado, funciona y se gestiona y se quita aquí como antes. Los nombres de los paquetes no se enumeran; la ventana solo le pide que confirme un cambio de repositorio, que indica por su nombre (por ejemplo, PostgreSQL (PGDG)).

**Desinstalar** plantea una sola pregunta: ¿qué necesita este componente? La ventana responde en tres grupos:

- **Antes se debe trasladar o quitar**: sitios, bases de datos, buzones, aplicaciones, certificados, dispositivos VPN, archivos en cuarentena, el cortafuegos del panel u otro componente que a su vez está en uso. Cada elemento tiene un enlace al lugar donde se traslada o se quita. La desinstalación se rechaza hasta que la lista esté vacía.
- **Se quitará junto con él**: componentes pequeños que nada más usa y que no pueden funcionar sin él, como phpPgAdmin con PostgreSQL. Están marcados; el servidor los quita primero y después el componente, en una sola operación que continúa aunque usted cierre la página. Si los desmarca, el componente no se puede desinstalar.
- **Qué se detiene**: por ejemplo, el correo web cuando se quita Roundcube. El correo sigue funcionando.

Los planes y las cuentas que ofrecían el componente o la versión que se quitó pierden esa entrada. Al quitar un motor de base de datos, sus datos se conservan.

Los **Conjuntos preparados** instalan varios componentes seguidos, como **Correo básico** o **Nginx + PHP-FPM**. Un conjunto del que aún no hay nada instalado dice **Instalar**; si una parte ya está, indica lo que añade después de **Añadir**. **MariaDB + CelikDBManager** y **PostgreSQL + CelikDBManager** instalan el motor de base de datos y después activan CelikDBManager, que escucha en el puerto 1925. Si un paso falla, **Continuar** instala solo lo que todavía falta; no se quita nada.

## Versiones {#versions}

PHP y Node.js mantienen varias versiones a la vez; cada sitio elige la suya. Use **Versiones**, en la fila, para **Instalar versión** o **Quitar versión**. Si herramientas como phpMyAdmin funcionan con una versión, el panel ofrece pasarlas antes a otra.

Para las versiones de PHP o PostgreSQL que el sistema no trae, se puede añadir el repositorio del fabricante solo para ese componente, con **Activar con su limitación y sus actualizaciones**. Desactivarlo después no quita nada.

## Ofrecer software {#offering}

Instalar algo no se lo da a nadie. Un cliente puede usar una versión o un programa solo cuando usted lo ofrece y su plan lo incluye:

- **Ofrecidas a los clientes**, en las páginas de PHP y Node.js: marque cada versión. Ocultar una no cambia ningún sitio en funcionamiento.
- **Usuarios**, pestaña **Ofrecidas**: todos los permisos, programas y aplicaciones. Consulte [Planes y permisos](guide:plans-rights#offered).

Todavía no hay un conjunto aparte de herramientas para desarrolladores; los desarrolladores usan las versiones de PHP y Node.js, y SSH cuando su plan lo incluye.

## Buscar dentro de los mensajes {#mail-search}

Con **Buscar dentro de los mensajes** activado, el servidor de correo mantiene un índice del texto de todos los mensajes, de modo que una búsqueda en un buzón grande responde al momento en cualquier programa de correo y en el correo web. Un servidor nuevo lo recibe con su configuración de correo. En un servidor que ya tenía correo, abra la página del servidor de correo desde **Componentes** y pulse **Activar** en **Buscar dentro de los mensajes**. Una actualización nunca lo activa por sí sola.

La activación tiene dos partes: primero se crea el índice y después se pone en uso. El panel escribe primero los ajustes de búsqueda del servidor de correo en su forma desactivada y después instala el paquete del índice, si falta. La instalación del paquete puede reiniciar el servidor de correo: los programas de correo se desconectan un momento y se vuelven a conectar por sí solos. Después, el correo que ya está en los buzones se indexa en segundo plano, un buzón cada vez, con la prioridad más baja; la sección muestra por dónde va, por ejemplo `Being prepared: 12 / 40 mailboxes`. Mientras tanto, las búsquedas funcionan como antes: leen los mensajes. Cuando todos los buzones están listos, el panel activa los ajustes, que el servidor de correo comprueba y recarga; si el servidor de correo los rechaza, quedan desactivados, el correo funciona como antes y la sección dice por qué. **Detener** deja la preparación en espera y **Continuar** la reanuda desde ese punto, también después de un reinicio.

Cuando está activado:

- El correo que se guarda a través del servidor de correo (por ejemplo, en Enviados) se indexa al momento. El correo que entrega el servidor de correo se indexa en su primera búsqueda, y todos los buzones se revisan de nuevo una vez al día y después de cada copia desde otro servidor.
- Si una búsqueda tiene que esperar más de dos minutos por el índice de un buzón (por ejemplo, justo después de una copia grande), el programa de correo recibe la respuesta de que lo intente de nuevo en breve (“try again shortly”) mientras continúa la indexación; al repetirla un poco más tarde, funciona.
- Se encuentran las palabras completas y sus comienzos, y también otras formas de una palabra (en inglés de forma predeterminada, y en turco cuando el sistema tiene los datos de ese idioma: payment encuentra también payments). Un fragmento del interior de una palabra, como una parte de un número de pedido, no se encuentra.
- Se indexan los primeros 512 KB del texto de un mensaje (más o menos la extensión de un libro largo); el resto de un mensaje más largo no se indexa, pero sí los demás mensajes del buzón. Los adjuntos no se leen.
- Un buzón que no se pudo indexar se cuenta en la sección y se intenta de nuevo en la siguiente revisión diaria.

Tamaños y disco:

- El índice suele ocupar alrededor de una quinta parte del tamaño del texto del correo (medido: 125 MB de correo corriente, 28 MB de índice). Un correo hecho de palabras al azar, sin palabras repetidas, puede ocupar varias veces su propio tamaño (medido: 150 mensajes aleatorios de 2 MB, 336 MB de índice).
- El índice no se cuenta en el límite de tamaño de un buzón.
- La indexación se detiene cuando al disco que guarda el correo le quedan 2 GB. Si la búsqueda está activada y el disco se llena hasta ese punto, el panel la desactiva en menos de un minuto y conserva los archivos del índice; el correo en sí no se ve afectado (los mensajes llegan y se leen como antes; las búsquedas leen los mensajes). Libere espacio en ese disco y pulse **Continuar**: el panel revisa de nuevo todos los buzones y la activa. Nunca se vuelve a activar por sí sola, y **Activar** y **Continuar** se rechazan mientras el disco tenga 2 GB libres o menos.

Desactivación y rechazos:

- **Desactivar** pregunta primero. Después, las búsquedas vuelven a leer los mensajes, los archivos del índice de todos los buzones se eliminan y no se toca ningún mensaje. El paquete sigue instalado.
- Cuando el sistema no ofrece ningún paquete para el índice (en Ubuntu está en la sección “universe” de las fuentes de paquetes), o lo ofrece en una versión distinta de la del servidor de correo, se indica así y no se cambia nada; active esa sección de las fuentes, o instale antes las actualizaciones pendientes del servidor, y pulse de nuevo **Activar**.

## Cuando algo va mal {#problems}

Un servicio detenido se ve en su fila y en **Requiere atención**, en Inicio. **Reparar e iniciar** intenta repararlo e iniciarlo. Una instalación o un cambio que falló dice qué se intentó y qué hay ahora en su lugar.
