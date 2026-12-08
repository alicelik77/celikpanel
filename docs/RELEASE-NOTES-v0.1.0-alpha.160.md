# v0.1.0-alpha.160

[Türkçe](RELEASE-NOTES-v0.1.0-alpha.160.tr.md)

> **Published** on 2026-12-06 (UTC): release commit `db4fc5ea6`, GitHub pre-release at 08:58:45Z, download portal at about 09:05Z (public check 27/27).

**Programs that compile code while they run, such as Node.js and Java, can
now be allowed one program at a time.** An uploaded program (Programs) has a
new setting in its Settings, "This program compiles code while it runs".
With it on, that program alone may use memory that is both writable and
executable, which such runtimes need; every other limit of the program
stays. A new permission decides who may turn it on. The risk summary the
administrator reads before offering programs gains one line, and its lines
about ports now say exactly what is enforced. **Because the summary changed,
the administrator offers uploaded programs and Python apps again once per
server after the update** (see "What to expect after updating"). The
panel's database layout changes (schema 82). **Only the owner updates
installed panels, from the panel's own update screen.**

## Updating from alpha.159

1. Update from the panel's own update screen, as before.
2. **The panel's database layout changes** (schema 82): every program gets
   the new setting, off, and the new permission is added where uploaded
   programs are already included. No row is changed or removed. An update
   that fails before the new panel has started returns to alpha.159 by
   itself, with the panel's database put back from the snapshot the update
   takes before it changes anything. A completed update is not taken back;
   see "Going back to alpha.159" below.
3. **Nothing needs to be done before the update.** Nobody is signed out. No
   site, web server, PHP service, database or program is restarted or
   changed by the update.
4. **After the update, the administrator offers uploaded programs and
   Python apps again** in Store → Catalog management, once per server. Until
   then, what runs keeps running and can be started, stopped and restarted;
   creating a program, saving its settings and Deploy wait.

## What this release gives

### The setting for Node.js and Java programs

A program's Settings (Programs → the program → Settings) has the box **"This
program compiles code while it runs (Node.js, Java and similar)"**, with the
line: "Turn this on only if your program needs it. The program may then
create memory that is both writable and executable, which the protection
otherwise forbids. Everything else of the protection stays. The change
applies when you press Deploy." The same box is in the form that creates a
program.

- **Only for uploaded programs.** A Python app has no such setting, and the
  server refuses it for one.
- **Off by default**, for every program that exists today and for every new
  one.
- **Nothing changes before Save**, and nothing changes on the server before
  Deploy: Save answers "Saved. It applies on the next deploy.", and the
  program keeps running as it was.
- **The card shows the setting**: "Compiles code while it runs · On" or
  "Off", with "Applies at the next Deploy" while the running program does
  not follow the setting yet.
- **Clearing the box** on a deployed program says before Save: "With this
  off, a program that needs it will not start at the next Deploy."
- **Beside a start failure** of an uploaded program with the setting off,
  the card says that a program which compiles code while it runs needs this
  setting and offers "Turn it on in Settings". That ticks the box in
  Settings and saves nothing; the line under it says to press Save, then
  Deploy. Where the permission is not included, the card names whom to ask
  instead.

### What it changes and what it does not

