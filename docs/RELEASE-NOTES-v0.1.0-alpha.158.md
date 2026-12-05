# v0.1.0-alpha.158

[Türkçe](RELEASE-NOTES-v0.1.0-alpha.158.tr.md)

> **Published** on 2026-12-05 (UTC): release commit `6136ab5ec`, GitHub pre-release at 12:57:22Z, download portal at about 13:02Z (public check 27/27).

**A security release: a site's account and a PostgreSQL user can no longer
share a name; CelikPanel no longer copies a PostgreSQL database to another
cluster.** PostgreSQL, as Debian and Ubuntu set it up, lets a system
account sign in over the local socket as the database user of the same
name without a password. A site runs as a system account named after its
domain, so a customer could choose a domain whose account was another
customer's database user, or CelikPanel's own PostgreSQL account, and the
site's code could then use those databases. This release refuses such
names before anything is made and lists the pairs that already exist under
Problems now. The copy of a PostgreSQL database to another cluster of the
same server read and loaded the database with the rights of PostgreSQL's
administrator; CelikPanel no longer makes it, and a move made earlier can
still be finished or undone. Nothing else is added. The panel's database
layout does not change. **Only the owner updates installed panels, from the
panel's own update screen.**

## Updating from alpha.157

1. Update from the panel's own update screen, as before.
2. **The panel's database layout does not change** (it stays schema 81).
   An update that fails before the new panel has started returns to
   alpha.157 by itself. A completed update is not taken back; see "Going
   back to alpha.157" below.
3. **Nothing needs to be done before the update.** Nobody is signed out. No
   site, web server, PHP service or database is restarted or changed by the
   update (see "What to expect after updating").

## What this release gives

### A site's account and a PostgreSQL user never share a name

A site's system account is its domain with `.` and `-` written as `_`, cut
at 32 characters. A PostgreSQL user that CelikPanel makes is named after a
domain and a database, after a database and a name, or after a
subscription number and a name. So a domain such as `shop-com-main.user`
ran as the database user of the database `main` of another customer's
`shop.com`, and `celikpanel.admin` ran as `celikpanel_admin`, CelikPanel's
own PostgreSQL account, which can make and change database users.

- **A new site whose account is the name of a PostgreSQL user is refused.**
  This covers a domain added by the administrator, a reseller or a
  customer (a domain for DNS only too) and an import. A PostgreSQL user
  here means a user CelikPanel records on this server, or a role of any
  PostgreSQL cluster on this server, roles made by hand included. The
  panel checks the name, and its helper on the server checks it again
  before it makes anything.
  - A customer or reseller reads the same answer as for any other name
    that is taken, which names no other account: "{name} cannot be added
    here: this name, a name above it or a name under it is already in use
    on this server or reserved by it. Nothing was changed. …"
  - The administrator reads the reason and the one action: "A site of
    {name} would run as the system account {account}, and {where} has a
    PostgreSQL user of that name[, which belongs to the domain {owner}].
    PostgreSQL lets a system account sign in over the local socket as the
    database user of the same name without a password, so the site could
    use that user's databases. Nothing was changed. Choose another name
    for the site." No answer tells anyone to remove a database user.
- **When PostgreSQL is installed but its users cannot be read,** a new site
  is refused with that reason. A customer reads: "{name} cannot be added
  just now: CelikPanel could not check its name against this server's
  database users. Nothing was changed. Try again in a few minutes; if it
  keeps happening, ask the server's administrator." The administrator reads
  which PostgreSQL and why, and what to do: start that PostgreSQL
  (Components), or remove a cluster that is no longer used with Archive and
  remove under PostgreSQL clusters, then add the site again.
- **The name `celikpanel_admin` is kept for CelikPanel's own PostgreSQL
  account, PostgreSQL installed or not:** that account is made when
  PostgreSQL is installed, which can be after the site. A customer or
  reseller reads the ordinary answer above; the administrator reads: "A
  site of {name} would run as the system account celikpanel_admin, and
  that name is kept for CelikPanel's own PostgreSQL account: PostgreSQL
  would let the site sign in as that account over the local socket without
  a password. Nothing was changed. Choose another name for the site."
