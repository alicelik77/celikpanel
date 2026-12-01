# v0.1.0-alpha.153

[Türkçe](RELEASE-NOTES-v0.1.0-alpha.153.tr.md)

> **Published** on 2026-12-01 (UTC): release commit `24ecc8b9b`, GitHub pre-release at 07:14:53Z, download portal at about 07:18Z (public check 27/27).

**A security release: the database tools, phpMyAdmin and phpPgAdmin, open
from the panel in a window of their own, on port 1924 of the panel's host
name, and are no longer served under the panel's own address.** One
correction comes with it: a panel start no longer mistakes Postfix's own
service processes for another program on ports 465 and 587. Nothing else
is added. The panel's database layout does not change. **Only the
owner updates installed panels, from the panel's own update screen.**

## Updating from alpha.152

1. Update from the panel's own update screen, as before.
2. **The panel's database layout does not change** (it stays schema 81).
   An update that fails before the new panel has started returns to
   alpha.152 by itself. A completed update is not taken back; see "Going
   back to alpha.152" below.
3. **TCP port 1924 must reach the server** for the tools to open; read
   "Before updating" below. Nobody is signed out, and nothing of a
   customer's is restarted, reloaded or interrupted.

## What this release gives

- **The database tools open from a domain's Databases page.** In the
  **Database web tools** box, **Open phpMyAdmin** (MariaDB) and **Open
  phpPgAdmin** (PostgreSQL) open the tool in a window of its own, at
  `https://<the panel's host name>:1924/`. Administrators, resellers and
  customers open them; team members and API tokens cannot.
- **In every earlier release the tools did not work when opened from the
  panel.** From alpha.1 to alpha.152 the panel served them under its own
  address and with its own page rules, which block the scripts phpMyAdmin
  needs and the frames phpPgAdmin is built of.
- **The tools are no longer served under the panel's own address.** Before
  this release a fault in a tool's pages could run under the panel's address, as
  the signed-in person, and a website or service on the panel's host name
  could read a person's sign-in to a tool or put its own sign-in into the
  person's browser. Now the tools have their own address (the panel's host
  name with port 1924), and their sign-in cookies stay in the panel; see
  "How the tools are protected".
- **A panel start no longer closes the sites' way to this server's own
  mail submission by mistake.** Since alpha.150 the tasks and programs of
  hosted sites may send mail through this server's own ports 465 and 587
  while those ports are CelikPanel's own Postfix services, and the panel
  decides that at each of its starts. A start (also the one an update
  makes) that fell on a moment when Postfix was serving a connection there
  took Postfix's own service process for another program and closed the
  two ports to sites; their tasks and programs could then not send mail
  through this server until the next panel start. Now a process counts as
  Postfix's own when it is Postfix's master process or a service process
  that master started on the same socket. Any other program listening
  there still closes the two ports to sites, as before. A server left in
  that state is corrected by itself about three minutes after the updated
  panel has started.

## Before updating: what the server's owner should know

- **TCP port 1924 must reach the server.** The tools answer on port 1924 of
  the panel's host name, with the panel's own certificate.
- **CelikPanel's own firewall lets port 1924 in by itself, once.** At least
  three minutes after the updated panel has started, on a quiet server (no
  update just started, no other change of the panel running), the panel lets
  TCP 1924 in through CelikPanel's firewall when all of these hold:
  CelikPanel's firewall is on; phpMyAdmin or phpPgAdmin is installed; the
  panel is served over HTTPS; nothing else holds port 1924 (see below);
  1924 is not let in yet; and the firewall otherwise holds exactly
  CelikPanel's own rules. It is the same firewall update an install makes,
  and it changes only that one port. It happens once per server: the panel
  records it, and if 1924 is closed later, perhaps on purpose, the panel
  does not open it again by itself. If the server stays busy for about an
  hour, the panel tries again at its next start. On a server where a tool
  is installed later, the install lets 1924 in.
