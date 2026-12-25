---
id: ai-apps
title: Applications d’IA et d’automatisation
roles: [admin, reseller, customer]
topics: [domain.programs.ai#ai-apps]
keywords: [ia, n8n, automatisation, flux de travail, open webui, retiré, blocage de sécurité]
---

**IA et automatisation**, dans la section **Programmes** d’un domaine, exécute sur un domaine une application comme n8n (automatisation de flux de travail). L’application s’exécute avec le propre compte du site dans un bac à sable fermé, n’écoute qu’à l’intérieur du serveur et s’ouvre à l’adresse du domaine en HTTPS.

## Avant l’installation {#ai-apps}

La page indique ce qui est encore nécessaire et qui le fournit :

- **Un site web et un certificat.** Les applications ne s’ouvrent qu’en HTTPS. Si le domaine n’a pas encore de certificat, obtenez-en d’abord un dans la section **Sécurité**.
- **Un sous-domaine séparé**, comme `n8n.ajans.celikpanel.net`, est préférable : le domaine montre l’application à la place de son site web. Les fichiers du site web restent et reviennent quand l’application est retirée.
- **L’offre.** Rien ne peut être installé tant que l’administrateur ne propose pas l’application, et votre forfait doit la comprendre. Sinon, la ligne indique à qui s’adresser.
- **Le serveur.** n8n a besoin de Node.js 24, que l’administrateur installe sous Composants → Node.js ; la ligne l’indique quand il manque.

## Installer {#installing}

1. Cliquez sur **Installer** à côté de l’application.
2. Saisissez l’**Adresse e-mail de l’administrateur de l’application** et le **Mot de passe de l’administrateur de l’application** (12 à 128 caractères). Vous vous connectez à l’application avec eux ; personne d’autre ne peut donc se l’approprier avant vous. CelikPanel ne conserve pas ce mot de passe.
3. Cochez que vous avez lu ce que l’application peut faire et les risques qui subsistent, puis confirmez.

L’installation s’exécute sur le serveur et peut prendre plusieurs minutes. Vous pouvez fermer la page ; à votre retour, elle montre chaque étape. Si une étape échoue, le message dit pourquoi et qui doit agir ; le journal de l’installation donne les détails.

## Utiliser l’application {#running}

**Ouvrir l’application** l’ouvre dans un nouvel onglet. La ligne indique si elle est **En cours d’exécution**, **Arrêté** ou **En cours d’exécution, mais ne répond pas encore**, et combien de mémoire elle utilise. Vous pouvez la **Démarrer**, l’**Arrêter**, la **Redémarrer** et lire son **Journal**. **Changer les clés** définit un nouveau mot de passe d’administrateur, ou remplace les clés de fournisseur de l’application là où elle en a.

Les limites de mémoire, de processeur et de processus sont fixées par l’administrateur pour chaque installation. Quand une version plus récente arrive avec une version du panneau, **Mettre à jour vers …** l’installe à côté de celle qui fonctionne et ne bascule que lorsqu’elle est prête.

## Blocage de sécurité {#hold}

L’administrateur peut placer une application sous blocage de sécurité, par exemple quand un problème de sécurité est publié. Toutes les installations de cette application s’arrêtent et ne peuvent être ni démarrées ni installées tant que le blocage n’est pas levé. Vos données restent. La levée du blocage ne démarre rien : redémarrez l’application vous-même.

## Pourquoi n8n n’est pas disponible par un revendeur {#n8n-resellers}

La licence de n8n limite le droit de le proposer à d’autres comme service hébergé. Il est donc fermé aux revendeurs et à leurs clients, et seuls les propres clients de l’administrateur peuvent l’utiliser. La ligne l’indique ; vous n’avez rien à faire.

## Open WebUI a été retiré {#withdrawn}

Open WebUI a été retiré du catalogue le 20 novembre 2026 : son installation demandait trop d’espace disque et de mémoire, et il ne peut pas fonctionner sur tous les systèmes pris en charge. Il ne peut plus être proposé, installé ni mis à jour. Une installation existante continue de fonctionner, l’indique sur son domaine, et peut y être arrêtée, démarrée ou retirée.

## Retirer l’application {#removing}

**Retirer l’application** supprime le service et ses fichiers de programme ; le domaine montre à nouveau son site web. Les données de l’application (flux de travail, conversations, sa base de données) restent dans son dossier, sauf si vous cochez **Supprimer aussi les données de l’application** et saisissez le domaine.

L’application ne dépend pas du panneau. C’est un service système ordinaire du serveur ; la page le nomme, et le propriétaire du serveur peut l’arrêter avec `sudo systemctl stop` suivi de ce nom.