- **While a system account named `celikpanel_admin` exists,** CelikPanel
  neither makes its PostgreSQL account nor gives it a new password. Hosted
  databases and sites keep running; only the panel's management of that
  PostgreSQL waits. The administrator reads why on the PostgreSQL account
  card and on pressing "Open CelikPanel's account": with a site, "Take a
  backup of {domain}, remove it, and add it again under another name. Then
  press “Open CelikPanel’s account”."; without one, the server's owner
  removes that system account or gives it another name.
- **A new PostgreSQL user named like a system account is refused:** the user
  made with a database, an added user, an account-level user and the user
  of a copy made with the database tools' Copy, when the name is a site's
  account or any other account of the server. A customer reads: "The name {name} cannot be used for a database
  user on this server. Choose another name; nothing was changed." The
  administrator reads that it is a system account's name and why.
- **A name being made at this moment.** A site and a database user of the
  same name are never made at the same time: the one that comes second is
  answered "try again in a moment", never "taken".
- **Problems now lists the pairs that already exist,** for the
  administrator only, one line per site whose account is a PostgreSQL user
  that can sign in, except where every record of that name is the site's
  own subscription's:
  - **another customer's user** — "The site {domain} can sign in as another
    customer’s PostgreSQL user"; critical, it raises an alert (mailed when
    alert mail is on); the administrator decides which of the two leaves,
    and the line says how to move the site or the database user (Open
    Databases);
  - **CelikPanel's own PostgreSQL account** — "The site {domain} can sign
    in as CelikPanel’s own PostgreSQL account"; critical, it raises an
    alert; the site is what must leave (Open Domains);
  - **a user CelikPanel has no record of** on this server's own PostgreSQL
    — "The site {domain} can sign in as a PostgreSQL user CelikPanel has
    no record of"; a warning, never an alert or a mail by itself; the line
    says to find out where that user came from before removing anything
    (Open Domains).

  Each line goes away at the first hourly check after either side is gone.

### CelikPanel no longer copies a PostgreSQL database to another cluster

The PostgreSQL page offered to copy a database to another PostgreSQL
cluster of the same server and then to switch CelikPanel's record to the
copy. The copy read and loaded the database with the rights of
PostgreSQL's administrator. CelikPanel no longer makes that copy.

- **The PostgreSQL page no longer offers the copy.** Where it was offered
  (two running clusters, one of them holding databases), one line now says
  why and who acts: "CelikPanel does not copy a PostgreSQL database to
  another cluster: the copy would read and load the database with the
  rights of PostgreSQL’s administrator. The server’s administrator can move
  one on the server: make its user and the database on the other cluster
  and load a dump of it there signed in as that user, not as postgres.
  CelikPanel keeps managing the database on the cluster it is on; the one
  made by hand is managed on the server."
- **A request through the API is refused, and nothing is changed.** A
  signed-in person and an API token read the same words with "Nothing was
  changed." (`PG_COPY_CLOSED`). Nothing is read from or written to any
  database; the audit log keeps the refused request with the database and
  the two clusters' ports.
- **A move made earlier can still be finished or undone.** It keeps its
  card and its actions: Switch to the copy, Switch back, Remove the source
  after the switch, and Remove the copy, which is unchanged.
