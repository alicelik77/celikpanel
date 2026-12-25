---
id: components
title: Composants : installer et proposer des logiciels
roles: [admin]
topics: [components]
keywords: [installer, désinstaller, php, node.js, versions, ensemble, dépôt, nginx, mariadb, postgresql]
---

**Composants** affiche les services du serveur, les environnements d’exécution comme PHP et Node.js, et les outils comme CelikDBManager, l’outil de base de données du panneau. Les logiciels proviennent des paquets du système d’exploitation lui-même ; CelikDBManager est fourni avec CelikPanel, et rien n’est téléchargé pour lui.

## Une seule liste {#views}

Chaque composant proposé par le serveur figure dans sa catégorie, les composants installés en premier. Une ligne installée montre son état avec **Démarrer**, **Arrêter**, **Redémarrer**, **Réparer et démarrer** et **Gérer**. Une ligne qui indique **Non installé** a **Installer**, ou dit en une ligne pourquoi l’installation n’est pas possible ici, par exemple **Incompatible avec Nginx** à côté d’Apache. Les logiciels du serveur de messagerie, comme Postfix et Dovecot, s’installent avec une configuration de messagerie en haut de la catégorie E-mail : leur ligne indique **Installer avec une configuration de messagerie**. Les logiciels DNS se choisissent sur la page DNS.

Toutes les catégories sont ouvertes à la première visite. **Tout réduire**, **Tout développer** ou l’en-tête d’une catégorie replient et déplient les catégories ; ce navigateur se souvient de ce que vous avez replié. La recherche trouve n’importe quel composant. **Analyser à nouveau** relit le serveur, par exemple après une installation que vous avez faite vous-même.

Quand une autre page indique qu’un composant manque, comme Fail2ban, ClamAV, vsftpd, Python, Node.js ou WireGuard, son lien **Installer** ouvre ici la fenêtre d’installation de ce composant. Rien ne démarre avant votre confirmation.

## Installer et désinstaller {#install}

**Installer** montre avant toute modification ce dont le composant a besoin, sous **Nécessite** : chaque élément est **Installé**, installé d’abord avec lui, ou manquant avec le motif et l’endroit où le régler (les logiciels du serveur de messagerie sont fournis avec une configuration de messagerie, par exemple). Les éléments manquants qui peuvent être installés ici, comme Nginx et PHP-FPM pour Roundcube, sont installés d’abord dans la même opération ; si une étape échoue, ce qui a été installé avant reste. Pour Roundcube, vous choisissez ici la version de PHP installée qu’il utilise. Après l’installation, le panneau donne de lui-même une adresse au webmail : le nom d’hôte de messagerie enregistré dans le panneau, sinon `webmail.` suivi d’un domaine dont le panneau sait qu’il lui appartient. La page de Roundcube indique ce qu’elle attend (le DNS, le certificat ou une action de votre part, avec l’enregistrement à ajouter) et garde **Changer l’adresse…** et **Retirer l’adresse…** ; quand elle attend une action de votre part, elle propose aussi **Laisser le webmail sans adresse**. Une adresse que vous retirez, ou un webmail que vous laissez sans adresse, n’en reçoit pas une nouvelle automatiquement. phpMyAdmin et phpPgAdmin ne font plus l’objet de nouvelles installations : leur ligne indique que CelikDBManager les remplace. Là où l’un d’eux est encore installé, il fonctionne, et il est géré et désinstallé ici comme avant. Les noms de paquets ne sont pas affichés ; la fenêtre vous demande seulement de confirmer un changement de dépôt, qu’elle nomme (par exemple PostgreSQL (PGDG)).

**Désinstaller** pose une seule question : qu’est-ce qui a besoin de ce composant ? La fenêtre répond en trois groupes :

- **À déplacer ou à retirer d’abord** : sites, bases de données, boîtes mail, applications, certificats, appareils VPN, fichiers en quarantaine, le pare-feu du panneau, ou un autre composant lui-même utilisé. Chacun a un lien vers l’endroit où vous le déplacez ou le retirez. La désinstallation est refusée tant que la liste n’est pas vide.
- **Seront retirés ensemble** : de petits composants que rien d’autre n’utilise et qui ne peuvent pas fonctionner sans lui, comme phpPgAdmin avec PostgreSQL. Ils sont cochés ; le serveur les retire d’abord, puis le composant, en une seule opération qui continue même si vous fermez la page. Si vous les décochez, le composant ne peut pas être désinstallé.
- **Ce qui s’arrête** : par exemple le webmail quand Roundcube disparaît. La messagerie continue de fonctionner.

Les forfaits et les comptes qui proposaient le composant ou la version désinstallés perdent cette entrée. La désinstallation d’un moteur de base de données conserve ses données.

**Ensembles prêts à installer** installe plusieurs composants à la suite, comme **Messagerie de base** ou **Nginx + PHP-FPM**. Un ensemble dont rien n’est encore installé indique **Installer** ; s’il est déjà présent en partie, il nomme ce qu’il ajoute après **Ajouter**. **MariaDB + CelikDBManager** et **PostgreSQL + CelikDBManager** installent le moteur de base de données, puis activent CelikDBManager, qui écoute sur le port 1925. Si une étape échoue, **Continuer** installe seulement ce qui manque encore ; rien n’est retiré.

## Versions {#versions}

PHP et Node.js gardent plusieurs versions côte à côte ; chaque site choisit la sienne. Sous **Versions**, sur la ligne, choisissez une version pour l’installer, ou **Retirer la version** pour en retirer une. Si des outils comme phpMyAdmin fonctionnent avec une version, le panneau propose de les faire passer d’abord à une autre.

