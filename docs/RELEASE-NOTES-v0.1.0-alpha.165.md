# v0.1.0-alpha.165

[Türkçe](RELEASE-NOTES-v0.1.0-alpha.165.tr.md)

> **Published** on 2026-12-12 (UTC): release commit `c363fddcd`, GitHub pre-release at 06:26:11Z, download portal at about 06:29Z (public check 27/27).

**A security correction, released on its own.** On a server with the
panel's optional VPN, the VPN's rules (the limit on what its devices reach,
and the rule that takes their traffic to the internet) were cleared when the
server's firewall service was restarted or reloaded, and nothing put them
back while the VPN kept running. They now come back by themselves, up to
about 30 seconds (plus a few seconds) after they were cleared, from the lines
of the VPN's own configuration file, with or without the panel. The panel's
database layout does not change (it stays schema 82). **Only the owner
updates installed panels, from the panel's own update screen.**

## Updating from alpha.164

1. Update from the panel's own update screen, as before.
2. **The panel's database layout does not change** (it stays schema 82). An
   update that fails before the new panel has started returns to alpha.164
   by itself. A completed update is not taken back; see "Going back to
   alpha.164" below.
3. Nobody is signed out. No site, web server, PHP service, database, mail
   service, DNS service, firewall or program is restarted by the update:
   each keeps its running process. **The VPN is not restarted** and its
   devices stay connected.
4. On a server with the VPN, usually within about ten minutes of the new
   panel's start, the panel's helper puts the VPN rules guard in place
   (below) and turns its timer on once. It does so in the same step that
   checks the VPN's limit after every start, which waits its turn behind the
   panel's other work at its start and tries again every five minutes. A VPN
   set up on this release gets it at the end of its setup. A server without
   the VPN gets nothing.

## What this release gives

### The VPN's rules come back by themselves

**What happened:** the VPN's rules live in their own table, which the lines
of `/etc/wireguard/wg0.conf` make when the VPN starts. A restart or reload of
the server's firewall service (`nftables.service`, whose rule file begins by
clearing every table; Debian restarts it when its package is updated), or
`nft flush ruleset`, cleared that table while the VPN kept running with its
devices connected. Until the VPN was restarted its devices were not limited:
they could reach one another, and services of the server that listen on its
private or VPN address, and anything behind the server whose answers return
through it (for example containers, or a private network that uses the
server as its gateway), could be reached. Where the whole rule set was
cleared, the panel firewall's own rules were gone too until its guard put
them back. Connections already open through the VPN kept working; new ones
to the internet did not. Problems now showed a line about it within an
hour, which said that restarting the VPN loads the rules again.

**What a person sees now:** nothing, in the usual case. A small guard of the
VPN's own, made of three files the panel's helper writes as root's
(`/usr/local/libexec/celikpanel-vpn-guard`,
`/etc/systemd/system/celikpanel-vpn-guard.service` and
`celikpanel-vpn-guard.timer`), looks every 30 seconds whether the VPN is
running and its rules are loaded. When they were cleared, it runs again the
lines of `/etc/wireguard/wg0.conf` that make them, the limit first:

- **Only after a clearing of everything.** The limit is put back only when
  all of its rules are gone; when only part of the VPN's rules is gone, that
  is a change made on the server, and it is left as it is and named in the
  server's journal.
- **Only CelikPanel's own lines, exactly as CelikPanel wrote them** under
  `[Interface]`, are run. A line the server's owner changed or removed,
  every other line of the file, and a VPN configuration of the owner's own
  are left alone, and the server's journal says so. Nothing is read out of
  the file and run; the file is never changed.
- **The rule that lets the devices out to the internet comes back only right
  after the limit**, and only while the limit is whole. Where the file does
  not hold the limit's line exactly, nothing is put back: the devices are not
  let out to the internet without the limit.
- **It works without the panel:** it is an ordinary timer of the server, like
  the other guards of CelikPanel, and keeps working if the panel is stopped
  or removed.
- **Nothing is restarted** by it: not the VPN, not its devices, not the
  firewall.
- It writes a line into the server's journal
  (`journalctl -u celikpanel-vpn-guard`) each time it puts the rules back,
  and one line when it starts leaving something as it is, or cannot do
  something, and why; a look that finds everything loaded or the VPN stopped
  writes none. When nft refuses a line or the rules cannot be read, its run
  ends with an error, so `systemctl status celikpanel-vpn-guard` shows it
  too.

**The Problems now line** for rules that are not loaded is worded by what
the guard on that server last found. Only while the guard is running (in
place and its timer running) does it say that the rules come back by
themselves within about half a minute and that nothing needs to be done; if
the line is still there after a few minutes, the administrator restarts the
VPN with `sudo systemctl restart wg-quick@wg0` (connected devices lose the
tunnel for a few seconds and reconnect by themselves). Where the guard could
not put them back, left them as they are, is not in place yet, did not
finish being put in place, is turned off or stopped, lost a file or has a
changed file, the line says which, and gives the command for it beside the
restart of the VPN. From
whichever look raised the line, the panel looks again within two minutes and
every two minutes while it stands, so the line goes away soon after the
rules are back. The e-mail about it goes only after the line has lasted, and
says whether the guard is on. There is no button: what happens by itself
needs none.

