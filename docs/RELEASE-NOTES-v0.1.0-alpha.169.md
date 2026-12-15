# v0.1.0-alpha.169

[Türkçe](RELEASE-NOTES-v0.1.0-alpha.169.tr.md)

> **Published** on 2026-12-15 (UTC): release commit `406e82f0d`, GitHub pre-release at 09:48:48Z, download portal at about 09:52Z (public check 27/27).

**A release for newly installed servers: the database tool can be turned on
and opened, Applications is its own section, and a site's folder is named
after its domain.** The server's administrator can turn on the database tool
that comes inside every release; each database then has an Open button. A
new server's first setup that installs MariaDB or PostgreSQL turns it on. A
site's folder on the server is `/var/www/celikpanel/sites/<domain>`, and
file access shows the site under its domain's name. The panel's database layout does not change (it stays
schema 82). **Only the owner updates installed panels, from the panel's own
update screen.**

## Installed on a newly installed server

- **This version is installed on a newly installed server,** with the
  installation command.
- **A server set up by an earlier version is not updated to this one** once
  websites were made on it, even after they were deleted. The update is
  refused before anything starts, and the installed version, its services and
  its websites go on running as before. Such a server is installed anew.
  Started on such a server, the installation command changes nothing either:
  it says that CelikPanel is already installed. The earlier version's own
  update screen shows the stop without its reason; the reason is in the
  server's log.
- Nothing in this release converts or moves a folder, a path or a setting of
  an earlier version.

## What this release gives

### The database tool: turn it on, then Open

- **The server's administrator turns the tool on** on Components (the entry
  "Database tool", with its version and On or Off) or from a subscription's
  Databases section. A progress window follows the work. Turn off asks first
  and says that an open tool window stops working: it keeps its last page,
  and its next request gets no answer.
- **Each database has an Open button.** It opens the tool in a new browser
  tab, already signed in as that database's user. When a database cannot be
  opened, one sentence says why and who acts; the fix sits beside it when the
  reader can make it.
- **When the tool's answer to a request does not come back** after the
  request reached the tool, the tool's window says that it is not known
  whether the request was done, and to look at the result in the database
  before sending it again. When the request certainly did not reach the tool,
  it says that nothing was done and to try again in a moment.
- **A database user whose password the panel does not keep** gets "Enter
  current password": the panel asks the database whether the password is
  right, and keeps it only when the database accepts it. Nothing changes on
  the database server. A wrong password says so; too many tries are refused
  for a while. "Set a new password" stays beside it.
- **Port 1925** is let in by CelikPanel's firewall only when a person turns
  the tool on, or presses "Let port 1925 in" on the administrator's note. The
  panel takes it out by itself only when the tool's door is closed and 1925
  is the only difference from CelikPanel's own rules; it never applies its
  rules over other changes the server's owner made to CelikPanel's firewall.
- **A new server's first setup** that installs MariaDB or PostgreSQL turns the
  tool on as its last step and says so on its ready screen. If turning it on
  fails, setup still finishes, and the ready screen says how to turn it on.
- **The two PHP database tools are no longer installed new.** On Components
  they read "Replaced by the database tool". Where one is already installed,
  it works as before, and the server's Databases page notes it, with a link to
  its entry on Components, where its removal is. Nothing removes it without
  the administrator's press.
- **Customers, resellers and team members:** in the database tool's buttons
  and notes, a customer or a reseller never sees a command, a file path, a
  firewall note or the administrator's buttons. A team member sees nothing of
  the tool.

### Applications is its own section

- **Applications comes right after Site** on every domain that has a website.
  On a PHP site it shows the application catalogue and the WordPress tools. On
  a site of another type it says that applications are installed on a PHP
  site, with a button to the site's type.
- **A site that already holds an application** shows that application with
  its actions, and says what to do to install another one.
