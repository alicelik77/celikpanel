---
id: without-panel
title: Running the server without CelikPanel
roles: [admin]
topics: []
keywords: [independence, native, systemd, nginx, postfix, bind, powerdns, cron, certbot, license, outside, mail backup, doveadm import]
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
- sending scheduled remote backups.

Removing CelikPanel from a server is not supported yet. Do not delete its files by hand.

## Changes you make yourself {#own-changes}

CelikPanel notices your own edits and does not silently overwrite them:

- A site's configuration file shows **Edited outside CelikPanel** on its **Configuration file** page: choose **Take CelikPanel’s**, **Keep mine** or **Merge by hand**.
- A component's file changed after the page read it is not saved over; reload it and decide.
- DNS changed on the server is kept (see [DNS and peer servers](guide:dns-servers#outside)).
- The search settings of the mail server, `/etc/dovecot/conf.d/95-celikpanel-search.conf`, are kept once you edit them; **Search inside messages** then says so and changes nothing. Move the file aside to let the panel write it again.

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
