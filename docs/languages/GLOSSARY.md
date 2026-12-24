# Glossary: one word for one thing

The words CelikPanel uses, in every language it speaks. Read this whole before
translating. `web/scripts/translations.mjs` reads the lists "Never translated" and
"Words not to use" from this file and refuses a translation that breaks them.
English and Turkish are the words that stand on the screens today. A new language
adds a column to the table and its rows to "Words not to use" before its first
portion is translated.

## How the panel speaks

- Plain and exact. The reader owns a website or a server and is not a specialist.
- Say what is true now, who must act, and what to press. Do not add advice, comfort
  or excuses that the English sentence does not have.
- No blame: "The address could not be read", never "You entered a wrong address".
- No exclamation marks, no "please", no jokes, no slang, no jargon where a plain word
  exists.
- Keep the certainty of the sentence. "could not be read", "is not known" and "failed"
  are three different things; so are "may" and "will".
- "Delete" destroys data. "Remove" takes a program or an entry away. "Turn off" stops
  something that can be turned on again. Never use one for the other.
- "Copy" is a copy: the source stays as it is. Never write "move" for it.
- Name a button or a page in a sentence exactly as it is written on that button or page.
- A text that ends in "…" keeps it: on a button it means a window opens first, in a
  state it means the work is still going on.
- `{name}` and anything in backquotes stay as they are; put them where the language
  wants them.

| Language | How it addresses the reader | Buttons |
|---|---|---|
| Türkçe | siz | command: Kaydet, Sil |
| Español | usted; neutral Spanish that reads well in Spain and in Latin America | infinitive: Guardar, Eliminar |
| Deutsch | Sie | infinitive: Speichern, Löschen |

## Never translated

Programs, protocols, record types and names of files stay exactly as written:

CelikPanel, CelikDBManager, Linux, Debian, Ubuntu, Arch Linux, systemd, nginx, Nginx,
Apache, PHP, PHP-FPM, Node.js, Python, Ruby, Composer, npm, Git, WordPress, WP-CLI,
PrestaShop, MariaDB, MySQL, PostgreSQL, SQLite, Redis, Valkey, Memcached, Postfix,
Exim, Dovecot, Roundcube, Rspamd, SpamAssassin, ClamAV, OpenDKIM, Fail2ban, nftables,
UFW, PowerDNS, BIND, vsftpd, ProFTPD, WireGuard, OpenVPN, Certbot, Netdata, Docker,
Podman, cron, cPanel, Stripe, DNS, DNSSEC, IP, IPv4, IPv6, TCP, UDP, HTTP, HTTPS, SSL,
TLS, HSTS, SSH, SFTP, FTP, FTPS, SMTP, IMAP, POP3, SPF, DKIM, DMARC, MX, CNAME, AAAA,
TXT, SOA, SRV, CAA, PTR, TTL, API, JSON, SQL, CSV, UTF-8, S3, `.htaccess`, `php.ini`,
root, sudo

"root" and "sudo" are the server's own words; the root of a site or a zone
("Document root", "@ for root") is not the account and is translated. Go, the
programming language, stays "Go" too; "Go to …" is the ordinary verb. "Let's Encrypt",
"Problems now" and other names with an ordinary word in them are translated or kept as
the table says.

## Terms

