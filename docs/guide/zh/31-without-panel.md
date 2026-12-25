---
id: without-panel
title: 不使用 CelikPanel 管理服务器
roles: [admin]
topics: []
keywords: [独立, 原生, systemd, nginx, postfix, bind, powerdns, clamav, 病毒, clamd, cron, certbot, 许可证, 外部, 邮件备份, doveadm import, restic, 解锁]
---

CelikPanel 为您操作服务器；它并不拥有您的服务。它们是操作系统的普通服务，使用其通常的配置文件，您可以用标准工具维护它们。

## 哪些内容会继续运行 {#keeps-running}

当面板已停止、无法访问或正在等待许可证时，以下内容会继续工作：

- 网站（nginx、PHP-FPM）和 Node.js 应用；
- 邮件（Postfix、Dovecot）和网页邮箱；
- DNS（BIND 或 PowerDNS），包括复制到辅助 DNS 服务器；
- 数据库（MariaDB、PostgreSQL）；
- 计划任务，它们是每个网站的系统用户的普通 crontab；
- 网站证书的续期，由系统自带的 certbot 定时器完成。

## 哪些内容仍需要面板 {#needs-panel}

- 续期面板和邮件服务器自己的证书，以及由旧版本签发的网站证书（直到它们重新签发）；
- 系统启动时恢复防火墙规则；
- 按计划备份网站、创建邮件的每夜副本，以及将两者发送到远程位置。

目前尚不支持从服务器中移除 CelikPanel。请勿手动删除其文件。

## 您自行所做的更改 {#own-changes}

CelikPanel 会发现您自己的编辑，不会悄悄覆盖它们：

