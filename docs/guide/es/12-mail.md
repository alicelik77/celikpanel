---
id: mail
title: Correo y correo web
roles: [admin, reseller, customer]
topics: [domain.mail#mailboxes]
keywords: [correo, buzón, cuota, lleno, reenviar, reenvío, correo web, webmail, roundcube, imap, smtp, outlook, thunderbird, fuera de la oficina, respuesta automática, catch-all, virus, adjunto]
---

Los buzones pertenecen a un dominio. Abra el dominio y después su sección **Correo**. La sección aparece cuando el servidor tiene un servicio de correo. Si su plan no incluye correo, se muestra atenuada e indica quién puede añadirlo.

## Buzones {#mailboxes}

En **Cuentas**, pulse **Crear dirección**:

1. Escriba el **Nombre de usuario**, la parte que va antes de `@`.
2. Elija una **Contraseña**.
3. Escriba el tamaño del buzón en GB en **Tamaño máximo**; el valor inicial es 1 GB. Con **Sin límite**, el buzón puede crecer hasta llenar el disco del servidor.
4. Pulse **Crear**.

Cada fila muestra cuánto del buzón está **En uso** y su **Tamaño máximo**. Al lado puede cambiar la contraseña (8 caracteres o más), **Cambiar el tamaño máximo**, establecer una respuesta automática o eliminar el buzón.

## Cuando un buzón se llena {#full}

- Al **90%**, el buzón recibe un único mensaje de advertencia, en inglés y en turco.
- Al **100%**, se rechaza el correo nuevo y los remitentes reciben una devolución de “buzón lleno”. No se pierde nada de lo que ya está en el buzón.

Quién actúa: el propietario del buzón elimina correo antiguo, o usted aumenta su tamaño con **Cambiar el tamaño máximo**. El correo se vuelve a aceptar al momento. De esto se encarga el propio servidor de correo, también cuando el panel está detenido.

Si la sección Correo dice que el complemento de cuotas de Dovecot no está activado, los tamaños quedan registrados pero todavía no se imponen; el administrador lo activa.

## Reenvío {#forwarding}

En **Reenvío**, pulse **Añadir reenvío**, escriba la **Dirección reenviada**, escriba una o varias direcciones en **Reenviar a** (una por línea, o separadas por espacios, comas o puntos y comas; también puede pegar una lista) y pulse **Guardar**. Antes de guardar, el formulario dice en una frase adónde irá el correo. Una dirección se puede reenviar a 20 direcciones como máximo. Para añadir o quitar direcciones más adelante, pulse **Cambiar…** en su fila.

Cuando la dirección reenviada es también un buzón, **Conservarlo también en el buzón** está marcado: el correo se queda en el buzón y va además a las otras direcciones. Si lo desmarca, el buzón deja de recibir correo, y el formulario lo advierte antes de guardar. El menú **Más** de un buzón tiene **Reenviar…**, que abre el mismo formulario para ese buzón, y la fila del buzón indica adónde se reenvía su correo. Cuando se elimina un buzón, su reenvío se conserva: su correo sigue yendo a las otras direcciones hasta que usted elimine el reenvío.

En **Ajustes**, la **Dirección comodín (catch-all)** entrega en un solo buzón el correo enviado a cualquier nombre desconocido de su dominio. También recoge spam.

## Respuesta automática {#autoreply}

Abra la **Respuesta automática** del buzón, marque **Respuesta automática activada**, escriba el **Asunto** y el **Mensaje**, indique si lo desea un **Primer día** y un **Último día**, y pulse **Guardar**. El propio servidor de correo envía la respuesta, a cada remitente como máximo una vez en el número de días que usted establezca, y nunca a listas de correo.

## Correo web {#webmail}

El cuadro **Correo web** de la sección Correo contiene **Abrir el correo web**. Inicie sesión con la dirección de correo completa y la contraseña del buzón; no hace falta una cuenta del panel. Si dice que el correo web todavía no está disponible en este servidor, el administrador instala Roundcube. El panel asigna después por sí solo una dirección al correo web, como `mail.magaza.celikpanel.net`; el administrador puede cambiarla.

## Ajustes para los programas de correo {#mail-programs}

**Ajustes** muestra **Configuración del programa de correo** para Thunderbird, Outlook, Apple Mail o un teléfono. Para `magaza.celikpanel.net`, los valores son:

| | Servidor | Puerto | Seguridad |
|---|---|---|---|
| Entrante (IMAP) | `mail.magaza.celikpanel.net` | 993 | SSL/TLS |
| Entrante (POP3) | `mail.magaza.celikpanel.net` | 995 | SSL/TLS |
| Saliente (SMTP) | `mail.magaza.celikpanel.net` | 587 | STARTTLS |

El **Nombre de usuario** es siempre la dirección de correo completa, como `bilgi@magaza.celikpanel.net`, con la contraseña del buzón. El servidor de correo saliente necesita los mismos datos de acceso.

## Correo que acaba en spam {#authentication}

**Autenticación** muestra SPF, DKIM y DMARC: registros que demuestran que su correo es auténtico. Cuando el DNS lo publica este servidor, se publican por usted. Cuando está en otro proveedor, copie los registros que se muestran y añádalos allí.

**Estado de la entrega del correo**, en la misma pestaña, comprueba todas las direcciones desde las que el servidor envía correo, IPv4 e IPv6 por separado. El nombre inverso de la dirección debe ser el nombre del servidor de correo, y ese nombre debe llevar de vuelta a la dirección; de lo contrario, Gmail rechaza el correo enviado desde ella. La tarjeta dice qué dirección es incorrecta, qué hay ahora y qué debe haber:

- **Nombre inverso:** solo puede cambiarlo el proveedor de alojamiento. Copie la dirección y el nombre de la tarjeta y establézcalos en el panel de control del proveedor. Algunos proveedores aceptan el nombre solo cuando ya lleva a la dirección: primero el registro que falta y después el nombre inverso.
- **Falta el registro AAAA:** en la zona DNS que preparó la configuración del servidor, CelikPanel añade este registro una vez por sí solo y no lo repone si usted lo quita. Cuando la zona está en este servidor y el registro sigue faltando, un administrador pulsa **Añadir el registro AAAA**; cuando el DNS está en otro lugar, copie el registro y añádalo donde gestiona el DNS. Un registro que ya existe no se cambia.

## Correo con virus {#viruses}

Cuando el servidor tiene un antivirus, se analizan todos los mensajes entrantes, salientes y entre buzones, con sus archivos adjuntos; no hay nada que activar ni desactivar. Un mensaje con virus no se acepta:

- uno enviado a usted se rechaza en la entrada y no llega a su buzón;
- si usted envía un archivo infectado, su programa de correo le dice que el servidor rechazó el mensaje;
- su sitio también envía el correo con la contraseña de un buzón (puerto 587 o 465), así que recibe el aviso de que el servidor rechazó el mensaje;
- el correo que crea el propio servidor, como una respuesta automática, no se entrega si lleva un virus y aparece como **Descartado** en la consulta de entregas.

El interior de un archivo comprimido protegido con contraseña no se puede analizar. No abra un adjunto que no esperaba, aunque venga de alguien que conoce.

## Copiar el correo de otro proveedor {#copy}

Cuando su correo todavía está en otro proveedor, este servidor puede copiar los mensajes de cada uno de esos buzones en el buzón de la misma dirección aquí. El servidor anterior solo se lee: allí no se elimina ni se cambia nada, ni siquiera se marca como leído. Necesita la contraseña de cada buzón en el proveedor anterior.

1. En **Cuentas**, pulse **Copiar correo de otro servidor…**.
2. Escriba el **Nombre del servidor de correo del proveedor anterior**, tal como aparece en sus ajustes de correo, por ejemplo `imap.example.com`, y pulse **Siguiente**. Se usa el puerto 993.
3. Cada buzón del dominio tiene una línea. Escriba la **Contraseña en el servidor anterior**. **Añadir un buzón** añade una dirección que aún no existe aquí; **Pegar líneas** admite muchas a la vez, una `address password` (dirección y contraseña) por línea, y no conserva el texto pegado.
4. Pulse **Comprobar**. Cada línea dice si el servidor anterior aceptó el inicio de sesión, cuántas carpetas y mensajes tiene y si caben en el buzón de aquí. El correo que llegó a un buzón de aquí por otra vía (no copiado con esta herramienta) no se reconoce y puede aparecer dos veces.
5. La ventana nombra los buzones que va a crear antes aquí, con la misma contraseña. Lea **Antes de empezar** y después pulse **Empezar a copiar**.

Puede cerrar la ventana o el navegador: la copia continúa, con dos buzones a la vez, y la sección Correo muestra por dónde va. **Detener** la termina; lo que ya se copió se conserva. El correo que llegue al servidor anterior mientras se ejecuta una copia puede quedar para la copia siguiente.

La primera copia de un buzón no elimina nada aquí. Al copiar de nuevo, el buzón se actualiza para coincidir con el anterior: los mensajes eliminados en el servidor anterior desde la última copia se eliminan también aquí. El correo que llegó aquí directamente y lo que usted hizo aquí (leer, ordenar en carpetas, eliminar) se deja como está: un mensaje que eliminó aquí sigue eliminado. Como copiar de nuevo también elimina, la ventana nombra los buzones que ya se copiaron antes y le pide que lo confirme con **Entendido, copiar de nuevo** antes de empezar; sin esa respuesta, el servidor no inicia la copia de esos buzones.

:::warning
Hasta que termine la última copia, no vacíe el buzón anterior por estar ya copiado: al copiar de nuevo, esos mensajes se eliminarían también aquí.
:::

Después:

1. Cambie el DNS del dominio (su registro MX) a este servidor. Desde entonces, el correo nuevo llega aquí.
2. Al cabo de unos días, pulse **Copiar de nuevo**. Solo se copia lo que llegó entretanto al servidor anterior: el correo que esta herramienta ya copió no se copia otra vez, y lo que se eliminó allí desde entonces se elimina también aquí. Confirme cuando la ventana lo pregunte. Las contraseñas se piden de nuevo, porque nunca se guardan.
3. Conserve la cuenta anterior dos semanas más antes de cerrarla.

Cuando una línea no puede continuar, dice por qué y quién actúa. Una contraseña incorrecta o un certificado emitido para otros nombres le corresponde corregirlos a usted; un buzón demasiado pequeño necesita un tamaño mayor; una copia interrumpida se inicia de nuevo y continúa desde donde estaba.

## Copias nocturnas del correo {#copies}

Cada buzón se copia todas las noches por sí solo, y un mensaje eliminado se puede recuperar: consulte [Copias nocturnas del correo](guide:mail-backups#nightly).
