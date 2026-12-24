---
id: components
title: Komponenten: Software installieren und anbieten
roles: [admin]
topics: [components]
keywords: [installieren, deinstallieren, php, node.js, Versionen, Zusammenstellung, Paketquelle, nginx, mariadb, postgresql]
---

**Komponenten** listet die Dienste des Servers auf, Laufzeitumgebungen wie PHP und Node.js und Werkzeuge wie CelikDBManager, das Datenbankwerkzeug des Panels. Die Software kommt aus den eigenen Paketen des Betriebssystems; CelikDBManager kommt mit CelikPanel selbst, und dafür wird nichts heruntergeladen.

## Eine Liste {#views}

Jede Komponente, die der Server anbietet, steht in ihrer Kategorie, die installierten zuerst. Eine installierte Zeile zeigt ihren Zustand mit **Starten**, **Stoppen**, **Neu starten**, **Reparieren und starten** und **Verwalten**. Eine Zeile mit **Nicht installiert** hat **Installieren** oder sagt in einer Zeile, warum sie hier nicht installiert werden kann, zum Beispiel **Steht im Konflikt mit Nginx** neben Apache. Mailprogramme des Servers wie Postfix und Dovecot werden mit einer Mail-Einrichtung oben in der Kategorie „E-Mail“ installiert: In ihrer Zeile steht **Mit einer Mail-Einrichtung installieren**. DNS-Programme wählen Sie auf der DNS-Seite.

Beim ersten Besuch sind alle Kategorien geöffnet. **Alle einklappen**, **Alle ausklappen** oder die Überschrift einer Kategorie klappen die Kategorien ein und aus; dieser Browser merkt sich, was Sie eingeklappt haben. Die Suche findet jede Komponente. **Erneut scannen** liest den Server neu, zum Beispiel nachdem Sie selbst etwas installiert haben.

Steht auf einer anderen Seite, dass eine Komponente fehlt, etwa Fail2ban, ClamAV, vsftpd, Python, Node.js oder WireGuard, öffnet der Link **Installieren** hier das Installationsfenster dieser Komponente. Nichts beginnt, bevor Sie bestätigen.

## Installieren und entfernen {#install}

**Installieren** zeigt unter **Benötigt**, was die Komponente braucht, bevor sich etwas ändert: Jede Voraussetzung ist **Installiert**, wird vorher mitinstalliert oder fehlt, mit dem Grund und der Stelle, an der das erledigt wird (die Mailprogramme des Servers kommen zum Beispiel mit einer Mail-Einrichtung). Fehlende Teile, die hier installiert werden können, etwa Nginx und PHP-FPM für Roundcube, werden im selben Vorgang zuerst installiert; schlägt ein Schritt fehl, bleibt, was davor installiert wurde. Bei Roundcube wählen Sie hier die installierte PHP-Version, mit der es läuft. Nach der Installation gibt das Panel Webmail von selbst eine Adresse: den im Panel gespeicherten Hostnamen für Mail, sonst `webmail.` und eine Domain, von der das Panel weiß, dass sie ihm gehört. Auf der Seite von Roundcube steht, worauf es wartet (DNS, das Zertifikat oder etwas, das Sie tun müssen, mit dem Eintrag, der hinzuzufügen ist), und dort bleiben **Adresse ändern…** und **Adresse entfernen…**; wo es auf Sie wartet, bietet es auch **Webmail ohne Adresse lassen** an. Entfernen Sie eine Adresse oder lassen Sie Webmail ohne eine, wird nicht von selbst wieder eine vergeben. phpMyAdmin und phpPgAdmin werden nicht mehr neu installiert: In ihrer Zeile steht, dass CelikDBManager sie ersetzt. Wo eines noch installiert ist, funktioniert es und wird hier wie bisher verwaltet und entfernt. Paketnamen werden nicht aufgeführt; das Fenster bittet Sie nur bei einem Wechsel der Paketquelle um Bestätigung und nennt diese (zum Beispiel PostgreSQL (PGDG)).

**Deinstallieren** stellt eine Frage: Was braucht diese Komponente? Das Fenster antwortet in drei Gruppen:

- **Muss zuerst umgestellt oder entfernt werden**: Websites, Datenbanken, Postfächer, Apps, Zertifikate, VPN-Gegenstellen, Dateien in Quarantäne, die Firewall des Panels oder eine andere Komponente, die selbst verwendet wird. Zu jedem Eintrag führt ein Link dorthin, wo Sie ihn umstellen oder entfernen. Die Entfernung wird abgelehnt, bis die Liste leer ist.
- **Wird zusammen entfernt**: kleine Komponenten, die nichts anderes verwendet und die ohne sie nicht funktionieren, etwa phpPgAdmin bei PostgreSQL. Sie sind angekreuzt; der Server entfernt zuerst sie und dann die Komponente, als einen einzigen Vorgang, der weiterläuft, auch wenn Sie die Seite schließen. Ohne die Häkchen kann die Komponente nicht entfernt werden.
- **Was aufhört**: zum Beispiel Webmail, wenn Roundcube entfernt wird. Mail funktioniert weiter.

Tarife und Konten, die die entfernte Komponente oder Version angeboten haben, verlieren diesen Eintrag. Beim Entfernen eines Datenbankservers bleiben seine Daten erhalten.

**Fertige Zusammenstellungen** installieren mehrere Komponenten nacheinander, etwa **Basis-Mail** oder **Nginx + PHP-FPM**. Bei einer Zusammenstellung, von der noch nichts installiert ist, steht **Installieren**; ist ein Teil schon vorhanden, nennt sie bei **Hinzufügen**, was ergänzt wird. **MariaDB + CelikDBManager** und **PostgreSQL + CelikDBManager** installieren den Datenbankserver und schalten dann CelikDBManager ein, das auf Port 1925 lauscht. Schlägt ein Schritt fehl, installiert **Fortfahren** nur, was noch fehlt; nichts wird entfernt.

## Versionen {#versions}

Von PHP und Node.js bestehen mehrere Versionen nebeneinander; jede Website wählt ihre eigene. Unter **Versionen** in der Zeile können Sie **Version installieren** oder **Version entfernen**. Laufen Werkzeuge wie phpMyAdmin mit einer Version, bietet das Panel an, sie zuerst umzustellen.

Für PHP- oder PostgreSQL-Versionen, die das System nicht mitliefert, kann die Paketquelle des Herstellers nur für diese Komponente hinzugefügt werden, mit **Mit Beschränkung und Aktualisierungen einschalten**. Wird sie später ausgeschaltet, wird nichts entfernt.

## Software anbieten {#offering}

Durch das Installieren erhält niemand etwas. Ein Kunde kann eine Version oder ein Programm nur verwenden, wenn Sie es anbieten und sein Tarif es enthält:

