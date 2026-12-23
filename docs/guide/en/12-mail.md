---
id: mail
title: Mail and webmail
roles: [admin, reseller, customer]
topics: [domain.mail#mailboxes]
keywords: [email, mailbox, quota, full, forward, forwarder, webmail, roundcube, imap, smtp, outlook, thunderbird, out of office, catch-all, virus, attachment]
---

Mailboxes belong to a domain. Open the domain, then its **Mail** section. The section is there when the server has a mail service. If your plan does not include mail, it is shown faded and says who can add it.

## Mailboxes {#mailboxes}

On **Accounts**, press **Create address**:

1. Type the **Username**, the part before `@`.
2. Choose a **Password**.
3. Type the mailbox's size in GB under **Largest size**; it starts at 1 GB. With **No limit** the mailbox can grow until the server's disk is full.
4. Press **Create**.

Each row shows how much of the mailbox is **In use** and its **Largest size**. Beside it you can change the password (8 or more characters), **Change the largest size**, set an out-of-office reply, or delete the mailbox.

## When a mailbox is full {#full}

- At **90%** the mailbox receives one warning message, in English and Turkish.
- At **100%** new mail is refused, and senders get a "mailbox full" bounce. Nothing already in the mailbox is lost.

Who acts: the mailbox owner deletes old mail, or you raise its size with **Change the largest size**. Mail is accepted again at once. This works through the mail server itself, also when the panel is stopped.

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

**Deliverability health** on the same tab checks every address the server sends mail from, IPv4 and IPv6 each by itself. The address's reverse name must be the mail server's name, and that name must lead back to the address; otherwise Gmail refuses mail sent from it. The card says which address is wrong, what is there now and what it must be:

- **Reverse name:** only the hosting provider can change it. Copy the address and the name from the card and set them in the provider's control panel. Some providers accept the name only once it leads to the address: first the missing record, then the reverse name.
- **Missing AAAA record:** in the DNS zone that server setup prepared, CelikPanel adds this record once by itself and does not put it back if you remove it. When the zone is on this server and the record is still missing, an administrator presses **Add the AAAA record**; when the DNS is elsewhere, copy the record and add it where you manage the DNS. A record that is already there is not changed.

## Mail with a virus {#viruses}

Where the server has an antivirus, every message coming in, going out and between mailboxes is scanned with its attachments; there is nothing to switch on or off. A message with a virus is not accepted:

- one sent to you is refused at the door and does not reach your mailbox;
- if you send an infected file, your mail program says that the server refused the message;
- your site sends its mail with a mailbox's password too (port 587 or 465), so it is told that the server refused the message;
- mail the server itself makes, such as an automatic reply, is not delivered when it carries a virus and shows as **Dropped** in the delivery lookup.

The inside of a password-protected archive cannot be scanned. Do not open an attachment you did not expect, even from someone you know.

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

## Nightly copies of the mail {#copies}

Every mailbox is copied each night by itself, and a deleted message can be brought back: see [Nightly copies of the mail](guide:mail-backups#nightly).
