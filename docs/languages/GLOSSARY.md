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
| Français | vous; international French that reads well in France, Belgium, Switzerland and Canada | infinitive: Enregistrer, Supprimer |
| Português | você; Brazilian usage in neutral words a reader in Portugal also understands | infinitive: Salvar, Excluir |
| Русский | вы, in lower case | infinitive: Сохранить, Удалить |
| 简体中文 | 您; simplified characters and mainland terms | the plain verb: 保存, 删除 |

How a language is written:

- French: a space before `:` `;` `?` `%` and inside « », also in labels and buttons ("Nom :"). Type an
  ordinary space; `in` turns it into one that does not break the line. Quotation marks « … », the
  apostrophe ’. "Veuillez" is not written: "Saisissez l’adresse".
- Portuguese: quotation marks “…”. No clitic before the first word of a sentence. Where Brazil and Portugal differ, the
  Brazilian word of this table stands ("arquivo", "usuário", "senha").
- Russian: quotation marks «…», the dash — with spaces; ё is not written. Leave "you" out where the sentence stands
  without it. A count brings its forms, `{n} {n|one=файл|few=файла|many=файлов}`; "Файлов: {n}" with
  `ok` is right in a label. An inserted name is not declined: put its kind before it ("домен {domain}", "служба {name}").
- Chinese: full-width punctuation in sentences (，。：；？（）“”、); half-width inside code, addresses, numbers and
  `{name}`. A space between Chinese and a Latin word or a `{name}` that holds Latin text (a domain, a file, a
  program, an address): "安装 Nginx", "删除 {domain}？". No space beside a `{name}` that holds Chinese or a
  number with its measure word: "{count}个文件", "30天". No space before or after full-width punctuation. 请 may open an
  instruction in a sentence, never on a button.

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

