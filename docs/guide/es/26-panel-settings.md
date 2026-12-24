---
id: panel-settings
title: Dirección del panel, licencia, actualizaciones y mantenimiento
roles: [admin]
topics: [settings, maintenance]
keywords: [ajustes, puerto, https, licencia, actualizar, actualización, reversión, reiniciar, reinicio, sqlite]
---

**Ajustes** tiene las pestañas **Dirección del panel y HTTPS**, **Licencia**, **Actualizaciones de CelikPanel** y **Copias remotas** (consulte [Copias de seguridad](guide:backups)). **Mantenimiento** contiene los reinicios y las bases de datos SQLite del sistema.

## Dirección y puerto {#address}

**Certificado del panel** ofrece **Cambiar dirección**, **Obtener certificado** y **Comprobar de nuevo**. En **Puerto del panel**, el puerto se cambia con **Cambiar puerto**: el panel responde en ambos puertos, usted confirma desde la dirección nueva y, sin esa confirmación, vuelve al puerto anterior a los 10 minutos.

## Licencia {#license}

Introduzca la **Clave de licencia** y pulse **Activar licencia**. Sin una licencia válida, el panel muestra una pantalla de licencia en lugar de sus páginas; los sitios, el correo, las bases de datos y las tareas programadas siguen funcionando. Si el servidor no puede conectarse a celikpanel.net, la gestión sigue abierta durante 7 días.

## Actualizar el panel {#update}

Solo usted, el propietario, actualiza el panel, desde **Actualizaciones de CelikPanel** y con la sesión iniciada como administrador principal.

1. Pulse **Buscar actualizaciones**. La comprobación automática solo consulta; nada se instala por sí solo.
2. Lea **Antes de actualizar**: el panel se reinicia una vez; los sitios web, el correo, el DNS y las bases de datos siguen funcionando.
3. Inicie la actualización. La página muestra cada paso (descarga, firma, comprobación de solo lectura, instalación, verificación) y se vuelve a conectar por sí sola.

## Si una actualización no se completa {#rollback}

| Lo que ve | Qué hacer |
|---|---|
| **Actualización detenida antes de cambiar la versión instalada** | No cambió nada. Corrija lo que indica el mensaje; intentarlo de nuevo es seguro. |
| **Actualización no completada; versión anterior restaurada** | El servidor volvió a la versión anterior. Espere una versión corregida. |
| Aún no se sabe el resultado | La página sigue leyendo el registro del servidor. No inicie nada mientras tanto. |

Una reversión restaura la versión anterior del panel y su base de datos tal como estaba justo antes de la actualización. Lo que se haya hecho en el panel después de la actualización se pierde; vuelva a revisarlo. Los sitios, el correo, las bases de datos y el DNS no forman parte de ella.

## Mantenimiento {#maintenance}

**Reinicios de servicios y del servidor** muestra qué servicios siguen ejecutando código ya sustituido, cada uno con **Reiniciar…**, y si hay pendiente un reinicio del servidor. Nada se reinicia por sí solo; el servidor lo reinicia usted.

**Bases de datos SQLite del sistema** ofrece **Comprobar integridad**, **Optimizar** y **Descargar instantánea**. Una instantánea contiene datos de cuentas: guárdela como si fuera una contraseña.
