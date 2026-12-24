---
id: dns
title: El DNS de su dominio
roles: [admin, reseller, customer]
topics: [domain.dns#records]
keywords: [dns, zona, registro, registro a, mx, txt, cname, servidor de nombres, registrador, dnssec, ds]
---

El DNS indica a internet dónde están su sitio web y su correo. La parte **Registros DNS** de la sección **Dominio y DNS** del dominio muestra su zona: la lista de registros que responden por el nombre.

## Dónde se publica su DNS {#where}

Le dice cuál de estos tres casos se aplica:

- **Lo publica este servidor.** Los registros aparecen en la lista y puede cambiarlos. Los cambios se publican en el servicio DNS del servidor y, si lo hay, en su segundo servidor.
- **El DNS se gestiona en su proveedor.** El dominio usa los servidores de nombres de otra empresa. La página enumera los valores que hay que añadir allí. Esa lista es lo que hace falta, no una prueba de que esté publicado; la tarjeta **Conectar este dominio**, en **Resumen** y al principio de **Dominio y DNS**, comprueba los registros públicos.
- **Se gestiona a través de una conexión DNS autorizada de CelikPanel.** Otro servidor con CelikPanel guarda la zona y publica los cambios que usted hace.

## Añadir y eliminar registros {#records}

1. Pulse **Añadir registro**.
2. Elija el **Tipo**: `A`, `AAAA`, `CNAME`, `MX`, `TXT`, `NS` o `SRV`.
3. Escriba el **Nombre** (`@` para el propio dominio, `www` para www.magaza.celikpanel.net), el **Valor** y el **TTL**. `MX` y `SRV` llevan además una **Prioridad**.
4. Pulse **Guardar registro**.

Para cambiar un registro, elimínelo con el icono de la papelera y añádalo de nuevo. **Actualizar registros** vuelve a leer la zona.

Algunos registros no se pueden cambiar aquí. Un registro marcado como gestionado en **Servidor → DNS y servidores asociados** pertenece a la configuración del propio servidor. Si su plan no incluye la edición del DNS, los registros se muestran pero no se pueden cambiar; su proveedor puede añadirla.

:::warning
Un registro `A`, `MX` o `NS` incorrecto puede dejar su sitio web o su correo fuera de servicio durante todo el TTL. Anote el valor anterior antes de eliminar un registro.
:::

## Dirigir el dominio aquí {#pointing}

El dominio llega a este servidor solo después de que lo configure en la empresa donde lo compró (el registrador). La tarjeta **Conectar este dominio**, en **Resumen** y al principio de **Dominio y DNS**, da los valores exactos: los servidores de nombres para la Vía A o los registros de dirección para la Vía B. Consulte [El resumen](guide:domains-websites#overview).

## Qué hace el propietario de los servidores DNS {#dns-owner}

El administrador del servidor se ocupa del programa DNS (BIND o PowerDNS), elige los nombres de los servidores de nombres y conecta un segundo servidor en **Servidor → DNS y servidores asociados**. El segundo servidor copia su zona mediante la transferencia de zona estándar; usted no tiene que hacer nada en CelikPanel.

| La página dice | Quién actúa | Qué hacer |
|---|---|---|
| La zona DNS no está activa | Usted o el administrador | Pulsar **Activar la zona DNS**. |
| No se publicaron los registros | El administrador | Corregir el problema del servidor DNS que se indica al lado y después pulsar **Volver a publicar el DNS**. |
| La configuración de los servidores de nombres compartidos aún no está lista | El administrador | Terminar los servidores de nombres; hasta entonces, use la Vía B. |

No hay que recargar nada: en cuanto se publican los registros, la página los muestra.

## Firmar la zona (DNSSEC) {#dnssec}

**Firmar la zona** añade las firmas de DNSSEC. La página muestra después los valores DS que debe introducir en su registrador. Introdúzcalos en último lugar, solo cuando los dos servidores de nombres publiquen la zona firmada: un registro DS introducido demasiado pronto o con errores hace que el dominio sea inaccesible para los visitantes cuyos resolutores comprueban DNSSEC. Si falta la opción, su plan no la incluye.
