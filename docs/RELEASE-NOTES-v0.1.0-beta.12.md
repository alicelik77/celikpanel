# v0.1.0-beta.12

[Türkçe](RELEASE-NOTES-v0.1.0-beta.12.tr.md)

**This release makes the panel hold up better when something is cut off or
slow.** A power loss in the first moments of a new version no longer keeps the
panel away, and a package installation that was cut off is completed with one
button. The VPN is one page: name a device, add it, connect it. The first setup
no longer gives up on a slow server because an answer took long. The panel is
offered in Turkish and English. Its database layout does not change (schema
91). **Only the owner updates installed panels, from the panel's own update
screen.**

## Installed like beta.11

- **This version is installed on a newly installed server** with the
  installation command, or by the owner from the update screen of a server
  that runs beta.11.
- **A server set up by a version before alpha.169 is still not updated to
  this one** once websites were made on it; the update is refused before
  anything starts, as with beta.11.

## What this release gives

### An update cut off by a power loss

- **A power loss in the first moments of the new version** could leave the
  panel stopped for good, even with the command that tries again. The server
  now puts the unfinished write in order by itself and then completes the update
  or brings the earlier version back.
  Websites, mail and DNS do not wait for this: they start with the server.
- **An update cut off while it was still downloading or checking** says so:
  nothing was changed, the earlier version runs as before, and you can press
  update again. It used to say that the owner must read the log.
- **If the panel does not answer for more than six minutes,** the window no
  longer says that there is nothing to do. It says that the server's owner
  continues on the server, and shows the command that reads what happened.
- **When the server has stopped trying,** its log says "paused", why the last
  try stopped, and the command that tries once more, together in one line.
- **An update that did not start does not lock its page any more.** When the
  server has checked that no unfinished update is left, the page says so and the
  update can be started again.
- **The update waits up to 30 seconds** for a short task of the panel's own
  instead of refusing at once.
- **What an interrupted download left on the disk** (more than 80 MB) is removed
  by the next update that starts from this version.

### "Finish" for a package installation that was cut off

- **After a power loss or a stopped installation,** the server's package manager
  refuses every change until the unfinished one is completed. The panel now
  shows a **Finish** button beside that reason: in the first setup, in
  Components, on the DNS server card and in the questions before an installation
  or a removal. The command for the server stands beside it as the second way.
- **It asks once, and names what is unfinished.** It then completes these
  packages, installs again those whose files were cut off, and brings the
  missing packages they need, from the server's own sources. A program among
  them may restart. At the end it says what was completed and how to go on.
- **It never removes a package, never updates another installed package and
  keeps your changed settings files.** If more than that would be needed, it
  stops, names the packages and leaves the decision to you.
- **A mail or FTP program whose first installation was cut off stays closed**
  until CelikPanel has set it up.
- **After a power loss during an installation,** the panel no longer stays on
  "installing" until somebody restarts it. It waits until the server has checked
  what was done, a few minutes at most, and then goes on by itself.

### The VPN is one page

The VPN is optional; it runs on WireGuard.

- **Type a name and press "Add the device".** A window with three steps opens:
  a code to scan for a phone, a file for a computer. When the device connects,
  the window says "Connected".
- **You no longer have to give VPN access first.** When the administrator adds a
  device for a subscription without it, the access is given with the same press,
  and the page says so beside the button. Access that was stopped or has ended is
  given again only after a question.
- **The list says for each device** whether it is connected, when it last
  connected and how much it used. If one could not be added or removed, that
  stands at the device, with a button that tries again.
- **If the VPN is not installed or not running,** that comes first, with the one
  button it needs. What only an administrator needs is under "Technical details".
- **On a server that holds every change,** the page now says why, who acts and
  what to do next.

### Slow servers

- **The first setup waits for a slow server.** Its plan, its DNS records and its
  last check have more time, and the page says that this can take some minutes
  and that you do not have to do anything.
- **The server's own DNS records:** if they could not be checked in time, the
  earlier state is put back, and setup publishes them again by itself, at most
  twice.
- **A list that was not read yet is no longer called "not offered".** The page
  says that the server is still reading and opens the choices when the answer is
  there.
- **A busy server is no longer called unsupported,** and its package manager is
  no longer blamed for it. The panel asks again; if no answer comes, it says that
  the server is busy and what to do.
- **A running package installation is never stopped by the panel's own time
  limit.** It finishes, and the panel reads its result afterwards.
- **The panel's timed jobs wait for a busy database,** for example the load
  figures, the alerts and the traffic count, instead of losing a round after a
  few seconds.

### CelikDBManager

- **This release brings CelikDBManager DBM-VERSION-HERE.** It opens light or
  dark, as the panel looks at that moment. After you change the panel's look,
  open the database again. If you once chose light or dark in the tool's own
  settings, it keeps your choice.
- **PostgreSQL schemas** are made, renamed and, when empty, dropped on its
  screens. So are sequences, in PostgreSQL and MariaDB. Comments of tables can be
  written, and rows you typed and did not save are not lost without a question.

### Screens

- **In the styles Sky, Forest and Amber the buttons are darker,** so that the
  text on them can be read, in light and in dark.
- **On a phone** My account, Users, the program catalogue, two steps of the
  first setup, PowerDNS and the VPN page no longer scroll sideways or squeeze
  their text.
