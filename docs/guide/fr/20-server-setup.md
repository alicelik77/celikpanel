---
id: server-setup
title: Première configuration du serveur
roles: [admin]
topics: [server-setup]
keywords: [assistant, configuration, premier serveur, code d’adhésion, deuxième serveur, serveur de noms, rôles]
---

L’assistant de configuration prépare un serveur neuf pour les sites web, la messagerie et le DNS. Il montre d’abord son plan et ne modifie rien tant que vous ne le lancez pas. Les données existantes sont conservées.

## Avec l’assistant ou à la main {#choice}

À la première connexion, le panneau demande comment préparer le serveur. **Configurer avec l’assistant** est la voie habituelle. Si vous choisissez de le configurer vous-même, vous pourrez ouvrir l’assistant plus tard depuis **Configuration du serveur**.

## Les étapes {#steps}

1. **Ce serveur :** **Le premier serveur**, ou **Rejoindre un serveur existant** pour un deuxième. Le premier serveur demande votre domaine principal.
2. **Nombre de serveurs :** **Un serveur** ou **Deux serveurs**. Avec deux, le second garde une copie du DNS.
3. **Ce qu’il fera :** cochez **Sites web**, **E-mail**, **DNS (liste du domaine)**. Chacun montre ce qu’il installe. Sur un serveur avec 4 Go de mémoire ou plus, **E-mail** installe aussi ClamAV ; les e-mails sont donc analysés à la recherche de virus. Un pare-feu qui préserve l’accès SSH et l’accès au panneau, ainsi que le renouvellement des certificats, sont toujours inclus.
4. **Noms :** l’adresse du panneau et l’adresse du serveur de messagerie.
5. **Où se trouve la liste DNS :** voir [Choix du DNS](#dns).
6. **Résumé :** ce qui sera configuré et ce qui ne sera pas touché. Cochez la confirmation et cliquez sur **Lancer la configuration vérifiée**.

D’autres étapes n’apparaissent que lorsqu’elles s’appliquent, par exemple pour reprendre des enregistrements existants. Tout ce qui empêche le lancement est affiché en premier, avec un bouton pour le corriger ou vérifier à nouveau.

## Choix du DNS {#dns}

| Choix | Ce qui se passe |
|---|---|
| **Sur mes propres serveurs** | Ce serveur utilise BIND ou PowerDNS. Avec deux serveurs, l’un est le serveur DNS principal et l’autre garde une copie. |
| **Chez un fournisseur DNS externe** | Aucun logiciel DNS n’est installé. Le panneau affiche les enregistrements à ajouter chez votre fournisseur ; il n’écrit pas chez celui-ci. |
| **Sur un autre CelikPanel** | La liste des domaines se trouve sur un autre panneau, relié avec un code de connexion à usage unique. |

## Pendant l’exécution {#progress}

Chaque étape affiche **En attente**, **En cours**, **Terminé**, **Échec** ou **En attente de votre action**. Le panneau redémarre une fois quand il sécurise son adresse. Vous pouvez fermer la page ; la configuration continue.

**Que saisir chez votre bureau d’enregistrement** affiche les serveurs de noms et leurs enregistrements IP (glue). Vous seul pouvez les saisir chez votre bureau d’enregistrement ; la carte passe d’elle-même à l’état correct une fois qu’ils sont visibles depuis Internet.

## Rattacher un deuxième serveur {#join}

1. Sur le premier serveur, cliquez sur **Créer un code d’adhésion**. Le code est affiché une seule fois et expire.
2. Sur le deuxième serveur, choisissez **Rejoindre un serveur existant**, saisissez l’adresse du premier serveur et le code, puis cliquez sur **Rejoindre**.

## Quand tout est terminé {#done}

**Votre serveur est prêt** affiche ce qu’il vous reste à faire, avec un bouton pour chaque point. Ajoutez ensuite votre premier site web. **Étendre la configuration** ajoute des rôles plus tard ; elle ne retire jamais rien. Pour en savoir plus sur le DNS : [DNS et serveurs associés](guide:dns-servers).

Quand la première configuration d’un nouveau serveur installe MariaDB ou PostgreSQL, sa dernière étape active CelikDBManager, qui permet de gérer les bases de données dans un navigateur : il écoute sur le port 1925 et peut être désactivé dans **Composants**. S’il ne peut pas être activé, le moteur de base de données est installé quand même, et l’écran final indique que l’outil est désactivé, pourquoi, et comment l’activer dans **Composants**. Une mise à jour ou une extension ultérieure n’active jamais l’outil d’elle-même.
