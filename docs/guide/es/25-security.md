---
id: security
title: Seguridad: cortafuegos, Fail2ban, emergencias y software malicioso
roles: [admin]
topics: [security]
keywords: [cortafuegos, firewall, nftables, fail2ban, desbloquear, auditoría, emergencia, retirar, clamav, software malicioso, malware, cuarentena, retención, actualizaciones]
---

**Seguridad** muestra el cortafuegos, las actualizaciones de seguridad del sistema, Fail2ban y una **Auditoría de seguridad** de solo lectura.

## Cortafuegos {#firewall}

El cortafuegos cierra todos los puertos de entrada salvo el del panel, el de SSH y los de los servicios en ejecución; al instalar o quitar un servicio, estos cambian. **Activar** pregunta primero y se aplica al momento. **Guardar para el próximo reinicio** conserva las reglas después de reiniciar. **Desactivar** devuelve todos los puertos al estado predeterminado del sistema.

SSH nunca se cierra. Si SSH está instalado pero no escucha, la activación se rechaza hasta que usted lo inicie. Sin SSH, debe confirmar que necesitaría la consola de su proveedor si perdiera el acceso al panel.

## Fail2ban y la auditoría {#fail2ban}

Fail2ban bloquea las direcciones que fallan una y otra vez al iniciar sesión. **Gestionar Fail2ban** muestra las **Jaulas** y las **IP bloqueadas**, con **Desbloquear**; su configuración se puede leer aquí, pero todavía no editar.

La **Auditoría de seguridad** comprueba el cortafuegos, el inicio de sesión por SSH, si hay un reinicio pendiente, las firmas de las actualizaciones y el certificado del panel. Solo lee; **Ejecutar de nuevo** la repite.

## Emergencia de seguridad {#emergency}

PHP, Node.js, MariaDB y PostgreSQL son los programas con los que funcionan directamente los sitios de los clientes, así que solo ellos tienen estos pasos. Cuando uno tiene un fallo de seguridad sin corrección todavía, abra **Emergencia de seguridad** al final de su propia página (**Componentes** y después **Gestionar**), o siga su enlace en **Emergencia de seguridad**, en esta página. Mientras hay una emergencia abierta, su fila en **Componentes** dice **Emergencia de seguridad abierta**. Hay cuatro pasos, empezando por el más leve:

1. Retirar (paso 1): nadie puede elegirlo para nada nuevo; los sitios que lo usan siguen funcionando. Se puede deshacer.
2. **Parada de emergencia (paso 2)**: se detiene y se bloquea; los sitios afectados muestran una página de mantenimiento.
3. **Pasar los sitios a otra versión (paso 3)**: los sitios pasan a otra versión; se enumeran los que no pueden pasar.
4. **Desinstalación de emergencia (paso 4)**: se quita el paquete. Los archivos, las bases de datos y los buzones se conservan.

Los pasos 2 a 4 enumeran a quién afectan y piden un motivo, que se escriba el nombre y la contraseña de usted. A los clientes y revendedores se les avisa en el panel y por correo. Cuando ya hay una corrección instalada, **Volver a habilitar (parche instalado)** restablece todo. Ningún paso elimina datos de los clientes.

Para las **Aplicaciones de IA y automatización** que se ofrecen desde **Tienda**, **Retención de seguridad** detiene de una vez todas las instalaciones sin quitar datos; después de **Levantar la retención**, cada propietario vuelve a iniciar la suya.

## Análisis de software malicioso {#malware}

Instale ClamAV desde **Componentes**. La sección **Análisis de software malicioso** de un dominio ofrece **Analizar este sitio** y **Analizar todos los sitios de la suscripción**; allí el administrador también puede marcar **Analizar todos los sitios cada semana (todas las suscripciones, con prioridad baja)**.

Nada se elimina automáticamente. **Poner en cuarentena** aparta el archivo encontrado, **Reponer** lo devuelve a su lugar y **Eliminar definitivamente** funciona solo desde la cuarentena. Se avisa al cliente, a su revendedor y a los administradores. Con firmas de más de 7 días, “no se encontró nada” no garantiza del todo que el sitio esté limpio.

## Análisis del correo en busca de virus {#mail-viruses}

Cuando el servidor de correo y ClamAV están instalados, se analizan todos los mensajes sin que haya que activar nada. La línea que aparece al principio de la página del servidor de correo (**Componentes**, Postfix, **Gestionar**) dice cuál es la situación actual y, si hace falta, el único paso necesario:

- **Instalar ClamAV**: el servidor no tiene antivirus. ClamAV usa alrededor de 1,1 GB de memoria; no se recomienda en un servidor con menos de 4 GB.
- **Conectar**: ClamAV está instalado, pero el correo no pasa por él, o el análisis se desactivó a mano en el servidor.
- **Iniciar** o **Reiniciar**: ClamAV se detuvo o no responde.

El antivirus nunca detiene el correo: cuando se detiene, falla o se quita, el correo se entrega sin analizar, de inmediato o tras una espera de cuatro minutos como máximo. Mientras ClamAV renueva sus firmas de virus, el correo lo espera, normalmente menos de un minuto. Cuando usted quita ClamAV, el panel desvía primero el correo para que no pase por él. No se analizan los mensajes de más de 25 MB ni el interior de los archivos comprimidos protegidos con contraseña.

En un servidor con menos de 8 GB de memoria, el panel evita que ClamAV use el doble de memoria mientras se renuevan sus firmas; si usted escribió un valor propio, se respeta.

## Actualizaciones del sistema {#os-updates}

**Actualizaciones de seguridad** enumera las actualizaciones pendientes y solo lee. En Debian y Ubuntu, **Actualizaciones automáticas o manuales** muestra el único archivo que va a escribir; confírmelo con **Escribir el archivo**. Nunca reinicia el servidor. En Arch ofrece una guía paso a paso.
