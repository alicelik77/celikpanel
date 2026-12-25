---
id: mail-backups
title: Sauvegardes des e-mails
roles: [admin, reseller, customer]
topics: [mail-backups#nightly]
keywords: [copie nocturne, message supprimé, récupérer, restaurer des e-mails, restic, copie distante des e-mails]
---

Les sauvegardes d’une boîte mail sont distinctes de celles du site : des copies nocturnes sur ce serveur et, une fois que vous l’avez activée, une copie à un emplacement extérieur. Les deux se trouvent dans la section **Messagerie** du domaine, sous **Sauvegardes des e-mails**.

## Copies nocturnes des e-mails {#nightly}

Chaque boîte mail est copiée une fois par nuit d’elle-même, à partir de 02:30 environ, heure du serveur, une boîte mail après l’autre. Il n’y a rien à activer. Les 14 dernières nuits sont conservées ; l’administrateur peut choisir de 3 à 60 dans **Sauvegardes des e-mails** du menu Serveur. Les e-mails continuent d’arriver pendant une copie.

:::warning
Les copies sont sur le même serveur et le même disque que les e-mails. Un message supprimé peut être récupéré ; si le disque est perdu, les e-mails et ces copies sont perdus ensemble. Pour vous en protéger, [envoyez aussi une copie vers un autre emplacement](#mail-remote).
:::

Une copie contient tous les messages de tous les dossiers, les filtres, les paramètres de la boîte mail ici (mot de passe sous forme de hachage, taille, transfert, réponse automatique d’absence) et, quand le webmail est installé, ses contacts et ses paramètres. Les copies ne comptent pas dans le forfait. Un message encore présent dans la boîte mail n’occupe pas deux fois de la place ; la place d’un message supprimé n’est libérée que lorsque la dernière copie qui le contient disparaît.

Dans la section **Messagerie** du domaine, **Sauvegardes des e-mails** montre pour chaque boîte mail le nombre de copies, la plus récente et la plus ancienne, et la place qu’elles occupent. **Sauvegarder maintenant** crée aussitôt une copie de plus de chaque boîte mail du domaine. Les trois plus récentes créées ainsi sont conservées en plus de celles des nuits. Une boîte mail copiée de cette façon peut l’être à nouveau avec le bouton après une heure.

Quand une boîte mail n’a pas pu être copiée, sa ligne dit pourquoi, qui doit agir et quand un nouvel essai a lieu ; les copies antérieures restent. Quand il reste moins de 2 Go d’espace disque libre, ou que le disque n’a presque plus de numéros de fichier, aucune copie n’est faite, car la messagerie s’arrêterait : les copies les plus anciennes sont supprimées en premier, et les trois plus récentes de chaque boîte mail restent. Le disque est contrôlé toutes les heures. Si cela ne suffit pas, l’administrateur trouve le bouton **Supprimer toutes les copies sauf la plus récente…** dans **Sauvegardes des e-mails** tant que le disque est presque plein. Supprimer seulement des e-mails ne libère pas de place tant qu’une copie les contient encore.

Quand une boîte mail ou un domaine est supprimé, ses copies nocturnes sont conservées 30 jours comme ses e-mails, dans **Maintenance**, **Restes de suppressions**.

## Une copie distante des e-mails {#mail-remote}

Dans **Sauvegardes des e-mails**, cliquez sur **Ajouter un emplacement distant…**, cochez **Envoyer une copie des e-mails de ce domaine vers un emplacement distant**, choisissez l’emplacement et le nombre de copies à garder, puis enregistrez. Les emplacements sont les mêmes que pour [les sauvegardes du site](guide:backups#remote). L’administrateur peut l’activer pour tous les domaines, dans **Sauvegardes des e-mails** du menu Serveur.

Une fois par jour, après la nuit, la copie nocturne la plus récente de chaque boîte mail est envoyée, une boîte mail après l’autre. La première fois, tout est envoyé ; ensuite, seulement ce qui est nouveau. **Envoyer maintenant** le fait aussitôt.

:::warning
Les copies sont chiffrées avec la phrase secrète de l’emplacement avant de quitter ce serveur. Sans elle, personne ne peut les ouvrir, et nous non plus. Cliquez sur **Afficher la phrase secrète…** avant la première copie, et notez-la en dehors de ce serveur.
:::

- **Ce qui fait le travail.** Le programme `restic`, issu des paquets du système lui-même. Il est installé quand la copie distante est activée pour la première fois et demande Debian 13, Ubuntu 26.04 ou une version ultérieure. S’il est retiré, seule la copie distante s’arrête jusqu’à ce que l’administrateur clique sur **Réinstaller**.
- **Ce qui est conservé.** Les copies quotidiennes et hebdomadaires que vous fixez. Une copie plus ancienne n’est supprimée qu’une fois qu’une plus récente est arrivée et que les copies ont été trouvées en bon état. Une fois par semaine, une partie des copies est relue à titre de contrôle. Quand l’administrateur envoie lui aussi ces e-mails vers le même emplacement, c’est le plus grand nombre de chaque type qui compte.
- **Une planification qui existait déjà** ne commence pas à envoyer des e-mails d’elle-même : **Sauvegardes des e-mails** pose la question une fois, avec la taille.
- **Quand quelque chose ne va pas.** La ligne de la boîte mail donne le motif et l’étape suivante. Quand la connexion a été coupée pendant un envoi, les copies là-bas sont contrôlées avant que la boîte mail compte à nouveau comme à jour. Une boîte mail sans nouvelle copie là-bas depuis deux jours figure aussi sous **Problèmes actuels**.
- **Un dépôt de copies disparu ou endommagé.** CelikPanel n’en commence jamais un nouveau de lui-même : remettez-le en place, ou cliquez sur **Commencer un nouveau dépôt de copies…**. Quand seul son fichier de paramètres est vide, ce qui arrive si l’emplacement subit une coupure de courant pendant l’écriture, le bouton est **Supprimer là-bas et recommencer…** : ce dépôt est supprimé après votre confirmation, et la boîte mail est envoyée une nouvelle fois.
- **Un serveur cloné.** Une copie de ce serveur envoie vers le même dépôt que celui-ci. CelikPanel y voit des copies que ce serveur n’a pas envoyées, ne supprime aucune copie plus ancienne et l’indique, pendant que l’envoi continue. L’administrateur clique alors sur **Continuer là-bas avec ce serveur…** quand l’autre n’envoie plus, ou sur **Commencer un nouveau dépôt de copies…** quand les deux continuent. La même ligne peut apparaître après le retour du serveur à un état antérieur.
- **Les copies qui restent là-bas.** Quand une boîte mail est supprimée, ou que ses e-mails vont vers un autre emplacement, ses copies restent jusqu’à ce que vous cliquiez sur **Supprimer là-bas…**. Quand un autre emplacement saisi mène au même stockage, ou qu’un autre serveur en a envoyé une partie, le bouton est **Retirer de la liste…** : seule la ligne disparaît, rien n’est supprimé là-bas.

## Récupérer des e-mails {#bring-back}

Dans la section **Messagerie** du domaine, sous **Sauvegardes des e-mails**, cliquez sur **Récupérer des e-mails…**.

1. Choisissez la boîte mail, ou toutes celles du domaine, et une copie d’un jour où le message était encore là. Quand il y a aussi une copie distante, choisissez sous **Où se trouvent les copies** si elle vient de ce serveur ou de l’emplacement distant.
2. Cliquez sur **Afficher ce qui manque**. La page compare la copie avec la boîte mail et affiche, dossier par dossier, les messages qui sont dans la copie et plus dans la boîte mail, avec l’expéditeur, l’objet et la date. Le texte d’un message n’est pas affiché, et chaque consultation est inscrite dans le journal d’activité.
3. Cochez des messages, des dossiers entiers ou tout, puis cliquez sur **Remettre en place**.

Un message revient dans le dossier où il était, avec sa date et ses marques ; un dossier supprimé est recréé. Rien de ce qui se trouve dans la boîte mail n’est modifié, remplacé ni supprimé, et un message déjà présent n’est pas rapporté une deuxième fois ; répéter la même action n’ajoute donc rien en double. Depuis un emplacement distant, seul ce qui manque dans la boîte mail est récupéré, et seulement tant qu’environ 3 Go d’espace disque restent libres. Un message compte comme présent quand il se trouve dans n’importe quel dossier de la boîte mail, y compris la **Corbeille** : regardez-y d’abord si la liste ne le montre pas.

Vous pouvez quitter la page pendant la récupération, ou l’arrêter ; ce qui est revenu reste. Les messages doivent tenir dans la limite de taille de la boîte mail, dont une petite partie est gardée libre pour les nouveaux e-mails, et 2 Go d’espace disque doivent rester libres. Un logiciel de messagerie les montre la prochaine fois qu’il lit la boîte mail.

La personne qui peut gérer la messagerie du domaine et ses sauvegardes peut récupérer des e-mails ; un membre de l’équipe a besoin des deux autorisations de gestion. Le serveur doit avoir Dovecot 2.4 (Debian 13, Ubuntu 26.04 ou une version ultérieure). Sur un système plus ancien, les copies nocturnes sont faites quand même, et l’administrateur extrait des messages d’une copie avec des [commandes](guide:without-panel#mail-copies).

La façon dont l’administrateur du serveur extrait un message d’une copie sans le panneau est décrite dans [Gérer le serveur sans CelikPanel](guide:without-panel#mail-copies).