- **When the panel does not open the port by itself.** With CelikPanel's
  firewall off nothing is touched; the Databases page says what to let in.
  When the firewall holds changes other than CelikPanel's own rules, or
  1924 was opened once and closed since, Problems now shows "CelikPanel's
  firewall does not let port 1924 in yet" with **Open the port**. That
  button sets the firewall to CelikPanel's own rules, 1924 included: other
  changes made to CelikPanel's firewall outside the panel are replaced by
  it, so leave the port closed if they matter. When the panel could not
  record the opening, the line says so, and the panel does not open the
  port by itself.
- **A firewall in front of the server** (at the provider, or on your own
  network) is not CelikPanel's: the server's owner lets TCP 1924 in there.
- **The Databases page checks the port from the browser.** Where a tool is
  installed, the Database web tools box checks once, by itself, whether
  port 1924 answers from this browser, and says so beside Open. When it
  does not answer, the box names the two causes it cannot tell apart: a
  firewall in front of the server, or a browser that has not yet accepted
  the panel's certificate for port 1924 (it gives the address to open once
  and accept it). The administrator also reads there whether CelikPanel's
  own firewall lets 1924 in.
- **If port 1924 is already in use on the server, nothing of the owner's is
  moved or stopped.** The tools stay closed, CelikPanel's firewall does not
  let 1924 in for them, and Problems now and the Databases page say who
  holds the port and what to do:
  - **the panel itself listens on 1924:** change the panel port (Settings,
    Panel, Panel port); after the panel has restarted on its new port, the
    tools open;
  - **a Node.js site's port is 1924** (a site can have it only if it was
    given that port before alpha.142): the site keeps its port and its
    program keeps running; its web server configuration, certificate
    renewal, suspension, SSL, alias and mail certificate changes and its
    limits work as before. To open the tools, save that site's Node.js
    settings again: it gets a free port from 3001 to 3999, and its program
    must then listen on that port; then press **Try again**. Saving that
    site's Node.js settings for any other reason gives it a new port too;
  - **another program listens on 1924:** the server's owner stops it or
    moves it (`sudo ss -ltnp 'sport = :1924'` shows which), then presses
    **Try again**; the panel then takes the port inside its own process and
    changes nothing on the server.

  If CelikPanel's firewall still lets 1924 in while a site or another
  program holds it, the line says so and offers **Close port 1924**; the
  panel does not close it by itself.
- **A panel served without HTTPS** does not open the tools; the box says
  so and how the server's owner turns HTTPS on.

## What to expect after updating

- **The update ends no sign-in and restarts, reloads or interrupts nothing
  of a customer's:** no program, no scheduled task, no PHP pool, no web
  server, no database session. While it runs the panel is not available;
  hosted sites, mail, DNS and databases keep running. The update page
  reaches its end by itself, as before. At its first start the new panel
  opens port 1924 inside its own process; at least three minutes later it
  may let 1924 in through CelikPanel's firewall once, as described above
  (one update of CelikPanel's own rules, which restarts nothing), and
  records that in one setting.
- **For the first minutes after the update the tools do not open from
  outside the server,** until the panel has let port 1924 in through
  CelikPanel's firewall (in the lab, eight minutes after the updated panel
  had started). In those minutes Open gives an empty window. The
  administrator's box says that CelikPanel's firewall does not let the port
  in yet; a customer's or reseller's box says that port 1924 does not answer
  and names a firewall in front of the server or the certificate, which is
  not the cause in those minutes.
- **About three minutes after the updated panel has started,** the panel
  decides again, as at every start since alpha.150, whether hosted sites
  may reach this server's own ports 465 and 587. Where an earlier start
  had closed them by mistake, they open again: only CelikPanel's own rule
  for the sites' outgoing mail changes, and nothing is restarted.
- **About five minutes after the updated panel has started,** the panel
  looks once more, as after every update since alpha.150, at the sites that
  are still outside their limits; a site inside its limits is not touched
  (see the alpha.151 release notes).
- **The tool asks for the database's own user and password,** as before.
  phpMyAdmin shows only the databases that user may use. phpPgAdmin lists
  every database on the server by name, owner and size, as PostgreSQL
  itself shows them to any database user; a database created since
  alpha.141 accepts connections only from its own users (see the alpha.141
  release notes).
- **Pressing Open again** in the same panel sign-in finds the tool still
  signed in: it does not ask again while that panel sign-in lasts. In
  another browser, or after a new sign-in to the panel, the tool asks
  again.
