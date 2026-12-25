---
id: dns-servers
title: DNS et serveurs associés
roles: [admin]
topics: [dns.servers, dns.infrastructure#infrastructure-zone]
keywords: [dns, serveur de noms, ns1, ns2, bind, powerdns, secondaire, sauvegarde, glue, bureau d’enregistrement, transfert de zone]
---

**DNS et serveurs associés** montre quel serveur répond pour vos noms et comment Internet les voit. Le DNS fonctionne avec BIND ou PowerDNS et continue de répondre quand le panneau est arrêté.

## Lire la page {#reading}

La carte du haut lit depuis Internet et indique **Pourquoi**, **Qui doit agir**, **Étape suivante** et **Puis**. **Vérifier maintenant** interroge à nouveau et ne modifie rien.

**Vos serveurs DNS** montre chaque serveur comme **Serveur DNS principal** (les modifications se font ici), **Serveur DNS secondaire** (garde une copie et répond aussi) ou **Serveur DNS unique**. « N’a pas pu être interrogé à l’instant » signifie inconnu, pas en panne : vérifiez à nouveau dans quelques minutes.

## Deux serveurs {#pair}

Le serveur DNS principal envoie ses domaines au secondaire par le transfert de zone standard, et le secondaire les sert seul ; aucun des deux n’a besoin du panneau de l’autre. Un secondaire est rattaché pendant la configuration du serveur avec un code d’adhésion (voir [Première configuration](guide:server-setup#join)). Un serveur PowerDNS configuré seul est associé sous **Avancé** ; un serveur BIND qui fonctionne déjà seul ne peut pas recevoir de secondaire de cette façon.

## Chez votre bureau d’enregistrement {#registrar}

« Une tâche chez votre bureau d’enregistrement » signifie qu’Internet ne voit pas encore vos serveurs de noms ou leurs enregistrements IP (glue). Saisissez chez votre bureau d’enregistrement les valeurs affichées par la carte. Le panneau s’en aperçoit de lui-même ; la publication peut prendre des heures chez certains bureaux d’enregistrement.

## Modifications faites en dehors du panneau {#outside}

« Modifié en dehors de CelikPanel » signifie que le DNS a été modifié directement sur le serveur, par exemple avec `rndc`. Le panneau conserve votre modification. Tant qu’elle reste, le panneau ne publie aucune modification DNS sur ce serveur ; rendre le DNS au panneau après une telle modification n’est pas encore possible.

## Avancé {#advanced}

**Avancé** contient le logiciel DNS (**Serveur DNS faisant autorité**), l’association, et **Connexions aux serveurs DNS** pour les panneaux qui publient des enregistrements ici. **Révoquer les modifications DNS** met fin à une telle connexion ; les zones existantes continuent d’être servies.

## Le nom propre au serveur {#infrastructure-zone}

La configuration crée une zone pour les noms propres au panneau : adresses des panneaux, serveurs de messagerie et serveurs de noms. Elle est marquée **Nom de ce serveur · DNS uniquement** et n’a ni site web ni boîtes mail. Les enregistrements marqués **Géré par la configuration du serveur** ne changent que par l’extension de la configuration ; les autres enregistrements sont à vous.
