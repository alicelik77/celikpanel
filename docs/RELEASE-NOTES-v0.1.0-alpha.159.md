# v0.1.0-alpha.159

[Türkçe](RELEASE-NOTES-v0.1.0-alpha.159.tr.md)

> **Published** on 2026-12-05 (UTC): release commit `dfa9bd5da`, GitHub pre-release at 22:27:51Z, download portal at about 22:32Z (public check 27/27).

**A clarity release: connection details stand in one block, and the
Programs tab says where a program's files go.** A site's FTP, SFTP and SSH
part and a database's card now begin with the details a program needs,
each ready to copy. The Programs tab, the file manager and the server's
messages say that a program's files go up over SFTP into a folder next to
`public_html`, never through the file manager. A few screens say more
plainly what is happening: a program's Environment window, a program that
has just been started, a database's connections from outside, a file too
large for the Upload button, and the PostgreSQL page with a cluster that
holds no database yet. No protection and no right changes. The panel's
database layout does not change. **Only the owner updates installed
panels, from the panel's own update screen.**

## Updating from alpha.158

1. Update from the panel's own update screen, as before.
2. **The panel's database layout does not change** (it stays schema 81).
   An update that fails before the new panel has started returns to
   alpha.158 by itself. A completed update is not taken back; see "Going
   back to alpha.158" below.
3. **Nothing needs to be done before the update.** Nobody is signed out. No
   site, web server, PHP service, database, FTP or SSH service or program
   is restarted or changed by the update (see "What to expect after
   updating").

## What this release gives

### A site's FTP, SFTP and SSH: the connection details in one block

On a site's Files → FTP, SFTP and SSH, one **Connection details** block
stands right under the title. The administrator, a reseller and a customer
see it, also while access is closed and when the reader cannot change the
access.

- **What it shows.** Its first line is the state: "Access is open." or
  "Access is closed. Open it below; you then connect with these details."
  Then the user name, the password's state, the SFTP server and port, the
  FTP server and port, and the start folder. Each value can be selected
  and has its own Copy button; where the browser does not allow copying,
  the value is selected and a line says to copy it by hand. Where the
  site's name does not reach the server yet, a line under the block gives
  the server's address to connect to instead. The block is only as wide
  as what it holds.
- **The password is never shown.** Its row says whether one is set: "Set.
  CelikPanel does not keep it and cannot show it; set a new one below if
  you lost it.", or that none is set and where to set it. A password the
  server holds locked while access is closed counts as set, because
  opening access unlocks it. Where the server takes only SSH keys for
  SFTP, the row says so.
- **Where FTP is not installed** on the server, the FTP row says "Not
  installed on this server; use SFTP." Nothing about FTP is then offered
  as a way to connect: no FTP server or port, no FTP step in the
  program's steps and no passive ports; the steps are SFTP's only. The
  administrator keeps the notice with its link to install FTP; a reseller
  and a customer read it in the block only.
- **The start folder** is the value that goes into the program. A short
  line under it says that this is the site's own folder, that the files
  the web server shows are in `public_html` inside it and a program
  site's program in `app/bin`, and that the folder above it (`/`) is
  closed, so "Permission denied" for `/` is expected. The program's step
  that sets the default remote directory says the same and that the step
  is needed.
- **The form below only changes things.** The password field names the
  account ("Password for …" or "New password for …"), and only one
  sentence about the password shows at a time.
- **The change list** ("The server will change this:"), shown before a
  change is saved, is now plain sentences in the panel's language, for
  example "SFTP is opened for … , closed into its own folder." A reseller
  and a customer read no path; the administrator also reads the file or
  service after each sentence. A new password being set is one sentence
  of the list; the password itself is never shown.
- **After access is opened,** the message reads "Access is open. Connect
  with the details at the top of this part.", and the page scrolls back to
  the block when it was out of view.
- **Where the command line (SSH) is not offered** on the server, a reseller
  and a customer read one quiet line in place of the warning box; the
  administrator keeps the notice with its install button.

### The same block on a database's card

A database's card in a domain's Databases section begins with its
connection details: the server, the port, the database, the user made
with the database, and the password's state ("Set when the database was
made; give a new one with New password under Users below."), each with
Copy. Where the database has more users, the user's row says that the
others are listed under Users. The way in from one's own computer (an SSH
tunnel for the administrator, the web tool in the panel for everyone
else) stays folded below, as before.

