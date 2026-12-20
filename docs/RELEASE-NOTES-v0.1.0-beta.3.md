# v0.1.0-beta.3

[Türkçe](RELEASE-NOTES-v0.1.0-beta.3.tr.md)

> **Published** on 2026-12-20 (UTC): release commit `425b5fbec`, GitHub pre-release at 00:44:36Z, download portal at about 00:51Z (public check 27/27).

**The first setup asks which mail server to use, and a site no longer sees a second web or mail server's folders.**
On a server where Exim is installed, the first setup now asks which mail
server the server should use. A domain can be added as a forwarding, a
larger message size no longer stops mail delivery, an account's user name
can be changed, and Components lists only what can be installed on this
server. The panel's database layout changes (schema 82 to 83). It carries
CelikDBManager v0.1.0-beta.4. **Only the owner updates installed panels,
from the panel's own update screen.**

## Installed like beta.2

- **This version is installed on a newly installed server** with the
  installation command, or by the owner from the update screen of a server
  that runs beta.2.
- **A server set up by a version before alpha.169 is still not updated to
  this one** once websites were made on it; the update is refused before
  anything starts, as with beta.2.

## What this release gives

### The mail server in the first setup

- **On a server where Exim is installed,** whether it came with the system
  or was installed with `apt-get install exim4` (Debian 13 and Ubuntu
  26.04), the first setup no longer leaves Email closed without a way
  forward. It asks which mail server this server should use, and recommends
  Postfix.
- **"Remove Exim…" opens the panel's own confirmation first.** It lists
  every package the removal deletes, as the package manager itself lists
  them: Exim's own packages (`exim4` among them), bsd-mailx (it gives the
  terminal its `mail` command and needs a mail server), and the packages that
  were installed only for them and that nothing else uses. It says that the
  files you added under `/etc/exim4` are first copied to a folder under
  `/var/backups/celikpanel/kept` that only root can read, and that the system
  account Debian-exim stays.
- **Nothing is removed without your confirmation, and a removal never
  installs anything.** If the package manager would take a package the
  window did not list, or the list changed after the window showed it, the
  removal stops with nothing changed and says what to do.
- **When another installed program needs a mail server** (logwatch, for
  example), removing Exim would make the package manager install another
  mail server in its place. CelikPanel then refuses with nothing changed,
  names that program and what would be installed, and gives the command
  that removes the program. If you do not need it, remove it in a terminal
  and press "Remove Exim…" again; or keep Exim.
- **Mail waiting in Exim's queue is not deleted.** It is never delivered;
  its files stay in `/var/spool/exim4` until you delete them, and the window
  says how many messages wait.
- **The steps are shown while they run,** and the end is said plainly:
  removed; removed, but a later step failed, with what to check; refused with
  nothing changed; or not known yet, and then the page keeps checking and
  sends nothing a second time.
- **Once Exim is gone, Email is chosen** and the setup sets it up with
  Postfix.
- **"Keep Exim" leaves Exim exactly as it is.** It stays yours to manage, and
  CelikPanel sets up no e-mail on this server. The command to remove Exim
  yourself in a terminal is under the question; the page notices by itself
  when Exim is gone.

### When the first setup cannot confirm a step

- **When the first setup stops because CelikPanel could not confirm the
  result of the mail encryption settings** (seen at the webmail step), the
  screen now says what is true: nothing needs to be checked or repaired on
  the server; choose "Review a revised plan" and start the setup again;
  finished work is kept and the step is applied once more. Before, it told
  the administrator to check and fix a reason on the server that is not
  there. The internal line stays under Technical details. Components and a
  mail profile's last attempt say the same.

### Adding a domain

- **Add domain offers Forwarding,** beside Website and DNS only. Give the
  target address, starting with `http://` or `https://`, and 301 (chosen by
  default) or 302: the domain sends its visitors there from the first
  moment, with the rest of the path and the query kept. The form's button
  stays closed until the address starts with `http://` or `https://`, and
  the server checks the address as the Site section does. Like a website, a
  forwarding needs a web server, and the certificate question stays.

