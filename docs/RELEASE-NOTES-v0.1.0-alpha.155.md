# v0.1.0-alpha.155

[Türkçe](RELEASE-NOTES-v0.1.0-alpha.155.tr.md)

> **Published** on 2026-12-02 (UTC): release commit `1eddcbeeb`, GitHub pre-release at 16:29:34Z, download portal at about 16:33Z (public check 27/27).

**A security release: an open database tool window no longer keeps the
panel sign-in alive past the panel's idle setting.** Only the person's own
clicks, keys, scrolling and touches in the tool's window, and a page of the
tool the person opens, count as use. A closed tool window names the one
cause, and the tools' pages and the Databases page say what happened, where
the person is. One preparatory step comes with it and changes nothing anyone
sees: the panel can read a site whose PHP runs in a PHP service of its own.
Nothing else is added. The panel's database layout does not change. **Only
the owner updates installed panels, from the panel's own update screen.**

## Updating from alpha.154

1. Update from the panel's own update screen, as before.
2. **The panel's database layout does not change** (it stays schema 81).
   An update that fails before the new panel has started returns to
   alpha.154 by itself. A completed update is not taken back; see "Going
   back to alpha.154" below.
3. **Nothing needs to be done before the update.** Nobody is signed out,
   and nothing of a customer's is restarted, reloaded or interrupted. A
   database tool window that is open during the update closes, as at every
   update; one press of Open continues.

## What this release gives

- **The idle setting holds against an open tool window.** Since alpha.153
  every form or query a database tool sent counted as use of the panel
  sign-in, and phpMyAdmin sends such requests by itself for every page it
  shows and for pages set to refresh by themselves: an open phpMyAdmin
  window kept the panel sign-in alive past the idle setting. Now nothing a
  tool sends by itself counts. What counts is the person's own click, key,
  scroll or touch in the tool's window, reported at most once a minute, and
  a page of the tool that the person opens. A tool window left open ends
  with the panel's idle setting.
- **A closed tool window names the one cause.** Until now its page named
  three possible causes at once, mostly none of them the one that happened.
  Now it says which it was: you signed out; "Log in as"; "Return to my
  account"; nothing was done for the idle setting's minutes; the panel was
  restarted; more tool windows were opened than the panel keeps; the other
  tool was opened in this browser; the window belongs to another sign-in;
  the tool's removal was started or the tool is no longer installed; the
  window's request came without the panel's sign-in cookie; or that the
  cause is not known. The cause is told only to the browser at the network
  address the window was opened from.
- **A tool being removed** closes its windows with the panel's own page
  from the moment its removal starts (Components, a removal together with
  another component, or the security emergency). During a removal an open
  window could meet the web server's bare "Not Found" page.
- **A file larger than the tools take** gets the panel's own page, which
  says that nothing was imported or changed and names the panel's own
  Import, instead of the web server's plain "413 Request Entity Too Large"
  page.
- **The first minutes after a start.** A customer's or reseller's
  Databases page now says that the tools become reachable within a few
  minutes, when CelikPanel's firewall lets their port in by itself, instead
  of naming a firewall in front of the server or the certificate. If that
  step decided not to let the port in, or failed, it says that the
  server's administrator lets it in from Problems now.
- **One tool at a time in a browser** is said beside the Open buttons when
  both tools are installed, and a window closed because the other tool was
  opened says so.
- **A preparatory step for sites whose PHP runs in a service of its own.**
  The panel and its helper on the server can read, show and keep serving a
  site whose PHP runs in a PHP service of its own, which matters only on a
  server taken back to this release from a newer one that set such a
  service up. This release sets up no such service, and on a server without
  such a site nothing anyone sees changes.

## Before updating: what the server's owner should know

- **Nothing needs to be done before the update.** No setting, port or file
  of the server changes.
- **From which releases.** A server on alpha.154 updates as before. A
  server on an earlier release updates directly too; what such an update
  does with sign-ins is described in "Before updating" of the
  [alpha.154 release notes](RELEASE-NOTES-v0.1.0-alpha.154.md).
- **What of alpha.153's "Known limits" this release answers.** An open
  phpMyAdmin window no longer keeps the panel sign-in past the idle
  setting. The closed tool's page names the one cause instead of three. A
  file above what the tools take is answered with the panel's own page
  instead of the web server's plain "413" page (the limit itself stays).
  In the first minutes after a start a customer's or reseller's Databases
  page names the real cause. "One tool at a time in a browser" stays, and is
  now said beside the Open buttons.

