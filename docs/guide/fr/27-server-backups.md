---
id: server-backups
title: Sauvegardes sur le serveur et vers une destination distante
roles: [admin]
topics: []
keywords: [sauvegarde, restaurer, distant, s3, sftp, phrase secrète, gpg, planification, conservation, destination]
---

Les sauvegardes se font site par site. Une copie sur le disque du serveur lui-même ne survit pas à la perte du serveur ; envoyez donc aussi des copies ailleurs.

## Sur le serveur {#local}

Chaque domaine a une section **Sauvegardes** sur sa page : fichiers, bases de données ou les deux, à la main ou selon une planification. Une restauration crée d’abord une sauvegarde de sécurité. Le panneau n’a pas de sauvegarde du serveur entier ; couvrez tous les sites avec une planification pour tous les sites vers une destination distante, et utilisez les instantanés de votre hébergeur pour le système lui-même.

## Destinations distantes {#destination}

Dans **Paramètres**, onglet **Sauvegardes distantes**, cliquez sur **Ajouter une destination** : **Stockage compatible S3** par HTTPS, ou **Serveur SFTP** après confirmation de son empreinte. Choisissez une phrase secrète ou **Générer une phrase secrète forte**. **Tester et enregistrer** écrit, lit et supprime un fichier de test avant l’enregistrement. **Proposer aux comptes** permet aux revendeurs et aux clients de l’utiliser.

:::warning
Notez la phrase secrète et gardez-la loin de ce serveur. Sans elle, personne ne peut ouvrir les sauvegardes ; elle ne peut pas être changée et n’est plus jamais affichée.
:::

## Planifications et restauration {#schedules}

**Planifications pour tous les sites** envoie tous les sites chaque jour ou chaque semaine et garde le nombre de copies que vous fixez. Dans les **Sauvegardes** d’un site, **Ajouter une planification** et **Envoyer aussi vers…** ne concernent que ce site, et **Sauvegardes à la destination** affiche ses copies avec **Restaurer**. Une restauration se fait dans le même site, après une sauvegarde de sécurité.

Une planification ne supprime que ses propres copies plus anciennes. **Retirer de CelikPanel** ne supprime rien à la destination. Un envoi en échec est réessayé jusqu’à trois fois ; un résultat qui n’est pas connu est relu, jamais envoyé deux fois.

## Sans CelikPanel {#without-panel}

Une copie distante est un fichier OpenPGP standard. N’importe quel ordinateur l’ouvre avec `gpg`, votre phrase secrète et `tar` :

```
gpg --output site.cpbak --decrypt example.cpbak.gpg
mkdir restore && tar -xzf site.cpbak -C restore
```

Elle contient les fichiers du site et un dump par base de données.
