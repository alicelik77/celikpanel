---
id: customers
title: Clientes y suscripciones
roles: [admin, reseller]
topics: [users]
keywords: [cuenta, cliente, revendedor, invitación, suspender, bloquear, transferir, eliminar, entrar como]
---

**Usuarios** contiene las cuentas que usted gestiona: revendedores y clientes para el administrador, clientes para un revendedor.

## Crear una cuenta {#create}

Pulse **Añadir cuenta**, rellene **Nombre de usuario**, **Correo** y **Rol**, y una **Contraseña**, o marque **Enviar una invitación en lugar de establecer una contraseña** (válida durante 7 días). **Permisos** empieza en **Ilimitado**; elija allí un plan o permisos personalizados (consulte [Planes y permisos](guide:plans-rights#plans)). Pulse **Crear**.

## Bloquear o suspender {#suspend}

| Botón | Qué se detiene |
|---|---|
| **Bloquear el inicio de sesión** | Solo el inicio de sesión. Los sitios y el correo siguen funcionando. |
| **Suspender servicios** | Los sitios muestran que están suspendidos; el correo se retiene para que los remitentes vuelvan a intentarlo; se detienen el acceso a los buzones, las bases de datos, la VPN, las tareas programadas y el acceso a archivos. |

Al suspender se pide un motivo, que el propietario ve, y al suspender a un revendedor se suspende también a sus clientes. No se elimina nada; **Reanudar servicios** restablece exactamente lo que estaba en funcionamiento. También suspenden una fecha de fin o 7 días por encima del límite de disco; la suspensión por disco termina por sí sola al bajar del límite.

## Transferir una suscripción {#transfer}

**Transferir una suscripción**: elija el **Nuevo propietario**, **Revisar la transferencia** y después **Transferir**. Deje activado **Cambiar todas las contraseñas y claves** para que el propietario anterior no conserve ningún acceso. Antes se comprueban los permisos y el cupo de quien la recibe.

El administrador transfiere entre cualesquiera cuentas; un revendedor, entre sus propios clientes. Lo que un cliente envía con **Pedir una transferencia** llega a **Solicitudes de transferencia**.

## Eliminar {#delete}

**Eliminar** funciona solo cuando la cuenta ya no contiene nada activo; de lo contrario, el panel indica lo que queda. La pestaña **Eliminables** enumera las suscripciones suspendidas y lo que todavía contienen. Elimine primero sus dominios y bases de datos.

:::warning
La eliminación de un dominio no se puede deshacer. Haga antes una copia de seguridad o, en su lugar, suspenda la cuenta.
:::

**Entrar como** abre el panel como ese cliente, para ver juntos un problema. El registro de auditoría lo anota con ambos nombres.

**Cambiar nombre de usuario** da al cliente un nombre nuevo para iniciar sesión. El nombre anterior ya no permite iniciar sesión, y las sesiones abiertas del cliente se cierran; comuníquele su nuevo nombre de usuario.
