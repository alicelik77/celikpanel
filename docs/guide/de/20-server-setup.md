---
id: server-setup
title: Ersteinrichtung des Servers
roles: [admin]
topics: [server-setup]
keywords: [Assistent, Ersteinrichtung, Setup, erster Server, Beitrittscode, zweiter Server, Nameserver, Aufgaben]
---

Der Einrichtungsassistent bereitet einen neuen Server für Websites, Mail und DNS vor. Er zeigt zuerst seinen Plan und ändert nichts, bis Sie ihn starten. Vorhandene Daten bleiben erhalten.

## Mit dem Assistenten oder von Hand {#choice}

Bei der ersten Anmeldung fragt das Panel, wie der Server vorbereitet werden soll. **Mit dem Assistenten einrichten** ist der übliche Weg. Wenn Sie ihn lieber selbst konfigurieren, können Sie den Assistenten später unter **Ersteinrichtung des Servers** öffnen.

## Die Schritte {#steps}

1. **Dieser Server:** **Der erste Server** oder, bei einem zweiten, **Einem vorhandenen Server beitreten**. Beim ersten Server wird nach Ihrer Hauptdomain gefragt.
2. **Anzahl der Server:** **Einen Server** oder **Zwei Server**. Bei zweien hält der zweite eine Kopie des DNS.
3. **Was er tun wird:** Kreuzen Sie **Websites**, **E-Mail**, **DNS (Domainliste)** an. Jeweils steht dabei, was installiert wird. Auf einem Server mit mindestens 4 GB Arbeitsspeicher installiert **E-Mail** auch ClamAV, damit Mail auf Viren geprüft wird. Eine Firewall, die den Zugriff über SSH und auf das Panel erhält, und die Erneuerung der Zertifikate sind immer enthalten.
4. **Namen:** die Adresse des Panels und die Adresse des Mailservers.
5. **Wo die DNS-Liste liegt:** siehe [Möglichkeiten für DNS](#dns).
6. **Zusammenfassung:** was eingerichtet wird und was nicht angetastet wird. Kreuzen Sie die Bestätigung an und klicken Sie auf **Geprüfte Ersteinrichtung starten**.

Weitere Schritte erscheinen nur, wenn sie nötig sind, zum Beispiel wenn vorhandene Einträge zu übernehmen sind. Was den Start verhindert, steht ganz oben, mit einem Knopf zum Beheben oder erneuten Prüfen.

## Möglichkeiten für DNS {#dns}

| Auswahl | Was geschieht |
|---|---|
| **Auf meinen eigenen Servern** | Auf diesem Server läuft BIND oder PowerDNS. Bei zwei Servern ist einer der Haupt-DNS-Server, und der andere hält eine Kopie. |
| **Bei einem externen DNS-Anbieter** | Es wird kein DNS-Programm installiert. Das Panel zeigt die Einträge, die Sie bei Ihrem Anbieter hinzufügen; es schreibt nichts beim Anbieter. |
| **Auf einem anderen CelikPanel** | Die Domainliste liegt auf einem anderen Panel, das mit einem einmaligen Verbindungscode verbunden wird. |

## Während sie läuft {#progress}

Jeder Schritt zeigt **Wartet**, **Läuft**, **Abgeschlossen**, **Fehlgeschlagen** oder **Wartet auf Sie**. Das Panel startet einmal neu, wenn es seine Adresse absichert. Sie können die Seite schließen; die Ersteinrichtung läuft weiter.

**Was bei Ihrem Registrar einzutragen ist** listet die Nameserver und ihre IP-Einträge (Glue) auf. Nur Sie können sie bei Ihrem Registrar eintragen; die Karte wird von selbst als richtig angezeigt, sobald das Internet sie sieht.

## Einen zweiten Server beitreten lassen {#join}

1. Klicken Sie auf dem ersten Server auf **Beitrittscode erstellen**. Der Code wird einmal angezeigt und läuft ab.
2. Wählen Sie auf dem zweiten Server **Einem vorhandenen Server beitreten**, geben Sie die Adresse des ersten Servers und den Code ein und klicken Sie auf **Beitreten**.

## Wenn sie abgeschlossen ist {#done}

**Ihr Server ist bereit** listet auf, was für Sie noch zu tun bleibt, jeweils mit einem Knopf. Fügen Sie dann Ihre erste Website hinzu. **Ersteinrichtung erweitern** fügt später Aufgaben hinzu; entfernt wird dabei nie etwas. Mehr zu DNS: [DNS und Partnerserver](guide:dns-servers).

Installiert die Ersteinrichtung eines neuen Servers MariaDB oder PostgreSQL, schaltet ihr letzter Schritt CelikDBManager ein, mit dem Sie die Datenbanken im Browser verwalten: Es lauscht auf Port 1925 und kann unter **Komponenten** ausgeschaltet werden. Lässt es sich nicht einschalten, wird der Datenbankserver trotzdem installiert, und auf der Abschlussseite steht, dass das Werkzeug aus ist, warum und wie Sie es unter **Komponenten** einschalten. Eine Aktualisierung oder eine spätere Erweiterung schaltet das Werkzeug nie von selbst ein.
