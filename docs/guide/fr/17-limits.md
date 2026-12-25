---
id: limits
title: Limites et suspension
roles: [reseller, customer]
topics: []
keywords: [limite, quota, trafic, bande passante, disque, plein, suspendu, forfait, augmenter, 80 %, 100 %]
---

Votre forfait fixe ce que vous pouvez utiliser : domaines, boîtes mail, bases de données, espace disque et trafic mensuel. Ce chapitre explique ce qui se passe quand une limite est atteinte, qui doit agir et comment tout se rouvre. Rien n’est jamais supprimé à cause d’une limite.

## Où voir votre utilisation {#my-plan}

**Mon forfait**, sur le **Tableau de bord** et sous **Mon compte**, montre pour chaque limite ce qui est utilisé et ce qui est autorisé, l’espace disque réparti entre fichiers des sites, e-mails et bases de données, et le **Trafic de ce mois**. À 80 % et à 100 %, vous, votre hébergeur et l’administrateur recevez un avis sous **Avis sur le trafic et l’espace disque**.

## Trafic {#traffic}

Le trafic est ce que vos sites web envoient à leurs visiteurs pendant un mois civil. Il est compté toutes les 5 minutes ; un site peut donc dépasser la limite de ce qu’il envoie pendant ce temps.

Quand le trafic du mois est épuisé :

- seuls les sites web affichent « limite de trafic atteinte » ;
- la messagerie, les bases de données et l’accès aux fichiers continuent de fonctionner ;
- les sites web rouvrent d’eux-mêmes le 1er du mois prochain, ou quelques minutes après que votre hébergeur a augmenté la limite.

Si votre hébergeur est un revendeur, vos sites peuvent aussi fermer quand le trafic partagé du revendeur est épuisé ; l’avis l’indique.

## Espace disque {#disk}

L’espace disque utilisé compte les fichiers des sites, les e-mails et les bases de données ; il est mesuré toutes les quelques heures. Les sauvegardes ne sont pas comptées.

Quand l’espace disque est plein :

- rien de nouveau ne peut être créé : ni domaine, ni boîte mail, ni base de données, ni application, ni sauvegarde ou restauration manuelle ;
- les téléversements s’arrêtent : le gestionnaire de fichiers les refuse, le FTP et le SFTP passent en lecture seule (les téléchargements fonctionnent encore), et les sites PHP n’acceptent plus de fichier téléversé ;
- les sites web continuent de fonctionner, et les e-mails sont distribués tant que chaque boîte mail a de la place.

Qui doit agir : vous supprimez les fichiers, les e-mails ou les bases de données dont vous n’avez plus besoin, ou vous demandez un forfait plus grand. Tout se rouvre de lui-même après la prochaine mesure sous la limite, en quelques heures.

Si l’utilisation reste au-dessus de la limite, un avis vous avertit après 5 jours, et l’abonnement est suspendu après 7 jours.

## Quand votre abonnement est suspendu {#suspended}

Un abonnement suspendu n’affiche qu’un seul écran après la connexion : **Votre abonnement est suspendu**. Vos sites web, votre messagerie, vos bases de données et les autres services sont désactivés. Rien n’a été supprimé.

L’écran vous indique :

- **Pourquoi :** le motif écrit par votre hébergeur, ou le fait que l’espace disque a dépassé la limite pendant 7 jours, ou que la date de fin de l’abonnement est passée ;
- **Qui peut changer cela :** votre revendeur ou l’administrateur du serveur ;
- **Que faire :** contactez-le et demandez-lui de réactiver l’abonnement ;
- **Suite des opérations :** après la réactivation, reconnectez-vous ou rechargez la page.

Une suspension due à l’espace disque prend fin d’elle-même quand une mesure est sous la limite. Votre hébergeur augmente la limite, ou réactive l’abonnement pour vous donner 7 jours de plus afin de libérer de l’espace.

## Résumé {#summary}

| Atteint | Ce qui s’arrête | Se rouvre |
|---|---|---|
| Trafic 100 % | Seulement les sites web | Le 1er, ou quelques minutes après l’augmentation de la limite |
| Espace disque 100 % | Nouveaux éléments et téléversements | De lui-même, quelques heures après le retour sous la limite |
| Espace disque au-dessus de la limite pendant 7 jours | Tous les services (suspension) | Quand l’utilisation est sous la limite, ou quand votre hébergeur réactive l’abonnement |
| Boîte mail pleine | Les nouveaux e-mails pour cette boîte mail | Dès qu’il y a de la place ([détails](guide:mail#full)) |
