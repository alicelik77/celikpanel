# v0.1.0-alpha.167

[Türkçe](RELEASE-NOTES-v0.1.0-alpha.167.tr.md)

> **Published** on 2026-12-12 (UTC): release commit `30e013267`, GitHub pre-release at 20:57:38Z, download portal at about 21:01Z (public check 27/27).

**A release that carries another unseen part of the database tool.** This
part is the way the tool is opened: its own door on port 1925, with its own
checks. Nothing is offered and nothing new appears on any screen; on every
server the door stays closed and nothing listens on port 1925. The two PHP
database tools work as before. Port 1925 is kept for the tool: it can no
longer be the panel's port or a Node.js site's port, and websites'
programs cannot connect to it where the site reach rules are in force. The
panel's database layout does not change (it stays schema 82). **Only the
owner updates installed panels, from the panel's own update screen.**

## Updating from alpha.166

1. Update from the panel's own update screen, as before.
2. **The panel's database layout does not change** (it stays schema 82). An
   update that fails before the new panel has started returns to alpha.166
   by itself. A completed update is not taken back; see "Going back to
   alpha.166" below.
3. Nobody is signed out. No site, web server, PHP service, database, mail
   service, DNS service, firewall, VPN or program is restarted by the
   update: each keeps its running process.

## What this release gives

### The database tool's door, closed

This release carries the part of the database tool through which it is
opened: a door on its own port, 1925, separate from the panel's port and
from the door of the two PHP database tools (1924). It decides who may open
which database, keeps every opened window to its own database and its own
sign-in, ends a window when the person's sign-in, rights or account change,
and stops the tool when a window cannot be closed safely.

**In this release the door is not in use.** This build carries neither the
tool's program nor its screens. The door therefore stays closed on every
server: nothing listens on port 1925, the firewall is not opened for it, the
panel asks its helper nothing about the tool, and no page of the panel names
port 1925. The helper writes none of the tool's files: without the program,
every request to write them answers that nothing was written
(`cmd/agent/dbmanager_units.go:653`).

### Port 1925 is kept for the tool

- **The panel's port and a Node.js site's port** can no longer be 1925.
  Choosing it for the panel is refused with a sentence that asks for
  another port, and nothing changes. The panel does not give port 1925 to a
  Node.js site. A site that already uses port 1925 keeps it.
- **Websites' programs cannot connect to port 1925 of their own server**
  where the site reach rules are in force, as with port 1924. The reach
  table receives the port by itself about four minutes after the new panel
  has started; nothing is restarted for it.

### The helper's mail block knows the tool's instances

The SMTP block that keeps website programs away from mail ports now also
names the database tool's own instances: an instance of the tool is held
to it as a website's program is. Its two files on the server, the rules
file and its guard, get the new text the next time CelikPanel puts them in
place; on the lab servers it did that by itself within five minutes of the
update. What they block for websites does not change. A file of the two
that the server's owner changed is kept, as before.

## Before updating: what the server's owner should know

**Nothing has to be done before this update** on almost every server.

| Situation | Who acts | What to do |
|---|---|---|
| A website's program connects to another service of the server itself on port 1925 (not a program of that site) | the server's owner | Move that service to another port. After the update the site reach rules refuse a website's program on port 1925 of its own server, as they do on 1924. |

## What to expect after updating

- **Nobody is signed out.** The update restarts the panel and its helper on
  the server, as every update does.
- **No site, web server, PHP service, database, mail, DNS, FTP or SSH
  service, firewall, VPN or program is restarted by the update:** each keeps
  its running process.
- **Nothing new on any screen.** The databases' screens and the two PHP
  database tools look and work as before.
- **Port 1925** is refused as the panel's port and is not given to a
  Node.js site, and the reach table holds it about four minutes after the
  new panel has started.
- **What a visitor of a hosted site notices:** nothing, during the update or
  after it.

## What this release does not change

- **Hosted workloads, DNS, mail, databases, scheduled jobs and certificate
  renewal run without the panel, as before.**
- **The two PHP database tools** open on their own door on port 1924 as
  before.
- **No site's service file changes.** The new system-call line belongs to
  the database tool's own service file only, which no server has.
- **No right changes.**
- **The points of the alpha.166 notes under "What this release does not
  change" stay as they were.**

## Going back to alpha.166

- **An update that fails returns to alpha.166 by itself**, before the new
  panel has started.
- **A completed update is not taken back.** The panel offers no way back,
  and the release's `rollback.sh` refuses a completed update.
- **If alpha.166 ran again on a server where this release had run:**
  - **The reach table and the mail block's two files** are CelikPanel's own
    to alpha.166 too: it writes its own text back the next time it writes
    them, and port 1925 is no longer in the reach table then.
  - **The database tool:** no server has any of its files, so there is
    nothing to take back.

