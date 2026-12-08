# v0.1.0-alpha.161

[Türkçe](RELEASE-NOTES-v0.1.0-alpha.161.tr.md)

> **Published** on 2026-12-06 (UTC): release commit `1f10dea94`, GitHub pre-release at 19:28:13Z, download portal at about 19:32Z (public check 27/27).

**A security release for Arch Linux: the PostgreSQL that CelikPanel
installed there now checks local sign-ins.** On Arch Linux, PostgreSQL's
own first-run step wrote rules that let local sign-ins in without a check,
and CelikPanel kept them. This release changes those rules once, by itself,
to the ones Debian and Ubuntu give a cluster: over the local socket the
administrator role signs in only as its own system account, and every other
database user with its password. MariaDB on Arch Linux no longer keeps its
first-run sample accounts. Debian and Ubuntu servers were never in this
state, and nothing changes for them. The Store, Catalog management and the
Programs tab say each thing once, in plain words, and update by
themselves; every Programs action runs in the panel's progress window.
**Arch Linux is now experimental**: release candidates are tried on Debian
and Ubuntu. The panel's database
layout does not change (it stays schema 82). **Only the owner updates
installed panels, from the panel's own update screen.**

## Updating from alpha.160

1. Update from the panel's own update screen, as before.
2. **The panel's database layout does not change** (it stays schema 82). An
   update that fails before the new panel has started returns to alpha.160
   by itself. A completed update is not taken back; see "Going back to
   alpha.160" below.
3. **On Debian and Ubuntu nothing needs to be done before the update.**
   Nobody is signed out. No site, web server, PHP service, database or
   program is restarted or changed by the update.
4. **On Arch Linux with PostgreSQL, read "Before updating" first.** About
   three minutes after the update, local jobs and programs that signed in to
   PostgreSQL without a password need their user's password.

## What this release gives

### On Arch Linux, PostgreSQL checks local sign-ins

This concerns only a server on Arch Linux whose PostgreSQL still has the
rules PostgreSQL's first-run step wrote, unchanged.

- **A new PostgreSQL cluster** that CelikPanel makes on Arch Linux is made
  with `peer` on the local socket and `scram-sha-256` on the loopback lines,
  the way Debian and Ubuntu give a cluster.
- **An existing cluster whose rules are still exactly the first-run ones**
  is changed once, by itself, about three minutes after the new panel has
  started, when the server is quiet. CelikPanel writes one added line,
  `local all postgres peer`, before the first-run rule `local all all`;
  `local all all` and the loopback `host` lines get `scram-sha-256` (`md5`
  while a database user keeps an older password form); local replication
  gets `peer`. Every other line stays as it was. The earlier file is kept
  beside it as `pg_hba.conf.celikpanel-backup-<time>`. PostgreSQL is asked
  first whether it accepts the new file, and is then reloaded, not
  restarted: connections that are open stay connected.
- **What the server's owner sees** on PostgreSQL's page in Components, at
  the top:
  - before the change: "Local sign-ins to this PostgreSQL are not checked
    yet (…). CelikPanel makes the change by itself; then, over the local
    socket, its administrator signs in only as its own system account and
    every other database user with its password.";
  - after it: "Since {time}, local sign-ins to this PostgreSQL need a
    password: over the local socket postgres, its administrator, signs in
    only as the postgres system account (sudo -u postgres psql), every other
    database user with its password. The server’s administrator runs a job
    that signed in as postgres as that system account and gives any other
    job or program that signed in without a password its user’s password."
    The activity record has one line for the change, with the same words.
- **Only where programs were seen signing in over the local socket without
  a password** (under a database user other than the administrator), the
  change is not made by itself. The page names those users and the day they
  were first seen, says to check that each program has its user's password,
  and offers the button **"Make the change now"**. Open connections stay
  connected when it is pressed. CelikPanel does not make this change by
  itself later while it remembers those programs.
