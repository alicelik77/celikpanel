# v0.1.0-alpha.151

[Türkçe](RELEASE-NOTES-v0.1.0-alpha.151.tr.md)

> **Published** on 2026-11-29 (UTC): release commit `361442b77`, GitHub pre-release at 09:37:01Z, download portal at about 09:41Z (public check 27/27).

**A correction of an outage and of a security gap at boot, with two
corrections of the panel's update page.** On servers with remote access to
their databases, a restart could leave the server half-started, or leave
the database ports without their address filter for the first seconds of
the boot. The panel now corrects its own file by itself. Nothing else is
added. The panel's database layout does not change. **Only the owner
updates installed panels, from the panel's own update screen.**

## Updating from alpha.150

1. Update from the panel's own update screen, as before. **Install this
   release before the server's next restart.**
2. **The panel's database layout does not change** (it stays schema 81).
   An update that fails before the new panel has started returns to
   alpha.150 by itself. A completed update is not taken back; see "Going
   back to alpha.150" below.
3. **Nothing of a customer's is restarted, reloaded or interrupted by the
   correction.** It writes one file and has systemd read its configuration
   again (see "What to expect after updating").
4. As after every update since alpha.150, about five minutes after the
   updated panel has started the panel looks once more at the sites that
   are still outside their limits; a site inside its limits is not touched
   (see "What to expect after updating").

## A restart no longer leaves a server with remote database access half-started, or its database ports unfiltered at boot

- **Which servers are affected.** A server where at least one address is
  listed under **Connections from outside** for a site's database (the
  server's administrator turns these connections on in **Security › Open
  to the outside**), that runs alpha.129 to alpha.150, and whose system
  waits for the network early in its start: cloud images that bring the
  network up with cloud-init on systemd-networkd do this. Debian 13 and
  Ubuntu 24.04 cloud images are the tested ones. Servers without an
  address listed for a database are not affected.
- **What happened.** For the address filter of the database ports
  CelikPanel writes a service, which loads the filter before the network
  starts, and a timer, which loads it again every 30 seconds. The timer
  kept systemd's default order: it started only after the system's early
  start. On such cloud images the early start itself waits for the
  network, so the order closed a loop, and systemd breaks such a loop by
  leaving one start out. Which one varies from boot to boot:
  - **the start of the network's setup (cloud-init) was left out:** on
    Debian 13 the server then stayed "starting" for good. The sites'
    programs and scheduled tasks kept running, and no service had failed.
    The panel, however, refused its own start-up steps, the moves of sites
    into their limits and the check for updates. On Ubuntu 24.04 the
    server finished starting all the same;
  - **or the filter's own start was left out:** the server started, but
    the database ports were without their address filter until the timer
    first ran, up to 30 seconds after the start.
- **What this release does.** Within about a minute of the update's
  completion, CelikPanel replaces its own timer file
  (`/etc/systemd/system/celikpanel-database-remote-firewall.timer`) with the
  corrected text, which no longer takes part in that order, and has systemd
  read its configuration again. Nothing is restarted; the filter stays
  loaded and the rules stay as they are. The corrected order applies from
  the server's next start. The filter's service still loads the filter
  before the network.
- **A timer file the server's owner changed is not replaced.** When it
  still keeps systemd's default order, the administrator reads one line in
  **Problems now** and on the **Open to the outside** card of the Security
  page, with the lines to add under `[Unit]` in that file:

  ```
  DefaultDependencies=no
  Conflicts=shutdown.target
  Before=shutdown.target
  ```

  then `sudo systemctl daemon-reload`. The line goes within a minute of
  the change. A file the owner already corrected gives no line: one that
  turns the default dependencies off and has no `After=` line and no line
  continued with a backslash, its drop-in files included.
- **A timer the server's owner masked stays masked.** The owner then does
  without its 30-second guard: the filter is loaded at boot by its service
  and at every change of the rules, but it is not loaded again by itself
  after another program replaces the server's firewall rules. Masking the
  timer while it runs makes systemd mark it as failed, so the system
  reads `degraded` until
  `sudo systemctl reset-failed celikpanel-database-remote-firewall.timer`.
- **If CelikPanel cannot write its file** (for example on a full disk), the
  earlier text stays and CelikPanel tries again every ten minutes. After a
  failed write, or when the earlier text is still there an hour after the
  agent found it, the administrator reads one line in **Problems now** and
  on the **Open to the outside** card, which names the agent's journal
  (`sudo journalctl -u celikpanel-agent | grep 'database remote access'`).
  A timer file that cannot be read gives such a line as well.

