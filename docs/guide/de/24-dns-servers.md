---
id: dns-servers
title: DNS und Partnerserver
roles: [admin]
topics: [dns.servers, dns.infrastructure#infrastructure-zone]
keywords: [dns, Nameserver, ns1, ns2, bind, powerdns, sekundär, Kopie, Glue, Registrar, Zonenübertragung]
---

**DNS und Partnerserver** zeigt, welcher Server für Ihre Namen antwortet und wie das Internet sie sieht. DNS läuft mit BIND oder PowerDNS und antwortet weiter, wenn das Panel gestoppt ist.

## Die Seite lesen {#reading}

Die oberste Karte liest aus dem Internet und nennt **Warum**, **Wer handelt**, **Nächster Schritt** und **Danach**. **Jetzt prüfen** fragt erneut und ändert nichts.

**Ihre DNS-Server** zeigt jeden Server als **Haupt-DNS-Server** (hier werden Änderungen vorgenommen), **Sekundärer DNS-Server** (hält eine Kopie und antwortet ebenfalls) oder **Einziger DNS-Server**. „konnte gerade nicht gefragt werden“ bedeutet unbekannt, nicht kaputt: Prüfen Sie in einigen Minuten erneut.

## Zwei Server {#pair}

Der Haupt-DNS-Server sendet seine Domains mit der üblichen Zonenübertragung an den sekundären, und dieser liefert sie selbstständig aus; keiner braucht das Panel des anderen. Ein sekundärer Server tritt bei der Ersteinrichtung mit einem Beitrittscode bei (siehe [Ersteinrichtung](guide:server-setup#join)). Ein allein eingerichteter PowerDNS-Server wird unter **Erweitert** gekoppelt; ein bereits allein laufender BIND-Server kann auf diesem Weg keinen sekundären erhalten.

## Bei Ihrem Registrar {#registrar}

„Eine Aufgabe bei Ihrem Registrar“ bedeutet, dass das Internet Ihre Nameserver oder ihre IP-Einträge (Glue) noch nicht sieht. Tragen Sie die Werte, die die Karte zeigt, bei Ihrem Registrar ein. Das Panel bemerkt es von selbst; bei Registraren kann das Veröffentlichen Stunden dauern.

## Änderungen außerhalb des Panels {#outside}

„Außerhalb von CelikPanel geändert“ bedeutet, dass das DNS direkt auf dem Server geändert wurde, zum Beispiel mit `rndc`. Das Panel behält Ihre Änderung bei. Solange sie besteht, veröffentlicht das Panel auf diesem Server keine DNS-Änderung; das DNS nach einem solchen Eingriff an das Panel zurückzugeben, ist noch nicht möglich.

## Erweitert {#advanced}

**Erweitert** enthält das DNS-Programm (**Autoritativer DNS-Server**), die Kopplung und **Verbindungen zu DNS-Servern** für Panels, die hier Einträge veröffentlichen. **DNS-Änderungen entziehen** beendet eine solche Verbindung; bestehende Zonen werden weiter ausgeliefert.

## Der eigene Name des Servers {#infrastructure-zone}

Die Ersteinrichtung erstellt eine Zone für die eigenen Namen des Panels: Paneladressen, Mail-Hosts und Nameserver. Sie ist mit **Eigener Name des Servers · nur DNS** gekennzeichnet und hat weder eine Website noch Postfächer. Einträge mit der Kennzeichnung **Von der Ersteinrichtung verwaltet** ändern sich nur, wenn Sie die Ersteinrichtung erweitern; die übrigen Einträge gehören Ihnen.
