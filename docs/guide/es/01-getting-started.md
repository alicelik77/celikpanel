---
id: getting-started
title: Primeros pasos
roles: [admin, reseller, customer]
topics: [dashboard, account#your-account, help#help]
keywords: [iniciar sesión, acceso, entrar, menú, primeros pasos, idioma, tema, contraseña, verificación en dos pasos]
---

CelikPanel gestiona sus sitios web, su correo, sus dominios y sus bases de datos en un servidor. Este capítulo muestra dónde está cada cosa en la pantalla, qué le permite hacer su rol y por dónde empezar.

## Iniciar sesión {#signing-in}

Abra la dirección del panel en su navegador. Quien le dio la cuenta le envía esta dirección, su **Nombre de usuario** y una contraseña o un enlace para establecerla.

- Si activó la verificación en dos pasos, el panel le pide, después de la contraseña, el código de seis cifras de su aplicación de autenticación.
- Si olvidó su contraseña, elija **¿Olvidó su contraseña?** en la página de inicio de sesión. Se envía un enlace de restablecimiento a la dirección de correo de su cuenta.
- Cada inicio de sesión da a este navegador una clave que la página del panel guarda y envía con cada solicitud; sin ella, el panel no acepta la sesión. La clave se conserva al recargar la página y al abrir una pestaña nueva, salvo que el navegador no permita al panel guardarla (algunos modos privados o reforzados): en ese caso, la página de inicio de sesión lo indica, y al recargar, abrir una pestaña nueva o cerrar la pestaña hay que iniciar sesión una vez. También hay que iniciar sesión una vez en otro navegador, si el panel se abre en otra dirección u otro puerto, o si se borran los datos del sitio.
- Si la página de inicio de sesión dice que algo situado entre su navegador y el panel quitó la clave de sesión del panel, el panel no se puede usar por esa vía: quien gestione lo que hay entre su navegador y el panel (un proxy o un programa de seguridad delante del servidor, o uno en su propia red o en su equipo) deja pasar la cabecera `X-CelikPanel-Session-Proof` en ambos sentidos, o bien se abre el panel directamente, sin pasar por ahí. No se cambió nada en el servidor.

:::note
CelikPanel nunca le pide su contraseña por correo ni por teléfono. Escríbala solo en la página de inicio de sesión de su propio panel.
:::

## La pantalla {#the-screen}

- **El menú** de la izquierda contiene todo lo que usted gestiona, agrupado en **Alojamiento** y, para el administrador, también en **Servidor**. Con **Contraer el menú** se reduce a los iconos. En un teléfono, ábralo con el botón **Menú**, arriba a la izquierda.
- **La página**, en el centro, muestra una sola cosa a la vez: una lista, un dominio, un componente.
- **Arriba a la derecha** están el botón de ayuda (**?**), el idioma, el aspecto del panel y su propio menú, que lleva su nombre.

## Quién puede hacer qué {#roles}

Cada cuenta tiene un solo rol. El menú muestra solo lo que su rol puede usar, y el servidor vuelve a comprobar cada cambio, muestre lo que muestre la pantalla.

| Rol | Gestiona |
|---|---|
| Administrador | Todo el servidor: componentes, seguridad, actualizaciones y todas las cuentas. |
| Revendedor | Sus propios clientes, los planes que vende y sus propios sitios. |
| Cliente | Sus propios dominios, sitios, correo, bases de datos y copias de seguridad, dentro de su plan. |
| Usuario | Un miembro del equipo añadido por un cliente. Ve solo los dominios y las partes a los que el cliente le dio acceso. |

Lo que incluye su plan, por ejemplo si puede usar SSH o cuántos buzones puede crear, lo decide quien le proporciona la cuenta.

## Sus primeros pasos {#first-steps}

- **Administrador:** termine la **Configuración inicial del servidor**, revise **Componentes** y después añada el primer dominio. La pantalla de configuración del servidor indica qué falta todavía y por qué.
- **Revendedor:** abra **Usuarios** para crear un plan y su primer cliente.
- **Cliente:** abra **Dominios**, elija su dominio y recorra sus secciones: **Sitio** para el sitio web, **Correo** para los buzones, **Archivos** para los archivos del sitio.
- **Usuario:** abra **Dominios**. Verá los dominios a los que su equipo le dio acceso.

## Su cuenta {#your-account}

Su propio menú, arriba a la derecha, abre **Mi cuenta**. Allí cambia su nombre de usuario, su contraseña y su dirección de correo, y activa la verificación en dos pasos. Después de cambiar el nombre de usuario, inicia sesión con el nuevo; la sesión de este navegador sigue abierta y sus demás sesiones se cierran. Un miembro del equipo cambia la contraseña desde el mismo menú, con **Cambiar contraseña**. **Cerrar sesión** está al final del menú.

## Obtener ayuda {#help}

- El botón **?**, arriba a la derecha, abre la guía por la parte que explica la página en la que está.
- **Guía de uso**, en el mismo menú, muestra todos los capítulos para su rol, con buscador.
- **Hacer el recorrido** vuelve a mostrar las partes principales de la pantalla en unos pocos pasos.

Cuando una pantalla le impide continuar, dice por qué, quién tiene que actuar y qué hacer a continuación. [Entender un estado y obtener ayuda](guide:reading-states) explica cómo leer esos mensajes.