## If the server was restarted on alpha.150 or earlier and has not finished starting

Such a server cannot check for or install the update until its start has
finished. This was seen on Debian 13; on Ubuntu 24.04 the lab's server
finished starting by itself at every restart. The server's administrator
works on the server itself:

1. `systemctl is-system-running` answers `starting`.
2. `sudo journalctl -b --no-pager | grep -e 'ordering cycle'` shows a line
   "Job <unit>/start deleted to break ordering cycle"; `<unit>` is the start
   that was left out. On Debian 13 it is `cloud-init-network.service`.
3. Start it: `sudo systemctl start -- <unit>`. This is what the boot had
   left to do; in the lab the server had finished starting five seconds
   later.
4. In the panel, press **Check for updates** and install this release.

A server that started normally on alpha.150 needs none of this: install
this release before its next restart.

## The update page

- **After an update that was not completed and was returned to the
  earlier version,** the page of the browser that pressed **Update** now
  ends by itself on "Update not completed; previous version restored" and
  says that nothing needs to be done on the server and that the update can
  be started again. Before, that browser could stay on "the state of the
  update … could not be read just now", without an **Update** button, also
  after a reload. The server's own message is still not shown on the page
  where it holds file paths.
- **An update request that was returned is no longer recorded as
  succeeded** when a later update to the same version succeeds: it stays
  a request that failed, and the server's recovery record keeps saying
  that the server was returned. Before, the later success rewrote the
  earlier request as succeeded.
- **On a server that has not finished starting,** **Check for updates**
  and **Update** now say that the server has not finished starting and
  that nothing was changed. When the boot's journal names the start that
  systemd left out, the answer names it and gives the command to run if
  the boot has not finished by itself within a few minutes
  (`sudo systemctl start -- <unit>`). Before, the page said
  "Signed-update trust is unavailable for this installation".
- These corrections are in the page and the agent of this release: they
  hold for updates started on a server that runs alpha.151 or later. The
  update to alpha.151 is started from alpha.150's page; if that update is
  returned, the browser that pressed **Update** can still stay waiting as
  the alpha.150 release notes describe, and another browser or a private
  window shows what happened.

## What to expect after updating

- No schema step: the layout stays schema 81. A completed update is not
  taken back (see "Going back to alpha.150").
- **The update itself restarts and reloads nothing of a customer's:** no
  program, no scheduled task, no PHP pool, no web server, no database
  session. While it runs the panel is not available; hosted sites, mail,
  DNS and databases keep running.
- **The timer correction waits until the update can no longer be
  returned,** then, at the agent's start, writes that one file and runs
  `systemctl daemon-reload`. This restarts, stops or reloads nothing of a
  customer's; the filter's rules stay loaded throughout. On a server
  without an address listed for a database there is no such file and
  nothing is done.
- **What the administrator may see:** one line in **Problems now** and on
  the **Open to the outside** card, only where the timer file was changed
  by the server's owner, cannot be written, or cannot be read.
