---
id: import
title: Ein cPanel-Konto importieren
roles: [admin]
topics: [import]
keywords: [importieren, Import, Umzug, Migration, cpanel, cpmove, Archiv, übernehmen]
---

**Import** bringt ein cPanel-Konto aus seinem cpmove- oder Sicherungsarchiv in CelikPanel. Andere Panels können noch nicht importiert werden.

## Bevor Sie beginnen {#before}

- Legen Sie zuerst den Kunden an; importiert wird in eines seiner Abonnements.
- Kopieren Sie das Archiv als root auf diesen Server in den Importordner, den die Seite nennt, nur für seinen Eigentümer lesbar. Das Panel lädt es nicht für Sie herunter.
- Die Domain darf in CelikPanel noch nicht vorhanden sein; ein Import in eine vorhandene Domain wird abgelehnt.

## Die Schritte {#steps}

1. **Quelle:** Füllen Sie **Pfad des Archivs auf dem Server** aus und klicken Sie auf **Archiv prüfen**. Die Seite listet auf, was das Archiv enthält.
2. **Vorschau:** Wählen Sie das **Zielabonnement**, die Domain, die importiert werden soll, und was übernommen wird: Website-Dateien, Mailkonten und Weiterleitungen, DNS-Einträge, Datenbanken.
3. Klicken Sie auf **Import starten**.
4. **Ergebnis:** Der Import ist abgeschlossen, teilweise abgeschlossen oder sein Ergebnis ist nicht bekannt.

„Teilweise“ listet auf, was nicht übernommen wurde; übernehmen Sie diese Teile von Hand. „Nicht bekannt“ bedeutet, dass die Antwort verloren ging: Sehen Sie sich die Domain an, bevor Sie erneut beginnen.

## Was nicht übernommen wird {#limits}

- Die Nachrichten, die bereits in den Postfächern liegen. Mailkonten behalten ihre Passwörter; ein Postfach ohne Passwort im Archiv wird nicht erstellt. Kopieren Sie die alten Nachrichten mit [Mail von einem anderen Anbieter kopieren](guide:mail#copy).
- Datenbankbenutzer. Legen Sie neue an und tragen Sie sie in die Konfiguration der Website ein.

Prüfen Sie nach dem Import die Website und stellen Sie das DNS oder die Nameserver der Domain auf diesen Server um.
