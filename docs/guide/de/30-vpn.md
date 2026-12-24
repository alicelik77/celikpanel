---
id: vpn
title: VPN: sicherer Zugang zum Server
roles: [admin, reseller, customer]
topics: [vpn]
keywords: [vpn, wireguard, Gerät, Laptop, Telefon, Tunnel, QR]
---

**VPN** gibt einem Laptop oder Telefon über das im Server integrierte WireGuard-VPN eine sichere Verbindung.

## Einschalten (Administrator) {#server}

1. Installieren Sie WireGuard mit **WireGuard installieren** oder unter **Komponenten**.
2. Klicken Sie auf **VPN-Server starten**.
3. Der Server muss UDP-Port 51820 annehmen. Hat Ihr Hosting-Anbieter eine eigene Firewall, öffnen Sie diesen Port auch dort.

Der Reiter **Serverrichtlinie** zeigt die festen Einstellungen; sie können nicht bearbeitet werden.

## Ein Gerät hinzufügen {#devices}

Jedes Gerät gehört zu einem Abonnement, dessen Tarif VPN enthält.

1. Klicken Sie unter **Geräte** auf **Gerät hinzufügen**, wählen Sie das Abonnement und geben Sie einen Namen ein, etwa `work-laptop`.
2. Klicken Sie auf **Konfiguration erstellen**.
3. Scannen Sie den QR-Code in der WireGuard-App oder klicken Sie auf **.conf herunterladen** und importieren Sie die Datei.
4. Klicken Sie auf **Gespeichert – schließen**.

:::warning
Die Konfiguration wird nur einmal angezeigt, und ihr privater Schlüssel wird nicht gespeichert. Geht sie verloren, entfernen Sie das Gerät und fügen Sie es neu hinzu.
:::

Wird ein Gerät entfernt, endet sein Zugang sofort.

## Wenn etwas nicht übereinstimmt {#sync}

Die Geräteliste zeigt den Soll-Zustand und den angewendeten Zustand getrennt; so bleibt eine fehlgeschlagene Änderung sichtbar. **Sicher neu abgleichen** beim Administrator wendet den Soll-Zustand erneut auf WireGuard an. Ist VPN nicht in Ihrem Tarif enthalten, steht das auf der Seite; Ihr Anbieter kann es hinzufügen.