- **About five minutes after the updated panel has started,** the panel
  looks once more, as after every update since alpha.150, at every site
  that is still outside its limits:
  - a site inside its limits is not touched;
  - a site whose scheduled tasks stayed in cron (a line the timers cannot
    reproduce, a line not made in CelikPanel that the administrator has not
    kept, or an account the server owner's own `/etc/cron.allow` names) has
    its tasks tried once more. No program is restarted for that. Where the
    reason is gone, the tasks become timers, and `crontab -e` is refused
    for that site's account from then on;
  - a site that is outside its limits again (for example because its
    limits file was deleted on the server), or whose earlier move only
    waited and never started, is moved: each of its running programs is
    restarted once inside the site's limits, as described in the alpha.150
    release notes;
  - a site whose earlier move failed is not tried again by itself; its
    line with **Try again** stays.
- The steps that run after every start of the panel since alpha.150 run
  as before; they restart nothing of a customer's.

## Going back to alpha.150

- **An update that fails returns to alpha.150 by itself.** The timer
  correction waits until the update can no longer be returned, so a return
  finds the earlier timer text untouched.
- **A completed update is not taken back.** The panel offers no way back,
  and the release's `rollback.sh` refuses a completed update.
- **Do not bring alpha.150 back by hand.** If it were brought back onto a
  server that has run this release:
  - the corrected timer stays until alpha.150 next writes the remote access
    rules in full (a change of the rules or of who may use them, an address
    that expires, a rule that waits for a step, or a write that failed).
    That write puts alpha.150's earlier text back, also over a file the
    owner changed and over a mask, and the restart problem returns from the
    next boot;
  - nothing stored changes format: alpha.150 reads the update requests and
    the page's stored records as before, and its agent handles the update
    requests by its own rule again; requests made for this release are not
    touched by it;
  - alpha.150's page again shows "the state of the update … could not be
    read just now" for a returned update whose message holds file paths.

## Known limits

- **What the check of an owner's timer reads.** It reads the timer file
  and the drop-ins (`*.conf`) in its own folder
  `/etc/systemd/system/celikpanel-database-remote-firewall.timer.d/` and in
  the folders systemd reads for the beginnings of its name
  (`celikpanel-database-remote-.timer.d/`, `celikpanel-database-.timer.d/`,
  `celikpanel-.timer.d/` in `/etc/systemd/system`). It
  does not read drop-ins under `/run/systemd/system`,
  `/usr/lib/systemd/system` or the folder for every timer (`timer.d/`). A
  drop-in that cannot be read gives the line.
- **A server whose journal does not keep the boot's lines** still gets the
  plain answer that it has not finished starting, without the name of the
  start that was left out and without the command. This is so on a server
  whose journal service forwards to the kernel log (`ForwardToKMsg=yes`):
  the lines are then only in the kernel's log
  (`sudo dmesg | grep -e 'ordering cycle'`).
- **A page left open across the restart of a server that has not finished
  starting** can still show "The server is ready for the update." and an
  enabled **Update** button above the answer that the server has not
  finished starting. Pressing it changes nothing; a newly opened page
  shows "Server changes are temporarily unavailable." and no enabled
  button.
- **The other files of the filter** (its service, its guard script and its
  rule file) are CelikPanel's own: a change of the rules writes them anew,
  and removing the last rule removes them, whatever they hold. Removing the
  last rule leaves a timer file the owner changed or masked where it is,
  stopped and switched off.
- **A completed update is not taken back** (see "Going back to
  alpha.150").
- The open list of alpha.150 stays open where this release does not close
  it ([alpha.150 release notes](RELEASE-NOTES-v0.1.0-alpha.150.md)). The
  limit "The browser that started an update may not show how it failed" is
  closed for updates started on this release.

## Checked in the lab

Lab check finished: one run on the pair of test servers, a Debian 13
server (PostgreSQL 17, MariaDB 11.8) and an Ubuntu 24.04 server (MariaDB
10.11), on 29 November 2026, between about 05:45 and 07:35 UTC. Both
servers started on alpha.150 with one address listed for a database and
the earlier timer text, and were updated through the panel's own update
page to builds of this release. Throughout, an outside check tried the
database ports every second from an address that is not listed. The
figures below are as measured; what the lab met is in "Known limits".

- **On alpha.150, before the update.** Debian 13, three restarts: two
  left the server "starting" (the start of `cloud-init-network.service`
  was left out), and one left out the filter's own start: the database
  port answered the unlisted address for 22 seconds. Ubuntu 24.04, six
  restarts: none left the server "starting"; one left out the filter's
  own start (21 seconds), and five left out `cloud-init.service`, after
  which the server had finished starting within about ten seconds.
- **The way out of a half-started server** (Debian 13, on alpha.150):
  `sudo systemctl start -- cloud-init-network.service` returned at once,
  the server had finished starting five seconds later, and **Check for
  updates** then offered the release.
- **The update** took 70 to 76 seconds from the press until the page said
  it had finished. The timer file was corrected about ten seconds after
  the updated agent had started. Nothing was restarted, the filter's
  rules stayed loaded as they were, and the unlisted address was not
  answered.
- **Restarts after the update:** seven in all on the two servers. No
  start was left out; the filter was loaded about 3.5 to 4.3 seconds into
  the start, before the network's service started (at about 5 to 7
  seconds); each server had finished starting within 12 to 20 seconds.
  Over the whole run the unlisted address was answered only in the two
  alpha.150 restarts named above.
- **A half-started server on this release** (Debian 13, the earlier text
  put back by hand): the agent corrected the file about three minutes
  into that start. **Check for updates** and **Update** said that the
  server had not finished starting, named `cloud-init-network.service`
  and gave the command. After the command the same page started the
  update, which completed.
- **A timer file changed by hand** stayed as it was on both servers, with
  one line for the administrator; a reseller and a customer saw none. The
  line went 16 and 38 seconds after the three lines were added. **A
  masked timer** stayed masked on both, and a change of the rules was
  applied. **Removing the last rule** (Debian 13) left the owner's file
  in place, stopped and switched off.
- **A timer file that could not be written** (made unchangeable for the
  test, on both servers): the administrator's line appeared, and the
  command it gives showed the cause. After the cause was removed, the
  next try, ten minutes after the failed one, corrected the file, and
  the line went within a minute.
- **An update whose updater was killed** returned to the version before
  it by itself half a minute later, on both servers. The page of the
  browser that pressed **Update** ended by itself on "Update not
  completed; previous version restored"; the update was started again
  from the same browser and completed.
- **Going back:** an update from alpha.150 to a release made to fail
  returned to alpha.150 by itself and left the timer file untouched.
  alpha.150's own change of the rules wrote the earlier text back over a
  corrected file, as "Going back to alpha.150" says.

## Evidence

No schema change: no file under `internal/db/migrations/` changes; the
layout stays 81. No stored format changes. New and additive: the agent
status read's field `FilterTimer` (`owner_changed`, `uncorrected`,
`unreadable`); Problems now kinds 60 (`database_remote_filter_timer`), 61
(`database_remote_filter_timer_uncorrected`) and 62
(`database_remote_filter_timer_unreadable`); the update refusal
`PANEL_UPDATE_HOST_STARTING` with the reason `host_boot_cycle`. The timer's
earlier text (alpha.129 to alpha.150) is kept in the code as the one text
CelikPanel replaces by itself.

