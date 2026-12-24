---
id: import
title: Importar una cuenta de cPanel
roles: [admin]
topics: [import]
keywords: [importar, migrar, migración, cpanel, cpmove, archivo comprimido, traer]
---

**Importar** trae a CelikPanel una cuenta de cPanel a partir de su archivo comprimido cpmove o de copia de seguridad. Todavía no se puede importar desde otros paneles.

## Antes de empezar {#before}

- Cree primero el cliente; la importación se hace en una de sus suscripciones.
- Como root, copie el archivo comprimido en este servidor, en la carpeta de importación que indica la página, de modo que solo pueda leerlo su propietario. El panel no lo descarga por usted.
- El dominio no debe existir todavía en CelikPanel; se rechaza la importación en un dominio existente.

## Los pasos {#steps}

1. **Origen:** introduzca la **Ruta del archivo comprimido en el servidor** y pulse **Examinar el archivo comprimido**. La página enumera lo que contiene.
2. **Vista previa:** elija la **Suscripción de destino**, el dominio que se va a importar y qué traer: archivos del sitio web, cuentas de correo y reenvíos, registros DNS, bases de datos.
3. Pulse **Iniciar la importación**.
4. **Resultado:** la importación terminó, terminó en parte o no se sabe su resultado.

“En parte” enumera lo que no se trajo; traiga esas partes a mano. “No se sabe” significa que se perdió la respuesta: mire el dominio antes de empezar de nuevo.

## Qué no se trae {#limits}

- Los mensajes que ya están en los buzones. Las cuentas de correo conservan sus contraseñas; un buzón sin contraseña en el archivo comprimido no se crea. Copie los mensajes antiguos como se explica en [Copiar el correo de otro proveedor](guide:mail#copy).
- Los usuarios de las bases de datos. Cree otros nuevos y ponga sus datos en la configuración del sitio.

Después de la importación, revise el sitio y cambie el DNS o los servidores de nombres del dominio a este servidor.
