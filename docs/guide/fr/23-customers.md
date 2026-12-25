---
id: customers
title: Clients et abonnements
roles: [admin, reseller]
topics: [users]
keywords: [compte, client, revendeur, invitation, suspendre, bloquer, transférer, supprimer, se connecter en tant que]
---

**Utilisateurs** contient les comptes que vous gérez : revendeurs et clients pour l’administrateur, clients pour un revendeur.

## Créer un compte {#create}

Cliquez sur **Ajouter un compte**, remplissez **Nom d’utilisateur**, **E-mail** et **Rôle**, ainsi qu’un **Mot de passe**, ou cochez **Envoyer une invitation au lieu de définir un mot de passe** (valable 7 jours). **Droits** commence à **Illimité** ; choisissez-y un forfait ou des droits personnalisés (voir [Forfaits et droits](guide:plans-rights#plans)). Cliquez sur **Créer**.

## Bloquer ou suspendre {#suspend}

| Bouton | Ce qui s’arrête |
|---|---|
| **Bloquer la connexion** | Seulement la connexion. Les sites et la messagerie continuent de fonctionner. |
| **Suspendre les services** | Les sites indiquent qu’ils sont suspendus ; les e-mails sont mis en attente et les expéditeurs réessaient ; la connexion aux boîtes mail, les bases de données, le VPN, les tâches planifiées et l’accès aux fichiers s’arrêtent. |

La suspension demande un motif que voit le titulaire, et la suspension d’un revendeur suspend ses clients. Rien n’est supprimé ; **Réactiver les services** rétablit exactement ce qui fonctionnait. Une date de fin, ou 7 jours au-dessus de la limite d’espace disque, entraînent aussi une suspension ; celle due à l’espace disque prend fin d’elle-même une fois sous la limite.

## Transférer un abonnement {#transfer}

**Transférer un abonnement** : choisissez le **Nouveau titulaire**, **Vérifier le transfert**, puis **Transférer**. Laissez **Changer tous les mots de passe et toutes les clés** activé, pour que l’ancien titulaire ne garde aucun accès. Les droits et le quota global de la partie qui reçoit sont vérifiés d’abord.

L’administrateur transfère entre tous les comptes, un revendeur entre ses propres clients. **Demander un transfert**, utilisé par un client, arrive sous **Demandes de transfert**.

## Supprimer {#delete}

**Supprimer** ne fonctionne que si le compte ne contient plus rien d’actif ; sinon, le panneau nomme ce qui reste. L’onglet **Supprimables** affiche les abonnements suspendus et ce qu’ils contiennent encore. Supprimez d’abord leurs domaines et leurs bases de données.

:::warning
La suppression d’un domaine est irréversible. Faites d’abord une sauvegarde, ou suspendez plutôt.
:::

**Se connecter en tant que** ouvre le panneau comme ce client, pour regarder un problème ensemble. Le journal d’audit l’enregistre avec les deux noms.

**Changer le nom d’utilisateur** donne au client un nouveau nom pour se connecter. L’ancien nom ne permet plus de se connecter, et les sessions ouvertes du client prennent fin ; communiquez-lui son nouveau nom d’utilisateur.
