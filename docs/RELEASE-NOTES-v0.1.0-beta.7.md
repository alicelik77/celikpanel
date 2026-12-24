# v0.1.0-beta.7

[Türkçe](RELEASE-NOTES-v0.1.0-beta.7.tr.md)

> **Published** on 2026-12-24 (UTC): release commit `32b965d9b`, GitHub pre-release at 00:59:28Z, download portal at about 01:03Z (public check 27/27).

**Mail has backups of its own.** Every mailbox is copied once a night on the
server, by itself, and a deleted message can be brought back on the screen.
If you turn it on, an encrypted copy also goes to another place once a day.
And a website's contact form no longer hears "sent" for a message the server
refused. The panel's database layout changes (schema 86 to 88). **Only the
owner updates installed panels, from the panel's own update screen.**

## Installed like beta.6

- **This version is installed on a newly installed server** with the
  installation command, or by the owner from the update screen of a server
  that runs beta.6.
- **A server set up by a version before alpha.169 is still not updated to
  this one** once websites were made on it; the update is refused before
  anything starts, as with beta.6.

## What this release gives

### A copy of every mailbox each night

- **There is nothing to turn on.** From about 02:30 by the server's clock,
  every mailbox is copied, one after the other. Mail keeps arriving meanwhile.
- **The last 14 nights are kept.** The administrator can choose from 3 to 60
  on "Mail backups" in the Server menu.
- **What is in a copy:** every message in every folder, the filters, the
  mailbox's settings, and webmail's contacts and settings where webmail is
  installed.
- **"Back up now"** on a domain's Mail section, "Mail backups", makes one more
  copy at once.
- **The copies take little room.** A message still in the mailbox takes no
  room twice. The room of a deleted message is freed only when the last copy
  that has it is gone.
- **Mail comes first.** With less than 2 GB free on the disk no copy is made,
  and the oldest ones are deleted; the newest three of each mailbox stay.
- **After a mailbox or a domain is deleted,** its copies are kept for 30 days,
  like its mail.

### Bringing mail back

- **"Bring mail back…"** compares a day's copy with the mailbox and lists what
  is missing, with sender, subject and date. You choose messages, folders or
  everything.
- **Only what is missing comes back,** into the folder it was in. Nothing in
  the mailbox is changed, replaced or deleted, and the same press twice adds
  nothing twice.
- **It needs Debian 13 or Ubuntu 26.04** (Dovecot 2.4). On older systems the
  nightly copies are made all the same, and the administrator takes messages
  out of them with the guide's commands.

### A copy in another place, if you want one

- **"Add a remote place…"** on "Mail backups" sends the newest copy of each
  mailbox once a day to S3-compatible storage or an SFTP server. After the
  first time only what is new is sent. The administrator can turn it on for
  every domain at once.
- **The copies are encrypted before they leave the server,** with the
  passphrase of that place. Without it nobody can open them, and neither can
  we. The screen says so before the first copy: write the passphrase down
  outside the server.
- **Mail can be brought back from there too,** on the same screen.
- **The program `restic` does the work.** It comes from the system's own
  packages and is installed when somebody turns the remote copy on. It needs
  Debian 13, Ubuntu 26.04 or later.
- **You set how many daily and weekly copies stay there.** An older copy is
  deleted only after a newer one has arrived and the copies were found sound.
  If the panel finds copies there that this server did not send, it deletes no
  older copy and asks the administrator.
- **When something is wrong,** the page says why, who acts and what comes next.
  A mailbox without a new copy there for two days is also under "Problems
  now".

### Both kinds of copies can be used without the panel

The nightly copies are ordinary folders, and the remote ones are ordinary
`restic` stores that open on any computer with `restic`. The guide has the
commands, in "Running the server without CelikPanel". New copies are made and
sent only while the panel runs.

### Corrections

- **A contact form no longer hears "sent" for a message the server refused.**
  Such a form uses PHP's `mail()`. When the mail server refused the message,
  `mail()` still answered "sent", and the message was lost. Now it answers
  "not sent", and the form can show its error.
- **A form may now say "not sent" where it said "sent" before.** Its messages
  were lost then too. To send mail, a site needs a mailbox's user name and
  password (SMTP on port 587 or 465); in WordPress, for example, an SMTP
  plugin takes them. What sites may send does not change.
- **A sentence in our earlier notes was wrong.** The notes of v0.1.0-alpha.125
  said that PHP `mail()` "now returns false" for a site. For a refused message
  that was not true: it returned true. It is true from this version on.
- **The mail server's page now also counts the refused attempts** of sites
  that run inside their own limits.
- **Copies sent to an SFTP server are safer there.** The server is now asked to
  write each file to its disk before the file counts as sent. Before, a power
  cut there could leave empty files. This also holds for site backups; the SFTP
  server must support it, as OpenSSH does.
