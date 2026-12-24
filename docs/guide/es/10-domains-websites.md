---
id: domains-websites
title: Dominios y sitios web
roles: [admin, reseller, customer]
topics: [domains#domain-list, domain.overview#overview, domain.site#hosting, domain.programs#programs, domain.security#https]
keywords: [dominio, sitio web, reenvío, redirección, subdominio, versión de php, certificado, https, ssl, lets encrypt, servidores de nombres, estático, node.js, virus, clamd, subir archivos]
---

Todo lo que aloja depende de un dominio: el sitio web, su correo, sus bases de datos y su DNS. Este capítulo explica cómo añadir un dominio, su página, los ajustes del sitio y su certificado.

## La lista de dominios {#domain-list}

**Dominios**, en el menú, muestra sus dominios con su tipo, uso de disco, tráfico y estado. Elija un dominio, o **Gestionar**, para abrir su página. **Abrir sitio** abre el sitio web; **Eliminar** quita definitivamente el dominio con su sitio y su correo, una vez que usted escribe su nombre; la pregunta indica qué desaparece y qué se conserva. Sus bases de datos se quedan en el servidor de bases de datos, pero salen del panel, así que elimínelas antes si también deben desaparecer. Haga antes una copia de seguridad (consulte [Copias de seguridad](guide:backups#backups)).

## Añadir un dominio {#adding}

1. Pulse **Añadir dominio**.
2. Escriba el **Nombre de dominio** sin `www`, por ejemplo `magaza.celikpanel.net`. Un subdominio se añade de la misma manera: `blog.magaza.celikpanel.net`.
3. En **¿Para qué es este dominio?**, elija **Sitio web**; elija **Reenvío** si el dominio solo envía a sus visitantes a otra dirección, y después escriba la **URL de destino** y elija el **Tipo de redirección** (301 o 302); o elija **Solo DNS (sin sitio web)** si el sitio está alojado en otro lugar. Un dominio de reenvío se puede convertir más adelante en un sitio web en **Tipo de sitio**.
4. Deje marcado **Activar SSL (Let’s Encrypt)** si el dominio ya apunta a este servidor.
5. Pulse **Crear dominio**.

Si pidió un certificado, la ventana lo espera, como máximo alrededor de un minuto. Déjela abierta; nada se envía dos veces. Si no se pudo emitir el certificado, el sitio se crea igualmente y funciona sin HTTPS; solicítelo más tarde como se describe en [Certificados y HTTPS](#https).

## El resumen {#overview}

La página de un dominio tiene una fila de secciones: **Resumen**, **Sitio**, **Aplicaciones**, **Programas**, **Archivos**, **Correo**, **Bases de datos**, **Dominio y DNS**, **Seguridad**, **Copias de seguridad** y **Avanzado**. Solo ve las secciones que corresponden al dominio y a usted. Una sección con varias partes las enumera en **En esta página**. Una sección que su plan no incluye permanece en su lugar, atenuada y con un candado; indica quién puede añadirla.

La línea que hay debajo del nombre del dominio muestra su **Tipo**, **Versión de PHP**, **SSL**, **Uso de disco** y **Tráfico** de este mes.

**Conectar este dominio**, en **Resumen** y en **Dominio y DNS**, dice si el nombre apunta a este servidor. Mientras no lo haga, nada de lo alojado aquí responde por él. Ofrece dos vías; introduzca los valores en la empresa donde compró el dominio:

- La **Vía A** deja el DNS en manos de los servidores de nombres de este servidor. Los registros de correo y los certificados se gestionan entonces por usted.
- La **Vía B** mantiene el DNS en su proveedor actual; usted solo añade los registros de dirección que se muestran.

Un cambio en el registrador puede tardar entre unos minutos y varias horas en propagarse. La tarjeta lo comprueba por sí sola cada medio minuto durante 30 minutos; **Comprobar de nuevo** lo comprueba al momento. No vuelva a cambiar los registros mientras indique que el cambio se está propagando.

## Ajustes del sitio {#hosting}

La sección **Sitio** reúne qué es el sitio y cómo llegan a él los visitantes:

- **Tipo de sitio**: el **Tipo de proyecto**: **PHP**, **Estático**, **Node.js**, **Proxy inverso** o **Reenvío**. Elija uno y pulse **Aplicar**.
- **Ajustes de PHP**, más abajo, y **Redirecciones**, si su plan las incluye.

Las aplicaciones preparadas, como WordPress, están en la sección **Aplicaciones**, justo después de **Sitio** (consulte [Aplicaciones](guide:apps-wordpress#catalogue)). Los programas que usted sube y las aplicaciones de IA y automatización están en la sección **Programas** (consulte [Programas](#programs)).

La parte **Nombres** de **Dominio y DNS** contiene la **Raíz de documentos (document root)**, **Redirigir a www** y los **Alias de dominio**, nombres adicionales que muestran el mismo sitio. La raíz de documentos se muestra tal como la ven sus usuarios de FTP, SFTP y SSH, por ejemplo `/example.com/public_html`. Pertenece al sitio y no cambia. **Carpetas protegidas** está en **Seguridad**.

### Versión de PHP {#php}

Un sitio web nuevo empieza como sitio estático. Para ejecutar PHP, vaya a **Tipo de sitio** en la sección **Sitio**, elija **PHP**, seleccione una versión y pulse **Aplicar**. Para cambiar la versión más adelante, vaya a **Ajustes de PHP** en la misma sección, elíjala en **Versión de PHP** y pulse **Aplicar**. Solo aparecen las versiones instaladas en el servidor; si falta **PHP-FPM**, el administrador lo instala desde **Componentes**.

## Programas {#programs}

La sección **Programas** aparece cuando su plan incluye programas o aplicaciones de IA, o cuando el sitio ya ejecuta uno. Contiene **Programas y aplicaciones Python**, para un programa que usted ha compilado o una aplicación web de Python, y **IA y automatización** (consulte [Aplicaciones de IA y automatización](guide:ai-apps#ai-apps)). El programa o la aplicación atiende entonces el dominio por HTTPS; al quitarlo, el sitio recupera el tipo que tenía. Un dominio ejecuta solo uno a la vez, y un sitio de Node.js no ejecuta ninguno, por lo que allí la sección solo muestra lo que el sitio ya ejecuta, o no aparece.

## Analizar los archivos subidos en busca de virus {#program-scan}

Un programa que recibe archivos de los visitantes puede consultar sobre ellos al antivirus de este servidor. Marque **Este programa puede hacer analizar los archivos subidos en busca de virus** debajo del programa y pulse **Guardar**; en un sitio de Node.js, la casilla está debajo de sus variables de entorno. Está desactivado hasta que usted lo haga. Al guardar, un programa en marcha se reinicia.

El propio programa hace la consulta y decide qué pasa con un archivo con virus. El panel le da la dirección del antivirus en la variable `CLAMD_SOCKET`; si usted mismo puso esa variable, se mantiene la suya. La dirección habla el protocolo de clamd, para el que la mayoría de los lenguajes tienen una biblioteca lista: `PING`, `VERSION` e `INSTREAM`, con archivos de hasta 25 MB. Su programa también debe saber qué hacer cuando la respuesta es un error, porque el servidor puede no tener antivirus o el antivirus puede estar iniciándose.

- El permiso vale para todo lo que se ejecuta con la cuenta del sitio web: su programa, su PHP y sus tareas programadas. Los demás sitios web no pueden usarlo.
- Se mantiene cuando vuelve a instalar el programa y desaparece cuando se elimina el sitio web. Restaurar una copia de seguridad del sitio web no lo cambia; un sitio web creado de nuevo empieza sin él.
- Sin el permiso, el servidor rechaza la conexión del programa («permission denied») y el archivo no se analiza. Su programa debe tratar eso, y toda respuesta que termine en `ERROR`, como «no analizado», nunca como «limpio».
- Si el servidor no tiene antivirus, la página lo indica. El programa funciona con normalidad; el análisis vale por sí solo en cuanto el administrador instala ClamAV.

## Certificados y HTTPS {#https}

Abra **Seguridad**; su primera parte es **Certificado (HTTPS)**:

1. En **Certificado gratuito (ACME)**, revise la **Dirección de correo electrónico** y deje activado **Activar la renovación automática**.
2. Pulse **Obtener certificado**.

La autoridad de certificación debe poder llegar al dominio en este servidor, así que termine primero **Conectar este dominio**. Un certificado gratuito se renueva por sí solo. **Certificado personalizado** es para un certificado que usted compró: pegue el **Certificado (PEM)** y la **Clave privada (PEM)** y pulse **Subir certificado**.

**Forzar HTTPS** envía a todos los visitantes a `https://`. Active **Activar HSTS** solo cuando HTTPS funcione de forma definitiva.

Si **SSL** dice **Configurado; requiere atención**, el certificado existe, pero el servidor web o el servidor de correo todavía no lo usan. Abra **Seguridad** y pulse **Reintentar la activación**.
