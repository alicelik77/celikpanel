---
id: backups
title: Sauvegardes, copies distantes et tâches planifiées
roles: [admin, reseller, customer]
topics: [domain.backups#backups, domain.advanced#cron-logs]
keywords: [sauvegarde, restaurer, distant, s3, sftp, backblaze, wasabi, gpg, phrase secrète, cron, tâche planifiée, journaux]
---

Les sauvegardes d’un domaine se trouvent dans sa section **Sauvegardes**. **Tâches planifiées** et **Journaux** se trouvent dans sa section **Avancé**, et la recherche de logiciels malveillants dans **Sécurité** (voir [Recherche de logiciels malveillants](guide:apps-wordpress#malware)).

## Faire une sauvegarde {#backups}

Sous **Créer une nouvelle sauvegarde**, choisissez :

- **Sauvegarde des fichiers** : seulement les fichiers du site web ;
- **Sauvegarde de base de données** : une base de données liée au domaine ;
- **Sauvegarde complète** : les fichiers et toutes les bases de données liées.

Cliquez ensuite sur **Créer la sauvegarde**. **Sauvegardes existantes** les affiche avec **Restaurer**, **Télécharger** et **Supprimer**. Elles sont conservées dans une zone protégée de ce serveur et ne comptent pas dans votre limite d’espace disque.

Les e-mails ne sont pas dans ces sauvegardes : chaque boîte mail a ses propres copies nocturnes, voir [Copies nocturnes des e-mails](guide:mail-backups#nightly).

**Sauvegardes automatiques** crée une sauvegarde de lui-même : choisissez **Fréquence** (**Quotidienne** ou **Hebdomadaire**), **Que sauvegarder** et **Copies à garder**, puis **Activer**. Les copies plus anciennes au-delà de ce nombre sont supprimées.

## Restaurer {#restore}

Cliquez sur **Restaurer** à côté d’une sauvegarde et confirmez. Les fichiers et les données actuels sont remplacés. Avant cela, CelikPanel garde une sauvegarde de sécurité de l’état actuel, qui apparaît dans la liste ; si le résultat n’est pas celui que vous vouliez, restaurez celle-là. Une restauration qui dépasse votre limite d’espace disque est refusée avant tout remplacement.

## Copies distantes {#remote}

Une sauvegarde sur ce serveur ne survit pas à la perte du serveur. Une destination distante est un stockage que vous contrôlez ailleurs : un stockage compatible S3 (AWS, Backblaze B2, Wasabi, MinIO, Cloudflare R2) ou un serveur SFTP.

**Ajouter une destination.** Les clients et les revendeurs le font sous **Mon compte**, **Destinations des sauvegardes distantes**, si leur forfait le comprend ; l’administrateur le fait sous **Paramètres** et peut proposer une destination à tous les comptes.

1. Cliquez sur **Ajouter une destination**, donnez-lui un **Nom** et choisissez le **Type**.
2. Saisissez l’adresse et les identifiants du stockage.
3. Choisissez une **Phrase secrète** d’au moins 12 caractères, ou **Générer une phrase secrète forte**. Chaque copie est chiffrée avec elle avant de quitter le serveur.
4. Cochez que vous l’avez notée, puis enregistrez. Le panneau teste d’abord la connexion en écrivant, en lisant et en supprimant un petit fichier. Pour le SFTP, ne confirmez l’empreinte de la clé du serveur que si elle correspond à celle de ce serveur-là.

:::warning
Gardez la phrase secrète en lieu sûr, loin de ce serveur. Sans elle, personne ne peut ouvrir ces sauvegardes, et CelikPanel ne peut pas la rendre si le serveur est perdu. Elle ne peut pas être changée ensuite ; pour en utiliser une nouvelle, ajoutez une nouvelle destination.
:::

**L’utiliser.** Dans **Sauvegardes**, la partie **Copies distantes** montre les destinations que ce site peut utiliser :

- **Envoyer aussi vers…**, à côté d’une sauvegarde, envoie cette sauvegarde. La sauvegarde locale reste.
- **Ajouter une planification** envoie une nouvelle sauvegarde chaque jour ou chaque semaine et garde le nombre de copies quotidiennes et hebdomadaires que vous fixez. Elle ne supprime que ses propres copies plus anciennes.
- **Afficher les sauvegardes à la destination** montre ce qui y est stocké ; **Restaurer** en ramène une dans ce site.

Le retrait d’une destination arrête les envois vers elle ; ce qui y est stocké reste.

## Ouvrir une copie distante sans le panneau {#gpg}

Une copie distante est un fichier chiffré standard (`.cpbak.gpg`), accompagné d’une description en clair au format `.json`. Sur n’importe quel ordinateur avec `gpg` et `tar` :

```
gpg --output site.cpbak --decrypt backup.cpbak.gpg
mkdir restore && tar -xzf site.cpbak -C restore
```

`gpg` demande la phrase secrète. Les fichiers du site se trouvent ensuite dans `restore/payload/files.tar.gz`, et chaque dump de base de données dans `restore/payload/databases/`.

Une copie distante des e-mails s’ouvre [avec d’autres commandes](guide:without-panel#mail-remote-copies).

## Tâches planifiées et journaux {#cron-logs}

**Tâches planifiées** exécute une commande à des moments définis, avec le propre compte du site. Cliquez sur **Ajouter une tâche**, écrivez la **Planification** dans les cinq champs habituels (minute, heure, jour du mois, mois, jour de la semaine) et la **Commande**, puis enregistrez.

**Journaux** montre le **Journal des accès**, le **Journal des erreurs** et le **Journal des erreurs PHP** du site, avec un filtre et un téléchargement.
