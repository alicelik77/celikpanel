// Written by scripts/translations.mjs; do not edit by hand.
export const routes: Record<string, Record<string, string>> = {
    apiTokens: {
        'apitok.title': 'API-Token', // fa884c0e
        'apitok.desc': 'Lassen Sie Ihre eigenen Programme und Skripte mit diesem Konto arbeiten: Domains, DNS-Einträge, Postfächer, Datenbanken und Sicherungen auflisten und ändern. Ein Token erreicht nie Passwörter, die Zwei-Faktor-Anmeldung, andere Token oder Servereinstellungen.', // 4ec9de4c
        'apitok.checking': 'Ihre API-Token werden gelesen…', // 43c7f883
        'apitok.readFailed': 'Ihre API-Token konnten nicht gelesen werden; deshalb werden keine angezeigt. Das bedeutet nicht, dass es keine gibt. Es wurde nichts geändert.', // 49570aa8
        'apitok.off.admin': 'Die Remote-API ist auf diesem Server ausgeschaltet; deshalb funktioniert jetzt kein Token. Schalten Sie sie unter „Einstellungen“, „Panel“ ein.', // cfc25162
        'apitok.off.other': 'Die Remote-API ist auf diesem Server ausgeschaltet; deshalb funktioniert jetzt kein Token. Der Administrator kann sie einschalten.', // 8ef627bc
        'apitok.off.open': 'Einstellungen öffnen', // 3f940108
        'apitok.refused.plan': 'Ihr Tarif enthält die Remote-API nicht; deshalb können Sie kein Token erstellen, und vorhandene funktionieren nicht. Bitten Sie {grantor}, „Remote-API“ in Ihren Tarif aufzunehmen.', // 89560f67
        'apitok.refused.noSubscription': 'Dieses Konto hat noch kein Abonnement; deshalb kann es die Remote-API nicht verwenden. Bitten Sie {grantor}, einen Tarif zuzuweisen.', // a7151af7
        'apitok.refused.impersonation': 'Token erstellt der Inhaber des Kontos mit seiner eigenen Anmeldung, nicht über „Anmelden als“. Entfernen können Sie ein Token hier trotzdem.', // 9bd920e0
        'apitok.grantor.admin': 'den Administrator', // 3633d78a
        'apitok.grantor.provider': 'Ihren Anbieter ({name})', // be4fbbc5
        'apitok.name': 'Name', // dcd1d522
        'apitok.namePlaceholder': 'Zum Beispiel: Sicherungsskript', // 730987f4
        'apitok.scope': 'Was es darf', // e4d4e49f
        'apitok.scope.read': 'Nur lesen', // 8ac76735
        'apitok.scope.manage': 'Lesen und ändern', // 216c1101
        'apitok.expiry': 'Endet nach', // 9826e25b
        'apitok.days': '{n} {n|one=Tag|other=Tagen}', // 901bac8a
        'apitok.password': 'Ihr aktuelles Passwort', // 4e2baa8d
        'apitok.code': 'Zwei-Faktor-Code', // 1f5531e2
        'apitok.reauthHint': 'Ein Token ist ein dauerhafter Schlüssel zu Ihrem Konto; deshalb wird Ihr Passwort erneut abgefragt (und Ihr Zwei-Faktor-Code, wenn die Zwei-Faktor-Anmeldung eingeschaltet ist).', // 12c0b5a6
        'apitok.reauthNeeded': 'Geben Sie Ihr aktuelles Passwort ein, um ein Token zu erstellen.', // 7ded400f
        'apitok.reauthNeededCode': 'Geben Sie Ihr aktuelles Passwort und den 6-stelligen Code aus Ihrer Authentifizierungs-App ein, um ein Token zu erstellen.', // f1ae647a
        'apitok.reauthFailed': 'Das Passwort oder der Zwei-Faktor-Code ist nicht richtig; deshalb wurde kein Token erstellt. Geben Sie beides erneut ein.', // af494ea5
        'apitok.reauthLimited': 'Zu viele Passwortversuche; deshalb wurde kein Token erstellt. Warten Sie einige Minuten und versuchen Sie es dann erneut.', // 7e5cc1f5
        'apitok.create': 'Token erstellen', // 854dc3db
        'apitok.creating': 'Das Token wird erstellt…', // 5efb70f1
        'apitok.nameRequired': 'Geben Sie dem Token einen Namen (bis zu 64 Zeichen), damit Sie später wissen, wo es verwendet wird.', // 80c7048c
        'apitok.limit': 'Sie haben {n} funktionierende Token; mehr kann ein Konto nicht haben. Entfernen Sie zuerst eines, das Sie nicht mehr verwenden.', // 0d26cca5
        'apitok.made.title': 'Kopieren Sie Ihr neues Token jetzt', // 013cadca
        'apitok.made.desc': 'Es wird nur dieses eine Mal angezeigt, und CelikPanel bewahrt es nicht auf. Bewahren Sie es wie ein Passwort auf. Senden Sie es als Header Authorization: Bearer <Token>.', // 614b240c
        'apitok.made.copy': 'Kopieren', // e21f935f
        'apitok.made.copied': 'Kopiert', // 8d525e5f
        'apitok.made.done': 'Ich habe es gespeichert', // d8163198
        'apitok.unknown': 'Die Antwort ist nicht angekommen; deshalb ist nicht bekannt, ob ein Token erstellt wurde. Die Liste wurde erneut gelesen: Steht darin ein Token, das Sie nie gesehen haben, entfernen Sie es und erstellen Sie ein neues.', // 136e28bd
        'apitok.notRetained': 'Ein Token wurde erstellt, aber seine Antwort ging unterwegs verloren, und es kann nicht noch einmal angezeigt werden. Entfernen Sie das neueste Token in der Liste und erstellen Sie ein neues.', // fcb0eb55
        'apitok.empty': 'Noch keine API-Token.', // 6fb7242c
        'apitok.state.active': 'Funktioniert', // a92f0449
        'apitok.state.expired': 'Abgelaufen', // 424a2551
        'apitok.state.ended': 'Beendet: Ihr Passwort, Ihre E-Mail-Adresse oder Ihre Zwei-Faktor-Anmeldung wurde nach der Erstellung geändert, oder ein Administrator hat das Konto geändert', // 8f48ecfa
        'apitok.created': 'Erstellt am {date}', // 76ea75f3
        'apitok.expires': 'endet am {date}', // c41d2792
        'apitok.lastUsed': 'zuletzt verwendet am {date} von {ip}', // 08f0ad52
        'apitok.neverUsed': 'nie verwendet', // dd57c281
        'apitok.remove': 'Entfernen', // c3812fc4
        'apitok.remove.title': 'Token „{name}“ entfernen?', // e7d7f6d8
        'apitok.remove.message': 'Programme, die es verwenden, funktionieren sofort nicht mehr. Ein entferntes Token lässt sich nicht zurückholen; Sie können ein neues erstellen.', // f5020c77
        'apitok.remove.progress': 'Token wird entfernt', // 10e5831a
        'apitok.remove.done': 'Das Token wurde entfernt. Es funktioniert nicht mehr.', // 590d5db6
        'apitok.remove.failed': 'Das Token wurde nicht entfernt. {reason}', // 47ec0926
        'apitok.remove.unknown': 'Die Antwort ist nicht angekommen; deshalb ist nicht bekannt, ob das Token entfernt wurde. Die Liste wurde erneut gelesen; entfernen Sie es noch einmal, wenn es weiterhin aufgeführt ist.', // 327f963c
        'apitok.error.generic': 'Der Server hat die Anforderung nicht angenommen; deshalb wurde nichts geändert. Versuchen Sie es erneut; wiederholt es sich, kann der Administrator das Protokoll des Panels prüfen.', // 1d436298
        'apitok.error.disabled': 'Die Remote-API wurde auf diesem Server inzwischen ausgeschaltet; deshalb wurde kein Token erstellt.', // f8b3dfa8
        'apitok.error.permission': 'Ihr Tarif enthält die Remote-API nicht; deshalb wurde kein Token erstellt.', // 30f52307
        'apitok.switch.title': 'Remote-API', // b624938a
        'apitok.switch.desc': 'Ermöglicht Konten, unter „Mein Konto“ API-Token für ihre eigenen Programme zu erstellen. Ausgeschaltet, bis Sie sie einschalten.', // f4ffbbc6
        'apitok.switch.checking': 'Es wird gelesen, ob die Remote-API eingeschaltet ist…', // 8e5c2f47
        'apitok.switch.readFailed': 'Ob die Remote-API eingeschaltet ist, konnte nicht gelesen werden. Es wurde nichts geändert.', // 814d9cc5
        'apitok.switch.on': 'Ein: {n} funktionierende Token auf diesem Server.', // c6f5dd72
        'apitok.switch.off': 'Aus: Auf diesem Server funktioniert kein API-Token.', // 80bc6921
        'apitok.switch.turnOn': 'Einschalten', // 5a1f096a
        'apitok.switch.turnOff': 'Ausschalten', // 06f0e210
        'apitok.switch.onTitle': 'Remote-API einschalten?', // f34c5b6a
        'apitok.switch.onMessage': 'Konten, deren Tarif „Remote-API“ enthält (das gilt für jeden Tarif mit allen Berechtigungen), können dann unter „Mein Konto“ Token erstellen. Ein Token erreicht nur Domains, DNS-Einträge, Postfächer, Datenbanken und Sicherungen des eigenen Kontos, nie Passwörter, andere Konten oder Servereinstellungen. Sie können die Remote-API jederzeit ausschalten.', // d6a164c5
        'apitok.switch.offTitle': 'Remote-API ausschalten?', // 2eb49cd3
        'apitok.switch.offMessage': 'Alle API-Token auf diesem Server funktionieren sofort nicht mehr. Die Token bleiben erhalten und funktionieren wieder, wenn Sie sie wieder einschalten.', // 3c2e0b8c
        'apitok.switch.progressOn': 'Die Remote-API wird eingeschaltet', // 26069a03
        'apitok.switch.progressOff': 'Die Remote-API wird ausgeschaltet', // bb897e5d
        'apitok.switch.doneOn': 'Die Remote-API ist eingeschaltet.', // 11222076
        'apitok.switch.doneOff': 'Die Remote-API ist ausgeschaltet. Jetzt funktioniert kein Token.', // e01ccac7
        'apitok.switch.failed': 'Die Einstellung wurde nicht geändert. {reason}', // f077a231
        'apitok.switch.unknown': 'Die Antwort ist nicht angekommen; deshalb ist nicht bekannt, ob sich die Einstellung geändert hat. Sie wurde erneut gelesen; sehen Sie sich die Zeile oben an.', // c2777f93
    },
    appsWords: {
        'appsw.db.notOffered': 'Datenbanken gehören nicht zu diesem Abonnement, und diese Anwendung braucht eine. Bitten Sie {grantor}, sie aufzunehmen.', // 8f82e717
        'appsw.db.notOffered.you': 'Datenbanken gehören nicht zu diesem Abonnement, und diese Anwendung braucht eine. Für diesen Kunden nehmen Sie sie auf der Seite „Benutzer“ auf.', // 65100fef
        'appsw.db.limit': 'Das Datenbanklimit dieses Abonnements ist erreicht, und diese Anwendung braucht eine eigene Datenbank. Löschen Sie eine Datenbank, die nicht mehr verwendet wird, oder bitten Sie Ihren Anbieter um einen größeren Tarif.', // 0e5518a0
        'appsw.db.limit.administrator': 'Das Datenbanklimit dieses Abonnements ist erreicht, und diese Anwendung braucht eine eigene Datenbank. Löschen Sie eine Datenbank, die nicht mehr verwendet wird, oder geben Sie dem Abonnement einen größeren Tarif.', // f63d87a8
        'appsw.disk.subscription': 'Dieses Abonnement hat nicht mehr genug Speicherplatz für diese Anwendung. Geben Sie Speicherplatz frei, oder bitten Sie Ihren Anbieter um einen größeren Tarif.', // b60f8b38
        'appsw.disk.subscription.administrator': 'Dieses Abonnement hat nicht mehr genug Speicherplatz für diese Anwendung. Geben Sie Speicherplatz frei, oder geben Sie dem Abonnement einen größeren Tarif.', // 40115c45
        'appsw.disk.server': 'Auf dem Server ist kein Platz für diese Anwendung. Der Administrator des Servers kann Speicherplatz freigeben.', // b188804e
        'appsw.disk.server.administrator': 'Auf dem Server sind dort, wo die Websites liegen, {free} MB frei, und diese Anwendung braucht etwa {needed} MB. Geben Sie auf dem Server Speicherplatz frei und installieren Sie dann.', // cf35a0fd
        'appsw.unmet': 'Diese Website erfüllt eine der Anforderungen dieser Anwendung nicht. Fragen Sie Ihren Anbieter, welche.', // 1d68a621
        'appsw.unmet.administrator': 'Diese Website erfüllt eine der Anforderungen dieser Anwendung nicht, und der Server hat nicht gesagt, welche.', // 8cd51508
        'appsw.removedDatabaseKept': '{name} wurde entfernt, aber die zugehörige Datenbank {database} konnte nicht entfernt werden. Entfernen Sie sie unter „Datenbanken“.', // 345ee41a
        'appsw.removedDatabaseKept.unnamed': '{name} wurde entfernt, aber die zugehörige Datenbank konnte nicht entfernt werden. Entfernen Sie sie unter „Datenbanken“.', // 92016d92
    },
    dataTools: {
        'dbt.size': 'Größe', // 1af85190
        'dbt.tables': 'Tabellen', // e3fe2a3f
        'dbt.connections': 'Offene Verbindungen', // 93a2bb5e
        'dbt.reading': 'Größe und Tabellen werden gelesen…', // a94809ae
        'dbt.unread': 'Größe und Tabellen konnten gerade nicht gelesen werden; die Datenbank selbst ist nicht betroffen.', // 16082189
        'dbt.connection': 'Verbindungsdaten', // 51bfffbc
        'dbt.host': 'Server', // aef7de28
        'dbt.port': 'Port', // 72e9a59f
        'dbt.database': 'Datenbank', // fa7fe671
        'dbt.user': 'Benutzername', // b82e11da
        'dbt.password': 'Passwort', // e7cf3ef4
        'dbt.passwordMade': 'Festgelegt, als die Datenbank erstellt wurde; ein neues vergeben Sie mit „Neues Passwort“ unten unter „Benutzer“.', // 49668b57
        'dbt.userMade': 'Mit der Datenbank erstellt.', // f56e0d9a
        'dbt.otherUsers': 'Mit der Datenbank erstellt; weitere Benutzer stehen unten unter „Benutzer“.', // 5fae5f56
        'dbt.export': 'Exportieren', // 36648955
        'dbt.import': 'Import', // 2cff9baa
        'dbt.copy': 'Kopieren', // e21f935f
        'dbt.check': 'Prüfen', // 9d60841e
        'dbt.repair': 'Tabellen reparieren', // 1769133d
        'dbt.exportTitle': '{name} wird exportiert', // ae0a23d4
        'dbt.exportReady': 'Der Export von {name} wird heruntergeladen ({size}).', // 115193b5
        'dbt.importHeading': 'Dump in {name} importieren', // 1a71f52a
        'dbt.importHint': 'Wählen Sie eine .sql- oder .sql.gz-Datei (bis zu 4 GiB). Zuerst wird eine Sicherheitskopie der Datenbank angelegt und unter „Sicherungen“ aufgeführt; bricht das Laden mit einem Fehler ab, wird die Datenbank auf den vorherigen Stand zurückgesetzt.', // 695d26c8
        'dbt.importEmpty': 'Datenbank zuerst leeren (bei einem vollständigen Dump empfohlen)', // 671d4079
        'dbt.importEmptyHint': 'Aus: Die Datei wird über den vorhandenen Inhalt geladen; Tabellen mit denselben Namen werden durch die der Datei ersetzt.', // 157974a6
        'dbt.importFile': 'Dump-Datei', // b33f0a95
        'dbt.importStart': 'Import', // 2cff9baa
        'dbt.importConfirm': '{file} in {name} laden? Zuerst wird eine Sicherheitskopie angelegt.', // 9fddfb6d
        'dbt.importConfirmEmpty': '{name} leeren und {file} hineinladen? Zuerst wird eine Sicherheitskopie angelegt; über den Bereich „Sicherungen“ lässt sich das also rückgängig machen.', // b357dfd0
        'dbt.importTitle': 'Import in {name}', // b1b50c37
        'dbt.imported': '{file} wurde in {name} geladen. Die Sicherheitskopie {safety} bleibt unter „Sicherungen“ erhalten.', // 237c1717
        'dbt.importBlockedClient': 'Der MariaDB-Client dieses Servers ist zu alt, um eine Datei sicher zu laden; deshalb ist der Import hier ausgeschaltet. Der Administrator aktualisiert die MariaDB-Pakete des Servers; danach funktioniert der Import.', // 4429642a
        'dbt.importBlockedUser': 'Diese Datenbank hat keinen Benutzer mit gespeichertem Passwort, unter dem die Datei geladen werden könnte. Fügen Sie ihr im Bereich „Datenbanken“ ihrer Domain einen Benutzer hinzu; danach funktioniert der Import.', // 5cad9de0
        'dbt.tooBig': 'Die Datei ist größer als 4 GiB; teilen Sie sie auf oder fragen Sie Ihren Administrator.', // d1f6e081
        'dbt.uploadNote': '{done} von {total} gesendet', // 8992b2fb
        'dbt.copyHeading': '{name} in eine neue Datenbank kopieren', // 355d4ed2
        'dbt.copyHint': 'Zum sicheren Testen von Änderungen. Die Kopie ist eine neue Datenbank mit eigenem Benutzer und zählt zum Datenbanklimit des Tarifs.', // eab8fb91
        'dbt.copyName': 'Name der Kopie', // da50c072
        'dbt.copyStart': 'Kopie erstellen', // a631e0b7
        'dbt.copyTitle': '{name} wird kopiert', // a26e7f39
        'dbt.copied': 'Die Kopie {copy} ist bereit (Benutzer {user}).', // b287d48a
        'dbt.checkTitle': '{name} wird geprüft', // 290d4263
        'dbt.repairTitle': '{name} wird repariert', // abd230b9
        'dbt.checkedOK': '{n} {n|one=Tabelle|other=Tabellen} geprüft; kein Problem gefunden.', // 78c9832a
        'dbt.checkedProblems': '{n} {n|one=Tabelle|other=Tabellen} geprüft; {p} {p|one=erfordert|other=erfordern} Aufmerksamkeit:', // a2b1e269
        'dbt.selfRepairing': '{n} {n|one=Tabelle verwendet|other=Tabellen verwenden} eine Speicher-Engine, die sich selbst repariert (InnoDB); dafür gibt es keinen Reparaturschritt.', // aafc8829
        'dbt.pgCheckOK': 'Für {n} {n|one=Tabelle|other=Tabellen} wurden die Statistiken aktualisiert und Speicherplatz zurückgewonnen (VACUUM ANALYZE). PostgreSQL hält seine Tabellen selbst konsistent; deshalb gibt es keinen Reparaturschritt.', // 4a97f1f6
        'dbt.close': 'Schließen', // 7d9eb7ac
        'opstep.dbExport.check': 'Die Datenbank wird geprüft', // be13860b
        'opstep.dbExport.dump': 'Der Dump von {name} wird geschrieben', // 66f42b17
        'opstep.dbExport.ready': 'Der Download wird vorbereitet', // 8c2ba9ce
        'opstep.dbImport.upload': 'Die Datei wird an den Server gesendet', // f745a176
        'opstep.dbImport.check': 'Die Datenbank und der Tarif werden geprüft', // ad308a1a
        'opstep.dbImport.safety': 'Die Sicherheitskopie wird angelegt', // 1b15184c
        'opstep.dbImport.load': 'Die Datei wird in {name} geladen', // 9054df08
        'opstep.dbImport.finish': 'Wird abgeschlossen', // 0052205c
        'opstep.dbCopy.check': 'Der Name und der Tarif werden geprüft', // 8dedaf47
        'opstep.dbCopy.create': '{copy} wird erstellt', // 73370a88
        'opstep.dbCopy.copy': 'Die Daten werden kopiert', // c82a6251
        'opstep.dbCheck.check': 'Die Datenbank wird geprüft', // be13860b
        'opstep.dbCheck.check_tables': 'Alle Tabellen werden geprüft', // 273ceb13
        'opstep.dbCheck.repair_tables': 'Die Tabellen werden repariert', // b4d50e47
        'vst.title': 'Besucher', // 68f7d7fb
        'vst.hint': 'Gezählt aus dem eigenen Zugriffsprotokoll dieser Website: Seitenaufrufe von Browsern, Bots getrennt. Besucher sind unterschiedliche Adressen pro Tag (für eine Woche oder einen Monat zusammengezählt); es wird keine Adresse aufbewahrt. Seiten werden ohne ihre Abfrageparameter angezeigt, verweisende Websites mit ihrem Namen.', // c878f8b1
        'vst.reading': 'Die Besucherstatistik wird gelesen…', // 2d896dc2
        'vst.unread': 'Die Besucherstatistik konnte gerade nicht gelesen werden. Die Website selbst ist nicht betroffen.', // 8bdce1a9
        'vst.readFailed': 'Das Zugriffsprotokoll konnte gerade nicht gelesen werden; deshalb fehlen möglicherweise der heutige und die neuesten Tage. Die zuvor aufbewahrten Tage werden angezeigt.', // fd7c4ba5
        'vst.partial': 'Das Zugriffsprotokoll ist sehr groß; deshalb wurde nur der neueste Teil gelesen, und ältere Tage sind möglicherweise unvollständig.', // 4ed671e7
        'vst.today': 'Heute', // 2b065c7c
        'vst.week': 'Letzte 7 Tage', // 0603deca
        'vst.month': 'Letzte 30 Tage', // f8f03fb4
        'vst.visitorsViews': 'Besucher · {views} Seitenaufrufe', // 2ea874da
        'vst.day': 'Tag', // 8f2364e1
        'vst.visitors': 'Besucher', // 68f7d7fb
        'vst.views': 'Seitenaufrufe', // fbd70afd
        'vst.hits': 'Anfragen', // ada27592
        'vst.sent': 'Gesendet', // c16bc82b
        'vst.none': 'In den letzten 7 Tagen wurden keine Besuche aufgezeichnet.', // 068d5653
        'vst.topPages': 'Meistbesuchte Seiten (7 Tage)', // 28bcab54
        'vst.topReferrers': 'Häufigste verweisende Websites (7 Tage)', // 48284c51
        'vst.noneYet': 'Noch keine.', // bd3ce633
        'ipl.title': 'IP-Adressen', // 5cd222d9
        'ipl.hint': 'Die Adressen dieses Servers. Jede Website antwortet unter jeder Adresse; deshalb teilen sich alle Websites jede davon. Eine eigene Adresse für eine einzelne Website wird noch nicht angeboten.', // 1df24849
        'ipl.reading': 'Die Adressen werden gelesen…', // f1f16a0f
        'ipl.unread': 'Die Adressen des Servers konnten gerade nicht gelesen werden. Es wurde nichts geändert.', // 16803269
        'ipl.public': 'öffentlich', // efa1f375
        'ipl.private': 'privates Netzwerk', // b9501d0b
        'ipl.shared': 'von {n} {n|one=Website|other=Websites} gemeinsam genutzt', // ba962444
        'dbu.newPassword': 'Neues Passwort', // 3dd9df44
        'dbu.newPasswordFor': 'Neues Passwort für {user}', // db343aaa
        'dbu.newPasswordHint': 'Das neue Passwort gilt sofort, und die offenen Verbindungen dieses Benutzers werden geschlossen. Alles, was sich mit dem alten Passwort verbindet, funktioniert nicht mehr, bis es das neue erhält.', // 330c5f90
        'dbu.change': 'Passwort ändern', // 3f9c991f
        'dbu.title': 'Das Passwort von {user} wird geändert', // b11c45c4
        'dbu.done': 'Das Passwort von {user} wurde geändert. Websites und Programme, die sich als {user} verbinden, brauchen das neue Passwort in ihrer eigenen Konfiguration (bei WordPress DB_PASSWORD in wp-config.php); bis dahin erreichen sie die Datenbank nicht.', // d400b0de
        'dbu.doneApp': 'Das Passwort von {user} wurde geändert, und die Website mit {app} auf {domain} hat es in ihrer Konfigurationsdatei erhalten; sie funktioniert also weiter. Jedes andere Programm, das sich als {user} verbindet, braucht das neue Passwort ebenfalls.', // d6018e72
        'dbu.doneAppKept': 'Das Passwort von {user} wurde geändert, aber die Konfigurationsdatei der Website mit {app} auf {domain} wurde nicht aktualisiert ({detail}). Tragen Sie das neue Passwort jetzt dort ein; bis dahin erreicht die Website ihre Datenbank nicht.', // b7729fc1
        'dbu.failed': 'Das Passwort wurde nicht geändert.', // 4bbd7368
        'dbu.unknown': 'Die Antwort ist nicht angekommen; deshalb ist nicht bekannt, ob sich das Passwort von {user} geändert hat. Die Liste wurde erneut gelesen; funktioniert die Website nicht mehr, legen Sie noch einmal ein neues Passwort fest.', // cc922552
        'opstep.dbUserPassword.check': '{user} und das neue Passwort werden geprüft', // ad17ac9e
        'opstep.dbUserPassword.password': 'Das neue Passwort wird auf dem Datenbankserver gesetzt', // baedcd0f
        'dbu.users': 'Benutzer', // 6b0cc904
        'dbu.noUsers': 'Kein Benutzer kann diese Datenbank erreichen.', // 368a1fe3
        'dbu.accessOwner': 'mit der Datenbank erstellt', // e3412b7d
        'dbu.accessRead': 'nur lesen', // 1e5e3ce2
        'dbu.accessWrite': 'lesen und schreiben', // f685a358
        'dbu.add': 'Benutzer hinzufügen', // eec5c73a
        'dbu.addHeading': 'Neuer Benutzer für {database}', // af6f2a00
        'dbu.name': 'Name', // dcd1d522
        'dbu.nameHint': 'Bis zu 16 Kleinbuchstaben, Ziffern oder Unterstriche. Der Name der Datenbank wird vorangestellt; so ist der vollständige Name auf diesem Server eindeutig.', // afa2f9c0
        'dbu.access': 'Zugriff', // ec5ba0ab
        'dbu.accessReadHint': 'Kann alle Tabellen lesen, auch später hinzugefügte; kann nichts ändern. Für Berichte, für Sicherungen durch ein anderes Programm oder für eine zweite Website, die nur Daten anzeigt.', // 1474d235
        'dbu.accessWriteHint': 'Kann die Daten lesen und ändern und Tabellen hinzufügen, wie der mit der Datenbank erstellte Benutzer. Kann keine Datenbanken oder Benutzer erstellen.', // 820496cb
        'dbu.addStart': 'Benutzer hinzufügen', // 9130990e
        'dbu.addTitle': '{user} wird hinzugefügt', // be3f289c
        'dbu.addedRead': '{user} wurde hinzugefügt und kann {database} lesen. Der Benutzer verbindet sich mit dem Passwort, das Sie festgelegt haben; ändern kann er nichts.', // 461c2284
        'dbu.addedWrite': '{user} wurde hinzugefügt und kann {database} lesen und ändern. Der Benutzer verbindet sich mit dem Passwort, das Sie festgelegt haben.', // d6181091
        'dbu.addFailed': 'Der Benutzer wurde nicht hinzugefügt.', // b44f9f15
        'dbu.addUnknown': 'Die Antwort ist nicht angekommen; deshalb ist nicht bekannt, ob {user} hinzugefügt wurde. Die Liste wurde erneut gelesen: Steht {user} darin, wurde der Benutzer hinzugefügt; wenn nicht, fügen Sie ihn erneut hinzu.', // bd52efee
        'dbu.remove': 'Benutzer entfernen', // 84a18f0e
        'dbu.removeUser': '{user} entfernen', // fa93a819
        'dbu.removeConfirm': '{user} entfernen? Der Benutzer kann sich dann nicht mehr mit {database} verbinden. Die Datenbank, ihre Tabellen und ihre Daten bleiben, wie sie sind; alles, was sich als {user} verbindet, funktioniert nicht mehr.', // d6bc2212
        'dbu.removeTitle': '{user} wird entfernt', // a83467de
        'dbu.removed': '{user} wurde entfernt. {database} und die Daten darin wurden nicht geändert.', // fdf730de
        'dbu.removeFailed': 'Der Benutzer wurde nicht entfernt.', // 33d89126
        'dbu.removeUnknown': 'Die Antwort ist nicht angekommen; deshalb ist nicht bekannt, ob {user} entfernt wurde. Die Liste wurde erneut gelesen: Steht {user} noch darin, entfernen Sie den Benutzer erneut.', // 853aab9d
        'opstep.dbUserAdd.check': 'Der Name, das Passwort und der Tarif werden geprüft', // 80746991
        'opstep.dbUserAdd.create': '{user} wird auf dem Datenbankserver erstellt und erhält den Zugriff', // aa5010a0
        'opstep.dbUserRemove.check': '{user} wird geprüft', // a7bea27c
        'opstep.dbUserRemove.delete': '{user} und der Zugriff werden vom Datenbankserver entfernt', // fc23bd79
        'err.DATABASE_USER_EXISTS': 'Auf diesem Datenbankserver gibt es bereits einen Datenbankbenutzer mit diesem Namen. Wählen Sie einen anderen Namen; es wurde nichts geändert.', // 05a5f461
        'err.DATABASE_NAME_TOO_LONG': 'Der Datenbankname {name} ist um {over} zu lang. Wählen Sie einen kürzeren Namen oder einen mit weniger Unterstrichen (jeder Unterstrich zählt als zwei Zeichen). Es wurde nichts geändert.', // 28586961
        'err.DATABASE_USER_NAME_INVALID': 'Der Name muss aus 1 bis 16 Kleinbuchstaben, Ziffern oder Unterstrichen bestehen, darf nicht „user“ lauten und zusammen mit dem Namen der Datenbank höchstens 63 Zeichen lang sein. Es wurde nichts geändert.', // ca43c08f
        'err.DATABASE_USER_ENGINE_FAILED': 'Der Datenbankserver hat es nicht ausgeführt; in der Liste hat sich nichts geändert. Versuchen Sie es erneut; schlägt es wieder fehl, findet der Administrator den Grund im Protokoll des Panels.', // b68b7193
        'err.DATABASE_USER_MADE_WITH_DATABASE': 'Dieser Benutzer wurde mit der Datenbank erstellt und verschwindet nur mit ihr: Beim Löschen der Datenbank wird er entfernt. Es wurde nichts geändert.', // 3651e302
        'err.DATABASE_USER_USED_ELSEWHERE': 'Dieser Benutzer hat auch Zugriff auf eine andere Datenbank; deshalb wird er von hier aus nicht entfernt. Es wurde nichts geändert; entziehen Sie ihm zuerst im Bereich „Datenbanken“ der Domain diesen Zugriff.', // f01b2f1f
        'err.DATABASE_ACCOUNT_REFUSED': 'CelikPanel hat dieses Datenbankkonto nicht geändert. Es wurde nichts geändert. Darüber entscheidet der Administrator des Servers.', // 92786038
        'err.DATABASE_ACCOUNT_REFUSED.privileged': 'Der Datenbankbenutzer {user} hat Administratorrechte auf dem Datenbankserver; deshalb hat CelikPanel ihn nicht geändert. Es wurde nichts geändert. Über dieses Konto entscheidet der Administrator des Servers.', // 9b777f23
        'err.DATABASE_ACCOUNT_REFUSED.member': 'Der Datenbankbenutzer {user} ist Mitglied einer anderen PostgreSQL-Rolle, was kein von CelikPanel erstellter Datenbankbenutzer ist; deshalb hat CelikPanel ihn nicht geändert. Es wurde nichts geändert. Über dieses Konto entscheidet der Administrator des Servers.', // e1da4aeb
        'err.DATABASE_ACCOUNT_REFUSED.absent': 'Der Datenbankbenutzer {user} ist nicht auf dem Datenbankserver. Es wurde nichts geändert.', // 1ea2161a
        'err.DATABASE_ACCOUNT_REFUSED.unreadable': 'Welche Rechte der Datenbankbenutzer {user} auf dem Datenbankserver hat, konnte nicht gelesen werden; deshalb hat CelikPanel ihn nicht geändert. Es wurde nichts geändert. Der Administrator des Servers prüft, ob der Datenbankserver antwortet; danach kann der Schritt wiederholt werden.', // 9a3206f3
        'err.DATABASE_ACCOUNT_REFUSED.system_database': 'CelikPanel ändert nie die eigene Systemdatenbank des Datenbankservers. Es wurde nichts geändert.', // 92094fc7
        'err.DATABASE_ACCOUNT_REFUSED.unsupported_engine': 'Auf diesem Server läuft MySQL anstelle von MariaDB; CelikPanel verwaltet Datenbankkonten nur auf MariaDB und hat den Datenbankbenutzer {user} deshalb nicht geändert. Es wurde nichts geändert. Der Administrator des Servers nimmt die Änderung auf dem Server selbst vor.', // 2e81d15f
        'err.DATABASE_ACCOUNT_REFUSED.owns_objects': 'Dem Datenbankbenutzer {user} gehören Tabellen oder andere Objekte in dieser Datenbank; deshalb wurde er nicht entfernt. Es wurde nichts geändert. Der Administrator des Servers übergibt sie zuerst auf dem Server dem eigenen Benutzer der Datenbank (den Befehl nennt das Kapitel „Datenbanken“ des Benutzerhandbuchs) und entfernt den Benutzer dann hier erneut.', // c991ff23
        'dbt.fromSite': 'Für die Website auf diesem Server', // 75612451
        'dbt.fromComputer': 'Von Ihrem Computer aus', // ffce0d7d
        'dbt.tunnelIntro': 'Die Datenbank nimmt nur Verbindungen von diesem Server an; deshalb verbindet sich ein Desktop-Programm (pgAdmin, DBeaver, HeidiSQL) über einen SSH-Tunnel. Füllen Sie den SSH-Teil der Verbindung aus, danach den Datenbankteil:', // 51b6c136
        'dbt.sshHost': 'SSH-Server', // 7e873f33
        'dbt.sshPort': 'SSH-Port', // 9ffa7382
        'dbt.sshUser': 'SSH-Benutzer', // cc0d7b28
        'dbt.sshUserValue': 'root oder Ihr eigenes Administratorkonto (Ihr SSH-Schlüssel oder Ihr Passwort)', // 42595409
        'dbt.tunnelToolsMaria': 'DBeaver: die Registerkarte SSH der Verbindung. HeidiSQL: Netzwerktyp „MariaDB or MySQL (SSH tunnel)“. Datenbankbenutzer und Passwort sind die oben genannten.', // 8948fdb1
        'dbt.tunnelToolsPg': 'pgAdmin: die Registerkarte SSH Tunnel des Servers. DBeaver: die Registerkarte SSH der Verbindung. Datenbankbenutzer und Passwort sind die oben genannten.', // 0f96efd6
        'dbt.noRemoteUseTool': 'Eine Verbindung von Ihrem Computer aus ist noch nicht verfügbar: Die Datenbank nimmt nur Verbindungen von diesem Server an. Öffnen Sie {tool} im Panel (unten unter „Datenbankwerkzeuge“) und melden Sie sich mit dem oben genannten Benutzer und Passwort an.', // 9cebf6e0
        'dbt.noRemoteAskTool': 'Eine Verbindung von Ihrem Computer aus ist noch nicht verfügbar: Die Datenbank nimmt nur Verbindungen von diesem Server an. Im Browser wird sie mit CelikDBManager verwaltet, sobald Ihr Anbieter es eingeschaltet hat.', // b3ca8c34
        'dbt.noRemoteOpenTool': 'Eine Verbindung von Ihrem Computer aus ist noch nicht verfügbar: Die Datenbank nimmt nur Verbindungen von diesem Server an. Im Browser wird sie mit CelikDBManager verwaltet: Klicken Sie bei dieser Datenbank auf „Öffnen“.', // 12ddb3bd
        'dbt.noRemote': 'Eine Verbindung von Ihrem Computer aus ist noch nicht verfügbar: Die Datenbank nimmt nur Verbindungen von diesem Server an.', // 8978d866
        'dbt.importChooseFirst': 'Wählen Sie zuerst eine Datei aus.', // a4886486
        'dbu.fullName': 'Vollständiger Name:', // 9264a6ad
    },
    dbLimitsWords: {
        'pnow.database_limits_unapplied.title': 'Die Datenbanklimits haben {value} Datenbankbenutzer nicht erreicht: {domain}', // b6c712d3
        'pnow.database_limits_unapplied.title_record': 'Die Liste der Datenbankbenutzer, die die Datenbanklimits nicht erreicht haben, konnte nicht gelesen werden', // 15eee6ed
        'pnow.database_limits_unapplied.agent': 'Der Agent von CelikPanel hat nicht geantwortet; deshalb wurde nichts gesendet, und diese Benutzer behalten ihre bisherigen Limits. Der Administrator prüft den Agent (sudo systemctl status celikpanel-agent) und klickt dann auf „Erneut anwenden“; auch der stündliche Durchlauf versucht es erneut.', // e6f82764
        'pnow.database_limits_unapplied.prerequisite': 'Ihr Datenbankserver läuft nicht; deshalb wurde nichts geändert, und sie behalten ihre bisherigen Limits. Der Servereigentümer startet ihn auf dem Server (zum Beispiel sudo systemctl start postgresql oder mariadb) und klickt dann auf „Erneut anwenden“; auch der stündliche Durchlauf versucht es erneut.', // d29fe763
        'pnow.database_limits_unapplied.connection': 'Ihr Datenbankserver läuft, hat aber die Verbindung abgelehnt; deshalb wurde nichts geändert. Der Administrator prüft den Datenbankserver und klickt dann auf „Erneut anwenden“; auch der stündliche Durchlauf versucht es erneut.', // 1fa11725
        'pnow.database_limits_unapplied.refused': 'Der Agent von CelikPanel hat diese Benutzer nicht geändert, weil sie keine gewöhnlichen Datenbankbenutzer von Websites sind; es wurde nichts geändert. Über diese Konten entscheidet der Administrator des Servers; „Erneut anwenden“ versucht es noch einmal.', // 47315203
        'pnow.database_limits_unapplied.failed': 'Der Datenbankserver hat ein Limit für diese Benutzer abgelehnt; ein abgelehntes Limit wurde nicht geschrieben. Beseitigen Sie die Ursache und klicken Sie dann auf „Erneut anwenden“; auch der stündliche Durchlauf versucht es erneut.', // 22dabc3c
        'pnow.database_limits_unapplied.unknown': 'Ob für diese Benutzer die Limits des Tarifs gelten, ist nicht bekannt. Klicken Sie auf „Erneut anwenden“: Dabei wird zuerst jeder Benutzer gelesen und nur ein Limit neu geschrieben, das nicht dem Tarif entspricht; dieser Hinweis bleibt, bis die Werte zurückgelesen sind.', // 6b791af9
        'pnow.database_limits_unapplied.why': 'Warum: {reason}. Die Einzelheiten stehen im Journal des Panels.', // b1c8f35b
        'pnow.database_limits_unapplied.reason.agent_unreachable': 'der Agent hat nicht geantwortet', // f0762d4a
        'pnow.database_limits_unapplied.reason.server_not_running': 'der Datenbankserver läuft nicht', // ca06ef96
        'pnow.database_limits_unapplied.reason.connection_refused': 'der Datenbankserver hat die Verbindung abgelehnt (Anmeldung abgelehnt, zu viele Verbindungen, oder er startet noch)', // 810165f4
        'pnow.database_limits_unapplied.reason.refused_privileged': 'der Benutzer hat Administratorrechte auf dem Datenbankserver', // d08360ab
        'pnow.database_limits_unapplied.reason.refused_member': 'der Benutzer ist Mitglied einer anderen PostgreSQL-Rolle', // 0e05007f
        'pnow.database_limits_unapplied.reason.refused_not_recorded': 'der Benutzer gehört auf diesem Server nicht zu den Datenbankbenutzern von Websites, die CelikPanel verwaltet', // 70f3c73f
        'pnow.database_limits_unapplied.reason.refused_absent': 'der Benutzer ist nicht auf dem Datenbankserver', // 14eee73f
        'pnow.database_limits_unapplied.reason.engine_refused': 'der Datenbankserver hat eine Anweisung abgelehnt', // 2e81ec4c
        'pnow.database_limits_unapplied.reason.result_unknown': 'die Antwort ging verloren', // 9c5046c6
        'pnow.database_limits_unapplied.reason.not_known_yet': 'das Panel wurde neu gestartet, bevor es diese Benutzer erreicht hat', // ca837b7a
        'pnow.database_limits_unapplied.reason.server_record_unreadable': 'die Aufzeichnung des Datenbankservers konnte nicht gelesen werden', // 9b704f4b
        'pnow.database_limits_unapplied.reason.record_unreadable': 'die Liste des Panels mit diesen Benutzern konnte nicht gelesen werden; „Erneut anwenden“ erstellt sie aus allen Datenbankbenutzern neu', // 7bd77b73
        'pnow.database_limits_unapplied.action': 'Erneut anwenden', // 7cb21272
        'pnow.database_limits_unapplied.step': 'Die Datenbankbenutzer erhalten ihre Limits', // a63dfcc3
        'pnow.database_limits_unapplied.done': 'Die aufgeführten Datenbankbenutzer haben jetzt ihre Limits.', // 7a66bc13
        'pnow.database_limits_unapplied.still': '{n} Datenbankbenutzer {n|one=hat|other=haben} die vorgesehenen Limits noch immer nicht; der Hinweis sagt, warum.', // ec9affd6
        'pnow.database_limits_unapplied.notKnownYet': 'Das Panel führt den Vorgang „Erneut anwenden“, den dieses Fenster verfolgt hat, nicht mehr aus (es wurde neu gestartet); deshalb ist noch nicht bekannt, ob die Benutzer ihre Limits haben. Klicken Sie erneut auf „Erneut anwenden“.', // 5e139f8b
        'plans.dbLimits.title': 'Tarif wird gespeichert', // 3a08b04e
        'plans.dbLimits.step': 'Die Limits werden auf die Datenbankbenutzer angewendet…', // 2a1beddd
        'plans.dbLimits.confirmFirst': 'Es wurde noch nichts gespeichert: Bestätigen Sie zuerst, was die Änderung bewirkt.', // e519b9bb
        'plans.dbLimits.lost': 'Die Antwort ging verloren; deshalb ist nicht bekannt, ob der Tarif gespeichert wurde. Die Liste wird erneut gelesen, bevor wieder etwas gesendet wird.', // 39289abf
        'plans.dbLimits.saved': 'Der Tarif ist gespeichert, und alle Datenbankbenutzer haben ihre Datenbanklimits.', // d92541d8
        'plans.dbLimits.notApplied': 'Gespeichert. Die Datenbanklimits des Tarifs haben {n} Datenbankbenutzer nicht erreicht ({users}). „Aktuelle Probleme“ nennt sie, sagt, warum, und bietet „Erneut anwenden“ an.', // 81cdfeee
        'plans.dbLimits.notAppliedReseller': 'Gespeichert. Die Datenbanklimits des Tarifs haben {n} Datenbankbenutzer noch nicht erreicht ({users}). Darum kümmert sich der Administrator des Servers; Sie müssen nichts tun.', // 6816d7f1
        'plans.dbLimits.running': 'Gespeichert. {n} Datenbankbenutzer {n|one=erhält|other=erhalten} die Datenbanklimits des Tarifs gerade noch; „Aktuelle Probleme“ nennt alle, die sie nicht erreichen.', // fd264e26
        'plans.dbLimits.runningReseller': 'Gespeichert. {n} Datenbankbenutzer {n|one=erhält|other=erhalten} die Datenbanklimits des Tarifs gerade noch; um alle, die sie nicht erreichen, kümmert sich der Administrator des Servers. Sie müssen nichts tun.', // 2c626fa4
    },
    dbManager: {
        'dbm.title': 'CelikDBManager', // c0948860
        'dbm.hint': 'Sehen und ändern Sie die Tabellen dieser Datenbank in Ihrem Browser. Das Werkzeug öffnet sich als Benutzer der Datenbank; Sie geben kein Passwort ein.', // 5f8f2617
        'dbm.idle': 'CelikDBManager schließt sich nach 4 Stunden ohne Nutzung.', // 68fb388f
        'dbm.open': 'Öffnen', // ed077f3d
        'dbm.openLabel': '{name} in CelikDBManager öffnen', // f15849ef
        'dbm.opening': 'CelikDBManager wird geöffnet…', // 761794c8
        'dbm.signingIn': 'Anmeldung als {user}…', // 9041474b
        'dbm.signingInNoName': 'Anmeldung läuft…', // 8b9d3de8
        'dbm.blocked': 'Ihr Browser hat das Fenster nicht geöffnet. Klicken Sie auf die Schaltfläche, um CelikDBManager zu öffnen.', // 0d1209e4
        'dbm.policy': 'Ihr Browser hat verhindert, dass das Fenster CelikDBManager öffnet. Klicken Sie auf die Schaltfläche, um es zu öffnen.', // 10e9e59f
        'dbm.blockedButton': 'CelikDBManager öffnen', // ed675061
        'dbm.reload': 'Ihr Browser hat dieser Seite nicht erlaubt, CelikDBManager zu öffnen. Laden Sie die Seite neu und klicken Sie dann erneut auf „Öffnen“.', // 52cdb7a4
        'dbm.pageFailed': 'Das neue Fenster hat die Seite des Panels nicht angezeigt; deshalb wurde CelikDBManager nicht geöffnet. Klicken Sie erneut auf „Öffnen“.', // accec1fc
        'dbm.noAnswer': 'Das Panel hat nicht geantwortet; deshalb wurde CelikDBManager nicht geöffnet. Prüfen Sie die Verbindung und klicken Sie dann erneut auf „Öffnen“.', // 4f338b1c
        'dbm.badAnswer': 'Die Antwort des Panels hat nicht die eigene Adresse von CelikDBManager genannt; deshalb wurde nichts geöffnet. Klicken Sie erneut auf „Öffnen“; geschieht es wieder, sagen Sie es Ihrem Administrator.', // a808bfb7
        'dbm.tooMany': '„Öffnen“ wurde in kurzer Zeit zu oft angeklickt. Warten Sie eine Minute und klicken Sie dann erneut auf „Öffnen“.', // 5299a55d
        'dbm.hostInvalid': 'CelikDBManager öffnet sich nur, wenn das Panel unter seinem eigenen Namen geöffnet ist. Öffnen Sie das Panel unter seinem Namen und klicken Sie dann erneut auf „Öffnen“.', // c77a967a
        'dbm.refused': 'Das Panel hat CelikDBManager nicht geöffnet. Melden Sie sich erneut am Panel an und klicken Sie dann noch einmal auf „Öffnen“.', // b806c255
        'dbm.reading': 'Der Status von CelikDBManager wird gelesen…', // d0b092e7
        'dbm.unread': 'Der Status von CelikDBManager konnte nicht gelesen werden. Es wurde nichts geändert.', // 0adf5d3b
        'dbm.checkAgain': 'Erneut prüfen', // fb7099ad
        'dbm.waitOver': 'Es ist noch nicht bereit. Klicken Sie auf „Erneut prüfen“, um den Status noch einmal zu lesen.', // ae16ab1a
        'dbm.fix.setNewPassword': 'Neues Passwort festlegen', // 887a560b
        'dbm.fix.components': 'Komponenten öffnen', // 6e8e28b3
        'dbm.fix.engine': 'Seite von {engine} öffnen', // 9e349a90
        'dbm.offer.button': 'CelikDBManager einschalten', // 0c80e0b9
        'dbm.offer.waiting': 'Das Panel öffnet den Port von CelikDBManager. Sie müssen nichts tun; „Öffnen“ funktioniert, sobald es bereit ist.', // d2ecf662
        'dbm.offer.ready': 'CelikDBManager ist eingeschaltet. Sie können jetzt auf „Öffnen“ klicken.', // fd120d0d
        'dbm.offer.readyElsewhere': 'CelikDBManager ist eingeschaltet. Sie können neben jeder Datenbank auf „Öffnen“ klicken, in dieser Liste oder im Bereich „Datenbanken“ des Abonnements.', // cf88713b
        'dbm.entry.version': 'Version {version}', // a1874512
        'dbm.fw.letIn': 'Port 1925 zulassen', // a3ed0312
        'dbm.fw.letInFailed': 'Die Firewall von CelikPanel hat Port 1925 nicht zugelassen. Sonst wurde nichts geändert. Den Grund nennt die Seite „Firewall“.', // d425378f
        'dbm.fw.noAnswer': 'Das Panel hat nicht geantwortet; deshalb ist nicht bekannt, ob Port 1925 zugelassen wurde. Der Status wird jetzt erneut gelesen.', // 9f941e9d
        'dbm.fw.firewallPage': 'Zur Seite „Firewall“', // 906efe31
        'dbm.op.title': 'CelikDBManager wird eingeschaltet', // 33cd1e14
        'dbm.op.failedTitle': 'CelikDBManager konnte nicht eingeschaltet werden', // bc2ec47d
        'dbm.op.status': 'Das Panel schaltet CelikDBManager auf diesem Server ein…', // f4872e89
        'dbm.op.recovering': 'Es wird geprüft, ob die Anforderung zum Einschalten von CelikDBManager den Server erreicht hat…', // 9b2c5f2a
        'dbm.op.failedChecking': 'CelikDBManager wurde nicht eingeschaltet. Der Status auf dem Server wird geprüft.', // 55d64bf4
        'dbm.op.failed': 'CelikDBManager konnte auf dem Server nicht eingeschaltet werden.', // 5dc69ae5
        'dbm.op.hint': 'Das Einschalten läuft auf dem Server weiter, auch wenn Sie diese Seite schließen oder neu laden. Wenn Sie zurückkommen, findet diese Seite es wieder und zeigt, wie es vorangeht; sie startet es nie ein zweites Mal. Andere Änderungen im Panel warten, bis das Ergebnis bekannt ist.', // bdaa611c
        'dbm.op.failedHint': 'Der Fehler ist aufgezeichnet. Das Panel prüft, was sich geändert hat, bevor es eine weitere Änderung zulässt. Es versucht nicht von selbst, das Werkzeug erneut einzuschalten.', // 25cfc305
        'dbm.op.failedConnectionHint': 'CelikDBManager wurde nicht eingeschaltet, und der Status kann jetzt nicht geprüft werden. Prüfen Sie die Verbindung zum Panel; das Panel wiederholt die Prüfung, nicht das Einschalten.', // 1daa2953
        'dbm.op.uncertainHint': 'Der letzte Status ist noch nicht bestätigt. Das Panel prüft dieselbe Anforderung; klicken Sie nicht erneut auf „Einschalten“.', // 02677c4a
        'dbm.op.verifyingHint': 'Die Arbeit des Servers ist beendet. Das Panel liest den Status des Werkzeugs, bevor es eine weitere Änderung zulässt.', // a0a5b1d8
        'dbm.op.reloadHelp': 'Beim Neuladen wird derselbe Vorgang wiedergefunden; das Werkzeug wird dadurch nicht ein zweites Mal eingeschaltet.', // f44aa6d8
        'dbm.op.done': 'CelikDBManager ist eingeschaltet.', // 35288f44
        'dbm.op.dismiss': 'Diese Meldung schließen', // 7a8bead4
    },
    dbManagerPassword: {
        'dbmpw.offer': 'Aktuelles Passwort eingeben', // 3e2b5dfb
        'dbmpw.second': 'Sie kennen es nicht? Legen Sie ein neues Passwort fest. Websites und Programme, die das alte Passwort verwenden, können sich nicht mehr verbinden, bis Sie ihnen das neue geben.', // 9f6a2876
        'dbmpw.title': 'Aktuelles Passwort eingeben', // 3e2b5dfb
        'dbmpw.intro': 'Geben Sie das aktuelle Passwort des Datenbankbenutzers {user} ein. Das Panel prüft es bei der Datenbank und bewahrt es nur auf, wenn die Datenbank es annimmt. Auf dem Datenbankserver ändert sich nichts.', // 55d90c25
        'dbmpw.field': 'Aktuelles Passwort', // 72ed2bd7
        'dbmpw.check': 'Prüfen und aufbewahren', // f52a1296
        'dbmpw.cancel': 'Abbrechen', // 19766ed6
        'dbmpw.close': 'Schließen', // 7d9eb7ac
        'dbmpw.typeFirst': 'Geben Sie das Passwort ein, um es zu prüfen.', // fe7b41d4
        'dbmpw.stepCheck': 'Das Passwort wird bei der Datenbank geprüft', // 04aa9431
        'dbmpw.stepKeep': 'Das Passwort wird im Panel aufbewahrt', // 6b68ee61
        'dbmpw.kept': 'Die Datenbank hat das Passwort angenommen, und das Panel bewahrt es auf. „Öffnen“ funktioniert jetzt.', // 78a29f3a
        'dbmpw.unknown': 'Das Panel hat nicht geantwortet; deshalb ist nicht bekannt, ob das Passwort aufbewahrt wurde. Schließen Sie dieses Fenster; die Zeile der Datenbank zeigt, ob „Öffnen“ jetzt funktioniert.', // 7f17c537
        'dbmpw.refused': 'Das Panel hat diese Anforderung nicht angenommen; deshalb wurde nichts aufbewahrt. Schließen Sie dieses Fenster; die Zeile der Datenbank sagt, was zu tun ist.', // 87f8fce0
    },
    dbRemote: {
        'dbr.title': 'Verbindungen von außen', // a8f063eb
        'dbr.summary.off': 'aus', // b4dc66dd
        'dbr.summary.count': '{n} Adressen', // 1dad35f3
        'dbr.summary.one': '1 Adresse', // 7ea8eefb
        'dbr.intro': 'Verbinden Sie sich mit pgAdmin, DBeaver oder HeidiSQL von Ihrem eigenen Computer aus. Nur die Adressen, die Sie hier aufführen, können sich verbinden, und nur mit einer verschlüsselten Verbindung.', // c03cc59b
        'dbr.reading': 'Die Verbindungen von außen werden gelesen…', // 96837e44
        'dbr.unread': 'Die Verbindungen von außen konnten gerade nicht gelesen werden. Es wurde nichts geändert.', // afa8e902
        'dbr.unread.noAnswer': 'Der Server hat nicht geantwortet.', // e2f27d5c
        'dbr.unread.noAnswer.next': 'Niemand muss etwas tun: CelikPanel versucht es alle 30 Sekunden von selbst erneut. Sie können auch auf „Erneut versuchen“ klicken.', // 3ef4ad65
        'dbr.unread.notFound': 'Diese Datenbank wurde für Ihr Konto nicht gefunden.', // a96c4026
        'dbr.unread.notFound.next': 'Sie: Laden Sie die Seite neu. Ist die Datenbank weiterhin aufgeführt und dieser Hinweis bleibt, handelt Ihr Anbieter: Bitten Sie ihn zu prüfen, zu welchem Abonnement die Datenbank gehört.', // 9c210f43
        'dbr.unread.notFound.next.admin': 'Sie: Laden Sie die Seite neu. Bleibt dieser Hinweis, ist die Aufzeichnung der Datenbank unvollständig; das Protokoll des Panels nennt sie mit ihrer Nummer (sudo journalctl -u celikpanel-panel | grep "database-remote").', // 7a495bc0
        'dbr.unread.error': 'Der Server hat mit einem Fehler geantwortet: {reason}', // 8d06f640
        'dbr.unread.error.next': 'CelikPanel versucht es alle 30 Sekunden von selbst erneut. Bleibt dieser Hinweis, handelt Ihr Anbieter: Bitten Sie ihn, sich das anzusehen.', // bc2ea58c
        'dbr.unread.error.next.admin': 'CelikPanel versucht es alle 30 Sekunden von selbst erneut. Bleibt dieser Hinweis, handeln Sie: Das Protokoll des Panels nennt die Nummer dieser Datenbank und den fehlgeschlagenen Schritt (sudo journalctl -u celikpanel-panel | grep "database remote view").', // 9a68edb1
        'dbr.unread.earlier': 'Die Liste unten ist die zuletzt gelesene; sie ist möglicherweise nicht mehr aktuell.', // 242255f3
        'dbr.retry': 'Erneut versuchen', // d8b8392e
        'dbr.off.admin': 'Verbindungen von außen sind auf diesem Server ausgeschaltet. Sie schalten sie unter „Sicherheit“ › „Nach außen offen“ ein; danach kann jeder Kunde, dessen Tarif „Fernzugriff auf Datenbanken“ enthält, seine eigenen Adressen aufführen.', // 40759827
        'dbr.openSwitch': 'Einstellung unter „Sicherheit“ öffnen', // 54dae854
        'dbr.off.other': 'Verbindungen von außen sind auf diesem Server ausgeschaltet. Fragen Sie Ihren Anbieter, wenn Sie sie brauchen.', // b523e66b
        'dbr.notInPlan': 'Ihr Tarif enthält keine Verbindungen von außen. Bitten Sie {grantor}, „Fernzugriff auf Datenbanken“ in Ihren Tarif aufzunehmen.', // b1d85a21
        'dbr.remoteServer': 'Diese Datenbank ist auf einem anderen Server; CelikPanel öffnet nur die Datenbanken dieses Servers.', // 9c5e6338
        'dbr.subscriptionInactive': 'Dieses Abonnement ist nicht aktiv; deshalb kann jetzt keine Adresse aufgeführt werden.', // 6970475c
        'dbr.problem.RESTART_NEEDED.admin': '{engine} muss einmal neu starten, bevor Verbindungen von außen angenommen werden. Starten Sie es unter „Komponenten“ neu; die Websites sind einige Sekunden ohne Datenbank.', // 009025a8
        'dbr.problem.RESTART_NEEDED.other': 'Es wird darauf gewartet, dass Ihr Anbieter {engine} neu startet. Sie müssen nichts tun; danach funktioniert die Adresse.', // 3d0ce0c7
        'dbr.problem.OWNER_LISTEN.admin': 'Die Netzwerkadresse von {engine} wurde auf dem Server von Hand festgelegt ({detail}); deshalb lässt CelikPanel sie unberührt und führt keine Adresse auf. Entfernen Sie diese Einstellung, damit CelikPanel Verbindungen von außen verwalten kann.', // a8aede9d
        'dbr.problem.OWNER_LISTEN.other': 'Verbindungen von außen sind für diese Datenbank gerade nicht verfügbar. Ihr Anbieter kann sie für Sie einrichten.', // d2b4e10c
        'dbr.problem.OWNER_HBA.admin': 'PostgreSQL lässt Netzwerkverbindungen bereits über eine eigene Zeile zu: {detail}. Bis diese Zeile entfernt oder enger gefasst ist, öffnet CelikPanel nichts; so kann sich kein Kunde darüber unverschlüsselt verbinden.', // a10a5dc2
        'dbr.problem.OWNER_HBA.other': 'Verbindungen von außen sind für diese Datenbank gerade nicht verfügbar. Ihr Anbieter kann sie für Sie einrichten.', // d2b4e10c
        'dbr.problem.OWNER_FILE.admin': 'Eine Datei von CelikPanel wurde von Hand geändert ({detail}); CelikPanel lässt sie, wie sie ist. Stellen Sie ihren früheren Inhalt wieder her oder entfernen Sie sie, und klicken Sie dann auf „Erneut anwenden“.', // 980ba904
        'dbr.problem.NFT_MISSING.admin': 'Die Firewall (nftables) ist nicht installiert; deshalb kann der Datenbankport nicht auf die aufgeführten Adressen begrenzt werden. Installieren Sie zuerst die Firewall unter „Komponenten“.', // 8a1f028d
        'dbr.problem.FIREWALL_UNCHANGED.admin': 'Der Adressfilter des Datenbankports konnte nicht geschrieben werden: {detail}.', // 5a6452a5
        'dbr.problem.TLS_MISSING.admin': 'Verschlüsselte Verbindungen konnten nicht eingeschaltet werden: {detail}. Ohne sie kann sich niemand von außen verbinden.', // 070aa43c
        'dbr.problem.ALTER_SYSTEM_OFF.admin': 'PostgreSQL lehnt ALTER SYSTEM auf diesem Server ab (allow_alter_system = off); deshalb kann CelikPanel seine Netzwerkadresse nicht festlegen.', // 8d5e7c3e
        'dbr.problem.NO_SLOWDOWN.admin': 'Verbindungen warten, bis falsche Passwörter verlangsamt werden: {detail}.', // 0a267067
        'dbr.problem.NO_SLOWDOWN.other': 'Es wird darauf gewartet, dass Ihr Anbieter den Schutz gegen das Erraten von Passwörtern einschaltet. Sie müssen nichts tun; Ihre Adressen bleiben erhalten und funktionieren danach.', // fe076903
        'dbr.problem.ENGINE_DOWN.admin': '{engine} antwortet nicht: {detail}. Starten Sie es unter „Komponenten“; die Adressen gelten, sobald es läuft.', // 9e675f94
        'dbr.problem.ENGINE_DOWN.other': '{engine} antwortet gerade nicht. Ihrem Anbieter wird das Problem angezeigt.', // c654d054
        'dbr.problem.FAILED.admin': 'Ein Schritt wurde nicht abgeschlossen: {detail}.', // b0627e6b
        'dbr.problem.other': 'Etwas auf dem Server erfordert die Aufmerksamkeit Ihres Anbieters. Ihre Adressen bleiben erhalten.', // 01844671
        'dbr.components': 'Komponenten öffnen', // 6e8e28b3
        'dbr.applyAgain': 'Erneut anwenden', // 7cb21272
        'dbr.applyAgainTitle': 'Verbindungen von außen werden erneut angewendet', // 491c8dc3
        'dbr.address': 'Adresse', // 56ef8f20
        'dbr.user': 'Benutzer', // b512d97e
        'dbr.status.active': 'Erlaubt', // 1bb201d1
        'dbr.status.waiting': 'Wird angewendet', // beda38e4
        'dbr.status.refused': 'Nicht angewendet', // 3de0546b
        'dbr.status.not_offered': 'Auf diesem Server ausgeschaltet', // fe918dc3
        'dbr.status.not_in_plan': 'Nicht in Ihrem Tarif', // ef356d5a
        'dbr.status.no_access': 'Benutzer hat keinen Zugriff auf diese Datenbank', // 43eb11b7
        'dbr.status.other': 'Nicht angewendet', // 3de0546b
        'dbr.remove': '{address} entfernen', // bc3c530e
        'dbr.removeConfirm': 'Verbindungen zu {database} von {address} aus beenden? Von dort verbundene Programme verlieren die Verbindung.', // 979ff356
        'dbr.removeTitle': '{address} wird entfernt', // 6b96050a
        'dbr.removed': '{address} kann sich nicht mehr mit {database} verbinden.', // 701e1375
        'dbr.empty': 'Es ist keine Adresse aufgeführt: Niemand kann sich von außen verbinden.', // 7f6f4f30
        'dbr.addHeading': 'Adresse erlauben', // 76deba0c
        'dbr.addressPlaceholder': '203.0.113.7', // fec52565
        'dbr.addressHint': 'Die öffentliche IP-Adresse Ihres Computers oder Büros oder ein kleiner Bereich wie 203.0.113.0/24. Höchstens {n} Adressen pro Benutzer.', // f0437d9f
        'dbr.useMine': 'Meine aktuelle Adresse verwenden ({address})', // 59ae1951
        'dbr.add': 'Erlauben', // e213c161
        'dbr.addTitle': '{address} wird erlaubt', // a4059b46
        'dbr.added': '{address} kann sich jetzt mit {database} verbinden.', // 263c8375
        'dbr.addedWaiting': '{address} ist aufgeführt. Die Adresse funktioniert, sobald der Server bereit ist; der Hinweis oben sagt, was noch fehlt.', // cc197392
        'dbr.noUsers': 'Diese Datenbank hat noch keinen Benutzer; erstellen Sie zuerst einen.', // 651f0daa
        'dbr.addFailed': 'Die Adresse wurde nicht hinzugefügt.', // 042eadae
        'dbr.removeFailed': 'Die Adresse wurde nicht entfernt.', // cc7d57b7
        'dbr.turnOnFailed': 'Verbindungen von außen wurden nicht eingeschaltet.', // f64a09f0
        'dbr.settings': 'Einstellungen für Ihr Programm', // f9bb5828
        'dbr.host': 'Server', // 4a823118
        'dbr.port': 'Port', // 72e9a59f
        'dbr.database': 'Datenbank', // fa7fe671
        'dbr.userName': 'Benutzer', // b512d97e
        'dbr.password': 'Passwort', // e7cf3ef4
        'dbr.passwordValue': 'das Passwort dieses Datenbankbenutzers', // 9eddabb0
        'dbr.sslMode': 'SSL-Modus', // ae0ab8a5
        'dbr.sslRequire': 'require', // c4d0cf24
        'dbr.tool.pgadmin': 'pgAdmin: Register → Server; Connection: Server, Port, Datenbank, Benutzer; Parameters: SSL mode = require.', // 9808f8df
        'dbr.tool.dbeaver': 'DBeaver: New connection; Main: Server, Port, Datenbank, Benutzer; SSL: Use SSL, Modus require (keine Zertifikatsdateien nötig).', // 4d4b051b
        'dbr.tool.heidisql': 'HeidiSQL: Netzwerktyp MariaDB or MySQL (TCP/IP); Server, Benutzer, Port; Advanced: Use SSL angekreuzt, Zertifikatsfelder leer.', // aee37c3b
        'dbr.until': 'bis {until}', // e34e9ffc
        'dbr.noEnd': 'kein Enddatum', // 4cde242d
        'dbr.duration.1d': 'Für 1 Tag', // 1a0558fa
        'dbr.duration.7d': 'Für 7 Tage', // 8098d29f
        'dbr.duration.permanent': 'Kein Enddatum', // 6c43e839
        'dbr.durationLabel': 'Wie lange', // 8ddab050
        'dbr.durationHint': 'Nach Ablauf der gewählten Zeit wird die Adresse von selbst entfernt; Sie können sie vorher verlängern.', // 5d00396c
        'dbr.extend': 'Ende ändern…', // 1830d2c2
        'dbr.extendLabel': 'Neues Ende für {address}', // 58f9643d
        'dbr.extendTitle': 'Es wird geändert, wie lange {address} erlaubt ist', // a8a79704
        'dbr.extended': '{address} ist bis {until} erlaubt.', // 1cca161d
        'dbr.extendedPermanent': '{address} ist ohne Enddatum erlaubt.', // 86b99c13
        'dbr.extendFailed': 'Das Ende wurde nicht geändert.', // 74d4fae1
        'dbr.extendApply': 'Anwenden', // 31e392d1
        'dbr.extendDiscard': 'Verwerfen', // eb1a70e3
        'dbr.status.expired': 'Abgelaufen; wird entfernt', // 7ba613c3
        'dbr.closePending.admin': 'Dieser Server ist noch nicht vollständig gestartet; deshalb hat {engine} die letzte Änderung noch nicht übernommen. Die entfernten Adressen sind an der Firewall bereits gesperrt; ihr Datenbankzugriff wird entfernt, sobald der Server bereit ist. Dauert das an, führen Sie auf dem Server `systemctl is-system-running` und `systemctl list-jobs` aus, um zu sehen, was den Start aufhält.', // 78aec61e
        'dbr.closePending.other': 'Die entfernten Adressen sind bereits gesperrt. Der Rest wird von selbst abgeschlossen, sobald der Server bereit ist; Sie müssen nichts tun.', // 04ae2943
        'dbr.problem.NAME_RESOLVE.admin': 'Verbindungen warten: MariaDB löst den Hostnamen jedes Clients auf; deshalb wird ein falsches Passwort mit einem Namen protokolliert, und Fail2ban kann diese Adresse nicht sperren. Lassen Sie CelikPanel die Auflösung von Hostnamen ausschalten; das wirkt, sobald MariaDB neu startet.', // 255fd0ab
        'dbr.problem.NAME_RESOLVE.other': 'Es wird darauf gewartet, dass Ihr Anbieter den Schutz gegen das Erraten von Passwörtern fertig einrichtet. Sie müssen nichts tun; Ihre Adressen bleiben erhalten und funktionieren danach.', // 15b3e4f7
        'dbr.problem.OWNER_NAME_RESOLVE.admin': 'Verbindungen warten: {detail}. Entfernen Sie diese Einstellung (oder schalten Sie skip-name-resolve selbst ein) und starten Sie MariaDB neu.', // 4ad3d8d8
        'dbr.problem.OWNER_NAME_RESOLVE.other': 'Es wird darauf gewartet, dass Ihr Anbieter den Schutz gegen das Erraten von Passwörtern fertig einrichtet. Sie müssen nichts tun; Ihre Adressen bleiben erhalten.', // d473b635
        'dbr.problem.NAME_ACCOUNTS.admin': 'Verbindungen warten: Die Auflösung von Hostnamen kann noch nicht ausgeschaltet werden, weil diese MariaDB-Konten einen Hostnamen statt einer Adresse nennen und dann nicht mehr funktionieren würden: {detail}. Ändern Sie sie auf eine Adresse oder entfernen Sie sie, und klicken Sie dann auf „Erneut anwenden“.', // 140c9cbb
        'dbr.problem.NAME_ACCOUNTS.other': 'Es wird darauf gewartet, dass Ihr Anbieter den Schutz gegen das Erraten von Passwörtern fertig einrichtet. Sie müssen nichts tun; Ihre Adressen bleiben erhalten.', // d473b635
        'dbr.nameLookupOff': 'Auflösung von Hostnamen ausschalten', // 336bc837
        'dbr.nameLookupTitle': 'Die Auflösung von Hostnamen in MariaDB wird ausgeschaltet', // 5b043997
        'dbr.nameLookupConfirm': 'Auflösung von Hostnamen in MariaDB ausschalten? MariaDB erkennt dann jede Verbindung an ihrer Adresse. Programme auf diesem Server, die sich über „localhost“ verbinden, funktionieren weiter; ein Programm, das sich über 127.0.0.1 oder einen Hostnamen verbindet, braucht ein Konto für diese Adresse. Es wirkt, wenn Sie MariaDB unter „Komponenten“ neu starten, und wird rückgängig gemacht, wenn Verbindungen von außen für diesen Server ausgeschaltet werden.', // 6ba6045c
        'opstep.dbRemote.check': 'Die Adresse und Ihr Tarif werden geprüft', // c95a4df4
        'opstep.dbRemote.save': 'Die Adresse wird gespeichert', // 2f9abc8c
        'opstep.dbRemote.apply': 'Der Datenbankserver wird eingerichtet', // 88f97f10
        'opstep.dbRemote.firewall': 'Die Firewall wird aktualisiert', // e1490134
    },
    dbServer: {
        'dbsv.title': 'Nach außen offen', // 9b0691ad
        'dbsv.intro': 'Was sich aus dem Internet mit diesem Server verbinden kann, abgesehen von Websites und Mail.', // e03d34a8
        'dbsv.switch': 'Kunden dürfen sich von außen mit ihren Datenbanken verbinden', // 3e95f530
        'dbsv.switchHelp': 'Ein Kunde, dessen Tarif es erlaubt, führt die Adresse seines eigenen Computers auf; seine Datenbank ist dann nur von dieser Adresse aus und nur über eine verschlüsselte Verbindung erreichbar. Bevor eine Adresse aufgeführt ist, kann sich niemand verbinden.', // bfbe749d
        'dbsv.listed': 'Jetzt sind {n} Adressen aufgeführt.', // 1104e097
        'dbsv.listedOne': 'Jetzt ist 1 Adresse aufgeführt.', // c6a37752
        'dbsv.reading': 'Die Datenbankdienste werden gelesen…', // ec8770f3
        'dbsv.unread': 'Die Datenbankdienste dieses Servers konnten gerade nicht gelesen werden. Es wurde nichts geändert.', // 7e20da09
        'dbsv.retry': 'Erneut versuchen', // d8b8392e
        'dbsv.engines': 'Status nach Dienst', // 1ed7dc98
        'dbsv.noEngines': 'Auf diesem Server ist noch kein Datenbankdienst installiert.', // 9086d570
        'dbsv.ready': 'Bereit', // 5fa7aac5
        'dbsv.notReady': 'Nicht bereit', // 330010f4
        'dbsv.unknown': 'Derzeit nicht bekannt', // 2f19e7ba
        'dbsv.port': 'Port {port}', // 36b1e9c2
        'dbsv.encrypted': 'nur verschlüsselte Verbindungen', // c4212084
        'dbsv.inForce': '{n} aufgeführte {n|one=Adresse funktioniert|other=Adressen funktionieren} hier', // 68abe81d
        'dbsv.notReadyTitle': '{engine} ist nicht bereit, Verbindungen von außen anzunehmen', // 68d4e133
        'dbsv.unknownTitle': 'Der Status von {engine} konnte gerade nicht gelesen werden', // e9ee1fcd
        'dbsv.unknownWhy': 'Der Server hat die Frage zu diesem Dienst nicht beantwortet.', // ec3ec4c0
        'dbsv.unknownNext': 'Jetzt ist nichts zu tun: Diese Seite fragt innerhalb einer halben Minute von selbst erneut.', // 20c1e6ef
        'dbsv.note.f2bOn': 'Fail2ban sperrt Adressen, die immer wieder Passwörter erraten wollen.', // 5d1d4724
        'dbsv.note.pgF2bLater': 'Fail2ban wird für PostgreSQL mit der ersten Adresse als zusätzlicher Schutz eingerichtet.', // 2e3352c5
        'dbsv.note.pgFail2ban': 'Der zusätzliche Schutz mit Fail2ban wird für PostgreSQL nicht verwendet; falsche Passwörter werden trotzdem verlangsamt.', // fe4203f9
        'dbsv.note.pgFail2banMissing': 'Ist Fail2ban installiert, werden Adressen, die immer wieder Passwörter erraten wollen, zusätzlich gesperrt.', // 685ac38a
        'dbsv.note.nameLookupOff': 'MariaDB protokolliert Adressen (die Auflösung von Hostnamen ist ausgeschaltet).', // 4c7353f1
        'dbsv.note.nameLookupPending': 'Die Auflösung von Hostnamen wird ausgeschaltet, wenn MariaDB neu startet.', // a6b4bc7a
        'dbsv.nameLookupAgreed': 'Sie haben zugestimmt, dass CelikPanel die Auflösung von Hostnamen in MariaDB ausschaltet, solange Verbindungen von außen eingeschaltet sind.', // 18baab0c
        'dbsv.nameLookupWithdraw': 'Widerrufen', // 164546a9
        'dbsv.nameLookupWithdrawTitle': 'Die Zustimmung zur Auflösung von Hostnamen wird widerrufen', // a6d4b4ff
        'dbsv.firewall.title': 'Die Regeln der Panel-Firewall sind nicht auf dem Server', // 738c0eac
        'dbsv.firewall.why': 'Ihre Tabelle wurde auf dem Server entfernt, und CelikPanel hat sie nicht zurückgelegt.', // 2008a848
        'dbsv.firewall.next': 'Schalten Sie die Firewall oben auf dieser Seite wieder ein. „Details“ sagt, warum sie nicht zurückgelegt wurde.', // a1cdb76c
        'dbsv.firewall.go': 'Zur Firewall', // a147c5b6
        'dbsv.timer.title': 'Dieser Server kann nach einem Neustart halb gestartet hängen bleiben', // 2a4be35d
        'dbsv.timer.why': 'Der Timer für den Adressfilter der Datenbankports ({file}) wurde auf dem Server außerhalb von CelikPanel geändert und behält die Standardreihenfolge von systemd: Er startet nach dem frühen Systemstart, sein Dienst dagegen vor dem Netzwerk. Auf Cloud-Servern ist das eine Schleife in der Reihenfolge: Beim nächsten Neustart verwirft systemd einen Startauftrag, und der Server kann im Zustand „startend“ bleiben (die Aktualisierung des Panels kann dann nicht laufen), oder die Datenbankports sind in den ersten 30 Sekunden ohne ihren Adressfilter.', // f78befef
        'dbsv.timer.next': 'Fügen Sie auf dem Server unter [Unit] in dieser Datei diese drei Zeilen hinzu: DefaultDependencies=no, Conflicts=shutdown.target und Before=shutdown.target, damit sie die Standardabhängigkeiten ausschaltet, und achten Sie darauf, dass sie keine Zeile After= enthält (auch nicht in ihren Ergänzungsdateien); führen Sie dann sudo systemctl daemon-reload aus.', // 864a668b
        'dbsv.timer.then': 'CelikPanel lässt Ihre Datei, wie sie ist. Dieser Hinweis verschwindet innerhalb einer Minute nach der Änderung von selbst; der nächste Neustart wird dann normal abgeschlossen.', // 6775f57f
        'dbsv.timer.uncorrected.title': 'Dieser Server kann nach einem Neustart halb gestartet hängen bleiben', // 2a4be35d
        'dbsv.timer.uncorrected.why': 'CelikPanel konnte seine eigene Datei des Timers für den Adressfilter der Datenbankports ({file}) nicht von selbst korrigieren: Der korrigierte Text konnte nicht geschrieben werden, oder der frühere Text steht eine Stunde, nachdem der Agent ihn gefunden hat, noch immer da. Dieser Timer startet nach dem frühen Systemstart, sein Dienst dagegen vor dem Netzwerk; auf Cloud-Servern ist das eine Schleife in der Reihenfolge, die den Server nach dem nächsten Neustart im Zustand „startend“ halten kann (die Aktualisierung des Panels kann dann nicht laufen).', // 9f07a2fb
        'dbsv.timer.uncorrected.next': 'Lesen Sie den Grund auf dem Server im Journal des Agents (sudo journalctl -u celikpanel-agent | grep \'database remote access\'), zum Beispiel voller Speicherplatz, und beseitigen Sie diese Ursache. Oder fügen Sie unter [Unit] in dieser Datei diese drei Zeilen hinzu: DefaultDependencies=no, Conflicts=shutdown.target und Before=shutdown.target; führen Sie dann sudo systemctl daemon-reload aus.', // 15d65f4d
        'dbsv.timer.uncorrected.then': 'CelikPanel versucht es alle zehn Minuten von selbst erneut. Dieser Hinweis verschwindet innerhalb einer Minute, nachdem die Datei stimmt.', // 993fc447
        'dbsv.timer.unreadable.title': 'Der Timer des Filters kann nicht gelesen werden', // 173eb16d
        'dbsv.timer.unreadable.why': 'Der Agent konnte die Timer-Datei für den Adressfilter der Datenbankports oder eine ihrer Ergänzungsdateien ({file}) nicht lesen; deshalb ist nicht bekannt, ob sie beim Systemstart eine Schleife in der Reihenfolge schließt: Auf Cloud-Servern könnte der Server nach dem nächsten Neustart im Zustand „startend“ bleiben (die Aktualisierung des Panels kann dann nicht laufen).', // 7554c031
        'dbsv.timer.unreadable.next': 'Lesen Sie auf dem Server im Journal des Agents, um welche Datei es geht und warum (sudo journalctl -u celikpanel-agent | grep \'database remote access\'), und machen Sie diese Datei wieder lesbar.', // 4a8c12c3
        'dbsv.timer.unreadable.then': 'Der Agent liest sie jede Minute von selbst erneut. Dieser Hinweis verschwindet innerhalb einer Minute, nachdem die Datei lesbar ist.', // 7a311080
        'dbsv.onTitle': 'Verbindungen von außen einschalten?', // 09801085
        'dbsv.onMessage': 'Es öffnet sich noch nichts: Eine Datenbank ist erst erreichbar, nachdem für sie eine Adresse aufgeführt wurde, und nur von dieser Adresse aus.', // 4a7bf708
        'dbsv.onKept': 'Jede Datenbank bleibt geschlossen, bis ihr Kunde eine Adresse aufführt.', // 256b2544
        'dbsv.offTitle': 'Verbindungen von außen ausschalten?', // a123338e
        'dbsv.offMessage': 'Die Datenbankdienste lauschen ab ihrem nächsten Neustart nicht mehr nach außen; bis dahin bleiben ihre Ports geschlossen.', // 3a47da2f
        'dbsv.offLost': 'Alle Adressen, die Kunden aufgeführt haben, funktionieren ab jetzt nicht mehr ({n} Adressen).', // 21e0fb53
        'dbsv.offLostOne': 'Die 1 Adresse, die ein Kunde aufgeführt hat, funktioniert ab jetzt nicht mehr.', // 0ebb93b6
        'dbsv.offLostNone': 'Kunden können keine Adressen mehr aufführen.', // fa51e18a
        'dbsv.offLostPrograms': 'Programme, die von diesen Adressen aus verbunden sind, verlieren ihre Verbindung.', // 42e7bc4d
        'dbsv.offKept': 'Die Adressen bleiben erhalten; sie funktionieren wieder, wenn Sie dies erneut einschalten.', // baef2c2e
        'dbsv.offKeptSites': 'Websites und Programme auf diesem Server erreichen ihre Datenbanken weiterhin.', // 784ecb32
        'dbsv.save': 'Speichern', // 1509f561
        'dbsv.progressOn': 'Verbindungen von außen werden eingeschaltet', // b4d472a1
        'dbsv.progressOff': 'Verbindungen von außen werden ausgeschaltet', // 6f6de4e1
        'dbsv.saved': 'Gespeichert.', // fca046cc
        'dbsv.unchanged': 'Es wurde nichts geändert: Es war bereits so.', // eaf8d2de
        'dbsv.unconfirmed': 'Die Einstellung wurde gespeichert, aber der Server hat die Änderung noch nicht bestätigt. CelikPanel versucht es innerhalb weniger Minuten erneut; diese Seite zeigt das Ergebnis von selbst.', // 552df438
        'dbsv.starting': 'Das Panel startet noch; deshalb wurde nichts geändert. Klicken Sie in einigen Sekunden erneut auf „Speichern“.', // 8c8b9bc5
        'dbsv.act.components': 'Komponenten öffnen', // 6e8e28b3
        'dbsv.act.apply': 'Erneut anwenden', // 7cb21272
        'dbsv.act.applyTitle': 'Verbindungen von außen werden erneut angewendet', // 491c8dc3
        'dbsv.nameLookup.off': 'Auflösung von Hostnamen ausschalten', // 336bc837
        'dbsv.nameLookup.title': 'Die Auflösung von Hostnamen in MariaDB wird ausgeschaltet', // 5b043997
        'dbsv.nameLookup.confirm': 'Auflösung von Hostnamen in MariaDB ausschalten? MariaDB erkennt dann jede Verbindung an ihrer Adresse. Programme auf diesem Server, die sich über „localhost“ verbinden, funktionieren weiter; ein Programm, das sich über 127.0.0.1 oder einen Hostnamen verbindet, braucht ein Konto für diese Adresse. Es wirkt, wenn Sie MariaDB unter „Komponenten“ neu starten, und wird rückgängig gemacht, wenn Verbindungen von außen für diesen Server ausgeschaltet werden.', // 6ba6045c
        'opstep.dbRemoteServer.save': 'Die Einstellung wird gespeichert', // 0f8b6ab8
        'opstep.dbRemoteServer.apply': 'Die Datenbankdienste werden eingerichtet', // 5e931a79
        'opstep.dbRemoteServer.firewall': 'Die Firewall wird aktualisiert', // e1490134
        'dbsv.problem.NFT_MISSING.why': 'Die Firewall (nftables) ist nicht installiert; deshalb kann der Datenbankport nicht auf die aufgeführten Adressen begrenzt werden.', // 2e16c3b0
        'dbsv.problem.NFT_MISSING.next': 'Installieren Sie die Firewall unter „Komponenten“. Diese Zeile aktualisiert sich von selbst, sobald sie installiert ist.', // 33a71853
        'dbsv.problem.ENGINE_DOWN.why': '{engine} antwortet nicht.', // c4ab5c0c
        'dbsv.problem.ENGINE_DOWN.next': 'Starten Sie {engine} unter „Komponenten“. Die Adressen gelten, sobald es läuft.', // 120565b2
        'dbsv.problem.OWNER_LISTEN.why': 'Die Netzwerkadresse von {engine} wurde auf dem Server von Hand festgelegt; deshalb lässt CelikPanel sie unberührt und führt keine Adresse auf.', // f5b85050
        'dbsv.problem.OWNER_LISTEN.next': 'Entfernen Sie diese Einstellung aus der Konfiguration von {engine}, starten Sie {engine} neu und klicken Sie dann auf „Erneut anwenden“. „Details“ nennt die Einstellung.', // bd4ce51d
        'dbsv.problem.OWNER_HBA.why': 'PostgreSQL lässt Netzwerkverbindungen bereits über eine eigene Zeile zu; deshalb öffnet CelikPanel nichts, bis diese Zeile weg ist.', // 205b93cb
        'dbsv.problem.OWNER_HBA.next': 'Entfernen Sie diese Zeile aus pg_hba.conf oder begrenzen Sie sie auf 127.0.0.1/32, und klicken Sie dann auf „Erneut anwenden“. „Details“ zeigt die Zeile.', // c24e94fa
        'dbsv.problem.OWNER_FILE.why': 'Eine Datei von CelikPanel wurde von Hand geändert; deshalb lässt CelikPanel sie, wie sie ist.', // 5ffa2fcb
        'dbsv.problem.OWNER_FILE.next': 'Stellen Sie den früheren Inhalt der Datei wieder her oder entfernen Sie sie, und klicken Sie dann auf „Erneut anwenden“. „Details“ nennt die Datei.', // 70f600eb
        'dbsv.problem.RESTART_NEEDED.why': '{engine} übernimmt die Änderung erst bei einem Neustart.', // 316a0c6f
        'dbsv.problem.RESTART_NEEDED.next': 'Starten Sie {engine} unter „Komponenten“ neu. Die Websites sind einige Sekunden ohne Datenbank.', // 49829a9b
        'dbsv.problem.TLS_MISSING.why': 'Verschlüsselte Verbindungen konnten nicht eingeschaltet werden, und ohne sie kann sich niemand von außen verbinden.', // 428095bc
        'dbsv.problem.TLS_MISSING.next': 'Beheben Sie die in „Details“ gezeigte Ursache und klicken Sie dann auf „Erneut anwenden“.', // fe9da281
        'dbsv.problem.ALTER_SYSTEM_OFF.why': 'PostgreSQL lehnt auf diesem Server Einstellungsänderungen von CelikPanel ab (allow_alter_system ist ausgeschaltet); deshalb kann seine Netzwerkadresse nicht festgelegt werden.', // d09189e9
        'dbsv.problem.ALTER_SYSTEM_OFF.next': 'Setzen Sie in postgresql.conf allow_alter_system = on und starten Sie PostgreSQL unter „Komponenten“ neu.', // 46f2750d
        'dbsv.problem.PASSWORD_MD5.why': 'Das Passwort eines Datenbankbenutzers ist in einer alten Form gespeichert, die über das Netzwerk nicht verwendet werden kann.', // f94ba0b8
        'dbsv.problem.PASSWORD_MD5.next': 'Geben Sie diesem Benutzer auf der Seite „Datenbanken“ ein neues Passwort und klicken Sie dann auf „Erneut anwenden“.', // f2c4ac61
        'dbsv.problem.PRIVILEGED_USER.why': 'Ein Datenbankbenutzer hat Rechte über den gesamten Dienst, und ein solcher Benutzer wird nie nach außen geöffnet.', // dad59c3b
        'dbsv.problem.PRIVILEGED_USER.next': 'Verwenden Sie für Verbindungen von außen einen gewöhnlichen Benutzer dieser Datenbank.', // a2173a00
        'dbsv.problem.NO_ACCESS.why': 'Ein Datenbankbenutzer hat keinen Zugriff auf die Datenbank, für die seine Adresse aufgeführt wurde.', // 482fbb14
        'dbsv.problem.NO_ACCESS.next': 'Geben Sie dem Benutzer im Bereich „Datenbanken“ der Domain Zugriff auf diese Datenbank und klicken Sie dann auf „Erneut anwenden“.', // 9a5cc2c3
        'dbsv.problem.USER_MISSING.why': 'Einen Datenbankbenutzer gibt es auf {engine} nicht mehr.', // 63259caa
        'dbsv.problem.USER_MISSING.next': 'Entfernen Sie diese Adresse oder erstellen Sie den Benutzer neu, und klicken Sie dann auf „Erneut anwenden“.', // fa7cce17
        'dbsv.problem.ACCOUNT_CONFLICT.why': 'Ein Konto mit demselben Namen und derselben Adresse gibt es auf {engine} bereits; es wurde nicht von CelikPanel erstellt.', // 12e49641
        'dbsv.problem.ACCOUNT_CONFLICT.next': 'Entfernen Sie dieses Konto auf {engine} oder benennen Sie es um, und klicken Sie dann auf „Erneut anwenden“. „Details“ nennt es.', // cd20c140
        'dbsv.problem.NO_SLOWDOWN.why': 'Falsche Passwörter werden für {engine} noch nicht verlangsamt oder gesperrt; ohne das ist eine nach außen geöffnete Datenbank dem Erraten von Passwörtern ausgesetzt.', // 6d471640
        'dbsv.problem.NO_SLOWDOWN.next': 'Vervollständigen Sie die in „Details“ genannte Einstellung. Diese Zeile aktualisiert sich von selbst, sobald das erledigt ist.', // 22ec1949
        'dbsv.problem.NO_SLOWDOWN.f2bMissing.why': 'Der Schutz, der Adressen mit immer neuen falschen Passwörtern sperrt (Fail2ban), ist auf diesem Server nicht installiert.', // 5a16cbba
        'dbsv.problem.NO_SLOWDOWN.f2bMissing.next': 'Installieren Sie Fail2ban unter „Komponenten“. Sobald es installiert ist, wechselt diese Zeile von selbst zu „Bereit“.', // fefb20c0
        'dbsv.problem.NO_SLOWDOWN.f2bStopped.why': 'Fail2ban ist installiert, läuft aber nicht; deshalb werden Adressen, die immer wieder Passwörter erraten wollen, nicht gesperrt.', // 965d8bec
        'dbsv.problem.NO_SLOWDOWN.f2bStopped.next': 'Starten Sie Fail2ban unter „Komponenten“. Diese Zeile aktualisiert sich von selbst, sobald es läuft.', // 65d472b4
        'dbsv.problem.FAILED.why': 'Ein Schritt wurde nicht abgeschlossen.', // cdfb68d7
        'dbsv.problem.FAILED.next': 'Beheben Sie die in „Details“ gezeigte Ursache und klicken Sie dann auf „Erneut anwenden“.', // fe9da281
        'dbsv.problem.RECORD_UNREADABLE.why': 'Die eigene Aufzeichnung von CelikPanel über diese Verbindungen auf dem Server konnte nicht gelesen werden.', // 1e7cfd09
        'dbsv.problem.RECORD_UNREADABLE.next': 'Klicken Sie auf „Erneut anwenden“; CelikPanel schreibt die Aufzeichnung neu.', // 315e0893
        'dbsv.problem.FIREWALL_UNCHANGED.why': 'Der Adressfilter des Datenbankports konnte nicht geschrieben werden.', // 19b80c7f
        'dbsv.problem.FIREWALL_UNCHANGED.next': 'Beheben Sie die in „Details“ gezeigte Ursache und klicken Sie dann auf „Erneut anwenden“.', // fe9da281
        'dbsv.problem.NAME_RESOLVE.why': 'MariaDB löst den Hostnamen jedes Clients auf; deshalb wird ein falsches Passwort mit einem Namen protokolliert, und Fail2ban kann diese Adresse nicht sperren.', // f9e946d7
        'dbsv.problem.NAME_RESOLVE.next': 'Lassen Sie CelikPanel die Auflösung von Hostnamen ausschalten. Das wirkt, sobald MariaDB neu startet.', // febfb6ca
        'dbsv.problem.OWNER_NAME_RESOLVE.why': 'Eine Ihrer MariaDB-Einstellungen schaltet die Auflösung von Hostnamen ein, und CelikPanel ändert Ihre Einstellung nicht.', // 413c57a1
        'dbsv.problem.OWNER_NAME_RESOLVE.next': 'Entfernen Sie diese Einstellung (oder schalten Sie skip-name-resolve selbst ein) und starten Sie MariaDB unter „Komponenten“ neu. „Details“ nennt die Datei.', // e27a1137
        'dbsv.problem.NAME_ACCOUNTS.why': 'Einige MariaDB-Konten nennen einen Hostnamen statt einer Adresse und würden nicht mehr funktionieren, sobald die Auflösung von Hostnamen ausgeschaltet ist.', // bffc3f7a
        'dbsv.problem.NAME_ACCOUNTS.next': 'Ändern Sie diese Konten auf eine Adresse oder entfernen Sie sie, und klicken Sie dann auf „Erneut anwenden“. „Details“ führt sie auf.', // d699147f
        'dbsv.problem.PG_FAIL2BAN.why': 'Der zusätzliche Schutz mit Fail2ban kann hier für PostgreSQL nicht laufen; falsche Passwörter werden trotzdem verlangsamt.', // f318f9b3
        'dbsv.problem.PG_FAIL2BAN.next': 'Sie müssen nichts tun. Wenn Sie ihn verwenden wollen, beheben Sie die in „Details“ gezeigte Ursache.', // 488b61ce
        'dbsv.problem.other.why': '{engine} meldet etwas, das CelikPanel noch nicht kennt.', // 8faf8747
        'dbsv.problem.other.next': 'Lesen Sie „Details“. Diese Zeile aktualisiert sich von selbst, sobald es behoben ist.', // be0524bd
        'dbacc.title': 'Das Konto, mit dem CelikPanel sich mit diesem Dienst verbindet', // 40afb4c1
        'dbacc.intro': 'CelikPanel verwendet dieses Konto, um Datenbanken hinzuzufügen und zu löschen. Wird es entfernt, kann im Panel keine Datenbank hinzugefügt werden; vorhandene Datenbanken und Websites funktionieren weiter.', // 50793a60
        'dbacc.recorded': 'das Anzeigen seines Passworts wird im Prüfprotokoll vermerkt', // 4d0a9bfb
        'dbacc.port': 'Port {port}', // 36b1e9c2
        'dbacc.unread': 'Das Konto von CelikPanel bei diesem Dienst konnte gerade nicht gelesen werden. Es wurde nichts geändert.', // 1e356948
        'dbacc.retry': 'Erneut versuchen', // d8b8392e
        'dbacc.show': 'Passwort anzeigen', // 6aeaa6a5
        'dbacc.rotate': 'Neues Passwort…', // 9eed568f
        'dbacc.remove': 'Konto entfernen…', // f6c7b21a
        'dbacc.busy': 'Warten Sie, bis das Konto erneut gelesen wurde.', // d24ec8a1
        'dbacc.rotateTitle': 'Dem Konto von CelikPanel ein neues Passwort geben?', // cb609850
        'dbacc.rotateMessage': 'CelikPanel bewahrt das neue Passwort auf und verwendet es selbst; das alte funktioniert sofort nicht mehr. Haben Sie es in einem anderen Programm verwendet, ändern Sie es auch dort.', // b17743c2
        'dbacc.rotateMessageOther': 'Dieser Eintrag verwendet dann das eigene Konto von CelikPanel, dessen neues Passwort CelikPanel aufbewahrt; das Passwort von {account} auf dem Datenbankserver wird nicht geändert.', // 73b643c0
        'dbacc.rotateConfirm': 'Neues Passwort vergeben', // 9230aef6
        'dbacc.rotateProgress': 'Das Konto von CelikPanel erhält ein neues Passwort', // 5524b18f
        'dbacc.rotated': 'Das Konto hat ein neues Passwort.', // 124f4969
        'dbacc.removeTitle': 'Das Konto von CelikPanel von {engine} entfernen?', // 81e58f83
        'dbacc.removeLostAdd': 'Datenbanken im Panel hinzufügen und löschen', // 044da76b
        'dbacc.removeLostUsers': 'Datenbankbenutzer im Panel hinzufügen, löschen und ihre Passwörter ändern', // 0a6636dd
        'dbacc.removeKeptData': 'Vorhandene Datenbanken und ihre Daten', // 237ebfed
        'dbacc.removeKeptSites': 'Websites verwenden ihre Datenbanken weiter', // 3471371e
        'dbacc.removeKeptOwn': 'Ihr eigener Zugriff auf den Server', // 7393bb99
        'dbacc.removeConfirm': 'Konto entfernen', // c14af7dc
        'dbacc.removeProgress': 'Das Konto von CelikPanel wird entfernt', // 92124a25
        'dbacc.removed': 'Das Konto von CelikPanel wurde von {engine} entfernt.', // 8c41a4f9
        'dbacc.missingTitle': 'CelikPanel hat kein Konto auf {engine}', // 5c403c38
        'dbacc.missingWhy': 'Bis es eines hat, schlägt das Hinzufügen von Datenbanken und Benutzern im Panel fehl.', // f041ad6c
        'dbacc.missingNext': 'Klicken Sie auf „Konto von CelikPanel einrichten“. CelikPanel richtet für sich selbst ein Konto ein und lässt Ihr root-Passwort unberührt.', // 6ba5cfb3
        'dbacc.open': 'Konto von CelikPanel einrichten', // 5610c3cb
        'dbacc.opening': 'Das Konto wird eingerichtet…', // ae1d0557
        'dbacc.opened': 'CelikPanel hat jetzt ein eigenes Konto auf {engine}.', // 443f0eb1
        'dbacc.passwordTitle': 'Passwort von CelikPanel für {engine}', // 86ac5e8e
        'dbacc.passwordRecorded': 'Das Anzeigen dieses Passworts wird im Prüfprotokoll vermerkt, ebenso wie eine Änderung. Nach dem Schließen dieses Fensters wird es auf dieser Seite nicht aufbewahrt.', // b1e03254
        'dbacc.copy': 'Kopieren', // e21f935f
        'dbacc.copied': 'Kopiert', // 8d525e5f
        'dbgf.title': 'Datenbankrechte nach genauem Namen', // 4517e26c
        'dbgf.intro': 'MariaDB liest ein Recht auf eine Datenbank, deren Name „_“ enthält, als Muster; deshalb konnte ein Konto auch andere Datenbanken mit ähnlichem Namen verwenden. CelikPanel schreibt jetzt jedes Recht mit dem genauen Namen der Datenbank und schreibt die früher vergebenen um.', // 81d66348
        'dbgf.counts': '{narrowed} auf die eigene Datenbank begrenzt · {left} unverändert gelassen · {waiting} wartend', // 9cb04da7
        'dbgf.engine.local': 'MariaDB dieses Servers', // c4a734b5
        'dbgf.engine.registered': '{name} (eingetragener Datenbankserver)', // 6d24d81e
        'dbgf.unverifiable': 'Auf diesem Server vergebene Rechte kann CelikPanel nicht bestätigen (seit {time}): Das Konto, mit dem es sich verbindet, darf die Tabelle mysql.db nicht lesen; deshalb wird ein Recht nach dem Vergeben nicht zurückgelesen. Rechte werden weiterhin mit dem genauen Namen der Datenbank vergeben. Eine neue Datenbank, deren Name so nicht passen würde, wird abgelehnt, bevor etwas geschrieben wird; ein Benutzer, der einer vorhandenen Datenbank mit einem solchen Namen zugewiesen wird, erhält die Musterform, die ihre Rechte schon immer hatten, und dieses Recht ist unten aufgeführt. Damit jedes Recht geprüft wird, geben Sie diesem Konto das Recht, mysql.db zu lesen (GRANT SELECT ON mysql.db TO Konto); sonst ist nichts nötig.', // 7f567e6a
        'dbgf.checked': 'Zuletzt geprüft {time}.', // 4e22d78f
        'dbgf.unread': 'Was getan wurde, konnte nicht gelesen werden.', // 2f64bb4a
        'dbgf.retry': 'Erneut versuchen', // d8b8392e
        'dbgf.state.done': 'Jedes Recht, das CelikPanel hier vergeben hat, nennt seine eigene Datenbank.', // 30afd659
        'dbgf.state.running': 'Rechte werden auf die genauen Namen ihrer Datenbanken umgeschrieben.', // 1dc1c05d
        'dbgf.state.running.then': 'Jedes Recht erhält zuerst seine genaue Form und verliert erst danach die alte; so verliert keine Website den Zugriff.', // 36c12355
        'dbgf.state.starting': 'Nach dem Start des Panels wird einige Minuten gewartet.', // 5dac4482
        'dbgf.state.starting.why': 'CelikPanel wartet nach seinem Start, damit eine Aktualisierung zuerst ihre Prüfungen abschließen kann.', // f02ea8c5
        'dbgf.state.update_verifying': 'Es wird auf die Bestätigung der Panel-Aktualisierung gewartet.', // f37f059d
        'dbgf.state.update_verifying.why': 'Die Aktualisierung von CelikPanel schließt noch ihre Prüfungen ab oder wird zurückgesetzt.', // 29c2f25e
        'dbgf.state.update_unknown': 'Wartet: Die Aufzeichnung der letzten Panel-Aktualisierung konnte nicht gelesen werden.', // 58de4413
        'dbgf.state.update_unknown.why': 'CelikPanel liest diese Aufzeichnung, bevor es Datenbankrechte ändert, und konnte sie jetzt nicht lesen.', // 560740ea
        'dbgf.state.update_unknown.next': 'Bleibt es so, öffnen Sie „Einstellungen“ › „Aktualisierungen“ und sehen Sie sich die letzte Aktualisierung an.', // 4d8c3b35
        'dbgf.state.server_busy': 'Es wird gewartet, bis der Server frei ist.', // 3e292873
        'dbgf.state.server_busy.why': 'Auf diesem Server läuft eine andere Änderung: ein Vorgang des Panels, eine Paketaktualisierung oder der Agent.', // ac66991e
        'dbgf.state.agent_version': 'Es wird auf den Abschluss der Panel-Aktualisierung gewartet.', // 6e2b36f7
        'dbgf.state.agent_version.why': 'Das Panel und sein Agent haben noch nicht dieselbe Version.', // e3245cd1
        'dbgf.state.records_unread': 'In diesem Durchlauf nicht bekannt: CelikPanel konnte seine eigenen Aufzeichnungen nicht lesen.', // 5c7ebe97
        'dbgf.state.records_unread.why': 'Welcher Benutzer welche Datenbank hat, wird aus den Aufzeichnungen von CelikPanel gelesen, bevor ein Recht geändert wird; sie konnten jetzt nicht gelesen werden, deshalb wurde nichts geändert.', // 818e679a
        'dbgf.state.records_unread.next': 'Bleibt es so, suchen Sie im Protokoll von CelikPanel nach dem Grund, warum seine Datenbank nicht gelesen werden konnte.', // d5c758da
        'dbgf.state.agent_unreachable': 'Es wird auf den Agent von CelikPanel gewartet.', // cc7e4329
        'dbgf.state.agent_unreachable.why': 'Der Agent hat nicht geantwortet.', // 7cc1f273
        'dbgf.state.agent_unreachable.next': 'Bleibt es so, starten Sie den Agent auf dem Server neu: sudo systemctl restart celikpanel-agent (sind Sie als root angemeldet, lassen Sie sudo weg).', // df61abb7
        'dbgf.state.convert_retry': 'Einige Rechte konnten noch nicht umgeschrieben werden.', // 0be5a6f7
        'dbgf.state.convert_retry.why': 'Der Datenbankserver hat einen Schritt abgelehnt oder nicht beantwortet. Bei jedem Versuch wird zuerst der Server erneut gelesen, und das genaue Recht wird immer geschrieben, bevor das alte entzogen wird.', // 8b747f45
        'dbgf.state.convert_failed': 'Einige Rechte konnten nach drei Versuchen nicht umgeschrieben werden.', // 8032c320
        'dbgf.state.convert_failed.next': 'Der Grund steht im Protokoll von CelikPanel (suchen Sie nach „database rights“). Sie können sie auch mit der Anweisung unter „Details“ von Hand begrenzen.', // 42dd44db
        'dbgf.state.credential_refused': 'Der Datenbankserver hat das Konto abgelehnt, das CelikPanel dafür verwendet.', // 94a94b1e
        'dbgf.state.credential_refused.next': 'Geben Sie dem Konto von CelikPanel auf dieser Seite ein neues Passwort: „Das Konto, mit dem CelikPanel sich mit diesem Dienst verbindet“ › „Mehr“ › „Neues Passwort…“.', // ee4b65b0
        'dbgf.state.credential_refused.nextRegistered': 'Geben Sie im Eintrag dieses Datenbankservers das aktuelle Passwort des Kontos ein.', // f5750716
        'dbgf.state.credential_unreadable': 'Das Konto, das CelikPanel für diesen Datenbankserver verwendet, konnte nicht geöffnet werden.', // 1bac14b5
        'dbgf.state.engine_unreachable': 'Der Datenbankserver hat nicht geantwortet.', // 2648b377
        'dbgf.state.engine_unreachable.next': 'Prüfen Sie, ob MariaDB auf diesem Datenbankserver läuft und von hier aus erreichbar ist.', // 7e961e6a
        'dbgf.state.no_grant_rights': 'Das Konto, das CelikPanel dort verwendet, darf Rechte nicht lesen oder ändern.', // f8bfdc31
        'dbgf.state.no_grant_rights.next': 'Dieses Konto muss die Rechte aller Konten lesen und ändern können: In MariaDB ist das ALL PRIVILEGES ON *.* WITH GRANT OPTION, wie es das eigene Konto von CelikPanel hat. Oder begrenzen Sie die Rechte mit den Anweisungen unten von Hand.', // b358763d
        'dbgf.state.not_mariadb': 'Dieser Datenbankserver ist nicht MariaDB ({version}); deshalb werden seine Rechte nur aufgeführt.', // 5cf18c59
        'dbgf.state.not_mariadb.next': 'Begrenzen Sie ein Recht mit der Anweisung unter „Details“ von Hand, wenn ein Konto nur seine eigene Datenbank erreichen soll.', // 7e87f735
        'dbgf.then.auto': 'Es startet von selbst; Sie müssen nichts tun.', // 4c593f2d
        'dbgf.then.hourly': 'Wird jede Stunde erneut geprüft; es geht von selbst weiter, sobald die Ursache weg ist.', // 8458bbef
        'dbgf.then.retry': 'Wird innerhalb einer Stunde erneut versucht; ein Recht, das dreimal fehlschlägt, wartet einen Tag.', // d031e1b4
        'dbgf.then.day': 'Wird einen Tag nach dem dritten Fehlschlag erneut versucht.', // caa37018
        'dbgf.narrowed.title': 'Begrenzte Rechte, die auch andere Datenbanken erreichten', // a1dee46f
        'dbgf.narrowed.row': '{account} konnte außer {database} auch {reached} erreichen; jetzt nicht mehr.', // cf40679c
        'dbgf.narrowed.hint': 'Braucht eine Anwendung einen solchen Zugriff, vergeben Sie das Recht bewusst.', // 6a17f9c3
        'dbgf.left.title': 'Unverändert gelassene Rechte', // 1c4b9187
        'dbgf.left.why': 'Jedes dieser Rechte ist als Muster geschrieben; deshalb kann das Konto auch Datenbanken verwenden, deren Namen nur dazu passen.', // 2cb3675b
        'dbgf.left.reachesNow': 'Erreicht jetzt: {list}.', // e09efee6
        'dbgf.left.reachesNone': 'Es erreicht jetzt keine andere Datenbank.', // 5171c31b
        'dbgf.left.reason.not_provable': 'Diese hat nicht CelikPanel vergeben (von Hand erstellte Konten oder Datenbanken, die CelikPanel nicht mehr verzeichnet); deshalb lässt es sie, wie sie sind:', // 685360fb
        'dbgf.left.reason.owner_row': 'Diese enthalten das Recht, Rechte weiterzugeben, oder ein Recht, das CelikPanel nie vergibt; deshalb sind sie Sache des Servereigentümers:', // 4c5eb3d4
        'dbgf.left.reason.not_mariadb': 'Diese liegen auf einem Datenbankserver, der nicht MariaDB ist; dort werden Rechte nicht automatisch umgeschrieben:', // ce638c8c
        'dbgf.left.todo': 'Soll ein Konto nur seine eigene Datenbank erreichen, verwenden Sie die Anweisung unter „Details“. Lassen Sie ein Recht stehen, das absichtlich mehrere Datenbanken erreicht.', // 30681b6a
        'dbgf.details': 'Details', // 45989de4
        'dbgf.state.record_failed': 'Was auf diesem Datenbankserver gefunden wurde, konnte nicht aufgezeichnet werden.', // 63098230
        'dbgf.state.record_failed.next': 'Der Grund steht im Protokoll von CelikPanel (suchen Sie nach „database rights“).', // c6e8ab41
        'dbgf.left.reason.database_missing': 'Diese nennen eine Datenbank, die CelikPanel noch verzeichnet, die es auf diesem Server aber nicht mehr gibt (sie wurde außerhalb von CelikPanel entfernt); deshalb wird für sie nichts vergeben. Sie handeln: Löschen Sie diese Datenbank unter „Datenbanken“ (damit werden auch diese Rechte entzogen), oder erstellen Sie die Datenbank unter demselben Namen neu:', // ab5b60b6
        'dbgf.left.reason.name_too_long': 'Diese nennen eine Datenbank, deren Name für ein Recht nach genauem Namen zu lang ist (jeder Unterstrich zählt doppelt; das Limit ist 64); deshalb bleiben sie, wie sie sind:', // b242edc8
        'dbgf.left.reachesMore': '{list} und {more} weitere', // 437eab12
        'dbgf.account.role': 'Rolle {name}', // 569c0d7c
        'dbgf.account.anonymous': 'anonymes Konto {name}', // 6d1a854c
        'dbgf.statement.narrow': 'Diese Anweisung vergibt dieselben Rechte auf die eine Datenbank nach ihrem genauen Namen und entzieht dann das Muster.', // aa5589e5
        'dbgf.statement.remove': 'Diese Anweisung entzieht das Recht vollständig: Das Konto verliert diesen Zugriff. Führen Sie sie nur aus, wenn das Konto ihn nicht haben soll.', // 8ff190b8
        'dbgf.blocked.title': 'Rechte, die CelikPanel noch nicht umschreiben konnte', // aad75935
        'dbgf.blocked.hint': 'Sie werden einen Tag nach dem dritten Fehlschlag erneut versucht; Sie können sie auch von Hand begrenzen.', // 69188045
    },
    dbToolsDoor: {
        'dbtd.opening': '{name} wird geöffnet…', // 596315e0
        'dbtd.oneAtATime': 'Immer nur ein Werkzeug auf einmal in einem Browser: Wird phpMyAdmin geöffnet, schließt sich ein offenes Fenster von phpPgAdmin, und umgekehrt.', // 79ddb5d2
        'dbtd.where': 'Die Werkzeuge öffnen sich in einem eigenen Fenster unter {address}.', // 221e8420
        'dbtd.import': 'Große Dateien: Verwenden Sie den eigenen Import des Panels bei der Datenbank auf dieser Seite. Die Werkzeuge nehmen nur kleinere Dateien an: Die Importseite von phpMyAdmin nennt ihr Limit, und eine größere Datei wird mit einer Meldung abgelehnt, die das sagt.', // e7ab6bd0
        'dbtd.blocked': 'Der Browser hat dem Panel nicht erlaubt, ein neues Fenster zu öffnen. Öffnen Sie {name} innerhalb einer Minute über diesen Link:', // 48569c96
        'dbtd.blockedLink': '{name} öffnen', // f687d181
        'dbtd.linkOld': 'Dieser Link ist mehr als eine Minute alt. Klicken Sie erneut auf „{name} öffnen“.', // 5187a9bd
        'dbtd.noAnswer': 'Das Panel hat nicht geantwortet; deshalb wurde {name} nicht geöffnet. Prüfen Sie die Verbindung und klicken Sie dann erneut auf „{name} öffnen“.', // 4417b7a2
        'dbtd.refused': '{name} wurde nicht geöffnet: {reason}', // f4f2de3d
        'dbtd.notInstalled': '{name} ist auf diesem Server nicht installiert. Der Serveradministrator installiert es unter „Komponenten“; klicken Sie dann erneut auf „{name} öffnen“.', // dfdfca5e
        'dbtd.removing': '{name} wird gerade von diesem Server entfernt; deshalb öffnet es sich nicht. Der Serveradministrator kann es unter „Komponenten“ wieder installieren.', // ac35cdfc
        'dbtd.stateUnknown': 'Das Panel konnte nicht prüfen, ob {name} installiert ist; deshalb wurde es nicht geöffnet. Klicken Sie in einem Moment erneut auf „{name} öffnen“.', // 7e359be4
        'dbtd.tooMany': '„Öffnen“ wurde in kurzer Zeit zu oft angeklickt. Warten Sie eine Minute und klicken Sie dann erneut auf „{name} öffnen“.', // 6e13e7c2
        'dbtd.starting': 'Das Panel startet noch; deshalb können sich die Werkzeuge noch nicht öffnen. Klicken Sie in einem Moment erneut auf „Öffnen“.', // 8ea8aeae
        'dbtd.port.panel': 'Die Werkzeuge können sich nicht öffnen: Sie brauchen Port 1924, den das Panel selbst verwendet. Ändern Sie den Port des Panels; dann öffnen sich die Werkzeuge.', // 913c2851
        'dbtd.port.panelAction': 'Einstellung „Port des Panels“ öffnen', // 925fe80d
        'dbtd.port.site': 'Die Werkzeuge können sich nicht öffnen: Die Node.js-Website {site} verwendet Port 1924, den sie brauchen. Speichern Sie die Node.js-Einstellungen dieser Website erneut (sie erhält einen freien Port, und ihr Programm muss auf ihm lauschen), und klicken Sie dann auf „Erneut versuchen“.', // bd34c691
        'dbtd.port.siteAction': '{site} öffnen', // 5d02fd63
        'dbtd.port.other': 'Die Werkzeuge können sich nicht öffnen: Ein anderes Programm auf diesem Server lauscht auf Port 1924. Der Servereigentümer stoppt es oder verlegt es auf einen anderen Port (der Befehl unten zeigt, welches es ist) und klickt dann auf „Erneut versuchen“.', // 1970c322
        'dbtd.port.unchecked': 'Die Werkzeuge können sich nicht öffnen: Das Panel konnte nicht prüfen, welche Website Port 1924 verwendet; deshalb hat es den Port nicht übernommen. Klicken Sie auf „Erneut versuchen“: Das Panel prüft noch einmal.', // ebef9691
        'dbtd.port.uncheckedNotAdmin': 'Die Datenbankwerkzeuge können sich gerade nicht öffnen: Das Panel konnte Port 1924 nicht prüfen. Klicken Sie in einem Moment erneut auf „Öffnen“; bleibt es so, klickt der Administrator des Servers auf „Erneut versuchen“.', // 2ad870af
        'dbtd.port.notAdmin': 'Die Datenbankwerkzeuge können sich auf diesem Server gerade nicht öffnen: Ihr Port 1924 ist nicht frei. Der Administrator des Servers behebt das; klicken Sie dann erneut auf „Öffnen“.', // 21f5fc7c
        'dbtd.port.retry': 'Erneut versuchen', // d8b8392e
        'dbtd.port.retrying': 'Port 1924 wird im Panel geöffnet…', // 93ccbfba
        'dbtd.port.stillClosed': 'Port 1924 ist noch belegt; deshalb können sich die Werkzeuge noch nicht öffnen. Die Zeile oben sagt, was zu tun ist.', // b4d44676
        'dbtd.fw.off': 'Die Firewall von CelikPanel ist ausgeschaltet. Blockiert eine Firewall auf diesem Server oder bei Ihrem Anbieter Port 1924, lassen Sie dort TCP 1924 zu.', // 526fef61
        'dbtd.fw.notApplied': 'Die Firewall von CelikPanel lässt Port 1924 nicht zu. „Port öffnen“ lässt ihn zu (dieselbe Firewall-Aktualisierung wie bei einer Installation: Sie setzt die Firewall auf die eigenen Regeln von CelikPanel). Das Panel tut das nur einmal von selbst, einige Minuten nach seinem Start, und nur, wenn in der Firewall sonst nichts von seinen eigenen Regeln abweicht.', // 8a89241a
        'dbtd.fw.failed': 'Die Firewall von CelikPanel konnte Port 1924 nicht zulassen. Sehen Sie auf der Seite „Firewall“ nach und klicken Sie dann auf „Port öffnen“.', // 6e8b14e9
        'dbtd.fw.unknown': 'Ob die Firewall von CelikPanel Port 1924 zulässt, konnte gerade nicht gelesen werden; die Karte liest es erneut, wenn sie wieder geöffnet wird.', // 435a39e7
        'dbtd.fw.open': 'Port öffnen', // a4dac639
        'dbtd.fw.opening': 'Port 1924 wird in der Firewall zugelassen…', // 9e11b1ee
        'dbtd.fw.openFailed': 'Die Firewall hat Port 1924 nicht zugelassen: {reason}', // 3389ce83
        'dbtd.check': 'Port 1924 von diesem Browser aus prüfen', // 281ff516
        'dbtd.checking': 'Port 1924 wird von diesem Browser aus geprüft…', // 301e2be0
        'dbtd.check.answers': 'Port 1924 antwortet diesem Browser.', // 95636be5
        'dbtd.check.noAnswer': 'Dieser Browser erreicht Port 1924 nicht; ein Werkzeug würde sich jetzt also nicht öffnen. Die Prüfung kann zwei Ursachen nicht unterscheiden: Eine Firewall vor dem Server (beim Anbieter oder in Ihrem eigenen Netzwerk) schließt den Port – dann lässt der Eigentümer des Servers dort TCP 1924 zu; oder dieser Browser hat das Zertifikat des Panels für diesen Port noch nicht akzeptiert – dann öffnen Sie einmal die Adresse der Werkzeuge unten, akzeptieren das Zertifikat wie beim Panel und prüfen erneut.', // b22d670b
        'dbtd.check.opening': 'Die Datenbankwerkzeuge werden einige Minuten nach dem Start des Panels erreichbar: Dann lässt die Firewall von CelikPanel ihren Port von selbst zu. Niemand muss etwas tun; klicken Sie in einigen Minuten erneut auf „Öffnen“.', // e8735fff
        'dbtd.check.notLetIn': 'Die Datenbankwerkzeuge sind noch nicht erreichbar: Die Firewall des Servers lässt ihren Port nicht zu. Der Administrator des Servers lässt ihn über „Aktuelle Probleme“ zu.', // 4b2b0252
        'dbtd.check.certLink': '{address} öffnen, um das Zertifikat zu akzeptieren', // e8884118
        'dbtd.off': 'Die Datenbankwerkzeuge öffnen sich nur, wenn das Panel selbst über HTTPS ausgeliefert wird, und dieses Panel läuft ohne HTTPS. Der Eigentümer des Servers setzt CELIKPANEL_TLS=1 in /etc/celikpanel/panel.env und startet das Panel neu (sudo systemctl restart celikpanel-panel); dann öffnen sich die Werkzeuge.', // 5d6c9076
        'dbtd.check.notHttps': 'Dieser Browser konnte Port 1924 nicht prüfen, weil das Panel nicht über HTTPS geöffnet ist; deshalb ist nicht bekannt, ob er antwortet.', // c4e58b7c
        'dbtd.check.blocked': 'Dieser Browser hat der Seite nicht erlaubt, Port 1924 zu prüfen; deshalb ist nicht bekannt, ob er antwortet. Öffnen Sie ein Werkzeug: Öffnet es sich nicht, lassen Sie TCP 1924 beim Anbieter zu.', // 7d3b981a
    },
    domainOps: {
        'dhealth.title': 'Zustand dieser Domain', // 73f88be4
        'dhealth.checking': 'Die letzten Prüfungen werden gelesen…', // 892dc501
        'dhealth.unknown': 'Die letzten Prüfungen konnten nicht gelesen werden; deshalb wird der Zustand dieser Domain nicht angezeigt. Das bedeutet nicht, dass alles in Ordnung ist. Es wurde nichts geändert.', // dae2b303
        'dhealth.allGood': 'Alles Geprüfte ist in Ordnung.', // dd8b1c79
        'dhealth.note': 'Aus den letzten Prüfungen des Panels; beim Öffnen dieser Seite wird nichts abgefragt.', // d5659ab7
        'dhealth.earlier': '(frühere Antwort, wird erneut geprüft)', // 081bda08
        'dhealth.unknownCode': 'Diese Prüfung hat eine Antwort gegeben, die diese Seite nicht lesen kann; deshalb wird sie nicht als in Ordnung angezeigt.', // 66eb5344
        'dhealth.site.up': 'Website antwortet', // 1771f0d1
        'dhealth.site.down': 'Die Website hat bei der letzten Prüfung nicht geantwortet: {reason}.', // d2d72d28
        'dhealth.site.checks_off': 'Die Prüfungen der Website sind ausgeschaltet; deshalb ist nicht bekannt, ob sie antwortet.', // be51eed4
        'dhealth.site.not_checked': 'Website noch nicht geprüft. Die erste Prüfung läuft innerhalb von fünf Minuten.', // 2be484cb
        'dhealth.site.stale': 'Website in letzter Zeit nicht geprüft; die Prüfungen des Panels laufen möglicherweise nicht mehr. Ob sie jetzt antwortet, ist nicht bekannt.', // 56ea012c
        'dhealth.site.unreadable': 'Die letzte Prüfung der Website konnte nicht gelesen werden.', // bba60174
        'dhealth.reason.timeout': 'keine Antwort innerhalb von 10 Sekunden', // 35c8fd40
        'dhealth.reason.refused': 'der Webserver hat die Verbindung abgelehnt', // ea230495
        'dhealth.reason.tls': 'die sichere Verbindung ist fehlgeschlagen', // e73bb3df
        'dhealth.reason.closed': 'die Verbindung wurde ohne Antwort geschlossen', // b2fabd19
        'dhealth.reason.http_5xx': 'die Website hat mit einem Serverfehler geantwortet', // 4e78314e
        'dhealth.reason.error': 'die Anfrage ist fehlgeschlagen', // 8b006e29
        'dhealth.certificate.valid': 'Zertifikat noch {days} {days|one=Tag|other=Tage} gültig', // ce959240
        'dhealth.certificate.none': 'Kein Zertifikat: Besucher sehen eine Sicherheitswarnung.', // e1471738
        'dhealth.certificate.expired': 'Das Zertifikat ist abgelaufen: Besucher sehen eine Sicherheitswarnung.', // 0e9b98c4
        'dhealth.certificate.expiring': 'Das Zertifikat läuft in {days} {days|one=Tag|other=Tagen} ab und wurde noch nicht erneuert.', // a2b71397
        'dhealth.certificate.served_invalid': 'Die Website liefert ein Zertifikat aus, das für ihren Namen nicht gültig ist.', // fc33f7e1
        'dhealth.certificate.unreadable': 'Das Ablaufdatum des Zertifikats konnte nicht gelesen werden.', // 87edf2c1
        'dhealth.dns.here': 'Domain zeigt hierher', // ed215894
        'dhealth.dns.notHere': 'Die Domain zeigt noch nicht auf diesen Server. Die Karte oben sagt, was Sie bei Ihrem Registrar ändern müssen.', // 05edf29f
        'dhealth.dns.unknown': 'Wohin die Domain zeigt, ist noch nicht bekannt. Die Karte oben prüft es.', // bfcb7f37
        'dhealth.mail.complete': 'Mailversand und Authentifizierung vollständig', // 5e195bfe
        'dhealth.mail.auth_missing': 'Die Mailauthentifizierung fehlt ({items}): Mail von dieser Domain kann im Spam landen.', // 50cb6518
        'dhealth.mail.auth_spreading': 'Die Mailauthentifizierung ({items}) ist veröffentlicht und verbreitet sich noch im DNS. Es ist nichts zu tun.', // 35ce23aa
        'dhealth.mail.port25_blocked': 'Dieser Server kann keine Mail nach außen senden: Der ausgehende Port 25 ist blockiert.', // 59646aa6
        'dhealth.mail.listed': 'Die Adresse dieses Servers steht auf einer Spam-Sperrliste ({items}): Andere Mailserver weisen seine Mail möglicherweise ab.', // 11225d60
        'dhealth.mail.listed_policy': 'Die Adresse dieses Servers steht auf einer Richtlinienliste ({items}) für Adressen, die Mail nicht direkt senden sollen. Das ist keine Spam-Meldung, aber manche Mailserver weisen seine Mail möglicherweise ab.', // 6469526b
        'dhealth.mail.ptr_missing': 'Die Adresse dieses Servers hat keinen Reverse-Namen; deshalb weisen andere Mailserver seine Mail möglicherweise ab.', // 5df126e6
        'dhealth.mail.ptr_refused': 'Der Reverse-Name der Adresse {items} dieses Servers ist nicht richtig; deshalb weist Gmail die von dort gesendete Mail ab.', // 5c80b568
        'dhealth.mail.host_address_missing': 'Der Name des Mailservers führt im DNS nicht zu seiner Adresse {items}; deshalb weist Gmail die von dort gesendete Mail ab.', // fc4635df
        'dhealth.mail.host_address_spreading': 'Der DNS-Eintrag der Mailserver-Adresse {items} ist veröffentlicht und verbreitet sich noch. Es ist nichts zu tun.', // ba71644a
        'dhealth.mail.spf_ipv6': 'Der SPF-Eintrag erlaubt nicht alle Adressen dieses Servers: Mail von dieser Domain kann im Spam landen.', // 85b96a40
        'dhealth.mail.not_checked': 'Mail in letzter Zeit nicht geprüft.', // 7f1abd56
        'dhealth.mail.unreadable': 'Die letzte Mail-Prüfung konnte nicht gelesen werden.', // c7e61447
        'dhealth.disk.within': 'Speicherplatz {used} von {limit}', // 2da524bb
        'dhealth.disk.no_limit': 'Speicherplatz {used}, kein Limit', // 0bb24782
        'dhealth.disk.near': 'Speicherplatz zu {percent} % belegt ({used} von {limit}).', // 67be2b59
        'dhealth.disk.over': 'Speicherplatz voll ({used} von {limit}): Neue Uploads und Sicherungen von Hand sind nicht mehr möglich.', // 22e1e766
        'dhealth.disk.not_measured': 'Der belegte Speicherplatz wurde noch nicht gemessen.', // d1cbd14e
        'dhealth.disk.unreadable': 'Die Messung des Speicherplatzes konnte nicht gelesen werden.', // e827ed96
        'dhealth.disk.makeRoom': 'Löschen Sie, was Sie nicht mehr brauchen, oder bitten Sie {who} um mehr Speicherplatz.', // dc1ca5b5
        'dhealth.disk.folder_missing_admin': 'Der belegte Speicherplatz kann nicht vollständig gemessen werden: Der Ordner von {items} fehlt auf dem Server; deshalb wird eine Einschränkung wegen des Speicherplatzlimits nicht aufgehoben. Legen Sie den Ordner aus einer Sicherung zurück, oder löschen Sie diese Website im Panel, wenn sie nicht mehr verwendet wird; danach entscheidet die nächste Messung.', // c56d1cf3
        'dhealth.disk.access_too_large_admin': 'Der temporäre Ordner des Befehlszeilenzugriffs von {items} enthält zu viele Dateien, um sie zu zählen; deshalb sind Uploads eingeschränkt, bis der Eigentümer der Website dort löscht, was nicht gebraucht wird. Danach entscheidet die nächste Messung.', // d1b53807
        'dhealth.disk.access_too_large': 'Der temporäre Ordner des Befehlszeilenzugriffs von {items} enthält zu viele Dateien, um sie zu zählen; deshalb sind Uploads eingeschränkt, bis Sie dort löschen, was Sie nicht brauchen. Danach entscheidet die nächste Messung.', // 9d316511
        'dhealth.disk.access_too_large_nolimit_admin': 'Der belegte Speicherplatz {used} ist nur teilweise gezählt: Der temporäre Ordner des Befehlszeilenzugriffs von {items} enthält zu viele Dateien, um sie zu zählen. Es gibt kein Speicherplatzlimit; deshalb ist nichts eingeschränkt.', // 83b55d1e
        'dhealth.disk.folder_missing': 'Der belegte Speicherplatz kann nicht vollständig gemessen werden: Der Ordner von {items} fehlt auf dem Server; deshalb wird eine Einschränkung wegen des Speicherplatzlimits nicht aufgehoben. Ihr Anbieter bringt das in Ordnung.', // 7613d68d
        'dhealth.backup.recent': 'Letzte Sicherung vor {days} {days|one=Tag|other=Tagen}', // daf7fc20
        'dhealth.backup.recentToday': 'Letzte Sicherung heute', // d8b6ebe4
        'dhealth.backup.recent_manual': 'Letzte Sicherung vor {days} {days|one=Tag|other=Tagen} (keine automatische Sicherung)', // e204a806
        'dhealth.backup.recent_manualToday': 'Letzte Sicherung heute (keine automatische Sicherung)', // 1feee163
        'dhealth.backup.schedule_failed': 'Die letzte automatische Sicherung ist fehlgeschlagen.', // c6868de7
        'dhealth.backup.none': 'Es wurde keine Sicherung erstellt.', // d32afb96
        'dhealth.backup.old': 'Die letzte Sicherung ist {days} {days|one=Tag|other=Tage} alt.', // c0b0a13f
        'dhealth.backup.old_no_schedule': 'Die letzte Sicherung ist {days} {days|one=Tag|other=Tage} alt, und es ist keine automatische Sicherung eingerichtet.', // 80d47934
        'dhealth.backup.first_pending': 'Die erste automatische Sicherung ist noch nicht gelaufen.', // 1a0bf9b0
        'dhealth.backup.unreadable': 'Die Aufzeichnungen der Sicherungen konnten nicht gelesen werden.', // bef190b6
        'dhealth.fix.hosting.ssl': 'SSL/TLS öffnen', // c2ec553f
        'dhealth.fix.advanced.logs': 'Protokolle öffnen', // f0ff8968
        'dhealth.fix.advanced.backups': 'Sicherungen öffnen', // b0444890
        'dhealth.fix.mail': 'Mail öffnen', // 1f2cf15b
        'dhealth.fix.files': 'Dateien öffnen', // 6e60f9c4
        'dhealth.fix.page./monitoring': 'Überwachung öffnen', // 19ef7c4d
        'dhealth.fix.page./users': 'Limit ändern', // 84b8fc66
        'dhealth.contact.administrator': 'Wenden Sie sich an den Administrator, um das zu beheben.', // 457973f1
        'dhealth.contact.provider': 'Wenden Sie sich an Ihren Anbieter, um das zu beheben.', // 2cc88307
        'dhealth.contact.owner': 'Bitten Sie den Inhaber des Kontos, das zu beheben.', // 84a16e12
        'dhealth.who.administrator': 'den Administrator', // 3633d78a
        'dhealth.who.provider': 'Ihren Anbieter', // 11aefcc5
        'dhealth.who.owner': 'den Inhaber des Kontos', // 844e326e
        'activity.title': 'Aktivität', // 38da1505
        'activity.subtitle': 'Was in Ihrem Konto getan wurde, das Neueste zuerst.', // b162cd6f
        'activity.subtitleReseller': 'Was in Ihrem Konto und in den Konten Ihrer Kunden getan wurde, das Neueste zuerst.', // 79d2ccd2
        'activity.subtitleTeam': 'Was Sie getan haben, das Neueste zuerst.', // 82ed6536
        'activity.checking': 'Die Aktivität wird gelesen…', // 307d84a6
        'activity.unknown': 'Die Aktivität konnte nicht gelesen werden; deshalb wird sie nicht angezeigt. Das bedeutet nicht, dass nichts getan wurde. Es wurde nichts geändert.', // c4e4be87
        'activity.empty': 'Es wurde noch nichts aufgezeichnet.', // b59069c7
        'activity.incomplete': 'Einige der letzten Aktionen werden noch gespeichert und fehlen hier möglicherweise für einen Moment.', // 3c28e84a
        'activity.older': 'Ältere anzeigen', // ade7cb14
        'activity.olderFailed': 'Ältere Aktivität konnte nicht gelesen werden. Versuchen Sie es erneut.', // d1af8725
        'activity.end': 'Hier beginnt die Aufzeichnung.', // 6df37e89
        'activity.col.time': 'Wann', // cf9c7aa2
        'activity.col.who': 'Wer', // c17b94b8
        'activity.col.what': 'Was', // f8cf83a7
        'activity.col.ip': 'Von', // 21819769
        'activity.actor.you': 'Sie', // 08b04193
        'activity.actor.administrator': 'Der Administrator', // 4dddc394
        'activity.actor.provider': 'Ihr Anbieter', // 0250475d
        'activity.actor.team_member': '{name} (Teammitglied)', // 4c6b88b7
        'activity.actor.system': 'Das Panel', // 5326ad99
        'activity.actor.someone': 'Jemand anderes', // 3233cb04
        'activity.as': '{who}, als {name}', // b1377ae2
        'activity.generic': 'Eine Aktion im Panel', // 63841eb9
        'activity.cardTitle': 'Aktivität', // 38da1505
        'activity.cardText': 'Sehen Sie, was in Ihrem Konto getan wurde, von Ihnen und von allen, die für Sie gehandelt haben.', // e4000d48
        'activity.cardTextTeam': 'Sehen Sie, was Sie im Panel getan haben.', // 8fa9dd67
        'activity.cardOpen': 'Aktivität öffnen', // c3925bf4
        'activity.recentTitle': 'Letzte Aktivität', // 6cb44b56
        'activity.recentAll': 'Gesamte Aktivität', // 29ebb2ef
    },
    mailBack: {
        'mback.open': 'Mail zurückholen…', // fbd37336
        'mback.openHint': 'Zeigt, was in einer Kopie, aber nicht mehr im Postfach ist, und holt zurück, was Sie auswählen.', // a4a61422
        'mback.title': 'Mail zurückholen', // 9501ab01
        'mback.back': 'Zurück zu „Mail-Sicherungen“', // c781c35b
        'mback.intro': 'Nur was fehlt, kommt zurück, und zwar in den Ordner, in dem es war. Im Postfach wird nichts geändert, ersetzt oder gelöscht.', // 1e0d1c85
        'mback.mailbox': 'Postfach', // 0a461c04
        'mback.all': 'Alle Postfächer dieser Domain', // a3c338b2
        'mback.day': 'Kopie vom', // 38220e7d
        'mback.dayMessages': '{date} ({n} {n|one=Nachricht|other=Nachrichten})', // cbb8acdc
        'mback.dayHint': 'Wählen Sie einen Tag, an dem die Nachricht noch da war. Die Kopien werden nachts erstellt.', // 20f78abb
        'mback.dayAllHint': 'Von jedem Postfach wird die letzte Kopie verwendet, die bis zu diesem Zeitpunkt erstellt wurde.', // f07c8a47
        'mback.logged': 'Sie sehen den Absender, den Betreff und das Datum, nicht den Text. Jede Einsicht wird im Aktivitätsprotokoll vermerkt.', // 3fe33e5d
        'mback.look': 'Fehlendes anzeigen', // 441c2b21
        'mback.reading': 'Die Kopien werden gelesen…', // ab9fff63
        'mback.unread': 'Die Kopien konnten nicht gelesen werden. Es wurde nichts geändert.', // 9da46a69
        'mback.none': 'Es gibt noch keine Kopie', // ff4f591d
        'mback.noneHint': 'Die Postfächer werden jede Nacht von selbst kopiert. „Jetzt sichern“ auf der vorigen Seite erstellt sofort eine Kopie.', // 46b6a29c
        'mback.runningNow': 'In dieser Domain wird gerade Mail zurückgeholt', // 21df747c
        'mback.showProgress': 'Anzeigen, wie weit es ist', // c2904af5
        'mback.following': 'Es wird gelesen, wie weit es ist…', // 68d6db97
        'mback.followUnread': 'Wie weit es ist, konnte nicht gelesen werden. Die Arbeit auf dem Server geht weiter.', // cf23cae6
        'mback.fetching': 'Die Kopie wird geholt', // 8f2a6df7
        'mback.comparing': 'Die Kopie wird mit dem Postfach verglichen', // f28ad5cd
        'mback.comparingOf': 'Durchgesehene Nachrichten: {done} von {total}', // e89b2351
        'mback.now': 'jetzt {address}', // e40780be
        'mback.stop': 'Stoppen', // cae7d57b
        'mback.stopFailed': 'Es wurde nicht gestoppt.', // 9b5d2f75
        'mback.nothing': 'Es fehlt keine Nachricht', // 147782ba
        'mback.nothingHint': 'Alle Nachrichten dieser Kopie sind jetzt im Postfach. Wenn Sie eine nicht sehen, suchen Sie in den anderen Ordnern, zum Beispiel im Papierkorb oder im Spam-Ordner, oder wählen Sie einen anderen Tag.', // f7b12c42
        'mback.missing': 'Fehlende Nachrichten: {n}', // 1c18c53e
        'mback.copyOf': 'Kopie vom {date}', // c3ca403c
        'mback.partNothing': 'Es fehlt keine Nachricht', // 147782ba
        'mback.more': 'Es fehlt mehr, als in eine Liste passt: {n} Nachrichten stehen nicht darin. Holen Sie zurück, was aufgeführt ist, und sehen Sie dann nach dem Rest.', // 153a8b50
        'mback.partUnlisted': 'Fehlend, aber nicht in dieser Liste: {n}.', // 74327395
        'mback.everything': 'Alles Fehlende auswählen', // f9e41e86
        'mback.inbox': 'Posteingang', // 94835ea2
        'mback.showFolder': 'Nachrichten von {folder} anzeigen', // 35be4953
        'mback.chooseFolder': 'Alle Nachrichten von {folder} auswählen', // a43296f1
        'mback.chooseMessage': 'Nachricht „{subject}“ auswählen', // 1bcdd39a
        'mback.noSubject': '(kein Betreff)', // 14fee099
        'mback.noSender': '(kein Absender)', // 553ad1e7
        'mback.same': 'Dieselbe Nachricht ist in der Kopie auch in „{folder}“. Wird sie in beiden ausgewählt, kommt sie einmal zurück.', // e12d666a
        'mback.messagesReading': 'Die Nachrichten werden gelesen…', // 8fa2fe26
        'mback.messagesUnread': 'Die Nachrichten konnten nicht gelesen werden. Es wurde nichts geändert.', // 6149a4b9
        'mback.page': '{from} bis {to} von {total}', // fc04cb93
        'mback.newer': 'Neuere', // 718c4569
        'mback.older': 'Ältere', // 03281c88
        'mback.chosen': 'Ausgewählt: {n}', // cf756e95
        'mback.chooseFirst': 'Kreuzen Sie an, was zurückkommen soll.', // de9ae8bf
        'mback.put': 'Zurücklegen', // 4a0ee41d
        'mback.putFailed': 'Es wurde nichts zurückgeholt.', // 4b512f7f
        'mback.again': 'Andere Kopie wählen', // cd4f03b5
        'mback.putting': 'Zurückgelegt: {done} von {total}', // b61ac248
        'mback.puttingWait': 'Sie können diese Seite verlassen; die Arbeit läuft auf dem Server weiter, und diese Seite bietet sie wieder an, wenn Sie zurückkommen.', // 787f5d2f
        'mback.done': 'Fertig: {n} {n|one=Nachricht ist|other=Nachrichten sind} wieder da', // b545e750
        'mback.doneNone': 'Fertig: Es musste nichts zurückkommen', // fb2ef3ff
        'mback.doneWhere': 'Sie sind in den Ordnern, in denen sie waren, mit ihrem ursprünglichen Datum. Ein Mailprogramm zeigt sie an, wenn es das Postfach das nächste Mal liest.', // 34f7aea8
        'mback.skipped': 'Nicht ein zweites Mal zurückgeholt, weil sie bereits im Postfach waren oder in zwei Ordnern ausgewählt wurden: {n}.', // 3f3d986d
        'mback.ended': 'Zurückgeholt: {n} von {total}', // 20db258c
        'mback.endedThen': 'Was zurückgekommen ist, bleibt. Sehen Sie erneut nach: Es wird nur angezeigt, was noch fehlt, und nichts kommt doppelt zurück.', // db65339e
        'mback.notReady': 'Die Nachrichten können nicht angezeigt werden', // 9ac12cee
        'mback.detail': 'Technische Angabe', // d635f31f
        'mback.place': 'Wo die Kopien sind', // 27a54993
        'mback.place.here': 'Dieser Server', // 524e9b69
        'mback.placeHint': 'Was im Postfach fehlt, wird zuerst vom entfernten Ort geholt; das kann eine Weile dauern.', // 154226b2
        'mback.bringing': 'Die Kopie wird vom entfernten Ort geholt', // f1c3d62e
        'mback.bringingOf': 'Geholt: {done} von {total}', // 9ec7e0ce
        'mback.bringingBox': 'Postfach {n} von {all}', // ef9d5ef2
        'mback.why.mailbox_full_all': 'Es fehlt mehr, als das Postfach aufnehmen darf.', // a30f651f
        'mback.next.mailbox_full_all': 'Erhöhen Sie auf der Registerkarte „Konten“ die maximale Größe des Postfachs, oder räumen Sie Mail auf, die nicht mehr gebraucht wird.', // dbda917d
        'mback.why.look_gone': 'Die Liste wird nicht mehr aufbewahrt: Sie wird verworfen, wenn 20 Minuten lang niemand sie ansieht, wenn Sie dieselbe Domain erneut ansehen oder wenn der eigene Dienst des Servers neu startet.', // f672c6b1
        'mback.next.look_gone': 'Klicken Sie auf „Andere Kopie wählen“ und sehen Sie erneut nach.', // 2fe34655
        'mback.why.no_copy': 'Von diesem Postfach gibt es keine Kopie von diesem Tag oder davor.', // 2fbd4a88
        'mback.next.no_copy': 'Wählen Sie einen späteren Tag.', // ef81a549
        'mback.why.copy_gone': 'Die Kopie wurde inzwischen gelöscht, weil ältere Kopien neueren Platz machen.', // 9023690e
        'mback.next.copy_gone': 'Wählen Sie einen anderen Tag.', // 4bf8910f
        'mback.why.mailbox_full': 'Die ausgewählten Nachrichten brauchen {needed}, und das Postfach hat bis zu seinem Größenlimit noch {room}. Ein kleiner Teil bleibt frei, damit weiterhin neue Mail ankommt.', // 3b85855c
        'mback.next.mailbox_full': 'Wählen Sie weniger Nachrichten aus, schaffen Sie Platz im Postfach, oder erhöhen Sie seine Größe unter „Konten“.', // 66a972ca
        'mback.why.running': 'In dieses Postfach wird bereits Mail zurückgeholt.', // 5bebe3e3
        'mback.next.running': 'Warten Sie, bis das fertig ist, und sehen Sie dann erneut nach.', // fd289e37
        'mback.why.server_busy': 'Der Server arbeitet bereits an so vielen Postfächern, wie er gleichzeitig darf.', // a6545c89
        'mback.next.server_busy': 'Versuchen Sie es in einigen Minuten erneut. Bei einer sehr großen Domain wählen Sie die Postfächer einzeln.', // c9135dab
        'mback.why.too_often': 'In der letzten Viertelstunde wurden Postfächer sehr oft mit ihren Kopien verglichen. Bei jedem Vergleich werden ganze Postfächer gelesen.', // f7c8f91c
        'mback.next.too_often': 'Warten Sie eine Viertelstunde und sehen Sie dann erneut nach.', // b966e475
        'mback.why.mailbox_changed': 'Das Postfach wurde seit dem Vergleich gelöscht, oder gelöscht und neu erstellt. Seine frühere Mail wird nicht in ein anderes Postfach gelegt.', // 50ea98e8
        'mback.next.mailbox_changed': 'Sehen Sie erneut nach: Es werden die Kopien des Postfachs in seinem jetzigen Zustand angezeigt.', // 83849997
        'mback.why.stopped': 'Es wurde von einer Person gestoppt oder dadurch, dass Sie dieselbe Domain erneut angesehen haben.', // 4941c525
        'mback.next.stopped': 'Es ist nichts zu tun. Um fortzufahren, sehen Sie erneut nach.', // e99c29b8
        'mback.why.interrupted': 'Der eigene Dienst des Servers wurde inzwischen neu gestartet. Wie viele Nachrichten bis dahin zurückgekommen sind, ist hier nicht bekannt.', // 173aaf49
        'mback.next.interrupted': 'Sehen Sie erneut nach: Es wird nur angezeigt, was noch fehlt.', // b6285191
        'mback.why.put_failed': 'Der Mailserver hat die Nachrichten nicht angenommen.', // 31d2e5a6
        'mback.next.put_failed': 'Sehen Sie erneut nach und versuchen Sie es noch einmal. Geschieht es wieder, sieht sich der Administrator die technische Angabe an.', // f22b7d5f
        'mback.why.back_unsupported': 'Zum Zurückholen von Mail ist Dovecot 2.4 nötig, das dieser Server nicht hat. Die nächtlichen Kopien werden trotzdem erstellt.', // 42200743
        'mback.next.back_unsupported': 'Der Administrator kann eine Nachricht von Hand aus den Kopien nehmen; wie, steht im Handbuch.', // 3b94353c
        'mback.why.store_unsupported': 'In das Programm, das die Mail auf diesem Server aufbewahrt, kann CelikPanel keine Mail zurückholen.', // cd01a8d1
        'mback.next.store_unsupported': 'Der Administrator kann eine Nachricht von Hand aus den Kopien nehmen; wie, steht im Handbuch.', // 3b94353c
        'mback.why.disk_low': 'Auf dem Datenträger mit der Mail blieben weniger als 2 GB frei. Ein voller Datenträger würde die Mail anhalten.', // ad9a0f6d
        'mback.next.disk_low': 'Der Administrator gibt Speicherplatz auf dem Datenträger frei; dann kann es erneut versucht werden.', // 9719690d
        'mback.why.files_low': 'Auf dem Datenträger mit der Mail sind fast keine Dateinummern (Inodes) mehr frei; deshalb passt kaum noch eine neue Datei darauf.', // ef5092c5
        'mback.next.files_low': 'Der Administrator löscht Ordner mit sehr vielen kleinen Dateien, die nicht mehr gebraucht werden; dann kann es erneut versucht werden.', // ffc97426
        'mback.why.mailbox_busy': 'Das Postfach hat sich die ganze Zeit weiter geändert, zum Beispiel weil gerade Mail hineinkopiert wird.', // d2199680
        'mback.next.mailbox_busy': 'Versuchen Sie es erneut, wenn es zur Ruhe gekommen ist.', // ba18cfd3
        'mback.why.time_limit': 'Es dauerte länger als erlaubt und wurde beendet.', // cb4c914c
        'mback.next.time_limit': 'Sehen Sie erneut nach; bei einer ganzen Domain wählen Sie die Postfächer einzeln.', // 5631b319
        'mback.why.other_mailbox': 'Die Kopien unter der Nummer dieses Postfachs gehören zu einem anderen Postfach; deshalb werden sie nicht angezeigt.', // d782af6f
        'mback.next.other_mailbox': 'Der Administrator verschiebt den in der technischen Angabe genannten Ordner an einen anderen Ort.', // 209294e6
        'mback.why.folder_missing': 'Der Ordner des Postfachs ist nicht auf dem Datenträger.', // a7666929
        'mback.next.folder_missing': 'Der Administrator prüft, was mit dem Ordner geschehen ist.', // 7cd36050
        'mback.why.copy_failed': 'Die Kopie oder das Postfach konnte nicht gelesen werden.', // 2bda7f23
        'mback.next.copy_failed': 'Versuchen Sie es erneut. Geschieht es wieder, sieht sich der Administrator die technische Angabe an.', // 2f8997c8
        'err.MAIL_BACK_NO_MAILBOX': 'Ein solches Postfach hat diese Domain nicht mehr. Öffnen Sie die Seite erneut.', // 96962da8
        'err.MAIL_BACK_TOO_MANY_MAILBOXES': 'Diese Domain hat mehr als {most} Postfächer; mehr werden nicht auf einmal verglichen. Wählen Sie ein Postfach.', // 74256dee
        'err.MAIL_BACK_MAILBOX_CHANGED': 'Das Postfach {address} wurde seit dem Vergleich gelöscht oder neu erstellt; deshalb wurde nichts zurückgeholt. Sehen Sie erneut nach.', // 0cc3035a
    },
    mailConfig: {
        'mcfg.auto.title': 'Mailprogramme richten sich selbst ein', // 3a2f285b
        'mcfg.auto.on': 'Thunderbird, Outlook und die meisten Mail-Apps auf Telefonen richten sich selbst ein: Man gibt nur die Adresse und das Passwort ein. Die Einstellungen unten sind für den Notfall.', // 42817c2d
        'mcfg.auto.off': 'Mailprogramme richten sich für diese Domain noch nicht selbst ein; die Einstellungen unten werden von Hand eingegeben.', // fea8a82c
        'mcfg.auto.partial': 'Mailprogramme richten sich nur teilweise selbst ein. Was fehlt:', // 37780f1e
        'mcfg.auto.unknown': 'Ob sich Mailprogramme selbst einrichten, konnte gerade nicht geprüft werden.', // 72f3ecb6
        'mcfg.auto.notServed': 'Der Webserver dieses Servers antwortet für diese Domain noch nicht auf {names}.', // 23890a04
        'mcfg.auto.notSecure': '{names} antworten nur über einfaches HTTP: Das Zertifikat der Website deckt sie nicht ab; deshalb verwendet Outlook sie nicht. Sobald die Namen auf diesen Server zeigen, fordern Sie das Zertifikat auf der Seite „SSL/TLS“ erneut an; dann werden sie aufgenommen.', // 0a8d5418
        'mcfg.auto.secureUnknown': 'Ob {names} über HTTPS antworten, konnte gerade nicht geprüft werden.', // 8da09283
        'mcfg.auto.recordsMissing': 'Die DNS-Einträge {names} fehlen in der Zone dieser Domain.', // eb13cbe3
        'mcfg.auto.recordDifferent': '{name} enthält bereits einen anderen DNS-Eintrag. CelikPanel ersetzt ihn nicht; damit Mailprogramme den Namen verwenden können, ändern Sie ihn im DNS in einen {type}-Eintrag für {content}.', // 622773b9
        'mcfg.auto.recordsElsewhere': 'Das DNS dieser Domain wird anderswo betrieben. Fügen Sie diese Einträge dort hinzu:', // 014a4ad9
        'mcfg.auto.fix': 'Jetzt einrichten', // 1bce9df9
        'mcfg.auto.fixReadOnly': 'Ihr Anbieter kann das einrichten.', // f0e63814
        'mcfg.auto.confirm': 'CelikPanel schreibt die Webserver-Datei dieser Domain mit den Antworten für Mailprogramme neu und fügt die fehlenden DNS-Einträge hinzu ({names}). Vorhandene Einträge werden nie ersetzt.', // d1c19681
        'mcfg.auto.progress': 'Mailprogramme werden eingerichtet', // a6f90719
        'mcfg.auto.done': 'Mailprogramme können sich für diese Domain jetzt selbst einrichten.', // 4627aa94
        'mcfg.auto.doneDnsElsewhere': 'Der Webserver antwortet jetzt. Fügen Sie die DNS-Einträge bei der Firma hinzu, die das DNS dieser Domain betreibt.', // 217f6d0e
        'mcfg.auto.doneDifferent': 'Der Webserver antwortet jetzt. {names} enthalten andere Einträge, die behalten wurden; ändern Sie sie zum Abschluss im DNS.', // cbc4e82b
        'mcfg.auto.siteKept': 'Die Webserver-Datei der Website wurde vom Servereigentümer geändert; deshalb hat CelikPanel sie behalten und die Antworten nicht hinzugefügt. Es wurde nichts geändert. Der Eigentümer entscheidet auf der Seite „Konfigurationsdatei“ der Website.', // f755f774
        'mcfg.auto.failed': 'Das Einrichten der Mailprogramme wurde nicht abgeschlossen: {reason}', // 3fb29f82
        'mcfg.auto.reason.subdomain': 'Mailprogramme richten sich nur für eine Hauptdomain selbst ein; für diese Subdomain gelten die Einstellungen unten.', // b1a77156
        'mcfg.auto.reason.mail_not_here': 'Die Mail dieser Domain ist nicht auf diesem Server; deshalb antwortet dieser Server Mailprogrammen nicht für sie.', // f96477be
        'mcfg.auto.reason.name_taken': '{names} wird von einer Website oder Adresse auf diesem Server verwendet; deshalb antwortet CelikPanel Mailprogrammen dort nicht.', // f59e493a
        'mcfg.auto.reason.no_site': 'Diese Domain hat keine Website auf diesem Server; die Antworten für Mailprogramme stehen in deren Webserver-Datei. Fügen Sie der Domain Hosting hinzu, um sie einzuschalten.', // 3e8fdc28
        'mcfg.auto.reason.mail_host_unknown': 'Der Mailname des Servers ist noch nicht festgelegt. Der Administrator legt ihn beim Installieren der Mail unter „Komponenten“ fest.', // b28de76a
        'mcfg.auto.reason.mail_host_unknownCustomer': 'Der Mailname des Servers ist noch nicht festgelegt. Fragen Sie Ihren Anbieter.', // 5844600f
        'mcfg.auto.reason.suspended': 'Das Hosting-Konto ist gesperrt; deshalb beantwortet sein Webserver nichts anderes.', // 2596f864
        'mcfg.auto.reason.unknown': 'Ob sich Mailprogramme selbst einrichten können, konnte gerade nicht gelesen werden.', // 9b7f84ea
        'opstep.mailAutoconfig.check': 'Es wird geprüft, ob die Mail der Domain auf diesem Server ist', // 492dab5e
        'opstep.mailAutoconfig.site': 'Die Webserver-Datei mit den Antworten wird geschrieben', // 0d2a0fa9
        'opstep.mailAutoconfig.dns': 'Die fehlenden DNS-Einträge werden hinzugefügt', // e88e0164
        'mcfg.relay.title': 'Über einen anderen Server senden (Smarthost)', // 970c1f00
        'mcfg.relay.desc': 'Jede Nachricht, die dieser Server an andere Server sendet, geht über ein Mail-Relay Ihrer Wahl hinaus, angemeldet mit dessen Benutzernamen und Passwort über eine verschlüsselte Verbindung. Postfix sendet auch bei gestopptem Panel weiter so. Das gilt für den ganzen Server; ein Mail-Relay für nur eine Domain wird nicht angeboten.', // d3c44822
        'mcfg.relay.reading': 'Die Einstellungen des Mail-Relays werden gelesen…', // a91f7088
        'mcfg.relay.readFailed': 'Die Einstellungen des Mail-Relays konnten nicht gelesen werden.', // 8936ebc9
        'mcfg.relay.state.off': 'Mail geht direkt an andere Server.', // 96268638
        'mcfg.relay.state.on': 'Mail an andere Server geht über {relay} hinaus.', // a07ddffd
        'mcfg.relay.state.unknown': 'Die Maileinstellungen des Servers konnten gerade nicht gelesen werden; unten steht, was gespeichert ist.', // aa89d273
        'mcfg.relay.state.noPostfix': 'Postfix ist auf diesem Server nicht installiert; deshalb gibt es nichts, was über ein Mail-Relay gesendet werden könnte.', // 200c56d7
        'mcfg.relay.state.owner': 'Der Servereigentümer hat in Postfix selbst ein Mail-Relay festgelegt. CelikPanel behält es und ändert nichts. {detail}', // 376915d3
        'mcfg.relay.state.edited': 'Die Relay-Einstellungen von CelikPanel wurden auf dem Server geändert. CelikPanel behält sie und ändert nichts. {detail}', // 474d5546
        'mcfg.relay.state.partial': 'Eine frühere Änderung des Mail-Relays wurde nach der Hälfte abgebrochen. Speichern Sie erneut oder schalten Sie das Mail-Relay aus, um sie abzuschließen.', // 49438062
        'mcfg.relay.state.pending': 'Das Mail-Relay ist gespeichert, aber der Server hat es noch nicht übernommen. {detail}', // 9df48908
        'mcfg.relay.state.sasl': 'Postfix kann sich noch nicht an einem anderen Server anmelden: Die Anmeldemodule fehlen. Der Administrator führt auf dem Server `sudo apt install libsasl2-modules` (Debian, Ubuntu) oder `sudo pacman -S libsasl` (Arch) aus und speichert dann erneut.', // 87675e55
        'mcfg.relay.state.lost': 'Der Server hat das letzte Speichern nicht beantwortet; ob er die Änderung übernommen hat, ist nicht bekannt. Lesen Sie den Status erneut, bevor Sie wieder speichern.', // e42a9e4e
        'mcfg.relay.enabled': 'Ausgehende Mail über dieses Mail-Relay senden', // 22b290ff
        'mcfg.relay.host': 'Relay-Server', // a9a99973
        'mcfg.relay.port': 'Port', // 72e9a59f
        'mcfg.relay.port587': '587 (STARTTLS)', // 0cb7fa1d
        'mcfg.relay.port465': '465 (TLS)', // bfb4eb31
        'mcfg.relay.port2525': '2525 (STARTTLS)', // 85848a4c
        'mcfg.relay.port25': '25 (STARTTLS)', // 9197f0c9
        'mcfg.relay.username': 'Benutzername', // b82e11da
        'mcfg.relay.password': 'Passwort', // e7cf3ef4
        'mcfg.relay.passwordKept': 'Gespeichert. Leer lassen, um es zu behalten.', // 6849f318
        'mcfg.relay.passwordNew': 'Für ein neues Mail-Relay oder einen neuen Benutzernamen erforderlich. Es wird versiegelt gespeichert und nie wieder angezeigt.', // 323d2832
        'mcfg.relay.limitsNote': 'Die Limits für ausgehende Mail zählen weiter: Sie werden beim Senden aus einem Postfach geprüft, bevor die Nachricht über das Mail-Relay hinausgeht.', // d3a521dd
        'mcfg.relay.test': 'Verbindung testen', // a7d3d357
        'mcfg.relay.testing': 'Wird getestet…', // 407b7a04
        'mcfg.relay.testHint': 'Testet die oben eingegebenen Werte: erreicht das Mail-Relay, baut die Verschlüsselung auf, meldet sich an und wieder ab. Es wird nichts gespeichert und keine Nachricht gesendet.', // 91b68f04
        'mcfg.relay.testOk': 'An {relay} angemeldet und wieder abgemeldet. Es wurde keine Nachricht gesendet.', // 5ca50927
        'mcfg.relay.testVerified': 'Das Zertifikat des Mail-Relays ist für seinen Namen gültig.', // d10bad55
        'mcfg.relay.testUnverified': 'Dass das Zertifikat des Mail-Relays zu seinem Namen gehört, konnte nicht nachgewiesen werden. Die Verbindung ist trotzdem verschlüsselt, und Postfix verwendet sie so.', // 9e00cd2e
        'mcfg.relay.testUnsaved': 'Diese Werte sind noch nicht gespeichert: Klicken Sie auf „Speichern“, um sie zu verwenden.', // 32386a70
        'mcfg.relay.fail.connect': '{relay} konnte nicht erreicht werden. Prüfen Sie den Servernamen und den Port, und ob dieser Server auf diesem Port Verbindungen nach außen aufbauen darf.', // cc19e433
        'mcfg.relay.fail.greeting': '{relay} wurde erreicht, hat aber nicht wie ein Mailserver geantwortet. Prüfen Sie den Port.', // dfa9f772
        'mcfg.relay.fail.tls': 'Es konnte keine verschlüsselte Verbindung zu {relay} aufgebaut werden. Prüfen Sie den Port: 587 und 2525 verwenden STARTTLS, 465 verwendet TLS. Postfix sendet an ein Mail-Relay nur verschlüsselt.', // 58c40a52
        'mcfg.relay.fail.auth': '{relay} wurde über eine verschlüsselte Verbindung erreicht, aber die Anmeldung ist fehlgeschlagen: Der Benutzername oder das Passwort wurde nicht angenommen.', // fa8b35e9
        'mcfg.relay.testDetail': 'Technische Angabe: {detail}', // 7b0efc11
        'mcfg.relay.testUnknown': 'Der Test hat nicht geantwortet; deshalb ist nicht bekannt, ob das Mail-Relay erreichbar ist. Es wurde nichts gespeichert.', // e6ae9bb8
        'mcfg.relay.missing': 'Geben Sie den Relay-Server und den Benutzernamen ein.', // 209f80ee
        'mcfg.relay.save': 'Speichern', // 1509f561
        'mcfg.relay.confirmOn': 'Jede Nachricht an andere Server geht dann über {relay} hinaus. CelikPanel schreibt die Relay-Zeilen von Postfix und eine nur für root lesbare Anmeldedatei; Postfix behält sie auch bei gestopptem Panel.', // 4180f697
        'mcfg.relay.confirmOff': 'Mail geht wieder direkt an andere Server. CelikPanel entfernt seine Relay-Zeilen und die Anmeldedatei vom Server und vergisst das gespeicherte Passwort.', // d2793f4d
        'mcfg.relay.progress': 'Das Mail-Relay wird gespeichert', // ddb32926
        'mcfg.relay.done': 'Mail geht jetzt über {relay} hinaus.', // a1316c16
        'mcfg.relay.doneOff': 'Das Mail-Relay ist ausgeschaltet; Mail geht direkt an andere Server.', // 6dee0825
        'mcfg.relay.invalid': 'Prüfen Sie Adresse, Port, Benutzernamen und Passwort des Mail-Relays: {detail}', // 545a5532
        'mcfg.relay.passwordRequired': 'Geben Sie das Passwort des Mail-Relays ein: Für dieses Mail-Relay und diesen Benutzernamen ist keines gespeichert.', // 93de3a3e
        'mcfg.relay.busy': 'Auf dem Server läuft gerade eine andere Mail-Änderung. Es wurde nichts geändert; versuchen Sie es in einem Moment erneut.', // 7ae2836e
        'mcfg.relay.failed': 'Das Mail-Relay wurde nicht angewendet: {detail}', // ba10a5f3
        'opstep.mailRelay.check': 'Die Einstellungen des Mail-Relays werden geprüft', // f20994d0
        'opstep.mailRelay.save': 'Die Einstellungen werden gespeichert', // b8ed56d2
        'opstep.mailRelay.apply': 'Die Relay-Einstellungen von Postfix werden geschrieben und Postfix wird neu geladen', // 63d7c73f
        'mcfg.opts.title': 'Weitere Mailserver-Einstellungen', // ddb32f65
        'mcfg.opts.reading': 'Die Mailserver-Einstellungen werden gelesen…', // 164df431
        'mcfg.opts.readFailed': 'Die Mailserver-Einstellungen konnten nicht gelesen werden.', // 5b2cefc3
        'mcfg.opts.unknown': 'Die Maileinstellungen des Servers konnten gerade nicht gelesen werden; unten steht, was gespeichert ist.', // aa89d273
        'mcfg.sub.title': 'Subadressierung (user+tag@)', // 258f0e8e
        'mcfg.sub.desc': 'Mail an info+shop@example.com wird in den Posteingang von info@example.com zugestellt; so kann man einem Shop eine gekennzeichnete Adresse geben und später sehen oder filtern, wer sie verwendet hat. Sonst ändert sich nichts.', // 5c8fe394
        'mcfg.sub.enabled': 'Adressen der Form user+tag@ in das Postfach des Benutzers zustellen', // f2ef2f1d
        'mcfg.sub.on': 'Die Subadressierung ist eingeschaltet: user+tag@ erreicht user@.', // de8ad6ab
        'mcfg.sub.off': 'Die Subadressierung ist ausgeschaltet: Mail an user+tag@ wird als unbekannte Adresse abgewiesen.', // 496544ba
        'mcfg.sub.owner': 'Der Servereigentümer hat recipient_delimiter in Postfix selbst festgelegt. CelikPanel behält es und ändert nichts. {detail}', // 4151bc47
        'mcfg.sub.ownerOn': 'Die Subadressierung ist eingeschaltet, festgelegt außerhalb von CelikPanel (in Debian und Ubuntu ist das der Standard): user+tag@ erreicht user@. CelikPanel behält diese Zeile. {detail}', // 71d6c33d
        'mcfg.sub.edited': 'Die Zeile recipient_delimiter von CelikPanel wurde auf dem Server geändert. CelikPanel behält sie und ändert nichts. {detail}', // b296e0da
        'mcfg.sub.dovecot': 'Dovecot trennt + nicht von Adressen ab; deshalb käme Mail, die Dovecot an user+tag@ zustellt, als unzustellbar zurück. CelikPanel ändert nie die eigene Einstellung von Dovecot; der Administrator setzt in Dovecot recipient_delimiter = + und schaltet dies dann erneut ein. {detail}', // 0ebe25e8
        'mcfg.sub.partial': 'Eine frühere Änderung wurde nach der Hälfte abgebrochen. Speichern Sie erneut, um sie abzuschließen.', // 50f0de27
        'mcfg.sub.save': 'Speichern', // 1509f561
        'mcfg.sub.confirmOn': 'Postfix stellt user+tag@ für alle Domains dieses Servers an user@ zu (recipient_delimiter = +).', // 036d4397
        'mcfg.sub.confirmOff': 'Mail an user+tag@ wird wieder als unbekannte Adresse abgewiesen. CelikPanel entfernt seine Zeile recipient_delimiter.', // ec4f7749
        'mcfg.sub.progress': 'Die Subadressierung wird gespeichert', // a74bddf7
        'mcfg.sub.doneOn': 'Die Subadressierung ist eingeschaltet.', // 42bceafe
        'mcfg.sub.doneOff': 'Die Subadressierung ist ausgeschaltet.', // b5e8ba54
        'mcfg.sender.title': 'Erlaubte und blockierte Absender', // f9febf3d
        'mcfg.sender.desc': 'Mail von einer blockierten Adresse oder Domain (und ihren Subdomains) weist dieser Server für alle Domains ab. Ein erlaubter Eintrag ist eine Ausnahme von einer Blockierung, zum Beispiel eine Adresse einer blockierten Domain. Die Spamprüfung läuft auch für erlaubte Absender. Diese Liste gilt für den ganzen Server; eine Liste für nur eine Domain wird nicht angeboten.', // 3fefcec6
        'mcfg.sender.value': 'Adresse oder Domain', // 73e51415
        'mcfg.sender.action': 'Was geschieht', // 70fbb54b
        'mcfg.sender.block': 'Blockieren', // 211d0bb8
        'mcfg.sender.allow': 'Erlauben (Ausnahme)', // adb36997
        'mcfg.sender.add': 'Hinzufügen', // 9fd728c6
        'mcfg.sender.remove': '{value} entfernen', // 4bd5a2cd
        'mcfg.sender.empty': 'Kein Absender ist erlaubt oder blockiert.', // 247d6a38
        'mcfg.sender.blocked': 'Blockiert', // 18f2a094
        'mcfg.sender.allowed': 'Erlaubt', // 1bb201d1
        'mcfg.sender.on': 'Die Liste gilt auf dem Server.', // 13f14edd
        'mcfg.sender.notApplied': 'Die Liste ist gespeichert, aber der Server hat sie nicht übernommen: {detail}', // 39a7bd5d
        'mcfg.sender.edited': 'Die Absendertabelle von CelikPanel wurde auf dem Server geändert. CelikPanel behält sie und ändert nichts. {detail}', // 73c78eb0
        'mcfg.sender.owner': 'Die Absenderprüfungen von Postfix sind in einer Form geschrieben, die CelikPanel nicht sicher ändern kann. CelikPanel behält sie und ändert nichts. {detail}', // 6a07d069
        'mcfg.sender.confirmAdd': '{value} wird zur Liste hinzugefügt ({action}). Die gesamte Liste wird in Postfix geschrieben.', // a02d024e
        'mcfg.sender.confirmRemove': '{value} wird aus der Liste entfernt. Ist die Liste leer, entfernt CelikPanel seine Tabelle und seine Zeile in Postfix.', // 82d4e7c1
        'mcfg.sender.progress': 'Die Absenderliste wird gespeichert', // 6bc39672
        'mcfg.sender.done': 'Die Absenderliste gilt.', // 081e1f2c
        'mcfg.sender.invalid': 'Prüfen Sie den Eintrag: {detail}', // f883fbe6
        'mcfg.sender.exists': 'Dieser Absender steht bereits auf der Liste. Es wurde nichts geändert.', // 51ed8f04
        'mcfg.sender.full': 'Die Liste ist voll. Entfernen Sie zuerst Einträge.', // da27397d
        'mcfg.settings.lost': 'Der Server hat nicht geantwortet; ob er die Änderung übernommen hat, ist nicht bekannt. Lesen Sie den Status erneut, bevor Sie wieder speichern.', // 8259213c
        'mcfg.settings.busy': 'Auf dem Server läuft gerade eine andere Mail-Änderung. Es wurde nichts geändert; versuchen Sie es in einem Moment erneut.', // 7ae2836e
        'mcfg.settings.failed': 'Der Server hat die Änderung nicht übernommen: {detail}', // dfb0e30f
        'opstep.mailSubaddressing.check': 'Die Einstellung wird geprüft', // 4038f37f
        'opstep.mailSubaddressing.save': 'Die Einstellung wird gespeichert', // 0f8b6ab8
        'opstep.mailSubaddressing.apply': 'Die Einstellung von Postfix wird geschrieben und Postfix wird neu geladen', // 9eb1f279
        'opstep.mailSender.check': 'Der Eintrag wird geprüft', // 804042a1
        'opstep.mailSender.save': 'Die Liste wird gespeichert', // 615a8ade
        'opstep.mailSender.apply': 'Die Absendertabelle von Postfix wird geschrieben und Postfix wird neu geladen', // 9099a430
        'msearch.title': 'Suche in Nachrichten', // 2ca229ff
        'msearch.desc': 'Der Mailserver führt einen Index über den Text aller Nachrichten; so antwortet eine Suche in einem großen Postfach in jedem Mailprogramm und in Webmail sofort. Der Index belegt meist etwa ein Fünftel der Größe des Mailtextes; Mail aus zufälligen Wörtern kann ein Mehrfaches ihrer eigenen Größe belegen. Er zählt nicht zum Größenlimit eines Postfachs, und Anhänge werden nicht gelesen. Wird der Datenträger mit der Mail fast voll (noch 2 GB frei), schaltet CelikPanel die Suche aus und behält die Indexdateien.', // 6c6b4842
        'msearch.reading': 'Die Sucheinstellungen werden gelesen…', // 091b0082
        'msearch.readFailed': 'Die Sucheinstellungen konnten nicht gelesen werden.', // 6232c40f
        'msearch.turnOn': 'Einschalten', // 5a1f096a
        'msearch.turnOff': 'Ausschalten', // 06f0e210
        'msearch.stop': 'Stoppen', // cae7d57b
        'msearch.continue': 'Fortfahren', // 31fbef16
        'msearch.confirmOn': 'CelikPanel schreibt zuerst die Sucheinstellungen des Mailservers in ausgeschalteter Form und installiert dann das Paket des Index, falls es fehlt. Die Installation kann den Mailserver neu starten: Mailprogramme werden für einen Moment getrennt und verbinden sich von selbst wieder. Danach wird die Mail in den Postfächern im Hintergrund indexiert, ein Postfach nach dem anderen, mit der niedrigsten Priorität; die Suche funktioniert inzwischen wie bisher, und sie schaltet sich von selbst ein, wenn alle Postfächer fertig sind. Was sich bei der Suche ändert: Gefunden werden ganze Wörter und ihre Anfänge, auch andere Formen eines Wortes (payment findet auch payments); ein Stück aus der Mitte eines Wortes, zum Beispiel ein Teil einer Bestellnummer, wird nicht mehr gefunden.', // 9d7741ba
        'msearch.confirmOff': 'Die Suche liest dann wieder die Nachrichten selbst; das ist in großen Postfächern langsam, und ein Stück aus der Mitte eines Wortes wird wieder gefunden. Die Indexdateien aller Postfächer werden gelöscht; keine Nachricht wird angerührt. Das Paket bleibt installiert.', // c8aaee73
        'msearch.progressOn': 'Die Suche in Nachrichten wird eingeschaltet', // 9841c1f8
        'msearch.progressOff': 'Die Suche in Nachrichten wird ausgeschaltet', // 3e5381fe
        'msearch.doneOn': 'Die Postfächer werden im Hintergrund vorbereitet. Bis das fertig ist, funktioniert die Suche wie bisher, und dann schaltet sie sich von selbst ein; diese Seite zeigt, wie weit es ist.', // 1c43acb1
        'msearch.doneOff': 'Die Suche in Nachrichten ist ausgeschaltet. Die Indexdateien werden im Hintergrund gelöscht.', // e6c0e1e4
        'msearch.state.unknown': 'Die Sucheinstellungen des Servers konnten gerade nicht gelesen werden. Angezeigt wird, was CelikPanel gespeichert hat; die Seite liest sie von selbst erneut. Es ist nichts zu tun.', // 1a24faa7
        'msearch.state.off': 'Die Suche in Nachrichten ist ausgeschaltet: Bei jeder Suche werden die Nachrichten selbst gelesen, was in großen Postfächern langsam ist. Als Administrator können Sie auf „Einschalten“ klicken: Zuerst werden die Postfächer vorbereitet, dann schaltet sie sich von selbst ein.', // 017c0baf
        'msearch.state.on': 'Die Suche in Nachrichten ist eingeschaltet. Mail, die der Mailserver zustellt, wird bei ihrer ersten Suche indexiert; jedes Postfach wird einmal am Tag und nach jeder Mailkopie erneut durchgesehen. Muss eine Suche länger als zwei Minuten auf den Index eines Postfachs warten (zum Beispiel direkt nach einer großen Kopie), schlägt sie im Mailprogramm fehl, solange die Indexierung läuft: Es ist nichts zu tun, versuchen Sie es etwas später erneut.', // 9da322bc
        'msearch.state.preparing': 'Wird vorbereitet: {done} / {total} Postfächer. Bis das fertig ist, funktioniert die Suche wie bisher (sie liest die Nachrichten); sie schaltet sich von selbst ein, wenn alle Postfächer fertig sind. Es ist nichts zu tun.', // 7911a385
        'msearch.state.preparingNow': 'Wird vorbereitet: {done} / {total} Postfächer; jetzt: {current}. Bis das fertig ist, funktioniert die Suche wie bisher (sie liest die Nachrichten); sie schaltet sich von selbst ein, wenn alle Postfächer fertig sind. Es ist nichts zu tun.', // 8fdd264f
        'msearch.state.looking': 'Die Suche in Nachrichten ist eingeschaltet. Neue Mail wird indexiert: {done} / {total} Postfächer durchgesehen. Es ist nichts zu tun.', // 07859503
        'msearch.state.stopped': 'Die Vorbereitung wartet, weil auf „Stoppen“ geklickt wurde: {done} / {total} Postfächer sind fertig, und das bleibt so. Die Suche funktioniert wie bisher. Klicken Sie als Administrator auf „Fortfahren“, um dort weiterzumachen.', // e02eb18f
        'msearch.state.stoppedOn': 'Die Suche in Nachrichten ist eingeschaltet; das Indexieren neuer Mail wartet, weil auf „Stoppen“ geklickt wurde ({done} / {total} Postfächer durchgesehen). Neue Mail wird weiterhin bei ihrer ersten Suche indexiert. Klicken Sie als Administrator auf „Fortfahren“, um weiterzumachen.', // 248d3094
        'msearch.state.disk': 'Der Datenträger mit der Mail ist fast voll ({free} GB frei; der Index braucht mindestens 2 GB freien Platz); deshalb wurde die Suche in Nachrichten ausgeschaltet und das Indexieren gestoppt; die Indexdateien bleiben erhalten. Die Mail selbst ist nicht betroffen: Nachrichten kommen an und werden gelesen wie bisher, und die Suche liest die Nachrichten. Geben Sie als Administrator Speicherplatz auf diesem Datenträger frei und klicken Sie dann auf „Fortfahren“; sie schaltet sich nicht von selbst ein.', // a977277e
        'msearch.state.notManaged': 'Das Indexieren wartet, weil die Sucheinstellungen des Mailservers nicht mehr die eigenen von CelikPanel sind (sie wurden auf dem Server geändert oder entfernt). Die Mail funktioniert wie bisher. Klicken Sie als Administrator auf „Ausschalten“ und dann auf „Einschalten“, damit CelikPanel sie neu schreibt.', // a287307e
        'msearch.state.notSwitched': 'Alle Postfächer wurden vorbereitet, aber die Suche konnte nicht eingeschaltet werden: {detail} Die Einstellungen bleiben ausgeschaltet, und die Mail funktioniert wie bisher. Der Serveradministrator liest das Protokoll des Mailservers; klicken Sie dann auf „Fortfahren“, um es erneut zu versuchen.', // c06f3036
        'msearch.state.held': 'Das Indexieren wartet: {done} / {total} Postfächer sind fertig. {detail} Die Mail funktioniert wie bisher. Klicken Sie als Administrator auf „Fortfahren“, um weiterzumachen.', // c84420de
        'msearch.state.wishOn': 'In CelikPanel ist sie eingeschaltet, aber nach den Einstellungen des Mailservers ist sie es nicht. {detail} Die Mail funktioniert wie bisher. Klicken Sie als Administrator auf „Ausschalten“ und dann auf „Einschalten“, damit CelikPanel sie neu schreibt.', // 5d4b6a5c
        'msearch.state.outside': 'Der Mailserver sucht bereits über einen Index, nach Einstellungen, die CelikPanel nicht geschrieben hat. {detail} Die Mail funktioniert. Wenn Sie die Limits von CelikPanel wollen, klicken Sie auf „Einschalten“: CelikPanel schreibt seine Einstellungen nach diesen und bereitet zuerst die Postfächer vor.', // 0b41eed6
        'msearch.state.removing': 'Die Suche in Nachrichten ist ausgeschaltet. Die Indexdateien werden gelöscht: {done} / {total} Postfächer. Keine Nachricht wird angerührt. Es ist nichts zu tun.', // 48aedc8f
        'msearch.state.removeHeld': 'Das Löschen der Indexdateien wartet: {done} / {total} Postfächer sind fertig. Klicken Sie als Administrator auf „Fortfahren“, um weiterzumachen.', // 182e3c0a
        'msearch.state.failed': '{failed} Postfächer konnten in diesem Durchlauf nicht indexiert werden: {detail} Andere Postfächer sind nicht betroffen. Bis die Suche eingeschaltet ist, liest sie in diesen Postfächern wie bisher die Nachrichten; ist sie eingeschaltet, kann eine Suche in einem davon für den eigenen Benutzer fehlschlagen, während der Mailserver dieses Postfach indexiert; etwas später funktioniert sie. Bei der nächsten täglichen Durchsicht wird es erneut versucht; bleibt die Zahl gleich, liest der Serveradministrator das Protokoll des Mailservers.', // 429bb074
        'msearch.state.askedAgain': 'Der Server hat zu dem Postfach, das gerade indexiert wird, nicht geantwortet; er wird in einer Minute erneut gefragt. Es ist nichts zu tun.', // 013463f0
        'msearch.hold.unchanged': 'Es wurde nichts geändert: Der Status hatte sich inzwischen bereits geändert. Die Seite zeigt den aktuellen Status.', // 6efefe7b
        'msearch.hold.stopUnknown': 'Der Durchlauf wartet, aber der Server hat die Anforderung zum Stoppen nicht beantwortet; CelikPanel sendet sie innerhalb einer Minute erneut. Es ist nichts zu tun.', // ff2a3deb
        'msearch.code.noMailStore': 'Auf diesem Server gibt es keine von CelikPanel verwalteten Postfächer; deshalb gibt es nichts zu indexieren. Installieren Sie als Administrator zuerst den Mailserver unter „Komponenten“.', // c0c4337b
        'msearch.code.oldMailStore': 'Der Mailserver dieses Servers ({store}) kann diesen Index nicht führen; Dovecot 2.4 kann es. Die Suche liest die Nachrichten, was in großen Postfächern langsam ist; die Mail funktioniert. Es ist nichts zu tun; der Index wird auf einem System mit Dovecot 2.4 möglich.', // 937aef10
        'msearch.code.noPackage': 'Die Paketquellen dieses Systems bieten kein Paket für den Suchindex an; deshalb wurde nichts geändert, und die Mail funktioniert wie bisher. Unter Ubuntu ist das Paket im Bereich „universe“ der Quellen: Der Serveradministrator schaltet diesen Bereich ein (sudo add-apt-repository universe); klicken Sie dann erneut auf „Einschalten“.', // 3b3dbae3
        'msearch.code.updateFirst': 'Das Paket des Suchindex wird in einer anderen Version angeboten als das des Mailservers, und seine Installation würde auch den Mailserver ändern; deshalb wurde nichts geändert. Installieren Sie als Administrator zuerst die ausstehenden Aktualisierungen des Servers („Systemaktualisierungen“) und klicken Sie dann erneut auf „Einschalten“.', // d2eb2548
        'msearch.code.edited': 'Die Datei mit den Sucheinstellungen wurde auf dem Server geändert; deshalb behält CelikPanel sie und ändert nichts. {detail}', // 57ca3bd9
        'msearch.code.busy': 'Auf dem Server läuft gerade eine andere Mail-Änderung; deshalb wurde nichts geändert. Klicken Sie als Administrator in einem Moment erneut auf die Schaltfläche.', // 56feda07
        'msearch.code.installFailed': 'Das Paket des Suchindex konnte nicht installiert werden; deshalb wurde sonst nichts geändert, und die Mail funktioniert wie bisher. Klicken Sie als Administrator auf „Einschalten“, um es erneut zu versuchen; schlägt es wieder fehl, prüfen Sie die Paketverwaltung auf der Seite „Systemaktualisierungen“. Einzelheiten: {detail}', // 88e974c5
        'msearch.code.refused': 'Der Mailserver hat die Sucheinstellungen abgelehnt; deshalb wurde die vorherige Datei zurückgelegt, und die Mail funktioniert wie bisher. Der Serveradministrator prüft die Version des Mailservers (eine neuere kennt eine Einstellung möglicherweise nicht) und sein Protokoll; klicken Sie dann erneut auf die Schaltfläche. Einzelheiten: {detail}', // 7fdc83d4
        'msearch.code.reload': 'Die Sucheinstellungen wurden geschrieben und geprüft, aber der Mailserver hat sie noch nicht übernommen. Der Serveradministrator lädt ihn neu und liest sein Protokoll; die Seite zeigt das Ergebnis dann von selbst. Einzelheiten: {detail}', // 9c72ca25
        'msearch.code.storeStopped': 'Das Paket des Suchindex wurde installiert, aber der Mailserver läuft jetzt nicht; bis er läuft, wird keine Mail in die Postfächer zugestellt. Der Serveradministrator startet ihn und liest sein Protokoll; klicken Sie dann erneut auf „Einschalten“. Einzelheiten: {detail}', // f863b3a2
        'msearch.code.storeCheckFailed': 'Das Paket des Suchindex wurde installiert, aber die eigene Prüfung der Einstellungen des Mailservers schlägt jetzt fehl; deshalb läuft der Mailserver möglicherweise nicht. Bis er läuft, wird keine Mail in die Postfächer zugestellt. Der Serveradministrator führt die Konfigurationsprüfung des Mailservers aus (sudo doveconf -n), korrigiert, was sie nennt, und startet den Mailserver (sudo systemctl start dovecot); klicken Sie dann erneut auf „Einschalten“. Einzelheiten: {detail}', // 9dbc1bef
        'msearch.code.diskLow': 'Der Datenträger mit der Mail ist fast voll ({free} GB frei; der Index braucht mindestens 2 GB freien Platz); deshalb wurde nichts geändert. Die Mail selbst ist nicht betroffen. Geben Sie als Administrator Speicherplatz auf diesem Datenträger frei und klicken Sie dann erneut auf die Schaltfläche.', // bfac52df
        'msearch.code.notManaged': 'Die Sucheinstellungen des Mailservers sind nicht mehr die eigenen von CelikPanel; deshalb wird kein Postfach indexiert. Die Mail funktioniert wie bisher. Klicken Sie als Administrator auf „Ausschalten“ und dann auf „Einschalten“, damit CelikPanel sie neu schreibt.', // b72b5978
        'msearch.code.lost': 'Der Server hat nicht geantwortet; ob er die Änderung übernommen hat, ist nicht bekannt. Die Seite liest den Status von selbst erneut; sehen Sie als Administrator nach, bevor Sie noch einmal klicken.', // c1fa40d8
        'msearch.code.unreadable': 'Die Sucheinstellungen des Servers konnten nicht gelesen werden; deshalb wurde nichts geändert. Versuchen Sie es als Administrator in einem Moment erneut.', // 2ea04d4e
        'msearch.code.failed': 'Der Server hat die Änderung nicht übernommen; die Mail funktioniert also wie bisher. Klicken Sie als Administrator erneut auf die Schaltfläche; schlägt es wieder fehl, liest der Serveradministrator das Protokoll des Mailservers. Einzelheiten: {detail}', // 44aa8729
        'opstep.mailSearchOn.check': 'Der Mailserver und der freie Speicherplatz werden geprüft', // 9430e3cd
        'opstep.mailSearchOn.settings': 'Die Sucheinstellungen des Mailservers werden in ausgeschalteter Form geschrieben', // 53830f49
        'opstep.mailSearchOn.package': 'Das Paket des Suchindex wird installiert, falls es fehlt (der Mailserver startet möglicherweise kurz neu)', // ff98f7ef
        'opstep.mailSearchOn.mailboxes': 'Die Vorbereitung der Postfächer im Hintergrund wird gestartet', // a77c4b0f
        'opstep.mailSearchOff.check': 'Der Mailserver wird geprüft', // ca0921c8
        'opstep.mailSearchOff.stop': 'Das gerade laufende Indexieren eines Postfachs wird gestoppt', // 7334699a
        'opstep.mailSearchOff.settings': 'Die Sucheinstellungen des Mailservers werden geschrieben und der Mailserver wird neu geladen', // a3d0c0bf
        'opstep.mailSearchOff.mailboxes': 'Das Löschen der Indexdateien im Hintergrund wird gestartet', // 9df4e7fd
    },
    mailCopy: {
        'mcopy.open': 'Mail von einem anderen Server kopieren…', // 083540df
        'mcopy.openHint': 'Postfächer müssen nicht vorher erstellt werden: Das Kopierwerkzeug erstellt diejenigen, die es hier nicht gibt.', // 37b58bee
        'mcopy.title': 'Mail von einem anderen Server kopieren', // fac8cbdd
        'mcopy.intro': 'Die Nachrichten der Postfächer bei Ihrem alten Anbieter werden in die Postfächer mit denselben Adressen hier kopiert. Kopieren Sie einmal, bevor Sie das DNS der Domain auf diesen Server umstellen, und einige Tage danach noch einmal.', // e4f60baf
        'mcopy.step.server': 'Der alte Server', // 3d01d03f
        'mcopy.step.mailboxes': 'Die Postfächer', // 138bb23b
        'mcopy.host': 'Name des Mailservers beim alten Anbieter', // 8126fd18
        'mcopy.hostHint': 'So, wie ihn der alte Anbieter in seinen Maileinstellungen und seinem Zertifikat nennt, zum Beispiel imap.example.com. Verwendet wird Port 993 (IMAP über TLS).', // 9cae1bd5
        'mcopy.next': 'Weiter', // 1ff57a29
        'mcopy.back': 'Zurück', // 76900f1b
        'mcopy.close': 'Schließen', // 7d9eb7ac
        'mcopy.address': 'Adresse', // 56ef8f20
        'mcopy.oldPassword': 'Passwort auf dem alten Server', // 7720022d
        'mcopy.otherUser': 'Anderer Benutzername', // 9c613cdb
        'mcopy.oldUser': 'Benutzername auf dem alten Server', // 40e7cbc9
        'mcopy.addMailbox': 'Postfach hinzufügen', // a63ff67d
        'mcopy.newLocal': 'Neue Adresse', // b71b5df4
        'mcopy.remove': 'Diese Zeile entfernen', // 2f671c84
        'mcopy.paste': 'Zeilen einfügen', // 25313c8c
        'mcopy.pasteHint': 'Ein Postfach pro Zeile: die Adresse, ein Leerzeichen, das Passwort auf dem alten Server. Der eingefügte Text wird nicht aufbewahrt.', // 77f770db
        'mcopy.pasteApply': 'Ausfüllen', // cd8a65c3
        'mcopy.pasteDone': 'Ausgefüllte Zeilen: {n}.', // 0062b439
        'mcopy.pasteSkipped': 'Ausgelassene Zeilen: {n}. Sie enthalten keine Adresse von {domain} mit einem Passwort.', // 373e70b4
        'mcopy.newPassword': 'Neues Passwort für das Postfach hier', // 173a2c35
        'mcopy.newPasswordWhy': 'Das alte Passwort erfüllt die Passwortregel dieses Servers nicht; deshalb erhält das neue Postfach dieses Passwort. Das alte wird nur zum Lesen des alten Servers verwendet.', // aa1da364
        'mcopy.check': 'Prüfen', // 9d60841e
        'mcopy.checking': 'Wird geprüft…', // ec963ffc
        'mcopy.checkFirst': 'Prüfen Sie zuerst die Postfächer: Kopiert werden nur diejenigen, die die Prüfung bestehen und hineinpassen.', // ca8dacb1
        'mcopy.result.ok': 'Angemeldet. Auf dem alten Server: {folders} Ordner, {messages} Nachrichten, {size}.', // 95858d5b
        'mcopy.result.fits': 'Passt in dieses Postfach ({free} Platz).', // 6fdb62a5
        'mcopy.result.fitsNew': 'Passt in das neue Postfach ({limit}).', // 8d2308b5
        'mcopy.result.fitsNewNoLimit': 'Passt in das neue Postfach (kein Limit; auf dem Datenträger des Servers ist Platz für {free}).', // c6274279
        'mcopy.result.diskSmall': 'Passt nicht auf den Datenträger des Servers: Zu kopieren sind {need}, der Datenträger kann {room} aufnehmen (ein voller Datenträger hält die Mail aller Domains an; deshalb bleiben immer 2 GB frei). Der Serveradministrator gibt Speicherplatz auf dem Datenträger frei, oder die Mail wird für weniger Postfächer kopiert; prüfen Sie dann erneut.', // bccc89b9
        'mcopy.diskSum': 'Zusammen passen die Postfächer nicht auf den Datenträger des Servers: Zu kopieren sind insgesamt {need}, der Datenträger kann {room} aufnehmen. Der Serveradministrator gibt Speicherplatz auf dem Datenträger frei, oder Sie kopieren weniger Postfächer (leeren Sie in einigen Zeilen das alte Passwort).', // 7aa6b24a
        'mcopy.result.twice': 'Dieses Postfach enthält bereits Mail. Mail, die auf anderem Weg hineingekommen ist (nicht von diesem Werkzeug kopiert), wird nicht erkannt und kann doppelt erscheinen.', // 464eb746
        'mcopy.result.again': 'Bereits kopiert: Beim erneuten Kopieren werden auch hier die Nachrichten gelöscht, die seit der letzten Kopie auf dem alten Server gelöscht wurden. Sie bestätigen das, bevor es beginnt.', // 5a7fdda8
        'mcopy.result.tooSmall': 'Passt nicht: Zu kopieren sind {need}, Platz ist für {free} (ein Teil bleibt frei, damit weiterhin neue Mail angenommen wird). Erhöhen Sie die Größe dieses Postfachs und prüfen Sie dann erneut.', // 1e81b280
        'mcopy.result.tooSmallNew': 'Passt nicht: Zu kopieren sind {need} in ein Postfach mit {limit}. Wählen Sie eine höhere Größe und prüfen Sie dann erneut.', // 14e7c00c
        'mcopy.size': 'Maximale Größe hier', // 498a4b67
        'mcopy.willCreate': 'Diese Postfächer werden hier zuerst erstellt, mit der angezeigten Größe: {list}.', // 3ebb15ec
        'mcopy.promise.title': 'Bevor Sie beginnen', // 74e492d5
        'mcopy.promise.old': 'Auf dem alten Server wird nichts gelöscht oder geändert: Er wird nur gelesen. Nachrichten werden dort nicht einmal als gelesen markiert.', // 72de0c53
        'mcopy.promise.here': 'Die erste Kopie eines Postfachs löscht hier nichts. Mail, die bereits darin ist, bleibt.', // ef7f44fa
        'mcopy.promise.again': 'Eine zweite Kopie kopiert nur, was auf dem alten Server neu ist. Mail, die dieses Werkzeug schon kopiert hat, wird nicht noch einmal kopiert.', // dd2479f4
        'mcopy.promise.update': 'Beim erneuten Kopieren wird ein Postfach auch an das alte angeglichen: Nachrichten, die seit der letzten Kopie auf dem alten Server gelöscht wurden, werden auch hier gelöscht. Mail, die direkt hier angekommen ist, und was Sie hier getan haben (gelesen, abgelegt, gelöscht), bleiben unverändert.', // bc06a548
        'mcopy.promise.deleted': 'Eine Nachricht, die Sie hier zwischen zwei Kopien löschen, bleibt normalerweise gelöscht. Sie kann zurückkommen, wenn hier ein ganzer Ordner geleert wurde.', // f40cf483
        'mcopy.promise.password': 'Die Passwörter werden nur für diese Kopie verwendet und nicht gespeichert.', // 243e65c4
        'mcopy.confirm.title': 'Erneut kopieren?', // c1f9c52d
        'mcopy.confirm.list': 'Diese Postfächer wurden bereits kopiert: {list}.', // 96537d20
        'mcopy.confirm.lost': 'Nachrichten, die seit der letzten Kopie auf dem alten Server gelöscht wurden, werden auch hier gelöscht.', // 6ebf7d97
        'mcopy.confirm.kept': 'Mail, die direkt hier angekommen ist, und was Sie hier getan haben (gelesen, abgelegt, gelöscht), bleiben unverändert. Auf dem alten Server wird nichts geändert.', // 7750fac8
        'mcopy.confirm.warn': 'Leeren Sie das alte Postfach nicht, nur weil es kopiert ist, solange die letzte Kopie nicht fertig ist: Beim erneuten Kopieren würden diese Nachrichten auch hier gelöscht.', // 324ecd2d
        'mcopy.confirm.yes': 'Ich habe verstanden, erneut kopieren', // b8d52376
        'mcopy.confirm.no': 'Abbrechen', // 19766ed6
        'mcopy.start': 'Kopieren starten', // bf4be7a1
        'mcopy.starting': 'Wird gestartet…', // bbe5fc3b
        'mcopy.creating': '{address} wird erstellt…', // 3969adfa
        'mcopy.createFailed': '{address} konnte hier nicht erstellt werden; deshalb wird diese Mail nicht kopiert. {reason}', // 8472c8fe
        'mcopy.startFailed': 'Das Kopieren konnte nicht gestartet werden. Es wurde nichts geändert.', // db9016db
        'mcopy.started': 'Das Kopieren hat begonnen. Sie können dieses Fenster oder den Browser schließen: Es geht weiter, und diese Seite zeigt, wie weit es ist.', // 4218361c
        'mcopy.line.title': 'Von {host} kopierte Mail', // b4510b97
        'mcopy.line.running': 'Mail wird von {host} kopiert', // dba6db2d
        'mcopy.stop': 'Stoppen', // cae7d57b
        'mcopy.stopping': 'Wird gestoppt…', // bbe85741
        'mcopy.stopNothing': 'Es hat nichts gewartet und nichts wurde kopiert; deshalb wurde nichts gestoppt.', // 9a85cbe8
        'mcopy.again': 'Erneut kopieren', // cff9eb84
        'mcopy.state.waiting': 'Wartet, bis es an der Reihe ist (es werden immer zwei Postfächer gleichzeitig kopiert).', // 76afd4ea
        'mcopy.state.copying': 'Wird kopiert: Ordner {folder} von {folders}, bisher {messages} von {total} Nachrichten.', // 3eac8e16
        'mcopy.state.copyingStart': 'Wird kopiert: Der alte Server wird gelesen…', // a709adfe
        'mcopy.state.copyingRead': 'Wird kopiert: Ordner {folder} von {folders}, bisher {messages} von {total} Nachrichten, {read} vom alten Server gelesen.', // 8456cd67
        'mcopy.state.headers': 'Zuerst werden die Kopfzeilen der Nachrichten gelesen: Bei einem großen Postfach dauert das lange, und der Nachrichtenzähler beginnt erst danach. Sie müssen nichts tun.', // 32c7efc2
        'mcopy.state.done': 'Am {day} von {host} kopiert: Alle {n} Nachrichten, die das alte Postfach zu Beginn des Kopierens enthielt, sind hier, außer denen, die hier nach einer früheren Kopie gelöscht wurden. Kopieren Sie später erneut, um Mail zu holen, die seitdem dort angekommen ist.', // 4713a520
        'mcopy.state.doneNothing': 'Am {day} von {host} kopiert: Das alte Postfach enthält keine Nachrichten.', // b197b879
        'mcopy.kind.verified_failure': 'Fehlgeschlagen', // 031a8f0f
        'mcopy.kind.prerequisite': 'Zuerst ist etwas nötig', // c5e73208
        'mcopy.kind.unknown': 'Ergebnis nicht bekannt', // bbedb0a3
        'mcopy.kind.stopped': 'Angehalten', // 1a4f630a
        'mcopy.who.you': 'Wer handelt: Sie.', // 5a6b6bc5
        'mcopy.who.oldProvider': 'Wer handelt: Sie, zusammen mit Ihrem alten Anbieter.', // 40014f97
        'mcopy.who.admin': 'Wer handelt: der Serveradministrator.', // 95996320
        'mcopy.code.HOST_INVALID': 'Das ist kein Servername. Geben Sie den Namen des Mailservers beim alten Anbieter ein, zum Beispiel imap.example.com.', // ba09d45b
        'mcopy.code.NAME_NOT_FOUND': 'Den Namen {host} gibt es im DNS nicht. Prüfen Sie die Schreibweise in den Maileinstellungen Ihres alten Anbieters und prüfen Sie dann erneut.', // c9c52066
        'mcopy.code.ADDRESS_NOT_ALLOWED': '{host} zeigt auf eine private Adresse oder auf diesen Server; deshalb wird keine Verbindung aufgebaut. Verwenden Sie den öffentlichen Namen des Mailservers beim alten Anbieter.', // 0d77e9ab
        'mcopy.code.PORT_CLOSED': 'Auf Port 993 von {host} antwortet nichts. Prüfen Sie den Namen; ist er richtig, fragen Sie den alten Anbieter, ob IMAP über TLS (993) offen ist.', // cbb933ed
        'mcopy.code.CERTIFICATE_MISMATCH': 'Das Zertifikat auf {host} gilt für andere Namen: {names}. Geben Sie stattdessen einen dieser Namen ein und prüfen Sie dann erneut.', // 8b7891ec
        'mcopy.code.CERTIFICATE_EXPIRED': 'Das Zertifikat von {host} ist abgelaufen. Der alte Anbieter erneuert es; bis dahin kann die Mail nicht sicher gelesen werden.', // e135043e
        'mcopy.code.CERTIFICATE_NOT_TRUSTED': 'Das Zertifikat von {host} ist selbstsigniert oder nicht von einem vertrauenswürdigen Aussteller; deshalb konnte die Verbindung nicht geprüft werden. Fragen Sie den alten Anbieter nach einem Servernamen mit gültigem Zertifikat.', // de9689de
        'mcopy.code.TLS_FAILED': 'Port 993 von {host} spricht kein TLS. Fragen Sie den alten Anbieter nach dem Namen seines Servers für IMAP über TLS.', // c5e3b2d9
        'mcopy.code.NOT_IMAP': 'Der Server unter {host} hat nicht wie ein Mailserver (IMAP) geantwortet. Prüfen Sie den Namen.', // 4715488c
        'mcopy.code.SIGN_IN_REFUSED': 'Der alte Server hat diesen Benutzernamen oder dieses Passwort abgelehnt. Geben Sie das Passwort erneut ein (oder unter „Anderer Benutzername“ den Benutzernamen, den der alte Anbieter verwendet) und prüfen Sie dann erneut.', // 35b5402c
        'mcopy.code.SIGN_IN_UNAVAILABLE': 'Der alte Server konnte die Anmeldung gerade nicht prüfen. Prüfen Sie in einigen Minuten erneut.', // b11906b1
        'mcopy.code.MAILBOX_TOO_SMALL': 'Dieses Postfach ist fast voll; deshalb wurde das Kopieren unterhalb seines Größenlimits beendet: Ist es voll, würde neue Mail abgewiesen. Bereits kopierte Mail bleibt. Erhöhen Sie seine Größe und kopieren Sie dann erneut.', // 16ad134e
        'mcopy.code.MAIL_STORE_UNSUPPORTED': 'Der Mailspeicher dieses Servers kann keine Kopie von einem anderen Server empfangen. Der Serveradministrator liest den Grund im Journal des Agents.', // 409cbb95
        'mcopy.code.MAILBOX_UNKNOWN': 'Das Postfach ist nicht im Mailspeicher dieses Servers. Der Serveradministrator prüft die Liste der Postfächer.', // 7f7a0125
        'mcopy.code.FOLDER_LAYOUT_UNSUPPORTED': 'Ein Ordner auf dem alten Server hat einen Namen, den diese Kopie nicht behalten kann. Klicken Sie auf „Erneut kopieren“ und dann auf „Prüfen“: Die Prüfung nennt den Ordner.', // f8301d87
        'mcopy.code.FOLDER_LAYOUT_UNSUPPORTED.folder': 'Der Ordner „{folder}“ auf dem alten Server hat einen Namen, den diese Kopie nicht behalten kann (ein Steuerzeichen, oder ein „.“, während jener Server Ordner mit „/“ trennt). Benennen Sie ihn auf dem alten Server um und prüfen Sie dann erneut.', // fa3eb0f7
        'mcopy.code.ALREADY_COPYING': 'Dieses Postfach wird bereits kopiert. Warten Sie, bis diese Kopie fertig ist.', // 88d15549
        'mcopy.code.INTERRUPTED': 'Das Kopieren wurde unterbrochen: Dieser Server oder sein Agent wurde neu gestartet oder war eine Zeit lang nicht erreichbar. Bereits kopierte Mail bleibt. Kopieren Sie erneut; Mail, die dieses Werkzeug schon kopiert hat, wird nicht noch einmal kopiert.', // 68dcb449
        'mcopy.code.TIME_LIMIT': 'Das Kopieren lief sechs Stunden und wurde beendet. Bereits kopierte Mail bleibt. Kopieren Sie erneut; Mail, die dieses Werkzeug schon kopiert hat, wird nicht noch einmal kopiert.', // f19f4e94
        'mcopy.code.OLD_SERVER_LOST': 'Der alte Server hat die Verbindung geschlossen. Bereits kopierte Mail bleibt. Kopieren Sie erneut; Mail, die dieses Werkzeug schon kopiert hat, wird nicht noch einmal kopiert.', // cfe7f309
        'mcopy.code.COMMAND_REFUSED': 'Das Kopieren wurde beendet, weil ein Befehl den alten Server geändert hätte; er wurde nicht gesendet. Dort wurde nichts geändert. Starten Sie erneut; wiederholt es sich, meldet es der Serveradministrator.', // 3c5539dc
        'mcopy.code.COPY_FAILED': 'Das Kopieren endete mit einem Fehler. Bereits kopierte Mail bleibt. Kopieren Sie erneut; Mail, die dieses Werkzeug schon kopiert hat, wird nicht noch einmal kopiert. Wiederholt es sich, liest der Serveradministrator den Grund im Journal des Agents.', // 5c35d526
        'mcopy.code.STOPPED_BY_PERSON': 'Sie haben es gestoppt. Bereits kopierte Mail bleibt. Kopieren Sie erneut, um den Rest zu kopieren.', // e864994d
        'mcopy.code.AGENT_UNREACHABLE': 'Der Agent des Servers konnte nicht gefragt werden. Prüfen Sie in einer Minute erneut.', // a8932619
        'mcopy.code.MAILBOX_SIZE_UNREADABLE': 'Die Größe oder das Größenlimit dieses Postfachs konnte hier nicht gelesen werden; deshalb hat das Kopieren nicht begonnen oder wurde beendet (sonst könnte das Postfach voll werden). Bereits kopierte Mail bleibt. Der Serveradministrator prüft den Mailserver; kopieren Sie dann erneut.', // 14a4d9d9
        'mcopy.code.DISK_NEARLY_FULL': 'Der Datenträger dieses Servers kann diese Kopie nicht aufnehmen oder ist fast voll: Beim Kopieren bleiben immer 2 GB frei, damit die Mail aller Domains weiter funktioniert. Bereits kopierte Mail bleibt. Der Serveradministrator gibt Speicherplatz auf dem Datenträger frei, oder Sie kopieren weniger Postfächer; kopieren Sie dann erneut.', // a9d39491
        'mcopy.code.SERVER_BUSY': 'Dieser Server prüft gerade viele Postfächer. Prüfen Sie in einer Minute erneut.', // 1c2521ca
        'mcopy.code.OLD_CHANGED_DURING_COPY': 'Während des Kopierens ist auf dem alten Server Mail angekommen, die möglicherweise noch nicht hier ist: Kopieren Sie später erneut, um auch sie zu kopieren.', // b0b922e6
        'mcopy.code.COPY_AGAIN_NOT_CONFIRMED': 'Dieses Postfach wurde bereits kopiert, und das erneute Kopieren (das auch hier löscht, was seitdem auf dem alten Server gelöscht wurde) wurde nicht bestätigt; deshalb hat es nicht begonnen. Klicken Sie auf „Erneut kopieren“, prüfen, starten und bestätigen Sie.', // 6a4f9990
        'mcopy.code.MAIL_COPY_SIGN_IN_LIMIT': 'Der alte Server hat in den letzten Minuten zu viele Anmeldungen abgelehnt; deshalb wird ihm vorerst nichts mehr gesendet. Prüfen Sie die Passwörter und versuchen Sie es in {minutes} Minuten erneut.', // d32bdf07
        'mcopy.code.MAIL_COPY_CHECK_FIRST': 'In den letzten Minuten wurden zu viele Anmeldungen ohne Prüfung an den alten Server gesendet; deshalb hat dieses Postfach nicht begonnen. Klicken Sie auf „Erneut kopieren“, prüfen Sie es und starten Sie dann.', // f01be8e3
        'mcopy.code.MAIL_COPY_ADDRESS_INVALID': 'Das ist keine gültige Adresse dieser Domain. Prüfen Sie den Namen vor dem @.', // 784bf8fb
        'mcopy.code.MAIL_COPY_SIZE_INVALID': 'Diese Größe kann nicht verwendet werden. Geben Sie eine Größe in GB ein, die Ihr Tarif erlaubt, oder wählen Sie „Kein Limit“.', // b26b3607
        'mcopy.code.MAIL_COPY_SIGN_IN_INVALID': 'Der Benutzername oder das Passwort auf dem alten Server ist leer, zu lang oder enthält ein Zeichen, das nicht gesendet werden kann. Geben Sie es erneut ein und prüfen Sie dann erneut.', // ce3e01ca
        'mcopy.code.MAIL_COPY_LINES_INVALID': 'Die Liste der Postfächer wurde nicht angenommen: höchstens 200 Postfächer dieser Domain, jedes einmal. Schließen Sie dieses Fenster, öffnen Sie es wieder und prüfen Sie erneut.', // b8498b3d
        'mcopy.code.MAIL_COPY_REQUEST_INVALID': 'Die Anforderung wurde nicht angenommen. Laden Sie die Seite neu und versuchen Sie es dann erneut.', // 7728be89
        'mcopy.code.other': 'Die Prüfung ist aus einem Grund fehlgeschlagen, für den diese Seite keine Worte hat. Prüfen Sie erneut; wiederholt es sich, liest der Serveradministrator den Grund im Protokoll des Panels.', // 92f9ec53
        'mcopy.problem.other': 'Der Server hat die Anforderung abgelehnt. Laden Sie die Seite neu und versuchen Sie es dann erneut.', // c92f7576
        'mcopy.readFailed': 'Die letzte Kopie konnte nicht gelesen werden. Das bedeutet nicht, dass es keine gibt.', // 284a6eb3
    },
    mailNights: {
        'mnight.sameDisk': 'Diese Mail wird nur auf diesem Server aufbewahrt. Eine gelöschte Nachricht kann zurückgeholt werden, aber wenn der Datenträger des Servers verloren geht, gehen die Mail und diese Kopien zusammen verloren.', // 89fa1166
        'mnight.sameDiskServer': 'Für den ganzen Server ist keine entfernte Kopie eingerichtet. Sendet eine Domain ihre eigene Mail nicht an einen entfernten Ort, sind ihre Mail und diese Kopien nur auf diesem Server: Geht der Datenträger des Servers verloren, gehen sie zusammen verloren.', // 2a2b0dd9
        'mnight.intro': 'Jedes Postfach wird einmal pro Nacht von selbst kopiert. Die letzten {n} Nächte werden aufbewahrt; ältere werden von selbst gelöscht. Die Kopien zählen nicht zum Speicherplatz des Tarifs.', // 27808530
        'mnight.next': 'Nächste Nacht: {date}.', // 054196ae
        'mnight.runningNow': 'Die Kopien dieser Nacht werden gerade erstellt.', // d8862a9d
        'mnight.reading': 'Die Mail-Sicherungen werden gelesen…', // abe7c918
        'mnight.unread': 'Die Mail-Sicherungen konnten nicht gelesen werden. Es wurde nichts geändert; die nächtlichen Kopien laufen von selbst weiter.', // 98c8d43c
        'mnight.empty': 'Diese Domain hat noch kein Postfach', // 411418ed
        'mnight.emptyHint': 'Ein unter „Konten“ erstelltes Postfach wird ab der nächsten Nacht kopiert.', // 2efbfdf6
        'mnight.now': 'Jetzt sichern', // 02a2840b
        'mnight.nowHint': 'Kopiert jedes Postfach dieser Domain noch einmal, eines nach dem anderen. Mail kommt währenddessen weiter an.', // 6b5856bb
        'mnight.queued': 'Die Postfächer warten, bis sie an der Reihe sind; diese Seite aktualisiert sich von selbst.', // c513063e
        'mnight.queuedSome': 'Eingereiht: {n}. Ausgelassen, weil diese Schaltfläche für sie innerhalb der letzten Stunde angeklickt wurde: {just}.', // 43bf5330
        'mnight.again': 'Diese Schaltfläche wurde innerhalb der letzten Stunde für alle Postfächer angeklickt. Nach {date} kann sie wieder angeklickt werden.', // 323d01dc
        'mnight.nowFailed': 'Die Kopien wurden nicht gestartet.', // 7af82e60
        'mnight.working': 'Wird kopiert: {n} wartend oder in Arbeit. Diese Seite aktualisiert sich von selbst; Sie können sie verlassen.', // b4d2cdac
        'mnight.copies': 'Aufbewahrte Kopien: {n}; neueste {newest}, älteste {oldest}', // 6fd6c92e
        'mnight.copiesOne': 'Aufbewahrte Kopien: 1, vom {newest}', // 24b8a4f6
        'mnight.noCopies': 'Noch keine Kopie', // e32f2e07
        'mnight.holds': 'Nachrichten in der neuesten: {messages}. Die Kopien selbst belegen {size}.', // a765c757
        'mnight.holdsUnknown': 'Nachrichten in der neuesten: {messages}. Wie viel die Kopien belegen, ist noch nicht bekannt.', // cc110c78
        'mnight.sizeWhy': 'Eine Nachricht, die noch im Postfach ist, belegt keinen doppelten Platz. Der Platz einer gelöschten Nachricht wird erst frei, wenn die letzte Kopie, die sie enthält, gelöscht wird.', // 313f01c5
        'mnight.leftOut': '{n} Einträge, die keine Nachrichten dieses Postfachs sind (Links oder Dateien eines anderen Eigentümers), sind nicht in der Kopie.', // 3c65cd43
        'mnight.webmailFailed': 'Die Webmail-Kontakte und -Einstellungen konnten für die neueste Kopie nicht gelesen werden; die Nachrichten sind darin.', // 311f1276
        'mnight.state.copying': 'Wird kopiert', // d7dc6a2f
        'mnight.state.queued': 'Wartet, bis es an der Reihe ist', // b18f18b6
        'mnight.state.done': 'Kopiert', // 8d525e5f
        'mnight.state.none': 'Noch nicht kopiert', // 930155d9
        'mnight.state.failed': 'Letzte Kopie fehlgeschlagen', // 7ddf3cd1
        'mnight.state.prerequisite': 'Kann jetzt nicht kopiert werden', // 268ddffa
        'mnight.state.unknown': 'Ergebnis nicht bekannt', // bbedb0a3
        'mnight.detail': 'Technische Angabe', // d635f31f
        'mnight.retry.at': 'Es wird am {date} von selbst erneut versucht; die früheren Kopien bleiben.', // 386b9985
        'mnight.retry.night': 'Es wird in der nächsten Nacht von selbst erneut versucht; die früheren Kopien bleiben.', // 615e6e1d
        'mnight.paused.title': 'Im Moment kann kein Postfach kopiert werden', // 91324924
        'mnight.paused.then': 'Es wird am {date} von selbst erneut versucht. Die bereits aufbewahrten Kopien bleiben; die Mail ist nicht betroffen.', // 373b7650
        'mnight.paused.thenNow': 'Es wird gerade erneut versucht. Die bereits aufbewahrten Kopien bleiben; die Mail ist nicht betroffen.', // 2aa72ed2
        'mnight.why.disk_low': 'Auf dem Datenträger mit der Mail sind weniger als 2 GB frei. Ein voller Datenträger würde die Mail anhalten; deshalb wird keine Kopie erstellt. Ältere Kopien wurden bereits bis auf die neuesten drei jedes Postfachs gelöscht.', // 02fb9f73
        'mnight.next.disk_low': 'Geben Sie Speicherplatz auf dem Datenträger frei. „Überreste von Löschungen“ unter „Wartung“ kann sofort gelöscht werden, ebenso auf der Seite „Mail-Sicherungen“ alle Kopien außer der neuesten. Das Löschen von Mail allein schafft keinen Platz, solange eine Kopie sie noch enthält.', // 1dc91333
        'mnight.why.files_low': 'Auf dem Datenträger mit der Mail sind fast keine Dateinummern (Inodes) mehr frei; deshalb passt kaum noch eine neue Datei darauf. Die Mail würde anhalten; deshalb wird keine Kopie erstellt. Ältere Kopien wurden bereits bis auf die neuesten drei jedes Postfachs gelöscht.', // 6cc0bb21
        'mnight.next.files_low': 'Löschen Sie Ordner mit sehr vielen kleinen Dateien, die nicht mehr gebraucht werden, oder auf der Seite „Mail-Sicherungen“ alle Kopien außer der neuesten.', // 5da2f403
        'mnight.why.other_mailbox': 'Die Kopien unter der Nummer dieses Postfachs gehören zu einem anderen Postfach, weil die Daten des Panels auf einen früheren Stand zurückgesetzt wurden. Es wird nichts kopiert, damit die Mail zweier Postfächer nie vermischt wird.', // 2db9395b
        'mnight.next.other_mailbox': 'Der Administrator verschiebt den in der technischen Angabe genannten Ordner an einen anderen Ort; danach beginnen die Kopien von selbst.', // e0d14c64
        'mnight.why.no_hard_links': 'Das Dateisystem mit der Mail kann einer Datei keinen zweiten Namen geben (Hardlink); das brauchen die Kopien, um den Platz nicht doppelt zu belegen.', // 362c5ef9
        'mnight.next.no_hard_links': 'Legen Sie den Mail-Ordner auf ein Dateisystem mit Hardlinks, zum Beispiel ext4 oder XFS.', // 94a9493e
        'mnight.why.store_unsupported': 'Aus dem Programm, das die Mail auf diesem Server aufbewahrt, können diese Kopien nicht erstellt werden, oder es ist kein Mailserver installiert.', // a4afa5d4
        'mnight.next.store_unsupported': 'Installieren Sie den Mailserver unter „Komponenten“, oder erstellen Sie die Kopien mit einem eigenen Werkzeug.', // 06279c73
        'mnight.why.other_file_system': 'Der Ordner dieses Postfachs liegt auf einem anderen Datenträger als die übrige Mail; deshalb können seine Nachrichten nicht kopiert werden, ohne den Platz doppelt zu belegen.', // 60b3d235
        'mnight.next.other_file_system': 'Der Administrator legt den Ordner des Postfachs auf den Datenträger des Mail-Ordners zurück.', // 44c85220
        'mnight.why.folder_missing': 'Der Ordner des Postfachs ist nicht auf dem Datenträger, obwohl er früher kopiert wurde. Die früheren Kopien bleiben, wie sie sind.', // d32dcdab
        'mnight.next.folder_missing': 'Der Administrator prüft, was mit dem Ordner geschehen ist.', // 7cd36050
        'mnight.why.unsafe_folder': 'Der Ordner des Postfachs ist ein Link oder kein Ordner. Links wird nie gefolgt.', // b2eb91b4
        'mnight.next.unsafe_folder': 'Der Administrator legt an seiner Stelle einen echten Ordner an.', // a9901b6f
        'mnight.why.mailbox_busy': 'Das Postfach hat sich die ganze Zeit weiter geändert, zum Beispiel weil gerade Mail hineinkopiert wird.', // d2199680
        'mnight.next.mailbox_busy': 'Es ist nichts zu tun; es wird kopiert, sobald es zur Ruhe gekommen ist.', // 4e3046b5
        'mnight.why.too_many_messages': 'Das Postfach enthält mehr als 2 Millionen Nachrichten; mehr nimmt eine Kopie nicht auf.', // 8cdd191b
        'mnight.next.too_many_messages': 'Verschieben oder löschen Sie alte Nachrichten im Postfach.', // 66f6bd4d
        'mnight.why.too_many_folders': 'Das Postfach hat mehr als 2.000 Ordner; mehr nimmt eine Kopie nicht auf.', // 9fe1e564
        'mnight.next.too_many_folders': 'Löschen Sie die Ordner des Postfachs, die nicht mehr gebraucht werden.', // c53d226d
        'mnight.why.time_limit': 'Das Kopieren dauerte länger als 20 Minuten und wurde beendet.', // 020b3253
        'mnight.next.time_limit': 'Geschieht es jede Nacht, prüft der Administrator, wie stark der Datenträger ausgelastet ist.', // cc0db49d
        'mnight.why.busy': 'In diesem Moment wurde ein anderes Postfach kopiert.', // cd53a1f3
        'mnight.next.busy': 'Es ist nichts zu tun.', // 9a25ed07
        'mnight.why.unanswered': 'Der eigene Dienst des Servers hat nicht geantwortet; deshalb ist nicht bekannt, ob die Kopie erstellt wurde.', // 6a5c62b7
        'mnight.next.unanswered': 'Es ist nichts zu tun; der nächste Versuch sieht nach, was vorhanden ist.', // 1c83adec
        'mnight.why.copy_failed': 'Die Kopie konnte nicht erstellt werden.', // 65f79259
        'mnight.next.copy_failed': 'Schlägt es jede Nacht fehl, sieht sich der Administrator die technische Angabe an.', // 251c94bb
        'mnight.why.invalid': 'Die Adresse des Postfachs ist keine, für die der Mailserver Mail aufbewahrt.', // db7eacf4
        'mnight.next.invalid': 'Der Administrator sieht sich die technische Angabe an.', // 79dad04a
        'mnight.thin.button': 'Alle Kopien außer der neuesten löschen…', // 6a155a3e
        'mnight.thin.title': 'Alle Kopien außer der neuesten löschen?', // 37d0f877
        'mnight.thin.message': 'Von jedem Postfach bleibt nur die neueste Kopie. Das kann nicht rückgängig gemacht werden. Die Mail in den Postfächern wird nicht angerührt, und Kopien werden wieder erstellt, sobald auf dem Datenträger Platz ist.', // cfec0fe6
        'mnight.thin.lost': 'Ältere Kopien: {n}, mit allen Nachrichten, die nur noch in ihnen sind', // c99804c3
        'mnight.thin.size': 'Alle Kopien zusammen belegen selbst {size} auf dem Datenträger', // 38fab7c8
        'mnight.thin.sizeAtLeast': 'Alle Kopien zusammen belegen selbst mindestens {size} auf dem Datenträger', // 063a59eb
        'mnight.thin.confirm': 'Ältere Kopien löschen', // 2a207692
        'mnight.thin.progress': 'Die älteren Kopien werden gelöscht', // 5c05e8da
        'mnight.thin.step': 'Gelöschte Kopien: {n}', // c7ad8b7b
        'mnight.thin.done': 'Gelöschte ältere Kopien: {n}', // e78f700c
        'mnight.thin.unfinished': 'Gelöschte Kopien: {n}. Für {failed} Postfächer konnten nicht alle gelöscht werden; klicken Sie erneut auf die Schaltfläche. Geschieht es wieder, steht der Grund im Protokoll des Servers.', // 7aae8c90
        'mnight.thin.running': 'Die älteren Kopien werden gerade gelöscht; bisher {n}. Diese Seite aktualisiert sich von selbst.', // 7f212f93
        'mnight.thin.failed': 'Es wurde keine Kopie gelöscht.', // 8940ab02
        'mnight.keep.title': 'Aufbewahrte Nächte', // 5f87be1f
        'mnight.keep.label': 'Aufbewahrte Nächte für jedes Postfach', // 619158da
        'mnight.keep.hint': 'Von {min} bis {max}. Bei einer kleineren Zahl werden die älteren Kopien eines Postfachs gelöscht, wenn es das nächste Mal kopiert wird.', // 2d4d5971
        'mnight.keep.invalid': 'Geben Sie eine Zahl von {min} bis {max} ein.', // 73194fd4
        'mnight.keep.failed': 'Die Zahl wurde nicht gespeichert.', // 648c4788
        'mnight.server.title': 'Dieser Server', // 524e9b69
        'mnight.server.none': 'Auf diesem Server gibt es noch kein Postfach. Ein neues Postfach wird ab der nächsten Nacht kopiert.', // a45b9ee4
        'mnight.server.copied': 'Postfächer mit einer Kopie: {copied} von {mailboxes}', // 4fb86f85
        'mnight.server.size': 'Kopien: {copies}; sie belegen selbst {size} auf dem Datenträger', // 7b464baf
        'mnight.server.sizeAtLeast': 'Kopien: {copies}; sie belegen selbst mindestens {size} auf dem Datenträger', // 2164ad0a
        'mnight.server.last': 'Die letzte Nacht wurde am {date} abgeschlossen.', // 72beefff
        'mnight.server.never': 'Es wurde noch keine Nacht abgeschlossen.', // bbe294ae
        'mnight.server.progress': 'Diese Nacht: {done} von {mailboxes} fertig', // 0adef70d
        'mnight.server.current': 'jetzt {address}', // e40780be
        'mnight.server.deleted': 'Die Kopien gelöschter Postfächer und Domains stehen unter „Wartung“, „Überreste von Löschungen“, und werden mit ihnen gelöscht.', // 885b8aa3
        'mnight.problems.title': 'Ohne neue Kopie', // 5ef99e6d
        'mnight.problems.none': 'Beim letzten Versuch wurde von jedem fälligen Postfach eine Kopie erstellt.', // b1d97928
        'mnight.problems.more': 'Es werden nur die ersten {n} angezeigt.', // 07fa2df9
        'mnight.problems.newest': 'Neueste Kopie: {date}', // 53dafb11
        'mnight.problems.open': 'Domain öffnen', // 840b4fd9
        'err.MAIL_NIGHT_NO_MAILBOX': 'Diese Domain hat kein Postfach, das kopiert werden könnte. Erstellen Sie zuerst eines unter „Konten“.', // e4426f7f
        'err.MAIL_NIGHT_JUST_COPIED': 'Diese Schaltfläche wurde innerhalb der letzten Stunde für alle Postfächer dieser Domain angeklickt. In der Tabelle steht, wie es bei jedem ausgegangen ist, und auf der Seite, wann sie wieder angeklickt werden kann.', // 30d7f1da
        'err.MAIL_NIGHT_DISK_HAS_ROOM': 'Auf dem Datenträger ist wieder Platz; deshalb wurde keine Kopie gelöscht.', // 200b69c1
        'err.MAIL_NIGHT_NIGHTS_INVALID': 'Die Zahl wurde nicht gespeichert: Geben Sie eine von {min} bis {max} ein.', // 402701b9
    },
    mailOutgoing: {
        'mout.title': 'Limits für ausgehende Mail', // 7952ec1c
        'mout.desc': 'An wie viele Empfänger pro Stunde jedes Postfach, jede Domain und jedes Hosting-Konto senden darf. So kann ein gestohlenes Postfachpasswort diesen Server nicht für alle Kunden auf Spam-Sperrlisten bringen. Fällt der Begrenzer aus, läuft die Mail weiter.', // 5d4b8c7a
        'mout.enabled': 'Ausgehende Mail begrenzen', // d9eaaadc
        'mout.mailbox': 'Pro Postfach', // e3bcf7a3
        'mout.domain': 'Pro Domain', // 9f5ae34c
        'mout.subscription': 'Pro Hosting-Konto', // f2a2f73d
        'mout.perHour': 'Empfänger pro Stunde', // 8cde1763
        'mout.zeroHint': 'Eine Nachricht an 40 Personen zählt als 40. 0 bedeutet kein Limit auf dieser Ebene.', // 8adb58a6
        'mout.newMailbox': 'Ein neues Postfach, in den ersten Stunden', // c0b36ccf
        'mout.newHours': 'Erste Stunden', // a94d6b7f
        'mout.spike': 'Ein Postfach stoppen, das plötzlich weit mehr als üblich sendet', // 8b65df12
        'mout.spikeFactor': 'Das Wievielfache einer normalen Stunde', // d2873350
        'mout.spikeMinimum': 'Und mindestens (Empfänger in einer Stunde)', // ac90a500
        'mout.refusalPause': 'Oder so viele Ablehnungen durch das Limit in einer Stunde (0 = nie)', // c57d2e59
        'mout.spikeHint': 'Ein gestopptes Postfach empfängt weiterhin Mail. Es sendet erst wieder, nachdem sein Passwort geändert wurde. Sein Inhaber, der Anbieter und Sie werden sofort benachrichtigt.', // 4fb0414a
        'mout.save': 'Speichern', // 1509f561
        'mout.confirmOn': 'Die Limits werden in den Begrenzer (postfwd) geschrieben und auf dem Server getestet; danach fragt Postfix ihn bei jeder Nachricht, die aus einem Postfach gesendet wird (Ports 587 und 465). Fällt der Begrenzer aus, läuft die Mail weiter.', // 3c52c2fe
        'mout.confirmOff': 'Postfix fragt den Begrenzer nicht mehr; ausgehende Mail wird also nicht mehr begrenzt. postfwd bleibt mit seinen Regeln installiert; entfernen Sie es unter „Komponenten“, wenn Sie es nicht mehr wollen.', // b0b0161e
        'mout.progressTitle': 'Die Limits für ausgehende Mail werden gespeichert', // 5dd91493
        'mout.done': 'Gespeichert und in Kraft.', // 4148d5e6
        'mout.savedOff': 'Gespeichert. Ausgehende Mail wird nicht begrenzt.', // 2cfe0c0c
        'mout.counters': 'Die Zähler bleiben erhalten, wenn sich die Regeln ändern; nach einem Neustart von postfwd beginnt die Stunde bei null.', // 59ecb092
        'mout.ubuntu': 'Unter Ubuntu kommt postfwd aus dem Repository universe, für das es ohne Ubuntu Pro keine Sicherheitszusage von Canonical gibt.', // c38ac117
        'mout.state.on': 'Gilt. Der Server hat eine Testnachricht gezählt und die nächste abgelehnt; die Limits funktionieren also.', // 930db24d
        'mout.state.off': 'Empfohlen: Schalten Sie Limits für ausgehende Mail ein, damit ein gestohlenes Postfachpasswort diesen Server nicht auf Spam-Sperrlisten bringen kann. Bis dahin wird Mail genau wie bisher gesendet.', // 4d01719f
        'mout.state.notInstalled': 'Der Begrenzer (postfwd) ist nicht installiert; deshalb wird noch nichts begrenzt. Die Mail läuft wie bisher.', // 14b419a3
        'mout.state.install': 'Begrenzer installieren', // c5ad12f4
        'mout.state.applying': 'Der Begrenzer ist installiert; der Server übernimmt die Limits jetzt. Diese Zeile ändert sich von selbst, wenn es fertig ist.', // d5d66cf2
        'mout.state.owner': '{path} wurde auf dem Server geändert; deshalb behält CelikPanel die Datei und schreibt die Limits nicht. Um die Limits von CelikPanel zu verwenden, verschieben Sie Ihre eigenen Regeln an einen anderen Ort, löschen die Datei und speichern erneut.', // 258605bd
        'mout.state.ownerWiring': 'Postfix hat beim Senden bereits eigene Prüfungen am Ende der Nachricht, die auf dem Server festgelegt wurden. CelikPanel behält sie und fügt das Limit dort nicht hinzu.', // d2e14d30
        'mout.state.failed': 'Der Server hat die Limits nicht übernommen: {detail} Die Mail läuft ohne das Limit weiter. Beheben Sie die Ursache und speichern Sie erneut; es wird auch innerhalb von 30 Minuten erneut versucht.', // 8f3351e7
        'mout.state.busy': 'Es lief gerade eine andere Mail-Änderung. Es wird innerhalb von fünf Minuten erneut versucht; Sie müssen nichts tun.', // 8ee3bd1d
        'mout.state.noSending': 'Das Senden von Mail (Ports 587 und 465) ist auf diesem Server noch nicht eingerichtet. Richten Sie zuerst den Mailserver ein; die Limits folgen.', // 83127991
        'mout.state.noPostfix': 'Es ist kein Mailserver (Postfix) installiert; deshalb gibt es keine ausgehende Mail zu begrenzen.', // 4eb7e297
        'mout.state.unknown': 'Der Server konnte gerade nicht gefragt werden. Die Einstellungen bleiben erhalten und werden innerhalb von fünf Minuten erneut geprüft.', // 7759e57c
        'mout.state.pending': 'Gespeichert. Der Server übernimmt die Limits innerhalb weniger Minuten.', // c6e07daf
        'opstep.mailOutgoing.save': 'Die Einstellungen werden gespeichert', // b8ed56d2
        'opstep.mailOutgoing.apply': 'Die Regeln des Begrenzers werden geschrieben und auf dem Server getestet', // 92bc5a5a
        'mout.paused.title': 'Aus Sicherheitsgründen gestoppt', // 1a23ee45
        'mout.paused.reason.spike': 'hat weit mehr als in einer normalen Stunde gesendet', // 35d62a77
        'mout.paused.reason.refusals': 'das Stundenlimit hat viele Nachrichten abgelehnt', // fba045e7
        'mout.paused.reason.manual': 'von Hand gestoppt', // 8bb5a8eb
        'mout.paused.next': 'Nächster Schritt: Ändern Sie das Passwort des Postfachs. Das Senden wird innerhalb einer Minute wieder freigegeben.', // 756776ae
        'mout.paused.nextManual': 'Von Hand gestoppt: Eine Passwortänderung gibt es nicht wieder frei; das tut, wer es gestoppt hat.', // 77f965e9
        'mout.paused.open': 'Postfach öffnen', // 95f1aba8
        'mout.report.title': 'Wer Mail gesendet hat', // 15a853de
        'mout.report.days1': 'Letzte 24 Stunden', // 5c37cf8f
        'mout.report.days7': 'Letzte 7 Tage', // 0603deca
        'mout.report.days30': 'Letzte 30 Tage', // f8f03fb4
        'mout.report.mailbox': 'Postfach', // 0a461c04
        'mout.report.recipients': 'Empfänger', // 1e8568a8
        'mout.report.messages': 'Nachrichten', // 04d7b483
        'mout.report.limit': 'Durch das Limit abgelehnt', // b0196973
        'mout.report.paused': 'Während des Stopps abgelehnt', // 11678847
        'mout.report.mismatch': 'Falscher Absender', // a5f1e62b
        'mout.report.empty': 'In diesem Zeitraum wurde keine Mail aus Postfächern gesendet.', // fd92ddb6
        'mout.report.mismatchHint': 'Falscher Absender: Die Absenderadresse der Nachricht war nicht das angemeldete Postfach; deshalb hat Postfix sie abgelehnt. Diese Prüfung ist eingeschaltet, seit das Senden von Mail eingerichtet wurde.', // 8c704532
        'mout.report.reading': 'Es wird gelesen, wer Mail gesendet hat…', // 4d7c85ab
        'mout.report.failed': 'Wer Mail gesendet hat, konnte nicht gelesen werden.', // 13792d6a
        'mout.plans.title': 'Mail-Limits der Hosting-Tarife', // 9da759d8
        'mout.plans.desc': 'Leer bedeutet den Wert des Servers. Der Wert für das Postfach ist das Höchste, was ein Kunde für ein Postfach wählen darf (0 = beliebig, auch kein Limit). Das größte Postfach ist das Größenlimit, das ein Kunde einem Postfach geben kann.', // c8bf1297
        'mout.plans.plan': 'Tarif', // fa8ed0bd
        'mout.plans.size': 'Größtes Postfach (GB)', // 177f33db
        'mout.plans.none': 'Noch keine Hosting-Tarife.', // f06d8b63
        'mout.plans.saved': 'Tarif {name} gespeichert.', // 915abe6d
        'mout.reading': 'Die Limits für ausgehende Mail werden gelesen…', // 12b15d76
        'mout.failed': 'Die Limits für ausgehende Mail konnten nicht gelesen werden.', // 96055a14
        'mout.dom.offAdmin': 'Versandlimits sind auf diesem Server ausgeschaltet.', // e757acc3
        'mout.dom.notEnforcedAdmin': 'Versandlimits gelten auf diesem Server gerade nicht. Unter „Mailserver-Einstellungen“ steht, warum und was zu tun ist.', // 96302a1f
        'mout.dom.pending': 'Versandlimits werden auf diesem Server eingerichtet; sie gelten in wenigen Minuten.', // 72fd05f4
        'mout.dom.openSettings': 'Mailserver-Einstellungen öffnen', // bb8e7424
        'mout.dom.mode.default': 'Standard ({n} pro Stunde)', // 6e4cebcb
        'mout.dom.mode.defaultNone': 'Standard (kein Limit)', // ead9afce
        'mout.dom.mode.custom': 'Eigenes', // 494ca78f
        'mout.dom.mode.unlimited': 'Kein Limit', // f7fcff0d
        'mout.dom.ceiling': 'Dieser Hosting-Tarif erlaubt für ein Postfach höchstens {n} pro Stunde.', // b681663b
        'mout.dom.paused': 'Das Senden wurde aus Sicherheitsgründen gestoppt ({reason}). Der Empfang funktioniert weiter. Ändern Sie das Passwort, um wieder zu senden.', // 4e178490
        'mout.dom.pausedManual.manager': 'Das Senden wurde von einem Administrator oder Reseller von Hand gestoppt. Der Empfang funktioniert weiter. Eine Passwortänderung gibt es nicht wieder frei; das tut, wer es gestoppt hat.', // fc4a250b
        'mout.dom.pausedManual.customer': 'Das Senden wurde von Ihrem Anbieter von Hand gestoppt. Der Empfang funktioniert weiter. Eine Passwortänderung gibt es nicht wieder frei; bitten Sie Ihren Anbieter darum.', // a5fc17c0
        'mout.dom.changePassword': 'Passwort ändern', // 3f9c991f
        'mout.dom.saved': 'Gespeichert und in Kraft.', // 4148d5e6
        'mout.dom.savedPending': 'Gespeichert. Der Server übernimmt es innerhalb weniger Minuten.', // 9d00675c
        'mout.dom.invalid': 'Das Stundenlimit muss eine ganze Zahl von 1 bis {max} sein.', // cc05fbc9
        'mout.row.limit': 'Höchstens {n} Empfänger pro Stunde', // 2e845ba4
        'mout.row.none': 'Kein Versandlimit', // d7628ec7
        'mout.row.new': 'Neues Postfach: höchstens {n} Empfänger pro Stunde bis {time}', // e00ad774
        'mout.row.hour': '{n} in dieser Stunde', // 09b359c3
        'mout.row.refused': '{n} in den letzten 7 Tagen abgelehnt', // e987b149
        'mout.near.domain': 'Diese Domain hat in dieser Stunde an {used} ihrer {limit} Empfänger gesendet.', // 72b81c21
        'mout.near.domainFull': 'Diese Domain hat ihr Limit von {limit} Empfängern in dieser Stunde erreicht; ihre Mail wird abgelehnt, bis die Stunde endet.', // f0735cdc
        'mout.near.account': 'Das Hosting-Konto hat in dieser Stunde an {used} seiner {limit} Empfänger gesendet.', // 17c4e1c9
        'mout.near.accountFull': 'Das Hosting-Konto hat sein Limit von {limit} Empfängern in dieser Stunde erreicht; seine Mail wird abgelehnt, bis die Stunde endet.', // 376843c5
        'mout.near.domainRefused': 'In den letzten 7 Tagen durch das Stundenlimit der Domain abgelehnt: {n}.', // 67d5db68
        'mout.near.accountRefused': 'In den letzten 7 Tagen durch das Stundenlimit des Hosting-Kontos abgelehnt: {n}.', // 19b830ca
        'mout.near.next': 'Warten Sie, bis die Stunde endet; wird ein höheres Limit gebraucht, fragen Sie Ihren Anbieter.', // 073e74c2
        'mout.near.nextAdmin': 'Warten Sie, bis die Stunde endet, oder erhöhen Sie das Stundenlimit des Tarifs.', // 8730fe68
        'mout.near.openPlans': 'Mail-Limits der Tarife öffnen', // 56ee8552
        'mout.dlg.title': 'Versandlimit', // 68d8bcc1
        'mout.dlg.label': 'Stundenlimit', // 03150596
        'mout.dlg.now': 'Jetzt: {line}.', // 434004c0
        'mout.dlg.gone': 'Dieses Postfach steht nicht mehr in der Liste; deshalb kann sein Limit hier nicht geändert werden.', // 1b3eb90a
        'mdl.title': 'Ist eine Nachricht angekommen?', // e2ec42a0
        'mdl.desc': 'Was mit der Mail dieser Domain in den letzten 7 Tagen geschehen ist, aus dem eigenen Protokoll des Mailservers. Geben Sie eine Adresse ein (Ihre oder die der Gegenseite) oder lassen Sie das Feld für die neuesten Nachrichten leer.', // 57665b9d
        'mdl.placeholder': 'name@example.com', // 7b17fb0b
        'mdl.search': 'Nachsehen', // 504101bc
        'mdl.reading': 'Das Mail-Protokoll wird gelesen…', // 9ffc67e5
        'mdl.failed': 'Das Mail-Protokoll konnte nicht gelesen werden.', // 30ddf7b9
        'mdl.none': 'In den letzten {days} Tagen gibt es keine passende Nachricht von oder an diese Domain.', // 87285cbd
        'mdl.toMailbox': 'in das Postfach', // 804384dd
        'mdl.status.sent': 'Zugestellt', // 90611565
        'mdl.status.deferred': 'Wartet: Der empfangende Server hat sie noch nicht angenommen; der Mailserver versucht es von selbst erneut', // d09733f9
        'mdl.status.bounced': 'Nicht zugestellt: Der empfangende Server hat sie abgewiesen; der Absender hat eine Mitteilung erhalten', // b8810fc9
        'mdl.status.expired': 'Nicht zugestellt: Der empfangende Server war tagelang nicht erreichbar; der Absender hat eine Mitteilung erhalten', // 5dd12d93
        'mdl.status.refused': 'Vor der Annahme abgewiesen (der Server des Absenders hat den Grund erhalten)', // 95deb13c
        'mdl.status.dropped': 'Verworfen: Ein Mailfilter hat sie gestoppt (das geschieht mit einer auf diesem Server erstellten Nachricht, die einen Virus enthält); sie wurde niemandem zugestellt, und es wurde keine Mitteilung gesendet', // 45d773de
        'mdl.status.queued': 'Angenommen, noch kein Ergebnis', // c32660d4
    },
    mailRemote: {
        'mrem.note.reading': 'Es wird gelesen, ob die Mail auch außerhalb dieses Servers aufbewahrt wird…', // 0d440ed0
        'mrem.note.unread': 'Ob die Mail auch außerhalb dieses Servers aufbewahrt wird, konnte nicht gelesen werden. Es wurde nichts geändert.', // 5aec16a0
        'mrem.note.add': 'Entfernten Ort hinzufügen…', // 70bb1e33
        'mrem.note.open': 'Entfernte Kopie…', // 40257e0d
        'mrem.note.current': 'Eine Kopie der Mail wird auch außerhalb dieses Servers aufbewahrt, unter „{place}“: {current} von {covered} Postfächern sind dort aktuell.', // 3cc0d0d8
        'mrem.note.none': 'Neue Postfächer werden auch außerhalb dieses Servers kopiert, nach „{place}“.', // c2a316b5
        'mrem.note.waiting': 'Die Mail wird nach „{place}“ kopiert. Dort aktuell: {current} von {covered} Postfächern. Die erste Kopie sendet alles und kann lange dauern.', // d710932c
        'mrem.note.late': 'Für {late} von {covered} Postfächern hat seit zwei Tagen oder länger keine Kopie „{place}“ erreicht. Die nächtlichen Kopien auf diesem Server werden wie gewohnt erstellt.', // fb8c327a
        'mrem.note.problem': 'Einige Postfächer können gerade nicht nach „{place}“ kopiert werden. Dort aktuell: {current} von {covered}.', // 31c98544
        'mrem.note.kept': 'Eine Kopie der Mail wird auch außerhalb dieses Servers aufbewahrt, unter „{place}“: {current} von {covered} Postfächern sind dort aktuell. Bei einigen werden ältere Kopien nicht aufgeräumt; unter „Entfernte Kopie“ steht, warum.', // 549258d0
        'mrem.note.earlier': 'Die Mail wird nicht außerhalb dieses Servers kopiert: Sie ging an einen Ort des früheren Inhabers, den diese Domain nicht mehr verwenden darf. Wählen Sie unter „Entfernte Kopie“ einen anderen Ort.', // 1ec0d258
        'mrem.earlier': 'ein Ort des früheren Inhabers', // 3d575e04
        'mrem.ask.title': 'Soll die Mail auch nach „{place}“ gehen?', // 7ccb88b4
        'mrem.ask.why': 'Die Website-Sicherungen werden schon dorthin gesendet, die Mail nicht. Die Mail umfasst {size} in {n} Postfächern.', // 787e18bf
        'mrem.ask.whyUnknown': 'Die Website-Sicherungen werden schon dorthin gesendet, die Mail nicht. Die Mail liegt in {n} Postfächern; ihre Größe ist jetzt nicht bekannt.', // 10e2da27
        'mrem.ask.then': 'Es wird nichts gesendet, bis Sie es einschalten.', // 3f4e5ed3
        'mrem.ask.yes': 'Ansehen und einschalten…', // 3d0cddbe
        'mrem.ask.no': 'Nein, nur auf diesem Server', // 2129d42a
        'mrem.ask.noDone': 'Die Mail bleibt nur auf diesem Server. Sie können die entfernte Kopie jederzeit einschalten.', // c2b18fbf
        'mrem.title': 'Entfernte Kopie der Mail', // 0dde115f
        'mrem.back': 'Zurück zu „Mail-Sicherungen“', // c781c35b
        'mrem.intro': 'Einmal am Tag, nach der Nacht, wird die neueste Kopie jedes Postfachs verschlüsselt und an einen Ort außerhalb dieses Servers gesendet. Es wird nur gesendet, was neu ist.', // 6907da42
        'mrem.engine': 'Das erledigt das Programm {program}. Es wird aus den eigenen Paketen dieses Systems installiert, wenn Sie die entfernte Kopie einschalten.', // 25ea758e
        'mrem.engineReady': 'Das erledigt das Programm {program} {version}, installiert aus den eigenen Paketen dieses Systems.', // f8c97a87
        'mrem.reading': 'Die entfernten Kopien werden gelesen…', // 68c47875
        'mrem.unread': 'Die entfernten Kopien konnten nicht gelesen werden. Es wurde nichts geändert; das Senden geht von selbst weiter.', // 3442d35f
        'mrem.engine.installing': 'Das Programm, das die Kopien sendet, wird installiert', // c4b33182
        'mrem.engine.installingThen': 'Die ersten Kopien werden gleich danach gesendet. Diese Seite aktualisiert sich von selbst; Sie können sie verlassen.', // a91058d7
        'mrem.engine.unsupported': 'Dieses System kann keine Mailkopien an einen entfernten Ort senden', // 60b0cba2
        'mrem.engine.missing': 'Es wird keine Mail an den entfernten Ort gesendet', // debdf826
        'mrem.engine.then': 'Die nächtlichen Kopien auf diesem Server und die Mail selbst sind nicht betroffen.', // 092d2e63
        'mrem.engine.again': 'Erneut installieren', // 64b00681
        'mrem.engine.againFailed': 'Die Installation wurde nicht gestartet.', // f2f08e7d
        'mrem.detail': 'Technische Angabe', // d635f31f
        'mrem.where': 'Wohin die Mail geht', // 51c9b096
        'mrem.every': 'Der Administrator sendet die Mail aller Domains nach „{place}“, auch die dieser Domain. Dort aufbewahrt: {daily} tägliche und {weekly} wöchentliche Kopien.', // 6de76239
        'mrem.held': 'Der Administrator hat „{place}“ für die Mail dieser Domain gewählt. Nur er kann das ändern.', // 898f83a3
        'mrem.on': 'Eine Kopie der Mail dieser Domain an einen entfernten Ort senden', // ba43c7e3
        'mrem.onToo': 'Eine Kopie auch an einen hier gewählten Ort senden', // 1ce22968
        'mrem.onServer': 'Eine Kopie der Mail aller Domains an einen entfernten Ort senden', // 65a6308e
        'mrem.place': 'Entfernter Ort', // 25ecfa63
        'mrem.keepHint': 'Eine ältere Kopie wird dort erst gelöscht, wenn eine neuere angekommen ist und die Kopien für einwandfrei befunden wurden.', // dd25e3cb
        'mrem.keepLarger': 'Der Administrator sendet diese Mail ebenfalls an diesen Ort: Von jeder Art gilt die größere Zahl.', // 52a13bad
        'mrem.placeChanged': 'Was nach „{place}“ gesendet wurde, bleibt dort und ist unten aufgeführt.', // be75010b
        'mrem.saveFailed': 'Die entfernte Kopie wurde nicht geändert.', // 512f047a
        'mrem.noPlace': 'Es kann noch kein entfernter Ort gewählt werden', // b587a37a
        'mrem.noPlace.admin': 'Fügen Sie unter „Einstellungen“, „Entfernte Sicherungen“ einen Speicher außerhalb dieses Servers hinzu: S3-Speicher oder einen SFTP-Server. Kommen Sie dann hierher zurück.', // e464f8a0
        'mrem.noPlace.own': 'Fügen Sie unter „Mein Konto“ einen eigenen Ort hinzu, oder bitten Sie Ihren Anbieter, einen anzubieten. Kommen Sie dann hierher zurück.', // f341598d
        'mrem.pass.title': 'Die Passphrase von „{place}“', // a2431b6f
        'mrem.pass.why': 'Die Kopien werden vor dem Senden mit dieser Passphrase verschlüsselt. Ohne sie kann niemand sie öffnen, auch wir nicht.', // 584f9a96
        'mrem.pass.keep': 'Schreiben Sie sie außerhalb dieses Servers auf. Geht dieser Server verloren, brauchen Sie sie, um die Kopien zu öffnen.', // f483b905
        'mrem.pass.other': 'Sie ist bei dem, der diesen Ort hinzugefügt hat: beim Serveradministrator oder bei Ihrem Anbieter. Bitten Sie darum, sie außerhalb dieses Servers aufzubewahren.', // 57bf31a5
        'mrem.pass.show': 'Passphrase anzeigen…', // 83089305
        'mrem.pass.ask': 'Geben Sie das Passwort Ihres Kontos ein. Dass die Passphrase angezeigt wurde, wird im Aktivitätsprotokoll vermerkt.', // 1bed23b3
        'mrem.pass.password': 'Ihr Passwort', // bbda702b
        'mrem.pass.code': 'Code aus Ihrer Authentifizierungs-App', // a7aa567d
        'mrem.pass.confirm': 'Anzeigen', // 0df6f1ca
        'mrem.pass.failed': 'Die Passphrase wurde nicht angezeigt.', // 408f9279
        'mrem.pass.copied': 'Kopiert', // 8d525e5f
        'mrem.pass.copyFailed': 'Das Kopieren hat nicht funktioniert: Markieren Sie die Passphrase und kopieren Sie sie von Hand.', // f243b27c
        'mrem.pass.close': 'Schließen', // 7d9eb7ac
        'mrem.boxes': 'Postfächer', // b23105d5
        'mrem.boxesServer': 'Postfächer, um die sich jemand kümmern muss', // 4994985c
        'mrem.boxesNone': 'Um kein Postfach muss sich jemand kümmern.', // b54019a7
        'mrem.count': 'Dort aktuell: {current} von {covered} Postfächern', // a0df3452
        'mrem.countLate': '{late} seit zwei Tagen oder länger ohne neue Kopie', // 67e58da0
        'mrem.more': 'Es werden nur die ersten {n} angezeigt.', // 07fa2df9
        'mrem.now': 'Jetzt: {address}, {work}', // 792b5b6c
        'mrem.copies': 'Kopien dort: {n}; neueste {newest}, älteste {oldest}', // d07a6264
        'mrem.copiesOne': 'Kopien dort: 1, vom {newest}', // 7487b67c
        'mrem.noCopies': 'Dort noch keine Kopie', // 1b6f0379
        'mrem.since': 'Keine neue Kopie seit {date}.', // ba3831d5
        'mrem.retry': 'Es wird am {date} von selbst erneut versucht.', // b16af102
        'mrem.who.place': 'Wer den Ort „{place}“ verwaltet', // 85ddc288
        'mrem.who.mail': 'Wer die Mail dieser Domain verwaltet', // d164a4d8
        'mrem.state.current': 'Dort aktuell', // 37835f2a
        'mrem.state.waiting': 'Wartet, bis es an der Reihe ist', // b18f18b6
        'mrem.state.kept': 'Die neueste Kopie wurde gesendet', // 1fdd8bc6
        'mrem.kept': 'Ältere Kopien dort werden nicht aufgeräumt.', // 3360e051
        'mrem.silent': 'Der Ort antwortet seit {date} nicht.', // 7078c3ba
        'mrem.silentNext': 'Sie müssen hier nichts tun: Die Arbeit geht von selbst weiter, wenn er wieder antwortet. Bleibt es so, prüft, wer den Ort verwaltet, ob er läuft und erreichbar ist.', // 7c0fa78d
        'mrem.state.failed': 'Nicht gesendet', // cd5f943d
        'mrem.state.prerequisite': 'Kann jetzt nicht gesendet werden', // dc731b23
        'mrem.state.unknown': 'Ergebnis nicht bekannt', // bbedb0a3
        'mrem.work.create': 'der Platz dort wird vorbereitet', // 5709e94e
        'mrem.work.send': 'wird gesendet', // 382abe60
        'mrem.work.keep': 'ältere Kopien werden aufgeräumt', // f2c8cfa7
        'mrem.work.check': 'die Kopien werden geprüft', // 20facf8c
        'mrem.work.other': 'in Arbeit', // 18920a33
        'mrem.workOf': '{done} von {total}', // e7a467ec
        'mrem.send': 'Jetzt senden', // 58803287
        'mrem.sendHint': 'Sendet die neueste nächtliche Kopie jedes Postfachs, die noch nicht dort ist. Soll die heutige Mail dabei sein, klicken Sie zuerst auf der vorigen Seite auf „Jetzt sichern“.', // 4bbf51d9
        'mrem.sendDone': 'Die Postfächer warten, bis sie an der Reihe sind; diese Seite aktualisiert sich von selbst.', // c513063e
        'mrem.sendFailed': 'Es wurde nichts gesendet.', // 1805798d
        'mrem.renew': 'Neue Ablage beginnen…', // 572f3b85
        'mrem.renew.title': 'Eine neue Ablage für {address} beginnen?', // 5a7aff8b
        'mrem.renew.message': 'Unter „{place}“ wird eine neue Ablage angelegt, und das ganze Postfach wird noch einmal gesendet.', // 6f52d8cb
        'mrem.renew.kept': 'Die alte Ablage und ihre Kopien bleiben dort. Sie können sie unten löschen.', // 07a6b60c
        'mrem.renew.confirm': 'Neue Ablage beginnen', // 19e77d65
        'mrem.renew.done': 'Die neue Ablage wird angelegt, wenn das Postfach das nächste Mal an der Reihe ist', // e1cfa7da
        'mrem.renew.failed': 'Es wurde keine neue Ablage begonnen.', // 5ce0a713
        'mrem.over': 'Dort löschen und neu beginnen…', // 4c728fac
        'mrem.over.title': 'Die Ablage von {address} unter „{place}“ löschen und neu beginnen?', // b04ae630
        'mrem.over.message': 'Die Einstellungsdatei dort ist leer; deshalb können die Kopien nicht geöffnet werden. Der Ordner des Postfachs an diesem Ort wird gelöscht, wenn es an der Reihe ist; dann wird das ganze Postfach noch einmal in eine neue Ablage gesendet.', // d2bcc830
        'mrem.over.lost': 'Kopien dort: {n}. Sie lassen sich dann nicht mehr zurückholen, auch wenn die Einstellungsdatei wiedergefunden wird', // 648d80b5
        'mrem.over.kept': 'Die Kopien aller anderen Postfächer an diesem Ort', // 909bc1a6
        'mrem.over.confirm': 'Löschen und neu beginnen', // 78b2102c
        'mrem.over.done': 'Die Ablage wird gelöscht und neu begonnen, wenn das Postfach das nächste Mal an der Reihe ist; diese Seite aktualisiert sich von selbst', // 1f4dcd51
        'mrem.own': 'Dieser Server macht dort weiter…', // 58b97e8b
        'mrem.own.hint': 'Einige der Kopien dort hat nicht dieser Server gesendet. Verwendet kein anderer Server sie, können sie als die dieses Servers gelten; dann werden ältere wieder aufgeräumt, und sie können hier gelöscht werden.', // b4b391a5
        'mrem.own.title': 'Soll dieser Server mit den Kopien dort weitermachen?', // c4e851b9
        'mrem.own.message': 'Von da an gelten alle Kopien dort als die dieses Servers, für jedes Postfach auf dieser Seite. Um keine davon zu verlieren, beginnen Sie stattdessen eine neue Ablage.', // 0e21d047
        'mrem.own.first': 'Stellen Sie sicher, dass kein anderer Server mehr dorthin sendet: Schalten Sie auf dem anderen die entfernte Kopie aus, oder beginnen Sie dort eine neue Ablage.', // 47bdef5f
        'mrem.own.lostDay': 'Von mehreren Kopien eines Tages alle außer der letzten, egal welcher Server sie gesendet hat', // cf7ef6ba
        'mrem.own.lostOld': 'Kopien, die über die oben eingestellten Tage und Wochen hinausgehen, nach dem nächsten Senden', // 73f17ce1
        'mrem.own.confirm': 'Dieser Server macht weiter', // 053b94f7
        'mrem.own.done': 'Die Kopien dort gelten jetzt als die dieses Servers', // 23c16b1b
        'mrem.own.failed': 'Es wurde nichts geändert.', // 54ca5460
        'mrem.left': 'Kopien, die dort bleiben', // eb65f78a
        'mrem.leftHint': 'Dorthin wird nichts mehr gesendet. Sie bleiben, bis Sie sie löschen.', // d2144c85
        'mrem.left.deleted': 'Das Postfach wurde gelöscht', // 476e77a3
        'mrem.left.retired': 'Eine neuere Ablage ist an ihre Stelle getreten', // e8f3d174
        'mrem.left.off': 'Das Senden dorthin ist ausgeschaltet', // 3456f5ad
        'mrem.left.removing': 'Wird dort gelöscht', // 616674bb
        'mrem.left.remove': 'Dort löschen…', // 29a94897
        'mrem.left.title': 'Die Kopien von {address} unter „{place}“ löschen?', // 519d78c6
        'mrem.left.message': 'Das lässt sich nicht rückgängig machen.', // b545dd16
        'mrem.left.lost': 'Kopien dort: {n}, mit allen Nachrichten, die nur in ihnen sind', // faf20db8
        'mrem.left.kept': 'Das Postfach und die nächtlichen Kopien auf diesem Server', // f34a38de
        'mrem.left.keptDeleted': 'Was noch auf diesem Server ist', // ef7dce71
        'mrem.left.confirm': 'Kopien löschen', // cee6b6ca
        'mrem.left.done': 'Die Kopien werden gelöscht, wenn sie an der Reihe sind; diese Seite aktualisiert sich von selbst', // a720a843
        'mrem.left.failed': 'Es wurde nichts gelöscht.', // eda0cd63
        'mrem.left.foreign': 'Einige dieser Kopien hat nicht dieser Server gesendet. Sie werden von hier aus nicht gelöscht.', // cc020cfc
        'mrem.unlist': 'Aus der Liste nehmen…', // 0b4784ac
        'mrem.unlist.title': 'Die Kopien von {address} unter „{place}“ aus dieser Liste nehmen?', // 10c4f894
        'mrem.unlist.foreign': 'Einige der Kopien dort hat nicht dieser Server gesendet. Nur diese Zeile verschwindet; an dem Ort wird nichts gelöscht.', // 7c052798
        'mrem.unlist.shared': 'Ein anderer hier eingetragener entfernter Ort führt zum selben Speicher und verwendet dieselben Kopien. Nur diese Zeile verschwindet; dort wird nichts gelöscht.', // ecbec868
        'mrem.unlist.kept': 'Alle {n} Kopien dort', // 2bf5244f
        'mrem.unlist.confirm': 'Aus der Liste nehmen', // 7b4c6a5c
        'mrem.unlist.done': 'Die Zeile verschwindet, wenn sie an der Reihe ist; diese Seite aktualisiert sich von selbst', // 997bb1a8
        'mrem.unlist.failed': 'Es wurde nichts geändert.', // 54ca5460
        'mrem.along': 'Auch die Mail dorthin senden', // d08ff597
        'mrem.alongHint': 'Die Postfächer werden einmal am Tag kopiert und für so viele Tage und Wochen aufbewahrt wie oben. Sie können das später unter „Mail-Sicherungen“ ändern.', // d8a8654a
        'mrem.why.engine_missing': 'Das Programm, das die Kopien sendet, ist nicht mehr auf diesem Server.', // 9fbe8c72
        'mrem.next.engine_missing': 'Klicken Sie unter „Server“, „Mail-Sicherungen“, „Entfernte Kopie“ auf „Erneut installieren“.', // bbf52eff
        'mrem.why.engine_unsupported': 'Das dafür nötige Programm ist in den Paketen dieses Systems zu alt oder nicht enthalten.', // 62c21323
        'mrem.next.engine_unsupported': 'Es funktioniert unter Debian 13, Ubuntu 26.04 und neuer: Sobald der Server eines davon verwendet, schalten Sie es hier ein.', // be28d5c8
        'mrem.why.engine_no_package': 'Die eigenen Paketquellen dieses Systems bieten das Programm nicht an. CelikPanel bezieht es von nirgendwo sonst.', // 87f57bf6
        'mrem.next.engine_no_package': 'Schalten Sie die offiziellen Paketquellen des Systems ein (unter Ubuntu den Bereich „universe“) und klicken Sie dann auf „Erneut installieren“.', // d4ca60c5
        'mrem.why.engine_install_failed': 'Das Programm konnte nicht installiert werden.', // cbcbe1d5
        'mrem.next.engine_install_failed': 'Der Grund steht in der technischen Angabe. Beheben Sie ihn und klicken Sie dann auf „Erneut installieren“.', // 73c3e2c3
        'mrem.why.engine_box': 'Das Programm konnte in dem abgeschlossenen Bereich, in dem es arbeitet, nicht gestartet werden.', // 9532f16f
        'mrem.next.engine_box': 'Der Grund steht in der technischen Angabe auf der Seite des Administrators.', // f6b99d4a
        'mrem.why.engine_memory': 'Das Programm brauchte mehr Arbeitsspeicher, als es verwenden darf; das ist höchstens die Hälfte des Arbeitsspeichers des Servers.', // ab0cc354
        'mrem.next.engine_memory': 'Geben Sie dem Server mehr Arbeitsspeicher, oder räumen Sie nicht mehr gebrauchte Mail aus dem Postfach.', // b71c4cf5
        'mrem.why.engine_failed': 'Das Programm endete mit einem Fehler.', // f37db234
        'mrem.next.engine_failed': 'Geschieht es jeden Tag, steht der Grund in der technischen Angabe auf der Seite des Administrators.', // ac39ba62
        'mrem.why.engine_busy': 'In diesem Moment wurde an einer anderen Kopie gearbeitet.', // 8b918faf
        'mrem.next.engine_busy': 'Es geht von selbst weiter.', // 34f24268
        'mrem.why.remote_no_local_copy': 'Von diesem Postfach gibt es auf diesem Server noch keine nächtliche Kopie.', // dea1beb9
        'mrem.next.remote_no_local_copy': 'Es wird nach der nächsten Nacht gesendet.', // 896c1339
        'mrem.why.remote_copy_changed': 'Die nächtliche Kopie wurde während des Sendens durch eine neuere ersetzt.', // d6ab69bc
        'mrem.next.remote_copy_changed': 'Die neuere wird von selbst gesendet.', // 0be95c27
        'mrem.why.remote_store_missing': 'Der Ordner mit den Kopien dieses Postfachs ist nicht mehr an dem Ort, obwohl Kopien dorthin gesendet wurden.', // 80cabad7
        'mrem.next.remote_store_missing': 'Wurde er verschoben, legen Sie ihn zurück. Gibt es ihn nicht mehr, beginnen Sie eine neue Ablage.', // d3a413a1
        'mrem.why.remote_store_other': 'Im Ordner dieses Postfachs liegt eine andere Ablage als die, die dieser Server angelegt hat.', // c2466da8
        'mrem.next.remote_store_other': 'Wurde sie ersetzt, legen Sie die frühere zurück. Andernfalls beginnen Sie eine neue Ablage.', // 3b7fdd28
        'mrem.why.remote_passphrase': 'Die Passphrase des Ortes öffnet die Kopien dort nicht: Sie wurde dort geändert, außerhalb von CelikPanel.', // d12588a7
        'mrem.next.remote_passphrase': 'Geben Sie den Kopien wieder die Passphrase des Ortes; das Handbuch zeigt den Befehl. Ist die andere nicht bekannt, beginnen Sie eine neue Ablage; die alten Kopien können dann nicht mehr geöffnet werden.', // 94186fc5
        'mrem.why.remote_store_locked': 'Ein anderes Programm hat die Kopien gesperrt, zum Beispiel weil jemand sie von Hand geöffnet hat.', // 63701b82
        'mrem.next.remote_store_locked': 'Arbeitet niemand damit, heben Sie die Sperre auf; das Handbuch zeigt den Befehl. CelikPanel entfernt nie eine Sperre, die es nicht selbst gesetzt hat.', // a5f9d3f2
        'mrem.why.remote_store_damaged': 'Ein Teil der Kopien an dem Ort kann nicht mehr gelesen werden. Bis das geklärt ist, wird dort nichts hinzugefügt.', // 41925e05
        'mrem.next.remote_store_damaged': 'Beginnen Sie eine neue Ablage, damit es wieder eine einwandfreie Kopie gibt. Fragen Sie den Speicheranbieter, was geschehen ist.', // 6e8989fa
        'mrem.why.remote_other_mailbox': 'Die Ablage in diesem Ordner gehört zu einem anderen Postfach.', // a165cef9
        'mrem.next.remote_other_mailbox': 'Beginnen Sie eine neue Ablage; die andere wird nicht angerührt.', // be0fa7db
        'mrem.why.remote_not_newest': 'Eine Kopie dort trägt ein späteres Datum als die zuletzt gesendete; wahrscheinlich ging die Uhr dieses Servers einmal vor. Bis dieses Datum vorbei ist, wird keine ältere Kopie gelöscht. Das Senden geht weiter.', // 7eefa308
        'mrem.next.remote_not_newest': 'Prüfen Sie die Uhr des Servers. Liegt das Datum weit in der Zukunft, beginnen Sie eine neue Ablage; die alte bleibt.', // 823c347e
        'mrem.why.remote_foreign_copies': 'Einige der Kopien dort hat nicht dieser Server gesendet: Ein Klon von ihm sendet ebenfalls dorthin, oder dieser Server wurde auf einen früheren Stand zurückgesetzt. Deshalb wird keine ältere Kopie gelöscht. Das Senden geht weiter.', // 8bd6c48c
        'mrem.next.remote_foreign_copies': 'Verwendet kein anderer Server sie, klicken Sie auf „Dieser Server macht dort weiter…“. Sendet ein anderer weiter dorthin, beginnen Sie hier eine neue Ablage.', // b75884eb
        'mrem.why.remote_store_too_large': 'Die Liste der Kopien, die die Ablage an dem Ort führt, ist über die 2 GB hinausgewachsen, die dieser Server ihr gibt.', // dbda3302
        'mrem.next.remote_store_too_large': 'Beginnen Sie eine neue Ablage; die alte und ihre Kopien bleiben dort.', // ed9ec68d
        'mrem.why.engine_disk_low': 'Auf dem Datenträger dieses Servers ist zu wenig freier Speicherplatz. Die letzten Gigabyte bleiben für die Mail und die nächtlichen Kopien frei.', // c3432b83
        'mrem.next.engine_disk_low': 'Schaffen Sie Platz auf dem Datenträger. Das Senden geht dann von selbst weiter; das Zurückholen von Mail starten Sie selbst erneut.', // 651044d7
        'mrem.why.remote_copy_gone': 'Die gewählte Kopie ist nicht mehr an dem Ort.', // 99261655
        'mrem.next.remote_copy_gone': 'Wählen Sie einen anderen Tag.', // 4bf8910f
        'mrem.why.remote_time_limit': 'Es dauerte länger, als ein Durchgang darf. Was dort angekommen ist, bleibt.', // b76eb065
        'mrem.next.remote_time_limit': 'Es geht beim nächsten Durchgang weiter.', // 5976212b
        'mrem.why.remote_stopped': 'Es wurde gestoppt.', // 10c1ef24
        'mrem.next.remote_stopped': 'Es geht beim nächsten Durchgang weiter.', // 5976212b
        'mrem.why.remote_interrupted': 'Das Panel oder der eigene Dienst des Servers wurde inzwischen neu gestartet.', // 40e85a3a
        'mrem.next.remote_interrupted': 'Es wird von selbst noch einmal ausgeführt.', // c8d8516a
        'mrem.why.remote_no_new_night': 'Dieser Server hat seit zwei Tagen keine neue nächtliche Kopie des Postfachs erstellt; deshalb gibt es nichts Neues zu senden.', // 02cee7d0
        'mrem.next.remote_no_new_night': 'Auf der Seite „Mail-Sicherungen“ steht, warum die nächtliche Kopie ausblieb.', // 3801aeaf
        'mrem.why.remote_waiting': 'Das Postfach wartet seit zwei Tagen darauf, an die Reihe zu kommen; Postfächer werden nacheinander gesendet.', // 4cb4721b
        'mrem.next.remote_waiting': 'Es geht von selbst weiter. Bleibt es so, ist die Leitung dorthin für so viel Mail zu langsam.', // 284a9ea1
        'mrem.why.remote_unchecked': 'Die Verbindung zu dem Ort brach ab, während dort etwas gesendet oder aufgeräumt wurde; deshalb ist nicht sicher, dass alles angekommen ist.', // 5c50c7b3
        'mrem.next.remote_unchecked': 'Die Kopien dort werden von selbst geprüft, und was fehlt, wird erneut gesendet.', // c8d7aa7a
        'mrem.why.remote_store_empty': 'Die Einstellungsdatei der Ablage dieses Postfachs an dem Ort ist leer; das geschieht, wenn dort beim Schreiben der Strom ausfällt. Ohne diese Datei können die Kopien dort nicht geöffnet werden, auch nicht mit der richtigen Passphrase.', // 53120603
        'mrem.next.remote_store_empty': 'Fragen Sie, wer den Ort verwaltet, ob die Datei „config“ im Ordner des Postfachs aus einer Sicherung dort zurückgelegt werden kann; das Senden geht dann von selbst weiter. Wenn nicht, klicken Sie auf die Schaltfläche unten: Das Postfach wird dann noch einmal in eine neue Ablage gesendet.', // 8c0ab973
        'mrem.why.DESTINATION_NOT_AVAILABLE': 'Diese Domain darf den Ort nicht mehr verwenden.', // 7634b35e
        'mrem.next.DESTINATION_NOT_AVAILABLE': 'Wählen Sie oben einen anderen Ort, oder bitten Sie, wer ihn verwaltet, ihn wieder anzubieten.', // a16088df
        'mrem.why.other': 'Die Kopie konnte nicht gesendet werden.', // 152c50a1
        'mrem.next.other': 'Es wird von selbst erneut versucht. Bleibt es so, steht der Grund in der technischen Angabe auf der Seite des Administrators.', // 67d400df
    },
    mailboxConnection: {
        'mconn.lead': 'Was ein Mailprogramm (Outlook, Thunderbird, Apple Mail, ein Telefon) braucht, um dieses Postfach hinzuzufügen.', // a9a6c5ba
        'mconn.incoming': 'Eingehende Mail', // e30976b4
        'mconn.incomingAlt': 'Eingehende Mail, Alternative', // 15802ede
        'mconn.outgoing': 'Ausgehende Mail', // 14228dd8
        'mconn.password': 'Das Passwort ist das für dieses Postfach festgelegte; es wird hier nie angezeigt. Um ein neues festzulegen, verwenden Sie „Passwort…“ in der Zeile des Postfachs.', // ac48cb5a
        'mconn.passwordReadOnly': 'Das Passwort ist das für dieses Postfach festgelegte; es wird hier nie angezeigt. Ein neues kann nur festlegen, wer die Mail dieser Domain ändern darf.', // d595115d
        'mconn.copyAll': 'Alles kopieren', // 96e3f09a
        'mconn.copied': 'Kopiert.', // d249818e
        'mconn.copiedAll': 'Alles oben Stehende wurde ohne das Passwort kopiert: Fügen Sie es in eine Nachricht ein.', // 5a84f15a
        'mconn.copyFailed': 'Der Browser hat das Kopieren nicht erlaubt. Markieren Sie den Text und kopieren Sie ihn von Hand.', // 0e26edb0
        'mconn.smtpAuth': 'Ausgehende Mail erfordert die Anmeldung mit demselben Benutzernamen und Passwort.', // c7881819
        'mconn.reach.notHere.title': 'Mit diesen Einstellungen ist dieses Postfach noch nicht erreichbar', // 484ce589
        'mconn.reach.notHere.why': 'Auf diesem Server ist Mail (Postfix und Dovecot) nicht installiert; deshalb antwortet hier nichts auf Mailprogramme.', // 064a13f9
        'mconn.reach.notHere.next.admin': 'Installieren Sie Mail unter „Komponenten“.', // 62922d1b
        'mconn.reach.notHere.next.other': 'Bitten Sie den Serveradministrator, Mail zu installieren.', // 622c4bfc
        'mconn.reach.notHere.then': 'Dieses Fenster zeigt dann Einstellungen, die funktionieren, und sie lassen sich kopieren.', // 14df7b79
        'mconn.reach.maybe.title': 'Mit diesen Einstellungen ist dieses Postfach möglicherweise nicht erreichbar', // 2f053214
        'mconn.reach.nameUnset.why': 'Der Mailname dieses Servers ist noch nicht festgelegt; {name} ist also nur der übliche Name, nicht einer, den dieser Server bestätigt hat.', // cba1f0c5
        'mconn.reach.nameUnset.next.admin': 'Legen Sie den Mailnamen auf der Seite mit den Maileinstellungen fest.', // 7c50a11a
        'mconn.reach.nameUnset.next.other': 'Fragen Sie den Serveradministrator, welcher Servername zu verwenden ist.', // 46ac84a7
        'mconn.reach.nameUnset.then': 'Dieses Fenster zeigt dann den Mailnamen des Servers.', // 87c7be8c
        'mconn.reach.unconfirmed.why': '{name} ist nur der übliche Name für diese Domain; dieser Server hat ihn nicht für Mail gewählt und nicht geprüft.', // 8896efd5
        'mconn.reach.unconfirmed.next.admin': 'Geben Sie als Server für eingehende und ausgehende Mail den eigenen Mailnamen dieses Servers an; er steht auf der Seite mit den Maileinstellungen.', // 005f3418
        'mconn.reach.unconfirmed.next.other': 'Fragen Sie den Serveradministrator, welcher Servername zu verwenden ist.', // 46ac84a7
        'mconn.text.unconfirmed': 'Hinweis: Der Servername unten ist noch nicht bestätigt. Fragen Sie vor der Verwendung die Person, von der Sie diese Einstellungen haben.', // 6cc1adb3
        'mconn.text.title': 'Maileinstellungen für {address}', // 4a0df2ac
        'mconn.text.password': 'Passwort: das Ihnen gesondert mitgeteilte (nicht in dieser Nachricht)', // e7edd1f8
        'mconn.text.smtpAuth': '  Anmeldung: erforderlich, mit demselben Benutzernamen und Passwort', // c39d307a
    },
    mailboxRecovery: {
        'mrec.title': 'Wiederherstellungsadresse', // 522bf727
        'mrec.mailbox': 'Postfach', // 0a461c04
        'mrec.what': 'Vergisst die Person, die dieses Postfach verwendet, das Passwort, kann ein Link zum Zurücksetzen an diese Adresse gesendet werden. Wer die Mail an diese Adresse liest, kann das Passwort des Postfachs ändern; verwenden Sie deshalb eine Adresse, die nur diese Person liest, bei einem anderen Anbieter oder in einem anderen Postfach.', // 9b918b74
        'mrec.checking': 'Die Wiederherstellungsadresse wird gelesen…', // af7744f8
        'mrec.readFailed': 'Die Wiederherstellungsadresse konnte nicht gelesen werden; deshalb wird nichts angezeigt. Das bedeutet nicht, dass es keine gibt. Es wurde nichts geändert.', // c93cd7e3
        'mrec.state.none': 'Dieses Postfach hat keine Wiederherstellungsadresse. Ein vergessenes Passwort kann nur hier geändert werden, und zwar von Ihnen.', // 3b712953
        'mrec.state.pending': 'Wartet auf Bestätigung: Ein Link wurde an {address} gesendet ({time}). Die Adresse funktioniert erst, nachdem der Link geöffnet wurde (innerhalb von 24 Stunden). Wer handelt: die Person, die {address} liest.', // 8d75f01c
        'mrec.state.confirmed': 'Aktiv: {address}, bestätigt: {time}. Die Person kann auf der Seite unten einen Link zum Zurücksetzen anfordern.', // 5bc5fcfd
        'mrec.state.void.transferred': 'Nicht mehr aktiv: {address} wurde eingetragen, bevor die Domain zu einem anderen Abonnement oder Inhaber wechselte. Tragen Sie sie (oder eine andere Adresse) erneut ein, um die Wiederherstellung zu verwenden.', // ac9025c2
        'mrec.state.void.local_domain_changed': 'Nicht mehr aktiv: Die Domain von {address} wurde von diesem Server entfernt und wieder hinzugefügt; die Adresse kann also jetzt jemand anderem gehören. Tragen Sie sie nur dann erneut ein, wenn es noch die richtige Person ist.', // c32e20e2
        'mrec.address': 'Wiederherstellungsadresse', // 522bf727
        'mrec.addressHint': 'Eine Adresse, die die Person liest, nicht dieses Postfach selbst.', // efce6a6b
        'mrec.send': 'Speichern und Bestätigung senden', // c9076481
        'mrec.resend': 'Bestätigung erneut senden', // a01bb64a
        'mrec.sending': 'Wird gesendet…', // b8ed5279
        'mrec.remove': 'Wiederherstellungsadresse entfernen', // 4debbba3
        'mrec.removing': 'Die Wiederherstellungsadresse wird entfernt', // 2525e676
        'mrec.removeConfirmTitle': 'Die Wiederherstellungsadresse von {address} entfernen?', // c9b99d50
        'mrec.removeConfirmBody': 'Für dieses Postfach werden keine Links zum Zurücksetzen mehr gesendet, und bereits gesendete funktionieren nicht mehr. Das Postfach und sein Passwort ändern sich nicht.', // f42ddc4f
        'mrec.removed': 'Die Wiederherstellungsadresse wurde entfernt. Bereits gesendete Links funktionieren nicht mehr.', // a0f8c9e9
        'mrec.nothingToRemove': 'Dieses Postfach hatte keine Wiederherstellungsadresse mehr; deshalb wurde nichts geändert.', // 42af4eb5
        'mrec.sent': 'Gespeichert. Ein Bestätigungslink für {address} wurde an das Mailsystem übergeben; die Adresse funktioniert, nachdem er geöffnet wurde.', // 6f59c902
        'mrec.unchanged': 'Diese Adresse ist bereits die bestätigte Wiederherstellungsadresse; deshalb wurde nichts geändert und keine Nachricht gesendet.', // 281061bf
        'mrec.requestPage': 'Seite für ein vergessenes Postfachpasswort:', // d29e141e
        'mrec.copyPage': 'Adresse der Seite kopieren', // bec65b04
        'mrec.noMail.admin': 'Dieser Server kann für das Panel keine Mail senden; deshalb kann eine Wiederherstellungsadresse nicht bestätigt werden. Sorgen Sie dafür, dass der Maildienst auf diesem Server antwortet, und kommen Sie dann zurück.', // a1c5d17d
        'mrec.noMail.other': 'Dieser Server kann für das Panel keine Mail senden; deshalb kann eine Wiederherstellungsadresse nicht bestätigt werden. Bitten Sie Ihren Anbieter, den Maildienst des Servers in Ordnung zu bringen.', // ffa2b53c
        'mrec.close': 'Schließen', // 7d9eb7ac
        'mrec.failed': 'Die Wiederherstellungsadresse konnte nicht gespeichert werden.', // f42a3cbd
        'mrec.removeFailed': 'Die Wiederherstellungsadresse konnte nicht entfernt werden.', // 3e771ecf
        'mrec.page.requestTitle': 'Passwort des Postfachs vergessen?', // b07930d9
        'mrec.page.requestBody': 'Geben Sie die Adresse des Postfachs ein. Hat es eine bestätigte Wiederherstellungsadresse, wird dorthin ein Link zum Zurücksetzen gesendet. Er funktioniert 30 Minuten lang.', // 67ae26e4
        'mrec.page.mailbox': 'Adresse des Postfachs', // 64e9a020
        'mrec.page.requestSend': 'Link zum Zurücksetzen senden', // 708c5d67
        'mrec.page.requestSending': 'Wird gesendet…', // b8ed5279
        'mrec.page.requestDone': 'Hat dieses Postfach eine bestätigte Wiederherstellungsadresse, ist ein Link zum Zurücksetzen dorthin unterwegs. Sehen Sie in jenem Posteingang (und im Spam-Ordner) nach. Kommt nichts an, hat das Postfach möglicherweise keine Wiederherstellungsadresse: Bitten Sie, wer Ihre Mail verwaltet, das Passwort zu ändern.', // 8de8318d
        'mrec.page.confirmTitle': 'Wiederherstellungsadresse bestätigen', // cfe56410
        'mrec.page.confirming': 'Die Adresse wird bestätigt…', // 329c424d
        'mrec.page.confirmDone': 'Bestätigt. Wird das Passwort von {mailbox} vergessen, kann jetzt ein Link zum Zurücksetzen an diese Adresse gesendet werden. Das Postfach wurde benachrichtigt.', // b303171e
        'mrec.page.resetTitle': 'Neues Passwort für das Postfach wählen', // 726c0161
        'mrec.page.resetFor': 'Postfach: {mailbox}', // e9552ef6
        'mrec.page.password': 'Neues Passwort', // 3dd9df44
        'mrec.page.repeat': 'Neues Passwort wiederholen', // f97c5983
        'mrec.page.mismatch': 'Die beiden Passwörter stimmen nicht überein.', // bb612d83
        'mrec.page.resetHint': 'Nach dem Speichern werden Mailprogramme, die an diesem Postfach angemeldet sind, getrennt und fragen nach dem neuen Passwort. Das Postfach wird über die Änderung benachrichtigt.', // 7ddc7e3c
        'mrec.page.save': 'Passwort speichern', // e86cf7b8
        'mrec.page.saving': 'Wird gespeichert…', // 23e39291
        'mrec.page.resetDone': 'Das Passwort des Postfachs ist geändert. Melden Sie sich mit dem neuen Passwort an Ihrer Mail an.', // 29457929
        'mrec.page.sessionsNotEnded': 'Bereits angemeldete Mailprogramme konnten nicht getrennt werden; sie hören auf, wenn sie sich erneut verbinden.', // b2a05f52
        'mrec.page.sendingPaused': 'Der Versand aus diesem Postfach bleibt von Ihrem Anbieter angehalten. Bitten Sie ihn, ihn wieder freizugeben.', // 10818a10
        'mrec.page.sendingResumed': 'Der aus Sicherheitsgründen angehaltene Versand aus diesem Postfach ist wieder freigegeben.', // 0bca767f
        'mrec.page.sendingResumePending': 'Der aus Sicherheitsgründen angehaltene Versand aus diesem Postfach wird innerhalb weniger Minuten wieder freigegeben.', // 13d410cd
        'mrec.page.missing': 'Diese Seite braucht den Link aus Ihrer E-Mail. Öffnen Sie den Link genau so, wie er angekommen ist; wenn er abgeschnitten wurde, fordern Sie einen neuen an.', // 46c6efd2
        'mrec.page.unknown': 'Die Antwort ist nicht angekommen; deshalb ist nicht bekannt, ob die Änderung gespeichert wurde. Versuchen Sie, sich mit dem neuen Passwort an Ihrer Mail anzumelden; gelingt das nicht, fordern Sie einen neuen Link an.', // 0f333f77
        'mrec.page.newLink': 'Neuen Link anfordern', // 7b60613c
        'err.mailbox_recovery_address_invalid': 'Die Wiederherstellungsadresse ist keine gültige E-Mail-Adresse; deshalb wurde nichts geändert. Geben Sie eine vollständige Adresse ein, zum Beispiel name@example.com.', // 5949d6c7
        'err.mailbox_recovery_address_self': 'Ein Postfach kann nicht seine eigene Wiederherstellungsadresse sein; deshalb wurde nichts geändert. Verwenden Sie die Adresse eines anderen Postfachs, das die Person liest.', // 5c0ddc42
        'err.mailbox_recovery_too_many': 'Zu viele Bestätigungsnachrichten für dieses Postfach oder von Ihrem Konto; deshalb wurde nichts gesendet. Warten Sie eine Stunde und versuchen Sie es dann erneut.', // 84e47495
        'err.mailbox_recovery_link_invalid': 'Dieser Link ist nicht mehr gültig: Er wurde verwendet, durch einen neueren ersetzt, ist abgelaufen, oder das Postfach hat sich geändert. Es wurde nichts geändert. Fordern Sie einen neuen Link an.', // b01eb8db
        'err.mailbox_recovery_login_disabled': 'Dieses Postfach kann sich im Moment nicht anmelden (es ist gesperrt oder ausgeschaltet); deshalb wurde sein Passwort nicht geändert. Fragen Sie Ihren Anbieter.', // 6399e8f0
        'err.mailbox_recovery_result_unknown': 'Es ist nicht bekannt, ob das neue Passwort gesetzt wurde: Der Server hat nicht rechtzeitig geantwortet. Versuchen Sie, sich mit dem neuen Passwort anzumelden; funktioniert es nicht, fordern Sie einen neuen Link an.', // 4d2accbb
        'err.mailbox_recovery_busy': 'Auf dem Server läuft gerade eine andere Mail-Änderung; deshalb wurde das Passwort nicht geändert, und der Link funktioniert weiterhin. Versuchen Sie es in einer Minute erneut.', // fc068d05
        'err.mailbox_recovery_mail_not_sent': 'Die Wiederherstellungsadresse wurde gespeichert, aber das Mailsystem des Servers hat die Bestätigungsnachricht nicht angenommen; deshalb wurde sie nicht gesendet. Klicken Sie in einigen Minuten auf „Bestätigung erneut senden“; schlägt es weiter fehl, prüft der Administrator den Maildienst.', // f0a0191f
    },
    monitoringAlerts: {
        'malert.title': 'Warnmeldungen', // f62e9267
        'malert.newCount': '{n} neu', // 7dc9378f
        'malert.none': 'Keine Warnmeldungen in den letzten 30 Tagen. Ein Problem, das länger als {n} Minuten dauert, wird hier aufgeführt.', // 7a6e731e
        'malert.checking': 'Die Warnmeldungen werden gelesen…', // 3eeee24a
        'malert.readFailed': 'Die Warnmeldungen konnten nicht gelesen werden; deshalb werden keine angezeigt. Das bedeutet nicht, dass es keine gibt. Es wurde nichts geändert.', // bf98ef54
        'malert.ongoing': 'dauert an seit {time}', // 1a55863f
        'malert.ended': '{start} – {end}', // e8a71ac1
        'malert.markSeen': 'Alle als gesehen markieren', // 02096395
        'malert.seenUnknown': 'Ob sie als gesehen markiert wurden, ist nicht bekannt. Die Liste wird erneut gelesen und zeigt, was auf dem Server steht.', // e821fd37
        'malert.mail.sent': 'Per E-Mail an die bestätigten Administratoren gesendet.', // 45af711b
        'malert.mail.none': 'Nur hier angezeigt: Warnmeldungen per E-Mail sind ausgeschaltet.', // 65c05bf0
        'malert.mail.pending': 'Wird per E-Mail gesendet…', // 1a90e872
        'malert.mail.suppressed': 'Nicht per E-Mail gesendet: Dasselbe Problem wurde in den letzten sechs Stunden gemeldet, in dieser Stunde wurden schon vier Warnmeldungen gesendet, oder alle Administratoren haben gewählt, keine E-Mails zu erhalten („Mein Konto“ → „Benachrichtigungen“).', // 4d96045b
        'malert.mail.not_confirmed': 'Nicht per E-Mail gesendet: Noch kein Administrator hat eine E-Mail-Adresse bestätigt („Einstellungen für Warnmeldungen“, unten).', // b14e1ae6
        'malert.mail.not_available': 'Nicht per E-Mail gesendet: Dieser Server hat kein Mailsystem, dem das Panel Mail übergeben kann.', // 6865924d
        'malert.mail.failed': 'Nicht per E-Mail gesendet: Das Mailsystem hat sie abgelehnt ({detail}). Es wird nicht erneut versucht; die Mail-Warteschlange zeigt, warum.', // b1793ac2
        'malert.panelDown': 'Warnmeldungen kommen von diesem Panel. Während das Panel oder der Server steht, werden keine angezeigt oder gesendet; verwenden Sie deshalb für Ihre wichtigen Websites zusätzlich eine externe Verfügbarkeitsprüfung.', // 5e7a2041
        'malert.settings': 'Einstellungen für Warnmeldungen', // 95d9bc24
        'malert.delay': 'Warnen, wenn ein Problem länger dauert als', // aea076ab
        'malert.minutes': '{n} Minuten', // 9a36ae74
        'malert.email': 'Die Warnmeldungen per E-Mail an Administratoren mit bestätigter Adresse senden', // c84c0652
        'malert.emailTo': 'Warnmeldungen werden per E-Mail an {n} bestätigte {n|one=Administratoradresse|other=Administratoradressen} gesendet, höchstens vier E-Mails pro Stunde.', // 12ee3374
        'malert.emailNone': 'Kein Administrator hat eine bestätigte E-Mail-Adresse; deshalb werden Warnmeldungen nur hier angezeigt. Bestätigen Sie Ihre; die nächste Warnmeldung wird per E-Mail gesendet.', // 63bf09da
        'malert.emailNoAddress': 'Ihr Konto hat keine E-Mail-Adresse. Fügen Sie unter „Mein Konto“ eine hinzu und bestätigen Sie sie dann hier.', // 3c217d81
        'malert.emailUnconfirmed': 'Ihre Adresse ist noch nicht bestätigt. Bestätigen Sie sie unter „Mein Konto“ mit einem Klick; die nächste Warnmeldung wird dann per E-Mail an sie gesendet.', // 45fc0fcf
        'malert.openAccount': 'Mein Konto öffnen', // f5c5fb2f
        'malert.mailUnavailable': 'Dieser Server hat kein Mailsystem, dem das Panel Mail übergeben kann; deshalb können Warnmeldungen nicht per E-Mail gesendet werden und werden hier angezeigt. Wenn Sie die Mail-Komponenten (Postfix) installieren, wird E-Mail möglich.', // 531b3a3c
        'malert.siteChecks': 'Jede gehostete Website alle 5 Minuten von diesem Server aus prüfen', // 285461e6
        'malert.save': 'Einstellungen speichern', // 7f3a3b14
        'malert.saved': 'Gespeichert. Die nächste Prüfung, innerhalb einer Minute, verwendet diese Einstellungen.', // 6db1a841
        'malert.saveUnknown': 'Ob die Einstellungen gespeichert wurden, ist nicht bekannt. Sie werden erneut gelesen; prüfen Sie sie, bevor Sie wieder speichern.', // a803eb61
        'msvc.title': 'Dienste', // 604dce44
        'msvc.runningSince': 'läuft seit {time}', // 1ae02636
        'msvc.running': 'läuft', // c071cf5f
        'msvc.notRunning': 'läuft nicht ({state})', // 0d026873
        'msvc.restarts': '{n} {n|one=Neustart|other=Neustarts} in der letzten Stunde', // 768d5d66
        'msvc.cpu': 'CPU {value}', // 760659eb
        'msvc.memory': 'Arbeitsspeicher {value}', // 9ab43e83
        'msvc.checking': 'Der erste Messwert trifft innerhalb einer Minute nach dem Start des Panels ein; diese Liste aktualisiert sich von selbst.', // 9091782e
        'msvc.unreadable': 'Die Dienste konnten gerade nicht vom Server gelesen werden; deshalb wird ihr Zustand nicht angezeigt. Das bedeutet nicht, dass sie gestoppt wurden. Das Panel liest sie jede Minute erneut.', // b737b7fc
        'msvc.notScanned': 'Die Komponenten wurden noch nicht geprüft. Öffnen Sie einmal „Komponenten“; danach füllt sich diese Liste von selbst.', // 47d408b6
        'msvc.openComponents': 'Komponenten öffnen', // 6e8e28b3
        'msite.title': 'Websites', // bec8768f
        'msite.hint': 'Von jeder Website wird alle 5 Minuten von diesem Server selbst die Startseite abgerufen. Probleme außerhalb des Servers (DNS, Netzwerk) sind so nicht erkennbar; das leistet eine externe Verfügbarkeitsprüfung.', // 353f0c6b
        'msite.up': 'antwortet ({status}, {ms} ms)', // 883ed5db
        'msite.down': 'antwortet nicht seit {time}: {reason}', // b316b970
        'msite.reason.timeout': 'keine Antwort innerhalb von 10 Sekunden', // 35c8fd40
        'msite.reason.refused': 'der Webserver hat die Verbindung abgelehnt', // ea230495
        'msite.reason.tls': 'die sichere Verbindung ist fehlgeschlagen', // e73bb3df
        'msite.reason.closed': 'die Verbindung wurde geschlossen', // 19cd24be
        'msite.reason.http_5xx': 'sie hat mit einem Serverfehler geantwortet', // 9905bef9
        'msite.reason.error': 'die Anfrage ist fehlgeschlagen', // 8b006e29
        'msite.certDays': 'Zertifikat: noch {days} {days|one=Tag|other=Tage}', // aab85f96
        'msite.certExpired': 'Zertifikat abgelaufen', // 736101c0
        'msite.certInvalid': 'Zertifikat für diesen Namen nicht gültig', // 961554ee
        'msite.noCert': 'kein Zertifikat (HTTP)', // 44442c6f
        'msite.off': 'Die Prüfungen der Websites sind ausgeschaltet („Einstellungen für Warnmeldungen“).', // 781f264e
        'msite.waiting': 'Die erste Prüfung läuft innerhalb von fünf Minuten nach dem Start des Panels; diese Liste aktualisiert sich von selbst.', // 63e86233
        'msite.stale': 'zuletzt geprüft: {time}', // 4392d980
        'msite.readFailed': 'Die Prüfungen der Websites konnten nicht gelesen werden. Es wurde nichts geändert.', // 7ddfd31a
        'mmach.net': 'Netzwerk eingehend {rx}/s · ausgehend {tx}/s', // cb70e574
        'mmach.diskIO': 'Lesen {r}/s · Schreiben {w}/s', // 713dce00
        'mmach.busiest': 'Prozesse mit der höchsten Auslastung um {time} ({value}):', // 303dcaac
        'mmach.snapshotHint': 'Von selbst erfasst, als der Durchschnitt über 30 Sekunden 90 % erreichte; die Markierungen im Diagramm zeigen, wann.', // 871043f9
    },
    notifications: {
        'notif.title': 'Benachrichtigungen', // 78801183
        'notif.needsAction': 'Erfordert Ihr Handeln', // 9e59007e
        'notif.forInfo': 'Zu Ihrer Information', // ef1c63df
        'notif.readFailed': 'Ihre Benachrichtigungen konnten nicht gelesen werden; deshalb werden keine angezeigt. Das bedeutet nicht, dass es keine gibt. Es wurde nichts geändert.', // 71b69c46
        'notif.open': 'Seite öffnen, um es zu beheben', // 81bec96c
        'notif.openInfo': 'Öffnen', // ed077f3d
        'notif.seen': 'Als gesehen markieren', // 20383a22
        'notif.seenAll': 'Alle als gesehen markieren', // 02096395
        'notif.alerts': 'Auf diesem Server sind {n} Warnmeldungen der Überwachung offen.', // e5c1c3cb
        'notif.alertsOne': 'Auf diesem Server ist 1 Warnmeldung der Überwachung offen.', // cd537090
        'notif.alertsOpen': 'Überwachung öffnen', // 19ef7c4d
        'notif.emailedNote': 'Diese werden auch per E-Mail gesendet, wie Sie es unter „Mein Konto“ → „Benachrichtigungen“ gewählt haben.', // 9a0cf733
        'notif.prefs.title': 'Benachrichtigungen per E-Mail', // 02e56890
        'notif.prefs.desc': 'Jede Mitteilung wird immer im Panel angezeigt. Wählen Sie, welche Ihnen auch per E-Mail gesendet werden.', // 13c273da
        'notif.prefs.all': 'Alles', // 75304cf7
        'notif.prefs.allHint': 'Jede Mitteilung über Ihr Konto und das, was Sie verwalten.', // 6d67a60c
        'notif.prefs.action': 'Nur was mein Handeln erfordert', // 8aec57ff
        'notif.prefs.actionHint': 'Nur Mitteilungen, bei denen Sie handeln (zum Beispiel ein Limit erhöhen oder ein Enddatum verlängern).', // 7a8b1472
        'notif.prefs.none': 'Nichts', // 67e1bca0
        'notif.prefs.noneHint': 'Keine E-Mail. Sie sehen die Mitteilungen nur hier im Panel.', // 00afe3eb
        'notif.prefs.extra': 'Auch senden an (optional)', // 78d40c20
        'notif.prefs.extraHint': 'Eine weitere Adresse, die dieselbe E-Mail erhält, zum Beispiel ein gemeinsamer Support. Leer lassen für keine.', // bd76ef08
        'notif.badEmail': 'Geben Sie eine vollständige E-Mail-Adresse ein, oder lassen Sie das Feld leer.', // d260c14b
        'notif.prefs.saved': 'Ihre Auswahl für E-Mails wurde gespeichert.', // c571da3a
        'notif.prefs.failed': 'Ihre Auswahl für E-Mails konnte nicht gespeichert werden; deshalb hat sich nichts geändert.', // 38958a35
        'notif.prefs.checking': 'Ihre Auswahl für E-Mails wird gelesen…', // 0101957b
        'notif.prefs.readFailed': 'Ihre Auswahl für E-Mails konnte nicht gelesen werden. Es wurde nichts geändert; versuchen Sie es erneut.', // 0f1206d2
        'notif.prefs.noOwnEmail': 'Ihr Konto hat keine E-Mail-Adresse; deshalb erhält nur die zusätzliche Adresse (falls vorhanden) E-Mails. Fügen Sie Ihre Adresse auf dieser Seite im Abschnitt „E-Mail“ hinzu.', // a075b11c
        'notif.prefs.noMail': 'Dieser Server kann noch keine E-Mails senden; deshalb werden Mitteilungen nur im Panel angezeigt. Wer handelt: Der Administrator richtet Mail ein; danach beginnen die E-Mails von selbst.', // 280aa1b1
        'notif.prefs.impersonating': 'Sie sind gerade als diese Person unterwegs: Ihre Auswahl für E-Mails kann nur sie selbst ändern; deshalb wird sie angezeigt, kann hier aber nicht gespeichert werden.', // 52b08a65
        'notif.admin.title': 'Serverweite Einstellungen für Benachrichtigungen', // 9ebf6ea8
        'notif.admin.desc': 'Für den ganzen Server. Jede Person wählt ihre eigenen E-Mails weiterhin oben.', // b31e3d5c
        'notif.admin.expiry': 'Vor dem Ende eines Abonnements warnen', // 362a6c35
        'notif.admin.expiryHint': 'Der Kunde, sein Reseller und Sie werden so viele Tage vor dem Enddatum benachrichtigt und noch einmal am letzten Tag. Am Enddatum werden alle Dienste des Abonnements gesperrt; es wird nichts gelöscht.', // 14456d89
        'notif.admin.days': '{n} Tage vorher', // 8cd0d7bf
        'notif.admin.extraTitle': 'Zusätzliche Adresse je Art des Ereignisses (optional)', // 7f92c21a
        'notif.admin.extraHint': 'Eine Kopie jedes Ereignisses geht an diese Adresse, unabhängig davon, was die Personen gewählt haben. Leer lassen für keine.', // aa9966d9
        'notif.admin.group.monitoring': 'Warnmeldungen der Überwachung', // 1efd635f
        'notif.admin.group.account': 'Mitteilungen zu Konto und Nutzung', // 39596b3e
        'notif.admin.group.security': 'Sicherheitsereignisse', // 774b6e0e
        'notif.admin.saved': 'Die Einstellungen für Benachrichtigungen wurden gespeichert.', // 23f6c464
        'notif.admin.failed': 'Die Einstellungen für Benachrichtigungen konnten nicht gespeichert werden; deshalb hat sich nichts geändert.', // 3e5aa49c
        'notif.admin.checking': 'Die Einstellungen für Benachrichtigungen werden gelesen…', // c1badce8
        'notif.admin.readFailed': 'Die Einstellungen für Benachrichtigungen konnten nicht gelesen werden. Es wurde nichts geändert; versuchen Sie es erneut.', // 9350e867
    },
    panelSessions: {
        'psess.own.title': 'Angemeldete Sitzungen', // 4754732d
        'psess.own.desc': 'Jeder Browser, in dem dieses Konto angemeldet ist. Erkennen Sie einen nicht, beenden Sie die Sitzung und ändern Sie Ihr Passwort: Eine Passwortänderung meldet alle Sitzungen ab.', // 936e82a8
        'psess.checking': 'Die Sitzungen werden gelesen…', // 0cbeb96a
        'psess.readFailed': 'Die Sitzungen konnten nicht gelesen werden; deshalb werden keine angezeigt. Das bedeutet nicht, dass es keine gibt. Es wurde nichts geändert.', // 13147fac
        'psess.current': 'Dieser Browser', // 101f4d95
        'psess.unknownBrowser': 'Unbekannter Browser', // 7bcdf756
        'psess.lastUsed': 'Zuletzt verwendet: {time}', // 31250977
        'psess.notUsedYet': 'Seit dieser Aktualisierung des Panels nicht verwendet', // 196e4bb5
        'psess.signedIn': 'Angemeldet: {time}', // dbb5ff91
        'psess.from': 'von {address}', // 60a3a9ca
        'psess.openedBy': 'Geöffnet von {name} mit „Anmelden als“', // 5846ff37
        'psess.end': 'Beenden', // f4db1e48
        'psess.endOthers': 'Alle anderen Sitzungen beenden', // 8500e562
        'psess.endConfirm.title': 'Diese Sitzung beenden?', // 2a445dc0
        'psess.endConfirm.text': 'Der Browser, der sie verwendet, wird beim nächsten Schritt abgemeldet und muss sich erneut anmelden. Sonst ändert sich nichts.', // b55c1bd7
        'psess.endOthersConfirm.title': 'Alle anderen Sitzungen beenden?', // 7fa817ea
        'psess.endOthersConfirm.text': 'Jeder andere Browser, der an diesem Konto angemeldet ist, wird abgemeldet. Dieser Browser bleibt angemeldet.', // c3abed1a
        'psess.ending': 'Die Sitzung wird beendet', // 4175405a
        'psess.ended': 'Die Sitzung wurde beendet.', // 266dcb76
        'psess.endedMany': '{n} {n|one=Sitzung wurde|other=Sitzungen wurden} beendet.', // e6fb1c9b
        'psess.failed': 'Die Sitzung konnte nicht beendet werden.', // 42e9a0a4
        'psess.idleNote': 'Eine Sitzung, die {n} Minuten lang nicht verwendet wird, endet von selbst.', // fcc51ef5
        'psess.impersonating': 'Sie sind als ein anderes Konto angemeldet: Seine Sitzungen werden angezeigt, aber nur das Konto selbst kann sie beenden.', // 964dbb79
        'psess.onlyThis': 'Nur dieser Browser ist angemeldet.', // e8603b02
        'psess.all.title': 'Aktive Panel-Sitzungen (alle Konten)', // e7e5cc33
        'psess.all.desc': 'Wer jetzt an diesem Panel angemeldet ist. Das Beenden einer Sitzung meldet diesen Browser ab; um jemanden fernzuhalten, ändern Sie auch das Passwort oder sperren Sie das Konto.', // 329f7314
        'psess.all.none': 'Es ist keine andere Sitzung aktiv.', // 215d3aee
        'psess.customers.title': 'Sitzungen Ihrer Kunden', // 7e4a55ab
        'psess.customers.desc': 'Wo Ihre Kunden und deren Teammitglieder jetzt angemeldet sind. Das Beenden einer Sitzung meldet diesen Browser ab; um jemanden fernzuhalten, ändern Sie auch das Passwort oder sperren Sie das Konto.', // a3af5404
        'psess.customers.none': 'Keiner Ihrer Kunden ist jetzt angemeldet.', // 103eb121
        'psess.role.admin': 'Administrator', // 4194d170
        'psess.role.reseller': 'Reseller', // f5a46d56
        'psess.role.customer': 'Kunde', // b6c45863
        'pacc.title': 'Zugriff auf das Panel', // 161b1b54
        'pacc.desc': 'Wie lange eine unbenutzte Sitzung angemeldet bleibt und von welchen Adressen sich Administratoren anmelden dürfen. Für Kunden und Reseller gilt die Adressliste nicht.', // 763e0f1b
        'pacc.checking': 'Die Einstellungen für den Zugriff auf das Panel werden gelesen…', // d27faaf7
        'pacc.readFailed': 'Die Einstellungen für den Zugriff auf das Panel konnten nicht gelesen werden. Es wurde nichts geändert.', // c2c4e117
        'pacc.idle': 'Nach dieser Zeit ohne Nutzung abmelden', // 511e25c9
        'pacc.idleHint': 'Tippen, Klicken und Änderungen zählen als Nutzung; Seiten, die sich von selbst aktualisieren, nicht.', // 95543c31
        'pacc.minutes': '{n} Minuten', // 9a36ae74
        'pacc.hours': '{n} {n|one=Stunde|other=Stunden}', // e2f49aad
        'pacc.list': 'Adressen der Administratoren', // ebd0d844
        'pacc.listHint': 'Eine IP-Adresse oder ein Netzwerk pro Zeile (zum Beispiel 203.0.113.7 oder 203.0.113.0/24). Leer: Administratoren dürfen sich von überall anmelden.', // c27c8eed
        'pacc.yourAddress': 'Ihre jetzige Adresse: {address}', // 21dd5837
        'pacc.addMine': 'Meine Adresse hinzufügen', // 7d096d1d
        'pacc.mineMissing': 'Ihre Adresse steht nicht in der Liste. Beim Speichern würden Sie sich aussperren; deshalb lehnt das Panel es ab: Fügen Sie zuerst Ihre Adresse hinzu.', // 0a3037f5
        'pacc.loopback': 'Der Server selbst (127.0.0.1, ::1) ist immer erlaubt; ein SSH-Tunnel funktioniert also immer.', // c4a68c57
        'pacc.recovery.title': 'Wenn Sie sich aussperren', // 64638c22
        'pacc.recovery.text': 'Führen Sie auf dem Server als root den ersten Befehl aus: Administratoren dürfen sich dann von jeder Adresse anmelden, bis Sie den zweiten ausführen. Oder öffnen Sie einen SSH-Tunnel zum Server und melden Sie sich unter https://localhost mit dem Port des Panels an.', // bd8f26dd
        'pacc.recovery.open': 'Die Wiederherstellungsdatei ist auf dem Server vorhanden; deshalb gilt die Adressliste jetzt nicht: Administratoren dürfen sich von überall anmelden. Entfernen Sie sie, wenn Sie fertig sind:', // e927f143
        'pacc.save': 'Speichern', // 1509f561
        'pacc.saved': 'Zugriff auf das Panel gespeichert.', // b63e2849
        'pacc.failed': 'Der Zugriff auf das Panel wurde nicht gespeichert.', // b1576456
        'pacc.impersonating': 'Sie sind als ein anderes Konto angemeldet; kehren Sie zu Ihrem eigenen Konto zurück, um den Zugriff auf das Panel zu ändern.', // 64510842
    },
    programVirusScan: {
        'progscan.title': 'Virenprüfung hochgeladener Dateien', // e0c56d36
        'progscan.switch': 'Dieses Programm darf hochgeladene Dateien auf Viren prüfen lassen', // e6ef52f2
        'progscan.off': 'Aus: CelikPanel lässt dieses Programm nicht zum Virenscanner dieses Servers durch. Fragt es unter der Adresse, die das Panel angibt, weist der Server die Verbindung sofort ab. Sonst ändert sich für das Programm nichts.', // 466df02b
        'progscan.on': 'Ein: Das Programm schickt eine Datei selbst an den Scanner und entscheidet selbst, was es mit der Antwort macht. Dieser Schalter allein prüft die Dateien der Website nicht.', // 1d6699c4
        'progscan.account': 'Die Erlaubnis gilt für alles, was mit dem Konto dieser Website läuft: ihr Programm, ihr PHP und ihre geplanten Aufgaben.', // e4ece23c
        'progscan.restart': 'Beim Speichern wird das Programm neu gestartet, falls es läuft; es antwortet einen Moment lang nicht.', // 61a012c2
        'progscan.address': 'Die Adresse des Scanners', // 03077c88
        'progscan.socket': 'Socket', // a06def07
        'progscan.variable': 'Das Programm findet diese Adresse in der Variablen {name}.', // 77e4fd22
        'progscan.ownVariable': 'Die Variable {name} wurde für dieses Programm von Hand gesetzt. Dieser Wert bleibt, und das Programm verwendet ihn; Speichern startet es hier nicht neu. Um die Adresse oben zu verwenden, entfernen Sie Ihren Wert.', // 541edbc8
        'progscan.protocol': 'Die Adresse spricht das clamd-Protokoll: PING, VERSION und INSTREAM. Eine Datei darf höchstens {mb} MB haben; eine größere wird mit „size limit exceeded“ beantwortet.', // 66c47699
        'progscan.answers': 'Der Scanner antwortet ({program}).', // dde73b39
        'progscan.checking': 'Virenprüfung wird gelesen…', // 4b14cc32
        'progscan.unread': 'Ob dieses Programm den Virenscanner fragen darf, konnte nicht gelesen werden. Das Programm läuft wie zuvor.', // ac693ac9
        'progscan.serverUnread': 'Was auf dem Server gilt, konnte nicht gelesen werden; die Auswahl oben ist die gespeicherte.', // 45063820
        'progscan.again': 'Erneut lesen', // d8cb92fa
        'progscan.notApplied': 'Die gespeicherte Auswahl gilt auf dem Server noch nicht.', // 25b00698
        'progscan.byOwner': 'Der Administrator des Servers hat das Konto dieser Website von Hand zugelassen; deshalb darf ihr Programm den Scanner fragen, obwohl der Schalter aus ist. Nur der Administrator kann das zurücknehmen.', // de6ff99d
        'progscan.byOwnerLine': 'Nehmen Sie die Zeile des Kontos aus der Liste auf dem Server:', // 607ee6b9
        'progscan.apply': 'Erneut versuchen', // d8b8392e
        'progscan.none': 'Dieser Server hat keinen Virenscanner; das Programm erhält deshalb sofort die Antwort „nicht verfügbar“. Das Programm selbst funktioniert normal. Sobald der Administrator des Servers {program} unter Komponenten installiert, gilt die Auswahl von selbst; hier muss nichts erneut gespeichert werden.', // 9ad95f4c
        'progscan.install': '{program} installieren', // 3c07122f
        'progscan.getsReady': 'Der Scanner wird vorbereitet ({program}). Er antwortet in einer Weile von selbst; Sie müssen nichts tun. Bis dahin erhält das Programm die Antwort „nicht verfügbar“.', // 008b6505
        'progscan.stopped': 'Der Scanner läuft nicht ({program}); das Programm erhält deshalb sofort die Antwort „nicht verfügbar“. Der Administrator des Servers startet ihn auf seiner Seite unter Komponenten; hier muss nichts erneut gespeichert werden.', // 6c1cfbc9
        'progscan.openScanner': 'Seite von {program} öffnen', // 029ed118
        'progscan.scannerUnknown': 'Ob der Scanner antwortet, konnte gerade nicht gelesen werden.', // 63ecc65c
        'progscan.doorOff': 'Der Weg von CelikPanel zum Scanner wurde auf diesem Server von Hand ausgeschaltet; deshalb wird das Programm nicht durchgelassen. Der Administrator des Servers schaltet ihn wieder ein.', // b61d01e5
        'progscan.doorClosed': 'Der Scanner läuft, aber der Weg zu ihm antwortet nicht. Er wird alle paar Sekunden von selbst neu gestartet; bleibt diese Zeile stehen, sieht der Administrator des Servers nach der Ursache.', // ac0916bd
        'progscan.asRoot': 'Auf dem Server ausführen:', // 2138f375
        'progscan.progress': 'Virenprüfung hochgeladener Dateien · {name}', // e0cc38e3
        'progscan.step.save': 'Auswahl wird gespeichert', // 34706d9f
        'progscan.step.server': 'Auswahl wird auf dem Server angewendet', // ecd754f3
        'progscan.step.restart': 'Programm wird neu gestartet, falls es läuft', // d894aef2
        'progscan.done.on': 'Das Programm darf jetzt den Virenscanner fragen.', // d56a48a8
        'progscan.done.off': 'Das Programm wird nicht mehr zum Virenscanner durchgelassen.', // 11a5c8b1
        'progscan.done.restarted': 'Es wurde neu gestartet.', // 1392b31f
        'progscan.lost': 'Der Server hat nicht geantwortet. Die Seite wird erneut gelesen und zeigt die gespeicherte Auswahl.', // 997f2c44
        'err.PROGRAM_VIRUS_SCAN': 'Die Auswahl wurde nicht gespeichert. Die Seite zeigt, was jetzt gespeichert ist.', // e32daf4d
        'err.PROGRAM_VIRUS_SCAN.invalid_request': 'Die Auswahl wurde nicht gespeichert: Die Anfrage war unvollständig. Laden Sie die Seite neu und speichern Sie erneut.', // 6063c8fb
        'err.PROGRAM_VIRUS_SCAN.not_allowed': 'Die Auswahl wurde nicht gespeichert: Nur der Administrator des Servers kann sie ändern.', // d1ad14f7
        'err.PROGRAM_VIRUS_SCAN.no_program': 'Die Auswahl wurde nicht gespeichert: Diese Website hat kein Programm mehr.', // cf0b2ae3
        'err.PROGRAM_VIRUS_SCAN.busy': 'Die Auswahl wurde nicht gespeichert: Ein anderer Vorgang dieses Programms läuft noch. Er endet von selbst; speichern Sie danach erneut.', // 8ce6f439
        'err.PROGRAM_VIRUS_SCAN.server_unknown': 'Die Auswahl ist gespeichert, aber der Server hat nicht geantwortet; deshalb ist nicht bekannt, ob sie dort schon gilt. Die Seite zeigt es, sobald der Server antwortet. Lief das Programm, starten Sie es mit seiner eigenen Schaltfläche neu, damit es die Änderung kennt.', // 6b3ad065
        'err.PROGRAM_VIRUS_SCAN.server_refused': 'Die Auswahl ist gespeichert, aber der Server konnte sie nicht umsetzen. Auf der Seite steht „Erneut versuchen“; schlägt es wieder fehl, sagen Sie es dem Administrator des Servers.', // 4bec7625
        'err.PROGRAM_VIRUS_SCAN.restart': 'Die Auswahl ist gespeichert und gilt auf dem Server, aber das Programm konnte nicht neu gestartet werden und kennt die Änderung daher noch nicht. Starten Sie es mit seiner eigenen Schaltfläche neu.', // e9e6b5f2
    },
    saveWords: {
        'pendingOne': '1 Änderung nicht gespeichert. Es ändert sich nichts, bis Sie auf „Speichern“ klicken.', // 8580bb2b
        'pending': '{n} Änderungen nicht gespeichert. Es ändert sich nichts, bis Sie auf „Speichern“ klicken.', // 87b5907e
        'pendingSome': 'Änderungen nicht gespeichert. Es ändert sich nichts, bis Sie auf „Speichern“ klicken.', // 108687e4
        'save': 'Speichern', // 1509f561
        'saving': 'Wird gespeichert…', // 23e39291
        'savingNow': 'Ihre Änderungen werden gespeichert.', // 37ad52ca
        'discard': 'Verwerfen', // eb1a70e3
        'changed': 'Geändert', // 2a6141e4
        'changedFrom': 'Geändert: {from} → {to}', // a1f10ea6
        'on': 'ein', // b8d31e85
        'off': 'aus', // b4dc66dd
        'moved': 'Das wurde auf dem Server geändert, während Sie es bearbeitet haben; der Wert ist jetzt {value}. „Speichern“ schreibt Ihre Auswahl darüber.', // 6d33cc0f
        'takeServer': 'Wert des Servers verwenden', // c4bf04dd
        'stale': '„Speichern“ ist gesperrt, bis die Einstellungen erneut gelesen wurden.', // b1e07744
        'unknown': 'Die Verbindung brach ab, bevor die Antwort ankam; deshalb ist nicht bekannt, ob das gespeichert wurde. Es wurde nichts ein zweites Mal gesendet, und Ihre Änderungen sind noch hier. Prüfen Sie die aktuellen Einstellungen, bevor Sie erneut speichern.', // 97debf4c
        'leaveTitle': 'Ohne Speichern verlassen?', // 2190d03a
        'leaveLostOne': '1 Änderung auf dieser Seite, die nicht gespeichert wurde', // be11e09b
        'leaveLost': '{n} Änderungen auf dieser Seite, die nicht gespeichert wurden', // 776e6cad
        'leaveLostSome': 'Die Änderungen auf dieser Seite, die nicht gespeichert wurden', // 61cc39cb
        'leaveKept': 'Auf dem Server bleibt alles, wie es war; es wird nichts gespeichert.', // f1079493
        'leave': 'Ohne Speichern verlassen', // b732dc57
        'stay': 'Auf dieser Seite bleiben', // 3fcb2a5c
        'partTitle': 'Ohne Speichern schließen?', // e30d18d0
        'partLostOne': 'Dieser Teil enthält 1 nicht gespeicherte Änderung', // 22e2db6d
        'partLost': 'Dieser Teil enthält {n} nicht gespeicherte Änderungen', // 83d4b6b1
        'partLostSome': 'Dieser Teil enthält nicht gespeicherte Änderungen', // ea18b752
        'partClose': 'Schließen, ohne zu speichern', // bb5e6ee5
        'partStay': 'Geöffnet lassen', // 0575b4ad
        'lostMark': 'Geht verloren:', // 6ae8c5bd
        'keptMark': 'Bleibt:', // 53098cd0
    },
    serverMaintenance: {
        'mclock.title': 'Serverzeit', // c481efea
        'mclock.desc': 'Die Uhrzeit dieses Servers, seine Zeitzone und ob ein Zeitdienst sie richtig hält. Zertifikate, Mail und geplante Aufgaben hängen davon ab.', // bb4ff2b9
        'mclock.checking': 'Die Uhr des Servers wird gelesen…', // 5e3a34f0
        'mclock.failed': 'Die Uhr des Servers konnte nicht gelesen werden; deshalb wird nichts angezeigt. Es wurde nichts geändert.', // 9f6014d5
        'mclock.again': 'Erneut lesen', // d8cb92fa
        'mclock.now': 'Serverzeit: {time}', // ed117d57
        'mclock.zone': 'Zeitzone: {zone} (UTC{offset})', // 065dc8b8
        'mclock.zoneUnknown': 'Zeitzone: vom System nicht benannt (UTC{offset})', // d5e19bec
        'mclock.booted': 'Läuft seit {time}', // 867f6785
        'mclock.synced': 'Die Uhr wird von einem Zeitdienst synchronisiert.', // 212c2325
        'mclock.notSynced': 'Kein Zeitdienst hält diese Uhr richtig; deshalb kann sie abweichen. Dann können Zertifikate fehlschlagen („noch nicht gültig“), und Mail kann abgewiesen werden. Schalten Sie als Administrator die Zeitsynchronisierung in einem Terminal mit `sudo timedatectl set-ntp true` ein; `timedatectl` zeigt dann innerhalb weniger Minuten „System clock synchronized: yes“.', // 17941319
        'mclock.syncUnknown': 'Ob ein Zeitdienst diese Uhr richtig hält, konnte nicht gelesen werden. Prüfen Sie es in einem Terminal mit `timedatectl`.', // 666e5d36
        'mclock.zoneHint': 'Die Zeitzone wird in einem Terminal mit `sudo timedatectl set-timezone <Region/City>` geändert; nichts, was auf dem Server läuft, ist dafür auf das Panel angewiesen.', // 4eb9e05c
        'mproc.title': 'Prozesse mit der höchsten Auslastung', // b926f1d2
        'mproc.desc': 'Die {n} Prozesse, die in einer Sekunde die meiste Prozessorzeit verbraucht haben, und die {n}, die den meisten Arbeitsspeicher belegen, jetzt gelesen. Angezeigt werden nur der Programmname und sein Benutzer, nie die Befehlszeile.', // b4b84f51
        'mproc.checking': 'Die Prozesse werden eine Sekunde lang gemessen…', // f6d30a5f
        'mproc.failed': 'Die Prozesse konnten nicht gelesen werden; deshalb werden keine angezeigt. Es wurde nichts geändert.', // 48d918d9
        'mproc.again': 'Erneut messen', // 31794226
        'mproc.byCPU': 'Nach Prozessor', // 10690385
        'mproc.byMemory': 'Nach Arbeitsspeicher', // abd3427b
        'mproc.cpu': '{value} % CPU', // b6939d7f
        'mproc.total': 'Auf diesem Server laufen {n} Prozesse ({cpus} Prozessoren).', // d1db1969
        'mproc.hidden': 'Dieser Server verbirgt die Prozesse anderer Benutzer vor dem Panel (die Option hidepid von /proc); eine Liste würde hier also nur die eigenen des Panels zeigen. Als Administrator sehen Sie sie in einem Terminal mit `sudo top` oder `ps aux --sort=-%cpu | head -20`.', // 87a89c01
        'mproc.empty': 'In dieser Sekunde hat kein Prozess den Prozessor verwendet.', // e58d84e7
        'mproc.colName': 'Programm', // 90920d93
        'mproc.colUser': 'Benutzer', // b512d97e
        'mproc.colValue': 'Nutzung', // c36d819e
        'mproc.noKill': 'Um einen Prozess zu stoppen, starten Sie seinen Dienst auf der Seite „Komponenten“ neu, oder verwenden Sie `sudo kill <PID>` in einem Terminal.', // fc9c58ce
        'mreboot.title': 'Server neu starten', // 976274f6
        'mreboot.desc': 'Startet das Betriebssystem neu, zum Beispiel nach einer Kernel-Aktualisierung. Alle Websites, Postfächer, Datenbanken und dieses Panel stehen ein bis zwei Minuten still und starten von selbst wieder.', // f10aa479
        'mreboot.button': 'Server neu starten…', // eea4f05e
        'mreboot.confirmTitle': 'Diesen Server jetzt neu starten?', // 10b2b806
        'mreboot.confirmMessage': 'Alle Websites, Maildienste, Datenbanken und dieses Panel stehen ein bis zwei Minuten still und starten dann von selbst wieder.\nNicht gespeicherte Arbeit in anderen Sitzungen oder anderen Browser-Tabs geht verloren.\nDer Neustart wird abgelehnt, während eine Aktualisierung, eine Sicherung oder eine andere Änderung läuft.', // acb3c3f2
        'mreboot.confirm': 'Jetzt neu starten', // 09af1002
        'mreboot.progress': 'Der Server wird neu gestartet', // f3ebc66e
        'mreboot.step.check': 'Es wird geprüft, dass keine Aktualisierung, Sicherung oder andere Änderung läuft', // c658e338
        'mreboot.step.record': 'Der Neustart wird im Aktivitätsprotokoll vermerkt', // 912107fd
        'mreboot.step.schedule': 'Der Server wird zum Neustart aufgefordert', // 5e516676
        'mreboot.step.down': 'Es wird gewartet, bis der Server stoppt', // 848388b3
        'mreboot.step.up': 'Es wird gewartet, bis der Server wieder startet', // 94416c06
        'mreboot.step.verify': 'Es wird geprüft, ob der Server wieder gestartet ist', // f93f16fe
        'mreboot.downNote': 'Der Server stoppt jetzt seine Dienste. Niemand muss etwas tun.', // 549a21e1
        'mreboot.upNote': 'In etwa {seconds} s wieder da. Niemand muss etwas tun; dieses Fenster wartet.', // 69467838
        'mreboot.upLate': 'Es dauert länger als üblich (eine Prüfung des Datenträgers oder ein langsamer Start kann das verursachen). Noch muss niemand etwas tun; dieses Fenster wartet weiter.', // 3ac6e957
        'mreboot.done': 'Der Server ist neu gestartet, und das Panel antwortet wieder (läuft seit {time}).', // d736b747
        'mreboot.doneUnverified': 'Das Panel antwortet wieder, nachdem es gestoppt war; der Server ist also neu gestartet. Die Startzeit konnte nicht gelesen werden; melden Sie sich erneut an, wenn Sie dazu aufgefordert werden.', // 0dc6a903
        'mreboot.refused': 'Der Server wurde nicht neu gestartet.', // eeae7615
        'mreboot.notRestarted': 'Der Server ist nicht neu gestartet: Das Panel hat weiter geantwortet, und seine Startzeit hat sich nicht geändert. Sonst wurde nichts geändert. Versuchen Sie es erneut; geschieht es wieder, starten Sie in einem Terminal mit `sudo systemctl reboot` neu und sehen Sie sich danach `sudo journalctl -b -1 -n 50` an.', // e07ee54d
        'mreboot.noReturn': 'Der Server antwortet seit {minutes} Minuten nicht; deshalb ist nicht bekannt, ob er wieder gestartet ist. Öffnen Sie als Eigentümer die Konsole Ihres Anbieters für diesen Server und sehen Sie nach, was der Bildschirm zeigt (eine Prüfung des Datenträgers, eine Eingabeaufforderung beim Start oder ein Netzwerkproblem kann ihn aufhalten). Diese Seite funktioniert wieder, sobald der Server antwortet.', // fa8cc418
        'mreboot.lost': 'Die Antwort auf die Anforderung zum Neustart ging verloren; deshalb ist nicht bekannt, ob der Server neu startet. Noch muss niemand etwas tun: Warten Sie zwei Minuten und laden Sie diese Seite neu; die Karte mit den Neustarts und die Serverzeit sagen, wann er zuletzt gestartet ist.', // 9432febc
        'mcert.title': 'Zertifikate auf diesem Server', // f13d1acc
        'mcert.desc': 'Jedes Zertifikat, das dieser Server verwendet, wofür es verwendet wird, wann es abläuft und ob es sich von selbst erneuert. Zertifikate von Let\'s Encrypt erneuern sich automatisch.', // 50f9d967
        'mcert.checking': 'Die Zertifikate werden gelesen…', // aed723bf
        'mcert.failed': 'Die Zertifikate konnten nicht gelesen werden; deshalb werden keine angezeigt. Das bedeutet nicht, dass es keine gibt. Es wurde nichts geändert.', // 7e183773
        'mcert.again': 'Erneut lesen', // d8cb92fa
        'mcert.kind.panel': 'Dieses Panel', // 07b0bb2d
        'mcert.kind.default_https': 'Standard-HTTPS-Server', // ad80209b
        'mcert.kind.mail_host': 'Mailserver', // 2199aa61
        'mcert.source.letsencrypt': 'Let\'s Encrypt', // 3fc77638
        'mcert.source.uploaded': 'Hochgeladenes Zertifikat', // 63aea46e
        'mcert.source.self_signed': 'Selbstsigniert: Browser zeigen eine Warnung', // ef1442ce
        'mcert.source.external': 'Außerhalb von CelikPanel konfiguriert', // 6083fdae
        'mcert.source.none': 'Kein Zertifikat', // 66759cc0
        'mcert.source.unknown': 'Nicht bekannt', // 117adf01
        'mcert.default.reject': 'Es wird kein Zertifikat gezeigt: Eine Verbindung zu einer Adresse, die zu keiner Website gehört, wird abgelehnt.', // 1c8247d7
        'mcert.default.placeholder': 'Bei Adressen, die zu keiner Website gehören, wird ein Platzhalterzertifikat gezeigt, das keine Website nennt.', // bb62b35e
        'mcert.state.not_needed': 'Noch nicht nötig: Keine Website wird über HTTPS ausgeliefert.', // 11d47358
        'mcert.state.pending': 'Noch nicht eingerichtet.', // a833973d
        'mcert.state.failed': 'Der letzte Versuch, es einzurichten, ist fehlgeschlagen. Die Seite „Webserver“ zeigt, warum, und kann es erneut versuchen.', // e45563ac
        'mcert.state.owner': 'Die eigene Konfiguration des Eigentümers; CelikPanel lässt sie, wie sie ist.', // 3a25b680
        'mcert.state.unknown': 'Konnte gerade nicht gelesen werden. Lesen Sie in einer Minute erneut.', // 4cededd7
        'mcert.mail.pending': 'Noch kein Zertifikat für {name}. Bis es ausgestellt ist, zeigen Mailprogramme möglicherweise eine Warnung.', // cfd1710b
        'mcert.expires': 'Läuft am {date} ab (noch {days} {days|one=Tag|other=Tage})', // cc8216e9
        'mcert.expired': 'Abgelaufen am {date}', // 5bdf3f58
        'mcert.renew.automatic': 'Erneuert sich automatisch.', // fe4a3225
        'mcert.renew.manual': 'Wird von Hand erneuert: Setzen Sie das neue Zertifikat ein, bevor es abläuft.', // caf1f87f
        'mcert.renew.off': 'Die automatische Erneuerung ist für diese Website ausgeschaltet; auf ihrer Seite „SSL/TLS“ wird sie eingeschaltet.', // 226b1b14
        'mcert.renew.late': 'Es hätte inzwischen erneuert sein müssen. Die Seite „SSL/TLS“ der Website zeigt, warum das nicht geschehen ist, und kann es erneut versuchen.', // 7524efc4
        'mcert.renew.soon': 'Es läuft bald ab und erneuert sich nicht von selbst.', // 015d06bc
        'mcert.usedBy': 'Verwendet von: {list}', // 41e8eacf
        'mcert.use.panel': 'dieses Panel', // 525922da
        'mcert.use.default_https': 'Adressen, die zu keiner Website gehören', // 25673a06
        'mcert.use.mail_host': 'Mail (IMAP, POP3, SMTP)', // 65806202
        'mcert.use.website': 'die Website', // e4c56ea9
        'mcert.use.mail': 'Mail für mail.{name}', // 05c2e32b
        'mcert.noSites': 'Noch keine Website hat ein Zertifikat.', // 79b3078c
        'mcert.openSite': 'Ihre Seite „SSL/TLS“ öffnen', // 0fc50a5e
        'mcert.req.title': 'Zertifikatsanforderungen (CSR)', // f6ae1e36
        'mcert.req.desc': 'Für ein Zertifikat, das bei einer kostenpflichtigen Zertifizierungsstelle gekauft wird. CelikPanel erstellt den privaten Schlüssel auf diesem Server und behält ihn dort; Sie senden die Anforderung an die Zertifizierungsstelle. Zertifikate von Let\'s Encrypt brauchen das nicht.', // 5eadfdff
        'mcert.req.new': 'Zertifikatsanforderung erstellen…', // 75eac9bf
        'mcert.req.dialogTitle': 'Zertifikatsanforderung erstellen', // 505b402e
        'mcert.req.names': 'Hostnamen, einer pro Zeile', // 5bbd80fa
        'mcert.req.namesHint': 'Der erste Name ist der allgemeine Name (Common Name). Ein Platzhalter wird als *.example.com geschrieben. Höchstens 50.', // 1f416614
        'mcert.req.keyType': 'Schlüsseltyp', // 90bb1f8c
        'mcert.req.key.ecdsa-p256': 'ECDSA P-256 (empfohlen)', // 86236990
        'mcert.req.key.rsa-2048': 'RSA 2048', // da2ad3c5
        'mcert.req.key.rsa-3072': 'RSA 3072', // b8808169
        'mcert.req.key.rsa-4096': 'RSA 4096 (dauert einige Sekunden)', // df6916f3
        'mcert.req.make': 'Anforderung erstellen', // 12fb35a1
        'mcert.req.close': 'Schließen', // 7d9eb7ac
        'mcert.req.made': 'Die Anforderung ist fertig. Kopieren Sie sie oder laden Sie sie herunter und senden Sie sie an die Zertifizierungsstelle.', // ac7cb472
        'mcert.req.copy': 'Kopieren', // e21f935f
        'mcert.req.copied': 'Kopiert.', // d249818e
        'mcert.req.copyFailed': 'Der Browser hat das Kopieren nicht erlaubt; markieren Sie den Text und kopieren Sie ihn.', // d3dd0db9
        'mcert.req.download': '.csr herunterladen', // 019a3098
        'mcert.req.keyKept': 'Der private Schlüssel bleibt auf diesem Server in einer Datei, die nur root lesen kann ({path}). Er wird im Panel nie angezeigt.', // de0efe95
        'mcert.req.installLater': 'Wenn die Zertifizierungsstelle das Zertifikat sendet, verwenden Sie „Ausgestelltes Zertifikat installieren“: Das Panel prüft, ob es zum Schlüssel dieser Anforderung gehört, und installiert es auf der Website, mit dem Schlüssel, der diesen Server nie verlässt.', // 58b75276
        'mcert.req.install': 'Ausgestelltes Zertifikat installieren…', // f4822e66
        'mcert.inst.title': 'Das für {name} ausgestellte Zertifikat installieren', // af3cd368
        'mcert.inst.intro': 'Fügen Sie das Zertifikat ein, das die Zertifizierungsstelle gesendet hat (PEM, beginnt mit -----BEGIN CERTIFICATE-----). Kamen Zwischenzertifikate mit, fügen Sie sie darunter ein. Fügen Sie nie einen privaten Schlüssel ein: Der Schlüssel dieser Anforderung ist bereits auf diesem Server.', // 12b65743
        'mcert.inst.cert': 'Zertifikat (und Kette)', // 163fd64e
        'mcert.inst.file': 'Oder aus einer Datei lesen', // 1a3c64c5
        'mcert.inst.site': 'Website, für die es ist', // 0e91140c
        'mcert.inst.sitesChecking': 'Die Websites werden gelesen…', // 623c7e86
        'mcert.inst.sitesFailed': 'Die Websites konnten nicht gelesen werden; deshalb kann keine gewählt werden. Schließen Sie das Fenster und versuchen Sie es erneut.', // 1b144b43
        'mcert.inst.noSites': 'Es gibt noch keine Website. Fügen Sie zuerst die Website hinzu und installieren Sie dann das Zertifikat.', // 1190ed8d
        'mcert.inst.panelMail': 'Das eigene Zertifikat des Panels und das des Mailservers erneuern sich automatisch mit Let’s Encrypt; ein gekauftes Zertifikat gehört deshalb zu seiner Website, und die Mail dieser Domain verwendet es dann ebenfalls.', // 1d23a05e
        'mcert.inst.next': 'Fortfahren', // 31fbef16
        'mcert.inst.confirmTitle': 'Auf {site} installieren?', // 728fa697
        'mcert.inst.confirmMessage': 'Das Panel prüft zuerst, ob das Zertifikat für den Schlüssel dieser Anforderung ausgestellt wurde, jetzt gültig ist und alle Namen der Anforderung abdeckt; wenn nicht, ändert sich nichts. Dann ersetzt es das Zertifikat von {site}, lädt den Webserver neu und aktualisiert die Mail der Domain. Der private Schlüssel verlässt diesen Server nie.', // 626081ad
        'mcert.inst.confirm': 'Installieren', // 569ca49f
        'mcert.inst.progress': 'Das Zertifikat wird auf {site} installiert', // 6ba6fcd2
        'mcert.inst.done': 'Das Zertifikat ist installiert und wird auf {site} verwendet.', // b117f454
        'mcert.inst.failed': 'Das Zertifikat wurde nicht installiert.', // 53500ca4
        'mcert.req.failed': 'Die Anforderung konnte nicht erstellt werden.', // b09de666
        'mcert.req.none': 'Keine Anforderung wartet auf ihr Zertifikat.', // ad30e7bc
        'mcert.req.created': 'Erstellt am {date} · {key}', // a45b1437
        'mcert.req.fingerprint': 'Öffentlicher Schlüssel SHA-256: {value}', // fd21c0bf
        'mcert.req.show': 'Anforderung anzeigen', // 04bebfe3
        'mcert.req.hide': 'Anforderung ausblenden', // ca9b64f1
        'mcert.req.discard': 'Löschen…', // b163bbda
        'mcert.req.discardTitle': 'Die Anforderung für {name} löschen?', // 11d7839a
        'mcert.req.discardMessage': 'Ihr privater Schlüssel wird von diesem Server gelöscht; ein für diese Anforderung ausgestelltes Zertifikat kann also nicht mehr verwendet werden. Das kann nicht rückgängig gemacht werden.', // baf3d910
        'mcert.req.discardConfirm': 'Löschen', // eb1a70e3
        'mcert.req.discarding': 'Die Anforderung wird gelöscht', // 657743b6
        'mcert.req.discarded': 'Die Anforderung und ihr Schlüssel wurden entfernt.', // c1ebd366
        'mcert.req.lost': 'Es kam keine Antwort; deshalb ist nicht bekannt, ob es ausgeführt wurde. Es wurde nichts erneut gesendet; die Liste wird erneut gelesen und zeigt, was auf dem Server ist.', // 6a40437d
        'mcert.req.discardFailed': 'Die Anforderung konnte nicht gelöscht werden.', // 6c7fa83c
    },
    setupDNS: {
        'setup.blocker.mailEnrollmentBusy': 'Die Erneuerung für Mail läuft. Warten Sie, bis sie fertig ist, und prüfen Sie diesen Einrichtungsplan dann erneut.', // 00e8eee0
        'setup.blocker.mailEnrollment': 'Die unabhängige Erneuerung für Mail konnte nicht bestätigt werden. Der Administrator prüft den Erneuerungsdienst, die Einstellungen des Timers und ob die Versionen von Panel und Agent zusammenpassen, und prüft den Plan dann erneut.', // 5d50c394
        'setup.infrastructure.peerMailOwnName': 'Der Hostname für Mail des Partnerservers muss sein eigener Name sein. Er kann nicht der Name des Panels, der Mail oder des Nameservers dieses Servers sein und auch nicht die Zone selbst. Korrigieren Sie den Namen und prüfen Sie den Plan dann erneut.', // 78e9b678
        'setup.infrastructure.peerMailOutsideZone': 'Der Hostname für Mail des Partnerservers muss mit der DNS-Zone enden, die vorbereitet wird. Korrigieren Sie den Namen, oder lassen Sie ihn leer und fügen Sie den Eintrag dort hinzu, wo dieser Name verwaltet wird; prüfen Sie den Plan dann erneut.', // c68d814f
        'setup.infrastructure.reviewTitle': 'DNS-Einträge für die Serveradressen', // c4facfec
        'setup.infrastructure.reviewHelp': 'Das sind Infrastruktureinträge für diese Einrichtung. Übereinstimmende Einträge bleiben; neue werden unten angezeigt. Vorhandene Websites, Postfächer und andere DNS-Einträge bleiben erhalten. Widersprechen Änderungen des Eigentümers dem Plan, ist eine neue Prüfung nötig.', // 4d21edec
        'setup.infrastructure.recordName': 'Name', // dcd1d522
        'setup.infrastructure.recordType': 'Typ', // baaddf70
        'setup.infrastructure.recordValue': 'Wert', // 8e37953d
        'setup.infrastructure.recordAction': 'Aktion', // 64cff131
        'setup.infrastructure.keep': 'Behalten', // 183f00f4
        'setup.infrastructure.add': 'Hinzufügen', // 9fd728c6
        'setup.infrastructure.delegation': 'Delegieren Sie diese Zone bei Ihrem Registrar an die geprüften Nameserver und tragen Sie, wenn nötig, deren IP-Einträge (Glue) ein. Die Einrichtung ändert keine Einstellungen beim Registrar. Der sekundäre DNS-Server muss seine übertragene Kopie ausliefern, bevor dieses DNS-Paar als bereit gelten kann.', // 63de9473
        'setup.infrastructure.accessRequired': 'Der nötige öffentliche DNS-Eintrag wurde nicht bestätigt. Folgen Sie den Hinweisen zu Eintrag und DNS-Verwaltung oben; Zertifikatsanforderungen warten auf diese Prüfung.', // 07ec686f
        'setup.infrastructure.accessMismatch': 'Das öffentliche DNS hat eine Adresse geliefert, die nicht zu diesem Server gehört. Korrigieren Sie die betroffenen A/AAAA-Einträge dort, wo sie verwaltet werden; die Einrichtung prüft sie dann erneut.', // 26d09e05
        'setup.infrastructure.primaryRequired': 'Der Haupt-DNS-Server ist für diesen sekundären DNS-Server noch nicht bereit. Bereiten Sie den Haupt-DNS-Server und seine Übertragungsrechte vor; die Einrichtung prüft dieselbe Voraussetzung erneut.', // e38062e7
        'setup.infrastructure.unknown': 'Das Ergebnis der DNS-Veröffentlichung ist noch nicht bekannt. CelikPanel prüft genau den gespeicherten Vorgang. Fügen Sie die Zone nicht anderswo hinzu und starten Sie keine zweite Veröffentlichung, während das Ergebnis geprüft wird.', // 61f04da8
        'setup.infrastructure.invalid': 'Prüfen Sie die DNS-Zone und die Hostnamen der Server. Die Zone muss Ihnen gehören, die angeforderten Serveradressen enthalten und von diesem lokalen Haupt-DNS-Server ausgeliefert werden.', // 27a708a1
        'setup.infrastructure.conflict': 'Vorhandene DNS-Einträge oder der Besitz der Zone widersprechen diesem Plan. Prüfen Sie den gemeldeten Widerspruch und behalten Sie die Einstellungen des Eigentümers bei, bevor Sie einen überarbeiteten Plan vorbereiten.', // d69ce5a9
        'setup.kind.infrastructure_dns': 'DNS-Einträge für die Serveradressen vorbereiten: {target}', // 2da8569c
        'setup.kind.access_dns': 'Öffentliches DNS vor dem Ausstellen des Zertifikats bestätigen: {target}', // c4f8a8f6
        'setup.guide.accessDNSPeerPanel': 'Wenn Sie den Einrichtungsassistenten des Haupt-DNS-Servers verwenden, geben Sie dort den Hostnamen des Panels dieses Servers als Hostnamen des Panels des sekundären DNS-Servers an.', // 7e21205d
        'setup.guide.accessDNSExternalChecks': 'Prüfen Sie die öffentlichen A/AAAA-Antworten und die Delegierung bei dem Anbieter oder Haupt-DNS-Server, der diese Adresse verwaltet. Behalten Sie vorhandene Einträge bei. Ein AAAA-Eintrag ist optional; ist er vorhanden, muss er auf diesen Server zeigen.', // 75315e83
        'setup.guide.accessDNSRecord': 'Für die Ausstellung des Zertifikats ist dieser öffentliche A-Eintrag nötig: {domain} → {ip}.', // 068fe595
        'setup.guide.accessDNSMismatch': 'Die gefundene öffentliche Adresse gehört nicht zu diesem Server. Korrigieren Sie die betroffenen A/AAAA-Einträge; ein AAAA-Eintrag ist optional und muss, wenn vorhanden, auf diesen Server zeigen.', // 61cb16e3
        'setup.guide.accessDNSUnknown': 'Der öffentliche Eintrag wurde noch nicht bestätigt. Dieses Ergebnis allein sagt nicht, ob der Eintrag fehlt oder ein DNS-Server nicht erreichbar ist.', // 5a873d36
        'setup.guide.accessDNSSecondary': 'Bereiten Sie auf dem Haupt-DNS-Server {primary} ({primaryIP}) den nötigen Eintrag vor und erlauben Sie diesem sekundären DNS-Server, die Zone zu übertragen.', // a8b7cc39
        'setup.guide.peerRecordAsking': 'Dieser Server fordert diesen Eintrag über die autorisierte DNS-Verbindung beim Haupt-DNS-Server {primary} an. Der Haupt-DNS-Server fügt ihn seiner Zone hinzu, und der Eintrag gelangt durch Zonenübertragung ins öffentliche DNS; diese Seite aktualisiert sich von selbst.', // 2ae25c2d
        'setup.guide.peerRecordApplied': 'Der Haupt-DNS-Server {primary} hat diesen Eintrag auf Anforderung dieses Servers in {zone} erstellt. Sie müssen nichts weiter tun: Er verbreitet sich jetzt durch Zonenübertragung und Resolver-Caches im öffentlichen DNS, was einige Minuten dauern kann, und diese Prüfung ist von selbst bestanden, sobald der Eintrag sichtbar ist.', // ec3f663f
        'setup.guide.peerRecordPresent': 'Der Haupt-DNS-Server {primary} hat diesen Eintrag bereits in {zone}. Sie müssen nichts weiter tun: Diese Prüfung ist von selbst bestanden, sobald das öffentliche DNS damit antwortet; bis die Resolver-Caches ablaufen, kann das einige Minuten dauern.', // 1c6f33e7
        'setup.guide.peerRecordRefused.REMOTE_DNS_HOST_RECORD_CONFLICT': 'Der Haupt-DNS-Server {primary} hat diesen Eintrag nicht erstellt: Ein anderer Eintrag verwendet diesen Namen dort bereits, und der Haupt-DNS-Server behält die Einträge des Eigentümers. Prüfen Sie jenen Eintrag auf dem Haupt-DNS-Server („Domains“, „Eigener Name des Servers“) und korrigieren Sie ihn, oder fügen Sie diesen Eintrag von Hand hinzu.', // a5860d81
        'setup.guide.peerRecordRefused.REMOTE_DNS_HOST_RECORD_OUTSIDE_ZONE': 'Der Haupt-DNS-Server {primary} hat diesen Eintrag nicht erstellt: Der Name liegt in keiner Zone, die die Ersteinrichtung des Servers dort vorbereitet hat. Fügen Sie den Eintrag dort hinzu, wo dieser Name verwaltet wird, auf dem Haupt-DNS-Server oder bei Ihrem DNS-Anbieter.', // d2022734
        'setup.guide.peerRecordRefused.REMOTE_DNS_HOST_RECORD_ADDRESS': 'Der Haupt-DNS-Server {primary} hat diesen Eintrag nicht erstellt: Die Adresse ist nicht die, die seine DNS-Einstellungen für diesen Server kennen. Prüfen Sie die Adressen des DNS-Paars auf beiden Servern, oder fügen Sie den Eintrag von Hand hinzu.', // 5f86babe
        'setup.guide.peerRecordRefused.REMOTE_DNS_HOST_RECORD_ZONE_REVIEW': 'Der Haupt-DNS-Server {primary} hat diesen Eintrag nicht erstellt und nichts geändert: Seine Zone für diesen Namen kann jetzt keine Einträge von diesem Server annehmen (zum Beispiel ist sie mit DNSSEC signiert, oder jener Server kann nicht bestätigen, dass die Zone seine eigene ist). Prüfen Sie diese Zone auf dem Haupt-DNS-Server unter „Domains“, oder fügen Sie diesen Eintrag von Hand hinzu.', // 1463556c
        'setup.guide.peerRecordRefused.other': 'Der Haupt-DNS-Server {primary} hat diesen Eintrag nicht erstellt. Fügen Sie ihn von Hand auf dem Haupt-DNS-Server oder bei Ihrem DNS-Anbieter hinzu.', // ddf567fb
        'setup.guide.peerRecordUnsupported': 'Der Haupt-DNS-Server {primary} nimmt von diesem Server keine Anforderungen für Einträge an: Er verwendet eine ältere Version, oder die DNS-Verbindung wurde dort widerrufen. Fügen Sie den Eintrag von Hand auf dem Haupt-DNS-Server oder bei Ihrem DNS-Anbieter hinzu.', // 6e92180f
        'setup.guide.peerRecordUnknown': 'Die Anforderung dieses Eintrags beim Haupt-DNS-Server {primary} wurde noch nicht beantwortet; das ist kein Fehler. Dieser Server fragt von selbst erneut, höchstens alle zwei Minuten. Bleibt der Haupt-DNS-Server unerreichbar, fügen Sie den Eintrag von Hand hinzu.', // 9115f030
        'setup.guide.peerRecordNoChannel': 'Dieser Server hat keine autorisierte DNS-Verbindung zum Haupt-DNS-Server {primary}; deshalb wird der Eintrag nicht automatisch angefordert. Fügen Sie ihn von Hand hinzu.', // 98b50cb8
        'setup.guide.accessDNSPrepared': 'Die Einrichtung hat einen geprüften Eintragsplan für {zone}. Prüfen Sie, dass der Registrar die Zone an {primary} und {secondary} delegiert, mit passenden IP-Einträgen (Glue), und dass beide DNS-Server für die Zone antworten.', // 56f9edd0
        'setup.guide.accessDNSProvider': 'Erstellen oder korrigieren Sie diesen Eintrag bei dem DNS-Anbieter oder Haupt-DNS-Server, der ihn verwaltet. Sie müssen dafür unter „Domains“ keine Website erstellen.', // 3171fc72
        'setup.guide.accessDNSChecks': 'Prüfen Sie für beide autoritativen Server den DNS-Zugriff über TCP/UDP 53, die Delegierung, übereinstimmende A/AAAA-Einträge und den Inhalt der übertragenen Zone. Vorhandene Einträge müssen erhalten bleiben; fehlt ein AAAA-Eintrag, müssen Sie kein IPv6 hinzufügen.', // 4e209450
        'setup.guide.accessDNSResume': 'Diese Voraussetzung wird automatisch geprüft. Ist sie erfüllt, geht dieselbe Einrichtung weiter. Um die geprüften Namen oder Adressen zu ändern, verwenden Sie unten „Plan bearbeiten“.', // 456a1769
        'setup.guide.infrastructureDNS': 'Die geprüften Infrastruktureinträge in {zone} werden vorbereitet. Vorhandene übereinstimmende Einträge bleiben; es wird keine Kundenwebsite und kein Postfach erstellt.', // 056a4ca2
        'setup.guide.infrastructureDNSWaiting': 'Die DNS-Veröffentlichung wartet auf ihren DNS-Dienst oder auf die Bestätigung durch den Partnerserver. Prüfen Sie die gemeldete Voraussetzung, bevor Sie vorhandene Einträge ändern.', // fdf94828
        'setup.guide.infrastructureDNSPeer': 'Wurde der sekundäre DNS-Server {peer} ({peerIP}) noch nicht konfiguriert, starten Sie jetzt seine DNS-Einrichtung. Ist er bereits konfiguriert, prüfen Sie seine Übertragungsbeziehung und die DNS-Verbindung.', // ab019d65
        'setup.guide.primaryDNSWaiting': 'Dieser sekundäre DNS-Server wartet auf den Haupt-DNS-Server {primary} ({primaryIP}). Starten Sie die DNS-Konfiguration des Haupt-DNS-Servers oder schließen Sie sie ab und erlauben Sie diesem sekundären DNS-Server, seine Zonen zu übertragen. Die vollständige Hosting-Einrichtung des Haupt-DNS-Servers muss nicht zuerst fertig sein.', // 05bb3cfc
        'setup.mailChoice.loading': 'Die Frage zum Mailserver wird geladen…', // d3c57810
        'setup.mailChoice.loadFailed': 'Dieser Teil der Seite, die Frage zum Mailserver, konnte nicht geladen werden. Es wurde nichts geändert. Klicken Sie auf „Erneut versuchen“; Sie können Exim auch selbst in einem Terminal mit dem Befehl unten entfernen, und der Rest der Einrichtung funktioniert wie gewohnt.', // ccd287c8
    },
    setupMailChoice: {
        'setup.mailChoice.title': 'Dieser Server kam mit Exim, einem Mailserver. Welchen Mailserver soll dieser Server verwenden?', // 32ed4d0f
        'setup.mailChoice.postfix': 'Postfix (empfohlen)', // 8b95bf18
        'setup.mailChoice.postfixHelp': 'Exim wird entfernt, und diese Einrichtung richtet E-Mail mit Postfix ein.', // 080d1739
        'setup.mailChoice.remove': 'Exim entfernen…', // 25011b39
        'setup.mailChoice.keep': 'Exim behalten', // 21cf21a4
        'setup.mailChoice.keepHelp': 'Exim bleibt genau, wie es ist, und wird von Ihnen verwaltet. CelikPanel richtet auf diesem Server kein E-Mail ein. Sie können das später unter „Komponenten“ ändern.', // 18f96d47
        'setup.mailChoice.terminal': 'Selbst in einem Terminal entfernen', // 4a7ac8c6
        'setup.mailChoice.pending': 'Wie das letzte Entfernen von Exim ausgegangen ist, ist noch nicht bekannt. Diese Seite prüft von selbst weiter; Sie müssen sie nicht neu laden.', // 66fbb940
        'setup.mailChoice.confirmTitle': 'Exim entfernen?', // 6b6f69b3
        'setup.mailChoice.confirmIntro': 'CelikPanel entfernt Exim nur, wenn Sie es hier bestätigen. Beim Entfernen wird Folgendes gelöscht:', // f204c12d
        'setup.mailChoice.stays': 'Das Systemkonto Debian-exim, das die Pakete von Exim erstellt haben, bleibt auf dem Server.', // 5c77715f
        'setup.mailChoice.after': 'Danach kann „E-Mail“ gewählt werden, und diese Einrichtung richtet es mit Postfix ein.', // 06915d0f
        'setup.mailChoice.refused': 'CelikPanel kann Exim von hier aus nicht entfernen: Etwas auf diesem Server braucht es noch, oder die Paketverwaltung würde mehr als Exim entfernen. Es wurde nichts geändert. Entfernen Sie es selbst in einem Terminal (der Befehl steht unter der Frage); diese Seite bemerkt von selbst, wenn es weg ist.', // f3c58677
        'setup.mailChoice.refusedInstalls': 'Würde Exim entfernt, würde die Paketverwaltung {packages} installieren, denn das auf diesem Server installierte {needers} braucht einen Mailserver. Beim Entfernen wird nie etwas installiert; deshalb lehnt CelikPanel es ab. Es wurde nichts geändert.', // ed9c62f0
        'setup.mailChoice.refusedInstallsNext': 'Wer handelt: Sie, der Servereigentümer. Nächster Schritt: Wenn Sie {needers} nicht brauchen, entfernen Sie es selbst in einem Terminal mit diesem Befehl (die Paketverwaltung zeigt, was sie entfernt, und fragt vorher) und klicken Sie dann erneut auf „Exim entfernen…“. Oder behalten Sie Exim: Dann ändert sich nichts.', // 68f440b8
        'setup.mailChoice.refusedInstallsUnknown': 'Würde Exim entfernt, würde die Paketverwaltung stattdessen {packages} installieren. Beim Entfernen wird nie etwas installiert; deshalb lehnt CelikPanel es ab. Es wurde nichts geändert. Wer handelt: Sie, der Servereigentümer. Nächster Schritt: Finden Sie heraus, welches installierte Paket einen Mailserver braucht, entfernen Sie es selbst in einem Terminal und klicken Sie dann erneut auf „Exim entfernen…“. Oder behalten Sie Exim: Dann ändert sich nichts.', // 3cefa530
        'setup.mailChoice.refusedInstallsNow': 'Die Paketverwaltung würde jetzt {packages} installieren, und beim Entfernen wird nie etwas installiert; deshalb wurde nichts geändert. Das Fenster öffnet sich erneut und sagt, warum und was Sie tun können.', // 0939409d
        'setup.mailChoice.refusedOthers': 'Es wurde nichts geändert. Wer handelt: Sie, der Servereigentümer. Nächster Schritt: Entscheiden Sie zuerst über diese Pakete. Entfernen Sie sie entweder selbst in einem Terminal und klicken Sie dann erneut auf „Exim entfernen…“, oder entfernen Sie Exim selbst mit dem Befehl unter der Frage (die Paketverwaltung führt dann auch diese Pakete auf und fragt, bevor sie sie entfernt). Diese Seite bemerkt von selbst, wenn Exim weg ist.', // b1c79de3
        'setup.mailChoice.confirm': 'Exim entfernen', // e1a17cda
        'setup.mailChoice.progress': 'Exim wird entfernt', // 6f978520
        'setup.mailChoice.step.check': 'Es wird geprüft, ob Exim entfernt werden kann', // e32c91f6
        'setup.mailChoice.step.remove': 'Die Pakete von Exim und sein Einstellungsordner werden entfernt', // 465453ec
        'setup.mailChoice.step.removeNote': 'Das dauert meist weniger als eine Minute. Sie müssen nichts tun.', // 1f1c5112
        'setup.mailChoice.step.firewall': 'Die Firewall wird aktualisiert', // e1490134
        'setup.mailChoice.step.refresh': 'Die Programme dieses Servers werden erneut gelesen', // 94550a57
        'setup.mailChoice.done': 'Exim wurde entfernt. Diese Seite liest jetzt die Programme des Servers erneut; sobald sie zeigen, dass nichts anderes den Platz des Mailservers belegt, wird „E-Mail“ gewählt, und diese Einrichtung richtet es mit Postfix ein.', // 30c98855
        'setup.mailChoice.doneAlso': 'Ebenfalls entfernt, wie von Ihnen bestätigt: {packages}.', // 520ae824
        'setup.mailChoice.doneRemoved': 'Entfernte Pakete: {packages}.', // 369bf255
        'setup.mailChoice.doneKept': 'Eine Kopie von {n} {n|one=Datei|other=Dateien}, die Sie in den Einstellungen der entfernten Pakete hatten, ist in {dir}; nur root kann sie lesen.', // 0d590994
        'setup.mailChoice.keptTitle': 'Behalten', // c159e746
        'setup.mailChoice.refusedNow': 'Exim wurde nicht entfernt.', // d6d356f9
        'setup.mailChoice.blockedNext': 'Es wurde nichts geändert. Wer handelt: Sie, der Servereigentümer. Nächster Schritt: Tun Sie, was der Grund sagt, und klicken Sie dann erneut auf „Exim entfernen…“, oder entfernen Sie Exim selbst in einem Terminal. Die Einrichtung geht von selbst weiter, sobald Exim weg ist.', // d560705e
        'setup.mailChoice.unknown': 'Die Verbindung zum Panel ging verloren, während Exim entfernt wurde, und wie es ausgegangen ist, konnte noch nicht gelesen werden. Es wurde nichts erneut gesendet. Wer handelt: noch niemand. Diese Seite prüft weiter und bietet das Entfernen erst wieder an, wenn bekannt ist, wie es ausgegangen ist.', // c649f414
        'setup.mailChoice.busy': 'Ein anderes Programm verwendet gerade die Paketverwaltung (zum Beispiel die Suche des Panels nach Aktualisierungen oder eine Installation); deshalb konnte noch nicht geprüft werden, was mit Exim entfernt würde. Es wurde nichts geändert, und Sie müssen nichts tun: Dieses Fenster prüft alle paar Sekunden von selbst erneut.', // 819648ff
        'setup.mailChoice.held': 'Auf diesem Server läuft gerade eine andere Änderung (zum Beispiel unter „Komponenten“); deshalb konnten seine Programme gerade nicht erneut gelesen werden. Es wurde nichts geändert. Wer handelt: niemand; klicken Sie auf „Erneut versuchen“, wenn diese Änderung beendet ist.', // ce8d18e1
        'setup.mailChoice.alsoBsdMailx': 'Mit derselben Bestätigung wird auch bsd-mailx entfernt. Es stellt dem Terminal den Befehl mail bereit und braucht einen Mailserver auf diesem Server; deshalb geht es mit Exim (sonst würde die Paketverwaltung es behalten, indem sie einen anderen Mailserver installiert). Haben Sie seine Einstellungsdatei /etc/mail.rc geändert, wird vorher am selben Ort eine Kopie aufbewahrt. Sobald Postfix eingerichtet ist, können Sie es mit diesem Befehl wieder installieren:', // 81ea3974
        'setup.mailChoice.alsoUnused': 'Die Liste enthält auch {packages}. Das wurde automatisch installiert, nur für die hier entfernten Pakete, und nichts anderes auf diesem Server verwendet es; deshalb entfernt die Paketverwaltung es ebenfalls.', // b4888b3b
        'setup.mailChoice.after.firewall': 'Exim wurde entfernt. Danach konnte die Firewall nicht aktualisiert werden; sie lässt also möglicherweise noch die Ports zu, die Exim verwendet hat. Wer handelt: Sie, der Servereigentümer. Nächster Schritt: Öffnen Sie „Komponenten“ und prüfen Sie dort die Firewall, bevor Sie fortfahren. Diese Seite liest die Programme des Servers von selbst erneut.', // 7652748c
        'setup.mailChoice.after.mailFilter': 'Exim wurde entfernt. Danach konnten die Mailfilter nicht wieder verbunden werden. Wer handelt: Sie, der Servereigentümer. Nächster Schritt: Öffnen Sie „Komponenten“ und prüfen Sie dort den Mailfluss, bevor Sie fortfahren. Diese Seite liest die Programme des Servers von selbst erneut.', // 9b0f788b
        'setup.mailChoice.after.refresh': 'Das Entfernen von Exim hat den Server geändert, aber das Panel konnte die Programme des Servers nicht erneut lesen; deshalb ist noch nicht bekannt, ob Exim vollständig weg ist. Wer handelt: noch niemand. Diese Seite liest sie von selbst erneut; die Frage verschwindet, sobald sie zeigen, dass Exim weg ist.', // 29411b9a
        'setup.mailChoice.after.partial': 'Exim wurde gestoppt, aber nicht alle seine Pakete konnten entfernt werden. Wer handelt: Sie, der Servereigentümer. Nächster Schritt: Entfernen Sie Exim selbst in einem Terminal mit dem Befehl unter der Frage. Diese Seite bemerkt von selbst, wenn Exim weg ist.', // b0c3d6d9
        'setup.mailChoice.after.other': 'Das Entfernen von Exim hat den Server geändert, aber ein späterer Schritt wurde nicht abgeschlossen. Wer handelt: Sie, der Servereigentümer. Nächster Schritt: Öffnen Sie „Komponenten“ und prüfen Sie dort Exim. Diese Seite liest die Programme des Servers von selbst erneut.', // 05fb3f64
        'setup.mailChoice.changed': 'Es wurde nichts geändert: Was mit Exim entfernt würde, hat sich geändert, nachdem das Fenster es angezeigt hatte (ein anderer Paketvorgang lief, oder ein Paket wurde installiert oder entfernt). Wer handelt: Sie. Nächster Schritt: Lesen Sie, was das Fenster jetzt sagt; es öffnet sich von selbst erneut. Bestätigen Sie nur, wenn es Ihnen noch recht ist.', // 0169d43e
        'setup.mailChoice.simFailed': 'Es wurde nichts geändert: Die Paketverwaltung konnte nicht zeigen, was mit Exim entfernt würde. Wer handelt: Sie, der Servereigentümer. Nächster Schritt: Klicken Sie in einer Minute erneut auf „Exim entfernen…“. Schlägt es weiter fehl, führen Sie auf dem Server die eigene Prüfung der Paketverwaltung aus (apt-get check) und beheben Sie, was sie meldet.', // 088764db
        'setup.mailChoice.notConfirmable': 'Es wurde nichts geändert: Beim Entfernen sollte auch ein Paket mitgehen, das CelikPanel nie mit Exim entfernt. Wer handelt: Sie. Nächster Schritt: Klicken Sie erneut auf „Exim entfernen…“; das Fenster liest noch einmal, was entfernt würde.', // 09a9d49a
        'setup.mailChoice.unknownAnswer': 'Die Antwort des Panels zum Entfernen ist nicht angekommen; deshalb ist noch nicht bekannt, ob Exim entfernt wurde. Es wurde nichts erneut gesendet. Wer handelt: noch niemand. Diese Seite prüft den Vorgang weiter und liest die Programme des Servers erneut; „Exim entfernen…“ bleibt gesperrt, bis bekannt ist, wie er ausgegangen ist.', // 49ec8e79
        'setup.mailChoice.failedBeforeChange': 'Es wurde nichts geändert. Wer handelt: Sie, der Servereigentümer. Nächster Schritt: Klicken Sie in einer Minute erneut auf „Exim entfernen…“; schlägt es wieder fehl, entfernen Sie Exim selbst in einem Terminal mit dem Befehl unter der Frage.', // 1795fa27
    },
    siteLimitsLane: {
        'slim.event.memory': 'Die Programme haben ihren gesamten Arbeitsspeicher verbraucht ({time}); der Kernel hat insgesamt {count} Mal ein Programm gestoppt.', // 51839f86
        'slim.event.tasks': 'Die Programme haben ihr Prozesslimit erreicht ({time}); neue Prozesse konnten nicht starten, insgesamt {count} Mal.', // 24f135b3
        'slim.event.cpu': 'Die Programme wurden an ihrem Prozessorlimit verlangsamt ({time}); es wurde nichts gestoppt.', // eb9dae36
        'slim.event.tasks_peak': 'Die Programme haben ihr Prozesslimit erreicht (bei der Messung um {time} gesehen); der Kernel dieses Servers zählt nicht, wie oft, und auch nicht, ob ein neuer Prozess abgelehnt wurde.', // bf1dd033
        'slim.event.limitThen': 'Das Limit damals: {limit}.', // 3ac99b23
        'slim.place.restarting': 'läuft nicht: Es stoppt, und systemd startet es immer wieder; sein Protokoll sagt, warum (sudo journalctl -u {name})', // 2968cecd
        'slim.who.bound': 'der Standard des Servers, der auch für den Reseller gilt (höher wird er, wenn der Reseller ein eigenes Limit erhält)', // e27d16e0
        'slim.who.boundReseller': 'der Standard des Servers; der Serveradministrator kann ihn für Sie erhöhen', // 56c6e702
        'slim.kept.unverified': 'wieder gestartet; ob es dort läuft, wo es lief, ist noch nicht bekannt', // e374d0f9
        'slim.kept.not_answering': 'läuft dort, wo es lief, antwortet aber nicht mehr dort, wo es vorher gelauscht hat', // 06584e2e
        'slim.kept.look': '{unit}: {state}. Sehen Sie zuerst nach: sudo systemctl status {name} und sein Protokoll, sudo journalctl -u {name}. Klicken Sie dann auf „Erneut versuchen“: Es wird noch einmal geprüft, und nur ein Programm, das nicht dort läuft, wo es lief, wird neu gestartet.', // b8e87dde
        'slim.kept.runsNoPort': 'Dorthin zurückgelegt, wo sie liefen, und dort in Betrieb, aber sie lauschen auf keinem Port, wie das frühere Zurücklegen gemeldet hat: {list}. Soll ein Programm auf einem Port antworten, lesen Sie sein eigenes Protokoll (sudo journalctl -u mit seinem Namen).', // 791a510a
        'slim.dbOnUser': 'Datenbankbenutzer, deren eigener Standardwert am Benutzer selbst geändert wurde (vom Servereigentümer oder in der eigenen Sitzung des Benutzers; CelikPanel setzt ihn nicht erneut durch): {list}.', // 93460247
        'slim.kept.notRunning': '{unit} läuft jetzt nicht: Es wurde mit seiner früheren Datei dorthin zurückgelegt, wo es lief, ist dort aber nicht wieder gestartet. Lesen Sie sein eigenes Protokoll (sudo journalctl -u {name}) und klicken Sie dann auf „Erneut versuchen“, oder starten Sie es auf seiner Seite. Sonst wurde nichts geändert.', // 7482a9e0
        'slim.move.failedUnit': '{unit} lief innerhalb der Limits nicht: {reason}. Sein Protokoll sagt, warum: sudo journalctl -u {name}.', // ad538bf6
        'slim.move.back': 'Dorthin zurückgelegt, wo sie liefen, und wieder in Betrieb: {list}.', // 0a90c2bf
        'slim.move.backStopped': 'Zurückgelegt, wie sie waren, nicht in Betrieb (sie liefen auch vor der Übernahme nicht): {list}.', // 12b58511
        'slim.move.backNot': '{unit}: mit der früheren Datei zurückgelegt, aber {reason}. Auf der Karte steht, was zu tun ist.', // 6f9f5063
        'slim.reason.not_running': 'es lief {seconds} Sekunden nach dem Neustart nicht', // 3dac061d
        'slim.reason.restarting': 'es stoppte immer wieder, und systemd startete es immer wieder, {seconds} Sekunden lang nach dem Neustart', // 319fd89c
        'slim.reason.still_starting': 'es war {seconds} Sekunden nach dem Neustart noch beim Starten', // 7844fd62
        'slim.reason.not_in_slice': 'es lief {seconds} Sekunden nach dem Neustart nicht an seinem Platz', // 563dc96c
        'slim.reason.not_listening': 'es antwortete innerhalb von {seconds} Sekunden nicht wieder auf Port {ports}', // 07e01aea
        'slim.reason.not_listening_many': 'es antwortete innerhalb von {seconds} Sekunden nicht wieder auf allen seinen Ports ({ports})', // 405fecde
        'slim.reason.no_port_many': 'es antwortete innerhalb von {seconds} Sekunden auf keinem seiner Ports ({ports})', // 7e4c1508
        'slim.reason.restart_failed': 'das System hat den Neustart abgelehnt', // 8547a5de
        'slim.reason.write_failed': 'seine Datei konnte nicht geschrieben werden', // 0add3895
        'slim.reason.record_failed': 'die Aufzeichnung der Übernahme konnte nicht geschrieben werden', // 45cfa205
        'slim.reason.unread': 'wo es läuft, konnte nicht gelesen werden', // f0588ae4
        'slim.reason.ports_unread': 'ob es auf einem Port antwortet, konnte innerhalb von {seconds} Sekunden nicht gelesen werden', // 6b780d9d
        'slim.reason.other': 'es gibt einen Grund, für den diese Seite keine Worte hat; das Journal des Agents nennt ihn (sudo journalctl -u celikpanel-agent)', // e99a336a
        'slim.why.another_move': 'Gerade läuft eine andere Übernahme in die Limits einer Website; es wurde nichts geändert. Versuchen Sie es erneut, wenn sie fertig ist.', // e3019446
        'slim.why.site_busy': 'Die Website wird gerade geändert (zum Beispiel gelöscht); es wurde nichts übernommen. Lesen Sie ihre Seite in einer Minute erneut.', // 7c188c45
        'slim.why.kept_earlier': 'Eine frühere Übernahme konnte nicht vollständig zurückgenommen werden; deshalb wurde nichts Neues übernommen. Auf der Karte jener Website stehen jedes übrige Programm und der nächste Schritt.', // 94bcb55e
        'slim.why.unsupported': 'Dieser Server kann die Limits einer Website nicht einhalten; es wurde nichts übernommen.', // 16d31713
        'slim.why.update_running': 'Die Aktualisierung des Panels läuft gerade; es wurde nichts übernommen. Klicken Sie auf „Erneut versuchen“, wenn die Aktualisierung fertig ist.', // 0a975f7d
        'slim.why.update_unreadable': 'Es ist nicht bekannt, ob gerade eine Aktualisierung des Panels läuft: Eine ihrer Aufzeichnungen konnte nicht gelesen werden. Es wurde nichts übernommen. Das Journal des Agents nennt sie (sudo journalctl -u celikpanel-agent). Die nicht lesbare Aufzeichnung einer angeforderten Aktualisierung endet von selbst, spätestens 31 Minuten nach ihrer letzten Änderung; der eigene Ordner der Aktualisierung, sobald er gelesen werden kann.', // f7b746e3
        'err.SERVICE_APP.site_limits_update_running': 'Die Aktualisierung des Panels läuft gerade; es wurde nichts übernommen. Klicken Sie auf „Erneut versuchen“, wenn die Aktualisierung fertig ist.', // 0a975f7d
        'slim.why.other': 'Die Übernahme wurde nicht ausgeführt; es wurde nichts übernommen. Das Journal des Agents sagt, warum (sudo journalctl -u celikpanel-agent).', // 7218718e
        'limits.preview.sitesStopped.one': 'Die Programme von 1 Website verbrauchen jetzt mehr als ein gesenktes Limit. Beim Speichern wird ein Programm über dem Arbeitsspeicherlimit sofort gestoppt; am Prozesslimit startet kein neuer Prozess, und laufende laufen weiter:', // 29ea55e8
        'limits.preview.part.memory': '{used} Arbeitsspeicher belegt, neues Limit {limit}', // 2e49bf83
        'limits.preview.part.tasks': '{used} Prozesse, neues Limit {limit}', // ded3d6ed
        'limits.preview.more': '+{n} weitere', // 405502ba
        'rights.plan.narrowing.one': '1 Konto folgt diesem Tarif. Was wegfällt, läuft dort weiter, wo es verwendet wird, kann aber nicht mehr gewählt werden. Speichern?', // 1dd0ef3d
        'rights.plan.narrowingReseller.one': '1 Reseller folgt diesem Tarif, mit seinen Tarifen und Kunden. Was wegfällt, läuft dort weiter, wo es verwendet wird, kann aber nicht mehr gewählt werden. Speichern?', // 8cfdea9c
        'pnow.site_move_kept.body_tasks_none': 'Die geplanten Aufgaben der Website laufen nicht: Ihre crontab wurde geleert, und ihre Timer sind ausgeschaltet. Sie laufen wieder, wenn der Administrator auf der Karte der Website auf „Erneut versuchen“ klickt. Es geht nichts verloren: Die Aufzeichnung von CelikPanel bewahrt die crontab auf. Bis das geklärt ist, wird keine Website übernommen.', // 386bd3ea
        'pnow.site_move_kept.body_tasks_timers': 'Die geplanten Aufgaben der Website laufen als Timer innerhalb ihrer Limits; das Zurücklegen in cron wurde nicht abgeschlossen. Der Administrator klickt auf der Karte der Website auf „Erneut versuchen“. Es geht nichts verloren: Die Aufzeichnung von CelikPanel bewahrt die crontab auf. Bis das geklärt ist, wird keine Website übernommen.', // 1f56c282
        'pnow.site_move_kept.body_tasks_cron': 'Die geplanten Aufgaben der Website laufen wie bisher über cron; Timer-Dateien der Website sind übrig, ausgeschaltet. Der Administrator klickt auf der Karte der Website auf „Erneut versuchen“: Sie werden entfernt, wenn die crontab die aufgezeichneten Aufgaben der Website enthält (auf der Karte steht, was sonst zu tun ist). Bis das geklärt ist, wird keine Website übernommen.', // 4cbfc7f6
        'pnow.site_move_kept.body_stopped': 'Läuft jetzt nicht: {other}. Es wurde mit seiner früheren Datei dorthin zurückgelegt, wo es lief, ist aber nicht wieder gestartet. Der Serveradministrator liest das eigene Protokoll des Programms (sudo journalctl -u mit seinem Namen) und klickt dann auf der Karte der Website auf „Erneut versuchen“ oder startet es auf seiner Seite. Sonst wurde nichts geändert; bis das geklärt ist, wird keine Website übernommen.', // bf190a02
        'pnow.site_limits_unapplied.title_one': 'Neue Website-Limits haben 1 Website noch nicht erreicht', // 8d3adf27
        'pnow.site_limits_unapplied.body_one': 'Nach einer Änderung der Limits ({domain}) hat 1 Website noch ihre früheren Limits ({other}). CelikPanel versucht es jede Stunde erneut; dieser Hinweis verschwindet von selbst, sobald alle Websites die neuen haben.', // fd719524
        'pnow.site_limits_unapplied.title_unchecked': 'Es ist nicht bekannt, ob neue Website-Limits alle Websites erreicht haben', // b3d0b82f
        'pnow.site_limits_unapplied.body_unknown': 'Nach einer Änderung der Limits ({domain}) ist nicht bekannt, ob die neuen Limits angekommen sind bei: {unknown} ({why}). CelikPanel versucht es jede Stunde erneut; das Journal des Agents sagt, warum (sudo journalctl -u celikpanel-agent).', // 78e35128
        'pnow.site_limits_unapplied.title_mixed': 'Neue Website-Limits haben nicht alle Websites erreicht', // 9c850fb2
        'pnow.site_limits_unapplied.body_mixed': 'Nach einer Änderung der Limits ({domain}) gelten die früheren Limits noch für {lacking} ({other}); für {unknown} ist nicht bekannt, ob die neuen angekommen sind ({why}). CelikPanel versucht es jede Stunde erneut; dieser Hinweis verschwindet von selbst, sobald alle Websites die neuen haben.', // 9406d1f4
        'slim.sites.one': '1 Website', // ab62b342
        'slim.sites.many': '{n} {n|one=Website|other=Websites}', // 54a7deb8
        'slim.applyReason.unchecked': 'was ihre laufenden Programme belegen, konnte nicht gelesen werden', // 8505e4f7
        'slim.applyReason.kernel_differs': 'der Kernel hält noch die früheren Werte', // 2a5ab6dd
        'slim.applyReason.write_failed': 'ihre Limitdatei konnte nicht geschrieben werden', // 1d4ff685
        'slim.applyReason.refused': 'ihre Limitdatei wurde abgelehnt', // 0e211ead
        'slim.applyReason.out_of_range': 'die Limits liegen außerhalb des zulässigen Bereichs', // cfe48935
        'slim.applyReason.agent_unreachable': 'der Agent des Panels hat nicht geantwortet', // 20837d3a
        'slim.applyReason.agent_refused': 'der Agent des Panels hat die Änderung nicht übernommen', // 51a26dff
        'slim.applyReason.other': 'das Journal des Agents sagt, warum: sudo journalctl -u celikpanel-agent', // 8e117a40
        'slim.auto.running': 'Websites werden in ihre Limits übernommen ({done} / {total}) – Sie müssen nichts tun.', // 525506ec
        'slim.auto.notMoved': 'Das Panel konnte diese Website nicht von selbst in ihre Limits übernehmen; sie läuft also noch außerhalb davon, und es wird nicht von selbst erneut versucht.', // d54d2d17
        'slim.auto.why.unknown': 'Wie ihre Übernahme ausgegangen ist, ist dem Panel nicht bekannt (das Panel oder sein Agent wurde dabei möglicherweise gestoppt, oder der Server hat nicht geantwortet). Es wurde nichts ein zweites Mal übernommen; klicken Sie auf „Erneut versuchen“.', // b7a6b9b9
        'slim.auto.why.kept': 'Ihre letzte Übernahme wurde nicht abgeschlossen; das wurde inzwischen geklärt, und die Website blieb, wie sie jetzt ist. Klicken Sie auf „Erneut versuchen“.', // ae2b29b2
        'slim.auto.why.stayed': 'Ihre Programme laufen innerhalb ihrer Limits, aber ihre geplanten Aufgaben bleiben in cron: Eine Zeile hält die ganze crontab dort, und die Seite „Geplante Aufgaben“ der Website nennt sie. Klicken Sie auf „Erneut versuchen“, sobald diese Zeile geändert ist.', // f4b4d26f
        'slim.auto.why.failed': 'Die Übernahme wurde abgebrochen, und die Website wurde zurückgesetzt, wie sie war; sonst wurde nichts geändert. Das Journal des Agents sagt, warum (sudo journalctl -u celikpanel-agent); klicken Sie dann auf „Erneut versuchen“.', // a17cd200
        'slim.auto.why.waited': 'Der Server war stundenlang beschäftigt (eine andere Änderung, die Aktualisierung des Panels oder eine andere Übernahme); deshalb wurde die Website nicht übernommen; es wurde nichts geändert. Klicken Sie auf „Erneut versuchen“.', // 67963523
        'slim.auto.why.limits_unread': 'Die Limits dieser Website konnten im Panel nicht gelesen werden; deshalb wurde nichts geändert. Klicken Sie auf „Erneut versuchen“.', // fc6479c3
        'slim.auto.putBack': 'Ihre geplanten Aufgaben wurden absichtlich in cron zurückgelegt; deshalb lässt das Panel diese Website, wie sie ist, bis Sie sie hier wieder übernehmen.', // f48cffe6
        'pnow.site_auto_move_failed.title': '{domain} läuft nicht innerhalb ihrer Limits', // 847a9096
        'pnow.site_auto_move_failed.body': 'Das Panel konnte diese Website nicht von selbst in ihre Limits übernehmen; es wird nicht von selbst erneut versucht. Der Administrator klickt auf „Erneut versuchen“, sobald der unten genannte Grund behoben ist.', // ec07d1dd
        'pnow.site_auto_move_failed.action': 'Erneut versuchen', // d8b8392e
        'slim.auto.outside': 'Diese Website läuft außerhalb ihrer Limits, und das Panel übernimmt sie nicht noch einmal von selbst.', // 44d3cf77
        'slim.auto.why.outside_again': 'Sie lief innerhalb ihrer Limits und läuft jetzt wieder außerhalb davon; es wurde nichts geändert. Klicken Sie auf „Erneut versuchen“.', // 9ee75eed
        'slim.auto.why.outside': 'Das Panel arbeitet gerade nicht daran; es wurde nichts geändert. Klicken Sie auf „Erneut versuchen“.', // 0ce40582
        'slim.auto.why.notFinished': 'Die Übernahme brach ab, bevor die Website innerhalb ihrer Limits war, und meldete nicht, dass sie zurückgesetzt wurde; die Karte zeigt, wo jedes Programm jetzt läuft. Das Journal des Agents sagt, warum (sudo journalctl -u celikpanel-agent); klicken Sie dann auf „Erneut versuchen“.', // 8f9a8c23
        'slim.auto.why.programsBack': 'Ihre geplanten Aufgaben wurden in ihre Limits übernommen, aber ihre Programme liefen dort nicht an und wurden dorthin zurückgelegt, wo sie liefen. Das Journal des Agents sagt, warum (sudo journalctl -u celikpanel-agent); klicken Sie dann auf „Erneut versuchen“.', // dbb07218
        'slim.auto.why.tasksRefused': 'Ihre geplanten Aufgaben wurden nicht übernommen und laufen unverändert weiter über cron. Das Journal des Agents sagt, warum (sudo journalctl -u celikpanel-agent); klicken Sie dann auf „Erneut versuchen“.', // e37b5fa5
        'slim.auto.why.record': 'Die eigene Aufzeichnung des Panels zur Übernahme konnte stundenlang nicht gelesen oder geschrieben werden; deshalb wurde die Website nicht übernommen; es wurde nichts geändert. Das Journal des Panels sagt, warum (sudo journalctl -u celikpanel-panel); klicken Sie dann auf „Erneut versuchen“.', // a39c2d18
        'slim.auto.wait.update': 'Websites warten auf die Übernahme in ihre Limits ({done} / {total}): Die Aktualisierung des Panels wird installiert. Es geht von selbst weiter; Sie müssen nichts tun.', // e4a442a5
        'slim.auto.wait.wanted': 'Websites warten auf die Übernahme in ihre Limits ({done} / {total}): Das Panel hält sie für die von Ihnen angeforderte Aktualisierung zurück, bis zu 30 Minuten ab Ihrer Anforderung. Starten Sie die Aktualisierung jetzt erneut.', // 00ae3324
        'slim.auto.wait.host': 'Websites warten auf die Übernahme in ihre Limits ({done} / {total}): Auf dem Server läuft eine andere Änderung. Es geht von selbst weiter; Sie müssen nichts tun.', // 81eedd54
        'slim.auto.wait.move': 'Websites warten auf die Übernahme in ihre Limits ({done} / {total}): Die Übernahme einer anderen Website läuft. Es geht von selbst weiter; Sie müssen nichts tun.', // f05855fc
        'slim.auto.wait.site': 'Websites warten auf die Übernahme in ihre Limits ({done} / {total}): Eine Website wird gerade geändert. Es geht von selbst weiter; Sie müssen nichts tun.', // b6e72262
        'slim.auto.wait.record': 'Websites warten auf die Übernahme in ihre Limits ({done} / {total}): Die eigene Aufzeichnung des Panels zur Übernahme konnte nicht gelesen oder geschrieben werden. Das Panel versucht es von selbst erneut; bleibt es so, sagt sein Journal, warum (sudo journalctl -u celikpanel-panel).', // 4ce68ef3
        'pnow.site_auto_move_failed.body_outside': 'Diese Website läuft außerhalb ihrer Limits, und das Panel übernimmt sie nicht noch einmal von selbst. Der Administrator klickt auf „Erneut versuchen“.', // 42da66cf
        'pnow.site_auto_move_unread.title': 'Websites laufen noch nicht innerhalb ihrer Limits: Das Panel kann sie nicht lesen', // c2dd78ef
        'pnow.site_auto_move_unread.body': 'Seit einer Stunde kann das Panel die Websites nicht lesen, weil der Agent von CelikPanel nicht geantwortet hat; die Websites außerhalb ihrer Limits werden noch nicht übernommen. Der Administrator prüft den Agent: sudo systemctl status celikpanel-agent, und sein Journal: sudo journalctl -u celikpanel-agent. Das Panel liest alle 10 Minuten erneut und macht von selbst weiter, sobald es kann; dann verschwindet dieser Hinweis.', // b535066f
        'pnow.site_auto_move_unread.body_sites': 'Seit einer Stunde kann das Panel seine eigene Liste der Websites nicht lesen; deshalb werden die Websites außerhalb ihrer Limits noch nicht übernommen. Der Administrator liest das Journal des Panels: sudo journalctl -u celikpanel-panel. Das Panel liest alle 10 Minuten erneut und macht von selbst weiter, sobald es kann; dann verschwindet dieser Hinweis.', // 9ebd2966
        'pnow.site_auto_move_unread.action': 'Überwachung öffnen', // 19ef7c4d
        'slim.auto.wait.finishing': 'Websites warten auf die Übernahme in ihre Limits ({done} / {total}): Die Aktualisierung des Panels ist installiert, aber ihr letzter Schritt, das Wiedereinschalten der automatischen Zertifikatserneuerung (Certbot), ist nicht abgeschlossen. Der Server wiederholt diesen Schritt von selbst, bis zu dreimal; danach werden die Websites von selbst übernommen. Wird er nicht fertig, liest der Administrator das Journal der Wiederherstellung; es sagt, was ihn aufgehalten hat und wie es weitergeht: sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50.', // 65e315b6
        'slim.auto.wait.build': 'Websites warten auf die Übernahme in ihre Limits ({done} / {total}): Der Agent von CelikPanel läuft in einer anderen Fassung als das Panel. Das ist während der Aktualisierung des Panels für einen Moment normal und endet von selbst, wenn sie fertig ist; danach werden die Websites von selbst übernommen. Bleibt es so, liest der Administrator das Journal der Wiederherstellung; es sagt, was die Aktualisierung aufgehalten hat und wie es weitergeht: sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50.', // 0e060c6a
        'slim.auto.why.finishing': 'Die Website hat stundenlang auf die Übernahme gewartet, und die installierte Aktualisierung des Panels hat ihren letzten Schritt noch immer nicht abgeschlossen: das Wiedereinschalten der automatischen Zertifikatserneuerung (Certbot). Es wurde nichts übernommen. Der Administrator liest das Journal der Wiederherstellung; es sagt, was ihn aufgehalten hat und wie es weitergeht: sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50. Klicken Sie auf „Erneut versuchen“, sobald dieser Schritt erledigt ist.', // f8cb2ea4
        'slim.auto.why.build': 'Die Website hat stundenlang auf die Übernahme gewartet, weil der Agent von CelikPanel in einer anderen Fassung läuft als das Panel. Es wurde nichts übernommen. Normalerweise endet das von selbst, wenn die Aktualisierung des Panels fertig ist; da es schon so lange dauert, liest der Administrator das Journal der Wiederherstellung; es sagt, was die Aktualisierung aufgehalten hat und wie es weitergeht: sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50. Klicken Sie dann auf „Erneut versuchen“.', // 57a97c36
        'slim.why.update_finishing': 'Die Aktualisierung des Panels ist installiert, aber ihr letzter Schritt, das Wiedereinschalten der automatischen Zertifikatserneuerung (Certbot), ist nicht abgeschlossen; deshalb wurde nichts übernommen. Der Server wiederholt diesen Schritt von selbst, bis zu dreimal; wird er nicht fertig, liest der Administrator das Journal der Wiederherstellung; es sagt, was ihn aufgehalten hat und wie es weitergeht: sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50. Klicken Sie auf „Erneut versuchen“, sobald er erledigt ist.', // c620de57
        'slim.why.build': 'Der Agent von CelikPanel läuft in einer anderen Fassung als das Panel; deshalb wurde nichts übernommen. Das ist während der Aktualisierung des Panels für einen Moment normal und endet von selbst, wenn sie fertig ist; klicken Sie dann auf „Erneut versuchen“. Bleibt es so, liest der Administrator das Journal der Wiederherstellung: sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50.', // 04ff06cb
        'pnow.site_auto_move_unread.title_record': 'Websites laufen noch nicht innerhalb ihrer Limits: Das Panel kann seine eigene Aufzeichnung der Übernahmen nicht lesen', // 79e204e2
        'pnow.site_auto_move_unread.body_record': 'Die eigene Aufzeichnung des Panels zur Übernahme der Websites in ihre Limits (oder zu den Websites, deren Aufgaben absichtlich zurückgelegt wurden) kann nicht gelesen werden; deshalb wird keine Website von selbst in ihre Limits übernommen, und die Websites außerhalb ihrer Limits werden hier nicht einzeln genannt. Es wurde nichts geändert. Der Administrator liest das Journal des Panels: sudo journalctl -u celikpanel-panel. Sobald die Aufzeichnung gelesen werden kann, verschwindet dieser Hinweis, und die Websites außerhalb ihrer Limits werden hier mit „Erneut versuchen“ angezeigt.', // d0b6a784
        'slim.tasksOnly': 'Die geplanten Aufgaben der Website wurden in ihre Limits übernommen; ihre Programme nicht: {why}', // 7780b50f
        'slim.tasksOnly.another_move': 'Gerade läuft eine andere Übernahme in die Limits einer Website. Klicken Sie auf „Erneut versuchen“, wenn sie fertig ist.', // e451e3d7
        'slim.tasksOnly.site_busy': 'Die Website wird gerade geändert (zum Beispiel gelöscht). Lesen Sie ihre Seite in einer Minute erneut.', // 66d47474
        'slim.tasksOnly.kept_earlier': 'Eine frühere Übernahme konnte nicht vollständig zurückgenommen werden. Auf der Karte jener Website stehen jedes übrige Programm und der nächste Schritt.', // c3f5406b
        'slim.tasksOnly.unsupported': 'Dieser Server kann die Limits einer Website nicht einhalten.', // d8958d9f
        'slim.tasksOnly.update_running': 'Die Aktualisierung des Panels läuft gerade. Klicken Sie auf „Erneut versuchen“, wenn die Aktualisierung fertig ist.', // b1e7af41
        'slim.tasksOnly.update_unreadable': 'Es ist nicht bekannt, ob gerade eine Aktualisierung des Panels läuft, weil eine ihrer Aufzeichnungen nicht gelesen werden konnte. Das Journal des Agents nennt sie (sudo journalctl -u celikpanel-agent). Die nicht lesbare Aufzeichnung einer angeforderten Aktualisierung endet von selbst, spätestens 31 Minuten nach ihrer letzten Änderung; der eigene Ordner der Aktualisierung, sobald er gelesen werden kann. Klicken Sie dann auf „Erneut versuchen“.', // e0eaddf8
        'slim.tasksOnly.update_finishing': 'Die Aktualisierung des Panels ist installiert, aber ihr letzter Schritt, das Wiedereinschalten der automatischen Zertifikatserneuerung (Certbot), ist nicht abgeschlossen. Der Server wiederholt diesen Schritt von selbst, bis zu dreimal; wird er nicht fertig, liest der Administrator das Journal der Wiederherstellung: sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50. Klicken Sie auf „Erneut versuchen“, sobald er erledigt ist.', // 00aa0172
        'slim.tasksOnly.build': 'Der Agent von CelikPanel läuft in einer anderen Fassung als das Panel. Das ist während der Aktualisierung des Panels für einen Moment normal und endet von selbst, wenn sie fertig ist; bleibt es so, liest der Administrator das Journal der Wiederherstellung: sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50. Klicken Sie dann auf „Erneut versuchen“.', // 7628be4d
        'slim.tasksOnly.other': 'Der Agent hat diesen Teil nicht ausgeführt. Sein Journal sagt, warum (sudo journalctl -u celikpanel-agent).', // 50ac3244
        'slim.tasks.recoveryKept': 'Eine Übernahme der geplanten Aufgaben der Website wurde unterbrochen ({time}). Ihre Aufzeichnung bleibt erhalten, und die Aufgaben laufen jetzt nicht; klicken Sie oben auf „Erneut versuchen“, um sie abzuschließen.', // 6931c397
        'slim.tasks.recoveryKeptOther': 'Eine Übernahme der geplanten Aufgaben der Website wurde unterbrochen ({time}). Ihre Aufzeichnung bleibt erhalten; wie die Aufgaben jetzt laufen, steht oben. Klicken Sie oben auf „Erneut versuchen“, um sie abzuschließen.', // df03cc0b
    },
    sshPassword: {
        'sshpw.title': 'SSH-Anmeldung mit Passwort', // ef590b48
        'sshpw.desc': 'Ob man sich an diesem Server über SSH mit einem Passwort anmelden kann, wie es sshd selbst meldet. Schlüssel sind viel schwerer zu erraten oder zu stehlen als Passwörter.', // 39e69afb
        'sshpw.checking': 'Die eigenen Einstellungen von sshd werden gelesen…', // af193a83
        'sshpw.failed': 'Die Einstellungen von sshd konnten nicht gelesen werden; deshalb wird nichts angezeigt. Es wurde nichts geändert.', // 1966c9b0
        'sshpw.again': 'Erneut prüfen', // fb7099ad
        'sshpw.on': 'Die Anmeldung mit Passwort ist eingeschaltet. Wer ein Passwort errät oder stiehlt, kann sich über SSH anmelden.', // f01b062b
        'sshpw.off': 'Die Anmeldung mit Passwort ist ausgeschaltet. Über SSH kann man sich nur mit Schlüsseln anmelden.', // b9686a15
        'sshpw.partly': 'Die Anmeldung mit Passwort ist teilweise eingeschaltet: {method} fragt weiterhin nach einem Passwort.', // 15452748
        'sshpw.method.kbd': 'Anmeldung mit interaktiver Eingabe (keyboard-interactive)', // 178406fa
        'sshpw.unknown': 'Ob man sich mit Passwörtern anmelden kann, ist nicht bekannt: {detail}. Es wurde nichts geändert.', // f831996c
        'sshpw.unsupported': 'Dieser Server hat keinen OpenSSH-Server, den CelikPanel lesen kann; deshalb gibt es hier nichts anzuzeigen.', // 9cce3ef2
        'sshpw.decidedBy': 'Festgelegt durch {file}, Zeile {line}.', // fc4ecbcb
        'sshpw.decidedDefault': 'Keine Datei legt es fest; deshalb gilt der eingebaute Standard von sshd.', // e8aa586d
        'sshpw.root.yes': 'root kann sich auch mit einem Passwort anmelden.', // 3ac4b70a
        'sshpw.root.key': 'root kann sich nur mit einem Schlüssel anmelden.', // 726f6551
        'sshpw.root.no': 'root kann sich nicht über SSH anmelden.', // 35acf0b4
        'sshpw.root.forced': 'root kann über SSH nur festgelegte Befehle ausführen.', // 0546073a
        'sshpw.keys': 'Konten, die sich weiterhin mit einem Schlüssel anmelden können: {list}.', // 036413c4
        'sshpw.keysNone': 'Noch kein Administratorkonto kann sich mit einem Schlüssel anmelden.', // e3aa5a75
        'sshpw.keyCount': '{name} ({n} Schlüssel)', // 49fc0b06
        'sshpw.keyCountMany': '{name} ({n} Schlüssel)', // d33a405d
        'sshpw.dropIn.panel': 'Die Einstellung von CelikPanel steht in {path}.', // 5445b10d
        'sshpw.turnOff': 'Anmeldung mit Passwort ausschalten', // ed7d5108
        'sshpw.turnOn': 'Anmeldung mit Passwort wieder einschalten', // d5e40d9a
        'sshpw.blocked.include_order': 'sshd würde nicht die Einstellung von CelikPanel verwenden, weil {detail} zuerst gelesen wird. Ändern Sie diese Zeile selbst, oder verschieben Sie in sshd_config die Zeile „Include /etc/ssh/sshd_config.d/*.conf“ über deren eigene Einstellungen und prüfen Sie dann erneut.', // 5082c7aa
        'sshpw.blocked.include_orderNone': 'sshd würde die Einstellung von CelikPanel nicht lesen: In sshd_config fehlt vor den eigenen Einstellungen die Zeile „Include /etc/ssh/sshd_config.d/*.conf“. Fügen Sie sie selbst ganz oben ein und prüfen Sie dann erneut.', // b1ecf220
        'sshpw.blocked.match_block': 'Ein Match-Block in {detail} legt die Anmeldung mit Passwort für einige Verbindungen fest. CelikPanel ändert keine Match-Blöcke; bearbeiten Sie ihn selbst und prüfen Sie dann erneut.', // fd37a943
        'sshpw.blocked.no_key_account': 'Würden Passwörter jetzt ausgeschaltet, könnten alle ausgesperrt werden. Legen Sie Ihren öffentlichen Schlüssel in ~/.ssh/authorized_keys von root oder eines sudo-Benutzers ab, melden Sie sich einmal damit an und prüfen Sie dann erneut.', // ef077945
        'sshpw.blocked.pubkey_off': 'Die Anmeldung mit Schlüssel ist auf diesem Server ausgeschaltet (PubkeyAuthentication no). Würden auch Passwörter ausgeschaltet, wären alle ausgesperrt.', // 5f1f3c59
        'sshpw.blocked.drop_in_edited': '{detail} wurde von jemand anderem als CelikPanel geändert. CelikPanel lässt die Datei, wie sie ist; bearbeiten oder löschen Sie sie selbst.', // 103b2b3d
        'sshpw.blocked.drop_in_dir_missing': 'Der Ordner {detail} ist nicht vorhanden; deshalb hat CelikPanel keinen Ort für seine Einstellung.', // c65d4dfa
        'sshpw.blocked.config_unreadable': 'Die SSH-Konfiguration konnte nicht sicher gelesen werden: {detail}. Es wurde nichts geändert.', // 96014843
        'sshpw.blocked.other': 'Die Anmeldung mit Passwort kann jetzt nicht von hier aus ausgeschaltet werden. Es wurde nichts geändert.', // e20a3ae9
        'sshpw.confirmTitle': 'SSH-Anmeldung mit Passwort ausschalten?', // cdfbcc30
        'sshpw.confirmMessage': 'Bevor Sie bestätigen:\n1. Behalten Sie die SSH-Sitzung, die Sie jetzt offen haben. Schließen Sie sie nicht.\n2. Öffnen Sie ein NEUES Terminal und melden Sie sich mit Ihrem Schlüssel als {accounts} an.\n3. Bestätigen Sie hier erst, wenn das funktioniert.\n\nCelikPanel fügt eine Datei hinzu, {path}, prüft sie mit sshd und lädt SSH neu. Offene Sitzungen bleiben offen. Schlägt ein Schritt fehl, nimmt CelikPanel seine Änderung zurück.', // dbee0e63
        'sshpw.confirm': 'Anmeldung mit Passwort ausschalten', // ed7d5108
        'sshpw.progress': 'Die SSH-Anmeldung mit Passwort wird ausgeschaltet', // 8b81a94b
        'sshpw.onConfirmTitle': 'SSH-Anmeldung mit Passwort wieder einschalten?', // b11aca68
        'sshpw.onConfirmMessage': 'CelikPanel entfernt seine eigene Datei {path}, prüft die Konfiguration mit sshd und lädt SSH neu. Ihre eigenen Dateien werden nicht geändert.', // b34369ab
        'sshpw.onConfirm': 'Anmeldung mit Passwort wieder einschalten', // d5e40d9a
        'sshpw.onProgress': 'Die SSH-Anmeldung mit Passwort wird wieder eingeschaltet', // 491da9b2
        'sshpw.step.check': 'Es wird geprüft, dass nichts anderes den Server ändert', // 903e1a69
        'sshpw.step.apply': 'Die Einstellung wird geändert, mit sshd geprüft und SSH wird neu geladen', // 7c235358
        'sshpw.step.verify': 'Die Einstellungen von sshd werden erneut gelesen', // c9a60584
        'sshpw.done.off': 'Die Anmeldung mit Passwort ist ausgeschaltet. sshd nimmt jetzt nur noch Schlüssel an; Ihre offenen Sitzungen sind offen geblieben.', // 978a096d
        'sshpw.done.offNextStart': 'Die Anmeldung mit Passwort ist ausgeschaltet. SSH lief nicht; es verwendet die neue Einstellung, wenn die nächste Verbindung es startet.', // 509e11b2
        'sshpw.done.on': 'Die Anmeldung mit Passwort ist wieder eingeschaltet. Die Datei von CelikPanel wurde entfernt.', // 54022083
        'sshpw.done.onStillOff': 'Die Datei von CelikPanel wurde entfernt, aber Passwörter bleiben ausgeschaltet, weil {file} sie ausschaltet. Diese Datei gehört Ihnen; ändern Sie sie, wenn Sie Passwörter wollen.', // 002effa0
        'sshpw.done.unchanged': 'Es musste nichts geändert werden: {state}.', // f7b0f508
        'sshpw.rolledBack': 'Es blieb nichts geändert: {reason}{detail}. sshd läuft mit seinen bisherigen Einstellungen.', // ac79f6e5
        'sshpw.rollbackFailed': 'Ein Schritt ist fehlgeschlagen, und auch das Zurücknehmen der Änderung ist fehlgeschlagen: {reason}{detail}. Lassen Sie Ihre SSH-Sitzung offen und prüfen Sie die Datei {path} auf dem Server.', // 92f00988
        'sshpw.refused': 'Es wurde nichts geändert: {reason}{detail}', // 96fac4fa
        'sshpw.lost': 'Die Antwort ging verloren; deshalb ist nicht bekannt, ob sich die SSH-Anmeldung mit Passwort geändert hat. Lassen Sie Ihre jetzige SSH-Sitzung offen und klicken Sie auf „Erneut prüfen“.', // 7756cd45
        'sshpw.reason.validate_failed': 'sshd hat die Konfiguration nicht angenommen', // 8789ae3f
        'sshpw.reason.not_effective': 'auch mit der Einstellung ließ sshd weiterhin Passwörter zu, weil eine andere Datei entscheidet', // 5d70dabb
        'sshpw.reason.reload_failed': 'SSH konnte nicht neu geladen werden', // 57f6c9d9
        'sshpw.reason.confirm_failed': 'die Einstellungen von sshd konnten nach der Änderung nicht gelesen werden', // 7a0d378b
        'sshpw.reason.write_failed': 'die Einstellungsdatei konnte nicht geschrieben werden', // 88a8eb9c
        'sshpw.reason.remove_failed': 'die Einstellungsdatei konnte nicht entfernt werden', // e4e32c4d
        'sshpw.reason.changed': 'die Datei hat sich geändert, nachdem diese Seite sie angezeigt hat; klicken Sie auf „Erneut prüfen“', // e0706c36
        'sshpw.reason.config_invalid': 'sshd nimmt seine jetzige Konfiguration nicht an; deshalb hat CelikPanel nichts hinzugefügt', // dbafc3d7
        'sshpw.reason.busy': 'auf dem Server läuft gerade eine andere Änderung; versuchen Sie es erneut, wenn sie fertig ist', // 9ff94c42
        'sshpw.reason.other': 'der Server hat die Änderung abgelehnt', // 28deca90
        'sshpw.withoutPanel': 'Ohne CelikPanel kommt die Anmeldung mit Passwort zurück, wenn Sie dessen Datei löschen und SSH neu laden:', // b7f27b43
    },
    webSettings: {
        'web.title': 'Webserver', // 1643cf19
        'web.desc': 'Wie nginx diese Website ausliefert. Jede Änderung wird vor der Verwendung von nginx geprüft; lehnt nginx sie ab, bleiben die bisherigen Einstellungen, und die Website funktioniert weiter.', // d0db5393
        'web.checking': 'Die Webserver-Einstellungen werden vom Server gelesen…', // 3dc67b18
        'web.unknown': 'Die Webserver-Einstellungen konnten gerade nicht gelesen werden. Es wurde nichts geändert. Versuchen Sie es erneut.', // 3a54ff9f
        'web.unavailable': 'Eine Weiterleitungs-Website schickt jeden Besucher zu ihrem Ziel; deshalb hat sie keine Webserver-Einstellungen.', // d4b3c6c2
        'web.default': 'Standard', // 21b111cb
        'web.custom': 'Eigenes', // 494ca78f
        'web.saved': 'Gespeichert. nginx hat die neuen Einstellungen geprüft und verwendet sie jetzt.', // b187e12f
        'web.saveFailed': 'Die Webserver-Einstellungen wurden nicht gespeichert.', // 4bc8e932
        'web.progress': 'Die Webserver-Einstellungen von {name} werden gespeichert', // c12e6878
        'web.step.check': 'Die Werte werden geprüft', // f5d7eec3
        'web.step.save': 'Die Einstellungen werden aufgezeichnet', // 2a3af213
        'web.step.web_server': 'Die nginx-Dateien werden geschrieben, mit nginx geprüft und neu geladen', // b343f649
        'web.step.web_server.note': 'Lehnt nginx die Änderung ab, werden die vorherigen Dateien zurückgelegt.', // 22001cfe
        'web.index.title': 'Indexdateien', // ffa24e4a
        'web.index.desc': 'Die Datei, die nginx öffnet, wenn ein Besucher einen Ordner aufruft.', // fb5d9b72
        'web.index.default': 'Standard: {files}', // 61f8219c
        'web.index.placeholder': 'index.html index.php', // b57d9a5a
        'web.index.hint': 'Dateinamen, durch Leerzeichen getrennt, in der Reihenfolge, in der sie versucht werden. Keine Ordner.', // 8afde5f6
        'web.cache.title': 'Browser-Cache für statische Dateien', // b52f3d22
        'web.cache.desc': 'So lange behalten Besucher Bilder, Schriften, Stile und Skripte. Seiten werden nie im Cache gehalten; Änderungen an der Website sind also sofort sichtbar.', // d513e154
        'web.cache.off': 'Aus', // ca7981b4
        'web.cache.days': '{n} {n|one=Tag|other=Tage}', // 901bac8a
        'web.cache.day': '1 Tag', // fa665d95
        'web.mime.title': 'Zusätzliche Dateitypen (MIME)', // e143d5e2
        'web.mime.desc': 'Werden zur eigenen Liste von nginx hinzugefügt; die Typen, die es schon kennt, bleiben.', // 030e9bba
        'web.mime.type': 'Typ, zum Beispiel application/x-example', // dc5c3c1a
        'web.mime.ext': 'Endungen, zum Beispiel exa exb', // 37358d91
        'web.mime.add': 'Dateityp hinzufügen', // a5d8b68f
        'web.headers.title': 'Antwort-Header', // 4857ffa1
        'web.headers.desc': 'Werden mit jeder Antwort der Website gesendet. Der HSTS-Header wird unter „Sicherheit“ › „Zertifikat (HTTPS)“ eingestellt.', // 5460060d
        'web.headers.name': 'Header, zum Beispiel X-Frame-Options', // 28e2090e
        'web.headers.value': 'Wert, zum Beispiel SAMEORIGIN', // 11a038fa
        'web.headers.add': 'Header hinzufügen', // ca1b08e4
        'web.remove': 'Entfernen', // c3812fc4
        'web.access.title': 'Zugriff nach Adresse', // e37b0ea5
        'web.access.desc': 'Zertifikate erneuern sich weiter, egal was Sie hier wählen.', // ca4f47e3
        'web.access.everybody': 'Alle können die Website öffnen', // c05a93a0
        'web.access.allow': 'Nur die Adressen unten', // 0807cce5
        'web.access.deny': 'Alle außer den Adressen unten', // cea230c6
        'web.access.list': 'Eine IP-Adresse oder ein Netzwerk pro Zeile, zum Beispiel 203.0.113.7 oder 198.51.100.0/24', // a60b443c
        'web.access.selfNote': 'Stellen Sie sicher, dass Ihre eigene Adresse in der Liste steht; sonst können Sie die Website selbst nicht öffnen.', // 5c6ddeb5
        'web.node.title': 'Statische Dateien der Anwendung', // 43a66a25
        'web.node.public': 'Den Ordner public/ direkt ausliefern', // d50f891b
        'web.node.publicHint': 'nginx beantwortet Dateien aus dem Ordner public/ der Anwendung selbst, was schneller ist; jede andere Adresse geht an die Anwendung. Der Rest des Anwendungsordners wird nie ausgeliefert. Ohne Wirkung, solange der Ordner nicht vorhanden ist.', // 726916ff
        'web.problem.index': 'Indexdateien sind Dateinamen aus Buchstaben, Ziffern, Punkten, Binde- und Unterstrichen, durch Leerzeichen getrennt.', // d46b3bd3
        'web.problem.mime': 'Jeder Dateityp braucht einen Typ wie application/x-example und mindestens eine Endung.', // 7f652527
        'web.problem.header': 'Jeder Header braucht einen Namen (Buchstaben, Ziffern und Bindestriche) und einen einzeiligen Wert ohne $.', // 0578ea44
        'web.problem.access': 'Geben Sie mindestens eine IP-Adresse oder ein Netzwerk ein, jeweils eine Zeile.', // 96e65179
        'web.directives.title': 'Zusätzliche nginx-Direktiven', // beb3e3da
        'web.directives.desc': 'nginx-Direktiven für diese Website, gelesen dort, wo ihr Inhalt ausgeliefert wird. Sie werden vor der Verwendung mit nginx geprüft; lehnt nginx sie ab, bleibt der bisherige Text.', // 36a8782d
        'web.directives.adminDesc': 'Als Administrator wird Ihr Text auf seine Syntax und von nginx geprüft; die Verbotsliste gilt für Reseller und Kunden.', // 4f68f330
        'web.directives.customerDesc': 'Nicht erlaubt: include, root und alias, jedes *_pass, ssl_*, Protokoll- und temporäre Pfade, disable_symlinks, autoindex, xslt_stylesheet, PHP_VALUE und PHP_ADMIN_VALUE sowie alles, was ein Feld auf dieser Seite einstellt. Pfade müssen im Ordner dieser Website liegen, und eine genannte Datei muss dort eine echte Datei sein, kein Link.', // 6757816a
        'web.directives.notApplied': 'Der Server verwendet diese Direktiven jetzt nicht: Zeile {line} ({directive}) ist für diese Website nicht mehr erlaubt. Ändern Sie den Text und speichern Sie ihn; bis dahin funktioniert die Website ohne sie.', // 28ce2c3b
        'web.directives.placeholder': 'location = /old-page {\n    return 301 /new-page;\n}', // 2c8b98ea
        'web.directives.saved': 'Gespeichert. nginx hat die Direktiven geprüft und verwendet sie jetzt.', // ab56ffc8
        'web.directives.progress': 'Die nginx-Direktiven von {name} werden gespeichert', // 02d88d99
        'web.directives.size': '{used} von {max} KB', // 2c577e48
        'web.directives.tooLarge': 'Der Text ist länger als erlaubt; kürzen Sie ihn, um zu speichern.', // f5a84eaf
        'web.directives.byAdmin': 'Diese Website hat zusätzliche nginx-Direktiven, die der Serveradministrator festgelegt hat.', // 18fdc52c
        'web.directives.offerOn': 'Reseller und Kunden, deren Tarif es enthält, können dieses Feld haben.', // 6db5d7c4
        'web.directives.offerOff': 'Dieses Feld können jetzt nur Sie verwenden. Sie können es Resellern und Kunden anbieten; jeder Tarif muss es trotzdem enthalten.', // ccbf3b60
        'web.directives.offer': 'Resellern und Kunden anbieten', // 2ea95dc4
        'web.directives.unoffer': 'Nicht mehr anbieten', // 23de2b31
        'web.directives.offerSaved': 'Gespeichert.', // fca046cc
        'web.errors.title': 'Fehlerseiten', // bf5ff890
        'web.errors.desc': 'Ihre eigene Seite statt der schlichten von nginx, für Fehler, die nginx selbst beantwortet (eine fehlende Datei, ein gesperrter Ordner, eine Anwendung, die nicht antwortet). Die Datei muss schon im Ordner der Website sein. Eine PHP-Anwendung, die ihren 404 selbst beantwortet, tut das weiterhin.', // 1221dd10
        'web.errors.code': 'Fehler', // 54a0e8c1
        'web.errors.path': 'Seite, zum Beispiel /errors/404.html', // 047b4886
        'web.errors.add': 'Fehlerseite hinzufügen', // becc9b6c
        'web.problem.errorPage': 'Jede Fehlerseite ist eine .html-Datei dieser Website wie /errors/404.html, einmal pro Fehler.', // ad69f5f9
        'err.WEB_ERROR_PAGE_MISSING': 'Eine Fehlerseite ist noch nicht im Ordner der Website. Laden Sie sie zuerst hoch; es wurde nichts geändert.', // 96ef6be1
        'web.pageCache.title': 'Seitencache', // 23b71e17
        'web.pageCache.desc': 'nginx hält fertige Seiten bereit und antwortet wiederkehrenden Besuchern, ohne die Anwendung auszuführen; das ist viel schneller. Nie im Cache: angemeldete Besucher, jedes Sitzungs- oder Anmelde-Cookie, Formulare (alles außer GET) und Seiten, die die Anwendung als privat kennzeichnet.', // 6b0fc561
        'web.pageCache.on': 'Seiten dieser Website im Cache halten', // c5e240a8
        'web.pageCache.minutes': 'Wie lange eine Seite behalten wird', // 6572d970
        'web.pageCache.keep': '{n} Minuten behalten', // 8ac90f56
        'web.pageCache.byAdmin': 'Der Serveradministrator hat den Seitencache für diese Website eingeschaltet (Seiten werden {n} Minuten behalten).', // 07d16c5d
        'web.pageCache.clear': 'Cache leeren', // d33461e6
        'web.pageCache.clearProgress': 'Der Seitencache von {name} wird geleert', // c739f3b7
        'web.pageCache.clearStep': 'Der Cache-Ordner auf dem Server wird geleert', // d999a777
        'web.pageCache.cleared': 'Geleert. Besucher erhalten jetzt frische Seiten von der Anwendung.', // 6364ebec
        'err.WEB_PAGE_CACHE_OFF': 'Diese Website hat keinen Seitencache; deshalb gibt es nichts zu leeren.', // a04559ac
        'err.WEB_PAGE_CACHE_CLEAR': 'Der Cache wurde nicht vollständig geleert. Erneutes Leeren ist unbedenklich.', // 694023ae
        'logs.keep.title': 'Wie lange Protokolle aufbewahrt werden', // 66175d61
        'logs.keep.by.subscription': 'Rotierte Protokolle dieser Website werden {n} Tage aufbewahrt (für dieses Abonnement festgelegt).', // 40bcdc83
        'logs.keep.by.plan': 'Rotierte Protokolle dieser Website werden {n} Tage aufbewahrt (Tarif {plan}).', // ffbe04df
        'logs.keep.by.server': 'Rotierte Protokolle dieser Website werden {n} Tage aufbewahrt (Standard des Servers).', // 711167bf
        'logs.keep.by.system': 'Das System bewahrt diese Protokolle nach seiner eigenen Regel auf.', // 15f13b2c
        'logs.keep.bySystem': 'Das System bewahrt diese Protokolle nach seiner eigenen Regel auf.', // 15f13b2c
        'logs.keep.systemRule': 'Das System rotiert die nginx-Protokolle {frequency} und bewahrt {rotate} davon auf; ein kürzeres Limit hier entfernt die älteren dieser Website.', // 41bacf52
        'logs.keep.systemUnknown': 'Die Rotationsregel des Systems für nginx konnte nicht gelesen werden.', // 63fafee4
        'logs.keep.system': 'So lange, wie das System sie aufbewahrt', // 42f519c9
        'logs.keep.days': '{n} {n|one=Tag|other=Tage}', // 901bac8a
        'logs.keep.scope': 'Gilt für', // 6687458b
        'logs.keep.scope.subscription': 'Dieses Abonnement', // 11b5c0a2
        'logs.keep.scope.plan': 'Tarif {plan}', // 01e2dfc7
        'logs.keep.scope.server': 'Alle Websites auf diesem Server', // 1a6e4dda
        'logs.keep.save': 'Speichern', // 1509f561
        'logs.keep.saved': 'Gespeichert. Ältere rotierte Protokolle wurden entfernt.', // 50df7838
        'logs.keep.progress': 'Es wird geändert, wie lange Protokolle aufbewahrt werden', // fa617f6d
        'logs.keep.sweep': 'Rotierte Protokolle, die älter als das Limit sind, werden entfernt', // 25b56ba0
        'logs.keep.lost': 'Die Antwort ging verloren; die Seite liest das Limit erneut. Speichern Sie nur dann noch einmal, wenn es nicht angezeigt wird.', // 8ff184dc
        'err.LOG_RETENTION_INVALID': 'Dieses Limit kann nicht verwendet werden.', // 2fed52e8
        'err.LOG_RETENTION_SWEEP': 'Gespeichert, aber das Entfernen der älteren Protokolle wurde nicht abgeschlossen; es wird innerhalb von sechs Stunden erneut versucht.', // cda31677
        'copy.title': 'Diese Website kopieren', // 7d1a9994
        'copy.desc': 'Kopieren Sie die Dateien dieser Website und, wenn Sie möchten, eine ihrer Datenbanken in eine andere Website, die Sie verwalten. Diese Website wird nur gelesen; in ihr ändert sich nichts.', // c23b4e83
        'copy.notCopyable': 'Diese Website liefert keine eigenen Dateien aus (Weiterleitung oder nur DNS); deshalb gibt es nichts zu kopieren.', // 6c7c87c1
        'copy.noTargets': 'Sie verwalten keine andere Website, in die kopiert werden könnte. Fügen Sie zuerst eine Domain hinzu.', // 7305b480
        'copy.target': 'Kopieren nach', // c41837eb
        'copy.database': 'Datenbank', // fa7fe671
        'copy.filesOnly': 'Nur Dateien', // 4bae1c38
        'copy.withDatabase': 'Dateien und die Datenbank {name}', // c5065549
        'copy.databaseHint': 'Die Datenbank wird in eine neue Datenbank des Ziels kopiert. Ihr Passwort wird am Ende einmal angezeigt.', // 82cf8fad
        'copy.start': 'Kopieren', // e21f935f
        'copy.confirmTitle': '{from} nach {to} kopieren?', // 98c088db
        'copy.confirmBody': 'Die Dateien dieser Website werden nach {to} kopiert. Hat {to} schon eigene Inhalte, werden Sie erneut gefragt, bevor etwas ersetzt wird.', // ca388b12
        'copy.overwriteTitle': 'Inhalt von {to} ersetzen?', // 6f52ac1f
        'copy.overwriteBody': '{to} hat schon Inhalte. Zuerst wird eine vollständige Sicherung davon erstellt (Sie können sie unter „Sicherungen“ wiederherstellen), dann wird der Web-Ordner durch die Kopie ersetzt.', // 63726312
        'copy.overwrite': 'Sichern und ersetzen', // d1bee63c
        'copy.progress': '{from} wird nach {to} kopiert', // 68d87c2b
        'copy.step.check': 'Beide Websites und die Limits werden geprüft', // 4005b1a3
        'copy.step.backup': 'Zuerst wird das Ziel gesichert', // f183f3aa
        'copy.step.database': 'Die Datenbank der Kopie wird erstellt', // 3b7d8855
        'copy.step.files': 'Die Dateien (und die Datenbank) werden kopiert', // eaeca7df
        'copy.done': 'Fertig. {to} enthält jetzt eine Kopie dieser Website.', // 088f6636
        'copy.doneBackup': 'Fertig. {to} enthält jetzt eine Kopie dieser Website. Der vorherige Inhalt ist in der Sicherung {backup}.', // 63b86d23
        'copy.notEmpty': '{to} hat schon Inhalte; deshalb wurde noch nichts kopiert.', // 1ad8921e
        'copy.lost': 'Die Antwort ging verloren; deshalb ist nicht bekannt, ob {to} die Kopie erhalten hat. Öffnen Sie {to}, um nachzusehen; kopieren Sie nur dann erneut, wenn sie fehlt.', // ba8319bd
        'copy.dbTitle': 'Die Datenbank der Kopie (wird nur jetzt angezeigt)', // 2f278be5
        'copy.dbNote': 'Die eigene Konfiguration der kopierten Website nennt noch die Datenbank dieser Website. Ändern Sie sie auf diese Werte, damit die Kopie ihre eigene Datenbank verwendet.', // f976f9cf
        'copy.dbName': 'Datenbank', // fa7fe671
        'copy.dbUser': 'Benutzer', // b512d97e
        'copy.dbPassword': 'Passwort', // e7cf3ef4
        'err.SITE_COPY_TARGET': 'Diese Website kann nicht das Ziel einer Kopie sein.', // 7f730951
        'err.SITE_COPY_TARGET_NOT_EMPTY': 'Das Ziel hat schon Inhalte.', // 6e9653a9
        'err.SITE_COPY_FAILED': 'Das Kopieren ist fehlgeschlagen.', // 1bb7ab6d
        'err.SITE_COPY_UNKNOWN': 'Es ist nicht bekannt, ob das Kopieren abgeschlossen wurde.', // 5fd29674
        'err.SITE_COPY_DATABASE': 'Die Datenbank konnte nicht kopiert werden.', // 41fd525b
        'git.title': 'Aus Git bereitstellen', // c2a3cae3
        'git.desc': 'Der Web-Ordner der Website folgt einem Branch eines Repositorys. Eine Bereitstellung läuft mit dem eigenen Konto der Website in der Website-Sandbox; Dateien, die das Repository nicht verfolgt (Uploads), bleiben.', // 54a17a79
        'git.repo': 'Repository', // 13d6ff07
        'git.repoHint': 'https://… für ein öffentliches Repository oder eine SSH-Adresse (git@host:owner/repo.git) mit dem Deploy-Schlüssel dieser Website für ein privates. Schreiben Sie nie ein Passwort in die Adresse.', // 60969b9b
        'git.branch': 'Branch', // 52656e81
        'git.build': 'Nach jeder Bereitstellung Pakete installieren und das Build-Skript ausführen (Node.js)', // 1f35730b
        'git.save': 'Speichern', // 1509f561
        'git.deploy': 'Jetzt bereitstellen', // 67d8af17
        'git.deployTitle': '{branch} auf {site} bereitstellen?', // b42ef72b
        'git.deployBody': 'Die verfolgten Dateien des Web-Ordners werden durch die neueste Fassung des Branches ersetzt.', // cf9f1112
        'git.deployBodyBuild': 'Die verfolgten Dateien des Web-Ordners werden durch die neueste Fassung des Branches ersetzt, dann werden die Pakete installiert und das Build-Skript ausgeführt. Starten Sie die Anwendung danach neu.', // ec42ca86
        'git.progress': '{site} wird bereitgestellt', // 7dee7d6e
        'git.step': '{branch} wird geholt und eingesetzt', // a9beb251
        'git.done': 'Bereitgestellt.', // 045d2288
        'git.failed': 'Die Bereitstellung endete mit einem Fehler; ihre letzten Zeilen werden angezeigt.', // 622289d6
        'git.missingAdmin': 'Git ist auf diesem Server nicht installiert; deshalb wurde nichts bereitgestellt. Installieren Sie Git unter „Komponenten“ und starten Sie die Bereitstellung dann erneut.', // 06d436df
        'git.missingOther': 'Git ist auf diesem Server nicht installiert; deshalb wurde nichts bereitgestellt. Bitten Sie den Serveradministrator, Git zu installieren; starten Sie die Bereitstellung dann erneut.', // 2601f6a4
        'git.installGit': 'Git installieren', // c5caf945
        'git.lastOk': 'Die letzte Bereitstellung war erfolgreich.', // a3154b1a
        'git.lost': 'Die Antwort ging verloren; ein erneuter Klick auf „Jetzt bereitstellen“ zeigt dieselbe Bereitstellung und startet keine zweite.', // 9cd2d0ad
        'git.key.title': 'Deploy-Schlüssel', // 5d5d4dda
        'git.key.desc': 'Für ein SSH-Repository: Fügen Sie dem Repository den öffentlichen Schlüssel als Deploy-Schlüssel mit reinem Lesezugriff hinzu. Der private Schlüssel verlässt den Server nie.', // 4ecf3486
        'git.key.none': 'Diese Website hat noch keinen Deploy-Schlüssel.', // 4a2db743
        'git.key.make': 'Deploy-Schlüssel erstellen', // 1d62cb67
        'git.key.replace': 'Neuen Schlüssel erstellen', // fbba45d6
        'git.key.makeTitle': 'Deploy-Schlüssel erstellen?', // d5c7a97a
        'git.key.makeBody': 'Der Server erstellt einen neuen Schlüssel für diese Website. Sein öffentlicher Teil wird einmal angezeigt; kopieren Sie ihn in die Deploy-Schlüssel des Repositorys.', // 077ca4f5
        'git.key.replaceTitle': 'Deploy-Schlüssel ersetzen?', // 799ecf77
        'git.key.replaceBody': 'Der jetzige Schlüssel funktioniert überall nicht mehr, wo er hinzugefügt wurde. Fügen Sie den neuen öffentlichen Schlüssel vor der nächsten Bereitstellung dem Repository hinzu.', // 469ccce9
        'git.key.progress': 'Der Deploy-Schlüssel von {site} wird erstellt', // eca5e23a
        'git.key.made': 'Erstellt. Kopieren Sie den öffentlichen Schlüssel unten jetzt; er wird nicht noch einmal angezeigt.', // e774f241
        'git.key.once': 'Der öffentliche Schlüssel, nur jetzt angezeigt:', // 09cc46f2
        'err.GIT_DEPLOY_REFUSED': 'Die Git-Bereitstellung hat das abgelehnt.', // 17a2948e
        'node.env.title': 'Umgebungsvariablen', // aac7246f
        'node.env.desc': 'Werte, die die Anwendung aus ihrer Umgebung liest. Beim Speichern wird eine laufende Anwendung neu gestartet, damit sie sie liest. Ein geheimer Wert wird nach dem Speichern nie wieder angezeigt.', // 977485a8
        'node.env.key': 'Name, zum Beispiel DATABASE_URL', // fd7e1d3b
        'node.env.value': 'Wert', // 8e37953d
        'node.env.secret': 'Geheim', // 7e32a729
        'node.env.secretKept': 'Gespeichert (verborgen). Leer lassen, um den Wert zu behalten.', // be4d1c93
        'node.env.add': 'Variable hinzufügen', // dcb25ec5
        'node.env.saved': 'Gespeichert. Die Anwendung liest die neuen Werte.', // 3383e89f
        'node.env.savedStopped': 'Gespeichert. Die Anwendung liest sie, wenn sie startet.', // 41d24dbc
        'node.env.progress': 'Die Umgebung von {name} wird gespeichert', // 2d76ea87
        'node.env.step.check': 'Die Namen und Werte werden geprüft', // 49561fbc
        'node.env.step.save': 'Die Umgebungsdatei wird auf dem Server geschrieben', // faa2538d
        'node.env.step.unit': 'Die Anwendung wird auf die Datei verwiesen', // df377f15
        'node.env.step.restart': 'Die Anwendung wird neu gestartet, falls sie läuft', // e92dc256
        'node.env.problem': 'Jede Variable braucht einen Namen aus Großbuchstaben, Ziffern und Unterstrichen und einen einzeiligen Wert; ein neuer geheimer Wert braucht mindestens {min} Zeichen.', // 0e1b4232
        'node.env.failed': 'Die Umgebung wurde nicht gespeichert.', // b3baa7f6
        'node.scripts.title': 'Paketskripte', // 0b5347c8
        'node.scripts.desc': 'Führen Sie eines der Skripte aus package.json mit dem eigenen Konto der Website in der Website-Sandbox aus. Seine Ausgabe wird während der Ausführung angezeigt.', // 85ebe3c7
        'node.scripts.none': 'package.json enthält keine Skripte.', // f3723955
        'node.scripts.run': 'Skript ausführen', // ce2fe1d4
        'node.scripts.confirm': '„{script}“ von {site} ausführen?', // 6e3e8c2a
        'node.scripts.confirmBody': 'npm führt das Skript mit dem Konto der Website in der Website-Sandbox aus. Die Anwendung wird nicht neu gestartet.', // 8ec77036
        'node.scripts.progress': '„{script}“ wird auf {site} ausgeführt', // 48d67591
        'node.scripts.step': 'npm run {script}', // 3b7f5b9a
        'node.scripts.done': 'Das Skript ist fertig.', // c3bbb1b8
        'node.scripts.failed': 'Das Skript endete mit einem Fehler. Seine letzten Zeilen werden oben angezeigt.', // d80dd2f4
        'err.NODE_ENV_REFUSED': 'Die Umgebung wurde nicht gespeichert.', // b3baa7f6
        'err.NODE_ENV_REFUSED.unit': 'Die Werte sind auf dem Server gespeichert, aber die Dienstdatei der Anwendung konnte nicht geschrieben werden; deshalb wurde die Anwendung nicht neu gestartet und liest sie noch nicht. Läuft sie, dann mit den Werten, mit denen sie gestartet ist. Der Serveradministrator prüft diese Datei; speichern Sie die Werte dann erneut.', // c4f003cd
        'err.NODE_ENV_REFUSED.restart': 'Die Werte sind gespeichert, aber die Anwendung konnte nicht neu gestartet werden; deshalb ist nicht bekannt, ob sie damit läuft, noch mit den früheren läuft oder gestoppt ist. Prüfen Sie das bei den Bedienelementen der Anwendung und starten Sie sie dort oder starten Sie sie neu; schlägt auch das fehl, fragen Sie den Serveradministrator.', // 7ab683b1
        'err.NODE_ENV_REFUSED.reach_entry': 'Die Werte sind gespeichert, aber CelikPanel konnte der Anwendung ihren Port auf diesem Server nicht geben; deshalb wurde sie nicht neu gestartet und läuft noch mit den früheren Werten. Der Serveradministrator sieht unter „Aktuelle Probleme“, warum; speichern Sie die Werte erneut, sobald es dort behoben ist.', // 588ae34b
        'node.env.serverSaid': 'Antwort des Servers: {message}', // 7bf9a094
        'err.WEB_SETTING_INVALID': 'Dieser Wert kann nicht verwendet werden.', // 4bde711e
        'err.WEB_DIRECTIVES_INVALID': 'Diese Direktiven können nicht verwendet werden.', // fc851b44
        'err.WEB_DIRECTIVES_CLOSED': 'Zusätzliche nginx-Direktiven sind für diese Website nicht freigegeben.', // 55d03205
        'err.WEB_SETTINGS_FILE_KEPT': 'Der Servereigentümer hat die Einstellungsdatei dieser Website von Hand geändert; deshalb hat CelikPanel sie behalten und nichts geändert.', // 531e54f0
        'err.WEB_SETTINGS_NOT_READ': 'Die nginx-Datei der Website wurde vom Servereigentümer geändert; diese Einstellungen würden also nicht gelesen. Es wurde nichts geändert.', // 7836df92
        'err.WEB_SETTINGS_NGINX_REFUSED': 'nginx hat diese Änderung abgelehnt. Die bisherigen Einstellungen bleiben, und die Website funktioniert wie zuvor.', // aba2c056
        'err.WEB_SETTINGS_NGINX_FAILING': 'Die nginx-Konfiguration des Servers besteht schon jetzt ihre Prüfung nicht; deshalb wurde nichts geschrieben. Der Administrator muss das zuerst beheben.', // abfdcd97
        'err.WEB_SETTINGS_UNAVAILABLE': 'Diese Website hat keine Webserver-Einstellungen.', // 8cdfe0ec
    },
    dnsEngine: {
        'dnsEngine.title': 'Autoritativer DNS-Server', // 8c8365f1
        'dnsEngine.subtitle': 'Wählen Sie PowerDNS oder BIND. Nur eines davon verwendet Port 53; das andere bleibt gestoppt, um darauf zurückgehen zu können.', // 872b2811
        'dnsEngine.refresh': 'Status aktualisieren', // 3ad232d5
        'dnsEngine.refreshing': 'Der DNS-Status wird aktualisiert…', // d0d214ca
        'dnsEngine.guard.title': 'DNS-Änderung zu {engine} läuft', // ded0deb5
        'dnsEngine.guard.submitting': 'Die DNS-Änderung wird angewendet und geprüft.', // bcfd828c
        'dnsEngine.guard.verifying': 'Das Ergebnis wird beim Server geprüft; Wiederholungen laufen automatisch.', // ae2b05f0
        'dnsEngine.guard.navigationLocked': 'Lassen Sie diese Seite geöffnet. Die Navigation wird freigegeben, sobald ein bestätigtes Endergebnis vorliegt.', // 6c4dedeb
        'dnsEngine.guard.awaitingPhase': 'Es wird auf die Annahme durch den Server gewartet', // 58a6b76e
        'dnsEngine.guard.awaitingUpdate': 'Noch nicht gemeldet', // 53173133
        'dnsEngine.guard.stalledStatus': 'Es wird auf neuen Fortschritt vom Server gewartet', // 160a8301
        'dnsEngine.guard.deadlineStatus': 'Das DNS-Ergebnis konnte nicht bestätigt werden', // 6f8ff879
        'dnsEngine.guard.recoveryStatus': 'Die DNS-Wiederherstellung erfordert Aufmerksamkeit', // 27b68f20
        'dnsEngine.guard.reconcileDue': 'CelikPanel hat diese Änderung seit {minutes} Minuten nicht bestätigt: Der Server hat in dieser Zeit keinen neuen Schritt aufgezeichnet.', // 2a02f037
        'dnsEngine.guard.reconcileOffer': 'CelikPanel liest den Status weiter alle 15 Sekunden und ändert von selbst nichts. Als Administrator dieses Servers können Sie „Jetzt prüfen“ wählen: CelikPanel vergleicht dann seine gespeicherte Aufzeichnung dieser Änderung mit dem, was der DNS-Dienst getan hat, und schließt die Aufzeichnung, wenn die Änderung beendet ist. Das wird unter Ihrem Konto protokolliert und startet die Änderung nicht erneut.', // 9654d108
        'dnsEngine.guard.checkNow': 'Jetzt prüfen', // 2937cffb
        'dnsEngine.guard.reconcileChecked': 'Geprüft um {time}: Die Änderung ist noch nicht abgeschlossen.', // d3667e48
        'dnsEngine.guard.reconcileUnread': 'Geprüft um {time}, aber der DNS-Status konnte danach nicht gelesen werden.', // 2e368b3b
        'dnsEngine.guard.deadlineDue': 'CelikPanel prüft diese Änderung nicht mehr von selbst: Es hat seine Sicherheitsgrenze ohne Endergebnis erreicht.', // 78095235
        'dnsEngine.guard.deadlineOffer': 'Von selbst wird nichts geändert. Als Administrator dieses Servers können Sie „Jetzt prüfen“ wählen: CelikPanel vergleicht dann seine gespeicherte Aufzeichnung dieser Änderung mit dem, was der DNS-Dienst getan hat, und schließt die Aufzeichnung, wenn die Änderung beendet ist. Das wird unter Ihrem Konto protokolliert und startet die Änderung nicht erneut.', // c387be9f
        'dnsEngine.guard.awaitingStalled': 'Der Server hat genau diesen Vorgang nicht innerhalb von zwei Minuten gemeldet. Reine Leseprüfungen laufen alle 15 Sekunden weiter; starten Sie die Änderung nicht erneut.', // 6442b81f
        'dnsEngine.guard.deadline': 'Die automatische Prüfung hat ihre Sicherheitsgrenze ohne eindeutiges Endergebnis erreicht. Die Navigation bleibt gesperrt. Laden Sie diese Seite neu, um die reine Leseprüfung neu zu beginnen; starten Sie die Änderung nicht erneut.', // 34ab7c92
        'dnsEngine.stateUnavailable': 'Der DNS-Status konnte nicht bestätigt werden. Installieren und Wechseln sind gesperrt.', // 547b2ad7
        'dnsEngine.stateInvalid': 'Der Server hat einen nicht unterstützten DNS-Status geliefert. Aktionen bleiben gesperrt.', // 276ebd2c
        'dnsEngine.state.unconfigured': 'Nicht konfiguriert', // dd1841d2
        'dnsEngine.state.ready': 'Bereit', // 5fa7aac5
        'dnsEngine.state.unmanaged': 'Nicht verwaltetes DNS gefunden', // a6a0107f
        'dnsEngine.stateHeld': 'Änderungen angehalten', // 6f9a3b9c
        'dnsEngine.state.conflict': 'DNS-Konflikt', // 03621deb
        'dnsEngine.state.switching': 'Änderung läuft', // 5c04a7b6
        'dnsEngine.state.degraded': 'Erfordert Aufmerksamkeit', // c1ebc781
        'dnsEngine.zoneSummary': '{zones} Zonen · {pending} ausstehend · {dnssec} DNSSEC', // 5df3b668
        'dnsEngine.pendingPublication.catchingUp': '{zone}: Die Änderung gilt auf diesem Server; es wird gewartet, bis der sekundäre DNS-Server nachzieht. Niemand muss etwas tun: CelikPanel prüft um {time} von selbst erneut und schließt sie ab. Hält das an, prüfen Sie, ob der sekundäre DNS-Server läuft und von diesem Server aus über TCP-Port 53 erreichbar ist.', // 47447b32
        'dnsEngine.pendingPublication.automatic': '{zone}: Die Änderung gilt auf diesem Server und wird auf dem sekundären DNS-Server noch geprüft. Niemand muss jetzt etwas tun: CelikPanel prüft um {time} von selbst erneut.', // 1f79e437
        'dnsEngine.pendingPublication.automaticSoon': '{zone}: Die Änderung gilt auf diesem Server und wird auf dem sekundären DNS-Server noch geprüft. Niemand muss jetzt etwas tun: CelikPanel prüft in Kürze von selbst erneut.', // 00e56d2f
        'dnsEngine.pendingPublication.owner': '{zone}: Die Änderung gilt auf diesem Server, wartet aber auf einen Serveradministrator. Auf der Seite jener Domain steht, was zu tun ist; CelikPanel versucht es nicht von selbst erneut.', // 2eb72d2b
        'dnsEngine.followUp.waits': 'Die Änderung des DNS-Servers ist erledigt, aber ihr letzter Schritt (DNS, Port 53, in der Firewall öffnen oder die Zonen eines übernommenen PowerDNS angleichen, danach die Komponentenprüfung) wartet, weil auf diesem Server noch eine andere Änderung oder die Paketverwaltung läuft. Bis dahin antwortet das DNS nach außen möglicherweise nicht wie erwartet. Niemand muss etwas tun: CelikPanel schließt diesen Schritt von selbst ab, sobald der Server frei ist; „Status aktualisieren“ auf dieser Karte versucht es sofort.', // d76d7e79
        'dnsEngine.followUp.pending': 'Die Änderung des DNS-Servers ist erledigt, aber ihr letzter Schritt (DNS, Port 53, in der Firewall öffnen oder die Zonen eines übernommenen PowerDNS angleichen, danach die Komponentenprüfung) wurde nicht abgeschlossen; deshalb antwortet das DNS nach außen möglicherweise nicht wie erwartet. Wer handelt: der Serveradministrator. Nächster Schritt: Klicken Sie auf dieser Karte auf „Status aktualisieren“; der Schritt wird erneut ausgeführt, und die Karte sagt, wenn er fertig ist. Bleibt es so, zeigt „Komponenten“, was nicht stimmt.', // 70195559
        'dnsEngine.followUp.refused': 'Die neue Änderung des DNS-Servers wurde nicht gestartet, und es wurde nichts geändert; starten Sie sie erneut, wenn dies fertig ist.', // 47f4e63e
        'dnsEngine.pendingPublication.held': 'Andere DNS-Änderungen sind gespeichert und werden veröffentlicht, wenn diese abgeschlossen ist.', // 9cf44d88
        'dnsEngine.pair.primaryWaiting': 'Primärer aktiv · es wird gewartet, bis der sekundäre genau diesen Katalog nachweist', // be02994c
        'dnsEngine.pair.primaryReady': 'Primärer und sekundärer bestätigt', // b8fc03f6
        'dnsEngine.pair.secondaryReadOnly': 'Sekundärer mit fester Richtung · lokale Veröffentlichung ausgeschaltet', // 8ed4cf05
        'dnsEngine.pair.secondaryReady': 'Sekundärer bestätigt · Zonen kommen vom primären', // db462a15
        'dnsEngine.pair.secondaryWaiting': 'Sekundärer · es wird auf den Katalog des primären gewartet', // 30588ae2
        'dnsEngine.pair.roleUnresolved': 'Die Aufgabe im DNS-Paar konnte nicht bestätigt werden', // a5f93713
        'dnsEngine.engine.pdns.description': 'Vom Panel verwaltetes PowerDNS, das Zonen über SQLite veröffentlicht und DNS-Paare unterstützt.', // 1828e249
        'dnsEngine.engine.bind.description': 'Vom Panel verwaltetes autoritatives DNS mit BIND. Ob es verfügbar ist, prüft der Server vor jeder Änderung.', // 894b7915
        'dnsEngine.status.active': 'Aktiv', // 92340695
        'dnsEngine.status.installed_standby': 'Installiert, in Bereitschaft', // 28e48c01
        'dnsEngine.status.available': 'Verfügbar', // e6744473
        'dnsEngine.status.unmanaged': 'Nicht verwaltet', // 4b8d64fa
        'dnsEngine.status.conflict': 'Konflikt', // 014659ab
        'dnsEngine.reviewInstall': 'Installation prüfen', // f7d90f63
        'dnsEngine.reviewSwitch': 'Wechsel prüfen', // fd67d8fb
        'dnsEngine.reviewAdopt': 'Übernahme prüfen', // b719bffc
        'dnsEngine.reviewReconfigure': 'Konfiguration als sekundärer prüfen', // 07095456
        'dnsEngine.reviewReinstall': 'Den aktiven DNS-Server neu installieren', // 5289fe78
        'dnsEngine.activeNow': 'Liefert jetzt DNS aus', // 2a774cb0
        'dnsEngine.resolveConflict': 'Beheben Sie zuerst den Konflikt', // 1744c947
        'dnsEngine.reviewSafety': '„Prüfen“ ändert nie etwas am Server. Es fordert beim Server eine genaue Vorschau an; zum Installieren, Übernehmen, Neukonfigurieren oder Wechseln ist eine eigene, bestätigte Aktion nötig.', // f0cdbb94
        'dnsEngine.topologyEditorTitle': 'DNS-Identität und Topologie', // bccf3d82
        'dnsEngine.topologyEditorBind': 'BIND muss wieder nachweislich bereit sein, bevor seine eigenständige DNS-Identität bearbeitet werden kann.', // b6468808
        'dnsEngine.topologyEditorSwitching': 'Änderungen an der DNS-Identität sind gesperrt, während der Server das DNS-Programm wechselt.', // c6dcd494
        'dnsEngine.topologyEditorUnsafe': 'Änderungen an der DNS-Identität sind gesperrt, bis der nicht verwaltete, widersprüchliche oder gestörte DNS-Zustand behoben ist.', // 42fc4d35
        'dnsEngine.topologyEditorUnconfigured': 'Eine gespeicherte DNS-Identität ist nötig, bevor die erste Installation von BIND oder PowerDNS geprüft werden kann.', // d3a5cb39
        'dnsEngine.manualRecoveryTitle': 'Die Verwaltung des DNS konnte nicht bestätigt werden', // 1334b4d1
        'dnsEngine.manualRecoveryDescription': 'CelikPanel hat auf diesem Server DNS gefunden, konnte aber nicht nachweisen, dass die aktive Konfiguration vom Panel verwaltet wird. Prüfen und korrigieren Sie den vorhandenen DNS-Dienst außerhalb von CelikPanel und klicken Sie dann auf „Status aktualisieren“. Die DNS-Identität sowie jedes Installieren, Übernehmen, Neukonfigurieren und Wechseln bleiben gesperrt, bis die Verwaltung bestätigt ist.', // 38cf072d
        'dnsEngine.heldTitle': 'Eine unterbrochene Änderung hält diesen Server fest', // ea735374
        'dnsEngine.identity.stageTitle': 'DNS-Identität vor der Installation vorbereiten', // 117df6d9
        'dnsEngine.identity.stageDescription': 'Speichern Sie zuerst das Nameserver-Paar, die Aufgabe dieses Servers und die Zuordnung des Partnerservers. Dieser Schritt installiert, startet und veröffentlicht keinen DNS-Server. Die Installation von BIND oder PowerDNS unten wendet genau den gespeicherten Plan an und prüft ihn.', // ef6c5d09
        'dnsEngine.identity.takeoverStageTitle': 'DNS-Identität vor der Übernahme dieses DNS-Servers vorbereiten', // 59282b98
        'dnsEngine.identity.takeoverStageDescription': 'Speichern Sie zuerst das Nameserver-Paar, die Aufgabe dieses Servers und die Zuordnung des Partnerservers. Dieser Schritt übernimmt, startet und ändert den DNS-Server, der schon auf diesem Server ist, nicht. Die Übernahme unten wendet genau den gespeicherten Plan an und prüft ihn.', // b899d7e9
        'dnsEngine.identity.legacyReconfigureTitle': 'Das vorhandene PowerDNS als sekundären mit fester Richtung vorbereiten', // 7905a9c8
        'dnsEngine.identity.legacyReconfigureDescription': 'Speichern Sie zuerst genau die Identität des DNS-Paars. Der folgende geprüfte Vorgang erstellt eine Momentaufnahme der vorhandenen leeren Datenbank und der Konfiguration von PowerDNS, konfiguriert es direkt als sekundären, startet es neu und weist den Katalog des primären nach. Es wird kein vorübergehendes DNS-Programm verwendet.', // 2a68e698
        'dnsEngine.identity.legacyPairedDirect': 'Konfigurieren Sie dieses vorhandene PowerDNS direkt als sekundären, der nur liest. Seine Datenbank und seine Konfiguration sind durch eine Momentaufnahme geschützt, die den genauen vorherigen Stand zurückbringt.', // 55f8185e
        'dnsEngine.identity.stageAction': 'Plan der DNS-Identität speichern', // 2a965bdc
        'dnsEngine.identity.stageSavedAction': 'Plan der DNS-Identität gespeichert', // 88982ddf
        'dnsEngine.identity.stageSuccess': 'Der Plan der DNS-Identität ist gespeichert. Sie können jetzt unten den Vorgang für den DNS-Server prüfen.', // 889f972a
        'dnsEngine.identity.stageInvalid': 'Der Server hat nicht bestätigt, dass die DNS-Identität vorgemerkt wurde. Es wurde nichts angenommen; aktualisieren Sie die Seite, bevor Sie es erneut versuchen.', // e8a2b0ff
        'dnsEngine.identity.stageDraft': 'Dieser Entwurf liefert kein DNS aus. Speichern Sie ihn zuerst, prüfen Sie dann unten die Installation des DNS-Servers und starten Sie sie ausdrücklich.', // ef2d5f65
        'dnsEngine.identity.reviewLocked': 'Speichern Sie oben genau den Plan der DNS-Identität, bevor Sie eine Installation oder Neukonfiguration des DNS-Servers prüfen.', // 77ca421a
        'dnsEngine.identity.bindReady': 'Verwaltetes BIND ist bereit', // 2d55ed12
        'dnsEngine.identity.bindPairedUnsupported': 'Richten Sie zuerst die Identität des DNS-Paars ein. Nach der Kopplung kann jeder Server unabhängig BIND oder PowerDNS verwenden.', // f7661a54
        'dnsEngine.identity.pairedTitle': 'Bestätigte Identität des DNS-Paars', // d81cdbc1
        'dnsEngine.identity.pairedLocked': 'Diese Identität gilt für beide Server und bleibt unverändert, solange das Paar aktiv ist. PowerDNS und BIND lassen sich auf jedem Server unabhängig wählen.', // b990dfa6
        'dnsEngine.reviewTitle': 'Änderung zu {engine} prüfen', // 1c321baf
        'dnsEngine.reviewDescription': 'Das ist eine Vorschau, die nur liest. Prüfen Sie jede Auswirkung und jedes Hindernis, bevor Sie den Vorgang ausdrücklich starten.', // 0533f6e9
        'dnsEngine.reviewLoading': 'Pakete, Zonen, Topologie, DNSSEC und Port 53 werden geprüft…', // bb1e5aee
        'dnsEngine.previewFailed': 'Die Vorschau der DNS-Änderung konnte nicht geladen werden. Es wurde nichts geändert.', // 363e0c20
        'dnsEngine.previewInvalid': 'Die Vorschau der DNS-Änderung konnte nicht bestätigt werden. Es wurde nichts geändert.', // 0d9ab738
        'dnsEngine.preview.action': 'Vorgang', // 0f044feb
        'dnsEngine.preview.zones': 'Zonen', // a53aa373
        'dnsEngine.preview.pending': 'Ausstehende Zonen', // 640d4aa6
        'dnsEngine.preview.dnssec': 'Zonen mit DNSSEC', // f819213c
        'dnsEngine.preview.topology': 'Topologie', // ce0355be
        'dnsEngine.preview.downtime': 'Erwartete Unterbrechung', // b2b85536
        'dnsEngine.action.install': 'Installieren und aktivieren', // 6479e23d
        'dnsEngine.action.switch': 'Aktiven Server wechseln', // 58bcbee6
        'dnsEngine.action.adopt': 'Vorhandene Installation übernehmen', // 8c506415
        'dnsEngine.action.reconfigure': 'Vorhandenes PowerDNS als sekundären neu konfigurieren', // f14aaa97
        'dnsEngine.action.reinstall_active': 'Den aktiven DNS-Server neu installieren', // 5289fe78
        'dnsEngine.action.adopt_unmanaged': 'Den vorhandenen DNS-Server übernehmen', // 09138df3
        'dnsEngine.topology.unconfigured': 'Nicht konfiguriert', // dd1841d2
        'dnsEngine.topology.standalone': 'Allein', // c697bed3
        'dnsEngine.topology.paired': 'Gekoppelte Server', // 11e6ff9e
        'dnsEngine.noDowntimeExpected': 'Keine erwartet', // b386cd7f
        'dnsEngine.downtimeSeconds': 'Bis zu {seconds} Sekunden', // bd9fb5aa
        'dnsEngine.impactsTitle': 'Was der Server tun wird', // eeea40b2
        'dnsEngine.impact.installTarget': 'Das DNS-Paket des Ziels und seine vom Panel verwaltete Konfiguration installieren.', // 34b09898
        'dnsEngine.impact.validateTarget': 'Die vollständige Konfiguration des Ziels prüfen, bevor es Anfragen beantworten kann.', // d3e5868a
        'dnsEngine.impact.publishZones': 'Die aktuellen Zonen des Panels auf dem Ziel-DNS-Server veröffentlichen.', // fb362e0b
        'dnsEngine.impact.stopSource': 'Den derzeit aktiven DNS-Server erst stoppen, wenn das Ziel bereit ist.', // c1f1919a
        'dnsEngine.impact.startTarget': 'Den Zielserver auf TCP- und UDP-Port 53 starten und prüfen.', // cdba0082
        'dnsEngine.impact.briefInterruption': 'Während der endgültigen Umschaltung sind DNS-Antworten möglicherweise kurz nicht verfügbar.', // 29ed0754
        'dnsEngine.impact.keepStandby': 'Das bisherige Paket installiert, aber gestoppt in Bereitschaft halten, um darauf zurückgehen zu können.', // f13473cd
        'dnsEngine.impact.adoptExisting': 'Die vorhandene, vom Panel verwaltete Installation prüfen und als aktive DNS-Autorität eintragen.', // 8138d5b6
        'dnsEngine.impact.replaceExisting': 'Die nachweislich leere Laufzeitdatenbank von PowerDNS und die verwaltete Konfiguration ersetzen, geschützt durch eine Momentaufnahme des genauen vorherigen Stands.', // 9f7e94e9
        'dnsEngine.impact.restartTarget': 'PowerDNS einmal neu starten, damit die neue Konfiguration als sekundärer gilt.', // 49129623
        'dnsEngine.impact.configureSecondary': 'Nur den Empfang des Katalogs vom primären eintragen; dieser sekundäre kann keine eigenen Zonen im Panel erstellen oder veröffentlichen.', // 5f072521
        'dnsEngine.impact.replaceForeignConfig': 'Die vorhandene Konfiguration dieses DNS-Servers durch die von CelikPanel ersetzen, geschützt durch eine Momentaufnahme, die ein Zurückgehen genau wiederherstellt.', // e9e851a9
        'dnsEngine.impact.reloadTarget': 'Den laufenden Server ohne Stopp neu laden, damit er die neue Konfiguration übernimmt; er antwortet die ganze Zeit weiter.', // d1f964fe
        'dnsEngine.impact.keepUnknownZones': 'Zonen, die dieser Server heute beantwortet und die CelikPanel nicht kennt, werden weiter beantwortet, aber CelikPanel verwaltet sie nicht.', // 03b2470c
        'dnsEngine.impact.unknown': 'Der Server hat eine weitere verwaltete Änderung gemeldet; aktualisieren Sie das Panel oder laden Sie es neu, um ihre genaue Beschreibung zu sehen.', // d49e3035
        'dnsEngine.blockersTitle': 'Der Vorgang kann nicht starten', // 1863e4d0
        'dnsEngine.blocker.identityRequired': 'Speichern Sie oben die DNS-Identität und Topologie, bevor Sie die DNS-Autorität installieren, übernehmen oder neu konfigurieren.', // 17826ffc
        'dnsEngine.blocker.pairedTopology': 'Das Zielprogramm unterstützt das DNS-Paar dieses Servers nicht.', // 123e07cd
        'dnsEngine.blocker.dnssec': 'Mindestens eine Zone verwendet DNSSEC, das das Zielprogramm nicht sicher verwalten kann.', // 873181f8
        'dnsEngine.blocker.pendingZones': 'Die Veröffentlichung von Zonen steht noch aus. Warten Sie, bis alle Zonen aktuell sind.', // d2d149ba
        'dnsEngine.blocker.operationRunning': 'Auf dem Server läuft ein anderer Vorgang.', // a2d15da4
        'dnsEngine.blocker.unmanaged': 'Zuerst muss ein nicht verwalteter DNS-Server oder eine nicht verwaltete Konfiguration geprüft werden.', // 133281f7
        'dnsEngine.blocker.mutationsHeld': 'Dieser Server hält jede Änderung an, bis ein unterbrochener Vorgang geklärt ist. Das DNS-Programm selbst ist möglicherweise in Ordnung – das Panel kann es nicht übernehmen, solange die Sperre besteht.', // 0c1360ff
        'dnsEngine.blocker.portConflict': 'Ein anderer Prozess verwendet TCP- oder UDP-Port 53.', // b894b3d4
        'dnsEngine.blocker.sourceDegraded': 'Der aktive DNS-Server ist gestört; bringen Sie ihn vor dem Wechsel in Ordnung.', // d2207176
        'dnsEngine.blocker.targetUnavailable': 'Der Ziel-DNS-Server ist auf diesem Betriebssystem nicht verfügbar.', // 39b5d511
        'dnsEngine.blocker.pdnsPrimarySwitchPaused': 'PowerDNS als primärer in einem DNS-Paar ist ausgesetzt, bis die Unterstützung für native Kataloge und das Zurückgehen fertig ist. Lassen Sie einen vorhandenen DNS-Server laufen; prüfen Sie ein anderes DNS-Programm oder einen anderen Topologieplan.', // eaede0a0
        'dnsEngine.blocker.bindSourcePdnsSwitchUnsupported': 'Der Wechsel eines laufenden BIND-Servers zu PowerDNS wird in dieser Version nicht unterstützt: Für einen unterbrochenen Wechsel gäbe es keinen vom Agent unabhängigen Weg zur Wiederherstellung. BIND liefert weiter aus; es wurde nichts geändert. Um PowerDNS zu verwenden, installieren Sie es auf einem Server, der noch kein DNS-Programm hat, oder warten Sie auf eine Version, die diesen Wechsel als unterstützt nennt.', // 9b63c127
        'dnsEngine.blocker.pdnsUntestedSystem': 'PowerDNS wurde auf dem System dieses Servers nicht getestet; deshalb wird es hier nicht installiert. Der jetzige DNS-Server antwortet weiter; es wurde nichts geändert. Verwenden Sie auf diesem System BIND für DNS.', // fa37e913
        'dnsEngine.blocker.pdnsArchSetupOnly': 'Unter Arch Linux wird PowerDNS nur auf einem Server installiert, der noch keine DNS-Software hat, als Haupt-DNS-Server oder als sekundärer DNS-Server (so wie es die Ersteinrichtung des Servers tut). Einen vorhandenen DNS-Server auf PowerDNS umzustellen, PowerDNS neu zu installieren oder neu zu konfigurieren wird in dieser Version unter Arch Linux nicht angeboten. Der jetzige DNS-Server antwortet weiter; es wurde nichts geändert. Verwenden Sie für diese Änderung BIND oder einen Server mit Debian 13.', // 612b91b6
        'dnsEngine.blocker.agentIncompatible': 'Panel und Agent bieten nicht dieselbe Fähigkeit für DNS-Programme. Schließen Sie die Aktualisierung beider ab und aktualisieren Sie dann die Seite.', // d5feb878
        'dnsEngine.blocker.alreadyActive': 'Der gewählte DNS-Server ist bereits aktiv.', // 1e233a56
        'dnsEngine.blocker.staleRevision': 'Der DNS-Status hat sich geändert, nachdem diese Seite geladen wurde. Aktualisieren Sie sie und prüfen Sie erneut.', // 4332edae
        'dnsEngine.blocker.optionsUnadoptable': 'Dieser Server schreibt eine Einstellung, die CelikPanel verwaltet, in einer Form, die CelikPanel nicht übernehmen kann. Sie wird unten genannt, mit Datei und Zeile.', // dd1a9cd5
        'dnsEngine.blocker.viewsUnadoptable': 'Die DNS-Konfiguration dieses Servers ist in Views aufgeteilt. CelikPanel kann einen so konfigurierten Server noch nicht verwalten. Die Stelle wird unten genannt, mit Datei und Zeile.', // d5f432e7
        'dnsEngine.blocker.configUnreadable': 'CelikPanel konnte die DNS-Konfiguration dieses Servers nicht vollständig lesen; deshalb kann es nicht nachweisen, dass es den Server verwalten kann. Die Stelle wird unten genannt, mit Datei und Zeile.', // 40c789c7
        'dnsEngine.blocker.unknown': 'Der Server hat ein unbekanntes Hindernis gemeldet. Laden Sie das Panel neu oder aktualisieren Sie es.', // 66298467
        'dnsEngine.downtimeAcknowledgement': 'Mir ist bewusst, dass das autoritative DNS während dieser Änderung möglicherweise kurz nicht verfügbar ist.', // 1693a3df
        'dnsEngine.adoption.title': 'Auf diesem Server gibt es bereits einen DNS-Server, den CelikPanel nicht installiert hat.', // 12608d3e
        'dnsEngine.adoption.body': 'Bei der Übernahme wird seine Konfiguration durch die von CelikPanel ersetzt und er wird gestartet. Zonen, die er heute beantwortet und die CelikPanel nicht kennt, werden weiter beantwortet, aber CelikPanel verwaltet sie nicht.', // 3119d600
        'dnsEngine.adoption.acknowledgement': 'Mir ist bewusst, dass CelikPanel die Konfiguration dieses DNS-Servers ersetzt und ihn startet und dass die Zonen, die er heute beantwortet und die CelikPanel nicht kennt, weiter beantwortet werden, ohne dass CelikPanel sie verwaltet.', // 8023c76c
        'dnsEngine.adoption.titleRunning': 'Auf diesem Server läuft ein DNS-Server, den CelikPanel nicht installiert hat.', // 51e77503
        'dnsEngine.adoption.bodyRunning': 'Bei der Übernahme wird seine Konfiguration durch die von CelikPanel ersetzt und ohne Stopp neu geladen; er antwortet also die ganze Zeit weiter. Zonen, die er heute beantwortet und die CelikPanel nicht kennt, werden weiter beantwortet, bleiben aber in den eigenen Dateien dieses Servers, und CelikPanel verwaltet sie nicht – und die Einstellungen von CelikPanel, keine Rekursion und keine Zonenübertragungen, gelten dann für den ganzen Server.', // db95ad03
        'dnsEngine.adoption.acknowledgementRunning': 'Mir ist bewusst, dass CelikPanel die Konfiguration dieses DNS-Servers ersetzt und neu lädt und dass die Zonen, die er heute beantwortet und die CelikPanel nicht kennt, weiter beantwortet, aber nicht von CelikPanel verwaltet werden.', // d0dc521d
        'dnsEngine.adoption.settingsTitle': 'Einstellungen, die CelikPanel übernimmt', // bc80e6cd
        'dnsEngine.adoption.settingsIntro': 'Dieser Server legt sie in {file} fest. CelikPanel verwaltet sie ab jetzt, und ein Zurückgehen legt die Datei genau so zurück, wie sie heute ist.', // 6f3190ed
        'dnsEngine.adoption.settingsNow': 'Jetzt', // fe18013d
        'dnsEngine.adoption.settingsAfter': 'Danach', // 7b68fe55
        'dnsEngine.adoption.settingsUnchanged': 'Gleicher Wert – es ändert sich nichts', // 330c723d
        'dnsEngine.adoption.settingsLine': 'Zeile {line}', // 29e158ea
        'dnsEngine.adoption.refusalTitle': 'CelikPanel kann diesen Server so, wie er ist, nicht übernehmen', // 66bdefb5
        'dnsEngine.adoption.refusal.nested_scope': '{directive} steht in {file}, Zeile {line}, innerhalb eines anderen Blocks. CelikPanel übernimmt nur eine Einstellung, die direkt im Block options steht. Verschieben Sie sie dorthin oder entfernen Sie sie und prüfen Sie diese Änderung dann erneut.', // 3384cec6
        'dnsEngine.adoption.refusal.not_a_statement': '{directive} kommt in {file}, Zeile {line}, an einer Stelle vor, an der CelikPanel es nicht als eigene Einstellung lesen kann. Schreiben Sie es als eigene Zeile in den Block options oder entfernen Sie es und prüfen Sie diese Änderung dann erneut.', // 1170f659
        'dnsEngine.adoption.refusal.unterminated': '{directive} in {file}, Zeile {line}, hat im Block options kein abschließendes Semikolon; deshalb erkennt CelikPanel nicht, wo es endet. Korrigieren oder entfernen Sie es und prüfen Sie diese Änderung dann erneut.', // a41e5922
        'dnsEngine.adoption.refusal.unknown': '{directive} in {file}, Zeile {line}, ist in einer Form geschrieben, die CelikPanel nicht übernehmen kann. Vereinfachen oder entfernen Sie es und prüfen Sie diese Änderung dann erneut.', // e3f81a12
        'dnsEngine.adoption.viewsTitle': 'CelikPanel kann diesen Server noch nicht verwalten', // a9a87bb1
        'dnsEngine.adoption.views.declared': 'Dieser Server antwortet aus Views: {file} deklariert einen in Zeile {line}. In BIND kann ein View die Einstellungen überschreiben, die CelikPanel verwaltet, und sobald es einen View gibt, muss jede Zone in einem liegen; CelikPanel würde also Einstellungen beanspruchen, die es nicht steuert. Unterstützung für Views ist geplant. Übernehmen Sie bis dahin einen Server, dessen Zonen und Einstellungen nicht in Views aufgeteilt sind, oder entfernen Sie die Views aus {file} und prüfen Sie diese Änderung erneut.', // e0f7d332
        'dnsEngine.adoption.views.unreadable': 'CelikPanel konnte der Konfiguration nicht folgen, die dieser Server in {file}, Zeile {line}, einbindet; deshalb erkennt es nicht, ob der Server aus Views antwortet – und ein View würde die Einstellungen überschreiben, die CelikPanel verwaltet. Machen Sie diese Datei lesbar oder entfernen Sie die Zeile, die sie einbindet, und prüfen Sie diese Änderung dann erneut.', // e9c933fc
        'dnsEngine.requestIDFailed': 'Es konnte keine sichere Vorgangs-ID erstellt werden. Es wurde nichts geändert.', // 8d5dd3bf
        'dnsEngine.recoveryUnavailable': 'Dieser Tab konnte die Wiederherstellungsdaten nicht speichern. Es wurde nichts geändert.', // d5fcf204
        'dnsEngine.switchFailed': 'Die DNS-Änderung wurde nicht gestartet. Klicken Sie auf „Status aktualisieren“, bevor Sie es erneut versuchen.', // bf3aad87
        'dnsEngine.switchAppliedNeedsRefresh': 'Die DNS-Änderung wurde angewendet, aber die Nacharbeit ist unvollständig. Prüfen oder aktualisieren Sie den DNS-Status, bevor Sie fortfahren.', // 0a28ed1b
        'dnsEngine.switchPartialUnverified': 'Der Vorgang wurde nur teilweise ausgeführt, und eine DNS-Änderung wurde nicht nachgewiesen. Prüfen Sie den DNS-Status, bevor Sie fortfahren.', // fb8c25bd
        'dnsEngine.switchAmbiguous': 'Die Verbindung endete, bevor das Ergebnis bekannt war. Prüfen Sie den aktuellen DNS-Status, bevor Sie fortfahren.', // 325f0e26
        'dnsEngine.switchCompleted': 'Die DNS-Änderung ist abgeschlossen und bestätigt.', // e1aec19a
        'dnsEngine.operation.title': 'DNS-Vorgang', // b4c7272d
        'dnsEngine.operation.status.running': 'Der Server wendet diese Änderung an.', // 4071b9b7
        'dnsEngine.operation.status.rolling_back': 'Der Server stellt den bestätigten vorherigen Stand wieder her.', // 8b38998a
        'dnsEngine.operation.status.recovery_required': 'Der Vorgang auf dem Server ist beendet, aber das Panel muss den DNS-Status noch prüfen oder wiederherstellen.', // 7b2ce3ec
        'dnsEngine.operation.status.succeeded': 'Die Änderung ist abgeschlossen und bestätigt.', // 9bb6b6be
        'dnsEngine.operation.status.rolled_back': 'Die Änderung wurde nicht übernommen; der bestätigte vorherige Stand wurde wiederhergestellt.', // 3aeea67f
        'dnsEngine.operation.status.failed': 'Die Änderung ist fehlgeschlagen und erfordert Aufmerksamkeit.', // c281f8b5
        'dnsEngine.operation.autoTracking': 'Wird automatisch aktualisiert', // 64f4adcb
        'dnsEngine.operation.target': 'Zielserver', // 41d270d7
        'dnsEngine.operation.phase': 'Aktuelle Phase', // 44c03cec
        'dnsEngine.operation.elapsed': 'Vergangene Zeit', // 4bbe7283
        'dnsEngine.operation.updated': 'Letzte Aktualisierung', // b36e466c
        'dnsEngine.operation.id': 'Vorgangs-ID', // 05a6857f
        'dnsEngine.operation.lastError': 'Letzter Fehler:', // af73af02
        'dnsEngine.operation.phase.planned': 'Geplant', // fb6f7c93
        'dnsEngine.operation.phase.staging': 'Wird vorbereitet', // cf1aa6cc
        'dnsEngine.operation.phase.staged': 'Vorbereitet', // 37932e60
        'dnsEngine.operation.phase.activating': 'Wird installiert und aktiviert', // c16102c4
        'dnsEngine.operation.phase.verifying': 'Der DNS-Dienst wird geprüft', // ef42f9fb
        'dnsEngine.operation.phase.rolling_back': 'Der vorherige Stand wird wiederhergestellt', // d977b444
        'dnsEngine.operation.phase.committed': 'Übernommen', // dd906185
        'dnsEngine.operation.phase.rolled_back': 'Zurückgesetzt', // 71592236
        'dnsEngine.operation.phase.failed': 'Fehlgeschlagen', // 031a8f0f
        'dnsEngine.operation.elapsedSeconds': '{seconds} s', // ae1a4a1e
        'dnsEngine.operation.elapsedMinutes': '{minutes} Min.', // e1bded87
        'dnsEngine.operation.elapsedHours': '{hours} Std. {minutes} Min.', // f0fefa11
        'dnsEngine.operation.trackingReadFailed': 'Die automatische Verfolgung konnte den neuesten DNS-Status nicht bestätigen. Der letzte bestätigte Vorgang bleibt gesperrt, und die Verfolgung versucht es automatisch erneut.', // ee1efa72
        'dnsEngine.operation.trackingDelayed': 'Dieser Vorgang dauert länger als erwartet. Die automatische Verfolgung läuft alle 15 Sekunden weiter; starten Sie die Änderung nicht erneut.', // b62983ba
        'dnsEngine.trackingReconcileFailed': 'Das Panel konnte diesen Vorgang nicht mit dem Server abgleichen. Die letzte dauerhaft gespeicherte Phase bleibt sichtbar; starten Sie die Änderung nicht erneut.', // 6680b3e2
        'dnsEngine.starting': 'Wird gestartet…', // bbe5fc3b
        'dnsEngine.confirm': 'Diese DNS-Änderung starten', // 8127cf8a
    },
};