| English | Türkçe | Español | Deutsch | Français | Português | Русский | 简体中文 | Note |
|---|---|---|---|---|---|---|---|---|
| server | sunucu | servidor | Server | serveur | servidor | сервер | 服务器 | The machine. A "web server" is the program: servidor web, Webserver. |
| panel | panel | panel | Panel | panneau | painel | панель | 面板 | This program, not a part of a page. |
| service | servis | servicio | Dienst | service | serviço | служба | 服务 | A program that runs all the time. |
| component | bileşen | componente | Komponente | composant | componente | компонент | 组件 | A program CelikPanel installs and manages. |
| agent | Agent | agente | Agent | agent | agente | агент | Agent | CelikPanel's own program that does the work on the server. Chinese: never 代理, which is a proxy or a reseller. |
| operating system | işletim sistemi | sistema operativo | Betriebssystem | système d’exploitation | sistema operacional | операционная система | 操作系统 | |
| package | paket | paquete | Paket | paquet | pacote | пакет | 软件包 | Of the operating system; not a price plan. |
| package repository | paket deposu | repositorio de paquetes | Paketquelle | dépôt de paquets | repositório de pacotes | репозиторий пакетов | 软件源 | |
| application | uygulama | aplicación | Anwendung | application | aplicação | приложение | 应用 | What a customer installs in a site, such as WordPress. |
| program | program | programa | Programm | programme | programa | программа | 程序 | |
| host name | ana bilgisayar adı | nombre del servidor | Hostname | nom d’hôte | nome do host | имя хоста | 主机名 | |
| firewall | güvenlik duvarı | cortafuegos | Firewall | pare-feu | firewall | брандмауэр | 防火墙 | |
| port | port | puerto | Port | port | porta | порт | 端口 | |
| address | adres | dirección | Adresse | adresse | endereço | адрес | 地址 | |
| domain | alan adı | dominio | Domain | domaine | domínio | домен | 域名 | German: die Domain, never Domäne. |
| subdomain | alt alan adı | subdominio | Subdomain | sous-domaine | subdomínio | поддомен | 子域名 | |
| main domain | ana alan adı | dominio principal | Hauptdomain | domaine principal | domínio principal | основной домен | 主域名 | |
| website | web sitesi | sitio web | Website | site web | site | сайт | 网站 | German: never Webseite, which is one page. |
| site | site | sitio | Website | site | site | сайт | 网站 | Short for website; the same word in German. Chinese: always 网站, never 站点. |
| page | sayfa | página | Seite | page | página | страница | 页面 | |
| web server | web sunucusu | servidor web | Webserver | serveur web | servidor web | веб-сервер | Web 服务器 | |
| visitor | ziyaretçi | visitante | Besucher | visiteur | visitante | посетитель | 访客 | |
| redirect | yönlendirme | redirección | Weiterleitung | redirection | redirecionamento | перенаправление | 重定向 | Of a web address. |
| protected folder | korumalı klasör | carpeta protegida | geschützter Ordner | dossier protégé | pasta protegida | защищенная папка | 受保护的文件夹 | |
| certificate | sertifika | certificado | Zertifikat | certificat | certificado | сертификат | 证书 | |
| to renew (a certificate) | yenilemek | renovar | erneuern | renouveler | renovar | продлевать | 续期 | Not "refresh". |
| private key | özel anahtar | clave privada | privater Schlüssel | clé privée | chave privada | закрытый ключ | 私钥 | |
| DNS record | DNS kaydı | registro DNS | DNS-Eintrag | enregistrement DNS | registro DNS | запись DNS | DNS 记录 | |
| DNS zone | DNS bölgesi | zona DNS | DNS-Zone | zone DNS | zona DNS | зона DNS | DNS 区域 | |
| name server | ad sunucusu | servidor de nombres | Nameserver | serveur de noms | servidor de nomes | сервер имен | 域名服务器 | |
| DNS server | DNS sunucusu | servidor DNS | DNS-Server | serveur DNS | servidor DNS | DNS-сервер | DNS 服务器 | |
| backup DNS server | yedek DNS sunucusu | servidor DNS secundario | sekundärer DNS-Server | serveur DNS secondaire | servidor DNS secundário | вторичный DNS-сервер | 辅助 DNS 服务器 | Nothing to do with backups of data. |
| registrar | alan adı firması | registrador | Registrar | bureau d’enregistrement | registrador | регистратор | 域名注册商 | Where the domain was bought. |
| to publish (records) | yayımlamak | publicar | veröffentlichen | publier | publicar | публиковать | 发布 | |
| mail | posta | correo | Mail | messagerie | e-mail | почта | 邮件 | The service. The messages: mensajes, Nachrichten. French: messagerie is the service, e-mails the messages. Chinese: 邮件 for both. |
| email address | e-posta adresi | dirección de correo | E-Mail-Adresse | adresse e-mail | endereço de e-mail | адрес электронной почты | 邮箱地址 | |
| mailbox | posta kutusu | buzón | Postfach | boîte mail | caixa de correio | почтовый ящик | 邮箱 | |
| message | ileti | mensaje | Nachricht | message | mensagem | письмо | 邮件 | |
| mail server | posta sunucusu | servidor de correo | Mailserver | serveur de messagerie | servidor de e-mail | почтовый сервер | 邮件服务器 | |
| webmail | web postası | correo web | Webmail | webmail | webmail | веб-почта | 网页邮箱 | |
| forwarding | yönlendirme | reenvío | Weiterleitung | transfert | encaminhamento | пересылка | 转发 | Of mail. |
| spam | spam | spam | Spam | spam | spam | спам | 垃圾邮件 | |
| virus | virüs | virus | Virus | virus | vírus | вирус | 病毒 | |
| sender | gönderen | remitente | Absender | expéditeur | remetente | отправитель | 发件人 | |
| recipient | alıcı | destinatario | Empfänger | destinataire | destinatário | получатель | 收件人 | |
| sending limit | gönderim sınırı | límite de envío | Versandlimit | limite d’envoi | limite de envio | лимит отправки | 发信限制 | |
| mail queue | posta kuyruğu | cola de correo | Mail-Warteschlange | file d’attente des e-mails | fila de e-mails | очередь почты | 邮件队列 | |
| recovery address | kurtarma adresi | dirección de recuperación | Wiederherstellungsadresse | adresse de récupération | endereço de recuperação | адрес для восстановления | 找回邮箱 | |
| database | veritabanı | base de datos | Datenbank | base de données | banco de dados | база данных | 数据库 | |
| database user | veritabanı kullanıcısı | usuario de base de datos | Datenbankbenutzer | utilisateur de base de données | usuário do banco de dados | пользователь базы данных | 数据库用户 | |
| database server | veritabanı sunucusu | servidor de bases de datos | Datenbankserver | serveur de bases de données | servidor de banco de dados | сервер баз данных | 数据库服务器 | |
| table | tablo | tabla | Tabelle | table | tabela | таблица | 数据表 | |
| query | sorgu | consulta | Abfrage | requête | consulta | запрос | 查询 | |
| cluster | küme | clúster | Cluster | cluster | cluster | кластер | 集群 | A PostgreSQL cluster: one running set of databases. |
| file | dosya | archivo | Datei | fichier | arquivo | файл | 文件 | Spanish: never fichero. |
| folder | klasör | carpeta | Ordner | dossier | pasta | папка | 文件夹 | Not "directory". |
| file manager | dosya yöneticisi | administrador de archivos | Dateimanager | gestionnaire de fichiers | gerenciador de arquivos | файловый менеджер | 文件管理器 | |
| path | yol | ruta | Pfad | chemin | caminho | путь | 路径 | |
| permissions | izinler | permisos | Zugriffsrechte | permissions | permissões | права доступа | 文件权限 | Of files. Chinese: 权限 alone is what an account may do. |
| owner | sahip | propietario | Eigentümer | propriétaire | proprietário | владелец | 所有者 | |
| to upload | yüklemek | subir | hochladen | téléverser | enviar | загрузить на сервер | 上传 | French: téléverser and télécharger are two directions; never mix them. |
| to download | indirmek | descargar | herunterladen | télécharger | baixar | скачать | 下载 | |
| disk | disk | disco | Speicherplatz | espace disque | espaço em disco | диск | 磁盘空间 | The space used, not the device. Russian: диск, or место на диске where the space is meant. |
| memory | bellek | memoria | Arbeitsspeicher | mémoire | memória | память | 内存 | |
| processor | işlemci | procesador | Prozessor | processeur | processador | процессор | 处理器 | |
| traffic | trafik | tráfico | Datenverkehr | trafic | tráfego | трафик | 流量 | |
| usage | kullanım | uso | Nutzung | utilisation | uso | использование | 用量 | |
| process | işlem | proceso | Prozess | processus | processo | процесс | 进程 | A running program on the server. |
| backup | yedek | copia de seguridad | Sicherung | sauvegarde | backup | резервная копия | 备份 | Spanish: never respaldo. |
| to restore | geri yüklemek | restaurar | wiederherstellen | restaurer | restaurar | восстановить | 还原 | From a backup. Chinese: 还原 from a backup; 恢复 is recovery. |
| remote backup | uzak yedek | copia de seguridad remota | entfernte Sicherung | sauvegarde distante | backup remoto | удаленная резервная копия | 远程备份 | |
| destination | hedef | destino | Ziel | destination | destino | место хранения | 备份目标 | Where backups are sent. |
| schedule | zamanlama | programación | Zeitplan | planification | agendamento | расписание | 计划 | |
| scheduled task | zamanlanmış görev | tarea programada | geplante Aufgabe | tâche planifiée | tarefa agendada | задача по расписанию | 计划任务 | |
| job | iş | tarea | Auftrag | tâche | tarefa | задание | 任务 | French and Portuguese use one word for both; keep “planifiée”, “agendada” for the scheduled one. |
| copy | kopya | copia | Kopie | copie | cópia | копия | 副本 | |
| archive | arşiv | archivo comprimido | Archiv | archive | arquivo compactado | архив | 压缩包 | Spanish: "archivo" alone is a file. |
| import | içe aktarma | importación | Import | importation | importação | импорт | 导入 | |
| account | hesap | cuenta | Konto | compte | conta | учетная запись | 账户 | |
| user | kullanıcı | usuario | Benutzer | utilisateur | usuário | пользователь | 用户 | |
| user name | kullanıcı adı | nombre de usuario | Benutzername | nom d’utilisateur | nome de usuário | имя пользователя | 用户名 | |
| password | parola | contraseña | Passwort | mot de passe | senha | пароль | 密码 | German: never Kennwort. |
| administrator | yönetici | administrador | Administrator | administrateur | administrador | администратор | 管理员 | |
| reseller | bayi | revendedor | Reseller | revendeur | revendedor | реселлер | 代理商 | |
| customer | müşteri | cliente | Kunde | client | cliente | клиент | 客户 | |
| team member | ekip üyesi | miembro del equipo | Teammitglied | membre de l’équipe | membro da equipe | участник команды | 团队成员 | |
| your provider | sağlayıcınız | su proveedor | Ihr Anbieter | votre hébergeur | seu provedor | ваш провайдер | 您的服务商 | Whoever sold the hosting. |
| hosting | barındırma | alojamiento | Hosting | hébergement | hospedagem | хостинг | 托管 | Spanish: never hospedaje. |
| plan | plan | plan | Tarif | forfait | plano | тариф | 套餐 | What an account buys. |
| subscription | abonelik | suscripción | Abonnement | abonnement | assinatura | подписка | 订阅 | |
| right | hak | permiso | Recht | droit | permissão | право | 权限 | What an account may do. |
| limit | sınır | límite | Limit | limite | limite | ограничение | 限制 | |
| unlimited | sınırsız | ilimitado | unbegrenzt | illimité | ilimitado | без ограничений | 无限制 | |
| invitation | davet | invitación | Einladung | invitation | convite | приглашение | 邀请 | |
| role | rol | rol | Rolle | rôle | função | роль | 角色 | |
| licence | lisans | licencia | Lizenz | licence | licença | лицензия | 许可证 | |
| to sign in | giriş yapmak | iniciar sesión | sich anmelden | se connecter | entrar | войти | 登录 | |
| to sign out | çıkış yapmak | cerrar sesión | sich abmelden | se déconnecter | sair | выйти | 退出登录 | |
| session | oturum | sesión | Sitzung | session | sessão | сеанс | 会话 | |
| two-factor sign-in | iki faktörlü giriş | verificación en dos pasos | Zwei-Faktor-Anmeldung | connexion à deux facteurs | verificação em duas etapas | двухфакторный вход | 两步验证 | |
| recovery code | kurtarma kodu | código de recuperación | Wiederherstellungscode | code de récupération | código de recuperação | код восстановления | 恢复代码 | |
| API token | API jetonu | token de API | API-Token | jeton d’API | token de API | токен API | API 令牌 | |
| link | bağlantı | enlace | Link | lien | link | ссылка | 链接 | |
| connection | bağlantı | conexión | Verbindung | connexion | conexão | соединение | 连接 | |
| security | güvenlik | seguridad | Sicherheit | sécurité | segurança | безопасность | 安全 | |
| malware | zararlı yazılım | software malicioso | Schadsoftware | logiciel malveillant | malware | вредоносное ПО | 恶意软件 | |
| audit log | denetim günlüğü | registro de auditoría | Prüfprotokoll | journal d’audit | log de auditoria | журнал аудита | 审计日志 | Who did what in the panel. |
| log | günlük | registro | Protokoll | journal | log | журнал | 日志 | Of a program. |
| VPN | VPN | VPN | VPN | VPN | VPN | VPN | VPN | |
| device | cihaz | dispositivo | Gerät | appareil | dispositivo | устройство | 设备 | |
| dashboard | panel | inicio | Übersicht | tableau de bord | início | главная | 首页 | The first page after signing in. |
| settings | ayarlar | ajustes | Einstellungen | paramètres | configurações | настройки | 设置 | |
| configuration | yapılandırma | configuración | Konfiguration | configuration | configuração | конфигурация | 配置 | Of a program on the server. |
| configuration file | yapılandırma dosyası | archivo de configuración | Konfigurationsdatei | fichier de configuration | arquivo de configuração | файл конфигурации | 配置文件 | |
| setup | kurulum | configuración inicial | Ersteinrichtung | configuration initiale | configuração inicial | начальная настройка | 初始设置 | The panel's first-run steps. |
| monitoring | izleme | supervisión | Überwachung | surveillance | monitoramento | мониторинг | 监控 | |
| alert | uyarı | alerta | Warnmeldung | alerte | alerta | оповещение | 告警 | Sent by monitoring. |
| warning | uyarı | advertencia | Warnung | avertissement | aviso | предупреждение | 警告 | On a page. |
| details | ayrıntılar | detalles | Details | détails | detalhes | подробности | 详情 | |
| technical details | teknik ayrıntılar | detalles técnicos | Technische Details | détails techniques | detalhes técnicos | технические подробности | 技术详情 | |
| overview | genel bakış | resumen | Überblick | vue d’ensemble | visão geral | обзор | 概览 | |
| status | durum | estado | Status | état | status | состояние | 状态 | |
| version | sürüm | versión | Version | version | versão | версия | 版本 | |
| update | güncelleme | actualización | Aktualisierung | mise à jour | atualização | обновление | 更新 | |
| release | sürüm | versión | Version | version | versão | версия | 版本 | Of CelikPanel itself. |
| next step | sonraki adım | siguiente paso | nächster Schritt | étape suivante | próximo passo | следующий шаг | 下一步 | |
| reason | neden | motivo | Grund | motif | motivo | причина | 原因 | |
| who acts | kim yapar | quién actúa | wer handelt | qui doit agir | quem deve agir | кто действует | 由谁处理 | Heading over the one who must do the next step. |
| help | yardım | ayuda | Hilfe | aide | ajuda | справка | 帮助 | |
| user guide | kullanım kılavuzu | guía de uso | Benutzerhandbuch | guide d’utilisation | guia do usuário | руководство пользователя | 使用指南 | |
| Save | Kaydet | Guardar | Speichern | Enregistrer | Salvar | Сохранить | 保存 | |
| Discard | Vazgeç | Descartar | Verwerfen | Abandonner | Descartar | Сбросить | 放弃更改 | Drops unsaved changes. |
| Cancel | Vazgeç | Cancelar | Abbrechen | Annuler | Cancelar | Отмена | 取消 | Closes a window without acting. |
| Close | Kapat | Cerrar | Schließen | Fermer | Fechar | Закрыть | 关闭 | |
| Continue | Devam et | Continuar | Fortfahren | Continuer | Continuar | Продолжить | 继续 | |
| Back | Geri | Atrás | Zurück | Retour | Voltar | Назад | 返回 | |
| Next | İleri | Siguiente | Weiter | Suivant | Avançar | Далее | 下一步 | |
| Done | Tamam | Listo | Fertig | Terminé | Concluído | Готово | 完成 | |
| Open | Aç | Abrir | Öffnen | Ouvrir | Abrir | Открыть | 打开 | |
| Add | Ekle | Añadir | Hinzufügen | Ajouter | Adicionar | Добавить | 添加 | |
| Create | Oluştur | Crear | Erstellen | Créer | Criar | Создать | 创建 | |
| Edit | Düzenle | Editar | Bearbeiten | Modifier | Editar | Редактировать | 编辑 | |
| Change | Değiştir | Cambiar | Ändern | Changer | Alterar | Изменить | 更改 | |
| Delete | Sil | Eliminar | Löschen | Supprimer | Excluir | Удалить | 删除 | Destroys data. |
| Remove | Kaldır | Quitar | Entfernen | Retirer | Remover | Убрать | 移除 | Takes a program or an entry away. Russian: a program is удалить in a sentence that also says what stays. |
| Install | Kur | Instalar | Installieren | Installer | Instalar | Установить | 安装 | |
| Copy | Kopyala | Copiar | Kopieren | Copier | Copiar | Копировать | 复制 | |
| Copied | Kopyalandı | Copiado | Kopiert | Copié | Copiado | Скопировано | 已复制 | |
| Turn on | Aç | Activar | Einschalten | Activer | Ativar | Включить | 启用 | |
| Turn off | Kapat | Desactivar | Ausschalten | Désactiver | Desativar | Выключить | 停用 | |
| Start | Başlat | Iniciar | Starten | Démarrer | Iniciar | Запустить | 启动 | |
| Stop | Durdur | Detener | Stoppen | Arrêter | Parar | Остановить | 停止 | |
| Restart | Yeniden başlat | Reiniciar | Neu starten | Redémarrer | Reiniciar | Перезапустить | 重启 | Russian: the whole server: перезагрузить. |
| Refresh | Yenile | Actualizar vista | Neu laden | Actualiser | Recarregar | Обновить список | 刷新 | Reads the list again; not an update. |
| Try again | Tekrar dene | Reintentar | Erneut versuchen | Réessayer | Tentar novamente | Повторить | 重试 | |
| Check again | Yeniden kontrol et | Comprobar de nuevo | Erneut prüfen | Vérifier à nouveau | Verificar novamente | Проверить снова | 重新检查 | |
| Apply | Uygula | Aplicar | Anwenden | Appliquer | Aplicar | Применить | 应用 | |
| Restore | Geri yükle | Restaurar | Wiederherstellen | Restaurer | Restaurar | Восстановить | 还原 | |
| Renew | Yenile | Renovar | Erneuern | Renouveler | Renovar | Продлить | 续期 | |
| Suspend | Askıya al | Suspender | Sperren | Suspendre | Suspender | Приостановить | 暂停 | An account's services. |
| Resume | Yeniden aç | Reanudar | Entsperren | Réactiver | Reativar | Возобновить | 恢复 | Ends a suspension. French, Portuguese: a paused task is resumed with Reprendre, Retomar. |
| Search | Ara | Buscar | Suchen | Rechercher | Buscar | Найти | 搜索 | |
| Show | Göster | Mostrar | Anzeigen | Afficher | Mostrar | Показать | 显示 | |
| Hide | Gizle | Ocultar | Ausblenden | Masquer | Ocultar | Скрыть | 隐藏 | |
| On | Açık | Activado | Ein | Activé | Ativado | Включено | 已启用 | |
| Off | Kapalı | Desactivado | Aus | Désactivé | Desativado | Выключено | 已停用 | |
| Running | Çalışıyor | En ejecución | Läuft | En cours d’exécution | Em execução | Работает | 运行中 | |
| Stopped | Durdu | Detenido | Gestoppt | Arrêté | Parado | Остановлено | 已停止 | |
| Installed | Kurulu | Instalado | Installiert | Installé | Instalado | Установлено | 已安装 | |
| Not installed | Kurulu değil | No instalado | Nicht installiert | Non installé | Não instalado | Не установлено | 未安装 | |
| Active | Etkin | Activo | Aktiv | Actif | Ativo | Активно | 有效 | States in the lists stand alone: French and Portuguese masculine, Russian the neuter form. |
| Suspended | Askıda | Suspendido | Gesperrt | Suspendu | Suspenso | Приостановлено | 已暂停 | |
| Ready | Hazır | Listo | Bereit | Prêt | Pronto | Готово к работе | 就绪 | |
| Waiting | Bekliyor | En espera | Wartet | En attente | Aguardando | Ожидание | 等待中 | |
| Failed | Başarısız | Falló | Fehlgeschlagen | Échec | Falhou | Не удалось | 失败 | |
| Expired | Süresi doldu | Caducado | Abgelaufen | Expiré | Expirado | Срок истек | 已过期 | |
| Unknown | Bilinmiyor | Desconocido | Unbekannt | Inconnu | Desconhecido | Неизвестно | 未知 | |
| Not known | Bilinmiyor | No se sabe | Nicht bekannt | Non déterminé | Não se sabe | Нет данных | 尚不清楚 | The answer has not arrived; not a failure. |
| Recommended | Önerilen | Recomendado | Empfohlen | Recommandé | Recomendado | Рекомендуется | 推荐 | |
| Optional | İsteğe bağlı | Opcional | Optional | Facultatif | Opcional | Необязательно | 可选 | |

