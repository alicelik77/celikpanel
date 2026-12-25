---
id: security
title: Sécurité : pare-feu, Fail2ban, urgences et logiciels malveillants
roles: [admin]
topics: [security]
keywords: [pare-feu, nftables, fail2ban, débannir, contrôle, urgence, retirer, clamav, logiciel malveillant, quarantaine, blocage, mises à jour]
---

**Sécurité** montre le pare-feu, les mises à jour de sécurité du système, Fail2ban et un **Contrôle de sécurité** en lecture seule.

## Pare-feu {#firewall}

Le pare-feu ferme tous les ports entrants sauf celui du panneau, celui de SSH et ceux des services en cours d’exécution ; l’installation ou la désinstallation d’un service les modifie. **Activer** demande d’abord une confirmation et s’applique aussitôt. **Enregistrer pour le prochain démarrage** conserve les règles après un redémarrage. **Désactiver** remet tous les ports à la valeur par défaut du système.

SSH n’est jamais fermé. Si SSH est installé mais n’écoute pas, l’activation est refusée jusqu’à ce que vous le démarriez. Sans SSH, vous devez confirmer que vous auriez besoin de la console de votre hébergeur si vous perdiez le panneau.

## Fail2ban et le contrôle de sécurité {#fail2ban}

Fail2ban bloque les adresses dont les tentatives de connexion échouent sans cesse. **Gérer Fail2ban** montre **Jails** et **IP bannies** avec **Débannir** ; sa configuration peut être lue mais pas encore modifiée ici.

Le **Contrôle de sécurité** vérifie le pare-feu, la connexion SSH, un redémarrage en attente, les signatures des mises à jour et le certificat du panneau. Il ne fait que lire ; **Relancer** le répète.

## Urgence de sécurité {#emergency}

PHP, Node.js, MariaDB et PostgreSQL sont les programmes sur lesquels fonctionnent directement les sites des clients ; eux seuls ont donc ces étapes. Quand l’un d’eux a une faille de sécurité et pas encore de correctif, ouvrez **Urgence de sécurité** en bas de sa propre page (**Composants**, puis **Gérer**), ou suivez son lien dans **Urgence de sécurité** sur cette page. Tant qu’une urgence est ouverte, sa ligne dans **Composants** indique **Urgence de sécurité ouverte**. Il y a quatre étapes, de la plus légère à la plus lourde :

1. Retirer (étape 1) : personne ne peut plus choisir cette version pour quelque chose de nouveau ; les sites qui l’utilisent continuent de fonctionner. Cette étape peut être annulée.
2. **Arrêt d’urgence (étape 2)** : la version est arrêtée et verrouillée ; les sites concernés affichent une page de maintenance.
3. **Faire passer les sites à une autre version (étape 3)** : les sites qui ne peuvent pas passer sont affichés.
4. **Désinstallation d’urgence (étape 4)** : le paquet disparaît. Les fichiers, les bases de données et les boîtes mail restent.

Les étapes 2 à 4 montrent qui est concerné et demandent un motif, la saisie du nom et votre mot de passe. Les clients et les revendeurs sont prévenus dans le panneau et par e-mail. Une fois un correctif installé, **Réactiver (correctif installé)** remet tout en service. Aucune étape ne supprime de données de clients.

Pour les **Applications d’IA et d’automatisation** proposées dans **Boutique**, **Blocage de sécurité** arrête toutes les installations en une fois sans supprimer de données ; après **Lever le blocage**, chaque titulaire redémarre la sienne.

## Recherche de logiciels malveillants {#malware}

Installez ClamAV depuis **Composants**. La section **Recherche de logiciels malveillants** d’un domaine propose **Analyser ce site** et **Analyser tous les sites de l’abonnement** ; l’administrateur peut aussi y cocher **Analyser chaque site toutes les semaines (tous les abonnements, en basse priorité)**.

Rien n’est supprimé automatiquement. **Mettre en quarantaine** isole un fichier trouvé, **Remettre en place** le rétablit, et **Supprimer définitivement** ne fonctionne que depuis la quarantaine. Le client, son revendeur et les administrateurs sont prévenus. Avec des signatures de plus de 7 jours, « rien trouvé » n’est pas une garantie complète.

## Analyse antivirus des e-mails {#mail-viruses}

Quand le serveur de messagerie et ClamAV sont tous deux installés, chaque message est analysé sans qu’il y ait quoi que ce soit à activer. La ligne en haut de la page du serveur de messagerie (**Composants**, Postfix, **Gérer**) indique l’état actuel et, si nécessaire, la seule étape à faire :

- **Installer ClamAV** : le serveur n’a pas d’antivirus. ClamAV utilise environ 1,1 Go de mémoire ; il n’est pas recommandé sur un serveur avec moins de 4 Go.
- **Connecter** : ClamAV est installé, mais les e-mails ne passent pas par lui, ou l’analyse a été désactivée à la main sur le serveur.
- **Démarrer** ou **Redémarrer** : ClamAV s’est arrêté ou ne répond pas.

L’antivirus n’arrête jamais la messagerie : s’il s’arrête, tombe en panne ou est désinstallé, les e-mails sont distribués sans analyse, aussitôt ou après une attente de quatre minutes au plus. Pendant que ClamAV renouvelle ses signatures de virus, les e-mails l’attendent, en général moins d’une minute. Quand vous désinstallez ClamAV, le panneau en détache d’abord la messagerie. Les messages de plus de 25 Mo et le contenu des archives protégées par mot de passe ne sont pas analysés.

Sur un serveur avec moins de 8 Go de mémoire, le panneau empêche ClamAV d’utiliser deux fois sa mémoire pendant le renouvellement de ses signatures ; une valeur que vous avez écrite vous-même n’est pas touchée.

## Mises à jour du système {#os-updates}

**Mises à jour de sécurité** affiche les mises à jour en attente et ne fait que lire. Sur Debian et Ubuntu, **Mises à jour automatiques ou manuelles** montre le seul fichier qui sera écrit ; confirmez avec **Écrire le fichier**. Le serveur n’est jamais redémarré par cette page. Sur Arch, elle donne un guide étape par étape.
