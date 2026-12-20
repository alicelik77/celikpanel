# v0.1.0-beta.4

[Türkçe](RELEASE-NOTES-v0.1.0-beta.4.tr.md)

> **Published** on 2026-12-20 (UTC): release commit `bc5a57ec9`, GitHub pre-release at 16:49:33Z, download portal at about 16:55Z (public check 27/27).

**Mail can be copied from another server, and webmail gets its address by itself.**
A domain's mailboxes can be filled with a copy of their mail at the old
provider, so a domain can change servers without losing its mail. Webmail
gets its address without the administrator typing one. The Databases
list's Open opens the database tool, and the first update of a server whose
first start was slow no longer stops at the certificate check. The panel's
database layout changes (schema 83 to 84). It carries CelikDBManager
v0.1.0-beta.4. **Only the owner updates installed panels, from the panel's
own update screen.**

## Installed like beta.3

- **This version is installed on a newly installed server** with the
  installation command, or by the owner from the update screen of a server
  that runs beta.3.
- **A server set up by a version before alpha.169 is still not updated to
  this one** once websites were made on it; the update is refused before
  anything starts, as with beta.3.

## What this release gives

### Copy mail from another server

- **In a domain's Mail section, on Accounts, press "Copy mail from another
  server…".** The window copies the messages of each mailbox at the old
  provider into the mailbox of the same address here, with its folders,
  read marks and dates.
- **The steps:** type the old provider's mail server name, as its mail
  settings and its certificate name it, and press Next. Each mailbox of the
  domain has a line: type its password at the old server, and under
  "Different user name" the name the old server signs in with, if it is not
  the address. "Add a mailbox" adds an address that does not exist here yet,
  and "Paste lines" takes many lines of "address password" at once; the
  pasted text is not kept. Press Check, read "Before you start", then press
  Start copying.
- **Check changes nothing.** Each line says whether the old server accepted
  the sign-in, how many folders, messages and megabytes it holds, and
  whether they fit in the mailbox here. Only the lines that passed and fit
  are copied.
- **A mailbox that does not exist here is created by the window first,**
  with the size shown and the password you typed. If that password does
  not meet this server's password rule, the window asks for a new one for
  the mailbox here.
- **The old server must offer IMAP over TLS on port 993, with a certificate
  from a trusted issuer that is valid for the name you typed.** Port 143 is
  not used. When the certificate is for other names, the line names them so
  that you can type one of those instead. The name must lead to a public
  address: a private address, or this server itself, is refused.
- **You may close the window or the browser:** the copy goes on, and the
  Mail section shows "Copying: folder x of y, n of m messages so far" with a
  Stop button. Stop ends the copy; what was copied stays.

What it promises:

- **The old server is only read.** Nothing there is deleted or changed;
  messages are not even marked read.
- **The old password is used for the copy and is not kept,** neither in the
  panel's database nor in a log. Copy again asks for it again.
- **A mailbox's first copy deletes nothing here.** Mail already in the
  mailbox stays.
- **Copying again updates the mailbox to match the old one.** Only what is
  new at the old server is copied; mail this tool copied before is not
  copied again. Messages deleted at the old server since the last copy are
  deleted here too. Mail that came here directly, and what you did here
  (read, filed, deleted), is left as it is.
- **A mailbox copied before is not copied again without your
  confirmation.** Check already says so on its line: "Copied before:
  copying it again also deletes here the messages deleted at the old server
  since the last copy. You confirm this before it starts." Start copying
  then opens the panel's own window "Copy again?", which lists those
  mailboxes ("These mailboxes were copied before: …") and says: "Messages
  deleted at the old server since the last copy are deleted here too.",
  "Mail that came here directly and what you did here (read, filed,
  deleted) are left as they are. Nothing is changed at the old server." and
  "Until the last copy is done, do not empty the old mailbox because it is
  copied: copying again would delete those messages here too." Its buttons
  are "I understand, copy again" and "Cancel". Mailboxes copied for the
  first time are not listed and start without it; the server refuses to
  start a mailbox copied before without that confirmation.
- **Mail that arrives at the old server while a copy runs may not be
  copied by that copy.** The finished line says so: copy again later for
  mail that arrived there since.
- **Mail put into a mailbox here another way** (not copied by this tool) is
  not recognised and can appear twice. Check says so for a mailbox that
  already holds mail.

Its bounds:

- **Two mailboxes are copied at a time;** the others wait for their turn.
- **One copy of a mailbox ends after six hours.** Copy again goes on from
  where it stopped, and does not copy again what this tool copied before.
- **A copy keeps the mailbox below its size limit by a margin,** the larger
  of 5 % of the limit and 50 MB, so that new mail is still accepted. When it
  reaches that margin it stops; mail copied so far stays, and the line says
  to raise the mailbox's size and copy again. Into a mailbox without a size
  limit, the copy always leaves 2 GB of the disk free.
