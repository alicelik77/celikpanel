# v0.1.0-alpha.163

[Türkçe](RELEASE-NOTES-v0.1.0-alpha.163.tr.md)

> **Published** on 2026-12-11 (UTC): release commit `d53ecde7d`, GitHub pre-release at 10:47:57Z, download portal at about 10:51Z (public check 27/27).

**A security release with three corrections.** A device connected through
the panel's VPN now reaches only the internet. A reseller's or customer's
remote backup destination must now be a public address of another machine.
Site programs are now kept away from the cloud provider's metadata addresses
on Ubuntu 22.04, Ubuntu 24.04 and Debian 12 as well. Each correction is put
in place by itself a few minutes after the update; nothing has to be
pressed, and nothing is restarted for it. Some things a VPN device or a
backup destination did before are refused afterwards: read "Before
updating" first. The panel's database layout does not change (it stays
schema 82). **Only the owner updates installed panels, from the panel's own
update screen.**

## Updating from alpha.162

1. **Read "Before updating" below first.** It names what is refused after
   this update, and who acts.
2. Update from the panel's own update screen, as before.
3. **The panel's database layout does not change** (it stays schema 82). An
   update that fails before the new panel has started returns to alpha.162
   by itself. A completed update is not taken back; see "Going back to
   alpha.162" below.
4. Nobody is signed out. No site, web server, PHP service, database or
   program is restarted by the update or by the corrections it puts in
   place, and the VPN stays connected.

## What this release gives

### The VPN reaches the internet, nothing more

Since the VPN's first release, a device connected through the panel's VPN
could reach, through the tunnel, the server's private network, the cloud
provider's internal services and other accounts' VPN devices. Now a device's
traffic is forwarded only to public addresses of other machines. Through the
tunnel a device no longer reaches:

- the server's private network and the provider's internal addresses, the
  cloud metadata service included;
