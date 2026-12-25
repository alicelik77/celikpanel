---
id: monitoring-audit
title: Surveillance, journal d’audit et avis
roles: [admin]
topics: [monitoring, audit]
keywords: [processeur, mémoire, disque, charge, graphique, audit, journal, historique, qui a fait quoi, avis, alerte, disponibilité, services, e-mail]
---

## Surveillance {#monitoring}

**Surveillance** commence par **Problèmes actuels** et **Alertes**, puis trace **Processeur**, **Mémoire**, **Disque (/)** et **Charge (1 min)** : chaque point est la moyenne de 30 secondes, conservée 30 jours ; choisissez de **1 heure** à **30 jours**. La carte du disque ajoute la vitesse de lecture et d’écriture, celle de la charge le trafic réseau entrant et sortant. Quand le processeur ou la mémoire atteint 90 %, les cinq processus les plus actifs à ce moment apparaissent sous le graphique.

**Services** affiche chaque service installé : depuis quand il fonctionne, ses redémarrages au cours de la dernière heure, le processeur et la mémoire. **Sites web** demande la page d’accueil de chaque site depuis ce serveur toutes les 5 minutes et montre s’il répond et combien de jours il reste à son certificat.

Un problème qui dure plus longtemps que le délai fixé dans **Paramètres des alertes** (10 minutes par défaut) devient une alerte. Les alertes sont envoyées par e-mail seulement aux administrateurs dont l’adresse est confirmée sous **Mon compte**, avec quatre e-mails par heure au plus. Tant que le panneau ou le serveur est arrêté, il n’y a pas d’alertes : pour les sites importants, utilisez aussi un service externe de surveillance de disponibilité.

## Journal d’audit {#audit}

**Journal d’audit** montre qui a fait quoi, le plus récent en premier : **Heure**, **Utilisateur**, **Action**, **Détail** et **IP**. Ce qui est fait avec **Se connecter en tant que** porte les deux noms. La page montre les 200 dernières entrées, sans filtre ni recherche pour l’instant ; le tableau de bord montre les plus récentes sous **Activité récente**.

Si le journal semble vide sur un serveur déjà utilisé, rechargez la page : la liste n’a peut-être pas été lue.

## Avis {#notices}

| Où | Quoi |
|---|---|
| Tableau de bord, **À traiter** | Un service arrêté, le pare-feu désactivé ou non enregistré, des problèmes de renouvellement de certificat, une messagerie sans filtre antispam. |
| Tableau de bord | Une nouvelle version du panneau, des mises à jour du système, des problèmes de licence. |
| **Utilisateurs**, **Avis sur le trafic et l’espace disque** | Comptes et quotas globaux de revendeur à 80 % ou 100 %. |
| **Surveillance**, **Alertes** | Problèmes qui ont duré plus longtemps que le délai d’alerte ; le tableau de bord montre combien sont nouveaux. |
| E-mail | Alertes de surveillance aux administrateurs confirmés, avis d’utilisation, logiciels malveillants trouvés, avis d’urgence de sécurité aux clients. |