- **What ends a tool's window.** A tool closes with the panel sign-in it was
  opened from: signing out of the panel; a password change, which ends the
  account's sign-ins; "Log in as" (the tools the administrator had open) and
  "Return to my account" (the tools opened inside "Log in as"); the panel's
  idle setting (see the next point). It also closes when the tool is
  removed, when the panel restarts (also at a later update), when the
  browser reaches the server from another network address, and 24 hours
  after it was opened; while the account is suspended or the licence is not
  active, its requests are refused. The window's next click shows a short
  page that says the tool's sign-in has ended and where to open it again;
  after a password change, for example: "Your sign-in to the panel has
  ended, so the tool is closed too. Sign in to the panel, then open the tool
  again from Databases." After signing in where the page asks for it, one
  press of Open continues.
- **What counts as use for the idle setting.** Work in a tool counts as use
  of your panel sign-in: sending a form or a query, opening a page of the
  tool yourself, and the requests phpMyAdmin itself sends for each page it
  shows. A phpMyAdmin page that is set to refresh by itself (the process
  list with auto refresh on, for example) keeps sending such requests, so
  while it stays open the idle setting does not end that panel sign-in.
  Close the tool's window when you leave the computer; a tool's window ends
  24 hours after it was opened at the latest.
- **Files above 1 MB** go through the panel's own **Import** of the
  database on the Databases page; the tools take files up to 1 MB, and the
  box says so.
- **A browser that blocks the new window** gets a link under the button,
  valid for one minute.
- **An address of the tools from before the update** (a bookmark, or a page
  of an earlier release still open) opens the panel's Databases page, with
  the Open buttons.

## How the tools are protected

The tools open only from a signed-in panel page: **Open** asks the panel
for a one-time pass, which works once, for one minute, only in the same
browser with the same panel sign-in, for that tool and that host name.
Every request of a tool is checked again against that panel sign-in (the
account, a suspension, the licence, the role, "Log in as" and the
administrators' address list) and must come from the network address the
tool was opened from. The tools' own sign-in cookies never reach the
browser: the panel keeps them for that panel sign-in and that tool, and
the browser's cookies never reach a tool. Requests sent from other
websites are refused, the tool's window cannot reach the panel's window,
and a visitor without a panel sign-in sees only a short page that says
where the tools are opened from.

## What this release does not protect against

- **A website or service on the panel's own host name** receives the
  panel's sign-in cookie and the tools' cookie, whatever its port: a
  browser sends cookies by host name, not by port. With both cookies it
  reaches an open tool of the person only from the person's own network
  address (the same shared connection, the same VPN exit, the same IPv6
  network); from elsewhere the tools' cookie is refused. With the panel's
  cookie alone it can act as the person in the panel from anywhere, as in
  alpha.152, and so also open the person's tool sign-in. That host name
  should serve the panel alone.
- **A fault in a tool's own pages** can do whatever the database sign-ins
  open in either tool can do (both tools share one address), can sign the
  person out of the panel, and can show a look-alike page in its own
  window. It cannot act in the panel.
- **The tools' local server on the server** answers every account of the
  server, a program of a hosted site included, as in alpha.152: such a
  program reaches the tools' sign-in pages and the packages' own files,
  and signs in only with database credentials it already holds. It cannot
  use a person's open tool sign-in.
- **A page at another address of the same site** (another host name under
  the same domain, another port of this one) can still send the person to
  an address of an open tool, as a link or a window it opens. It cannot
  read the answer; what such a request may change rests on the tools' own
  protections.
- **A browser that sends no fetch metadata headers** (an old or unusual
  one) can still use the tools; for it, requests from another address of
  the same site are not told apart from its own, and only sending a form
  or a query counts as use of the panel sign-in.

## Going back to alpha.152

- **An update that fails returns to alpha.152 by itself** and leaves
  nothing of this release behind: the tools' port is opened and the
  firewall step runs only when the new panel really starts, and the
  firewall step waits at least three minutes after that.
- **A completed update is not taken back.** The panel offers no way back,
  and the release's `rollback.sh` refuses a completed update.
- **Do not bring alpha.152 back by hand.** If it were brought back, it
  would serve the tools under the panel's own address again (where they
  do not work, as before) and accept 1924 as a port again. Port 1924 could
  stay let in through CelikPanel's firewall until that release's next
  firewall update (an install, a removal, a change on the Firewall page)
  takes it out; nothing listens there meanwhile. It ignores the setting
  this release wrote; when this release returns, it reads it again, so it
  does not open 1924 by itself a second time. A tool window of this
  release stops working; the panel's own page works. alpha.152 would
  decide the sites' way to ports 465 and 587 again at its own start, by
  its own rule, and could close it by mistake as before.