- other VPN devices;
- a mail server on port 25 (mail leaves a device through its mail
  provider's submission ports);
- anything over IPv6 (the tunnel carries IPv4 only).

What the server itself offers on its public address and on the tunnel's
address stays reachable as its firewall allows, as from anywhere else. A
website's or program's code on the server can no longer open a connection
to a VPN device; the server's administrator account (root) still can, so
the owner can test a device from the server.

On a server where CelikPanel set up the VPN, the filter is put in place by
itself about three minutes after the new panel has started. The VPN stays
up and connected devices stay connected: the rules are added to the running
VPN in one step, and the same rules are written into the VPN's own
configuration, so they come back at every start of the VPN, also without
the panel. A new VPN set up after the update has them from its first start.

The customer's VPN page says, while the filter is in place: "The VPN
carries your devices' traffic to the internet. Through it your devices
cannot reach this server's private network, the cloud provider's metadata
service or other accounts' VPN devices. This server's own websites and mail
stay reachable."

**The server's owner keeps the last word.** A VPN configuration or running
rule set that the owner changed is left exactly as it is: Problems now
names it for the administrator, with the exact line to add to the
configuration. A filter line the owner took out is never put back; Problems
now says so and what devices can reach again. Where the running rules were
cleared (for example by a restart of the firewall service), Problems now
says that restarting the VPN loads them again.

### Remote backup destinations of resellers and customers

Since remote backups came (alpha.118), a reseller, or a customer allowed to
keep their own remote backup destinations, could save a destination at any
address, and the panel connected there. Now a destination that belongs to a
reseller or a customer is reached only at a public address of another
machine. Refused are this server's own addresses, private, shared,
link-local and reserved networks, the cloud metadata addresses, and a name
that points to any of them. The address is checked before anything is sent
and again on the connection itself.

- **When the destination is added or changed,** the refusal comes at once,
  in the reader's language: nothing was saved and nothing was sent. The
  destination's owner enters the storage's public address and saves again.
- **A destination saved earlier that points to such an address** stays
  listed and is not changed. Its next run (a scheduled run, a send by hand,
  a restore, or listing its copies) is refused before any connection. The
  site's Backups tab shows the refusal on that operation; the destination's
  owner sees "Last check did not pass" on their own destinations screen. A
  refused scheduled run sends nothing and removes the local copy made for
  it; the site's own local backups and their schedule are untouched. A
  refused restore downloads nothing and leaves the site as it was.
- **The administrator's destinations,** server-wide or offered to accounts,
  work as before: a backup store on the private network stays the
  administrator's choice. For storage on the private network, the
  administrator can add it as a destination offered to accounts.
- The server's own technical detail of a refusal is shown to the
  administrator only; everyone else reads the reason and what to do.

The same rule now judges a proxy-type site's target, so its refusal also
names documentation and other reserved ranges.

### Site programs and the cloud metadata addresses

Since alpha.119, on Ubuntu 22.04, Ubuntu 24.04 and Debian 12, the service
files of a site's programs did not carry the line that keeps them away from
the cloud provider's metadata addresses. Where the site reach rules of
alpha.162 are in force, they already refused those addresses to a site's
code meanwhile. Now site programs, Python apps, service apps, Node.js
sites, a site's own PHP service, scheduled tasks and tool steps carry the
line on these systems too. Existing sites get it by themselves about three
minutes after the new panel has started: one line is added to each of
CelikPanel's own unchanged site units and systemd reads its files again.
Nothing is stopped or restarted; a program that is already running is held
to the line from then on.

- **A server whose own name server lies inside those addresses** (some
  cloud providers give a link-local resolver): the line would stop every
  name lookup of a site's programs, so it is not written there. On systems
  whose systemd has the BPF framework, the line had been written there
  since alpha.119 and had been stopping those programs' name lookups; the
  update takes it out of the units that had it. The administrator sees a
  note with the resolver's address beside the server's protection gaps: it
  closes nothing and asks for nothing. Where the site reach rules are in
  force, they still keep websites away from the metadata service on every
  port except name lookups. A server owner who wants the line points the
  server's name lookups at a local resolver; CelikPanel writes it at its
  next check.
- **A server running inside a container:** a note names the container
  manager and says that the line and the port rules may have no effect
  there and cannot be confirmed. It closes nothing either.
- A unit the server's owner changed is not written. Problems now names it,
  with who acts; a unit waiting for a running operation gets the line at
  the next hourly check.

### The first part of the database tool

This release also carries the first, unseen part of the database tool that
will take the place of the two PHP database tools. Nothing is offered,
nothing opens and nothing changes on any server: no released build carries
the tool's program.

## Before updating: what the server's owner should know

**After this update some things a VPN device and a backup destination did
before are refused.** Nothing is deleted, and hosted sites keep serving
their visitors.

| What is refused after the update | Who acts | What to do |
|---|---|---|
| A VPN device that reached an address of the server's private network or a provider's internal service through the tunnel | the server's owner | Services this server offers stay reachable at its public address or at the tunnel's address `10.8.0.1`, as its firewall allows. A service only on the provider's private network is not reached through the panel's VPN. |
| A VPN device that reached another VPN device | the devices' owner | The panel's VPN no longer connects devices to each other. |
| A VPN device that sent mail to a mail server on port 25 through the tunnel | the device's owner | Send through the mail provider's submission port (465 or 587), signed in. |
| A website's or program's code on the server that connected to a VPN device | the site's owner | The VPN no longer offers this. |
| A reseller's or customer's remote backup destination at this server's own address, a private or reserved address, or a name that points there | the destination's owner | Enter the storage's public address in the destination and test it. For storage on the private network, the administrator adds it as a destination offered to accounts. |

A VPN configuration the owner changed is not touched by the update:
Problems now names it with the line to add.

## What to expect after updating

- **Nobody is signed out.** The update restarts the panel and its helper on
  the server, as every update does.
- **No site, web server, PHP service, database, mail, FTP or SSH service or
  program is restarted by the update or by the steps below.**
- **About three minutes after the new panel has started,** when the server
  is quiet, two steps run by themselves. While the update or another change
  on the server is still running, each waits and tries again, up to twelve
  times, five minutes apart.
  - **The VPN's filter** (only where CelikPanel set up the VPN): the rules
    are added to the running VPN in one nftables transaction. The VPN
    interface is not taken down and the masquerade rule is not touched;
    then the configuration gets the filter line. A device's connections to
    addresses it may no longer reach stop; its connections to the internet
    go on.
  - **The site units' line:** one line is added to (or, where the server's
    name server lies inside the refused addresses, taken out of) each of
    CelikPanel's unchanged site units, then systemd reads its files again
    (`daemon-reload`). Nothing is stopped, started or restarted. A site's
    scheduled tasks are rendered again once, without restarting a timer or
    starting a task; systemd reads its files again for each site that has
    tasks.
- **Remote backups:** nothing runs at the update. A reseller's or
  customer's destination that points inside is refused at its next run.
- **Offers do not need to be made again.** The risk summary's digest does
  not change in this release (`internal/siteruntime/siteruntime.go:255`
  and `internal/serviceapps/catalog.go:289` hash the risk codes, and no
  code changes), so the offers made on alpha.162 stay open.
- **What a visitor of a hosted site notices:** nothing, during the update
  or after it.

## What this release does not change

- **Hosted workloads, DNS, mail, databases, scheduled jobs and certificate
  renewal run without the panel, as before.**
