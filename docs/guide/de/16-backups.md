---
id: backups
title: Sicherungen, entfernte Kopien und geplante Aufgaben
roles: [admin, reseller, customer]
topics: [domain.backups#backups, domain.advanced#cron-logs]
keywords: [Sicherung, wiederherstellen, entfernt, s3, sftp, backblaze, wasabi, gpg, Passphrase, cron, geplante Aufgabe, Protokolle]
---

Die Sicherungen einer Domain stehen in ihrem Bereich **Sicherungen**. **Geplante Aufgaben** und **Protokolle** stehen im Bereich **Erweitert**, die Suche nach Schadsoftware unter **Sicherheit** (siehe [Suche nach Schadsoftware](guide:apps-wordpress#malware)).

## Eine Sicherung erstellen {#backups}

Wählen Sie unter **Neue Sicherung erstellen**:

- **Dateisicherung**: nur die Dateien der Website;
- **Datenbanksicherung**: eine mit der Domain verknüpfte Datenbank;
- **Vollständige Sicherung**: die Dateien und jede verknüpfte Datenbank.

Klicken Sie dann auf **Sicherung erstellen**. **Vorhandene Sicherungen** listet sie mit **Wiederherstellen**, **Herunterladen** und **Löschen** auf. Sie liegen in einem geschützten Bereich dieses Servers und zählen nicht zu Ihrem Speicherplatzlimit.

Mail ist in diesen Sicherungen nicht enthalten: Jedes Postfach hat eigene nächtliche Kopien, siehe [Nächtliche Kopien der Mail](guide:mail-backups#nightly).

**Automatische Sicherungen** erstellt von selbst Sicherungen: Wählen Sie **Wie oft** (**Täglich** oder **Wöchentlich**), **Was gesichert wird** und **Aufzubewahrende Kopien** und dann **Einschalten**. Ältere Kopien, die über diese Zahl hinausgehen, werden entfernt.

## Wiederherstellen {#restore}

Klicken Sie neben einer Sicherung auf **Wiederherstellen** und bestätigen Sie. Die aktuellen Dateien und Daten werden ersetzt. Vorher legt CelikPanel eine Sicherheitskopie des aktuellen Stands an, die in der Liste erscheint; entspricht das Ergebnis nicht Ihren Wünschen, stellen Sie diese wieder her. Eine Wiederherstellung, die nicht in Ihr Speicherplatzlimit passt, wird abgelehnt, bevor etwas ersetzt wird.

## Entfernte Kopien {#remote}

Eine Sicherung auf diesem Server übersteht den Verlust des Servers nicht. Ein entferntes Ziel ist Speicher, über den Sie anderswo verfügen: S3-kompatibler Speicher (AWS, Backblaze B2, Wasabi, MinIO, Cloudflare R2) oder ein SFTP-Server.

**Ein Ziel hinzufügen.** Kunden und Reseller tun das unter **Mein Konto**, **Ziele für entfernte Sicherungen**, wenn ihr Tarif es enthält; der Administrator tut es unter **Einstellungen** und kann ein Ziel jedem Konto anbieten.

1. Klicken Sie auf **Ziel hinzufügen**, vergeben Sie einen **Name** und wählen Sie den **Typ**.
2. Geben Sie Adresse und Zugangsdaten des Speichers ein.
3. Wählen Sie eine **Passphrase** mit mindestens 12 Zeichen oder **Starke Passphrase erzeugen**. Jede Kopie wird damit verschlüsselt, bevor sie den Server verlässt.
4. Kreuzen Sie an, dass Sie sie aufgeschrieben haben, und speichern Sie. Das Panel testet zuerst die Verbindung, indem es eine kleine Datei schreibt, liest und löscht. Bestätigen Sie bei SFTP den Fingerabdruck des Serverschlüssels nur, wenn er mit dem auf jenem Server übereinstimmt.

:::warning
Bewahren Sie die Passphrase an einem sicheren Ort auf, nicht auf diesem Server. Ohne sie kann niemand diese Sicherungen öffnen, und CelikPanel kann sie Ihnen nicht zurückgeben, wenn der Server verloren geht. Sie kann später nicht geändert werden; für eine neue fügen Sie ein neues Ziel hinzu.
:::

**Ein Ziel verwenden.** Unter **Sicherungen** zeigt der Abschnitt **Entfernte Kopien** die Ziele, die diese Website verwenden kann:

- **Auch senden an…** neben einer Sicherung sendet diese Sicherung. Die lokale Sicherung bleibt.
- **Zeitplan hinzufügen** sendet täglich oder wöchentlich eine neue Sicherung und behält die Zahl täglicher und wöchentlicher Kopien, die Sie festlegen. Der Zeitplan entfernt nur seine eigenen älteren Kopien.
- **Sicherungen am Ziel anzeigen** listet auf, was dort gespeichert ist; **Wiederherstellen** holt eine davon in diese Website zurück.

Wird ein Ziel entfernt, wird nichts mehr dorthin gesendet; was dort gespeichert ist, bleibt.

## Eine entfernte Kopie ohne das Panel öffnen {#gpg}

Eine entfernte Kopie ist eine gewöhnliche verschlüsselte Datei (`.cpbak.gpg`), neben der eine unverschlüsselte Beschreibung als `.json` liegt. Auf jedem Computer mit `gpg` und `tar`:

```
gpg --output site.cpbak --decrypt backup.cpbak.gpg
mkdir restore && tar -xzf site.cpbak -C restore
```

`gpg` fragt nach der Passphrase. Die Dateien der Website liegen danach in `restore/payload/files.tar.gz` und die Dumps der Datenbanken in `restore/payload/databases/`.

Eine entfernte Kopie der Mail wird [mit anderen Befehlen](guide:without-panel#mail-remote-copies) geöffnet.

## Geplante Aufgaben und Protokolle {#cron-logs}

**Geplante Aufgaben** führt zu festgelegten Zeiten einen Befehl aus, unter dem eigenen Konto der Website. Klicken Sie auf **Aufgabe hinzufügen**, geben Sie den **Zeitplan** in den üblichen fünf Feldern (Minute, Stunde, Tag des Monats, Monat, Wochentag) und den **Befehl** ein und speichern Sie.

**Protokolle** zeigt **Zugriffsprotokoll**, **Fehlerprotokoll** und **PHP-Fehlerprotokoll** der Website, mit Filter und Download.