**Turning it off:** `sudo systemctl disable --now celikpanel-vpn-guard.timer`.
CelikPanel does not turn it on again. A guard file the server's owner
changed is kept, and a guard file the owner removed is not written again.
**Removing it by hand** on a server that no longer has the panel: turn the
timer off as above, remove the three files, then run
`sudo systemctl daemon-reload`.

**Removing the VPN** from the panel (the WireGuard component) removes the
guard too; a guard file the owner changed is kept and named in the Agent's
journal (`journalctl -u celikpanel-agent`).

## Before updating: what the server's owner should know

**Nothing has to be done before this update.**

On a server with the VPN whose rules may already be gone (the firewall
service was restarted since the VPN last started), the rules come back by
themselves, usually within about ten minutes of the update. To put them back
at once instead, the administrator runs on the server:

`sudo systemctl restart wg-quick@wg0`

Connected devices lose the tunnel for a few seconds and reconnect by
themselves.

## What to expect after updating

- **Nobody is signed out.** The update restarts the panel and its helper on
  the server, as every update does.
- **No site, web server, PHP service, database, mail, DNS, FTP or SSH
  service, firewall, VPN or program is restarted by the update:** each keeps
  its running process. The web server or the mail service may re-read its
  configuration once when the new panel starts.
- **On a server with the VPN:** the guard's three files appear and its timer
  is enabled, usually within about ten minutes of the new panel's start.
  `systemctl status celikpanel-vpn-guard.timer` shows it.
- **What a visitor of a hosted site notices:** nothing, during the update or
  after it.

## What this release does not change

- **Hosted workloads, DNS, mail, databases, scheduled jobs and certificate
  renewal run without the panel, as before.**
- **The VPN's configuration file** is not changed by the guard, and the
  limit's line and the masquerade line are as alpha.163 wrote them.
- **The firewall service and its rule file** are not changed: the guard
  follows them; it does not ask anything of them.
- **No right changes.**
- **The points of the alpha.164 notes under "What this release does not
  change" stay as they were.**

## Going back to alpha.164

- **An update that fails returns to alpha.164 by itself**, before the new
  panel has started.
- **A completed update is not taken back.** The panel offers no way back,
  and the release's `rollback.sh` refuses a completed update.
- **If alpha.164 ran again** on such a server, the guard's files and timer
  would stay and keep working: they need only the VPN's configuration file.
  alpha.164 does not know them, so removing the VPN there would leave them;
  with no VPN running they do nothing, and
  `sudo systemctl disable --now celikpanel-vpn-guard.timer` turns them off.

## Known limits

- **A short window remains.** Between the moment the rules are cleared and
  the guard's next look there are up to about 30 seconds (plus a few
  seconds), in which the VPN's devices are not limited as described above.
  Closing that window in the kernel was looked at and not built: the
  server's general forwarding switch, which other programs write, would set
  it back.
- **A line that nft refuses** is named in the journal. The limit's line is
  tried again at every look, and the rule that lets the devices out is not
  put back without it.
- **On a busy server** the guard is put in place when the panel's step after
  its start can run; until then nothing changes from alpha.164.
- **A configuration file that holds none of CelikPanel's lines exactly** (for
  example written with Windows line ends, or with its lines edited by hand)
  gets no guard. Where the guard is in place and a line was changed later,
  the guard does not run it, the journal says so, and restarting the VPN runs
  the file as it is.
- **Where the owner removed or changed the limit's line**, a clearing of the
  firewall's rules takes away the limit that was still loaded together with
  the way out to the internet, and the guard puts neither back: until the
  VPN is restarted its devices reach the server and each other, and not the
  internet, as in earlier releases. The guard's journal says so; Problems
  now shows no line for it.
- **Other firewall tools** (firewalld, ufw) were not checked in this
  release.
- **Arch Linux is experimental:** this release was not tried on it.
- **The known limits of alpha.164 stay as they were**
  ([alpha.164 release notes](RELEASE-NOTES-v0.1.0-alpha.164.md)).

## Checked in the lab

The final build was checked on 12 December 2026 on two lab servers: Debian
13 with PowerDNS and Ubuntu 24.04 with BIND. Both ran alpha.164 with the
panel's optional VPN and devices connected to it, and both were updated
from the panel's update screen.

- **The update:** nobody was signed out, and no service, the VPN or the
  firewall service was restarted (the mail service re-read its configuration
  once). Visitors' pages answered throughout. The guard was in place 8
  minutes after the panel's start on both servers. On the Ubuntu server the
  VPN's rules had been cleared before the update: Problems now said so and
  said when the guard arrives, and the guard put the rules back 2 seconds
  after it was in place, with nothing restarted.
