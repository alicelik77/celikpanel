---
id: ai-apps
title: Aplicaciones de IA y automatización
roles: [admin, reseller, customer]
topics: [domain.programs.ai#ai-apps]
keywords: [ia, inteligencia artificial, n8n, automatización, flujo de trabajo, open webui, retirada, retención de seguridad]
---

**IA y automatización**, en la sección **Programas** de un dominio, ejecuta en el dominio una aplicación como n8n (automatización de flujos de trabajo). La aplicación se ejecuta con la cuenta propia del sitio en un entorno aislado, solo escucha dentro del servidor y se abre en la dirección del dominio por HTTPS.

## Antes de instalar {#ai-apps}

La página dice qué hace falta todavía y quién lo proporciona:

- **Un sitio web y un certificado.** Las aplicaciones solo se abren por HTTPS. Si el dominio aún no tiene certificado, obtenga uno primero en la sección **Seguridad**.
- **Un subdominio aparte**, como `n8n.ajans.celikpanel.net`, es lo mejor: el dominio muestra la aplicación en lugar de su sitio web. Los archivos del sitio web se conservan y vuelven a mostrarse cuando se quita la aplicación.
- **La oferta.** No se puede instalar nada hasta que el administrador ofrezca la aplicación, y su plan debe incluirla. Si no es así, la fila dice a quién pedírselo.
- **El servidor.** n8n necesita Node.js 24, que el administrador instala en Componentes → Node.js; la fila lo indica cuando falta.

## Instalar {#installing}

1. Pulse **Instalar** junto a la aplicación.
2. Introduzca la **Dirección de correo del administrador de la aplicación** y la **Contraseña del administrador de la aplicación** (de 12 a 128 caracteres). Con ellas inicia sesión en la aplicación, así que nadie más puede hacerse antes con ella. CelikPanel no conserva la contraseña.
3. Marque que ha leído lo que puede hacer la aplicación y los riesgos que quedan, y confirme.

La instalación se ejecuta en el servidor y puede tardar varios minutos. Puede cerrar la página; cuando vuelve, muestra cada paso. Si un paso falla, el mensaje dice por qué y quién actúa; el registro de instalación muestra los detalles.

## Usar la aplicación {#running}

**Abrir la aplicación** la abre en una pestaña nueva. La fila muestra si está **En ejecución**, **Detenido** o **En ejecución, pero aún no responde**, y cuánta memoria usa. Puede usar **Iniciar**, **Detener** y **Reiniciar**, y leer su **Registro**. **Cambiar claves** establece una nueva contraseña de administrador o sustituye las claves de proveedor de la aplicación, si las tiene.

El administrador establece los límites de memoria, procesador y procesos de cada instalación. Cuando una versión del panel trae otra más reciente de la aplicación, **Actualizar a …** la instala junto a la que está en ejecución y hace el cambio solo cuando está lista.

## Retención de seguridad {#hold}

El administrador puede poner una aplicación en retención de seguridad, por ejemplo cuando se publica un problema de seguridad. Todas las instalaciones de esa aplicación se detienen y no se pueden iniciar ni instalar hasta que se levante la retención. Sus datos se conservan. Levantar la retención no inicia nada: vuelva a iniciar la aplicación usted mismo.

## Por qué n8n no está disponible a través de un revendedor {#n8n-resellers}

La licencia de n8n restringe ofrecerlo a otros como servicio alojado. Por eso está cerrado para los revendedores y sus clientes, y solo pueden usarlo los clientes directos del administrador. La fila lo indica; usted no tiene que hacer nada.

## Open WebUI se retiró {#withdrawn}

Open WebUI se retiró del catálogo el 20 de noviembre de 2026: necesitaba demasiado disco y memoria para instalarse y no puede funcionar en todos los sistemas compatibles. Ya no se puede ofrecer, instalar ni actualizar. Una instalación que ya existe sigue en ejecución, lo indica en su dominio, y allí se puede detener, iniciar o quitar.

## Quitar la aplicación {#removing}

**Quitar la aplicación** quita el servicio y los archivos de su programa; el dominio vuelve a mostrar su sitio web. Los datos de la aplicación (flujos de trabajo, conversaciones, su base de datos) permanecen en su carpeta salvo que marque **Eliminar también los datos de la aplicación** y escriba el dominio.

La aplicación no depende del panel. Es un servicio corriente del sistema en el servidor; la página indica su nombre, y el propietario del servidor puede detenerlo con `sudo systemctl stop` seguido de ese nombre.
