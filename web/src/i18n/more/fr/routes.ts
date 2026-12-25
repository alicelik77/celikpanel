// Written by scripts/translations.mjs; do not edit by hand.
export const routes: Record<string, Record<string, string>> = {
    apiTokens: {
        'apitok.title': 'Jetons d’API', // fa884c0e
        'apitok.desc': 'Permettez à vos propres programmes et scripts d’utiliser ce compte : afficher et modifier les domaines, les enregistrements DNS, les boîtes mail, les bases de données et les sauvegardes. Un jeton n’a jamais accès aux mots de passe, à la connexion à deux facteurs, aux autres jetons ni aux paramètres du serveur.', // 4ec9de4c
        'apitok.checking': 'Lecture de vos jetons d’API…', // 43c7f883
        'apitok.readFailed': 'Vos jetons d’API n’ont pas pu être lus ; aucun n’est donc affiché. Cela ne signifie pas qu’il n’y en a aucun. Rien n’a été modifié.', // 49570aa8
        'apitok.off.admin': 'L’API distante est désactivée sur ce serveur ; aucun jeton ne fonctionne donc maintenant. Activez-la dans Paramètres, Panneau.', // cfc25162
        'apitok.off.other': 'L’API distante est désactivée sur ce serveur ; aucun jeton ne fonctionne donc maintenant. L’administrateur peut l’activer.', // 8ef627bc
        'apitok.off.open': 'Ouvrir les paramètres', // 3f940108
        'apitok.refused.plan': 'Votre forfait n’inclut pas l’API distante ; vous ne pouvez donc pas créer de jeton, et ceux qui existent ne fonctionnent pas. Demandez à {grantor} d’inclure « API distante » dans votre forfait.', // 89560f67
        'apitok.refused.noSubscription': 'Ce compte n’a pas encore d’abonnement ; il ne peut donc pas utiliser l’API distante. Demandez à {grantor} d’attribuer un forfait.', // a7151af7
        'apitok.refused.impersonation': 'Les jetons sont créés par le titulaire du compte depuis sa propre connexion, et non avec « Se connecter en tant que ». Vous pouvez tout de même retirer un jeton ici.', // 9bd920e0
        'apitok.grantor.admin': 'l’administrateur', // 3633d78a
        'apitok.grantor.provider': 'votre hébergeur ({name})', // be4fbbc5
        'apitok.name': 'Nom', // dcd1d522
        'apitok.namePlaceholder': 'Par exemple : script de sauvegarde', // 730987f4
        'apitok.scope': 'Ce qu’il peut faire', // e4d4e49f
        'apitok.scope.read': 'Lecture seule', // 8ac76735
        'apitok.scope.manage': 'Lecture et modification', // 216c1101
        'apitok.expiry': 'Se termine après', // 9826e25b
        'apitok.days': '{n} {n|one=jour|other=jours}', // 901bac8a
        'apitok.password': 'Votre mot de passe actuel', // 4e2baa8d
        'apitok.code': 'Code à deux facteurs', // 1f5531e2
        'apitok.reauthHint': 'Un jeton est une clé durable de votre compte ; votre mot de passe est donc redemandé (ainsi que votre code à deux facteurs, s’il est activé).', // 12c0b5a6
        'apitok.reauthNeeded': 'Saisissez votre mot de passe actuel pour créer un jeton.', // 7ded400f
        'apitok.reauthNeededCode': 'Saisissez votre mot de passe actuel et le code à 6 chiffres de votre application d’authentification pour créer un jeton.', // f1ae647a
        'apitok.reauthFailed': 'Le mot de passe ou le code à deux facteurs n’est pas correct ; aucun jeton n’a donc été créé. Saisissez-les à nouveau.', // af494ea5
        'apitok.reauthLimited': 'Trop de tentatives de mot de passe ; aucun jeton n’a donc été créé. Attendez quelques minutes, puis réessayez.', // 7e5cc1f5
        'apitok.create': 'Créer un jeton', // 854dc3db
        'apitok.creating': 'Création du jeton…', // 5efb70f1
        'apitok.nameRequired': 'Donnez un nom au jeton (64 caractères au maximum) pour savoir plus tard où il est utilisé.', // 80c7048c
        'apitok.limit': 'Vous avez {n} jetons qui fonctionnent, le maximum pour un compte. Retirez d’abord un jeton que vous n’utilisez plus.', // 0d26cca5
        'apitok.made.title': 'Copiez votre nouveau jeton maintenant', // 013cadca
        'apitok.made.desc': 'Il n’est affiché que cette fois et CelikPanel ne le conserve pas. Gardez-le comme un mot de passe. Envoyez-le dans l’en-tête Authorization: Bearer <jeton>.', // 614b240c
        'apitok.made.copy': 'Copier', // e21f935f
        'apitok.made.copied': 'Copié', // 8d525e5f
        'apitok.made.done': 'Je l’ai enregistré', // d8163198
        'apitok.unknown': 'La réponse n’est pas arrivée ; on ne sait donc pas si un jeton a été créé. La liste a été relue : si un jeton que vous n’avez jamais vu y figure, retirez-le et créez-en un nouveau.', // 136e28bd
        'apitok.notRetained': 'Un jeton a été créé, mais sa réponse s’est perdue en route et il ne peut plus être affiché. Retirez le jeton le plus récent de la liste et créez-en un nouveau.', // fcb0eb55
        'apitok.empty': 'Aucun jeton d’API pour le moment.', // 6fb7242c
        'apitok.state.active': 'Fonctionne', // a92f0449
        'apitok.state.expired': 'Expiré', // 424a2551
        'apitok.state.ended': 'Terminé : votre mot de passe, votre adresse e-mail ou votre connexion à deux facteurs a changé après sa création, ou un administrateur a modifié le compte', // 8f48ecfa
        'apitok.created': 'Créé le {date}', // 76ea75f3
        'apitok.expires': 'expire le {date}', // c41d2792
        'apitok.lastUsed': 'dernière utilisation le {date} depuis {ip}', // 08f0ad52
        'apitok.neverUsed': 'jamais utilisé', // dd57c281
        'apitok.remove': 'Retirer', // c3812fc4
        'apitok.remove.title': 'Retirer le jeton « {name} » ?', // e7d7f6d8
        'apitok.remove.message': 'Les programmes qui l’utilisent cessent aussitôt de fonctionner. Un jeton retiré ne peut pas être rétabli ; vous pouvez en créer un nouveau.', // f5020c77
        'apitok.remove.progress': 'Retrait du jeton', // 10e5831a
        'apitok.remove.done': 'Le jeton a été retiré. Il ne fonctionne plus.', // 590d5db6
        'apitok.remove.failed': 'Le jeton n’a pas été retiré. {reason}', // 47ec0926
        'apitok.remove.unknown': 'La réponse n’est pas arrivée ; on ne sait donc pas si le jeton a été retiré. La liste a été relue ; retirez-le à nouveau s’il y figure encore.', // 327f963c
        'apitok.error.generic': 'Le serveur n’a pas accepté la demande ; rien n’a donc été modifié. Réessayez ; si cela se reproduit, l’administrateur peut consulter le journal du panneau.', // 1d436298
        'apitok.error.disabled': 'L’API distante a été désactivée entre-temps sur ce serveur ; aucun jeton n’a donc été créé.', // f8b3dfa8
        'apitok.error.permission': 'Votre forfait n’inclut pas l’API distante ; aucun jeton n’a donc été créé.', // 30f52307
        'apitok.switch.title': 'API distante', // b624938a
        'apitok.switch.desc': 'Permet aux comptes de créer des jetons d’API sur Mon compte pour leurs propres programmes. Désactivée jusqu’à ce que vous l’activiez.', // f4ffbbc6
        'apitok.switch.checking': 'Lecture de l’état de l’API distante…', // 8e5c2f47
        'apitok.switch.readFailed': 'Il n’a pas été possible de lire si l’API distante est activée. Rien n’a été modifié.', // 814d9cc5
        'apitok.switch.on': 'Activée : {n} {n|one=jeton fonctionne|other=jetons fonctionnent} sur ce serveur.', // c6f5dd72
        'apitok.switch.off': 'Désactivée : aucun jeton d’API ne fonctionne sur ce serveur.', // 80bc6921
        'apitok.switch.turnOn': 'Activer', // 5a1f096a
        'apitok.switch.turnOff': 'Désactiver', // 06f0e210
        'apitok.switch.onTitle': 'Activer l’API distante ?', // f34c5b6a
        'apitok.switch.onMessage': 'Les comptes dont le forfait inclut « API distante » (c’est le cas de tout forfait avec toutes les autorisations) peuvent alors créer des jetons sur Mon compte. Un jeton n’a accès qu’aux domaines, enregistrements DNS, boîtes mail, bases de données et sauvegardes de son propre compte, jamais aux mots de passe, aux autres comptes ni aux paramètres du serveur. Vous pouvez la désactiver à tout moment.', // d6a164c5
        'apitok.switch.offTitle': 'Désactiver l’API distante ?', // 2eb49cd3
        'apitok.switch.offMessage': 'Tous les jetons d’API de ce serveur cessent aussitôt de fonctionner. Les jetons sont conservés et fonctionnent à nouveau quand vous la réactivez.', // 3c2e0b8c
        'apitok.switch.progressOn': 'Activation de l’API distante', // 26069a03
        'apitok.switch.progressOff': 'Désactivation de l’API distante', // bb897e5d
        'apitok.switch.doneOn': 'L’API distante est activée.', // 11222076
        'apitok.switch.doneOff': 'L’API distante est désactivée. Aucun jeton ne fonctionne maintenant.', // e01ccac7
        'apitok.switch.failed': 'Le paramètre n’a pas été modifié. {reason}', // f077a231
        'apitok.switch.unknown': 'La réponse n’est pas arrivée ; on ne sait donc pas si le paramètre a changé. Il a été relu ; consultez la ligne ci-dessus.', // c2777f93
    },
    appsWords: {
        'appsw.db.notOffered': 'Les bases de données ne font pas partie de cet abonnement, et cette application en a besoin d’une. Demandez à {grantor} de les inclure.', // 8f82e717
        'appsw.db.notOffered.you': 'Les bases de données ne font pas partie de cet abonnement, et cette application en a besoin d’une. Vous les incluez pour ce client sur la page Utilisateurs.', // 65100fef
        'appsw.db.limit': 'La limite de bases de données de cet abonnement est atteinte, et cette application a besoin de sa propre base de données. Supprimez une base de données qui n’est plus utilisée, ou demandez un forfait plus grand à votre hébergeur.', // 0e5518a0
        'appsw.db.limit.administrator': 'La limite de bases de données de cet abonnement est atteinte, et cette application a besoin de sa propre base de données. Supprimez une base de données qui n’est plus utilisée, ou donnez à l’abonnement un forfait plus grand.', // f63d87a8
        'appsw.disk.subscription': 'Cet abonnement n’a plus assez d’espace disque pour cette application. Libérez de l’espace, ou demandez un forfait plus grand à votre hébergeur.', // b60f8b38
        'appsw.disk.subscription.administrator': 'Cet abonnement n’a plus assez d’espace disque pour cette application. Libérez de l’espace, ou donnez à l’abonnement un forfait plus grand.', // 40115c45
        'appsw.disk.server': 'Le serveur n’a pas de place pour cette application. L’administrateur du serveur peut en libérer.', // b188804e
        'appsw.disk.server.administrator': 'Le serveur a {free} Mo libres là où se trouvent les sites, et cette application a besoin d’environ {needed} Mo. Libérez de la place sur le serveur, puis installez-la.', // cf35a0fd
        'appsw.unmet': 'Ce site ne remplit pas l’un des prérequis de cette application. Demandez à votre hébergeur lequel.', // 1d68a621
        'appsw.unmet.administrator': 'Ce site ne remplit pas l’un des prérequis de cette application, et le serveur n’a pas indiqué lequel.', // 8cd51508
        'appsw.removedDatabaseKept': '{name} a été retiré, mais sa base de données {database} n’a pas pu l’être. Retirez-la sous Bases de données.', // 345ee41a
        'appsw.removedDatabaseKept.unnamed': '{name} a été retiré, mais sa base de données n’a pas pu l’être. Retirez-la sous Bases de données.', // 92016d92
    },
    dataTools: {
        'dbt.size': 'Taille', // 1af85190
        'dbt.tables': 'Tables', // e3fe2a3f
        'dbt.connections': 'Connexions ouvertes', // 93a2bb5e
        'dbt.reading': 'Lecture de la taille et des tables…', // a94809ae
        'dbt.unread': 'La taille et les tables n’ont pas pu être lues à l’instant ; la base de données elle-même n’est pas touchée.', // 16082189
        'dbt.connection': 'Informations de connexion', // 51bfffbc
        'dbt.host': 'Serveur', // aef7de28
        'dbt.port': 'Port', // 72e9a59f
        'dbt.database': 'Base de données', // fa7fe671
        'dbt.user': 'Nom d’utilisateur', // b82e11da
        'dbt.password': 'Mot de passe', // e7cf3ef4
        'dbt.passwordMade': 'Défini lors de la création de la base de données ; donnez-en un nouveau avec « Nouveau mot de passe » sous Utilisateurs ci-dessous.', // 49668b57
        'dbt.userMade': 'Créé avec la base de données.', // f56e0d9a
        'dbt.otherUsers': 'Créé avec la base de données ; les autres utilisateurs figurent sous Utilisateurs ci-dessous.', // 5fae5f56
        'dbt.export': 'Exporter', // 36648955
        'dbt.import': 'Importation', // 2cff9baa
        'dbt.copy': 'Copier', // e21f935f
        'dbt.check': 'Vérifier', // 9d60841e
        'dbt.repair': 'Réparer les tables', // 1769133d
        'dbt.exportTitle': 'Exportation de {name}', // ae0a23d4
        'dbt.exportReady': 'L’exportation de {name} est en cours de téléchargement ({size}).', // 115193b5
        'dbt.importHeading': 'Importer un dump dans {name}', // 1a71f52a
        'dbt.importHint': 'Choisissez un fichier .sql ou .sql.gz (4 Gio au maximum). Une copie de sécurité de la base de données est d’abord créée et affichée sous Sauvegardes ; si le chargement s’arrête sur une erreur, la base de données est remise dans son état précédent.', // 695d26c8
        'dbt.importEmpty': 'Vider d’abord la base de données (recommandé pour un dump complet)', // 671d4079
        'dbt.importEmptyHint': 'Désactivé : le fichier est chargé par-dessus le contenu existant ; les tables de même nom sont remplacées par celles du fichier.', // 157974a6
        'dbt.importFile': 'Fichier de dump', // b33f0a95
        'dbt.importStart': 'Importation', // 2cff9baa
        'dbt.importConfirm': 'Charger {file} dans {name} ? Une copie de sécurité est d’abord créée.', // 9fddfb6d
        'dbt.importConfirmEmpty': 'Vider {name} et y charger {file} ? Une copie de sécurité est d’abord créée ; l’opération peut donc être annulée depuis la section « Sauvegardes ».', // b357dfd0
        'dbt.importTitle': 'Importation dans {name}', // b1b50c37
        'dbt.imported': '{file} a été chargé dans {name}. La copie de sécurité {safety} est conservée sous Sauvegardes.', // 237c1717
        'dbt.importBlockedClient': 'Le client MariaDB de ce serveur est trop ancien pour charger un fichier en toute sécurité ; l’importation est donc désactivée ici. L’administrateur met à jour les paquets MariaDB du serveur ; « Importer » fonctionne ensuite.', // 4429642a
        'dbt.importBlockedUser': 'Cette base de données n’a aucun utilisateur dont le mot de passe est enregistré pour charger le fichier. Ajoutez-lui un utilisateur dans la section « Bases de données » de son domaine ; « Importer » fonctionne ensuite.', // 5cad9de0
        'dbt.tooBig': 'Le fichier dépasse 4 Gio ; divisez-le ou demandez à votre administrateur.', // d1f6e081
        'dbt.uploadNote': '{done} sur {total} envoyés', // 8992b2fb
        'dbt.copyHeading': 'Copier {name} dans une nouvelle base de données', // 355d4ed2
        'dbt.copyHint': 'Pour tester des modifications sans risque. La copie est une nouvelle base de données avec son propre utilisateur, et elle compte dans la limite de bases de données du forfait.', // eab8fb91
        'dbt.copyName': 'Nom de la copie', // da50c072
        'dbt.copyStart': 'Créer la copie', // a631e0b7
        'dbt.copyTitle': 'Copie de {name}', // a26e7f39
        'dbt.copied': 'La copie {copy} est prête (utilisateur {user}).', // b287d48a
        'dbt.checkTitle': 'Vérification de {name}', // 290d4263
        'dbt.repairTitle': 'Réparation de {name}', // abd230b9
        'dbt.checkedOK': '{n} {n|one=table vérifiée|other=tables vérifiées} ; aucun problème trouvé.', // 78c9832a
        'dbt.checkedProblems': '{n} {n|one=table vérifiée|other=tables vérifiées} ; {p} à traiter :', // a2b1e269
        'dbt.selfRepairing': '{n} {n|one=table utilise|other=tables utilisent} un moteur qui se répare de lui-même (InnoDB) ; il n’y a pas d’étape de réparation.', // aafc8829
        'dbt.pgCheckOK': 'Statistiques actualisées et espace récupéré pour {n} {n|one=table|other=tables} (VACUUM ANALYZE). PostgreSQL maintient lui-même la cohérence de ses tables ; il n’y a donc pas d’étape de réparation.', // 4a97f1f6
        'dbt.close': 'Fermer', // 7d9eb7ac
        'opstep.dbExport.check': 'Vérification de la base de données', // be13860b
        'opstep.dbExport.dump': 'Écriture du dump de {name}', // 66f42b17
        'opstep.dbExport.ready': 'Préparation du téléchargement', // 8c2ba9ce
        'opstep.dbImport.upload': 'Envoi du fichier au serveur', // f745a176
        'opstep.dbImport.check': 'Vérification de la base de données et du forfait', // ad308a1a
        'opstep.dbImport.safety': 'Création de la copie de sécurité', // 1b15184c
        'opstep.dbImport.load': 'Chargement du fichier dans {name}', // 9054df08
        'opstep.dbImport.finish': 'Finalisation', // 0052205c
        'opstep.dbCopy.check': 'Vérification du nom et du forfait', // 8dedaf47
        'opstep.dbCopy.create': 'Création de {copy}', // 73370a88
        'opstep.dbCopy.copy': 'Copie des données', // c82a6251
        'opstep.dbCheck.check': 'Vérification de la base de données', // be13860b
        'opstep.dbCheck.check_tables': 'Vérification de chaque table', // 273ceb13
        'opstep.dbCheck.repair_tables': 'Réparation des tables', // b4d50e47
        'vst.title': 'Visiteurs', // 68f7d7fb
        'vst.hint': 'Comptés d’après le journal des accès propre à ce site : pages vues par des navigateurs, robots à part. Les visiteurs sont les adresses distinctes par jour (additionnées sur une semaine ou un mois) ; aucune adresse n’est conservée. Les pages sont affichées sans leur requête, les sites référents par leur nom.', // c878f8b1
        'vst.reading': 'Lecture des statistiques de visite…', // 2d896dc2
        'vst.unread': 'Les statistiques de visite n’ont pas pu être lues à l’instant. Le site lui-même n’est pas touché.', // 8bdce1a9
        'vst.readFailed': 'Le journal des accès n’a pas pu être lu à l’instant ; aujourd’hui et les jours les plus récents peuvent donc manquer ; les jours conservés auparavant sont affichés.', // fd7c4ba5
        'vst.partial': 'Le journal des accès est très volumineux ; seule sa partie la plus récente a donc été lue ; les jours plus anciens peuvent être incomplets.', // 4ed671e7
        'vst.today': 'Aujourd’hui', // 2b065c7c
        'vst.week': '7 derniers jours', // 0603deca
        'vst.month': '30 derniers jours', // f8f03fb4
        'vst.visitorsViews': 'visiteurs · {views} pages vues', // 2ea874da
        'vst.day': 'Jour', // 8f2364e1
        'vst.visitors': 'Visiteurs', // 68f7d7fb
        'vst.views': 'Pages vues', // fbd70afd
        'vst.hits': 'Requêtes', // ada27592
        'vst.sent': 'Envoyé', // c16bc82b
        'vst.none': 'Aucune visite enregistrée ces 7 derniers jours.', // 068d5653
        'vst.topPages': 'Pages les plus vues (7 jours)', // 28bcab54
        'vst.topReferrers': 'Principaux sites référents (7 jours)', // 48284c51
        'vst.noneYet': 'Aucun pour le moment.', // bd3ce633
        'ipl.title': 'Adresses IP', // 5cd222d9
        'ipl.hint': 'Les adresses de ce serveur. Chaque site répond sur chaque adresse ; chacune est donc partagée par tous les sites. Une adresse réservée à un seul site n’est pas encore proposée.', // 1df24849
        'ipl.reading': 'Lecture des adresses…', // f1f16a0f
        'ipl.unread': 'Les adresses du serveur n’ont pas pu être lues à l’instant. Rien n’a été modifié.', // 16803269
        'ipl.public': 'publique', // efa1f375
        'ipl.private': 'réseau privé', // b9501d0b
        'ipl.shared': 'partagée par {n} {n|one=site|other=sites}', // ba962444
        'dbu.newPassword': 'Nouveau mot de passe', // 3dd9df44
        'dbu.newPasswordFor': 'Nouveau mot de passe pour {user}', // db343aaa
        'dbu.newPasswordHint': 'Le nouveau mot de passe prend effet aussitôt et les connexions ouvertes de cet utilisateur sont fermées. Tout ce qui se connecte avec l’ancien mot de passe cesse de fonctionner tant qu’il n’a pas reçu le nouveau.', // 330c5f90
        'dbu.change': 'Changer le mot de passe', // 3f9c991f
        'dbu.title': 'Changement du mot de passe de {user}', // b11c45c4
        'dbu.done': 'Le mot de passe de {user} a été changé. Les sites et les programmes qui se connectent en tant que {user} ont besoin du nouveau mot de passe dans leur propre configuration (pour WordPress, DB_PASSWORD dans wp-config.php) ; sans lui, ils ne peuvent pas atteindre la base de données.', // d400b0de
        'dbu.doneApp': 'Le mot de passe de {user} a été changé, et le site {app} sur {domain} l’a reçu dans son fichier de configuration ; il continue donc de fonctionner. Tout autre programme qui se connecte en tant que {user} a lui aussi besoin du nouveau mot de passe.', // d6018e72
        'dbu.doneAppKept': 'Le mot de passe de {user} a été changé, mais le fichier de configuration du site {app} sur {domain} n’a pas été mis à jour ({detail}). Inscrivez-y maintenant le nouveau mot de passe ; d’ici là, le site ne peut pas atteindre sa base de données.', // b7729fc1
        'dbu.failed': 'Le mot de passe n’a pas été changé.', // 4bbd7368
        'dbu.unknown': 'La réponse n’est pas arrivée ; on ne sait donc pas si le mot de passe de {user} a changé. La liste a été relue ; si le site a cessé de fonctionner, définissez une nouvelle fois un nouveau mot de passe.', // cc922552
        'opstep.dbUserPassword.check': 'Vérification de {user} et du nouveau mot de passe', // ad17ac9e
        'opstep.dbUserPassword.password': 'Définition du nouveau mot de passe sur le serveur de bases de données', // baedcd0f
        'dbu.users': 'Utilisateurs', // 6b0cc904
        'dbu.noUsers': 'Aucun utilisateur n’a accès à cette base de données.', // 368a1fe3
        'dbu.accessOwner': 'créé avec la base de données', // e3412b7d
        'dbu.accessRead': 'lecture seule', // 1e5e3ce2
        'dbu.accessWrite': 'lecture et écriture', // f685a358
        'dbu.add': 'Ajouter un utilisateur', // eec5c73a
        'dbu.addHeading': 'Un nouvel utilisateur pour {database}', // af6f2a00
        'dbu.name': 'Nom', // dcd1d522
        'dbu.nameHint': '16 lettres minuscules, chiffres ou traits de soulignement au maximum. Le nom de la base de données est placé devant ; le nom complet est donc unique sur ce serveur.', // afa2f9c0
        'dbu.access': 'Accès', // ec5ba0ab
        'dbu.accessReadHint': 'Peut lire toutes les tables, y compris celles ajoutées plus tard ; ne peut rien modifier. Pour des rapports, des sauvegardes faites par un autre programme, ou un second site qui ne fait qu’afficher des données.', // 1474d235
        'dbu.accessWriteHint': 'Peut lire et modifier les données et ajouter des tables, comme l’utilisateur créé avec la base de données. Ne peut pas créer de bases de données ni d’utilisateurs.', // 820496cb
        'dbu.addStart': 'Ajouter l’utilisateur', // 9130990e
        'dbu.addTitle': 'Ajout de {user}', // be3f289c
        'dbu.addedRead': '{user} a été ajouté et peut lire {database}. Il se connecte avec le mot de passe que vous avez défini ; il ne peut rien modifier.', // 461c2284
        'dbu.addedWrite': '{user} a été ajouté et peut lire et modifier {database}. Il se connecte avec le mot de passe que vous avez défini.', // d6181091
        'dbu.addFailed': 'L’utilisateur n’a pas été ajouté.', // b44f9f15
        'dbu.addUnknown': 'La réponse n’est pas arrivée ; on ne sait donc pas si {user} a été ajouté. La liste a été relue : si {user} y figure, il a été ajouté ; sinon, ajoutez-le à nouveau.', // bd52efee
        'dbu.remove': 'Retirer l’utilisateur', // 84a18f0e
        'dbu.removeUser': 'Retirer {user}', // fa93a819
        'dbu.removeConfirm': 'Retirer {user} ? Il ne peut plus se connecter à {database}. La base de données, ses tables et ses données restent telles quelles ; tout ce qui se connecte en tant que {user} cesse de fonctionner.', // d6bc2212
        'dbu.removeTitle': 'Retrait de {user}', // a83467de
        'dbu.removed': '{user} a été retiré. {database} et ses données n’ont pas été modifiées.', // fdf730de
        'dbu.removeFailed': 'L’utilisateur n’a pas été retiré.', // 33d89126
        'dbu.removeUnknown': 'La réponse n’est pas arrivée ; on ne sait donc pas si {user} a été retiré. La liste a été relue : si {user} y figure encore, retirez-le à nouveau.', // 853aab9d
        'opstep.dbUserAdd.check': 'Vérification du nom, du mot de passe et du forfait', // 80746991
        'opstep.dbUserAdd.create': 'Création de {user} sur le serveur de bases de données et attribution de son accès', // aa5010a0
        'opstep.dbUserRemove.check': 'Vérification de {user}', // a7bea27c
        'opstep.dbUserRemove.delete': 'Retrait de {user} et de son accès du serveur de bases de données', // fc23bd79
        'err.DATABASE_USER_EXISTS': 'Un utilisateur de ce nom existe déjà sur ce serveur de bases de données. Choisissez un autre nom ; rien n’a été modifié.', // 05a5f461
        'err.DATABASE_NAME_TOO_LONG': 'Le nom de base de données {name} est trop long de {over}. Choisissez un nom plus court, ou avec moins de tirets bas (chaque tiret bas compte pour deux caractères). Rien n’a été modifié.', // 28586961
        'err.DATABASE_USER_NAME_INVALID': 'Le nom doit comporter de 1 à 16 lettres minuscules, chiffres ou traits de soulignement, ne pas être « user », et ne pas dépasser 63 caractères avec le nom de la base de données. Rien n’a été modifié.', // ca43c08f
        'err.DATABASE_USER_ENGINE_FAILED': 'Le serveur de bases de données ne l’a pas fait ; rien n’a changé dans la liste. Réessayez ; si cela échoue encore, l’administrateur trouve la raison dans le journal du panneau.', // b68b7193
        'err.DATABASE_USER_MADE_WITH_DATABASE': 'Cet utilisateur a été créé avec la base de données et ne part qu’avec elle : supprimer la base de données le retire. Rien n’a été modifié.', // 3651e302
        'err.DATABASE_USER_USED_ELSEWHERE': 'Cet utilisateur a aussi accès à une autre base de données ; il n’est donc pas retiré d’ici. Rien n’a été modifié ; retirez d’abord son accès dans la section « Bases de données » du domaine.', // f01b2f1f
        'err.DATABASE_ACCOUNT_REFUSED': 'CelikPanel n’a pas modifié ce compte de base de données. Rien n’a été modifié. C’est l’administrateur du serveur qui en décide.', // 92786038
        'err.DATABASE_ACCOUNT_REFUSED.privileged': 'L’utilisateur de base de données {user} détient des droits d’administrateur sur le serveur de bases de données ; CelikPanel ne l’a donc pas modifié. Rien n’a été modifié. C’est l’administrateur du serveur qui décide de ce compte.', // 9b777f23
        'err.DATABASE_ACCOUNT_REFUSED.member': 'L’utilisateur de base de données {user} est membre d’un autre rôle PostgreSQL, ce qui n’est le cas d’aucun utilisateur créé par CelikPanel ; CelikPanel ne l’a donc pas modifié. Rien n’a été modifié. C’est l’administrateur du serveur qui décide de ce compte.', // e1da4aeb
        'err.DATABASE_ACCOUNT_REFUSED.absent': 'L’utilisateur de base de données {user} n’est pas sur le serveur de bases de données. Rien n’a été modifié.', // 1ea2161a
        'err.DATABASE_ACCOUNT_REFUSED.unreadable': 'Ce que l’utilisateur de base de données {user} détient sur le serveur de bases de données n’a pas pu être lu ; CelikPanel ne l’a donc pas modifié. Rien n’a été modifié. L’administrateur du serveur vérifie que le serveur de bases de données répond ; l’étape peut ensuite être répétée.', // 9a3206f3
        'err.DATABASE_ACCOUNT_REFUSED.system_database': 'CelikPanel ne modifie jamais la base de données système propre au serveur de bases de données. Rien n’a été modifié.', // 92094fc7
        'err.DATABASE_ACCOUNT_REFUSED.unsupported_engine': 'Ce serveur utilise MySQL à la place de MariaDB ; CelikPanel ne gère les comptes de base de données que sur MariaDB ; il n’a donc pas modifié l’utilisateur de base de données {user}. Rien n’a été modifié. L’administrateur du serveur effectue la modification sur le serveur lui-même.', // 2e81d15f
        'err.DATABASE_ACCOUNT_REFUSED.owns_objects': 'L’utilisateur de base de données {user} possède des tables ou d’autres objets dans cette base de données ; il n’a donc pas été retiré. Rien n’a été modifié. L’administrateur du serveur les attribue d’abord à l’utilisateur propre à la base de données, sur le serveur (la commande figure dans le chapitre Bases de données du guide d’utilisation), puis retire à nouveau l’utilisateur ici.', // c991ff23
        'dbt.fromSite': 'Pour le site sur ce serveur', // 75612451
        'dbt.fromComputer': 'Depuis votre ordinateur', // ffce0d7d
        'dbt.tunnelIntro': 'La base de données n’accepte que les connexions venant de ce serveur ; un outil de bureau (pgAdmin, DBeaver, HeidiSQL) se connecte donc par un tunnel SSH. Remplissez la partie SSH de la connexion, puis la partie base de données :', // 51b6c136
        'dbt.sshHost': 'Hôte SSH', // 7e873f33
        'dbt.sshPort': 'Port SSH', // 9ffa7382
        'dbt.sshUser': 'Utilisateur SSH', // cc0d7b28
        'dbt.sshUserValue': 'root, ou votre propre compte d’administrateur (votre clé SSH ou votre mot de passe)', // 42595409
        'dbt.tunnelToolsMaria': 'DBeaver : l’onglet SSH de la connexion. HeidiSQL : type de réseau « MariaDB or MySQL (SSH tunnel) ». L’utilisateur de base de données et le mot de passe sont ceux ci-dessus.', // 8948fdb1
        'dbt.tunnelToolsPg': 'pgAdmin : l’onglet SSH Tunnel du serveur. DBeaver : l’onglet SSH de la connexion. L’utilisateur de base de données et le mot de passe sont ceux ci-dessus.', // 0f96efd6
        'dbt.noRemoteUseTool': 'La connexion depuis votre ordinateur n’est pas encore possible : la base de données n’accepte que les connexions venant de ce serveur. Ouvrez {tool} dans le panneau (Outils de base de données ci-dessous) et connectez-vous avec l’utilisateur et le mot de passe ci-dessus.', // 9cebf6e0
        'dbt.noRemoteAskTool': 'La connexion depuis votre ordinateur n’est pas encore possible : la base de données n’accepte que les connexions venant de ce serveur. Dans le navigateur, elle se gère avec CelikDBManager, une fois que votre hébergeur l’a activé.', // b3ca8c34
        'dbt.noRemoteOpenTool': 'La connexion depuis votre ordinateur n’est pas encore possible : la base de données n’accepte que les connexions venant de ce serveur. Dans le navigateur, elle se gère avec CelikDBManager : cliquez sur « Ouvrir » pour cette base de données.', // 12ddb3bd
        'dbt.noRemote': 'La connexion depuis votre ordinateur n’est pas encore possible : la base de données n’accepte que les connexions venant de ce serveur.', // 8978d866
        'dbt.importChooseFirst': 'Choisissez d’abord un fichier.', // a4886486
        'dbu.fullName': 'Nom complet :', // 9264a6ad
    },
    dbLimitsWords: {
        'pnow.database_limits_unapplied.title': 'Les limites des bases de données n’ont pas atteint {value} {value|one=utilisateur|other=utilisateurs} de base de données : {domain}', // b6c712d3
        'pnow.database_limits_unapplied.title_record': 'La liste des utilisateurs de base de données que les limites n’ont pas atteints n’a pas pu être lue', // 15eee6ed
        'pnow.database_limits_unapplied.agent': 'L’agent de CelikPanel n’a pas répondu ; rien n’a donc été envoyé et ces utilisateurs gardent leurs limites précédentes. L’administrateur vérifie l’agent (sudo systemctl status celikpanel-agent), puis clique sur « Appliquer à nouveau » ; le passage horaire réessaie aussi.', // e6f82764
        'pnow.database_limits_unapplied.prerequisite': 'Leur serveur de bases de données n’est pas en cours d’exécution ; rien n’a donc été modifié et ils gardent leurs limites précédentes. Le propriétaire du serveur le démarre sur le serveur (par exemple sudo systemctl start postgresql ou mariadb), puis clique sur « Appliquer à nouveau » ; le passage horaire réessaie aussi.', // d29fe763
        'pnow.database_limits_unapplied.connection': 'Leur serveur de bases de données est en cours d’exécution, mais il a refusé la connexion ; rien n’a donc été modifié. L’administrateur vérifie le serveur de bases de données, puis clique sur « Appliquer à nouveau » ; le passage horaire réessaie aussi.', // 1fa11725
        'pnow.database_limits_unapplied.refused': 'L’agent de CelikPanel n’a pas modifié ces utilisateurs, car ce ne sont pas des utilisateurs de base de données ordinaires d’un site ; rien n’a été modifié. C’est l’administrateur du serveur qui décide de ces comptes ; « Appliquer à nouveau » fait un nouvel essai.', // 47315203
        'pnow.database_limits_unapplied.failed': 'Le serveur de bases de données a refusé une limite pour ces utilisateurs ; une limite refusée n’a pas été écrite. Supprimez la cause, puis cliquez sur « Appliquer à nouveau » ; le passage horaire réessaie aussi.', // 22dabc3c
        'pnow.database_limits_unapplied.unknown': 'On ne sait pas si ces utilisateurs ont les limites du forfait. Cliquez sur « Appliquer à nouveau » : chaque utilisateur est d’abord lu, et seule une limite qui diffère du forfait est réécrite ; cette ligne reste jusqu’à ce que les valeurs aient été relues.', // 6b791af9
        'pnow.database_limits_unapplied.why': 'Pourquoi : {reason}. Le détail figure dans le journal du panneau.', // b1c8f35b
        'pnow.database_limits_unapplied.reason.agent_unreachable': 'l’agent n’a pas répondu', // f0762d4a
        'pnow.database_limits_unapplied.reason.server_not_running': 'le serveur de bases de données n’est pas en cours d’exécution', // ca06ef96
        'pnow.database_limits_unapplied.reason.connection_refused': 'le serveur de bases de données a refusé la connexion (authentification refusée, trop de connexions ou démarrage encore en cours)', // 810165f4
        'pnow.database_limits_unapplied.reason.refused_privileged': 'l’utilisateur détient des droits d’administrateur sur le serveur de bases de données', // d08360ab
        'pnow.database_limits_unapplied.reason.refused_member': 'l’utilisateur est membre d’un autre rôle PostgreSQL', // 0e05007f
        'pnow.database_limits_unapplied.reason.refused_not_recorded': 'l’utilisateur n’est pas l’un des utilisateurs de base de données de sites de CelikPanel sur ce serveur', // 70f3c73f
        'pnow.database_limits_unapplied.reason.refused_absent': 'l’utilisateur n’est pas sur le serveur de bases de données', // 14eee73f
        'pnow.database_limits_unapplied.reason.engine_refused': 'le serveur de bases de données a refusé une instruction', // 2e81ec4c
        'pnow.database_limits_unapplied.reason.result_unknown': 'la réponse s’est perdue', // 9c5046c6
        'pnow.database_limits_unapplied.reason.not_known_yet': 'le panneau a redémarré avant d’arriver à ces utilisateurs', // ca837b7a
        'pnow.database_limits_unapplied.reason.server_record_unreadable': 'les données enregistrées sur le serveur de bases de données n’ont pas pu être lues', // 9b704f4b
        'pnow.database_limits_unapplied.reason.record_unreadable': 'la liste de ces utilisateurs tenue par le panneau n’a pas pu être lue ; « Appliquer à nouveau » la reconstruit à partir de tous les utilisateurs de base de données', // 7bd77b73
        'pnow.database_limits_unapplied.action': 'Appliquer à nouveau', // 7cb21272
        'pnow.database_limits_unapplied.step': 'Application des limites aux utilisateurs de base de données', // a63dfcc3
        'pnow.database_limits_unapplied.done': 'Les utilisateurs de base de données indiqués ont maintenant leurs limites.', // 7a66bc13
        'pnow.database_limits_unapplied.still': '{n} {n|one=utilisateur de base de données n’a toujours pas reçu ses limites|other=utilisateurs de base de données n’ont toujours pas reçu leurs limites} ; la ligne indique pourquoi.', // ec9affd6
        'pnow.database_limits_unapplied.notKnownYet': 'Le panneau n’exécute plus la nouvelle application des limites que suivait cette fenêtre (il a été redémarré) ; on ne sait donc pas encore si les utilisateurs ont leurs limites. Cliquez sur « Appliquer à nouveau ».', // 5e139f8b
        'plans.dbLimits.title': 'Enregistrement du forfait', // 3a08b04e
        'plans.dbLimits.step': 'Application des limites aux utilisateurs de base de données…', // 2a1beddd
        'plans.dbLimits.confirmFirst': 'Rien n’a encore été enregistré : confirmez d’abord ce que fait la modification.', // e519b9bb
        'plans.dbLimits.lost': 'La réponse s’est perdue ; on ne sait donc pas si le forfait a été enregistré ; la liste est relue avant tout nouvel envoi.', // 39289abf
        'plans.dbLimits.saved': 'Le forfait est enregistré, et chaque utilisateur de base de données a ses limites.', // d92541d8
        'plans.dbLimits.notApplied': 'Enregistré. Les limites de bases de données du forfait n’ont pas atteint {n} {n|one=utilisateur|other=utilisateurs} de base de données ({users}). « Problèmes actuels » les nomme, indique pourquoi et propose « Appliquer à nouveau ».', // 81cdfeee
        'plans.dbLimits.notAppliedReseller': 'Enregistré. Les limites de bases de données du forfait n’ont pas encore atteint {n} {n|one=utilisateur|other=utilisateurs} de base de données ({users}). L’administrateur du serveur s’en occupe ; vous n’avez rien à faire.', // 6816d7f1
        'plans.dbLimits.running': 'Enregistré. Les limites de bases de données du forfait sont encore en cours d’application à {n} {n|one=utilisateur|other=utilisateurs} de base de données ; « Problèmes actuels » nomme ceux qu’elles n’atteignent pas.', // fd264e26
        'plans.dbLimits.runningReseller': 'Enregistré. Les limites de bases de données du forfait sont encore en cours d’application à {n} {n|one=utilisateur|other=utilisateurs} de base de données ; l’administrateur du serveur s’occupe de ceux qu’elles n’atteignent pas ; vous n’avez rien à faire.', // 2c626fa4
    },
    dbManager: {
        'dbm.title': 'CelikDBManager', // c0948860
        'dbm.hint': 'Affichez et modifiez les tables de cette base de données dans votre navigateur. L’outil s’ouvre avec l’utilisateur de la base de données ; vous n’avez pas de mot de passe à saisir.', // 5f8f2617
        'dbm.idle': 'CelikDBManager se ferme après 4 heures sans utilisation.', // 68fb388f
        'dbm.open': 'Ouvrir', // ed077f3d
        'dbm.openLabel': 'Ouvrir {name} dans CelikDBManager', // f15849ef
        'dbm.opening': 'Ouverture de CelikDBManager…', // 761794c8
        'dbm.signingIn': 'Connexion en tant que {user}…', // 9041474b
        'dbm.signingInNoName': 'Connexion…', // 8b9d3de8
        'dbm.blocked': 'Votre navigateur n’a pas ouvert la fenêtre. Cliquez sur le bouton pour ouvrir CelikDBManager.', // 0d1209e4
        'dbm.policy': 'Votre navigateur a empêché la fenêtre d’ouvrir CelikDBManager. Cliquez sur le bouton pour l’ouvrir.', // 10e9e59f
        'dbm.blockedButton': 'Ouvrir CelikDBManager', // ed675061
        'dbm.reload': 'Votre navigateur n’a pas laissé cette page ouvrir CelikDBManager. Rechargez la page, puis cliquez à nouveau sur « Ouvrir ».', // 52cdb7a4
        'dbm.pageFailed': 'La nouvelle fenêtre n’a pas affiché la page du panneau ; CelikDBManager ne s’est donc pas ouvert. Cliquez à nouveau sur « Ouvrir ».', // accec1fc
        'dbm.noAnswer': 'Le panneau n’a pas répondu ; CelikDBManager ne s’est donc pas ouvert. Vérifiez la connexion, puis cliquez à nouveau sur « Ouvrir ».', // 4f338b1c
        'dbm.badAnswer': 'La réponse du panneau n’a pas indiqué l’adresse propre à CelikDBManager ; rien n’a donc été ouvert. Cliquez à nouveau sur « Ouvrir » ; si cela se reproduit, prévenez votre administrateur.', // a808bfb7
        'dbm.tooMany': '« Ouvrir » a été utilisé trop souvent en peu de temps. Attendez une minute, puis cliquez à nouveau sur « Ouvrir ».', // 5299a55d
        'dbm.hostInvalid': 'CelikDBManager ne s’ouvre que si le panneau est ouvert sous son propre nom. Ouvrez le panneau à son nom, puis cliquez à nouveau sur « Ouvrir ».', // c77a967a
        'dbm.refused': 'Le panneau n’a pas ouvert CelikDBManager. Connectez-vous à nouveau au panneau, puis cliquez à nouveau sur « Ouvrir ».', // b806c255
        'dbm.reading': 'Lecture de l’état de CelikDBManager…', // d0b092e7
        'dbm.unread': 'L’état de CelikDBManager n’a pas pu être lu. Rien n’a été modifié.', // 0adf5d3b
        'dbm.checkAgain': 'Vérifier à nouveau', // fb7099ad
        'dbm.waitOver': 'Il n’est pas encore prêt. Cliquez sur « Vérifier à nouveau » pour relire son état.', // ae16ab1a
        'dbm.fix.setNewPassword': 'Définir un nouveau mot de passe', // 887a560b
        'dbm.fix.components': 'Ouvrir Composants', // 6e8e28b3
        'dbm.fix.engine': 'Ouvrir la page {engine}', // 9e349a90
        'dbm.offer.button': 'Activer CelikDBManager', // 0c80e0b9
        'dbm.offer.waiting': 'Le panneau ouvre le port de CelikDBManager. Vous n’avez rien à faire ; « Ouvrir » fonctionne dès qu’il est prêt.', // d2ecf662
        'dbm.offer.ready': 'CelikDBManager est activé. Vous pouvez maintenant cliquer sur « Ouvrir ».', // fd120d0d
        'dbm.offer.readyElsewhere': 'CelikDBManager est activé. Vous pouvez cliquer sur « Ouvrir » à côté de chaque base de données, dans cette liste ou dans la section « Bases de données » de l’abonnement.', // cf88713b
        'dbm.entry.version': 'Version {version}', // a1874512
        'dbm.fw.letIn': 'Autoriser le port 1925', // a3ed0312
        'dbm.fw.letInFailed': 'Le pare-feu de CelikPanel n’a pas autorisé le port 1925. Rien d’autre n’a été modifié. La page Pare-feu indique pourquoi.', // d425378f
        'dbm.fw.noAnswer': 'Le panneau n’a pas répondu ; on ne sait donc pas si le port 1925 a été autorisé. L’état est en cours de relecture.', // 9f941e9d
        'dbm.fw.firewallPage': 'Aller à la page Pare-feu', // 906efe31
        'dbm.op.title': 'Activation de CelikDBManager', // 33cd1e14
        'dbm.op.failedTitle': 'CelikDBManager n’a pas pu être activé', // bc2ec47d
        'dbm.op.status': 'Le panneau active CelikDBManager sur ce serveur…', // f4872e89
        'dbm.op.recovering': 'Vérification de l’arrivée de la demande d’activation de CelikDBManager sur le serveur…', // 9b2c5f2a
        'dbm.op.failedChecking': 'CelikDBManager n’a pas été activé. Vérification de son état sur le serveur.', // 55d64bf4
        'dbm.op.failed': 'CelikDBManager n’a pas pu être activé sur le serveur.', // 5dc69ae5
        'dbm.op.hint': 'L’activation continue sur le serveur même si vous fermez ou rechargez cette page. À votre retour, cette page la retrouve et montre où elle en est ; elle ne la lance jamais une seconde fois. Les autres modifications dans le panneau attendent que le résultat soit connu.', // bdaa611c
        'dbm.op.failedHint': 'L’erreur est enregistrée. Le panneau vérifie ce qui a changé avant de permettre une autre modification. Il n’essaie pas d’activer à nouveau l’outil de lui-même.', // 25cfc305
        'dbm.op.failedConnectionHint': 'CelikDBManager n’a pas été activé, et son état ne peut pas être vérifié maintenant. Vérifiez la connexion au panneau ; le panneau relance la vérification, et non l’activation.', // 1daa2953
        'dbm.op.uncertainHint': 'Le dernier état n’est pas encore confirmé. Le panneau vérifie la même demande ; ne cliquez pas à nouveau sur « Activer ».', // 02677c4a
        'dbm.op.verifyingHint': 'Le travail du serveur est terminé. Le panneau lit l’état de l’outil avant de permettre une autre modification.', // a0a5b1d8
        'dbm.op.reloadHelp': 'Recharger la page retrouve la même opération ; cela n’active pas l’outil une seconde fois.', // f44aa6d8
        'dbm.op.done': 'CelikDBManager est activé.', // 35288f44
        'dbm.op.dismiss': 'Fermer ce message', // 7a8bead4
    },
    dbManagerPassword: {
        'dbmpw.offer': 'Saisir le mot de passe actuel', // 3e2b5dfb
        'dbmpw.second': 'Vous ne le connaissez pas ? Définissez un nouveau mot de passe. Les sites et les programmes qui utilisent l’ancien ne peuvent plus se connecter tant que vous ne leur avez pas donné le nouveau.', // 9f6a2876
        'dbmpw.title': 'Saisir le mot de passe actuel', // 3e2b5dfb
        'dbmpw.intro': 'Saisissez le mot de passe actuel de l’utilisateur de base de données {user}. Le panneau le vérifie auprès de la base de données et ne le conserve que si elle l’accepte. Rien ne change sur le serveur de bases de données.', // 55d90c25
        'dbmpw.field': 'Mot de passe actuel', // 72ed2bd7
        'dbmpw.check': 'Vérifier et conserver', // f52a1296
        'dbmpw.cancel': 'Annuler', // 19766ed6
        'dbmpw.close': 'Fermer', // 7d9eb7ac
        'dbmpw.typeFirst': 'Saisissez le mot de passe pour le vérifier.', // fe7b41d4
        'dbmpw.stepCheck': 'Vérification du mot de passe auprès de la base de données', // 04aa9431
        'dbmpw.stepKeep': 'Enregistrement du mot de passe dans le panneau', // 6b68ee61
        'dbmpw.kept': 'La base de données a accepté le mot de passe et le panneau le conserve. « Ouvrir » fonctionne maintenant.', // 78a29f3a
        'dbmpw.unknown': 'Le panneau n’a pas répondu ; on ne sait donc pas si le mot de passe a été conservé. Fermez cette fenêtre ; la ligne de la base de données montre si « Ouvrir » fonctionne maintenant.', // 7f17c537
        'dbmpw.refused': 'Le panneau n’a pas accepté cette demande ; rien n’a donc été conservé. Fermez cette fenêtre ; la ligne de la base de données indique que faire.', // 87f8fce0
    },
    dbRemote: {
        'dbr.title': 'Connexions depuis l’extérieur', // a8f063eb
        'dbr.summary.off': 'désactivé', // b4dc66dd
        'dbr.summary.count': '{n} {n|one=adresse|other=adresses}', // 1dad35f3
        'dbr.summary.one': '1 adresse', // 7ea8eefb
        'dbr.intro': 'Connectez-vous avec pgAdmin, DBeaver ou HeidiSQL depuis votre propre ordinateur. Seules les adresses que vous indiquez ici peuvent se connecter, et uniquement avec une connexion chiffrée.', // c03cc59b
        'dbr.reading': 'Lecture des connexions depuis l’extérieur…', // 96837e44
        'dbr.unread': 'Les connexions depuis l’extérieur n’ont pas pu être lues à l’instant. Rien n’a été modifié.', // afa8e902
        'dbr.unread.noAnswer': 'Le serveur n’a pas répondu.', // e2f27d5c
        'dbr.unread.noAnswer.next': 'Personne n’a à intervenir : CelikPanel réessaie de lui-même toutes les 30 secondes. Vous pouvez aussi cliquer sur « Réessayer ».', // 3ef4ad65
        'dbr.unread.notFound': 'Cette base de données n’a pas été trouvée pour votre compte.', // a96c4026
        'dbr.unread.notFound.next': 'Vous : rechargez la page. Si la base de données figure toujours dans la liste et que cela persiste, c’est à votre hébergeur d’intervenir : demandez-lui de vérifier à quel abonnement elle appartient.', // 9c210f43
        'dbr.unread.notFound.next.admin': 'Vous : rechargez la page. Si cela persiste, les données enregistrées sur cette base sont incomplètes ; le journal du panneau la désigne par son numéro (sudo journalctl -u celikpanel-panel | grep "database-remote").', // 7a495bc0
        'dbr.unread.error': 'Le serveur a répondu par une erreur : {reason}', // 8d06f640
        'dbr.unread.error.next': 'CelikPanel réessaie de lui-même toutes les 30 secondes. Si cela persiste, c’est à votre hébergeur d’intervenir : demandez-lui d’examiner le problème.', // bc2ea58c
        'dbr.unread.error.next.admin': 'CelikPanel réessaie de lui-même toutes les 30 secondes. Si cela persiste, c’est à vous d’intervenir : le journal du panneau indique le numéro de cette base de données et l’étape qui a échoué (sudo journalctl -u celikpanel-panel | grep "database remote view").', // 9a68edb1
        'dbr.unread.earlier': 'La liste ci-dessous est la dernière qui a été lue ; elle n’est peut-être plus à jour.', // 242255f3
        'dbr.retry': 'Réessayer', // d8b8392e
        'dbr.off.admin': 'Les connexions depuis l’extérieur sont désactivées sur ce serveur. Activez-les sous Sécurité › Ouvert vers l’extérieur ; chaque client dont le forfait inclut « Accès distant aux bases de données » peut alors indiquer ses propres adresses.', // 40759827
        'dbr.openSwitch': 'Ouvrir le paramètre dans Sécurité', // 54dae854
        'dbr.off.other': 'Les connexions depuis l’extérieur sont désactivées sur ce serveur. Demandez à votre hébergeur si vous en avez besoin.', // b523e66b
        'dbr.notInPlan': 'Votre forfait n’inclut pas les connexions depuis l’extérieur. Demandez à {grantor} d’ajouter « Accès distant aux bases de données » à votre forfait.', // b1d85a21
        'dbr.remoteServer': 'Cette base de données est sur un autre serveur ; CelikPanel n’ouvre que les bases de données de ce serveur.', // 9c5e6338
        'dbr.subscriptionInactive': 'Cet abonnement n’est pas actif ; aucune adresse ne peut donc être indiquée maintenant.', // 6970475c
        'dbr.problem.RESTART_NEEDED.admin': '{engine} doit redémarrer une fois avant d’accepter des connexions depuis l’extérieur. Redémarrez-le sous Composants ; les sites sont privés de leur base de données pendant quelques secondes.', // 009025a8
        'dbr.problem.RESTART_NEEDED.other': 'En attente du redémarrage de {engine} par votre hébergeur. Vous n’avez rien à faire ; l’adresse fonctionne ensuite.', // 3d0ce0c7
        'dbr.problem.OWNER_LISTEN.admin': 'L’adresse réseau de {engine} a été définie à la main sur le serveur ({detail}) ; CelikPanel n’y touche donc pas et n’ajoute aucune adresse à la liste. Retirez ce paramètre pour que CelikPanel gère les connexions depuis l’extérieur.', // a8aede9d
        'dbr.problem.OWNER_LISTEN.other': 'Les connexions depuis l’extérieur ne sont pas disponibles pour cette base de données en ce moment. Votre hébergeur peut les configurer pour vous.', // d2b4e10c
        'dbr.problem.OWNER_HBA.admin': 'PostgreSQL laisse déjà entrer des connexions réseau par une ligne qui lui est propre : {detail}. Tant que cette ligne n’est pas retirée ou restreinte, CelikPanel n’ouvre rien, afin qu’aucun client ne puisse se connecter par elle sans chiffrement.', // a10a5dc2
        'dbr.problem.OWNER_HBA.other': 'Les connexions depuis l’extérieur ne sont pas disponibles pour cette base de données en ce moment. Votre hébergeur peut les configurer pour vous.', // d2b4e10c
        'dbr.problem.OWNER_FILE.admin': 'Un fichier de CelikPanel a été modifié à la main ({detail}) ; CelikPanel le laisse tel quel. Rétablissez-le ou retirez-le, puis cliquez sur « Appliquer à nouveau ».', // 980ba904
        'dbr.problem.NFT_MISSING.admin': 'Le pare-feu (nftables) n’est pas installé ; le port de la base de données ne peut donc pas être limité aux adresses de la liste. Installez d’abord le pare-feu sous Composants.', // 8a1f028d
        'dbr.problem.FIREWALL_UNCHANGED.admin': 'Le filtre d’adresses du port de la base de données n’a pas pu être écrit : {detail}.', // 5a6452a5
        'dbr.problem.TLS_MISSING.admin': 'Les connexions chiffrées n’ont pas pu être activées : {detail}. Sans elles, personne ne peut se connecter depuis l’extérieur.', // 070aa43c
        'dbr.problem.ALTER_SYSTEM_OFF.admin': 'PostgreSQL refuse ALTER SYSTEM sur ce serveur (allow_alter_system = off) ; CelikPanel ne peut donc pas définir son adresse réseau.', // 8d5e7c3e
        'dbr.problem.NO_SLOWDOWN.admin': 'Les connexions attendent que les mots de passe erronés soient ralentis : {detail}.', // 0a267067
        'dbr.problem.NO_SLOWDOWN.other': 'En attente que votre hébergeur active la protection contre les tentatives de deviner les mots de passe. Vous n’avez rien à faire ; vos adresses sont conservées et fonctionnent ensuite.', // fe076903
        'dbr.problem.ENGINE_DOWN.admin': '{engine} ne répond pas : {detail}. Démarrez-le sous Composants ; les adresses s’appliquent dès qu’il est en cours d’exécution.', // 9e675f94
        'dbr.problem.ENGINE_DOWN.other': '{engine} ne répond pas en ce moment. Le problème a été signalé à votre hébergeur.', // c654d054
        'dbr.problem.FAILED.admin': 'Une étape ne s’est pas terminée : {detail}.', // b0627e6b
        'dbr.problem.other': 'Quelque chose sur le serveur demande l’intervention de votre hébergeur. Vos adresses sont conservées.', // 01844671
        'dbr.components': 'Ouvrir Composants', // 6e8e28b3
        'dbr.applyAgain': 'Appliquer à nouveau', // 7cb21272
        'dbr.applyAgainTitle': 'Nouvelle application des connexions depuis l’extérieur', // 491c8dc3
        'dbr.address': 'Adresse', // 56ef8f20
        'dbr.user': 'Utilisateur', // b512d97e
        'dbr.status.active': 'Autorisé', // 1bb201d1
        'dbr.status.waiting': 'En cours d’application', // beda38e4
        'dbr.status.refused': 'Non appliqué', // 3de0546b
        'dbr.status.not_offered': 'Désactivé sur ce serveur', // fe918dc3
        'dbr.status.not_in_plan': 'Absent de votre forfait', // ef356d5a
        'dbr.status.no_access': 'L’utilisateur n’a pas accès à cette base de données', // 43eb11b7
        'dbr.status.other': 'Non appliqué', // 3de0546b
        'dbr.remove': 'Retirer {address}', // bc3c530e
        'dbr.removeConfirm': 'Arrêter les connexions à {database} depuis {address} ? Les programmes connectés depuis cette adresse perdent la connexion.', // 979ff356
        'dbr.removeTitle': 'Retrait de {address}', // 6b96050a
        'dbr.removed': '{address} ne peut plus se connecter à {database}.', // 701e1375
        'dbr.empty': 'Aucune adresse dans la liste : personne ne peut se connecter depuis l’extérieur.', // 7f6f4f30
        'dbr.addHeading': 'Autoriser une adresse', // 76deba0c
        'dbr.addressPlaceholder': '203.0.113.7', // fec52565
        'dbr.addressHint': 'L’adresse IP publique de votre ordinateur ou de votre bureau, ou une petite plage comme 203.0.113.0/24. {n} adresses au maximum par utilisateur.', // f0437d9f
        'dbr.useMine': 'Utiliser mon adresse actuelle ({address})', // 59ae1951
        'dbr.add': 'Autoriser', // e213c161
        'dbr.addTitle': 'Autorisation de {address}', // a4059b46
        'dbr.added': '{address} peut maintenant se connecter à {database}.', // 263c8375
        'dbr.addedWaiting': '{address} est dans la liste. L’adresse fonctionne dès que le serveur est prêt ; la note ci-dessus indique ce qui manque encore.', // cc197392
        'dbr.noUsers': 'Cette base de données n’a pas encore d’utilisateur ; créez-en d’abord un.', // 651f0daa
        'dbr.addFailed': 'L’adresse n’a pas été ajoutée.', // 042eadae
        'dbr.removeFailed': 'L’adresse n’a pas été retirée.', // cc7d57b7
        'dbr.turnOnFailed': 'Les connexions depuis l’extérieur n’ont pas été activées.', // f64a09f0
        'dbr.settings': 'Paramètres pour votre programme', // f9bb5828
        'dbr.host': 'Hôte', // 4a823118
        'dbr.port': 'Port', // 72e9a59f
        'dbr.database': 'Base de données', // fa7fe671
        'dbr.userName': 'Utilisateur', // b512d97e
        'dbr.password': 'Mot de passe', // e7cf3ef4
        'dbr.passwordValue': 'le mot de passe de cet utilisateur de base de données', // 9eddabb0
        'dbr.sslMode': 'Mode SSL', // ae0ab8a5
        'dbr.sslRequire': 'require', // c4d0cf24
        'dbr.tool.pgadmin': 'pgAdmin : Register → Server ; Connection : hôte, port, base de données, utilisateur ; Parameters : SSL mode = require.', // 9808f8df
        'dbr.tool.dbeaver': 'DBeaver : New connection ; Main : hôte, port, base de données, utilisateur ; SSL : Use SSL, mode require (aucun fichier de certificat nécessaire).', // 4d4b051b
        'dbr.tool.heidisql': 'HeidiSQL : type de réseau MariaDB or MySQL (TCP/IP) ; hôte, utilisateur, port ; Advanced : Use SSL coché, champs de certificat vides.', // aee37c3b
        'dbr.until': 'jusqu’au {until}', // e34e9ffc
        'dbr.noEnd': 'sans date de fin', // 4cde242d
        'dbr.duration.1d': 'Pour 1 jour', // 1a0558fa
        'dbr.duration.7d': 'Pour 7 jours', // 8098d29f
        'dbr.duration.permanent': 'Sans date de fin', // 6c43e839
        'dbr.durationLabel': 'Durée', // 8ddab050
        'dbr.durationHint': 'À la fin de la durée choisie, l’adresse est retirée d’elle-même ; vous pouvez la prolonger avant.', // 5d00396c
        'dbr.extend': 'Changer la fin…', // 1830d2c2
        'dbr.extendLabel': 'Nouvelle fin pour {address}', // 58f9643d
        'dbr.extendTitle': 'Modification de la durée d’autorisation de {address}', // a8a79704
        'dbr.extended': '{address} est autorisée jusqu’au {until}.', // 1cca161d
        'dbr.extendedPermanent': '{address} est autorisée sans date de fin.', // 86b99c13
        'dbr.extendFailed': 'La fin n’a pas été modifiée.', // 74d4fae1
        'dbr.extendApply': 'Appliquer', // 31e392d1
        'dbr.extendDiscard': 'Abandonner', // eb1a70e3
        'dbr.status.expired': 'Terminé ; retrait en cours', // 7ba613c3
        'dbr.closePending.admin': 'Ce serveur n’a pas fini de démarrer ; {engine} n’a donc pas encore pris en compte la dernière modification. Les adresses retirées sont déjà bloquées par le pare-feu ; leur accès aux bases de données est retiré dès que le serveur est prêt. Si cela dure, exécutez `systemctl is-system-running` et `systemctl list-jobs` sur le serveur pour voir ce qui l’empêche de terminer.', // 78aec61e
        'dbr.closePending.other': 'Les adresses retirées sont déjà bloquées. Le reste se termine de lui-même quand le serveur est prêt ; vous n’avez rien à faire.', // 04ae2943
        'dbr.problem.NAME_RESOLVE.admin': 'Les connexions attendent : MariaDB résout le nom d’hôte de chaque client ; un mot de passe erroné est donc inscrit au journal avec un nom, et Fail2ban ne peut pas bloquer cette adresse. Laissez CelikPanel désactiver la résolution de noms d’hôte ; cela prend effet au redémarrage de MariaDB.', // 255fd0ab
        'dbr.problem.NAME_RESOLVE.other': 'En attente que votre hébergeur termine la protection contre les tentatives de deviner les mots de passe. Vous n’avez rien à faire ; vos adresses sont conservées et fonctionnent ensuite.', // 15b3e4f7
        'dbr.problem.OWNER_NAME_RESOLVE.admin': 'Les connexions attendent : {detail}. Retirez ce paramètre (ou activez vous-même skip-name-resolve) et redémarrez MariaDB.', // 4ad3d8d8
        'dbr.problem.OWNER_NAME_RESOLVE.other': 'En attente que votre hébergeur termine la protection contre les tentatives de deviner les mots de passe. Vous n’avez rien à faire ; vos adresses sont conservées.', // d473b635
        'dbr.problem.NAME_ACCOUNTS.admin': 'Les connexions attendent : la résolution de noms d’hôte ne peut pas encore être désactivée, car ces comptes MariaDB indiquent un hôte au lieu d’une adresse et cesseraient de fonctionner : {detail}. Remplacez l’hôte par une adresse ou retirez ces comptes, puis cliquez sur « Appliquer à nouveau ».', // 140c9cbb
        'dbr.problem.NAME_ACCOUNTS.other': 'En attente que votre hébergeur termine la protection contre les tentatives de deviner les mots de passe. Vous n’avez rien à faire ; vos adresses sont conservées.', // d473b635
        'dbr.nameLookupOff': 'Désactiver la résolution de noms d’hôte', // 336bc837
        'dbr.nameLookupTitle': 'Désactivation de la résolution de noms d’hôte de MariaDB', // 5b043997
        'dbr.nameLookupConfirm': 'Désactiver la résolution de noms d’hôte dans MariaDB ? MariaDB reconnaît alors chaque connexion à son adresse. Les programmes de ce serveur qui se connectent par « localhost » continuent de fonctionner ; un programme qui se connecte par 127.0.0.1 ou par un nom d’hôte a besoin d’un compte pour cette adresse. Cela prend effet quand vous redémarrez MariaDB sous Composants, et c’est annulé quand les connexions depuis l’extérieur sont désactivées pour ce serveur.', // 6ba6045c
        'opstep.dbRemote.check': 'Vérification de l’adresse et de votre forfait', // c95a4df4
        'opstep.dbRemote.save': 'Enregistrement de l’adresse', // 2f9abc8c
        'opstep.dbRemote.apply': 'Configuration du serveur de bases de données', // 88f97f10
        'opstep.dbRemote.firewall': 'Mise à jour du pare-feu', // e1490134
    },
    dbServer: {
        'dbsv.title': 'Ouvert vers l’extérieur', // 9b0691ad
        'dbsv.intro': 'Ce qui peut se connecter à ce serveur depuis Internet, en dehors des sites web et de la messagerie.', // e03d34a8
        'dbsv.switch': 'Les clients peuvent se connecter à leurs bases de données depuis l’extérieur', // 3e95f530
        'dbsv.switchHelp': 'Un client dont le forfait le permet indique l’adresse de son propre ordinateur ; sa base de données n’est alors accessible que depuis cette adresse et uniquement par une connexion chiffrée. Personne ne peut se connecter avant qu’une adresse soit indiquée.', // bfbe749d
        'dbsv.listed': '{n} {n|one=adresse figure|other=adresses figurent} maintenant dans la liste.', // 1104e097
        'dbsv.listedOne': '1 adresse figure maintenant dans la liste.', // c6a37752
        'dbsv.reading': 'Lecture des services de bases de données…', // ec8770f3
        'dbsv.unread': 'Les services de bases de données de ce serveur n’ont pas pu être lus à l’instant. Rien n’a été modifié.', // 7e20da09
        'dbsv.retry': 'Réessayer', // d8b8392e
        'dbsv.engines': 'État par service', // 1ed7dc98
        'dbsv.noEngines': 'Aucun service de bases de données n’est encore installé sur ce serveur.', // 9086d570
        'dbsv.ready': 'Prêt', // 5fa7aac5
        'dbsv.notReady': 'Non prêt', // 330010f4
        'dbsv.unknown': 'Non déterminé pour le moment', // 2f19e7ba
        'dbsv.port': 'port {port}', // 36b1e9c2
        'dbsv.encrypted': 'connexions chiffrées uniquement', // c4212084
        'dbsv.inForce': '{n} {n|one=adresse de la liste fonctionne|other=adresses de la liste fonctionnent} ici', // 68abe81d
        'dbsv.notReadyTitle': '{engine} n’est pas prêt à accepter des connexions depuis l’extérieur', // 68d4e133
        'dbsv.unknownTitle': 'L’état de {engine} n’a pas pu être lu à l’instant', // e9ee1fcd
        'dbsv.unknownWhy': 'Le serveur n’a pas répondu à la question sur ce service.', // ec3ec4c0
        'dbsv.unknownNext': 'Rien à faire pour le moment : cette page interroge à nouveau d’elle-même d’ici une demi-minute.', // 20c1e6ef
        'dbsv.note.f2bOn': 'Fail2ban bloque les adresses qui continuent d’essayer de deviner des mots de passe.', // 5d1d4724
        'dbsv.note.pgF2bLater': 'Fail2ban est configuré pour PostgreSQL avec la première adresse, comme protection supplémentaire.', // 2e3352c5
        'dbsv.note.pgFail2ban': 'La protection supplémentaire de Fail2ban n’est pas utilisée pour PostgreSQL ; les mots de passe erronés sont tout de même ralentis.', // fe4203f9
        'dbsv.note.pgFail2banMissing': 'Si Fail2ban est installé, les adresses qui continuent d’essayer de deviner des mots de passe sont aussi bloquées.', // 685ac38a
        'dbsv.note.nameLookupOff': 'MariaDB inscrit les adresses au journal (la résolution de noms d’hôte est désactivée).', // 4c7353f1
        'dbsv.note.nameLookupPending': 'La résolution de noms d’hôte se désactive au redémarrage de MariaDB.', // a6b4bc7a
        'dbsv.nameLookupAgreed': 'Vous avez accepté que CelikPanel désactive la résolution de noms d’hôte de MariaDB tant que les connexions depuis l’extérieur sont activées.', // 18baab0c
        'dbsv.nameLookupWithdraw': 'Retirer l’accord', // 164546a9
        'dbsv.nameLookupWithdrawTitle': 'Retrait de l’accord sur la résolution de noms d’hôte', // a6d4b4ff
        'dbsv.firewall.title': 'Les règles du pare-feu du panneau ne sont pas sur le serveur', // 738c0eac
        'dbsv.firewall.why': 'Leur table a été retirée sur le serveur et CelikPanel ne l’a pas remise.', // 2008a848
        'dbsv.firewall.next': 'Réactivez le pare-feu en haut de cette page. « Détails » indique pourquoi elle n’a pas été remise.', // a1cdb76c
        'dbsv.firewall.go': 'Aller au pare-feu', // a147c5b6
        'dbsv.timer.title': 'Ce serveur peut rester à moitié démarré après un redémarrage', // 2a4be35d
        'dbsv.timer.why': 'Le minuteur du filtre d’adresses des ports de bases de données ({file}) a été modifié sur le serveur en dehors de CelikPanel et garde l’ordre par défaut de systemd : il démarre après le début du démarrage du système, alors que son service démarre avant le réseau. Sur des serveurs cloud, c’est une boucle d’ordre : au prochain redémarrage, systemd abandonne une tâche de démarrage, et le serveur peut rester « en cours de démarrage » (la mise à jour du panneau ne peut alors pas s’exécuter), ou les ports de bases de données restent sans leur filtre d’adresses pendant les 30 premières secondes.', // f78befef
        'dbsv.timer.next': 'Sur le serveur, ajoutez ces trois lignes sous [Unit] dans ce fichier : DefaultDependencies=no, Conflicts=shutdown.target et Before=shutdown.target, afin qu’il désactive les dépendances par défaut et n’ait aucune ligne After= (y compris dans ses fichiers complémentaires, ou drop-in) ; exécutez ensuite sudo systemctl daemon-reload.', // 864a668b
        'dbsv.timer.then': 'CelikPanel laisse votre fichier tel quel. Cette note disparaît d’elle-même dans la minute qui suit la modification ; le prochain redémarrage se termine alors normalement.', // 6775f57f
        'dbsv.timer.uncorrected.title': 'Ce serveur peut rester à moitié démarré après un redémarrage', // 2a4be35d
        'dbsv.timer.uncorrected.why': 'CelikPanel n’a pas pu corriger de lui-même son propre fichier du minuteur du filtre d’adresses des ports de bases de données ({file}) : le texte corrigé n’a pas pu être écrit, ou l’ancien texte est encore là une heure après que l’agent l’a trouvé. Ce minuteur démarre après le début du démarrage du système, alors que son service démarre avant le réseau ; sur des serveurs cloud, c’est une boucle d’ordre qui peut laisser le serveur « en cours de démarrage » après le prochain redémarrage (la mise à jour du panneau ne peut alors pas s’exécuter).', // 9f07a2fb
        'dbsv.timer.uncorrected.next': 'Sur le serveur, lisez la raison dans le journal de l’agent (sudo journalctl -u celikpanel-agent | grep \'database remote access\'), par exemple un disque plein, et supprimez cette cause. Ou ajoutez ces trois lignes sous [Unit] dans ce fichier : DefaultDependencies=no, Conflicts=shutdown.target et Before=shutdown.target ; exécutez ensuite sudo systemctl daemon-reload.', // 15d65f4d
        'dbsv.timer.uncorrected.then': 'CelikPanel réessaie de lui-même toutes les dix minutes. Cette note disparaît dans la minute qui suit la correction du fichier.', // 993fc447
        'dbsv.timer.unreadable.title': 'Le minuteur du filtre ne peut pas être lu', // 173eb16d
        'dbsv.timer.unreadable.why': 'L’agent n’a pas pu lire le fichier du minuteur du filtre d’adresses des ports de bases de données ou l’un de ses fichiers complémentaires, ou drop-in ({file}) ; on ne sait donc pas s’il ferme une boucle d’ordre au démarrage : sur des serveurs cloud, le serveur pourrait rester « en cours de démarrage » après le prochain redémarrage (la mise à jour du panneau ne peut alors pas s’exécuter).', // 7554c031
        'dbsv.timer.unreadable.next': 'Sur le serveur, lisez de quel fichier il s’agit et pourquoi dans le journal de l’agent (sudo journalctl -u celikpanel-agent | grep \'database remote access\'), et rendez ce fichier à nouveau lisible.', // 4a8c12c3
        'dbsv.timer.unreadable.then': 'L’agent le relit de lui-même chaque minute. Cette note disparaît dans la minute qui suit le moment où le fichier redevient lisible.', // 7a311080
        'dbsv.onTitle': 'Activer les connexions depuis l’extérieur ?', // 09801085
        'dbsv.onMessage': 'Rien ne s’ouvre encore : une base de données n’est accessible qu’après l’ajout d’une adresse à sa liste, et uniquement depuis cette adresse.', // 4a7bf708
        'dbsv.onKept': 'Chaque base de données reste fermée jusqu’à ce que son client indique une adresse.', // 256b2544
        'dbsv.offTitle': 'Désactiver les connexions depuis l’extérieur ?', // a123338e
        'dbsv.offMessage': 'Les services de bases de données cessent d’écouter vers l’extérieur à leur prochain redémarrage ; d’ici là, leurs ports restent fermés.', // 3a47da2f
        'dbsv.offLost': 'Toutes les adresses indiquées par des clients cessent de fonctionner maintenant ({n} {n|one=adresse|other=adresses}).', // 21e0fb53
        'dbsv.offLostOne': 'La seule adresse (1) indiquée par un client cesse de fonctionner maintenant.', // 0ebb93b6
        'dbsv.offLostNone': 'Les clients ne peuvent plus indiquer d’adresses.', // fa51e18a
        'dbsv.offLostPrograms': 'Les programmes connectés depuis ces adresses perdent leur connexion.', // 42e7bc4d
        'dbsv.offKept': 'Les adresses sont conservées ; elles fonctionnent à nouveau quand vous réactivez ce réglage.', // baef2c2e
        'dbsv.offKeptSites': 'Les sites web et les programmes de ce serveur continuent d’accéder à leurs bases de données.', // 784ecb32
        'dbsv.save': 'Enregistrer', // 1509f561
        'dbsv.progressOn': 'Activation des connexions depuis l’extérieur', // b4d472a1
        'dbsv.progressOff': 'Désactivation des connexions depuis l’extérieur', // 6f6de4e1
        'dbsv.saved': 'Enregistré.', // fca046cc
        'dbsv.unchanged': 'Rien n’a changé : c’était déjà le cas.', // eaf8d2de
        'dbsv.unconfirmed': 'Le paramètre a été enregistré, mais le serveur n’a pas encore confirmé la modification. CelikPanel réessaie en quelques minutes ; cette page montre le résultat d’elle-même.', // 552df438
        'dbsv.starting': 'Le panneau est encore en cours de démarrage ; rien n’a donc été modifié. Cliquez à nouveau sur « Enregistrer » dans quelques secondes.', // 8c8b9bc5
        'dbsv.act.components': 'Ouvrir Composants', // 6e8e28b3
        'dbsv.act.apply': 'Appliquer à nouveau', // 7cb21272
        'dbsv.act.applyTitle': 'Nouvelle application des connexions depuis l’extérieur', // 491c8dc3
        'dbsv.nameLookup.off': 'Désactiver la résolution de noms d’hôte', // 336bc837
        'dbsv.nameLookup.title': 'Désactivation de la résolution de noms d’hôte de MariaDB', // 5b043997
        'dbsv.nameLookup.confirm': 'Désactiver la résolution de noms d’hôte dans MariaDB ? MariaDB reconnaît alors chaque connexion à son adresse. Les programmes de ce serveur qui se connectent par « localhost » continuent de fonctionner ; un programme qui se connecte par 127.0.0.1 ou par un nom d’hôte a besoin d’un compte pour cette adresse. Cela prend effet quand vous redémarrez MariaDB sous Composants, et c’est annulé quand les connexions depuis l’extérieur sont désactivées pour ce serveur.', // 6ba6045c
        'opstep.dbRemoteServer.save': 'Enregistrement du paramètre', // 0f8b6ab8
        'opstep.dbRemoteServer.apply': 'Configuration des services de bases de données', // 5e931a79
        'opstep.dbRemoteServer.firewall': 'Mise à jour du pare-feu', // e1490134
        'dbsv.problem.NFT_MISSING.why': 'Le pare-feu (nftables) n’est pas installé ; le port de la base de données ne peut donc pas être limité aux adresses de la liste.', // 2e16c3b0
        'dbsv.problem.NFT_MISSING.next': 'Installez le pare-feu sous Composants. Cette ligne se met à jour d’elle-même une fois qu’il est installé.', // 33a71853
        'dbsv.problem.ENGINE_DOWN.why': '{engine} ne répond pas.', // c4ab5c0c
        'dbsv.problem.ENGINE_DOWN.next': 'Démarrez {engine} sous Composants. Les adresses s’appliquent dès qu’il est en cours d’exécution.', // 120565b2
        'dbsv.problem.OWNER_LISTEN.why': 'L’adresse réseau de {engine} a été définie à la main sur le serveur ; CelikPanel n’y touche donc pas et n’ajoute aucune adresse à la liste.', // f5b85050
        'dbsv.problem.OWNER_LISTEN.next': 'Retirez ce paramètre de la configuration de {engine}, redémarrez {engine}, puis cliquez sur « Appliquer à nouveau ». « Détails » nomme le paramètre.', // bd4ce51d
        'dbsv.problem.OWNER_HBA.why': 'PostgreSQL laisse déjà entrer des connexions réseau par une ligne qui lui est propre ; CelikPanel n’ouvre donc rien tant que cette ligne est là.', // 205b93cb
        'dbsv.problem.OWNER_HBA.next': 'Retirez cette ligne de pg_hba.conf ou restreignez-la à 127.0.0.1/32, puis cliquez sur « Appliquer à nouveau ». « Détails » montre la ligne.', // c24e94fa
        'dbsv.problem.OWNER_FILE.why': 'Un fichier de CelikPanel a été modifié à la main ; CelikPanel le laisse donc tel quel.', // 5ffa2fcb
        'dbsv.problem.OWNER_FILE.next': 'Rétablissez le fichier ou retirez-le, puis cliquez sur « Appliquer à nouveau ». « Détails » nomme le fichier.', // 70f600eb
        'dbsv.problem.RESTART_NEEDED.why': '{engine} ne prend la modification en compte qu’à son redémarrage.', // 316a0c6f
        'dbsv.problem.RESTART_NEEDED.next': 'Redémarrez {engine} sous Composants. Les sites web sont privés de leur base de données pendant quelques secondes.', // 49829a9b
        'dbsv.problem.TLS_MISSING.why': 'Les connexions chiffrées n’ont pas pu être activées, et sans elles personne ne peut se connecter depuis l’extérieur.', // 428095bc
        'dbsv.problem.TLS_MISSING.next': 'Corrigez la cause indiquée dans « Détails », puis cliquez sur « Appliquer à nouveau ».', // fe9da281
        'dbsv.problem.ALTER_SYSTEM_OFF.why': 'PostgreSQL refuse les changements de paramètres venant de CelikPanel sur ce serveur (allow_alter_system est désactivé) ; son adresse réseau ne peut donc pas être définie.', // d09189e9
        'dbsv.problem.ALTER_SYSTEM_OFF.next': 'Définissez allow_alter_system = on dans postgresql.conf et redémarrez PostgreSQL sous Composants.', // 46f2750d
        'dbsv.problem.PASSWORD_MD5.why': 'Le mot de passe d’un utilisateur de base de données est enregistré sous une ancienne forme inutilisable par le réseau.', // f94ba0b8
        'dbsv.problem.PASSWORD_MD5.next': 'Donnez un nouveau mot de passe à cet utilisateur sur la page Bases de données, puis cliquez sur « Appliquer à nouveau ».', // f2c4ac61
        'dbsv.problem.PRIVILEGED_USER.why': 'Un utilisateur de base de données a des droits sur tout le service, et un tel utilisateur n’est jamais ouvert vers l’extérieur.', // dad59c3b
        'dbsv.problem.PRIVILEGED_USER.next': 'Utilisez un utilisateur ordinaire de cette base de données pour les connexions depuis l’extérieur.', // a2173a00
        'dbsv.problem.NO_ACCESS.why': 'Un utilisateur de base de données n’a pas accès à la base de données pour laquelle son adresse a été indiquée.', // 482fbb14
        'dbsv.problem.NO_ACCESS.next': 'Donnez à l’utilisateur l’accès à cette base de données dans la section « Bases de données » de son domaine, puis cliquez sur « Appliquer à nouveau ».', // 9a5cc2c3
        'dbsv.problem.USER_MISSING.why': 'Un utilisateur de base de données n’existe plus sur {engine}.', // 63259caa
        'dbsv.problem.USER_MISSING.next': 'Retirez cette adresse ou créez à nouveau l’utilisateur, puis cliquez sur « Appliquer à nouveau ».', // fa7cce17
        'dbsv.problem.ACCOUNT_CONFLICT.why': 'Un compte avec le même nom et la même adresse existe déjà sur {engine} et n’a pas été créé par CelikPanel.', // 12e49641
        'dbsv.problem.ACCOUNT_CONFLICT.next': 'Retirez ou renommez ce compte sur {engine}, puis cliquez sur « Appliquer à nouveau ». « Détails » le nomme.', // cd20c140
        'dbsv.problem.NO_SLOWDOWN.why': 'Les mots de passe erronés ne sont pas encore ralentis ni bloqués pour {engine} ; sans cela, une base de données ouverte vers l’extérieur est exposée aux tentatives de deviner les mots de passe.', // 6d471640
        'dbsv.problem.NO_SLOWDOWN.next': 'Complétez le réglage indiqué dans « Détails ». Cette ligne se met à jour d’elle-même une fois que c’est fait.', // 22ec1949
        'dbsv.problem.NO_SLOWDOWN.f2bMissing.why': 'La protection qui bloque les adresses qui continuent d’essayer des mots de passe erronés (Fail2ban) n’est pas installée sur ce serveur.', // 5a16cbba
        'dbsv.problem.NO_SLOWDOWN.f2bMissing.next': 'Installez Fail2ban sous Composants. Une fois qu’il est installé, cette ligne passe d’elle-même à « Prêt ».', // fefb20c0
        'dbsv.problem.NO_SLOWDOWN.f2bStopped.why': 'Fail2ban est installé mais n’est pas en cours d’exécution ; les adresses qui continuent d’essayer de deviner des mots de passe ne sont donc pas bloquées.', // 965d8bec
        'dbsv.problem.NO_SLOWDOWN.f2bStopped.next': 'Démarrez Fail2ban sous Composants. Cette ligne se met à jour d’elle-même dès qu’il est en cours d’exécution.', // 65d472b4
        'dbsv.problem.FAILED.why': 'Une étape ne s’est pas terminée.', // cdfb68d7
        'dbsv.problem.FAILED.next': 'Corrigez la cause indiquée dans « Détails », puis cliquez sur « Appliquer à nouveau ».', // fe9da281
        'dbsv.problem.RECORD_UNREADABLE.why': 'Les données que CelikPanel garde sur le serveur au sujet de ces connexions n’ont pas pu être lues.', // 1e7cfd09
        'dbsv.problem.RECORD_UNREADABLE.next': 'Cliquez sur « Appliquer à nouveau » ; CelikPanel réécrit ces données.', // 315e0893
        'dbsv.problem.FIREWALL_UNCHANGED.why': 'Le filtre d’adresses du port de la base de données n’a pas pu être écrit.', // 19b80c7f
        'dbsv.problem.FIREWALL_UNCHANGED.next': 'Corrigez la cause indiquée dans « Détails », puis cliquez sur « Appliquer à nouveau ».', // fe9da281
        'dbsv.problem.NAME_RESOLVE.why': 'MariaDB résout le nom d’hôte de chaque client ; un mot de passe erroné est donc inscrit au journal avec un nom, et Fail2ban ne peut pas bloquer cette adresse.', // f9e946d7
        'dbsv.problem.NAME_RESOLVE.next': 'Laissez CelikPanel désactiver la résolution de noms d’hôte. Cela prend effet au redémarrage de MariaDB.', // febfb6ca
        'dbsv.problem.OWNER_NAME_RESOLVE.why': 'L’un de vos paramètres MariaDB active la résolution de noms d’hôte, et CelikPanel ne modifie pas votre paramètre.', // 413c57a1
        'dbsv.problem.OWNER_NAME_RESOLVE.next': 'Retirez ce paramètre (ou activez vous-même skip-name-resolve) et redémarrez MariaDB sous Composants. « Détails » nomme le fichier.', // e27a1137
        'dbsv.problem.NAME_ACCOUNTS.why': 'Certains comptes MariaDB indiquent un hôte au lieu d’une adresse et cesseraient de fonctionner une fois la résolution de noms d’hôte désactivée.', // bffc3f7a
        'dbsv.problem.NAME_ACCOUNTS.next': 'Remplacez l’hôte de ces comptes par une adresse ou retirez-les, puis cliquez sur « Appliquer à nouveau ». « Détails » en donne la liste.', // d699147f
        'dbsv.problem.PG_FAIL2BAN.why': 'La protection supplémentaire de Fail2ban ne peut pas fonctionner ici pour PostgreSQL ; les mots de passe erronés sont tout de même ralentis.', // f318f9b3
        'dbsv.problem.PG_FAIL2BAN.next': 'Rien n’est obligatoire. Pour l’utiliser, corrigez la cause indiquée dans « Détails ».', // 488b61ce
        'dbsv.problem.other.why': '{engine} signale quelque chose que CelikPanel ne connaît pas encore.', // 8faf8747
        'dbsv.problem.other.next': 'Lisez « Détails ». Cette ligne se met à jour d’elle-même une fois le problème corrigé.', // be0524bd
        'dbacc.title': 'Le compte avec lequel CelikPanel se connecte à ce service', // 40afb4c1
        'dbacc.intro': 'CelikPanel utilise ce compte pour ajouter et supprimer des bases de données. S’il est retiré, aucune base de données ne peut être ajoutée depuis le panneau ; les bases de données et les sites web existants continuent de fonctionner.', // 50793a60
        'dbacc.recorded': 'l’affichage de son mot de passe est inscrit au journal d’audit', // 4d0a9bfb
        'dbacc.port': 'port {port}', // 36b1e9c2
        'dbacc.unread': 'Le compte de CelikPanel sur ce service n’a pas pu être lu à l’instant. Rien n’a été modifié.', // 1e356948
        'dbacc.retry': 'Réessayer', // d8b8392e
        'dbacc.show': 'Afficher le mot de passe', // 6aeaa6a5
        'dbacc.rotate': 'Nouveau mot de passe…', // 9eed568f
        'dbacc.remove': 'Retirer le compte…', // f6c7b21a
        'dbacc.busy': 'Attendez que le compte ait été relu.', // d24ec8a1
        'dbacc.rotateTitle': 'Donner un nouveau mot de passe au compte de CelikPanel ?', // cb609850
        'dbacc.rotateMessage': 'CelikPanel conserve le nouveau mot de passe et l’utilise lui-même ; l’ancien cesse aussitôt de fonctionner. Si vous l’avez utilisé dans un autre programme, changez-le là aussi.', // b17743c2
        'dbacc.rotateMessageOther': 'Cet enregistrement utilise alors le compte propre à CelikPanel, dont CelikPanel conserve le nouveau mot de passe ; le mot de passe de {account} sur le serveur de bases de données n’est pas modifié.', // 73b643c0
        'dbacc.rotateConfirm': 'Donner un nouveau mot de passe', // 9230aef6
        'dbacc.rotateProgress': 'Attribution d’un nouveau mot de passe au compte de CelikPanel', // 5524b18f
        'dbacc.rotated': 'Le compte a un nouveau mot de passe.', // 124f4969
        'dbacc.removeTitle': 'Retirer le compte de CelikPanel de {engine} ?', // 81e58f83
        'dbacc.removeLostAdd': 'Ajouter et supprimer des bases de données depuis le panneau', // 044da76b
        'dbacc.removeLostUsers': 'Ajouter et supprimer des utilisateurs de base de données et changer leur mot de passe depuis le panneau', // 0a6636dd
        'dbacc.removeKeptData': 'Les bases de données existantes et leurs données', // 237ebfed
        'dbacc.removeKeptSites': 'Les sites web continuent d’utiliser leurs bases de données', // 3471371e
        'dbacc.removeKeptOwn': 'Votre propre accès au serveur', // 7393bb99
        'dbacc.removeConfirm': 'Retirer le compte', // c14af7dc
        'dbacc.removeProgress': 'Retrait du compte de CelikPanel', // 92124a25
        'dbacc.removed': 'Le compte de CelikPanel a été retiré de {engine}.', // 8c41a4f9
        'dbacc.missingTitle': 'CelikPanel n’a pas de compte sur {engine}', // 5c403c38
        'dbacc.missingWhy': 'L’ajout de bases de données et d’utilisateurs depuis le panneau échoue tant qu’il n’en a pas.', // f041ad6c
        'dbacc.missingNext': 'Cliquez sur « Ouvrir le compte de CelikPanel ». CelikPanel ouvre un compte pour lui-même et ne touche pas à votre mot de passe root.', // 6ba5cfb3
        'dbacc.open': 'Ouvrir le compte de CelikPanel', // 5610c3cb
        'dbacc.opening': 'Ouverture du compte…', // ae1d0557
        'dbacc.opened': 'CelikPanel a maintenant son propre compte sur {engine}.', // 443f0eb1
        'dbacc.passwordTitle': 'Mot de passe de CelikPanel pour {engine}', // 86ac5e8e
        'dbacc.passwordRecorded': 'L’affichage de ce mot de passe est inscrit au journal d’audit, comme son changement. Il n’est pas conservé sur cette page après la fermeture de cette fenêtre.', // b1e03254
        'dbacc.copy': 'Copier', // e21f935f
        'dbacc.copied': 'Copié', // 8d525e5f
        'dbgf.title': 'Droits sur les bases de données par nom exact', // 4517e26c
        'dbgf.intro': 'MariaDB lit un droit sur une base de données dont le nom contient « _ » comme un motif ; un compte pouvait donc utiliser aussi d’autres bases de données au nom semblable. CelikPanel écrit maintenant chaque droit avec le nom exact de la base de données et réécrit ceux qu’il avait donnés auparavant.', // 81d66348
        'dbgf.counts': '{narrowed} restreints à leur propre base de données · {left} {left|one=laissé tel quel|other=laissés tels quels} · {waiting} en attente', // 9cb04da7
        'dbgf.engine.local': 'MariaDB de ce serveur', // c4a734b5
        'dbgf.engine.registered': '{name} (serveur de bases de données enregistré)', // 6d24d81e
        'dbgf.unverifiable': 'Les droits donnés sur ce serveur ne peuvent pas être vérifiés par CelikPanel (depuis {time}) : le compte avec lequel il se connecte ne peut pas lire la table mysql.db ; un droit n’est donc pas relu après avoir été donné. Les droits sont tout de même donnés avec le nom exact de la base de données. Une nouvelle base de données dont le nom ne conviendrait pas ainsi est refusée avant toute écriture ; un utilisateur attribué à une base existante portant un tel nom reçoit la forme en motif que ses droits ont toujours eue, et ce droit figure ci-dessous. Pour que chaque droit soit vérifié, donnez à ce compte le droit de lire mysql.db (GRANT SELECT ON mysql.db TO le compte) ; rien d’autre n’est nécessaire.', // 7f567e6a
        'dbgf.checked': 'Dernière vérification : {time}.', // 4e22d78f
        'dbgf.unread': 'Ce qui a été fait n’a pas pu être lu.', // 2f64bb4a
        'dbgf.retry': 'Réessayer', // d8b8392e
        'dbgf.state.done': 'Chaque droit donné ici par CelikPanel désigne sa propre base de données.', // 30afd659
        'dbgf.state.running': 'Les droits sont en cours de réécriture avec le nom exact des bases de données.', // 1dc1c05d
        'dbgf.state.running.then': 'Chaque droit reçoit d’abord sa forme exacte et perd l’ancienne ensuite ; aucun site ne perd donc l’accès.', // 36c12355
        'dbgf.state.starting': 'Attente de quelques minutes après le démarrage du panneau.', // 5dac4482
        'dbgf.state.starting.why': 'CelikPanel attend après son démarrage, afin qu’une mise à jour puisse d’abord terminer ses contrôles.', // f02ea8c5
        'dbgf.state.update_verifying': 'En attente de la confirmation de la mise à jour du panneau.', // f37f059d
        'dbgf.state.update_verifying.why': 'La mise à jour de CelikPanel termine encore ses contrôles, ou un retour à la version précédente est en cours.', // 29c2f25e
        'dbgf.state.update_unknown': 'En attente : les données de la dernière mise à jour du panneau n’ont pas pu être lues.', // 58de4413
        'dbgf.state.update_unknown.why': 'CelikPanel lit ces données avant de modifier des droits sur les bases de données, et n’a pas pu les lire maintenant.', // 560740ea
        'dbgf.state.update_unknown.next': 'Si cela persiste, ouvrez Paramètres › Mises à jour et consultez la dernière mise à jour.', // 4d8c3b35
        'dbgf.state.server_busy': 'En attente que le serveur soit libre.', // 3e292873
        'dbgf.state.server_busy.why': 'Une autre modification est en cours sur ce serveur : une opération du panneau, une mise à jour de paquets ou l’agent.', // ac66991e
        'dbgf.state.agent_version': 'En attente de la fin de la mise à jour du panneau.', // 6e2b36f7
        'dbgf.state.agent_version.why': 'Le panneau et son agent n’ont pas encore la même version.', // e3245cd1
        'dbgf.state.records_unread': 'Non déterminé lors de ce passage : CelikPanel n’a pas pu lire ses propres données.', // 5c7ebe97
        'dbgf.state.records_unread.why': 'Avant toute modification d’un droit, CelikPanel lit dans ses données quel utilisateur a quelle base de données ; elles n’ont pas pu être lues maintenant ; rien n’a donc été modifié.', // 818e679a
        'dbgf.state.records_unread.next': 'Si cela persiste, cherchez dans le journal de CelikPanel pourquoi sa base de données n’a pas pu être lue.', // d5c758da
        'dbgf.state.agent_unreachable': 'En attente de l’agent de CelikPanel.', // cc7e4329
        'dbgf.state.agent_unreachable.why': 'L’agent n’a pas répondu.', // 7cc1f273
        'dbgf.state.agent_unreachable.next': 'Si cela persiste, redémarrez l’agent sur le serveur : sudo systemctl restart celikpanel-agent (si vous êtes connecté en tant que root, omettez sudo).', // df61abb7
        'dbgf.state.convert_retry': 'Certains droits n’ont pas encore pu être réécrits.', // 0be5a6f7
        'dbgf.state.convert_retry.why': 'Le serveur de bases de données a refusé une étape ou n’y a pas répondu. Chaque essai relit d’abord le serveur, et le droit exact est toujours écrit avant que l’ancien soit retiré.', // 8b747f45
        'dbgf.state.convert_failed': 'Certains droits n’ont pas pu être réécrits après trois essais.', // 8032c320
        'dbgf.state.convert_failed.next': 'La raison figure dans le journal de CelikPanel (recherchez « database rights »). Vous pouvez aussi les restreindre à la main avec l’instruction sous « Détails ».', // 42dd44db
        'dbgf.state.credential_refused': 'Le serveur de bases de données a refusé le compte que CelikPanel utilise pour lui.', // 94a94b1e
        'dbgf.state.credential_refused.next': 'Donnez un nouveau mot de passe au compte de CelikPanel sur cette page : « Le compte avec lequel CelikPanel se connecte à ce service » › Plus › Nouveau mot de passe….', // ee4b65b0
        'dbgf.state.credential_refused.nextRegistered': 'Saisissez le mot de passe actuel du compte dans l’enregistrement de ce serveur de bases de données.', // f5750716
        'dbgf.state.credential_unreadable': 'Le compte que CelikPanel utilise pour ce serveur de bases de données n’a pas pu être ouvert.', // 1bac14b5
        'dbgf.state.engine_unreachable': 'Le serveur de bases de données n’a pas répondu.', // 2648b377
        'dbgf.state.engine_unreachable.next': 'Vérifiez que MariaDB est en cours d’exécution sur ce serveur et qu’il est accessible depuis celui-ci.', // 7e961e6a
        'dbgf.state.no_grant_rights': 'Le compte que CelikPanel y utilise ne peut pas lire ou modifier les droits.', // f8bfdc31
        'dbgf.state.no_grant_rights.next': 'Ce compte doit pouvoir lire et modifier les droits de tous les comptes : sur MariaDB, il s’agit de ALL PRIVILEGES ON *.* WITH GRANT OPTION, comme pour le compte propre à CelikPanel. Ou restreignez les droits à la main avec les instructions ci-dessous.', // b358763d
        'dbgf.state.not_mariadb': 'Ce serveur de bases de données n’est pas MariaDB ({version}) ; ses droits sont donc seulement affichés.', // 5cf18c59
        'dbgf.state.not_mariadb.next': 'Restreignez un droit à la main avec l’instruction sous « Détails » là où un compte ne doit atteindre que sa propre base de données.', // 7e87f735
        'dbgf.then.auto': 'Le démarrage est automatique ; vous n’avez rien à faire.', // 4c593f2d
        'dbgf.then.hourly': 'Vérifié à nouveau toutes les heures ; cela reprend automatiquement une fois la cause disparue.', // 8458bbef
        'dbgf.then.retry': 'Nouvel essai d’ici une heure ; un droit qui échoue trois fois attend un jour.', // d031e1b4
        'dbgf.then.day': 'Nouvel essai un jour après le troisième échec.', // caa37018
        'dbgf.narrowed.title': 'Droits restreints qui donnaient aussi accès à d’autres bases de données', // a1dee46f
        'dbgf.narrowed.row': '{account} pouvait aussi atteindre {reached} en plus de {database} ; ce n’est plus le cas.', // cf40679c
        'dbgf.narrowed.hint': 'Si une application a besoin d’un tel accès, donnez ce droit délibérément.', // 6a17f9c3
        'dbgf.left.title': 'Droits laissés tels quels', // 1c4b9187
        'dbgf.left.why': 'Chacun de ces droits est écrit comme un motif ; le compte peut donc aussi utiliser des bases de données dont le nom correspond simplement à ce motif.', // 2cb3675b
        'dbgf.left.reachesNow': 'Accès actuel : {list}.', // e09efee6
        'dbgf.left.reachesNone': 'Il n’atteint aucune autre base de données actuellement.', // 5171c31b
        'dbgf.left.reason.not_provable': 'CelikPanel n’a pas donné ces droits (comptes créés à la main, ou bases de données que CelikPanel n’a plus dans ses données) ; il les laisse donc tels quels :', // 685360fb
        'dbgf.left.reason.owner_row': 'Ces droits comportent celui de transmettre des droits, ou un droit que CelikPanel ne donne jamais ; ils relèvent donc du propriétaire du serveur :', // 4c5eb3d4
        'dbgf.left.reason.not_mariadb': 'Ces droits sont sur un serveur de bases de données qui n’est pas MariaDB, où ils ne sont pas réécrits automatiquement :', // ce638c8c
        'dbgf.left.todo': 'Là où un compte ne doit atteindre que sa propre base de données, utilisez l’instruction sous « Détails ». Laissez un droit qui atteint délibérément plusieurs bases de données.', // 30681b6a
        'dbgf.details': 'Détails', // 45989de4
        'dbgf.state.record_failed': 'Ce qui a été trouvé sur ce serveur de bases de données n’a pas pu être enregistré.', // 63098230
        'dbgf.state.record_failed.next': 'La raison figure dans le journal de CelikPanel (recherchez « database rights »).', // c6e8ab41
        'dbgf.left.reason.database_missing': 'Ces droits désignent une base de données que CelikPanel a encore dans ses données mais qui n’existe plus sur ce serveur (elle a été retirée en dehors de CelikPanel) ; rien n’est donc donné pour elle. C’est à vous d’agir : supprimez cette base de données sous Bases de données (cela retire aussi ces droits), ou recréez-la sous le même nom :', // ab5b60b6
        'dbgf.left.reason.name_too_long': 'Ces droits désignent une base de données dont le nom est trop long pour un droit par nom exact (chaque trait de soulignement compte double ; la limite est de 64) ; ils restent donc tels quels :', // b242edc8
        'dbgf.left.reachesMore': '{list} et {more} de plus', // 437eab12
        'dbgf.account.role': 'rôle {name}', // 569c0d7c
        'dbgf.account.anonymous': 'compte anonyme {name}', // 6d1a854c
        'dbgf.statement.narrow': 'Cette instruction donne les mêmes droits sur la seule base de données, par son nom exact, puis retire le motif.', // aa5589e5
        'dbgf.statement.remove': 'Cette instruction retire entièrement le droit : le compte perd cet accès. Ne l’exécutez que si le compte ne doit pas l’avoir.', // 8ff190b8
        'dbgf.blocked.title': 'Droits que CelikPanel n’a pas encore pu réécrire', // aad75935
        'dbgf.blocked.hint': 'Un nouvel essai a lieu un jour après le troisième échec ; vous pouvez aussi les restreindre à la main.', // 69188045
    },
    dbToolsDoor: {
        'dbtd.opening': 'Ouverture de {name}…', // 596315e0
        'dbtd.oneAtATime': 'Un seul outil à la fois dans un navigateur : ouvrir phpMyAdmin ferme une fenêtre phpPgAdmin ouverte, et inversement.', // 79ddb5d2
        'dbtd.where': 'Les outils s’ouvrent dans leur propre fenêtre, à l’adresse {address}.', // 221e8420
        'dbtd.import': 'Fichiers volumineux : utilisez la fonction « Importer » du panneau pour la base de données sur cette page. Les outils n’acceptent que des fichiers plus petits : la page d’importation de phpMyAdmin indique sa limite, et un fichier plus grand est refusé avec un message qui le précise.', // e7ab6bd0
        'dbtd.blocked': 'Le navigateur n’a pas laissé le panneau ouvrir une nouvelle fenêtre. Ouvrez {name} avec ce lien dans la minute qui suit :', // 48569c96
        'dbtd.blockedLink': 'Ouvrir {name}', // f687d181
        'dbtd.linkOld': 'Ce lien a plus d’une minute. Cliquez à nouveau sur « Ouvrir {name} ».', // 5187a9bd
        'dbtd.noAnswer': 'Le panneau n’a pas répondu ; {name} ne s’est donc pas ouvert. Vérifiez la connexion, puis cliquez à nouveau sur « Ouvrir {name} ».', // 4417b7a2
        'dbtd.refused': '{name} ne s’est pas ouvert : {reason}', // f4f2de3d
        'dbtd.notInstalled': '{name} n’est pas installé sur ce serveur. L’administrateur du serveur l’installe sous Composants ; ensuite, cliquez à nouveau sur « Ouvrir {name} ».', // dfdfca5e
        'dbtd.removing': '{name} est en cours de retrait de ce serveur ; il ne s’ouvre donc pas. L’administrateur du serveur peut le réinstaller sous Composants.', // ac35cdfc
        'dbtd.stateUnknown': 'Le panneau n’a pas pu vérifier si {name} est installé ; il ne s’est donc pas ouvert. Cliquez à nouveau sur « Ouvrir {name} » dans un instant.', // 7e359be4
        'dbtd.tooMany': '« Ouvrir » a été utilisé trop souvent en peu de temps. Attendez une minute, puis cliquez à nouveau sur « Ouvrir {name} ».', // 6e13e7c2
        'dbtd.starting': 'Le panneau est encore en cours de démarrage ; les outils ne peuvent donc pas encore s’ouvrir. Cliquez à nouveau sur « Ouvrir » dans un instant.', // 8ea8aeae
        'dbtd.port.panel': 'Les outils ne peuvent pas s’ouvrir : ils ont besoin du port 1924, que le panneau utilise lui-même. Changez le port du panneau ; les outils s’ouvrent ensuite.', // 913c2851
        'dbtd.port.panelAction': 'Ouvrir le réglage du port du panneau', // 925fe80d
        'dbtd.port.site': 'Les outils ne peuvent pas s’ouvrir : le site Node.js {site} utilise le port 1924, dont ils ont besoin. Enregistrez à nouveau les paramètres Node.js de ce site (il reçoit un port libre, sur lequel son programme doit écouter), puis cliquez sur « Réessayer ».', // bd34c691
        'dbtd.port.siteAction': 'Ouvrir {site}', // 5d02fd63
        'dbtd.port.other': 'Les outils ne peuvent pas s’ouvrir : un autre programme de ce serveur écoute sur le port 1924. Le propriétaire du serveur l’arrête ou change son port (la commande ci-dessous montre lequel), puis clique sur « Réessayer ».', // 1970c322
        'dbtd.port.unchecked': 'Les outils ne peuvent pas s’ouvrir : le panneau n’a pas pu vérifier quel site utilise le port 1924 ; il n’a donc pas pris ce port. Cliquez sur « Réessayer » : le panneau vérifie à nouveau.', // ebef9691
        'dbtd.port.uncheckedNotAdmin': 'Les outils de base de données ne peuvent pas s’ouvrir en ce moment : le panneau n’a pas pu vérifier le port 1924. Cliquez à nouveau sur « Ouvrir » dans un instant ; si cela persiste, l’administrateur du serveur clique sur « Réessayer ».', // 2ad870af
        'dbtd.port.notAdmin': 'Les outils de base de données ne peuvent pas s’ouvrir sur ce serveur en ce moment : leur port 1924 n’est pas libre. L’administrateur du serveur corrige cela ; cliquez ensuite à nouveau sur « Ouvrir ».', // 21f5fc7c
        'dbtd.port.retry': 'Réessayer', // d8b8392e
        'dbtd.port.retrying': 'Ouverture du port 1924 dans le panneau…', // 93ccbfba
        'dbtd.port.stillClosed': 'Le port 1924 est toujours occupé ; les outils ne peuvent donc pas encore s’ouvrir. La ligne ci-dessus indique que faire.', // b4d44676
        'dbtd.fw.off': 'Le pare-feu de CelikPanel est désactivé. Si un pare-feu de ce serveur ou de votre hébergeur bloque le port 1924, autorisez-y TCP 1924.', // 526fef61
        'dbtd.fw.notApplied': 'Le pare-feu de CelikPanel n’autorise pas le port 1924. « Ouvrir le port » l’autorise (la même mise à jour du pare-feu que lors d’une installation : elle remet le pare-feu aux règles propres à CelikPanel). Le panneau ne le fait de lui-même qu’une seule fois, quelques minutes après son démarrage, et seulement si rien d’autre dans le pare-feu ne diffère de ses propres règles.', // 8a89241a
        'dbtd.fw.failed': 'Le pare-feu de CelikPanel n’a pas pu autoriser le port 1924. Consultez la page Pare-feu, puis cliquez sur « Ouvrir le port ».', // 6e8b14e9
        'dbtd.fw.unknown': 'Il n’a pas été possible de lire à l’instant si le pare-feu de CelikPanel autorise le port 1924 ; la carte le relit à sa prochaine ouverture.', // 435a39e7
        'dbtd.fw.open': 'Ouvrir le port', // a4dac639
        'dbtd.fw.opening': 'Autorisation du port 1924 dans le pare-feu…', // 9e11b1ee
        'dbtd.fw.openFailed': 'Le pare-feu n’a pas autorisé le port 1924 : {reason}', // 3389ce83
        'dbtd.check': 'Vérifier le port 1924 depuis ce navigateur', // 281ff516
        'dbtd.checking': 'Vérification du port 1924 depuis ce navigateur…', // 301e2be0
        'dbtd.check.answers': 'Le port 1924 répond depuis ce navigateur.', // 95636be5
        'dbtd.check.noAnswer': 'Ce navigateur ne peut pas atteindre le port 1924 ; un outil ne s’ouvrirait donc pas maintenant. La vérification ne peut pas distinguer deux causes : un pare-feu placé devant le serveur (chez l’hébergeur ou sur votre propre réseau) ferme le port - le propriétaire du serveur y autorise TCP 1924 ; ou ce navigateur n’a pas encore accepté le certificat du panneau pour ce port - ouvrez une fois l’adresse des outils ci-dessous, acceptez le certificat comme vous l’avez fait pour le panneau, puis vérifiez à nouveau.', // b22d670b
        'dbtd.check.opening': 'Les outils de base de données deviennent accessibles quelques minutes après le démarrage du panneau : le pare-feu de CelikPanel autorise alors leur port de lui-même. Personne n’a à intervenir ; cliquez à nouveau sur « Ouvrir » dans quelques minutes.', // e8735fff
        'dbtd.check.notLetIn': 'Les outils de base de données ne sont pas encore accessibles : le pare-feu du serveur n’autorise pas leur port. L’administrateur du serveur l’autorise depuis « Problèmes actuels ».', // 4b2b0252
        'dbtd.check.certLink': 'Ouvrir {address} pour accepter son certificat', // e8884118
        'dbtd.off': 'Les outils de base de données ne s’ouvrent que si le panneau lui-même est servi en HTTPS, et ce panneau fonctionne sans. Le propriétaire du serveur définit CELIKPANEL_TLS=1 dans /etc/celikpanel/panel.env et redémarre le panneau (sudo systemctl restart celikpanel-panel) ; les outils s’ouvrent ensuite.', // 5d6c9076
        'dbtd.check.notHttps': 'Ce navigateur n’a pas pu vérifier le port 1924, car le panneau n’est pas ouvert en HTTPS ; on ne sait donc pas s’il répond.', // c4e58b7c
        'dbtd.check.blocked': 'Ce navigateur n’a pas laissé la page vérifier le port 1924 ; on ne sait donc pas s’il répond. Ouvrez un outil : s’il ne s’ouvre pas, autorisez TCP 1924 chez l’hébergeur.', // 7d3b981a
    },
    domainOps: {
        'dhealth.title': 'Santé de ce domaine', // 73f88be4
        'dhealth.checking': 'Lecture des derniers contrôles…', // 892dc501
        'dhealth.unknown': 'Les derniers contrôles n’ont pas pu être lus ; la santé de ce domaine n’est donc pas affichée. Cela ne signifie pas que tout va bien. Rien n’a été modifié.', // dae2b303
        'dhealth.allGood': 'Tout ce qui a été contrôlé va bien.', // dd8b1c79
        'dhealth.note': 'D’après les derniers contrôles du panneau ; rien n’est interrogé à l’ouverture de cette page.', // d5659ab7
        'dhealth.earlier': '(réponse précédente, nouveau contrôle en cours)', // 081bda08
        'dhealth.unknownCode': 'Ce contrôle a donné une réponse que cette page ne peut pas lire ; il n’est donc pas affiché comme bon.', // 66eb5344
        'dhealth.site.up': 'Le site web répond', // 1771f0d1
        'dhealth.site.down': 'Le site web n’a pas répondu au dernier contrôle : {reason}.', // d2d72d28
        'dhealth.site.checks_off': 'Les contrôles des sites web sont désactivés ; on ne sait donc pas si le site répond.', // be51eed4
        'dhealth.site.not_checked': 'Site web pas encore contrôlé. Le premier contrôle a lieu dans les cinq minutes.', // 2be484cb
        'dhealth.site.stale': 'Site web non contrôlé récemment ; les contrôles du panneau se sont peut-être arrêtés. On ne sait pas s’il répond maintenant.', // 56ea012c
        'dhealth.site.unreadable': 'Le dernier contrôle du site web n’a pas pu être lu.', // bba60174
        'dhealth.reason.timeout': 'aucune réponse en 10 secondes', // 35c8fd40
        'dhealth.reason.refused': 'le serveur web a refusé la connexion', // ea230495
        'dhealth.reason.tls': 'la connexion sécurisée a échoué', // e73bb3df
        'dhealth.reason.closed': 'la connexion a été fermée sans réponse', // b2fabd19
        'dhealth.reason.http_5xx': 'le site a répondu par une erreur du serveur', // 4e78314e
        'dhealth.reason.error': 'la requête a échoué', // 8b006e29
        'dhealth.certificate.valid': 'Certificat encore valide {days} {days|one=jour|other=jours}', // ce959240
        'dhealth.certificate.none': 'Pas de certificat : les visiteurs voient un avertissement de sécurité.', // e1471738
        'dhealth.certificate.expired': 'Le certificat a expiré : les visiteurs voient un avertissement de sécurité.', // 0e9b98c4
        'dhealth.certificate.expiring': 'Le certificat expire dans {days} {days|one=jour|other=jours} et n’a pas encore été renouvelé.', // a2b71397
        'dhealth.certificate.served_invalid': 'Le site sert un certificat qui n’est pas valide pour son nom.', // fc33f7e1
        'dhealth.certificate.unreadable': 'La date de fin du certificat n’a pas pu être lue.', // 87edf2c1
        'dhealth.dns.here': 'Le domaine pointe ici', // ed215894
        'dhealth.dns.notHere': 'Le domaine ne pointe pas encore vers ce serveur. La carte ci-dessus indique ce qu’il faut changer auprès de votre bureau d’enregistrement.', // 05edf29f
        'dhealth.dns.unknown': 'On ne sait pas encore vers où pointe le domaine. La carte ci-dessus le vérifie.', // bfcb7f37
        'dhealth.mail.complete': 'Envoi et authentification des e-mails complets', // 5e195bfe
        'dhealth.mail.auth_missing': 'L’authentification des e-mails est incomplète (manque : {items}) : les e-mails de ce domaine peuvent arriver dans les spams.', // 50cb6518
        'dhealth.mail.auth_spreading': 'L’authentification des e-mails ({items}) est publiée et se propage encore dans le DNS. Rien à faire.', // 35ce23aa
        'dhealth.mail.port25_blocked': 'Ce serveur ne peut pas envoyer d’e-mails vers l’extérieur : le port sortant 25 est bloqué.', // 59646aa6
        'dhealth.mail.listed': 'L’adresse de ce serveur figure sur une liste de blocage antispam ({items}) : d’autres serveurs de messagerie peuvent refuser ses e-mails.', // 11225d60
        'dhealth.mail.listed_policy': 'L’adresse de ce serveur figure sur une liste de politique ({items}) des adresses qui ne devraient pas envoyer d’e-mails directement. Ce n’est pas un signalement de spam, mais certains serveurs de messagerie peuvent refuser ses e-mails.', // 6469526b
        'dhealth.mail.ptr_missing': 'L’adresse de ce serveur n’a pas de nom inverse ; d’autres serveurs de messagerie peuvent donc refuser ses e-mails.', // 5df126e6
        'dhealth.mail.ptr_refused': 'Le nom inverse de l’adresse {items} de ce serveur n’est pas correct ; Gmail refuse donc les e-mails envoyés depuis cette adresse.', // 5c80b568
        'dhealth.mail.host_address_missing': 'Le nom du serveur de messagerie ne mène pas à son adresse {items} dans le DNS ; Gmail refuse donc les e-mails envoyés depuis cette adresse.', // fc4635df
        'dhealth.mail.host_address_spreading': 'L’enregistrement DNS de l’adresse {items} du serveur de messagerie est publié et se propage encore. Rien à faire.', // ba71644a
        'dhealth.mail.spf_ipv6': 'L’enregistrement SPF n’autorise pas toutes les adresses de ce serveur : les e-mails de ce domaine peuvent arriver dans les spams.', // 85b96a40
        'dhealth.mail.not_checked': 'Messagerie non contrôlée récemment.', // 7f1abd56
        'dhealth.mail.unreadable': 'Le dernier contrôle de la messagerie n’a pas pu être lu.', // c7e61447
        'dhealth.disk.within': 'Disque : {used} sur {limit}', // 2da524bb
        'dhealth.disk.no_limit': 'Disque : {used}, sans limite', // 0bb24782
        'dhealth.disk.near': 'Disque rempli à {percent} % ({used} sur {limit}).', // 67be2b59
        'dhealth.disk.over': 'Disque plein ({used} sur {limit}) : les nouveaux téléversements et les sauvegardes manuelles s’arrêtent.', // 22e1e766
        'dhealth.disk.not_measured': 'Utilisation du disque pas encore mesurée.', // d1cbd14e
        'dhealth.disk.unreadable': 'La mesure du disque n’a pas pu être lue.', // e827ed96
        'dhealth.disk.makeRoom': 'Supprimez ce dont vous n’avez plus besoin, ou voyez avec {who} pour obtenir plus d’espace.', // dc1ca5b5
        'dhealth.disk.folder_missing_admin': 'L’utilisation du disque ne peut pas être entièrement mesurée : le dossier de {items} manque sur le serveur ; une restriction due à la limite de disque n’est donc pas levée. Remettez le dossier en place depuis une sauvegarde, ou supprimez ce site dans le panneau s’il n’est plus utilisé ; la mesure suivante décide ensuite.', // c56d1cf3
        'dhealth.disk.access_too_large_admin': 'Le dossier temporaire de l’accès en ligne de commande de {items} contient trop de fichiers pour être compté ; les téléversements sont donc restreints jusqu’à ce que le titulaire du site y supprime ce qui n’est pas nécessaire ; la mesure suivante décide ensuite.', // d1b53807
        'dhealth.disk.access_too_large': 'Le dossier temporaire de l’accès en ligne de commande de {items} contient trop de fichiers pour être compté ; les téléversements sont donc restreints jusqu’à ce que vous y supprimiez ce dont vous n’avez pas besoin ; la mesure suivante décide ensuite.', // 9d316511
        'dhealth.disk.access_too_large_nolimit_admin': 'L’utilisation du disque ({used}) n’est comptée qu’en partie : le dossier temporaire de l’accès en ligne de commande de {items} contient trop de fichiers pour être compté. Il n’y a pas de limite de disque ; rien n’est donc restreint.', // 83b55d1e
        'dhealth.disk.folder_missing': 'L’utilisation du disque ne peut pas être entièrement mesurée : le dossier de {items} manque sur le serveur ; une restriction due à la limite de disque n’est donc pas levée ; votre hébergeur corrige cela.', // 7613d68d
        'dhealth.backup.recent': 'Dernière sauvegarde il y a {days} {days|one=jour|other=jours}', // daf7fc20
        'dhealth.backup.recentToday': 'Dernière sauvegarde aujourd’hui', // d8b6ebe4
        'dhealth.backup.recent_manual': 'Dernière sauvegarde il y a {days} {days|one=jour|other=jours} (pas de sauvegarde automatique)', // e204a806
        'dhealth.backup.recent_manualToday': 'Dernière sauvegarde aujourd’hui (pas de sauvegarde automatique)', // 1feee163
        'dhealth.backup.schedule_failed': 'La dernière sauvegarde automatique a échoué.', // c6868de7
        'dhealth.backup.none': 'Aucune sauvegarde n’a été faite.', // d32afb96
        'dhealth.backup.old': 'La dernière sauvegarde date de {days} {days|one=jour|other=jours}.', // c0b0a13f
        'dhealth.backup.old_no_schedule': 'La dernière sauvegarde date de {days} {days|one=jour|other=jours} et aucune sauvegarde automatique n’est configurée.', // 80d47934
        'dhealth.backup.first_pending': 'La première sauvegarde automatique n’a pas encore eu lieu.', // 1a0bf9b0
        'dhealth.backup.unreadable': 'Les données des sauvegardes n’ont pas pu être lues.', // bef190b6
        'dhealth.fix.hosting.ssl': 'Ouvrir SSL/TLS', // c2ec553f
        'dhealth.fix.advanced.logs': 'Ouvrir les journaux', // f0ff8968
        'dhealth.fix.advanced.backups': 'Ouvrir Sauvegardes', // b0444890
        'dhealth.fix.mail': 'Ouvrir Messagerie', // 1f2cf15b
        'dhealth.fix.files': 'Ouvrir Fichiers', // 6e60f9c4
        'dhealth.fix.page./monitoring': 'Ouvrir Surveillance', // 19ef7c4d
        'dhealth.fix.page./users': 'Changer la limite', // 84b8fc66
        'dhealth.contact.administrator': 'Contactez l’administrateur pour corriger cela.', // 457973f1
        'dhealth.contact.provider': 'Contactez votre hébergeur pour corriger cela.', // 2cc88307
        'dhealth.contact.owner': 'Demandez au titulaire du compte de corriger cela.', // 84a16e12
        'dhealth.who.administrator': 'l’administrateur', // 3633d78a
        'dhealth.who.provider': 'votre hébergeur', // 11aefcc5
        'dhealth.who.owner': 'le titulaire du compte', // 844e326e
        'activity.title': 'Activité', // 38da1505
        'activity.subtitle': 'Ce qui a été fait dans votre compte, du plus récent au plus ancien.', // b162cd6f
        'activity.subtitleReseller': 'Ce qui a été fait dans votre compte et dans ceux de vos clients, du plus récent au plus ancien.', // 79d2ccd2
        'activity.subtitleTeam': 'Ce que vous avez fait, du plus récent au plus ancien.', // 82ed6536
        'activity.checking': 'Lecture de l’activité…', // 307d84a6
        'activity.unknown': 'L’activité n’a pas pu être lue ; elle n’est donc pas affichée. Cela ne signifie pas que rien n’a été fait. Rien n’a été modifié.', // c4e4be87
        'activity.empty': 'Rien n’a encore été enregistré.', // b59069c7
        'activity.incomplete': 'Certaines actions récentes sont encore en cours d’enregistrement et peuvent manquer ici un instant.', // 3c28e84a
        'activity.older': 'Afficher les plus anciennes', // ade7cb14
        'activity.olderFailed': 'L’activité plus ancienne n’a pas pu être lue. Réessayez.', // d1af8725
        'activity.end': 'C’est le début de l’activité enregistrée.', // 6df37e89
        'activity.col.time': 'Quand', // cf9c7aa2
        'activity.col.who': 'Qui', // c17b94b8
        'activity.col.what': 'Contenu', // f8cf83a7
        'activity.col.ip': 'Depuis', // 21819769
        'activity.actor.you': 'Vous', // 08b04193
        'activity.actor.administrator': 'L’administrateur', // 4dddc394
        'activity.actor.provider': 'Votre hébergeur', // 0250475d
        'activity.actor.team_member': '{name} (membre de l’équipe)', // 4c6b88b7
        'activity.actor.system': 'Le panneau', // 5326ad99
        'activity.actor.someone': 'Quelqu’un d’autre', // 3233cb04
        'activity.as': '{who}, en tant que {name}', // b1377ae2
        'activity.generic': 'Une action dans le panneau', // 63841eb9
        'activity.cardTitle': 'Activité', // 38da1505
        'activity.cardText': 'Consultez ce qui a été fait dans votre compte, par vous et par ceux qui ont agi pour vous.', // e4000d48
        'activity.cardTextTeam': 'Consultez ce que vous avez fait dans le panneau.', // 8fa9dd67
        'activity.cardOpen': 'Ouvrir l’activité', // c3925bf4
        'activity.recentTitle': 'Activité récente', // 6cb44b56
        'activity.recentAll': 'Toute l’activité', // 29ebb2ef
    },
    mailBack: {
        'mback.open': 'Récupérer des e-mails…', // fbd37336
        'mback.openHint': 'Montre ce qui se trouve dans une copie mais plus dans la boîte mail, et récupère ce que vous choisissez.', // a4a61422
        'mback.title': 'Récupérer des e-mails', // 9501ab01
        'mback.back': 'Retour aux sauvegardes des e-mails', // c781c35b
        'mback.intro': 'Seul ce qui manque est récupéré, dans le dossier où il se trouvait. Rien dans la boîte mail n’est modifié, remplacé ni supprimé.', // 1e0d1c85
        'mback.mailbox': 'Boîte mail', // 0a461c04
        'mback.all': 'Toutes les boîtes mail de ce domaine', // a3c338b2
        'mback.day': 'Copie du', // 38220e7d
        'mback.dayMessages': '{date} ({n} {n|one=message|other=messages})', // cbb8acdc
        'mback.dayHint': 'Choisissez un jour où le message était encore là. Les copies sont créées la nuit.', // 20f78abb
        'mback.dayAllHint': 'Pour chaque boîte mail, sa dernière copie créée jusqu’à ce moment est utilisée.', // f07c8a47
        'mback.logged': 'Vous voyez l’expéditeur, l’objet et la date, mais pas le texte. Chaque consultation est inscrite au journal d’activité.', // 3fe33e5d
        'mback.look': 'Afficher ce qui manque', // 441c2b21
        'mback.reading': 'Lecture des copies…', // ab9fff63
        'mback.unread': 'Les copies n’ont pas pu être lues. Rien n’a été modifié.', // 9da46a69
        'mback.none': 'Il n’y a pas encore de copie', // ff4f591d
        'mback.noneHint': 'Les boîtes mail sont copiées d’elles-mêmes chaque nuit. « Sauvegarder maintenant » sur la page précédente crée une copie aussitôt.', // 46b6a29c
        'mback.runningNow': 'Des e-mails sont en cours de récupération dans ce domaine', // 21df747c
        'mback.showProgress': 'Montrer l’avancement', // c2904af5
        'mback.following': 'Lecture de l’avancement…', // 68d6db97
        'mback.followUnread': 'L’avancement n’a pas pu être lu. Le travail continue sur le serveur.', // cf23cae6
        'mback.fetching': 'Récupération de la copie', // 8f2a6df7
        'mback.comparing': 'Comparaison de la copie avec la boîte mail', // f28ad5cd
        'mback.comparingOf': 'Messages examinés : {done} sur {total}', // e89b2351
        'mback.now': 'en ce moment {address}', // e40780be
        'mback.stop': 'Arrêter', // cae7d57b
        'mback.stopFailed': 'Cela n’a pas été arrêté.', // 9b5d2f75
        'mback.nothing': 'Aucun message ne manque', // 147782ba
        'mback.nothingHint': 'Tous les messages de cette copie sont actuellement dans la boîte mail. Si vous n’en voyez pas un, regardez dans ses autres dossiers, comme Corbeille ou Spam, ou choisissez un autre jour.', // f7b12c42
        'mback.missing': 'Messages manquants : {n}', // 1c18c53e
        'mback.copyOf': 'copie du {date}', // c3ca403c
        'mback.partNothing': 'Aucun message ne manque', // 147782ba
        'mback.more': 'Il manque plus de messages qu’une liste ne peut en contenir : {n} messages n’y figurent pas. Récupérez ceux de la liste, puis cherchez à nouveau les autres.', // 153a8b50
        'mback.partUnlisted': 'Manquants, mais absents de cette liste : {n}.', // 74327395
        'mback.everything': 'Choisir tout ce qui manque', // f9e41e86
        'mback.inbox': 'Boîte de réception', // 94835ea2
        'mback.showFolder': 'Afficher les messages de {folder}', // 35be4953
        'mback.chooseFolder': 'Choisir tous les messages de {folder}', // a43296f1
        'mback.chooseMessage': 'Choisir le message « {subject} »', // 1bcdd39a
        'mback.noSubject': '(sans objet)', // 14fee099
        'mback.noSender': '(sans expéditeur)', // 553ad1e7
        'mback.same': 'Le même message se trouve aussi dans « {folder} » de la copie. S’il est choisi dans les deux, il n’est récupéré qu’une fois.', // e12d666a
        'mback.messagesReading': 'Lecture des messages…', // 8fa2fe26
        'mback.messagesUnread': 'Les messages n’ont pas pu être lus. Rien n’a été modifié.', // 6149a4b9
        'mback.page': '{from} à {to} sur {total}', // fc04cb93
        'mback.newer': 'Plus récents', // 718c4569
        'mback.older': 'Plus anciens', // 03281c88
        'mback.chosen': 'Choisis : {n}', // cf756e95
        'mback.chooseFirst': 'Cochez ce qui doit être récupéré.', // de9ae8bf
        'mback.put': 'Remettre en place', // 4a0ee41d
        'mback.putFailed': 'Rien n’a été récupéré.', // 4b512f7f
        'mback.again': 'Choisir une autre copie', // cd4f03b5
        'mback.putting': 'Remise en place : {done} sur {total}', // b61ac248
        'mback.puttingWait': 'Vous pouvez quitter cette page ; le travail continue sur le serveur, et cette page vous le propose à nouveau à votre retour.', // 787f5d2f
        'mback.done': 'Terminé : {n} {n|one=message récupéré|other=messages récupérés}', // b545e750
        'mback.doneNone': 'Terminé : il n’y avait rien à récupérer', // fb2ef3ff
        'mback.doneWhere': 'Les messages sont dans les dossiers où ils se trouvaient, avec leurs dates. Un logiciel de messagerie les affiche à sa prochaine lecture de la boîte mail.', // 34f7aea8
        'mback.skipped': 'Non récupérés une seconde fois, car déjà dans la boîte mail ou choisis dans deux dossiers : {n}.', // 3f3d986d
        'mback.ended': 'Récupérés : {n} sur {total}', // 20db258c
        'mback.endedThen': 'Ce qui a été récupéré reste. Cherchez à nouveau : seul ce qui manque encore est affiché, et rien n’est récupéré deux fois.', // db65339e
        'mback.notReady': 'Les messages ne peuvent pas être affichés', // 9ac12cee
        'mback.detail': 'Détail technique', // d635f31f
        'mback.place': 'Où se trouvent les copies', // 27a54993
        'mback.place.here': 'Ce serveur', // 524e9b69
        'mback.placeHint': 'Ce qui manque dans la boîte mail est d’abord récupéré depuis l’emplacement distant ; cela peut prendre un moment.', // 154226b2
        'mback.bringing': 'La copie est en cours de récupération depuis l’emplacement distant', // f1c3d62e
        'mback.bringingOf': 'Récupéré : {done} sur {total}', // 9ec7e0ce
        'mback.bringingBox': 'boîte mail {n} sur {all}', // ef9d5ef2
        'mback.why.mailbox_full_all': 'Ce qui manque dépasse ce que la boîte mail peut contenir.', // a30f651f
        'mback.next.mailbox_full_all': 'Augmentez la taille de la boîte mail dans l’onglet Comptes, ou supprimez des e-mails devenus inutiles.', // dbda917d
        'mback.why.look_gone': 'La liste n’est plus conservée : elle est abandonnée quand personne ne la consulte pendant 20 minutes, quand vous examinez à nouveau le même domaine, ou quand le service propre au serveur redémarre.', // f672c6b1
        'mback.next.look_gone': 'Cliquez sur « Choisir une autre copie » et cherchez à nouveau.', // 2fe34655
        'mback.why.no_copy': 'Il n’y a pas de copie de cette boîte mail datant de ce jour ou d’avant.', // 2fbd4a88
        'mback.next.no_copy': 'Choisissez un jour plus récent.', // ef81a549
        'mback.why.copy_gone': 'La copie a été supprimée entre-temps, car les anciennes copies laissent la place aux nouvelles.', // 9023690e
        'mback.next.copy_gone': 'Choisissez un autre jour.', // 4bf8910f
        'mback.why.mailbox_full': 'Les messages choisis ont besoin de {needed}, et il reste {room} à la boîte mail sous sa limite de taille. Une petite partie reste libre pour que les nouveaux e-mails continuent d’arriver.', // 3b85855c
        'mback.next.mailbox_full': 'Choisissez moins de messages, libérez de la place dans la boîte mail, ou augmentez sa taille sous Comptes.', // 66a972ca
        'mback.why.running': 'Des e-mails sont déjà en cours de récupération dans cette boîte mail.', // 5bebe3e3
        'mback.next.running': 'Attendez que ce soit terminé, puis cherchez à nouveau.', // fd289e37
        'mback.why.server_busy': 'Le serveur traite déjà autant de boîtes mail qu’il le peut à la fois.', // a6545c89
        'mback.next.server_busy': 'Réessayez dans quelques minutes. Pour un très grand domaine, choisissez une boîte mail à la fois.', // c9135dab
        'mback.why.too_often': 'Des boîtes mail ont été comparées à leurs copies très souvent au cours du dernier quart d’heure. Chaque recherche lit des boîtes mail entières.', // f7c8f91c
        'mback.next.too_often': 'Attendez un quart d’heure, puis cherchez à nouveau.', // b966e475
        'mback.why.mailbox_changed': 'La boîte mail a été supprimée, ou supprimée puis recréée, depuis la comparaison. Ses anciens e-mails ne sont pas placés dans une autre boîte mail.', // 50ea98e8
        'mback.next.mailbox_changed': 'Cherchez à nouveau : les copies de la boîte mail actuelle sont affichées.', // 83849997
        'mback.why.stopped': 'Cela a été arrêté par une personne, ou par votre propre recherche plus récente sur le même domaine.', // 4941c525
        'mback.next.stopped': 'Il n’y a rien à faire. Pour continuer, cherchez à nouveau.', // e99c29b8
        'mback.why.interrupted': 'Le service propre au serveur a redémarré entre-temps. On ne sait pas ici combien de messages ont été récupérés jusque-là.', // 173aaf49
        'mback.next.interrupted': 'Cherchez à nouveau : seul ce qui manque encore est affiché.', // b6285191
        'mback.why.put_failed': 'Le serveur de messagerie n’a pas accepté les messages.', // 31d2e5a6
        'mback.next.put_failed': 'Cherchez à nouveau et refaites un essai. Si cela se reproduit, l’administrateur consulte le détail technique.', // f22b7d5f
        'mback.why.back_unsupported': 'La récupération d’e-mails nécessite Dovecot 2.4, que ce serveur n’a pas. Les copies nocturnes sont tout de même créées.', // 42200743
        'mback.next.back_unsupported': 'L’administrateur peut extraire un message des copies à la main ; le guide explique comment.', // 3b94353c
        'mback.why.store_unsupported': 'Le programme qui conserve les e-mails sur ce serveur n’est pas de ceux dans lesquels CelikPanel peut récupérer des e-mails.', // cd01a8d1
        'mback.next.store_unsupported': 'L’administrateur peut extraire un message des copies à la main ; le guide explique comment.', // 3b94353c
        'mback.why.disk_low': 'Il resterait moins de 2 Go libres sur le disque qui conserve les e-mails. Un disque plein arrêterait la messagerie.', // ad9a0f6d
        'mback.next.disk_low': 'L’administrateur libère de l’espace sur le disque ; il est ensuite possible de réessayer.', // 9719690d
        'mback.why.files_low': 'Le disque qui conserve les e-mails n’a presque plus de numéros de fichier (inodes) ; il ne peut donc presque plus recevoir de nouveau fichier.', // ef5092c5
        'mback.next.files_low': 'L’administrateur supprime les dossiers contenant de très nombreux petits fichiers devenus inutiles ; il est ensuite possible de réessayer.', // ffc97426
        'mback.why.mailbox_busy': 'La boîte mail n’a pas cessé de changer, par exemple parce que des e-mails y sont en cours de copie.', // d2199680
        'mback.next.mailbox_busy': 'Réessayez une fois qu’elle est au repos.', // ba18cfd3
        'mback.why.time_limit': 'Cela a duré plus longtemps que permis et a été interrompu.', // cb4c914c
        'mback.next.time_limit': 'Cherchez à nouveau ; pour un domaine entier, choisissez une boîte mail à la fois.', // 5631b319
        'mback.why.other_mailbox': 'Les copies classées sous le numéro de cette boîte mail appartiennent à une autre boîte mail ; elles ne sont donc pas affichées.', // d782af6f
        'mback.next.other_mailbox': 'L’administrateur déplace ailleurs le dossier indiqué dans le détail technique.', // 209294e6
        'mback.why.folder_missing': 'Le dossier de la boîte mail n’est pas sur le disque.', // a7666929
        'mback.next.folder_missing': 'L’administrateur vérifie ce qu’est devenu le dossier.', // 7cd36050
        'mback.why.copy_failed': 'La copie ou la boîte mail n’a pas pu être lue.', // 2bda7f23
        'mback.next.copy_failed': 'Réessayez. Si cela se reproduit, l’administrateur consulte le détail technique.', // 2f8997c8
        'err.MAIL_BACK_NO_MAILBOX': 'Ce domaine n’a plus cette boîte mail. Ouvrez à nouveau la page.', // 96962da8
        'err.MAIL_BACK_TOO_MANY_MAILBOXES': 'Ce domaine a plus de {most} boîtes mail, le maximum comparé en une fois. Choisissez une seule boîte mail.', // 74256dee
        'err.MAIL_BACK_MAILBOX_CHANGED': 'La boîte mail {address} a été supprimée ou recréée depuis la comparaison ; rien n’a donc été récupéré. Cherchez à nouveau.', // 0cc3035a
    },
    mailConfig: {
        'mcfg.auto.title': 'Les logiciels de messagerie se configurent d’eux-mêmes', // 3a2f285b
        'mcfg.auto.on': 'Thunderbird, Outlook et la plupart des applications de messagerie des téléphones se configurent d’eux-mêmes : la personne ne saisit que l’adresse et le mot de passe. Les paramètres ci-dessous servent de solution de secours.', // 42817c2d
        'mcfg.auto.off': 'Les logiciels de messagerie ne se configurent pas encore d’eux-mêmes pour ce domaine ; les paramètres ci-dessous se saisissent à la main.', // fea8a82c
        'mcfg.auto.partial': 'Les logiciels de messagerie ne se configurent d’eux-mêmes qu’en partie. Ce qui manque :', // 37780f1e
        'mcfg.auto.unknown': 'Il n’a pas été possible de vérifier à l’instant si les logiciels de messagerie se configurent d’eux-mêmes.', // 72f3ecb6
        'mcfg.auto.notServed': 'Le serveur web de ce serveur ne répond pas encore sur {names} pour ce domaine.', // 23890a04
        'mcfg.auto.notSecure': '{names} ne répondent qu’en HTTP simple : le certificat du site web ne les couvre pas ; Outlook ne les utilise donc pas. Une fois que ces noms pointent vers ce serveur, demandez à nouveau le certificat sur la page SSL/TLS et ils y sont ajoutés.', // 0a8d5418
        'mcfg.auto.secureUnknown': 'Il n’a pas été possible de vérifier à l’instant si {names} répondent en HTTPS.', // 8da09283
        'mcfg.auto.recordsMissing': 'Les enregistrements DNS {names} manquent dans la zone de ce domaine.', // eb13cbe3
        'mcfg.auto.recordDifferent': '{name} contient déjà un autre enregistrement DNS. CelikPanel ne le remplace pas ; pour que les logiciels de messagerie puissent l’utiliser, changez-le dans le DNS en un enregistrement {type} pour {content}.', // 622773b9
        'mcfg.auto.recordsElsewhere': 'Le DNS de ce domaine est géré ailleurs. Ajoutez-y ces enregistrements :', // 014a4ad9
        'mcfg.auto.fix': 'Configurer maintenant', // 1bce9df9
        'mcfg.auto.fixReadOnly': 'Votre hébergeur peut configurer cela.', // f0e63814
        'mcfg.auto.confirm': 'CelikPanel réécrit le fichier du serveur web de ce domaine avec les réponses pour les logiciels de messagerie et ajoute les enregistrements DNS manquants ({names}). Les enregistrements existants ne sont jamais remplacés.', // d1c19681
        'mcfg.auto.progress': 'Configuration des logiciels de messagerie', // a6f90719
        'mcfg.auto.done': 'Les logiciels de messagerie peuvent maintenant se configurer d’eux-mêmes pour ce domaine.', // 4627aa94
        'mcfg.auto.doneDnsElsewhere': 'Le serveur web répond maintenant. Ajoutez les enregistrements DNS auprès de l’entreprise qui gère le DNS de ce domaine.', // 217f6d0e
        'mcfg.auto.doneDifferent': 'Le serveur web répond maintenant. {names} contiennent d’autres enregistrements, qui ont été conservés ; changez-les dans le DNS pour terminer.', // cbc4e82b
        'mcfg.auto.siteKept': 'Le fichier du serveur web du site a été modifié par le propriétaire du serveur ; CelikPanel l’a donc conservé et n’a pas ajouté les réponses. Rien n’a été modifié. Le propriétaire décide sur la page Fichier de configuration du site.', // f755f774
        'mcfg.auto.failed': 'La configuration des logiciels de messagerie ne s’est pas terminée : {reason}', // 3fb29f82
        'mcfg.auto.reason.subdomain': 'Les logiciels de messagerie ne se configurent d’eux-mêmes que pour un domaine principal ; pour ce sous-domaine, utilisez les paramètres ci-dessous.', // b1a77156
        'mcfg.auto.reason.mail_not_here': 'La messagerie de ce domaine n’est pas sur ce serveur ; ce serveur ne répond donc pas aux logiciels de messagerie pour lui.', // f96477be
        'mcfg.auto.reason.name_taken': '{names} : déjà utilisé par un site web ou une adresse de ce serveur ; CelikPanel n’y répond donc pas aux logiciels de messagerie.', // f59e493a
        'mcfg.auto.reason.no_site': 'Ce domaine n’a pas de site web sur ce serveur ; les réponses pour les logiciels de messagerie se trouvent dans le fichier du serveur web du site. Ajoutez un hébergement au domaine pour les activer.', // 3e8fdc28
        'mcfg.auto.reason.mail_host_unknown': 'Le nom de messagerie du serveur n’est pas encore défini. L’administrateur le définit en installant la messagerie sous Composants.', // b28de76a
        'mcfg.auto.reason.mail_host_unknownCustomer': 'Le nom de messagerie du serveur n’est pas encore défini. Demandez à votre hébergeur.', // 5844600f
        'mcfg.auto.reason.suspended': 'Le compte d’hébergement est suspendu ; son serveur web ne répond donc rien d’autre.', // 2596f864
        'mcfg.auto.reason.unknown': 'Il n’a pas été possible de lire à l’instant si les logiciels de messagerie peuvent se configurer d’eux-mêmes.', // 9b7f84ea
        'opstep.mailAutoconfig.check': 'Vérification que la messagerie du domaine est sur ce serveur', // 492dab5e
        'opstep.mailAutoconfig.site': 'Écriture du fichier du serveur web avec les réponses', // 0d2a0fa9
        'opstep.mailAutoconfig.dns': 'Ajout des enregistrements DNS manquants', // e88e0164
        'mcfg.relay.title': 'Envoyer par un autre serveur (smarthost)', // 970c1f00
        'mcfg.relay.desc': 'Chaque message que ce serveur envoie à d’autres serveurs passe par un relais de votre choix, avec le nom d’utilisateur et le mot de passe de ce relais, par une connexion chiffrée. Postfix continue d’envoyer ainsi quand le panneau est arrêté. Cela vaut pour tout le serveur ; un relais pour un seul domaine n’est pas proposé.', // d3c44822
        'mcfg.relay.reading': 'Lecture des paramètres du relais…', // a91f7088
        'mcfg.relay.readFailed': 'Les paramètres du relais n’ont pas pu être lus.', // 8936ebc9
        'mcfg.relay.state.off': 'Les e-mails vont directement aux autres serveurs.', // 96268638
        'mcfg.relay.state.on': 'Les e-mails destinés à d’autres serveurs passent par {relay}.', // a07ddffd
        'mcfg.relay.state.unknown': 'Les paramètres de messagerie du serveur n’ont pas pu être lus à l’instant ; ce qui est enregistré est affiché ci-dessous.', // aa89d273
        'mcfg.relay.state.noPostfix': 'Postfix n’est pas installé sur ce serveur ; il n’y a donc rien à envoyer par un relais.', // 200c56d7
        'mcfg.relay.state.owner': 'Le propriétaire du serveur a défini lui-même un relais dans Postfix. CelikPanel le conserve et ne modifie rien. {detail}', // 376915d3
        'mcfg.relay.state.edited': 'Les paramètres de relais de CelikPanel ont été modifiés sur le serveur. CelikPanel les conserve et ne modifie rien. {detail}', // 474d5546
        'mcfg.relay.state.partial': 'Une modification précédente du relais s’est arrêtée en cours de route. Enregistrez à nouveau, ou désactivez le relais, pour la terminer.', // 49438062
        'mcfg.relay.state.pending': 'Le relais est enregistré, mais le serveur ne l’a pas encore pris en compte. {detail}', // 9df48908
        'mcfg.relay.state.sasl': 'Postfix ne peut pas encore se connecter à un autre serveur : ses modules d’authentification manquent. L’administrateur exécute `sudo apt install libsasl2-modules` (Debian, Ubuntu) ou `sudo pacman -S libsasl` (Arch) sur le serveur, puis enregistre à nouveau.', // 87675e55
        'mcfg.relay.state.lost': 'Le serveur n’a pas répondu au dernier enregistrement ; on ne sait pas s’il a pris la modification en compte. Relisez l’état avant d’enregistrer à nouveau.', // e42a9e4e
        'mcfg.relay.enabled': 'Envoyer les e-mails sortants par ce relais', // 22b290ff
        'mcfg.relay.host': 'Serveur relais', // a9a99973
        'mcfg.relay.port': 'Port', // 72e9a59f
        'mcfg.relay.port587': '587 (STARTTLS)', // 0cb7fa1d
        'mcfg.relay.port465': '465 (TLS)', // bfb4eb31
        'mcfg.relay.port2525': '2525 (STARTTLS)', // 85848a4c
        'mcfg.relay.port25': '25 (STARTTLS)', // 9197f0c9
        'mcfg.relay.username': 'Nom d’utilisateur', // b82e11da
        'mcfg.relay.password': 'Mot de passe', // e7cf3ef4
        'mcfg.relay.passwordKept': 'Enregistré. Laissez vide pour le garder.', // 6849f318
        'mcfg.relay.passwordNew': 'Nécessaire pour un nouveau relais ou un nouveau nom d’utilisateur. Il est conservé chiffré et n’est plus jamais affiché.', // 323d2832
        'mcfg.relay.limitsNote': 'Les limites des e-mails sortants continuent de compter : elles sont contrôlées quand une boîte mail envoie, avant que le message parte par le relais.', // d3a521dd
        'mcfg.relay.test': 'Tester la connexion', // a7d3d357
        'mcfg.relay.testing': 'Test en cours…', // 407b7a04
        'mcfg.relay.testHint': 'Essaie les valeurs saisies ci-dessus : joint le relais, établit le chiffrement, se connecte et se déconnecte. Rien n’est enregistré et aucun message n’est envoyé.', // 91b68f04
        'mcfg.relay.testOk': 'Connexion à {relay} réussie, puis déconnexion. Aucun message n’a été envoyé.', // 5ca50927
        'mcfg.relay.testVerified': 'Le certificat du relais est valide pour son nom.', // d10bad55
        'mcfg.relay.testUnverified': 'Le certificat du relais n’a pas pu être prouvé pour son nom. La connexion est tout de même chiffrée, telle que Postfix l’utilisera.', // 9e00cd2e
        'mcfg.relay.testUnsaved': 'Ces valeurs ne sont pas encore enregistrées : cliquez sur « Enregistrer » pour les utiliser.', // 32386a70
        'mcfg.relay.fail.connect': '{relay} n’a pas pu être joint. Vérifiez le nom du serveur et le port, et que ce serveur peut se connecter vers l’extérieur sur ce port.', // cc19e433
        'mcfg.relay.fail.greeting': '{relay} a été joint, mais il n’a pas répondu comme un serveur de messagerie. Vérifiez le port.', // dfa9f772
        'mcfg.relay.fail.tls': 'Aucune connexion chiffrée à {relay} n’a pu être établie. Vérifiez le port : 587 et 2525 utilisent STARTTLS, 465 utilise TLS. Postfix n’envoie à un relais que de façon chiffrée.', // 58c40a52
        'mcfg.relay.fail.auth': '{relay} a été joint par une connexion chiffrée, mais l’authentification a échoué : le nom d’utilisateur ou le mot de passe n’a pas été accepté.', // fa8b35e9
        'mcfg.relay.testDetail': 'Détail technique : {detail}', // 7b0efc11
        'mcfg.relay.testUnknown': 'Le test n’a pas répondu ; on ne sait donc pas si le relais est joignable. Rien n’a été enregistré.', // e6ae9bb8
        'mcfg.relay.missing': 'Saisissez le serveur relais et le nom d’utilisateur.', // 209f80ee
        'mcfg.relay.save': 'Enregistrer', // 1509f561
        'mcfg.relay.confirmOn': 'Tous les messages destinés à d’autres serveurs passeront par {relay}. CelikPanel écrit les lignes de relais de Postfix et un fichier d’authentification réservé à root ; Postfix les garde quand le panneau est arrêté.', // 4180f697
        'mcfg.relay.confirmOff': 'Les e-mails vont à nouveau directement aux autres serveurs. CelikPanel retire du serveur ses lignes de relais et le fichier d’authentification, et oublie le mot de passe enregistré.', // d2793f4d
        'mcfg.relay.progress': 'Enregistrement du relais', // ddb32926
        'mcfg.relay.done': 'Les e-mails passent maintenant par {relay}.', // a1316c16
        'mcfg.relay.doneOff': 'Le relais est désactivé ; les e-mails vont directement aux autres serveurs.', // 6dee0825
        'mcfg.relay.invalid': 'Vérifiez l’adresse, le port, le nom d’utilisateur et le mot de passe du relais : {detail}', // 545a5532
        'mcfg.relay.passwordRequired': 'Saisissez le mot de passe du relais : aucun n’est enregistré pour ce relais et ce nom d’utilisateur.', // 93de3a3e
        'mcfg.relay.busy': 'Une autre modification de la messagerie est en cours sur le serveur. Rien n’a été modifié ; réessayez dans un instant.', // 7ae2836e
        'mcfg.relay.failed': 'Le relais n’a pas été appliqué : {detail}', // ba10a5f3
        'opstep.mailRelay.check': 'Vérification des paramètres du relais', // f20994d0
        'opstep.mailRelay.save': 'Enregistrement des paramètres', // b8ed56d2
        'opstep.mailRelay.apply': 'Écriture des paramètres de relais de Postfix et rechargement', // 63d7c73f
        'mcfg.opts.title': 'Autres paramètres du serveur de messagerie', // ddb32f65
        'mcfg.opts.reading': 'Lecture des paramètres du serveur de messagerie…', // 164df431
        'mcfg.opts.readFailed': 'Les paramètres du serveur de messagerie n’ont pas pu être lus.', // 5b2cefc3
        'mcfg.opts.unknown': 'Les paramètres de messagerie du serveur n’ont pas pu être lus à l’instant ; ce qui est enregistré est affiché ci-dessous.', // aa89d273
        'mcfg.sub.title': 'Sous-adressage (utilisateur+tag@)', // 258f0e8e
        'mcfg.sub.desc': 'Un e-mail envoyé à info+shop@example.com est distribué dans la boîte de réception de info@example.com ; on peut ainsi donner une adresse marquée à une boutique, puis voir ou filtrer qui l’a utilisée. Rien d’autre ne change.', // 5c8fe394
        'mcfg.sub.enabled': 'Distribuer les adresses utilisateur+tag@ dans la boîte mail de l’utilisateur', // f2ef2f1d
        'mcfg.sub.on': 'Le sous-adressage est activé : utilisateur+tag@ arrive à utilisateur@.', // de8ad6ab
        'mcfg.sub.off': 'Le sous-adressage est désactivé : les e-mails envoyés à utilisateur+tag@ sont refusés comme adresse inconnue.', // 496544ba
        'mcfg.sub.owner': 'Le propriétaire du serveur a défini lui-même recipient_delimiter dans Postfix. CelikPanel le conserve et ne modifie rien. {detail}', // 4151bc47
        'mcfg.sub.ownerOn': 'Le sous-adressage est activé, défini en dehors de CelikPanel (Debian et Ubuntu l’activent par défaut) : utilisateur+tag@ arrive à utilisateur@. CelikPanel conserve cette ligne. {detail}', // 71d6c33d
        'mcfg.sub.edited': 'La ligne recipient_delimiter de CelikPanel a été modifiée sur le serveur. CelikPanel la conserve et ne modifie rien. {detail}', // b296e0da
        'mcfg.sub.dovecot': 'Dovecot ne retire pas le + des adresses ; les e-mails que Dovecot distribue à utilisateur+tag@ seraient donc renvoyés à l’expéditeur. CelikPanel ne modifie jamais le paramètre propre à Dovecot ; l’administrateur définit recipient_delimiter = + dans Dovecot, puis réactive ceci. {detail}', // 0ebe25e8
        'mcfg.sub.partial': 'Une modification précédente s’est arrêtée en cours de route. Enregistrez à nouveau pour la terminer.', // 50f0de27
        'mcfg.sub.save': 'Enregistrer', // 1509f561
        'mcfg.sub.confirmOn': 'Postfix distribue utilisateur+tag@ à utilisateur@ pour tous les domaines de ce serveur (recipient_delimiter = +).', // 036d4397
        'mcfg.sub.confirmOff': 'Les e-mails envoyés à utilisateur+tag@ sont à nouveau refusés comme adresse inconnue. CelikPanel retire sa ligne recipient_delimiter.', // ec4f7749
        'mcfg.sub.progress': 'Enregistrement du sous-adressage', // a74bddf7
        'mcfg.sub.doneOn': 'Le sous-adressage est activé.', // 42bceafe
        'mcfg.sub.doneOff': 'Le sous-adressage est désactivé.', // b5e8ba54
        'mcfg.sender.title': 'Expéditeurs autorisés et bloqués', // f9febf3d
        'mcfg.sender.desc': 'Les e-mails d’une adresse ou d’un domaine bloqué (et de ses sous-domaines) sont refusés par ce serveur pour tous les domaines. Une entrée autorisée est une exception à un blocage, par exemple une adresse d’un domaine bloqué. Les contrôles antispam restent actifs pour les expéditeurs autorisés. Cette liste vaut pour tout le serveur ; une liste pour un seul domaine n’est pas proposée.', // 3fefcec6
        'mcfg.sender.value': 'Adresse ou domaine', // 73e51415
        'mcfg.sender.action': 'Ce qui se passe', // 70fbb54b
        'mcfg.sender.block': 'Bloquer', // 211d0bb8
        'mcfg.sender.allow': 'Autoriser (exception)', // adb36997
        'mcfg.sender.add': 'Ajouter', // 9fd728c6
        'mcfg.sender.remove': 'Retirer {value}', // 4bd5a2cd
        'mcfg.sender.empty': 'Aucun expéditeur n’est autorisé ni bloqué.', // 247d6a38
        'mcfg.sender.blocked': 'Bloqué', // 18f2a094
        'mcfg.sender.allowed': 'Autorisé', // 1bb201d1
        'mcfg.sender.on': 'La liste est en vigueur sur le serveur.', // 13f14edd
        'mcfg.sender.notApplied': 'La liste est enregistrée, mais le serveur ne l’a pas prise en compte : {detail}', // 39a7bd5d
        'mcfg.sender.edited': 'La table des expéditeurs de CelikPanel a été modifiée sur le serveur. CelikPanel la conserve et ne modifie rien. {detail}', // 73c78eb0
        'mcfg.sender.owner': 'Les contrôles des expéditeurs de Postfix sont écrits sous une forme que CelikPanel ne peut pas modifier sans risque. CelikPanel les conserve et ne modifie rien. {detail}', // 6a07d069
        'mcfg.sender.confirmAdd': '{value} est ajouté à la liste ({action}). La liste entière est écrite dans Postfix.', // a02d024e
        'mcfg.sender.confirmRemove': '{value} est retiré de la liste. Quand la liste est vide, CelikPanel retire sa table et sa ligne dans Postfix.', // 82d4e7c1
        'mcfg.sender.progress': 'Enregistrement de la liste des expéditeurs', // 6bc39672
        'mcfg.sender.done': 'La liste des expéditeurs est en vigueur.', // 081e1f2c
        'mcfg.sender.invalid': 'Vérifiez l’entrée : {detail}', // f883fbe6
        'mcfg.sender.exists': 'Cet expéditeur est déjà dans la liste. Rien n’a été modifié.', // 51ed8f04
        'mcfg.sender.full': 'La liste est pleine. Retirez d’abord des entrées.', // da27397d
        'mcfg.settings.lost': 'Le serveur n’a pas répondu ; on ne sait pas s’il a pris la modification en compte. Relisez l’état avant d’enregistrer à nouveau.', // 8259213c
        'mcfg.settings.busy': 'Une autre modification de la messagerie est en cours sur le serveur. Rien n’a été modifié ; réessayez dans un instant.', // 7ae2836e
        'mcfg.settings.failed': 'Le serveur n’a pas pris la modification en compte : {detail}', // dfb0e30f
        'opstep.mailSubaddressing.check': 'Vérification du paramètre', // 4038f37f
        'opstep.mailSubaddressing.save': 'Enregistrement du paramètre', // 0f8b6ab8
        'opstep.mailSubaddressing.apply': 'Écriture du paramètre de Postfix et rechargement', // 9eb1f279
        'opstep.mailSender.check': 'Vérification de l’entrée', // 804042a1
        'opstep.mailSender.save': 'Enregistrement de la liste', // 615a8ade
        'opstep.mailSender.apply': 'Écriture de la table des expéditeurs de Postfix et rechargement', // 9099a430
        'msearch.title': 'Rechercher dans les messages', // 2ca229ff
        'msearch.desc': 'Le serveur de messagerie tient un index du texte de chaque message ; une recherche dans une grande boîte mail répond donc aussitôt dans tous les logiciels de messagerie et dans le webmail. L’index occupe généralement environ un cinquième de la taille du texte des e-mails sur le disque ; des e-mails faits de mots aléatoires peuvent occuper plusieurs fois leur propre taille. Il n’est pas compté dans la limite de taille d’une boîte mail, et les pièces jointes ne sont pas lues. Si le disque qui conserve les e-mails est presque plein (2 Go restants), CelikPanel désactive la recherche et garde les fichiers d’index.', // 6c6b4842
        'msearch.reading': 'Lecture des paramètres de recherche…', // 091b0082
        'msearch.readFailed': 'Les paramètres de recherche n’ont pas pu être lus.', // 6232c40f
        'msearch.turnOn': 'Activer', // 5a1f096a
        'msearch.turnOff': 'Désactiver', // 06f0e210
        'msearch.stop': 'Arrêter', // cae7d57b
        'msearch.continue': 'Continuer', // 31fbef16
        'msearch.confirmOn': 'CelikPanel écrit d’abord les paramètres de recherche du serveur de messagerie sous leur forme désactivée, puis installe le paquet de l’index s’il manque. Son installation peut redémarrer le serveur de messagerie : les logiciels de messagerie sont déconnectés un instant et se reconnectent d’eux-mêmes. Les e-mails des boîtes mail sont ensuite indexés en arrière-plan, une boîte mail à la fois, avec la priorité la plus basse ; entre-temps, les recherches fonctionnent comme avant, et la recherche dans les messages s’active d’elle-même une fois toutes les boîtes mail traitées. Ce qui change pour les recherches : les mots entiers et leurs débuts sont trouvés, ainsi que d’autres formes d’un mot (paiement trouve aussi paiements) ; un morceau pris au milieu d’un mot, comme une partie d’un numéro de commande, n’est plus trouvé.', // 9d7741ba
        'msearch.confirmOff': 'Les recherches liront à nouveau les messages eux-mêmes, ce qui est lent dans les grandes boîtes mail, et un morceau pris au milieu d’un mot est à nouveau trouvé. Les fichiers d’index de toutes les boîtes mail sont supprimés ; aucun message n’est touché. Le paquet reste installé.', // c8aaee73
        'msearch.progressOn': 'Activation de la recherche dans les messages', // 9841c1f8
        'msearch.progressOff': 'Désactivation de la recherche dans les messages', // 3e5381fe
        'msearch.doneOn': 'Les boîtes mail sont en cours de préparation en arrière-plan. Les recherches fonctionnent comme avant jusqu’à ce que tout soit prêt, puis la recherche dans les messages s’active d’elle-même ; cette page montre l’avancement.', // 1c43acb1
        'msearch.doneOff': 'La recherche dans les messages est désactivée. Les fichiers d’index sont en cours de suppression en arrière-plan.', // e6c0e1e4
        'msearch.state.unknown': 'Les paramètres de recherche du serveur n’ont pas pu être lus à l’instant. Ce que CelikPanel a enregistré est affiché ; la page les relit d’elle-même. Il n’y a rien à faire.', // 1a24faa7
        'msearch.state.off': 'La recherche dans les messages est désactivée : les recherches lisent les messages eux-mêmes, ce qui est lent dans les grandes boîtes mail. En tant qu’administrateur, vous pouvez cliquer sur « Activer » : les boîtes mail sont d’abord préparées, puis la recherche s’active d’elle-même.', // 017c0baf
        'msearch.state.on': 'La recherche dans les messages est activée. Les e-mails distribués par le serveur de messagerie sont indexés à leur première recherche ; chaque boîte mail est réexaminée une fois par jour et après chaque copie d’e-mails. Une recherche qui doit attendre plus de deux minutes l’index d’une boîte mail (par exemple juste après une grande copie) échoue dans le logiciel de messagerie pendant que l’indexation continue : il n’y a rien à faire, réessayez un peu plus tard.', // 9da322bc
        'msearch.state.preparing': 'Préparation en cours : {done} / {total} boîtes mail. Les recherches fonctionnent comme avant (elles lisent les messages) jusqu’à ce que tout soit prêt ; la recherche dans les messages s’active d’elle-même une fois toutes les boîtes mail traitées. Il n’y a rien à faire.', // 7911a385
        'msearch.state.preparingNow': 'Préparation en cours : {done} / {total} boîtes mail ; en ce moment : {current}. Les recherches fonctionnent comme avant (elles lisent les messages) jusqu’à ce que tout soit prêt ; la recherche dans les messages s’active d’elle-même une fois toutes les boîtes mail traitées. Il n’y a rien à faire.', // 8fdd264f
        'msearch.state.looking': 'La recherche dans les messages est activée. Les nouveaux e-mails sont en cours d’indexation : {done} / {total} boîtes mail examinées. Il n’y a rien à faire.', // 07859503
        'msearch.state.stopped': 'La préparation attend, car « Arrêter » a été utilisé : {done} / {total} boîtes mail sont terminées et le restent. Les recherches fonctionnent comme avant. En tant qu’administrateur, cliquez sur « Continuer » pour poursuivre à partir de là.', // e02eb18f
        'msearch.state.stoppedOn': 'La recherche dans les messages est activée ; l’indexation des nouveaux e-mails attend, car « Arrêter » a été utilisé ({done} / {total} boîtes mail examinées). Les nouveaux e-mails restent indexés à leur première recherche. En tant qu’administrateur, cliquez sur « Continuer » pour poursuivre.', // 248d3094
        'msearch.state.disk': 'Le disque qui conserve les e-mails est presque plein ({free} Go libres ; l’index a besoin d’au moins 2 Go libres) ; la recherche dans les messages a donc été désactivée et l’indexation arrêtée ; les fichiers d’index sont conservés. La messagerie elle-même n’est pas touchée : les messages arrivent et se lisent comme avant, et les recherches lisent les messages. En tant qu’administrateur, libérez de l’espace sur ce disque, puis cliquez sur « Continuer » ; la recherche ne se réactive pas d’elle-même.', // a977277e
        'msearch.state.notManaged': 'L’indexation attend, car les paramètres de recherche du serveur de messagerie ne sont plus ceux de CelikPanel (ils ont été modifiés ou retirés sur le serveur). La messagerie fonctionne comme avant. En tant qu’administrateur, cliquez sur « Désactiver », puis sur « Activer », pour que CelikPanel les écrive à nouveau.', // a287307e
        'msearch.state.notSwitched': 'Toutes les boîtes mail ont été préparées, mais la recherche n’a pas pu être activée : {detail} Les paramètres restent désactivés et la messagerie fonctionne comme avant. L’administrateur du serveur lit le journal du serveur de messagerie ; cliquez ensuite sur « Continuer » pour réessayer.', // c06f3036
        'msearch.state.held': 'L’indexation attend : {done} / {total} boîtes mail sont terminées. {detail} La messagerie fonctionne comme avant. En tant qu’administrateur, cliquez sur « Continuer » pour poursuivre.', // c84420de
        'msearch.state.wishOn': 'La recherche est activée dans CelikPanel, mais les paramètres du serveur de messagerie n’indiquent pas qu’elle l’est. {detail} La messagerie fonctionne comme avant. En tant qu’administrateur, cliquez sur « Désactiver », puis sur « Activer », pour que CelikPanel les écrive à nouveau.', // 5d4b6a5c
        'msearch.state.outside': 'Le serveur de messagerie recherche déjà à partir d’un index, avec des paramètres que CelikPanel n’a pas écrits. {detail} La messagerie fonctionne. Si vous voulez les limites de CelikPanel, cliquez sur « Activer » : CelikPanel écrit ses paramètres après ceux-là et prépare d’abord les boîtes mail.', // 0b41eed6
        'msearch.state.removing': 'La recherche dans les messages est désactivée. Les fichiers d’index sont en cours de suppression : {done} / {total} boîtes mail. Aucun message n’est touché. Il n’y a rien à faire.', // 48aedc8f
        'msearch.state.removeHeld': 'La suppression des fichiers d’index attend : {done} / {total} boîtes mail sont terminées. En tant qu’administrateur, cliquez sur « Continuer » pour poursuivre.', // 182e3c0a
        'msearch.state.failed': '{failed} {failed|one=boîte mail n’a pas pu être indexée|other=boîtes mail n’ont pas pu être indexées} lors de ce passage : {detail} Les autres boîtes mail ne sont pas touchées. Tant que la recherche n’est pas activée, les recherches dans ces boîtes mail lisent les messages comme avant ; une fois qu’elle l’est, une recherche dans l’une d’elles peut échouer pour son propre utilisateur pendant que le serveur de messagerie l’indexe ; réessayer un peu plus tard fonctionne. Le prochain examen quotidien les réessaie ; si le nombre ne baisse pas, l’administrateur du serveur lit le journal du serveur de messagerie.', // 429bb074
        'msearch.state.askedAgain': 'Le serveur n’a pas répondu au sujet de la boîte mail en cours d’indexation ; il est interrogé à nouveau dans une minute. Il n’y a rien à faire.', // 013463f0
        'msearch.hold.unchanged': 'Rien n’a changé : l’état avait déjà changé entre-temps. La page montre l’état actuel.', // 6efefe7b
        'msearch.hold.stopUnknown': 'Le passage attend, mais le serveur n’a pas répondu à la demande d’arrêt ; CelikPanel la renvoie d’ici une minute. Il n’y a rien à faire.', // ff2a3deb
        'msearch.code.noMailStore': 'Ce serveur ne contient aucune boîte mail gérée par CelikPanel ; il n’y a donc rien à indexer. En tant qu’administrateur, installez d’abord le serveur de messagerie sous Composants.', // c0c4337b
        'msearch.code.oldMailStore': 'Le serveur de messagerie de ce serveur ({store}) ne peut pas tenir cet index ; Dovecot 2.4 le peut. Les recherches lisent les messages, ce qui est lent dans les grandes boîtes mail ; la messagerie fonctionne. Il n’y a rien à faire ; l’index devient possible sur un système avec Dovecot 2.4.', // 937aef10
        'msearch.code.noPackage': 'Les sources de paquets de ce système ne proposent aucun paquet pour l’index de recherche ; rien n’a donc été modifié et la messagerie fonctionne comme avant. Sur Ubuntu, le paquet se trouve dans la partie « universe » des sources : l’administrateur du serveur active cette partie (sudo add-apt-repository universe) ; cliquez ensuite à nouveau sur « Activer ».', // 3b3dbae3
        'msearch.code.updateFirst': 'Le paquet de l’index de recherche est proposé dans une autre version que celle du serveur de messagerie, et son installation changerait aussi le serveur de messagerie ; rien n’a donc été modifié. En tant qu’administrateur, installez d’abord les mises à jour en attente du serveur (Mises à jour du système), puis cliquez à nouveau sur « Activer ».', // d2eb2548
        'msearch.code.edited': 'Le fichier des paramètres de recherche a été modifié sur le serveur ; CelikPanel le conserve donc et ne modifie rien. {detail}', // 57ca3bd9
        'msearch.code.busy': 'Une autre modification de la messagerie est en cours sur le serveur ; rien n’a donc été modifié. En tant qu’administrateur, cliquez à nouveau sur le bouton dans un instant.', // 56feda07
        'msearch.code.installFailed': 'Le paquet de l’index de recherche n’a pas pu être installé ; rien d’autre n’a donc été modifié et la messagerie fonctionne comme avant. En tant qu’administrateur, cliquez sur « Activer » pour réessayer ; si cela échoue encore, consultez le gestionnaire de paquets sur la page Mises à jour du système. Détail : {detail}', // 88e974c5
        'msearch.code.refused': 'Le serveur de messagerie a refusé les paramètres de recherche ; l’ancien fichier a donc été remis en place et la messagerie fonctionne comme avant. L’administrateur du serveur vérifie la version du serveur de messagerie (une version plus récente peut ne pas connaître un paramètre) et son journal ; cliquez ensuite à nouveau sur le bouton. Détail : {detail}', // 7fdc83d4
        'msearch.code.reload': 'Les paramètres de recherche ont été écrits et vérifiés, mais le serveur de messagerie ne les a pas encore pris en compte. L’administrateur du serveur le recharge et lit son journal ; la page montre ensuite le résultat d’elle-même. Détail : {detail}', // 9c72ca25
        'msearch.code.storeStopped': 'Le paquet de l’index de recherche a été installé, mais le serveur de messagerie n’est pas en cours d’exécution ; les e-mails ne sont pas distribués dans les boîtes mail tant qu’il ne l’est pas. L’administrateur du serveur le démarre et lit son journal ; cliquez ensuite à nouveau sur « Activer ». Détail : {detail}', // f863b3a2
        'msearch.code.storeCheckFailed': 'Le paquet de l’index de recherche a été installé, mais le contrôle que le serveur de messagerie fait de ses propres paramètres échoue maintenant ; le serveur de messagerie n’est donc peut-être pas en cours d’exécution ; les e-mails ne sont pas distribués dans les boîtes mail tant qu’il ne l’est pas. L’administrateur du serveur lance le contrôle de configuration du serveur de messagerie (sudo doveconf -n), corrige ce qu’il indique et démarre le serveur de messagerie (sudo systemctl start dovecot) ; cliquez ensuite à nouveau sur « Activer ». Détail : {detail}', // 9dbc1bef
        'msearch.code.diskLow': 'Le disque qui conserve les e-mails est presque plein ({free} Go libres ; l’index a besoin d’au moins 2 Go libres) ; rien n’a donc été modifié. La messagerie elle-même n’est pas touchée. En tant qu’administrateur, libérez de l’espace sur ce disque, puis cliquez à nouveau sur le bouton.', // bfac52df
        'msearch.code.notManaged': 'Les paramètres de recherche du serveur de messagerie ne sont plus ceux de CelikPanel ; aucune boîte mail n’est donc indexée. La messagerie fonctionne comme avant. En tant qu’administrateur, cliquez sur « Désactiver », puis sur « Activer », pour que CelikPanel les écrive à nouveau.', // b72b5978
        'msearch.code.lost': 'Le serveur n’a pas répondu ; on ne sait pas s’il a pris la modification en compte. La page relit l’état d’elle-même ; en tant qu’administrateur, consultez-le avant de cliquer à nouveau.', // c1fa40d8
        'msearch.code.unreadable': 'Les paramètres de recherche du serveur n’ont pas pu être lus ; rien n’a donc été modifié. En tant qu’administrateur, réessayez dans un instant.', // 2ea04d4e
        'msearch.code.failed': 'Le serveur n’a pas pris la modification en compte ; la messagerie fonctionne donc comme avant. En tant qu’administrateur, cliquez à nouveau sur le bouton ; si cela échoue encore, l’administrateur du serveur lit le journal du serveur de messagerie. Détail : {detail}', // 44aa8729
        'opstep.mailSearchOn.check': 'Vérification du serveur de messagerie et de l’espace disque libre', // 9430e3cd
        'opstep.mailSearchOn.settings': 'Écriture des paramètres de recherche du serveur de messagerie sous leur forme désactivée', // 53830f49
        'opstep.mailSearchOn.package': 'Installation du paquet de l’index de recherche s’il manque (le serveur de messagerie peut redémarrer un instant)', // ff98f7ef
        'opstep.mailSearchOn.mailboxes': 'Lancement de la préparation des boîtes mail en arrière-plan', // a77c4b0f
        'opstep.mailSearchOff.check': 'Vérification du serveur de messagerie', // ca0921c8
        'opstep.mailSearchOff.stop': 'Arrêt de l’indexation de la boîte mail en cours', // 7334699a
        'opstep.mailSearchOff.settings': 'Écriture des paramètres de recherche du serveur de messagerie et rechargement', // a3d0c0bf
        'opstep.mailSearchOff.mailboxes': 'Lancement de la suppression des fichiers d’index en arrière-plan', // 9df4e7fd
    },
    mailCopy: {
        'mcopy.open': 'Copier des e-mails depuis un autre serveur…', // 083540df
        'mcopy.openHint': 'Il n’est pas nécessaire de créer d’abord les boîtes mail : l’outil de copie crée celles qui ne sont pas ici.', // 37b58bee
        'mcopy.title': 'Copier des e-mails depuis un autre serveur', // fac8cbdd
        'mcopy.intro': 'Les messages des boîtes mail de votre ancien hébergeur sont copiés ici dans les boîtes mail des mêmes adresses. Copiez une fois avant de faire pointer le DNS du domaine vers ce serveur, puis à nouveau quelques jours après.', // e4f60baf
        'mcopy.step.server': 'L’ancien serveur', // 3d01d03f
        'mcopy.step.mailboxes': 'Les boîtes mail', // 138bb23b
        'mcopy.host': 'Nom du serveur de messagerie de l’ancien hébergeur', // 8126fd18
        'mcopy.hostHint': 'Tel que l’ancien hébergeur l’indique dans ses paramètres de messagerie et son certificat, par exemple imap.example.com. Le port 993 (IMAP sur TLS) est utilisé.', // 9cae1bd5
        'mcopy.next': 'Suivant', // 1ff57a29
        'mcopy.back': 'Retour', // 76900f1b
        'mcopy.close': 'Fermer', // 7d9eb7ac
        'mcopy.address': 'Adresse', // 56ef8f20
        'mcopy.oldPassword': 'Mot de passe sur l’ancien serveur', // 7720022d
        'mcopy.otherUser': 'Autre nom d’utilisateur', // 9c613cdb
        'mcopy.oldUser': 'Nom d’utilisateur sur l’ancien serveur', // 40e7cbc9
        'mcopy.addMailbox': 'Ajouter une boîte mail', // a63ff67d
        'mcopy.newLocal': 'Nouvelle adresse', // b71b5df4
        'mcopy.remove': 'Retirer cette ligne', // 2f671c84
        'mcopy.paste': 'Coller des lignes', // 25313c8c
        'mcopy.pasteHint': 'Une boîte mail par ligne : l’adresse, une espace, le mot de passe sur l’ancien serveur. Le texte collé n’est pas conservé.', // 77f770db
        'mcopy.pasteApply': 'Remplir', // cd8a65c3
        'mcopy.pasteDone': '{n} {n|one=ligne remplie|other=lignes remplies}.', // 0062b439
        'mcopy.pasteSkipped': '{n} {n|one=ligne ignorée : elle ne contient|other=lignes ignorées : elles ne contiennent} pas une adresse de {domain} avec un mot de passe.', // 373e70b4
        'mcopy.newPassword': 'Nouveau mot de passe de la boîte mail ici', // 173a2c35
        'mcopy.newPasswordWhy': 'L’ancien mot de passe ne respecte pas la règle de ce serveur ; la nouvelle boîte mail reçoit donc celui-ci. L’ancien ne sert qu’à lire l’ancien serveur.', // aa1da364
        'mcopy.check': 'Vérifier', // 9d60841e
        'mcopy.checking': 'Vérification…', // ec963ffc
        'mcopy.checkFirst': 'Vérifiez d’abord les boîtes mail : seules celles qui passent la vérification et dont le contenu tient ici sont copiées.', // ca8dacb1
        'mcopy.result.ok': 'Connexion réussie. Sur l’ancien serveur : {folders} {folders|one=dossier|other=dossiers}, {messages} {messages|one=message|other=messages}, {size}.', // 95858d5b
        'mcopy.result.fits': 'Tient dans cette boîte mail ({free} de place).', // 6fdb62a5
        'mcopy.result.fitsNew': 'Tient dans la nouvelle boîte mail ({limit}).', // 8d2308b5
        'mcopy.result.fitsNewNoLimit': 'Tient dans la nouvelle boîte mail (sans limite ; il y a {free} de place sur le disque du serveur).', // c6274279
        'mcopy.result.diskSmall': 'Ne tient pas sur le disque du serveur : {need} à copier, le disque peut recevoir {room} (un disque plein arrête la messagerie de tous les domaines ; 2 Go restent donc toujours libres). L’administrateur du serveur libère de l’espace sur le disque, ou les e-mails de moins de boîtes mail sont copiés ; ensuite, vérifiez à nouveau.', // bccc89b9
        'mcopy.diskSum': 'Ensemble, les boîtes mail ne tiennent pas sur le disque du serveur : {need} à copier au total, le disque peut recevoir {room}. L’administrateur du serveur libère de l’espace sur le disque, ou copiez moins de boîtes mail (effacez l’ancien mot de passe de certaines lignes).', // 7aa6b24a
        'mcopy.result.twice': 'Cette boîte mail contient déjà des e-mails. Ceux qui y sont arrivés autrement (sans être copiés par cet outil) ne sont pas reconnus et peuvent apparaître deux fois.', // 464eb746
        'mcopy.result.again': 'Déjà copiée : la copier à nouveau supprime aussi ici les messages supprimés sur l’ancien serveur depuis la dernière copie. Vous le confirmez avant le début.', // 5a7fdda8
        'mcopy.result.tooSmall': 'Ne tient pas : {need} à copier, {free} de place (un peu de place reste libre pour que les nouveaux e-mails soient encore acceptés). Augmentez la taille de cette boîte mail, puis vérifiez à nouveau.', // 1e81b280
        'mcopy.result.tooSmallNew': 'Ne tient pas : {need} à copier dans une boîte mail de {limit}. Choisissez une taille plus grande, puis vérifiez à nouveau.', // 14e7c00c
        'mcopy.size': 'Taille maximale ici', // 498a4b67
        'mcopy.willCreate': 'Ces boîtes mail sont d’abord créées ici, avec la taille affichée : {list}.', // 3ebb15ec
        'mcopy.promise.title': 'Avant de commencer', // 74e492d5
        'mcopy.promise.old': 'Rien n’est supprimé ni modifié sur l’ancien serveur : il est seulement lu. Les messages n’y sont même pas marqués comme lus.', // 72de0c53
        'mcopy.promise.here': 'La première copie d’une boîte mail ne supprime rien ici. Les e-mails qui s’y trouvent déjà restent.', // ef7f44fa
        'mcopy.promise.again': 'Une deuxième copie ne prend que ce qui est nouveau sur l’ancien serveur. Les e-mails déjà copiés par cet outil ne sont pas copiés à nouveau.', // dd2479f4
        'mcopy.promise.update': 'Copier à nouveau une boîte mail la met aussi en accord avec l’ancienne : les messages supprimés sur l’ancien serveur depuis la dernière copie sont supprimés ici aussi. Les e-mails arrivés directement ici et ce que vous avez fait ici (lire, classer, supprimer) sont laissés tels quels.', // bc06a548
        'mcopy.promise.deleted': 'Un message que vous supprimez ici entre deux copies reste normalement supprimé. Il peut revenir si un dossier entier a été vidé ici.', // f40cf483
        'mcopy.promise.password': 'Les mots de passe ne servent qu’à cette copie et ne sont pas enregistrés.', // 243e65c4
        'mcopy.confirm.title': 'Copier à nouveau ?', // c1f9c52d
        'mcopy.confirm.list': 'Ces boîtes mail ont déjà été copiées : {list}.', // 96537d20
        'mcopy.confirm.lost': 'Les messages supprimés sur l’ancien serveur depuis la dernière copie sont supprimés ici aussi.', // 6ebf7d97
        'mcopy.confirm.kept': 'Les e-mails arrivés directement ici et ce que vous avez fait ici (lire, classer, supprimer) sont laissés tels quels. Rien n’est modifié sur l’ancien serveur.', // 7750fac8
        'mcopy.confirm.warn': 'Tant que la dernière copie n’est pas terminée, ne videz pas l’ancienne boîte mail au motif qu’elle est copiée : une nouvelle copie supprimerait ces messages ici aussi.', // 324ecd2d
        'mcopy.confirm.yes': 'J’ai compris, copier à nouveau', // b8d52376
        'mcopy.confirm.no': 'Annuler', // 19766ed6
        'mcopy.start': 'Lancer la copie', // bf4be7a1
        'mcopy.starting': 'Démarrage…', // bbe5fc3b
        'mcopy.creating': 'Création de {address}…', // 3969adfa
        'mcopy.createFailed': '{address} n’a pas pu être créée ici ; ses e-mails ne sont donc pas copiés. {reason}', // 8472c8fe
        'mcopy.startFailed': 'La copie n’a pas pu être lancée. Rien n’a été modifié.', // db9016db
        'mcopy.started': 'La copie a commencé. Vous pouvez fermer cette fenêtre ou le navigateur : elle continue, et cette page montre son avancement.', // 4218361c
        'mcopy.line.title': 'E-mails copiés depuis {host}', // b4510b97
        'mcopy.line.running': 'Copie des e-mails depuis {host}', // dba6db2d
        'mcopy.stop': 'Arrêter', // cae7d57b
        'mcopy.stopping': 'Arrêt en cours…', // bbe85741
        'mcopy.stopNothing': 'Rien n’était en attente ni en cours de copie ; rien n’a donc été arrêté.', // 9a85cbe8
        'mcopy.again': 'Copier à nouveau', // cff9eb84
        'mcopy.state.waiting': 'Attend son tour (deux boîtes mail sont copiées à la fois).', // 76afd4ea
        'mcopy.state.copying': 'Copie en cours : dossier {folder} sur {folders}, {messages} messages sur {total} jusqu’ici.', // 3eac8e16
        'mcopy.state.copyingStart': 'Copie en cours : lecture de l’ancien serveur…', // a709adfe
        'mcopy.state.copyingRead': 'Copie en cours : dossier {folder} sur {folders}, {messages} messages sur {total} jusqu’ici, {read} lus sur l’ancien serveur.', // 8456cd67
        'mcopy.state.headers': 'Les en-têtes des messages sont d’abord lus : pour une grande boîte mail, cela prend longtemps, et le compteur de messages démarre ensuite. Vous n’avez rien à faire.', // 32c7efc2
        'mcopy.state.done': 'Copiée depuis {host} le {day} : tous les messages que l’ancienne boîte mail contenait au début de la copie ({n}) sont ici, sauf ceux supprimés ici après une copie précédente. Copiez à nouveau plus tard pour les e-mails arrivés là-bas depuis.', // 4713a520
        'mcopy.state.doneNothing': 'Copiée depuis {host} le {day} : l’ancienne boîte mail ne contient aucun message.', // b197b879
        'mcopy.kind.verified_failure': 'Échec', // 031a8f0f
        'mcopy.kind.prerequisite': 'Quelque chose est nécessaire d’abord', // c5e73208
        'mcopy.kind.unknown': 'Résultat inconnu', // bbedb0a3
        'mcopy.kind.stopped': 'Arrêtée', // 1a4f630a
        'mcopy.who.you': 'Qui doit agir : vous.', // 5a6b6bc5
        'mcopy.who.oldProvider': 'Qui doit agir : vous, avec votre ancien hébergeur.', // 40014f97
        'mcopy.who.admin': 'Qui doit agir : l’administrateur du serveur.', // 95996320
        'mcopy.code.HOST_INVALID': 'Ce n’est pas un nom de serveur. Saisissez le nom du serveur de messagerie de l’ancien hébergeur, par exemple imap.example.com.', // ba09d45b
        'mcopy.code.NAME_NOT_FOUND': 'Le nom {host} n’existe pas dans le DNS. Vérifiez son orthographe dans les paramètres de messagerie de votre ancien hébergeur, puis vérifiez à nouveau.', // c9c52066
        'mcopy.code.ADDRESS_NOT_ALLOWED': '{host} pointe vers une adresse privée ou vers ce serveur ; aucune connexion n’y est donc établie. Utilisez le nom public du serveur de messagerie de l’ancien hébergeur.', // 0d77e9ab
        'mcopy.code.PORT_CLOSED': 'Rien ne répond sur le port 993 de {host}. Vérifiez le nom ; s’il est correct, demandez à l’ancien hébergeur si IMAP sur TLS (993) est ouvert.', // cbb933ed
        'mcopy.code.CERTIFICATE_MISMATCH': 'Le certificat de {host} est établi pour d’autres noms : {names}. Saisissez plutôt l’un de ces noms, puis vérifiez à nouveau.', // 8b7891ec
        'mcopy.code.CERTIFICATE_EXPIRED': 'Le certificat de {host} a expiré. L’ancien hébergeur le renouvelle ; d’ici là, les e-mails ne peuvent pas être lus en toute sécurité.', // e135043e
        'mcopy.code.CERTIFICATE_NOT_TRUSTED': 'Le certificat de {host} est auto-signé ou n’émane pas d’un émetteur de confiance ; la connexion n’a donc pas pu être vérifiée. Demandez à l’ancien hébergeur un nom de serveur avec un certificat valide.', // de9689de
        'mcopy.code.TLS_FAILED': 'Le port 993 de {host} n’utilise pas TLS. Demandez à l’ancien hébergeur le nom de son serveur IMAP sur TLS.', // c5e3b2d9
        'mcopy.code.NOT_IMAP': 'Le serveur {host} n’a pas répondu comme un serveur de messagerie (IMAP). Vérifiez le nom.', // 4715488c
        'mcopy.code.SIGN_IN_REFUSED': 'L’ancien serveur a refusé ce nom d’utilisateur ou ce mot de passe. Saisissez à nouveau le mot de passe (ou le nom d’utilisateur qu’emploie l’ancien hébergeur, sous « Autre nom d’utilisateur »), puis vérifiez à nouveau.', // 35b5402c
        'mcopy.code.SIGN_IN_UNAVAILABLE': 'L’ancien serveur n’a pas pu vérifier la connexion à l’instant. Vérifiez à nouveau dans quelques minutes.', // b11906b1
        'mcopy.code.MAILBOX_TOO_SMALL': 'Cette boîte mail est presque pleine ; la copie s’est donc arrêtée avant sa limite de taille : une fois pleine, elle refuserait les nouveaux e-mails. Les e-mails copiés jusque-là restent. Augmentez sa taille, puis copiez à nouveau.', // 16ad134e
        'mcopy.code.MAIL_STORE_UNSUPPORTED': 'Le stockage des e-mails de ce serveur ne peut pas recevoir une copie depuis un autre serveur. L’administrateur du serveur en lit la raison dans le journal de l’agent.', // 409cbb95
        'mcopy.code.MAILBOX_UNKNOWN': 'La boîte mail n’est pas dans le stockage des e-mails de ce serveur. L’administrateur du serveur vérifie la liste des boîtes mail.', // 7f7a0125
        'mcopy.code.FOLDER_LAYOUT_UNSUPPORTED': 'Un dossier de l’ancien serveur porte un nom que cette copie ne peut pas garder. Cliquez sur « Copier à nouveau », puis sur « Vérifier » : la vérification nomme le dossier.', // f8301d87
        'mcopy.code.FOLDER_LAYOUT_UNSUPPORTED.folder': 'Le dossier « {folder} » de l’ancien serveur porte un nom que cette copie ne peut pas garder (un caractère de contrôle, ou un « . » alors que ce serveur sépare les dossiers par « / »). Renommez-le sur l’ancien serveur, puis vérifiez à nouveau.', // fa3eb0f7
        'mcopy.code.ALREADY_COPYING': 'Cette boîte mail est déjà en cours de copie. Attendez la fin de cette copie.', // 88d15549
        'mcopy.code.INTERRUPTED': 'La copie a été interrompue : ce serveur ou son agent a redémarré, ou n’a pas pu être joint pendant un moment. Les e-mails copiés jusque-là restent. Copiez à nouveau ; les e-mails déjà copiés par cet outil ne le sont pas une seconde fois.', // 68dcb449
        'mcopy.code.TIME_LIMIT': 'La copie a duré six heures et a été interrompue. Les e-mails copiés jusque-là restent. Copiez à nouveau ; les e-mails déjà copiés par cet outil ne le sont pas une seconde fois.', // f19f4e94
        'mcopy.code.OLD_SERVER_LOST': 'L’ancien serveur a fermé la connexion. Les e-mails copiés jusque-là restent. Copiez à nouveau ; les e-mails déjà copiés par cet outil ne le sont pas une seconde fois.', // cfe7f309
        'mcopy.code.COMMAND_REFUSED': 'La copie s’est arrêtée, car une commande aurait modifié l’ancien serveur ; elle n’a pas été envoyée. Rien n’y a été modifié. Relancez la copie ; si cela se reproduit, l’administrateur du serveur le signale.', // 3c5539dc
        'mcopy.code.COPY_FAILED': 'La copie s’est terminée par une erreur. Les e-mails copiés jusque-là restent. Copiez à nouveau ; les e-mails déjà copiés par cet outil ne le sont pas une seconde fois. Si cela se reproduit, l’administrateur du serveur en lit la raison dans le journal de l’agent.', // 5c35d526
        'mcopy.code.STOPPED_BY_PERSON': 'Vous l’avez arrêtée. Les e-mails copiés jusque-là restent. Copiez à nouveau pour copier le reste.', // e864994d
        'mcopy.code.AGENT_UNREACHABLE': 'L’agent du serveur n’a pas pu être interrogé. Vérifiez à nouveau dans une minute.', // a8932619
        'mcopy.code.MAILBOX_SIZE_UNREADABLE': 'La taille de cette boîte mail ou sa limite de taille n’a pas pu être lue ici ; la copie n’a donc pas commencé ou s’est arrêtée (sans cette information, la boîte mail pourrait se remplir). Les e-mails copiés jusque-là restent. L’administrateur du serveur vérifie le serveur de messagerie ; copiez ensuite à nouveau.', // 14a4d9d9
        'mcopy.code.DISK_NEARLY_FULL': 'Le disque de ce serveur ne peut pas recevoir cette copie, ou est presque plein : la copie laisse toujours 2 Go libres pour que la messagerie continue de fonctionner pour tous les domaines. Les e-mails copiés jusque-là restent. L’administrateur du serveur libère de l’espace sur le disque, ou copiez moins de boîtes mail ; ensuite, copiez à nouveau.', // a9d39491
        'mcopy.code.SERVER_BUSY': 'Ce serveur vérifie de nombreuses boîtes mail en ce moment. Vérifiez à nouveau dans une minute.', // 1c2521ca
        'mcopy.code.OLD_CHANGED_DURING_COPY': 'Des e-mails sont arrivés sur l’ancien serveur pendant la copie et ne sont peut-être pas encore ici : copiez à nouveau plus tard pour les copier aussi.', // b0b922e6
        'mcopy.code.COPY_AGAIN_NOT_CONFIRMED': 'Cette boîte mail a déjà été copiée, et une nouvelle copie (qui supprime aussi ici ce qui a été supprimé depuis sur l’ancien serveur) n’a pas été confirmée ; elle n’a donc pas commencé. Cliquez sur « Copier à nouveau », vérifiez, lancez la copie et confirmez.', // 6a4f9990
        'mcopy.code.MAIL_COPY_SIGN_IN_LIMIT': 'L’ancien serveur a refusé trop de connexions ces dernières minutes ; plus rien ne lui est donc envoyé pour l’instant. Vérifiez les mots de passe, puis réessayez dans {minutes} {minutes|one=minute|other=minutes}.', // d32bdf07
        'mcopy.code.MAIL_COPY_CHECK_FIRST': 'Trop de connexions ont été envoyées à l’ancien serveur sans vérification ces dernières minutes ; la copie de cette boîte mail n’a donc pas commencé. Cliquez sur « Copier à nouveau », vérifiez-la, puis lancez la copie.', // f01be8e3
        'mcopy.code.MAIL_COPY_ADDRESS_INVALID': 'Ce n’est pas une adresse valide de ce domaine. Vérifiez le nom placé avant le @.', // 784bf8fb
        'mcopy.code.MAIL_COPY_SIZE_INVALID': 'Cette taille ne peut pas être utilisée. Saisissez une taille en Go que votre forfait autorise, ou choisissez « Aucune limite ».', // b26b3607
        'mcopy.code.MAIL_COPY_SIGN_IN_INVALID': 'Le nom d’utilisateur ou le mot de passe sur l’ancien serveur est vide, trop long ou contient un caractère qui ne peut pas être envoyé. Saisissez-le à nouveau, puis vérifiez à nouveau.', // ce3e01ca
        'mcopy.code.MAIL_COPY_LINES_INVALID': 'La liste des boîtes mail n’a pas été acceptée : jusqu’à 200 boîtes mail de ce domaine, chacune une seule fois. Fermez cette fenêtre, rouvrez-la et vérifiez à nouveau.', // b8498b3d
        'mcopy.code.MAIL_COPY_REQUEST_INVALID': 'La demande n’a pas été acceptée. Rechargez la page, puis réessayez.', // 7728be89
        'mcopy.code.other': 'La vérification a échoué pour une raison que cette page ne sait pas nommer. Vérifiez à nouveau ; si cela se reproduit, l’administrateur du serveur en lit la raison dans le journal du panneau.', // 92f9ec53
        'mcopy.problem.other': 'Le serveur a refusé la demande. Rechargez la page, puis réessayez.', // c92f7576
        'mcopy.readFailed': 'La dernière copie n’a pas pu être lue. Cela ne signifie pas qu’il n’y en a pas.', // 284a6eb3
    },
    mailNights: {
        'mnight.sameDisk': 'Ces e-mails ne sont conservés que sur ce serveur. Un message supprimé peut être récupéré, mais si le disque du serveur est perdu, les e-mails et ces copies sont perdus ensemble.', // 89fa1166
        'mnight.sameDiskServer': 'Aucune copie distante n’est configurée pour l’ensemble du serveur. Sauf si un domaine envoie lui-même ses e-mails vers un emplacement distant, ses e-mails et ces copies ne sont que sur ce serveur : si le disque du serveur est perdu, ils sont perdus ensemble.', // 2a2b0dd9
        'mnight.intro': 'Chaque boîte mail est copiée d’elle-même une fois par nuit. Les {n} dernières nuits sont conservées ; les copies plus anciennes sont supprimées d’elles-mêmes. Les copies ne sont pas comptées dans le forfait.', // 27808530
        'mnight.next': 'Prochaine nuit : {date}.', // 054196ae
        'mnight.runningNow': 'Les copies de cette nuit sont en cours de création.', // d8862a9d
        'mnight.reading': 'Lecture des sauvegardes des e-mails…', // abe7c918
        'mnight.unread': 'Les sauvegardes des e-mails n’ont pas pu être lues. Rien n’a été modifié ; les copies nocturnes continuent d’elles-mêmes.', // 98c8d43c
        'mnight.empty': 'Ce domaine n’a pas encore de boîte mail', // 411418ed
        'mnight.emptyHint': 'Une boîte mail créée sous Comptes est copiée à partir de la nuit suivante.', // 2efbfdf6
        'mnight.now': 'Sauvegarder maintenant', // 02a2840b
        'mnight.nowHint': 'Copie une fois de plus toutes les boîtes mail de ce domaine, l’une après l’autre. Pendant ce temps, les e-mails continuent d’arriver.', // 6b5856bb
        'mnight.queued': 'Les boîtes mail attendent leur tour ; cette page suit l’avancement d’elle-même.', // c513063e
        'mnight.queuedSome': 'Mises en attente : {n}. Laissées de côté, car ce bouton a déjà été utilisé pour elles au cours de la dernière heure : {just}.', // 43bf5330
        'mnight.again': 'Ce bouton a déjà été utilisé pour toutes les boîtes mail au cours de la dernière heure. Il pourra l’être à nouveau après le {date}.', // 323d01dc
        'mnight.nowFailed': 'Les copies n’ont pas été lancées.', // 7af82e60
        'mnight.working': 'Copie en cours : {n} en attente ou en traitement. Cette page suit l’avancement d’elle-même ; vous pouvez la quitter.', // b4d2cdac
        'mnight.copies': 'Copies conservées : {n} ; la plus récente {newest}, la plus ancienne {oldest}', // 6fd6c92e
        'mnight.copiesOne': 'Copies conservées : 1, du {newest}', // 24b8a4f6
        'mnight.noCopies': 'Pas encore de copie', // e32f2e07
        'mnight.holds': 'Messages dans la plus récente : {messages}. Les copies occupent elles-mêmes {size}.', // a765c757
        'mnight.holdsUnknown': 'Messages dans la plus récente : {messages}. On ne sait pas encore combien d’espace les copies occupent.', // cc110c78
        'mnight.sizeWhy': 'Un message encore présent dans la boîte mail n’occupe pas l’espace deux fois. L’espace d’un message supprimé n’est libéré que lorsque la dernière copie qui le contient disparaît.', // 313f01c5
        'mnight.leftOut': 'Éléments absents de la copie, car ce ne sont pas des messages de cette boîte mail (liens ou fichiers d’un autre propriétaire) : {n}.', // 3c65cd43
        'mnight.webmailFailed': 'Les contacts et les paramètres du webmail n’ont pas pu être lus pour la copie la plus récente ; les messages y sont.', // 311f1276
        'mnight.state.copying': 'En cours de copie', // d7dc6a2f
        'mnight.state.queued': 'Attend son tour', // b18f18b6
        'mnight.state.done': 'Copié', // 8d525e5f
        'mnight.state.none': 'Pas encore copiée', // 930155d9
        'mnight.state.failed': 'Dernière copie échouée', // 7ddf3cd1
        'mnight.state.prerequisite': 'Ne peut pas être copiée maintenant', // 268ddffa
        'mnight.state.unknown': 'Résultat inconnu', // bbedb0a3
        'mnight.detail': 'Détail technique', // d635f31f
        'mnight.retry.at': 'Un nouvel essai a lieu de lui-même le {date} ; les copies précédentes restent.', // 386b9985
        'mnight.retry.night': 'Un nouvel essai a lieu de lui-même la nuit prochaine ; les copies précédentes restent.', // 615e6e1d
        'mnight.paused.title': 'Aucune boîte mail ne peut être copiée pour le moment', // 91324924
        'mnight.paused.then': 'Un nouvel essai a lieu de lui-même le {date}. Les copies déjà conservées restent ; la messagerie n’est pas touchée.', // 373b7650
        'mnight.paused.thenNow': 'Un nouvel essai est en cours. Les copies déjà conservées restent ; la messagerie n’est pas touchée.', // 2aa72ed2
        'mnight.why.disk_low': 'Il reste moins de 2 Go libres sur le disque qui conserve les e-mails. Un disque plein arrêterait la messagerie ; aucune copie n’est donc créée ; les copies plus anciennes ont déjà été supprimées, sauf les trois plus récentes de chaque boîte mail.', // 02fb9f73
        'mnight.next.disk_low': 'Libérez de l’espace sur le disque. « Restes de suppressions » sous Maintenance peut être supprimé aussitôt, de même que toutes les copies sauf la plus récente sur la page « Sauvegardes des e-mails ». Supprimer seulement des e-mails ne libère pas d’espace tant qu’une copie les contient encore.', // 1dc91333
        'mnight.why.files_low': 'Le disque qui conserve les e-mails n’a presque plus de numéros de fichier (inodes) ; il ne peut donc presque plus recevoir de nouveau fichier. La messagerie s’arrêterait ; aucune copie n’est donc créée ; les copies plus anciennes ont déjà été supprimées, sauf les trois plus récentes de chaque boîte mail.', // 6cc0bb21
        'mnight.next.files_low': 'Supprimez les dossiers contenant de très nombreux petits fichiers devenus inutiles, ou toutes les copies sauf la plus récente sur la page « Sauvegardes des e-mails ».', // 5da2f403
        'mnight.why.other_mailbox': 'Les copies classées sous le numéro de cette boîte mail appartiennent à une autre boîte mail, car les données du panneau ont été ramenées à un état antérieur. Rien n’est copié, afin que les e-mails de deux boîtes mail ne soient jamais mélangés.', // 2db9395b
        'mnight.next.other_mailbox': 'L’administrateur déplace ailleurs le dossier indiqué dans le détail technique ; les copies commencent ensuite d’elles-mêmes.', // e0d14c64
        'mnight.why.no_hard_links': 'Le système de fichiers qui conserve les e-mails ne peut pas donner un second nom à un fichier (lien physique), ce dont les copies ont besoin pour ne pas occuper l’espace deux fois.', // 362c5ef9
        'mnight.next.no_hard_links': 'Placez le dossier des e-mails sur un système de fichiers prenant en charge les liens physiques, comme ext4 ou XFS.', // 94a9493e
        'mnight.why.store_unsupported': 'Le programme qui conserve les e-mails sur ce serveur n’est pas de ceux dont ces copies peuvent être tirées, ou aucun serveur de messagerie n’est installé.', // a4afa5d4
        'mnight.next.store_unsupported': 'Installez le serveur de messagerie sous Composants, ou créez les copies avec votre propre outil.', // 06279c73
        'mnight.why.other_file_system': 'Le dossier de cette boîte mail est sur un autre disque que le reste des e-mails ; ses messages ne peuvent donc pas être copiés sans occuper l’espace deux fois.', // 60b3d235
        'mnight.next.other_file_system': 'L’administrateur remet le dossier de la boîte mail sur le disque du dossier des e-mails.', // 44c85220
        'mnight.why.folder_missing': 'Le dossier de la boîte mail n’est pas sur le disque, bien qu’il ait déjà été copié. Les copies précédentes sont conservées telles quelles.', // d32dcdab
        'mnight.next.folder_missing': 'L’administrateur vérifie ce qu’est devenu le dossier.', // 7cd36050
        'mnight.why.unsafe_folder': 'Le dossier de la boîte mail est un lien ou n’est pas un dossier. Les liens ne sont jamais suivis.', // b2eb91b4
        'mnight.next.unsafe_folder': 'L’administrateur met un vrai dossier à sa place.', // a9901b6f
        'mnight.why.mailbox_busy': 'La boîte mail n’a pas cessé de changer, par exemple parce que des e-mails y sont en cours de copie.', // d2199680
        'mnight.next.mailbox_busy': 'Il n’y a rien à faire ; elle est copiée une fois au repos.', // 4e3046b5
        'mnight.why.too_many_messages': 'La boîte mail contient plus de 2 millions de messages, le maximum qu’une copie accepte.', // 8cdd191b
        'mnight.next.too_many_messages': 'Déplacez ou supprimez d’anciens messages de la boîte mail.', // 66f6bd4d
        'mnight.why.too_many_folders': 'La boîte mail a plus de 2 000 dossiers, le maximum qu’une copie accepte.', // 9fe1e564
        'mnight.next.too_many_folders': 'Supprimez les dossiers de la boîte mail devenus inutiles.', // c53d226d
        'mnight.why.time_limit': 'La copie a duré plus de 20 minutes et a été interrompue.', // 020b3253
        'mnight.next.time_limit': 'Si cela se produit chaque nuit, l’administrateur vérifie la charge du disque.', // cc0db49d
        'mnight.why.busy': 'Une autre boîte mail était en cours de copie à ce moment-là.', // cd53a1f3
        'mnight.next.busy': 'Il n’y a rien à faire.', // 9a25ed07
        'mnight.why.unanswered': 'Le service propre au serveur n’a pas répondu ; on ne sait donc pas si la copie a été créée.', // 6a5c62b7
        'mnight.next.unanswered': 'Il n’y a rien à faire ; le prochain essai examine ce qui est présent.', // 1c83adec
        'mnight.why.copy_failed': 'La copie n’a pas pu être créée.', // 65f79259
        'mnight.next.copy_failed': 'Si cela échoue chaque nuit, l’administrateur consulte le détail technique.', // 251c94bb
        'mnight.why.invalid': 'L’adresse de la boîte mail n’est pas de celles pour lesquelles le serveur de messagerie conserve des e-mails.', // db7eacf4
        'mnight.next.invalid': 'L’administrateur consulte le détail technique.', // 79dad04a
        'mnight.thin.button': 'Supprimer toutes les copies sauf la plus récente…', // 6a155a3e
        'mnight.thin.title': 'Supprimer toutes les copies sauf la plus récente ?', // 37d0f877
        'mnight.thin.message': 'De chaque boîte mail, seule la copie la plus récente reste. Cette action est irréversible. Les e-mails des boîtes mail ne sont pas touchés, et des copies sont à nouveau créées dès que le disque a de la place.', // cfec0fe6
        'mnight.thin.lost': 'Copies plus anciennes : {n}, avec tous les messages qu’elles seules contiennent encore', // c99804c3
        'mnight.thin.size': 'Toutes les copies ensemble occupent elles-mêmes {size} du disque', // 38fab7c8
        'mnight.thin.sizeAtLeast': 'Toutes les copies ensemble occupent elles-mêmes au moins {size} du disque', // 063a59eb
        'mnight.thin.confirm': 'Supprimer les anciennes copies', // 2a207692
        'mnight.thin.progress': 'Suppression des anciennes copies', // 5c05e8da
        'mnight.thin.step': 'Copies supprimées : {n}', // c7ad8b7b
        'mnight.thin.done': 'Anciennes copies supprimées : {n}', // e78f700c
        'mnight.thin.unfinished': 'Copies supprimées : {n}. Pour {failed} {failed|one=boîte mail|other=boîtes mail}, toutes n’ont pas pu l’être ; cliquez à nouveau sur le bouton. Si cela se reproduit, le journal propre au serveur en indique la raison.', // 7aae8c90
        'mnight.thin.running': 'Les anciennes copies sont en cours de suppression ; {n} jusqu’ici. Cette page suit l’avancement d’elle-même.', // 7f212f93
        'mnight.thin.failed': 'Aucune copie n’a été supprimée.', // 8940ab02
        'mnight.keep.title': 'Nuits conservées', // 5f87be1f
        'mnight.keep.label': 'Nuits conservées pour chaque boîte mail', // 619158da
        'mnight.keep.hint': 'De {min} à {max}. Un nombre plus petit supprime les anciennes copies d’une boîte mail lors de sa prochaine copie.', // 2d4d5971
        'mnight.keep.invalid': 'Saisissez un nombre de {min} à {max}.', // 73194fd4
        'mnight.keep.failed': 'Le nombre n’a pas été enregistré.', // 648c4788
        'mnight.server.title': 'Ce serveur', // 524e9b69
        'mnight.server.none': 'Il n’y a pas encore de boîte mail sur ce serveur. Une nouvelle boîte mail est copiée à partir de la nuit suivante.', // a45b9ee4
        'mnight.server.copied': 'Boîtes mail avec une copie : {copied} sur {mailboxes}', // 4fb86f85
        'mnight.server.size': 'Copies : {copies} ; elles occupent elles-mêmes {size} sur le disque', // 7b464baf
        'mnight.server.sizeAtLeast': 'Copies : {copies} ; elles occupent elles-mêmes au moins {size} sur le disque', // 2164ad0a
        'mnight.server.last': 'La dernière nuit s’est terminée le {date}.', // 72beefff
        'mnight.server.never': 'Aucune nuit n’est encore terminée.', // bbe294ae
        'mnight.server.progress': 'Cette nuit : {done} sur {mailboxes} terminées', // 0adef70d
        'mnight.server.current': 'en ce moment {address}', // e40780be
        'mnight.server.deleted': 'Les copies des boîtes mail et des domaines supprimés figurent sous Maintenance, « Restes de suppressions », et sont supprimées avec eux.', // 885b8aa3
        'mnight.problems.title': 'Sans nouvelle copie', // 5ef99e6d
        'mnight.problems.none': 'Le dernier essai a créé une copie de chaque boîte mail dont c’était le tour.', // b1d97928
        'mnight.problems.more': 'Seules les {n} premières sont affichées.', // 07fa2df9
        'mnight.problems.newest': 'Copie la plus récente : {date}', // 53dafb11
        'mnight.problems.open': 'Ouvrir le domaine', // 840b4fd9
        'err.MAIL_NIGHT_NO_MAILBOX': 'Ce domaine n’a pas de boîte mail à copier. Créez-en d’abord une sous Comptes.', // e4426f7f
        'err.MAIL_NIGHT_JUST_COPIED': 'Ce bouton a déjà été utilisé pour toutes les boîtes mail de ce domaine au cours de la dernière heure. Le tableau indique le résultat pour chacune, et la page quand il pourra être utilisé à nouveau.', // 30d7f1da
        'err.MAIL_NIGHT_DISK_HAS_ROOM': 'Le disque a de nouveau de la place ; aucune copie n’a donc été supprimée.', // 200b69c1
        'err.MAIL_NIGHT_NIGHTS_INVALID': 'Le nombre n’a pas été enregistré : saisissez-en un de {min} à {max}.', // 402701b9
    },
    mailOutgoing: {
        'mout.title': 'Limites des e-mails sortants', // 7952ec1c
        'mout.desc': 'À combien de destinataires chaque boîte mail, domaine et compte d’hébergement peut envoyer par heure. Ainsi, un seul mot de passe de boîte mail volé ne peut pas faire inscrire ce serveur sur des listes de blocage antispam pour tous les clients. Si le limiteur s’arrête, les e-mails continuent de circuler.', // 5d4b8c7a
        'mout.enabled': 'Limiter les e-mails sortants', // d9eaaadc
        'mout.mailbox': 'Par boîte mail', // e3bcf7a3
        'mout.domain': 'Par domaine', // 9f5ae34c
        'mout.subscription': 'Par compte d’hébergement', // f2a2f73d
        'mout.perHour': 'destinataires par heure', // 8cde1763
        'mout.zeroHint': 'Un message envoyé à 40 personnes compte pour 40. 0 signifie aucune limite à ce niveau.', // 8adb58a6
        'mout.newMailbox': 'Une nouvelle boîte mail, dans ses premières heures', // c0b36ccf
        'mout.newHours': 'Premières heures', // a94d6b7f
        'mout.spike': 'Arrêter une boîte mail qui envoie soudain bien plus que d’habitude', // 8b65df12
        'mout.spikeFactor': 'Multiple de son heure normale', // d2873350
        'mout.spikeMinimum': 'Et au moins (destinataires en une heure)', // ac90a500
        'mout.refusalPause': 'Ou ce nombre de refus dus à la limite en une heure (0 = jamais)', // c57d2e59
        'mout.spikeHint': 'Une boîte mail arrêtée reçoit toujours des e-mails. Elle ne peut à nouveau envoyer qu’après le changement de son mot de passe. Son titulaire, l’hébergeur et vous êtes prévenus aussitôt.', // 4fb0414a
        'mout.save': 'Enregistrer', // 1509f561
        'mout.confirmOn': 'Les limites sont écrites dans le limiteur (postfwd) et testées sur le serveur ; Postfix l’interroge ensuite pour chaque message envoyé depuis une boîte mail (ports 587 et 465). Si le limiteur s’arrête, les e-mails continuent de circuler.', // 3c52c2fe
        'mout.confirmOff': 'Postfix cesse d’interroger le limiteur ; les e-mails sortants ne sont donc plus limités. postfwd reste installé avec ses règles ; retirez-le sous Composants si vous n’en voulez plus.', // b0b0161e
        'mout.progressTitle': 'Enregistrement des limites des e-mails sortants', // 5dd91493
        'mout.done': 'Enregistré et en vigueur.', // 4148d5e6
        'mout.savedOff': 'Enregistré. Les e-mails sortants ne sont pas limités.', // 2cfe0c0c
        'mout.counters': 'Les compteurs sont conservés quand les règles changent ; un redémarrage de postfwd fait repartir l’heure de zéro.', // 59ecb092
        'mout.ubuntu': 'Sur Ubuntu, postfwd provient du dépôt universe, pour lequel Canonical ne prend aucun engagement de sécurité sans Ubuntu Pro.', // c38ac117
        'mout.state.on': 'En vigueur. Le serveur a compté un message de test et refusé le suivant ; les limites fonctionnent donc.', // 930db24d
        'mout.state.off': 'Recommandé : activez les limites des e-mails sortants, afin qu’un seul mot de passe de boîte mail volé ne puisse pas faire inscrire ce serveur sur des listes de blocage antispam. D’ici là, les e-mails sont envoyés exactement comme avant.', // 4d01719f
        'mout.state.notInstalled': 'Le limiteur (postfwd) n’est pas installé ; rien n’est donc encore limité. Les e-mails circulent comme avant.', // 14b419a3
        'mout.state.install': 'Installer le limiteur', // c5ad12f4
        'mout.state.applying': 'Le limiteur est installé ; le serveur prend en compte les limites en ce moment. Cette ligne change d’elle-même une fois que c’est terminé.', // d5d66cf2
        'mout.state.owner': '{path} a été modifié sur le serveur ; CelikPanel le conserve donc et n’écrit pas les limites. Pour utiliser les limites de CelikPanel, déplacez vos propres règles ailleurs, supprimez le fichier et enregistrez à nouveau.', // 258605bd
        'mout.state.ownerWiring': 'Postfix a déjà ses propres contrôles de fin de message pour l’envoi, définis sur le serveur. CelikPanel les conserve et n’y ajoute pas la limite.', // d2e14d30
        'mout.state.failed': 'Le serveur n’a pas pris les limites en compte : {detail} Les e-mails continuent de circuler sans limite. Corrigez la cause et enregistrez à nouveau ; un nouvel essai a aussi lieu dans les 30 minutes.', // 8f3351e7
        'mout.state.busy': 'Une autre modification de la messagerie était en cours. Un nouvel essai a lieu dans les cinq minutes ; vous n’avez rien à faire.', // 8ee3bd1d
        'mout.state.noSending': 'L’envoi d’e-mails (ports 587 et 465) n’est pas encore configuré sur ce serveur. Configurez d’abord le serveur de messagerie ; les limites suivent.', // 83127991
        'mout.state.noPostfix': 'Aucun serveur de messagerie (Postfix) n’est installé ; il n’y a donc aucun e-mail sortant à limiter.', // 4eb7e297
        'mout.state.unknown': 'Le serveur n’a pas pu être interrogé à l’instant. Les paramètres sont conservés et vérifiés à nouveau dans les cinq minutes.', // 7759e57c
        'mout.state.pending': 'Enregistré. Le serveur prend les limites en compte d’ici quelques minutes.', // c6e07daf
        'opstep.mailOutgoing.save': 'Enregistrement des paramètres', // b8ed56d2
        'opstep.mailOutgoing.apply': 'Écriture des règles du limiteur et test sur le serveur', // 92bc5a5a
        'mout.paused.title': 'Arrêtées pour des raisons de sécurité', // 1a23ee45
        'mout.paused.reason.spike': 'a envoyé bien plus que pendant son heure normale', // 35d62a77
        'mout.paused.reason.refusals': 'sa limite horaire a refusé de nombreux messages', // fba045e7
        'mout.paused.reason.manual': 'arrêtée manuellement', // 8bb5a8eb
        'mout.paused.next': 'Étape suivante : changez le mot de passe de la boîte mail. L’envoi reprend dans la minute.', // 756776ae
        'mout.paused.nextManual': 'Arrêtée manuellement : un changement de mot de passe ne rétablit pas l’envoi ; c’est la personne qui l’a arrêtée qui le rétablit.', // 77f965e9
        'mout.paused.open': 'Ouvrir la boîte mail', // 95f1aba8
        'mout.report.title': 'Qui a envoyé des e-mails', // 15a853de
        'mout.report.days1': 'Dernières 24 heures', // 5c37cf8f
        'mout.report.days7': '7 derniers jours', // 0603deca
        'mout.report.days30': '30 derniers jours', // f8f03fb4
        'mout.report.mailbox': 'Boîte mail', // 0a461c04
        'mout.report.recipients': 'Destinataires', // 1e8568a8
        'mout.report.messages': 'Messages', // 04d7b483
        'mout.report.limit': 'Refusés par la limite', // b0196973
        'mout.report.paused': 'Refusés pendant l’arrêt', // 11678847
        'mout.report.mismatch': 'Mauvais expéditeur', // a5f1e62b
        'mout.report.empty': 'Aucun e-mail n’a été envoyé depuis des boîtes mail pendant cette période.', // fd92ddb6
        'mout.report.mismatchHint': 'Mauvais expéditeur : l’adresse d’expéditeur du message n’était pas celle de la boîte mail connectée ; Postfix l’a donc refusé. Ce contrôle est actif depuis la configuration de l’envoi d’e-mails.', // 8c704532
        'mout.report.reading': 'Lecture des envois d’e-mails…', // 4d7c85ab
        'mout.report.failed': 'Les envois d’e-mails n’ont pas pu être lus.', // 13792d6a
        'mout.plans.title': 'Limites de messagerie des forfaits d’hébergement', // 9da759d8
        'mout.plans.desc': 'Vide signifie la valeur du serveur. La valeur par boîte mail est le maximum qu’un client peut choisir pour une boîte mail (0 = n’importe laquelle, y compris sans limite). La taille maximale d’une boîte mail est la limite de taille qu’un client peut donner à une boîte mail.', // c8bf1297
        'mout.plans.plan': 'Forfait', // fa8ed0bd
        'mout.plans.size': 'Taille maximale d’une boîte mail (Go)', // 177f33db
        'mout.plans.none': 'Pas encore de forfait d’hébergement.', // f06d8b63
        'mout.plans.saved': 'Forfait {name} enregistré.', // 915abe6d
        'mout.reading': 'Lecture des limites des e-mails sortants…', // 12b15d76
        'mout.failed': 'Les limites des e-mails sortants n’ont pas pu être lues.', // 96055a14
        'mout.dom.offAdmin': 'Les limites d’envoi sont désactivées sur ce serveur.', // e757acc3
        'mout.dom.notEnforcedAdmin': 'Les limites d’envoi ne sont pas en vigueur sur ce serveur en ce moment. « Paramètres du serveur de messagerie » indique pourquoi et que faire.', // 96302a1f
        'mout.dom.pending': 'Les limites d’envoi sont en cours de configuration sur ce serveur ; elles s’appliquent d’ici quelques minutes.', // 72fd05f4
        'mout.dom.openSettings': 'Ouvrir Paramètres du serveur de messagerie', // bb8e7424
        'mout.dom.mode.default': 'Par défaut ({n} par heure)', // 6e4cebcb
        'mout.dom.mode.defaultNone': 'Par défaut (sans limite)', // ead9afce
        'mout.dom.mode.custom': 'Personnalisé', // 494ca78f
        'mout.dom.mode.unlimited': 'Aucune limite', // f7fcff0d
        'mout.dom.ceiling': 'Ce forfait d’hébergement autorise au maximum {n} par heure pour une boîte mail.', // b681663b
        'mout.dom.paused': 'Envoi arrêté pour des raisons de sécurité ({reason}). La réception fonctionne toujours. Changez le mot de passe pour pouvoir envoyer à nouveau.', // 4e178490
        'mout.dom.pausedManual.manager': 'L’envoi a été arrêté manuellement par un administrateur ou un revendeur. La réception fonctionne toujours. Un changement de mot de passe ne le rétablit pas ; c’est la personne qui l’a arrêté qui le rétablit.', // fc4a250b
        'mout.dom.pausedManual.customer': 'L’envoi a été arrêté manuellement par votre hébergeur. La réception fonctionne toujours. Un changement de mot de passe ne le rétablit pas ; demandez à votre hébergeur de le rétablir.', // a5fc17c0
        'mout.dom.changePassword': 'Changer le mot de passe', // 3f9c991f
        'mout.dom.saved': 'Enregistré et en vigueur.', // 4148d5e6
        'mout.dom.savedPending': 'Enregistré. Le serveur en tient compte d’ici quelques minutes.', // 9d00675c
        'mout.dom.invalid': 'La limite horaire doit être un nombre entier de 1 à {max}.', // cc05fbc9
        'mout.row.limit': 'Au maximum {n} {n|one=destinataire|other=destinataires} par heure', // 2e845ba4
        'mout.row.none': 'Pas de limite d’envoi', // d7628ec7
        'mout.row.new': 'Nouvelle boîte mail : au maximum {n} {n|one=destinataire|other=destinataires} par heure jusqu’à {time}', // e00ad774
        'mout.row.hour': '{n} cette heure-ci', // 09b359c3
        'mout.row.refused': '{n} {n|one=refusé|other=refusés} ces 7 derniers jours', // e987b149
        'mout.near.domain': 'Ce domaine a envoyé à {used} de ses {limit} destinataires autorisés pour cette heure.', // 72b81c21
        'mout.near.domainFull': 'Ce domaine a atteint sa limite de {limit} destinataires pour cette heure ; ses e-mails sont refusés jusqu’à la fin de l’heure.', // f0735cdc
        'mout.near.account': 'Le compte d’hébergement a envoyé à {used} de ses {limit} destinataires autorisés pour cette heure.', // 17c4e1c9
        'mout.near.accountFull': 'Le compte d’hébergement a atteint sa limite de {limit} destinataires pour cette heure ; ses e-mails sont refusés jusqu’à la fin de l’heure.', // 376843c5
        'mout.near.domainRefused': 'Refusés par la limite horaire du domaine ces 7 derniers jours : {n}.', // 67d5db68
        'mout.near.accountRefused': 'Refusés par la limite horaire du compte d’hébergement ces 7 derniers jours : {n}.', // 19b830ca
        'mout.near.next': 'Attendez la fin de l’heure ; si une limite plus élevée est nécessaire, demandez-la à votre hébergeur.', // 073e74c2
        'mout.near.nextAdmin': 'Attendez la fin de l’heure, ou augmentez la limite horaire du forfait.', // 8730fe68
        'mout.near.openPlans': 'Ouvrir les limites de messagerie des forfaits', // 56ee8552
        'mout.dlg.title': 'Limite d’envoi', // 68d8bcc1
        'mout.dlg.label': 'Limite horaire', // 03150596
        'mout.dlg.now': 'Actuellement : {line}.', // 434004c0
        'mout.dlg.gone': 'Cette boîte mail n’est plus dans la liste ; sa limite ne peut donc pas être changée ici.', // 1b3eb90a
        'mdl.title': 'Un message est-il arrivé ?', // e2ec42a0
        'mdl.desc': 'Ce que sont devenus les e-mails de ce domaine ces 7 derniers jours, d’après le journal propre au serveur de messagerie. Saisissez une adresse (la vôtre ou celle du correspondant), ou laissez vide pour les derniers messages.', // 57665b9d
        'mdl.placeholder': 'name@example.com', // 7b17fb0b
        'mdl.search': 'Rechercher', // 504101bc
        'mdl.reading': 'Lecture du journal de messagerie…', // 9ffc67e5
        'mdl.failed': 'Le journal de messagerie n’a pas pu être lu.', // 30ddf7b9
        'mdl.none': 'Aucun message envoyé depuis ce domaine ou vers lui ne correspond ces {days} derniers jours.', // 87285cbd
        'mdl.toMailbox': 'dans la boîte mail', // 804384dd
        'mdl.status.sent': 'Distribué', // 90611565
        'mdl.status.deferred': 'En attente : le serveur destinataire ne l’a pas encore accepté ; le serveur de messagerie réessaie de lui-même', // d09733f9
        'mdl.status.bounced': 'Non distribué : le serveur destinataire l’a refusé ; l’expéditeur a reçu un avis', // b8810fc9
        'mdl.status.expired': 'Non distribué : le serveur destinataire est resté injoignable pendant des jours ; l’expéditeur a reçu un avis', // 5dd12d93
        'mdl.status.refused': 'Refusé avant d’être accepté (le serveur de l’expéditeur en a reçu la raison)', // 95deb13c
        'mdl.status.dropped': 'Écarté : un filtre de messagerie l’a arrêté (c’est ce qui arrive à un message contenant un virus créé sur ce serveur) ; il n’a été distribué à personne et aucun avis n’a été envoyé', // 45d773de
        'mdl.status.queued': 'Accepté, pas encore de résultat', // c32660d4
    },
    mailRemote: {
        'mrem.note.reading': 'Lecture : les e-mails sont-ils aussi conservés en dehors de ce serveur…', // 0d440ed0
        'mrem.note.unread': 'Il n’a pas été possible de lire si les e-mails sont aussi conservés en dehors de ce serveur. Rien n’a été modifié.', // 5aec16a0
        'mrem.note.add': 'Ajouter un emplacement distant…', // 70bb1e33
        'mrem.note.open': 'Copie distante…', // 40257e0d
        'mrem.note.current': 'Une copie des e-mails est aussi conservée en dehors de ce serveur, à l’emplacement {place}. Boîtes mail à jour là-bas : {current} sur {covered}.', // 3cc0d0d8
        'mrem.note.none': 'Les nouvelles boîtes mail sont aussi copiées en dehors de ce serveur, vers {place}.', // c2a316b5
        'mrem.note.waiting': 'Les e-mails sont en cours de copie vers {place}. Boîtes mail à jour là-bas : {current} sur {covered}. La première copie envoie tout et peut durer longtemps.', // d710932c
        'mrem.note.late': 'Pour {late} boîtes mail sur {covered}, aucune copie n’est arrivée à l’emplacement {place} depuis deux jours ou plus. Les copies nocturnes sur ce serveur sont créées comme d’habitude.', // fb8c327a
        'mrem.note.problem': 'Certaines boîtes mail ne peuvent pas être copiées vers {place} en ce moment. À jour là-bas : {current} sur {covered}.', // 31c98544
        'mrem.note.kept': 'Une copie des e-mails est aussi conservée en dehors de ce serveur, à l’emplacement {place}. Boîtes mail à jour là-bas : {current} sur {covered}. Pour certaines, les anciennes copies ne sont pas nettoyées ; « Copie distante » en indique la raison.', // 549258d0
        'mrem.note.earlier': 'Les e-mails ne sont pas copiés en dehors de ce serveur : ils allaient vers un emplacement de l’ancien titulaire, que ce domaine ne peut plus utiliser. Choisissez un autre emplacement sous « Copie distante ».', // 1ec0d258
        'mrem.earlier': 'un emplacement de l’ancien titulaire', // 3d575e04
        'mrem.ask.title': 'Envoyer aussi les e-mails vers « {place} » ?', // 7ccb88b4
        'mrem.ask.why': 'Les sauvegardes des sites y sont déjà envoyées, pas les e-mails. Les e-mails représentent {size} dans {n} {n|one=boîte mail|other=boîtes mail}.', // 787e18bf
        'mrem.ask.whyUnknown': 'Les sauvegardes des sites y sont déjà envoyées, pas les e-mails. Les e-mails se trouvent dans {n} {n|one=boîte mail|other=boîtes mail} ; leur taille n’est pas connue pour le moment.', // 10e2da27
        'mrem.ask.then': 'Rien n’est envoyé tant que vous ne l’activez pas.', // 3f4e5ed3
        'mrem.ask.yes': 'Consulter et activer…', // 3d0cddbe
        'mrem.ask.no': 'Non, seulement sur ce serveur', // 2129d42a
        'mrem.ask.noDone': 'Les e-mails restent uniquement sur ce serveur. Vous pouvez activer la copie distante à tout moment.', // c2b18fbf
        'mrem.title': 'Copie distante des e-mails', // 0dde115f
        'mrem.back': 'Retour aux sauvegardes des e-mails', // c781c35b
        'mrem.intro': 'Une fois par jour, après la nuit, la copie la plus récente de chaque boîte mail est chiffrée et envoyée vers un emplacement en dehors de ce serveur. Seul ce qui est nouveau est envoyé.', // 6907da42
        'mrem.engine': 'C’est le programme {program} qui s’en charge. Il est installé depuis les paquets propres à ce système quand vous activez la copie distante.', // 25ea758e
        'mrem.engineReady': 'C’est le programme {program} {version} qui s’en charge, installé depuis les paquets propres à ce système.', // f8c97a87
        'mrem.reading': 'Lecture des copies distantes…', // 68c47875
        'mrem.unread': 'Les copies distantes n’ont pas pu être lues. Rien n’a été modifié ; l’envoi continue de lui-même.', // 3442d35f
        'mrem.engine.installing': 'Le programme qui envoie les copies est en cours d’installation', // c4b33182
        'mrem.engine.installingThen': 'Les premières copies sont envoyées juste après. Cette page suit l’avancement d’elle-même ; vous pouvez la quitter.', // a91058d7
        'mrem.engine.unsupported': 'Ce système ne peut pas envoyer de copies des e-mails vers un emplacement distant', // 60b0cba2
        'mrem.engine.missing': 'Aucun e-mail n’est envoyé vers l’emplacement distant', // debdf826
        'mrem.engine.then': 'Les copies nocturnes sur ce serveur et la messagerie elle-même ne sont pas touchées.', // 092d2e63
        'mrem.engine.again': 'Réinstaller', // 64b00681
        'mrem.engine.againFailed': 'L’installation n’a pas été lancée.', // f2f08e7d
        'mrem.detail': 'Détail technique', // d635f31f
        'mrem.where': 'Où vont les e-mails', // 51c9b096
        'mrem.every': 'L’administrateur envoie les e-mails de tous les domaines vers « {place} », y compris ceux de ce domaine. Copies conservées là-bas : {daily} quotidiennes et {weekly} hebdomadaires.', // 6de76239
        'mrem.held': 'L’administrateur a choisi « {place} » pour les e-mails de ce domaine. Lui seul peut le changer.', // 898f83a3
        'mrem.on': 'Envoyer une copie des e-mails de ce domaine vers un emplacement distant', // ba43c7e3
        'mrem.onToo': 'Envoyer aussi une copie vers un emplacement choisi ici', // 1ce22968
        'mrem.onServer': 'Envoyer une copie des e-mails de tous les domaines vers un emplacement distant', // 65a6308e
        'mrem.place': 'Emplacement distant', // 25ecfa63
        'mrem.keepHint': 'Une ancienne copie n’y est supprimée qu’après l’arrivée d’une plus récente et une fois les copies reconnues intactes.', // dd25e3cb
        'mrem.keepLarger': 'L’administrateur envoie aussi ces e-mails vers le même emplacement : pour chaque type de copie, le plus grand des deux nombres est conservé.', // 52a13bad
        'mrem.placeChanged': 'Ce qui a été envoyé vers « {place} » y reste et figure dans la liste ci-dessous.', // be75010b
        'mrem.saveFailed': 'La copie distante n’a pas été modifiée.', // 512f047a
        'mrem.noPlace': 'Aucun emplacement distant ne peut encore être choisi', // b587a37a
        'mrem.noPlace.admin': 'Ajoutez un stockage en dehors de ce serveur dans Paramètres, Sauvegardes distantes : un stockage S3 ou un serveur SFTP. Revenez ensuite ici.', // e464f8a0
        'mrem.noPlace.own': 'Ajoutez votre propre emplacement dans Mon compte, ou demandez à votre hébergeur d’en proposer un. Revenez ensuite ici.', // f341598d
        'mrem.pass.title': 'La phrase secrète de « {place} »', // a2431b6f
        'mrem.pass.why': 'Les copies sont chiffrées avec cette phrase secrète avant d’être envoyées. Sans elle, personne ne peut les ouvrir, et nous non plus.', // 584f9a96
        'mrem.pass.keep': 'Notez-la en dehors de ce serveur. Si ce serveur est perdu, vous en avez besoin pour ouvrir les copies.', // f483b905
        'mrem.pass.other': 'Elle est détenue par la personne qui a ajouté cet emplacement : l’administrateur du serveur ou votre hébergeur. Demandez-lui de la conserver en dehors de ce serveur.', // 57bf31a5
        'mrem.pass.show': 'Afficher la phrase secrète…', // 83089305
        'mrem.pass.ask': 'Saisissez le mot de passe de votre compte. L’affichage de la phrase secrète est inscrit au journal d’activité.', // 1bed23b3
        'mrem.pass.password': 'Votre mot de passe', // bbda702b
        'mrem.pass.code': 'Code de votre application d’authentification', // a7aa567d
        'mrem.pass.confirm': 'Afficher', // 0df6f1ca
        'mrem.pass.failed': 'La phrase secrète n’a pas été affichée.', // 408f9279
        'mrem.pass.copied': 'Copié', // 8d525e5f
        'mrem.pass.copyFailed': 'La copie dans le presse-papiers a échoué : sélectionnez la phrase secrète et copiez-la à la main.', // f243b27c
        'mrem.pass.close': 'Fermer', // 7d9eb7ac
        'mrem.boxes': 'Boîtes mail', // b23105d5
        'mrem.boxesServer': 'Boîtes mail nécessitant votre attention', // 4994985c
        'mrem.boxesNone': 'Aucune boîte mail ne nécessite d’attention.', // b54019a7
        'mrem.count': 'Boîtes mail à jour là-bas : {current} sur {covered}', // a0df3452
        'mrem.countLate': '{late} sans nouvelle copie depuis deux jours ou plus', // 67e58da0
        'mrem.more': 'Seules les {n} premières sont affichées.', // 07fa2df9
        'mrem.now': 'En ce moment : {address}, {work}', // 792b5b6c
        'mrem.copies': 'Copies là-bas : {n} ; la plus récente {newest}, la plus ancienne {oldest}', // d07a6264
        'mrem.copiesOne': 'Copies là-bas : 1, du {newest}', // 7487b67c
        'mrem.noCopies': 'Pas encore de copie là-bas', // 1b6f0379
        'mrem.since': 'Pas de nouvelle copie depuis le {date}.', // ba3831d5
        'mrem.retry': 'Un nouvel essai a lieu de lui-même le {date}.', // b16af102
        'mrem.who.place': 'La personne qui gère l’emplacement « {place} »', // 85ddc288
        'mrem.who.mail': 'La personne qui gère les e-mails de ce domaine', // d164a4d8
        'mrem.state.current': 'À jour là-bas', // 37835f2a
        'mrem.state.waiting': 'Attend son tour', // b18f18b6
        'mrem.state.kept': 'La copie la plus récente a été envoyée', // 1fdd8bc6
        'mrem.kept': 'Les anciennes copies n’y sont pas nettoyées.', // 3360e051
        'mrem.silent': 'L’emplacement ne répond plus depuis le {date}.', // 7078c3ba
        'mrem.silentNext': 'Vous n’avez rien à faire ici : le travail reprend de lui-même quand l’emplacement répond à nouveau. Si cela persiste, la personne qui le gère vérifie qu’il est en fonctionnement et joignable.', // 7c0fa78d
        'mrem.state.failed': 'Non envoyée', // cd5f943d
        'mrem.state.prerequisite': 'Ne peut pas être envoyée maintenant', // dc731b23
        'mrem.state.unknown': 'Résultat inconnu', // bbedb0a3
        'mrem.work.create': 'préparation de son emplacement', // 5709e94e
        'mrem.work.send': 'envoi en cours', // 382abe60
        'mrem.work.keep': 'nettoyage des anciennes copies', // f2c8cfa7
        'mrem.work.check': 'vérification des copies', // 20facf8c
        'mrem.work.other': 'traitement en cours', // 18920a33
        'mrem.workOf': '{done} sur {total}', // e7a467ec
        'mrem.send': 'Envoyer maintenant', // 58803287
        'mrem.sendHint': 'Envoie la copie nocturne la plus récente de chaque boîte mail qui n’y est pas encore. Pour inclure les e-mails d’aujourd’hui, cliquez d’abord sur « Sauvegarder maintenant » sur la page précédente.', // 4bbf51d9
        'mrem.sendDone': 'Les boîtes mail attendent leur tour ; cette page suit l’avancement d’elle-même.', // c513063e
        'mrem.sendFailed': 'Rien n’a été envoyé.', // 1805798d
        'mrem.renew': 'Commencer un nouveau dépôt de copies…', // 572f3b85
        'mrem.renew.title': 'Commencer un nouveau dépôt de copies pour {address} ?', // 5a7aff8b
        'mrem.renew.message': 'Un nouveau dépôt de copies est créé à l’emplacement « {place} » et la boîte mail entière est envoyée une fois de plus.', // 6f52d8cb
        'mrem.renew.kept': 'L’ancien dépôt et ses copies y restent. Vous pouvez les supprimer ci-dessous.', // 07a6b60c
        'mrem.renew.confirm': 'Commencer un nouveau dépôt de copies', // 19e77d65
        'mrem.renew.done': 'Le nouveau dépôt est créé au prochain tour de la boîte mail', // e1cfa7da
        'mrem.renew.failed': 'Aucun nouveau dépôt n’a été commencé.', // 5ce0a713
        'mrem.over': 'Supprimer là-bas et recommencer…', // 4c728fac
        'mrem.over.title': 'Supprimer le dépôt de copies de {address} à l’emplacement « {place} » et recommencer ?', // b04ae630
        'mrem.over.message': 'Le fichier des paramètres y est vide ; les copies ne peuvent donc pas être ouvertes. Le dossier de la boîte mail à cet emplacement est supprimé quand vient son tour ; la boîte mail entière est ensuite envoyée une fois de plus dans un nouveau dépôt.', // d2bcc830
        'mrem.over.lost': 'Copies là-bas : {n}. Elles ne pourront alors plus être récupérées, même si le fichier des paramètres est retrouvé', // 648d80b5
        'mrem.over.kept': 'Les copies de toutes les autres boîtes mail à cet emplacement', // 909bc1a6
        'mrem.over.confirm': 'Supprimer et recommencer', // 78b2102c
        'mrem.over.done': 'Le dépôt est supprimé au prochain tour de la boîte mail, puis recommencé ; cette page suit l’avancement d’elle-même', // 1f4dcd51
        'mrem.own': 'Continuer là-bas avec ce serveur…', // 58b97e8b
        'mrem.own.hint': 'Certaines des copies présentes là-bas n’ont pas été envoyées par ce serveur. Si aucun autre serveur ne les utilise, elles peuvent compter comme celles de ce serveur ; les plus anciennes sont alors à nouveau nettoyées, et elles peuvent être supprimées ici.', // b4b391a5
        'mrem.own.title': 'Ce serveur doit-il continuer avec les copies présentes là-bas ?', // c4e851b9
        'mrem.own.message': 'Dès lors, toutes les copies présentes là-bas comptent comme celles de ce serveur, pour chaque boîte mail de cette page. Pour n’en perdre aucune, commencez plutôt un nouveau dépôt.', // 0e21d047
        'mrem.own.first': 'Assurez-vous qu’aucun autre serveur n’y envoie plus rien : désactivez la copie distante sur l’autre, ou commencez-y un nouveau dépôt.', // 47bdef5f
        'mrem.own.lostDay': 'De plusieurs copies d’un même jour, toutes sauf la dernière, quel que soit le serveur qui l’a envoyée', // cf7ef6ba
        'mrem.own.lostOld': 'Les copies dépassant les jours et les semaines définis ci-dessus, après le prochain envoi', // 73f17ce1
        'mrem.own.confirm': 'Continuer avec ce serveur', // 053b94f7
        'mrem.own.done': 'Les copies présentes là-bas comptent maintenant comme celles de ce serveur', // 23c16b1b
        'mrem.own.failed': 'Rien n’a été modifié.', // 54ca5460
        'mrem.left': 'Copies qui restent là-bas', // eb65f78a
        'mrem.leftHint': 'Plus rien n’y est envoyé. Elles restent jusqu’à ce que vous les supprimiez.', // d2144c85
        'mrem.left.deleted': 'La boîte mail a été supprimée', // 476e77a3
        'mrem.left.retired': 'Un dépôt plus récent a pris sa place', // e8f3d174
        'mrem.left.off': 'L’envoi vers cet emplacement est désactivé', // 3456f5ad
        'mrem.left.removing': 'En cours de suppression là-bas', // 616674bb
        'mrem.left.remove': 'Supprimer là-bas…', // 29a94897
        'mrem.left.title': 'Supprimer les copies de {address} à l’emplacement « {place} » ?', // 519d78c6
        'mrem.left.message': 'Cette action est irréversible.', // b545dd16
        'mrem.left.lost': 'Copies là-bas : {n}, avec tous les messages qui ne sont que dans ces copies', // faf20db8
        'mrem.left.kept': 'La boîte mail et les copies nocturnes sur ce serveur', // f34a38de
        'mrem.left.keptDeleted': 'Ce qui est encore sur ce serveur', // ef7dce71
        'mrem.left.confirm': 'Supprimer les copies', // cee6b6ca
        'mrem.left.done': 'Les copies sont supprimées à leur tour ; cette page suit l’avancement d’elle-même', // a720a843
        'mrem.left.failed': 'Rien n’a été supprimé.', // eda0cd63
        'mrem.left.foreign': 'Certaines de ces copies n’ont pas été envoyées par ce serveur. Elles ne sont pas supprimées d’ici.', // cc020cfc
        'mrem.unlist': 'Retirer de la liste…', // 0b4784ac
        'mrem.unlist.title': 'Retirer de cette liste les copies de {address} à l’emplacement « {place} » ?', // 10c4f894
        'mrem.unlist.foreign': 'Certaines des copies présentes là-bas n’ont pas été envoyées par ce serveur. Seule cette ligne disparaît ; rien n’est supprimé à l’emplacement.', // 7c052798
        'mrem.unlist.shared': 'Un autre emplacement distant ajouté ici mène au même stockage et utilise les mêmes copies. Seule cette ligne disparaît ; rien n’y est supprimé.', // ecbec868
        'mrem.unlist.kept': 'Toutes les copies présentes là-bas ({n})', // 2bf5244f
        'mrem.unlist.confirm': 'Retirer de la liste', // 7b4c6a5c
        'mrem.unlist.done': 'La ligne disparaît à son tour ; cette page suit l’avancement d’elle-même', // 997bb1a8
        'mrem.unlist.failed': 'Rien n’a été modifié.', // 54ca5460
        'mrem.along': 'Y envoyer aussi les e-mails', // d08ff597
        'mrem.alongHint': 'Les boîtes mail sont copiées une fois par jour et conservées autant de jours et de semaines qu’indiqué ci-dessus. Vous pourrez changer cela plus tard sous Sauvegardes des e-mails.', // d8a8654a
        'mrem.why.engine_missing': 'Le programme qui envoie les copies n’est plus sur ce serveur.', // 9fbe8c72
        'mrem.next.engine_missing': 'Cliquez sur « Réinstaller » sous Serveur, Sauvegardes des e-mails, Copie distante.', // bbf52eff
        'mrem.why.engine_unsupported': 'Le programme nécessaire est trop ancien dans les paquets de ce système, ou n’y figure pas.', // 62c21323
        'mrem.next.engine_unsupported': 'Cela fonctionne avec Debian 13, Ubuntu 26.04 et les versions suivantes : une fois le serveur sur l’une d’elles, activez-le ici.', // be28d5c8
        'mrem.why.engine_no_package': 'Les sources de paquets propres à ce système ne proposent pas le programme. CelikPanel ne le prend nulle part ailleurs.', // 87f57bf6
        'mrem.next.engine_no_package': 'Activez les sources de paquets officielles du système (sur Ubuntu, la partie « universe »), puis cliquez sur « Réinstaller ».', // d4ca60c5
        'mrem.why.engine_install_failed': 'Le programme n’a pas pu être installé.', // cbcbe1d5
        'mrem.next.engine_install_failed': 'Le détail technique en indique la raison. Corrigez-la, puis cliquez sur « Réinstaller ».', // 73c3e2c3
        'mrem.why.engine_box': 'Le programme n’a pas pu démarrer dans l’espace fermé où il travaille.', // 9532f16f
        'mrem.next.engine_box': 'Le détail technique sur la page de l’administrateur en indique la raison.', // f6b99d4a
        'mrem.why.engine_memory': 'Le programme a eu besoin de plus de mémoire qu’il ne peut en utiliser, soit au maximum la moitié de celle du serveur.', // ab0cc354
        'mrem.next.engine_memory': 'Donnez plus de mémoire au serveur, ou supprimez de la boîte mail les e-mails devenus inutiles.', // b71c4cf5
        'mrem.why.engine_failed': 'Le programme s’est terminé par une erreur.', // f37db234
        'mrem.next.engine_failed': 'Si cela se produit chaque jour, le détail technique sur la page de l’administrateur en indique la raison.', // ac39ba62
        'mrem.why.engine_busy': 'Une autre copie était en cours de traitement à ce moment-là.', // 8b918faf
        'mrem.next.engine_busy': 'Le travail continue de lui-même.', // 34f24268
        'mrem.why.remote_no_local_copy': 'Cette boîte mail n’a pas encore de copie nocturne sur ce serveur.', // dea1beb9
        'mrem.next.remote_no_local_copy': 'Elle est envoyée après la nuit prochaine.', // 896c1339
        'mrem.why.remote_copy_changed': 'La copie nocturne a laissé la place à une plus récente pendant son envoi.', // d6ab69bc
        'mrem.next.remote_copy_changed': 'La plus récente est envoyée d’elle-même.', // 0be95c27
        'mrem.why.remote_store_missing': 'Le dossier contenant les copies de cette boîte mail n’est plus à l’emplacement, alors que des copies y ont été envoyées.', // 80cabad7
        'mrem.next.remote_store_missing': 'S’il a été déplacé, remettez-le en place. S’il a disparu, commencez un nouveau dépôt de copies.', // d3a413a1
        'mrem.why.remote_store_other': 'Dans le dossier de cette boîte mail se trouve un autre dépôt que celui créé par ce serveur.', // c2466da8
        'mrem.next.remote_store_other': 'S’il a été remplacé, remettez le précédent en place. Sinon, commencez un nouveau dépôt de copies.', // 3b7fdd28
        'mrem.why.remote_passphrase': 'La phrase secrète de l’emplacement n’ouvre pas les copies présentes là-bas : elle y a été changée, en dehors de CelikPanel.', // d12588a7
        'mrem.next.remote_passphrase': 'Redonnez aux copies la phrase secrète de l’emplacement ; le guide montre la commande. Si personne ne connaît l’autre, commencez un nouveau dépôt de copies ; les anciennes copies ne pourront alors plus être ouvertes.', // 94186fc5
        'mrem.why.remote_store_locked': 'Un autre programme a verrouillé les copies, par exemple quelqu’un qui les a ouvertes à la main.', // 63701b82
        'mrem.next.remote_store_locked': 'Si personne ne travaille avec elles, retirez le verrou ; le guide montre la commande. CelikPanel ne retire jamais un verrou qu’il n’a pas posé.', // a5f9d3f2
        'mrem.why.remote_store_damaged': 'Une partie des copies présentes à l’emplacement ne peut plus être lue. Tant que ce n’est pas réglé, rien n’y est ajouté.', // 41925e05
        'mrem.next.remote_store_damaged': 'Commencez un nouveau dépôt de copies, afin d’avoir à nouveau une copie intacte. Demandez au fournisseur de stockage ce qui s’est passé.', // 6e8989fa
        'mrem.why.remote_other_mailbox': 'Le dépôt de ce dossier appartient à une autre boîte mail.', // a165cef9
        'mrem.next.remote_other_mailbox': 'Commencez un nouveau dépôt de copies ; l’autre n’est pas touché.', // be0fa7db
        'mrem.why.remote_not_newest': 'Une copie présente là-bas porte une date postérieure à celle de la dernière envoyée ; l’horloge de ce serveur a probablement été en avance à un moment. Tant que cette date n’est pas passée, aucune ancienne copie n’est supprimée. L’envoi continue.', // 7eefa308
        'mrem.next.remote_not_newest': 'Vérifiez l’horloge du serveur. Si la date est lointaine, commencez un nouveau dépôt de copies ; l’ancien reste.', // 823c347e
        'mrem.why.remote_foreign_copies': 'Certaines des copies présentes là-bas n’ont pas été envoyées par ce serveur : un clone de ce serveur y envoie aussi, ou ce serveur a été ramené à un état antérieur. Pour cette raison, aucune ancienne copie n’est supprimée. L’envoi continue.', // 8bd6c48c
        'mrem.next.remote_foreign_copies': 'Si aucun autre serveur ne les utilise, cliquez sur « Continuer là-bas avec ce serveur… ». Si un autre continue d’y envoyer, commencez ici un nouveau dépôt de copies.', // b75884eb
        'mrem.why.remote_store_too_large': 'La liste que le dépôt tient de ses copies à l’emplacement a dépassé les 2 Go que ce serveur lui accorde.', // dbda3302
        'mrem.next.remote_store_too_large': 'Commencez un nouveau dépôt de copies ; l’ancien et ses copies restent là-bas.', // ed9ec68d
        'mrem.why.engine_disk_low': 'Il y a trop peu d’espace libre sur le disque de ce serveur. Les derniers gigaoctets restent libres pour les e-mails et les copies nocturnes.', // c3432b83
        'mrem.next.engine_disk_low': 'Libérez de l’espace sur le disque. L’envoi reprend ensuite de lui-même ; la récupération d’e-mails, c’est vous qui la relancez.', // 651044d7
        'mrem.why.remote_copy_gone': 'La copie choisie n’est plus à l’emplacement.', // 99261655
        'mrem.next.remote_copy_gone': 'Choisissez un autre jour.', // 4bf8910f
        'mrem.why.remote_time_limit': 'Cela a duré plus longtemps que ne le permet un tour. Ce qui est arrivé là-bas y reste.', // b76eb065
        'mrem.next.remote_time_limit': 'Le travail continue au prochain tour.', // 5976212b
        'mrem.why.remote_stopped': 'Le travail a été arrêté.', // 10c1ef24
        'mrem.next.remote_stopped': 'Le travail continue au prochain tour.', // 5976212b
        'mrem.why.remote_interrupted': 'Le panneau ou le service propre au serveur a redémarré entre-temps.', // 40e85a3a
        'mrem.next.remote_interrupted': 'Le travail est refait de lui-même.', // c8d8516a
        'mrem.why.remote_no_new_night': 'Ce serveur n’a créé aucune nouvelle copie nocturne de la boîte mail depuis deux jours ; il n’y a donc rien de nouveau à envoyer.', // 02cee7d0
        'mrem.next.remote_no_new_night': 'La page Sauvegardes des e-mails indique pourquoi la copie de la nuit n’a pas été créée.', // 3801aeaf
        'mrem.why.remote_waiting': 'La boîte mail attend son tour depuis deux jours ; les boîtes mail sont envoyées l’une après l’autre.', // 4cb4721b
        'mrem.next.remote_waiting': 'Le travail continue de lui-même. Si cela persiste, la liaison vers l’emplacement est trop lente pour autant d’e-mails.', // 284a9ea1
        'mrem.why.remote_unchecked': 'La liaison avec l’emplacement a été coupée pendant un envoi ou un nettoyage ; il n’est donc pas certain que tout soit arrivé.', // 5c50c7b3
        'mrem.next.remote_unchecked': 'Les copies présentes là-bas sont vérifiées d’elles-mêmes, et ce qui manque est renvoyé.', // c8d7aa7a
        'mrem.why.remote_store_empty': 'Le fichier des paramètres du dépôt de cette boîte mail à l’emplacement est vide ; cela arrive quand l’emplacement subit une coupure de courant pendant une écriture. Sans ce fichier, les copies présentes là-bas ne peuvent pas être ouvertes, même avec la bonne phrase secrète.', // 53120603
        'mrem.next.remote_store_empty': 'Demandez à la personne qui gère l’emplacement si le fichier « config » du dossier de la boîte mail peut y être remis en place depuis une sauvegarde ; l’envoi reprend ensuite de lui-même. Sinon, cliquez sur le bouton ci-dessous : la boîte mail est alors envoyée une fois de plus dans un nouveau dépôt.', // 8c0ab973
        'mrem.why.DESTINATION_NOT_AVAILABLE': 'Ce domaine ne peut plus utiliser l’emplacement.', // 7634b35e
        'mrem.next.DESTINATION_NOT_AVAILABLE': 'Choisissez un autre emplacement ci-dessus, ou demandez à la personne qui le gère de le proposer à nouveau.', // a16088df
        'mrem.why.other': 'La copie n’a pas pu être envoyée.', // 152c50a1
        'mrem.next.other': 'Un nouvel essai a lieu de lui-même. Si cela persiste, le détail technique sur la page de l’administrateur en indique la raison.', // 67d400df
    },
    mailboxConnection: {
        'mconn.lead': 'Ce dont un logiciel de messagerie (Outlook, Thunderbird, Apple Mail, un téléphone) a besoin pour ajouter cette boîte mail.', // a9a6c5ba
        'mconn.incoming': 'E-mails entrants', // e30976b4
        'mconn.incomingAlt': 'E-mails entrants, autre possibilité', // 15802ede
        'mconn.outgoing': 'E-mails sortants', // 14228dd8
        'mconn.password': 'Le mot de passe est celui défini pour cette boîte mail ; il n’est jamais affiché ici. Pour en définir un nouveau, utilisez « Mot de passe… » sur la ligne de la boîte mail.', // ac48cb5a
        'mconn.passwordReadOnly': 'Le mot de passe est celui défini pour cette boîte mail ; il n’est jamais affiché ici. Seule une personne autorisée à modifier la messagerie de ce domaine peut en définir un nouveau.', // d595115d
        'mconn.copyAll': 'Tout copier', // 96e3f09a
        'mconn.copied': 'Copié.', // d249818e
        'mconn.copiedAll': 'Tout ce qui précède a été copié, sans le mot de passe : collez-le dans un message.', // 5a84f15a
        'mconn.copyFailed': 'Le navigateur n’a pas autorisé la copie. Sélectionnez le texte et copiez-le à la main.', // 0e26edb0
        'mconn.smtpAuth': 'L’envoi d’e-mails demande une connexion avec le même nom d’utilisateur et le même mot de passe.', // c7881819
        'mconn.reach.notHere.title': 'Ces paramètres ne permettent pas encore d’atteindre cette boîte mail', // 484ce589
        'mconn.reach.notHere.why': 'La messagerie (Postfix et Dovecot) n’est pas installée sur ce serveur ; rien n’y répond donc aux logiciels de messagerie.', // 064a13f9
        'mconn.reach.notHere.next.admin': 'Installez la messagerie sous Composants.', // 62922d1b
        'mconn.reach.notHere.next.other': 'Demandez à l’administrateur du serveur d’installer la messagerie.', // 622c4bfc
        'mconn.reach.notHere.then': 'Cette fenêtre affiche des paramètres qui fonctionnent, et ils peuvent être copiés.', // 14df7b79
        'mconn.reach.maybe.title': 'Ces paramètres ne permettent peut-être pas d’atteindre cette boîte mail', // 2f053214
        'mconn.reach.nameUnset.why': 'Le nom de messagerie de ce serveur n’est pas encore défini ; {name} n’est donc que le nom habituel, pas un nom confirmé par ce serveur.', // cba1f0c5
        'mconn.reach.nameUnset.next.admin': 'Définissez le nom de messagerie sur la page des paramètres de messagerie.', // 7c50a11a
        'mconn.reach.nameUnset.next.other': 'Demandez à l’administrateur du serveur quel nom de serveur utiliser.', // 46ac84a7
        'mconn.reach.nameUnset.then': 'Cette fenêtre affiche le nom de messagerie du serveur.', // 87c7be8c
        'mconn.reach.unconfirmed.why': '{name} n’est que le nom habituel pour ce domaine ; ce serveur ne l’a ni choisi ni vérifié pour la messagerie.', // 8896efd5
        'mconn.reach.unconfirmed.next.admin': 'Indiquez comme serveur entrant et sortant le nom de messagerie propre à ce serveur, affiché sur la page des paramètres de messagerie.', // 005f3418
        'mconn.reach.unconfirmed.next.other': 'Demandez à l’administrateur du serveur quel nom de serveur utiliser.', // 46ac84a7
        'mconn.text.unconfirmed': 'Remarque : le nom de serveur ci-dessous n’est pas encore confirmé. Renseignez-vous auprès de la personne qui vous a donné ces paramètres avant de les utiliser.', // 6cc1adb3
        'mconn.text.title': 'Paramètres de messagerie pour {address}', // 4a0df2ac
        'mconn.text.password': 'Mot de passe : celui qui vous a été donné séparément (pas dans ce message)', // e7edd1f8
        'mconn.text.smtpAuth': '  Authentification : obligatoire, avec le même nom d’utilisateur et le même mot de passe', // c39d307a
    },
    mailboxRecovery: {
        'mrec.title': 'Adresse de récupération', // 522bf727
        'mrec.mailbox': 'Boîte mail', // 0a461c04
        'mrec.what': 'Si la personne qui utilise cette boîte mail oublie son mot de passe, un lien de réinitialisation peut être envoyé à cette adresse. Quiconque lit les e-mails de cette adresse peut changer le mot de passe de la boîte mail ; utilisez donc une adresse que cette personne est seule à lire, chez un autre fournisseur ou dans une autre boîte mail.', // 9b918b74
        'mrec.checking': 'Lecture de l’adresse de récupération…', // af7744f8
        'mrec.readFailed': 'L’adresse de récupération n’a pas pu être lue ; rien n’est donc affiché. Cela ne signifie pas qu’il n’y en a pas. Rien n’a été modifié.', // c93cd7e3
        'mrec.state.none': 'Cette boîte mail n’a pas d’adresse de récupération. Un mot de passe oublié ne peut être changé qu’ici, par vous.', // 3b712953
        'mrec.state.pending': 'En attente de confirmation : un lien a été envoyé à {address} {time}. L’adresse ne fonctionne qu’après l’ouverture du lien (dans les 24 heures). Qui doit agir : la personne qui lit {address}.', // 8d75f01c
        'mrec.state.confirmed': 'Active : {address}, confirmée {time}. La personne peut demander un lien de réinitialisation sur la page ci-dessous.', // 5bc5fcfd
        'mrec.state.void.transferred': 'Plus active : {address} a été définie avant que le domaine passe à un autre abonnement ou à un autre titulaire. Définissez-la à nouveau (ou une autre adresse) pour utiliser la récupération.', // ac9025c2
        'mrec.state.void.local_domain_changed': 'Plus active : le domaine de {address} a été retiré de ce serveur puis ajouté à nouveau ; l’adresse peut donc appartenir maintenant à quelqu’un d’autre. Ne la définissez à nouveau que s’il s’agit toujours de la bonne personne.', // c32e20e2
        'mrec.address': 'Adresse de récupération', // 522bf727
        'mrec.addressHint': 'Une adresse que la personne lit, pas cette boîte mail elle-même.', // efce6a6b
        'mrec.send': 'Enregistrer et envoyer la confirmation', // c9076481
        'mrec.resend': 'Renvoyer la confirmation', // a01bb64a
        'mrec.sending': 'Envoi…', // b8ed5279
        'mrec.remove': 'Retirer l’adresse de récupération', // 4debbba3
        'mrec.removing': 'Retrait de l’adresse de récupération', // 2525e676
        'mrec.removeConfirmTitle': 'Retirer l’adresse de récupération de {address} ?', // c9b99d50
        'mrec.removeConfirmBody': 'Plus aucun lien de réinitialisation ne sera envoyé pour cette boîte mail, et tout lien déjà envoyé cesse de fonctionner. La boîte mail et son mot de passe ne changent pas.', // f42ddc4f
        'mrec.removed': 'L’adresse de récupération a été retirée. Les liens déjà envoyés ne fonctionnent plus.', // a0f8c9e9
        'mrec.nothingToRemove': 'Cette boîte mail n’avait plus d’adresse de récupération ; rien n’a donc été modifié.', // 42af4eb5
        'mrec.sent': 'Enregistré. Un lien de confirmation pour {address} a été remis au système de messagerie ; l’adresse fonctionne une fois le lien ouvert.', // 6f59c902
        'mrec.unchanged': 'Cette adresse est déjà l’adresse de récupération confirmée ; rien n’a donc été modifié et aucun message n’a été envoyé.', // 281061bf
        'mrec.requestPage': 'Page pour un mot de passe de boîte mail oublié :', // d29e141e
        'mrec.copyPage': 'Copier l’adresse de la page', // bec65b04
        'mrec.noMail.admin': 'Ce serveur ne peut pas envoyer d’e-mails pour le panneau ; une adresse de récupération ne peut donc pas être confirmée. Faites en sorte que le service de messagerie réponde sur ce serveur, puis revenez.', // a1c5d17d
        'mrec.noMail.other': 'Ce serveur ne peut pas envoyer d’e-mails pour le panneau ; une adresse de récupération ne peut donc pas être confirmée. Demandez à votre hébergeur de réparer le service de messagerie du serveur.', // ffa2b53c
        'mrec.close': 'Fermer', // 7d9eb7ac
        'mrec.failed': 'L’adresse de récupération n’a pas pu être enregistrée.', // f42a3cbd
        'mrec.removeFailed': 'L’adresse de récupération n’a pas pu être retirée.', // 3e771ecf
        'mrec.page.requestTitle': 'Mot de passe de votre boîte mail oublié ?', // b07930d9
        'mrec.page.requestBody': 'Saisissez l’adresse de la boîte mail. Si elle a une adresse de récupération confirmée, un lien de réinitialisation y est envoyé. Il est valable 30 minutes.', // 67ae26e4
        'mrec.page.mailbox': 'Adresse de la boîte mail', // 64e9a020
        'mrec.page.requestSend': 'Envoyer le lien de réinitialisation', // 708c5d67
        'mrec.page.requestSending': 'Envoi…', // b8ed5279
        'mrec.page.requestDone': 'Si cette boîte mail a une adresse de récupération confirmée, un lien de réinitialisation est en route vers celle-ci. Consultez cette boîte de réception (et son dossier de spams). Si rien n’arrive, la boîte mail n’a peut-être pas d’adresse de récupération : demandez à la personne qui gère votre messagerie de changer le mot de passe.', // 8de8318d
        'mrec.page.confirmTitle': 'Confirmer l’adresse de récupération', // cfe56410
        'mrec.page.confirming': 'Confirmation de l’adresse…', // 329c424d
        'mrec.page.confirmDone': 'Confirmée. Si le mot de passe de {mailbox} est oublié, un lien de réinitialisation peut maintenant être envoyé à cette adresse. La boîte mail en a été informée.', // b303171e
        'mrec.page.resetTitle': 'Choisir un nouveau mot de passe de boîte mail', // 726c0161
        'mrec.page.resetFor': 'Boîte mail : {mailbox}', // e9552ef6
        'mrec.page.password': 'Nouveau mot de passe', // 3dd9df44
        'mrec.page.repeat': 'Répéter le nouveau mot de passe', // f97c5983
        'mrec.page.mismatch': 'Les deux mots de passe ne sont pas identiques.', // bb612d83
        'mrec.page.resetHint': 'Après l’enregistrement, les logiciels de messagerie connectés à cette boîte mail sont déconnectés et demandent le nouveau mot de passe. La boîte mail est informée du changement.', // 7ddc7e3c
        'mrec.page.save': 'Enregistrer le mot de passe', // e86cf7b8
        'mrec.page.saving': 'Enregistrement…', // 23e39291
        'mrec.page.resetDone': 'Le mot de passe de la boîte mail est changé. Connectez-vous à votre messagerie avec le nouveau mot de passe.', // 29457929
        'mrec.page.sessionsNotEnded': 'Les logiciels de messagerie déjà connectés n’ont pas pu être déconnectés ; ils s’arrêtent à leur prochaine connexion.', // b2a05f52
        'mrec.page.sendingPaused': 'L’envoi depuis cette boîte mail reste suspendu par votre hébergeur. Demandez-lui de le rétablir.', // 10818a10
        'mrec.page.sendingResumed': 'L’envoi depuis cette boîte mail, suspendu pour des raisons de sécurité, est rétabli.', // 0bca767f
        'mrec.page.sendingResumePending': 'L’envoi depuis cette boîte mail, suspendu pour des raisons de sécurité, est rétabli d’ici quelques minutes.', // 13d410cd
        'mrec.page.missing': 'Cette page a besoin du lien reçu dans votre e-mail. Ouvrez le lien exactement tel qu’il est arrivé ; s’il a été coupé, demandez-en un nouveau.', // 46c6efd2
        'mrec.page.unknown': 'La réponse n’est pas arrivée ; on ne sait donc pas si le changement a été enregistré. Essayez de vous connecter à votre messagerie avec le nouveau mot de passe ; si cela échoue, demandez un nouveau lien.', // 0f333f77
        'mrec.page.newLink': 'Demander un nouveau lien', // 7b60613c
        'err.mailbox_recovery_address_invalid': 'L’adresse de récupération n’est pas une adresse e-mail valide ; rien n’a donc été modifié. Saisissez une adresse complète, comme name@example.com.', // 5949d6c7
        'err.mailbox_recovery_address_self': 'Une boîte mail ne peut pas être sa propre adresse de récupération ; rien n’a donc été modifié. Utilisez l’adresse d’une autre boîte mail que la personne lit.', // 5c0ddc42
        'err.mailbox_recovery_too_many': 'Trop de messages de confirmation pour cette boîte mail ou depuis votre compte ; rien n’a donc été envoyé. Attendez une heure, puis réessayez.', // 84e47495
        'err.mailbox_recovery_link_invalid': 'Ce lien n’est plus valide : il a été utilisé, remplacé par un plus récent, il a expiré, ou la boîte mail a changé. Rien n’a été modifié. Demandez un nouveau lien.', // b01eb8db
        'err.mailbox_recovery_login_disabled': 'Cette boîte mail ne peut pas se connecter pour le moment (elle est suspendue ou désactivée) ; son mot de passe n’a donc pas été changé. Demandez à votre hébergeur.', // 6399e8f0
        'err.mailbox_recovery_result_unknown': 'On ne sait pas si le nouveau mot de passe a été défini : le serveur n’a pas répondu à temps. Essayez de vous connecter avec le nouveau mot de passe ; si cela ne fonctionne pas, demandez un nouveau lien.', // 4d2accbb
        'err.mailbox_recovery_busy': 'Une autre modification de la messagerie est en cours sur le serveur ; le mot de passe n’a donc pas été changé et le lien fonctionne toujours. Réessayez dans une minute.', // fc068d05
        'err.mailbox_recovery_mail_not_sent': 'L’adresse de récupération a été enregistrée, mais le système de messagerie du serveur n’a pas accepté le message de confirmation ; il n’a donc pas été envoyé. Cliquez sur « Renvoyer la confirmation » dans quelques minutes ; si l’échec persiste, l’administrateur vérifie le service de messagerie.', // f0a0191f
    },
    monitoringAlerts: {
        'malert.title': 'Alertes', // f62e9267
        'malert.newCount': '{n} {n|one=nouvelle|other=nouvelles}', // 7dc9378f
        'malert.none': 'Aucune alerte ces 30 derniers jours. Un problème qui dure plus de {n} {n|one=minute|other=minutes} figure ici.', // 7a6e731e
        'malert.checking': 'Lecture des alertes…', // 3eeee24a
        'malert.readFailed': 'Les alertes n’ont pas pu être lues ; rien n’est donc affiché. Cela ne signifie pas qu’il n’y en a pas. Rien n’a été modifié.', // bf98ef54
        'malert.ongoing': 'en cours depuis {time}', // 1a55863f
        'malert.ended': '{start} – {end}', // e8a71ac1
        'malert.markSeen': 'Tout marquer comme vu', // 02096395
        'malert.seenUnknown': 'On ne sait pas si elles ont été marquées comme vues. La liste est relue et montre ce que contient le serveur.', // e821fd37
        'malert.mail.sent': 'Envoyée par e-mail aux administrateurs confirmés.', // 45af711b
        'malert.mail.none': 'Affichée ici seulement : l’envoi des alertes par e-mail est désactivé.', // 65c05bf0
        'malert.mail.pending': 'Envoi par e-mail en cours…', // 1a90e872
        'malert.mail.suppressed': 'Non envoyée par e-mail : le même problème a été envoyé ces six dernières heures, quatre e-mails d’alerte ont été envoyés cette heure-ci, ou tous les administrateurs ont choisi de ne pas recevoir d’e-mails (Mon compte → Notifications).', // 4d96045b
        'malert.mail.not_confirmed': 'Non envoyée par e-mail : aucun administrateur n’a encore confirmé d’adresse e-mail (Paramètres des alertes, ci-dessous).', // b14e1ae6
        'malert.mail.not_available': 'Non envoyée par e-mail : ce serveur n’a pas de système de messagerie auquel le panneau puisse remettre des e-mails.', // 6865924d
        'malert.mail.failed': 'Non envoyée par e-mail : le système de messagerie l’a refusée ({detail}). Il n’y a pas de nouvel essai ; la file d’attente des e-mails en montre la raison.', // b1793ac2
        'malert.panelDown': 'Les alertes viennent de ce panneau. Quand le panneau ou le serveur est arrêté, aucune n’est affichée ni envoyée ; utilisez donc aussi un service externe de surveillance de disponibilité pour vos sites importants.', // 5e7a2041
        'malert.settings': 'Paramètres des alertes', // 95d9bc24
        'malert.delay': 'Alerter quand un problème dure plus de', // aea076ab
        'malert.minutes': '{n} {n|one=minute|other=minutes}', // 9a36ae74
        'malert.email': 'Envoyer les alertes par e-mail aux administrateurs dont l’adresse est confirmée', // c84c0652
        'malert.emailTo': 'Les alertes sont envoyées à {n} {n|one=adresse d’administrateur confirmée|other=adresses d’administrateurs confirmées}, à raison de quatre e-mails par heure au maximum.', // 12ee3374
        'malert.emailNone': 'Aucun administrateur n’a d’adresse e-mail confirmée ; les alertes ne sont donc affichées qu’ici. Confirmez la vôtre ; la prochaine alerte est envoyée par e-mail.', // 63bf09da
        'malert.emailNoAddress': 'Votre compte n’a pas d’adresse e-mail. Ajoutez-en une dans Mon compte, puis confirmez-la ici.', // 3c217d81
        'malert.emailUnconfirmed': 'Votre adresse n’est pas encore confirmée. Confirmez-la d’un clic dans Mon compte ; la prochaine alerte y est ensuite envoyée.', // 45fc0fcf
        'malert.openAccount': 'Ouvrir Mon compte', // f5c5fb2f
        'malert.mailUnavailable': 'Ce serveur n’a pas de système de messagerie auquel le panneau puisse remettre des e-mails ; les alertes ne peuvent donc pas être envoyées par e-mail ; elles sont affichées ici. L’installation des composants de messagerie (Postfix) rend l’envoi possible.', // 531b3a3c
        'malert.siteChecks': 'Contrôler chaque site web hébergé toutes les 5 minutes depuis ce serveur', // 285461e6
        'malert.save': 'Enregistrer les paramètres', // 7f3a3b14
        'malert.saved': 'Enregistré. Le prochain contrôle, dans la minute, utilise ces paramètres.', // 6db1a841
        'malert.saveUnknown': 'On ne sait pas si les paramètres ont été enregistrés. Ils sont relus ; vérifiez-les avant d’enregistrer à nouveau.', // a803eb61
        'msvc.title': 'Services', // 604dce44
        'msvc.runningSince': 'en cours d’exécution depuis {time}', // 1ae02636
        'msvc.running': 'en cours d’exécution', // c071cf5f
        'msvc.notRunning': 'arrêté ({state})', // 0d026873
        'msvc.restarts': '{n} {n|one=redémarrage|other=redémarrages} au cours de la dernière heure', // 768d5d66
        'msvc.cpu': 'processeur {value}', // 760659eb
        'msvc.memory': 'mémoire {value}', // 9ab43e83
        'msvc.checking': 'Le premier relevé arrive dans la minute qui suit le démarrage du panneau ; cette liste se met à jour d’elle-même.', // 9091782e
        'msvc.unreadable': 'Les services n’ont pas pu être lus depuis le serveur à l’instant ; leur état n’est donc pas affiché. Cela ne signifie pas qu’ils sont arrêtés. Le panneau les relit chaque minute.', // b737b7fc
        'msvc.notScanned': 'Les composants n’ont pas encore été vérifiés. Ouvrez Composants une fois ; cette liste se remplit ensuite d’elle-même.', // 47d408b6
        'msvc.openComponents': 'Ouvrir Composants', // 6e8e28b3
        'msite.title': 'Sites web', // bec8768f
        'msite.hint': 'La page d’accueil de chaque site est demandée toutes les 5 minutes depuis ce serveur lui-même. Cela ne permet pas de voir les problèmes extérieurs au serveur (DNS, réseau) ; un service externe de surveillance de disponibilité les voit.', // 353f0c6b
        'msite.up': 'répond ({status}, {ms} ms)', // 883ed5db
        'msite.down': 'ne répond plus depuis {time} : {reason}', // b316b970
        'msite.reason.timeout': 'aucune réponse en 10 secondes', // 35c8fd40
        'msite.reason.refused': 'le serveur web a refusé la connexion', // ea230495
        'msite.reason.tls': 'la connexion sécurisée a échoué', // e73bb3df
        'msite.reason.closed': 'la connexion a été fermée', // 19cd24be
        'msite.reason.http_5xx': 'il a répondu par une erreur du serveur', // 9905bef9
        'msite.reason.error': 'la requête a échoué', // 8b006e29
        'msite.certDays': 'certificat : encore {days} {days|one=jour|other=jours}', // aab85f96
        'msite.certExpired': 'certificat expiré', // 736101c0
        'msite.certInvalid': 'certificat non valide pour ce nom', // 961554ee
        'msite.noCert': 'pas de certificat (HTTP)', // 44442c6f
        'msite.off': 'Les contrôles des sites web sont désactivés (Paramètres des alertes).', // 781f264e
        'msite.waiting': 'Le premier contrôle a lieu dans les cinq minutes qui suivent le démarrage du panneau ; cette liste se met à jour d’elle-même.', // 63e86233
        'msite.stale': 'dernière vérification : {time}', // 4392d980
        'msite.readFailed': 'Les contrôles des sites web n’ont pas pu être lus. Rien n’a été modifié.', // 7ddfd31a
        'mmach.net': 'réseau : entrée {rx}/s · sortie {tx}/s', // cb70e574
        'mmach.diskIO': 'lecture {r}/s · écriture {w}/s', // 713dce00
        'mmach.busiest': 'Processus les plus actifs à {time} ({value}) :', // 303dcaac
        'mmach.snapshotHint': 'Relevé automatiquement quand la moyenne sur 30 secondes a atteint 90 % ; les repères du graphique en montrent le moment.', // 871043f9
    },
    notifications: {
        'notif.title': 'Notifications', // 78801183
        'notif.needsAction': 'Votre intervention est nécessaire', // 9e59007e
        'notif.forInfo': 'Pour information', // ef1c63df
        'notif.readFailed': 'Vos notifications n’ont pas pu être lues ; rien n’est donc affiché. Cela ne signifie pas qu’il n’y en a pas. Rien n’a été modifié.', // 71b69c46
        'notif.open': 'Ouvrir la page pour corriger', // 81bec96c
        'notif.openInfo': 'Ouvrir', // ed077f3d
        'notif.seen': 'Marquer comme vu', // 20383a22
        'notif.seenAll': 'Tout marquer comme vu', // 02096395
        'notif.alerts': '{n} {n|one=alerte de surveillance est ouverte|other=alertes de surveillance sont ouvertes} sur ce serveur.', // e5c1c3cb
        'notif.alertsOne': '1 alerte de surveillance est ouverte sur ce serveur.', // cd537090
        'notif.alertsOpen': 'Ouvrir Surveillance', // 19ef7c4d
        'notif.emailedNote': 'Elles sont aussi envoyées par e-mail selon votre choix sous Mon compte → Notifications.', // 9a0cf733
        'notif.prefs.title': 'Notifications par e-mail', // 02e56890
        'notif.prefs.desc': 'Chaque avis est toujours affiché dans le panneau. Choisissez ceux qui vous sont aussi envoyés par e-mail.', // 13c273da
        'notif.prefs.all': 'Tous', // 75304cf7
        'notif.prefs.allHint': 'Tous les avis concernant votre compte et ce que vous gérez.', // 6d67a60c
        'notif.prefs.action': 'Seulement ce qui demande mon intervention', // 8aec57ff
        'notif.prefs.actionHint': 'Seulement les avis pour lesquels c’est à vous d’agir (par exemple une limite à augmenter ou une date de fin à repousser).', // 7a8b1472
        'notif.prefs.none': 'Aucun', // 67e1bca0
        'notif.prefs.noneHint': 'Pas d’e-mail. Vous voyez les avis uniquement ici, dans le panneau.', // 00afe3eb
        'notif.prefs.extra': 'Envoyer aussi à (facultatif)', // 78d40c20
        'notif.prefs.extraHint': 'Une adresse supplémentaire qui reçoit le même e-mail, par exemple un service d’assistance partagé. Laissez vide pour aucune.', // bd76ef08
        'notif.badEmail': 'Saisissez une adresse e-mail complète, ou laissez le champ vide.', // d260c14b
        'notif.prefs.saved': 'Votre choix pour les e-mails a été enregistré.', // c571da3a
        'notif.prefs.failed': 'Votre choix pour les e-mails n’a pas pu être enregistré ; rien n’a donc changé.', // 38958a35
        'notif.prefs.checking': 'Lecture de votre choix pour les e-mails…', // 0101957b
        'notif.prefs.readFailed': 'Votre choix pour les e-mails n’a pas pu être lu. Rien n’a été modifié ; réessayez.', // 0f1206d2
        'notif.prefs.noOwnEmail': 'Votre compte n’a pas d’adresse e-mail ; seule l’adresse supplémentaire (s’il y en a une) reçoit donc les e-mails. Ajoutez votre adresse dans la section E-mail de cette page.', // a075b11c
        'notif.prefs.noMail': 'Ce serveur ne peut pas encore envoyer d’e-mails ; les avis ne sont donc affichés que dans le panneau. Qui doit agir : l’administrateur configure la messagerie ; les e-mails commencent ensuite d’eux-mêmes.', // 280aa1b1
        'notif.prefs.impersonating': 'Vous naviguez en tant que cette personne : c’est à elle de changer son choix pour les e-mails ; il est donc affiché mais ne peut pas être enregistré ici.', // 52b08a65
        'notif.admin.title': 'Paramètres de notification de tout le serveur', // 9ebf6ea8
        'notif.admin.desc': 'Pour l’ensemble du serveur. Chaque personne choisit toujours ses propres e-mails ci-dessus.', // b31e3d5c
        'notif.admin.expiry': 'Prévenir avant la fin d’un abonnement', // 362a6c35
        'notif.admin.expiryHint': 'Le client, son revendeur et vous êtes prévenus ce nombre de jours avant la date de fin, puis à nouveau au cours du dernier jour. À la date de fin, tous les services de l’abonnement sont suspendus ; rien n’est supprimé.', // 14456d89
        'notif.admin.days': '{n} {n|one=jour|other=jours} avant', // 8cd0d7bf
        'notif.admin.extraTitle': 'Adresse supplémentaire par type d’événement (facultatif)', // 7f92c21a
        'notif.admin.extraHint': 'Une copie de chaque événement est envoyée à cette adresse, quel que soit le choix des personnes. Laissez vide pour aucune.', // aa9966d9
        'notif.admin.group.monitoring': 'Alertes de surveillance', // 1efd635f
        'notif.admin.group.account': 'Avis sur les comptes et leur utilisation', // 39596b3e
        'notif.admin.group.security': 'Événements de sécurité', // 774b6e0e
        'notif.admin.saved': 'Les paramètres de notification ont été enregistrés.', // 23f6c464
        'notif.admin.failed': 'Les paramètres de notification n’ont pas pu être enregistrés ; rien n’a donc changé.', // 3e5aa49c
        'notif.admin.checking': 'Lecture des paramètres de notification…', // c1badce8
        'notif.admin.readFailed': 'Les paramètres de notification n’ont pas pu être lus. Rien n’a été modifié ; réessayez.', // 9350e867
    },
    panelSessions: {
        'psess.own.title': 'Sessions ouvertes', // 4754732d
        'psess.own.desc': 'Tous les navigateurs où ce compte est connecté. Si vous n’en reconnaissez pas un, fermez sa session et changez votre mot de passe : un changement de mot de passe ferme toutes les sessions.', // 936e82a8
        'psess.checking': 'Lecture des sessions…', // 0cbeb96a
        'psess.readFailed': 'Les sessions n’ont pas pu être lues ; rien n’est donc affiché. Cela ne signifie pas qu’il n’y en a pas. Rien n’a été modifié.', // 13147fac
        'psess.current': 'Ce navigateur', // 101f4d95
        'psess.unknownBrowser': 'Navigateur inconnu', // 7bcdf756
        'psess.lastUsed': 'Dernière utilisation {time}', // 31250977
        'psess.notUsedYet': 'Non utilisée depuis cette mise à jour du panneau', // 196e4bb5
        'psess.signedIn': 'Connexion {time}', // dbb5ff91
        'psess.from': 'depuis {address}', // 60a3a9ca
        'psess.openedBy': 'Ouverte par {name} avec « Se connecter en tant que »', // 5846ff37
        'psess.end': 'Fermer', // f4db1e48
        'psess.endOthers': 'Fermer toutes les autres sessions', // 8500e562
        'psess.endConfirm.title': 'Fermer cette session ?', // 2a445dc0
        'psess.endConfirm.text': 'Le navigateur qui l’utilise est déconnecté à sa prochaine action et doit se connecter à nouveau. Rien d’autre ne change.', // b55c1bd7
        'psess.endOthersConfirm.title': 'Fermer toutes les autres sessions ?', // 7fa817ea
        'psess.endOthersConfirm.text': 'Tous les autres navigateurs connectés à ce compte sont déconnectés. Ce navigateur reste connecté.', // c3abed1a
        'psess.ending': 'Fermeture de la session', // 4175405a
        'psess.ended': 'La session a été fermée.', // 266dcb76
        'psess.endedMany': '{n} {n|one=session a été fermée|other=sessions ont été fermées}.', // e6fb1c9b
        'psess.failed': 'La session n’a pas pu être fermée.', // 42e9a0a4
        'psess.idleNote': 'Une session inutilisée pendant {n} {n|one=minute|other=minutes} se ferme d’elle-même.', // fcc51ef5
        'psess.impersonating': 'Vous êtes connecté en tant qu’un autre compte : ses sessions sont affichées, mais seul le compte lui-même peut les fermer.', // 964dbb79
        'psess.onlyThis': 'Seul ce navigateur est connecté.', // e8603b02
        'psess.all.title': 'Sessions actives du panneau (tous les comptes)', // e7e5cc33
        'psess.all.desc': 'Qui est connecté à ce panneau en ce moment. Fermer une session déconnecte ce navigateur ; pour empêcher quelqu’un de revenir, changez aussi son mot de passe ou suspendez le compte.', // 329f7314
        'psess.all.none': 'Aucune autre session n’est active.', // 215d3aee
        'psess.customers.title': 'Sessions de vos clients', // 7e4a55ab
        'psess.customers.desc': 'Où vos clients et les membres de leur équipe sont connectés en ce moment. Fermer une session déconnecte ce navigateur ; pour empêcher quelqu’un de revenir, changez aussi son mot de passe ou suspendez le compte.', // a3af5404
        'psess.customers.none': 'Aucun de vos clients n’est connecté en ce moment.', // 103eb121
        'psess.role.admin': 'administrateur', // 4194d170
        'psess.role.reseller': 'revendeur', // f5a46d56
        'psess.role.customer': 'client', // b6c45863
        'pacc.title': 'Accès au panneau', // 161b1b54
        'pacc.desc': 'Combien de temps une session inutilisée reste ouverte, et depuis quelles adresses les administrateurs peuvent se connecter. La liste d’adresses ne concerne ni les clients ni les revendeurs.', // 763e0f1b
        'pacc.checking': 'Lecture des paramètres d’accès au panneau…', // d27faaf7
        'pacc.readFailed': 'Les paramètres d’accès au panneau n’ont pas pu être lus. Rien n’a été modifié.', // c2c4e117
        'pacc.idle': 'Déconnecter après cette durée sans utilisation', // 511e25c9
        'pacc.idleHint': 'La saisie, les clics et les modifications comptent comme une utilisation ; les pages qui s’actualisent d’elles-mêmes ne comptent pas.', // 95543c31
        'pacc.minutes': '{n} {n|one=minute|other=minutes}', // 9a36ae74
        'pacc.hours': '{n} {n|one=heure|other=heures}', // e2f49aad
        'pacc.list': 'Adresses des administrateurs', // ebd0d844
        'pacc.listHint': 'Une adresse IP ou un réseau par ligne (par exemple 203.0.113.7 ou 203.0.113.0/24). Vide : les administrateurs peuvent se connecter de partout.', // c27c8eed
        'pacc.yourAddress': 'Votre adresse actuelle : {address}', // 21dd5837
        'pacc.addMine': 'Ajouter mon adresse', // 7d096d1d
        'pacc.mineMissing': 'Votre adresse n’est pas dans la liste. L’enregistrement vous bloquerait l’accès ; le panneau le refuse donc : ajoutez d’abord votre adresse.', // 0a3037f5
        'pacc.loopback': 'Le serveur lui-même (127.0.0.1, ::1) est toujours autorisé ; un tunnel SSH fonctionne donc toujours.', // c4a68c57
        'pacc.recovery.title': 'Si vous vous bloquez vous-même l’accès', // 64638c22
        'pacc.recovery.text': 'Sur le serveur, en tant que root, exécutez la première commande : les administrateurs peuvent alors se connecter depuis n’importe quelle adresse jusqu’à ce que vous exécutiez la seconde. Ou ouvrez un tunnel SSH vers le serveur et connectez-vous à https://localhost avec le port du panneau.', // bd8f26dd
        'pacc.recovery.open': 'Le fichier de récupération existe sur le serveur ; la liste d’adresses n’est donc pas appliquée en ce moment : les administrateurs peuvent se connecter de partout. Supprimez-le quand vous avez terminé :', // e927f143
        'pacc.save': 'Enregistrer', // 1509f561
        'pacc.saved': 'Accès au panneau enregistré.', // b63e2849
        'pacc.failed': 'L’accès au panneau n’a pas été enregistré.', // b1576456
        'pacc.impersonating': 'Vous êtes connecté en tant qu’un autre compte ; revenez à votre propre compte pour changer l’accès au panneau.', // 64510842
    },
    programVirusScan: {
        'progscan.title': 'Contrôle antivirus des fichiers téléversés', // e0c56d36
        'progscan.switch': 'Ce programme peut faire contrôler les fichiers téléversés par l’antivirus', // e6ef52f2
        'progscan.off': 'Désactivé : CelikPanel ne laisse pas ce programme accéder à l’antivirus de ce serveur. S’il l’interroge à l’adresse donnée par le panneau, le serveur refuse aussitôt la connexion. Rien d’autre ne change pour lui.', // 466df02b
        'progscan.on': 'Activé : le programme envoie lui-même un fichier à l’antivirus et décide quoi faire de la réponse. Cet interrupteur ne fait pas à lui seul analyser les fichiers du site.', // 1d6699c4
        'progscan.account': 'L’autorisation vaut pour tout ce qui s’exécute avec le compte de ce site web : son programme, son PHP et ses tâches planifiées.', // e4ece23c
        'progscan.restart': 'L’enregistrement redémarre le programme s’il est en cours d’exécution ; il ne répond pas pendant un instant.', // 61a012c2
        'progscan.address': 'L’adresse de l’antivirus', // 03077c88
        'progscan.socket': 'Socket', // a06def07
        'progscan.variable': 'Le programme trouve cette adresse dans la variable {name}.', // 77e4fd22
        'progscan.ownVariable': 'La variable {name} a été définie à la main pour ce programme. Cette valeur reste, et c’est elle que le programme utilise ; enregistrer ici ne le redémarre pas. Pour utiliser l’adresse ci-dessus, retirez votre valeur.', // 541edbc8
        'progscan.protocol': 'L’adresse utilise le protocole clamd : PING, VERSION et INSTREAM. Un fichier peut faire jusqu’à {mb} Mo ; un fichier plus grand reçoit la réponse « size limit exceeded ».', // 66c47699
        'progscan.answers': 'L’antivirus répond ({program}).', // dde73b39
        'progscan.checking': 'Lecture du contrôle antivirus…', // 4b14cc32
        'progscan.unread': 'Il n’a pas été possible de lire si ce programme peut interroger l’antivirus. Le programme fonctionne comme avant.', // ac693ac9
        'progscan.serverUnread': 'L’état réel sur le serveur n’a pas pu être lu ; le choix ci-dessus est celui qui est enregistré.', // 45063820
        'progscan.again': 'Relire', // d8cb92fa
        'progscan.notApplied': 'Le choix enregistré n’est pas encore en vigueur sur le serveur.', // 25b00698
        'progscan.byOwner': 'L’administrateur du serveur a autorisé à la main le compte de ce site web ; son programme peut donc interroger l’antivirus bien que l’interrupteur soit désactivé. Seul l’administrateur peut revenir là-dessus.', // de6ff99d
        'progscan.byOwnerLine': 'Retirez la ligne du compte de la liste sur le serveur :', // 607ee6b9
        'progscan.apply': 'Réessayer', // d8b8392e
        'progscan.none': 'Ce serveur n’a pas d’antivirus ; le programme reçoit donc aussitôt la réponse « non disponible ». Le programme lui-même fonctionne normalement. Une fois que l’administrateur du serveur a installé {program} sous Composants, le choix prend effet de lui-même ; il n’y a rien à enregistrer à nouveau ici.', // 9ad95f4c
        'progscan.install': 'Installer {program}', // 3c07122f
        'progscan.getsReady': 'L’antivirus se prépare ({program}). Il répond de lui-même dans un moment ; vous n’avez rien à faire. D’ici là, le programme reçoit la réponse « non disponible ».', // 008b6505
        'progscan.stopped': 'L’antivirus est arrêté ({program}) ; le programme reçoit donc aussitôt la réponse « non disponible ». L’administrateur du serveur le démarre sur sa page sous Composants ; il n’y a rien à enregistrer à nouveau ici.', // 6c1cfbc9
        'progscan.openScanner': 'Ouvrir la page de {program}', // 029ed118
        'progscan.scannerUnknown': 'Il n’a pas été possible de lire à l’instant si l’antivirus répond.', // 63ecc65c
        'progscan.doorOff': 'Le passage de CelikPanel vers l’antivirus a été désactivé à la main sur ce serveur ; le programme n’y accède donc pas. L’administrateur du serveur le réactive.', // b61d01e5
        'progscan.doorClosed': 'L’antivirus est en cours d’exécution, mais le passage vers lui ne répond pas. Ce passage est redémarré de lui-même toutes les quelques secondes ; si cette ligne persiste, l’administrateur du serveur en cherche la raison.', // ac0916bd
        'progscan.asRoot': 'À exécuter sur le serveur :', // 2138f375
        'progscan.progress': 'Contrôle antivirus des fichiers téléversés · {name}', // e0cc38e3
        'progscan.step.save': 'Enregistrement du choix', // 34706d9f
        'progscan.step.server': 'Application sur le serveur', // ecd754f3
        'progscan.step.restart': 'Redémarrage du programme s’il est en cours d’exécution', // d894aef2
        'progscan.done.on': 'Le programme peut maintenant interroger l’antivirus.', // d56a48a8
        'progscan.done.off': 'Le programme n’a plus accès à l’antivirus.', // 11a5c8b1
        'progscan.done.restarted': 'Il a été redémarré.', // 1392b31f
        'progscan.lost': 'Le serveur n’a pas répondu. La page est relue et montre le choix enregistré.', // 997f2c44
        'err.PROGRAM_VIRUS_SCAN': 'Le choix n’a pas été enregistré. La page montre ce qui est enregistré actuellement.', // e32daf4d
        'err.PROGRAM_VIRUS_SCAN.invalid_request': 'Le choix n’a pas été enregistré : la demande était incomplète. Rechargez la page et enregistrez à nouveau.', // 6063c8fb
        'err.PROGRAM_VIRUS_SCAN.not_allowed': 'Le choix n’a pas été enregistré : seul l’administrateur du serveur peut le changer.', // d1ad14f7
        'err.PROGRAM_VIRUS_SCAN.no_program': 'Le choix n’a pas été enregistré : ce site web n’a plus de programme.', // cf0b2ae3
        'err.PROGRAM_VIRUS_SCAN.busy': 'Le choix n’a pas été enregistré : une autre opération de ce programme est encore en cours. Elle se termine d’elle-même ; enregistrez à nouveau ensuite.', // 8ce6f439
        'err.PROGRAM_VIRUS_SCAN.server_unknown': 'Le choix est enregistré, mais le serveur n’a pas répondu ; on ne sait donc pas s’il y est déjà en vigueur. La page le montre dès que le serveur répond. Si le programme était en cours d’exécution, redémarrez-le avec son propre bouton, afin qu’il connaisse la modification.', // 6b3ad065
        'err.PROGRAM_VIRUS_SCAN.server_refused': 'Le choix est enregistré, mais le serveur n’a pas pu l’appliquer. La page propose « Réessayer » ; en cas de nouvel échec, prévenez l’administrateur du serveur.', // 4bec7625
        'err.PROGRAM_VIRUS_SCAN.restart': 'Le choix est enregistré et en vigueur sur le serveur, mais le programme n’a pas pu être redémarré ; il ne connaît donc pas encore la modification. Redémarrez-le avec son propre bouton.', // e9e6b5f2
    },
    saveWords: {
        'pendingOne': '1 modification non enregistrée. Rien ne change tant que vous ne cliquez pas sur « Enregistrer ».', // 8580bb2b
        'pending': '{n} {n|one=modification non enregistrée|other=modifications non enregistrées}. Rien ne change tant que vous ne cliquez pas sur « Enregistrer ».', // 87b5907e
        'pendingSome': 'Modifications non enregistrées. Rien ne change tant que vous ne cliquez pas sur « Enregistrer ».', // 108687e4
        'save': 'Enregistrer', // 1509f561
        'saving': 'Enregistrement…', // 23e39291
        'savingNow': 'Vos modifications sont en cours d’enregistrement.', // 37ad52ca
        'discard': 'Abandonner', // eb1a70e3
        'changed': 'Modifié', // 2a6141e4
        'changedFrom': 'Modifié : {from} → {to}', // a1f10ea6
        'on': 'activé', // b8d31e85
        'off': 'désactivé', // b4dc66dd
        'moved': 'Ceci a été modifié sur le serveur pendant votre saisie ; la valeur est maintenant {value}. « Enregistrer » la remplace par votre choix.', // 6d33cc0f
        'takeServer': 'Utiliser la valeur du serveur', // c4bf04dd
        'stale': '« Enregistrer » est désactivé jusqu’à ce que les paramètres soient relus.', // b1e07744
        'unknown': 'La connexion a été coupée avant l’arrivée de la réponse ; on ne sait donc pas si l’enregistrement a eu lieu. Rien n’a été envoyé une seconde fois et vos modifications sont toujours là. Vérifiez les paramètres actuels avant d’enregistrer à nouveau.', // 97debf4c
        'leaveTitle': 'Quitter sans enregistrer ?', // 2190d03a
        'leaveLostOne': '1 modification non enregistrée sur cette page', // be11e09b
        'leaveLost': '{n} {n|one=modification non enregistrée|other=modifications non enregistrées} sur cette page', // 776e6cad
        'leaveLostSome': 'Les modifications non enregistrées de cette page', // 61cc39cb
        'leaveKept': 'Tout ce qui est sur le serveur reste tel quel ; rien n’est enregistré.', // f1079493
        'leave': 'Quitter sans enregistrer', // b732dc57
        'stay': 'Rester sur cette page', // 3fcb2a5c
        'partTitle': 'Fermer sans enregistrer ?', // e30d18d0
        'partLostOne': 'Cette partie contient 1 modification non enregistrée', // 22e2db6d
        'partLost': 'Cette partie contient {n} {n|one=modification non enregistrée|other=modifications non enregistrées}', // 83d4b6b1
        'partLostSome': 'Cette partie contient des modifications non enregistrées', // ea18b752
        'partClose': 'Fermer sans enregistrer', // bb5e6ee5
        'partStay': 'Laisser ouvert', // 0575b4ad
        'lostMark': 'Perdu :', // 6ae8c5bd
        'keptMark': 'Conservé :', // 53098cd0
    },
    serverMaintenance: {
        'mclock.title': 'Heure du serveur', // c481efea
        'mclock.desc': 'L’heure que tient ce serveur, son fuseau horaire et si un service de temps la garde exacte. Les certificats, la messagerie et les tâches planifiées en dépendent.', // bb4ff2b9
        'mclock.checking': 'Lecture de l’horloge du serveur…', // 5e3a34f0
        'mclock.failed': 'L’horloge du serveur n’a pas pu être lue ; rien n’est donc affiché. Rien n’a été modifié.', // 9f6014d5
        'mclock.again': 'Relire', // d8cb92fa
        'mclock.now': 'Heure du serveur : {time}', // ed117d57
        'mclock.zone': 'Fuseau horaire : {zone} (UTC{offset})', // 065dc8b8
        'mclock.zoneUnknown': 'Fuseau horaire : non nommé par le système (UTC{offset})', // d5e19bec
        'mclock.booted': 'En fonctionnement depuis {time}', // 867f6785
        'mclock.synced': 'L’horloge est synchronisée par un service de temps.', // 212c2325
        'mclock.notSynced': 'Aucun service de temps ne garde cette horloge exacte ; elle peut donc dériver. Des certificats peuvent alors échouer (« pas encore valide ») et des e-mails être refusés. Vous, l’administrateur : activez la synchronisation de l’heure depuis un terminal avec `sudo timedatectl set-ntp true` ; `timedatectl` affiche ensuite « System clock synchronized: yes » en quelques minutes.', // 17941319
        'mclock.syncUnknown': 'Il n’a pas été possible de lire si un service de temps garde cette horloge exacte. Vérifiez-le depuis un terminal avec `timedatectl`.', // 666e5d36
        'mclock.zoneHint': 'Le fuseau horaire se change depuis un terminal avec `sudo timedatectl set-timezone <Region/City>` ; rien de ce qui fonctionne sur le serveur ne dépend du panneau pour cela.', // 4eb9e05c
        'mproc.title': 'Processus les plus actifs', // b926f1d2
        'mproc.desc': 'Les {n} processus qui ont utilisé le plus de temps de processeur pendant une seconde, et les {n} qui utilisent le plus de mémoire, relevés à l’instant. Seuls le nom du programme et son utilisateur sont affichés, jamais sa ligne de commande.', // b4b84f51
        'mproc.checking': 'Mesure des processus pendant une seconde…', // f6d30a5f
        'mproc.failed': 'Les processus n’ont pas pu être lus ; aucun n’est donc affiché. Rien n’a été modifié.', // 48d918d9
        'mproc.again': 'Mesurer à nouveau', // 31794226
        'mproc.byCPU': 'Par processeur', // 10690385
        'mproc.byMemory': 'Par mémoire', // abd3427b
        'mproc.cpu': '{value} % de processeur', // b6939d7f
        'mproc.total': '{n} processus {n|one=s’exécute|other=s’exécutent} sur ce serveur ({cpus} {cpus|one=processeur|other=processeurs}).', // d1db1969
        'mproc.hidden': 'Ce serveur cache au panneau les processus des autres utilisateurs (l’option hidepid de /proc) ; une liste ne montrerait donc ici que ceux du panneau. Vous, l’administrateur : consultez-les depuis un terminal avec `sudo top` ou `ps aux --sort=-%cpu | head -20`.', // 87a89c01
        'mproc.empty': 'Aucun processus n’a utilisé le processeur pendant cette seconde.', // e58d84e7
        'mproc.colName': 'Programme', // 90920d93
        'mproc.colUser': 'Utilisateur', // b512d97e
        'mproc.colValue': 'Utilisation', // c36d819e
        'mproc.noKill': 'Pour arrêter un processus, redémarrez son service sur la page Composants, ou utilisez `sudo kill <PID>` depuis un terminal.', // fc9c58ce
        'mreboot.title': 'Redémarrer le serveur', // 976274f6
        'mreboot.desc': 'Redémarre le système d’exploitation, par exemple après une mise à jour du noyau. Tous les sites, boîtes mail, bases de données et ce panneau s’arrêtent une minute ou deux et redémarrent d’eux-mêmes.', // f10aa479
        'mreboot.button': 'Redémarrer le serveur…', // eea4f05e
        'mreboot.confirmTitle': 'Redémarrer ce serveur maintenant ?', // 10b2b806
        'mreboot.confirmMessage': 'Tous les sites web, le service de messagerie, les bases de données et ce panneau s’arrêtent une minute ou deux, puis redémarrent d’eux-mêmes.\nLe travail non enregistré dans d’autres sessions ou d’autres onglets du navigateur est perdu.\nLe redémarrage est refusé pendant une mise à jour, une sauvegarde ou une autre modification.', // acb3c3f2
        'mreboot.confirm': 'Redémarrer maintenant', // 09af1002
        'mreboot.progress': 'Redémarrage du serveur', // f3ebc66e
        'mreboot.step.check': 'Vérification qu’aucune mise à jour, sauvegarde ou autre modification n’est en cours', // c658e338
        'mreboot.step.record': 'Inscription du redémarrage dans le journal d’activité', // 912107fd
        'mreboot.step.schedule': 'Demande de redémarrage au serveur', // 5e516676
        'mreboot.step.down': 'Attente de l’arrêt du serveur', // 848388b3
        'mreboot.step.up': 'Attente du redémarrage du serveur', // 94416c06
        'mreboot.step.verify': 'Vérification que le serveur a redémarré', // f93f16fe
        'mreboot.downNote': 'Le serveur arrête ses services maintenant. Personne n’a à intervenir.', // 549a21e1
        'mreboot.upNote': 'De retour dans environ {seconds} s. Personne n’a à intervenir ; cette fenêtre attend.', // 69467838
        'mreboot.upLate': 'Cela prend plus de temps que d’habitude (une vérification du disque ou un démarrage lent peut en être la cause). Personne n’a encore à intervenir ; cette fenêtre continue d’attendre.', // 3ac6e957
        'mreboot.done': 'Le serveur a redémarré et le panneau répond à nouveau (en fonctionnement depuis {time}).', // d736b747
        'mreboot.doneUnverified': 'Le panneau répond à nouveau après s’être arrêté ; le serveur a donc redémarré. Son heure de démarrage n’a pas pu être lue ; reconnectez-vous si cela vous est demandé.', // 0dc6a903
        'mreboot.refused': 'Le serveur n’a pas été redémarré.', // eeae7615
        'mreboot.notRestarted': 'Le serveur n’a pas redémarré : le panneau a continué de répondre et l’heure de démarrage n’a pas changé. Rien d’autre n’a été modifié. Réessayez ; si cela se reproduit, redémarrez depuis un terminal avec `sudo systemctl reboot` et consultez ensuite `sudo journalctl -b -1 -n 50`.', // e07ee54d
        'mreboot.noReturn': 'Le serveur n’a pas répondu depuis {minutes} {minutes|one=minute|other=minutes} ; on ne sait donc pas s’il a redémarré. Vous, le propriétaire : ouvrez la console de ce serveur chez votre hébergeur et regardez ce qu’affiche l’écran (une vérification du disque, une question au démarrage ou un problème de réseau peut le retenir). Cette page fonctionne à nouveau dès que le serveur répond.', // fa8cc418
        'mreboot.lost': 'La réponse à la demande de redémarrage a été perdue ; on ne sait donc pas si le serveur redémarre. Personne n’a encore à intervenir : attendez deux minutes et rechargez cette page ; la carte des redémarrages et l’heure du serveur indiquent quand il a démarré pour la dernière fois.', // 9432febc
        'mcert.title': 'Certificats de ce serveur', // f13d1acc
        'mcert.desc': 'Tous les certificats que ce serveur utilise, ce qui les utilise, quand ils expirent et s’ils se renouvellent d’eux-mêmes. Les certificats Let\'s Encrypt se renouvellent automatiquement.', // 50f9d967
        'mcert.checking': 'Lecture des certificats…', // aed723bf
        'mcert.failed': 'Les certificats n’ont pas pu être lus ; rien n’est donc affiché. Cela ne signifie pas qu’il n’y en a pas. Rien n’a été modifié.', // 7e183773
        'mcert.again': 'Relire', // d8cb92fa
        'mcert.kind.panel': 'Ce panneau', // 07b0bb2d
        'mcert.kind.default_https': 'Serveur HTTPS par défaut', // ad80209b
        'mcert.kind.mail_host': 'Serveur de messagerie', // 2199aa61
        'mcert.source.letsencrypt': 'Let\'s Encrypt', // 3fc77638
        'mcert.source.uploaded': 'Certificat téléversé', // 63aea46e
        'mcert.source.self_signed': 'Auto-signé : les navigateurs affichent un avertissement', // ef1442ce
        'mcert.source.external': 'Configuré en dehors de CelikPanel', // 6083fdae
        'mcert.source.none': 'Aucun certificat', // 66759cc0
        'mcert.source.unknown': 'Non déterminé', // 117adf01
        'mcert.default.reject': 'Aucun certificat n’est présenté : une connexion vers une adresse qu’aucun site ne revendique est refusée.', // 1c8247d7
        'mcert.default.placeholder': 'Un certificat provisoire qui ne nomme aucun site est présenté pour les adresses qu’aucun site ne revendique.', // bb62b35e
        'mcert.state.not_needed': 'Pas encore nécessaire : aucun site n’est servi en HTTPS.', // 11d47358
        'mcert.state.pending': 'Pas encore configuré.', // a833973d
        'mcert.state.failed': 'La dernière tentative de configuration a échoué. La page Serveur web en montre la raison et permet de réessayer.', // e45563ac
        'mcert.state.owner': 'La configuration propre au propriétaire ; CelikPanel la laisse telle quelle.', // 3a25b680
        'mcert.state.unknown': 'N’a pas pu être lu à l’instant. Relisez dans une minute.', // 4cededd7
        'mcert.mail.pending': 'Pas encore de certificat pour {name}. Les logiciels de messagerie peuvent afficher un avertissement jusqu’à son émission.', // cfd1710b
        'mcert.expires': 'Expire le {date} (encore {days} {days|one=jour|other=jours})', // cc8216e9
        'mcert.expired': 'Expiré le {date}', // 5bdf3f58
        'mcert.renew.automatic': 'Se renouvelle automatiquement.', // fe4a3225
        'mcert.renew.manual': 'Renouvelé à la main : mettez le nouveau certificat en place avant l’expiration.', // caf1f87f
        'mcert.renew.off': 'Le renouvellement automatique est désactivé pour ce site ; sa page SSL permet de l’activer.', // 226b1b14
        'mcert.renew.late': 'Il aurait déjà dû être renouvelé. La page SSL du site montre pourquoi il ne l’a pas été et permet de réessayer.', // 7524efc4
        'mcert.renew.soon': 'Il expire bientôt et ne se renouvelle pas de lui-même.', // 015d06bc
        'mcert.usedBy': 'Utilisé par : {list}', // 41e8eacf
        'mcert.use.panel': 'ce panneau', // 525922da
        'mcert.use.default_https': 'les adresses qu’aucun site ne revendique', // 25673a06
        'mcert.use.mail_host': 'la messagerie (IMAP, POP3, SMTP)', // 65806202
        'mcert.use.website': 'le site web', // e4c56ea9
        'mcert.use.mail': 'la messagerie pour mail.{name}', // 05c2e32b
        'mcert.noSites': 'Aucun site web n’a encore de certificat.', // 79b3078c
        'mcert.openSite': 'Ouvrir sa page SSL', // 0fc50a5e
        'mcert.req.title': 'Demandes de certificat (CSR)', // f6ae1e36
        'mcert.req.desc': 'Pour un certificat acheté auprès d’une autorité payante. CelikPanel crée la clé privée sur ce serveur et l’y conserve ; vous envoyez la demande à l’autorité. Les certificats Let\'s Encrypt n’en ont pas besoin.', // 5eadfdff
        'mcert.req.new': 'Créer une demande de certificat…', // 75eac9bf
        'mcert.req.dialogTitle': 'Créer une demande de certificat', // 505b402e
        'mcert.req.names': 'Noms d’hôte, un par ligne', // 5bbd80fa
        'mcert.req.namesHint': 'Le premier nom est le nom commun. Un nom générique s’écrit *.example.com. Au maximum 50.', // 1f416614
        'mcert.req.keyType': 'Type de clé', // 90bb1f8c
        'mcert.req.key.ecdsa-p256': 'ECDSA P-256 (recommandé)', // 86236990
        'mcert.req.key.rsa-2048': 'RSA 2048', // da2ad3c5
        'mcert.req.key.rsa-3072': 'RSA 3072', // b8808169
        'mcert.req.key.rsa-4096': 'RSA 4096 (prend quelques secondes)', // df6916f3
        'mcert.req.make': 'Créer la demande', // 12fb35a1
        'mcert.req.close': 'Fermer', // 7d9eb7ac
        'mcert.req.made': 'La demande est prête. Copiez-la ou téléchargez-la, puis envoyez-la à l’autorité de certification.', // ac7cb472
        'mcert.req.copy': 'Copier', // e21f935f
        'mcert.req.copied': 'Copié.', // d249818e
        'mcert.req.copyFailed': 'Le navigateur n’a pas autorisé la copie ; sélectionnez le texte et copiez-le.', // d3dd0db9
        'mcert.req.download': 'Télécharger .csr', // 019a3098
        'mcert.req.keyKept': 'La clé privée reste sur ce serveur dans un fichier que seul root peut lire ({path}). Elle n’est jamais affichée dans le panneau.', // de0efe95
        'mcert.req.installLater': 'Quand l’autorité envoie le certificat, utilisez « Installer le certificat émis » : le panneau vérifie qu’il correspond à la clé de cette demande et l’installe sur le site, avec la clé qui ne quitte jamais ce serveur.', // 58b75276
        'mcert.req.install': 'Installer le certificat émis…', // f4822e66
        'mcert.inst.title': 'Installer le certificat émis pour {name}', // af3cd368
        'mcert.inst.intro': 'Collez le certificat envoyé par l’autorité (PEM, commençant par -----BEGIN CERTIFICATE-----). Si des certificats intermédiaires l’accompagnaient, collez-les en dessous. Ne collez jamais de clé privée : la clé de cette demande est déjà sur ce serveur.', // 12b65743
        'mcert.inst.cert': 'Certificat (et chaîne)', // 163fd64e
        'mcert.inst.file': 'Ou le lire depuis un fichier', // 1a3c64c5
        'mcert.inst.site': 'Site concerné', // 0e91140c
        'mcert.inst.sitesChecking': 'Lecture des sites…', // 623c7e86
        'mcert.inst.sitesFailed': 'Les sites n’ont pas pu être lus ; aucun ne peut donc être choisi. Fermez la fenêtre et réessayez.', // 1b144b43
        'mcert.inst.noSites': 'Il n’y a pas encore de site. Ajoutez d’abord le site, puis installez le certificat.', // 1190ed8d
        'mcert.inst.panelMail': 'Le certificat propre au panneau et celui du serveur de messagerie se renouvellent automatiquement avec Let’s Encrypt ; un certificat acheté va donc sur son site ; la messagerie de ce domaine l’utilise ensuite aussi.', // 1d23a05e
        'mcert.inst.next': 'Continuer', // 31fbef16
        'mcert.inst.confirmTitle': 'L’installer sur {site} ?', // 728fa697
        'mcert.inst.confirmMessage': 'Le panneau vérifie d’abord que le certificat a été émis pour la clé de cette demande, qu’il est valide maintenant et qu’il couvre tous les noms de la demande ; sinon, rien ne change. Il remplace ensuite le certificat de {site}, recharge le serveur web et met à jour la messagerie du domaine. La clé privée ne quitte jamais ce serveur.', // 626081ad
        'mcert.inst.confirm': 'Installer', // 569ca49f
        'mcert.inst.progress': 'Installation du certificat sur {site}', // 6ba6fcd2
        'mcert.inst.done': 'Le certificat est installé et utilisé sur {site}.', // b117f454
        'mcert.inst.failed': 'Le certificat n’a pas été installé.', // 53500ca4
        'mcert.req.failed': 'La demande n’a pas pu être créée.', // b09de666
        'mcert.req.none': 'Aucune demande n’attend son certificat.', // ad30e7bc
        'mcert.req.created': 'Créée le {date} · {key}', // a45b1437
        'mcert.req.fingerprint': 'Clé publique SHA-256 : {value}', // fd21c0bf
        'mcert.req.show': 'Afficher la demande', // 04bebfe3
        'mcert.req.hide': 'Masquer la demande', // ca9b64f1
        'mcert.req.discard': 'Supprimer…', // b163bbda
        'mcert.req.discardTitle': 'Supprimer la demande pour {name} ?', // 11d7839a
        'mcert.req.discardMessage': 'Sa clé privée est supprimée de ce serveur ; un certificat émis pour cette demande ne peut donc plus être utilisé. Cette action est irréversible.', // baf3d910
        'mcert.req.discardConfirm': 'Supprimer', // eb1a70e3
        'mcert.req.discarding': 'Suppression de la demande', // 657743b6
        'mcert.req.discarded': 'La demande et sa clé ont été supprimées.', // c1ebd366
        'mcert.req.lost': 'Aucune réponse n’est revenue ; on ne sait donc pas si cela a été fait. Rien n’a été renvoyé ; la liste est relue et montre ce que contient le serveur.', // 6a40437d
        'mcert.req.discardFailed': 'La demande n’a pas pu être supprimée.', // 6c7fa83c
    },
    setupDNS: {
        'setup.blocker.mailEnrollmentBusy': 'Le renouvellement du certificat de messagerie est en cours. Attendez qu’il se termine, puis vérifiez à nouveau ce plan de configuration.', // 00e8eee0
        'setup.blocker.mailEnrollment': 'Le renouvellement indépendant du certificat de messagerie n’a pas pu être vérifié. L’administrateur doit contrôler le service de renouvellement, les réglages du minuteur et la concordance des versions du panneau et de l’agent, puis vérifier à nouveau le plan.', // 5d50c394
        'setup.infrastructure.peerMailOwnName': 'Le nom d’hôte de messagerie du serveur associé doit être son propre nom. Il ne peut pas être le nom du panneau, de la messagerie ou du serveur de noms de ce serveur, ni la zone elle-même. Corrigez le nom, puis vérifiez à nouveau le plan.', // 78e9b678
        'setup.infrastructure.peerMailOutsideZone': 'Le nom d’hôte de messagerie du serveur associé doit se terminer par la zone DNS en préparation. Corrigez le nom, ou laissez-le vide et ajoutez l’enregistrement là où ce nom est géré, puis vérifiez à nouveau le plan.', // c68d814f
        'setup.infrastructure.reviewTitle': 'Enregistrements DNS de l’adresse du serveur', // c4facfec
        'setup.infrastructure.reviewHelp': 'Ce sont des enregistrements d’infrastructure pour cette configuration. Les enregistrements concordants sont conservés ; les ajouts sont affichés ci-dessous. Les sites web, les boîtes mail et les autres enregistrements DNS existants sont conservés. Un conflit avec des modifications du propriétaire demande une nouvelle vérification.', // 4d21edec
        'setup.infrastructure.recordName': 'Nom', // dcd1d522
        'setup.infrastructure.recordType': 'Type', // baaddf70
        'setup.infrastructure.recordValue': 'Valeur', // 8e37953d
        'setup.infrastructure.recordAction': 'Action', // 64cff131
        'setup.infrastructure.keep': 'Garder', // 183f00f4
        'setup.infrastructure.add': 'Ajouter', // 9fd728c6
        'setup.infrastructure.delegation': 'Auprès de votre bureau d’enregistrement, déléguez cette zone aux serveurs de noms vérifiés et définissez leurs adresses d’hôte (glue) si nécessaire. La configuration initiale ne modifie pas les paramètres du bureau d’enregistrement. Le serveur DNS secondaire doit servir sa copie transférée avant que cette paire DNS puisse être déclarée prête.', // 63de9473
        'setup.infrastructure.accessRequired': 'L’enregistrement DNS public requis n’a pas été vérifié. Suivez les instructions ci-dessus sur l’enregistrement et la gestion du DNS ; les demandes de certificat attendent ce contrôle.', // 07ec686f
        'setup.infrastructure.accessMismatch': 'Le DNS public a renvoyé une adresse qui ne correspond pas à ce serveur. Corrigez les enregistrements A/AAAA concernés là où ils sont gérés, puis laissez la configuration les vérifier à nouveau.', // 26d09e05
        'setup.infrastructure.primaryRequired': 'Le serveur DNS principal n’est pas prêt pour ce serveur DNS secondaire. Préparez le serveur DNS principal et ses autorisations de transfert ; la configuration vérifiera à nouveau la même condition.', // e38062e7
        'setup.infrastructure.unknown': 'Le résultat de la publication DNS n’est pas encore connu. CelikPanel vérifie l’opération exacte qui a été enregistrée. N’ajoutez pas la zone ailleurs et ne lancez pas une seconde publication pendant cette vérification.', // 61f04da8
        'setup.infrastructure.invalid': 'Vérifiez la zone DNS et les noms d’hôte des serveurs. La zone doit vous appartenir, contenir les adresses de serveur demandées et être servie par ce serveur DNS principal local.', // 27a708a1
        'setup.infrastructure.conflict': 'Des enregistrements DNS existants ou l’appartenance de la zone sont en conflit avec ce plan. Examinez le conflit signalé et préservez les réglages du propriétaire avant de préparer un plan révisé.', // d69ce5a9
        'setup.kind.infrastructure_dns': 'Préparer les enregistrements DNS des adresses du serveur : {target}', // 2da8569c
        'setup.kind.access_dns': 'Vérifier le DNS public avant l’obtention du certificat : {target}', // c4f8a8f6
        'setup.guide.accessDNSPeerPanel': 'Si vous utilisez l’assistant de configuration du serveur DNS principal, indiquez-y le nom d’hôte du panneau de ce serveur comme nom d’hôte du panneau du serveur DNS secondaire.', // 7e21205d
        'setup.guide.accessDNSExternalChecks': 'Vérifiez les réponses A/AAAA publiques et la délégation auprès du fournisseur ou du serveur DNS principal qui gère cette adresse. Conservez les enregistrements existants. Un enregistrement AAAA est facultatif ; s’il existe, il doit pointer vers ce serveur.', // 75315e83
        'setup.guide.accessDNSRecord': 'L’émission du certificat nécessite cet enregistrement A public : {domain} → {ip}.', // 068fe595
        'setup.guide.accessDNSMismatch': 'L’adresse publique observée ne correspond pas à ce serveur. Corrigez les enregistrements A/AAAA concernés ; un enregistrement AAAA est facultatif et doit pointer vers ce serveur s’il existe.', // 61cb16e3
        'setup.guide.accessDNSUnknown': 'L’enregistrement public n’a pas encore été vérifié. Ce résultat ne permet pas à lui seul de dire si l’enregistrement est absent ou si un serveur DNS est injoignable.', // 5a873d36
        'setup.guide.accessDNSSecondary': 'Sur le serveur DNS principal {primary} ({primaryIP}), préparez l’enregistrement requis et autorisez ce serveur DNS secondaire à transférer la zone.', // a8b7cc39
        'setup.guide.peerRecordAsking': 'Ce serveur demande cet enregistrement au serveur DNS principal {primary} par la connexion DNS autorisée. Le serveur DNS principal l’ajoute à sa zone et l’enregistrement atteint le DNS public par transfert de zone ; cette page se met à jour d’elle-même.', // 2ae25c2d
        'setup.guide.peerRecordApplied': 'Le serveur DNS principal {primary} a créé cet enregistrement dans {zone} à la demande de ce serveur. Vous n’avez rien de plus à faire : il se propage maintenant dans le DNS public par le transfert de zone et les caches des résolveurs, ce qui peut prendre quelques minutes, et ce contrôle réussit de lui-même dès que l’enregistrement est visible.', // ec3f663f
        'setup.guide.peerRecordPresent': 'Le serveur DNS principal {primary} a déjà cet enregistrement dans {zone}. Vous n’avez rien de plus à faire : ce contrôle réussit de lui-même dès que le DNS public répond avec lui, ce qui peut prendre quelques minutes, le temps que les caches des résolveurs expirent.', // 1c6f33e7
        'setup.guide.peerRecordRefused.REMOTE_DNS_HOST_RECORD_CONFLICT': 'Le serveur DNS principal {primary} n’a pas créé cet enregistrement : un autre enregistrement y utilise déjà ce nom, et le serveur DNS principal conserve les enregistrements du propriétaire. Vérifiez cet enregistrement sur le serveur DNS principal (Domaines, « Nom de ce serveur ») et corrigez-le, ou ajoutez celui-ci à la main.', // a5860d81
        'setup.guide.peerRecordRefused.REMOTE_DNS_HOST_RECORD_OUTSIDE_ZONE': 'Le serveur DNS principal {primary} n’a pas créé cet enregistrement : le nom ne se trouve pas dans une zone préparée là-bas par la configuration du serveur. Ajoutez l’enregistrement là où ce nom est géré, sur le serveur DNS principal ou auprès de votre fournisseur DNS.', // d2022734
        'setup.guide.peerRecordRefused.REMOTE_DNS_HOST_RECORD_ADDRESS': 'Le serveur DNS principal {primary} n’a pas créé cet enregistrement : l’adresse n’est pas celle de ce serveur telle que la connaissent les paramètres DNS du serveur DNS principal. Vérifiez les adresses de la paire DNS sur les deux serveurs, ou ajoutez l’enregistrement à la main.', // 5f86babe
        'setup.guide.peerRecordRefused.REMOTE_DNS_HOST_RECORD_ZONE_REVIEW': 'Le serveur DNS principal {primary} n’a pas créé cet enregistrement et n’a rien modifié : sa zone pour ce nom ne peut pas recevoir d’enregistrements de ce serveur en ce moment (par exemple, elle est signée avec DNSSEC, ou ce serveur-là ne peut pas confirmer que la zone est la sienne). Sur le serveur DNS principal, vérifiez cette zone dans Domaines, ou ajoutez cet enregistrement à la main.', // 1463556c
        'setup.guide.peerRecordRefused.other': 'Le serveur DNS principal {primary} n’a pas créé cet enregistrement. Ajoutez-le à la main sur le serveur DNS principal ou auprès de votre fournisseur DNS.', // ddf567fb
        'setup.guide.peerRecordUnsupported': 'Le serveur DNS principal {primary} n’accepte pas les demandes d’enregistrement de ce serveur : il utilise une version plus ancienne, ou la connexion DNS y a été révoquée. Ajoutez l’enregistrement à la main sur le serveur DNS principal ou auprès de votre fournisseur DNS.', // 6e92180f
        'setup.guide.peerRecordUnknown': 'La demande envoyée au serveur DNS principal {primary} pour cet enregistrement n’a pas encore reçu de réponse ; ce n’est pas un échec. Ce serveur la renouvelle de lui-même, au maximum toutes les deux minutes. Si le serveur DNS principal reste injoignable, ajoutez l’enregistrement à la main.', // 9115f030
        'setup.guide.peerRecordNoChannel': 'Ce serveur n’a pas de connexion DNS autorisée vers le serveur DNS principal {primary} ; l’enregistrement n’est donc pas demandé automatiquement. Ajoutez-le à la main.', // 98b50cb8
        'setup.guide.accessDNSPrepared': 'La configuration dispose d’un plan d’enregistrements vérifié pour {zone}. Vérifiez que le bureau d’enregistrement la délègue à {primary} et {secondary}, avec les adresses d’hôte (glue) correspondantes, et que les deux serveurs DNS répondent pour la zone.', // 56f9edd0
        'setup.guide.accessDNSProvider': 'Créez ou corrigez cet enregistrement auprès du fournisseur DNS ou sur le serveur DNS principal qui le gère. Vous n’avez pas besoin de créer un site web dans Domaines.', // 3171fc72
        'setup.guide.accessDNSChecks': 'Pour les deux serveurs faisant autorité, vérifiez l’accès DNS sur TCP/UDP 53, la délégation, la concordance des enregistrements A/AAAA et le contenu de la zone transférée. Les enregistrements existants doivent être conservés ; l’absence d’enregistrement AAAA n’oblige pas à ajouter IPv6.', // 4e209450
        'setup.guide.accessDNSResume': 'Cette condition est vérifiée automatiquement. Une fois remplie, la même configuration continue. Pour changer les noms ou les adresses vérifiés, utilisez « Modifier le plan » ci-dessous.', // 456a1769
        'setup.guide.infrastructureDNS': 'Préparation des enregistrements d’infrastructure vérifiés dans {zone}. Les enregistrements concordants déjà présents sont conservés ; aucun site web ni aucune boîte mail de client n’est créé.', // 056a4ca2
        'setup.guide.infrastructureDNSWaiting': 'La publication DNS attend le service DNS nécessaire ou la vérification par le serveur associé. Examinez la condition signalée avant de modifier des enregistrements existants.', // fdf94828
        'setup.guide.infrastructureDNSPeer': 'Si le serveur DNS secondaire {peer} ({peerIP}) n’a pas été configuré, lancez sa configuration DNS maintenant. S’il l’est déjà, vérifiez sa relation de transfert et sa connectivité DNS.', // ab019d65
        'setup.guide.primaryDNSWaiting': 'Ce serveur DNS secondaire attend le serveur DNS principal {primary} ({primaryIP}). Lancez ou terminez la configuration DNS du serveur DNS principal et autorisez ce serveur DNS secondaire à transférer ses zones. Il n’est pas nécessaire que toute la configuration d’hébergement du serveur DNS principal soit d’abord terminée.', // 05bb3cfc
        'setup.mailChoice.loading': 'Chargement de la question sur le serveur de messagerie…', // d3c57810
        'setup.mailChoice.loadFailed': 'Cette partie de la page, la question sur le serveur de messagerie, n’a pas pu être chargée. Rien n’a été modifié. Cliquez sur « Réessayer » ; vous pouvez aussi retirer Exim vous-même dans un terminal avec la commande ci-dessous, et le reste de la configuration fonctionne comme d’habitude.', // ccd287c8
    },
    setupMailChoice: {
        'setup.mailChoice.title': 'Ce serveur est arrivé avec Exim, un serveur de messagerie. Quel serveur de messagerie doit-il utiliser ?', // 32ed4d0f
        'setup.mailChoice.postfix': 'Postfix (recommandé)', // 8b95bf18
        'setup.mailChoice.postfixHelp': 'Exim est retiré, et cette configuration met en place la messagerie avec Postfix.', // 080d1739
        'setup.mailChoice.remove': 'Retirer Exim…', // 25011b39
        'setup.mailChoice.keep': 'Garder Exim', // 21cf21a4
        'setup.mailChoice.keepHelp': 'Exim reste exactement tel quel et c’est toujours vous qui le gérez. CelikPanel ne met pas en place la messagerie sur ce serveur. Vous pourrez changer cela plus tard dans Composants.', // 18f96d47
        'setup.mailChoice.terminal': 'Le retirer vous-même dans un terminal', // 4a7ac8c6
        'setup.mailChoice.pending': 'On ne sait pas encore comment le dernier retrait d’Exim s’est terminé. Cette page continue de vérifier d’elle-même ; vous n’avez pas besoin de la recharger.', // 66fbb940
        'setup.mailChoice.confirmTitle': 'Retirer Exim ?', // 6b6f69b3
        'setup.mailChoice.confirmIntro': 'CelikPanel ne retire Exim que si vous le confirmez ici. Voici ce que ce retrait supprime :', // f204c12d
        'setup.mailChoice.stays': 'Le compte système Debian-exim, créé par les paquets d’Exim, reste sur le serveur.', // 5c77715f
        'setup.mailChoice.after': 'Ensuite, la messagerie peut être choisie, et cette configuration la met en place avec Postfix.', // 06915d0f
        'setup.mailChoice.refused': 'CelikPanel ne peut pas retirer Exim d’ici : quelque chose sur ce serveur en a encore besoin, ou le gestionnaire de paquets retirerait plus qu’Exim. Rien n’a été modifié. Retirez-le vous-même dans un terminal (la commande est sous la question) ; cette page constate d’elle-même qu’il a disparu.', // f3c58677
        'setup.mailChoice.refusedInstalls': 'Le retrait d’Exim amènerait le gestionnaire de paquets à installer {packages}, car {needers}, présent sur ce serveur, a besoin d’un serveur de messagerie. Un retrait n’installe jamais rien ; CelikPanel le refuse donc. Rien n’a été modifié.', // ed9c62f0
        'setup.mailChoice.refusedInstallsNext': 'Qui doit agir : vous, le propriétaire du serveur. Étape suivante : si vous n’avez pas besoin de {needers}, retirez-le vous-même dans un terminal avec cette commande (le gestionnaire de paquets affiche ce qu’il retire et demande d’abord votre accord), puis cliquez à nouveau sur « Retirer Exim… ». Ou gardez Exim : rien ne change.', // 68f440b8
        'setup.mailChoice.refusedInstallsUnknown': 'Le retrait d’Exim amènerait le gestionnaire de paquets à installer {packages} pour le remplacer. Un retrait n’installe jamais rien ; CelikPanel le refuse donc. Rien n’a été modifié. Qui doit agir : vous, le propriétaire du serveur. Étape suivante : trouvez quel paquet installé a besoin d’un serveur de messagerie, retirez-le vous-même dans un terminal, puis cliquez à nouveau sur « Retirer Exim… ». Ou gardez Exim : rien ne change.', // 3cefa530
        'setup.mailChoice.refusedInstallsNow': 'Le gestionnaire de paquets installerait maintenant {packages}, et un retrait n’installe jamais rien ; rien n’a donc été modifié. La fenêtre s’ouvre à nouveau et indique pourquoi et ce que vous pouvez faire.', // 0939409d
        'setup.mailChoice.refusedOthers': 'Rien n’a été modifié. Qui doit agir : vous, le propriétaire du serveur. Étape suivante : décidez d’abord du sort de ces paquets. Soit vous les retirez vous-même dans un terminal, puis vous cliquez à nouveau sur « Retirer Exim… » ; soit vous retirez Exim vous-même avec la commande sous la question (le gestionnaire de paquets affiche alors aussi ces paquets et demande votre accord avant de les retirer). Cette page constate d’elle-même qu’Exim a disparu.', // b1c79de3
        'setup.mailChoice.confirm': 'Retirer Exim', // e1a17cda
        'setup.mailChoice.progress': 'Retrait d’Exim', // 6f978520
        'setup.mailChoice.step.check': 'Vérification qu’Exim peut être retiré', // e32c91f6
        'setup.mailChoice.step.remove': 'Retrait des paquets d’Exim et de son dossier de paramètres', // 465453ec
        'setup.mailChoice.step.removeNote': 'Cela prend généralement moins d’une minute. Vous n’avez rien à faire.', // 1f1c5112
        'setup.mailChoice.step.firewall': 'Mise à jour du pare-feu', // e1490134
        'setup.mailChoice.step.refresh': 'Relecture des programmes de ce serveur', // 94550a57
        'setup.mailChoice.done': 'Exim a été retiré. Cette page relit maintenant les programmes du serveur ; dès qu’ils montrent que rien d’autre n’occupe la place du serveur de messagerie, la messagerie est choisie, et cette configuration la met en place avec Postfix.', // 30c98855
        'setup.mailChoice.doneAlso': 'Retiré en même temps, comme vous l’avez confirmé : {packages}.', // 520ae824
        'setup.mailChoice.doneRemoved': 'Paquets retirés : {packages}.', // 369bf255
        'setup.mailChoice.doneKept': 'Une copie de {n} {n|one=fichier|other=fichiers} que vous aviez dans les paramètres des paquets retirés se trouve dans {dir}, que seul root peut lire.', // 0d590994
        'setup.mailChoice.keptTitle': 'Conservé', // c159e746
        'setup.mailChoice.refusedNow': 'Exim n’a pas été retiré.', // d6d356f9
        'setup.mailChoice.blockedNext': 'Rien n’a été modifié. Qui doit agir : vous, le propriétaire du serveur. Étape suivante : faites ce qu’indique la raison, puis cliquez à nouveau sur « Retirer Exim… », ou retirez Exim vous-même dans un terminal. La configuration continue d’elle-même une fois Exim disparu.', // d560705e
        'setup.mailChoice.unknown': 'La connexion au panneau a été perdue pendant le retrait d’Exim, et son issue n’a pas encore pu être lue. Rien n’a été renvoyé. Qui doit agir : personne pour l’instant. Cette page continue de vérifier et ne propose à nouveau le retrait qu’une fois l’issue de celui-ci connue.', // c649f414
        'setup.mailChoice.busy': 'Un autre programme utilise le gestionnaire de paquets en ce moment (par exemple la recherche de mises à jour du panneau ou une installation) ; ce que retirerait le retrait d’Exim n’a donc pas encore pu être vérifié. Rien n’a été modifié. Vous n’avez rien à faire : cette fenêtre vérifie à nouveau d’elle-même toutes les quelques secondes.', // 819648ff
        'setup.mailChoice.held': 'Une autre modification est en cours sur ce serveur (par exemple dans Composants) ; ses programmes n’ont donc pas pu être relus à l’instant. Rien n’a été modifié. Qui doit agir : personne ; une fois cette modification terminée, cliquez sur « Réessayer ».', // ce8d18e1
        'setup.mailChoice.alsoBsdMailx': 'Avec cette même confirmation, le retrait emporte aussi bsd-mailx. Ce paquet donne au terminal sa commande mail et a besoin d’un serveur de messagerie sur ce serveur ; il part donc avec Exim (sinon, le gestionnaire de paquets le garderait en installant un autre serveur de messagerie). Si vous avez modifié son fichier de paramètres /etc/mail.rc, une copie en est d’abord conservée au même endroit. Une fois Postfix en place, vous pouvez le réinstaller avec cette commande :', // 81ea3974
        'setup.mailChoice.alsoUnused': 'La liste contient aussi {packages}. Ces paquets ont été installés automatiquement, uniquement pour ceux qui sont retirés ici, et rien d’autre sur ce serveur ne les utilise ; le gestionnaire de paquets les retire donc aussi.', // b4888b3b
        'setup.mailChoice.after.firewall': 'Exim a été retiré. Le pare-feu n’a ensuite pas pu être mis à jour ; il autorise donc peut-être encore les ports qu’Exim utilisait. Qui doit agir : vous, le propriétaire du serveur. Étape suivante : ouvrez Composants et vérifiez-y le pare-feu avant de continuer. Cette page relit d’elle-même les programmes du serveur.', // 7652748c
        'setup.mailChoice.after.mailFilter': 'Exim a été retiré. Les filtres de messagerie n’ont ensuite pas pu être reconnectés. Qui doit agir : vous, le propriétaire du serveur. Étape suivante : ouvrez Composants et vérifiez-y la circulation des e-mails avant de continuer. Cette page relit d’elle-même les programmes du serveur.', // 9b0f788b
        'setup.mailChoice.after.refresh': 'Le retrait d’Exim a modifié le serveur, mais le panneau n’a pas pu relire les programmes du serveur ; on ne sait donc pas encore si Exim a complètement disparu. Qui doit agir : personne pour l’instant. Cette page les relit d’elle-même ; la question disparaît une fois qu’ils montrent qu’Exim n’est plus là.', // 29411b9a
        'setup.mailChoice.after.partial': 'Exim a été arrêté, mais ses paquets n’ont pas tous pu être retirés. Qui doit agir : vous, le propriétaire du serveur. Étape suivante : retirez Exim vous-même dans un terminal avec la commande sous la question. Cette page constate d’elle-même qu’Exim a disparu.', // b0c3d6d9
        'setup.mailChoice.after.other': 'Le retrait d’Exim a modifié le serveur, mais une étape ultérieure ne s’est pas terminée. Qui doit agir : vous, le propriétaire du serveur. Étape suivante : ouvrez Composants et vérifiez-y Exim. Cette page relit d’elle-même les programmes du serveur.', // 05fb3f64
        'setup.mailChoice.changed': 'Rien n’a été modifié. Ce que retire le retrait d’Exim a changé après l’affichage de la fenêtre (une autre opération sur les paquets a eu lieu, ou un paquet a été installé ou retiré). Qui doit agir : vous. Étape suivante : lisez ce qu’indique maintenant la fenêtre ; elle s’ouvre à nouveau d’elle-même. Ne confirmez que si cela vous convient toujours.', // 0169d43e
        'setup.mailChoice.simFailed': 'Rien n’a été modifié. Le gestionnaire de paquets n’a pas pu montrer ce que retirerait le retrait d’Exim. Qui doit agir : vous, le propriétaire du serveur. Étape suivante : cliquez à nouveau sur « Retirer Exim… » dans une minute. Si l’échec persiste, lancez sur le serveur le contrôle propre au gestionnaire de paquets (apt-get check) et corrigez ce qu’il signale.', // 088764db
        'setup.mailChoice.notConfirmable': 'Rien n’a été modifié. Il a été demandé au retrait d’emporter un paquet que CelikPanel ne retire jamais avec Exim. Qui doit agir : vous. Étape suivante : cliquez à nouveau sur « Retirer Exim… » ; la fenêtre relit ce que le retrait emporte.', // 09a9d49a
        'setup.mailChoice.unknownAnswer': 'La réponse du panneau au sujet du retrait n’est pas arrivée ; on ne sait donc pas encore si Exim a été retiré. Rien n’a été renvoyé. Qui doit agir : personne pour l’instant. Cette page continue de vérifier ce retrait et relit les programmes du serveur ; « Retirer Exim… » reste indisponible jusqu’à ce que son issue soit connue.', // 49ec8e79
        'setup.mailChoice.failedBeforeChange': 'Rien n’a été modifié. Qui doit agir : vous, le propriétaire du serveur. Étape suivante : cliquez à nouveau sur « Retirer Exim… » dans une minute ; en cas de nouvel échec, retirez Exim vous-même dans un terminal avec la commande sous la question.', // 1795fa27
    },
    siteLimitsLane: {
        'slim.event.memory': 'Les programmes ont utilisé toute leur mémoire ({time}) ; le noyau a arrêté un programme {count} fois en tout.', // 51839f86
        'slim.event.tasks': 'Les programmes ont atteint leur limite de processus ({time}) ; de nouveaux processus n’ont pas pu démarrer, {count} fois en tout.', // 24f135b3
        'slim.event.cpu': 'Les programmes ont été ralentis à leur limite de processeur ({time}) ; rien n’a été arrêté.', // eb9dae36
        'slim.event.tasks_peak': 'Les programmes ont atteint leur limite de processus (constaté au relevé de {time}) ; le noyau de ce serveur ne compte ni combien de fois, ni si un nouveau processus a été refusé.', // bf1dd033
        'slim.event.limitThen': 'La limite à ce moment-là : {limit}.', // 3ac99b23
        'slim.place.restarting': 'arrêté : il s’arrête et systemd ne cesse de le redémarrer ; son journal en indique la raison (sudo journalctl -u {name})', // 2968cecd
        'slim.who.bound': 'la valeur par défaut du serveur, qui limite aussi le revendeur (relevée en donnant une limite au revendeur)', // e27d16e0
        'slim.who.boundReseller': 'la valeur par défaut du serveur ; l’administrateur du serveur peut l’augmenter pour vous', // 56c6e702
        'slim.kept.unverified': 'redémarré ; on ne sait pas encore s’il s’exécute à l’endroit où il s’exécutait', // e374d0f9
        'slim.kept.not_answering': 's’exécute à l’endroit où il s’exécutait, mais ne répond plus là où il écoutait auparavant', // 06584e2e
        'slim.kept.look': '{unit} : {state}. Regardez d’abord : sudo systemctl status {name} et son journal, sudo journalctl -u {name}. Ensuite, cliquez sur « Réessayer » : le contrôle est refait et seul un programme qui ne s’exécute pas à l’endroit où il s’exécutait est redémarré.', // b8e87dde
        'slim.kept.runsNoPort': 'Remis à l’endroit où ils s’exécutaient et en cours d’exécution, mais n’écoutant sur aucun port, comme l’indiquait la remise en place précédente : {list}. Si un programme doit répondre sur un port, lisez son propre journal (sudo journalctl -u suivi de son nom).', // 791a510a
        'slim.dbOnUser': 'Utilisateurs de base de données dont la valeur par défaut a été changée sur l’utilisateur lui-même (par le propriétaire du serveur ou par la propre session de l’utilisateur ; CelikPanel ne l’impose pas à nouveau) : {list}.', // 93460247
        'slim.kept.notRunning': '{unit} est arrêté en ce moment : il a été remis à l’endroit où il s’exécutait, avec son fichier précédent, mais n’y a pas redémarré. Lisez son propre journal (sudo journalctl -u {name}), puis cliquez sur « Réessayer » ou démarrez-le sur sa page. Rien d’autre n’a été modifié.', // 7482a9e0
        'slim.move.failedUnit': '{unit} ne s’est pas exécuté sous les limites : {reason}. Son journal en indique la raison : sudo journalctl -u {name}.', // ad538bf6
        'slim.move.back': 'Remis à l’endroit où ils s’exécutaient, à nouveau en cours d’exécution : {list}.', // 0a90c2bf
        'slim.move.backStopped': 'Remis comme ils étaient, arrêtés (ils ne s’exécutaient pas avant le passage) : {list}.', // 12b58511
        'slim.move.backNot': '{unit} : remis en place avec son fichier précédent, mais {reason}. La carte indique que faire.', // 6f9f5063
        'slim.reason.not_running': 'il n’était pas en cours d’exécution {seconds} secondes après son redémarrage', // 3dac061d
        'slim.reason.restarting': 'il n’a cessé de s’arrêter, et systemd de le redémarrer, pendant {seconds} secondes après son redémarrage', // 319fd89c
        'slim.reason.still_starting': 'il était encore en train de démarrer {seconds} secondes après son redémarrage', // 7844fd62
        'slim.reason.not_in_slice': 'il ne s’exécutait pas à sa place {seconds} secondes après son redémarrage', // 563dc96c
        'slim.reason.not_listening': 'il n’a pas répondu à nouveau sur le port {ports} en {seconds} secondes', // 07e01aea
        'slim.reason.not_listening_many': 'il n’a pas répondu à nouveau sur tous ses ports ({ports}) en {seconds} secondes', // 405fecde
        'slim.reason.no_port_many': 'il n’a répondu sur aucun de ses ports ({ports}) en {seconds} secondes', // 7e4c1508
        'slim.reason.restart_failed': 'le système a refusé de le redémarrer', // 8547a5de
        'slim.reason.write_failed': 'son fichier n’a pas pu être écrit', // 0add3895
        'slim.reason.record_failed': 'l’enregistrement du passage n’a pas pu être écrit', // 45cfa205
        'slim.reason.unread': 'l’endroit où il s’exécute n’a pas pu être lu', // f0588ae4
        'slim.reason.ports_unread': 'il n’a pas été possible de lire en {seconds} secondes s’il répond sur un port', // 6b780d9d
        'slim.reason.other': 'pour une raison que cette page ne sait pas nommer ; le journal de l’agent la nomme (sudo journalctl -u celikpanel-agent)', // e99a336a
        'slim.why.another_move': 'Un autre passage sous les limites d’un site est en cours ; rien n’a été modifié. Réessayez quand il est terminé.', // e3019446
        'slim.why.site_busy': 'Le site est en cours de modification (par exemple de suppression) ; rien n’a été déplacé. Relisez sa page dans une minute.', // 7c188c45
        'slim.why.kept_earlier': 'Un passage antérieur n’a pas pu être entièrement annulé ; rien de nouveau n’a donc été déplacé. La carte de ce site nomme chaque programme restant et l’étape suivante.', // 94bcb55e
        'slim.why.unsupported': 'Ce serveur ne peut pas faire respecter les limites d’un site ; rien n’a été déplacé.', // 16d31713
        'slim.why.update_running': 'La mise à jour du panneau est en cours ; rien n’a été déplacé. Une fois la mise à jour terminée, cliquez sur « Réessayer ».', // 0a975f7d
        'slim.why.update_unreadable': 'On ne sait pas si la mise à jour du panneau est en cours : l’un de ses enregistrements n’a pas pu être lu. Rien n’a été déplacé. Le journal de l’agent le nomme (sudo journalctl -u celikpanel-agent). L’enregistrement d’une demande de mise à jour qui ne peut pas être lu prend fin de lui-même au plus tard 31 minutes après sa dernière modification ; le dossier propre à la mise à jour, une fois qu’il peut être lu.', // f7b746e3
        'err.SERVICE_APP.site_limits_update_running': 'La mise à jour du panneau est en cours ; rien n’a été déplacé. Une fois la mise à jour terminée, cliquez sur « Réessayer ».', // 0a975f7d
        'slim.why.other': 'Le passage n’a pas eu lieu ; rien n’a été déplacé. Le journal de l’agent en indique la raison (sudo journalctl -u celikpanel-agent).', // 7218718e
        'limits.preview.sitesStopped.one': 'Les programmes de 1 site utilisent en ce moment plus qu’une limite abaissée. À l’enregistrement, un programme au-dessus de la limite de mémoire est arrêté aussitôt ; à la limite de processus, aucun nouveau processus ne démarre et ceux en cours continuent :', // 29ea55e8
        'limits.preview.part.memory': 'mémoire {used} utilisée, nouvelle limite {limit}', // 2e49bf83
        'limits.preview.part.tasks': '{used} processus, nouvelle limite {limit}', // ded3d6ed
        'limits.preview.more': '+{n} de plus', // 405502ba
        'rights.plan.narrowing.one': '1 compte suit ce forfait. Ce qui est retiré continue de fonctionner là où il est utilisé, mais ne peut plus être choisi. Enregistrer ?', // 1dd0ef3d
        'rights.plan.narrowingReseller.one': '1 revendeur suit ce forfait, avec ses forfaits et ses clients. Ce qui est retiré continue de fonctionner là où il est utilisé, mais ne peut plus être choisi. Enregistrer ?', // 8cfdea9c
        'pnow.site_move_kept.body_tasks_none': 'Les tâches planifiées du site ne s’exécutent pas : leur crontab a été vidée et leurs minuteurs sont désactivés. Elles s’exécutent à nouveau quand l’administrateur clique sur « Réessayer » sur la carte du site. Rien n’est perdu : l’enregistrement de CelikPanel conserve la crontab. Aucun site ne passe sous ses limites tant que ce n’est pas réglé.', // 386bd3ea
        'pnow.site_move_kept.body_tasks_timers': 'Les tâches planifiées du site s’exécutent comme minuteurs sous ses limites ; leur remise dans cron ne s’est pas terminée. L’administrateur clique sur « Réessayer » sur la carte du site. Rien n’est perdu : l’enregistrement de CelikPanel conserve la crontab. Aucun site ne passe sous ses limites tant que ce n’est pas réglé.', // 1f56c282
        'pnow.site_move_kept.body_tasks_cron': 'Les tâches planifiées du site s’exécutent depuis cron, comme avant ; des fichiers de minuteur du site restent, désactivés. L’administrateur clique sur « Réessayer » sur la carte du site : ils sont retirés si la crontab contient les tâches enregistrées du site (la carte indique que faire d’autre). Aucun site ne passe sous ses limites tant que ce n’est pas réglé.', // 4cbfc7f6
        'pnow.site_move_kept.body_stopped': 'Arrêté en ce moment : {other}. Il a été remis à l’endroit où il s’exécutait, avec son fichier précédent, mais n’a pas redémarré. L’administrateur du serveur lit le propre journal du programme (sudo journalctl -u suivi de son nom), puis clique sur « Réessayer » sur la carte du site ou le démarre sur sa page. Rien d’autre n’a été modifié ; aucun site ne passe sous ses limites tant que ce n’est pas réglé.', // bf190a02
        'pnow.site_limits_unapplied.title_one': 'Les nouvelles limites ne s’appliquent pas encore à 1 site', // 8d3adf27
        'pnow.site_limits_unapplied.body_one': 'Après un changement de limites ({domain}), 1 site a toujours ses limites précédentes ({other}). CelikPanel réessaie toutes les heures ; cette ligne disparaît quand tous les sites ont les nouvelles.', // fd719524
        'pnow.site_limits_unapplied.title_unchecked': 'On ne sait pas si les nouvelles limites s’appliquent à tous les sites', // b3d0b82f
        'pnow.site_limits_unapplied.body_unknown': 'Après un changement de limites ({domain}), on ne sait pas si les nouvelles s’appliquent ({unknown}) ; raison : {why}. CelikPanel réessaie toutes les heures ; le journal de l’agent en indique la raison (sudo journalctl -u celikpanel-agent).', // 78e35128
        'pnow.site_limits_unapplied.title_mixed': 'Les nouvelles limites ne s’appliquent pas à tous les sites', // 9c850fb2
        'pnow.site_limits_unapplied.body_mixed': 'Après un changement de limites ({domain}), les limites précédentes valent toujours pour {lacking} ({other}) ; pour {unknown}, on ne sait pas si les nouvelles sont arrivées ({why}). CelikPanel réessaie toutes les heures ; cette ligne disparaît quand tous les sites ont les nouvelles.', // 9406d1f4
        'slim.sites.one': '1 site', // ab62b342
        'slim.sites.many': '{n} {n|one=site|other=sites}', // 54a7deb8
        'slim.applyReason.unchecked': 'ce que retiennent leurs programmes en cours d’exécution n’a pas pu être lu', // 8505e4f7
        'slim.applyReason.kernel_differs': 'le noyau retient toujours les valeurs précédentes', // 2a5ab6dd
        'slim.applyReason.write_failed': 'leur fichier de limites n’a pas pu être écrit', // 1d4ff685
        'slim.applyReason.refused': 'leur fichier de limites a été refusé', // 0e211ead
        'slim.applyReason.out_of_range': 'les limites sont hors de la plage permise', // cfe48935
        'slim.applyReason.agent_unreachable': 'l’agent du panneau n’a pas répondu', // 20837d3a
        'slim.applyReason.agent_refused': 'l’agent du panneau n’a pas pris le changement en compte', // 51a26dff
        'slim.applyReason.other': 'le journal de l’agent en indique la raison : sudo journalctl -u celikpanel-agent', // 8e117a40
        'slim.auto.running': 'Des sites sont en train de passer sous leurs limites ({done} / {total}) — vous n’avez rien à faire.', // 525506ec
        'slim.auto.notMoved': 'Le panneau n’a pas pu faire passer lui-même ce site sous ses limites ; il fonctionne donc toujours en dehors, et aucun nouvel essai n’a lieu automatiquement.', // d54d2d17
        'slim.auto.why.unknown': 'Le panneau ne sait pas comment ce passage s’est terminé (le panneau ou son agent s’est peut-être arrêté entre-temps, ou le serveur n’a pas répondu). Rien n’a été déplacé une seconde fois ; cliquez sur « Réessayer ».', // b7a6b9b9
        'slim.auto.why.kept': 'Son dernier passage ne s’est pas terminé ; il a été réglé depuis, et le site a été laissé tel qu’il est maintenant. Cliquez sur « Réessayer ».', // ae2b29b2
        'slim.auto.why.stayed': 'Ses programmes sont sous ses limites, mais ses tâches planifiées restent dans cron : une ligne y retient toute la crontab, et l’écran Tâches planifiées du site la nomme. Une fois cette ligne changée, cliquez sur « Réessayer ».', // f4b4d26f
        'slim.auto.why.failed': 'Le passage s’est arrêté et le site a été remis comme il était ; rien d’autre n’a été modifié. Le journal de l’agent en indique la raison (sudo journalctl -u celikpanel-agent) ; ensuite, cliquez sur « Réessayer ».', // a17cd200
        'slim.auto.why.waited': 'Le serveur est resté occupé pendant des heures (une autre modification, la mise à jour du panneau ou un autre passage) ; le site n’a donc pas été déplacé ; rien n’a été modifié. Cliquez sur « Réessayer ».', // 67963523
        'slim.auto.why.limits_unread': 'Les limites de ce site n’ont pas pu être lues dans le panneau ; rien n’a donc été modifié. Cliquez sur « Réessayer ».', // fc6479c3
        'slim.auto.putBack': 'Ses tâches planifiées ont été remises dans cron volontairement ; le panneau laisse donc ce site tel quel jusqu’à ce que vous le fassiez à nouveau passer sous ses limites ici.', // f48cffe6
        'pnow.site_auto_move_failed.title': '{domain} n’est pas sous ses limites', // 847a9096
        'pnow.site_auto_move_failed.body': 'Le panneau n’a pas pu faire passer lui-même ce site sous ses limites ; aucun nouvel essai n’a lieu automatiquement. L’administrateur clique sur « Réessayer » une fois réglée la raison ci-dessous.', // ec07d1dd
        'pnow.site_auto_move_failed.action': 'Réessayer', // d8b8392e
        'slim.auto.outside': 'Ce site fonctionne en dehors de ses limites, et le panneau ne l’y fait plus passer de lui-même.', // 44d3cf77
        'slim.auto.why.outside_again': 'Il était sous ses limites et fonctionne à nouveau en dehors ; rien n’a été modifié. Cliquez sur « Réessayer ».', // 9ee75eed
        'slim.auto.why.outside': 'Aucun passage lancé par le panneau n’est en cours pour lui ; rien n’a été modifié. Cliquez sur « Réessayer ».', // 0ce40582
        'slim.auto.why.notFinished': 'Le passage s’est arrêté avant que le site soit sous ses limites et n’a pas signalé sa remise en place ; la carte montre où s’exécute maintenant chaque programme. Le journal de l’agent en indique la raison (sudo journalctl -u celikpanel-agent) ; ensuite, cliquez sur « Réessayer ».', // 8f9a8c23
        'slim.auto.why.programsBack': 'Ses tâches planifiées sont passées sous ses limites, mais ses programmes n’y ont pas démarré et ont été remis à l’endroit où ils s’exécutaient. Le journal de l’agent en indique la raison (sudo journalctl -u celikpanel-agent) ; ensuite, cliquez sur « Réessayer ».', // dbb07218
        'slim.auto.why.tasksRefused': 'Ses tâches planifiées n’ont pas été déplacées et s’exécutent toujours depuis cron, inchangées. Le journal de l’agent en indique la raison (sudo journalctl -u celikpanel-agent) ; ensuite, cliquez sur « Réessayer ».', // e37b5fa5
        'slim.auto.why.record': 'L’enregistrement propre au panneau de ce passage n’a pas pu être lu ou écrit pendant des heures ; le site n’a donc pas été déplacé ; rien n’a été modifié. Le journal du panneau en indique la raison (sudo journalctl -u celikpanel-panel) ; ensuite, cliquez sur « Réessayer ».', // a39c2d18
        'slim.auto.wait.update': 'Des sites attendent de passer sous leurs limites ({done} / {total}) : la mise à jour du panneau est en cours d’installation. Cela continue automatiquement ; vous n’avez rien à faire.', // e4a442a5
        'slim.auto.wait.wanted': 'Des sites attendent de passer sous leurs limites ({done} / {total}) : le panneau les retient pour la mise à jour que vous avez demandée, pendant 30 minutes au maximum à partir de votre demande. Relancez la mise à jour maintenant.', // 00ae3324
        'slim.auto.wait.host': 'Des sites attendent de passer sous leurs limites ({done} / {total}) : une autre modification est en cours sur le serveur. Cela continue automatiquement ; vous n’avez rien à faire.', // 81eedd54
        'slim.auto.wait.move': 'Des sites attendent de passer sous leurs limites ({done} / {total}) : un autre site est en train de passer sous ses limites. Cela continue automatiquement ; vous n’avez rien à faire.', // f05855fc
        'slim.auto.wait.site': 'Des sites attendent de passer sous leurs limites ({done} / {total}) : un site est en cours de modification. Cela continue automatiquement ; vous n’avez rien à faire.', // b6e72262
        'slim.auto.wait.record': 'Des sites attendent de passer sous leurs limites ({done} / {total}) : l’enregistrement propre au panneau de ce passage n’a pas pu être lu ou écrit. Le panneau réessaie de lui-même ; si cela persiste, son journal en indique la raison (sudo journalctl -u celikpanel-panel).', // 4ce68ef3
        'pnow.site_auto_move_failed.body_outside': 'Ce site fonctionne en dehors de ses limites, et le panneau ne l’y fait plus passer de lui-même. L’administrateur clique sur « Réessayer ».', // 42da66cf
        'pnow.site_auto_move_unread.title': 'Des sites ne sont pas encore sous leurs limites : le panneau ne peut pas les lire', // c2dd78ef
        'pnow.site_auto_move_unread.body': 'Depuis une heure, le panneau n’a pas pu lire les sites, car l’agent de CelikPanel n’a pas répondu ; les sites en dehors de leurs limites n’y passent donc pas encore. L’administrateur vérifie l’agent : sudo systemctl status celikpanel-agent, et son journal : sudo journalctl -u celikpanel-agent. Le panneau relit toutes les 10 minutes et continue de lui-même dès qu’il le peut ; cette ligne disparaît alors.', // b535066f
        'pnow.site_auto_move_unread.body_sites': 'Depuis une heure, le panneau n’a pas pu lire sa propre liste de sites ; les sites en dehors de leurs limites n’y passent donc pas encore. L’administrateur lit le journal du panneau : sudo journalctl -u celikpanel-panel. Le panneau relit toutes les 10 minutes et continue de lui-même dès qu’il le peut ; cette ligne disparaît alors.', // 9ebd2966
        'pnow.site_auto_move_unread.action': 'Ouvrir Surveillance', // 19ef7c4d
        'slim.auto.wait.finishing': 'Des sites attendent de passer sous leurs limites ({done} / {total}) : la mise à jour du panneau est installée, mais sa dernière étape, la réactivation du renouvellement automatique des certificats (Certbot), n’est pas terminée. Le serveur refait cette étape de lui-même, jusqu’à trois fois ; les sites passent d’eux-mêmes sous leurs limites une fois qu’elle est faite. Si elle ne se termine pas, l’administrateur lit le journal de récupération, qui indique ce qui l’a arrêtée et comment continuer : sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50.', // 65e315b6
        'slim.auto.wait.build': 'Des sites attendent de passer sous leurs limites ({done} / {total}) : l’agent de CelikPanel fonctionne avec une autre version compilée que le panneau. C’est normal pendant un moment lors de la mise à jour du panneau et cela cesse automatiquement quand elle se termine ; les sites passent ensuite d’eux-mêmes sous leurs limites. Si cela persiste, l’administrateur lit le journal de récupération, qui indique ce qui a arrêté la mise à jour et comment continuer : sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50.', // 0e060c6a
        'slim.auto.why.finishing': 'Le site a attendu des heures avant de pouvoir passer sous ses limites, et la mise à jour du panneau, pourtant installée, n’a toujours pas terminé sa dernière étape : la réactivation du renouvellement automatique des certificats (Certbot). Rien n’a été déplacé. L’administrateur lit le journal de récupération, qui indique ce qui l’a arrêtée et comment continuer : sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50. Une fois cette étape faite, cliquez sur « Réessayer ».', // f8cb2ea4
        'slim.auto.why.build': 'Le site a attendu des heures avant de pouvoir passer sous ses limites, car l’agent de CelikPanel fonctionne avec une autre version compilée que le panneau. Rien n’a été déplacé. Cela cesse normalement automatiquement quand la mise à jour du panneau se termine ; comme cela dure depuis si longtemps, l’administrateur lit le journal de récupération, qui indique ce qui a arrêté la mise à jour et comment continuer : sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50. Ensuite, cliquez sur « Réessayer ».', // 57a97c36
        'slim.why.update_finishing': 'La mise à jour du panneau est installée, mais sa dernière étape, la réactivation du renouvellement automatique des certificats (Certbot), n’est pas terminée ; rien n’a donc été déplacé. Le serveur refait cette étape de lui-même, jusqu’à trois fois ; si elle ne se termine pas, l’administrateur lit le journal de récupération, qui indique ce qui l’a arrêtée et comment continuer : sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50. Une fois qu’elle est faite, cliquez sur « Réessayer ».', // c620de57
        'slim.why.build': 'L’agent de CelikPanel fonctionne avec une autre version compilée que le panneau ; rien n’a donc été déplacé. C’est normal pendant un moment lors de la mise à jour du panneau et cela cesse automatiquement quand elle se termine ; ensuite, cliquez sur « Réessayer ». Si cela persiste, l’administrateur lit le journal de récupération : sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50.', // 04ff06cb
        'pnow.site_auto_move_unread.title_record': 'Des sites ne sont pas encore sous leurs limites : le panneau ne peut pas lire son propre enregistrement des passages', // 79e204e2
        'pnow.site_auto_move_unread.body_record': 'L’enregistrement propre au panneau des passages des sites sous leurs limites (ou des sites dont les tâches ont été remises volontairement dans cron) ne peut pas être lu ; aucun site ne passe donc de lui-même sous ses limites, et les sites en dehors de leurs limites ne sont pas nommés ici un par un. Rien n’a été modifié. L’administrateur lit le journal du panneau : sudo journalctl -u celikpanel-panel. Une fois l’enregistrement lisible, cette ligne disparaît et les sites en dehors de leurs limites sont affichés ici avec « Réessayer ».', // d0b6a784
        'slim.tasksOnly': 'Les tâches planifiées du site sont passées sous ses limites, mais pas ses programmes : {why}', // 7780b50f
        'slim.tasksOnly.another_move': 'un autre passage sous les limites d’un site est en cours. Quand il est terminé, cliquez sur « Réessayer ».', // e451e3d7
        'slim.tasksOnly.site_busy': 'le site est en cours de modification (par exemple de suppression). Relisez sa page dans une minute.', // 66d47474
        'slim.tasksOnly.kept_earlier': 'un passage antérieur n’a pas pu être entièrement annulé. La carte de ce site nomme chaque programme restant et l’étape suivante.', // c3f5406b
        'slim.tasksOnly.unsupported': 'ce serveur ne peut pas faire respecter les limites d’un site.', // d8958d9f
        'slim.tasksOnly.update_running': 'la mise à jour du panneau est en cours. Une fois la mise à jour terminée, cliquez sur « Réessayer ».', // b1e7af41
        'slim.tasksOnly.update_unreadable': 'on ne sait pas si la mise à jour du panneau est en cours, car l’un de ses enregistrements n’a pas pu être lu. Le journal de l’agent le nomme (sudo journalctl -u celikpanel-agent). L’enregistrement d’une demande de mise à jour qui ne peut pas être lu prend fin de lui-même au plus tard 31 minutes après sa dernière modification ; le dossier propre à la mise à jour, une fois qu’il peut être lu. Ensuite, cliquez sur « Réessayer ».', // e0eaddf8
        'slim.tasksOnly.update_finishing': 'la mise à jour du panneau est installée, mais sa dernière étape, la réactivation du renouvellement automatique des certificats (Certbot), n’est pas terminée. Le serveur refait cette étape de lui-même, jusqu’à trois fois ; si elle ne se termine pas, l’administrateur lit le journal de récupération : sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50. Une fois qu’elle est faite, cliquez sur « Réessayer ».', // 00aa0172
        'slim.tasksOnly.build': 'l’agent de CelikPanel fonctionne avec une autre version compilée que le panneau. C’est normal pendant un moment lors de la mise à jour du panneau et cela cesse automatiquement quand elle se termine ; si cela persiste, l’administrateur lit le journal de récupération : sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50. Ensuite, cliquez sur « Réessayer ».', // 7628be4d
        'slim.tasksOnly.other': 'l’agent n’a pas exécuté cette partie. Son journal en indique la raison (sudo journalctl -u celikpanel-agent).', // 50ac3244
        'slim.tasks.recoveryKept': 'Un passage des tâches planifiées du site a été interrompu ({time}). Son enregistrement est conservé et les tâches ne s’exécutent pas en ce moment ; cliquez sur « Réessayer » ci-dessus pour le terminer.', // 6931c397
        'slim.tasks.recoveryKeptOther': 'Un passage des tâches planifiées du site a été interrompu ({time}). Son enregistrement est conservé ; la façon dont les tâches s’exécutent en ce moment est indiquée ci-dessus. Cliquez sur « Réessayer » ci-dessus pour le terminer.', // df03cc0b
    },
    sshPassword: {
        'sshpw.title': 'Connexion SSH par mot de passe', // ef590b48
        'sshpw.desc': 'Indique si l’on peut se connecter à ce serveur en SSH avec un mot de passe, tel que sshd lui-même le signale. Les clés sont bien plus difficiles à deviner ou à voler que les mots de passe.', // 39e69afb
        'sshpw.checking': 'Lecture des paramètres propres à sshd…', // af193a83
        'sshpw.failed': 'Les paramètres de sshd n’ont pas pu être lus ; rien n’est donc affiché. Rien n’a été modifié.', // 1966c9b0
        'sshpw.again': 'Vérifier à nouveau', // fb7099ad
        'sshpw.on': 'La connexion par mot de passe est activée. Quiconque devine ou vole un mot de passe peut se connecter en SSH.', // f01b062b
        'sshpw.off': 'La connexion par mot de passe est désactivée. Seules les clés permettent de se connecter en SSH.', // b9686a15
        'sshpw.partly': 'La connexion par mot de passe est en partie activée : {method} demande encore un mot de passe.', // 15452748
        'sshpw.method.kbd': 'la connexion interactive au clavier', // 178406fa
        'sshpw.unknown': 'On ne sait pas si les mots de passe permettent de se connecter : {detail}. Rien n’a été modifié.', // f831996c
        'sshpw.unsupported': 'Ce serveur n’a pas de serveur OpenSSH que CelikPanel puisse lire ; il n’y a donc rien à afficher ici.', // 9cce3ef2
        'sshpw.decidedBy': 'Décidé par {file}, ligne {line}.', // fc4ecbcb
        'sshpw.decidedDefault': 'Aucun fichier ne le définit ; la valeur par défaut intégrée à sshd s’applique donc.', // e8aa586d
        'sshpw.root.yes': 'root peut aussi se connecter avec un mot de passe.', // 3ac4b70a
        'sshpw.root.key': 'root ne peut se connecter qu’avec une clé.', // 726f6551
        'sshpw.root.no': 'root ne peut pas se connecter en SSH.', // 35acf0b4
        'sshpw.root.forced': 'root ne peut exécuter en SSH que des commandes déterminées.', // 0546073a
        'sshpw.keys': 'Comptes qui peuvent toujours se connecter avec une clé : {list}.', // 036413c4
        'sshpw.keysNone': 'Aucun compte d’administrateur ne peut encore se connecter avec une clé.', // e3aa5a75
        'sshpw.keyCount': '{name} ({n} clé)', // 49fc0b06
        'sshpw.keyCountMany': '{name} ({n} {n|one=clé|other=clés})', // d33a405d
        'sshpw.dropIn.panel': 'Le paramètre de CelikPanel se trouve dans {path}.', // 5445b10d
        'sshpw.turnOff': 'Désactiver la connexion par mot de passe', // ed7d5108
        'sshpw.turnOn': 'Réactiver la connexion par mot de passe', // d5e40d9a
        'sshpw.blocked.include_order': 'Le paramètre de CelikPanel ne serait pas celui qu’utilise sshd, car {detail} est lu en premier. Changez cette ligne vous-même, ou déplacez la ligne « Include /etc/ssh/sshd_config.d/*.conf » de sshd_config au-dessus de ses propres paramètres, puis vérifiez à nouveau.', // 5082c7aa
        'sshpw.blocked.include_orderNone': 'Le paramètre de CelikPanel ne serait pas lu par sshd : sshd_config n’a pas de ligne « Include /etc/ssh/sshd_config.d/*.conf » avant ses propres paramètres. Ajoutez-la vous-même tout en haut, puis vérifiez à nouveau.', // b1ecf220
        'sshpw.blocked.match_block': 'Un bloc Match dans {detail} définit la connexion par mot de passe pour certaines connexions. CelikPanel ne modifie pas les blocs Match ; modifiez-le vous-même, puis vérifiez à nouveau.', // fd37a943
        'sshpw.blocked.no_key_account': 'Désactiver les mots de passe maintenant pourrait bloquer l’accès à tout le monde. Placez votre clé publique dans ~/.ssh/authorized_keys de root ou d’un utilisateur sudo, connectez-vous une fois avec elle, puis vérifiez à nouveau.', // ef077945
        'sshpw.blocked.pubkey_off': 'La connexion par clé est désactivée sur ce serveur (PubkeyAuthentication no). Désactiver aussi les mots de passe bloquerait l’accès à tout le monde.', // 5f1f3c59
        'sshpw.blocked.drop_in_edited': '{detail} a été modifié par quelqu’un d’autre que CelikPanel. CelikPanel le laisse tel quel ; modifiez-le ou supprimez-le vous-même.', // 103b2b3d
        'sshpw.blocked.drop_in_dir_missing': 'Le dossier {detail} n’existe pas ; CelikPanel n’a donc aucun endroit où placer son paramètre.', // c65d4dfa
        'sshpw.blocked.config_unreadable': 'La configuration SSH n’a pas pu être lue en toute sécurité : {detail}. Rien n’a été modifié.', // 96014843
        'sshpw.blocked.other': 'La connexion par mot de passe ne peut pas être désactivée d’ici en ce moment. Rien n’a été modifié.', // e20a3ae9
        'sshpw.confirmTitle': 'Désactiver la connexion SSH par mot de passe ?', // cdfbcc30
        'sshpw.confirmMessage': 'Avant de confirmer :\n1. Gardez la session SSH ouverte en ce moment. Ne la fermez pas.\n2. Ouvrez un NOUVEAU terminal et connectez-vous avec votre clé en tant que {accounts}.\n3. Confirmez ici seulement si cela fonctionne.\n\nCelikPanel ajoute un seul fichier, {path}, le vérifie avec sshd et recharge SSH. Les sessions ouvertes restent ouvertes. Si une étape échoue, CelikPanel annule sa modification.', // dbee0e63
        'sshpw.confirm': 'Désactiver la connexion par mot de passe', // ed7d5108
        'sshpw.progress': 'Désactivation de la connexion SSH par mot de passe', // 8b81a94b
        'sshpw.onConfirmTitle': 'Réactiver la connexion SSH par mot de passe ?', // b11aca68
        'sshpw.onConfirmMessage': 'CelikPanel retire son propre fichier {path}, vérifie la configuration avec sshd et recharge SSH. Vos propres fichiers ne sont pas modifiés.', // b34369ab
        'sshpw.onConfirm': 'Réactiver la connexion par mot de passe', // d5e40d9a
        'sshpw.onProgress': 'Réactivation de la connexion SSH par mot de passe', // 491da9b2
        'sshpw.step.check': 'Vérification que rien d’autre ne modifie le serveur', // 903e1a69
        'sshpw.step.apply': 'Modification du paramètre, vérification avec sshd et rechargement de SSH', // 7c235358
        'sshpw.step.verify': 'Relecture des paramètres de sshd', // c9a60584
        'sshpw.done.off': 'La connexion par mot de passe est désactivée. sshd n’accepte plus que les clés ; vos sessions ouvertes sont restées ouvertes.', // 978a096d
        'sshpw.done.offNextStart': 'La connexion par mot de passe est désactivée. SSH était arrêté ; il utilisera donc le nouveau paramètre quand la prochaine connexion le démarrera.', // 509e11b2
        'sshpw.done.on': 'La connexion par mot de passe est à nouveau activée. Le fichier de CelikPanel a été retiré.', // 54022083
        'sshpw.done.onStillOff': 'Le fichier de CelikPanel a été retiré, mais les mots de passe restent désactivés, car {file} les désactive. Ce fichier est le vôtre ; modifiez-le si vous voulez les mots de passe.', // 002effa0
        'sshpw.done.unchanged': 'Il n’y avait rien à modifier : {state}.', // f7b0f508
        'sshpw.rolledBack': 'Aucune modification n’a été conservée : {reason}{detail}. sshd fonctionne avec les paramètres qu’il avait.', // ac79f6e5
        'sshpw.rollbackFailed': 'Une étape a échoué et l’annulation de la modification aussi : {reason}{detail}. Gardez votre session SSH ouverte et vérifiez le fichier {path} sur le serveur.', // 92f00988
        'sshpw.refused': 'Rien n’a été modifié : {reason}{detail}', // 96fac4fa
        'sshpw.lost': 'La réponse a été perdue ; on ne sait donc pas si la connexion SSH par mot de passe a changé. Gardez votre session SSH actuelle ouverte et cliquez sur « Vérifier à nouveau ».', // 7756cd45
        'sshpw.reason.validate_failed': 'sshd n’a pas accepté la configuration', // 8789ae3f
        'sshpw.reason.not_effective': 'avec le paramètre en place, sshd autorisait toujours les mots de passe, car un autre fichier décide', // 5d70dabb
        'sshpw.reason.reload_failed': 'SSH n’a pas pu être rechargé', // 57f6c9d9
        'sshpw.reason.confirm_failed': 'les paramètres de sshd n’ont pas pu être lus après la modification', // 7a0d378b
        'sshpw.reason.write_failed': 'le fichier du paramètre n’a pas pu être écrit', // 88a8eb9c
        'sshpw.reason.remove_failed': 'le fichier du paramètre n’a pas pu être retiré', // e4e32c4d
        'sshpw.reason.changed': 'le fichier a changé après son affichage sur cette page ; cliquez sur « Vérifier à nouveau »', // e0706c36
        'sshpw.reason.config_invalid': 'sshd n’accepte pas sa configuration actuelle ; CelikPanel n’y a donc rien ajouté', // dbafc3d7
        'sshpw.reason.busy': 'une autre modification est en cours sur le serveur ; réessayez quand elle est terminée', // 9ff94c42
        'sshpw.reason.other': 'le serveur a refusé la modification', // 28deca90
        'sshpw.withoutPanel': 'Sans CelikPanel, la connexion par mot de passe revient quand vous supprimez son fichier et rechargez SSH :', // b7f27b43
    },
    webSettings: {
        'web.title': 'Serveur web', // 1643cf19
        'web.desc': 'Comment nginx sert ce site. Chaque modification est vérifiée par nginx avant d’être utilisée ; si nginx la refuse, les paramètres précédents restent et le site continue de fonctionner.', // d0db5393
        'web.checking': 'Lecture des paramètres du serveur web depuis le serveur…', // 3dc67b18
        'web.unknown': 'Les paramètres du serveur web n’ont pas pu être lus à l’instant. Rien n’a été modifié. Réessayez.', // 3a54ff9f
        'web.unavailable': 'Un site de redirection envoie tous les visiteurs vers sa cible ; il n’a donc pas de paramètres de serveur web.', // d4b3c6c2
        'web.default': 'Par défaut', // 21b111cb
        'web.custom': 'Personnalisé', // 494ca78f
        'web.saved': 'Enregistré. nginx a vérifié les nouveaux paramètres et les utilise maintenant.', // b187e12f
        'web.saveFailed': 'Les paramètres du serveur web n’ont pas été enregistrés.', // 4bc8e932
        'web.progress': 'Enregistrement des paramètres du serveur web de {name}', // c12e6878
        'web.step.check': 'Vérification des valeurs', // f5d7eec3
        'web.step.save': 'Enregistrement des paramètres', // 2a3af213
        'web.step.web_server': 'Écriture des fichiers nginx, vérification avec nginx et rechargement', // b343f649
        'web.step.web_server.note': 'Si nginx refuse la modification, les fichiers précédents sont remis en place.', // 22001cfe
        'web.index.title': 'Fichiers d’index', // ffa24e4a
        'web.index.desc': 'Le fichier que nginx ouvre quand un visiteur demande un dossier.', // fb5d9b72
        'web.index.default': 'Par défaut : {files}', // 61f8219c
        'web.index.placeholder': 'index.html index.php', // b57d9a5a
        'web.index.hint': 'Noms de fichiers séparés par des espaces, dans l’ordre où ils sont essayés. Pas de dossiers.', // 8afde5f6
        'web.cache.title': 'Cache du navigateur pour les fichiers statiques', // b52f3d22
        'web.cache.desc': 'Les visiteurs conservent les images, polices, styles et scripts pendant cette durée. Les pages ne sont jamais mises en cache ; les modifications du site apparaissent donc aussitôt.', // d513e154
        'web.cache.off': 'Désactivé', // ca7981b4
        'web.cache.days': '{n} {n|one=jour|other=jours}', // 901bac8a
        'web.cache.day': '1 jour', // fa665d95
        'web.mime.title': 'Types de fichiers supplémentaires (MIME)', // e143d5e2
        'web.mime.desc': 'Ajoutés à la liste propre à nginx ; les types qu’il connaît déjà restent.', // 030e9bba
        'web.mime.type': 'Type, par exemple application/x-example', // dc5c3c1a
        'web.mime.ext': 'Extensions, par exemple exa exb', // 37358d91
        'web.mime.add': 'Ajouter un type de fichier', // a5d8b68f
        'web.headers.title': 'En-têtes de réponse', // 4857ffa1
        'web.headers.desc': 'Envoyés avec chaque réponse du site. L’en-tête HSTS se règle dans Sécurité › Certificat (HTTPS).', // 5460060d
        'web.headers.name': 'En-tête, par exemple X-Frame-Options', // 28e2090e
        'web.headers.value': 'Valeur, par exemple SAMEORIGIN', // 11a038fa
        'web.headers.add': 'Ajouter un en-tête', // ca1b08e4
        'web.remove': 'Retirer', // c3812fc4
        'web.access.title': 'Accès par adresse', // e37b0ea5
        'web.access.desc': 'Les certificats continuent d’être renouvelés, quel que soit votre choix ici.', // ca4f47e3
        'web.access.everybody': 'Tout le monde peut ouvrir le site', // c05a93a0
        'web.access.allow': 'Seulement les adresses ci-dessous', // 0807cce5
        'web.access.deny': 'Tout le monde sauf les adresses ci-dessous', // cea230c6
        'web.access.list': 'Une adresse IP ou un réseau par ligne, par exemple 203.0.113.7 ou 198.51.100.0/24', // a60b443c
        'web.access.selfNote': 'Assurez-vous que votre propre adresse figure dans la liste, sinon vous ne pourrez pas ouvrir le site vous-même.', // 5c6ddeb5
        'web.node.title': 'Fichiers statiques de l’application', // 43a66a25
        'web.node.public': 'Servir directement le dossier public/', // d50f891b
        'web.node.publicHint': 'nginx répond lui-même pour les fichiers du dossier public/ de l’application, ce qui est plus rapide ; toute autre adresse va à l’application. Le reste du dossier de l’application n’est jamais servi. Sans effet tant que le dossier n’existe pas.', // 726916ff
        'web.problem.index': 'Les fichiers d’index sont des noms de fichiers composés de lettres, de chiffres, de points, de tirets et de traits de soulignement, séparés par des espaces.', // d46b3bd3
        'web.problem.mime': 'Chaque type de fichier a besoin d’un type comme application/x-example et d’au moins une extension.', // 7f652527
        'web.problem.header': 'Chaque en-tête a besoin d’un nom (lettres, chiffres et tirets) et d’une valeur sur une seule ligne, sans $.', // 0578ea44
        'web.problem.access': 'Saisissez au moins une adresse IP ou un réseau, un par ligne.', // 96e65179
        'web.directives.title': 'Directives nginx supplémentaires', // beb3e3da
        'web.directives.desc': 'Directives nginx pour ce site, lues là où son contenu est servi. Elles sont vérifiées avec nginx avant d’être utilisées ; si nginx les refuse, le texte précédent reste.', // 36a8782d
        'web.directives.adminDesc': 'Comme vous êtes administrateur, votre texte est vérifié pour sa syntaxe et par nginx ; la liste des interdictions s’applique aux revendeurs et aux clients.', // 4f68f330
        'web.directives.customerDesc': 'Non autorisés : include, root et alias, toutes les directives *_pass, ssl_*, les chemins de journaux et de fichiers temporaires, disable_symlinks, autoindex, xslt_stylesheet, PHP_VALUE et PHP_ADMIN_VALUE, ainsi que tout ce que définit un champ de cet écran. Les chemins doivent se trouver dans le dossier de ce site, et un fichier qu’ils nomment doit y être un vrai fichier, pas un lien.', // 6757816a
        'web.directives.notApplied': 'Le serveur n’utilise pas ces directives en ce moment : la ligne {line} ({directive}) n’est plus autorisée pour ce site. Changez le texte et enregistrez-le ; d’ici là, le site fonctionne sans elles.', // 28ce2c3b
        'web.directives.placeholder': 'location = /old-page {\n    return 301 /new-page;\n}', // 2c8b98ea
        'web.directives.saved': 'Enregistré. nginx a vérifié les directives et les utilise maintenant.', // ab56ffc8
        'web.directives.progress': 'Enregistrement des directives nginx de {name}', // 02d88d99
        'web.directives.size': '{used} Ko sur {max}', // 2c577e48
        'web.directives.tooLarge': 'Le texte est plus long que permis ; raccourcissez-le pour l’enregistrer.', // f5a84eaf
        'web.directives.byAdmin': 'Ce site a des directives nginx supplémentaires définies par l’administrateur du serveur.', // 18fdc52c
        'web.directives.offerOn': 'Les revendeurs et les clients dont le forfait la comprend peuvent avoir cette zone de texte.', // 6db5d7c4
        'web.directives.offerOff': 'Vous seul pouvez utiliser cette zone de texte pour l’instant. Vous pouvez la proposer aux revendeurs et aux clients ; chaque forfait doit encore la comprendre.', // ccbf3b60
        'web.directives.offer': 'Proposer aux revendeurs et aux clients', // 2ea95dc4
        'web.directives.unoffer': 'Ne plus proposer', // 23de2b31
        'web.directives.offerSaved': 'Enregistré.', // fca046cc
        'web.errors.title': 'Pages d’erreur', // bf5ff890
        'web.errors.desc': 'Votre propre page à la place de la page simple de nginx, pour les erreurs auxquelles nginx répond lui-même (un fichier manquant, un dossier interdit, l’application qui ne répond pas). Le fichier doit déjà se trouver dans le dossier du site. Une application PHP qui répond elle-même aux erreurs 404 continue de le faire.', // 1221dd10
        'web.errors.code': 'Erreur', // 54a0e8c1
        'web.errors.path': 'Page, par exemple /errors/404.html', // 047b4886
        'web.errors.add': 'Ajouter une page d’erreur', // becc9b6c
        'web.problem.errorPage': 'Chaque page d’erreur est un fichier .html de ce site, comme /errors/404.html, une seule fois par erreur.', // ad69f5f9
        'err.WEB_ERROR_PAGE_MISSING': 'Une page d’erreur n’est pas encore dans le dossier du site. Téléversez-la d’abord ; rien n’a été modifié.', // 96ef6be1
        'web.pageCache.title': 'Cache de pages', // 23b71e17
        'web.pageCache.desc': 'nginx garde des pages prêtes et répond aux visiteurs suivants sans faire travailler l’application, ce qui est bien plus rapide. Jamais mis en cache : les visiteurs connectés, tout cookie de session ou de connexion, les formulaires (tout sauf GET) et les pages que l’application marque comme privées.', // 6b0fc561
        'web.pageCache.on': 'Mettre en cache les pages de ce site', // c5e240a8
        'web.pageCache.minutes': 'Durée de conservation d’une page', // 6572d970
        'web.pageCache.keep': 'Conserver {n} {n|one=minute|other=minutes}', // 8ac90f56
        'web.pageCache.byAdmin': 'L’administrateur du serveur a activé le cache de pages pour ce site (pages conservées {n} {n|one=minute|other=minutes}).', // 07d16c5d
        'web.pageCache.clear': 'Vider le cache', // d33461e6
        'web.pageCache.clearProgress': 'Vidage du cache de pages de {name}', // c739f3b7
        'web.pageCache.clearStep': 'Vidage du dossier de cache sur le serveur', // d999a777
        'web.pageCache.cleared': 'Vidé. Les visiteurs reçoivent maintenant des pages à jour de l’application.', // 6364ebec
        'err.WEB_PAGE_CACHE_OFF': 'Ce site n’a pas de cache de pages ; il n’y a donc rien à vider.', // a04559ac
        'err.WEB_PAGE_CACHE_CLEAR': 'Le cache n’a pas été entièrement vidé. Le vider à nouveau est sans danger.', // 694023ae
        'logs.keep.title': 'Durée de conservation des journaux', // 66175d61
        'logs.keep.by.subscription': 'Les journaux archivés par rotation de ce site sont conservés {n} {n|one=jour|other=jours} (défini pour cet abonnement).', // 40bcdc83
        'logs.keep.by.plan': 'Les journaux archivés par rotation de ce site sont conservés {n} {n|one=jour|other=jours} (forfait {plan}).', // ffbe04df
        'logs.keep.by.server': 'Les journaux archivés par rotation de ce site sont conservés {n} {n|one=jour|other=jours} (valeur par défaut du serveur).', // 711167bf
        'logs.keep.by.system': 'Le système conserve ces journaux selon sa propre règle.', // 15f13b2c
        'logs.keep.bySystem': 'Le système conserve ces journaux selon sa propre règle.', // 15f13b2c
        'logs.keep.systemRule': 'Fréquence de rotation des journaux nginx par le système : {frequency}, {rotate} conservés ; une limite plus courte ici supprime les plus anciens de ce site.', // 41bacf52
        'logs.keep.systemUnknown': 'La règle de rotation du système pour nginx n’a pas pu être lue.', // 63fafee4
        'logs.keep.system': 'Comme le système les conserve', // 42f519c9
        'logs.keep.days': '{n} {n|one=jour|other=jours}', // 901bac8a
        'logs.keep.scope': 'S’applique à', // 6687458b
        'logs.keep.scope.subscription': 'Cet abonnement', // 11b5c0a2
        'logs.keep.scope.plan': 'Forfait {plan}', // 01e2dfc7
        'logs.keep.scope.server': 'Tous les sites de ce serveur', // 1a6e4dda
        'logs.keep.save': 'Enregistrer', // 1509f561
        'logs.keep.saved': 'Enregistré. Les anciens journaux archivés ont été supprimés.', // 50df7838
        'logs.keep.progress': 'Modification de la durée de conservation des journaux', // fa617f6d
        'logs.keep.sweep': 'Suppression des journaux archivés plus anciens que la limite', // 25b56ba0
        'logs.keep.lost': 'La réponse a été perdue ; la page relit la limite. N’enregistrez à nouveau que si elle n’est pas affichée.', // 8ff184dc
        'err.LOG_RETENTION_INVALID': 'Cette limite ne peut pas être utilisée.', // 2fed52e8
        'err.LOG_RETENTION_SWEEP': 'Enregistré, mais la suppression des anciens journaux ne s’est pas terminée ; un nouvel essai a lieu dans les six heures.', // cda31677
        'copy.title': 'Copier ce site web', // 7d1a9994
        'copy.desc': 'Copiez les fichiers de ce site et, si vous le souhaitez, l’une de ses bases de données, dans un autre site que vous gérez. Ce site est seulement lu ; rien n’y change.', // c23b4e83
        'copy.notCopyable': 'Ce site ne sert pas de fichiers propres (redirection ou DNS seul) ; il n’y a donc rien à copier.', // 6c7c87c1
        'copy.noTargets': 'Vous ne gérez aucun autre site où copier. Ajoutez d’abord un domaine.', // 7305b480
        'copy.target': 'Copier dans', // c41837eb
        'copy.database': 'Base de données', // fa7fe671
        'copy.filesOnly': 'Fichiers seulement', // 4bae1c38
        'copy.withDatabase': 'Fichiers et base de données {name}', // c5065549
        'copy.databaseHint': 'La base de données est copiée dans une nouvelle base de données du site cible. Son mot de passe est affiché une seule fois à la fin.', // 82cf8fad
        'copy.start': 'Copier', // e21f935f
        'copy.confirmTitle': 'Copier {from} dans {to} ?', // 98c088db
        'copy.confirmBody': 'Les fichiers de ce site sont copiés dans {to}. Si {to} a déjà son propre contenu, une nouvelle confirmation vous est demandée avant tout remplacement.', // ca388b12
        'copy.overwriteTitle': 'Remplacer le contenu de {to} ?', // 6f52ac1f
        'copy.overwriteBody': '{to} a déjà du contenu. Une sauvegarde complète en est d’abord créée (vous pouvez la restaurer depuis Sauvegardes), puis son dossier web est remplacé par la copie.', // 63726312
        'copy.overwrite': 'Sauvegarder et remplacer', // d1bee63c
        'copy.progress': 'Copie de {from} dans {to}', // 68d87c2b
        'copy.step.check': 'Vérification des deux sites et des limites', // 4005b1a3
        'copy.step.backup': 'Sauvegarde préalable de la cible', // f183f3aa
        'copy.step.database': 'Création de la base de données de la copie', // 3b7d8855
        'copy.step.files': 'Copie des fichiers (et de la base de données)', // eaeca7df
        'copy.done': 'Terminé. {to} a maintenant une copie de ce site.', // 088f6636
        'copy.doneBackup': 'Terminé. {to} a maintenant une copie de ce site. Son contenu précédent se trouve dans la sauvegarde {backup}.', // 63b86d23
        'copy.notEmpty': '{to} a déjà du contenu ; rien n’a donc encore été copié.', // 1ad8921e
        'copy.lost': 'La réponse a été perdue ; on ne sait donc pas si {to} a reçu la copie. Ouvrez {to} pour vérifier ; ne copiez à nouveau que si elle manque.', // ba8319bd
        'copy.dbTitle': 'La base de données de la copie (affichée seulement maintenant)', // 2f278be5
        'copy.dbNote': 'La configuration propre au site copié nomme encore la base de données de ce site. Remplacez-la par ces valeurs pour que la copie utilise sa propre base de données.', // f976f9cf
        'copy.dbName': 'Base de données', // fa7fe671
        'copy.dbUser': 'Utilisateur', // b512d97e
        'copy.dbPassword': 'Mot de passe', // e7cf3ef4
        'err.SITE_COPY_TARGET': 'Ce site ne peut pas être la cible d’une copie.', // 7f730951
        'err.SITE_COPY_TARGET_NOT_EMPTY': 'La cible a déjà du contenu.', // 6e9653a9
        'err.SITE_COPY_FAILED': 'La copie a échoué.', // 1bb7ab6d
        'err.SITE_COPY_UNKNOWN': 'On ne sait pas si la copie s’est terminée.', // 5fd29674
        'err.SITE_COPY_DATABASE': 'La base de données n’a pas pu être copiée.', // 41fd525b
        'git.title': 'Déployer depuis Git', // c2a3cae3
        'git.desc': 'Le dossier web du site suit une branche d’un dépôt. Un déploiement s’exécute avec le compte propre au site, dans le bac à sable du site ; les fichiers que le dépôt ne suit pas (téléversements) restent.', // 54a17a79
        'git.repo': 'Dépôt', // 13d6ff07
        'git.repoHint': 'https://… pour un dépôt public, ou une adresse SSH (git@host:owner/repo.git) avec la clé de déploiement de ce site pour un dépôt privé. Ne mettez jamais de mot de passe dans l’adresse.', // 60969b9b
        'git.branch': 'Branche', // 52656e81
        'git.build': 'Installer les paquets et exécuter le script de compilation après chaque déploiement (Node.js)', // 1f35730b
        'git.save': 'Enregistrer', // 1509f561
        'git.deploy': 'Déployer maintenant', // 67d8af17
        'git.deployTitle': 'Déployer {branch} sur {site} ?', // b42ef72b
        'git.deployBody': 'Les fichiers suivis du dossier web sont remplacés par la dernière version de la branche.', // cf9f1112
        'git.deployBodyBuild': 'Les fichiers suivis du dossier web sont remplacés par la dernière version de la branche, puis les paquets sont installés et le script de compilation s’exécute. Redémarrez ensuite l’application.', // ec42ca86
        'git.progress': 'Déploiement de {site}', // 7dee7d6e
        'git.step': 'Récupération de {branch} et mise en place', // a9beb251
        'git.done': 'Déployé.', // 045d2288
        'git.failed': 'Le déploiement s’est terminé par une erreur ; ses dernières lignes sont affichées.', // 622289d6
        'git.missingAdmin': 'Git n’est pas installé sur ce serveur ; rien n’a donc été déployé. Installez Git dans Composants, puis déployez à nouveau.', // 06d436df
        'git.missingOther': 'Git n’est pas installé sur ce serveur ; rien n’a donc été déployé. Demandez à l’administrateur du serveur d’installer Git ; déployez ensuite à nouveau.', // 2601f6a4
        'git.installGit': 'Installer Git', // c5caf945
        'git.lastOk': 'Le dernier déploiement a réussi.', // a3154b1a
        'git.lost': 'La réponse a été perdue ; cliquer à nouveau sur « Déployer » montre le même déploiement et n’en lance pas un second.', // 9cd2d0ad
        'git.key.title': 'Clé de déploiement', // 5d5d4dda
        'git.key.desc': 'Pour un dépôt SSH : ajoutez la clé publique au dépôt comme clé de déploiement en lecture seule. La clé privée ne quitte jamais le serveur.', // 4ecf3486
        'git.key.none': 'Ce site n’a pas encore de clé de déploiement.', // 4a2db743
        'git.key.make': 'Créer une clé de déploiement', // 1d62cb67
        'git.key.replace': 'Créer une nouvelle clé', // fbba45d6
        'git.key.makeTitle': 'Créer une clé de déploiement ?', // d5c7a97a
        'git.key.makeBody': 'Le serveur crée une nouvelle clé pour ce site. Sa partie publique est affichée une seule fois ; copiez-la dans les clés de déploiement du dépôt.', // 077ca4f5
        'git.key.replaceTitle': 'Remplacer la clé de déploiement ?', // 799ecf77
        'git.key.replaceBody': 'La clé actuelle cesse de fonctionner partout où elle a été ajoutée. Ajoutez la nouvelle clé publique au dépôt avant le prochain déploiement.', // 469ccce9
        'git.key.progress': 'Création de la clé de déploiement de {site}', // eca5e23a
        'git.key.made': 'Créée. Copiez maintenant la clé publique ci-dessous ; elle ne sera plus affichée.', // e774f241
        'git.key.once': 'La clé publique, affichée seulement maintenant :', // 09cc46f2
        'err.GIT_DEPLOY_REFUSED': 'Le déploiement Git a refusé cela.', // 17a2948e
        'node.env.title': 'Variables d’environnement', // aac7246f
        'node.env.desc': 'Valeurs que l’application lit dans son environnement. L’enregistrement redémarre une application en cours d’exécution pour qu’elle les lise. Une valeur secrète n’est plus jamais affichée après son enregistrement.', // 977485a8
        'node.env.key': 'Nom, par exemple DATABASE_URL', // fd7e1d3b
        'node.env.value': 'Valeur', // 8e37953d
        'node.env.secret': 'Secrète', // 7e32a729
        'node.env.secretKept': 'Enregistré (masqué). Laissez vide pour le garder.', // be4d1c93
        'node.env.add': 'Ajouter une variable', // dcb25ec5
        'node.env.saved': 'Enregistré. L’application lit les nouvelles valeurs.', // 3383e89f
        'node.env.savedStopped': 'Enregistré. L’application les lit à son démarrage.', // 41d24dbc
        'node.env.progress': 'Enregistrement de l’environnement de {name}', // 2d76ea87
        'node.env.step.check': 'Vérification des noms et des valeurs', // 49561fbc
        'node.env.step.save': 'Écriture du fichier d’environnement sur le serveur', // faa2538d
        'node.env.step.unit': 'Raccordement de l’application au fichier', // df377f15
        'node.env.step.restart': 'Redémarrage de l’application si elle est en cours d’exécution', // e92dc256
        'node.env.problem': 'Chaque variable a besoin d’un nom en lettres majuscules, chiffres et traits de soulignement, et d’une valeur sur une seule ligne ; une nouvelle valeur secrète a besoin d’au moins {min} caractères.', // 0e1b4232
        'node.env.failed': 'L’environnement n’a pas été enregistré.', // b3baa7f6
        'node.scripts.title': 'Scripts du paquet', // 0b5347c8
        'node.scripts.desc': 'Exécutez l’un des scripts de package.json avec le compte propre au site, dans le bac à sable du site. Sa sortie est affichée pendant l’exécution.', // 85ebe3c7
        'node.scripts.none': 'package.json n’a pas de scripts.', // f3723955
        'node.scripts.run': 'Exécuter le script', // ce2fe1d4
        'node.scripts.confirm': 'Exécuter « {script} » de {site} ?', // 6e3e8c2a
        'node.scripts.confirmBody': 'npm exécute le script avec le compte du site, dans le bac à sable du site. L’application n’est pas redémarrée.', // 8ec77036
        'node.scripts.progress': 'Exécution de « {script} » sur {site}', // 48d67591
        'node.scripts.step': 'npm run {script}', // 3b7f5b9a
        'node.scripts.done': 'Le script est terminé.', // c3bbb1b8
        'node.scripts.failed': 'Le script s’est terminé par une erreur. Ses dernières lignes sont affichées ci-dessus.', // d80dd2f4
        'err.NODE_ENV_REFUSED': 'L’environnement n’a pas été enregistré.', // b3baa7f6
        'err.NODE_ENV_REFUSED.unit': 'Les valeurs sont enregistrées sur le serveur, mais le fichier de service de l’application n’a pas pu être écrit ; l’application n’a donc pas été redémarrée et ne les lit pas encore ; si elle est en cours d’exécution, c’est avec les valeurs de son démarrage. L’administrateur du serveur vérifie ce fichier ; enregistrez ensuite à nouveau les valeurs.', // c4f003cd
        'err.NODE_ENV_REFUSED.restart': 'Les valeurs sont enregistrées, mais l’application n’a pas pu être redémarrée ; on ne sait donc pas si elle fonctionne avec elles, si elle fonctionne encore avec les précédentes ou si elle est arrêtée. Vérifiez-la avec les commandes de l’application et démarrez-la ou redémarrez-la à cet endroit ; si cela échoue aussi, demandez à l’administrateur du serveur.', // 7ab683b1
        'err.NODE_ENV_REFUSED.reach_entry': 'Les valeurs sont enregistrées, mais CelikPanel n’a pas pu donner à l’application son port sur ce serveur ; elle n’a donc pas été redémarrée et fonctionne encore avec les valeurs précédentes. L’administrateur du serveur en voit la raison dans Problèmes actuels ; une fois corrigée à cet endroit, enregistrez à nouveau les valeurs.', // 588ae34b
        'node.env.serverSaid': 'Réponse du serveur : {message}', // 7bf9a094
        'err.WEB_SETTING_INVALID': 'Cette valeur ne peut pas être utilisée.', // 4bde711e
        'err.WEB_DIRECTIVES_INVALID': 'Ces directives ne peuvent pas être utilisées.', // fc851b44
        'err.WEB_DIRECTIVES_CLOSED': 'Les directives nginx supplémentaires ne sont pas ouvertes à ce site.', // 55d03205
        'err.WEB_SETTINGS_FILE_KEPT': 'Le propriétaire du serveur a modifié à la main le fichier de paramètres de ce site ; CelikPanel l’a donc conservé et n’a rien modifié.', // 531e54f0
        'err.WEB_SETTINGS_NOT_READ': 'Le fichier nginx du site a été modifié par le propriétaire du serveur ; ces paramètres ne seraient donc pas lus. Rien n’a été modifié.', // 7836df92
        'err.WEB_SETTINGS_NGINX_REFUSED': 'nginx a refusé cette modification. Les paramètres précédents restent et le site fonctionne comme avant.', // aba2c056
        'err.WEB_SETTINGS_NGINX_FAILING': 'La configuration nginx du serveur échoue déjà à son contrôle ; rien n’a donc été écrit. L’administrateur doit d’abord la corriger.', // abfdcd97
        'err.WEB_SETTINGS_UNAVAILABLE': 'Ce site n’a pas de paramètres de serveur web.', // 8cdfe0ec
    },
    dnsEngine: {
        'dnsEngine.title': 'Serveur DNS faisant autorité', // 8c8365f1
        'dnsEngine.subtitle': 'Choisissez PowerDNS ou BIND. Un seul utilise le port 53 ; l’autre reste arrêté pour un retour en arrière.', // 872b2811
        'dnsEngine.refresh': 'Actualiser l’état', // 3ad232d5
        'dnsEngine.refreshing': 'Actualisation de l’état DNS…', // d0d214ca
        'dnsEngine.guard.title': 'Modification DNS avec {engine} en cours', // ded0deb5
        'dnsEngine.guard.submitting': 'Application et vérification de la modification DNS.', // bcfd828c
        'dnsEngine.guard.verifying': 'Vérification du résultat auprès du serveur ; les nouveaux essais sont automatiques.', // ae2b05f0
        'dnsEngine.guard.navigationLocked': 'Gardez cette page ouverte. La navigation est débloquée après un résultat final vérifié.', // 6c4dedeb
        'dnsEngine.guard.awaitingPhase': 'Attente de l’acceptation par le serveur', // 58a6b76e
        'dnsEngine.guard.awaitingUpdate': 'Pas encore signalé', // 53173133
        'dnsEngine.guard.stalledStatus': 'Attente de nouvelles du serveur sur l’avancement', // 160a8301
        'dnsEngine.guard.deadlineStatus': 'Le résultat DNS n’a pas pu être vérifié', // 6f8ff879
        'dnsEngine.guard.recoveryStatus': 'La récupération DNS demande une intervention', // 27b68f20
        'dnsEngine.guard.reconcileDue': 'CelikPanel n’a pas confirmé cette modification depuis {minutes} {minutes|one=minute|other=minutes} : le serveur n’a enregistré aucune nouvelle étape pendant ce temps.', // 2a02f037
        'dnsEngine.guard.reconcileOffer': 'CelikPanel continue de lire l’état toutes les 15 secondes et ne modifie rien de lui-même. En tant qu’administrateur de ce serveur, vous pouvez choisir « Vérifier maintenant » : CelikPanel compare alors son enregistrement de cette modification avec ce qu’a fait le service DNS, et clôt l’enregistrement si la modification est terminée. Cela est journalisé sous votre compte et ne relance pas la modification.', // 9654d108
        'dnsEngine.guard.checkNow': 'Vérifier maintenant', // 2937cffb
        'dnsEngine.guard.reconcileChecked': 'Vérifié à {time} : la modification n’est pas encore terminée.', // d3667e48
        'dnsEngine.guard.reconcileUnread': 'Vérifié à {time}, mais l’état DNS n’a pas pu être lu ensuite.', // 2e368b3b
        'dnsEngine.guard.deadlineDue': 'CelikPanel a cessé de vérifier cette modification de lui-même : il a atteint sa limite de sécurité sans résultat final.', // 78095235
        'dnsEngine.guard.deadlineOffer': 'Rien n’est modifié automatiquement. En tant qu’administrateur de ce serveur, vous pouvez choisir « Vérifier maintenant » : CelikPanel compare alors son enregistrement de cette modification avec ce qu’a fait le service DNS, et clôt l’enregistrement si la modification est terminée. Cela est journalisé sous votre compte et ne relance pas la modification.', // c387be9f
        'dnsEngine.guard.awaitingStalled': 'Le serveur n’a pas publié cette opération exacte en deux minutes. Les contrôles en lecture seule continuent toutes les 15 secondes ; ne relancez pas la modification.', // 6442b81f
        'dnsEngine.guard.deadline': 'La vérification automatique a atteint sa limite de sécurité sans résultat final exact. La navigation reste bloquée. Rechargez cette page pour relancer la vérification en lecture seule ; ne relancez pas la modification.', // 34ab7c92
        'dnsEngine.stateUnavailable': 'L’état DNS n’a pas pu être vérifié. Les actions d’installation et de changement sont désactivées.', // 547b2ad7
        'dnsEngine.stateInvalid': 'Le serveur a renvoyé un état DNS non pris en charge. Les actions restent désactivées.', // 276ebd2c
        'dnsEngine.state.unconfigured': 'Non configuré', // dd1841d2
        'dnsEngine.state.ready': 'Prêt', // 5fa7aac5
        'dnsEngine.state.unmanaged': 'DNS non géré détecté', // a6a0107f
        'dnsEngine.stateHeld': 'Modifications retenues', // 6f9a3b9c
        'dnsEngine.state.conflict': 'Conflit DNS', // 03621deb
        'dnsEngine.state.switching': 'Modification en cours', // 5c04a7b6
        'dnsEngine.state.degraded': 'À traiter', // c1ebc781
        'dnsEngine.zoneSummary': 'Zones : {zones} · en attente : {pending} · DNSSEC : {dnssec}', // 5df3b668
        'dnsEngine.pendingPublication.catchingUp': '{zone} : la modification est en vigueur sur ce serveur ; le serveur DNS secondaire doit encore la rattraper. Personne n’a à intervenir : CelikPanel vérifie à nouveau de lui-même à {time} et la termine. Si cela dure, vérifiez que le serveur DNS secondaire est en cours d’exécution et joignable depuis ce serveur sur le port TCP 53.', // 47447b32
        'dnsEngine.pendingPublication.automatic': '{zone} : la modification est en vigueur sur ce serveur et encore en cours de vérification sur le serveur DNS secondaire. Personne n’a à intervenir pour l’instant : CelikPanel vérifie à nouveau de lui-même à {time}.', // 1f79e437
        'dnsEngine.pendingPublication.automaticSoon': '{zone} : la modification est en vigueur sur ce serveur et encore en cours de vérification sur le serveur DNS secondaire. Personne n’a à intervenir pour l’instant : CelikPanel vérifie bientôt à nouveau de lui-même.', // 00e56d2f
        'dnsEngine.pendingPublication.owner': '{zone} : la modification est en vigueur sur ce serveur mais attend un administrateur du serveur. La page de ce domaine indique que faire ; CelikPanel ne réessaie pas de lui-même.', // 2eb72d2b
        'dnsEngine.followUp.waits': 'Le changement de serveur DNS est fait, mais sa dernière étape (ouvrir le DNS, port 53, dans le pare-feu, ou aligner les zones d’un PowerDNS repris, puis contrôler les composants) attend, car une autre modification ou le gestionnaire de paquets est encore en cours sur ce serveur. D’ici là, le DNS peut ne pas répondre comme prévu depuis l’extérieur. Personne n’a à intervenir : CelikPanel termine cette étape de lui-même dès que le serveur est libre ; « Actualiser l’état » sur cette carte l’essaie aussitôt.', // d76d7e79
        'dnsEngine.followUp.pending': 'Le changement de serveur DNS est fait, mais sa dernière étape (ouvrir le DNS, port 53, dans le pare-feu, ou aligner les zones d’un PowerDNS repris, puis contrôler les composants) ne s’est pas terminée ; le DNS peut donc ne pas répondre comme prévu depuis l’extérieur. Qui doit agir : l’administrateur du serveur. Étape suivante : cliquez sur « Actualiser l’état » sur cette carte ; l’étape est exécutée à nouveau, et la carte indique quand elle est terminée. Si cela persiste, Composants montre ce qui ne va pas.', // 70195559
        'dnsEngine.followUp.refused': 'Le nouveau changement de serveur DNS n’a pas commencé et rien n’a été modifié ; relancez-le une fois celui-ci terminé.', // 47f4e63e
        'dnsEngine.pendingPublication.held': 'Les autres modifications DNS sont enregistrées et sont publiées une fois celle-ci terminée.', // 9cf44d88
        'dnsEngine.pair.primaryWaiting': 'Principal actif · attend que le secondaire prouve le catalogue exact', // be02994c
        'dnsEngine.pair.primaryReady': 'Principal et secondaire vérifiés', // b8fc03f6
        'dnsEngine.pair.secondaryReadOnly': 'Secondaire à sens unique · publication locale désactivée', // 8ed4cf05
        'dnsEngine.pair.secondaryReady': 'Secondaire vérifié · les zones viennent du principal', // db462a15
        'dnsEngine.pair.secondaryWaiting': 'Secondaire · attend le catalogue du principal', // 30588ae2
        'dnsEngine.pair.roleUnresolved': 'Le rôle associé n’a pas pu être vérifié', // a5f93713
        'dnsEngine.engine.pdns.description': 'PowerDNS géré par le panneau, avec publication des zones par SQLite et prise en charge des serveurs associés.', // 1828e249
        'dnsEngine.engine.bind.description': 'DNS faisant autorité avec BIND, géré par le panneau. Sa disponibilité est vérifiée par le serveur avant toute modification.', // 894b7915
        'dnsEngine.status.active': 'Actif', // 92340695
        'dnsEngine.status.installed_standby': 'Installé, en réserve', // 28e48c01
        'dnsEngine.status.available': 'Disponible', // e6744473
        'dnsEngine.status.unmanaged': 'Non géré', // 4b8d64fa
        'dnsEngine.status.conflict': 'Conflit', // 014659ab
        'dnsEngine.reviewInstall': 'Vérifier l’installation', // f7d90f63
        'dnsEngine.reviewSwitch': 'Vérifier le changement', // fd67d8fb
        'dnsEngine.reviewAdopt': 'Vérifier la prise en charge', // b719bffc
        'dnsEngine.reviewReconfigure': 'Vérifier la configuration secondaire', // 07095456
        'dnsEngine.reviewReinstall': 'Réinstaller le serveur DNS actif', // 5289fe78
        'dnsEngine.activeNow': 'Sert le DNS en ce moment', // 2a774cb0
        'dnsEngine.resolveConflict': 'Résolvez d’abord le conflit', // 1744c947
        'dnsEngine.reviewSafety': 'La vérification ne modifie jamais le serveur. Elle demande au serveur un aperçu exact ; une action confirmée séparément est nécessaire pour installer, prendre en charge, reconfigurer ou changer.', // f0cdbb94
        'dnsEngine.topologyEditorTitle': 'Identité et topologie DNS', // bccf3d82
        'dnsEngine.topologyEditorBind': 'BIND doit revenir à un état prêt et vérifié avant que son identité DNS autonome puisse être modifiée.', // b6468808
        'dnsEngine.topologyEditorSwitching': 'Les modifications de l’identité DNS sont bloquées pendant que le serveur change de logiciel DNS.', // c6dcd494
        'dnsEngine.topologyEditorUnsafe': 'Les modifications de l’identité DNS sont bloquées jusqu’à la résolution de l’état DNS non géré, en conflit ou dégradé.', // 42fc4d35
        'dnsEngine.topologyEditorUnconfigured': 'Une identité DNS enregistrée est nécessaire avant de pouvoir vérifier la première installation de BIND ou de PowerDNS.', // d3a5cb39
        'dnsEngine.manualRecoveryTitle': 'La gestion du DNS n’a pas pu être vérifiée', // 1334b4d1
        'dnsEngine.manualRecoveryDescription': 'CelikPanel a détecté un DNS sur ce serveur mais n’a pas pu prouver que sa configuration active est gérée par le panneau. Examinez et corrigez le service DNS existant en dehors de CelikPanel, puis utilisez « Actualiser l’état ». L’identité DNS et toute action d’installation, de prise en charge, de reconfiguration ou de changement restent bloquées tant que ce n’est pas vérifié.', // 38cf072d
        'dnsEngine.heldTitle': 'Une modification interrompue bloque ce serveur', // ea735374
        'dnsEngine.identity.stageTitle': 'Préparer l’identité DNS avant l’installation', // 117df6d9
        'dnsEngine.identity.stageDescription': 'Enregistrez d’abord la paire de serveurs de noms, le rôle de ce serveur et le serveur associé. Cette étape n’installe, ne démarre et ne publie aucun serveur DNS. L’installation de BIND ou de PowerDNS ci-dessous appliquera et vérifiera exactement le plan enregistré.', // ef6c5d09
        'dnsEngine.identity.takeoverStageTitle': 'Préparer l’identité DNS avant de prendre en charge ce serveur DNS', // 59282b98
        'dnsEngine.identity.takeoverStageDescription': 'Enregistrez d’abord la paire de serveurs de noms, le rôle de ce serveur et le serveur associé. Cette étape ne prend pas en charge, ne démarre pas et ne modifie pas le serveur DNS déjà présent sur ce serveur. La prise en charge ci-dessous appliquera et vérifiera exactement le plan enregistré.', // b899d7e9
        'dnsEngine.identity.legacyReconfigureTitle': 'Préparer le PowerDNS existant comme secondaire à sens unique', // 7905a9c8
        'dnsEngine.identity.legacyReconfigureDescription': 'Enregistrez d’abord l’identité associée exacte. L’opération suivante, une fois vérifiée, créera un instantané de la base de données vide et de la configuration du PowerDNS existant, le reconfigurera directement comme secondaire, le redémarrera et prouvera le catalogue du principal. Aucun logiciel DNS temporaire n’est utilisé.', // 2a68e698
        'dnsEngine.identity.legacyPairedDirect': 'Configurez directement ce PowerDNS existant comme secondaire en lecture seule. Sa base de données et sa configuration sont protégées par un instantané exact permettant le retour en arrière.', // 55f8185e
        'dnsEngine.identity.stageAction': 'Enregistrer le plan d’identité DNS', // 2a965bdc
        'dnsEngine.identity.stageSavedAction': 'Plan d’identité DNS enregistré', // 88982ddf
        'dnsEngine.identity.stageSuccess': 'Plan d’identité DNS enregistré. Vous pouvez maintenant vérifier l’opération sur le serveur DNS ci-dessous.', // 889f972a
        'dnsEngine.identity.stageInvalid': 'Le serveur n’a pas confirmé la préparation de l’identité DNS. Rien n’a été supposé ; actualisez avant de réessayer.', // e8a2b0ff
        'dnsEngine.identity.stageDraft': 'Ce brouillon ne sert pas le DNS. Enregistrez-le d’abord, puis vérifiez et lancez expressément l’installation du serveur DNS ci-dessous.', // ef2d5f65
        'dnsEngine.identity.reviewLocked': 'Enregistrez le plan d’identité DNS exact ci-dessus avant de vérifier une installation ou une reconfiguration du serveur DNS.', // 77ca421a
        'dnsEngine.identity.bindReady': 'Le BIND géré est prêt', // 2d55ed12
        'dnsEngine.identity.bindPairedUnsupported': 'Établissez d’abord l’identité associée. Une fois l’association faite, chaque serveur peut utiliser BIND ou PowerDNS indépendamment.', // f7661a54
        'dnsEngine.identity.pairedTitle': 'Identité associée vérifiée', // d81cdbc1
        'dnsEngine.identity.pairedLocked': 'Cette identité est partagée par les deux serveurs et reste fixe tant que la paire est active. PowerDNS et BIND peuvent être choisis indépendamment sur chaque serveur.', // b990dfa6
        'dnsEngine.reviewTitle': 'Vérifier la modification avec {engine}', // 1c321baf
        'dnsEngine.reviewDescription': 'Ceci est un aperçu en lecture seule. Examinez chaque effet et chaque obstacle avant de lancer expressément l’opération.', // 0533f6e9
        'dnsEngine.reviewLoading': 'Vérification des paquets, des zones, de la topologie, de DNSSEC et du port 53…', // bb1e5aee
        'dnsEngine.previewFailed': 'L’aperçu de la modification DNS n’a pas pu être chargé. Rien n’a été modifié.', // 363e0c20
        'dnsEngine.previewInvalid': 'L’aperçu de la modification DNS n’a pas pu être vérifié. Rien n’a été modifié.', // 0d9ab738
        'dnsEngine.preview.action': 'Opération', // 0f044feb
        'dnsEngine.preview.zones': 'Zones', // a53aa373
        'dnsEngine.preview.pending': 'Zones en attente', // 640d4aa6
        'dnsEngine.preview.dnssec': 'Zones DNSSEC', // f819213c
        'dnsEngine.preview.topology': 'Topologie', // ce0355be
        'dnsEngine.preview.downtime': 'Interruption prévue', // b2b85536
        'dnsEngine.action.install': 'Installer et activer', // 6479e23d
        'dnsEngine.action.switch': 'Changer de serveur actif', // 58bcbee6
        'dnsEngine.action.adopt': 'Prendre en charge l’installation existante', // 8c506415
        'dnsEngine.action.reconfigure': 'Reconfigurer le PowerDNS existant comme secondaire', // f14aaa97
        'dnsEngine.action.reinstall_active': 'Réinstaller le serveur DNS actif', // 5289fe78
        'dnsEngine.action.adopt_unmanaged': 'Prendre en charge le serveur DNS existant', // 09138df3
        'dnsEngine.topology.unconfigured': 'Non configuré', // dd1841d2
        'dnsEngine.topology.standalone': 'Autonome', // c697bed3
        'dnsEngine.topology.paired': 'Serveurs associés', // 11e6ff9e
        'dnsEngine.noDowntimeExpected': 'Aucune prévue', // b386cd7f
        'dnsEngine.downtimeSeconds': 'Jusqu’à {seconds} secondes', // bd9fb5aa
        'dnsEngine.impactsTitle': 'Ce que le serveur fera', // eeea40b2
        'dnsEngine.impact.installTarget': 'Installer le paquet DNS cible et sa configuration gérée par le panneau.', // 34b09898
        'dnsEngine.impact.validateTarget': 'Valider la configuration cible complète avant qu’elle puisse servir le trafic.', // d3e5868a
        'dnsEngine.impact.publishZones': 'Publier les zones actuelles du panneau sur le serveur DNS cible.', // fb362e0b
        'dnsEngine.impact.stopSource': 'Arrêter le serveur DNS actuellement actif seulement une fois la cible prête.', // c1f1919a
        'dnsEngine.impact.startTarget': 'Démarrer le serveur cible sur le port 53 en TCP et en UDP, et le vérifier.', // cdba0082
        'dnsEngine.impact.briefInterruption': 'Les réponses DNS peuvent être brièvement indisponibles pendant la bascule finale.', // 29ed0754
        'dnsEngine.impact.keepStandby': 'Garder le paquet précédent installé mais arrêté, en réserve pour un retour en arrière.', // f13473cd
        'dnsEngine.impact.adoptExisting': 'Vérifier l’installation existante gérée par le panneau et l’inscrire comme DNS actif faisant autorité.', // 8138d5b6
        'dnsEngine.impact.replaceExisting': 'Remplacer la base de données d’exécution vide et vérifiée de PowerDNS et sa configuration gérée, sous un instantané exact permettant le retour en arrière.', // 9f7e94e9
        'dnsEngine.impact.restartTarget': 'Redémarrer PowerDNS une fois pour que la nouvelle configuration secondaire devienne active.', // 49129623
        'dnsEngine.impact.configureSecondary': 'Inscrire uniquement le consommateur du catalogue du principal ; ce secondaire ne peut ni créer ni publier de zones locales du panneau.', // 5f072521
        'dnsEngine.impact.replaceForeignConfig': 'Remplacer la configuration existante de ce serveur DNS par celle de CelikPanel, sous un instantané qu’un retour en arrière restaure à l’identique.', // e9e851a9
        'dnsEngine.impact.reloadTarget': 'Recharger sur place le serveur en cours d’exécution pour qu’il prenne en compte la nouvelle configuration ; il continue de répondre pendant tout ce temps.', // d1f964fe
        'dnsEngine.impact.keepUnknownZones': 'Les zones pour lesquelles ce serveur répond aujourd’hui et que CelikPanel ne connaît pas continuent de recevoir des réponses, mais CelikPanel ne les gérera pas.', // 03b2470c
        'dnsEngine.impact.unknown': 'Le serveur a signalé une modification gérée supplémentaire ; mettez à jour ou rechargez le panneau pour en avoir la description exacte.', // d49e3035
        'dnsEngine.blockersTitle': 'L’opération ne peut pas commencer', // 1863e4d0
        'dnsEngine.blocker.identityRequired': 'Enregistrez l’identité et la topologie DNS ci-dessus avant d’installer, de prendre en charge ou de reconfigurer le DNS faisant autorité.', // 17826ffc
        'dnsEngine.blocker.pairedTopology': 'Le logiciel cible ne prend pas en charge la topologie DNS associée de ce serveur.', // 123e07cd
        'dnsEngine.blocker.dnssec': 'Une ou plusieurs zones utilisent DNSSEC d’une façon que le logiciel cible ne peut pas gérer en toute sécurité.', // 873181f8
        'dnsEngine.blocker.pendingZones': 'La publication des zones est encore en attente. Attendez que toutes les zones soient à jour.', // d2d149ba
        'dnsEngine.blocker.operationRunning': 'Une autre opération est en cours sur le serveur.', // a2d15da4
        'dnsEngine.blocker.unmanaged': 'Un serveur DNS ou une configuration non gérés doivent d’abord être examinés.', // 133281f7
        'dnsEngine.blocker.mutationsHeld': 'Ce serveur retient toutes les modifications jusqu’à la résolution d’une opération interrompue. Le logiciel DNS lui-même va peut-être bien — le panneau ne peut pas l’affirmer tant que ce blocage dure.', // 0c1360ff
        'dnsEngine.blocker.portConflict': 'Un autre processus utilise le port 53 en TCP ou en UDP.', // b894b3d4
        'dnsEngine.blocker.sourceDegraded': 'Le serveur DNS actif est dégradé ; rétablissez-le avant de changer.', // d2207176
        'dnsEngine.blocker.targetUnavailable': 'Le serveur DNS cible n’est pas disponible sur ce système d’exploitation.', // 39b5d511
        'dnsEngine.blocker.pdnsPrimarySwitchPaused': 'PowerDNS comme principal d’une paire DNS est suspendu jusqu’à ce que la prise en charge native du catalogue et du retour en arrière soit achevée. Laissez en marche le serveur DNS actuel ; examinez un autre logiciel ou un autre plan de topologie.', // eaede0a0
        'dnsEngine.blocker.bindSourcePdnsSwitchUnsupported': 'Passer d’un serveur BIND en cours d’exécution à PowerDNS n’est pas pris en charge dans cette version : un changement interrompu n’aurait aucune voie de récupération indépendante de l’agent. BIND continue de servir ; rien n’a été modifié. Pour utiliser PowerDNS, installez-le sur un serveur qui n’a pas encore de logiciel DNS, ou attendez une version qui annonce ce changement comme pris en charge.', // 9b63c127
        'dnsEngine.blocker.pdnsUntestedSystem': 'PowerDNS n’a pas été testé sur le système de ce serveur ; il n’est donc pas installé ici. Le serveur DNS actuel continue de répondre ; rien n’a été modifié. Sur ce système, utilisez BIND pour le DNS.', // fa37e913
        'dnsEngine.blocker.pdnsArchSetupOnly': 'Sur Arch Linux, PowerDNS n’est installé que sur un serveur qui n’a pas encore de logiciel DNS, comme serveur DNS principal ou secondaire (de la même façon que la configuration initiale). Passer d’un serveur DNS existant à PowerDNS, réinstaller ou reconfigurer PowerDNS n’est pas proposé sur Arch Linux dans cette version. Le serveur DNS actuel continue de répondre ; rien n’a été modifié. Pour cette modification, utilisez BIND ou un serveur Debian 13.', // 612b91b6
        'dnsEngine.blocker.agentIncompatible': 'Le panneau et l’agent n’offrent pas la même capacité pour le logiciel DNS. Terminez la mise à jour des deux, puis actualisez.', // d5feb878
        'dnsEngine.blocker.alreadyActive': 'Le serveur DNS choisi est déjà actif.', // 1e233a56
        'dnsEngine.blocker.staleRevision': 'L’état DNS a changé après le chargement de cette page. Actualisez et vérifiez à nouveau.', // 4332edae
        'dnsEngine.blocker.optionsUnadoptable': 'Ce serveur écrit un paramètre géré par CelikPanel sous une forme que CelikPanel ne peut pas reprendre. Il est nommé ci-dessous, avec son fichier et sa ligne.', // dd1a9cd5
        'dnsEngine.blocker.viewsUnadoptable': 'La configuration DNS de ce serveur est divisée en vues. CelikPanel ne peut pas encore gérer un serveur configuré ainsi. L’endroit est indiqué ci-dessous, avec son fichier et sa ligne.', // d5f432e7
        'dnsEngine.blocker.configUnreadable': 'CelikPanel n’a pas pu lire toute la configuration DNS de ce serveur ; il ne peut donc pas prouver qu’il s’agit d’un serveur qu’il peut gérer. L’endroit est indiqué ci-dessous, avec son fichier et sa ligne.', // 40c789c7
        'dnsEngine.blocker.unknown': 'Le serveur a signalé un obstacle inconnu. Actualisez ou mettez à jour le panneau.', // 66298467
        'dnsEngine.downtimeAcknowledgement': 'Je comprends que le DNS faisant autorité peut être brièvement indisponible pendant cette modification.', // 1693a3df
        'dnsEngine.adoption.title': 'Ce serveur a déjà un serveur DNS que CelikPanel n’a pas installé.', // 12608d3e
        'dnsEngine.adoption.body': 'Sa prise en charge remplace sa configuration par celle de CelikPanel et le démarre. Les zones pour lesquelles il répond aujourd’hui et que CelikPanel ne connaît pas continuent de recevoir des réponses, mais CelikPanel ne les gérera pas.', // 3119d600
        'dnsEngine.adoption.acknowledgement': 'Je comprends que CelikPanel remplacera la configuration de ce serveur DNS et le démarrera, et que les zones pour lesquelles il répond aujourd’hui et que CelikPanel ne connaît pas continueront de recevoir des réponses sans que CelikPanel les gère.', // 8023c76c
        'dnsEngine.adoption.titleRunning': 'Ce serveur exécute un serveur DNS que CelikPanel n’a pas installé.', // 51e77503
        'dnsEngine.adoption.bodyRunning': 'Sa prise en charge remplace sa configuration par celle de CelikPanel et le recharge sur place ; il continue donc de répondre pendant tout ce temps. Les zones pour lesquelles il répond aujourd’hui et que CelikPanel ne connaît pas continuent de recevoir des réponses, mais elles restent dans les fichiers propres à ce serveur et CelikPanel ne les gérera pas — et les réglages de CelikPanel, pas de récursion ni de transfert de zone, s’appliquent désormais à tout le serveur.', // db95ad03
        'dnsEngine.adoption.acknowledgementRunning': 'Je comprends que CelikPanel remplacera la configuration de ce serveur DNS et le rechargera, et que les zones pour lesquelles il répond aujourd’hui et que CelikPanel ne connaît pas continueront de recevoir des réponses mais ne seront pas gérées par CelikPanel.', // d0dc521d
        'dnsEngine.adoption.settingsTitle': 'Paramètres que CelikPanel reprend', // bc80e6cd
        'dnsEngine.adoption.settingsIntro': 'Ce serveur les définit dans {file}. CelikPanel les gère désormais, et un retour en arrière remet le fichier exactement tel qu’il est aujourd’hui.', // 6f3190ed
        'dnsEngine.adoption.settingsNow': 'Maintenant', // fe18013d
        'dnsEngine.adoption.settingsAfter': 'Après', // 7b68fe55
        'dnsEngine.adoption.settingsUnchanged': 'Même valeur — rien ne change', // 330c723d
        'dnsEngine.adoption.settingsLine': 'ligne {line}', // 29e158ea
        'dnsEngine.adoption.refusalTitle': 'CelikPanel ne peut pas prendre en charge ce serveur tel qu’il est', // 66bdefb5
        'dnsEngine.adoption.refusal.nested_scope': '{directive} est défini à l’intérieur d’un autre bloc dans {file}, ligne {line}. CelikPanel ne reprend qu’un paramètre écrit directement dans le bloc options. Déplacez-le à cet endroit, ou retirez-le, puis vérifiez à nouveau cette modification.', // 3384cec6
        'dnsEngine.adoption.refusal.not_a_statement': '{directive} apparaît dans {file}, ligne {line}, à un endroit où CelikPanel ne peut pas le lire comme un paramètre à part entière. Écrivez-le sur sa propre ligne dans le bloc options, ou retirez-le, puis vérifiez à nouveau cette modification.', // 1170f659
        'dnsEngine.adoption.refusal.unterminated': '{directive}, dans {file}, ligne {line}, n’a pas de point-virgule final dans le bloc options ; CelikPanel ne peut donc pas savoir où il se termine. Corrigez-le, ou retirez-le, puis vérifiez à nouveau cette modification.', // a41e5922
        'dnsEngine.adoption.refusal.unknown': '{directive}, dans {file}, ligne {line}, est écrit sous une forme que CelikPanel ne peut pas reprendre. Simplifiez-le, ou retirez-le, puis vérifiez à nouveau cette modification.', // e3f81a12
        'dnsEngine.adoption.viewsTitle': 'CelikPanel ne peut pas encore gérer ce serveur', // a9a87bb1
        'dnsEngine.adoption.views.declared': 'Ce serveur répond à partir de vues : {file} en déclare une à la ligne {line}. BIND permet à une vue de prendre le pas sur les paramètres gérés par CelikPanel, et dès qu’une vue existe, chaque zone doit se trouver dans l’une d’elles ; CelikPanel revendiquerait donc des paramètres qu’il ne maîtrise pas. La prise en charge des vues est prévue. D’ici là, faites prendre en charge un serveur dont les zones et les paramètres ne sont pas divisés en vues, ou retirez les vues de {file} et vérifiez à nouveau cette modification.', // e0f7d332
        'dnsEngine.adoption.views.unreadable': 'CelikPanel n’a pas pu suivre la configuration que ce serveur inclut dans {file}, ligne {line} ; il ne peut donc pas savoir si le serveur répond à partir de vues — et une vue prendrait le pas sur les paramètres gérés par CelikPanel. Rendez ce fichier lisible, ou retirez la ligne qui l’inclut, puis vérifiez à nouveau cette modification.', // e9c933fc
        'dnsEngine.requestIDFailed': 'Un identifiant d’opération sûr n’a pas pu être créé. Rien n’a changé.', // 8d5dd3bf
        'dnsEngine.recoveryUnavailable': 'Cet onglet n’a pas pu enregistrer les données de récupération. Rien n’a changé.', // d5fcf204
        'dnsEngine.switchFailed': 'La modification DNS n’a pas commencé. Actualisez l’état avant de réessayer.', // bf3aad87
        'dnsEngine.switchAppliedNeedsRefresh': 'La modification DNS a été appliquée, mais la suite est incomplète. Vérifiez ou actualisez l’état DNS avant de continuer.', // 0a28ed1b
        'dnsEngine.switchPartialUnverified': 'L’opération n’a été que partielle et aucune modification DNS n’a été prouvée. Vérifiez l’état DNS avant de continuer.', // fb8c25bd
        'dnsEngine.switchAmbiguous': 'La connexion s’est interrompue avant que le résultat soit connu. Vérifiez l’état actuel du DNS avant de continuer.', // 325f0e26
        'dnsEngine.switchCompleted': 'La modification DNS est terminée et a été vérifiée.', // e1aec19a
        'dnsEngine.operation.title': 'Opération DNS', // b4c7272d
        'dnsEngine.operation.status.running': 'Le serveur applique cette modification.', // 4071b9b7
        'dnsEngine.operation.status.rolling_back': 'Le serveur rétablit l’état précédent vérifié.', // 8b38998a
        'dnsEngine.operation.status.recovery_required': 'L’opération sur le serveur est terminée, mais le panneau doit encore vérifier ou rétablir l’état DNS.', // 7b2ce3ec
        'dnsEngine.operation.status.succeeded': 'La modification est terminée et a été vérifiée.', // 9bb6b6be
        'dnsEngine.operation.status.rolled_back': 'La modification n’a pas été validée ; l’état précédent vérifié a été rétabli.', // 3aeea67f
        'dnsEngine.operation.status.failed': 'La modification a échoué et demande une intervention.', // c281f8b5
        'dnsEngine.operation.autoTracking': 'Mise à jour automatique', // 64f4adcb
        'dnsEngine.operation.target': 'Serveur cible', // 41d270d7
        'dnsEngine.operation.phase': 'Phase actuelle', // 44c03cec
        'dnsEngine.operation.elapsed': 'Temps écoulé', // 4bbe7283
        'dnsEngine.operation.updated': 'Dernière mise à jour', // b36e466c
        'dnsEngine.operation.id': 'ID d’opération', // 05a6857f
        'dnsEngine.operation.lastError': 'Dernière erreur :', // af73af02
        'dnsEngine.operation.phase.planned': 'Planifié', // fb6f7c93
        'dnsEngine.operation.phase.staging': 'Préparation', // cf1aa6cc
        'dnsEngine.operation.phase.staged': 'Préparé', // 37932e60
        'dnsEngine.operation.phase.activating': 'Installation et activation', // c16102c4
        'dnsEngine.operation.phase.verifying': 'Vérification du service DNS', // ef42f9fb
        'dnsEngine.operation.phase.rolling_back': 'Rétablissement de l’état précédent', // d977b444
        'dnsEngine.operation.phase.committed': 'Validé', // dd906185
        'dnsEngine.operation.phase.rolled_back': 'Annulé, état précédent rétabli', // 71592236
        'dnsEngine.operation.phase.failed': 'Échec', // 031a8f0f
        'dnsEngine.operation.elapsedSeconds': '{seconds} s', // ae1a4a1e
        'dnsEngine.operation.elapsedMinutes': '{minutes} min', // e1bded87
        'dnsEngine.operation.elapsedHours': '{hours} h {minutes} min', // f0fefa11
        'dnsEngine.operation.trackingReadFailed': 'Le suivi automatique n’a pas pu vérifier le dernier état DNS. La dernière opération vérifiée reste bloquée et le suivi réessaiera automatiquement.', // ee1efa72
        'dnsEngine.operation.trackingDelayed': 'Cette opération prend plus de temps que prévu. Le suivi automatique continue toutes les 15 secondes ; ne relancez pas la modification.', // b62983ba
        'dnsEngine.trackingReconcileFailed': 'Le panneau n’a pas pu faire concorder cette opération avec le serveur. La dernière phase enregistrée durablement reste visible ; ne relancez pas la modification.', // 6680b3e2
        'dnsEngine.starting': 'Démarrage…', // bbe5fc3b
        'dnsEngine.confirm': 'Lancer cette modification DNS', // 8127cf8a
    },
};
