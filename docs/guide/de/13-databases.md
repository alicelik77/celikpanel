---
id: databases
title: Datenbanken
roles: [admin, reseller, customer]
topics: [domain.databases#domain-databases, databases#databases-page]
keywords: [Datenbank, mysql, mariadb, postgresql, Benutzer, Passwort, phpmyadmin, phppgadmin, Rechte]
---

Eine Website wie WordPress bewahrt ihre Inhalte in einer Datenbank auf. CelikPanel erstellt auf dem Server Datenbanken für MariaDB (MySQL) und PostgreSQL, jeweils mit einem eigenen Benutzer. Ein lokaler MySQL-Server, der anstelle von MariaDB läuft, wird nicht verwaltet: CelikPanel ändert seine Datenbankkonten nicht; das tut der Administrator des Servers auf dem Server selbst.

## Im Bereich „Datenbanken“ der Domain {#domain-databases}

Am schnellsten geht es von der Domain aus. Öffnen Sie die Domain, dann ihren Bereich **Datenbanken**, und klicken Sie auf **Datenbank erstellen**:

1. Geben Sie den **Name der Datenbank** ein. Das Panel stellt die Domain davor: Bei `magaza.celikpanel.net` und `shop` lautet der vollständige Name `magaza_celikpanel_net_shop`.
2. Wählen Sie den **Datenbankserver**.
3. Wählen Sie ein **Passwort**.
4. Klicken Sie auf **Datenbank erstellen**.

Ein Benutzer mit demselben Namen und `_user` am Ende, hier `example_com_shop_user`, wird mit vollem Zugriff angelegt. Ihre Anwendung verbindet sich mit `localhost` und verwendet diesen Namen, diesen Benutzer und dieses Passwort.

## Die Seite „Datenbanken“ {#databases-page}

**Datenbanken** im Menü listet alle Datenbanken auf, die Sie sehen dürfen: ein Administrator jede Datenbank auf dem Server mit ihrem **Inhaber**, ein Reseller die Datenbanken seiner Kunden, ein Kunde seine eigenen, nach Domain gruppiert. Passwörter und der Inhalt einer Datenbank werden hier nie angezeigt.

- **Öffnen** öffnet die Datenbank in CelikDBManager, in einem neuen Fenster, angemeldet als Benutzer der Datenbank. Kann das Werkzeug sie nicht öffnen (es ist ausgeschaltet, das Passwort des Benutzers wird nicht im Panel aufbewahrt oder der Browser hat das Fenster blockiert), bringt der Knopf Sie zur Domain der Datenbank, in ihren Bereich **Datenbanken**; dort stehen der Grund und was zu tun ist.
- Der Name der Datenbank führt zu ihrer Domain, in den Bereich **Datenbanken** mit den Verbindungsdaten und Benutzern.
- **Mehr › Neues Passwort…** gibt einem Benutzer der Datenbank ein neues Passwort. Programme, die das alte Passwort verwenden, können sich nicht mehr verbinden, bis sie das neue erhalten; eine von CelikPanel installierte Anwendung erhält es automatisch.
- **Mehr › Löschen…** löscht die Datenbank und alle ihre Daten, sobald Sie ihren Namen eingegeben haben. Ihre Benutzer werden nicht gelöscht; wird die Datenbank im Bereich **Datenbanken** ihrer Domain gelöscht, wird auch der mit ihr angelegte Benutzer entfernt.
- **Datenbank hinzufügen** fragt **Für welche Domain?** und öffnet den Bereich **Datenbanken** dieser Domain mit dem Formular.

Was zum Server gehört, steht nicht auf dieser Seite. Verbindungen von außen schaltet ein Administrator unter **Sicherheit**, **Nach außen offen**, ein oder aus; das Konto, mit dem CelikPanel sich mit MariaDB oder PostgreSQL verbindet, findet er auf der Seite dieses Dienstes unter **Komponenten**.

## phpMyAdmin und phpPgAdmin, wo noch installiert {#web-tools}

phpMyAdmin und phpPgAdmin werden nicht mehr neu installiert: CelikDBManager, das mit CelikPanel kommt, ersetzt sie. Auf einem Server, auf dem eines davon noch installiert ist, funktioniert es wie bisher: Unter **Datenbankwerkzeuge im Browser** im Bereich **Datenbanken** der Domain steht **phpMyAdmin öffnen** (MariaDB) oder **phpPgAdmin öffnen** (PostgreSQL). Das Werkzeug öffnet sich in einem eigenen Fenster, unter der Adresse des Panels auf einem eigenen Port (1924): Der Knopf erzeugt einen einmaligen Zugang, der eine Minute gilt und nur in diesem Browser funktioniert, solange er am Panel angemeldet ist. Während das Werkzeug offen ist, werden Ihre Anmeldung am Panel, die Lizenz, eine Sperre und Ihre Rolle bei jeder Anfrage erneut geprüft; endet Ihre Sitzung im Panel, schließt sich auch das Werkzeug. Die Arbeit in einem Werkzeug zählt als Nutzung des Panels: Ein Klick, eine Taste oder ein Scrollen im Fenster des Werkzeugs erhält Ihre Anmeldung am Panel, höchstens einmal pro Minute. Eine Seite des Werkzeugs, die sich von selbst neu lädt oder prüft, tut das nicht; ein offen gelassenes Werkzeugfenster endet also nach der im Panel eingestellten Zeit ohne Aktivität. Ein alter oder ungewöhnlicher Browser, der nicht mitsendet, woher eine Anfrage kommt (Fetch-Metadata-Header), wird nach dieser Zeit abgemeldet, auch während Sie in einem Werkzeug arbeiten. Das Fenster des Werkzeugs funktioniert nur von der Netzwerkadresse, von der es geöffnet wurde. Melden Sie sich mit dem Datenbankbenutzer und seinem Passwort an. phpMyAdmin zeigt nur die Datenbanken dieses Benutzers; phpPgAdmin listet alle Datenbanken auf dem Server mit Namen auf und öffnet nur jene, mit denen der Benutzer sich verbinden darf.

Blockiert der Browser das neue Fenster, erscheint unter dem Knopf ein Link, der eine Minute gilt. Große Dateien importieren Sie mit **Importieren** bei der Datenbank im Panel: Die Werkzeuge nehmen nur kleinere Dateien an, und die Import-Seite von phpMyAdmin nennt ihr Limit. Der Kasten prüft von selbst, ob Port 1924 von diesem Browser aus antwortet. Tut er das nicht, schließt ihn entweder eine Firewall vor dem Server (dann gibt der Eigentümer des Servers TCP 1924 dort frei), oder dieser Browser hat das Zertifikat des Panels für diesen Port noch nicht akzeptiert (öffnen Sie einmal die im Kasten verlinkte Adresse und akzeptieren Sie es).

Die Seite **Datenbanken** des Administrators nennt das noch installierte Werkzeug und führt zu seinem Eintrag unter **Komponenten**, wo es entfernt wird, sobald niemand es mehr verwendet. Steht im Kasten, dass Port 1924 nicht frei ist (das Panel selbst, eine Node.js-Website oder ein anderes Programm verwendet ihn), steht dort und unter **Aktuelle Probleme**, was zu tun ist.

## Passwörter {#passwords}

CelikPanel bewahrt Datenbankpasswörter versiegelt auf und zeigt sie nie wieder an. Haben Sie eines verloren, geben Sie dem Benutzer ein neues Passwort und tragen Sie es in die Konfigurationsdatei Ihrer Anwendung ein. Ist die Zahl der Datenbanken Ihres Tarifs erreicht oder der Speicherplatz voll, werden neue Datenbanken abgelehnt; siehe [Limits und Sperre](guide:limits#disk).

:::warning
Beim Löschen einer Datenbank werden alle ihre Daten gelöscht. Erstellen Sie zuerst im Bereich **Sicherungen** der Domain eine Sicherung.
:::

## Ein Benutzer, dem Tabellen gehören {#user-owns-objects}

Bei PostgreSQL kann das Entfernen eines Benutzers abgelehnt werden, den Sie zu einer Datenbank hinzugefügt haben: Dem Benutzer gehören Tabellen oder andere Objekte in dieser Datenbank; deshalb wurde er nicht entfernt und nichts geändert. Das geschieht bei Datenbanken, die dem eigenen Datenbankkonto von CelikPanel gehören; dieses übernimmt nie, was ein Benutzer angelegt hat.

Der Administrator des Servers übergibt diese Objekte zuerst mit einem Befehl auf dem Server an den eigenen Benutzer der Datenbank, der mit ihr angelegt wurde (bei `example_com_shop` ist das `example_com_shop_user`), und entfernt den Benutzer dann noch einmal im Panel. Für den Benutzer `example_com_shop_reader`:

```
sudo -u postgres psql -d example_com_shop -c 'REASSIGN OWNED BY "example_com_shop_reader" TO "example_com_shop_user";'
```

Ein Kunde oder Reseller bittet den Administrator des Servers darum.
