---
id: files-access
title: Dateien: Dateimanager, FTP, SFTP und SSH
roles: [admin, reseller, customer]
topics: [domain.files#file-manager, domain.files.access#ftp-sftp]
keywords: [ftp, sftp, ssh, filezilla, hochladen, herunterladen, upload, download, public_html, Schlüssel, Befehlszeile, Terminal]
---

Die Dateien Ihrer Website erreichen Sie auf drei Wegen: mit dem Dateimanager im Panel, mit einem Programm wie FileZilla über FTP oder SFTP und mit einer Befehlszeile über SSH. Jeder davon sieht nur den Ordner Ihrer eigenen Website; der Rest des Servers bleibt verschlossen.

## Wo Sie sie finden {#where}

Öffnen Sie **Domains**, wählen Sie die Domain und öffnen Sie ihren Bereich **Dateien**. Er hat zwei Teile:

- **Dateimanager** bearbeitet die Dateien im Browser.
- **FTP, SFTP und SSH** schaltet den Zugriff von außen ein und zeigt, wie Sie sich verbinden.

Die Dateien Ihrer Website liegen im Ordner `public_html`. Ein Teammitglied (Benutzer) sieht den Dateimanager, wenn der Kunde ihn freigegeben hat, aber nie **FTP, SFTP und SSH**.

## Der Dateimanager {#file-manager}

Der **Dateimanager** listet die Ordner und Dateien der Website auf. Sie können damit:

- einen Ordner öffnen und mit **Eine Ebene nach oben** zurückgehen;
- mit **Hochladen** Dateien von Ihrem Computer übertragen (jeweils eine Datei bis 10 MB; größere über SFTP);
- mit **Neuer Ordner** einen Ordner oder mit **Neue Datei** eine Datei anlegen;
- mit **Bearbeiten** eine Textdatei bis 1 MB, etwa eine Konfigurationsdatei, ändern und speichern;
- mit **Herunterladen** eine Datei auf Ihren Computer holen oder sie mit **Löschen** entfernen.

Bilder, Archive und andere Binärdateien können hoch- und heruntergeladen, aber nicht im Panel bearbeitet werden. Bei vielen Dateien auf einmal geht es mit FTP oder SFTP schneller.

:::warning
Eine gelöschte Datei ist weg. Bevor Sie etwas Wichtiges ändern oder löschen, laden Sie eine Kopie herunter oder erstellen Sie im Bereich **Sicherungen** auf der Seite der Domain eine Sicherung.
:::

## FTP und SFTP {#ftp-sftp}

Oben unter **FTP, SFTP und SSH** zeigt der Block **Verbindungsdaten** alles, was ein Programm braucht, auch solange der Zugriff noch geschlossen ist: ob der Zugriff offen ist, den Benutzernamen, ob ein Passwort festgelegt ist (nie das Passwort selbst), Server und Port für SFTP, Server und Port für FTP und den Startordner. Neben jedem Wert steht ein eigener Knopf **Kopieren**. Ist FTP auf dem Server nicht installiert, steht das in der Zeile für FTP; verwenden Sie dann SFTP.

So öffnen Sie den Zugriff im Formular unter dem Block:

1. Schalten Sie **Dateizugriff (FTP und SFTP)** ein.
2. Wählen Sie unter **Passwort für** Ihren Benutzernamen ein Passwort mit 8 bis 128 Zeichen oder fügen Sie einen SSH-Schlüssel hinzu (siehe [SSH-Schlüssel](#keys)).
3. Klicken Sie auf **Änderung prüfen**. Das Panel zeigt in einfachen Sätzen, was sich auf dem Server ändern wird.
4. Klicken Sie auf **Änderung anwenden**. Verbinden Sie sich dann mit den Angaben oben in diesem Teil.

Der eigene Ordner Ihrer Website ist nach Ihrer Domain benannt, zum Beispiel `/magaza.celikpanel.net`: Die Dateien, die der Webserver zeigt, liegen darin in `public_html`, die Dateien eines Programms in `app/bin`. SFTP öffnet ihn von selbst. FTP, und SFTP bei einer Website mit Befehlszeile, öffnen den obersten Ordner `/`, in dem der Ordner Ihrer Website aufgeführt ist (mit Befehlszeile wird als Startordner `/` angezeigt): Öffnen Sie ihn dort oder speichern Sie ihn in Ihrem Programm als voreingestellten Ordner auf dem Server. Der Kasten **Mit FileZilla verbinden** darunter zeigt dieselben Werte Schritt für Schritt. FTP ist immer verschlüsselt (FTP über TLS); unverschlüsseltes FTP wird nicht angeboten. SFTP verwendet denselben Benutzernamen und dasselbe Passwort.

CelikPanel speichert Ihr Passwort nicht und kann es nicht noch einmal anzeigen. Wenn Sie es vergessen, legen Sie an derselben Stelle ein neues fest.

:::note
Bei der ersten Verbindung über FTP fragt FileZilla möglicherweise, ob Sie dem Zertifikat des Servers vertrauen. Vertrauen Sie ihm nur, wenn der SHA-256-Fingerabdruck mit dem unter **FTP, SFTP und SSH** angezeigten übereinstimmt.
:::

## SSH-Schlüssel {#keys}

Ein Schlüssel ist sicherer als ein Passwort. Fügen Sie unter **SSH-Schlüssel** einen öffentlichen Schlüssel ein, den Inhalt Ihrer `.pub`-Datei, zum Beispiel:

```
ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAA… you@laptop
```

Fügen Sie nie den privaten Schlüssel ein, also die Datei ohne `.pub`. Manche Server nehmen für SFTP und SSH nur Schlüssel an; unter **FTP, SFTP und SSH** steht, wenn das der Fall ist, und FTP verwendet dann weiterhin das Passwort.

## Die Befehlszeile (SSH) {#ssh}

**Befehlszeile (SSH)** öffnet ein Terminal, das auf den Ordner Ihrer Website beschränkt ist und nur einfache Dateiwerkzeuge enthält. Schalten Sie sie nur ein, wenn Sie sie brauchen, auf dieselbe Weise wie den Dateizugriff: ankreuzen, dann **Änderung prüfen** und **Änderung anwenden**. Verbinden Sie sich mit demselben Benutzernamen und Ihrem Passwort oder Schlüssel:

```
ssh -p 22 user@magaza.celikpanel.net
```

Verwenden Sie Host, Port und Benutzernamen, die unter **FTP, SFTP und SSH** stehen; sie können von diesem Beispiel abweichen. Ist **Befehlszeile (SSH)** nicht im Tarif Ihres Abonnements enthalten, steht das auf der Seite. Der Dateizugriff ist davon nicht betroffen, und Ihr Anbieter kann sie hinzufügen.

## Wenn SSH noch nicht eingeschaltet werden kann {#ssh-tools}

Die Befehlszeile nimmt ihre Werkzeuge vom Server. Fehlen dort einige, steht unter **FTP, SFTP und SSH**, welche es sind, und die SSH-Option bleibt ausgeblendet, bis sie vorhanden sind. FTP und SFTP funktionieren in der Zwischenzeit weiter.

- **Kunden:** Der Serveradministrator muss die Werkzeuge installieren. Wenden Sie sich an Ihren Anbieter; die Option erscheint dort, sobald sie installiert sind.
- **Der Administrator** sieht die fehlenden Werkzeuge mit ihren offiziellen Paketnamen und einen Knopf **Werkzeuge installieren**. Die Option erscheint, sobald sie installiert sind.

Ein Konto, das die Befehlszeile bereits hatte, behält sie in der Zwischenzeit, ohne die fehlenden Werkzeuge.

## Häufige Meldungen {#messages}

| Auf der Seite steht | Was zu tun ist |
|---|---|
| Der Dateizugriff ist nicht im Tarif dieses Abonnements enthalten | Verwenden Sie den Dateimanager oder bitten Sie Ihren Anbieter, den Dateizugriff hinzuzufügen. |
| Dieses Abonnement ist nicht aktiv | Der Zugriff kann jetzt nur geschlossen werden. Ihr Anbieter verlängert das Abonnement. |
| Dieser Server nimmt nur SSH-Schlüssel an | Fügen Sie unter **SSH-Schlüssel** einen Schlüssel hinzu. FTP verwendet weiterhin Ihr Passwort. |
| FTP ist auf diesem Server nicht installiert | Verwenden Sie SFTP; es funktioniert mit demselben Benutzernamen und Passwort. |
| Diese Domain hat keine Website-Dateien | Geben Sie der Domain zuerst in ihrem Bereich **Website** eine Website. |

Jede andere Meldung lesen Sie so, wie [Einen Zustand lesen und Hilfe erhalten](guide:reading-states#problem) es erklärt: Sie sagt, wer handeln muss und was als Nächstes zu tun ist.