- **Den Kunden angeboten** auf den Seiten von PHP und Node.js: Kreuzen Sie jede Version an. Wird eine ausgeblendet, ändert sich an keiner laufenden Website etwas.
- **Benutzer**, Reiter **Angeboten**: jede Berechtigung, jedes Programm und jede Anwendung. Siehe [Tarife und Rechte](guide:plans-rights#offered).

Einen eigenen Werkzeugkasten für Entwickler gibt es noch nicht; Entwickler verwenden die PHP- und Node.js-Versionen und SSH, wenn ihr Tarif es enthält.

## Suche in Nachrichten {#mail-search}

Ist **Suche in Nachrichten** eingeschaltet, führt der Mailserver einen Index über den Text jeder Nachricht; so antwortet eine Suche in einem großen Postfach sofort, in jedem Mailprogramm und in Webmail. Ein neuer Server erhält sie mit seiner Mail-Einrichtung. Auf einem Server, der schon Mail hatte, öffnen Sie unter **Komponenten** die Seite des Mailservers und klicken Sie bei **Suche in Nachrichten** auf **Einschalten**. Eine Aktualisierung schaltet sie nie von selbst ein.

Das Einschalten geschieht in zwei Teilen: Zuerst wird der Index aufgebaut, dann wird er eingeschaltet. Das Panel schreibt zuerst die Sucheinstellungen des Mailservers in ausgeschalteter Form und installiert dann das Paket des Index, falls es fehlt. Die Installation des Pakets kann den Mailserver neu starten: Mailprogramme werden kurz getrennt und verbinden sich von selbst wieder. Die bereits vorhandene Mail in den Postfächern wird dann im Hintergrund indexiert, ein Postfach nach dem anderen, mit niedrigster Priorität; der Bereich zeigt, wie weit das ist, zum Beispiel `Being prepared: 12 / 40 mailboxes` (auf Deutsch „Wird vorbereitet“). In der Zwischenzeit funktioniert die Suche wie bisher: Sie liest die Nachrichten. Sind alle Postfächer fertig, schaltet das Panel die Einstellungen ein; der Mailserver prüft sie und lädt sie neu. Lehnt er sie ab, bleiben sie aus, die Mail funktioniert wie bisher, und im Bereich steht der Grund. **Stoppen** hält die Vorbereitung an, und **Fortfahren** macht dort weiter, auch nach einem Neustart.

Nach dem Einschalten:

- Mail, die über den Mailserver gespeichert wird (zum Beispiel unter „Gesendet“), wird sofort indexiert. Mail, die der Mailserver zustellt, wird bei ihrer ersten Suche indexiert, und jedes Postfach wird einmal am Tag und nach jedem Kopieren von einem anderen Server erneut durchgesehen.
- Eine Suche, die mehr als zwei Minuten auf den Index eines Postfachs warten muss (zum Beispiel direkt nach einem großen Kopiervorgang), wird im Mailprogramm mit der Meldung beantwortet, es in Kürze noch einmal zu versuchen, während das Indexieren weiterläuft; etwas später funktioniert sie.
- Gefunden werden ganze Wörter und Wortanfänge, dazu andere Formen eines Worts (standardmäßig für Englisch, auch für Türkisch, wo das System die Sprachdaten dazu hat: „payment“ findet auch „payments“). Ein Stück aus der Mitte eines Worts, etwa ein Teil einer Bestellnummer, wird nicht gefunden.
- Indexiert werden die ersten 512 KB des Textes einer Nachricht (etwa die Länge eines dicken Buchs); der Rest einer längeren Nachricht nicht, die übrigen Nachrichten des Postfachs schon. Anhänge werden nicht gelesen.
- Ein Postfach, das nicht indexiert werden konnte, wird im Bereich gezählt und beim nächsten täglichen Durchgang erneut versucht.

Größe und Speicherplatz:

- Der Index belegt meist etwa ein Fünftel der Größe des Mailtextes (gemessen: 125 MB gewöhnliche Mail, 28 MB Index). Mail aus zufälligen Wörtern, in der sich keine Wörter wiederholen, kann ein Mehrfaches ihrer eigenen Größe belegen (gemessen: 150 zufällige Nachrichten zu 2 MB, 336 MB Index).
- Der Index zählt nicht zum Größenlimit eines Postfachs.
- Das Indexieren hält an, wenn auf dem Datenträger mit der Mail noch 2 GB frei sind. Ist die Suche eingeschaltet und wird der Datenträger so voll, schaltet das Panel die Suche innerhalb einer Minute aus und behält die Indexdateien; die Mail selbst ist nicht betroffen (Nachrichten kommen an und werden gelesen wie bisher; die Suche liest die Nachrichten). Schaffen Sie auf diesem Datenträger Platz und klicken Sie dann auf **Fortfahren**: Das Panel sieht jedes Postfach noch einmal durch und schaltet sie ein. Von selbst schaltet sie sich nie wieder ein, und **Einschalten** und **Fortfahren** werden abgelehnt, solange auf dem Datenträger 2 GB oder weniger frei sind.

Ausschalten und Ablehnungen:

- **Ausschalten** fragt zuerst nach. Die Suche liest danach wieder die Nachrichten, die Indexdateien aller Postfächer werden gelöscht, und keine Nachricht wird angerührt. Das Paket bleibt installiert.
- Bietet das System kein Paket für den Index an (bei Ubuntu liegt es im Teil „universe“ der Paketquellen) oder nur in einer anderen Version als der des Mailservers, steht das im Bereich, und nichts wird geändert; schalten Sie diesen Teil der Paketquellen ein oder installieren Sie zuerst die ausstehenden Aktualisierungen des Servers und klicken Sie dann noch einmal auf **Einschalten**.

## Wenn etwas nicht stimmt {#problems}

Ein gestoppter Dienst erscheint in seiner Zeile und in der Übersicht unter **Erfordert Aufmerksamkeit**. **Reparieren und starten** versucht, ihn zu reparieren und zu starten. Bei einer fehlgeschlagenen Installation oder Änderung steht, was versucht wurde und was jetzt gilt.
