---
id: panel-settings
title: Adresse du panneau, licence, mises à jour et maintenance
roles: [admin]
topics: [settings, maintenance]
keywords: [paramètres, port, https, licence, mise à jour, mise à niveau, retour à la version précédente, redémarrer, redémarrage, sqlite]
---

**Paramètres** contient les onglets **Adresse du panneau et HTTPS**, **Licence**, **Mises à jour de CelikPanel** et **Sauvegardes distantes** (voir [Sauvegardes](guide:backups)). **Maintenance** contient les redémarrages et les bases de données SQLite du système.

## Adresse et port {#address}

**Certificat du panneau** propose **Changer l’adresse**, **Obtenir un certificat** et **Vérifier à nouveau**. **Port du panneau** change le port avec **Changer le port** : le panneau répond sur les deux ports, vous confirmez depuis la nouvelle adresse et, sans confirmation, il revient à l’ancien port après 10 minutes.

## Licence {#license}

Saisissez la **Clé de licence** et cliquez sur **Activer la licence**. Sans licence valable, le panneau affiche un écran de licence à la place de ses pages ; les sites, la messagerie, les bases de données et les tâches planifiées continuent de fonctionner. Si le serveur ne peut pas joindre celikpanel.net, la gestion reste ouverte pendant 7 jours.

## Mettre le panneau à jour {#update}

Vous seul, le propriétaire, mettez le panneau à jour, depuis **Mises à jour de CelikPanel**, connecté en tant qu’administrateur principal.

1. Cliquez sur **Rechercher les mises à jour**. La recherche automatique ne fait que regarder ; rien ne s’installe automatiquement.
2. Lisez **Avant la mise à jour** : le panneau redémarre une fois ; les sites web, la messagerie, le DNS et les bases de données continuent de fonctionner.
3. Lancez la mise à jour. La page montre chaque étape (téléchargement, signature, contrôle en lecture seule, installation, vérification) et se reconnecte d’elle-même.

## Si une mise à jour ne se termine pas {#rollback}

| Vous voyez | Que faire |
|---|---|
| **Mise à jour arrêtée avant toute modification de la version installée** | Rien n’a changé. Corrigez ce que nomme le message ; un nouvel essai est sans danger. |
| **Mise à jour non terminée ; version précédente rétablie** | Le serveur est revenu à la version précédente. Attendez une version corrigée. |
| Le résultat n’est pas encore connu | La page continue de lire ce que le serveur a enregistré. Ne lancez rien entre-temps. |

Un retour en arrière rétablit la version précédente du panneau et la base de données du panneau telle qu’elle était juste avant la mise à jour. Tout ce qui a été fait dans le panneau après la mise à jour est perdu ; vérifiez-le à nouveau. Les sites, la messagerie, les bases de données et le DNS n’en font pas partie.

## Maintenance {#maintenance}

**Redémarrages des services et du serveur** montre quels services exécutent encore du code remplacé, avec **Redémarrer…** pour chacun, et si un redémarrage du serveur est nécessaire. Rien ne redémarre automatiquement ; c’est vous qui redémarrez le serveur.

**Bases de données SQLite du système** propose **Vérifier l’intégrité**, **Optimiser** et **Télécharger un instantané**. Un instantané contient des données de comptes : gardez-le comme un mot de passe.
