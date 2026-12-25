// Written by scripts/translations.mjs; do not edit by hand.
export const shell: Record<string, string> = {
    'app.name': 'CelikPanel', // e5b380d6
    'recovery.checkingTitle': 'Zugriff auf das Panel wird geprüft', // 511b6285
    'recovery.checkingHelp': 'Ihre Sitzung und die Bereitschaft des Panels werden geprüft. Diese Prüfung startet keinen Vorgang auf dem Server.', // f0cea365
    'recovery.authTitle': 'Ihre Sitzung konnte nicht geprüft werden', // 6231b8af
    'recovery.authHelp': 'CelikPanel kann Ihre Sitzung im Moment nicht bestätigen. Diese Seite prüft von selbst erneut; Sie können auch jetzt prüfen. Die Verwaltung bleibt geschlossen, bis Ihre Sitzung und der Zugriff auf das Panel bestätigt sind.', // ad8ca77a
    'recovery.startingTitle': 'Das Panel startet', // ed84b980
    'recovery.startingHelp': 'Der Server bereitet den Zugriff auf das Panel vor. Diese Seite prüft automatisch, ob es bereit ist.', // 0b4bc029
    'recovery.availabilityTitle': 'Die Bereitschaft des Panels konnte nicht geprüft werden', // 7a05219b
    'recovery.availabilityHelp': 'Ihre Sitzung wurde bestätigt, aber ob das Panel bereit ist, ist nicht bekannt. Diese Seite prüft von selbst erneut und öffnet sich, sobald der Server Bereitschaft und Zugriff bestätigt. Sie können auch jetzt prüfen oder die Seite neu laden.', // f63c735e
    'recovery.handoverTitle': 'Das Panel startet während der Ersteinrichtung einmal neu', // edf2c156
    'recovery.handoverHelp': 'Die Ersteinrichtung hat den Zugriff auf das Panel für {host} abgesichert, und das Panel startet einmal neu, um sein neues Zertifikat zu verwenden. Die Ersteinrichtung läuft auf dem Server weiter. Diese Seite prüft von selbst und öffnet sich, wenn das Panel bereit ist; Sie müssen nichts tun.', // be736734
    'recovery.handoverAddress': 'Sie können auch unter der sicheren Adresse des Panels fortfahren:', // 1a46377d
    'recovery.licenseTitle': 'Der Lizenzstatus konnte nicht geprüft werden', // c1495017
    'recovery.licenseHelp': 'Das Ergebnis der Lizenzprüfung ist nicht verfügbar. Das bedeutet nicht, dass Ihre Lizenz fehlt oder abgelaufen ist. Diese Seite prüft von selbst erneut, und die Verwaltung öffnet sich, sobald der Server den Zugriff bestätigt. Sie können auch jetzt prüfen.', // 3dab56cf
    'recovery.licenseOfflineEndedTitle': 'Lizenzprüfung überfällig: Verwaltung angehalten', // 7750c2e0
    'recovery.licenseOfflineEndedHelp': 'Dieser Server hat den Lizenzdienst (celikpanel.net) seit mehr als 7 Tagen nicht erreicht. Das bedeutet nicht, dass Ihre Lizenz entfernt wurde oder abgelaufen ist; Websites, Mail, DNS und geplante Aufgaben laufen weiter. Der Serveradministrator sollte sicherstellen, dass dieser Server https://celikpanel.net öffnen kann (ausgehendes HTTPS über Port 443, funktionierendes DNS), und dann erneut prüfen. Die Verwaltung öffnet sich, sobald eine Prüfung gelingt; auch diese Seite prüft von selbst erneut.', // 3582f38e
    'recovery.licenseClockBehindTitle': 'Die Uhr dieses Servers geht falsch: Verwaltung angehalten', // 62edea8a
    'recovery.licenseClockBehindHelp': 'Die Uhr dieses Servers steht vor dem Zeitpunkt der letzten Lizenzprüfung oder wurde zurückgestellt. Websites, Mail, DNS und geplante Aufgaben laufen weiter. Der Serveradministrator sollte die Zeitsynchronisierung einschalten (zum Beispiel: timedatectl set-ntp true) oder die Uhr richtig stellen und dann erneut prüfen.', // e5e79cfb
    'recovery.bundleTitle': 'Die Oberfläche des Panels konnte nicht geladen werden', // 00d8b46d
    'recovery.bundleHelp': 'Laden Sie CelikPanel neu, um die aktuelle Oberfläche zu laden. Ihre Vorgangs-ID bleibt erhalten. Diese Wiederherstellungsansicht kann denselben Vorgang lesen, ohne ihn erneut zu starten.', // 2518884b
    'recovery.retry': 'Zugriff auf das Panel prüfen', // 85f79c01
    'recovery.checking': 'Wird geprüft…', // ec963ffc
    'recovery.operationTitle': 'Status von Aktualisierung und Wiederherstellung', // 7a17ae68
    'recovery.noOperation': 'In diesem Browser ist keine Vorgangs-ID einer Aktualisierung gespeichert. Ohne die genaue ID kann diese Seite kein Ergebnis zuordnen.', // 09841284
    'recovery.operationId': 'Vorgangs-ID', // 05a6857f
    'recovery.observationUnavailable': 'Der aktuelle Stand konnte nicht gelesen werden; er wird von selbst erneut gelesen. Wenn unten ein Stand angezeigt wird, ist es der zuletzt bestätigte und kein Beleg dafür, dass die Arbeit noch läuft. Starten Sie keine zweite Aktualisierung.', // 8a7b0054
    'recovery.observedAt': 'Zuletzt bestätigter Stand', // 12ae3fcf
    'recovery.previousFailure': 'Zuvor aufgezeichneter Fehler', // 99383f28
    'recovery.checkStatus': 'Diesen Vorgang prüfen', // 6378818d
    'recovery.phase.accepted': 'Aktualisierungsanfrage aufgezeichnet', // ebe42e99
    'recovery.phase.running': 'Letzter aufgezeichneter Schritt: Aktualisierung läuft', // 70e8a7c6
    'recovery.phase.recovering': 'Letzter aufgezeichneter Schritt: Wiederherstellung läuft', // ac2a61c2
    'recovery.phase.recovered': 'Rückkehr zur vorherigen Version bestätigt', // e00ede9e
    'recovery.phase.succeeded': 'Aktualisierung bestätigt', // 0e286b01
    'recovery.phase.failed': 'Die Aktualisierung ist fehlgeschlagen', // ee51964d
    'recovery.phase.recovery_required': 'Wiederherstellung erfordert Ihr Eingreifen', // cff0ef5f
    'recovery.next.accepted': 'Der Server hat diese Anfrage aufgezeichnet. Diese Seite prüft denselben Vorgang automatisch; sie sendet die Anfrage nicht erneut.', // 18bd061e
    'recovery.next.running': 'Der Server hat zuletzt gemeldet, dass er an dieser Aktualisierung arbeitet. Warten Sie auf das nächste aufgezeichnete Ergebnis; das Prüfen auf dieser Seite startet den Vorgang nicht neu.', // c9cd6286
    'recovery.wait.initializing': 'Letzter aufgezeichneter Schritt: Es wird gewartet, bis das Betriebssystem initialisiert ist', // 607b6d86
    'recovery.wait.starting': 'Letzter aufgezeichneter Schritt: Es wird gewartet, bis der Server vollständig gestartet ist', // 2e1ad8d3
    'recovery.wait.stopping': 'Letzter aufgezeichneter Schritt: Es wird gewartet, bis das Betriebssystem vollständig heruntergefahren ist', // 545bc200
    'recovery.automatic.pausedTitle': 'Letzter aufgezeichneter Stand: automatische Wiederherstellung angehalten', // c1627ca8
    'recovery.automatic.pausedHelp': 'Alle drei automatischen Wiederherstellungsversuche wurden ohne bestätigtes Ergebnis verbraucht. Die automatische Wiederherstellung startet keinen weiteren Versuch. Der Servereigentümer muss handeln.', // 599e28e1
    'recovery.automatic.cause.panel_start_unverified': 'Die Aktualisierung wurde angewendet, aber das Panel der neuen Version ist nicht gestartet, und der Abschluss der Aktualisierung wurde bis zur Höchstzahl der Versuche wiederholt. Der Servereigentümer sollte das Protokoll des Panels auf dem Server mit sudo journalctl -u celikpanel-panel -n 50 lesen. Ein erneuter Versuch wiederholt denselben Start, bis diese Ursache behoben ist. Ab diesem Punkt gibt es keine unterstützte Rückkehr zur vorherigen Version.', // 86148175
    'recovery.automatic.cause.update_finishing_scheduler': 'Die neue Version ist installiert und läuft, aber das Wiedereinschalten der automatischen Zertifikatserneuerung (Certbot) wurde nach den automatischen Versuchen nicht bestätigt; die Erneuerung ist möglicherweise ausgeschaltet, bis dies abgeschlossen ist. Das Wiederherstellungsprotokoll nennt, was sie aufgehalten hat, zum Beispiel eine Änderung an certbot.timer während der Aktualisierung.', // d9fa91d1
    'recovery.automatic.cause.candidate_panel_startup_check_failed': 'Das Panel der neuen Version hat die Startprüfung nicht bestanden, bevor etwas umgeschaltet wurde, und die automatische Rückkehr zur vorherigen Version wurde nicht abgeschlossen. Das Wiederherstellungsprotokoll zeigt, was sie aufgehalten hat; ein erneuter Versuch setzt dieselbe Rückkehr zur vorherigen Version fort.', // 443aeeab
    'recovery.automatic.inspect': 'Öffnen Sie auf diesem Server ein Terminal und sehen Sie sich das Wiederherstellungsprotokoll an (wenn Sie als root angemeldet sind, lassen Sie sudo weg):', // 988b7b24
    'recovery.automatic.resume': 'Beheben Sie die gemeldete Ursache und verwenden Sie dann den einmaligen Befehl für den erneuten Versuch, der in diesem Protokoll für diesen Vorgang steht. Er setzt die bestehende Wiederherstellung fort. Diese Seite prüft auf das Ergebnis; Prüfen oder Neuladen startet die Wiederherstellung nicht neu.', // 2fd5616f
    'recovery.automatic.retryTitle': 'Letzter aufgezeichneter Stand: Die automatische Wiederherstellung versucht es erneut', // 53f75932
    'recovery.automatic.retryHelp': 'Der letzte automatische Wiederherstellungsversuch wurde nicht abgeschlossen. Der Server versucht denselben Vorgang von selbst erneut, normalerweise etwa 30 Sekunden nach dem Ende des vorherigen Versuchs, insgesamt höchstens drei Mal. Im Moment ist nichts zu tun: Der Servereigentümer muss nur handeln, wenn die automatische Wiederherstellung anhält. Diese Seite prüft auf das Ergebnis; Prüfen oder Neuladen startet nichts.', // f7427c25
    'recovery.automatic.renewal': 'Die automatische Zertifikatserneuerung (Certbot) wurde für diese Aktualisierung gestoppt. Im Wiederherstellungsprotokoll steht, ob sie auf den Stand vor der Aktualisierung zurückgesetzt wurde oder gestoppt bleibt, bis dieser Vorgang abgeschlossen ist.', // 658a432f
    'recovery.automatic.renewalOff': 'Die Erneuerung durch Certbot war schon vor dieser Aktualisierung ausgeschaltet; die Aktualisierung hat sie nicht gestoppt.', // 9b879df4
    'recovery.automatic.pausingTitle': 'Letzter aufgezeichneter Stand: Die automatische Wiederherstellung schließt ihren letzten Versuch ab', // 3dbeb4ec
    'recovery.automatic.pausingHelp': 'Es bleibt kein automatischer Versuch mehr. Innerhalb von etwa einer Minute zeichnet der Server das Anhalten zusammen mit dem nächsten Schritt und dem Befehl für den erneuten Versuch auf; bis dahin ist nichts zu tun.', // 110a890b
    'recovery.reason.update_preflight_refused': 'Vor jeder Änderung durch eine reine Leseprüfung angehalten', // 331ce60c
    'recovery.automatic.cause.recovery_runtime_preflight_failed': 'Die Aktualisierung wurde bei der reinen Leseprüfung angehalten, bevor die installierte Version geändert wurde; danach ist keine Wiederherstellung nötig.', // 5ba27f4c
    'recovery.reason.recovery_runtime_preflight_failed': 'Die Aktualisierung wurde bei der reinen Leseprüfung angehalten, bevor die installierte Version geändert wurde', // 88c38628
    'recovery.failure.recovery_runtime_preflight_failed.stopped': 'Die Aktualisierung wurde bei der reinen Leseprüfung angehalten, bevor die installierte Version geändert oder ein Dienst gestoppt wurde. Auf dem Server läuft die bisherige Version weiter, und für diesen Vorgang geschieht nichts mehr. Der Grund steht bei dieser Aktualisierung auf der Aktualisierungsseite des Panels; der Servereigentümer muss nur handeln, wenn dort ein Zustand dieses Servers genannt wird. Die Aktualisierung kann gefahrlos erneut gestartet werden.', // 6ab6de9f
    'recovery.wait.next': 'Während dieser Wartezeit ist nichts zu tun. Der Wiederherstellungs-Timer des Servers prüft denselben Vorgang erneut, wenn das Betriebssystem bereit ist. Die Wiederherstellung ist noch nicht abgeschlossen; diese Seite prüft automatisch auf das Ergebnis.', // bb0138f1
    'recovery.next.recovering': 'Der Server hat zuletzt eine automatische Wiederherstellung gemeldet. Warten Sie auf ein bestätigtes Ergebnis, bevor Sie einen anderen Vorgang starten.', // 6baef990
    'recovery.next.recovered': 'Der Server hat bestätigt, dass die vorherige Version wiederhergestellt ist. Laden Sie CelikPanel neu, um den Zugriff auf das Panel zu prüfen.', // bdb911a3
    'recovery.next.succeeded': 'Der Server hat diese Aktualisierung bestätigt. Laden Sie CelikPanel neu, um die installierte Oberfläche zu laden.', // 2e5c5ad3
    'recovery.next.failed': 'Der Servereigentümer muss das Aktualisierungsprotokoll anhand dieser Vorgangs-ID prüfen. Bewahren Sie die ID auf und prüfen Sie das Ergebnis der Wiederherstellung, bevor Sie eine Aktualisierung erneut versuchen.', // f1519ed5
    'recovery.next.recovery_required': 'Der Servereigentümer muss das Wiederherstellungsprotokoll dieses Vorgangs prüfen. Bewahren Sie die Vorgangs-ID auf; starten Sie keine andere Aktualisierung, bis die Wiederherstellung bestätigt ist.', // 5513f9ff
    'recovery.reason.update_failed': 'Aktualisierung fehlgeschlagen', // e58282fd
    'recovery.reason.recovery_failed': 'Wiederherstellung fehlgeschlagen', // f8ec24c5
    'recovery.reason.recovery_incomplete': 'Wiederherstellung ist nicht bestätigt', // 0f7c4993
    'recovery.reason.candidate_panel_startup_check_failed': 'Das Panel der neuen Version hat die Startprüfung nicht bestanden', // 53ab6616
    'recovery.reason.panel_start_unverified': 'Das Panel der neuen Version ist nach der Aktualisierung nicht gestartet', // 1348e9a7
    'recovery.reason.update_finishing_scheduler': 'Das Wiedereinschalten der automatischen Zertifikatserneuerung wurde beim ersten Versuch nicht bestätigt', // a4103e38
    'recovery.failure.candidate_panel_startup_check_failed.returning': 'Das Panel der neuen Version hat die Startprüfung nicht bestanden, bevor etwas umgeschaltet wurde. Der Server kehrt automatisch zur vorherigen Version zurück; auf dem Server ist nichts zu tun. Diese Seite prüft denselben Vorgang auf das bestätigte Ergebnis.', // 88c59f61
    'recovery.failure.candidate_panel_startup_check_failed.recovered': 'Das Panel der neuen Version hat die Startprüfung nicht bestanden, bevor etwas umgeschaltet wurde; deshalb wurde der Server automatisch auf die vorherige Version zurückgesetzt. Die vorherige Version läuft weiter, und auf dem Server ist nichts zu tun. Wenn Sie dies melden, fügen Sie die Zeile mit dem Grund bei, die auf der Aktualisierungsseite bei dieser Aktualisierung steht.', // 950d31e6
    'recovery.failure.panel_start_unverified.pending': 'Die Aktualisierung wurde angewendet, aber das Panel der neuen Version ist nicht gestartet. Der Servereigentümer sollte das Protokoll des Panels auf dem Server mit sudo journalctl -u celikpanel-panel -n 50 lesen. Der Abschluss wird automatisch bis zur Höchstzahl der Versuche wiederholt; danach zeigt das Wiederherstellungsprotokoll einen einmaligen Befehl für einen erneuten Versuch. Ab diesem Punkt gibt es keine unterstützte Rückkehr zur vorherigen Version.', // d0dbcf78
    'recovery.failure.update_finishing_scheduler.pending': 'Die neue Version ist installiert und läuft. Ein letzter Schritt, das Wiedereinschalten der automatischen Zertifikatserneuerung, wurde beim ersten Versuch nicht bestätigt, und der Server wiederholt ihn von selbst. Es ist nichts zu tun.', // a1792bec
    'app.pageLoadFailed': 'Dieser Bereich konnte nicht geladen werden. Möglicherweise wurde CelikPanel aktualisiert, während dieser Tab geöffnet war.', // cf4edb27
    'app.reload': 'CelikPanel neu laden', // b33b5a60
    'recovery.waitingHelp': 'Das Panel hat noch nicht geantwortet. CelikPanel öffnet sich, sobald es antwortet; Sie müssen nichts tun.', // 85407447
    'recovery.waitingProlonged': 'Das dauert schon länger als eine halbe Minute. Sie können CelikPanel auch neu laden; wenn das Panel dann noch immer nicht antwortet, prüft der Serveradministrator, ob der Dienst CelikPanel läuft.', // f753a29b
    'recovery.loadingTitle': 'CelikPanel wird geöffnet', // 74e25e99
    'recovery.loadingHelp': 'Ihre Sitzung ist bestätigt und das Panel ist bereit. Die Oberfläche wird noch geladen und öffnet sich von selbst.', // 37f33f36
    'nav.dashboard': 'Übersicht', // 67b69646
    'nav.domains': 'Domains', // ced67718
    'nav.databases': 'Datenbanken', // 61d2afe2
    'nav.services': 'Komponenten', // a150ce22
    'nav.users': 'Benutzer', // 6b0cc904
    'nav.audit': 'Prüfprotokoll', // e4d36f9a
    'nav.addons': 'Shop', // ee7da936
    'login.totpLabel': 'Authentifizierungscode', // 4369e05c
    'login.totpHint': 'Geben Sie den 6-stelligen Code aus Ihrer Authentifizierungs-App ein.', // 535dec14
    'login.useRecovery': 'Wiederherstellungscode verwenden', // 883b556c
    'login.useAuthenticator': 'Code aus der App verwenden', // 1a4fb78e
    'login.recoveryLabel': 'Wiederherstellungscode', // 5bda8302
    'login.recoveryHint': 'Geben Sie einen Ihrer gespeicherten Wiederherstellungscodes ein. Er funktioniert nur einmal.', // 3964ff52
    'login.invalidCode': 'Der Code ist ungültig. Versuchen Sie es erneut.', // 497de255
    'login.verify': 'Bestätigen', // eea2745e
    'panelUpdate.title': 'CelikPanel-Aktualisierungen', // bd653f01
    'panelUpdate.notice.sidebar': 'Aktualisierung verfügbar · {version}', // 7ab9024c
    'panelUpdate.targetVersion': 'Zielversion', // 2acb4eb2
    'panelUpdate.sessionExpired': 'Die Sitzung ist beendet. Nachdem Sie sich wieder angemeldet haben, wird derselbe Vorgang weiterverfolgt.', // 10be2ec8
    'panelUpdate.sessionExpiredBeforeStart': 'Die Sitzung wurde beendet, bevor die Aktualisierung angenommen wurde. Melden Sie sich wieder an und suchen Sie nach Aktualisierungen.', // a57bcb49
    'panelUpdate.adminOnly': 'Dieser Vorgang ist nur dem Hauptadministratorkonto möglich.', // 76178ae9
    'panelUpdate.timeout': 'Die Antwort kam nicht rechtzeitig; dieselbe Anfrage wird weiterverfolgt.', // e6e2cd80
    'panelUpdate.busy': 'Auf dem Server läuft ein anderer Vorgang.', // a2d15da4
    'err.PANEL_UPDATE_UNAVAILABLE': 'Das Vertrauen in signierte Aktualisierungen ist bei dieser Installation nicht verfügbar. Öffnen Sie Server → Sicherheit und prüfen Sie „Vertrauen in signierte Aktualisierungen“.', // bd5dbd07
    'err.PANEL_UPDATE_BUSY': 'Auf dem Server läuft ein anderer Vorgang. Warten Sie, bis er abgeschlossen ist, und prüfen Sie dann erneut.', // 80943435
    'err.PANEL_UPDATE_TARGET_CHANGED': 'Das Ziel der signierten Aktualisierung hat sich geändert. Suchen Sie erneut nach Aktualisierungen, bevor Sie bestätigen.', // ca17500b
    'panelUpdate.rateLimited': 'Es wurden zu viele Anfragen gesendet. Der Stand wird in Kürze erneut abgefragt.', // d2054dea
    'panelUpdate.restarting': 'Möglicherweise starten Panel oder Agent gerade neu; derselbe Vorgang wird weiterverfolgt.', // 906ab236
    'panelUpdate.invalidResponse': 'Die Aktualisierungsanfrage konnte nicht bestätigt werden.', // 52fa5ac8
    'panelUpdate.notFoundYet': 'Die Aufzeichnung der Anfrage ist noch nicht sichtbar; dieselbe Anfrage wird automatisch weiterverfolgt.', // 9a64868b
    'panelUpdate.notAccepted': 'Innerhalb der sicheren Prüfzeit ist keine dauerhafte Anfrage erschienen. Die Aktualisierung wurde nicht angenommen; prüfen Sie erneut.', // 9679869f
    'panelUpdate.identityMismatchCleared': 'Die Aktualisierung, die dieser Browser verfolgt hat, ist auf dem Server bereits beendet; deshalb verfolgt der Browser sie nicht mehr. Sonst hat sich nichts geändert. Suchen Sie erneut nach Aktualisierungen, um den jetzigen Stand des Panels zu sehen.', // 8c65526f
    'panelUpdate.succeeded': 'Die Aktualisierung ist abgeschlossen. Panel und Agent wurden mit der neuen Version neu gestartet.', // a9bb2d3e
    'panelUpdate.reloading': 'Die Aktualisierung ist abgeschlossen. Diese Seite wird mit {version} neu geladen…', // 07b0d09a
    'panelUpdate.failed': 'Die Aktualisierung konnte nicht abgeschlossen werden.', // 5ba6e342
    'panelUpdate.dismissFailure': 'Hinweis schließen', // 345ebd39
    'panelUpdate.failureAcknowledgement': 'Wenn Sie diesen Hinweis schließen, können Sie die Aktualisierungen wieder ansehen. Es wird keine weitere Aktualisierung gestartet.', // a1e509b7
    'panelUpdate.packageManagerBusy': 'Auf dem Server lief ein Paketvorgang. CelikPanel hat angehalten, bevor die installierte Version oder ihre Daten geändert wurden. Warten Sie, bis dieser Vorgang abgeschlossen ist, und versuchen Sie es dann unter Einstellungen → CelikPanel-Aktualisierungen erneut.', // e6cca3ca
    'panelUpdate.running': 'Die Aktualisierung wird angewendet; das Panel ist möglicherweise kurz nicht erreichbar.', // 0fb57040
    'panelUpdate.queued': 'Die Aktualisierung ist in der Warteschlange.', // 8efb946a
    'panelUpdate.connectionLost': 'Die Verbindung wurde unterbrochen; möglicherweise startet das Panel neu. Derselbe Vorgang wird weiterverfolgt.', // d1057939
    'panelUpdate.markerFailed': 'Die Kennung der Anfrage konnte nicht im Browser gespeichert werden; die Aktualisierung wurde nicht gestartet.', // 2be5a911
    'panelUpdate.sending': 'Aktualisierungsanfrage wird gesendet…', // 63f80ebf
    'panelUpdate.accepted': 'Die Anfrage wurde angenommen; die sichere Statusverfolgung hat begonnen.', // 7d114a7e
    'panelUpdate.watch': 'Navigation frei; Aktualisierungen gesperrt.', // e6c60200
    'panelUpdate.tracking.reading': 'Der Stand dieser Aktualisierung wird vom Server gelesen…', // 0dda01cf
    'panelUpdate.tracking.verifyingTitle': 'Aktualisierung installiert, wird bestätigt', // 58236310
    'panelUpdate.tracking.verifying': '{version} ist installiert, und dieses Panel läuft damit. Die Aktualisierung wird noch überprüft und ist nicht abgeschlossen; dieser Hinweis verfolgt sie von selbst. Sie müssen nichts tun.', // d982f7c2
    'panelUpdate.tracking.unknown': 'Der Stand dieser Aktualisierung konnte gerade nicht gelesen werden; deshalb ist nicht bekannt, ob sie noch läuft oder abgeschlossen ist. Dieser Hinweis liest ihn von selbst erneut; starten Sie keine andere Aktualisierung.', // f3413410
    'panelUpdate.tracking.restarting': 'Das Panel startet als Teil der Aktualisierung neu. Diese Seite verbindet sich von selbst wieder; Sie müssen nichts anklicken.', // 405644e6
    'panelUpdate.tracking.restartOverdue': 'Das Panel antwortet schon länger nicht, als eine Aktualisierung normalerweise für den Neustart braucht. Das bedeutet nicht, dass die Aktualisierung fehlgeschlagen ist: Der Server bewahrt die Aufzeichnung der Aktualisierung auf, und dieser Hinweis liest sie weiter von selbst. Wenn das Panel noch immer nicht antwortet, prüfen Sie auf dem Server, ob es läuft: sudo systemctl status celikpanel-panel.', // c60b1156
    'panelUpdate.lastRead': 'Zuletzt gelesen', // 6c1b8968
    'panelUpdate.steps.label': 'Schritte der Aktualisierung', // bfadb7b8
    'panelUpdate.steps.title': 'Aktualisierung auf {version}', // c42820b8
    'panelUpdate.steps.download': 'Aktualisierungspaket herunterladen', // 0f536e0b
    'panelUpdate.steps.verify': 'Signatur und Prüfsummen prüfen', // fae6524e
    'panelUpdate.steps.prepare': 'Server vor der Installation prüfen', // f52d8fbe
    'panelUpdate.steps.restart': 'Neue Version installieren und Panel neu starten', // 7843a9a2
    'panelUpdate.steps.confirm': 'Neue Version überprüfen', // b8a36d0a
    'panelUpdate.steps.prepareWaits': 'Wenn eine andere Serveränderung oder die Paketverwaltung des Servers (zum Beispiel automatische Aktualisierungen) noch arbeitet, wartet die Aktualisierung darauf (bei jeder Prüfung bis zu eine Minute) und läuft dann von selbst weiter oder hält an, ohne etwas zu ändern. Es ist nichts zu tun.', // ed478b4e
    'panelUpdate.steps.restarting': 'Das Panel startet neu; dieser Schritt kann einige Minuten dauern. Diese Seite verbindet sich von selbst wieder.', // e9c50351
    'panelUpdate.steps.locked': 'Andere Seiten bleiben gesperrt, solange die Aktualisierung läuft.', // d18dbb66
    'panelUpdate.steps.updated': 'Auf {version} aktualisiert', // da0fcccd
    'panelUpdate.steps.state.done': 'erledigt', // a4c3ed04
    'panelUpdate.steps.state.running': 'läuft', // 2b6b853c
    'panelUpdate.steps.state.pending': 'noch nicht begonnen', // e87e60a7
    'panelUpdate.steps.state.retrying': 'wird automatisch wiederholt', // e16949ee
    'panelUpdate.steps.retrying': 'Wird automatisch wiederholt (Versuch {attempt} von {max})', // 585d3344
    'panelUpdate.steps.retryingPlain': 'Wird automatisch wiederholt', // d78d4d71
    'panelUpdate.steps.repeated': 'Ein Schritt wurde automatisch wiederholt; es ist nichts zu tun.', // 7dac2c4e
    'panelUpdate.canonicalChecking': 'Es wird nach nicht abgeschlossenen Aktualisierungen gesucht...', // 5b0f042e
    'panelUpdate.interactionLocked': 'Die Navigation ist vorübergehend gesperrt, solange diese Aktualisierung geprüft wird. Sie wird nach zwei Minuten von selbst freigegeben; solange bekannt ist, dass die Aktualisierung läuft, bleibt sie bis zu deren Ende gesperrt, längstens sechs Minuten nach dem Start. Die Aktualisierung wird weiterverfolgt.', // b472b151
    'panelUpdate.ambiguous': 'Die Antwort auf den Start ist unsicher. Diese Anfrage wird nicht wiederholt; ihr genauer Stand auf dem Server wird verfolgt.', // b191cc8a
    'panelUpdate.outcome.rolledBackTitle': 'Aktualisierung nicht abgeschlossen; vorherige Version wiederhergestellt', // cd20f0e0
    'panelUpdate.outcome.rolledBack': 'Die Aktualisierung auf {target} wurde nicht abgeschlossen. Der Server wurde automatisch auf {previous} zurückgesetzt und läuft jetzt damit. Die Daten des Panels stammen aus der Kopie, die vor der Aktualisierung angelegt wurde; Änderungen im Panel, die nach dem Start der Aktualisierung gemacht wurden, bleiben daher nicht erhalten.', // be9fcd53
    'panelUpdate.outcome.cause.candidate_panel_startup_check_failed': 'Ursache: Das Panel der neuen Version hat die Startprüfung nicht bestanden, bevor etwas umgeschaltet wurde.', // 3c7522fe
    'panelUpdate.outcome.cause.panel_start_unverified': 'Ursache: Das Panel der neuen Version ist nach dem Anwenden der Aktualisierung nicht gestartet und hat nicht geantwortet.', // 63cdb128
    'panelUpdate.outcome.cause.update_finishing_scheduler': 'Ursache: Das Wiedereinschalten der automatischen Zertifikatserneuerung wurde nach der Installation der neuen Version nicht bestätigt.', // 94f268a2
    'panelUpdate.finishing.title': 'Aktualisierung wird abgeschlossen', // d3b23957
    'panelUpdate.finishing.body': '{version} ist installiert und läuft. Ein letzter Schritt, das Wiedereinschalten der automatischen Zertifikatserneuerung, wurde beim ersten Versuch nicht bestätigt. Der Server wiederholt ihn von selbst. Es ist nichts zu tun; diese Seite aktualisiert sich von selbst.', // 172bcd46
    'panelUpdate.outcome.checkingTitle': 'Das Ergebnis der Aktualisierung wird geprüft', // fe122a4f
    'panelUpdate.details': 'Details', // 45989de4
    'panelUpdate.outcome.cause.generic': 'Ursache: Die Aktualisierung ist vor dem Abschluss fehlgeschlagen; eine genauere Ursache hat der Server nicht aufgezeichnet.', // c9cef32d
    'panelUpdate.outcome.rolledBackNext': 'Auf dem Server ist nichts zu tun, und die Aktualisierung kann erneut gestartet werden: Es läuft dieselbe Aktualisierung, das Ergebnis ändert sich also nur, wenn die Ursache auf diesem Server lag und behoben wurde.', // ff2d1e00
    'panelUpdate.outcome.rolledBackResume': 'Nichts läuft von selbst weiter: Auf dem Server läuft weiterhin {previous}. Wenn eine neuere Version veröffentlicht wird, bietet „Nach Aktualisierungen suchen“ sie an.', // 943abc66
    'panelUpdate.outcome.followsRecovery': 'Dieser Hinweis folgt der Wiederherstellungsaufzeichnung des Servers für diese Aktualisierung und aktualisiert sich von selbst. Er startet nichts.', // 2f8f03f1
    'panelUpdate.outcome.unknownResult': 'Der Server hat für diese Aktualisierung noch kein Ergebnis der Wiederherstellung gemeldet; deshalb ist nicht bekannt, welche Version jetzt läuft. Dieser Hinweis prüft von selbst erneut; starten Sie keine andere Aktualisierung, bis ein Ergebnis erscheint.', // 64c88e8d
    'panelUpdate.outcome.checking': 'Die Wiederherstellungsaufzeichnung des Servers für diese Aktualisierung wird gelesen…', // 6776948a
    'panelUpdate.outcome.serverMessage': 'Der Server meldete: {message}', // ee1cca3b
    'panelUpdate.outcome.cause.recovery_runtime_preflight_failed': 'Ursache: Die Aktualisierung wurde bei der reinen Leseprüfung angehalten, bevor die installierte Version geändert wurde.', // dcd98da7
    'panelUpdate.outcome.stoppedTitle': 'Aktualisierung vor Änderung der installierten Version angehalten', // fad92618
    'panelUpdate.outcome.stopped': 'Die Aktualisierung auf {target} wurde bei der reinen Leseprüfung angehalten, bevor die installierte Version geändert oder ein Dienst gestoppt wurde. Auf dem Server läuft wie zuvor {previous}.', // bf54fd47
    'panelUpdate.outcome.preflightStep.mode': 'Grund: Vom Wiederherstellungswerkzeug wurde eine Art der Prüfung verlangt, die es nicht kennt; deshalb hat es die Installation nicht geprüft.', // 720c0a95
    'panelUpdate.outcome.preflightStep.owner': 'Grund: Die reine Leseprüfung lief nicht mit den Administratorrechten des Servers (root); deshalb konnte sie die Installation nicht lesen.', // fb325118
    'panelUpdate.outcome.preflightStep.panel_database_check': 'Grund: Die reine Leseprüfung der Panel-Datenbank wurde nicht bestanden.', // f05be063
    'panelUpdate.outcome.preflightStep.agent_ledger_check': 'Grund: Die reine Leseprüfung der Vorgangsaufzeichnung des Agents wurde nicht bestanden; möglicherweise läuft noch ein anderer Vorgang.', // 01ae6b23
    'panelUpdate.outcome.preflightStep.owner_metadata_probe': 'Grund: Eigentümer oder Zugriffsrechte der installierten CelikPanel-Dateien konnten nicht bestätigt werden.', // 1cd98538
    'panelUpdate.outcome.preflightStep.runtime_selection': 'Grund: Die ausgewählte Wiederherstellungsumgebung konnte nicht bestätigt werden.', // 82446eca
    'panelUpdate.outcome.preflightStep.runtime_revalidation': 'Grund: Die ausgewählte Wiederherstellungsumgebung konnte während der Prüfung nicht erneut bestätigt werden.', // f89e8b20
    'panelUpdate.outcome.preflightStep.release_boundary': 'Grund: Die Aktualisierungssperre oder dass keine andere Aktualisierung aussteht, konnte nicht bestätigt werden.', // 426e427e
    'panelUpdate.outcome.preflightStep.material_support': 'Grund: Die ausgewählte Wiederherstellungsumgebung unterstützt die Wiederherstellungsdaten dieser Aktualisierung nicht.', // d1ec5048
    'panelUpdate.outcome.preflightStep.database_support': 'Grund: Die ausgewählte Wiederherstellungsumgebung unterstützt die Datenbankumstellung dieser Aktualisierung nicht.', // 4b9d0b0b
    'panelUpdate.outcome.preflightStep.database_metadata': 'Grund: Die Metadaten der Panel-Datenbank werden für die Umstellung dieser Aktualisierung nicht unterstützt.', // 239061d2
    'panelUpdate.outcome.reasonLoading': 'Grund wird gelesen…', // 752ef5f1
    'panelUpdate.outcome.preflightStep.generic': 'Grund: Eine reine Leseprüfung konnte die aktuelle Installation nicht bestätigen.', // 82d77493
    'panelUpdate.outcome.stoppedNext': 'Auf dem Server ist nichts zu tun, es sei denn, die Meldung des Servers unten nennt einen Zustand dieses Servers, etwa einen noch laufenden anderen Vorgang oder eine beschäftigte Paketverwaltung: Dann warten Sie zuerst das Ende ab oder beheben Sie das Problem.', // dce7588e
    'panelUpdate.outcome.stoppedResume': 'Nichts läuft von selbst weiter. Die Aktualisierung auf {target} kann gefahrlos erneut gestartet werden.', // f3a3e4cc
    'panelUpdate.outcome.preflightNext.application_compatibility': 'Ihre Websites, Mail und DNS funktionieren mit {previous} weiter. Auf dem Server ist nichts zu tun; lassen Sie seine Mail- und DNS-Dateien, wie sie sind. Ein erneuter Start von {target} hält auf dieselbe Weise an.', // 1b228da2
    'panelUpdate.outcome.preflightResume.application_compatibility': 'Das wird in CelikPanel korrigiert, nicht auf Ihrem Server: Wenn eine neuere Version veröffentlicht wird, bietet die Aktualisierungskarte sie an, und Sie starten sie wie gewohnt. Wenn Sie dies melden, fügen Sie die Zeile unter „Details“ bei.', // 8d57377a
    'nav.settings': 'Einstellungen', // 74a883a0
    'nav.menu': 'Menü', // 99af6606
    'nav.collapse': 'Menü einklappen', // d6b66785
    'nav.expand': 'Menü ausklappen', // cbe9ba79
    'common.sudoNote': 'Wenn Sie als root angemeldet sind, lassen Sie sudo weg.', // 558f545f
    'nav.monitoring': 'Überwachung', // 1dc83f60
    'nav.serverSetup': 'Ersteinrichtung des Servers', // 69cac9ff
    'nav.dnsPeers': 'DNS und Partnerserver', // c4fc6cd6
    'nav.security': 'Sicherheit', // 8f6fb4eb
    'nav.maintenance': 'Wartung', // 17ccfa5b
    'nav.mailBackups': 'Mail-Sicherungen', // 954df952
    'nav.account': 'Mein Konto', // b53181a4
    'nav.help': 'Benutzerhandbuch', // 86a2a9ba
    'nav.group.hosting': 'Hosting', // b4ec9bba
    'nav.group.server': 'Server', // aef7de28
    'login.subtitle': 'Melden Sie sich bei Ihrem Panel an', // f3f98056
    'login.username': 'Benutzername', // e3b89e9d
    'login.password': 'Passwort', // e7cf3ef4
    'login.showPassword': 'Passwort anzeigen', // 6aeaa6a5
    'login.hidePassword': 'Passwort ausblenden', // a60a56c5
    'login.signIn': 'Anmelden', // bfd402b2
    'login.forgot': 'Passwort vergessen?', // 30c1d8d3
    'login.signingIn': 'Anmeldung läuft…', // 8b9d3de8
    'login.invalid': 'Benutzername oder Passwort ist ungültig.', // 45b71fe9
    'login.failed': 'Die Anmeldung ist fehlgeschlagen. Versuchen Sie es erneut.', // d067d2d3
    'login.tooMany': 'Zu viele Versuche. Warten Sie einen Moment und versuchen Sie es erneut.', // c21bdfaa
    'theme.label': 'Design', // efb52e71
    'theme.light': 'Hell', // dbcd5e7b
    'theme.dark': 'Dunkel', // 60acc53f
    'theme.system': 'System', // 6725e7bb
    'theme.skin': 'Stil', // 7e744141
    'theme.skin.celik': 'Celik', // ca23b986
    'theme.skin.sky': 'Himmel', // b72804af
    'theme.skin.forest': 'Wald', // eed88b3a
    'theme.skin.amber': 'Bernstein', // a5cccbce
    'lang.label': 'Sprache', // a4fe6526
    'user.logout': 'Abmelden', // 48f0d3d3
    'role.admin': 'Administrator', // e7d3e769
    'role.reseller': 'Reseller', // 6171ba98
    'role.customer': 'Kunde', // bf376338
    'role.additional_user': 'Benutzer', // b512d97e
    'dashboard.serverInfo': 'Serverinformationen', // 07879276
    'dashboard.hostname': 'Hostname', // 2db53355
    'dashboard.ipv4': 'IPv4-Adresse', // fa2e69b5
    'common.days': 'd', // 18ac3e73
    'common.hours': 'h', // aaa94026
    'common.minutes': 'm', // 62c66a7a
    'common.loading': 'Wird geladen…', // ba3bbbe1
    'common.error': 'Etwas ist schiefgegangen.', // 0c953ab3
    'common.goFix': 'Beheben', // 8c6c8d92
    'common.andMore': '+{n} weitere', // 405502ba
    'err.license_required': 'Für die Nutzung des Panels ist eine aktive Serverlizenz erforderlich. Bestehende Dienste und geplante Aufgaben laufen weiter. Ihr Serveradministrator muss die Lizenz aktivieren oder erneuern.', // 999f9754
    'err.AUTH_REQUIRED': 'Ihre Sitzung ist abgelaufen – melden Sie sich erneut an.', // 5b3ca855
    'err.ADMIN_ONLY': 'Diese Aktion erfordert einen Administrator.', // b5ee473a
    'err.ACCOUNT_SUSPENDED': 'Dieses Konto ist gesperrt.', // 904a64bb
    'err.INTERNAL': 'Auf dem Server ist ein interner Fehler aufgetreten. Versuchen Sie es erneut; wenn er bestehen bleibt, prüfen Sie die Protokolle des Panels.', // b1791654
    'err.AGENT_UNREACHABLE': 'Der CelikPanel Agent auf diesem Server ist nicht erreichbar; deshalb wurde diese Anfrage nicht ausgeführt und nichts geändert. Der Servereigentümer prüft ihn mit sudo systemctl status celikpanel-agent und startet ihn mit sudo systemctl restart celikpanel-agent neu (nur der Agent startet neu). Versuchen Sie es danach erneut.', // e73c3c2c
    'err.PLATFORM_CAPABILITY_UNAVAILABLE': 'Dieser Vorgang ist auf der verbundenen Serverplattform nicht verfügbar.', // 0ece60bb
    'err.PLATFORM_IDENTITY_UNAVAILABLE': 'Die Plattform des verbundenen Servers konnte nicht bestätigt werden. Versuchen Sie es erneut; wenn das Problem bestehen bleibt, prüfen Sie die Verbindung zum Agent.', // 63ffb5c7
    'err.SERVICE_STATE_UNVERIFIED': 'Die gespeicherte Aufzeichnung über die Komponenten dieses Servers konnte nicht bestätigt werden; deshalb wird sie nicht angezeigt, und nichts wurde geändert. CelikPanel prüft die Komponenten von selbst erneut, solange die Übersicht, die Seite „Komponenten“ oder die Seite einer Komponente geöffnet ist; öffnen Sie diese Seite nach der Prüfung erneut.', // eceabd50
    'err.HOST_MUTATION_BUSY': 'Eine andere Serveränderung oder ein Paketvorgang des Betriebssystems läuft noch. Warten Sie, bis er abgeschlossen ist, und versuchen Sie es dann erneut.', // b947cb18
    'err.HOST_MUTATION_BUSY.package_manager_active': 'Die Paketverwaltung dieses Servers ist beschäftigt – auf diesem Server läuft noch ein Paketvorgang. Warten Sie, bis er abgeschlossen ist, und versuchen Sie es dann erneut.', // 9d5800a2
    'err.HOST_MUTATION_BUSY.agent_mutation_active': 'Auf diesem Server läuft noch eine andere Änderung durch CelikPanel. Warten Sie, bis sie abgeschlossen ist, und versuchen Sie es dann erneut.', // 041a3228
    'err.HOST_MUTATION_BUSY.panel_operation_active': 'Ein anderer CelikPanel-Vorgang läuft noch. Warten Sie, bis er abgeschlossen ist, und versuchen Sie es dann erneut.', // e3e03b69
    'err.HOST_MUTATION_BUSY.host_lock_busy': 'Eine nicht abgeschlossene Änderung hält diesen Server noch belegt, und durch Warten löst sich das nicht. Ein Neustart des Servers hebt die Sperre auf; tritt sie wieder auf, muss das untersucht werden.', // 0989899e
    'err.HOST_MUTATION_UNAVAILABLE': 'CelikPanel konnte nicht sicher bestätigen, dass der Server für Änderungen bereit ist. Laden Sie die Seite neu und versuchen Sie es erneut.', // 4332d822
    'err.service_operation_busy': 'Ein anderer Paketvorgang läuft bereits. Warten Sie, bis er abgeschlossen ist.', // bdd3f3ad
    'err.service_operation_busy.agent_startup': 'Der Server schließt nach der Aktualisierung oder dem Neustart seine Startarbeiten ab. Es ist nichts zu tun: Das endet in ein bis zwei Minuten von selbst. Klicken Sie danach erneut auf dieselbe Schaltfläche.', // afde54bb
    'err.service_operation_busy.agent_held': 'Es wurde nichts gestartet: Der Agent des Servers hält jede Änderung zurück, weil er nicht nachweisen konnte, was eine unfertige Änderung auf diesem Server hinterlassen hat. Websites, E-Mail und DNS laufen weiter. Sie als Eigentümer des Servers: Führen Sie auf dem Server sudo systemctl restart celikpanel-agent aus. Nur der Agent startet neu und schließt seine Prüfung beim Start ab. Klicken Sie danach erneut auf dieselbe Schaltfläche.', // b9170217
    'err.service_operation_busy.agent_held_provider': 'Es wurde nichts geändert: Dieser Server hält jede Änderung zurück, bis sein Administrator eine unfertige Änderung geprüft hat. Websites, E-Mail und DNS laufen weiter. Bitten Sie Ihren Administrator oder Anbieter, das zu prüfen; klicken Sie danach erneut auf dieselbe Schaltfläche.', // 3e9a498e
    'err.service_operation_request_conflict': 'Diese Anfragekennung gehört bereits zu einem anderen Paketvorgang. Laden Sie die Seite neu und versuchen Sie es erneut.', // a483966e
    'err.service_operation_runner_panicked': 'Der Paketvorgang wurde unerwartet beendet. Vor einer weiteren Aktion muss der endgültige Zustand des Servers überprüft werden.', // b209c04d
    'err.operation_state_persist_failed': 'Der Stand des Paketvorgangs konnte nicht gespeichert werden. Überprüfen Sie den Zustand des Servers vor einer weiteren Aktion.', // fbd5ddd8
    'err.operation_start_failed': 'Der Paketvorgang konnte nicht gestartet werden.', // e456a849
    'err.service_install_failed': 'Der Dienst konnte nicht installiert und bestätigt werden.', // 4ff5459c
    'err.node_runtime_install_failed': 'Die Laufzeitumgebung Node.js konnte nicht installiert und bestätigt werden.', // f8e88d16
    'err.vpn_users_not_applied': 'WireGuard ist installiert, aber CelikPanel konnte nicht bestätigen, dass die Benutzerliste angewendet wurde. Sie als Eigentümer des Servers: Beheben Sie, was die Zeile unten nennt, öffnen Sie dann die Seite VPN und klicken Sie auf „Sicher neu abgleichen“. WireGuard muss nicht erneut installiert werden.', // 534494a6
    'err.vpn_users_held': 'WireGuard ist installiert, aber die Benutzerliste konnte nicht angewendet werden, und der Agent des Servers konnte nicht nachweisen, was der Versuch am laufenden VPN hinterlassen hat. Bis er das geprüft hat, hält er jede Änderung an diesem Server zurück. Sobald der Agent wieder Änderungen annimmt, öffnen Sie die Seite VPN und klicken Sie auf „Sicher neu abgleichen“. WireGuard muss nicht erneut installiert werden.', // b0459a7e
    'err.vpn_users_held.on_page': 'Die Geräteliste des VPN konnte nicht angewendet werden, und der Agent des Servers konnte nicht nachweisen, was der Versuch am laufenden VPN hinterlassen hat; deshalb hält er jede Änderung an diesem Server zurück. Websites, E-Mail und DNS laufen weiter. Sie als Eigentümer des Servers: Führen Sie auf dem Server sudo systemctl restart celikpanel-agent aus. Nur der Agent startet neu und schließt seine Prüfung beim Start ab. Klicken Sie danach auf dieser Seite auf „Sicher neu abgleichen“.', // 3102dad3
    'err.vpn_users_held.provider': 'Die Geräteliste des VPN konnte nicht angewendet werden, und dieser Server hält jede Änderung zurück, bis sein Administrator das geprüft hat. Websites, E-Mail und DNS laufen weiter. Bitten Sie Ihren Administrator oder Anbieter, das zu prüfen; laden Sie danach diese Seite neu, um Ihre Geräte zu sehen.', // 8d3f7bad
    'err.mail_profile_install_failed': 'Das Mailprofil konnte nicht installiert und bestätigt werden.', // 81b9c75a
    'common.buildHint': 'Die Git-Revision, mit der dieses Panel läuft. Sie kommt vom laufenden Server und ändert sich daher, sobald ein neuer Build tatsächlich in Betrieb ist.', // e010199d
    'common.fullCommit': 'vollständiger Commit {commit}', // 07032aab
    'common.agentMismatch': 'Agent passt nicht', // d861842d
    'common.agentMismatchHint': 'Der Hintergrunddienst läuft mit einem anderen Build ({commit}) als das Panel. Führen Sie die Aktualisierung erneut aus, damit beide Seiten übereinstimmen – bis dahin sind sie sich möglicherweise nicht einig, was erlaubt ist.', // 7a02c23a
    'common.retry': 'Erneut versuchen', // 942087cc
    'common.staleNotice': 'Dies konnte gerade nicht erneut vom Server gelesen werden; unten sehen Sie daher den Stand von {time}. Es wurde nichts geändert. Bedienelemente, die etwas entfernen oder ändern, sind ausgeschaltet, bis der Stand wieder gelesen wurde.', // 9766527f
    'common.resultUnknown': 'Die Verbindung brach ab, bevor die Antwort ankam; deshalb ist nicht bekannt, ob die Änderung vorgenommen wurde. Es wird nichts ein zweites Mal gesendet. Der angezeigte Stand wird erneut gelesen; prüfen Sie ihn, bevor Sie die Aktion wiederholen.', // cd71a43b
    'common.resultUnknownRead': 'Die Verbindung brach ab, bevor die Antwort ankam; deshalb ist nicht bekannt, ob die Änderung vorgenommen wurde. Es wurde nichts ein zweites Mal gesendet. Der hier angezeigte Stand wurde um {time} erneut gelesen: Prüfen Sie ihn, bevor Sie die Aktion wiederholen.', // 12347f57
    'common.resultUnknownMade': 'Die Verbindung brach ab, bevor die Antwort ankam, und es wurde nichts ein zweites Mal gesendet. Der um {time} erneut gelesene Stand zeigt die Änderung; sie wurde also gespeichert. Es muss nichts erneut gesendet werden.', // 3473e121
    'common.resultUnknownNotMade': 'Die Verbindung brach ab, bevor die Antwort ankam, und es wurde nichts ein zweites Mal gesendet. Der um {time} erneut gelesene Stand zeigt die Änderung nicht; es ist also nicht bekannt, dass sie gespeichert wurde. Ihre Eingaben sind noch da. Falls der Server beim Abbruch der Verbindung noch arbeitete, kann die Änderung später erscheinen: Prüfen Sie erneut, bevor Sie sie ein zweites Mal senden.', // c891ef8e
    'common.resultUnknownUnread': 'Die Verbindung brach ab, bevor die Antwort ankam; deshalb ist nicht bekannt, ob die Änderung vorgenommen wurde. Es wurde nichts ein zweites Mal gesendet. Auch der aktuelle Stand konnte nicht erneut gelesen werden; Bedienelemente, die etwas ändern oder entfernen, bleiben daher ausgeschaltet. Prüfen Sie erneut.', // 4a5ae3f2
    'common.checkAgain': 'Erneut prüfen', // fb7099ad
    'common.technicalDetails': 'Technische Details', // 890ab358
    'common.cancel': 'Abbrechen', // 19766ed6
    'common.continue': 'Fortfahren', // 31fbef16
    'common.delete': 'Löschen', // e2d0a549
    'operation.working': 'Auf dem Server wird gearbeitet…', // 555d31de
    'rights.grantor.administrator': 'den Administrator', // 3633d78a
    'rights.grantor.provider': 'Ihren Anbieter ({name})', // be4fbbc5
    'common.close': 'Schließen', // 7d9eb7ac
    'common.back': 'Zurück', // 76900f1b
    'common.itemsTotalOne': '1 Eintrag', // d1ecad4a
    'common.itemsTotal': '{n} Einträge', // 9d073515
    'common.remove': 'Entfernen', // c3812fc4
    'common.home': 'Übersicht', // 3a786953
    'services.notChecked': 'Noch nicht geprüft', // 881d23f6
    'common.copy': 'Kopieren', // e21f935f
    'nav.vpn': 'VPN', // 2762a067
    'dnssrv.continue': 'Fortfahren', // 31fbef16
    'services.install': 'Installieren', // 569ca49f
    'services.installed': '{name} installiert.', // 1b88c332
    'services.operation.title': '{name} wird installiert', // cdcbe249
    'services.operation.removeTitle': '{name} wird entfernt', // 84acd2f6
    'services.operation.removeFailedTitle': '{name}: Entfernen angehalten', // adce3808
    'services.operation.removeHint': 'Niemand muss etwas tun. Zuerst entfernt: {together}. Der Vorgang läuft weiter, auch wenn Sie diese Seite schließen oder das Panel neu startet.', // 832f06af
    'services.operation.phase.removing': '{name} wird entfernt…', // 6adf7b35
    'services.operation.phase.removeSetting': 'Geplante Prüfungen werden ausgeschaltet…', // 5646a17f
    'services.operation.phase.installingStep': '{name} wird installiert…', // 9a6d1018
    'services.operation.installTogetherHint': 'Niemand muss etwas tun. In diesem einen Vorgang zuerst installiert: {together}. Er läuft weiter, auch wenn Sie diese Seite schließen oder das Panel neu startet.', // 4dac5e59
    'services.operation.installTogetherKept': 'Vor dem fehlgeschlagenen Schritt installiert und beibehalten: {names}. Klicken Sie nach dem Beheben des Grundes erneut auf „Installieren“; nur was noch fehlt, wird installiert.', // 9eb28986
    'services.operation.activeCheckInProgress': 'Das Panel prüft noch, ob ein Paketvorgang aktiv ist. Versuchen Sie es gleich erneut.', // 5869b007
    'services.operation.actionLocked': 'Ein anderer Paketvorgang oder eine Sicherheitsprüfung läuft bereits.', // 0df1303f
    'services.operation.starting': 'Servervorgang wird gestartet…', // c8c790f3
    'services.operation.running': 'Installation läuft…', // ce9c4dee
    'services.operation.recoveringRequest': 'Es wird geprüft, ob die vorherige Installationsanfrage den Server erreicht hat…', // 53885bec
    'common.reloadPage': 'Seite neu laden', // 437d0d63
    'login.panelAddressHint': 'Eingerichtete HTTPS-Adresse für dieses Panel:', // b817f232
    'license.connectionRetry': 'Die letzte Zugriffsprüfung ist fehlgeschlagen. Sie wird automatisch wiederholt; die aktuelle Seite bleibt erhalten, solange der zuletzt bestätigte Zugriff gültig ist.', // 97b993b1
    'services.operation.reloadHelp': 'Das Neuladen stellt die Verbindung zum aufgezeichneten Vorgang wieder her. Es startet keine weitere Installation.', // b7a98f28
    'services.operation.reconnecting': 'Verbindung unterbrochen. Sie wird wiederhergestellt, ohne das Panel freizugeben…', // d8de1714
    'services.operation.reconnectingAuto': 'Diese Seite fragt den Server alle paar Sekunden von selbst erneut; Sie müssen nichts anklicken.', // d3b01c97
    'services.operation.reconnectSlow': 'Diese Seite hat seit mehr als einer Minute keine brauchbare Antwort vom Panel erhalten; deshalb ist das Ergebnis dieses Vorgangs noch nicht bekannt. Das bedeutet nicht, dass er fehlgeschlagen ist: Der Server bewahrt die Aufzeichnung des Vorgangs auf, und diese Seite fragt von selbst weiter. Starten Sie den Vorgang nicht erneut. Wenn das Panel noch immer nicht antwortet, prüfen Sie auf dem Server, ob es läuft: sudo systemctl status celikpanel-panel. Ist es gestoppt, starten Sie es mit sudo systemctl start celikpanel-panel und laden Sie dann diese Seite neu.', // af6b9a48
    'services.operation.refreshing': 'Servervorgang beendet. Der aktuelle Zustand des Dienstes wird überprüft…', // 3f0cf1f1
    'services.operation.backgroundHint': 'Die Installation läuft auf dem Server weiter, auch wenn Sie diese Seite schließen oder neu laden. Wenn Sie zurückkommen, findet diese Seite dieselbe Installation und zeigt, wie sie vorankommt; eine zweite startet sie nie. Andere Änderungen im Panel warten, bis das Ergebnis bekannt ist.', // 3d24a42f
    'services.operation.id': 'Vorgang: {id}', // f9fbf513
    'services.operation.dismiss': 'Installationsfehler schließen', // 399c6e91
    'services.operation.startFailed': 'Die Installation konnte nicht gestartet werden. Der Server hat keinen aktiven Vorgang zurückgegeben.', // 11a1d23f
    'services.operation.recoveryStorageUnavailable': 'Die Installation wurde nicht gestartet. Dieser Browser lässt das Panel die kleine Notiz nicht speichern, die es braucht, um eine Installation nach dem Neuladen der Seite weiterzuverfolgen. Erlauben Sie dieser Website, Daten in Ihrem Browser zu speichern, und versuchen Sie es dann erneut.', // 69394af3
    'services.operation.failedTitle': '{name}: Installation fehlgeschlagen', // 8c734dae
    'services.operation.stoppedTitle': '{name}: Installation angehalten', // 31e77313
    'services.operation.failedChecking': 'Installation fehlgeschlagen. Der entstandene Zustand des Dienstes wird geprüft.', // 61527721
    'services.operation.failedCheckingHint': 'Der Fehler ist aufgezeichnet. CelikPanel prüft, was sich geändert hat, bevor ein anderer Vorgang möglich ist. Die Installation startet nicht automatisch neu.', // fddc1542
    'services.operation.failedConnectionHint': 'Die Installation ist fehlgeschlagen, und der entstandene Zustand des Dienstes kann im Moment nicht geprüft werden. Prüfen Sie die Verbindung zu Panel und Agent. CelikPanel wiederholt die Prüfung des Zustands, nicht die Installation.', // 325a2363
    'services.operation.stepLeftTitle': '{name}: installiert, ein Schritt fehlt noch', // 99980f50
    'services.operation.stepLeftChecking': 'Die Installation selbst ist abgeschlossen, ein Schritt danach nicht. Der entstandene Zustand des Dienstes wird geprüft.', // 75fde470
    'services.operation.held': 'Der Agent des Servers hält jede Änderung an diesem Server zurück.', // 89e39461
    'services.operation.heldHint': 'Websites, E-Mail und DNS laufen weiter. Sie als Eigentümer des Servers: Führen Sie auf dem Server sudo systemctl restart celikpanel-agent aus. Nur der Agent startet neu; er schließt seine Prüfung beim Start ab und nimmt danach wieder Änderungen an. Dieses Fenster sieht von selbst erneut nach und schließt sich; nichts wird ein zweites Mal installiert. Ist es eine Minute später noch da, nennt der Agent den Grund: sudo journalctl -u celikpanel-agent -n 50.', // 263ed984
    'services.operation.uncertainHint': 'Der aktuelle Stand des Servers ist nicht bestätigt. CelikPanel prüft dieselbe Anfrage; starten Sie keine zweite Installation. Wenn das so bleibt, prüfen Sie die Verbindung zum Server und sehen Sie anhand der Vorgangs-ID in seinen Protokollen nach.', // d4c93b10
    'services.operation.verifyingHint': 'Der Servervorgang ist beendet. CelikPanel überprüft den aktuellen Zustand des Dienstes, bevor eine weitere Änderung möglich ist. Das Warten auf diese Prüfung führt die Installation nicht erneut aus.', // b35ffc09
    'services.operation.failureNextStep': 'Folgen Sie den Hinweisen zur Behebung oben. Sehen Sie sich den Zustand der Komponente und die gemeldeten Details an, bevor Sie eine andere Änderung starten. Das Schließen dieser Meldung wiederholt den Vorgang nicht.', // ab8e3fe0
    'services.operation.phase.scanning': 'Installierte Dienste werden geprüft…', // c1fd803a
    'services.operation.phase.syncing': 'Zugehörige Dienstkonfiguration wird angewendet…', // bd7532e4
    'services.operation.phase.syncing_dns': 'Erforderliche DNS-Konfiguration wird veröffentlicht…', // 4a7c76df
    'services.operation.phase.firewall_waiting': 'Wartet: Auf diesem Server läuft eine andere Änderung oder die Paketverwaltung ist beschäftigt; die Aktualisierung der Firewall wartet daher und hat noch nichts gestartet. Niemand muss etwas tun: Sie läuft von selbst weiter, sobald der Server frei ist.', // 13060a34
    'services.operation.phase.package_manager_waiting': 'Wartet: Auf diesem Server läuft ein Paketvorgang, zum Beispiel die eigene Aktualisierungsprüfung des Systems. Dieser Vorgang hat noch nicht begonnen und nichts geändert. Niemand muss etwas tun: Er beginnt von selbst, sobald der Paketvorgang endet. Dauert das länger als eine halbe Minute, hält er an und sagt es.', // ce7f090d
    'services.operation.failed': 'Die Installation ist auf dem Server fehlgeschlagen.', // dee8a39f
    'services.operation.resultUnknown': 'CelikPanel konnte das Ergebnis eines Schritts dieser Installation nicht bestätigen und hat deshalb angehalten, statt zu raten. Auf dem Server muss dafür nichts geprüft oder repariert werden. Was Sie tun: Starten Sie dieselbe Installation erneut; was bereits abgeschlossen ist, bleibt erhalten, und dieser Schritt wird noch einmal ausgeführt. Hält sie ein zweites Mal beim selben Schritt an, geben Sie die Zeile unter „Details“ an den Serveradministrator oder den Support weiter.', // fa34bca0
    'services.operation.phase.queued': 'Auf dem Server eingereiht…', // a1bcfd2d
    'services.operation.phase.running': 'Installation läuft…', // ce9c4dee
    'services.operation.phase.preparing': 'Pakete werden vorbereitet…', // 4ca0d085
    'services.operation.phase.downloading': 'Pakete werden heruntergeladen…', // 47622a26
    'services.operation.phase.installing': 'Pakete werden installiert…', // 95de7a5b
    'services.operation.phase.configuring': 'Dienst wird konfiguriert…', // b10e30a9
    'services.operation.phase.starting': 'Dienst wird gestartet…', // 7d86ad11
    'services.operation.phase.verifying': 'Dienst wird überprüft…', // 2d28b633
    'services.operation.phase.finalizing': 'Installation wird abgeschlossen…', // 18893c16
    'users.cancel': 'Abbrechen', // 19766ed6
    'imp.banner': 'Sie sehen das Panel als {name}.', // fd2d1100
    'imp.bannerBy': 'Ansicht als {name}. Sie sind {operator}; alles, was Sie hier tun, wird unter Ihrem Namen aufgezeichnet.', // facafac1
    'imp.return': 'Zurück zu meinem Konto', // d25cdda2
    'profile.changePassword': 'Passwort ändern', // 3f9c991f
    'profile.changeEmail': 'E-Mail-Adresse ändern', // ff2ec261
    'profile.current': 'Aktuelles Passwort', // 72ed2bd7
    'profile.new': 'Neues Passwort', // 3dd9df44
    'profile.new2': 'Neues Passwort (wiederholen)', // 2b88114d
    'profile.mismatch': 'Die neuen Passwörter stimmen nicht überein.', // 8298ff58
    'profile.changed': 'Passwort geändert.', // a768c77b
    'profile.wrongCurrent': 'Das aktuelle Passwort ist falsch.', // 7bd90cab
    'nav.import': 'Import', // 2cff9baa
    'err.REQUEST_ID_REQUIRED': 'Diese Seite wurde geöffnet, bevor CelikPanel aktualisiert wurde; deshalb hat der Server die Änderung nicht angenommen und nichts geändert. Laden Sie die Seite neu und nehmen Sie die Änderung dann erneut vor.', // 7da7f7b9
    'err.REQUEST_ID_REUSED': 'Diese Änderung wurde mit einer Kennung gesendet, die der Server bereits für eine andere Änderung verwendet hat; deshalb wurde sie nicht ausgeführt. Laden Sie die Seite neu und nehmen Sie die Änderung dann erneut vor.', // 00a4acae
    'err.REQUEST_IN_PROGRESS': 'Diese Änderung läuft noch auf dem Server. Sie wurde nicht ein zweites Mal gestartet. Warten Sie etwas und laden Sie dann die Seite neu, um das Ergebnis zu sehen; senden Sie die Änderung nicht erneut.', // 096f0bdd
    'err.REQUEST_OUTCOME_UNKNOWN': 'CelikPanel wurde neu gestartet oder ist ausgefallen, während diese Änderung lief; deshalb ist nicht bekannt, ob sie abgeschlossen wurde. Sie wird nicht von selbst erneut ausgeführt. Laden Sie die Seite neu und prüfen Sie den aktuellen Stand; nehmen Sie die Änderung nur dann erneut vor, wenn sie fehlt.', // 86d80130
    'err.REQUEST_COMPLETED_RESULT_NOT_RETAINED': 'Diese Änderung wurde bereits vorgenommen; sie wurde nicht ein zweites Mal ausgeführt. Ihr Ergebnis wurde nur einmal angezeigt und wird nicht aufbewahrt. Laden Sie die Seite neu, um den aktuellen Stand zu sehen; wenn Sie das einmal Angezeigte (ein Passwort oder eine Konfigurationsdatei) noch brauchen, erstellen Sie es neu.', // fc8cd3cc
    'err.REQUEST_COMPLETED_RESULT_NOT_RETAINED.failed': 'Diese Änderung endete bereits mit einem Fehler, und die Antwort darauf wird nicht aufbewahrt; sie wurde nicht ein zweites Mal versucht. Laden Sie die Seite neu und prüfen Sie den aktuellen Stand; nehmen Sie die Änderung nur dann erneut vor, wenn sie fehlt.', // aafea473
    'common.lostAsked': 'Für diese Änderung kam keine Antwort an, und auch eine weitere Anfrage nach derselben Antwort brachte keine; deshalb ist nicht bekannt, ob die Änderung vorgenommen wurde. Ein erneutes Nachfragen führt die Änderung nie ein zweites Mal aus.', // c551ae4b
    'common.lostInterrupted': 'CelikPanel wurde neu gestartet oder ist ausgefallen, während diese Änderung lief; deshalb ist nicht bekannt, ob sie abgeschlossen wurde. Sie wird nicht von selbst erneut ausgeführt.', // 5e4b2211
    'common.lostRunning': 'Diese Änderung läuft noch auf dem Server; deshalb ist ihr Ergebnis noch nicht bekannt. Sie wurde nicht ein zweites Mal gestartet.', // 5240880f
    'common.lostStateReading': 'Der hier angezeigte Stand wird erneut gelesen. Bedienelemente, die etwas ändern oder entfernen, bleiben ausgeschaltet, bis er gelesen wurde.', // 2a9dd0f3
    'common.lostStateRead': 'Der hier angezeigte Stand wurde um {time} erneut gelesen. Prüfen Sie ihn, bevor Sie die Änderung erneut vornehmen; falls die Änderung noch laufen könnte, prüfen Sie nach einer Weile erneut.', // d1a15ad2
    'common.lostStateUnread': 'Der aktuelle Stand konnte nicht erneut gelesen werden; Bedienelemente, die etwas ändern oder entfernen, bleiben daher ausgeschaltet. Prüfen Sie erneut.', // b4e5f661
    'common.lostStateMade': 'Die Antwort auf diese Änderung hat diese Seite nicht erreicht, aber der um {time} erneut gelesene Stand zeigt die Änderung; sie wurde also vorgenommen. Es muss nichts erneut gesendet werden.', // 67475d28
    'common.lostStateNotMade': 'Der um {time} erneut gelesene Stand zeigt die Änderung nicht; es ist also nicht bekannt, dass sie vorgenommen wurde. Ihre Eingaben sind noch da. Falls der Server noch daran arbeitet, kann die Änderung später erscheinen: Prüfen Sie erneut, bevor Sie sie ein zweites Mal senden.', // 93bdbcf2
    'recovery.waitingProlongedLoading': 'CelikPanel wird noch geladen; es öffnet sich von selbst. Wenn diese Seite so bleibt, laden Sie sie neu.', // 92af90c6
    'recovery.waitingLong': 'Das Panel hat seit einer Weile nicht geantwortet. CelikPanel prüft von selbst weiter; Sie können auch jetzt prüfen.', // 6ed33a30
    'recovery.checkNow': 'Jetzt prüfen', // 2937cffb
    'recovery.failure.network': 'Die Verbindung zum Panel ist fehlgeschlagen, bevor es geantwortet hat (abgelehnt, geschlossen oder nicht erreichbar). Wenn das anhält, prüft der Serveradministrator, ob der Dienst CelikPanel läuft.', // fd460c26
    'recovery.failure.status': 'Der Server hat mit dem HTTP-Fehler {status} geantwortet. Wenn das anhält, prüft der Serveradministrator den Dienst CelikPanel und sein Protokoll.', // 8f294f36
    'recovery.lastKnown': 'Zuletzt bekannt, vor diesem Warten: {cause}', // 5e831246
    'recovery.failure.invalid': 'Das Panel hat geantwortet, aber diese Seite konnte die Antwort nicht lesen. Beim Neuladen von CelikPanel wird die Oberfläche geladen, die zum Panel passt.', // 47407155
};
