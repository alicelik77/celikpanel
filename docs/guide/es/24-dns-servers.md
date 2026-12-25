---
id: dns-servers
title: DNS y servidores asociados
roles: [admin]
topics: [dns.servers, dns.infrastructure#infrastructure-zone]
keywords: [dns, servidor de nombres, ns1, ns2, bind, powerdns, secundario, copia, glue, registrador, transferencia de zona]
---

**DNS y servidores asociados** muestra qué servidor responde por sus nombres y cómo los ve internet. El DNS funciona con BIND o PowerDNS y sigue respondiendo cuando el panel está detenido.

## Cómo leer la página {#reading}

La tarjeta superior lee desde internet y muestra **Por qué**, **Quién actúa**, **Siguiente paso** y **Después**. **Comprobar ahora** vuelve a consultar y no cambia nada.

**Sus servidores DNS** muestra cada servidor como **Servidor DNS principal** (los cambios se hacen aquí), **Servidor DNS secundario** (guarda una copia y también responde) o **Servidor DNS único**. “No se pudo consultar en este momento” significa que no se sabe, no que esté averiado: compruébelo de nuevo en unos minutos.

## Dos servidores {#pair}

El servidor DNS principal envía sus dominios al secundario mediante la transferencia de zona estándar, y el secundario los publica por su cuenta; ninguno necesita el panel del otro. Un servidor secundario se une durante la configuración del servidor con un código de unión (consulte [Configuración inicial del servidor](guide:server-setup#join)). Un servidor PowerDNS configurado en solitario se empareja en **Avanzado**; a un servidor BIND que ya funciona solo no se le puede añadir un secundario de esta manera.

## En su registrador {#registrar}

“Una tarea en su registrador” significa que internet todavía no ve sus servidores de nombres o sus registros IP (glue). Introduzca en su registrador los valores que muestra la tarjeta. El panel lo detecta por sí solo; los registradores pueden tardar horas en publicarlo.

## Cambios hechos fuera del panel {#outside}

“Cambiado fuera de CelikPanel” significa que el DNS se cambió directamente en el servidor, por ejemplo con `rndc`. El panel conserva su cambio. Mientras siga ahí, el panel no publica ningún cambio de DNS en este servidor; todavía no es posible devolver el DNS al panel después de una modificación así.

## Avanzado {#advanced}

**Avanzado** contiene el programa DNS (**Servidor DNS autoritativo**), el emparejamiento y **Conexiones con servidores DNS**, para los paneles que publican registros aquí. **Revocar los cambios de DNS** termina una de esas conexiones; las zonas existentes se siguen publicando.

## El nombre propio del servidor {#infrastructure-zone}

La configuración crea una zona para los nombres propios del panel: direcciones del panel, servidores de correo y servidores de nombres. Está marcada como **Nombre propio del servidor · solo DNS** y no tiene sitio web ni buzones. Los registros marcados como **Gestionado por la configuración del servidor** solo cambian al ampliar la configuración; los demás registros son suyos.
