---
id: reading-states
title: Entender un estado y obtener ayuda
roles: [admin, reseller, customer]
topics: [states]
keywords: [error, problema, espera, reintentar, comprobar de nuevo, desconocido, bloqueado, atascado, falló, soporte]
---

Cuando algo requiere atención, todas las pantallas de CelikPanel le dicen las mismas cuatro cosas: el motivo, quién tiene que actuar, el siguiente paso y cómo continúa después el trabajo. Este capítulo enseña a leerlas para que sepa si debe esperar, actuar o preguntar a alguien.

## Comprobando, no se pudo comprobar, se sabe {#three-states}

Todo lo que una pantalla lee del servidor se muestra de una de estas tres maneras, que nunca se parecen entre sí.

| Lo que ve | Qué significa | Qué hacer |
|---|---|---|
| Un pequeño indicador que gira y una frase que termina en “…” | El panel está consultando al servidor en este momento. No ha fallado nada. | Espere un momento. |
| Un aviso amarillo con **Reintentar** | El panel no pudo leer la respuesta. Esto no significa que algo falte o esté dañado, y no se cambió nada. | Pulse **Reintentar**. Si sigue ocurriendo, consulte [Cuando el propio panel no responde](#panel-not-answering). |
| La respuesta | El servidor respondió. Solo entonces la pantalla dice “ninguno”, “desactivado” o “vacío”, o muestra un número. | Léala y actúe si lo desea. |

## Qué le dice un problema {#problem}

El mensaje que le impide continuar está encima de lo que bloquea. Léalo en este orden:

1. **Qué ocurre**, en una sola frase sencilla, con el nombre del dominio, del buzón o del componente.
2. **Quién tiene que actuar.** Puede ser usted, el administrador del servidor, su proveedor, un proveedor de DNS o un registrador, o el propietario de otro servidor.
3. **El siguiente paso**, tan concreto como el panel pueda darlo. Si el panel puede hacerlo por usted, junto a la frase hay un botón.
4. **Cómo continúa**: el panel vuelve a comprobarlo por sí solo, usted pulsa un botón como **Comprobar de nuevo** o ya no hace falta nada más.

Junto a un botón que no puede pulsar está escrito el motivo. El código interno de un problema se encuentra en **Detalles técnicos**; solo lo necesita cuando pide ayuda a alguien.

## Falló, está en espera o no se sabe {#failed-waiting-unknown}

El panel distingue tres situaciones, porque cada una le pide algo diferente.

- **Falló.** El servidor lo intentó y no funcionó. El mensaje dice qué se intentó y qué hay ahora en su lugar, normalmente el estado anterior. Corrija la causa que indica el mensaje e inténtelo de nuevo.
- **Antes hace falta algo.** No se intentó nada, porque primero tiene que estar lista otra cosa: un plan que incluya la función, un componente en el servidor, un registro DNS en su registrador. El mensaje dice qué es y quién lo proporciona.
- **No se sabe el resultado.** El cambio se envió, pero su respuesta no llegó, por ejemplo porque se cortó la conexión. El panel no lo envía por segunda vez: vuelve a leer el estado actual y después le dice si el cambio se hizo. Use para ello **Comprobar de nuevo**, que solo lee.

:::warning
Cuando no se sabe un resultado, no repita el cambio desde otra pestaña u otro navegador. Espere primero a que **Comprobar de nuevo** muestre qué ocurrió.
:::

## Cómo continúa el trabajo {#resume}

Los trabajos largos, como instalar un componente, hacer una copia de seguridad o emitir un certificado, se ejecutan en el servidor y no en su navegador. Si cierra la página o pierde la conexión, el trabajo continúa. Cuando vuelve, la página muestra por dónde va. Una página en espera se mueve o le dice que usted no tiene que hacer nada; nunca hace falta recargarla para ver un resultado.

## Pedir ayuda {#asking}

Si no puede resolver un problema por su cuenta, escriba a quien indique el mensaje: a su proveedor si tiene una cuenta de cliente o de usuario; al administrador del servidor para todo lo que dependa del servidor. Envíele:

- la página y el dominio, el buzón o el componente de que se trata;
- la frase que muestra el mensaje y el código que aparece en **Detalles técnicos**;
- la hora a la que ocurrió.

Nunca envíe una contraseña ni una clave privada. CelikPanel no se las vuelve a mostrar nunca, y nadie las necesita para ayudarle.

## Cuando el propio panel no responde {#panel-not-answering}

Si no se puede acceder al panel o este dice que se está iniciando, sus sitios web, el correo, el DNS, las bases de datos y las tareas programadas siguen funcionando. Son servicios corrientes del servidor y no dependen del panel. El propio servidor renueva los certificados de los sitios web nuevos. Hay tres tipos que todavía necesitan a CelikPanel para renovarse: el certificado del propio panel, el del servidor de correo y los certificados antiguos de sitios web que no se han vuelto a emitir. No caducan de golpe, así que una interrupción corta no causa problemas. Inténtelo de nuevo en unos minutos. Si sigue sin poder acceder al panel, avise al administrador del servidor.