### The Programs tab says where a program's files go

The file manager's top level is the site's `public_html`, for every type
of site. A program's `app` folder lies next to it, out of the file
manager's reach. The Programs tab used to send people to the Files
section; a folder made there lands inside `public_html`, where visitors can
download what it holds.

- **Every upload sentence says SFTP (or SSH)** into `app/bin` (`app/src`
  for a Python app), next to `public_html`, and where the user name and
  server are: Connection details at the top of Files → FTP, SFTP and SSH.
- **The folder as the SFTP program shows it** (`/<the site's number>/app/bin`)
  is shown with a Copy button and a link to Files → FTP, SFTP and SSH, and
  with one warning: "Never put a program's files in public_html: what is
  there can be downloaded by visitors."
- **The permissions** the program needs are named: 755 or 750, executable
  by the site's account and not changeable by other accounts; setuid or
  setgid is refused.
- **Runtimes that compile code while they run.** Where a program is
  created, and beside a start failure of an uploaded program, the tab says
  that Node.js stops at start inside a program's protection and that other
  such runtimes (Java and similar) may too, because the protection forbids
  memory that is writable and executable at once. Node.js starts when it
  is told not to compile at run time (`--jitless`; it runs slower), or a
  Node.js application runs as a Node.js site (Site → Site type), which has
  no such restriction. Python apps are not concerned.
- **Setting a database up.** The tab says to run the program's own setup
  command once as a scheduled task (Advanced → Scheduled tasks), which runs
  as the site's account but without the program's Environment values, and
  to load an SQL file with Import in the Databases section.
- **Paths on the server are the administrator's.** Only the administrator
  reads the app folder's path on the server and the program's service
  name. A reseller and a customer read: "This program runs as a service of
  its own on the server, so it keeps running even while CelikPanel itself
  is not running."
- **The server's own messages** about a program's files, shown on the tab
  as "The server said: …", now say SFTP (or SSH) too.
- **When the app folder does not belong to the site's account,** the next
  step reads: "The server's administrator gives the app folder back to the
  site's account; the administrator sees the folder's path at the bottom of
  this page."

### The file manager names its top level and its limit

- The top level is named `public_html` instead of "~", with one line:
  "public_html is the site's public folder. The site's other folders (for
  example a program's app) are reached over SFTP."
- Before an upload it says: "The Upload button takes one file at a time,
  up to 10 MB. Larger files, many files and archives to unpack go up over
  SFTP (Files → FTP, SFTP and SSH)."
- **A file larger than 10 MB** is refused on the screen before it is read
  or sent: "This file is larger than the Upload button takes (10 MB), so it
  was not uploaded. Upload it over SFTP (Files → FTP, SFTP and SSH)." The
  panel refuses such a file the same way (`FILE_TOO_LARGE`) before its
  helper on the server is asked. Until now a file a little over 10 MB
  ended in a general server error, and a larger one in an answer about
  the file's name.

### A program's Environment window

- One compact row per value: the name, the value, Secret and remove on one
  line on a wide screen, one under the other on a narrow one. The value
  takes most of the row, and a row does not move when it becomes changed.
- **Paste several** takes `NAME=value` lines as in a `.env` file. Blank
  lines and lines starting with `#` are skipped, `export ` is dropped, and
  one pair of quotes around a value is removed. A name already in the list
  is replaced, unless its value is already the same, which the result
  counts apart; a row the text does not name stays as it is. A line that
  cannot be used is listed under the box with its line number and is not
  added; a name given twice uses the later line.
- A pasted value is ticked Secret by itself when its name contains
  PASSWORD, SECRET, TOKEN or KEY, or when the value is an address with a
  user and a password in it; it can be unticked before Save.
- The names that CelikPanel or the sandbox set, and that are therefore
  refused, are listed where such a name is typed or pasted. Nothing is
  saved until Save is pressed.

