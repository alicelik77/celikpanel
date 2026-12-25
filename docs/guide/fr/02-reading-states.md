---
id: reading-states
title: Comprendre un état et obtenir de l’aide
roles: [admin, reseller, customer]
topics: [states]
keywords: [erreur, problème, attente, réessayer, vérifier à nouveau, inconnu, bloqué, échec, assistance]
---

Quand quelque chose demande votre attention, chaque écran de CelikPanel vous dit les quatre mêmes choses : le motif, qui doit agir, l’étape suivante et la façon dont le travail reprend ensuite. Ce chapitre montre comment les lire, pour savoir s’il faut attendre, agir ou demander à quelqu’un.

## Vérification en cours, vérification impossible, réponse connue {#three-states}

Tout ce qu’un écran lit sur le serveur est montré de l’une de ces trois façons, et elles ne se ressemblent jamais.

| Vous voyez | Cela signifie | Que faire |
|---|---|---|
| Un petit indicateur qui tourne et une phrase qui se termine par « … » | Le panneau interroge le serveur en ce moment. Tout se passe normalement. | Attendez un instant. |
| Un avis jaune avec **Réessayer** | Le panneau n’a pas pu lire la réponse. Cela ne signifie pas que la chose est absente ou en panne, et rien n’a été modifié. | Cliquez sur **Réessayer**. Si cela se répète, voyez [Quand le panneau lui-même ne répond pas](#panel-not-answering). |
| La réponse elle-même | Le serveur a répondu. C’est seulement maintenant que l’écran indique « aucun », « désactivé », « vide » ou un nombre. | Lisez-la, et agissez si vous le souhaitez. |

## Ce qu’un problème vous dit {#problem}

Un message qui vous arrête se trouve en haut de ce qu’il bloque. Lisez-le dans cet ordre :

1. **Ce qui ne va pas**, en une phrase simple, avec le nom du domaine, de la boîte mail ou du composant.
2. **Qui doit agir.** Ce peut être vous, l’administrateur du serveur, votre hébergeur, un fournisseur DNS ou un bureau d’enregistrement, ou le propriétaire d’un autre serveur.
3. **L’étape suivante**, aussi concrète que le panneau peut la rendre. Quand le panneau peut faire l’étape lui-même, un bouton se trouve à côté de la phrase.
4. **Suite des opérations** : le panneau vérifie à nouveau de lui-même, vous cliquez sur un bouton comme **Vérifier à nouveau**, ou il n’y a plus rien à faire.

Quand un bouton n’est pas utilisable, le motif est écrit à côté. Le code interne d’un problème reste sous **Détails techniques** ; vous n’en avez besoin que pour demander de l’aide à quelqu’un.

## Échec, attente ou résultat inconnu {#failed-waiting-unknown}

Le panneau distingue trois situations, car chacune attend de vous quelque chose de différent.

- **C’est un échec.** Le serveur a essayé et cela n’a pas fonctionné. Le message dit ce qui a été essayé et ce qui est en place maintenant, en général l’état précédent. Corrigez la cause indiquée par le message, puis réessayez.
- **Quelque chose est nécessaire d’abord.** Rien n’a été essayé, car quelque chose doit être prêt avant : un forfait qui comprend la fonction, un composant sur le serveur, un enregistrement DNS chez votre bureau d’enregistrement. Le message nomme cette chose et la personne qui la fournit.
- **Le résultat n’est pas connu.** La modification a été envoyée, mais sa réponse n’est pas arrivée, par exemple parce que la connexion a été coupée. Le panneau ne l’envoie pas une deuxième fois. Il relit l’état actuel, puis vous dit si la modification a été faite. Utilisez pour cela **Vérifier à nouveau** ; ce bouton ne fait que lire.

:::warning
Quand un résultat n’est pas connu, ne répétez pas la modification depuis un autre onglet ou navigateur. Attendez d’abord que **Vérifier à nouveau** montre ce qui s’est passé.
:::

## Comment le travail continue {#resume}

Les tâches longues, comme l’installation d’un composant, une sauvegarde ou l’émission d’un certificat, s’exécutent sur le serveur et non dans votre navigateur. Si vous fermez la page ou perdez la connexion, la tâche continue. À votre retour, la page montre où elle en est. Une page qui attend bouge ou dit que vous n’avez rien à faire ; vous n’avez jamais besoin de recharger la page pour voir un résultat.

## Demander de l’aide {#asking}

Si vous ne pouvez pas résoudre un problème vous-même, écrivez à la personne que nomme le message : votre hébergeur pour un compte de client ou d’utilisateur, l’administrateur du serveur pour tout ce qui concerne le serveur. Envoyez-lui :

- la page et le domaine, la boîte mail ou le composant concerné ;
- la phrase du message et le code sous **Détails techniques** ;
- l’heure à laquelle cela s’est produit.

N’envoyez jamais un mot de passe ni une clé privée. CelikPanel ne vous les montre plus jamais, et personne n’en a besoin pour vous aider.

## Quand le panneau lui-même ne répond pas {#panel-not-answering}

Si le panneau est injoignable ou indique qu’il démarre, vos sites web, votre messagerie, votre DNS, vos bases de données et vos tâches planifiées continuent de fonctionner. Ce sont des services ordinaires du serveur, qui ne dépendent pas du panneau. Les certificats des nouveaux sites web sont renouvelés par le serveur lui-même. Trois types ont encore besoin de CelikPanel pour être renouvelés : le certificat du panneau lui-même, celui du serveur de messagerie et les anciens certificats de sites web qui n’ont pas été réémis. Ils n’expirent pas aussitôt ; une courte interruption est donc sans conséquence. Réessayez dans quelques minutes. Si le panneau reste injoignable, prévenez l’administrateur du serveur.
