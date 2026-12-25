---
id: databases
title: Bases de données
roles: [admin, reseller, customer]
topics: [domain.databases#domain-databases, databases#databases-page]
keywords: [base de données, mysql, mariadb, postgresql, utilisateur, mot de passe, phpmyadmin, phppgadmin, droits]
---

Un site web comme WordPress garde son contenu dans une base de données. CelikPanel crée des bases de données MariaDB (MySQL) et PostgreSQL sur le serveur, avec un utilisateur pour chacune. Un serveur MySQL local qui fonctionne à la place de MariaDB n’est pas géré : CelikPanel ne modifie pas ses comptes de base de données, et l’administrateur du serveur s’en occupe sur le serveur lui-même.

## Dans la section Bases de données du domaine {#domain-databases}

Le plus rapide est de partir du domaine lui-même. Ouvrez le domaine, puis sa section **Bases de données**, et cliquez sur **Créer une base de données** :

1. Saisissez un **Nom de la base de données**. Le panneau met le domaine devant : pour `magaza.celikpanel.net` et `shop`, le nom complet est `magaza_celikpanel_net_shop`.
2. Choisissez le **Moteur de base de données**.
3. Choisissez un **Mot de passe**.
4. Cliquez sur **Créer une base de données**.

Un utilisateur du même nom avec `_user` à la fin, ici `magaza_celikpanel_net_shop_user`, est créé avec un accès complet. Votre application se connecte à `localhost` avec ce nom, cet utilisateur et ce mot de passe.

## La page Bases de données {#databases-page}

**Bases de données**, dans le menu, affiche toutes les bases de données que vous pouvez voir : un administrateur voit toutes celles du serveur avec leur **Propriétaire**, un revendeur celles de ses clients, un client les siennes, regroupées par domaine. Les mots de passe et le contenu d’une base de données n’y sont jamais affichés.

- **Ouvrir** ouvre la base de données dans CelikDBManager, dans une nouvelle fenêtre, avec l’utilisateur de la base déjà connecté. Quand l’outil ne peut pas l’ouvrir (l’outil est désactivé, le mot de passe de l’utilisateur n’est pas conservé dans le panneau, ou le navigateur a bloqué la fenêtre), Ouvrir vous mène au domaine de la base de données, à sa section **Bases de données**, qui dit pourquoi et ce qu’il faut faire.
- Le nom de la base de données vous mène à son domaine, à sa section **Bases de données**, avec ses informations de connexion et ses utilisateurs.
- **Plus › Nouveau mot de passe…** donne un nouveau mot de passe à l’un des utilisateurs de la base de données. Les programmes qui utilisent l’ancien ne se connectent plus tant qu’ils n’ont pas reçu le nouveau ; une application installée par CelikPanel le reçoit automatiquement.
- **Plus › Supprimer…** supprime la base de données et toutes ses données une fois que vous avez saisi son nom. Ses utilisateurs ne sont pas supprimés ; si vous supprimez la base de données dans la section **Bases de données** de son domaine, l’utilisateur créé avec elle est retiré aussi.
- **Ajouter une base de données** demande **Pour quel domaine ?** et ouvre la section **Bases de données** de ce domaine avec son formulaire.

Ce qui appartient au serveur ne se trouve pas sur cette page. Un administrateur active ou désactive les connexions depuis l’extérieur dans **Sécurité**, sous **Ouvert vers l’extérieur**, et trouve le compte avec lequel CelikPanel se connecte à MariaDB ou à PostgreSQL sur la page de ce service dans **Composants**.

## phpMyAdmin et phpPgAdmin, là où ils sont encore installés {#web-tools}

phpMyAdmin et phpPgAdmin ne font plus l’objet de nouvelles installations : CelikDBManager, fourni avec CelikPanel, les remplace. Sur un serveur où l’un d’eux est encore installé, il fonctionne comme avant : **Outils web de base de données**, dans la section **Bases de données** du domaine, contient **Ouvrir phpMyAdmin** (MariaDB) ou **Ouvrir phpPgAdmin** (PostgreSQL). L’outil s’ouvre dans sa propre fenêtre, à l’adresse du panneau et sur son propre port (1924) : le bouton crée un laissez-passer à usage unique, valable une minute et seulement dans ce navigateur, connecté au panneau. Tant que l’outil est ouvert, votre connexion au panneau, la licence, une suspension et votre rôle sont vérifiés à nouveau à chaque requête ; quand votre session du panneau se termine, l’outil se ferme aussi. Utiliser un outil compte comme utiliser le panneau : un clic, une touche ou un défilement dans la fenêtre de l’outil maintient votre connexion au panneau, au plus une fois par minute. Une page de l’outil qui s’actualise ou vérifie d’elle-même ne le fait pas ; une fenêtre d’outil laissée ouverte se termine donc selon le délai d’inactivité du panneau. Un navigateur ancien ou inhabituel qui n’envoie pas les en-têtes indiquant d’où vient une requête (fetch metadata) est déconnecté après ce délai, même pendant que vous travaillez dans un outil. La fenêtre de l’outil ne fonctionne que depuis l’adresse réseau d’où elle a été ouverte. Connectez-vous avec l’utilisateur de base de données et son mot de passe. phpMyAdmin montre seulement les bases de données de cet utilisateur ; phpPgAdmin affiche le nom de toutes les bases de données du serveur et n’ouvre que celles auxquelles l’utilisateur peut se connecter.

Si le navigateur bloque la nouvelle fenêtre, un lien valable une minute apparaît sous le bouton. Importez les gros fichiers avec l’**Importation** de la base de données dans le panneau : les outils n’acceptent que des fichiers plus petits, et la page Importer de phpMyAdmin indique sa limite. Le cadre vérifie de lui-même si le port 1924 répond depuis ce navigateur. Si ce n’est pas le cas, soit un pare-feu devant le serveur le ferme (le propriétaire du serveur y autorise TCP 1924), soit ce navigateur n’a pas encore accepté le certificat du panneau pour ce port (ouvrez une fois l’adresse proposée par le cadre et acceptez-le).

La page **Bases de données** de l’administrateur nomme l’outil encore installé et mène à sa ligne dans **Composants**, où il est désinstallé quand plus personne ne l’utilise. Si le cadre indique que le port 1924 n’est pas libre (le panneau lui-même, un site Node.js ou un autre programme l’utilise), il dit là, ainsi que dans **Problèmes actuels**, ce qu’il faut faire.

## Mots de passe {#passwords}

CelikPanel garde les mots de passe des bases de données sous forme scellée et ne les affiche plus jamais. Si vous en avez perdu un, donnez un nouveau mot de passe à l’utilisateur et inscrivez-le dans le fichier de configuration de votre application. Quand le nombre de bases de données de votre forfait est atteint ou que l’espace disque est plein, les nouvelles bases de données sont refusées ; voir [Limites et suspension](guide:limits#disk).

:::warning
Supprimer une base de données supprime toutes ses données. Faites d’abord une sauvegarde dans la section **Sauvegardes** du domaine.
:::

## Un utilisateur qui possède des tables {#user-owns-objects}

Sur PostgreSQL, le retrait d’un utilisateur que vous avez ajouté à une base de données peut être refusé : l’utilisateur possède des tables ou d’autres objets dans cette base de données ; il n’a donc pas été retiré et rien n’a été modifié. Cela arrive avec les bases de données qui appartiennent au compte de base de données de CelikPanel, qui ne reprend jamais ce qu’un utilisateur a créé.

L’administrateur du serveur transmet d’abord ces objets à l’utilisateur propre à la base de données, celui créé avec elle (pour `example_com_shop`, `example_com_shop_user`), avec une seule commande sur le serveur, puis retire à nouveau l’utilisateur depuis le panneau. Pour l’utilisateur `example_com_shop_reader` :

```
sudo -u postgres psql -d example_com_shop -c 'REASSIGN OWNED BY "example_com_shop_reader" TO "example_com_shop_user";'
```

Un client ou un revendeur demande à l’administrateur du serveur de le faire.
