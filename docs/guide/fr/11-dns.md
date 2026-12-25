---
id: dns
title: Le DNS de votre domaine
roles: [admin, reseller, customer]
topics: [domain.dns#records]
keywords: [dns, zone, enregistrement, enregistrement a, mx, txt, cname, serveur de noms, bureau d’enregistrement, dnssec, ds]
---

Le DNS indique à Internet où se trouvent votre site web et votre messagerie. La partie **Enregistrements DNS** de la section **Domaine et DNS** du domaine montre sa zone : la liste des enregistrements qui répondent pour ce nom.

## Où votre DNS est servi {#where}

Elle vous indique lequel de ces trois cas s’applique :

- **Servi par ce serveur.** Les enregistrements sont affichés et vous pouvez les modifier. Les modifications sont publiées dans le service DNS du serveur, et sur son deuxième serveur s’il y en a un.
- **Le DNS est géré chez votre fournisseur.** Le domaine utilise les serveurs de noms d’une autre entreprise. La page affiche les valeurs à y ajouter. Cette liste montre ce qui est nécessaire, elle ne prouve pas que c’est publié ; la carte **Connexion de ce domaine**, dans **Vue d’ensemble** et en haut de **Domaine et DNS**, vérifie les enregistrements publics.
- **Géré par une connexion DNS CelikPanel autorisée.** Un autre serveur CelikPanel détient la zone et publie vos modifications.

## Ajouter et supprimer des enregistrements {#records}

1. Cliquez sur **Ajouter un enregistrement**.
2. Choisissez le **Type** : `A`, `AAAA`, `CNAME`, `MX`, `TXT`, `NS` ou `SRV`.
3. Saisissez le **Nom** (`@` pour le domaine lui-même, `www` pour www.magaza.celikpanel.net), la **Valeur** et le **TTL**. `MX` et `SRV` demandent aussi une **Priorité**.
4. Cliquez sur **Enregistrer**.

Pour modifier un enregistrement, supprimez-le avec l’icône de corbeille et ajoutez-le à nouveau. **Actualiser les enregistrements** relit la zone.

Certains enregistrements ne peuvent pas être modifiés ici. Un enregistrement marqué comme géré dans **Serveur → DNS et serveurs associés** appartient à la configuration du serveur lui-même. Si votre forfait ne comprend pas la modification du DNS, les enregistrements sont affichés mais ne peuvent pas être modifiés ; votre hébergeur peut ajouter ce droit.

:::warning
Un enregistrement `A`, `MX` ou `NS` erroné peut rendre votre site web ou votre messagerie injoignable pendant toute la durée du TTL. Notez l’ancienne valeur avant de supprimer un enregistrement.
:::

## Faire pointer le domaine ici {#pointing}

Le domaine n’atteint ce serveur qu’une fois que vous l’avez réglé auprès de l’entreprise où vous l’avez acheté (le bureau d’enregistrement). La carte **Connexion de ce domaine**, dans **Vue d’ensemble** et en haut de **Domaine et DNS**, donne les valeurs exactes : les serveurs de noms pour la Voie A, ou les enregistrements d’adresse pour la Voie B. Voir [La vue d’ensemble](guide:domains-websites#overview).

## Ce que fait le propriétaire des serveurs DNS {#dns-owner}

L’administrateur du serveur gère le logiciel DNS (BIND ou PowerDNS), choisit les noms des serveurs de noms et relie un deuxième serveur, sous **Serveur → DNS et serveurs associés**. Le deuxième serveur copie votre zone par le transfert de zone standard ; vous n’avez rien à faire pour cela dans CelikPanel.

| La page indique | Qui doit agir | Que faire |
|---|---|---|
| La zone DNS n’est pas active | Vous ou l’administrateur | Cliquez sur **Activer la zone DNS**. |
| Les enregistrements n’ont pas été publiés | L’administrateur | Corrigez le problème du serveur DNS indiqué à côté, puis cliquez sur **Publier à nouveau le DNS**. |
| La configuration des serveurs de noms partagés n’est pas encore prête | L’administrateur | Terminez les serveurs de noms ; d’ici là, utilisez la Voie B. |

Il n’y a rien à recharger : une fois les enregistrements publiés, la page les montre.

## Signer la zone (DNSSEC) {#dnssec}

**Signer la zone** ajoute les signatures DNSSEC. La page affiche ensuite les valeurs DS à saisir chez votre bureau d’enregistrement. Saisissez-les en dernier, seulement quand les deux serveurs de noms servent la zone signée : un enregistrement DS saisi trop tôt ou de façon incorrecte rend le domaine injoignable pour les visiteurs dont les résolveurs vérifient DNSSEC. Si l’option n’est pas présente, votre forfait ne la comprend pas.
