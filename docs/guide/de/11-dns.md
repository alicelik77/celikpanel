---
id: dns
title: DNS für Ihre Domain
roles: [admin, reseller, customer]
topics: [domain.dns#records]
keywords: [dns, Zone, Eintrag, A-Eintrag, mx, txt, cname, Nameserver, Registrar, dnssec, ds]
---

DNS sagt dem Internet, wo Ihre Website und Ihre Mail sind. Der Teil **DNS-Einträge** im Bereich **Domain und DNS** der Domain zeigt ihre Zone: die Liste der Einträge, die für den Namen antworten.

## Wo Ihr DNS ausgeliefert wird {#where}

Dort steht, welcher von drei Fällen gilt:

- **Von diesem Server ausgeliefert.** Die Einträge sind aufgeführt, und Sie können sie ändern. Änderungen werden im DNS-Dienst des Servers veröffentlicht und auf seinem zweiten Server, falls es einen gibt.
- **DNS wird bei Ihrem Anbieter verwaltet.** Die Domain verwendet die Nameserver einer anderen Firma. Die Seite listet die Werte auf, die dort einzutragen sind. Diese Liste zeigt, was nötig ist; sie beweist nicht, dass es veröffentlicht ist. Die Karte **Diese Domain verbinden**, unter **Überblick** und oben unter **Domain und DNS**, prüft die öffentlichen Einträge.
- **Über eine autorisierte DNS-Verbindung von CelikPanel verwaltet.** Ein anderer CelikPanel-Server enthält die Zone und veröffentlicht Ihre Änderungen.

## Einträge hinzufügen und entfernen {#records}

1. Klicken Sie auf **Eintrag hinzufügen**.
2. Wählen Sie den **Typ**: `A`, `AAAA`, `CNAME`, `MX`, `TXT`, `NS` oder `SRV`.
3. Geben Sie **Name** (`@` für die Domain selbst, `www` für www.magaza.celikpanel.net), **Wert** und **TTL** ein. Bei `MX` und `SRV` kommt eine **Priorität** hinzu.
4. Klicken Sie auf **Eintrag speichern**.

Um einen Eintrag zu ändern, löschen Sie ihn mit dem Papierkorbsymbol und fügen Sie ihn neu hinzu. **Einträge neu laden** liest die Zone erneut.

Manche Einträge können hier nicht geändert werden. Ein Eintrag, der als unter **Server → DNS und Partnerserver** verwaltet gekennzeichnet ist, gehört zur eigenen Einrichtung des Servers. Enthält Ihr Tarif das Bearbeiten von DNS nicht, werden die Einträge angezeigt, können aber nicht geändert werden; Ihr Anbieter kann es hinzufügen.

:::warning
Ein falscher `A`-, `MX`- oder `NS`-Eintrag kann Ihre Website oder Mail so lange unerreichbar machen, wie die TTL gilt. Notieren Sie den alten Wert, bevor Sie einen Eintrag löschen.
:::

## Die Domain hierher zeigen lassen {#pointing}

Die Domain erreicht diesen Server erst, wenn Sie das bei der Firma einstellen, bei der Sie sie gekauft haben (dem Registrar). Die Karte **Diese Domain verbinden**, unter **Überblick** und oben unter **Domain und DNS**, nennt die genauen Werte: die Nameserver für Weg A oder die Adresseinträge für Weg B. Siehe [Der Überblick](guide:domains-websites#overview).

## Was der Eigentümer der DNS-Server tut {#dns-owner}

Der Administrator des Servers betreibt das DNS-Programm (BIND oder PowerDNS), wählt die Namen der Nameserver und verbindet einen zweiten Server, unter **Server → DNS und Partnerserver**. Der zweite Server kopiert Ihre Zone mit der üblichen Zonenübertragung; Sie müssen dafür in CelikPanel nichts tun.

| Auf der Seite steht | Wer handelt | Was zu tun ist |
|---|---|---|
| Die DNS-Zone ist nicht aktiv | Sie oder der Administrator | Klicken Sie auf **DNS-Zone einschalten**. |
| Die Einträge wurden nicht veröffentlicht | Der Administrator | Beheben Sie das daneben genannte Problem des DNS-Servers und klicken Sie dann auf **DNS erneut veröffentlichen**. |
| Die Einrichtung der gemeinsamen Nameserver ist noch nicht bereit | Der Administrator | Schließen Sie die Einrichtung der Nameserver ab; verwenden Sie bis dahin Weg B. |

Sie müssen nichts neu laden: Sobald die Einträge veröffentlicht sind, zeigt die Seite sie an.

## Die Zone signieren (DNSSEC) {#dnssec}

**Zone signieren** fügt DNSSEC-Signaturen hinzu. Die Seite zeigt dann die DS-Werte, die Sie bei Ihrem Registrar eintragen. Tragen Sie sie zuletzt ein, erst wenn beide Nameserver die signierte Zone ausliefern: Ein zu früh oder falsch eingetragener DS-Eintrag macht die Domain für Besucher unerreichbar, deren Resolver DNSSEC prüfen. Fehlt die Option, enthält Ihr Tarif sie nicht.
