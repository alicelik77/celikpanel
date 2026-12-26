---
id: vpn
title: VPN: acceso seguro al servidor
roles: [admin, reseller, customer]
topics: [vpn]
keywords: [vpn, wireguard, dispositivo, portátil, teléfono, móvil, túnel, qr]
---

**VPN** lets a phone or a computer go online through this server, encrypted. It runs on WireGuard.

## Activarla (administrador) {#server}

1. If the page says that this server has no VPN yet, press **Install WireGuard**.
2. If it says that the VPN is not running, press **Start VPN server**.
3. El servidor debe aceptar el puerto UDP 51820. Si su proveedor de alojamiento tiene su propio cortafuegos, abra ese puerto también allí.

## Añadir un dispositivo {#devices}

1. Under **Add a device**, type a name, such as `work laptop`. If you can add devices for several subscriptions, choose who it is for.
2. Press **Add the device**. A window with three steps opens: **Phone** with a code to scan, **Computer** with a file to download.
3. Follow the steps. When the device connects, the window says **Connected**.
4. Press **I installed it, close**.

A device belongs to a subscription with VPN access. When the administrator adds a device for a subscription without it, the access is given together with the device, and the page says so beside the button. Access that was stopped or ran out is given again only after a question.

:::warning
The settings are shown only once and are secret. If you miss them, remove the device and add it again.
:::

**Remove** cuts the device's access at once.

## Si algo no coincide {#sync}

The list says for each device whether it is connected now, when it last connected and how much it used. If a device could not be added or removed, the list says so at that device, with **Retry** beside it. **Technical details**, for the administrator, holds the connection address, the VPN network, the server's public key and **Sync the device list with the server**.

If you have no VPN access, the page says so; your provider can give it.
