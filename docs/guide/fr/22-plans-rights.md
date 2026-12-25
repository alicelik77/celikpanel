---
id: plans-rights
title: Forfaits, droits et ce qui est proposé
roles: [admin, reseller]
topics: [store]
keywords: [forfait, droits, autorisations, quota, limite, illimité, quota global, disque, trafic, proposer, boutique]
---

Ce qu’un compte peut utiliser dépend de quatre niveaux : ce qui est installé, ce que propose l’administrateur, ce qu’a le revendeur et ce qu’a le compte. C’est le serveur qui fait respecter cela ; les écrans masquent ce qu’un compte ne peut pas utiliser.

## Droits {#rights}

- **Quantités :** clients (pour un revendeur), domaines, bases de données, boîtes mail, espace disque et trafic mensuel. `0` signifie **Illimité**.
- **Autorisations :** par exemple **Modifier les enregistrements DNS**, **Ligne de commande (SSH)**, **VPN**.
- **Logiciels :** versions de PHP et de Node.js, moteurs de base de données, webmail, applications.

Retirer un droit laisse en place ce qui fonctionne déjà ; rien de nouveau de ce type ne peut être créé.

## Proposés {#offered}

Dans **Utilisateurs**, l’onglet **Proposés** de l’administrateur marque chaque autorisation et chaque programme installé comme **Proposée** ou **Masqué**. Les applications comme WordPress se trouvent sous **Applications (programme d’installation d’applications)**. Les forfaits intégrés **Illimité** suivent aussitôt.

## Forfaits {#plans}

**Forfaits client** et, pour l’administrateur, **Forfaits revendeur** : **Ajouter un forfait**, donnez un **Nom du forfait**, réglez ses parties, puis **Enregistrer**. Une modification qui retire quelque chose montre d’abord les comptes qui suivent le forfait. **Illimité** et **Revendeur illimité** sont intégrés et ne peuvent pas être modifiés.

Le panneau est fourni avec six **forfaits prêts à l’emploi** que vous pouvez utiliser, modifier, renommer ou supprimer : **Starter**, **Standard** et **Pro** pour les clients, **Revendeur Starter**, **Revendeur Standard** et **Revendeur Pro** pour les revendeurs. Tant que la liste en marque un comme **Prêt**, il donne tout ce qui est proposé, y compris ce que vous installerez plus tard, sauf SSH, le VPN, les sites proxy, les applications Python, les propres programmes du compte et les applications d’IA et d’automatisation. Votre premier **Enregistrer** en fait un forfait ordinaire avec les cases cochées que vous voyez. Un forfait supprimé ne revient pas.

**Droits**, sur la ligne d’un compte, propose **Illimité**, **Un forfait** ou **Personnalisé**. Changer un élément pour un compte qui suit un forfait le rend **Personnalisé**, après une question. **Date de fin** suspend l’abonnement ce jour-là.

## En tant que revendeur {#reseller}

- Vous pouvez seulement restreindre. Les éléments en dehors de vos droits sont grisés ; l’administrateur peut les ajouter.
- **Illimité**, pour votre client, signifie tout ce que contiennent vos propres droits.
- Votre **Quota global** plafonne ce que tous vos clients utilisent réellement ensemble, quoi qu’attribuent vos forfaits. **Mon forfait** montre **Votre quota global de revendeur**, avec un avis à 80 % et à 100 %.

## Utilisation réelle {#usage}

**Mon forfait** montre chaque mesure. L’espace disque compte les fichiers des sites, les e-mails et les bases de données ; le trafic est compté par mois, avec quelques minutes de retard.

| À la limite | Ce qui se passe |
|---|---|
| Une quantité | Les nouveaux éléments de ce type sont refusés. |
| Trafic | Seuls les sites web s’arrêtent, jusqu’au 1er ou jusqu’à l’augmentation de la limite. La messagerie et les fichiers continuent de fonctionner. |
| Espace disque | Rien de nouveau n’est créé et les téléversements s’arrêtent. Après 7 jours, l’abonnement est suspendu ; il se rouvre de lui-même une fois sous la limite. |

Les avis à 80 % et à 100 % parviennent au client, à son revendeur et à l’administrateur.

## Boutique {#store}

**Boutique** accorde des droits sur des produits à un abonnement avec **Accorder l’accès** et **Retirer l’accès** ; elle n’installe rien. Dans **Gestion du catalogue**, l’administrateur propose les **Applications d’IA et d’automatisation** après avoir lu leurs risques.