| English | Türkçe | Español | Deutsch | Note |
|---|---|---|---|---|
| server | sunucu | servidor | Server | The machine. A "web server" is the program: servidor web, Webserver. |
| panel | panel | panel | Panel | This program, not a part of a page. |
| service | servis | servicio | Dienst | A program that runs all the time. |
| component | bileşen | componente | Komponente | A program CelikPanel installs and manages. |
| agent | Agent | agente | Agent | CelikPanel's own program that does the work on the server. |
| operating system | işletim sistemi | sistema operativo | Betriebssystem | |
| package | paket | paquete | Paket | Of the operating system; not a price plan. |
| package repository | paket deposu | repositorio de paquetes | Paketquelle | |
| application | uygulama | aplicación | Anwendung | What a customer installs in a site, such as WordPress. |
| program | program | programa | Programm | |
| host name | ana bilgisayar adı | nombre del servidor | Hostname | |
| firewall | güvenlik duvarı | cortafuegos | Firewall | |
| port | port | puerto | Port | |
| address | adres | dirección | Adresse | |
| domain | alan adı | dominio | Domain | German: die Domain, never Domäne. |
| subdomain | alt alan adı | subdominio | Subdomain | |
| main domain | ana alan adı | dominio principal | Hauptdomain | |
| website | web sitesi | sitio web | Website | German: never Webseite, which is one page. |
| site | site | sitio | Website | Short for website; the same word in German. |
| page | sayfa | página | Seite | |
| web server | web sunucusu | servidor web | Webserver | |
| visitor | ziyaretçi | visitante | Besucher | |
| redirect | yönlendirme | redirección | Weiterleitung | Of a web address. |
| protected folder | korumalı klasör | carpeta protegida | geschützter Ordner | |
| certificate | sertifika | certificado | Zertifikat | |
| to renew (a certificate) | yenilemek | renovar | erneuern | Not "refresh". |
| private key | özel anahtar | clave privada | privater Schlüssel | |
| DNS record | DNS kaydı | registro DNS | DNS-Eintrag | |
| DNS zone | DNS bölgesi | zona DNS | DNS-Zone | |
| name server | ad sunucusu | servidor de nombres | Nameserver | |
| DNS server | DNS sunucusu | servidor DNS | DNS-Server | |
| backup DNS server | yedek DNS sunucusu | servidor DNS secundario | sekundärer DNS-Server | Nothing to do with backups of data. |
| registrar | alan adı firması | registrador | Registrar | Where the domain was bought. |
| to publish (records) | yayımlamak | publicar | veröffentlichen | |
| mail | posta | correo | Mail | The service. The messages: mensajes, Nachrichten. |
| email address | e-posta adresi | dirección de correo | E-Mail-Adresse | |
| mailbox | posta kutusu | buzón | Postfach | |
| message | ileti | mensaje | Nachricht | |
| mail server | posta sunucusu | servidor de correo | Mailserver | |
| webmail | web postası | correo web | Webmail | |
| forwarding | yönlendirme | reenvío | Weiterleitung | Of mail. |
| spam | spam | spam | Spam | |
| virus | virüs | virus | Virus | |
| sender | gönderen | remitente | Absender | |
| recipient | alıcı | destinatario | Empfänger | |
| sending limit | gönderim sınırı | límite de envío | Versandlimit | |
| mail queue | posta kuyruğu | cola de correo | Mail-Warteschlange | |
| recovery address | kurtarma adresi | dirección de recuperación | Wiederherstellungsadresse | |
| database | veritabanı | base de datos | Datenbank | |
| database user | veritabanı kullanıcısı | usuario de base de datos | Datenbankbenutzer | |
| database server | veritabanı sunucusu | servidor de bases de datos | Datenbankserver | |
| table | tablo | tabla | Tabelle | |
| query | sorgu | consulta | Abfrage | |
| cluster | küme | clúster | Cluster | A PostgreSQL cluster: one running set of databases. |
| file | dosya | archivo | Datei | Spanish: never fichero. |
| folder | klasör | carpeta | Ordner | Not "directory". |
| file manager | dosya yöneticisi | administrador de archivos | Dateimanager | |
| path | yol | ruta | Pfad | |
| permissions | izinler | permisos | Zugriffsrechte | Of files. |
| owner | sahip | propietario | Eigentümer | |
| to upload | yüklemek | subir | hochladen | |
| to download | indirmek | descargar | herunterladen | |
| disk | disk | disco | Speicherplatz | The space used, not the device. |
| memory | bellek | memoria | Arbeitsspeicher | |
| processor | işlemci | procesador | Prozessor | |
| traffic | trafik | tráfico | Datenverkehr | |
| usage | kullanım | uso | Nutzung | |
| process | işlem | proceso | Prozess | A running program on the server. |
| backup | yedek | copia de seguridad | Sicherung | Spanish: never respaldo. |
| to restore | geri yüklemek | restaurar | wiederherstellen | From a backup. |
| remote backup | uzak yedek | copia de seguridad remota | entfernte Sicherung | |
| destination | hedef | destino | Ziel | Where backups are sent. |
| schedule | zamanlama | programación | Zeitplan | |
| scheduled task | zamanlanmış görev | tarea programada | geplante Aufgabe | |
| job | iş | tarea | Auftrag | |
| copy | kopya | copia | Kopie | |
| archive | arşiv | archivo comprimido | Archiv | Spanish: "archivo" alone is a file. |
| import | içe aktarma | importación | Import | |
| account | hesap | cuenta | Konto | |
| user | kullanıcı | usuario | Benutzer | |
| user name | kullanıcı adı | nombre de usuario | Benutzername | |
| password | parola | contraseña | Passwort | German: never Kennwort. |
| administrator | yönetici | administrador | Administrator | |
| reseller | bayi | revendedor | Reseller | |
| customer | müşteri | cliente | Kunde | |
| team member | ekip üyesi | miembro del equipo | Teammitglied | |
| your provider | sağlayıcınız | su proveedor | Ihr Anbieter | Whoever sold the hosting. |
| hosting | barındırma | alojamiento | Hosting | Spanish: never hospedaje. |
| plan | plan | plan | Tarif | What an account buys. |
| subscription | abonelik | suscripción | Abonnement | |
| right | hak | permiso | Recht | What an account may do. |
| limit | sınır | límite | Limit | |
| unlimited | sınırsız | ilimitado | unbegrenzt | |
| invitation | davet | invitación | Einladung | |
| role | rol | rol | Rolle | |
| licence | lisans | licencia | Lizenz | |
| to sign in | giriş yapmak | iniciar sesión | sich anmelden | |
| to sign out | çıkış yapmak | cerrar sesión | sich abmelden | |
| session | oturum | sesión | Sitzung | |
| two-factor sign-in | iki faktörlü giriş | verificación en dos pasos | Zwei-Faktor-Anmeldung | |
| recovery code | kurtarma kodu | código de recuperación | Wiederherstellungscode | |
| API token | API jetonu | token de API | API-Token | |
| link | bağlantı | enlace | Link | |
| connection | bağlantı | conexión | Verbindung | |
| security | güvenlik | seguridad | Sicherheit | |
| malware | zararlı yazılım | software malicioso | Schadsoftware | |
| audit log | denetim günlüğü | registro de auditoría | Prüfprotokoll | Who did what in the panel. |
| log | günlük | registro | Protokoll | Of a program. |
| VPN | VPN | VPN | VPN | |
| device | cihaz | dispositivo | Gerät | |
| dashboard | panel | inicio | Übersicht | The first page after signing in. |
| settings | ayarlar | ajustes | Einstellungen | |
| configuration | yapılandırma | configuración | Konfiguration | Of a program on the server. |
| configuration file | yapılandırma dosyası | archivo de configuración | Konfigurationsdatei | |
| setup | kurulum | configuración inicial | Ersteinrichtung | The panel's first-run steps. |
| monitoring | izleme | supervisión | Überwachung | |
| alert | uyarı | alerta | Warnmeldung | Sent by monitoring. |
| warning | uyarı | advertencia | Warnung | On a page. |
| details | ayrıntılar | detalles | Details | |
| technical details | teknik ayrıntılar | detalles técnicos | Technische Details | |
| overview | genel bakış | resumen | Überblick | |
| status | durum | estado | Status | |
| version | sürüm | versión | Version | |
| update | güncelleme | actualización | Aktualisierung | |
| release | sürüm | versión | Version | Of CelikPanel itself. |
| next step | sonraki adım | siguiente paso | nächster Schritt | |
| reason | neden | motivo | Grund | |
| who acts | kim yapar | quién actúa | wer handelt | Heading over the one who must do the next step. |
| help | yardım | ayuda | Hilfe | |
| user guide | kullanım kılavuzu | guía de uso | Benutzerhandbuch | |
| Save | Kaydet | Guardar | Speichern | |
| Discard | Vazgeç | Descartar | Verwerfen | Drops unsaved changes. |
| Cancel | Vazgeç | Cancelar | Abbrechen | Closes a window without acting. |
| Close | Kapat | Cerrar | Schließen | |
| Continue | Devam et | Continuar | Fortfahren | |
| Back | Geri | Atrás | Zurück | |
| Next | İleri | Siguiente | Weiter | |
| Done | Tamam | Listo | Fertig | |
| Open | Aç | Abrir | Öffnen | |
| Add | Ekle | Añadir | Hinzufügen | |
| Create | Oluştur | Crear | Erstellen | |
| Edit | Düzenle | Editar | Bearbeiten | |
| Change | Değiştir | Cambiar | Ändern | |
| Delete | Sil | Eliminar | Löschen | Destroys data. |
| Remove | Kaldır | Quitar | Entfernen | Takes a program or an entry away. |
| Install | Kur | Instalar | Installieren | |
| Copy | Kopyala | Copiar | Kopieren | |
| Copied | Kopyalandı | Copiado | Kopiert | |
| Turn on | Aç | Activar | Einschalten | |
| Turn off | Kapat | Desactivar | Ausschalten | |
| Start | Başlat | Iniciar | Starten | |
| Stop | Durdur | Detener | Stoppen | |
| Restart | Yeniden başlat | Reiniciar | Neu starten | |
| Refresh | Yenile | Actualizar vista | Neu laden | Reads the list again; not an update. |
| Try again | Tekrar dene | Reintentar | Erneut versuchen | |
| Check again | Yeniden kontrol et | Comprobar de nuevo | Erneut prüfen | |
| Apply | Uygula | Aplicar | Anwenden | |
| Restore | Geri yükle | Restaurar | Wiederherstellen | |
| Renew | Yenile | Renovar | Erneuern | |
| Suspend | Askıya al | Suspender | Sperren | An account's services. |
| Resume | Yeniden aç | Reanudar | Entsperren | Ends a suspension. |
| Search | Ara | Buscar | Suchen | |
| Show | Göster | Mostrar | Anzeigen | |
| Hide | Gizle | Ocultar | Ausblenden | |
| On | Açık | Activado | Ein | |
| Off | Kapalı | Desactivado | Aus | |
| Running | Çalışıyor | En ejecución | Läuft | |
| Stopped | Durdu | Detenido | Gestoppt | |
| Installed | Kurulu | Instalado | Installiert | |
| Not installed | Kurulu değil | No instalado | Nicht installiert | |
| Active | Etkin | Activo | Aktiv | |
| Suspended | Askıda | Suspendido | Gesperrt | |
| Ready | Hazır | Listo | Bereit | |
| Waiting | Bekliyor | En espera | Wartet | |
| Failed | Başarısız | Falló | Fehlgeschlagen | |
| Expired | Süresi doldu | Caducado | Abgelaufen | |
| Unknown | Bilinmiyor | Desconocido | Unbekannt | |
| Not known | Bilinmiyor | No se sabe | Nicht bekannt | The answer has not arrived; not a failure. |
| Recommended | Önerilen | Recomendado | Empfohlen | |
| Optional | İsteğe bağlı | Opcional | Optional | |

## Words not to use

A translation that contains one of these is refused, also when the English sentence
has the same word.

| Language | Word | Write instead |
|---|---|---|
| es | fichero, ficheros | archivo |
| es | respaldo, respaldos | copia de seguridad |
| es | hospedaje | alojamiento |
| es | ordenador, computadora | equipo |
| es | salvar | guardar |
| es | chequear | comprobar |
| es | clicar, cliquear | hacer clic, pulsar |
| es | tú, tu, tus, ti | su, usted |
| es | por favor | (leave it out) |
| de | Kennwort, Kennwörter | Passwort |
| de | Domäne, Domänen | Domain |
| de | Webseite, Webseiten | Website |
| de | Email, Emails, eMail | E-Mail |
| de | Backup, Backups | Sicherung |
| de | Ordnerverzeichnis, Verzeichnis | Ordner |
| de | du, dein, deine, deinen, deiner, dir, dich | Sie, Ihr |
| de | bitte | (leave it out) |
