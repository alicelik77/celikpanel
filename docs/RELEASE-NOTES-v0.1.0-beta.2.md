# v0.1.0-beta.2

[Türkçe](RELEASE-NOTES-v0.1.0-beta.2.tr.md)

> **Published** on 2026-12-18 (UTC): release commit `2436d0b1c`, GitHub pre-release at 13:49:56Z, download portal at about 13:57Z (public check 27/27).

**Every screen names the panel's database tool by its name: CelikDBManager.**
Until now the screens said "Database tool", and the tool's name appeared on
none of them. This release changes words only: nothing behaves differently,
nothing is turned on or off, and the panel's database layout does not change
(it stays schema 82). It carries CelikDBManager v0.1.0-beta.3, the same
version as beta.1. **Only the owner updates installed panels, from the
panel's own update screen.**

## Installed like beta.1

- **This version is installed on a newly installed server** with the
  installation command, or by the owner from the update screen of a server
  that runs beta.1.
- **A server set up by a version before alpha.169 is still not updated to
  this one** once websites were made on it; the update is refused before
  anything starts, as with beta.1.

## What this release gives

### The name on every screen

- **Components:** the tool's row is named CelikDBManager, and the ready
  bundles are "PostgreSQL + CelikDBManager" and "MariaDB + CelikDBManager".
  The windows that turn it on and off, and the note beside phpMyAdmin and
  phpPgAdmin ("Replaced by CelikDBManager"), say the name too.
- **Databases:** the Open button beside a database, the words while the
  tool opens, and every sentence that says why it cannot open and what to
  do, name CelikDBManager. So do the tool's own start page and the pages it
  shows when a window is closed or a request is refused.
- **The first setup** names it in its step and on its ready screen.
- **The dashboard's activity lines, the notes about port 1925 and the
  firewall, the guide, and the supported systems pages** name it.
- **Where a person first meets the name, one sentence says what it is:**
  "CelikDBManager, the panel's database tool". The card of a tool that is
  turned off says so too, for the customer and for the administrator.
- **English and Turkish alike.** In Turkish the name takes its endings after
  an apostrophe ("CelikDBManager'ı çalıştır").

## What an update does NOT do

- **It turns nothing on or off.** A tool that is off stays off, and a tool
  that is on stays on.
- **It changes no setting, no database and no hosted service.**

## What this release does not change

- **How the tool works:** its port (1925), its units on the server
  (`celikpanel-dbmanager@…`), its sandbox, who may open it and for how long.
- **phpMyAdmin and phpPgAdmin:** "database tools" in the plural still names
  them, and a copy that is installed stays until the administrator removes
  it.
- **Hosted workloads, DNS, mail, databases, scheduled jobs and certificate
  renewal run without the panel, as before.**
- **No right changes.** A customer's and a reseller's rights are the same.

## Known limits

- **The known limits of beta.1 remain;** they are listed in
  [its notes](RELEASE-NOTES-v0.1.0-beta.1.md#known-limits).
- **The server's own log keeps the earlier words:** lines that the panel and
  its agent write to the journal, and the descriptions of the tool's units,
  still say "database tool".
- **Notes and change lists of earlier releases keep the words they were
  published with.**
- **Arch Linux is experimental:** this release was not tried on it.

## Checked by tests

Every sentence that names the tool, in English and Turkish, against the
panel's own words; the ready bundles' names on the mounted Components page;
the windows that turn the tool on and off; the first setup's step; the
guide and the site's pages against their sources; the size limits of the
panel's page files, none of which was raised. An independent reading of
every changed sentence found the tool named without a description where it
is turned off; that was corrected before release.

## Checked in the lab

One short run on 18 December 2026 on a virtual machine with 2 GB of memory
and Ubuntu 26.04.1, on this release's code. A server was installed with
beta.1 by the installation command, set up as one server with its own DNS
(PowerDNS) and mail, and given PostgreSQL and the tool from the ready bundle;
a customer's domain got a database, and it was opened in the tool. The
server was then updated to this release from the panel's own update screen.

Seen after the update, in English and Turkish in a real browser: Components
names the row CelikDBManager and the bundles "PostgreSQL + CelikDBManager"
and "MariaDB + CelikDBManager"; the Open button and the words while the tool
opens name it; the tool opened the database made before the update, with its
content; the window that turns the tool off, the card of a tool that is off
as the administrator and as the customer see it, and turning it on again;
the dashboard's activity lines for Open. No service failed, the site
answered, and the tool's units and port were as before. A tool window left
open across the update showed "Open the database again from the panel." A
second server, installed new with this release, named CelikDBManager on the
first setup's review and ready screens, and Open worked.

Not checked: Debian; MariaDB; a server that has phpMyAdmin or phpPgAdmin (the
note "Replaced by CelikDBManager"); the guide and the site's pages on a real
system; the activity line for port 1925; a reseller; two servers as a pair;
a licence from the licence service and a certificate from a public authority
(the lab's own stood in for both); Arch Linux.
