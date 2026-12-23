# v0.1.0-beta.6

[Türkçe](RELEASE-NOTES-v0.1.0-beta.6.tr.md)

> **Published** on 2026-12-23 (UTC): release commit `5432fb6eb`, GitHub pre-release at 17:16:30Z, download portal at about 17:22Z (public check 27/27).

**Mail is scanned for viruses, and every mail program finds the same folders.**
Where the mail server and ClamAV are both installed, every message is
scanned with its attachments; there is nothing to switch on. Every mailbox
has Drafts, Sent, Junk and Trash from the start, existing mailboxes too. On
Debian 13 and Ubuntu 26.04, SpamAssassin now really scores mail. It carries
CelikDBManager v0.1.0-beta.6. The panel's database layout does not change
(schema 86). **Only the owner updates installed panels, from the panel's own
update screen.**

## Installed like beta.5

- **This version is installed on a newly installed server** with the
  installation command, or by the owner from the update screen of a server
  that runs beta.5.
- **A server set up by a version before alpha.169 is still not updated to
  this one** once websites were made on it; the update is refused before
  anything starts, as with beta.5.

## What this release gives

### Mail scanned for viruses

- **What is scanned:** every message coming in, going out and between the
  mailboxes of the server, attachments included.
- **What happens to a message with a virus:**
  - from outside, or sent with a mailbox's password by a mail program or a
    website: the server refuses it, and the sending side is told so;
  - made by the server itself, such as an automatic reply: it is dropped and
    delivered to nobody, no notice is sent, and "Did a message arrive?"
    shows it as dropped.
- **The antivirus never stops mail.** When ClamAV is stopped or does not
  answer, mail is delivered unscanned, after a wait of about ten seconds at
  most. Scanning resumes by itself once ClamAV answers again.
- **Where you see it:** the line at the top of the mail server's page
  (Components, Postfix, Manage) says whether mail is scanned and, when it is
  not, why, with the one button that helps: "Install ClamAV", "Connect",
  "Start" or "Restart". When the scan is interrupted, "Problems now" says so
  too.
- **A new mail server gets ClamAV with it** when the server has 4 GB of
  memory or more. With less it is offered but not ticked, because ClamAV
  uses about 1.1 GB. If ClamAV cannot be installed, the mail setup still
  completes and the mail server's page offers it again.
- **On a server with less than 8 GB of memory,** the panel keeps ClamAV from
  using twice its memory while its virus signatures are renewed. A value you
  wrote yourself is kept.
- **To switch the scan off for good,** run on the server:
  `sudo systemctl disable --now celikpanel-virus-scan@smtp celikpanel-virus-scan@local`.
  The panel leaves it off, also after an update, and says so on the mail
  server's page; "Connect" there switches it on again.
- **Removing ClamAV** in Components takes mail off it first. If a filter line
  you wrote in Postfix yourself uses ClamAV, the removal is refused before
  anything changes, and the line is named.
- **While mail is scanned, only root and the group `clamav` can ask ClamAV.**
  A program of your own that asks it needs that group.

### The same folders in every mail program

- **Every mailbox has Drafts, Sent, Junk and Trash from the start,**
  each marked for its purpose. A mail program that reads these marks uses
  these folders instead of making its own in its own language.
- **Existing mailboxes have them too,** after the update. No message and no
  existing folder is changed.
- **Older double folders are neither merged nor deleted,** for example a
  "Sent Items" beside "Sent". You may delete an empty one. If there is mail
  in it, move the mail first, then delete the folder.

### The database tool

CelikDBManager v0.1.0-beta.6 takes the place of v0.1.0-beta.4:

- **Views, functions, procedures and a table's triggers** are read, made,
  changed and dropped on the screens. You see the exact statements before
  they run.
- **The rows of a PostgreSQL materialized view** can be read, sorted and
  filtered.
- **Changes you have not run are not lost without a question** when you
  close a tab or the connection, or go back to the panel.
- **Correction:** when a time limit or a stop fell into the last moment of a
  change, the tool said that nothing was changed, though the change could
  have been made. It now says what the database answered, or that the result
  is not known.

### Corrections

- **SpamAssassin did not score mail on Debian 13 and Ubuntu 26.04.** The panel
  did not find its filter there, so mail passed it by. Now mail is really
  scored: a message that scores as spam arrives marked, by default wrapped
  in SpamAssassin's report; its subject is marked too where you set that.
  Servers with Rspamd were not affected.
- **SpamAssassin's rules are renewed every day.** The system's package leaves
  this switched off, and with the rules it brings, ordinary mail could get
  about 3 points too many. The panel switches the package's own daily renewal
  on once, when it connects SpamAssassin to mail. If you switch it off, it
  stays off. Ubuntu 22.04's package has no such renewal.