- **The rules cleared:** after a restart of the firewall service and after
  `nft flush ruleset` on both servers, and after its reload, stop and start
  on Debian, the VPN's rules were back exactly as before within 32
  seconds. On Debian this also held with the panel and its helper stopped
  and after a reboot. Every time the guard put the rules back it wrote its
  line in the journal. At no look was the rule that lets the devices out
  loaded without the limit.
- **The owner's file:** with the limit's line commented out (both servers)
  nothing was put back at any look over three minutes. A device did not
  reach the internet; it reached the server and another device, and the
  journal said why, once. With the line removed or changed by one character
  (Debian) nothing was put back either. When the file was put back, the
  rules were back at the guard's next look.
- **Left as it was:** one of the limit's chains removed by hand while the
  rest stayed (Debian), and a VPN stopped on purpose (Ubuntu). A restart of
  the VPN in the same second as a look of the guard left one set of rules.
- **The guard's timer stopped:** Problems now said, in English and in
  Turkish, that the guard is turned off or stopped and that nothing puts the
  rules back by itself. After the timer was started the rules were back in 2
  seconds. With the timer disabled but still running (Ubuntu), the guard
  kept putting the rules back.

An earlier build of this release was checked on the same two systems on 11
and 12 December. That check found two faults, which the final build
corrects and the check above covers: the rule that lets the devices out was
put back alone where the limit's line was commented out, and Problems now
said the rules come back by themselves while the guard's timer was stopped.
It also saw what the final build's check did not repeat: a failing update
returned to alpha.164 by itself in under two minutes; removing the VPN in
the panel removed the guard with it; a server without the VPN got no guard;
a guard file the owner had changed was kept; and the guard read the
firewall's answers correctly with a Turkish language setting.

Not checked: firewalld and ufw, `netfilter-persistent`, a reinstall of the
nftables package, an update directly from alpha.163, a return to alpha.164
after a completed update, the text of the alert e-mails (the lab servers had
no confirmed administrator address) and Arch Linux.

## Evidence

No schema change: schema stays 82 (no migration, no new table, no new
setting row). The kept answer of the VPN's limit gains an optional field
(`guard`, one of the guard's fixed states), and the panel's helper a read
of the guard's state (`Agent.VPNRulesGuardV1`, read only); an earlier panel
ignores both. Release sequence 164 → 165. The risk summary's digest does
not change.

Tests by part:

- The guard's script, run by the shell against stand-ins of nft, wg and
  systemctl: `TestVPNGuardPutsTheTableBackFromTheConfigurationsLines`,
  `TestVPNGuardPutsBackOnlyWhatAClearingTook`,
  `TestVPNGuardCompletesTheMasqueradeItOwes`,
  `TestVPNGuardRunsNoLineTheConfigurationDoesNotHoldExactly`,
  `TestVPNGuardEarlierFormIsNotLetOutWithoutTheLimit`,
  `TestVPNGuardNeverLetsOutWithoutTheLimit`,
  `TestVPNGuardEveryPutBackWritesItsLine`,
  `TestVPNGuardReadsTheSectionAsWgQuickDoes`,
  `TestVPNGuardDoesNothingWhenTheVPNIsNotUp`,
  `TestVPNGuardReadsNftInTheCLocale`,
  `TestVPNGuardLeavesAGapThatClosesByItself`,
  `TestVPNGuardOpensNothingWithoutTheFilter`,
  `TestVPNGuardJournalsAChangedReasonOnce`,
  `TestVPNGuardNamesTheOwnersOtherLines`; with the real nft in a private
  network namespace, `TestVPNGuardPutsTheTableBackForReal`.
- The guard's text and where it is made:
  `TestVPNGuardScriptCarriesTheConfigurationsExactLines`,
  `TestVPNGuardFilesAreSealed`, `TestVPNGuardIsMadeOnlyForCelikPanelsLines`.
- Putting it in place, its state and removing it:
  `TestVPNGuardIsPutInPlaceOnlyWhereCelikPanelsVPNIs`,
  `TestVPNGuardFinishesAPlacementThatDidNotFinish`,
  `TestVPNGuardKeepsWhatTheOwnerChanged`, `TestVPNGuardWithoutItsRecord`,
  `TestVPNGuardFilesBelongToRoot`, `TestVPNGuardStateFollowsItsOwnFinding`,
  `TestVPNGuardIsOnOnlyWhileItsTimerRuns`,
  `TestVPNFilterStepPutsTheGuardInPlace`, `TestVPNGuardReadFillsItsState`,
  `TestSetupVPNWritesTheFilterRecordBeforeTheLine`,
  `TestVPNRemovalTakesTheGuardAlong`.
- The Problems now line: `TestVPNRulesNotLoadedLineIsWordedByTheGuardsState`,
  `TestVPNReadKeepsTheGuardsLatestState`,
  `TestVPNReadComesSoonWhileRulesAreNotLoaded`,
  `TestVPNNotLoadedLineLeavesSoonWhoeverRaisedIt`;
  on the screen, `web/tests/vpn-rules-guard.test.mjs`.

`TestVPNGuardPutsTheTableBackForReal` skips on a system without nft or
without unprivileged network namespaces; the CI log does not list skipped
tests, so it is not shown whether it ran there.
