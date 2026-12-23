---
id: mail
title: Mail and webmail
roles: [admin, reseller, customer]
topics: [domain.mail#mailboxes, mail-backups#nightly]
keywords: [email, mailbox, quota, full, forward, forwarder, webmail, roundcube, imap, smtp, outlook, thunderbird, out of office, catch-all, backup, nightly copy, deleted message]
---

Mailboxes belong to a domain. Open the domain, then its **Mail** section. The section is there when the server has a mail service. If your plan does not include mail, it is shown faded and says who can add it.

## Mailboxes {#mailboxes}

On **Accounts**, press **Create address**:

1. Type the **Username**, the part before `@`.
2. Choose a **Password**.
3. Set the **Quota (MB)**, the mailbox's size. It starts at 1024.
4. Press **Create**.

Each row shows the mailbox's **Usage** and **Quota**. Beside it you can change the password (8 or more characters), **Edit quota**, set an out-of-office reply, or delete the mailbox.

## When a mailbox is full {#full}

- At **90%** the mailbox receives one warning message, in English and Turkish.
- At **100%** new mail is refused, and senders get a "mailbox full" bounce. Nothing already in the mailbox is lost.

Who acts: the mailbox owner deletes old mail, or you raise its size with **Edit quota**. Mail is accepted again at once. This works through the mail server itself, also when the panel is stopped.

If the Mail section says the Dovecot quota plugin is not enabled, sizes are recorded but not enforced yet; the administrator turns it on.

## Forwarding {#forwarding}

On **Forwarding**, press **Add forwarder**, type the **Forwarded address**, type one or more addresses under **Forward to** (one per line, or separated by spaces, commas or semicolons; a pasted list works), and press **Save**. Before you save, the form says in one sentence where the mail will go. One address can be forwarded to at most 20 addresses. To add or remove addresses later, press **Change…** on its row.

When the forwarded address is also a mailbox, **Keep it in the mailbox too** is ticked: the mail stays in the mailbox and also goes to the other addresses. If you untick it, the mailbox no longer receives mail, and the form says so before you save. A mailbox's **More** menu has **Forward…**, which opens the same form for that mailbox, and the mailbox's row says where its mail is forwarded. When a mailbox is deleted, its forwarding stays: its mail goes on to the other addresses until you delete the forwarding.

On **Settings**, the **Catch-all address** delivers mail sent to any unknown name at your domain to one mailbox. It also collects spam.

## Out-of-office reply {#autoreply}

Open the mailbox's **Out-of-office reply**, tick **Send an automatic reply**, write the **Subject** and **Message**, optionally a **First day** and **Last day**, and press **Save reply**. The mail server sends the reply itself, to each sender at most once in the number of days you set, and never to mailing lists.

## Webmail {#webmail}

The **Webmail** box in the Mail section has **Open Webmail**. Sign in with the full email address and the mailbox password; no panel account is needed. If it says webmail is not available on this server yet, the administrator installs Roundcube. The panel then gives webmail an address by itself, such as `mail.magaza.celikpanel.net`; the administrator can change it.

## Settings for mail programs {#mail-programs}

**Settings** shows **Mail client setup** for Thunderbird, Outlook, Apple Mail or a phone. For `magaza.celikpanel.net` the values are:

| | Server | Port | Security |
|---|---|---|---|
| Incoming (IMAP) | `mail.magaza.celikpanel.net` | 993 | SSL/TLS |
| Incoming (POP3) | `mail.magaza.celikpanel.net` | 995 | SSL/TLS |
| Outgoing (SMTP) | `mail.magaza.celikpanel.net` | 587 | STARTTLS |

The **Username** is always the full email address, such as `bilgi@magaza.celikpanel.net`, with the mailbox password. The outgoing server needs the same sign-in.

## Mail that lands in spam {#authentication}

**Authentication** shows SPF, DKIM and DMARC: records that prove your mail is genuine. When the DNS is served by this server they are published for you. When it is at another provider, copy the records shown and add them there.

## Copying mail from another provider {#copy}

When your mail is still at another provider, this server can copy the messages of each mailbox there into the mailbox of the same address here. The old server is only read: nothing there is deleted, changed or even marked read. You need each mailbox's password at the old provider.

1. On **Accounts**, press **Copy mail from another server…**.
2. Type the **Old provider's mail server name**, as its mail settings name it, for example `imap.example.com`, and press **Next**. Port 993 is used.
3. Each mailbox of the domain has a line. Type the **Password at the old server**. **Add a mailbox** adds an address that does not exist here yet; **Paste lines** takes many at once, one `address password` per line, and does not keep the pasted text.
4. Press **Check**. Each line says whether the old server accepted the sign-in, how many folders and messages it has, and whether they fit in the mailbox here. Mail that reached a mailbox here another way (not copied by this tool) is not recognised and can appear twice.
5. The window names the mailboxes it creates here first, with the same password. Read **Before you start**, then press **Start copying**.

You may close the window or the browser: the copy goes on, two mailboxes at a time, and the Mail section shows how far it is. **Stop** ends it; what was copied stays. Mail that reaches the old server while a copy runs may wait for the next copy.

A mailbox's first copy deletes nothing here. Copying again updates the mailbox to match the old one: messages deleted at the old server since the last copy are deleted here too. Mail that came here directly, and what you did here (read, filed in folders, deleted), is left as it is: a message you deleted here stays deleted. Because copying again also deletes, the window names the mailboxes copied before and asks you to confirm with **I understand, copy again** before it starts; the server does not start such a mailbox without that answer.

:::warning
Until the last copy is done, do not empty the old mailbox because it is copied: copying again would delete those messages here too.
:::

Then:

1. Switch the domain's DNS (its MX record) to this server. New mail now arrives here.
2. After some days, press **Copy again**. Only what reached the old server in the meantime is copied: mail this tool copied before is not copied again, and what was deleted there since is deleted here too. Confirm when the window asks. The passwords are asked again, because they are never stored.
3. Keep the old account for two more weeks before you close it.

When a line cannot go on, it says why and who acts. A wrong password or a certificate for other names is yours to correct; a mailbox that is too small needs a larger size; an interrupted copy is started again and goes on from where it was.

## Nightly copies of the mail {#nightly}

Every mailbox is copied once a night by itself, from about 02:30 server time, one mailbox after the other. There is nothing to turn on. The last 14 nights are kept; the administrator can choose from 3 to 60 on **Mail backups** in the Server menu. Mail goes on arriving while a copy is made.

:::warning
The copies are on the same server and the same disk as the mail. They are for a message deleted by mistake. When the disk is lost, the mail and these copies are lost together.
:::

A copy holds every message in every folder, the filters, the mailbox's settings here (password as a hash, size, forwarding, out-of-office reply) and, when webmail is installed, its contacts and settings. The copies do not count against the plan. A message still in the mailbox takes no room twice; the room of a deleted message is freed only when the last copy that has it goes.

On the domain's **Mail** section, **Mail backups** shows for each mailbox how many copies there are, the newest and the oldest, and how much room they take. **Back up now** makes one more copy of every mailbox of the domain at once. The newest three made this way are kept beside the nights. A mailbox copied this way can be copied by the button again after an hour.

When a mailbox could not be copied, its row says why, who acts and when it is tried again; the earlier copies stay. Below 2 GB of free disk, or when the disk has almost no file numbers left, no copy is made, because mail would stop: the oldest copies are deleted first, and the newest three of each mailbox stay. The disk is looked at every hour. If that is not enough, the administrator finds the button **Delete all copies but the newest…** on **Mail backups** while the disk is nearly full. Deleting mail alone frees no room while a copy still holds it.

When a mailbox or a domain is deleted, its nightly copies are kept 30 days like its mail, on **Maintenance**, **What deletions left**.

How the server's administrator gets a message out of a copy is in [Running the server without CelikPanel](guide:without-panel#mail-copies).