- **An update is no longer blocked by a program a package left running.**
  SpamAssassin's package starts one while the panel installs it, and every
  later update was refused with nothing changed. The update now moves such a
  program aside, still running, and goes on. If it is not certain that the
  program was left behind, the update is refused as before, and the screen
  says what to do.
- **Mail is signed after the filters, no longer before.** When a spam filter
  changed a message on its way out, its DKIM signature no longer matched.
- **The installer's link to the supported systems** opens the page in the
  language of the message.

## What the update does by itself

- **On a server that already has mail and a running ClamAV,** the panel
  installs one small package from the system's own package sources,
  `clamav-milter`, and connects mail to ClamAV. It starts about two minutes
  after the panel does. ClamAV is restarted once; until it answers again,
  mail passes unscanned.
- **A server without an antivirus gets none.** The mail server's page offers
  it.
- **On a server with SpamAssassin** scoring starts when the panel starts
  after the update, and the daily renewal of its rules is switched on.
- **The four folders** are added to the mail server's settings, and the mail
  server is reloaded.
- **Settings you arranged yourself are kept:** Postfix filter lists with an
  entry of your own, and the panel's Dovecot file
  (`/etc/dovecot/conf.d/99-celikpanel.conf`) if you edited it. The panel then
  does not know whether mail is scanned and says so, or the four folders are
  not added.
- **The database tool is replaced.** A tool that is off stays off, and a tool
  that is on stays on.

## What this release does not change

- **Hosted workloads, DNS, mail, databases, scheduled jobs and certificate
  renewal run without the panel, as before;** the virus scan does too.
- **The panel's database layout, user names, licences and rights stay as they
  are.** So do mailbox sizes, forwarders and the setting of the search inside
  messages.
- **Who may open the database tool,** for how long, and its port (1925).

## Going back to beta.5

- **A completed update is not taken back.** The panel offers no way back, and
  the release's `rollback.sh` refuses a completed update before it stops
  anything. A server returns to beta.5 only by restoring a snapshot or backup
  of the whole server taken before the update.
- **If an update fails and the server puts beta.5 back by itself,** beta.5 may
  take this version's list of mail filters for your own and leave it as it
  is. To hand the list back to the panel, run
  `sudo postconf -X smtpd_milters non_smtpd_milters`, then
  `sudo systemctl restart celikpanel-panel`. This was not tried on a server.

## Known limits

- **The known limits of the earlier betas remain;** they are listed in the
  notes of [beta.1](RELEASE-NOTES-v0.1.0-beta.1.md#known-limits),
  [beta.3](RELEASE-NOTES-v0.1.0-beta.3.md#known-limits),
  [beta.4](RELEASE-NOTES-v0.1.0-beta.4.md#known-limits) and
  [beta.5](RELEASE-NOTES-v0.1.0-beta.5.md#known-limits).
- **Messages over 25 MB pass unscanned,** and the inside of a
  password-protected archive cannot be scanned.
- **In the first seconds after ClamAV restarts** a message can pass
  unscanned. Until ClamAV's first virus signatures are downloaded, all mail
  does.
- **Mailboxes are not part of the panel's backups.** A site's backup holds
  its files and its databases, not its mail. The server's own snapshot or
  another copy of the mail protects it.
- **Arch Linux is experimental:** this release was not tried on it.

## Checked by tests

The virus scan was tried with the real packages in containers, on Ubuntu 26.04
and, for its main steps, on Debian 13: clean mail passes, the harmless EICAR
test virus is refused or dropped, a stopped or hanging ClamAV lets mail pass, a
scan switched off by hand stays off, and removing ClamAV leaves nothing
behind. SpamAssassin's scoring was seen on both systems. The database tool was
opened through the panel's own door with MariaDB. The folders' settings have
tests for both generations of Dovecot.

## Checked on real systems

Checked on December 23, 2026 on two Ubuntu 26.04 servers with 4 GB of memory.
This release was not checked on a Debian 13 server.

- **New installation:** the first setup offered ClamAV already chosen and
  finished with mail being scanned. The harmless EICAR test virus was refused
  on port 25 and when sent with a mailbox's password; clean mail arrived. With
  ClamAV stopped, switched off by hand, or being removed, mail kept arriving.
  SpamAssassin marked a test spam message. New mailboxes had the four folders,
  and Turkish webmail used them. The database tool changed a row in a MariaDB
  and in a PostgreSQL database.
- **Update from beta.5, from the panel's update screen:** it finished in under
  two and a half minutes. A website, webmail, mail and DNS, asked once a
  second, answered throughout, and every message sent meanwhile arrived. The
  panel then connected mail to ClamAV by itself, and EICAR was refused.
  SpamAssassin began to score mail and renewed its rules. A mailbox from
  beta.5 got the four folders; its messages and its own folders were
  unchanged.
- **Corrected by this check:** the first attempt at this update was refused,
  with nothing changed, because a helper program of SpamAssassin's package was
  still running. The update now goes on in this case.