- 网站的配置文件会在其**配置文件**页面上显示**在 CelikPanel 之外被编辑**：请选择**采用 CelikPanel 的**、**保留我的**或**手动合并**。
- 如果组件的文件在页面读取之后被更改，则不会覆盖保存；请重新加载它，然后再决定。
- 在服务器上更改的 DNS 会保留（请参阅 [DNS 与关联服务器](guide:dns-servers#outside)）。
- 邮件服务器的搜索设置 `/etc/dovecot/conf.d/95-celikpanel-search.conf` 在您编辑之后会保留；**搜索邮件内容**会说明这一点，且不更改任何内容。如需让面板重新写入该文件，请将其移到别处。

没有面板时，邮件的病毒扫描也会继续：服务 `celikpanel-virus-scan@smtp` 和 `celikpanel-virus-scan@local` 会就每封邮件向 ClamAV 查询。要长期停用它，请运行下面的命令；邮件仍会投递，但不经扫描。面板会使其保持停用，即使面板重新启动或更新也是如此，并在邮件服务器的页面上说明这一点；那里的**连接**会重新启用它。

```
sudo systemctl disable --now celikpanel-virus-scan@smtp celikpanel-virus-scan@local
```

扫描邮件期间，只有 root 和 `clamav` 组可以访问 ClamAV。网站的程序通过自己的页面获得访问途径：勾选**此程序可以让上传的文件接受病毒检查**（请参阅[检查上传的文件是否带有病毒](guide:domains-websites#program-scan)）。请勿将网站的账户添加到 `clamav` 组：该组的任何成员都可以停止扫描程序，或让它读取其他文件。

该途径是一个独立的服务 `celikpanel-virus-door`，没有面板也能工作。它只允许对发送的文件进行检查，并且只对 `/etc/celikpanel-virus-door/list/accounts` 中列出的账户开放，每行一个名称；对该文件的更改会立即生效。只有 root 可以读取该列表，其他所有账户都会被系统本身拒绝。在面板之外运行的程序也可以使用同样的途径：在单独的一行中添加其账户名称，并让程序通过 `/run/celikpanel-virus-door/scan.sock` 查询。面板只会更改以其名称结尾的行，并在最后一个名称移除后移除该服务。要查看其状态、长期停用它以及重新启用它：

```
sudo systemctl status celikpanel-virus-door.path celikpanel-virus-door.service
sudo systemctl disable --now celikpanel-virus-door.path celikpanel-virus-door.service
sudo systemctl enable --now celikpanel-virus-door.path
```

如果您停用了它，面板会使其保持停用，并在程序的页面上说明这一点。

邮件内容搜索使用邮件服务器自己的索引，没有面板也能工作。在它启用期间，要手动为邮箱建立索引或删除其索引：

```
sudo doveadm index -u info@example.com '*'
sudo doveadm -o mail_plugins/fts=yes -o mail_plugins/fts_flatcurve=yes fts flatcurve remove -u info@example.com '*'
```

要手动停用它，请将两个插件都设为 `no`，可以在面板的文件 `/etc/dovecot/conf.d/95-celikpanel-search.conf` 中设置（面板随后会保留您编辑的文件并说明这一点），也可以在 `/etc/dovecot/local.conf` 中设置，然后检查设置并重新加载：

```
mail_plugins {
  fts = no
  fts_flatcurve = no
}
```

```
sudo doveconf -n > /dev/null && sudo systemctl reload dovecot
```

在移除索引软件包（`dovecot-flatcurve`）之前，请将面板的 `95-celikpanel-search.conf` 和软件包自带的 `/etc/dovecot/conf.d/90-fts-flatcurve.conf` 都移到别处，后者会自动启用索引。即使彻底清除软件包，90 文件也会留在磁盘上，因为它登记在另一个邮件服务器软件包（dovecot-ldap）名下；如果它留在原处，邮件服务器会引用一个已不存在的模块而无法启动。然后检查并重新加载：

```
sudo mv /etc/dovecot/conf.d/95-celikpanel-search.conf /etc/dovecot/conf.d/90-fts-flatcurve.conf /root/
sudo apt-get remove dovecot-flatcurve
sudo doveconf -n > /dev/null && sudo systemctl reload dovecot
```

面板本身以两个服务的形式运行；重启它们不会停止所托管的服务：

```
sudo systemctl status celikpanel-panel celikpanel-agent
```

## 邮件的每夜副本 {#mail-copies}

这些副本是邮件旁边的普通文件夹，没有面板也可以读取：`/var/mail/vhosts/.celikpanel-mail-nights/d<domain>/m<mailbox>/<copy>/`。在每份副本中，`mail` 是邮件服务器所保存形式的邮箱，`account.json` 注明其地址和设置，`night.json` 注明创建时间，`webmail` 包含网页邮箱的联系人和设置。只有 root 可以打开它们。要查找某个邮箱的副本：

```
sudo -i
cd /var/mail/vhosts
sudo grep -rl --include=account.json '"info@example.com"' .celikpanel-mail-nights
```

副本名称中的数字越大，副本越新。要将其中的邮件放回邮箱中 **Restored** 下的文件夹，请使用另外复制的一份副本进行操作，因为邮件服务器会向其读取的内容中写入数据；这需要与邮件所占空间相同的可用空间：

```
sudo cp -a .celikpanel-mail-nights/d12/m34/000021-20261222T023011Z-night/mail back
sudo chown -R vmail:vmail back
sudo doveadm import -u info@example.com maildir:/var/mail/vhosts/back Restored all
sudo rm -r back
```

`all` 会找回所有邮件；改用 `mailbox Sent` 则只找回一个文件夹。没有面板时，不会创建新副本，也不会删除任何副本。只有在面板中找回邮件的操作被中断时，副本旁边才会留下 `.celikpanel-mail-back` 文件夹；它包含邮件的第二个名称，可以删除。

如果面板的数据被恢复到较早的状态，新邮箱可能会获得另一个邮箱曾用过的编号。此时面板不会为它创建任何副本，并会指明另一个邮箱的副本所在的文件夹。请将该文件夹移到其他位置，新邮箱的副本随后会自动开始：

```
sudo mv /var/mail/vhosts/.celikpanel-mail-nights/d12/m34 /var/mail/vhosts/.celikpanel-mail-nights/kept-m34
```

## 邮件的远程副本 {#mail-remote-copies}

[远程位置](guide:mail-backups#mail-remote)中的副本是 `restic` 程序的普通存储库，每个邮箱一个。在任何电脑上，只要有 `restic` 0.14 或更高版本（`sudo apt install restic`）、该位置的访问权限和该位置的密码短语，就可以打开它们。不需要此服务器。

邮箱的存储库是您为该位置指定的文件夹下的 `SERVER/mail-NUMBER/DOMAIN-dNUMBER/box-NAME-mNUMBER` 文件夹。请通过服务商的网页或使用 `sftp` 查找它；以 `-2` 结尾的名称是同一邮箱的第二个存储库。对于 SFTP 服务器：

```
P='sftp:backup@storage.example.com:/backups/panel.example.com/mail-0a1b2c3d/example.com-d12/box-info-m34'
```

如果服务器使用其他端口，请改写为 `sftp://backup@storage.example.com:2222//backups/…`，文件夹前面有两个斜杠。对于 S3 兼容存储，请使用该位置的地址、存储桶和文件夹：

```
read -r -p 'Access key ID: ' AWS_ACCESS_KEY_ID
read -r -s -p 'Secret: ' AWS_SECRET_ACCESS_KEY
export AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY
P='s3:https://s3.example.com/BUCKET/panel.example.com/mail-0a1b2c3d/example.com-d12/box-info-m34'
```

然后列出副本，并取回最新的一份。`restic` 会要求输入密码短语：

```
restic -r "$P" snapshots
restic -r "$P" restore latest --target mail-back
```

要取回较旧的副本，请用列表中的 ID 代替 `latest`。在 `mail-back` 中可以找到每夜副本所包含的内容：`mail` 是邮件服务器所保存形式的邮箱，每封邮件一个文件，也可以作为纯文本打开。要将邮件放入某台服务器上某个邮箱中 **Restored** 下的文件夹：

```
sudo mv mail-back/mail /var/mail/vhosts/back
sudo chown -R vmail:vmail /var/mail/vhosts/back
sudo doveadm import -u info@example.com maildir:/var/mail/vhosts/back Restored all
sudo rm -r /var/mail/vhosts/back
```

如果 `restic` 被中断，其锁可能会留下，面板会提示另一个程序锁定了这些副本。面板只会移除自己的锁。当没有人在使用这些副本时，请移除其他的锁。`restic` 会移除在同一台电脑上已结束运行的锁，以及任何超过半小时的锁：

```
restic -r "$P" unlock
```

如果有人为这些副本设置了其他密码短语，面板就无法打开它们。请由知道该密码短语的人将其重新设为该位置的密码短语；`restic` 会先询问当前的密码短语，然后要求输入两次新的密码短语：

```
restic -r "$P" key passwd
```
