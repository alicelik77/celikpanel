---
id: vpn
title: VPN: acceso seguro al servidor
roles: [admin, reseller, customer]
topics: [vpn]
keywords: [vpn, wireguard, dispositivo, portátil, teléfono, móvil, túnel, qr]
---

**VPN** da a un portátil o a un teléfono una conexión segura a través de la VPN WireGuard integrada en el servidor.

## Activarla (administrador) {#server}

1. Instale WireGuard con **Instalar WireGuard** o desde **Componentes**.
2. Pulse **Iniciar el servidor VPN**.
3. El servidor debe aceptar el puerto UDP 51820. Si su proveedor de alojamiento tiene su propio cortafuegos, abra ese puerto también allí.

La pestaña **Política del servidor** muestra los ajustes fijos; no se pueden editar.

## Añadir un dispositivo {#devices}

Cada dispositivo pertenece a una suscripción cuyo plan incluye VPN.

1. En **Dispositivos**, pulse **Añadir un dispositivo**, elija la suscripción y escriba un nombre, como `work-laptop`.
2. Pulse **Crear configuración**.
3. Escanee el código QR en la aplicación WireGuard, o pulse **Descargar .conf** e importe el archivo.
4. Pulse **La he guardado: cerrar**.

:::warning
La configuración se muestra una sola vez y su clave privada no se guarda. Si se pierde, quite el dispositivo y añádalo de nuevo.
:::

Al quitar un dispositivo, su acceso se corta al momento.

## Si algo no coincide {#sync}

La lista de dispositivos muestra por separado el estado deseado y el estado aplicado, de modo que un cambio que falló sigue a la vista. **Volver a sincronizar de forma segura**, del administrador, aplica de nuevo a WireGuard el estado deseado. Si la VPN no forma parte de su plan, la página lo indica; su proveedor puede añadirla.