- **The VPN's filter** is one native `PreUp` line in the VPN's own
  configuration, `/etc/wireguard/wg0.conf`
  (`cmd/agent/vpn_forward_filter.go:200`), loaded by `wg-quick` before the
  interface exists; its `PostDown` line deletes the whole table
  (`cmd/agent/vpn_forward_filter.go:87`). When the panel or its helper is
  stopped or removed, the VPN keeps its rules and loads them at every start.
  To take the filter out, the server's owner deletes that line and restarts
  the VPN (`sudo systemctl restart wg-quick@wg0`); CelikPanel does not put a
  removed line back.
- **The site units' line** is an ordinary line of each unit file
  (`internal/sitesandbox/directives.go:67`), enforced by systemd itself;
  it stays in force without the panel or its helper.
- **The site reach rules of alpha.162** and the mail rules for websites are
  as before.
- **No right changes.**
- **The points of the alpha.162 notes under "What this release does not
  change" stay as they were.**

## Going back to alpha.162

- **An update that fails returns to alpha.162 by itself**, before the new
  panel has started. The two steps above have not run by then: they run
  about three minutes after the new panel has started.
- **A completed update is not taken back.** The panel offers no way back,
  and the release's `rollback.sh` refuses a completed update.
- **If alpha.162 ran again on a server where this release had made its
  changes:**
  - **The VPN** keeps its filter. alpha.162 still knows the configuration
    and the running rules as its own (it looks only for markers the new
    form keeps; alpha.162's `cmd/agent/vpn_rpc.go:473` and `:480`), keeps
    the configuration and the filter line when it syncs devices, and the
    rules come back at every start of the VPN. To take them out, the owner
    deletes the filter line and restarts the VPN.
  - **A site unit that carries the line** is read by alpha.162 as its own
    and started as before; the line stays in force.
  - **A site's scheduled tasks:** alpha.162 reads this release's record of
    them as changed and renders them once again, without the line where
    systemd lacks the BPF framework.
  - **Remote backup destinations:** alpha.162 no longer checks the address.
    A destination that was refused shows its last check as failed until it
    runs again.
  - **The database tool:** no server has any of its files: no released
    build carries its program, and without it every call of this release
    writes nothing (`cmd/agent/dbmanager_units.go:423`, `:433`, `:799`).

## Known limits

- **Ubuntu 22.04 and Debian 12 were not measured in our lab.** That a
  running program is held to the new line after systemd reads its files
  again was seen on Ubuntu 24.04 and Debian 13.
- **A running program that loses the line on Ubuntu 24.04.** When the
  line is taken out of a unit that had it (the server's name server moved
  inside the refused addresses after the line was written), a running
  Node.js site and a site's own PHP service stayed held to it in our lab
  and could not look names up; site programs and scheduled tasks were
  released at once, and on Debian 13 every kind was. The Node.js site was
  released by its Restart button; a restart of the site's PHP service was
  not tried. Nothing is restarted by CelikPanel for this.
- **What does not carry the metadata line** on any system: the shared PHP
  service, commands CelikPanel runs as a site's account, SSH and SFTP
  sessions, and the scheduled tasks of sites not yet moved into their
  limits. For them the site reach rules, where they are in force, refuse
  those addresses.
- **A kernel without the cgroup socket filter** is not detected; the line
  is then written but has no effect.
- **The VPN's limits:** what the server offers on its public address and
  on the tunnel's address is reached as the server's firewall allows,
  which can be more than the internet reaches where the provider filters
  the server from outside. A provider's internal service on a public
  address other than the known ones is not refused. If the server's
  default route later moves to another network card, devices' traffic is
  dropped until the VPN is set up again. A filter the owner added only to
  the running rules, and not to the configuration, is lost at the VPN's
  next restart.
- **Remote backup destinations:** an address that reaches this server but
  is on none of its network cards, a provider's private network in public
  address space, and a network's own address translation prefix cannot be
  known from the server and are not refused. A reseller's or customer's S3
  destination is connected to directly: on a server that reaches the
  internet only through a proxy, it fails as unreachable.
- **Arch Linux is experimental:** this release was not tried on it.
- **The known limits of alpha.162 stay as they were**
  ([alpha.162 release notes](RELEASE-NOTES-v0.1.0-alpha.162.md)).

## Checked in the lab

On 10 December 2026 the database tool's part was tried on a Debian 13
server and an Ubuntu 24.04 server with a lab-only build of the tool's
program, which no released build carries. No hard failure was found, and
sites, databases, PHP and mail kept their processes through the update and
through two automatic returns to the earlier release.

On 11 December 2026 the final build was checked on a Debian 13 server and
an Ubuntu 24.04 server, both updated from alpha.162 on the Updates screen.
The update finished by itself in about a minute, nobody was signed out, the
websites answered throughout and no service or site program was restarted.
A failing update returned to the previous version by itself, and neither
step had run. VPN devices reached the internet and the server's own sites,
while the server's private network, another account's device, the metadata
address and port 25 were refused; a VPN configuration the owner had changed
was left as it was, and Problems now showed the line to add. A customer's
backup destination that points to a private address was refused with a
plain reason in English and Turkish, its scheduled run sent nothing and
left the local backups alone, and the administrator's destination on the
private network kept working. On Ubuntu, site programs, Node.js sites, a
site's PHP service and scheduled tasks received the metadata line about
three minutes after the new panel had started, without a restart; on
Debian 13 they already had it. A unit the owner had changed was not
written and was named in Problems now; the line there left by itself at
the next hourly check after the owner added the line.

Where the lab put the server's name server inside the refused addresses,
the line was taken out and a note named the resolver. On Debian 13 every
unit could look names up afterwards; on Ubuntu 24.04 a running Node.js site
and a site's PHP service could not until restarted (see "Known limits").

Python apps, service apps and tool steps were not on the lab's servers; for
them the line is held by the tests below. On a server where the site reach
rules are in force, a site's code sees their refusal of the metadata
addresses first; the units' own line was seen acting on the server's
link-local IPv6 address.

## Evidence

No schema change: schema stays 82 (no migration, no new table, no new
setting row). The VPN step's answer is kept in an existing settings row;
the helper keeps its record of the VPN's filter and the database tool's
record as files in its private state directory. Release sequence 162 → 163.
The risk summary's digest does not change.

The screens' first load is 358.30 KiB (111.25 KiB compressed) of its
361 / 112 KiB ceiling. No existing ceiling was raised; the three new screen
parts have their own: the VPN filter's 3 / 1.25 KiB, its lines' 11 / 2.25
KiB and the metadata line's 11 / 3 KiB.

Tests by part:

- The VPN's filter: `TestVPNForwardFilterRenderedLineIsPinned`,
  `TestVPNFilterRulesTouchOnlyTheVPNInterface`,
  `TestVPNForwardFilterStepOnAnEarlierFormServer`,
  `TestVPNForwardFilterStepLeavesAnOwnerChangedServerAlone`,
  `TestVPNForwardFilterStepFailureTakesNothingDown`,
  `TestVPNForwardFilterLiveStepLaunchesOnlyReadsAndOneTransaction`,
  `TestVPNForwardFilterLoadsForReal`, `TestVPNForwardFilterOutputSparesRootOnly`,
  `TestVPNForwardFilterCutsAFlowOpenedBeforeTheAdd`,
  `TestVPNPeerSyncKeepsTheFilterLine`, `TestVPNForwardFilterProblemLines`,
  `TestVPNStatusPageStateIsTrueNow`; the screens: `web/tests/vpn-forward-filter.test.mjs`.
- Remote backup destinations: `TestAddressRule`, `TestInternalIPv4PrefixesAreTheRule`,
  `TestS3GuardRefusesInsideAtTheDial`, `TestSFTPGuardRefusesInsideAtTheDial`,
  `TestGuardRefusalIsTheSameForOpenAndClosedPorts`,
  `TestRemoteDestinationAddressRuleByRoleOnTestAndSave`,
  `TestRemoteDestinationSavedEarlierIsRefusedAtItsNextRun`,
  `TestRemoteDestinationRefusedRestoreLeavesTheSite`,
  `TestRemoteBackupTechnicalDetailIsTheAdministrators`,
  `TestProxyTargetRuleSharedRanges`; the screens: `web/tests/remote-backup-address.test.mjs`.
- The metadata line: `TestTheAddressBlockLineIsPinned`,
  `TestAResolverInsideTheRefusedAddressesHoldsTheBlockBack`,
  `TestNoKindRendersOrExpectsTheBlockWhereTheResolverIsInside`,
  `TestTheTwoNotesCloseNothing`, `TestTheNotesChangeNoDigestAndNoAcceptance`,
  `TestTheAddressBlockStepAddsTheLineInPlaceAndRestartsNothing`,
  `TestTheLineLeavesWhereAResolverIsInsideTheRefusedAddresses`,
  `TestTheOwnersOwnLineCountsAndAnythingElseIsNamed`,
  `TestTimersOfAnEarlierRenderGetTheAddressBlockOnceAtTheNextStart`,
  `TestTheAddressBlockStepsLinesSayWhoActs`; the screens:
  `web/tests/address-block-problems.test.mjs`.
- The database tool's part: `TestDBManagerRenderTables`,
  `TestDBManagerNotCarriedRefusesBeforeAnything`,
  `TestDBManagerStopVerdictTable`, `TestDBManagerStateAndPrepareAgreeOnOpen`,
  and the return's stop: `deploy/test-rollback-dbmanager-stop.sh`.
