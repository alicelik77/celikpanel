---
id: without-panel
title: Running the server without CelikPanel
roles: [admin]
topics: []
keywords: [independence, native, systemd, nginx, postfix, bind, powerdns, clamav, virus, clamd, cron, certbot, license, outside, mail backup, doveadm import, restic, unlock]
---

CelikPanel operates the server for you; it does not own your services. They are the operating system's ordinary services with their usual configuration files, and you can look after them with the standard tools.

## What keeps running {#keeps-running}

When the panel is stopped, unreachable or waiting for its license, these keep working:

- websites (nginx, PHP-FPM) and Node.js applications;
- mail (Postfix, Dovecot) and webmail;
- DNS (BIND or PowerDNS), including the copy to a backup DNS server;
- databases (MariaDB, PostgreSQL);
- scheduled tasks, which are ordinary crontabs of each site's system user;
- renewal of site certificates, by the system's own certbot timer.

## What still needs the panel {#needs-panel}

- renewing the panel's and the mail server's own certificates, and site certificates from older releases until they are issued again;
- restoring the firewall policy at boot;
- scheduled backups of sites, the nightly copies of the mail, and sending either to a remote place.

Removing CelikPanel from a server is not supported yet. Do not delete its files by hand.

## Changes you make yourself {#own-changes}

CelikPanel notices your own edits and does not silently overwrite them:

- A site's configuration file shows **Edited outside CelikPanel** on its **Configuration file** page: choose **Take CelikPanel’s**, **Keep mine** or **Merge by hand**.
- A component's file changed after the page read it is not saved over; reload it and decide.
- DNS changed on the server is kept (see [DNS and peer servers](guide:dns-servers#outside)).
- The search settings of the mail server, `/etc/dovecot/conf.d/95-celikpanel-search.conf`, are kept once you edit them; **Search inside messages** then says so and changes nothing. Move the file aside to let the panel write it again.

Scanning mail for viruses goes on without the panel too: the services `celikpanel-virus-scan@smtp` and `celikpanel-virus-scan@local` ask ClamAV about each message. To switch it off for good, run the command below; mail is still delivered, unscanned. The panel leaves it off, also when it starts again or is updated, and says so on the mail server's page; **Connect** there switches it on again.

```
sudo systemctl disable --now celikpanel-virus-scan@smtp celikpanel-virus-scan@local
```

While mail is scanned, only root and the group `clamav` can reach ClamAV. A website's program gets its way there from its own page: tick **This program may have uploaded files checked for viruses** (see [Checking uploaded files for viruses](guide:domains-websites#program-scan)). Do not add a website's account to the group `clamav`: whoever is in it can stop the scanner or have it read other files.

That way is a service of its own, `celikpanel-virus-door`, and works without the panel. It passes only a check of a sent file, and only for the accounts listed in `/etc/celikpanel-virus-door/list/accounts`, one name on a line; a change there counts at once. Only root can read that list, and the system itself refuses every other account. A program that runs outside the panel gets the same way: add its account's name on a line of its own, and let the program ask at `/run/celikpanel-virus-door/scan.sock`. The panel changes only the lines that end with its name, and takes the service away when the last name is gone. To see how it is, to switch it off for good, and to switch it on again:

```
sudo systemctl status celikpanel-virus-door.path celikpanel-virus-door.service
sudo systemctl disable --now celikpanel-virus-door.path celikpanel-virus-door.service
sudo systemctl enable --now celikpanel-virus-door.path
```

The panel leaves it off when you switched it off, and says so on the program's page.

Search inside messages is the mail server's own index and works without the panel. While it is on, to index a mailbox or delete its index by hand:

```
sudo doveadm index -u info@example.com '*'
sudo doveadm -o mail_plugins/fts=yes -o mail_plugins/fts_flatcurve=yes fts flatcurve remove -u info@example.com '*'
```

To turn it off by hand, set both plugins to `no`, either in the panel's file `/etc/dovecot/conf.d/95-celikpanel-search.conf` (the panel then keeps your edited file and says so) or in `/etc/dovecot/local.conf`, check the settings and reload:

```
mail_plugins {
  fts = no
  fts_flatcurve = no
}
```

```
sudo doveconf -n > /dev/null && sudo systemctl reload dovecot
```

Before you remove the index's package (`dovecot-flatcurve`), move aside both the panel's `95-celikpanel-search.conf` and the package's own `/etc/dovecot/conf.d/90-fts-flatcurve.conf`, which turns the index on by itself. The 90 file stays on the disk even after the package is purged, because it is registered under another mail server package (dovecot-ldap); if it stays, the mail server names a module that is gone and does not start. Then check and reload:

```
sudo mv /etc/dovecot/conf.d/95-celikpanel-search.conf /etc/dovecot/conf.d/90-fts-flatcurve.conf /root/
sudo apt-get remove dovecot-flatcurve
sudo doveconf -n > /dev/null && sudo systemctl reload dovecot
```

The panel itself runs as two services; restarting them does not stop the hosted services:

```
sudo systemctl status celikpanel-panel celikpanel-agent
```

## The nightly copies of the mail {#mail-copies}

The copies are ordinary folders beside the mail and can be read without the panel: `/var/mail/vhosts/.celikpanel-mail-nights/d<domain>/m<mailbox>/<copy>/`. In each copy, `mail` is the mailbox as the mail server keeps it, `account.json` names its address and settings, `night.json` says when it was made, and `webmail` holds the contacts and settings of webmail. Only root can open them. To find a mailbox's copies:

```
sudo -i
cd /var/mail/vhosts
sudo grep -rl --include=account.json '"info@example.com"' .celikpanel-mail-nights
```

A larger number in a copy's name is a newer copy. To bring its messages back into the mailbox, into folders below **Restored**, work on a second copy, because the mail server writes into what it reads; it needs as much free room as the messages take:

```
sudo cp -a .celikpanel-mail-nights/d12/m34/000021-20261222T023011Z-night/mail back
sudo chown -R vmail:vmail back
sudo doveadm import -u info@example.com maildir:/var/mail/vhosts/back Restored all
sudo rm -r back
```

`all` brings back every message; `mailbox Sent` in its place brings back one folder. Without the panel no new copies are made, and none is deleted. A folder `.celikpanel-mail-back` beside the copies is left only when bringing mail back in the panel was cut off; it holds second names of messages and can be deleted.

When the panel's data was put back to an earlier state, a new mailbox can get a number that another mailbox had. The panel then copies nothing for it and names the folder of the other mailbox's copies. Move that folder to another place, and the copies of the new mailbox begin by themselves:

```
sudo mv /var/mail/vhosts/.celikpanel-mail-nights/d12/m34 /var/mail/vhosts/.celikpanel-mail-nights/kept-m34
```

## The remote copies of the mail {#mail-remote-copies}

The copies at a [remote place](guide:mail-backups#mail-remote) are ordinary stores of the program `restic`, one for each mailbox. They can be opened on any computer with `restic` 0.14 or later (`sudo apt install restic`), the access to the place and the passphrase of the place. This server is not needed.

A mailbox's store is the folder `SERVER/mail-NUMBER/DOMAIN-dNUMBER/box-NAME-mNUMBER` below the folder you gave the place. Look for it with the provider's web page or with `sftp`; a name that ends in `-2` is the second store of the same mailbox. At an SFTP server:

```
P='sftp:backup@storage.example.com:/backups/panel.example.com/mail-0a1b2c3d/example.com-d12/box-info-m34'
```

When the server uses another port, write `sftp://backup@storage.example.com:2222//backups/…` instead, with two slashes before the folder. At S3-compatible storage, with the address, the bucket and the folder of the place:

```
read -r -p 'Access key ID: ' AWS_ACCESS_KEY_ID
read -r -s -p 'Secret: ' AWS_SECRET_ACCESS_KEY
export AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY
P='s3:https://s3.example.com/BUCKET/panel.example.com/mail-0a1b2c3d/example.com-d12/box-info-m34'
```

Then list the copies and bring the newest one back. `restic` asks for the passphrase:

```
restic -r "$P" snapshots
restic -r "$P" restore latest --target mail-back
```

An older copy is named by its ID from the list in place of `latest`. In `mail-back` you find what a nightly copy holds: `mail` is the mailbox as the mail server keeps it, one file for each message, which opens as plain text too. To put the messages into a mailbox of a server, into folders below **Restored**:

```
sudo mv mail-back/mail /var/mail/vhosts/back
sudo chown -R vmail:vmail /var/mail/vhosts/back
sudo doveadm import -u info@example.com maildir:/var/mail/vhosts/back Restored all
sudo rm -r /var/mail/vhosts/back
```

When `restic` was cut off, its lock can stay, and the panel says that another program has locked the copies. The panel takes away only its own locks. When nobody works with the copies, take the other one away. `restic` removes a lock whose run has ended on the same computer, and any lock older than half an hour:

```
restic -r "$P" unlock
```

When somebody gave the copies another passphrase, the panel cannot open them. Whoever knows it gives them the passphrase of the place again; `restic` asks for the present one and then twice for the new one:

```
restic -r "$P" key passwd
```