### Mail

- **A larger message size no longer stops mail delivery.** Postfix does not
  deliver to mailboxes when the largest message may be bigger than the
  largest mailbox file it may write. Before, saving a larger size on the
  Postfix page left incoming mail waiting in the queue. Saving a size now
  raises that file limit in the same step, and the screen and the change
  history say which limit was raised, from what to what. A limit of 0 (no
  limit), or one that is already large enough, stays as it is; no limit is
  lowered.
- **When delivery is stopped for this reason, the Postfix page says so at
  the top,** above the queue, with the button "Fix mail delivery", and
  Problems now lists it as critical. The fix raises only that file limit;
  Postfix then delivers the waiting mail by itself within about a minute.
  Where the message size has no limit, the file limit gets none either, and
  the screen and the change history say "no limit".
- **A file limit in `/etc/postfix/main.cf` that Postfix does not accept as a
  whole number** is named on the Postfix page, for the server's owner to
  correct on the server; the page says how.
- **A message larger than the mailbox quota plus Dovecot's allowance is
  refused while the sender is still connected,** when the sending server
  announces its size, and nothing is stored. The allowance is Dovecot's own
  `quota_storage_grace`, 10 MB by default. Before, on Debian 13 and Ubuntu
  26.04, such a message was accepted and stored past the mailbox's limit. A
  smaller message that goes over the quota is still accepted, and the
  mailbox then stands above its quota; mail after it is refused.
- **An Exim that came with the system, which CelikPanel neither installed
  nor runs, is no longer listed under Problems now as a stopped service.**
- **After Exim was swapped for a Postfix installed by hand, or removed with
  its settings left behind,** what it left no longer reads as an installed,
  stopped Exim, and Postfix's row no longer says that its place is taken.

### User names

- **An account's user name can be changed.** On My account, the new "User
  name" card changes your own name once you enter your current password;
  this browser stays signed in, and every other sign-in of your account
  ends. On Users, an administrator changes the name of any account that is
  not an administrator, and a reseller the names of its own customers, with
  no password asked; every sign-in of that account ends, "Log in as"
  sessions included.
- **Only the name changes.** Subscriptions, sites, rights and the change
  history stay with the account, and the change history gets one line with
  the old and the new name. The new name follows the rule for a new account,
  and a name another account uses is refused.
- **The server's command that creates an administrator no longer turns
  another account into one.** When the name it is given belongs to a
  customer or a reseller, it refuses and changes nothing; before, it made
  that account an administrator with the given password.
- **A subscription transfer request keeps the receiver's name as the
  customer typed it.** The window that approves it shows that text, and the
  approver chooses the receiving account.

### Components

- **Components lists only what can be installed on this server, or is
  installed.** A row that could never be installed here (Apache, Exim,
  phpMyAdmin, phpPgAdmin, or a program with no package for this system) is
  no longer shown with a grey badge. The first setup's list of components
  follows the same rule. A row closed by a conflict or a missing requirement
  stays and says what is in the way.
- **An installed program that CelikPanel does not manage keeps its row**
  (an Exim that came with the system, an Apache you installed yourself). The
  row says that CelikPanel does not manage it, which programs cannot be
  installed while it is there, and that its Uninstall button removes it. It
  offers Start, Stop, Restart, Manage and Uninstall; removing it stays your
  own action. An installed phpMyAdmin or phpPgAdmin keeps its row and its
  removal as before.
- **A package you put on hold counts as installed** (Debian and Ubuntu).
  Before, Components offered Install over a working program on hold, and a
  removal said that it was not installed.

### The database tool

- **CelikDBManager v0.1.0-beta.4:** a database or schema with nothing in it
  shows its groups with 0, and its tables' row has a "New table" button that
  opens the table designer. After the update, Open opens the new version.

### What one site can see

