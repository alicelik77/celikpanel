---
id: plans-rights
title: Tarife, Rechte und was angeboten wird
roles: [admin, reseller]
topics: [store]
keywords: [Tarif, Rechte, Berechtigungen, Quota, Limit, unbegrenzt, Kontingent, Speicherplatz, Datenverkehr, Angebot, Shop]
---

Was ein Konto verwenden darf, liegt innerhalb von vier Schichten: was installiert ist, was der Administrator anbietet, was der Reseller hat und was das Konto hat. Der Server setzt das durch; die Seiten blenden aus, was ein Konto nicht verwenden kann.

## Rechte {#rights}

- **Mengen:** Kunden (bei einem Reseller), Domains, Datenbanken, Postfächer, Speicherplatz und monatlicher Datenverkehr. `0` bedeutet **Unbegrenzt**.
- **Berechtigungen:** zum Beispiel **DNS-Einträge bearbeiten**, **Befehlszeile (SSH)**, **VPN**.
- **Software:** PHP- und Node.js-Versionen, Datenbankserver, Webmail, Anwendungen.

Wird ein Recht entzogen, bleibt, was bereits läuft; Neues dieser Art kann nicht erstellt werden.

## Angeboten {#offered}

Unter **Benutzer** kennzeichnet der Reiter **Angeboten** des Administrators jede Berechtigung und jedes installierte Programm als **Angeboten** oder **Ausgeblendet**. Anwendungen wie WordPress stehen unter **Anwendungen (Installation)**. Die integrierten Tarife **Unbegrenzt** folgen dem sofort.

## Tarife {#plans}

**Kundentarife** und, für den Administrator, **Reseller-Tarife**: Klicken Sie auf **Tarif hinzufügen**, füllen Sie **Name des Tarifs** aus, legen Sie seine Teile fest und klicken Sie auf **Speichern**. Eine Änderung, die etwas wegnimmt, zeigt zuerst die Konten, die dem Tarif folgen. **Unbegrenzt** und **Unbegrenzter Reseller** sind integriert und können nicht bearbeitet werden.

Das Panel bringt sechs **fertige Tarife** mit, die Sie verwenden, bearbeiten, umbenennen oder löschen können: **Starter**, **Standard** und **Pro** für Kunden, **Reseller Starter**, **Reseller Standard** und **Reseller Pro** für Reseller. Solange die Liste einen davon als **Bereit** kennzeichnet, gibt er alles Angebotene, auch was Sie später installieren, außer SSH, VPN, Proxy-Websites, Python-Anwendungen, den eigenen Programmen des Kontos und den KI- und Automatisierungs-Apps. Mit Ihrem ersten **Speichern** wird daraus ein gewöhnlicher Tarif mit den Häkchen, die Sie sehen. Ein gelöschter kommt nicht zurück.

**Rechte** in der Zeile eines Kontos bietet **Unbegrenzt**, **Ein Tarif** oder **Eigenes** an. Ändern Sie bei einem Konto mit Tarif einen einzelnen Punkt, wird daraus nach einer Rückfrage **Eigenes**. **Enddatum** sperrt das Abonnement an diesem Tag.

## Als Reseller {#reseller}

- Sie können nur einschränken. Was außerhalb Ihrer Rechte liegt, ist ausgegraut; der Administrator kann es hinzufügen.
- **Unbegrenzt** bei Ihrem Kunden bedeutet alles aus Ihren eigenen Rechten.
- Ihr **Kontingent** begrenzt, was alle Ihre Kunden zusammen tatsächlich nutzen, ganz gleich, was Ihre Tarife vergeben. **Mein Tarif** zeigt **Ihr Reseller-Kontingent**, mit einer Mitteilung bei 80 % und 100 %.

## Tatsächliche Nutzung {#usage}

**Mein Tarif** zeigt jeden Wert. Zum Speicherplatz zählen Website-Dateien, Mail und Datenbanken; der Datenverkehr wird pro Monat gezählt, mit einigen Minuten Verzögerung.

| Am Limit | Was geschieht |
|---|---|
| Eine Menge | Neues dieser Art wird abgelehnt. |
| Datenverkehr | Nur die Websites halten an, bis zum 1. oder bis das Limit erhöht wird. Mail und Dateien funktionieren weiter. |
| Speicherplatz | Nichts Neues wird erstellt, und Uploads halten an. Nach 7 Tagen wird das Abonnement gesperrt; unter dem Limit öffnet es sich von selbst wieder. |

Mitteilungen bei 80 % und 100 % erhalten der Kunde, sein Reseller und der Administrator.

## Shop {#store}

**Shop** gibt einem einzelnen Abonnement Produktrechte, mit **Zugriff vergeben** und **Zugriff entfernen**; installiert wird dabei nichts. In der **Katalogverwaltung** bietet der Administrator die **KI- und Automatisierungs-Apps** an, nachdem er ihre Risiken gelesen hat.