## What to expect after updating

- **The update ends no sign-in and restarts, reloads or interrupts nothing
  of a customer's:** no program, no scheduled task, no PHP pool, no web
  server, no database session. While it runs the panel is not available;
  hosted sites, mail, DNS and databases keep running. The update page
  reaches its end by itself, as before.
- **A tool window that was open before the update** closes with the
  panel's restart, as at every update since alpha.153. Its next click
  shows: "The panel was restarted (an update, the server's owner or the
  server itself), so every tool window was closed. Open the tool again from
  the panel; the tool asks for its database sign-in again." One press of
  Open continues, and the tool asks for the database's user and password.
- **As after every update since alpha.150,** about three minutes after its
  start the panel decides again whether hosted sites may reach this
  server's own ports 465 and 587, and about five minutes after its start it
  looks once more at the sites that are still outside their limits; a site
  inside its limits is not touched. The panel's step for port 1924 after a
  start runs as described in the
  [alpha.153 release notes](RELEASE-NOTES-v0.1.0-alpha.153.md).
- **What counts as use of the panel sign-in in a tool's window:** the
  person's own click, key, mouse-wheel scroll or touch there, at most once a
  minute, as on the panel's own pages; and a page of the tool that the
  person opens (a link or a button pressed, an address typed). **What does
  not count:** anything the tool's page sends by itself, such as
  phpMyAdmin's process list on auto refresh or its background requests;
  and reading without touching anything. A person who only reads for
  longer than the idle setting is signed out, as on the panel's own pages.