### A program that has just been started reads as starting

A program that runs but does not listen yet, read less than two minutes
after systemd started it, is shown as starting ("The program is starting;
CelikPanel is checking again."), not as a problem, and the tab reads again
every 4 seconds until the program listens or the two minutes have passed.
After that, "does not listen" stands as before. Reading starts nothing.

### A database's connections from outside say why they could not be read

When the part "Connections from outside" of a database's card cannot be
read, it says why and who acts: the server did not answer (CelikPanel
tries again by itself every 30 seconds), the database was not found for
this account (reload the page; if it stays, the provider acts), or the
server answered with an error, which is named. The list read last stays on
the screen, marked as possibly out of date, and offers no change. The part
recovers by itself, without a reload. For the server's administrator, the
panel's log names the database by its number and the step that failed.

### The PostgreSQL page with a cluster that holds no database yet

While a running PostgreSQL cluster held no database besides the system's
own, the PostgreSQL page read "CelikPanel could not read the PostgreSQL
clusters, so none are shown." and listed no cluster. It now lists every
cluster, that one with no database.

### Where the server's systemd has no BPF support

The line that says so now names the two rules that are not enforced there
(that a program listens only on its own inside port, and the block of the
cloud provider's metadata address), says that the rest of the protection
is in force, and says who acts: the server's administrator, who accepts
the gap under Store → Catalog management before uploaded programs and
Python apps can be deployed on that server.

## Before updating: what the server's owner should know

- **Nothing needs to be done before the update.**
- **From which releases.** A server on alpha.158 updates as before. A
  server on an earlier release updates directly too; what such an update
  does with sign-ins is described in "Before updating" of the
  [alpha.154 release notes](RELEASE-NOTES-v0.1.0-alpha.154.md).
- **A program's files put into `public_html` by following the earlier
  words** stay where they are: the update moves and removes no file. A
  program runs only from `app/bin` (`app/src` for a Python app) next to
  `public_html`, and what is in `public_html` can be downloaded by
  visitors: put the program into the folder the Programs tab shows, over
  SFTP, and remove the copy from `public_html`.

## What to expect after updating

- **Nobody is signed out, and no site, web server, PHP service, database,
  FTP or SSH service or program is restarted or changed.** The update
  restarts the panel and its helper on the server, as every update does.
  This release writes no file of the web server, PHP, FTP, SSH, the
  databases or the sites' protection, and changes no account, password,
  access or program. **Mail:** at every start of the panel, and so at
  every update, the panel checks the mail server's settings and has
  Postfix read them again, and Dovecot where CelikPanel's settings for it
  need this. Both are reloaded, not restarted: they keep running and keep
  the connections they hold.
- **What a visitor of a hosted site notices: nothing.**
- **The screens change at once:** the blocks, the words and the
  Environment window are there at the next page load. Nothing about a
  site's access changes until someone saves it.
- **A program's status read** also asks systemd since when the program has
  been active, in the same reading; it still only reads.

## What this release does not change

- **No protection and no right changes.** Who may see, open or change what
  is as in alpha.158; only what the screens say changes, and paths on the
  server and service names are now shown to the administrator only.
- **A program that compiles code while it runs** still needs `--jitless`
  inside a program's protection in this release, or runs as a Node.js
  site.
- **The file manager** still takes one file of at most 10 MB per upload and
  unpacks no archive; larger files, many files and archives go up over
  SFTP.
- **Mail's connection settings** are shown as before.
- **The points of the alpha.158 notes under "What this release does not
  protect against" stay as they were**
  ([alpha.158 release notes](RELEASE-NOTES-v0.1.0-alpha.158.md)).

## Going back to alpha.158

- **An update that fails returns to alpha.158 by itself.** Nothing of this
  release stays behind then.
- **A completed update is not taken back.** The panel offers no way back,
  and the release's `rollback.sh` refuses a completed update.
- **Do not bring alpha.158 back by hand.** If it were brought back:
  - the earlier screens return: the access part without the block, the
    Programs tab's earlier words, which point to the Files section, the
    file manager's "~", the earlier Environment window, "does not listen"
    in a program's first seconds, and the one sentence of the connections
    from outside;
  - the PostgreSQL page again reads that the clusters could not be read
    while a running cluster holds no database, and a file a little over
    10 MB again ends in a general server error;
  - no data is involved: this release stores nothing new;
  - nothing else changes.
- **During the update itself,** while one of the panel and its helper is
  already the new one and the other not yet, each reads the other's
  answers: the older panel leaves aside what the new helper adds, and the
  new panel reads a program from the older helper as before, without
  "starting".
- **If CelikPanel is removed,** the sites, the programs and FTP, SFTP and
  SSH access stay as they are.

## Known limits

- **"Starting" lasts at most two minutes** after systemd started the
  program; a program that needs longer to listen reads as "does not
  listen" after that, as before. Start and Restart still return once the
  server has taken the request; the starting line and its new readings
  show the rest.
- **The FTP row needs the server's state.** While the server's state has
  not been read, the block shows no FTP row and the program's steps are
  SFTP's only.
- **The known limits of alpha.158 stay as they were** where this release
  does not touch them: an existing pair of a site's account and a
  PostgreSQL user of the same name; moving a database to another
  PostgreSQL cluster, which the server's administrator does on the server;
  a cluster that does not run and whose role table was rewritten; a local
  PostgreSQL that hangs while an account-level user is made; a local
  PostgreSQL registered by hand under the server's own address or name;
  the panel no longer waiting for its helper while a site is made; the
  Problems now lines from the last hourly read; and the known limits of
  alpha.157 it lists
  ([alpha.158 release notes](RELEASE-NOTES-v0.1.0-alpha.158.md)). Its
  point about the PostgreSQL page with a cluster that holds no database is
  closed by this release.

## Checked in the lab

Lab check finished: one run on the pair of test servers, a Debian 13
server (with FTP, PostgreSQL 17 and BPF support in systemd) and an Ubuntu
24.04 server (without FTP, PostgreSQL or BPF support), on 5 December 2026,
between about 18:10 and 19:25 UTC. Both servers were updated from
alpha.158 to a build of this release through the panel's own update page,
with an administrator, a reseller and a customer signed in on each. The
figures below are as measured.

- **The update** was pressed at 18:15:28 and 18:15:44 UTC; the new panel
  answered at 18:17:12 and 18:17:54. Each update page reached its end by
  itself, with no sign-in form, and nobody was signed out. The web server,
  the databases, PHP and the uploaded programs kept their processes and
  start times. A reader outside asked a hosted site of each server about
  once a second and got 3320 of 3320 answers from each, across the update.
- **Connection details.** The block read as described with access closed
  and open, for a customer, a reseller and the administrator, in English
  and in Turkish, with no password value in it. A real SFTP session made
  with only the block's values started in the start folder, found
  `public_html` there and was refused `/`, as the words say. Where FTP is
  installed, FTP over TLS signed in with the block's server and the
  account's password; where it is not, the row said so and offered SFTP.
- **Databases.** A MariaDB and a PostgreSQL database were reached with the
  values on their cards: by the administrator through the SSH tunnel the
  card describes, and the customer's MariaDB database also through the web
  tool the card names.
- **A program.** A program was uploaded over SFTP into the folder the
  Programs tab shows, created and deployed, and its site answered. In its
  Environment window three values were typed by hand and thirteen lines
  pasted; the lines that could not be used were listed with their reasons;
  after Save, what the server stored matched what was entered, name by
  name, and secret values were not shown again.
- **Starting.** A program that listens after 20 seconds read as starting
  and then as running, without a reload of the page. A program that never
  listens read as starting and, after about two minutes, as "does not
  listen". While the tab was open the program's start time did not move:
  reading started nothing.
- **The file manager.** A file of 11 MB was refused on the screen and
  nothing was sent; the same file sent straight to the panel was answered
  413 (`FILE_TOO_LARGE`); a file of 9 MB was uploaded whole.
- **Other points.** The PostgreSQL page listed a cluster that held no
  database of a user next to the main cluster. A customer asking for
  another customer's database by its number was answered "not found", and
  the panel's log kept one line naming the number. The server without BPF
  support showed the line that names the two rules not enforced and who
  acts.
- **Going back.** A defective build of this release returned to alpha.158
  by itself: the panel ran on alpha.158 again about 1 minute 48 seconds
  after the press, with the same files as before, and the update page said
  the version had been tried and rolled back.
- **Not checked in the lab:** the web tool for a customer's PostgreSQL
  database (the PostgreSQL values were checked through the tunnel); the
  PostgreSQL page with an empty cluster on the Ubuntu server, which has no
  PostgreSQL.

After this release's last corrections, a second look followed on the same
two servers the same day: both were updated to the corrected build through
the panel's own update page (pressed at 20:19:46 and 20:20:03 UTC; the new
panel answered at 20:21:11 and 20:21:43). Each update page reached its end
by itself, nobody was signed out, the web server, the databases, PHP and
the uploaded programs kept their processes and start times, and a hosted
site of each server gave an outside reader all 1001 of 1001 answers across
the update. The Environment window was looked at again in English and
Turkish at desktop and phone width: a 21-character name and a 30-character
address were shown whole, nothing in a row moved when it became changed,
on a phone the name and value boxes were equally wide, leaving without
saving kept what was stored, and the same thirteen lines pasted again read
"0 added, 2 replaced, 6 already the same". The corrected sentences were
seen on the screens: the line after "Then:", the upload steps' title once,
the new password named in the change list, and the FTP sentence when
access is closed. The other checks above were not run again.

## Evidence

No schema change: no file under `internal/db/migrations/` changes; the
layout stays 81. No new settings row. One answer of the panel changes its
form: the PostgreSQL clusters view writes an empty list as `[]` instead of
`null`. The helper's answer about a program gains one field, how long the
program has been active. One refusal code is new (`FILE_TOO_LARGE`, 413).
The page's first-load path: 357.83 KiB of its 361 KiB ceiling, 111.06 of
its 112 KiB ceiling compressed. A new screen part with its own budget,
none raised: the connection details (4.04 KiB in English, 4.35 KiB in
Turkish, of 6 KiB).

Tests by part:

- The block on a site's FTP, SFTP and SSH part and on a database's card:
  `web/tests/clear-connection-details.test.mjs`,
  `web/tests/file-access-review-alpha159.test.mjs`,
  `web/tests/file-access-admin-guidance-alpha127.test.mjs`,
  `web/tests/file-access-ssh-tools-alpha118.test.mjs`.
- The Programs tab and the file manager's words, and paths for the
  administrator only: `web/tests/programs-plain-words.test.mjs`,
  `web/tests/programs-admin-paths.test.mjs`.
- The server's messages about a program's files:
  `TestEntryCheckWordsSaySFTPNotTheFileManager`,
  `TestAgentEntryCheckFilesDoNotSendPeopleToTheFileManager`.
- A file too large for the Upload button:
  `TestFileManagerUploadTooLargeSaysTheLimitAndSFTP`,
  `web/tests/file-upload-too-large.test.mjs`.
- The Environment window and a program that is starting:
  `web/tests/runtime-env-paste.test.mjs`,
  `web/tests/programs-after-lab-alpha159.test.mjs`,
  `web/tests/runtime-apps-alpha119.test.mjs`,
  `TestRuntimeAppStatusSaysHowLongTheProgramHasBeenUp`,
  `TestRuntimeAppStartingWithinTheStartWaitIsNotAProblem`,
  `TestRuntimeViewSaysStartingAndTheReadStartsNothing`.
- The connections from outside: `web/tests/db-remote-unread.test.mjs`,
  `TestDatabaseRemoteViewNotFoundLeavesOneNumberedLogLine`,
  `TestDatabaseRemoteViewServerErrorNamesTheDatabaseAndTheStep`.
- The PostgreSQL page with an empty cluster:
  `TestPGClustersEmptyListsAreWrittenAsListsNotNull`,
  `web/tests/pg-clusters-empty-lists.test.mjs`.
