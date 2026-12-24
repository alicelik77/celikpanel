---
id: plans-rights
title: Planes, permisos y lo que se ofrece
roles: [admin, reseller]
topics: [store]
keywords: [plan, permisos, derechos, cuota, límite, ilimitado, cupo, disco, tráfico, oferta, tienda]
---

Lo que puede usar una cuenta depende de cuatro capas, una dentro de otra: lo que está instalado, lo que ofrece el administrador, lo que tiene el revendedor y lo que tiene la cuenta. El servidor lo impone; las pantallas ocultan lo que una cuenta no puede usar.

## Permisos {#rights}

- **Cantidades:** clientes (en el caso de un revendedor), dominios, bases de datos, buzones, disco y tráfico mensual. `0` significa **Ilimitado**.
- **Tareas permitidas:** por ejemplo **Editar registros DNS**, **Línea de comandos (SSH)**, **VPN**.
- **Software:** versiones de PHP y Node.js, motores de base de datos, correo web, aplicaciones.

Al retirar un permiso se conserva lo que ya está en funcionamiento; no se puede crear nada nuevo de ese tipo.

## Lo que se ofrece {#offered}

En **Usuarios**, la pestaña **Ofrecidas** del administrador marca cada permiso y cada programa instalado como **Ofrecida** u **Oculto**. Las aplicaciones como WordPress están en **Aplicaciones (instalador de aplicaciones)**. Los planes incorporados **Ilimitado** siguen estos cambios al momento.

## Planes {#plans}

**Planes de servicio** y, para el administrador, **Planes de revendedor**: pulse **Añadir plan**, dé un **Nombre del plan**, establezca sus partes y pulse **Guardar**. Un cambio que quita algo muestra primero las cuentas que siguen el plan. **Ilimitado** y **Revendedor ilimitado** vienen incorporados y no se pueden editar.

El panel trae seis **planes preparados** que puede usar, editar, renombrar o eliminar: **Inicial**, **Estándar** y **Pro** para clientes; **Revendedor Inicial**, **Revendedor Estándar** y **Revendedor Pro** para revendedores. Mientras la lista marca uno como **Listo**, da todo lo que se ofrece, también lo que instale más adelante, excepto SSH, VPN, sitios de proxy, aplicaciones Python, los programas propios de la cuenta y las aplicaciones de IA y automatización. Al pulsar **Guardar** por primera vez, pasa a ser un plan corriente con las marcas que usted ve. Uno eliminado no vuelve a aparecer.

**Permisos**, en la fila de una cuenta, ofrece **Ilimitado**, **Un plan** o **Personalizado**. Cambiar un solo elemento en una cuenta que sigue un plan la convierte en **Personalizado**, después de preguntar. La **Fecha de fin** suspende la suscripción ese día.

## Como revendedor {#reseller}

- Usted solo puede restringir. Los elementos que no están en sus permisos aparecen en gris; el administrador puede añadirlos.
- **Ilimitado** para su cliente significa todo lo que hay en los permisos de usted.
- Su **Cupo** pone un tope a lo que todos sus clientes usan realmente en conjunto, sea lo que sea lo que repartan sus planes. **Mi plan** muestra **Su cupo de revendedor**, con un aviso al 80% y al 100%.

## Uso real {#usage}

**Mi plan** muestra cada medidor. El disco cuenta los archivos de los sitios, el correo y las bases de datos; el tráfico se cuenta por meses, con unos minutos de retraso.

| Al llegar al límite | Qué ocurre |
|---|---|
| Una cantidad | Se rechazan los elementos nuevos de ese tipo. |
| Tráfico | Solo se detienen los sitios web, hasta el día 1 o hasta que se aumente el límite. El correo y los archivos siguen funcionando. |
| Disco | No se crea nada nuevo y se detienen las subidas. A los 7 días se suspende la suscripción; se vuelve a abrir por sí sola al bajar del límite. |

Los avisos del 80% y del 100% llegan al cliente, a su revendedor y al administrador.

## Tienda {#store}

**Tienda** concede permisos de productos a una suscripción con **Conceder acceso** y **Quitar acceso**; no instala nada. En **Gestión del catálogo**, el administrador ofrece las **Aplicaciones de IA y automatización** después de leer sus riesgos.
