---
id: limits
title: Limits und Sperre
roles: [reseller, customer]
topics: []
keywords: [Limit, Quota, Datenverkehr, Bandbreite, Speicherplatz, voll, gesperrt, Tarif, größerer Tarif, 80 %, 100 %]
---

Ihr Tarif legt fest, wie viel Sie nutzen dürfen: Domains, Postfächer, Datenbanken, Speicherplatz und monatlichen Datenverkehr. Dieses Kapitel erklärt, was geschieht, wenn ein Limit erreicht ist, wer handelt und wie sich alles wieder öffnet. Wegen eines Limits wird nie etwas gelöscht.

## Wo Sie Ihre Nutzung sehen {#my-plan}

**Mein Tarif** in der **Übersicht** und unter **Mein Konto** zeigt zu jedem Limit, wie viel davon genutzt ist, den Speicherplatz aufgeteilt nach Website-Dateien, Mail und Datenbanken sowie **Datenverkehr in diesem Monat**. Bei 80 % und bei 100 % erhalten Sie, Ihr Anbieter und der Administrator eine Mitteilung unter **Mitteilungen zu Datenverkehr und Speicherplatz**.

## Datenverkehr {#traffic}

Datenverkehr ist, was Ihre Websites in einem Kalendermonat an ihre Besucher senden. Er wird alle 5 Minuten gezählt; eine Website kann das Limit also um das überschreiten, was sie in dieser Zeit sendet.

Wenn der Datenverkehr des Monats verbraucht ist:

- zeigen nur die Websites den Hinweis auf das erreichte Datenverkehrslimit;
- funktionieren Mail, Datenbanken und Dateizugriff weiter;
- öffnen sich die Websites am 1. des nächsten Monats von selbst wieder oder wenige Minuten, nachdem Ihr Anbieter das Limit erhöht hat.

Ist Ihr Anbieter ein Reseller, können sich Ihre Websites auch schließen, wenn der gemeinsame Datenverkehr des Resellers verbraucht ist; das steht dann in der Mitteilung.

## Speicherplatz {#disk}

Zum belegten Speicherplatz zählen die Dateien der Websites, Mail und Datenbanken; gemessen wird alle paar Stunden. Sicherungen zählen nicht dazu.

Wenn der Speicherplatz voll ist:

- kann nichts Neues erstellt werden: keine Domain, kein Postfach, keine Datenbank, keine Anwendung, keine manuelle Sicherung und keine Wiederherstellung;
- sind Uploads geschlossen: Der Dateimanager lehnt sie ab, FTP und SFTP werden schreibgeschützt (Herunterladen funktioniert weiter), und PHP-Websites nehmen keine hochgeladene Datei an;
- laufen die Websites weiter, und Mail wird zugestellt, solange im jeweiligen Postfach Platz ist.

Wer handelt: Sie löschen Dateien, Mail oder Datenbanken, die Sie nicht mehr brauchen, oder fragen nach einem größeren Tarif. Nach der nächsten Messung unter dem Limit öffnet sich innerhalb weniger Stunden alles von selbst wieder.

Bleibt die Nutzung über dem Limit, warnt nach 5 Tagen eine Mitteilung, und nach 7 Tagen wird das Abonnement gesperrt.

## Wenn Ihr Abonnement gesperrt ist {#suspended}

Ein gesperrtes Abonnement zeigt nach der Anmeldung nur eine Seite: **Ihr Abonnement ist gesperrt**. Ihre Websites, Mail, Datenbanken und übrigen Dienste sind ausgeschaltet. Es wurde nichts gelöscht.

Auf der Seite steht:

- **Warum:** der Grund, den Ihr Anbieter angegeben hat, oder dass der Speicherplatz 7 Tage über dem Limit lag, oder dass das Enddatum des Abonnements vorbei ist;
- **Wer das ändern kann:** Ihr Reseller oder der Serveradministrator;
- **Was zu tun ist:** Wenden Sie sich an ihn und bitten Sie ihn, das Abonnement zu entsperren;
- **Wie es weitergeht:** Melden Sie sich nach dem Entsperren erneut an oder laden Sie die Seite neu.

Eine Sperre wegen des Speicherplatzes endet von selbst, sobald eine Messung unter dem Limit liegt. Ihr Anbieter erhöht das Limit oder entsperrt das Abonnement, um Ihnen 7 weitere Tage zum Freigeben von Speicherplatz zu geben.

## Zusammenfassung {#summary}

| Erreicht | Was stoppt | Öffnet sich wieder |
|---|---|---|
| Datenverkehr 100 % | Nur Websites | Am 1. oder Minuten nach dem Erhöhen des Limits |
| Speicherplatz 100 % | Neue Einträge und Uploads | Von selbst, innerhalb weniger Stunden unter dem Limit |
| Speicherplatz 7 Tage über dem Limit | Alle Dienste (Sperre) | Wenn die Nutzung unter dem Limit liegt oder Ihr Anbieter entsperrt |
| Postfach voll | Neue Mail an dieses Postfach | Sobald Platz ist ([Details](guide:mail#full)) |