- **A site's own code no longer sees the folders of a second web server or a
  second mail server.** Its PHP, programs and scheduled tasks cannot list or
  read `/etc/apache2`, `/etc/httpd`, `/etc/exim4`, `/etc/exim`, `/etc/mail`,
  `/var/spool/exim4`, `/var/spool/exim` or `/var/lib/exim4`. Nothing a site
  may use lives there: a site sends mail over SMTP with a mailbox's login.

### Small corrections

- **Before sign-in the browser loads less of the panel:** the pages behind
  the sign-in are fetched after it. If that load fails, the page says so in
  place, with Retry.
- **Problems now describes a site service changed by hand correctly:** it
  says that CelikPanel left the service as it is, without this release's
  list of hidden folders. Before, it said that the service did not hide
  other customers' processes and accounts, which was not so.
- **A ready bundle with one component left says "Install 1 component".**

## What the update does by itself

- **The panel's database layout changes** (schema 82 to 83): the list of the
  files the panel writes for sites is built again so that it can also hold a
  site file for Apache. Every row is kept as it is.
- **About three minutes after the panel starts, once the server is quiet,
  every site's services are brought to the new list of hidden folders.**
  Each site service that runs (a program, a Python app, a service app, a
  Node.js site, a site's own PHP service) is written again and restarted
  once, one after another: about 1 second for a program and 1 to 5 seconds
  for a site's PHP service, as measured. A service that is stopped stays
  stopped and gets the list at its next start. Scheduled tasks get it from
  their next run.
- **A site service you changed by hand is left exactly as it is** and named
  under Problems now. A service that does not run again after its restart is
  named there, for the administrator, until it runs.
- **While that round runs, a change you start that needs the server's
  services** (an install in Components, for example) is refused as busy;
  start it again once the round has ended.
- **Dovecot's quota setting is written again where it is CelikPanel's own,
  unchanged file,** so that a message larger than the mailbox quota plus
  Dovecot's allowance is refused, and Dovecot is reloaded, not restarted.
  This happens when the panel starts, and so at the update. A file you
  changed is kept, and the panel names it.
- **The carried CelikDBManager is replaced by v0.1.0-beta.4.** A tool that
  is off stays off, and a tool that is on stays on.

## What an update does NOT do

- **It turns nothing on or off, and it removes no program, Exim included.**
- **It changes no mail server.** The question about Exim is asked only in a
  first setup.
- **It changes no Postfix limit.** A limit is raised only when a message
  size is saved or "Fix mail delivery" is pressed.
- **It changes no user name, no licence and no right.**

## In the code, not offered in this release

- **CelikPanel can now write a site's files for Apache (static and PHP
  sites) and can install, run and remove Exim as a service.** Neither is
  offered in Components in this release, so nothing installs them from the
  panel. A server on Nginx and Postfix behaves as before, apart from what
  these notes say.

## What this release does not change

- **Hosted workloads, DNS, mail, databases, scheduled jobs and certificate
  renewal run without the panel, as before.**
- **No right changes.** Changing another account's user name follows the
  rule for resetting its password: an administrator for accounts that are
  not administrators, a reseller for its own customers.
- **How the database tool works:** its port (1925), its units on the server,
  its sandbox, and who may open it and for how long, as in beta.2.
- **A configuration file the server's owner changed is kept,** and the panel
  says so.

## Going back to beta.2

- **A completed update is not taken back.** The panel offers no way back,
  and the release's `rollback.sh` refuses a completed update before it stops
  anything. beta.2 does not open the panel's database in this release's
  layout (schema 83). A server returns to beta.2 only by restoring a
  snapshot or backup of the whole server taken before the update.

## Known limits