- **A site created for static files and changed to PHP later** can receive
  WordPress or a catalogue application, as long as its public folder holds
  only CelikPanel's own welcome page.
- **The installer's refusals reach the screen in plain words:** the folder
  holds the site's own files, the folder could not be read, the download
  failed, the site is not a PHP site, there is no MariaDB server.
- **The Store's WordPress card** says whether the chosen subscription has it.

### The site's page

- **PHP settings:** the PHP version and the five limits stay in view; the
  other settings are under one "Advanced" line, closed at first.
- **Redirects and protected folders:** the list comes first, with one button
  that opens the form. A redirect's kind is said in words with its number.
- **Deleting a domain:** once the domain is confirmed removed from DNS, the
  window says that the server finishes the rest by itself. When an attempt
  to finish that rest fails, it is said as a failure, with the next attempt
  and who acts if it keeps failing.

### A site's folder and its file access

- **A site's folder is `/var/www/celikpanel/sites/<domain>`.** No screen shows
  a site or subscription number as a folder. Only the server's administrator
  reads a server path.
- **File access (SFTP, FTP and the command line)** shows the site under its
  domain's name: each account is closed into a root of its own, where the
  site's folder is `/<domain>`. SFTP of an account without the command line
  opens `/<domain>`. FTP, and SFTP of an account with the command line, open
  `/`, where `/<domain>` is the site's folder, beside the folders the command
  line needs when the account has it. The connection details say which.
- **Every step on a site first confirms that the folder is that site's own.**
  CelikPanel puts its own mark on a site's folder when it creates the site.
  A step that finds the folder missing, unmarked or marked for another site
  does nothing and says so; a step that waited (a backup, a restore, an
  install) reads the site again right before it acts. A domain deleted and
  added again by another customer never receives the earlier site's steps.
- **Deleting a site:** once the domain's mail is taken out, the website's part
  closes the site's sign-in before anything else, ends what still runs of its
  account, and removes the folder only after the account. While something is
  still being done for the site (a restore, an update, a scan), the deletion
  is refused and nothing changes. A site whose folder lacks CelikPanel's mark
  is not deleted; the administrator reads why and what to do.
- **Creating a site** is refused in plain words when the file system that
  holds the sites folder cannot keep CelikPanel's mark.
- **What an account keeps in its own file access root** (the command line's
  temporary folder) counts in its subscription's disk use.

### A site's other logins

- **The folders of a site's other FTP and SFTP logins are hidden from the
  site's programs, scheduled tasks, applications and PHP service.** A program
  of a site can no longer reach the folder given to one of its logins.
- **After a step that puts a new folder in place of the site's** (a restore,
  an application's install or removal, a site copy, an import), each of the
  site's other logins is connected to the new folder by itself, right after
  the step or within half a minute. Its open sessions end, and until then its
  line in the logins' list says that it is being connected again.

## What an update does NOT do

These hold for an update from this version to a later one:

- **It does not turn the database tool on.** The tool stays as the
  administrator left it.
- **It does not let port 1925 in.**
- **It removes nothing:** no PHP database tool, no site, no database and no
  file of the server's owner.

## What this release does not change

- **Hosted workloads, DNS, mail, databases, scheduled jobs and certificate
  renewal run without the panel, as before.**
- **No right changes.** A customer's and a reseller's rights are the same.

## Known limits

- **A tool page left open** is not told when the tool is turned off; its next
  request finds the port closed.
- **The panel reads the server owner's own settings for the database tool**
  on its three units and its slice in `/etc/systemd/system`,
  `/run/systemd/system` and their `.control` folders (where `systemctl
  set-property` writes), and, when a database is opened, in every file
  systemd itself reads for that database's instance. A setting placed
  elsewhere is read only then.
- **Disk use is measured by reading a site's folders at intervals;** it is
  not a file-system quota.
- **A disk figure follows a change at the next measurement,** not at once:
  files added or removed show in the figure, and in what uploads allow,
  after the next reading.
