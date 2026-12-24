---
id: domains-websites
title: Domains und Websites
roles: [admin, reseller, customer]
topics: [domains#domain-list, domain.overview#overview, domain.site#hosting, domain.programs#programs, domain.security#https]
keywords: [Domain, Website, Weiterleitung, Subdomain, PHP-Version, Zertifikat, https, ssl, lets encrypt, Nameserver, statisch, node.js, Virus, clamd, Hochladen]
---

Alles, was Sie hosten, gehört zu einer Domain: die Website, ihre Mail, ihre Datenbanken und ihr DNS. Dieses Kapitel behandelt das Hinzufügen einer Domain, ihre Seite, ihre Website-Einstellungen und ihr Zertifikat.

## Die Domainliste {#domain-list}

**Domains** im Menü listet Ihre Domains mit Art, belegtem Speicherplatz, Datenverkehr und Status auf. Wählen Sie eine Domain oder **Verwalten**, um ihre Seite zu öffnen. **Website öffnen** öffnet die Website; **Löschen** entfernt die Domain mit ihrer Website und Mail endgültig, sobald Sie ihren Namen eingegeben haben; die Frage zählt auf, was verschwindet und was bleibt. Ihre Datenbanken bleiben auf dem Datenbankserver, verlassen aber das Panel; löschen Sie sie vorher, wenn auch sie verschwinden sollen. Erstellen Sie zuerst eine Sicherung (siehe [Sicherungen](guide:backups#backups)).

## Eine Domain hinzufügen {#adding}

1. Klicken Sie auf **Domain hinzufügen**.
2. Geben Sie den **Domainname** ohne `www` ein, zum Beispiel `magaza.celikpanel.net`. Eine Subdomain wird genauso hinzugefügt: `blog.magaza.celikpanel.net`.
3. Wählen Sie unter **Wofür ist diese Domain?** den Eintrag **Website**; oder **Weiterleitung**, wenn die Domain ihre Besucher nur an eine andere Adresse schickt, und geben Sie dann die **Ziel-URL** ein und wählen Sie die **Art der Umleitung** (301 oder 302); oder **Nur DNS (keine Website)**, wenn die Website anderswo gehostet wird. Aus einer Domain mit Weiterleitung kann später unter **Art der Website** eine Website werden.
4. Lassen Sie **SSL einschalten (Let’s Encrypt)** angekreuzt, wenn die Domain bereits auf diesen Server zeigt.
5. Klicken Sie auf **Domain erstellen**.

Wenn Sie ein Zertifikat angefordert haben, wartet das Fenster darauf, höchstens etwa eine Minute. Lassen Sie es offen; nichts wird doppelt gesendet. Konnte das Zertifikat nicht ausgestellt werden, wird die Website trotzdem erstellt und funktioniert ohne HTTPS; fordern Sie es später an, wie unter [Zertifikate und HTTPS](#https) beschrieben.

## Der Überblick {#overview}

Die Seite einer Domain hat eine Reihe von Bereichen: **Überblick**, **Website**, **Anwendungen**, **Programme**, **Dateien**, **Mail**, **Datenbanken**, **Domain und DNS**, **Sicherheit**, **Sicherungen** und **Erweitert**. Sie sehen nur die Bereiche, die für die Domain und für Sie gelten. Ein Bereich mit mehreren Teilen listet sie unter **Auf dieser Seite** auf. Ein Bereich, den Ihr Tarif nicht enthält, bleibt an seinem Platz, blass und mit einem Schloss; dort steht, wer ihn hinzufügen kann.

Die Zeile unter dem Namen der Domain zeigt **Typ**, **PHP-Version**, **SSL**, **Speicherplatz** und **Datenverkehr** in diesem Monat.

**Diese Domain verbinden**, unter **Überblick** und unter **Domain und DNS**, zeigt, ob der Name auf diesen Server zeigt. Solange er das nicht tut, antwortet nichts von dem, was hier gehostet wird, unter diesem Namen. Es gibt zwei Wege; tragen Sie die Werte bei der Firma ein, bei der Sie die Domain gekauft haben:

- **Weg A** übergibt das DNS an die Nameserver dieses Servers. Mail-Einträge und Zertifikate werden dann für Sie verwaltet.
- **Weg B** belässt das DNS bei Ihrem jetzigen Anbieter; Sie fügen nur die angezeigten Adresseinträge hinzu.

Eine Änderung beim Registrar kann Minuten bis mehrere Stunden brauchen, um sich zu verbreiten. Die Karte prüft 30 Minuten lang jede halbe Minute von selbst; **Erneut prüfen** prüft sofort. Ändern Sie die Einträge nicht noch einmal, solange dort steht, dass sich die Änderung verbreitet.

## Website-Einstellungen {#hosting}

Der Bereich **Website** enthält, was die Website ist und wie Besucher sie erreichen:

- **Art der Website**: der **Projekttyp**: **PHP**, **Statisch**, **Node.js**, **Proxy** oder **Weiterleitung**. Wählen Sie einen und klicken Sie auf **Anwenden**.
- **PHP-Einstellungen**, darunter, und **Umleitungen**, wenn Ihr Tarif sie enthält.

Fertige Anwendungen wie WordPress stehen im Bereich **Anwendungen**, direkt nach **Website** (siehe [Anwendungen](guide:apps-wordpress#catalogue)). Ein Programm, das Sie hochladen, und die KI- und Automatisierungs-Apps stehen im Bereich **Programme** (siehe [Programme](#programs)).

Der Teil **Namen** von **Domain und DNS** enthält **Stammordner der Website (document root)**, **Auf www umleiten** und **Domain-Aliasse**, also weitere Namen, die dieselbe Website zeigen. Der Stammordner wird so angezeigt, wie Ihre Zugänge über FTP, SFTP und SSH ihn sehen, zum Beispiel `/example.com/public_html`. Er gehört zur Website und ändert sich nicht. **Geschützte Ordner** stehen unter **Sicherheit**.

### PHP-Version {#php}

Eine neue Website beginnt als statische Website. Um PHP auszuführen, gehen Sie im Bereich **Website** zu **Art der Website**, wählen Sie **PHP** und eine Version und klicken Sie auf **Anwenden**. Um die Version später zu ändern, gehen Sie im selben Bereich zu **PHP-Einstellungen**, wählen Sie sie unter **PHP-Version** und klicken Sie auf **Anwenden**. Aufgeführt sind nur Versionen, die auf dem Server installiert sind; fehlt **PHP-FPM**, installiert der Administrator es unter **Komponenten**.

## Programme {#programs}

Der Bereich **Programme** ist vorhanden, wenn Ihr Tarif Programme oder KI-Apps enthält oder wenn auf der Website bereits so etwas läuft. Er enthält **Programme und Python-Apps**, für ein selbst erstelltes Programm oder eine Python-Webanwendung, und **KI und Automatisierung** (siehe [KI- und Automatisierungs-Apps](guide:ai-apps#ai-apps)). Das Programm oder die App bedient die Domain dann über HTTPS; wird es entfernt, erhält die Website ihre frühere Art zurück. Auf einer Domain läuft immer nur eines davon, auf einer Node.js-Website keines; dort zeigt der Bereich also nur, was auf der Website bereits läuft, oder ist nicht vorhanden.

## Hochgeladene Dateien auf Viren prüfen lassen {#program-scan}

Ein Programm, das Dateien von Besuchern annimmt, kann den Virenscanner dieses Servers nach ihnen fragen. Setzen Sie unter dem Programm das Häkchen bei **Dieses Programm darf hochgeladene Dateien auf Viren prüfen lassen** und klicken Sie auf **Speichern**; bei einer Node.js-Website steht das Kästchen unter ihren Umgebungsvariablen. Bis dahin ist es aus. Ein laufendes Programm wird beim Speichern neu gestartet.

Das Programm fragt selbst und entscheidet selbst, was mit einer Datei mit Virus geschieht. Das Panel gibt ihm die Adresse des Scanners in der Variablen `CLAMD_SOCKET`; haben Sie diese Variable selbst gesetzt, bleibt Ihre. Die Adresse spricht das clamd-Protokoll, für das es in den meisten Sprachen eine fertige Bibliothek gibt: `PING`, `VERSION` und `INSTREAM`, mit Dateien bis 25 MB. Ihr Programm sollte auch wissen, was zu tun ist, wenn die Antwort ein Fehler ist, denn der Server hat vielleicht keinen Scanner, oder der Scanner startet gerade.

- Die Erlaubnis gilt für alles, was mit dem Konto der Website läuft: ihr Programm, ihr PHP und ihre geplanten Aufgaben. Andere Websites können sie nicht nutzen.
- Sie bleibt, wenn Sie das Programm erneut installieren, und verschwindet, wenn die Website gelöscht wird. Das Wiederherstellen einer Sicherung der Website ändert sie nicht; eine neu angelegte Website beginnt ohne sie.
- Ohne die Erlaubnis weist der Server die Verbindung des Programms ab („permission denied“), und die Datei wird nicht geprüft. Ihr Programm sollte das und jede Antwort, die mit `ERROR` endet, als „nicht geprüft“ behandeln, niemals als „sauber“.
- Hat der Server keinen Virenscanner, sagt die Seite das. Das Programm funktioniert normal; die Prüfung gilt von selbst, sobald der Administrator ClamAV installiert hat.

## Zertifikate und HTTPS {#https}

Öffnen Sie **Sicherheit**; der erste Teil ist **Zertifikat (HTTPS)**:

1. Prüfen Sie unter **Kostenloses Zertifikat (ACME)** die **E-Mail-Adresse** und lassen Sie **Automatische Erneuerung einschalten** aktiv.
2. Klicken Sie auf **Zertifikat anfordern**.

Die Zertifizierungsstelle muss die Domain auf diesem Server erreichen; schließen Sie also zuerst **Diese Domain verbinden** ab. Ein kostenloses Zertifikat erneuert sich von selbst. **Eigenes Zertifikat** nimmt ein gekauftes Zertifikat auf: Fügen Sie **Zertifikat (PEM)** und **Privater Schlüssel (PEM)** ein und klicken Sie auf **Zertifikat hochladen**.

**HTTPS erzwingen** schickt jeden Besucher zu `https://`. Schalten Sie **HSTS einschalten** nur ein, wenn HTTPS dauerhaft funktioniert.

Steht bei **SSL** der Text **Konfiguriert – braucht Aufmerksamkeit**, ist das Zertifikat vorhanden, aber der Webserver oder der Mailserver verwendet es noch nicht. Öffnen Sie **Sicherheit** und klicken Sie auf **Aktivierung erneut versuchen**.
