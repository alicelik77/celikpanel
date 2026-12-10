# v0.1.0-alpha.162

[Türkçe](RELEASE-NOTES-v0.1.0-alpha.162.tr.md)

> **Published** on 2026-12-10 (UTC): release commit `89c6173da`, GitHub pre-release at 20:42:22Z, download portal at about 20:45Z (public check 27/27).

**A security release: websites reach only what they need on their own
server, and a site's program answers only on its own port.** Until now a
website's code could connect to services on its own server that were never
meant for websites, and to other websites' programs. From this release on,
the code of a site (its programs, scheduled tasks, PHP and SSH sessions)
reaches on its own server only what a website needs, and everything else
there is refused at once. This is put in place by itself a few minutes after
the update; nothing has to be pressed. Some things a site did on its own
server before are refused afterwards: read "Before updating" first. The
panel's database layout does not change (it stays schema 82). **Only the
owner updates installed panels, from the panel's own update screen.**

## Updating from alpha.161

1. **Read "Before updating" below first.** It names what a site may have
   done on its own server that is refused after this update, and who acts.
2. Update from the panel's own update screen, as before.
3. **The panel's database layout does not change** (it stays schema 82). An
   update that fails before the new panel has started returns to alpha.161
   by itself. A completed update is not taken back; see "Going back to
   alpha.161" below.
4. Nobody is signed out. No site, web server, PHP service, database or
   program is restarted by the update or by the protection it puts in place.

## What this release gives

### What websites may reach on their own server

Until now a website's code could connect to services on its own server that
were never meant for websites, and to other websites' programs on their
ports. Now a site's code reaches on its own server only:

- **DNS**, at the resolvers the server itself uses;
- **the web server** (ports 80 and 443);
- **the databases** of this server (MariaDB and every PostgreSQL cluster);
- **the mail sign-in ports** (110, 143, 465, 587, 993, 995), at most four
  new connections at a time per site;
- **its own programs' ports**;
- **what the server's owner allows** in the owner's own file (below).

Everything else on the server itself is refused at once: a connection is
reset, nothing waits. This covers every process of a site: its Node.js
program, apps and uploaded programs, its scheduled tasks, its PHP (in the
shared PHP service and in its own) and an SSH session. Other servers on the
internet are reached as before; the cloud provider's metadata addresses are
refused. **Each site's program answers only on its own port:** a program
that opens a port that is not its own receives no connection there. Another
site is reached by its public name, through the web server, as before.

### Protection is automatic

