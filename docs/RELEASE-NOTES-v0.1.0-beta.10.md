# v0.1.0-beta.10

[Türkçe](RELEASE-NOTES-v0.1.0-beta.10.tr.md)

> **Published** on 2026-12-25 (UTC): release commit `369986718`, GitHub pre-release at 00:08:04Z, download portal at about 00:12Z (public check 27/27).

**This is a correction release, with one new switch.** A domain that has
subdomains is not deleted until they are, mail waits for the virus scan while
ClamAV renews its signatures, limits on outgoing mail that you turned on count
as soon as their limiter is installed, and every mailbox has an Archive folder.
New: a website's program may have the files it receives checked for viruses.
The panel's database layout changes (schema 90 to 91). **Only the owner updates
installed panels, from the panel's own update screen.**

## Installed like beta.9

- **This version is installed on a newly installed server** with the
  installation command, or by the owner from the update screen of a server
  that runs beta.9.
- **A server set up by a version before alpha.169 is still not updated to
  this one** once websites were made on it; the update is refused before
  anything starts, as with beta.9.
- **The window during the update stays until the update has ended.** beta.9's
  notes said that the update to beta.9 still showed the old window; for an
  update that starts from beta.9 this no longer holds.

## What this release gives

### Uploaded files checked for viruses

For a program that takes files from visitors, on a server with ClamAV:

- **A switch on the program's page:** "This program may have uploaded files
  checked for viruses". It is off until somebody turns it on and presses Save.
  The website's own customer can do it; no command on the server is needed.
  A running program is restarted by the save.
- **The program asks and the program decides.** It sends the file to the
  scanner and gets the answer; what happens to a file with a virus is the
  program's own matter. The switch alone does not scan a website's files.
- **For the program's developer:** the address stands in the variable
  `CLAMD_SOCKET`; a value you set yourself stays. It speaks the clamd protocol
  with `PING`, `VERSION` and `INSTREAM`, for files up to 25 MB. An answer that
  ends in `ERROR`, or no connection, means that the file was **not checked**.
- **Without a scanner the program works normally.** The page says that the
  scanner is missing, starting or stopped, and what to do. Once the
  administrator installs ClamAV, nothing needs to be saved again.
- **It works without the panel.** The way to the scanner is a small service of
  its own, `celikpanel-virus-door`. The guide shows how to look at it, how to
  switch it off for good, and how a program outside the panel can use it.
- **Do not add a website's account to the group `clamav`** for this.
  beta.6's notes said that a program of your own needs that group; the switch,
  or the guide's way for a program outside the panel, takes its place.

### Corrections

- **A domain that has subdomains is not deleted** until they are deleted. The
  screen names them, says why and leads to them. Until now the subdomains
  stopped working and the deletion never ended. When you pick several domains
  at once, the subdomains are deleted first. A deletion like that begun with an
  earlier version says what it waits for, and goes on by itself once the
  subdomain is deleted.
- **Limits on outgoing mail that you turned on count as soon as the limiter is
  installed,** not minutes later. Until then the page says that the limits are being applied,
  and it changes by itself.
- **Mail waits for the virus scan while ClamAV renews its signatures.** Until
  now mail was delivered unscanned after ten seconds without an answer, and a
  renewal can take longer than that, as can a large attachment. Now it waits up
  to four minutes, though usually less than one. The antivirus still never
  stops mail: after that time, or when ClamAV is stopped, mail is delivered
  unscanned.
- **Every mailbox has an Archive folder,** beside Drafts, Sent, Junk and Trash
  and marked for its purpose, so that a mail program's archive button can use
  it. Existing mailboxes get it after the update. No message and no existing
  folder is changed.
- **On a domain's mail page** "Create address" and "Copy mail from another
  server…" stand in one row above the list.
- **The subject of an alert letter** no longer ends in the middle of a word.
- **The audit log** says a plan's rights and limits in words, no longer
  "[object Object]".
- **The first setup in Spanish and German** no longer says that something is
  installed when it is still to be installed.
- **A letter about a limit** tells a reseller to ask the server's
  administrator, not "the provider".
- **The security page** shows the sources of automatic updates in words, with
  the server's own system and release.

