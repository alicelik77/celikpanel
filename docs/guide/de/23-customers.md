---
id: customers
title: Kunden und Abonnements
roles: [admin, reseller]
topics: [users]
keywords: [Konto, Kunde, Reseller, Einladung, sperren, blockieren, übertragen, löschen, anmelden als]
---

**Benutzer** enthält die Konten, die Sie verwalten: Reseller und Kunden beim Administrator, Kunden beim Reseller.

## Ein Konto erstellen {#create}

Klicken Sie auf **Konto hinzufügen**, füllen Sie **Benutzername**, **E-Mail** und **Rolle** aus und dazu ein **Passwort**, oder kreuzen Sie **Einladung senden, statt ein Passwort festzulegen** an (7 Tage gültig). **Rechte** beginnt mit **Unbegrenzt**; wählen Sie dort einen Tarif oder eigene Rechte (siehe [Tarife und Rechte](guide:plans-rights#plans)). Klicken Sie auf **Erstellen**.

## Blockieren oder sperren {#suspend}

| Knopf | Was stoppt |
|---|---|
| **Anmeldung blockieren** | Nur die Anmeldung. Websites und Mail laufen weiter. |
| **Dienste sperren** | Websites zeigen, dass sie gesperrt sind; Mail wird zurückgehalten, sodass Absender es erneut versuchen; Anmeldungen an Postfächern, Datenbanken, VPN, geplante Aufgaben und Dateizugriff halten an. |

Beim Sperren wird nach einem Grund gefragt, den der Inhaber sieht; wird ein Reseller gesperrt, werden auch seine Kunden gesperrt. Es wird nichts gelöscht; **Dienste entsperren** stellt genau das wieder her, was lief. Auch ein Enddatum oder 7 Tage über dem Speicherplatzlimit führen zur Sperre; die wegen des Speicherplatzes endet unter dem Limit von selbst.

## Ein Abonnement übertragen {#transfer}

**Abonnement übertragen**: Wählen Sie **Neuer Inhaber**, dann **Übertragung prüfen** und dann **Übertragen**. Lassen Sie **Alle Passwörter und Schlüssel ändern** eingeschaltet, damit der bisherige Inhaber keinen Zugriff behält. Rechte und Kontingent der empfangenden Seite werden zuerst geprüft.

Der Administrator überträgt zwischen beliebigen Konten, ein Reseller zwischen seinen eigenen Kunden. Klickt ein Kunde auf **Übertragung anfragen**, erscheint das unter **Übertragungsanfragen**.

## Löschen {#delete}

**Löschen** funktioniert nur, wenn das Konto nichts Aktives mehr enthält; andernfalls nennt das Panel, was noch da ist. Der Reiter **Löschbar** listet gesperrte Abonnements auf und was sie noch enthalten. Löschen Sie zuerst ihre Domains und Datenbanken.

:::warning
Das Löschen einer Domain kann nicht rückgängig gemacht werden. Erstellen Sie zuerst eine Sicherung oder sperren Sie stattdessen.
:::

**Anmelden als** öffnet das Panel als dieser Kunde, um ein Problem gemeinsam anzusehen. Das Prüfprotokoll hält es mit beiden Namen fest.

**Benutzernamen ändern** gibt dem Kunden einen neuen Namen für die Anmeldung. Mit dem alten Namen ist keine Anmeldung mehr möglich, und die offenen Sitzungen des Kunden enden; teilen Sie ihm seinen neuen Benutzernamen mit.