- **What is compared before a switch or before the source is removed.**
  CelikPanel compares the source's write statistics (the rows inserted,
  updated and deleted in its tables, and when its statistics were last
  reset) and its list of tables with what was kept when the copy was made,
  instead of counting every table's rows, so no table's rows are read. A
  source written after the copy, a table gone or added, and
  statistics reset since the copy are refused as before. A copy whose
  record counted no writes at all on the source proves nothing (PostgreSQL
  discards its statistics after an unclean stop) and is refused before
  anything is read.
  - A refused switch says to remove the copy (switch back first if
    CelikPanel's record points at it); the server's administrator can then
    move the database on the server as the line above says.
  - A refused removal of the source says: "The copy may already be in use
    (CelikPanel’s record uses it after a switch) and hold what was written
    since, so neither is removed. The server’s administrator compares the
    source with the copy on the server and carries over what only the
    source has; when nothing on the source is needed any more, the database
    is removed there — its cluster keeps running until Remove the source
    has recorded it — and Remove the source then records it." CelikPanel
    records a source as removed only after its helper has checked on the
    server that the source is gone and the copy is there.
- **Removing PostgreSQL, or one of its clusters, while it holds databases**
  is refused as before; the refusal no longer points to the copy and names
  what the screens offer: "First save each with Export on its card in its
  domain’s Databases section, then delete it there." For a cluster, the
  server's administrator can instead move a database on the server as the
  line above says.

## Before updating: what the server's owner should know

- **Nothing needs to be done before the update.**
- **From which releases.** A server on alpha.157 updates as before. A
  server on an earlier release updates directly too; what such an update
  does with sign-ins is described in "Before updating" of the
  [alpha.154 release notes](RELEASE-NOTES-v0.1.0-alpha.154.md).
- **A pair that exists before the update is not renamed, removed or
  closed.** The site keeps running, the database user keeps working, and
  Problems now shows the pair with who acts and how. The server's
  administrator acts: for another customer's user, decide which of the two
  leaves, normally the one made later; to move the site, take a backup of
  it, remove it and add it again under another name; to move the database
  user, add another user to that database, switch the application to it,
  then remove the old user. A user an application still signs in with is
  never removed first.
- **PostgreSQL users you made by hand.** Every role of every cluster on the
  server, made by hand or not, is compared with a new site's account, and
  a new site of that name is refused. A site that already runs as such a
  role is only listed (the warning line above); a role made on purpose may
  stay. A role that cannot sign in is not listed; it still refuses a new
  site of its name.
- **A move of a PostgreSQL database to another cluster made before the
  update** stays listed with its actions; nothing needs to be done first.
  Before removing its source, make sure nothing writes to the source any
  more (see "What this release does not protect against").

## What to expect after updating

- **Nobody is signed out, and nothing of a customer's is restarted,
  reloaded or changed.** The update restarts the panel and its helper on
  the server, as every update does. This release writes no file of the
  web server, PHP, the sites' protection or PostgreSQL, and changes no
  account and no database user.
- **What a visitor of a hosted site notices: nothing.**
- **What is read, and as whom.** At the panel's start and then every hour
  (five minutes after a read that could not be made) the panel reads its
  own records of the sites and the database users, and its helper reads
  the users' names of each PostgreSQL cluster: a running cluster is asked
  with one fixed statement that only reads, as the cluster's own account;
  a cluster that does not run is read from its role file
  (`global/1260` in its data folder), without starting it. Nothing is
  written.
- **When the first line can appear.** Until the first read after the
  start has ended, Problems now names "PostgreSQL users and site accounts
  (being read)" among what is not checked right now; a pair is listed from
  then on. A critical line becomes an alert after the alert delay set
  under Monitoring.
- **A server without PostgreSQL** meets only the kept name: a site whose
  account would be `celikpanel_admin` is refused. Nothing is listed, and
  no other name is refused for this reason.
- **Adding a site can take a little longer** on a server with PostgreSQL:
  the users' names are read first. A cluster that does not answer is given
  at most a bounded time, and the site is then refused with "try again".
- **The PostgreSQL page no longer offers the copy to another cluster,** and
  a move made earlier is still listed: you can switch to the copy, switch
  back, and remove the source or the copy as before. Before a switch or a
  removal of the source, CelikPanel reads the source's write statistics and
  its list of tables; it no longer counts the rows of its tables.

## What this release does not protect against

- **Only accounts in `/etc/passwd` are compared** with a new database
  user's name. PostgreSQL's peer sign-in asks the system's whole account
  lookup: accounts from a directory service (LDAP, sssd) or systemd's own
  dynamic users are not compared.
- **A user made in a cluster that then stopped without a clean shutdown**
  may not be in the cluster's role file yet; it is missed until the cluster
  runs again.
- **PostgreSQL's own access files are not read or changed:** user name
  maps in `pg_ident.conf` are not followed, and `pg_hba.conf` stays as the
  server's owner keeps it. No existing account or database user is renamed
  or removed.
- **A customer can tell that a guessed name is in use** (it is refused
  where another is accepted, as account names already were) and that a
  name is being made at this moment ("try again in a moment"); no answer
  says whose.
- **Before a switch or the removal of a move's source, a change the write
  statistics do not count is not seen:** a table emptied with `TRUNCATE`,
  an unclean stop of PostgreSQL between writes, large objects, a table
  rewritten in place, changes of structure only, and sequence values. Make
  sure nothing writes to the source before you remove it.
- **The points of the alpha.157 notes under "What this release does not
  protect against" stay as they were:** PHP sites that exist before
  alpha.157 keep their PHP in the version's shared service; what a new PHP
  site's PHP can still reach on this server and outside it; a group added
  to a site's account by hand; a site's programs mislabelling their own
  installer step; Node.js and Python applications reading the services'
  settings through the system bus; the mail points (outside providers,
  servers that accept mail from this server's address without a login,
  ports a container publishes, a public address not on the server's
  interfaces, redirects); and the points of the earlier notes it lists
  ([alpha.157 release notes](RELEASE-NOTES-v0.1.0-alpha.157.md)).

## Going back to alpha.157

- **An update that fails returns to alpha.157 by itself.** Nothing of this
  release stays behind then.
- **A completed update is not taken back.** The panel offers no way back,
  and the release's `rollback.sh` refuses a completed update.
- **Do not bring alpha.157 back by hand.** If it were brought back:
  - the refusals and the Problems now line stop; a site whose account is
    `celikpanel_admin` is accepted again, and CelikPanel's PostgreSQL
    account is made again while such a system account exists;
  - an alert of this kind that is open is marked resolved ten minutes
    later, one that is still waiting is deleted at the first minute, and
    alpha.157 shows neither in Monitoring nor counts them as unseen; the
    resolved rows stay in the alerts table until its 30-day clean-up;
  - a mail of such an alert not sent yet goes with the general words "A
    monitored problem lasts. Open Monitoring for details."
  - the PostgreSQL page and the API offer the copy to another cluster
    again, and it reads and loads the database with the rights of
    PostgreSQL's administrator again; the checks before a switch and before
    a move's source is removed count every table's rows again;
  - nothing else changes.
- **If CelikPanel is removed,** PostgreSQL, its users and the sites stay as
  they are.

## Known limits

- **An existing pair stays until the administrator moves one side.** While
  a site's account is `celikpanel_admin`, CelikPanel's PostgreSQL account
  is not made and its password cannot be changed from the panel.
- **Moving a database to another PostgreSQL cluster is done on the server,
  by its administrator,** the way the PostgreSQL page names: make the
  database's user and the database on the other cluster, and load a dump of
  it there signed in as that user, not as postgres. CelikPanel keeps
  managing the database on the cluster it is on; the one made by hand is
  managed on the server.
- **While a running PostgreSQL cluster holds no database besides the
  system's own,** the PostgreSQL page reads "CelikPanel could not read the
  PostgreSQL clusters, so none are shown. Nothing was changed. Try again."
  and lists no cluster; the list is back once that cluster holds a
  database. This is older than this release; the lab met it on a second
  cluster made by hand.
- **A cluster that does not run and whose role table was rewritten**
  (`VACUUM FULL pg_authid`) reads as unread: a new site is refused with
  "try again" until that cluster runs. The same holds for a cluster of a
  PostgreSQL version before 12 that does not run.
- **A local PostgreSQL that hangs while an account-level user is made**
  holds that name: a new site of that account name reads "try again in a
  moment" for as long as it hangs.
- **A local PostgreSQL registered by hand under the server's own address or
  name** is treated as a remote one by the panel's check of account-level
  users. The helper still refuses a new site named like a user there, and
  Problems now lists such an existing pair as a user CelikPanel has no
  record of.
- **When the panel stops waiting for its helper** while a site is still
  being made, the panel no longer holds that name; the helper's own check
  still holds on its side.
- **The Problems now lines** come from the last hourly read.
- **The known limits of alpha.157 stay as they were** where this release
  does not touch them: PHP sites that exist before alpha.157 are not moved
  into a service of their own; the site's card does not list the site's
  PHP service; an interrupted version change; ten starts in ten minutes; a
  link in another PHP version's own folder; a site's own PHP service left
  stopped when the emergency ends; a version change or Apply whose start
  the server refuses; an installer step's process limit; deleting a domain
  while a WordPress tool works on it; port 25 and PHP's `mail()` from a new
  PHP site; a MariaDB dump with a `LOAD DATA LOCAL INFILE` line; an
  unfinished move of a site's PHP by a newer release; ending the emergency
  after a service was enabled by hand; a service stopped by hand but left
  enabled; "Take CelikPanel's" for a new PHP site's own files; an
  application's setup cut short by a restart of the panel's helper; a panel
  database restored from a backup older than sites still on the server;
  and the database tools and tool windows as described there
  ([alpha.157 release notes](RELEASE-NOTES-v0.1.0-alpha.157.md)).

## Checked in the lab

Lab check finished: one run on the pair of test servers, a Debian 13
server with PostgreSQL 17 and an Ubuntu 24.04 server with PostgreSQL 16
(installed there through the panel before the update), on 5 December
2026, between about 07:45 and 10:50 UTC. Both servers were updated from
alpha.157 to a build of this release through the panel's own update page,
with an administrator, a reseller and a customer signed in on each. The
figures below are as measured.

- **The update** brought the panel back 79 and 84 seconds after the
  press, and each page said by itself that it had finished, with no
  sign-in form. Nobody was signed out. nginx, PHP-FPM, MariaDB, PostgreSQL
  and the sites' own services kept their main processes (nginx made one
  graceful reload). A reader outside asked a hosted site of each server
  about once a second and got every answer across the update. Afterwards
  a customer made a new site with a PostgreSQL database on each server,
  and both worked.