- **Checks are limited too:** the server checks two mailboxes at a time.
- **Sign-ins at the old server are limited to ten refused ones in five
  minutes,** for one person and for one old server: each sign-in takes a
  place first, and a Check gives it back unless the old server refused the
  sign-in; past the limit nothing is sent to that server for some minutes,
  and the line says how many. A mailbox not checked in the last hour takes
  a place when copying starts, so past the limit it does not start, and its
  line says to check it first.
- **Up to 200 mailboxes** fit in one window.
- **Deleting a mailbox or a domain is refused while its mail is being
  copied in** or waits for its turn; the refusal says to stop the copy first.

The order for a domain that changes servers:

1. Add the domain here and its mailboxes (or let the window create them),
   and copy its mail.
2. Point the domain's mail (its MX record and the names it uses) to this
   server. New mail now arrives here.
3. Copy again once, some days later, to copy what arrived at the old
   server in the meantime.
4. Until that last copy is done, nobody should empty the old mailbox: a
   copy again would delete here what was deleted there.

### Webmail gets its address by itself

- **When webmail is installed and has no address, the panel gives it one by
  itself:** after the first setup's webmail step, after Roundcube is
  installed in Components, and, on a server that already has webmail
  without an address, a few minutes after the panel starts.
- **The name comes from the panel's own records:** the mail host name saved
  in the panel, otherwise `webmail.` followed by a domain the panel knows is
  its own (the first setup's main domain, or a DNS zone of the server).
  Neither may be a name the panel itself answers on. When there is no such
  name, webmail gets no address, and Roundcube's page and Problems now ask
  the administrator to type one.
- **The panel does exactly what the administrator would do on Roundcube's
  page:** the same check of the name, the record added through the zone's
  own record editor where this server serves the zone and an administrator
  owns it, the certificate, the web server's file and the test that webmail
  answers there. Each record it adds is written in the change history.
- **Roundcube's page says what it waits for** (DNS, the certificate, or
  something only you can do, with the records to add) and who must act.
  Where nothing is needed from you, it looks again by itself and finishes.
- **The address can be changed** with "Change address…", as before.
- **An address you remove stays removed.** The panel does not give webmail
  an address again by itself, after a restart or an update either, until
  you give it one.
- **Where it waits for you, the page also offers "Leave webmail without an
  address".** The panel then stops and no longer asks you about it; mail
  apps work as before, and you can give webmail an address on the page at
  any time.
- **The Components row of Roundcube** says that webmail is getting its
  address, that the address is on its way (the panel waits for DNS or the
  certificate), that it needs you, or that webmail has no address, with a
  link to the webmail address settings. It follows by itself, without a
  reload.

### Databases

- **On the Databases page of the left menu, Open now opens the database in
  CelikDBManager.** Before, it led to the domain's Databases section, whose
  card has its own Open. The database's name still leads to that section.
  When the tool cannot open the database, Open goes to the section, whose
  card says why.

### Updates and installation

