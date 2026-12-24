---
id: reading-states
title: Einen Zustand lesen und Hilfe erhalten
roles: [admin, reseller, customer]
topics: [states]
keywords: [Fehler, Problem, warten, erneut versuchen, erneut prüfen, unbekannt, hängt, fehlgeschlagen, Hilfe, Support]
---

Jede Seite in CelikPanel sagt Ihnen dieselben vier Dinge, wenn etwas Aufmerksamkeit braucht: den Grund, wer handeln muss, den nächsten Schritt und wie es danach weitergeht. Dieses Kapitel zeigt, wie Sie das lesen, damit Sie wissen, ob Sie warten, handeln oder jemanden fragen sollten.

## Wird geprüft, konnte nicht geprüft werden, bekannt {#three-states}

Was eine Seite vom Server liest, wird auf eine von drei Arten angezeigt, und diese sehen nie gleich aus.

| Sie sehen | Es bedeutet | Was zu tun ist |
|---|---|---|
| Ein kleines drehendes Symbol und einen Satz, der mit „…“ endet | Das Panel fragt gerade den Server. Es ist nichts schiefgegangen. | Warten Sie einen Moment. |
| Einen gelben Hinweis mit **Erneut versuchen** | Das Panel konnte die Antwort nicht lesen. Das bedeutet nicht, dass etwas fehlt oder kaputt ist, und es wurde nichts geändert. | Klicken Sie auf **Erneut versuchen**. Kommt es immer wieder vor, lesen Sie [Wenn das Panel selbst nicht antwortet](#panel-not-answering). |
| Die Antwort selbst | Der Server hat geantwortet. Erst jetzt zeigt die Seite „keine“, „aus“, „leer“ oder eine Zahl. | Lesen Sie sie und handeln Sie, wenn Sie möchten. |

## Was ein Problem Ihnen sagt {#problem}

Eine Meldung, die Sie aufhält, steht ganz oben bei dem, was sie blockiert. Lesen Sie sie in dieser Reihenfolge:

1. **Was nicht stimmt**, in einem einfachen Satz, mit dem Namen der Domain, des Postfachs oder der Komponente.
2. **Wer handeln muss.** Das können Sie sein, der Serveradministrator, Ihr Anbieter, ein DNS-Anbieter oder Registrar oder der Eigentümer eines anderen Servers.
3. **Der nächste Schritt**, so konkret, wie das Panel ihn nennen kann. Wo das Panel den Schritt selbst ausführen kann, steht ein Knopf neben dem Satz.
4. **Wie es weitergeht**: Das Panel prüft von selbst erneut, Sie klicken auf einen Knopf wie **Erneut prüfen**, oder es ist nichts weiter nötig.

Bei einem Knopf, der sich nicht anklicken lässt, steht der Grund daneben. Der interne Code eines Problems steht unter **Technische Details**; Sie brauchen ihn nur, wenn Sie jemanden um Hilfe bitten.

## Fehlgeschlagen, wartend oder nicht bekannt {#failed-waiting-unknown}

Das Panel unterscheidet drei Situationen, weil jede etwas anderes von Ihnen verlangt.

- **Es ist fehlgeschlagen.** Der Server hat es versucht, und es hat nicht funktioniert. Die Meldung sagt, was versucht wurde und was jetzt gilt, meist der vorherige Zustand. Beheben Sie die Ursache, die die Meldung nennt, und versuchen Sie es dann erneut.
- **Zuerst ist etwas nötig.** Es wurde nichts versucht, weil vorher etwas bereit sein muss: ein Tarif, der die Funktion enthält, eine Komponente auf dem Server, ein DNS-Eintrag bei Ihrem Registrar. Die Meldung nennt, was fehlt und wer es bereitstellt.
- **Das Ergebnis ist nicht bekannt.** Die Änderung wurde gesendet, aber die Antwort kam nicht an, zum Beispiel weil die Verbindung abbrach. Das Panel sendet sie nicht ein zweites Mal. Es liest den aktuellen Zustand erneut und sagt Ihnen dann, ob die Änderung erfolgt ist. Verwenden Sie dafür **Erneut prüfen**; damit wird nur gelesen.

:::warning
Wenn ein Ergebnis nicht bekannt ist, wiederholen Sie die Änderung nicht in einem anderen Tab oder Browser. Warten Sie, bis **Erneut prüfen** gezeigt hat, was geschehen ist.
:::

## Wie Vorgänge weiterlaufen {#resume}

Lange Vorgänge wie das Installieren einer Komponente, eine Sicherung oder das Ausstellen eines Zertifikats laufen auf dem Server und nicht in Ihrem Browser. Wenn Sie die Seite schließen oder die Verbindung verlieren, läuft der Vorgang weiter. Wenn Sie zurückkommen, zeigt die Seite, wie weit er ist. Eine wartende Seite bewegt sich oder sagt, dass Sie nichts tun müssen; Sie müssen die Seite nie neu laden, um ein Ergebnis zu sehen.

## Um Hilfe bitten {#asking}

Wenn Sie ein Problem nicht selbst lösen können, schreiben Sie an die Person, die die Meldung nennt: bei einem Kunden- oder Benutzerkonto an Ihren Anbieter, bei allem auf dem Server an den Serveradministrator. Senden Sie mit:

- die Seite und die Domain, das Postfach oder die Komponente, um die es ging;
- den Satz aus der Meldung und den Code unter **Technische Details**;
- den Zeitpunkt, zu dem es geschah.

Senden Sie nie ein Passwort oder einen privaten Schlüssel. CelikPanel zeigt sie Ihnen nie wieder an, und niemand braucht sie, um zu helfen.

## Wenn das Panel selbst nicht antwortet {#panel-not-answering}

Wenn das Panel nicht erreichbar ist oder sagt, dass es startet, laufen Ihre Websites, Mail, DNS, Datenbanken und geplanten Aufgaben weiter. Sie sind gewöhnliche Dienste des Servers und hängen nicht vom Panel ab. Zertifikate neuer Websites erneuert der Server selbst. Drei Arten erneuert weiterhin nur CelikPanel: das eigene Zertifikat des Panels, das Zertifikat des Mailservers und ältere Website-Zertifikate, die noch nicht neu ausgestellt wurden. Sie laufen nicht sofort ab, ein kurzer Ausfall schadet also nicht. Versuchen Sie es in einigen Minuten erneut. Bleibt das Panel unerreichbar, sagen Sie es dem Serveradministrator.
