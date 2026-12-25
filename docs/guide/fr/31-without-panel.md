---
id: without-panel
title: Gérer le serveur sans CelikPanel
roles: [admin]
topics: []
keywords: [indépendance, natif, systemd, nginx, postfix, bind, powerdns, clamav, virus, clamd, cron, certbot, licence, extérieur, sauvegarde des e-mails, doveadm import, restic, unlock]
---

CelikPanel fait fonctionner le serveur pour vous ; vos services ne lui appartiennent pas. Ce sont les services ordinaires du système d’exploitation, avec leurs fichiers de configuration habituels, et vous pouvez vous en occuper avec les outils standard.

## Ce qui continue de fonctionner {#keeps-running}

Quand le panneau est arrêté, injoignable ou en attente de sa licence, ceci continue de fonctionner :

- les sites web (nginx, PHP-FPM) et les applications Node.js ;
- la messagerie (Postfix, Dovecot) et le webmail ;
- le DNS (BIND ou PowerDNS), y compris la copie vers un serveur DNS secondaire ;
- les bases de données (MariaDB, PostgreSQL) ;
- les tâches planifiées, qui sont des crontabs ordinaires de l’utilisateur système de chaque site ;
- le renouvellement des certificats des sites, par le minuteur certbot du système lui-même.

## Ce qui a encore besoin du panneau {#needs-panel}

- le renouvellement des certificats propres au panneau et au serveur de messagerie, et de ceux de sites créés par d’anciennes versions, jusqu’à ce qu’ils soient réémis ;
- le rétablissement des règles du pare-feu au démarrage du système ;
- les sauvegardes planifiées des sites, les copies nocturnes des e-mails et l’envoi des unes et des autres vers un emplacement distant.

Le retrait de CelikPanel d’un serveur n’est pas encore pris en charge. Ne supprimez pas ses fichiers à la main.

## Les modifications que vous faites vous-même {#own-changes}

CelikPanel remarque vos propres modifications et ne les écrase pas sans rien dire :