Tests by part:

- The timer and its order: `TestTheEarlierFilterTimerClosesTheLabsOrderingCycle`,
  `TestTheFilterTimerHasNoOrderingCycleAtBoot`,
  `TestTheTimerTextsAreClassifiedByWhoWroteThem` (an ordering graph with
  stand-in units of the Debian 13 and Ubuntu 24.04 boot chains).
- The correction at the agent's start: `TestTheAgentsStartCorrectsEveryEarlierFilterTimer`,
  `TestTheAgentsStartLeavesAnOwnersTimerAndSaysSo`,
  `TestTheAgentsStartWithNoTimerOrTheCurrentOneDoesNothing`,
  `TestTheAgentsStartWaitsForSystemdAndTheUpdate`,
  `TestTheTimerIsCorrectedWhileOnlyTheRenewalStepOfTheUpdateIsLeft`,
  `TestTheTimerUpgradeRunsUntilDecided`,
  `TestAFailedCorrectionIsTriedAgainAndTheAdministratorIsTold`,
  `TestTheEarlierTextAfterAnHourIsSaid`, `TestAnUnreadableTimerIsTriedAgainAndSaid`,
  `TestAMaskedTimerIsTheOwnersDecision`, `TestTheOwnersDropInsAreReadWithTheTimer`,
  `TestRemovingTheLastRuleLeavesAnOwnersTimer`,
  `TestTheOrdinaryWriterCorrectsAnEarlierTimer`,
  `TestAnOwnersFilterTimerIsOneLineForTheAdministrator`; web
  `filter-timer-a151`.
- A server that has not finished starting: `TestTheBootJournalIsReadWhereTheCycleLinesAre`,
  `TestTheBootJournalNamesTheDeletedStartJobs`,
  `TestHostPlatformNamesTheBootCycleWhileTheHostIsStarting`,
  `TestTheUpdateCheckSaysTheServerHasNotFinishedStarting`,
  `TestTheStartOnAServerThatHasNotFinishedStartingIsADefiniteRefusal`; web
  `update-host-starting-a151`, `update-start-host-starting-a151-mounted`.
- The update page and the update requests: `TestTheLabsRolledBackUpdateReachesThePageOnTheRealPath`,
  `TestAnEndedRequestKeepsItsResultWhenALaterOneInstallsItsTarget`,
  `TestARequestWhoseOwnInstallIsProvenLateIsPromoted`,
  `TestARequestWithTheAgentsOwnIncompleteRecordIsNotRewrittenByALaterOne`,
  `TestAnEndedRequestByItsOwnRecordIsNotRewritten`,
  `TestAFailedRequestItsOwnRecoveryFinishesIsStillPromoted`; web
  `update-rolled-back-summary-a151-mounted`.
