---
id: server-backups
title: Sicherungen auf dem Server und an einem entfernten Ziel
roles: [admin]
topics: []
keywords: [Sicherung, wiederherstellen, entfernt, s3, sftp, Passphrase, gpg, Zeitplan, Aufbewahrung, Ziel]
---

Sicherungen werden pro Website erstellt. Eine Kopie auf dem eigenen Datenträger des Servers übersteht den Verlust des Servers nicht; senden Sie deshalb auch Kopien an einen anderen Ort.

## Auf dem Server {#local}

Jede Domain hat auf ihrer Seite einen Bereich **Sicherungen**: Dateien, Datenbanken oder beides, von Hand oder nach Zeitplan. Vor einer Wiederherstellung wird zuerst eine Sicherheitskopie erstellt. Eine Sicherung des ganzen Servers gibt es im Panel nicht; decken Sie alle Websites mit einem Zeitplan für alle Websites an ein entferntes Ziel ab und verwenden Sie für das System selbst die Momentaufnahmen Ihres Anbieters.

## Entfernte Ziele {#destination}

Klicken Sie unter **Einstellungen**, Reiter **Entfernte Sicherungen**, auf **Ziel hinzufügen**: **S3-kompatibler Speicher** über HTTPS oder ein **SFTP-Server**, nachdem Sie seinen Fingerabdruck bestätigt haben. Wählen Sie eine Passphrase oder **Starke Passphrase erzeugen**. **Testen und speichern** schreibt, liest und löscht vor dem Speichern eine Testdatei. Mit **Konten anbieten** können Reseller und Kunden das Ziel verwenden.

:::warning
Schreiben Sie die Passphrase auf und bewahren Sie sie nicht auf diesem Server auf. Ohne sie kann niemand die Sicherungen öffnen; sie kann nicht geändert werden und wird nie wieder angezeigt.
:::

## Zeitpläne und Wiederherstellung {#schedules}

**Zeitpläne für alle Websites** senden jede Website täglich oder wöchentlich und behalten die Zahl an Kopien, die Sie festlegen. Unter **Sicherungen** einer Website gelten **Zeitplan hinzufügen** und **Auch senden an…** nur für diese Website, und **Sicherungen am Ziel** listet ihre Kopien mit **Wiederherstellen** auf. Wiederhergestellt wird in dieselbe Website, nach einer Sicherheitskopie.

Ein Zeitplan entfernt nur seine eigenen älteren Kopien. **Aus CelikPanel entfernen** löscht am Ziel nichts. Eine fehlgeschlagene Sendung wird bis zu drei Mal wiederholt; ein nicht bekanntes Ergebnis wird erneut gelesen, nie doppelt gesendet.

## Ohne CelikPanel {#without-panel}

Eine entfernte Kopie ist eine gewöhnliche OpenPGP-Datei. Jeder Computer öffnet sie mit `gpg`, Ihrer Passphrase und `tar`:

```
gpg --output site.cpbak --decrypt example.cpbak.gpg
mkdir restore && tar -xzf site.cpbak -C restore
```

Darin liegen die Dateien der Website und ein Dump pro Datenbank.