Pour les versions de PHP ou de PostgreSQL que le système ne fournit pas, le dépôt de l’éditeur peut être ajouté pour ce seul composant avec **Activer avec sa limitation et ses mises à jour**. Le désactiver plus tard ne retire rien.

## Proposer des logiciels {#offering}

Installer ne donne rien à personne. Un client ne peut utiliser une version ou un programme que si vous le proposez et que son forfait le comprend :

- **Proposées aux clients**, sur les pages de PHP et de Node.js : cochez chaque version. En masquer une ne change aucun site en fonctionnement.
- **Utilisateurs**, onglet **Proposés** : chaque autorisation, programme et application. Voir [Forfaits et droits](guide:plans-rights#offered).

Il n’y a pas encore de boîte à outils distincte pour les développeurs ; ils utilisent les versions de PHP et de Node.js ainsi que SSH quand leur forfait les comprend.

## Rechercher dans les messages {#mail-search}

Quand **Rechercher dans les messages** est activé, le serveur de messagerie tient un index du texte de tous les messages ; une recherche dans une grande boîte mail répond donc aussitôt dans tous les logiciels de messagerie et dans le webmail. Un nouveau serveur le reçoit avec sa configuration de messagerie. Sur un serveur qui avait déjà une messagerie, ouvrez la page du serveur de messagerie depuis **Composants** et cliquez sur **Activer** dans **Rechercher dans les messages**. Une mise à jour ne l’active jamais d’elle-même.

L’activation se fait en deux temps : l’index est d’abord construit, puis mis en service. Le panneau écrit d’abord les paramètres de recherche du serveur de messagerie sous leur forme désactivée, puis installe le paquet de l’index s’il manque. L’installation du paquet peut redémarrer le serveur de messagerie : les logiciels de messagerie sont déconnectés un instant et se reconnectent d’eux-mêmes. Les e-mails déjà présents dans les boîtes mail sont ensuite indexés en arrière-plan, une boîte mail à la fois, à la priorité la plus basse ; cette partie montre où elle en est, par exemple **Préparation en cours : 12 / 40 boîtes mail**. Pendant ce temps, les recherches fonctionnent comme avant : elles lisent les messages. Quand toutes les boîtes mail sont traitées, le panneau active les paramètres, vérifiés par le serveur de messagerie, puis rechargés ; si le serveur de messagerie les refuse, ils restent désactivés, la messagerie fonctionne comme avant et cette partie dit pourquoi. **Arrêter** met la préparation en attente et **Continuer** la reprend là où elle en était, même après un redémarrage.

Une fois la recherche activée :

- Les e-mails enregistrés par le serveur de messagerie (par exemple dans les messages envoyés) sont indexés aussitôt. Ceux qu’il distribue sont indexés à la première recherche, et chaque boîte mail est revue une fois par jour et après chaque copie depuis un autre serveur.
- Une recherche qui doit attendre plus de deux minutes l’index d’une boîte mail (par exemple juste après une grande copie) échoue dans le logiciel de messagerie pendant que l’indexation continue ; un nouvel essai un peu plus tard fonctionne.
- Les mots entiers et leurs débuts sont trouvés, ainsi que d’autres formes d’un mot (en anglais par défaut, et aussi en turc quand le système a ses données de langue : payment trouve aussi payments). Un morceau pris au milieu d’un mot, comme une partie d’un numéro de commande, n’est pas trouvé.
- Les 512 premiers Ko du texte d’un message sont indexés (environ la longueur d’un gros livre) ; le reste d’un message plus long ne l’est pas, mais les autres messages de la boîte mail le sont. Les pièces jointes ne sont pas lues.
- Une boîte mail qui n’a pas pu être indexée est comptée dans cette partie et réessayée au passage quotidien suivant.

Tailles et espace disque :

- L’index prend en général environ un cinquième de la taille du texte des e-mails (mesuré : 125 Mo d’e-mails ordinaires, 28 Mo d’index). Des e-mails faits de mots aléatoires, sans mots répétés, peuvent prendre plusieurs fois leur propre taille (mesuré : 150 messages aléatoires de 2 Mo, 336 Mo d’index).
- L’index n’est pas compté dans la limite de taille d’une boîte mail.
- L’indexation s’arrête quand il reste 2 Go sur le disque qui contient les e-mails. Si la recherche est activée et que le disque est presque plein à ce point, le panneau désactive la recherche en moins d’une minute et garde les fichiers d’index ; la messagerie elle-même n’est pas touchée (les messages arrivent et se lisent comme avant ; les recherches lisent les messages). Libérez de l’espace sur ce disque, puis cliquez sur **Continuer** : le panneau revoit toutes les boîtes mail et active la recherche. Elle ne se réactive jamais d’elle-même, et **Activer** et **Continuer** sont refusés tant que le disque a 2 Go libres ou moins.

Désactivation et refus :

- **Désactiver** demande d’abord une confirmation. Les recherches lisent alors à nouveau les messages, les fichiers d’index de toutes les boîtes mail sont supprimés, et aucun message n’est touché. Le paquet reste installé.
- Quand le système ne propose aucun paquet pour l’index (sur Ubuntu, il se trouve dans la partie « universe » des sources de paquets), ou le propose dans une autre version que celle du serveur de messagerie, cette partie l’indique et rien n’est modifié ; activez cette partie des sources, ou installez d’abord les mises à jour en attente du serveur, puis cliquez à nouveau sur **Activer**.

## Quand quelque chose ne va pas {#problems}

Un service arrêté apparaît sur sa ligne et sous **À traiter** sur le tableau de bord. **Réparer et démarrer** essaie de le réparer et de le démarrer. Une installation ou une modification en échec indique ce qui a été essayé et ce qui est en place maintenant.
