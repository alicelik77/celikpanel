# v0.1.0-alpha.168

[Türkçe](RELEASE-NOTES-v0.1.0-alpha.168.tr.md)

**A release that carries the database tool's program and screens.** Every
release is now built with CelikDBManager `v0.1.0-beta.1`: its program and its
screens, checked against its signature when the release is built. Nothing is
fetched when a server installs or updates. Nothing is offered and nothing new
appears on any screen: the tool is not installed, its door stays closed and
nothing listens on port 1925. The two PHP database tools work as before. The
panel's database layout does not change (it stays schema 82). **Only the
owner updates installed panels, from the panel's own update screen.**

## Updating from alpha.167

1. Update from the panel's own update screen, as before.
2. **The panel's database layout does not change** (it stays schema 82). An
   update that fails before the new panel has started returns to alpha.167
   by itself. A completed update is not taken back; see "Going back to
   alpha.167" below.
3. Nobody is signed out. No site, web server, PHP service, database, mail
   service, DNS service, firewall, VPN or program is restarted by the
   update: each keeps its running process.

## What this release gives

### The database tool travels inside the release

- **The program** is placed at `/opt/celikpanel/bin/celikdbmanager`, owned by
  root, mode 0755, beside the panel and its helper. Nothing starts it.
- **The screens** are inside the panel's own program.
- **Checked when the release is built.** The release takes exactly the
  tool's release named in `deploy/dbmanager/PIN`: its signature is checked
  with the tool's public key, every file of its archive is checked for its
  place, its kind and its mode, and the program must have the checksum the
  pin names. A release whose files do not pass is not built. A server
  fetches nothing of the tool when it installs or updates.
- **Its licence and notices** are in the release, in
  `third-party/celikdbmanager/`: its licence, its release record, where its
  exact source is published, and the licences of the parts it is built
  from. CelikDBManager is a separate CELIKBROS program, carried unmodified
  under its own licence; nothing is charged for it by itself (`NOTICE` and
  `LICENSE` say so).

### What changes on a server at rest

- **The panel asks its helper about the tool.** When the panel starts it
  asks its helper to stop every running instance of the tool, and asks again
  until that succeeds; then it reads the tool's state from the helper every
  30 seconds. Neither request writes anything. On a server without the tool
  the answer is "not installed", so the door stays closed. A panel that runs
  without HTTPS asks nothing.
- **Port 1925 stays unbound** while the tool is not installed, and the
  panel's pages do not name it. Install is not on any screen, and the tool
  is not in the list of components.

## Before updating: what the server's owner should know

**Nothing has to be done before this update.**

The update keeps a copy of the earlier programs while it runs, as every
update does. With the tool's program each kept copy and each prepared
release is about 16.7 MB larger.

## What to expect after updating

- **Nobody is signed out.** The update restarts the panel and its helper on
  the server, as every update does.
- **No site, web server, PHP service, database, mail, DNS, FTP or SSH
  service, firewall, VPN or program is restarted by the update:** each keeps
  its running process.
- **Nothing new on any screen.** The databases' screens and the two PHP
  database tools look and work as before.
- **One new file,** `/opt/celikpanel/bin/celikdbmanager`. No service of the
  tool exists or runs, and nothing listens on port 1925.
- **What a visitor of a hosted site notices:** nothing, during the update or
  after it.

## What this release does not change

- **Hosted workloads, DNS, mail, databases, scheduled jobs and certificate
  renewal run without the panel, as before.**
- **The two PHP database tools** open on their own door on port 1924 as
  before.
- **No right changes.**
- **The points of the alpha.167 notes under "What this release does not
  change" stay as they were.**

## Going back to alpha.167

- **An update that fails returns to alpha.167 by itself**, before the new
  panel has started. The return puts back the earlier programs exactly as
  they were, so the tool's program file is gone again.
- **A completed update is not taken back.** The panel offers no way back,
  and the release's `rollback.sh` refuses a completed update.
- **If alpha.167 ran again,** it would not look at the tool's program file:
  it carries no screens, so its door stays closed and it asks its helper
  nothing about the tool.

## Known limits

- **A server installed from source** (not from a published release) has no
  program file of the tool and its panel carries none of the tool's
  screens. An update to a published release brings both.
- **Each kept copy of the programs and each prepared release** is about
  16.7 MB larger, for as many of each as the server keeps.
- **Arch Linux is experimental:** this release was not tried on it.
- **The known limits of alpha.167 stay as they were**
  ([alpha.167 release notes](RELEASE-NOTES-v0.1.0-alpha.167.md)).

## OPEN: the check of the final build on Debian and Ubuntu

**OPEN: the check of the final build on Debian and Ubuntu.** This part is
replaced by what was checked on Debian 13 and Ubuntu 24.04 lab servers.

## Evidence

No schema change: schema stays 82 (no migration, no new table, no new
setting row). No record format changes. The update's and the return's
publication of the programs gains one fixed place, for the tool's program,
published with mode 0755: an update from alpha.167 publishes the new
release's program, and a return restores the earlier programs exactly, which
leaves no program file of the tool. The update puts the new release's
recovery kit in place before anything is stopped, so that kit writes and
reads every record of the update and of its return. The release's checksum
list names the new files. The helper's compatibility declaration keeps its
format. Release sequence 167 → 168. The risk summary's digest does not
change.

Tests by part:

- The check of the tool's release: `TestParsePinIsStrict`,
  `TestCommittedPinAndKey`, `TestVerifyAcceptsTheReleaseLayout`,
  `TestVerifyRefusesEachMismatchWithItsWord`,
  `TestScreenNamesThatWouldChangeTheirFolderAreRefused`,
  `TestRealReleaseFiles`, `TestTwoFetchesAtOnce`.
- The build that carries the tool: `TestCurrentInACarryingBuildIsThePin`,
  `TestCurrentWithoutTheCarryingBuildIsNone`,
  `TestDBManagerCarriedScreensAreThePlacedRelease`, `TestManagementBuildTags`,
  `TestCarryingTagGatesOnlyItsFiles`, `TestHeaderConstraintsReadOnlyTheHeader`;
  the release archive's own test `deploy/test-dns-owner-tools-package.sh`
  and `deploy/test-bootstrap-update-contract.sh`; two builds of the release
  give the same archive.
- The update, the return and the recovery:
  `TestDBManagerProgramOnTheRealUpdatePathAtEveryCheckpoint`,
  `TestDBManagerProgramMaterialPreparationKilledAtEveryPoint`,
  `TestDBManagerProgramFollowsCandidateAndSnapshotAtEveryCheckpoint`,
  `TestDBManagerProgramForwardCrashThenReturn`,
  `TestDBManagerProgramOwnerEditBlocksReturn`, `TestDBManagerProgramMaterial`,
  `TestDBManagerProgramMaterialCompletion`,
  `TestDBManagerProgramSlotNameIsTheSandboxProgram`;
  `deploy/test-dbmanager-carried-return.sh`, also with alpha.165's own
  `rollback.sh`.
- The panel's page rules: `TestDBManagerPanelPolicyNamesTheDoorOnlyWhileItListens`
  and `TestDBManagerPanelPolicy`.
