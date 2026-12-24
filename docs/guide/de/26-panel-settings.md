---
id: panel-settings
title: Paneladresse, Lizenz, Aktualisierungen und Wartung
roles: [admin]
topics: [settings, maintenance]
keywords: [Einstellungen, Port, https, Lizenz, Aktualisierung, Update, Upgrade, zurücksetzen, Neustart, sqlite]
---

**Einstellungen** hat die Reiter **Paneladresse und HTTPS**, **Lizenz**, **CelikPanel-Aktualisierungen** und **Entfernte Sicherungen** (siehe [Sicherungen](guide:backups)). **Wartung** enthält Neustarts und die SQLite-Datenbanken des Systems.

## Adresse und Port {#address}

**Zertifikat des Panels** bietet **Adresse ändern**, **Zertifikat anfordern** und **Erneut prüfen**. **Port des Panels** ändert den Port mit **Port ändern**: Das Panel antwortet auf beiden Ports, Sie bestätigen von der neuen Adresse aus, und ohne Bestätigung kehrt es nach 10 Minuten zum alten Port zurück.

## Lizenz {#license}

Geben Sie den **Lizenzschlüssel** ein und klicken Sie auf **Lizenz aktivieren**. Ohne gültige Lizenz zeigt das Panel statt seiner Seiten eine Lizenzseite; Websites, Mail, Datenbanken und geplante Aufgaben laufen weiter. Kann der Server celikpanel.net nicht erreichen, bleibt die Verwaltung 7 Tage lang offen.

## Das Panel aktualisieren {#update}

Nur Sie, der Eigentümer, aktualisieren das Panel, unter **CelikPanel-Aktualisierungen**, angemeldet als Hauptadministrator.

1. Klicken Sie auf **Nach Aktualisierungen suchen**. Die automatische Prüfung sieht nur nach; nichts installiert sich von selbst.
2. Lesen Sie **Vor dem Aktualisieren**: Das Panel startet einmal neu; Websites, Mail, DNS und Datenbanken laufen weiter.
3. Starten Sie die Aktualisierung. Die Seite zeigt jeden Schritt (Herunterladen, Signatur, reine Leseprüfung, Installation, Bestätigung) und verbindet sich von selbst wieder.

## Wenn eine Aktualisierung nicht abgeschlossen wird {#rollback}

| Sie sehen | Was zu tun ist |
|---|---|
| **Aktualisierung vor Änderung der installierten Version angehalten** | Es wurde nichts geändert. Beheben Sie, was die Meldung nennt; Sie können es gefahrlos erneut versuchen. |
| **Aktualisierung nicht abgeschlossen; vorherige Version wiederhergestellt** | Der Server ist wieder auf der vorherigen Version. Warten Sie auf eine korrigierte Version. |
| Das Ergebnis ist noch nicht bekannt | Die Seite liest die Aufzeichnung des Servers weiter. Starten Sie in der Zwischenzeit nichts. |

Beim Zurücksetzen werden die vorherige Version des Panels und seine Datenbank auf den Stand unmittelbar vor der Aktualisierung gebracht. Alles, was nach der Aktualisierung im Panel getan wurde, geht verloren; prüfen Sie es noch einmal. Websites, Mail, Datenbanken und DNS gehören nicht dazu.

## Wartung {#maintenance}

**Neustarts von Diensten und Server** zeigt, welche Dienste noch mit ersetztem Programmcode laufen, jeweils mit **Neu starten…**, und ob ein Neustart des Servers ansteht. Nichts startet von selbst neu; den Server starten Sie selbst neu.

**SQLite-Datenbanken des Systems** bietet **Integrität prüfen**, **Optimieren** und **Momentaufnahme herunterladen**. Eine Momentaufnahme enthält Kontodaten: Bewahren Sie sie auf wie ein Passwort.
