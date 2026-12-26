# CelikPanel Roadmap

*Last updated: November 25, 2026 · [Türkçe](ROADMAP.tr.md)*

---

## The Constitution — Every Decision's Filter

Every feature, commit and design decision must satisfy these requirements.
They are obligations, not a claim that the present implementation meets them.
The [resilience contract and source audit](docs/RESILIENCE-CONTRACT.md) records
open P0 work, implementation order and the evidence required to close it (D-025).

### 1. Security and owner authority
- Authenticate management access and authorize each action for its exact resources. Use least privilege, local authenticated IPC, parameterized SQL and `crypto/rand` for secrets.
- The unprivileged Panel and privileged Agent remain separate. Normal privileged automation uses the authorized Agent API; supported owner recovery has a separate narrow contract. Neither an AI planner nor a recovery UI gains unrestricted root execution.
- The server owner retains native service administration. Detect owner changes and reconcile explicitly; never silently overwrite them to match cached intent (D-022).
- When evidence is uncertain, block the affected unsafe mutation. Preserve authenticated diagnostics and supported recovery without granting unverified privileges.

### 2. Continuity and recoverability
- Panel outage, license loss or removal must not stop hosted workloads or their native renewal, scheduling and boot mechanisms. Remaining dependencies must be eliminated and tested before claiming independence.
- Every mutation defines affected resources, read-only preflight, durable checkpoints, bounded retry/recovery and terminal proof. Permission or ownership normalization is also a mutation.
- Recovery must remain usable when the candidate release, ordinary Agent, application migration or license verifier fails. Mixed or unverified application state may block normal management; it must not erase the independent recovery path.
- Preserve the last verified usable state and recovery material until the candidate and its recovery compatibility are verified. Cleanup follows that proof.
- Automatic repair is a deterministic, idempotent continuation or compensation of the accepted operation. It does not invent missing evidence, undo later owner changes, bypass validation or launch a second unknown mutation.

### 3. Truthful state and shared contracts
- Separate owner intent, authority, published configuration, observation, execution, verification and recovery. Unknown is not absent, failed, expired or completed.
- Each durable artifact has one versioned producer/reader/restore contract with explicit supported transitions. Compare evidence according to its role; do not use whole-record equality where legitimate publication advances only part of a record.
- A completed installation step is historical execution evidence, not proof of present health. Report the current reason, responsible actor, next action and how the same operation resumes (D-024).
- The browser observes authoritative operation state. Refresh, reconnect and timeout never authorize duplicate work or imply completion.

### 4. Simplicity
- Give each routine task one clear user path. Share the underlying operation contract across the browser and supported owner recovery; a single screen is not a single point of recovery failure.
- Add features only for a concrete user need. Use safe defaults within the accepted scope and reveal advanced choices when needed.
- Keep unused service-specific navigation quiet. Keep installation discovery, actual conflicts and recovery actions visible when they help the user complete the task.
- Normal operation should be possible through the panel. Native owner administration and recovery remain supported; a manual rescue is evidence of an automation gap, not a reason to prohibit rescue.

### 5. Speed with evidence
- Targets remain API response under 100 ms, responsive interaction and a 60-second minimal installation. Record the measured platform and scope before claiming any target achieved.
- Keep the runtime small. The existing Panel/Agent privilege split, native workload services and an independent recovery mechanism take precedence over a one-binary slogan.
- Speed does not justify skipping validation, recoverable checkpoints or fault testing.

### 6. Flexibility and independence
- Use typed APIs, modular services and standard protocols; optional automation is separate from service operation.
- Backups and exports use standard formats. Management software does not own or hold the owner's data hostage.
- Standard DNS replication does not require a remote panel or its license. Separately authorized remote record management is optional.
- Installed-panel updates are initiated only by the owner in CelikPanel's update UI. Publication, diagnosis and supported rollback do not authorize assistant-side installation.

### The honesty and release rule

Tests, security review and documentation remain necessary. Lifecycle support
also requires complete fault-transition evidence in disposable native environments:
real previous-release state, failed update, actual automatic restoration, recovery
interruption/reboot, preserved owner changes, management recovery and workload
probes. Component tests, mocked service managers and a successful installation
alone do not prove that contract.

Every lifecycle change names its affected invariant, schema/version transition,
recovery behavior and acceptance evidence. Unmeasured or inconclusive results stay
open. A narrowly scoped incident correction may ship with its limits explicit;
it does not close foundational P0 work or justify unrelated feature expansion.
The exit matrix in D-025 must be implemented and passed before claiming resilient
operation. No system is promised to recover autonomously from every possible fault.


---

## The Road Ahead — 7 November 2026

This section puts what comes next in one place. The older "Where We Are" and
release sections below are the historical record; for order and priority
this section is the one that counts. Release numbers are targets: no release
ships before its lab round passes, unfinished work does not hold a release
back, it moves to the next one and is written down here.

### Where we are

- **Latest release:** v0.1.0-beta.11 (row 104), published on 26 December 2026:
  an ordinary update on the published beta.10 (release PR #568 from
  `release/beta11`), a release of corrections with some improvements.
  WireGuard can be installed on Ubuntu 26.04 and its users changed, and a VPN
  change that fails before it touches the running VPN no longer holds the
  server; wrong sign-in tries are counted per user name from everywhere, ten
  within 15 minutes, then a wait of 15 minutes, while a browser that signed
  in before keeps a count of its own; the list of domains shows subdomains
  under their domain; "Service plans" are "Customer plans"; the licence text
  says that licences are free of charge. The panel's database layout does
  not change (schema 91); a completed update is not taken back. It is
  installed on a newly installed server, or by the owner from the update
  screen of a server that runs beta.10. Checked on Ubuntu 26.04; Debian 13
  was not tried in the check. What was checked is in the notes
  ([release notes](docs/RELEASE-NOTES-v0.1.0-beta.11.md)). The known limits of
  the earlier betas remain, except where beta.11's notes say otherwise
  ([beta.1's notes](docs/RELEASE-NOTES-v0.1.0-beta.1.md),
  [beta.3's notes](docs/RELEASE-NOTES-v0.1.0-beta.3.md),
  [beta.4's notes](docs/RELEASE-NOTES-v0.1.0-beta.4.md),
  [beta.5's notes](docs/RELEASE-NOTES-v0.1.0-beta.5.md),
  [beta.6's notes](docs/RELEASE-NOTES-v0.1.0-beta.6.md),
  [beta.7's notes](docs/RELEASE-NOTES-v0.1.0-beta.7.md),
  [beta.8's notes](docs/RELEASE-NOTES-v0.1.0-beta.8.md),
  [beta.9's notes](docs/RELEASE-NOTES-v0.1.0-beta.9.md),
  [beta.10's notes](docs/RELEASE-NOTES-v0.1.0-beta.10.md)).
- **The owner's decisions of 23 November 2026 about the product:** the
  public site and the release notes state what the product is and does,
  never open internal questions or process, and product limits in plain
  words; the licence terms as amended in D-047 (`docs/DECISIONS.md`).
- **The owner on the website, 23 November 2026:** he approved the datasheet
  design and said "yayınla" (publish); he asked for a bug-report section in
  which a fixed problem is shown as fixed, and for a changelog by version.
  The site shows both as static pages from the repository. The reporting
  form (reports sent from the site and from panels) and the member and
  subscription service are their own lanes (PR #361; Stripe first); the site
  says only what exists today.
- **The owner's direction of 23 November 2026:** "the product must have no
  known security hole" and "the first beta as soon as possible". The
  customer-separation slices are therefore REQUIRED before the first beta
  and no longer wait for his approval: R1 (PR #348), R2a (PR #349) and R2b
  (PR #353) are built and reviewed on their branches and go out one by one,
  each as its own release after its independent reviews and its own lab
  run, each explained to the owner in plain words (he installs every update
  himself); R3 is built for PHP sites created after the update and
  published in alpha.157; R4's first part (what websites may reach on their
  own server, PR #401) is built and published in alpha.162, its other
  part (account names of other sites not visible to a site's own code) is
  published in beta.1 (PR #466 and PR #482, carried by the release PR #475;
  what remains is in its notes' known limits). R1 is published in
  alpha.147; R2a is published in alpha.148; alpha.149, a fix round, is published; R2b (PR #353),
  joined in the release PR #376 with the automatic move of D-048, is
  published in alpha.150. One list of known security
  gaps before the first beta is kept below ("The plan after alpha.145").
- **The owner's servers:** Frankfurt and Boston ran alpha.144 at the last
  read-only check (22 November 2026). Only the owner updates them, from the
  panel's own update screen.
- **Lab coverage:** alpha.142 had one lab run on a pair of lab servers (a
  Debian 13 and an Ubuntu 24.04 server, 21 November 2026): no hard failure;
  its four findings are corrected in alpha.143. alpha.143 had
  two lab runs on the same pair (21–22 November 2026): no hard failure in
  either; the first run's five defects are corrected in the final code, and
  its six findings are corrected in alpha.144. alpha.144 had
  one lab run on the same pair (22 November 2026), the first with a webmail
  address: no hard failure; its three findings are corrected in alpha.145.
  alpha.145 had one lab run on the same pair (23 November 2026): no hard
  failure; the limit it met is kept as a known limit. alpha.146 (the
  website) had one lab run on the same pair (23 November 2026): no hard
  failure. alpha.147 had one lab run on the same pair (24 November 2026):
  no hard failure; what it met is kept as known limits. alpha.148 had one
  lab run on the same pair (25 November 2026): the limits, the move and the
  sign-in cookie fixes worked; what it met is kept as known limits.
  alpha.149 had one lab run on the same pair (26 November 2026): the
  updates, the return of a failed update, the database refusals and limits
  and the move worked; what it met is kept as known limits.
  alpha.150 had one lab run on the same pair (28 November 2026): the
  updates, every site's move into its limits by itself, the scheduled tasks
  across updates and stops, and the return of a failed update worked; what
  it met is kept as known limits.
  alpha.151 had one lab run on the same pair (29 November 2026): no restart
  under the corrected timer left a start out, and the owner's way out of a
  server already half-started worked on Debian 13; what it met is kept as
  known limits.
  alpha.152 had one lab run on the same pair (30 November 2026): both
  updates ended by themselves and signed nobody out, and a planted cookie
  was refused on both with nothing written; what it met is kept as known
  limits.
  alpha.153 had two lab runs on the same pair (30 November and 1 December
  2026): the first stopped on two defects, corrected in the release; in
  the second both updates ended by themselves and signed nobody out, the
  database tools worked through port 1924, and no mail submission was
  lost on ports 465 and 587; what it met is kept as known limits.
  alpha.154 had one lab run on the same pair (1 December 2026): both updates
  ended by themselves and signed nobody out, the panel's cookie alone was
  refused everywhere it was tried, a sign-in key removed on the way ended in
  its reason without a loop, and MariaDB databases were created from the
  panel on a server with MariaDB's host name lookup off; what it met is kept
  as known limits.
  alpha.155 had one lab run on the same pair (2 December 2026): both updates
  ended by themselves and signed nobody out, an untouched database tool
  window ended with the idle setting while people who clicked, typed or
  scrolled stayed signed in, the tools' pages stayed whole (also with
  Turkish capital letters in a table's name), and each closed window named
  its cause; what it met is kept as known limits.
  alpha.141's findings are in
  the carried-over list; a PostgreSQL server with SQL_ASCII
  templates is still not checked (no lab server has one). What no run
  checked is listed in the release notes.

### Working rules (unchanged)

- Only the owner updates an installed panel, from the panel's own update
  screen.
- Security and stability always come first; only the distributions' official
  packages are used.
- Every new feature is tried end to end in the lab, along the install and
  update path the owner types; what was not tried is stated in the release
  notes.
- Every operation shows its steps, the problem and its fix together, no
  browser dialogs, lists refresh by themselves, screens stay simple.
- The server owner can run their services without the panel.

### Next releases

**alpha.133 — Databases list by visibility, server matters moved, fields sized to their content (Published 13 November 2026)**
See row 56.

**alpha.134 — What a certificate protects, programs in site backups, exact database rights (Published 14 November 2026)**
A small release of three jobs (owner, 13 November 2026). See row 57.
1. A site's certificate says what it protects: every name of the site and its mail, protected
   until when, or why not. A new certificate covers `mail.<domain>` when that name points to
   this server; an existing one without it shows the gap and a one-press fix.
2. A site backup holds the site's program, Python app and service-app data.
3. MariaDB rights given for exactly one database name, the existing ones converted; every right
   naming a deleted database removed from every account and role.

**alpha.135 — A domain deletion and what it leaves, mailbox rows (Published 15 November 2026)**
A small release of two jobs (owner: small releases). See row 58.
1. Deleting a domain asks what happens to its databases and cleans up what it leaves; its mail
   and backups, and a deleted mailbox's mail, are held for 30 days in one list on Maintenance.
2. A webmail link for each mailbox; sending limits as one line on the mailbox's row; a mailbox
   made over an earlier mailbox's mail holds that mail first.

**alpha.136 — The host lock check (Published 15 November 2026)**
A resilience fix that ships alone (owner, 15 November 2026). See row 59.
1. The host-lock idle probe could answer "idle" while a change held the lock on a busy server: it
   read `/proc/locks` in pieces and could miss a holder while other locks came and went (seen as
   CI's `TestHoldersNameAnotherProcess` failing now and then; the defect is in every release since
   alpha.113). It now confirms with an exact per-process read before it answers idle; a regression test
   runs it under lock churn.

**alpha.137 — An update waits for a short package run (Published 19 November 2026)**
A small release of two jobs (alpha.136 lab). See row 60.
1. On Ubuntu the first update press could stop as "the package manager was busy" while nothing
   changed packages: the update's own reloads of service definitions can start the system's
   daily package check, and the update's bounded wait ran after a check that never waits. The
   wait now comes first and names what it waits for; the daily package check is recognised from
   its first step; an update still never proceeds while packages are really being changed.
2. A process that ends while the package-manager scan reads it is treated as gone instead of
   making the check refuse (about one check in a thousand).
3. From the alpha.137 lab: a package installation that started seven seconds after the press made
   the recovery tool's own check stop the update as "preparation is unconfirmed"; nothing had
   changed, but the page stayed locked with no update button. The update now waits before it
   prepares anything, a host the recovery tool still finds busy before any change is the usual
   unchanged "package manager busy" stop, and a page already showing that stop can be closed and
   the update started again (a page locked on an earlier version is opened from another browser).

**alpha.138 — Programs in their own section, a program is never taken over, each mailbox's settings (Published 19 November 2026)**
A small release of two jobs (owner, 19 November 2026). See row 61.
1. A domain's programs and AI apps have their own section, Programs, right after Site; older links
   open it there. It is shown where something in it can be done, and whatever a domain holds (a
   program or an app record) is shown there where it can be removed, whatever the plan or the
   site type say.
2. A program and an AI app no longer take a domain from each other: the server refuses an AI app's
   install or update on a domain a program uses, and a program's deploy on a domain an AI app
   uses; the page does not offer them.
3. Each mailbox shows its connection settings (More → Connection settings…), with Copy all and
   never the password; mail programs are told the mail name this server really serves, also for
   subdomains and domains without a website.
4. The four styles are Celik, Sky, Forest and Amber (owner, 20 November 2026: no style carries
   another company's product name); a style chosen before is kept.

**alpha.139 — The main DNS server answers truthfully, "Add…" for webmail's record (Published 20 November 2026)**
A small release of two jobs (the alpha.135 lab). See row 62.
1. A backup DNS server's request to its main DNS server for a host record gets a true answer in
   time: a customer's zone elsewhere under the main domain no longer refuses it, a refusal says
   whether a record clashes or the zone itself needs a review, the main server waits for its DNS
   locks only briefly and then says "busy, nothing added", and every answer that adds nothing
   leaves a journal line and an audit row there.
2. On a pair's backup DNS server, "Add…" beside "Copy" on webmail's address check asks the main
   DNS server to add webmail's record, with its steps, a true end for every answer, one safe
   automatic re-ask after "no answer in time", and "Ask again" after busy or not known.
3. The setup review's zone-wide rule (unchanged) is said as its own cause, at the review and at
   the peer join, not as a record clash or the joining server's names; the panel port card names
   no other company's product.

**alpha.140 — A database is deleted once, a waiting deletion says so, AI apps say what is missing (Published 20 November 2026)**
A small fix release of four carried items. See row 63.
1. A database deletion drops the database it was asked for, once: before the first drop it keeps the
   database's identity on the engine, and a later press after a lost answer, a stop or a step that
   did not finish never drops a database of the same name made meanwhile; where the identity is not
   known it deletes nothing it cannot tell apart and says who acts. The same for a domain deletion
   that deletes the domain's databases.
2. Right after a domain deletion that waits for the backup DNS server, the status says that it
   waits and finishes by itself, and the list empties by itself.
3. In the busy end of "Add…" for webmail's record the first step shows that the main DNS server
   answered.
4. An AI or automation app's "cannot be installed yet" line says what the app needs, what this
   server has and the next step, in the reader's language; the administrator's action opens
   Components → Node.js or Components → Python; the generic install request for Node.js is refused
   before anything is queued; an app the server's operating system cannot run is not shown to
   customers and resellers and cannot be offered.

**alpha.141 — A restore runs with the database owner's rights, PostgreSQL databases are UTF-8 and closed to other accounts, Open WebUI withdrawn (Published 20 November 2026)**
A security release (owner, 20 November 2026). See row 64.
1. SQL from a backup, a copy or an import runs with the database owner's rights through a client
   that cannot reach a shell; the administrator's PostgreSQL sessions inside a customer's database
   no longer run that customer's functions.
2. PostgreSQL databases the panel creates are UTF-8 and closed to other accounts; the database card
   says each database's text encoding and the way out for one that is not UTF-8.
3. Open WebUI is withdrawn from the catalogue; an install a domain already holds keeps running and
   can be removed.

**alpha.142 — Nobody takes another account's names, ports or files (Published 21 November 2026)**
A security release (owner, 20 November 2026). See row 65.
1. A customer's or reseller's subscription never receives a name equal to, under or above another
   account's name or one of the server's own names; the panel and its database refuse it, with one
   answer whoever holds the name; names an installation already holds are listed in Problems now.
2. A domain whose system account another site or the system has is refused before anything is
   made; the Agent proves an account's home before anything keyed by its name.
3. A Node.js site's port comes from 3001-3999 and is never a port of another site or of the
   server's own services.
4. The web server follows a link only to a file of the link's own owner; per-site configuration
   files are not readable by every account; customer directives cannot lift these rules or PHP
   limits.

Lab check finished (one run, 21 November 2026): no hard failure; after the update nothing of
another account was reached (no file through a link, no name, no scheduled task or FTP login
through a shared system account, no server port); both servers updated by themselves (about 1.5
and 3 minutes), schema 79 → 80 with an overlap already present. Its four findings go to alpha.143.

**alpha.143 — Mail signed only for the sender's own domain; older PostgreSQL databases (Published 22 November 2026)**
A security release (owner, 20 November 2026). See row 66.
1. Outgoing mail is signed only for the sending account's own domain (`security/s3b-mail-signing`,
   PR #346, corrected after the independent review in `fix/a143-mail`): mail sent with a login is
   signed for the login's domain, port 25 never signs, an out-of-office reply answers only from the
   mailbox's own addresses (earlier replies lose a foreign address at the first start, said once), and
   signing is not shown as in place while site accounts may hand mail over without a login.
2. PostgreSQL databases made before alpha.141 are closed to other accounts (`security/s1b-pg-leftovers`,
   corrected after the independent review in `fix/a143-pg`). Moving a database to another PostgreSQL
   cluster with its owners' rights was taken out of this release (security series item 6).
3. The four findings of the alpha.142 lab (none security or data loss; `fix/a143-lab-corrections`,
   PR #350): a customer whose domain lies under one of the server's own names or under a name the
   administrator holds can add subdomains of it (such a domain is still listed in Problems now as
   meeting the server's names: an open question to the owner); the administrator's refusal for placing a
   name into another account names that account's nearer name; a Node.js site whose application
   is in the failed state is deleted in one press (before: `systemctl reset-failed
   celikapp-<id>.service` as root, then Delete again); the agent's journal counts and names a file mode the owner changed
   and that was kept.

Lab check finished (two runs on a Debian 13 PowerDNS main and an Ubuntu 24.04 BIND backup, both
updated from the alpha.142 state through the panel's own page): no hard failure in either. The first
run (21–22 November 2026, the code after the first fix round) found four display and wording defects
and one state that did not clear; the second fix round corrected them, and the second run (22
November 2026, the final code) found all five corrected. On the final code both updates finished by
themselves in about three minutes each, schema 80 → 81 with the six name rules, services answering,
no new failed unit. Proven: every way open on alpha.142's code is closed (a login with another
customer's "From" signed for the login's own domain only; port 25 without a login not signed; a reply
answering from another customer's address lost it at the first start, said once, and saving it again
is refused without saying whose it is); replies are rewritten in the same request when a name they
name goes, and turned off and said when that cannot be done; an owner-edited signing file is kept and
its Problems now line goes by itself once the login setting is in it; older PostgreSQL databases are
watched for a day (other accounts can still connect meanwhile), then closed by themselves with Undo
shown at once, an Undo is not closed again, a close held up by the owner is answered "nothing was
changed" in about half a minute and not sent again; a subdomain inside one's own domain answers, other
accounts still get the one refusal, a failed Node.js site is deleted. Its six findings go to alpha.144.

**alpha.144 — Webmail's address; the alpha.143 lab's corrections (Published 22 November 2026)**
A small release (fix lane `fix/a144-lab-corrections`, PR #355, the release PR). See row 67.
1. Security: webmail's own address gave out every file of a Roundcube plugin's folder that is not
   PHP (for example a copy of a plugin's configuration) and ran plugins' PHP files directly, since
   alpha.110; now it runs only Roundcube's entry point and gives out only the static files its pages
   load. Existing servers are corrected at the agent's first start (`nginx -t`, reload, the earlier
   file put back on failure); an owner-edited address file is kept with CelikPanel's text beside it,
   and a file kept or a rewrite put back is one line in Problems now.
2. The alpha.143 lab's six findings: a mailbox created or an out-of-office reply saved while the page
   is left keeps its panel record (the routes are operation steps of the request-identity guard); a
   mailbox found on the server without a record is said plainly, and the administrator may adopt it
   only when it holds no mail, always with a new password; a PostgreSQL close whose page was left
   is not recorded as lost; a failed close's window ends on "Not done — nothing was changed" and
   names the kind of cause; the alias and certificate refusals are said in the page's language; one
   database is said in the singular.
3. Traffic figures were under-counted after each nightly log rotation until the web server's next
   reload (its workers could not pass through `/var/log/celikpanel`); the folder becomes passable
   once at the first start, its `traffic` folder pass-only, a mode the owner chose kept and named.
4. New, small: an alias inside a domain of the same account whose DNS this server keeps gets the
   site's address records in that zone (no earlier release did); an owner's record at that name is
   never replaced and nothing is added beside it; a publication that waits is retried every hour and
   never stops a domain deletion. An alias that is a domain of its own gets no zone (owner's
   decision); aliases made before get their record when removed and added again.

Lab check finished (one run, 22 November 2026, on a Debian 13 PowerDNS main and an Ubuntu 24.04
BIND backup, both updated from the alpha.143 state through the panel's own page): no hard failure.
Both updates finished by themselves in about a minute and a half each, no schema step (stays 81), no
new failed unit, sites and webmail answering during the update (the web server reloaded once on the
server with a webmail address). Proven: on alpha.143's code webmail's address gave out a planted
backup copy and text file with their content and ran a plugin's PHP file; after the update these, a
`config.inc.php.dist`, `composer.json` and `.sql`/`.log`/`.md` files answer "not found" and dot-files
are refused while webmail's scripts, styles, pictures and entry point still answer; webmail walked
through as a customer (sign in, list, a message with two attachments, the editor, a setting, a
plugin's settings, contacts) with no failed request or console error; an owner-edited address file
kept byte for byte with one Problems now line that went once the owner took the text; with another
web server file broken the earlier file was put back exactly and the line named the broken file. Mail:
a mailbox created and a reply saved while the page is left are recorded; a mailbox on the server
without a record is said plainly to a customer and adopted by the administrator with a new password
(the old one no longer signs in); one holding mail is refused and its password kept; another
account's domain is refused ("not found"). Aliases: answered from both servers and withdrawn on
removal; an owner's own record left as it was; invalid and duplicate names refused in the page's
language; with the backup unreachable the alias waited and was published shortly after it came back.
PostgreSQL: a close whose page was left showed its real result, also while the owner held a lock
("nothing was changed" and why); a failed close ends on "Not done — nothing was changed" with the
kind of cause and the quoted server message. Traffic logs: folder modes as designed, a hand-set
folder group kept and named, a new site's first log closed, the rotation file rewritten once; a site's
own account could neither read another site's log nor list the folder, before and after a forced
rotation, with no "Permission denied" line after it. Three findings, none security or data loss, go
to alpha.145 (below). Not checked: the singular Problems now line (unreachable state; tests), Undo and
Read again with the page left, the traffic figure after the rotation, a domain deleted with the backup
unreachable, an alias after a subscription move, an alias with a certificate, webmail on the second
server, the database web tools, other PostgreSQL versions. No P0 item is closed.

**alpha.145 — Webmail's local door closed; webmail can send; the alpha.144 lab's two display corrections (Published 23 November 2026)**
A small release (fix lane `fix/a145-webmail-send`, PR #357, the release PR), corrected after two
independent read-only reviews. See row 68.
1. Security: webmail's local door (`/run/celikpanel-webmail.sock`, 0666 under `/run`: every account
   of the server, not the network) gave out every file of webmail's public folder (plugin and skin
   folders: leftover copies of plugin settings, dot-files, `composer.json`, SQL files) and ran plugin
   scripts, since alpha.13 (alpha.1–12 on 127.0.0.1). Now it answers only CelikPanel's own checks
   (the sign-in page, style sheets, the PHP check); existing servers are corrected at the agent's
   first start (`nginx -t`, reload, the earlier file put back on failure); an owner-edited file is
   kept with CelikPanel's text beside it and one line in Problems now.
2. Webmail can send: it never could (it spoke to the submission service without encryption, which
   takes a login only on an encrypted connection). Encryption on, to 127.0.0.1 only, where the
   certificate's name and chain are not checked; nothing relaxed for any other address. Corrected by
   itself at the first start; an owner-edited configuration kept with CelikPanel's text beside it
   and one line in Problems now; CelikPanel's own earlier text that cannot be rewritten says to
   remove the cause and restart the agent; the Webmail card is not "verified" while it cannot send.
3. The alpha.144 lab's two display findings: an alias's wait ends when its zone publishes (held or
   pending), and the zone's notice no longer asks to repeat the change; a PostgreSQL close's window
   title says the outcome.

Lab check: checked (one run, 23 November 2026 UTC 05:21 to about 06:50, the Debian 13 PowerDNS main
with mail and webmail's own address and the Ubuntu 24.04 BIND backup, both updated from alpha.144's
code through the panel's own page to `e10c2ddb6`, lab-only label alpha.153): no hard failure. Both
updates by themselves (about 4.5 and 4 min), no schema step, one reload each. The local door gave a
site account a planted plugin copy and ran planted PHP before the update and answered "not found"
after it on both servers; webmail sent through 127.0.0.1:587 with encryption and the mailbox's login,
signed for the sender's domain; a foreign identity refused; 587 and 465 unchanged; a restart changed
nothing; the owner-edited door file and configuration kept with one Problems now line each, which
went by themselves; the variants as designed; the alias wait ended when the held change was
published; the PostgreSQL titles say the outcome. Met once, older than this release: a Roundcube
update finished on the server while the panel kept it "updating" until a panel restart (known limit).
Not run: the self-signed certificate state, the chain refusal for another host (only the name check),
sending on the Ubuntu server (no mail service there), the Webmail card while it cannot send, the alias
wait on the slow-backup path, the screen of the "could not be rewritten" line, the reinstall proof,
the Undo window's "not known" outcome, Arch Linux. No P0 item is closed.

**alpha.147 — Customer separation R1; longer changes no longer left "in progress"; prepared for per-site limits (Published 24 November 2026)**
The release PR is PR #348 (`security/s4-r1-side-doors`), with PR #358 (forward compatibility for the
site slices) and PR #366 (the stuck-operation fix) merged into it; R1 went through four independent
reviews, the other two through two each. See row 70.
1. Security, customer separation R1: phpMyAdmin, phpPgAdmin and webmail run under their own system
   accounts (`celikpanel-<tool>`, own PHP-FPM pool, own data folder), moved by the panel's side doors
   step after its first start by the verified Manage-window move, put back on failure; webmail's tree
   closed to every site account, its account through one access-control-list entry (no file system
   with access-control lists: webmail stays on the web account and Problems now says why); `at`
   closed to site accounts by an `/etc/at.allow` CelikPanel writes where none exists; crontab lines
   made outside the panel marked, the agent refusing to edit or enable them until kept; the
   distribution's `www` pool switched off only when untouched, beside another pool, and unused by
   anything a web server loads (other web servers and Apache's `.htaccess` overrides keep it on);
   the owner's undo stands, with one "close it again" action each. Debian and Ubuntu; on Arch Linux
   the tools and the pool stay as they were.
2. Correction (PR #366): a longer change whose end the panel could not record is settled by the
   running panel itself (a webmail update or address only read, an interrupted install run once more
   from its start); one late answer no longer stops a change; what cannot be settled is named with
   the agent check and the panel restart.
3. Under the hood (PR #358): this release is a safe one to come back to from the release that brings
   per-site limits (the mail-block helper's place order, limits rows kept, a unit's slice line kept).

Lab check: finished on 24 November 2026 on the Debian 13 and Ubuntu 24.04 pair, with no hard failure;
what was checked, what was not and what the lab met are in the release notes. No P0 item is closed.

**alpha.148 — Customer separation R2a: a site's programs inside limits of their own; sign-in cookies (Published 25 November 2026)**
The release PR is PR #349 (`security/s4-r2a-site-slice`), on the published alpha.147; it went through
three independent reviews and three fix rounds. PR #368 (sign-in cookies) is merged into it and is
closed after publication. See row 71.
1. Security, customer separation R2a: a site's programs (uploaded programs,
   Python apps, the Node.js application, service apps, their install, build and deploy steps) run in
   the site's own systemd slice `celiksite_<id>.slice`, whose memory (no swap), process and processor
   limits bound them together; plan keys `site.memory_mb`, `site.tasks`, `site.cpu_percent` (default
   512 processes, 200 %, memory the smaller of 3072 MB and 75 % of the host's, fixed at the first
   start; a reseller bounded by the server's default); a running program stays where it runs until the
   administrator's move (one restart per program, a journal that finishes or puts back an interrupted
   move); a lowered limit below use is saved only with the list of sites it stops; "in force" is what
   the kernel holds; the owner's slice edits and drop-ins kept (D-031), the slices working without the
   panel (D-022).
2. Database users: optional `db.statement_seconds` and `db.idle_in_transaction_seconds` (defaults the
   user's session can change) and `db.temp_file_mb` (PostgreSQL). In this release they reach a site's
   MariaDB users that exist when the limit is set; a user created later gets them at the next change
   of the plan's database keys; they do not reach the PostgreSQL users of sites (lab and code,
   25 November 2026).
3. Not inside a site's limits in this release: its PHP-FPM pool (R3), its scheduled tasks and lingering
   user managers (R2b), and programs that ran before the update until they are moved.
4. Security, sign-in cookies (security lane A1, PR #368, merged into the release PR after two
   independent reviews and two fix rounds): `__Host-` cookie names over HTTPS, so a website on another
   host name under the same domain can no longer set, shadow or replace the panel's sign-in; a name
   sent twice refused (a cookie another website set for the whole domain stays in the browser, ignored
   by the panel); a signed-in browser's `/api/` request from another site refused;
   "Log in as" then "Sign out", or a "Log in as" session ending any other way, leaves no operator
   sign-in in the browser; the `/dbtool/` proxy passes on none of the panel's cookies or
   `Authorization`; the sign-in page gives the reason for a sign-in sent twice and for a page opened
   fresh with a sign-in from before the update; an administrator's pre-update session is carried over
   on the update page, everyone else signs in once. Every service on the panel's own host name shares
   its cookies, whatever the port.

Lab check: finished on 25 November 2026 on the Debian 13 and Ubuntu 24.04 pair (lab label 156, head
`83d6e043c`); what was checked, what was not and what the lab met are in the release notes. Work that
follows from it: the database limits for the PostgreSQL users of sites and for users created after a
plan's limit was set; the move saying truthfully when a program is not running after it was put back;
the card's and the move window's reasons in the page's language; the sign-in reason for pages that were
open during an update. No P0 item is closed.

**alpha.149 — The agent refuses the database server's administrator accounts; database limits reach PostgreSQL; the move says what is true (Published 26 November 2026)**
A fix round on the published alpha.148, no new feature: three lanes joined with merge commits into the
release PR (`release/v0.1.0-alpha.149`): PR #372 (`fix/a149-agent-wait`), PR #371 (`fix/a149-limits`)
and PR #370 (`fix/a149-db-limits`), each after its own independent reviews and fix rounds; the three
PRs are closed after publication. See row 72.
1. Security (an older finding, closed here): no agent call changes a database account the panel names
   (password, lock, drop, revoke, limits, a database's owner as owner and recipient of objects) unless
   the agent itself finds it ordinary, read before the write and again in the write's own transaction
   (PostgreSQL) or compound statement (MariaDB 10.1+); `celikpanel_admin` is the one owner exception
   while it holds no administrator rights; no agent call drops, empties, loads into, grants or opens a
   system database; a MariaDB database is not made beside an account of the same name on another host.
   A real boundary on PostgreSQL 16+; on MariaDB and PostgreSQL 15 or older a guard against mistakes.
   A local MySQL in MariaDB's place is not managed (`unsupported_engine`). An added PostgreSQL user that
   owns objects in a database owned by `celikpanel_admin` is not removed (`owns_objects`; no REASSIGN to
   the panel's account; the administrator hands them over first).
2. Database limits: one function for every path that creates a database user; PostgreSQL limits through
   the narrow agent call `SetPostgreSQLRoleLimitsV1` on recorded, ordinary site roles; the owner's
   values kept (the PostgreSQL connection limit included); outcomes by reason in Problems now (kind 47)
   with Apply again and a bounded hourly round.
3. Per-site limits: a put-back is verified (a program counts as running only after its start wait, in
   place, listening when it had ports); the agent's start never waits for a customer's program (at most
   four systemd calls under one 15 s bound); a status read settles kept records by reading only; one
   deadline per press; a stopped program started from the panel starts in its slice; the Ubuntu 24.04
   process-limit peak; the unapplied line by reason; no update during a move and no move during an
   update (a stale update record stops refusing after 31 minutes).
4. Updates: the five agent-start waits of the update and its recovery are about a minute (200 × 0.3 s,
   300 × 0.2 s) instead of 10 to 14 s; the fail-closed result after the bound is unchanged.

Lab check: finished on 26 November 2026 on the Debian 13 and Ubuntu 24.04 pair (lab labels 158 to 160,
head `578b98e6f`); what was checked, what was not and what the lab met are in the release notes. No P0
item is closed.

**alpha.150 — Customer separation R2b: a site's scheduled tasks inside its limits; every site inside its limits by itself; an update that survives a restart (Published 28 November 2026)**
A security release with corrections on the published alpha.149, joined in the release PR #376
(`release/v0.1.0-alpha.150`): PR #374 (`fix/a150-reboot-finalize`) and PR #353
(`security/s4-r2b-tasks`) with merge commits, then the automatic move (D-048) built on the joined
branch; each part after its own independent reviews and fix rounds. PRs #353 and #374 are closed after
publication. See row 73.
1. Security, R2b: a site's crontab becomes `celikcron-<id>-<n>` timer and service pairs in the site's
   slice under the SMTP block (`NoNewPrivileges=yes`, held without the slice file), moved under the
   one move record (version 3, a tasks part) with a journaled put-back and undo, never both cron and
   timers, at most four systemd calls at the agent's start; `/etc/cron.allow` (the owner's own file
   kept), the polkit lingering rule and `user@<uid>.service` masks close the last doors for a site's
   own jobs; the submission exception for the sites' programs and tasks only where the submission
   service is CelikPanel's own.
2. The automatic move (owner, 27 November 2026; D-048): a panel worker moves every site still outside
   its limits, tasks then programs, one at a time, once per site per version; its gate is the agent's
   refusal while any release-transaction marker exists, the server's change lock, the agent's update
   record and a five-minute first wait; a failed site is one Problems now line with Try again and is
   not tried again by itself (also across versions); the update stays possible during a run; the
   "Move into the limits" and "Move all" buttons are removed.
3. Updates: the boot record `service-states.boot-id` lets the update, its pending completion and its
   pending return accept the firewall restore of a real boot (same rule in the three scripts), and
   skip a saved process comparison after a restart; a killed updater's record says whether its
   transaction began.
4. Corrections: the update page after an update refused before it started; the administrator heading
   of a refusal; a database deletion whose users were refused; the move's answer in one plain word.

Lab check: finished on 28 November 2026 on the Debian 13 and Ubuntu 24.04 pair (lab labels 161 to 174,
the last at head `262bae383`); what was checked, what was not and what the lab met are in the release
notes. No P0 item is closed.

**alpha.151 — A restart no longer leaves a server with remote database access half-started or its database ports unfiltered at boot; the update page ends on a returned update (Published 29 November 2026)**
An outage and security correction on the published alpha.150, with two corrections of the update
page, in the release PR from `release/v0.1.0-alpha.151` joining PR #378 (`fix/a151-boot-cycle`)
with a merge commit, after its own independent review and fix round. PR #378 is closed after
publication. See row 74.
1. The guard timer of the remote database filter (`celikpanel-database-remote-firewall.timer`,
   alpha.129 to alpha.150) gets `DefaultDependencies=no`, `Conflicts=shutdown.target`,
   `Before=shutdown.target`; the service is unchanged and still loads the filter before
   `network-pre.target`. An ordering-graph test over stand-in units of the Debian 13 and Ubuntu 24.04
   chains reproduces the lab's cycle with the earlier text and finds none with the corrected one.
2. The Agent replaces a timer byte-identical to the earlier text at its start, once the update can
   no longer return the server and systemd answers (or after three minutes of "starting"): an atomic
   write and one `daemon-reload`, nothing started, stopped or restarted; it keeps trying while the
   file is the earlier text or unreadable, and the administrator is told (Problems now kinds 60 to
   62 and the Security page's "Open to the outside" card). An owner's changed timer is never
   overwritten, also not by the ordinary writer; a masked timer is the owner's decision; removing
   the last rule leaves an owner's timer in place.
3. On a half-started server the update check and start answer 503 `PANEL_UPDATE_HOST_STARTING`,
   refined by `host_boot_cycle` with the start jobs this boot's journal says systemd deleted and
   `sudo systemctl start -- <units>`; every other "systemd is not ready" refusal keeps its answer.
4. The update page: a summary that fails the page's check no longer makes the whole status answer
   invalid, so the pressing browser ends on a returned update (lab D13); the Agent's store no longer
   promotes a request that ended by its own evidence when another request for the same target
   succeeded (lab D14).

Still open (not in this release): the proposal to let `Agent.AbandonSystemUpdate` run without the
host identity (its effect is a record in the Agent's own store) is a security change for the owner's
decision; it is no longer needed on the half-started path. Lab check: finished on 29 November 2026
(the release notes' "Checked in the lab"); what it met is in the notes' known limits. No P0 item is
closed.

**alpha.152 — A sign-in cookie planted or replaced by another service on the panel's host name no longer puts a person into another account (Published 30 November 2026)**
A security release on the published alpha.151, in the release PR from `release/v0.1.0-alpha.152`
joining PR #381 (`security/s1-signin-proof`, security lane A2, slice S1) with a merge commit, after
its independent review and fix round. PR #381 is closed after publication. See row 75.
1. Every place that puts a new session token in the session cookie (sign-in, its second step, the
   three two-factor changes, "Log in as", Return) goes through `issueSessionCookie`, which also
   sends `X-CelikPanel-Session-Proof` = HMAC(`celikpanel-signin-proof/v1`, token) under a key
   derived from `secret.key`, with `Cache-Control: no-store`. "Log in as" and Return hand out a
   proof only to a request that carried the proof of the session it came on; the transition's
   carry-over and `/auth/me` never do.
2. `requireAuth` checks the header right after the session is read: a wrong or `absent` proof is
   answered 401 (`SIGNIN_PROOF_MISMATCH`, `SIGNIN_PROOF_MISSING`, or `SIGNIN_FROM_BEFORE_UPDATE`)
   and writes nothing; only `POST /api/v1/auth/logout` passes with a wrong proof, without moving
   the idle clock. A request without the header passes (`proofRequired = false`). A session from
   before the first start (`auth.signin_proof_since`, written once by the real start) is carried
   for a page that holds no proof, never for "Log in as".
3. The page (`web/src/auth/sessionProof.ts`, imported first) keeps the proof in the origin's local
   storage (memory when blocked, with a notice), sends it or `absent` with same-origin `/api/`
   requests, sends nothing while a sign-in's answer arrived without the proof (with a notice), and
   retries once when another tab replaced it. The offline page's probe sends no credentials; the
   `/dbtool/` proxy strips every `X-CelikPanel-*` header both ways. The boot path's gzip ceiling
   goes from 110 to 111 KiB.

Still open (not in this release): the proof is not required (a cookie that such a service read
still works alone; that host name should serve the panel alone); a script on the panel's own
origin, the database tools included, is not defended against. Release sequence 151 → 152; schema
stays 81 (no migration). Lab check: finished on 30 November 2026 (the release notes' "Checked in
the lab"); what it met is in the notes' known limits. No P0 item is closed.

**alpha.153 — The database tools open on their own port, 1924, and are no longer served on the panel's origin (Published 1 December 2026)**
A security release on the published alpha.152, in the release PR from `release/v0.1.0-alpha.153`
joining PR #383 (`security/b1-dbtools-port`, security lane A2, slice B1) with a merge commit, after
its independent reviews and fix rounds, and PR #387 (the correction for ports 465 and 587, after its
own independent review). Both are closed after publication. See row 76.
1. The door (`cmd/panel/dbtool_listener.go`, `dbtool_gate.go`): a second `http.Server` of the panel
   process with its own handler and the panel's TLS configuration, on the panel's listen address
   and port 1924, started only after `startupGate.Open()` (never in `--check-startup-readiness`); a
   bind failure, the end of serving or a panic is recovered and shown (Problems now kinds
   `dbtools_port_panel`, `dbtools_port_site`, `dbtools_port_other`, `dbtools_port_unchecked`, the
   tools card), never ends the panel; before every bind the panel asks whether a Node.js site is
   recorded on 1924 and then never takes the port. `/api/` there is 404, another host name 421,
   anything without a tools session one static page.
2. The pass (`POST /api/v1/dbtools/<tool>/pass`, `dbtool_pass.go`): every gate of an `/api/` request,
   team members and API tokens refused, the tool installed now; 32 random bytes, hashed in memory,
   single use, 60 s, bound to the session-token hash, account, tool and host name. Redemption gives
   `__Host-celikpanel_dbtool` (Secure, HttpOnly, SameSite=Strict) and a 303 to the tool.
3. Every tool request: one tools cookie and one panel cookie of the record's session, the
   redemption's client address (IPv6 by /64), the shared admission `admitSessionCookie` (moved
   unchanged out of `requireAuth`; on 1924 without the sign-in proof, use counted only for an unsafe
   method or a navigation the person made), the tool still installed; clean paths only; fetch
   metadata rules. No cookie crosses the door: the tools' `Set-Cookie` go into a jar per panel
   session and tool (`dbtool_jar.go`, bounded, never logged), ended with the session, the tool's
   removal and the process. The tools' answers carry their own policy (a second CSP, COOP, CORP,
   `frame-ancestors 'self'`); the panel's pages gain COOP and `connect-src` for the door.
4. `/dbtool/` on the panel's port is a 303 to `/databases` before every authentication. Port 1924 is
   refused where a port is newly chosen (the panel port, a Node.js site's new port); it is not in
   the rule that decides whether an existing site is rendered, so a site that holds it keeps it.
5. The firewall step (`dbtool_firewall.go`): both tools' catalogue entries ask for TCP 1924 while the
   door can use it; a server that had a tool gets one sync at least three minutes after the start,
   on a quiet server, only when the firewall is on and its applied set is CelikPanel's desired set
   without 1924; once per installation (`panel_settings` row `dbtools.firewall_opened`); otherwise
   Problems now `dbtools_firewall` with Open the port.

Still open (not in this release): the sign-in proof is not required (a panel cookie that a service
on the panel's host name read is the whole panel session and, with it, a pass; the tools and panel
cookies together reach an open tool from the person's own network address); the tools' local server
on `127.0.0.1:8306` is reachable by every local account and uploads through phpMyAdmin stay at
1 MiB; a page on another origin of the same site can navigate the person into a tool; a browser
without fetch metadata. That host name should serve the panel alone. Release sequence 152 → 153;
schema stays 81 (no migration). Lab check: finished on 1 December 2026 (two runs; the release notes' "Checked in the lab"); what it met is in the notes' known limits. No P0 item is closed.

**alpha.154 — The sign-in proof is required; the panel reaches its own MariaDB with host name lookup off (Published 1 December 2026)**
A security release on the published alpha.153, in the release PR from `release/v0.1.0-alpha.154`
joining PR #386 (the sign-in proof required) and PR #388 (the panel's own MariaDB connection) with
merge commits. Both are closed after publication. See row 77.
1. The gate (`cmd/panel/signin_proof.go`, `requireAuth`, `admitSigninProof`): `proofRequired` is
   `true`; a request without the header counts as `absent`. A refused request is answered 401
   (`SIGNIN_PROOF_MISMATCH` for any value other than `absent`; for no header or `absent`,
   `SIGNIN_FROM_BEFORE_UPDATE` on a session from before the first start, otherwise
   `SIGNIN_PROOF_MISSING`) and writes nothing (no `last_seen`, no session ended, no `Set-Cookie`, no
   audit row, no log line). Only `POST /api/v1/auth/logout` passes without the proof and is not
   use. API tokens and the remote DNS machine requests are decided before the cookie. The tools'
   door on 1924 does not check the proof (a navigation cannot carry a header); its pass is minted by
   an `/api/` request that needs it, and the panel cookie alone opens nothing there.
2. The transition: no new row; `auth.signin_proof_since` (alpha.152's first start, or this release's
   first start on a direct update) decides it. Only the process whose `INSERT OR IGNORE` inserted
   reads, once before serving, the sessions that exist then (`auth.SessionStore.Keys`) and carries
   an administrator's session of that set, not "Log in as", on `/api/`, for one hour of its
   monotonic clock; a start that finds the row carries nobody, so a restart inside the hour ends the
   carry and a server that already ran alpha.152 or alpha.153 never carries unless the row is
   missing.
3. The page (`web/src/auth/sessionProof.ts`): a session answer without the proof, or a request that
   left with the stored proof answered `SIGNIN_PROOF_MISSING`, ends that session with the page's own
   sign-out and keeps the reason on every load until the panel's own access check answers a request
   that carried the proof (EN/TR words, two-factor turned on included); no sign-in loop. The boot
   path's gzip ceiling goes from 111 to 112 KiB.
4. MariaDB (`internal/services/mariadb_driver.go`): CelikPanel's own account (`celikpanel_admin`) on a
   record at `localhost`, port 3306 or none, writes `host="localhost"` and `protocol=socket`; every
   other record keeps `protocol=tcp` to what it names. ERROR 1130, alone or inside the client's
   2002, is `DatabaseEngineRefusalHostNotAllowed` (409 `DATABASE_ENGINE_HOST_REFUSED`, EN/TR words,
   no page link); the grant-forms block keeps its earlier reason for it. Nothing in MariaDB is
   written, restarted or reloaded.

Still open (not in this release): a website or service on the panel's host name can sign the person
out (the logout exemption, cookie flooding), make the next request refused with a planted cookie,
reach an open tool with both cookies from the person's own network address, and, after a direct
update from before alpha.152 (or with the row missing), use a carried administrator session's cookie
alone for that hour; a script on the panel's own origin is not defended against; the tools' residuals
of alpha.153 stay. That host name should serve the panel alone. Release sequence 153 → 154; schema
stays 81 (no migration). Lab check: finished on 1 December 2026 (one run; the release notes' "Checked in the lab"); what it met is in the notes' known limits. No P0 item is closed.

**alpha.155 — The idle setting holds against an open database tool window; the tools' door says what happened (Published 2 December 2026)**
A security release on the published alpha.154, in the release PR from `release/v0.1.0-alpha.155`
joining PR #392 (the tools' door: use and its words) and PR #395 (readers of a site whose PHP runs in
a service of its own) with merge commits. Both are closed after publication. See row 78.
1. Use (`cmd/panel/dbtool_activity.go`, `dbtool_activity.js`, `middleware.go`): a request admitted
   on the tools' door is not use of the panel session whatever its method; use is a navigation the
   person started (`Sec-Fetch-Mode: navigate` with `Sec-Fetch-User: ?1`) or the door's activity
   report (`POST /.celikpanel/activity`: same admission as a tool request, a present
   `Sec-Fetch-Site: same-origin`, 10 a minute per tools session, 204), recorded only after every
   check passed. The report is sent by a constant script (`GET /.celikpanel/activity.js`, no secret,
   no cookie read) after a trusted pointer, key, wheel or touch event, at most once a minute; the
   door adds its tag before the first real `</head>` of a 200 unencoded HTML document, frame or
   iframe answer within the first 256 KiB, found as the HTML tokenizer reads the bytes, in linear
   work; at most 32 such documents at once and 4 per client address (IPv6 by /64); everything else
   byte for byte.
2. The one cause (`dbtool_ended.go`): every end of a tools session records why (2000 entries, 24
   hours, keyed by the cookie's hash, told only to the bound client address); the tools cookie
   names the panel process that gave it, so a cookie of another process reads "the panel was
   restarted". The door checks the client address right after the host name: from another
   address only the address words, nothing changed.
3. A removal (`dbtool_removal.go`): the three callers of `Agent.UninstallService` mark the tool
   from right before the call until it ended; its windows get the door's page (409) and no pass is
   made. A body the tools' web server refuses as too large becomes the door's page for a document
   (`dbtool_upload.go`); the door adds no limit. The tools status says `opening` / `not_let_in`
   for every role while the firewall step runs, or after it decided not to let 1924 in or failed.
4. Readers (`internal/services/site_php_form.go`, `cmd/panel/site_php_form.go`,
   `cmd/agent/site_php_form.go`): the recorded socket decides the form; the Agent's vhost check
   accepts `/run/celikphp/<id>/php.sock` for that site only; the pool page, the PHP settings, a
   plan's preview and the site configuration page read `/etc/celikpanel-php/<id>.conf`'s
   `[site<id>]` section; every pool write and the deletion are refused (`SITE_PHP_OWN_SERVICE`)
   while `celikphp-<id>.service` or its configuration is there, and once neither is, the deletion
   and a PHP version choice (this release's shared pool) go ahead; the security emergency stops
   (never masks) a version's per-site units; a later release's site-move record and `php` part of
   the automatic-move marks are kept byte for byte. A source scan proves that nothing writes the
   per-site form.

Still open (not in this release): a script on a tool's page can send the activity report and keep
its own person's panel session alive while that window is open; a website or service on the panel's
host name with both cookies from the person's own network address can do the same; a page the door
does not tag (head beyond 256 KiB, an uncertain scan, a download, the shared places taken) counts
less; a browser without fetch metadata is signed out while it works in a tool; the residuals of
alpha.153 and alpha.154 stay. That host name should serve the panel alone. Release sequence 154 →
155; schema stays 81 (no migration). Lab check: finished on 2 December 2026 (one run; the release
notes' "Checked in the lab"); what it met is in the notes' known limits. No P0 item is closed.

**alpha.156 — The database tools' local web server answers only the panel (Published 3 December 2026)**
A security release on the published alpha.155, in the release PR from `release/v0.1.0-alpha.156`
carrying PR #393 (`security/c2-dbtools-upstream-key`) with a merge commit. It is closed after
publication. See row 79.
1. The key (`cmd/agent/dbtools_upstream_key.go`): 32 random bytes, hex, in
   `/etc/celikpanel/dbtools-upstream.key` (0640 root:celikpanel); a new key whenever a form that does
   not check it becomes the keyed form, and when the step puts an earlier form back after nginx had
   loaded the keyed one; a keyed form only rewritten keeps it; a key file that is not exactly so is
   never used nor replaced by itself.
2. The keyed form: 0600 root (also over an earlier 0644 file; temporary file and read-back), a
   server-level `if` on `$http_x_celikpanel_tools` returning 403 `celikpanel-dbtools-key-refused`
   before any location, `fastcgi_param HTTP_X_CELIKPANEL_TOOLS ""` in every PHP block, the mark
   `X-CelikPanel-Tools-Keyed` on every answer, `client_max_body_size 8m` and
   `fastcgi_read_timeout 300s` only where `nginx -T` shows no inherited value
   (`dbtools_upstream_limits.go`; anything uncertain counts as set).
3. The step (`dbtools_upstream_step.go`): only the side doors job (three minutes after a start, when
   quiet, never inside an update) and Try again (`ReClose` `dbtools_server`); `nginx -T`, write,
   read-back, `nginx -t`, one graceful reload, the tools that answered before must answer; any
   refusal puts the previous file back. "Current" means nginx refuses a keyless request, otherwise
   one reload and the question again. A tools' file that is not exactly one of CelikPanel's own forms
   is the owner's (`owner_config`): never written, never keyed. Problems now lines
   `dbtools_server_owner_config`, `_key`, `_key_write`, `_nginx_owner`, `_failed`, each with Try again.
4. The door (`cmd/panel/dbtool_upstream_key.go`, `internal/loopbackowner`): it connects to
   `127.0.0.1:8306` only when the listener is root's, read in the dial before every new connection;
   it sends the key only after the refusal text and while answers carry the mark; every
   `X-CelikPanel-*` header is removed both ways; a refusal it cannot answer, another account's
   listener and an unreadable socket table get the door's own pages.

Still open (not in this release): a process of the web server's account can talk FastCGI to the
tools' PHP-FPM sockets directly, past nginx; root and, where the kernel allows it, nginx's worker
account can read the key; while nginx is stopped another account can take port 8306 (it receives
nothing from the panel; nginx then cannot start); before the step has run after a start the local
server answers every account as before; the residuals of alpha.153 to alpha.155 on the panel's host
name stay. That host name should serve the panel alone. Release sequence 155 → 156; schema stays 81
(no migration). Lab check: open. No P0 item is closed.

**alpha.157 — Every new PHP site in a PHP service of its own; mail through an outside provider (Published 4 December 2026)**
A security release on the published alpha.156, in the release PR from `release/v0.1.0-alpha.157`
carrying PR #397 and, inside it, PR #398, with a merge commit (the merged tree equals PR #397's
head). It is closed after publication. See row 80.
1. The service: `celikphp-<id>.service` (0644) runs the version's PHP-FPM master as the site's
   account in `celiksite_<id>.slice`, with the site sandbox (other sites' files, the PHP sockets and
   the system bus hidden, no listening, no port 25); `WantedBy=multi-user.target
   php<ver>-fpm.service`, `PartOf=php<ver>-fpm.service`, its own start limit (ten in ten minutes).
   Its settings `/etc/celikpanel-php/<id>.conf` (root and the site's group, 0640, in a 0711 folder).
   A root step after the start publishes the master's socket as `/run/celikphp/<id>/php.sock`
   only when it is that master's own; the readers check the published path.
2. Where it is used: a domain added with the PHP type, an import, a change of the hosting type to
   PHP (a site that had a shared pool keeps it); a host that cannot hold a site's limits keeps the
   shared form. Every change of such a site reloads only its own service; a version change restarts
   it once and is put back on failure. Apply enables, starts and checks; an owner's changed unit or
   settings file is kept and named; an owner's drop-ins are never touched, and when the limits
   cannot be confirmed with them the answer and a Problems now warning say what failed.
3. The security emergency disables and stops these services before it masks the shared one; they
   stay stopped across a reboot; a switch to a version the emergency holds is refused; the owner's
   links are recorded in `/var/lib/celikpanel-agent-private/sandbox/celikphp-<id>.owner-links.json`
   before each disable and put back after each enable, except a link in another version's
   `php<ver>-fpm.service.wants` folder.
4. The installers and WordPress tools of such a site run as `celiktool-<id>` steps with the same
   sandbox inside the slice; for every site the installer's e-mail and database user go on
   standard input, and the dump loader starts with `--local-infile=0`.
5. The mail rule (`inet celikpanel_egress`): port 25 refused at every address; ports 465 and 587
   refused only at this server's own addresses unless the written exception for CelikPanel's own
   unchanged submission service holds. The first start after the update writes the table once and
   restarts nothing.

Still open (not in this release): PHP sites that exist before the update keep their PHP in the
version's shared service, outside their limits; a new PHP site's PHP still reaches the server's
loopback services and outside addresses; a link in another version's own folder is removed; an
interrupted version change can leave the page's version different from the running one. Release
sequence 156 → 157; schema stays 81 (no migration). Lab check: finished on 4 December 2026 (three
runs on a Debian 13 and an Ubuntu 24.04 test server, the last on the final build): every update
brought the panel back 62 to 83 seconds after the press, nobody was signed out and no site's own
PHP service was restarted; a defective build returned to alpha.156 by itself; what the lab met is
in the notes' known limits. No P0 item is closed.

**alpha.158 — A site's account and a PostgreSQL user never share a name; CelikPanel no longer copies a PostgreSQL database to another cluster (Published 5 December 2026)**
A security release on the published alpha.157, in the release PR #409 from
`release/v0.1.0-alpha.158` carrying PR #403 (`security/pg-peer-name-collision`) with a merge commit
(joined there with `main`; its Problems kind moves to order 77) and PR #411
(`security/pg-move-closed`) with a merge commit. It is closed after publication. See row 81.
1. The refusals: a new site (domain add by anyone, DNS-only included, and an import) whose account
   is a recorded PostgreSQL user of this server or a role of any cluster here
   (`Agent.PostgreSQLRoleNamesV1`, read only: a running cluster asked as its owner, a stopped one
   read from `global/1260`); the panel checks and the Agent checks again under
   `accountRoleNamesMu`, before anything of the site is made. Unreadable roles refuse the site
   ("try again"). Customers and resellers read the one name rule's ordinary answer.
2. The kept name `celikpanel_admin` (`transport.PostgreSQLRoleNameKept`) is refused for a site
   whether PostgreSQL is installed or not; while such a system account exists the Agent neither
   makes nor changes CelikPanel's PostgreSQL account (`DATABASE_ADMIN_ACCOUNT_NAME_TAKEN` on the
   account card and the press).
3. A new database user named like any system account is refused (`DATABASE_USER_NAME_RESERVED`).
   A site and a user of one name are never made at the same time (the panel's list of names being
   made, the Agent's lock). (PR #403 also refused a database move that would create a missing role
   named like one, `PG_COPY_ROLE_NAME_IS_ACCOUNT`; with item 5 that refusal is no longer reached.)
4. Problems now, at the panel's start and hourly, read only: `postgresql_role_account` in three
   kinds (another customer's user and CelikPanel's own account critical, with an alert; a role
   without a record a warning, never an alert by itself).
5. The copy of a PostgreSQL database to another cluster is closed (PR #411): the copy read and
   loaded the database with the rights of PostgreSQL's administrator. The PostgreSQL card no longer
   offers it (one line, `pgc.move.closed`, says why and that the server's administrator moves a
   database on the server, loading as its own user); `POST /api/v1/service/postgresql/moves` is
   refused with 409 `PG_COPY_CLOSED` before a service mutation and before the Agent is asked
   (audited as `postgresql.database.copy.refused`), and the Agent answers `COPY_CLOSED` before any
   step. A move made earlier keeps switch, switch back, remove the source and remove the copy; the
   checks before a switch and before the source is removed read only the write counters
   (`pg_stat_user_tables`) and a catalogue list of ordinary tables, rows are not counted again; a
   stored write mark of zeros proves nothing (`SOURCE_UNKNOWN`); a source is recorded as removed only
   on the Agent's Dropped. The closed function stays in the tree, called from no production code.

Still open (not in this release): only `/etc/passwd` accounts are compared; a role only in the
write-ahead log of a cluster stopped uncleanly is missed; `pg_ident.conf` maps are not read; an
existing pair is not renamed; a customer can tell a name in use or being made; before a switch or
the removal of a move's source the comparison does not see a change the write counters do not
count (`TRUNCATE`, an unclean stop between writes, large objects, a table rewritten in place,
structure-only changes, sequence values); moving a database to another cluster with its owners'
rights is not built (security series item 6 stays open; the server's administrator moves a
database on the server). Release sequence 157 → 158; schema stays 81 (no migration). Lab check:
finished on 5 December 2026 (one run on a Debian 13 server with PostgreSQL 17 and an Ubuntu 24.04
server with PostgreSQL 16): the updates brought the panel back 79 and 84 seconds after the press
and nobody was signed out; such names were refused for new sites, Problems now listed the existing
pairs for the administrator only, and the copy was refused with `PG_COPY_CLOSED`; a defective
build returned to alpha.157 by itself; what the lab met is in the notes' known limits. No P0 item
is closed.

**alpha.159 — Connection details in one block; Programs says where a program's files go (Published 5 December 2026)**
A clarity release on the published alpha.158, in the release PR #417 from
`release/v0.1.0-alpha.159` carrying PR #412 (`ui/clear-connection-details`), PR #413
(`ui/programs-plain-words`) and PR #416 (`ui/a159-corrections`, which holds PR #413) with merge
commits, and four corrections on the branch. It is closed after publication. See row 82.
1. Connection details (PR #412, web only): one block at the top of a site's FTP, SFTP and SSH part
   (`ConnectionDetails`, screen part `connectionDetails`), also while access is closed and for a
   reader who cannot change it: the state, the user name, the password's state (never a value; a
   password locked while access is closed counts as set), SFTP's and FTP's server and port, the
   start folder and the closed `/` above it, each with Copy. Where `server.ftp_installed` is false
   no FTP way is offered. The change list is plain sentences built from the Agent's kind and
   action; the administrator also reads the target. The same block opens a database's card.
2. Programs and the file manager (PR #413, web and documents): SFTP (or SSH) into `app/bin`
   (`app/src`), the SFTP folder `/<domain id>/app/bin` with Copy and a link, never `public_html`;
   mode 755 or 750; runtimes that compile while they run (`--jitless`, or a Node.js site); setting
   a database up with a scheduled task or Import; the file manager names `public_html` and its
   10 MB limit; the BPF gap line names its two rules and who acts.
3. PR #416: the Environment window (compact rows, "Paste several"); an active program that does
   not listen yet, read within `runtimeAppStartTimeout` (2 minutes) of becoming active, is
   `starting`, not `not_listening` (the Agent's `active_for_ms` from
   `ActiveEnterTimestampMonotonic`; the read starts nothing); the outside-connections part says
   why it could not be read, keeps the last answer read-only and recovers by itself; the Panel
   logs the database's number and the failed step.
4. Corrections: the Panel writes the clusters view's empty lists (and the port preview's
   sessions) as `[]` because net/rpc's gob carries no empty list, and the web reads a missing or
   null list as empty; the Agent's entry-check words say SFTP; a file over 10 MiB is refused by
   the web before it is sent and by the Panel with 413 `FILE_TOO_LARGE` (also past the 16 MiB body
   cap) before the Agent is asked; host paths and unit names on the Programs tab are the
   administrator's (`runtime.independent.customer` for everyone else); the next step of
   `app_folder_not_owned` sends no reader to a line they cannot see.

Still open (not in this release): a program that compiles code while it runs needs `--jitless`
inside the program kind's protection; the file manager takes one file of at most 10 MB and unpacks
no archive; "starting" lasts at most the two-minute start wait; the residuals of alpha.153 to
alpha.158 stay. Release sequence 158 → 159; schema stays 81 (no migration). Lab check: finished on
5 December 2026 (one run, and a second look after the last corrections; the release notes'
"Checked in the lab"). No P0 item is closed.

**alpha.160 — The setting for Node.js and Java programs (Published 6 December 2026)**
A release on the published alpha.159, in the release PR #421 from `release/v0.1.0-alpha.160` carrying
PR #414 (`feature/program-jit`, D-049, the owner's decision of 5 December 2026) with a merge
commit. It is closed after publication. See row 83.
1. The setting (`runtime_apps.jit`, program kind only, off by default): saved with Save, applied
   only by a Deploy the person presses; with it on, the render leaves out
   `MemoryDenyWriteExecute=yes` (plus a comment and the marker `# celikpanel-program-jit: yes`),
   and the proof accepts `no` and an owner's own `yes`; with it off it refuses `no`. The sandbox
   generation stays 3; no existing unit is rewritten.
2. The permission `program_jit`: migration 082 inserts it into every explicit rights set that holds
   `program_apps`; Unlimited sets take it by themselves; plans and resellers can only narrow; an
   administrator at the time of the check is not limited by plans. Create (`jit_create_not_granted`)
   and Settings (`jit_settings_not_granted`) refuse turning it on without the permission; a save
   that keeps it on is accepted. The Settings write is conditional on the old value and on no
   running operation (`settings_changed`, `busy`).
3. A right closed later: the request and the deploy operation refuse Deploy (`jit_not_granted`,
   grantor named) at validate and again immediately before the render, also for a deploy resumed
   at the render; a gate that cannot read the Panel's records ends as `gate_unread` (unknown).
   Start, Stop, Restart, the environment, the log and removal stay open.
4. The status read reports the loaded `MemoryDenyWriteExecute` and whether the unit file leaves the
   line out or has it, so the card tells "Applies at the next Deploy" from the owner's own drop-in
   in either direction (display only).
5. The risk summary: `jit_memory` for uploaded programs; `own_port`, `inside_services` and
   `other_listen` replace `loopback_port` and `other_ports` for both kinds, worded as enforced. The
   digest changes for uploaded programs and Python apps with and without source builds
   (`offer_stale`); alpha.159's source-build digest only pre-ticks the box. The card disables
   Start and Restart only for a hold, a suspension and an unaccepted reduced level, and names the
   closed kind and who acts.

Still open (not in this release): the administrator has no list of programs with the setting on;
the server's English start-failure line in the Turkish card; creating a program makes no `app/bin`;
a deploy interrupted after the Agent wrote the unit and refused on resume leaves that unit for
Start; the older deploy gate reports a Panel database read failure as `agent_unreachable`; a
program reaches services on 127.0.0.1 and local sockets (the risk summary now says so); the
residuals of alpha.153 to alpha.159 stay. Release sequence 159 → 160; schema 81 → 82 (migration 082,
additive; going back is the pre-update snapshot restore). Lab check: finished on 6 December 2026
(one run on a build before the last two correction rounds, then a short check of the final build;
the release notes' "Checked in the lab"); what it met is in the notes' known limits. No P0 item is
closed.

**alpha.161 — On Arch Linux, PostgreSQL checks local sign-ins; Arch Linux is experimental; the Store and Catalog management say what is true (Published 6 December 2026)**
A security release on the published alpha.160, in the release PR #424 from
`release/v0.1.0-alpha.161` carrying PR #420 (`security/arch-pg-local-auth`) and PR #423
(`fix/store-clarity`) with merge commits, and D-051 (the owner's decision of 6 December 2026). It is closed after publication. See row 84.
1. A PostgreSQL cluster CelikPanel makes on Arch Linux is made with `--auth-local=peer` and
   `--auth-host=scram-sha-256`. A cluster whose `pg_hba.conf` is still exactly initdb's unconfigured
   rules (CelikPanel's verified remote-access block set aside) is changed once by the side doors
   step, about 3 minutes after the Panel starts and never while the service-mutation lock is held:
   `local all postgres peer` before `local all all`, `scram-sha-256` (or `md5`) on `local all all`
   and the loopback lines, `peer` on local replication; the configuration editor's write (backup
   beside the file, PostgreSQL asked, reload, never a restart); the Agent's record
   `pg-local-auth.json` in its private state.
2. A read-only preflight stops the change for login roles without a usable password, for programs
   seen over the socket (named, remembered, then "Make the change now"), for a local record whose
   password does not match the stored verifier or that signs in as the administrator over the
   socket, and for CelikPanel's own account not yet opened (opened only when the change is about to
   run). An owner's file, an owner's undo and an administrator role not named `postgres` are left
   to the server's administrator with one remedy the Access rules editor accepts.
3. MariaDB on Arch Linux is installed with `--skip-test-db`; on an existing data directory the
   anonymous first-run accounts and the `PUBLIC` grants on `test` and `test\_%` are removed where
   exactly as written, with `FLUSH PRIVILEGES`; no database is dropped.
4. D-051: Arch Linux is experimental; release candidates are tried on Debian and Ubuntu. The site's
   systems table and summary, the installer's line on Arch Linux, the panel's system description
   and the setup wizard's PowerDNS line say so. No code path changes.
5. PR #423: the administrator's Store sends the existing conditional component check
   (`POST /api/v1/managed-services/scan?max_age_seconds=300`) itself, with one line above the cards;
   an unknown state is never called "not supported". Catalog management shows the reduced-protection
   warning once and words instead of gap codes; the distribution Python's reason is a code
   (`RuntimePythonResponse.code`) worded in the reader's language. A Save or Deploy refused because
   the kind is not offered on the server answers `NOT_OFFERED` with reason `server` and no action;
   the Programs tab reads again every 20 seconds while a notice someone else clears is shown. Every
   Programs action runs in the locked progress window; a failure is one box, worded by its code with
   parameters parsed from the stored message on read (`published`, `vars`, `output`,
   `output_from`; nothing new stored), and says what the site's visitors get. The risk summary and
   its digest are untouched.

Still open (not in this release): after a failed deploy again the new program keeps answering the
site's visitors; Problems now does not carry the PostgreSQL sign-in states; the
details row of these activity lines is English on the Turkish page; the roles seen over the socket
are remembered across an Agent restart only in its record; the last round's corrections are proven
by tests only; `md5` is not tightened later; the passwords CelikPanel keeps for database users are
not compared before the change; a record written as a socket folder is not checked; the residuals of
alpha.153 to alpha.160 stay. Release sequence 160 → 161; schema stays 82 (no migration, no new
settings row). Lab check: the Arch Linux lab on 6 December 2026 ran on the head before the last
small round; the short check of the final build ran on Debian and Ubuntu on 6 December 2026 with no hard failure. No P0 item is closed.

**alpha.162 — Websites reach only what they need on their own server, and a program answers only on its own port (Published 10 December 2026)**
A security release on the published alpha.161, in the release PR #430 from `release/v0.1.0-alpha.162`
carrying PR #401 (`sandbox/r4a-reach-table`) with a merge commit (no conflict; the merged tree is
PR #401's head tree). It is closed after publication. See row 85.
1. One native nftables table, `inet celikpanel_reach`, keyed on the sending account (`meta skuid`,
   the site accounts' uids), covers every process of a site's account (programs, tasks, PHP in the
   shared and in its own service, SSH). At this server's own addresses a site reaches only DNS at
   the resolvers `/etc/resolv.conf` names (UDP only where the product's DNS server holds TCP 53),
   80/443, the database ports, the mail sign-in ports (a fifth new connection at once is reset), its
   own programs' ports and the owner's entries; the fixed closed list (`ReachClosedPorts`) and
   everything else is refused at once (TCP reset); the cloud metadata addresses are refused. The port
   guard drops a SYN-ACK from a port that is not the site's own. `docs/SITE-SANDBOX.md` §11.
2. Files and units: `/usr/lib/celikpanel-sandbox/reach.nft` (D-031 managed; an owner's change is
   kept), `/etc/celikpanel-reach/allow.nft` (the owner's, created once 0600, never rewritten;
   `owner_allow` opens of the closed ports only 22, 6379 and 11211, to one account),
   `celikpanel-reach.service` (boot, `WantedBy=sysinit.target`, without the panel) and the guard's
   unit and timer (every 30 s). The owner's "off" (disabled, masked, unit removed) is respected;
   Turn on again undoes it. The Agent's record `reach-model.json` is derived state (rebuilt when
   unreadable).
3. The first load is the panel's step four minutes after its start, never inside an update
   (`tryBackgroundServiceMutation`); entries are written before a program starts and right after a
   new site's account exists. Problems now has a line for every state and per site and port refused
   (no command built from what a site did). Words: a customer's port-25 block, the Start, hosting and
   new-site refusals, the Node.js environment's and the AI apps' failures (the server's English for
   the administrator only). The risk summary's words change; its digest does not (codes unchanged).

Still open (not in this release): on Ubuntu 24.04 a site can hold a free port of a service while it
restarts; a proxy-type site whose target is a host name is outside the table; Unix sockets; the
shared PHP service keeps the distribution's capabilities; DNS over TCP where the resolver is the
product's DNS server; slow mailbox password tries; a lowered local port range until the next write;
a failed first load waits for Try again; the lab's imprecise lines (a failed Turn on again read as
"off" at the next read, the changed-file line's "loads it", the scan line counting dropped answers,
the second-port line); account names of other sites (R4's other part); the residuals of alpha.153
to alpha.161 stay. Release sequence 161 → 162; schema stays 82 (no migration, no new settings row).
Lab check: one run on Debian 13 and Ubuntu 24.04 on 9 December 2026 on the head before the last
round (going back to alpha.161 not run); the short check of the final build ran on Debian and Ubuntu
on 10 December 2026 with no hard failure. No P0 item is
closed or advanced: the lab's reboot ran with the panel present, and no management-absent or removal
mode of the table was run (P0.5).

**alpha.163 — VPN devices reach only the internet, account backup destinations only public addresses, and site programs stay away from the cloud metadata addresses on Ubuntu and Debian 12 too (Published 11 December 2026)**
A security release on the published alpha.162, in the release PR #434 from `release/v0.1.0-alpha.163`
carrying PR #426 (`dbmanager/s1-agent`), PR #429 (`security/vpn-forward-filter`, which carries
PR #428, `security/backup-destination-addresses`) and PR #432
(`sandbox/address-block-without-bpf-framework`) with merge commits, and two joining commits on the
branch. It is closed after publication. See row 86.
1. One list of addresses that are not public, `internal/netguard` (`InternalIPv4Prefixes`, `Judge`,
   `CheckHost`, `Guard`), read by the proxy-type site's target check, by remote backup
   destinations and by the VPN's filter.
2. The VPN (PR #429): a native `PreUp` line in `/etc/wireguard/wg0.conf` (marker
   `celikpanel-vpn-filter-v1`) loads three chains in `inet celikpanel_vpn` before the interface
   exists: a device's traffic is forwarded only to public addresses of other machines out of the
   masquerade interface; device to device, IPv6, TCP 25 and the not-public list are dropped; a new
   flow to `wg0` from any account but root is dropped. On an earlier-form server the panel's step
   (about three minutes after the start, 12 attempts five minutes apart, under the background lease)
   adds the chains live in one nft transaction, then writes the line; the interface is never taken
   down. An owner-changed configuration or running table is left alone and named in Problems now with
   the line to add; a line the owner removed is never put back. The answer is kept in the existing
   settings row `vpn_forward_filter_v1`.
3. Remote backup destinations (PR #428): a destination owned by a reseller or a customer is reached
   only at a public address of another machine, judged on test and save and again in the dial (S3 and
   SFTP); one saved earlier is refused at its next run before any connection; the administrator's
   destinations are unchanged; the technical detail is the administrator's.
4. The metadata block (PR #432): site programs, Python apps, service apps, Node.js sites, a site's
   own PHP service, scheduled tasks and tool steps carry `IPAddressDeny=` for the metadata addresses
   wherever the unified cgroup hierarchy is present and no resolver of the server lies inside them
   (`AddressBlockEnforced`), no longer only where systemd has the BPF framework. The side doors step
   adds or takes out the line in place in CelikPanel's unchanged units, restarts nothing and renders tasks once again (systemd reads its files again for the units and for each site with scheduled tasks). Two notes (resolver inside, container) close
   nothing; the risk summary's digests are unchanged.
5. The database tool's first part (PR #426, D-050): the Agent can render, seal, read back, prepare
   and stop the tool's units; its build carries no program (`DBM_NOT_CARRIED`; alpha.168 is the
   first release that carries it), nothing is offered, and the return's `rollback.sh` stops the tool's units. Joined with PR #432, the tool's metadata
   block follows the program kind's own condition (`AddressBlockEnforced`), not the BPF framework.

Still open (not in this release): Ubuntu 22.04 and Debian 12 not measured; on Ubuntu 24.04 a running Node.js site and a site's own PHP service stay held to a line taken out of their unit until they are restarted; the shared PHP service,
commands run as a site's account, SSH and SFTP sessions and the tasks of sites not yet inside their
limits carry no metadata line; a kernel without the cgroup socket filter is not detected; the VPN's
documented limits (what the server offers on its public and tunnel addresses is reached as its
firewall allows; a provider's internal service on an unknown public address; a moved default route; a
filter the owner adds only to the running rules); remote backup destinations at an address that
reaches this server but is on none of its cards, a provider's private network in public space, a
network's translation prefix; an account's S3 destination behind a proxy-only server; the database
tool's open items (its real-system list items 6, 8, 10, 11, 12, 14 and 15; the port 25 gate before
the first build that carries the program; outbound connections where PostgreSQL's address rules are
not proven); the residuals of alpha.153 to alpha.162 stay. Release sequence 162 → 163; schema stays
82 (no migration, no new settings row). Lab check: the database tool's part on Debian 13 and Ubuntu
24.04 on 10 December 2026 with no hard failure; the final build was checked on Debian 13 and Ubuntu 24.04 on 11 December 2026, updated from the Updates screen, with no visitor, session or service affected; what it met is in the notes' known limits. No P0 item is closed or advanced: PR #429 and PR #426 name P0.5 and PR #432 names P0.1, and no
management-absent, removal or native update/rollback drill was run.

**The plan after alpha.145 (owner, 22 and 23 November 2026)**
The owner asked on 22 November that no risky change be pushed to his servers, and on 23 November
that the product have no known security hole and that the first beta come as soon as possible.
What follows has no promised release number or date.

- **Customer separation — REQUIRED before the first beta.** R1, the side doors (PR #348: the
  database tools and webmail under their own accounts, the unused stock PHP-FPM pool off, `at` closed
  to site accounts, scheduled-task lines made outside CelikPanel shown), R2a, one slice per site with
  plan limits and database time limits (PR #349), and R2b, a site's scheduled tasks as timers inside
  its limits (PR #353), are built and independently reviewed on their branches. They go out one by
  one, each as its own release after its independent reviews and its own lab run, each explained to
  the owner in plain words before it (he installs every update himself). R3 (one PHP service per
  site, inside the site's sandbox) is built for PHP sites created after the update, published in
  alpha.157 (PR #397, carried by the release PR #404); existing PHP sites are not moved. R4 (no reach between sites over the
  server's inside address; account names of other sites not visible): its first part, what websites
  may reach on their own server (PR #401), is published in alpha.162 (carried by the release PR #430); account names
  of other sites not visible to a site's own code are published in beta.1 (PR #466 and PR #482, carried by the
  release PR #475).
- **One list of known security gaps before the first beta (open).** The first beta ships with no
  known security gap; this list is closed or each item explained to the owner first. Each with
  where it is planned:
  - the customer-separation slices: R1 — published in alpha.147; R2a (PR #349) — published in
    alpha.148; R2b (PR #353) — published in alpha.150 (joined in the release PR #376); R3 — the
    panel and the Agent read and accept a site whose PHP runs in a service of its own, published in
    alpha.155 (PR #395, joined in the release PR #396; it sets up no such service); every PHP site
    created after the update in a PHP service of its own, inside its limits, published in
    alpha.157 (PR #397, carried by the release PR #404); PHP sites that exist before that update are not moved — open; R4 —
    what websites may reach on their own server (PR #401) — published in alpha.162 (carried by the release PR #430); account names of
    other sites not visible to a site's own code — published in beta.1 (PR #466 and PR #482, carried by the release PR #475;
    what remains is in its notes' known limits);
  - a site's account named like a PostgreSQL user of the server (another customer's, or
    CelikPanel's own account), which PostgreSQL's local `peer` rule lets in without a password —
    refused for new sites, new database users and database moves, existing pairs listed in Problems
    now, published in alpha.158 (PR #403, carried by the release PR #409); existing pairs are
    not renamed, and accounts outside `/etc/passwd` are not compared — open;
  - the copy of a PostgreSQL database to another cluster, which read and loaded the database with
    the rights of PostgreSQL's administrator — closed by closing the copy, published in
    alpha.158 (PR #411, carried by the release PR #409): the panel and the Agent refuse it before
    anything is read, and a move made earlier is finished without counting rows. This does not
    close the line below: moving a database with its owners' rights is not built;
  - existing sites inside their limits only after the administrator's press (no site was, on a
    server where nobody pressed) — published in alpha.150 (D-048: every site by itself);
  - the database ports without their address filter for up to 30 seconds at boot, or the server
    left half-started, because the remote database filter's guard timer closed a boot ordering
    cycle on cloud images — published in alpha.151 (PR #378, joined in the release PR #379);
  - the panel's agent changing a database administrator account, handing a removed user's objects to
    an administrator owner or to the panel's own database account, or dropping a system database on the
    panel's word — published in alpha.149
    (PR #370, joined into the release PR);
  - sign-in cookies a website on another host name under the same domain could set, shadow or
    replace; the operator's sign-in left in the browser after "Log in as" and "Sign out" (or the
    session ending any other way); the panel's sign-in passed to the database tools — published in
    alpha.148 (PR #368, merged into PR #349);
  - the cookie alone is not enough: a sign-in bound to more than its cookie, so that a service on the
    panel's own host name (any port) cannot use or replace it — a planted or replaced cookie refused
    for pages, published in alpha.152 (PR #381, joined in the release PR #382); the proof required, so
    that a cookie such a service read is useless alone, published in alpha.154 (PR #386, joined in
    the release PR #391); such a service can still sign the person out and reach an open tool from the
    person's own network address (the residuals in the alpha.154 notes) — open;
  - the database tools on an origin of their own — on their own port of the panel's host name (1924;
    the owner's decision of 24 November 2026), no tool content on the panel's origin and the tools'
    cookies kept in the panel, published in alpha.153 (PR #383, joined in the release PR #385); the
    idle setting holding against an open tool window, published in alpha.155 (PR #392, joined in the
    release PR #396); they
    still share the panel's host name (the residuals in the alpha.153 and alpha.155 notes: a script
    on a tool's page, or such a service with both cookies from the person's own network address,
    can keep that panel session alive while a tool is open) — open; the tools' local server on
    `127.0.0.1:8306` answers only the panel's key once the side doors step has run after a start,
    published in alpha.156 (PR #393, carried by the release PR #400); a process of the web server's
    account can still talk FastCGI to the tools' PHP directly (the residuals in the alpha.156 notes) — open;
  - the PostgreSQL server move with its owners' rights — lane open, not scheduled (since
    alpha.158 the panel makes no copy to another cluster; the server's administrator
    moves a database on the server);
  - mail lookup files readable by other accounts — not scheduled;
  - the backup destination test (reaching a destination on someone's behalf) — a reseller's or
    customer's destination reached only at a public address of another machine, published in
    alpha.163 (PR #428, carried by the release PR #434); the limits in the alpha.163 notes stay open;
  - VPN peers sharing one network — a device's traffic forwarded only to public addresses of other
    machines, device to device refused, published in alpha.163 (PR #429, carried by the release PR
    #434); the VPN's limits in the alpha.163 notes stay open;
  - site programs without the cloud metadata block where systemd has no BPF framework (Ubuntu 22.04,
    Ubuntu 24.04, Debian 12) — published in alpha.163 (PR #432, carried by the release PR #434);
    Ubuntu 22.04 and Debian 12 not measured;
  - old MariaDB wildcard rights — not scheduled;
  - the runtimes folder — not scheduled;
  - password guessing over the inside sending address and webmail's local door (no limit keyed to a
    client address sees it) — not scheduled;
  - programs still on the shared web account reading traffic logs — planned in R1/R2a.
- **The PostgreSQL server move — lane open.** Moving a database to another PostgreSQL cluster with
  its owners' rights (security series item 6 below, its acceptance list open).
- **Licence stage 1 and the new site — waiting for the owner.** Licence stage 1 (PR #327): a lapsed
  or unverifiable licence never blocks a security action or another server's work, with expiry
  warnings (D-047); it waits for the owner's lab decision. The new celikpanel.net site (PR #333)
  waits for the owner's word to publish it.
- **Open: changes that still run on the browser's request.** Besides the four routes alpha.144
  detaches, other panel changes still pass the browser's request into the Agent's work: if the page
  is left while the server works, the change can finish on the server without the panel's record, or
  only its answer is lost (scheduled tasks, mail forwarders and the catch-all, a mailbox's password,
  size limit and deletion, DKIM, a site's SSL and PHP settings, file access, DNS setup and DNSSEC,
  the VPN, deleting a backup, catalogue applications, a database import and others). The list, by
  handler and with what is left behind, is in PR #355 ("6c"); each is to run to its own limit, once
  per request identity (D-029).
- **Decided, planned, not built (owner, 22 November 2026): names under a server's own domain.** A
  server may give customers names under its own domain only by the administrator's explicit grant.

**Carried over (no release assigned)**
1. A lab run on a server whose PostgreSQL templates are SQL_ASCII (initialised with the C
   locale, as the owner's Ubuntu 24.04 server): a UTF-8 database created through the page, the
   warning on a SQL_ASCII database's card, and Copy to UTF-8 with its stop on a byte that is not
   UTF-8. The alpha.141 lab's servers had UTF-8 clusters only, so these ran only on private
   database servers in the tests (alpha.141 lab).
2. A sign of where a remote backup came from: the panel marks the packages it made, and a restore
   says when a package was not made by this panel; never a gate, a package must stay restorable
   without the panel (alpha.141 review).
3. The Python service-app path that no catalogue app uses since Open WebUI's withdrawal is removed
   in a later cleanup (owner, 20 November 2026).
4. PostgreSQL: an optional sorting language when a database is created, and an in-place "convert
   to UTF-8" for a database that is not (alpha.141).
5. Database and database-user names that do not carry the domain's name (alpha.141 review).
6. PostgreSQL: after a restore, the users the panel added to the database get their rights back on
   the objects the restore made again; today they are left without them, as before alpha.141
   (alpha.141 review).
7. MariaDB events are included in a backup's database dump (alpha.141 review).
8. What the alpha.140 lab did not reach on the AI apps: a domain that holds both a program and an
   AI app (both cards; deploy refused while the app is installed; removing one of the two), and the
   customer's line "the administrator installs Node.js" while n8n is offered but Node.js 24 is
   missing. n8n (Debian 13) installed along the screen's path in that lab.
9. One more place mixes two clocks: `cmd/panel/database_remote_start.go:42` passes the real time
   to `panelUpdateRecentlyAdmitted`, whose stored admission time comes from the injectable
   update clock (`panelUpdateNow`); no test reaches it with a pinned date yet (found while fixing
   the disk-usage clock, PR #328).
10. The test of PostgreSQL leftovers pins its clock to 8 November 2026 and compares it with a
   just-written file's real time (`cmd/agent/pg_leftovers_test.go:51`); harmless while the
   machine's clock is later than 9 October 2026, but it should not depend on the date.
11. A live "waiting for …" state of the update's server-check step while the update waits for the
   package manager or another operation. Today the updater's own lines are not kept anywhere the
   owner can read (the Agent keeps only a failure's last line); it needs a way for the updater to
   tell the panel what it waits for (alpha.137 lab; seen again in lab run 2).
12. The component removal window's "Kaldır" can be pressed while it still says "…okunuyor…" and
   then does nothing.
13. A recovery checker that cannot be started (for example, its file cannot be executed) is
   reported as "unsupported protocol"; the report names what really happened.
14. The panel's background workers (automatic DKIM, the holding loop) are stopped and waited for
   before the database is closed at shutdown (today they leave harmless "database is closed"
   log lines).
15. An automatic DKIM record left "unknown" by a stop is resumed at the next start (today only the
   card's "Try again" does it).
16. If the panel dies between removing a held item's record and writing its audit row, that one
   audit row can be missing; it is written in the same step.
17. Out-of-step copies of CelikPanel's engine account repaired automatically.
18. After a deletion that kept a user's accounts, the refusal to create a same-named database
   says what frees the name, in the reader's language.
19. PostgreSQL: a user added to another database also gets rights on the tables the database's
   own user owns.
20. Removing an added user no longer says "removed" while its account stays.
21. Database sizes in the Databases list, read in one call for the whole list.
22. What earlier releases' domain deletions left besides mail and backups: the site's logs, an
   orphaned crontab, the certificate check folder, and databases and users on the engines that
   no list shows.
23. The alpha.135 lab's defects: an open Domains tab follows a deletion made elsewhere; a held
   folder replaced by a link stays listed while the link is there; a removal that fails part-way
   does not leave a half-removed folder; no "Working on the server…" line under "Completed"
   after "Keep 30 days"; the home activity feed names held items in words; the rights paragraph
   of a domain deletion's result becomes one line with the rest under closed details, and the
   holding list's folder paths start closed.
24. Earlier releases could leave one inert copy of the recovery kit in a hidden
   `.promote-*` folder under `/usr/libexec/celikpanel/recovery-runtimes/v1/` at each retry of
   the same version after a stop of the kit's preparation (alpha.137 no longer does); nothing
   removes those already there (alpha.137 review).
25. The refusal "the host package manager or mutation lock is busy" is said to the owner as
   "another server operation is still running"; it names the package manager or the lock
   (alpha.137 review).
26. After the "preparation unconfirmed" stop, the attempt unit's `OnFailure=` starts release
   recovery, which completes the recovery kit's switch by itself once the package lock is free
   and then logs "The selected recovery entry could not be verified … runtime_changed" and is
   marked failed until its next timer run, while `runtime-status` had just said the old launcher
   cannot finish this transition by itself; say what happened and do not fail (alpha.137 lab 2).
27. A browser that still holds an unclosed notice of an older stopped update shows that older
   attempt on the update card instead of the newest one (and not its command); the newest
   attempt is shown (alpha.137 lab 2).
28. The mailbox connection window says, where the server offers it, that many mail programs find
   these settings by themselves from the mail address (automatic setup) (alpha.138 mail lane).
29. The server's own English refusals behind a site type change or a domain deletion name "the
   Programs section" instead of "the Programs tab" and "the AI & automation tab"; the page's own
   words already do (alpha.138).
30. The user guide's pages and the account pages restyled to match the new celikpanel.net site.
31. Roundcube's page shows the English line "-- No entries --" under the log on a Turkish page; it is
   said in the reader's language (alpha.139 lab).
32. Installing Roundcube where mail is missing is refused with internal role names ("smtp-server,
   imap-server"); it names Postfix and Dovecot and offers to install them (alpha.139 lab).
33. Server setup's summary on a server whose pair is already joined lists "the joining server has not
   connected yet" among what will not be touched; find out why and say what is true (alpha.139 lab).
34. Going through server setup's steps with unchanged answers writes one `server.setup.draft` row in
   the activity list per step (15 on the way to one summary); an unchanged answer writes none
   (alpha.139 lab).
35. A Node.js release installed from Components is checked against the official SHASUMS256.txt,
   fetched over HTTPS, but the PGP signature of that file (SHASUMS256.txt.asc) is not checked. Check
   it against the Node.js release keys kept in CelikPanel, with a plan for when those keys change
   (runtime proposal of 20 November 2026).
36. The undo steps of a create that did not finish still drop by name what that request had just
   made (the domain database's record step, site copy, the application catalogue, WordPress, the
   database tools' copy); bind them to the identity as the deletion is (alpha.140 review).
37. When a database deletion meets a database of the same name made meanwhile, or one it cannot tell
   apart from the one asked for, the panel has no way of its own to finish the entry: the
   administrator removes or renames that database on the server, then Delete finishes. Offer a
   way to keep that database and close the entry (alpha.140 review).
38. An AI or automation app's install checks the free disk (and memory) it needs before it starts,
   and a running install can be stopped from the page (for the apps that remain). In the alpha.140
   lab Open WebUI's install took a 23 GB disk to 96 % (about 15 GB at the peak), and the card
   offered no way to stop it (alpha.140 lab).
39. The Python repair's confirmation names the packages it adds (python3-venv, python3.12-venv);
   today it says nothing else needs confirming (alpha.140 lab).
40. After a deletion whose answer was lost, the "a database of this name was made after the
   deletion" sentence says its users "were left as they are", although on MariaDB the user had
   already been removed by the first press while the panel still listed it; say what is true per
   user (alpha.140 lab).
41. During a domain deletion the database step reads "there was no database to process" for about 9 seconds
   while the databases are being deleted (the end result is right) (alpha.140 lab; seen again in the
   alpha.141 lab).
42. The "a database of this name was made after the deletion" state is a decision for the
   administrator, not an error; it is not shown in the red error colour (alpha.140 lab).
43. `GET /api/v1/service/operation` still returns an older, failed generic Node.js install as the
   latest operation (alpha.140 lab).
44. The certificate confirmation names "Let's Encrypt" whatever certificate authority the server is
   set to use; it names the configured one (alpha.140 lab).
45. A restore refused because the file held a client command or a statement beyond the database
   owner's rights reads on the page as a general failure ("the restore did not succeed, the safety
   backup is in the local list"); the page says why, as the operation's stored detail does
   (alpha.141 lab).
46. Every restore from a remote destination leaves the downloaded package in the site's local backup
   list, and a later restore of a package with the same name is refused ("a different backup with
   this name already exists") until that local copy is deleted; the downloaded copy is not left
   behind, or the restore uses it (alpha.141 lab).
47. The refusal for a database password the server does not accept shows a technical line in English
   under the Turkish sentence; it is said in the reader's language (alpha.141 lab).
48. A site's Backups section says "what this site's backup will contain could not be read" (before and
   after the alpha.141 update); find out why and say what is true (alpha.141 lab).
49. Removing PostgreSQL from Components on Ubuntu 24.04 took a second press: after the first press of
   Remove the window stayed open and PostgreSQL stayed installed (alpha.141 lab).
50. The web server's group still reads every site's folder; one group per site (alpha.142 lane S3).
51. Site accounts named by id rather than by the domain name (alpha.142 lanes S2 and S3).
52. PHP and scheduled tasks inside the site sandbox, with per-account limits (S4).
53. Postfix's address maps readable only by the mail services (alpha.142 lane S3).
54. On Arch Linux, mail sent with a mailbox login is still signed for any hosted domain its "From"
    line names, as its OpenDKIM package has no `SenderMacro`; another way to tie signing to the
    login there (alpha.143 lane S3b). Problems now says so there and never advises the option
    (alpha.143 review).
55. Whether a customer's domain under a server name or an administrator's name, and the subdomains
    made inside it, stay listed in Problems now as meeting the server's names: the owner's decision
    (alpha.143 lab corrections).

**Security series (owner, 20 November 2026: only the administrator has root; every account in its own sandbox)**
1. SQL from a file runs with the database owner's rights; the administrator's PostgreSQL sessions
   start with a fixed search path (S1, alpha.141).
2. Names, system accounts and ports: no account takes another account's or the server's names,
   account or ports (S2, alpha.142).
3. Files and web: links, per-site file modes and customer directives keep each account's files to
   that account (S3 parts 1-2, alpha.142).
4. Mail: each account's mail kept to that account; signing only for the sender's own domain is in
   alpha.143 (S3b; on Arch Linux, whose OpenDKIM cannot do it, still open).
5. Limits: per-account limits on processes, memory, disk and database use (S4, open; slices R1,
   R2a and R2b built and reviewed on their branches, waiting for the owner's approval, none
   scheduled; R3 and R4 not built).
6. Moving a database to another PostgreSQL cluster loads the copy with its owners' rights (open;
   lane `security/s1b-pg-leftovers`, taken out of the alpha.143 candidate on 21 November 2026 after
   the independent review; its change is kept as a patch for the lane that takes it up). Up to
   alpha.157 a move ran customers' database code with the administrator's rights; only the
   administrator could start one (alpha.141's known limit). In alpha.158 (published) the copy is
   closed (PR #411): the panel makes no copy to another cluster, and the server's administrator
   moves a database on the server. The item stays open; its acceptance applies before the panel
   copies a database to another cluster again. Acceptance, from the review's findings, all open:
   (1) no table or domain constraint, nor anything else restored after the rows, runs a customer's
   code with the administrator's rights; (2) the loading role never holds more than one owner's
   membership at once, cannot be changed, kept or reused by customer code, and a role that cannot be
   dropped is left without login, password or memberships; (3) foreign-key validation through a
   customer's implicit cast does not run as the administrator (a lab case first); (8) a source whose
   database rights are PostgreSQL's default keeps them on the copy, and every refusal comes before
   anything is written on the target; (10) the loading role's password never reaches the server in
   plain text; (11) a role that is an administrator on the target but not on the source is refused;
   (12) the target's minimum versions include the fix of CVE-2023-39417.

Standing rule of the series (21 November 2026): every security lane is reviewed independently before
it is folded into a release. Decided after four reviews (sandbox R1 and R2a, the alpha.143 mail
signing and PostgreSQL lanes) each found defects that the tests and CI had passed.

The design releases that follow, in the approved order (owner, 12 November 2026). Each redesigns
the insides of its sections from the approved drawings; small releases, published when ready, with no
release number promised.

**Design release 1 — Overview, the domain list and the customer's home**
The domain's Overview, the domain list and the customer's home page as drawn, with the summary
and health facts each needs read in one request rather than one per row.

**Design release 2 — Mail**
The Mail section as drawn.

**Design release 3 — Databases section**
A domain's Databases section as drawn; connections from outside are prepared when the
administrator turns them on at the server switch, with one confirmed restart there; the clearer
PostgreSQL settings (effective values, CelikPanel's lines marked).

**Design release 4 — Domain & DNS, Security**
Record editing and the Domain & DNS section as drawn; the Security section (certificate,
protected folders, malware scan) as drawn.

**Design release 5 — Site and Files**
The Site and Files sections as drawn.

**Design release 6 — Backups and Advanced**
The Backups and Advanced sections as drawn, with the server-settings moves they need.

**Design release 7 — Administrator, reseller and account pages**
The pages of the second approved proposal (owner, 12 November 2026).

Also carried from the earlier alpha.132 plan, placed in the release whose screens they touch:
Store catalogue management, the reason a permission is missing, a licence-service outage named
as such.

**After the design releases — Application limits and hardening**
1. Memory and CPU limits for Node.js, Python and service applications,
   within the plan's ceilings.
2. Limit hints from real use (a site that keeps hitting a limit is reported
   to the administrator).
3. Symlink hardening and per-site `open_basedir` as server defaults, first
   tried in the lab with the catalogue's applications.
4. The update's last database check still copies the live database; the
   safer design (docs/UPDATE-LATE-DATABASE-PROOF.md) is built, or stays open
   with its reason.

**Later candidates (ordered by demand):** a dedicated IP address per site
(changing one site's address changes the default of every site on that
address, so tests first), HTTP/3, a web application firewall (depends on the
owner's decision), one-click WordPress administrator sign-in, a customer's
secondary DNS zone, remote database servers, search in long lists.

### PostgreSQL management tool (a separate product)

The owner's request of 7 November 2026: a strong management tool made for
PostgreSQL. General tools (Adminer, phpPgAdmin) handle PostgreSQL's roles,
schemas, extensions and performance tools poorly; pgAdmin's web edition is
heavy and is not among Debian's and Ubuntu's official packages.

- **Shape:** a separate program with its own releases; it works without
  CelikPanel. It joins CelikPanel as a component installed from Components
  and opens inside the panel. It is not a plug-in marketplace: we write and
  sign the tool.
- **Language:** Go (the same build, signing and test setup as the panel and
  the agent; the `pgx` driver). Rust is discussed again only if work inside
  PostgreSQL's wire protocol is ever needed.
- **Security:** a customer connects only as their own database user, never
  with administrator rights; every query has a time and result limit; every
  change is logged.
- **Phase 0:** a design document; no code before it is discussed with the
  owner.
- **Phase 1 (operations):** roles and privileges, schemas, extensions from an
  allowed list, size and bloat, vacuum, the slowest queries, seeing and
  ending open connections.
- **Phase 2 (data):** browsing tables, writing queries, query plans.
- **Split of work:** server settings (for both engines) and creating
  databases and users stay in the panel; the inside of a database is the
  tool's. For MariaDB, phpMyAdmin, which has official packages, is enough.
- **Timing:** the design document after alpha.129; the coding date is
  discussed with the document.

### What must be finished before the beta

The state today of the "v0.6 – v0.9 — Beta Program" section below:

| Work | State |
|---|---|
| User guide (in the panel and on celikpanel.net) | Exists (alpha.119) |
| API documentation (OpenAPI) | Missing |
| Support policy (which release is supported for how long) | Missing |
| Personal data: account data export and a deletion report | Missing |
| Licence and business model decision, pricing principle | Decided (owner, 14 November 2026, D-047): 99 USD per server per year, nothing counted, one edition; grace and a protection state instead of a lock; free during the beta. [Design](docs/LICENCE-SUBSCRIPTION-DESIGN.md) |
| Licence stage 1: security actions and the server pair never blocked by a licence state; expiry warnings 30, 7 and 1 day before | Designed |
| Licence stage 2: 30 days of grace, the protection state, a 30-day offline window (signed licence file v2 beside v1) | Designed |
| Licence stage 3: membership service orders, renewals, refunds, reminders and operator tool, with a fake payment provider | Designed |
| Licence stage 4: the real payment provider, in test mode during the beta | Waits for the provider choice |
| Licence stage 5: licence texts and terms; first year free and the founder price for beta participants at 1.0 | Designed; founder price waits for the owner |
| "Why CelikPanel" document | Missing |
| Light branding (panel name, logo, colour) | Missing |
| Self sign-up (off by default, with an abuse brake) | Missing |
| Quick search (Ctrl+K, navigation only) | Missing |
| First administrator created in the browser | Today the install command asks for the password in the terminal; whether this is needed will be discussed |
| Review of the named limits in the resilience contract | Before the beta announcement |
| At least three outside operators, at least one month with real sites | The beta itself |

The exit criteria for the beta are the ones written in that section; if one
changes, it changes with its reason.

### Waiting for the owner's decision

1. **Wildcard certificate** (`*.domain`): a design note,
   [docs/WILDCARD-CERTIFICATE-DESIGN.md](docs/WILDCARD-CERTIFICATE-DESIGN.md)
   (on PowerDNS only, validated through DNS; on BIND a clear refusal).
2. **Web application firewall (ModSecurity):** Arch has no official package,
   Ubuntu has it only in its community repository. Options: offer it only
   where an official package exists, or not build it.
3. **Licences (D-047 decided the model):** still open are the payment provider
   (a merchant of record abroad; iyzico or PayTR in Turkey later; after the
   accountant's answer) and the founder price; the design's questions for the
   owner are in [its section k](docs/LICENCE-SUBSCRIPTION-DESIGN.md#k-open-questions-for-the-owner).
4. **PostgreSQL tool:** open source or not, and a separate repository or not.
5. **Beta:** when, and with which operators.

### Deliberately not built (unchanged)

A Docker layer, a plug-in marketplace, an in-panel terminal, telemetry and
full visitor analytics; the reasons are in "Deliberate Non-Goals" below.
Also plain FTP (TLS only since alpha.117), mail passwords stored in a
reversible form and, by the owner's decision of 4 November 2026, mail
sending without a password.

### Horizon (after 1.0)

A server cluster (the owner's request of 31 October 2026): one brand domain
and many servers; it does not start before the two-server pair is proven on
the owner's servers. Details in "Post-1.0 — horizon" below.

---

## Where We Are — September 26, 2026

**Current priority: finish D-025 architectural resilience before expanding the product.**
This review covers the local source through `f253d318` and the retained acceptance
reports. It is not a new inspection of Frankfurt/Boston, a published release, or
proof that these changes are installed. P0.1–P0.5 are all **partial**; none is closed.
The constitutional requirements and their identifiers remain unchanged.

### Evidence and remaining work

| Existing item | Implemented or demonstrated within a stated scope | Still required for closure |
|---|---|---|
| P0.1 — Native update/rollback | Real old-release restoration on Arch/Debian; genuine Alpha64 schema38 data used in later migration and recovery trials. [Evidence](deploy/e2e/release-recovery/ISOLATED-DATABASE.md). | Complete the supported update/fault/workload matrix and production-signed candidate admission; a successful selected checkpoint is not whole-update acceptance. |
| P0.2 — Access and truthful status | Independent authenticated recovery/status entrypoint; selected CLI, HTTP and browser terminal results agree. Native boot-wait retries retain the same operation. [Evidence](deploy/e2e/release-recovery/BOUND-WORKER.md). | Native waiting/error/reconnect cases, preservation of known failures, browser access during waits and the owner-initiated update path with production trust. |
| P0.3 — Independent recovery | Separately retained recovery code/data, isolated DB migration and atomic publication; selected cuts during rollback and reboot recover automatically with cut-time rows preserved. [Two-fault evidence](deploy/e2e/release-recovery/NATIVE-EXCHANGE-RECOVERY.md). | Remaining checkpoints, incomplete capture, metadata transitions, old-version compatibility and safe cleanup. Eventual recovery is not uninterrupted service or power-loss durability. |
| P0.4 — Shared DNS/TLS contracts | DNS acquisition/publication roles separated; shared TLS and DNS readers; independent DNS observation and selected Agent-mediated fault recovery. [Contract](docs/DNS-ENGINE-ARTIFACT.md). | Supported **Agent-independent DNS inverse execution**, native interruption/owner-edit acceptance, complete producer/restore transitions, and peer deletion proof when no authoritative parent is available. Dormant inverse code and read-only observation do not close this gap. |
| P0.5 — Native service independence | Scoped firewall/mail renewal and enrollment recovery; standalone PowerDNS and BIND/BIND pair serving after management-absent or management-disabled reboot, as specified in each report. [Mail evidence](deploy/e2e/release-recovery/MAIL-ENROLLMENT-MANAGEMENT-ABSENT-BE.json); [DNS evidence](deploy/e2e/dns-kill-matrix/NATIVE-BIND-PAIR-TARGET-STAGED-20260926.md). | Cross-engine DNS pair combinations, full setup/enrollment and old-application compatibility, and web/DB/mail/cron/renewal/firewall checks under every claimed management-absence/removal mode. Disabled management is not full removal. |

The detailed [acceptance register](docs/RESILIENCE-CONTRACT.md) retains failed
attempts and exact boundaries. New evidence updates an existing P0 item; it does
not create a replacement architecture plan.

### Release state — October 10, 2026

This subsection records where the releases stand (written on 2026-10-10; the
entry for v0.1.0-alpha.83 was added on 2026-10-11 as a candidate, amended
for its publication the same day, and amended again on 2026-10-12 for the read
of the installed servers and the owner's report; the entry for
v0.1.0-alpha.84 was added on 2026-10-13 as a candidate, amended for its
publication the same day, and amended again that day for the read of the
installed servers and the owner's report; the entry for
v0.1.0-alpha.85 was added on 2026-10-15 as a candidate and amended for its
publication the same day; the entry for v0.1.0-alpha.86 was added on
2026-10-15 as a candidate and amended the same day for the native records
set17 and set17b and for its publication; the entry for v0.1.0-alpha.87 was
added on 2026-10-16 as a candidate and amended the same day for its
publication; the entry for v0.1.0-alpha.88 was added on 2026-10-16 as a
candidate and amended the same day for its publication; the entry for
v0.1.0-alpha.89 was added on 2026-10-16 as a candidate and amended the same day
for its publication and the owner's report of both updates; the entry for
v0.1.0-alpha.90 was added on 2026-10-16 as a candidate and amended the same day
for its publication and the owner's report of the update; the entry for
v0.1.0-alpha.91 was added on 2026-10-16 as a candidate and amended the same day
(tagged, deliberately not on the download portal); the entry for
v0.1.0-alpha.92 was added on 2026-10-16 as a candidate and amended the same day
for its publication and the owner's report of the update; the entry for
v0.1.0-alpha.93 was added on 2026-10-16 as a candidate and amended the same day
for its publication; the entry for
v0.1.0-alpha.94 was added on 2026-10-17 as a candidate and amended the same day
for its publication; the entry for
v0.1.0-alpha.95 was added on 2026-10-17 as a candidate and amended the same day
for its publication and the owner's report of the alpha.94 screens; the entry for
v0.1.0-alpha.96 was added on 2026-10-17 as a candidate and amended the same day
for its publication and the owner's report of the alpha.95 update; the entry for
v0.1.0-alpha.97 was added on 2026-10-21 as a candidate and amended the same day
for its publication and the owner's observations; the entry for
v0.1.0-alpha.98 was added on 2026-10-22 as a candidate and amended the same day
for its publication and the new commit identity, and again for the owner's report
of the update; the entry for v0.1.0-alpha.99 was added on 2026-10-22 as a
candidate and amended the same day for its publication; the entry for
v0.1.0-alpha.100 was added on 2026-10-22 as a candidate and amended the same day
for its publication; the entry for v0.1.0-alpha.101 was added on 2026-10-23 as a
candidate and amended on 2026-10-23 for its publication; the entry for
v0.1.0-alpha.102 was added on 2026-10-23 as a candidate and amended on
2026-10-23 for its publication; the entry for v0.1.0-alpha.103 was added on
2026-10-23 as a candidate and amended on
2026-10-23 for its publication; the entry for v0.1.0-alpha.104 was added on
2026-10-23 as a candidate and amended on 2026-10-23 for its publication; the entry
for v0.1.0-alpha.105 was added on 2026-10-24 as a candidate and amended on
2026-10-24 for its publication; the entry for v0.1.0-alpha.106 was added on
2026-10-24 as a candidate and amended on 2026-10-24 for its publication; the
entry for v0.1.0-alpha.107 was added on 2026-10-24 as a candidate and amended on
2026-10-24 for its publication; the entry for v0.1.0-alpha.108 was added on
2026-10-25 as a candidate; the entry for v0.1.0-alpha.109 was added on
2026-10-26 as a candidate; the entry for v0.1.0-alpha.110 was added on
2026-10-26 as a candidate; the entry for v0.1.0-alpha.111 was added on
2026-10-29 as a candidate). It changes no
P0 status: P0.1–P0.5 are all still **partial**, and every open acceptance item
above and below stays open.

- **v0.1.0-alpha.81 is published.** The tag `v0.1.0-alpha.81` is at `a0beb726`
  (2026-10-04), which is the head of the published `main`. Reported by the
  owner, and not recorded in a file here: the publication steps (the merge of
  pull request #204, the tag, the portal publication), the verification of the
  six signed assets, and that on 2026-10-08 the owner updated the two installed
  panels (one Ubuntu 24.04, one Debian 13) from the panel's own update screen.
  The repository holds no evidence file for those installed servers, so this
  is the owner's report, not a measurement, and it is not used as acceptance
  evidence for any item here.
- **v0.1.0-alpha.82 is published, 2026-10-10.** Owner
  decisions of 2026-10-10 (clock date), three: the number is v0.1.0-alpha.82;
  the final code is installed fresh and measured before publication (done, the
  sixth run below); and the Panel's `Strict-Transport-Security` header is
  limited to the Panel's own host name and enters this release
  ([D-030](docs/DECISIONS.md), `72b879eea`). The owner's own test was the
  update of the two installed servers, which the owner started from the
  panel's update screen; no disposable server was used for it. The release
  was the branch `fix/setup-handover-guidance`, pull request #205: 37
  commits after `a0beb726` when the candidate entry was written (head
  `85aa05272`). The last
  commit that changes a file under `cmd/`, `internal/` or `web/` is
  `72b879eea`; the commits after it add test harness, evidence, documents and
  the release-sequence preparation
  ([release notes](docs/RELEASE-NOTES-v0.1.0-alpha.82.md), whose "Publication
  record" holds the details below). It contains:
  screens that show "checking" or "could not be checked" instead of a negative
  statement they do not know; settings writes that carry the version of what
  they were built from and are refused when it is stale (mail policy, backup
  schedule, scheduled tasks, configuration files, catch-all); reloads and
  service actions answered by what the service shows afterwards; one identity
  per state-changing request on eight routes, so that a repeated request is
  answered and not run again ([D-029](docs/DECISIONS.md)); corrections to the
  cPanel import, certificate requests and PHP sites on Arch; and one rule for
  values read from `postconf`, which corrects a mail certificate defect that
  is also in the published v0.1.0-alpha.81.
  - *Measured on disposable guests, 2026-10-08 and 2026-10-09 (Debian 13,
    Ubuntu 24.04, Arch; one sequence per cell unless the record gives a
    number):* the settings writes on real cron, Postfix, PostgreSQL and MariaDB
    ([first run](deploy/e2e/release-recovery/evidence/set1-20261010/README.md));
    the corrections that run led to, the service actions and the request
    identity
    ([second run](deploy/e2e/release-recovery/evidence/set2-20261011/README.md));
    the second round of corrections and the owner-started update from the
    published v0.1.0-alpha.81, ten cells, all reaching their expected end
    ([third run](deploy/e2e/release-recovery/evidence/set3-20261012/README.md));
    the last corrections on fresh guests at `557b554eb`: a PHP site created,
    run and deleted on all three platforms, Arch included, a site created by
    the published v0.1.0-alpha.81 answering ten requests identically across
    the update on Debian 13 and Ubuntu 24.04, and one failed check, the note
    after a Postfix stop on Ubuntu 24.04
    ([fourth run](deploy/e2e/release-recovery/evidence/set4-20261009/README.md));
    the cause of that failure and its correction, four stops each on fresh
    Ubuntu 24.04 and Debian 13 guests
    ([follow-up](deploy/e2e/release-recovery/evidence/set4b-20261009/README.md)).
    The names of the first three directories carry later dates than the days
    the runs were made. The guests are not network-isolated: they run on QEMU
    user networking with outbound NAT. What is established is name pinning for
    the release origin in every cell and for the Let's Encrypt names in some
    cells (which, and when in the cell, the release notes say), a license step
    answered by the test build, and no installed server's name or address in
    the raw records. The guests' traffic was not recorded.
  - *Measured as a reading only:* what the real `postconf` prints when
    `main.cf` makes it warn, and what the old rollback command does with the
    text the old code kept
    ([reading](deploy/e2e/release-recovery/evidence/set4c-20261009/README.md);
    Postfix 3.10.13, a private configuration directory on a development guest).
    The correction built on it (`67b62cc0f`) has component tests only: a mail
    TLS change, its rollback and a certificate publication with such a file
    were not run.
  - *Measured at `67b62cc0f`, 2026-10-09:* the update matrix again, the same
    ten cells as the third run, each once
    ([fifth run](deploy/e2e/release-recovery/evidence/set5-20261009/README.md)).
    That code differs from the final code only in the header rule of
    `72b879eea` (one line of code, its comment and its test).
    All ten reached the end the third run measured at `cfa329676`, with the
    same verdict for every step, the same outcome and the same compared facts:
    update verified on Debian 13, Ubuntu 24.04 and Arch; automatic return to
    the published v0.1.0-alpha.81 on all three; return after a failed start
    check (Debian 13); owner continuation (Debian 13, Ubuntu 24.04); management
    off across a reboot (Debian 13). A site created by v0.1.0-alpha.81 answered
    ten requests identically across the update (Debian 13, Ubuntu 24.04), and
    one Postfix stop per platform on the updated server answered with the note.
    The guests' disks were in memory in this run, so its durations are not
    comparable with earlier runs; the host logged modern standby for most of
    it while the samplers show no pause.
  - *Measured on the final code (`72b879eea`), 2026-10-09 21:46–23:21 UTC
    (2026-10-10 local time), the sixth native record:* the code installed
    fresh on Arch, Debian 13 and Ubuntu 24.04 with the checks of the fourth
    run and its follow-up (PHP site, import with its three lists, absolute
    archive entry, refused site, reload of stopped services; the Postfix stop
    note on Debian 13 and Ubuntu 24.04, not on Arch); the Panel's header read
    on the guest from the running Panel in 14 readings of eleven HTTPS
    answers each, exactly `max-age=31536000` on every answer read from this
    code and `max-age=31536000; includeSubDomains` on every answer of the
    published v0.1.0-alpha.81 before each update, and `400` without the
    header for plain HTTP to the Panel's port; and one verified update from
    the published v0.1.0-alpha.81 per platform
    ([sixth run](deploy/e2e/release-recovery/evidence/set6-20261009/README.md)).
    One harness rule failed in the first Arch cell and passed when the cell
    was run again; no product check failed. Not measured: a fresh install of
    an archive labelled v0.1.0-alpha.82, anything in a browser, the header on
    a Panel with its managed certificate, the guests' traffic.
  - *Publication, 2026-10-10 (UTC unless noted).* The owner merged pull
    request #205 into `main` as the squash commit `2a0af8866` (merged 07:15,
    read from the repository host), created the annotated tag
    `v0.1.0-alpha.82` on it (08:01) and pushed it; the repository variable
    `CELIKPANEL_RELEASE_SEQUENCE` had been set to 82 by the owner before the
    merge (owner-reported). The tag's CI run completed with 22 of 22 jobs
    successful (08:01 to 08:21, read from the repository host) and published
    exactly six assets: the generic archive and its checksum, the linux/amd64
    archive and its checksum, the signed manifest v2 and its signature.
    Platform archive SHA-256
    `a37671064f2ea0b08fd5e0e25c14218bb8b005067855bf9c13af2fc653ffe4bc`,
    65,894,979 bytes, sequence 82 (size and digest read from the repository
    host); that host lists the release as published at 08:21:32. The portal's
    `published_at` field, 07:15:10, is the commit's time. The six assets were
    verified on a private clone of the tag (reported by the release preparer,
    not recorded in a file here): checksums, generic archive byte-identical
    to the platform archive, `release.commit` and `release.tree` equal to the
    tag, bootstrap members equal to the tag's, both release guards pass, the
    manifest signature verifies with the tracked public key, no
    acceptance-licence build tag in the binaries. The download portal was
    assembled in pre-signed mode from the four platform assets, packaged
    reproducibly (package SHA-256
    `aa19c55826e04bf7de470af44adb2bba864595e4648620bcf45793bf7fad215e`,
    132,163,894 bytes), rehearsed locally through `promote-download-portal.py`
    against a fixture root holding the alpha.81 portal, and published by the
    owner with `deploy/publish-download-portal.ps1` at about 09:36: the
    transaction reported `status: committed`, one public verification pass of
    26 requests (`status: ok`), the backup kept (owner-reported). An
    independent read of the public site afterwards (release preparer, not
    recorded in a file here): `releases/latest.txt`, `latest.json` (sequence
    82 and the commit), the served manifest, signature and checksum, `get.sh`
    and the public key all agree with the tag's assets; alpha.81's archive is
    still served. **Installed panels (owner-reported):** the owner updated
    both installed servers (one Ubuntu 24.04, one Debian 13) from the panel's
    own update screen on 2026-10-10; both report v0.1.0-alpha.82 and
    `2a0af8866`. The Panel's `Strict-Transport-Security` header, read from the
    outside on each before and after: `max-age=31536000; includeSubDomains`
    before, `max-age=31536000` after: D-030 observed on real servers, not in
    a browser. No assistant updated or touched an installed panel.
  - *Measured in a real Chrome against the published code, 2026-10-10, the
    seventh native record*
    ([seventh run](deploy/e2e/release-recovery/evidence/set7-20261010/README.md);
    committed after its intake check, whose narrowings the record carries):
    disposable Debian 13 guests, Chrome 154 headless, the tags' source
    rebuilt with the acceptance-test licence, not the published archives. (1)
    alpha.82 interface, update started from the
    card: **pass** — Settings stayed mounted and inert under the hold layer
    for about 9 to 11 s of a 25 s outage and continued where it was. (2)
    alpha.81 interface: the page was replaced by the full-screen "License
    status could not be checked" page for about 78 s of an 89 s outage,
    the screen the owner described (the two outages are not comparable). (3)
    tab hidden 631 s, Panel running: **pass**, zero requests while hidden,
    one quiet read on return. (4) hidden across a Panel restart: **pass**,
    with the limit that the restart lasted under 0.5 s, shorter than the
    probes' intervals. (5) cold full page load of `/setup`, `/` and
    `/settings?section=updates`, 18 loads: **fail on all three routes**: the
    full-page "Checking panel access" screen of `RecoveryAccess` (a gate not
    yet converted) was painted before any session read answered, about 80 to
    100 ms on a fast link and about 1.7 s throttled to 2 Mbit/s and 300 ms;
    the rule that nothing is drawn until the quiet time (1.5 s) has passed or
    a read answered without confirming access is not met by that gate. Not
    measured: Ubuntu, a headful browser, a phone viewport, Turkish, the HTTP
    cache enabled, any installed server. No P0 item is closed or advanced.
  - *Which check rests on which code:* settings writes at `c4cf7fd9d`;
    corrected settings writes, service actions and request identity at
    `faa5ef085`; second corrections and the first update matrix at
    `cfa329676`; fresh-server checks at `557b554eb`; four Postfix stops per
    platform on files identical to `1f182a483`; the ten-cell update matrix at
    `67b62cc0f`; fresh install, the header and one update per platform at
    `72b879eea`. Not repeated on the final code: the settings-write,
    request-identity and full service-action cells of the first three runs,
    and seven of the ten update cells. Not run on any real system: the
    corrected mail certificate path (snapshot, restore, read-back).
  - *Open for the next release, with its exit:* the Panel's own start writes
    the web server configuration of hosted sites again, in this candidate and
    in earlier releases. What an owner's hand edit of such a file meets at
    that start has not been measured or audited against the rule of constitution
    section 1 (detect owner changes, never silently overwrite). Exit: a
    native reading of an owner-edited site configuration file across a Panel
    start and across an update, and the product either detects and reports
    the edit or the overwrite is a stated, documented limit.
  - *Component tests only:* `e2be8af30` (a `mysqld` that is not MariaDB is not
    accepted as the check of a MariaDB file), the two new notes for a unit that
    did not settle or could not be read after a stop, and the mail certificate
    renewal's check of the served certificate.
  - *Open and named in the release notes:* 31 interface source files still read
    the server the old way (access gates, the setup wizard, the update and
    operation overlays, the Services pages and others); the state-changing
    routes outside the eight have no request identity; a server that already
    has the independent mail renewal helper keeps its installed helper; no
    screen was rendered against a real Panel in the first six native runs
    (the seventh did, for the update and the first page load only); the update from
    the published release was measured from the tag's source built with the
    test license, not from the signed archive; a 58-character site name is
    refused by stock nginx; the certificate-validation directory stays after a
    refused create and after a delete.
  - *Open for the next release (2026-10-10, after publication).* None of
    these is fixed in v0.1.0-alpha.82, and none changes a P0 status:
    1. Owner observation on the Ubuntu server: an update started from the
       alpha.81 interface showed the full-screen "License status could not
       be checked" page during the Panel restart, then recovered by itself;
       on the Debian server, started the same way, it did not appear
       (owner-reported; the lab reproduced the alpha.81 screen, seventh
       record).
    2. Owner observation on the Debian server's updates page: the card
       showed v0.1.0-alpha.82 installed while a corner notice still said the
       update was being applied and updates were locked, at T+02:03. The two
       disagreed (owner-reported).
    3. Owner observation: a cold full load of `/setup` shows a full-page
       "Checking panel access" screen for a moment (owner-reported). The
       seventh record, cell 5, measured the same on `/setup`, `/` and the
       updates page: the `RecoveryAccess` gate paints before any session read
       answers. It is on the list of gates not yet converted to the
       known-state rule.
    4. Owner observation: the setup wizard page says "This operation stopped
       ... A required check needs attention" at the top while its last step
       reads "Verify the prepared server - In progress", and the reason is
       under the collapsed "Checks and how to continue" and "Technical
       details"; D-024 requires the reason and who acts before the list. The
       same in alpha.81 (owner-reported).
    5. The audit of what an owner's edit of a generated site configuration
       file meets at a Panel start (the open item above, unchanged).
    6. The rest of the alpha.82 limits that were deferred: the 31 interface
       source files not yet converted; the state-changing routes without a
       request identity; the migration of installed renewal helpers; the
       mail certificate path behind a `postconf` warning, never measured on a
       server; the vendor publishing tools and two one-time recovery scripts
       that the archive still carries (owner decision of 2026-10-11: they stay
       in v0.1.0-alpha.83; removing them is a later release's packaging
       change); the Postfix
       restriction list that a DNSBL save rewrites to one line; and the
       missing control for a database user's password.
  - No P0 item is closed or advanced by this release. Publishing it did not
    update any installed panel; the owner updated the two installed panels
    from the panel's own update screen.
- **v0.1.0-alpha.83 is published, 2026-10-11; the owner updated both
  installed servers to it on 2026-10-11 (observed from outside on 2026-10-12);
  the owner reported two screenshots on 2026-10-12, recorded below, with open
  parts.** Owner
  decisions of 2026-10-11 (clock date), two: the number is v0.1.0-alpha.83;
  and the owner-kept site configuration files
  ([D-031](docs/DECISIONS.md)) enter this release. Recorded with them: the
  narrower `Strict-Transport-Security` header of v0.1.0-alpha.82
  ([D-030](docs/DECISIONS.md)) was read from the outside on both installed
  servers before and after their update (owner-reported, in the publication
  entry above); this release does not change it. The release was the branch
  `fix/alpha83-known-state-gates`, pull request #206 into `main`: 44
  commits after `2a0af8866` when the candidate entry was written. The last
  commit that changes a file under `cmd/`, `internal/` or `web/src` other than a test is
  `40f02ecb6`; the commits after it add tests, evidence, documents and the
  release preparation (sequence 83, the installer's bootstrap pins and the
  README version lines, in `ab67d9fc4`, which changes no file under `cmd/`,
  `internal/` or `web/`), and further commits of that kind raise the count
  without changing this
  ([release notes](docs/RELEASE-NOTES-v0.1.0-alpha.83.md), whose "Publication
  record" holds the details below). It contains:
  a site's nginx file, PHP-FPM pool and application unit that the owner
  changed are kept and named, with three choices on the domain's page
  (database schema 43 to 44, migration 044); certificate validation published
  through a directory of CelikPanel's own, with a check before a certificate is
  requested for a kept file; a refused change puts the previous file back and
  reloads the service only when the service's own check accepts it; the first
  page load draws nothing until there is something to say, the layer over the
  page names the cause it read, the update notice and the card agree, and a
  stopped setup says why above its steps.
  - *Measured on disposable guests, 2026-10-10 and 2026-10-11 (UTC), the
    seventh to the thirteenth native records* (test-licence builds; updates
    from v0.1.0-alpha.81 and alpha.82 rebuilt from their tags' source, not the
    published archives; QEMU user networking with outbound NAT, traffic not
    recorded; names pinned to loopback; one host):
    [seventh](deploy/e2e/release-recovery/evidence/set7-20261010/README.md)
    (the alpha.81 and alpha.82 interfaces in a real Chrome, Debian 13),
    [eighth](deploy/e2e/release-recovery/evidence/set8-20261010/README.md)
    (what alpha.82 does with an owner's edit, three platforms),
    [ninth](deploy/e2e/release-recovery/evidence/set9-20261010/README.md)
    (first load, access wait and an update in a real Chrome, Debian 13),
    [tenth](deploy/e2e/release-recovery/evidence/set10-20261010/README.md)
    (the first part of D-031, three platforms),
    [eleventh](deploy/e2e/release-recovery/evidence/set11-20261011/README.md)
    (its corrections: Debian 13 and Ubuntu 24.04, Arch for the include
    directories, the locked file and one validation case),
    [twelfth](deploy/e2e/release-recovery/evidence/set12-20261011/README.md)
    (the pool, the unit and the update from alpha.82, three platforms) and
    [thirteenth](deploy/e2e/release-recovery/evidence/set13-20261011/README.md)
    (the corrections after that, Debian 13 and Ubuntu 24.04 only; Arch not
    run). Each record's intake corrections narrow its own text and win over
    this summary. The measured code differs from the final code by the changes
    named in the release notes; the changes after the thirteenth record
    (the resume and "not running" sentences, a verify time-out, the page read
    that records what it finds, the `service` field of a successful choice)
    have component tests only.
  - *Continuous integration on the pull request:* the runs on the heads of
    10:20, 11:40, 11:44 and 11:49 UTC on 2026-10-11 each passed 23 of 23 checks
    (the job that publishes assets runs only on a release tag); the head of
    11:44 UTC carries the last change to product code. Six runs before them had
    failed on a data race in a test's fake Agent, fixed in test code. Runs of
    commits made after 12:09 UTC are not entered here.
  - *Publication, 2026-10-11 (UTC).* The owner squash-merged pull request #206
    into `main` as `0447558e956d4c02c7bf06b368def0924856f8fc` (tree
    `7adde05327ecadb3c7d3451ec9b08fab9494a480`, equal to the tree of the pull
    request's last commit `304da2466`); CI on that commit (run 38145660891)
    passed 23 of 23 jobs that ran, and the job that publishes assets was
    skipped because it runs only for a tag. The branch protection of `main`
    required only "Release — reproducible archive and checksum" (read on
    2026-10-11), so the split race shards needed no rename. The owner set the
    repository variable `CELIKPANEL_RELEASE_SEQUENCE` to 83 before tagging,
    then created and pushed the annotated tag `v0.1.0-alpha.83` (tag object
    `f5772a5b96fe8a341c63fd71a27a750bade4e382`) on that commit. The tag's CI
    run (38153704563) completed successfully with 24 jobs and published the
    release as a pre-release at 16:22:31 with six assets. Platform archive
    `celikpanel-v0.1.0-alpha.83-linux-amd64.tar.gz`, 66,132,418 bytes,
    SHA-256 `6275bebed2b581bad58d4323217ed14defb54d06c23cef5af94218da573aefe5`,
    sequence 83. The assets were checked in a local build guest from a clone at
    the tag (reported by the release preparer, not recorded in a file here):
    both checksum files verify; the two archives are byte-identical; the signed
    manifest says sequence 83, version v0.1.0-alpha.83, the commit above, that
    digest and size, with `published_at` 2026-10-11T14:03:46Z; its Ed25519
    signature verifies against the tag's `deploy/release-signing-ed25519.pem`
    (the same file as the copy in the archive and the pin in its
    `libexec/get.sh`); the archive's `release.commit` and `release.tree` equal
    the tag's; `install.sh`, `libexec/get.sh` and the public key in the archive
    are byte-identical to the tag's; both release guards exit 0; the bootstrap
    pins are sequence 83 and v0.1.0-alpha.83. The download portal package was
    built from the tag in pre-signed mode with the six assets, twice with
    identical results (132,634,305 bytes, SHA-256
    `6787d0b42ff70621fe1a2ee46c75d336ca24092108a2182e6c35a2da0f5c94d2`), its
    contract test and the public-verifier (17 tests) and promotion (14 tests)
    tests passed, and a local rehearsal of the real promoter against a fixture
    copy of the alpha.82 site ended `committed` with 26 requests. The owner
    published the portal with `deploy/publish-download-portal.ps1` (previous
    v0.1.0-alpha.82, target v0.1.0-alpha.83): status `committed`, the backup
    kept, one public verification pass of 26 requests (`status: ok`), the
    success marker printed once (owner-reported). A read-only read of the
    public site from outside afterwards (release preparer, not recorded in a
    file here): `releases/latest.txt` is `v0.1.0-alpha.83`, `latest.json`
    names the commit and the digest, the served manifest, signature and
    checksum are byte-identical to the verified assets, the archive URL
    answers 200 with `Content-Length: 66132418` (not downloaded again), `get.sh`
    pins sequence 83 and v0.1.0-alpha.83, and the alpha.82 manifest is still
    served. **Installed panels: not updated when this publication record was
    written on 2026-10-11.** Each owner starts that from the panel's own update
    screen. **On 2026-10-12 at 18:36 UTC a read from outside** (read-only, over
    HTTPS, without logging in; nobody other than the owner touched the servers,
    and the release preparer did not start, watch or verify the update) found
    both installed servers serving the interface build of v0.1.0-alpha.83: their
    start page references the same built interface files as `web/dist/index.html`
    in the verified archive, and one of those files, read from each server, is
    byte-identical (same SHA-256) to the archive's copy; its `Last-Modified`
    dates are 2026-10-11 19:27:52 UTC (first server) and 19:28:17 UTC (second
    server); both still send `Strict-Transport-Security: max-age=31536000`.
    This shows that the Panel process on each server serves this release's
    interface, so the owner updated both from the panel's own update screen on
    2026-10-11, at about 19:27 to 19:28 UTC. It does not show the update's
    verification result inside the panel, the Agent's version, what the first
    start did with the site configuration files (how many were adopted, how
    many left as they were), or anything the owner saw on screen. This read is
    not acceptance evidence. **Reported by the owner on 2026-10-12** (two
    screenshots, English interface, one per server; the owner's observation,
    not acceptance evidence, nothing measured in the lab): on both servers the
    sidebar reads `CelikPanel · v0.1.0-alpha.83 · build 0447558e956d` (the
    12-character prefix of the release commit), and the build id wraps in the
    middle of the word. The first server (hosting purpose "Custom setup", no
    domains) lands on the Dashboard; its "System services" card says "Unknown"
    ("Component status is outdated. Open Components to rescan.") and its "Needs
    attention" box says the installed components were not checked recently; no
    error and no licence page is reported for it. The second server lands on the
    setup page, step 5, because its setup plan was reopened before the update
    and its final check never finished: above the steps the page says "Setup
    stopped: its plan was reopened", that this is not a failure, that nothing
    continues by itself, which check was still waiting, and what to do next
    (review the plan and start it again); every step reads "Completed" except
    the last, "Verify the prepared server", which reads "Stopped", and none
    reads "In progress". That is the setup-page observation of alpha.82 (stopped
    and in progress together) seen resolved on an installed server. Read from
    outside on 2026-10-12 by the release preparer: that server's mail host name
    resolves to the server's address, but the reverse (PTR) record of the
    address names a different host name, so the pending final check will not
    pass until the owner changes the PTR record at the hosting provider,
    outside CelikPanel. Not reported: whether the full-screen licence page
    appeared during the restart; whether the update notice and the card agreed;
    whether the momentary licence page still appears on a direct load of the
    setup address; the update's verification result inside the panel; the
    Agent's version; the Domains list (both servers have no domains, so the
    "left as they were" row cannot appear on them and the first start's
    adoption of site files had nothing to adopt there); the `postconf -n
    >/dev/null` output. The release notes' "Publication record" items 12 and 13
    hold the details.
  - *Open for the next release, with the release's limits as the release
    notes list them:* the sidebar's build id wrapping in the middle of the word
    (owner's screenshots, 2026-10-12; it can read as a different number); a PHP
    version switch never measured; Arch absent from the
    thirteenth record; "Keep mine", "Recreate" and "Write CelikPanel's text now"
    on a pool or unit, and the not-running case for nginx and an application,
    run in no lab; the removal of CelikPanel's own include directory at a
    site's deletion not looked at; no certificate issued in any lab, and the
    success answer's fields for a check that did not run never seen; the first
    start's writes not measured on an installed server's files; a second
    update after a return not run; 30 interface source files (88 places) not
    yet converted to the known-state rule; twelve routes with a request
    identity, the rest without; installed mail renewal helpers not replaced by
    an update; the mail certificate path behind a `postconf` warning never
    measured on a server; the Postfix restriction list that a DNSBL save
    rewrites to one line; no control for a database user's password. The open
    item "what an owner's hand edit of a generated site configuration file
    meets at a Panel start" is answered by this release and stays open: both
    installed servers serve this release's interface, but they have no
    domains, so the first start had no site files to adopt on them and the
    question is not answered on an installed server; it stays open until the
    release is seen on an installed server with sites.
  - No P0 item is closed or advanced by this release or by its publication.
    Publishing it did not update any installed panel; only the owner starts
    that, from the panel's own update screen.
- **v0.1.0-alpha.84 is published, 2026-10-13; the owner updated both
  installed servers to it on 2026-10-13, seen from outside and in the owner's
  screenshots, with observations not all reported.** Written 2026-10-13 as a
  candidate, amended for its publication the same day, and amended again that
  day for the installed servers. The owner
  decided on 2026-10-13 that the number is v0.1.0-alpha.84. Owner
  decision of 2026-10-12, after the update to v0.1.0-alpha.83: the Dashboard
  checks the components by itself, without wasting resources
  ([D-032](docs/DECISIONS.md)). The candidate was the branch
  `feat/alpha84-dashboard-self-check`, from `main` at `0447558e9` (the merge of
  the v0.1.0-alpha.83 candidate), pull request #208 into `main` (a draft until
  the day of publication). Its
  commits: `a5830dd3e` (the Dashboard's "System services" card checks by itself:
  once per 300 s at most, only while the tab is visible, no interval timer, no
  retry loop, four distinct states, a held state for a change in progress),
  `f6eaa0b57` (the fourteenth native record, evidence only), `e6de64a5b` (the
  page dates a scan from the moment it received it: defect D1 of that record),
  `1a74eeda5` (the server states a scan's age, `scan_age_seconds`; an
  unreachable Agent answers `503 AGENT_UNREACHABLE` in the scan handler and in
  the admission check of eleven mutation handlers), `fb5ec06f8` (the follow-up
  native record set14b, 2026-10-13, evidence only: no product code), `7024534bc`
  (2026-10-13: the licence check states the time left, `valid_for_seconds`,
  after defect D2 of that record; the typed Agent answer moves into the shared
  error writer and reaches the firewall read and the system check, observation
  O3; the Components page says a failed read could not read the state instead of
  saying an action may have completed, observation O2), `68b79b372` (2026-10-13:
  the read banner's text keeps a readable measure; classes only), `4ed7b1278`
  (documents only), `c76861cde` (2026-10-13: the sixteenth native record,
  set14c, evidence only: no product code), `6e264615f` (documents only),
  `1636b73f0` (2026-10-13: the release preparation: release sequence policy 84,
  bootstrap pins, version lines and three contract tests; no file under
  `cmd/`, `internal/` or `web/`), `aa7dac2b2` (the draft release notes;
  documents only) and `e6ed563ad` (2026-10-13: the seventeenth native record,
  set15, evidence only: no product code). No schema change, no new route
  ([release notes](docs/RELEASE-NOTES-v0.1.0-alpha.84.md)).
  - *Measured: the fourteenth native record*
    ([set14](deploy/e2e/release-recovery/evidence/set14-20261012/README.md),
    2026-10-12 UTC; Debian 13 with an English desktop window and Ubuntu 24.04
    with a Turkish phone window, a real headless Chrome; a test-licence build of
    `a5830dd3e` only). Exactly one conditional scan on a stale load, none on a
    fresh one, one more not before 300 s on a page kept visible, none while
    hidden and one when shown, `409 service_operation_busy` shown as "a change
    is in progress" with one follow-up, and with the Agent stopped a `500`
    shown as "Could not check" with the button; the Agent's CPU for a check
    about 0.2 to 0.4 s. Defect D1 (the card said "Not checked in the last 5
    minutes" for 20 to 29 s after every check when the guest's clock was ahead)
    was found there and corrected in `e6de64a5b` and `1a74eeda5`. Its limits:
    Arch not run; `server_setup_busy` and the never-checked state not
    measured; the scan's server-side wall time not measured; the held state
    reachable only by a change that does not scan first. Each intake correction
    of the record narrows its own text and wins over this summary.
  - *Measured: the fifteenth native record, set14b*
    ([set14b](deploy/e2e/release-recovery/evidence/set14b-20261013/README.md),
    2026-10-13 UTC; one disposable Debian 13 guest, a real headless Chrome; a
    test-licence build of `1a74eeda5`). With the guest's clock 1.5 s ahead, a
    stale load sent one conditional scan and the card went straight to the
    result, with no "Not checked in the last 5 minutes" frame (D1 is gone);
    `scan_age_seconds` was a number on every answer that carried a scan. With
    the Agent stopped, the Dashboard (English and Turkish), the Components page
    and a service restart request answered `503 AGENT_UNREACHABLE` with the
    owner's next step and no socket path, nginx unchanged; after the Agent's
    start one press of the button sent one scan. The Components page sent one
    conditional scan. **Defect D2, found in the lab; measured after its fix in
    the sixteenth record:** with the guest's clock 418 s behind, no Panel page
    loaded (the licence check read 19 times in 90 s), so the "clock behind"
    measurement of the scan age was not possible. Not measured: Ubuntu, Arch,
    the window rule (unchanged since the fourteenth record).
  - *Measured: the sixteenth native record, set14c*
    ([set14c](deploy/e2e/release-recovery/evidence/set14c-20261013/README.md),
    2026-10-13 UTC; one disposable Debian 13 guest, a real headless Chrome; a
    test-licence build of `68b79b372`). With the guest's clock seven minutes
    behind and then seven minutes ahead of the browser's, the Dashboard mounted
    in 130 to 192 ms, read the licence access four times in 90 s as with a
    correct clock, sent exactly one conditional scan and showed the result;
    every access answer carried `valid_for_seconds` (42.5 to 60.0 s) and the
    page re-read 15 s before the deadline derived from it (D2 is gone). With
    the Agent stopped, the firewall read, the system check and a restart
    request answered `503 AGENT_UNREACHABLE` with only `code` and `error` and
    no socket path, nginx unchanged, and the Dashboard card said "Could not
    check" (O3). The Components page showed "Component state could not be
    read" / "Bileşen durumu okunamadı" with the Agent sentence and Rescan,
    never the "may have completed" wording; after the Agent's start one press
    sent one unconditional scan and the banner was gone (O2). No defect in the
    changed code. Not measured: Ubuntu, Arch, the "may have completed" banner
    after an action, the guest's NTP settings. Observations for the next
    release: O4, O5, O6 and untranslated mail-stack text (below).
  - *Measured: the seventeenth native record, set15, the pre-publication
    measurement*
    ([set15](deploy/e2e/release-recovery/evidence/set15-20261013/README.md),
    2026-10-13 UTC; disposable guests, a real headless Chrome; test-licence
    builds of `1636b73f0` itself and of a rebuild of the alpha.83 tag's source).
    Fresh installs on Debian 13 (English) and Ubuntu 24.04 (Turkish): version
    v0.1.0-alpha.84, schema 44, bootstrap pins 84 in the archive and in the
    installed copy, no domains and no first-state row, `valid_for_seconds` and
    `scan_age_seconds` present, exactly one conditional scan per stale Dashboard
    load (1126 ms and 1590 ms), the Components page's conditional scan once
    stale (Ubuntu; Debian not measured). The update from the alpha.83 rebuild
    to the candidate on Debian 13, three runs, each `update_verified`, schema 44
    before and after (no migration between the tag and the candidate); the
    Dashboard after the update checked by itself (one scan, "6 / 6"), with the
    Mail stacks card's own "Open Components to rescan" seen for about 1.2 s (the
    known open item, not new). The defective candidate returned by itself
    (`recovered`, `rollback_verified`, two attempts, a reboot at
    `payload_restored`) and the Panel answered as alpha.83. **Open, recorded and
    not judged:** after the return the lab's database comparison found
    `managed_site_files` differing (digests only; the likely cause from the
    source is the Panel rewriting `observed_at` and the other observation
    fields at every start, `internal/services/site_file_ledger.go` lines 263 to
    273, 297 to 300, 327, 391, 426; not confirmed from the rows); and the
    recovery foundation file still names the defective candidate while the
    running build is alpha.83 and the floor reads 84 (the pattern is already
    known from upd2 and upd7). The host slept for about two hours during run c,
    so that run's workload verdict failed for the environment; runs a and b
    passed it. Not run: Arch, the Debian stale-Components load, the readings
    after the defective return. This closes the earlier limit that the release
    preparation was in no measured build. Closes no P0 row.
  - *Component tests on `7024534bc` (`68b79b372` after it changed classes only;
    `npm test` 1339 of 1339):* `go test ./cmd/panel/... ./internal/...` 7028
    passed, 44 skipped, 0 failed; `npm test` 1339 of 1339; `npm run build`
    within budget. D2's fix (`valid_for_seconds`), the Agent answer on the
    firewall and system-check reads (O3) and the Components page's read banner
    (O2) had component tests, and the sixteenth record measured them.
  - *Answered here, not listed before:* the owner's question why the card did
    not check by itself (D-032, `a5830dd3e`); observation O1 of the fourteenth
    record, the generic internal error with the Agent stopped (`1a74eeda5`);
    defect D2 of the fifteenth record, a server clock behind the browser's
    keeping every page from loading, and observations O2 and O3 of the same
    record (`7024534bc`, component-tested, then measured in the sixteenth
    record).
  - *Publication, 2026-10-13 (UTC).* The record of the publication of
    v0.1.0-alpha.83 (pull request #207, documents only) was squash-merged by
    the owner first; `main` became `c1623ff71`. The candidate branch then took
    `main` in (merge commit `dc0ed2747`; the only conflict was the alpha.83
    entry above, resolved to `main`'s text), its pull request #208 left draft,
    and CI on that head passed 24 of 24 jobs. The owner squash-merged #208 into
    `main` as `f0157e6c8f1614cff176821172f8a9067493e625` (tree
    `df896a5b7288110b5418225a1439241f84a8ba49`, equal to the tree of the pull
    request's last commit `dc0ed2747`); CI on that commit (run 38418859503)
    passed 23 of 23 jobs that ran, and the job that publishes assets was
    skipped because it runs only for a tag. The owner set the repository
    variable `CELIKPANEL_RELEASE_SEQUENCE` to 84 before tagging, then created
    and pushed the annotated tag `v0.1.0-alpha.84` (tag object
    `e735308d19fab5166a2f2f4a2860b857ad0e9362`) on that commit. **Process
    note:** the owner pushed the tag while the run on the main commit was still
    in progress (8 of its jobs had finished, none had failed); it completed
    successfully afterwards. The order "the run on main finished, then the
    tag" is the intended one and was not followed this time (corrected
    2026-10-14: an earlier version of this note said the publishing job
    depends only on the packaging job and not on the test jobs; in fact the
    publishing job depends on the packaging job, which depends on every test
    and build job of the same run, so a tag's assets are published only after
    that run passed; the note about the order between the two runs stands);
    the same tree had passed 24 of 24 on the pull request. This is a process
    note, not a defect of the release. The tag's CI run (38419289967)
    completed successfully with 24 jobs and published the release as a
    pre-release at 15:30:58 with six assets. Platform archive
    `celikpanel-v0.1.0-alpha.84-linux-amd64.tar.gz`, 66,131,994 bytes,
    SHA-256 `6dc899e5dabaf471978cde47bfde4a0a649b7c3f6941b1431284c84c9743c301`,
    sequence 84. The assets were checked in a local build guest from a clone at
    the tag (reported by the release preparer, not recorded in a file here):
    both checksum files verify, the two archives are byte-identical, the signed
    manifest (`published_at=2026-10-13T15:04:13Z`) and its Ed25519 signature
    verify against the key in the tag (SHA-256
    `7eadeb0b156f1a821575c4293fe664b44b8004bcdb5e9e770122cb5c144c68bb`, the
    same as in the archive and as the pin in its `libexec/get.sh`), the
    archive's recorded commit and tree equal the tag's, `install.sh`,
    `libexec/get.sh` and the public key in the archive are byte-identical to
    the tag's files, the content guard and the acceptance-licence guard both
    exited 0, and the bootstrap pins are sequence 84 and v0.1.0-alpha.84. The
    download portal package was built from the tag checkout in pre-signed mode
    (132,639,245 bytes, SHA-256
    `dd1b93d26b4a7d3ebc1a7fd618f75be210a941c66a95b83e28965ec3a30f856f`, built
    twice byte-identical, 54 members, layout identical to the alpha.83
    package); its contract test passed, the public-verifier tests (17) and
    promotion tests (14) were OK in the tag checkout, and a local rehearsal of
    the real promoter against a fixture copy of the alpha.83 site ended
    `committed` after 26 requests with the previous version and backup kept.
    The owner published the portal with `deploy/publish-download-portal.ps1`
    (previous v0.1.0-alpha.83, target v0.1.0-alpha.84); owner-reported: status
    `committed`, the backup `httpdocs.before-v0.1.0-alpha.84.20261013T160559Z…`
    kept on the server, the single public verification pass `status: ok`
    (26 requests, one archive download, 66,671,880 bytes), and the marker
    `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED` printed once. A read-only read of
    the public site from outside at 16:16 UTC (release preparer): `latest.txt`
    is `v0.1.0-alpha.84`; `latest.json` names sequence 84, the commit and the
    SHA-256; the published manifest, signature and checksum file are
    byte-identical to the verified GitHub assets; the archive URL answers 200
    with `Content-Length: 66131994` (not downloaded again); `get.sh` pins
    sequence 84 and v0.1.0-alpha.84; the alpha.83 manifest is still served.
    **Installed panels: not updated when this publication record was written
    on 2026-10-13.** At the same read both installed servers still served the
    interface build of v0.1.0-alpha.83 (their start page references the
    alpha.83 archive's built interface file, not the alpha.84 one). Each owner
    starts the update from the panel's own update screen. **Updated by the
    owner on 2026-10-13, later the same day.** A read from outside at 16:59
    UTC (read-only, HTTPS, no sign-in; nobody but the owner touched the
    servers; the release preparer did not start, watch or verify the update on
    them) found both servers serving the interface build of v0.1.0-alpha.84:
    the same built interface file as `web/dist/index.html` in the verified
    archive, byte-identical (same SHA-256) on each server, with `Last-Modified`
    16:57:37 UTC and 16:57:50 UTC; both still send `Strict-Transport-Security:
    max-age=31536000`. That shows each Panel serves this release's interface;
    it does not show the update's verification result inside the panel, the
    Agent's version, or what the first start did. **Reported by the owner on
    2026-10-13** (two screenshots, English interface, one per server; the
    owner's observation, not acceptance evidence, nothing measured in the lab;
    the owner's message labelled the setup-page screenshot as the first
    server's, but its own sidebar names the second server, so they are recorded
    by what they show): on both servers the sidebar reads `CelikPanel ·
    v0.1.0-alpha.84 · build f0157e6c8f16` and the build id still wraps in the
    middle of the word ("build f01", then "57e6c8f16"), the known open item,
    unchanged. The first server (hosting purpose "Custom setup", no domains)
    lands on the Dashboard; its "System services" card says "5 / 5 running /
    installed", with no "Unknown" and no "Open Components to rescan", and the
    owner did not have to press anything (after the alpha.83 update the same
    card had said "Unknown" and the owner had rescanned by hand); its "Needs
    attention" box says nothing CelikPanel read needs action; a "Mail stacks"
    card says "Partially installed"; no error and no licence page is reported
    for it. The second server lands on the setup page, step 5, "Setup stopped:
    its plan was reopened", unchanged from alpha.83: every step "Completed"
    except the last, "Stopped", none "In progress". That is expected: its
    pending final check needs the reverse (PTR) record to name the mail host,
    and a public-resolver read on 2026-10-13 shows the PTR still names a
    different host name of the owner's domain, so the owner's action at the
    hosting provider is still outstanding; not a defect of this release. Not
    reported: the update's verification result inside the panel, the Agent's
    version, whether the full-screen licence page appeared during the update,
    the `postconf -n >/dev/null` output; both servers have no domains, so the
    site-file adoption of the first start had nothing to adopt and the D-031
    question stays open on installed servers, unchanged from alpha.83.
    Publication is not product acceptance. The
    [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.84.md), "Publication
    record" (items 14 and 15 for the installed servers), say who did and who
    reported each step.
  - *Open for the next release, with this release's limits as the release
    notes list them:* the mail-stack card on the Dashboard still has its own
    stale copy and its "Open Components" button; the sidebar's build identifier
    wraps in the middle of a word (the owner's observation after the alpha.83
    update, seen again after the alpha.84 update); Ubuntu (after the changes),
    Arch, `server_setup_busy` and the never-checked state not measured; the "may have completed" banner after an
    action and the guest's NTP settings not measured; the update to this
    candidate was measured on Debian 13 only, from a rebuild of the alpha.83
    tag; the open finding on `managed_site_files` after an automatic return and
    the recovery foundation file naming the defective candidate after it (see
    the seventeenth record above); the lab tools `mock.mjs` and
    `cold-load-set9.mjs`/`cold-load-set11.mjs` still send only `valid_until` on
    the access check; the HSTS retirement in `DomainSSLSettings` still compares
    a server timestamp with the browser's clock; the Agent answer's "nothing was
    changed" assumes no earlier change in the same request (the joined-error
    guard covers aggregate errors; a handler that changes something and later
    fails on a separate unjoined dial would still claim it); observation O4 of
    the sixteenth record (the Turkish Components page shows the firewall
    banner's server sentence in English, `ServiceList.tsx:3259-3271`, `:3286`,
    `:3393`), O5 (the firewall banner is read only on mount,
    `ServiceList.tsx:3289-3291`, `:3318`), O6 (the Dashboard's "Needs attention"
    box does not name the Agent, `Dashboard.tsx:895`, `:1163-1165`; all lines at
    `68b79b372`) and untranslated mail-stack text on the Turkish Components
    page; and every limit of the alpha.83 candidate above, which this release
    does not address.
  - No P0 item is closed or advanced by this release or by its publication.
    P0.1–P0.5 stay **partial**. Publishing it did not update any installed
    panel; only the owner starts that, from the panel's own update screen.
- **v0.1.0-alpha.85 is published, 2026-10-15; the owner has updated both
  installed servers (report of the same day).** Written 2026-10-15 as a candidate and amended for its publication the
  same day. The
  number v0.1.0-alpha.85 was chosen by the release preparer under the owner's
  standing instruction of 2026-10-13 (release preparation `5443fe055`). Owner decision
  of 2026-10-14, after the final setup step on the second installed server: a
  screen that makes the owner wait shows that it waits, or says that nothing
  needs to be done, and ends with an honest "not known yet" after a bound
  ([D-033](docs/DECISIONS.md)). The candidate was the branch
  `fix/alpha85-setup-finish-wait`, from `main` at `e3c8f735a` (the record of
  the publication of v0.1.0-alpha.84). Its product commits: `a94f83cb0` (the
  Agent asks the next resolver when the first reverse DNS answer is stale),
  `febbe09e3` (setup finishes on the owner's passing re-check,
  `GET /api/v1/setup?check=1&manual=1`), `c714238d6` and `e358ebe3c` ("Finishing
  setup" shown as active and bounded, "Waiting for reverse DNS", no Edit plan
  while finishing), `2e273cc55` to `1c5454c53` (the waiting-state audit's
  sixteen changes: setup reconnecting, the Components firewall banner, O4 and
  O5 of alpha.84, the Dashboard's attention notice, O6, the Mail stacks card,
  typed mail profile sentences, the server-change pauses, spinners on long
  requests, the HSTS time left `hsts_retire_remaining_seconds`, the sidebar
  build id, the lab mock's `valid_for_seconds`), `8e68b3ce2`, `3abbe3f76` and
  `0ad26074d` (the audit's rows 16, 25 and 35, decided by the owner the same
  day), and `8dfc3ff69`, `733b798db`, `795f31674` and `89cf88397` (the
  corrections from the screenshot round). Besides: `8b09e4e61` (a correction
  of the alpha.84 records about the publishing job), `a87ce0b97` (the
  release-recovery probe records `managed_site_files` rows and a stable
  digest), `0b43ee81e` (the twelfth browser-inspection batch), `a945a4dbf`
  and `e3feee06d` (the set16 harness and the eighteenth native record,
  evidence only), and documents. No schema change, no new route
  ([release notes](docs/RELEASE-NOTES-v0.1.0-alpha.85.md)).
  - *Measured: the eighteenth native record, set16, the pre-publication
    measurement*
    ([set16](deploy/e2e/release-recovery/evidence/set16-20261014/README.md),
    2026-10-14 UTC; disposable QEMU/KVM guests, a real headless Chrome;
    test-licence builds of the fixture commit `d5d673eb` (`89cf88397` plus the
    sequence policy) and of a local rebuild of the alpha.84 tag, which is not
    byte-identical to the published archive). A fresh install on Debian 13:
    version v0.1.0-alpha.85, schema 44. The update from alpha.84 on Debian 13
    and Ubuntu 24.04, each `update_verified`, floor 85, ledger 44, Domains one
    row `managed_unchanged`. The defective candidate returned by itself on
    both (`recovered`, `rollback_verified`, two automatic attempts), and the
    ledger after the return was `equal-except-volatile` with only
    `observed_at` changed in `managed_site_files`, the stable digest equal:
    this answers the alpha.84 open finding for this fixture. In the browser:
    the Dashboard sent one conditional scan per load in every lab and, on the
    updated candidates, its Mail stacks card went checking → "Ready" with no
    "Open Components to rescan";
    with the guest clock about ±90 s off the page mounted every time; with the Agent
    stopped (Debian only) the Turkish firewall banner spoke Turkish on the
    attention surface and read "Güvenlik duvarı: Açık" after one Rescan (O4,
    O5), and "Needs attention" named the Agent (O6); the sidebar build id stood
    on one line at 1280×800 and 390×844. Not reachable or not measured:
    "Finishing setup" (no lab guest has a reverse DNS name), the update card's
    busy state, Arch, a fresh Ubuntu install, the Mail stacks card's held
    state. Observations O1–O3 (the page language attribute, an English
    firewall engine name, raw audit action ids), pre-existing and not judged.
    No defect of the candidate observed. Closes no P0 row.
  - *Component tests:* `go test ./cmd/panel/...` 1542 passed, 6 skipped, 0
    failed (at `1c5454c53`; no Go changed after it); `go test ./cmd/agent/...`
    1798 passed, 29 skipped, 0 failed under a clean mount namespace in the WSL
    guest (with `a94f83cb0` to `e358ebe3c`); `npm test` 1391 of 1391 and `npm run build`
    within budget (re-run on 2026-10-15 at `5443fe055`); the three contract
    tests of the release preparation pass. The twelfth browser-inspection batch:
    31 states in 8 configurations against the mock, its defects corrected
    before set16.
  - *Answered here, not listed before:* the owner's report from the second
    installed server (setup finishing, the reverse DNS wait); D-033 and its
    audit.
  - *Answered here from the alpha.84 list:* O4, O5 and O6; the Mail stacks
    card's stale copy; untranslated mail profile text on the Turkish Components
    page; the sidebar build id wrapping mid-word; the HSTS retirement comparing
    two clocks; the lab tools sending only `valid_until`; the
    `managed_site_files` finding after an automatic return (for set16's
    fixture).
  - *Publication, 2026-10-15 (UTC).* The owner squash-merged pull request #210
    into `main` as `36c33c4531ee6c1306d324db7a666403176f3bf7` (tree
    `c451c26de3cb179251e8dfd4b033ec7a9e18005e`); CI on the pull request: 23
    jobs succeeded, 1 skipped (the publish job, tag only). The run on the main
    commit (38685686782) first concluded failure: 2 jobs ("Platform portability
    - Linux arm64 compile only" and "Panel race - Server setup") failed before
    any step ran, both with GitHub's error "An action could not be found at the
    URI https://codeload.github.com/actions/setup-go/tar.gz/924ae3a1…" (the
    download of `actions/setup-go@v6`). The release preparer re-ran the failed
    jobs; the run concluded success, 24 jobs, 0 failed. The tag was pushed only
    after that, so the order "the run on main finished, then the tag" was
    followed this time. The owner set the repository variable
    `CELIKPANEL_RELEASE_SEQUENCE` from 84 to 85 and created and pushed the
    annotated tag `v0.1.0-alpha.85` (tag object
    `c491a103f2f6913f58e5ba418a3361188ef11dde`). The tag's CI run (38688902643)
    completed successfully with 24 jobs and published the release as a
    pre-release at 2026-10-15T06:10:06Z with six assets. Platform archive,
    byte-identical to the generic archive, 66,146,417 bytes, SHA-256
    `cb6424b712052df2768f6c16dd6a66c8ea05a13393e71933c38ae639c3fb0792`,
    sequence 85. The assets were checked by the release preparer from a
    download (`gh release download`; reported by the preparer, not recorded in
    a file here): both `.sha256` files verify; the manifest (332 bytes:
    sequence 85, version v0.1.0-alpha.85, commit `36c33c45…`, `published_at`
    2026-10-15T05:14:06Z, linux/amd64) and its 64-byte Ed25519 signature verify
    with `openssl pkeyutl -verify -rawin -pubin` against the tracked
    `deploy/release-signing-ed25519.pem` (SHA-256
    `7eadeb0b156f1a821575c4293fe664b44b8004bcdb5e9e770122cb5c144c68bb`, the
    same as alpha.84's); the archive has 234 members, its `libexec/get.sh` pins
    85 / v0.1.0-alpha.85, its `release-sequence-policy` says 85 with previous 84
    `f0157e6c8f1614cff176821172f8a9067493e625`, its `release.commit` is the main
    commit, its interface bundle is `web/dist/assets/app-Br53Jd-B.js` (242,703
    bytes, SHA-256
    `33930d92e988c87ad677de54a3e2ef5c4b53361b64c777686eb4f0121806eda4`;
    alpha.84's was `app-CX7VTgkx.js`), and the content guard and the
    acceptance-licence guard both returned 0. Limit: the tag's files were taken
    with `git archive` on Windows, not from a clone in a build guest. The
    download portal package was built pre-signed with
    `deploy/build-download-portal.sh` (no private key used): 132,665,325 bytes,
    SHA-256 `80358e4b84551778906833a9750bff2ab66a79ddfca0653668a7ae2565c8d69b`,
    54 members, built twice byte-identical; `releases/latest.txt`
    v0.1.0-alpha.85; the packaged `get.sh` (SHA-256
    `9b0cf04f0cd52578d837c37c41cea5adf19d81b0eb8d8b2fdbd2c1aeaf598d2f`) equals
    the tag's. No promoter rehearsal against a copy of the live site was made.
    The portal was published by the release preparer, not the owner, under the
    owner's instruction of 2026-10-15 ("bunları neden sen yapmıyorsun… benden
    istiyorsun"; from this release on the merge, the repository variable, the
    tag and the portal publication are the preparer's, and installed-panel
    updates remain the owner's only), with `deploy/publish-download-portal.ps1`
    (`-PreviousVersion v0.1.0-alpha.84 -TargetVersion v0.1.0-alpha.85
    -TransferTimeoutSeconds 1800`). The first invocation, with a relative script
    path, stopped at parameter binding before any transfer (`Join-Path : Cannot
    bind argument to parameter 'Path' because it is an empty string`, line 19:
    `$PSScriptRoot` is empty in a parameter default). The second, with the
    script's absolute path and explicit `-Promoter` and `-PublicVerifier`,
    succeeded: promoter `status: committed`, previous v0.1.0-alpha.84, backup
    `httpdocs.before-v0.1.0-alpha.85.20261015T062427Z…`, public verification
    `status: ok` (26 requests of a limit of 26, one archive GET of 66,686,303
    bytes), `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`. A read from outside at
    06:24:40Z: `releases/latest.txt` is v0.1.0-alpha.85; `get.sh` is served with
    `Strict-Transport-Security: max-age=15768000; includeSubDomains` and pins
    85; `releases/latest.json` names sequence 85, commit `36c33c45…` and SHA-256
    `cb6424b7…`. **Installed panels: not updated when this record was
    written; updated by the owner afterwards.** Only the owner starts that, from
    the panel's own update screen, and did so for both servers (six
    screenshots and a message of 2026-10-15, received about 07:00Z; recorded
    09:58Z). Both show Current version v0.1.0-alpha.85, commit `36c33c45…`, and
    the sidebar build id on one line. Owner observations, an outside read and not
    acceptance evidence: during Frankfurt's update the page showed a
    warning-coloured "could not be read just now, so it is not known whether it
    has finished" notice and a toast saying the same, inside the update's own
    expected restart; the owner finds it reads like a problem when nothing is
    wrong. **Open for the next release (D-033, D-024):** calm progress with the
    T+ counter during the expected restart window; the warning surface and the
    "not known" wording only after the window passes or on a verified failure;
    one notice instead of a banner plus a toast (code to look at:
    `web/src/components/SystemUpdateOperation.tsx`,
    `web/src/components/PanelUpdateCard.tsx`). Boston's Dashboard after the
    update read 5 / 5 services, the typed partial mail-profile text and "Nothing
    CelikPanel read needs action"; its Needs attention had failed a read before
    the update (alpha.84), cause not known. Frankfurt's Dashboard showed the
    "Checking…" states right after the update; the result was not captured.
    "Recent activity" still shows raw audit ids (set16 O3). Not reported, so not
    recorded: the full-screen licence page during the update, the Agent's
    version, Frankfurt's setup final step after the update, and the output of
    `postconf -n >/dev/null`. Lab-environment note, not a product fact: the lab
    host lost KVM after Windows update KB5127648 (AMD; microsoft/WSL issues
    #41917 and #41918) and the owner removed that update to run set16.
    Publication is not product acceptance. The
    [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.85.md), "Publication
    record", say who did and who reported each step.
  - *Open for the next release, with this release's limits as the release
    notes list them:* `deploy/publish-download-portal.ps1` fails with a relative
    script path because its parameter defaults use `$PSScriptRoot` (compute them
    in the script body); no installed server measured; "Finishing setup" and the
    update card's busy state not reached natively (mounted tests and the mock
    browser only), nor the component lock's reconnect, the spreading-domain
    checks and the HSTS time left; the resolver that answered is not named;
    the next-resolver change takes effect only after an Agent update; set16 ran
    a fixture commit, so the release preparation `5443fe055` (pins 85) is in no
    measured build; the alpha.84 baseline was a local build, not byte-identical
    to the published archive; the recovery foundation file names the defective
    candidate after a return (set12, set15, set16); set16's O1–O3; templated
    text (`component_not_installable`, roles, "rescan" outside the mail
    profiles); Arch; and every limit of the alpha.84 release above that this
    release does not address.
  - No P0 item is closed or advanced by this release or by its publication.
    P0.1–P0.5 stay **partial**; set16 is a measurement, not acceptance.
    Publishing it did not update any installed panel; only the owner starts
    that, from the panel's own update screen.

- **v0.1.0-alpha.86 is published, 2026-10-15; no installed server is updated
  yet.** Written 2026-10-15 as a candidate, amended the same day for the native
  records set17 and set17b and for its publication. The
  number v0.1.0-alpha.86 was chosen by the release preparer under the owner's
  standing instruction of 2026-10-13 (release preparation `313f3eea2`, sequence
  86 after 85, with the alpha.85 release commit `36c33c45…` as previous). It
  started with the owner's observation of 2026-10-15 during the real update of
  the second installed server to alpha.85: while the panel restarted as the
  update's plan says it will, the update page showed a warning-coloured "could
  not be read just now, so it is not known whether it has finished" notice and
  a toast saying the same with T+02:59; in substance, the owner's words: this
  looks like a problem although nothing is wrong. D-033 and D-024 apply; no
  new decision is recorded (a dated note under D-033 lists this candidate's
  application of it). The owner's reply "devam. sorun yok." of 2026-10-15
  decided that this release ships the items in hand and the second-server work
  follows. The candidate was the branch
  `fix/alpha86-update-restart-notice`, from `main` at `36c33c453`. Its product
  commits: `8e27dd0eb` and `15d80851e` (the update's own restart shown as calm
  progress inside a bound of 6 minutes from the start and at least 2 minutes
  from the first lost read, and one notice instead of two), `f89551e9b` (the
  publishing script resolves its helper-script defaults in the body),
  `0082c9d08` and `1abe1717d` (reads only while the tab is visible, and a read
  at once when it is shown again), `d2c0add01` (the page's language
  attribute, set16 O1), `151969774` and `ef7690fc0` (the 27 component names
  and descriptions in the interface language, O2), `8a5f299fa`, `8a3729cbe`
  and `7956001d0` (179 audit actions as sentences, with a Go test that derives
  the list from the source, O3), `4372fc86e` and `8fe746582` (the `system`
  actor said "System", and `system` reserved as a username,
  `USERNAME_RESERVED`), `cd2275e47`, `d2b58e7e9`, `297f1f0b1`, `00138c530`,
  `a6bdf410b` and `21f07e7a8` (no sentence asks for a rescan; the Dashboard,
  the Components page and a component's own page check an unverifiable record
  by themselves, and a held check resumes by itself), `80d763949`, `0a81043cf`
  and `370afa2c9` (the platform in `component_not_installable`, role names and
  plural requirements in mail profiles), `e2c630faa` (the Agent names the
  resolver behind the reverse DNS answer, `reverse_dns_resolver` and
  `reverse_dns_resolvers_disagree`), and `1f564fdb0`, `01861bfc9` and
  `e2853c873` (the Store's "State not known yet" and corrections from the
  fourteenth browser batch), and, after the native records, `e8aa9c5c0` (set17
  D1: the licence gate keeps its last positive decision through the update's
  restart), `b7b0f4766` (the session gate lets the update's restart own
  `503 PANEL_STARTING`) and `7265d3c99` (set17b F1: the navigation lock covers
  the restart, at the latest 6 minutes from the start; the release preparer's
  decision of 2026-10-15 under D-033 and the owner's standing instruction of
  2026-10-13, not an owner decision), all three web only. Besides: `a45c1bfcb`
  (browser batch 14;
  batch 13 is in `15d80851e`), `59e793b2b`, `389ce2831` and `155a984ea`
  (browser batch 15), `4a29f4754`, `0bf1ee601` and `1f9495f7b` (the native
  records set17 and set17b with their harness), `d72e4528a` (their intake
  corrections), `498dc49e1` (a lab test race, merged from `main`), and
  documents. No schema change, no new route
  ([release notes](docs/RELEASE-NOTES-v0.1.0-alpha.86.md)).
  - *Measured:* two native records on earlier commits of the candidate,
    QEMU/KVM guests with test-licence builds, not acceptance evidence:
    [set17](deploy/e2e/release-recovery/evidence/set17-20261015/README.md) at
    `313f3eea2` (fresh install on Debian 13; the update from alpha.85 good
    and defective on Debian 13 and Ubuntu 24.04, `update_verified` and
    `recovered`/`rollback_verified`, ledger `equal-except-volatile`; the
    candidate's own update page twice) and
    [set17b](deploy/e2e/release-recovery/evidence/set17b-20261015/README.md)
    at `ecd2a5f08` (Debian 13; a restart outage of about 3 minutes made by a
    lab delay, a lab change and not a product property). Outcome: the
    candidate's update page showed the calm restart, with 0 samples of the
    "not known" wording or the warning surface, in all five candidate runs
    (two in set17, three in set17b), where alpha.85's page showed both in all
    three control runs; set17 recorded D1 (the licence gate's dialog
    over the restart in one of two runs), not reproduced in set17b's two runs
    on a candidate carrying its fix (mechanism not established); set17b
    recorded F1 (the lock ended at T+120 s mid-outage), changed afterwards in
    `7265d3c99`, which is not measured natively. `PANEL_STARTING` never
    reached the page; the 6-minute overdue wording was not produced. The
    READMEs are the source of truth; the release notes summarise them.
  - *Component tests:* `go test -v ./cmd/panel/... ./internal/transport/...
    ./internal/auth/...` 1602 top-level tests passed, 6 skipped, 0 failed (at
    `8fe746582`, and again at `21f07e7a8` with the same counts);
    `go test ./cmd/agent/...` 1799 passed, 29 skipped, 0 failed under a clean
    mount namespace in the WSL guest (at `1abe1717d`; nothing the Agent builds
    changed after it); no Go file changed after `21f07e7a8`, so Go was not run
    again after the web-only corrections; `npm test` 1463 of 1463 (at
    `00138c530`, and again at `313f3eea2`), then 1483 of 1483 at `7265d3c99`
    (and again at `155a984ea`), and `npm run build` within budget; the three
    contract tests of the release preparation pass. Browser batch 13: three
    states of the restart notice in 8 configurations against the mock; batch
    14: 23 states in 8 configurations, six defects corrected after it, and a
    seventh (the bundle budget) found by `npm run build`; batch 15: the
    licence gate, the session gate's `PANEL_STARTING` and the lock through a
    restart, in 8 configurations.
  - *Answered here from the alpha.85 list and the owner's report:* the
    problem-looking notice during the expected restart (c); the publishing
    script's `$PSScriptRoot` defect; the install dialog's and setup's reads not
    gated on visibility; set16's O1–O3 and raw audit ids on both installed
    servers (h); templated text (`component_not_installable`, roles, "rescan"
    outside the mail profiles); the resolver that answered (in source; needs an
    Agent update). All in source with component tests; none measured natively.
  - *Publication, 2026-10-15 (UTC).* All of it by the release preparer, under
    the owner's instruction of 2026-10-15 (the merge, the repository variable,
    the tag and the portal publication are the preparer's; installed-panel
    updates remain the owner's only). Pull request #213 (CI: 24 jobs, all
    success or skipped) was squash-merged into `main` as
    `8d260f317e58bed7fcd84c6cbb01823c4fe3f166` (tree
    `5aaee3d01a4c80632ee3e1abec2c11c986da90df`). The run on the main commit
    (38795120470) concluded success, 24 jobs; the tag was pushed only after it
    finished, so the order "the run on main finished, then the tag" was
    followed. The preparer set the repository variable
    `CELIKPANEL_RELEASE_SEQUENCE` from 85 to 86 and created and pushed the
    annotated tag `v0.1.0-alpha.86` (tag object
    `8399668a3fc600ed3951c1c3c22739b3f4ffa35d`). The tag's CI run
    (38797990342) completed successfully with 24 jobs and the release was
    published at 2026-10-15T20:18:29Z as a pre-release with six assets.
    Platform archive, byte-identical to the generic archive, 66,159,282 bytes,
    SHA-256 `5949a0fd36f8a9f9f0308749962ec92c641df0e8cdbce72ed6b6316578a16a7d`,
    sequence 86. The assets were checked by the preparer from a download
    (`gh release download`; checks in the `CelikPanel-S2-Debian` guest; reported
    by the preparer, not recorded in a file here): both `.sha256` files verify;
    the manifest (332 bytes: format v2, sequence 86, version v0.1.0-alpha.86,
    commit `8d260f31…`, `published_at` 2026-10-15T19:35:12Z, linux/amd64, the
    archive's SHA-256 and size matching) and its 64-byte Ed25519 signature
    verify with `openssl pkeyutl -verify -rawin -pubin` against the tracked
    `deploy/release-signing-ed25519.pem` (SHA-256
    `7eadeb0b156f1a821575c4293fe664b44b8004bcdb5e9e770122cb5c144c68bb`, the
    same as alpha.85's); the archive has 237 members, its `libexec/get.sh` pins
    86 / v0.1.0-alpha.86 (SHA-256
    `0a71748503e8e8b67766577a269379eb48f92da968f1daf00f5f6c47a286dbf7`), its
    `release-sequence-policy` says 86 with previous 85
    `36c33c4531ee6c1306d324db7a666403176f3bf7`, its `release.commit` and
    `release.tree` equal the tag's, the binaries are go1.26.5 trimpath
    CGO_ENABLED=0, the guards returned 0, and its interface bundle is
    `web/dist/assets/app-DAGE4avW.js` (248,116 bytes, SHA-256
    `262f8434444ad325249c8949b34f9d4cd3ee7bc2839aa088986ad8a166dba33c`;
    alpha.85's was `app-Br53Jd-B.js`). Limits: the tag's files were taken with
    `git archive` on Windows, not from a clone in a build guest; the archive was
    not compared file by file with alpha.85's package. The download portal
    package was built pre-signed with `deploy/build-download-portal.sh` (no
    private key used): 132,691,628 bytes, SHA-256
    `a36496cdca0547609b12e2aaa0d103127d5ea3ed9cebd976a857dc865151e72b`, 54
    members, built twice byte-identical; `releases/latest.txt` v0.1.0-alpha.86;
    the promoter's package rules accepted it; at the tag the portal contract
    test returned 0, the public-verifier tests passed 17 of 17 and the promotion
    tests 14 of 14. No promoter rehearsal against a copy of the live site was
    made and `deploy/test-download-portal-publisher.ps1` was not run. The
    portal was published with `deploy/publish-download-portal.ps1` (absolute
    path, explicit `-Promoter` and `-PublicVerifier`, `-PreviousVersion
    v0.1.0-alpha.85 -TargetVersion v0.1.0-alpha.86 -TransferTimeoutSeconds
    1800`): `CELIKPANEL_PORTAL_UPLOAD_READY`, `CELIKPANEL_PORTAL_UPLOAD_PINNED`,
    promoter `status: committed`, previous v0.1.0-alpha.85, backup
    `httpdocs.before-v0.1.0-alpha.86.20261015T202726Z…`, public verification
    `status: ok` (26 of 26 requests), `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`;
    that invocation, with the absolute path, did not exercise the correction of
    the relative-path defect. A read from outside at 20:27:35Z:
    `releases/latest.txt` is v0.1.0-alpha.86 (it read v0.1.0-alpha.85 at
    20:24:59Z, before the publication); `get.sh` is served with
    `Strict-Transport-Security: max-age=15768000; includeSubDomains` and pins
    86; `releases/latest.json` names sequence 86, commit `8d260f31…` and SHA-256
    `5949a0fd…`. **Installed panels: not updated when this record was
    written.** Only the owner starts that, from the panel's own update screen.
    To be reported by the owner and not recorded until then: both servers'
    update result and what the update page showed during the restart (the calm
    notice, no gate dialog, the lock), the full-screen licence page during the
    update, the Agent's version, Frankfurt's setup final step after the update,
    and the output of `postconf -n >/dev/null`. Publication is not product
    acceptance. The [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.86.md),
    "Publication record", say who did and who reported each step.
  - *Open for the next release, with this release's limits as the release
    notes list them:* the
    native records measured `313f3eea2` and `ecd2a5f08`, so the F1 lock
    extension of `7265d3c99` (the lock kept past two minutes until the panel
    answers, and its changed line) is not measured natively; the session
    gate's `PANEL_STARTING` path was not exercised natively; the 6-minute
    overdue wording was not produced; Ubuntu 24.04 and Arch were not run in
    set17b, Arch and a fresh Ubuntu install in neither; the 6-minute bound
    rests on lab updates and one owner observation; the new
    update screen is seen only from the update after this one; the resolver
    sentence needs an Agent update; the audit log stores no actor kind; no
    installed server measured; and every limit of the alpha.85 release above
    that this release does not address ("Finishing setup" and the update
    card's busy state not reached natively, the recovery foundation file after
    a return, Arch, what the owner did not report after the alpha.85 update).
  - No P0 item is closed or advanced by this release or by its publication.
    P0.1–P0.5 stay **partial**. Publishing it did not update any installed
    panel; only the owner starts that, from the panel's own update screen.

- **v0.1.0-alpha.87 is published, 2026-10-16; no installed server is reported
  updated yet.** Written 2026-10-16 as a candidate and amended the same day for
  its publication. The number
  v0.1.0-alpha.87 was chosen by the release preparer under the owner's standing
  instruction of 2026-10-13 (release preparation `471377d60`, sequence 87
  after 86, with the alpha.86 release commit `8d260f31…` as previous). It is
  part 1 of the owner's goal that the second installed server (Boston, the DNS
  secondary) host websites and mail as a full peer of the first (Frankfurt,
  the DNS primary); the owner's reply "devam. sorun yok." of 2026-10-15 put
  this work after alpha.86. A read-only investigation at main `e3c8f735a` (the main of 2026-10-13) found
  eight gaps; the five that need no owner decision are corrected, and three
  owner decisions stay open for part 2: whether the primary's own setup
  carries the peer's mail host name, an editor for the infrastructure zone on
  the primary, and whether host records travel over the remote DNS connection
  automatically. Until then the record of Boston's mail host name is made by
  the owner on Frankfurt or at the DNS provider. D-021 and D-033 apply; no new
  decision is recorded (dated notes under both). The choices the release preparer
  made for part 1 (listed in the release notes, among them the "Custom setup"
  label of set18b O5) were made under D-021, D-033 and the owner's standing
  instruction of 2026-10-13; none is an owner decision, and the owner may confirm
  or change them. The candidate was the branch
  `feat/alpha87-second-server` (pull request #215), from `main` at the
  alpha.86 release commit `8d260f317`. Its product commits: `99e90ac74`
  (`POST /api/v1/setup/extend`, the extension marker and base, the state
  fields `extension` and `extension_base`), `eddc11610` (a corrected mail host
  name is saved only once its operation is admitted), `60ea75c1c` (on a DNS
  secondary the mail box names the primary and the exact record,
  `mail_dns_guidance`), `f51d98e4b` ("Extend this server's setup" from the
  ready screen and Settings, the review's three blocks, "Stop extending"; one
  typed sentence per open check), `450af0d88` and `32f0a3766` (Components
  mail through setup on a prepared server, the mail host name "Change", the
  secondary box), `c40f14f87` and `b67987865` (seven corrections from browser
  batch 16), and `6b363ac46` (set18 D1: an extension no longer opens on the
  completed run, additive `superseded`; O1: a started run names its first
  step; O3: a pressed continuation stays single-flight). Besides: `343d3eb9e`
  (the operation guidance entry), `5d54aba1e` (browser batch 16),
  `ddea67344` and `0be5c8e5a` (the native records set18 and set18b with their
  harness), `90b3fe2f2` (their intake corrections), the merge of `main`
  (`bef12820e`) and documents. No schema change (44; the extension base is one
  `panel_settings` row); nothing under `internal/` or `cmd/agent/` changed
  ([release notes](docs/RELEASE-NOTES-v0.1.0-alpha.87.md)).
  - *Measured:* two native records, QEMU/KVM guests on Debian 13 with
    test-licence builds and, for the first time in this evidence folder, a lab
    DNS responder and a lab ACME server (pebble) inside the guest, outbound
    443 refused except to the package hosts, port 25 answered by the guest's
    own Postfix; not acceptance evidence:
    [set18](deploy/e2e/release-recovery/evidence/set18-20261015/README.md) at
    `5d54aba1e` (setup to "Your server is ready" through the public DNS check
    and the trusted panel certificate; the Components mail route; the
    extension adding Core Mail to ready through the mail record wait, the mail
    certificate, the reverse DNS sentence naming 1.1.1.1 and "Finishing
    setup"; D1 recorded, the extension opening on the completed run) and
    [set18b](deploy/e2e/release-recovery/evidence/set18b-20261016/README.md)
    at `6b363ac46` (the same flow on screen with every step pressed in the
    page; D1, O1 and O3 observed fixed; no new defect; O5, the purpose label
    "Custom setup" after adding mail, recorded and left as it is). The
    READMEs are the source of truth; the release notes summarise them.
  - *Component tests:* `npm test` 1499 of 1499 (after the set18 corrections,
    and again at `bef12820e`); `go test -count=1 -v ./cmd/panel/...` 1558
    top-level tests passed, 6 skipped, 0 failed, 1675 subtests passed, at
    `bef12820e` (the same Go code as `6b363ac46`; the release preparer's measurement in the WSL
    guest, not recorded in a file), `go vet` and gofmt clean;
    the Agent was not run (unchanged). Browser batch 16: 36 states in 8
    configurations against the mock, seven defects corrected. The release
    preparation's sequence-policy contract passes ("86 -> 87"); the portal and
    signed-manifest contracts pass in the WSL guest (the release preparer's report,
    not recorded in a file).
  - *Publication, 2026-10-16 (UTC).* All of it by the release preparer, under
    the owner's instruction of 2026-10-15 (the merge, the repository variable,
    the tag and the portal publication are the preparer's; installed-panel
    updates remain the owner's only). Pull request #215 (CI: 24 jobs, all
    success or skipped) was squash-merged into `main` as
    `a8cddcb546302daa0f5eb65b18fe6b9566b69e66` (tree
    `c63a9600572cba0dc6bd19ecb0388acb45b395c4`). The run on the main commit
    (38834849023) concluded success, 24 jobs; the tag was pushed only after it
    finished, so the order "the run on main finished, then the tag" was
    followed. The preparer set the repository variable
    `CELIKPANEL_RELEASE_SEQUENCE` from 86 to 87 and created and pushed the
    annotated tag `v0.1.0-alpha.87` (tag object
    `f277e0b469acd3a33b9fb87c3327566ef1c2ba04`). The tag's CI run
    (38836331003) completed successfully with 24 jobs and the release was
    published at 2026-10-16T01:57:38Z as a pre-release with six assets.
    Platform archive, byte-identical to the generic archive, 66,182,207 bytes,
    SHA-256 `d7b33548d431c05f99e2d98d3052692647a3c662c9cb57d60fb03bf5e5a91d60`,
    sequence 87. The assets were checked by the preparer from a download
    (`gh release download`; checks in the `CelikPanel-S2-Debian` guest; reported
    by the preparer, not recorded in a file here): both `.sha256` files verify;
    the manifest (332 bytes: format v2, sequence 87, version v0.1.0-alpha.87,
    commit `a8cddcb5…`, `published_at` 2026-10-16T01:23:21Z, linux/amd64, the
    archive's SHA-256 and size matching) and its 64-byte Ed25519 signature
    verify with `openssl pkeyutl -verify -rawin -pubin` against the tracked
    `deploy/release-signing-ed25519.pem` (SHA-256
    `7eadeb0b156f1a821575c4293fe664b44b8004bcdb5e9e770122cb5c144c68bb`, the
    same as alpha.85's and alpha.86's); the archive has 237 members, its
    `libexec/get.sh` pins 87 / v0.1.0-alpha.87 (SHA-256
    `7c8823849cb2fb310b4a58d178364c9ed4d89c4d94908f0cf0856df3fb577b5d`), its
    `release-sequence-policy` says 87 with previous 86
    `8d260f317e58bed7fcd84c6cbb01823c4fe3f166`, its `release.commit` and
    `release.tree` equal the tag's, the binaries are go1.26.5 trimpath
    CGO_ENABLED=0 with no acceptance tag, the guards returned 0, and its
    interface bundle is `web/dist/assets/app-D8EjyWzW.js` (248,119 bytes,
    SHA-256 `b86955f5b8d4f1b3f0af15612c983b118037390e1cc01615cafa1ace4a184cb1`;
    alpha.86's was `app-DAGE4avW.js`). Limits: the tag's files were taken with
    `git archive` on Windows, not from a clone in a build guest; the archive was
    not compared file by file with alpha.86's package. The download portal
    package was built pre-signed with `deploy/build-download-portal.sh` (no
    private key used): 132,735,450 bytes, SHA-256
    `d7ec2b4940457d0b9bbe717d50506fd343ebed869b1f441348d670f35dbcf88c`, 54
    members, built twice byte-identical; `releases/latest.txt` v0.1.0-alpha.87;
    the promoter's package rules accepted it; at the tag the portal contract
    test returned 0, the public-verifier tests passed 17 of 17 and the promotion
    tests 14 of 14; the four portal scripts are unchanged since alpha.86. No
    promoter rehearsal against a copy of the live site was made and
    `deploy/test-download-portal-publisher.ps1` was not run. The portal was
    published with `deploy/publish-download-portal.ps1` (absolute path, explicit
    `-Promoter` and `-PublicVerifier`, `-PreviousVersion v0.1.0-alpha.86
    -TargetVersion v0.1.0-alpha.87 -TransferTimeoutSeconds 1800`):
    `CELIKPANEL_PORTAL_UPLOAD_READY`, `CELIKPANEL_PORTAL_UPLOAD_PINNED`,
    promoter `status: committed`, previous v0.1.0-alpha.86, backup
    `httpdocs.before-v0.1.0-alpha.87.20261016T020434Z…`, public verification
    `status: ok` (26 requests), `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`. A read
    from outside at 02:04:42Z: `releases/latest.txt` is v0.1.0-alpha.87 (it read
    v0.1.0-alpha.86 at 02:02:54Z, before the publication); `get.sh` is served
    with `Strict-Transport-Security: max-age=15768000; includeSubDomains` and
    pins 87; `releases/latest.json` names sequence 87, commit `a8cddcb5…` and
    SHA-256 `d7b33548…`. **Installed panels: not reported updated when this
    record was written.** Only the owner starts that, from the panel's own
    update screen. Alpha.87 came about 5.5 hours after alpha.86 and before the
    owner had reported updating any server to alpha.86, so the alpha.86
    observations are also still open; the updater's sequence floor admits an
    update from alpha.85 or alpha.86 straight to alpha.87 (the policy's
    `previous_commit` is a build-contract pin, not an install precondition;
    read from `cmd/agent/system_update_contract.go` and the absence of a
    `previous_commit` check under `cmd/`, not a measured update). To be
    reported by the owner and not recorded until then: both servers' update
    result (from whichever version), what the update page showed during the
    restart (on an update from alpha.86 the calm restart notice should be seen
    for the first time on an installed server; on an update from alpha.85 the
    page shown is alpha.85's), the full-screen licence page, the Agent's
    version, Frankfurt's setup final step, `postconf -n >/dev/null`, and whether
    "Extend this server's setup" appears on Boston's ready screen. Publication
    is not product acceptance. The
    [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.87.md), "Publication
    record", say who did and who reported each step.
  - *Open for the next release, with this release's limits as the release
    notes list them:* part 2 (three owner decisions); the secondary-DNS boxes
    not reached natively; the resolvers-disagree sentence and the slow
    "Finishing setup" variant not produced; a lab, not the public ACME and
    DNS path; Debian 13 only; observed in the raw files and not judged: a
    "not a valid FQDN" journal line at each Panel start on a web-only setup,
    `cron DEATH` lines, a "self-signed fallback" toast while a trusted mail
    certificate followed (a candidate D-033 item), and the licence gate's
    "latest access check failed" banner around setup's own planned restart
    (not covered by alpha.86's update-restart grace); O2 and O4 not judged,
    O5 left as it is by the release preparer's decision; no installed server
    measured; and every limit of the alpha.86
    release above that this release does not address.
  - No P0 item is closed or advanced by this release or by its publication.
    P0.1–P0.5 stay **partial**. Publishing it did not update any installed
    panel; only the owner starts that, from the panel's own update screen.

- **v0.1.0-alpha.88 is published, 2026-10-16; no installed server ran it.**
  Written as a candidate and amended the same day for its publication. The number
  was chosen by the release preparer under the owner's standing instruction of
  2026-10-13 (release preparation `7231afdbf`, sequence 88 after 87, with the
  alpha.87 release commit `a8cddcb5…` as previous). One subject: after the
  owner updated Frankfurt from alpha.85 to alpha.87 on 2026-10-16 and saw the
  old "connection interrupted" warning, the owner asked for one progress bar
  per step, the next appearing below, nothing alarming, and the updated state
  at the end. The candidate (branch `feat/alpha88-update-steps`, from `main`
  at `89995199f`): the Agent reads the updater's download and verification
  progress (`b1d2ee381`); the Panel declares five steps on the start and
  status answers and measures the restart into `panel_settings`
  `panel_update_last_restart` (`22cdc2c4a`); the page draws one bar per step,
  the restart as a planned step with one calm sentence and "Updated to" at the
  end (`8b96ca5ce`, `b63da83e0`); the lock sentence beside the steps is
  shortened (`07aaa50d5`). D-024, D-032 and D-033 apply; no new decision. No
  schema change (44) ([release notes](docs/RELEASE-NOTES-v0.1.0-alpha.88.md)).
  - *Measured:* web `npm test` 1523 of 1523 at `07aaa50d5`; Go at
    `b63da83e0` (panel and transport 1602 tests, 1695 subtests, 6 skipped;
    Agent 1805 tests, 2838 subtests, 29 skipped, clean namespace); browser
    batch 17 (9 states in 8 configurations, one defect fixed). **No native
    record, by the owner's instruction of 2026-10-16.**
  - *Open:* the Agent's progress read, the floor timestamp and the restart
    measurement not observed during a real update; the steps are first seen on
    the update from alpha.88 (an update to alpha.88 runs on alpha.87's page), so
    alpha.89 follows with the same code; a retry of the same release reports no
    verify boundary; no installed server measured. No P0 item is closed or
    advanced; P0.1–P0.5 stay **partial**; publication would not be acceptance.
  - *Publication, 2026-10-16 (UTC).* By the release preparer, under the owner's
    instruction of 2026-10-15; installed-panel updates remain the owner's only.
    Pull request #217 was squash-merged into `main` as
    `1cb3628ff1969f3fc2e9f0d848b7adf629a815b0` (tree
    `abc2a0a3ee177f064d6b8af8304d66ae1feb1c63`); the run on it (38865909812)
    concluded success, 24 jobs (the preparer's chain script first stopped early
    because `gh run watch` returned before the run completed, safely before any
    variable or tag step, and was resumed); the repository variable went from 87
    to 88; the annotated tag `v0.1.0-alpha.88` (object
    `851766854005a2a223edd9e097afd7853a02ff30`) was pushed after the main run;
    the tag's run (38867798325) concluded success; the release was published at
    2026-10-16T07:49:41Z as a pre-release with six assets. Checked from a
    download in the `CelikPanel-S2-Debian` guest (reported by the preparer, not
    recorded in a file here): archives byte-identical, 66,196,013 bytes, SHA-256
    `feaf77476a100425a2f048b47ece9da85a45585b5b8f3387692b497ad04a45d3`;
    manifest sequence 88 with a verifying signature (key `7eadeb0b…`); 237
    members; `libexec/get.sh` pins 88; policy 88 after 87; `release.commit` and
    `release.tree` equal the tag's; go1.26.5 trimpath CGO_ENABLED=0; interface
    `app-DAi4coqL.js` (248,222 bytes). Portal package 132,766,352 bytes, SHA-256
    `83bfe1327b4802f7c2d9b1ffdbb371227b1418a84c33a36cb8a83b502bfa63b5`, built
    twice identical, accepted by the promoter; published by the preparer
    (committed, backup `httpdocs.before-v0.1.0-alpha.88.20261016T080028Z…`,
    verification ok, 26 requests); read from outside at 08:00:37Z (latest.txt,
    get.sh pin and latest.json all 88). **Installed panels:** the owner
    started both updates from the panel's own update screen and both went
    directly from their previous version to alpha.89, so neither ran alpha.88
    (see the alpha.89 entry). Limits: tag files via `git archive` on Windows, no
    promoter rehearsal against a copy of the live site, no file-by-file
    comparison with alpha.87's package, the publisher's own test not run.
    Publication is not acceptance. The
    [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.88.md), "Publication
    record", say who did and who reported each step.

- **v0.1.0-alpha.89 is published, 2026-10-16; both installed servers were
  updated to it by the owner, directly from their previous versions.** Written as
  a candidate and amended the same day. The same product
  code as alpha.88 (`git diff --stat 1cb3628ff HEAD -- cmd internal web` is empty), released right after
  it by the owner's instruction of 2026-10-16 so that the update steps are first seen on the update from alpha.88; the number was chosen by the release preparer. Sequence 89 after 88, schema 44, no native record; P0.1–P0.5 stay **partial** ([release notes](docs/RELEASE-NOTES-v0.1.0-alpha.89.md)).
  - *Publication, 2026-10-16 (UTC).* By the release preparer, same instruction.
    Pull request #218 was squash-merged into `main` as
    `ac36fccf4e4238a8bc4624356a478ba8dab20b34` (tree
    `29f08b6bef1ca6e19c4f02890f83cfeb3f678433`); the main run succeeded; the
    variable went from 88 to 89; tag `v0.1.0-alpha.89`; the tag's run
    (38874797963) succeeded; the release was published at 2026-10-16T08:57:23Z
    with six assets. Checked from a download (preparer, not recorded in a file
    here): archives byte-identical, 66,195,105 bytes, SHA-256
    `58c6911be7a1b640b0bafb595a8c2b54451d70d8238d51b1c726a76bb7f59526`;
    manifest sequence 89 with a verifying signature; 237 members; `get.sh`
    pins 89; policy 89 after 88; `release.commit` and `release.tree` equal the
    tag's; the interface bundle is byte-identical to alpha.88's (compared
    directly). Portal package 132,763,175 bytes, SHA-256
    `bb36ebce7b52261988651d9df234ebe9c26b45ec605feacb5bda9f2da1649f1e`;
    published by the preparer (committed, backup
    `httpdocs.before-v0.1.0-alpha.89.20261016T090510Z…`, verification ok, 26
    requests); read from outside at 09:05:19Z (all 89, HSTS present).
    **Installed panels, reported by the owner (2026-10-16, two screenshots,
    about 09:30Z):** the owner started both updates from the panel's own update
    screen. Frankfurt (from alpha.87) and Boston (from the version it ran, not
    reported, alpha.85 or later) went directly to alpha.89; the sequence floor
    admits it. Both Settings, CelikPanel updates pages show current version
    v0.1.0-alpha.89 and commit `ac36fccf4e42…`, the sidebar reads build
    `ac36fccf4e42`, and a card "Updated to v0.1.0-alpha.89" lists five completed
    steps: after the reload the alpha.89 interface renders the server's step
    plan. The live step view during the restart was **not** seen (each update
    ran on the previous version's page); it is first seen on the next update,
    from alpha.89. Frankfurt's page shows "There is no new update on this
    channel." with a warning-triangle icon, a good state drawn with a warning
    icon: a D-033 item for the next release, not changed here. Not reported: the
    licence page, the Agent's version, Frankfurt's setup final step, Boston's
    "Extend this server's setup", `postconf -n`. Publication is not acceptance;
    no P0 item is closed or advanced; P0.1–P0.5 stay **partial**. The
    [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.89.md), "Publication
    record", have the detail.

- **v0.1.0-alpha.90 is published, 2026-10-16; the owner updated both installed servers to it, Frankfurt through its own recovery.** Written as a candidate and amended the same day. One correction since alpha.89 (D-033): after "Check for updates" finds nothing, Settings, CelikPanel updates says "You are on the latest version." with a check mark on the normal surface instead of "There is no new update on this channel." with a warning triangle; on the same card a found update and a readiness read in progress are neutral, and the warning mark stays only for a check that could not be read, a server that is not ready, a failed start, an earlier failed attempt and the alpha notice. Released by the owner's instruction of 2026-10-16 ("90'ı çıkar") so that the step-by-step update view is seen live when updating from alpha.89; the number was chosen by the release preparer. Sequence 90 after 89, schema 44, no migration, no native record; P0.1–P0.5 stay **partial** ([release notes](docs/RELEASE-NOTES-v0.1.0-alpha.90.md)).
  - *Publication, 2026-10-16 (UTC).* By the release preparer, under the owner's
    instruction of 2026-10-15; installed-panel updates were the owner's. Pull
    request #220 was squash-merged into `main` as
    `1743ac69edb0e5723dc60d992b53094dcc4b1431` (tree
    `bbfa5305cc8c5b6bb4a34a2e640633582dc7534b`); the main run succeeded; the
    variable went from 89 to 90; the annotated tag `v0.1.0-alpha.90` (object
    `9c98483d71b4a747f522f87c476f22125868bca7`); the tag's run succeeded; the
    release was published at 2026-10-16T14:42:18Z with six assets. Checked from
    a download (preparer, not recorded in a file here): archives byte-identical,
    66,194,918 bytes, SHA-256
    `3719aba4f60b3eb3da0762b2d1c57302b628cdb6c958d72c2a5ac0430e2ff3e1`;
    manifest sequence 90 (`published_at` 2026-10-16T13:58:20Z) with a verifying
    signature (key `7eadeb0b…`); 237 members; `get.sh` pins 90; policy 90 after
    89; `release.commit` and `release.tree` equal the tag's; interface
    `app-HNXfBLHb.js` (248,218 bytes). Portal package 132,762,586 bytes, SHA-256
    `b2a31a43d2b1e497b7dc9da53f405d79fa70d7193cb86f518f5d367e74b3acef`, 54
    members, built twice identical, accepted by the promoter, tests OK;
    published by the preparer (committed, backup
    `httpdocs.before-v0.1.0-alpha.90.20261016T145144Z…`, verification ok, 26
    requests); read from outside at 14:51:50Z (latest.txt, get.sh pin and
    latest.json all 90). **Installed panels, reported by the owner (screenshots,
    2026-10-16, the update from alpha.89):** Boston updated cleanly (card
    "Updated to v0.1.0-alpha.90", build `1743ac69edb0`, five steps, then a green
    "You are on the latest version." after "Check for updates"). Frankfurt's
    update showed a red cross at T+01:23, "reviewed updater failed: exit status
    1: Certbot renewal scheduler state could not be restored", and "Update
    verified" at T+01:39 for the same request
    (`13193201ba7a3d832bb64cc6d972f8a5`); its browser kept alpha.89's interface
    until Ctrl+Shift+R (sidebar alpha.89, "Current version" alpha.90), and after
    the reload there was no "Updated to" card because the update finished
    through the recovery record. Copying Boston's card pasted the build line
    with the short and the full id run together. Cause and correction of the
    Frankfurt failure: the alpha.92 entry. The live step view was not reported
    as seen. Publication is not acceptance; no P0 item is closed or advanced;
    P0.1–P0.5 stay **partial**. The
    [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.90.md), "Publication
    record", have the detail.
- **v0.1.0-alpha.91 is tagged and released on GitHub, 2026-10-16, and deliberately not on the download portal; no installed server ran it.** Written as a candidate and amended the same day. The second server as a full peer, part 2, after the owner's three decisions of 2026-10-16 ("önerin gibi olacak": the second server can be a full web and mail peer; the infrastructure zone is a normal entry of Domains on the primary, setup-created records kept by setup and the owner's own preserved; the second server's host records travel to the primary automatically over the existing authorized remote DNS connection, manual entry staying possible) and the owner's remark that users configure their own servers (the panel offers; the user decides). Gap 4: the peer's mail host name in the primary's plan; gap 5: the infrastructure zone in Domains with its record editor and `managed_by`; gap 6: `POST /api/v1/dns/remote/receiver/host-record` and the secondary's once-per-step request with its outcome on the setup page. The number was chosen by the release preparer under the owner's standing instruction of 2026-10-13; the eight implementation choices are the preparer's, to be confirmed. Sequence 91 after 90, schema 44, no migration, no native record by the owner's instruction of 2026-10-16; nothing measured on an installed server; P0.1–P0.5 stay **partial** ([release notes](docs/RELEASE-NOTES-v0.1.0-alpha.91.md)).
  - *Tag, 2026-10-16 (UTC).* By the release preparer, under the owner's
    instruction of 2026-10-15. Pull request #221 was squash-merged into `main`
    as `356109b532b9d0d0df5dd31fc19e9932918a9648`; the main run succeeded; the
    variable went from 90 to 91; tag `v0.1.0-alpha.91`; the tag's run
    succeeded; the GitHub release was published at 2026-10-16T15:48:29Z with six
    assets. **Not put on the portal, by the preparer's decision:** the Frankfurt
    update of alpha.89 to alpha.90 showed an updater defect that is also in
    alpha.91, so its second-server work ships in alpha.92. No asset
    verification and no portal package were made for it; the live portal went
    from alpha.90 to alpha.92, and the owner's updates went from alpha.90 to
    alpha.92. Publication is not acceptance; no P0 item is closed or advanced;
    P0.1–P0.5 stay **partial**. The
    [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.91.md), "Publication
    record", have the detail.
- **v0.1.0-alpha.92 is published, 2026-10-16; the owner updated both installed servers to it from alpha.90, Frankfurt without a failure or a recovery.** Written as a candidate and amended the same day. The Frankfurt update of 2026-10-16 (alpha.89 to alpha.90, request `13193201ba7a3d832bb64cc6d972f8a5`) died at its last step: turning `certbot.timer` back on started Certbot's catch-up renewal at once (`Persistent=true`), and the scheduler restore required the renewal service to be idle; the server's own recovery finished the update 16 s later. The updater now never stops, starts or resets the owner's renewal run (D-022, D-025): it pauses only the timers, waits read-only (at most 180 s) for a running renewal, accepts a failed last run as the owner's result and checks the services on load and enable only; the forward scheduler step has its own failure code, `update_finishing_scheduler`; while recovery owns the request the update page keeps a calm "Finishing the update" view with an additive `retrying` step, and a recovery that verifies the update is "Updated to" on the page and the update card (D-024, D-033); the build line copies as it reads. alpha.91 was tagged but not put on the portal, so alpha.92 also delivers its second-server work. Sequence 92 after 91, schema 44, no migration; one native lab record, set19 (Debian 13, QEMU, test-licence builds): the update's own timer start began the renewal and the update ended `update_verified` with no failure and no recovery; a renewal service failed before the update stayed the owner's and the update ended the same way; the page stayed calm; P0.1–P0.5 stay **partial** ([release notes](docs/RELEASE-NOTES-v0.1.0-alpha.92.md)).
  - *Publication, 2026-10-16 (UTC).* By the release preparer, same instruction.
    Pull request #222 was squash-merged into `main` as
    `961f2cb2fcaeb48c08fc58828d15fe0b231e1e1a` (tree
    `091d5fb23cb16cbd217c8c1191033185a7d50b81`); its first CI run failed in
    "Verify offline release-recovery fixture contracts (no VM)" (the harness's
    mirrored code lists lacked `update_finishing_scheduler`), corrected in
    `5f662635f`, then 24 of 24; the main run succeeded; the variable went from
    91 to 92; the annotated tag `v0.1.0-alpha.92` (object
    `16a8a961aa9f06948902e4c972c4ce6603cc50fc`); the tag's run succeeded; the
    release was published at 2026-10-16T18:51:22Z with six assets. Checked from
    a download (preparer, not recorded in a file here): archives
    byte-identical, 66,240,132 bytes, SHA-256
    `3e243da119a252988df80745d77f3e500b6856c60717fa4b2b8f94e1e54e4795`;
    manifest sequence 92 (`published_at` 2026-10-16T18:09:41Z) with a verifying
    signature (same key); 241 members; `get.sh` pins 92; policy 92 after 91;
    `release.commit` and `release.tree` equal the tag's; the archive's
    `deploy/panel-tls-snapshot.sh` contains `_panel_tls_wait_service_idle` and
    `_panel_tls_note_owner_failed_renewal`, `update.sh` contains
    `update_finishing_scheduler`; interface `app-DomwK8kh.js` (248,892 bytes).
    Portal package 132,855,924 bytes, SHA-256
    `809e4f501a020ee54a847c580406f8698d1eb0809aa287be27316f00dd72ffcd`, 54
    members, built twice identical, accepted by the promoter, tests OK;
    published by the preparer with `-PreviousVersion v0.1.0-alpha.90` (the live
    portal never served alpha.91): committed, backup
    `httpdocs.before-v0.1.0-alpha.92.20261016T185901Z…`, verification ok, 26
    requests; read from outside at 18:59:09Z (all 92). **Installed panels,
    reported by the owner (two screenshots, about 19:10Z, the update from
    alpha.90):** both show current version v0.1.0-alpha.92, commit
    `961f2cb2fcae…`, sidebar build `961f2cb2fcae` and a card "Updated to
    v0.1.0-alpha.92" with five completed steps, Frankfurt too: no failure and no
    recovery this time (one update each; not acceptance of the Certbot
    correction). What the page showed during the update (the live step view
    drawn by alpha.90's page) was not reported. Not reported: Frankfurt's
    Domains "Infrastructure zone" row, Boston's mail extension with the peer
    host record, the licence page, the Agent's version, `postconf -n`.
    Publication is not acceptance; no P0 item is closed or advanced; P0.1–P0.5
    stay **partial**. The
    [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.92.md), "Publication
    record", have the detail.
- **v0.1.0-alpha.93 is published, 2026-10-16; the installed servers had not been updated to it when this was written.** Written as a candidate and amended the same day. Six small corrections from the owner's screenshots of both installed servers on alpha.92 (2026-10-16), each decided by the owner the same day (D-024, D-032, D-033): Core Mail is verified when a larger verified profile containing all of its components (Webmail, Spam-Protected Mail) proves the same reconciliation on the same scan, so Frankfurt's Core Mail no longer asks for Repair (component state alone still proves nothing; a running or failed own attempt keeps its state); "Repair webmail" is drawn like Manage and is amber only when the server reports a webmail problem; the Dashboard says "Mail is installed and verified on this server."; a mail profile with only web-server parts present is "Not installed", not "Partially installed" (Boston); Recent activity names a mail profile prepared during setup; counts are pluralised ("1 item"; Turkish "1 öğe"). The number was chosen by the release preparer under the owner's standing instruction of 2026-10-13. Sequence 93 after 92, schema 44, no migration, no native record by the owner's instruction of 2026-10-16; nothing measured on an installed server; P0.1–P0.5 stay **partial** ([release notes](docs/RELEASE-NOTES-v0.1.0-alpha.93.md)).
  - *Publication, 2026-10-16 (UTC).* By the release preparer, under the owner's
    standing instruction; installed-panel updates are the owner's. Pull request
    #224 was merged into `main` as `0897ee9238bdfee295149adfe8b16968dd6fe0de`.
    The release chain's first run tagged the wrong commit (the merge was refused
    because the pull request had conflicts and the script carried on); CI's
    policy guard rejected it ("tag does not match policy version"), no release
    was created, the tag was deleted and the chain script now stops unless the
    pull request is merged, `main` equals its merge commit and `main`'s policy
    version equals the tag. The second run produced the annotated tag
    `v0.1.0-alpha.93` (object `c64b60021c3fc6b6bb506e99bdaf6b1354f531cf`, tree
    `7b18e5252045eef74264a946d41efcbbc927b545`) and a pre-release published at
    2026-10-16T22:04:09Z with six assets. Checked from a download in the WSL
    guest `CelikPanel-S2-Debian` (preparer, not recorded in a file here):
    archives byte-identical, 66,240,206 bytes, SHA-256
    `887fbe30a29c6fa364bfafc44ec676414c32e41758417738ff4cecc287f9fc39`;
    manifest sequence 93 (`published_at` 2026-10-16T21:21:23Z) with a signature
    verified by `openssl pkeyutl -verify -rawin -pubin` (key `7eadeb0b…`); both
    content guards 0; Go go1.26.5, CGO off, trimpath; `get.sh` pins 93; policy
    93 after 92 (`961f2cb2…`); interface `app-BskYbaLr.js` (248,904 bytes).
    Portal package 132,853,434 bytes, SHA-256
    `b27504acc26d7c291d7e0ec3ebfb051ac04996b27af65e78e99c3a0ea934f83c`, 54
    entries, built twice identical; contract test 0, public verifier 17 tests,
    promotion 14 tests; published by the preparer with previous
    v0.1.0-alpha.92: committed, backup
    `httpdocs.before-v0.1.0-alpha.93.20261016T221039Z…`, verification 26 of 26
    requests, `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`; read from outside after the
    publication (`latest.txt` v0.1.0-alpha.93, `latest.json` sequence 93).
    **Installed panels:** Boston and Frankfurt were on alpha.92 when this was
    written; the owner had not yet updated either, so nothing from an installed
    server is recorded. Publication is not acceptance; no P0 item is closed or
    advanced; P0.1–P0.5 stay **partial**. The
    [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.93.md), "Publication
    record", have the detail.
- **v0.1.0-alpha.94 is published, 2026-10-17; the installed servers had not been updated to it when this was written.** Written as a candidate and amended the same day. Ready bundles (owner decision of 2026-10-17, D-034): shortcuts over the catalogue's own components, not store products. The three mail stack cards at the top of Components are replaced by one "Ready bundles" line at the head of each category (mail through the existing mail profiles; a PostgreSQL and a MariaDB bundle with phpPgAdmin and phpMyAdmin as add-ons; Nginx + PHP-FPM), derived by the Panel from the same scan and mail profiles; a database or web bundle installs its missing components one at a time through the ordinary component install, stops at the first failure with that component's guidance and resumes only on the owner's Continue. The Dashboard's Mail stacks card is replaced by one calm Ready bundles card. The Components colour corrections of the design review of 2026-10-16 are applied as existing DESIGN.md rules (neutral row icons at rest, four status-dot tones with a red stopped service, outlined row Install, a one-line healthy firewall, line icons from one map, fixed columns, 44 px row actions on a phone). The number was chosen by the release preparer under the owner's standing instruction of 2026-10-13. Sequence 94 after 93, schema 44, no migration, no new Agent job kind, no native record by the owner's instruction of 2026-10-16; nothing measured on an installed server; P0.1–P0.5 stay **partial** ([release notes](docs/RELEASE-NOTES-v0.1.0-alpha.94.md)).
  - *Publication, 2026-10-17 (UTC).* By the release preparer, under the owner's
    standing instruction; installed-panel updates are the owner's. Pull request
    #226 was merged into `main` as `d506a05e8c003dffee8de2e1268402865520bd6b`.
    The release sequence variable moved 93 to 94 before the tag was made; the
    main run and the tag run both succeeded and the release chain ran cleanly
    (no incident). The annotated tag `v0.1.0-alpha.94` (object
    `d17aa39f13568a6254eeb5f1ab271eccff5eb5be`, tree
    `7c1fd69a4dd1c43953037a344f7850dc150922b6`) points at the release commit; the
    pre-release was published at 2026-10-17T00:30:13Z with six assets. Checked
    from a download in the WSL guest `CelikPanel-S2-Debian` on 2026-10-17
    (preparer, not recorded in a file here): archives byte-identical, 66,259,323
    bytes, SHA-256
    `bec3c015317fecc226d0a282ecf7e30547e305a621e7fa70943947c6ef0a6788`; manifest
    sequence 94 (`published_at` 2026-10-16T23:46:25Z) with a signature verified by
    `openssl pkeyutl -verify -rawin -pubin` (key `7eadeb0b…`); both content
    guards 0; Go go1.26.5, CGO off, trimpath; `get.sh` pins 94; policy 94 after
    93 (`0897ee92…`); interface `app-C9mMpV6A.js` (249,028 bytes). Portal package
    132,891,376 bytes, SHA-256
    `b493b72b09e49301fdce059a52ad2d0b92f892dd0e82c1ce1f1550c4b6dcf215`, 54
    entries, built twice identical; contract test 0, public verifier 17 tests,
    promotion 14 tests; published by the preparer at about 00:48Z with previous
    v0.1.0-alpha.93: committed, backup
    `httpdocs.before-v0.1.0-alpha.94.20261017T004816Z…`, verification 26 of 26
    requests, `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`; read from outside after the
    publication (`latest.txt` v0.1.0-alpha.94, `latest.json` sequence 94).
    **Installed panels:** Boston and Frankfurt were on alpha.92 when this was
    written; the owner had not yet updated either, and had not reported updating
    to alpha.93 either, so nothing from an installed server is recorded for
    alpha.93 or alpha.94. Three small items found in review are left open for a
    later release (see the release notes, "Not done"). Publication is not
    acceptance; no P0 item is closed or advanced; P0.1–P0.5 stay **partial**. The
    [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.94.md), "Publication
    record", have the detail.
- **v0.1.0-alpha.95 is published, 2026-10-17; no installed server has been updated to it.** Written as a candidate and amended the same day. Written on the branch `fix/alpha95-bundle-consistency` from `main` at the alpha.94 release commit `d506a05e8c003dffee8de2e1268402865520bd6b`. The owner looked at Components and the Dashboard on Boston and Frankfurt (alpha.94) and said "ok. sorunları tekrar değerlendir ve düzelt" (owner decision of 2026-10-17, D-034 amendment). Every Components category now shows the same ready bundles in the same order on every server, with the state on each chip; this withdraws alpha.94's "installed line plus at most one more offer" rule (the release preparer's mistake), which hid the MariaDB bundle on Boston and Core Mail on Frankfurt and made the Dashboard count differ from the list. One counting rule for the card and the chips (add-ons included, blocked excluded, "included" counts as installed). Installed chips open a dialogue with Repair (mail) or Verify (components). The three review items of alpha.94 are closed (the step gate's unverified flag, Verify held while a component operation runs, "Checking the server before installing X…" until the request is accepted). Row actions share one outlined icon button with a stop-sign Stop icon; the desktop version column of dashes is gone because the Panel reads versions only for PHP-FPM and Node.js (no new Agent RPC; **open item: read installed package versions for every component**); Roundcube leftovers get a muted note and a "Clean up leftovers…" confirmation listing the Agent's paths, offered on the row only when the Panel's own audit record shows an unfinished Roundcube install or removal (the Panel still cannot see the disk) and always on Roundcube's own page; sidebar counts are plain numbers; the Dashboard Domains tile and the sidebar Domains badge count domains plus the infrastructure DNS zones the Domains page lists with one helper, so tile, badge and page agree. An independent review of the candidate found ten problems, fixed in the candidate (D-034 amendment): leftovers only with a Panel record, an installed-bundle dialogue that describes the bundle, honest lines under the chips, "included" only for a bundle that is itself verified with no failed or running attempt, one Domains count, one Dashboard line per unverified bundle with an attempt, blocked chips as quiet buttons that show their reason, Verify usable on a busy host lock or package manager, the wording "2/3 · installing PHP-FPM" and "n of m installed", and the install form for a mail chip that says Install. Evidence on that tree: web `npm test` 1599 passed, `npm run build` succeeded; Go `./cmd/panel/` and `./internal/...` 7124 passed, 0 failed, 44 skipped; browser batch 20 was not re-run after the review fixes. Sequence 95 after 94, schema 44, no migration, no Agent change, no new Agent job kind, updater unchanged, so no native record; nothing measured on an installed server; P0.1–P0.5 stay **partial** ([release notes](docs/RELEASE-NOTES-v0.1.0-alpha.95.md)).
  - *Publication, 2026-10-17 (UTC).* By the release preparer, under the owner's
    standing instruction; installed-panel updates are the owner's. Pull request
    #228 was merged into `main` as `5f3cb1a2fa336c529740a20e9a543b8ac086dc8d`.
    The release sequence variable moved 94 to 95 before the tag was made; the
    main run and the tag run both succeeded and the release chain ran cleanly
    (no incident). Two independent reviews came before the release: the first
    found ten problems (all fixed), the second found it release-ready; the
    release preparer also bounded the new Roundcube-record read to the newest
    20,000 audit entries. The annotated tag `v0.1.0-alpha.95` (object
    `44764f09aa74546bb5b5704fabde8bf1930fc803`, tree
    `0e9d3c486cae7250c4d4c4d525d50fd37c56920a`) points at the release commit; the
    pre-release was published at 2026-10-17T11:01:22Z with six assets. Checked
    from a download in the WSL guest `CelikPanel-S2-Debian` on 2026-10-17
    (preparer, not recorded in a file here): archives byte-identical, 66,259,462
    bytes, SHA-256
    `9d9116f3199f453c508a605403cf4e6c63c099145dbef0b98cc402abc0852ef5`; manifest
    sequence 95 (`published_at` 2026-10-17T10:22:04Z) with a signature verified by
    `openssl pkeyutl -verify -rawin -pubin` (key `7eadeb0b…`); both content
    guards 0; Go go1.26.5, CGO off, trimpath; `get.sh` pins 95; policy 95 after
    94 (`d506a05e…`); interface `app-DU840jYm.js` (250,651 bytes). Portal package
    132,890,919 bytes, SHA-256
    `4f11dc01376626e6db9160f4716b65fa044b4084bd9b24991bced6b5a9985ca1`, 54
    entries, built twice identical; contract test 0, public verifier 17 tests,
    promotion 14 tests; published by the preparer at about 11:09Z with previous
    v0.1.0-alpha.94: committed, backup
    `httpdocs.before-v0.1.0-alpha.95.20261017T110941Z…`, verification 26 of 26
    requests, `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`; read from outside after the
    publication (`latest.txt` v0.1.0-alpha.95, `latest.json` sequence 95).
    **Installed panels:** the owner updated Boston and Frankfurt to alpha.94 on
    2026-10-17 from the panel's own update screen and sent Dashboard and
    Components screenshots (both build `d506a05e8c00`); those screenshots are what
    alpha.95 corrects. One screenshot of Boston's Components page was a stitched
    full-page capture with repeated headings; normal screenshots showed the page
    intact, so it is not recorded as a defect. Nothing from alpha.95 on an
    installed server is recorded. Small items are left open for a later release
    (see the release notes, "Not done"). Publication is not acceptance; no P0
    item is closed or advanced; P0.1–P0.5 stay **partial**. The
    [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.95.md), "Publication
    record", have the detail.
- **v0.1.0-alpha.96 is published, 2026-10-17; no installed server has been updated to it.** Written as a candidate and amended the same day. Written on 2026-10-17 on the branch `feat/alpha96-update-notice` from `main` after the publication record of alpha.95 (the alpha.95 release commit is `5f3cb1a2fa336c529740a20e9a543b8ac086dc8d`). While updating to alpha.95 the owner asked, in the owner's own words, "belirli periodlarda güncellemeleri kontrol etmeli ve güncelleme var diye uyarmalı. güncelleme konusunda yardımcı olmalı." (it should check for updates at regular intervals and warn that an update exists; it should help with the update; D-035). The Panel now looks by itself: a read-only release check about 2 minutes after it starts and then every 12 hours, bounded at 40 seconds, with a back-off of 1 hour, 3 hours and then the 12-hour period after a failure, skipped (not counted as a failure, kept in memory only) while an update start was admitted in the last hour, while the server reports a change in progress, while server setup is changing the server, or when the Agent does not answer; the result is stored in the Panel's settings table (no schema change), never while an update is admitted or running (kept in memory until the next idle pass) and shown to administrators only, as a small sidebar link, one quiet row at the top of the Dashboard with "Remind me later" (24 hours in that browser) and a dot in the Settings navigation, never as an alarm colour and never for a failed check outside the update card. The owner can switch the schedule off in Settings → CelikPanel updates (on by default). The update card opens knowing the stored result, has one status line, at most one notice about an earlier attempt, a plain "Before you update" list and one filled "Update to …" button; the duplicate rows and the second amber box the owner's Frankfurt screenshot showed are gone. Nothing updates by itself: only an administrator starts an update from the panel's own update screen. API: the read is `GET /api/v1/panel/update/discovery` (a separate path, because `/update/status` already answers one update request's status), with `PUT` for the switch. Two recovery-tool steps (`mode`, `owner`) that had no words now have English and Turkish texts, and a generic reason shows the server's first diagnostic line under it. The owner's observation that Frankfurt's update to alpha.95 stopped in its read-only check is recorded with what is known (the server stayed on alpha.94; the reason shown was the generic one; the cause is **not known** and no cause is guessed; the Details text is pending from the owner). Four alpha.95 open items are closed (Verify held while the server is not ready for any reason; the Roundcube cleanup record takes the newer of the Panel's audit entry and the webmail profile's last attempt; `?cleanup=roundcube` is removed from the address after the confirmation opens; dialog footer buttons at least 44 px on phones), and browser batch 21 replaces the batch 20 that was not re-run after alpha.95's review (result in the release notes). Sequence 96 after 95, schema 44, no migration, no Agent change, no new Agent job kind, the updater's mutation path unchanged, so no native record (owner instruction of 2026-10-16). Nothing measured on an installed server; the scheduled check has not run against a real Agent or the real release server; **open items: read installed package versions for every component; the cause of Frankfurt's alpha.95 preflight stop**. P0.1–P0.5 stay **partial**; no P0 item is closed or advanced ([release notes](docs/RELEASE-NOTES-v0.1.0-alpha.96.md)).
  - *Publication, 2026-10-17 (UTC).* By the release preparer, under the owner's
    standing instruction; installed-panel updates are the owner's. Pull request
    #230 was merged into `main` as `08faa91e5a8c6622072b40f0f87c9c388035c9a3`.
    The release sequence variable moved 95 to 96 before the tag was made; the
    main run and the tag run both succeeded. Two independent reviews came before
    the release: the first found 12 problems (among them that the scheduled check
    wrote the panel database during an update's read-only check; fixed), the
    second found it release-ready and two cleanups it suggested were done. The
    release chain had two incidents, neither of which affected a release: the
    first CI run failed two release-recovery harness tests (the harness mirrors
    the update card's Turkish text and outcome logic, and the new "denetle"
    wording and a changed expression had not been mirrored there; fixed on the
    branch); then a helper's harness run left a stray working-tree setting in
    the shared repository's git configuration, which made git unusable on the
    preparer's machine and timed the chain out (that one line was removed and
    the chain run again). The annotated tag `v0.1.0-alpha.96` (object
    `61eb922045079c0828e4872ad90d1b76d39007c2`, tree
    `aa73450d100c10e2a8fccdc45862e8da0deb5a9e`) points at the release commit; the
    pre-release was published at 2026-10-17T18:03:34Z with six assets. Checked
    from a download in the WSL guest `CelikPanel-S2-Debian` on 2026-10-17
    (preparer, not recorded in a file here): archives byte-identical, 66,291,958
    bytes, SHA-256
    `eeb14706f7dc57f1824ff2f22f3794d0e65adbb7d456000e978f6b3ebc5fac02`; manifest
    sequence 96 (`published_at` 2026-10-17T17:22:53Z) with a signature verified
    by `openssl pkeyutl -verify -rawin -pubin` (key `7eadeb0b…`); both content
    guards 0; Go go1.26.5, CGO off, trimpath; `get.sh` pins 96; policy 96 after
    95 (`5f3cb1a2…`); interface `app-BNx0yp-r.js` (256,533 bytes). Portal package
    132,959,242 bytes, SHA-256
    `890ef8f1c90b960b9935b5207ef4d5ec624d368b800b525e372fc1b80868b730`, 54
    entries, built twice identical; contract test 0, public verifier 17 tests,
    promotion 14 tests; published by the preparer at about 18:10Z with previous
    v0.1.0-alpha.95: committed, backup
    `httpdocs.before-v0.1.0-alpha.96.20261017T181008Z…`, verification 26 of 26
    requests, `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`; read from outside after the
    publication (`latest.txt` v0.1.0-alpha.96, `latest.json` sequence 96).
    **Installed panels:** on 2026-10-17 the owner started the updates of Boston
    and Frankfurt to alpha.95 from the panel's own update screen. Frankfurt's
    update stopped in the read-only check before changing anything (a read-only
    check could not verify the current installation); the server stayed on
    alpha.94 and the owner was asked for the Details text, which had not arrived
    when this was written; the cause is **not known**. Boston's result had not
    been reported. The owner asked for periodic update checks, an update notice
    and help with updating; alpha.96 is that work. Nothing from alpha.96 on an
    installed server is recorded, and alpha.96 cannot announce itself to a panel
    still on alpha.95 (the scheduled check exists only from alpha.96 on). Open
    after publication: the cause of Frankfurt's stop; the Turkish screen
    catalogues are nearly full and must be split before more text is added; a
    manual check result held in memory while the server is busy is lost on a
    restart; nothing measured on an installed server or against the real release
    server; browser batch 21 was not re-run after the last review corrections;
    reading installed package versions for every component. Publication is not
    acceptance; no P0 item is closed or advanced; P0.1–P0.5 stay **partial**.
    The [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.96.md), "Publication
    record", have the detail.
- **v0.1.0-alpha.97 is published, 2026-10-21; its versions have not yet been seen on an installed server.** Written as a candidate and amended the same day. Written on the branch `feat/alpha97-component-versions` from `main` after the publication record of alpha.96 (the alpha.96 release commit is `08faa91e5a8c6622072b40f0f87c9c388035c9a3`). Four things. (1) **Installed package versions for every component** (D-036; the open item of the D-034 amendment): a new read-only Agent capability, `Agent.InstalledPackageVersionsV1`, asks the system package database once per component scan (`dpkg-query -W` on Debian/Ubuntu, `pacman -Q` on Arch; fixed argv, 10-second timeout, output ceiling, no network, no lock taken) and never while a package operation runs (it reads the process and lock tables first and answers busy; the Panel then keeps the previous versions, marked as kept). The Panel admits it as a read, stores it with the existing scan cache as an additive field (old rows read as unknown; no schema change) and shows the upstream short form on the Components rows (a desktop column only when at least one version is known; under the description on a phone) and the full version with its source in the header of every component page; packages that differ say "several versions"; unknown says nothing. (2) **The screen catalogue is split** into nine parts per locale (setup, sites, siteConfig, dnsCertificates, components, mailDatabases, security, dashboard, settings), each with its own bundle budget set with at least 25% headroom; keys, `t()` and the TypeScript parity typing are unchanged and a runtime test reads every key of every part in both languages. (3) **Why Frankfurt's alpha.95 update stopped, confirmed:** the owner's read-only commands returned the stored line `code=package_manager_busy state=unchanged` (Debian's automatic package updates were running, 2026-10-17T12:25:23Z); nothing was changed. The page said only the generic reason for four reasons in how the reason reached it (OPERATION-GUIDANCE, "Why the alpha.95 stop on Frankfurt showed no reason"); the candidate names a busy package manager calmly in the stop dialog and in the update card's notice (whose readiness re-read says when the package manager is free), keeps a bounded sanitized diagnostic with a preflight stop, gives the `compatibility` step words and never shows the generic reason while a step's words are loading. (4) Browser batches 19 and 20 report versions only as the new fields would (sample Debian 13 and Ubuntu 24.04 strings), and batch 22 draws the versions. An Agent change (read-only capability, RPC policy), but the updater's mutation path is unchanged, so no native record (owner instruction of 2026-10-16). Corrected the same day after an independent review: every dpkg installed state counts, the query is killed at its output ceiling and runs with a fixed environment, the lock-table read is bounded, a stale pacman lock no longer means busy for ever, a reading kept for more than a day adds a short line, the page's scan reads the versions outside the mutation lease, and a stop reason waits at most 10 seconds for its words (the new reasons are screen copy now). Sequence 97 after 96, schema 44, no migration. Nothing measured on an installed server. P0.1–P0.5 stay **partial**; no P0 item is closed or advanced ([release notes](docs/RELEASE-NOTES-v0.1.0-alpha.97.md)).
  - *Publication, 2026-10-21 (UTC).* By the release preparer, under the owner's
    standing instruction; installed-panel updates are the owner's. Pull request
    #232 was merged into `main` as `0c1a8917ef3f8141702fa41ae085f64d62a713f0`.
    The release sequence variable moved 96 to 97 before the tag was made; the
    main run and the tag run both succeeded and the release chain ran cleanly.
    Three independent review rounds came before the release; their findings were
    fixed (held dpkg states, the output-cap label and real-process tests, a
    reason line that could wait for ever, gaps in the sanitizer's path handling,
    and the note on the alpha.97 to alpha.96 Store decoder). The annotated tag
    `v0.1.0-alpha.97` (object `e5c64bcc3569513050ebfc89c01185a69cabbfb0`, tree
    `67db021959466f61a2defc232194d897c1eb9cb7`) points at the release commit;
    the pre-release was published at 2026-10-21T20:24:20Z with six assets.
    Checked from a download in the WSL guest `CelikPanel-S2-Debian` on
    2026-10-21 (preparer, not recorded in a file here): archives byte-identical,
    66,312,385 bytes, SHA-256
    `3784fa392b016a9fbd18ffc372f7017c8c2aab5d3643bf319c25e53514800aa3`; manifest
    sequence 97 (`published_at` 2026-10-21T19:40:33Z) with a signature verified
    by `openssl pkeyutl -verify -rawin -pubin` (key `7eadeb0b…`); both content
    guards 0; Go go1.26.5, CGO off, trimpath; 257 members; `get.sh` pins 97;
    policy 97 after 96 (`08faa91e…`); interface `app-Ckmq5jcD.js` (256,924
    bytes); `bin/agent` contains `InstalledPackageVersionsV1`. Portal package
    132,999,066 bytes, SHA-256
    `61ade15eee9ecd7e136d0eee599534a96c628d6bb38ae2365c0c74f56e339197`, 54
    entries, built twice identical; contract test 0, public verifier 17 tests,
    promotion 14 tests; published by the preparer at about 20:36Z with previous
    v0.1.0-alpha.96: committed, backup
    `httpdocs.before-v0.1.0-alpha.97.20261021T203644Z…`, verification 26 of 26
    requests, `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`; read from outside after
    the publication (`latest.txt` v0.1.0-alpha.97, `latest.json` sequence 97).
    **Installed panels and the owner's observations:** on 2026-10-21 the owner
    sent a screenshot of Settings that shows Boston on v0.1.0-alpha.96 (build
    08faa91e5a8c). For Frankfurt's alpha.95 stop the owner ran the two read-only
    commands given on 2026-10-21; the stored line was `!!
    CELIKPANEL_UPDATE_FAILURE code=package_manager_busy state=unchanged
    reason=the host package manager is active detail=` (2026-10-17T12:25:23Z):
    Debian's automatic package updates were running, nothing changed on the
    server, and alpha.97 makes the screen say so. Frankfurt's update after that
    was not reported when this was written. The owner also renamed the GitHub
    account (celikbros to alicelik77); the repository is now
    `alicelik77/celikpanel`, and the old `celikbros/celikpanel` name redirects
    permanently. The versions that alpha.97 reads have not yet been seen on an
    installed server. Open after publication: the versions on Boston and
    Frankfurt (the open item closes only when the owner sees them); the critical
    boot path has 1.8 KiB of budget left; the public portal still links
    `celikbros/...` GitHub addresses (they redirect; to be updated when the
    portal next changes); the menu-layout proposal for Settings awaits the
    owner's decision. Publication is not acceptance; no P0 item is closed or
    advanced; P0.1–P0.5 stay **partial**. The [release
    notes](docs/RELEASE-NOTES-v0.1.0-alpha.97.md), "Publication record", have
    the detail.
- **v0.1.0-alpha.98 is published, 2026-10-22; nothing from it is on an installed server yet.** Written as a candidate and amended the same day. Written on the branch `feat/alpha98-menu-layout` from `main` after the publication record of alpha.97 (the alpha.97 release commit is `0c1a8917ef3f8141702fa41ae085f64d62a713f0`). **Navigation only** (D-037): every page is where its name says it is. The owner asked on 2026-10-21 whether everything in Settings was about settings ("ayarlardaki bu alt menüdeki her şey ayarlar ile mi ilgili?"), said that every operation's place must be right and that everyone should find what they look for easily, and on 2026-10-22, after a mockup and one second-thought revision, approved the draft ("menu düzeni taslağı ok."). (1) **Server** gains three pages: **DNS and peer servers** (`/dns-infrastructure`; was Settings → DNS infrastructure), **Security** (`/security`: the firewall box with its settings, Fail2ban's state read from the stored component record with a link to its component page, and the read-only exposed-services audit that was Settings → Server security) and **Maintenance** (`/maintenance`; was Settings → System databases). (2) **Settings keeps four things:** Panel address and HTTPS (was "Panel HTTPS"), License, CelikPanel updates and Server setup; no administrator-wide policy section was invented because no such setting exists. (3) **My account** (`/account`, first in the personal menu at the top right) holds the two-factor panel that was Settings → Account security and a Password card that opens the same password dialog; resellers and customers, whose only Settings section was their own account, no longer see an empty Settings. (4) **Old links keep working:** every `/settings?section=` address is replaced by its new page, `/settings` for a reseller or a customer goes to `/account`, and the panel's own links, guidance texts and the server's guidance action URLs (Go) name the new places directly. (5) The second thoughts the owner approved: Import stays under Server, Server setup stays in Settings, and Store and VPN stay under Hosting because resellers and customers use them. (6) The public portal's GitHub links now point to `github.com/alicelik77/...` after the account rename (they take effect when the portal is next published). **No API, Agent, updater, schema, role, polling or component behaviour changed**, so no native record (owner instruction of 2026-10-16). Schema 44, no migration. Evidence on the candidate tree: web 1697 passed (1675 on alpha.97) with new tests in `web/tests/menu-layout-alpha98.test.mjs`; Go 7156 passed, 0 failed; release-recovery harness 1109 tests OK (1 skipped) and the release sequence policy contract in a fresh `archlinux` clone; browser batch 23 looked at twice (a running Fail2ban drawn as stopped, the firewall line's link still labelled "Settings" and "firewall" on Turkish audit rows were corrected); critical boot path 329.16 of 361 KiB raw and 100.37 of 110 KiB gzip after a review round moved the coded refusals only screens show into an "errors" catalogue part (360.75 before; ceiling not raised). The same review round gave the firewall box its own module, one running rule for every screen ("active (exited)" is not running), the remaining old place names in texts, and an honest refusal for the certificate's contact email, which no screen can change yet (D-037). **The owner's observation of alpha.97 on Boston (2026-10-22):** the owner's screenshot shows Boston on alpha.97 with real versions on Components (PowerDNS 4.8.3, Nginx 1.24.0, PostgreSQL 16.15, certbot 2.9.0, Fail2ban 1.0.2, nftables 1.0.9, cron 3.0pl1, Node.js 24.21.0): the first measurement of D-036 on an installed server. Frankfurt's alpha.97 state was not reported. Open: the new layout is seen on no installed server; Frankfurt's versions; **no screen changes the administrator's own email (the certificate's contact); open sessions, named in the mockup, are not built**. The alpha.97 open items "the public portal still links `celikbros/...` addresses" and "the Settings menu-layout proposal awaits the owner's decision" are answered in source by this candidate. A candidate is not acceptance; P0.1–P0.5 stay **partial**; no P0 item is closed or advanced ([release notes](docs/RELEASE-NOTES-v0.1.0-alpha.98.md)).
  - *Publication, 2026-10-22 (UTC).* By the release preparer, under the owner's
    standing instruction; installed-panel updates are the owner's. This is the
    first release made fully under the owner's own GitHub identity: on
    2026-10-21/22 the owner gave the `momerefe` account write access and logged
    the GitHub CLI in as `momerefe`, so the release commit on `main`, the
    annotated tag and the pushes are by Mehmet Ömer Efe Çelik
    <momerefe@gmail.com>. Pull request #234 was merged into `main` as
    `c249a9ba236212bfcdf6eddb590f55bccc5bac9c`. The release sequence variable
    moved 97 to 98 before the tag was made; the main run and the tag run both
    succeeded and the release chain ran cleanly. One independent review came
    before the release (12 findings and one more, all fixed), and a re-check
    found it release-ready. The annotated tag `v0.1.0-alpha.98` (object
    `8696ddbc3880bf2fd2cf794f0c1cc03e27065c86`, tree
    `838d69121bf3213d7a71ec6fbf7437f7575413aa`, tagger Mehmet Ömer Efe Çelik)
    points at the release commit; the pre-release was published at
    2026-10-22T01:01:25Z with six assets. Checked from a download in the WSL
    guest `CelikPanel-S2-Debian` on 2026-10-22 (preparer, not recorded in a file
    here): archives byte-identical, 66,317,470 bytes, SHA-256
    `23820e87c8266e8321937ae9a2ea2a4b9864b1fd6fa30dace900836365948279`; manifest
    sequence 98 (`published_at` 2026-10-22T00:15:48Z) with a signature verified
    by `openssl pkeyutl -verify -rawin -pubin` (key `7eadeb0b…`); both content
    guards 0; Go go1.26.5, CGO off, trimpath; 267 members; `get.sh` pins 98;
    policy 98 after 97 (`0c1a8917…`); interface `app-qbukM16Q.js` (258,759
    bytes). Portal package 133,007,110 bytes, SHA-256
    `1cb3374ee47f73f3b45a2b5a9ce12888bda0dd59d9a2ef2bb3a0ef64de416174`, 54
    entries, built twice identical; its pages link only
    `github.com/alicelik77/...`; contract test 0, public verifier 17 tests,
    promotion 14 tests; published by the preparer at about 01:11Z with previous
    v0.1.0-alpha.97: committed, backup
    `httpdocs.before-v0.1.0-alpha.98.20261022T011052Z…`, verification 26 of 26
    requests, `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`; read from outside after
    the publication (`latest.txt` v0.1.0-alpha.98, `latest.json` sequence 98; the
    live home page links `github.com/alicelik77/`). **Installed panels and the
    owner's observations:** Boston's alpha.97 versions (already recorded in the
    candidate entry above) are not repeated; nothing from alpha.98 is on an
    installed server, and Frankfurt's update after its alpha.95 stop was not
    reported. Open after publication: the new layout is seen on no installed
    server; no screen changes the administrator's own email (D-037); open
    sessions are not built. Publication is not acceptance; no P0 item is closed
    or advanced; P0.1–P0.5 stay **partial**. The [release
    notes](docs/RELEASE-NOTES-v0.1.0-alpha.98.md), "Publication record", have
    the detail.
  - *The owner's report of the update, 2026-10-22.* The owner updated both
    installed servers and reported that both are on alpha.98: the Dashboards of
    Boston and Frankfurt show the new menu.
    Frankfurt's update from alpha.94 went through; its earlier alpha.95 update had
    stopped in the read-only check on a busy package manager (recorded with
    alpha.97). This answers "the new layout is seen on no installed server" and
    "Frankfurt's update after its alpha.95 stop was not reported". It is what the
    owner saw on the Dashboards, not a check of every moved page; Frankfurt's
    package versions on Components were not reported, so the open item of D-036
    stays open for Frankfurt. The release preparer measured nothing on either
    server. No P0 item is closed or advanced.
- **v0.1.0-alpha.99 is published, 2026-10-22; nothing from it is on an installed server yet.** Written as a candidate and amended the same day. Written on the branch `feat/alpha99-own-email` from `main` after the publication record of alpha.98 (the alpha.98 release commit is `c249a9ba236212bfcdf6eddb590f55bccc5bac9c`). **A signed-in person can change their own email address** (D-037 amendment), the open item alpha.98 left; the owner approved building it on 2026-10-22 ("ok"). (1) **My account** gets a third card, "My email" (`/account#email`), between Password and Two-step sign-in: it shows the current address and a "Change" button that opens a small dialog asking for the new address and the current password. An additional user (team member), who has no My account page, gets "Change email" beside "Change password" in the personal menu. (2) **The server side:** `PUT /api/v1/auth/email`, beside the password change and open to the same roles (administrator, reseller, customer, additional user). The current password is required and wrong guesses count against the password change's limiter; the request-identity guard of D-029 protects it (its first `PUT`; a replay never changes twice; the stored digest holds the new address alone, keys are exact and the success answer carries no address; time limit 30 s); one validator, the panel certificate's own contact check, so an accepted address is always one the certificate request accepts; an address another account uses is refused (without regard to letter case; the existing `UNIQUE` constraint is the last word); the write is a compare-and-set, so a change made elsewhere is reported, not overwritten; sessions stay; one audit entry `account.email.changed` without the address. (3) **The panel certificate** reads the address when it is requested; its missing-contact refusal and the setup plan's contact blocker now say "Set your email on My account (top-right menu)" and offer "Open My account". Nothing about any certificate is requested, renewed or retried by an email change; a reviewed setup plan must be reviewed again after a change, and a running setup keeps its plan's address. (4) **The licence gate is unchanged:** while the panel is licence-locked, the email change is refused like the other routes (the password change stays reachable); changing what a locked panel accepts is licence policy and outside this release. **No Agent, updater, schema, polling, component or catalogue-part split change**, so no native record (owner instruction of 2026-10-16), and the release-recovery harness is not needed because no update-related file changed. Schema 44, no migration; the release sequence moves 98 to 99. Evidence on the candidate tree: Go `go test ./cmd/panel/ ./internal/...` (-timeout 45m, CGO off) in the `CelikPanel-S2-Debian` guest on the candidate tree: 64 packages ok, 2895 top-level tests passed, 42 skipped, 0 failed (4279 subtests passed); gofmt and go vet clean, with the handler tests for all four roles, every refusal changing nothing, the CSRF check on cross-origin and origin-less `PUT`, the lockout, the replay of one identity, the compare-and-set, the guard and route gates, the panel certificate's refusal and its new address, and a validator test; web `npm test` 1709 of 1709 passed (the new `tests/own-email-mounted.test.mjs`: 11 tests in English and Turkish; one new mounted test of the certificate refusal's banner on Settings; the additional user's menu item), `npm run build` passed within every budget (critical boot path 329.93 of 361 KiB); browser batch 24 13 states in each of 8 configurations (104 screenshots), looked at twice: the first look found the refusal banner's button 28 px tall on a phone, now at least 44 px; the second look found nothing else; the language switcher inside the personal menu (28 px on a phone) is older than this release and unchanged; screenshots and the browser driver deleted afterwards; the release sequence policy, download portal and signed release manifest contracts passed. **The owner's report of alpha.98 (2026-10-22):** both installed servers are on alpha.98 (the Dashboards of Boston and Frankfurt show the new menu), and Frankfurt's update from alpha.94 went through after its alpha.95 stop on a busy package manager. Open: the email change is measured on no installed server; the new address is not confirmed by a message to it; open sessions are not built; Frankfurt's package versions were not reported. The alpha.98 open item "no screen changes the administrator's own email" is answered in source by this candidate. A candidate is not acceptance; P0.1–P0.5 stay **partial**; no P0 item is closed or advanced ([release notes](docs/RELEASE-NOTES-v0.1.0-alpha.99.md)).
  - *Publication, 2026-10-22 (UTC).* By the release preparer, under the owner's
    standing instruction; installed-panel updates are the owner's. Pull request
    #236 was merged into `main` as `7ce52a17b416f8ffcf64931e08a2c3234bfa2f51`,
    authored by Mehmet Ömer Efe Çelik <momerefe@gmail.com>. The release sequence
    variable moved 98 to 99 before the tag was made; the main run and the tag run
    both succeeded and the release chain ran cleanly. Two independent security
    review rounds came before the release: the first found the contact gates too
    loose, a password able to reach the replay digest through case-folded keys, a
    missing ordering test, the address in the stored answer and separate limiter
    counters; the second found one must-fix, a dialog that looped on "result not
    known" after `REQUEST_OUTCOME_UNKNOWN`. All of it was fixed. The annotated tag
    `v0.1.0-alpha.99` (object `e9de364565e1e87c92f3e419369fda1f78bc1708`, tree
    `971776526f398812b66921482f8d779e57c132a9`, tagger Mehmet Ömer Efe Çelik)
    points at the release commit; the pre-release was published at
    2026-10-22T13:07:25Z with six assets. Checked from a download in the WSL guest
    `CelikPanel-S2-Debian` on 2026-10-22 (preparer, not recorded in a file here):
    archives byte-identical, 66,326,418 bytes, SHA-256
    `b749b7f469cf4d78c3b3ce7bc8cd0f9ef8f864a96f097f8b4258810d359f68e6`; manifest
    sequence 99 (`published_at` 2026-10-22T12:23:11Z) with a signature verified
    by `openssl pkeyutl -verify -rawin -pubin` (key `7eadeb0b…`); both content
    guards 0; Go go1.26.5, CGO off, trimpath; 267 members; `get.sh` pins 99;
    policy 99 after 98 (`c249a9ba…`); interface `app-CfcdYww_.js` (259,484
    bytes); `bin/panel` contains `account_email`. Portal package 133,025,091
    bytes, SHA-256
    `95fcb5c61dc0c15321078bb7e9b36a6722e0fe629fe228541faf75f5566937a3`, 54
    entries, built twice identical; its pages link only
    `github.com/alicelik77/...`; contract test 0, public verifier 17 tests,
    promotion 14 tests; published by the preparer at about 13:16Z with previous
    v0.1.0-alpha.98: committed, backup
    `httpdocs.before-v0.1.0-alpha.99.20261022T131614Z…`, verification 26 of 26
    requests, `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`; read from outside after the
    publication (`latest.txt` v0.1.0-alpha.99, `latest.json` sequence 99).
    **Installed panels and the owner's reports:** the owner's report that both
    servers are on alpha.98 is in the candidate entry above and is not repeated;
    nothing from alpha.99 is on an installed server yet. Open after publication:
    the email change is measured on no installed server; the recorded limits stay
    (two simultaneous changes to addresses that differ only in letter case can
    both pass; Let's Encrypt may refuse an address at a domain that is not
    public; `--create-admin` does not validate the address it is given); the
    setup plan's contact blocker still applies to every plan, which is left for a
    later decision. Publication is not acceptance; no P0 item is closed or
    advanced; P0.1–P0.5 stay **partial**. The [release
    notes](docs/RELEASE-NOTES-v0.1.0-alpha.99.md), "Publication record", have
    the detail.
- **v0.1.0-alpha.100 is published, 2026-10-22; nothing from it is on an installed server yet.** Written as a candidate and amended the same day. Written on the branch `feat/alpha100-removal-and-setup` from `main` after the publication record of alpha.99 (the alpha.99 release commit is `7ce52a17b416f8ffcf64931e08a2c3234bfa2f51`). After alpha.99 the owner looked at a proposed Components redesign and asked why it would be better; the current page already remembers the chosen view and folds the catalogue, so the broad redesign was **withdrawn**, and the owner approved exactly three things (2026-10-22, "1 evet, 2 b, 3 evet"; [D-037 amendment](docs/DECISIONS.md)). (1) **The removal dialog says what is affected, by name, and what is kept:** a read-only `GET /api/v1/service/removal-impact` (administrators only; catalogue, stored component record and the Panel's database; no new Agent call and no mutation; the host profile may come from cached Agent facts and the firewall engine's state from the existing read) names what the Panel hosts on the component (sites, PHP or Node.js sites, databases, mail addresses and forwardings, mail domains for a spam filter, mailboxes for Roundcube; up to five names, then "+N more"), the installed components that need it, the ready bundles it leaves incomplete and its firewall ports, or "CelikPanel records nothing else on this server that depends on X"; the dialog reads once with visible, 10-second-bounded waiting and a "could not be read — removal is still allowed, check first" fallback, never holds the removal and never starts a change; the removed and kept sentences follow the uninstall path in the code (packages purged with their configuration files and, on apt, any automatically installed package nothing needs any more, system-wide, or, on pacman, the dependencies nothing else needs; every installed version on apt for PHP-FPM and PostgreSQL; Postfix rewired for a spam filter; the database tools set again; Roundcube's tree, settings, address-book database and `/webmail/` entry; CelikPanel deletes nothing else itself, and what a package's own removal script deletes is not claimed); the uninstall handler and the Agent now ask the same small conditions the answer reports. Existing guards, refusals and the DNS engines' own workflow are unchanged. (2) **The first Components visit opens the installed view** (D-010); only a remembered "catalog" opens the catalogue; Roundcube's leftovers offer stays visible. (3) **Server setup moves to Server → Server setup** (`/server-setup`, directly under Components, administrators only): `/settings?section=setup` is replaced by it, the Dashboard's purpose card and every in-product link point to it, and Settings keeps three sections. **The first three-digit prerelease number:** every version parser, sorter and comparison (Agent updater and floor, Panel discovery, release-sequence policy, recovery foundation, `get.sh`, CI tag check, portal builder and promoter, web decoder, harness) was read; none orders versions as text, and tests now prove alpha.100 > alpha.99 wherever versions are compared. **No updater mutation-path or schema change**, so no native record (owner instruction of 2026-10-16); schema 44, no migration; the release sequence moves 99 to 100. Evidence on the candidate tree: Go `go test ./cmd/panel/ ./internal/...` (-timeout 45m, CGO off) in the `CelikPanel-S2-Debian` guest: 64 packages ok, 2913 top-level tests passed, 42 skipped, 0 failed (4282 subtests passed); `go test ./cmd/agent/...` in a clean mount namespace: 1821 top-level tests passed, 29 skipped, 0 failed (2838 subtests passed); gofmt clean and `go vet ./cmd/... ./internal/...` clean; web `npm test` 1740 of 1740 passed (`tests/removal-dialog-alpha100.test.mjs` 20 tests, `tests/server-setup-page-alpha100.test.mjs` 10 tests), `npm run build` within every budget (critical boot path 331.08 KiB of 361 KiB); the release sequence policy (fresh clone, `archlinux` guest), download portal and signed release manifest contracts passed; the release-recovery harness passed in a fresh clone (1109 tests, 1 skipped) although no update text changed; browser batch 25 13 states in each of 8 configurations (104 screenshots), looked at twice: the first look found the could-not-read notice's Retry 34 px tall on a phone (now at least 44 px), "Server setup" said twice on its page and the requirement line reading backwards, all fixed; the second look found nothing else; Settings' "Get certificate" (34 px on a phone) is older and unchanged; screenshots and the browser driver deleted. Open: nothing measured on an installed server; what a distribution package's own removal script deletes is not read; something configured outside the panel is not in the dialog's lists. An independent review (2026-10-22, before any publication) found the removal behaviour unchanged and corrected the dialog: certbot and the firewall engine now name the certificates whose renewal stops, the panel firewall and server setup's requirement instead of "nothing depends"; the caches say only that CelikPanel does not record which sites use them; apt's system-wide `--auto-remove` and pacman's dependency removal are said per family; the database warning is its own line; unit-less tools are not said to be stopped; a family without catalogue packages is said to be refused; Roundcube's kept and failed-read sentences are exact; the Agent tests are recorded. A second round (same day) made a firewall answer with its own error "not known", worded the firewall engine as "CelikPanel can no longer apply, change or restore the panel firewall; rules already loaded may stay until the server restarts", added WireGuard's VPN peers and vsftpd's FTP accounts, narrowed certbot's list to the auto-renewed site certificates, a panel certificate the Panel manages and the mail host certificates server setup recorded, kept the firewall read from waiting on a firewall change, and narrowed the empty case to "CelikPanel records nothing else on this server that depends on X". A candidate is not acceptance; P0.1–P0.5 stay **partial**; no P0 item is closed or advanced ([release notes](docs/RELEASE-NOTES-v0.1.0-alpha.100.md)).
  - *Publication, 2026-10-22 (UTC).* By the release preparer, under the owner's
    standing instruction; installed-panel updates are the owner's. Pull request
    #238 was merged into `main` as `3eeff24561799fb028c3c14f5da55a5de5bba866`,
    authored by Mehmet Ömer Efe Çelik <momerefe@gmail.com>. The release sequence
    variable moved 99 to 100 before the tag was made; the main run and the tag run
    both succeeded. One incident affected no release: the first CI run stopped on
    the Go toolchain contract because the decisions record contained a literal
    test command line; the sentence was reworded and the chain run again. Three
    independent review rounds came before the release (findings: the removal
    dialog said "nothing depends" for certbot, nftables and WireGuard; the wording
    about apt's automatic removal; the database warning's place; an unknown
    firewall state shown as off; how certificates were counted; FTP accounts
    mixed up with SFTP accounts), and all of it was fixed; the uninstall
    behaviour was checked unchanged. The annotated tag `v0.1.0-alpha.100` (object
    `7fc97f6efbc222d370b3518fa3fbde3fa854601f`, tree
    `ffd7b6b6cbf90e9da0975bf298712d6a7db6268b`, tagger Mehmet Ömer Efe Çelik)
    points at the release commit; the pre-release was published at
    2026-10-22T19:03:06Z with six assets. This is the first three-digit
    prerelease: the manifest, the `get.sh` pins, `latest.txt`, `latest.json`,
    `index.json` and the per-version paths carry v0.1.0-alpha.100 and sequence 100
    without truncation, and version ordering was audited (numeric everywhere).
    Checked from a download in the WSL guest `CelikPanel-S2-Debian` on 2026-10-22
    (preparer, not recorded in a file here): archives byte-identical, 66,343,534
    bytes, SHA-256
    `2f3855ac9d31b1484b52da681b388b77fbe7ee318560244e9a7d2fcc8e2667b8`; manifest
    sequence 100 (`published_at` 2026-10-22T18:17:33Z) with a signature verified
    by `openssl pkeyutl -verify -rawin -pubin` (key `7eadeb0b…`); both content
    guards 0; Go go1.26.5, CGO off, trimpath; 268 members; `get.sh` pins 100;
    policy 100 after 99 (`7ce52a17…`); interface `app-DBhnHj6L.js` (260,590
    bytes); `bin/panel` contains `removal-impact`. Portal package 133,059,310
    bytes, SHA-256
    `f59809d953ddd1a61095acc10b8a053bb87e50904a9bafbaf23f61416510198f`, 54
    entries, built twice identical; its pages link only
    `github.com/alicelik77/...`; contract test 0, public verifier 17 tests,
    promotion 14 tests; published by the preparer at about 19:16Z with previous
    v0.1.0-alpha.99: committed, backup
    `httpdocs.before-v0.1.0-alpha.100.20261022T191552Z…`, verification 26 of 26
    requests, `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`; read from outside after the
    publication (`latest.txt` v0.1.0-alpha.100, `latest.json` sequence 100).
    **Installed panels and the owner's reports:** nothing from alpha.99 or
    alpha.100 on an installed server had been reported when this was written. The
    same day the owner approved closing the September pull requests: all 53
    (#151 to #203) were found already on `main` through pull request #204
    (alpha.81) and were closed with that evidence; no open pull requests remain.
    Open after publication: nothing from alpha.99 or alpha.100 is measured on an
    installed server; what a distribution package's own removal script deletes is
    not read; the setup plan's contact blocker still applies to every plan, which
    is left for a later decision; the pacman `-Rns` wording in the removal dialog
    is slightly broad (harmless). Publication is not acceptance; no P0 item is
    closed or advanced; P0.1–P0.5 stay **partial**. The [release
    notes](docs/RELEASE-NOTES-v0.1.0-alpha.100.md), "Publication record", have
    the detail.
- **v0.1.0-alpha.101 is published, 2026-10-22 (UTC); nothing from it is on an installed server yet.** Written as a candidate and amended for its publication. Written on the branch `fix/alpha101-real-bundles` from `main` after the publication record of alpha.100 (the alpha.100 release commit is `3eeff24561799fb028c3c14f5da55a5de5bba866`). On 2026-10-22 the owner looked at both installed servers on alpha.100. On Frankfurt he found the one-component database bundles redundant and decided: "bundle diyip tek servisi kurmak nedir. saçmalık. postgresql ve phpPgAdmin bundle dır mariadb ve phpMyAdmin bundle dır. Diğer tüm bundle lar da böyle dir." (a bundle is a service with its companion tools; [D-034 amendment](docs/DECISIONS.md)). (1) **Ready bundles are services with their tools.** "PostgreSQL + phpPgAdmin" (PostgreSQL, Nginx, PHP-FPM, phpPgAdmin) and "MariaDB + phpMyAdmin" (MariaDB, Nginx, PHP-FPM, phpMyAdmin) replace the one-component database bundles and their phpPgAdmin and phpMyAdmin add-ons; the ids `db.postgresql` and `db.mariadb` stay so links keep working, and the name codes change so a page never names an older Panel's one-component bundle as one with a tool; the mail bundles and Nginx + PHP-FPM are unchanged; the registry has six entries. The web server and PHP-FPM a tool runs on are prerequisites that reuse a role another installed component fills (under Apache, Nginx is "not needed"; Nginx + PHP-FPM stays blocked beside Apache); a part the system does not offer blocks the whole bundle, never a subset (on Arch, "PostgreSQL + phpPgAdmin" says "phpPgAdmin is not available on this system"; MariaDB + phpMyAdmin stays installable). The bundles stay defined in code (`cmd/panel/bundles.go`), compiled into the Panel; changing them needs a release; a data catalogue is possible later if the owner wants it. A Go registry contract test enforces the owner's rule (at least two components and at least one that is not only a prerequisite; mail bundles are exactly their mail profiles; the retired ids and codes do not come back). (2) **The installed bundle's dialogue** says each part's own state and version ("Running · 1.26.3", "Installed · 5.2.1", "Stopped") from the rows' own data, with the full package version as the tooltip, instead of "Already installed". Verify and its sentence are withdrawn (the page's Rescan reads the components again); an installed component bundle that is not verified shows the part that is not running and says to start it from its row or use Rescan, with no button of its own; mail bundles keep Repair; the Panel sends `none` instead of `verify`, and the page still accepts `verify` from an older Panel; the page drops an id the answer does not carry instead of refusing the whole list. (3) **phpMyAdmin's version on Frankfurt read "5.2.2-really…".** The Panel's short form now takes the version after a Debian "really" (`5.2.2-really5.2.1-1` reads 5.2.1), derived when the answer is built, so stored scans read correctly at once; a single runtime version on a row now ends in an ellipsis with its full text as the tooltip ([D-036 note](docs/DECISIONS.md)). As the Panel derives it from the alpha.100 states: Boston shows "PostgreSQL + phpPgAdmin · Install" (its dialogue keeps PostgreSQL and Nginx and installs PHP-FPM, then phpPgAdmin, one at a time, the existing D-033/D-024 sequence) and the Dashboard card "None installed yet · 6 can be installed"; Frankfurt shows both database bundles installed and verified and "6 installed and verified". The Boston observations (Server setup in the sidebar, the Dashboard's purpose button, the PostgreSQL removal dialog, the My email card) were looked at and are not changed by this release. **No Agent, updater, release-recovery or schema change**, so no native record (owner instruction of 2026-10-16); schema 44, no migration; the release sequence moves 100 to 101. Evidence on the candidate tree: Go tests (the registry contract test; Boston-, Frankfurt-, Apache- and Arch-shaped bundle tests; the removal-impact test naming the merged bundles; the short-form tests with real Debian and Ubuntu version strings) and web tests (the ready-bundle mounted and contract tests, the version cell tests, the removal dialog tests with the new names). Results: the Go tests of the Panel and the internal packages in the `CelikPanel-S2-Debian` guest passed on the final tree: 7,199 passed, 44 skipped, 0 failed in 64 packages (gofmt and vet clean; a frontend contract test that still required the withdrawn Verify wiring was corrected first); the web tests passed: 1,745 of 1,745; the build passed with every bundle budget unchanged. Browser inspection (batches 19 and 20 with the alpha.101 registry; 1440 px and 390 px, English and Turkish, light and dark): the Boston- and Frankfurt-shaped strips, Boston's PostgreSQL + phpPgAdmin plan and its install (step 2 of 2 is phpPgAdmin), Frankfurt's installed dialogues and one with MariaDB stopped, and the Dashboard card; one defect was found and fixed (the version ran into the dot after the state word; it is now set apart in mono) and the screens were looked at again; no raw codes, no English on the Turkish page, no horizontal overflow. The screenshots were deleted. The release sequence policy contract passed in Git Bash ("100 -> 101; historical bootstrap sequence 100"), and the download portal and signed release manifest contracts passed in the `CelikPanel-S2-Debian` guest (in Git Bash on Windows these two stop on the Windows OpenSSL's line endings and on file modes NTFS cannot hold, which is not a product finding). Open: nothing from alpha.101 is measured on an installed server; whether the bundles move to a data catalogue is left to the owner. A candidate is not acceptance; P0.1–P0.5 stay **partial**; no P0 item is closed or advanced ([release notes](docs/RELEASE-NOTES-v0.1.0-alpha.101.md)).
  - *Publication, 2026-10-22 (UTC).* By the release preparer, under the owner's
    standing instruction; installed-panel updates are the owner's. Pull request
    #240 was merged into `main` as `f860053bea4772f008337238e5787c857fbb5efb`,
    authored by Mehmet Ömer Efe Çelik <momerefe@gmail.com> (the commit carries
    2026-10-23T01:34:29+03:00, which is 22:34:29Z, the manifest's `published_at`).
    The pre-release `v0.1.0-alpha.101` was published at 2026-10-22T23:13:34Z.
    Checked by the preparer before the publication (not recorded in a file here):
    the archives are 66,346,084 bytes, SHA-256
    `6de8f594705e22250c56a6c45fe6a2b10c6c1e7db270eeb706878f3069c5f549`; the
    checksums, the manifest, the archive members, the content guards and the
    signature (verified with the release key, SHA-256 `7eadeb0b…c68bb`) were
    checked; `get.sh` pins 101; the policy says 101 after 100; the interface
    bundle is `app-EnAd5I-6.js`. The portal package was built twice and came out
    byte-identical, and the promoter's own extract and normalize step accepted it.
    The preparer published the portal at about 23:22Z: status `committed`, public
    verification 26 of 26 requests ok; read from outside afterwards,
    `releases/latest.txt` says v0.1.0-alpha.101 and `latest.json` says sequence 101
    with commit `f860053…`. **Installed panels and the owner's reports:** the owner
    had looked at both Boston and Frankfurt on alpha.100 (that is what this release
    answers); alpha.101 is on no installed server yet, and nothing from it had
    been reported when this was written. Open after publication: nothing from
    alpha.101 is measured on an installed server (the owner's observation after he
    updates from the panel's own update screen); the setup plan's contact-email
    requirement applies to every server plan, which is left for a decision; whether
    the bundles move to a data catalogue is left to the owner. Publication is not
    acceptance; no P0 item is closed or advanced; P0.1–P0.5 stay **partial**. The
    [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.101.md), "Publication record",
    have the detail.
- **v0.1.0-alpha.102 is published, 2026-10-23 (UTC); nothing from it is on an installed server yet.** Written as a candidate and amended for its publication. Written on the branch `fix/alpha102-install-email` from `main` after the publication record of alpha.101 (the alpha.101 release commit is `f860053bea4772f008337238e5787c857fbb5efb`). The open item left by alpha.99 to alpha.101 (the setup plan's contact-email blocker applies to every plan) is decided: the owner said "iletişim epostası zorunlu olarak gerekiyor ise zorunlu olmalı. kurulumda eposta belirtiyoruz", so the blocker stays for every plan (the first setup always requests the panel's HTTPS certificate and the certificate authority needs the administrator's address as its contact; the only plan without a certificate step is one with a valid certificate already in place, and then the address is on file), and then approved ("ok. yap") checking the address where it is first given ([D-021 amendment](docs/DECISIONS.md)). **The installer checks the administrator's email with the certificate contact rule** (`mutationpayload.CanonicalContactEmail`, the validator of the setup plan, the certificate request and the own-email change): at the interactive prompt a refused address (`ali`, `ali@`, `@x.com`, `a b@x.com`, `ali@localhost`) prints a bilingual line with an example and the question is asked again, never printing the value; a credentials file with such an address is refused by the validate-only check that runs before anything is installed, and `install.sh` now says the file was left untouched, nothing was installed, and what to correct; re-running the create-administrator command for an existing user is held to the same rule and a refusal changes nothing. The address is stored in the validator's canonical form, as the own-email change stores it. Existing installations are unaffected (no migration, no re-validation; the Server setup blocker and "Open My account" stay the path for an older invalid address). No other path creates an administrator (the account API refuses administrator targets; team members are customer-role additional users that cannot open server setup), so the team-member check is unchanged; `get.sh` changes only its pins. **No Agent, updater, release-recovery, web or schema change**, so no native record (owner instruction of 2026-10-16); schema 44, no migration; the release sequence moves 101 to 102. Evidence on the candidate tree: Passed on the final tree in the `CelikPanel-S2-Debian` guest (the Panel and the internal packages, 45-minute limit, CGO off): 7,219 passed, 44 skipped, 0 failed in 64 packages (2,921 top-level tests); gofmt and go vet clean. In a fresh clone in the `archlinux` guest the release sequence policy ("101 -> 102; historical bootstrap sequence 101"), download portal, signed release manifest, bootstrap update, first-install signed trust, fresh-install entry boundary and install localization contracts passed, and the offline release-recovery harness passed (1,109 tests, 1 skipped), run because `install.sh` changed; the Go toolchain contract passed in the `CelikPanel-S2-Debian` guest (it refuses the `archlinux` guest's Go 1.27 by design, as only the pinned 1.26.5 is accepted). No fixture needed changing: every sample administrator address in the shell and harness fixtures already passes the rule. Open: nothing is measured on an installed server or a real first installation; at Beta 1 the owner will wipe and reinstall both servers for a clean first-install test, an upcoming acceptance step and not a shipped claim; the certificate authority may still refuse an address at a domain that is not public. A candidate is not acceptance; P0.1–P0.5 stay **partial**; no P0 item is closed or advanced ([release notes](docs/RELEASE-NOTES-v0.1.0-alpha.102.md)).
  - *Publication, 2026-10-23 (UTC).* By the release preparer, under the owner's
    standing instruction; installed-panel updates are the owner's. Pull request
    #242 was merged into `main` as `085cc400131072f3bcda81b560bfcf98dad47f03`,
    authored by Mehmet Ömer Efe Çelik <momerefe@gmail.com> (the commit carries
    2026-10-23T12:08:45+03:00, which is 09:08:45Z, the manifest's `published_at`).
    The pre-release `v0.1.0-alpha.102` was published at 2026-10-23T09:50:14Z.
    Checked by the preparer before the publication (not recorded in a file here):
    the archives are 66,350,990 bytes, SHA-256
    `84d281de4cd983f7fb1c1ab4097ccecdd07397ec99870c053d98afbb07cc2753`; the
    checksums, the manifest, the archive members, the content guards and the
    signature (verified with the release key, SHA-256 `7eadeb0b…c68bb`) were
    checked; `get.sh` pins 102; `install.sh` is the tag's; the policy says 102
    after 101; the Panel binary carries the new installer email message. The
    portal package was built twice and came out byte-identical, and the
    promoter's own extract and normalize step accepted it. The preparer published
    the portal at about 10:02Z: status `committed`, public verification 26 of 26
    requests ok; read from outside afterwards, `releases/latest.txt` says
    v0.1.0-alpha.102 and `latest.json` says sequence 102 with commit `085cc40…`.
    **Installed panels and the owner's reports:** the owner last observed Boston
    and Frankfurt on alpha.100; alpha.101 and alpha.102 are on the portal, and no
    installed server is known to run either yet. The open item left by
    alpha.99 to alpha.101 (the setup plan's contact email) is closed by the
    owner's decision: it stays mandatory and is checked at install. Open after
    publication: nothing from alpha.102 is measured on an installed server or a
    real first installation (the owner's observation after he updates from the
    panel's own update screen; the owner's clean reinstall of both servers at
    Beta 1 is the upcoming acceptance step, not a shipped claim); whether the
    bundles move to a data catalogue stays with the owner; the certificate
    authority may still refuse an address at a domain that is not public.
    Publication is not acceptance; no P0 item is closed or advanced; P0.1–P0.5
    stay **partial**. The [release
    notes](docs/RELEASE-NOTES-v0.1.0-alpha.102.md), "Publication record", have
    the detail.
- **v0.1.0-alpha.103 is published, 2026-10-23 (UTC); nothing from it is on an installed server yet.** Written as a candidate and amended for its publication. Written on the branch `fix/alpha103-fresh-update-check` from `main` after the publication record of alpha.102 (the alpha.102 release commit is `085cc400131072f3bcda81b560bfcf98dad47f03`). Two owner observations of 2026-10-23, both servers on alpha.100 ([D-035 amendment](docs/DECISIONS.md)): on Frankfurt the update screen offered alpha.101, the stored result of the 12-hour schedule, while alpha.102 was published, until "Check for updates" was pressed ("güncellemede her zaman en son versiyonu göstermedi … sol alt kısımda 101 nolu güncellemeyi gösterdiğinde ve onu tıkladığımda güncelleme ekranında en son güncelleme görünmesi gerekmez miydi"); he then updated Frankfurt to alpha.102. On Boston the update to alpha.102 stopped unchanged on a busy package manager, and while that notice was open the update card showed only the installed version, Technical details and the switch, while the sidebar and the Settings item said "Güncelleme var · v0.1.0-alpha.102". **Opening the update screen now checks again** when the known result is older than ten minutes and automatic checks are on: a new administrator-only read, `GET /api/v1/panel/update/discovery/refresh`, runs the same discovery under the schedule's skip and write rules, bounded at 50 seconds, one release check at a time with the schedule and the button; the card shows the waiting with the known offer kept and Start held, then the newest release, which the sidebar, the Settings item and the Dashboard row follow; a failed, skipped, unanswered or unreadable check keeps the offer with its age and reason (an HTTP error or unreadable reply said apart from no answer in time); a completed opening check is kept even when the browser leaves, and the schedule does not read again right after another check; with automatic checks off nothing is contacted and the offer's age is shown. **A stopped update leaves the card full**: the cause of the empty card was that the card hid its status line, offer, earlier attempt and readiness read while the browser's update lock was held, and a failed outcome waiting to be acknowledged holds it; the provider now says when the request ended unchanged or verified back, and the card shows the offer, the attempt with its cause, the package-manager state ("still busy" / "has finished") and, at the top, that Start waits for the notice to be closed; once the notice is closed the card checks again if the known result is older than ten minutes, so it does not offer a release the server would refuse as changed (independent review). The lock, the start handler's exact-target re-check, the Agent and the updater are unchanged. **No Agent, updater, release-recovery or schema change**, so no native record (owner instruction of 2026-10-16); schema 44, no migration; the release sequence moves 102 to 103. Evidence on the candidate tree: the opening check (a stale result is checked again, a fresh one within ten minutes is not, automatic checks off make no Agent call, no check while an update was admitted or the host lock is held, a busy package manager does not hold it, a failed check keeps the offer, an unanswered Agent is a skip, a request that ends while waiting keeps nothing, one release check at a time across the button, the openings and the schedule, administrators only, readable while the licence is locked); passed on the final Go tree in the `CelikPanel-S2-Debian` guest (the Panel and the internal packages, 45-minute limit, CGO off): 7,229 passed, 44 skipped, 0 failed (2,973 top-level tests), no package failed; gofmt and go vet clean; web 1,757 tests passed and the build within its budgets; browser batch 26 (40 states, EN/TR, light/dark, 1440/390; looked, fixed, looked again); in a fresh clone in the `archlinux` guest the offline release-recovery harness (1,109 tests, 1 skipped) and the release sequence ("102 -> 103"), download portal and signed manifest contracts passed. Open: nothing is measured on an installed server; the opening check has not run against a real Agent or the real release server; the corner notice still covers part of the card on a wide screen while a stopped update's notice is open. A candidate is not acceptance; P0.1–P0.5 stay **partial**; no P0 item is closed or advanced ([release notes](docs/RELEASE-NOTES-v0.1.0-alpha.103.md)).
  - *Publication, 2026-10-23 (UTC).* By the release preparer, under the owner's
    standing instruction; installed-panel updates are the owner's. Pull request
    #244 was merged into `main` as `f780d5f08d0f295fbf7d249a853d9c130cd28779`,
    authored by Mehmet Ömer Efe Çelik <momerefe@gmail.com> (the commit carries
    2026-10-23T16:23:04+03:00, which is 13:23:04Z, the manifest's `published_at`).
    The pre-release `v0.1.0-alpha.103` was published at 2026-10-23T14:08:46Z.
    Before the pull request one independent review of the candidate found one
    must-fix (an open stop notice disabled the opening check across reloads) and
    smaller items, all fixed; the gaps recorded in the release notes and the three in the
    Resilience contract entry stay recorded. Checked by the preparer before the publication (not recorded in a
    file here): the archives are 66,351,430 bytes, SHA-256
    `8a065499b59764cbefbdbe1dc16cfe754b240d865f00191484f75ec2e4ae9a00`; the
    checksums, the manifest, the archive members, the content guards and the
    signature (verified with the release key, SHA-256 `7eadeb0b…c68bb`) were
    checked; `get.sh` pins 103; `install.sh` is the tag's; the policy says 103
    after 102; the Panel binary carries the new opening-check route; the
    interface bundle is `app-DVVjTxvw.js`. The portal package was built twice and
    came out byte-identical, and the promoter's own extract and normalize step
    accepted it. The preparer published the portal at about 14:17Z: status
    `committed`, public verification 26 of 26 requests ok; read from outside
    afterwards, `releases/latest.txt` says v0.1.0-alpha.103 and `latest.json`
    says sequence 103 with commit `f780d5f…`. **Installed panels and the owner's
    reports:** from the owner's screenshots of 2026-10-23, Frankfurt was updated
    by the owner from alpha.100 to alpha.102 successfully (after the stale offer
    of alpha.101 that led to alpha.103); Boston's update to alpha.102 stopped
    unchanged because the package manager was busy, and Boston still runs
    alpha.100 as far as is known. No installed server is known to run alpha.103.
    Open after publication: the known gaps of the release notes (the three recorded in the Resilience contract entry); the
    owner's observation of alpha.103 after he updates from the panel's own update
    screen (including Boston's retry); nothing from alpha.103 is measured on an
    installed server or against the real release server; the owner's clean
    reinstall of both servers at Beta 1 remains the upcoming acceptance step, not
    a shipped claim; whether the bundles move to a data catalogue stays with the
    owner. Publication is not acceptance; no P0 item is closed or advanced;
    P0.1–P0.5 stay **partial**. The [release
    notes](docs/RELEASE-NOTES-v0.1.0-alpha.103.md), "Publication record", have
    the detail.

- **v0.1.0-alpha.104 was published on 2026-10-23 (UTC): release commit `98c4750b4`, GitHub pre-release at 22:03:19Z, download portal at about 22:10Z after the assets and signature were verified and the public check passed (26/26); nothing from it is on an installed server yet.** Written on the branch `fix/alpha104-safe-removal` from `main` after the publication record of alpha.103 (the alpha.103 release commit is `f780d5f08d0f295fbf7d249a853d9c130cd28779`). The owner's incident of 2026-10-23 on Frankfurt (Debian 13, alpha.103; [D-037 amendment](docs/DECISIONS.md)): removing PHP-FPM 8.4 from the versions list (the dialog promised only a site check) also purged phpMyAdmin, the distribution's PHP packages and about 35 libraries through `apt-get purge -y --auto-remove`, and stopped webmail and phpPgAdmin, which were served from PHP 8.4. The owner decided that every correction ships in this release. **A removal never removes anything it did not name:** every package removal (apt and pacman; DNF stays unreachable) is planned with the package manager's own simulation before any unit is stopped; the expected set is the named packages, the packages of the removed version and what only this removal leaves unused; anything else (another component's package, the component's own distribution package, another reverse dependency, an install) refuses the removal by name; the real removal runs the exact simulated list after the same simulation once more, under one package lock. **Each PHP tool runs on a PHP version the owner chooses:** webmail, phpMyAdmin and phpPgAdmin are bound to the version their nginx line names (an owner's edit wins), kept on it by every reconfiguration (the lexical "newest socket" choice is gone), moved only from the tool's Manage window, with extensions ensured, nginx checked and reloaded, and a proof through the tool's own socket (a CelikPanel PHP check of version and extensions, then the tool's page) or a byte-for-byte rollback. The removal dialogs name the simulation's answer, the collateral with the next action, the tools and sites on a version, and offer "Move them to …, then remove" when only tools are in the way; the versions list says who uses each version; a tool whose PHP is missing reads "Not ready"; phpMyAdmin on Debian 13 reads 5.2.2. Agent removal path changed, so a real-system record was made: a disposable Debian 13 VM refused the Frankfurt removal with phpmyadmin and phppgadmin named, removed exactly the simulated list in a clean removal, moved phpPgAdmin to PHP 8.5 with proof and restored a move whose proof failed ([evidence](deploy/e2e/removal-safety/alpha104-debian13-20261023/README.md)). Schema 44, no migration; sequence 103 to 104. Evidence on the candidate tree: Agent 4,702 passed, 29 skipped, 0 failed (clean mount namespace); Panel and internal packages 7,238 passed, 44 skipped, 0 failed; web 1,772 passed and the build within its budgets; browser batch 27 (88 screenshots, looked, fixed, looked again); in a fresh clone in `archlinux` the sequence, portal and manifest contracts and the offline release-recovery harness (1,109 tests, 1 skipped). Open: nothing measured on an installed server; pacman by component tests only; Roundcube's move not run in the VM; the scan's not-ready state rests on the socket's existence; the uninstall route is not request-identity guarded. A candidate is not acceptance; P0.1–P0.5 stay **partial**; no P0 item is closed or advanced ([release notes](docs/RELEASE-NOTES-v0.1.0-alpha.104.md)).

- **v0.1.0-alpha.105 was published on 2026-10-24 (UTC): release commit `0a51195cd`, GitHub pre-release at 09:38:34Z, download portal at about 09:45Z after the assets and signature were verified and the public check passed (26/26); nothing from it is on an installed server yet.** Written on the branch `feat/alpha105-bundle-versions` from `main` after the publication record of alpha.104 (the alpha.104 release commit is `98c4750b4a5d4ad67447468bcfdde3a3b848465a`). The owner asked how bundles choose versions and whether they should force compatibility, and recalled the principle **recommend, warn, never impose** ([D-034 amendment](docs/DECISIONS.md), 2026-10-24). The bundle dialogue shows each part's version ("8.4 · the distribution’s version · recommended") with **Change** listing what that part's own install offers (vendor PHP repository, PGDG; no new repository); installed parts keep theirs; the chosen PHP carries the bundle's database tool ("Runs on PHP 8.3"). A PHP that cannot work is refused before anything changes; an untested or old PHP is a warning. phpMyAdmin, phpPgAdmin and Roundcube are proved on first install, falling back through the verified move to another installed PHP with their extensions, else "Not ready" with the cause; a repair is proved but never moved. The package manager's own simulation names what an install would bring beyond the request (another PHP, Apache, another component, a database server); the bundle and component install dialogues hold Install until the owner confirms, and the server checks again under the package lock right before installing and refuses an unconfirmed notable package; an unreadable check says "could not be checked". Agent install path changed, so a real-system record was made on a disposable Debian 13 VM: phpMyAdmin alone on PHP 8.3 refused unconfirmed with nothing installed, the PHP 8.3 bundle installed with no other PHP and proved, a first-install proof fell back from 8.3 to 8.4 ([evidence](deploy/e2e/bundle-versions/alpha105-debian13-20261024/README.md)). Schema 44, no migration; sequence 104 to 105; no updater change, so the release-recovery harness was not run. CI: the "Panel race — Server setup" shard split into "(1/2)" and "(2/2)". Evidence on the candidate tree: Agent 4723 passed, 29 skipped (in a clean mount namespace); Panel and internal packages 7243 passed, 44 skipped; web 1796 passed, and the production build within its budgets. Open: nothing measured on an installed server; pacman's preview by component tests only; mail profile, Server setup, extra PHP version and Repair installs are not covered by the confirmation. A candidate is not acceptance; P0.1–P0.5 stay **partial**; no P0 item is closed or advanced ([release notes](docs/RELEASE-NOTES-v0.1.0-alpha.105.md)).
- **v0.1.0-alpha.106 was published on 2026-10-24 (UTC): release commit `a8f90616f`, GitHub pre-release at 12:36:00Z, download portal at about 12:40Z after the assets and signature were verified and the public check passed (26/26); nothing from it is on an installed server yet.** Written on the branch `fix/alpha106-clear-removal` from `main` after the publication record of alpha.105 (the alpha.105 release commit is `0a51195cd294be5f009f2a2b72e1dd372094e524`). On Frankfurt (alpha.105) the owner pressed the PHP-FPM row's remove button with 8.6, 8.5 and 8.4 installed and asked which version it would remove; the Panel rightly refused, but the refusal sat mid-list beside "it takes exactly these 80 packages" ([D-037 amendment](docs/DECISIONS.md), 2026-10-24). A runtime with several versions now first asks **which version** (who uses each; "All versions" apart); with one version the title names it. Every removal dialog leads with the answer ("PHP-FPM can't be removed now"), the causes once each, **What you can do** with links (remove the named component first, move the sites, keep it) and the technical part under **Details**; a refused removal offers Close and a visibly unavailable "Can't remove". The component pages' copy moved to its own catalogue part (the Components part was over its size ceiling). Web only: no Agent or Panel change, sequence 106, schema 44. Web 1805 passed and the production build within its budgets; no Go package changed. Not measured on an installed server.
- **v0.1.0-alpha.107 was published on 2026-10-24 (UTC): release commit `2e68e6039`, GitHub pre-release at 21:06:26Z, download portal at about 21:13Z after the assets and signature were verified and the public check passed (26/26); nothing from it is on an installed server yet.** Written on the branch `feat/alpha107-d038` from `main` after the record of D-038 (the alpha.106 release commit is `a8f90616f6472300fe6bc29868fa962247da51ad`). The owner asked whether security patches should be forced and whether one old version puts the whole server at risk, and approved one principle for every component ([D-038](docs/DECISIONS.md)); a read-only audit of `main` found twelve gaps and the owner approved closing them in one release ([D-038 amendment](docs/DECISIONS.md)). **Vendor repositories can be confined by the owner:** the repository card shows the plan (exact apt rule text and SHA-256, packages that keep following the vendor, the `apt upgrade` difference) and writes only that text when confirmed; nothing confines by itself, and a rule the owner deleted is never rewritten. An install that would replace a distribution package is refused by name, a vendor-only version's shared package (`php-common`, `libpq5`) is named and confirmed, and a plain install takes the distribution's exact default (`php8.4-fpm`, `postgresql-17`). **Security → Security updates** reads the operating system's automatic updates, waiting updates, the vendor origins they do not cover and what lies outside them, and writes one confirmed drop-in adding the confined origins. **Data is kept:** PostgreSQL and MariaDB are removed, not purged. **Outside the package manager:** Roundcube updates with signature, archive, atomic swap, proof and rollback; Node.js patch notices with per-site moves, proved or put back. Restarts and reboot (Maintenance), a dated support table with confirmations, new Node.js applications under the site's own user, audit details (schema 45), the repository card and the supported operating-system list with a read-only check after an OS upgrade (Server setup). Agent repository, package and install paths changed, so a real-system record was made on a disposable Debian 13 VM, and after the release review a second short run for the owner's confinement; three earlier runs found three defects fixed in this release ([evidence](deploy/e2e/d038/alpha107-debian13-20261024/README.md)). Schema 44 to 45 (migration 045, additive); sequence 107. Evidence on the candidate tree: Agent 4771 passed, 29 skipped (clean mount namespace); Panel and internal packages 7925 passed, 45 skipped, 0 failed; web 1844 passed and the production build within its budgets; browser batch 30. Open: nothing measured on an installed server; pacman and DNF by component tests; the items D-038's amendment lists as remaining. A candidate is not acceptance; P0.1–P0.5 stay **partial**; no P0 item is closed or advanced ([release notes](docs/RELEASE-NOTES-v0.1.0-alpha.107.md)).
- **v0.1.0-alpha.108 was published on 2026-10-25 (UTC): release commit `f99ae9f3e`, GitHub pre-release at 18:26:34Z, download portal at about 18:35Z after the assets and signature were verified and the public check passed (26/26); nothing from it is on an installed server yet.** Written on the branch `feat/alpha108-safe-lanes` from `main` after the publication record of alpha.107 (the alpha.107 release commit is `2e68e6039e5d21160c28944ad9fd74b83747ec4d`). After updating Boston and Frankfurt to alpha.107 the owner decided that security and stability always come before freedom, and that PostgreSQL majors run side by side instead of being upgraded in place ([D-038 amendment](docs/DECISIONS.md), 2026-10-25). **Two lanes:** the operating system's packages by default, versions only a vendor ships listed as locked with who patches them; Sury or PGDG is enabled only as one shown-and-confirmed operation that writes the confinement, the origin in the automatic updates and the source, in that order (refused while automatic updates are off); an already enabled repository shows its missing steps with one **Complete…**, also from Security updates; customers never enable repositories; disabling removes nothing and marks what came from it no longer updated; the panel's PHP tools stay on the distribution's PHP. **PostgreSQL side by side:** clusters with their ports, another major on the shown port, port changes with proof and rollback, database moves with per-table row-count proof and separate switch and drop steps, removal of a major refused while it holds databases (schema 46). **The owner's findings:** every install path shows the preview (the version list and Repair did not); Boston's phpPgAdmin proof failed on the Agent's umask (repaired by Check again; "not running" only when it is); a same-version PHP choice only proves; Sury's key expiry is the newest self-signature's; layout fixes, a collapsible sidebar, a direct webmail Update, `sudo` in owner commands. **Remaining D-038 items:** versions offered to customers, tested marks, the system's own traces before a removal. Agent repository, install, PHP tool and PostgreSQL paths changed, so a real-system record was made on a disposable Debian 13 VM from the kept base image; its first run found a PGDG major installed without its cluster, fixed in this release ([evidence](deploy/e2e/d038/alpha108-debian13-20261025/README.md)). Schema 45 to 46 (migration 046, additive); sequence 108. Evidence on the candidate tree: Agent 4822 passed, 29 skipped (clean mount namespace); Panel and internal packages 7945 passed, 45 skipped, 0 failed; web 1906 passed and the production build within its budgets; browser batch 31. Open: nothing measured on an installed server; no Ubuntu 24.04 VM run; pacman and DNF have no vendor lane. A candidate is not acceptance; P0.1–P0.5 stay **partial**; no P0 item is closed or advanced ([release notes](docs/RELEASE-NOTES-v0.1.0-alpha.108.md)).
- **v0.1.0-alpha.109 was published on 2026-10-25 (UTC): release commit `c7a05c7dc`, GitHub pre-release at 23:46:32Z, download portal at about 23:52Z after the assets and signature were verified and the public check passed (26/26); nothing from it is on an installed server yet.** Written on the branch `fix/alpha109-webmail-update` from `main` after the publication record of alpha.108 (release commit `f99ae9f3ec045ea45c7eada690d052c0767848f5`). Frankfurt's Roundcube update to 1.6.20 was rolled back because its webmail configuration, written by an older release, had no location for CelikPanel's PHP check (HTTP 404): the check and its location are now put in place before an update or a proof, only in CelikPanel's own form. The update is a durable server operation (re-attached after a reload, never sent twice, reconciled read only after a panel restart) and its outcome stays on the row. Webmail on the panel's own address keeps the panel's strict script policy, so its interface does not render there by design; it waits for its own address (next step), and Open webmail is not offered yet. Install confirmations as a grouped list. No schema change (46); sequence 109. Evidence on the candidate tree: Agent 4828 passed, 29 skipped (clean mount namespace; also as `nobody`); Panel 3448 passed, 6 skipped; internal packages pass; web 1921 passed; a real-system run on a disposable Debian 13 VM reproduced Frankfurt's 404 and proved the update ([evidence](deploy/e2e/d038/alpha109-debian13-20261026/README.md)); browser batch 32. Open: nothing measured on an installed server; no Ubuntu VM run; race shards by CI. A candidate is not acceptance; P0.1–P0.5 stay **partial**; no P0 item is closed or advanced ([release notes](docs/RELEASE-NOTES-v0.1.0-alpha.109.md)).
- **v0.1.0-alpha.110 was published on 2026-10-26 (UTC): release commit `3abeb40d1`, GitHub pre-release at 04:52:06Z, download portal at about 04:58Z after the assets and signature were verified and the public check passed (26/26); nothing from it is on an installed server yet.** Written on the branch `feat/alpha110-webmail-origin` from `main` at the alpha.109 release commit `c7a05c7dc04cd133528e9aa4b67f21c0132369cb`. Webmail moves off the panel's origin, where a script running in Roundcube could call the panel's API as the signed-in administrator (owner approval 2026-10-26, [D-038 amendment](docs/DECISIONS.md)): a per-server **webmail address** the administrator chooses (no server prefixes; the mail host name suggested), checked read only against public DNS and the firewall (the record to add, added through the zone's own editor when this panel hosts it; pointing elsewhere refused with expected and actual addresses), then one confirmed operation: certbot's certificate (HTTP-01 through nginx, renewed by the operating system's timer) and one native nginx file serving Roundcube through its bound PHP-FPM with its own policy, proved over HTTPS on the name, put back on failure (the certificate kept). The panel's `/webmail/` only redirects there; the Roundcube proxy is gone; links come back only to the address. Webmail answers while the panel is stopped (D-022). No schema change (46); sequence 110. Evidence on the candidate tree: Agent 4840 passed, 29 skipped (also as `nobody`); Panel 3450 passed, 6 skipped; internal packages pass; web 1947 passed; a real-system run on a disposable Debian 13 VM with a disposable test CA ([evidence](deploy/e2e/d038/alpha110-debian13-20261026/README.md)); browser batch 33. Open: nothing measured on an installed server; no Ubuntu VM run; no real CA; race shards by CI; one address for several servers and customers' `webmail.<domain>` names not built. A candidate is not acceptance; P0.1–P0.5 stay **partial**; no P0 item is closed or advanced ([release notes](docs/RELEASE-NOTES-v0.1.0-alpha.110.md)).
- **v0.1.0-alpha.111 was published on 2026-10-29 (UTC): release commit `34786df48`, GitHub pre-release at 11:33:42Z, download portal at about 11:44Z after the assets and signature were verified and the public check passed (26/26); nothing from it is on an installed server yet.** Written on the branch `feat/setup-wizard-v2` from `main` at the publication record of alpha.110 (`79059a644`; release commit `3abeb40d137e2664988a2a3735f2a44361f5774b`). One release ships what was planned as alpha.111 to alpha.115, the Beta 1 setup: setup wizard v2 (main domain first, one or two servers, roles, names from the main domain, where DNS lives: the owner's own pair with either server as the main DNS server, an external provider, or one server standalone); the second server joins by code (24 characters, pinned to the first panel's key, shown once, 24 hours, 5 wrong tries per address and 50 in total, one join on a lost answer); existing-record import and the mail records (MX, merged SPF, DMARC, DKIM), reverse DNS as an open task; the live registrar check of nameservers and glue (unknown is never "not yet"); the DNS page as one picture (`GET /api/v1/dns/overview`, Move mail, the first site); the setup link between the servers (pinned key, keyed hashes and sealed secrets, kept until the backup reports ready, texts by role); mail after DNS, one mail receiver (`server_setup_peer_mail_both`); waits for a starting or busy host and a clock behind the certificate authority; an owner's native DNS edit kept and reported. No upgrade path from earlier alpha setups is promised: the test servers are reinstalled (fresh OS, the customer installer, the wizard on the first server, a join code on the second, registrar NS and glue). No schema change (46); sequence 111. Evidence on the candidate tree: Agent 4870 passed, 29 skipped, one known environment failure (`TestTheReal1620ArchiveVerifiesWithThePinnedKey`); Panel 3601 passed, 6 skipped; internal packages pass; web 1980 passed; four runs on disposable VMs in a lab network from fresh installs ([first](deploy/e2e/dns-pair-acceptance/evidence/beta1-20261029/SUMMARY.md), [second](deploy/e2e/dns-pair-acceptance/evidence/beta1b-20261029/SUMMARY.md), [third](deploy/e2e/dns-pair-acceptance/evidence/beta1c-20261029/SUMMARY.md), [fourth](deploy/e2e/dns-pair-acceptance/evidence/beta1d-20261029/SUMMARY.md)): the fourth, on the candidate's product code `68a9915a0`, took both two-server layouts to ready end to end, with reboots resumed and nothing done twice. Open: the source check is IPv4 only; a second server that lost its link rejoins with a new code; no adopt or hand-back after an owner's native DNS edit; PowerDNS provenance after install and in recovery by version rule only; no "add a second server later" and no "Move main DNS"; mail on both servers refused; a resumed install refused as busy is a verified failure; a backward clock jump during a mail step can fail it (Edit plan recovers); not measured natively: licence behaviour, a busy wait mid-run, the mail certificate at a large clock skew, a bare-401 link refusal, IPv6 and reverse DNS; nothing measured on an installed server; race shards by CI. A candidate is not acceptance; P0.1–P0.5 stay **partial**; no P0 item is closed or advanced ([release notes](docs/RELEASE-NOTES-v0.1.0-alpha.111.md)).

### Latest DNS results and their limits

- A [current-source BIND/PowerDNS native trial](deploy/e2e/dns-kill-matrix/NATIVE-BIND-PDNS-CURRENT-SOURCE-SMOKE-20260927.md) verified initial transfer from managed BIND on Debian to panel-free PowerDNS on Arch. SOA, NS and selected A answers matched over UDP/TCP before and after both guests rebooted; the actual Panel and Agent units stayed disabled. The bundle was local and unsigned. Later record changes, the reverse topology, installed servers and update recovery remain untested here; P0.4/P0.5 stay open.
- A [disposable PowerDNS-primary/BIND-secondary native trial](deploy/e2e/dns-kill-matrix/evidence/pdns-master-bind-20260928/contract.json) transferred a `MASTER` member and its catalog from Debian PowerDNS 4.9.17 to panel-free Arch BIND. Both answered the same SOA/A over UDP/TCP. A separate [daemon-transition measurement](deploy/e2e/dns-kill-matrix/evidence/pdns-native-transform-20260927/contract.json) found PowerDNS-generated SOA/serial, `CATALOG-HASH`, WAL/SHM and a different catalog PTR owner. The producer-aware AXFR parser has focused tests, but the product switch, reboot and independent rollback were not exercised; the paired-primary gate remains closed.
- The PowerDNS-primary path in a DNS pair remains blocked in setup and engine preview before an Agent mutation is claimed. The [failed native switch](deploy/e2e/dns-kill-matrix/NATIVE-PDNS-BIND-PEER-STAGE2-20260927.md) found a changed PowerDNS producer catalog; [PowerDNS documents](https://doc.powerdns.com/authoritative/catalog.html) automatic serial advances. V1 cannot prove that live target or safely roll it back. [V3 code](docs/PDNS-PRIMARY-SWITCH-V3-DESIGN.md) now separates the source and native serials, records exact target evidence, and supports a protected prestart owner rollback. An Agent-mediated, same-request poststart forward path now has checkpoint and drift package tests. Owner-approved committed-journal archiving is implemented in source; its durable publication and active-record retirement have focused interruption tests. Product fault/reboot acceptance remains open. V3 evidence refuses application replacement unless the target Agent explicitly declares the v3 reader (`pdns-native-catalog-v3`, alpha.114) or is alpha.113's exact Agent, which wrote it; the old evidence-policy marker alone is insufficient (alpha.114 E7). The safety gate stays closed; P0.4/P0.5 remain open.
- A [fresh paired PowerDNS-primary V3 native fault trial](deploy/e2e/dns-kill-matrix/evidence/pdns-v3-native-20260928/README.md) used an uninitialized Debian primary and panel-free Arch BIND secondary. After the `target-enable-intent` process cut, the first separate same-request recovery reached a terminal `succeeded` ledger receipt, archived its V3 journal, and preserved UDP/TCP authority across a management-disabled primary reboot. An earlier run safely retained an unknown result when Debian PowerDNS kept catalog NS RDATA unchanged while normalizing SOA; later host reconciliation preserved that historical failure. The two SSH-launched cuts returned `255`; a third fresh run independently recorded `Result=signal`, `ExecMainStatus=9` (SIGKILL) under systemd and again recovered the exact request on its first attempt. No shell exit `137` is claimed. Existing BIND-to-PowerDNS migration, owner edits, independent inverse, later cuts and full pair lifecycle remain untested; the public gate and P0.4/P0.5 remain open.
- [Fresh PowerDNS V3 prestart inverse](deploy/e2e/dns-kill-matrix/evidence/pdns-v3-prestart-20260928/README.md) now has one independent, manifest-verified owner-CLI recovery after a real SIGKILL before target start on disposable Debian. Two earlier fresh attempts refused without effects and exposed overly strict masked-unit cgroup and loopback-stub listener checks; both were narrowed with focused regressions. The clean attempt restored the pre-switch inactive/masked PowerDNS state, removed the candidate database and active journal, retained a terminal rollback verdict across a management-disabled reboot, and left the original switch job correctly failed. The native exact-request status trial found a missing volatile lock after reboot; the journal-free terminal-ledger path now has focused tests and a separate disposable Debian reboot check using that same canonical historical ledger, without a producer/inverse replay or installed kit. Later cuts, migration and public admission remain open; P0.4/P0.5 stay partial.
- Separate future engine-migration gap: moving an existing paired managed BIND primary to PowerDNS is not established by the fresh V3 path or standalone V4 adapter. It needs its own paired source/native target proof and recovery trials. This is distinct from accepting a fresh PowerDNS-primary/BIND-secondary setup.
- Immediate two-topology acceptance path: the disposable BIND-primary/PowerDNS-secondary pair has initial authority, terminal edit, owner-enrolled terminal delete/re-add, and management-disabled reboot evidence, but ordinary owner enrollment and fault cells remain open. A [fresh PowerDNS-primary/BIND-secondary V3 trial](deploy/e2e/dns-kill-matrix/evidence/pdns-v3-zone-20260928/README.md) now has a real target-enable-intent SIGKILL with separate same-request recovery, terminal add/edit/delete/re-add for an authoritative child zone, and both native services answering after management-disabled reboots. In that trial, a parentless deletion correctly remained pending without authenticated peer-native absence proof. Public setup/RPC admission, ordinary owner enrollment, later fault cells, owner edits and independent inverse remain open; P0.4/P0.5 and the paired-primary gate are not complete.
- An [owner-operated BIND inspector enrollment trial](deploy/e2e/dns-kill-matrix/evidence/owner-bind-enrollment-20260928/README.md) exercised local primary/secondary enrollment, fixed-command SSH authentication, reboot persistence, explicit revocation and native BIND survival on disposable Debian/Arch guests. The final secondary state is configured, not a proven deletion response. A valid transferred-catalog challenge, product host-key pin, interrupted-install cleanup/rotation, native Debian secondary and packaging remain open; P0.4/P0.5 stay partial.
- A later [owner-enrolled PowerDNS-primary/BIND-secondary parentless deletion trial](deploy/e2e/dns-kill-matrix/evidence/pdns-bind-owner-proof-20260928/README.md) used the pinned product SSH transport and native transferred-catalog/BIND-zone observation. The actual V3 Agent deletion reached a terminal durable receipt; after secondary reboot the catalog was empty and the zone unloaded with management absent. This closes that earlier experiment only. Product packaging/admission, other cuts and independent inverse remain open; P0.4/P0.5 stay partial.
- [Explicit owner enrollment resume](deploy/e2e/dns-kill-matrix/evidence/owner-bind-resume-20260928/README.md) now reuses exact staged BIND inspector files and the restricted account. A disposable Arch trial completed materialized SSH interruption states, repeated a completed enrollment without replacing its key, reauthorized after explicit revocation, and preserved an owner SSH edit while refusing continuation. Native BIND stayed active. This is not a process-kill/power-loss trial; Debian, remaining cuts, cleanup/rotation and product packaging remain open.
- [Debian owner resume and archive integration](deploy/e2e/dns-kill-matrix/evidence/owner-bind-debian-20260928/README.md) passed the same materialized resume checkpoints with the current strict account checks on native Debian BIND/OpenSSH. The ordinary CLI preserved an owner SSH edit and kept the key revoked with BIND active. Source packaging now carries optional owner tools without running enrollment; the real dist recipe passed modes, checksum/tamper and umask reproducibility checks with actual tools and inert unrelated payloads. This closes these Debian checkpoints and source archive integration, not full enrollment, public admission, a signed release or independent inverse.
- The independent fresh-PowerDNS V3 executable checker incorrectly expected `unix.Stat_t` from `os.Lstat`/`File.Stat`, which actually return `syscall.Stat_t` on Linux. A real root-owned-file regression reproduced rejection of valid metadata; the corrected checker now passes the complete recovery package tests and rejects changed content, wrong owner/mode, special permission bits and symlink/hardlink inputs. The root-only temporary-file regression is wired into CI. No schema or recovery decision changed; this is a file-proof correction, not native independent recovery acceptance.
- [Managed BIND V3 deletion](deploy/e2e/dns-kill-matrix/NATIVE-BIND-V3-DELETION-TERMINAL-20260926.md) reached a verified terminal result with a parent-authoritative, panel-free secondary. Native removal survived reboot. Without that parent proof, deletion remains pending; `REFUSED` alone never proves absence.
- [Paired target-staged/after-write](deploy/e2e/dns-kill-matrix/NATIVE-BIND-PAIR-TARGET-STAGED-20260926.md) passed a real SIGKILL, same-request Agent recovery, secondary transfer and subsequent management-disabled reboot. Reboot observations are documented separately from its sealed fault archive.
- [PowerDNS owner-edit refusal](deploy/e2e/dns-kill-matrix/NATIVE-PDNS-OWNER-EDIT-20260925.md) preserved a post-kill owner edit, the journal and native serving. It proves bounded refusal, not concurrent-edit safety at every effect or an independent inverse.
- Standalone managed BIND to initially inactive and disabled PowerDNS now has V4 frozen-candidate and protected owner-CLI rollback source code for pre-activation cuts. The owner command can first record an exact rollback decision for an interrupted intent, target-staged or source-stopped operation; it then replays the same request. Source code also handles an enabled but inactive pre-start target only with a durable V4 enable-intent checkpoint. The producer is not wired, and no native trial or post-start or committed recovery is accepted; see [the exact scope](docs/DNS-ENGINE-ARTIFACT.md#standalone-bind-to-powerdns-v4-recovery-code-scope-2026-09-27). P0.4 remains open.
- The [DNS inventory](deploy/e2e/dns-kill-matrix/README.md) has 510 raw combinations: 268 applicable/runnable and 242 explicit N/A. **268 is not a passed-test count or a ready-fixture count.** Missing managed-BIND and legacy-secondary fixture producers, later paired phases and unexecuted cells remain open. Repeating a measured cell does not increase phase coverage.
- The September 12 cross-engine removal claim was corrected: its negative reply was insufficient evidence. New BIND/BIND success does not retroactively close BIND/PowerDNS acceptance.

- 2026-09-29: a read-only audit of `e9d1019d` produced the [DNS recovery acceptance register](docs/DNS-RECOVERY-ACCEPTANCE.md). It found one reachable path with no recovery contract: switching a serving BIND to PowerDNS on a standalone host or paired secondary wrote the legacy V1 journal, had only the Agent's own inverse, and had never been tried natively. [D-026](docs/DECISIONS.md#d-026--dns-engine-recovery-refuse-the-unrecoverable-switch-accept-same-operation-recovery-for-first-installs) declares it unsupported for this release; Panel, setup and Agent now refuse it before any mutation (`bind_source_pdns_switch_unsupported`) with the reason and next action on screen. Startup recovery of an existing journal does not pass through the gate. Same-operation Agent recovery is accepted for first installs. The kill-matrix fixture was extended to prepare fresh standalone PowerDNS and fresh standalone BIND target-verified cells; that is preparation, not evidence, and the 268 runnable count did not change. `cmd/panel` and the new `cmd/agent` tests pass locally; the full `cmd/agent` package cannot run cleanly on the local WSL guest under any user/group layout and fails identically at `e9d1019d`, so its full verification remains a CI matter for an unpushed branch.
- 2026-09-29 to 2026-10-01: kill-matrix batches 4 to 12 and seven product-flow pair runs on two disposable CelikPanel servers closed item 2 with named limits ([register](docs/DNS-RECOVERY-ACCEPTANCE.md#item-2-status-closed-on-2026-10-01-with-named-limits)). [Pair 7](deploy/e2e/dns-pair-acceptance/evidence/pair7-20261001/README.md) passed every step on BIND/BIND, BIND/PowerDNS and PowerDNS/BIND, including zone deletion proven on the secondary after the owner's `dns-peer-enroll`, re-add, a reboot with the panel and Agent disabled while DNS kept answering, and management return; [batch 12](deploy/e2e/dns-kill-matrix/evidence/batch12-zero-zone-complete-20261001/README.md) completed the zero-zone fresh PowerDNS primary cells with a parentless deletion resumed after enrollment. Eleven product defects were found only by these native runs and closed in source on the way; each is in the register with its evidence. The fresh paired PowerDNS primary gate is open on the main line within the measured envelope ([D-028](docs/DECISIONS.md#d-028--the-fresh-paired-powerdns-primary-is-offered-within-the-measured-envelope)). P0.4 and P0.5 stay partial: no SIGKILL inside a zone-sync operation, one run per cell on a laptop host with the test-only license, the re-stamp admission and proof time-out not observed natively, no installed server touched.

### Next work, in dependency order

| Order | Work within the existing plan | Exit evidence |
|---|---|---|
| 1 | P0.4: the [DNS recovery acceptance register](docs/DNS-RECOVERY-ACCEPTANCE.md) (2026-09-29) binds every DNS engine mutation the product can start to passed / named gap / unsupported. Per [D-026](docs/DECISIONS.md#d-026--dns-engine-recovery-refuse-the-unrecoverable-switch-accept-same-operation-recovery-for-first-installs) the serving-BIND→PowerDNS switch is now refused in Panel, setup and Agent for every topology (`bind_source_pdns_switch_unsupported`; component tests pass) and same-operation Agent recovery is the accepted contract for first installs. Four bounded Debian protected owner-CLI paths have native evidence (external PowerDNS adoption, PowerDNS-to-BIND rollback, one running-BIND adoption rollback, one fresh PowerDNS V3 prestart inverse). Four fresh-install cells ran natively on 2026-09-29 ([evidence](deploy/e2e/dns-kill-matrix/evidence/fresh-install-20260929/README.md)): fresh PowerDNS after target start and fresh BIND after target start (Debian and Arch) recovered on the same request; fresh PowerDNS cut before target start **failed** — the rollback's stopped-target proof rejected the never-started, install-masked unit. Fixed in `1c336f6d`; the [re-run](deploy/e2e/dns-kill-matrix/evidence/fresh-install-rerun-20260929/README.md) of the `target-staged` and `intent` cells on the fixed source rolled back at startup and converged on the same-request retry. Owner-command guidance (D-024) is closed in source: the status command and Agent refusals name the exact owner command and request id, or say that none applies. That work found an open code gap: after a restarted Agent releases its lease (`released-undecided`), `recover-dns-bind-switch`, `recover-dns-bind-adoption` and `recover-dns-pdns-adoption` refuse the journal, so an interrupted PowerDNS→BIND switch or adoption has no admitted owner command while the Agent runs; earlier native passes were taken with the Agent inactive. The admission rule (exactly the Agent's deliberate release, no schema change, no ledger rewrite; truthful text computed at read time) and the controller flow `--owner-inverse-after-restart` are in source. Native result: the first run on `7ad24282` failed with safety passed (the owner inverse rejected the never-started, guard-masked BIND target), fixed in `411398d9`, and the [re-run](deploy/e2e/dns-kill-matrix/evidence/owner-inverse-after-restart-rerun-20260929/README.md) of the `target-staged` and `intent` cells passed with the Agent restarted and running — PowerDNS served on the same process throughout and BIND never started. The post-stop cuts (`source-stopped`, `target-started`) then [passed](deploy/e2e/dns-kill-matrix/evidence/owner-inverse-critical-20260929/README.md) on the critical variant of the flow: PowerDNS served again as the only authority with the zone serial unchanged; measured PowerDNS outage upper bounds were 21.6 s and 9.4 s and DNS is not continuous in those cells by construction. **Item 1 is closed as of 2026-09-29 with named limits** (owner decision the same day): fresh BIND, fresh PowerDNS, PowerDNS→BIND and external PowerDNS adoption on a standalone host have native same-operation recovery evidence before and after the target starts; paths without a recovery contract are refused in code. Carried to item 2 by name in the [register](docs/DNS-RECOVERY-ACCEPTANCE.md): all paired topologies, running-BIND and PowerDNS adoption with a running Agent (component tests only), stopped-BIND takeover and BIND reinstall (no native trial), V2 before-write and rolled-back cells, reboot cells, re-run exit status and on-disk residue. Closing item 1 does not close P0.4. Fresh paired-secondary cells need a panel-free native primary peer the fixture does not have; they move to item 2 and stay open. Item 1/P0.4 are not complete. | [Acceptance register](docs/DNS-RECOVERY-ACCEPTANCE.md); [Running-BIND adoption](deploy/e2e/dns-kill-matrix/NATIVE-BIND-ADOPTION-OWNER-CLI-20260927.md), [PowerDNS-to-BIND rollback](deploy/e2e/dns-kill-matrix/NATIVE-BIND-PROTECTED-OWNER-CLI-20260927.md), [PowerDNS adoption](deploy/e2e/dns-kill-matrix/NATIVE-PDNS-PROTECTED-OWNER-CLI-20260926.md), and [fresh PowerDNS V3 prestart inverse](deploy/e2e/dns-kill-matrix/evidence/pdns-v3-prestart-20260928/README.md). Detailed trial limits are in each report. |
| 2 | P0.4/P0.5: complete missing source/peer fixtures and practical deletion verification without requiring a parent zone or a remote panel. Carried from item 1 (2026-09-29, named in the [register](docs/DNS-RECOVERY-ACCEPTANCE.md)): a panel-free native primary peer for fresh paired-secondary cells, adoption inverses with a running Agent, stopped-BIND takeover and BIND reinstall cells, V2 before-write and rolled-back cells, reboot cells. **Item 2 is closed as of 2026-10-01 with named limits** ([register section](docs/DNS-RECOVERY-ACCEPTANCE.md#item-2-status-closed-on-2026-10-01-with-named-limits)). The kill matrix ran batches 4 to 12 (panel-free BIND and PowerDNS primary peers; fresh BIND and PowerDNS secondaries cut before and after start with management-disabled reboots; stopped-BIND takeover; V2 before-write and rolled-back cells; the fresh paired PowerDNS primary through the public RPC with one zone and with zero zones, owner edits held, an Agent-released job finished by the owner command, a parentless deletion resumed after owner enrollment) and the product-flow pair driver ran seven times on two disposable CelikPanel servers; [pair 7](deploy/e2e/dns-pair-acceptance/evidence/pair7-20261001/README.md) passed every step on BIND/BIND, BIND/PowerDNS and PowerDNS/BIND: setup, zone add, record edit, zone delete with the product's proof after the owner enrollment (`dns-peer-enroll`, BIND and PowerDNS secondaries), re-add, a reboot with the panel and Agent disabled while DNS kept answering, and management return. Eleven product defects were found only by the native runs and closed in source on the way (zero-zone catalog check, wizard states and license refresh, evidence in the customer archive, rndc key on Arch, PowerDNS notify port, loopback catalog transfer and inspector reasons on the managed secondary, mail stage on a DNS-only domain, the owner's inspector on a managed PowerDNS secondary, the BIND primary plan's source state, the daemon re-stamp taken for an owner change, a positive proof discarded at the wave bound). On that evidence the fresh paired PowerDNS primary gate is open on the main line within the measured envelope ([D-028](docs/DECISIONS.md#d-028--the-fresh-paired-powerdns-primary-is-offered-within-the-measured-envelope)). Register rows 3, 5, 6, 12 and 17 are PASSED with limits; rows 8 and 14 stay GAP; the named limits (one run per cell, laptop host, test-only license, no SIGKILL inside zone-sync, the re-stamp admission and proof time-out not observed natively, a version-1 BIND secondary with no upgrade trigger, the e2e harness in the customer archive) are in the register. Closing item 2 does not close P0.4 or P0.5 and authorises no installed-panel update. | Real supported primary/secondary combinations prove add/edit/delete, native loaded-zone state and reboot; uncertainty gives an actionable same-operation recovery path. Do not reclassify fixture gaps as N/A. |
| 3 | P0.1–P0.5: close the remaining end-to-end update, access, schema, TLS/enrollment and workload matrix. **Item 3 is closed as of 2026-10-01 with named limits** ([contract section](docs/RESILIENCE-CONTRACT.md#roadmap-item-3-status-closed-on-2026-10-01-with-named-limits-p01p02p03p05)). Owner-started update runs upd2 to upd6 on disposable Debian 13 and Arch guests (upd1 reached no update) measured: a good candidate installed through the Panel's update-start API as the logged-in owner; a candidate failing before completion returned to the previous release automatically, also after a second fault (VM reset on Debian, SIGKILL on Arch); a candidate failing after completion retried three times, paused with its cause kept, and finished after the owner's printed retry; cron never interrupted and the site interrupted only around the injected VM reset (about 22 s at most); with Panel and Agent disabled across a reboot, site, database, cron and firewall kept serving (SMTP on Debian) and the renewal timer kept its state. The product defects those runs found are closed in source. Closing item 3 closes no P0 item: fixture signing and loopback origin, few repetitions and no browser, no Ubuntu, no power loss, no rollback after completion, no live status at the Panel's address while it is stopped, and paths not triggered natively stay named in the contract section. | Owner UI update admission, failed candidate, automatic rollback, a second recovery fault, authenticated guidance and preserved native workloads agree on one operation. Each claimed platform/version combination has retained evidence. |
| 4 | Release review of the exact candidate and a short owner test path. **Candidate review done; the candidate's exact code (`f6cdd5a0`) has one complete run of the update matrix on 2026-10-02/03 and publication waits for the owner** ([release notes](docs/RELEASE-NOTES-v0.1.0-alpha.81.md)). The customer archive no longer ships the harness, test scripts or evidence and the signing step refuses one that does. A read-only review of the update path found seven defects, all seven corrected in source (component tests; residuals are listed in the contract section); the most important was that a worker started by v0.1.0-alpha.80 wrote no status record, so the new guidance never appeared on the first upgrade. That first upgrade was then measured, one run per case, from the alpha.80 source rebuilt with a test license (not the signed archive) on Debian 13 and Ubuntu 24.04 (good candidate, owner continuation, defective candidate returning to alpha.80); Arch from alpha.80 was not measured. Ubuntu exposed that an idle package helper blocked setup and could refuse an update start; the first fix did not hold on a real system, the corrected one was measured. Open for the owner: the version number; the root-only packaging tests (18) on a disposable machine or CI; production signing and its compatibility check; whether the vendor publishing tools stay in the archive; the owner test; every installed-panel update. After the review corrections, the Panel's deferred retry of its mail startup steps was added and measured, and the whole matrix was run once more on the final code (upd13: 20 cells, no candidate defect). Named limits are in the release notes; no P0 item is closed. **State on 2026-10-09:** the release is published as `v0.1.0-alpha.81` (tag at `a0beb726`, 2026-10-04). Reported by the owner, and not recorded in a file here: the publication steps (merge of pull request #204, tag, portal publication), the verification of the six signed assets, and the update of the two installed panels (one Ubuntu 24.04, one Debian 13) from the panel's own update screen on 2026-10-08. | All required acceptance items are closed, or a deliberately scoped release states its still-open limits. Verify signed artifacts and recovery compatibility; only the user starts installed-panel updates. |
| 5 | Release review of `v0.1.0-alpha.82` (see "Release state — October 10, 2026" above). **Published 2026-10-10 (tag on `2a0af8866`; 22 of 22 CI jobs; six assets; portal published by the owner; both installed servers updated by the owner from the panel's update screen); the number is v0.1.0-alpha.82 (owner decision of 2026-10-10).** A seventh native record, a real Chrome against the published code, passed the update-window and hidden-tab cells and failed the cold page load (the `RecoveryAccess` gate); it is retained with its intake corrections. Four native runs, one follow-up and one reading of `postconf` on 2026-10-08 and 2026-10-09 measured the settings writes, the service actions, the request identity, the update from the published v0.1.0-alpha.81 (at `cfa329676`) and the last corrections on fresh guests (at `557b554eb`, PHP sites on Arch included); the one failed check, the note after a Postfix stop on Ubuntu 24.04, was corrected and measured again. The `postconf` correction (`67b62cc0f`) rests on one reading of the real program and component tests. The update matrix was repeated at `67b62cc0f` on 2026-10-09 in a fifth run: all ten cells reached the end the third run measured, once each, with guest disks in memory. The final code (`72b879eea`, which adds the Panel's narrower `Strict-Transport-Security` header, [D-030](docs/DECISIONS.md)) was then installed fresh on three platforms, its header read on the guests and one update per platform verified, in a sixth run. Not repeated on the final code: the settings-write, request-identity and full service-action cells, and seven update cells. Not run on a real system: the corrected mail certificate path. Decided by the owner on 2026-10-10: the number; the fresh-install measurement before publication; the header change. The owner's own test is the update of the two installed servers, started by the owner from the panel's update screen, with no disposable server. Done by the owner on 2026-10-10: the release sequence variable, merge, tag and portal publication; production signing ran in CI on the tag and the assets were verified; both installed-panel updates (the owner started them). Carried to the next release: the audit of what an owner's edit of a generated site configuration file meets at a Panel start, and the open list under "Release state" ("Open for the next release (2026-10-10, after publication)"), which includes four owner observations from the installed updates and the first-load interstitial. No P0 item is closed or advanced. | The fifth and sixth runs are retained ([update matrix](deploy/e2e/release-recovery/evidence/set5-20261009/README.md), [fresh install and header](deploy/e2e/release-recovery/evidence/set6-20261009/README.md)) and the [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.82.md) say which check rests on which code. The release states its still-open limits. Verify signed artifacts and recovery compatibility; only the user starts installed-panel updates. |
| 6 | Release review of `v0.1.0-alpha.83` (see "Release state — October 10, 2026" above, the entry for this release). **Published 2026-10-11 (tag on `0447558e9`; CI on the tag 24 jobs, successful; six assets; portal published by the owner); both installed servers were updated to it by the owner on 2026-10-11, found serving its interface from outside on 2026-10-12, and shown on the owner's two screenshots of 2026-10-12 (recorded, with open parts); the number is v0.1.0-alpha.83 (owner decision of 2026-10-11); D-031 enters it.** Seven native records (the seventh to the thirteenth, 2026-10-10 and 2026-10-11, disposable guests, test-licence builds, updates from the tags' source rebuilt) measured the interfaces of alpha.81 and alpha.82 in a real Chrome, the first load and the access wait of the candidate, what v0.1.0-alpha.82 does with an owner's edit, the first part of D-031, its corrections, its second step (pool, application unit) with the update from alpha.82, and the corrections after that, on Debian 13, Ubuntu 24.04 and Arch except where a record says otherwise; the thirteenth ran on Debian 13 and Ubuntu 24.04 only. The changes made after the thirteenth record have component tests only. Done by the owner on 2026-10-11: the release sequence variable set to 83, the decision that the vendor publishing tools and two recovery scripts stay in the archive, merge, tag, portal publication; the six signed assets were produced by CI on the tag and checked (a read of the branch protection showed no rename of required checks was needed). Installed panels: not updated when the publication record was written on 2026-10-11; on 2026-10-12 a read from outside found both serving this release's interface, so the owner updated both from the panel's own update screen on 2026-10-11. The owner's two screenshots of 2026-10-12 show v0.1.0-alpha.83 in the sidebar of both (its build id wraps mid-word), a Dashboard on the first server, and on the second the setup page saying "Setup stopped: its plan was reopened" with the last step "Stopped" and none "In progress", its final check waiting for a reverse DNS (PTR) record only the owner can change. Not reported: the full-screen licence page during the restart, the update notice against the card, the momentary licence page on a direct load of the setup address, the update's verification result inside the panel, the Agent's version, the `postconf -n >/dev/null` output; both servers have no domains, so the site-file adoption of the first start had nothing to adopt there and the Domains row cannot be seen. No P0 item is closed or advanced; this is the owner's observation, not acceptance evidence. | The [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.83.md) say which check rests on which code and list the limits; the records are under `deploy/e2e/release-recovery/evidence/`. Verify signed artifacts and recovery compatibility; only the user starts installed-panel updates. |
| 7 | Release review of `v0.1.0-alpha.84` (see "Release state — October 10, 2026" above, the entry for this release). **Published 2026-10-13 (tag on `f0157e6c8`; CI on the tag 24 jobs, successful; six assets; portal published by the owner); both installed servers were updated to it by the owner on 2026-10-13 (still serving the interface build of v0.1.0-alpha.83 at a read from outside at 16:16 UTC; serving alpha.84's at 16:59 UTC) and shown on the owner's two screenshots of 2026-10-13 (recorded, with open parts); the number is v0.1.0-alpha.84 (owner decision of 2026-10-13); D-032 enters it.** The Dashboard's "System services" card checks the components by itself, the server states a scan's age and the time left on the licence, and an unreachable Agent is named. Four native records (the fourteenth to the seventeenth, 2026-10-12 and 2026-10-13, disposable guests, test-licence builds, real headless Chrome) measured it: the seventeenth, on the release commit itself, covered fresh installs on Debian 13 and Ubuntu 24.04 and the update from alpha.83 on Debian 13 only, and left two open items. Done by the owner on 2026-10-13: merge of #207 then #208, the release sequence variable set to 84, tag, portal publication; the six signed assets were produced by CI on the tag and checked. Process note: the tag was pushed while the CI run on the main commit was still in progress (it passed afterwards; the same tree had passed 24 of 24 on the pull request); (corrected 2026-10-14: the publishing job depends on the packaging job, which depends on every test and build job of the same run, so a tag's assets are published only after that run passed; the note about the order between the run on main and the tag stands). Installed panels: not updated when the publication record was written; on 2026-10-13 a read from outside found both serving this release's interface, so the owner updated both from the panel's own update screen. The owner's two screenshots show v0.1.0-alpha.84 in the sidebar of both (its build id still wraps mid-word), on the first server a Dashboard whose "System services" card reads "5 / 5 running / installed" with nothing pressed, and on the second the setup page unchanged from alpha.83, its final check waiting for a reverse DNS (PTR) record only the owner can change. Not reported: the update's verification result inside the panel, the Agent's version, the full-screen licence page during the update, the `postconf -n >/dev/null` output; both servers have no domains, so the D-031 question stays open on installed servers. No P0 item is closed or advanced; publication is not product acceptance, and this is the owner's observation and an outside read, not acceptance evidence. | The [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.84.md) say which check rests on which code and list the limits; the records are under `deploy/e2e/release-recovery/evidence/`. Verify signed artifacts and recovery compatibility; only the user starts installed-panel updates. |
| 8 | Release review of `v0.1.0-alpha.85` (see "Release state — October 10, 2026" above, the entry for this release). **Published 2026-10-15 (tag on `36c33c45`; CI on the tag 24 jobs, successful; six assets; portal published by the release preparer); installed panels not updated when the publication record was written, then updated by the owner from the panel's own update screen (report of 2026-10-15, recorded 09:58Z); the number v0.1.0-alpha.85 was chosen by the release preparer under the owner's standing instruction of 2026-10-13 (release preparation `5443fe055`, sequence 85 after 84); D-033 enters it.** The owner's rule of 2026-10-14 after the last setup step on the second installed server: a screen that makes the owner wait shows that it waits or says that nothing needs to be done, and ends with an honest "not known yet" after a bound. Setup finishes on the owner's passing check and names the reverse DNS wait; an audit of 37 waiting states changed 19 (16, then the 3 the owner decided the same day); O4–O6 of alpha.84, the Mail stacks card, typed mail profile sentences, the HSTS time left on the server's clock and the sidebar build id are corrected; the Agent asks the next resolver on a stale PTR. One native record (the eighteenth, set16, 2026-10-14, disposable guests, test-licence builds of a fixture commit, real headless Chrome) measured a fresh install on Debian 13 and the update from alpha.84 on Debian 13 and Ubuntu 24.04, good and defective (`update_verified`; `recovered` / `rollback_verified`; the ledger after the return `equal-except-volatile`, only `observed_at`). Not reached natively: "Finishing setup" and the update card's busy state. Done on 2026-10-15: pull request #210 squash-merged by the owner; the run on the main commit failed once on two jobs before any step ran (the download of `actions/setup-go@v6`), was re-run by the release preparer and succeeded, and only then was the tag pushed (the intended order was followed); the owner set the release sequence variable to 85 and pushed the tag; CI signed six assets; the assets and the portal package were checked from a download by the preparer; the preparer published the portal (the first invocation stopped at parameter binding before any transfer, because `$PSScriptRoot` is empty in a parameter default: open for the next release). Owner's report after the updates (screenshots, an outside read, not acceptance evidence): both servers show v0.1.0-alpha.85 and the sidebar build id on one line; Frankfurt's update page showed a warning-coloured "could not be read just now / not known whether it has finished" notice plus a toast during the update's own expected restart, which the owner finds reads like a problem when nothing is wrong (open for the next release under D-033 and D-024: calm progress with the T+ counter inside the expected window, the warning and "not known" wording only after it or on a verified failure, one notice; `web/src/components/SystemUpdateOperation.tsx`, `PanelUpdateCard.tsx`); Boston's Dashboard read 5 / 5 services and "Nothing CelikPanel read needs action" (its earlier failed read has no known cause); Frankfurt's Dashboard showed "Checking…" states, result not captured; raw audit ids remain in "Recent activity". Not reported: the full-screen licence page, the Agent's version, Frankfurt's setup final step after the update, `postconf -n >/dev/null`. No installed server measured by the release preparer; no P0 item is closed or advanced; publication is not product acceptance, and set16 is a measurement, not acceptance evidence. | The [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.85.md) say which check rests on which code and list the limits; the records are under `deploy/e2e/release-recovery/evidence/`. Verify signed artifacts and recovery compatibility; only the user starts installed-panel updates. |
| 9 | Release review of `v0.1.0-alpha.86` (see "Release state — October 10, 2026" above, the entry for this release). **Published 2026-10-15 (tag on `8d260f31`; CI on the tag 24 jobs, successful; six assets; portal published by the release preparer); installed panels not updated when the publication record was written; the number v0.1.0-alpha.86 was chosen by the release preparer under the owner's standing instruction of 2026-10-13 (release preparation `313f3eea2`, sequence 86 after 85); D-033 and D-024 apply, no new decision.** The owner's observation of 2026-10-15 during the real update to alpha.85: the update's own restart was shown with a warning and a toast saying the state was not known, although nothing was wrong. The candidate shows that restart as calm progress, keeps the warning and "not known" wording for after a bound (6 minutes from the start, at least 2 minutes from the first lost read) or a verified failure, and says it in one notice. Besides: the publishing script's relative-path defect; reads only while the tab is visible; set16 O1–O3 (the page language, 27 component names and descriptions in Turkish, 179 audit actions as sentences); `system` reserved as a username; no sentence asks for a rescan, and a component's own page checks an unverifiable record by itself; the platform and role names in mail-profile sentences; the resolver behind the reverse DNS sentence (needs an Agent update); the Store's "State not known yet"; after the native records, the licence gate and the session gate stay quiet through the update's restart (set17 D1) and the navigation lock covers the restart, at the latest 6 minutes from the start (set17b F1, the release preparer's decision under D-033, not an owner decision), all web only. Component tests (web 1483 of 1483 at `7265d3c99`) and browser batches 13 to 15 against the mock; native records [set17](deploy/e2e/release-recovery/evidence/set17-20261015/README.md) (at `313f3eea2`) and [set17b](deploy/e2e/release-recovery/evidence/set17b-20261015/README.md) (at `ecd2a5f08`, a restart outage of about 3 minutes made by a lab delay): the candidate's page stayed calm with no "not known" wording in all five candidate runs where alpha.85's page showed it; set17 D1 not reproduced in set17b's two runs (mechanism not established); F1's change after set17b and the `PANEL_STARTING` path not measured natively. Done on 2026-10-15, all by the release preparer under the owner's instruction: pull request #213 squash-merged; the run on the main commit succeeded (24 jobs) and only then was the tag pushed (the intended order was followed); the release sequence variable set from 85 to 86; CI signed six assets; the assets and the portal package were checked from a download by the preparer; the preparer published the portal (the invocation used the absolute path, so the relative-path correction was not exercised by it) and read the public site from outside. Limits: tag files via `git archive` on Windows, no promoter rehearsal against a copy of the live site, no file-by-file comparison with alpha.85's package, the publisher's own test not run. To be reported by the owner after updating: both servers' update result and what the update page showed during the restart (the calm notice, no gate dialog, the lock), the full-screen licence page, the Agent's version, Frankfurt's setup final step, `postconf -n >/dev/null`. No installed server measured; no P0 item is closed or advanced; publication is not acceptance. | The [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.86.md) say which check rests on which code and list the limits; the records are under `deploy/e2e/release-recovery/evidence/`. Verify signed artifacts and recovery compatibility; only the user starts installed-panel updates. |
| 10 | Release review of `v0.1.0-alpha.87` (see "Release state — October 10, 2026" above, the entry for this release). **Published 2026-10-16 (tag on `a8cddcb5`; CI on the tag 24 jobs, successful; six assets; portal published by the release preparer); installed panels not reported updated when the publication record was written; the number v0.1.0-alpha.87 was chosen by the release preparer under the owner's standing instruction of 2026-10-13 (release preparation `471377d60`, sequence 87 after 86); D-021 and D-033 apply, no new decision.** Part 1 of the second installed server as a full peer: a completed setup can be extended (`POST /api/v1/setup/extend`, "Extend this server's setup", a review of what changes, what is installed and what is kept, "Stop extending" removes nothing); Components mail on a prepared server goes through setup's steps and checks; a saved mail host name can be corrected and a refused change leaves it as it was; a DNS secondary names the primary and the exact record instead of "Configure DNS" (`mail_dns_guidance`); one typed sentence per open check; after set18, an extension no longer opens on the completed run (D1, `superseded`), a started run names its first step (O1) and a pressed continuation stays single-flight (O3). Component tests (web 1499 of 1499; `./cmd/panel` 1558 passed, 6 skipped, 1675 subtests at `bef12820e`; the Agent unchanged) and browser batch 16 (36 states in 8 configurations, seven defects corrected); native records [set18](deploy/e2e/release-recovery/evidence/set18-20261015/README.md) (at `5d54aba1e`) and [set18b](deploy/e2e/release-recovery/evidence/set18b-20261016/README.md) (at `6b363ac46`) in a lab with its own DNS and ACME on Debian 13: setup and the Core Mail extension to ready, D1 recorded in set18 and observed fixed in set18b with O1 and O3, no new defect. Open: part 2's three owner decisions (until then Boston's mail record is made by hand on Frankfurt or at the DNS provider); the secondary-DNS boxes not reached natively; the public ACME/DNS path, Ubuntu and Arch not run; the raw-file observations of the intake (the FQDN journal line, `cron DEATH`, the self-signed-fallback toast, the access banner around setup's restart) not judged. Done on 2026-10-16, all by the release preparer under the owner's instruction: pull request #215 squash-merged; the run on the main commit succeeded (24 jobs) and only then was the tag pushed (the intended order was followed); the release sequence variable set from 86 to 87; CI signed six assets; the assets and the portal package were checked from a download by the preparer; the preparer published the portal and read the public site from outside. Limits: tag files via `git archive` on Windows, no promoter rehearsal against a copy of the live site, no file-by-file comparison with alpha.86's package, the publisher's own test not run. Published about 5.5 hours after alpha.86 and before the owner had reported updating any server to alpha.86; the updater's sequence floor admits an update from alpha.85 or alpha.86 straight to alpha.87 (read from the code, not measured). To be reported by the owner after updating: both servers' update result (from whichever version), what the update page showed during the restart, the full-screen licence page, the Agent's version, Frankfurt's setup final step, `postconf -n >/dev/null`, and whether "Extend this server's setup" appears on Boston's ready screen. No installed server measured; no P0 item is closed or advanced; publication is not acceptance. | The [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.87.md) say which check rests on which code and list the limits; the records are under `deploy/e2e/release-recovery/evidence/`. Verify signed artifacts and recovery compatibility; only the user starts installed-panel updates. |
| 11 | Release review of `v0.1.0-alpha.88` (see "Release state — October 10, 2026" above, the entry for this release). **Published 2026-10-16 (tag on `1cb3628f`; the tag's run successful; six assets; portal published by the release preparer); no installed server ran it, because both went directly to alpha.89; the number v0.1.0-alpha.88 was chosen by the release preparer under the owner's standing instruction of 2026-10-13 (release preparation `7231afdbf`, sequence 88 after 87); D-024, D-032 and D-033 apply, no new decision.** The owner's design of 2026-10-16 after updating Frankfurt from alpha.85 to alpha.87: one bar per update step (download, verify, prepare, install and restart as one step, confirm), the restart as a planned step with one calm sentence, "Updated to {version}" at the end, overdue or failure wording only after the 6-minute window or a verified failure, one notice, a short lock sentence beside the steps. Agent progress read, Panel plan and restart measurement (`panel_settings` `panel_update_last_restart`), page steps. Component tests (web 1523 of 1523; Go panel and transport 1602/1695/6, Agent 1805/2838/29) and browser batch 17 (9 states × 8, one defect fixed). No native record by the owner's instruction; the steps were meant to be first seen on the update from alpha.88, so alpha.89 followed with the same code. No installed server measured; no P0 item is closed or advanced; publication is not acceptance. | The [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.88.md) say which check rests on which code and list the limits. Verify signed artifacts and recovery compatibility; only the user starts installed-panel updates. |
| 12 | Release review of `v0.1.0-alpha.89` (see "Release state — October 10, 2026" above, the entry for this release). **Published 2026-10-16 (tag on `ac36fccf`; the tag's run successful; six assets; portal published by the release preparer); the number was chosen by the release preparer under the owner's standing instruction of 2026-10-13; released right after alpha.88 by the owner's instruction of 2026-10-16.** The same product code as alpha.88 (`git diff --stat 1cb3628ff HEAD -- cmd internal web` is empty). The owner updated both installed servers to it from the panel's own update screen, directly from their previous versions (Frankfurt from alpha.87); both show the version, the commit and a card with five completed steps (two screenshots, about 09:30Z). The live step view during the restart was not seen (the update ran on the previous version's page): first seen on the next update, from alpha.89. A good state ("no new update") drawn with a warning icon is a D-033 item for the next release. No native record, by the owner's instruction. Licence page, Agent version, Frankfurt's setup final step, Boston's extend option and `postconf -n` not reported. No P0 item is closed or advanced; publication is not acceptance. | The [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.89.md) point to the alpha.88 notes for everything else. Verify signed artifacts and recovery compatibility; only the user starts installed-panel updates. |
| 13 | Release review of `v0.1.0-alpha.90` (see "Release state — October 10, 2026" above, the entry for this release). **Published 2026-10-16 (tag on `1743ac69`; the tag's run successful; six assets; portal published by the release preparer); the number was chosen by the release preparer under the owner's standing instruction of 2026-10-13; released by the owner's instruction of 2026-10-16 ("90'ı çıkar").** One D-033 correction: a check that finds no new update reads "You are on the latest version." with a check mark instead of a warning triangle; the card's other good or neutral states are no longer drawn as warnings. The owner updated both installed servers to it from the panel's own update screen: Boston cleanly (card "Updated to", then a green "You are on the latest version."); Frankfurt failed at the last step on the renewal timer's catch-up run and was finished by its own recovery 16 s later (cause and correction in alpha.92), with the browser keeping alpha.89's interface until a hard reload and no "Updated to" card afterwards (screenshots). The live step view was not reported as seen. No native record, by the owner's instruction. No installed server measured by the release preparer; no P0 item is closed or advanced; publication is not acceptance. | The [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.90.md). Verify signed artifacts and recovery compatibility; only the user starts installed-panel updates. |
| 14 | Release review of `v0.1.0-alpha.91` (see "Release state — October 10, 2026" above, the entry for this release). **Tagged 2026-10-16 (tag on `356109b5`; the tag's run successful; six assets on GitHub), deliberately not put on the download portal, so no installed server ran it; the number was chosen by the release preparer under the owner's standing instruction of 2026-10-13.** The second server as a full peer, part 2 (gaps 4, 5 and 6): the infrastructure zone as a Domains entry with its record editor, the peer's mail host name in the primary's plan, and the host record requested from the primary over the authorized remote DNS connection, with the exact record to enter by hand when there is no connection or a refusal. Needs the channel between the two installed panels for the automatic record. It ships to servers in alpha.92, because the Frankfurt update of alpha.89 to alpha.90 showed an updater defect that is also in this release. No native record, by the owner's instruction of 2026-10-16. No installed server measured; no P0 item is closed or advanced; publication is not acceptance. | The [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.91.md). Verify signed artifacts and recovery compatibility; only the user starts installed-panel updates. |
| 15 | Release review of `v0.1.0-alpha.92` (see "Release state — October 10, 2026" above, the entry for this release). **Published 2026-10-16 (tag on `961f2cb2`; the tag's run successful; six assets; portal published by the release preparer with the previous version alpha.90, because the live portal never served alpha.91); the number follows the decision of 2026-10-16 that alpha.91 is not put on the portal.** The updater's Certbot renewal correction (the Frankfurt update of 2026-10-16), the typed `update_finishing_scheduler` code, the calm "Finishing the update" view and the recovered success as "Updated to", the copy-clean build line; it also delivers alpha.91's second-server work. One native lab record, set19. The owner updated both installed servers from alpha.90 to it from the panel's own update screen; both show the version, the commit and a card with five completed steps, Frankfurt too without a failure or a recovery (two screenshots, about 19:10Z). The live step view during the update, Frankfurt's Domains infrastructure-zone row, Boston's mail extension, the licence page, the Agent's version and `postconf -n` were not reported. No installed server measured by the release preparer; no P0 item is closed or advanced; publication is not acceptance. | The [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.92.md). Verify signed artifacts and recovery compatibility; only the user starts installed-panel updates. |
| 16 | Release review of `v0.1.0-alpha.93` (see "Release state — October 10, 2026" above, the entry for this release). **Published 2026-10-16 (tag on `0897ee92`; six assets; portal published by the release preparer); the number was chosen by the release preparer under the owner's standing instruction of 2026-10-13.** Six small corrections from the installed servers on alpha.92: Core Mail verified through a larger verified profile, a calm "Repair webmail" button, plain words for verified mail, "Not installed" for a mail stack with no mail component, profile names in Recent activity, pluralised counts. No native record, by the owner's instruction of 2026-10-16. The first run of the release chain tagged the wrong commit and was rejected by CI before any release existed; the second produced this release (details in the release notes). Boston and Frankfurt were on alpha.92 and not yet updated when this was written; nothing from an installed server is recorded. No installed server measured by the release preparer; no P0 item is closed or advanced; publication is not acceptance. | The [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.93.md). Verify signed artifacts and recovery compatibility; only the user starts installed-panel updates. |
| 17 | Release review of `v0.1.0-alpha.94` (see "Release state — October 10, 2026" above, the entry for this release). **Published 2026-10-17 (tag on `d506a05e`; six assets; portal published by the release preparer); the number was chosen by the release preparer under the owner's standing instruction of 2026-10-13.** Ready bundles at the head of each Components category and one Ready bundles card on the Dashboard (D-034), with the Components colour corrections. No native record, by the owner's instruction of 2026-10-16. The release chain ran cleanly. Boston and Frankfurt were on alpha.92 and not yet updated when this was written; nothing from an installed server is recorded. Three small items found in review are left open (release notes, "Not done"). No installed server measured by the release preparer; the bundle sequence has not run against a real Agent; no P0 item is closed or advanced; publication is not acceptance. | The [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.94.md). Verify signed artifacts and recovery compatibility; only the user starts installed-panel updates. |
| 18 | Release review of `v0.1.0-alpha.95` (see "Release state — October 10, 2026" above, the entry for this release). **Published 2026-10-17 (tag on `5f3cb1a2`; six assets; portal published by the release preparer); the number was chosen by the release preparer under the owner's standing instruction of 2026-10-13.** The same ready bundle list on every server with the state on each chip (the owner's decision of 2026-10-17, D-034 amendment), one counting rule for the Dashboard card and the chips, the three open review items of alpha.94 closed, one outlined icon button and a stop-sign Stop icon for row actions, no version column of dashes, Roundcube leftovers cleanup (offered on the row only with a Panel record of an unfinished install or removal), one Domains count for tile, sidebar badge and page, plain sidebar counts, and ten corrections from an independent review (web 1599 and Go 7124 tests passed; browser batch 20 not re-run after the review fixes). No schema, Agent or updater change, so no native record. Open: installed package versions for every component are not read, and five small items are left for a later release (release notes, "Not done"). The release chain ran cleanly. The owner updated Boston and Frankfurt to alpha.94 and sent the screenshots this release corrects; nothing from alpha.95 on an installed server is recorded. No installed server measured by the release preparer; no P0 item is closed or advanced; publication is not acceptance. | The [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.95.md). Verify signed artifacts and recovery compatibility; only the user starts installed-panel updates. |
| 19 | Release review of `v0.1.0-alpha.96` (see "Release state — October 10, 2026" above, the entry for this release). **Published 2026-10-17 (tag on `08faa91e`; six assets; portal published by the release preparer); the number was chosen by the release preparer under the owner's standing instruction of 2026-10-13.** The Panel checks for a newer signed release by itself (about 2 minutes after it starts, then every 12 hours; read-only, bounded, with back-off, switchable in Settings; D-035) and tells administrators calmly: a small sidebar link, one quiet Dashboard row with "Remind me later", a dot in the Settings navigation; never an alarm colour, and nothing outside the update card for a failed check. The update card is rebuilt to help with the update: one status line, at most one notice, a plain "Before you update" list, one filled button. Nothing updates by itself. Texts for two unknown preflight steps, the server's first diagnostic line under a generic reason, and four alpha.95 open items closed. Sequence 96, schema 44, no migration; no Agent or updater change, so no native record. Open: nothing is measured on an installed server and the scheduled check has not run against a real Agent or the real release server; the cause of Frankfurt's alpha.95 preflight stop is unknown (the Details text is pending from the owner); installed package versions for every component are not read. Corrected after an independent review the same day: discovery never writes while an update is admitted or running, and a skip is memory only. Final tree: Go 7147 passed, 0 failed, 43 skipped; web 1623 passed, 0 failed; build within its budget. The release chain had two incidents that affected no release (a harness that mirrors the update card's text was not updated; a stray git setting from a helper's run stopped git on the preparer's machine for a while); both were fixed and the chain run again. The owner started the updates of Boston and Frankfurt to alpha.95; Frankfurt's stopped in the read-only check and stayed on alpha.94 (cause unknown, Details pending), and Boston's result had not been reported. Nothing from alpha.96 on an installed server is recorded, and alpha.96 cannot announce itself to a panel still on alpha.95. Also open: the Turkish screen catalogues are nearly full; a manual check result held in memory while busy is lost on a restart; browser batch 21 was not re-run after the last review corrections. No installed server measured by the release preparer; no P0 item is closed or advanced; P0.1–P0.5 stay partial; publication is not acceptance. | The [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.96.md). Verify signed artifacts and recovery compatibility before any publication; only the user starts installed-panel updates. |
| 20 | Release review of `v0.1.0-alpha.97` (see "Release state — October 10, 2026" above, the entry for this release). **Published 2026-10-21 (tag on `0c1a8917`; six assets; portal published by the release preparer); the number was chosen by the release preparer under the owner's standing instruction of 2026-10-13.** Installed package versions for every component from a read-only Agent query of the package database (D-036): short form on the Components rows, full version and source in every component page's header, "several versions" when packages differ, nothing when unknown, the previous reading kept and marked while the package manager is busy. The screen catalogue split into nine parts with their own budgets (at least 25% headroom). Frankfurt's alpha.95 stop confirmed as a busy package manager (Debian's automatic package updates); the stop dialog and the update card now say so, a preflight stop keeps a bounded sanitized diagnostic, the `compatibility` step has words, and a step's reason waits for its words instead of the generic one. Browser mocks report versions only as the new fields would; batch 22 added. An Agent change (read-only capability and its RPC policy); the updater's mutation path unchanged, so no native record. Sequence 97, schema 44, no migration. Three independent review rounds came first, and the release chain ran cleanly. The owner's screenshot of 2026-10-21 shows Boston on alpha.96; the stored line from Frankfurt's alpha.95 stop confirmed the busy package manager; the owner also renamed the GitHub account (the repository is now `alicelik77/celikpanel`). Open: the versions are measured on no installed server (the open item closes only when the owner sees them on Boston and Frankfurt); the critical boot path has 1.8 KiB of budget left; the public portal still links `celikbros/...` GitHub addresses (they redirect); the Settings menu-layout proposal awaits the owner's decision; Frankfurt's update after its alpha.95 stop was not reported. No installed server measured by the release preparer; no P0 item is closed or advanced; P0.1–P0.5 stay partial; publication is not acceptance. | The [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.97.md). Verify signed artifacts and recovery compatibility; only the user starts installed-panel updates. |
| 21 | Release review of `v0.1.0-alpha.98` (see "Release state — October 10, 2026" above, the entry for this release). **Published 2026-10-22 (tag on `c249a9ba`; six assets; portal published by the release preparer); the number was chosen by the release preparer under the owner's standing instruction of 2026-10-13.** Navigation only (D-037): Server gains DNS and peer servers, Security (firewall, Fail2ban's state, the exposed-services audit) and Maintenance (system databases); Settings keeps Panel address and HTTPS, License, CelikPanel updates and Server setup; the person's own two-factor authentication and password are under My account in the personal menu. Old `/settings?section=` links redirect; resellers and customers no longer see an empty Settings; in-product links, guidance texts and the server's guidance action URLs name the new places; the public portal's GitHub links now point to `alicelik77`. No API, Agent, updater, schema, role or polling change, so no native record. Web 1697 passed; Go 7156 passed, 0 failed; critical boot path 329.16 of 361 KiB after the screen-only refusals moved to an "errors" catalogue part (360.75 before). The owner's screenshot of 2026-10-22 shows Boston on alpha.97 with real versions on Components, the first measurement of D-036 on an installed server; Frankfurt was not reported. One independent review (12 findings and one more, all fixed) and a re-check came first, and the release chain ran cleanly. This is the first release made fully under the owner's own GitHub identity (the release commit, the tag and the pushes are by Mehmet Ömer Efe Çelik). Open at publication: the new layout is seen on no installed server; no screen changes the administrator's own email; open sessions are not built; Frankfurt's update after its alpha.95 stop was not reported. **The owner's report, 2026-10-22:** both installed servers are on alpha.98 (the Dashboards of Boston and Frankfurt show the new menu); Frankfurt's update from alpha.94 went through after its alpha.95 stop on a busy package manager. That answers the first and the last open item; the email item is built in source for the alpha.99 candidate. No installed server measured by the release preparer; no P0 item is closed or advanced; P0.1–P0.5 stay partial; publication is not acceptance. | The [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.98.md). Verify signed artifacts and recovery compatibility before any publication; only the user starts installed-panel updates. |
| 22 | Release review of `v0.1.0-alpha.99` (see "Release state — October 10, 2026" above, the entry for this release). **Published 2026-10-22 (tag on `7ce52a17`; six assets; portal published by the release preparer); the number was chosen by the release preparer under the owner's standing instruction of 2026-10-13.** A signed-in person changes their own email address (D-037 amendment): a "My email" card on My account (`/account#email`) and, for an additional user, "Change email" in the personal menu; `PUT /api/v1/auth/email` for every role that can change its own password, with the current password (one re-authentication limit shared with the password change), the D-029 request-identity guard (its first `PUT`; the stored digest holds the new address alone), both contact gates (panel certificate and setup plan) on the same validator after the security review of 2026-10-22, the panel certificate's own address validator, one account per address, a compare-and-set write, sessions kept and an audit entry without the address. The panel certificate's missing-contact refusal and the setup plan's contact blocker send the person to My account; no certificate is requested by an email change; the licence gate is unchanged. No Agent, updater, schema, polling, component or catalogue-part split change, so no native record and no release-recovery harness run. Go `go test ./cmd/panel/ ./internal/...` (-timeout 45m, CGO off) in the `CelikPanel-S2-Debian` guest on the candidate tree: 64 packages ok, 2895 top-level tests passed, 42 skipped, 0 failed (4279 subtests passed); gofmt and go vet clean; web `npm test` 1709 of 1709 passed (the new `tests/own-email-mounted.test.mjs`: 11 tests in English and Turkish; one new mounted test of the certificate refusal's banner on Settings; the additional user's menu item), `npm run build` passed within every budget (critical boot path 329.93 of 361 KiB); browser batch 24 13 states in each of 8 configurations (104 screenshots), looked at twice: the first look found the refusal banner's button 28 px tall on a phone, now at least 44 px; the second look found nothing else; the language switcher inside the personal menu (28 px on a phone) is older than this release and unchanged; screenshots and the browser driver deleted afterwards. The owner's report of 2026-10-22: both installed servers are on alpha.98, and Frankfurt's update from alpha.94 went through. Two independent security review rounds came before the release (all findings fixed), and the release chain ran cleanly. Open: the email change is measured on no installed server; the new address is not confirmed by a message; open sessions are not built; the recorded limits stay (a case-only duplicate race, Let's Encrypt refusing non-public domains, `--create-admin` not validating); the setup plan's contact blocker still applies to every plan. No installed server measured by the release preparer; no P0 item is closed or advanced; P0.1–P0.5 stay partial; publication is not acceptance. | The [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.99.md). Verify signed artifacts and recovery compatibility before any publication; only the user starts installed-panel updates. |
| 23 | Release review of `v0.1.0-alpha.100` (see "Release state — October 10, 2026" above, the entry for this release). **Published 2026-10-22 (tag on `3eeff245`; six assets; portal published by the release preparer); the number was chosen by the release preparer under the owner's standing instruction of 2026-10-13.** The removal dialog names what a removal affects on this server and what it removes and keeps, from a read-only Panel answer and the uninstall path's own conditions; the first Components visit opens the installed view; Server setup has its own page under Server, directly under Components, and Settings keeps three sections (D-037 amendment; the broad Components redesign was proposed and withdrawn). The first three-digit prerelease number: no text ordering of versions found; tests prove alpha.100 > alpha.99 wherever versions are compared. No updater mutation-path or schema change, so no native record; sequence 100, schema 44. Go `go test ./cmd/panel/ ./internal/...` (-timeout 45m, CGO off) in the `CelikPanel-S2-Debian` guest: 64 packages ok, 2913 top-level tests passed, 42 skipped, 0 failed (4282 subtests passed); `go test ./cmd/agent/...` in a clean mount namespace: 1821 top-level tests passed, 29 skipped, 0 failed (2838 subtests passed); gofmt clean and `go vet ./cmd/... ./internal/...` clean; web 1740 of 1740 passed; build within its budgets (boot path 331.08 KiB of 361 KiB); browser batch 25 looked at twice. Three independent review rounds came first (all findings fixed; the uninstall behaviour checked unchanged), and the release chain ran again after one incident that affected no release (a literal test command line in the decisions record stopped the Go toolchain contract; the sentence was reworded). Open: nothing from alpha.99 or alpha.100 measured on an installed server; what a distribution package's removal script deletes is not claimed; the setup plan's contact blocker still applies to every plan. No installed server measured by the release preparer; no P0 item is closed or advanced; P0.1–P0.5 stay partial; publication is not acceptance. | The [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.100.md). Verify signed artifacts and recovery compatibility before any publication; only the user starts installed-panel updates. |
| 24 | Release review of `v0.1.0-alpha.101` (see "Release state — October 10, 2026" above, the entry for this release). **Published 2026-10-22 (release commit `f860053b`; pre-release at 23:13:34Z; portal published by the release preparer at about 23:22Z).** A ready bundle is a service with its companion tools (D-034 amendment, owner decision of 2026-10-22 on Frankfurt's alpha.100 screens): "PostgreSQL + phpPgAdmin" and "MariaDB + phpMyAdmin" replace the one-component database bundles and their add-ons (ids kept, name codes changed); the web server and PHP-FPM a tool runs on reuse a role another component fills; a part the system does not offer blocks the whole bundle (phpPgAdmin on Arch); the bundles stay compiled into the Panel; a Go registry contract test enforces the rule. The installed bundle's dialogue says each part's state and version; Verify is withdrawn (Rescan reads again; mail keeps Repair). The version short form reads a Debian "really" version correctly (phpMyAdmin "5.2.2-really…" on Frankfurt; D-036 note), and a single runtime version no longer clips silently. No Agent, updater, release-recovery or schema change, so no native record; sequence 101, schema 44. Go 7,199 passed, 44 skipped, 0 failed; web 1,745/1,745; build within budgets; browser inspection of the strips and dialogues at 1440 and 390 px, one defect fixed and looked at again. The release sequence policy, download portal and signed release manifest contracts passed. Before publication the preparer checked the assets (checksums, manifest, signature, archive members, `get.sh` pin 101, policy 101 after 100, content guards, interface bundle `app-EnAd5I-6.js`); the portal package was built twice byte-identical and published with public verification 26 of 26. Both installed servers had been observed by the owner on alpha.100; alpha.101 is on neither. Open: nothing from alpha.101 measured on an installed server (the owner's observation after he updates); the setup plan's contact-email requirement applies to every server plan (decision pending); a data catalogue for bundles is left to the owner. No installed server measured by the release preparer; no P0 item is closed or advanced; P0.1–P0.5 stay partial; publication is not acceptance. | The [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.101.md). Verify signed artifacts and recovery compatibility before any publication; only the user starts installed-panel updates. |
| 25 | Release review of `v0.1.0-alpha.102` (see "Release state — October 10, 2026" above, the entry for this release). **Published 2026-10-23 (release commit `085cc400`; pre-release at 09:50:14Z; portal published by the release preparer at about 10:02Z).** The owner decided that the setup plan's contact email stays mandatory for every plan (D-021 amendment, 2026-10-23: the first setup always requests the panel's HTTPS certificate) and approved checking the address at install time: the installer's prompt, the credentials file and its validate-only check (before anything is installed) use the certificate contact validator; a refused prompt answer is asked again with a bilingual line, a refused file stops the installation with what to correct; the address is stored in canonical form; an existing administrator is unchanged on refusal; existing installations are not re-validated. No other path creates an administrator, so the team-member check is unchanged. No Agent, updater, web or schema change, so no native record; sequence 102, schema 44. Go 7,219 passed, 44 skipped, 0 failed; the shell contracts and the offline release-recovery harness (1,109 tests, 1 skipped) passed. Before publication the preparer checked the assets (checksums, manifest, signature, archive members, `get.sh` pin 102, `install.sh` as the tag's, policy 102 after 101, content guards, the Panel binary carrying the new installer email message); the portal package was built twice byte-identical and published with public verification 26 of 26. The owner last observed Boston and Frankfurt on alpha.100; alpha.101 and alpha.102 are on neither. The contact-email open item is closed by the owner's decision (mandatory, checked at install). Open: nothing measured on an installed server or a real first installation (the owner's observation after he updates); the owner's Beta 1 clean reinstall of both servers is the upcoming acceptance step, not a shipped claim; a data catalogue for bundles is left to the owner. No installed server measured by the release preparer; no P0 item is closed or advanced; P0.1–P0.5 stay partial; publication is not acceptance. | The [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.102.md). Verify signed artifacts and recovery compatibility before any publication; only the user starts installed-panel updates. |
| 26 | Release review of `v0.1.0-alpha.103` (see "Release state — October 10, 2026" above, the entry for this release). **Published 2026-10-23 (release commit `f780d5f0`; pre-release at 14:08:46Z; portal published by the release preparer at about 14:17Z).** Opening the update screen checks again when the known result is older than ten minutes and automatic checks are on (D-035 amendment, 2026-10-23: Frankfurt's screen offered alpha.101 while alpha.102 was published): a new administrator-only read under the schedule's skip and write rules, one release check at a time, waiting shown with the known offer kept and Start held; off means no contact. A stopped update's open notice no longer empties the card (Boston): the offer, the earlier attempt with its cause and the package-manager state are shown and Start waits for the notice; the update lock is unchanged. No Agent, updater or schema change, so no native record; sequence 103, schema 44. Go 7,229 passed, 44 skipped, 0 failed; web 1,757 passed; browser batch 26; the offline release-recovery harness (1,109 tests, 1 skipped) and the shell contracts passed. Before the pull request one independent review found one must-fix (an open stop notice disabled the opening check across reloads) and smaller items, all fixed. Before publication the preparer checked the assets (checksums, manifest, signature, archive members, `get.sh` pin 103, `install.sh` as the tag's, policy 103 after 102, content guards, the Panel binary carrying the new opening-check route); the portal package was built twice byte-identical and published with public verification 26 of 26. Frankfurt was updated by the owner from alpha.100 to alpha.102 successfully; Boston's update to alpha.102 stopped unchanged on a busy package manager and Boston still runs alpha.100 as far as is known; no installed server is known to run alpha.103. Open: the recorded known gaps; nothing measured on an installed server or against the real release server (the owner's observation after he updates, including Boston's retry); the owner's Beta 1 clean reinstall of both servers is the upcoming acceptance step, not a shipped claim; a data catalogue for bundles is left to the owner. No installed server measured by the release preparer; no P0 item is closed or advanced; P0.1–P0.5 stay partial; publication is not acceptance. | The [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.103.md). Verify signed artifacts and recovery compatibility before any publication; only the user starts installed-panel updates. |
| 27 | Release review of `v0.1.0-alpha.104` (see "Release state — October 10, 2026" above, the entry for this release). **Published 2026-10-23 (release commit `98c4750b4`; pre-release at 22:03:19Z; portal at about 22:10Z).** After the Frankfurt incident of 2026-10-23 (removing PHP-FPM 8.4 purged phpMyAdmin and stopped webmail and phpPgAdmin; D-037 amendment): every package removal is planned with the package manager's own simulation and refused, before any unit stops, when it would remove anything it did not name; the real removal runs the exact simulated list under one lock. Webmail, phpMyAdmin and phpPgAdmin stay on the PHP version their nginx line names and are moved only from the tool's Manage window, with extensions ensured and a proof through their own socket or a byte-for-byte rollback; the removal dialogs name collateral, tools and sites and offer "move, then remove"; the versions list says who uses each version; a tool whose PHP is missing reads "Not ready"; phpMyAdmin's Debian 13 version reads 5.2.2. Agent removal path changed: real-system record on a disposable Debian 13 VM. Sequence 104, schema 44. Agent 4,702 passed; Go 7,238 passed, 44 skipped, 0 failed; web 1,772 passed; browser batch 27; the shell contracts and the offline release-recovery harness (1,109 tests, 1 skipped) passed. Open: nothing measured on an installed server; pacman by component tests; Roundcube's move not run in the VM. No installed server measured by the release preparer; no P0 item is closed or advanced; P0.1–P0.5 stay partial; a candidate is not acceptance. | The [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.104.md). Verify signed artifacts and recovery compatibility before any publication; only the user starts installed-panel updates. |
| 28 | Release review of `v0.1.0-alpha.105` (see "Release state — October 10, 2026" above, the entry for this release). **Published 2026-10-24 (release commit `0a51195cd`; pre-release at 09:38:34Z; portal at about 09:45Z).** Bundles show each part's version and let the owner change it, recommended marked, never forced (D-034 amendment: recommend, warn, never impose); a PHP that cannot work is refused before anything changes, an untested one warned; PHP tools are proved on first install with a verified fallback, else "Not ready"; an install's own simulation names another PHP, Apache, another component or a database server and holds Install until confirmed, checked again under the package lock before installing. Agent install path changed: real-system record on a disposable Debian 13 VM. Sequence 105, schema 44. Agent 4723 passed, 29 skipped (in a clean mount namespace); Go 7243 passed, 44 skipped; web 1796 passed, and the production build within its budgets. Open: nothing measured on an installed server; pacman by component tests; four install paths outside the confirmation. No installed server measured by the release preparer; no P0 item is closed or advanced; P0.1–P0.5 stay partial; a candidate is not acceptance. | The [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.105.md). Verify signed artifacts and recovery compatibility before any publication; only the user starts installed-panel updates. |
| 29 | Release review of `v0.1.0-alpha.106` (see "Release state — October 10, 2026" above, the entry for this release). **Published 2026-10-24 (release commit `a8f90616f`; pre-release at 12:36:00Z; portal at about 12:40Z).** A removal says which version: a runtime with several versions asks first, with who uses each and "All versions" apart; every title names what goes. Every removal dialog leads with the answer, the causes once each, what to do with links, the technical part under Details; a refused removal offers Close and "Can't remove" (D-037 amendment). Web only; sequence 106, schema 44. Web 1805 passed, and the production build within its budgets; no Go package changed. Open: nothing measured on an installed server. No installed server measured by the release preparer; no P0 item is closed or advanced; P0.1–P0.5 stay partial; a candidate is not acceptance. | The [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.106.md). Verify signed artifacts and recovery compatibility before any publication; only the user starts installed-panel updates. |
| 30 | Release review of `v0.1.0-alpha.107` (see "Release state — October 10, 2026" above, the entry for this release). **Published 2026-10-24 (release commit `2e68e6039`; pre-release at 21:06:26Z; portal at about 21:13Z).** D-038's twelve gaps closed in one release: vendor repositories confined only by the owner from the repository card, shown first (a replacement of a distribution package refused by name, exact default installs), the operating system's security updates shown with a confirmed drop-in for the vendor origins, database engines removed without purge, Roundcube updates and Node.js patch notices with proof and rollback, restarts and reboot, a dated support table, new Node.js applications under the site's user, audit details, the repository card and the supported operating-system list. Agent paths changed: real-system record on a disposable Debian 13 VM. Sequence 107, schema 45. Agent 4771 passed, 29 skipped; Go 7925 passed, 45 skipped, 0 failed; web 1844 passed, and the production build within its budgets; browser batch 30. Open: nothing measured on an installed server; pacman and DNF by component tests. No installed server measured by the release preparer; no P0 item is closed or advanced; P0.1–P0.5 stay partial; a candidate is not acceptance. | The [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.107.md). Verify signed artifacts and recovery compatibility before any publication; only the user starts installed-panel updates. |
| 31 | Release review of `v0.1.0-alpha.108` (see "Release state — October 10, 2026" above, the entry for this release). **Published 2026-10-25 (release commit `f99ae9f3e`; pre-release at 18:26:34Z; portal at about 18:35Z).** Two lanes (the operating system's packages by default; Sury and PGDG only as one confirmed operation with confinement and automatic updates, missing steps completed on enabled servers); PostgreSQL majors side by side (own ports, port changes and database moves with proof, removal refused while a cluster holds databases); the owner's alpha.107 findings (every install previewed, phpPgAdmin's proof, the lost bind answer, Sury's key expiry, layout, sidebar, webmail Update, `sudo`); versions offered to customers, tested marks and removal traces. Agent paths changed: real-system record on a disposable Debian 13 VM. Sequence 108, schema 46. Agent 4822 passed, 29 skipped; Go 7945 passed, 45 skipped, 0 failed; web 1906 passed, and the production build within its budgets; browser batch 31. Open: nothing measured on an installed server; no Ubuntu 24.04 VM run. No installed server measured by the release preparer; no P0 item is closed or advanced; P0.1–P0.5 stay partial; a candidate is not acceptance. | The [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.108.md). Verify signed artifacts and recovery compatibility before any publication; only the user starts installed-panel updates. |
| 32 | Release review of `v0.1.0-alpha.109` (see "Release state — October 10, 2026" above, the entry for this release). **Published 2026-10-25 (release commit `c7a05c7dc`; pre-release at 23:46:32Z; portal at about 23:52Z).** Frankfurt's webmail update from an older configuration (the PHP check location put in place first), the update as a durable operation with its outcome on the row, grouped install confirmations; webmail's interface held back on the panel's origin until its own address. Agent webmail update and proof paths changed: real-system record on a disposable Debian 13 VM. Sequence 109, schema 46. Agent 4828 passed, 29 skipped; Panel 3448 passed, 6 skipped; web 1921 passed; browser batch 32. Open: nothing measured on an installed server; no Ubuntu VM run. No installed server measured by the release preparer; no P0 item is closed or advanced; P0.1–P0.5 stay partial; a candidate is not acceptance. | The [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.109.md). Verify signed artifacts and recovery compatibility before any publication; only the user starts installed-panel updates. |
| 33 | Release review of `v0.1.0-alpha.110` (see "Release state — October 10, 2026" above, the entry for this release). **Published 2026-10-26 (release commit `3abeb40d1`; pre-release at 04:52:06Z; portal at about 04:58Z).** Webmail on its own address served by the server's own nginx (read-only DNS and firewall check, one confirmed operation with certbot's certificate and a native file, proof over HTTPS, put back on failure); the panel's `/webmail/` only redirects. Agent webmail and certificate paths changed: real-system record on a disposable Debian 13 VM. Sequence 110, schema 46. Agent 4840 passed, 29 skipped (also as `nobody`); Panel 3450 passed, 6 skipped; internal packages pass; web 1947 passed; browser batch 33. Open: nothing measured on an installed server; no Ubuntu VM run; no real CA. No installed server measured by the release preparer; no P0 item is closed or advanced; P0.1–P0.5 stay partial; a candidate is not acceptance. | The [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.110.md). Verify signed artifacts and recovery compatibility before any publication; only the user starts installed-panel updates. |
| 34 | Release review of `v0.1.0-alpha.111` (see "Release state — October 10, 2026" above, the entry for this release). **Published 2026-10-29 (release commit `34786df48`; pre-release at 11:33:42Z; portal at about 11:44Z).** The Beta 1 setup in one release (planned as alpha.111–.115): setup wizard v2, join by code, the owner's own DNS pair, an external provider or one server standalone, the live registrar check, the DNS page, the setup link, mail after DNS with one receiver, and the waits and recovery texts. No upgrade path from earlier alpha setups: test servers are reinstalled. Sequence 111, schema 46. Agent 4870 passed, 29 skipped, one known environment failure; Panel 3601 passed, 6 skipped; internal packages pass; web 1980 passed; four lab VM runs from fresh installs, the fourth on the candidate's product code end to end. Open: the known limits in the release notes; licence behaviour, IPv6 and reverse DNS not measured natively; nothing measured on an installed server. No P0 item is closed or advanced; P0.1–P0.5 stay partial; a candidate is not acceptance. | The [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.111.md). Verify signed artifacts and recovery compatibility before any publication; only the user starts installed-panel updates. |
| 35 | Release review of `v0.1.0-alpha.112`. **Published 2026-10-29 (release commit `95c23ef41`; pre-release at 17:22:09Z; portal at about 17:28Z, public check 26/26).** Fixes only the first installation: the public `get.sh` command stopped with `runtime_unsafe_metadata` because extraction under `umask 077` left the recovery kits at 0700/0600; the first-install branch now restores the archive's modes inside the root-only staging tree, as the update branch already did. The entry-boundary contract (real `get.sh`, signed test portal) checks the modes. Sequence 112, schema 46. Evidence: the real alpha.111 archive refused then accepted by the installer's verifier. Open: no full lab install through the public command; the owner's first install is the measurement. No P0 item is closed or advanced. | The [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.112.md). Only the user starts installed-panel updates. |
| 36 | Release review of `v0.1.0-alpha.113`. **Published 2026-10-31 (release commit `d3f3a323d`; pre-release at 04:36:22Z; portal at about 04:40Z, public check 26/26).** The release the owner's servers are reinstalled with before CelikPanel opens to others, and Arch Linux as a server option. It fixes what the first real installs and six final lab acceptance runs found (D1–D12): the full server name everywhere; SSL and http→https at domain creation; static→PHP; no software versions shown to visitors; Debian 13 Dovecot 2.4 mail reading; DKIM signing and Rspamd on every submission service and PHP `mail()`; automatic DKIM for every domain with mail; certbot-timer renewal (D-040); the licence offline period (D-039); Arch with official packages and PowerDNS; pair zone deletion without terminal work; pending publication self-recovery; standalone PowerDNS zone deletion; deletion after a catalog re-stamp; setup waiting on a busy host and resuming after a join; the Panel waiting for systemd at boot. Sequence 113, schema 46. Evidence: distro config matrix on five releases; run 6 on `e8e7ab4e6` fully clean on Debian 13 + Ubuntu 24.04 (joined by code) and Arch standalone, installed with the owner's `get.sh` ([summary](deploy/e2e/dns-pair-acceptance/evidence/final-alpha113-run6-20261031/SUMMARY.md)). Open: the known limits in the release notes; nothing measured on an installed server. No P0 item is closed or advanced; a candidate is not acceptance. | The [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.113.md). Only the user starts installed-panel updates. |
| 37 | Release review of `v0.1.0-alpha.114`. **Published 2026-11-02 (release commit `e71a71bd3`; pre-release at 00:07:54Z; portal at about 00:12Z, public check 27/27).** Fixes for what the first real servers showed, users and resellers (plans, quotas, pools, accountable "Log in as", forgot password and invitations by email), small Plesk-parity gaps (protected folders, redirects, out-of-office reply, two-step recovery codes, DNS overview), operating-system updates in the owner's hands (Debian/Ubuntu automatic or manual, pending updates on the Dashboard, a supported-systems page), the main domain as a website by default, mail on a server joined by code, and panel port 1923 for fresh installs ([D-041](docs/DECISIONS.md); existing installs keep 2083, a paired server refuses a change until alpha.115). Includes the fixes of lab runs 1 and 2 (E1–E8, E-new-1..5 and the screen findings). Sequence 114, schema 51 (migrations 047–051). Evidence: Go 69 packages ok (7897 tests), Agent 5081 passed, deploy contracts, web 2215 passed with the bundle budget; lab runs 1 and 2 (both not releasable, every finding fixed); run 3 targeted check pending. Open: the known limits in the release notes (port change on paired servers, wildcard certificate, SMTP relay, DKIM alignment of invitation mail on a joined server); nothing measured on an installed server. No P0 item is closed or advanced; a candidate is not acceptance. | The [release notes](docs/RELEASE-NOTES-v0.1.0-alpha.114.md). Only the user starts installed-panel updates. |
| 38 | Release review of `v0.1.0-alpha.115`. **Published 2026-11-02 (release commit `ac05968aa`; pre-release at 10:22:27Z; portal at about 10:27Z, public check 27/27).** Small fix release: server setup drops the old domain's record answers when the main domain changes and says the server's reason for a refused draft; the panel tab shows the CelikPanel mark. Automatic checks only, by the owner's choice. [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.115.md). | Published |
| 39 | Release review of `v0.1.0-alpha.116`. **Published 2026-11-02 (release commit `3ab50130a`; pre-release at 18:53:20Z; portal at about 18:59Z, public check 27/27).** Security: proxy upstreams cannot point inside the server. Fixes: installer refuses unsupported systems first; setup gets the mail certificate before mail; no misleading certificate warning in setup; VPN page for resellers/customers; quota gaps closed. [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.116.md). | Published |
| 40 | Release review of `v0.1.0-alpha.117`. **Published 2026-11-03 (release commit `b22348ff8`; pre-release at 02:08:57Z; portal at about 02:13Z, public check 27/27).** Plans, rights and the playing field (D-042): Unlimited / Plan / Custom, rights enforced by the server, reseller pool on real usage; suspension and end dates; transfer with credential rotation; FTP-TLS/SFTP and jailed SSH; security emergency (D-043); mail on the trusted certificate from the first start; certificate button guidance. Schema 51 to 56. [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.117.md). | Published |
| 41 | Release review of `v0.1.0-alpha.118`. **Published 2026-11-04 (release commit `70c61f9d7`; pre-release at 00:29:10Z; portal at about 00:32Z, public check 27/27). A security fix found during alpha.119 work (root followed a site's links: service-app environment file, restore, archive, WordPress, quota warning) was merged before the tag and rechecked in lab rounds 5 and 6.** Plan limits that work (D-044): monthly web traffic with a website-only block, measured disk (files, mail, databases) with upload stop and suspension after 7 days, mailbox quota with a 90% warning; application catalogue (PrestaShop, Nextcloud, Drupal, Joomla, MediaWiki, phpBB) with pinned, verified releases and an administrator offer step; WordPress tools (updates with backup first, staging copy); ClamAV malware scanning with quarantine; encrypted remote backups to S3-compatible storage or SFTP; n8n and Open WebUI as closed site services. Schema 56 to 61. [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.118.md). | Published |
| 42 | Release review of `v0.1.0-alpha.119`. **Published 2026-11-04 (release commit `7e4ebeb49`; pre-release at 06:17:49Z; portal at about 06:22Z, public check 27/27). Lab round 5 checked the update straight from alpha.117 to 119 on Debian 13 and Ubuntu 24.04.** User guide in the panel for every role (contextual "?", /help with search, a skippable first-login tour, the same guide on the download portal); uploaded programs (Go, Rust or any program for the server's processor) and Python web apps (WSGI/ASGI, the distribution's Python, wheels-only builds from PyPI, pinned gunicorn/uvicorn) as sandboxed site services with proof before publish; the site sandbox (systemd directives per version, SMTP egress block, root-owned bind of the app folder, generation 3) also for the alpha.118 AI apps, moved once by the administrator; Go and Rust as administrator-only developer tools. Schema 61 to 63. [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.119.md). | Published |
| 43 | Release review of `v0.1.0-alpha.120`. **Published 2026-11-04 (release commit `bb3aa249d`; pre-release at 09:54:22Z; portal at about 10:00Z, public check 27/27).** Components after the owner's alpha.119 update: core server programs that are not installed keep their own row with Install; security emergency steps moved to each component's page and the Security page (badge only while open); Python shows its version; the page lives at `/components` with old `/services` links redirected. No schema change. [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.120.md). | Published |
| 44 | Release review of `v0.1.0-alpha.121`. **Published 2026-11-04 (release commit `ba0a53d11`; pre-release at 13:40:33Z after one re-run of a runner-only check; portal at about 13:45Z, public check 27/27).** Fixes after the owner's alpha.119/120 updates: PGDG PostgreSQL 18 on Ubuntu 24.04 names PGDG's `postgresql-common` and `postgresql-client-common` exactly, only where the distribution's version does not satisfy the version (confirmed as vendor_shared like `libpq5`; Debian 13 and the 17/16 paths unchanged); an install check that cannot answer says why, who acts and the next step, and refreshes an enabled repository's lists once when its package is missing; a busy refusal held by start-up work after an update says so; Update closes a stopped attempt's notice and starts in one press after the read-only check; the Dashboard says when the server's own host name does not resolve publicly, with a reviewed record where this panel serves the zone. No schema change. [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.121.md). | Published |
| 45 | Release review of `v0.1.0-alpha.122`. **Published 2026-11-04 (release commit `f4f6252ff`; pre-release at 20:54:41Z; portal at about 20:58Z, public check 27/27).** One Components list after the owner's Boston question ("why can't phpPgAdmin and phpMyAdmin be installed separately?"): the Installed/Catalog views are gone; every offered component is shown in its category, installed ones first, every category open on the first visit (folded categories remembered per browser); a component that is not installed has Install with its own install dialog, or one line on why not (conflict, not offered here; mail engines point to the mail setup, DNS engines to the DNS page); a partly installed ready bundle names what it adds ("Add phpPgAdmin"); file access, malware scan, AI apps, Python apps, VPN and Security link to the missing component's install dialog, which starts nothing until confirmed. No schema change. [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.122.md). | Published |
| 46 | Release review of `v0.1.0-alpha.123`. **Published 2026-11-05 (release commit `d7b5f1ab5`; pre-release at 07:19:47Z; portal at about 07:50Z, public check 27/27).** One component dependency rule (D-045), applied to removal first: one map declares what each component requires, provides and conflicts with; removal names every component, site, database, mailbox, app, certificate, VPN peer and quarantined file that depends on it and refuses (customer data always refuses, no force); leaf dependents nothing else uses are removed together on the server as one durable, resumable `service_remove_together` operation that a reloaded page or a restarted panel re-attaches to; offerings of the removed component or version are withdrawn from plans, reseller narrowings and custom sets; a Node.js version with a bound app unit refuses (`RUNTIME_UNITS_BOUND`); the security emergency shows the same dependents; Fail2ban without nftables names the Firewall engine with its Install button. Debian 12 / Ubuntu 22.04 install fixes (systemd 249's 0777 private socket, the `/lib` BIND unit under merged /usr); a busy panel database makes a setup step wait and retry (about ten minutes) instead of failing; PowerDNS offered only where tested (main server on Debian 13 and Arch, backup server also on Ubuntu 24.04), BIND elsewhere. No schema change. Lab round 2026-11-05 on fresh Debian 12, Ubuntu 22.04, Debian 13 and Ubuntu 24.04: setup completed on all four; it found and fixed the BIND start on Ubuntu 22.04, the Components-page remove-together refusal and the busy-database wait for component installs; known limits are in the release notes. [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.123.md). | Published |
| 47 | Release review of `v0.1.0-alpha.124`. **Published 2026-11-05 (release commit `8f782e664`; pre-release at 15:14:59Z; portal at about 15:58Z, public check 27/27).** Install at component level (D-045): the install window answers what a component requires from the one dependency map (installed with version, installed together, or not installable here with its reason; Install off with who acts), and Install queues one durable, resumable `service_install_together` operation (requirements first, then the component; `INSTALL_PLAN_CHANGED` / `INSTALL_REQUIREMENT_UNAVAILABLE` refusals; a failure keeps and names what was installed); a PHP version picker for phpMyAdmin, phpPgAdmin and Roundcube; a PHP version removal refusal names the PHP tools on it; a repository change names its repository instead of "vendor"; a finished operation's notes load in a lazy `componentInstall` part (boot path relief). Audit rows are never dropped under a held database lock (`recordAudit`, `<data>/audit-pending.json`, ordered replay); service operation state writes retry with a visible `panel_busy` waiting state; setup shows the same wait. One Agent only after the Frankfurt incident of 2026-11-05 (`agent --version` started a second Agent that re-created the socket): `--version`, unknown arguments refused, an instance lock, the socket group from its directory, a refused socket is `AGENT_UNREACHABLE` (503) with one safe command. The Agent clears systemd's failed mark of its own resolved self-update units. DNSSEC signing on a PowerDNS main + backup pair refused with a typed 409 and a disabled button with its reason. First setup adds the machine's own name as an A record. Passwordless mail phase 1 (D-046): the Postfix page lists sites that sent mail without a password in the last 30 days and offers a sending mailbox; nothing changed on the server, closing follows in alpha.125. Ubuntu 22.04 sandbox parity with 24.04 pinned by a test. No schema change. [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.124.md). | Published |
| 48 | Release review of `v0.1.0-alpha.125`. **Published 2026-11-06 (release commit `ed6086469`; pre-release at 03:00:52Z; portal at about 03:05Z, public check 27/27, the systems page compared by hand).** Mail without a password closed (D-046 phase 2): `authorized_submit_users = root, vmail` and `smtpd_relay_restrictions` without `permit_mynetworks`, written on the first panel start only while each holds Postfix's default or CelikPanel's recorded value (an owner's value is kept and shown beside CelikPanel's form), `postfix check` and a verified reload with the earlier values written back on failure and retried at the next start, before/after in `mail-passwordless.json`; the panel's account mail goes through `Agent.SendAccountMailV1` (sendmail as root); site crontabs get `MAILTO=""` once and whenever the panel writes them (an owner's `MAILTO` kept, root never changed); local delivery into the server's own mailboxes stays allowed. Update: the late update/rollback database proof re-reads only a typed concurrent-write refusal and puts the checker's reason in the failure detail; the update's first server check waits up to 60 s for a finishing Agent operation or package task, and the start-up mail work waits for an admitted update; the Agent clears the failed unit of a self-update attempt that release recovery finalized after it started. Faster panel: batched and cached Agent inventory (dpkg/systemd fingerprints, dropped on any mutation), a Components scan without the mutation lease that keeps the page usable, gzip of assets (in memory with Go's compress/gzip, no build-time copies, so the release archive does not depend on the build host) and of non-secret JSON reads, polls paused in a hidden tab. Typed 409 `MAIL_ACCOUNT_EXISTS` and `SITE_HAS_NO_PHP` (PHP version and PHP pool). No schema change. [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.125.md). | Published |
| 49 | Release review of `v0.1.0-alpha.126`. **Published 2026-11-06 (release commit `14a90360c`; pre-release at 16:26:12Z; portal at about 16:31Z, public check 27/27).** The panel's own confirmations and progress (D-024): `lib/confirmAction.ts` + `ConfirmHost` replace every native `confirm`/`alert` (guard `no-native-dialogs`); a confirmed `action` runs in the lazy `OperationProgress` window, page locked until it ends (Completed, or the reason, who acts and the next step); domain deletion follows its server stages (DELETE answer, `deletion-status` `stage`, and the live `step` of a running request recorded in memory by the handler; reads only, never a second DELETE), a wait on another DNS server locks at most 10 minutes and then continues by itself; one toast per key. Stuck joined-server deletion on a PowerDNS main with a BIND backup: the BIND peer journal lets the same operation supersede an outstanding challenge at a strictly higher catalog serial over the identical member set; the BIND inspector accepts several sockets of named's MainPID per loopback address (≤ 8); the Agent puts the running release's DNS check tool in place at start only over a shipped digest or a missing file (old copy and record kept under `/var/lib/celikpanel-agent-private/dns-check-tool/`, an owner's file kept and named with one command); a repeated delete press answers 202 `deletion_already_running` and starts nothing; traffic skips domains being deleted and names `unknown_sites`; plan software is only what an account chooses (server components never offered; saved rows kept and ignored). Monitoring stage 1: 30 s interval-average CPU with a 1 s short peak (`cpu_peak`), N vCPU, RFC 3339 range/prune cutoff fix, 5-minute (7 days) and 1-hour (30 days) rollups, ranges 1h/6h/24h/7d/30d at ≤ 360 points, `GET /api/v1/metrics/problems` + `ProblemsNow` (Monitoring and Dashboard, paused in a hidden tab). Recovery watchdog idle fast path (bash builtins; `/run` stamp written only by the full path, so the full kit check runs at every boot and at least hourly; 11–15 ms idle CPU) and owner guidance on a failed kit check. Migration 064 `metrics_history` (additive). [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.126.md). | Published |
| 50 | Release review of `v0.1.0-alpha.127`. **Published 2026-11-07 (release commit `0c7aefe86`; pre-release at 01:47:11Z; portal at about 01:56Z, public check 27/27).** Real steps for every confirmed change (D-024, D-029): shared step store `cmd/panel/operation_steps.go`, `GET /api/v1/operation-progress/{request id}` (sender only, reads only; running/done/unknown), `X-CelikPanel-Operation-Step`, optional guarded routes by request identity (`operation_step_routes.go`; guarded `POST /domains/{id}/php`); steps for Let's Encrypt, backup restore/create, PHP version, application install and WordPress tools (reopen after reload), then certificate upload/removal, mail encryption, DNS records, PowerDNS repair, php.ini, hosting type, services, malware, database/user/account deletion; lazy `lib/requestProgress.ts`, screen part `opsteps`; the first-login tour waits under ConfirmHost/OperationProgress. Domain page display checks (D-024): screens read the Agent's DNS runtime proof and the main DNS server's readiness through a last-known answer (`cmd/panel/display_checks.go`: fresh 30 s, then served with `rechecking` while one check runs per key; failures never kept; DNS-relevant changes drop it; changes keep the live proofs); parallel SOA questions (at most 8), connection, mail health and mail auth lookups; apps prerequisite reads 4 at a time with 30 s answers; usage served from the last measurement (one background measurement after 15 min, additive `DiskOnly` Agent request); `useRereadWhileRechecking` (visible tab, at most 6 reads, 4 s apart). PostgreSQL: statements only to a running cluster (removed/stopped port refused with facts; empty record placed on the running cluster, a record holding anything never moved; `PG_CLUSTER_UNAVAILABLE` with D-024 guidance), backup identity and manifest carry cluster major and port (cross-major restore refused before the safety backup; pre-alpha.127 manifests valid), phpPgAdmin server list aligned only while it is the package conffile or CelikPanel's recorded write; refusals said once in the banner (`lib/useRefusal.ts`). Password rule: `internal/passwordpolicy` with shared testdata, `PASSWORD_WEAK` on every password-setting endpoint, `PasswordInput` + `lib/passwordPolicy.ts` on every password field (guard test), get.sh/install.sh/`panel --create-admin` rule (`deploy/test-admin-password-rule.sh` in CI). Role-aware next action: administrator gets the install/open action (`AdminInstallLink`, `adminInstallAction`, `CopyCommand`, `useOperationNoteOpener`), others are told who acts; owner name only to the managing administrator or reseller; new screen part `adminNext`. Monitoring stages 2–3: `Agent.ServiceHealthV1` (one batched `systemctl show`), network/disk rates, spike process snapshots (short name and owner only), alerts state machine with confirmed-administrator email (digest, 4/h, 6 h per key, outcome recorded), site checks every 5 min, `/api/v1/metrics/{services,alerts,alerts/settings,alerts/seen,sites}`; migration 065 `monitoring_alerts` (additive). Node.js sites in the site sandbox (`celikapp-`/`celikappinst-` units through `internal/sitesandbox`, install step, administrator move under Components → Node.js with proof or put-back, owner-edited units kept; lazy part `nodeSandbox`). Leftovers: quiet startup mail TLS without Postfix, empty `celikpanel-sites.d` sweep at Agent start, docs/UPDATE-LATE-DATABASE-PROOF.md (late proof stays the updater's), DNS check tool rollback note. Web: the screen-part loader list moved to the lazy `src/i18n/screenParts.ts` (critical boot 356.26 / 361 KiB raw, 109.12 / 110 KiB gzip) and the domain page's Databases tab loads lazily (DomainDetail 152.42 / 160.25 KiB); no budget raised. Release sequence 126 → 127. Lab round passed, 10 cases (open: team-member removal keeps one generic step; second-round step flows do not reopen after reload; Node.js sandbox on the five systems, escape kit item 10, a real Express/Next.js move). [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.127.md). | Published |
| 51 | Release review of `v0.1.0-alpha.128`. **Published 2026-11-07 (release commit `818a03e36`; pre-release at 10:48:24Z; portal at about 10:56Z, public check 27/27).** Site settings within limits (G2, G5, G10, G13, G17, G21; docs/SITE-LIMITS.md): one ceilings model server ⊇ reseller ⊇ plan or Custom ⊇ site (`setting_policy`, `setting_ceilings`, `registerSettingKey`, `subscriptionSettingLimits`, refusal `SETTING_ABOVE_LIMIT` with `set_by`); per-site PHP values as `php_admin_value` in the site's pool plus `celikpanel-managed.d/<domain>/site-settings.conf` (validate, reload, put back; owner edits kept), owner ceilings 512 MB / 300 s / 256 MB / 20 processes; application upload takeover, clamp notices, new pools within the process limit; plan preview of lowered ceilings, notify-only overuse with notice levels, plan copy, reseller overselling, Custom subscription/reseller ceilings; scheduled-task count and interval limits; database connection limits on the engine (MariaDB `MAX_USER_CONNECTIONS`, PostgreSQL `CONNECTION LIMIT` on the role's own running cluster by the alpha.127 placement rule); password level; permissions `php_settings`, `php_version`, opt-in `nginx_directives` (one offer store, `admin_offered_permissions`). Outgoing mail limits (G1; docs/OUTGOING-MAIL-LIMITS.md): postfwd component from the official packages, off until the administrator turns it on, rule file and lists with self-test and put-back, end-of-data policy on submission/smtps only, fail-open; 500/750/1000 recipients per hour, 4xx with reopen time, spike pause (5xx) until a password change, notices at most once an hour; plan mail settings (`mail_plan_limits`) folded with the chain's `mail.*` keys (tighter wins). Mail work (G9, G12, G20, G25, G30 part): bulk mailbox actions, empty mailbox, aliases under mailboxes, largest mailbox per plan, send-only and unknown-address reply per domain, delivery lookup, Postfix connection limit. Web (G3, G8, G19, G26, G27, G28, G32): per-site web settings and additional nginx directives (forbidden list, path rule, `nginx -t` with rollback), error pages, page cache, log retention by removing rotated files only, Node.js environment and scripts, site copy with a safety backup, Git deploy in the site sandbox. Remote API (G15; docs/REMOTE-API.md): off until the administrator turns it on, plan permission `remote_api`, `cpk_` tokens shown once (SHA-256 kept), read or read-and-change scopes on a fixed route list (now including visitor statistics), step-up on creation, rate limits, owner epoch/e-mail binding, audit. Additional FTP/SFTP logins (G16; docs/FTP-LOGINS.md): one folder per login bound by the sandbox helper (`openat2` beneath, by descriptor) onto a root-owned jail, SFTP `Match User` with `ForceCommand internal-sftp`, FTP over TLS where vsftpd is CelikPanel's, the site's uid, `ftp.max_logins` in the limits chain (10), escape matrix 64/64 on all five systems (Arch: password SFTP refused by pam_shells, so FTP over TLS; vsftpd seccomp sandbox off for TLS data). Operations (G4, G11, G18, G22, G23, G29, G31; docs/PANEL-ACCESS.md, docs/CERTIFICATE-REQUESTS.md): one notifications list per person with needs-action first and email choice (`account_notices`, `notification_preferences`, `raiseAccountNotice`), subscription end-date warnings, own and all sessions with idle timeout and administrator address list (also for administrator API tokens), own action log, domain health strip, server restart/clock/busiest processes, server certificates overview, CSR and installing the issued certificate on a site (key stays in the Agent; panel and mail-host targets refused with the reason), reseller view of its customers' sessions, dashboard recent activity. Data (G7, G14 read only, G24): database tools (export, import with safety copy as the database's own user, copy, check/repair, size), typed restore refusals, visitor statistics without addresses, the server's IP addresses. Design notes only: G6 WAF, G12 autodiscover, G14 dedicated IPs, G20 recovery address, the rest of G30. Migrations 066 `site_setting_limits`, 067 `mail_outgoing`, 068 `site_web_settings`, 069 `site_visitor_stats`, 070 `api_tokens`, 071 `ftp_logins`, 072 `panel_operations` (additive; 066 adds NOT NULL defaults to plans and subscriptions, proved in the lab pins). Web: the domain page's mail tab loads lazily; no budget raised (critical boot 356.42 / 361 KiB raw, 109.20 / 110 KiB gzip). Release sequence 127 → 128. The list also reads the limits clamp notices (`rights_notices`) and the mail G1 notices (`mail_outgoing_notices`) without copying them; seen goes back to the owning store; the separate blocks are gone. Two lab rounds passed on Debian 13 + Ubuntu 24.04 (update 68–93 s, rollback, fresh install; 14 defects fixed; open: other three systems by automatic tests only, log retention and large site copy untried). [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.128.md). | Published |
| 52 | Release review of `v0.1.0-alpha.129`. **Published 2026-11-07 (release commit `667dba6ba`; pre-release at 23:17:29Z; portal at about 23:22Z, public check 27/27).** Databases (docs/DATABASE-USERS.md): password change for a database user on both screens (MariaDB every host, PostgreSQL SCRAM on the role's own cluster; known applications get the new password), read-only and read-and-write users with default privileges for later objects, connection guide (SSH tunnel for the administrator), engine-marked cards, engine in export names, exclusive creation on every path (`DATABASE_NAME_TAKEN`; no takeover of existing databases, users or roles). Remote database access (owner decision 7 Nov 2026; docs/DATABASE-REMOTE-ACCESS.md): opt-in plan permission `database_remote`, one database/user/address per rule (max 10 addresses, wide and special ranges refused), PostgreSQL `hostssl` SCRAM block with owner network lines blocking, MariaDB per-address `REQUIRE SSL` accounts in step with the local one (password, rights, limit, suspension lock), firewall open only while the filter is proven loaded (guard timer), rules wait until TLS, network listening after the administrator's restart, and wrong-password slowing (Fail2ban journal jail, `auth_delay`) are in force; three independent security reviews, every finding fixed. Mail: a reopened mailbox can be paused again in the same hour (resume baseline); postfwd 1.x restarted with counters kept (Debian 12, Ubuntu 22.04). Domain deletion: a deletion waiting for DNS finishes by itself (token status URL), bounded backoff for a failing finish with one notice. Lab fixes from alpha.128 on Debian 12/Ubuntu 22.04/Arch: Ubuntu 22.04 updates and rollbacks (systemd 249, `--kill-who`; broken since alpha.123), an unfinished check is unknown and never stops BIND (`internal/checkresult`, retries), stopped DNS engine shown with its start command, `mariadb` client on Arch, site-copy records kept when the database is not removed. Migrations 073 `mail_outgoing_resume_baseline`, 074 `database_remote_rules` (additive). Release sequence 128 → 129. Lab round of 7 Nov 2026 passed after its fixes (remote access: certificate folder readable and healed, MariaDB Fail2ban filter matches real lines and replaces its earlier version, an unconfirmed addition is applied again soon; deletion status while held for the backup's zone list). Open: MariaDB host names escape Fail2ban (alpha.130), no apply while start-up hangs, `nft flush ruleset` removes the panel firewall until restart. [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.129.md). | Published |
| 53 | Release review of `v0.1.0-alpha.130`. **Published 2026-11-08 (release commit `67d6131d5`; pre-release at 16:43:42Z; portal at about 16:49Z, public check 27/27).** Mail: programs that set themselves up (Thunderbird autoconfig, Outlook Autodiscover from fixed nginx answers per top-level domain; HTTPS only when the certificate covers the names, which are added only where public DNS points here; missing zone records added with one press, never replacing one; docs/MAIL-AUTOCONFIG.md), server-wide smarthost (`celikpanel-relay` transport, SASL over mandatory TLS, sealed password, sign-in test that sends nothing, owner relay settings detected and never overwritten, nothing left when off; docs/MAIL-RELAY.md), server-wide subaddressing (`recipient_delimiter = +`, Debian/Ubuntu's own line kept, Dovecot read only) and server-wide sender allow/block list (`check_sender_access`, never OK, own domains refused; docs/MAIL-SERVER-SETTINGS-DESIGN.md), mailbox recovery address and reset link after a written security review (confirmed address, 30-minute single-use link bound to the password fingerprint, subscription owner and domain row, generic answers, rate limits, Agent compare-and-set; docs/MAILBOX-RECOVERY-REVIEW.md), a manual sending stop outlives every password change. Remote database access (docs/DATABASE-REMOTE-ACCESS.md): MariaDB Fail2ban on addresses only with the name lookup turned off by agreement in CelikPanel's own option file, PostgreSQL Fail2ban layer over package-default prefixes, timed access (1 day default, 7 days, no end; expiry removed by the sync loop with audit), filter narrowing while the host is still starting (D5), panel firewall put back after `nft flush ruleset` from the saved policy (D6), administrator's section on the Databases page, customer view without server details. Rights (docs/PLANS-AND-RIGHTS.md §15): one store per offer (opt-in permissions from the Offered tab reach `admin_offered_permissions`; catalog-managed items read-only with `OFFERED_IN_CATALOG`; `VERSION_WITHDRAWN`; stale hidden entries folded as withdrawn offers, nothing opened), item state in every answer, same permission topics on every screen, customer-chosen setting limits only where a customer chooses, Turkish catalog texts. Ops (docs/A130-OPS-LAB.md): SSH password sign-in read as sshd decides and turned off by the owner through `00-celikpanel.conf` (lock-out guard, reload only), panel TLS audit asks for the certificate's own name, security updates card in plain words with a waiting reboot, no false 'Postfix is not running' (live reading of the unit that proves the daemon; stale scans are 'not checked'), every date through the interface-language formatter. Icons: every component its own icon, our own elephant and sea lion engine marks. PostgreSQL and leftovers (docs/LEFTOVERS-AUDIT.md): removing a major purges on Debian/Ubuntu (client package too; config, data and logs removed after the purge; a cluster holding more than initdb made archived first; still refused while a cluster holds a database), fresh leftover clusters removed once after start with a 30-day root-only `-auto` archive, others offered Archive and remove (`pg_leftover_remove`, steps check/archive/records), configuration editors only for running clusters with a cluster choice, refusal banner naming the rule or setting with the reason and fix, Dovecot/Postfix/postfwd/Node.js removals take CelikPanel's own files while they are still CelikPanel's. Lab fixes: remote database access takes no service-mutation lease around panel start (status-seeded digest, no full apply for 3 min or while busy, lease-free narrowing), so release recovery's idle check never waits on it; the leftover cleanup also purges the removed major's `rc` and unused client packages through the removal-safety path, first 10 min after start and only on a quiet server (audit `postgresql.cluster.leftover.purged`/`.failed`); single-major removal works again (`versionFromPackage`, "Remove PostgreSQL N" on cluster rows); whole PostgreSQL removal leaves nothing (`rc` packages, clients/docs, `postgresql-common`, empty folders, unneeded `libpq5`, CelikPanel's PGDG source/key/pin); an apt purge puts back only owner systemd drop-ins, empties and removes the component's own folders and copies possible owner files and changed conffiles to `/var/backups/celikpanel/kept/<component>-<time>/` (named in the answer), Dovecot's removal takes `/etc/dovecot/users` and mail set-up detects Dovecot by its program; SSH password sign-in turn-off no longer blocked by CelikPanel's own `Match User celikpeer` on BIND secondaries, drop-in root:root so turn-back-on works; mail "Set up now" route (`mail/autoconfig` in `matchDomainSubroute`) no longer 404; the agreed MariaDB `skip-name-resolve` line is written again with the next rule; monitoring reads Debian 13's daemon `postfix.service` when it runs (Ubuntu's exited wrapper still defers to `postfix@-`); remote-access closing writes (remove, earlier end, server switch off) accepted during `PANEL_STARTING` with lease-free narrowing, opening still 503 (plan/rights withdrawal and the expiry sweep wait for the start); a write refused while systemd is starting answers 503 `HOST_STARTING` with `Retry-After: 15` and EN/TR guidance instead of a bare 500. Design notes only: wildcard certificate (docs/WILDCARD-CERTIFICATE-DESIGN.md, owner decision needed), DKIM rotation, Dovecot limits, per-domain sender lists, per-domain relay; leftovers awaiting owner decisions (MariaDB data, Roundcube database, WireGuard keys, mail data, Arch phpMyAdmin ini). Migrations 075 `database_remote_rule_expiry`, 076 `mailbox_recovery`, 077 `mail_relay` (additive). Release sequence 129 → 130. Lab round passed after its fixes (QEMU, Debian 13 first + Ubuntu 24.04 joined with Boston's PostgreSQL history: 129 → 130 in 70–84 s, schema 77, forced failure rolled back on the first attempt with the panel down 29–31 s; evidence `deploy/e2e/dns-pair-acceptance/evidence/a130/` on the lab branch; not tried: Arch, IPv6 rules, Roundcube session end, reseller-gap warning). [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.130.md). | Published |
| 54 | Release review of `v0.1.0-alpha.131`. **Published 2026-11-11 (release commit `b0bc1393b`; pre-release at 18:12:58Z; portal at about 18:17Z, public check 27/27).** Remote database access follows a PostgreSQL cluster's port change (Boston, 8 Nov 2026: after 5433 → 5432 every rule was refused, fail-closed): Agent record version 2 names each cluster's data directory (version 1 converted on read, first apply in full; a 130 Agent refuses version 2 and changes nothing), every apply repairs a record whose port lost its cluster (by data directory, or by CelikPanel's own settings in exactly one cluster; ambiguity opens nothing), the proved port change moves the record, filter port and old Fail2ban jail and forces an apply; while the server switch is on the last address leaving keeps listen, TLS and `auth_delay` (only switching off reverts); MariaDB unaffected. Customer card: row layout, explicit Apply/Discard for a new end, the server's own host name, calm owner-setting text, spacing, no manual refresh. No migration (schema 77). Release sequence 130 → 131. Lab passed (Ubuntu 24.04: reproduced on 130, healed by itself after the update in 404 s without a restart, port 5432 → 5434 followed in 6 s; evidence `deploy/e2e/dns-pair-acceptance/evidence/a131/` on the lab branch). Open: the admin card shows the engine open with no address; the switch redesign and the explicit-save rule for all screens in alpha.132. [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.131.md). | Published |
| 55 | Release review of `v0.1.0-alpha.132`. **Published 2026-11-12 (release commit `8c9c9ce64`; pre-release at 07:31:20Z; portal at about 08:21Z, public check 27/27).** The first small design release (owner, 12 Nov 2026). One way of saving: shared draft, save bar, changed marks, server-moved note and leave question in the panel's own dialog (router links, Back/Forward, section and Users-tab switches; `beforeunload` set in one place) in `components/kit/save`; every settings control that saved on click converted (certificate settings with a part-by-part report, WordPress auto-updates, weekly scan, PHP pool, web settings and directives, Node.js variables, program settings, site type, www redirect, automatic backups, sending limits, out-of-office, other logins, scheduled tasks, file editor with a check read before writing; Offered, offered versions, PHP extensions applied in steps, update check, mail policy, notifications, plan forms, server limits, password level); a lost answer is never sent twice; a contract test now fails on any control that saves on change (no exceptions). Structured confirmation (lost/kept lists, typed name) for removing programs and service apps. Domain page: nine sections (Overview, Site, Files, Mail, Databases, Domain & DNS, Security, Backups, Advanced) by regrouping, each a lazy chunk (page chunk 160 → 17 KiB); place in `?section=&part=`; legacy `?tab=` (server-built links, `account_notices.fix_path`, health `{tab, sub}`) kept by a permanent alias table and rewritten in place; a section the plan closes stays faded in its place with who adds it; team members see only granted sections. Row actions: `RowActions` with a "More" menu on the domain list (Delete… last), kinds and states in words (`siteKindWord`, `StateLabel`), one `Guidance` block, refusal "Details". Texts naming the old tabs now name sections (EN, TR, guide). No migration (schema 77), no Go or Agent change. Release sequence 131 → 132. Open: section insides are today's screens (redesigned in 133–138); file editor check-then-write window; PHP extensions one call at a time; program/Python kind word; "More" menu on the domain list only; real-system check: update from alpha.131 through the panel's own update screen, Ubuntu 24.04, one server, lab, three runs. [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.132.md). | Published |
| 56 | Release review of `v0.1.0-alpha.133`. **Published 2026-11-13 (release commit `ec3fa904b`; pre-release at 18:39:47Z; portal at about 18:44Z, public check 27/27).** The second small design release (owner, 12 Nov 2026). Databases list by the one visibility rule: `GET /api/v1/databases/visible` (`visibleOwnerIDs`: administrator all, reseller own + customers', customer own; team members an empty list; names, owners, domains, engines and user names only, never a password, connection secret or content; `engines` null when the Agent could not be asked, `size_bytes` null in this release); delete-database and a database user's new password authorize by the visibility of the record's owner instead of the caller's first subscription (missing and foreign answer alike; role matrix test; audit `database.delete` names actor and owner); new `components/databases/DatabasesPage.tsx` (Owner column, search, sortable headings, phone cards, grouped by domain for a customer, row actions Open / New password… / Delete… with typed name, "For which domain?" opening the domain's form with `?create=1`); the old page, its two dialogs and 60 keys removed. Server matters moved: the outside-connection switch to Security › Open to the outside (explicit save, per-engine readiness as guidance blocks, the Agent's sentence under Details), CelikPanel's engine account to the MariaDB/PostgreSQL pages, MariaDB's `bind-address = 0.0.0.0` tip removed. Field sizes: six tokens in `index.css`, every field in `src/components` sized, guard test with no exceptions. alpha.132 leftovers: plan limits name an out-of-range value beside a disabled Save, relay form on the save kit with a connection test that saves nothing, domain delete lists what goes and stays with the typed name, "Parola"/"Tekrar dene". Blocklist check: answers read against each list's documented codes (listed / not listed / could not check with a reason); additive gob fields Outcome, Reason, Sublists; an older Agent's answer is "could not check"; SORBS dropped. A program or service-app site leads its Site section with that part; its Overview tile says what runs there. Stuck domain deletion on a two-server DNS pair (12 Nov 2026): the peer-proof journal ran the full local engine recheck 12 times per attempt (~1.7 s each) inside its bounds; the in-write checker now verifies only what authorizes the write (both locks, exact ledger attempt, enrollment) and the full recheck runs once at the four points the proof depends on; an earlier finished operation's challenge is retired first under the held checks; bounds prepare 8 → 10 s, consume 20 → 18 s, 60 s in all; both proof paths share one tail; the panel waits 90 s for a re-check and does not count an abandoned in-flight attempt as a repeat; an owner edit in the last 1–3 s is found after consume-once (pending + retry, never success; docs/DNS-ENGINE-ARTIFACT.md); reason codes `dns_peer_proof_timeout:local_check` / `:peer_exchange` in the existing error-code field; truthful EN/TR texts, waiting not failed, finished steps read as done; after 6 identical pending re-checks one administrator notification `dns_publication_stuck`, re-checks continue; journal sidecar and ledger stay v1. Lab round 1 (idle run on `455b31173`): an alpha.132 re-check cut off while retiring the earlier check record left a 0-byte record and an orphan retired file, and every later re-check was refused while the screen said nobody needs to act; now a retirement is one step, `Recover` at the start of prepare repairs every interrupted retirement or write, and a state it cannot prove is the new reason `dns_peer_journal_unresolved` (never re-checked automatically, the administrator named, one notification); deletion status gains optional `follow_up` / `next_check_at`; the waiting banner, window and notification are one short `Guidance` block in a lazily loaded part `deletionGuide`. Update window: resumes after an access hold; a press refused before any change leaves no failed systemd unit; a domain waiting for its deletion shows no configuration-missing badge, is not measured for disk use and is not in the home certificate list. No migration (schema 77). Release sequence 132 → 133. One database deletion for the list and the domain page (`cmd/panel/database_delete.go`): CelikPanel's own local engine through the Agent (no stored credential), any other record through its own driver with only the database dropped; users created for the database removed unless another database uses them, they hold rights given by hand, or the engine is reached with its own account (each kept user named with its reason before and after); PostgreSQL sessions ended first; the engine account written to every local record of that engine; typed outcomes and audit rows; a bounded per-engine gate (`DATABASE_ENGINE_BUSY`); translated refusals; after lab run 3, every account the deletion keeps (shared users and accounts made by hand under the same name included) loses its rights on the dropped database, only after the engine confirms the database is gone, with partial results said per group and audited. A backup DNS server that does not answer is always an automatic wait; one rule (`DNSPeerPendingStopsAutomaticRechecks`) stops automatic re-checks only for owner-edit states and an unresolved check record; one notification per person state; complete guidance for every reason in a lazily loaded part `deletionGuidePeer`; measured DNS confirmation 6.5–8.0 s on an idle lab pair. Open: program files and data not in site backups; domain deletion leaves its databases on the server; connection limits of database users may not apply on servers installed earlier until the engine account gets a new password (repair in alpha.135); removing users on an engine reached with its own account not done; a MariaDB account with another name made outside CelikPanel keeps its rights on a deleted database; MariaDB rights still given by name pattern, so a user's rights can cover another database whose name differs only where its own has `_` (exact-name rights and conversion in alpha.134); after an unfinished deletion, pressing Delete again deletes a same-named database created meanwhile (remembering the deletion in alpha.135); PostgreSQL honours the rights-only mode (a shared role is never dropped) and both engines refuse rights-only without a confirmed drop; Lab check 4 on the candidate passed: no right naming a deleted database is left on the accounts the deletion handles (MariaDB 11.8.6 and 10.11.14, hand-made same-name accounts with `::1`/netmask hosts, table/column/routine rights, shared users), unrelated rights untouched, a PostgreSQL 17 role shared by two databases kept, both servers updated through the panel's own page in 95 s and 108 s; backup not answering verified earlier on a real PowerDNS/BIND pair; not lab-checked: a login as a kept account after re-creating the name, a partial result, the owner-edit person state, a changed backup host key, an administrator-registered second engine. Further open: a hand-made account under the name of a user removed earlier keeps its rights; a same-named database cannot be created again after a deletion that kept a user's accounts; adding an existing user to another database is refused until the engine account gets a new password; a PostgreSQL user added to another database gets rights only on tables CelikPanel's account makes later; removing an added user says removed while its account may stay; some database steps still decide locality by address; no size column; mail name coverage not on the certificate screen; an unresolved check record has no panel action yet (owner action with typed confirmation planned); an update worker failing before the updater keeps its failed mark until a later success; Advanced can still offer Recreate for a domain waiting for deletion; lab re-run pending. [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.133.md). | Published |
| 57 | Release review of `v0.1.0-alpha.134`. **Published 2026-11-14 (release commit `3aed2ac05`; pre-release at 18:00:14Z; portal at about 18:03Z, public check 27/27).** A small release of three jobs (owner, 13 Nov 2026). Certificates say what they protect (docs/CERTIFICATE-COVERAGE.md): read-only `GET /api/v1/domains/{id}/ssl/coverage` lists every name of the site and its mail (site names, webmail, the name mail programs are told, `mail.<domain>`, the auto-setup names) as protected (by which certificate, until when), not protected (one reason, at most one action) or not known; a name pointing elsewhere or without an address is an unmet prerequisite saying who changes which DNS record and the address to point to (D-024); names that are not protected lead the list. A new or repeated request includes `mail.<domain>` when mail is on this server and public DNS shows the name here (ticked by default, `exclude_mail` to leave it out; never asked of an authority otherwise); mail then serves the domain's certificate for that name only (Postfix SNI entry, Dovecot `local_name`), the server's mail name and what programs are told stay as they were; an existing certificate without it shows the gap with "Cover the mail name too" (asks for the name; refused before any authority when it no longer points here); a known mail refusal puts ledger and mail back; renewal with the panel absent stays certbot's lineage and native deploy hook (P0.5 unchanged). Migration 078 `domain_mail_client_name` (`domains.mail_clients_use_own_name`, set from the old switch; additive). Site backups hold the site home's `app` (program, Python app) and `apps/<app>` (service apps) areas (docs/SITE-BACKUP-CONTENTS-DESIGN.md): measured before a backup by the walk that archives (`GET …/backups/contents`, read-only `Agent.BackupContentsV1`), every left-out item named with its reason and size, links stored as links, environment files never archived; package manifest version 3 only when an area exists (otherwise the unchanged version 2); restore replaces `app` staged with the site's owner and archived modes and stops and starts a running program around it (an owner-stopped program stays stopped); service-app areas are named and not restored; an older release refuses a version-3 package before writing anything; owner restore steps without the panel in docs/REMOTE-BACKUPS.md. Database rights (docs/DATABASE-USERS.md): every MariaDB grant CelikPanel writes names the exact (escaped) database name and is read back under `NO_AUTO_CREATE_USER` (alpha.133 lab: a right on `labd_1__wp` reached `labd_12_wp`); earlier grants are converted by themselves in the panel's hourly round, only after the update is verified and only for user/database pairs on record (before-image in `database_grant_forms` → grant exact → check → revoke pattern → check, continued from the engine after an interruption; three failures wait a day), rows it cannot prove its own are listed on Components → MariaDB with their statement and one home notification, never changed; waiting / blocked / unknown stay distinct per engine (`database_grant_form_engines`: `waiting_since`, `grants_unverifiable_since`; one notification after 24 h); a deleted database's rights go from every account and role (now also a same-named role), owner rows that merely match as a pattern and reach another database are kept and listed; exact names longer than 64 characters (MariaDB 11.8.6 stores them cut) are refused for new databases, shortened for generated names, skipped and named in a cPanel import, kept in pattern form and listed when existing; MySQL 8 listed only. `ServiceManagementPage` and the Login demo accounts left the boot path. Invariants: constitution §1 (exact resource; owner rows untouched), §2 (rights normalization as a mutation with before-image and checkpoints), §3 (waiting, blocked and unknown kept distinct); P0.1–P0.3 stay open. Release sequence 133 → 134; schema 77 → 79 (078 certificates, 079 `database_grant_forms`; going back to alpha.133 is the pre-update snapshot restore, D-025; narrowed grants stay on the engine and keep working). Open: certificate coverage not run against a real authority; site backups lab-checked with a site program only; deleting a site and restoring its backup into a new site does not work yet (a package is bound to its site and subscription; restore into a new site in a later release; manual steps in docs/REMOTE-BACKUPS.md); service-app data not restored by the panel; files in the site home outside the three areas; names that start to point here later are not added by themselves; database rights tested in development against a real MariaDB 11.8.6 only (MariaDB 10.11, a second registered server and the two-customer check are the lab's); MySQL 8 not converted (`partial_revokes` not verified); no one-press narrowing of a listed row; a registered server whose account cannot read `mysql.db` cannot be verified; a registered server's "no permission" still shown as "credential refused"; three lab runs passed, the last on the release head (Debian 13 with MariaDB 11.8.6, PostgreSQL 17 and certbot 4.0; Ubuntu 24.04 with MariaDB 10.11.14 and certbot 2.9; both updated from alpha.133 through the panel's own page; the lab's own test authority only): database rights, certificates, site backups with a program and database creation; not lab-checked: restoring a Python app, a service app's backup data, deleting, re-creating and restoring a site, a cPanel import with a too-long name, MySQL 8, a public certificate authority. **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.134.md). | Published |
| 58 | Release review of `v0.1.0-alpha.135`. **Published 2026-11-15 (release commit `1f3e08234`; pre-release at 06:02:00Z; portal at about 06:05Z, public check 27/27).** A small release of two jobs (owner: small releases), two lanes merged with real merge commits onto the published alpha.134; a third lane (the DNS "Add" button, `a135/dnsadd`) was merged, failed in the lab and was reverted. Deleting a domain: the database choice first in the question ("keep", the default, unbinds the databases, which stay listed; "delete" deletes each through the one database deletion, `deleteDatabaseRecord`, with alpha.134's rights removal and its administrator-only rights facts in the result), the accepted plan saved with the deletion marker and repeated by a retry (`DOMAIN_DELETION_PLAN_FIXED` for the other choice), the site's crontab, logs and certificate check folder removed, the sender-limit lists written again. What deletions leave: the mail of a deleted domain or mailbox and a deleted domain's backups on this server held 30 days in one list on Maintenance (`deletion_hold_v1:<id>` records in `panel_settings`, no schema change), removed by the periodic step (exactly one folder, build-gated, failed and not-known kept apart and retried), Delete now / Delete all now / Download, a home-page line and the 85% disk warning naming it; what earlier releases left in the mail quarantine and backup store is adopted at the update with its 30 days starting then. Mailbox rows: Webmail (webmail's own address, `_user` only), Password…, More; sending limits one row line only while applied; a mailbox made over a folder an earlier deletion left holds it first; Maintenance lists mail left in place (at most 500 per answer, said when cut). Integration: example names in the new tests and screens; release sequence 134 → 135. Lab: one run on `90293c5c2` (Debian 13 with MariaDB 11.8.6 and PostgreSQL; Ubuntu 24.04 with MariaDB 10.11.14; both updated from alpha.134 through the panel's own page), no hard failure: adoption changed nothing on disk, due removal, failed removal and retry, Delete now / Delete all now, link safety, domain deletion with and without the database choice on both engines, a re-created mailbox empty; not checked: webmail from a row, the limit line while applied, going back to alpha.134, timings. Known limits and lab defects (carried to alpha.136): what older deletions left besides mail and backups is neither listed nor removed; no "give back" for held items; an open Domains tab does not follow a deletion elsewhere; a link-replaced held folder drops from the list; a part-way failed removal; a stray progress line; internal keys in the activity feed; a long rights paragraph and open folder paths. The release's checks were held up by two tests failing by themselves: the native recovery-runtime fixtures (`TestFreshInstallerEnrollmentSharedDirectory`, `TestPromotionInheritedLock`, `TestPromotionFixedEntryRealExec`, `TestPromotionCommittedEntryIgnoresRetiredLoss`) executed their files from `/run`, which the AWS-served CI runners mount without execute permission, and each now mounts its own tmpfs (a test fix before publication); `TestHoldersNameAnotherProcess` showed that the lock-table read can miss a holder of the host mutation lock while other locks come and go, a product defect present in every earlier release, not changed here and the first item of alpha.136. The PR and main checks of the published head passed without a re-run; the tag run needed one re-run because a new test (`TestMailboxMadeWithoutLeftMailSaysNothingMore`) did not stop the automatic DKIM runner before its temporary folder was removed (cause established; the test is fixed with this record). Schema stays 079. **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.135.md). | Published |
| 59 | Release review of `v0.1.0-alpha.136`. **Published 2026-11-15 (release commit `b04c94c75`; pre-release at 11:26:43Z; portal at about 11:32Z, public check 27/27).** A resilience fix that ships alone (owner, 15 Nov 2026), one lane (`a136/idle-probe`, PR #323). The host mutation lock's read-only probe (`hostmutationlock.ProbeIdle`, `Holders`) read `/proc/locks`, which the kernel produces one read() chunk at a time and resumes by line number, so a holder's line could be skipped while other locks came and went: in the guest 1094 of 5000 probes answered idle while a child held the lock (CI: `TestHoldersNameAnotherProcess`, "child's lock not busy"). A holder the table names stays authoritative; "nobody" is now confirmed from every process's descriptors (one `statx` with `AT_STATX_DONT_SYNC` per descriptor, `fdinfo` only for the lock file; `/proc` and fd directories are listed by ascending number, so a holder for the whole probe is never skipped; 96,908 descriptors in 0.41 s; 5 s bound). The walk takes no lock (alpha.114 rule kept); where it cannot complete (no CAP_SYS_PTRACE, an unreadable process, past the bound) `ProbeIdle` decides with the existing momentary flock (exact; a writer inside its instant is refused as busy), so no host is left unable to update; `Holders` says "could not be established" instead of "released". Gates the Agent's idle checks (update preflight, recovery-runtime promotion, Panel readiness) and the mail handoff. Evidence: a churn regression test (old code failed 20 of 20 runs, root and unprivileged; 5 of 5 under `-race`), the unchanged test under external churn (old 47 and 38 of 300, new 0), CI with a new root step. Not changed, open for its own change: recovery-runtime promotion checks idleness without holding the host lock through its launcher/selection exchange. Limits: a holder in another PID namespace, a lock kept without a descriptor. Lab: one run on `21b9c0d2c` (Debian 13 and Ubuntu 24.04, about two thousand unrelated lock takes a second), no hard failure: both updated through the panel's own page (Ubuntu on its second press); with a real install holding the lock 300 of 300 checks said running (answered by the operation record), and with the record set aside 270 of 270 said busy, with and without CAP_SYS_PTRACE; idle 300 of 300 (median 19 ms, at most 62 ms, 155 processes) and 300 of 300 without the capability; a mailbox and a domain create-and-delete worked. Not checked: pressing update while an operation really runs, timings. Lab findings carried to alpha.137: Ubuntu's first press stopped as "package manager busy", a process ending during the package-manager scan can make the check refuse at once, and the removal window's "Kaldır" is live while it still reads. Schema stays 079. **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.136.md). | Published |
| 60 | Release review of `v0.1.0-alpha.137`. **Published 2026-11-19 (release commit `2b0fc4df7`; pre-release at 13:18:03Z; portal at about 13:22Z, public check 27/27).** A small release of two jobs (alpha.136 lab), one lane (`a137/update-preflight`, PR #326), with the clock fix of PR #328. (1) On Ubuntu 24.04 the first update press could stop as "package manager busy" while nothing changed packages: the update's own `systemctl daemon-reload`s (unit guards, recovery foundation) re-draw `apt-daily.timer`'s random delay (systemd v255 `timer_coldplug` → `timer_enter_waiting` → `add_random`, `FixedRandomDelay=no`; apt 2.7.14 `RandomizedDelaySec=12h`) and can start `apt-daily.service` (`apt-helper wait-online`, `apt.systemd.daily update`: `apt-get check`, `apt-get update`, whose Ubuntu Pro `APT::Update::Pre-Invoke` hook starts `apt-news`/`esm-cache`, python3 readers that take no system apt/dpkg lock). The Agent's scan did not know apt-daily's first steps, and the bounded 60 s wait ran after the BIND preflight, which repeats every idle proof under the lock and never waits. Now `apt.systemd.dai` and `apt-helper` count as package activity, the wait runs first and names what it waits for (TR/EN log lines; the window's server-check note names the package manager and the stop); every non-waiting proof still refuses package activity and nothing that counted before stops counting. (2) A per-process `/proc` read failing with ESRCH is a process that ended, like ENOENT (`comm`, `status`, PackageKit's `maps`, where a missing map counts only with its process directory gone); about one check in a thousand had refused. (3) First lab run on `cbb6e0f27` (Debian 13): an `apt-get install` that took the dpkg locks seven seconds after the press made the recovery kit's promotion checker (`internal/recoveryruntime` `runPromotionChecker`) wait its 60 s and refuse as `runtime_unsupported_protocol`; `update.sh` died before its EXIT trap with the untyped "independent recovery runtime preparation is unconfirmed", so the Agent kept the worker unit failed and the window took the recovery record's bare "failed" for a recovery still to come: locked, no update button (the code keeps the lock in the browser's stored operation; lab run 2 confirmed that a fresh browser session on a server stuck this way is not locked and offers the update, which succeeded; "the same browser stays locked" was not re-checked, the original profile no longer existed). Now the first bounded wait runs before the preparation (`preflight_host_idle_before_recovery_runtime`, typed unchanged stop written before the trap exists), a checker still busy before the promotion intent is `runtime_package_manager_busy` / `runtime_operation_active` and the typed `package_manager_busy` / `recovery_runtime_preflight_failed` unchanged stop (after an intent the existing refusal stays), the Agent clears the unit of the untyped preparation stop, and the window shows that stop as closable with `recovery runtime-status --lang en|tr` and what each of its answers means (the installed version and data unchanged; the kit's own preparation may be partly done); after the window is closed the card says "stopped before changing the installed version" for it and for typed stops whose record kept no cause. Review of the two unreported commits (19 Nov): `fail_update_preflight` writes its own summary only for the first check (an explicit local flag, pinned by a test, instead of "no EXIT trap yet"); the preflight binaries are validated before that check runs one; a retry no longer leaves a `.promote-*` kit copy; the busy checker refusal reads the same by `Error` and `ReasonCode`; one contract keeps the "unconfirmed" line, its Agent and web readers and the recovery tool's typed reports one text; hardening: the Agent's package scan counts a package-manager name only for a process with a root user id (an unreadable owner still counts), so an ordinary account's process named `apt` or `dpkg` no longer holds every update back. The live waiting line was found not observable (the Agent keeps only a failure's last line); not built, listed for alpha.139. Also: the disk-usage worker uses one clock (`usageNow`) for what it stamps and compares and the monotonic clock for its budget (PR #328; five tests failed since the real clock passed their pinned 15 Nov 12:00; no behaviour change on a server); the `cmd/panel` race tests run in 33 shards split by measured time (one shard had reached its 8-minute limit on slow runners with no failing test), and the go job's toolchain contract lists every `cmd/panel` test with go1.26.5 and fails unless each is in exactly one shard (`fix/ci-race-slices`, measured on PR #329, merged here). Open: a package run that starts in the seconds between the wait and the final frozen check still stops the update unchanged; no live "waiting for…" line in the window; which check refused in the alpha.136 lab and the `comm` names on noble not measured. Release sequence 136 → 137; schema stays 079. Lab: finished, two runs. Run 1 (`cbb6e0f27`): Ubuntu first press completed with the daily check started by the update's own reload; 2,000 checks among ending processes never refused; found (3). Run 2 (`e83a0fc41`, 19 Nov, no hard failure): Debian idle update without a wait; a real install 7 s after the press waited about a minute and stopped unchanged (button back, unit not failed), the next press succeeded; the kit checker meeting a busy server, twice: typed stop, nothing left (no `.promote-*`, runtime-status "none"); the unconfirmed stop produced after an intent: window, runtime-status in TR and EN, one retry completed; Ubuntu first press with apt-daily coinciding; an ordinary account's `apt`/`dpkg` did not hold the update (50/50 idle), root's did; a server stuck by the earlier build updated from a fresh browser session and the old failed unit was cleared; the update never proceeded while the dpkg lock was held. Not checked: the waiting lines (kept nowhere), a mailbox create, "the same browser stays locked". Found and carried to alpha.139: release recovery's `runtime_changed` line after it completes the kit switch itself; a browser with an older unclosed notice shows that attempt on the card; the waiting lines kept nowhere. The "preparation unconfirmed" window got its own true opening sentence after run 2 (text only). **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.137.md). | Published |
| 61 | Release review of `v0.1.0-alpha.138`. **Published 2026-11-19 (release commit `edf77685a`; pre-release at 21:27:56Z; portal at about 22:11Z, public check 27/27).** A small release of two jobs (owner, 19 November 2026), two lanes merged with real merge commits onto the published alpha.137: `a139/programs-tab` (PR #330, the release PR) and `a139/mailbox-settings` (PR #332). (1) A domain's programs and AI apps leave the Site section for their own section, Programs, right after Site (ten sections; the tabs' side padding 12 → 10 px so the row fits one line at 1440 px beside the open menu): the "Programs and Python apps" and "AI & automation" cards unchanged, the site's own card first; Site keeps Site type, Applications, PHP settings, Redirects; an Overview tile; every older address (`?tab=programs`, `?tab=ai`, alpha.132–137's `?section=site&part=programs|ai`) opens them in Programs and is rewritten in place (a part named under the section it left is led to its section); the guide (topic `domain.programs`, the AI topic `domain.programs.ai`) and the sentences that named "the Site section" or "the Programs tab" name the Programs section (EN, TR). The section is drawn where something in it can be done: a card when the site already is of its kind, when the domain holds a record of its kind, or when the plan includes it and the site type takes a new one (`NEW_REFUSED_ON`: a program on `node`/`service_app`, an AI app on `node`/`service_app`/`runtime_app`, identical to the server's conditions and read from its source by a test); never for a team member or a DNS-only domain; a Node.js site has none. (2) A program and an AI app no longer take a domain from each other: the server refuses, before anything is recorded, an AI app's install (handler and its transaction; reason `program_created`) and update on a domain with a program record (deployed or only created) or of type `runtime_app`, and a program's deploy while an AI app is installed (`app_installed`); before, either could take the domain from the other and the domain could then not be deleted while the screen, following plan and type, no longer drew the card that removes the rest. The domain list carries `holds_program` / `holds_app` (additive, absent when false and for a team member, one query each for the whole list), and Programs draws the card of anything a domain holds whatever the plan or type say; such a card offers what manages and removes it, a create form only where the plan includes it and the type takes a new one, and on a domain serving the other kind nothing that would publish it again (no deploy, Open, update or install retry). (3) Each mailbox row's More menu starts with "Connection settings…": the panel's window with the user name, IMAP, the POP3 alternative and SMTP with port and security, the row's webmail link, per-value copy and Copy all (plain text in the page's language, never the password), the outgoing sign-in line when the server says so, a blocked line with Copy all off when mail is not installed here, an unknown line and a note in the copied text when the shown name is not confirmed; the mailbox-created notice offers it and notices with an action stay until closed; a read-only team member opens it beside Webmail. (4) `mail/setup` (the Settings tab and the window) names for every domain the mail name its mail programs are told (`mailClientHost`: the server's own mail name, or `mail.<domain>` chosen with a certificate serving mail; carried as `mail_host` in autoconfig); subdomains, domains without a site and domains whose name is in use were told `mail.<domain>`, which this server neither chose nor serves with a matching certificate. Known limits: Node.js run controls stay under Site → Site type; the server's English fallback refusals still say "Programs tab"; a subdomain's mail name on a server without mail says "may not reach"; no automatic-setup hint in the window. Release sequence 137 → 138; schema stays 079. Lab: finished, one run on `7f92ef233` (Debian 13 and Ubuntu 24.04, label build 145), no hard failure: both updated through the panel's own page by themselves; on a deployed program's domain a direct n8n install was refused with `program_created` and its sentence, nothing recorded, the program answering 45 of 45 checks; a created, never-deployed program with the plan's `program_apps` closed was shown with its removal, removed, and its domain deleted; the ten-entry row at 1440 (one line) and 390 (scrolls inside itself, no page scroll); old addresses land on Programs; the mailbox window TR/EN at both widths, Copy all without a password, the new-mailbox button; `mail/setup` names `mail.dr.test` for a subdomain and an ordinary domain, matching the certificate on 993, 995 and 587, IMAP login OK; a domain created and deleted on the pair. Not checked: a domain holding both (no AI app installable on the lab's Debian 13 / Ubuntu 24.04: Node.js 24, Python 3.11–3.12 missing), a Node.js site, the unconfirmed mail-name warning. Fixed after the lab (screen only): a PHP domain holding a created program offered the AI card's Install (refused by `program_created`); the screen's rule now refuses on a record of the other kind as the server does (`newRefused(kind, type, holds)`, checked against the server's two refusals for every type and record), so that card is not drawn, nor a program create beside an app record. The guide's "?" on Programs was seen opening at the chapter's top in a full-page capture; at a normal window height it scrolls to the Programs part (measured, batch 39 `y39guide`). The four styles renamed (owner, 20 Nov 2026): `celik`, `sky` (Sky / Gök), `forest` (Forest / Orman), `amber` (Amber / Kehribar), names from the text catalogue, a stored earlier id read as its new one and written back. Found in the lab, carried to alpha.145: n8n's "cannot be installed yet" line mixes languages and points to an impossible Node.js install; a domain deletion that waits for the backup DNS server first says it stopped; no AI app installable on Debian 13 / Ubuntu 24.04. **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.138.md). | Published |
| 62 | Release review of `v0.1.0-alpha.139`. **Published 2026-11-20 (release commit `f1e35edf3`; pre-release at 02:33:00Z; portal at about 02:36Z, public check 27/27).** A small release of two jobs (the alpha.135 lab), two lanes on the published alpha.138: `a140/host-record-receiver` (PR #334, folded in) and `a140/dnsadd` (the release PR). (1) The remote DNS host-record receiver (`POST /api/v1/dns/remote/receiver/host-record`, the optional authorized record automation of D-022, separate from replication) answers truthfully and in time. In the alpha.135 lab a backup's request was answered CONFLICT for a record that did not exist (the setup snapshot refused the whole infrastructure zone because a customer zone lay under it) and, behind a domain deletion holding the DNS locks ~29 s, "unknown" with nothing in the main server's journal (the sender's 10 s header limit passed; the cancelled request failed its re-authorization and was answered 401 through a path that wrote neither). Now: a host record is refused because of another hosted zone only when that zone answers for the name (`OUTSIDE_ZONE`; `readInfrastructureDNSSnapshotForHost`, exact names); `CONFLICT` means a clash at the name only and zone-state refusals have `REMOTE_DNS_HOST_RECORD_ZONE_REVIEW`; the receiver try-locks its DNS locks for at most 3 s and answers 503 busy with `Retry-After`, uncoded so an alpha.137/138 secondary reads it as unknown and asks again; a credential it cannot read now is busy, not revoked; every answer that applies nothing leaves a journal line and an audit row (`dns.remote.host_record.refused` with its code), including a sender that left. The publish after a write is not cut to fit the sender: a repeat is busy while it runs and `present` after, never a second write. The remote DNS publication receiver waits within the same bound (503 `REMOTE_DNS_BUSY`). The setup secondary reads any 503 as unknown (asked again after two minutes) and shows its own text for ZONE_REVIEW. (2) "Add…" beside "Copy" on webmail's address check on a pair's backup DNS server (the alpha.135 lane re-applied, then changed): busy ends "nothing added" with "Ask again…" (a new request id); no answer within the transport's 10 s is asked again once after a visible 25 s pause and "present" then ends it as added; ZONE_REVIEW names the main server's administrator; CONFLICT's sentence is true for a clash and for an older main server's zone-wide reason; audit `webmail.address.dns_record.busy`; the address card loads only on Roundcube's page (PostgreSQL's component page was over its route budget with it). (3) The setup review's zone-wide overlap rule is unchanged but said as its own cause: plan review blocker `server_setup_infrastructure_dns_zone_overlap`, peer join wait `server_setup_peer_zone_overlap` (they said a record clashes / change the joining server's names). The panel port card no longer names cPanel; three comments no longer name Plesk. Release sequence 138 → 139; schema stays 079. Lab: finished, one run on 20 November 2026 (UTC 19 Nov 23:49 – 20 Nov 00:43; Debian 13 PowerDNS main and Ubuntu 24.04 BIND backup from the alpha.138 state, lab-only label alpha.146 built from `944363ee4`), no hard failure: both updated through the panel's own page by themselves (about 1.5 min each, no failed unit, DNS answers identical before and after); with customer zones under the main domain (the alpha.135 failure) "Add…" for a new name added it, the card turned ready without a refresh, the record answered on both servers, the main server logged and audited `created`; pressed about 3 s into a domain deletion, "Add…" ended busy within about 2 s, nothing written, `REMOTE_DNS_BUSY` logged and audited, and "Ask again…" after the deletion added it (an earlier press 6 s into another deletion waited under 3 s for the locks and was applied, as designed); a name inside a customer zone ended with the outside-zone sentence; a name already pointing elsewhere showed the card's own "points to another server" and no "Add…" (the request sent directly: CONFLICT, record unchanged); a CNAME in the way: the refusal sentence, CONFLICT, unchanged; a name outside the main domain: Copy only; a customer on the backup: no check, no "Add…", the requests 403; the setup plan review showed the zone-overlap sentence (TR, EN), start off, the extension cancelled cleanly; smoke pages and a domain created and deleted on the pair. Not checked: the peer-join overlap sentence (needs a joining server), the legacy-port sentence on screen (both lab servers use 1923; found in both servers' served interface files, EN and TR, no file naming cPanel), the automatic re-ask after 25 s (no request went unanswered). Found and carried to alpha.145 (none security or data loss): Roundcube's log shows English "-- No entries --" on a Turkish page; the Roundcube install refusal names internal roles; the setup summary on a joined pair lists "the joining server has not connected yet"; the busy end keeps the first step's waiting clock; walking setup's steps with unchanged answers writes one `server.setup.draft` row per step. **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.139.md). | Published |
| 63 | Release review of `v0.1.0-alpha.140`. **Published 2026-11-20 (release commit `feef6da42`; pre-release at 12:56:56Z; portal at about 13:00Z, public check 27/27).** A small fix release of four carried items (alpha.138 and alpha.139 labs, carried items 1, 2, 3, 12 and 30 of the former list), two lanes on the published alpha.139: `fix/ai-apps-truthful` (PR #338, folded in with a merge commit) and `fix/db-delete-once` (the release PR, #339). (1) A database deletion drops the database it was asked for, once. Before, every press sent `DROP DATABASE IF EXISTS <name>`; the record stayed listed whenever the records did not follow the drop (a lost answer, users or rights not all removed, records not written), and a database of the same name made meanwhile (by the customer's own user, which keeps its exact-name rights until the deletion finishes; by hand; by a restore or an installer) was dropped by the next press with its content; a domain deletion asked to delete the domain's databases did the same on its retry. Now the deletion reads the database's identity first (PostgreSQL's oid; on this machine's MariaDB the database directory's device, inode, inode generation and birth time; the Agent's new `DatabaseIdentityV1`) and keeps it in a marker of the record (`panel_settings` `database_delete_v1:<id>`) before anything is dropped; `DropDatabaseOnceV1` drops only while the engine shows that identity (dropped, absent, replaced; a drop statement whose client failed is read again). After that, later presses only finish users and records; a database made meanwhile is left with its users ("exists"); without an identity nothing is dropped that cannot be told apart (`DATABASE_DELETE_UNVERIFIED`, the administrator acts on the server). A verified refusal clears the marker, an unknown result keeps it, the records' transaction removes it. No schema change. (2) A domain deletion held for the backup DNS server's zone-list confirmation said "stopped … delete again" while the backup had already confirmed and the armed reconciler published the removal at its next check (51 s in the alpha.138 lab); a ready publisher with the reconciler armed is now the same wait (`dns_peer_catching_up`, `dns_removal_waiting` without a pair), "incomplete" only when nothing publishes it by itself. (3) The busy end of "Add…" shows the first step done ("{server} answered"). (4) AI and automation apps: the generic install request for a component installed by version (Node.js) is refused before anything is queued; the "cannot be installed yet" line is built in the reader's language from structured facts (what the app needs, what this server has, the next step); the administrator's action opens Components → Node.js or Components → Python; an app the server's operating system cannot run is not shown to customers and resellers and cannot be offered. The alpha.138 notes' "AI apps cannot be installed on Debian 13 and Ubuntu 24.04" is corrected in alpha.140's notes. Lab check (one run, 20 November 2026, a Debian 13 PowerDNS main and an Ubuntu 24.04 BIND backup from the alpha.139 state, lab-only label alpha.147 built from `06fcfae31`), no hard failure: both updates through the panel's own page (each waited for the daily package run); plain database deletion on MariaDB and PostgreSQL; a cut answer, then a database of the same name with new rows (made by the customer's own user on Ubuntu 24.04, by hand on Debian 13) survived Delete pressed again in TR and EN on MariaDB (both systems) and PostgreSQL, the page saying why, and Delete finished once it was dropped by hand; the identity was never empty (MariaDB reused the inode number; generation and birth time told them apart; PostgreSQL by oid); every cut answer ended with the drop done and users or rights left; a domain deletion with a MariaDB and a PostgreSQL database; Debian 13 AI apps before install (Turkish lines, the Node.js version list, Open WebUI not offerable and not shown to customers); the generic Node.js install refused, nothing queued; Node.js 24 and n8n through the page (9 min 24 s, about 3 GB, HTTPS, survives a restart); on Ubuntu 24.04 the Python repair (python3-venv, python3.12-venv) and Open WebUI through the page, its first install anywhere (6 min 18 s, folder 8.3 GB, about 2 GB memory at rest; the root file system peaked at 96 % of 23 GB during pip); the busy end of "Add…" at 390 px TR and EN. Not checked: the "waits for the backup DNS server" sentence (both domain deletions finished in 12–14 s because the backup confirmed during the deletion; "stopped … delete again" did not appear either); the customer's "the administrator installs Node.js" line; a program and an AI app on one domain (time). Found and carried to alpha.145 (none security or data loss): no way to stop an AI app's install and no free-disk check before it; Open WebUI "offer it in Catalog management" on Debian 13's Programs section (goes away with Open WebUI's removal: the owner withdrew Open WebUI on 20 November 2026, alpha.141 takes it out of the catalogue); the Python repair's preview names no package; "its users were left as they are" after MariaDB already removed the user; "no database to process" for about 9 s during a domain deletion; the same-named-database state in the red error colour; the latest service operation is an old failed generic Node.js install; the certificate confirmation always says Let's Encrypt. **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.140.md). | Published |
| 64 | Release review of `v0.1.0-alpha.141`. **Published 2026-11-20 (release commit `cccb08fab`; pre-release at 19:46:26Z; portal at about 19:49Z, public check 27/27).** A security release (owner, 20 November 2026: only the administrator has root), three lanes on the published alpha.140: `security/s1-sql-rights` (the release PR, #343), `fix/pg-utf8` (PR #340) and `fix/withdraw-open-webui` (PR #341), folded in with merge commits. (1) SQL that comes from a file (a backup's dump, from this server or from a remote destination the customer controls; the safety copy put back after a failed restore; database, site and WordPress copies; the cPanel import; a customer's import) is loaded with the target database's own account only: on MariaDB by the client in sandbox mode, signed in as the database's own user and run under the site's account (definers written as the loading user; a client without sandbox mode refused, never replaced; a binary-log gate checked before anything is loaded), on PostgreSQL over the protocol as the owner role in one transaction (an administrator role or a role that is not the owner refused); the cPanel import through a temporary account with rights on the new database only, removed afterwards. Before, a restore and a copy ran it as the engine's administrator (`mysql` as root without sandbox mode, `psql` as postgres). The panel sends each database's stored account with a restore and a copy; a missing or refused one is refused before the safety backup (`BACKUP_RESTORE_DATABASE_ACCOUNT`, `BACKUP_RESTORE_CLIENT_UNSAFE`, `BACKUP_RESTORE_NEEDS_ADMINISTRATOR`; remote `DATABASE_ACCOUNT`, `DATABASE_CLIENT_UNSAFE`, `DATABASE_NEEDS_ADMINISTRATOR`). (2) Every PostgreSQL session of the administrator (psql, pg_dump, pg_restore; as postgres or a cluster's owner) starts with search_path `pg_catalog, pg_temp` through one helper; a guard test fails on any other launch. (3) PostgreSQL databases the panel creates are UTF-8 from template0 (builtin C.UTF-8 from 17), clusters it creates are UTF-8, existing clusters are never changed; the database card shows each database's text encoding with one warning and its way out (Copy); a dump's SQL_ASCII client encoding is checked on every load; a new database is closed to other accounts (`ALLOW_CONNECTIONS false`, `REVOKE ALL … FROM PUBLIC`, then open, read back); databases made before stay open to other accounts' sign-in until a later release. (4) Open WebUI is withdrawn from the catalogue (owner, 20 November 2026); an install a domain already holds stays visible, runs and can be removed. Release sequence 140 → 141; schema stays 079. Lab check (one run, 20 November 2026, UTC 15:25 to about 16:55, a Debian 13 PowerDNS main and an Ubuntu 24.04 BIND backup from the alpha.140 state, lab-only label alpha.148 built from `68b8d1d20`), no hard failure: both updates through the panel's own page by themselves (about 2 and 2.5 min, no failed unit, DNS answers identical before and after); on Debian 13 a package changed at the customer's own remote destination (client commands, a grant of every right or the administrator attribute, a line recording who ran it; then SQL only), on MariaDB and PostgreSQL, before-update and fresh: every restore refused, no marker file, no right gained, the other customer's rows unchanged, the safety copy put back; planted PostgreSQL functions and operators with the database's search path pointed at them were not run by the administrator's sessions (Check, Export, card information; every session started with the fixed search path; the owner's own session ran them); a local backup made before the update and a fresh backup restored on both engines with Turkish letters; Copy on both engines (the PostgreSQL copy UTF-8 and open only to its own user); a restore after the password was changed outside the panel refused before anything was written, then restored after New password…; a new PostgreSQL database refused another account's new and old user, its owner connected, a database made before still let the other user in (the known limit); new databases UTF-8 with the Turkish round trip and "Text: UTF-8" on the card; Open WebUI gone from the catalogue and Programs, offer and install refused, nothing queued. Not checked: a PostgreSQL server with SQL_ASCII templates (neither lab server had one: Debian 13's 17, and Ubuntu 24.04's 16 installed in this run through Components on alpha.140's code from PGDG, were UTF-8 C.UTF-8), so the UTF-8 creation there, the card's warning and Copy from SQL_ASCII ran only on private engines; MariaDB on Ubuntu 24.04 with a changed package; site copy, Import, WordPress copy, cPanel import; added users connecting to a closed database; an existing Open WebUI install. Found and carried on: moving a database to another PostgreSQL cluster still runs the customer's functions with the administrator's rights (alpha.143); to alpha.145: a lab run on a SQL_ASCII cluster (first item); the users added to a PostgreSQL database lose their rights on what a restore makes again; MariaDB events are not in backups; from the lab (none security or data loss): a refused changed package reads as a general failure; a remote restore leaves the downloaded package in the local list and blocks a same-named restore; an English technical line under the Turkish password refusal; "what this site's backup will contain could not be read"; removing PostgreSQL took a second press; "no database to process" during a domain deletion again. **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.141.md). | Published |
| 65 | Release review of `v0.1.0-alpha.142`. **Published 2026-11-21 (release commit `7e51e951a`; pre-release at 12:51:06Z; portal at about 12:54Z, public check 27/27).** A security release (owner, 20 November 2026: only the administrator has root; a reseller or a customer never reaches anything of another customer or of the server), two lanes on the published alpha.141: `security/s2-names` (the release PR, #344) and `security/s3-files-mail` (PR #345, folded in with a merge commit). (1) One name rule, in the panel (`cmd/panel/hostname_claim.go`) for every path that gives a subscription a name (create, alias, cPanel import, subscription transfer) and again in the database (migration 080, six triggers): a name equal to, under or above a name of another account or one of the server's own names (infrastructure zones, zones without a domain, panel, machine, nameserver, mail and webmail names, the paired server's names, the main domain) is refused for a customer's or reseller's subscription; an administrator's own subscription may hold it on purpose; an ordinary account gets one answer whoever holds the name (`HOSTNAME_NOT_AVAILABLE`), the administrator the reason; an existing zone is never handed to a customer's domain; transfers whose names the receiver may not hold are refused (`TRANSFER_NAME_OVERLAP`); Add domain reads a named subscription only after the access check. (2) A domain whose derived system account another site or the system has is refused before creation; the Agent answers `site_identity_exists` and proves an account's home before every step keyed by its name (crontab, FTP logins, file access, processes, account; WordPress tools and catalog setup). (3) A Node.js site's port comes from 3001-3999 and is never a port of the panel, its services or the service-app and program range; the Agent refuses such a port again (`APP_PORT_NOT_ALLOWED`). (4) `disable_symlinks if_not_owner` in every block that serves a site's files (an owner's own setting kept); per-site vhosts, includes and PHP-FPM pools 0640 and the hosting base 0711, corrected once with owner-changed modes kept; customer directives may not lift the link rule, list folders, change PHP settings or make nginx read files as root; an FTP login name in use gets one answer. (5) Problems now lists names and Node.js ports an installation already holds that the rule refuses (`name_overlap`, `name_server_reserved`, `node_port_reserved`); nothing existing is changed. Release sequence 141 → 142; schema 079 → 080 (triggers only; a database holding overlaps migrates and keeps working; the release-recovery lab pins 80). Lab check (one run, 21 November 2026, UTC 09:07 to about 10:57, a Debian 13 PowerDNS main and an Ubuntu 24.04 BIND backup from the alpha.141 state, lab-only label alpha.149 built from `9377f1cc8`; two customers of one reseller in separate accounts), no hard failure: before the update (alpha.141's code) the second customer's name under the first customer's domain answered in DNS on both servers and links his scheduled task placed to her files and to a web-group-readable server file were served with their content; both updates through the panel's own page by themselves (about 1.5 and 3 min), schema 79 → 80 applied with that overlap present and the panel listing it (`name_overlap`), no new failed unit, web, mail ports, DNS (identical answers from both), MariaDB and PostgreSQL answering as before, certbot dry runs succeeding; after it no file through a link (every link to her files or the server's file gave his own page, 404 or 403, also inside a protected folder and through a site folder replaced by a link; an error page pointing at her file refused when saved; a link to his own file still served; the Logs screen's sentence in TR and EN), no name (under, equal to and above her domains and the server's names, as domain and as alias: the same sentence naming nobody, nothing created, no DNS answer changed; the overlap deleted through the page and its Problems now line gone), no scheduled task or FTP login through a shared system account (refused before anything was made; her accounts, crontabs and FTP logins unchanged and signing in; two long names leading to one account the same; a taken FTP login name answered without saying who), no server port (a new Node.js site got 3001; 8306, 11334, 3306, a program's port, 34000 and another site's port refused with `APP_PORT_NOT_ALLOWED`, vhosts unchanged); per-site vhosts and pools 0640 and the hosting base 0711 on both, an owner-changed mode kept, the other customer's site account unable to list the hosting base or read her files; a domain created, aliased and deleted by the administrator; smoke pages. Off the page's path: the port refusals and the administrator's placing of a name into another account through the API; planted files, the owner-changed mode, certbot registration with the lab CA and two `reset-failed` calls as root. Not checked: an existing Node.js site on a server port after the update and a link in a Node.js public folder (alpha.141 already refused making such a site, so the state could not be prepared); the on-screen refusal of a customer's directive (no directives box offered to the lab's customers; tests only); webmail and the database web tool after the update (not opened); names tried by a customer on the second server (no account there). Found, planned for alpha.143 (none security or data loss): a customer domain under one of the server's names cannot get subdomains (the neutral refusal) and is listed in Problems now as meeting the server's names (the administrator can add the subdomain in the administrator's own account meanwhile); the administrator's refusal names the server's name instead of the holding account's nearer name; a Node.js site whose application failed is not deleted and stays "waiting for deletion" (way out: `systemctl reset-failed celikapp-<id>.service` as root, then Delete again; whether earlier releases behave the same was not established); the agent's journal says "0 kept" although an owner-changed mode was kept. **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.142.md). | Published |
| 66 | Release review of `v0.1.0-alpha.143`. **Published 2026-11-22 (release commit `462c854fb`; pre-release at 07:21:01Z; portal at about 07:24Z, public check 27/27).** A security release (owner, 20 November 2026: only the administrator has root; a reseller or a customer never reaches anything of another customer or of the server), three lanes on the published alpha.142, folded into the release branch `release/v0.1.0-alpha.143`: `security/s3b-mail-signing` (PR #346, its three commits; corrected after the independent review in `fix/a143-mail`), `security/s1b-pg-leftovers` (no pull request; its own change as one commit; its cluster move taken out and its closing of older databases corrected after the independent review in `fix/a143-pg`) and `fix/a143-lab-corrections` (PR #350, squashed). (1) Outgoing mail is signed only for the sender's own domain: `SenderMacro {auth_authen}` in `opendkim.conf` ties the signing key to the mailbox login (submission requires a login, which is the mailbox's full address); mail made on the server without a login (panel notices, root's scheduled jobs, out-of-office replies; only root and vmail may hand mail over so) is signed by its `From:` as before, and signing is not shown as in place while `authorized_submit_users` is not `root, vmail`; an out-of-office reply answers only from the mailbox's own address or a forwarder to it from the same account's domains (checked by the panel and the Agent; earlier replies lose a foreign address at the first start, said once in the reply's window and audited); the smtpd on port 25 gets `main.cf`'s milter list without OpenDKIM, recomputed at every start (the owner's filters stay; kept and named while `main.cf`'s list uses variables) and removed at the next start or mail wiring after OpenDKIM is no longer set up, so OpenDKIM no longer checks arriving signatures there; an out-of-office reply is checked again inside every operation that changes who holds a name or where an address delivers, and one that cannot be rewritten is turned off or named in Problems now; a new `opendkim.conf` is checked with `opendkim -n` first and put back if OpenDKIM does not run with it, its restart is recorded as owed before the file is put in place and made at the next start after an interruption, Postfix writes are undone in reverse order on failure, settings that were at their defaults removed again; every path that changes signing records its state (an early return is unknown, never an earlier "in place"); an owner-edited `opendkim.conf`, `main.cf` milter list or port-25 milter setting is kept (CelikPanel's text beside it as `opendkim.conf.celikpanel-pending`) and named in Problems now (`mail_signing`, one sentence per state with the owner's concrete step); a build without `SenderMacro` (Arch Linux's package) keeps the earlier configuration, says so and is never advised the option. (2) The cluster move's owner-rights load was taken out after the independent review: a move behaves as in alpha.142 and still runs customers' database code with the administrator's rights (security series item 6, its acceptance list open). (3) PostgreSQL databases made before alpha.141 are closed to other accounts: by the panel itself (`PostgreSQLPublicAccessScanV1/CloseV1/UndoV1`, build-gated; after the start's quiet minutes, a verified update and a quiet server, then hourly) only with untouched default rights, no unrecorded role with any footprint inside (owners and rights of every object kind, column rights, per-database settings, policy roles, user mappings, publications, subscriptions), every recorded user's role present, no monitoring or replication role on the cluster, and after a day's watch (the first round at least 24 hours and at least 24 rounds after it began; a change starts it again; a role outside the records seen connected once ends it); a close bounds itself inside the engine (lock 30 s, statement 60 s) and the Agent ends a client after 3 minutes; an unknown or lost answer keeps the record, sends nothing again and is settled from the engine's state only after the Agent confirms nothing of that close still runs, a failed close is shown with its reason and not retried every hour, closes of one database are serialised (one lock per database); the administrator's sessions pin PostgreSQL's defaults against the owner's database settings; a database unread for more than three rounds is listed in Problems now (`postgresql_databases_unreadable`); every other one listed in Problems now (`postgresql_databases_open`) and on the PostgreSQL page with what was found and one confirmed close; every close with an exact undo (panel and plain SQL); a database an administrator opened again stays on the page as that choice, out of Problems now, never closed by itself; one scan session per cluster, the page reads the last scan; MariaDB unchanged; registered servers on other machines untouched. (4) The alpha.142 lab's four findings: a customer whose domain lies under a server name or an administrator-held name can add subdomains and aliases inside it again (panel `checkHostnameClaim`, the transfer check and migration 081; everything else stays refused; such names are still listed in Problems now, an open question to the owner); the administrator is told the nearest holder; `RemoveAppUnit` runs `systemctl reset-failed` for the exact unit, so a Node.js site whose application failed is deleted in one press; the one-time mode correction names and counts every kept owner mode. Release sequence 142 → 143; schema 080 → 081 (triggers only; the release-recovery lab pins 81). Lab check (two runs on a Debian 13 PowerDNS main and an Ubuntu 24.04 BIND backup, each from the alpha.142 state and updated through the panel's own page; two customers of one reseller in separate accounts), no hard failure in either: the first run (21 November 2026 UTC 22:30 to 22 November about 01:40, lab-only label alpha.150 built from `c012e3eac`, the code after the first fix round) found four display and wording defects (a round's own close not shown without Read again, an undo's written-out default called "changed outside CelikPanel", a failed close's sentence saying "nothing was changed" and "not known" at once with English on the Turkish page, the reply window's plural for one address) and one state that did not clear (an owner's signing file with `SenderMacro {auth_authen}` stayed named in Problems now); the second fix round corrected them, and the second run (22 November 2026 UTC 03:38 to about 05:24, lab-only label alpha.151 built from `1d3d8801a`, the final code) found all five corrected. Final run: both updates by themselves (about 3 min each), schema 80 → 81 with the six triggers, services and DNS answering from both, no new failed unit. Before the update (alpha.142's code, first run) the second customer's login with the first customer's `From:` was signed `d=` her domain and verified, his site's mail to 127.0.0.1:25 was signed for her domain, and his reply with her address was accepted and signed as her. After it: that login signed for his own domain only; port 25 without a login unsigned on loopback and the public address; the foreign reply address removed at the first start (journal and audit `mail.autoresponder.addresses_removed`), said once in the singular, saving it again refused without naming whose (TR, EN); legitimate mail signed and verified; a forwarded forged message got no added signature (first run); removing a forwarder and deleting a domain a reply names rewrote the reply in the same request, and with Dovecot stopped the reply was turned off and said so; the owner's `opendkim.conf` kept byte for byte with the pending text beside it and one `mail_signing` line, which went by itself (and the pending file with it) once the owner added `SenderMacro {auth_authen}`, his file staying his also when a new domain got its key (alpha.142's code had replaced it on that path); an open `authorized_submit_users` and a held port 8891 each named; port 25 followed an owner's filter (first run). PostgreSQL: the watch shown with its dates (first run); nothing closed during the day of watching, during which another account still connected; an unrecorded role seen connected ended the watch and was named (first run); with the watch record set back a day (the one stated write per run) the next hourly round closed the database, another account refused, its own users in, the page showing the close with Undo without Read again, Undo giving the earlier rights back (not called changed outside CelikPanel) and the next round not closing it again; a close while the owner held the database's row answered in about 31 s "nothing was changed" (lock timeout), no client left, not sent again; a failed close says why in the page's language with the server's quoted message; the owner's database settings (read-only, role, lock_timeout 0) did not get in the way; a deleted database's record went with it; a database made after the update closed from the start (first run). Corrections: a subdomain inside one's own domain under the server zone answered from both servers (first run); the other customer refused with the same sentence for the server zone, a name under it, the panel and mail names and a name under an alias; the administrator told the nearest holder (first run, API); a Node.js site whose application failed deleted in one press. Off the page's path: owner-style changes to the mail server's and OpenDKIM's files, a hand-placed restart marker (first run), stopping and starting Dovecot and OpenDKIM, a dummy listener on 8891, a mail script planted in the second customer's site, outside test mail, certbot registered with the lab CA, the database administrator's steps that put databases into the pre-alpha.141 state (default ACL, a reporting role with a column right, a recorded user's role dropped), the owner's database settings and held transaction, panel restarts to bring an hourly round forward, one write per run to the lab panel's database that set a watch record back by a day, the administrator's placement through the API. Not checked: webmail and the database web tools (no webmail address, tools not installed; carried from alpha.142, open); a subscription transfer with a reply naming its domain (request and approval only; tests); a login whose domain has no key (every domain gets one); a panel notice's signature (no way to send one found; tests); backup and restore of a database with the owner's settings (time); ending the client right after a close's commit (engine tests); the Agent stopped at the first start with a foreign reply (needed a second write); the kept-mode journal line (the one-time correction had already run); a healthy Node.js site created and deleted (time); PostgreSQL other than 17; SQL_ASCII templates; the cluster move (not in this release). Found, planned for alpha.144 (none security or data loss): an alias inside a customer's own domain got no DNS record on the lab pair (earlier releases not established); an administrator leaving the PostgreSQL page during a close makes its answer "lost" although the close finished ("sent, not yet confirmed", not sent again, never shown closed without Undo); a failed close's window keeps "working on the server" with a red mark and gives only a general reason in the page's language; one alias certificate refusal in English on the Turkish page; the English Problems now line says "1 PostgreSQL databases"; older than alpha.143 (alpha.142's code, first run, not retried): leaving the page while a mailbox is created can leave it on the server without a panel row, and creating it again answers with an internal error (way out: remove it on the server or use another name). **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.143.md). | Published |
| 67 | Release review of `v0.1.0-alpha.144`. **Published 2026-11-22 (release commit `99e65fc3d`; pre-release at 22:55:55Z; portal at about 22:59Z, public check 27/27).** A small release (owner, 22 November 2026: no risky change pushed to his servers; the sandbox slices R1, R2a and R2b, PRs #348, #349 and #353, wait for his approval and are not in it), one lane on the published alpha.143: `fix/a144-lab-corrections` (PR #355, the release PR), corrected after an independent read-only review. (1) Security: webmail's own address (`celikpanel-webmail-origin-<host>.conf`, root Roundcube's `public_html`, since alpha.110) gave out every non-PHP file of a plugin's folder (a plugin's `config.inc.php.bak`, a filled-in `config.inc.php.dist`, `.sql`, `.log`, `.ini`, `.yml`, `composer.json`) and ran every plugin's PHP file directly; Roundcube's `program/include` and `program/localization` were not reachable. Now PHP runs only for `= /index.php`; under `/plugins/`, `/skins/` and `/program/` only the static types Roundcube's pages load (and `.html` under `/skins/`) are served; dot-files and backup, dump, log and settings names are refused everywhere; everything else answers 404. The Agent rewrites CelikPanel's earlier form once at its first start, before RPC serving (write → `nginx -t` → reload, the earlier file put back byte for byte on failure); an owner-edited file is kept with `<file>.celikpanel-pending` beside it; a kept file or a rewrite put back (the file nginx's test named) is a Problems now line (`webmail_address_kept`, `webmail_address_refused`, read through `Agent.WebmailAddressFormsV1`) that goes by itself. The Unix-socket webmail server is not reachable from the network and is unchanged. (2) The alpha.143 lab's six findings: mailbox creation, the out-of-office save and the administrator's PostgreSQL close, undo and Read again are operation-step routes of the request-identity guard (D-029; detached, to their own limit, once per identity; the stored digest leaves the password out), so leaving the page no longer leaves a mailbox without its row or a close recorded as lost; the Agent's "already exists" answer is `MAIL_ACCOUNT_ON_SERVER_ONLY` (409): a customer is told to ask the administrator, the administrator may adopt (`POST …/mail/accounts/adopt`, administrator only; `Agent.MailboxOnServerV1`, build-gated and read-only, reads the two lines under the mail lock and counts the messages in the folder) only a mailbox in CelikPanel's own form that holds no mail, looking for an existing row again under the mail lock, always replacing its password through the password step (`MAIL_ACCOUNT_ADOPT_REFUSED`: `gone`, `incomplete`, `elsewhere`, `mail_found`, `folder_unknown`; audit `mail.account.adopt`); a failed close's window ends on "Not done — nothing was changed" and its reason names the kind of cause (`in_use`, `timeout`, `connection`, `rights`, `missing`, `refused`, matched on the server's English message) before the quoted message; the alias and certificate refusals are coded with EN/TR texts, statuses unchanged (`ALIAS_INVALID`, `ALIAS_CONFLICT`, `ALIAS_NOT_FOUND`, `ALIAS_CERTIFICATE_REISSUE_FAILED`, `ALIAS_CERTIFICATE_NOT_COVERING`, `HSTS_REMOVAL_BLOCKED`, `SSL_NO_ACTIVE_CERTIFICATE`); one database is said in the singular in Problems now and the alert mail. (3) Traffic logs: the root Agent made `/var/log/celikpanel` 0700 or 0750 under `UMask=0027`, so nginx's workers (`www-data`, outside group `celikpanel`) could not reopen their logs after each nightly rotation (one `[emerg] … Permission denied` per worker and log) and kept writing into the rotated `.log.1` until the next reload: traffic under-counted. A one-time correction at the Agent's start (receipt `log-root-modes-v2.done`) makes the folder 0711 (from 0700) or 0751 (from 0750) and its `traffic` folder 0710 owned by root and the web server's group (from 0755), so only the web server's workers pass and no site account can open another site's traffic log (programs that still run as the web server's shared account — Node.js sites not yet moved into their own account, the distribution's default PHP pool where it is on — can read them: time and byte counts, no addresses, as they already read every site's served files); traffic logs readable by others go to 0640, a site's first log is made 0640 before the web server opens it, and the rotation file (managed text, an owner-edited one kept) makes each new log 0640 for the web server's account; the web server's account is looked up only to make the folder or a first log, and a failed lookup leaves a site's traffic setting as it was; the certificate tool's folder stays 0700; any other mode (with its owner and group), a `traffic` folder at 0710 whose group is neither the web server's nor root's or celikpanel's, a link or another owner is kept and named in the journal; new installations make the log folder 0711 and the traffic folder 0710 with that group. No reload is made: from the first night after the update the workers reopen by path. (4) New, small: an alias inside a zone this server keeps for the same account (the longest top-level domain of the owner's subscriptions, DNS local) gets the site's A/AAAA in that zone, published with it (the secondary by the zone's transfer), before issuance when a certificate is reissued and withdrawn if the alias is not added; only what CelikPanel added is noted (`panel_settings` `alias_dns_v1:<alias>`, same transaction) and removed, also when the domain is deleted whatever its own DNS mode and after a subscription transfer, while the zone belongs now to the account of the alias's domain now (in another account's zone nothing is removed, the note is cleared and the Panel's log names the record); a waiting zone whose DNS mode cannot be read keeps its mark for the next round; a name with any address record CelikPanel did not add answers `kept` and nothing is written; a publication that does not finish marks the zone waiting, the hourly round publishes it, the alias row says so and a domain deletion never stops on it. No release before published DNS for an alias; an alias that is a zone of its own gets none (owner's decision); aliases made before get their record when added again. Release sequence 143 → 144; schema stays 081 (no migration). Lab check (one run, 22 November 2026 UTC 19:02 to about 20:30, a Debian 13 PowerDNS main and an Ubuntu 24.04 BIND backup, both from the alpha.143 state updated through the panel's own page to `6ed1f94a0` under the lab-only label alpha.152; the first run with a webmail address, given through the page before the update): no hard failure. Both updates by themselves (about 1.5 min each), no schema step, no new failed unit, one panel and one agent each; on the main server nginx reloaded once and a site and webmail answered every second throughout; the backup server not reloaded. Before the update (alpha.143's code) the address gave out a planted `plugins/archive/config.inc.php.bak` and text file with their content and `composer.json`, and handed `plugins/archive/archive.php` to PHP-FPM; after it the journal said "rewritten in the current form", those, `config.inc.php.dist`, `composer.json`, `.sql`, `.log` and `.md` answer 404, `.htaccess`, `.env` and `.git/config` 403, while `app.min.js`, style sheets, images, `blank.tiff`, a skin's page and `index.php` answer 200; webmail walked through in a browser as a customer (sign in, list, a message with a PDF and a text attachment both downloaded, the editor, a setting saved and read back, the archive plugin's settings, contacts) with 0 responses ≥ 400, 0 failed requests and 0 console errors; an owner-edited address file kept byte for byte with `.celikpanel-pending` beside it and one `webmail_address_kept` line (TR, EN) that went by itself once the owner moved the text over it and reloaded nginx; with another `conf.d` file broken the earlier file was put back byte for byte, sites and webmail kept answering, and the `webmail_address_refused` line named that file. Mail: a mailbox created and an out-of-office reply saved with the page left at once have their rows (the mailbox signs in); `MAIL_ACCOUNT_ON_SERVER_ONLY` said plainly to a customer (TR, EN); the administrator's adoption set a new password (the new one signs in, the old one is refused); a mailbox holding a message refused (`mail_found`), its password not replaced and its message kept; adoption through another account's domain answers 404, another domain's address 400. Aliases: answered from both servers at the first look and NXDOMAIN on both after removal; a name with the customer's own A record kept (nothing added, no note) and said so; invalid and duplicate names refused in Turkish; with the backup unreachable the alias was marked waiting and published about 15 s after it came back. PostgreSQL: a close with the page left showed its real result; a close held by the owner's lock with the page left before the Agent answered showed "not closed … nothing changed" with the kind of cause and the server's message, not sent again; Undo through the page gave the rights back; a failed close (a recorded role dropped) ended on "Not done — nothing was changed", kind `missing`, server message quoted (TR, EN). Traffic logs: `/var/log/celikpanel` 0750 → 0751, `traffic` 0755 → 0710 root:www-data, certbot 0700 kept, one journal block, receipt `log-root-modes-v2.done`, the rotation file rewritten once to `create 0640 www-data www-data`; on the backup a `traffic` folder at 0710 with a group the lab set by hand kept and named; a new site's first log 0640 www-data; another site's account refused reading the log and listing the folder before and after a forced rotation; after it no new `[emerg]` line and new requests in the new file. Where the lab left the page's path: planted files in the webmail tree, the owner-style edits of the address file and of another nginx file with Agent restarts, one write with the panel stopped that removed two mailboxes' panel rows (two page-leaving tries on alpha.143's code had not reproduced the gap), the database administrator's step (old-state rights, a recorded role dropped) and the owner's lock, the hand-set folder group, the forced rotation, the backup made unreachable, test messages handed over on the server, the two cross-account adoption refusals through the API. Not checked: the singular Problems now line (watched databases do not count as open; test only), Undo and Read again with the page left, the traffic figure after the rotation, a domain deleted with the backup unreachable, alias removal after a subscription transfer (request-and-approval flow), an alias with a certificate and the TR certificate and HSTS refusals, the Logs page, webmail on the backup, the database web tools, PostgreSQL other than 17 or with non-English messages, SQL_ASCII templates. Found, none security or data loss, planned for alpha.145: webmail cannot send (Roundcube's `smtp_host` `localhost:587` without `tls://`, while submission offers AUTH only after STARTTLS; the same text in alpha.143; since which release not established); an alias row kept "waiting to be published" until the hourly round (about 29 min) after the record was published, while the zone's notice said to make the change again; a failed close's window keeps its in-progress title above "Not completed". Open: PostgreSQL failure kinds matched on English message text (SQLSTATE later); the other handlers that still pass the browser's request into an Agent change (listed in PR #355, "6c"); the first night after the update still runs on the old file descriptors; the Unix-socket webmail server keeps its earlier locations. **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.144.md). | Published |
| 68 | Release review of `v0.1.0-alpha.145`. **Published 2026-11-23 (release commit `2584a566e`; pre-release at 08:56:20Z; portal at about 09:00Z, public check 27/27).** A small release (owner, 23 November 2026: "the product must have no known security hole", "the first beta as soon as possible"; the customer-separation slices R1, R2a, R2b, PRs #348, #349 and #353, are required before the first beta and go out one by one as their own releases; they are not in this one), one lane on the published alpha.144: `fix/a145-webmail-send` (PR #357, the release PR), corrected after two independent read-only reviews (the second ran the new local-door file on a real nginx). (1) Security: webmail's local door (`/run/celikpanel-webmail.sock`, which nginx makes 0666 under `/run`, so every account of the server could connect; not the network) gave out every file under Roundcube's `public_html` (the linked `plugins`/`skins` and `program/`: leftover copies of plugin settings, dot-files, `composer.json`, SQL files) and ran any `.php` there, since alpha.13 (alpha.1–12 on 127.0.0.1); now a closed list: `= /webmail/`, `= /webmail/index.php` (the only PHP), style sheets under `/webmail/skins/`, CelikPanel's PHP check; everything else 404. The callers (the Panel's readiness check, the Agent's PHP-tool proof: the check, the page and its style sheet) need only those. Corrected at the agent's first start through `applyWebmailNginxMutation` (`nginx -t`, one reload, the earlier file put back on failure, the start goes on); an owner-edited file kept with `.celikpanel-pending` beside it and one Problems now line (the address kinds with no address). (2) Webmail can send: Roundcube 1.6 starts STARTTLS only for a `tls://` host (`rcube_smtp.php` 97–99, 163–171, 196) while the panel wrote `localhost:587` and submission requires encryption (since alpha.1: never worked). Now `tls://127.0.0.1:587` with `smtp_conn_options` keyed to 127.0.0.1 only (chain and name not checked there; any other host keeps the full check). The earlier text is rewritten at the first start (mode, owner, `des_key` kept); an owner-edited configuration kept with `config.inc.php.celikpanel-pending` and one Problems now line `webmail_cannot_send` (the two lines literally; CelikPanel's own text that cannot be rewritten: the cause and a restart, never a hand edit); the Webmail profile is not complete while it cannot send. (3) An alias's wait ends when its zone's held or pending publication completes; the zone's notice says the records are published by themselves; a PostgreSQL close's window title says the outcome. No schema change (stays 81); additive fields only. Lab check: one run, 23 November 2026, no hard failure (see the alpha.145 block). Open: the Webmail card still offers Repair while it cannot send; the "cannot send" reading skips an owner's own certificate options and `/* */` comments; an owner's own block proxying to the socket gets only the sign-in page and style sheets; going back to alpha.144 treats both new texts as owner-edited. **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.145.md). | Published |
| 69 | Release review of `v0.1.0-alpha.146`. **Published 2026-11-23 (release commit `8917ed407`; pre-release at 13:27:13Z; portal at about 13:31Z, public check 27/27).** The new public website as its own small release (owner, 23 November 2026: the datasheet design approved, "yayınla"; a bug-report section where fixed problems show as fixed; a changelog by version), one lane on the published alpha.145: `site/datasheet` (PR #359, the release PR), after an independent truth review of every statement on the site. The site's generator (`site/`, Go, no PHP) writes the pages into `download-portal/`: home (a specification list beside a real screen), install, systems, licence, releases, the changelog by version from alpha.141 (`site/changelog/<version>.json`) and known problems (`site/problems.json`, cases CP-2026-1 to 17 in our own words, their state and the release that fixed them, how to report a problem); every number cites a repository line with a quoted phrase the tests check. Nothing in the panel's or the agent's code changes; outside the site only the portal's build, publication and outside check (`deploy/build-download-portal.sh`, `promote-download-portal.py`, `verify-download-portal-public.py`), their contract tests and the version pins differ. No schema change (stays 81). **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.146.md). | Published |
| 70 | Release review of `v0.1.0-alpha.147`. **Published 2026-11-24 (release commit `eef8fe894`; pre-release at 04:31:04Z; portal at about 04:35Z, public check 27/27).** Customer separation R1 with two other parts merged into its release PR (PR #348, branch `security/s4-r1-side-doors`): PR #358, forward compatibility for the site slices, and PR #366, the stuck-operation fix, on the published alpha.146. R1: the database tools and webmail under their own system accounts and PHP-FPM pools (webmail's tree closed to every site account by one access-control-list entry), `at` closed to site accounts, crontab lines made outside the panel shown and refused for edit until kept, the distribution's unused `www` pool switched off with the owner's undo respected; after four independent reviews and four fix rounds. PR #366: the running panel settles an interrupted operation's row itself, the renewal rule counts from the last answered renewal and governs standalone changes. PR #358: the release to come back to from the per-site-limits release. No schema change (stays 81). Lab run finished on 24 November 2026 with no hard failure (what was checked and what was not: the release notes). **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.147.md). | Published |
| 71 | Release review of `v0.1.0-alpha.148`. **Published 2026-11-25 (release commit `0c07d0281`; pre-release at 21:34:14Z; portal at about 21:38Z, public check 27/27).** Customer separation R2a (PR #349, branch `security/s4-r2a-site-slice`) on the published alpha.147: a site's programs (uploaded programs, Python apps, the Node.js application, service apps and their steps; not its PHP-FPM pool or scheduled tasks) run in the site's own systemd slice `celiksite_<id>.slice` with memory, process and processor limits for all of them together (plan keys `site.*`, a host-bound memory default fixed at the first start, a reseller bounded by the server's default); running programs join at the administrator's move (one restart each, with a journal that finishes or puts back an interrupted move); a limit lowered below use is saved only with the list of sites it stops; the card says "in force" only from the kernel's own values; optional time and temporary-file limits for database users (`db.*`), which in this release reach a site's MariaDB users that exist when the limit is set and not the PostgreSQL users of sites; the mail-block helper's place order is the one main carries since alpha.147. After three independent reviews and three fix rounds. Not inside a site's limits: its PHP (R3), its scheduled tasks and lingering user managers (R2b). Second part, merged into the release PR: security lane A1, sign-in cookies (PR #368, branch `security/signin-cookies`, after two independent reviews and two fix rounds): the sign-in cookies under `__Host-` names over HTTPS, so a website on another host name under the same domain can no longer set, shadow or replace them; a cookie name sent twice refused (a cookie another website set for the whole domain stays in the browser, ignored by the panel); a signed-in browser's `/api/` request from another site refused (fetch metadata); "Log in as" followed by "Sign out", or a "Log in as" session ending any other way, leaves no operator sign-in in the browser; the `/dbtool/` proxy passes on none of the panel's cookies or `Authorization` and lets no tool set or clear them; an administrator's pre-update session carried over once on the update page's own `/api/` requests within 24 hours, everyone else signs in once. No schema change (stays 81; one `panel_settings` row). Lab run finished on 25 November 2026 (label 156, head `83d6e043c`, Debian 13 and Ubuntu 24.04): both updates ended by themselves with the administrator signed in and nothing of a customer restarted; the limits held against a customer's own program, also with the panel stopped and after a reboot; the move, the owner's by-hand commands and the sign-in cookie fixes worked; the notes say only what the lab confirmed or the code makes certain (what was not checked and the known limits: the release notes). Work that follows: the database limits for the PostgreSQL users of sites and for users created after a plan's limit was set; the move saying truthfully when a program is not running after it was put back; the card's reasons in the page's language; the sign-in reason for pages that were open during an update. **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.148.md). | Published |
| 72 | Release review of `v0.1.0-alpha.149`. **Published 2026-11-26 (release commit `c04064161`; pre-release at 14:21:27Z; portal at about 14:26Z, public check 27/27).** A fix round on the published alpha.148 (no new feature), three lanes joined with merge commits in the release PR `release/v0.1.0-alpha.149`: PR #372 (`fix/a149-agent-wait`), PR #371 (`fix/a149-limits`) and PR #370 (`fix/a149-db-limits`), each after independent reviews and fix rounds. (1) Security, an older finding: no agent call changes a database account the panel names, nor uses a database's owner as owner and recipient of objects, unless the agent finds it an ordinary account (no superuser, CREATEROLE, CREATEDB, REPLICATION, BYPASSRLS, no `pg_*` or privileged membership on PostgreSQL; no global privilege, role, PROXY or right on `mysql` on MariaDB), read first and again in the write's transaction or compound statement; `celikpanel_admin` the one owner exception while unprivileged; system databases never dropped, emptied, loaded into, granted, opened or closed; a MariaDB database never made beside a same-named account on another host; refusals as codes (`DATABASE_ACCOUNT_REFUSED`) worded in TR and EN; a local MySQL in MariaDB's place answered `unsupported_engine`; an added PostgreSQL user owning objects in a database `celikpanel_admin` owns is not removed (`owns_objects`, no REASSIGN to the panel's account). A real boundary on PostgreSQL 16+, a guard against mistakes on MariaDB and PostgreSQL 15 or older. (2) The plan's database limits reach every database-user creating path and, through `SetPostgreSQLRoleLimitsV1` (as the PostgreSQL superuser, only recorded ordinary site roles with no membership, four bounded settings), the PostgreSQL users of sites; the owner's values kept by the panel's record (the PostgreSQL connection limit included; a limit earlier releases wrote follows the next change); outcomes by reason in Problems now (kind 47, `db_limits_unapplied_v1`) with Apply again and an hourly bounded run. (3) Per-site limits after alpha.148's lab: a verified put-back; the agent's start bounded (at most four systemd calls, 15 s) and never waiting for a program; read-only settling of kept records under the slice lock; one deadline per press; Start of a stopped program inside its slice; the Ubuntu 24.04 peak; the unapplied line by reason; no update during a move and no move during an update. (4) The five agent-start waits of the update and its recovery about a minute. Release sequence 148 → 149; schema stays 81 (no migration). Lab run finished on 26 November 2026 (labels 158 to 160, head `578b98e6f`, Debian 13 and Ubuntu 24.04): both updates ended by themselves with the administrator signed in, also with the agent held back 20 s at its start, and nothing of a customer restarted; a failed update returned to alpha.148 by itself on both; an agent held back 70 s was stopped safely and the owner's recovery command finished the update; the refusals on MariaDB 11.8/10.11 and PostgreSQL 16/17, the limits on PostgreSQL users with the owner's values kept, the refused removal of an added user owning objects, a stopped program started inside its slice and the move's truthful answer worked (what was not checked and the known limits, among them a server restart during an update on a server not restarted since its firewall rules were first saved: the release notes). **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.149.md). | Published |
| 73 | Release review of `v0.1.0-alpha.150`. **Published 2026-11-28 (release commit `147d8971f`; pre-release at 22:00:02Z; portal at about 22:04Z, public check 27/27).** A security release with corrections on the published alpha.149, joined in the release PR #376 (`release/v0.1.0-alpha.150`): PR #374 (`fix/a150-reboot-finalize`) and PR #353 (`security/s4-r2b-tasks`) with merge commits, then the automatic move (D-048) on the joined branch, each after independent reviews and fix rounds. (1) Security, customer separation R2b: a site's scheduled tasks as native `celikcron-<id>-<n>` timers in the site's slice under the SMTP block, moved under the one move record (version 3) with a journaled put-back and undo; `/etc/cron.allow`, the polkit lingering rule and `user@<uid>.service` masks close a site account's own crontab, lingering and SFTP service manager; the owner's own files kept (D-022). (2) Every site inside its limits by itself after the update (owner, 27 November 2026, D-048): a panel worker, tasks then programs, one site at a time, once per site per version, gated by the agent's refusal while a release-transaction marker exists; a failed site is one Problems now line with Try again; the buttons removed. (3) The update, its pending completion and its pending return finish after a restart of the server (`service-states.boot-id`; the firewall restore of a real boot accepted, nothing else). (4) Corrections of the update page, a refusal's heading, a database deletion's answer and the move's word. Release sequence 149 → 150; schema stays 81 (no migration). Lab run finished on 28 November 2026 (labels 161 to 174, the last at head `262bae383`, Debian 13 and Ubuntu 24.04, both started from alpha.149 with sites whose programs and scheduled tasks ran outside their limits): the updates took about one to one and a half minutes and restarted no site's program; the moves began about five minutes after the updated panel had started, one site at a time about 20 s apart, each running program restarted once and back within seconds, and a second update moved nothing; an update pressed during a move gave its reason within a second; scheduled tasks ran every minute across the updates, with the agent stopped for more than an hour and with the panel and its agent stopped, none missed and none run twice; a failed update returned by itself about 80 to 90 s after the press, a killed updater about half a minute after it was killed (what was not checked and the known limits: the release notes). **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.150.md). | Published |
| 74 | Release review of `v0.1.0-alpha.151`. **Published 2026-11-29 (release commit `361442b77`; pre-release at 09:37:01Z; portal at about 09:41Z, public check 27/27).** An outage and security correction with two corrections of the update page on the published alpha.150, in the release PR #379 from `release/v0.1.0-alpha.151` joining PR #378 (`fix/a151-boot-cycle`) with a merge commit, after its independent review and fix round. (1) The remote database filter's guard timer (alpha.129 to alpha.150) kept its default dependencies and closed a boot ordering cycle on cloud images with cloud-init on systemd-networkd (alpha.150 lab): the server stayed "starting" or the filter's own start was left out (ports unfiltered up to 30 s); the timer now has `DefaultDependencies=no`, and the Agent replaces CelikPanel's earlier text by itself once the update can no longer return (one file, one `daemon-reload`, nothing restarted), keeps trying while it cannot and tells the administrator; an owner's changed or masked timer is kept (D-022) with one line saying what to add. (2) On a half-started server the update check and start answer `PANEL_UPDATE_HOST_STARTING` with the deleted unit and the command. (3) The update page ends on a returned update (lab D13); a returned request is no longer rewritten as succeeded (lab D14). Release sequence 150 → 151; schema stays 81 (no migration). The owner's way out on a server already half-started is confirmed by the lab on Debian 13 (on Ubuntu 24.04 no restart stayed "starting"). Open: the proposal about abandoning an update on a half-started server (the owner's decision). Lab run finished on 29 November 2026 (about 05:45 to 07:35 UTC, Debian 13 and Ubuntu 24.04; what was checked, what was not and the known limits: the release notes' "Checked in the lab" and "Known limits"). **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.151.md). | Published |
| 75 | Release review of `v0.1.0-alpha.152`. **Published 2026-11-30 (release commit `09874d636`; pre-release at 19:01:08Z; portal at about 19:04Z, public check 27/27).** A security release on the published alpha.151, in the release PR #382 from `release/v0.1.0-alpha.152` joining PR #381 (`security/s1-signin-proof`, security lane A2, slice S1) with a merge commit, after its independent review and fix round. The panel hands every new sign-in a second value, the sign-in proof (`X-CelikPanel-Session-Proof`, an HMAC of the session token under a key derived from `secret.key`; nothing stored, nothing new to back up), only where a new session token goes into the cookie; "Log in as" and Return only to a request that carried its session's proof. The page keeps it in its origin's storage and sends it with its `/api/` requests; `requireAuth` checks it when present, before anything writes: a cookie a website or service on the panel's exact host name planted or replaced is refused (401 `SIGNIN_PROOF_MISMATCH` / `SIGNIN_PROOF_MISSING`, nothing written), with one 24-hour exception for sessions from before the update planted into a browser whose page holds no proof. A request without the header still passes (the proof is not yet required), so a cookie such a service read still works: that host name should serve the panel alone. A sign-in whose answer arrives without the header keeps working as before, with a notice. Release sequence 151 → 152; schema stays 81 (no migration; one settings row `auth.signin_proof_since`). Lab check (one run, 30 November 2026 UTC about 15:50 to 17:10, a Debian 13 and an Ubuntu 24.04 lab server, both from the alpha.151 state updated through the panel's own page): no hard failure. Both updates by themselves (94 s and 102 s; a second update between two builds of this release 74 s and 76 s), nobody signed out, the settings row written once at the real start; after a sign-in every request of the page carried the header (85 of 85, 58 of 58); a customer's cookie planted into the signed-in administrator's browser refused on both (reason and host name shown, nothing done or recorded in the customer's account, one sign-in back); refused requests wrote nothing (a control request without the header did); the 24-hour exception produced once and a header-removing proxy tried (sign-in at the first try, that browser protected only as before), both as the notes say; a cookie the lab website read worked without the header, "Log in as" and Return handing it no proof; "Log in as" from a reseller's sign-in older than the update refused with nothing created; two-step changes, a password change, cleared site data, a private window, two tabs and two browsers as described; an update made to fail returned to alpha.151 by itself without the settings row. Not checked: another panel port (the lab pair is linked), a browser's own storage-blocking mode, the page's one retry and the sign-out exemption's idle clock (tests only), browsers other than Chromium. Found, none security or data loss in this release, in the notes' known limits: the notice about a removed header does not show on every sign-in page; a "Log in as" started on a page from before the update asks for one sign-in at its reload with words that do not fit; a cookie flood asks for a sign-in without naming the cause; a browser with site data blocked altogether does not open the panel (already so in alpha.151). **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.152.md). | Published |
| 76 | Release review of `v0.1.0-alpha.153`. **Published 2026-12-01 (release commit `24ecc8b9b`, the tagged commit: the release PR was merged as `9928b2873` (#385) and the tagged commit adds a test-only fix (#389) after the first main run failed on a race between tests; pre-release at 07:14:53Z; portal at about 07:18Z, public check 27/27).** A security release on the published alpha.152, in the release PR #385 from `release/v0.1.0-alpha.153` joining PR #383 (`security/b1-dbtools-port`, security lane A2, slice B1) with a merge commit, after its independent reviews and two fix rounds. phpMyAdmin and phpPgAdmin open on their own door, port 1924 of the panel's host name (a second listener of the panel process, after the startup gate; a bind failure never stops the panel and is shown with one action); entered with a one-time pass (60 s, single use, bound to the panel session, account, tool and host name); every tool request admitted again through the shared admission `admitSessionCookie` (unchanged on the panel's port), from the redemption's client address; no cookie crosses the door (the tools' cookies in a jar per panel session and tool, in memory); a change (`POST`) or a page the person opened moves the idle clock, and phpMyAdmin's own `POST` requests count too (the notes' known limits). No tool content on the panel's origin (`/dbtool/` redirects to Databases; the tools had never rendered there). Port 1924 refused where a port is newly chosen; a Node.js site that holds it keeps it and everything it had; the panel itself, a site or another program on 1924 keeps the tools closed with a Problems now line naming who acts. A firewall step lets TCP 1924 in once per installation, at least three minutes after the start, only when nothing else differs from CelikPanel's rules (`dbtools.firewall_opened`); otherwise Open the port. Release sequence 152 → 153; schema stays 81 (no migration; one settings row). Still open: the sign-in proof is not required (a read panel cookie is the whole session and a pass), the tools' local server reachable by every local account, 1 MiB uploads, same-site navigation into a tool; that host name should serve the panel alone. Lab check: finished on 1 December 2026 (two runs; no hard failure; what was checked and what was not: the release notes). **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.153.md). | Published |
| 77 | Release review of `v0.1.0-alpha.154`. **Published 2026-12-01 (release commit `4e106d35c`; pre-release at 21:10:58Z; portal at about 21:15Z, public check 27/27).** A security release on the published alpha.153, in the release PR #391 from `release/v0.1.0-alpha.154` joining PR #386 (the sign-in proof required) and PR #388 (CelikPanel's own MariaDB connection) with merge commits. The sign-in proof of alpha.152 is required (`proofRequired = true` in `cmd/panel/signin_proof.go`): every request the panel's port admits with the session cookie, the start-up recovery view included, must carry its session's proof; a request without the header counts as `absent` and is refused 401 (`SIGNIN_PROOF_MISMATCH`, `SIGNIN_FROM_BEFORE_UPDATE`, `SIGNIN_PROOF_MISSING`) before anything is written; only `POST /api/v1/auth/logout` passes without it and is not use; API tokens and the remote DNS machine requests are unchanged; the tools' door on 1924 needs a pass minted by an `/api/` request with the proof, and the panel cookie alone opens nothing there. The transition reads `auth.signin_proof_since` (no new row): from alpha.152 or alpha.153 nothing is asked; on a direct update from an earlier release only the process whose start inserted that row carries the administrator sessions that existed then, for one hour of its monotonic clock, not for "Log in as"; everyone else signs in once. The page ends a session whose proof does not get through, in either direction, and keeps the reason on every load until a sign-in works (no loop); scripts that sign in with a password must send the proof from the sign-in's answer. CelikPanel's own MariaDB account connects through the local socket (`host="localhost"`, `protocol=socket`), so it matches with MariaDB's host name lookup off, where since alpha.130 every panel action in MariaDB failed as "did not answer"; other records keep TCP; ERROR 1130 is `DATABASE_ENGINE_HOST_REFUSED` (409); nothing in MariaDB is written or restarted. The boot path's gzip ceiling goes from 111 to 112 KiB (measured 111.03). Release sequence 153 → 154; schema stays 81 (no migration, no new settings row). Still open: a service on the panel's host name can sign the person out, make the next request refused, reach an open tool from the person's own network address, and use a carried administrator cookie alone for the hour after a direct update from before alpha.152; that host name should serve the panel alone. Lab check: finished on 1 December 2026 (one run; no hard failure; what was checked and what was not: the release notes). **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.154.md). | Published |
| 78 | Release review of `v0.1.0-alpha.155`. **Published 2026-12-02 (release commit `1eddcbeeb`; pre-release at 16:29:34Z; portal at about 16:33Z, public check 27/27).** A security release on the published alpha.154, in the release PR #396 from `release/v0.1.0-alpha.155` joining PR #392 (the database tools' door: what counts as use, and its words) and PR #395 (readers of a site whose PHP runs in a PHP service of its own) with merge commits. On port 1924 no request a tool sends counts as use of the panel session: use is a navigation the person started (`Sec-Fetch-User: ?1`) or the door's activity report (`POST /.celikpanel/activity`, same admission as a tool request, `Sec-Fetch-Site: same-origin`, 10 a minute per tools session), which a constant script the door adds to a tool's HTML documents (before `</head>` within the first 256 KiB, found as the HTML tokenizer reads the bytes; at most 32 documents at once, 4 per client address) sends after the person's own event at most once a minute; use is recorded only after every check passed. An open phpMyAdmin window no longer keeps the panel session alive past the idle setting. A closed tool window names its one cause (recorded for 24 hours, at most 2000, told only to the bound client address; a tools cookie names its panel process, so a restart is told); the door checks the client address right after the host name. A tool's removal closes its windows with the door's page from right before the Agent's call (all three callers); a body above the tools' web server's limit gets the door's page for a document, with no limit of the door's own; the tools status says `opening` / `not_let_in` for every role. The panel and the Agent read and accept a site whose PHP runs in `celikphp-<id>.service` (`/etc/celikpanel-php/<id>.conf`, `/run/celikphp/<id>/php.sock`): served, shown, every write and the deletion refused (`SITE_PHP_OWN_SERVICE`) while that service is there, the deletion and this release's shared pool once it is gone; the security emergency stops and does not mask such units; a later release's move record is kept byte for byte; nothing in this release writes that form. Release sequence 154 → 155; schema stays 81 (no migration, no new settings row). The first-load path is unchanged (357.78 KiB raw). Still open: a script on a tool's page, or a service on the panel's host name with both cookies from the person's own network address, can keep that panel session alive while a tool is open; a page the door does not tag counts less; a browser without fetch metadata is signed out while it works in a tool; that host name should serve the panel alone. Lab check: finished on 2 December 2026 (one run; the release notes' "Checked in the lab"); what it met is in the notes' known limits. **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.155.md). | Published |
| 79 | Release review of `v0.1.0-alpha.156`. **Published 2026-12-03 (release commit `f8cd228ce`; pre-release at 00:26:43Z; portal at about 00:30Z, public check 27/27).** A security release on the published alpha.155, in the release PR #400 from `release/v0.1.0-alpha.156` carrying PR #393 (`security/c2-dbtools-upstream-key`, security lane A2) with a merge commit. The database tools' local nginx server (`127.0.0.1:8306`, `/etc/nginx/conf.d/celikpanel-dbtools.conf`) answers only requests that carry the panel's key (`X-CelikPanel-Tools`; 32 random bytes in `/etc/celikpanel/dbtools-upstream.key`, 0640 root:celikpanel, a new key whenever a form that does not check it becomes the keyed form): a server-level `if` refuses everything else with 403 before any location, so a site's program, a PHP site, a scheduled task or any other local account reaches no PHP of the tools. The keyed form is 0600 root, sets the header's FastCGI parameter empty, marks its answers (`X-CelikPanel-Tools-Keyed`) and adds `client_max_body_size 8m` and `fastcgi_read_timeout 300s` only where `nginx -T` shows no inherited value. Only the side doors job (three minutes after a start, when quiet, never inside an update) and the administrator's Try again turn CelikPanel's own earlier forms into it (`nginx -T`, write, read-back, `nginx -t`, one graceful reload, the tools must answer; any refusal puts the previous file back); a current file counts only when nginx refuses a keyless request. A tools' file that is not exactly one of CelikPanel's own forms is the owner's (`owner_config`): never written, never keyed. The panel's door sends the key only after the refusal text and while answers carry the mark, connects only to a root listener (checked in the dial before every new connection, `internal/loopbackowner`), and strips every `X-CelikPanel-*` header both ways. Five Problems now lines (`dbtools_server_*`) name who acts, each with Try again. Release sequence 155 → 156; schema stays 81 (no migration, no new settings row). The first-load path is unchanged (357.78 KiB raw, 111.03 KiB gzip). Still open: a process of the web server's account can talk FastCGI to the tools' PHP sockets directly; while nginx is stopped another account can take port 8306 (it receives nothing from the panel); before the step has run after a start the local server answers every account as before; the residuals of alpha.153 to alpha.155 on the panel's host name stay; that host name should serve the panel alone. Lab check: finished on 2 December 2026 (two runs; the release notes' "Checked in the lab"); what it met is in the notes' known limits. **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.156.md). | Published |
| 80 | Release review of `v0.1.0-alpha.157`. **Published 2026-12-04 (release commit `0c491324d`; pre-release at 12:02:09Z; portal at about 12:06Z, public check 27/27).** A security release on the published alpha.156, in the release PR #404 from `release/v0.1.0-alpha.157` carrying PR #397 and, inside it, PR #398, with a merge commit (the merged tree equals PR #397's head). Every PHP site created after the update (a domain added with the PHP type, an import, a change of the hosting type to PHP) runs its PHP in `celikphp-<id>.service` as the site's account inside `celiksite_<id>.slice` and the site sandbox (other sites' files, PHP sockets and the system bus hidden, no listening, no port 25), with its settings in `/etc/celikpanel-php/<id>.conf` (root and the site's group, 0640); a root step publishes the master's own socket as `/run/celikphp/<id>/php.sock` and refuses anything else; every change of such a site reloads only its own service; Apply enables, starts and checks it; an owner's changed file is kept, an owner's drop-ins are never touched and named when the limits cannot be confirmed with them; the security emergency disables and stops these services before masking the shared one, keeps them stopped across a reboot and refuses a switch to a version it holds; the owner's links are recorded and put back, except a link in another version's own `.wants` folder. Four Problems now lines (`site_php_stopped`, `site_php_socket_unsafe`, `site_php_owner_file`, `site_php_socket_earlier`) and the `site_down` cause `own_php_stopped` name who acts. For such a site the catalogue installers and the WordPress tools run as `celiktool-<id>` steps inside the same limits; for every site an installer's e-mail and database user go on standard input and the dump loader starts with `--local-infile=0`. PHP sites that exist before the update are not moved. The mail rule (`inet celikpanel_egress`): a site's programs, tasks, applications and new PHP services may reach other servers' ports 465 and 587; port 25 is refused at every address; this server's own 465 and 587 stay refused unless they are CelikPanel's own unchanged submission service. The first start after the update refreshes existing sandbox helper copies, writes the mail table once (one `daemon-reload`, one `nft -f`) and restarts nothing. Release sequence 156 → 157; schema stays 81 (no migration, no new settings row). The first-load path: 357.82 KiB raw, 111.04 KiB gzip. Still open: PHP sites that exist before the update keep their PHP outside their limits; a new PHP site's PHP still reaches the server's loopback services and outside addresses; an interrupted version change can leave the page's version different from the running one; the residuals of alpha.153 to alpha.156 stay. Lab check: finished on 4 December 2026 (three runs; the release notes' "Checked in the lab"); what it met is in the notes' known limits. **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.157.md). | Published |
| 81 | Release review of `v0.1.0-alpha.158`. **Published 2026-12-05 (release commit `6136ab5ec`; pre-release at 12:57:22Z; portal at about 13:02Z, public check 27/27).** A security release on the published alpha.157, in the release PR #409 from `release/v0.1.0-alpha.158` carrying PR #403 (`security/pg-peer-name-collision`) with a merge commit that joins it with `main` (`postgresql_role_account` moves to Problems order 77) and PR #411 (`security/pg-move-closed`) with a merge commit. PostgreSQL's local `peer` rule lets a system account sign in as the role of the same name without a password; a site's account (its domain with `.` and `-` as `_`, cut at 32 characters) could be another customer's database user or `celikpanel_admin`. A new site whose account is a recorded PostgreSQL user of this server or a role of any cluster here (`Agent.PostgreSQLRoleNamesV1`, read only) is refused before anything is made, by the panel and again by the Agent under `accountRoleNamesMu`; unreadable roles refuse it with "try again"; customers and resellers read the one name rule's ordinary answer, the administrator the reason and one action. `celikpanel_admin` is kept from every site whether PostgreSQL is installed or not, and while such a system account exists CelikPanel's PostgreSQL account is neither made nor changed. A new database user named like any system account is refused. The copy of a PostgreSQL database to another cluster, which read and loaded the database with the rights of PostgreSQL's administrator, is closed: the PostgreSQL card shows one line instead (`pgc.move.closed`), the panel answers 409 `PG_COPY_CLOSED` before a service mutation and before the Agent is asked (audited), the Agent `COPY_CLOSED` before any step; a move made earlier keeps its actions, and the checks before a switch and before its source is removed read only the write counters and a catalogue list of tables (no row count; a write mark of zeros proves nothing). Problems now (at the panel's start and hourly, read only) lists existing pairs in three kinds; the two critical ones raise an alert. Existing pairs are not renamed. Release sequence 157 → 158; schema stays 81 (no migration, no new settings row). The first-load path: 357.82 KiB raw, 111.05 KiB gzip. Still open: moving a database to another cluster with its owners' rights is not built (security series item 6; the server's administrator moves a database on the server); the comparison before a switch or a source's removal does not see a change the write counters do not count; only `/etc/passwd` accounts are compared; a role only in the write-ahead log of an uncleanly stopped cluster is missed; `pg_ident.conf` is not read; the residuals of alpha.153 to alpha.157 stay. Lab check: finished on 5 December 2026 (one run; the release notes' "Checked in the lab"); what it met is in the notes' known limits. **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.158.md). | Published |
| 82 | Release review of `v0.1.0-alpha.159`. **Published 2026-12-05 (release commit `dfa9bd5da`; pre-release at 22:27:51Z; portal at about 22:32Z, public check 27/27).** A clarity release on the published alpha.158, in the release PR #417 from `release/v0.1.0-alpha.159` carrying PR #412 (`ui/clear-connection-details`), PR #413 (`ui/programs-plain-words`) and PR #416 (`ui/a159-corrections`) with merge commits, and four corrections on the branch. A site's FTP, SFTP and SSH part begins with one Connection details block (`ConnectionDetails`), also while access is closed and for a reader who cannot change it: the state, the user name, the password's state (never a value), SFTP's and FTP's server and port, the start folder and the closed `/` above it, each with Copy; where FTP is not installed no FTP way is offered; the change list is plain sentences from the Agent's kind and action (the target for the administrator only); the same block opens a database's card. The Programs tab, the file manager, `docs/RUNTIME-APPS` and the Agent's entry-check words say SFTP (or SSH) into `app/bin` (`app/src`) next to `public_html`, show the SFTP folder `/<domain id>/app/bin` with Copy, name mode 755 or 750, the runtimes that compile while they run (`--jitless` or a Node.js site) and setting a database up; host paths and unit names are the administrator's. The file manager names `public_html` and its 10 MB limit; a larger file is refused by the web before it is sent and by the Panel with 413 `FILE_TOO_LARGE` before the Agent is asked. The Environment window has compact rows and "Paste several"; an active program that does not listen yet within `runtimeAppStartTimeout` (2 minutes) is `starting` (the Agent's `active_for_ms`; a read starts nothing); the outside-connections part says why it could not be read and recovers by itself; the PostgreSQL clusters view writes empty lists as `[]` (gob carries no empty list) and the web reads missing or null lists as empty. No protection or right changes. Release sequence 158 → 159; schema stays 81 (no migration, no new settings row). The first-load path: 357.83 KiB raw, 111.06 KiB gzip. Still open: a program that compiles code while it runs needs `--jitless` inside the program kind's protection; the file manager takes one file of at most 10 MB and unpacks no archive; the residuals of alpha.153 to alpha.158 stay. Lab check: finished on 5 December 2026 (one run, and a second look after the last corrections; the release notes' "Checked in the lab"). **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.159.md). | Published |
| 83 | Release review of `v0.1.0-alpha.160`. **Published 2026-12-06 (release commit `db4fc5ea6`; pre-release at 08:58:45Z; portal at about 09:05Z, public check 27/27).** A release on the published alpha.159, in the release PR #421 from `release/v0.1.0-alpha.160` carrying PR #414 (`feature/program-jit`, D-049) with a merge commit. An uploaded program has the setting "This program compiles code while it runs (Node.js, Java and similar)" (`runtime_apps.jit`, program kind only, off by default, applied only by a Deploy): its unit is then rendered without `MemoryDenyWriteExecute=yes` (a comment and a marker line instead) and proved against that record (`no`, or an owner's own `yes`); everything else of the sandbox stays and its generation stays 3. The permission `program_jit` ("Uploaded programs that compile code while they run") is inserted by migration 082 into every explicit rights set that holds `program_apps` (Unlimited sets take it by themselves); plans and resellers only narrow; an administrator is not limited by plans. Create and Settings refuse turning it on without it (`jit_create_not_granted`, `jit_settings_not_granted`); a right closed later refuses only Deploy (`jit_not_granted`, grantor named) at validate and immediately before the render, also on resume; a gate read failure is `gate_unread`; the Settings write is conditional (`settings_changed`). The status read reports the loaded value and the unit file's line, so the card tells a pending Deploy from the owner's own drop-in. The risk summary gains `jit_memory`, and `own_port`, `inside_services`, `other_listen` replace `loopback_port` and `other_ports`, worded as enforced; every offer of uploaded programs and Python apps is stale once (`offer_stale`), an alpha.159 source-build offer keeps its box ticked; the card keeps Start, Stop and Restart open except for a hold, a suspension and an unaccepted reduced level, and names the closed kind and who acts. Release sequence 159 → 160; schema 81 → 82 (migration 082, additive). The first-load path: 357.97 KiB raw, 111.10 KiB gzip. Still open: no administrator's list of programs with the setting on; the server's English start-failure line in the Turkish card; creating a program makes no `app/bin`; a resume refused after the Agent wrote the unit leaves it for Start; the older deploy gate's read failure reads `agent_unreachable`; a program reaches services on 127.0.0.1 and local sockets; the residuals of alpha.153 to alpha.159 stay. Lab check: finished on 6 December 2026 (one run on a build before the last two correction rounds, then a short check of the final build; the release notes' "Checked in the lab"); what it met is in the notes' known limits. **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.160.md). | Published |
| 84 | Release review of `v0.1.0-alpha.161`. **Published 2026-12-06 (release commit `1f10dea94`; pre-release at 19:28:13Z; portal at about 19:32Z, public check 27/27).** A security release on the published alpha.160, in the release PR #424 from `release/v0.1.0-alpha.161` carrying PR #420 (`security/arch-pg-local-auth`) and PR #423 (`fix/store-clarity`) with merge commits (both joined without a conflict; both change `web/scripts/check-bundle-budget.mjs`, different parts' ceilings, and each side's figure stands), and D-051. On Arch Linux, a PostgreSQL cluster CelikPanel makes is initialised with `peer` on the socket and `scram-sha-256` on loopback; a cluster still on initdb's unconfigured `pg_hba.conf` is changed once by the side doors step (about 3 minutes after the Panel starts, never under the service-mutation lock): `local all postgres peer` first, `scram-sha-256` (`md5` while older passwords exist) on `local all all` and loopback, `peer` on local replication, through the configuration editor (backup beside the file, PostgreSQL asked, reload, never a restart), recorded in `pg-local-auth.json`. A read-only preflight waits for roles without a usable password, programs seen over the socket (named, remembered, "Make the change now"), a local record whose password does not match PostgreSQL's verifier or that signs in as the administrator over the socket, and CelikPanel's own account (opened only when the change is about to run); an owner's file, an owner's undo and an administrator role not named `postgres` are left to the server's administrator with one remedy the Access rules editor accepts. MariaDB on Arch Linux: `--skip-test-db`, and the anonymous first-run accounts and `PUBLIC` grants on `test` and `test\_%` removed where exactly as written. Other package families run nothing. D-051: Arch Linux is experimental; release candidates are tried on Debian and Ubuntu; the site's systems table, the installer on Arch Linux, the panel's system description and the setup wizard's PowerDNS line say so. PR #423: the administrator's Store asks for the existing conditional component check itself and an unknown state is never "not supported"; Catalog management names the reduced protection once, in words; the Python reason is a code worded in the reader's language; a kind not offered on the server is refused with `NOT_OFFERED` reason `server` and no action; the Programs tab clears by itself; every Programs action runs in the locked progress window and a failure is one box, worded by its code, saying what visitors get (view fields computed on read, nothing stored). The risk summary's digest does not change. Release sequence 160 → 161; schema stays 82 (no migration, no new settings row). The first-load path: 358.12 KiB raw, 111.17 KiB gzip (ceiling not raised); the `dbConfig` words' ceiling was raised in PR #420 from 25 / 6.75 to 27.75 / 7.25 KiB, and the Turkish `runtimeApps` words' ceiling in PR #423 from 55 / 14.25 to 55.75 / 14.375 KiB. Still open: after a failed deploy again the new program keeps answering visitors; Problems now does not carry the PostgreSQL sign-in states; the Turkish Activity page shows these lines' details in English; the roles seen over the socket survive an Agent restart only in its record; the last round's corrections are proven by tests only; `md5` is not tightened later; the passwords CelikPanel keeps for database users are not compared before the change; a record written as a socket folder is not checked; the residuals of alpha.153 to alpha.160 stay. Lab check: the Arch Linux lab on 6 December 2026 ran on the head before the last small round (the release notes' "Checked in the lab"); the short check of the final build ran on Debian and Ubuntu on 6 December 2026 with no hard failure. **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.161.md). | Published |
| 85 | Release review of `v0.1.0-alpha.162`. **Published 2026-12-10 (release commit `89c6173da`; pre-release at 20:42:22Z; portal at about 20:45Z, public check 27/27).** A security release on the published alpha.161, in the release PR #430 from `release/v0.1.0-alpha.162` carrying PR #401 (`sandbox/r4a-reach-table`) with a merge commit (no conflict; the merged tree is PR #401's head tree). One native nftables table, `inet celikpanel_reach`, keyed on the site accounts' uids (`meta skuid`), covers every process of a site's account; at this server's own addresses a site reaches only DNS at the resolvers `/etc/resolv.conf` names (UDP only where the product's DNS server holds TCP 53), 80/443, the database ports, the mail sign-in ports (a fifth new connection at once is reset), its own programs' ports and the owner's entries; the fixed closed list and everything else is refused at once, the cloud metadata addresses too, and the port guard drops a SYN-ACK from a port that is not the site's own. `reach.nft` is D-031 managed; the owner's `/etc/celikpanel-reach/allow.nft` is created once (0600) and never rewritten, and its exact entries open of the closed ports only 22, 6379 and 11211, to one account; `celikpanel-reach.service` loads at boot without the panel, its guard (every 30 s) loads it again after a flush; the owner's "off" (disabled, masked, unit removed) is respected and Turn on again undoes it. The first load is the panel's step four minutes after its start, never inside an update; entries are written before a program starts and right after a new site's account exists. Problems now has a line for every state and for each site and port refused, with no command built from what a site did. The server's English for a Node.js site's environment refusals and AI apps' failures goes to the administrator only. The risk summary's words change; its digest does not. Release sequence 161 → 162; schema stays 82 (no migration, no new settings row). The first-load path: 358.30 KiB raw, 111.26 KiB gzip (ceiling not raised); no existing screen part's ceiling raised (six new parts). Still open: on Ubuntu 24.04 a site can hold a free port of a service while it restarts; a proxy-type site whose target is a host name is outside the table; Unix sockets; the shared PHP service keeps the distribution's capabilities; DNS over TCP where the resolver is the product's DNS server; slow mailbox password tries; a lowered local port range until the next write; a failed first load waits for Try again; the lab's imprecise lines; account names of other sites; the residuals of alpha.153 to alpha.161 stay. Lab check: one run on Debian 13 and Ubuntu 24.04 on 9 December 2026 on the head before the last round (going back to alpha.161 not run); the short check of the final build ran on Debian and Ubuntu on 10 December 2026 with no hard failure. **No P0 item is closed or advanced.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.162.md). | Published |
| 86 | Release review of `v0.1.0-alpha.163`. **Published 2026-12-11 (release commit `d53ecde7d`; pre-release at 10:47:57Z; portal at about 10:51Z, public check 27/27).** A security release on the published alpha.162, in the release PR #434 from `release/v0.1.0-alpha.163` carrying PR #426 (`dbmanager/s1-agent`), PR #429 (`security/vpn-forward-filter`, carrying PR #428, `security/backup-destination-addresses`) and PR #432 (`sandbox/address-block-without-bpf-framework`) with merge commits; the Go conflicts were joined keeping both sides (Problems now order: `site_address_block` 102, the five VPN filter kinds 103–107; both start calls, the reach step first; the step policy count 53), and one joining commit makes the database tool's metadata block follow the program kind's own condition. One not-public address list, `internal/netguard`, is read by the proxy target check, remote backups and the VPN filter. The VPN: a native `PreUp` line in `wg0.conf` (marker `celikpanel-vpn-filter-v1`) loads three chains in `inet celikpanel_vpn` before the interface exists; a device's traffic goes only to public addresses of other machines out of the masquerade interface (device to device, IPv6, TCP 25 and the not-public list dropped), and a new flow to `wg0` from any account but root is dropped; on an earlier-form server the panel's step (about three minutes after the start, 12 attempts, background lease) adds the chains live in one nft transaction and then writes the line, never taking the interface down; an owner's changed configuration or table is left alone and named with the line to add, a removed line is never put back; the answer is in the existing settings row `vpn_forward_filter_v1`. Remote backups: a reseller's or customer's destination is reached only at a public address of another machine, judged on test and save and again in the S3 and SFTP dial; one saved earlier is refused at its next run before any connection (a refused scheduled run removes its local copy; a refused restore leaves the site); the administrator's destinations are unchanged; the technical detail is the administrator's. The metadata block: `IPAddressDeny=` for the metadata addresses wherever `AddressBlockEnforced` (unified cgroup hierarchy, no resolver inside the refused addresses), on site programs, Python apps, service apps, Node.js sites, a site's own PHP service, tasks and tool steps; the side doors step adds or takes it out in place in CelikPanel's unchanged units, restarts nothing and renders tasks once again (systemd reads its files again for the units and for each site with scheduled tasks); the resolver and container notes close nothing. The database tool's first part (D-050): the Agent renders, seals, reads back, prepares and stops the tool's units; its build carries no program (`DBM_NOT_CARRIED`; alpha.168 is the first release that carries it); the return's `rollback.sh` stops the tool's units. The risk summary's digest does not change. Release sequence 162 → 163; schema stays 82 (no migration, no new settings row). The first-load path: 358.30 KiB raw, 111.25 KiB gzip (ceiling not raised); no existing screen part's ceiling raised (three new parts). Still open: Ubuntu 22.04 and Debian 12 not measured; the shared PHP service, commands run as a site's account, SSH and SFTP sessions and tasks of sites not yet inside their limits carry no metadata line; a kernel without the cgroup socket filter is not detected; the VPN's and the backup destinations' documented limits; the database tool's open real-system items, its port 25 gate and its outbound connections where PostgreSQL's address rules are not proven; the residuals of alpha.153 to alpha.162 stay. Lab check: the database tool's part on Debian 13 and Ubuntu 24.04 on 10 December 2026 with no hard failure; the final build was checked on Debian 13 and Ubuntu 24.04 on 11 December 2026, updated from the Updates screen, with no visitor, session or service affected; what it met is in the notes' known limits. **No P0 item is closed or advanced.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.163.md). | Published |
| 87 | Release review of `v0.1.0-alpha.164`. **Published 2026-12-11 (release commit `9109f95fa`; pre-release at 17:54:47Z; portal at about 17:58Z, public check 27/27).** A small release on the published alpha.163, in the release PR #436 from `fix/dns-check-address-and-tasks`. The check after a DNS change asked the first global address in text order; on a server where PowerDNS answers DNS and the panel's VPN was set up afterwards that was the VPN's address, and every change on the server was held. One choice (`cmd/agent/dns_authority_address.go`) now serves every caller (the standalone checks, BIND and PowerDNS deletion, the pair's local proof address, also used by the PowerDNS catalog identity) and startup recovery: the first of the server's global addresses, in the existing order, where `named` or `pdns_server` is bound on port 53 for both UDP and TCP (exact or wildcard), read from the listening sockets, never by a query; other sockets on port 53 are skipped, an unreadable row of the DNS service is an error, loopback, link-local and unspecified addresses are never asked, and the proofs are as strict as before. With no such address the PowerDNS V3 and BIND zone syncs refuse before any change with the new reason `dns_not_listening` (an unmet prerequisite, nothing held, worded in EN and TR). A server already held under alpha.163 cannot start the update while held; the notes give its owner four short commands. Scheduled tasks: an `@` time and an empty or blank command are refused with 400 and a plain sentence (`CRON_SCHEDULE_UNSUPPORTED`, `CRON_COMMAND_EMPTY`), in the panel and in the agent from one rule in `internal/sitecron`; nothing is saved; lines already in a task file are not changed (an empty one stays listed among the lines that do not run, the others keep running). My account: a customer's or reseller's line about the remote API being off only with an active token; the words unchanged. The risk summary's digest does not change. Release sequence 163 → 164; schema stays 82 (no migration, no new settings row). The first-load path: 358.30 KiB raw, 111.26 KiB gzip (ceiling not raised). Still open: the helper's own `dns_not_listening` refusal and a change held on this build released at the helper's start are proven by tests only; a held server cannot start the update while held; an owner's `@reboot` line is listed as a task not scheduled yet; the Ubuntu 24.04 unit held by a removed `IPAddressDeny=` line (alpha.163's known limit) is not changed; the residuals of alpha.153 to alpha.163 stay. Lab check: the final build on Debian 13 with PowerDNS and Ubuntu 24.04 with BIND on 11 December 2026, both with the VPN set up after the DNS service and updated from alpha.163, with no hard failure; a return to alpha.163 after a completed update and Arch Linux not tried (the release notes' "Checked in the lab"). **No P0 item is closed or advanced.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.164.md). | Published |
| 88 | Release review of `v0.1.0-alpha.165`. **Published 2026-12-12 (release commit `c363fddcd`; pre-release at 06:26:11Z; portal at about 06:29Z, public check 27/27).** A security correction on the published alpha.164, shipped alone, in the release PR #439 from `security/vpn-rules-guard`. A restart, reload or stop of `nftables.service`, or `nft flush ruleset`, cleared the table `inet celikpanel_vpn` while `wg0` stayed up with its peers, and nothing put it back until the VPN was restarted. A guard of the VPN's own, `/usr/local/libexec/celikpanel-vpn-guard` (sh) with `celikpanel-vpn-guard.service` and `celikpanel-vpn-guard.timer` (20 s after boot, then every 30 s), written by the Agent as sealed managed files owned by root, works without the panel: while `wg0` is up and not changing, the limit's three chains are put back only when all of them are gone, by the script's own copy of CelikPanel's `PreUp` filter line and only while the configuration's `[Interface]` section holds that line byte for byte; the masquerade rule only right after the limit was put back and read back, or while still owed beside a loaded limit; without the limit's line nothing is put back; a partial change is left; every put-back and each change of finding is written once in the journal; nothing read from the file is evaluated and the file is never written. The filter step after every panel start (usually within about ten minutes) and the end of a VPN setup put the guard in place once; a guard file the owner changed or removed, and a timer the owner turned off, are left as they are; removing the WireGuard component removes the guard's unchanged files. Problems now words the "rules are not loaded" line by the guard's state, read through the new read-only `Agent.VPNRulesGuardV1` (on, could not, left, not in place, placing, off, removed, changed, record lost), and looks again within two minutes while the line stands; no button. Release sequence 164 → 165; schema stays 82 (no migration). Still open: a window of up to about 30 seconds (plus a few seconds) after a clearing; where the owner removed or changed the limit's line, a clearing leaves the devices without the limit (and without the internet) until the VPN is restarted, and Problems now shows no line for it; firewalld, ufw, `netfilter-persistent` and an nftables reinstall not checked; the alert e-mails' texts not seen on a real system; the residuals of alpha.153 to alpha.164 stay. Lab check: an earlier build on Debian 13 and Ubuntu 24.04 on 11 and 12 December 2026 found two hard failures, corrected in the second fix round; the final build on Debian 13 with PowerDNS and Ubuntu 24.04 with BIND on 12 December 2026, updated from alpha.164 with the VPN and connected devices, with no hard failure; an update from alpha.163, a return to alpha.164 after a completed update and Arch Linux not tried (the release notes' "Checked in the lab"). **No P0 item is closed or advanced.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.165.md). | Published |
| 89 | Release review of `v0.1.0-alpha.166`. **Published 2026-12-12 (release commit `98363c049`; pre-release at 13:52:00Z; portal at about 13:55Z, public check 27/27).** A small release with one correction on the published alpha.165, in the release PR #441 from `fix/recovery-page-returns` (case CP-2026-78). The page the browser keeps for a lost connection (`web/recovery-offline.html`, `web/src/offline/`) said at once "The panel connection is unavailable", gave SSH commands and stayed so until "Open panel" was pressed, although the panel answered. It now shows one state at a time: for its first two minutes a wait ("The panel is restarting" while this browser's update record carries a start less than 30 minutes ago and not in the future, otherwise "Waiting for the panel"; a moving sign, no command, no button, a check every 3 seconds); after two minutes without an answer the earlier help and the owner's read-only commands (a check every 15 seconds); an answer takes it back to the panel by itself in either state, at most twice within two minutes in a tab (counted in the tab's session storage, read back only as numbers), and a third answer in that time, or storage that cannot be written, shows only "The panel is answering again" with "Open panel". A tab in the background keeps asking and goes back; a tab shown again starts the two minutes again and asks at once. The rule of what counts as the panel's answer is unchanged and shared in `web/src/lib/panelAnswer.ts`; the page's check still sends no credentials. The application's own reload after a part failed to load (`main.tsx`, `UpdateReloadNotice`) now waits for the same answer before it reloads. The page never states an update's result and starts no operation. Only the panel's web files change (no change to the panel's or the helper's programs). Release sequence 165 → 166; schema stays 82 (no migration). The first-load path: 358.89 KiB raw, 111.60 KiB gzip (ceiling not raised). Still open: the update to this release still meets the earlier page in a browser that holds it; "The panel is restarting" is shown for 30 minutes after this browser started an update, also when the panel stopped answering for another reason; a browser that lets the page keep nothing for the tab shows "Open panel" instead of going back by itself; the panel signs an administrator out after 60 minutes without a click or a key press (a setting), watching a long operation does not count as use, and nothing warns before it; the residuals of alpha.153 to alpha.165 stay. Lab check: the final build on Debian 13 and Ubuntu 24.04 on 12 December 2026, updated twice from alpha.165 from the panel's update screen with the browser left on it, with no hard failure; the earlier page during the update to this release (it did not appear), a third return within two minutes, a browser that keeps nothing for the tab, an update that fails and Arch Linux not checked (the release notes' "Checked in the lab"). **No P0 item is closed or advanced.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.166.md). | Published |
| 90 | Release review of `v0.1.0-alpha.167`. **Published 2026-12-12 (release commit `30e013267`; pre-release at 20:57:38Z; portal at about 21:01Z, public check 27/27).** A release that carries another unseen part of the database tool on the published alpha.166, in the release PR #444 from `release/alpha167-dbtool-door`, in place of PR #433 (`dbmanager/s2b-door`, the door) and PR #437 (`dbmanager/s2d-mail-port`, the mail-port block and the door's correction rounds 3 and 4); D-050, `docs/DBMANAGER-JOIN-DESIGN.md` parts B, C and D. The door: a TLS listener on port 1925 of its own, the pass route, the target function, the registration with the tool's control socket, one clock per window, the sweep every 30 seconds, the immediate ends after each writer, the confirmed ends and the safety stop, the start-time stop of every instance and the bounded stop at the panel's exit, and the states with who acts and the next step. It binds only in a build that carries the tool's screens, on HTTPS, with the tool installed and the port free; this build carries neither the screens nor the program, so on every server the door stays closed (`DBM_NO_SCREENS`), the panel makes no call to the Agent for the tool, nothing listens on 1925, the firewall is not opened and the panel's policy does not name the port; every Agent write of the tool's units answers that nothing was written (`DBM_NOT_CARRIED`). Nothing is offered. Port 1925 is reserved where 1924 is: refused as the panel's port and as a Node.js site's port (a site recorded on it keeps it), and the site reach table refuses websites' programs on it from the reach step about four minutes after the panel's start. The tool's instances are held to the sites' SMTP block where PostgreSQL gives them a network: the service template carries the program kind's egress lines, the sandbox helper and the guard accept exactly `celikpanel-dbmanager@<N>.service` in `/celikpanel_dbmanager.slice`, the block's three answers (holds, cannot, unknown) are kept apart, and on a server that cannot hold it the tool is not opened for PostgreSQL databases (`DBM_NO_MAIL_BLOCK`); the tool's own unit also denies `@privileged`, `@resources` and `@clock`, and no other kind's render changes. The two PHP database tools are unchanged. The Agent's record of the tool keeps its format; the engine entry gains an additive `closed` field. The risk summary's digest does not change. Release sequence 166 → 167; schema stays 82 (no migration). The first-load path: 358.89 KiB raw, 111.60 KiB gzip (ceiling not raised). Still open: a website's program that used another service of the server itself on port 1925 is refused after the update; the door was tried on real systems only with a lab-only build that carried the tool's program and screens, and its real-system items that need the tool installed stay open; the residuals of alpha.153 to alpha.166 stay. Lab check: the final build on Debian 13 and Ubuntu 24.04, linked as a pair, on 12 December 2026, updated from alpha.166 from the panel's update screen, with no hard failure; signing in to the two PHP database tools, an update that fails, a site that already uses port 1925, a server not linked to another, a server owner's own change to the mail block's files and Arch Linux not checked (the release notes' "Checked in the lab"). **No P0 item is closed or advanced.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.167.md). | Published |
| 91 | Release review of `v0.1.0-alpha.168`. **Published 2026-12-13 (release commit `b6d7293b6`; pre-release at 00:00:25Z; portal at about 00:04Z, public check 27/27).** A release that carries the database tool's program and screens on the published alpha.167, in the release PR #445 from `release/alpha168-dbtool-delivery`, in place of PR #442 (`dbmanager/s2a-delivery`); D-050, `docs/DBMANAGER-JOIN-DESIGN.md` part E. Every release is built with CelikDBManager `v0.1.0-beta.1`: `make dist` verifies the release named in `deploy/dbmanager/PIN` with the tool's public key (`deploy/dbmanager/signing-key.pem`) by our own verifier `internal/dbmanagerrelease` (Go standard library only: signature, manifest, archive, every entry's path, kind and mode, the program's checksum and a static linux/amd64 ELF), places the program as `bin/celikdbmanager` (0755) and `third-party/celikdbmanager/` (`LICENSE`, `RELEASE`, `SOURCE`, `THIRD-PARTY-NOTICES`), embeds the screens unchanged in the panel, builds the panel and the Agent with the tag `celikpanel_dbmanager_carried` and proves both took it; its packaging half `dist-assemble` refuses an unnamed caller. `make dbmanager-fetch` takes the files from this repository's own release `carried-celikdbmanager-v0.1.0-beta.1` into a cache named by the archive's checksum, or `DBM_FILES` names a folder; nothing is fetched at install or update time; `make build`, the unit tests and a source install carry none. Nothing is offered: a carrying panel on HTTPS asks the Agent at its start to stop every instance of the tool (`DBManager.StopInstances`, retried until it succeeds) and reads its state every 30 seconds (`DBManager.State`); both write nothing, the tool reads "not installed", the door stays closed, nothing binds 1925 and the panel's policy names the door's origin only while the door listens. The fresh install places the program from a verified prebuilt release (root, 0755) and refuses a folder or a link at its path; the prebuilt update stages it 0755; the recovery publication's bin resource gains the fixed slot `celikdbmanager`; `update.sh`, `rollback.sh` and both pending finalizers check it; a return restores the snapshot's bin exactly. The Agent's native compatibility declaration's producer admits exactly the carrying tag. `NOTICE` and `LICENSE` section 3 name the carried tool; the licence's version number is unchanged. Each kept copy and each prepared release is about 16.7 MB larger. The lab pair's build script keeps the carrying tag. No record format changes. Release sequence 167 → 168; schema stays 82 (no migration). The first-load path: 358.89 KiB raw, 111.60 KiB gzip (ceiling not raised). Still open: a server installed from source carries neither the program nor the screens until an update to a published release; a return after the tool was turned on and the panel's start requests to the Agent (nothing is written down when they succeed) were not checked on a real system; the real-system items of the delivery not run in the lab (a return after a completed update, the recovery drill with panel and Agent stopped, a cut during the download, a reboot in the middle of an automatic return, the recovery kit after a crash at the material step, the program removed or replaced by hand before a later update) stay open; the residuals of alpha.153 to alpha.167 stay. Lab check: the final build on Debian 13 and Ubuntu 24.04, linked as a pair, on 12 December 2026, updated from alpha.167 from the panel's update screen, and on a newly installed Debian 13 server, with no hard failure; a server installed from source, a return after the tool was turned on, the panel's requests to its helper at start and Arch Linux not checked (the release notes' "Checked in the lab"). **No P0 item is closed or advanced.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.168.md). | Published |
| 92 | Release review of `v0.1.0-alpha.169`. **Published 2026-12-15 (release commit `406e82f0d`; pre-release at 09:48:48Z; portal at about 09:52Z, public check 27/27).** A release for newly installed servers, in the release PR #452 from `release/alpha169-beta1`, in place of PR #448 (`dbmanager/s3`, the database tool turned on and opened), PR #449 (`beta1/applications`, Applications and the site's page), PR #451 (`beta1/login-roots`, the folders of a site's other logins) and PR #450 (`beta1/start-folder`, the start folder and a site's real folder), joined in that order on one branch; D-050, `docs/DBMANAGER-JOIN-DESIGN.md`. The database tool: the server's administrator turns on the carried CelikDBManager `v0.1.0-beta.3` (verified when the release is built against `deploy/dbmanager/PIN`) from Components or from a subscription's Databases; each database has an Open button that opens the tool in a new tab signed in as that database's user; a database user whose password the panel does not keep can enter its current password, kept only when the database accepts it (one check at a time per user, a bounded count of refusals); a request whose answer did not come back after it reached the tool is said as not known, never as not done; port 1925 is let in only by a person's turn-on or press of "Let port 1925 in", and taken out by the door's own step only when it is the single difference from CelikPanel's rules; an owner's setting on the tool's units that is not on a short named list of harmless ones is read as lowering its protection, and the owner's file is kept; a new server's first setup that installs MariaDB or PostgreSQL turns the tool on, also when that setup stopped once and was continued; an update turns nothing on and lets nothing in. The two PHP database tools are no longer installed new; where one is installed it keeps working and only the administrator removes it. Applications is its own section of a domain, right after Site: a site created for static files and changed to PHP can receive an application while it holds only CelikPanel's welcome page, the installer's refusals are said in plain words, and a finished install leaves no staging folder; on the site's page the PHP settings keep the version and five limits in view, redirects and protected folders show their list first, and a domain's deletion says what the server finishes by itself and when an attempt fails ("Retry this deletion"). A site's folder is `/var/www/celikpanel/sites/<domain>`, marked by CelikPanel when it creates the site and proved before every step on the site; a step that waited reads the site again before it acts; SFTP, FTP and the command line show the site under its domain's name, each account closed into its own root, and no screen shows a site or subscription number as a folder; a deletion closes the site's sign-in before its slower steps, never waits behind a running step of the site and refuses a folder without the mark; a file access change that the SSH server refuses leaves the account as it was. The folders of a site's other FTP and SFTP logins (`/run/celikpanel-ftp`) are hidden from every sandboxed program, scheduled task, application and PHP service of the site, and the proof refuses a unit without that hidden path; after a step that puts a new folder in the place of the site's, each login is connected to it by itself. A server set up by an earlier version is refused by the update before anything changes (`update_preflight_refused`, step `site_layout`), and `install.sh` and the installation command change nothing on it; nothing is converted. Release sequence 168 → 169; schema stays 82 (no migration); the task unit's render version moves to 3. The first-load path: 111.75 KiB gzip (ceiling not raised). Still open: the release PR's open acceptance items; a tool page left open is not told of a turn-off; WordPress installed from Applications has no Remove; a scheduled task started while the logins' folder did not exist does not hide a login made during that run; a deletion whose last steps meet a busy server waits for "Retry this deletion"; a resumed single-server setup asks about a paired server; the residuals of alpha.153 to alpha.168 stay. Lab check: two runs on real systems on 14 and 15 December 2026, on newly installed Debian 13 and Ubuntu 24.04 servers joined as a pair and a third newly installed Debian 13 server set up as a single server; the first met one hard failure (a site's scheduled task could read the folders of the site's other logins), corrected in one fix round, and the re-check met no hard failure; an update from alpha.168 was refused and changed nothing; a remote backup destination, Firefox, the reseller and team member in Turkish and Arch Linux not checked (the release notes' "Checked in the lab"). **No P0 item is closed; P0.1 stays open.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.169.md). | Published |
| 93 | Release review of `v0.1.0-alpha.170`. **Published 2026-12-15 (release commit `e396b5219`; pre-release at 14:42:29Z; portal at about 16:43Z, public check 27/27).** A release for CelikPanel's own servers on the published alpha.169, in the release PR #454 from `release/alpha170-own-licence`; D-047, amendment of 15 December 2026. A server, the one that runs the licence service included, can run on an operator licence: the file `/etc/celikpanel/operator-license.json`, placed by root (`root:celikpanel`, 0640) and only read by the panel, opened without following a link, accepted only as a regular file owned by root, not writable by group or others, at most 8 KiB; an envelope `{"payload","signature"}` with the closed claims `celikpanel-operator-license-v1`, signed with Ed25519 by a second key (`OperatorPublicKeyHex` beside `PublicKeyHex`; a receipt of the licence service never verifies as an operator licence, nor the other way round) for one server's identity from `/etc/machine-id`, for at most 366 days. While it is valid the panel is open (`active`, kind `operator`, the holder and the end date on the licence page) and never contacts the licence service: no check, no retry, Check again answers from the file, an activation is refused, and `license.json` is neither read for the decision nor written. Thirty days before the end the licence page and the dashboard ask for a new file; after the end the panel is closed like an ended licence unless an ordinary licence opens it, and a licence key can be entered; a file dated after the server's clock, or a clock set back, gives `verification_unavailable` with `clock_behind`, and Check again opens a panel that was closed only because its clock had run ahead and was corrected. A file that is not accepted opens nothing and closes nothing: the licence is judged exactly as without it, and only the administrator sees one sentence with the reason and the next step. Removing the file brings back the ordinary licence at the next request. The signing tool `cmd/operator-licence` (`new-key`, `sign`, `public`, `--show`) runs on the key holder's own computer and refuses to start on a CelikPanel server; the private half is kept only sealed with a passphrase (argon2id, AES-256-GCM); `sign` dates a file five minutes before the signing clock and prints the block that places it. `make dist` checks the pinned operator key first and refuses to build a release while it is empty or unusable, and the release guard refuses a tree that holds the signing tool. Customers' licences, rights and hosted workloads do not change; an update places no licence file. Release sequence 169 → 170; schema stays 82 (no migration). The first-load path: 111.75 KiB gzip (ceiling not raised). Affected: the access gate (P0.2, access and truthful status) and persisted licence evidence; recovery: removing the file, or a return to alpha.169, brings back the ordinary licence path at the next request. Still open: a file is bound to the server's machine ID (a system installed anew, or a change of `/etc/machine-id`, needs a new file); a clock set back while the panel was stopped is noticed only when it lies more than ten minutes before the file's signing time; the residuals of alpha.153 to alpha.169 stay. Lab check: none; checked by tests on Linux and, for the signing tool, on Windows (each new security test seen failing with its check removed; the tool's terminal prompt checked in a Windows console by a harness); not run on real systems before publication; Arch Linux not tried (the release notes' "Checked by tests"). **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-alpha.170.md). | Published |
| 94 | Release review of `v0.1.0-beta.1`. **Published 2026-12-18 (release commit `82ea7e35c`; pre-release at 04:21:58Z; portal at about 04:28Z, public check 27/27).** The first beta, an ordinary update on the published alpha.170, in the release PR #475 from `release/beta1`, carrying PR #456 to #471, #474, #476 to #492 (without the publication record #455). What a site's own code sees is the site's own: one hidden-paths list for programs, the site's own PHP service, tool steps and scheduled tasks; an account file of its own per site account; only its own processes; a private `/tmp` and no port for tasks where systemd enforces it; the three folders below which sites' folders, logins and file-access views are bound (`/run/celikpanel-sandbox`, `/run/celikpanel-ftp`, `/var/www/celikpanel/access`) as mount points of their own, hidden in every site unit and task; and what the Agent runs with a site's account (database import, restore, copy or move, application install steps, PHP's own checks) goes through one step in a transient scope of the site's slice (no IP network, the site's limits, a task's view in a mount namespace of its own, read back, `NoNewPrivileges`) that refuses, typed, what it cannot do or prove; the MariaDB client gets no temporary folder and no editor (#466). A Node.js download is installed only when the releasers' signature on the checksum list verifies against a pinned key (D-054; line 20 no longer offered) (#462). Ubuntu 26.04 LTS is supported with the distribution's PHP 8.5 and PostgreSQL 18 (#460), the vendor repositories as on 24.04 (#478) and PowerDNS in the roles 24.04 has (#481); the first setup's own DNS server there is BIND. A new server signs its mail: the OpenDKIM package's untouched file is replaced and kept as `.package-original` (#459), and the same proof covers vsftpd's package files (#471). One-server first setup: true sentences, a working DNS step, the certificate stop's real cause, the program that holds a role's seat (#458); a site's certificate leaves out the server's own names, and the file below `/etc/ssh` is `root:root` (#461); the newest signed Roundcube of the pin's line (#457); waiting operations, the update's package holder, disk notices and the percent sign in tasks (#468); the update's database checks re-read a database that changed while read, a verified rollback clears its worker unit's failed mark, an unreachable release server is named as such (#469); the daily ClamAV one-shot is disabled beside the updater daemon (#467); first-day corrections (#465); catalogue pins (#464); the operator licence tool's key beside the program (#456); test harness only (#463, #470). After those: a step opens only a task's socket kinds (#474) and a site's code gets no io_uring (#476); the ClamAV updater daemon no longer dies at boot (#477); a site account's SSH and SFTP sessions run within the site's limits by a `user-<uid>.slice` drop-in (#479); a MariaDB import or restore the site's memory limit stopped says so in one sentence (#480); a signed PowerDNS zone stays changeable and deletable, and the managed drop-in sets `gsqlite3-pragma-journal-mode=DELETE`, which a PowerDNS installed by alpha.170 does not have (#484); eight corrections from the first real-system check (#483); a running site unit's own account files are bound back after an account change, with a net that takes off only the repair's own mount from the server's files (#482); alpha.170's PowerDNS drop-in stays a managed form after the update (#485); FTP's ports are opened on every path that takes the package's FTP server over, and a subdomain's failed DNS step says what still finishes it (#486); the first setup of one Ubuntu 26.04 server offers PowerDNS as the server's own DNS server, with Ubuntu's own archive build of the 5.0 series (#487, D-028's amendment of 17 December 2026); a domain with no system account (DNS only, or being deleted) is no longer named as outside the reach table, and an account found for it stays in the table (#488); a committed DNS server change's last step (the firewall's DNS port, the component check) is run again by itself after a busy server, a new change is refused with that reason instead of a server error, and a deleted zone's receipt no longer blocks the change from PowerDNS to BIND (#489); a Problems line whose reason is that CelikPanel did not look says so (#490); a site's deletion no longer stops where the file access folder was never made (#491); a first-setup start that reached the server runs to its end when the page stops waiting, as one start (#492). The changelog accepts the names `v0.1.0-beta.N` and `v0.1.0-rc.N`, ordered after the alphas. Release sequence 170 → 171; schema stays 82 (no migration). The first-load path: 111.83 KiB gzip (ceiling not raised). Lab check: three runs on real systems on 17 and 18 December 2026, Debian 13 and Ubuntu 26.04.1, the third on this release's code (the release notes' "Checked in the lab"); a pair of two servers, the live licence service and Arch Linux not tried. Affected: native service ownership and persisted evidence of site units (P0.5), the update path (P0.1); recovery: a return to alpha.170 is the ordinary rollback; the three mount points are released with `umount -R /var/www/celikpanel/access` before `/var/www` is unmounted (`docs/OWNER-INDEPENDENCE.md`). Still open: the release notes' "Known limits"; the residuals of alpha.153 to alpha.170 stay. **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-beta.1.md). | Published |
| 95 | Release review of `v0.1.0-beta.2`. **Published 2026-12-18 (release commit `2436d0b1c`; pre-release at 13:49:56Z; portal at about 13:57Z, public check 27/27).** An ordinary update on the published beta.1, in the release PR #495 from `release/beta2`, carrying PR #494; D-050, amendment of 18 December 2026. Every screen of the panel, in English and Turkish, names the panel's database tool CelikDBManager where it said "Database tool": Components and the ready bundles ("PostgreSQL + CelikDBManager", "MariaDB + CelikDBManager"), the windows that turn it on and off, Databases and Open, the tool's own pages, the first setup, the dashboard's activity lines, the guide and the supported systems pages; where a screen introduces the tool, and on the card of a tool that is turned off, one sentence says what it is. Only words change: nothing behaves differently, an update turns nothing on or off, the carried CelikDBManager stays `v0.1.0-beta.3`, and keys, codes, unit names, the units' descriptions and log lines keep their words. Release sequence 171 → 172; schema stays 82 (no migration). The first-load path: 359.59 KiB raw, 111.84 KiB gzip (ceiling not raised). Still open: the release notes' "Known limits" (those of beta.1 remain). **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-beta.2.md). Lab check: One short run on 18 December 2026 on Ubuntu 26.04.1 (2 GB): a beta.1 server with its own DNS (PowerDNS), mail, PostgreSQL and the tool was updated from the panel's own update screen; afterwards Components, the bundles, Open, the windows that turn the tool on and off, the card of a tool that is off and the dashboard's activity lines named CelikDBManager in English and Turkish, the database made before the update opened with its content and no service failed; a second server installed new named it in the first setup. Not checked: Debian, MariaDB, a server with phpMyAdmin or phpPgAdmin, a pair, the licence service, a public certificate authority, Arch Linux. | Published |
| 96 | Release review of `v0.1.0-beta.3`. **Published 2026-12-20 (release commit `425b5fbec`; pre-release at 00:44:36Z; portal at about 00:51Z, public check 27/27).** An ordinary update on the published beta.2, in the release PR #514 from `release/beta3`, carrying PR #497, #499, #500, #498, #501, #503, #504, #502, #505, #508, #506, #509, #507, #511, #512 and #513; D-055 with its amendment of 19 December 2026, D-056, D-050's amendment of 19 December 2026. On a server where Exim is installed (it came with the system, or `apt-get install exim4` on Debian 13 and Ubuntu 26.04) the first setup asks which mail server to use (Postfix recommended): Exim is removed only on the owner's confirmation, after the window lists every package the package manager takes (Exim's own with `exim4`, bsd-mailx, and what was installed only for them), where his files under `/etc/exim4` are copied and the waiting mail, which is not deleted; a removal that would make the package manager install anything (another installed package needs a mail server) is refused with nothing changed, naming that package and the command that removes it; "Keep Exim" leaves it as it is and sets up no e-mail. Eight folders of Apache and Exim join the one hidden-paths list of every unit that runs a site's code; the lines of published releases are frozen text, so after the update each running site unit beta.1 or beta.2 wrote is written again and restarted once, one at a time, a stopped one stays stopped and a hand-changed one is left and listed (scheduled tasks: render version 6). Mail: saving a larger message size raises Postfix's mailbox file limits in the same write, a stopped delivery is shown at the top of the Postfix page and in Problems now with "Fix mail delivery", and Dovecot's quota drop-in refuses at RCPT a message larger than the quota plus Dovecot's `quota_storage_grace` (10 MB by default; a smaller one over the quota is still stored, measured on Ubuntu 26.04 with Dovecot 2.4.2); Add domain offers Forwarding (a target address and 301 or 302, checked by the same rule in the Panel and again in the Agent, one operation equal to a website then Forwarding); when the mail TLS step's Finish is answered with another request's job, the first setup, Components and the mail profile say that the result could not be confirmed and to start again (the Panel's rule itself is unchanged); an account's user name can be changed (the own one with the current password, a managed one under the password reset's rule; the create-administrator command changes only an administrator), Components lists only what can be installed on the server or is installed, a held package counts as installed, and CelikDBManager `v0.1.0-beta.4` is carried. Apache's site writer for static and PHP sites and Exim as a service are in the code with their rows closed, and the seams for a second web and mail server change nothing on a server. Release sequence 172 → 173; schema 82 → 83 (migration 83: the site-file ledger also holds Apache's kind, every row kept; a completed update is not taken back: `rollback.sh` refuses it, and beta.2 returns only from a snapshot or backup of the whole server taken before the update). The boot path: 293.57 KiB raw, 92.05 KiB gzip; the signed-in part: 81.21 KiB raw, 27.98 KiB gzip; the largest route (DNSPeersPage): 266.20 KiB raw, 73.29 KiB gzip (measured with #513; one ceiling raised, in #513: the Components text part, 64 → 66 KiB raw and 17 → 18 KiB gzip, now 64.24 and 16.53). Still open: the release notes' "Known limits" (those of beta.1 remain). **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-beta.3.md). Checked on real systems on 19 December 2026 (Debian 13 and Ubuntu 26.04, real browser, the owner's way: beta.2 updated to the candidate; the Exim question and removal on Debian; one stop at the webmail step, finished by a second start), then #511 and #512 each in a browser on both systems, #513 by tests, and the finished release once more as an update over beta.2 on both systems with a forwarding domain added. | Published |
| 97 | Release review of `v0.1.0-beta.4`. **Published 2026-12-20 (release commit `bc5a57ec9`; pre-release at 16:49:33Z; portal at about 16:55Z, public check 27/27).** An ordinary update on the published beta.3, in the release PR #520 from `release/beta4`, carrying PR #516, #517, #518 and #519. Copy mail from another server: in a domain's Mail section the window checks each mailbox at the old provider (IMAP over TLS on port 993, a certificate valid for the typed name, a public address) and copies its messages into the mailbox of the same address here with the mail store's own one-way sync, through a relay that refuses every command that would change the old server; the old password lives in the Agent's memory for the run only; a mailbox's first copy deletes nothing here, and copying again brings the mailbox in line with the old one (mail deleted there since the last copy is deleted here too), which the window says and asks to confirm first (the server starts no mailbox copied before without that confirmation); two mailboxes at a time for the whole server, six hours per copy, a margin of the larger of 5 % and 50 MB below the mailbox's limit (2 GB of the disk free without a limit), ten refused sign-ins in five minutes per person and per old server (a place is taken before each sign-in, a Check gives it back unless the old server refused, and a Start line not checked within the hour takes one); deleting a mailbox or domain is refused while its copy waits or runs; Dovecot 2.4 here. Webmail gets its address by itself (the saved mail host name, otherwise `webmail.` and a domain the panel records as its own), through the same check, zone editor and durable enable as the person's action, the certificate authority asked only after the panel's own look-up sees the name reach this server and at most three times a UTC day; a removal stays removed, and "Leave webmail without an address" ends the owner's waiting. The Databases list's Open opens CelikDBManager. The update makes a panel-owned first certificate pair `root:<panel group> 0640` before its strict check, and the installer waits up to 60 seconds for the pair. Release sequence 173 → 174; schema 83 → 84 (migration 84: the new table `mail_copy_runs`, no existing row changes; a completed update is not taken back: `rollback.sh` refuses it, and beta.3 returns only from a snapshot or backup of the whole server taken before the update). The boot path: 293.57 KiB raw, 92.04 KiB gzip; the signed-in part: 81.30 KiB raw, 28.02 KiB gzip; the largest route (DNSPeersPage): 266.20 KiB raw, 73.31 KiB gzip (no existing ceiling raised; the new text part of webmail's address has its own). Still open: the release notes' "Known limits" (those of beta.1 and beta.3 remain). **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-beta.4.md). Lab check: checked (one run, 20 December 2026 UTC from 14:05, Ubuntu 26.04 only, in a real browser: the update from beta.3 with the first certificate pair put into the panel-owned state, webmail given its address by itself, and the mail copy with its confirmation before a second copy; Debian 13 not run; the release notes' "Checked on real systems") | Published |
| 98 | Release review of `v0.1.0-beta.5`. **Published 2026-12-21 (release commit `366bf79d6`; pre-release at 04:39:23Z; portal at about 04:45Z, public check 27/27).** An ordinary update on the published beta.4, in the release PR #527 from `release/beta5`, carrying PR #522, #523, #524, #525 and #526. Forwarding: a forwarded address goes to at most 20 addresses, typed or pasted, checked in the Panel and again in the Agent; "Keep it in the mailbox too" (ticked for a new forwarder of a mailbox) keeps a mailbox's mail as well, written by the Agent's one place for the forwarding map as `src src,d1,…`; each refusal is coded and names the next step, a change built from an earlier state is refused by its version (409), and the change (PUT) is gated by the domain's mail right like an addition; existing forwarders keep their meaning. Correction: on a domain with a catch-all, mail to a mailbox without a forwarder of its own went to the catch-all's address (in every release with the catch-all; it was in v0.1.0-alpha.1 already); each such mailbox now has its own line in the map, kept in step with creating and deleting mailboxes, and at start the Panel writes the map again when any catch-all exists. Mailbox sizes are typed and shown in GB with "No limit" (stored as 0, written as Dovecot's own no-limit words; refused under a plan's largest mailbox except for the administrator; the plans' rights editor still shows MB); the copy tool holds every mailbox to the disk's room above the 2 GB floor at Check, at Start (the lines of one start together) and while copying, shows the amount read and the header phase, and a mailbox's row opens the copy window for that mailbox; the form for a new mailbox starts at 1 GB every time (#525). Search inside messages (administrator only): the mail store's own index (the system's flatcurve package, installed only at the installed Dovecot's exact version; on Ubuntu from "universe"), index first, then switched on: the settings are written in their off form before the package, every mailbox is prepared in the background one at a time at the lowest priority under a private settings file while searches still read the messages, and the on form is then applied, checked and reloaded (after a failed reload the off form is put back); the first 512 KB of a message's text, written out every ten messages, two indexer processes of 256 MiB, a search that waits more than two minutes told "try again shortly"; a one-minute look switches the search off by what the server holds when the mail disk has 2 GB or less free, and On and Continue are refused below it; never turned on by an update; a new server gets it at the mail setup that installs its mail server, only while it has no mailbox (#526: the web server and PHP of a setup with webmail no longer count as mail that was already there). Release sequence 174 → 175; schema 84 → 86 (migration 85: `email_forwardings.keep_in_mailbox`, 0 for every existing row; migration 86: the new one-row table `mail_search_index`, off; no existing value changes; a completed update is not taken back: `rollback.sh` refuses it, and beta.4 returns only from a snapshot or backup of the whole server taken before the update). The boot path: 293.57 KiB raw, 92.04 KiB gzip; the signed-in part: 81.30 KiB raw, 28.01 KiB gzip; the largest route (DNSPeersPage): 266.20 KiB raw, 73.30 KiB gzip (no existing ceiling raised; the new text parts of mailbox sizes and forwarding have their own). Still open: the release notes' "Known limits" (those of beta.1, beta.3 and beta.4 remain). **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-beta.5.md). Lab check: checked (21 December 2026 UTC, Ubuntu 26.04 only, in a real browser with real deliveries: the update from beta.4, the catch-all corrected by the update itself, forwarding, mailbox sizes, the copy tool, and the search turned on, prepared, switched on, stopped, continued and turned off; then fresh installations of the final code, where the search is on after the mail setup; Debian 13 not run; the release notes' "Checked on real systems" says which part ran on which code) | Published |
| 99 | Release review of `v0.1.0-beta.6`. **Published 2026-12-23 (release commit `5432fb6eb`; pre-release at 17:16:30Z; portal at about 17:22Z, public check 27/27).** An ordinary update on the published beta.5, in the release PR #547 from `release/beta6`, carrying PR #539, #541, #544 and #546 (#529 to #538 and #542 change the public site and the member service only, nothing a server installs). Mail is scanned for viruses wherever a mail server and an antivirus are installed, with no switch (#539): ClamAV's own mail bridge, run from the panel's unit, stands first in Postfix's filter chain, before the spam filter and OpenDKIM, so what is signed is what leaves; a virus that arrives over SMTP is refused (550), one in mail made on the server is dropped with a log line; a stopped or hanging antivirus never stops mail (ten seconds at most, then the message passes); up to 25 MB per message. ClamAV is chosen beforehand for a new mail server from 4 GB of memory and its failure never fails the mail setup; a server that already has mail and a running ClamAV gets the one missing package by one recorded install operation after the panel starts; a scan its owner switched off stays off until Connect; removing ClamAV takes mail off it first and is refused where the owner's own filter line uses it; while mail passes ClamAV, only root and the group `clamav` reach its socket. Correction: SpamAssassin's filter address was never read on Debian 13 and Ubuntu 26.04, so mail was not scored there; now it is, and the package's own daily renewal of its rules is switched on once, when its filter enters Postfix's list (#546). Correction: a daemon a package leaves in the Agent's control group (SpamAssassin's package starts `gpg-agent`) refused every later update; one that is provably left behind is now moved, still running, into a systemd scope of its own under the mutation lock, and the strict one-process check is asked again (#546). Every mailbox offers Drafts, Sent, Junk and Trash, subscribed and marked, in both Dovecot dialects, by the panel's own drop-in and the existing start repair; no existing folder or message changes (#541). CelikDBManager v0.1.0-beta.4 → v0.1.0-beta.6, with the units, sandbox, network rules and memory limit it had; the door waits 360 s instead of 345 s (#544). This release PR also leads the installer's and `get.sh`'s link to the supported systems to the page in the message's language. Release sequence 175 → 176; schema 86, unchanged (a completed update is not taken back: `rollback.sh` refuses it, and beta.5 returns only from a snapshot or backup of the whole server taken before the update). The boot path: 293.57 KiB raw, 92.06 KiB gzip; the signed-in part: 81.30 KiB raw, 28.01 KiB gzip; the largest route (DNSPeersPage): 266.26 KiB raw, 73.33 KiB gzip. Still open: the release notes' "Known limits" (those of the earlier betas remain). **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-beta.6.md). Lab check: 23 December 2026, Ubuntu 26.04 only (Debian 13 not run): a new installation, and the update from beta.5 pressed on the panel's update screen with the correction of #546 (its first attempt was refused for the reason #546 corrects); see the notes' "Checked on real systems". | Candidate |
| 100 | Release review of `v0.1.0-beta.7`. **Published 2026-12-24 (release commit `32b965d9b`; pre-release at 00:59:28Z; portal at about 01:03Z, public check 27/27).** An ordinary update on the published beta.6, in the release PR #550 from `release/beta7`, carrying PR #545 (with #540 and #543 in it) and #549 (#548 only records beta.6's publication). Mail backup (#545), in three parts. Nights: every mailbox is copied once a night from half past two of the server's clock, one at a time at the lowest priority, as an ordinary folder beside the mail (messages as hard links, small files as real copies); 14 nights are kept (3 to 60), at least 2 GB of the disk stay free, the newest three of each mailbox stay, and a deleted mailbox's copies are kept 30 days. Bringing back: only what a copy has and the mailbox lacks, looked at again right before the write, into the folder it was in; nothing in the mailbox is changed; it needs Dovecot 2.4 and the right to manage mail and backups. Remote copy, only when somebody turns it on: once a day, encrypted with the place's passphrase, one `restic` store for each mailbox at an S3 or SFTP place; `restic` (0.18 or later) comes only from the distribution's own packages and runs in a unit without network or the place's credentials, whose one socket the Panel answers; older copies are removed only after the newest one was found there and the store passed its check, and never while the store lists a copy this server did not send. Neither kind of copy needs the panel to be opened (D-022); every state names its reason, who acts and the next step (D-024). Correction (#549; D-046's amendment of 23 December 2026): PHP's `mail()` answered true for a message the mail server refused, because Postfix's `sendmail` ends with status 75, which PHP counts as sent; one `sendmail_path` line in CelikPanel's text of a site's pool turns every failure into status 1. Existing sites get it from the panel, starting ten minutes after its start, through the existing checked pool write; a pool file or a `sendmail_path` of the owner's is kept (D-031). The notes of alpha.125 said this answer was already false; beta.7's notes correct that. #549 also changes the site's own problem form, nothing a server installs. This release PR also corrects the public site's backup texts in its nine languages, and four faults its real-system check found: webmail's data is copied on a server with a small `/tmp`, the page that brings mail back shows its result, two sentences about a remote copy, and a file sent to an SFTP place is on that server's disk before it counts as stored. #551, the tagged commit, changes only a test. Release sequence 176 → 177; schema 86 → 88 (migration 87: `mail_night_settings` and `mail_night_copies`; migration 88: `mail_remote_plans`, `mail_remote_stores`, `mail_remote_copies` and `mail_remote_engine`; no existing table or row changes; a completed update is not taken back: `rollback.sh` refuses it, and beta.6 returns only from a snapshot or backup of the whole server taken before the update). The boot path: 293.64 KiB raw, 92.07 KiB gzip; the signed-in part: 81.92 KiB raw, 28.18 KiB gzip; the largest route (DNSPeersPage): 266.56 KiB raw, 73.58 KiB gzip (no existing ceiling raised; the new text parts have their own). Still open: the release notes' "Known limits" (those of the earlier betas remain, except that mailboxes now have copies of their own). **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-beta.7.md). Lab check: see the notes' "Checked on real systems". | Candidate |
| 101 | Release review of `v0.1.0-beta.8`. **Published 2026-12-24 (release commit `d7502e189`; pre-release at 07:28:42Z; portal at about 07:38Z, public check 27/27).** An ordinary update on the published beta.7, in the release PR #556 from `release/beta8`, carrying PR #553, #554 and #555 (#552 only records beta.7's publication). Mail health (#553): the mail server role names every address mail leaves from (D-056); IPv4 and IPv6 each have a verdict of their own with what is there, what it must be and who changes it (D-024); a lookup without an answer is not called missing, and a server without public IPv6 hears nothing about it. The mail server's missing AAAA record is added once by the Panel, three minutes after its start, only in a zone the first setup prepared on this server and when the name's records, the sending address, the listening ports and public DNS all allow it; it is remembered in `panel_settings`, so a record the owner removes or changes is never put back (D-022); elsewhere one administrator's button adds exactly that record, or the record is given to copy. A new setup prepares AAAA beside A and its last page lists the reverse names still to be set at the hosting provider. Ready plans (#554): three service plans and three reseller plans, written once by migration 89 as ordinary rows; until its first save such a plan's rights are a rule read in one place (everything offered, except SSH, VPN, proxy sites, Python applications, the account's own programs and the AI and automation applications); nobody is put on one; the plan form says in full what an empty limit means. Corrections of the remote mail copy (#555): after a broken connection a mailbox is current only when `restic`'s check of the store has passed and the newest copy is there; a place that does not answer is named within about a minute; a store whose settings file is empty can be deleted and begun again by a confirmed action; a released lock that a power cut brought back within 24 hours is removed, no other one; "Send now" also sends a newer night's copy. The same PR keeps the result of bringing mail back after a reload, and bounds the snapshot of a system database by its own size instead of the room in `/tmp`. Corrections after the lab check, in the same PR: the SPF, DKIM and DMARC buttons write only their own record, complete the owner's instead of replacing it and show the present and the new value first (until beta.7 the SPF button overwrote every TXT record at the domain's name); the check after a broken connection opens a new one; the mail backup page reads again by itself after a failed read; the page itself fetches a system database's snapshot, which the sign-in proof refused to a plain form (since alpha.154). Release sequence 177 → 178; schema 88 → 89 (migration 89: the column `rights_sets.ready_rule` and the rows of the six plans; no existing plan or account changes; a completed update is not taken back: `rollback.sh` refuses it, and beta.7 returns only from a snapshot or backup of the whole server taken before the update). The boot path: 293.64 KiB raw, 92.08 KiB gzip; the signed-in part: 82.06 KiB raw, 28.26 KiB gzip; the largest route (ServerSetup): 274.38 KiB raw, 78.60 KiB gzip (the ceilings of two text parts were raised, `rights` to 19 KiB and `mailRemoteLines` to 5.25 KiB; the new parts `mailAddresses` and `mailRecords` have their own). Still open: the release notes' "Known limits" (those of the earlier betas remain, except the two of beta.7 that the notes name). **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-beta.8.md). Lab check: see the notes' "Checked on real systems". | Candidate |
| 102 | Release review of `v0.1.0-beta.9`. **Published 2026-12-24 (release commit `b60e7f5f5`; pre-release at 14:09:48Z; portal at about 14:13Z, public check 27/27).** An ordinary update on the published beta.8, in the release PR #558 from `release/beta9`, which carries everything (#557 only records beta.8's publication). The panel in Spanish and German (D-057): one list of nine languages in `web/src/i18n/languages.ts` and `internal/languages`, held together by a test; only a complete language is offered, and all languages but English and Turkish come through `web/scripts/translations.mjs` and the glossary; screens, help, the guide, the first setup and the recovery page follow the list, chosen in one menu that names each language in itself, on a first visit from the browser. The server's own texts (its answers to screens, letters, pages) come from `internal/languages/texts`; an answer carries every offered language and keeps its old field names. A letter to an account is in the language its owner chose in the menu, stored by the first signed-in visit and changed only by a choice there (`GET`/`PUT /api/v1/me/language`, the session's own account only, refused during "Log in as"); without a stored language, and to an address whose reader is not known, it stays in English and Turkish together. The welcome page of a new, empty website and the webmail page without an address follow the visitor's browser. Correction of the update window (D-024): it stays from the server's word that the update is active until the outcome, at most six minutes from the start, also across a reload; two minutes when the server never answered; true for updates started from this version on. English and Turkish sentences that contradicted each other or named a button or page wrongly are corrected, on the screens and in the guide. Release sequence 178 → 179; schema 89 → 90 (migration 90: the column `users.language`, empty; no row changes; D-025's cases: the update from beta.8 by `TestAccountLanguageMigrationKeepsEveryAccountAsItWas` and the populated database, the return after a failed update by the pre-update snapshot, an older backup by the same step at the next start; a completed update is not taken back: `rollback.sh` refuses it, and beta.8 returns only from a snapshot or backup of the whole server taken before the update). The boot path: 297.65 KiB raw, 93.72 KiB gzip; the signed-in part: 82.91 KiB raw, 28.57 KiB gzip; the largest route (ServerSetup): 273.55 KiB raw, 78.51 KiB gzip (English and Turkish keep their ceilings; the files of every other language have their own, and a reader fetches one language). Still open: the release notes' "Known limits" (those of the earlier betas remain; the translations were not read by a native speaker; what still speaks only English and Turkish). **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-beta.9.md). Lab check: see the notes' "Checked on real systems". | Candidate |
| 103 | Release review of `v0.1.0-beta.10`. **Published 2026-12-25 (release commit `369986718`; pre-release at 00:08:04Z; portal at about 00:12Z, public check 27/27).** An ordinary update on the published beta.9 and a correction release, in the release PR #560 from `release/beta10`, which carries everything. One new switch (D-058): a website's program may ask the server's antivirus about files it receives, off by default, on the program's page, for whoever may open that page (`GET`/`PUT /api/v1/domains/{id}/program/virus-scan`, every change in the audit log). While mail is scanned, the scanner's own socket is closed to every site; before it stands a filter of its own (`internal/virusdoor`), with its own program file, two systemd units and an account that exists only while it runs, which passes `PING`, `VERSION` and `INSTREAM` only, up to 25 MiB for a file, for the accounts the kernel names and `/etc/celikpanel-virus-door/list/accounts` lists (a list no site can read), with limits on connections, uploads, scans and time so that mail finds the scanner free. It works without the panel and the Agent, a line or a switch-off of the owner's stays (D-022), a missing scanner never keeps a program from starting and the page says the reason and the next step (D-024), and the scanner's half is one place in the antivirus role (D-056). Corrections: a domain that has subdomains is refused deletion before anything changes, and again in the transaction that writes the deletion's marker, where before the subdomains stopped working and the deletion never ended; one an earlier version began waits, names them and goes on by itself; the limits on outgoing mail are applied when the limiter's installation or removal ends, not at the worker's next turn; mail waits up to 240 seconds, not ten, for ClamAV, which is silent while it renews its signatures; every mailbox has Archive beside the four standard folders, by the panel's own Dovecot drop-in and the existing start repair, no message or existing folder changes; the two actions of a domain's mail page stand in one row; an alert's subject ends after a whole word; the audit log says rights and limits in words; the first setup in Spanish and German no longer says "installed" beforehand; a limit letter names who can give its reader more; the security page names the server's own distribution in its update sources. Release sequence 179 → 180; schema 90 → 91 (migration 91: the table `program_virus_scan`, empty, a row is a site that is switched on and goes with the site; no existing table or row changes; D-025's cases: the update from beta.9 by `TestProgramVirusScanStartsOffAndGoesWithTheSite` and the populated database, the return after a failed update by the pre-update snapshot, an older backup by the same step at the next start; a completed update is not taken back: `rollback.sh` refuses it, and beta.9 returns only from a snapshot or backup of the whole server taken before the update). The boot path: 297.68 KiB raw, 93.75 KiB gzip; the signed-in part: 82.91 KiB raw, 28.57 KiB gzip; the largest route (ServerSetup): 273.55 KiB raw, 78.49 KiB gzip (no existing ceiling raised; the new text part `domainSubdomains` has its own). Still open: the release notes' "Known limits" (those of the earlier betas remain). **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-beta.10.md). Lab check: see the notes' "Checked on real systems". | Candidate |
| 104 | Release review of `v0.1.0-beta.11`. **Published 2026-12-26 (release commit `7c80264e4`; pre-release at 00:15:38Z; portal at about 00:20Z, public check 27/27).** An ordinary update on the published beta.10 and a release of corrections with some improvements, in the release PR #568 from `release/beta11`, which carries everything. Corrections: WireGuard under Ubuntu 26.04's AppArmor (`wg-quick strip` and `wg syncconf` read their files from the panel's own folder below `/etc/wireguard`, which exists only while a change is applied; no AppArmor file is changed); a failure before `wg syncconf`, the first call that can change the interface, ends with its reason and holds nothing, in the attempt and in the Agent's startup recovery, while one after it stays held as before (D-025); the installation window and the `agent_held` refusal say what is left, why, and who does what next (D-024); Start of WireGuard also enables its unit (D-022); the check of the DNS program has 40 seconds instead of 10, and when it runs out the panel answers `DNS_CHECK_TIMED_OUT` instead of a general internal error; a component's page asks for the stored records once and has one scroll bar; the admission of a new operation no longer counts the Agent's own read-only package queries and waits up to 30 seconds for another program's package task, while the checks of updates, recovery, resumed operations and mail renewal stay as strict as before. Sign-in: wrong passwords, second-step codes and recovery codes are counted per user name from everywhere, ten within 15 minutes, then a wait of 15 minutes that ends by itself; a browser that completed a sign-in before carries a signed mark, bound to the account and its credential epoch, for 180 days, which gives it a count of its own and never replaces the password, the second step or the listed addresses; a name that does not exist is answered the same way; an IPv6 address counts by its /64; few password checks run at once; the counts live in the panel's memory only. Improvements: the list of domains (subdomains under their domain, the day added, sorting, the certificate's mark by the domain health's own 14-day rule; "Infrastructure zone" is now "This server's own name") and "Customer plans" instead of "Service plans", each tab saying whom it is for. The site and the release build no longer read from a public repository; the licence and the notes of every beta are pages of the site, live with this release. The licence text (version 1.2) says plainly that licences are free of charge. Release sequence 180 → 181; schema stays 91, no migration (D-025's cases: the update from beta.10 changes no stored data; a server that beta.10's Agent holds has to be released first, with the two commands in the notes, because its update is refused; the return after a failed update by the pre-update snapshot; a completed update is not taken back: `rollback.sh` refuses it, and beta.10 returns only from a snapshot or backup of the whole server taken before the update). The boot path: 300.76 KiB raw, 94.55 KiB gzip; the signed-in part: 83.50 KiB raw, 28.76 KiB gzip; the largest route (ServerSetup): 273.79 KiB raw, 78.57 KiB gzip (no existing ceiling raised). Still open: the release notes' "Known limits" (those of the earlier betas remain, except the "internal error" on a slow server). **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-beta.11.md). Lab check: see the notes' "Checked on real systems". | Candidate |
| 105 | Release review of `v0.1.0-beta.12`. **Candidate.** An ordinary update on the published beta.11 in the release PR #570 from `release/beta12`, which carries everything. Interrupted updates: the recovery puts a write left in the panel's database by a power cut in order before its unchanged idle check (services proven stopped, tried on a private copy, integrity check), in the finishing, the resumed update and the resumed return; the page over an absent panel changes its words after six minutes; an update cut off before the exchange is recorded as `update_interrupted`; a paused recovery and the start guard name the pause, the cause and the command; `update.sh` reads its marker again after a clean stop and reports `unchanged`, and the page opens when the Agent answers `nothing_open`; the capture waits up to 30 seconds for the Agent's own short helpers and repeats every proof; `get.sh` removes the directories an interrupted download left. Interrupted packages: "Finish" (administrator only, one Agent operation, its request names no package or command) runs `dpkg --configure -a`, then apt's `--fix-broken` with `--no-remove`, simulated first, then a reinstall by name of what dpkg still marks; it stops when another installed package would be removed or changed, keeps settings files, and keeps a program closed whose first setup never ended; every installation and its preview use one argument list that keeps changed settings files; a start after a power cut asks again, at most seven minutes, until the Agent has decided the interrupted operation; the panel's clock never stops a running package command (D-022, D-024, D-025, D-056). The VPN is one page; the server's rules on who may do what are unchanged. Slow servers: setup's plan, final check, DNS proof (with at most two further tries after a proven undo), component list, systemd questions and timed database writes have their own longer limits, and an unanswered question is "not known", never "missing" or "unsupported". CelikDBManager DBM-VERSION-HERE takes the panel's look (light or dark) from the pass. Corrections: the Security section with an uploaded certificate; a reloading DNS program is not called stopped; 68 refusals in every language of the panel; the button contrast of Sky, Forest and Amber; phone screens; password links, API tokens and webmail's door count IPv6 by its /64, and password links hash behind a door of their own. The panel is offered in Turkish and English; a stored Spanish or German choice is kept and shows English (D-057). Release sequence 181 → 182; schema stays 91, no migration (D-025's cases: the update from beta.11 changes no stored data; the return after a failed update by the pre-update snapshot; a completed update is not taken back: `rollback.sh` refuses it, and beta.11 returns only from a snapshot or backup of the whole server taken before the update). The boot path: 305.41 KiB raw, 96.03 KiB gzip; the signed-in part: 85.34 KiB raw, 29.46 KiB gzip; two route ceilings were raised for "Finish": ServerSetup to 80.50 KiB and ServiceList to 81.25 KiB gzip. Still open: the release notes' "Known limits" (those of the earlier betas remain, except three of beta.11's named there); not every interruption recovers by itself. **No P0 item is closed.** [Release notes](docs/RELEASE-NOTES-v0.1.0-beta.12.md). Lab check: see the notes' "Checked on real systems". | Candidate |

**Open item (alpha.95, 2026-10-17): read installed package versions for every component.** The component scan fills a version only for PHP-FPM and Node.js (from runtime instances). The Agent's per-unit binary probe is not a package version, is unreliable for several units and does not cover tools without a unit, so the Components rows say a version only where it is known. A real answer needs a new Agent RPC or extended `dpkg`/`pacman` queries; it is not part of any release yet ([D-034 amendment](docs/DECISIONS.md)). **Update 2026-10-21: implemented in source for the v0.1.0-alpha.97 candidate** ([D-036](docs/DECISIONS.md)): a read-only Agent query of the package database per component scan, shown on the Components rows and every component page; unknown stays unknown. **Still open:** measured on no installed server; the item is closed only when the owner sees real versions on Boston and Frankfurt. **Update 2026-10-22: Boston measured.** The owner's screenshot shows Boston on alpha.97 with real versions on Components (PowerDNS 4.8.3, Nginx 1.24.0, PostgreSQL 16.15, certbot 2.9.0, Fail2ban 1.0.2, nftables 1.0.9, cron 3.0pl1, Node.js 24.21.0): the first measurement of D-036 on an installed server. **Still open after that:** Frankfurt's alpha.97 state was not reported, so the item is not closed; one screenshot of one server is also not a check of every component, of a busy package manager or of a kept reading. **Update 2026-10-22 (alpha.98):** the owner reported Frankfurt on alpha.98, but not its Components versions, so the item stays open. **Update 2026-10-22 (alpha.100, recorded with the alpha.101 candidate):** the owner's Frankfurt screen showed package versions on Components; phpMyAdmin's short form read "5.2.2-really…", because a Debian "really" version was not shortened to the version actually shipped. That is corrected in source for the v0.1.0-alpha.101 candidate ([D-036 note](docs/DECISIONS.md)). The item stays open: the corrected short form is seen on no installed server yet.

**Closed in the same candidate (alpha.98, 2026-10-22): the critical boot path had 0.25 KiB of its budget left** (360.75 of 361 KiB raw). The review round moved the coded refusals only screens show into the screen part "errors" instead of raising the ceiling: 329.16 of 361 KiB raw, 100.37 of 110 KiB gzip. **Open item (alpha.98):** no screen changes the administrator's own email, which the panel certificate needs as its contact; a way to change one's own email from My account is to be built. **Closed in source for the v0.1.0-alpha.99 candidate (2026-10-22)** ([D-037 amendment](docs/DECISIONS.md)): the owner approved building it ("ok"); the signed-in person changes their own address on My account (an additional user from the personal menu) after giving the current password, and the panel certificate's refusal points there. It was open in alpha.98. **Still open:** measured on no installed server.

Each slice must identify the open acceptance it closes before more tests are added.
Repeat a passing trial only after a relevant change or to resolve a named uncertainty.
After retaining and checking evidence, stop disposable guests and remove their
verified temporary overlays; preserve recovery material and owner data.

**Completion date:** not established by current evidence. Remaining implementation
and fixture gaps prevent an honest percentage or fixed finish date. Re-estimate
after the independent DNS path and missing fixture scope are verified; completion
requires the existing acceptance gates, not a growing count of small commits.

### AI assistant milestone — after the operation/recovery foundation

The user-requested AI assistant remains planned: explain observed state and help
the user carry out authorized panel actions through the same typed, scoped
operation APIs. It must show the plan, honor permissions, retain the operation ID
and report verified results. Acceptance must include denied permissions, unavailable
services, interrupted requests and retry without duplicate effects. It receives
neither unrestricted root execution nor authority to invent missing evidence,
bypass licensing or initiate installed-panel updates. AI integration is not a
substitute for deterministic recovery and is not claimed implemented by this review.

---

## The Version Ladder

The version ladder below is a historical record of earlier milestones. Its past
golden-path results and architecture assessments do not establish compliance
with the September 14 resilience contract; that acceptance remains open.

Destination: **v1.0 — a panel a stranger can install on a clean VPS in minutes,
run a real hosting business on, and trust.** Everything below is a stone on that road.

The July 17 update worked three new requirements into the ladder — not a vague "later", but step by step:
1. **In-panel help/tips:** foundation stones in v0.2.5 (as natural extensions of the existing debt items),
   user-facing content in v0.3, help center + wizard + palette in v0.6–0.9.
2. **Reseller + customer as first-class experiences:** the door-opening slice in v0.2.5/B1, the body in
   v0.3 (including collection powers), `additional_user` as a real feature in v0.35.
3. **Free-tier subscription/plan system:** data model + period/cancel/suspend machine + payments ledger +
   reseller pools in v0.3, "every promise enforced or deleted" honesty in v0.35, the payment-provider
   decision (refunds/chargebacks included) in v0.5, self-signup + abuse brakes in v0.6–0.9.

### ✅ v0.0 — Takeover *(July 3, 2026)*
~23k lines inherited: architecture sound (Panel + root Agent, SQLite) but insecure
(open TCP agent, SQL injection, no authentication) and a UI full of fake data.
Decision made: continue, no rewrite.

### ✅ v0.1 — Secure Core + Proven Golden Path *(July 3–10, 2026 — historical v0.1.0 milestone)*
Eight days, four fronts, all pushed:
- **Security (Phase 0):** agent behind Unix socket + token · session identity (argon2id) + 2FA/TOTP ·
  SQL injection cleanup · CSRF/headers/rate limit · gosec highs closed · leaked passwords neutralized.
- **Hosting core (Phases 1–3):** domain types (php/static/node/proxy/redirect) + subdomains ·
  real auto-renewing SSL · authoritative DNS (PowerDNS/SQLite sync, DNSSEC, DANE) ·
  full mail stack (TLS+SNI, authenticated submission 587/465, DKIM signing, server policy,
  deliverability health screen) · databases v2 · one-click WordPress · cPanel importer v1 ·
  accounts (admin/reseller/customer, plans, quotas, impersonation) · entitlements + WireGuard VPN ·
  scheduled backups with retention · audit log · firewall (default-deny) · service uninstall ·
  unattended security patches · managed vendor repos (PGDG version choice).
- **Operations (Phase 2):** `install.sh` (one command → login screen) · snapshotting `update.sh` · `rollback.sh` ·
  systemd units · **golden path proven end-to-end on Ubuntu**: clean install → domain → HTTPS →
  own DNS answering the world → DKIM-signed mail in Gmail's INBOX.
- **Product & design:** Plesk-density UI, light/dark, TR+EN · design system on claude.ai/design
  (design loop: describe → agent draws with real components → filter → ship) · self-hosted brand fonts ·
  the new scale on every page · live dashboard with a setup journey.
- **Alpha operating model (D-008):** the operator drives the panel like a real customer; every wall they
  hit becomes a product fix. ~20 real bugs found and shipped this way in two days.

**Exit criterion met:** golden path proven end-to-end (Ubuntu) · the panel carries its own updates · the alpha model works.

### 🔶 v0.2 — Alpha Complete: The Debian Re-Proof *(historical milestone; current priority above)*
The same golden path, re-proven on the production VPS (Debian 13) **entirely with panel clicks**:
- ✅ Panel-only install (zero extra packages) · ✅ PowerDNS installed from the panel ·
  ✅ honest management page (config visibility, working repair)
- ⏳ Next clicks: auto-repair → first domain → panel Let's Encrypt certificate →
  DS record at the registrar → web server + live site → mail stack → **Gmail INBOX from Debian**
- Remaining alpha rough edges as they surface + `autodiscover` (mail client auto-config)
- External blocker: the domain suspension at the registrar (operator's task)

**Exit criterion:** a visitor can open `https://celikpanel.cloud` and mail sent from it lands in
Gmail's INBOX — every configuring click in the panel, none in a shell.

### 🩺 v0.2.5 — Debt Payment (the Autopsy Prescription) + Foundation Stones
The July 11, 2026 forensic audit ([AUTOPSY](docs/AUTOPSY.md)) surfaced live breaks and structural debt;
decision: **refactor, not rewrite.** B0 (stop the bleeding: dead TypeID constants, broken Databases page
for non-admins, dead code) closed the same day. The rest in order: **B1** one API (v2→v1, tenant scope
from auth, OpenAPI + generated client) · **B2** route+authz table · **B3** the catalog as sole owner of
service knowledge · **B4** UI discipline (one Button/fmtBytes/modal) · **B5** golden-path smoke CI.

The foundation stones of the three new requirements are laid on this step **not as separate work but as
natural extensions of B1–B5** (added later, they would all break a second time):
- **B1 addendum — the error contract:** all error bodies move to `{code, message, hint?, action?}`.
  `code` is a machine-readable constant (e.g. `DNS_SERVER_REQUIRED`), `hint` resolves via i18n keys in
  the frontend, `action` can be an in-panel link ("Install PowerDNS" → /services). Every deliberate
  refusal is coded: the D-009 409, quota 409s, conflict groups, the entitlement 402. One `ErrorBanner`
  component in the frontend; the error body is defined in the OpenAPI schema — the generated client is
  born right once.
- **B1 addendum — opening the way for Databases self-service:** server registration stays admin;
  DB/user CRUD endpoints open to customer+reseller under tenant scope; the temporary admin lock in
  `nav.ts` lifts; the phpMyAdmin proxy verifies ownership. (The real precondition of v0.3 — this is why
  the hard constraint exists.)
- **B2 addendum — fail-closed roles:** a request whose user record can't be read never proceeds with an
  empty role (today `middleware.go` continues with Role=''). On top of the route+authz table, a
  **role×endpoint matrix test**: with the `--demo` seed accounts, every (endpoint × admin/reseller/
  customer/anonymous) cell is verified against the expected 200/403/404; an endpoint not in the table
  fails the test.
- **B3 addendum — Setup Journey honesty:** journey steps read real service state from the catalog
  (installed + enabled + running), not package presence. Field proof already exists: the dormant bind in
  Hostinger's Arch image counted as "DNS installed: Done" (July 16). That scenario enters B5 smoke as a
  regression.
- **B3 addendum — catalog kinds + an "installed-first" default (Jul 20, D-010):** `ManagedService` gains
  `Kind` (service/runtime/tool) and `Role`; php-fpm and a new **node** entry become `Kind=runtime`,
  phpMyAdmin/phpPgAdmin become `Kind=tool`. Row rendering branches on `Kind` and the
  `Daemonless = len(SystemNames)==0` heuristic is deleted (it marks three different things today).
  **Versions are not rows; they live inside the row** (a version drawer) — list explosion is cut at its
  source. The Services page becomes installed-first: "hide not installed" defaults ON, categories
  collapsed, search always spans the whole catalog and overrides both. No separate `/runtimes` or
  `/apps` page.
- **B3 addendum — versions first-class + Node declared in the catalog:** one agent contract,
  `Agent.ListServiceInstances(id)`, returns Version/Unit/Path/Managed/SizeBytes per instance
  (`DetectInstalledPHPVersions` and `ListNodeVersions` are its first two implementations); the
  `extractVersion` switch and the `"default"` sentinel go. **The Node.js capability already exists in the
  code** (`runtime_rpc.go`, `app_rpc.go`) but is not declared in the catalog — this is visibility work,
  not new code. The node entry declares its web-server need via `Requires` (the reverse-proxy requirement,
  today expressible nowhere, becomes declarative).
- **B3 addendum — real multi-PHP (Sury):** D-002 claimed "✅ built" but only half was — detection and
  per-site selection work, multi-version INSTALLATION does not (`php-fpm` has no `Repo`, and no line in
  the codebase mentions `sury`). The existing `ManagedRepo` mechanism (PGDG) is applied to php-fpm:
  side-by-side `php8.x-fpm` becomes installable from the panel on Debian/Ubuntu; on Arch the panel
  honestly says "the distro's single version". The "a picker with nothing to pick" state ends.
- **B3 addendum — one address for runtime installs + an ownership ledger:** `AdminNodeInstall`
  (HostingTypePanel) is deleted; install/remove lives only in the Services version drawer (version
  endpoints parameterized — no Hestia 5050). The free-text semver box goes; the agent fetches the LTS
  list (3-5 named choices). The "system interpreter" escape hatch is removed — the panel runs only what
  it installed. A `site_runtimes` ledger + `RuntimeUsage`/`Dependents`: a version/service in use cannot
  be removed, returning a coded refusal (`RUNTIME_IN_USE`, `SERVICE_HAS_DEPENDENTS`) with the blocking
  site list (today php-fpm can be removed in one click while 40 sites use it).
- **B3 addendum — one source for project types + Node selectable at creation:** `CreationProjectTypes`
  (3 types) and `validProjectTypes` (5 types) derive from one `ProjectTypes` table. Add Domain gains a
  "Node.js application" card (domain + version + start command; the port is automatic). Preflight checks
  read from that table; the web-server requirement for node also returns a coded refusal **before
  persisting** — today's asymmetry ("disable the button for PHP, but for Node save and blow up in the
  agent") becomes impossible at code level. Running apps are counted under the Node runtime row
  ("3 apps · 1 failing") and link to their domain.
- **B4 addendum — the help layer's atom:** one Tooltip/InfoTip component in `ui.tsx` (HelpCircle +
  i18n'd explanation, keyboard accessible); the existing 6 Info callouts and ≥10 critical "what is
  this?" fields (DNSSEC DS, DKIM, catch-all, SNI…) migrate to it. The one obvious way to add a new tip
  is this component.
- **B4 addendum — i18n discipline:** a lint that catches bare strings in JSX (the "Coming soon..." in
  App.tsx goes; the vsftpd placeholder either becomes an honest i18n'd EmptyState or drops from nav) ·
  an en.ts/tr.ts key-parity check (`tools/check-i18n`) in CI — a missing key can't silently fall back
  to English.
- **B5 addendum — the framework-name CI gate (D-011):** grepping Go sources for
  `laravel|symfony|django|nextjs|ghost` must return zero matches (i18n strings excluded). A rule living only
  in Markdown will not survive two years; once an enum constant / DB column / API value / systemd unit name
  carries a framework name, the catalog is implicitly born and becomes irreversible because it persists in the DB.
- **Version singularity + CHANGELOG:** annotated git tag (first candidate v0.2.0) · the version is baked
  into both binaries via `-ldflags`, served from `/api/v1/panel/version`, and the hard-coded "v0.1.0" in
  Layout.tsx is deleted · CHANGELOG.md + CHANGELOG.tr.md start in Keep-a-Changelog format; `update.sh`
  prints "changes: CHANGELOG.md" on exit.

**Exit criterion:** AUTOPSY B1–B5 closed · the role×endpoint matrix runs in CI and no endpoint returns
200 for anonymous/empty-role · all deliberate 4xx checks are coded and ErrorBanner translates them ·
`panel --version`, the UI footer and the git tag say the same string · user-visible non-i18n English
strings in web: 0 (lint in CI) · as customer: create DB → open phpMyAdmin → accessing someone else's DB
is 404 (all three in B5 smoke) · **on a clean server the Services page shows at most 4 rows** (nothing
uninstalled is drawn) · the only way to install a Node version in the panel is Services
(`AdminNodeInstall` is absent from the codebase) · Add Domain creates a working Node site in one form (no
"create static first, then switch type" step) · on Debian a second PHP version installs from the panel and
is assigned to a site (Sury), while on Arch the same screen honestly says "the distro's single version" ·
attempting to remove an in-use PHP version/service returns a coded refusal listing the blocking sites ·
the project-type list lives in one file; every criterion verified on both test servers.
**Hard constraint: v0.3 cannot start before B1 is done.**

### 🚨 v0.2.6 — The Trust Floor *(new step, 25 Jul 2026)*
The code audit run while preparing this roadmap found **three live data-loss / dishonesty defects**.
They come before every other feature: a panel cannot be sold until someone can entrust a paying
customer's website to it. All three were verified in the code, not guessed.

**Three holes in the floor:**
1. **A "Full" backup contains no databases.** `createFullBackup` falls through to the files backup,
   with its own comment admitting it (*"For now, just backup files"*). An operator who takes a "Full"
   backup before a risky change cannot get the database back — silent data loss dressed as a safety
   net. For the same reason, restoring a `full_` archive returns only files.
2. **Restore can overwrite the wrong database.** The target name is derived by splitting the file
   name on underscores and taking the first part: a backup of `wp_site1` is restored into a database
   called `wp`. Underscores are common in database names, so this means **overwriting another
   customer's data**.
3. **Install never checks whether the service started.** The result of `systemctl enable --now` is
   discarded and success is reported unconditionally. The constitution's first rule — "installed
   means working" — is not measured at the one moment that decides it.

**Four structural gaps in the floor:**
4. **Template fixes never reach existing sites** (config drift, AUTOPSY section C). Two closed
   security findings — `.env` served as plain text and PHP source offered as a download — are still
   live on every site created before the fix. There is no "regenerate every vhost" path.
5. **Four site settings never reach the server.** Document root, www/https redirect, HSTS/force-HTTPS
   and domain aliases are written to the database and never to nginx. The operator changes a setting,
   the screen confirms it, and the server keeps serving the old one.
6. **Removing SSL does not regenerate the vhost** — it arms an outage for the next reload.
7. **Apache takes the web-server seat with no Apache writer.** The only vhost generator is nginx's
   (`internal/services/nginx_generator.go`; the template directory contains only `nginx/`). Installing
   Apache blackholes port 80. Until the writer exists, the row must refuse honestly.

**Exit criteria:** a "Full" archive opened by hand CONTAINS a database dump and every archive carries
its own manifest · the restore target is read from the manifest instead of guessed from the file name
(an underscored name lands in the right database on both servers) · a snapshot is taken before every
restore · install does not say "installed" when the start failed, and shows the journal tail as its
reason · the four site settings changed in the panel are measurable on the server · `nginx -t` passes
after SSL removal · one vhost writer remains and a "regenerate every site" action fixes existing sites
too (both old security findings close on pre-existing sites) · the Apache row is refused with a coded
reason while no writer exists · CI boots a real panel and runs the smoke scripts for these criteria.
**Hard constraint: v0.3 cannot start before this step is done.**

### v0.3 — Multi-Tenant Reality
Selling to more than one tenant without embarrassment. Four legs: customer and reseller can live on
their own; the plan/subscription machine can express "free tier + paid plan" **from entry to exit**
(cancellation as first-class as purchase); the essentials a cPanel emigrant looks for in week one are in
place; production trust is done before the first real tenant.

**Customer and reseller first-class:**
- The customer sees their own subscription: `GET /api/v1/my/subscription` (on B1 tenant scope) — plan
  name, quotas, live usage (domain/DB/mail counts + measured disk). A "My plan" card on the Dashboard:
  usage bars, warning color above 80%, an "Upgrade" button. A 409 quota error is consistent with the
  numbers on screen.
- Password recovery: single-use, 15-minute, argon2id-hashed token; mail from the panel's own MTA.
  E-mail verification arrives — no reset is sent to an unverified address.
- Invitation flow: password optional at user creation; without one the account opens "pending" and a
  first-password link goes by mail. A reseller never sees or relays a customer's password on any channel.
- Password change and reset drop all of the target's other sessions (completing the "leaked password
  neutralized" promise — today an open session survives a password change).
- Impersonation is accountable: `impersonate.start/stop` written to audit_logs; actions under
  impersonation carry an `acting_as` field marking the real operator; a persistent "Viewing as X — exit"
  bar at the top of the panel.
- **Reseller collection powers:** a reseller can call suspend/resume, "mark paid" and plan change for
  subscriptions in their own tree (B1 tenant scope filters); all of it lands in audit with `acting_as`.
  The reseller also sees their customer's subscription + payment state. A reseller who can't cut off a
  non-paying customer forwards collections to the operator — "reseller first-class" is half a promise
  without collections.
- Role-aware onboarding (the existing journey card pattern, no library): for the customer "first domain →
  SSL → first mailbox → connect your client"; for the reseller "plan → first customer → subscription".
  Tracks live completion, disappears when done.
- Per-page descriptions: one-two sentences TR+EN for 12 routes + 8 domain tabs (`pages.<id>.desc`).
  A "Why?" explanation at the 5 constraint-producing spots (D-002, D-003, D-009, conflict groups, pkg
  support) — texts consistent with the DECISIONS records; a constraint never hits as an unexplained wall.

**The plan and subscription machine (the free tier's foundation):**
- Prices on plans: `service_plans` gains `price_cents, currency, billing_period, is_free, is_public,
  sort_order, vat_included`. The admin defines "Free — 1 domain, 0₺" and "Pro — 10 domains, X₺/mo" from
  the panel; product prices move from code constants to the DB. The customer sees their plan's name and price.
- **Offering ledger (D-017 / the missing link in D-014):** `plan_offerings` uses one canonical namespace:
  `component:<id>[:<version>]`, `integration:acme:<id>`, and `product:<id>`. Selector and action endpoints
  must enforce the caller's effective offering set, with coded `NOT_OFFERED` refusals and audit records.
  Existing plain Store IDs need an explicit backward-compatible data/API migration; do not rename them ad hoc.
- **The period model** (the answer to "I upgraded — what am I paying?"): subscriptions gain
  `current_period_start/end`; the rule is the simplest honest one and goes to DECISIONS — an upgrade
  starts a new period immediately (no proration, declared openly); downgrades and cancellations apply at
  period end; `expires_at` derives from the period edge. The v0.5 webhook extends these fields — no
  provider integration is built on top of an undefined term.
- Subscription suspension produces real effect (today `status`/`expires_at` are dead fields): on a
  suspended/expired subscription new resources are 403, vhosts flip to a reversible "account suspended"
  page, mail delivery stops (mailboxes are not deleted). Subscriptions past `expires_at` are flipped to
  expired by a daily loop + a grace-period field. A manual "mark paid" button drives the same machine —
  the payment-provider decision is v0.5; the machine works from day one.
- **Cancellation is first-class** (the subscription form of "data is never held hostage"):
  customer-triggered "cancel at period end" (`cancel_at_period_end`); automatic downgrade to Free at
  period end. If usage exceeds the Free quota the machine doesn't deadlock: **forced-downgrade mode** —
  nothing is deleted, the excess is frozen (new resources 403 + excess vhosts get the suspension page) +
  a list of the overflowing resources + an X-day wind-down period + a notification mail.
  `subscription.cancel` lands in audit. (The same mode drives the v0.6 trial expiry — an unattended
  downgrade can't hit a 409 and stay Pro forever.)
- Plan change (upgrades are monetization's main flow): `PUT /api/v1/subscriptions/{id}/plan` — quotas
  are re-copied from the plan; on a **human** downgrade, if current usage > new quota then 409 + the list
  of overflowing resources; in **unattended/forced** mode, the freeze rule above. `subscription.plan_change`
  in audit. A customer's "Upgrade" request initially produces a notification to the operator.
- **The payments ledger** (even manual mode leaves a trace): a `payments` table
  (subscription_id, amount_cents, currency, period, method=manual|provider, marked_by, created_at).
  "Mark paid" writes to it; the v0.5 webhook feeds the same table. The customer sees a payment history
  under the "My plan" card + a printable simple receipt. "What did I pay, what did I get" is answered
  from the panel.
- **Time-based notifications** (the cheapest collections tool): mail from the panel's own MTA to the
  customer (and the reseller, in reseller scenarios) at `expires_at`−7/−3/−1 days and at grace start; a
  "why + how to reopen" mail at suspension. The customer learns of the suspension from their inbox, not
  from their visitors.
- **The reseller pool is a plan type** (a quota with a commercial life): `reseller_pools`
  (max_customers, total disk/domain/DB) binds to the reseller's plan — pool sizes + price are written in
  the reseller plan; the reseller version of the "Upgrade" flow grows the pool. When a subscription
  opens, the reseller tree's total commitment is compared to the pool; on overflow 409 + remaining-pool
  message; a usage bar in Users. **The chain rule** (to DECISIONS): if a reseller is suspended, new
  resources in their tree are 403, but existing customer sites/mail live until the end of grace — an
  innocent end-customer is not blacked out instantly for their reseller's debt.
- Reseller-owned plans: the dead `service_plans.owner_id` comes alive — a reseller builds their own
  plans (quotas can't exceed their pool), sees global + own plans in the list, assigns only to their own
  customers; "apply to subscribers" copying respects owner scope.
- **Licensed products and the resale chain (D-012, Jul 20 — third parties in scope from the start):** an
  entitlement becomes a **pool** like disk; the `reseller_pools` pattern extends to products (admin quota →
  reseller → customer; the admin may also sell directly to a customer). The product definition gains
  `license_model {server|seat}` + `seat_unit {mailbox|site|subscription|server}` — under *seat*,
  over-allocation is real money and a licence breach, so the pool is enforced hard (a coded refusal, not a
  warning). The licence key is sealed with A4's `enc:v1`. A price stops being one number (vendor→admin,
  admin→reseller, reseller→customer; the same shape as reseller-owned plans). Visibility follows
  entitlement: if the reseller did not buy it, their customers never see it (a reseller may switch on a
  "buy" prompt). An entitlement cannot be sold for a product that is not installed → coded refusal.
  Revocation follows the SAME rule as subscription suspension (new allocations 403, existing usage lives to
  the end of grace, no data deleted). **The honesty limit is stated in the UI and the docs:** the panel
  enforces only its own allocation records; the vendor may count differently (a reconciliation view is
  shown, but the invoice is the vendor's truth) and **the right to sublicense is between the operator and
  the vendor** — the panel does not verify it and does not claim to.
- The billing ledger: `plan.create/update/delete`, `subscription.plan_change`, `subscription.cancel`,
  `subscription.suspend/resume`, `quota.exceeded` audit events — "when and by whom did this quota
  change" is a dispute question; it is never unrecorded.

**Hosting essentials (a cPanel emigrant's first week):**
- FTP (vsftpd) end-to-end — with criteria: per-domain accounts, chroot to the site user's docroot,
  **FTPS required** (plain FTP refused — security is the default). Proof: connect with FileZilla →
  upload → the live site changes; an escape attempt from chroot fails.
- Webmail (Roundcube) — with criteria: one-click install from the catalog; `webmail.<domain>` vhost +
  Let's Encrypt + Dovecot wiring automatic. Proof: a mailbox created in the panel sends mail to Gmail
  from webmail and reads the reply, without ever touching a shell. (Roundcube is not "for the panel" but
  "a service the panel installs" — the no-external-dependency rule is untouched.)
- File manager polish — three measurable items: (1) upload-and-extract zip/tar.gz + compress-and-download
  selection, (2) in-place text editing (ownership/permissions preserved), (3) view/change permissions
  (warning at 777). Proof: a WordPress theme zip installed via the file manager alone shows on the site.
- Noisy-neighbor brake: a systemd slice per site/subscription (CPUWeight + MemoryMax as plan fields;
  a field only arrives together with its enforcement — no dead fields are born). PHP-FPM pools and
  `celikapp-*` units attach to their slice; no CloudLinux license required. Proof: with one tenant
  running an infinite PHP loop, the neighbor site opens in <1 s.
- OS-level disk enforcement (the ROLES deferrals) · the cPanel importer proven with a **real** customer
  archive (DB users included) · WordPress Toolkit depth (updates, hardening, clone/staging).
- **Framework hosting primitives (D-011, Jul 20):** the four real blockers to hosting
  Laravel/Symfony/Django without a catalog entry — none of them framework-specific, all of them missing
  *generic* capabilities: (1) **docroot subdirectory selection** — pinned to `public_html` today; the
  dropdown lists PATH values, not framework names (`(root) | public | public_html`). (2) **A run-as-site-user
  command endpoint** — to run `composer install`, `artisan migrate`, `npm ci` (today `composer` appears zero
  times in the codebase; the user is pushed to SSH). Streamed output, timeout, audited. (3) **Long-running
  processes (queue workers)** — three independent blocks today: the `RunAsUser: "www-data"` constant, the
  `req.Port <= 0` rejection, the `project_type == "node"` lock; the `celikapp-*` unit abstraction must also
  carry a portless, site-user worker. (4) **Site cron** — the scheduler is not a separate concept, it is an
  ordinary crontab line. On top of these, a **preset**: a button that PRE-FILLS the form with a framework's
  defaults (not a type, not an installer); it is subject to D-011's structural purity test — a preset needing
  one new field or one `if framework ==` branch is rejected, and passing 3 presets opens a strategy debate.
- **DNS provider abstraction (D-009 re-weighing + Jul 18 operator decision):** DNS must be a CHOICE, not
  an imposition. The panel already computes the full record set and writes it to one place (its own
  PowerDNS); that "writer" becomes pluggable — three backends, operator's choice (possibly per domain):
  (1) **Self-hosted PowerDNS** (default, zero-dependency: for those who want everything in one box — the
  panel is authoritative, ns1/ns2 are this server);
  (2) **Cloudflare-class managed DNS** (the operator provides a DNS-edit-scoped API token; the panel writes
  the SAME record set to the provider's API instead of PowerDNS SQL; creates the zone if missing). **The
  recommended path for security** and the operator's Jul 18 observation: :53 isn't exposed on the box,
  Cloudflare absorbs DDoS, the single point of failure is gone. The honest core counterpart of Plesk's
  "Cloudflare DNS Integration" extension;
  (3) **External/manual** (the panel writes nothing; a "enter these records" list + the live verification
  from mail-auth). Everything downstream (mail-auth records, HTTP-01 certs, the panel hostname) works
  unchanged — only the writer differs, the computed record set is identical. **The ONE un-automatable step
  is stated honestly:** the registrar's nameserver delegation (pointing celikhost.com's NS at Cloudflare
  or at this server) exists in no provider API; the panel shows + verifies it, the human makes that one
  click at the registrar. The decision (which backends, which default, the recommendation text) goes to
  DECISIONS; the abstraction seam + paths (1) and (3) in v0.3; the (2) Cloudflare backend in v0.4 (see the
  managed DNS backend).
- **Panel identity — guided hostname + certificate (Jul 18 field gap):** making the panel's own name
  (e.g. `boston.celikhost.com`) resolve was NOT designed — on the test servers a non-operator hand (a
  record added from ANOTHER server's panel) closed it; that is the hidden manual step D-008 forbids. The
  panel must handle its own hostname with the same three honest paths as adding a domain: (a) **if this
  panel serves the parent zone itself** → one-click write the A record into its own zone (single-server,
  the generalization of the zone template seeding its own FQDN); (b) **DNS is external / on another
  server** → show "add this A record: `<host>` → `<IP>`" and wait, via the live DNS check from mail-auth,
  until it resolves, then offer the certificate; (c) **already resolves** → straight to the certificate.
  The certificate flow (v0.2) sits on top of this pre-step — the "install.sh → login → real certificate"
  chain no longer has a manual DNS gap. Cross-server auto-registration (registering a sibling's name in
  the zone-authority server) belongs deliberately to the multi-server feature (post-1.0) — it needs an
  inter-panel trust model; until then path (b) serves N servers honestly.

**Production trust (required before the first tenant):**
- Secret encryption pulled forward: A4's proven `enc:v1` mechanism extends to TOTP secrets and the
  private keys the panel stores (DKIM, WireGuard); legacy rows sealed idempotently at boot. (Only the
  external-audit verification remains in v0.5 — the first tenant's 2FA secret doesn't wait months in
  plain text.)
- Per-tenant rate limits: expensive endpoints (certificate issuance, backup trigger, import, bulk DNS
  writes) protected by subscription-keyed limits; a Let's Encrypt failed-attempt counter + an honest
  "approaching the LE limit" warning — one tenant's loop can't block everyone's certificates.
- Migration discipline (expand/contract): a destructive schema change splits across two releases (add +
  double-write in N, remove in N+1) — rollback loses no data. Two CI tests: the full chain onto a clean
  DB + the current chain onto a populated v(N−1) fixture; `rollback.sh` reports the number of rows
  written after the snapshot and asks for explicit confirmation; the sentence "rollback loses changes
  made after the snapshot" is documented.
- CI security gates: `gosec` and `govulncheck` on every PR; networked dependency audits require explicit
  operator authorisation because they disclose package names and versions to the configured registry; exceptions are
  `#nosec` + reason. (The v0.5 external audit is met with these gates' monthly green history.)
- A written promotion ritual (OPERATIONS.md): (1) CI green → (2) `update.sh` + golden-path smoke on both
  test servers (boston/Debian, frankfurt/Arch) → (3) production. Channels become explicit: main=edge
  (test servers), tag=stable (production runs only tagged commits).
- `release.yml`: on a `v*` tag push, `make dist` in CI → SHA256SUMS → tarball+checksum+CHANGELOG section
  automatically to the GitHub Release.

**Exit criterion:** one reseller + two customers run **one week self-service** — password reset,
invitations, quota views, DB, FTP, webmail included; operator touches: zero · the admin defines Free +
Pro plans from the panel, one subscription moves to Pro in a single call, the audit record lands · a
cancelling Pro customer automatically drops to Free at period end; resources over quota frozen and
listed, no data deleted · a subscription near expiry receives the −7/−3/−1 mails; a suspended one
receives the "why + how to reopen" mail · every "mark paid" lands in the payments ledger and the
customer sees their receipt in the panel · a suspended subscription serves the suspension page within
60 s; resuming loses zero data · a reseller with a 10 GB pool cannot open two 6+6 GB subscriptions (the
second is 409); a reseller suspends their non-paying customer and reopens them with "mark paid" on their
own · a real cPanel account migrates in one click · the external-DNS decision is recorded in DECISIONS ·
the v0.3.0 tag produced a downloadable release without a human hand.

### v0.35 — Plan Honesty: No Dead Fields
A short step. Every promise that exists in schema/catalog but is not enforced is either enforced or
deleted — the honesty rule's plan form. The paid tier isn't "done" until every line of a sold plan is real:
- `bandwidth_quota_mb`: enforce or remove. Enforcement: a subscription-level monthly counter from usage
  measurement (reset at period start); nginx logs count only web traffic — that mail/FTP are excluded is
  honestly written in the plan text.
- The overflow policy — the single answer to "when does the limit bite": per plan
  `enforcement ∈ {block_new, notify, suspend_writes}`; mail to customer + operator at the 80% and 100%
  thresholds; a quota row in the Dashboard's "Needs attention".
- Mailbox quota: `mailbox_quota_mb` + the Dovecot quota plugin (the existing file-based pattern,
  idempotent full-state push). `business_email` raises this limit — the product's first real gate.
- Product gates: every product listed in Addons is either wired to at least one `requireEntitlement`
  gate or cannot be purchased. `extra_ip` plumbing stays "coming soon" until v0.5; `firewall` leaves the
  catalog until a customer-visible feature exists. No "for sale" product that works without purchase remains.
  **`app_installer` is brought back to reality (D-011):** today's "WordPress *and other apps*" sells a
  one-entry list as a plural plan feature — it shows sales an empty bucket to fill, and once the list is bound
  to a plan feature, deleting an entry becomes a contract breach. The product becomes "One-click WordPress
  install"; the plural wording goes.
- `additional_user` becomes a real feature: bound to a customer account (`parent_id`), resource-scoped
  permissions via `user_permissions` (domain list + file/mail sub-permissions), its own login. (The CHECK
  widening and the honesty of the dead role branches in the frontend happen in v0.2.5/B2.)
- The user-detail view: one screen with a customer's subscriptions + quota usage, domains, entitlements,
  last login (`users.last_login_at`) and last 10 audit rows — "why is this customer getting 409" doesn't
  tour four screens. Admin sees all; a reseller sees their own tree (the screen of v0.3's collection powers).
- Cron reliability: per job, last run time + exit code + a tail of the last output; on a failing job,
  mail to the domain owner (the existing mail stack, no new dependency).

**Exit criterion:** not one dead quota/state field between schema and enforcement (proven with a
field-by-field checklist) · a test subscription reaching 80% gets mail within 5 minutes; at 100% the
policy applies · the 101st MB into a 100 MB mailbox is refused with "Quota exceeded" · every Addons
product gated or unpurchasable · an additional user sees only the permitted domain's tabs · a cron
deliberately exiting 1 shows red in the list and lands in its owner's INBOX.

### v0.4 — Operational Trust
What the operator needs at 3 a.m.:
- Monitoring + alerts (service down, disk full, certificate error → mail/webhook) · log viewer in the panel
- **Metric history (from the Plesk comparison, Jul 17):** today's cards show an instant value, not a
  story. A lightweight sampler in the agent — CPU/RAM/disk/traffic every N seconds into a SQLite ring
  table, old data auto-downsampled (NO external dependency: no Prometheus/Grafana, the constitution
  holds). Sparklines on the dashboard cards (cards stay quiet); clicking a card opens a 24-hour / 7-day
  detail chart. Alert thresholds read the same data — charts and alarms are two faces of one substrate.
  Multi-location external uptime monitoring is deliberately out of scope: the honest answer is the
  heartbeat + "use UptimeRobot/360".
- **The alert channel's own health:** alerts go via two independent channels, mail AND webhook (if mail
  can't enter the queue it falls to webhook) + an outward heartbeat — the panel pings an external
  endpoint the operator chose every N minutes; when it stops, the alarm rings FROM OUTSIDE. The most
  likely failure is the death of the channel that carries the alert.
- Remote backup targets (S3/FTP) + restore drills as a product feature — **with two hardenings:**
  (1) **Panel-state disaster backup:** SQLite (consistent copy via the online backup API) + `secret.key` +
  DKIM/WireGuard keys + panel certificates in one archive, to the remote target with the same retention
  as domain backups. Losing `secret.key` = every sealed secret irrecoverable; "domains in backup but the
  panel's brain missing" is not accepted. (2) **Client-side encryption:** every archive leaving for a
  remote target is encrypted in the panel; the backup key is kept separate from `secret.key` and shown
  once at setup — the "backups unreadable without the key" honesty is written in the UI.
- **Customer self-service restore:** from the backup list, full-site / single dir-file / DB dump
  restores — with a confirmation modal + audit record. The most expensive answer to "will YOU solve
  every user's problem?" is restore; at 3 a.m. the customer reverts their own mistake themselves.
- **The secondary-DNS truth:** today ns1/ns2 point at the same machine (a single point of failure); a
  secondary PowerDNS (AXFR) on a cheap second VPS, or honest documentation (added July 11)
- **Managed DNS backend (Cloudflare-class) — the concrete provider for v0.3's abstraction:** a "DNS
  provider" choice in Settings; the Cloudflare backend = a scoped API token + zone auto-creation + a
  second writer on the `syncZoneToDNS` seam (same record set, different target). This is also the
  cleanest answer to the secondary-DNS single-point problem: handing DNS wholly to Cloudflare is simpler
  and safer than standing up AXFR on a second VPS. The panel never opens :53; by "security is the
  default" it RECOMMENDS this path but does not impose it (self-hosted PowerDNS stays the zero-dependency
  default for those who want it). The registrar NS delegation is shown honestly as a manual step +
  verified. This is NOT an external dependency of the panel itself — it is an operator-chosen optional
  backend (like the MariaDB↔PostgreSQL choice); the token is the operator's, and the panel runs fully
  offline.
- One-click panel self-update in the UI (update.sh's front end) · WebSocket live notifications
- **The update chain hardens:** the release-binary channel becomes primary — `update.sh` downloads the
  release tarball, **verifies a signature** (minisign/cosign; public key baked into install.sh, rotation
  plan written), verifies SHA256, skips the build step. No Go/Node toolchain needed on production
  (attack surface + OOM on small VPSes + bit-level drift close all at once); `--from-source` remains for
  dev/test servers. On verification failure: stay on the current version + "Needs attention" + audit record.
- **Post-update self-check:** an automatic smoke at the end — panel HTTP 200 + login render + agent
  socket ping + `PRAGMA quick_check`; if anything remains the output says "rollback.sh recommended", and
  the one-click flow offers a rollback button.
- **The failure matrix — proof that "panel dead, hosting alive":** panel process killed → web/DNS/mail
  keep serving (measured by test), the panel comes back via `Restart=on-failure`; a "break glass"
  runbook (diagnosis steps over SSH when the panel won't start) is written into D-008 as the emergency
  exception.
- **CelikPanel→CelikPanel migration:** an account-level export archive (domains + docroot + DB dump +
  maildir + DNS zone + DKIM key + subscription/quota metadata in one signed tar); on the target server
  the cPanel importer's inspect→confirm→apply flow recognizes this format too. The full form of "data is
  never held hostage"; changing servers is hosting routine.
- **Visitor statistics (minimal, deliberately bounded):** traffic measurement already reads the nginx
  access log; the same pass extracts daily hits / unique IPs / top 10 pages / top 10 referrers into a
  card on the domain Overview. Full analytics (sessions, geo, real-time) is out of scope — the honest
  answer: "put Plausible/GA on your site".
- **Audit integrity:** write failures are counted and surface in "Needs attention" (without blocking the
  action, but never silent); configurable audit retention + pruning.
- **Active sessions:** a session list in Settings (created, last used, IP) + single/bulk termination;
  an admin can drop a target's sessions from Users.
- **Clean start:** the panel marks catalog services it did not install itself as "foreign" (any catalog
  service with no `service.install` audit-log entry) and offers removal with the operator's consent —
  adopt or evict, the mirror of the Import philosophy. Field proof (July 16): Hostinger's Arch image
  shipped a dormant bind; the setup journey counted "DNS installed: Done". Builds on B3.
- **Dashboard SSL/TLS summary** (from the Plesk comparison, July 17): expiring-soon / valid /
  no-certificate counts in one card — the "certificate silently dies in 90 days" class becomes visible
  on the panel's face
- **Dashboard Mail Queue card** (from the Plesk comparison, July 17): Total/Deferred/Held plus one-click
  queue clear — the first place an operator looks at 3 a.m.
- **Self-diagnosis:** the operator's July 17 question is the design bar — "will YOU solve every user's
  problem?" The panel must check by itself the classes we diagnosed by hand: does the DNS delegation
  actually point at this server, **does the panel's own hostname resolve to THIS server** (Jul 18: the
  boston.celikhost.com record lived in frankfurt's zone, boston had no idea — that coupling was
  invisible), does the certificate renewal timer actually run, can the service config actually start the
  engine. A finding = a "Needs attention" row + one-click repair (the honest counterpart of Plesk's
  Repair Kit)

- **Catalogue widening — Python, databases on Arch, the migration lever (25 Jul 2026):**
  - **Python as a runtime.** There is **no Python in the panel today** — not a catalogue entry, not a
    line of code; the comment in `hosting_handlers.go` says "so go/python can be added without a table
    rebuild", but the entry was never opened. The three primitives Node uses already exist and are
    largely generic: a per-site systemd unit (`ApplyAppUnit`/`ControlAppUnit`/`AppUnitStatus`/
    `AppUnitLogs`), the reverse proxy in front of it, and the version drawer. Python adds three things:
    a **per-site virtual environment (venv)**, an **application-server choice** (gunicorn/uvicorn — the
    WSGI vs ASGI split is a product decision and cannot be hidden), and a "Python Application" card in
    Add Domain. **No use of the system python3:** the "system interpreter" leak deliberately removed
    for Node is not reopened here — the panel only runs what it installed itself. Django/Flask/FastAPI
    hosting is the equivalent of cPanel's "Setup Python App" and the place most free panels do badly;
    it is the largest market widening that requires no new concept.
  - **Databases on Arch.** MariaDB and PostgreSQL are not offered on Arch at all, because the catalogue
    has no "post-install initialisation" field (there is no way to express `initdb` /
    `mariadb-install-db`). **One catalogue field** opens both components, closes two cells in the
    distro matrix, and makes one-click WordPress possible on Arch. This is the measurable test of the
    "no OS lock-in" claim.
  - **DNS zone import/export (+ CAA).** Nobody switches panels without a path in; zone transfer is the
    cheapest migration lever, and owning our own authoritative DNS makes it structurally easier here.

  **Exit criteria:** on both distros a Python version installs from the panel and a single Add Domain
  form brings up a working Django/FastAPI site (venv per site, unit running, reverse proxy correct) ·
  MariaDB AND PostgreSQL install from the panel on Arch and the first database is created · those
  three cells in the distro matrix are no longer empty · a cPanel zone file imports and the domain
  answers queries correctly.

**Exit criterion:** a killed service alerts within a minute; a server with its plug pulled produces an
**external** alarm within 5 minutes · the restore drill's definition: on a clean VPS, `install.sh` +
panel-state restore + domain backups bring the full server up and DKIM-signed mail lands in the INBOX
**with the same keys** · no object in the remote store is unencrypted · a version update succeeds on a
production VPS with no Go/Node installed; a tarball with a broken signature is refused and lands in
audit · a customer restores their deleted `wp-config.php` from the panel on their own · every cell of
the failure matrix drilled at least once.

### v0.5 — Security Depth
- The WAF decision (ModSecurity or an honest alternative) · deep fail2ban integration · scheduled ClamAV site scans
- External-audit verification of secret encryption (implementation done in v0.3: TOTP + DKIM + WG keys under `enc:v1`)
- External security audit · dedicated IP plumbing (the sellable `extra_ip` — the gate marked "coming soon" since v0.35 opens)
- **API token management:** named tokens per user (crypto/rand, only the hash in the DB, shown once,
  scope: read-only/full, revocation); token'd requests pass the tenant-scope filter and land in audit.
  The "API-first" promise cannot be kept with an API unusable from curl.
- **SFTP/SSH key management:** the customer adds/removes public keys for the site user (ledger in the
  panel, the agent writes `authorized_keys` with full-state push); password login and shell **off by
  default** (internal-sftp + chroot docroot); `access.ssh_key.add` in audit. This is the path for
  agencies beyond plain FTP and for CI/rsync/git-hook flows; an in-panel terminal stays deliberately
  out of scope.
- **2FA depth:** 8 single-use recovery codes at enablement (argon2id-hashed, shown once); a "use a
  recovery code" branch at login; a "2FA required for admin/reseller" setting — when required, a user
  without 2FA is locked to the setup screen at first login.
- **The payment-integration decision record (D-0xx):** provider class = hosted-checkout /
  Merchant-of-Record (the Stripe Checkout / Paddle / iyzico class — card data never enters the panel,
  PCI scope zero); the panel is only a **webhook consumer**: a subscription↔provider-customer mapping
  table + one signature-verified, idempotent webhook endpoint (a ledger of processed event_ids) +
  `payment.event` audit. The event contract has three classes: "paid" → the period extends (a row in the
  payments ledger), "unpaid" → grace → suspension (the v0.3 machine), **"refund/chargeback"** — refund:
  the period's extension is reverted (`expires_at` shortens) + `payment.refund` audit + operator
  notification; chargeback: automatic suspension + a "Needs attention" row (a chargeback is also an
  abuse signal). Invoice PDFs are links from the provider. The manual "mark paid" mode remains for the
  provider-less operator; **in the first release the provider integration is operator-plane only —
  reseller collections continue via the manual flow (deliberate and written).** Constitution constraint:
  one binary + SQLite — payments are never embedded in the core.

**Exit criterion:** the external audit yields no high-severity findings · a customer buys and uses a
dedicated IP from the panel · the single curl example in the docs opens a domain with a token; a revoked
token is 401 immediately · no plain secret is grep-able in the DB dump or dataDir · a forged webhook
event extends `expires_at` on the test server; the same event a second time is a no-op; a refund event
reverts the extension · login with a recovery code succeeds once, 403 the second time; with enforcement
on, a reseller without 2FA cannot log in · a keyed customer sees only their own docroot over sftp; a
shell attempt is refused.

### v0.6 – v0.9 — Beta Program
- OpenAPI documentation (proof of the API-first promise) · admin and user guides TR+EN
- **Help center + deep links:** a static TR+EN site generated from markdown under docs/ (simple
  generator, no external dependency enters the panel); a help icon in every panel page's header going to
  the doc page via a stable slug (`pages.<id>` → `/help/<lang>/<slug>`); a broken-slug test in B5 CI.
  Documentation not linked from the panel is born dead.
- **Browser first-boot:** when no admin exists in the DB the panel enters a one-time first-boot mode —
  the admin is created from the browser with a single-use token produced by `install.sh`; the mode closes
  permanently once an admin exists. The "return to the terminal, run a CLI" step in the middle of the
  "install.sh → login screen" promise disappears; placed in this release, not rushed, so that no
  unprotected first-setup endpoint ever exists.
- **Self-signup + abuse brakes** (the free tier's scaling path): an e-mail-verified signup form —
  **default OFF** (security is the default), the operator who enables it binds it to a free plan;
  a disposable-domain list + per-IP signup rate limit. Brakes: an hourly outbound-mail cap on the free
  plan (on the mail_policy pattern), an optional 24-hour send-hold on new accounts, resource-creation
  rate limits. Trials: `trial_days` per plan → `expires_at` fills automatically; on expiry the account
  drops to free **in forced-downgrade mode** (the v0.3 rule — an unattended transition can't hit a 409).
  One bad customer can burn the IP reputation earned with the deliverability screen — signup does not
  open without brakes.
- **Command palette:** Ctrl+K — nav + domain list + service pages in one fuzzy search; navigation only
  in the first release (no action execution — the security surface doesn't grow), a "?" shortcut list
  beside it; dependency-free, respects the role filter. It would be a luxury on today's 12 routes; the
  right moment for a beta operator's daily efficiency is here.
- **SUPPORT.md (TR+EN):** before 1.0 only the latest minor is supported, security fixes are patched onto
  the latest minor; the upgrade path is "from any release to the newest, the migration chain proven with
  fixture tests"; at v1.0 it widens to N−1. Published together with the beta invitation — the answer is
  not improvised in the moment.
- **KVKK/GDPR minimums:** data export = the customer-triggered form of the migration archive; account
  deletion covers, beyond the DB cascade, the maildir + docroot + the account's backup archives and
  produces a "what was deleted" report; log/audit retention configurable and documented.
- Real external beta users; their walls become fixes (the alpha model, scaled)
- Performance targets measured and enforced (<100 ms API)
- **The license/business-model decision** (suggestion: open core) → repo visibility accordingly. With
  the decision, two commitments go to DECISIONS: (1) **the two-plane separation** — the operator
  charging their own customers (a panel feature) and CelikPanel charging the operator (a license) are
  separate planes; no table/endpoint of the first ever carries telemetry/license checks for the second,
  and the panel works fully offline. (2) **Price positioning:** the price is per server and **never**
  scales with hosted accounts/domains — cPanel's post-2019 per-account model triggered the largest
  migration in panel history; announced late, beta arrives with the "this too will cPanel-ify" suspicion.
- **The "Why CelikPanel" document** (docs/WHY.tr.md + WHY.md): three columns (CelikPanel/cPanel/Plesk) —
  install footprint, default security, one binary vs a forest of services, TR-first, the price
  principle; plus a reasoned confession of deliberate gaps (every refusal links to a DECISIONS record).
  We do the comparison ourselves, honestly, before competitor marketing does.
- **Light brand customization:** a global "panel name + logo + accent color" setting (one table row;
  login + sidebar + mail templates read one source). Per-reseller branding is post-1.0.

**Exit criterion:** ≥3 external operators run real sites for ≥1 month; documentation answers their
questions before we do · on a clean VPS an admin is created and logged in from the browser without
returning to SSH; a token-less/second attempt is 403 · no account can be opened with an unverified
e-mail; a free account is limited at the N+1st mail in an hour · every panel page has a working doc
link, the broken-slug test is in CI · the beta announcement shipped with the price principle and the
WHY page · SUPPORT.md is live and the v0.3.0→current jump test is green in CI.

### 🎯 v1.0 — General Availability
- Clean VPS → a working panel in minutes, documented, self-updating
- "Domain → live site" 100 times in a row without error (the Phase 1 promise, now in CI)
- Migration from cPanel proven repeatedly · pricing/license published

**Exit criterion:** a stranger with no help beyond the documentation reaches, on a clean VPS, from
install to a live HTTPS site and mail landing in the INBOX, on their own · "domain → live site" 100/100
in CI · at least one real cPanel migration and one CelikPanel→CelikPanel move proven in production ·
the pricing/license page and the SUPPORT policy are published.

### Post-1.0 — horizon *(demand persists, fantasies don't)*
Each only with real demand, in keeping with the deliberate non-goals:
- **Server cluster (owner's request, 2026-10-31).** One brand domain (for example celikhost.com) with
  many servers, customers placed on any of them, each customer's site, databases and mail on its own
  server. Today two servers form a DNS pair joined by code (main and backup DNS), and each hosts its own
  customers. The cluster adds: three or more servers sharing the zone list, all servers visible from one
  screen, choosing the server when a customer is created, and moving a customer between servers with
  proof. Each server keeps running and serving without the others or without CelikPanel (owner
  independence). Priority rises when the second server nears capacity; it is not started before the
  two-server pair is proven on the owner's servers.
- Multi-server (an inter-panel trust model + **sibling-server DNS auto-registration**: a new CelikPanel
  server registers its own hostname A record with the other CelikPanel that is the zone authority for the
  brand domain, using an operator-provided API token — the productized form of today's manual
  boston.celikhost.com step; v0.3's path (b) external-DNS covers N servers until this lands) · a BSD
  agent backend · billing integrations (WHMCS etc.)
- **Plesk/DirectAdmin importers** — only once real demand exists (≥5 concrete migration requests); the
  cPanel importer's inspect→confirm→apply pattern is reused. Until then the honest answer is documented:
  "Coming from Plesk? A manual migration guide, for now."
- **Per-reseller white-label** (custom login domain, reseller logo) — light global branding is in
  v0.6–0.9; per-reseller only if reseller sales demand it.
- **A hosted service** (CelikPanel itself renting VPS+panel) — not rejected outright like the
  marketplace, but not designed now; if it opens, it carries not one line of telemetry/phone-home into
  the self-hosted product's architecture.
- A marketplace **never** (the AltaVista mistake).

---

## Deliberate Non-Goals

Simplicity is being able to say no. These are absent **on purpose** — and most of the refusals are the
product itself:

- ❌ **A Docker/container layer** — the target market is classic hosting; native is correct. It is also
  the competitive sentence: a Plesk install brings hundreds of packages and dozens of services;
  CelikPanel brings two binaries. That difference is not a gap — it is the product.
- ❌ **A management screen for every conceivable service** — what isn't installed is invisible.
- ❌ **Theme/skin markets, portal showcases, a plugin marketplace** — the AltaVista mistake; moreover the
  no-third-party-code guarantee is the natural consequence of "only the Panel reaches the root Agent."
  A plugin market sells that guarantee away.
- ❌ **The general app-catalog race (Softaculous's 400+ entries)** — a shallow-wide catalog is a
  maintenance black hole and demand is overwhelmingly WordPress. The catalog grows one entry at a time
  only when (a) proof of real demand and (b) WordPress-quality end-to-end install (official tarball,
  verification, full configuration) hold **together**. Position: deeper than anyone on WordPress,
  deliberately narrow on the catalog.
- ❌ **Full visitor analytics** (sessions, geo, real-time) — the minimal log card in v0.4 suffices; for
  more, the honest answer: put Plausible/GA on the site. An AWStats clone fails the simplicity filter.
- ❌ **An in-panel terminal** — attack surface and simplicity; SFTP/SSH key management (v0.5) serves the
  legitimate need.
- ❌ **Multi-server / cluster (for now)** — no distributed-system dreams before one server is flawless.
  The owner put the server cluster on the horizon on 2026-10-31 (see Post-1.0); it waits for the
  two-server pair to be proven.
- ❌ **External dependencies for the panel itself** (Redis, external DB, message queue) — one binary +
  SQLite stays. Even payments are not embedded in the core; the panel is only a webhook consumer (the
  v0.5 decision).
- ❌ **Telemetry / phone-home** — the panel makes no outbound request of its own volition (the
  operator-configured heartbeat and inbound webhooks excepted). Whatever the license model, this does
  not change.
- ❌ **BSD support (for now)** — **but the option is deliberately preserved, and never as a fork.** The
  panel↔agent RPC contract is OS-neutral by design: the panel (HTTP/SQLite/UI/business logic) is
  portable Go that already cross-compiles to FreeBSD; only the agent's "hands" (systemd/apt/nftables)
  are Linux-specific. If real demand arises (e.g. a Linux trust crisis pushing hosts to BSD), the move
  is a BSD agent backend behind the same RPC surface — work measured in weeks, one product. There will
  never be two CelikPanels. The discipline that keeps it cheap: new agent features keep the "what" (RPC
  surface) separate from the "how" (exec calls) — the code is already written that way.
  *(Decision: July 8, 2026.)*

---

## Historical Snapshot — August 29, 2026

**Version:** now single-sourced — version and commit are linked into BOTH binaries, served from
`/api/v1/panel/version`, read back by the panel footer, and a panel/agent build mismatch raises a
warning. The hand-typed "v0.1.0" literal is gone. Both test servers verified on the same commit.
**Current live identity:** the earlier two-server matching-commit observation is
historical evidence, not proof of either server's current state. Reverify live
values in [the dated live-state record](docs/LIVE-STATE-2026-08-29.md).
**Position on the ladder:** v0.2 in progress; many v0.2.5 items closed along the way; **a new v0.2.6
step now sits in front of v0.3** because of the three data-loss defects above.

**Live breakages closed in the second half of July (all proven on both servers):** the spam filter
actually filters now (single-owner milter chain; a GTUBE test was rejected on both distros) · Postfix
on Arch was rejecting EVERY incoming message (the lookup-table type is now discovered:
lmdb/hash/btree/texthash) · WireGuard actually works after install · the agent no longer trusts
request-supplied paths or URLs (path allow-list + symlink refusal; the repo key comes from its own
catalogue) · the config editor writes → validates → **rolls back** (nginx/postfix/dovecot/apache
validators) · seat conflicts are enforced in the agent (the UI blocked them, the API did not) · an
alias unit no longer counts as installed · the update script no longer installs a stale build.

**New capabilities:** a **Help** button on every management page (bespoke content for 21 components
plus three generic fallbacks by kind, all bilingual; a page without help is structurally impossible) ·
the ban on empty management pages (D-019) · the distro support matrix is **generated from the
catalogue** and a guard test fails when it goes stale · a "not offered on this distro" badge · the
monitoring page · Valkey added to the catalogue (the real cost of a new component: 2 source files,
zero Go code).

**Debt status:** the generated OpenAPI client, one declarative route/authz table, UI consolidation and
measured end-to-end latency remain open. D-017 defines canonical offering identities, but persisted Store
rows still use plain legacy IDs; adoption requires an explicit data/API compatibility migration. CI is no
longer compile-only: it covers Go formatting/build/vet/test/race, shell and repository contracts, the
locked web build and dependency gate, and reproducible release artifacts.

**Repository snapshot:** run `bash tools/repo-metrics.sh` against the exact
commit whenever a measurement is needed. The output is generated source-tree
evidence and is intentionally not copied into this roadmap as hand-maintained
line, file, route, migration or command-site counts. Record the command output
with its full commit in review or release evidence. It never proves either
server's deployed build.


---

## How This Document Is Updated

- **Every significant decision lands here via a commit.** The reasoning goes to
  [DECISIONS](docs/DECISIONS.md), the debt to [AUTOPSY](docs/AUTOPSY.md); this file records only the
  place on the ladder and the criterion.
- A new request **cannot enter as "later"**: it is either written onto a version step with a measurable
  exit criterion, or added to Deliberate Non-Goals with a reason. There is no third way.
- The next step does not start before the exit criterion is met; if a criterion must change, the change
  is committed together with its reason (no silent dilution).
- Every edit refreshes the "Last updated" date and the "Where We Are" section; the Turkish original
  (ROADMAP.tr.md) and this mirror update in the same commit.
