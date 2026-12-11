# v0.1.0-alpha.164

[Türkçe](RELEASE-NOTES-v0.1.0-alpha.164.tr.md)

> **Published** on 2026-12-11 (UTC): release commit `9109f95fa`, GitHub pre-release at 17:54:47Z, download portal at about 17:58Z (public check 27/27).

**A small release with three corrections.** A new domain's DNS change no
longer holds every change on a server where the panel's VPN was set up
after PowerDNS: the check now asks the server's DNS service at an address
where it really answers. The Scheduled tasks screen refuses a time it
cannot run with a plain sentence instead of an error, and a task without a
command is no longer written into the task file. A customer's or reseller's My
account page no longer shows a line about the remote API that only the
administrator can act on. The panel's database layout does not change (it
stays schema 82). **Only the owner updates installed panels, from the
panel's own update screen.**

## Updating from alpha.163

1. Update from the panel's own update screen, as before.
2. **The panel's database layout does not change** (it stays schema 82). An
   update that fails before the new panel has started returns to alpha.163
   by itself. A completed update is not taken back; see "Going back to
   alpha.163" below.
3. Nobody is signed out. No site, web server, PHP service, database, mail
   service, DNS service or program is restarted by the update: each keeps
   its running process.
4. **A server whose changes are already held by the DNS check** (see the
   first part below) cannot start the update while it is held: read
   "Before updating" first.

## What this release gives

### A new domain's DNS change no longer holds the server

**What a person saw:** on a server where PowerDNS answers DNS and the
panel's VPN was set up afterwards, making a new domain (or removing one)
left its DNS change unfinished, and from then on every other change on the
server waited as "busy", the panel's update included. Restarting the
panel's helper did not help. The check that follows a DNS change asked the
server's first address in text order, which was the VPN's address
`10.8.0.1`, where PowerDNS does not answer.

**What a person sees now:** every check of a DNS change on this server asks
the first of the server's own public addresses where its DNS service is
listening on port 53, for both UDP and TCP. Which address that is, is read
from the listening sockets of the DNS service; no question is sent to find
it. The check itself is exactly as strict as before, and it never asks the
server's loopback or link-local addresses.

- **A server already held by this** cannot start the update while it is
  held: "Before updating" gives its owner four short commands that release
  it. The DNS change that was held is then finished by the panel's own
  retry, and the changes waiting behind it go on.
- **If the DNS service is stopped, or its listen addresses were changed by
  hand** so that it answers at none of the server's public addresses, a
  new domain is refused before anything on the server is changed, with
  the panel's words that the DNS software is not running. Nothing is
  saved, and other changes on the server are not held by this. The
  panel's helper holds the same rule on its own: when it finds no such
  address it refuses the DNS change before changing anything, and it does
  not hold the server.

### Scheduled tasks: a time the screen cannot run, and a task without a command

**What a person saw:** a task saved with a time such as `@reboot` answered
with a server error. A task saved with an empty command was accepted and
written into the site's task file as a time without a command; the screen
did not list it and could not remove it.

**What a person sees now:** neither is saved:

- **A time the screen cannot run** is refused with a plain sentence in
  English and Turkish: the time is written as five fields (minute, hour,
  day of the month, month, day of the week), for example `0 3 * * *` for
  every day at 03:00, or chosen from the list; words such as `@reboot` or
  `@daily` are not accepted on this screen.
- **A task without a command** (empty or only spaces): on the screen the
  Save button stays off until a command is written. A request that
  reaches the panel another way is refused with a plain sentence, and
  nothing is written into the task file.

Lines the server's owner wrote into a task file by hand are not changed or
removed. **An empty task line already in a
task file** stays where it is and is not deleted by CelikPanel; the other
tasks of the site keep running, and on a site whose tasks run inside its
limits the screen lists it under the lines that do not run, as "a time
without a command".

### My account: no line a person cannot act on

**What a person saw:** with the remote API turned off on the server, a
customer's or reseller's My account page said "The remote API is off on
this server, so no token works now. The administrator can turn it on."
even when that person had no token.

**What a person sees now:** the line is shown to a customer or reseller
only when they have a token that does not work because the remote API is
off. The administrator sees
the line meant for the administrator, as before. The words of both lines
do not change.

## Before updating: what the server's owner should know

**Nothing has to be done before this update** on a server where changes are
not held.

