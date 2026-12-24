---
id: without-panel
title: Den Server ohne CelikPanel betreiben
roles: [admin]
topics: []
keywords: [Unabhängigkeit, eigenständig, systemd, nginx, postfix, bind, powerdns, clamav, Virus, clamd, cron, certbot, Lizenz, außerhalb, Mail-Sicherung, doveadm import, restic, unlock]
---

CelikPanel bedient den Server für Sie; Ihre Dienste gehören ihm nicht. Es sind die gewöhnlichen Dienste des Betriebssystems mit ihren üblichen Konfigurationsdateien, und Sie können sie mit den Standardwerkzeugen pflegen.

## Was weiterläuft {#keeps-running}

Wenn das Panel gestoppt oder nicht erreichbar ist oder auf seine Lizenz wartet, funktioniert weiter:

- Websites (nginx, PHP-FPM) und Node.js-Anwendungen;
- Mail (Postfix, Dovecot) und Webmail;
- DNS (BIND oder PowerDNS), einschließlich der Kopie an einen sekundären DNS-Server;
- Datenbanken (MariaDB, PostgreSQL);
- geplante Aufgaben, die gewöhnliche crontabs des Systembenutzers der jeweiligen Website sind;
- die Erneuerung der Website-Zertifikate durch den eigenen certbot-Timer des Systems.

## Was das Panel weiterhin braucht {#needs-panel}

- die Erneuerung der eigenen Zertifikate des Panels und des Mailservers sowie von Website-Zertifikaten aus älteren Versionen, bis sie neu ausgestellt sind;
- das Wiederherstellen der Firewall-Regeln beim Systemstart;
- geplante Sicherungen der Websites, die nächtlichen Kopien der Mail und das Senden von beidem an einen entfernten Ort.

CelikPanel von einem Server zu entfernen, wird noch nicht unterstützt. Löschen Sie seine Dateien nicht von Hand.

## Änderungen, die Sie selbst vornehmen {#own-changes}

CelikPanel bemerkt Ihre eigenen Änderungen und überschreibt sie nicht stillschweigend:

- Die Konfigurationsdatei einer Website zeigt auf ihrer Seite **Konfigurationsdatei** den Hinweis **Außerhalb von CelikPanel bearbeitet**: Wählen Sie **Die von CelikPanel übernehmen**, **Meine behalten** oder **Von Hand zusammenführen**.
- Die Datei einer Komponente, die geändert wurde, nachdem die Seite sie gelesen hatte, wird nicht überschrieben; laden Sie sie neu und entscheiden Sie.
- Auf dem Server geändertes DNS bleibt erhalten (siehe [DNS und Partnerserver](guide:dns-servers#outside)).
- Die Sucheinstellungen des Mailservers, `/etc/dovecot/conf.d/95-celikpanel-search.conf`, bleiben erhalten, sobald Sie sie bearbeiten; **Suche in Nachrichten** sagt das dann und ändert nichts. Legen Sie die Datei beiseite, damit das Panel sie wieder schreibt.

Auch die Virenprüfung der Mail läuft ohne das Panel weiter: Die Dienste `celikpanel-virus-scan@smtp` und `celikpanel-virus-scan@local` fragen ClamAV zu jeder Nachricht. Um sie dauerhaft auszuschalten, führen Sie den folgenden Befehl aus; Mail wird weiterhin zugestellt, ungeprüft. Das Panel lässt sie ausgeschaltet, auch wenn es neu startet oder aktualisiert wird, und weist auf der Seite des Mailservers darauf hin; **Verbinden** schaltet sie dort wieder ein.

```
sudo systemctl disable --now celikpanel-virus-scan@smtp celikpanel-virus-scan@local
```

Solange Mail geprüft wird, können nur root und die Gruppe `clamav` ClamAV erreichen. Das Programm einer Website erhält seinen Weg dorthin auf seiner eigenen Seite: Setzen Sie das Häkchen bei **Dieses Programm darf hochgeladene Dateien auf Viren prüfen lassen** (siehe [Hochgeladene Dateien auf Viren prüfen lassen](guide:domains-websites#program-scan)). Fügen Sie das Konto einer Website nicht der Gruppe `clamav` hinzu: Wer in ihr ist, kann den Scanner anhalten oder ihn andere Dateien lesen lassen.

Dieser Weg ist ein eigener Dienst, `celikpanel-virus-door`, und funktioniert ohne das Panel. Er lässt nur die Prüfung einer gesendeten Datei durch, und nur für die Konten, die in `/etc/celikpanel-virus-door/list/accounts` stehen, ein Name je Zeile; eine Änderung dort gilt sofort. Nur root kann diese Liste lesen; jedes andere Konto weist das System selbst ab. Ein Programm, das außerhalb des Panels läuft, erhält denselben Weg: Fügen Sie den Namen seines Kontos in einer eigenen Zeile hinzu und lassen Sie das Programm bei `/run/celikpanel-virus-door/scan.sock` fragen. Das Panel ändert nur die Zeilen, die mit seinem Namen enden, und entfernt den Dienst, wenn der letzte Name weg ist. So sehen Sie, wie es um ihn steht, schalten ihn dauerhaft aus und wieder ein:

```
sudo systemctl status celikpanel-virus-door.path celikpanel-virus-door.service
sudo systemctl disable --now celikpanel-virus-door.path celikpanel-virus-door.service
sudo systemctl enable --now celikpanel-virus-door.path
```

Das Panel lässt ihn aus, wenn Sie ihn ausgeschaltet haben, und sagt das auf der Seite des Programms.

Die Suche in Nachrichten ist der eigene Index des Mailservers und funktioniert ohne das Panel. So indexieren Sie, solange sie eingeschaltet ist, ein Postfach von Hand oder löschen seinen Index:

```
sudo doveadm index -u info@example.com '*'
sudo doveadm -o mail_plugins/fts=yes -o mail_plugins/fts_flatcurve=yes fts flatcurve remove -u info@example.com '*'
```

Um sie von Hand auszuschalten, setzen Sie beide Plugins auf `no`, entweder in der Datei des Panels `/etc/dovecot/conf.d/95-celikpanel-search.conf` (das Panel behält dann Ihre bearbeitete Datei und sagt es) oder in `/etc/dovecot/local.conf`, prüfen Sie die Einstellungen und laden Sie neu:

```
mail_plugins {
  fts = no
  fts_flatcurve = no
}
```

```
sudo doveconf -n > /dev/null && sudo systemctl reload dovecot
```

Bevor Sie das Paket des Index (`dovecot-flatcurve`) entfernen, legen Sie sowohl die Datei des Panels `95-celikpanel-search.conf` als auch die eigene Datei des Pakets `/etc/dovecot/conf.d/90-fts-flatcurve.conf` beiseite, die den Index von selbst einschaltet. Die Datei mit der 90 bleibt auch nach dem vollständigen Entfernen des Pakets auf dem Datenträger, weil sie unter einem anderen Paket des Mailservers (dovecot-ldap) eingetragen ist; bleibt sie liegen, nennt der Mailserver ein Modul, das es nicht mehr gibt, und startet nicht. Prüfen Sie dann und laden Sie neu:

```
sudo mv /etc/dovecot/conf.d/95-celikpanel-search.conf /etc/dovecot/conf.d/90-fts-flatcurve.conf /root/
sudo apt-get remove dovecot-flatcurve
sudo doveconf -n > /dev/null && sudo systemctl reload dovecot
```

Das Panel selbst läuft als zwei Dienste; ein Neustart dieser Dienste stoppt die gehosteten Dienste nicht:

```
sudo systemctl status celikpanel-panel celikpanel-agent
```

## Die nächtlichen Kopien der Mail {#mail-copies}

Die Kopien sind gewöhnliche Ordner neben der Mail und können ohne das Panel gelesen werden: `/var/mail/vhosts/.celikpanel-mail-nights/d<domain>/m<mailbox>/<copy>/`. In jeder Kopie ist `mail` das Postfach, wie der Mailserver es ablegt, `account.json` nennt seine Adresse und Einstellungen, `night.json` sagt, wann sie erstellt wurde, und `webmail` enthält die Kontakte und Einstellungen von Webmail. Nur root kann sie öffnen. So finden Sie die Kopien eines Postfachs:

```
sudo -i
cd /var/mail/vhosts
sudo grep -rl --include=account.json '"info@example.com"' .celikpanel-mail-nights
```

Eine größere Zahl im Namen einer Kopie bedeutet eine neuere Kopie. Um ihre Nachrichten in das Postfach zurückzuholen, in Ordner unter **Restored**, arbeiten Sie mit einer zweiten Kopie, weil der Mailserver in das schreibt, was er liest; sie braucht so viel freien Platz, wie die Nachrichten belegen:

```
sudo cp -a .celikpanel-mail-nights/d12/m34/000021-20261222T023011Z-night/mail back
sudo chown -R vmail:vmail back
sudo doveadm import -u info@example.com maildir:/var/mail/vhosts/back Restored all
sudo rm -r back
```

`all` holt alle Nachrichten zurück; `mailbox Sent` an dieser Stelle holt einen einzelnen Ordner zurück. Ohne das Panel werden keine neuen Kopien erstellt und keine gelöscht. Ein Ordner `.celikpanel-mail-back` neben den Kopien bleibt nur zurück, wenn das Zurückholen von Mail im Panel abgebrochen wurde; er enthält zweite Namen von Nachrichten und kann gelöscht werden.

Wurden die Daten des Panels auf einen früheren Stand zurückgesetzt, kann ein neues Postfach eine Nummer erhalten, die ein anderes Postfach hatte. Das Panel kopiert dann nichts dafür und nennt den Ordner mit den Kopien des anderen Postfachs. Verschieben Sie diesen Ordner an einen anderen Ort, dann beginnen die Kopien des neuen Postfachs von selbst:

```
sudo mv /var/mail/vhosts/.celikpanel-mail-nights/d12/m34 /var/mail/vhosts/.celikpanel-mail-nights/kept-m34
```

## Die entfernten Kopien der Mail {#mail-remote-copies}

Die Kopien an einem [entfernten Ort](guide:mail-backups#mail-remote) sind gewöhnliche Ablagen des Programms `restic`, eine für jedes Postfach. Sie können auf jedem Computer mit `restic` 0.14 oder neuer (`sudo apt install restic`), dem Zugang zum Ort und der Passphrase des Orts geöffnet werden. Dieser Server wird dafür nicht gebraucht.

Die Ablage eines Postfachs ist der Ordner `SERVER/mail-NUMBER/DOMAIN-dNUMBER/box-NAME-mNUMBER` unter dem Ordner, den Sie für den Ort angegeben haben. Suchen Sie ihn auf den Internetseiten des Anbieters oder mit `sftp`; endet ein Name auf `-2`, ist es die zweite Ablage desselben Postfachs. Auf einem SFTP-Server:

```
P='sftp:backup@storage.example.com:/backups/panel.example.com/mail-0a1b2c3d/example.com-d12/box-info-m34'
```

Verwendet der Server einen anderen Port, schreiben Sie stattdessen `sftp://backup@storage.example.com:2222//backups/…`, mit zwei Schrägstrichen vor dem Ordner. Bei S3-kompatiblem Speicher, mit Adresse, Bucket und Ordner des Orts:

```
read -r -p 'Access key ID: ' AWS_ACCESS_KEY_ID
read -r -s -p 'Secret: ' AWS_SECRET_ACCESS_KEY
export AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY
P='s3:https://s3.example.com/BUCKET/panel.example.com/mail-0a1b2c3d/example.com-d12/box-info-m34'
```

Listen Sie dann die Kopien auf und holen Sie die neueste zurück. `restic` fragt nach der Passphrase:

```
restic -r "$P" snapshots
restic -r "$P" restore latest --target mail-back
```

Eine ältere Kopie geben Sie statt `latest` mit ihrer ID aus der Liste an. In `mail-back` finden Sie, was eine nächtliche Kopie enthält: `mail` ist das Postfach, wie der Mailserver es ablegt, eine Datei für jede Nachricht, die sich auch als reiner Text öffnen lässt. So bringen Sie die Nachrichten in ein Postfach eines Servers, in Ordner unter **Restored**:

```
sudo mv mail-back/mail /var/mail/vhosts/back
sudo chown -R vmail:vmail /var/mail/vhosts/back
sudo doveadm import -u info@example.com maildir:/var/mail/vhosts/back Restored all
sudo rm -r /var/mail/vhosts/back
```

Wurde `restic` unterbrochen, kann seine Sperre bestehen bleiben, und das Panel sagt, dass ein anderes Programm die Kopien gesperrt hat. Das Panel hebt nur seine eigenen Sperren auf. Wenn niemand mit den Kopien arbeitet, heben Sie die andere auf. `restic` entfernt eine Sperre, deren Lauf auf demselben Computer beendet ist, und jede Sperre, die älter als eine halbe Stunde ist:

```
restic -r "$P" unlock
```

Hat jemand den Kopien eine andere Passphrase gegeben, kann das Panel sie nicht öffnen. Wer sie kennt, gibt ihnen wieder die Passphrase des Orts; `restic` fragt zuerst nach der jetzigen und dann zweimal nach der neuen:

```
restic -r "$P" key passwd
```
