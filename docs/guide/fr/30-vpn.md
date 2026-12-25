---
id: vpn
title: VPN : un accès sécurisé au serveur
roles: [admin, reseller, customer]
topics: [vpn]
keywords: [vpn, wireguard, appareil, ordinateur portable, téléphone, tunnel, qr]
---

**VPN** donne à un ordinateur portable ou à un téléphone une connexion sécurisée par le VPN WireGuard intégré au serveur.

## L’activer (administrateur) {#server}

1. Installez WireGuard avec **Installer WireGuard**, ou depuis **Composants**.
2. Cliquez sur **Démarrer le serveur VPN**.
3. Le serveur doit accepter le port UDP 51820. Si votre hébergeur a son propre pare-feu, ouvrez-y aussi ce port.

L’onglet **Politique du serveur** montre les réglages fixes ; ils ne peuvent pas être modifiés.

## Ajouter un appareil {#devices}

Chaque appareil appartient à un abonnement dont le forfait comprend le VPN.

1. Dans **Appareils**, cliquez sur **Ajouter un appareil**, choisissez l’abonnement et saisissez un nom, comme `work-laptop`.
2. Cliquez sur **Créer la configuration**.
3. Scannez le code QR dans l’application WireGuard, ou cliquez sur **Télécharger le .conf** et importez le fichier.
4. Cliquez sur **Je l’ai enregistrée — fermer**.

:::warning
La configuration n’est affichée qu’une fois et sa clé privée n’est pas conservée. Si elle est perdue, retirez l’appareil et ajoutez-le à nouveau.
:::

Le retrait d’un appareil coupe aussitôt son accès.

## Si quelque chose ne correspond pas {#sync}

La liste des appareils montre séparément l’état souhaité et l’état appliqué ; une modification en échec reste donc visible. **Resynchroniser en toute sécurité**, réservé à l’administrateur, applique à nouveau l’état souhaité à WireGuard. Si le VPN ne fait pas partie de votre forfait, la page l’indique ; votre hébergeur peut l’ajouter.
