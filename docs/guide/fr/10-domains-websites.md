---
id: domains-websites
title: Domaines et sites web
roles: [admin, reseller, customer]
topics: [domains#domain-list, domain.overview#overview, domain.site#hosting, domain.programs#programs, domain.security#https]
keywords: [domaine, site web, redirection, transfert, sous-domaine, version de php, certificat, https, ssl, lets encrypt, serveurs de noms, statique, node.js, virus, clamd, téléverser]
---

Tout ce que vous hébergez se trouve sous un domaine : le site web, sa messagerie, ses bases de données et son DNS. Ce chapitre explique l’ajout d’un domaine, sa page, les paramètres de son site et son certificat.

## La liste des domaines {#domain-list}

**Domaines**, dans le menu, affiche vos domaines avec leur type, l’espace disque utilisé, le trafic et l’état. Choisissez un domaine, ou **Gérer**, pour ouvrir sa page. **Ouvrir le site** ouvre le site web ; **Supprimer** supprime définitivement le domaine avec son site et sa messagerie, une fois que vous avez saisi son nom ; la question indique ce qui part et ce qui reste. Ses bases de données restent sur le serveur de bases de données mais quittent le panneau ; supprimez-les donc d’abord si elles doivent partir aussi. Faites d’abord une sauvegarde (voir [Sauvegardes](guide:backups#backups)).

## Ajouter un domaine {#adding}

1. Cliquez sur **Ajouter un domaine**.
2. Saisissez le **Nom de domaine** sans `www`, par exemple `magaza.celikpanel.net`. Un sous-domaine s’ajoute de la même façon : `blog.magaza.celikpanel.net`.
3. Sous **À quoi sert ce domaine ?**, choisissez **Site web** ; **Transfert** si le domaine ne fait qu’envoyer ses visiteurs vers une autre adresse, puis saisissez l’**URL de destination** et choisissez le **Type de redirection** (301 ou 302) ; ou **DNS uniquement (sans site web)** si le site est hébergé ailleurs. Un domaine de redirection peut devenir un site web plus tard sous **Type de site**.
4. Laissez **Activer SSL (Let’s Encrypt)** coché si le domaine pointe déjà vers ce serveur.
5. Cliquez sur **Créer le domaine**.

Si vous avez demandé un certificat, la fenêtre l’attend, pendant une minute environ au plus. Laissez-la ouverte ; rien n’est envoyé deux fois. Si le certificat n’a pas pu être émis, le site est créé quand même et fonctionne sans HTTPS ; demandez-le plus tard comme décrit dans [Certificats et HTTPS](#https).

## La vue d’ensemble {#overview}

La page d’un domaine a une rangée de sections : **Vue d’ensemble**, **Site**, **Applications**, **Programmes**, **Fichiers**, **Messagerie**, **Bases de données**, **Domaine et DNS**, **Sécurité**, **Sauvegardes** et **Avancé**. Vous ne voyez que les sections qui concernent le domaine et votre compte. Une section en plusieurs parties les énumère sous **Sur cette page**. Une section que votre forfait ne comprend pas reste à sa place, grisée et avec un cadenas ; elle indique qui peut l’ajouter.

La ligne sous le nom du domaine montre son **Type**, sa **Version de PHP**, **SSL**, **Utilisation du disque** et le **Trafic** de ce mois.

**Connexion de ce domaine**, dans **Vue d’ensemble** et sous **Domaine et DNS**, indique si le nom pointe vers ce serveur. Tant que ce n’est pas le cas, rien de ce qui est hébergé ici ne répond pour lui. Deux voies sont proposées ; saisissez les valeurs auprès de l’entreprise où vous avez acheté le domaine :

- **Voie A** confie le DNS aux serveurs de noms de ce serveur. Les enregistrements de messagerie et les certificats sont alors gérés pour vous.
- **Voie B** laisse le DNS chez votre fournisseur actuel ; vous y ajoutez seulement les enregistrements d’adresse affichés.

Une modification chez le bureau d’enregistrement peut mettre de quelques minutes à plusieurs heures à se propager. La carte vérifie à nouveau d’elle-même toutes les trente secondes pendant 30 minutes ; **Vérifier à nouveau** vérifie aussitôt. Ne modifiez pas encore les enregistrements tant qu’elle indique que la modification se propage.

## Paramètres du site {#hosting}

La section **Site** contient ce qu’est le site et la façon dont les visiteurs y accèdent :

- **Type de site** : le **Type de projet** : **PHP**, **Statique**, **Node.js**, **Proxy inverse** ou **Transfert**. Choisissez-en un et cliquez sur **Appliquer**.
- **Paramètres PHP**, décrits plus bas, et **Redirections**, si votre forfait les comprend.

Les applications prêtes à l’emploi, comme WordPress, se trouvent dans la section **Applications**, juste après **Site** (voir [Applications](guide:apps-wordpress#catalogue)). Un programme que vous téléversez et les applications d’IA et d’automatisation se trouvent dans la section **Programmes** (voir [Programmes](#programs)).

La partie **Noms** de **Domaine et DNS** contient **Racine du site (document root)**, **Rediriger vers www** et **Alias de domaine**, des noms supplémentaires qui montrent le même site. La racine du site est affichée telle que la voient vos accès FTP, SFTP et SSH, par exemple `/example.com/public_html`. Elle appartient au site et ne change pas. **Dossiers protégés** se trouve sous **Sécurité**.

### Version de PHP {#php}

Un nouveau site web commence comme site statique. Pour utiliser PHP, allez à **Type de site** dans la section **Site**, choisissez **PHP**, sélectionnez une version et cliquez sur **Appliquer**. Pour changer de version plus tard, allez à **Paramètres PHP** dans la même section, choisissez-la sous **Version de PHP** et cliquez sur **Appliquer**. Seules les versions installées sur le serveur sont affichées ; si **PHP-FPM** manque, l’administrateur l’installe depuis **Composants**.

## Programmes {#programs}

La section **Programmes** est présente quand votre forfait comprend des programmes ou des applications d’IA, ou quand le site en exécute déjà un. Elle contient **Programmes et applications Python**, pour un programme que vous avez créé vous-même ou une application web Python, et **IA et automatisation** (voir [Applications d’IA et d’automatisation](guide:ai-apps#ai-apps)). Le programme ou l’application répond alors pour le domaine en HTTPS ; son retrait rend au site le type qu’il avait. Un domaine n’en exécute qu’un à la fois, et un site Node.js aucun ; dans ce cas, la section montre seulement ce que le site exécute déjà, ou n’est pas présente.

## Contrôle antivirus des fichiers téléversés {#program-scan}

Un programme qui reçoit des fichiers de visiteurs peut les faire contrôler par l’antivirus de ce serveur. Cochez **Ce programme peut faire contrôler les fichiers téléversés par l’antivirus** sous le programme et cliquez sur **Enregistrer** ; sur un site Node.js, la case se trouve sous ses variables d’environnement. Ce contrôle est désactivé tant que vous ne l’avez pas fait. L’enregistrement redémarre un programme en cours d’exécution.

C’est le programme lui-même qui demande le contrôle, et c’est lui qui décide de ce que devient un fichier contenant un virus. Le panneau lui donne l’adresse de l’antivirus dans la variable `CLAMD_SOCKET` ; si vous définissez vous-même cette variable, la vôtre est conservée. L’adresse utilise le protocole clamd, pour lequel la plupart des langages ont une bibliothèque prête à l’emploi : `PING`, `VERSION` et `INSTREAM`, avec des fichiers de 25 Mo au plus. Votre programme doit aussi savoir quoi faire quand la réponse est une erreur, car le serveur n’a peut-être pas d’antivirus ou celui-ci est peut-être en train de démarrer.

- L’autorisation vaut pour tout ce qui s’exécute avec le compte du site web : son programme, son PHP et ses tâches planifiées. Les autres sites web ne peuvent pas l’utiliser.
- Elle reste quand vous réinstallez le programme et disparaît quand le site web est supprimé. La restauration d’une sauvegarde du site web ne la change pas ; pour un site web créé à nouveau, elle est désactivée au départ.
- Sans cette autorisation, le serveur refuse la connexion du programme (« permission denied »), et le fichier n’est pas contrôlé. Faites en sorte que votre programme traite ce cas, et toute réponse qui se termine par `ERROR`, comme « non contrôlé », jamais comme « sain ».
- Si le serveur n’a pas d’antivirus, la page l’indique. Le programme fonctionne normalement ; le contrôle s’applique de lui-même une fois que l’administrateur a installé ClamAV.

## Certificats et HTTPS {#https}

Ouvrez **Sécurité** ; sa première partie est **Certificat (HTTPS)** :

1. Sous **Certificat gratuit (ACME)**, vérifiez l’**Adresse e-mail** et laissez **Activer le renouvellement automatique** coché.
2. Cliquez sur **Obtenir un certificat**.

L’autorité de certification doit pouvoir joindre le domaine sur ce serveur ; terminez donc d’abord **Connexion de ce domaine**. Un certificat gratuit se renouvelle de lui-même. **Certificat personnalisé** accepte un certificat que vous avez acheté : collez le **Certificat (PEM)** et la **Clé privée (PEM)**, puis cliquez sur **Téléverser le certificat**.

**Forcer HTTPS** envoie tous les visiteurs vers `https://`. N’activez **Activer HSTS** que lorsque HTTPS fonctionne durablement.

Si **SSL** indique **Configuré — demande votre attention**, le certificat existe, mais le serveur web ou le serveur de messagerie ne l’utilise pas encore. Ouvrez **Sécurité** et cliquez sur **Relancer l’activation**.