## Known limits

- **A website's program that used another service of the server itself on
  port 1925** is refused after the update (see "Before updating").
- **The door was tried on real systems with a lab-only build** that carried
  the tool's program and screens, on Debian 13 and Ubuntu 24.04. This
  release carries neither, so on a server the door does nothing.
- **Arch Linux is experimental:** this release was not tried on it.
- **The known limits of alpha.166 stay as they were**
  ([alpha.166 release notes](RELEASE-NOTES-v0.1.0-alpha.166.md)).

## Checked in the lab

The final build was checked on 12 December 2026 on two lab servers, Debian
13 and Ubuntu 24.04, linked as a pair. Both ran alpha.166 and were updated
from the panel's update screen.

- **The update:** nobody was signed out, and every service kept its
  running process (the mail service re-read its configuration once). The
  person on the update screen saw the result without a click about 17
  seconds after the panel answered again. The panel's database stayed at
  schema 82.
- **The database tool's door:** closed on both. Nothing listened on port
  1925, the firewall was not opened for it, and no file, service or process
  of the tool existed.
- **Port 1925 kept:** it was refused as the panel's port and as a Node.js
  site's port, and nothing changed. About four minutes after the new panel
  started, the reach table held port 1925 without a restart; a website's
  program could not connect to port 1925 or 1924 of its own server, on
  every address, also while a program listened there.
- **The mail block:** CelikPanel wrote the new text of its two files by
  itself within five minutes of the update. A website's program still
  could not reach port 25 of another server, and after all firewall rules
  were cleared the block's rules came back by themselves within about 30
  seconds.
- **The two PHP database tools** opened on port 1924 as before.

Not checked: signing in to the two PHP database tools, an update that
fails, a site that already uses port 1925, a server that is not linked to
another one (the two lab servers do not let the panel's port be changed on
the screen because they are linked), a server owner's own change to the
mail block's files, Arch Linux.

## Evidence

No schema change: schema stays 82 (no migration, no new table, no new
setting row). The door keeps everything in memory. The helper's record of
the database tool keeps its format and version; the helper's answer about
the database engines gains one field that is left out when empty. The
database tool's service file gains one line (a system-call filter of its
own); on a server that has no file of the tool, which is every server, this
changes nothing, because the helper writes the tool's files only for an
installed tool and only from a build that carries its program. Release
sequence 166 → 167. The risk summary's digest does not change.

Tests by part:

- The door, its routes and its answers: `TestDBManagerOverRule`,
  `TestDBManagerAnswerShapes`, `TestDBManagerSeamsRefuseInProduction`,
  `TestDBManagerEndByHeaderAndBeacon`, `TestDBManagerDoorServesTLS`,
  `TestDBManagerListenerBindsOnlyWhileTheToolIsInstalled`,
  `TestDBManagerDoorNeverTakesASitesPort`, `TestDBManagerPortIsReserved`,
  `TestDBManagerCrossSiteCannotEndStartOrAct`, `TestDBManagerEnterOrigins`,
  `TestDBManagerStartCode`, `TestDBManagerStaleCookieAndReplayedPass`,
  `TestDBManagerWindowReplacedAndSixth`, `TestDBManagerRequestHeaders`,
  `TestDBManagerTrailersNeverReachTheBrowser`,
  `TestDBManagerForwardsThePersonsOwnRequest`,
  `TestDBManagerAdmissionPathNeverReachesTheInstance`,
  `TestDBManagerPathRulesRefuseBeforeTheInstance`,
  `TestDBManagerGivesUpAtOneTime`,
  `TestDBManagerProxyDeadlineIsAboveTheTools`,
  `TestDBManagerKeptConnectionsCloseBeforeTheTools`,
  `TestDBManagerWriteAfterAnIdleCloseArrives`,
  `TestDBManagerKeyBesideAnotherCookieEndsTheWindow`,
  `TestDBManagerMadeUpCookieIsNotToldRestarted`, `TestDBManagerPanelPolicy`.
- Who may open what: `TestDBManagerTargetFunction`,
  `TestDBManagerTargetEngineCheck`, `TestDBManagerPassRoute`,
  `TestDBManagerPassRefusesAPITokens`, `TestDBManagerNotLocalOnlyWithStanding`,
  `TestDBManagerPassLimitAuditAndOnePrepare`,
  `TestDBManagerPrepareOfANinthSubscriptionIsBusy`,
  `TestDBManagerEnterRegistersWithTheTool`, `TestDBManagerRegistrationAnswers`,
  `TestDBManagerRegistrationUnknownResults`, `TestDBManagerRegistrationBody`,
  `TestDBManagerControlClient`, `TestDBManagerEnterRefusalMemory`,
  `TestDBManagerPassRefusedUntilFixed`, `TestDBManagerOpensAWindowForEachRole`,
  `TestDBManagerNoMailBlockClosesOnlyPostgreSQL`.