- **The names.** Before the update, on alpha.157, a site whose account had
  the name of another customer's database user, and a site whose account
  was `celikpanel_admin`, signed in to PostgreSQL under those names
  without a password, on both servers. After the update such a name was
  refused for a new site on both: the customer read the ordinary answer
  for a name that is taken, the administrator the reason and the one
  action, in English and in Turkish, and no account, home folder or
  service was left behind. A new database user named like a system
  account was refused, and the cluster's users were unchanged. On the
  Debian server a file login of a site could not sign in to PostgreSQL
  under its own name.
- **Problems now.** The pairs made before the update were read one second
  after the panel's start and then every hour: two critical lines and one
  warning line on each server, shown to the administrator only (a reseller
  and a customer were refused the list and saw no line). An alert opened
  ten minutes after a critical line was first seen; the warning raised
  none. After one side of a pair was removed, its line was gone at the
  next hourly read and its alert was resolved ten minutes later.
- **A cluster that does not run.** With a cluster stopped cleanly, the
  refusal still named the user and the stopped cluster, on PostgreSQL 16
  and 17. Where the cluster's role file could not be read, the site was
  refused with "try again". A user made by hand in a cluster that was
  killed right afterwards was missed while the cluster was down, and
  listed at the next hourly read once it ran again (see "What this release
  does not protect against"). While a second cluster hung, the refusal
  came after about 11 seconds.
- **The kept name.** On a server without PostgreSQL a site whose account
  would be `celikpanel_admin` was refused. Where such a site existed
  before the update and PostgreSQL was installed through the panel
  afterwards, no PostgreSQL account of that name was made, and the account
  card and the press "Open CelikPanel's account" said why and named the
  site.
- **The copy to another cluster.** With a second cluster made by hand on
  each server, the PostgreSQL page offered no copy and showed the one line
  in its place (read in English on one server and in Turkish on the
  other). A signed-in request was refused with `PG_COPY_CLOSED` and kept in
  the audit log; with PostgreSQL logging every statement, none ran against
  the source database, and nothing was made on the other cluster. What the
  line tells the server's administrator to do was done once as written and
  worked. With one cluster the page shows no such line. For a customer,
  the database tools' Export, Copy and import and the restore of a
  database backup worked on both servers.
- **Going back.** A defective build of this release returned to alpha.157
  by itself: the panel ran on alpha.157 again 98 seconds after the press,
  and the update page said the version had been tried and rolled back.
  Where alpha.157 was brought back by hand, the line and the refusals
  stopped, the open alerts were marked resolved ten minutes later, stayed
  in the alerts table and were not shown in Monitoring; updating again
  brought the lines back.
- **Not checked in the lab:** switching to the copy and removing the
  source or the copy of a move made earlier (the test servers could not be
  given a move to finish; the tests under "Evidence" cover it); the
  refusal of a copy asked with an API token (the test servers had API
  tokens switched off); a local PostgreSQL that hangs while an
  account-level user is made; and a site whose creation the panel stopped
  waiting for.

## Evidence

No schema change: no file under `internal/db/migrations/` changes; the
layout stays 81. No new settings row; the result of the hourly read is
kept in the panel's memory. The existing alerts table gets rows of the new
kind `postgresql_role_account` when a critical line lasts past the alert
delay. The page's first-load path: 357.82 KiB of its 361 KiB ceiling,
111.05 of its 112 KiB ceiling compressed. New screen parts, each with its
own budget, none raised: the refusals (3.36 KiB in English, 3.58 KiB in
Turkish, of 4.5 KiB), the Problems now lines (2.85 and 3.20 KiB of 4.5
KiB) and the PostgreSQL account card's words (1.19 and 1.29 KiB of 2 KiB).
The closed copy adds no table, column or setting either; it adds two
refusal codes (`PG_COPY_CLOSED` from the panel, `COPY_CLOSED` from its
helper on the server); its words are in the PostgreSQL clusters screen's
part, whose ceiling was not raised.

Tests by part:

- The pairs, built from the product's own names: `cmd/panel/pg_peer_collision_test.go`.
- The refusals and their words for a customer and the administrator,
  unread users, no PostgreSQL, the helper's own refusal and the database
  user refusal; a customer reads nothing that is not theirs:
  `cmd/panel/pg_peer_names_test.go`
  (`TestPGPeerNamesCustomerReadsNothingThatIsNotTheirs`).
- The kept name: `TestPGPeerKeptNameIsNeverASitesAccountWithoutPostgreSQL`,
  `TestPGPeerKeptNameAgentRefusalIsTheNameRulesAnswer`,
  `TestPGPeerKeptNameProvisioningRefusalReachesTheAdministrator`,
  `TestCreateSiteRefusesTheKeptPostgreSQLAccountNameWithoutPostgreSQL`,
  `TestProvisioningRefusesWhileASystemAccountHasTheAccountsName`.
- A name being made: `cmd/panel/pg_peer_register_test.go`
  (`TestPGNamesSiteBeingMadeHoldsOffAUserOfItsAccountName`,
  `TestPGNamesHoldIsTakenAfterTheAccessCheck`).
- Problems now: `TestPGPeerAuditListsAPlantedCollisionAndNothingElse`,
  `TestPGPeerAuditAsksInPartsAndLeavesOutNamesItCannotAsk`
  (`cmd/panel/pg_peer_audit_test.go`).
- The helper's read of the users: `TestPGRoleNamesReadEveryClusterAndSayWhatCouldNotBeRead`,
  `TestPGRoleFileOverTheBoundIsUnreadNotAPrefix`,
  `TestPGRoleNamesWithoutPostgreSQLAndWhenItsClustersCannotBeListed`,
  `TestPGRoleNamesOnAHostWithOnePostgreSQL`,
  `TestPGRoleNamesRunsOnlyItsOneConstantStatement`,
  `TestCreateSiteRefusesAnAccountThatIsAPostgreSQLRole`,
  `TestNewPostgreSQLUserNamedLikeASystemAccountIsRefused`.
- The copy refused before anything is asked or read:
  `TestPGCopyIsRefusedAsClosedBeforeAMutationAndBeforeTheAgent`,
  `TestPGCopyClosedWordsMatchTheAgentAndTheOldCopyIsNotCalled`,
  `TestPGCopyRPCIsClosedBeforeAnythingIsAsked`,
  `TestPGCopyFunctionIsCalledFromNoProductionCode`,
  `TestPGLoadingClientsAppearOnlyInTheClosedCopy`,
  `TestServiceMutationPrivilegedCallsitesCarryTypedClaims`.
- A move made earlier, compared without counting rows:
  `TestPGSourceCheckAndDropOfTheSourceReadOnlyTheCatalogue`,
  `TestPGTableListKeepsTheCountsFilter`,
  `TestPGStoredWriteMarkOfZerosProvesNothing`,
  `TestPGEmptyExpectationNeverDropsAnExistingSource`,
  `TestPGDropSourceWayOnHoldsWithoutARecord`,
  `TestPGSourceRemovedOnTheServerIsRecordedByRemoveTheSource`,
  `TestPGMoveMadeEarlierIsSwitchedAsItsOwnStepAndDroppedExplicitlyWhileTheCopyIsClosed`,
  `TestPGRemovingTheSourceWithoutAWriteRecordNamesItsOwnWayOnAndRecordsARemovalMadeOnTheServer`.
- The words in both languages: `web/tests/pg-peer-names.test.mjs`,
  `web/tests/pg-clusters-alpha108.test.mjs`,
  `web/tests/side-doors-problems.test.mjs`,
  `web/tests/pg-leftovers-alpha130.test.mjs`,
  `web/tests/dialog-shape-contract.test.mjs`.