## Known limits

- **An open phpMyAdmin window can keep the panel sign-in past the idle
  setting.** phpMyAdmin sends requests of its own for every page it shows
  and for pages set to refresh by themselves, and the panel counts them as
  use. While such a window stays open and keeps sending, the idle setting
  does not end that panel sign-in; the window itself ends 24 hours after it
  was opened.
- **A browser that has not accepted the panel's certificate for port
  1924** shows its own certificate warning in the tool's window, and the
  box's check says that the port does not answer. Open the tools' address
  that the box gives once, accept the certificate as for the panel, then
  press Open again.
- **A program the panel does not know about** that uses port 1924 but is
  not running at the moment the panel starts (or at Try again) cannot be
  seen: the panel then takes the port for the tools, and that program
  cannot listen on it while the panel runs. Such a program should use
  another port.
- **Files above 1 MB** cannot be imported through phpMyAdmin; use the
  panel's own Import. phpMyAdmin's own page names a larger limit; a file
  above 1 MB sent there is answered with the web server's plain "413 Request
  Entity Too Large" page.
- **One tool at a time in a browser.** Opening the other tool closes the
  first tool's window; that window says so at its next click.
- **After signing out of the panel, "Log in as" or "Return to my account"**
  the closed tool's page names three possible causes (the sign-in was idle,
  the panel restarted, or the window belongs to another sign-in) and not the
  one that happened. What it tells you to do is right: open the tool again
  from Databases.
- **phpPgAdmin's page keeps one small cookie of its own in the browser:**
  which branches of its tree are open. It holds no sign-in. The browser
  sends it to the panel and to websites on the panel's host name like any
  cookie of that host name; no tool receives it.
- **A tool's window works only from the network address it was opened
  from**: after a change of network (another Wi-Fi, a mobile connection, a
  VPN), press Open again.
- **The tools' sign-ins live in the panel's memory.** A restart of the
  panel, a later update included, ends every open tool window, and the
  tool asks for its database sign-in again at the next Open. The panel
  keeps at most ten tool sign-ins per account and 1000 in all; beyond that
  the one used least recently is dropped, and its tool asks for its
  sign-in again.
- **phpPgAdmin lists every database on the server** by name, owner and
  size to every database user who signs in to it, as PostgreSQL does. It
  opens only the databases that user may connect to.
- **A panel start that falls on the moment Postfix itself stops or
  restarts** still finds ports 465 and 587 without CelikPanel's own
  Postfix on them and keeps them closed to sites until the next panel
  start; the panel says on its screens that sites cannot send mail through
  this server, and why.
- The open list of alpha.152 stays open where this release does not close
  it ([alpha.152 release notes](RELEASE-NOTES-v0.1.0-alpha.152.md)). Its
  point that the database tools are served under the panel's own address
  is closed by this release.

## Checked in the lab

Lab check finished: two runs on the pair of test servers, a Debian 13 server
and an Ubuntu 24.04 server. The first run, on 30 November 2026, stopped on
two defects: nobody could sign in to phpMyAdmin on Debian 13 (the tools'
cookie store dropped the cookies that phpMyAdmin 5.2.2 names with a
`__Secure-` prefix), and a panel start closed ports 465 and 587 to the
sites. Both were corrected, and the second run, on 1 December 2026 between
about 01:35 and 03:41 UTC, checked the corrected release. Both servers
started on alpha.152 with an administrator, a reseller and a customer signed
in, and were updated through the panel's own update page. The browser was
Chromium. The figures below are as measured in the second run; what the lab
met is in "Known limits".