- **What a closed tool window says,** for each cause (in English; the page
  also says it in Turkish):
  - signing out: "You signed out of the panel, so this tool window was
    closed too. Sign in to the panel, then open the tool again from
    Databases."
  - "Log in as": "This window belonged to your own sign-in, which was set
    aside when you used Log in as, so it was closed. Open the tool from the
    account you are working in now, or return to your own account first."
  - "Return to my account": "This window was opened inside the account you
    left with Return to my account, so it was closed. Open the tool again
    from your own account: Databases, Open."
  - the idle setting: "Nothing was done in this tool window for {n}
    minutes, the panel's idle setting, so it was closed. Open the tool again
    from the panel: Databases, Open." These words are often not seen: see
    "Known limits".
  - a panel restart: the words above.
  - more windows than the panel keeps: "More tool windows were opened in
    this sign-in than the panel keeps (five), so this one, unused the
    longest, was closed. Open the tool again from the panel."
  - the other tool opened: "This window was closed because the other
    database tool was opened in this browser; one tool at a time is open in
    a browser. Open this tool again from the panel: Databases, Open."
  - a window of another sign-in: "This window's sign-in to the tool belongs
    to another sign-in to the panel than this browser's, so it was not used.
    Open the tool again from the panel: Databases, Open."
  - the tool's removal: "The removal of this tool was started on this
    server, so its window was closed. If the tool still opens from
    Databases, open it again there; if it does not, the server
    administrator can install it again under Components." Pressing Open
    while the removal runs says that the tool is being removed.
  - the tool no longer installed: "This tool is no longer installed on this
    server, so its window was closed. The server administrator installs it
    again under Components if it is needed."
  - the panel's cookie missing from the window's request: "This window's
    request came without the panel's sign-in cookie, so this tool window was
    closed. If you are still signed in to the panel, open the tool again
    from Databases; if not, sign in to the panel first."
  - any other ending of the panel sign-in (a password or two-step sign-in
    change, the sign-in's 24-hour end): "Your sign-in to the panel has
    ended, so the tool is closed too. Sign in to the panel, then open the
    tool again from Databases."
  - a cause the panel does not know: "This window's sign-in to the tool is
    not known to the panel, so it was not used. Open the tool again from the
    panel: Databases, Open."
- **From another network address** an open tool window is told only that
  the browser now reaches the server from another network address than when
  the tool was opened; such a request ends nothing and changes nothing.
- **A browser that sends no fetch metadata** (an old or unusual one) is
  signed out after the idle setting even while someone works in a tool in
  it: nothing it sends on the tools' port counts as use.
- **One tool at a time in a browser.** Where both tools are installed, the
  Databases page says: "One tool at a time in a browser: opening phpMyAdmin
  closes an open phpPgAdmin window, and the other way round."
- **The first minutes after a start.** While CelikPanel's firewall step for
  port 1924 still runs and the port does not answer from the browser, a
  customer or reseller reads: "The database tools become reachable a few
  minutes after the panel starts: CelikPanel’s firewall lets their port in
  by itself then. Nobody needs to do anything; press Open again in a few
  minutes." If that step decided not to let the port in, or failed
  (CelikPanel's firewall holds other changes, the port was let in once and
  closed since, the panel could not record the opening, or the firewall
  update failed): "The database tools cannot be reached yet: the server’s
  firewall does not let their port in. The server’s administrator lets it
  in from Problems now." The
  administrator's own line about CelikPanel's firewall is unchanged. On a
  server where port 1924 is already let in, neither line appears.
- **A file larger than the tools take:** "What this page sent is larger
  than this server's database tools take, so nothing was imported or
  changed. Import a larger file with the panel’s own Import: Databases, the
  database, Import. It takes large files in parts." The limit is the tools'
  web server's own, 1 MB unless the server's owner set a larger one; the
  panel adds no limit of its own. An upload the browser stops before it is
  complete gets a page of its own that says nothing was imported.
- **Sites whose PHP runs in a service of their own.** On a server where no
  site's PHP runs in a service of its own, nothing anyone sees changes.

## What this release does not protect against

- **A script on a tool's own page** (a fault in a tool) can report activity
  itself, and so keep its own person's panel sign-in and tool window alive
  while that window is open. It can already act as that person inside the
  tool. It cannot act in the panel.
- **A website or service on the panel's own host name** cannot make a
  browser report activity for a tool. With the panel's cookie and the
  tools' cookie together, from the person's own network address, it can
  report activity from a server, and so keep those sign-ins alive while it
  reaches the person's open tool there. From any other address it is told
  only that the address is not the one the tool was opened from, and
  nothing changes.
- **A tool page that gets no activity script** counts less, never more:
  the person's clicks and keys in that window do not keep the sign-in; only
  a page of the tool the person opens there does. This happens when the
  page's head does not end within its first 256 KiB, when the panel is not
  sure where the head ends (unusual markup), when the answer is a
  download, compressed or not a web page, and when 32 tool
  pages are being read at once on the server or 4 from the same network
  address. Those 4 are shared by everybody who reaches the panel from that
  address (for IPv6, the same /64 network). A client that does not read its
  answers holds its places until sending to it fails, so several such
  addresses, each with a tool sign-in of its own, can take all the places
  for a while; the pages then arrive without the script.
- **The points of the alpha.154 notes under "What this release does not
  protect against" stay as they were:** a website or service on the
  panel's own host name can sign the person out, put a cookie into the
  browser that makes the next request refused, reach an open database tool
  of the person from the person's own network address, and use the cookie
  alone for the hour after a direct update from a release before
  alpha.152; a script on the panel's own pages can act as the person; and
  alpha.153's points: a fault in a tool's own pages, the tools' local
  server on the server, a page at another address of the same site, and a
  browser that sends no fetch metadata headers
  ([alpha.154 release notes](RELEASE-NOTES-v0.1.0-alpha.154.md)).

  That host name should serve the panel alone.

## Going back to alpha.154

- **An update that fails returns to alpha.154 by itself** and leaves
  nothing of this release behind.
- **A completed update is not taken back.** The panel offers no way back,
  and the release's `rollback.sh` refuses a completed update.
- **Do not bring alpha.154 back by hand.** If it were brought back, its
  tools would count every form or query a tool sends as use again, so an
  open phpMyAdmin window could again keep the panel sign-in past the idle
  setting, and a closed tool window would name three causes again. The
  tool windows of this release would have to be opened again; the activity
  script in a tool page left open would do nothing there. Nothing that
  this release stores needs undoing, and it sets up no site whose PHP runs
  in a service of its own.

## Known limits

- **Someone who only reads** in a tool's window for longer than the idle
  setting, touching nothing, is signed out, as on the panel's own pages.
- **A browser that sends no fetch metadata** is signed out after the idle
  setting even while someone works in a tool in it.
- **A tool page that gets no activity script** (see "What this release does
  not protect against") ends with the idle setting even while someone works
  in it.
- **The cause of a closed window** is kept for 24 hours (at most 2000 on a
  server) and told only at the network address the window was opened from;
  later, or from another address, a closed window says that its sign-in is
  not known.
- **The tools take files up to the limit of their own web server,** 1 MB
  unless the server's owner set a larger one; the Databases page says 1 MB.
  Larger files go through the panel's own Import.
- **One tool at a time in a browser:** opening the other tool closes the
  first tool's window.
- **The first minutes after a start:** the panel's step for port 1924
  first runs about three minutes after its start and, while the server is
  busy, tries again every five minutes for about an hour. If the server
  stays busy that long, the step waits for the panel's next start, and a
  customer's or reseller's Databases page names again the two causes its
  check cannot tell apart: a firewall in front of the server, or the
  certificate.
- **Where the server's owner closed port 1924 again,** a customer's or
  reseller's Databases page says for the first minutes after a panel start
  that the tools become reachable by themselves, although the panel does not
  let that port in a second time. After the panel's step has run (eight and
  a half minutes after the start in the lab) the page says that the server's
  administrator lets the port in from Problems now.
- **The words for an idle end are often not seen.** The first request that
  meets the end is told so, and the window's sign-in is removed with it.
  That request is mostly one the tool's page sends by itself, or the report
  of the person's own press; the click that follows then reads the general
  page that says the tools open from the panel. Opening the tool again from
  Databases continues.
- **A site whose PHP runs in a PHP service of its own** exists only on a
  server that ran a newer CelikPanel release that set the service up and was
  then taken back to this one. On this release such a site keeps serving and
  is shown, but its PHP cannot be changed: every change to its PHP pool, PHP
  settings or PHP version and its deletion are refused before anything is
  written, with the reason. The server's administrator reads the service's
  name, its two files and the commands that stop and remove it. The way out:
  install again the release that set it up, or stop and remove that service
  on the server; once it is gone, choosing the site's PHP version again on
  its PHP settings page gives the site this release's own PHP pool, and the
  site can be deleted as any site. Until then a change to such a site's PHP
  from any panel screen is refused. Two things are not as they should be
  once the service is gone: the site's pool page says only that the pool
  configuration is not available, not why; and the PHP settings page does
  not let the version the site already has be chosen again, so on a server
  with a single PHP version another version is installed under Components
  first and then chosen.
- **The security emergency** on a PHP version also stops the sites' own PHP
  services of that version, but does not lock them: they start again if
  the server restarts while the emergency lasts, and the emergency's result
  says so.
- **An unfinished move of a site's PHP by a newer release** is kept as it
  is: this release neither finishes nor undoes it, and until it is finished
  no other site is moved into its limits. The site's card and Problems now
  say so.
- The open list of alpha.154 stays open where this release does not close
  it ([alpha.154 release notes](RELEASE-NOTES-v0.1.0-alpha.154.md)).
  alpha.153's known limits that an open phpMyAdmin window keeps the panel
  sign-in past the idle setting and that the closed tool's page names three
  causes are closed by this release, and so is the web server's plain
  "413" page for a file above what the tools take.

## Checked in the lab

Lab check finished: one run on the pair of test servers, a Debian 13 server
and an Ubuntu 24.04 server, on 2 December 2026, between about 02:10 and
04:10 UTC. Both servers started on alpha.154 with an administrator, a
reseller and a customer signed in, and were updated through the panel's own
update page. The browser was Chromium. The figures below are as measured;
what the lab met is in "Known limits".

- **The update** brought the panel back 76 seconds after the press on both
  servers, and each page said by itself that it had finished. Nobody was
  signed out: the reseller's and the customer's open tabs went on. A reader
  outside asked a hosted site of each server every few seconds and lost no
  answer. The web server, PHP, the sites' programs, MariaDB and PostgreSQL
  kept their processes and start times. A second update, between two builds
  of this release, ended by itself on both and signed nobody out; open tool
  windows showed the words for a panel restart, and one press of Open
  continued.
- **The tools' pages stay whole.** A customer opened phpMyAdmin on both
  servers and phpPgAdmin on Debian 13 and ran a query in each. Every tool
  page, and every frame of phpPgAdmin, carried the panel's one script line
  once, at the end of the page's head, and the script loaded; the browser's
  console showed no blocked content and no script error. A database and a
  table with Turkish capital letters in their names opened whole, on a
  reload and in a new tab; compared with the same page fetched on the server
  itself, only that one line and phpMyAdmin's own per-session values
  differed.
- **The idle setting at 15 minutes:** a phpMyAdmin process list left on auto
  refresh and not touched ended 14 to 15 minutes after the last real act, in
  two runs. A reader who only clicked and scrolled in phpMyAdmin, someone
  who only typed in the query box, and someone clicking through phpPgAdmin's
  frames each stayed signed in for the 20 minutes of the check.
- **What a closed window says:** signing out, "Log in as", "Return to my
  account", the idle end, a panel restart, the other tool opened, the tool's
  removal and a request without the panel's cookie each gave the words these
  notes quote, in English and in Turkish. From another network address the
  window was told only that the address is not the one it was opened from,
  and the person's window went on working.
- **A tool being removed:** the customer's next click, five seconds after
  the removal started, showed the panel's own page and never the web
  server's "Not Found"; Open said that the tool is being removed; installed
  again, the tool opened.
- **Files:** a 1.5 MB file sent to phpMyAdmin got the panel's own page and
  nothing was imported; a 0.5 MB file was imported. With the tools' web
  server set to take 8 MB by the server's owner, the 1.5 MB file was
  imported.
- **The first minutes after a start:** with the record of the port's opening
  removed on a copy of a server, a customer's Databases page said that the
  tools become reachable a few minutes after the panel starts; the panel let
  the port in by itself eight and a half minutes after its start, and the
  tool opened. With the port closed again by the owner, the page said after
  the step that the administrator lets it in from Problems now, and one
  press there opened it.
- **Activity reported from elsewhere:** a script on a website made for the
  run on the panel's own host name was refused and changed nothing; both
  cookies from another network address were told only the address; from the
  person's own address the report counted, as these notes say. Eleven
  reports sent at once: nine counted and two were refused (one had already
  counted in that minute), and a minute later one counted again. Ten refused
  reports from elsewhere did not use up the person's own.
- **A site made to look as if its PHP ran in a service of its own** (by
  hand, on a copy of a server that was thrown away): its pages were read; a
  settings save, a PHP version choice and its deletion were refused with the
  reason, the administrator read the service's name, its files and the
  commands, a customer the plain sentence. With the service removed by those
  commands, the version choice gave the site this release's PHP pool and the
  site served PHP again; a second such site was deleted. On the servers
  themselves, where no such site exists, the PHP screens answered exactly as
  on alpha.154, and a PHP setting was changed and changed back.
- **An update made to fail** (Debian 13, from alpha.154): the server
  returned to alpha.154 by itself and the page said so.
- **Not checked in the lab:** a site whose PHP really runs in a service of
  its own (no release sets one up); a removal that is refused before it
  starts; the Databases page's "being removed" sentence in Turkish; what
  phpMyAdmin's own page shows when its auto refresh meets the idle end;
  browsers other than Chromium.

## Evidence

No schema change: no file under `internal/db/migrations/` changes; the
layout stays 81. No new settings row. The only thing written is the
sign-in's last use (`sessions.last_seen_at`), for the two kinds of use
above; the record of causes, the removal mark and the limits live in the
panel's memory. Nothing of a site whose PHP runs in a service of its own is
written: no unit, configuration, socket, record or web server
configuration. The fields added between the panel and its helper are
additive; an empty value is the shared PHP form, as in every earlier
request. The page's first-load path is unchanged: 357.78 KiB of its
361 KiB ceiling, about 111.0 of its 112 KiB ceiling compressed. The door's
activity script (`/.celikpanel/activity.js`) is served on port 1924 only and
never loaded by the panel's own page. One new screen part, `sitePHPOwn`,
with a budget of 5 KiB (1.75 KiB compressed); it measures 2.75 KiB
(0.82 KiB compressed) in English and 3.05 KiB (0.92 KiB compressed) in
Turkish.

Tests by part:

- What counts as use: `TestDBToolsUseIsOnlyThePersonsNavigation`,
  `TestDBToolsActivityReportIsTheOnlyOtherUse`,
  `TestDBToolsToolPollingDoesNotKeepThePanelAwake`,
  `TestDBToolsActivityScriptIsTheDoorsConstantFile`,
  `TestDBToolsActivityPathsAreNotThePanels`,
  `TestDBToolsActivityTagIsAConstant`,
  `TestDBToolsPoliciesLetTheSameOriginScriptRun`,
  `TestDBToolsRefusedReportsSpendNobodysLimit`; the web tests of the
  activity script (a report only after the person's own event, at most
  once a minute; after a 401 or a 403 a full minute; none after a 409).
- Where the script goes: `TestDBToolsDoorAddsItsTagOnlyToToolDocuments`,
  `TestDBToolsAsksOnlyDocumentsUnencoded`,
  `TestDBToolsHeadEndFollowsTheTokenizer`,
  `TestDBToolsTagLandsOnTheDocumentsOwnBytes`,
  `TestDBToolsHeadScanNeverPanicsAndKeepsTheBytes`,
  `TestDBToolsHeadScanIsLinear`, `TestDBToolsRewriteHoldsABoundedPart`,
  `TestDBToolsRewritesInFlightAreLimited`,
  `TestDBToolsRewritesShareIsPerClientAddress`,
  `TestDBToolsDownloadGetsNoTag`,
  `TestDBToolsFirstPartIsNoLargerThanTheDeclaredLength`.
- The one cause: `TestDBToolsClosedWindowSaysTheOneCause`,
  `TestDBToolsEndedRecordIsTheHoldersOnlyAndBounded`,
  `TestDBToolsEveryEndNamesItsCause`,
  `TestDBToolsWindowWithoutThePanelCookieSaysSo`,
  `TestDBToolsAnotherAddressIsToldOnlyTheAddress`.
- A tool being removed: `TestDBToolsRemovalClosesTheToolAtOnce`,
  `TestDBToolsEveryRemovalPathMarksTheTool`,
  `TestDBToolsRefusedRemovalClosesNoWindow`,
  `TestDBToolsRemovalMarkOutlivesACancelledRequest`,
  `TestDBToolsRefusedRemovalCallLeavesTrueWords`.
- Files and uploads: `TestDBToolsToolsTooLargeBecomesTheDoorsPage`,
  `TestDBToolsDoorStreamsBodiesWithoutALimit`,
  `TestDBToolsStoppedUploadIsNotTheToolsFault`.
- The first minutes and one tool at a time:
  `TestDBToolsStatusSaysOpeningForEveryRole`,
  `TestDBToolsFirewallStepSaysWhileItRuns`; the web tests of the
  Databases page's tools box.
- Sites whose PHP runs in a service of their own:
  `TestSitePHPPlaceOfReadsTheFormFromTheRecordedSocketOnly`,
  `TestVhostOfAPerSitePHPSiteNamesItsOwnSocketOnly`,
  `TestPerSitePoolConfigIsReadForThePoolPageAndOnlyForItsOwnSocket`,
  `TestPoolPageReadOfAPerSiteSiteNamesOnlyThatSitesPool`,
  `TestAPerSitePHPSiteIsReadFromItsOwnService`,
  `TestAnOversizedPerSiteConfigurationIsRefusedFromItsSize`,
  `TestInspectSitePoolOfAPerSiteSiteReadsItsOwnConfiguration`,
  `TestSitePHPSettingsOfAPerSiteSiteAreReadFromItsOwnConfiguration`,
  `TestTheOwnPHPServiceReadCannotBeSteeredToAnotherSite`,
  `TestAPerSitePHPSiteIsNeverWrittenInTheSharedForm`,
  `TestEveryPoolWriteOfAPerSiteSiteIsRefusedAndWritesNothing`,
  `TestASiteWhoseOwnPHPServiceIsThereIsRefusedWithTheOwnersWay`,
  `TestAVersionChoiceGivesASiteWhoseOwnPHPServiceIsGoneThisReleasesPool`,
  `TestGivingAGoneSiteThisReleasesPoolIsUndoneWhenTheVhostIsRefused`,
  `TestDeletingAPerSitePHPSiteIsRefusedBeforeAnythingChanges`,
  `TestASiteWhoseOwnPHPServiceIsGoneIsDeletedAsAnySite`,
  `TestSecurityEmergencyStopReachesTheVersionsPerSitePHPServices`,
  `TestTheEmergencyLockNamesSitesOwnPHPServicesAsStoppedNotLocked`,
  `TestRestartNeedsCountsASiteOwnPHPServiceAsPHP`,
  `TestALaterReleasesPHPMoveRecordIsKeptAsItIs`,
  `TestALaterReleasesPHPMoveReachesTheCardAndProblemsWithItsReason`,
  `TestSiteAutoMarksKeepALaterReleasesPHPPart`,
  `TestAPerSitePHPSiteCountsAsAUserOfItsVersion`,
  `TestNothingInThisReleaseWritesThePerSitePHPForm`; the web tests of the
  site's card, Problems now and the security emergency's words.