- **On celikpanel.net,** the form that reports a problem no longer takes a
  report that broke off on the way as a whole one. This is not part of the
  panel.

## What the update does by itself

- **The first nightly copies are made soon after the panel starts,** one
  mailbox after the other. Later ones are made at night.
- **Nothing is sent to another place, and `restic` is not installed,** until
  somebody turns the remote copy on. If a site's backups already go to a remote
  place, "Mail backups" asks once whether mail should go there too.
- **Existing PHP sites get the correction of `mail()` from the panel,**
  starting ten minutes after it starts; you press nothing. PHP rereads its
  settings for it. On a site that uses the server's shared PHP service, a
  request running at that moment can be cut off.
- **Settings you arranged yourself are kept:** a PHP pool file you edited, and
  a `sendmail_path` of your own in PHP's settings.

## What this release does not change

- **Hosted workloads, DNS, mail, databases, scheduled jobs and certificate
  renewal run without the panel, as before.**
- **A site's own backups stay as they are.** Mail is still not in them; it has
  its own copies.
- **Existing data stays.** The update adds tables to the panel's database and
  changes no existing row. User names, licences and rights stay as they are.

## Going back to beta.6

**A completed update is not taken back.** The panel offers no way back, and the
release's `rollback.sh` refuses a completed update before it stops anything. A
server returns to beta.6 only by restoring a snapshot or backup of the whole
server taken before the update.

## Known limits

- **The known limits of the earlier betas remain;** they are listed in the
  notes of [beta.1](RELEASE-NOTES-v0.1.0-beta.1.md#known-limits),
  [beta.3](RELEASE-NOTES-v0.1.0-beta.3.md#known-limits),
  [beta.4](RELEASE-NOTES-v0.1.0-beta.4.md#known-limits),
  [beta.5](RELEASE-NOTES-v0.1.0-beta.5.md#known-limits) and
  [beta.6](RELEASE-NOTES-v0.1.0-beta.6.md#known-limits). What they say about
  mailboxes without a backup no longer holds.
- **The nightly copies are on the same disk as the mail.** When the disk is
  lost, both are lost. Only a copy in another place helps against that.
- **A message that arrived and was deleted between two copies is in none of
  them.**
- **The panel brings back messages only.** Filters, settings and webmail's
  contacts are in the copies but are not put back by the panel.
- **The panel cannot yet bring mail from another place into a new server.** The
  guide shows the way with commands.
- **When sending is interrupted,** what was sent in about the last ten minutes is
  sent again; early in a send, all of it is.
- **When the other place goes away in the middle of sending,** the page may go
  on saying "Sending" for about half an hour before it gives the reason. Mail
  is not affected, and it is tried again by itself.
- **After a power cut at the other place** a lock of `restic` may remain there.
  New copies still go there, but old ones are not deleted until you remove the
  lock with the guide's `restic unlock`. The page says that the copies are
  locked.
- **When the server's clock was ahead,** older copies at the other place are not
  deleted until that date has passed or you start a new store. The page says so.
- **The passphrase of a remote place cannot be changed** in the panel.
- **PHP on the command line,** as in a site's scheduled tasks, still answers
  "sent" for a refused message.
- **A PHP pool file you edited keeps the old answer** until you take
  CelikPanel's version of it.
- **Arch Linux is experimental:** this release was not tried on it.

## Checked by tests

The mail backup was tried with the real programs, on Debian 13 and Ubuntu 26.04
test systems without the panel's screens: deleted messages came back once, with
folder, date and marks, from the nightly copies (Debian 13) and from an SFTP
server (both). Sending that was killed in the middle left the copies usable.
S3 was tried only with a stand-in, not with a real provider, and the remote
copy only with mailboxes of up to about 150 MB. PHP's answer was tried with
PHP 8.5 and Postfix on Ubuntu 26.04: a refused message gave "not sent", and an
accepted one arrived once.

## Checked on real systems

- On Ubuntu 26.04 a server was updated from beta.6 to this version from its own
  update screen. Mail, websites, DNS and webmail answered throughout, and 1,204
  messages in four mailboxes were the same afterwards, byte for byte.
- Deleted messages were brought back from a nightly copy and from an SFTP
  server, each one once, in its folder and with its marks and date.
- While mail was being sent to the SFTP server, that server was switched off,
  its power was cut, and the panel was restarted. Sending went on by itself each
  time, and the newest copy could then be restored completely from there.
- With the panel stopped, mail went on arriving, and the commands of the guide
  brought back every message from a nightly copy and from the SFTP server.
- PHP `mail()` changed from "sent" to "not sent" for refused messages by itself,
  ten minutes after the panel's start.
- After a restart of the whole server all services came back by themselves and
  the next night was planned.
- These were tried on builds made while the version was being finished; the
  update, the power cut and the restart on the last one.
- Not tried with this version: the update on Debian 13, a real S3 provider, and
  a remote copy of several gigabytes.
