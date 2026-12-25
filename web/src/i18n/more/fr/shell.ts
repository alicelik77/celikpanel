// Written by scripts/translations.mjs; do not edit by hand.
export const shell: Record<string, string> = {
    'app.name': 'CelikPanel', // e5b380d6
    'recovery.checkingTitle': 'Vérification de l’accès au panneau', // 511b6285
    'recovery.checkingHelp': 'Confirmation de votre session et de la disponibilité du panneau. Ce contrôle ne lance aucune opération sur le serveur.', // f0cea365
    'recovery.authTitle': 'Votre session n’a pas pu être vérifiée', // 6231b8af
    'recovery.authHelp': 'CelikPanel ne peut pas confirmer votre session pour le moment. Cette page refait le contrôle d’elle-même ; vous pouvez aussi le lancer maintenant. La gestion reste fermée tant que votre session et l’accès au panneau ne sont pas confirmés.', // ad8ca77a
    'recovery.startingTitle': 'Le panneau démarre', // ed84b980
    'recovery.startingHelp': 'Le serveur prépare l’accès au panneau. Cette page vérifie automatiquement s’il est prêt.', // 0b4bc029
    'recovery.availabilityTitle': 'La disponibilité du panneau n’a pas pu être vérifiée', // 7a05219b
    'recovery.availabilityHelp': 'Votre session est confirmée, mais on ne sait pas si le panneau est prêt. Cette page refait le contrôle d’elle-même et s’ouvre dès que le serveur confirme que le panneau est prêt et que l’accès est permis. Vous pouvez aussi vérifier maintenant ou recharger la page.', // f63c735e
    'recovery.handoverTitle': 'Le panneau redémarre une fois pendant la configuration', // edf2c156
    'recovery.handoverHelp': 'La configuration a sécurisé l’accès au panneau pour {host}, et le panneau redémarre une fois pour utiliser son nouveau certificat. La configuration se poursuit sur le serveur. Cette page vérifie d’elle-même et s’ouvre quand le panneau est prêt ; vous n’avez rien à faire.', // be736734
    'recovery.handoverAddress': 'Vous pouvez aussi continuer à l’adresse sécurisée du panneau :', // 1a46377d
    'recovery.licenseTitle': 'L’état de la licence n’a pas pu être vérifié', // c1495017
    'recovery.licenseHelp': 'Le résultat du contrôle de licence n’est pas disponible. Cela ne veut pas dire que votre licence est absente ou expirée. Cette page refait le contrôle d’elle-même, et la gestion s’ouvre dès que le serveur confirme l’accès. Vous pouvez aussi vérifier maintenant.', // 3dab56cf
    'recovery.licenseOfflineEndedTitle': 'Contrôle de licence en retard : gestion suspendue', // 7750c2e0
    'recovery.licenseOfflineEndedHelp': 'Ce serveur n’a pas joint le service de licences (celikpanel.net) depuis plus de 7 jours. Cela ne signifie pas que votre licence a été retirée ou a expiré ; les sites, la messagerie, le DNS et les tâches planifiées continuent de fonctionner. L’administrateur du serveur doit s’assurer que ce serveur peut ouvrir https://celikpanel.net (HTTPS sortant sur le port 443, DNS fonctionnel), puis vérifier à nouveau. La gestion s’ouvre dès qu’un contrôle réussit ; cette page refait aussi le contrôle d’elle-même.', // 3582f38e
    'recovery.licenseClockBehindTitle': 'L’horloge de ce serveur est fausse : gestion suspendue', // 62edea8a
    'recovery.licenseClockBehindHelp': 'L’horloge de ce serveur est antérieure au dernier contrôle de licence, ou a été reculée. Les sites, la messagerie, le DNS et les tâches planifiées continuent de fonctionner. L’administrateur du serveur doit activer la synchronisation de l’heure (par exemple : timedatectl set-ntp true) ou corriger l’horloge, puis vérifier à nouveau.', // e5e79cfb
    'recovery.bundleTitle': 'L’interface du panneau n’a pas pu être chargée', // 00d8b46d
    'recovery.bundleHelp': 'Rechargez CelikPanel pour obtenir son interface actuelle. Votre ID d’opération est conservé. Cette vue de récupération peut lire la même opération sans la relancer.', // 2518884b
    'recovery.retry': 'Vérifier l’accès au panneau', // 85f79c01
    'recovery.checking': 'Vérification…', // ec963ffc
    'recovery.operationTitle': 'État de la mise à jour et de la récupération', // 7a17ae68
    'recovery.noOperation': 'Aucun ID d’opération de mise à jour n’est enregistré dans ce navigateur. Sans l’ID exact, cette page ne peut pas retrouver le résultat d’une mise à jour.', // 09841284
    'recovery.operationId': 'ID d’opération', // 05a6857f
    'recovery.observationUnavailable': 'Le dernier état n’a pas pu être lu ; il est relu automatiquement. Si un état s’affiche ci-dessous, c’est le dernier confirmé, et non la preuve que le travail est encore en cours. Ne lancez pas une deuxième mise à jour.', // 8a7b0054
    'recovery.observedAt': 'Dernière observation confirmée', // 12ae3fcf
    'recovery.previousFailure': 'Échec enregistré précédemment', // 99383f28
    'recovery.checkStatus': 'Vérifier cette opération', // 6378818d
    'recovery.phase.accepted': 'Demande de mise à jour enregistrée', // ebe42e99
    'recovery.phase.running': 'Dernière étape enregistrée : mise à jour en cours', // 70e8a7c6
    'recovery.phase.recovering': 'Dernière étape enregistrée : récupération en cours', // ac2a61c2
    'recovery.phase.recovered': 'Retour à la version précédente confirmé', // e00ede9e
    'recovery.phase.succeeded': 'Mise à jour confirmée', // 0e286b01
    'recovery.phase.failed': 'La mise à jour a échoué', // ee51964d
    'recovery.phase.recovery_required': 'La récupération demande une intervention', // cff0ef5f
    'recovery.next.accepted': 'Le serveur a enregistré cette demande. Cette page suit automatiquement la même opération ; elle ne l’envoie pas une deuxième fois.', // 18bd061e
    'recovery.next.running': 'Aux dernières nouvelles, le serveur travaillait sur cette mise à jour. Attendez le prochain résultat enregistré ; consulter cette page ne la relance pas.', // c9cd6286
    'recovery.wait.initializing': 'Dernière étape enregistrée : attente de l’initialisation du système d’exploitation', // 607b6d86
    'recovery.wait.starting': 'Dernière étape enregistrée : attente de la fin du démarrage du serveur', // 2e1ad8d3
    'recovery.wait.stopping': 'Dernière étape enregistrée : attente de l’arrêt complet du système d’exploitation', // 545bc200
    'recovery.automatic.pausedTitle': 'Dernier état enregistré : récupération automatique suspendue', // c1627ca8
    'recovery.automatic.pausedHelp': 'Les trois tentatives de récupération automatique ont été utilisées sans résultat confirmé. La récupération automatique n’en lancera pas d’autre. Le propriétaire du serveur doit intervenir.', // 599e28e1
    'recovery.automatic.cause.panel_start_unverified': 'La mise à jour a été appliquée, mais le panneau de la nouvelle version n’a pas démarré, et la fin de la mise à jour a été retentée jusqu’à la limite prévue. Le propriétaire du serveur doit lire le journal du panneau sur le serveur avec sudo journalctl -u celikpanel-panel -n 50. Tant que la cause n’est pas corrigée, une nouvelle tentative répète le même démarrage. À partir de ce point, aucun retour à la version précédente n’est pris en charge.', // 86148175
    'recovery.automatic.cause.update_finishing_scheduler': 'La nouvelle version est installée et en cours d’exécution, mais la réactivation du renouvellement automatique des certificats (Certbot) n’a pas été confirmée après les tentatives automatiques ; le renouvellement peut donc rester désactivé tant que cette étape n’est pas terminée. Le journal de récupération indique ce qui l’a bloquée, par exemple une modification de certbot.timer faite pendant la mise à jour.', // d9fa91d1
    'recovery.automatic.cause.candidate_panel_startup_check_failed': 'Le panneau de la nouvelle version a échoué à son contrôle au démarrage avant toute mise en service, et le retour automatique à la version précédente ne s’est pas terminé. Le journal de récupération montre ce qui l’a bloqué ; une nouvelle tentative poursuit ce même retour à la version précédente.', // 443aeeab
    'recovery.automatic.inspect': 'Sur ce serveur, ouvrez un terminal et consultez le journal de récupération (si vous êtes connecté en tant que root, omettez sudo) :', // 988b7b24
    'recovery.automatic.resume': 'Corrigez la cause indiquée, puis utilisez la commande de relance à usage unique que ce journal affiche pour cette opération. Elle poursuit la récupération existante. Cette page en vérifie le résultat ; vérifier ou recharger ne relance pas la récupération.', // 2fd5616f
    'recovery.automatic.retryTitle': 'Dernier état enregistré : la récupération automatique va réessayer', // 53f75932
    'recovery.automatic.retryHelp': 'La dernière tentative de récupération automatique ne s’est pas terminée. Le serveur relance de lui-même cette même opération, normalement environ 30 secondes après la fin de la tentative précédente, jusqu’à trois tentatives au total. Il n’y a rien à faire pour l’instant : le propriétaire du serveur ne doit intervenir que si la récupération automatique se suspend. Cette page vérifie le résultat ; vérifier ou recharger ne lance rien.', // f7427c25
    'recovery.automatic.renewal': 'Le renouvellement automatique des certificats (Certbot) a été arrêté pour cette mise à jour. Le journal de récupération indique s’il a été remis dans son état d’avant la mise à jour ou s’il reste arrêté jusqu’à la fin de cette opération.', // 658a432f
    'recovery.automatic.renewalOff': 'Le renouvellement par Certbot était déjà désactivé avant cette mise à jour ; elle ne l’a pas arrêté.', // 9b879df4
    'recovery.automatic.pausingTitle': 'Dernier état enregistré : la récupération automatique termine sa dernière tentative', // 3dbeb4ec
    'recovery.automatic.pausingHelp': 'Il ne reste aucune tentative automatique. D’ici une minute environ, le serveur enregistre la suspension avec l’étape suivante et la commande de relance ; il n’y a rien à faire avant.', // 110a890b
    'recovery.reason.update_preflight_refused': 'Arrêtée par un contrôle en lecture seule, avant toute modification', // 331ce60c
    'recovery.automatic.cause.recovery_runtime_preflight_failed': 'La mise à jour s’est arrêtée à son contrôle en lecture seule, avant que la version installée ne soit modifiée ; cet arrêt ne demande aucune récupération.', // 5ba27f4c
    'recovery.reason.recovery_runtime_preflight_failed': 'La mise à jour s’est arrêtée à son contrôle en lecture seule, avant que la version installée ne soit modifiée', // 88c38628
    'recovery.failure.recovery_runtime_preflight_failed.stopped': 'La mise à jour s’est arrêtée à son contrôle en lecture seule, avant que la version installée ne soit modifiée et qu’aucun service ne soit arrêté. Le serveur continue avec la version qu’il avait, et il ne se passe plus rien pour cette opération. Le motif est affiché avec cette mise à jour sur la page des mises à jour du panneau ; le propriétaire du serveur ne doit intervenir que si ce motif désigne une situation propre à ce serveur. Relancer la mise à jour est sans danger.', // 6ab6de9f
    'recovery.wait.next': 'Cette attente ne demande aucune action. Le minuteur de récupération du serveur vérifiera à nouveau la même opération quand le système d’exploitation sera prêt. La récupération n’est pas encore terminée ; cette page en vérifie automatiquement le résultat.', // bb0138f1
    'recovery.next.recovering': 'Le serveur a signalé en dernier une récupération automatique. Attendez un résultat de récupération confirmé avant de lancer une autre opération.', // 6baef990
    'recovery.next.recovered': 'Le serveur a confirmé le rétablissement de la version précédente. Rechargez CelikPanel pour vérifier l’accès au panneau.', // bdb911a3
    'recovery.next.succeeded': 'Le serveur a confirmé cette mise à jour. Rechargez CelikPanel pour charger l’interface installée.', // 2e5c5ad3
    'recovery.next.failed': 'Le propriétaire du serveur doit consulter le journal de mise à jour à l’aide de cet ID d’opération. Conservez l’ID et vérifiez le résultat de la récupération avant de relancer une mise à jour.', // f1519ed5
    'recovery.next.recovery_required': 'Le propriétaire du serveur doit consulter le journal de récupération de cette opération. Conservez l’ID d’opération ; ne lancez pas d’autre mise à jour tant que la récupération n’est pas confirmée.', // 5513f9ff
    'recovery.reason.update_failed': 'Échec de la mise à jour', // e58282fd
    'recovery.reason.recovery_failed': 'Échec de la récupération', // f8ec24c5
    'recovery.reason.recovery_incomplete': 'La récupération n’est pas confirmée', // 0f7c4993
    'recovery.reason.candidate_panel_startup_check_failed': 'Le panneau de la nouvelle version a échoué à son contrôle au démarrage', // 53ab6616
    'recovery.reason.panel_start_unverified': 'Le panneau de la nouvelle version n’a pas démarré après la mise à jour', // 1348e9a7
    'recovery.reason.update_finishing_scheduler': 'La réactivation du renouvellement automatique des certificats n’a pas été confirmée au premier essai', // a4103e38
    'recovery.failure.candidate_panel_startup_check_failed.returning': 'Le panneau de la nouvelle version a échoué à son contrôle au démarrage avant toute mise en service. Le serveur revient automatiquement à la version précédente ; il n’y a rien à faire sur le serveur. Cette page suit la même opération jusqu’au résultat confirmé.', // 88c59f61
    'recovery.failure.candidate_panel_startup_check_failed.recovered': 'Le panneau de la nouvelle version a échoué à son contrôle au démarrage avant toute mise en service ; le serveur est donc revenu automatiquement à la version précédente. Celle-ci continue de fonctionner et il n’y a rien à faire sur le serveur. Si vous signalez ce problème, joignez la ligne du motif affichée pour cette mise à jour sur la page des mises à jour.', // 950d31e6
    'recovery.failure.panel_start_unverified.pending': 'La mise à jour a été appliquée, mais le panneau de la nouvelle version n’a pas démarré. Le propriétaire du serveur doit lire le journal du panneau sur le serveur avec sudo journalctl -u celikpanel-panel -n 50. La fin de la mise à jour est retentée automatiquement jusqu’à la limite prévue ; ensuite, le journal de récupération affiche une commande de relance à usage unique. À partir de ce point, aucun retour à la version précédente n’est pris en charge.', // d0dbcf78
    'recovery.failure.update_finishing_scheduler.pending': 'La nouvelle version est installée et en cours d’exécution. Une dernière étape, la réactivation du renouvellement automatique des certificats, n’a pas été confirmée au premier essai, et le serveur la répète de lui-même. Il n’y a rien à faire.', // a1792bec
    'app.pageLoadFailed': 'Cette section n’a pas pu être chargée. CelikPanel a peut-être été mis à jour pendant que cet onglet était ouvert.', // cf4edb27
    'app.reload': 'Recharger CelikPanel', // b33b5a60
    'recovery.waitingHelp': 'Le panneau n’a pas encore répondu. CelikPanel s’ouvre dès qu’il répond ; vous n’avez rien à faire.', // 85407447
    'recovery.waitingProlonged': 'Cela dure depuis plus d’une demi-minute. Vous pouvez aussi recharger CelikPanel ; si le panneau ne répond toujours pas, l’administrateur du serveur vérifie que le service CelikPanel est en cours d’exécution.', // f753a29b
    'recovery.loadingTitle': 'Ouverture de CelikPanel', // 74e25e99
    'recovery.loadingHelp': 'Votre session est confirmée et le panneau est prêt. L’interface est encore en cours de chargement et s’ouvre d’elle-même.', // 37f33f36
    'nav.dashboard': 'Tableau de bord', // 67b69646
    'nav.domains': 'Domaines', // ced67718
    'nav.databases': 'Bases de données', // 61d2afe2
    'nav.services': 'Composants', // a150ce22
    'nav.users': 'Utilisateurs', // 6b0cc904
    'nav.audit': 'Journal d’audit', // e4d36f9a
    'nav.addons': 'Boutique', // ee7da936
    'login.totpLabel': 'Code d’authentification', // 4369e05c
    'login.totpHint': 'Saisissez le code à 6 chiffres de votre application d’authentification.', // 535dec14
    'login.useRecovery': 'Utiliser un code de récupération', // 883b556c
    'login.useAuthenticator': 'Utiliser le code d’authentification', // 1a4fb78e
    'login.recoveryLabel': 'Code de récupération', // 5bda8302
    'login.recoveryHint': 'Saisissez l’un de vos codes de récupération enregistrés. Il ne fonctionne qu’une seule fois.', // 3964ff52
    'login.invalidCode': 'Code incorrect. Réessayez.', // 497de255
    'login.verify': 'Vérifier', // eea2745e
    'panelUpdate.title': 'Mises à jour de CelikPanel', // bd653f01
    'panelUpdate.notice.sidebar': 'Mise à jour disponible · {version}', // 7ab9024c
    'panelUpdate.targetVersion': 'Version cible', // 2acb4eb2
    'panelUpdate.sessionExpired': 'La session a pris fin. Après votre reconnexion, le suivi de la même opération continuera.', // 10be2ec8
    'panelUpdate.sessionExpiredBeforeStart': 'La session a pris fin avant que la mise à jour ne soit acceptée. Reconnectez-vous et recherchez les mises à jour.', // a57bcb49
    'panelUpdate.adminOnly': 'Cette opération est réservée au compte administrateur principal.', // 76178ae9
    'panelUpdate.timeout': 'Le délai de réponse est dépassé ; la même demande est toujours suivie.', // e6e2cd80
    'panelUpdate.busy': 'Une autre opération est en cours sur le serveur.', // a2d15da4
    'err.PANEL_UPDATE_UNAVAILABLE': 'La confiance dans les mises à jour signées n’est pas disponible pour cette installation. Ouvrez Serveur → Sécurité et consultez « Confiance dans les mises à jour signées ».', // bd5dbd07
    'err.PANEL_UPDATE_BUSY': 'Une autre opération est en cours sur le serveur. Attendez qu’elle se termine, puis vérifiez à nouveau.', // 80943435
    'err.PANEL_UPDATE_TARGET_CHANGED': 'La cible de la mise à jour signée a changé. Recherchez à nouveau les mises à jour avant de confirmer.', // ca17500b
    'panelUpdate.rateLimited': 'Trop de demandes ont été envoyées. Le suivi reprendra dans un instant.', // d2054dea
    'panelUpdate.restarting': 'Le panneau ou l’agent est peut-être en train de redémarrer ; la même opération est toujours suivie.', // 906ab236
    'panelUpdate.invalidResponse': 'La demande de mise à jour n’a pas pu être confirmée.', // 52fa5ac8
    'panelUpdate.notFoundYet': 'L’enregistrement de la demande n’est pas encore visible ; la même demande est suivie automatiquement.', // 9a64868b
    'panelUpdate.notAccepted': 'Aucune demande enregistrée n’est apparue dans le délai de vérification prévu. La mise à jour n’a pas été acceptée ; vérifiez à nouveau.', // 9679869f
    'panelUpdate.identityMismatchCleared': 'La mise à jour que suivait ce navigateur est déjà terminée sur le serveur ; le navigateur a donc cessé de la suivre. Rien d’autre n’a changé. Recherchez à nouveau les mises à jour pour voir où en est le panneau.', // 8c65526f
    'panelUpdate.succeeded': 'La mise à jour est terminée. Le panneau et l’agent ont redémarré avec la nouvelle version.', // a9bb2d3e
    'panelUpdate.reloading': 'La mise à jour est terminée. Rechargement de cette page avec {version}…', // 07b0d09a
    'panelUpdate.failed': 'La mise à jour n’a pas pu être terminée.', // 5ba6e342
    'panelUpdate.dismissFailure': 'Fermer la notification', // 345ebd39
    'panelUpdate.failureAcknowledgement': 'Fermer cette notification vous permet de consulter à nouveau les mises à jour. Cela n’en lance pas une autre.', // a1e509b7
    'panelUpdate.packageManagerBusy': 'Une opération sur les paquets était en cours sur le serveur. CelikPanel s’est arrêté avant de modifier la version installée ou ses données. Attendez la fin de cette opération, puis réessayez depuis Paramètres → Mises à jour de CelikPanel.', // e6cca3ca
    'panelUpdate.running': 'La mise à jour est en cours d’application ; le panneau peut être brièvement indisponible.', // 0fb57040
    'panelUpdate.queued': 'La mise à jour est en file d’attente.', // 8efb946a
    'panelUpdate.connectionLost': 'La connexion a été interrompue ; le panneau est peut-être en train de redémarrer. La même opération sera suivie.', // d1057939
    'panelUpdate.markerFailed': 'L’identifiant de la demande n’a pas pu être enregistré dans le navigateur ; la mise à jour n’a pas été lancée.', // 2be5a911
    'panelUpdate.sending': 'Envoi de la demande de mise à jour…', // 63f80ebf
    'panelUpdate.accepted': 'La demande a été acceptée ; le suivi sécurisé de l’état a commencé.', // 7d114a7e
    'panelUpdate.watch': 'Navigation possible ; mises à jour verrouillées.', // e6c60200
    'panelUpdate.tracking.reading': 'Lecture de l’état de cette mise à jour sur le serveur…', // 0dda01cf
    'panelUpdate.tracking.verifyingTitle': 'Mise à jour installée, en cours de confirmation', // 58236310
    'panelUpdate.tracking.verifying': '{version} est installée et ce panneau l’exécute. La mise à jour est en cours de confirmation et n’est pas encore terminée ; cet avis la suit de lui-même. Vous n’avez rien à faire.', // d982f7c2
    'panelUpdate.tracking.unknown': 'L’état de cette mise à jour n’a pas pu être lu à l’instant ; on ne sait donc pas si elle est encore en cours ou terminée. Cet avis relit l’état de lui-même ; ne lancez pas d’autre mise à jour.', // f3413410
    'panelUpdate.tracking.restarting': 'Le panneau redémarre dans le cadre de la mise à jour. Cette page se reconnecte d’elle-même ; vous n’avez à cliquer sur rien.', // 405644e6
    'panelUpdate.tracking.restartOverdue': 'Le panneau ne répond pas depuis plus longtemps qu’une mise à jour ne le demande normalement pour le redémarrer. Cela ne signifie pas que la mise à jour a échoué : le serveur en conserve l’enregistrement, et cet avis continue de le lire de lui-même. Si le panneau ne répond toujours pas, vérifiez sur le serveur s’il est en cours d’exécution : sudo systemctl status celikpanel-panel.', // c60b1156
    'panelUpdate.lastRead': 'Dernière lecture', // 6c1b8968
    'panelUpdate.steps.label': 'Étapes de la mise à jour', // bfadb7b8
    'panelUpdate.steps.title': 'Mise à jour vers {version}', // c42820b8
    'panelUpdate.steps.download': 'Télécharger le paquet de mise à jour', // 0f536e0b
    'panelUpdate.steps.verify': 'Vérifier la signature et les sommes de contrôle', // fae6524e
    'panelUpdate.steps.prepare': 'Contrôler le serveur avant l’installation', // f52d8fbe
    'panelUpdate.steps.restart': 'Installer la nouvelle version et redémarrer le panneau', // 7843a9a2
    'panelUpdate.steps.confirm': 'Vérifier la nouvelle version', // b8a36d0a
    'panelUpdate.steps.prepareWaits': 'Si une autre modification du serveur ou le gestionnaire de paquets du serveur (par exemple les mises à jour automatiques) est encore au travail, la mise à jour attend (jusqu’à une minute à chaque contrôle), puis continue d’elle-même ou s’arrête sans rien modifier. Il n’y a rien à faire.', // ed478b4e
    'panelUpdate.steps.restarting': 'Le panneau redémarre ; cette étape peut prendre quelques minutes. Cette page se reconnecte d’elle-même.', // e9c50351
    'panelUpdate.steps.locked': 'Les autres pages restent verrouillées pendant la mise à jour.', // d18dbb66
    'panelUpdate.steps.updated': 'Mis à jour vers {version}', // da0fcccd
    'panelUpdate.steps.state.done': 'terminé', // a4c3ed04
    'panelUpdate.steps.state.running': 'en cours', // 2b6b853c
    'panelUpdate.steps.state.pending': 'pas encore commencé', // e87e60a7
    'panelUpdate.steps.state.retrying': 'répétition automatique', // e16949ee
    'panelUpdate.steps.retrying': 'Répétition automatique (tentative {attempt} sur {max})', // 585d3344
    'panelUpdate.steps.retryingPlain': 'Répétition automatique', // d78d4d71
    'panelUpdate.steps.repeated': 'Une étape a été répétée automatiquement ; il n’y a rien à faire.', // 7dac2c4e
    'panelUpdate.canonicalChecking': 'Recherche de mises à jour non terminées...', // 5b0f042e
    'panelUpdate.interactionLocked': 'La navigation est temporairement verrouillée pendant la vérification de cette mise à jour. Elle se déverrouille d’elle-même au bout de deux minutes ; tant que l’on sait que la mise à jour est en cours, elle reste verrouillée jusqu’à la fin de celle-ci, au plus tard six minutes après le début. Le suivi continue.', // b472b151
    'panelUpdate.ambiguous': 'La réponse au lancement est incertaine. Cette demande ne sera pas répétée ; son état exact sur le serveur sera suivi.', // b191cc8a
    'panelUpdate.outcome.rolledBackTitle': 'Mise à jour non terminée ; version précédente rétablie', // cd20f0e0
    'panelUpdate.outcome.rolledBack': 'La mise à jour vers {target} ne s’est pas terminée. Le serveur est revenu automatiquement à {previous} et l’exécute maintenant. Les données du panneau proviennent de la copie faite avant la mise à jour ; les modifications faites dans le panneau après le début de la mise à jour ne sont donc pas conservées.', // be9fcd53
    'panelUpdate.outcome.cause.candidate_panel_startup_check_failed': 'Cause : le panneau de la nouvelle version a échoué à son contrôle au démarrage avant toute mise en service.', // 3c7522fe
    'panelUpdate.outcome.cause.panel_start_unverified': 'Cause : le panneau de la nouvelle version n’a pas démarré ni répondu après l’application de la mise à jour.', // 63cdb128
    'panelUpdate.outcome.cause.update_finishing_scheduler': 'Cause : la réactivation du renouvellement automatique des certificats n’a pas été confirmée après l’installation de la nouvelle version.', // 94f268a2
    'panelUpdate.finishing.title': 'Fin de la mise à jour', // d3b23957
    'panelUpdate.finishing.body': '{version} est installée et en cours d’exécution. Une dernière étape, la réactivation du renouvellement automatique des certificats, n’a pas été confirmée au premier essai. Le serveur la répète de lui-même. Il n’y a rien à faire ; cette page s’actualise d’elle-même.', // 172bcd46
    'panelUpdate.outcome.checkingTitle': 'Vérification du résultat de la mise à jour', // fe122a4f
    'panelUpdate.details': 'Détails', // 45989de4
    'panelUpdate.outcome.cause.generic': 'Cause : la mise à jour a échoué avant de se terminer ; le serveur n’a pas enregistré de cause plus précise.', // c9cef32d
    'panelUpdate.outcome.rolledBackNext': 'Il n’y a rien à faire sur le serveur, et la mise à jour peut être relancée : c’est la même mise à jour qui s’exécute, donc le résultat ne change que si la cause se trouvait sur ce serveur et a été corrigée.', // ff2d1e00
    'panelUpdate.outcome.rolledBackResume': 'Rien ne reprend automatiquement : le serveur reste sur {previous}. Quand une version plus récente est publiée, « Rechercher les mises à jour » la propose.', // 943abc66
    'panelUpdate.outcome.followsRecovery': 'Cet avis suit l’enregistrement de récupération du serveur pour cette mise à jour et s’actualise de lui-même. Il ne lance rien.', // 2f8f03f1
    'panelUpdate.outcome.unknownResult': 'Le serveur n’a pas encore communiqué de résultat de récupération pour cette mise à jour ; on ne sait donc pas quelle version il exécute maintenant. Cet avis vérifie à nouveau de lui-même ; ne lancez pas d’autre mise à jour avant qu’un résultat n’apparaisse.', // 64c88e8d
    'panelUpdate.outcome.checking': 'Lecture de l’enregistrement de récupération du serveur pour cette mise à jour…', // 6776948a
    'panelUpdate.outcome.serverMessage': 'Le serveur a indiqué : {message}', // ee1cca3b
    'panelUpdate.outcome.cause.recovery_runtime_preflight_failed': 'Cause : la mise à jour s’est arrêtée à son contrôle en lecture seule, avant que la version installée ne soit modifiée.', // dcd98da7
    'panelUpdate.outcome.stoppedTitle': 'Mise à jour arrêtée avant toute modification de la version installée', // fad92618
    'panelUpdate.outcome.stopped': 'La mise à jour vers {target} s’est arrêtée à son contrôle en lecture seule, avant que la version installée ne soit modifiée et qu’aucun service ne soit arrêté. Le serveur exécute {previous} comme avant.', // bf54fd47
    'panelUpdate.outcome.preflightStep.mode': 'Motif : un type de contrôle que l’outil de récupération ne connaît pas lui a été demandé ; il n’a donc pas contrôlé l’installation.', // 720c0a95
    'panelUpdate.outcome.preflightStep.owner': 'Motif : le contrôle en lecture seule ne s’exécutait pas avec les droits d’administrateur (root) du serveur ; il n’a donc pas pu lire l’installation.', // fb325118
    'panelUpdate.outcome.preflightStep.panel_database_check': 'Motif : le contrôle en lecture seule de la base de données du panneau n’a pas réussi.', // f05be063
    'panelUpdate.outcome.preflightStep.agent_ledger_check': 'Motif : le contrôle en lecture seule du registre des opérations de l’agent n’a pas réussi ; une autre opération est peut-être encore en cours.', // 01ae6b23
    'panelUpdate.outcome.preflightStep.owner_metadata_probe': 'Motif : le propriétaire ou les permissions des fichiers installés de CelikPanel n’ont pas pu être vérifiés.', // 1cd98538
    'panelUpdate.outcome.preflightStep.runtime_selection': 'Motif : l’environnement de récupération sélectionné n’a pas pu être vérifié.', // 82446eca
    'panelUpdate.outcome.preflightStep.runtime_revalidation': 'Motif : l’environnement de récupération sélectionné n’a pas pu être vérifié une deuxième fois pendant le contrôle.', // f89e8b20
    'panelUpdate.outcome.preflightStep.release_boundary': 'Motif : le verrou de mise à jour, ou l’absence d’une autre mise à jour en attente, n’a pas pu être vérifié.', // 426e427e
    'panelUpdate.outcome.preflightStep.material_support': 'Motif : l’environnement de récupération sélectionné ne prend pas en charge les données de récupération de cette mise à jour.', // d1ec5048
    'panelUpdate.outcome.preflightStep.database_support': 'Motif : l’environnement de récupération sélectionné ne prend pas en charge la migration de base de données de cette mise à jour.', // 4b9d0b0b
    'panelUpdate.outcome.preflightStep.database_metadata': 'Motif : les métadonnées de la base de données du panneau ne sont pas prises en charge pour la migration de cette mise à jour.', // 239061d2
    'panelUpdate.outcome.reasonLoading': 'Lecture du motif…', // 752ef5f1
    'panelUpdate.outcome.preflightStep.generic': 'Motif : un contrôle en lecture seule n’a pas pu vérifier l’installation actuelle.', // 82d77493
    'panelUpdate.outcome.stoppedNext': 'Il n’y a rien à faire sur le serveur, sauf si le message du serveur ci-dessous désigne une situation propre à ce serveur, par exemple une autre opération encore en cours ou le gestionnaire de paquets occupé : dans ce cas, attendez la fin ou corrigez-la d’abord.', // dce7588e
    'panelUpdate.outcome.stoppedResume': 'Rien ne reprend automatiquement. Relancer la mise à jour vers {target} est sans danger.', // f3a3e4cc
    'panelUpdate.outcome.preflightNext.application_compatibility': 'Vos sites, votre messagerie et votre DNS continuent de fonctionner avec {previous}. Il n’y a rien à faire sur le serveur ; laissez ses fichiers de messagerie et de DNS tels quels. Relancer {target} s’arrête de la même façon.', // 1b228da2
    'panelUpdate.outcome.preflightResume.application_compatibility': 'La correction se fait dans CelikPanel, pas sur votre serveur : quand une version plus récente est publiée, la carte des mises à jour la propose et vous la lancez comme d’habitude. Si vous signalez ce problème, joignez la ligne qui figure sous Détails.', // 8d57377a
    'nav.settings': 'Paramètres', // 74a883a0
    'nav.menu': 'Menu', // 99af6606
    'nav.collapse': 'Réduire le menu', // d6b66785
    'nav.expand': 'Développer le menu', // cbe9ba79
    'common.sudoNote': 'Si vous êtes connecté en tant que root, omettez sudo.', // 558f545f
    'nav.monitoring': 'Surveillance', // 1dc83f60
    'nav.serverSetup': 'Configuration du serveur', // 69cac9ff
    'nav.dnsPeers': 'DNS et serveurs associés', // c4fc6cd6
    'nav.security': 'Sécurité', // 8f6fb4eb
    'nav.maintenance': 'Maintenance', // 17ccfa5b
    'nav.mailBackups': 'Sauvegardes des e-mails', // 954df952
    'nav.account': 'Mon compte', // b53181a4
    'nav.help': 'Guide d’utilisation', // 86a2a9ba
    'nav.group.hosting': 'Hébergement', // b4ec9bba
    'nav.group.server': 'Serveur', // aef7de28
    'login.subtitle': 'Connectez-vous à votre panneau de contrôle', // f3f98056
    'login.username': 'Nom d’utilisateur', // e3b89e9d
    'login.password': 'Mot de passe', // e7cf3ef4
    'login.showPassword': 'Afficher le mot de passe', // 6aeaa6a5
    'login.hidePassword': 'Masquer le mot de passe', // a60a56c5
    'login.signIn': 'Se connecter', // bfd402b2
    'login.forgot': 'Mot de passe oublié ?', // 30c1d8d3
    'login.signingIn': 'Connexion…', // 8b9d3de8
    'login.invalid': 'Nom d’utilisateur ou mot de passe incorrect.', // 45b71fe9
    'login.failed': 'La connexion a échoué. Réessayez.', // d067d2d3
    'login.tooMany': 'Trop de tentatives. Attendez un instant, puis réessayez.', // c21bdfaa
    'theme.label': 'Thème', // efb52e71
    'theme.light': 'Clair', // dbcd5e7b
    'theme.dark': 'Sombre', // 60acc53f
    'theme.system': 'Système', // 6725e7bb
    'theme.skin': 'Style', // 7e744141
    'theme.skin.celik': 'Celik', // ca23b986
    'theme.skin.sky': 'Ciel', // b72804af
    'theme.skin.forest': 'Forêt', // eed88b3a
    'theme.skin.amber': 'Ambre', // a5cccbce
    'lang.label': 'Langue', // a4fe6526
    'user.logout': 'Se déconnecter', // 48f0d3d3
    'role.admin': 'Administrateur', // e7d3e769
    'role.reseller': 'Revendeur', // 6171ba98
    'role.customer': 'Client', // bf376338
    'role.additional_user': 'Utilisateur', // b512d97e
    'dashboard.serverInfo': 'Informations sur le serveur', // 07879276
    'dashboard.hostname': 'Nom d’hôte', // 2db53355
    'dashboard.ipv4': 'Adresse IPv4', // fa2e69b5
    'common.days': 'd', // 18ac3e73
    'common.hours': 'h', // aaa94026
    'common.minutes': 'm', // 62c66a7a
    'common.loading': 'Chargement…', // ba3bbbe1
    'common.error': 'Un problème est survenu.', // 0c953ab3
    'common.goFix': 'Corriger', // 8c6c8d92
    'common.andMore': '+{n} de plus', // 405502ba
    'err.license_required': 'Une licence de serveur active est nécessaire pour utiliser le panneau. Les services existants et les tâches planifiées continuent de fonctionner. L’administrateur de votre serveur doit activer ou renouveler la licence.', // 999f9754
    'err.AUTH_REQUIRED': 'Votre session a expiré. Reconnectez-vous.', // 5b3ca855
    'err.ADMIN_ONLY': 'Cette action nécessite un administrateur.', // b5ee473a
    'err.ACCOUNT_SUSPENDED': 'Ce compte est suspendu.', // 904a64bb
    'err.INTERNAL': 'Le serveur a rencontré une erreur interne. Réessayez ; si elle persiste, consultez les journaux du panneau.', // b1791654
    'err.AGENT_UNREACHABLE': 'L’agent CelikPanel de ce serveur est injoignable ; cette demande n’a donc pas été exécutée et rien n’a été modifié. Le propriétaire du serveur le vérifie avec sudo systemctl status celikpanel-agent et le redémarre avec sudo systemctl restart celikpanel-agent (seul l’agent redémarre). Réessayez ensuite.', // e73c3c2c
    'err.PLATFORM_CAPABILITY_UNAVAILABLE': 'Cette opération n’est pas disponible sur la plateforme du serveur connecté.', // 0ece60bb
    'err.PLATFORM_IDENTITY_UNAVAILABLE': 'L’identité de la plateforme du serveur connecté n’a pas pu être vérifiée. Réessayez ; si le problème persiste, vérifiez la connexion à l’agent.', // 63ffb5c7
    'err.SERVICE_STATE_UNVERIFIED': 'Les données enregistrées sur les composants de ce serveur n’ont pas pu être vérifiées ; elles ne sont donc pas affichées et rien n’a été modifié. CelikPanel contrôle à nouveau les composants de lui-même tant que le tableau de bord, la page Composants ou la page d’un composant est ouverte ; rouvrez cette page après ce contrôle.', // eceabd50
    'err.HOST_MUTATION_BUSY': 'Une autre modification du serveur ou une tâche de paquets du système d’exploitation est encore en cours. Attendez qu’elle se termine, puis réessayez.', // b947cb18
    'err.HOST_MUTATION_BUSY.package_manager_active': 'Le gestionnaire de paquets de ce serveur est occupé : une tâche de paquets est encore en cours sur ce serveur. Attendez qu’elle se termine, puis réessayez.', // 9d5800a2
    'err.HOST_MUTATION_BUSY.agent_mutation_active': 'Une autre modification de CelikPanel est encore en cours sur ce serveur. Attendez qu’elle se termine, puis réessayez.', // 041a3228
    'err.HOST_MUTATION_BUSY.panel_operation_active': 'Une autre opération de CelikPanel est encore en cours. Attendez qu’elle se termine, puis réessayez.', // e3e03b69
    'err.HOST_MUTATION_BUSY.host_lock_busy': 'Une modification inachevée bloque encore ce serveur, et attendre n’y changera rien. Redémarrer le serveur lève le blocage ; s’il revient, il faut examiner le problème.', // 0989899e
    'err.HOST_MUTATION_UNAVAILABLE': 'CelikPanel n’a pas pu vérifier de façon sûre que le serveur est prêt pour des modifications. Rechargez la page et réessayez.', // 4332d822
    'err.service_operation_busy': 'Une autre opération sur les paquets est déjà en cours. Attendez qu’elle se termine.', // bdd3f3ad
    'err.service_operation_busy.agent_startup': 'Le serveur termine ses tâches de démarrage après la mise à jour ou le redémarrage. Il n’y a rien à faire : cela se termine automatiquement en une minute ou deux. Cliquez ensuite à nouveau sur le même bouton.', // afde54bb
    'err.service_operation_busy.agent_held': 'Rien n’a été lancé : l’agent du serveur retient toutes les modifications, car il n’a pas pu prouver ce qu’une modification inachevée a laissé sur ce serveur. Les sites web, la messagerie et le DNS continuent de fonctionner. Vous, le propriétaire du serveur : exécutez sur le serveur sudo systemctl restart celikpanel-agent. Seul l’agent redémarre, et il termine son contrôle au démarrage. Cliquez ensuite à nouveau sur le même bouton.', // b9170217
    'err.service_operation_request_conflict': 'Cet identifiant de demande appartient déjà à une autre opération sur les paquets. Rechargez la page et réessayez.', // a483966e
    'err.service_operation_runner_panicked': 'L’opération sur les paquets s’est arrêtée de façon inattendue. L’état final de la machine doit être vérifié avant toute autre action.', // b209c04d
    'err.operation_state_persist_failed': 'L’état de l’opération sur les paquets n’a pas pu être enregistré. Vérifiez l’état de la machine avant toute autre action.', // fbd5ddd8
    'err.operation_start_failed': 'L’opération sur les paquets n’a pas pu être lancée.', // e456a849
    'err.service_install_failed': 'Le service n’a pas pu être installé et vérifié.', // 4ff5459c
    'err.node_runtime_install_failed': 'L’environnement d’exécution Node.js n’a pas pu être installé et vérifié.', // f8e88d16
    'err.vpn_users_not_applied': 'WireGuard est installé, mais CelikPanel n’a pas pu confirmer que sa liste d’utilisateurs a été appliquée. Vous, le propriétaire du serveur : corrigez ce qu’indique la ligne ci-dessous, puis ouvrez la page VPN et cliquez sur « Resynchroniser en toute sécurité ». Il n’est pas nécessaire de réinstaller WireGuard.', // 534494a6
    'err.vpn_users_held': 'WireGuard est installé, mais sa liste d’utilisateurs n’a pas pu être appliquée, et l’agent du serveur n’a pas pu prouver ce que la tentative a laissé sur le VPN en service. Tant qu’il n’a pas terminé son contrôle, il retient toute modification de ce serveur. Dès que l’agent accepte à nouveau les modifications, ouvrez la page VPN et cliquez sur « Resynchroniser en toute sécurité ». Il n’est pas nécessaire de réinstaller WireGuard.', // b0459a7e
    'err.mail_profile_install_failed': 'Le profil de messagerie n’a pas pu être installé et vérifié.', // 81b9c75a
    'common.buildHint': 'La révision git que ce panneau exécute. Elle provient du serveur en service ; elle change donc chaque fois qu’une nouvelle version compilée est réellement en ligne.', // e010199d
    'common.fullCommit': 'commit complet {commit}', // 07032aab
    'common.agentMismatch': 'agent différent', // d861842d
    'common.agentMismatchHint': 'Le service d’arrière-plan exécute une autre version compilée ({commit}) que le panneau. Relancez la mise à jour pour que les deux côtés concordent ; d’ici là, ils peuvent être en désaccord sur ce qui est autorisé.', // 7a02c23a
    'common.retry': 'Réessayer', // 942087cc
    'common.staleNotice': 'Ces informations n’ont pas pu être relues sur le serveur à l’instant ; ce qui s’affiche ci-dessous date donc de {time}. Rien n’a été modifié. Les commandes qui retirent ou modifient quelque chose sont désactivées jusqu’à la prochaine lecture.', // 9766527f
    'common.resultUnknown': 'La connexion a été coupée avant l’arrivée de la réponse ; on ne sait donc pas si la modification a été faite. Rien n’est envoyé une deuxième fois. Les informations affichées sont en cours de relecture ; vérifiez-les avant de répéter l’action.', // cd71a43b
    'common.resultUnknownRead': 'La connexion a été coupée avant l’arrivée de la réponse ; on ne sait donc pas si la modification a été faite. Rien n’a été envoyé une deuxième fois. Les informations affichées ici ont été relues à {time} : vérifiez-les avant de répéter l’action.', // 12347f57
    'common.resultUnknownMade': 'La connexion a été coupée avant l’arrivée de la réponse, et rien n’a été envoyé une deuxième fois. La relecture faite à {time} montre la modification : elle a donc été enregistrée. Il n’y a rien à renvoyer.', // 3473e121
    'common.resultUnknownNotMade': 'La connexion a été coupée avant l’arrivée de la réponse, et rien n’a été envoyé une deuxième fois. La relecture faite à {time} ne montre pas la modification ; rien n’indique donc qu’elle a été enregistrée. Votre saisie est toujours là. Si le serveur travaillait encore au moment de la coupure, la modification peut apparaître plus tard : vérifiez à nouveau avant de l’envoyer une deuxième fois.', // c891ef8e
    'common.resultUnknownUnread': 'La connexion a été coupée avant l’arrivée de la réponse ; on ne sait donc pas si la modification a été faite. Rien n’a été envoyé une deuxième fois. L’état actuel n’a pas pu être relu non plus ; les commandes qui modifient ou retirent quelque chose restent donc désactivées. Vérifiez à nouveau.', // 4a5ae3f2
    'common.checkAgain': 'Vérifier à nouveau', // fb7099ad
    'common.technicalDetails': 'Détails techniques', // 890ab358
    'common.cancel': 'Annuler', // 19766ed6
    'common.continue': 'Continuer', // 31fbef16
    'common.delete': 'Supprimer', // e2d0a549
    'operation.working': 'Travail en cours sur le serveur…', // 555d31de
    'rights.grantor.administrator': 'l’administrateur', // 3633d78a
    'rights.grantor.provider': 'votre hébergeur ({name})', // be4fbbc5
    'common.close': 'Fermer', // 7d9eb7ac
    'common.back': 'Retour', // 76900f1b
    'common.itemsTotalOne': '1 élément', // d1ecad4a
    'common.itemsTotal': '{n} éléments', // 9d073515
    'common.remove': 'Retirer', // c3812fc4
    'common.home': 'Accueil', // 3a786953
    'services.notChecked': 'Pas encore vérifié', // 881d23f6
    'common.copy': 'Copier', // e21f935f
    'nav.vpn': 'VPN', // 2762a067
    'dnssrv.continue': 'Continuer', // 31fbef16
    'services.install': 'Installer', // 569ca49f
    'services.installed': '{name} : installé.', // 1b88c332
    'services.operation.title': 'Installation de {name}', // cdcbe249
    'services.operation.removeTitle': 'Retrait de {name}', // 84acd2f6
    'services.operation.removeFailedTitle': '{name} : retrait interrompu', // adce3808
    'services.operation.removeHint': 'Personne n’a à intervenir. Retirés en premier : {together}. L’opération continue si vous fermez cette page ou si le panneau redémarre.', // 832f06af
    'services.operation.phase.removing': 'Retrait de {name}…', // 6adf7b35
    'services.operation.phase.removeSetting': 'Désactivation des analyses planifiées…', // 5646a17f
    'services.operation.phase.installingStep': 'Installation de {name}…', // 9a6d1018
    'services.operation.installTogetherHint': 'Personne n’a à intervenir. Installés en premier, dans cette même opération : {together}. Elle continue si vous fermez cette page ou si le panneau redémarre.', // 4dac5e59
    'services.operation.installTogetherKept': 'Installés avant l’étape en échec, et conservés : {names}. Cliquez à nouveau sur « Installer » après avoir corrigé la cause ; seul ce qui manque encore est installé.', // 9eb28986
    'services.operation.activeCheckInProgress': 'Le panneau vérifie encore si une opération sur les paquets est en cours. Réessayez dans un instant.', // 5869b007
    'services.operation.actionLocked': 'Une autre opération sur les paquets ou un contrôle de sécurité est déjà en cours.', // 0df1303f
    'services.operation.starting': 'Lancement de l’opération sur le serveur…', // c8c790f3
    'services.operation.running': 'Installation en cours…', // ce9c4dee
    'services.operation.recoveringRequest': 'Vérification que la demande d’installation précédente est bien parvenue au serveur…', // 53885bec
    'common.reloadPage': 'Recharger la page', // 437d0d63
    'login.panelAddressHint': 'Adresse HTTPS configurée pour ce panneau :', // b817f232
    'license.connectionRetry': 'Le dernier contrôle d’accès a échoué. Nouvel essai automatique ; la page actuelle est conservée tant que le dernier accès confirmé reste valable.', // 97b993b1
    'services.operation.reloadHelp': 'Recharger la page rétablit le suivi de l’opération enregistrée. Cela ne lance pas une autre installation.', // b7a98f28
    'services.operation.reconnecting': 'Connexion interrompue. Reconnexion sans déverrouiller le panneau…', // d8de1714
    'services.operation.reconnectingAuto': 'Cette page interroge le serveur d’elle-même toutes les quelques secondes ; vous n’avez à cliquer sur rien.', // d3b01c97
    'services.operation.reconnectSlow': 'Cette page n’a pas reçu de réponse exploitable du panneau depuis plus d’une minute ; le résultat de cette opération n’est donc pas encore connu. Cela ne signifie pas qu’elle a échoué : le serveur en conserve l’enregistrement, et cette page continue de l’interroger d’elle-même. Ne relancez pas l’opération. Si le panneau ne répond toujours pas, vérifiez sur le serveur s’il est en cours d’exécution : sudo systemctl status celikpanel-panel. S’il est arrêté, démarrez-le avec sudo systemctl start celikpanel-panel, puis rechargez cette page.', // af6b9a48
    'services.operation.refreshing': 'Opération terminée sur le serveur. Vérification de l’état actuel du service…', // 3f0cf1f1
    'services.operation.backgroundHint': 'L’installation se poursuit sur le serveur même si vous fermez ou rechargez cette page. À votre retour, cette page retrouve la même installation et en montre l’avancement ; elle n’en lance jamais une deuxième. Les autres modifications du panneau attendent que le résultat soit connu.', // 3d24a42f
    'services.operation.id': 'Opération : {id}', // f9fbf513
    'services.operation.dismiss': 'Fermer l’erreur d’installation', // 399c6e91
    'services.operation.startFailed': 'L’installation n’a pas pu être lancée. Le serveur n’a renvoyé aucune opération active.', // 11a1d23f
    'services.operation.recoveryStorageUnavailable': 'L’installation n’a pas été lancée. Ce navigateur n’autorise pas le panneau à conserver la petite note dont il a besoin pour suivre une installation après un rechargement de la page. Autorisez ce site à stocker des données dans votre navigateur, puis réessayez.', // 69394af3
    'services.operation.failedTitle': '{name} : échec de l’installation', // 8c734dae
    'services.operation.stoppedTitle': '{name} : installation interrompue', // 31e77313
    'services.operation.failedChecking': 'L’installation a échoué. Vérification de l’état dans lequel se trouve le service.', // 61527721
    'services.operation.failedCheckingHint': 'L’erreur est enregistrée. CelikPanel vérifie ce qui a changé avant d’autoriser une autre opération. L’installation ne redémarrera pas automatiquement.', // fddc1542
    'services.operation.failedConnectionHint': 'L’installation a échoué, et l’état dans lequel se trouve le service ne peut pas être vérifié pour le moment. Vérifiez la connexion entre le panneau et l’agent. CelikPanel relancera la vérification de l’état, pas l’installation.', // 325a2363
    'services.operation.stepLeftTitle': '{name} : installé, il reste une étape', // 99980f50
    'services.operation.stepLeftChecking': 'L’installation elle-même est terminée, mais une étape qui la suit ne l’est pas. Vérification de l’état dans lequel se trouve le service.', // 75fde470
    'services.operation.held': 'L’agent du serveur retient toutes les modifications de ce serveur.', // 89e39461
    'services.operation.heldHint': 'Les sites web, la messagerie et le DNS continuent de fonctionner. Vous, le propriétaire du serveur : exécutez sur le serveur sudo systemctl restart celikpanel-agent. Seul l’agent redémarre ; il termine son contrôle au démarrage, puis accepte à nouveau les modifications. Cette fenêtre vérifie d’elle-même et se ferme ; rien n’est installé une deuxième fois. Si elle est encore là une minute plus tard, l’agent en donne la raison : sudo journalctl -u celikpanel-agent -n 50.', // 263ed984
    'services.operation.uncertainHint': 'Le dernier état du serveur n’est pas confirmé. CelikPanel suit la même demande ; ne lancez pas une deuxième installation. Si cela persiste, vérifiez la connexion au serveur et utilisez l’ID d’opération pour consulter ses journaux.', // d4c93b10
    'services.operation.verifyingHint': 'L’opération est terminée sur le serveur. CelikPanel vérifie l’état actuel du service avant d’autoriser une autre modification. Attendre ce contrôle ne relance pas l’installation.', // b35ffc09
    'services.operation.failureNextStep': 'Suivez les instructions de récupération ci-dessus. Avant toute autre modification, consultez l’état du composant et les détails signalés. Fermer ce message ne relance pas l’opération.', // ab8e3fe0
    'services.operation.phase.scanning': 'Vérification des services installés…', // c1fd803a
    'services.operation.phase.syncing': 'Application de la configuration associée au service…', // bd7532e4
    'services.operation.phase.syncing_dns': 'Publication de la configuration DNS nécessaire…', // 4a7c76df
    'services.operation.phase.firewall_waiting': 'En attente : une autre modification est en cours ou le gestionnaire de paquets est occupé sur ce serveur ; la mise à jour du pare-feu attend donc et n’a rien lancé. Personne n’a à intervenir : elle continue d’elle-même dès que le serveur est libre.', // 13060a34
    'services.operation.phase.package_manager_waiting': 'En attente : une tâche de paquets est en cours sur ce serveur, par exemple la recherche de mises à jour du système lui-même. Cette opération n’a pas commencé et n’a rien modifié. Personne n’a à intervenir : elle démarre d’elle-même à la fin de cette tâche. Si l’attente dépasse une demi-minute, elle s’arrête et l’indique.', // ce7f090d
    'services.operation.failed': 'L’installation a échoué sur le serveur.', // dee8a39f
    'services.operation.resultUnknown': 'CelikPanel n’a pas pu confirmer le résultat d’une étape de cette installation ; il s’est donc arrêté au lieu de deviner. Il n’y a rien à vérifier ni à réparer sur le serveur pour cela. À faire de votre côté : relancez la même installation ; ce qui est déjà terminé est conservé et cette étape est appliquée une nouvelle fois. Si elle s’arrête une deuxième fois à la même étape, transmettez la ligne qui figure sous Détails à l’administrateur du serveur ou à l’assistance.', // fa34bca0
    'services.operation.phase.queued': 'En file d’attente sur le serveur…', // a1bcfd2d
    'services.operation.phase.running': 'Installation en cours…', // ce9c4dee
    'services.operation.phase.preparing': 'Préparation des paquets…', // 4ca0d085
    'services.operation.phase.downloading': 'Téléchargement des paquets…', // 47622a26
    'services.operation.phase.installing': 'Installation des paquets…', // 95de7a5b
    'services.operation.phase.configuring': 'Configuration du service…', // b10e30a9
    'services.operation.phase.starting': 'Démarrage du service…', // 7d86ad11
    'services.operation.phase.verifying': 'Vérification du service…', // 2d28b633
    'services.operation.phase.finalizing': 'Fin de l’installation…', // 18893c16
    'users.cancel': 'Annuler', // 19766ed6
    'imp.banner': 'Vous naviguez en tant que {name}.', // fd2d1100
    'imp.bannerBy': 'Vous voyez le panneau en tant que {name}. Vous êtes {operator} ; tout ce que vous faites ici est enregistré à votre nom.', // facafac1
    'imp.return': 'Revenir à mon compte', // d25cdda2
    'profile.changePassword': 'Changer le mot de passe', // 3f9c991f
    'profile.changeEmail': 'Changer l’adresse e-mail', // ff2ec261
    'profile.current': 'Mot de passe actuel', // 72ed2bd7
    'profile.new': 'Nouveau mot de passe', // 3dd9df44
    'profile.new2': 'Nouveau mot de passe (encore)', // 2b88114d
    'profile.mismatch': 'Les nouveaux mots de passe ne correspondent pas.', // 8298ff58
    'profile.changed': 'Mot de passe changé.', // a768c77b
    'profile.wrongCurrent': 'Le mot de passe actuel est incorrect.', // 7bd90cab
    'nav.import': 'Importation', // 2cff9baa
    'err.REQUEST_ID_REQUIRED': 'Cette page a été ouverte avant la mise à jour de CelikPanel ; le serveur n’a donc pas accepté la modification et rien n’a été modifié. Rechargez la page, puis refaites la modification.', // 7da7f7b9
    'err.REQUEST_ID_REUSED': 'Cette modification a été envoyée avec un identifiant que le serveur a déjà utilisé pour une autre modification ; elle n’a donc pas été effectuée. Rechargez la page, puis refaites la modification.', // 00a4acae
    'err.REQUEST_IN_PROGRESS': 'Cette modification est encore en cours sur le serveur. Elle n’a pas été lancée une deuxième fois. Attendez un peu, puis rechargez la page pour voir le résultat ; ne la renvoyez pas.', // 096f0bdd
    'err.REQUEST_OUTCOME_UNKNOWN': 'CelikPanel a redémarré ou est tombé en panne pendant cette modification ; on ne sait donc pas si elle a été menée à terme. Elle ne sera pas relancée automatiquement. Rechargez la page et vérifiez l’état actuel ; ne refaites la modification que si elle manque.', // 86d80130
    'err.REQUEST_COMPLETED_RESULT_NOT_RETAINED': 'Cette modification a déjà été faite ; elle n’a pas été faite une deuxième fois. Son résultat n’a été affiché qu’une seule fois et n’est pas conservé. Rechargez la page pour voir l’état actuel ; si vous avez encore besoin de ce qui a été affiché une seule fois (un mot de passe ou un fichier de configuration), créez-en un nouveau.', // fc8cd3cc
    'err.REQUEST_COMPLETED_RESULT_NOT_RETAINED.failed': 'Cette modification s’est déjà terminée par une erreur, et cette réponse n’est pas conservée ; elle n’a pas été tentée une deuxième fois. Rechargez la page et vérifiez l’état actuel ; ne refaites la modification que si elle manque.', // aafea473
    'common.lostAsked': 'Aucune réponse n’est arrivée pour cette modification, et redemander la même réponse au serveur n’a rien donné non plus ; on ne sait donc pas si la modification a été faite. Redemander la réponse ne refait jamais la modification.', // c551ae4b
    'common.lostInterrupted': 'CelikPanel a redémarré ou est tombé en panne pendant cette modification ; on ne sait donc pas si elle a été menée à terme. Elle ne sera pas relancée automatiquement.', // 5e4b2211
    'common.lostRunning': 'Cette modification est encore en cours sur le serveur ; son résultat n’est donc pas encore connu. Elle n’a pas été lancée une deuxième fois.', // 5240880f
    'common.lostStateReading': 'Les informations affichées ici sont en cours de relecture. Les commandes qui modifient ou retirent quelque chose restent désactivées jusqu’à la fin de la lecture.', // 2a9dd0f3
    'common.lostStateRead': 'Les informations affichées ici ont été relues à {time}. Consultez-les avant de refaire la modification ; si elle est peut-être encore en cours, vérifiez à nouveau dans un petit moment.', // d1a15ad2
    'common.lostStateUnread': 'L’état actuel n’a pas pu être relu ; les commandes qui modifient ou retirent quelque chose restent donc désactivées. Vérifiez à nouveau.', // b4e5f661
    'common.lostStateMade': 'La réponse à cette modification n’est pas parvenue à cette page, mais la relecture faite à {time} montre la modification : elle a donc été faite. Il n’y a rien à renvoyer.', // 67475d28
    'common.lostStateNotMade': 'La relecture faite à {time} ne montre pas la modification ; rien n’indique donc qu’elle a été faite. Votre saisie est toujours là. Si le serveur y travaille encore, la modification peut apparaître plus tard : vérifiez à nouveau avant de l’envoyer une deuxième fois.', // 93bdbcf2
    'recovery.waitingProlongedLoading': 'CelikPanel est encore en cours de chargement ; il s’ouvre de lui-même. Si cette page reste ainsi, rechargez-la.', // 92af90c6
    'recovery.waitingLong': 'Le panneau ne répond pas depuis un moment. CelikPanel continue de vérifier de lui-même ; vous pouvez aussi vérifier maintenant.', // 6ed33a30
    'recovery.checkNow': 'Vérifier maintenant', // 2937cffb
    'recovery.failure.network': 'La connexion au panneau a échoué avant qu’il ne réponde (refusée, fermée ou impossible à établir). Si cela continue, l’administrateur du serveur vérifie que le service CelikPanel est en cours d’exécution.', // fd460c26
    'recovery.failure.status': 'Le serveur a répondu par l’erreur HTTP {status}. Si cela continue, l’administrateur du serveur vérifie le service CelikPanel et son journal.', // 8f294f36
    'recovery.lastKnown': 'Dernière information connue avant cette attente : {cause}', // 5e831246
    'recovery.failure.invalid': 'Le panneau a répondu, mais cette page n’a pas pu lire la réponse. Recharger CelikPanel charge l’interface qui correspond au panneau.', // 47407155
};
