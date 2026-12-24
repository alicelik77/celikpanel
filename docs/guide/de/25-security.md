---
id: security
title: Sicherheit: Firewall, Fail2ban, Notfälle und Schadsoftware
roles: [admin]
topics: [security]
keywords: [Firewall, nftables, fail2ban, Aussperrung aufheben, Prüfung, Notfall, zurückziehen, clamav, Schadsoftware, Malware, Quarantäne, Sperre, Aktualisierungen]
---

**Sicherheit** zeigt die Firewall, die Sicherheitsaktualisierungen des Systems, Fail2ban und eine **Sicherheitsprüfung**, die nur liest.

## Firewall {#firewall}

Die Firewall schließt jeden eingehenden Port außer denen des Panels, von SSH und der laufenden Dienste; das Installieren oder Entfernen eines Dienstes ändert sie. **Einschalten** fragt zuerst nach und wirkt sofort. **Für Neustart speichern** erhält die Regeln nach einem Neustart. **Ausschalten** setzt jeden Port auf die Voreinstellung des Systems zurück.

SSH wird nie geschlossen. Ist SSH installiert, lauscht aber nicht, wird das Einschalten abgelehnt, bis Sie es starten. Ohne SSH müssen Sie bestätigen, dass Sie die Konsole Ihres Anbieters bräuchten, wenn Sie den Zugriff auf das Panel verlieren.

## Fail2ban und die Prüfung {#fail2ban}

Fail2ban blockiert Adressen, deren Anmeldung immer wieder fehlschlägt. **Fail2ban verwalten** zeigt **Jails** und **Ausgesperrte IPs** mit **Aussperrung aufheben**; die Konfiguration kann hier gelesen, aber noch nicht bearbeitet werden.

Die **Sicherheitsprüfung** prüft die Firewall, die Anmeldung über SSH, einen ausstehenden Neustart, die Signaturen der Aktualisierungen und das Zertifikat des Panels. Sie liest nur; **Erneut ausführen** wiederholt sie.

## Sicherheitsnotfall {#emergency}

PHP, Node.js, MariaDB und PostgreSQL sind die Programme, mit denen Kundenwebsites direkt laufen; deshalb gibt es diese Schritte nur für sie. Hat eines davon eine Sicherheitslücke und noch keine Korrektur, öffnen Sie **Sicherheitsnotfall** ganz unten auf seiner eigenen Seite (**Komponenten**, dann **Verwalten**) oder folgen Sie seinem Link unter **Sicherheitsnotfall** auf dieser Seite. Solange ein Notfall offen ist, steht in seiner Zeile unter **Komponenten** der Hinweis **Sicherheitsnotfall offen**. Es gibt vier Schritte, der leichteste zuerst:

1. Zurückziehen (Schritt 1): Niemand kann es für etwas Neues wählen; Websites, die es verwenden, laufen weiter. Das lässt sich rückgängig machen.
2. **Notstopp (Schritt 2)**: gestoppt und gesperrt; betroffene Websites zeigen eine Wartungsseite.
3. **Websites umstellen (Schritt 3)** auf eine andere Version; Websites, die nicht umgestellt werden können, werden aufgeführt.
4. **Notfallentfernung (Schritt 4)**: Das Paket wird entfernt. Dateien, Datenbanken und Postfächer bleiben.

Die Schritte 2 bis 4 listen auf, wer betroffen ist, und fragen nach einem Grund, dem eingegebenen Namen und Ihrem Passwort. Kunden und Reseller werden im Panel und per E-Mail benachrichtigt. Sobald eine Korrektur installiert ist, bringt **Wieder einschalten (Patch installiert)** alles zurück. Kein Schritt löscht Kundendaten.

Bei den **KI- und Automatisierungs-Apps**, die über den **Shop** angeboten werden, stoppt **Sicherheitssperre** alle Installationen sofort, ohne Daten zu entfernen; nach **Sperre aufheben** startet jeder Inhaber seine eigene wieder.

## Suche nach Schadsoftware {#malware}

Installieren Sie ClamAV unter **Komponenten**. Der Bereich **Suche nach Schadsoftware** einer Domain bietet **Diese Website durchsuchen** und **Alle Websites des Abonnements durchsuchen**; dort kann der Administrator auch **Jede Website wöchentlich durchsuchen (alle Abonnements, mit niedriger Priorität)** ankreuzen.

Nichts wird automatisch gelöscht. **In Quarantäne verschieben** legt eine gefundene Datei beiseite, **Zurücklegen** bringt sie zurück, und **Endgültig löschen** funktioniert nur aus der Quarantäne. Der Kunde, sein Reseller und die Administratoren werden benachrichtigt. Sind die Signaturen älter als 7 Tage, ist „nichts gefunden“ keine vollständige Entwarnung.

## Mail, die auf Viren geprüft wird {#mail-viruses}

Sind der Mailserver und ClamAV beide installiert, wird jede Nachricht geprüft, ohne dass Sie etwas einschalten müssen. Die Zeile oben auf der Seite des Mailservers (**Komponenten**, Postfix, **Verwalten**) sagt, was jetzt gilt, und nennt bei Bedarf den einen nötigen Schritt:

- **ClamAV installieren**: Der Server hat keinen Virenschutz. ClamAV verwendet etwa 1,1 GB Arbeitsspeicher; auf einem Server mit weniger als 4 GB ist es nicht zu empfehlen.
- **Verbinden**: ClamAV ist installiert, aber die Mail läuft nicht darüber, oder die Prüfung wurde auf dem Server von Hand ausgeschaltet.
- **Starten** oder **Neu starten**: ClamAV ist gestoppt oder antwortet nicht.

Der Virenschutz hält Mail nie auf: Wenn er stoppt, abstürzt oder entfernt wird, wird Mail ungeprüft zugestellt, sofort oder nach höchstens vier Minuten Wartezeit. Während ClamAV seine Virensignaturen erneuert, wartet die Mail darauf, meist weniger als eine Minute. Wenn Sie ClamAV entfernen, nimmt das Panel zuerst die Mail davon weg. Nachrichten über 25 MB und der Inhalt passwortgeschützter Archive werden nicht geprüft.

Auf einem Server mit weniger als 8 GB Arbeitsspeicher verhindert das Panel, dass ClamAV beim Erneuern seiner Signaturen doppelt so viel Arbeitsspeicher verwendet; einen von Ihnen selbst eingetragenen Wert lässt es unverändert.

## Systemaktualisierungen {#os-updates}

**Sicherheitsaktualisierungen** listet ausstehende Aktualisierungen auf und liest nur. Unter Debian und Ubuntu zeigt **Automatische oder manuelle Aktualisierungen** die eine Datei, die geschrieben wird; bestätigen Sie mit **Datei schreiben**. Der Server wird dadurch nie neu gestartet. Unter Arch gibt es eine Anleitung Schritt für Schritt.
