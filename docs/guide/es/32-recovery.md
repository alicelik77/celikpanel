---
id: recovery
title: Conceptos básicos de recuperación para el administrador
roles: [admin]
topics: []
keywords: [recuperación, desconocido, no se sabe, atascado, no responde, comprobar de nuevo, journalctl, reversión, ayuda]
---

Use primero las pantallas del propio panel: dicen el motivo, quién actúa, el siguiente paso y cómo se reanuda el trabajo. Recurra al terminal solo cuando una pantalla se lo indique o cuando no se pueda acceder al panel de ninguna manera.

## Cuando no se sabe un resultado {#unknown}

“No se sabe” no es “falló”: la respuesta se perdió, y el panel no envía el cambio otra vez.

1. Pulse **Comprobar de nuevo**. Solo lee.
2. Muestra si el cambio se hizo, no se hizo o sigue en curso.
3. Solo si no se hizo, inícielo de nuevo.

:::warning
Mientras no se sepa un resultado, no repita el cambio desde otra pestaña, el terminal o un script. Dos cambios a la vez pueden dejar un estado que ninguno de los dos pretendía.
:::

## Cuando el panel no responde {#not-answering}

El aviso de que el panel no respondió suele desaparecer por sí solo, por ejemplo mientras una actualización lo reinicia. Si permanece, pulse **Comprobar el acceso al panel**. Los servicios alojados siguen funcionando (consulte [Gestionar el servidor sin CelikPanel](guide:without-panel)); `sudo systemctl status celikpanel-panel celikpanel-agent` muestra si los servicios propios del panel están en ejecución.

Después de una actualización que no se completó, **Estado de la actualización y la recuperación** muestra qué ocurrió. Si la recuperación automática se queda en pausa, esa pantalla da el comando exacto, de solo lectura, para ver su registro; ejecute ese. Consulte [Si una actualización no se completa](guide:panel-settings#rollback).

## Antes de cambiar algo a mano {#by-hand}

- Lea primero los **Detalles técnicos**; su código identifica el problema exacto.
- Cambie una sola cosa a la vez y deje después que la página vuelva a leer el estado.
- Anote lo que ha cambiado, para quien le ayude.
- No dé nunca a nadie una contraseña, una clave privada ni una clave de licencia.
