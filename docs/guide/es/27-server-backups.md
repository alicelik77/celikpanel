---
id: server-backups
title: Copias de seguridad en el servidor y en un destino remoto
roles: [admin]
topics: []
keywords: [copia de seguridad, restaurar, remota, s3, sftp, frase de contraseña, gpg, programación, conservación, destino]
---

Las copias de seguridad se hacen por sitio. Una copia en el propio disco del servidor no sobrevive a la pérdida del servidor, así que envíe copias también a otro lugar.

## En el servidor {#local}

Cada dominio tiene en su página una sección **Copias de seguridad**: archivos, bases de datos o ambos, a mano o de forma programada. Una restauración hace primero una copia de seguridad previa. En el panel no hay una copia de seguridad de todo el servidor; proteja todos los sitios con una programación para todos los sitios hacia un destino remoto y use las instantáneas de su proveedor para el propio sistema.

## Destinos remotos {#destination}

En **Ajustes**, pestaña **Copias remotas**, pulse **Añadir un destino**: **Almacenamiento compatible con S3** por HTTPS o un **Servidor SFTP**, después de confirmar su huella. Elija una frase de contraseña o **Generar una frase de contraseña fuerte**. **Probar y guardar** escribe, lee y elimina un archivo de prueba antes de guardar. **Ofrecer a las cuentas** permite que lo usen los revendedores y los clientes.

:::warning
Anote la frase de contraseña y guárdela lejos de este servidor. Sin ella, nadie puede abrir las copias de seguridad; no se puede cambiar y no se vuelve a mostrar nunca.
:::

## Programaciones y restauración {#schedules}

**Programaciones para todos los sitios** envía todos los sitios cada día o cada semana y conserva las copias que usted establezca. En **Copias de seguridad** de un sitio, **Añadir una programación** y **Enviar también a…** se aplican solo a ese sitio, y **Copias de seguridad en el destino** enumera sus copias con **Restaurar**. Una restauración se hace en el mismo sitio, después de una copia de seguridad previa.

Una programación solo quita sus propias copias antiguas. **Quitar de CelikPanel** no elimina nada en el destino. Un envío que falló se reintenta hasta tres veces; un resultado que no se sabe se lee de nuevo, nunca se envía dos veces.

## Sin CelikPanel {#without-panel}

Una copia remota es un archivo OpenPGP estándar. Cualquier equipo la abre con `gpg`, la frase de contraseña y `tar`:

```
gpg --output site.cpbak --decrypt example.cpbak.gpg
mkdir restore && tar -xzf site.cpbak -C restore
```

Dentro están los archivos del sitio y un volcado por cada base de datos.