- **The first update of a server whose first start was slow no longer stops
  at the certificate check.** On such a server the panel made its first
  certificate files after the installer had already set the owners of its
  certificate folder. Once a certificate was issued, the first update
  stopped with "file metadata is unsafe: /var/lib/celikpanel/tls/panel.key",
  and the automatic recovery stopped at the same check, so the panel did
  not come back. Updating such a server to this release repairs exactly
  those two files by itself
  (owner root, the panel's group, mode 0640, their content unchanged)
  before it checks them.
- **The installer waits for the panel's first certificate,** for up to 60
  seconds, before it sets the owners of the certificate folder. If the
  certificate never appears, it stops and says to read the panel's log and
  run the installer again.

## What the update does by itself

- **The panel's database layout changes** (schema 83 to 84): one new, empty
  table keeps the history of mail copies. No existing table or row changes.
- **The two first certificate files of the panel are repaired where the
  panel owns them,** as described above. Files the update finds owned by
  root are left as they are.
- **About two minutes after the panel starts, on a server where webmail is
  installed and has no address,** the panel gives it one as described
  above. It may add the address's records to a DNS zone this server serves
  and an administrator owns. It asks no certificate authority before its own
  look-up has seen the name reach this server, and at most three times a
  day. On a server where webmail has an address, or where its address was
  removed, it does nothing.
- **Mail copying does nothing by itself.** Nothing is copied until someone
  presses Start copying.

## What an update does NOT do

- **It turns nothing on or off, and it installs and removes no program.**
- **It changes no address webmail already has.**
- **It changes no user name, no licence and no right.**

## What this release does not change

- **Hosted workloads, DNS, mail, databases, scheduled jobs and certificate
  renewal run without the panel, as before.** A copy that runs stops with
  the panel's agent; what was copied stays.
- **No right changes.** Copying mail belongs to the domain's mail right:
  whoever may manage the domain's mail may copy it, and a team member who
  only reads does not see it.
- **The database tool and how it works:** CelikDBManager stays v0.1.0-beta.4,
  with its port (1925), its units, its sandbox, and who may open it and for
  how long, as in beta.3.
- **A configuration file the server's owner changed is kept,** and the
  panel says so.

## Going back to beta.3

- **A completed update is not taken back.** The panel offers no way back,
  and the release's `rollback.sh` refuses a completed update before it stops
  anything. beta.3 does not open the panel's database in this release's
  layout (schema 84). A server returns to beta.3 only by restoring a
  snapshot or backup of the whole server taken before the update.

## Known limits

- **The known limits of beta.1 remain;** they are listed in
  [its notes](RELEASE-NOTES-v0.1.0-beta.1.md#known-limits), and those of
  beta.3 in [its notes](RELEASE-NOTES-v0.1.0-beta.3.md#known-limits).
- **The two places for copies are shared by the whole server.** Nothing
  gives accounts fair turns: one account that starts many mailboxes keeps
  the others waiting until its copies end.
- **An old server that separates folders with "/" and has a folder whose
  name holds a "."** is refused by the check, which names the folder.
  Rename it at the old server, then check again.
- **The copy needs this server's mail store in version 2.4** (Dovecot, as
  on Debian 13 and Ubuntu 26.04). On a server with Dovecot 2.3, the line
  says "This server's mail store cannot receive a copy from another server"
  and that the administrator reads the reason in the agent's log.
- **The copy was tried against the lab's own old server** (Dovecot), not
  against other providers' servers. A copy over the internet is as fast as
  the old provider lets it be.
- **A message you delete here between two copies normally stays deleted;**
  when a whole folder here was emptied, its messages can come back with the
  next copy.
- **Records the panel added to a zone for webmail's address stay there**
  when the address is removed or webmail is left without one; remove them in
  the zone's records if you no longer want them.
- **A server whose update already stopped at the certificate check and is
  paused in automatic recovery is not repaired by itself.** Its owner sets
  the two files' owner and mode as root:
  `chown root:celikpanel /var/lib/celikpanel/tls/panel.crt /var/lib/celikpanel/tls/panel.key`
  and `chmod 0640 /var/lib/celikpanel/tls/panel.crt /var/lib/celikpanel/tls/panel.key`,
  then retries once with the command the recovery printed
  (`sudo /usr/libexec/celikpanel/recovery recover --retry --snapshot …`, in
  the journal of `celikpanel-release-recovery.service`), and updates again
  from the update screen.
- **Arch Linux is experimental:** this release was not tried on it.

## Checked by tests

Every change carries its own tests on Linux: the copy's check and each of
its refusals, the read-only connection to the old server, a copy longer than
a minute, the bounds of size, time and sign-ins (many sign-ins sent at
once included), the confirmation a mailbox copied before needs, and the
refusal to delete a mailbox while it is copied into; the name webmail is given, each waiting
state and who acts, a removal that stays removed and the daily bound of
certificate requests; the Databases list's Open in both forms of the list;
the repair of the two certificate files and the installer's wait.

## Checked on real systems

On 20 December 2026, on a new virtual machine with Ubuntu 26.04 (2 GB of
memory), in a real browser with the Turkish interface and the owner's way: a
server installed with v0.1.0-beta.3 (its own DNS, mail, webmail without an
address) was updated to this release from the panel's own update screen.
The lab's own licence and certificate authority stood in for the real ones,
and a lab mail server stood in for the old provider. **This release was
checked on Ubuntu 26.04 only; Debian 13 was not run.**

- **The update.** The server's two first certificate files had first been
  put into the state that stopped the update before (owned by the panel's
  user). The update completed; afterwards the two files were owned by root
  with mode 0640 and their content was unchanged, one panel and one agent
  ran, and the site and the panel answered.
- **Webmail.** About two minutes after the update the panel gave webmail an
  address by itself, with a certificate, and nothing was typed. Changing the
  address worked. A removed address stayed removed after the panel was
  restarted, and the Components row said that webmail has no address.
- **Copying mail.** Two mailboxes (3,011 and 30 messages) were copied in one
  start; compared with the old server nothing was missing, nothing was extra
  and no flag or date differed. A mailbox of 10,000 messages (about 1 GB)
  was copied in one pass of 140 seconds; with a size too small for it the
  check refused it and nothing started. While a mailbox was copied into,
  deleting it was refused, and Stop stopped the copy. Then two messages were
  deleted and three delivered at the old server, and one was delivered here:
  starting again showed the confirmation; cancelling started nothing; after
  confirming, the two were gone here, the three were here and the one
  delivered here was kept. For the whole check the old server's log showed
  only reading commands, and the old password was in no process argument,
  environment, journal or file.

Not run: Debian 13; a first setup with this release from the start; leaving
webmail without an address; signing in to webmail; a copy from another
provider's server.
