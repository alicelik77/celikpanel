---
id: mail-backups
title: Mail-Sicherungen
roles: [admin, reseller, customer]
topics: [mail-backups#nightly]
keywords: [nächtliche Kopie, gelöschte Nachricht, zurückholen, Mail wiederherstellen, restic, entfernte Kopie der Mail]
---

Die Sicherungen eines Postfachs sind von denen der Website getrennt: nächtliche Kopien auf diesem Server und, sobald Sie es einschalten, eine Kopie an einem Ort außerhalb. Beides steht im Bereich **Mail** der Domain unter **Mail-Sicherungen**.

## Nächtliche Kopien der Mail {#nightly}

Jedes Postfach wird einmal pro Nacht von selbst kopiert, ab etwa 02:30 Uhr Serverzeit, ein Postfach nach dem anderen. Sie müssen nichts einschalten. Aufbewahrt werden die letzten 14 Nächte; der Administrator kann unter **Mail-Sicherungen** im Menü „Server“ 3 bis 60 wählen. Während kopiert wird, kommt weiter Mail an.

:::warning
Die Kopien liegen auf demselben Server und demselben Datenträger wie die Mail. Eine gelöschte Nachricht kann zurückgeholt werden; geht der Datenträger verloren, gehen die Mail und diese Kopien gemeinsam verloren. Dagegen hilft, zusätzlich [eine Kopie an einen anderen Ort zu senden](#mail-remote).
:::

Eine Kopie enthält jede Nachricht in jedem Ordner, die Filter, die hiesigen Einstellungen des Postfachs (Passwort als Hash, Größe, Weiterleitung, Abwesenheitsnotiz) und, wenn Webmail installiert ist, dessen Kontakte und Einstellungen. Die Kopien zählen nicht zum Tarif. Eine Nachricht, die noch im Postfach liegt, belegt keinen Platz doppelt; der Platz einer gelöschten Nachricht wird erst frei, wenn die letzte Kopie mit ihr verschwindet.

Im Bereich **Mail** der Domain zeigt **Mail-Sicherungen** für jedes Postfach, wie viele Kopien es gibt, die neueste und die älteste und wie viel Platz sie belegen. **Jetzt sichern** erstellt sofort eine weitere Kopie jedes Postfachs der Domain. Die drei neuesten so erstellten Kopien werden zusätzlich zu den nächtlichen aufbewahrt. Ein so kopiertes Postfach kann nach einer Stunde erneut mit dem Knopf kopiert werden.

Konnte ein Postfach nicht kopiert werden, stehen in seiner Zeile der Grund, wer handelt und wann es erneut versucht wird; die früheren Kopien bleiben. Bei weniger als 2 GB freiem Speicherplatz oder wenn der Datenträger fast keine Dateinummern (Inodes) mehr hat, wird keine Kopie erstellt, weil sonst die Mail anhalten würde: Zuerst werden die ältesten Kopien gelöscht, die drei neuesten jedes Postfachs bleiben. Der Datenträger wird jede Stunde geprüft. Reicht das nicht, findet der Administrator unter **Mail-Sicherungen** den Knopf **Alle Kopien außer der neuesten löschen…**, solange der Datenträger fast voll ist. Das Löschen von Mail allein schafft keinen Platz, solange eine Kopie sie noch enthält.

Wird ein Postfach oder eine Domain gelöscht, werden die nächtlichen Kopien wie die Mail 30 Tage aufbewahrt, unter **Wartung**, **Überreste von Löschungen**.

## Eine entfernte Kopie der Mail {#mail-remote}

Klicken Sie unter **Mail-Sicherungen** auf **Entfernten Ort hinzufügen…**, kreuzen Sie **Eine Kopie der Mail dieser Domain an einen entfernten Ort senden** an, wählen Sie den Ort und wie viele Kopien aufbewahrt werden, und speichern Sie. Es sind dieselben Orte wie für [die Sicherungen der Website](guide:backups#remote). Der Administrator kann es unter **Mail-Sicherungen** im Menü „Server“ für alle Domains einschalten.

Einmal am Tag, nach der Nacht, wird die neueste nächtliche Kopie jedes Postfachs gesendet, ein Postfach nach dem anderen. Beim ersten Mal wird alles gesendet, später nur, was neu ist. **Jetzt senden** tut es sofort.

:::warning
Die Kopien werden mit der Passphrase des Orts verschlüsselt, bevor sie diesen Server verlassen. Ohne sie kann niemand sie öffnen, auch wir nicht. Klicken Sie vor der ersten Kopie auf **Passphrase anzeigen…** und schreiben Sie sie außerhalb dieses Servers auf.
:::

- **Was die Arbeit macht.** Das Programm `restic` aus den eigenen Paketen des Systems. Es wird installiert, wenn die entfernte Kopie zum ersten Mal eingeschaltet wird, und braucht Debian 13, Ubuntu 26.04 oder neuer. Wird es entfernt, hält nur die entfernte Kopie an, bis der Administrator auf **Erneut installieren** klickt.
- **Was aufbewahrt wird.** Die täglichen und wöchentlichen Kopien, die Sie festlegen. Eine ältere Kopie wird erst gelöscht, wenn eine neuere angekommen ist und die Kopien als unversehrt befunden wurden. Einmal pro Woche wird ein Teil der Kopien zur Kontrolle zurückgelesen. Sendet auch der Administrator diese Mail an denselben Ort, zählt von jeder Art die größere Zahl.
- **Ein Zeitplan, der schon vorher bestand,** beginnt nicht von selbst, Mail zu senden: **Mail-Sicherungen** fragt einmal, mit Angabe der Größe.
- **Wenn etwas nicht stimmt.** In der Zeile des Postfachs stehen der Grund und der nächste Schritt. Ist die Verbindung während einer Sendung abgebrochen, werden die Kopien dort geprüft, bevor das Postfach wieder als aktuell gilt. Ein Postfach, für das es dort zwei Tage lang keine neue Kopie gibt, steht auch unter **Aktuelle Probleme**.
- **Eine Ablage, die fehlt oder beschädigt ist.** CelikPanel beginnt nie von selbst eine neue: Legen Sie sie zurück oder klicken Sie auf **Neue Ablage beginnen…**. Ist nur ihre Einstellungsdatei leer, was vorkommt, wenn am Ort während des Schreibens der Strom ausfällt, heißt der Knopf **Dort löschen und neu beginnen…**: Diese Ablage wird nach Ihrer Bestätigung gelöscht und das Postfach noch einmal gesendet.
- **Ein geklonter Server.** Eine Kopie dieses Servers sendet in dieselbe Ablage wie dieser. CelikPanel sieht dort Kopien, die dieser Server nicht gesendet hat, löscht keine ältere Kopie und sagt das, während weiter gesendet wird. Der Administrator klickt dann auf **Dieser Server macht dort weiter…**, wenn der andere nicht mehr sendet, oder auf **Neue Ablage beginnen…**, wenn beide weitermachen. Dieselbe Zeile kann erscheinen, nachdem der Server auf einen früheren Stand zurückgesetzt wurde.
- **Kopien, die dort bleiben.** Wird ein Postfach gelöscht oder geht seine Mail an einen anderen Ort, bleiben seine Kopien, bis Sie auf **Dort löschen…** klicken. Führt ein anderer eingetragener Ort zum selben Speicher oder hat ein anderer Server einen Teil davon gesendet, heißt der Knopf **Aus der Liste nehmen…**: Nur die Zeile verschwindet, dort wird nichts gelöscht.

## Mail zurückholen {#bring-back}

Klicken Sie im Bereich **Mail** der Domain unter **Mail-Sicherungen** auf **Mail zurückholen…**.

1. Wählen Sie das Postfach oder alle Postfächer der Domain und eine Kopie von einem Tag, an dem die Nachricht noch da war. Gibt es auch eine entfernte Kopie, wählen Sie unter **Wo die Kopien sind**, ob sie von diesem Server oder vom entfernten Ort kommt.
2. Klicken Sie auf **Fehlendes anzeigen**. Die Seite vergleicht die Kopie mit dem Postfach und listet Ordner für Ordner die Nachrichten auf, die in der Kopie, aber nicht mehr im Postfach sind, mit Absender, Betreff und Datum. Der Text einer Nachricht wird nicht angezeigt, und jeder Blick darauf wird im Aktivitätsprotokoll festgehalten.
3. Kreuzen Sie Nachrichten, ganze Ordner oder alles an und klicken Sie auf **Zurücklegen**.

Eine Nachricht kehrt in den Ordner zurück, in dem sie war, mit ihrem Datum und ihren Markierungen; ein gelöschter Ordner wird wieder angelegt. Nichts, was im Postfach ist, wird geändert, ersetzt oder gelöscht, und eine bereits vorhandene Nachricht wird nicht ein zweites Mal gebracht; derselbe Klick fügt also auch beim zweiten Mal nichts doppelt hinzu. Von einem entfernten Ort wird nur geholt, was dem Postfach fehlt, und nur, solange etwa 3 GB des Datenträgers frei bleiben. Eine Nachricht gilt als vorhanden, wenn sie in irgendeinem Ordner des Postfachs liegt, auch im **Papierkorb**: Sehen Sie zuerst dort nach, wenn die Liste sie nicht zeigt.

Sie können die Seite verlassen, während Mail zurückgeholt wird, oder es stoppen; was zurückgekommen ist, bleibt. Die Nachrichten müssen in das Größenlimit des Postfachs passen, wobei ein kleiner Teil für neue Mail frei gehalten wird, und 2 GB des Datenträgers bleiben frei. Ein Mailprogramm zeigt sie, wenn es das Postfach das nächste Mal liest.

Wer die Mail der Domain und ihre Sicherungen verwalten darf, kann Mail zurückholen; ein Teammitglied braucht für beides die Berechtigung zum Verwalten. Der Server braucht Dovecot 2.4 (Debian 13, Ubuntu 26.04 oder neuer). Auf einem älteren System werden die nächtlichen Kopien trotzdem erstellt, und der Administrator holt Nachrichten mit [Befehlen](guide:without-panel#mail-copies) aus einer Kopie.

Wie der Administrator des Servers eine Nachricht ohne das Panel aus einer Kopie holt, steht unter [Den Server ohne CelikPanel betreiben](guide:without-panel#mail-copies).
