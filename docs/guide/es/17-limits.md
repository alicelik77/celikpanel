---
id: limits
title: Límites y suspensión
roles: [reseller, customer]
topics: []
keywords: [límite, cuota, tráfico, ancho de banda, disco, lleno, suspendido, plan, ampliar, 80%, 100%]
---

Su plan establece cuánto puede usar: dominios, buzones, bases de datos, espacio en disco y tráfico mensual. Este capítulo explica qué ocurre cuando se alcanza un límite, quién actúa y cómo se vuelve a abrir todo. Nunca se elimina nada a causa de un límite.

## Dónde ver su uso {#my-plan}

**Mi plan**, en **Inicio** y en **Mi cuenta**, muestra de cada límite lo usado y lo permitido, el disco repartido entre archivos de los sitios, correo y bases de datos, y el **Tráfico de este mes**. Al 80% y al 100%, usted, su proveedor y el administrador reciben un aviso en **Avisos de tráfico y disco**.

## Tráfico {#traffic}

El tráfico es lo que sus sitios web envían a sus visitantes en un mes natural. Se cuenta cada 5 minutos, así que un sitio puede superar el límite en lo que envíe durante ese tiempo.

Cuando se agota el tráfico del mes:

- solo los sitios web muestran el aviso de límite de tráfico alcanzado;
- el correo, las bases de datos y el acceso a archivos siguen funcionando;
- los sitios web se vuelven a abrir por sí solos el día 1 del mes siguiente, o a los pocos minutos de que su proveedor aumente el límite.

Si su proveedor es un revendedor, sus sitios también pueden cerrarse cuando se agota el tráfico compartido del revendedor; el aviso lo indica.

## Espacio en disco {#disk}

El uso de disco cuenta los archivos de los sitios, el correo y las bases de datos, y se mide cada pocas horas. Las copias de seguridad no se cuentan.

Cuando el disco está lleno:

- no se puede crear nada nuevo: ningún dominio, buzón, base de datos, aplicación, copia de seguridad manual ni restauración;
- se detienen las subidas: el administrador de archivos las rechaza, FTP y SFTP pasan a ser de solo lectura (las descargas siguen funcionando) y los sitios PHP no aceptan archivos subidos;
- los sitios web siguen funcionando, y el correo se entrega mientras haya sitio en cada buzón.

Quién actúa: usted elimina los archivos, el correo o las bases de datos que ya no necesita, o pide un plan mayor. Todo se vuelve a abrir por sí solo tras la siguiente medición por debajo del límite, en unas horas.

Si el uso sigue por encima del límite, un aviso lo advierte a los 5 días, y a los 7 días se suspende la suscripción.

## Cuando su suscripción está suspendida {#suspended}

Una suscripción suspendida muestra una sola pantalla después de iniciar sesión: **Su suscripción está suspendida**. Sus sitios web, el correo, las bases de datos y los demás servicios están desactivados. No se ha eliminado nada.

La pantalla le dice:

- **Por qué:** el motivo que escribió su proveedor, que el disco estuvo por encima del límite durante 7 días o que pasó la fecha de fin de la suscripción;
- **Quién puede cambiar esto:** su revendedor o el administrador del servidor;
- **Qué hacer:** póngase en contacto con ellos y pídales que la reanuden;
- **Cómo continúa:** cuando la hayan reanudado, vuelva a iniciar sesión o recargue la página.

Una suspensión por espacio en disco termina por sí sola cuando una medición queda por debajo del límite. Su proveedor aumenta el límite, o reanuda la suscripción para darle 7 días más para liberar espacio.

## Resumen {#summary}

| Se alcanzó | Qué se detiene | Cuándo se vuelve a abrir |
|---|---|---|
| Tráfico al 100% | Solo los sitios web | El día 1, o minutos después de aumentar el límite |
| Disco al 100% | Elementos nuevos y subidas | Por sí solo, en unas horas tras bajar del límite |
| Disco por encima del límite durante 7 días | Todos los servicios (suspensión) | Cuando el uso baja del límite o su proveedor la reanuda |
| Buzón lleno | El correo nuevo de ese buzón | En cuanto haya sitio ([detalles](guide:mail#full)) |
