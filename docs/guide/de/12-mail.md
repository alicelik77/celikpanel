---
id: mail
title: Mail und Webmail
roles: [admin, reseller, customer]
topics: [domain.mail#mailboxes]
keywords: [E-Mail, Postfach, Speicherlimit, voll, weiterleiten, Weiterleitung, Webmail, roundcube, imap, smtp, outlook, thunderbird, Abwesenheitsnotiz, catch-all, Virus, Anhang]
---

Postfächer gehören zu einer Domain. Öffnen Sie die Domain und dann ihren Bereich **Mail**. Der Bereich ist vorhanden, wenn der Server einen Maildienst hat. Enthält Ihr Tarif keine Mail, wird er blass angezeigt, und dort steht, wer sie hinzufügen kann.

## Postfächer {#mailboxes}

Klicken Sie unter **Konten** auf **Adresse erstellen**:

1. Geben Sie den **Benutzername** ein, den Teil vor dem `@`.
2. Wählen Sie ein **Passwort**.
3. Geben Sie unter **Maximale Größe** die Größe des Postfachs in GB ein; voreingestellt ist 1 GB. Mit **Kein Limit** kann das Postfach wachsen, bis der Speicherplatz des Servers voll ist.
4. Klicken Sie auf **Erstellen**.

Jede Zeile zeigt, wie viel vom Postfach **Belegt** ist, und seine **Maximale Größe**. Daneben können Sie das Passwort ändern (mindestens 8 Zeichen), **Maximale Größe ändern** wählen, eine Abwesenheitsnotiz einrichten oder das Postfach löschen.

## Wenn ein Postfach voll ist {#full}

- Bei **90 %** erhält das Postfach eine Warnung, auf Englisch und Türkisch.
- Bei **100 %** wird neue Mail abgewiesen, und Absender erhalten die Rückmeldung, dass das Postfach voll ist („mailbox full“). Was bereits im Postfach liegt, geht nicht verloren.

Wer handelt: Der Inhaber des Postfachs löscht alte Mail, oder Sie erhöhen die Größe mit **Maximale Größe ändern**. Mail wird sofort wieder angenommen. Das erledigt der Mailserver selbst, auch wenn das Panel gestoppt ist.

Steht im Bereich „Mail“, dass das Quota-Plugin von Dovecot nicht aktiviert ist, werden Größen aufgezeichnet, aber noch nicht durchgesetzt; der Administrator schaltet es ein.

## Weiterleitung {#forwarding}

Klicken Sie unter **Weiterleitung** auf **Weiterleitung hinzufügen**, geben Sie die **Weitergeleitete Adresse** und unter **Weiterleiten an** eine oder mehrere Adressen ein (eine pro Zeile oder durch Leerzeichen, Kommas oder Semikolons getrennt; eine eingefügte Liste funktioniert auch) und klicken Sie auf **Speichern**. Vor dem Speichern sagt das Formular in einem Satz, wohin die Mail geht. Eine Adresse kann an höchstens 20 Adressen weitergeleitet werden. Um später Adressen hinzuzufügen oder zu entfernen, klicken Sie in ihrer Zeile auf **Ändern…**.

Ist die weitergeleitete Adresse auch ein Postfach, ist **Auch im Postfach behalten** angekreuzt: Die Mail bleibt im Postfach und geht außerdem an die anderen Adressen. Entfernen Sie das Häkchen, erhält das Postfach keine Mail mehr, und das Formular sagt das, bevor Sie speichern. Im Menü **Mehr** eines Postfachs steht **Weiterleiten…**; damit öffnet sich dasselbe Formular für dieses Postfach, und in seiner Zeile steht, wohin seine Mail weitergeleitet wird. Wird ein Postfach gelöscht, bleibt seine Weiterleitung: Seine Mail geht weiter an die anderen Adressen, bis Sie die Weiterleitung löschen.

Unter **Einstellungen** stellt die **Catch-all-Adresse** Mail an jeden unbekannten Namen Ihrer Domain in ein einziges Postfach zu. Sie sammelt auch Spam.

## Abwesenheitsnotiz {#autoreply}

Öffnen Sie beim Postfach **Abwesenheitsnotiz**, kreuzen Sie **Automatische Antwort senden** an, schreiben Sie **Betreff** und **Nachricht**, wählen Sie bei Bedarf **Erster Tag** und **Letzter Tag** und klicken Sie auf **Notiz speichern**. Der Mailserver sendet die Antwort selbst, an jeden Absender höchstens einmal in der von Ihnen festgelegten Zahl von Tagen und nie an Mailinglisten.

## Webmail {#webmail}

Im Kasten **Webmail** im Bereich „Mail“ steht **Webmail öffnen**. Melden Sie sich mit der vollständigen E-Mail-Adresse und dem Passwort des Postfachs an; ein Konto im Panel ist nicht nötig. Steht dort, dass Webmail auf diesem Server noch nicht verfügbar ist, installiert der Administrator Roundcube. Das Panel gibt Webmail dann von selbst eine Adresse wie `mail.magaza.celikpanel.net`; der Administrator kann sie ändern.

## Einstellungen für Mailprogramme {#mail-programs}

Unter **Einstellungen** zeigt **Mailprogramm einrichten** die Angaben für Thunderbird, Outlook, Apple Mail oder ein Telefon. Für `magaza.celikpanel.net` lauten die Werte:

| | Server | Port | Sicherheit |
|---|---|---|---|
| Posteingang (IMAP) | `mail.magaza.celikpanel.net` | 993 | SSL/TLS |
| Posteingang (POP3) | `mail.magaza.celikpanel.net` | 995 | SSL/TLS |
| Postausgang (SMTP) | `mail.magaza.celikpanel.net` | 587 | STARTTLS |

Der **Benutzername** ist immer die vollständige E-Mail-Adresse, etwa `bilgi@magaza.celikpanel.net`, mit dem Passwort des Postfachs. Der Postausgangsserver braucht dieselbe Anmeldung.

## Mail, die im Spam landet {#authentication}

**Authentifizierung** zeigt SPF, DKIM und DMARC: Einträge, die belegen, dass Ihre Mail echt ist. Wird das DNS von diesem Server ausgeliefert, werden sie für Sie veröffentlicht. Liegt es bei einem anderen Anbieter, kopieren Sie die angezeigten Einträge und fügen Sie sie dort hinzu.

**Zustand der Zustellbarkeit** auf demselben Reiter prüft jede Adresse, von der der Server Mail sendet, IPv4 und IPv6 jeweils einzeln. Der Reverse-Name der Adresse muss der Name des Mailservers sein, und dieser Name muss zur Adresse zurückführen; andernfalls weist Gmail von dort gesendete Mail ab. Die Karte sagt, welche Adresse nicht stimmt, was jetzt dort steht und was dort stehen muss:

- **Reverse-Name:** Nur der Hosting-Anbieter kann ihn ändern. Kopieren Sie Adresse und Namen aus der Karte und tragen Sie sie in der Verwaltung des Anbieters ein. Manche Anbieter nehmen den Namen erst an, wenn er zur Adresse führt: zuerst also der fehlende Eintrag, dann der Reverse-Name.
- **Fehlender AAAA-Eintrag:** In der DNS-Zone, die die Ersteinrichtung des Servers vorbereitet hat, fügt CelikPanel diesen Eintrag einmal von selbst hinzu und setzt ihn nicht wieder ein, wenn Sie ihn entfernen. Liegt die Zone auf diesem Server und fehlt der Eintrag noch, klickt ein Administrator auf **AAAA-Eintrag hinzufügen**; liegt das DNS anderswo, kopieren Sie den Eintrag und fügen Sie ihn dort hinzu, wo Sie das DNS verwalten. Ein bereits vorhandener Eintrag wird nicht geändert.

## Mail mit einem Virus {#viruses}

Hat der Server einen Virenschutz, wird jede eingehende und ausgehende Nachricht sowie jede zwischen Postfächern samt Anhängen geprüft; Sie müssen nichts ein- oder ausschalten. Eine Nachricht mit einem Virus wird nicht angenommen:

- eine an Sie gesendete wird schon beim Empfang abgewiesen und erreicht Ihr Postfach nicht;
- senden Sie eine infizierte Datei, meldet Ihr Mailprogramm, dass der Server die Nachricht abgewiesen hat;
- auch Ihre Website sendet ihre Mail mit dem Passwort eines Postfachs (Port 587 oder 465) und erfährt deshalb, dass der Server die Nachricht abgewiesen hat;
- Mail, die der Server selbst erzeugt, etwa eine automatische Antwort, wird nicht zugestellt, wenn sie einen Virus enthält, und erscheint in der Zustellungssuche als **Verworfen**.

Der Inhalt eines passwortgeschützten Archivs kann nicht geprüft werden. Öffnen Sie keinen Anhang, den Sie nicht erwartet haben, auch nicht von Bekannten.

## Mail von einem anderen Anbieter kopieren {#copy}

Liegt Ihre Mail noch bei einem anderen Anbieter, kann dieser Server die Nachrichten jedes Postfachs dort in das Postfach mit derselben Adresse hier kopieren. Der alte Server wird nur gelesen: Dort wird nichts gelöscht, geändert oder auch nur als gelesen markiert. Sie brauchen das Passwort jedes Postfachs beim alten Anbieter.

1. Klicken Sie unter **Konten** auf **Mail von einem anderen Server kopieren…**.
2. Geben Sie den **Name des Mailservers beim alten Anbieter** ein, wie er in dessen Mail-Einstellungen steht, zum Beispiel `imap.example.com`, und klicken Sie auf **Weiter**. Verwendet wird Port 993.
3. Jedes Postfach der Domain hat eine Zeile. Geben Sie das **Passwort auf dem alten Server** ein. **Postfach hinzufügen** ergänzt eine Adresse, die es hier noch nicht gibt; **Zeilen einfügen** nimmt viele auf einmal, pro Zeile einmal `address password` (Adresse, Leerzeichen, Passwort), und behält den eingefügten Text nicht.
4. Klicken Sie auf **Prüfen**. In jeder Zeile steht, ob der alte Server die Anmeldung angenommen hat, wie viele Ordner und Nachrichten er enthält und ob sie in das Postfach hier passen. Mail, die auf anderem Weg in ein Postfach hier gelangt ist (nicht mit diesem Werkzeug kopiert), wird nicht erkannt und kann doppelt erscheinen.
5. Das Fenster nennt zuerst die Postfächer, die es hier erstellt, mit demselben Passwort. Lesen Sie **Bevor Sie beginnen** und klicken Sie dann auf **Kopieren starten**.

Sie können das Fenster oder den Browser schließen: Das Kopieren läuft weiter, zwei Postfächer gleichzeitig, und der Bereich „Mail“ zeigt, wie weit es ist. **Stoppen** beendet es; was kopiert wurde, bleibt. Mail, die während des Kopierens auf dem alten Server eintrifft, wartet möglicherweise bis zum nächsten Kopieren.

Beim ersten Kopieren eines Postfachs wird hier nichts gelöscht. Ein erneutes Kopieren gleicht das Postfach an das alte an: Nachrichten, die seit dem letzten Kopieren auf dem alten Server gelöscht wurden, werden auch hier gelöscht. Mail, die direkt hier angekommen ist, und was Sie hier getan haben (gelesen, in Ordner einsortiert, gelöscht), bleibt, wie es ist: Eine hier gelöschte Nachricht bleibt gelöscht. Weil ein erneutes Kopieren auch löscht, nennt das Fenster die bereits kopierten Postfächer und lässt Sie vor dem Start mit **Ich habe verstanden, erneut kopieren** bestätigen; ohne diese Antwort beginnt der Server mit einem solchen Postfach nicht.

:::warning
Leeren Sie das alte Postfach nicht, nur weil es kopiert ist, solange das letzte Kopieren noch aussteht: Ein erneutes Kopieren würde diese Nachrichten auch hier löschen.
:::

Danach:

1. Stellen Sie das DNS der Domain (ihren MX-Eintrag) auf diesen Server um. Neue Mail kommt nun hier an.
2. Klicken Sie nach einigen Tagen auf **Erneut kopieren**. Kopiert wird nur, was in der Zwischenzeit auf dem alten Server eingetroffen ist: Mail, die dieses Werkzeug schon kopiert hat, wird nicht noch einmal kopiert, und was dort seither gelöscht wurde, wird auch hier gelöscht. Bestätigen Sie das, wenn das Fenster fragt. Die Passwörter werden erneut abgefragt, weil sie nie gespeichert werden.
3. Behalten Sie das alte Konto noch zwei Wochen, bevor Sie es schließen.

Geht es bei einer Zeile nicht weiter, stehen dort der Grund und wer handelt. Ein falsches Passwort oder ein Zertifikat für andere Namen korrigieren Sie; ein zu kleines Postfach braucht eine höhere maximale Größe; ein unterbrochenes Kopieren wird erneut gestartet und macht dort weiter, wo es war.

## Nächtliche Kopien der Mail {#copies}

Jedes Postfach wird jede Nacht von selbst kopiert, und eine gelöschte Nachricht kann zurückgeholt werden: siehe [Nächtliche Kopien der Mail](guide:mail-backups#nightly).