With the setting on, the program's service is written without the one rule
that forbids memory that is both writable and executable, and with a comment
that says why. Everything else stays exactly as before: the site's own
account, only its own folder, no other site's files or processes, nothing
started from outside its own folder, the same network rules, the same
memory, processor and process limits. On the lab's two servers the only
difference between a program with the setting off and on was that one rule;
a test program's two attempts at such memory changed from refused to
allowed, and every other attempt gave the same answer (see "Checked in the
lab").

### The permission "Uploaded programs that compile code while they run"

- **Open by default wherever uploaded programs are included.** The update
  adds it to every plan, reseller and subscription that lists permissions
  one by one and includes uploaded programs; a plan with every permission
  has it by itself. A plan without uploaded programs gets nothing.
- **The administrator** can leave it out of a plan, or hide it on the whole
  server, like any permission (Users → Rights, and Plans: "Uploaded programs
  that compile code while they run · Counts only where uploaded programs are
  included."). **A reseller** can only narrow it for their own customers.
- **Without it** the box is not shown, a create with the setting on is
  refused ("Nothing was made: this subscription does not include
  “Uploaded programs that compile code while they run”. Ask … to include it,
  or create the program with the setting off."), turning it on in Settings
  is refused with nothing changed, and the Programs tab says
  that such a program stops at start here and whom to ask: the
  administrator, or the reseller by name.
- **The administrator's own action** on a customer's program is not limited
  by plans, as for every other permission.

### When the permission is closed later

- **What runs keeps running and can be started, stopped and restarted.** The
  log, the environment and removal keep working, and Settings still saves
  the other settings with the box left on.
- **Deploy is refused with the reason**, before anything is changed:
  "Nothing was changed: “compiles code while it runs” is not included for
  this subscription. Ask … to include it, or clear the setting in the
  program’s Settings and deploy. A program that is running keeps running."
  The card says the same beside the setting, and never "Applies at the next
  Deploy" then.
- **Nothing is quietly changed back.** A Deploy never writes the rule back
  on its own, and nothing restarts a program for this.

### The server owner's own restriction

A server's owner can put the restriction back for one program with their
own systemd setting (a drop-in). CelikPanel respects it, never writes over
it, and the card says so: "This server’s owner has turned the restriction
back on for this program with their own setting. From the program’s next
start, memory that is both writable and executable is forbidden again and
this setting has no effect until they remove theirs; ask the server’s
administrator. A Deploy does not change this." The other way round, an
owner's own setting that turns the restriction off for a program whose
setting is off is named too, and a Deploy then stops that program at its
protection check.

### The risk summary

The administrator reads the risk summary in Store → Catalog management
before offering uploaded programs or Python apps.

- **One new line** for uploaded programs, under "Remains a risk": "A program
  whose owner turned on “compiles code while it runs” may create memory that
  is both writable and executable; the rest of the protection still limits
  what it reaches. A plan can leave out the permission “Uploaded programs
  that compile code while they run”."
- **The lines about ports now say exactly what is enforced**, for uploaded
  programs and Python apps. "It can": "Listen on its own port, which
  CelikPanel publishes through the site’s HTTPS address; a program found
  listening on an address other than 127.0.0.1 is refused at Deploy and
  reported on its card afterwards" and "Open connections to anything that
  listens on this server itself (127.0.0.1 and local sockets), including
  databases, other sites’ programs and CelikPanel’s own port; each asks for
  its own sign-in where it has one". "The sandbox blocks": "Listening on any
  port but its own". "Network": "CelikPanel publishes it to visitors over
  HTTPS at the domain’s address, through the web server". The earlier lines
  said that the sandbox blocks reaching other inside services and that a
  program is reached only through the site's HTTPS address; neither was
  enforced, and they are gone.

### The Programs card while an offer is closed

While uploaded programs or Python apps are not offered on the server (the
offer was withdrawn, or a release changed its risk summary), or the
subscription's plan leaves them out:

- **Start, Stop and Restart stay open.** They are closed only where the
  server refuses them: a security hold, a suspended subscription, or a
  reduced protection level the administrator has not accepted. The same
  holds for a full disk.
- **The card says what waits and who acts**, naming the kind by its own name
  ("Python apps" on a Python app's card): "Uploaded programs are not offered
  on this server just now. What runs keeps running, and a deployed program
  can still be started, stopped and restarted; the log, environment and
  removal keep working. Deploy and saving the settings wait." Then "Ask the
  administrator to offer this kind again", or, where a plan leaves the kind
  out, the person who can include it, by name. The administrator reads where
  to do it: "Read the risk summary in Catalog management and offer this kind
  again", or "Include this kind in this subscription’s plan under Users".
- **Deploy** is closed while the offer is closed; **Save** stays open, and
  the server answers it with the reason.

### A Python offer made with source builds

A Python offer that the administrator made on alpha.159 with "Also allow
building packages from source" ticked is asked again like every offer, and
its entry in Catalog management shows source builds as chosen, with the box
already ticked. Offering again as shown keeps them. The earlier choice never
opens the offer by itself.

## Before updating: what the server's owner should know

- **Nothing needs to be done before the update.**
- **From which releases.** A server on alpha.159 updates as before. A server
  on an earlier release updates directly too; what such an update does with
  sign-ins is described in "Before updating" of the
  [alpha.154 release notes](RELEASE-NOTES-v0.1.0-alpha.154.md).
- **Plan the moment to offer again.** Right after the update, nobody can
  create a program or Python app, save a program's settings or deploy one
  until the administrator offers each kind again (next section). Programs
  that run are not affected.

## What to expect after updating

- **Nobody is signed out, and no site, web server, PHP service, database,
  FTP or SSH service or program is restarted or changed.** The update
  restarts the panel and its helper on the server, as every update does. It
  rewrites no program's service: a program's service changes only when
  someone presses Deploy. **Mail:** at every start of the panel, and so at
  every update, the panel checks the mail server's settings and has Postfix
  read them again, and Dovecot where CelikPanel's settings for it need this.
  Both are reloaded, not restarted: they keep running and keep the
  connections they hold.
- **What a visitor of a hosted site notices: nothing.**
- **The layout step** (schema 81 → 82) adds the setting, off for every
  program, and the permission where uploaded programs are included. It
  changes no existing row.
- **The screens change at once:** the box, the card's line and the new words
  are there at the next page load.

**After the update, the administrator offers uploaded programs and Python
apps again, once per server.** The risk summary changed, so the offers made
on alpha.159 (uploaded programs, and Python apps with or without source
builds) are closed until the administrator reads the summary and offers
each kind again: Store → Catalog management, the kind, "I have read …",
Offer to customers. Until then:

- **every program that runs keeps running**, and a deployed program can be
  started, stopped and restarted; its log, environment and removal keep
  working;
- **creating a program or Python app, saving a program's settings and
  Deploy wait**;
- **the administrator** sees each kind as "Not offered" in Catalog
  management, with: "This release changed the risk summary. Read it again
  and offer again; until then nobody can create a program, save a program’s
  settings or deploy one. Programs that already run keep running, and Start
  is not affected.";
- **a customer or reseller** reads on each program's card that the kind is
  not offered on this server just now, that what runs keeps running, and to
  ask the administrator to offer it again;
- **a reduced protection level** that the administrator accepted for an
  offer must be accepted again when the kind is offered again, as before.

## What this release does not change

- **No other protection is lifted.** Only the one rule, only for a program
  whose setting is on, only where the permission is included. Who may see,
  open or change what is otherwise as in alpha.159.
- **Node.js sites and Python apps are as before.** A Node.js site never had
  this restriction; a Python app has no such setting. Their risk summary's
  port lines are worded as above.
- **A program can still open connections to services that listen on the
  server's own inside address** (127.0.0.1 and local sockets), as the risk
  summary now says; each such service asks for its own sign-in where it has
  one.
- **The file manager and uploads** are as in alpha.159: a program's files go
  up over SFTP into `app/bin`, and the Upload button takes one file of at
  most 10 MB.
- **The points of the alpha.159 and alpha.158 notes under "What this release
  does not change" and "What this release does not protect against" stay as
  they were**, except the one this release answers: a program that compiles
  code while it runs no longer needs `--jitless` where the setting is
  allowed.

## Going back to alpha.159

- **An update that fails returns to alpha.159 by itself**, before the new
  panel has started: the panel's database is put back from the snapshot the
  update took first, so the layout is schema 81 again, without the setting
  and without the permission. No program has the setting then, because no
  Deploy ran on the new release.
- **A completed update is not taken back.** The panel offers no way back,
  and the release's `rollback.sh` refuses a completed update.
- **Do not bring alpha.159 back by hand.** alpha.159 does not open a panel
  database with this release's layout step, so it could only be brought
  back with the panel's database from before the update. If it were:
  - a program deployed with the setting on keeps running, and its service
    stays as this release wrote it, without the rule; alpha.159 starts,
    stops and restarts it with that service as it is, and its card shows
    nothing of the setting;
  - the next Deploy of that program on alpha.159 writes its service again
    with the rule, and a program that compiles code while it runs then
    stops at start (alpha.159's card then names `--jitless` or a Node.js
    site);
  - the offers are as they were before the update, open on alpha.159
    without offering again, and the permission no longer exists;
  - anything made or changed in the panel after the update is not in that
    database.
- **Installing this release again after that** starts with the setting off
  for every program: turn it on again in Settings before deploying such a
  program, and offer each kind again.
- **During the update itself,** while one of the panel and its helper is
  already the new one and the other not yet, each reads the other's
  answers: the older panel leaves aside what the new helper adds about the
  setting, and the new panel shows no "Applies at the next Deploy" from an
  older helper.
- **If CelikPanel is removed,** every program keeps running with its service
  as last written, with or without the rule.

## Known limits

- **Where a program fails to start, one line of the server's answer is still
  in English** in the Turkish interface ("Sunucunun yanıtı: the program
  stopped while starting …"); the Turkish sentences around it say the cause
  and the action.
- **The administrator has no single list of the programs with the setting
  on.** Each program's card shows it.
- **Creating a program does not make its folders.** On a site that has no
  `app/bin` yet (a static site, for example), make `app` and `app/bin` over
  SFTP before uploading the program into the folder the Programs tab shows.
- **A Deploy interrupted at one moment.** If the panel stops while a Deploy
  is writing the program's service, after the service was written but before
  the step was recorded, and the permission is closed before the Deploy
  continues, the Deploy is refused but the service it wrote stays; Start
  then runs the program with the setting.
- **When CelikPanel cannot read its own records** while checking a Deploy's
  hold, offer or suspension, the Deploy ends with "the server did not
  answer". (The check of the setting's permission names this case as it
  is.)
- **A Programs page that is already open** when the administrator offers a
  kind again keeps its notice and the closed Deploy until the page is loaded
  again.
- **The answer to Save while a kind is not offered** names the kind in
  English in the Turkish interface and shows "See my plan", although only
  the administrator can offer the kind again; the notice on the card says
  who acts. In Catalog management the notice for Python apps speaks of
  programs.
- **The known limits of alpha.159 stay as they were**: "starting" lasts at
  most two minutes after systemd started the program; the FTP row needs the
  server's state; and the known limits of alpha.158 it lists
  ([alpha.159 release notes](RELEASE-NOTES-v0.1.0-alpha.159.md)).

## Checked in the lab

Two runs on the pair of test servers, a Debian 13 server with the full
protection and an Ubuntu 24.04 server whose systemd has no BPF support (its
gap accepted by the administrator), on 6 December 2026, in English on the
first and in Turkish on the second: the main run between about 01:30 and
02:55 UTC, and a short check of the final build between 06:32 and 07:04 UTC
(at the end of this section). In the main run both servers were updated
from alpha.159 to a build of this release through the panel's own update
page, with an administrator, a reseller and a customer signed in on each.
**The main run was on a build made before this release's last two sets of
corrections**: the card's Start and Restart while an offer is closed, the
risk summary's port lines, the kept choice of source builds, the kind's
name on a Python app's card, and the check of the permission just before
the service is written were corrected after it. The short check looked at
the first three of these on the final build. The figures below are as
measured.

- **The update** was pressed at 01:33:45 and 01:34:01 UTC; the new panel ran
  at 01:35:03 and 01:35:20. Each update page reached its end by itself, with
  no sign-in form, and the other open tabs kept working. The web server, the
  databases, PHP, PostgreSQL and every running program kept their processes
  and start times; a program's service file was unchanged and not
  restarted. A reader outside asked a hosted site of each server about once
  a second and got 3733 of 3733 answers from each, from 01:33 to 02:37. The
  administrator saw the changed risk summary with the new line and offered
  again.
- **Node.js v26.14.0**: with the setting off it did not start, and the card
  named the likely cause and the action; with it on it ran and its site
  answered. **Java (Eclipse Temurin 21.0.13.1+2)**: the same, off and on, on
  the Debian server.
- **What the setting changes**, on both servers: a test program's two
  attempts at memory that is both writable and executable changed from
  refused to allowed; every other attempt (other folders, other processes,
  other accounts, the network) gave the same answer, and systemd's view of
  the service differed only in that one rule.
- **The permission closed** while Node.js ran with the setting: the process,
  its service file and its restart count stayed unchanged through refused
  Deploys and a restart of the panel; Deploy was refused with the words
  above, in English and Turkish; with the setting cleared, a Deploy stopped
  Node.js at start as expected; with the permission back it ran again.
  Without the permission the box was not shown, and a request that turned
  the setting on was refused.
- **The owner's own restriction** (a drop-in): the card said so; a Deploy
  stopped the program at start and left the drop-in untouched; with it
  removed the program ran again.
- **Going back.** A defective build of this release returned to alpha.159
  by itself on a copy of the Debian server: the panel ran on alpha.159 again
  about 1 minute 33 seconds after the press, with schema 81, no new column,
  the same files as before and a running program untouched.
- **Not checked in the lab:** going back from a defective build over this
  release with Node.js running under the setting; the product's own escape
  test for this setting (the lab's test program made the same attempts);
  the Turkish refusal of a create on a screen (the form shows no box without
  the permission); Java on the Ubuntu server.

**The short check of the final build**, on the same pair, 6 December 2026:

- **The update** from the main run's build to the final build, through the
  panel's own update page, was pressed at 06:32:28 and 06:32:44 UTC; the new
  panel ran at 06:33:59 and 06:34:14. Each page reached its end by itself,
  nobody was signed out, and a reader outside got 1335 of 1335 answers from
  a hosted site of each server between 06:32 and 06:55. The databases, PHP
  and every running program kept their processes and start times, and the
  programs' service files were unchanged. On the Debian server the web
  server was restarted in those minutes by Debian's own automatic package
  upgrade, which installed a newer nginx package; the update did not restart
  it, and no answer was lost.
- **Before the kinds were offered again:** Catalog management showed
  uploaded programs, and on the Ubuntu server Python apps, as "Not offered"
  with the words quoted above, and the Python offer made with source builds
  came with its box ticked. On a customer's card of a running program, Stop
  and Restart were open and Deploy was closed, with the notice quoted above
  in English and Turkish; a program was restarted, stopped and started
  again, and nothing else changed. Save in Settings answered with the reason
  and saved nothing.
- **The risk summary** read as quoted above, in English and Turkish.
- **After offering again,** the Node.js program was deployed with the
  setting on, ran and answered through its site. With the permission taken
  from its subscription, Deploy was refused with the words above in English
  and Turkish and the program kept its process; with the permission back it
  was deployed again.
- **Seen in this check:** a Programs page that was already open when the
  administrator offered the kind again kept its notice until the page was
  loaded again (see "Known limits").
- **Not run in this check:** a Python app's card while its offer is closed
  (the pair had no Python app); creating a program as a customer without the
  permission (the Settings form of such a customer showed no box, and the
  tab said whom to ask); the permission closed between a Deploy's steps.

## Evidence

Schema 81 → 82: migration `082_runtime_app_jit.sql` adds the column
`runtime_apps.jit` (0 or 1, default 0) and inserts the permission
`permission:program_jit` with `INSERT OR IGNORE` into every rights set that
lists permissions one by one and holds `permission:program_apps`; no
existing row changes. alpha.159 refuses a database whose ledger has entry
82. The risk summary's digest changes for uploaded programs and for Python
apps with and without source builds. The helper's answer about a program
gains three fields (the loaded value of the rule, and whether the service
file leaves it out or has it), and the request that writes and proves a
program's service one (the setting); an older helper leaves them out. New
reasons: `jit_create_not_granted`, `jit_settings_not_granted`,
`jit_not_granted`, `jit_kind`, `settings_changed` and the deploy's
`gate_unread`. The page's first-load path: 357.97 KiB of its 361 KiB
ceiling, 111.10 of its 112 KiB ceiling compressed; no ceiling raised (the
Turkish words of the Programs tab: 54.67 of 55 KiB, 13.93 of 14.25 KiB
compressed).

Tests by part:

- The service with and without the setting, and the proof that follows the
  record: `TestTheSwitchOffUnitIsByteForByteTheAlpha158Unit`,
  `TestTheUnitFileSaysWhetherItLeavesTheLineOut`,
  `internal/sitesandbox/program_jit_test.go`,
  `internal/siteruntime/program_jit_test.go`,
  `TestRuntimeAppRenderIgnoresTheJITFlagForAPythonTarget`.
- The layout step: `TestSchema81DatabaseUpgradesWithTheJITColumnAndThePermission`
  and the offline release-recovery fixtures pinned at 82.
- The permission, create, Settings and Deploy:
  `TestRuntimeJITCreateAndSettingsNeedTheRight`,
  `TestRuntimeJITSettingsKeepASwitchAlreadyOnAfterTheRightClosed`,
  `TestRuntimeJITRefusalNamesTheGrantorOfEachLayer`,
  `TestRuntimeJITStaleSaveWritesNothingAndTheOperationChecksTheRecordItRenders`,
  `TestRuntimeJITAdministratorActingIsNotLimitedByPlans`,
  `TestRuntimeJITOperationGateReadsTheRecordedActorsRoleNow`,
  `TestRuntimeJITResumeAtTheRenderAfterTheRightClosedIsRefusedBeforeTheRender`,
  `TestRuntimeJITGateThatCannotReadTheRecordsSaysSoAndChangesNothing`.
- The owner's own setting and the card's reading:
  `TestRuntimeAppStatusReadsWhetherTheFileLeavesTheLineOut`,
  `TestRuntimeJITAppliedTellsTheOwnersOwnSetting`.
- The risk summary and the offers: `TestTheRiskSummarySaysOnlyWhatThisReleaseEnforces`,
  `TestRuntimeEveryAlpha159OfferIsAskedAgain`,
  `TestRuntimeStaleOfferKeepsStartAndTheViewTellsWhoActs`,
  `TestRuntimeAlpha159SourceBuildOfferIsStaleAndKeepsTheChoice`.
- The screens, in English and Turkish: `web/tests/program-jit.test.mjs`,
  `web/tests/programs-plain-words.test.mjs`.