Nothing is pressed for it. About four minutes after the new panel has started,
when the server is quiet, CelikPanel puts the table in place by itself (in
the lab: four minutes after the panel's start, on Debian and on Ubuntu). From
then on it is the server's own: a boot unit loads it at every start of the
server before the network is up, and a guard puts it back by itself after
the firewall's rules are flushed (in the lab: within 18 to 27 seconds) or
after its file is deleted (the next write; in the lab after less than three
minutes, while the table stayed loaded meanwhile). After a reboot it was
loaded within four seconds, before every site's program. A new site and a
new program are put in the table before their code runs.

### What a customer and a reseller see

- **On a site's own card,** when the site's code tried to hand mail to the
  server without signing in, one plain block: "This site's mail is not sent
  this way". It says to send signed in, with a mailbox's name and password,
  through port 587, or, if this server refuses the site there too, through
  an outside mail provider on port 465 or 587. Every reader of the card sees
  it, also on a site without programs.
- **When Start, a hosting save or a new site is refused** because CelikPanel
  could not give the program its port or put the site's account in the
  table, one plain sentence in the interface's language says that nothing
  was changed (a hosting save: the previous setting remains in force), that
  the server's administrator sees why, and what to do next. Where another
  program holds the port, it says that the server's administrator must free
  it. No path, table name or command is shown.

### What the administrator sees

Problems now has a line for each state of the table, each with who acts and
the next action: not put in place yet, or not in place with no error known
(**Try again**); nftables not installed (the server's owner installs the
distribution's `nftables` package, then Try again); not loaded; CelikPanel's
file refused by nft; the file changed on this server; the owner's file
refused; turned off by the server's owner (**Turn on again**; a masked unit
first needs `sudo systemctl unmask`, which the line names). For each site
and port its code was refused in the last 24 hours, one line names the site,
the port and what the port is, and says whether the server's owner can open
it to that site; such a line leaves by itself 24 hours after the last
refusal. A program whose start was refused, a site that could not be put in
the table, a site whose programs listen on ports that are not theirs, and
kernel settings the table depends on each have their own line. When another
program holds a site's port, the administrator's refusal names what holds it
(the system administrator's account, a system service, another website's
program or another account's program). No line carries a command built from
what a site did.

### The server's owner keeps the last word

- **The owner's own file,** `/etc/celikpanel-reach/allow.nft`, is created
  once, readable by root alone, and never rewritten by CelikPanel; a file
  that is already there is kept as it is
  (`cmd/agent/site_reach.go:998`). It is loaded right after CelikPanel's
  table, at boot as well. In it the owner lets one site reach one port (for
  example a service of his own), or every site reach a port; of the ports
  closed to websites on purpose only Redis, Memcached and SSH can be opened,
  each to one site at a time. Its notes show every form. A mistake in it
  leaves CelikPanel's table in force, and Problems now names the file.
- **Turning the table off on the server itself** (disabling or masking
  `celikpanel-reach.service`, or removing its unit file) is respected:
  CelikPanel reads it as the owner's "off" and does not load the table again
  by itself (`cmd/agent/site_reach.go:1153`), and its guard does nothing
  while the unit is not enabled (`internal/sitesandbox/reach.go:1049`).
  Problems now says so and offers Turn on again: with the unit disabled and
  the table still loaded, that the table is turned off for the next restart
  but still in force; once the table is removed as well, that it is turned
  off. A change the
  owner made to CelikPanel's own file is kept and loaded as it is;
  CelikPanel puts its text beside it and says so in Problems now.

### Smaller corrections

- **A Node.js site's environment values:** every refusal says the reason in
  the interface's language, with the name the person gave where it helps
  (for example a name given twice); the server's own English is shown to the
  administrator only.
- **AI and automation apps:** when an install or update fails, the server's
  message is shown to the administrator only; anyone else reads that the
  administrator sees why.
- **"Run under the site's own user":** a customer or reseller no longer
  reads the server's English, and a move that could not be put back says so.
- **No free port left for a new program:** the answer has its own words in
  both languages.
- **The risk summary** of uploaded programs and of AI and automation apps
  says what a program may reach on this server, as the table enforces it.

## Before updating: what the server's owner should know

**After this update some things a site did on its own server are refused.**
Nothing is deleted, and hosted sites keep serving their visitors; a site that
did one of these shows its own application's error for that part (a cache
or session error, a contact form that does not send) until the person named
below acts.

| What is refused after the update | Who acts | How to see it, and what to do |
|---|---|---|
| A contact form or mail plugin that hands mail to the server's port 25 without signing in | the site's owner | After the update the site's card shows the block, and Problems now names the site and port 25. Send signed in with a mailbox's name and password: through this server's port 587 where this server offers that to websites, otherwise through an outside mail provider on 465 or 587. |
| Sessions or caches in this server's shared Redis (6379) or Memcached (11211) | the server's owner | Before the update, while the sites are in use: `sudo ss -tnpe state established '( dport = :6379 or dport = :11211 ) and ( dst 127.0.0.0/8 or dst [::1] )'` lists the site accounts connected to this server's cache (`uid:<number>`; `getent passwd <number>` shows which site). For each, add one line to `/etc/celikpanel-reach/allow.nft`, for example `add element inet celikpanel_reach owner_allow { 1012 . 6379 }`. Every site let in to one cache can read and change what the others keep there: let in only sites of one customer you trust. A site missed here is named in Problems now after the first refusal. |
| FTP or SSH from a site's code to its own server (an application set to update itself over FTP) | the site's owner | Problems now names the site and the port after the update. Set the application to write its files directly. |
| A service the server's owner installed on this server, on a port of its own | the server's owner | Problems now names the site and the port after the update. Add an entry for that site, or for every site, in the owner's file (its notes show both forms). A service on a port CelikPanel keeps closed to websites, other than Redis, Memcached and SSH, belongs on another port. |
| A program that opens a second port no record names | the server's owner | Problems now names the site and the port. Entries for that site's account to listen and to reach on that port, in the owner's file. |

The owner's file is kept as it is when it already exists: lines put there
before the update are loaded together with the table the first time.

## What to expect after updating

- **Nobody is signed out.** The update restarts the panel and its helper on
  the server, as every update does.
- **No site, web server, PHP service, database, FTP or SSH service or
  program is restarted or changed by the update.** **Mail:** at every start
  of the panel, and so at every update, the panel checks the mail server's
  settings and has Postfix read them again, and Dovecot where CelikPanel's
  settings for it need this. Both are reloaded, not restarted. In one of the
  two lab runs the web server also read its settings again once at the
  panel's start, without a restart; in the other it did not.
- **About four minutes after the new panel has started,** when the server is
  quiet, CelikPanel writes the table's file, its boot unit and its guard,
  enables them and loads the table. Nothing else is restarted for it: the
  table is loaded with one nft transaction, and systemd only reads its unit
  files again. While the update or another change on the server is still
  running, the step waits and tries again, up to twelve times, five minutes
  apart; it never runs while the update could still go back.
- **nftables must be installed** for the table. CelikPanel's installer
  installs it on every server. Where it is missing, Problems now says that
  websites are not limited in what they may reach on this server because
  nftables is not installed, and the server's owner installs the
  distribution's `nftables` package and presses Try again.
- **Offers do not need to be made again.** The risk summary's digest does
  not change in this release (`internal/siteruntime/siteruntime.go:255`,
  `internal/serviceapps/catalog.go:289` hash the risk codes, not their
  words, and no code changes), so the offers made on alpha.161 stay open.
- **What a visitor of a hosted site notices:** during the update, nothing.
  From the moment the table is in place, nothing for a site that uses only
  what a website needs; a site that did one of the things under "Before
  updating" shows its own error for that part until it is put right.

## What this release does not change

- **Hosted workloads, DNS, mail, databases, scheduled jobs and certificate
  renewal run without the panel, as before.** The table is the server's own
  nftables state with its own systemd units. When the panel or its helper is
  stopped or removed, the table stays loaded, the boot unit loads it at every
  start of the server (`internal/sitesandbox/reach.go:985`, loading the files
  with `nft` itself, `:981`–`:982`) and its guard's timer puts it back every
  30 seconds after a flush (`internal/sitesandbox/reach.go:993`–`:994`).
  None of it needs the panel. What waits for the panel meanwhile: a program
  given a new port is not added to the table, and a change of the kernel
  settings the table depends on is not followed.
- **To remove it by hand**, the server's owner runs each line on its own:

  ```
  sudo systemctl disable --now celikpanel-reach-guard.timer
  sudo systemctl disable celikpanel-reach.service
  sudo nft delete table inet celikpanel_reach
  ```

  and may then delete `/etc/systemd/system/celikpanel-reach.service`,
  `celikpanel-reach-guard.service` and `celikpanel-reach-guard.timer` beside
  it, `/usr/lib/celikpanel-sandbox/reach.nft` and `reach-guard.sh`, and
  `/etc/celikpanel-reach/`.
- **The mail rules for websites** (port 25 closed everywhere, other servers'
  465 and 587 open) and their guard are as in alpha.161.
- **No right changes,** and outside this server a website reaches what it
  reached before (except the cloud provider's metadata addresses).
- **The points of the alpha.161 notes under "What this release does not
  change" stay as they were.**

## Going back to alpha.161

- **An update that fails returns to alpha.161 by itself**, before the new
  panel has started. The table is not in place by then: it is put in place
  by the panel's step about four minutes after the new panel has started
  (`cmd/panel/site_reach.go:53`, started at `cmd/panel/main.go:1663`), and
  that step never runs while the update holds its lock
  (`cmd/panel/site_reach.go:305`).
- **A completed update is not taken back.** The panel offers no way back,
  and the release's `rollback.sh` refuses a completed update.
- **If alpha.161 ran again on a server where this release had put the table
  in place,** alpha.161 would know none of it and leave it as it is: the
  table stays loaded, its boot unit loads it at every start of the server,
  its guard loads it again after a flush, and the owner's file is still
  loaded after it, with this release's rules. The sites that existed keep the
  narrower reach and their programs keep their ports. alpha.161 does not put
  anything new in the table: a program given a new port there (a Node.js site
  switched on, an app installed, an uploaded program created) would answer no
  one, also not the web server, and a site created there would not be limited
  by the table. CelikPanel's record of the table is not read by alpha.161,
  and Problems now has none of these lines there.
- **A server's owner who wants the earlier state** removes the table with
  the three lines under "What this release does not change" and may delete
  the files named there. Installing this release again respects that
  choice: Problems now says the table is off and offers Turn on again.

## Known limits

- **On Ubuntu 24.04** (and wherever systemd lacks BPF support), a site's
  program can hold a free port of a service of this server while that
  service restarts, so the service cannot start until the port is let go.
  It receives nothing from programs of this server there. Problems now names
  a site whose programs listen on ports that are not theirs; `sudo ss -ltnp`
  shows which program holds the port.
- **Unix sockets are outside this table:** their file modes decide, as
  before.
- **Requests a proxy-type site forwards to a host name** are made by the
  web server, not by the site's account, so this table does not judge them.
- **The shared PHP service** is the distribution's own unit and keeps the
  capabilities the distribution gives it; the limits CelikPanel writes into
  a site's own units do not change it. In the one test made, its traffic was
  still judged by the table.
- **Where the DNS resolver this server uses is the product's own DNS
  server,** a site's DNS answers that need TCP fail.
- **The mail sign-in ports stay open to websites,** at most four new
  connections at a time per site: a mailbox on this server is protected by
  its password, as it is from the internet.
- **The start of the local port range** is read when the table is written.
  After the server's owner lowers it, a site's program can refuse some local
  clients until CelikPanel writes the table again (within about five and a
  half minutes while the panel runs, at once with Try again).
- **When the very first load fails,** nothing tries again by itself until
  Try again or the panel's next start; the line in Problems now says so.
- **After a "Turn on again" that fails,** the line can change at the next
  read to the "turned off" line, though the file still fails.
- **The line for a changed file** says CelikPanel loads the file as it is,
  also while the table is not loaded.
- **The line for a site that tried many ports** also counts ports on which
  only its program's answers were refused, and a line about a refused port
  does not say when that port was one the site's own program had opened.
- **Problems now shows one line per site and port** (at most 20, then how
  many more); a site that tried more than ten ports shows one line instead,
  with the first ten.
- **The port-25 block** names both ways to send mail; it does not tell which
  of them this server offers.
- **The holder of a port** is named by its kind (root, a system service,
  another website's program, another account's program), not by its
  account.
- **Arch Linux is experimental:** this release was not tried on it.
- **The known limits of alpha.161 stay as they were**
  ([alpha.161 release notes](RELEASE-NOTES-v0.1.0-alpha.161.md)).

## Checked in the lab

On 9 December 2026 (02:22–04:10 UTC), a Debian 13 server (nft 1.1.3,
systemd 257) and an Ubuntu 24.04 server (nft 1.0.9, systemd 255) were
updated on the owner's path in 1 min 17 s and 1 min 26 s, with nobody signed
out, nothing restarted (every process the same before and after) and no
visitor answer lost (5,178 polls during the run). The table was put in place
by itself 4 min 01 s after each panel's start, with no line in Problems now
in that window. It came back within 18 to 27 seconds after flushes, was
written again 2 min 42 s after its file was deleted (the table stayed loaded
meanwhile), and was loaded 3.93 seconds after a reboot, before every site's
program.

From a site's own PHP service, the shared PHP service, a program and a
scheduled task, the closed ports, other sites' program ports and the
metadata address were refused at once, while the databases (over TCP and
the socket), the web server, DNS, signed-in mail on 587 and outside
addresses kept working, and a WordPress install ran. A site listening on
another site's port received nothing; the program answered again after
Start. An exact entry in the owner's file opened Redis to one site alone;
entries for ports that cannot be opened opened nothing. Turn on again
loaded the table and turned both units on. A new site and its deletion, the
lines for a site listening on ports that are not its own and for kernel
settings, an unreadable record rebuilt, DNS over TCP refused at the DNS
server's address, and a kept connection to the web server across flushes
were checked.

- **The lab ran on the build before the last round of corrections.** What
  it met was corrected after it. The check of the final build (below) saw
  most of the corrected answers on real servers; a hosting save while another
  program holds the site's port, the ending of a refused line and the
  port-25 block's two ways are proven by tests only. What it met: an English
  sentence a Turkish customer read when an environment value was refused; a
  hosting save while another program held the site's port answered with an
  internal error; a refusal told the person to choose a port no screen lets
  them choose; the end of Try again counted another site's line; "not yet
  limited" was said while the table was loaded but the panel had no record
  of it; the cache lines carried SSH's sentence; every refused line ended
  with a sentence about a program's answers; an alert's title lacked its
  port; the port-25 block named only this server's port 587.
- **A return to alpha.161 was not tried there:** the lab has no way to put
  the earlier release's panel and helper back over this build (the update
  screen only goes forward, and earlier runs went back only by resuming an
  older snapshot of the whole machine).
- **Also not run:** a running program whose port could not be written to the
  table; a server without its own port 587; two records naming one port; a
  step cut between writing the boot unit and turning it on; a program still
  under the web server's account; a site recorded on 1924; a true first load
  that fails (an approximation was run); the DNS server restarting while the
  table is written, and the 24-hour keep of its addresses; a kept database
  connection and untracked loopback; containers, VRF, 500 sites, a connection
  flood and a real cloud's metadata service; Arch Linux.

**The final build was checked on 10 December 2026** (18:19–19:01 UTC). It
was installed on the owner's path on a Debian 13 server and an Ubuntu 24.04
server running alpha.161. The update took 1 min 15 s on Debian and
1 min 23 s on Ubuntu. Nobody was signed out, nothing was restarted (every
process was the same before and after), and no visitor answer was lost
(1,524 polls on each server). The table was put in place by itself
4 min 01 s after each panel's start, with no line in Problems now in that
window. An owner's file made by hand before the update, as "Before
updating" says, was kept byte for byte and loaded with the table. The `ss`
command of "Before updating" found the site holding the shared cache's
port, and an entry added by hand later survived the panel's own writes.

From a site's PHP service and from a site with its own program on both
servers, the panel's ports, other programs' ports and the cloud metadata
address were refused at once, while the site's own port and its databases
answered. Problems now and the alerts were read in Turkish and English for:
an environment name given twice, a port held by root, the shared cache, a
table loaded without its record, the table turned off for the next restart,
and the table removed by the owner with the three lines above. Each said who
acts and what to do, and Try again and Turn on again each finished with one
press. Not run this time: a reboot, a flush or a deleted file followed by
the guard's return (run on 9 December), a return to alpha.161, Arch Linux,
a hosting save while root holds the site's port, a Turn on again that fails,
and the rest of the earlier lab.

## Evidence

No schema change: schema stays 82 (no migration, no new table, no new
setting). The helper keeps its record of the table as a file in its existing
private state directory (`sandbox/reach-model.json`); an unreadable one is
moved aside and rebuilt from the server. New optional fields on the helper's
answers and the panel's requests; an older helper answers that it does not
have the step, and Problems now says the table was not put in place. The
risk summary's digest does not change. Release sequence 161 → 162. The
page's first-load path: 358.30 KiB of its 361 KiB ceiling, 111.26 of its
112 KiB ceiling compressed; that ceiling is not raised. No existing ceiling
of a screen part was raised: the Turkish words of the Programs tab stand
under their alpha.161 ceiling of 55.75 / 14.375 KiB (55.59 / 14.26 KiB). The
new words are in six new parts, each with its own ceiling (raw /
compressed): 7 / 2.4, 8.5 / 2.75, 6 / 2.5, 6 / 2.5, 2.75 / 1.375 and
6.5 / 2.5 KiB.

Tests by part:

- The table's rules, judged packet by packet in every connection state:
  `TestReachFlowMatrix`, `TestReachEveryRuleIsPinned`, `TestReachVerdicts`,
  `TestReachRefusalsResetTCP`, `TestReachOwnerAnyNeverOpensClosed`,
  `TestReachOwnerAllowOpensOnlyThree`, `TestReachOwnerListenGivesNothingOnNever`,
  `TestReachClosedPortsOneSource`, `TestReachClosedListAndPanelListen`,
  `TestReachRulesetPinned`, `TestReachSynCookiesAlways`.
- The guard and the units: `TestReachGuardLoadsTheTableAgain`,
  `TestReachGuardDoesNothingWhenOff`, `TestReachGuardWithoutNFT`,
  `TestReachGuardTextPinned`, `TestReachGuardUnitAndTimer`, `TestReachUnitText`,
  `TestTheMailGuardHasNoReachLine`.
- The owner's choices and the helper's record: `TestReachTurnedOffByOwner`,
  `TestReachLostRecordKeepsTheOwnersOff`, `TestReachMaskedTurnOnChangesNothing`,
  `TestReachDeletedFileIsNotOff`, `TestReachOwnerChangedFile`,
  `TestReachOwnerFileCreatedPrivate`, `TestReachUnreadableRecordIsRebuilt`,
  `TestReachLoadedButNotRecorded`, `TestReachUnwritableRecordWhileLoaded`.
- Entries before a program starts and a site is made:
  `TestReachEveryProgramStartWritesItsEntry`,
  `TestReachControlStartsWriteTheEntryFirst`,
  `TestCreateSiteReachEntryRightAfterTheAccount`,
  `TestReachNewSiteAccountRefusedOnlyWhileOn`, `TestReachSyncOnePortOneAccount`,
  `TestReachFreedPortGivenToAnotherSite`.
- Problems now: `TestReachProblems`, `TestReachProblemsHaveWordsAndOrder`,
  `TestReachSeenLines`, `TestReachSeenNamesWhatThePortIsAndOffersNothing`,
  `TestReachFailedLoadStaysSaidOverReads`, `TestReachNotInPlaceAfterTheStep`,
  `TestReachAgentWithoutTheStepIsALine`, `TestReachLoadedButNotRecordedIsSaidTruthfully`,
  `TestReachCachePortsAreOwnerOpenable`, `TestSiteReachCard`.
- What a person reads: `TestAppReachRefusalIsACode`,
  `TestHostingSaveRefusedByReachIsCodedAndThePreviousConfigurationIsInForce`,
  `TestHostingSaveWhileRootHoldsTheRecordedPortIsTheReachRefusal`,
  `TestNodeEnvReasonsAreTheScreens`, `TestNodeEnvRefusalsAreWordedForEveryRole`,
  `TestServiceAppFailedMessageIsTheAdministratorsWhereTheReasonIsWorded`,
  `TestAppAccountMoveNotPutBackIsSaidByItsOwnReason`; the screens, in English
  and Turkish: `web/tests/reach-r4a.test.mjs`,
  `reach-mail-card-r4a-mounted.test.mjs`, `reach-fix7.test.mjs`,
  `reach-fix8.test.mjs`, `reach-fix9.test.mjs`,
  `service-apps-reach-r4a-mounted.test.mjs` and
  `remote-state-mounted.test.mjs`.
- The rendered file is accepted by `nft -c -f` (nft 1.1.3), and the
  configuration matrix checks it with each supported system's nft.