- Le fichier de configuration d’un site affiche **Modifié en dehors de CelikPanel** sur sa page **Fichier de configuration** : choisissez **Prendre celui de CelikPanel**, **Garder le mien** ou **Fusionner à la main**.
- Le fichier d’un composant modifié après que la page l’a lu n’est pas écrasé ; rechargez-le et décidez.
- Le DNS modifié sur le serveur est conservé (voir [DNS et serveurs associés](guide:dns-servers#outside)).
- Les paramètres de recherche du serveur de messagerie, `/etc/dovecot/conf.d/95-celikpanel-search.conf`, sont conservés dès que vous les modifiez ; **Rechercher dans les messages** l’indique alors et ne modifie rien. Déplacez ce fichier ailleurs pour que le panneau l’écrive à nouveau.

L’analyse antivirus des e-mails continue aussi sans le panneau : les services `celikpanel-virus-scan@smtp` et `celikpanel-virus-scan@local` interrogent ClamAV pour chaque message. Pour la désactiver durablement, exécutez la commande ci-dessous ; les e-mails sont toujours distribués, sans analyse. Le panneau la laisse désactivée, même quand il redémarre ou est mis à jour, et l’indique sur la page du serveur de messagerie ; **Connecter** l’y réactive.

```
sudo systemctl disable --now celikpanel-virus-scan@smtp celikpanel-virus-scan@local
```

Tant que les e-mails sont analysés, seuls root et le groupe `clamav` peuvent atteindre ClamAV. Le programme d’un site web y accède depuis sa propre page : cochez **Ce programme peut faire contrôler les fichiers téléversés par l’antivirus** (voir [Contrôle antivirus des fichiers téléversés](guide:domains-websites#program-scan)). N’ajoutez pas le compte d’un site web au groupe `clamav` : tout membre de ce groupe peut arrêter l’antivirus ou lui faire lire d’autres fichiers.

Cet accès est un service à part, `celikpanel-virus-door`, et fonctionne sans le panneau. Il ne laisse passer que le contrôle d’un fichier envoyé, et seulement pour les comptes inscrits dans `/etc/celikpanel-virus-door/list/accounts`, un nom par ligne ; une modification y prend effet aussitôt. Seul root peut lire cette liste, et le système lui-même refuse tout autre compte. Un programme qui s’exécute en dehors du panneau obtient le même accès : ajoutez le nom de son compte sur une ligne à part, et faites en sorte que le programme s’adresse à `/run/celikpanel-virus-door/scan.sock`. Le panneau ne modifie que les lignes qui se terminent par son nom, et retire le service quand le dernier nom a disparu. Pour voir son état, le désactiver durablement et le réactiver :

```
sudo systemctl status celikpanel-virus-door.path celikpanel-virus-door.service
sudo systemctl disable --now celikpanel-virus-door.path celikpanel-virus-door.service
sudo systemctl enable --now celikpanel-virus-door.path
```

Le panneau le laisse désactivé si vous l’avez désactivé, et l’indique sur la page du programme.

Rechercher dans les messages est l’index propre au serveur de messagerie et fonctionne sans le panneau. Quand cette recherche est activée, pour indexer une boîte mail ou supprimer son index à la main :

```
sudo doveadm index -u info@example.com '*'
sudo doveadm -o mail_plugins/fts=yes -o mail_plugins/fts_flatcurve=yes fts flatcurve remove -u info@example.com '*'
```

Pour la désactiver à la main, réglez les deux extensions sur `no`, soit dans le fichier du panneau `/etc/dovecot/conf.d/95-celikpanel-search.conf` (le panneau conserve alors votre fichier modifié et l’indique), soit dans `/etc/dovecot/local.conf`, vérifiez les paramètres et rechargez :

```
mail_plugins {
  fts = no
  fts_flatcurve = no
}
```

```
sudo doveconf -n > /dev/null && sudo systemctl reload dovecot
```

Avant de retirer le paquet de l’index (`dovecot-flatcurve`), déplacez ailleurs à la fois le `95-celikpanel-search.conf` du panneau et le fichier propre au paquet, `/etc/dovecot/conf.d/90-fts-flatcurve.conf`, qui active l’index de lui-même. Le fichier 90 reste sur le disque même après la purge du paquet, car il est enregistré sous un autre paquet du serveur de messagerie (dovecot-ldap) ; s’il reste, le serveur de messagerie nomme un module qui n’existe plus et ne démarre pas. Vérifiez ensuite et rechargez :

```
sudo mv /etc/dovecot/conf.d/95-celikpanel-search.conf /etc/dovecot/conf.d/90-fts-flatcurve.conf /root/
sudo apt-get remove dovecot-flatcurve
sudo doveconf -n > /dev/null && sudo systemctl reload dovecot
```

Le panneau lui-même fonctionne sous la forme de deux services ; les redémarrer n’arrête pas les services hébergés :

```
sudo systemctl status celikpanel-panel celikpanel-agent
```

## Les copies nocturnes des e-mails {#mail-copies}

Les copies sont des dossiers ordinaires à côté des e-mails et peuvent être lues sans le panneau : `/var/mail/vhosts/.celikpanel-mail-nights/d<domain>/m<mailbox>/<copy>/`. Dans chaque copie, `mail` est la boîte mail telle que la garde le serveur de messagerie, `account.json` nomme son adresse et ses paramètres, `night.json` dit quand elle a été faite, et `webmail` contient les contacts et les paramètres du webmail. Seul root peut les ouvrir. Pour trouver les copies d’une boîte mail :

```
sudo -i
cd /var/mail/vhosts
sudo grep -rl --include=account.json '"info@example.com"' .celikpanel-mail-nights
```

Un plus grand nombre dans le nom d’une copie désigne une copie plus récente. Pour ramener ses messages dans la boîte mail, dans des dossiers placés sous **Restored**, travaillez sur une seconde copie, car le serveur de messagerie écrit dans ce qu’il lit ; il lui faut autant d’espace libre que les messages en occupent :

```
sudo cp -a .celikpanel-mail-nights/d12/m34/000021-20261222T023011Z-night/mail back
sudo chown -R vmail:vmail back
sudo doveadm import -u info@example.com maildir:/var/mail/vhosts/back Restored all
sudo rm -r back
```

`all` ramène tous les messages ; `mailbox Sent` à sa place ramène un seul dossier. Sans le panneau, aucune nouvelle copie n’est faite et aucune n’est supprimée. Un dossier `.celikpanel-mail-back` à côté des copies ne reste que si une récupération d’e-mails dans le panneau a été interrompue ; il contient des seconds noms de messages et peut être supprimé.

Quand les données du panneau ont été ramenées à un état antérieur, une nouvelle boîte mail peut recevoir un numéro qu’une autre avait. Le panneau ne copie alors rien pour elle et nomme le dossier des copies de l’autre boîte mail. Déplacez ce dossier ailleurs, et les copies de la nouvelle boîte mail commencent d’elles-mêmes :

```
sudo mv /var/mail/vhosts/.celikpanel-mail-nights/d12/m34 /var/mail/vhosts/.celikpanel-mail-nights/kept-m34
```

## Les copies distantes des e-mails {#mail-remote-copies}

Les copies à un [emplacement distant](guide:mail-backups#mail-remote) sont des dépôts ordinaires du programme `restic`, un pour chaque boîte mail. Elles peuvent être ouvertes sur n’importe quel ordinateur avec `restic` 0.14 ou une version ultérieure (`sudo apt install restic`), l’accès à l’emplacement et la phrase secrète de l’emplacement. Ce serveur n’est pas nécessaire.

Le dépôt d’une boîte mail est le dossier `SERVER/mail-NUMBER/DOMAIN-dNUMBER/box-NAME-mNUMBER` sous le dossier que vous avez donné à l’emplacement. Cherchez-le avec la page web du fournisseur ou avec `sftp` ; un nom qui se termine par `-2` est le deuxième dépôt de la même boîte mail. Sur un serveur SFTP :

```
P='sftp:backup@storage.example.com:/backups/panel.example.com/mail-0a1b2c3d/example.com-d12/box-info-m34'
```

Quand le serveur utilise un autre port, écrivez plutôt `sftp://backup@storage.example.com:2222//backups/…`, avec deux barres obliques avant le dossier. Sur un stockage compatible S3, avec l’adresse, le bucket et le dossier de l’emplacement :

```
read -r -p 'Access key ID: ' AWS_ACCESS_KEY_ID
read -r -s -p 'Secret: ' AWS_SECRET_ACCESS_KEY
export AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY
P='s3:https://s3.example.com/BUCKET/panel.example.com/mail-0a1b2c3d/example.com-d12/box-info-m34'
```

Affichez ensuite la liste des copies et ramenez la plus récente. `restic` demande la phrase secrète :

```
restic -r "$P" snapshots
restic -r "$P" restore latest --target mail-back
```

Une copie plus ancienne est désignée par son ID de la liste à la place de `latest`. Dans `mail-back`, vous trouvez ce que contient une copie nocturne : `mail` est la boîte mail telle que la garde le serveur de messagerie, un fichier par message, qui s’ouvre aussi comme du texte brut. Pour mettre les messages dans une boîte mail d’un serveur, dans des dossiers placés sous **Restored** :

```
sudo mv mail-back/mail /var/mail/vhosts/back
sudo chown -R vmail:vmail /var/mail/vhosts/back
sudo doveadm import -u info@example.com maildir:/var/mail/vhosts/back Restored all
sudo rm -r /var/mail/vhosts/back
```

Quand `restic` a été interrompu, son verrou peut rester, et le panneau indique qu’un autre programme a verrouillé les copies. Le panneau ne retire que ses propres verrous. Quand personne ne travaille avec les copies, retirez l’autre. `restic` retire un verrou dont l’exécution a pris fin sur le même ordinateur, et tout verrou de plus d’une demi-heure :

```
restic -r "$P" unlock
```

Quand quelqu’un a donné une autre phrase secrète aux copies, le panneau ne peut pas les ouvrir. La personne qui la connaît leur redonne la phrase secrète de l’emplacement ; `restic` demande l’actuelle, puis deux fois la nouvelle :

```
restic -r "$P" key passwd
```