- **Refusals that appeared in English on Turkish screens** now appear in
  Turkish: 68 sentences, most of them about certificates, database addresses,
  DNS and sessions.

### Corrections

- **The Security section of a domain with an uploaded certificate opens
  again.** It could say "This section could not be loaded".
- **An installation keeps a settings file you changed.** Such a file could stop
  the installation in the middle. Your file stays as it is; the package's new
  one is put beside it.
- **While the DNS program takes in a change,** the list of domains no longer
  says that it is not running. When it did stop and runs again, "Add domain"
  opens by itself.
- **The links that set a new password, wrong API tokens and webmail's address**
  now count an IPv6 network as one address in their limits, as the sign-in does.
  Many password links used at once no longer wear the server out: the page then
  says that the server is busy, and the link still works a few seconds later.

### Turkish and English

- **The panel is offered in Turkish and English.** An account or a browser set to
  Spanish or German now sees English, also in the letters the panel sends and in
  the guide. The stored choice is not deleted; choose Turkish or English in the
  language menu at any time.

## What the update does by itself

- **It changes no website, message, DNS record, plan, account or password.**
- **It removes private temporary files of the VPN** that versions up to beta.10
  could leave in `/tmp`.

## What this release does not change

- **Hosted workloads, DNS, mail, databases, scheduled jobs and certificate
  renewal run without the panel, as before.**
- **Existing data stays,** and the panel's database layout stays as it is.
- **VPN devices you already added** stay connected and need no new settings.

## Going back to beta.11

**A completed update is not taken back.** The panel offers no way back, and the
release's `rollback.sh` refuses a completed update before it stops anything. A
server returns to beta.11 only by restoring a snapshot or backup of the whole
server taken before the update.

**If an update fails, the server brings the earlier version back by itself.**
Reload every page of the panel that was open meanwhile. A page that still belongs
to the newer version may not work with the earlier one; opening a database, for
example, is refused until the page is reloaded.

## Known limits

- **The known limits of the earlier betas remain,** except three of beta.11's
  that are corrected here: the Security section of a domain with an uploaded
  certificate, "BIND is not running" while it takes in a domain, and the VPN
  page's general words on a held server. They are listed in the notes of [beta.1](RELEASE-NOTES-v0.1.0-beta.1.md#known-limits),
  [beta.3](RELEASE-NOTES-v0.1.0-beta.3.md#known-limits),
  [beta.4](RELEASE-NOTES-v0.1.0-beta.4.md#known-limits),
  [beta.5](RELEASE-NOTES-v0.1.0-beta.5.md#known-limits),
  [beta.6](RELEASE-NOTES-v0.1.0-beta.6.md#known-limits),
  [beta.7](RELEASE-NOTES-v0.1.0-beta.7.md#known-limits),
  [beta.8](RELEASE-NOTES-v0.1.0-beta.8.md#known-limits),
  [beta.9](RELEASE-NOTES-v0.1.0-beta.9.md#known-limits),
  [beta.10](RELEASE-NOTES-v0.1.0-beta.10.md#known-limits) and
  [beta.11](RELEASE-NOTES-v0.1.0-beta.11.md#known-limits).
- **Not every interrupted update ends by itself.** The server tries three times
  and then waits for its owner, for example when a file is damaged or the disk
  is full. The panel stays closed until then; websites, mail and DNS keep
  running.
- **During the update to this version the open page is still beta.11's.** After a
  power loss it can go on saying that there is nothing to do. If the panel is
  away for more than six minutes, run
  `sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50`
  on the server and read what happened.
- **"Finish" does not complete a removal that was cut off.** That stays with the
  server's owner, on the server.
- **"Finish" stops when a missing package would change an installed one.** The
  window names both and the command, which lists the changes and asks before it
  makes them.
- **A VPN device belongs to a subscription.** An administrator who has no domain
  yet has none and cannot add a device for himself; the page says so.
- **The settings of a VPN device are shown only once.** If you miss them, remove
  the device and add it again.
- **On a very slow server a change of DNS records can still run out of time.**
  The earlier records then answer as before; try again when the server is less
  busy.
- **On a very slow server the plan of the first setup can take longer than the
  page waits.** Ask for it again; nothing is installed before you start it.
- **In the styles Sky, Forest and Amber,** CelikDBManager shows the colours of
  Celik.
- **An open window of CelikDBManager keeps its look** when the panel's look is
  changed.
- **A few rare refusals still appear in English,** above all text that comes from
  another program on the server.
- **The first page of a new, still empty website** that beta.9 to beta.11 wrote
  keeps its Spanish and German text; it is a file of the website.
- **Arch Linux is experimental:** this release was not tried on it.

## Checked by tests

Automated tests end a program in the middle of a write to a real database file
and let the recovery put it in order; they also stop the recovery after three
tries and read what its log says. For "Finish" they use the answers of real
package managers after installations cut off at different places, a removal or an
update that would be needed, and a second package manager at work. They add,
remove and retry VPN devices with and without access, let the server's answers
come late or not at all, send the database tool looks and styles it does not
know, open an account set to Spanish or German, and check that every text exists
in Turkish and English.

## Checked on real systems

CHECK-SENTENCES-HERE
