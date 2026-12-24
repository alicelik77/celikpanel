---
id: ai-apps
title: KI- und Automatisierungs-Apps
roles: [admin, reseller, customer]
topics: [domain.programs.ai#ai-apps]
keywords: [KI, n8n, Automatisierung, Workflow, open webui, zurückgezogen, Sicherheitssperre]
---

**KI und Automatisierung**, im Bereich **Programme** einer Domain, betreibt eine App wie n8n (Automatisierung von Abläufen) auf einer Domain. Die App läuft unter dem eigenen Konto der Website in einer geschlossenen Sandbox, lauscht nur innerhalb des Servers und öffnet sich über HTTPS unter der Adresse der Domain.

## Vor der Installation {#ai-apps}

Die Seite sagt, was noch nötig ist und wer es bereitstellt:

- **Eine Website und ein Zertifikat.** Apps öffnen sich nur über HTTPS. Hat die Domain noch kein Zertifikat, fordern Sie zuerst im Bereich **Sicherheit** eines an.
- **Eine eigene Subdomain**, etwa `n8n.ajans.celikpanel.net`, ist am besten: Die Domain zeigt die App statt ihrer Website. Die Dateien der Website bleiben und sind wieder da, wenn die App entfernt wird.
- **Das Angebot.** Nichts kann installiert werden, bevor der Administrator die App anbietet, und Ihr Tarif muss sie enthalten. Andernfalls steht in der Zeile, an wen Sie sich wenden.
- **Der Server.** n8n braucht Node.js 24, das der Administrator unter „Komponenten“ → „Node.js“ installiert; fehlt es, steht das in der Zeile.

## Installation {#installing}

1. Klicken Sie neben der App auf **Installieren**.
2. Geben Sie **E-Mail-Adresse des App-Administrators** und **Passwort des App-Administrators** (12 bis 128 Zeichen) ein. Damit melden Sie sich bei der App an; so kann niemand anderes sie zuerst in Besitz nehmen. CelikPanel bewahrt das Passwort nicht auf.
3. Kreuzen Sie an, dass Sie gelesen haben, was die App tun kann und welches Risiko bleibt, und bestätigen Sie.

Die Installation läuft auf dem Server und kann mehrere Minuten dauern. Sie können die Seite schließen; wenn Sie zurückkommen, zeigt sie jeden Schritt. Schlägt ein Schritt fehl, sagt die Meldung, warum und wer handelt; das Installationsprotokoll zeigt Einzelheiten.

## Die App verwenden {#running}

**App öffnen** öffnet sie in einem neuen Tab. Die Zeile zeigt, ob sie **Läuft**, **Gestoppt** ist oder **Läuft, antwortet aber noch nicht**, und wie viel Arbeitsspeicher sie verwendet. Sie können sie **Starten**, **Stoppen**, **Neu starten** und ihr **Protokoll** lesen. **Schlüssel ändern** legt ein neues Administratorpasswort fest oder ersetzt die Anbieterschlüssel einer App, die solche hat.

Limits für Arbeitsspeicher, Prozessor und Prozesse legt der Administrator für jede Installation fest. Kommt mit einer Version des Panels eine neuere Version der App, installiert **Auf … aktualisieren** sie neben der laufenden und schaltet erst um, wenn sie bereit ist.

## Sicherheitssperre {#hold}

Der Administrator kann eine App mit einer Sicherheitssperre belegen, zum Beispiel wenn ein Sicherheitsproblem bekannt wird. Alle Installationen dieser App stoppen und können nicht gestartet oder installiert werden, bis die Sperre aufgehoben ist. Ihre Daten bleiben. Das Aufheben der Sperre startet nichts: Starten Sie die App selbst wieder.

## Warum n8n nicht über einen Reseller verfügbar ist {#n8n-resellers}

Die Lizenz von n8n schränkt ein, es anderen als gehosteten Dienst anzubieten. Deshalb ist es für Reseller und ihre Kunden geschlossen, und nur die eigenen Kunden des Administrators können es verwenden. Das steht auch in der Zeile; Sie müssen nichts tun.

## Open WebUI wurde zurückgezogen {#withdrawn}

Open WebUI wurde am 20. November 2026 aus dem Katalog zurückgezogen: Es brauchte zu viel Speicherplatz und Arbeitsspeicher für die Installation und kann nicht auf jedem unterstützten System laufen. Es kann nicht mehr angeboten, installiert oder aktualisiert werden. Eine bereits vorhandene Installation läuft weiter, weist auf ihrer Domain darauf hin und kann dort gestoppt, gestartet oder entfernt werden.

## Die App entfernen {#removing}

**App entfernen** entfernt den Dienst und seine Programmdateien; die Domain zeigt wieder ihre Website. Die Daten der App (Workflows, Chats, ihre Datenbank) bleiben in ihrem Ordner, außer Sie kreuzen **Auch die Daten der App löschen** an und geben die Domain ein.

Die App hängt nicht vom Panel ab. Sie ist ein gewöhnlicher Systemdienst auf dem Server; die Seite nennt ihn, und der Eigentümer des Servers kann ihn mit `sudo systemctl stop`, gefolgt von diesem Namen, stoppen.