- **The update** brought the panel back 69 seconds after the press on Debian
  13 and 87 seconds on Ubuntu 24.04, and each page said by itself that it
  had finished. Nobody was signed out. A reader outside asked a site of each
  server every few seconds: 105 rounds, no answer lost. The web server, PHP,
  the sites' programs, MariaDB and PostgreSQL kept their processes and start
  times. A second update, between two builds of this release, also ended by
  itself and signed nobody out.
- **The three sign-ins the first run stopped on:** a customer signed in to
  phpMyAdmin on Debian 13 and on Ubuntu 24.04 and to phpPgAdmin on Debian 13
  and ran queries in each.
- **The tools through the door:** a customer, a reseller and the
  administrator browsed, selected, changed, created and dropped, exported
  and imported (under 1 MB) in both tools on Debian 13; a customer and the
  administrator in phpMyAdmin on Ubuntu 24.04, also in Turkish. The
  browser's console showed no blocked content.
- **The tools' cookies stayed in the panel:** about 1,400 answers of the
  door carried no cookie of a tool. The browser held the panel's cookie, the
  door's cookie and the one cookie phpPgAdmin's own page writes (see "Known
  limits").
- **The firewall step:** port 1924 was not let in during the first minutes
  and was let in by itself eight minutes after the panel's start on both
  servers, once; CelikPanel's firewall differed from before only by that
  port, and was identical after the second update. Closed again by hand and
  the panel restarted: it stayed closed, Problems now showed the line with
  **Open the port**, and one press opened it. With another program on port
  1924 the panel said so, named the command and offered **Close port 1924**.
  With the port closed in front of the browser, the box said that the port
  does not answer and gave the address to open once.
- **What ends a tool's window:** signing out, a password change, "Log in as"
  and "Return to my account", a panel restart and removing the tool each
  closed the tool at its next click; pressing Open again in the same sign-in
  found the tool still signed in, another browser was asked.
- **The idle setting:** a reseller who ran a query every few minutes stayed
  signed in. A customer's clicks on phpMyAdmin's ordinary links each counted
  as use, and an administrator who left phpMyAdmin's process list on auto
  refresh stayed signed in past the idle setting; see "Known limits".
- **Refused at the door:** a pass used a second time, after a minute or in
  another browser; both cookies from another network address; another
  account's cookies; requests from another website; a background script; a
  cookie planted for the tool by a website on the panel's host name, which
  never reached the tool. A website on the panel's host name received the
  panel's and the door's cookies and, with the panel's cookie alone, opened
  the person's tool sign-in from another machine, as "What this release does
  not protect against" says.
- **Ports 465 and 587:** on alpha.152 the defect was produced at the first
  try, and five sends of a site's every-minute task were lost. On this
  release the panel was started four times, two of them while a Postfix
  service process was serving on the port, and decided each time that the
  ports are Postfix's own: 76 sends, 76 arrived. A program that is not
  Postfix's, given Postfix's listening socket, was found, and the ports were
  closed to the sites until it was gone and the panel had started again.
- **An update made to fail** (Debian 13, from alpha.152): the server
  returned to alpha.152 by itself and the page said so; nothing listened on
  port 1924, the firewall was unchanged and no setting of this release had
  been written.
- **Not checked in the lab:** a hosted Node.js site already on port 1924
  (the pair has none); the panel's own port set to 1924; a panel served
  without HTTPS; a browser that has not accepted the certificate on port
  1924; a reseller in the tools on Ubuntu 24.04; planting a tool cookie on
  Ubuntu 24.04; framing a tool from another page (headers only); the webmail
  and user-guide windows after the update; browsers other than Chromium.

## Evidence

No schema change: no file under `internal/db/migrations/` changes; the
layout stays 81. One settings row, `dbtools.firewall_opened` in
`panel_settings`, written once, by the real start's firewall step, when it
lets 1924 in by itself or first finds it let in (never by the start
check); an older release ignores it. Otherwise only what existed before is
written: the session's last use when a tool request is use as described
above, and the Problems now lines and their alert mail. The one-time
passes, the tools' sessions and the tools' cookies live in the panel's
memory. New Problems now kinds: `dbtools_port_panel`,
`dbtools_port_site`, `dbtools_port_other`, `dbtools_port_unchecked` (the
check for a Node.js site on 1924 could not be read, so the port was not
taken; Try again) and `dbtools_firewall`. The page's first-load path is
unchanged in its ceilings and measures 110.83 KiB compressed (357.51 of
361 KiB raw; ceiling 111 KiB compressed); the Databases page's part, which
carries the tools' box and its words, measures 49.75 KiB compressed
(147.40 KiB raw; ceilings 80 and 280 KiB).

Tests by part:

- The door and its paths: `TestDBToolsDoorOpensAToolForEachRole`,
  `TestDBToolsDoorAnswersOnlyItsOwnPaths`,
  `TestDBToolsDoorTakesOnlyCleanPaths`,
  `TestDBToolsDoorTakesSameSiteOnlyAsTopLevelNavigation`,
  `TestDBToolsDoorSaysWhenTheToolDoesNotAnswer`,
  `TestDBToolsPanelOriginRedirectReadsNoCookie`,
  `TestDBToolsPingAnswersOnlyThePanel`,
  `TestDBToolsPanelPagesNameTheDoorAndCutWindows`,
  `TestDBToolsStatusSaysWhyAndWhoActs`.
- The pass and the checks on every request:
  `TestDBToolsPassIsSpentBoundAndShortLived`,
  `TestDBToolsPassIsRefusedWhereTheToolsAreNot`,
  `TestDBToolsPassSaysWhenThePanelHasNoHTTPS`,
  `TestDBToolsSessionIsReadmittedOnEveryRequest`,
  `TestDBToolsSessionEndsWithLogInAs`,
  `TestDBToolsToolPollingDoesNotKeepThePanelAwake`.
- The tools' cookies: `TestDBToolsCookiesStayInThePanel`,
  `TestDBToolsCookieJarEndsWithThePanelSession`,
  `TestDBToolsCookieJarIsBounded`,
  `TestDBToolsCookieJarKeepsOtherAccountsAndHonoursMaxAge`,
  `TestDBToolsJarKeepsPrefixedToolCookies`,
  `TestDBToolsJarKeepsEachPrefix`, `TestDBToolsJarNameRule`.
- Ports 465 and 587 (the agent):
  `TestSubmissionPostfixChildIsPostfixsOwn`,
  `TestSubmissionForeignHoldersStayTheOwners`,
  `TestSubmissionHolderGoneBetweenReads`,
  `TestSubmissionSocketWithoutHolderIsUnknown`,
  `TestSubmissionHolderPins`, `TestProcStatCommPPID`.
- The port and the start: `TestDBToolsListenerNeverStopsThePanel`,
  `TestDBToolsDoorNeverTakesASitesPort`,
  `TestDBToolsDoorNeverBindsOnAnUnreadSiteCheck`,
  `TestDBToolsDoorStaysStoppedWhileThePanelStops`,
  `TestDBToolsDoorStartsOnlyAfterTheStartupGate`,
  `TestDBToolsPortIsReserved`, `TestDBToolsPortKeepsASiteThatHoldsIt`,
  `TestNodeVhostKeepsASiteOnTheToolsPort` (the agent),
  `TestNodePortRefusalKeepsASiteOnTheToolsPort`.
- The firewall: `TestDBToolsFirewallStepWaitsAndSyncsOnce`,
  `TestDBToolsFirewallStepOpensOnlyItsPortOnce`,
  `TestDBToolsFirewallRowIsIgnoredByOtherReaders`,
  `TestDBToolsFirewallPortFollowsTheTools`,
  `TestDBToolsFirewallLetsThePortInOnlyWhileTheDoorCanUseIt`,
  `TestDBToolsFirewallLineGoesWhenThePortIsLetIn`.
- What stays as it was: every existing sign-in, sign-in cookie, sign-in
  key, route, API token, licence, team member and recovery test runs
  unchanged on the panel's own port.
- The page: the web tests of the tools' box (the window opened in the click and cut
  from the panel, the link when it is blocked, the port check and its
  words, the firewall line, no address of the former tools path left, the
  box and its words off the first-load path, both languages).
