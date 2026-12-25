---
id: import
title: Importer un compte cPanel
roles: [admin]
topics: [import]
keywords: [importation, importer, migrer, migration, cpanel, cpmove, archive, déplacer]
---

**Importation** fait entrer un compte cPanel dans CelikPanel à partir de son archive cpmove ou de sauvegarde. Les autres panneaux ne peuvent pas encore être importés.

## Avant de commencer {#before}

- Créez d’abord le client ; l’importation se fait dans l’un de ses abonnements.
- En tant que root, copiez l’archive sur ce serveur, dans le dossier d’importation que nomme la page, lisible seulement par son propriétaire. Le panneau ne la télécharge pas pour vous.
- Le domaine ne doit pas encore exister dans CelikPanel ; l’importation dans un domaine existant est refusée.

## Les étapes {#steps}

1. **Source :** saisissez le **Chemin de l’archive sur le serveur** et cliquez sur **Examiner l’archive**. La page affiche ce que contient l’archive.
2. **Aperçu :** choisissez l’**Abonnement cible**, le domaine à importer et ce qu’il faut reprendre : fichiers du site web, comptes de messagerie et transferts, enregistrements DNS, bases de données.
3. Cliquez sur **Lancer l’importation**.
4. **Résultat :** l’importation est terminée, terminée en partie, ou son résultat n’est pas connu.

« En partie » énumère ce qui n’a pas été repris ; ajoutez ces éléments à la main. « Non déterminé » signifie que la réponse a été perdue : regardez le domaine avant de relancer.

## Ce qui n’est pas repris {#limits}

- Les messages déjà présents dans les boîtes mail. Les comptes de messagerie gardent leurs mots de passe ; une boîte mail sans mot de passe dans l’archive n’est pas créée. Copiez les anciens messages avec [Copier des e-mails depuis un autre fournisseur](guide:mail#copy).
- Les utilisateurs de base de données. Créez-en de nouveaux et indiquez-les dans la configuration du site.

Après l’importation, contrôlez le site et faites passer le DNS ou les serveurs de noms du domaine sur ce serveur.