- **The known limits of beta.1 remain;** they are listed in
  [its notes](RELEASE-NOTES-v0.1.0-beta.1.md#known-limits).
- **If the first setup stops at a step because CelikPanel could not confirm
  that step's result,** nothing needs repair on the server: choose "Review a
  revised plan" and start setup again; finished work is kept. This was seen
  once, at the webmail step. The cause itself is corrected in a later
  release.
- **On a server whose Postfix recipient restrictions were not written by
  its owner,** as on a new server after the first setup, the Postfix page
  shows the block-list (DNSBL) setting as locked and says that they were
  written by hand; beta.2 does the same. Message size and the rate limit
  can still be saved there. A block list is added by editing
  `smtpd_recipient_restrictions` in `/etc/postfix/main.cf`, as the page
  says.
- **If you install Apache or Exim yourself on the server,** a site service
  that was already running sees their folders until its next start.
- **Site services are restarted one after another after the update,** not
  all at once, so on a server with very many sites the round takes as long
  as all those restarts together. If the panel stops waiting for it (after
  about twenty minutes), the round still finishes on the server, and what it
  could not confirm is finished at a later check by itself.
- **A DNS server package you put on hold** (bind9 or pdns-server) makes the
  panel's DNS server steps refuse before anything changes, and the refusal
  does not say that the hold is the reason.
- **A package whose installation did not finish reads as not installed.**
- **A message whose size the sending server does not announce in advance**
  is not refused this way: it can still be stored past the mailbox's limit.
- **A file limit set for one Postfix service only** (in
  `/etc/postfix/master.cf`) is not read; the panel reads
  `/etc/postfix/main.cf`.
- **Arch Linux is experimental:** this release was not tried on it.

## Checked by tests

Every change carries its own tests on Linux: the first setup's mail question
and the removal of Exim with each of its endings, a removal that would
install a package included; the sentence for a step whose result could not
be confirmed; forwarding when a domain is added, with every address the
server refuses; the mailbox file limits and their fix; the quota answer in
both forms of Dovecot's settings; renaming an account and its refusals; the
rule of what Components lists; a package on hold; the frozen hidden-folder
lists of the published releases, and units written by beta.1 and beta.2
brought to the new list; the layout step, with every row kept. The change
to what one site can see was approved by two independent reviews.

## Checked on real systems

On 19 December 2026, on new virtual machines with Debian 13 and Ubuntu
26.04 (2 GB of memory), in a real browser and the owner's way: the
installation command, the first setup on the screen, and the update from
the panel's own update screen. The lab's own licence, certificate authority
and mail sink stood in for the real ones.

On Ubuntu 26.04, a complete beta.2 server (its own DNS with PowerDNS, mail,
PostgreSQL with the database tool, two customers with PHP, static and
Node.js sites, a mailbox and a scheduled task) was updated to this release.
About three minutes after the panel started, the sites' services took the
new hidden folders by themselves: the one PHP site restarted answered 502
for under a second, and the other sites answered throughout. A site program
the owner had stopped stayed stopped; a site service changed by hand was
left as it was and named under Problems now. The database tool opened a
database made on beta.2, and "New table" made a table in an empty one. A
larger message size raised the mailbox file limit with it, and a 57 MB
message was delivered. A customer changed his user name and kept his site,
mail, database and task. A package on hold showed as installed.

On Debian 13, a server that came with Exim, with one message waiting in its
queue, was installed with beta.2 and its first setup left unfinished. It was
updated from "Check for updates" under "Access and recovery" at the bottom
of the setup page. The setup then asked which mail server to use. Cancel
changed nothing; on confirmation, Exim went with exactly the packages the
window listed, its settings were copied to the kept folder, and the waiting
message's files stayed. The setup was then started with Postfix: its first
start stopped once at the webmail step, with the sentence this release
replaces, and the second start finished it. A customer's PHP site, signed
mail and the database tool worked, and the site's own PHP could not list
the hidden folders.

After that check three corrections joined: forwarding when a domain is
added and Exim's removal for the usual install, each checked by itself in a
real browser on both systems, and the sentence for a step whose result could
not be confirmed, checked by tests. The finished release was then installed
once more as an update over beta.2 on both systems, where a forwarding
domain was added.

Not checked: a change started during the round of restarts (it lasted about
four seconds); a server with very many sites; the refusal of Exim's removal
on Debian (seen on Ubuntu); the new setup sentence in a browser; forwarding
added by a reseller or a customer; mail to and from the internet; a licence
from the licence service and a certificate from a public authority; Arch
Linux, which is experimental and was not part of the check.