- **The change also waits** where a database user can sign in without a
  password or with one that has expired, where a password CelikPanel holds
  for one of its records of this PostgreSQL is not the one PostgreSQL holds,
  where such a record signs in as the administrator over the local socket,
  or where CelikPanel could not first open its own account there. Each line
  names the users or records and the one action, then **Try again**.
- **A file with other rules** that still lets local sign-ins in without a
  check, the first-run rules put back after the change, and a cluster whose
  administrator role is not named `postgres` are left to the server's
  administrator. The page says so and gives one way that the Access rules
  editor on the same page accepts: "In Access rules on this page, put the
  line “local all postgres peer” first, give every “trust” line a password
  method (“scram-sha-256”, or “md5” while database users still have older
  passwords) and save; this notice then goes away."
- **On Debian and Ubuntu** the step does nothing: it returns before it reads
  anything on any system other than Arch Linux's package family, and the
  panel opens no account for it there.

### MariaDB's first-run accounts on Arch Linux

- **A new MariaDB** on Arch Linux is set up without the sample database and
  without the sample accounts.
- **An existing MariaDB** on Arch Linux loses the first-run sample accounts
  without a name (on `localhost` and on the server's own host name) and the
  open grants on the `test` databases, where they are exactly as the
  first-run step wrote them. No database is removed and no other account is
  touched. MariaDB's privilege tables are reloaded; MariaDB is not
  restarted. One activity line says what was removed; where the sample
  databases hold tables, it names them and says their users now need a grant
  of their own.

### The Store, Catalog management and Programs say what is true

These are words, where they stand and when a screen reads again. What is
accepted, recorded or offered on the server does not change.

- **The Store right after an update.** The administrator's Store checks
  this server's components itself. One line stands above the cards while
  the check runs and says that nothing needs to be done, and the cards fill
  in by themselves when it ends. A card whose state is not known says only
  that and no longer reads "Not supported on this server". If the check
  cannot finish, the same line says why and offers "Check again". A
  reseller's Store starts no check; while the state is not known it reads
  again every 20 seconds while the page is visible.
- **Catalog management.** The reduced-protection warning stands once, at
  the top of the page, instead of in every kind's block. The status reads
  "offered with the reduced sandbox accepted" instead of a code. The line
  about Python is whole in the interface's language, and "Install Python"
  stands only where installing is the cure. The notice that a kind has to
  be offered again names its kind.
- **The Programs tab.** The notice for a kind the administrator has to
  allow again says why, where (Store → Catalog management → the kind) and
  which button ("Offer to customers"). The administrator gets "Open Catalog
  management" beside it. The notice goes away by itself and Deploy opens
  once the kind is allowed again: the tab reads again every 20 seconds
  while it shows such a notice. The answer to Save for a kind that is not
  allowed on the server names the kind in the interface's language, says
  that only the administrator can allow it, and has no "See my plan".
- **Every Programs action in the progress window.** Deploy, Deploy again,
  Start, Stop, Restart and Remove run in the panel's locked progress window
  with the server's steps and the time passed, and end with "Completed" or
  with the reason, who acts and the next step. Remove still asks its
  question first. A second quick press sends nothing more.
- **A failure is said once,** in one box, in the interface's language: no
  English sentence of ours stands in the Turkish screen. It says what the
  site's visitors get now: for example, after a deploy again whose program
  answers its health path with an error, visitors get the program's own
  answer until a working version is deployed. The system's own error text
  is shown, labelled, to the administrator only.

### Arch Linux is experimental

CelikPanel installs and runs on Arch Linux as it is today, but release
candidates are tried on Debian and Ubuntu only, and a rolling update can
change what works. The systems page says so
([celikpanel.net/systems.html](https://celikpanel.net/systems.html)), as do
the installer on Arch Linux and the panel's description of the system.

## Before updating: what the server's owner should know

- **Debian and Ubuntu: nothing needs to be done before the update.**
- **From which releases.** A server on alpha.160 updates as before. A server
  on an earlier release updates directly too; what such an update does with
  sign-ins is described in "Before updating" of the
  [alpha.154 release notes](RELEASE-NOTES-v0.1.0-alpha.154.md), and with
  programs and Python apps in "What to expect after updating" of the
  [alpha.160 release notes](RELEASE-NOTES-v0.1.0-alpha.160.md).

**Arch Linux with PostgreSQL: after the update, local jobs and programs
that signed in to PostgreSQL without a password need the password.** Where
no such program is signed in at the moment CelikPanel looks, the change is
made by itself about three minutes after the update, and nobody is asked.
A job that runs only now and then is not seen. In this order:

1. **Before the update**, find what signs in to PostgreSQL on this server
   without a password: scheduled jobs (root's and the sites'), scripts,
   backups made outside CelikPanel, and site settings with an empty
   password.
2. **Give each its own database user's password** (in its settings, or in
   a `.pgpass` file of the system account it runs as). A job that signs in
   as `postgres` runs as the `postgres` system account instead
   (`sudo -u postgres …`, for example a root `psql -U postgres` or
   `pg_dump -U postgres`).
3. **After the update**, open PostgreSQL's page in Components. "Not checked
   yet": the change follows within minutes. Names of programs with "Make the
   change now": check that each named program has its password, then press
   it. "Since …": the change is made.
4. **If a job stops afterwards**, the page and the activity record say since
   when; give it its user's password, or run it as the `postgres` system
   account if it signed in as `postgres`.

What CelikPanel itself does with PostgreSQL (sites' databases and users,
password changes, backups and restores, remote access) keeps working after
the change.

## What to expect after updating

- **Nobody is signed out.** The update restarts the panel and its helper on
  the server, as every update does.
- **On Debian and Ubuntu, no site, web server, PHP service, database, FTP or
  SSH service or program is restarted or changed.** **Mail:** at every start
  of the panel, and so at every update, the panel checks the mail server's
  settings and has Postfix read them again, and Dovecot where CelikPanel's
  settings for it need this. Both are reloaded, not restarted.
- **On Arch Linux,** about three minutes after the new panel has started and
  only when the server is quiet: PostgreSQL's rules file is changed once and
  PostgreSQL reloads it (not a restart; open connections stay connected),
  and MariaDB's first-run accounts are removed and its privilege tables
  reloaded (not a restart). While the update or another service change is
  still running, the step waits and tries again, up to twelve times, five
  minutes apart; what is still due is tried again in the hourly round. The
  step never runs while the update could still go back.
- **What a visitor of a hosted site notices:** on Debian and Ubuntu,
  nothing. On Arch Linux, nothing for a site whose code signs in to
  PostgreSQL with its user's password, as CelikPanel's sites do; a site
  whose code signs in to PostgreSQL without a password stops reaching its
  database from the change on, until it is given its password.
- **Offers do not need to be made again.** The risk summary of uploaded
  programs and Python apps does not change in this release, so the offers
  made on alpha.160 stay open and nobody has to offer programs or Python
  apps again because of this release.
- **The screens change at once:** the PostgreSQL page's line, the Store,
  Catalog management, the Programs tab, the systems words and the setup
  wizard's words are there at the next page load.

## What this release does not change

- **No other protection and no right changes.** Who may see, open or change
  what is as in alpha.160.
- **Debian and Ubuntu servers** keep their PostgreSQL and MariaDB exactly as
  they are.
- **What programs, Python apps and Node.js sites do on the server** is as
  in alpha.160; only how the Programs tab shows their actions and failures
  changes.
- **Two things a server's owner on Arch Linux should know**, as they are:
  - where no program other than the administrator's is seen signed in over
    the local socket, the change is made by itself at the first try after
    the update; nobody is asked;
  - afterwards a job that signs in as PostgreSQL's administrator role from
    another system account (root's own `psql -U postgres`, for example) is
    refused, as on Debian and Ubuntu: such jobs run as the `postgres` system
    account.
- **The points of the alpha.160 notes under "What this release does not
  change" stay as they were.**

## Going back to alpha.160

- **An update that fails returns to alpha.160 by itself**, before the new
  panel has started. The change to PostgreSQL's rules is not made by then:
  it waits three minutes after the new panel has started and never runs
  while the update holds its lock.
- **A completed update is not taken back.** The panel offers no way back,
  and the release's `rollback.sh` refuses a completed update.
- **On Arch Linux the change is not undone by going back.** If alpha.160
  ran on such a server again, PostgreSQL's rules file would stay as this
  release wrote it, and the earlier file would stay beside it as
  `pg_hba.conf.celikpanel-backup-<time>`. alpha.160 neither reads nor
  changes CelikPanel's record of the change. CelikPanel's own way in (the
  `postgres` system account over the local socket) keeps working; if
  alpha.160 cannot sign in with a record's password, the administrator gives
  CelikPanel's account a new password on PostgreSQL's page.
- **A server's owner who wants the earlier rules** copies the kept file back
  over `pg_hba.conf` and has PostgreSQL reload, or edits Access rules on the
  PostgreSQL page. CelikPanel then leaves the file as he put it, also after
  installing this release again; with the earlier rules back, the page says
  that local sign-ins are unchecked again. The kept file is one of the last ten copies
  CelikPanel keeps beside the file: ten later changes of that file through
  CelikPanel remove it.
- **MariaDB's removed first-run accounts** are not put back by going back.

## Known limits

- **Problems now does not list the PostgreSQL sign-in states.** The states
  that wait for a person (programs seen on the socket, users without a
  password, a record's password, CelikPanel's account not opened, the
  owner's file, the owner's undo) stand on PostgreSQL's page and in the
  activity record.
- **On the Turkish Activity page** the details row of these activity lines
  is in English.
- **The programs seen over the socket are remembered across restarts only
  in CelikPanel's record of the change.** If that record is moved aside and
  the helper is restarted before the next automatic try, that try may make
  the change.
- **When more programs are seen after the first sight,** the page names
  them, but the activity record names only those seen first. The page shows
  three names and how many more; at most 32 are kept.
- **`md5`, chosen while older passwords exist, is not tightened** to
  `scram-sha-256` later.
- **The passwords CelikPanel keeps for database users** (a restore uses
  them over 127.0.0.1) are not compared before the change; a stored
  password PostgreSQL does not hold is refused afterwards with the restore's
  own words.
- **A record whose server is written as a socket folder** is not checked
  before the change.
- **A record password with characters outside ASCII** that PostgreSQL
  normalises before hashing is named as not matching.
- **Right after a replaced file,** until PostgreSQL has confirmed reading
  it, the page can say "not checked yet"; the hourly round finishes it.
- **While the panel and its helper are of different releases** (during an
  update), the page shows no local sign-in line.
- **A panel database error while opening CelikPanel's own account** for the
  change is shown as "could not open its own account" with Try again;
  opening the account on PostgreSQL's page, as the line says, resolves it.
- **The activity line of an account opened for the change** is missing if
  the panel stops between the opening and the line.
- **Each remote-access change of the rules** keeps one more copy beside the
  file, as before; CelikPanel keeps the last ten.
- **When the server cannot look up the release server's name,** the update
  page says that signed-update trust is unavailable and sends the reader to
  Security instead of naming the name lookup.
- **After a deploy again that fails,** the new program keeps answering the
  site's visitors with its own answer until a working version is deployed;
  the earlier program is not kept answering. The failure says so.
- **A failure message the panel does not recognise** is shown as the
  server's own words, labelled "The server said".
- **In Catalog management** each kind's line refers to the
  reduced-protection warning at the top of the page; if the block that
  shows that warning cannot be read, the line has nothing above it to
  refer to.
- **After Save is refused because the kind is not allowed on the server,**
  the refusal stands at the top of the program's card, while the line
  beside Save still counts the change as not saved.
- **For two or three seconds after a page is loaded again during a
  deploy,** the box of an earlier failure can stand together with the line
  of the running deploy.
- **The known limits of alpha.160 stay as they were**
  ([alpha.160 release notes](RELEASE-NOTES-v0.1.0-alpha.160.md)), except
  four that this release closes: an open Programs page keeping its notice
  until it is loaded again; the answer to Save naming the kind in English
  and showing "See my plan"; Catalog management's notice for Python apps
  speaking of programs; and the English line of a start failure in the
  Turkish interface.

## Checked in the lab

On 6 December 2026, an Arch Linux machine (August cloud image, fully
upgraded by the installer; PostgreSQL 18.7, MariaDB 13.1.2) on alpha.160's
content was updated to this fix on the owner's path at 09:24–09:26 UTC with
no one signed out and no site answer lost. About three minutes later
CelikPanel changed initdb's unchecked local rules by itself and kept the
earlier file beside them. PostgreSQL accepted the new rules without an
error, and sites and CelikPanel's own database screens, backups, restores
and remote access kept working. Held socket sessions, a wrong record
password, an owner's own edit, an owner's undo, a refused line, a renamed
administrator role and root/site scheduled jobs were each checked; a newly
created cluster and an Agent stopped mid-change were not.

- **The lab ran on a build before the last small round of corrections:**
  the one remedy sentence shared by three lines, the page reading the
  programs CelikPanel holds in memory, two records of one account and port
  told apart by host, and the line after the change kept beside
  CelikPanel's remote-access block were corrected after it, from what the
  lab met, and are proven by tests only.
- **Also not run in the lab:** `md5` database users, a record unreadable
  while CelikPanel's account is being opened, a record whose server is a
  socket folder, and a return to the previous release.
- **No Arch Linux machine is part of the release check** (Arch Linux is
  experimental).

**The short check of the final build on Debian and Ubuntu.** On 6 December
2026 the release build was installed on the owner's path over alpha.160 on
a Debian 13 and an Ubuntu 24.04 server (14:51–14:55 UTC), with nobody
signed out, no visitor answer lost (2,445 answers per site, all 200) and
nothing restarted; PostgreSQL's rules and MariaDB's accounts stayed exactly
as they were, and no offer had to be made again. A deploy again whose
program answered 503 ended in the progress window with the reason, who acts
and what visitors get, in one box in English and Turkish, and a second
press sent nothing; Start, Stop and Restart touched only that program. When
the administrator stopped and then resumed offering uploaded programs, the
customer's open tab showed the notice and reopened Deploy by itself within
about eleven seconds. Catalog management showed the reduced-protection
warning once and no code.

- **Not seen in this check:** the Store's line while it checks the server's
  components. The state was already known when the Store was opened, so no
  check ran; that part is proven by tests only.
- **Not run in this check:** Remove in the progress window and a Python
  app's deploy; a reseller's Store reading again was not measured.
- **Corrected after this check, in words only:** one line of the risk
  summary said "named below" of the warning that now stands at the top of
  the page.

## Evidence

No schema change: schema stays 82 (no migration, no new table, no new
setting). The helper keeps its records as files in its existing private
state directory (`pg-local-auth.json`, `mariadb-first-run.json`). New
optional fields on the helper's answers and the panel's request; an older
helper answers without them and nothing is shown. The risk summary's digest
does not change. The programs view gains fields computed when it is read
(whether the site points to the program; a failure's parts); nothing new is
stored. Release sequence 160 → 161. The page's first-load path: 358.12 KiB
of its 361 KiB ceiling, 111.17 of its 112 KiB ceiling compressed; that
ceiling is not raised. Two ceilings were raised for this release's words
(raw / compressed): the database settings words from 25 / 6.75 KiB to
27.75 / 7.25 KiB (the Turkish file stands at 27.41 / 7.08 KiB, the English
at 25.44 / 6.51), and the Turkish words of the Programs tab from 55 /
14.25 KiB to 55.75 / 14.375 KiB (the Turkish file stands at 55.75 / 14.32
KiB, the English at 51.70 / 13.25).

Tests by part:

- The rules and their change: `TestPGHBAIsInitdbTrustRecognisesWhatInitdbWritesFor16To18`,
  `TestPGHBAInitdbRewriteChangesOnlyTheMethods`,
  `TestPGHBAInitdbRewriteTheConvertedRules`,
  `TestPGHBALocalTrustJudgesTheRulesPostgreSQLReads`,
  `TestCloseArchPGLocalAuthChangesTheUnconfiguredFileOnce`,
  `TestArchPGLocalAuthWritesTheFileTheWayTheEditorDoes`,
  `TestArchPGLocalAuthAFailingReloadLeavesTheFile`.
- Other systems and the owner's files:
  `TestCloseArchPGLocalAuthLeavesOtherFamiliesAlone`,
  `TestCloseArchPGLocalAuthNeverWritesTheOwnersFile`,
  `TestCloseArchPGLocalAuthLeavesTheOwnersUndo`,
  `TestCloseArchPGLocalAuthLeavesAClusterWhoseAdministratorIsNotPostgres`,
  `TestPGLocalAuthRemedyIsAcceptedByTheEditor`.
- What stops the change: `TestCloseArchPGLocalAuthNeverConvertsBehindASeenProgram`,
  `TestCloseArchPGLocalAuthChangesNothingWhenSomeoneWouldBeRefused`,
  `TestCloseArchPGLocalAuthChecksEveryLocalRecordsPassword`,
  `TestPGVerifierMatchesPostgreSQLsStoredVerifiers`,
  `TestCloseArchPGLocalAuthWaitsForThePanelsOwnAccount`.
- The panel's side: `TestSideDoorsStepAsksForTheAccountsOnlyWhenTheChangeIsAboutToRun`,
  `TestPGLocalAccountsOpensTheAccountWhereNoneAndSendsEveryLocalRecord`,
  `TestPGLocalAuthChangeLeavesOneActivityLineAtTheTimeItWasMade`,
  `TestPGLocalAuthHourlyRoundTriesOnlyWhatIsDue`.
- MariaDB: `TestArchMariaDBInstallDBLeavesOutTheTestDatabaseAndTheAccountsWithoutAName`,
  `TestRemoveArchMariaDBFirstRunDefaultsRemovesExactlyThemOnce`,
  `TestRemoveArchMariaDBFirstRunDefaultsLeavesWhatTheOwnerChanged`,
  `TestRemoveArchMariaDBFirstRunDefaultsSaysARefusalAndRunsOnlyOnArch`.
- The screens, in English and Turkish: `web/tests/pg-local-auth-arch.test.mjs`.
- The Store, Catalog management and Programs:
  `TestPythonViewPassesTheReasonCode`,
  `TestRuntimeSaveWhileNotOfferedOnTheServerNamesOnlyTheAdministrator`,
  `TestStoreComponentRecordStatesDoNotSendAnyoneBack`,
  `TestDistributionPythonNamesItsReasonByCode`,
  `TestRuntimeHealthFailureSaysWhatTheSiteAnswers`,
  `TestRuntimeOperationPartsSeparateOurSentenceFromOthers`; mounted screen
  tests `web/tests/store-clarity-store-mounted.test.mjs`,
  `store-clarity-catalog-mounted.test.mjs`,
  `store-clarity-programs-mounted.test.mjs` and
  `programs-progress-mounted.test.mjs`.