Only on a server whose changes already wait as "busy" because of the DNS
check above (PowerDNS answers DNS, the panel's VPN was set up afterwards,
and a new domain's DNS change never finished), the update cannot start
until the hold is released. The server's owner, on the server:

1. `sudo systemctl stop wg-quick@wg0` stops the VPN for a moment (connected
   devices lose the VPN until step 4).
2. `sudo systemctl restart celikpanel-agent` restarts the panel's helper,
   which lets go of the hold; this takes about a minute.
3. Update from the panel's update screen.
4. `sudo systemctl start wg-quick@wg0` starts the VPN again.

The DNS change that was held is tried again by the panel by itself within
a few minutes of step 2.

If the update screen still says another change is in progress a few
minutes after step 2, the VPN is started again (step 4) and the owner reads the helper's last
lines with `sudo journalctl -u celikpanel-agent -n 50`: a held DNS check
names the domain and the address it asked. If the hold is still there
after that, leave the server as it is and send that output to CelikPanel
support.

## What to expect after updating

- **Nobody is signed out.** The update restarts the panel and its helper on
  the server, as every update does.
- **No site, web server, PHP service, database, mail, DNS, FTP or SSH
  service or program is restarted by the update:** each keeps its running
  process. The web server or the mail service may re-read its
  configuration once when the new panel starts.
- **DNS changes** made afterwards are checked at the address where the
  server's DNS service answers, with the VPN running.
- **Scheduled tasks** that exist are not touched.
- **What a visitor of a hosted site notices:** nothing, during the update
  or after it.

## What this release does not change

- **Hosted workloads, DNS, mail, databases, scheduled jobs and certificate
  renewal run without the panel, as before.**
- **The DNS service's own configuration** is not changed: PowerDNS and BIND
  keep their listen addresses as they are. The check only follows them.
- **No right changes.**
- **The points of the alpha.163 notes under "What this release does not
  change" stay as they were.**

## Going back to alpha.163

- **An update that fails returns to alpha.163 by itself**, before the new
  panel has started.
- **A completed update is not taken back.** The panel offers no way back,
  and the release's `rollback.sh` refuses a completed update.
- **If alpha.163 ran again** on such a server, its DNS check would again
  ask the server's first address in text order, and a new domain's DNS
  change could hold the server again. Tasks and words are as they were in
  alpha.163.

## Known limits

- **A running program that loses the metadata line on Ubuntu 24.04**
  (alpha.163's known limit) stays as it was: a running Node.js site or a
  site's own PHP service stays held to the line after it is taken out,
  until it is restarted; a Node.js site is released by its Restart button.
  Nothing is restarted by CelikPanel for this.
- **The address the DNS check asks** is read when the check runs. If the
  DNS service stops answering there after a change was made on the server
  and before its check, the check fails and the change is held, as every
  failed check after a change was before. Once the DNS service answers
  again, the server's owner releases it with
  `sudo systemctl restart celikpanel-agent`.
- **An `@reboot` line written by hand into a task file** stays as the
  owner wrote it. The screen lists it as a task that is not scheduled yet,
  and saving it from the screen is refused with the sentence above.
- **Arch Linux is experimental:** this release was not tried on it.
- **The known limits of alpha.163 stay as they were**
  ([alpha.163 release notes](RELEASE-NOTES-v0.1.0-alpha.163.md)).

## Checked in the lab

The three corrections answer what the alpha.163 lab found on 11 December
2026. The final build was checked the same day on two lab servers: Debian
13 with PowerDNS (the main DNS server of a pair) and Ubuntu 24.04 with BIND
(its backup DNS server). Both had the panel's optional VPN, set up after
their DNS service, and both started from alpha.163.

- **The hold and the way out of it (Debian):** on alpha.163 a new domain
  held every change on the server and the update button, as reported. The
  four steps under "Before updating" worked: the hold was gone 48 seconds
  after step 2, the DNS change that had been held was finished by the
  panel's own retry 2 minutes 43 seconds after step 2, and after step 4
  the VPN was back unchanged.
- **The update:** 1 minute 22 seconds on Debian and 1 minute 25 seconds on
  Ubuntu. Nobody was signed out, every service and site kept its running
  process, visitors were answered throughout, and the schema stayed 82.
  nginx (Debian) and dovecot (both) re-read their configuration once. An
  update made to fail on Ubuntu returned to alpha.163 by itself in under
  two minutes.
- **DNS checks on alpha.164 with the VPN running:** making and removing a
  domain finished on both servers. A capture of the packets showed every
  check going to the server's public address and to its pair, none to the
  VPN address; that includes the BIND server, whose DNS service listens on
  the VPN address too.
- **DNS service stopped, or its listen address changed by hand (Debian):**
  a new domain was refused before anything was changed, with the panel's
  words that the DNS software is not running. Nothing was saved, no other
  change waited, and the same request went through after the service was
  started.
- **Scheduled tasks:** `@reboot`, an empty command and a command of spaces
  were refused on both servers, as a new task and as a change, with the
  task file untouched; an ordinary task saved and ran. An empty line
  already in a task file stayed byte for byte, was listed as "a time
  without a command", and the other tasks kept running.
- **My account:** with the remote API off, a customer and a reseller
  without a token saw no line about it, a customer with a token saw the
  line, and the administrator saw the administrator's line.

Not checked: the helper's own refusal when it finds no address where the
DNS service listens (the panel's refusal came first both times; the
helper's is held by the tests below); a DNS change held on alpha.164
itself (three tries to stage one ended with the change waiting without
holding the server, and finishing once the DNS service answered again);
whether an `@reboot` line written by hand runs at the server's next start;
the Ubuntu 24.04 limit carried over from alpha.163; a return to alpha.163
after a completed update; Arch Linux.

## Evidence

No schema change: schema stays 82 (no migration, no new table, no new
setting row). One new reason for a DNS publication that was not published
(`dns_not_listening`) and two new refusals of the Scheduled tasks screen
(`CRON_SCHEDULE_UNSUPPORTED`, `CRON_COMMAND_EMPTY`). Release sequence
163 → 164. The risk
summary's digest does not change.

Tests by part:

- Which address the DNS check asks: `TestDNSAuthorityAnswerAddressChoice`,
  `TestEveryDNSCheckAsksTheBoundAddress`,
  `TestNoBoundAddressIsTheUnmetPrerequisite`,
  `TestDNSNotListeningIsRefusedWithoutAHold`,
  `TestAServerHeldByTheFirstAddressLetsGoAtStart`,
  `TestDNSPublicationFailureReasonReachesDeletionGuidance`; on the screen,
  `web/tests/domain-deletion-pending.test.mjs`.
- Scheduled tasks: `TestScreenScheduleAccepted`, `TestScreenCommandGiven`,
  `TestAnEmptyCommandLineAlreadyInTheFileDoesNotStopTheOthers`,
  `TestATaskWithoutACommandOrWithAnAtWordTouchesNothing`,
  `TestATimeTheScreenCannotRunOrAnEmptyCommandIsRefusedWithWords`.
- My account: `web/tests/api-tokens-alpha128.test.mjs` ("with the remote API
  off, an account without a token sees no line about it").