- **A folder with more entries than can be counted** is not in the disk
  figure. Where the subscription has a disk limit, uploads stay restricted
  until that folder is emptied.
- **The reasons in a subscription transfer's step list** are shown in English in every interface language.
- **An install that was cut**, or whose site's earlier folder changed while
  it ran, leaves its staging folder in the sites folder until the site is
  deleted. A finished install removes its own.
- **WordPress installed from Applications has no Remove in this version.**
  Its files can be deleted in the file manager and its database on the
  Databases page; the site's Applications section then still lists WordPress
  and installs no other application on that site. Deleting the domain removes
  the site and WordPress with it, and its databases too when that is chosen
  in the deletion window. A catalogue application has its own Remove in
  Applications.
- **A scheduled task that started while the logins' folder
  `/run/celikpanel-ftp` did not exist** (it is made again after a restart
  when a site's program or a login starts) does not hide a login made while
  that run still goes; its next run hides it.
- **When the logins' folder `/run/celikpanel-ftp` is replaced by a file or a
  link,** no sandboxed program of any site starts until the administrator
  removes it. The server's log says what to do; the panel's screens show the
  program as not starting, without a sentence of their own.
- **A few pages** (some mail settings, scheduled tasks, application removal)
  still answer a general error when the server's helper fails, without
  saying who acts.
- **When the last steps of a deletion meet a server that is busy with another
  change** (for example the system's own automatic update), the deletion's
  window can say that the result is not known, and the deletion then waits.
  The website and its files are already gone; “Retry this deletion” on the
  domain finishes it once that change is over.
- **A first setup of a single server that stopped and is continued with a
  revised plan** asks, at its DNS step, about a paired server that does not
  exist. “Use the name shown for the paired server” lets it continue, and the
  setup then finishes as usual.
- **On a server that takes only SSH keys for SFTP,** a site's file access
  page can show “SFTP uses the same user name and password and opens no
  command line.” under “File access (FTP and SFTP)”, beside “For SFTP this
  server takes only SSH keys.” in the connection details. The second one is
  the one that holds.
- **Arch Linux is experimental:** this release was not tried on it.

## Checked in the lab

Two runs on real systems, on 14 and 15 December 2026, with the build of this
release: two newly installed test servers, Debian 13 in English and Ubuntu
24.04 in Turkish, joined as a pair, and a third newly installed Debian 13
server set up as a single server. Installed with the owner's one command; a
new server's first setup with MariaDB or PostgreSQL turned the database tool
on, also when that setup had stopped once and was continued with a revised
plan. The tool was turned on and off from Components and from Databases and
opened in a new tab for MariaDB and PostgreSQL by the administrator, a
reseller and customers, each seeing and opening only their own databases,
while a team member saw nothing of the tool; a request that never reached
the tool was said as not done, and one whose answer was lost was said as not
known, without sending it again. Websites live in
`/var/www/celikpanel/sites/<domain>`; no screen and no
SFTP, FTP or SSH session showed a number; each file access account stayed
inside its own folder; a site's scheduled tasks could not reach its other
logins' folders; a deletion closed new sign-ins before its slower steps; a
site's other logins showed restored, installed or copied files within
seconds; a backup was restored; a subscription moved between customers;
WordPress and a catalogue application were installed and left no staging
folder. An update between two builds of this version went through on both
servers with every site answering throughout, and a broken update came back
by itself to the earlier one. An update from alpha.168 was refused and
changed nothing.

Not checked: a remote backup destination; Firefox and a browser's saved
password; the tool with the database server's own administrator account; the
reseller and team member in Turkish; a second PHP version on Debian 13;
renaming and archives in the file manager; the disk figure going down after
files are deleted; after their correction, two messages that are rarely met
(closing file access for an account whose temporary folder is very large,
and a subscription's transfer while the server's management service is
stopped); Arch Linux.