- Ends and stops: `TestDBManagerClockFigures`,
  `TestDBManagerWindowIdleIsFixedAtEnter`, `TestDBManagerSweepEndsOnRawChange`,
  `TestDBManagerSweepAdmissionTable`, `TestDBManagerSweepRecomputesTheList`,
  `TestDBManagerImmediateEnds`, `TestDBManagerImmediateEndsStayBesideTheirWriters`,
  `TestDBManagerEndsAreConfirmedThenStop`,
  `TestDBManagerEndsOfOneSubscriptionDoNotWaitForAnother`,
  `TestDBManagerOneSafetyStopCoversOnlyEarlierBindings`,
  `TestDBManagerEndsOwedAfterAStopAreSent`,
  `TestDBManagerEndOfAGoneRegistrationCarriesItsConnectEpoch`,
  `TestDBManagerHungInstanceStops`, `TestDBManagerStopPendingRefusesOpensAndClears`,
  `TestDBManagerUnusedStopAfterFiveMinutes`, `TestDBManagerUnnamedStartedWindowEnds`,
  `TestDBManagerSignInGoneEndsThatWindow`, `TestDBManagerAgentPanicsLeaveNothingHeld`,
  `TestDBManagerNothingGoesLiveOnceTheDoorCloses`,
  `TestDBManagerRegistrationIsNotSentOnceTheDoorCloses`.
- The panel's start and stop, and the tool's installation:
  `TestDBManagerStartStopsEarlierInstances`, `TestDBManagerCleanStopIsBounded`,
  `TestDBManagerPanelStopOrder`, `TestDBManagerPlatformRefusalIsItsOwnState`,
  `TestDBManagerDoorFollowsTheToolsInstallation`,
  `TestDBManagerDoorFollowsARemovalWithinOneBeat`,
  `TestDBManagerDialAfterARemovalBesideThePanelIsTurnedOff`,
  `TestDBManagerDialsShareOneReadOfTheInstallation`,
  `TestDBManagerPassAfterARemovalBesideThePanelIsOff`,
  `TestDBManagerRemovalRefusesOpens`, `TestDBManagerRemovalThatFailsSaysBeingChanged`,
  `TestDBManagerToolRemovedBesideThePanelCoversEnds`.
- States and words: `TestDBManagerStatesTable`,
  `TestDBManagerNotReachableWordsFollowTheReader`,
  `TestDBManagerAdministratorsWordsNameTheRealUnit`,
  `TestDBManagerNotAnsweringSaysTheSecondStep`, `TestDBManagerWordsNameNoPageNotBuilt`,
  `TestDBManagerScreens`, `TestDBManagerServiceWorkerUpgradeAndPanic`.
- The tool's units and the mail block: `TestDBManagerInstancesCarryTheSMTPBlock`,
  `TestDBManagerOwnerRemovingTheSMTPBlockIsReducedProtection`,
  `TestDBManagerServerWithoutTheSMTPBlock`, `TestDBManagerBlockReturnsByItself`,
  `TestDBManagerFailedCheckDoesNotTakeTheBlockAway`, `TestDBManagerOwnersGuardIsNamed`,
  `TestDBManagerHelperCopyMustBeThisAgents`,
  `TestDBManagerStateAndPrepareNameFailedUnits`,
  `TestDBManagerFailedSocketNamesTheResultAlone`,
  `TestDBManagerEarlierTemplateIsReplacedAtTheNextRender`,
  `TestDBManagerExpectedCarriesTheSMTPBlock`, `TestDBManagerOwnerTakingOutTheSMTPBlock`,
  `TestDBManagerMissingBlockLinesCloseOpenUnlessTheOwnersFile`,
  `TestDBManagerSitesRulesAnswerAsBefore`,
  `TestOnlyTheDBManagerKindDeniesTheReleasesGroups`,
  `TestTheToolsTemplateCarriesTheLineOnce`, `TestEgressAnswerKeepsThreeAnswersApart`,
  `TestProbeTellsARefusalFromNoAnswer`,
  `TestEgressGuardTakesTheToolsInstancesOnlyFromTheirSlice`,
  `TestEgressGuardSkipsAnInstanceWithoutTheHelper`,
  `TestEgressGuardListsTheToolsInstances`, `TestEgressGuardGoesOnAfterAMisplacedInstance`,
  `TestEgressTakesTheToolsInstanceInItsOwnSlice`,
  `TestEgressRefusesLookAlikesOfTheToolsInstance`,
  `TestOnlyTheEgressCommandsTakeTheToolsInstance`,
  `TestEgressGuidanceForTheToolsInstance`, `TestEgressAddFailuresOfTheToolSayWhoActs`.
