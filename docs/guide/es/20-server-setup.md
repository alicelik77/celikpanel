---
id: server-setup
title: Configuración inicial del servidor
roles: [admin]
topics: [server-setup]
keywords: [asistente, configuración, instalación, primer servidor, código de unión, segundo servidor, servidor de nombres, funciones]
---

El asistente de configuración prepara un servidor recién instalado para sitios web, correo y DNS. Primero muestra su plan y no cambia nada hasta que usted lo inicia. Los datos existentes se conservan.

## Con el asistente o a mano {#choice}

Al iniciar sesión por primera vez, el panel pregunta cómo preparar el servidor. **Configurar con el asistente** es la forma habitual. Si prefiere configurarlo usted mismo, puede abrir el asistente más adelante desde **Configuración inicial del servidor**.

## Los pasos {#steps}

1. **Este servidor:** **El primer servidor**, o **Unirse a un servidor existente** si es el segundo. El primer servidor pregunta por su dominio principal.
2. **Número de servidores:** **Un servidor** o **Dos servidores**. Con dos, el segundo guarda una copia del DNS.
3. **Qué hará:** marque **Sitios web**, **Correo** y **DNS (lista del dominio)**. Cada opción muestra lo que instala. En un servidor con 4 GB de memoria o más, **Correo** instala también ClamAV, de modo que el correo se analiza en busca de virus. Siempre se incluyen un cortafuegos que mantiene el acceso por SSH y al panel, y la renovación de certificados.
4. **Nombres:** la dirección del panel y la dirección del servidor de correo.
5. **Dónde está la lista DNS:** consulte [Opciones de DNS](#dns).
6. **Resumen:** lo que se va a configurar y lo que no se tocará. Marque la confirmación y pulse **Iniciar la configuración revisada**.

Otros pasos aparecen solo cuando corresponden, por ejemplo si hay registros existentes de los que hacerse cargo. Lo que impide empezar aparece en primer lugar, con un botón para corregirlo o comprobarlo de nuevo.

## Opciones de DNS {#dns}

| Opción | Qué ocurre |
|---|---|
| **En mis propios servidores** | Este servidor ejecuta BIND o PowerDNS. Con dos servidores, uno es el servidor DNS principal y el otro guarda una copia. |
| **En un proveedor de DNS externo** | No se instala ningún programa DNS. El panel muestra los registros que hay que añadir en su proveedor; no escribe nada en él. |
| **En otro CelikPanel** | La lista del dominio está en otro panel, conectado con un código de conexión de un solo uso. |

## Mientras se ejecuta {#progress}

Cada paso muestra **En espera**, **En curso**, **Completado**, **Falló** o **Esperando por usted**. El panel se reinicia una vez cuando protege su dirección. Puede cerrar la página; la configuración continúa.

**Qué introducir en su registrador** enumera los servidores de nombres y sus registros IP (glue). Solo usted puede introducirlos en su registrador; la tarjeta pasa a estar correcta por sí sola en cuanto internet los ve.

## Unir un segundo servidor {#join}

1. En el primer servidor, pulse **Crear un código de unión**. El código se muestra una sola vez y caduca.
2. En el segundo servidor, elija **Unirse a un servidor existente**, introduzca la dirección del primer servidor y el código, y pulse **Unirse**.

## Cuando ha terminado {#done}

**Su servidor está listo** enumera lo que le queda por hacer, cada cosa con un botón. Después añada su primer sitio web. **Ampliar la configuración** añade funciones más adelante; nunca quita nada. Más sobre DNS: [DNS y servidores asociados](guide:dns-servers).

Cuando la configuración inicial de un servidor nuevo instala MariaDB o PostgreSQL, su último paso activa CelikDBManager, para gestionar las bases de datos en un navegador: escucha en el puerto 1925 y se puede desactivar en **Componentes**. Si no se puede activar, el motor de base de datos se instala igualmente, y la pantalla final dice que la herramienta está desactivada, por qué y cómo activarla en **Componentes**. Una actualización o una ampliación posterior nunca activa la herramienta por sí sola.
