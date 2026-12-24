---
id: monitoring-audit
title: Überwachung, Prüfprotokoll und Mitteilungen
roles: [admin]
topics: [monitoring, audit]
keywords: [CPU, Prozessor, Arbeitsspeicher, Speicherplatz, Last, Diagramm, Prüfprotokoll, Protokoll, Verlauf, wer hat was getan, Mitteilung, Warnmeldung, Verfügbarkeit, Dienste, E-Mail]
---

## Überwachung {#monitoring}

**Überwachung** beginnt mit **Aktuelle Probleme** und **Warnmeldungen** und zeichnet dann **Prozessor**, **Arbeitsspeicher**, **Speicherplatz (/)** und **Last (1 Min.)**: Jeder Punkt ist der Durchschnitt von 30 Sekunden und wird 30 Tage aufbewahrt; wählen Sie **1 Stunde** bis **30 Tage**. Die Karte für den Speicherplatz zeigt zusätzlich die Lese- und Schreibgeschwindigkeit des Datenträgers, die Karte für die Last den ein- und ausgehenden Netzwerkverkehr. Erreicht der Prozessor oder der Arbeitsspeicher 90 %, erscheinen unter dem Diagramm die fünf aktivsten Prozesse dieses Moments.

**Dienste** listet jeden installierten Dienst auf: seit wann er läuft, Neustarts in der letzten Stunde, Prozessor und Arbeitsspeicher. **Websites** ruft alle 5 Minuten von diesem Server aus die Startseite jeder Website ab und zeigt, ob sie antwortet und wie viele Tage ihr Zertifikat noch gilt.

Ein Problem, das länger anhält als die Wartezeit unter **Einstellungen für Warnmeldungen** (voreingestellt 10 Minuten), wird zu einer Warnmeldung. Per E-Mail gehen Warnmeldungen nur an Administratoren, deren Adresse unter **Mein Konto** bestätigt ist, höchstens vier E-Mails pro Stunde. Während das Panel oder der Server gestoppt ist, gibt es keine Warnmeldungen: Verwenden Sie für wichtige Websites zusätzlich eine externe Verfügbarkeitsprüfung.

## Prüfprotokoll {#audit}

**Prüfprotokoll** listet auf, wer was getan hat, das Neueste zuerst: **Zeit**, **Benutzer**, **Aktion**, **Detail** und **IP**. Bei Arbeiten mit **Anmelden als** stehen beide Namen. Die Seite zeigt die letzten 200 Einträge, noch ohne Filter und Suche; die Übersicht zeigt die neuesten unter **Letzte Aktivität**.

Sieht das Protokoll auf einem bereits genutzten Server leer aus, laden Sie die Seite neu: Die Liste wurde möglicherweise nicht gelesen.

## Mitteilungen {#notices}

| Wo | Was |
|---|---|
| Übersicht, **Erfordert Aufmerksamkeit** | Ein gestoppter Dienst, eine ausgeschaltete oder nicht gespeicherte Firewall, Probleme beim Erneuern von Zertifikaten, Mail ohne Spamfilter. |
| Übersicht | Eine neue Version des Panels, Systemaktualisierungen, Probleme mit der Lizenz. |
| **Benutzer**, **Mitteilungen zu Datenverkehr und Speicherplatz** | Konten und Reseller-Kontingente bei 80 % oder 100 %. |
| **Überwachung**, **Warnmeldungen** | Probleme, die länger angehalten haben als die Wartezeit für Warnmeldungen; die Übersicht zeigt, wie viele neu sind. |
| E-Mail | Warnmeldungen der Überwachung an bestätigte Administratoren, Mitteilungen zur Nutzung, Funde von Schadsoftware, Mitteilungen über Sicherheitsnotfälle an Kunden. |
