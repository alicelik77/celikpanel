---
id: components
title: Components: installing and offering software
roles: [admin]
topics: [components]
keywords: [install, uninstall, php, node.js, versions, bundle, repository, nginx, mariadb, postgresql]
---

**Components** lists the server's services, runtimes such as PHP and Node.js, and tools such as CelikDBManager, the panel's database tool. Software comes from the operating system's own packages; CelikDBManager comes with CelikPanel itself, and nothing is downloaded for it.

## One list {#views}

Every component the server offers is listed in its category, the installed ones first. An installed row shows its state with **Start**, **Stop**, **Restart**, **Repair and start** and **Manage**. A row that reads **Not installed** has **Install**, or says in one line why it cannot be installed here, for example **Conflicts with Nginx** beside Apache. Mail engines such as Postfix and Dovecot are installed with a mail setup at the top of the email category: their row says **Install with a mail setup**. DNS engines are chosen on the DNS page.

Every category is open on the first visit. **Collapse all**, **Expand all** or a category's own header folds and unfolds the categories; this browser remembers what you folded. Search finds any component. **Rescan** reads the server again, for example after you installed something yourself.

When another page says a component is missing, such as Fail2ban, ClamAV, vsftpd, Python, Node.js or WireGuard, its **Install** link opens that component's install window here. Nothing starts until you confirm.

## Installing and removing {#install}

**Install** shows what the component needs before anything changes, under **Requires**: each requirement is **Installed**, installed together with it first, or missing with the reason and where it is done (mail engines come with a mail setup, for example). Missing parts that can be installed here, such as Nginx and PHP-FPM for Roundcube, are installed first in the same operation; if one step fails, what was installed before it stays. Roundcube chooses here the installed PHP version it runs on. After it is installed, the panel gives webmail an address by itself: the mail host name saved in the panel, otherwise `webmail.` and a domain the panel knows is its own. Roundcube's page says what it waits for (DNS, the certificate, or something you must do, with the record to add) and keeps **Change address…** and **Remove address…**; where it waits for you it also offers **Leave webmail without an address**. An address you remove, or webmail you leave without one, is not given an address again by itself. phpMyAdmin and phpPgAdmin are no longer installed new: their row says CelikDBManager replaces them. Where one is still installed, it works and is managed and removed here as before. Package names are not listed; the window asks you to confirm only a change of repository, which it names (for example PostgreSQL (PGDG)).

**Uninstall** asks one question: what needs this component? The window answers in three groups:

- **Must be moved or removed first**: sites, databases, mailboxes, apps, certificates, VPN peers, quarantined files, the panel firewall, or another component that is itself in use. Each one has a link to where you move or remove it. The removal is refused until the list is empty.
- **Will be removed together**: small components that nothing else uses and that cannot work without it, such as phpPgAdmin with PostgreSQL. They are ticked; the server removes them first, then the component, as one operation that goes on even if you close the page. Unticking them means the component cannot be removed.
- **What stops**: for example webmail when Roundcube goes. Mail keeps working.

Plans and accounts that offered the removed component or version lose that entry. Removing a database engine keeps its data.

**Ready bundles** install several components in a row, such as **Core Mail** or **Nginx + PHP-FPM**. A bundle with nothing installed yet says **Install**; one whose parts are partly here names what it adds after **Add**. **MariaDB + CelikDBManager** and **PostgreSQL + CelikDBManager** install the database engine, then turn on CelikDBManager, which listens on port 1925. If one step fails, **Continue** installs only what is still missing; nothing is removed.

## Versions {#versions}

PHP and Node.js keep several versions side by side; each site picks its own. Under **Versions** on the row, choose a version to install it, or **Remove version** to remove one. If tools such as phpMyAdmin run on a version, the panel offers to move them first.

For PHP or PostgreSQL versions the system does not ship, the vendor's repository can be added for that component alone with **Enable with its confinement and updates**. Turning it off later removes nothing.

## Offering software {#offering}

Installing gives nothing to anyone. A customer can use a version or program only when you offer it and their plan includes it:

- **Offered to customers** on the PHP and Node.js pages: tick each version. Hiding one changes no running site.
- **Users**, tab **Offered**: every permission, program and application. See [Plans and rights](guide:plans-rights#offered).

There is no separate developer toolbox yet; developers use the PHP and Node.js versions and SSH where their plan includes it.

## Search inside messages {#mail-search}

With **Search inside messages** on, the mail server keeps an index of the text of every message, so a search in a large mailbox answers at once in every mail program and in webmail. A new server gets it with its mail setup. On a server that already had mail, open the mail server's page from **Components** and press **Turn on** in **Search inside messages**. An update never turns it on by itself.

Turning on happens in two parts: the index is built first, then it is switched on. The panel first writes the mail server's search settings in their off form, then installs the index's package if it is missing. Installing the package can restart the mail server: mail programs are disconnected for a moment and connect again by themselves. The mail already in the mailboxes is then indexed in the background, one mailbox at a time, at the lowest priority; the part shows how far it is, for example **Being prepared: 12 / 40 mailboxes**. Meanwhile searches work as before: they read the messages. When every mailbox is done, the panel switches the settings on, checked by the mail server and reloaded; if the mail server refuses them, they stay off, mail works as before and the part says why. **Stop** makes the preparation wait and **Continue** goes on from there, also after a restart.

After it is on:

- Mail saved through the mail server (for example to Sent) is indexed at once. Mail the mail server delivers is indexed at its first search, and every mailbox is looked at again once a day and after every copy from another server.
- A search that has to wait more than two minutes for a mailbox's index (for example right after a large copy) fails in the mail program while the indexing goes on; trying again a little later works.
- Whole words and their beginnings are found, and other forms of a word too (English by default, Turkish too where the system has its language data: payment also finds payments). A piece from the middle of a word, such as part of an order number, is not found.
- The first 512 KB of a message's text is indexed (about the length of a long book); the rest of a longer message is not, the mailbox's other messages are. Attachments are not read.
- A mailbox that could not be indexed is counted in the part and tried again at the next daily look.

Sizes and the disk:

- The index usually takes about a fifth of the size of the mail's text (measured: 125 MB of ordinary mail, 28 MB of index). Mail made of random words, which has no repeated words, can take several times its own size (measured: 150 random messages of 2 MB, 336 MB of index).
- The index is not counted in a mailbox's size limit.
- Indexing stops when the disk that keeps the mail has 2 GB left. If the search is on and the disk comes that near full, the panel switches the search off within a minute and keeps the index files; mail itself is not affected (messages arrive and are read as before; searches read the messages). Free space on that disk, then press **Continue**: the panel looks at every mailbox again and switches it on. It never switches on again by itself, and **Turn on** and **Continue** are refused while the disk has 2 GB or less free.

Turning off and refusals:

- **Turn off** asks first. Searches then read the messages again, the index files of every mailbox are deleted, and no message is touched. The package stays installed.
- When the system offers no package for the index (on Ubuntu it is in the "universe" part of the package sources), or offers it at another version than the mail server's, the part says so and nothing is changed; turn that part of the sources on, or install the server's pending updates first, then press **Turn on** again.

## When something is wrong {#problems}

A stopped service shows on its row and under **Needs attention** on the dashboard. **Repair and start** tries to repair and start it. A failed install or change says what was tried and what is in place now.
