---
id: getting-started
title: Erste Schritte
roles: [admin, reseller, customer]
topics: [dashboard, account#your-account, help#help]
keywords: [anmelden, Login, Menü, erste Schritte, Sprache, Design, Passwort, Zwei-Faktor]
---

Mit CelikPanel betreiben Sie Ihre Websites, Ihre Mail, Ihre Domains und Datenbanken auf einem Server. Dieses Kapitel zeigt, wo auf dem Bildschirm was zu finden ist, was Sie mit Ihrer Rolle tun können und womit Sie beginnen.

## Anmelden {#signing-in}

Öffnen Sie die Adresse des Panels in Ihrem Browser. Wer Ihnen Ihr Konto gegeben hat, sendet Ihnen diese Adresse, Ihren **Benutzername** und entweder ein Passwort oder einen Link, mit dem Sie eines festlegen.

- Wenn Sie die Zwei-Faktor-Anmeldung eingeschaltet haben, fragt das Panel nach Ihrem Passwort noch nach dem sechsstelligen Code aus Ihrer Authentifizierungs-App.
- Wenn Sie Ihr Passwort vergessen haben, wählen Sie auf der Anmeldeseite **Passwort vergessen?**. Ein Link zum Zurücksetzen wird an die E-Mail-Adresse Ihres Kontos gesendet.
- Bei jeder Anmeldung erhält dieser Browser einen Anmeldeschlüssel, den die Seite des Panels aufbewahrt und mit jeder Anfrage sendet; ohne ihn nimmt das Panel die Anmeldung nicht an. Beim Neuladen und in einem neuen Tab bleibt er erhalten, außer der Browser lässt das Panel ihn nicht aufbewahren (manche privaten oder abgesicherten Modi): Dann steht das auf der Anmeldeseite, und nach dem Neuladen, in einem neuen Tab oder nach dem Schließen eines Tabs ist eine Anmeldung nötig. Auch in einem anderen Browser, unter einer anderen Adresse oder einem anderen Port des Panels oder nach dem Löschen der Websitedaten ist eine Anmeldung nötig.
- Wenn auf der Anmeldeseite steht, dass etwas zwischen Ihrem Browser und dem Panel den Anmeldeschlüssel des Panels entfernt hat, kann das Panel auf diesem Weg nicht verwendet werden: Wer betreibt, was zwischen Ihrem Browser und dem Panel steht (ein Proxy oder ein Sicherheitsprogramm vor dem Server, in Ihrem eigenen Netz oder auf Ihrem Computer), lässt den Header `X-CelikPanel-Session-Proof` in beide Richtungen durch, oder das Panel wird direkt geöffnet, nicht auf diesem Umweg. Auf dem Server wurde nichts geändert.

:::note
CelikPanel fragt nie per E-Mail oder Telefon nach Ihrem Passwort. Geben Sie es nur auf der eigenen Anmeldeseite Ihres Panels ein.
:::

## Der Bildschirm {#the-screen}

- **Das Menü** links enthält alles, was Sie verwalten, gruppiert unter **Hosting** und, für den Administrator, **Server**. Mit **Menü einklappen** lässt es sich auf Symbole verkleinern. Auf dem Telefon öffnen Sie es mit dem Knopf **Menü** oben links.
- **Die Seite** in der Mitte zeigt immer nur eine Sache: eine Liste, eine Domain, eine Komponente.
- **Oben rechts** finden Sie den Hilfeknopf (**?**), die Sprache, das Design des Panels und Ihr eigenes Menü mit Ihrem Namen.

## Wer was tun kann {#roles}

Jedes Konto hat eine Rolle. Das Menü zeigt nur, was Ihre Rolle verwenden kann, und der Server prüft jede Änderung noch einmal, ganz gleich, was der Bildschirm zeigt.

| Rolle | Verwaltet |
|---|---|
| Administrator | Den gesamten Server: Komponenten, Sicherheit, Aktualisierungen, jedes Konto. |
| Reseller | Die eigenen Kunden, die Tarife, die er verkauft, und die eigenen Websites. |
| Kunde | Die eigenen Domains, Websites, Mail, Datenbanken und Sicherungen im Rahmen des Tarifs. |
| Benutzer | Ein Teammitglied, das ein Kunde hinzugefügt hat. Sieht nur die Domains und Bereiche, die der Kunde freigegeben hat. |

Was Ihr Tarif enthält, zum Beispiel ob Sie SSH verwenden dürfen oder wie viele Postfächer Sie erstellen können, legt fest, wer Ihnen Ihr Konto bereitstellt.

## Ihre ersten Schritte {#first-steps}

- **Administrator:** Schließen Sie die **Ersteinrichtung des Servers** ab, sehen Sie sich **Komponenten** an und fügen Sie dann die erste Domain hinzu. Auf der Seite der Ersteinrichtung steht, was noch fehlt und warum.
- **Reseller:** Öffnen Sie **Benutzer**, um einen Tarif und Ihren ersten Kunden anzulegen.
- **Kunde:** Öffnen Sie **Domains**, wählen Sie Ihre Domain und sehen Sie sich ihre Bereiche an: **Website** für die Website, **Mail** für Postfächer, **Dateien** für die Dateien der Website.
- **Benutzer:** Öffnen Sie **Domains**. Sie sehen die Domains, die Ihr Team für Sie freigegeben hat.

## Ihr Konto {#your-account}

Ihr eigenes Menü oben rechts öffnet **Mein Konto**. Dort ändern Sie Ihren Benutzernamen, Ihr Passwort und Ihre E-Mail-Adresse und schalten die Zwei-Faktor-Anmeldung ein. Einen neuen Benutzernamen verwenden Sie ab dann zum Anmelden; dieser Browser bleibt angemeldet, Ihre übrigen Anmeldungen enden. Ein Teammitglied ändert das Passwort im selben Menü mit **Passwort ändern**. **Abmelden** steht unten im Menü.

## Hilfe erhalten {#help}

- Das **?** oben rechts öffnet das Handbuch an der Stelle, die die aktuelle Seite erklärt.
- **Benutzerhandbuch** im selben Menü zeigt alle Kapitel für Ihre Rolle, mit Suche.
- **Rundgang starten** zeigt die wichtigsten Teile des Bildschirms noch einmal in wenigen Schritten.

Wenn es auf einer Seite nicht weitergeht, sagt sie, warum, wer handeln muss und was als Nächstes zu tun ist. [Einen Zustand lesen und Hilfe erhalten](guide:reading-states) erklärt, wie diese Meldungen zu lesen sind.