## Words not to use

A translation that contains one of these is refused, also when the English sentence
has the same word. A Chinese word is found wherever it stands in the sentence.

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
| fr | courriel, courriels, email, emails, mél | e-mail |
| fr | répertoire, répertoires | dossier |
| fr | backup, backups, back-up | sauvegarde |
| fr | firewall, parefeu | pare-feu |
| fr | supporté, supportée, supportés, supportées | pris en charge |
| fr | uploader | téléverser |
| fr | tu, ton, ta, tes, toi | vous, votre |
| fr | veuillez, s’il vous plaît, s'il vous plaît, svp | (leave it out) |
| pt | ficheiro, ficheiros | arquivo |
| pt | utilizador, utilizadores | usuário |
| pt | palavra-passe, palavras-passe | senha |
| pt | ecrã, ecrãs | tela |
| pt | diretório, diretórios | pasta |
| pt | alojamento | hospedagem |
| pt | email, emails | e-mail |
| pt | cópia de segurança, cópias de segurança | backup |
| pt | deletar, deletado, deletada, deletados, deletadas | excluir |
| pt | checar, checado, checada | verificar |
| pt | tu, teu, tua, teus, tuas, ti | você, seu |
| pt | por favor | (leave it out) |
| ru | директория, директории, директорию, директорией, директорий | папка |
| ru | аккаунт, аккаунта, аккаунту, аккаунтом, аккаунте, аккаунты, аккаунтов | учетная запись |
| ru | логин, логина, логином, логины | имя пользователя |
| ru | бэкап, бэкапа, бэкапы, бэкапов, бекап, бекапа, бекапы | резервная копия |
| ru | файрвол, файрвола, фаервол, фаервола, файервол | брандмауэр |
| ru | имейл, емейл, e-mail, email | электронная почта |
| ru | веб-сайт, веб-сайта, веб-сайты, вебсайт | сайт |
| ru | кликнуть, кликните, кликнув | нажать |
| ru | инсталляция, инсталлировать | установка, установить |
| ru | ты, твой, твоя, твое, твои | вы, ваш |
| ru | пожалуйста | (leave it out) |
| zh | 你 | 您 |
| zh | 网域 | 域名 |
| zh | 帐号, 帐户, 账号 | 账户 |
| zh | 登陆, 登入 | 登录 |
| zh | 登出 | 退出登录 |
| zh | 口令 | 密码 |
| zh | 信箱 | 邮箱 |
| zh | 使用者 | 用户 |
| zh | 缺省 | 默认 |
| zh | 伺服器, 資料庫, 檔案, 軟體, 软体, 网路 | 服务器, 数据库, 文件, 软件, 网络 |
