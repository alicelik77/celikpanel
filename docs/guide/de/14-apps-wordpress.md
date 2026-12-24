---
id: apps-wordpress
title: Anwendungen, WordPress-Werkzeuge und Suche nach Schadsoftware
roles: [admin, reseller, customer]
topics: [domain.applications#catalogue, domain.security.malware#malware]
keywords: [wordpress, prestashop, nextcloud, drupal, joomla, mediawiki, installieren, Plugin, Aktualisierung, Update, Staging, Testkopie, Schadsoftware, Malware, Virus, clamav, Quarantäne]
---

**Anwendungen**, der Bereich direkt nach **Website** auf der Seite einer Domain, installiert eine fertige Anwendung auf einer PHP-Website und enthält Werkzeuge für WordPress. Bei einer anderen Art von Website steht dort, wie daraus eine PHP-Website wird; enthält Ihr Abonnement die Installation von Anwendungen nicht, steht dort, wer sie hinzufügen kann. Die Suche nach Schadsoftware ist im Bereich **Sicherheit**.

## Eine Anwendung installieren {#catalogue}

Der Katalog kann WordPress, PrestaShop, Nextcloud, Drupal, Joomla und MediaWiki enthalten; der Administrator entscheidet, welche angeboten werden. Es handelt sich jeweils um die offizielle Version, die vor dem Entpacken geprüft wird.

Eine Website enthält eine Anwendung, und nur eine leere Website erhält eine; so wird nichts von Ihnen überschrieben. Eine Website, auf der nur die eigene Begrüßungsseite von CelikPanel liegt, gilt als leer, auch wenn sie für statische Dateien erstellt und später auf PHP umgestellt wurde. Unter jeder Anwendung steht, ob diese Website bereit ist oder was fehlt:

- **Benötigt PHP …**: Ändern Sie die PHP-Version der Website unter **PHP-Einstellungen** im Bereich **Website**.
- Fehlende PHP-Erweiterungen: Der Administrator installiert die genannten Pakete.
- Der öffentliche Ordner der Website enthält bereits Dateien: Verschieben oder löschen Sie sie oder verwenden Sie eine neue Subdomain wie `blog.magaza.celikpanel.net`.
- Der öffentliche Ordner der Website konnte nicht gelesen werden: Der Administrator des Servers prüft den Ordner der Website.
- Für diese Website nicht verfügbar: Bitten Sie Ihren Anbieter, die Anwendung anzubieten.

Klicken Sie auf **Installieren** und bestätigen Sie. Das Panel erstellt die Datenbank und führt die eigene Einrichtung der Anwendung aus.

Sobald die Website eine Anwendung enthält, wird der Katalog nicht mehr angezeigt: Der Bereich zeigt die installierte Anwendung mit ihren Aktionen. Um eine andere zu installieren, entfernen Sie diese zuerst, wo der Bereich **Entfernen** anbietet, oder verwenden Sie eine andere Domain oder Subdomain.

## Das Administratorpasswort, einmal angezeigt {#password-once}

Wenn die Einrichtung abgeschlossen ist, zeigt die Seite **Administrator** und **Passwort** der Anwendung. Speichern Sie das Passwort jetzt und klicken Sie dann auf **Ich habe es gespeichert**: CelikPanel bewahrt es danach nicht auf. **Administration öffnen** öffnet die Anmeldeseite der Anwendung. Wurde die Seite geschlossen, bevor Sie das Passwort gesehen haben, zeigt **Passwort anzeigen (einmal)** es noch ein einziges Mal an.

Bei WordPress ist es anders: Dort öffnet sich die eigene Einrichtungsseite, auf der Sie den Namen der Website und Ihren Administrator wählen.

## Wenn die Einrichtung nicht abgeschlossen wird {#setup-failed}

- **Einrichtung erneut versuchen**: Die Dateien sind vorhanden, aber die Einrichtung der Anwendung wurde angehalten. Sie macht dort weiter, wo sie angehalten hat.
- Das Ergebnis ist nicht bekannt (eine Antwort ging verloren): Klicken Sie auf **Entfernen**, um aufzuräumen, und installieren Sie dann erneut.
- Die Installation ist fehlgeschlagen: Auf der Website blieb nichts zurück; lesen Sie den Grund und versuchen Sie es erneut.

## Eine Anwendung entfernen {#removing}

Bei **Entfernen** müssen Sie die Domain eingeben. Die Dateien der Anwendung werden gelöscht, und die Website zeigt ihre Platzhalterseite. Ihre Datenbank bleibt, außer Sie kreuzen **Auch die Datenbank löschen** an; ebenso der Datenordner von Nextcloud.

## WordPress-Werkzeuge {#wordpress}

**WordPress-Werkzeuge** erscheinen, wenn WordPress auf der Website ist. Sie zeigen die WordPress-Version, die Plugins und die Themes, mit Aktualisierungen von wordpress.org.

- **Auf … aktualisieren** aktualisiert WordPress; **Ausgewählte Plugins aktualisieren** aktualisiert die angekreuzten Plugins.
- Vor jeder Aktualisierung wird eine Sicherung erstellt. Schlägt die Aktualisierung fehl, wird die Website auf den vorherigen Stand zurückgesetzt.
- Ist das Ergebnis nicht bekannt, öffnen Sie die Website. Funktioniert sie nicht, stellen Sie im Bereich **Sicherungen** die Sicherung wieder her, die die Meldung nennt.
- Themes: Aktualisieren Sie sie nach einer Sicherung in der eigenen Verwaltung von WordPress (Dashboard). CelikPanel installiert sie nicht, weil wordpress.org für Themes keine Prüfsumme veröffentlicht.
- **Sicherheits- und Wartungsversionen von WordPress automatisch installieren** prüft einmal am Tag. Über Hauptversionen entscheiden weiterhin Sie.

**Auf eine andere Website kopieren (Testkopie)** kopiert Dateien und Datenbank auf eine leere PHP-Website desselben Abonnements und ändert darin die Adresse. Wählen Sie die **Ziel-Website** und klicken Sie auf **Kopieren**. Die Kopie zählt zu Ihren Limits; ein Zurückkopieren auf die Live-Website wird nicht angeboten.

## Suche nach Schadsoftware {#malware}

Im Bereich **Sicherheit** prüft **Suche nach Schadsoftware** die Dateien der Website mit ClamAV. Klicken Sie auf **Diese Website durchsuchen** oder **Alle Websites des Abonnements durchsuchen**. Auf dem Server läuft immer nur eine Suche auf einmal, mit niedriger Priorität; die Seite zeigt den Fortschritt.

Nichts wird automatisch gelöscht. Jede infizierte Datei lässt sich mit **In Quarantäne verschieben** beiseitelegen, mit **Zurücklegen** zurückholen oder mit **Endgültig löschen** entfernen. Ändern Sie nach einem Fund die Passwörter der Website und aktualisieren Sie ihre Software.

Ist ClamAV nicht installiert oder hat es noch keine Signaturen, kann die Suche nicht laufen; mit alten Signaturen läuft sie, aber das Ergebnis warnt, dass neuere Bedrohungen übersehen werden können. In beiden Fällen handelt der Administrator unter **Komponenten**, und Sie starten die Suche erneut.