## What the update does by itself

- **It adds one empty table** for the new switch. It is off for every website.
- **It adds the Archive folder** to the mail server's settings.
- **It changes no website, message, DNS record, plan or account.**

## What this release does not change

- **Hosted workloads, DNS, mail, databases, scheduled jobs and certificate
  renewal run without the panel, as before.**
- **Existing data stays.** Accounts, rights, passwords and sign-in are as they
  were. Mail is scanned for viruses as before.

## Going back to beta.9

**A completed update is not taken back.** The panel offers no way back, and the
release's `rollback.sh` refuses a completed update before it stops anything. A
server returns to beta.9 only by restoring a snapshot or backup of the whole
server taken before the update.

## Known limits

- **The known limits of the earlier betas remain;** they are listed in the
  notes of [beta.1](RELEASE-NOTES-v0.1.0-beta.1.md#known-limits),
  [beta.3](RELEASE-NOTES-v0.1.0-beta.3.md#known-limits),
  [beta.4](RELEASE-NOTES-v0.1.0-beta.4.md#known-limits),
  [beta.5](RELEASE-NOTES-v0.1.0-beta.5.md#known-limits),
  [beta.6](RELEASE-NOTES-v0.1.0-beta.6.md#known-limits),
  [beta.7](RELEASE-NOTES-v0.1.0-beta.7.md#known-limits),
  [beta.8](RELEASE-NOTES-v0.1.0-beta.8.md#known-limits) and
  [beta.9](RELEASE-NOTES-v0.1.0-beta.9.md#known-limits).
- **The virus switch counts for everything that runs with the website's
  account:** its program, its PHP and its scheduled tasks. The page says so.
- **One file at a time is scanned for each website,** and two can be sent. Others
  wait their turn for a short while; a program that sends many at once gets an
  error for some of them and has to ask again. All websites together have one
  scan for every two processors of the server, at least one and four at most.
- **Some ClamAV libraries do not fit:** the program has to send the file itself
  (`INSTREAM`); a library that sends only the file's path is refused.
- **Where mail is not scanned,** for example on a server without a mail server,
  the settings of ClamAV's own package say who may ask it. The switch does not
  narrow them.
- **Additional users of an account do not see the switch,** and neither does a
  Node.js app that still runs outside the website's own limits.
- **A website's backup does not hold the switch.** Restoring one leaves it as
  it stands.
- **While ClamAV renews its signatures,** sending a message can take longer, and
  a mail program that waits less than that may say that sending failed.
- **On a slow or very busy server** adding or deleting a domain can end with
  "internal error" when the server's DNS did not answer the check in time.
  Look at the list of domains and try again.
- **An archive folder of another name,** made earlier by a mail program, is
  neither merged nor deleted.
- **A Dovecot settings file of the panel's that you changed by hand** stays as
  you wrote it and does not get the Archive folder.
- **Arch Linux is experimental:** this release was not tried on it.

## Checked by tests

The virus switch was tried with automated tests: every command but the three is
refused before the scanner, only a listed account passes, and the limits on
size, time and connections hold. The new table was tried with automated tests on
a filled database. Automated tests also try to delete a domain that has
subdomains, one at a time and several at once, follow the limits on outgoing
mail after the limiter's installation, and check that an earlier release's mail
settings are recognised and brought to the new ones.

## Checked on real systems

Ubuntu 26.04, one server with two processors:

- An update from beta.9 to a build of this version, started on the update
  screen: mail, website and DNS were asked once a second and answered every
  time; accounts, mailboxes and messages were the same afterwards. Its last
  corrections were then installed the same way.
- While ClamAV renewed its signatures and four websites had large files scanned,
  all 27 mails with a test virus were refused and all 27 clean mails arrived
  once. Mail waited up to 77 seconds.
- With ClamAV stopped or removed, mail arrived within seconds, unscanned.
- A program allowed to use the virus scanner got its answers, also with the
  panel stopped; one without permission was refused.
- A domain with a subdomain was not deleted and nothing on the server changed;
  after the subdomain was deleted, the domain could be deleted. After a restart
  of the server everything came back.
- Ubuntu 26.04 only; this release was not tried on Debian.
