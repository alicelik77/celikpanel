# Actionable operation guidance

*Product requirement recorded September 13, 2026 · [Türkçe](OPERATION-GUIDANCE.tr.md)*

**Status: required across the product; implementation and audit are incomplete.**
The current source change covers setup progress with accepted-plan DNS role
context, existing panel-license states, and generic service-operation errors. It
does not certify every operation or provide third-party product-license adapters.

> **Erratum on dates (recorded 2026-10-09).** Entries below, and some code comments,
> carry the labels 2026-10-10, 2026-10-11 and 2026-10-12 (also "10 Oct 2026" and so on).
> They are not calendar dates. The text was committed on 2026-10-08 and 2026-10-09
> (local time, UTC+3); the label was raised by one per round of work instead of being
> read from the clock. The labels stay, because entries cite each other by them
> ("entry of 2026-10-10"). Read each as the name of a round:
>
> - 2026-10-10: the first native measurement of settings writes and the work after it
>   (mail renewal, service actions, request identity). Committed 2026-10-09, 00:45-05:57:
>   `6746142ae`, `15818740a`, `874d12e43`, `faa5ef085`.
> - 2026-10-11: the second native measurement and its corrections. Committed 2026-10-09,
>   08:05-09:12: `76bef04b8`, `c523bbfd2`, `cfa329676`.
> - 2026-10-12: the final native round. Committed 2026-10-09, 09:12-13:06: `cfa329676`,
>   `47a28dad0`, `dd1710256`, `557b554eb`.
> - 2026-10-09 was used the same way earlier: the sections headed with it, except "Fourth
>   batch", were committed on 2026-10-08 (`020a98ca1`, `51c969c61`, `545b26337`, `c4cf7fd9d`).
>
> The evidence directories `set1-20261010`, `set2-20261011` and `set3-20261012` carry the
> same labels. They ran on 2026-10-08 21:18-22:15 UTC, 2026-10-09 03:29-04:49 UTC and
> 2026-10-09 07:00-08:46 UTC. Their names stay, because their checksum lists are sealed.
>
> Entries written after this note use the clock date. A section dated 10, 11 or 12 October
> 2026 that is not listed here is genuine. Sections of this document that carry or mention
> a round label: "Second batch", "Fourth batch", "Settings writes after the first native
> measurement", "Service actions and mail certificate renewal", "A change is sent once and
> answered once", "After the second native measurement", "After the final native round".

## Requirement

Every program, service, runtime and integration managed by CelikPanel must explain
its current operation, any prerequisite or failure, and the user's next action.
This applies to installation, configuration, updates, verification, recovery and
other supported lifecycle operations, both inside the wizard and on management
pages. A spinner, a generic error, or a message hidden below a long operation list
is insufficient when the user can or must act.

The primary message must identify:

1. What is happening or what is preventing progress, with the affected component,
   server or integration named when known.
2. Who must act and where: this server's administrator, the other server's owner,
   a DNS provider, a software vendor, or a credential/entitlement administrator.
3. The concrete next action, using reviewed names and addresses or verified
   observations where available.
4. What happens afterward: automatic checking, explicit verification, an existing
   recovery action, or a new review after a resolved failure. Promise automatic
   continuation only when the operation implements it.

Present that message and action before the detailed step list. Keep diagnostic
information available without forcing users to interpret internal codes. Turkish
and English messages, mobile layout and keyboard access are required.

### Blocking problems and disabled actions (2026-10-31)

The owner could not tell from the setup Summary what was wrong or what to do: the
requirements stood below the long lists and the Start button was only greyed. A
problem that stops a screen's main action uses the shared pattern
`components/BlockingProblems.tsx`: it stands at the top of what it blocks; each
problem says what is wrong in one plain sentence (no internal terms), what to do in
one concrete action and, where the panel can, offers the fix as a button (go to
the step, remove a role, check again, open the page); the code stays under
"Technical details". A disabled main button carries its reason beside it
(`BlockedReason`, `aria-describedby`) and a way to show the problem. Failure and
warning toasts stay until closed. Setup Summary blockers are mapped in
`lib/setupProblems.ts`; a new blocker adds its entry and two catalogue keys
(`setup.problem.<name>.what/.todo`). Other screens are being moved to the pattern;
the audit list is not complete.

### Who acts is the reader's role (2026-11-06)

On Boston the owner read "the server administrator must install them; ask your
provider" and "Webmail is not available on this server yet". The panel decides
who acts from the signed-in role. The administrator gets the reason and one
action that fixes it: install the official packages in place (confirmed in the
panel's own window, then shown step by step, and the screen reads its state
again), or open that component's own install window on Components
(`AdminInstallLink`, `/components?component=<id>&install=`; for a ready setup,
`/components?bundle=<id>`), where nothing starts before it is confirmed. A
coded refusal caused by a missing component carries that action only for the
administrator (`adminInstallAction`). Everyone else is told what is missing
and that their provider, the server's administrator, acts; they get no
administrator action. When an administrator signs in with a customer account,
the customer sentence says so. Covered: the Access tab (command-line tools,
FTP, OpenSSH), the webmail card (reason: not installed, no address, not
answering), scheduled tasks (cron), database web tools, program and AI-app
runtimes, ClamAV signatures, and the refusals for a missing web server, PHP,
MariaDB and nftables; uploaded programs and AI apps on hold, not offered, not
in the plan or on a reduced sandbox (Catalog management or Users); a PHP tool
whose PHP-FPM is stopped (PHP-FPM's page); the setup wizard's missing
firewall engine (its install window); DKIM signing that fails again (the mail
setup's Repair). Where CelikPanel has no install path of its own (the
operating system's automatic updates, logrotate), the administrator gets the
command whole with a Copy button (`CopyCommand`), never a command inside a
sentence. The administrator's sentences live in the screen catalogue part
`adminNext`. Refusals for a hold carry the Catalog management link too. A PHP tool's
note after an install opens the tool's page (the root passes the router's
navigate to the operation provider); WordPress tools without the site's PHP
command line link to PHP-FPM; a reseller's traffic pool notice opens the
reseller's rights for the administrator; on a customer's Access tab, the
administrator or reseller who manages the subscription opens that account's
rights or its resume window (`/users?rights=` or `?resume=`), while the
account itself keeps the provider wording. The audit is not complete.

## Truth and operation identity

Separate an observed failure from an unmet prerequisite and an unknown result.
An unreachable verification service does not prove that a license is invalid.
A DNS pair that has not passed verification does not prove that the other daemon
is uninstalled. Show the last verified observation and its time when available;
do not invent a diagnosis, progress percentage or completion estimate.

Use the accepted operation's immutable plan and exact child identities for
execution guidance. A later editable draft or an unrelated operation must not
change the explanation of an accepted job. Polling and page refresh are reads;
they must not install components, retry mutations or launch a duplicate job.

Keep a known failure visible while its outcome or recovery is being verified.
Explain that verification separately. Clear or supersede a failure only with
matching newer evidence, not merely because a poll started or a spinner appeared.
Lost responses and uncertain outcomes require reconciliation of the original
operation before a duplicate start or retry can be offered.

## Licensing, credentials and external dependencies

The rule includes programs supplied by other vendors, not just CelikPanel.
When an adapter supports a dependency it must distinguish its meaningful states,
including missing, rejected, expired or revoked licenses; verification-service
unavailability; missing or rejected credentials; insufficient permission;
connection failure; and unsupported or unknown results. Each supported state
needs a stable machine-readable code and a specific translated explanation and
next action. A generic error is an honest fallback for an unclassified result,
not evidence that all these integrations are implemented.

Request secrets through the appropriate protected flow. Never include license
keys, passwords, tokens, private keys or credential-bearing URLs in progress
messages, logs, audit details or diagnostics. Translate and sanitize vendor
responses; a raw response may contain secrets. An action to obtain or renew a
license must not purchase one or disclose credentials automatically.

License and credential checks must not silently stop or remove unrelated hosted
workloads. CelikPanel's own license loss restricts panel use while existing
services continue. Third-party vendor behavior must be reported accurately;
CelikPanel cannot claim control over a vendor's independent license enforcement.

## DNS examples and ordering

- A primary configured with a secondary should identify the expected secondary
  role, nameserver and IP from the reviewed plan. If that peer is not yet prepared,
  direct its owner to prepare it without waiting for this server's entire setup
  to finish. Initial DNS verification can already depend on the peer.
- A secondary should identify its primary and required transfer relationship.
  If the primary is not available, explain the missing prerequisite. If the child
  operation has already failed, show its actual recovery state instead of
  promising that starting the primary will automatically repair every failure.
- If both servers are configured, direct the user to relevant public records,
  addresses, DNS access and transfer permissions. Do not repeatedly prescribe an
  installation that is already complete.
- External DNS shows the records and provider-side action. Standard native DNS
  transfer must not require another CelikPanel or its HTTPS API. Optional remote
  record-management authorization is a separate step with separate guidance.

## Acceptance and remaining scope

For each supported flow, verify normal progress, user-action waiting, failure,
unknown evidence, recovery and completion. Cover reversed server setup order,
reload/reconnect, wrong/missing credentials, relevant license states, unreachable
providers and preserved exact operation identity. Adapter-specific cases must
pass before that adapter is claimed to support them.

The present setup change adds readonly context from the validated accepted plan,
role-aware DNS guidance, panel-license guidance and a service-error fallback.
Detailed vendor-license integration and an exhaustive audit of all lifecycle
screens remain future work. This document makes those requirements durable; it
is not a completed implementation claim.

[D-024](DECISIONS.md), [D-021 and the setup plan](SERVER-SETUP-PLAN.md), and
[D-022 owner independence](OWNER-INDEPENDENCE.md) apply together. This guidance
requirement does not authorize assistant-side live changes or panel updates.
The user must continue to initiate installed-panel updates in CelikPanel as
specified in [AGENTS.md](../AGENTS.md).

### Optional BIND peer deletion guidance (P0.2/P0.4, September 26, 2026)

A locally committed V3 BIND deletion that needs native proof on a parentless
secondary retains the exact operation in `propagation-pending`. The Agent now
classifies selected owner enrollment, authenticated inspection, native
observation, challenge-journal and changed-evidence uncertainty with a bounded
`dns_peer_*` code. The code is stored in the existing service mutation ledger
v1 `error_code` field and returned in an optional V3 RPC `pending_code` field.
There is no ledger version or phase migration. Older generic pending receipts
and unrecognized codes remain **unknown**, never proof of a missing service or
deleted zone. Peer output, SSH errors and credentials are not persisted or shown.

The Panel exposes a reviewed reason only after reconciling the exact pending
Agent job; a typed transport response alone cannot authorize user guidance.
The DNS publication error and domain-deletion 202 response carry the optional
reason, with English/Turkish guidance naming the actor, action and
same-operation retry. The Domains screen treats 202 as pending, keeps an
on-screen explanation and offers a read-only status check. The status check
never retries deletion or starts another mutation; any later user-initiated
delete request must reconcile the accepted V3 lease and exact Agent job. A changed owner configuration
or unreconciled challenge remains pending for owner review. The selected
request/response and guidance tests do not prove the full native peer matrix.

The zone GET still returns 404 after a deleted zone leaves the panel database.
A separate tenant-authorized `GET /api/v1/domains/{id}/deletion-status` now
restores guidance on the Domains screen for a domain whose deletion marker
survives. It reads the marker, desired DNS deletion, current BIND engine,
V3 lease and exact pending Agent job without reconciling or mutating anything.
The endpoint rereads the saved identity after Agent status. Missing, mismatched,
foreign, stale and unrecognized evidence yields an explicit unknown status and
no reviewed reason; a missing deletion marker yields 204. It does not infer a missing service from a failed
probe or absent zone. The response adds no persisted schema fields. Once the
domain row is deleted, this endpoint is intentionally unavailable.

This bounded status path and component/authz tests do not establish the full
native peer matrix or close P0.2/P0.4. A running operation can still become
unknown while the Agent is unreachable, and no GET resumes mutation.

On an exact pending recovery, a reviewed reason is carried into the durable
recovering attempt. A lease expiry with no new peer result, or Agent startup
reconciliation with no newer classified result, retains that reason; a new
reviewed result may replace it. An unrecognized older code stays generic.
A completion wave permits one native challenge. If authenticated inspection
is inconclusive, it returns the reviewed pending reason immediately, rather
than letting later DNS polls mask it with a generic final check. These changes
reuse the ledger v1 fields and do not broaden mutation authority.

### Domain deletion mail stage (P0.2 guidance, September 30, 2026)

Pair 4 (finding P4-2, Arch BIND primary) showed a DNS-only domain deletion stop
at `mail_runtime_cleanup`: Arch ships `/var/mail -> spool/mail`, the Agent's
symlink-free open returned ELOOP, the 202 had no reason and the saved status read
`unknown`. The DNS deletion never started.

- **Scope from records.** The mail stage runs only when the Panel's own records
  show a mail runtime for the domain on this server: mailboxes, forwardings or a
  catch-all for that domain, or a succeeded Panel installation of Postfix/Dovecot
  or a mail profile in the service-operation ledger. Otherwise it is a no-op,
  logged and audited as "no mail runtime for this domain on this server". The
  filesystem is not probed to decide this. An owner-installed mail stack whose
  mailboxes were all deleted before the domain is not covered and keeps its
  files.
- **Root.** The product root remains `/var/mail/vhosts`, resolved through one
  permitted link: a root-owned `/var/mail` whose text is exactly `spool/mail` or
  `/var/spool/mail`, pointing at a root-owned directory reachable without links.
  Installation writes the resolved path into Postfix, Dovecot and the vmail home;
  cleanup resolves the same way and opens the result with no symbolic link.
  Existing configurations with the literal path name the same directory. Any
  other link is refused with a typed error; no separate root receipt is stored.
- **Verified failure.** An Agent-answered mail-stage error returns 202 with
  `reason: mail_runtime_cleanup_failed` and a bounded, redacted `error_line`.
  The failure is kept with the deletion marker in a versioned `panel_settings`
  record (no schema migration) and `GET …/deletion-status` reports
  `status: failed`. A lost reply clears that record and reads `unknown`.
  A passing or skipped mail stage and completed deletion clear it. The Domains
  screen names the failure, the server owner, the mail storage check and the
  existing “Retry this deletion” action, which repeats the same deletion from the
  mail stage. Failures in other stages (site, certificate, ledger) still read as
  `unknown`.

Evidence status: component tests only; native re-run pending (pair 5).

### Scheduled tasks and native cron states (2026-10-01)

Source state with component tests; the native re-run is pending. This comes from
native run upd1: on a fresh Debian 13 `web_mail` server, creating a scheduled task
returned `500 INTERNAL`. The Agent had correctly reported that cron was absent,
and the Panel masked that answer.

- **Cron absent (verified).** Every cron RPC first checks for the `crontab`
  command. When it is missing the Agent returns its fixed text, and the Panel
  answers `409 CRON_NOT_INSTALLED`. The `read` reason covers the list ("cannot be
  shown; no task runs until it is"). The `write` reason covers create, change and
  delete ("nothing was saved").
  - Who acts: the server owner.
  - Next action: install "Scheduled tasks (cron)" from Components, or run
    `sudo apt-get install cron` (Debian/Ubuntu) or `sudo pacman -S cronie` and
    `sudo systemctl enable --now cronie` (Arch).
  - Resume: create or change the task again. Nothing retries by itself.
  - The Agent's line goes to the Panel log only. The Scheduled tasks screen keeps
    this explanation on screen in place of the "no tasks" empty state.
  - Before this change, a missing cron listed as "no tasks" and a change reported
    "cron job not found". Both hid the reason.
- **Other cron failures** (tenant proof, crontab write) remain an unclassified
  `INTERNAL` answer. That is an honest fallback, not a diagnosis.
- **Setup.** Site-hosting profiles plan a `service` step for `cron`. It uses the
  same install and verify path, operation receipt and failure codes as the other
  components, for example `service_install_failed` with the component guidance.
  - When any cron implementation already exists, the Agent changes nothing and
    returns `preserved_existing`. The step then succeeds as kept without requiring
    the unit to be running.
  - An installed catalogue unit makes review show the component as kept, with no
    step.
  - The final setup readiness check does not re-verify cron. An accepted plan
    from an older build has no cron step and is not held back.
- **Removal.** The generic uninstall is refused in both the Panel and the Agent
  with `409 NATIVE_CRON_REMOVAL_REFUSED`, before any mutation.

The same audit of domain handlers mapped two fixed Agent "busy" answers to the
existing `409 HOST_MUTATION_BUSY` (`agent_mutation_active`: wait for the other
CelikPanel change, then retry) instead of `INTERNAL`:

- the mailbox password change, while mail configuration is locked;
- Let's Encrypt issuance, while another site certificate operation runs.

The other masked Agent conditions it found remain listed for follow-up. They are
not covered by this note.

### Component install failures in setup (upd1 finding P2, 2026-09-30)

Source state with component tests; the native re-run is pending (upd2). Native
run upd1 stopped a fresh Arch `web_mail` setup at `05-mail_profile` with only
`service_install_failed` ("The service could not be installed and verified.").
A read-only reproduction on one disposable Arch guest found the cause in the
Panel log only: `failed in profile/webmail/dovecot/configuring: … mail stack
configuration: dovecot: dovecot is not installed`. Dovecot was installed
(`dovecot 2.4.4-1`); Arch's package ships a single `/etc/dovecot/dovecot.conf`
and no `conf.d`, which the Agent's mail configuration requires.

- **Unmet prerequisite, refused up front.** Automatic Dovecot installation is
  closed for the `pacman` family with a specific catalogue reason
  (`core.DovecotPacmanLayoutReason`). Setup review therefore returns the typed
  blocker `server_setup_service_unsupported:dovecot` for any plan with mail on
  Arch, before any mutation. The wizard shows `setup.blocker.mailUnsupported`:
  mail cannot be set up automatically on this distribution; the server
  administrator chooses Web hosting or installs mail with the operating
  system's own tools. Web hosting on Arch is unchanged. Packages still observe an
  existing Arch Dovecot; removal is not affected.
- **Verified failure, named.** An install failure (`service_install_failed`,
  `mail_profile_install_failed`, `node_runtime_install_failed`) now carries the
  component, the step (`preflight`, `package_install`, `configure`,
  `unit_start`, `verify`, from the operation's last durable phase) and one host
  line: the package manager's `error:`/`E:` line for a package transaction,
  otherwise the first line of the reason. The line is bounded to 180 characters
  with URL user/path/query, hash-shaped tokens and `key=value` secrets removed.
  It is stored under `failure` in the failed row's existing `result_json` (no
  schema migration; older rows keep only code and message) and returned as
  optional `component`/`step`/`detail` on the service operation error and the
  setup execution error.
- **Wizard.** For such a failure the guidance names the component and step, shows
  "The server reported: …", names the server administrator and the action for
  that step (package manager problem, service status and log, or the reported
  reason), then "Review a revised plan" to continue with completed steps kept
  and no automatic retry, and for mail the Web hosting alternative. Layout is
  unchanged; a failure without guidance keeps the previous generic texts.
- **Agent text.** A Dovecot without `conf.d` now reports that layout instead of
  the false "dovecot is not installed", and leaves `dovecot.conf` unchanged.

Not done: Arch mail support itself. Creating `conf.d` is not enough because the
packaged main file sets mail storage, PAM login and TLS after its include;
supporting it means adopting the packaged main file, an owner-configuration
decision (D-022), plus native checks of mail TLS, submission and Roundcube PHP
extensions on Arch.

### Candidate panel start failures during an update (2026-09-30)

Source state with component and contract tests; the native run is pending. Two
typed update causes now carry their own guidance in the root CLI
(`recovery status`), the owner SSH view and the recovery screen, EN and TR.

- **`candidate_panel_startup_check_failed`** (verified failure, phase `active`).
  The new version's panel failed its read-only start check before anything was
  switched on. The server is returned to the previous version automatically and
  the previous version keeps running.
  - Who acts: nobody on the server.
  - Next action: report the reason line shown for this update on the panel's
    update page.
  - Resume: while recovery runs, the same operation is checked again; after the
    verified rollback there is nothing to resume.
- **`panel_start_unverified`** (verified failure, phase `completion`). The update
  was applied, but the new version's panel did not stay running and answer on
  its own address within the bounded wait.
  - Who acts: the server owner.
  - Next action: read `sudo journalctl -u celikpanel-panel -n 50` on the server.
  - Resume: completion is retried automatically up to its limit; after that the
    recovery log (`sudo journalctl -u celikpanel-release-recovery.service
    --no-pager -n 50`) shows the one-time same-operation retry command. There is
    no supported return to the previous version from this point.

The cause is shown only while the update's own failure is the latest recorded
failure; a later recovery failure, a wait or paused recovery keeps its own text.
Unknown causes and older browsers or CLIs keep the generic `update_failed` text.
The offline page at the panel address now also shows the owner SSH view command
(`recovery view --request-id …` with the `127.0.0.1:2084` forward). It cannot show
live status while the panel is stopped.

Still open: a panel that passes the check, starts and fails later is completed
forward; no rollback after `completion.pending`; no live browser status at the
panel's address while the panel is stopped.

### After an update that was rolled back (P0.2, 2026-10-01)

Source state with component and contract tests; the native run is pending. From
the upd2 Debian 13 run (findings O1-O4), where a defective candidate failed in
phase `active` and the server returned to the old release by itself.

- **Update notice after a failed update.** The primary text now comes from the
  same request's recovery observation (`GET /api/v1/recovery/status`, a read that
  never starts or retries anything), not from the worker's raw summary.
  - Rollback verified (`recovered`): the update to the target version did not
    complete; the server was returned to the previous version automatically and
    runs it now. Then the cause: the typed code (`candidate_panel_startup_check_failed`,
    `panel_start_unverified`) or "failed before it completed; no more specific
    cause recorded". Who acts: nobody on the server. Next action: do not start
    the same version again until a corrected version is published; if the
    server's message names a problem on this server, fix it first. Resume:
    nothing resumes by itself; a newer version appears in "Check for updates".
  - Still recovering, waiting, paused or needing attention: the recovery
    screen's texts for that state, and the notice keeps reading the same record.
  - No record yet: "reading", then "not known which version the server runs";
    reviewed pre-mutation texts (package manager busy, not accepted) stay first.
  - The server's raw summary is shown only as a secondary "The server reported: …"
    line, never as the only or the primary text.
- **A version that already failed here.** `GET /api/v1/panel/update/check` has
  an optional `previous_attempt` (`request_id`, `phase`, `failure_code`,
  `finished_at`) for the offered target commit, read from the native recovery
  observations. It is present only when the latest recorded attempt to that
  commit ended `failed` or `recovered`. The update card then says, before the
  Start button, when this version was tried and that the server was returned
  to the previous version (or that it did not complete); that starting it again
  repeats the same update unless the cause was fixed; and the recorded cause if
  typed. Start stays available with the same confirmation.
- **Root CLI.** Every state opens with plain owner guidance (what happened,
  what the server runs, who acts, next action). "The producer recorded…",
  "Terminal proof: none", "Previous failure: update_failed" and "Recorded cause"
  are gone; internal tokens are on one final line, "Recorded state (for
  support): phase=… reason=… proof=…". `--json` is byte-identical, except that a paused recovery whose sidecar names a typed cause gains one final key (see below).
- **Rollback journal.** "Artifact source commit: unknown" is replaced by the
  restored release's source commit when the restored Agent's build record
  (`bin/agent-native-contract.json` in the manifest-verified snapshot) binds
  exactly the installed Agent bytes; otherwise it says the commit is not
  recorded in the snapshot. The snapshot name (`…-from-unknown-to-…`) and its
  `commit` file are unchanged: `rollback.sh` validates both as canonical.
- **Paused recovery with a typed first cause.** When automatic recovery is
  paused on its retry limit and the update's first-cause sidecar names a typed
  cause, the pause guidance (recovery journal and the one-time same-operation
  retry command) stays and is preceded by what is wrong and where to look. For
  `panel_start_unverified`: the new version's panel did not come up; read
  `sudo journalctl -u celikpanel-panel -n 50`; retrying repeats the same start
  until the cause is fixed; no supported return to the previous version. For
  `candidate_panel_startup_check_failed`: the automatic return to the previous
  version did not finish; the recovery journal shows what stopped it. Root CLI
  and recovery screen, EN and TR. The sidecar is only read; the recovery status
  gains an optional `first_failure_code`, present only while paused.
- **Start guard log.** While a release marker holds the Panel and Agent and no
  start authorization exists (for example after a reboot), the log says "held:
  a CelikPanel update or recovery is in progress; the unit starts when it
  finishes". A wrong-type path still logs "unsafe directory". Same exit code.

Not done: the offer itself is unchanged (the floor stays at the candidate's
sequence by design); no live status at the panel address while it is stopped.

### Hosting root traversal (upd2 finding P3, 2026-10-01)

Source state with component tests; the native re-run is pending. On a fresh Arch
`web` server a new static site answered 404 and its cron job never ran. A
disposable-guest reproduction proved the cause: `/var/www` does not exist on
Arch (`pacman -Qo /var/www`: no package owns it); the Agent's first site
creation made it through `MkdirAll` under the unit's `UMask=0027` and
`Group=celikpanel`, as `0750 root:celikpanel` (birth time equal to the site
home). Neither nginx (`http`) nor the site user could pass it.

- **Product-created parents.** Before any site change the Agent creates each
  missing directory above and including `/var/www/celikpanel` with exactly
  `0755 root:root`, set explicitly after `mkdir`, and records it in the
  root-only receipt `/var/lib/celikpanel-agent-private/hosting-root-v1.json`
  (schema `celikpanel/hosting-root-directories/v1`).
- **Owner directories are never changed.** An existing directory above the
  hosting base that the web server account or the site users cannot search
  refuses the site before any change: Agent code
  `hosting_root_not_traversable`, Panel `409 HOSTING_ROOT_NOT_TRAVERSABLE` with
  `vars` (directory, mode, owner, command).
  - Who acts: the server owner.
  - Next action: allow traversal, for example `sudo chmod 755 /var/www` (the
    blocking directory is named).
  - Resume: create the site again; nothing retries by itself.
- **Setup review.** Profiles that host sites run the same read-only proof at
  review. A blocking directory is the blocker
  `server_setup_hosting_root_not_traversable:<mode>:<owner>:<group>:<directory>`
  with the same owner action; the owner then reviews the plan again. A missing
  directory is not a blocker. An inspection error is logged and not shown as a
  verified block.
- **Existing servers.** Earlier builds recorded nothing, so a `/var/www 0750`
  they created cannot be told apart from an owner's choice and is refused with
  the command. A receipt never authorizes a repair: a product-created `0755`
  directory that later blocks was changed afterwards.
- **Node runtimes.** The same umask made `…/runtimes/node` `0750` and each
  version directory `0700` (from its staging directory), which site
  applications running as their site user cannot reach. Both are now set to
  `0755` explicitly.

Not done: POSIX ACLs are not read (a directory relying on an ACL is reported as
blocking); a symbolic link above the hosting base is followed, but its target's
parents are not proved. The native Arch re-run must still show the site
answering 200 with its marker, the cron stamp advancing and `namei -l` of the
document root.

### Update preflight stop, automatic retries and paused renewal (upd3 F1-F3, O6, 2026-10-01)

Source state with component and contract tests; the native run is pending. From
the upd3 run (findings F1, F2, F3 and observation O6).

- **The update stopped before changing the installed version (F1).** The
  selected recovery runtime's read-only preflight (`verify-compatibility`,
  recovery material and database support, database metadata) now reports its
  failed step and the checker's first diagnostic line, typed
  `recovery_runtime_preflight_failed` with `state=unchanged`, and records the
  request's failure sidecar with that code. The request is final.
  - Root CLI, recovery screen and the update notice: the update stopped in its
    read-only check before the installed version was changed or any service was
    stopped; the server runs the version it had, as before; the reason (the
    translated step on the notice, the checker's line as the secondary server
    line; the CLI names the worker journal
    `sudo journalctl -u celikpanel-self-update-<request>.service --no-pager -n 20`).
  - Who acts: nobody, unless the reason names a condition on this server (another
    operation still running, the package manager busy); then let it finish or fix
    it first. A package-manager refusal keeps the existing
    `package_manager_busy` text.
  - Resume: nothing resumes by itself; starting the update again is safe. The
    notice stops polling for this request.
  - "This version already failed" for such an attempt says instead that it
    stopped before changing anything installed and that starting again is safe.
- **Between automatic attempts (F3).** When an automatic recovery attempt fails
  and the timer admits another one, the failure record carries the optional hint
  `automatic_recovery=retry_scheduled`. CLI, recovery screen and notice say the
  server tries the same operation again by itself (normally about 30 seconds
  after the previous attempt ended, up to three attempts), that nothing is
  needed now and that the owner acts only if recovery pauses. The update's first
  typed cause (`panel_start_unverified`: the panel log command) stays visible
  during the scheduled retry and the next attempt. "The server owner must act"
  appears only at the pause or after the last attempt failed.
- **Certificate renewal at the pause (F2).** The pause text adds that automatic
  certificate renewal (Certbot) was stopped for the update and that the recovery
  journal says whether it was returned to its earlier state or stays stopped
  until the operation finishes (see the resilience contract entry of the same
  date for when each applies).
- **Server line after a verified rollback (O6).** The secondary "The server
  reported" line drops the updater's marker and its `code=`/`state=` tokens and
  the `reason=`/`detail=` labels; it is omitted when nothing readable remains.
  The Turkish notice's primary text is Turkish only.

Not done: the notice for a preflight stop appears only when the installed Panel
already contains this change (the card comes from the installed release; the
root CLI comes from the selected recovery kit, which the preflight has already
promoted to the candidate's). Other updater failures that occur before the EXIT
trap still keep only their die line.

- **Start limit on the continuation (same date).** If systemd refuses to start the Panel or Agent on its start limit, the recovery journal line names the unit and `sudo systemctl reset-failed <unit>`, then the retry (code `unit_start_limit_hit`). Every controlled start now clears only that unit's start limit first, so this should be rare. Who acts: the server owner. Resume: the same retry.

### Refused update check, the last attempt finishing, renewal already off (upd4 F4-F6, O7-O9, 2026-10-01)

Source state with component and contract tests; the native run is pending. From
the upd4 run (findings F4, F5, F6 and observations O7, O8, O9).

- **A read-only check refused the update before anything changed (F4).** The
  updater's own checks before the coordinators are frozen (panel operation queue,
  Agent operations, BIND and mail/DNS compatibility, the bootstrap state) now end
  typed `update_preflight_refused` with `state=unchanged`, the step, a reason class
  and the checker's line, and record the request's failure record. Any published
  quiesce is aborted first; if that abort fails, the outcome stays `update_failed`
  with recovery required.
  - Concurrent panel write: the live panel database or its `-wal`/`-shm` changed
    while the check read it (a panel commit or checkpoint, not a busy queue). The
    check is read once more after 2 s; only if it changes again does the update
    stop. A busy operation queue or any other refusal is never read again.
  - Root CLI, recovery screen and update notice: the update stopped before
    changing the installed version or stopping any service, and the server runs
    the version it had. The notice names the reason (concurrent write: "the panel
    was saving data while the check read its database ... Nothing is wrong on the
    server"; operation still queued or running: "let it finish before you start
    the update again"; other steps name the check); the CLI names the update log
    line that carries it.
  - Who acts: nobody, unless the reason names another operation; then let it finish.
  - Resume: nothing resumes by itself; starting the update again is safe. The
    notice stops polling.
  - The Panel no longer drops such a summary because it is long or contains a
    path: it shows a bounded form built from closed tokens (code, state, step,
    reason class). The full line stays in the Agent journal ("System update worker
    failed: …").
- **A failed panel database snapshot keeps its cause (F5).** The snapshot tool's
  first diagnostic line (without the log timestamp, printable, at most 240 bytes)
  is now in the failure line (`detail=`), therefore in the Agent journal and the
  update status record. Automatic rollback is unchanged. There is no re-read here.
- **The last attempt is finishing (F6).** When the third automatic attempt or an
  owner retry fails, the record carries `automatic_recovery=pause_pending` until
  the next timer run records the pause. Every reader keeps the update's first
  typed cause and says that recovery is finishing its last attempt and that the
  pause, with the next step and the one-time retry command, is recorded within
  about a minute; nothing is needed before then. "The server owner must act"
  appears only at the recorded pause.
- **Server line while recovery runs (O7).** The notice never shows the raw updater
  line: internal tokens are removed in every state, and the line is omitted when
  a reviewed translated summary says the same (package manager busy, a translated
  reason class). In Turkish it is labelled "Sunucunun İngilizce günlük satırı".
- **Renewal at the pause (O8).** The updater records whether the Certbot scheduler
  was on (a timer enabled or active) or off before the update. When it was off,
  the pause says renewal was already off and the update did not stop it (CLI also:
  check whether it should be on); otherwise, or when not recorded, the existing
  sentence stays.
- **Verified after an earlier failure (O9).** After a successful retry the recovery
  screen and notice show no failure title or "Recovery failed" label; the SSH owner
  view says the earlier attempts did not finish and a later attempt completed it.

Not done: the refused-check step and reason-class texts are in the server screen
catalogue (the boot catalogue has no room); until it has arrived the notice shows
the generic reason. A notice for this stop needs an installed Panel that contains
this change. The trigger of the upd4 snapshot failure is still unknown; the next
native run records it.

### Candidate review: unknown update status, aborted quiesce, early owner retry (2026-10-01)

Source state with component and contract tests; the native run is pending. See the
resilience contract entry "Candidate review corrections" of the same date.

- **Unknown update status.** When an update has no recorded status (it was started
  by an installed version that records none and the worker identity was not
  available, or it ran outside its worker), the root CLI still says the result is
  unknown and to check again, and now adds where to look if it stays unknown: the
  recovery journal `sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50`
  shows whether automatic recovery runs or paused and, at a pause, the one-time
  retry command. The updater's and the runner's journal lines say the same. An
  update started by v0.1.0-alpha.80 normally records its status itself now.
- **Aborted interrupted update (quiesce).** When recovery finds an update that was
  interrupted while the panel was frozen, it returns the panel and Agent to their
  state from before the update and the update ends: the status becomes "the update
  failed" and the journal says it stopped before the installed release or its data
  changed. Who acts: nobody. Resume: start the update again from the panel; nothing
  retries by itself. No "the timer tries again" or pending-pause text follows.
- **Owner retry with automatic attempts left.** If the owner retries before the
  three automatic attempts are used and it fails, the journal says how many
  automatic attempts remain and that the timer starts the next one; no owner action
  is needed yet and renewal is not changed. The pause and its retry command come
  only after the automatic attempts are used.
- **Panel environment the start check cannot read.** The update failure line keeps
  the generic code and says the check could not read the panel environment (a
  quote, backslash, unknown key or unsupported character in the unit's
  environment, its drop-ins or `panel.env`) and that the new panel was not checked;
  the update is still returned to the previous version. Who acts: the server owner,
  if the entry is theirs; then start the update again.
- **Missing curl.** A host without `/usr/bin/curl` stops the update before any
  change with "required update tool is missing: /usr/bin/curl; install it
  explicitly before retrying".
- **Recovery runtime preflight stop.** Its journal line now says the installed
  release and its data were not changed (EN and TR).

Not done: the web update screens keep their texts ("stopped before changing
anything installed", "stopped before changing installed files"); a successful
update started by alpha.80 shows "being applied" until the new Agent first checks
that request. Corrected on 2026-10-01 (`706c1c91`): the two web texts now say the
installed version and its data were not changed.

### Package manager busy during setup and before an update (upd8 F1/F2, 2026-10-01)

Source state with component and contract tests; the native Ubuntu run is pending.
See the resilience contract entry of the same date.

- **An idle PackageKit daemon no longer blocks.** On Ubuntu, apt starts
  PackageKit after every package operation and it stays idle for about five
  minutes. Setup steps, the update start, the services page readiness and the
  update/rollback checks no longer report "package manager busy" for that idle
  daemon. They still do while a package task really runs: apt, dpkg and the
  other listed tools, or PackageKit with a child process or an apt/dpkg lock.
- **What the owner sees when a package task really runs.** A setup step, mail
  profile or firewall step refused for it now shows `HOST_MUTATION_BUSY` with
  the existing sentence "This server's package manager is busy — something
  outside CelikPanel is installing or updating packages. Try again in a minute."
  instead of `mail_profile_install_failed` / `server_setup_firewall_failed`
  with the cause only in the panel log.
  - Who acts: nobody but the package task; the server owner only if it is
    theirs and does not finish.
  - Resume: setup does not resume by itself; after the task finishes, review
    and start a new setup plan (completed steps are kept). The update keeps its
    `package_manager_busy` text: start it again.

Not done: the setup wizard has no headline for `HOST_MUTATION_BUSY`; it shows its
generic "A required check needs attention" text and the sentence above under
"Details" (needs a web mapping). Corrected on 2026-10-01 (`fb04289b`). The
blocking task is not named. A refused setup step does not wait and retry by
itself.

Corrected on 2026-10-01 (upd9 F1-F3; component tests, native Ubuntu re-run
pending). On Ubuntu 24.04 the idle daemon above still blocked: the rule looked
for the wrong PackageKit backend file name; it now recognises Ubuntu's.

- **Setup step refused for real package activity.** The Panel's sentence (shown
  under "Details") is now "This server's package manager is busy — a package
  task is still running on this server. Wait for it to finish, then try again."
  The task can be CelikPanel's own previous step, and its length is not known,
  so the sentence no longer says "outside CelikPanel" or "a minute". The
  wizard headline is unchanged.
- **Update start refused for real package activity.** Instead of the generic,
  untranslated "the update service did not accept this request"
  (`PANEL_UPDATE_START_REFUSED`), the owner gets `HOST_MUTATION_BUSY` with
  reason `package_manager_active` and the package-manager sentence in their
  language. Who acts: nobody but the package task. Resume: wait until the update
  card shows the server ready, then start the update again; nothing was
  installed or recorded. An older Agent without the reason keeps the generic
  text.
- Not done: the browser's catalogue sentence for `HOST_MUTATION_BUSY` /
  `package_manager_active` (EN and TR) still says "outside CelikPanel" and "a
  minute"; it needs the same rewording in `web/`.

### Mail startup work while an update holds the server (upd11 F2, 2026-10-02)

Source state with component tests; the native run is pending. See the resilience
contract entry of the same date. Journal only (English, like every Panel journal
line); no screen changes.

- **Current reason.** A Panel started inside an update or rollback cannot publish
  the mail certificate (SNI) set or compose the Postfix mail filters, because the
  update still holds the server. The startup lines `certificate startup
  reconcile: certificate dependents: … still running; …` and `milter wiring at
  startup: … still running` now end with "the Panel retries this by itself every
  30 seconds for up to 10 minutes once no other server change is running;
  nothing needs to be done now". Mail keeps running with its current
  configuration meanwhile.
- **Who acts.** Nobody while the update finishes.
- **How it resumes.** Automatically: one line `startup mail work, attempt N of
  20: mail certificate publication completed (…)` / `mail filter wiring
  completed (…)`. A verified failure is named once in that line ("failed: …; it
  is not retried now and runs again at the next Panel start (sudo systemctl
  restart celikpanel-panel)") and is not repeated.
- **If it gives up.** After 10 minutes without a free server the line says the
  work is still not done, that these attempts changed nothing and that mail keeps
  running; the server administrator runs `sudo systemctl restart
  celikpanel-panel` once the other task has finished, and a domain whose SSL
  page says "mail TLS synchronization did not finish" can use "Retry
  activation" there.

Not done: no screen shows the deferral; a certificate renewal at Panel start
whose own mail step is refused still waits for the domain's "Retry activation"
or the next Panel start.

### Planned certificate handover during setup: guidance instead of unknown-result screens (2026-10-08)

Source state with unit, contract and mounted-component tests; no native run.
The screens were inspected in a real browser against a loopback mock on
2026-10-08 and corrected (see "Browser inspection" at the end of the next
entry). Found by an owner on an installed Ubuntu server running
v0.1.0-alpha.81, signed in at `https://<server-IP>:2083`. Affected contract
items: resilience invariants 2 and 6 (P0.2 scope); no acceptance item is closed.

**What the owner saw.**

1. First attempt: "Prepare component: Nginx" stopped with the generic headline
   "Setup stopped because another server change or package task is still
   running…". What was busy was not named. A second attempt minutes later ran.
2. During the second run an overlay titled "certbot kuruluyor" (Installing
   certbot) said "Bağlantı kesildi. Panel kilidi açılmadan yeniden
   bağlanılıyor…" and "Sunucunun son durumu doğrulanamadı…", then a full page
   "Panelin hazır olma durumu kontrol edilemedi" above an unrelated
   "Güncelleme ve kurtarma durumu: Güncelleme doğrulandı" block. The page then
   recovered by itself and showed "Sunucunuz hazır". Nothing was wrong on the
   server.

**What happens on the server (read from the code, not observed on that server).**
The step "Secure panel access" obtains the certificate; the Agent then restarts
the Panel once (`systemctl restart celikpanel-panel`) so it serves it, in a gap
between the step's own Agent jobs or right after the step. The Panel does not
swap certificates while running. After the restart a connection by host name
gets the new certificate; a connection by IP address keeps the original
self-signed certificate, so a page opened on the IP address reconnects by
itself. The overlay was not a lost connection at first: the browser had adopted
the finished certbot step and its follow-up catalogue scan was refused with
`server_setup_busy` for as long as setup ran, which the overlay reported as
"connection interrupted". The full page came from the restart
(`PANEL_STARTING`); its update block reads a saved update ID from the browser
and is shown to every administrator.

**What the product says now.** Keys are in `web/src/i18n`; `{host}` is the
reviewed panel host name.

- *Before and during the step, when the browser is not on that host name*
  (one block above the step list on the review page and on the progress page,
  quiet guidance surface, no alarm styling; on the review page it was after the
  step list, below the fold at 1440×900, until the browser inspection):
  - `setup.handover.title` — EN "The Panel restarts once during this setup" ·
    TR "Bu kurulum sırasında panel bir kez yeniden başlar"
  - `setup.handover.notice` — EN "At the step “Secure panel access: {host}”,
    the Panel gets its certificate and restarts once to start using it. This
    page then loses its connection for a short time. That is planned: setup
    continues on the server and this page reconnects by itself. You do not need
    to do anything." · TR "“Panel erişimini güvenceye al: {host}” adımında panel
    sertifikasını alır ve onu kullanmaya başlamak için bir kez yeniden başlar.
    Bu sayfanın bağlantısı o sırada kısa süreliğine kesilir. Bu planlı bir
    durumdur: kurulum sunucuda devam eder ve bu sayfa kendiliğinden yeniden
    bağlanır. Sizin bir şey yapmanız gerekmez."
  - `setup.handover.address` — EN "Once that step has finished, the Panel can
    also be opened at its secure address:" · TR "O adım bittikten sonra panel
    güvenli adresinden de açılabilir:", followed in the same sentence by
    `https://{host}:<port>` as a link to the wizard there. It is information,
    not a step: the notice has just said that nobody needs to act (corrected
    2026-10-08; it read "After that step, open the Panel at its secure
    address:" / "O adımdan sonra paneli güvenli adresinden açın:").
  - `setup.handover.addressHelp` — EN "You sign in again there, and setup shows
    the same progress. If the browser warns about the certificate at that
    address, the step has not finished yet, and this page keeps following setup
    by itself." · TR "Orada yeniden giriş yapılır ve kurulum aynı ilerlemeyi
    gösterir. Tarayıcı o adreste sertifika uyarısı verirse adım henüz
    bitmemiştir; bu sayfa kurulumu kendiliğinden izlemeyi sürdürür." (corrected
    2026-10-08; it ended "…; return to this page and wait." / "…; bu sayfaya
    dönüp bekleyin.")
  - `setup.handover.stepNote`, on the row of that step in the review list and
    in the progress list while the notice is shown — EN "The Panel restarts
    once here." · TR "Panel burada bir kez yeniden başlar."
- *When the connection drops and the last state read puts the certificate step
  at the front* (running; next to run with every earlier step finished; or
  finished with no later step finished). Replaces "Reconnecting to setup / The
  result has not been confirmed yet…":
  - `setup.handover.dropTitle` — EN "The Panel restarts at this step" · TR
    "Panel bu adımda yeniden başlar"
  - `setup.handover.drop` — EN "This page lost its connection while setup was
    securing panel access for {host}. That is expected: the Panel restarts once
    at this step to start using its new certificate. Setup continues on the
    server and this page reconnects by itself. Do not start setup again." · TR
    "Kurulum {host} için panel erişimini güvenceye alırken bu sayfanın
    bağlantısı kesildi. Bu beklenen bir durumdur: panel, yeni sertifikasını
    kullanmaya başlamak için bu adımda bir kez yeniden başlar. Kurulum sunucuda
    devam eder ve bu sayfa kendiliğinden yeniden bağlanır. Kurulumu yeniden
    başlatmayın."
  - `setup.handover.dropAddress` (other address only) — EN "If this page has not
    reconnected after a few minutes, continue at the Panel’s secure address:" ·
    TR "Bu sayfa birkaç dakika içinde yeniden bağlanmazsa panelin güvenli
    adresinden devam edin:", with the same link and help line. "Reconnect to
    this operation" stays as the secondary action; it only reads.
  - Who acts: nobody. Resume: automatic. A drop at any other step keeps the
    unknown-result text.
- *The full page while the Panel starts*, only when this browser started a setup
  whose plan had the step and the Panel itself reports a managed certificate for
  that host (`GET /api/v1/panel/access-address`):
  - `recovery.handoverTitle` — EN "The Panel restarts once during setup" · TR
    "Panel kurulum sırasında bir kez yeniden başlar"
  - `recovery.handoverHelp` — EN "Setup secured panel access for {host}, and the
    Panel restarts once to start using its new certificate. Setup continues on
    the server. This page checks by itself and opens when the Panel is ready;
    you do not need to do anything." · TR "Kurulum {host} için panel erişimini
    güvenceye aldı; panel yeni sertifikasını kullanmaya başlamak için bir kez
    yeniden başlar. Kurulum sunucuda devam eder. Bu sayfa kendiliğinden kontrol
    eder ve panel hazır olduğunda açılır; sizin bir şey yapmanız gerekmez."
  - `recovery.handoverAddress` (other address only) — EN "You can also continue
    at the Panel’s secure address:" · TR "Dilerseniz panelin güvenli adresinden
    de devam edebilirsiniz:", with the link.
  - The update and recovery status stays on the page, closed under its own
    title, instead of being shown as if it were the reason. Without that server
    report the page keeps its existing wording.
- *The overlay.* A setup step that has finished no longer holds the overlay for
  the rest of the setup with "Installing certbot / Connection interrupted". When
  its follow-up scan is refused with `server_setup_busy`, the page reads the scan
  the operation itself stored as its last phase (`GET /api/v1/managed-services`,
  no new probe of the server). The overlay is released only when that stored
  scan is no older than the second the operation started and shows the component
  installed; the catalogue it carries is published to the open pages and the
  usual "installed" message is shown. The stored operation is cleared in one
  place only, after a confirming snapshot (corrected 2026-10-08: the first
  version released the overlay on the refusal alone, without any snapshot). If
  the stored scan cannot be read or does not confirm the step, the overlay stays
  with its existing wording and is retried until a scan is accepted. Every other
  refused or failed scan reply is handled as before. No new overlay text.
- *A setup step refused because the server is busy.* The failed step now carries
  the typed reason (`error.reason`), and the text is selected from it; the
  Panel's sentence stays the fallback for older records. The Agent now names the
  case "another Agent job owns the lease" (`agent_mutation_active`) — the Panel's
  own short work after a start, a certificate activation or a renewal run as
  such jobs — so the owner reads the `setup.blocker.changeBusy` text instead of
  the generic one. Since the browser inspection of 2026-10-08 the reason is the
  one heading of the progress view and its body stands directly under it, on the
  neutral guidance surface (a held server: the caution tone), with the action
  "Review a revised plan" inside that block and "Technical details" closed under
  it. The generic heading, the two generic paragraphs and the failure colour are
  not shown for this case. Heading · body, EN then TR:
  - `setup.blocker.packageBusyTitle` "Setup stopped: another package task is
    running on this server" · `setup.blocker.packageBusy` "The other task may be
    an automatic update. Nothing is wrong. Wait for it to finish, then choose
    Review a revised plan and start setup again. Steps that already finished are
    kept." — "Kurulum durdu: bu sunucuda başka bir paket işlemi sürüyor" ·
    "Diğer işlem otomatik bir güncelleme olabilir. Bu bir arıza değil. Bitmesini
    bekleyin, ardından Düzeltilmiş planı incele’yi seçip kurulumu yeniden
    başlatın. Tamamlanan adımlar korunur."
  - `setup.blocker.changeBusyTitle` "Setup stopped: another CelikPanel change is
    still running on this server" · `setup.blocker.changeBusy` "Wait for that
    change to finish, then choose Review a revised plan and start setup again.
    Steps that already finished are kept." — "Kurulum durdu: bu sunucuda başka
    bir CelikPanel değişikliği sürüyor" · "O değişikliğin tamamlanmasını
    bekleyin, ardından Düzeltilmiş planı incele’yi seçip kurulumu yeniden
    başlatın. Tamamlanan adımlar korunur."
  - `setup.blocker.hostHeldTitle` "Setup stopped: an unfinished change is still
    holding this server" · `setup.blocker.hostHeld` "Waiting will not clear it.
    The server administrator restarts the server, then chooses Review a revised
    plan and starts setup again; steps that already finished are kept. If the
    hold returns after the restart, it needs investigating." — "Kurulum durdu:
    tamamlanmamış bir değişiklik bu sunucuyu hâlâ tutuyor" · "Bu durum
    beklemekle geçmez. Sunucu yöneticisi sunucuyu yeniden başlatır, ardından
    Düzeltilmiş planı incele’yi seçip kurulumu yeniden başlatır; tamamlanan
    adımlar korunur. Yeniden başlatmadan sonra yine olursa incelenmesi gerekir."
  - No typed reason: `setup.blocker.hostBusyTitle` "Setup stopped: this server
    is busy with another change" · `setup.blocker.hostBusy` "Another server
    change or package task is still running. Wait for it to finish, then choose
    Review a revised plan and start setup again. Steps that already finished are
    kept." — "Kurulum durdu: bu sunucu başka bir değişiklikle meşgul" · "Başka
    bir sunucu değişikliği veya paket işlemi hâlâ sürüyor. Tamamlanmasını
    bekleyin, ardından Düzeltilmiş planı incele’yi seçip kurulumu yeniden
    başlatın. Tamamlanan adımlar korunur."
- *One heading per state on the progress view* (2026-10-08). The section heading
  and the heading of the guidance block said nearly the same thing twice
  ("Setup needs attention" over "Action needed before continuing"). A stopped,
  waiting or confirming run is now named once, by the guidance title
  (`setup.guide.failedTitle`, `setup.guide.waitTitle`, `setup.guide.confirmTitle`,
  `setup.licenseWaiting`, `setup.guide.buildChangedTitle`); the block under it
  opens with the step it concerns. A run in progress keeps "Preparing your
  server" over "What happens at this step". For a stopped run the action
  "Review a revised plan" follows the reported error, above the step list
  instead of below it. The failure colour is used only for a stopped run; an
  unmet prerequisite and a result still being confirmed are drawn in the
  ordinary text colours.

**Stored shape.** `error.reason` is an optional field in the setup execution
record and API; older records and an older Panel reading a newer record are
unaffected. A child operation row still stores only code and sentence; its reason
is read back from the sentence on the Panel. The browser's setup start marker
gains an optional `handover` flag. No migration.

**Not handled.**

- What was busy on 2026-10-08 is not established; it needs that server's Agent
  journal. A lock held by something the Agent cannot identify, or an update's
  release gate, still gives the generic headline.
- A refused step still stops setup; it does not wait and resume by itself.
- The blocking job is named by kind only ("another CelikPanel change"), not by
  what it is doing.
- The overlay can still cover the wizard while a setup step is installing, if
  the tab regains focus during that step.
- If the original self-signed certificate is missing, expired or has no IP
  address, a page on the IP address cannot reconnect after the restart; the
  notice then relies on its secure-address link. Not exercised.
- On the full page, a second Panel restart in the same setup before a later step
  finishes is also explained as this restart.
- Not verified on a real server: the timing of the restart against the step
  list and the full page's ten-second recheck. In a browser the texts were seen
  in place against a mock only (see "Browser inspection" below).

### Access and readiness checks keep the page: explained hold, checking state, ended session (2026-10-08)

Source state with component tests; no native run. The screens were inspected in
a real browser against a loopback mock on 2026-10-08 and corrected (see "Browser
inspection" below). Found by an owner on an installed server running
v0.1.0-alpha.81. Affected contract items:
resilience invariants 2, 3 and 6 (P0.2 scope); no acceptance item is closed. The
mechanism and the full change are in the
[resilience contract](RESILIENCE-CONTRACT.md#a-mounted-page-is-replaced-only-by-a-known-negative-access-result-p02-2026-10-08).

**What the owner saw.** After leaving a page for a while: a full screen "Lisans
durumu kontrol edilemedi" with "Panel erişimini kontrol et", above "Güncelleme ve
kurtarma durumu: Güncelleme doğrulandı" for an update finished days earlier. On
return the panel opened again, without the open dialogue, the typed input and the
selected tab. The license was valid the whole time.

**What the product says now.** Keys are in `web/src/i18n/screens`; they are shown
only over or after a mounted page.

- *A decision that ran out while the tab was hidden, or a read that answers within
  1.5 s:* nothing is shown. The page cannot be used until the read has answered.
- *The read has not answered after 1.5 s* (layer over the page, nothing has
  failed): title `recovery.checkingTitle`, EN "Checking panel access" · TR "Panel
  erişimi kontrol ediliyor"; `accessHold.waitingHelp`, EN "The Panel has not
  answered yet. This page continues where it was as soon as it does." · TR "Panel
  henüz yanıt vermedi. Yanıt verir vermez bu sayfa kaldığı yerden devam eder."
- *A read answered without confirming access* (reason first):
  - License result unreadable: `accessHold.licenseTitle`, EN "Panel access could
    not be confirmed just now" · TR "Panel erişimi az önce doğrulanamadı";
    `accessHold.licenseHelp`, EN "CelikPanel could not read the license result
    for this server a moment ago. This does not mean your license is missing or
    expired." · TR "CelikPanel az önce bu sunucunun lisans sonucunu okuyamadı. Bu,
    lisansınızın eksik veya süresinin dolmuş olduğu anlamına gelmez."
  - Readiness unreadable: `accessHold.availabilityTitle`, EN "The Panel did not
    answer just now" · TR "Panel az önce yanıt vermedi";
    `accessHold.availabilityHelp`, EN "CelikPanel could not confirm that the Panel
    is ready. It may be restarting." · TR "CelikPanel panelin hazır olduğunu
    doğrulayamadı. Panel yeniden başlıyor olabilir."
  - Session unreadable: `accessHold.authTitle`, EN "Your session could not be
    confirmed just now" · TR "Oturumunuz az önce doğrulanamadı";
    `accessHold.authHelp`, EN "CelikPanel could not read your session a moment
    ago. This does not mean you were signed out." · TR "CelikPanel az önce
    oturumunuzu okuyamadı. Bu, oturumunuzun kapatıldığı anlamına gelmez."
  - The Panel reports that it is starting: the existing `recovery.startingTitle`,
    EN "The panel is starting" · TR "Panel başlatılıyor", with
    `recovery.startingHelp`, now EN "The server is preparing panel access. This
    page checks readiness automatically." · TR "Sunucu panel erişimini hazırlıyor.
    Bu sayfa hazır olma durumunu otomatik kontrol eder." (the sentence "You can
    inspect the last recorded result of your update below." / "Güncellemenizin
    kaydedilmiş son sonucunu aşağıda inceleyebilirsiniz." is removed, because the
    block is no longer always there).
  - During the planned certificate restart of setup, the existing
    `recovery.handoverTitle`, `recovery.handoverHelp` and
    `recovery.handoverAddress` are used over the wizard.
- *Who acts and how work resumes* (below the reason, except during the planned
  restart): `accessHold.resume`, EN "You do not need to do anything yet.
  CelikPanel checks again by itself. When access is confirmed, this page
  continues where it was, with what you typed. Until then nothing on this page
  can be changed." · TR "Şimdilik bir şey yapmanız gerekmiyor. CelikPanel
  kendiliğinden yeniden kontrol eder. Erişim doğrulandığında bu sayfa,
  yazdıklarınızla birlikte kaldığı yerden devam eder. O zamana kadar bu sayfada
  değişiklik yapılamaz." (No interval is stated since 2026-10-08: the text said
  "every few seconds", while the license read repeats every 5 s and the session
  and readiness read every 10 s.) Action: the existing
  `recovery.retry`, EN "Check panel access" · TR "Panel erişimini kontrol et"
  (`recovery.checking`, "Checking…" / "Kontrol ediliyor…", while a read the
  owner asked for is in flight). It reads; it starts nothing.
- *Still unknown after 30 s:* `accessHold.prolonged`, EN "This has taken longer
  than half a minute. You can keep waiting, and the automatic check continues, or
  you can reload CelikPanel. Reloading discards anything you typed on this page
  and did not save." · TR "Bu durum yarım dakikadan uzun sürdü. Beklemeyi
  sürdürebilirsiniz, otomatik kontrol devam eder; dilerseniz CelikPanel’i yeniden
  yükleyebilirsiniz. Yeniden yüklemek, bu sayfada yazıp kaydetmediğiniz her şeyi
  siler." with the existing `app.reload`, EN "Reload CelikPanel" · TR
  "CelikPanel’i yeniden yükle", beside the check.
- *Update and recovery status* (`recovery.operationTitle`) appears in the layer
  and on the access and readiness pages only for a saved operation that is still
  running, failed, rolled back after a failure, or unreadable. A verified update
  and a browser without a saved operation show nothing there.
- *First load and after sign-in:* while the session and readiness reads are in
  flight the page shows `recovery.checkingTitle` with `recovery.checkingHelp`
  (EN "Confirming your session and panel readiness. This check does not start a
  server operation." · TR "Oturumunuz ve panelin hazır olma durumu doğrulanıyor.
  Bu kontrol sunucuda bir işlem başlatmaz."; **since 2026-10-10 a first read
  that has not answered shows the quiet surface and then `recovery.waitingHelp`
  instead, and this sentence only while the page reads again without a verified
  session, see the entries of that date below**). `recovery.availabilityTitle`
  ("Panel readiness could not be checked" / "Panelin hazır olma durumu kontrol
  edilemedi") needs a read that failed. These pages read again by themselves
  (session and readiness every 10 s, the license result every 5 s) and now say
  so instead of only asking the owner to check again (2026-10-08):
  - `recovery.authHelp` — EN "CelikPanel cannot confirm your session right now.
    This page checks again by itself; you can also check now. Management stays
    closed until your session and panel access are verified." · TR "CelikPanel
    şu anda oturumunuzu doğrulayamıyor. Bu sayfa kendiliğinden yeniden kontrol
    eder; dilerseniz şimdi de kontrol edebilirsiniz. Oturumunuz ve panel erişimi
    doğrulanana kadar yönetim kapalı kalır."
  - `recovery.availabilityHelp` — EN "Your session was verified, but panel
    readiness is unknown. This page checks again by itself and opens once the
    server confirms readiness and access. You can also check now or reload the
    page." · TR "Oturumunuz doğrulandı ancak panelin hazır olup olmadığı
    bilinmiyor. Bu sayfa kendiliğinden yeniden kontrol eder ve sunucu hazır
    olduğunu ve erişimi doğruladığında açılır. Dilerseniz şimdi kontrol edebilir
    veya sayfayı yenileyebilirsiniz."
  - `recovery.licenseHelp` — EN "The license result is unavailable. This does
    not establish that your license is missing or expired. This page checks
    again by itself, and management opens once the server confirms access. You
    can also check now." · TR "Lisans sonucu alınamıyor. Bu, lisansınızın eksik
    veya süresi dolmuş olduğunu göstermez. Bu sayfa kendiliğinden yeniden
    kontrol eder; sunucu erişimi doğruladığında yönetim açılır. Dilerseniz şimdi
    de kontrol edebilirsiniz."
- *The session ended under a page in use* (confirmed 401), above the sign-in
  form: `accessHold.sessionEnded`, EN "Your session ended. Sign in to return to
  the page you were on. Anything you had typed there and not saved was not
  kept." · TR "Oturumunuz sona erdi. Bulunduğunuz sayfaya dönmek için giriş
  yapın. Orada yazıp kaydetmediğiniz bilgiler korunmadı." Who acts: the owner.
  Resume: the same address after sign-in. A sign-out shows no reason.
- *A part of the interface failed to load after an update*, for 7 s before the
  page reloads, as the shared dialogue above everything else (corrected
  2026-10-08: it was one line at the top for 4 s, which covered the header of an
  open dialogue on a phone and did not say that unsaved input is lost):
  `accessHold.updateReloadTitle`, EN "This page is about to reload" · TR "Bu
  sayfa birazdan yeniden yüklenecek"; `accessHold.updateReload`, EN "A part of
  CelikPanel could not be loaded, most likely because CelikPanel was updated
  while this tab was open. This page reloads in a moment to load the current
  version. Anything you typed on this page and did not save is lost." · TR
  "CelikPanel’in bir bölümü yüklenemedi; büyük olasılıkla bu sekme açıkken
  CelikPanel güncellendi. Güncel sürümü yüklemek için bu sayfa birazdan yeniden
  yüklenir. Bu sayfada yazıp kaydetmediğiniz her şey kaybolur." Action: the
  existing `app.reload`, to reload at once. The page under it can no longer be
  used. The cause is stated as likely, not as known.

**Known negative results are unchanged:** a license reported missing, expired or
invalid still shows the activation page (administrator) or the message to contact
the administrator (other roles).

**Not handled.**

- If the wording part has not arrived, the layer says only "Checking panel
  access" with the shell's help line and the check; the ended-session reason and
  the reload line are then not shown.
- The reload after a failed part cannot be declined: it is announced, and can
  only be brought forward.
- A page whose own request is refused under the layer handles that itself; not
  audited page by page.
- Unsent input is not kept across a real sign-in.
- Not verified on a real server. In one browser, against a mock: the texts in
  place, the 1.5 s and 30 s steps, focus return and a hidden tab's timers (see
  below).
- The layer is centred, so its own box still covers the middle of a dialogue
  that is open under it; what is around it is dim and readable.

**Browser inspection (2026-10-08).** Both changes of this date were looked at in
a real, installed Chrome against a mock of the Panel API on the loopback address
(`web/tools/browser-inspect`): no installed server, no license service, no real
certificate and no real restart. The first pass, on commit `8a65d4ca`, found
eight defects that no component test had shown; they are corrected in the same
change, and the pass was repeated on the corrected source.

- *Found and corrected.* The planned-restart notice said "You do not need to do
  anything" and then told the owner to open another address; on the review page
  it was below the fold. The secure address was broken inside a word and, on a
  phone, inside `https://`; it is now one piece that wraps before a dot or the
  port. A step refused because the server was busy showed its reason third,
  under two near-identical headings and two generic paragraphs, in the failure
  colour, with its action below the step list. The title of the hold layer drew
  a focus ring like a control. The "checking" layer had an empty band between
  two lines. The layer over an open dialogue added a second scrim, so the page
  it says is kept could not be read; while the layer or the reload dialogue is
  drawn it is now the only scrim, and it is drawn above the component-operation
  overlay and the update lock and keeps keyboard focus against both. The
  activation page showed "Update and recovery status — No update operation ID
  is saved in this browser…" beside a license decision; like the other gates it
  now draws that block only for an unfinished operation.
- *Also corrected, not reachable with the current server.* A coded refusal
  answered by the access route itself no longer asks the gate to read that route
  again, and while access stays unknown a refused request cannot start a read
  more often than the 5 s re-check. With a synthetic 503 on the access route the
  browser had read it 10,581 times in 28.7 s; the server answers that route with
  200 and a typed body.
- *Covered.* Desktop 1440×900 and phone 390×844, Turkish and English, light and
  dark: review and progress with the notice, the restart and the continuation;
  a lost connection at another step; a busy server for each typed reason and for
  none; a failed install, a failed firewall step, an unmet DNS prerequisite, a
  license wait, a run in progress and a result being confirmed; the hold over a
  dialogue with typed input (quiet return, failed read, pointer and keyboard,
  the reload offer after 30 s, a slow read, a dropped connection, a refused
  request), over the component-operation overlay and with the update lock; the
  reload dialogue; a long host name in all four places that show the address;
  the known-negative gate; first load with slow and failed reads; an ended
  session.
- *Not covered.* Any real server, certificate or restart; Safari, Firefox, a
  screen reader, a touch device; the imitation skins; roles other than the
  administrator; pages other than Domains under the layer. The update lock is
  released when a hold begins (the tracker pauses, as before), so the layer was
  seen with the lock only while the lock was leaving. In the dark theme the page
  under the single scrim is dim: headings and controls can be read, small muted
  text only with effort.

### Current settings that could not be read, or changed after the page loaded (2026-10-08)

Source state with component tests; no native run. See the resilience contract
entry of the same date. Three screens: the server mail policy (Postfix page), a
domain's automatic backups and a domain's scheduled tasks. Before this, a failed
read showed defaults or "No scheduled tasks", and one Save or one added task
replaced what the owner really had.

The rule on these screens: nothing is shown as a setting, an "off" state or an
empty list until the server's current state is known, and no save is built from
defaults. Every refusal below comes before any change.

- **Reading (waiting, nobody acts).** In place of the form or list:
  - EN: "Reading the current settings from the server…"
  - TR: "Geçerli ayarlar sunucudan okunuyor…"
- **Could not be read (unknown result).** No form, no list, no Save. The notice
  names the screen, says nothing was changed and offers **Retry** / **Tekrar
  dene**, which reads again and changes nothing.
  - Mail policy, EN: "The current mail policy could not be read from the server,
    so no settings are shown and nothing can be saved here. Nothing was changed.
    Try again; if it keeps failing, check on the server that Postfix is running
    (sudo systemctl status postfix)."
  - Mail policy, TR: "Geçerli posta politikası sunucudan okunamadı; bu yüzden
    ayarlar gösterilmiyor ve buradan kayıt yapılamıyor. Hiçbir şey değiştirilmedi.
    Tekrar deneyin; sorun sürerse sunucuda Postfix’in çalıştığını denetleyin
    (sudo systemctl status postfix)."
  - Automatic backups, EN: "The automatic backup settings for this domain could
    not be loaded, so they are not shown and cannot be changed here. Nothing was
    changed; an existing schedule stays as it is. Try again."
  - Automatic backups, TR: "Bu domain'in otomatik yedek ayarları yüklenemedi; bu
    yüzden gösterilmiyor ve buradan değiştirilemiyor. Hiçbir şey değiştirilmedi;
    var olan bir zamanlama olduğu gibi duruyor. Tekrar deneyin."
  - Scheduled tasks, EN: "The scheduled tasks of this domain could not be read
    from the server, so the list is not shown and tasks cannot be added or
    changed here. Nothing was changed; the tasks already on the server are
    untouched. Try again."
  - Scheduled tasks, TR: "Bu domain'in zamanlanmış görevleri sunucudan
    okunamadı; bu yüzden liste gösterilmiyor ve buradan görev eklenemiyor ya da
    değiştirilemiyor. Hiçbir şey değiştirilmedi; sunucudaki görevlere dokunulmadı.
    Tekrar deneyin."
  - Cron missing keeps its own verified answer (`CRON_NOT_INSTALLED`, entry of
    2026-10-01), not this notice.
- **Changed on the server after the page loaded (verified refusal,
  `409 SETTINGS_CHANGED`; a save without a version, `409
  SETTINGS_VERSION_REQUIRED`, is shown the same way).** The notice stays on
  screen above the form, what was typed stays visible, Save is disabled, and the
  one action reloads: **Reload current settings** / **Geçerli ayarları yeniden
  yükle** (scheduled tasks: **Reload the list** / **Listeyi yeniden yükle**).
  Who acts: the person at the screen. Nothing retries by itself.
  - Mail policy, EN: "The mail policy changed on the server after this page
    loaded, so nothing was saved. What you entered is still shown below. Reload
    the current settings, then make your change again."
  - Mail policy, TR: "Posta politikası bu sayfa yüklendikten sonra sunucuda
    değişti; bu yüzden hiçbir şey kaydedilmedi. Girdikleriniz aşağıda duruyor.
    Geçerli ayarları yeniden yükleyin, sonra değişikliğinizi tekrar yapın."
  - Automatic backups, EN: "The automatic backup settings changed on the server
    after this page loaded, so nothing was saved. What you chose is still shown
    below. Reload the current settings, then make your change again."
  - Automatic backups, TR: "Otomatik yedek ayarları bu sayfa yüklendikten sonra
    sunucuda değişti; bu yüzden hiçbir şey kaydedilmedi. Seçtikleriniz aşağıda
    duruyor. Geçerli ayarları yeniden yükleyin, sonra değişikliğinizi tekrar
    yapın."
  - Scheduled tasks, EN: "The scheduled tasks changed on the server after this
    list loaded, so nothing was changed. Reload the list, then try again; a task
    you were typing stays in the form."
  - Scheduled tasks, TR: "Zamanlanmış görevler bu liste yüklendikten sonra
    sunucuda değişti; bu yüzden hiçbir şey değiştirilmedi. Listeyi yeniden
    yükleyin, sonra tekrar deneyin; yazmakta olduğunuz görev formda kalır."
- **DNSBL the Panel will not rewrite (unmet prerequisite, shown on load).** The
  DNSBL controls are replaced by the reason and the owner's action; message size
  and the rate limit stay editable. Who acts: the server owner, in `main.cf`.
  - Refers to another setting, EN: "DNSBL cannot be changed from this page: the
    recipient restrictions in Postfix refer to another setting ($name), so
    CelikPanel cannot tell which checks they contain and will not rewrite them."
    TR: "DNSBL bu sayfadan değiştirilemiyor: Postfix’teki alıcı kısıtları başka
    bir ayara ($ad) başvuruyor; CelikPanel hangi denetimleri içerdiklerini
    bilemediği için onları yeniden yazmaz."
  - Cannot be read with certainty, EN: "DNSBL cannot be changed from this page:
    CelikPanel could not read the recipient restrictions in Postfix with
    certainty (an unclosed brace, or reject_rbl_client without a zone) and will
    not rewrite them." TR: "DNSBL bu sayfadan değiştirilemiyor: CelikPanel,
    Postfix’teki alıcı kısıtlarını kesin olarak okuyamadı (kapanmamış bir süslü
    ayraç ya da bölgesi olmayan bir reject_rbl_client) ve onları yeniden yazmaz."
  - Written by hand without both permits, EN: "DNSBL cannot be changed from this
    page: the recipient restrictions in Postfix were written by hand without
    both permit_mynetworks and permit_sasl_authenticated, so a DNSBL check
    placed by CelikPanel could reject this server’s own users." TR: "DNSBL bu
    sayfadan değiştirilemiyor: Postfix’teki alıcı kısıtları elle yazılmış ve
    permit_mynetworks ile permit_sasl_authenticated girdilerinin ikisini birden
    içermiyor; CelikPanel’in koyacağı bir DNSBL denetimi bu sunucunun kendi
    kullanıcılarını reddedebilir."
  - Ends with a final action, EN: "DNSBL cannot be changed from this page: the
    recipient restrictions in Postfix end with permit, reject or defer, so a
    DNSBL check added after them would never run, and where it belongs is your
    decision." TR: "DNSBL bu sayfadan değiştirilemiyor: Postfix’teki alıcı
    kısıtları permit, reject ya da defer ile bitiyor; arkasına eklenen bir DNSBL
    denetimi hiç çalışmaz ve nereye konacağı sizin kararınızdır."
  - A reason this screen has no words for, EN: "DNSBL cannot be changed from
    this page: CelikPanel will not rewrite the recipient restrictions it found
    in Postfix." TR: "DNSBL bu sayfadan değiştirilemiyor: CelikPanel, Postfix’te
    bulduğu alıcı kısıtlarını yeniden yazmaz."
  - Action, EN: "To change it, edit the reject_rbl_client entries of
    smtpd_recipient_restrictions in /etc/postfix/main.cf, run sudo systemctl
    reload postfix, then reload this page. Message size and the rate limit can
    still be saved here."
  - Action, TR: "Değiştirmek için /etc/postfix/main.cf içindeki
    smtpd_recipient_restrictions değerinin reject_rbl_client girdilerini
    düzenleyin, sudo systemctl reload postfix komutunu çalıştırın, sonra bu
    sayfayı yenileyin. İleti boyutu ve hız sınırı buradan kaydedilebilir."
- **Other refusals (verified, shown as the error message; the form stays).**
  - Duplicate task (`409 CRON_JOB_DUPLICATE`), EN: "A task with the same schedule
    and command already exists, so nothing was added. Change the existing task
    instead, or enable it if it is disabled." TR: "Aynı zamanlama ve komutla bir
    görev zaten var; bu yüzden hiçbir şey eklenmedi. Var olan görevi değiştirin
    ya da devre dışıysa etkinleştirin."
  - A zone that is not a plain host name (`400 MAIL_POLICY_INVALID`,
    `dnsbl_zone`), EN: "Nothing was saved: a DNSBL zone must be a plain host name
    such as zen.spamhaus.org, with zones separated by commas. Correct the zones
    and save again." TR: "Hiçbir şey kaydedilmedi: DNSBL bölgesi zen.spamhaus.org
    gibi düz bir alan adı olmalı ve bölgeler virgülle ayrılmalıdır. Bölgeleri
    düzeltip yeniden kaydedin."
  - The state could not be read at the moment of a save
    (`502 CURRENT_SETTINGS_UNREADABLE`), EN: "CelikPanel could not read what is
    currently set on the server, so nothing was changed. Reload the page and try
    again." TR: "CelikPanel sunucuda şu an neyin ayarlı olduğunu okuyamadı; bu
    yüzden hiçbir şey değiştirilmedi. Sayfayı yenileyip tekrar deneyin."

The API answers carry an English sentence for the same states for anything that
reads the API directly; the Agent's and `postconf`'s own lines stay in the logs.

Not done: a failed Postfix reload after a saved policy and a failed `postconf`
write are not classified (the second is the `INTERNAL` fallback); the unknown
notice does not say why the read failed; the DNSBL refusal from the API
(`MAIL_POLICY_RESTRICTIONS_UNMANAGED`) has an English sentence only, because the
screen withdraws the control instead of meeting it; other screens still follow
the old pattern and are not audited here.

### No negative state unless it is known: checking, could not check, known (2026-10-09)

Source state with component tests and a browser inspection against a loopback
mock (see the end of this entry); no native run and no installed server. Reported
by an owner on an installed server on 2026-10-08. It applies the rule of "Truth
and operation identity" above (an unknown result is not an unmet prerequisite) to
every screen that reads the server. It changes how reads are shown; no lifecycle,
access gate, stored record or API changes, and no acceptance item is closed.

**What the owner saw.** Opening "Add domain" on a server that has DNS showed "An
active, panel-managed DNS server is required before adding domains… [Choose a DNS
engine]" with the form disabled, for the seconds the read of the server's
capabilities took. The Domains page under it disabled "Add domain" for the same
seconds. Nothing was missing; the answer had not arrived yet.

**Cause.** There was no shared way to read the server. 68 files read it with a
raw `fetch` into component state, and most of them turned "the read failed" or
"the read has not answered" into a value (`null`, an empty list, `false`) that the
screen then showed as a fact. The same address, `GET /api/v1/hosting/capabilities`,
was read in eight places with eight meanings for "no answer yet".

**The rule, for every screen from now on: no negative UI unless known.** What a
screen reads from the server is always in one of three states, and they never
look alike:

1. **Checking** (not known yet; nobody acts). One quiet line in the colour of
   ordinary text, in a place that does not move the rest of the screen when the
   answer arrives. No "missing", "not ready", "none", "off", no empty list.
2. **Could not check** (unknown result; the person at the screen acts). The
   screen's own sentence says what could not be read, that this does not mean the
   thing is missing, and that nothing was changed; **Retry** / **Tekrar dene**
   reads again and changes nothing. If an earlier answer exists it stays on
   screen under a notice that says it is the earlier answer and when it was read.
3. **Known.** Then, and only then, "missing", "not ready", "empty" or "off", with
   the guidance that state already had.

A control that submits or removes something is enabled only while what it acts on
is known. No form is built or saved from defaults. A read is never repeated as a
change: Retry, "Check again" and a refresh only read.

**The texts.** Keys are in `web/src/i18n/screens` unless noted.

- *An earlier answer is still shown after a failed refresh* (shell,
  `common.staleNotice`; `{time}` is the hour and minute it was read):
  - EN: "This could not be read again from the server just now, so what is shown
    below is as it was at {time}. Nothing was changed. Controls that remove or
    change something are off until it has been read again."
  - TR: "Bu, az önce sunucudan yeniden okunamadı; aşağıda gösterilen, saat {time}
    itibarıyla olan hâlidir. Hiçbir şey değiştirilmedi. Bir şeyi kaldıran ya da
    değiştiren denetimler, yeniden okunana dek kapalıdır."
- *Add domain dialogue, and the DNS records tab of a domain* — checking
  (`dns.checkingServer`): EN "Checking this server’s DNS…" · TR "Bu sunucunun DNS
  durumu kontrol ediliyor…". In the dialogue the form is shown and can be filled
  in, "Create domain" is disabled, and no blocker is drawn.
- *Add domain dialogue* — could not check (`domains.add.dnsUnknown`), with Retry
  and without "Choose a DNS engine":
  - EN: "CelikPanel could not check DNS on this server, so a domain cannot be
    added yet. This does not mean DNS is missing. Nothing was changed and what
    you typed is kept. Try again."
  - TR: "CelikPanel bu sunucunun DNS durumunu kontrol edemedi; bu yüzden şimdilik
    alan adı eklenemiyor. Bu, DNS’in eksik olduğu anlamına gelmez. Hiçbir şey
    değiştirilmedi ve yazdıklarınız duruyor. Tekrar deneyin."
- *Add domain dialogue and Domains page* — known negative: unchanged. No active
  engine: `domains.add.needsDns` with `err.DNS_SERVER_REQUIRED.action`; an engine
  without its identity: `err.DNS_SETTINGS_REQUIRED` with its action. While DNS
  readiness is being checked or could not be checked, the Domains page says
  nothing about DNS and "Add domain" stays available; the dialogue it opens shows
  the checking line or the notice above.
- *Domains page, the list* — checking (`domains.checking`): EN "Reading the
  domain list…" · TR "Alan adı listesi okunuyor…". Could not read
  (`domains.unknown`):
  - EN: "The domain list could not be read from the server, so it is not shown.
    This does not mean there are no domains. Nothing was changed. Try again."
  - TR: "Alan adı listesi sunucudan okunamadı; bu yüzden gösterilmiyor. Bu, alan
    adı olmadığı anlamına gelmez. Hiçbir şey değiştirilmedi. Tekrar deneyin."
  - "No domains yet" / "Henüz alan adı yok" (`domains.empty`) only for a list the
    server answered with no rows.
- *Domains page, a row listed as pending whose saved deletion could not be read*
  (`domains.pendingUnknown`; before this the row silently had no notice):
  - EN: "{name} is listed as pending, but CelikPanel could not read whether a
    deletion is waiting for it. Nothing was changed. Try again."
  - TR: "{name} beklemede görünüyor, ancak CelikPanel onun için bekleyen bir silme
    olup olmadığını okuyamadı. Hiçbir şey değiştirilmedi. Tekrar deneyin."
- *Domains page, subscription usage* (`quota.unknown`): EN "Subscription usage
  could not be read from the server, so it is not shown. Nothing was changed. Try
  again." · TR "Abonelik kullanımı sunucudan okunamadı; bu yüzden gösterilmiyor.
  Hiçbir şey değiştirilmedi. Tekrar deneyin."
- *Databases page, engines* — checking (`databases.checkingServers`): EN "Reading
  the database engines on this server…" · TR "Bu sunucudaki veritabanı motorları
  okunuyor…". Could not read (`databases.serversUnknown`):
  - EN: "The database engines on this server could not be read, so nothing is
    listed. This does not mean no engine is installed. Nothing was changed. Try
    again."
  - TR: "Bu sunucudaki veritabanı motorları okunamadı; bu yüzden hiçbir şey
    listelenmiyor. Bu, kurulu motor olmadığı anlamına gelmez. Hiçbir şey
    değiştirilmedi. Tekrar deneyin."
  - "No database engine installed" with "Go to Services" only for a known empty
    answer.
- *Databases page, the databases and the users of one engine* — checking
  (`databases.checkingDatabases`, `databases.checkingUsers`): EN "Reading the
  databases on this engine…", "Reading the database users on this engine…" · TR
  "Bu motordaki veritabanları okunuyor…", "Bu motordaki veritabanı kullanıcıları
  okunuyor…". Could not read (`databases.databasesUnknown`,
  `databases.usersUnknown`):
  - EN: "The databases on this engine could not be read, so the list is not
    shown. This does not mean there are none. Nothing was changed. Try again." /
    "The database users on this engine could not be read, so the list is not
    shown. This does not mean there are none. Nothing was changed. Try again."
  - TR: "Bu motordaki veritabanları okunamadı; bu yüzden liste gösterilmiyor. Bu,
    veritabanı olmadığı anlamına gelmez. Hiçbir şey değiştirilmedi. Tekrar
    deneyin." / "Bu motordaki veritabanı kullanıcıları okunamadı; bu yüzden liste
    gösterilmiyor. Bu, kullanıcı olmadığı anlamına gelmez. Hiçbir şey
    değiştirilmedi. Tekrar deneyin."
  - The count beside each tab is the number once the list is known, "…" while it
    is read and "–" when it could not be read. "Create database" needs both lists
    known, because its dialogue offers the existing users.
- *A domain's Databases tab* — checking (`db.checking`): EN "Reading this
  domain’s databases…" · TR "Bu alan adının veritabanları okunuyor…". Could not
  read (`db.unknown`):
  - EN: "The databases of this domain could not be read from the server, so the
    list is not shown. This does not mean there are none. Nothing was changed.
    Try again."
  - TR: "Bu alan adının veritabanları sunucudan okunamadı; bu yüzden liste
    gösterilmiyor. Bu, veritabanı olmadığı anlamına gelmez. Hiçbir şey
    değiştirilmedi. Tekrar deneyin."
  - Engines — checking (`db.checkingEngines`): EN "Checking which database
    engines are installed…" · TR "Kurulu veritabanı motorları kontrol ediliyor…".
    Could not check (`db.enginesUnknown`): EN "CelikPanel could not check which
    database engines are installed on this server, so a database cannot be
    created here yet. Nothing was changed. Try again." · TR "CelikPanel bu
    sunucuda hangi veritabanı motorlarının kurulu olduğunu kontrol edemedi; bu
    yüzden şimdilik burada veritabanı oluşturulamıyor. Hiçbir şey değiştirilmedi.
    Tekrar deneyin." There is no default engine: the create form exists only for
    an engine the server named.
- *A domain's connection card* — checking (`conn.checking`): EN "Checking where
  this domain points…" · TR "Bu alan adının nereyi gösterdiği kontrol ediliyor…".
  The card's own read failed (`conn.readFailed`; before this the card vanished):
  - EN: "The connection of this domain could not be checked: CelikPanel did not
    get an answer from this server. This does not mean the domain is not
    connected. Try again."
  - TR: "Bu alan adının bağlantısı kontrol edilemedi: CelikPanel bu sunucudan
    yanıt alamadı. Bu, alan adının bağlı olmadığı anlamına gelmez. Tekrar
    deneyin."
  - The read succeeded and the server says it could not ask the public resolvers
    (`status: unknown`): the status line is the existing `conn.status.unknown`
    ("Public DNS could not be checked" / "Genel DNS kontrol edilemedi") in the
    colour of ordinary text; the two "right now" boxes say `conn.notChecked`, EN
    "could not be checked" · TR "kontrol edilemedi", instead of "nothing yet";
    and in place of "This domain does not point at this server yet…":
    `conn.unknownHelp`, EN "This server could not reach the public DNS resolvers
    just now, so CelikPanel does not know where this domain points. This does not
    mean it is not connected. Check again in a moment. If the domain is not
    connected yet, the values to enter at the company you bought it from are
    below." · TR "Bu sunucu az önce genel DNS çözümleyicilerine ulaşamadı; bu
    yüzden CelikPanel bu alan adının nereyi gösterdiğini bilmiyor. Bu, alan
    adının bağlı olmadığı anlamına gelmez. Biraz sonra tekrar kontrol edin. Alan
    adı henüz bağlı değilse, alan adını aldığınız firmada girilecek değerler
    aşağıdadır."
  - If the nameserver names could not be verified in the same answer, they are
    not called broken and delegating to them is not offered: `conn.routeAUnknown`,
    EN "Whether this server’s nameserver names answer could not be checked
    either, so handing DNS to them is not offered right now. Check again." · TR
    "Bu sunucunun ad sunucusu adlarının yanıt verip vermediği de kontrol
    edilemedi; bu yüzden DNS’i onlara devretmek şu anda sunulmuyor. Tekrar
    kontrol edin."
  - The certificate line: `conn.sslUnknown`, EN "Whether a certificate can be
    issued is not known until public DNS can be checked." · TR "Sertifika alınıp
    alınamayacağı, genel DNS kontrol edilene dek bilinmiyor." Action in all three
    cases: the existing "Check again" / "Tekrar kontrol et", which reads.
- *A domain's PHP settings, installed versions* — checking
  (`php.checkingVersions`): EN "Checking which PHP versions are installed…" · TR
  "Kurulu PHP sürümleri kontrol ediliyor…". Could not check
  (`php.versionsUnknown`): EN "The installed PHP versions could not be checked,
  so only the current version is listed and the version cannot be changed here
  yet. Nothing was changed. Try again." · TR "Kurulu PHP sürümleri kontrol
  edilemedi; bu yüzden yalnız geçerli sürüm listeleniyor ve sürüm şimdilik
  buradan değiştirilemiyor. Hiçbir şey değiştirilmedi. Tekrar deneyin."
- *A domain's hosting type* — "PHP-FPM is not installed" only for a known answer;
  could not check (`hosting.phpUnknown`): EN "CelikPanel could not check whether
  PHP-FPM is installed on this server, so the PHP type is not marked either way.
  Nothing was changed. If PHP-FPM is not installed, applying the PHP type is
  refused. Try again." · TR "CelikPanel bu sunucuda PHP-FPM’in kurulu olup
  olmadığını kontrol edemedi; bu yüzden PHP türü kullanılabilir ya da
  kullanılamaz diye işaretlenmedi. Hiçbir şey değiştirilmedi. PHP-FPM kurulu
  değilse PHP türünü uygulamak reddedilir. Tekrar deneyin."
- *A domain's tabs*: Mail and Databases are removed only when the server is known
  not to have the service; while that is checked or could not be checked they
  stay, and the panel under each says its own state.
- The three settings screens of 2026-10-08 (mail policy, automatic backups,
  scheduled tasks) keep their texts; they now stand on the same layer.

**Two defects corrected in the same screens.**

- *Databases page.* After "Remove account" (or any change to CelikPanel's own
  account on an engine) the strip went on showing the row the page was first
  loaded with: the removed account still "present", and "New password" created it
  again. The strip now always shows the server's latest answer, and its controls
  are off while that answer is being read again or could not be.
- *Connection card.* An answer with `status: unknown` carries `null` lists;
  reading them took the whole page of the domain down. They are read as lists
  now, and `unknown` no longer reads as "does not point here yet" (above).

**How it is kept from coming back.**

- `web/src/lib/remote.ts` is the one way to read: `useRemote(url, decode)` gives
  `loading | known(value, observedAt) | unknown(reason, previous?)`, shares one
  request among everything on screen that reads the same address, and never
  produces a default. `web/src/lib/hostingCapabilities.ts` is the one reader of
  the capabilities. `Checking`, `CouldNotCheck`, `RemoteGate` and `KnownEmpty`
  are in `web/src/components/ui.tsx`.
- *The ratchet* (`web/tests/remote-state-ratchet.test.mjs`) counts, per file, the
  old patterns: a failed read turned into a value (`x.ok ? … : null`), a
  swallowed failure (an empty `catch {}` around a read, `.catch(() => {})`), an
  ignored failure (`if (res.ok) {…}` with no else, `if (!res.ok) return;`), a raw
  read `fetch(` outside `src/lib`, and `<EmptyState>` used without the answer
  that proves it. The numbers are in `web/tests/remote-state-ratchet.json`; they
  may only go down, a file not on the list must have none, and the totals are
  pinned in the test. Before this entry: 46 / 68 / 16 / 126 / 32 in 68 files.
  After it: 37 / 58 / 14 / 109 / 29 in 62 files.
- *The mounted test* (`web/tests/remote-state-mounted.test.mjs`) renders each
  migrated screen with each read withheld — still on its way, dropped, refused,
  not the contract — and requires that none of the negative texts is drawn and no
  control that submits or removes is enabled.

**How to migrate a screen.** Read with `useRemote(url, decode)`; the decoder
throws on an answer that is not the contract instead of filling in a default.
Draw through `<RemoteGate remote checking failed onRetry>` (its children receive
only a value the server sent) or an explicit switch on `remote.state`. Give the
checking line a place whose height does not change when the answer arrives. Draw
"empty" with `<KnownEmpty of={…}>` and compute a requirement with `gateOn`, which
can say "blocked" only for a known answer. Disable every save and delete unless
the state is `known`. After the screen's own change call `retry()`. Add the
checking and could-not-check sentences in both languages; the second says what
could not be read, that this does not mean it is missing, and that nothing was
changed. Then run `node tests/remote-state-ratchet.mjs --tighten` in `web/` and
add the screen to the table of the mounted test.

**Not done.**

- 62 files still read the old way; they are the allow-list. Until a screen is
  migrated it can still show a negative state for an unknown one. (53 after the
  second batch, below.)
- Other readers of the same addresses are untouched: the navigation rail and the
  page of one domain read the domain list on their own. (Both were moved onto
  the shared read in the second batch, below.)
- The Domains page shows nothing of its own when DNS readiness could not be
  checked; the notice and Retry are in the dialogue.
- A could-not-check notice does not say why the read failed.
- Not verified on a real server; one Chrome against a mock.

**Browser inspection (2026-10-09).** In a real, installed Chrome against the
loopback mock (`web/tools/browser-inspect`, scenarios `adddomain`, `domainslist`,
`databases`, `connection`): desktop 1440×900 and phone 390×844, Turkish and
English, light and dark. Covered: the Domains page and the Add domain dialogue
with the capabilities slow (four frames during the read), failing then Retry,
known negative (no engine, no identity, and the dialogue's own blocker) and known
positive, and the dialogue opened over a page that already has the answer; the
domain list slow, failing then Retry, and known empty; the Databases page with
engines and one engine's lists slow, failing, empty and populated, a list that
could not be read again after a delete, and the panel's account after removal; a
domain's connection card slow, failing, `status: unknown` with every list `null`,
known negative and known positive; a domain's database list slow, failing, empty
and populated.

- *Measured in all eight configurations.* In each of the four frames taken while
  the capabilities were on their way, the dialogue showed the form, the checking
  line and a disabled "Create domain"; the name could be typed and both purposes
  could be chosen; no frame showed the blocker. When the answer arrived nothing
  in the dialogue changed place or size. The page and the dialogue together made
  one request; the dialogue opened over a page that had the answer made none and
  started with "Create domain" enabled. What was typed was kept across Retry.
  After a list could not be read again, both delete controls were disabled.
- *Found by looking and corrected.* The connection card was a strip of one line
  while it was checking and then pushed the rest of the Overview down by 186 px
  (83 px on a phone); it now keeps one least height in every state, and nothing
  below it moved in any configuration. "could not be checked" stood in the face
  for literal values; it is words and is set in the text face. "Create Database"
  on a domain's Databases tab was white on the dark theme's light primary; it is
  the shared primary button now.
- *Seen and not changed here.* On a phone the Domains and Databases tables
  scroll sideways, so the delete control is off screen until the table is
  scrolled. A failed read of the domain list leaves the navigation rail's own
  request for it open (the rail is not migrated). A disabled primary button is
  close to an enabled one in the dark theme.
- *Not covered.* Any real server; Safari, Firefox, a screen reader, a touch
  device; the imitation skins; roles other than the administrator. The DNS
  records tab, the PHP settings and the hosting type were not in the browser
  run; their three states are covered by the mounted test only.

#### Second batch: Settings, accounts, a domain's files, certificate and page, import, monitoring, components (2026-10-09)

Source state with component tests and a browser inspection against a loopback
mock; no native run and no installed server. The same rule, applied to the next
screens of the audit. It changes how reads and lost answers are shown in the
interface; no API, stored record, access gate or lifecycle changes, and no
acceptance item is closed. Three things in it need the server and are listed
under "Needs the server" below.

**What these screens showed before.**

- *Settings, two-factor sign-in.* A status read that failed was drawn as "off",
  with the form that sets it up. (The server refuses a second setup, so this was
  misleading, not dangerous.)
- *Settings, the certificate the Panel serves.* A failed read removed the state
  line and left only "Get certificate". An answer in which the Panel had found
  no certificate it could read was drawn as "a trusted certificate ()". A poll
  that got no answer said "Getting certificate…" without end, and a request the
  server had no record of after ten minutes was called failed. After a
  certificate was issued, any tab that had Settings open, on any section, was
  moved to the new address six seconds later, with a toast as the only notice.
- *Accounts.* "No accounts yet" and an empty plan list for a failed read, with
  no notice. A change whose answer was lost left an unhandled error and nothing
  on screen.
- *A domain's files.* "This folder is empty" for a failed read; the rows of the
  folder just left stayed under the new path while the new folder was read.
- *A domain's certificate.* After a successful request, if the read that follows
  it failed, the screen went on showing "No certificate" and the request form,
  unmarked. A request whose connection dropped was called failed.
- *Import.* An apply whose connection dropped showed nothing and offered "Start
  import" again.
- *Dashboard.* The license notice said "An active license is required" when the
  license could only not be verified. A failed read was "0 domains, 0
  databases, 0 users, 0 mail accounts", and with nothing installed the whole
  hosting section left the page. The navigation badge fell to none on a failed
  read.
- *Monitoring.* A poll that failed replaced the charts with "No samples yet".
- *A domain or a component opened by its address.* A lookup that failed, or a
  name the server does not list, returned to the list without a word.
- *A component's page.* A record that could not be read was drawn as "This
  server has not been checked yet", with the scan offered. Install said
  "Installing…" while the page was only asking whether an operation was
  running. Start and stop sent the component's id until the page's second copy
  of the record had loaded (BIND's id is `bind`, its unit `named`). A tool with
  no daemon was "Stopped". Its panels said "No configuration file was found" and
  read the log of a unit nobody had named yet.
- *The install dialogue of the components list.* When the read that says whether
  a component needs an additional repository failed, the repository block was
  hidden and Install was enabled; the version read as "distribution default".

**What they do now, beyond the three states.**

- *The certificate request.* What became of a request is one of: still asked
  about; **could not be confirmed** (polls have had no answer for nine seconds;
  the exact request stays remembered, the page goes on asking every five
  seconds, "Check again" asks at once, a second request is not offered, and the
  secure address is given as a link); **failed** (only when the server reports
  the request as failed; the server's reason is shown and stays on the card);
  **not recorded** (the server answers that it has no such request, still, ten
  minutes after it was sent: nothing was started, and the request can be made
  again); **issued**.
- *The move to the secure address.* Only the page that sent the request moves
  itself, only while its Panel HTTPS section is the one open and the tab is
  visible, and only after it has said where it will reopen and why, for ten
  seconds, with **Stay here**. Opening another section counts as staying. A tab
  that only found the request in the browser's storage follows it and is never
  moved. In every case the card then gives the secure address as a link.
- *A change whose answer did not arrive* (accounts, plans, files, a domain's
  certificate and its settings, two-factor sign-in, start and stop, the
  repository of a component): the screen says that it is not known whether the
  change was made, sends nothing a second time, and reads the state again so the
  person can look before repeating it. A refusal by the server is shown as the
  server's own reason.
- *Import.* An apply that loses its connection (or gets a gateway's answer in
  place of the Panel's: 408, 429, 502, 503, 504) leaves a notice on the page.
  The choices that made the request are frozen and "Start import" is gone.
  "Check {domain}" reads the domain list and nothing else. If the domain is
  there, the import created it; the page links to it and does not start the
  import again. If it is not there, the page says so, offers the check again,
  and only then offers "Start import again".
- *A component's page.* Start, stop and restart exist only for a record that
  names a unit, and send that unit. A record that names none shows no such
  control; a tool, or a runtime without a unit, reads "Installed".
- *A domain's tabs.* Which tabs exist follows the last answer the server gave. A
  later read of the capabilities that fails neither brings back a tab the
  server ruled out nor takes one away, and the person is moved only off a tab
  that is no longer there.
- *Counts.* The four dashboard counts, the totals above the account and plan
  lists and the navigation badge are a number only for an answer: "…" while it
  is read, "–" when it could not be read (no badge in the navigation).
- *The order on the certificate card.* The state of the certificate, or what
  became of the request, comes first; then the three preparation steps; then a
  request that is not settled, beside the form it was sent from. A notice that
  appears away from where the person is looking is scrolled into view (also on
  the import page).

**The texts.** Keys are in `web/src/i18n` (`common.*` in the shell catalogue,
the rest in `screens` and `screens/server`).

- *A change whose answer did not arrive, on any of these screens (shell)*
  - `common.resultUnknown`
    - EN: "The connection dropped before the answer arrived, so it is not known
      whether the change was made. Nothing is sent a second time. What is shown
      is being read again; check it before repeating the action."
    - TR: "Yanıt gelmeden bağlantı koptu; bu yüzden değişikliğin yapılıp
      yapılmadığı bilinmiyor. Hiçbir şey ikinci kez gönderilmez. Gösterilen
      yeniden okunuyor; işlemi yinelemeden önce ona bakın."
- *Settings, two-factor sign-in: checking, could not check, a change whose
  answer was lost*
  - `settings.2fa.checking`
    - EN: "Checking whether two-factor authentication is on for this account…"
    - TR: "Bu hesapta iki faktörlü doğrulamanın açık olup olmadığı kontrol
      ediliyor…"
  - `settings.2fa.unknown`
    - EN: "CelikPanel could not check whether two-factor authentication is on
      for this account, so neither turning it on nor turning it off is offered.
      This does not mean it is off. Nothing was changed. Try again."
    - TR: "CelikPanel bu hesapta iki faktörlü doğrulamanın açık olup olmadığını
      kontrol edemedi; bu yüzden açma da kapatma da sunulmuyor. Bu, kapalı
      olduğu anlamına gelmez. Hiçbir şey değiştirilmedi. Tekrar deneyin."
  - `settings.2fa.resultUnknown`
    - EN: "The connection dropped before the answer arrived, so it is not known
      whether the change was made. CelikPanel is reading the current state
      again; nothing is sent a second time."
    - TR: "Yanıt gelmeden bağlantı koptu; bu yüzden değişikliğin yapılıp
      yapılmadığı bilinmiyor. CelikPanel güncel durumu yeniden okuyor; hiçbir
      şey ikinci kez gönderilmez."
- *Settings, the certificate the Panel serves: checking, could not read, the
  Panel found none it could read*
  - `panelCert.checking`
    - EN: "Reading the certificate the Panel serves…"
    - TR: "Panelin sunduğu sertifika okunuyor…"
  - `panelCert.unknown`
    - EN: "The certificate the Panel serves could not be read from the server,
      so its state is not shown and a new one cannot be requested yet. This does
      not mean the certificate is missing or invalid. Nothing was changed. Try
      again."
    - TR: "Panelin sunduğu sertifika sunucudan okunamadı; bu yüzden durumu
      gösterilmiyor ve şimdilik yenisi istenemiyor. Bu, sertifikanın eksik ya da
      geçersiz olduğu anlamına gelmez. Hiçbir şey değiştirilmedi. Tekrar
      deneyin."
  - `panelCert.notReadable`
    - EN: "The Panel answered, but it found no certificate it could read in its
      certificate folder, so it cannot say which one it serves. Nothing was
      changed."
    - TR: "Panel yanıt verdi, ancak sertifika klasöründe okuyabildiği bir
      sertifika bulamadı; bu yüzden hangisini sunduğunu söyleyemiyor. Hiçbir şey
      değiştirilmedi."
- *The same card, a request whose result could not be confirmed (with "Check
  again" and a link to the secure address)*
  - `panelCert.unconfirmed`
    - EN: "CelikPanel could not confirm the result of the certificate request
      for {domain}: this page is not getting an answer about it. The request may
      still be running, may have finished or may have failed. Nothing else was
      started, and a second request is not offered until this one is known. If
      the Panel has restarted with the new certificate, it now answers at
      {address}."
    - TR: "CelikPanel, {domain} için sertifika isteğinin sonucunu doğrulayamadı:
      bu sayfa onunla ilgili yanıt alamıyor. İstek hâlâ sürüyor, tamamlanmış ya
      da başarısız olmuş olabilir. Başka hiçbir şey başlatılmadı; bu isteğin
      sonucu bilinene dek ikinci bir istek sunulmaz. Panel yeni sertifikayla
      yeniden başladıysa artık {address} adresinde yanıt verir."
  - `panelCert.checkAgain`
    - EN: "Check again"
    - TR: "Tekrar kontrol et"
  - `panelCert.openSecure`
    - EN: "Open the secure address"
    - TR: "Güvenli adresi aç"
- *The same card, a request the server reports as failed, with and without a
  reason; a request the server never recorded*
  - `panelCert.failedDetail`
    - EN: "The certificate for {domain} was not issued. The server reported:
      {reason} The Panel keeps serving its current certificate. Correct the
      cause, then request the certificate again."
    - TR: "{domain} için sertifika alınamadı. Sunucunun bildirdiği: {reason}
      Panel mevcut sertifikasını sunmayı sürdürüyor. Nedeni giderin, sonra
      sertifikayı yeniden isteyin."
  - `panelCert.failedPlain`
    - EN: "The certificate for {domain} was not issued, and the server gave no
      reason. The Panel keeps serving its current certificate. Check the three
      steps above, then request the certificate again."
    - TR: "{domain} için sertifika alınamadı ve sunucu bir neden bildirmedi.
      Panel mevcut sertifikasını sunmayı sürdürüyor. Yukarıdaki üç adımı kontrol
      edin, sonra sertifikayı yeniden isteyin."
  - `panelCert.notRecorded`
    - EN: "The server has no record of the certificate request for {domain}, so
      it was not started and nothing was changed. The certificate state above
      was read again; you can request the certificate again."
    - TR: "Sunucuda {domain} için sertifika isteğinin kaydı yok; yani istek
      başlatılmadı ve hiçbir şey değiştirilmedi. Yukarıdaki sertifika durumu
      yeniden okundu; sertifikayı yeniden isteyebilirsiniz."
- *The same card after the certificate was issued: the page that asked, before
  it moves ({seconds} counts down)*
  - `panelCert.reopen.title`
    - EN: "Certificate issued for {domain}"
    - TR: "{domain} için sertifika alındı"
  - `panelCert.reopen.body`
    - EN: "The Panel is restarting to serve the new certificate. The certificate
      is valid for {domain} only, so this page will reopen at the Panel’s secure
      address, {address}, in {seconds} s. Because that is a different address,
      you may be asked to sign in again there."
    - TR: "Panel yeni sertifikayı sunmak için yeniden başlıyor. Sertifika yalnız
      {domain} için geçerli olduğundan bu sayfa {seconds} sn içinde Panelin
      güvenli adresinde, {address} adresinde yeniden açılacak. Bu farklı bir
      adres olduğu için orada yeniden oturum açmanız istenebilir."
  - `panelCert.reopen.reload`
    - EN: "The Panel is restarting to serve the new certificate. This page will
      reload in {seconds} s so that the browser uses it."
    - TR: "Panel yeni sertifikayı sunmak için yeniden başlıyor. Tarayıcının onu
      kullanması için bu sayfa {seconds} sn içinde yeniden yüklenecek."
  - `panelCert.reopen.stay`
    - EN: "Stay here"
    - TR: "Burada kal"
- *The same card after "Stay here", in another section, or in another tab*
  - `panelCert.reopen.stayed`
    - EN: "The Panel restarted to serve the new certificate, which is valid for
      {domain} only. This page was left where it is; the browser may warn about
      the certificate at this address. The Panel’s secure address is {address}."
    - TR: "Panel yeni sertifikayı sunmak için yeniden başladı; sertifika yalnız
      {domain} için geçerlidir. Bu sayfa olduğu yerde bırakıldı; tarayıcı bu
      adreste sertifika uyarısı gösterebilir. Panelin güvenli adresi: {address}"
- *Accounts: the list and the plans*
  - `users.checking`
    - EN: "Reading the accounts…"
    - TR: "Hesaplar okunuyor…"
  - `users.unknown`
    - EN: "The accounts could not be read from the server, so the list is not
      shown. This does not mean there are no accounts. Nothing was changed. Try
      again."
    - TR: "Hesaplar sunucudan okunamadı; bu yüzden liste gösterilmiyor. Bu,
      hesap olmadığı anlamına gelmez. Hiçbir şey değiştirilmedi. Tekrar
      deneyin."
  - `users.plansUnknown`
    - EN: "The plans could not be read from the server, so an account cannot be
      created here yet. This does not mean there are no plans. Nothing was
      changed. Try again."
    - TR: "Planlar sunucudan okunamadı; bu yüzden şimdilik burada hesap
      oluşturulamıyor. Bu, plan olmadığı anlamına gelmez. Hiçbir şey
      değiştirilmedi. Tekrar deneyin."
  - `plans.checking`
    - EN: "Reading the plans…"
    - TR: "Planlar okunuyor…"
  - `plans.unknown`
    - EN: "The plans could not be read from the server, so the list is not
      shown. This does not mean there are no plans. Nothing was changed. Try
      again."
    - TR: "Planlar sunucudan okunamadı; bu yüzden liste gösterilmiyor. Bu, plan
      olmadığı anlamına gelmez. Hiçbir şey değiştirilmedi. Tekrar deneyin."
- *A domain page opened by its address*
  - `domain.checking`
    - EN: "Reading this domain…"
    - TR: "Bu alan adı okunuyor…"
  - `domain.unknown`
    - EN: "This domain could not be read from the server, so its page is not
      shown. This does not mean the domain is gone. Nothing was changed. Try
      again."
    - TR: "Bu alan adı sunucudan okunamadı; bu yüzden sayfası gösterilmiyor. Bu,
      alan adının kaldırıldığı anlamına gelmez. Hiçbir şey değiştirilmedi.
      Tekrar deneyin."
  - `domain.absent`
    - EN: "This domain is not on this server"
    - TR: "Bu alan adı bu sunucuda değil"
  - `domain.absentHint`
    - EN: "The server answered, and its list has no such domain. It may have
      been removed, or the address may be mistyped. Nothing was changed."
    - TR: "Sunucu yanıt verdi ve listesinde böyle bir alan adı yok. Kaldırılmış
      ya da adres yanlış yazılmış olabilir. Hiçbir şey değiştirilmedi."
  - `domain.noAccess`
    - EN: "This account has no access to this domain"
    - TR: "Bu hesabın bu alan adına erişimi yok"
  - `domain.noAccessHint`
    - EN: "The domain is on this server, but no part of it is shared with this
      account. The account owner can grant access under Team members."
    - TR: "Alan adı bu sunucuda, ancak hiçbir bölümü bu hesapla paylaşılmamış.
      Hesap sahibi, Ekip üyeleri altından erişim verebilir."
- *A domain’s files*
  - `files.checking`
    - EN: "Reading this folder…"
    - TR: "Bu klasör okunuyor…"
  - `files.unknown`
    - EN: "This folder could not be read from the server, so its contents are
      not shown. This does not mean the folder is empty. Nothing was changed.
      Try again."
    - TR: "Bu klasör sunucudan okunamadı; bu yüzden içeriği gösterilmiyor. Bu,
      klasörün boş olduğu anlamına gelmez. Hiçbir şey değiştirilmedi. Tekrar
      deneyin."
  - `files.contentUnknown`
    - EN: "The contents of this file could not be read from the server, so it
      was not opened for editing. Nothing was changed. Try again."
    - TR: "Bu dosyanın içeriği sunucudan okunamadı; bu yüzden düzenlemek için
      açılmadı. Hiçbir şey değiştirilmedi. Tekrar deneyin."
  - `files.uploadUnreadable`
    - EN: "The browser could not read {name} from this device, so nothing was
      uploaded. Choose the file again."
    - TR: "Tarayıcı {name} dosyasını bu cihazdan okuyamadı; bu yüzden hiçbir şey
      yüklenmedi. Dosyayı yeniden seçin."
- *A domain’s certificate*
  - `ssl.checking`
    - EN: "Reading this domain’s certificate…"
    - TR: "Bu alan adının sertifikası okunuyor…"
  - `ssl.unknown`
    - EN: "The certificate of this domain could not be read from the server, so
      its state is not shown and a certificate cannot be requested or removed
      here yet. This does not mean the domain has no certificate. Nothing was
      changed. Try again."
    - TR: "Bu alan adının sertifikası sunucudan okunamadı; bu yüzden durumu
      gösterilmiyor ve şimdilik buradan sertifika istenemiyor ya da
      kaldırılamıyor. Bu, alan adının sertifikası olmadığı anlamına gelmez.
      Hiçbir şey değiştirilmedi. Tekrar deneyin."
  - `ssl.rereading`
    - EN: "Reading the certificate again. What is shown below is the earlier
      answer; the controls are off until the server has answered…"
    - TR: "Sertifika yeniden okunuyor. Aşağıda gösterilen önceki yanıttır;
      sunucu yanıt verene dek denetimler kapalı…"
  - `ssl.checkingProviders`
    - EN: "Reading the certificate authorities this server offers…"
    - TR: "Bu sunucunun sunduğu sertifika yetkilileri okunuyor…"
  - `ssl.providersUnknown`
    - EN: "The certificate authorities this server offers could not be read, so
      a certificate cannot be requested here yet. Nothing was changed. Try
      again."
    - TR: "Bu sunucunun sunduğu sertifika yetkilileri okunamadı; bu yüzden
      şimdilik buradan sertifika istenemiyor. Hiçbir şey değiştirilmedi. Tekrar
      deneyin."
- *Import: the subscriptions and the archive*
  - `import.checkingSubs`
    - EN: "Reading the subscriptions…"
    - TR: "Abonelikler okunuyor…"
  - `import.subsUnknown`
    - EN: "The subscriptions could not be read from the server, so a target
      cannot be chosen and the import cannot be started yet. This does not mean
      there are no subscriptions. Nothing was changed. Try again."
    - TR: "Abonelikler sunucudan okunamadı; bu yüzden şimdilik hedef seçilemiyor
      ve içe aktarım başlatılamıyor. Bu, abonelik olmadığı anlamına gelmez.
      Hiçbir şey değiştirilmedi. Tekrar deneyin."
  - `import.noSubs`
    - EN: "There is no subscription to import into yet. Create an account with a
      plan under Accounts first."
    - TR: "İçe aktarılacak bir abonelik henüz yok. Önce Hesaplar altında planlı
      bir hesap oluşturun."
  - `import.inspectUnanswered`
    - EN: "The server did not answer, so the archive was not inspected.
      Inspecting only reads the archive; nothing was changed. Try again."
    - TR: "Sunucu yanıt vermedi; bu yüzden arşiv incelenmedi. İnceleme arşivi
      yalnız okur; hiçbir şey değiştirilmedi. Tekrar deneyin."
- *Import: an apply whose answer was lost*
  - `import.unknown.title`
    - EN: "The result of this import is not known"
    - TR: "Bu içe aktarımın sonucu bilinmiyor"
  - `import.unknown.body`
    - EN: "The connection dropped before the server answered. The import may
      have run completely, in part, or not at all. Nothing is sent again by
      itself, and starting it again is not offered until you have checked. Check
      whether {domain} is on this server now; checking only reads."
    - TR: "Sunucu yanıt vermeden bağlantı koptu. İçe aktarım tamamen, kısmen
      çalışmış ya da hiç çalışmamış olabilir. Hiçbir şey kendiliğinden yeniden
      gönderilmez; siz kontrol edene dek yeniden başlatma sunulmaz. {domain}
      alan adının şu an bu sunucuda olup olmadığını kontrol edin; kontrol yalnız
      okur."
  - `import.unknown.check`
    - EN: "Check {domain}"
    - TR: "{domain} alan adını kontrol et"
  - `import.unknown.checkAgain`
    - EN: "Check {domain} again"
    - TR: "{domain} alan adını yeniden kontrol et"
  - `import.unknown.unreadable`
    - EN: "The domain list could not be read, so it is still not known whether
      the import ran. Nothing was changed. Check again."
    - TR: "Alan adı listesi okunamadı; bu yüzden içe aktarımın çalışıp
      çalışmadığı hâlâ bilinmiyor. Hiçbir şey değiştirilmedi. Yeniden kontrol
      edin."
  - `import.unknown.present`
    - EN: "{domain} is on this server now, so the import created it. Which of
      its files, mail, DNS records and databases were imported is not known
      here, and the import is not started again from this page. Open the domain
      and look at each of them."
    - TR: "{domain} şu an bu sunucuda; yani içe aktarım onu oluşturdu.
      Dosyalarından, postasından, DNS kayıtlarından ve veritabanlarından
      hangilerinin aktarıldığı burada bilinmiyor ve içe aktarım bu sayfadan
      yeniden başlatılmaz. Alan adını açıp her birine bakın."
  - `import.unknown.open`
    - EN: "Open {domain}"
    - TR: "{domain} alan adını aç"
  - `import.unknown.absent`
    - EN: "{domain} is not on this server at this moment, so the import has not
      created it. If the server is still working on the archive it can appear
      later: check again in a moment. If it is still absent, you can start the
      import again."
    - TR: "{domain} şu an bu sunucuda değil; yani içe aktarım onu oluşturmadı.
      Sunucu hâlâ arşiv üzerinde çalışıyorsa sonradan görünebilir: biraz sonra
      yeniden kontrol edin. Hâlâ yoksa içe aktarımı yeniden başlatabilirsiniz."
  - `import.runAgain`
    - EN: "Start import again"
    - TR: "İçe aktarımı yeniden başlat"
- *Dashboard: the license notice when the license could not be verified; a count
  that could not be read*
  - `license.noticeUnverified`
    - EN: "CelikPanel could not verify the license just now. This does not mean
      your license is missing or expired, and nothing was changed. Existing
      sites, mail, databases and scheduled tasks keep running. You can check
      again under License."
    - TR: "CelikPanel lisansı şu an doğrulayamadı. Bu, lisansınızın eksik ya da
      süresinin dolmuş olduğu anlamına gelmez ve hiçbir şey değiştirilmedi.
      Mevcut siteler, e-posta, veritabanları ve zamanlanmış görevler çalışmaya
      devam eder. Lisans bölümünden yeniden kontrol edebilirsiniz."
  - `license.noticeOpen`
    - EN: "Open License"
    - TR: "Lisans bölümünü aç"
  - `dashboard.countUnread`
    - EN: "could not be read"
    - TR: "okunamadı"
- *Monitoring*
  - `monitoring.checking`
    - EN: "Reading the recorded measurements…"
    - TR: "Kaydedilen ölçümler okunuyor…"
  - `monitoring.unknown`
    - EN: "The recorded measurements could not be read from the server, so no
      charts are shown. This does not mean nothing was recorded. Nothing was
      changed. Try again."
    - TR: "Kaydedilen ölçümler sunucudan okunamadı; bu yüzden grafik
      gösterilmiyor. Bu, hiçbir şey kaydedilmediği anlamına gelmez. Hiçbir şey
      değiştirilmedi. Tekrar deneyin."
- *A component’s page: its record*
  - `svc.checkingRecord`
    - EN: "Reading what is known about {name} on this server…"
    - TR: "Bu sunucuda {name} hakkında bilinen okunuyor…"
  - `svc.recordUnread`
    - EN: "Could not be read"
    - TR: "Okunamadı"
  - `svc.recordUnknown`
    - EN: "CelikPanel could not read what is known about {name} on this server,
      so its state is not shown and nothing is offered for it. This does not
      mean {name} is missing, stopped or unchecked. Nothing was changed. Try
      again."
    - TR: "CelikPanel bu sunucuda {name} hakkında bilineni okuyamadı; bu yüzden
      durumu gösterilmiyor ve onun için hiçbir işlem sunulmuyor. Bu, {name}
      bileşeninin eksik, durmuş ya da bakılmamış olduğu anlamına gelmez. Hiçbir
      şey değiştirilmedi. Tekrar deneyin."
  - `svc.recordStale`
    - EN: "The state of {name} could not be read again just now, so what is
      shown is the earlier answer. Nothing was changed. Start, stop and restart
      are off until it has been read again."
    - TR: "{name} durumu az önce yeniden okunamadı; bu yüzden gösterilen önceki
      yanıttır. Hiçbir şey değiştirilmedi. Başlat, durdur ve yeniden başlat,
      yeniden okunana dek kapalıdır."
  - `svc.installChecking`
    - EN: "Checking for a running operation…"
    - TR: "Süren bir işlem var mı, kontrol ediliyor…"
  - `component.checking`
    - EN: "Reading this component’s record…"
    - TR: "Bu bileşenin kaydı okunuyor…"
  - `component.unknown`
    - EN: "This component’s record could not be read from the server, so its
      unit, versions, ports, configuration files and log are not shown. This
      does not mean it has none. Nothing was changed. Try again."
    - TR: "Bu bileşenin kaydı sunucudan okunamadı; bu yüzden birimi, sürümleri,
      portları, ayar dosyaları ve günlüğü gösterilmiyor. Bu, bunların olmadığı
      anlamına gelmez. Hiçbir şey değiştirilmedi. Tekrar deneyin."
  - `component.absent`
    - EN: "This server’s catalogue has no component “{id}”"
    - TR: "Bu sunucunun kataloğunda “{id}” bileşeni yok"
  - `component.absentHint`
    - EN: "The server answered, and its list has no such component. The address
      may be mistyped, or the component is not offered on this server. Nothing
      was changed."
    - TR: "Sunucu yanıt verdi ve listesinde böyle bir bileşen yok. Adres yanlış
      yazılmış olabilir ya da bileşen bu sunucuda sunulmuyor. Hiçbir şey
      değiştirilmedi."
- *A component’s page: its log*
  - `component.logsChecking`
    - EN: "Reading the log of {unit}…"
    - TR: "{unit} günlüğü okunuyor…"
  - `component.logsUnknown`
    - EN: "The log of {unit} could not be read from the server, so no lines are
      shown. This does not mean the log is empty. Nothing was changed. Try
      again."
    - TR: "{unit} günlüğü sunucudan okunamadı; bu yüzden hiçbir satır
      gösterilmiyor. Bu, günlüğün boş olduğu anlamına gelmez. Hiçbir şey
      değiştirilmedi. Tekrar deneyin."
  - `component.logsNoMatch`
    - EN: "No line in the log contains “{filter}”."
    - TR: "Günlükte “{filter}” içeren satır yok."
- *The install dialogue of the components list*
  - `services.repo.checking`
    - EN: "Checking whether this component needs an additional package
      repository…"
    - TR: "Bu bileşenin ek bir paket deposuna ihtiyacı var mı, kontrol
      ediliyor…"
  - `services.repo.unknown`
    - EN: "CelikPanel could not check whether {name} needs an additional package
      repository on this server, so installing is not offered yet. This does not
      mean a repository is missing. Nothing was changed. Try again."
    - TR: "CelikPanel, {name} bileşeninin bu sunucuda ek bir paket deposuna
      ihtiyacı olup olmadığını kontrol edemedi; bu yüzden şimdilik kurulum
      sunulmuyor. Bu, deponun eksik olduğu anlamına gelmez. Hiçbir şey
      değiştirilmedi. Tekrar deneyin."
  - `services.repo.stale`
    - EN: "The package repository of {name} could not be read again just now, so
      what is shown below is the earlier answer. Nothing was changed. Installing
      and changing the repository are off until it has been read again."
    - TR: "{name} bileşeninin paket deposu az önce yeniden okunamadı; bu yüzden
      aşağıda gösterilen önceki yanıttır. Hiçbir şey değiştirilmedi. Kurulum ve
      depo değişikliği, yeniden okunana dek kapalıdır."
  - `services.versionUnknown`
    - EN: "could not be checked"
    - TR: "kontrol edilemedi"
- *The help drawer*
  - `help.loading`
    - EN: "Fetching the help text…"
    - TR: "Yardım metni getiriliyor…"
  - `help.unknown`
    - EN: "The help text could not be fetched from the panel. Nothing was
      changed. Try again."
    - TR: "Yardım metni panelden getirilemedi. Hiçbir şey değiştirilmedi. Tekrar
      deneyin."
- *Setup guide, the sentence that names the button (the button reads "Edit plan"
  / "Planı düzenle")*
  - `setup.guide.accessDNSResume`
    - EN: "This prerequisite is checked automatically. After it passes, the same
      setup continues. To change the reviewed names or addresses, use Edit plan
      below."
    - TR: "Bu gereksinim otomatik kontrol edilir. Doğrulanınca aynı kurulum
      devam eder. İncelenen adları veya adresleri değiştirmek için aşağıdaki
      Planı düzenle düğmesini kullanın."

**Corrected in the same screens.**

- The sentence in the setup guide named a button "Edit setup plan" /
  "Kurulum planını düzenle"; the button reads "Edit plan" / "Planı düzenle". The
  sentence now names it as it is written.
- In the dark theme the scrim of the access hold and of the reload notice is
  drawn at half strength. The page was already navy, and at the strength the
  light theme needs, small muted text under those layers was near 1.5:1.
- On a phone the start, stop and restart controls of a component ran off the
  right edge; they wrap now.
- A log filter that matched no line said "No log entries"; it now says that no
  line contains the filter.

**How it is kept from coming back.**

- *The ratchet.* After this batch: 27 / 43 / 12 / 83 / 25 in 53 files (after the
  first: 37 / 58 / 14 / 109 / 29 in 62). With the database and mail
  configuration screens of the next entry in the same tree: 20 / 36 / 10 / 71 /
  23 in 47 files, which is what the test pins. Off the list for good: `Settings`,
  `UsersPage`, `DomainFileManager`, `DomainSSLSettings`, `DomainDetail`,
  `ImportPage`, `LicenseNotice`, `MonitoringPage`, `ComponentDetail`, and the
  new `ServiceRecordLookup`. Lower but still listed: `App` (one response
  observer), `ServiceList` (the install dialogue moved; the list itself did
  not), `Dashboard` (the three count reads moved), `Layout` (the domain badge
  moved), `ServiceShell` (no count changed: its read, its check and its install
  are pinned line by line by three safety contracts, so it got a "could not be
  read" state inside that structure instead of a new reader).
- *One reader per address.* `lib/managedServices.ts` (the stored component
  records, through the operation tracker's fail-closed decoder),
  `lib/subscriptions.ts`, `lib/accounts.ts`; the domain list is read by the
  Domains page, a domain's page, its lookup by name, the dashboard and the
  navigation rail through one address and one decoder, so they share a request.
  The stored component records have one decoder for every reader, the
  PostgreSQL and MariaDB pages of the next entry among them
  (`useComponentConfigFiles` is `useManagedServices` with one fact taken out):
  it also refuses a list of configuration files that is not a list. A section
  that mounts within 30 seconds of the page's own read uses that answer and
  sends nothing, as the hosting capabilities already did, so a component's page
  makes one shared request beside its header's own.
  `Remote` carries the HTTP status of a refusal, so "no such record" can be told
  from "no answer"; `countText` writes a count; `CouldNotCheck` takes a second
  way to look beside Retry.
- *The mounted test* gained every screen above: 12 more rows of the table (each
  read withheld four ways, then answered negatively) and 14 tests of what the
  screens do around their own change: the certificate request seen from the page
  that asked and from another tab; a poll with no answer; a lost answer in
  Accounts; a folder change; a certificate request whose re-read answers and one
  whose re-read fails; the import's lost apply with the domain present and
  absent; the license notice; a failed monitoring poll; a domain opened by
  name; a component's record, its unit and its Install label; and one test that
  reads the source of the four screens this file cannot mount.
- *Room.* The help texts (about 100 KiB for both languages) were a static part
  of every page that carries the Help button and had brought the Settings route
  to 0.29 KiB of its limit. They are fetched when a help drawer is opened; the
  drawer says that it is fetching, or that it could not, with Retry. The bundle
  check names that chunk, so merging it back fails the build. No limit was
  raised: Settings 272.90 → 180.67 KiB (79.71 → 48.35 gzip), a domain's page
  236.45 → 139.31 KiB.

**Needs the server; not changed here.**

- `GET /api/v1/panel/certificate` answers `https_enabled: false, self_signed:
  false` both when there is no certificate file and when the file could not be
  read or parsed. The interface now says that the Panel found no certificate it
  could read; it cannot say which of the two it is.
- The import's apply has no request identity and no operation record, and it
  runs on the request's own context. After a lost answer its result can only be
  inferred from the domain list. In the browser run, one send by the page
  reached the mock on six or seven connections (the browser repeats a request on
  a connection that is closed under it), which is harmless against a mock and
  is exactly what an idempotency key exists for. Since 2026-10-10 the apply
  carries a request identity (D-029; the entry of that date below).
- A change whose answer was lost (accounts, plans, files) has no identity
  either; the screen can only read the state again.

**Not done.**

- 47 files still read the old way (53 before the database and mail
  configuration screens of the next entry). Of this batch's screens: the components list
  outside its install dialogue, the dashboard outside its counts (system
  figures, firewall, audit trail, component summary), the navigation rail's
  version and component reads, and `ServiceShell`'s reader.
- The dashboard's "Needs attention" list depends on the domain list and appears
  when that arrives; with the list made slow on purpose, everything under it
  moved down by 118 px (158 px on a phone). In use the rail has already read the
  list when the dashboard opens.
- A count on the dashboard that could not be read has no Retry of its own; the
  page the card opens has it.
- The license notice says nothing when its own read fails.
- Roles other than the administrator were not exercised for these screens.

**Browser inspection of this batch (2026-10-09).** In a real, installed Chrome
against the loopback mock (`web/tools/browser-inspect`, scenarios `twofactor`,
`panelcert`, `accounts`, `files`, `domainssl`, `importer`, `dashboard`,
`monitoring`, `lookup`, `component`, `installdialog`, `scrim`): desktop 1440×900
and phone 390×844, Turkish and English, light and dark; 69 states in each of the
eight configurations.

- *Measured in all eight configurations.* No state drew a negative sentence
  before the server had said so, no checking state drew a notice, and no failed
  read still said that it was checking. After the certificate was issued, the
  page that asked moved once, to `https://panel.example.com:<port>/`, after its
  ten seconds on its own section; after "Stay here", from another section and
  in another tab nothing moved. While the result of a request could not be
  confirmed, "Get certificate" was disabled. The import page sent the apply
  once; the check requested `GET /api/v1/domains` and nothing else; "Start
  import again" was offered only after the domain was found absent. The
  dashboard counts read "…" and then numbers, and "–" for failed reads; the
  navigation badge was absent and then "2". After the poll that failed a minute
  later, every monitoring chart was still drawn under the notice. A folder
  opened while its read was slow showed none of the rows of the folder just
  left. The four pages opened by their address stayed on it. A component whose
  record could not be read showed "Could not be read" and only Help; one
  without a unit showed "Installed" and only Help. In the install dialogue
  Install was disabled while the repository was checked, when it could not be
  checked, and for a required repository that is not enabled. The help text was
  requested once, when the drawer was opened. A domain's tabs were the same
  before and after a capability read that failed. Between each checking state
  and the known one that followed it, nothing that was measured changed place
  or size, except on the dashboard (below).
- *Found by looking and corrected.* On a phone the certificate card began with
  its three preparation steps, so the state and "could not be confirmed" were
  below the fold; the state now comes first and a notice that appears is
  scrolled into view. The certificate's state line grew by 34 px on a phone
  when the answer arrived, and the two-factor card by 12 px; both keep a least
  height for their width. "Check again" and the link to the secure address were
  two stacked blocks; they share a row. While a domain's certificate was read
  again after a request, "No certificate" stood under a success toast with a
  line that only said it was reading; the line now says that what is shown is
  the earlier answer. A tool with no daemon read "Stopped" at the top of its
  page. On a phone the start, stop and restart controls ran off the right edge.
  The import's notice appeared at the end of a long column, out of view on a
  phone.
- *Seen and not changed here.* The dashboard's attention list (above, "Not
  done"). On a phone the account and file tables scroll sideways, so their row
  controls are off screen until the table is scrolled. A disabled primary
  button is close to an enabled one in the dark theme (the install dialogue).
  The success toast covers the theme and account controls for its few seconds.
- *Not covered.* Any real server, certificate or restart: the move to the secure
  address was recorded and stopped, never followed. Safari, Firefox, a screen
  reader, a touch device; the imitation skins; roles other than the
  administrator. The forms that create an account or a plan were not submitted.
  The setup-guide sentence was changed in the catalogue and not seen on screen.

#### Third batch: service pages, the dashboard's attention list, the DNS settings and the DNS engine's stalled change (2026-10-09)

Source state with component tests and a browser inspection against a loopback
mock; no native run and no installed server. The same rule, applied to a smaller
set than planned: this batch was cut down so that what it changes could be
verified, and the rest of the allow-list is untouched (see "Not done"). It
changes how reads are shown in the interface and who sends one request of the
DNS engine card; no API, stored record, access gate or lifecycle changes, and no
acceptance item is closed.

**What these screens showed before.**

- *Fail2ban.* A read that failed or had not answered was an empty list: "No
  jails active" and "No banned IPs" on a server that had both, with 0 beside the
  two tabs, and no settings tab content at all.
- *Nginx.* Every value was "—" and the rate limits were "No rate-limit zones
  defined" while the three reads were on their way and after they failed.
- *PHP.* "No extensions found" for the same two cases; a switch was changed on
  screen before the server had answered and put back if it refused. The php.ini
  editor reported a failed read with a browser alert and then drew nothing.
- *Dovecot.* Both figures were "—" without a word.
- *PowerDNS.* The page read the component records on its own; when that read
  failed it showed no file list and said nothing.
- *DNS settings.* A failed first read was a red banner with no way to read again.
- *Dashboard.* Whatever `GET /api/v1/firewall` answered was stored as the
  firewall's state. An answer without `enabled` — the Agent's own error sent with
  a 200 — drew "Firewall is off — all ports are open" with "Turn on". The "Needs
  attention" section appeared when the slowest read answered and pushed the page
  down by 118 px (158 px on a phone).

**The texts.** Keys are in `web/src/i18n/screens/server` unless noted.

- *Fail2ban, the jails* — checking (`f2b.jails.checking`): EN "Reading Fail2ban’s
  jails…" · TR "Fail2ban’in hapishaneleri okunuyor…". Could not read
  (`f2b.jails.unknown`):
  - EN: "Fail2ban’s jails could not be read from the server, so they are not
    listed. This does not mean there are none. Nothing was changed. Try again."
  - TR: "Fail2ban’in hapishaneleri sunucudan okunamadı; bu yüzden listelenmiyor. Bu,
    hapishane olmadığı anlamına gelmez. Hiçbir şey değiştirilmedi. Tekrar deneyin."
- *Fail2ban, the banned addresses* — checking (`f2b.banned.checking`): EN
  "Reading the addresses Fail2ban has banned…" · TR "Fail2ban’in yasakladığı
  adresler okunuyor…". Could not read (`f2b.banned.unknown`):
  - EN: "The addresses Fail2ban has banned could not be read from the server, so
    they are not listed. This does not mean none is banned. Nothing was changed.
    Try again."
  - TR: "Fail2ban’in yasakladığı adresler sunucudan okunamadı; bu yüzden
    listelenmiyor. Bu, yasaklı adres olmadığı anlamına gelmez. Hiçbir şey
    değiştirilmedi. Tekrar deneyin."
  - "Unban" exists only for a row the server listed. After it, both lists are
    read again whatever the answer was; if that read fails the earlier list stays
    under the shared notice (`common.staleNotice`) and "Unban" is off.
- *Fail2ban, the settings* — checking (`f2b.config.checking`): EN "Reading
  Fail2ban’s settings…" · TR "Fail2ban’in ayarları okunuyor…". Could not read
  (`f2b.config.unknown`): EN "Fail2ban’s settings could not be read from the
  server, so they are not shown. Nothing was changed. Try again." · TR
  "Fail2ban’in ayarları sunucudan okunamadı; bu yüzden gösterilmiyor. Hiçbir şey
  değiştirilmedi. Tekrar deneyin."
- The count beside each Fail2ban tab is the number once the list is known, "…"
  while it is read and "–" when it could not be read.
- *Nginx* — checking (`nginx.global.checking`, `nginx.ssl.checking`,
  `nginx.rate.checking`): EN "Reading Nginx’s global settings…", "Reading Nginx’s
  TLS settings…", "Reading Nginx’s rate-limit zones…" · TR "Nginx’in genel
  ayarları okunuyor…", "Nginx’in TLS ayarları okunuyor…", "Nginx’in hız sınırı
  bölgeleri okunuyor…". Could not read (`nginx.global.unknown`,
  `nginx.ssl.unknown`, `nginx.rate.unknown`):
  - EN: "Nginx’s global settings could not be read from the server, so they are
    not shown. This does not mean they are not set. Nothing was changed. Try
    again." / "Nginx’s TLS settings could not be read from the server, so they
    are not shown. This does not mean they are not set. Nothing was changed. Try
    again." / "Nginx’s rate-limit zones could not be read from the server, so
    they are not listed. This does not mean none is defined. Nothing was
    changed. Try again."
  - TR: "Nginx’in genel ayarları sunucudan okunamadı; bu yüzden gösterilmiyor.
    Bu, ayarlanmadıkları anlamına gelmez. Hiçbir şey değiştirilmedi. Tekrar
    deneyin." / "Nginx’in TLS ayarları sunucudan okunamadı; bu yüzden
    gösterilmiyor. Bu, ayarlanmadıkları anlamına gelmez. Hiçbir şey
    değiştirilmedi. Tekrar deneyin." / "Nginx’in hız sınırı bölgeleri sunucudan
    okunamadı; bu yüzden listelenmiyor. Bu, tanımlı bölge olmadığı anlamına
    gelmez. Hiçbir şey değiştirilmedi. Tekrar deneyin."
  - "—" is drawn only for a value a known answer leaves empty. The first column
    of the rate-limit table had the untranslated heading "Name"; it is
    `nginx.rl.name` (EN "Name" · TR "Ad").
- *PHP, the extensions of one version* — checking (`php.extensions.checking`): EN
  "Reading the extensions of PHP {version}…" · TR "PHP {version} eklentileri
  okunuyor…". Could not read (`php.extensions.unknown`):
  - EN: "The extensions of PHP {version} could not be read from the server, so
    they are not listed and cannot be switched here yet. This does not mean there
    are none. Nothing was changed. Try again."
  - TR: "PHP {version} eklentileri sunucudan okunamadı; bu yüzden listelenmiyor
    ve şimdilik buradan açılıp kapatılamıyor. Bu, eklenti olmadığı anlamına
    gelmez. Hiçbir şey değiştirilmedi. Tekrar deneyin."
  - A switch exists only for an extension the server listed. Pressing one sends
    the change once; the list is then read again and the switch shows what the
    server says, accepted or refused. The switches are off while that happens
    and while the list is an earlier answer.
- *PHP, php.ini of one version* — checking (`php.ini.checking`): EN "Reading
  php.ini of PHP {version}…" · TR "PHP {version} için php.ini okunuyor…". Could
  not read (`php.ini.unknown`): EN "php.ini of PHP {version} could not be read
  from the server, so its settings are not shown and cannot be changed here yet.
  Nothing was changed. Try again." · TR "PHP {version} için php.ini sunucudan
  okunamadı; bu yüzden ayarları gösterilmiyor ve şimdilik buradan
  değiştirilemiyor. Hiçbir şey değiştirilmedi. Tekrar deneyin." The form is built
  only from an answer; nothing read for another version stays in it.
- *Dovecot, uptime and connections*: "…" while they are read, "–" when they
  could not be read, and under the cards (`dovecot.statsUnknown`):
  - EN: "Dovecot’s uptime and connection count could not be read from the server,
    so they are not shown. This does not mean Dovecot is stopped or has no
    connections. Nothing was changed. Try again."
  - TR: "Dovecot’un çalışma süresi ve bağlantı sayısı sunucudan okunamadı; bu
    yüzden gösterilmiyor. Bu, Dovecot’un durduğu ya da bağlantı olmadığı anlamına
    gelmez. Hiçbir şey değiştirilmedi. Tekrar deneyin."
- *PowerDNS, its configuration files*: the same shared read and the same two
  sentences as the PostgreSQL and MariaDB pages (`dbconf.files.checking`,
  `dbconf.files.unknown`, with "PowerDNS").
- *DNS settings (Settings → DNS)* — checking (`dnssrv.checking`): EN "Reading
  this server’s DNS settings…" · TR "Bu sunucunun DNS ayarları okunuyor…". Could
  not read (`dnssrv.unknown`), with Retry; a refusal the server explained is
  shown under it:
  - EN: "The DNS settings of this server could not be read, so they are not shown
    and cannot be changed here yet. This does not mean DNS is not set up. Nothing
    was changed. Try again."
  - TR: "Bu sunucunun DNS ayarları okunamadı; bu yüzden gösterilmiyor ve şimdilik
    buradan değiştirilemiyor. Bu, DNS’in kurulmadığı anlamına gelmez. Hiçbir şey
    değiştirilmedi. Tekrar deneyin."
- *Dashboard, "Needs attention"* (keys in `web/src/i18n/screens`). The section is
  on the page from the first paint. An item is listed only from an answer the
  server gave. The list is built from four reads (expiring certificates, the
  domain list, the firewall, the component records):
  - while one is on its way (`dashboard.attentionChecking`): EN "Checking what
    needs attention on this server…" · TR "Bu sunucuda ilgi isteyen bir şey olup
    olmadığı kontrol ediliyor…";
  - when one could not be read (`dashboard.attentionUnread`), with Retry, which
    reads only the ones that failed: EN "Part of this server’s state could not be
    read, so this list may be incomplete. This does not mean something is wrong.
    Nothing was changed. Try again." · TR "Bu sunucunun durumunun bir bölümü
    okunamadı; bu yüzden bu liste eksik olabilir. Bu, bir şeyin yanlış olduğu
    anlamına gelmez. Hiçbir şey değiştirilmedi. Tekrar deneyin.";
  - when all four answered and nothing is listed (`dashboard.attentionNone`): EN
    "Nothing CelikPanel read needs action: certificates, the firewall and the
    installed components." · TR "CelikPanel’in okuduklarında işlem gerektiren bir
    şey yok: sertifikalar, güvenlik duvarı ve kurulu bileşenler.";
  - the same, when the component records are not current
    (`dashboard.attentionNoneUnchecked`): EN "No certificate or firewall setting
    needs action. The installed components were not checked recently." · TR
    "İşlem gerektiren bir sertifika ya da güvenlik duvarı ayarı yok. Kurulu
    bileşenlere yakın zamanda bakılmadı." What to do about it is in the "System
    services" card above the list, which says in that case that the component
    status is outdated and points to the Components page.
  - This is not the "all good" line that was removed earlier: it names what was
    read and does not speak for components nobody has checked lately.
  - The checking line is drawn only while nothing is listed. When an item is
    already listed and another read is still on its way, that is said beside
    the count (a small spinner whose label is the checking sentence), so no row
    appears in the list and then leaves it.
  - "Firewall is off" and "Turn on" exist only for an answer with `enabled:
    false`. An answer without a boolean `enabled`, or one that carries the
    Agent's `error`, is "could not be read".

**The DNS engine card: polling only reads (decision).** While a DNS engine change
is tracked, the card reads `GET /api/v1/dns/engine` every 3 s (15 s once the
change has recorded nothing new for two minutes). Until this entry the same
timer also sent `POST /api/v1/dns/engine/reconcile` when the exact operation's
`updated_at` was two minutes old, at most three times and a minute apart. That
request is still needed — it is what closes the saved record of an accepted
change whose worker is gone — but it is not a read: the server takes its change
lock, may rewrite the saved record, and writes `reconciled_operation` to the
audit log under the signed-in administrator. A timer sent it in a tab nobody may
have been looking at, while the screen said "Read-only checks continue every 15
seconds".

Two ways were considered: keep one automatic attempt and record it here as an
exception to "Polling and page refresh are reads" (above), or give the request to
the person at the screen. The second was chosen, because the request is attributed
to a person in the audit log and so should be that person's act, because an
exception to the polling rule would have to be remembered by every later reader
of this document, and because nothing is lost: the lock already told the owner to
stay on the page, and the change itself is never started again either way.

- The timer sends the request zero times. It can come from a button only:
  `Refresh state` on the card (off while a change is tracked, as before) and
  "Check now", which is in the lock while the change is stalled and on the card
  once the polling has stopped at its safety limit.
- "Check now" is offered in the lock only when the exact operation (same request
  and target) has recorded nothing new for two minutes; one request at a time;
  its answer is applied only to the same request and target, through the same
  check for a finished change as the polling.
- *Past the safety limit.* The polling stops after 31 minutes or 180 reads
  without a final result, and the lock is released (both as before). Until this
  entry the timer had by then sent its own requests; with none sent, and
  `Refresh state` off while the change is unresolved, nothing in the interface
  could have closed the saved record any more. So for an exact operation the
  card keeps offering the same "Check now" in that state, in a notice under the
  operation's progress. It replaces the sentence "Automatic tracking continues
  every 15 seconds", which is not true there. Reloading the page reads the
  state once and returns to this notice.
- Texts (`web/src/i18n/dnsEngine.ts`). First sentence (`dnsEngine.guard.reconcileDue`):
  EN "CelikPanel has not confirmed this change for {minutes} minutes: the server
  has recorded no new step in that time." · TR "CelikPanel bu değişikliği
  {minutes} dakikadır doğrulayamadı: sunucu bu sürede yeni bir adım kaydetmedi."
  Then (`dnsEngine.guard.reconcileOffer`):
  - EN: "CelikPanel keeps reading the state every 15 seconds and changes nothing
    by itself. As this server’s administrator you can choose Check now:
    CelikPanel then compares its saved record of this change with what the DNS
    service did, and closes the record if the change has ended. That is logged
    under your account and does not start the change again."
  - TR: "CelikPanel durumu 15 saniyede bir okumayı sürdürüyor ve kendiliğinden
    hiçbir şeyi değiştirmiyor. Bu sunucunun yöneticisi olarak Şimdi kontrol et’i
    seçebilirsiniz: CelikPanel o zaman bu değişikliğin kayıtlı kaydını DNS
    hizmetinin gerçekten yaptığıyla karşılaştırır ve değişiklik bittiyse kaydı
    kapatır. Bu işlem hesabınız adına denetim günlüğüne yazılır ve değişikliği
    yeniden başlatmaz."
  - Button (`dnsEngine.guard.checkNow`): EN "Check now" · TR "Şimdi kontrol et".
  - After a check that did not finish the change, the first sentence is replaced
    by (`dnsEngine.guard.reconcileChecked`) EN "Checked at {time}: the change has
    not finished yet." · TR "Saat {time} itibarıyla kontrol edildi: değişiklik
    henüz bitmedi."; by the server's own refusal when it refused; or by
    (`dnsEngine.guard.reconcileUnread`) EN "Checked at {time}, but the DNS state
    could not be read afterwards." · TR "Saat {time} itibarıyla kontrol edildi,
    ancak ardından DNS durumu okunamadı."
  - Past the safety limit, on the card: first sentence
    (`dnsEngine.guard.deadlineDue`) EN "CelikPanel has stopped checking this
    change by itself: it reached its safety limit without a final result." · TR
    "CelikPanel bu değişikliği kendiliğinden kontrol etmeyi bıraktı: kesin bir
    sonuç olmadan güvenlik sınırına ulaştı." Then
    (`dnsEngine.guard.deadlineOffer`), with the same button:
    - EN: "Nothing is changed by itself. As this server’s administrator you can
      choose Check now: CelikPanel then compares its saved record of this change
      with what the DNS service did, and closes the record if the change has
      ended. That is logged under your account and does not start the change
      again."
    - TR: "Kendiliğinden hiçbir şey değiştirilmez. Bu sunucunun yöneticisi olarak
      Şimdi kontrol et’i seçebilirsiniz: CelikPanel o zaman bu değişikliğin
      kayıtlı kaydını DNS hizmetinin gerçekten yaptığıyla karşılaştırır ve
      değişiklik bittiyse kaydı kapatır. Bu işlem hesabınız adına denetim
      günlüğüne yazılır ve değişikliği yeniden başlatmaz."
    - After a check there, the first sentence is replaced as in the lock
      (`reconcileChecked`, the server's refusal, or `reconcileUnread`).
  - `dnsEngine.guard.stalled` ("No new durable server phase has been recorded for
    two minutes…") is removed; the state without an exact operation
    (`dnsEngine.guard.awaitingStalled`) is unchanged and offers nothing, in the
    lock and past the safety limit.

**Four corrections in shared parts.**

- *A component operation that ends refreshes what is shown.* Screens that show
  the stored component records through the shared read keep an answer for half a
  minute, so a PostgreSQL or MariaDB page opened right after its install could
  list the earlier scan for up to 30 s. The tracker now tells that read to read
  again once per operation, at the point where it has verified the end with a
  fresh scan (success or failure), never from a poll; with no such screen open
  nothing is requested (`refreshRemote` in `web/src/lib/remote.ts`).
- *The dashboard's attention list keeps its place* (above): with none or one
  item nothing under it moves; each further item adds its own row. The box
  reserves the height of the tallest thing one answer can put in it: one line
  on a wide screen, three lines below the `lg` width, where the calm line wraps
  to three lines and one item to two; what it holds is centred in it. The two
  calm lines are of one length for that reason.
- *A disabled button no longer looks like a call to action.* It had a recessed
  fill, which in the dark theme was a navy block with a light label beside a
  light enabled button. A control that cannot be used has no fill and a dashed
  outline in the colour of its label, in both themes; a button that is working
  keeps the recessed fill and its spinner.
- *The card of a configuration editor keeps its height.* It was one line while
  the file was read and then the whole editor, pushing the raw files, the
  overview and the log down. The card takes the rest of the window in every
  state, so what stands under it starts below the fold before and after; the
  raw file editor reserves the height of its text area; on the MariaDB page the
  file chooser's place is kept while the files are read.

Also: the lock of a tracked operation can be taller than a phone's window (three
details, a message and an action). It scrolled nowhere and was cut at the top
and the bottom; it scrolls inside the window now.

**How it is kept from coming back.** `web/tests/remote-state-mounted-batch3.test.mjs`
mounts each of these screens with each read withheld four ways and requires that
no negative text is drawn, no changing control is enabled, and Retry sends only
reads; it also holds the single refresh of the shared read. The same file mounts
the dashboard with each of the four reads of the attention list withheld the
same four ways, and with the firewall answering the Agent's error with a 200:
no "Firewall is off", no "Turn on", no calm line, no request other than a read,
and a Retry that reads only what could not be read; it holds that a listed item
with another read on its way draws no checking row, and that the firewall's
decoder accepts "off" only as a boolean the Agent sent. It also mounts the real
DNS engine card over a change that has recorded nothing for four minutes: the
poll sends no request other than reads (the card as it was before this entry
fails here with the reconcile request among them), "Check now" pressed twice
sends one, a refusal is said in the lock, and past the safety limit the lock is
released, the loop reads no more and the card's notice sends the one request.
`component-operation-setup-scan-runtime` holds "once at a verified end, never at
an unverified one". `external-operation-lock-contract` pinned the bounds of the
automatic reconcile request; it now pins that the polling loop contains no such
request and no `fetch`, that the request has exactly two call sites
(`Refresh state` and the owner's check), that the owner's check is reachable
from two buttons only (the lock, and the card past the safety limit), that it
stays offered at the safety limit for an exact operation, and that it is
single-flight, tied to the exact operation and unable to reach the switch
request. `dashboard-truth-contract` holds the calm line's conditions and that no
answer is stored as the firewall's state without being decoded.
`button-disabled-contrast-contract` measures the disabled label on every surface
a button stands on, in every palette (before: on one), and the enabled primary
fill against the same surfaces: at least 3:1 in the product's light and dark
themes (lowest measured 7.8:1) and no lower than today's 2.87:1 in the imitation
skins, where the dashed outline carries the difference. The ratchet: 20 / 36 /
10 / 71 / 23 in 47 files before this batch, 8 / 28 / 10 / 57 / 19 in 40 files
after it.

**Not done.**

- 40 files still read the old way. Not reached in this batch, and
  untouched: the components list and the operation tracker's own reads
  (`ServiceList`, `ComponentOperation`), `ServiceShell`, the rest of the
  dashboard (system figures, the audit trail, the component summary's own read,
  the readiness poll), every domain panel on the list (`HostingTypePanel`,
  `DomainDNSManager`, backups, apps, logs, PHP, general, certificate overview,
  mail authentication), the two database dialogs, the server setup wizard, the
  store and add-ons pages, VPN, the audit log, the team page, the security audit
  card and the panel database page.
- Left on purpose, with the contract that pins them: `Layout` (the one bounded
  `fetch('/api/v1/panel/version'` and its admin-only reset in
  `layout-server-identity-contract`; `api.getServices().then(publishComponentCensus)`
  in `component-inventory-contract`), `SystemUpdateOperation` (the literal exact
  status and recovery reads in `system-update-outcome` and
  `panel-update-ui-contract`; fail-closed on purpose), `PanelUpdateCard`
  (`panel-update-card-mounted`), `DNSEngineCard`'s own status read
  (`dns-engine-ui-contract`), the dashboard's readiness read
  (`dashboard-firewall-confirmation-contract`). The access gates
  (`usePanelSession`, `LicenseOnboarding`, `RecoveryAccess`, `App`) already keep
  unknown apart from negative; only their raw reads are counted, and they were
  not moved.
- The dashboard stays on the list (1 / 3 / 0 / 4): its audit trail, system
  figures, readiness poll and its own read of the component records are not on
  the shared layer. The firewall panel of the Components page (`ServiceList`)
  still reads `GET /api/v1/firewall` on its own.
- The DNS engine card's `dnsEngine.guard.deadline` sentence is set on the lock
  at the safety limit, where the lock is released, so nobody sees it; that was
  so before this entry and is unchanged. What the owner sees there now is the
  card's notice with "Check now" (above), only for an exact operation.
- The mounted test of the DNS engine card covers the card's first poll (half a
  second after the state is read, where the old timer sent its request) and the
  owner's check; the later, slower polls are held by the source contract and
  were counted in the browser run.
- The php.ini editor is still English only and still confirms and reports a save
  with browser dialogs; only its read was changed.
- The attention list still moves when a second item arrives (each further item
  adds its own row), when a read fails (the notice is taller than one line),
  and on a screen narrower than 390 px if a calm line needs a fourth line.
- A could-not-check notice still does not say why the read failed.
- Not verified on a real server; one Chrome against a mock.

**Browser inspection of this batch (2026-10-09).** In a real, installed Chrome
against the loopback mock (`web/tools/browser-inspect`, scenarios `servicepages`,
`attention`, `dnssettings`, `dnsreconcile`, `editorheight`; every scenario of the
earlier batches was run again on the same build): desktop 1440×900 and phone
390×844, Turkish and English, light and dark.

- *Measured in all eight configurations.* No negative sentence was on screen in
  any checking or could-not-check state of these screens. Under the dashboard's
  attention list nothing moved between the checking state and the settled page
  (0 px): with nothing to list while the components are current, with nothing
  to list while they are not, with one item, and with an item already listed
  while another read was on its way. With the DNS change stalled, no reconcile
  request arrived in 34 s with nobody touching the page (two slow polls); each
  "Check now" sent exactly one. Past the safety limit the lock was not drawn,
  no request of any kind arrived in 20 s, the card did not say that tracking
  continues, and each "Check now" on the card sent exactly one. The raw files
  under the configuration editor's card started below the fold while the file
  was read and after it. Under the Dovecot figures nothing moved when the
  answer arrived. On the Fail2ban, Nginx and PHP pages nothing stands under the
  tab content, so there was nothing whose place could be measured.
- *Found by looking, or by measuring, and corrected.*
  - On a phone the attention list did push the page down when it arrived: by
    24 px with nothing to list and by 12 px with one item, because one line was
    reserved and the calm line takes three lines there and an item two. The
    box now reserves three lines below the `lg` width, and the calm line for
    components that are not current, which was about twice as long, was
    shortened to the length of the other.
  - On the dashboard, in the DNS settings and in the php.ini tab the
    could-not-check notice stood inside the section's own box, a box in a box;
    it stands by itself in all three.
  - The lock of the DNS change drew the component tracker's "connection
    interrupted" icon and "Reload page". That was the mock: it answered the
    tracker's read of the active component operation with a bare `null`, where
    the Panel always answers `{"operation": null}`
    (`cmd/panel/service_operations.go`). The mock answers the envelope now, and
    the lock shows the attention mark and no reload button.
  - After a check the lock read "…the change has not finished yet. It keeps
    reading the state…"; the second sentence names CelikPanel now.
  - Past the safety limit the card showed "Updating automatically" beside the
    notice that says it has stopped; the badge is not drawn there.
  - The lock of the DNS change could be taller than the phone's window and was
    cut at the top and the bottom; it scrolls inside the window.
  - The new Turkish sentences said "hapis" where the page says "hapishane".
  - Two figures of the scenarios were not measurements: "moved 0" on the
    Fail2ban, Nginx and PHP pages was the place of the page itself, and the
    Dovecot measurement found no element in English. The scenarios record a
    figure only for an element that was found, and fail otherwise.
- *Seen and not changed.* On a phone the Fail2ban tables scroll sideways, so
  "Unban" is off screen until the table is scrolled, as on the Domains and
  Databases tables. The lock's message is long and is set whole in the
  attention colour, the overlay's existing style. "Recent activity" on the
  dashboard shows "–" for an empty trail (not migrated). After a ban is lifted
  and the list cannot be read again, the toast says "IP unbanned" while the
  shared notice over the earlier list says "Nothing was changed": that sentence
  speaks of the read, as it does on the Databases page after a delete.
- *Not covered.* Any real server; Safari, Firefox, a screen reader, a touch
  device; the imitation skins; roles other than the administrator. The PowerDNS
  page's file list while it is read or could not be read, and the php.ini
  editor's save, are covered by the mounted test only. The "before" figures of
  this entry (118 px, 158 px on a phone) were not measured again.

#### Fourth batch: the panels of one domain, a change whose answer did not arrive, row actions on a phone (2026-10-09)

Source state with component tests and a browser inspection against a loopback
mock; no native run and no installed server. The same rule, applied to the
panels of one domain's page. It changes how reads and lost answers are shown in
the interface; no API, stored record, access gate or lifecycle changes, and no
acceptance item is closed. What needs the server is listed under "Needs the
server" below.

**What these panels showed before.**

- *DNS records.* A zone whose state could not be read was an empty state titled
  "DNS zone status could not be checked". A failed read of the records raised a
  toast and a red line, and left "No records yet" and "0 items total" under it.
  The DNSSEC card was absent until its read answered and then pushed the records
  down; an answer without `secured` was read as "not signed", with "Sign the
  zone" offered.
- *Hosting type.* A failed read left a spinner without end. The Node.js
  versions were an empty list when their read failed. The live application
  panel was drawn for the type picked in the form, not the saved one, so a type
  that was only picked polled an application that does not exist (409 every
  five seconds). Its two reads were swallowed: "Stopped" and "No log lines yet"
  for no answer, with Start offered.
- *PHP.* "Could not load PHP settings" in red, with no way to read again. The
  pool form filled every missing value with a default (`dynamic`, 5, 2, 1, 3,
  `www-data`) and saved it.
- *General settings.* "Could not load settings" in red, with no Retry.
- *Applications.* "No applications available" for a failed read.
- *Certificate card of the overview.* "Status unavailable … Open SSL/TLS for
  details", with no Retry and no word that this is not "no certificate".
- *Mail authentication.* A spinner without end after a failed read. A record
  state the screen did not know was drawn as "Missing".
- *Logs.* With auto-refresh on, every refused poll raised an error toast, every
  five seconds, and every poll replaced the lines with a page-sized spinner.
  "No log lines" for a failed first read.
- *Backups.* "No backups yet" for a failed read, or for an answer with an empty
  body. "No linked databases" and "Website files + 0 databases" when the
  databases could not be read.
- *Scheduled tasks.* An answer that did not carry the list was "No scheduled
  tasks".
- *Any change on these panels.* When the connection dropped, a generic error
  toast, and the control was enabled again at once.

**What they do now, beyond the three states.**

- *A change whose answer did not arrive* (`web/src/lib/lostAnswer.ts`,
  `ResultUnknown` in `web/src/components/ui.tsx`). The panel's changes on these
  screens carry no identity the server keeps, so a second request is a second
  change. When no answer arrives (the connection ends, a gateway answers 408,
  502, 503 or 504 with a page that is not the Panel's JSON, or an accepted
  answer cannot be read), the screen:
  1. sends nothing a second time;
  2. reads again what the change acts on, and only reads;
  3. keeps every control that changes or removes **off until that read has
     answered** (`holding`);
  4. shows one notice where the change was asked for, scrolled into view, in the
     attention colour (nothing is known to have failed). While the read is on
     its way it says so; when the read has answered it says at what time the
     state was read again, and it **stays until the person closes it** or a
     later change is answered. "Check again" only reads. If the read fails too,
     the notice says so and the controls stay off.
  A refusal the Panel itself sent, with any status, is the server's reason and
  is shown as before. This is not idempotency: whether the change was made is
  decided by the person looking at the state that was read again. Where that
  state cannot show the result (installing an application), the notice says
  where to look.
- *What a form does once the state was read again* (2026-10-10; `Question` in
  `web/src/lib/lostAnswer.ts`). A form whose answer was lost asks the state
  that was read again one question, and only looks: does it show the change?
  - It does: the form that sent the change is closed or emptied, so the same
    record is not one press from being saved twice. The notice says the change
    was saved, on the plain surface with a check mark instead of the attention
    one, offers only "Close", and stays until the person closes it.
  - It does not: what was typed stays (where a newer answer builds the form
    again, the sent values are put back over it), the changing controls come
    back, and the notice says that the state does not show the change, that it
    is therefore not known to have been saved, and that a server still working
    when the connection dropped can finish later. "Check again" reads and asks
    the question again; a later read that shows the change closes the form.
  - It cannot tell (the list gained a row that is not clearly this record, or
    the settings are neither the sent ones nor the earlier ones): the notice of
    the four steps above, and the person looks.
  - The state could not be read again: the controls stay off, as above.
  The forms that ask: a DNS record being added (a row that is new in the list,
  of the sent type and owner name, whose value is the sent one apart from what
  the server rewrites: the full owner name, quotes, a trailing dot, case); an
  alias being added (the alias in a list that did not have it); the redirect
  switch of the general settings; Apply of the hosting type (the type and its
  own fields as sent: saved; the same settings as before: not shown); the PHP
  version; the PHP pool. The changes that do not ask, because they have no
  typed form or because the state cannot show their result: deleting a record,
  publishing a zone, signing, start, stop and restart, installing an
  application, publishing a mail record, the DKIM key, clearing a log, and
  creating, restoring or deleting a backup. For those the person looks at the
  state that was read again, as before.
- *The certificate line under a domain's name* (2026-10-10, `DomainDetail`). The
  strip under the title reads the certificate itself, at the address and with
  the decoder of the overview card and the SSL/TLS tab, so the three share one
  request. It is being checked, could not be checked (with "Retry" beside the
  words, which only reads), or what the server said. After a refresh that
  failed the earlier answer stays. Before this it waited for the card or the
  tab to report, and said "checking status" without end after a read that
  failed and on every tab that mounts neither.
  A consequence for the SSL/TLS tab, measured in the browser run of 2026-10-10:
  the strip is on screen on every tab, so the answer is never dropped while the
  domain's page is open, and the tab no longer starts from nothing. Opened
  while the page's first read is on its way, it shows its checking line and
  shares that read. Opened later, it shows the answer the page already has as
  the earlier answer, says it is reading again, keeps its controls off, and
  sends one more read; before this change it showed the checking line alone
  and sent the only read. Nothing negative is shown that the server did not
  say, and a certificate request still works after that read. Whether an
  answer a few seconds old should be read again when the tab opens is not
  decided here.
- *A read that repeats* (`useRefreshEvery` in `web/src/lib/remote.ts`; the logs
  keep their own timer). A tick only reads, and not while the last read is still
  on its way. A read that fails raises nothing: the earlier answer stays under
  one notice that says when it was read, the controls that change something are
  off, and the next tick asks again; a good answer removes the notice.
- *DNS.* The server's 404 for this domain's zone is the one answer that says
  "no zone"; every other refusal is "could not check". The records are read only
  for a zone the server said exists. The DNSSEC card is in its place while it
  checks, with the room its usual answer takes, so the records below do not
  move.
- *Hosting type.* The form shows what the server sent; what is typed is kept
  beside the answer it was typed over, and after Apply the form shows the saved
  settings again. The live application panel follows the saved type.
- *PHP.* The pool form holds the server's values and no defaults; a newer answer
  builds it again.
- *One decoder per address.* A domain's databases are decoded in
  `web/src/lib/domainDatabases.ts` for the Databases and the Backups tab; the
  certificate card uses the decoder of the SSL/TLS tab.
- *Row actions on a phone.* A data table may be wider than a phone and scroll
  sideways inside its frame; what a row can do must not be the part that is off
  screen. The cell that holds a row's actions, and the header cell above it,
  carry the class `row-actions` (`web/src/index.css`): below the `sm` width
  (640 px) it stays at the table's trailing edge, opaque, with a hairline on its
  leading side, while the other columns scroll under it. Wider screens are
  unchanged. Applied to the DNS records, the Domains list, the Databases page
  (both tables) and the banned addresses of Fail2ban. In the DNS records the
  value column also has a least width: without it a phone squeezed a long value
  to one character a line and one row was two screens tall. A named action in
  that cell keeps its words on one line (2026-10-10; "Yasağı kaldır" broke into
  two at 390 px).

**The texts.** Keys are in `web/src/i18n` (`common.*` in the shell catalogue,
the rest in `screens`).

- *A change whose answer did not arrive, after the state was read again*
  - `common.resultUnknownRead`
    - EN: "The connection dropped before the answer arrived, so it is not known
      whether the change was made. Nothing was sent a second time. What is shown
      here was read again at {time}: check it before repeating the action."
    - TR: "Yanıt gelmeden bağlantı koptu; bu yüzden değişikliğin yapılıp
      yapılmadığı bilinmiyor. Hiçbir şey ikinci kez gönderilmedi. Burada
      gösterilen, saat {time} itibarıyla yeniden okundu: işlemi yinelemeden
      önce ona bakın."
  - While that read is on its way: `common.resultUnknown` (second batch).
- *The same, when the form asked and the state that was read again shows the
  change* (2026-10-10)
  - `common.resultUnknownMade`
    - EN: "The connection dropped before the answer arrived, and nothing was
      sent a second time. What was read again at {time} shows the change, so it
      was saved. Nothing needs to be sent again."
    - TR: "Yanıt gelmeden bağlantı koptu ve hiçbir şey ikinci kez gönderilmedi.
      Saat {time} itibarıyla yeniden okunan durum değişikliği gösteriyor; yani
      kaydedildi. Hiçbir şeyin yeniden gönderilmesi gerekmiyor."
- *The same, when it does not show the change* (2026-10-10)
  - `common.resultUnknownNotMade`
    - EN: "The connection dropped before the answer arrived, and nothing was
      sent a second time. What was read again at {time} does not show the
      change, so it is not known to have been saved. What you entered is still
      here. If the server was still working when the connection dropped, the
      change can appear later: check again before sending it a second time."
    - TR: "Yanıt gelmeden bağlantı koptu ve hiçbir şey ikinci kez gönderilmedi.
      Saat {time} itibarıyla yeniden okunan durum değişikliği göstermiyor; bu
      yüzden kaydedildiği bilinmiyor. Girdikleriniz hâlâ burada. Bağlantı
      koptuğunda sunucu hâlâ çalışıyorduysa değişiklik sonradan görünebilir:
      ikinci kez göndermeden önce tekrar kontrol edin."
- *The same, when the state could not be read again either*
  - `common.resultUnknownUnread`
    - EN: "The connection dropped before the answer arrived, so it is not known
      whether the change was made. Nothing was sent a second time. The current
      state could not be read again either, so controls that change or remove
      something stay off. Check again."
    - TR: "Yanıt gelmeden bağlantı koptu; bu yüzden değişikliğin yapılıp
      yapılmadığı bilinmiyor. Hiçbir şey ikinci kez gönderilmedi. Güncel durum
      da yeniden okunamadı; bu yüzden bir şeyi değiştiren ya da kaldıran
      denetimler kapalı kalıyor. Tekrar kontrol edin."
  - `common.checkAgain`: EN "Check again" · TR "Tekrar kontrol et". Closing the
    notice: `common.close`, EN "Close" · TR "Kapat".
- *DNS: the zone could not be read*
  - `dns.zoneUnknown`
    - EN: "The DNS zone of {name} could not be read from the server, so its
      records are not shown as current. This does not mean the zone is missing.
      Nothing was changed. Try again."
    - TR: "{name} alan adının DNS bölgesi sunucudan okunamadı; bu yüzden
      kayıtları güncel diye gösterilmiyor. Bu, bölgenin olmadığı anlamına
      gelmez. Hiçbir şey değiştirilmedi. Tekrar deneyin."
- *DNS: the records*
  - `dns.records.checking`: EN "Reading this domain’s DNS records…" · TR "Bu alan
    adının DNS kayıtları okunuyor…"
  - `dns.records.unknown`
    - EN: "The DNS records of this domain could not be read from the server, so
      the list is not shown. This does not mean there are none. Nothing was
      changed. Try again."
    - TR: "Bu alan adının DNS kayıtları sunucudan okunamadı; bu yüzden liste
      gösterilmiyor. Bu, kayıt olmadığı anlamına gelmez. Hiçbir şey
      değiştirilmedi. Tekrar deneyin."
- *DNS: whether the zone is signed*
  - `dnssec.checking`: EN "Checking whether this zone is signed…" · TR "Bu
    bölgenin imzalı olup olmadığı kontrol ediliyor…"
  - `dnssec.unknown`
    - EN: "CelikPanel could not check whether this zone is signed, so signing is
      not offered. This does not mean it is unsigned. Nothing was changed. Try
      again."
    - TR: "CelikPanel bu bölgenin imzalı olup olmadığını kontrol edemedi; bu
      yüzden imzalama sunulmuyor. Bu, imzasız olduğu anlamına gelmez. Hiçbir şey
      değiştirilmedi. Tekrar deneyin."
- *Hosting type*
  - `hosting.checking`: EN "Reading this domain’s hosting settings…" · TR "Bu
    alan adının barındırma ayarları okunuyor…"
  - `hosting.unknown`
    - EN: "The hosting settings of this domain could not be read from the
      server, so they are not shown and cannot be changed here yet. Nothing was
      changed. Try again."
    - TR: "Bu alan adının barındırma ayarları sunucudan okunamadı; bu yüzden
      gösterilmiyor ve şimdilik buradan değiştirilemiyor. Hiçbir şey
      değiştirilmedi. Tekrar deneyin."
  - `hosting.nodeChecking`: EN "Checking which Node.js versions are installed…"
    · TR "Kurulu Node.js sürümleri kontrol ediliyor…"
  - `hosting.nodeUnknown`
    - EN: "The installed Node.js versions could not be checked, so only the
      saved version is listed. Nothing was changed. Try again."
    - TR: "Kurulu Node.js sürümleri kontrol edilemedi; bu yüzden yalnız kayıtlı
      sürüm listeleniyor. Hiçbir şey değiştirilmedi. Tekrar deneyin."
- *Hosting type: the live application*
  - `hosting.app.checking`: EN "Reading the application’s state…" · TR
    "Uygulamanın durumu okunuyor…"
  - `hosting.app.logsChecking`: EN "Reading the application’s logs…" · TR
    "Uygulamanın günlükleri okunuyor…"
  - `hosting.app.unknown`
    - EN: "The state and the logs of this application could not be read from
      the server. This does not mean it has stopped. Nothing was changed; start,
      stop and restart are off until the state can be read. CelikPanel keeps
      trying."
    - TR: "Bu uygulamanın durumu ve günlükleri sunucudan okunamadı. Bu,
      uygulamanın durduğu anlamına gelmez. Hiçbir şey değiştirilmedi; başlat,
      durdur ve yeniden başlat, durum okunana dek kapalıdır. CelikPanel denemeyi
      sürdürüyor."
  - `hosting.app.stale` (an earlier answer is still shown)
    - EN: "The application could not be read again just now, so what is shown is
      as it was at {time}. This does not mean it has stopped. Nothing was
      changed; start, stop and restart are off until the state can be read.
      CelikPanel keeps trying."
    - TR: "Uygulama az önce yeniden okunamadı; gösterilen, saat {time}
      itibarıyla olan hâlidir. Bu, uygulamanın durduğu anlamına gelmez. Hiçbir
      şey değiştirilmedi; başlat, durdur ve yeniden başlat, durum okunana dek
      kapalıdır. CelikPanel denemeyi sürdürüyor."
- *PHP*
  - `php.checking`: EN "Reading this domain’s PHP settings…" · TR "Bu alan
    adının PHP ayarları okunuyor…"
  - `php.unknown`
    - EN: "The PHP settings of this domain could not be read from the server, so
      they are not shown and cannot be changed here yet. Nothing was changed.
      Try again."
    - TR: "Bu alan adının PHP ayarları sunucudan okunamadı; bu yüzden
      gösterilmiyor ve şimdilik buradan değiştirilemiyor. Hiçbir şey
      değiştirilmedi. Tekrar deneyin."
- *General settings*
  - `general.checking`: EN "Reading this domain’s settings…" · TR "Bu alan
    adının ayarları okunuyor…"
  - `general.unknown`
    - EN: "The settings of this domain could not be read from the server, so
      they are not shown and cannot be changed here yet. This does not mean it
      has no aliases. Nothing was changed. Try again."
    - TR: "Bu alan adının ayarları sunucudan okunamadı; bu yüzden gösterilmiyor
      ve şimdilik buradan değiştirilemiyor. Bu, takma adı olmadığı anlamına
      gelmez. Hiçbir şey değiştirilmedi. Tekrar deneyin."
- *Applications*
  - `apps.checking`: EN "Reading the applications that can be installed…" · TR
    "Kurulabilecek uygulamalar okunuyor…"
  - `apps.unknown`
    - EN: "The list of applications could not be read from the server, so
      nothing is offered. This does not mean no application is available.
      Nothing was changed. Try again."
    - TR: "Uygulama listesi sunucudan okunamadı; bu yüzden hiçbir şey
      sunulmuyor. Bu, kullanılabilir uygulama olmadığı anlamına gelmez. Hiçbir
      şey değiştirilmedi. Tekrar deneyin."
  - `apps.resultUnknownWhere` (under the result-unknown notice)
    - EN: "This page cannot show whether the application was installed. Look at
      this domain’s Files and Databases before installing again."
    - TR: "Bu sayfa uygulamanın kurulup kurulmadığını gösteremez. Yeniden
      kurmadan önce bu alan adının Dosyalar ve Veritabanları bölümlerine bakın."
- *Certificate card of the overview*
  - `domain.overview.ssl.unavailableHint` (reworded; the card also has Retry now)
    - EN: "The certificate state could not be read from the server. This does
      not mean there is no certificate. Nothing was changed. Try again."
    - TR: "Sertifika durumu sunucudan okunamadı. Bu, sertifika olmadığı anlamına
      gelmez. Hiçbir şey değiştirilmedi. Tekrar deneyin."
  - `domain.overview.ssl.stale`: EN "This could not be read again just now; it
    is shown as it was at {time}." · TR "Bu, az önce yeniden okunamadı; saat
    {time} itibarıyla olan hâliyle gösteriliyor."
- *The certificate line under a domain's name* (2026-10-10)
  - `domain.info.sslUnknown`: EN "Could not be checked" · TR "Kontrol edilemedi",
    with `common.retry` beside it. While it is read:
    `domain.overview.ssl.checking`, EN "Checking status" · TR "Durum kontrol
    ediliyor".
- *Mail authentication*
  - `mailauth.checking`: EN "Checking this domain’s SPF, DKIM and DMARC records…"
    · TR "Bu alan adının SPF, DKIM ve DMARC kayıtları kontrol ediliyor…"
  - `mailauth.unknown`
    - EN: "The SPF, DKIM and DMARC records of this domain could not be checked,
      so their state is not shown and nothing can be published here yet. This
      does not mean they are missing. Nothing was changed. Try again."
    - TR: "Bu alan adının SPF, DKIM ve DMARC kayıtları kontrol edilemedi; bu
      yüzden durumları gösterilmiyor ve şimdilik buradan hiçbir şey
      yayımlanamıyor. Bu, kayıtların eksik olduğu anlamına gelmez. Hiçbir şey
      değiştirilmedi. Tekrar deneyin."
- *Logs*
  - `logs.checking`: EN "Reading the log…" · TR "Günlük okunuyor…"
  - `logs.unknown`
    - EN: "This log could not be read from the server, so no lines are shown.
      This does not mean the log is empty. Nothing was changed. Try again."
    - TR: "Bu günlük sunucudan okunamadı; bu yüzden satır gösterilmiyor. Bu,
      günlüğün boş olduğu anlamına gelmez. Hiçbir şey değiştirilmedi. Tekrar
      deneyin."
  - A poll that fails with lines on screen: `common.staleNotice` (first batch).
- *Backups*
  - `backup.checking`: EN "Reading this domain’s backups…" · TR "Bu alan adının
    yedekleri okunuyor…"
  - `backup.unknown`
    - EN: "The backups of this domain could not be read from the server, so the
      list is not shown. This does not mean there are none. Nothing was changed.
      Try again."
    - TR: "Bu alan adının yedekleri sunucudan okunamadı; bu yüzden liste
      gösterilmiyor. Bu, yedek olmadığı anlamına gelmez. Hiçbir şey
      değiştirilmedi. Tekrar deneyin."
  - `backup.databasesUnknown`
    - EN: "The databases linked to this domain could not be read, so a database
      or full backup cannot be made here yet. This does not mean there are none.
      Nothing was changed; a files backup is still available. Try again."
    - TR: "Bu alan adına bağlı veritabanları okunamadı; bu yüzden şimdilik
      buradan veritabanı yedeği ya da tam yedek alınamıyor. Bu, veritabanı
      olmadığı anlamına gelmez. Hiçbir şey değiştirilmedi; dosya yedeği yine
      alınabilir. Tekrar deneyin."
  - `backup.databasesNotRead` (in the picker): EN "Databases not read" · TR
    "Veritabanları okunamadı"
- Removed, because nothing shows them any more: `dns.zoneStatusUnavailable`,
  `dns.recordsLoadFailed`, `php.loadFailed`, `general.loadFailed`,
  `backup.databaseLoadError`, `backup.retry`.

**How it is kept from coming back.**

- *The ratchet.* Before this batch 8 / 28 / 10 / 57 / 19 in 40 files; after it
  8 / 25 / 6 / 42 / 12 in 31 files, pinned as the new ceilings (regenerated on
  2026-10-10 on the tree that also holds the settings-writes corrections: the
  same files and totals). Off the list:
  `DomainDNSManager`, `HostingTypePanel`, `DomainPHPSettings`,
  `DomainGeneralSettings`, `DomainAppsPanel`, `DomainSSLOverviewCard`,
  `MailAuthPanel`, `DomainBackupManager`, `DomainCronManager`.
  `DomainLogsViewer` stays with one raw read and nothing else:
  `TestDomainLogsViewerExposesHonestTimeFilterControlsAndMetadata`
  (`cmd/panel/domain_logs_frontend_test.go`) pins
  `parseDomainLogsResponse(await res.json())` in that file, so its read builds
  the same three states there.
- *The mounted test* (`web/tests/remote-state-mounted-batch4.test.mjs`, 113
  cases): fourteen reads, each withheld four ways; the known negatives; fifteen
  changes, each with its answer lost two ways (the connection ends; a gateway
  answers), requiring one request, a read-only re-read, the changing controls
  off until it answers, and a notice that stays; a refusal by the Panel that is
  not an unknown result; polls that fail (one notice, no toast, only reads); the
  poll that does not ask while a read is on its way; the forms that hold the
  server's values; the one place where something is kept in the page without
  being drawn; the `row-actions` rule and the tables that carry it. Since
  2026-10-10 the file has 129 cases: what the notice says after the re-read for
  each of the fifteen changes; the six forms that ask, each with a state that
  shows the change and one that does not, the later check that finds a record
  the server finished late, a new row that decides nothing, the server's
  rewriting of a record, and a list that could not be read again; six ways a
  crontab can fail to be read (entry of 2026-10-10 below); and one line for a
  named row action. The strip under a domain's name has its case in
  `web/tests/remote-state-mounted.test.mjs`: checking, could not be checked on
  the overview and on the DNS tab for each way a read fails, one request for
  the certificate, a Retry that only reads, and the server's "no certificate".
- *Pins moved with the code, not loosened*
  (`web/tests/additional-user-domain-ui-contract.test.mjs`): a team member's PHP
  versions are still the tenant-safe `available_versions` of this domain's own
  answer and exist only while that answer is known (was: cleared state before
  each load); the PHP panel sends and reads only through the shared layer; a
  read-only or externally managed zone is offered the read of its records and
  nothing that changes them, and each of the three DNS changes starts with that
  check; the decoder of a domain's databases is pinned in
  `lib/domainDatabases.ts`, and a second one in the component is refused. The
  fixture of the first mounted test answered the DNSSEC read with
  `{ enabled: false }`, which is not what the handler writes; it answers
  `{ secured, ds }` now.

**Needs the server (not done here; no Go was changed).**

- None of these changes had a request identity on 2026-10-09. Since 2026-10-10
  the manual backup and the restore carry one (D-029; the entry of that date
  below). For the others, until the server keeps one, a lost answer leaves the
  result to the person, as above:
  `POST /api/v1/domains/{id}/dns/records`,
  `DELETE /api/v1/domains/{id}/dns/records?id=`,
  `POST /api/v1/domains/{id}/dns/zone`, `POST /api/v1/domains/{id}/dnssec` (DNS
  tab); `PUT /api/v1/domains/{id}/hosting`,
  `POST /api/v1/domains/{id}/app/{start|stop|restart}` (Hosting type);
  `POST /api/v1/domains/{id}/php`, `POST /api/v1/domains/{id}/php/pool` (PHP);
  `POST /api/v1/domains/{id}/general`, `POST /api/v1/domains/{id}/aliases`,
  `DELETE /api/v1/domains/{id}/aliases/{alias}` (General);
  `POST /api/v1/domains/{id}/apps/install` (Applications; it also has no read
  that shows whether an application is installed);
  `POST /api/v1/domains/{id}/mail/auth/apply`,
  `POST /api/v1/domains/{id}/mail/auth/dkim` (Mail authentication);
  `DELETE /api/v1/domains/{id}/logs/{type}` (Logs);
  `POST /api/v1/domains/{id}/backups`,
  `POST /api/v1/domains/{id}/backups/restore`,
  `DELETE /api/v1/domains/{id}/backups?name=` (Backups). From the second batch,
  still with a toast and a re-read only: `POST`/`PUT`/`DELETE /api/v1/users…`,
  `POST /api/v1/users/{id}/impersonate`, `/api/v1/plans…` (Accounts) and the
  changes of a domain's Files. Not migrated yet, and not looked at here: the
  add-ons, the VPN peers and the team members (adding a VPN device carries an
  identity since 2026-10-10).
- A browser can send a change again by itself. In the browser run, when the
  mock only reset a connection that had carried an earlier request, Chrome
  sent the `POST` again without the page asking: one click, three arrivals.
  Nothing in the page can prevent that; only a request identity on the server
  can make the second arrival harmless.
- A change that never answers and never fails (the connection stays open)
  leaves its control busy; the page has no time limit for it.

**Not done.**

- 31 files still read the old way. In scope of this batch and not migrated:
  `ServiceList` (1 / 1 / 0 / 6 / 1), `ServiceShell` (0 / 2 / 2 / 2 / 2),
  `Layout` (1 / 2 / 0 / 1 / 0), `Dashboard` (1 / 3 / 0 / 4 / 0), `AddonsPage`
  (0 / 0 / 0 / 2 / 3), `StoreCatalogAdmin` (0 / 0 / 0 / 1 / 2), `AuditLogPage`
  (0 / 1 / 0 / 1 / 1), `VPNPage` (0 / 0 / 0 / 0 / 1), `TeamMembersPage`
  (0 / 0 / 0 / 0 / 1), `SystemSQLiteManager` (0 / 2 / 0 / 1 / 1),
  `SecurityAuditCard` (0 / 0 / 0 / 1 / 0), `AddDatabaseModalV2`
  (0 / 0 / 0 / 1 / 0), `DatabaseAccountStrip` (0 / 1 / 0 / 1 / 0). None of them
  was opened in this batch. Two of them have their readers held as source text
  by existing contract tests, which a migration has to move with the code:
  `Layout` by `layout-server-identity-contract` (exactly one
  `fetch('/api/v1/panel/version'` in the file and none in the build stamp), and
  `ServiceShell` by `component-inventory-contract`,
  `service-unobserved-state-contract` and
  `service-shell-install-confirmation-contract`.
- The accounts, plans and files changes of the second batch still answer a lost
  connection with a toast that leaves by itself; they were not moved to the
  notice that stays.
- The scheduled tasks keep their own state for the list and the version; only
  the proof of an empty list was added, and since 2026-10-10 the reason a
  crontab could not be read (entry of that date below). Their writes were not
  touched.
- On a wide screen the DNS card with a signed zone is taller than the room kept
  for it while it checks (the room is the unsigned card's), so the records move
  once for a signed zone.
- The row's hover tint does not reach under the fixed action cell on a phone.
- A could-not-check notice still does not say why the read failed, except
  where the server verified a cause: the scheduled tasks and the mail queue
  (entry of 2026-10-10 below).
- The changes that ask the re-read state no question (listed above) still leave
  the result to the person. No change on these panels had a request identity on
  that date; the backup and the restore have one since 2026-10-10.
- Not verified on a real server; one Chrome against a mock.

**Browser inspection of this batch (2026-10-09).** In a real, installed Chrome
against the loopback mock (`web/tools/browser-inspect`, scenarios `domaindns`,
`domainhosting`, `domainphp`, `domaingeneral`, `domainapps`, `domainmailauth`,
`domainlogs`, `domainbackups`, `sslcard`, `rowactions`; every scenario of the
earlier batches was run again on the same build): desktop 1440×900 and phone
390×844, Turkish and English, light and dark. 357 states in each of the eight
configurations, 81 of them of this batch; no scenario reported an error. A
scenario of this batch fails when a state it should record shows no checking
line, notice or result-unknown notice, when a place it should measure is not
found, or when a poll it should count did not run.

- *Measured in all eight configurations.* No negative sentence was on screen in
  any checking or could-not-check state of these panels, and no failed read
  raised a toast. Each of the six changes whose answer was lost (a DNS record
  added, hosting applied with a gateway answering, an alias removed, an
  application installed, a mail record published, a backup created) was sent by
  the page once and arrived at the mock once; its notice was inside the window
  when it appeared, the changing controls were off until the state had been
  read again, "Check again" sent only reads, and the notice left only with
  "Close". After the lost answers the re-read state showed what the mock had
  done: the new record once, the alias gone, and, for the backup the mock did
  not make, the same two rows. With the application's polls failing for twelve
  seconds (four requests) and the log's auto-refresh refused (two), there was
  one notice, no toast, the earlier state and lines stayed, start, stop,
  restart and clear were off, and every request was a read. The records table
  did not move when the signing state arrived (0 px). The certificate card did
  not change height between checking and "no certificate" (0 px); with the
  could-not-check sentence and Retry it is the same height on a wide screen and
  taller by 38 px (English) or 80 px (Turkish) on a phone. Every row action was
  inside the width of the screen and on top with the table scrolled to its
  start: the six of the DNS records, the three of a Domains row, the two of the
  Databases page and the two "Unban" of Fail2ban, on tables that do scroll
  sideways at 390 px; and the actions of the alias and backup rows, which do
  not. No page scrolled sideways.
- *Found by looking, or by measuring, and corrected.*
  - On a phone one DNS row with a long value was 1,982 px tall: the value column
    had been squeezed to one character a line. It has a least width now.
  - On a phone the DNSSEC card grew by 86 px when its answer arrived, with a
    fixed height reserved; it keeps the room of its usual answer now (0 px).
  - On a phone the certificate card grew by 19 px between checking and "no
    certificate"; its second line keeps two lines of room there.
  - The live application panel was photographed below the fold, and so were
    most states on a phone, where the tabs of a domain fill the first screen;
    the scenarios bring what a state is about into the window first.
  - The scenarios called the Turkish stop button ("Durdur") the negative
    "Durdu"; negatives are matched as whole words.
  - With a connection that was only reset, the mock received one click three
    times (above); it ends the connection with bytes that are not an answer.
- *Seen on 2026-10-09 and corrected on 2026-10-10.* After a lost answer the
  form that sent the change stayed open with what was typed, so the same record
  could be saved again once the list had been read: the form now asks the state
  that was read again (above). On a phone "Yasağı kaldır" broke into two lines
  in its fixed cell: one line now, 107×34 px. This has a cost, seen by
  comparing the screenshots of the two dates and not caught by the scenario: in
  Turkish the fixed cell is about 41 px wider than it was, and at 390 px the
  end of a full-length IPv6 address (about its last five characters) is now
  under that cell, where the whole address fitted before; nothing marks it as
  cut, and it is reached by scrolling the table sideways, like the jail column
  beside it. English is unchanged ("Unban" never broke). Whether the address
  should break onto two lines, or the action be shorter on a phone, is not
  decided here. The strip under a domain's name
  said "SSL: checking status" for as long as the certificate read had not
  succeeded, also after it failed: three states now.
- *Seen and not changed.* While mail authentication is read again after a lost
  answer, the earlier "Missing" stays on screen under the notice. A disabled
  card is faint in the dark theme. Between the Node.js version and the port
  note there is one empty line, kept for the checking line. On a phone the
  strip under a domain's name breaks into three rows and leaves a divider at
  the end of a row. On a phone the mail queue's table breaks an address inside
  a word (second batch). Three notes (`DomainDNSManager` for a team member,
  `DomainDatabaseManager`, `DomainDetail`) use an `info` colour the theme does
  not define, so they are drawn without a surface.
- *Run again on 2026-10-10* on the tree that also holds the settings-writes
  corrections, with the scenarios `lostforms` and `sslfact` added and `cron`,
  `mailqueue`, `dbconfig`, `domaindns`, `domainhosting` and `rowactions`
  extended: 396 states in each of the eight configurations, 39 of them new
  (17 of `lostforms`, 8 of `sslfact`, 7 of `mailqueue`, 4 of `cron`, 2 of
  `dbconfig`, 1 of `domainssl`), none of the 357 earlier ones missing. The full
  run reported one error, the same in all eight: `domainssl` stopped waiting
  after the certificate request. The cause was this change, not the mock: with
  the strip reading the certificate, the SSL/TLS tab opens over an answer the
  page already has (above), and the scenario pressed "Get certificate" while
  the tab's controls were off, so nothing was sent and three of its states
  were recorded under names that were no longer true. The scenario was
  corrected (it now opens the tab in both ways, presses only an enabled
  button, and fails unless the request arrives exactly once) and run again in
  all eight: no error, and its six earlier states have the facts they had
  before. `mailqueue` was run again in all eight after the correction of the
  unknown reload outcome (entry of 2026-10-10 below): no error. A comparison of
  the two builds chunk by chunk, ignoring content hashes, found the Postfix
  page to be the only code that differs between the build of the full run and
  the final one. Of the 357 earlier states, seven have other facts than on
  2026-10-09: the loopback port printed in one address; the mail queue's
  sentence and the label over the reload line, both from the settings-writes
  corrections; and the four states changed on purpose here (the saved DNS
  record with its form closed, twice; Apply shown as saved; the strip's Retry
  beside the card's). Measured in all eight: after a lost answer the notice
  was in the state the re-read called for (`made` with the form closed and the
  record listed once, `not-made` with the typed value still in the form and the
  save control back, `read` for the changes that ask nothing); every lost
  change was sent by the page once and arrived once; "Check again" sent only
  reads and found a record the mock added afterwards; a change shown as saved
  offered only "Close" and was not on the attention surface. The strip said it
  was checking, then what the server said; after a failed read it said "could
  not be checked" with Retry inside the width of the screen, on the overview
  and on the DNS tab, and Retry sent only reads. No row action's label was on
  more than one line. A new scenario fails when the notice is in another state
  than the one named, when the field it should read is not found, or when
  nothing was measured.
- *Not covered.* Any real server; Safari, Firefox, a screen reader, a touch
  device; the imitation skins; roles other than the administrator (a team
  member's view of these panels is covered by the mounted and contract tests
  only). A signed zone, a zone managed elsewhere, the scheduled tasks' list
  without `jobs`, a restore and the DKIM key were not in the browser run; they
  are covered by the mounted test.

### Database and mail configuration screens: a file is read before it is an editor, and a save says what the service did with it (2026-10-09)

Source state with component tests, the two validating programs run for real on a
development guest, and a browser inspection against a loopback mock (at the end
of this entry); no installed server. See the resilience contract entry of the
same date. It applies the rule of the entry above ("no negative state unless it
is known") to the PostgreSQL and MariaDB pages, a domain's mail tabs and the
Postfix page, and adds what a configuration save must say: the result of every
save is one of saved (with what happened to the running service), refused before
any change, failed after a change with the previous file back, or unknown.

**Who acts, in every case below.** The person at the screen, unless a text says
"on the server": then the server owner, with the command in the text. Nothing
retries by itself. Retry, "Reload the file" and "Reload the current address"
only read.

**The texts.** Keys are in `web/src/i18n/screens/server` (database, queue) and
`web/src/i18n/screens` (mail); `{file}` is the file's own name
(`postgresql.conf`), `{service}` the service's (`PostgreSQL`, `MariaDB`).

- *A configuration file: being read, could not be read (unknown result; no editor, no Save).*
  - `dbconf.files.checking` (which files the component has):
    - EN: "Reading which configuration files {service} has on this server…"
    - TR: "{service} hizmetinin bu sunucudaki yapılandırma dosyaları okunuyor…"
  - `dbconf.files.unknown` (the same read failed):
    - EN: "The configuration files of {service} could not be read from the
      server, so none is shown. This does not mean a file is missing. Nothing
      was changed. Try again."
    - TR: "{service} hizmetinin yapılandırma dosyaları sunucudan okunamadı; bu
      yüzden hiçbiri gösterilmiyor. Bu, bir dosyanın eksik olduğu anlamına
      gelmez. Hiçbir şey değiştirilmedi. Tekrar deneyin."
  - `dbconf.checking` (the file itself):
    - EN: "Reading {file} from the server…"
    - TR: "{file} sunucudan okunuyor…"
  - `dbconf.unknown` (the file could not be read):
    - EN: "{file} could not be read from the server, so its settings are not
      shown and nothing can be saved here. This does not mean the file is empty
      or missing. Nothing was changed. Try again."
    - TR: "{file} sunucudan okunamadı; bu yüzden ayarları gösterilmiyor ve
      buradan kayıt yapılamıyor. Bu, dosyanın boş ya da eksik olduğu anlamına
      gelmez. Hiçbir şey değiştirilmedi. Tekrar deneyin."
- *A configuration file: known. What the editor says about itself.*
  - `dbconf.note`:
    - EN: "Only the lines you change are rewritten. Comments, includes and
      everything this screen does not show stay in the file exactly as they
      are."
    - TR: "Yalnız değiştirdiğiniz satırlar yeniden yazılır. Yorumlar, include
      satırları ve bu ekranın göstermediği her şey dosyada olduğu gibi kalır."
  - `dbconf.noSettings`:
    - EN: "CelikPanel found no setting it can show in {file}. The whole file can
      be read and edited under “Advanced: raw files”."
    - TR: "CelikPanel, {file} içinde gösterebileceği bir ayar bulamadı. Dosyanın
      tamamı “Gelişmiş: ham dosyalar” altında okunabilir ve düzenlenebilir."
  - `dbconf.hba.none`:
    - EN: "This file holds no access rule. PostgreSQL then refuses every
      connection."
    - TR: "Bu dosyada hiç erişim kuralı yok. PostgreSQL bu durumda her
      bağlantıyı reddeder."
  - `dbconf.hba.order`:
    - EN: "PostgreSQL uses the first rule that matches a connection, so the
      order matters. New rules are added at the end; to place a rule elsewhere,
      edit the file under “Advanced: raw files”."
    - TR: "PostgreSQL bir bağlantıyla eşleşen ilk kuralı kullanır; bu yüzden
      sıra önemlidir. Yeni kurallar sona eklenir; bir kuralı başka bir yere
      koymak için dosyayı “Gelişmiş: ham dosyalar” altında düzenleyin."
  - `dbconf.hba.asWritten`:
    - EN: "Shown as written in the file. This screen does not change or remove
      it; edit it under “Advanced: raw files”."
    - TR: "Dosyada yazıldığı gibi gösteriliyor. Bu ekran onu değiştirmez ya da
      kaldırmaz; “Gelişmiş: ham dosyalar” altında düzenleyin."
  - `dbconf.hba.incomplete`:
    - EN: "Fill in every field of the changed or new rule before saving."
    - TR: "Kaydetmeden önce değişen ya da yeni kuralın her alanını doldurun."
- *Save refused because the file changed after it was read (verified refusal, `409 SETTINGS_CHANGED` or `SETTINGS_VERSION_REQUIRED`; what was typed stays, Save is off, the one action reloads).*
  - `dbconf.stale`:
    - EN: "{file} changed on the server after this page read it, so nothing was
      saved. What you changed is still shown below. Reload the file, then make
      your change again."
    - TR: "{file}, bu sayfa onu okuduktan sonra sunucuda değişti; bu yüzden
      hiçbir şey kaydedilmedi. Değiştirdikleriniz aşağıda duruyor. Dosyayı
      yeniden yükleyin, sonra değişikliğinizi tekrar yapın."
  - `dbconf.reload` (the action):
    - EN: "Reload the file"
    - TR: "Dosyayı yeniden yükle"
- *Save refused before anything was written (`422 CONFIG_INVALID`; verified refusal, the person at the screen corrects and saves again). The line the service said is shown next to the field or rule it names, after "{service} says:" or "Not accepted:".*
  - `dbconf.refused.daemon` (reason `daemon`):
    - EN: "Nothing is changed: {service} read the new file and does not accept
      it. Correct what it names and save again."
    - TR: "Hiçbir şey değişmedi: {service} yeni dosyayı okudu ve kabul etmiyor.
      Adını verdiği yeri düzeltip yeniden kaydedin."
  - `dbconf.refused.syntax` (reason `syntax`):
    - EN: "Nothing was saved: a rule you changed or added is not one {service}
      accepts. Correct the rule marked below and save again."
    - TR: "Hiçbir şey kaydedilmedi: değiştirdiğiniz ya da eklediğiniz bir kural
      {service} tarafından kabul edilen bir kural değil. Aşağıda işaretlenen
      kuralı düzeltip yeniden kaydedin."
  - `dbconf.refused.lockout` (reason `lockout`):
    - EN: "Nothing was saved: this change would take away the local
      administrator access to PostgreSQL, the rule that lets the server’s own
      postgres account connect over the local socket. CelikPanel and your own
      console both use it. Keep a “local all postgres peer” rule above any rule
      that would refuse it, then save again."
    - TR: "Hiçbir şey kaydedilmedi: bu değişiklik PostgreSQL’e yerel yönetici
      erişimini, yani sunucunun kendi postgres hesabının yerel soket üzerinden
      bağlanmasını sağlayan kuralı kaldırırdı. Onu hem CelikPanel hem de sizin
      konsolunuz kullanır. Onu reddedecek her kuralın üstünde bir “local all
      postgres peer” kuralı bırakın, sonra yeniden kaydedin."
  - `dbconf.refused.empty` (reason `empty`):
    - EN: "Nothing was saved: the new content is empty, and CelikPanel does not
      replace a configuration file with nothing. Reload the file, then make the
      change again."
    - TR: "Hiçbir şey kaydedilmedi: yeni içerik boş ve CelikPanel bir
      yapılandırma dosyasını boş içerikle değiştirmez. Dosyayı yeniden yükleyin,
      sonra değişikliği tekrar yapın."
  - `dbconf.refused.shape` (reason `shape`):
    - EN: "Nothing was saved: the new content is not a configuration file
      CelikPanel writes (it is larger than 1 MB or holds a NUL byte)."
    - TR: "Hiçbir şey kaydedilmedi: yeni içerik CelikPanel’in yazdığı bir
      yapılandırma dosyası değil (1 MB’tan büyük ya da NUL baytı içeriyor)."
  - `dbconf.refused.no_validator` (reason `no_validator`; an unmet prerequisite on the server):
    - EN: "Nothing was saved: the program that checks this file before it
      replaces the current one ({name}) could not be run on this server, and
      CelikPanel does not install a database configuration it could not check.
      The file can still be edited on the server itself."
    - TR: "Hiçbir şey kaydedilmedi: bu dosyayı geçerli dosyanın yerine konmadan
      önce denetleyen program ({name}) bu sunucuda çalıştırılamadı ve CelikPanel
      denetleyemediği bir veritabanı yapılandırmasını kurmaz. Dosya sunucunun
      kendisinde yine düzenlenebilir."
  - `dbconf.refused.other` (a reason this screen has no words for):
    - EN: "Nothing is changed: the new file was refused. Correct it and save
      again."
    - TR: "Hiçbir şey değişmedi: yeni dosya reddedildi. Düzeltip yeniden
      kaydedin."
  - `dbconf.says`:
    - EN: "{service} says:"
    - TR: "{service} yanıtı:"
  - `dbconf.notAccepted`:
    - EN: "Not accepted:"
    - TR: "Kabul edilmedi:"
  - `dbconf.atLine`:
    - EN: "Line {line}:"
    - TR: "{line}. satır:"
- *The reload failed after the file was installed (`502 CONFIG_RELOAD_FAILED`; a verified failure, drawn on the failure surface with the service's line).*
  - `dbconf.reloadFailed.restored` (reason `restored`: nothing is changed now):
    - EN: "The change was not kept: {service} could not reload with the new
      file, so CelikPanel put the previous file back and {service} is running
      with it. Correct the setting and save again."
    - TR: "Değişiklik tutulmadı: {service} yeni dosyayla yeniden yüklenemedi; bu
      yüzden CelikPanel önceki dosyayı geri koydu ve {service} onunla çalışıyor.
      Ayarı düzeltip yeniden kaydedin."
  - `dbconf.reloadFailed.notRestored` (reason `not_restored`: the server owner acts, on the server):
    - EN: "{service} could not reload with the new file, and CelikPanel could
      not put the previous file back with certainty. What the server holds now
      is shown below. Check the file on the server, reload {service} there, then
      reload this page. The other version is kept on the server as:"
    - TR: "{service} yeni dosyayla yeniden yüklenemedi ve CelikPanel önceki
      dosyayı kesin olarak geri koyamadı. Sunucunun şu an tuttuğu dosya aşağıda
      gösteriliyor. Dosyayı sunucuda denetleyin, {service} hizmetini orada
      yeniden yükleyin, sonra bu sayfayı yenileyin. Diğer sürüm sunucuda şu adla
      duruyor:"
- *The answer to a save never arrived (unknown result; the file is read again before anything else).*
  - `dbconf.saveUnknown`:
    - EN: "The answer to this save did not arrive, so CelikPanel does not know
      whether the file was changed. Reload the file to see what the server holds
      before saving again."
    - TR: "Bu kaydın yanıtı gelmedi; bu yüzden CelikPanel dosyanın değişip
      değişmediğini bilmiyor. Yeniden kaydetmeden önce sunucunun ne tuttuğunu
      görmek için dosyayı yeniden yükleyin."
- *Saved. What happened to the running service is said, never assumed.*
  - `dbconf.saved.reloaded` (PostgreSQL):
    - EN: "Saved. {service} read the file again."
    - TR: "Kaydedildi. {service} dosyayı yeniden okudu."
  - `dbconf.saved.waitsForRestart` (PostgreSQL: settings that wait):
    - EN: "These settings take effect only after {service} restarts: {names}.
      Restart it from the top of this page when it suits you."
    - TR: "Şu ayarlar ancak {service} yeniden başlatıldıktan sonra geçerli olur:
      {names}. Size uygun olduğunda bu sayfanın üstünden yeniden başlatın."
  - `dbconf.saved.notChecked` (the server could not be asked):
    - EN: "CelikPanel could not ask {service} whether it accepts every line of
      the file. The reload itself reported no error."
    - TR: "CelikPanel, {service} hizmetine dosyanın her satırını kabul edip
      etmediğini soramadı. Yeniden yüklemenin kendisi hata bildirmedi."
  - `dbconf.saved.restartRequired` (MariaDB):
    - EN: "Saved. {service} checked the file and accepts it. {service} reads
      this file only when it starts, so the change takes effect after its next
      restart. Restart it from the top of this page when it suits you."
    - TR: "Kaydedildi. {service} dosyayı denetledi ve kabul ediyor. {service} bu
      dosyayı yalnız başlarken okur; bu yüzden değişiklik bir sonraki yeniden
      başlatmadan sonra geçerli olur. Size uygun olduğunda bu sayfanın üstünden
      yeniden başlatın."
  - `dbconf.saved.notRunning` (the service is stopped):
    - EN: "Saved. {service} is not running, so it will read the file when it
      starts."
    - TR: "Kaydedildi. {service} çalışmıyor; dosyayı başladığında okuyacak."
  - `dbconf.saved.unchanged`:
    - EN: "Nothing to save: the file on the server already holds exactly this."
    - TR: "Kaydedilecek bir şey yok: sunucudaki dosya zaten tam olarak bunu
      tutuyor."
  - `dbconf.saved.backup`:
    - EN: "The previous file is kept on the server as"
    - TR: "Önceki dosya sunucuda şu adla duruyor:"
- *A domain's mail: being read, could not be read.*
  - `mail.accounts.checking`:
    - EN: "Reading the email accounts of this domain…"
    - TR: "Bu alan adının e-posta hesapları okunuyor…"
  - `mail.accounts.unknown`:
    - EN: "The email accounts of this domain could not be read from the server,
      so the list is not shown. This does not mean there are none. Nothing was
      changed. Try again."
    - TR: "Bu alan adının e-posta hesapları sunucudan okunamadı; bu yüzden liste
      gösterilmiyor. Bu, e-posta hesabı olmadığı anlamına gelmez. Hiçbir şey
      değiştirilmedi. Tekrar deneyin."
  - `mail.forwarders.checking`:
    - EN: "Reading the forwarders of this domain…"
    - TR: "Bu alan adının yönlendiricileri okunuyor…"
  - `mail.forwarders.unknown`:
    - EN: "The forwarders of this domain could not be read from the server, so
      the list is not shown. This does not mean there are none. Nothing was
      changed. Try again."
    - TR: "Bu alan adının yönlendiricileri sunucudan okunamadı; bu yüzden liste
      gösterilmiyor. Bu, yönlendirici olmadığı anlamına gelmez. Hiçbir şey
      değiştirilmedi. Tekrar deneyin."
  - `mail.quota.unknown`:
    - EN: "How much each email account uses could not be read from the server,
      so the usage column says so. The accounts themselves are listed. Try
      again."
    - TR: "Her e-posta hesabının ne kadar yer kullandığı sunucudan okunamadı;
      kullanım sütunu bunu belirtiyor. E-posta hesaplarının kendisi
      listeleniyor. Tekrar deneyin."
  - `mail.setup.checking`:
    - EN: "Reading the connection settings…"
    - TR: "Bağlantı ayarları okunuyor…"
  - `mail.setup.unknown`:
    - EN: "The connection settings of this domain could not be read from the
      server, so they are not shown. Nothing was changed. Try again."
    - TR: "Bu alan adının bağlantı ayarları sunucudan okunamadı; bu yüzden
      gösterilmiyor. Hiçbir şey değiştirilmedi. Tekrar deneyin."
  - `mail.webmail.unknown`:
    - EN: "CelikPanel could not check whether webmail is available on this
      server. This does not mean it is not. Nothing was changed. Try again."
    - TR: "CelikPanel bu sunucuda web postanın kullanılabilir olup olmadığını
      kontrol edemedi. Bu, kullanılamadığı anlamına gelmez. Hiçbir şey
      değiştirilmedi. Tekrar deneyin."
  - `mail.healthChecking`:
    - EN: "Checking deliverability…"
    - TR: "Teslim edilebilirlik kontrol ediliyor…"
  - `mail.healthUnknown`:
    - EN: "The deliverability checks of this domain could not be read from the
      server, so no result is shown. This does not mean a check failed. Nothing
      was changed. Try again."
    - TR: "Bu alan adının teslim edilebilirlik denetimleri sunucudan okunamadı;
      bu yüzden sonuç gösterilmiyor. Bu, bir denetimin başarısız olduğu anlamına
      gelmez. Hiçbir şey değiştirilmedi. Tekrar deneyin."
  - `mail.rbl.unknown`:
    - EN: "The blocklist check did not complete, so no result is shown. This
      does not mean the address is listed, and it does not mean it is clean. Try
      again."
    - TR: "Kara liste kontrolü tamamlanmadı; bu yüzden sonuç gösterilmiyor. Bu,
      adresin listede olduğu anlamına da temiz olduğu anlamına da gelmez. Tekrar
      deneyin."
- *The catch-all address: shown before it can be changed.*
  - `mail.catchAll.checking`:
    - EN: "Reading the catch-all address of this domain…"
    - TR: "Bu alan adının catch-all adresi okunuyor…"
  - `mail.catchAll.unknown`:
    - EN: "The catch-all address of this domain could not be read from the
      server, so it is not shown and cannot be changed here. This does not mean
      none is set. Nothing was changed. Try again."
    - TR: "Bu alan adının catch-all adresi sunucudan okunamadı; bu yüzden
      gösterilmiyor ve buradan değiştirilemiyor. Bu, bir adres ayarlı olmadığı
      anlamına gelmez. Hiçbir şey değiştirilmedi. Tekrar deneyin."
  - `mail.catchAll.none` (known: none set):
    - EN: "No catch-all address is set for this domain."
    - TR: "Bu alan adı için catch-all adresi ayarlı değil."
  - `mail.catchAll.stale` (`409 SETTINGS_CHANGED`):
    - EN: "The catch-all address changed on the server after this page read it,
      so nothing was saved. What you typed is still in the field. Reload the
      current address, then make your change again."
    - TR: "Catch-all adresi, bu sayfa onu okuduktan sonra sunucuda değişti; bu
      yüzden hiçbir şey kaydedilmedi. Yazdığınız adres alanda duruyor. Geçerli
      adresi yeniden yükleyin, sonra değişikliğinizi tekrar yapın."
  - `mail.catchAll.reload` (the action):
    - EN: "Reload the current address"
    - TR: "Geçerli adresi yeniden yükle"
  - `mail.catchAll.notSaved`:
    - EN: "The catch-all address was not saved. Nothing was changed. Try again."
    - TR: "Catch-all adresi kaydedilmedi. Hiçbir şey değiştirilmedi. Tekrar
      deneyin."
- *The mail queue.*
  - `postfix.queue.checking`:
    - EN: "Reading the mail queue…"
    - TR: "Mail kuyruğu okunuyor…"
  - `postfix.queue.unknown`:
    - EN: "The mail queue could not be read from Postfix, so it is not shown.
      This does not mean the queue is empty. Nothing was changed. Try again; if
      it keeps failing, check on the server that Postfix is running (sudo
      systemctl status postfix)."
    - TR: "Mail kuyruğu Postfix’ten okunamadı; bu yüzden gösterilmiyor. Bu,
      kuyruğun boş olduğu anlamına gelmez. Hiçbir şey değiştirilmedi. Tekrar
      deneyin; sorun sürerse sunucuda Postfix’in çalıştığını denetleyin (sudo
      systemctl status postfix)."
  - `postfix.actionFailed`:
    - EN: "The queue action was not confirmed by the server. The queue is read
      again below."
    - TR: "Kuyruk işlemi sunucu tarafından doğrulanmadı. Kuyruk aşağıda yeniden
      okunuyor."
- *Two refusals that are read by code from any screen* (shell, `err.<CODE>`):
  - `err.MAIL_POLICY_NOT_RELOADED` (`502`, `mutation_applied: true`; drawn above the saved values, with "The reload said:" and its line):
    - EN: "The mail policy was saved to /etc/postfix/main.cf, but Postfix could
      not be reloaded, so Postfix is still running with the previous settings.
      Nothing was rolled back. On the server, run sudo postfix check to see what
      Postfix objects to, correct it, then run sudo systemctl reload postfix.
      The values shown below are the saved ones."
    - TR: "Posta politikası /etc/postfix/main.cf dosyasına kaydedildi ancak
      Postfix yeniden yüklenemedi; bu yüzden Postfix hâlâ önceki ayarlarla
      çalışıyor. Hiçbir şey geri alınmadı. Sunucuda sudo postfix check komutuyla
      Postfix’in neye itiraz ettiğini görün, düzeltin, sonra sudo systemctl
      reload postfix komutunu çalıştırın. Aşağıda gösterilen değerler kaydedilen
      değerlerdir."
  - `err.CRON_JOB_AMBIGUOUS` (`409`):
    - EN: "This task stands twice in the crontab, so CelikPanel cannot tell
      which line to change and changed nothing. Remove one of the two lines on
      the server (sudo crontab -u <site user> -e), then reload this list."
    - TR: "Bu görev crontab’da iki kez duruyor; bu yüzden CelikPanel hangi
      satırı değiştireceğini bilemedi ve hiçbir şeyi değiştirmedi. Sunucuda iki
      satırdan birini kaldırın (sudo crontab -u <site kullanıcısı> -e), sonra bu
      listeyi yeniden yükleyin."

The API answers carry an English sentence for the same states (Panel:
`config_rpc_error.go`, `mail_policy_handlers.go`, `email_handlers.go`,
`domain_cron_errors.go`); the line a service said travels beside it in
`vars.detail`, bounded, with the validation copy's name replaced by the file's
and anything that looks like a password assignment blanked.

**What changed for the person at the screen.**

- *PostgreSQL and MariaDB pages.* While the list of the component's files is
  read: one quiet line. When it could not be read: the notice and Retry; "…
  not found." only for a scan that was read and names no such file. The editor
  exists only for a file that was read; it shows each setting with whether it is
  set or commented out, marks what was changed, and Save is on only for a known,
  changed, not stale file. Rules of `pg_hba.conf` the grid cannot hold (options,
  quoted names, a netmask, includes) are shown as written.
- *A domain's mail.* The number beside "Accounts" and "Forwarding" is a count
  once the list is known, "…" while it is read and "–" when it could not be
  read. "Create address" needs the list. Usage that could not be read says so in
  its column, and the mailboxes stay listed. The webmail card says "not
  available on this server" only for an answer the server gave. Since
  alpha.135 that card appears only as the problem with its fix (not
  installed, no address, not answering); while webmail works each mailbox
  row has its own "Webmail" instead, and a list with the problem offers no
  row "Webmail". Sending limits are one line on each row only while they are
  applied on the server (docs/OUTGOING-MAIL-LIMITS.md, "On screen").
- *Catch-all.* The current address is read and shown first; the field and both
  buttons are off until then. "Disable" is offered whenever an address is set.
- *Mail queue.* The counts and "The mail queue is empty" exist only for a queue
  that was read. Flush and delete are off until then and their answer is read:
  an action the server did not confirm is not announced as done.
- *Scheduled tasks.* A disabled task can be enabled, changed and deleted (the
  server refused all three before). No text changed.

**Not done.** A could-not-read notice does not say why the read failed. The
tabs of the mail manager wrap on a phone instead of scrolling. On a phone the
mailbox and queue tables scroll sideways. A description the Panel wrote above a
scheduled task stays after the task is deleted. Not migrated: the other 47
files of the allow-list (56 before the two parts of this batch stood in one
tree), the mail authentication panel among them.

**In one tree with the first part of this batch (same date).** The two parts
were written side by side and each read the stored component records its own
way. Now there is one decoder and one request (see "One reader per address"
above), and that changes three things on the PostgreSQL and MariaDB pages.

1. *A scan the decoder refuses is "could not be read".* The looser reader of
   this entry took any answer with a list of services for a scan, so a server
   that was never scanned, or an answer without the catalogue fields, read as
   "postgresql.conf not found". Both are now `dbconf.files.unknown` with Retry;
   "not found" needs a whole scan that names no such file.
2. *One read is announced once.* The overview and the log under the editor are
   drawn from the same read as the file list. They come with its answer; while
   it is on its way or has failed, the file card says so, with the one Retry.
   Before this was corrected a failed read showed two notices and two Retry
   controls, and a second request made by the late section could fail and take
   away an editor the first answer had just shown.
3. *Opened by its address, the page starts with the records.* The lookup above
   a component's page (first part) reads them before the page is drawn, so a
   slow or failed read there is the lookup's "reading" or "could not be read";
   the file card's own two states are seen when the page is opened from the
   Components list. The browser scenario `dbconfig` reaches the page that way.

The header buttons of a component page no longer run past a 390 px screen in
Turkish: the shell of the first part wraps them onto a second row.

**Browser inspection (2026-10-09).** In a real, installed Chrome against the
loopback mock (`web/tools/browser-inspect`, scenarios `dbconfig`, `mailscreens`,
`mailqueue`, `cron`): desktop 1440×900 and phone 390×844, Turkish and English,
light and dark; 45 states in each of the eight configurations.

- *Measured in all eight.* In every state where a read was on its way or had
  failed, none of the negative sentences was on screen ("not found.", "holds no
  access rule", "No email accounts yet", "is not available on this server", "The
  mail queue is empty", "No catch-all address is set" and their Turkish forms),
  and no editor field and no Save existed for a configuration file that was not
  known. Every failed read showed exactly its own notice with Retry. No state
  had horizontal page overflow. After a refused save the typed value was still
  in its field and the service's line stood next to it (`aria-invalid` with
  `aria-describedby`). After a 409 the fields and Save were off and the reload
  was the one action. The disabled scheduled task became enabled with one PUT
  and one re-read.
- *Found by looking and corrected.* The four tabs of the mail manager ran off a
  phone screen, so "Settings" (where the catch-all is) could not be reached, and
  scrolling a field into view moved the whole page sideways: they wrap now. On a
  phone the remove control of an access rule stood on a line of its own under
  each rule and the save row took three lines: the rule's number and its remove
  control share a line, and the state line stands above two shorter actions. The
  per-row column names of the access rules repeated on a wide screen: the first
  row names the columns there. The service's line next to a field was a second
  alert for the same refusal: the notice above the form is the one announcement.
  Two icon controls (edit quota, copy) were 22 px: 26 px now.
- *Seen and not changed here.* The component page's back link (another screen's
  file; its header buttons wrap since the first part of this batch). A disabled
  primary button is close to an enabled
  one in the dark theme (shared button). The editor card grows from one line to
  the whole editor when the file arrives; what stands under it moves.
- *Not covered.* Any real server; Safari, Firefox, a screen reader, a touch
  device; the imitation skins; roles other than the administrator; the raw file
  editor's refusal states (mounted test only).

### Settings writes after the first native measurement: a reload is verified, no cause is named that was not verified, and a failed reload says what the server holds (2026-10-10)

Source state with component tests; the native re-run on real services is
pending, and nothing was observed on an installed server. See the resilience
contract entry of the same date for what was measured and what changed. This
entry holds the sentences.

**The rule the texts follow.** A sentence states a cause only when the server
verified it. A verified failure, an unmet prerequisite and an unknown outcome
are three different answers: "Postfix's own check refuses its configuration"
(verified), "this server's /etc/cron.allow does not list the user" (a
prerequisite only the owner can change), "CelikPanel could not establish
whether Postfix took the saved values" (unknown). Where the server's own
program printed a line, it is shown with the sentence, bounded and with
password assignments blanked; it is never a sentence itself.

**Who acts.** The person at the screen, unless a text says "on the server" or
"the server owner": then the server owner, with the command in the text.
Nothing retries by itself. No text asks for a command that reports success
whatever happened: the Postfix recovery command is `sudo postfix reload`, not
`sudo systemctl reload postfix`, which on Ubuntu reloads a wrapper unit.

**How work resumes.** After the owner's correction: reload the page (mail
policy, configuration file), or try again (mail queue, scheduled tasks). A
policy that was written stays written and is what the form shows; a
configuration change that was not kept is still in the form, and the file on
the server is the previous one. For the mail policy the owner may also press
Save without changing a value: every accepted save ends with the verified
reload, so that save makes Postfix take the file, or says again why it did not
(below).

**Platform limitation.** On a server whose `/etc/cron.allow` does not list a
site user, CelikPanel can neither read nor change that user's scheduled tasks
(Debian's and Ubuntu's `crontab -u <user>` refuses the user even for root).
CelikPanel says so, changes nothing and does not edit `cron.allow`: whether a
site user may use cron on a hardened server is the owner's decision.

**The texts.** API sentences are the `error` field, in English only. Screen
sentences are catalogue entries: `err.*` in `web/src/i18n`, `mailpolicy.*`,
`postfix.*` and `dbconf.*` in `web/src/i18n/screens/server`, `cron.*` in
`web/src/i18n/screens`. `{service}` is the service's name, `{unit}` and
`<unit>` the systemd unit the Agent names, `{detail}` the server's own line.

**Mail policy save (`PUT /api/v1/mail/policy`).**

- `502 MAIL_POLICY_NOT_RELOADED`, reason `check`
  API: "The mail policy was saved to /etc/postfix/main.cf, but Postfix was not
  reloaded: Postfix's own check refuses its configuration as it is now. A
  running Postfix keeps the settings it had before, so the saved values are not
  in effect. What Postfix said is shown with this message; it can be about a
  line this page did not write. Nothing was rolled back. The server owner
  corrects that line, runs sudo postfix check until it prints no error, then
  runs sudo postfix reload. Reload this page afterwards; the saved values are
  the ones shown."
- `err.MAIL_POLICY_NOT_RELOADED.check`
  EN: "Saved to /etc/postfix/main.cf, but Postfix was not reloaded: its own
  check refuses the configuration. A running Postfix keeps the settings it had
  before, so the saved values are not in effect. The line it names is below and
  may be one this page did not write. Nothing was rolled back. On the server,
  correct that line, run sudo postfix check until it prints no error, then run
  sudo postfix reload. The values shown below are the saved ones."
  TR: "/etc/postfix/main.cf dosyasına kaydedildi ancak Postfix yeniden
  yüklenmedi: Postfix’in kendi denetimi yapılandırmayı reddediyor. Çalışan bir
  Postfix önceki ayarlarını korur; bu yüzden kaydedilen değerler yürürlükte
  değil. Adını verdiği satır aşağıda; bu sayfanın yazmadığı bir satır olabilir.
  Hiçbir şey geri alınmadı. Sunucuda o satırı düzeltin, hata yazmayana kadar
  sudo postfix check komutunu çalıştırın, sonra sudo postfix reload komutunu
  çalıştırın. Aşağıda gösterilen değerler kaydedilen değerlerdir."
- `502 MAIL_POLICY_NOT_RELOADED`, reason `reload`
  API: "The mail policy was saved to /etc/postfix/main.cf and Postfix's own
  check accepts the file, but the reload failed, so Postfix has not taken the
  saved values. What the reload said is shown with this message. Nothing was
  rolled back. The server owner runs sudo postfix reload on the server and reads
  what it prints. Reload this page afterwards; the saved values are the ones
  shown."
- `err.MAIL_POLICY_NOT_RELOADED.reload`
  EN: "Saved to /etc/postfix/main.cf, and Postfix’s own check accepts the file,
  but the reload failed, so Postfix has not taken the saved values. Nothing was
  rolled back. On the server, run sudo postfix reload and read what it prints.
  The values shown below are the saved ones."
  TR: "/etc/postfix/main.cf dosyasına kaydedildi ve Postfix’in kendi denetimi
  dosyayı kabul ediyor, ancak yeniden yükleme başarısız oldu; bu yüzden Postfix
  kaydedilen değerleri almadı. Hiçbir şey geri alınmadı. Sunucuda sudo postfix
  reload komutunu çalıştırın ve yazdığını okuyun. Aşağıda gösterilen değerler
  kaydedilen değerlerdir."
- `502 MAIL_POLICY_NOT_RELOADED`, reason `verify`
  API: "The mail policy was saved to /etc/postfix/main.cf, but Postfix was no
  longer running after the reload, so it has not taken the saved values and is
  not handling mail. Nothing was rolled back. The server owner runs sudo postfix
  check, then starts Postfix (sudo systemctl start postfix) and confirms it with
  sudo postfix status. Reload this page afterwards; the saved values are the
  ones shown."
- `err.MAIL_POLICY_NOT_RELOADED.verify`
  EN: "Saved to /etc/postfix/main.cf, but Postfix was no longer running after
  the reload, so it is not handling mail. Nothing was rolled back. On the
  server, run sudo postfix check, start Postfix (sudo systemctl start postfix)
  and confirm with sudo postfix status. The values shown below are the saved
  ones."
  TR: "/etc/postfix/main.cf dosyasına kaydedildi ancak yeniden yüklemeden sonra
  Postfix artık çalışmıyordu; bu yüzden posta işlemiyor. Hiçbir şey geri
  alınmadı. Sunucuda sudo postfix check komutunu çalıştırın, Postfix’i başlatın
  (sudo systemctl start postfix) ve sudo postfix status ile doğrulayın. Aşağıda
  gösterilen değerler kaydedilen değerlerdir."
- `502 MAIL_POLICY_RELOAD_UNKNOWN`
  API: "The mail policy was saved to /etc/postfix/main.cf, but CelikPanel could
  not establish whether Postfix took the saved values: a command that checks or
  reloads Postfix could not be run, or did not answer in time. This is not a
  verified failure, and Postfix may already be running with them. Nothing was
  rolled back. The server owner runs sudo postfix status and then sudo postfix
  reload on the server. Reload this page afterwards; the saved values are the
  ones shown."
- `err.MAIL_POLICY_RELOAD_UNKNOWN`
  EN: "Saved to /etc/postfix/main.cf, but CelikPanel could not establish whether
  Postfix took the saved values: a command that checks or reloads Postfix could
  not be run or did not answer in time. This is not a verified failure; Postfix
  may already be running with them. Nothing was rolled back. On the server, run
  sudo postfix status, then sudo postfix reload. The values shown below are the
  saved ones."
  TR: "/etc/postfix/main.cf dosyasına kaydedildi ancak CelikPanel, Postfix’in
  kaydedilen değerleri alıp almadığını belirleyemedi: Postfix’i denetleyen ya da
  yeniden yükleyen bir komut çalıştırılamadı ya da zamanında yanıt vermedi. Bu
  doğrulanmış bir hata değildir; Postfix bu değerlerle çalışıyor olabilir.
  Hiçbir şey geri alınmadı. Sunucuda önce sudo postfix status, sonra sudo
  postfix reload komutunu çalıştırın. Aşağıda gösterilen değerler kaydedilen
  değerlerdir."
- On the screen, the two kinds of answer do not look alike (2026-10-10). A
  reload Postfix was verified not to have taken (`MAIL_POLICY_NOT_RELOADED`) is
  a failure after a change and stands on the failure surface. An outcome that
  could not be established (`MAIL_POLICY_RELOAD_UNKNOWN`) is not one, as its own
  sentence says, and stands on the attention surface with ink text. In the
  first form of this entry both were drawn through the same failure banner, so
  "this is not a verified failure" was written in red; that was found by
  looking at the browser record of 2026-10-10, not by a test, and the mounted
  test and the `mailqueue` scenario now check the surface of each.
- `mailpolicy.postfixSaid`
  EN: "Postfix said:"
  TR: "Postfix’in yanıtı:"
- `mailpolicy.observed`
  EN: "What CelikPanel observed:"
  TR: "CelikPanel’in gözlediği:"
- `mailpolicy.saved.notRunning`
  EN: "Saved to /etc/postfix/main.cf. Postfix is not running on this server, so
  there was nothing to reload; it reads these values when it starts."
  TR: "/etc/postfix/main.cf dosyasına kaydedildi. Postfix bu sunucuda
  çalışmıyor; bu yüzden yeniden yüklenecek bir şey yoktu. Bu değerleri
  başladığında okur."
- `mailpolicy.saved.unchanged`
  EN: "Nothing to save: the server already holds exactly these values."
  TR: "Kaydedilecek bir şey yok: sunucu zaten tam bu değerleri tutuyor."
- A save without a change (2026-10-10, after the first form of this entry).
  Until then such a save answered `200` / `unchanged` and asked Postfix
  nothing, so after "not reloaded" an owner who had corrected main.cf and
  pressed Save was told "nothing to save" while Postfix went on running the
  earlier values. Postfix cannot be asked which values a running master holds,
  and the Agent keeps no record of the earlier outcome, so every accepted save
  now ends with the same verified reload (Postfix's own check, `postfix
  status`, `postfix reload`, `postfix status`), also one that writes nothing.
  Nothing is written, no polling starts it, and a stopped Postfix is still left
  stopped. The answers:
  - `200`, `applied: unchanged_reloaded`: nothing was written; the running
    Postfix was reloaded and is still running.
  - `200`, `applied: unchanged`: nothing was written and Postfix is stopped, so
    there was nothing to reload.
  - `502 MAIL_POLICY_NOT_RELOADED` (reason `check`, `reload` or `verify`) or
    `502 MAIL_POLICY_RELOAD_UNKNOWN`, with the sentences above and the policy in
    the body: Postfix still did not take the file. This answer does not carry
    `mutation_applied` or `partial_success`, because this request changed
    nothing in main.cf, and no "written" line is added to the audit log.
- `mailpolicy.saved.unchangedReloaded`
  EN: "Nothing to save: the server already holds exactly these values. Postfix
  was reloaded with them and is running."
  TR: "Kaydedilecek bir şey yok: sunucu zaten tam bu değerleri tutuyor. Postfix
  bu değerlerle yeniden yüklendi ve çalışıyor."
- `mailpolicy.unreadable`
  EN: "The current mail policy could not be read from the server, so the
  settings are not shown and nothing can be saved here. Nothing was changed. Try
  again."
  TR: "Geçerli posta politikası sunucudan okunamadı; bu yüzden ayarlar
  gösterilmiyor ve buradan kayıt yapılamıyor. Hiçbir şey değiştirilmedi. Tekrar
  deneyin."
- A message size that stops mail delivery (19 Dec 2026; fix round 1 the same
  day). Postfix's virtual and local delivery agents refuse to start when a
  non-zero `virtual_mailbox_limit` or `mailbox_size_limit` is smaller than
  `message_size_limit` (or the message size is 0, no limit), and `postfix check`
  does not see it. Nothing in CelikPanel set those two, and Postfix's default is
  51200000 bytes, so a save of 49 MB or more answered "applied" while every
  message for a hosted mailbox waited in the queue (measured on Debian 13 and
  Ubuntu 26.04). The two are read as main.cf holds them (`postconf -h`) and as
  Postfix uses them (`postconf -xh`, expressions expanded). The save that writes
  a size raises each of the two that would stop delivery to that size, in the
  same `postconf -e`; a value of 0 or one already large enough is the owner's
  and stays, none is lowered, a value that is only `$message_size_limit`
  follows the size by itself, and one that is only the other limit's name
  follows that limit. Any other expression that expands too small is replaced
  by the number, and the answer names it. Every raise is said in the success
  line and the audit row. A value Postfix refuses as a number (a unit such as
  50M, a word, an expression that names nothing) is never written over and
  never refuses a save; the read reports it as `mailbox_file_limit_invalid` for
  the server owner. The read says `delivery_blocked: mailbox_file_limit` with
  `blocked_by` (the names) when the server is in that state; the Postfix page
  shows the notice below at its top, above the queue, with one button, and
  Problems now shows it as its own line that opens that page. The button sends
  a save of the values the server holds with `repair_delivery`, under its own
  request identity and its own step, in the progress window. The waiting mail
  stays in Postfix's active queue; master retries the stopped agent every 60 s,
  so after the repair Postfix delivers it by itself within about a minute (3 s
  to 55 s measured); no flush or restart is needed. A failed save leaves main.cf
  as it was (one `postconf -e`); a save whose reload fails is answered as
  above. Only main.cf is read: a master.cf `-o` override of either limit on the
  virtual or local service is not seen (measured: it decides for that agent).
- `postfix.blocked.title`
  EN: "Postfix cannot deliver mail to the mailboxes on this server with these
  settings: the largest message allowed is bigger than the largest mailbox file
  Postfix may write. Mail that arrives waits in the queue until this is fixed."
  TR: "Postfix bu ayarlarla bu sunucudaki posta kutularına posta teslim edemez:
  izin verilen en büyük mesaj, Postfix’in yazabileceği en büyük posta kutusu
  dosyasından büyük. Gelen posta, bu düzeltilene kadar kuyrukta bekler."
- `postfix.blocked.action`
  EN: "You, the server administrator, can fix it here: “Fix mail delivery”
  raises that file limit to the largest message size and changes nothing else.
  Postfix then delivers the waiting mail by itself within about a minute."
  TR: "Sunucu yöneticisi olarak bunu buradan düzeltebilirsiniz: “Posta teslimini
  düzelt” düğmesi bu dosya sınırını en büyük mesaj boyutuna yükseltir ve başka
  hiçbir şeyi değiştirmez. Postfix bekleyen postayı ardından yaklaşık bir dakika
  içinde kendisi teslim eder."
- `postfix.blocked.detail`
  EN: "In /etc/postfix/main.cf, message_size_limit is above: {names}."
  TR: "/etc/postfix/main.cf içinde message_size_limit şunlardan büyük: {names}."
- `postfix.blocked.fix`
  EN: "Fix mail delivery"
  TR: "Posta teslimini düzelt"
- `postfix.blocked.progress`
  EN: "Fixing mail delivery"
  TR: "Posta teslimi düzeltiliyor"
- `postfix.blocked.done`
  EN: "Mail delivery is fixed: Postfix’s limit on one mailbox file now matches
  the largest message, and Postfix was reloaded. It delivers the waiting mail by
  itself within about a minute; the queue below shows it leave."
  TR: "Posta teslimi düzeltildi: Postfix’in tek posta kutusu dosyası sınırı
  artık en büyük mesaja eşit ve Postfix yeniden yüklendi. Bekleyen postayı
  yaklaşık bir dakika içinde kendisi teslim eder; aşağıdaki kuyrukta çıktığını
  görürsünüz."
- `postfix.blocked.still`
  EN: "The limit was saved, but a mailbox file limit in Postfix is still below
  the largest message, so mail cannot be delivered; it may have been changed on
  the server meanwhile. On the server, check the value this notice names in
  /etc/postfix/main.cf."
  TR: "Sınır kaydedildi, ancak Postfix’teki bir posta kutusu dosyası sınırı hâlâ
  en büyük mesajdan küçük; bu yüzden posta teslim edilemiyor. Değer bu arada
  sunucuda değiştirilmiş olabilir. Sunucuda /etc/postfix/main.cf içinde bu
  uyarının adlandırdığı değere bakın."
- `postfix.blocked.invalidTitle`
  EN: "Postfix cannot deliver mail to the mailboxes on this server: a limit on
  one mailbox file in /etc/postfix/main.cf is not a whole number, so Postfix
  refuses it. Mail that arrives waits in the queue until it is corrected."
  TR: "Postfix bu sunucudaki posta kutularına posta teslim edemez:
  /etc/postfix/main.cf içindeki bir tek posta kutusu dosyası sınırı tam sayı
  değil, bu yüzden Postfix onu kabul etmiyor. Gelen posta, bu düzeltilene kadar
  kuyrukta bekler."
- `postfix.blocked.invalidAction`
  EN: "The server owner corrects {names} in /etc/postfix/main.cf on the server
  to a whole number of bytes (0 for no limit; units such as 50M are not
  accepted), then runs sudo postfix reload. Postfix then delivers the waiting
  mail by itself within about a minute; reload this page to check."
  TR: "Sunucu sahibi, sunucuda /etc/postfix/main.cf içindeki {names} değerini
  bayt cinsinden bir tam sayıya düzeltir (sınırsız için 0; 50M gibi birimler
  kabul edilmez), ardından sudo postfix reload komutunu çalıştırır. Postfix
  bekleyen postayı sonra yaklaşık bir dakika içinde kendisi teslim eder;
  denetlemek için bu sayfayı yeniden yükleyin."
- `postfix.raised.virtual_mailbox_limit`
  EN: "The largest mailbox file Postfix allows was raised with it, from {from}
  to {to}."
  TR: "Postfix’in izin verdiği en büyük posta kutusu dosyası da bununla birlikte
  {from} değerinden {to} değerine yükseltildi."
- `postfix.raised.mailbox_size_limit`
  EN: "The largest mailbox file Postfix allows for local accounts was raised
  with it, from {from} to {to}."
  TR: "Postfix’in yerel hesaplar için izin verdiği en büyük posta kutusu dosyası
  da bununla birlikte {from} değerinden {to} değerine yükseltildi."
- `pnow.mail_delivery_blocked.title`
  EN: "Postfix cannot deliver mail to the mailboxes on this server"
  TR: "Postfix bu sunucudaki posta kutularına posta teslim edemiyor"
- `pnow.mail_delivery_blocked.body`
  EN: "The largest message allowed is bigger than the largest mailbox file
  Postfix may write ({other}). Mail that arrives waits in the queue until this
  is fixed. The administrator fixes it on the Postfix page with Fix mail
  delivery; this line clears within five minutes of the fix."
  TR: "İzin verilen en büyük mesaj, Postfix’in yazabileceği en büyük posta
  kutusu dosyasından büyük ({other}). Gelen posta, bu düzeltilene kadar kuyrukta
  bekler. Yönetici bunu Postfix sayfasında “Posta teslimini düzelt” düğmesiyle
  düzeltir; bu satır düzeltmeden sonra beş dakika içinde kalkar."
- `pnow.mail_delivery_blocked.body_invalid`
  EN: "A limit on one mailbox file in /etc/postfix/main.cf is not a whole
  number, so Postfix refuses it ({other}). Mail that arrives waits in the queue
  until the server owner corrects it on the server; the Postfix page says how.
  This line clears within five minutes of the correction."
  TR: "/etc/postfix/main.cf içindeki bir tek posta kutusu dosyası sınırı tam
  sayı değil, bu yüzden Postfix onu kabul etmiyor ({other}). Gelen posta, sunucu
  sahibi bunu sunucuda düzeltene kadar kuyrukta bekler; nasıl yapılacağını
  Postfix sayfası söyler. Bu satır düzeltmeden sonra beş dakika içinde kalkar."
- `pnow.mail_delivery_blocked.action`
  EN: "Open the Postfix page"
  TR: "Postfix sayfasını aç"
- `pnow.source.mail_policy`
  EN: "mail delivery settings"
  TR: "posta teslim ayarları"
- `life.audit.key.mailbox_file_limit_raised`
  EN: "the largest mailbox file Postfix allows, raised with it (bytes)"
  TR: "Postfix’in izin verdiği en büyük posta kutusu dosyası, bununla
  yükseltildi (bayt)"
- `life.audit.key.local_mailbox_file_limit_raised`
  EN: "the largest mailbox file Postfix allows for local accounts, raised with
  it (bytes)"
  TR: "Postfix’in yerel hesaplar için izin verdiği en büyük posta kutusu
  dosyası, bununla yükseltildi (bayt)"
- `opstep.mailPolicy.repair`
  EN: "Raising Postfix’s mailbox file limit and reloading Postfix"
  TR: "Postfix’in posta kutusu dosyası sınırı yükseltiliyor ve Postfix yeniden
  yükleniyor"

**Configuration save (`POST /api/v1/config`), `502 CONFIG_RELOAD_FAILED`.**

- reason `restored` (sentence unchanged)
  API: "The change was not kept: the service could not reload with the new file,
  so CelikPanel put the previous file back and the service is running with it.
  What the service said is below. Correct the setting and save again."
- reason `restored_unit_reload_failed`
  API: "The change was not kept, and the previous file is back in place. The
  service's systemd unit could not reload, with the new file and again with the
  previous one, so CelikPanel asked the server directly: it read the previous
  file again and is running with the settings it had before your change. What
  the unit's reload said is below. It failed with the previous file too, so the
  cause is not only this change. The server owner runs sudo systemctl reload
  <unit> on the server, corrects what it reports, and then saves the change here
  again."
- `dbconf.reloadFailed.restored_unit_reload_failed`
  EN: "The change was not kept, and the previous file is back in place. The
  systemd unit of {service} could not reload, with the new file and again with
  the previous one, so CelikPanel asked {service} directly: it read the previous
  file again and is running with the settings it had before your change. The
  reload failed with the previous file too, so the cause is not only this
  change. On the server, run sudo systemctl reload {unit} to see why, correct
  it, then save the change here again."
  TR: "Değişiklik tutulmadı ve önceki dosya yerine kondu. {service} hizmetinin
  systemd birimi yeni dosyayla da önceki dosyayla da yeniden yüklenemedi; bu
  yüzden CelikPanel doğrudan {service} hizmetine sordu: önceki dosyayı yeniden
  okudu ve değişikliğinizden önceki ayarlarla çalışıyor. Yeniden yükleme önceki
  dosyayla da başarısız olduğu için neden yalnız bu değişiklik değildir.
  Nedenini görmek için sunucuda sudo systemctl reload {unit} komutunu
  çalıştırın, düzeltin, sonra değişikliği buradan yeniden kaydedin."
- reason `restored_running_unknown`
  API: "The change was not kept, and the previous file is back in place. The
  service's systemd unit could not reload, with the new file and again with the
  previous one, and CelikPanel could not establish which settings the service is
  running with now: a reload that fails part-way may already have made it read
  the new file. What the unit's reload said is below. The server owner runs sudo
  systemctl reload <unit> on the server, corrects what it reports, and reloads
  this page."
- `dbconf.reloadFailed.restored_running_unknown`
  EN: "The change was not kept, and the previous file is back in place. The
  systemd unit of {service} could not reload, with the new file and again with
  the previous one, and CelikPanel could not establish which settings {service}
  is running with now: a reload that fails part-way may already have made it
  read the new file. On the server, run sudo systemctl reload {unit}, correct
  what it reports, then reload this page."
  TR: "Değişiklik tutulmadı ve önceki dosya yerine kondu. {service} hizmetinin
  systemd birimi yeni dosyayla da önceki dosyayla da yeniden yüklenemedi ve
  CelikPanel, {service} hizmetinin şu an hangi ayarlarla çalıştığını
  belirleyemedi: yarıda başarısız olan bir yeniden yükleme ona yeni dosyayı
  okutmuş olabilir. Sunucuda sudo systemctl reload {unit} komutunu çalıştırın,
  bildirdiğini düzeltin, sonra bu sayfayı yenileyin."
- reason `not_restored`
  API: "The service could not reload with the new file, and CelikPanel could not
  put the previous file back with certainty. The server owner checks the file on
  the server; the copy named below holds the previous file. Then reload the
  service (sudo systemctl reload <unit>) and reload this page."

**Scheduled tasks, `502 CURRENT_SETTINGS_UNREADABLE` / `scheduled_tasks`.**

- no `detail` token (no verified cause)
  API: "CelikPanel could not read this site user's scheduled tasks from the
  server, so the list is not shown and nothing was changed. This does not mean
  the user has no tasks. CelikPanel has not established why; what the server's
  crontab program said is shown with this message when it said anything. Reload
  the page to read the tasks again. If it keeps failing, the server owner runs
  sudo crontab -u <site user> -l on the server, which prints the same reason."
- `detail: cron_allow`
  API: "CelikPanel cannot read or change this site user's scheduled tasks: this
  server restricts crontab with /etc/cron.allow, and the user is not listed in
  it. Nothing was changed, and the tasks already on the server are untouched.
  While the server restricts crontab this way, CelikPanel cannot manage this
  user's tasks. The server owner adds the site user's name on its own line in
  /etc/cron.allow, then reloads this page."
- `cron.unknown.cron_allow`
  EN: "CelikPanel cannot read or change this domain’s scheduled tasks: this
  server restricts crontab with /etc/cron.allow, and the site’s system user is
  not listed in it. Nothing was changed; the tasks already on the server are
  untouched. While the server restricts crontab this way, CelikPanel cannot
  manage this user’s tasks. The server owner adds the user’s name on its own
  line in /etc/cron.allow, then this list can be read again."
  TR: "CelikPanel bu domain’in zamanlanmış görevlerini okuyamıyor ve
  değiştiremiyor: bu sunucu crontab kullanımını /etc/cron.allow ile kısıtlıyor
  ve sitenin sistem kullanıcısı o dosyada yok. Hiçbir şey değiştirilmedi;
  sunucudaki görevlere dokunulmadı. Sunucu crontab’ı bu şekilde kısıtladığı
  sürece CelikPanel bu kullanıcının görevlerini yönetemez. Sunucu sahibi
  kullanıcının adını /etc/cron.allow dosyasına ayrı bir satır olarak ekler;
  sonra bu liste yeniden okunabilir."
- `detail: cron_deny`
  API: "CelikPanel cannot read or change this site user's scheduled tasks:
  /etc/cron.deny on this server lists the user, so crontab refuses it. Nothing
  was changed, and the tasks already on the server are untouched. While the user
  is listed there, CelikPanel cannot manage this user's tasks. The server owner
  removes the site user's line from /etc/cron.deny, then reloads this page."
- `cron.unknown.cron_deny`
  EN: "CelikPanel cannot read or change this domain’s scheduled tasks:
  /etc/cron.deny on this server lists the site’s system user, so crontab refuses
  it. Nothing was changed; the tasks already on the server are untouched. The
  server owner removes the user’s line from /etc/cron.deny, then this list can
  be read again."
  TR: "CelikPanel bu domain’in zamanlanmış görevlerini okuyamıyor ve
  değiştiremiyor: bu sunucudaki /etc/cron.deny dosyası sitenin sistem
  kullanıcısını içeriyor; bu yüzden crontab onu reddediyor. Hiçbir şey
  değiştirilmedi; sunucudaki görevlere dokunulmadı. Sunucu sahibi kullanıcının
  satırını /etc/cron.deny dosyasından çıkarır; sonra bu liste yeniden
  okunabilir."
- `cron.unknown.said`
  EN: "The server’s crontab program said: {detail}"
  TR: "Sunucunun crontab programının yanıtı: {detail}"
- On the screen (2026-10-10, `DomainCronManager`; the answer's `detail` token is
  read by `web/src/lib/apiError.ts`). A cause the server verified
  (`cron_allow`, `cron_deny`) is the server owner's rule, not a failure: its
  sentence stands alone on the neutral surface with the plain information mark,
  announced politely, without the attention colour, and the line crontab
  printed is not repeated under it. Every other answer is the could-not-check
  notice with the neutral sentence `cron.unknown`, followed by
  `cron.unknown.said` when crontab printed a line; the line itself is in the
  mono face. A token the screen has no words for, and a refusal that is not
  this answer, get the neutral sentence. In every case the list is not shown,
  no task can be added or changed, and "Retry" reads again and only reads: it
  is how the list comes back after the owner changed `cron.allow` or
  `cron.deny`.
- `502 CURRENT_SETTINGS_UNREADABLE` for the other resources
  API: "CelikPanel could not read what is currently set on this server, so
  nothing is shown as a setting and nothing was changed. CelikPanel has not
  established why the read failed; when the server's own program printed a
  reason, it is shown with this message. Reload the page to read it again."

**Mail queue, `502 MAIL_QUEUE_UNREADABLE`.**

- no `reason` (no verified cause)
  API: "The mail queue could not be read, so it is not shown. This does not mean
  the queue is empty. Nothing was changed. CelikPanel has not established why;
  what Postfix's queue program said is shown with this message when it said
  anything. Try again. If it keeps failing, the server owner runs sudo postqueue
  -j on the server, which prints the same reason."
- `postfix.queue.unreadable`
  EN: "The mail queue could not be read, so it is not shown. This does not mean
  the queue is empty. Nothing was changed. Try again; if it keeps failing, run
  sudo postqueue -j on the server to see the reason."
  TR: "Mail kuyruğu okunamadı; bu yüzden gösterilmiyor. Bu, kuyruğun boş olduğu
  anlamına gelmez. Hiçbir şey değiştirilmedi. Tekrar deneyin; sorun sürerse
  nedeni görmek için sunucuda sudo postqueue -j komutunu çalıştırın."
- reason `postfix_config`
  API: "The mail queue could not be read because Postfix refuses its own
  configuration: a setting in /etc/postfix/main.cf or master.cf has an error,
  and Postfix's programs stop on it. What Postfix said about it is shown with
  this message. Nothing was changed, and this does not mean the queue is empty.
  The server owner corrects that setting, runs sudo postfix check until it
  prints no error, then reloads this page."
- `postfix.queue.unreadable.postfix_config`
  EN: "The mail queue could not be read because Postfix refuses its own
  configuration: a setting in /etc/postfix/main.cf or master.cf has an error,
  and Postfix’s programs stop on it. This does not mean the queue is empty.
  Nothing was changed. On the server, correct the setting Postfix names, run
  sudo postfix check until it prints no error, then try again."
  TR: "Mail kuyruğu okunamadı, çünkü Postfix kendi yapılandırmasını reddediyor:
  /etc/postfix/main.cf ya da master.cf içindeki bir ayar hatalı ve Postfix’in
  programları onda duruyor. Bu, kuyruğun boş olduğu anlamına gelmez. Hiçbir şey
  değiştirilmedi. Sunucuda Postfix’in adını verdiği ayarı düzeltin, hata
  yazmayana kadar sudo postfix check komutunu çalıştırın, sonra tekrar deneyin."
- `postfix.queue.said`
  EN: "Postfix said: {detail}"
  TR: "Postfix’in yanıtı: {detail}"

**Shown since 2026-10-10, and what is not.** The scheduled tasks screen shows
the verified cause and crontab's line (above); in the first form of this entry
the answer and the catalogue entries existed and the screen still showed its
one neutral sentence. A successful mail policy save that wrote and reloaded
Postfix keeps `mailpolicy.saved`. The entries `postfix.queue.unknown` and
`mailpolicy.unknown`, which told the owner to check that Postfix is running,
are no longer used by any screen. Not shown: a write to the scheduled tasks
that is refused because the crontab could not be read still answers with the
general sentence of `CURRENT_SETTINGS_UNREADABLE` in a toast. Neither change of
2026-10-10 was measured on a real service; in the browser run of that date
(fourth batch, above) the mail policy answers, the two configuration reload
answers and the four crontab answers were photographed against the mock. Seen
there and changed with the merge of 2026-10-10: the configuration reload answer
whose running settings are unknown (`restored_running_unknown`) stood on the
failure surface; it is an unknown, not a verified failure, and stands on the
attention surface now (`restored_unit_reload_failed`, where the server verified
its previous settings, stays on the failure surface). The line under both
answers was introduced as what the service said ("PostgreSQL says:") although
the unit's journal or the reload command printed it; it is introduced by
`dbconf.reloadSaid` now (EN: "Reported when {unit} was reloaded:" TR:
"{unit} yeniden yüklenirken bildirilen:"). Seen there and not
changed: the sentence for a not-reloaded answer that names no stage (an older
Agent) still names `sudo systemctl reload postfix`, against the rule at the top
of this entry.

**Not shown yet.** The scheduled tasks screen still shows its one neutral
sentence (`cron.unknown`); the `cron.unknown.*` entries above are in the
catalogue and the answer carries the cause and the line, but the screen does
not use them yet. A successful mail policy save that reloaded Postfix keeps
`mailpolicy.saved`. The entries `postfix.queue.unknown` and `mailpolicy.unknown`,
which told the owner to check that Postfix is running, are no longer used by
any screen.

### Service actions and mail certificate renewal: the answer is what the service shows, and an unknown result is said as unknown (2026-10-10)

Source state with component tests; the native measurement on real services is
pending, and nothing was observed on an installed server. See the resilience
contract entry of the same date for the paths and for what changed. This entry
holds the sentences.

**The rule the texts follow.** Start, Stop, Restart and Reload on the Services
page are answered with what was observed, not with the service manager's exit
status: on Ubuntu `postfix`, and on Debian and Ubuntu `postgresql`, that status
belongs to a unit that only groups the unit that runs the service. Three
answers exist. Done: the service was seen in the state that was asked for.
Verified failure: it was seen not to be, and the stage says where
(`check`: its own check refuses its configuration and nothing was sent;
`reload`, `start`, `stop`; `verify`: sent, and afterwards not in that state;
`command`: the service manager refused). Unknown: the action was sent and what
came of it could not be established. Unknown is never shown as done and never
as a failure.

**Who acts.** The server owner, on the server, with the one command the answer
carries (`vars.command`). For Postfix that is always one of Postfix's own
(`sudo postfix check`, `sudo postfix reload`, `sudo postfix status`), which
answer for the daemon on every platform; for another service it is `sudo
systemctl status <unit>` of the unit that runs it.

**How work resumes.** Nothing repeats by itself. After a verified failure the
owner corrects what the service names and repeats the action on the page.
After an unknown result the owner looks at the service's state first and
repeats the action only if it is still needed. A refused configuration stops
Start, Restart and Reload before anything is sent; Stop is always sent.

**The texts, Services page (`POST /api/v1/service/action`).** API sentences are
the `error` field, English only. The catalogue entries below are in
`web/src/i18n` since the merge of 2026-10-10 (the `err.*` ones in the shell
catalogue, the two `services.action.*` ones in `screens/server`) and are what
the screens show; `web/tests/service-action-outcome.test.mjs` compares them
with this entry. `{unit}` is the unit that was acted on,
`{command}` the command, `{detail}` the service's own line, `{owner_unit}` the
unit that runs the service when it is another one. Every API sentence except
the unknown one ends with: "The server owner runs the command shown to read the
service's own answer, corrects what it names, and then repeats this action
here; nothing repeats it automatically."

- `502 SERVICE_ACTION_FAILED`, reason `check`
  API: "Nothing was changed: the service's own check refuses its configuration,
  so the action was not carried out."
- `err.SERVICE_ACTION_FAILED.check`
  EN: "Nothing was changed: {unit} refuses its own configuration, so the action
  was not carried out. On the server, run {command} to see what it objects to,
  correct it, then repeat the action here."
  TR: "Hiçbir şey değiştirilmedi: {unit} kendi yapılandırmasını reddediyor; bu
  yüzden işlem yapılmadı. Sunucuda {command} komutunu çalıştırıp neye itiraz
  ettiğini görün, düzeltin, sonra işlemi burada yineleyin."
- `502 SERVICE_ACTION_FAILED`, reason `reload`
  API: "The service was not reloaded and keeps running with the settings it
  had."
- `err.SERVICE_ACTION_FAILED.reload`
  EN: "{unit} was not reloaded and keeps running with the settings it had. On
  the server, run {command} to see why, correct it, then repeat the action
  here."
  TR: "{unit} yeniden yüklenmedi ve önceki ayarlarıyla çalışmayı sürdürüyor.
  Sunucuda {command} komutunu çalıştırıp nedenini görün, düzeltin, sonra işlemi
  burada yineleyin."
- `502 SERVICE_ACTION_FAILED`, reason `start`
  API: "The service did not start, or did not stay running."
- `err.SERVICE_ACTION_FAILED.start`
  EN: "{unit} did not start, or did not stay running. On the server, run
  {command} to see why, correct it, then repeat the action here."
  TR: "{unit} başlamadı ya da çalışır durumda kalmadı. Sunucuda {command}
  komutunu çalıştırıp nedenini görün, düzeltin, sonra işlemi burada yineleyin."
- `502 SERVICE_ACTION_FAILED`, reason `stop`
  API: "The service did not stop: its daemon is still running."
- `err.SERVICE_ACTION_FAILED.stop`
  EN: "{unit} did not stop: it is still running. On the server, run {command}
  to see its state, then repeat the action here."
  TR: "{unit} durmadı: hâlâ çalışıyor. Sunucuda {command} komutuyla durumunu
  görün, sonra işlemi burada yineleyin."
- `502 SERVICE_ACTION_FAILED`, reason `verify`
  API: "The action was sent, but afterwards the service's daemon is not in the
  state that was asked for."
- `err.SERVICE_ACTION_FAILED.verify`
  EN: "The action was sent, but {unit} is not in the state that was asked for.
  On the server, run {command} to see its state, correct the cause, then repeat
  the action here."
  TR: "İşlem gönderildi ancak {unit} istenen durumda değil. Sunucuda {command}
  komutuyla durumunu görün, nedeni düzeltin, sonra işlemi burada yineleyin."
- `502 SERVICE_ACTION_FAILED`, reason `command`
  API: "The server's service manager did not carry out the action."
- `err.SERVICE_ACTION_FAILED.command`
  EN: "The server's service manager did not carry out the action on {unit}. On
  the server, run {command} to see why, correct it, then repeat the action
  here."
  TR: "Sunucunun hizmet yöneticisi {unit} üzerindeki işlemi yapmadı. Sunucuda
  {command} komutunu çalıştırıp nedenini görün, düzeltin, sonra işlemi burada
  yineleyin."
- `502 SERVICE_ACTION_FAILED`, no reason (a stage this Panel does not know)
  API: "The action did not take effect."
- `err.SERVICE_ACTION_FAILED`
  EN: "The action on {unit} did not take effect. On the server, run {command}
  to see why, correct it, then repeat the action here."
  TR: "{unit} üzerindeki işlem etkili olmadı. Sunucuda {command} komutunu
  çalıştırıp nedenini görün, düzeltin, sonra işlemi burada yineleyin."
- `502 SERVICE_ACTION_UNKNOWN`
  API: "The action was sent, but what came of it could not be verified, so it
  is not reported as done. This is not a verified failure: the service may
  already be in the state that was asked for. The server owner runs the command
  shown to see the service's state, and repeats this action here only if it is
  still needed; nothing repeats it automatically."
- `err.SERVICE_ACTION_UNKNOWN`
  EN: "The action was sent, but what came of it could not be verified, so it is
  not shown as done. This is not a verified failure: {unit} may already be in
  the state you asked for. On the server, run {command} to see its state, and
  repeat the action here only if it is still needed."
  TR: "İşlem gönderildi ancak sonucu doğrulanamadı; bu yüzden yapıldı diye
  gösterilmiyor. Bu doğrulanmış bir hata değildir: {unit} istediğiniz duruma
  zaten gelmiş olabilir. Sunucuda {command} komutuyla durumunu görün; işlemi
  yalnız hâlâ gerekiyorsa burada yineleyin."
- `services.action.said` (shown under either answer when `vars.detail` is
  present)
  EN: "The service said: {detail}"
  TR: "Hizmetin yanıtı: {detail}"
- `services.action.ownerUnit` (when `vars.owner_unit` is present)
  EN: "The service itself runs as {owner_unit}; {unit} only groups it."
  TR: "Hizmetin kendisi {owner_unit} olarak çalışır; {unit} yalnız onu
  gruplar."

**The texts, mail certificate renewal.** No screen: the independent renewal
helper prints the sentence to its journal (`journalctl -u
celikpanel-mail-renewal.service`), the Agent writes it to its log. English
only. `<service>` is Postfix or Dovecot. They replace, for these two causes
only, the general "mail certificate activation paused" sentence.

- The service's listeners still present another certificate after its reload
  (verified):
  "mail certificate activation is not complete: <service> was asked to reload,
  but its listeners on this server still present another certificate than the
  selected one; the server owner runs `postfix reload` as root, reads what it
  prints and the service's log, and the renewal then retries the same
  operation, by itself up to its recorded limit and after that with the
  continuation command it prints; the renewed certificate stays selected, and
  Postfix/Dovecot settings and certificate evidence are preserved"
  (for Dovecot the command is `doveadm reload`).
- No listener of the service answered with TLS (unknown):
  "mail certificate activation is not confirmed: no TLS listener of <service>
  answered on this server, so which certificate it presents is unknown and
  nothing is reported as activated; the server owner checks that <service> is
  running and listening (`postfix status`, which answers for the daemon where
  `systemctl is-active postfix` may answer for a wrapper unit), starts it if it
  is stopped, and the renewal then retries the same operation, by itself up to
  its recorded limit and after that with the continuation command it prints;
  the renewed certificate stays selected, and Postfix/Dovecot settings and
  certificate evidence are preserved" (for Dovecot the check is `systemctl
  status dovecot`).

**A server already enrolled in independent renewal.** Its renewal helper is the
one it was enrolled with and does not print these sentences; on Ubuntu it can
record a renewal as activated although Postfix did not reload. Until the helper
can be moved to a newer one (designed, not implemented; resilience contract),
the owner compares after a renewal, on the server:

    openssl s_client -connect localhost:465 </dev/null 2>/dev/null | openssl x509 -noout -fingerprint -sha256
    openssl x509 -noout -fingerprint -sha256 -in /etc/ssl/celikpanel/_mail/host/current/fullchain.pem

The first line is the certificate Postfix presents, the second the one that is
installed. When they differ, `sudo postfix reload` makes Postfix take it and
prints what Postfix objects to if it cannot. Both lines only read.

**On screen (2026-10-10).** Every component's page (`ServiceShell`, the generic
page of `ComponentDetail` included) and the components list (`ServiceList`)
keep the answer on the page, above the content, until it is closed or another
action is taken: the sentence with the command set apart, the service's line
under `services.action.said`, `services.action.ownerUnit` where another unit
runs the service, and Close. A verified failure stands on the failure surface,
an unknown result on the attention surface. The state is read again under it,
because the action may have changed it. Before, both were toasts that left
after five seconds. An action that gets no answer at all is no longer a red
toast either.

**Not shown yet.** The mail certificate status on the Panel does not show an
open renewal's cause; it is in the helper's journal and the Agent's log.

### A change is sent once and answered once: the request-identity refusals (2026-10-10)

Source state with component tests; no installed server and no native run. See
D-029 and the resilience contract entry of the same date. Eight state-changing
routes now run a request once however often it arrives; these are the sentences
a screen shows when the answer is not the change's own result.

**Who acts, in every case below.** The person at the screen. Nothing is sent or
run again by itself, with one exception that changes nothing twice: after a
lost answer the page asks once more for the same answer, under the same
identity, and the server answers it from the first run.

**How the work goes on.** Reloading the page only reads. A change made again
after a reload is a new request with a new identity.

**The texts.** Keys are in the shell catalogue (`web/src/i18n/en.ts`,
`web/src/i18n/tr.ts`), because any screen can receive them. The server's own
English message for each code is the same sentence, for anything that reads the
API directly.

- *The page is older than the Panel (refused before any change; `428`).*
  - `err.REQUEST_ID_REQUIRED`:
    - EN: "This page was opened before CelikPanel was updated, so the server
      did not accept the change and nothing was changed. Reload the page, then
      make the change again."
    - TR: "Bu sayfa CelikPanel güncellenmeden önce açılmış; bu yüzden sunucu
      değişikliği kabul etmedi ve hiçbir şey değiştirilmedi. Sayfayı yeniden
      yükleyin, sonra değişikliği yeniden yapın."
  - The server's message adds, for a client that is not the page: "(A client
    that is not the CelikPanel page sends the header X-CelikPanel-Request-Id:
    32 lowercase hexadecimal characters, a new value for each action.)"
- *The identifier was already used for something else (refused before any
  change; `409`).*
  - `err.REQUEST_ID_REUSED`:
    - EN: "This change was sent with an identifier the server already used for
      a different change, so it was not carried out. Reload the page, then make
      the change again."
    - TR: "Bu değişiklik, sunucunun başka bir değişiklik için zaten kullandığı
      bir kimlikle gönderildi; bu yüzden uygulanmadı. Sayfayı yeniden yükleyin,
      sonra değişikliği yeniden yapın."
- *The first arrival is still running (waiting; `409`).*
  - `err.REQUEST_IN_PROGRESS`:
    - EN: "This change is still running on the server. It was not started a
      second time. Wait a little, then reload the page to see the result; do
      not send it again."
    - TR: "Bu değişiklik sunucuda hâlâ sürüyor. İkinci kez başlatılmadı. Biraz
      bekleyin, sonra sonucu görmek için sayfayı yeniden yükleyin; değişikliği
      yeniden göndermeyin."
- *The Panel stopped while the change was running (unknown result; `409`).*
  - `err.REQUEST_OUTCOME_UNKNOWN`:
    - EN: "CelikPanel restarted or failed while this change was running, so it
      is not known whether the change was completed. It will not be run again
      by itself. Reload the page and check the current state; make the change
      again only if it is missing."
    - TR: "CelikPanel bu değişiklik sürerken yeniden başladı ya da hata verdi;
      bu yüzden değişikliğin tamamlanıp tamamlanmadığı bilinmiyor.
      Kendiliğinden yeniden çalıştırılmayacak. Sayfayı yeniden yükleyip mevcut
      durumu kontrol edin; değişikliği yalnızca eksikse yeniden yapın."
- *The change was made; its one-time result is not kept (known result; `409`).*
  - `err.REQUEST_COMPLETED_RESULT_NOT_RETAINED`:
    - EN: "This change was already made; it was not made a second time. Its
      result was shown only once and is not kept. Reload the page to see the
      current state; if you still need what was shown once (a password or a
      configuration file), create a new one."
    - TR: "Bu değişiklik zaten yapıldı; ikinci kez yapılmadı. Sonucu yalnızca
      bir kez gösterildi ve saklanmıyor. Mevcut durumu görmek için sayfayı
      yeniden yükleyin; bir kez gösterilene (parola ya da yapılandırma dosyası)
      hâlâ ihtiyacınız varsa yenisini oluşturun."
  - `err.REQUEST_COMPLETED_RESULT_NOT_RETAINED.failed` (the first attempt ended
    with an error and that answer is not kept; a verified failure whose detail
    is gone):
    - EN: "This change already ended with an error, and that answer is not
      kept; it was not tried a second time. Reload the page and check the
      current state; make the change again only if it is missing."
    - TR: "Bu değişiklik daha önce hatayla sonuçlandı ve o yanıt saklanmıyor;
      ikinci kez denenmedi. Sayfayı yeniden yükleyip mevcut durumu kontrol
      edin; değişikliği yalnızca eksikse yeniden yapın."
  - On a database server's own account the screen treats the first of these two
    as the success it was: that answer carries no password (it is read with
    "Show password"), so nothing is missing.
- *Another restore of the same domain is running (refused before any change;
  `409`).*
  - `err.BACKUP_RESTORE_IN_PROGRESS`:
    - EN: "Another restore of this domain is still running, so this one was not
      started and changed nothing. Wait for it to finish and check the site;
      restore again only if it is still needed."
    - TR: "Bu alan adının başka bir geri yüklemesi hâlâ sürüyor; bu yüzden bu
      geri yükleme başlatılmadı ve hiçbir şeyi değiştirmedi. Bitmesini bekleyip
      siteyi kontrol edin; yalnızca hâlâ gerekiyorsa yeniden geri yükleyin."
- *cPanel import: the result is still not known after the second asking
  (unknown result). Changed text; key in `web/src/i18n/screens`.*
  - `import.unknown.body`:
    - EN: "This page did not get the result of the import: the answer from the
      server did not arrive, and asking once more for it did not bring the
      result either. The import may have run completely, in part or not at
      all, or may still be running. Asking again never starts it a second
      time, and starting it again is not offered until you have checked.
      Check whether {domain} is on this server now; checking only reads."
    - TR: "Bu sayfa içe aktarımın sonucunu alamadı: sunucunun yanıtı ulaşmadı ve
      yanıt bir kez daha istendiğinde de sonuç gelmedi. İçe aktarım tamamen,
      kısmen çalışmış ya da hiç çalışmamış olabilir; hâlâ sürüyor da olabilir.
      Yeniden sormak onu ikinci kez başlatmaz; siz kontrol edene dek yeniden
      başlatma da sunulmaz. {domain} alan adının şu an bu sunucuda olup
      olmadığını kontrol edin; kontrol yalnız okur."
  - "Start import again", offered only after the check found the domain absent,
    now sends the same request under the same identity: the server answers it
    from the first run if there was one, and runs it only if it never arrived.

**One behaviour for a result that is not known (merged with the fourth batch,
2026-10-10).** The request identity and the lost-answer handling of the fourth
batch (entry of 2026-10-09 above) were written side by side. Together they are
this.

- *What a lost answer is* is defined once (`answerWasLost` in
  `web/src/lib/requestIdentity.ts`): no answer at all, or an answer with status
  408, 429, 502, 503 or 504 that is not JSON, which is a gateway speaking in
  the Panel's place. The Panel's own refusal is JSON also when its status is
  one of these (an Agent that could not be reached is a 502 with a sentence);
  it is the answer, and it is shown. Before the merge the interceptor asked
  again for it too, and on the two routes whose answers are never stored the
  screen then showed "already ended with an error, and that answer is not kept"
  in place of the Panel's sentence.
- *On the eight routes* the interceptor asks once more, 1.5 seconds later,
  under the same identity. When that is answered, the screen shows the change's
  own result and nothing else.
- *When it is not answered either*, or when the Panel answers
  `REQUEST_OUTCOME_UNKNOWN` or `REQUEST_IN_PROGRESS`, the result is not known,
  and all eight screens do what the fourth batch does for a change without an
  identity: a notice in place on the attention surface, what the change acts on
  read again (a read only), and every control that changes or removes off until
  that read has answered. Nothing of it is a toast and nothing is drawn as a
  failure.
- *The notice says which happened.* For a change without an identity it still
  says that nothing was sent a second time (`common.resultUnknown*`,
  unchanged). For one of the eight it never says that. It has two sentences:
  what happened, then what the state that was read again shows. Once that state
  shows the change, one sentence is left and the form that sent it is closed.
- *A change found made by that read, whose result was shown to nobody* (a VPN
  device; a database with a new user) is said with the sentence of the
  status-only answer below, not with "it was made" alone.

**The texts of that notice.** Shell catalogue.

- *What happened.*
  - `common.lostAsked`:
    - EN: "No answer arrived for this change, and asking the server once more
      for the same answer brought none either, so it is not known whether the
      change was made. Asking again never makes the change a second time."
    - TR: "Bu değişikliğin yanıtı ulaşmadı; sunucudan aynı yanıt bir kez daha
      istendiğinde de gelmedi. Bu yüzden değişikliğin yapılıp yapılmadığı
      bilinmiyor. Yeniden sormak değişikliği asla ikinci kez yapmaz."
  - `common.lostInterrupted`:
    - EN: "CelikPanel restarted or failed while this change was running, so it
      is not known whether the change was completed. It will not be run again
      by itself."
    - TR: "CelikPanel bu değişiklik sürerken yeniden başladı ya da hata verdi;
      bu yüzden değişikliğin tamamlanıp tamamlanmadığı bilinmiyor.
      Kendiliğinden yeniden çalıştırılmayacak."
  - `common.lostRunning`:
    - EN: "This change is still running on the server, so its result is not
      known yet. It was not started a second time."
    - TR: "Bu değişiklik sunucuda hâlâ sürüyor; bu yüzden sonucu henüz
      bilinmiyor. İkinci kez başlatılmadı."

- *What the state that was read again shows.*
  - `common.lostStateReading`:
    - EN: "What is shown here is being read again. Controls that change or
      remove something stay off until it has been read."
    - TR: "Burada gösterilen yeniden okunuyor. Bir şeyi değiştiren ya da
      kaldıran denetimler, okuma bitene dek kapalı kalır."
  - `common.lostStateRead`:
    - EN: "What is shown here was read again at {time}. Check it before making
      the change again; if the change may still be running, check again in a
      little while."
    - TR: "Burada gösterilen, saat {time} itibarıyla yeniden okundu.
      Değişikliği yeniden yapmadan önce ona bakın; değişiklik hâlâ sürüyor
      olabilirse biraz sonra tekrar kontrol edin."
  - `common.lostStateUnread`:
    - EN: "The current state could not be read again, so controls that change
      or remove something stay off. Check again."
    - TR: "Güncel durum yeniden okunamadı; bu yüzden bir şeyi değiştiren ya da
      kaldıran denetimler kapalı kalıyor. Tekrar kontrol edin."
  - `common.lostStateNotMade`:
    - EN: "What was read again at {time} does not show the change, so it is not
      known to have been made. What you entered is still here. If the server is
      still working on it, the change can appear later: check again before
      sending it a second time."
    - TR: "Saat {time} itibarıyla yeniden okunan durum değişikliği göstermiyor;
      bu yüzden yapıldığı bilinmiyor. Girdikleriniz hâlâ burada. Sunucu hâlâ
      üzerinde çalışıyorsa değişiklik sonradan görünebilir: ikinci kez
      göndermeden önce tekrar kontrol edin."
  - `common.lostStateMade`:
    - EN: "The answer to this change did not reach this page, but what was read
      again at {time} shows the change, so it was made. Nothing needs to be
      sent again."
    - TR: "Bu değişikliğin yanıtı bu sayfaya ulaşmadı; ancak saat {time}
      itibarıyla yeniden okunan durum değişikliği gösteriyor, yani yapıldı.
      Hiçbir şeyin yeniden gönderilmesi gerekmiyor."

**A change that was made, whose one-time result is not kept (`409
REQUEST_COMPLETED_RESULT_NOT_RETAINED` without a reason).** Said in place, on
the attention surface, until the person closes it; the list is read again so
that what was made is there.

- *A VPN device.*
  - `vpn.configNotShown`:
    - EN: "The device {name} was added; it was not added a second time. Its
      configuration did not reach this page, and a configuration is shown only
      once and is not stored, so it cannot be shown again. If {name} is in the
      list below, remove it; then add the device again to get a new
      configuration."
    - TR: "{name} cihazı eklendi; ikinci kez eklenmedi. Yapılandırması bu
      sayfaya ulaşmadı; yapılandırma yalnızca bir kez gösterilir ve saklanmaz,
      bu yüzden yeniden gösterilemez. {name} aşağıdaki listedeyse onu kaldırın;
      sonra yeni bir yapılandırma almak için cihazı yeniden ekleyin."

- *A database on a database server, with a new user.*
  - `databases.passwordNotShown`:
    - EN: "The database {name} was created; it was not created a second time.
      The answer that carried the password of its user {user} did not reach
      this page and is not kept, so the password cannot be shown again. It is
      the password you entered in the form. If you no longer have it, set a new
      password for {user} on the database server itself; this page has no
      control for that yet."
    - TR: "{name} veritabanı oluşturuldu; ikinci kez oluşturulmadı. {user}
      kullanıcısının parolasını taşıyan yanıt bu sayfaya ulaşmadı ve
      saklanmıyor; bu yüzden parola yeniden gösterilemez. Parola, formda
      girdiğiniz paroladır. Artık elinizde değilse {user} için veritabanı
      sunucusunun kendisinde yeni bir parola belirleyin; bu sayfada bunun için
      henüz bir denetim yok."
  - The Panel has no control that sets a database user's password, and the
    sentence says so. D-029 names "a minted database password is set again" as
    a consequence; the control for it is not built.

- *The Panel's own account on a database engine:* the success it was, as above.
- *With the reason `failed`:*
  `err.REQUEST_COMPLETED_RESULT_NOT_RETAINED.failed`, as above.

**The import page** keeps its own notice, with the check of the domain. Its
body says which happened: `import.unknown.body` (above) when the second asking
brought no answer either, and

- `import.unknown.bodyRunning`:
  - EN: "The import is still running on the server, so this page does not have
    its result yet. It was not started a second time. Asking again never starts
    it a second time, and starting it again is not offered until you have
    checked. Wait a little, then check whether {domain} is on this server now;
    checking only reads."
  - TR: "İçe aktarım sunucuda hâlâ sürüyor; bu yüzden bu sayfa sonucunu henüz
    alamadı. İkinci kez başlatılmadı. Yeniden sormak onu ikinci kez başlatmaz;
    siz kontrol edene dek yeniden başlatma da sunulmaz. Biraz bekleyin, sonra
    {domain} alan adının şu an bu sunucuda olup olmadığını kontrol edin;
    kontrol yalnız okur."
- `import.unknown.bodyInterrupted`:
  - EN: "CelikPanel restarted or failed while the import was running, so it is
    not known whether it ran completely, in part or not at all. It will not be
    run again by itself, and starting it again is not offered until you have
    checked. Check whether {domain} is on this server now; checking only
    reads."
  - TR: "CelikPanel içe aktarım sürerken yeniden başladı ya da hata verdi; bu
    yüzden içe aktarımın tamamen mi, kısmen mi çalıştığı, yoksa hiç çalışmadığı
    bilinmiyor. Kendiliğinden yeniden çalıştırılmayacak; siz kontrol edene dek
    yeniden başlatma da sunulmaz. {domain} alan adının şu an bu sunucuda olup
    olmadığını kontrol edin; kontrol yalnız okur."

After `REQUEST_OUTCOME_UNKNOWN` a later start is a new request; in the other
two cases it asks for the same request again.

**Where each of the eight is drawn.** Backup and restore: the Backups panel of
a domain (`DomainBackupManager`). Certificate: the SSL/TLS tab
(`DomainSSLSettings`); the certificate is read again and the tab's controls are
off meanwhile. A domain's database: `DomainDatabaseManager`, which asks the
list whether it names the database. A database on a server: the dialog
(`AddDatabaseModalV2`) while it is open and the Databases page after it; it
asks both lists. The engine account: its strip (`DatabaseAccountStrip`). A VPN
device: the Devices tab (`VPNPage`), which asks the devices whether they name
it. Import: `ImportPage`.

**A page that predates the update (`428`).** It runs the old code: it sends no
header and has no entry for the code, so it shows the server's English
sentence, which ends with the reload. The entry `err.REQUEST_ID_REQUIRED` is
what the current page shows if it ever receives the code. The answer is a
refusal, not an unknown result, and nothing was changed. No button reloads the
page; the sentence asks for it.

**Limits.** The dialog for a database on a server and the form for a domain's
database are in English only, apart from these notices, as before. A refusal
they have no words of their own for is shown through the catalogue when its
code has an entry, else as the server's sentence. Inspected in a real Chrome
against a loopback mock that keeps the guard's contract (resilience contract,
entry of this date); not on a real Panel.

### After the second native measurement: a failed reload says only what was verified, an import says what it imported, a certificate failure says its kind (2026-10-11)

Source state with component tests; the native re-run is pending and nothing was
observed on an installed server. What was measured and what changed is in the
resilience contract entry of the same date. This entry keeps the sentences.

**The rule the texts follow.** A sentence says which settings a service runs
with only when the service was asked. A reload that the unit reported as failed
says nothing about that by itself: the command may have signalled the daemon
before it failed. A daemon that is not running is an unmet prerequisite, not a
failed reload. An import whose every step has ended is complete or a verified
partial result; it is never "pending". A certificate request that did not issue
names the kind of failure only when certbot's own output states it.

**Replaced.** The sentence of `err.SERVICE_ACTION_FAILED.reload` and of the
API's reason `reload` recorded in the entry of 2026-10-10 ("... and keeps
running with the settings it had") is no longer shown. The ones below are.

**A reload that failed (`POST /api/v1/service/action`).**

- `502 SERVICE_ACTION_FAILED`, reason `reload`
  API: "The service reported that the reload failed. CelikPanel cannot read
  from this service which settings it is running with now, so it says neither
  that it kept the settings it had nor that it took the files on disk. The
  server owner runs the command shown to read the service's own answer,
  corrects what it names, and then repeats this action here; nothing repeats it
  automatically."
- `err.SERVICE_ACTION_FAILED.reload`
  EN: "{unit} reported that the reload failed. CelikPanel cannot read from
  {unit} which settings it is running with now, so this page says neither that
  it kept the settings it had nor that it took the files on disk. On the
  server, run {command} to see why, correct it, then repeat the action here."
  TR: "{unit} yeniden yüklemenin başarısız olduğunu bildirdi. CelikPanel,
  {unit} hizmetinin şu an hangi ayarlarla çalıştığını ondan okuyamıyor; bu
  yüzden bu sayfa ne önceki ayarlarını koruduğunu ne de diskteki dosyaları
  aldığını söylüyor. Sunucuda {command} komutunu çalıştırıp nedenini görün,
  düzeltin, sonra işlemi burada yineleyin."
- `502 SERVICE_ACTION_FAILED`, reason `reload_reread` (PostgreSQL)
  API: "The unit reported the reload as failed, but PostgreSQL itself re-read
  its configuration files after it: the settings in the files on disk are in
  effect now, except those that need a restart. A step of the unit's own reload
  command failed after the server had been signalled. The server owner runs the
  command shown to see which step, and corrects it so that the next reload is
  reported as it went; the reload does not need to be repeated for these
  settings."
- `err.SERVICE_ACTION_FAILED.reload_reread`
  EN: "The reload of {unit} was reported as failed, but PostgreSQL itself
  re-read its configuration files after it: the settings in the files on disk
  are in effect now, except those that need a restart. A step of the unit’s own
  reload command failed after the server had been signalled. On the server, run
  {command} to see which step, and correct it so that the next reload is
  reported as it went. The reload does not need to be repeated for these
  settings."
  TR: "{unit} için yeniden yükleme başarısız diye bildirildi, ancak PostgreSQL
  yapılandırma dosyalarını bundan sonra kendisi yeniden okudu: diskteki
  dosyalardaki ayarlar, yeniden başlatma gerektirenler dışında, şu an
  yürürlükte. Birimin kendi yeniden yükleme komutunun bir adımı, sunucuya
  sinyal gönderildikten sonra başarısız oldu. Sunucuda {command} komutunu
  çalıştırıp hangi adım olduğunu görün ve sonraki yeniden yüklemenin olduğu
  gibi bildirilmesi için düzeltin. Bu ayarlar için yeniden yüklemeyi
  yinelemeniz gerekmez."
- `502 SERVICE_ACTION_FAILED`, reason `reload_not_reread` (PostgreSQL)
  API: "The reload failed and PostgreSQL did not re-read its configuration
  files: it is running with the settings it had before. The server owner runs
  the command shown to read the service's own answer, corrects what it names,
  and then repeats this action here; nothing repeats it automatically."
- `err.SERVICE_ACTION_FAILED.reload_not_reread`
  EN: "The reload of {unit} failed and PostgreSQL did not re-read its
  configuration files: it is running with the settings it had before. On the
  server, run {command} to see why, correct it, then repeat the action here."
  TR: "{unit} için yeniden yükleme başarısız oldu ve PostgreSQL yapılandırma
  dosyalarını yeniden okumadı: önceki ayarlarıyla çalışıyor. Sunucuda {command}
  komutunu çalıştırıp nedenini görün, düzeltin, sonra işlemi burada yineleyin."
- `409 SERVICE_ACTION_FAILED`, reason `not_running`
  API: "The service is not running, so there was nothing to reload and nothing
  was changed. If it should run, the server owner starts it with Start on this
  page; it reads its configuration files when it starts."
- `err.SERVICE_ACTION_FAILED.not_running`
  EN: "{unit} is not running, so there was nothing to reload and nothing was
  changed. If it should run, use Start here; it reads its configuration files
  when it starts. To see its state on the server, run {command}."
  TR: "{unit} çalışmıyor; bu yüzden yeniden yüklenecek bir şey yoktu ve hiçbir
  şey değiştirilmedi. Çalışması gerekiyorsa burada Başlat’ı kullanın; başlarken
  yapılandırma dosyalarını okur. Sunucudaki durumunu görmek için {command}
  komutunu çalıştırın."

**The cPanel import (`POST /api/v1/import/cpanel/inspect`, `.../apply`).**

- `200`, `status: partial`, `code: IMPORT_PARTIAL`, field `message`
  API: "The import ended with a part of the archive not imported, and it does
  not continue by itself. Imported: {imported}. Not imported: {not imported}.
  The domain {domain} was created and is kept; it is left marked as not
  finished. The reason of each part that was not imported is in its step below.
  The server owner either adds the missing parts by hand on the domain's own
  pages, or removes {domain} on the Domains page, corrects what the step names
  and imports the archive again; an import into a domain that already exists is
  refused, so nothing is imported twice."
- `502 IMPORT_SITE_NOT_CREATED`
  API: "The import did not start: the site for this domain could not be created
  on this server, so no file, mailbox, DNS record or database of the archive
  was imported. Whether a part of the new site itself was left behind is not
  known from this answer: open Domains to see whether the domain is listed. The
  server owner reads the step that failed on the server with sudo journalctl -u
  celikpanel-agent, corrects it, and starts the import again; nothing starts it
  again automatically."
- step `mail:<address>`, field `detail`
  API: "not imported: the archive holds no password for this mailbox"
- `import.mailPasswords.all`
  EN: "Each of these mailboxes has a password in the archive, and the import
  keeps it. The password itself is never shown."
  TR: "Bu posta kutularının her birinin arşivde bir parolası var ve içe aktarım
  onu korur. Parolanın kendisi hiçbir zaman gösterilmez."
- `import.mailPasswords.some`
  EN: "{kept} of {total} mailboxes have a password in the archive, and the
  import keeps it. The password itself is never shown. The archive holds no
  password for {missing}, so the import does not create them: create them on
  the domain’s mail page afterwards, with a new password."
  TR: "{total} posta kutusundan {kept} tanesinin arşivde parolası var ve içe
  aktarım onu korur. Parolanın kendisi hiçbir zaman gösterilmez. Arşivde
  şunların parolası yok, bu yüzden içe aktarım onları oluşturmaz: {missing}.
  Bunları sonradan alan adının posta sayfasında yeni bir parolayla oluşturun."
- `import.inspectUnreadable`
  EN: "The server’s answer about the archive could not be read, so there is no
  preview. Inspecting only reads the archive; nothing was changed. Try again."
  TR: "Sunucunun arşivle ilgili yanıtı okunamadı; bu yüzden önizleme yok.
  İnceleme arşivi yalnız okur; hiçbir şey değiştirilmedi. Tekrar deneyin."
- `import.result.complete`
  EN: "Every part you chose was imported, and {domain} is in service."
  TR: "Seçtiğiniz her parça içe aktarıldı ve {domain} hizmette."
- `import.partial.title`
  EN: "{domain} was imported in part"
  TR: "{domain} kısmen içe aktarıldı"
- `import.partial.body`
  EN: "The import has ended and does not continue by itself. The parts listed
  as not imported are missing; the others are on this server. {domain} was
  created and is kept, marked as not finished."
  TR: "İçe aktarım bitti ve kendiliğinden sürmez. İçe aktarılmadı diye
  listelenen parçalar eksik; diğerleri bu sunucuda. {domain} oluşturuldu ve
  korunuyor; tamamlanmadı olarak işaretli."
- `import.partial.unfinished`
  EN: "Every part was imported, but {domain} could not be marked as finished.
  The import has ended and does not continue by itself."
  TR: "Her parça içe aktarıldı, ancak {domain} tamamlandı olarak
  işaretlenemedi. İçe aktarım bitti ve kendiliğinden sürmez."
- `import.partial.imported`
  EN: "Imported"
  TR: "İçe aktarıldı"
- `import.partial.notImported`
  EN: "Not imported"
  TR: "İçe aktarılmadı"
- `import.partial.next`
  EN: "To finish, either add the missing parts by hand on the pages of
  {domain}, or remove {domain} on the Domains page, correct what each step
  below names, and import the archive again. An import into a domain that
  already exists is refused, so nothing is imported twice."
  TR: "Tamamlamak için ya eksik parçaları {domain} alan adının sayfalarında
  elle ekleyin ya da {domain} alan adını Alan Adları sayfasında kaldırın,
  aşağıdaki her adımın adını verdiği şeyi düzeltin ve arşivi yeniden içe
  aktarın. Zaten var olan bir alan adına içe aktarım reddedilir; bu yüzden
  hiçbir şey iki kez içe aktarılmaz."
- `import.partial.domains`
  EN: "Open Domains"
  TR: "Alan adlarını aç"
- `import.stepsTitle`
  EN: "Each step"
  TR: "Adım adım"
- `import.step.done`
  EN: "Imported"
  TR: "İçe aktarıldı"
- `import.step.notDone`
  EN: "Not imported"
  TR: "İçe aktarılmadı"
- `import.part.domain`
  EN: "Domain and site"
  TR: "Alan adı ve site"
- `import.part.files`
  EN: "Website files"
  TR: "Site dosyaları"
- `import.part.mail`
  EN: "Mail accounts"
  TR: "Posta hesapları"
- `import.part.mailbox`
  EN: "Mailbox {name}"
  TR: "{name} posta kutusu"
- `import.part.forwarders`
  EN: "Forwarders"
  TR: "Yönlendirmeler"
- `import.part.forwarder`
  EN: "Forwarder {name}"
  TR: "{name} yönlendirmesi"
- `import.part.dns`
  EN: "DNS records"
  TR: "DNS kayıtları"
- `import.part.databases`
  EN: "Databases"
  TR: "Veritabanları"
- `import.part.database`
  EN: "Database {name}"
  TR: "{name} veritabanı"
- `import.part.finalize`
  EN: "Marking the domain as finished"
  TR: "Alan adını tamamlandı olarak işaretleme"
- `import.detail.noPassword`
  EN: "Not imported: the archive holds no password for this mailbox. Create it
  on the domain’s mail page with a new password."
  TR: "İçe aktarılmadı: arşivde bu posta kutusunun parolası yok. Onu alan
  adının posta sayfasında yeni bir parolayla oluşturun."
- `import.siteNotCreated`
  EN: "The import did not start: the site for this domain could not be created
  on this server, so no file, mailbox, DNS record or database of the archive
  was imported. Whether a part of the new site itself was left behind is not
  known here: open Domains to see whether the domain is listed. On the server,
  sudo journalctl -u celikpanel-agent shows the step that failed; correct it,
  then start the import again. Nothing starts it again automatically."
  TR: "İçe aktarım başlamadı: bu alan adının sitesi bu sunucuda oluşturulamadı;
  bu yüzden arşivden hiçbir dosya, posta kutusu, DNS kaydı ya da veritabanı içe
  aktarılmadı. Yeni sitenin kendisinden bir parçanın geride kalıp kalmadığı
  burada bilinmiyor: alan adının listede olup olmadığını görmek için Alan
  Adları sayfasını açın. Sunucuda sudo journalctl -u celikpanel-agent komutu
  başarısız olan adımı gösterir; onu düzeltin, sonra içe aktarımı yeniden
  başlatın. Hiçbir şey onu kendiliğinden yeniden başlatmaz."

**A certificate request certbot did not fulfil (`POST /api/v1/domains/{id}/ssl/letsencrypt`).**

- `502 CERTIFICATE_ISSUE_FAILED`, reason `authority_unreachable`
  API: "No certificate was issued: this server could not reach the certificate
  authority, so nothing was asked of it. The server administrator checks that
  this server can open HTTPS connections to the internet (name resolution,
  outbound port 443, the system clock), then requests the certificate here
  again."
- `502 CERTIFICATE_ISSUE_FAILED`, reason `validation`
  API: "No certificate was issued: the certificate authority could not confirm
  that one of the site's names points to this server. Point each name of the
  site to this server in the domain's DNS records and wait until public DNS
  shows it; if they already point here, the server administrator checks that
  port 80 is open from the internet. Then request the certificate here again."
- `502 CERTIFICATE_ISSUE_FAILED`, reason `rate_limited`
  API: "No certificate was issued: the certificate authority refused for now
  because one of its request limits was reached. A request before the limit
  resets is refused the same way and counts against it; request the
  certificate here again later."
- `502 CERTIFICATE_ISSUE_FAILED`, reason `account_unknown`
  API: "No certificate was issued: certbot's account at this certificate
  authority cannot be used (the authority no longer knows it, or certbot holds
  more than one for it and cannot choose). The server administrator puts
  certbot's account for this authority right on the server, then requests the
  certificate here again."
- `502 CERTIFICATE_ISSUE_FAILED`, reason `timeout`
  API: "No certificate was issued: the request to the certificate authority did
  not finish in time and was stopped; why is not known. Request the
  certificate here again later; if it stops the same way, the server
  administrator reads certbot's record on the server."
- `502 CERTIFICATE_ISSUE_FAILED`, reason `tool`
  API: "No certificate was issued, and the reason could not be established from
  certbot's answer. Request the certificate here again later; if it fails the
  same way, the server administrator reads certbot's record on the server."
- `409 CERTIFICATE_ISSUE_FAILED`, reason `issued_check`, check `untrusted`
  API: "The certificate authority issued a certificate, but this server does not
  trust the authority's certificate chain, so CelikPanel did not install it
  and removed it again. The server administrator updates this server's trusted
  certificate authorities (the ca-certificates package), then requests the
  certificate here again."
- `409 CERTIFICATE_ISSUE_FAILED`, reason `issued_check`, check `names`
  API: "The certificate authority issued a certificate that does not carry
  exactly the names that were asked for, so CelikPanel did not install it and
  removed it again. Request the certificate here again; if it happens again,
  the server administrator reads the Panel's log (sudo journalctl -u
  celikpanel-panel), which names the difference."
- `409 CERTIFICATE_ISSUE_FAILED`, reason `issued_check`, check `unusable`
  API: "The certificate authority issued a certificate, but it did not pass
  CelikPanel's check before use, so CelikPanel did not install it and removed
  it again. Request the certificate here again; if it happens again, the
  server administrator reads the Panel's log (sudo journalctl -u celikpanel-panel),
  which names the check."
- then, when the site already had a certificate
  API: "The certificate this site already had is still in place and keeps
  serving."
- or, when it had none
  API: "The site has no certificate from this request and is served as before."
- and always last
  API: "Nothing asks again automatically."
- `vars`: `domain`, `kept` (`previous` or `none`), `check` (reason
  `issued_check`); for an administrator only `detail` (certbot's or the
  check's own line) and `record` (`/var/log/letsencrypt/letsencrypt.log`,
  where certbot keeps its record). The page draws the guidance block
  (alpha.134 lab): the title by `kept`, the reason, who acts for the reader's
  role (the administrator acts on an administrator's page; a customer or
  reseller is told what they can do, or to contact the administrator) and the
  next step; the two administrator lines are closed technical details. After a
  request succeeded, `previous_certificate` (administrator only) says what was
  kept of the certificate the site used before (`certcover.previousKept.*`).
- `ssl.issueFailure.said`
  EN: "certbot reported: {detail}"
  TR: "certbot’un bildirdiği: {detail}"
- `ssl.issueFailure.checkSaid`
  EN: "The check reported: {detail}"
  TR: "Denetimin bildirdiği: {detail}"
- `ssl.issueFailure.record`
  EN: "certbot keeps its record of each run in {record} on this server."
  TR: "certbot her çalışmasının kaydını bu sunucuda {record} dosyasında tutar."
- `ssl.issueFailure.title.previous`
  EN: "No new certificate for {domain}; the current certificate stays in use."
  TR: "{domain} için yeni sertifika alınamadı; şimdiki sertifika kullanılmaya
  devam ediyor."
- `ssl.issueFailure.title.none`
  EN: "No certificate for {domain}; the site is served as before."
  TR: "{domain} için sertifika alınamadı; site eskisi gibi sunuluyor."
- `ssl.issueFailure.validation`
  EN: "The certificate authority could not confirm that one of the site's names
  points to this server."
  TR: "Sertifika kuruluşu, sitenin adlarından birinin bu sunucuyu gösterdiğini
  doğrulayamadı."
- `ssl.issueFailure.rate_limited`
  EN: "The certificate authority refused for now: one of its request limits was
  reached."
  TR: "Sertifika kuruluşu şimdilik reddetti: istek sınırlarından birine
  ulaşıldı."
- `ssl.issueFailure.authority_unreachable`
  EN: "This server could not reach the certificate authority, so nothing was
  asked of it."
  TR: "Bu sunucu sertifika kuruluşuna ulaşamadı; bu yüzden kuruluştan bir şey
  istenmedi."
- `ssl.issueFailure.account_unknown`
  EN: "certbot's account at this certificate authority cannot be used: the
  authority no longer knows it, or certbot holds more than one for it and
  cannot choose."
  TR: "certbot’un bu sertifika kuruluşundaki hesabı kullanılamıyor: kuruluş onu
  artık tanımıyor ya da certbot’ta bu kuruluş için birden çok hesap var ve
  hangisinin kullanılacağı seçilemiyor."
- `ssl.issueFailure.timeout`
  EN: "The request to the certificate authority did not finish in time and was
  stopped; why is not known."
  TR: "Sertifika kuruluşuna yapılan istek zamanında bitmedi ve durduruldu;
  nedeni bilinmiyor."
- `ssl.issueFailure.tool`
  EN: "The certificate was not issued, and the reason could not be established."
  TR: "Sertifika verilmedi ve nedeni belirlenemedi."
- `ssl.issueFailure.server_clock`
  EN: "The authority issued a certificate, but this server's clock does not
  accept it: it is valid from {valid_from} and this server's time was
  {server_time}. It was not installed."
  TR: "Kuruluş sertifikayı verdi, ancak bu sunucunun saati onu kabul etmiyor:
  sertifika {valid_from} itibarıyla geçerli, sunucunun saati ise {server_time}
  idi. Sertifika kurulmadı."
- `ssl.issueFailure.untrusted`
  EN: "The authority issued a certificate, but this server does not trust the
  authority's certificate chain, so it was not installed."
  TR: "Kuruluş sertifikayı verdi, ancak bu sunucu kuruluşun sertifika zincirine
  güvenmiyor; bu yüzden sertifika kurulmadı."
- `ssl.issueFailure.names`
  EN: "The issued certificate does not carry exactly the names that were asked
  for, so it was not installed."
  TR: "Verilen sertifika tam olarak istenen adları taşımıyor; bu yüzden
  kurulmadı."
- `ssl.issueFailure.unusable`
  EN: "The issued certificate did not pass CelikPanel's check before use, so it
  was not installed."
  TR: "Verilen sertifika, kullanılmadan önce CelikPanel’in denetiminden
  geçemedi; bu yüzden kurulmadı."
- `ssl.issueFailure.next.validation`
  EN: "Point each name of the site to this server in the domain's DNS records
  and wait until public DNS shows it. If they already point here, the server
  administrator checks that port 80 is open from the internet."
  TR: "Sitenin her adını alan adının DNS kayıtlarında bu sunucuya yönlendirin ve
  genel DNS bunu gösterene dek bekleyin. Adlar zaten buraya yönleniyorsa
  sunucu yöneticisi 80 numaralı portun internete açık olduğunu denetler."
- `ssl.issueFailure.next.rate_limited`
  EN: "Wait before asking again: a request before the limit resets is refused
  the same way and counts against it."
  TR: "Yeniden istemeden önce bekleyin: sınır sıfırlanmadan yapılan istek aynı
  biçimde reddedilir ve sınıra sayılır."
- `ssl.issueFailure.next.authority_unreachable`
  EN: "Check that this server can open HTTPS connections to the internet: name
  resolution, outbound port 443 and the system clock."
  TR: "Bu sunucunun internete HTTPS bağlantısı açabildiğini denetleyin: ad
  çözümleme, giden 443 numaralı port ve sistem saati."
- `ssl.issueFailure.next.account_unknown`
  EN: "Put certbot's account for this authority right on the server: it must
  hold exactly one account that the authority knows (technical details
  below)."
  TR: "Sunucuda certbot’un bu kuruluştaki hesabını düzeltin: kuruluşun tanıdığı
  tek bir hesap olmalı (aşağıdaki teknik ayrıntılar)."
- `ssl.issueFailure.next.record`
  EN: "Read certbot's record on the server (technical details below) and correct
  what it names."
  TR: "Sunucuda certbot’un kaydını okuyun (aşağıdaki teknik ayrıntılar) ve adını
  verdiği şeyi düzeltin."
- `ssl.issueFailure.next.server_clock`
  EN: "Correct this server's clock and turn its time synchronisation on."
  TR: "Bu sunucunun saatini düzeltin ve zaman eşitlemesini açın."
- `ssl.issueFailure.next.untrusted`
  EN: "Update this server's trusted certificate authorities (the ca-certificates
  package)."
  TR: "Bu sunucunun güvendiği sertifika kuruluşlarının listesini
  (ca-certificates paketi) güncelleyin."
- `ssl.issueFailure.next.panelLog`
  EN: "Request it again. If it fails the same way, the Panel's log names what
  did not pass (technical details below)."
  TR: "Yeniden isteyin. Aynı biçimde başarısız olursa panelin günlüğü neyin
  geçmediğini söyler (aşağıdaki teknik ayrıntılar)."
- `ssl.issueFailure.next.ask`
  EN: "Contact this server's administrator; nothing on this page can fix it."
  TR: "Bu sunucunun yöneticisine başvurun; bu sayfadaki hiçbir şey bunu
  düzeltemez."
- `ssl.issueFailure.next.later`
  EN: "Request it again later. If it fails the same way, contact this server's
  administrator."
  TR: "Bir süre sonra yeniden isteyin. Aynı biçimde başarısız olursa bu
  sunucunun yöneticisine başvurun."
- `ssl.issueFailure.then`
  EN: "Nothing asks again by itself. When it is fixed, request the certificate
  again on this page."
  TR: "Hiçbir şey kendiliğinden yeniden istenmez. Sorun giderilince sertifikayı
  bu sayfadan yeniden isteyin."
- `certcover.previousKept.in_use`
  EN: "The previous certificate (certbot's {lineage}) is kept because {file} on
  this server still names it, so certbot keeps renewing it. CelikPanel removes
  it at a later check once nothing names it."
  TR: "Önceki sertifika (certbot’taki {lineage}) korundu, çünkü bu sunucudaki
  {file} dosyası hâlâ onu kullanıyor; certbot onu yenilemeye devam ediyor. Onu
  kullanan kalmayınca CelikPanel sonraki bir denetimde kaldırır."
- `certcover.previousKept.owner_changed`
  EN: "The previous certificate (certbot's {lineage}) is kept because its
  renewal settings were changed outside CelikPanel. If nothing uses it, remove
  it on the server: sudo certbot delete --cert-name {lineage}"
  TR: "Önceki sertifika (certbot’taki {lineage}) korundu, çünkü yenileme
  ayarları CelikPanel dışında değiştirildi. Onu kullanan bir şey yoksa
  sunucuda kaldırın: sudo certbot delete --cert-name {lineage}"
- `certcover.previousKept.retry`
  EN: "The previous certificate could not be removed now. Nothing needs to be
  done: CelikPanel tries again at its next check, within 12 hours, and writes
  the reason to its log."
  TR: "Önceki sertifika şu an kaldırılamadı. Bir şey yapmanız gerekmiyor:
  CelikPanel 12 saat içindeki sonraki denetiminde yeniden dener ve nedenini
  günlüğüne yazar."

**Where each is drawn.** The service-action sentences: the notice of a
component's page and of the components list (`ServiceActionNotice`). Those
screens send Start, Stop and Restart; a Reload reaches the Panel through its
API, so the four reload sentences are shown there only to an API client's user,
and in the browser record through a mocked answer. The import: the preview's
line under the mail accounts, the result (`ImportPage`), and a refusal of the
Panel, which now stays on the page (`ErrorBanner`) instead of leaving with a
toast. A step's own line (`detail`) is the server's English text, except the
one for a mailbox without a password. The certificate: a notice on the SSL/TLS
tab (`CertificateIssueNotice`) that stays until it is closed or the certificate
is requested again; certbot's line is shown to an administrator only.

**Limits.** The dialogs for a database and a database user still show the
password in an English toast when the server minted one; when the caller typed
it, nothing is shown, because the server no longer sends it back. Inspected in
a real Chrome against the loopback mock; not on a real Panel.

### After the final native round: a refused site says what was removed, a stopped service is not reloaded, an import names what it left out, a Stop says what it left, the update card says what already happened (2026-10-12)

Source state with component tests; the native re-check on Arch is pending and
nothing was observed on an installed server. What was measured and what changed
is in the resilience contract entry of the same date. This entry keeps the
sentences.

**The rule the texts follow.** An answer says that something was removed only
when the removal was confirmed, and says where to look when it was not; none of
them says that nothing at all is left on the server. A service that is not
running was not reloaded, whichever service it is. A success that leaves native
state the owner would not expect says so, and leaves that state as the service
manager recorded it. An entry of an archive that was not imported is listed by
its name, and it is not confused with a chosen part that is missing. A version
that already failed on this server is named as that before it is started again,
and it can still be started.

**Replaced.** The sentence of `panelUpdate.previousAttempt.recovered` recorded
in the entry of 2026-10-01 ("... and the server was returned to the previous
version. Starting it again repeats the same update unless the cause has been
fixed.") is no longer shown, and a version that was returned no longer has the
heading `panelUpdate.previousAttempt.title`. The ones below are. A site the web
server refused used to answer `500 INTERNAL` "internal server error".

**A site the web server refused (`POST /api/v1/domains/create`, `POST /api/v1/import/cpanel/apply`).**

`vars`: `domain`, `command` (`sudo nginx -t`). `details`: one line, nginx's
own, for an administrator only; it can name paths of the server.

- `502 SITE_WEB_SERVER_REFUSED`, reason `removed`
  API: "The site {domain} was not created: the web server (nginx) refused the
  configuration CelikPanel generated for it, so the site was never put into
  service. What had been created for it was removed again and the removal was
  confirmed: its web server configuration, its system account, its files and,
  for a PHP site, its PHP pool. nginx was reloaded with the configuration it
  had before. The server owner runs sudo nginx -t on the server. If it reports
  an error now, a file of the server's own nginx configuration is refused and
  is corrected first. If it passes, what nginx refused was in the configuration
  CelikPanel generated for this server; the line nginx printed names it and is
  shown to administrators. Then create the site again; nothing retries by
  itself."
- `domains.add.webServerRefused.removed`
  EN: "{domain} was not created: the web server (nginx) refused the
  configuration CelikPanel generated for it. What had been created for the site
  was removed again, and the removal was confirmed: its web server
  configuration, system account, files and, for a PHP site, PHP pool. nginx was
  reloaded with the configuration it had before. On the server, run {command}.
  If it reports an error, a file of the server’s own nginx configuration is
  refused; correct that first. If it passes, the refusal came from the
  configuration CelikPanel generated, and the line nginx printed names it
  (administrators see it below). Then create the site again; nothing retries by
  itself."
  TR: "{domain} oluşturulmadı: web sunucusu (nginx), CelikPanel’in bu site için
  ürettiği yapılandırmayı reddetti. Site için oluşturulanlar yeniden kaldırıldı
  ve bu kaldırma doğrulandı: web sunucusu yapılandırması, sistem hesabı,
  dosyaları ve PHP sitesiyse PHP havuzu. nginx, önceki yapılandırmasıyla
  yeniden yüklendi. Sunucuda {command} komutunu çalıştırın. Bir hata
  bildiriyorsa sunucunun kendi nginx yapılandırmasındaki bir dosya
  reddediliyordur; önce onu düzeltin. Geçiyorsa ret CelikPanel’in ürettiği
  yapılandırmadan gelmiştir ve nginx’in yazdığı satır onu adlandırır
  (yöneticiler aşağıda görür). Ardından siteyi yeniden oluşturun; hiçbir şey
  kendiliğinden yeniden denemez."
- `502 SITE_WEB_SERVER_REFUSED`, reason `cleanup_unconfirmed`
  API: "The site {domain} was not created: the web server (nginx) refused the
  configuration CelikPanel generated for it, so the site was never put into
  service. nginx was reloaded with the configuration it had before. Removing
  what had been created for the site was not confirmed, so parts of it may
  remain on the server: open Domains and, if {domain} is listed there, delete
  it, which removes its parts. The server owner runs sudo nginx -t on the
  server. If it reports an error now, a file of the server's own nginx
  configuration is refused and is corrected first. If it passes, what nginx
  refused was in the configuration CelikPanel generated for this server; the
  line nginx printed names it and is shown to administrators. Then create the
  site again; nothing retries by itself."
- `domains.add.webServerRefused.unconfirmed`
  EN: "{domain} was not created: the web server (nginx) refused the
  configuration CelikPanel generated for it. nginx was reloaded with the
  configuration it had before. Removing what had been created for the site was
  not confirmed, so parts of it may remain on the server: open Domains and, if
  {domain} is listed there, delete it, which removes its parts. On the server,
  run {command}. If it reports an error, a file of the server’s own nginx
  configuration is refused; correct that first. If it passes, the refusal came
  from the configuration CelikPanel generated, and the line nginx printed names
  it (administrators see it below). Then create the site again; nothing retries
  by itself."
  TR: "{domain} oluşturulmadı: web sunucusu (nginx), CelikPanel’in bu site için
  ürettiği yapılandırmayı reddetti. nginx, önceki yapılandırmasıyla yeniden
  yüklendi. Site için oluşturulanların kaldırıldığı doğrulanamadı; bu yüzden
  bir bölümü sunucuda kalmış olabilir: Alan Adları sayfasını açın ve {domain}
  orada listeleniyorsa silin; silme, parçalarını da kaldırır. Sunucuda
  {command} komutunu çalıştırın. Bir hata bildiriyorsa sunucunun kendi nginx
  yapılandırmasındaki bir dosya reddediliyordur; önce onu düzeltin. Geçiyorsa
  ret CelikPanel’in ürettiği yapılandırmadan gelmiştir ve nginx’in yazdığı
  satır onu adlandırır (yöneticiler aşağıda görür). Ardından siteyi yeniden
  oluşturun; hiçbir şey kendiliğinden yeniden denemez."
- `502 SITE_WEB_SERVER_REFUSED`, reason `import_removed`
  API: "The import did not start, and no file, mailbox, DNS record or database
  of the archive was imported. The site {domain} is the import's first step and
  it was not created: the web server (nginx) refused the configuration
  CelikPanel generated for it, so the site was never put into service. What had
  been created for it was removed again and the removal was confirmed: its web
  server configuration, its system account, its files and, for a PHP site, its
  PHP pool. nginx was reloaded with the configuration it had before. The server
  owner runs sudo nginx -t on the server. If it reports an error now, a file of
  the server's own nginx configuration is refused and is corrected first. If it
  passes, what nginx refused was in the configuration CelikPanel generated for
  this server; the line nginx printed names it and is shown to administrators.
  Then start the import again; nothing starts it again automatically."
- `import.webServerRefused.removed`
  EN: "The import did not start, and no file, mailbox, DNS record or database
  of the archive was imported. Its first step is the site {domain}, which was
  not created: the web server (nginx) refused the configuration CelikPanel
  generated for it. What had been created for the site was removed again, and
  the removal was confirmed: its web server configuration, system account,
  files and, for a PHP site, PHP pool. nginx was reloaded with the
  configuration it had before. On the server, run {command}. If it reports an
  error, a file of the server’s own nginx configuration is refused; correct
  that first. If it passes, the refusal came from the configuration CelikPanel
  generated, and the line nginx printed names it (administrators see it below).
  Then start the import again; nothing starts it again automatically."
  TR: "İçe aktarma başlamadı ve arşivden hiçbir dosya, posta kutusu, DNS kaydı
  ya da veritabanı içe aktarılmadı. İlk adımı {domain} sitesidir ve bu site
  oluşturulmadı: web sunucusu (nginx), CelikPanel’in bu site için ürettiği
  yapılandırmayı reddetti. Site için oluşturulanlar yeniden kaldırıldı ve bu
  kaldırma doğrulandı: web sunucusu yapılandırması, sistem hesabı, dosyaları ve
  PHP sitesiyse PHP havuzu. nginx, önceki yapılandırmasıyla yeniden yüklendi.
  Sunucuda {command} komutunu çalıştırın. Bir hata bildiriyorsa sunucunun kendi
  nginx yapılandırmasındaki bir dosya reddediliyordur; önce onu düzeltin.
  Geçiyorsa ret CelikPanel’in ürettiği yapılandırmadan gelmiştir ve nginx’in
  yazdığı satır onu adlandırır (yöneticiler aşağıda görür). Ardından içe
  aktarmayı yeniden başlatın; hiçbir şey onu kendiliğinden yeniden başlatmaz."
- `502 SITE_WEB_SERVER_REFUSED`, reason `import_cleanup_unconfirmed`
  API: "The import did not start, and no file, mailbox, DNS record or database
  of the archive was imported. The site {domain} is the import's first step and
  it was not created: the web server (nginx) refused the configuration
  CelikPanel generated for it, so the site was never put into service. nginx
  was reloaded with the configuration it had before. Removing what had been
  created for the site was not confirmed, so parts of it may remain on the
  server: open Domains and, if {domain} is listed there, delete it, which
  removes its parts. The server owner runs sudo nginx -t on the server. If it
  reports an error now, a file of the server's own nginx configuration is
  refused and is corrected first. If it passes, what nginx refused was in the
  configuration CelikPanel generated for this server; the line nginx printed
  names it and is shown to administrators. Then start the import again; nothing
  starts it again automatically."
- `import.webServerRefused.unconfirmed`
  EN: "The import did not start, and no file, mailbox, DNS record or database
  of the archive was imported. Its first step is the site {domain}, which was
  not created: the web server (nginx) refused the configuration CelikPanel
  generated for it. nginx was reloaded with the configuration it had before.
  Removing what had been created for the site was not confirmed, so parts of it
  may remain on the server: open Domains and, if {domain} is listed there,
  delete it, which removes its parts. On the server, run {command}. If it
  reports an error, a file of the server’s own nginx configuration is refused;
  correct that first. If it passes, the refusal came from the configuration
  CelikPanel generated, and the line nginx printed names it (administrators see
  it below). Then start the import again; nothing starts it again
  automatically."
  TR: "İçe aktarma başlamadı ve arşivden hiçbir dosya, posta kutusu, DNS kaydı
  ya da veritabanı içe aktarılmadı. İlk adımı {domain} sitesidir ve bu site
  oluşturulmadı: web sunucusu (nginx), CelikPanel’in bu site için ürettiği
  yapılandırmayı reddetti. nginx, önceki yapılandırmasıyla yeniden yüklendi.
  Site için oluşturulanların kaldırıldığı doğrulanamadı; bu yüzden bir bölümü
  sunucuda kalmış olabilir: Alan Adları sayfasını açın ve {domain} orada
  listeleniyorsa silin; silme, parçalarını da kaldırır. Sunucuda {command}
  komutunu çalıştırın. Bir hata bildiriyorsa sunucunun kendi nginx
  yapılandırmasındaki bir dosya reddediliyordur; önce onu düzeltin. Geçiyorsa
  ret CelikPanel’in ürettiği yapılandırmadan gelmiştir ve nginx’in yazdığı
  satır onu adlandırır (yöneticiler aşağıda görür). Ardından içe aktarmayı
  yeniden başlatın; hiçbir şey onu kendiliğinden yeniden başlatmaz."

**A PHP version the server does not run (`POST /api/v1/domains/create`).**

`vars`: `version`, `installed`. Refused before anything is created. No screen
sends a PHP version with a new site, so this sentence reaches an API client
only and has no catalogue entry.

- `409 PHP_VERSION_NOT_INSTALLED`
  API: "Nothing was created: PHP {version} is not installed on this server.
  Installed: {installed}. Choose one of these versions and create the site
  again; another version can be used only after it is installed on this server
  (Components)."

**A reload of a service that is not running (`POST /api/v1/service/action`).**

No new sentence: `409 SERVICE_ACTION_FAILED`, reason `not_running`, and
`err.SERVICE_ACTION_FAILED.not_running`, as recorded in the entry of
2026-10-11, are now the answer for every unit that is `inactive` or `failed`
when a reload is asked (nginx, MariaDB, PHP-FPM, PostgreSQL and its wrapper),
not only for Postfix and Dovecot. `vars.detail` is what was read, for example
"nginx.service is inactive (dead); nothing was reloaded".

**A Stop that succeeded and left the unit marked as failed (`POST /api/v1/service/action`).**

The answer is the success it always was, with `note`: `code`, `reason`, `error`
and `vars` (`unit`, `failed_unit`, `result`, `command`, and `detail` when the
service's own check prints a line now). `command` is `sudo systemctl
reset-failed <failed_unit>`; CelikPanel does not run it.

- `200`, `note.code` `SERVICE_ACTION_NOTE`, `note.reason` `unit_marked_failed`
  API: "The service was stopped and is not running. systemd now shows its unit
  as failed, which it was not before the stop. That mark is systemd's own
  record of how the unit's stop went (with the result exit-code: a command of
  the unit exited with an error), and CelikPanel leaves it as it is. Start can
  be used from this state. To clear the mark without starting the service, the
  server owner runs the command shown."
- `services.action.note.unit_marked_failed`
  EN: "{unit} was stopped and is not running. systemd now shows {failed_unit}
  as failed (result: {result}), which it was not before the stop. That mark is
  systemd’s own record of how the unit’s stop went (with the result exit-code,
  a command of the unit exited with an error), and CelikPanel leaves it as it
  is. Start can be used from this state. To clear the mark without starting,
  run {command} on the server."
  TR: "{unit} durduruldu ve çalışmıyor. systemd şimdi {failed_unit} birimini
  failed (sonuç: {result}) olarak gösteriyor; durdurmadan önce öyle değildi. Bu
  işaret, systemd’nin birimin durdurulmasının nasıl geçtiğine dair kendi
  kaydıdır (sonuç exit-code ise birimin bir komutu hatayla çıkmıştır) ve
  CelikPanel onu olduğu gibi bırakır. Bu durumdan Başlat kullanılabilir.
  İşareti başlatmadan temizlemek için sunucuda {command} komutunu çalıştırın."
- `200`, `note.code` `SERVICE_ACTION_NOTE`, `note.reason` `unit_marked_failed_config`
  API: "The service was stopped and is not running. systemd now shows its unit
  as failed, which it was not before the stop. That mark is systemd's own
  record of how the unit's stop went (with the result exit-code: a command of
  the unit exited with an error), and CelikPanel leaves it as it is. The
  service's own check refuses its configuration at present, and the unit's stop
  command reads the same file; the service will not start until that is
  corrected. Start can be used from this state. To clear the mark without
  starting the service, the server owner runs the command shown."
- `services.action.note.unit_marked_failed_config`
  EN: "{unit} was stopped and is not running. systemd now shows {failed_unit}
  as failed (result: {result}), which it was not before the stop. That mark is
  systemd’s own record of how the unit’s stop went, and CelikPanel leaves it as
  it is. {unit} refuses its own configuration at present (its line is below),
  and the unit’s stop command reads the same file; it will not start until that
  is corrected. To clear the mark without starting, run {command} on the
  server."
  TR: "{unit} durduruldu ve çalışmıyor. systemd şimdi {failed_unit} birimini
  failed (sonuç: {result}) olarak gösteriyor; durdurmadan önce öyle değildi. Bu
  işaret, systemd’nin birimin durdurulmasının nasıl geçtiğine dair kendi
  kaydıdır ve CelikPanel onu olduğu gibi bırakır. {unit} şu an kendi
  yapılandırmasını reddediyor (satırı aşağıda) ve birimin durdurma komutu da
  aynı dosyayı okur; bu düzeltilene dek başlamaz. İşareti başlatmadan
  temizlemek için sunucuda {command} komutunu çalıştırın."

**A cPanel import that left archive entries out (`POST /api/v1/import/cpanel/apply`).**

An entry the archive names with an absolute path is a step of its own,
`member:<name>`, at most 20 of them, then one step `members:<n>` for the n that
are not listed. When nothing else is missing the domain is marked as finished.
The files step's own line also says how much of the archive is outside the site
folder, in the server's English: "2 files, 59 bytes. 5 other entries of the
archive are outside the site folder (homedir/public_html) and are not copied by
this step: homedir/mail (2), homedir/etc (1), mysql (1), homedir (1). The
databases, mailboxes, forwarders and DNS records are read from their own
entries by their own steps; mailbox contents and the other folders of the home
directory are not imported". A files step that is refused whole names the
entry: "unsupported cpmove site entry type:
cpmove-user/homedir/public_html/uploads is a symbolic link".

- step `member:<name>`, `detail`
  API: "not imported: the archive names this entry with an absolute path, and
  an import writes only below the site's own folder; nothing was written for
  it"
- `import.detail.absoluteMember`
  EN: "Not imported: the archive names this entry with an absolute path, and an
  import writes only inside the site’s own folder. Nothing was written for it."
  TR: "İçe aktarılmadı: arşiv bu girdiyi mutlak bir yolla adlandırıyor; içe
  aktarma yalnızca sitenin kendi klasörünün içine yazar. Bu girdi için hiçbir
  şey yazılmadı."
- `200`, `status: partial`, `domain_status: active`, `message`
  API: "The import ended and every part that was chosen was imported; {domain}
  is in service. Imported: {imported}. Not imported: {not imported}. These
  entries of the archive were refused by their names, and nothing was written
  for them; the reason of each is in its step below. If one of them is a file
  the site needs, add it with the file manager of {domain}. Importing the
  archive again refuses the same entries; nothing continues by itself."
- `import.partial.entriesBody`
  EN: "The import has ended. Everything you chose was imported, and {domain} is
  in service. The archive entries listed as not imported were refused by their
  names; nothing was written for them."
  TR: "İçe aktarma sona erdi. Seçtiğiniz her şey içe aktarıldı ve {domain}
  yayında. İçe aktarılmadı diye listelenen arşiv girdileri adları yüzünden
  reddedildi; onlar için hiçbir şey yazılmadı."
- `import.partial.entriesNext`
  EN: "Nothing more is needed for {domain}. If one of these entries is a file
  the site needs, add it with the site’s file manager. Importing the archive
  again refuses the same entries."
  TR: "{domain} için başka bir şey gerekmiyor. Bu girdilerden biri sitenin
  ihtiyaç duyduğu bir dosyaysa onu sitenin dosya yöneticisiyle ekleyin. Arşivi
  yeniden içe aktarmak aynı girdileri yine reddeder."
- `import.part.member`
  EN: "Archive entry {name}"
  TR: "Arşiv girdisi {name}"
- `import.part.moreMembers`
  EN: "{name} more archive entries"
  TR: "{name} arşiv girdisi daha"

**The update card, when the offered version was already tried here (`GET /api/v1/panel/update/check`, `previous_attempt`).**

Shown above the Start button, in this order: the heading, what happened and
what the server runs now, the recorded cause
(`panelUpdate.previousAttempt.cause`, unchanged) or that none was recorded, and
what starting it again does. An attempt that failed without a recorded return
keeps its heading and sentence of 2026-10-01 and now also says when no cause
was recorded. The Start button is never disabled by this notice and the version
is never hidden.

- `panelUpdate.previousAttempt.rolledBackTitle`
  EN: "This version was already tried on this server and rolled back"
  TR: "Bu sürüm bu sunucuda daha önce denendi ve geri alındı"
- `panelUpdate.previousAttempt.recovered`
  EN: "{version} was started here on {time}. The update did not complete, and
  the server was returned to {current}, which it runs now."
  TR: "{version} burada {time} tarihinde başlatıldı. Güncelleme tamamlanmadı ve
  sunucu {current} sürümüne döndürüldü; şu an onu çalıştırıyor."
- `panelUpdate.previousAttempt.noCause`
  EN: "The server recorded no more specific cause for that attempt."
  TR: "Sunucu o deneme için daha belirli bir neden kaydetmedi."
- `panelUpdate.previousAttempt.again`
  EN: "Starting it again runs the same update. If the cause was on this server
  and has been corrected, the result can differ; otherwise expect the same one.
  A corrected version, when it is published, is offered here as a newer
  version. The button below still starts {version}."
  TR: "Yeniden başlatmak aynı güncellemeyi çalıştırır. Neden bu sunucudaysa ve
  giderildiyse sonuç değişebilir; değilse aynı sonucu bekleyin. Düzeltilmiş bir
  sürüm yayımlandığında burada daha yeni bir sürüm olarak sunulur. Aşağıdaki
  düğme {version} sürümünü yine başlatır."

**Where each is drawn.** A refused site: the Add Domain dialog and the import
page (`ErrorBanner`), where it stays; nginx's line is drawn under the sentence,
in the face used for what a program printed. The note of a Stop: the notice of
a component's page and of the components list (`ServiceActionNotice`), on the
attention surface with `role="status"`, never on the failure surface; the
service's line and the command are set apart as in the other outcomes. The
import: the result's two lists and its steps (`ImportPage`). The update card:
`PanelUpdateCard`.

**Limits.** The Add Domain dialog creates a static site and never sends a PHP
version, so in the browser a refused site is reached through the import, or
through a mocked answer in the browser record. The same refusal during a change
of hosting type or a certificate change still answers its earlier error. The
files step's line about entries outside the site folder is the server's
English. Inspected in a real Chrome against the loopback mock; not on a real
Panel.

### After the set4 native measurement: a Stop is answered when the service has stopped and says what was read of its unit, the update card names the time it shows, an import does not list what it did not import (2026-10-09)

Source state with component tests, a real Chrome against the loopback mock, and
a native measurement of the first item on disposable guests (Ubuntu 24.04 and
Debian 13; evidence `deploy/e2e/release-recovery/evidence/set4b-20261009/`).
Nothing was observed on an installed server. 2026-10-09 is the calendar date of
this entry; the dates 2026-10-10 to 2026-10-12 in the headings above it are
labels of rounds. What was measured and what changed is in the resilience
contract entry of the same date. This entry keeps the sentences.

**The rule the texts follow.** A Stop is answered as stopped when the service's
own process is seen to be gone, not before. What the answer says about the unit
is what systemd showed once the unit had settled; when that was not read, the
answer says that it was not read, and claims neither a mark nor that there is
none. A time on the screen is named as what it is. A part of an import that was
not imported is not listed as imported, whether it failed, was not chosen, was
left to the owner's provider, or the archive holds nothing of it.

**Replaced.** The sentence of `panelUpdate.previousAttempt.recovered` recorded
in the entry of 2026-10-12 ("{version} was started here on {time}. ...") is no
longer shown: `{time}` is when the attempt ended, and the sentence below says
so. An import's `imported` list no longer names a part whose step imported
nothing. A Stop of Postfix on Ubuntu 24.04 with a main.cf that Postfix refuses
used to answer without the `note` of 2026-10-12; it now carries it.

**A Stop whose unit's own stop was not read (`POST /api/v1/service/action`).**

The notes of 2026-10-12 (`unit_marked_failed`, `unit_marked_failed_config`) are
unchanged in their words. They are now given from a reading taken after the
unit has settled: while systemd shows the unit between two states
(`deactivating`), the Agent reads it again, at most 30 readings 500 ms apart
for all the units of one stop together (about 15 seconds), and sends nothing
but `systemctl show` meanwhile. When that wait ends with the unit still between
two states, or when the unit cannot be read after the stop although it was read
before it, the success carries a note of its own: `code` `SERVICE_ACTION_NOTE`,
`reason` `unit_not_settled` or `unit_state_not_read`, `vars`: `unit`,
`pending_unit`, `command` (`systemctl status <pending_unit>`, which only shows
the unit; CelikPanel does not run it) and, for `unit_not_settled`, `state` (the
last state read, for example `deactivating`). Neither note says that the unit
is marked as failed, and neither says that it is not.

- `200`, `note.code` `SERVICE_ACTION_NOTE`, `note.reason` `unit_not_settled`
  API: "The service was stopped and is not running. systemd had not finished
  stopping its unit when CelikPanel stopped waiting for it: the unit was still
  between two states, so how its stop ended was not read, and it may end marked
  as failed. The server owner runs the command shown to see the unit as systemd
  shows it now. CelikPanel sends nothing more to the unit and does not look
  again by itself."
- `services.action.note.unit_not_settled`
  EN: "{unit} was stopped and is not running. systemd had not finished stopping
  {pending_unit} when CelikPanel stopped waiting for it (its state was still
  {state}), so how that stop ended was not read; the unit may end marked as
  failed. To see it as systemd shows it now, run {command} on the server.
  Nothing more is sent to the unit, and nothing looks again by itself."
  TR: "{unit} durduruldu ve çalışmıyor. CelikPanel beklemeyi bıraktığında
  systemd {pending_unit} birimini durdurmayı bitirmemişti (durumu hâlâ {state}
  idi); bu yüzden durdurmanın nasıl bittiği okunmadı ve birim failed olarak
  işaretlenmiş olabilir. systemd’nin şu an ne gösterdiğini görmek için sunucuda
  {command} komutunu çalıştırın. Birime başka bir şey gönderilmez ve hiçbir şey
  kendiliğinden yeniden bakmaz."
- `200`, `note.code` `SERVICE_ACTION_NOTE`, `note.reason` `unit_state_not_read`
  API: "The service was stopped and is not running. The state of its unit could
  not be read from systemd after the stop, so whether the unit ended marked as
  failed is not known. The server owner runs the command shown to see the unit
  as systemd shows it now. CelikPanel sends nothing more to the unit and does
  not look again by itself."
- `services.action.note.unit_state_not_read`
  EN: "{unit} was stopped and is not running. The state of {pending_unit} could
  not be read from systemd after the stop, so it is not known whether the unit
  ended marked as failed. To see it as systemd shows it now, run {command} on
  the server. Nothing more is sent to the unit, and nothing looks again by
  itself."
  TR: "{unit} durduruldu ve çalışmıyor. Durdurmadan sonra {pending_unit}
  biriminin durumu systemd’den okunamadı; bu yüzden birimin failed olarak
  işaretlenip işaretlenmediği bilinmiyor. systemd’nin şu an ne gösterdiğini
  görmek için sunucuda {command} komutunu çalıştırın. Birime başka bir şey
  gönderilmez ve hiçbir şey kendiliğinden yeniden bakmaz."

**The update card's sentence for an attempt that was returned (`GET
/api/v1/panel/update/check`, `previous_attempt`).**

`{time}` is `previous_attempt.finished_at`, the one time the answer carries:
the moment the end of the attempt was recorded. The server records no start
time for an attempt, so the sentence names none. The heading, the cause line
and the sentence about starting again are those of 2026-10-12.

- `panelUpdate.previousAttempt.recovered`
  EN: "{version} was started here, and that attempt ended on {time}. The update
  did not complete, and the server was returned to {current}, which it runs
  now."
  TR: "{version} burada başlatıldı ve o deneme {time} tarihinde sona erdi.
  Güncelleme tamamlanmadı ve sunucu {current} sürümüne döndürüldü; şu an onu
  çalıştırıyor."

**A cPanel import: a part that was not imported and did not fail (`POST
/api/v1/import/cpanel/apply`).**

A step that ended without an error and imported nothing keeps `ok: true` and
carries `state`: `left_to_owner` (the DNS of a server whose DNS is the owner's
external provider: the records stay there), `not_chosen` (the archive's DNS
records were not chosen; the panel's own records for the domain were still
created or published), `none_in_archive` (the part was chosen and the archive
holds nothing of it for this domain: no forwarder, no mailbox, no zone, no file
in the site folder), `none_imported` (the part was chosen, the archive holds
some of it and none came in; each one is on its own step). The answer has a
third list, `left_out`, beside `imported` and `not_imported`, and a part is in
exactly one of the three. Such a step never makes an import `partial`. The
`detail` of each step is unchanged and is the server's English ("external DNS
ownership preserved; verify provider records before publishing the site", "0
forwarders", "panel DNS template created; archive DNS import was not
selected"). An import that asked for no DNS on a server in external DNS mode
used to answer `imported: [domain, files, dns, ...]`; it answers `imported:
[domain, files, ...]`, `left_out: [dns]` (with `forwarders` in `left_out` when
mail was chosen and the archive holds no forwarder).

On the page the step keeps its place in the list of steps with its own line,
under a neutral mark that is neither the mark of an imported step nor that of a
failed one; a screen reader is given the words below after the step's name. The
part is in neither list of a partial result's summary.

- `import.step.nothing`
  EN: "Nothing imported, nothing failed"
  TR: "İçe aktarılan yok, hata da yok"

**Where each is drawn.** The two notes: the notice of a component's page and of
the components list (`ServiceActionNotice`), on the attention surface with
`role="status"`, never on the failure surface, the command set apart. The
update card: `PanelUpdateCard`. The import: the result's lists and its steps
(`ImportPage`).

**Limits.** No measurement made a unit stay between two states for the whole
wait, and none made a unit unreadable: the two new notes are covered by
component tests and by a real Chrome against the loopback mock, not by a real
server. The page has no list of the parts that were left out; they are among
the steps. A step's line is the server's English. The sentences of an attempt
that failed without a return or that stopped before changing anything
(`panelUpdate.previousAttempt.failed`, `.stopped`) carry the same time as
"tried on {time}" and are unchanged. Measured on a guest with the corrected
source: the note of a Stop of Postfix on Ubuntu 24.04 and on Debian 13, four
Stops out of four on each, and one import's lists on each (`left_out: [dns]`);
the states `not_chosen`, `none_in_archive` and `none_imported`, the two new
notes and every screen were not.

### A value read from postconf is one line: Postfix's own warning is never taken as a value, and a setting that cannot be read stops the change before it starts (2026-10-09)

Source state with component tests and one native reading of the real postconf
against a private configuration directory (Postfix 3.10.13 on the Debian 13
development guest; evidence
`deploy/e2e/release-recovery/evidence/set4c-20261009/`). No mail TLS change, no
certificate and no rollback was run on a server or a guest for it. Nothing was
observed on an installed server. What was read and what changed is in the
resilience contract entry of the same date and title. This entry keeps the one
sentence.

**The rule the text follows.** A setting whose value the Agent could not read
as one value is unknown. It is not guessed, not written back, and not compared.
The answer names the setting and the reading that was sent, says what the
server owner runs on the server, and says that nothing retries by itself. It
does not repeat what postconf printed.

**A Postfix setting that could not be read (the Agent's reason, in the server's
English).**

It is the cause of three answers, each of which adds what it did or did not
change: the mail TLS change that stops at its snapshot ("mail TLS snapshot:
nothing was changed: ..."), the read-back after a mail TLS change or before a
mail certificate publication ("read back postconf {setting}: the configuration
was not verified: ..."; on the certificate path the owner still gets that
path's own sentence, "mail certificate publication paused: ..."), and the alias
database repair of the mail installation. They are returned to the Panel as the
Agent's reason for the operation that failed; which screen shows that reason,
and how much of it, was not examined. `{command}` is `postconf -h {setting}` or
`postconf -x -h {setting}`.

- `postconfUnreadError`
  API: "the value of the Postfix setting {setting} is not known: `{command}`
  did not print exactly one value line besides its own messages. The server
  owner runs `postconf -n` and `postfix check` on the server; they name the
  line of /etc/postfix/main.cf that Postfix objects to. After it is corrected
  the same operation can be started again; nothing retries by itself"

**Limits.** With an ordinary warning of postconf's (a line with a comment after
other text, an unused parameter, a missing master.cf) this reason does not
appear at all: the value is read and the operation goes on, which is the
change. The reason appears only when the answer is not one value line besides
postconf's own messages, which no measurement produced; it is covered by
component tests. The path is always given as `/etc/postfix/main.cf`; a server
whose Postfix reads another directory is told the right commands and the usual
path. There is no Turkish sentence: it is the Agent's reason, not a screen's.
No screen was changed.

### Observed by the owner on installed servers after the alpha.82 update (2026-10-10)

Observations, not changes. After the owner updated both installed servers
(one Ubuntu 24.04, one Debian 13) to v0.1.0-alpha.82 from the panel's own
update screen on 2026-10-10, the owner reported the four things below from the
owner's own screens. No assistant looked at those servers; nothing here is
fixed in v0.1.0-alpha.82, and no text or screen was changed for this entry.
Each is set against the rule it bears on: D-024 (the current reason, who must
act, the next action and how work resumes come before long lists; verified
failure, unmet prerequisite and unknown result are kept apart) and the
known-state rule (a screen says what was verified; an unknown state does not
replace a mounted page and is not drawn before the quiet time has passed).
They are listed for the next release in the roadmap and in the resilience
contract entry of the same date.

1. **The licence page during the Panel's restart (owner-reported, Ubuntu
   server).** The update was started from the v0.1.0-alpha.81 interface. During
   the Panel's restart the browser showed the full-screen "License status could
   not be checked" page with the "Update and recovery status" box, and then
   recovered by itself. On the Debian server, started the same way, it did not
   appear (a matter of timing). Bears on the known-state rule: the alpha.81
   interface replaces the page on an unknown access state. The seventh native
   record reproduced this screen in the lab with the alpha.81 interface for
   about 78 s and did not see it with the alpha.82 interface, where a hold
   layer kept the page mounted. Not changed in this release.
2. **The update notice against the card (owner-reported, Debian server).** On
   Settings, updates, after the update, the card showed v0.1.0-alpha.82 as
   installed while a notice in the corner still said "The update is being
   applied; the panel may be unavailable briefly" and that updates were
   locked, about two minutes after the start (T+02:03). The two did not agree.
   Bears on D-024 and the known-state rule: a terminal result and an in-progress
   notice disagree, so the screen does not tell the owner whether the update
   finished. Not changed in this release.
3. **The first-load screen (owner-reported; measured in the seventh record).**
   A cold full load of `/setup` shows for a moment a full-page "Checking panel
   access" screen with "Checking..." and "Reload CelikPanel" before the page
   renders. Bears on the known-state rule: nothing should be drawn until the
   quiet time has passed or a read answered without confirming access. The
   seventh record, cell 5, measured it on `/setup`, `/` and
   `/settings?section=updates` in a real Chrome against a real Panel on the
   published code: the `RecoveryAccess` gate painted it on every one of 18
   loads before any session read answered, for about 80 to 100 ms on a fast
   link and about 1.7 s throttled to 2 Mbit/s and 300 ms. `RecoveryAccess` is a
   gate not yet converted. Not measured: Ubuntu, a headful browser, a phone
   viewport, Turkish, the HTTP cache enabled. Not changed in this release.
4. **The setup page's stopped/in-progress contradiction (owner-reported,
   Debian server).** The setup wizard page says "This operation stopped ... A
   required check needs attention" at the top while the last step reads
   "Verify the prepared server - In progress"; the reason is under the
   collapsed "Checks and how to continue" and "Technical details". Bears on
   D-024: the reason and who acts come before the list of steps, and a stopped
   operation is not also shown as in progress. The same in v0.1.0-alpha.81.
   Not changed in this release.

### The setup page's final check and the update notice say what is known (2026-10-10)

Source state with component tests and a real Chrome against the loopback mock
(`web/tools/browser-inspect`, scenarios `finalcheck` and `updatephase`). Nothing
was observed on an installed server for this entry. Component-tested and mock
browser; not measured on a real system. It answers the second and fourth
observations of the owner's entry above; the first and third are another change.
The setup flow, its routing and its prerequisites (D-021,
[server setup plan](SERVER-SETUP-PLAN.md)) are unchanged: only what the page
says and the typed state it reads changed.

**What the owner's setup page showed, read from the code.** A run whose plan is
reopened with "Edit plan" while its final check waits
(`POST /api/v1/setup/revise`, `cmd/panel/server_setup_revise.go`) is recorded
as `failed` with the code `server_setup_plan_revised`, keeping its phase
`verification` and its last checks. The page reads the latest run when it
holds no marker of its own, so it showed that record as a failure: the failure
heading, the generic "A required check needs attention" (the code had no
sentence) and the final step "In progress" (the step list called the final
step in progress whenever the phase was `verification` and the run was not
waiting). The check the run waited for was the mail identity check
(`server_setup_readiness.go`), whose general help was folded under "Checks and
how to continue". Which of the identity's conditions failed on the owner's
server was not read; the owner reports the reverse DNS.

**The rule the texts follow.** The reason, who acts and the next action stand
above the step list and are not folded. A run stopped by reopening its plan is
neither a failure nor in progress. A final check says whether it waits for the
owner (a typed reason), for another requirement, or could not be read. A step
that failed is "Failed"; a step a stopped run never reached is "Not started".
The update notice and the update card say what the last read of the followed
update established: being applied, installed and being verified, or not known.

**The mail identity check's typed reason (`GET /api/v1/setup`,
`GET /api/v1/setup/operation`).** A check in the state `action_required` with
the id `mail_identity` carries, additively, `reason` and `vars`: the first
unmet condition in the order the check reads them, and the values it names.
`server_address_not_public` (`ip` when one was detected),
`mail_name_differs` (`hostname`, `ip`, `current` when Postfix's own name is a
plain DNS name), `reverse_dns_mismatch` (`hostname`, `ip`, `ptr` when a plain
DNS name was found), `forward_dns_mismatch` (`hostname`, `ip`), and, after a
second reading of this change, `mail_name_not_canonical` (`name` when the
plan's mail host name is a plain DNS name) for a plan whose mail host name is
not a full host name. A ready check carries neither, and neither does a check
the Agent could not answer; a record written before them keeps its generic
sentence. State and code are unchanged, except for the lookup that got no
answer below.

**A reverse DNS lookup that got no answer is unknown, not missing (second
reading of this change, 2026-10-10).** Before, when both public resolvers
gave no answer the Agent dropped the error (`cmd/agent/mail_health_rpc.go`,
`mail_health_dns.go`): the PTR stayed empty, the Panel reported
`reverse_dns_mismatch` and the page said that no PTR existed. The Agent's health
answer now carries, additively, `reverse_dns_lookup` (`looked_up` or `failed`)
and, when it failed, `reverse_dns_lookup_error` (`timeout`, `no_resolver`,
`refused` or `other`; the resolver's own text is not passed on). A name the
resolver says does not exist (NXDOMAIN) is an answer, both for the PTR and for
the host name's address, so a verified absence stays a verified absence. When
the lookup failed and the earlier conditions (canonical name, public address,
mail name) hold, the check is `unknown` with code `mail_identity_unavailable`
and the reason `reverse_dns_unknown` (`ip`, `error`); the page says the sentence
below and the final step reads "Could not be checked", not "Waiting for you". An
Agent from before this change sends no lookup field, so its empty PTR is still
reported as `reverse_dns_mismatch`; the sentence for that reason no longer
claims a result ("could be confirmed"). A failure of the forward lookup after a
matching PTR is reported the same way, as the reverse DNS not being looked up;
the two lookups are not told apart. An undetected address is worded as
undetected (`addressMissing`).

- `setup.check.mailIdentity.reverseDNS`
  EN: "The reverse DNS (PTR) name of this server’s address {ip} is {ptr}; mail
  servers expect {hostname}. You set this at your server provider, not in
  CelikPanel: in the provider’s control panel, or by asking its support to set
  the reverse DNS of {ip} to {hostname}."
- `setup.check.mailIdentity.reverseDNSMissing`
  EN: "No reverse DNS (PTR) name could be confirmed for {ip}; mail servers
  expect {hostname}. You set this at your server provider, ..." (before: "No
  reverse DNS (PTR) name was found for this server’s address {ip}; ...").
- `setup.check.mailIdentity.reverseDNSUnknown` (new) EN: "The reverse DNS of
  {ip} could not be looked up just now; this does not show whether it is set.
  Check requirements again."
- `setup.check.mailIdentity.forwardDNS` EN: "The reverse DNS of {ip} names
  {hostname}, but {hostname} does not lead back to {ip}. At the place where you
  manage the DNS of {hostname}, set its A record to {ip}, then check
  requirements again."
- `setup.check.mailIdentity.mailName` / `.mailNameUnread` EN: "The mail service
  on this server uses the name {current}, not {hostname}. Review the plan,
  correct the mail host name there, and start setup again." (the configuration
  key "Postfix myhostname" is no longer named).
- `setup.check.mailIdentity.address` / `.addressMissing` EN: "... so its mail
  identity cannot be confirmed. Ask your server provider for a public IPv4
  address that reaches this server, then check requirements again."
- `setup.check.mailIdentity.notCanonical` (new) EN: "The mail host name {name}
  in the plan is not a full host name (like mail.example.com). Review the plan,
  correct it, and start setup again." (`.notCanonicalUnread` without the name).
- `setup.check.notRead`
  EN: "{check}: could not be checked just now, so whether it is met is not
  known. This does not mean the requirement is unmet." (before: "... does not
  mean anything is missing or stopped.")

**A run stopped by reopening its plan.**

- `setup.guide.revisedTitle` EN: "Setup stopped: its plan was reopened"
- `setup.guide.revised` EN: "This setup run stopped because its plan was
  reopened for editing. That is not a failure: nothing was undone, and the
  components already installed stay as they are. Nothing continues by itself."
- `setup.guide.revisedChecks` EN: "When it stopped, its final check was still
  waiting for this:" followed by one line per open check.
- `setup.guide.revisedNext` EN: "Next: review the plan and start it again. Its
  final check then runs again." The button beside it is the existing "Review a
  revised plan". "Technical details" keeps the server's line only.

**A final check that waits.** `setup.guide.verificationWaiting` EN: "Every
installation step has finished. Setup is waiting at its final check for this:",
the open checks, their general help (no longer folded), then
`setup.guide.verificationResume` EN: "Setup checks again by itself and finishes
when every check passes. To check now, use Check requirements again." The
runner reads the checks again every 20 seconds while the run waits.

**The step's state word.** `setup.stepState.waitingOwner` "Waiting for you",
`setup.verifyWaiting` "Waiting for requirements" (unchanged),
`setup.stepState.unknown` "Could not be checked", `setup.stepState.failed`
"Failed", `setup.stepState.stopped` "Stopped", `setup.stepState.notStarted`
"Not started". When several checks are open, "Waiting for you" is used if any
of them has a typed reason that asks the owner to act (`action_required`);
every open check is still listed above the steps. The Turkish texts are in the
Turkish edition; since the second reading, the new Turkish texts of the final
check say "kontrol", as its button "Gereksinimleri tekrar kontrol et" does
(`setup.stepState.unknown` TR "Kontrol edilemedi").

**The update notice and the card (`GET /api/v1/panel/update/status`).** The
Agent's record stays `running` after the new Panel has started, until the
updater has exited and its final proof has passed
(`cmd/agent/system_update_worker_linux.go`). The notice said
`panelUpdate.running` for every running read and as its placeholder before any
read (`SystemUpdateOperation.tsx`), while the card read the version the
answering Panel runs (`/api/v1/panel/version`): the two disagreed in that
window. The status answer now carries, additively, `phase: "verifying"` when
the record is running and the Panel answering has the same version and commit
as the update's target (the archive digest and sequence are not compared).

- `panelUpdate.tracking.verifyingTitle` EN: "Update installed, being verified"
- `panelUpdate.tracking.verifying` EN: "{version} is installed and this panel is
  running it. The update is being verified and is not finished yet; this notice
  follows it by itself. You do not need to do anything." (the last sentence
  added at the second reading; likewise at the end of
  `panelUpdate.card.verifying`, and "Do not start another update." at the end
  of `panelUpdate.card.unknown`)
- `panelUpdate.tracking.unknown` EN: "The state of this update could not be read
  just now, so whether it is still running or has finished is not known. This
  notice reads it again by itself; do not start another update." The reason of
  the failed read (connection, restart) is the line under it.
- `panelUpdate.tracking.reading` EN: "Reading the state of this update from the
  server…" (before the first read; it replaces "being applied" there).
- The card: `panelUpdate.card.installedVerifying` "installed, being verified"
  beside the current version, and `panelUpdate.card.verifying`,
  `.applying`, `.reading`, `.unknown` as a status line. A finished record
  leaves no notice and no line (unchanged: the page reloads once).
- `panelUpdate.lastRead` EN: "Last read". The update dialog's time was the
  browser's local time labelled "UTC"; it is now the local time with its zone
  in the interface language (for example "6:52:56 PM GMT+3").

**Limits.** Component tests (`web/tests/setup-final-check-mounted.test.mjs`,
`web/tests/update-tracking-mounted.test.mjs`,
`cmd/panel/known_state_gates_test.go`) and a real Chrome against the loopback
mock, desktop and phone, English and Turkish. Not measured: a real server
whose reverse DNS is wrong (the typed reason has not been read from a real
Agent), the owner's own record, a real update's verifying window, a phone
layout in which the corner notice covers the card's line (it did in the mock;
unchanged). The notice is drawn by the interface the tab loaded: an update
started from a tab that still runs the previous release ignores `phase` and
keeps the old sentence, so the new text first applies to an update started from
a page loaded after this change. The reverse-DNS gap recorded here first is
closed in the code by the second reading (a lookup that got no answer is
reported as unknown, with its class): component-tested
(`cmd/agent/mail_health_dns_test.go`, `cmd/panel/known_state_gates_test.go`,
the mounted test) and mock browser; not measured on a real system, and not
read from a real Agent whose resolvers fail.

### First page load without an unanswered access page, and the hold layer names the cause it read (2026-10-10)

Source state with component tests and a browser run against the loopback mock;
no guest, no installed server. Component-tested and mock browser; not measured
on a real system. It answers two findings of the seventh native
record (`deploy/e2e/release-recovery/evidence/set7-20261010/`): cell 5 (the
owner's third observation in the entry above) and the observation of cell 1
(its words only; the alpha.81 interface that replaced the page is not
changed). The mechanism
and the contract items are in the
[resilience contract](RESILIENCE-CONTRACT.md) entry of the same date and title.

**What changes on screen.**

- *A cold full page load, while the session, readiness or first license read
  has not answered:* only the empty page background for the first 1.5 s (the
  same quiet time as the hold layer): no title, no sentence, no button, no
  spinner of its own. A read that answers in that time leaves nothing behind;
  a read that answers without confirming access (no session, the Panel
  starting, a read that failed) replaces the background at once, with the
  page it always had.
- *The same reads still unanswered after 1.5 s* (nothing has failed):
  `recovery.checkingTitle`, EN "Checking panel access" · TR "Panel erişimi
  kontrol ediliyor"; new `recovery.waitingHelp`, EN "The Panel has not
  answered yet. CelikPanel opens as soon as it does; you do not need to do
  anything." · TR "Panel henüz yanıt vermedi. Yanıt verir vermez CelikPanel
  açılır; bir şey yapmanız gerekmiyor."; the check button (busy,
  `recovery.checking`, while a read is in flight). "Reload CelikPanel" is no
  longer offered at once; after half a minute (this entry first counted it from
  the end of the quiet time, by the page that shows the wait; **superseded on
  2026-10-10, see "After the ninth native record" below: the half minute is
  counted from the page load for the page's first wait, and the sentence was
  reworded**): new `recovery.waitingProlonged`, first worded EN "This has taken
  longer than half a minute. CelikPanel keeps checking by itself; you can also
  reload it." · TR "Bu, yarım dakikadan uzun sürdü. CelikPanel kendiliğinden
  kontrol etmeyi sürdürür; dilerseniz yeniden de yükleyebilirsiniz." with
  `app.reload`. Before, the page said `recovery.checkingHelp` ("Confirming your
  session and panel readiness…") with "Checking…" and "Reload CelikPanel" from
  its first frame.
- *Session and readiness confirmed, the interface itself still loading after
  1.5 s:* new `recovery.loadingTitle`, EN "Opening CelikPanel" · TR
  "CelikPanel açılıyor"; `recovery.loadingHelp`, EN "Your session is confirmed
  and the Panel is ready. The interface is still loading and opens by itself."
  · TR "Oturumunuz doğrulandı ve Panel hazır. Arayüz hâlâ yükleniyor ve
  kendiliğinden açılır." No check button (nothing is to be read); the reload
  after half a minute, with its own sentence since the second reading:
  `recovery.waitingProlongedLoading`, EN "CelikPanel is still loading; it opens
  by itself. If this page stays like this, reload it." · TR "CelikPanel hâlâ
  yükleniyor; kendiliğinden açılır. Bu sayfa böyle kalırsa yeniden yükleyin."
  (before, the loading wait used `recovery.waitingProlonged`, which says that
  CelikPanel keeps checking). Before, this case said "Checking panel access".
- *A wait that was already explained* is not hidden again when the next gate
  of the same load takes over (the interface arriving under the recovery
  page, the license read after the session read).
- *The hold layer over a mounted page names the cause the read showed.*
  The license wording (`accessHold.licenseTitle`/`licenseHelp`, unchanged) is
  used only when the Panel answered and its license result was what could not
  be read, or a request was refused for want of a license decision (a success
  status whose body cannot be parsed is counted the same, as the Panel's
  answer: `LicenseOnboarding.tsx` sets the cause before it parses). No answer
  from the Panel: `accessHold.availabilityTitle`, EN "The Panel did not answer
  just now" · TR "Panel az önce yanıt vermedi" (unchanged). The Panel answering
  that it is starting: `recovery.startingTitle` (unchanged). No answer while an
  update started from this browser within the last 30 minutes has not recorded
  its end (new; wording as corrected at the second reading):
  `accessHold.updateTitle`, EN "The Panel is not answering; an update may be
  restarting it" · TR "Panel yanıt vermiyor; bir güncelleme onu yeniden
  başlatıyor olabilir"; `accessHold.updateHelp`, EN "An update was started from
  this browser, and its end has not been seen here yet. The Panel restarts
  while an update is applied, so it may not answer for a short while. Whether
  the license is valid is not known until the Panel answers; nothing about it
  has been decided." · TR "Bu tarayıcıdan bir güncelleme başlatıldı ve bitişi
  burada henüz görülmedi. Güncelleme uygulanırken Panel yeniden başlar; bu
  yüzden kısa bir süre yanıt vermeyebilir. Lisansın geçerli olup olmadığı Panel
  yanıt verene kadar bilinmiyor; bu konuda hiçbir karar verilmedi." (the first
  form said "during an update" and "This is not a license problem", which
  claimed a cause and a license verdict the read had not established). The
  resume line and the check action are unchanged. The browser's own update
  record only chooses these words; it is never shown as a server result. It
  names the update only within 30 minutes of the update's start (the record's
  `created_at`; `savedUpdateUnfinished`, `UPDATE_CAUSE_WINDOW_MS`); an older
  record, one without a start time, or one whose start lies in the future
  leaves the generic "The Panel did not answer just now". Before the second
  reading the record had no age limit, so a browser that never saw an update
  end could name it for any later outage. The record's key
  (`celikpanel.system-update-operation.v1`) is declared once, in
  `lib/recoveryObservation.ts`, and imported by the update tracker.
- *The full page that replaces nothing* (the first license read failed before
  anything was mounted) uses the same decision: "Panel readiness could not be
  checked" for no answer, "The panel is starting" for a starting Panel, "License
  status could not be checked" only for an unreadable license result.

**What did not change.** The known negatives (no session: sign-in; a known
license verdict: activation; the Panel starting; the interface that failed to
load) replace the screen as before, at once. The recovery page for a Panel
that is down or starting, reached while the interface is still loading or after
it failed to load, is shown as soon as its read has answered. Access decisions,
their validity, the reads and their intervals are unchanged; no request was
added.

**Evidence.** Component tests: `web/tests/recovery-access-runtime.test.mjs`
(the cold load, the waiting state, the known negatives, the handover between
gates, the recovery route with the real session reads),
`web/tests/access-hold-runtime.test.mjs` (the first license read; the hold
cause for nine read outcomes with and without an unfinished update record,
including a record older than 30 minutes and one without a start time; the
window's limits). The second reading's screens were looked at in the same mock
browser (scenarios `finalcheck`, `updatephase`, `waitcopy`, desktop, English
and Turkish).
A browser run against the loopback mock (`web/tools/browser-inspect`, scenarios
`coldload` and `coldslow`, Chrome throttled to 2 Mbit/s and 300 ms, reads slowed
by 300 ms): with the published code the gate "Checking panel access" was
painted on `/setup`, `/` and `/settings?section=updates` for about 1.4 s (the
console output of that run is not kept in the repository; the seventh record
measured about 1.7 s on a real Panel under the same throttle); with
this change none of the three loads drew a sentence before the application
(background, the boot spinner, background, then the page); with the session
read held 2.5 s the explained wait appeared after the quiet time and the page
opened by itself. **Not measured:** a real Panel on a guest (set7's method),
an installed server, the HTTP cache enabled, the hold layer during a real
update. The boot spinner of the language loader (text-free) is unchanged.

**After the ninth native record (2026-10-10).** The ninth native record
(`deploy/e2e/release-recovery/evidence/set9-20261010/`, cell 2; real Chrome
against a real Panel on a guest, interface built from `7c3a05809`) measured
this entry on a real system for the first time. The cold load passes: the
background, then after the quiet time the explained wait above, on all three
routes in English and Turkish (session read held 2.5 s). With every session
read held 35 s it found an older path that this entry had not removed: the
session read's own 15 s limit (`web/src/auth/usePanelSession.ts`, the
`AbortController` after 15000 ms) set the session to "could not be read", so at
15.18 s the page said "Your session could not be checked" with "Check panel
access" and "Reload CelikPanel"; the automatic re-read at 25.2 s showed
`recovery.checkingHelp` ("Confirming your session and panel readiness…") with
the reload; `recovery.waitingProlonged` never appeared. Corrected in the source:

- *One sequence for an access read that has not answered,* on the page reached
  through the application and through the recovery route: the background to
  1.5 s; the explained wait with the busy check; at 15 s, still unknown, never
  a failure: new `recovery.waitingLong`, EN "The Panel has not answered for a
  while. CelikPanel keeps checking by itself; you can also check now." · TR
  "Panel bir süredir yanıt vermiyor. CelikPanel kendiliğinden kontrol etmeyi
  sürdürür; dilerseniz şimdi de kontrol edebilirsiniz.", with an enabled new
  `recovery.checkNow`, EN "Check now" · TR "Şimdi kontrol et" (one more read;
  pressed while the automatic re-read is in flight it shows "Checking…" until
  that read ends and starts no second one; the automatic re-read itself is not
  drawn as busy); at 30 s `recovery.waitingProlonged` and "Reload CelikPanel"
  beside "Check now". `recovery.waitingProlonged` now reads EN "This has taken
  longer than half a minute. You can also reload CelikPanel; if the Panel still
  does not answer, the server administrator checks that the CelikPanel service
  is running." · TR "Bu, yarım dakikadan uzun sürdü. Dilerseniz CelikPanel’i
  yeniden de yükleyebilirsiniz; Panel yine yanıt vermezse sunucu yöneticisi
  CelikPanel hizmetinin çalıştığını denetler." (second round; the sentence
  above it already says that CelikPanel keeps checking).
- *The 15 s and the 30 s are counted from the page load* (navigation start) for
  the page's first wait, and from the first read after a sign-in for a later
  one. Re-reads and the next gate of the same load never restart them
  (`useAccessWaitStage` in `web/src/lib/quietRead.ts`). This replaces "counted
  from the end of the quiet time, by the page that shows the wait" above; the
  interface-loading wait keeps that count.
- *A read that answers with a failure,* at any time, is the known negative at
  once, and the page names what was read: new `recovery.failure.network`, EN
  "The connection to the Panel failed before it answered (refused, closed or
  unreachable). If this continues, the server administrator checks that the
  CelikPanel service is running." · TR "Panel’e bağlantı, yanıt gelmeden
  kurulamadı (reddedildi, kapandı ya da ulaşılamadı). Bu sürerse sunucu
  yöneticisi CelikPanel hizmetinin çalıştığını denetler.";
  `recovery.failure.status`, EN "The server answered with HTTP error {status}.
  If this continues, the server administrator checks the CelikPanel service and
  its log." · TR "Sunucu HTTP {status} hatasıyla yanıt verdi. Bu sürerse sunucu
  yöneticisi CelikPanel hizmetini ve günlüğünü denetler." (both second round:
  the network sentence no longer names only two causes, and the status is the
  server's, which may be a proxy in front of the Panel); `recovery.failure.invalid`,
  EN "The Panel answered, but this page could not read the answer. Reloading
  CelikPanel loads the interface that matches the Panel." · TR "Panel yanıt
  verdi, ancak bu sayfa yanıtı okuyamadı. CelikPanel’i yeniden yüklemek,
  Panel’e uyan arayüzü yükler." Which one: a request that itself failed (a
  `TypeError` from `fetch`: refused, closed, unreachable, or a certificate the
  browser rejects) is `network`; an HTTP error status is `status` (`api.me`
  throws `ApiResponseError`; `usePanelSession.ts:14-18`, `:55-58`); anything
  else, a body that is not the expected JSON included, is `invalid`. `network`
  covers every request that failed before an answer (the sentence now says
  "refused, closed or unreachable"; a rejected certificate is one more such
  cause). "Your session could not be checked" and "Panel readiness could not
  be checked" remain only for such an answered failure (since the second
  round also after an earlier answer, next item); `recovery.checkingHelp`
  remains only while that page reads again without a verified session
  (`RecoveryAccess.tsx:188`, `waiting`), and as the hold layer's fallback when
  its wording has not loaded yet (`AccessHold.tsx:147`).
- *A read that reaches its limit after an earlier answer (D-025 invariant 2;
  second round, 2026-10-10; the open item of the first round).* Until now,
  once any read had answered, a later read that reached its own 15 s limit
  was drawn as the known negative ("Your session could not be checked" or
  "Panel readiness could not be checked") with the cause of the earlier read.
  Now a limit hit is always unknown: `usePanelSession` records that the latest
  read reached its limit (`limitHit`, set only where a read's own timer aborted
  it with its generation still current, cleared by any answer and by a
  sign-in), `unanswered` is true for it whether or not an earlier read
  answered, and both parents pass `checking` as before. The same wait sequence
  applies, counted from when that read began (`beginAccessWaitAt` in
  `web/src/lib/quietRead.ts`): "Check now" at once (the read began 15 s
  earlier), the half-minute sentence and the reload 15 s later; re-reads
  restart nothing; there is no blank quiet time over a page that was showing
  an answer (`afterAnswer`). An earlier answered failure is named only below the
  wait as what was last known: new `recovery.lastKnown`, EN "Last known, before
  this wait: {cause}" · TR "Bu beklemeden önce bilinen son durum: {cause}",
  with the failure's own sentence; never as the current verdict. An earlier
  positive answer ("starting") names nothing. The next answer ends the wait
  and is drawn at once. The hold over mounted pages is unchanged.
- *What did not change:* the hold layer over mounted pages, the reads, their
  limits and intervals; no request was added.

Evidence: `web/tests/recovery-access-runtime.test.mjs` (the 15 s and 30 s
stages, a re-read that restarts nothing and starts no second read, the answered
failures with their cause, the cold load and the known negatives as before);
the mock browser (`coldslow35`, `/settings?section=updates`, every session read
held 35 s, unthrottled, English and Turkish, screenshots looked at): 1.6 s the
explained wait with "Checking…"; 15.2 s and 25.2 s "has not answered for a
while" with "Check now"; 31.0 s the same with the half-minute sentence and
"Reload CelikPanel". Second round: the same file's test of a read that
reaches its limit after an answer (the Panel starting; the session read
answered 503), and the mock browser (`a83session`, `/` with the later reads
held, desktop and phone, English and Turkish, screenshots looked at): at about
4 s the answer ("The panel is starting" / "Your session could not be checked"
with "The server answered with HTTP error 503…"); at 26.5 s, after the re-read
of 10 s reached its limit, "Checking panel access", "has not answered for a
while", "Check now" enabled, and for the failure "Last known, before this
wait: The server answered with HTTP error 503…"; at 41 s the half-minute
sentence and the reload. **The 15 s/30 s path, before and after an answer, is
component-tested and mock browser; not measured on a real system.**

*The recovery service worker: cause narrowed in the eleventh record (set11,
cell E, 2026-10-11); the mechanism is inferred.* The cause is narrowed to the
lab browser's on-disk Chrome profile at a long Windows path, not the product.
In the signed-in context the worker's registration failed with "Failed to
execute 'open' on 'CacheStorage': Unexpected internal error" (`installing →
redundant`); a profile at a short path, on a different guest, registered it
and showed the product's offline page ("The panel connection is unavailable")
with the Panel stopped. That is not a controlled comparison: it was a
different guest and browser process. That the path length (Windows'
260-character limit) is the mechanism is inferred from the error, the path
arithmetic and the short-path result; it is not read from a Chrome line naming
the path, and the record gives no character counts. Since the commit of
2026-10-11 the live browser tools create short profiles and refuse a path over
120 characters (`web/tools/browser-inspect/profile-dir.mjs`). Not measured: a
certificate the browser trusts without a pin; the long path on the other guest.
What follows is the earlier observation, kept as it was written.

*Observation (2026-10-10), not changed here.* With the Panel
stopped, the ninth record (cell 4c) saw Chrome's own error page, because
`navigator.serviceWorker.getRegistration('/')` found no registration; the
seventh record saw no page controlled by it either. The interface registers
`/recovery-worker.js` with scope `/` (`web/src/lib/recoveryShell.ts`, called at
start-up in production and before an update is started) only in a secure
context; the Panel serves the file from its web root (`cmd/panel/frontend.go`,
404 when it is missing), and no `Service-Worker-Allowed` header is needed for
that scope. Likely causes, none established: (1) Chrome refuses to register a
service worker whose script is fetched over a connection with a certificate
error, and the lab's self-signed certificate is accepted only by an SPKI pin,
which may still count as one; (2) the registration or the worker's install
failed and the reason was discarded (`recoveryShell.ts` catches every
rejection silently); (3) the harness reads the registration in a fresh browser
context per load, before a registration started on that load has finished. To
settle it: in the lab browser, after a full load, call the registration
explicitly and record the rejection's name and message, the registrations with
their installing/waiting/active state, and the status and type of
`/recovery-worker.js`; repeat with a certificate the browser trusts without a
pin (a lab authority in the trust store). The ninth record's intake adds one
fact that the record does not tie to any of the three causes (it neither
explains nor excludes them): the three no-session loads of cell
4a (a new browser context) *were* controlled by a service worker
(`negative/loads.jsonl`, `where.sw_controlled: true`; for `/` and
`/settings?section=updates` the document and `recoveryObservation-*.js` came
from the worker, `sw: true`), while no page of the signed-in contexts was. Why
the worker registered in one context and not in the other was not determined,
and cell 4c was not repeated in a context that has one: the stopped-Panel
behaviour with a registered worker stayed **not measured** until the eleventh
record (above).

### A site configuration file the owner changed is kept and named; the owner chooses (2026-10-10)

Source state with component tests and a real Chrome against the loopback mock;
no guest run, no installed server (D-031; D-022; D-024). The eighth native
record (`deploy/e2e/release-recovery/evidence/set8-20261010/`) measured the
published alpha.82 on Debian 13, Ubuntu 24.04 and Arch: an owner's edit to a
site's nginx vhost was overwritten silently at the next Panel start, restart or
General save; a vhost the owner removed was recreated; a locked file
(`chattr +i`) broke the whole start batch and lost its enabled link; a save
wrote no journal line; every start rewrote unchanged files and reloaded nginx.

**What the owner sees now.** Before every render (start, settings, certificate,
hosting type, PHP version, creation, import) the Agent classifies the file. Only
CelikPanel's own unchanged text is replaced; a file the owner changed, replaced,
removed or locked is kept exactly as it is, and the operation that wanted to
change it says so instead of reporting success. The domain's page shows the
state and the difference, and the owner chooses. Who acts: the server owner
(an administrator); nothing continues by itself.

**Where.** Domain page → Hosting → Configuration file (administrators only;
`GET /api/v1/domains/{id}/site-config`). A line above the domain's tabs
(`siteConfig.notice.*`, with "Open configuration file") and a badge in the
Domains list point to it. The badge names the state: "Configuration file:
your choice needed" (`siteConfig.list.badge.kept`; owner-edited, foreign,
unknown origin), "Configuration file missing" (`.missing`), "Configuration file
cannot be read" (`.unreadable`); a kept file the owner chose to keep wears none,
unless a certificate waits on it. The line above the tabs honours "keep mine":
for a file kept by choice it is a plain line, "This site’s nginx configuration
file is kept as you chose; CelikPanel’s text is held beside it."
(`siteConfig.notice.keptByChoice`), with the same link; a certificate waiting on
the file outranks it ("A new certificate for this site is ready, but its nginx
configuration file still uses the previous one." /
"This site’s certificate cannot be requested or renewed until you choose what
happens to its nginx configuration file."). Both are read from the last state
the Panel recorded (a ledger read for an administrator; no Agent call), not
from the file at that moment.

**The states and their sentences** (keys in `web/src/i18n/screens/server`,
EN; the Turkish edition carries the TR text):

- Checking: `siteConfig.checking` "Reading this site’s configuration file…".
  Could not check: `siteConfig.unknownRead` "The state of this site’s
  configuration file could not be read just now. This does not mean anything is
  wrong with the file, and nothing was changed. Try again." (Retry only reads.)
- Known unknown (an Agent that does not report it): `siteConfig.unknownState.title`
  "The state of this file is not known" — "This server’s CelikPanel helper is
  older than the panel and cannot say whether this file was changed. Nothing was
  changed. After the update has finished on this server, reload this page; it
  then shows the file’s state."
- CelikPanel's text: `siteConfig.managed.title` "CelikPanel’s text, unchanged" —
  "This file is exactly what CelikPanel last wrote, so CelikPanel keeps it up to
  date when you change this site’s settings." Adopted from an earlier release, by the form
  it was in (`adopted_from` ends in ` (creation)` or not; the suffix itself is
  not shown): "It is exactly the text {release} wrote, as it was when the site
  was created, so CelikPanel took it over." / "It is exactly the text {release}
  wrote, as it was after a panel start or a saved setting, so CelikPanel took it
  over."
- Edited / replaced: `siteConfig.ownerEdited.title` "Configuration edited
  outside CelikPanel", `siteConfig.foreign.title` "Configuration replaced outside
  CelikPanel" (the state names stay `owner_edited` and `foreign`) —
  `siteConfig.kept.body` "This file is not the text CelikPanel last wrote, so
  CelikPanel kept it exactly as it is. Changes you make to this site in
  CelikPanel (settings, certificates, hosting type, PHP version) are not applied
  to it until you choose below. nginx keeps serving the site with this file."
- Unknown origin (a file from before this version that matches no earlier
  CelikPanel text): `siteConfig.unknownOrigin.title` "Configuration not
  recognised as CelikPanel’s" — "This file was there before this version of
  CelikPanel and differs from every text an earlier CelikPanel release wrote for
  this site, so it may hold your changes. CelikPanel kept it exactly as it is.
  Changes you make to this site in CelikPanel are not applied to it until you
  choose below. nginx keeps serving the site with this file."
- Missing: `siteConfig.missing.title` "Configuration file missing" — "This
  site’s nginx configuration file is not there. CelikPanel did not recreate it,
  because removing it may have been your choice; without it, nginx cannot load
  this site at its next restart or reload. Changes you make to this site in CelikPanel are not applied until
  the file is there again." Action: "Recreate" — "CelikPanel writes its text for
  this site and reloads nginx."
- Unreadable: `siteConfig.unreadable.title` "The configuration
  file cannot be read or replaced", with the reason (`symlink`, `not_regular`,
  `permission`, `too_large`, `read_failed`) and the next step for that reason:
  a link — "The server administrator replaces the link with an ordinary file,
  or moves it away, then chooses Check again."; permission — "The server
  administrator makes the file readable by root, then chooses Check again.";
  any other — "The server administrator fixes what the server reported, then
  chooses Check again." with "What the server reported: {detail}" when the
  Agent sent a line; then "Changes you make to this site in CelikPanel are not
  applied to it meanwhile." and the button "Check again" (`recheck`: it reads
  this page's answer again and changes nothing).
- Unwritable (tenth native record correction, 2026-10-11; component-tested; not
  measured): a file CelikPanel read (its own unchanged text) but whose
  replacement the server refused (set10 scenario g measured a `chattr +i` file
  refused with EPERM on Debian 13, Ubuntu 24.04 and Arch, while the page
  answered `managed_unchanged` with no reason and no action). The page, the
  Domains row and the notice above the domain now agree: `unwritable`.
  `siteConfig.unwritable.title` "CelikPanel cannot replace this file" — "The
  last change for this site was not written: this server refused to replace the
  file ({error}). CelikPanel kept the file and its link exactly as they are, and
  nginx keeps serving the site with it." ({error} is the system error, for
  example EPERM); then what refuses it, measured read-only now: "The file is
  write-protected on this server (its immutable attribute is set)." /
  append-only / "The directory that holds the file is write-protected on this
  server." / "The file system that holds the file is mounted read-only." / "No
  write protection is found on the file now."; then who decides and the next
  step: "The server administrator decides: to let CelikPanel update the file,
  remove the protection, for example with sudo chattr -i <path>; or keep it as
  it is. CelikPanel does not change it." (`chattr -a` for append-only, the
  directory for a protected directory; for a read-only file system "make that
  file system writable again"; with no protection found: "CelikPanel writes its
  text at the next panel start or the next change saved for this site; nothing
  else is needed. If the file is protected again by then, this page says so.";
  with nothing measured: the panel log line to read); then "Until then, changes
  you make to this site in CelikPanel are not applied to the file. After
  acting, choose Check again."; the button "Check again"; and "What CelikPanel
  wanted to write: your file (−) and CelikPanel’s text (+)" with the
  difference. Domains row badge `siteConfig.list.badge.unwritable`
  "Configuration file cannot be replaced"; notice `siteConfig.notice.unwritable`
  "This site’s nginx configuration file cannot be replaced on this server.
  CelikPanel kept it as it is."
- After "Check again" (2026-10-11; component-tested and mock browser; not
  measured on a real system). The domain screen's read is the check and
  records what it found in the ledger, so the Domains row agrees with the page.
  Still protected (or not measurable): `unwritable` stays; only the time of
  the check is stored. No protection measured on the same bytes: the file is
  CelikPanel's own text again (`managed_unchanged`, ledger reason
  `protection_removed`), and while its last change is held the page says
  `siteConfig.held.title` "The file can be replaced again" — "No write
  protection is found on this file now, and it is still CelikPanel’s own
  earlier text. The last change for this site is not in it yet." — "CelikPanel
  writes its text at the next panel start or the next change saved for this
  site; nothing else is needed.", the button "Write CelikPanel’s text now"
  ("Only this site’s file is written, then nginx is reloaded. If nginx refuses
  the text, the file is put back as it is now."), and "What CelikPanel will
  write: the file now (−) and CelikPanel’s text (+)". Done: "CelikPanel’s text
  is in place and nginx was reloaded." The row wears no badge. If the bytes
  changed meanwhile, the file is named as it is now (owner-edited, foreign,
  …) and nothing is written.
- Edited outside CelikPanel and not replaceable (2026-10-11; component-tested
  and mock browser; not measured on a real system): a "take" on the owner's
  file that the server refused. One order decides what the page, the Domains
  row and its badge say when two facts hold for the same bytes: unreadable >
  unwritable > missing > owner-edited / foreign / unknown origin > CelikPanel's
  unchanged text; so all three say `unwritable`. The page names both facts:
  `siteConfig.editedUnwritable.title` "Edited outside CelikPanel, and this
  server refuses to replace it" — "This file is not the text CelikPanel last
  wrote, so CelikPanel kept it as it is; nginx keeps serving the site with
  it." — "Taking CelikPanel’s text was refused: this server does not let the
  file be replaced ({error})."; the protection measured now; "The server
  administrator decides: to take CelikPanel’s text, first remove the
  protection, for example with sudo chattr -i <path>, then choose Check again;
  or keep your file with Keep mine."; the resume line; Check again; the three
  choices; and the difference. "Take CelikPanel’s" stays offered and is
  answered `409 SITE_CONFIG_UNWRITABLE` before anything is written (no dated
  copy) while a protection is measured. Once Check again measures none, the
  page is the owner-edited page again with its three choices.

**The three choices** (each a POST under the request identity of D-029; each
bound to the digests the page showed):

- "Take CelikPanel’s" — "Your file is first kept as a dated copy beside it, then
  CelikPanel’s text replaces it and nginx is reloaded. If nginx refuses it, your
  file is put back. The dated copy stays." Asked once in place: "Your file will be kept as
  {path}.celikpanel-backup-<date and time>, then replaced by CelikPanel’s text,
  and nginx will be reloaded." [Replace the file] [Cancel]. Done: "CelikPanel’s
  text is in place and nginx was reloaded. Your file is kept as {backup}."
- "Keep mine" — "Your file stays as it is, byte for byte. CelikPanel records your
  choice and asks again only when the file changes." Afterwards: "You chose to
  keep this file on {date}. CelikPanel does not change it; changes you make to
  this site in CelikPanel are not applied to it. You can take CelikPanel’s text
  at any time." The file's bytes are not touched, not even its first line:
  rewriting the header would make the owner's text look like CelikPanel's
  unchanged text, and the next render would replace it.
- "Merge by hand" — "You edit the file on the server yourself; nothing is done
  here." Opened: "CelikPanel’s text is in {pending}. Edit {path} on the server and
  bring in what you need. To hand the file back to CelikPanel, copy {pending} over
  {path}. Then check and reload nginx yourself, and reload this page."

**The supported place for the owner's additions:** `siteConfig.include` "Put your
own nginx directives for this site in a .conf file in {dir}. CelikPanel never
writes there, and every change CelikPanel makes to this site keeps them." The
directory is `/etc/nginx/celikpanel-sites.d/<domain>/` (created 0755 when the
vhost is written; nothing in it is ever written, changed or removed). The
tenth native record measured it created `root:celikpanel 0750` on all three
platforms (the Agent's `UMask=0027`); since 2026-10-11 the mode is set to 0755
explicitly after creation, for the directory and for a parent CelikPanel
creates (component-tested; not measured). Owner root, group the Agent's
(`celikpanel`); the group does not decide who reads it, because nginx's master
process reads its configuration as root. A directory that is already there
keeps the owner's mode. A new or recreated vhost is written `root:celikpanel
0644` (measured in the tenth native record, cell e); a kept or taken file keeps
the owner's mode, owner and group (measured, cells j and take). The
vhost holds `include <dir>/*.conf;` in server context in every block except
the validation-only block of mail names (`mail.<domain>`) and the plain-HTTP
block that only redirects to HTTPS. A forwarding site's blocks, which redirect
to the target address, carry it too. It is placed after the site's
`location` blocks, so an owner file that repeats one of them (for example
`location /`) would, by nginx's own rule, make `nginx -t` refuse (not measured
with CelikPanel) and with it every render that writes a file.

**CelikPanel's own include point (step 1b, 2026-10-10).** Every server block
of CelikPanel's text, the validation-only block of mail names and the plain-HTTP
redirect block included, also holds `include
/etc/nginx/celikpanel-managed.d/<domain>/*.conf;`. That directory is
CelikPanel's (created 0755 with the vhost); the ACME HTTP-01 location
(`location ^~ /.well-known/acme-challenge/` with the root-owned challenge root)
is written there as `acme-http-01.conf`, under the same render header, and no
longer into the vhost. Lifecycle: written in the same operation as the vhost
whenever the vhost afterwards reads the directory (CelikPanel's text written or
unchanged, or a kept file that has the include line), and for any kept file
when a certificate operation or the Configuration file page measures it
(below); put back together with the vhost when nginx refuses the
configuration or cannot reload; removed with the site (the challenge file when
it is still CelikPanel's unchanged text, then the directory if that leaves it
empty; anything else in the directory stays). The file stays as long as the
site exists, like the location did; certbot's own tokens in the challenge root
still come and go with each validation. A changed challenge file is kept, not
replaced (D-022).

*Readiness is measured, not read (second round, 2026-10-10).* Whether a kept
file lets the validation run is no longer decided by finding the include line
in its text. The challenge location (`location ^~ /.well-known/acme-challenge/
{ root <challenge root>; try_files $uri =404; }`) serves whatever file is in
`<challenge root>/.well-known/acme-challenge/` at the time of a request, so a
new file there needs no reload. The probe
(`internal/services/managed_vhost_probe.go`, `probeValidation`): the Agent
writes one file there (in the challenge root, not in the site's file or in
`celikpanel-managed.d`) with a random name (`celikpanel-probe-<32 hex>`) and a
random body, created exclusively (an existing name or link is refused), asks
nginx on port 80, at the address the site's file listens on for that name
(127.0.0.1 for a wildcard; see "the address asked" below), for
`/.well-known/acme-challenge/<name>` with each
validation name as the Host (the site's names, then validation-only names such
as `mail.<domain>`), follows a redirect only to the same name (port 80 or 443;
the certificate of that target is not checked, the body is the proof), and
removes the file. Ready: every name answered 200 with exactly that body. A site
name not served is `include_missing`, a validation-only name not served is
`names_missing` (a site name outranks it); the first such name and nginx's HTTP
status travel with it. No answer on port 80 at all (connection refused, time
limit of 5 s per request), a challenge directory that is missing or not a
directory, or a probe file that cannot be created (mode 0644, `O_EXCL`), is
`unknown` with a bounded detail, never "not ready"; asking stops at the first
name that gets no answer, so that is `unknown` even when an earlier name was
not served. A ready probe shows that nginx on this server serves the path
under each name on the addresses the kept file listens on for it (the loopback
for a wildcard); it does not show that the name resolves to
this server or that port 80 is open to the certificate authority. CelikPanel's changed or
unwritable challenge file stays `challenge_kept` / `challenge_failed` before
any probe. When it asks for the probe, CelikPanel first publishes its own
challenge file for the kept file if it is absent or holds other inputs: one
`nginx -t` and one reload, a refusal puts it back (a new `.conf` file in an
include directory is read only at a reload; the probe file itself needs none).
The probe runs only when asked for (`ApplyVhostRequest.ProbeValidation`): by
certificate issuance, renewal and the alias-certificate path before anything
is requested, and by the Configuration file page's read while the file's
recorded reason is `certificate_validation`; a start, a saved setting or any
other render evaluates no readiness. The page says: "CelikPanel writes its own parts of this site (certificate
validation) in {dir}. Keep the lines of this file that include it."
(`siteConfig.managedDir`). The owner's additions still go to
`celikpanel-sites.d`. The comparison of a headerless file with the frozen
alpha.81/82 texts is unchanged (those texts carry the location inline).

**Refusals of the operations that wanted to render** (shell catalogue,
`err.<CODE>`, EN):

- `SITE_CONFIG_OWNER_EDITED` (409, reason = the state): "This site’s nginx
  configuration file is not CelikPanel’s unchanged text, so CelikPanel kept it
  and did not apply this change to it. Nothing else was changed. On the domain’s
  Configuration file page, keep your file, take CelikPanel’s text (your file is
  kept as a dated copy), or merge the two by hand."
- `SITE_CONFIG_MISSING` (409): "This site’s nginx configuration file is missing,
  so this change was not applied and the file was not recreated. If it was
  removed on purpose, nothing needs doing; otherwise choose Recreate on the
  domain’s Configuration file page."
- `SITE_CONFIG_UNWRITABLE` (409): "CelikPanel could not read or replace this
  site’s nginx configuration file (for example, it is a link or it is locked
  against changes), so it kept the file as it is and did not apply this change.
  The server owner checks the file on the server; the reason is on the domain’s
  Configuration file page."
- `SITE_CONFIG_EXISTS` (409, site creation and import): "A configuration file
  for this name already exists on the server and was not written by CelikPanel,
  so CelikPanel kept it and did not create the site. Nothing was left behind.
  Move or rename that file on the server if it is no longer used, then create the
  site again."
- `SITE_CONFIG_CHANGED` (409): "The configuration file or CelikPanel’s text
  changed after the page showed them, so nothing was done. The page reads the
  file again; look at it, then choose again."
- `SITE_CONFIG_NOT_APPLICABLE` (409; keep on a file that is not owner-edited,
  foreign or unknown origin, or recreate on a file that exists and was kept):
  "This choice does not apply to the file as it is now, so nothing was done. The
  page reads the file again; choose again if you still want it."
- `SITE_CONFIG_NOT_READ` (502; the Agent did not answer, answered with an
  error, or the render input could not be prepared): "CelikPanel could not read
  the state of this site’s configuration file just now. This does not mean
  anything is wrong with the file, and nothing was changed. Try again."
- `SITE_CONFIG_NGINX_REFUSED` (502, `reason` `nginx_refused` or `reload_failed`,
  each its own value; `details[0]` is nginx's own first line, for
  administrators): "nginx did not accept CelikPanel’s text (it refused the
  configuration or could not reload), so your file was put back and nginx keeps
  running with it. nginx checks every site together, so the cause may be another
  file; fix what nginx reported, then choose again." (since set12 this
  sentence holds only when nginx was reloaded with the put-back file; when nginx
  was not reloaded or was not running, the answer carries `service` and the
  sentences of the twelfth record's corrections below.) The file is put back in
  both cases; the dated copy that "take" made before the write stays beside the
  file.
- `SITE_CONFIG_OWNER_EDITED` with `reason` `certificate_validation` (409;
  certificate issuance; `detail` `include_missing`, `names_missing`,
  `challenge_kept` or `challenge_failed`; `vars.include` the line to add,
  `vars.name` and `vars.status` the probe's first name not served and nginx's
  HTTP status for it): "This site’s nginx configuration file was changed
  outside CelikPanel and does not let CelikPanel publish the certificate
  validation without changing the file, so no certificate was requested and
  nothing was changed. The server administrator chooses on the domain’s
  Configuration file page: take CelikPanel’s text, or add what that page shows
  to the file and reload nginx; then request the certificate again."
  (`err.SITE_CONFIG_OWNER_EDITED.certificate_validation`; the actor named in
  the second round, since a hosting customer can read it on the SSL tab).
- `CERTIFICATE_VALIDATION_UNKNOWN` (503, `detail` `unknown`; certificate
  issuance and the alias-certificate path; the probe got no answer): "CelikPanel
  could not check whether this site’s nginx configuration file lets the
  certificate validation run, because nginx on this server did not answer, so
  no certificate was requested and nothing was changed. The server
  administrator checks that nginx is running; then request the certificate
  again." No ledger reason is written; a renewal in this case records nothing
  and is asked again by the next scheduled run. Since 2026-10-11 the address
  that did not answer is `vars.address`. A site that listens on an address
  that is not this server's is not this answer: the request goes ahead (see
  "the address asked" below).

**The first state after the update.** Files written by alpha.81 and alpha.82
carry no header. At the first start each is compared byte for byte with what
those releases' frozen templates render from the same data, in both forms they
wrote (the creation text, `server_name` the domain alone, and the start/save
text with `www.` and aliases). An equal file is adopted: it is rendered again
as this release's text and gets the header (measured in the tenth native
record: new comment block, the include line, on PHP sites the snippet written
out). The owner's additions could not have been in it, because it was byte-equal
to CelikPanel's own text. `adopted_from` names the newest release whose text
matches (alpha.82 when both releases' texts are equal, also measured). Any other
file is "unknown origin" and is never written. The Domains list says: `siteConfig.list.firstState` "Site configuration
files: {adopted} recognised as CelikPanel’s and taken over; {left} left alone
because they differ from every known CelikPanel text. Open a domain to see its
file. Nothing is needed unless you want CelikPanel to manage a left-alone file
again." The journal line at start: `site configuration files at start: N
written, N unchanged, N kept (owner-edited), N kept (foreign), N kept (unknown
origin), N unreadable or unwritable, N missing (not recreated), N failed; N
adopted from an earlier release` and, when any, `N adopted, M left alone
because they differ from every known CelikPanel text`. Against an Agent that
does not report per-site results the line is instead `restored N hosted vhosts;
the Agent did not report what it found in each file, so their state is
unknown`. Every render of one site that the Agent answered logs one line naming
the site and what was done (`site configuration <domain> (<trigger>): …`); a
render the Agent never answered logs the error only. The adoption itself is
done by the first render that sees the headerless file (normally the first
start), not by migration 044, whose SQL writes no row and touches no file.

The Domains list line is computed from the owner's decisions, not stored: it
is drawn while at least one unknown-origin file has no "keep mine" decision for
its current bytes ("take" makes the file CelikPanel's text, so it leaves the
count), and it is gone once every left-alone file has one. When nothing was left
alone, nothing waits for the owner and the line is not drawn; the start line
still counts the adopted files and each domain's page says so.

**Schema and version (D-025).** Schema 43 to 44 (migration 044,
`managed_site_files`, no existing table changes); site file format v2
(`# celikpanel-render v2 sha256=<64 hex>` as the first line). The build match
(`ExpectedBuildCommit`) is what normally keeps an Agent of another release
from answering the Panel's renders at all (the start refuses the batch). Should
an Agent answer without a per-file result (the component tests simulate an
Agent that predates this change), the Panel records and shows the file as "not
known" (`unknown`, `agent_does_not_report`), never as unchanged; an Agent
without `Agent.InspectSiteFile` gives the same state on the page. A Panel of an earlier release
(alpha.82, schema 43) refuses a database whose ledger holds entry 44, so a
return to alpha.81 or alpha.82 is the pre-update snapshot restore, as for every
migration; there is no down migration.

**Limits.** A return to an older release (automatic rollback included) loses
this protection. The alpha.81 and alpha.82 start sends every site to
`Agent.ApplyVhosts`, which writes each vhost from the database without
comparing it (read in the source of both releases; the tenth native record's
return cell measured alpha.81's start rewriting every vhost, and the eleventh
record's start-check cell measured it again: a new inode for all four files,
an owner's edit overwritten). The start-check cell's candidate fails its
check before it starts, so in that path no file ever gets a header. An
automatic return runs only on a failed candidate start or start check, never
after a successful candidate start, so what the older release does with a
headed file arises only through a manual downgrade, which is out of scope
(whether a candidate start can fail after its vhost reconcile has written
headers was not measured; the older start would rewrite those files as it
rewrites every vhost). An owner's edit is overwritten, the header line and the owner include
line are not in that text, so the files in
`/etc/nginx/celikpanel-sites.d/<domain>/` stay on disk but nginx stops reading
them until the update is applied again; the dated copies, pending files and
include directories are left in place. When this release runs again it
recognises the older release's text byte for byte and adopts it; an owner's
edit made while the older release ran and before its next start is kept and
shown. The release notes say this.

**Certificates on a kept file (step 1b, 2026-10-10; second round the same
day).** Issuance and renewal publish the validation through CelikPanel's own
include directory, so a kept file that lets nginx serve it is not touched.
Whether it does is measured by the probe above, before anything is requested:

- *Issuance, the probe is served under every name:* a `certificate_validation`
  reason recorded earlier ends at once (ledger reason cleared, a renewal's
  `waiting_for_owner` released); the certificate is requested, installed in
  CelikPanel's certificate store and activated in the ledger; the site's TLS
  block becomes CelikPanel's text held beside the file; the file keeps naming
  the certificate it named, and that one is served until the owner acts (a site
  that had none stays without TLS, and the page then has no "certificate in
  use" line). Mail TLS, when the certificate secures mail, follows the new
  certificate at once (read from the source); only the website waits. The
  answer is `200 {"status":"waiting_for_owner","expires_at":…,
  "pending_reason":"certificate"}`; the certificate's renewal status is
  `waiting_for_owner`, the ledger reason `certificate`. The SSL tab shows the
  issuance as a warning, not a success: "The certificate was issued, but this
  site’s nginx configuration file was changed outside CelikPanel and still uses
  the previous one. The server administrator chooses on the domain’s
  Configuration file page (Hosting tab)." and, for as long as the wait lasts,
  the certificate card's state, the renewal line (`ssl.renewal.waitingForOwner`,
  "Waiting for a choice on the site’s configuration file") and a paragraph,
  each by its cause (the SSL answer's `waiting_for_owner_reason`, additive):
  for `certificate` the state `ssl.status.waitingForOwner.certificate` "A new
  certificate is ready; the site’s file still points at the old one" and
  `ssl.waitingForOwner` "This site’s nginx configuration file was changed
  outside CelikPanel and does not use this certificate yet; the site keeps the
  certificate it uses now. The server administrator chooses on the domain’s
  Configuration file page (Hosting tab)."; for `certificate_validation`
  `ssl.status.waitingForOwner.certificate_validation` "The certificate request
  was stopped by the site’s file" and `ssl.waitingForOwner.validation` "This
  site’s nginx configuration file was changed outside CelikPanel and does not
  let the certificate validation run, so the last request or renewal was
  stopped. The server administrator chooses on the domain’s Configuration file
  page (Hosting tab); then request the certificate again."; an answer without
  the field keeps `ssl.status.waitingForOwner` "Needs a choice on the site’s
  configuration file". The tab can be drawn for a hosting customer; the
  Configuration file page stays administrator-only, so every one of these
  sentences names the server administrator as the actor (the dashboard is
  administrator-only and keeps "your choice"). The page: "New certificate
  ready, not in use yet" — "CelikPanel obtained a new certificate for this site,
  but your configuration file still names the previous one, and nginx keeps
  serving that one until you act. Either take CelikPanel’s text below
  (CelikPanel replaces the file and reloads nginx), or change the two
  certificate lines in your file to the ones shown here; then check and reload
  nginx yourself and choose Keep mine.", the two lines (`ssl_certificate …;`,
  `ssl_certificate_key …;`) and "The certificate in use expires on {date}
  ({days} days left)." (of the previous certificate). The `certificate` reason
  and the certificate's `waiting_for_owner` end together, when the file is
  CelikPanel's text again or a render, a start or "keep mine" finds
  `ssl_certificate <new path>;` in the kept file (`observeSiteFileCertificate`).
- *Issuance, the probe is not served* (a site name: `include_missing`; a
  validation-only name such as `mail.<domain>`: `names_missing`; or
  CelikPanel's challenge file was changed): refused before anything is
  requested (`SITE_CONFIG_OWNER_EDITED`, `certificate_validation`, with
  `vars.name` and `vars.status`, above); ledger reason
  `certificate_validation`. The page: "Certificates cannot be validated with
  this file" — for a site name "nginx on this server did not serve CelikPanel’s
  certificate validation under this site’s name, so CelikPanel cannot request
  or renew the certificate without changing your file. Either take
  CelikPanel’s text below (CelikPanel replaces the file and reloads nginx), or
  add the line shown here to the server block of your file that listens on
  port 80; then check and reload nginx yourself and choose Keep mine." with the
  line; for a validation-only name "The certificate also covers a
  validation-only name such as mail.{domain}, and nginx on this server did not
  serve CelikPanel’s validation file under it. Either take CelikPanel’s text
  below (CelikPanel replaces the file and reloads nginx), or copy that name’s
  server block from the difference into your file; then check and reload nginx
  yourself and choose Keep mine."; then what nginx answered,
  `siteConfig.certificate.validation.probe` "What nginx on this server
  answered: HTTP {status} for {name}.", and `siteConfig.certificate.schedule`
  "If this site has a certificate within 30 days of expiry, the renewal check
  looks again about every 12 hours. A request from the SSL tab is not retried;
  request it again after you have acted." (no longer the sentence that implied
  a first request was retried). `challenge_kept` now names its actor: "… The
  server owner undoes that change or removes the file, then reloads this page."
  A file that is missing or unreadable is not "kept": issuance then answers
  `409` with that file’s own code (`SITE_CONFIG_MISSING`,
  `SITE_CONFIG_UNWRITABLE`), where the earlier release gave an untyped
  sentence. *Unknown* (no answer on port 80): `503
  CERTIFICATE_VALIDATION_UNKNOWN` (above), no ledger reason; the page, when it
  measured that, says "Not known whether certificates can be validated with
  this file" — "Whether your file lets the validation run could not be checked
  just now, because nginx on this server did not answer. This does not mean
  anything is wrong with the file, and nothing was changed. The server owner
  checks that nginx is running, then reloads this page."
- *The `certificate_validation` reason ends when readiness is regained* (was
  open). It ends with CelikPanel's text in place, at the next issuance or
  renewal whose probe is served (above), and at the Configuration file page's
  read: while the ledger says `certificate_validation`, that read asks for the
  probe, and when every name is served the reason is cleared, a renewal's
  `waiting_for_owner` is released (the dashboard entry goes; the next scheduled
  renewal is due again if the certificate is within 30 days), and the answer
  carries `resolved_reason: "certificate_validation"`. The page then shows, once,
  "nginx now serves the certificate validation for this site" — "Request the
  certificate again from the SSL tab; an existing certificate within 30 days of
  expiry is also retried by the renewal check." and reads the domains list
  again, so the line above the tabs ("The last certificate request or renewal
  for this site was stopped by its nginx configuration file. Choose what
  happens to the file; then request the certificate again.") and the Domains
  badge go with the reason. A read without that reason asks for no probe.
  A missing or unreadable file still writes no reason, so restoring it ends a
  renewal's waiting state only at the next completed renewal (open).
- *Renewal:* the same paths. A renewal the file stops (probe not served,
  missing, unreadable) is recorded as `waiting_for_owner`, not `failed`, before
  anything is requested; a renewal whose probe gets no answer records nothing
  (neither waiting nor failed). Nothing retries a stopped renewal except the
  schedule (every 12 hours and once at Panel start, for Let’s Encrypt
  certificates with automatic renewal that expire within 30 days), which
  measures the file again. A renewal that went ahead on a ready kept file
  installs the renewed certificate and waits as for issuance; that certificate
  is not near expiry, so no further renewal is due and only the owner’s action
  ends the wait. The dashboard's attention list (administrators only) carries
  each waiting certificate whatever its days, first in the list, ordered by the
  certificate in use: an expired one first, then the fewest days left
  (`sortDashboardCertificates`): "{domain}: a certificate is waiting for your
  choice on the site’s configuration file; the one in use has {days} days left"
  or, for an expired one, new `dashboard.certWaitingOwnerExpired` "{domain}: a
  certificate is waiting for your choice on the site’s configuration file; the
  one in use expired {days} days ago" (never a negative number of days;
  `expiring_certs` carries `waiting_for_owner`, `served_days_left`, `domain_id`;
  six entries at most).
- *The alias-certificate path* (`cmd/panel/alias_certificates.go`,
  `issueAliasCertificateSnapshot`; was open) takes the same two paths: it calls
  the same preparation with the probe; on a kept file whose probe is served it
  requests the certificate without touching the file and without a "restore"
  render; the activation render then finds the file kept, records the
  certificate as waiting for the owner (`activateAliasCertificateVhost`, as
  issuance does), keeps mail TLS in step, and the alias answer carries
  `status: "waiting_for_owner"`, `pending_reason: "certificate"`; the General
  tab then shows "Alias added" and the issuance warning above. Not served:
  the alias change answers the typed `409` of issuance; unknown: `503
  CERTIFICATE_VALIDATION_UNKNOWN`. The renewal of such a certificate is the
  renewal above.
- *The certificate tier* (`web/src/lib/sslTier.ts`; was open): an expired,
  invalid or untrusted certificate in use outranks the waiting state and is
  shown as such; the waiting state comes before a trust that could not be
  checked (not a verified failure).

A file kept from before step 1b (an alpha.81/82 edit, unknown origin) has no
include line: its certificate waits until the owner takes CelikPanel's text or
makes the file serve the validation. The
PHP-FPM pool and the application unit are covered by the second step below
(2026-10-11; component-tested, not measured on a real system). On
a narrow screen the Domains list wraps the badges below the domain name instead
of cutting them off (`Domains.tsx`); the harness records `pageOverflowX` for
each state, and whether that run was made at phone width is not recorded
here. The difference's two captions are drawn in the page's
language ("(on this server)" / "(bu sunucuda)", "CelikPanel’s text" /
"CelikPanel’in metni"). Second round evidence: Go component tests
(`internal/services/managed_vhost_probe_test.go` with a fake nginx and one real
loopback HTTP request, `cmd/panel/site_config_probe_test.go`,
`cmd/agent/vhost_probe_test.go`), web tests (`ssl-tier-order`,
`site-config-mounted`) and the mock browser (`a83ssl`, `a83dash`,
`a83siteconfig`; desktop and phone, English and Turkish; screenshots looked
at). Component-tested and mock browser; not measured on a real system (the
probe has never asked a real nginx); the measurement cells are the audit's §9.

*The address asked (set11 cell A6, 2026-10-11; component-tested; not measured
on a real system).* The eleventh native record measured the gap this
paragraph named as open item (1): a site whose port-80 block listened on
`10.0.2.15:80` only, on a host where other blocks listen on the wildcard
address, was asked on 127.0.0.1, answered 404 by the default server and
refused as `include_missing`. The probe now asks the addresses the kept file
listens on (`internal/services/managed_vhost_listen.go`): a small,
conservative reader of the kept file only (an `include` is not followed)
takes the port-80 `listen` directives (`listen 80`, `listen *:80`,
`listen <address>:80`, `listen [<IPv6>]:80`, `listen <address>` with nginx's
default port; `default_server` and the other parameters ignored; a block
without `listen` is `*:80`; comments are dropped; a `listen` on another port or
a `unix:` socket is not port 80; only a block's own directives are read, not
those of a nested `location`, and an upstream's `server <address>;` line is
not a server block) of the server blocks whose `server_name` carries the name
exactly (case-insensitive; a regular expression or a wildcard name is not
matched). An IPv4 wildcard (`80`, `*:80`, `0.0.0.0:80`) is asked on 127.0.0.1,
as before; an IPv6 wildcard (`[::]:80`) is asked on `::1`, but only when none
of the name's listens is an IPv4 wildcard; an explicit address that is an
address of this server (equal to one of its interface addresses,
`net.InterfaceAddrs`, loopback included; `127.0.0.2` is not) is asked on that
address, with the name as Host. A host name in `listen` (`localhost:80`) is
not an interface address and counts as not this server's. A name no port-80
block of the file carries is asked on 127.0.0.1 as before (so a file without
a port-80 block is still `include_missing`/`names_missing`); so is every name
when the kept file cannot be read or is over 1 MiB. Ready: every name served
the probe on each of its addresses (`validation_address` on the Configuration
file page then lists the addresses asked, comma-separated). The address that
answered travels as `vars.address` of the refusal (and `validation_address`
on the Configuration file page). One explicit address among a name's listens
that is not this server's cannot be asked from here, which is unknown, not a
refusal, even when the same name also listens on a local address: nothing is
written for the probe, and issuance, the alias certificate path and renewal
go ahead as for a ready probe — the authority's own attempt is the test. Where
a failed validation is then answered: the SSL tab's issuance answers
`502 CERTIFICATE_ISSUE_FAILED` with `reason` `validation` when the Agent read
certbot's own output as a refused validation (`cmd/agent/certbot_failure.go`;
other certbot output is `tool`, a certbot run that outlasts its limit is
`timeout`, an Agent that does not classify leaves the older `500`); the alias
add/delete reissue path answers a plain `409` "the alias certificate could not
be reissued: …", not that typed answer; a renewal records its failure in the
certificate's renewal status without a typed reason. The success
answer (SSL tab issuance, alias add and alias delete reissue) carries
`validation_probe` `not_run`, `validation_unknown_reason`
`address_not_local`, `validation_address` and `validation_note`; the SSL tab
and the alias change show it as a warning toast (`ssl.validationNotRun`, in
the screens bundle), and the Configuration file page says it under
"Not known whether certificates can be validated with this file"
(`siteConfig.certificate.validation.unknownAddress`): "CelikPanel
could not check whether nginx serves the certificate validation for this
site: the site listens on {address}, which this server cannot reach from
itself. This does not mean anything is wrong, and nothing was changed. A
certificate request is still sent; if the authority cannot reach {address},
its answer will say so, then the server administrator corrects what it names
and requests the certificate again." The toast (`ssl.validationNotRun`) keeps
its "The request was sent anyway; if the authority cannot reach {address},
the answer will say so." and adds "Nothing asks again by itself; the server
administrator requests again after fixing what the answer names." It ends no `certificate_validation`
reason (nothing was measured). The site-file ledger has no column for it (a
schema change was not made; no ledger field, journal only): the Panel's
journal line `validation_probe=not_run
validation_unknown_reason=address_not_local validation_address=…` records it,
and is the only record of a renewal that went ahead this way. Known wording
gap, corrected in the strings above: the Configuration file page is a read, no
request is sent from it, so it no longer says "The request was sent anyway",
and both strings now say who acts if the authority then fails (the server
administrator, on the answer's words) and that nothing asks again by itself.
Limits that remain and are not changed: the alias-certificate reissue answers
a plain `409` on an authority failure (no typed reason), and a renewal
records no typed reason.
`503 CERTIFICATE_VALIDATION_UNKNOWN` stays for a probe that could not run for
a local reason (nginx not answering on port 80 at an address asked, the challenge directory missing or not a directory, the probe file not
creatable, this server's addresses not listable while the file names an
explicit address).

*Open after the second round (only (1) is answered, by "the address asked"
above).* (1) Answered above. (2) At the
Configuration file page's read, a failed `nginx -t` or reload while CelikPanel
publishes its challenge file is reported as `challenge_failed`, although the
cause may be an unrelated file; it is not drawn as unknown. (3) A missing or
unreadable file writes no ledger reason, so a renewal it stopped ends its
waiting state only at the next completed renewal (above). (4) The SSL tab's
expiry detail printed the days as they were, so an expired certificate read
"(-3 days)" (`DomainSSLSettings.tsx` and `DomainSSLOverviewCard.tsx`,
`ssl.days`); only the dashboard was corrected. **Fixed 2026-10-11 in commit
`ead69cdcc`** (the commit's web and Go suites passed, but no test pins this wording;
not measured on a real system, no browser run): an expired certificate now reads "expired {n}
days ago" (`ssl.daysAgo`; `domain.overview.ssl.certificateExpired` on the
overview card), never a negative number. (5) No browser run is
recorded as drawing these pages in a real hosting-customer session; the
sentences a customer can reach are checked in the catalogue only. (6) Nothing
here was measured against a real nginx or a real certificate authority.

**For integrators: the API (reference until the release notes).** All routes
are for an administrator (`403 {"error":"administrator access is required"}`
otherwise); a domain without a hosted site is `404`. The three POST routes are
guarded by the request identity of D-029: the header `X-CelikPanel-Request-Id`
(32 lowercase hexadecimal characters, new for each action) is required (`428
REQUEST_ID_REQUIRED` without it, `400` if malformed); the same identity with
the same body is answered from the stored answer (`X-CelikPanel-Request-Replayed:
1`), with a different body `409 REQUEST_ID_REUSED`, while running `409
REQUEST_IN_PROGRESS`, after a Panel restart `409 REQUEST_OUTCOME_UNKNOWN`.
Errors are `{"error": <English sentence>, "code": …, "reason"?: …, "detail"?:
<one machine token>, "vars"?: {…}, "details"?: […]}`; screens translate by
`code`.

- `GET /api/v1/domains/{id}/site-config` (reads the Agent; writes nothing, except
  that while the ledger's reason is `certificate_validation` it asks for the
  probe: a probe file in the challenge root, removed again, CelikPanel's
  challenge file published if absent or out of date (one `nginx -t` and one
  reload), and a measured `ready` clears that reason; each such read repeats
  the probe) → 200
  ```json
  {"domain_id":12,"domain":"example.test","kind":"nginx_vhost",
   "path":"/etc/nginx/sites-available/example.test.conf",
   "state":"owner_edited","reason":"","detail":"","adopted_from":"",
   "include_dir":"/etc/nginx/celikpanel-sites.d/example.test",
   "enabled":"link","file_sha256":"<64 hex>","render_sha256":"<64 hex>",
   "pending_path":"…/example.test.conf.celikpanel-pending",
   "diff":"--- …\n+++ …\n@@ … @@\n…","diff_truncated":false,
   "actions":["keep","take","merge"],
   "decision":{"kind":"keep_mine","decided_at":"2026-10-10T12:00:00Z","current":true},
   "ledger":{"written_release":"…","written_at":"…","observed_at":"…","backup_path":"…"}}
  ```
  `state`: `absent`, `managed_unchanged`, `owner_edited`, `foreign`,
  `unreadable`, `unwritable`, `unknown_origin`, or `unknown` (`reason`
  `agent_does_not_report`; no `path`, no digests). `reason` (unreadable):
  `symlink`, `not_regular`, `permission`, `too_large`, `read_failed`; `detail`
  is one bounded line. `unwritable` (2026-10-11; component-tested, not
  measured): the ledger's last observation is a refused replacement
  (`unreadable` + `write_refused` in the ledger) of the file that is on disk
  now (same digest), which the Agent reads as CelikPanel's unchanged text;
  `reason` `write_refused`. Additive on every answer: `system_error` (the
  system's error name a replacement gets now, `EPERM`, `EROFS`, …) and
  `protection` (`immutable`, `append_only`, `directory_immutable`,
  `read_only_filesystem`, `none`; absent when not measured), measured read-only
  by the Agent (attribute flags and mount flags; nothing is written).
  `enabled`: `link`, `absent` or `other` (sites-enabled entry). `actions`
  (always an array): `["keep","take","merge"]` for owner_edited, foreign and
  unknown_origin; `["recreate"]` for absent; `["recheck"]` for unreadable and
  unwritable (the page reads this answer again; no route; the file is not
  written, the ledger row of a refused replacement records what the read
  found); `["keep","take","merge","recheck"]` for `unwritable` with
  `file_state` (2026-10-11: the owner's file whose `take` was refused;
  `file_state` is `owner_edited`, `foreign` or `unknown_origin`, chosen by the
  precedence unreadable > unwritable > missing > owner-edited/foreign/unknown
  origin > managed_unchanged, the same for the domains list); `["apply"]` for
  `managed_unchanged` with `reason` `protection_removed` while CelikPanel's
  text is held (2026-10-11); `[]` otherwise. `merge` has no
  route: it is done on the server. `diff` is a unified diff of the file on disk
  against CelikPanel's text (header line left out), at most 4000 lines per side
  and 64 KiB; `diff_truncated` says it was cut; a line that mentions
  authorization, password, passwd, secret, token, api key, private key or cookie
  (case-insensitive) keeps its directive and shows
  `[hidden by CelikPanel: this value may be a credential]` (paths of
  `auth_basic_user_file`, `ssl_certificate_key`, `ssl_password_file` stay);
  a comment line with such a word is replaced entirely. A credential that does
  not use those words is not hidden; the field is for administrators only.
  `decision.current` is true only while the file still has the digest the
  decision was made on. Step 1b adds `managed_dir`, `managed_include` (the
  exact line a vhost needs), `challenge_file` (`absent`, `unchanged`,
  `differs`, `kept` in the GET; `written` and `failed` appear in the answer of
  an operation that wrote), `validation` (kept files only, and only from a read
  that measured it: `ready`, `include_missing`, `names_missing`,
  `challenge_kept`, `challenge_failed`, `unknown`; with `validation_name` and
  `validation_status`, the probe's first name not served and nginx's HTTP
  status), `resolved_reason` (second round: `certificate_validation` when this
  read's probe found the file ready and ended that reason), `pending_reason` (the ledger's
  certificate reason: `certificate`, `certificate_validation`) and
  `certificate` (only with a `pending_reason`: `{cert_path, key_path,
  expires_at, served_expires_at, served_days_left, referenced}`; `cert_path`
  and `key_path` are the active certificate in CelikPanel’s store, `expires_at`
  is its expiry, `served_*` is the certificate the kept file most likely still
  serves — the previous one for `certificate`, the active one for
  `certificate_validation` — and may be absent, `served_days_left` is negative
  once it has expired, `referenced` says the kept file names the active
  certificate), each only when known. The `take` and `recreate` answers carry
  `managed_dir`, `managed_include` and `challenge_file`. Failure: `502
  SITE_CONFIG_NOT_READ`.
- `POST …/keep` body `{"file_sha256":"<64 hex from the GET>"}` (required; any
  `render_sha256` is ignored) → 200, the same object as the GET after the
  decision. `400` (missing or malformed digest), `409 SITE_CONFIG_NOT_APPLICABLE`,
  `409 SITE_CONFIG_CHANGED` (the file's digest differs), `502 SITE_CONFIG_NOT_READ`.
  Nothing is written to the file.
- `POST …/take` body `{"file_sha256":"…","render_sha256":"…"}` (both required,
  both from the GET: the file and CelikPanel's text the owner was shown) → 200
  ```json
  {"domain_id":12,"domain":"example.test","kind":"nginx_vhost","path":"…",
   "state":"managed_unchanged","include_dir":"…","enabled":"link",
   "file_sha256":"<new file>","render_sha256":"…","actions":[],
   "outcome":"taken","backup_path":"….celikpanel-backup-20261010T120000Z",
   "decision":{…},"ledger":{…}}
  ```
  `outcome` is `taken`, or `unchanged` when the file already was CelikPanel's
  text; `backup_path` is empty when no copy was needed. Errors: `400`, `409
  SITE_CONFIG_CHANGED`, `409 SITE_CONFIG_MISSING` (the file is gone),
  `409 SITE_CONFIG_UNWRITABLE` (`reason` `symlink`, `not_regular`, `permission`,
  `too_large`, `read_failed`, `write_refused`), `502 SITE_CONFIG_NGINX_REFUSED`
  (`reason` `nginx_refused` or `reload_failed`), `502 SITE_CONFIG_NOT_READ`.
- `POST …/recreate` body `{}` (or none) → 200 as `take` with `outcome`
  `recreated`; on a file that exists and is CelikPanel's own text it writes or
  reports `unchanged`. Errors: `409 SITE_CONFIG_NOT_APPLICABLE` (the file exists
  and was kept), `409 SITE_CONFIG_UNWRITABLE`, `502 SITE_CONFIG_NGINX_REFUSED`,
  `502 SITE_CONFIG_NOT_READ`.
- `take` on a file whose protection the Agent measures now (2026-10-11):
  `409 SITE_CONFIG_UNWRITABLE` `reason` `write_refused` before anything is
  written; no dated copy is made; the refusal is recorded. The Agent measures
  the protection again before it makes the copy (vhost, PHP-FPM pool and
  application unit alike), and a replacement refused after the copy (a
  protection set between the measurement and the rename) removes the copy, so
  a refused take leaves no dated copy beside the owner's file (set11 cell B4
  had found one at ead69cdcc; component-tested,
  `internal/services/site_file_take_refused_test.go`; not measured on a real
  system). Covered by that test: the vhost and the PHP-FPM pool, each with the
  protection measured before the copy and set after the measurement; the
  application unit takes the same code path as the pool
  (`ApplyManagedSiteFile`) but has no test of its own. A protection that
  cannot be measured does not refuse before the copy (the write then decides),
  and a copy that cannot be removed stays named in the result. The refusal
  differs in one thing: the pool and the unit still put CelikPanel's text
  beside the file (the pending file), while the vhost's refused take writes
  nothing, the test compares the directory before and after.
- `POST …/apply` (2026-10-11; component-tested; not measured on a real system)
  body `{"file_sha256":"…","render_sha256":"…"}` (both required, both from the
  GET), under the request identity of D-029 → 200 as `take` with `outcome`
  `written` (or `unchanged`), no `backup_path`, no `decision`. It is the render
  of a settings change for this one site: the file is CelikPanel's own earlier
  text, so nothing of the owner's is in it and no dated copy is kept; if nginx
  refuses the text, the previous bytes are put back exactly. Errors: `400`,
  `409 SITE_CONFIG_CHANGED` (the digests differ, or the file was edited since
  the read: kept, never written), `409 SITE_CONFIG_NOT_APPLICABLE` (`apply` is
  not offered now), `409 SITE_CONFIG_UNWRITABLE` (protected again), `502
  SITE_CONFIG_NGINX_REFUSED`, `502 SITE_CONFIG_NOT_READ`.
- The domains list (`GET /api/v1/domains`) carries, for an administrator only,
  `site_config: {"state":…,"adopted_from"?:…,"kept_by_choice"?:true,"pending_reason"?:…}` from the
  Panel's last recorded observation (`missing` is a stored state; the GET above
  never returns it, it returns `absent`; a stored `unreadable` with the reason
  `write_refused` is answered `unwritable`, as on the page).
- Certificate issuance, `POST /api/v1/domains/{id}/ssl/letsencrypt` (step 1b).
  Added answers for a site whose file CelikPanel keeps: `200
  {"status":"waiting_for_owner","expires_at":"…","pending_reason":"certificate"}`
  (issued and stored, not served yet; an ordinary success is `{"status":"success",
  "expires_at":"…"}`), and, before anything is requested, `409
  {"code":"SITE_CONFIG_OWNER_EDITED","reason":"certificate_validation",
  "detail":"include_missing"|"names_missing"|"challenge_kept"|"challenge_failed",
  "vars":{"include":"include /etc/nginx/celikpanel-managed.d/<domain>/*.conf;",
  "name":"www.<domain>","status":"301"}}` (each var only when known; `name` and
  `status` from the probe, second round), and `503
  {"code":"CERTIFICATE_VALIDATION_UNKNOWN","detail":"unknown"}` when the probe
  got no answer. A missing or unreadable file
  answers `409 SITE_CONFIG_MISSING` / `SITE_CONFIG_UNWRITABLE` (`reason` as
  above) where the earlier release gave an untyped `409`. An Agent that does not
  say whether the validation can be published is answered as `include_missing`.
  The alias routes (`POST /api/v1/domains/{id}/aliases`, `DELETE …/aliases/{alias}`
  with `confirm_certificate_reissue`) give the same refusals, and a reissue on
  a ready kept file answers with `"status":"waiting_for_owner",
  "pending_reason":"certificate"` instead of `"success"`.
- `GET /api/v1/domains/{id}/ssl`: each certificate object carries
  `waiting_for_owner` (bool) and `renewal_status`, one of `` (none), `expiring`,
  `current`, `renewed`, `failed`, `activation_pending`, `dependents_pending`,
  `waiting_for_owner`. The last is new in step 1b: the kept file does not use the
  certificate yet, or stopped its renewal; it ends as described above and is
  set by the issuance, renewal and ledger paths there; the only read that
  changes it is the site-config read whose probe ends `certificate_validation`.
  `waiting_for_owner_reason` (second round, additive, only with
  `waiting_for_owner`): `certificate` (a new certificate the kept file does not
  use yet) or `certificate_validation` (a request or renewal the file stopped;
  also for a renewal stopped by a missing or unreadable file, which writes no
  ledger reason).
- `GET /api/v1/dashboard`: `expiring_certs[]` entries may carry
  `waiting_for_owner: true`, `domain_id` and `served_days_left` (the days left
  on the certificate in use; `days_left` is then the active certificate’s); such
  entries are listed whatever their days, before the others, ordered by
  `served_days_left` (an expired certificate in use first, negative), the
  others by `days_left`.
- Other operations that render the file answer `409` with
  `SITE_CONFIG_OWNER_EDITED` (`reason` = the state), `SITE_CONFIG_MISSING` or
  `SITE_CONFIG_UNWRITABLE` (`reason` as above); site creation and import answer
  `409 SITE_CONFIG_EXISTS`.

#### The PHP-FPM pool and the application unit (D-031 second step, 2026-10-11)

Source state with component tests and a real Chrome against the loopback mock
(browser-inspect batch10 `siteconfigfiles`, EN/TR, desktop and phone); no guest
run, no installed server. Nothing here is measured on a real system.

**What the owner sees.** A PHP site's PHP-FPM pool file and a Node site's
application unit file now follow the vhost's rule. The Configuration file page
lists every file CelikPanel writes for the site — `siteConfig.files.title`
"This site’s configuration files", one row per file ("nginx configuration",
"PHP-FPM pool (this site’s PHP process settings)", "Application unit (the file
that starts this site’s application)", glossed since 2026-10-11) with its state
("CelikPanel’s text, unchanged", "Edited outside CelikPanel", "Replaced outside
CelikPanel", "Not recognised as CelikPanel’s", "Missing", "Cannot be read or
replaced", "Cannot be replaced", "Can be replaced again", "State not known: the
server did not answer. Nothing was changed; choose Check again.") and its path — then one
section per file with the same states, the difference and the same choices
(keep mine, take CelikPanel’s, merge by hand; recreate; check again; write
CelikPanel’s text now). The pool's and the unit's sentences name their own
file and service (`siteConfig.php_pool.*`, `siteConfig.app_unit.*`): for
example "This file is not the text CelikPanel last wrote, so CelikPanel kept it
exactly as it is, with every line you added. Saving this site’s PHP settings or
switching its PHP version is refused until you choose below; PHP-FPM keeps
running the site with your file." Who acts: the server owner (an
administrator); nothing continues by itself.

**Where the owner's own settings go.**
- Pool: PHP-FPM has no separate place for a pool's own settings, so they are
  supported in the file itself (`siteConfig.php_pool.owner` "PHP-FPM has no
  separate place for your own pool settings, so they belong in this file.
  CelikPanel keeps a pool file that has your lines and asks before writing it
  again; the difference shows exactly which lines are yours."). A pool save or
  a PHP version switch on such a file is refused; the owner chooses on the page.
- Unit: the unit's systemd drop-in directory (`siteConfig.app_unit.include`
  "Put your own settings for this application in a .conf file in {dir} (a
  systemd drop-in: a small extra settings file systemd reads), then run sudo
  systemctl daemon-reload (systemd re-reads its files). CelikPanel never
  writes or removes that directory, and every change CelikPanel makes to this
  unit keeps your settings."). The unit's own comment says the same.

**The refusals** (each names the file in its `reason`; `detail` is the file's
state for `OWNER_EDITED` and `EXISTS`, the Agent's reason for `UNWRITABLE`
(for example `write_refused`) and for `502` (`config_refused` when the
service's own check refused the text, `reload_failed` when its reload did);
`MISSING` carries none):
- `409 SITE_CONFIG_OWNER_EDITED` `reason: php_pool` — on a pool save
  (`POST /api/v1/domains/{id}/php/pool`) or a PHP switch (`POST …/php`):
  `err.SITE_CONFIG_OWNER_EDITED.php_pool` "This site’s PHP-FPM pool file is not
  CelikPanel’s unchanged text, so CelikPanel kept it, with your lines, and did
  not apply this change. Nothing else was changed. On the domain’s
  Configuration file page, keep your file, take CelikPanel’s text (your file is
  kept as a dated copy), or merge the two by hand." Nothing was switched: the
  pool, the vhost and the site's PHP version stay as they were.
- `409 SITE_CONFIG_OWNER_EDITED` `reason: app_unit` — on a hosting change
  (`PUT …/hosting`) to or within a Node site whose unit was edited; the
  application keeps running with the owner's unit, the database keeps the
  previous settings and nothing is compensated (nothing was changed).
- `409 SITE_CONFIG_MISSING` (`php_pool`, `app_unit`): the file is gone; it is
  not recreated by a save or a change; "Recreate" on the page writes it.
- `409 SITE_CONFIG_UNWRITABLE` (`php_pool`, `app_unit`): a link, not an
  ordinary file, unreadable, or locked; the page names the protection. The
  page's "take" on a pool or unit whose protection the Agent measures now is
  answered the same way before anything is written (no dated copy), as for the
  vhost.
- `409 SITE_CONFIG_EXISTS` `reason: php_pool`: a PHP switch whose target
  version already has a pool file for the site; nothing switched.
- `502 SITE_CONFIG_SERVICE_REFUSED` (`php_pool`, `app_unit`): `php-fpm -t`, the
  PHP-FPM reload or `systemctl daemon-reload` refused CelikPanel's text, and
  CelikPanel put the previous file back with its mode and owner and reloaded
  the service again (since set12 only when the service's own check accepts
  the put-back configuration and the service ran before; see the twelfth
  record's corrections below). The answer carries `restore` (2026-10-11 correction;
  component-tested and mock browser; not measured on a real system):
  `confirmed` only when the Agent reports the put-back (read back) and either
  the reload after it held or the service was deliberately not reloaded (`service`
  says which; the twelfth record's corrections below); `unconfirmed` when the Agent says "rollback incomplete" or gives no
  restore fact (an older Agent). Unconfirmed, the sentence is
  `err.SITE_CONFIG_SERVICE_REFUSED.<kind>.unconfirmed` ("… CelikPanel tried to
  put the previous file back; whether it is in place is not confirmed — the
  server administrator checks the file on the server. …"), and an
  administrator also gets the Agent's own line in `details`; confirmed, the
  sentence says the previous file was put back. The same holds for the vhost's
  `502 SITE_CONFIG_NGINX_REFUSED` (`err.SITE_CONFIG_NGINX_REFUSED.unconfirmed`).
  The panel log names the service's message and the restore (`sudo journalctl
  -u celikpanel-panel | grep "site configuration"`).

**How work resumes.** Keep mine: the owner's file stays; saves and switches on
it stay refused while it is kept (the notice above the domain says so). Take
CelikPanel’s: the owner's file is kept as `<file>.celikpanel-backup-<UTC>`,
CelikPanel's text is written, PHP-FPM is reloaded (pool) or systemd reloaded
and a running app restarted (unit); the next save or switch then works. Merge
by hand: CelikPanel's text is in `<file>.celikpanel-pending`; copying it over
the file hands the file back. A pool's held text also keeps the values of the
refused save, so taking it applies them.

**Earlier releases' files.** A pool or unit without the header that is byte
for byte what v0.1.0-alpha.81 or alpha.82 wrote for the site (pool: the release's
creation identity and the values the file carries; unit: the same request) is
CelikPanel's: "It is exactly the text {release} wrote for this site’s pool, so
CelikPanel recognises it as its own. The next saved PHP setting writes it again
with CelikPanel’s header." Any other is "not recognised as CelikPanel’s" and
kept. The two releases differ: alpha.81's pool listened on
`/var/run/php/php<v>-fpm-<pool>.sock` owned by `www-data`, alpha.82's on this
host's socket owned by the web server's account; alpha.81's unit wrote `User=`
as asked, alpha.82's the web server's account that exists on the host. Pools
and units are not rendered at the Panel's start, so an adopted file keeps its
old bytes until its next write; site creation writes no pool or unit ledger
row (a row begins at the page's first read or at the first save, switch or unit
change), so a pool nobody has read is not yet in the Domains list.

**The Domains row and the notice.** The row's badge and the line above the
domain show the worst state of the site's files (unreadable > unwritable >
missing > edited / replaced / not recognised > not known > unchanged; the
vhost first on a tie). A file the Agent did not read (`unknown`, reason
`not_read` or `agent_does_not_report`) is not known to be CelikPanel's
unchanged text, so it outranks it (2026-10-11 correction; component-tested and
mock browser; not measured on a real system): the row's badge says
`siteConfig.list.badge.unknown` "A configuration file could not be read; state
not known" with `kind` naming the file, and the page lists it as "State not
known: the server did not answer. Nothing was changed; choose Check again."
(no notice above the domain for it). `kind` names the pool or the unit when
it decided the row; for a kept, missing, unreadable or unwritable file the
notice then
says so (`siteConfig.notice.php_pool.*`, `siteConfig.notice.app_unit.*`, for
example "This site’s PHP-FPM pool file was changed outside CelikPanel. CelikPanel
kept it and is waiting for your choice."). Since 2026-10-11 the unreadable and
unwritable notices end "The server administrator checks it; the reason is on
the domain’s Configuration file page." and the missing ones "Open the
domain’s Configuration file page to recreate it." The page's read records what it
observed for the pool and the unit (database only), so the row agrees with the
page after the page has been opened.

**For integrators.** `GET /api/v1/domains/{id}/site-config` keeps every
top-level field as the vhost's (a client that reads one file is unchanged) and
adds `files[]` — the vhost, then the pool of a PHP site, then the unit of a Node
site, each in the same shape with `kind` and its own `actions` — and
`overall_state`, `overall_kind`. A file the Agent did not answer for now is
`{"kind": …, "state": "unknown", "reason": "not_read", "actions": ["recheck"]}`;
the others are still shown. An Agent that does not have the read for a kind
answers `state: "unknown"`, `reason: "agent_does_not_report"`. `overall_state`
is the highest of the files' presented states (unreadable > unwritable >
missing > kept > unknown > managed_unchanged; the first file on a tie;
2026-10-11: `unknown` outranks `managed_unchanged`), `overall_kind` the file
that decided it. `POST …/site-config/{keep,take,recreate,apply}`
take `"kind": "php_pool" | "app_unit"` (absent: the vhost) with the same
digests; another kind is `400` ("kind is nginx_vhost, php_pool or app_unit"); a kind the site does not have is `409
SITE_CONFIG_NOT_APPLICABLE`. `apply` and the "protection removed" check work
per file as for the vhost (`protection_removed` is a ledger reason of any
kind). The Domains list's `site_config` gains `kind` (absent for the vhost); it
is built from the ledger rows only, so a file with no row is not in it. Version
pairing: the pool's two Agent calls are bound to the Panel's build commit and
there is no fallback to the older pool calls (`Agent.MigratePHPPool` is no
longer in the Panel's call policy); the unit's two calls (`Agent.InspectAppUnit`,
`Agent.ApplyAppUnit`) are gated the same way (2026-10-11; component-tested,
`cmd/agent/build_gate_contract_test.go`; not measured on a real system): an
Agent of another build answers "panel/agent build mismatch" and writes
nothing.

**Corrections from the twelfth native record (set12, 2026-10-11).** The
findings were measured in the twelfth record (Debian 13, Ubuntu 24.04, Arch;
`deploy/e2e/release-recovery/evidence/set12-20261011/`); the new code is
component-tested and checked in a real Chrome against the loopback mock; not
measured on a real system.
- *A pool that was not read reaches the Domains row* (cell U). Measured: the
  page answered the pool `unknown` / `not_read` after a 60 s read the Agent's
  pool lock held, while the row stayed `managed_unchanged`, because the row is
  built from ledger rows and a failed read wrote none. Now a failed read
  records an observation on the pool's or unit's newest ledger row (state
  `unknown`, the reason `not_read` with the error class `timeout`,
  `agent_unreachable`, `agent_error` or `render_input_unavailable`, or
  `agent_does_not_report` (an Agent without the method; no class), the time)
  and changes no digest, path or decision. The row then wears "A configuration
  file could not be read; state not known" with `kind`; its `site_config` adds
  `reason` and `read_error`, and the page's file adds `read_error`. The next
  read that answers replaces it. Only the newest row of the kind, and only when
  it is stored `managed_unchanged` (other than `protection_removed`) or
  `unknown`, changes: a row in any other state (owner-edited, replaced
  wholesale, unknown origin, unwritable, missing, unreadable) keeps that fact,
  and a `protection_removed` row keeps its reason. The record is made by the
  vhost page's read of the site's files (with its own 5 s context, because a
  timed-out read has used up the request's); the single-file choices (keep, take,
  recreate, apply) answer `SITE_CONFIG_NOT_READ` without recording. A file with
  no ledger row yet is still not in the list.
- *No reload after a put-back the service's own check refuses* (cell RP1).
  Measured on all three: `php-fpm -t` refused a take on a pool because of an
  owner's file elsewhere in the pool directory, the owner's pool was put back,
  and CelikPanel then reloaded PHP-FPM with that refused configuration; PHP-FPM
  ended `failed` (start limit) while the answer said "PHP-FPM keeps running
  with it". Now the put-back file is read back; a service that was not running
  before the operation is neither checked nor reloaded (`service:
  not_running`; a unit still gets the harmless `daemon-reload`, which is why
  its sentence says systemd has read the unit again); otherwise the service's
  own check runs on the put-back
  configuration (`php-fpm -t`; `nginx -t` for the vhost; for a unit
  `systemd-analyze verify`, 15 s limit, after that `daemon-reload`). Refused: the
  service is not reloaded and keeps the configuration it loaded before
  (`restore: confirmed`, `service: not_reloaded`, `service_reason:
  config_refused_elsewhere`, the check's line in `details` and `vars.line` for
  an administrator). Passed: it is reloaded (a unit's application:
  `try-restart`), `service: reloaded`. A reload that fails stays `restore:
  unconfirmed` (`service: reload_failed`), as does a put-back that could not be
  read back (no `service`). Without `systemd-analyze` a unit's
  application is not restarted (`service_reason: check_unavailable`; only a
  unit produces it). Every such 502 carries `service_active` (`true` for
  `active`, `reloading`, `activating`, `refreshing`; `false` for `inactive`,
  `failed`, `deactivating`; `unknown` for any other answer or none:
  `systemctl is-active` after the operation, 5 s limit). The sentences
  (`siteConfig.service.<kind>.<service>[.<service_reason>]`, screen
  catalogue, chosen when `restore` is `confirmed` and `service` is
  `not_reloaded` or `not_running`; the sentence naming `{line}` is used only
  when the answer carries `vars.line`, which only an administrator's answer
  does, otherwise the one without it; while the screen catalogue is not loaded
  the server's own sentence stands, the same words with the line in
  parentheses). Kinds `php_pool` and `nginx_vhost` produce three, `app_unit`
  four; these ten are every combination the code produces:
  - `php_pool.not_reloaded.config_refused_elsewhere`: "The previous file is
    back. PHP-FPM was not reloaded, because its configuration is refused by
    another file — PHP-FPM keeps running with the configuration it loaded
    before. Fix what the check names ({line}), then reload PHP-FPM yourself."
  - `php_pool.not_reloaded`: "The previous file is back. PHP-FPM was not
    reloaded, because its configuration is refused by another file — PHP-FPM
    keeps running with the configuration it loaded before. The server
    administrator fixes what PHP-FPM’s check names, then reloads PHP-FPM."
  - `php_pool.not_running`: "The previous file is back. PHP-FPM was not
    running before this change, so CelikPanel neither reloaded nor started it.
    Start PHP-FPM yourself, then choose again."
  - `nginx_vhost.not_reloaded.config_refused_elsewhere`: "The previous file is
    back. nginx was not reloaded, because its configuration is refused by
    another file — nginx keeps running with the configuration it loaded
    before. Fix what the check names ({line}), then reload nginx yourself."
  - `nginx_vhost.not_reloaded`: "The previous file is back. nginx was not
    reloaded, because its configuration is refused by another file — nginx
    keeps running with the configuration it loaded before. The server
    administrator fixes what nginx -t names, then reloads nginx."
  - `nginx_vhost.not_running`: "The previous file is back. nginx was not
    running before this change, so CelikPanel neither reloaded nor started it.
    Start nginx yourself, then choose again."
  - `app_unit.not_reloaded.config_refused_elsewhere`: "The previous unit file
    is back and systemd has read it again. The application was not restarted,
    because systemd-analyze verify refuses the unit — the application keeps
    running as it was started. Fix what the check names ({line}), then restart
    the application yourself."
  - `app_unit.not_reloaded.check_unavailable`: "The previous unit file is back
    and systemd has read it again. The application was not restarted, because
    the unit’s check could not be run on this server (systemd-analyze is
    missing or did not finish) — the application keeps running as it was
    started. Restart the application yourself once you have checked the unit."
  - `app_unit.not_reloaded`: "The previous unit file is back and systemd has
    read it again. The application was not restarted, because the unit’s check
    did not pass — the application keeps running as it was started. The server
    administrator fixes what the check names, then restarts the application."
  - `app_unit.not_running`: "The previous unit file is back and systemd has
    read it again. The application was not running before this change, so
    CelikPanel did not start it. Start it yourself when it should run."

  Who acts: the server administrator. `service: reloaded` has no new sentence:
  the earlier confirmed sentence is true then. The record's RP2 case (the owner
  stopped PHP-FPM) is now answered `restore: confirmed`, `service:
  not_running` instead of `unconfirmed`. The PHP version switch is only partly
  unchanged: its first step writes the target version's pool through the same
  write as any other and so gets this rule; its second step (removing the
  source version's pool) and the clean-up after a failure there still reload
  without the check, as before. Site creation's `WEB_SERVER_REFUSED_CONFIG` is
  answered only when nginx was reloaded with the earlier configuration.
  Three gaps of this block are closed in the alpha.83 candidate
  (component-tested; not measured on a real system):
  1. *How work resumes.* Every `not_reloaded` sentence above now ends with:
     "After that, choose again if you still want CelikPanel’s text." (Turkish:
     "Ardından CelikPanel’in metnini hâlâ istiyorsanız yeniden seçin.").
  2. *A service that is not running now.* When the answer carries `service:
     not_reloaded` and `service_active: false`, the sentence no longer says the
     service keeps running. The web chooses, in order,
     `<kind>.not_reloaded.check_unavailable.stopped` (only for
     `check_unavailable`), `<kind>.not_reloaded.stopped` (names `{line}`; an
     administrator's answer) and `<kind>.not_reloaded.stopped.plain`; `true`,
     `unknown` and an absent value keep the sentences above.
     `php_pool.not_reloaded.stopped`: "The previous file is back. PHP-FPM is
     not running now, so it was not reloaded; its configuration is refused by
     another file. Fix what the check names ({line}), then start PHP-FPM
     yourself. After that, choose again if you still want CelikPanel’s text."
     `nginx_vhost.not_reloaded.stopped` says the same of nginx.
     `app_unit.not_reloaded.stopped`: "The previous unit file is back and
     systemd has read it again. The application is not running now, so it was
     not restarted; systemd-analyze verify refuses the unit. Fix what the check
     names ({line}), then start the application yourself. After that, choose
     again if you still want CelikPanel’s text."
     `app_unit.not_reloaded.check_unavailable.stopped`: "… The application is
     not running now and CelikPanel did not start it, because the unit’s check
     could not be run on this server. Check the unit and start the application
     yourself. After that, choose again …". The `.stopped.plain` sentences
     (no line) say "The server administrator fixes what the check names, then
     starts …". While the screen catalogue is not loaded the server’s own
     sentence stands and still says the service keeps running (open).
  3. *A check that could not be run is not a refusal.* The Agent’s
     `systemd-analyze verify` (`cmd/agent/app_rpc.go`, `appUnitVerifyOutcome`)
     answers `check_unavailable` when the tool is missing, cannot be launched,
     is killed, does not finish in 15 s or exits non-zero without a word; only a
     non-zero exit with output is `config_refused_elsewhere`. The unit is then
     not restarted and the `check_unavailable` sentence (changed above) says
     the check could not be run and that the administrator checks the unit and
     restarts the application by hand.
- *Application unit PATH* (observation, Debian 13 run a). Measured: a bare
  `node …` start command exited 127 (`/bin/sh: 1: node: not found`) under the
  unit's `ExecStart=/bin/sh -lc '…'`, although the unit's `Environment=PATH=`
  already named the Panel's Node directory. The cause is an inference, not a
  measurement: that Debian's login shell reads `/etc/profile` and sets `PATH`
  again (`sh -l` reads it; no file of the record shows the profile). The unit
  now writes `Environment=PATH=<Node directory>:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin`
  (the Node directory is `/opt/celikpanel/runtimes/node/<version>/bin`, left
  out when the unit has no Node version; no longer the Agent's own PATH) and
  starts the command with `/bin/sh -c`: a shell stays because the start
  command is a shell command line, and no CelikPanel feature needs a login
  shell. Units alpha.82 and alpha.81 wrote are still compared exactly as they
  were written (`-lc`, the Agent's PATH); an adopted unit gets the new text at
  its next write. Not measured: the new unit has not run on a real system, so
  that a bare `node` now starts is expected, not shown; and an application
  that relied on directories the login profile added to `PATH` no longer
  gets them.
- *The answer to a choice is in view.* The record's real Chrome showed both
  restore banners drawn above the files list, outside the viewport after the
  click. The answer (a refusal or a finished choice) now scrolls itself into
  view when it appears (`block: 'nearest'`) and is a `role="status"`
  (browser-inspect batch10 shots `100p8`, `100p9`, desktop EN and phone TR).

**Corrections from the thirteenth native record (set13, 2026-10-11).** One
observation of the thirteenth record (`deploy/e2e/release-recovery/evidence/set13-20261011/`,
Observations) and one symmetry; component-tested; not measured on a real system.
- *A page read records what it sees on the vhost.* Measured: after a refused
  take the vhost's ledger row was `foreign` / `nginx_refused`; when the owner
  put CelikPanel's text back by hand, the page answered `managed_unchanged`
  while the Domains row kept "Configuration file: your choice needed" until the
  next write (the re-read path changed only a write-refused row). Now the
  Configuration file page's read (`GET …/site-config`, as its "check again")
  stores what it found on the vhost's row when the row says otherwise
  (`services.RecordSiteFileObservation`): the state (`managed_unchanged`,
  `owner_edited`, `foreign` or `unknown_origin`), its reason, the file's digest
  and the time; never the digest of what CelikPanel wrote, the pending text, the
  backup or the owner's decision. A `managed_unchanged` reading ends the row's
  reason of a refused change (`nginx_refused`, `config_refused`, …; only
  `protection_removed` on the same bytes, which offers "apply", stays). A kept reading keeps the
  row's reason while the file is the one the reason was recorded on (the refusal
  is about those bytes) and a certificate reason of a kept row; on other bytes
  the refusal is gone. A decision stays "current" only while the file's digest
  is the one it was made on, which the digest stored by the read decides. A
  refused replacement is still decided by the recheck; absent, unreadable,
  unknown and unwritable readings are not stored by this read. The pool's and
  the unit's rows already followed their reads (D-031 second step); the one
  gap left there, a `managed_unchanged` row that still carried a refusal reason
  on the same bytes, is closed. Row transitions covered by tests: refused take
  (`foreign` / `nginx_refused`) → owner restores the text → `managed_unchanged`,
  no reason, list row without the badge → owner edits again → `owner_edited`;
  a kept reading on the digest of the decision → decision current, on another
  digest → not current; `protection_removed` kept by a further read; the
  pool's `foreign` / `config_refused` → `managed_unchanged`.
- *`service` on a successful write.* The 200 answer of a take, apply or
  recreate whose write reloaded the file's service (the Agent's `Reloaded`)
  now carries `service: "reloaded"` and `service_active` (the Agent's
  `systemctl is-active` when it measured one, otherwise `"true"`: a reload that
  succeeded is a service that runs), the same words as the 502 answers, for all
  three kinds. A write that did not reload (outcome `unchanged`) carries
  neither. Additive; no new sentence: the finished choice's banner is
  unchanged. Measured before: the 200 of a successful take carried no
  `service` field and the reload was seen only in the journal.

### Observed by the owner on installed servers after the alpha.83 update (2026-10-12)

Observations, not changes. After the owner updated both installed servers to
v0.1.0-alpha.83 from the panel's own update screen on 2026-10-11, the owner
reported two screenshots on 2026-10-12 (English interface, one per server).
Nothing was measured in the lab for this entry, no text or screen was changed
for it, and it is not acceptance evidence. It is set against D-024 (the current
reason, who must act, the next action and how work resumes come before long
lists; a stopped operation is not also shown as in progress) and the
known-state rule.

1. **The setup page's stopped-run guidance, seen as designed (second
   server).** The setup plan had been reopened before the update and the final
   check never finished. The page shows, above the step list, the heading
   "Setup stopped: its plan was reopened" and a box that says it is not a
   failure, that nothing was undone and nothing continues by itself, which
   check was still waiting (verify the mail host name and its matching public
   DNS and reverse DNS (PTR) records), and the next action (review the plan and
   start it again; the final check then runs again). Technical details are
   collapsed under it, with a button "Review a revised plan". Every step reads
   "Completed" except the last, "Verify the prepared server", which reads
   "Stopped"; none reads "In progress". This is the fourth observation of the
   alpha.82 entry above (stopped and in progress together) resolved on an
   installed server: the reason, the waiting check, who acts and the next
   action stand before the steps. It rests on the owner's screenshot.
2. **An unmet prerequisite that only the owner can meet.** The waiting check
   needs the reverse (PTR) record of the server's address to name the mail
   host name. Read from outside on 2026-10-12, the record names a different
   host name, so the check will not pass until the owner changes it at the
   hosting provider, outside CelikPanel. The page's "Next" (review the plan
   and start it again) does not change that record, and this entry does not
   say whether the page tells the owner this; that was not reported and not
   read. An unmet prerequisite of the owner's, not a verified failure of the
   Panel.
3. **An outdated-status Dashboard (first server).** The "System services"
   card says "Unknown" with "Component status is outdated. Open Components to
   rescan." and the "Needs attention" box says that no certificate or firewall
   setting needs action and that the installed components were not checked
   recently. It names the reason and the next action and does not draw an
   unknown state as healthy. Reported without any error; whether the state
   cleared after a rescan was not reported.
4. **The sidebar's build id wraps mid-word (both servers).** The server
   information reads `CelikPanel · v0.1.0-alpha.83 · build 0447558e956d` and
   the 12-character id breaks after its third character ("build 044", then
   "7558e956d"), which can read as a different number. Cosmetic; open for the
   next release. Not reported: the full-screen licence page during the
   restart, the update notice against the card, the momentary licence page on a
   direct load of the setup address.

### Observed by the owner on installed servers after the alpha.84 update (2026-10-13)

Observations, not changes. After the owner updated both installed servers to
v0.1.0-alpha.84 from the panel's own update screen on 2026-10-13, the owner
reported two screenshots the same day (English interface, one per server). The
owner's message labelled the setup-page screenshot as the first server's; its
own sidebar names the second server, so they are recorded by what they show.
Nothing was measured in the lab for this entry, no text or screen was changed
for it, and it is not acceptance evidence. It is set against D-024 (the current
reason, who must act, the next action and how work resumes come before long
lists) and the known-state rule.

1. **The Dashboard card checks the components by itself (first server).** The
   "System services" card reads "5 / 5 running / installed", with no
   "Unknown" and no "Open Components to rescan", and the owner did not have to
   press anything. After the alpha.83 update, observation 3 of the entry above
   showed the same card saying "Unknown" with "Open Components to rescan", and
   the owner had rescanned by hand. This is the design of D-032 seen on an
   installed server, resolving that observation on the owner's screenshot. The
   "Needs attention" box says that nothing CelikPanel read needs action:
   certificates, the firewall and the installed components. Not reported: how
   the card looks while a scan is held or the Agent cannot be reached; no
   error and no licence page is reported for this server.
2. **The setup page is unchanged from alpha.83 (second server).** It still
   shows "Setup stopped: its plan was reopened" with the same box and step
   list: every step "Completed" except the last, "Verify the prepared
   server", "Stopped"; none "In progress". Expected, not a defect of this
   release.
3. **An unmet prerequisite that only the owner can meet, still outstanding.**
   The pending final check needs the reverse (PTR) record of the server's
   address to name the mail host name. Read through a public resolver on
   2026-10-13, the record still names a different host name of the owner's
   domain, so the owner's action at the hosting provider, outside CelikPanel,
   is still outstanding. The page's "Next" (review the plan and start it again)
   does not change that record, and this entry does not say whether the page
   tells the owner this. An unmet prerequisite of the owner's, not a verified
   failure of the Panel.
4. **The sidebar's build id still wraps mid-word (both servers).** The server
   information reads `CelikPanel · v0.1.0-alpha.84 · build f0157e6c8f16` and
   the 12-character id breaks after its third character ("build f01", then
   "57e6c8f16"), which can read as a different number. Cosmetic; open for the
   next release, unchanged. Not reported: the update's verification result
   inside the panel, the Agent's version, the full-screen licence page during
   the update.

### The final setup check while reverse DNS spreads, and after every check passes (2026-10-14)

**Observed by the owner.** On 2026-10-13 and 2026-10-14 the owner worked
through the final setup step, "Verify the prepared server", on the second
server (Frankfurt, v0.1.0-alpha.84). The final check waited for the reverse
DNS (PTR) name of the server's address. The owner had already changed it at the
VPS provider; the provider was still spreading the change and the public
resolver 1.1.1.1 still answered with the old name from its cache. Meanwhile:

1. The step read "Waiting for you". The box named the observed and the expected
   name and said to set it at the provider, and that setup checks again by
   itself. Nothing said that a change made at the provider takes time to reach
   public DNS, which resolver was asked, or that nothing more was needed in
   CelikPanel. The owner kept asking what to do.
2. After "Check requirements again", every check passed. The step then read
   "Waiting for requirements" under a static box, "These checks passed.
   Waiting for the server to confirm setup completion.", with no motion, the
   buttons still enabled and nothing saying that nothing needed to be done. The
   waiting run completed only on its next 20-second pass. In substance, the
   owner's words: this confuses people; they will not know what to do and will
   press things impatiently; if they must wait, make them wait or tell them
   clearly to wait; nobody waits two minutes while nothing seems to happen.

This is D-024's rule that the current reason, who must act, the next action and
how work resumes are said, and that waiting is not shown as passive or as
the owner's task when it is not. No schema, ledger or version transition; the
execution JSON is unchanged.

**What changed.**

- **A. The run finishes on the owner's passing check.** The setup runner's
  20-second wait while waiting also ends on a per-panel wake signal (a buffered
  channel of one). Only the owner's explicit check, `GET /api/v1/setup?check=1&manual=1`,
  sends it, and only when every check passed while the latest run waits at its
  final verification. The handler neither completes setup nor starts a
  mutation; the runner rechecks and completes in its own single pass. Page
  polls do not send `manual=1`. The unattended 20-second cadence is unchanged.
- **B. Finishing is shown as active and bounded.** After a passing check the
  heading and the final step read "Finishing setup", with a spinner on the step
  and beside the sentence "Every check passed. The panel is completing setup
  now, and you do not need to do anything. This page updates by itself when it
  is done." The page reads the operation every 1.5 seconds instead of 3. It
  ends when the run leaves the final check, or when the run itself records a
  newer, different unmet result, which is then shown. After 60 seconds without
  confirmation the page says the result is not known (not a failure), to reload
  the page, and that if it persists the setup run may have stopped and
  `sudo systemctl restart celikpanel-panel` resumes the same setup at its final
  check without repeating finished steps; "Check requirements again" and
  "Reload this page" are offered. The passive "These checks passed…" string is
  removed.
- **Edit plan is not offered while finishing.** It is the one control on that
  step that stops the run. It and its help line return with the 60-second
  notice or when the run waits again; its behaviour is unchanged.
- **C. Waiting for reverse DNS is said as such.** A final check waiting only on
  a reverse DNS mismatch reads "Waiting for reverse DNS" instead of "Waiting
  for you"; a plan correction open beside it still reads "Waiting for you". The
  guidance adds: "A change made at your server provider can take from a few
  minutes to several hours to reach public DNS, because DNS resolvers keep the
  old name until their saved copy expires. Once you have made the change, you
  do not need to do anything more in CelikPanel."
- **D. A stale first resolver no longer decides.** In the Agent's mail identity
  lookup, a PTR answer that is not the expected name (or no PTR) also asks the
  next resolver. Any resolver that returns the expected name with a matching
  forward A/AAAA record proves the identity. Otherwise the first observation is
  reported as before, preferring a PTR that names the host but whose forward
  record does not match yet. A matching first answer asks nothing more.

**Evidence.** Commits `a94f83cb0`, `febbe09e3`, `c714238d6` and `e358ebe3c`.

- New Go tests:
  - the stale-resolver cases (`TestMailDNSIdentityAsksNextResolverWhenFirstAnswerIsStale`, six cases);
  - the manual check completing a waiting run well before the 20-second
    interval, while a plain check read and an operation read wake nothing,
    complete nothing and start no mutation. A negative control with the flag
    renamed failed after 5.6 seconds.
- New web tests (`web/tests/setup-finishing-mounted.test.mjs`, English and
  Turkish), whose Edit plan checks fail against the screen without that change:
  - finishing with spinners, no "Check requirements again" or Edit plan, 1.5-second
    reads, and completion with no click and only GET requests;
  - the 60-second fallback;
  - a newer unmet result ending finishing.
- Updated final-check tests cover the reverse DNS label and wording.
- Counts:
  - `npm test` 1348 of 1348; `npx tsc --noEmit` clean;
  - `go test ./cmd/panel/...` 1538 tests and 1662 subtests passed, 6 skipped;
  - `go test ./cmd/agent/...` 1798 tests and 2822 subtests passed, 29 skipped, 0 failed.

The Go runs were in the WSL guest `CelikPanel-S2-Debian`. That guest is itself
a running CelikPanel host (BIND active, a `celikpanel` group, a live Agent
state root), and as is the Agent package fails 19 tests on this branch and on
`e3c8f735a` alike. The Agent count above was measured in a private mount
namespace that showed the tests a clean host: empty directories over
`/var/lib/celikpanel-agent-private` and `/run/celikpanel`, and an `/etc/group`
without `celikpanel`; the guest itself was not changed.

**Open.**

- The resolver that answered is not named on the page, because the Agent does
  not report it.
- Change D takes effect only after the Agent is updated. Until then a stale
  first resolver can still read as a mismatch, although the wording above now
  covers that wait.
- If the runner's own recheck after a passing check finds exactly the same
  unmet result as before, the page cannot tell it from no recheck yet. It then
  ends at the 60-second "not known" notice rather than at once.
- No installed server was changed, and nothing here is acceptance on an
  installed server.

### Waiting screens that look idle: the owner's rule and an audit of the waiting states (2026-10-14)

**Observed by the owner.** After the report in the entry above, the owner set
a rule on 2026-10-14 for every screen. In substance:

- a screen that makes the user wait either visibly waits (motion, with the
  controls that would interfere disabled) or says plainly that nothing needs
  to be done and that it updates by itself, and it finishes promptly;
- a static waiting sentence beside enabled buttons is a defect: nobody waits
  two minutes in front of a screen that looks idle;
- a screen never says "Waiting for you" when the owner's part is already done,
  for example while a change made at a provider spreads.

This is D-024 (the current reason, who acts, the next action and how work
resumes) applied to waiting, and D-032 (the panel looks by itself and does not
ask the owner to press a button to learn a state it can read). No schema,
ledger or version transition; one additive answer field and three additive
profile fields (below).

**Audit.** The web interface was read, from source, for every state in which a
page waits for the server, a background operation, a poll, a provider, the
licence or an external check: 37 states across setup (the phases other than
the final check), the Components and component pages, the Dashboard, the
licence and access layers, the panel update flow, domain certificates and
HSTS, DNS, imports, PHP, backups and the sidebar build stamp. Verdicts: 18
already met the rule, 16 did not and were changed here, and 3 did not and are
left open (below). Every row was read from code with a file and line; none was
measured on an installed server.

**What changed.**

- **Setup, reconnecting after a lost read, and the planned certificate
  restart.** A spinner beside the sentence. The sentence now says that the page
  asks the server again every few seconds by itself and that nothing needs to
  be done; it used to ask the owner to press "Reconnect to this operation". After 60 s the spinner
  stops and the page says the result is not known (not a failure), that it
  keeps asking, and how to check the panel on the server
  (`sudo systemctl status celikpanel-panel`, then
  `sudo systemctl start celikpanel-panel`), with "Reload this page".
- **Setup, "Check requirements again" and "Use this connection and continue
  setup".** A spinner while the request runs.
- **Components firewall banner (O4 and O5 of the alpha.84 notes).** A coded
  answer is said in the page language (`err.AGENT_UNREACHABLE` on the Turkish
  page instead of the server's English sentence), and the banner reads the
  firewall again with each scan the page receives.
- **Dashboard "Needs attention" (O6).** When one of its reads was refused with
  `AGENT_UNREACHABLE`, the notice names the Agent and the owner's commands
  (`err.AGENT_UNREACHABLE`) instead of "this does not mean something is wrong".
- **Dashboard Mail stacks card.** It follows the page's own check: checking
  (with a spinner), held by a change, could not check, or not checked recently.
  "Open Components to rescan" and "…rescan before trusting mail status" are
  removed.
- **Mail profile text.** Names and descriptions come from the catalogue by
  profile id. The Panel now types its blocked and warning sentences
  (`blocked_code` with `blocked_vars`, and `warning_code`, beside the old text,
  which stays for older pages), and the page says the code in its language.
  Three server sentences no longer say "run a fresh scan" or "run another
  scan"; they say that the next component check verifies the state. The last
  attempt's error keeps the server's words behind "The last attempt reported:".
- **Server-change pauses** (Components banner, Dashboard firewall dialog).
  They add "This page checks again every few seconds and lifts this pause by
  itself; you do not need to reload it." The unverified state no longer asks
  for a page reload. A component page's install dialog read readiness once; it
  now reads it every 5 s while it is open (GET only).
- **Buttons that ran a long request behind a disabled, static label**
  (domain certificate issue, activation retry and upload, panel certificate,
  zone publish, PHP version, import inspection and run, repository enable,
  version removal). The button's spinner for the length of the request.
- **HSTS retirement (clock rule).** The domain SSL answer adds
  `settings.hsts_retire_remaining_seconds`: the time left on the server's clock
  when the answer is written; `hsts_retire_after` is kept. The page dates the
  end from the moment it received the answer and no longer compares its clock
  with the server's stamp. An older Panel without the field keeps the old rule.
- **Sidebar build id.** "build" and the 12-character id stay one unit, so the
  line no longer breaks inside the id; the full id is in the title and in the
  screen-reader text.
- **Lab tools.** The mock answers the licence access check with
  `valid_for_seconds`, as the Panel does, and has a `clockSkew` control; the
  cold-load tools for sets 9 and 11 plan their timed click on the page's
  deadline.

**Evidence.** Commits `2e273cc55` to `1c5454c53` (thirteen, without
`a87ce0b97`, which is not part of this work).

- Web, mounted tests per change: the setup reconnect and its bounded notice
  and the check buttons; the Components firewall banner in Turkish and its
  re-read; the Dashboard attention notice with the Agent; the mail card's
  states and typed text; HSTS with the server's clock behind and ahead and an
  older Panel; the certificate, zone, PHP and import spinners; the install
  dialog's re-read; the Components readiness banner. Each failed against the
  screen before its change. The repository and version-removal buttons have a
  source check only; the build stamp is rendered from source and fails with the
  old class.
- Web, the code list: a test reads `mailProfileTextCodes` from the Panel's
  source and requires an English and a Turkish sentence for every code, with
  the same values and no scan wording.
- Go: `TestStampHSTSRetireRemaining`,
  `TestDomainSSLAnswerCarriesHSTSRetireRemaining`,
  `TestMailProfileTextCodesAreListed` (every constant of the code type is in
  the list), `TestMailProfileViewTypesItsSentences`.
- Counts: `npm test` 1375 of 1375; `npx tsc --noEmit` clean; the English and
  Turkish key sets are equal in all five catalogue pairs;
  `go test ./cmd/panel/...` 1542 tests and 1665 subtests passed, 6 skipped,
  0 failed (WSL guest `CelikPanel-S2-Debian`). The Agent package was neither
  changed nor run.
- The lab mock was measured by hand on a local port: 59.2 s left for an active
  licence; with `clockSkew` −420 the stamp moved 420 s and the time left stayed
  59.1 s; a missing licence answered 0.

**Open.**

- **Row 16, the component operation lock after a lost connection:** a WifiOff
  icon without motion, retrying every 3 s with no bound; reload is offered.
  Needs an owner decision on the bound and its wording.
- **Row 25, the panel update card's readiness:** the owner presses Retry to
  learn whether the server is free. Needs an owner decision; automatic reads
  would redraw the card's checking state each time.
- **Row 35, a domain's "DNS update is spreading":** rightly not the owner's
  task, but not read again by itself. Needs an owner decision on the cadence of
  external DNS lookups.
- **Templated text.** `component_not_installable` does not carry the platform
  detail, which only the old text has, and a requirement that names a role
  rather than a service is shown as the role's token. Server sentences outside
  the mail profiles still say "rescan" (the cached-state refusal in
  `managed_service_handlers.go`, the offering states in `store_backend.go`).
- **Lab tools.** The cold-load tools were changed but not run; they need a
  guest run.
- Nothing here was measured on an installed server or in a native record, and
  it is not acceptance evidence. No installed server was changed.

**Rows 16, 25 and 35: decided and done (2026-10-14).** The owner decided the
three rows left open above; they are now done in source, with mounted tests,
and not measured on an installed server.

- **Row 16** (`8e68b3ce2`). While the connection is lost the component
  operation lock shows a spinner beside "Reconnecting…" and says that the page
  asks the server again every few seconds by itself and nothing needs to be
  pressed. After 60 s without a usable answer the spinner stops and the lock
  says the result is not known yet, that this does not mean it failed, that the
  server keeps the operation's record, and how to check the panel on the server
  (`sudo systemctl status celikpanel-panel`, then
  `sudo systemctl start celikpanel-panel`); "Reload page" stays. The reads go
  on every 3 s and the global lock stays. A recorded failure keeps its own
  wording.
- **Row 25** (`3abbe3f76`). While the panel update card says the server is
  busy it reads readiness again every 5 s: GET only, one read at a time, only
  while the tab is visible, without drawing its checking look. The busy text
  stays until a read says ready; a read that could not verify keeps what is
  shown. `services.mutationReadiness.autoResume` stands under the busy text and
  Retry stays. The reads stop when the tab is hidden and when the card leaves
  the busy state. Nothing in them starts or admits an update.
- **Row 35** (`0ad26074d`). While a domain's DNS change spreads and the tab is
  visible, the connection card checks again every 30 s with the GET that
  "Check again" sends, for at most 60 checks (30 minutes of a visible page). It
  says that a change at the provider can take from a few minutes to several
  hours to spread, that the page checks by itself and nothing needs doing, and
  when it last checked (the answer's `checked_at`, else the moment the page
  received it; never compared with the browser's clock). Then it stops and says
  that the change was still spreading at the last check, that this is not a
  failure, and to use "Check again" or come back later.
- Counts: `npm test` 1386 of 1386 (eleven new tests: nine mounted ones, each
  failing against the screen before its change, and two wording checks);
  `npx tsc --noEmit` clean. No Go was changed or
  run.

### Installed servers after the alpha.85 publication: what the owner reported (2026-10-15)

The owner updated both installed servers to v0.1.0-alpha.85 from the panel's own
update screen and reported what the screens showed. Written 2026-10-15 at
09:58Z. Nothing was measured by the release preparer on an installed server for
this entry, no text or screen was changed for it, and it is not acceptance
evidence. It is set against D-024 (the current reason, who must act, the next
action and how work resumes come before long lists; an unknown result is not a
failure), D-033 (a screen that makes the owner wait shows that it waits, or says
that nothing needs to be done) and the known-state rule.

Source: the owner's six screenshots and message of 2026-10-15, received about
07:00Z. The owner started both updates from the panel's own update screen and
touched nothing else on the servers; the release preparer did not update,
connect to or measure them. Written 2026-10-15 at 09:58Z. Everything below is
the owner's observation and an outside read; it is not acceptance evidence and
closes no P0 item.

(a) **Both servers run v0.1.0-alpha.85.** The Settings → CelikPanel updates page
    shows "Current version v0.1.0-alpha.85" and "Current commit
    36c33c4531ee6c1306d324db7a666403176f3bf7" on Frankfurt (72.62.38.15, Debian
    13, kernel 6.12.107+deb13-amd64, uptime 36 d 12 h) and on Boston (2.25.80.4,
    Ubuntu 24.04.4, kernel 6.8.0-139-generic, uptime 37 d 14 h). The sidebar
    reads "CelikPanel · v0.1.0-alpha.85 · build 36c33c4531ee" on one line on
    both: the mid-word wrap seen on alpha.84 is gone. This is the first
    observation of that fix on an installed server; set16 had read it only in a
    lab.

(b) **Frankfurt, during its update: a problem-looking notice for an expected
    restart.** Before the target details (Target version v0.1.0-alpha.85,
    Sequence 85, Package size 66146417 bytes, SHA-256 `cb6424b7…`) the update
    page showed a warning-coloured notice, "The state of the update to
    v0.1.0-alpha.85 could not be read just now, so it is not known whether it
    has finished. The update notice reads it again by itself. Do not start
    another update.", and at the same time a toast, "CelikPanel updates — The
    state of this update could not be read just now, so whether it is still
    running or has finished is not known. This notice reads it again by itself;
    do not start another update. The connection was interrupted; the panel may
    be restarting. The same operation will be tracked. Navigate; updates locked.
    v0.1.0-alpha.85 · T+02:59 · ID f142f0a883f393df25bda7927dfb2c70". Then the
    page reported the update done and the version changed. The owner's words in
    substance: this looks like a problem message although nothing is wrong,
    because the panel is restarting as part of the update; a less alarming
    message is right while the operation is doing what it said it would, and the
    problem wording belongs only to a real problem. Recorded as an owner
    observation. The text is honest about an unknown result (D-024: an unknown
    result is not a failure); what the owner objects to is how it is presented
    inside the update's own expected restart window, and that two surfaces say
    the same thing.

(c) **Open for the next release (D-033, D-024): calm progress during the
    expected restart.** During the update's own expected restart window the page
    should show calm progress ("the panel is restarting as part of the update;
    this page reconnects by itself") with the T+ counter. The warning surface
    and the "not known" wording should appear only after the expected window
    passes or on a verified failure. One notice, not a banner plus a toast
    saying the same thing. Where to look, each checked to exist on this branch
    at the time of writing: `web/src/components/SystemUpdateOperation.tsx` (the
    `disconnected` flag, set to true by reads that fail with
    `panelUpdate.connectionLost` at lines ~550 and ~599 and by the status reads
    at ~1135–1144, and used at ~1920; the `phase: 'unknown'` view at ~1550–1596;
    note that `NOT_FOUND_GRACE_MS` at line 55, 120000 ms, is the grace for an
    exact 404 only, not for a lost connection); the watchdog constant
    `SYSTEM_UPDATE_BLOCKING_DEADLINE_MS` (2 minutes) in
    `web/src/lib/systemUpdateWatchdog.ts` line 6; and
    `web/src/components/PanelUpdateCard.tsx` (line ~382 picks
    `panelUpdate.card.unknown`, text at `web/src/i18n/screens/server/en.ts` line
    1130; the toast text matches `panelUpdate.tracking.unknown`,
    `web/src/i18n/en.ts` line 160). Not traced for this record: which component
    raises the toast, and how long the restart took in total (the toast showed
    T+02:59 when captured).

(d) **Boston's Dashboard after the update.** System services "5 / 5 running /
    installed" with nothing pressed. Mail stacks "Partially installed — Webmail:
    Some components are already present. Installing this profile completes the
    full plan without removing the services already in place." (the typed
    warning text of this release, `partly_present`). Needs attention: "Nothing
    CelikPanel read needs action: certificates, the firewall and the installed
    components." Before the update (alpha.84, the same morning) Boston's Needs
    attention had shown "Part of this server's state could not be read, so this
    list may be incomplete…" with a Try again / Retry button; after the update
    the read succeeded. The cause of the earlier failed read is not known (not
    reported, not measured).

(e) **Frankfurt's Dashboard right after the update.** System services "Checking
    components…" with a spinner; Mail stacks chip "Checking…" with "Checking
    components…"; Needs attention "No certificate or firewall setting needs
    action. The installed components are being checked…". These are the checking
    states of this release, seen on an installed server for the first time. The
    result after the check was not captured.

(f) **Frankfurt's setup final step, before the update (alpha.84).** It still
    read "Waiting for you", with the PTR of 72.62.38.15 read as
    server1.celikhost.com, while every public resolver and both provider name
    servers answered mail.frankfurt.celikhost.com from the release preparer's
    vantage point (44 of 44 queries at 06:44Z). The state after the update is
    not yet reported.

(g) **Not reported:** the full-screen licence page during the update; the
    Agent's version; the output of `postconf -n >/dev/null`. Each is "not
    recorded", not "worked" and not "failed".

(h) **"Recent activity" still shows raw audit ids** on both Dashboards
    (`server.setup.child:nginx`, `server_setup_mail_enrollment_requested`): O3
    of set16, confirmed on installed servers. Open, unchanged by this release.

What this entry does not say: it does not say the update screen is wrong about
the state it could not read (the text is honest, and the update completed); it
does not say what the licence page, the Agent's version or `postconf -n
>/dev/null` showed; and it does not say how Frankfurt's setup final step reads
after the update. The first measurement of the two screens the release changed
("Finishing setup" and the update card's busy state) has still not been made
natively; the owner's observation (b) is of the update screen's unknown state
during the restart, not of the busy state this release changed.

### The update's own restart shown as calm progress, and one notice instead of two (2026-10-15)

**Observed by the owner.** During the real update of the second installed
server from v0.1.0-alpha.84 to v0.1.0-alpha.85 (2026-10-15), while the panel
restarted as the update's own plan says it will, the update page showed a
warning-marked "The state of the update to v0.1.0-alpha.85 could not be read
just now, so it is not known whether it has finished…" and, at the same time,
the corner notice said the same thing with "T+02:59". The update then completed
normally. In substance, the owner's words: this looks like a problem although
nothing is wrong; while the operation does what it said it would, a less
alarming message is right, and the problem wording belongs to a real problem
only. This is D-033 (expected waiting is shown as progress; the "not known"
wording comes after a bound or on a verified failure) and D-024 (a verified
failure, an unmet prerequisite and an unknown result stay apart). No schema,
ledger or version transition; no Go change.

**Cause, as found in the code.** Every status read that lost the connection set
the followed update's phase to unknown at once
(`systemUpdateOperationPhase(outcome.operation)` called with no record, in
`SystemUpdateOperation.tsx`; the function is in `lib/systemUpdateTracking.ts`),
with
no notion of the restart the update plans. The Panel's status answer knows only
queued, running (with "verifying" once the new Panel answers), succeeded and
failed; the Agent's updater, which restarts the Panel and the Agent, runs while
the record is running. After the two-minute navigation lock
(`SYSTEM_UPDATE_BLOCKING_DEADLINE_MS`) the corner notice is drawn on every
page, so on the update page the card and the corner notice both said it.

**What changed.**

- A read that loses the connection (or meets a 5xx) after the server last said
  this exact request is active (the start was accepted, or a read answered
  queued or running) is the phase "restarting": a spinner, "The panel is
  restarting as part of the update. This page reconnects by itself; nothing
  needs to be pressed.", the T+ counter, and the update lock unchanged. While
  it lasts the page reads at most every 3 s, so it reconnects promptly.
- The warning mark and the "not known" wording appear only after the window:
  6 minutes from the update's start, and at least 2 minutes from the first lost
  read. Under the unknown line the notice then says that the panel has not
  answered for longer than an update normally needs, that this does not mean
  it failed, that the server keeps the record and the notice keeps reading, and
  what the owner checks (`sudo systemctl status celikpanel-panel`). A verified
  failure is a terminal outcome and keeps its own wording. "Do not start
  another update" stays.
- One notice: while the update card is on screen it carries the T+ counter and
  the ID, and the corner notice is not drawn for a followed update; on other
  pages the corner notice is the one notice. A known outcome keeps the corner
  notice. The card's unknown line now says "This page reads it again by
  itself".

**The bound and its source.** set16
(`deploy/e2e/release-recovery/evidence/set16-20261014/*/upd84-good-a/driver/steps/12-owner-start`
and `13-track`): a good update alpha.84 → alpha.85 took 51 s on Debian 13
(start 22:55:07Z, `update_verified` 22:55:58Z) and 48 s on Ubuntu 24.04, with
the Panel's API unanswered for at most 32 s and 25 s; the lab served the archive
from a local origin. The owner's real update still had no answer at T+02:59.
The window is about twice the longest of these (2 × 3 min); the 2 minutes from
the first lost read are about four times the longest measured outage, for a
restart that begins late in a slow update.

**Evidence.** Web: `tests/update-restart-notice-mounted.test.mjs` (13 tests:
the read classification and the window, the wording in both languages, the
mounted card in the restart and past the window, the single-notice rule, and
the provider's wiring as a source check), each failing against the previous
card, provider or library; `npm test` 1404 of 1404 at that commit;
`npx tsc --noEmit` clean. The provider itself is not mounted in a test (it
needs IndexedDB, Web Locks and the authentication signal); it was run in a
real Chrome against the lab mock (browser-inspect batch 13, `u86restart`):
1280×800 and 390×844, English and Turkish, light and dark, 24 states. In the
restart: spinner, no warning mark, no corner notice on the update page, the
corner notice calm on Domains; past the window (the page's `Date.now` moved
7 minutes ahead on the test side): the warning mark and the unknown wording;
no horizontal overflow.

**Not measured.** No native run and no installed server reached this code; the
window rests on two lab updates and one owner observation. A real update whose
restart outlasts 6 minutes from its start would show the unknown wording while
still being normal.

**Also in this candidate (2026-10-15).** Fifteen smaller corrections from the
open items of the alpha.85 notes and two from the candidate's own native records
(items 16 and 17), each with tests that fail against the previous source. No schema, ledger or version transition; nothing was measured
natively or on an installed server; no P0 item is closed or advanced.

1. **The page's language attribute** (set16 O1). The i18n provider sets
   `document.documentElement.lang` to the language the page is drawn in: the
   target language on the boot screen, and after a switch only once the new
   catalogue has arrived (`d2c0add01`; `tests/document-language.test.mjs`).
2. **Component names in the interface language** (set16 O2). Every catalogue id
   (`internal/core` ManagedServices) has an EN and TR display name
   (`services.component.name.<id>`; product names stay, "Firewall engine" is
   "Güvenlik duvarı motoru", the certbot and cron names are translated); the
   ids are unchanged, and an id the page does not know keeps the server's name.
   Used on Components, its dialogs, the component page, setup's component step
   and the Dashboard's stopped-service line; the cron and firewall-engine
   guidance name the row as the page shows it (`151969774`;
   `tests/component-names.test.mjs` reads the ids from the Go catalogue).
3. **Recent activity in sentences** (set16 O3; seen on both installed servers,
   (h) above). `cmd/panel/audit_actions.go` lists the 179 action names the
   Panel writes; a Go test derives them from the source of every
   `INSERT INTO audit_logs` (go/ast, following parameters per call site,
   closures, locals, concatenation, `fmt.Sprintf` and the service-operation
   writer) and fails on a missing or a stale name; one unreachable shape is
   exempted with its reason. `web/src/lib/auditAction.ts` says each name in EN
   and TR with the target as `{target}`; an unknown action is humanised, never
   shown as its id (`8a5f299fa`; `tests/audit-actions.test.mjs` reads the Go
   list).
4. **No server sentence asks for a rescan** (D-032; alpha.85 "Templated
   text"). The refusal of an unverifiable stored component record
   (`SERVICE_STATE_UNVERIFIED`, already typed) says that CelikPanel checks the
   components again by itself, and the Dashboard and the Components page now
   answer that code with their conditional check (a read; once; no toast; a
   failed check keeps "could not check"). The Store's three
   `component_state_*` sentences (typed by `blocker_reason`, localised by the
   server) say that the check runs while an administrator has the Dashboard, the
   Components page or a component's page open, and to open the Store again
   after it (`cd2275e47`; the third page added in `21f07e7a8`).
5. **The platform in `component_not_installable`** (alpha.85 "Templated
   text"). `blocked_vars.platform` names a verified package ecosystem
   ("Debian/Ubuntu (apt)", "Arch Linux (pacman)", "Fedora/RHEL (dnf)"); an
   unverified platform or an older Panel keeps the shorter sentence
   (`80d763949`).
6. **The resolver behind the reverse DNS sentence** (alpha.85 "The resolver
   that answered is not named"; (f) above). The Agent's mail health answer has
   two additive fields, `reverse_dns_resolver` and
   `reverse_dns_resolvers_disagree`; the Panel passes them as
   `resolver`/`resolvers=disagree`, and setup's final check names the resolver
   and, when they disagree, says so (four new EN/TR sentences). An older Agent
   sends neither and the previous sentence stays; the field reaches a server
   only with an Agent update (`e2c630faa`).
7. **A tab shown again reads at once** (D-033 rule 6). The update card's quiet
   readiness re-read and the spreading domain's re-check read once immediately
   when the tab is shown, as `lib/visibleReads.ts` does; a read in flight is
   that read; GET only (`1abe1717d`).

Counts at `1abe1717d`: `npm test` 1435 of 1435; `npx tsc --noEmit` clean;
`go test ./cmd/panel/... ./internal/transport/...` 1585 tests and 1688
subtests passed, 6 skipped, 0 failed; `go test ./cmd/agent/...` 1799 tests and
2829 subtests passed, 29 skipped, 0 failed (WSL guest `CelikPanel-S2-Debian`,
the Agent in the clean mount namespace of the 2026-10-14 audit entry).
8. **Component descriptions in the interface language.** Every catalogue id has
   an EN and TR one-line description (`services.component.description.<id>`;
   "Intrusion Prevention" is "Saldırı önleme"), said by `componentDescription`
   beside `componentName` on the Components rows, the install and uninstall
   dialogs and the search; an unknown component keeps the server's text
   (`ef7690fc0`; `tests/component-names.test.mjs` reads the descriptions from
   the Go catalogue).
9. **The system actor in Recent activity.** The reserved actor `system` (the
   Panel writes it for an action without a signed-in user) is said "System" /
   "Sistem" on the Dashboard and the audit log; any other name is shown as it
   is. `ValidateUsername` does not reserve the name, so a user literally named
   `system` would also be translated; the server sends no separate marker
   (`4372fc86e`).
10. **`err.SERVICE_STATE_REFRESH_FAILED` without a button** (D-032). It says
    that the page assumes neither the outcome nor the state and that
    CelikPanel checks the components again by itself while the Dashboard or
    the Components page is open, as `SERVICE_STATE_UNVERIFIED` does
    (`d2b58e7e9`). The page's own `services.stateUnverifiedHint` banner still
    says "Run Rescan"; it is not changed here (item 12 changes it).
11. **A role in a mail-profile requirement** (`component_requires`). `required`
    can hold a role token (`web-server`, `smtp-server`, `imap-server`,
    `spam-filter`, `dns-server`, `kv-store`: the catalogue's `ConflictGroup`
    values) next to component names. The page says each role by its display
    name (`services.mailProfiles.role.<token>`, EN/TR); a role it does not
    know is said as words, never as the token (`0a81043cf`; the test reads the
    roles from the Go catalogue).

12. **`services.stateUnverifiedHint` without a button** (D-032). The banner for
    an action whose outcome is unknown no longer says "Run Rescan". It says the
    action may have completed, that component changes stay locked for now, that
    CelikPanel checks the components again by itself each time the page is
    opened once its last check is a few minutes old, and that the lock lifts
    when that check shows the new state. That is what the load flow does
    (conditional scan, `AUTO_SCAN_MAX_AGE_SECONDS`); there is no timer, so the
    sentence does not promise one. EN/TR; the test pins the words and the
    constant it rests on.
13. **`system` is reserved as a username.** `auth.ValidateUsername` refuses
    `system` in any letter case (`ErrReservedUsername`), so a person cannot take
    the audit actor the Dashboard says "System". Every path that takes a
    username from a person goes through it (account creation, team-member
    creation and rename, the admin CLI and its prompt; the demo-mode seed
    creates three fixed accounts, none named `system`, without it). The two HTTP
    paths answer `400 USERNAME_RESERVED`
    (typed; EN/TR sentence `err.USERNAME_RESERVED`); the CLI prints its usual
    invalid-name message. No migration or seed creates a user named `system`;
    an existing row is not touched, and a team member who already has the name
    can still be edited while the name is unchanged. Not done: the audit log
    does not store an actor kind, so a pre-existing `system` row would still be
    drawn as "System" (it cannot arise from this Panel).
14. **A component's own page checks by itself on an unverifiable record**
    (D-032, D-033). On `/components/<id>` a `503 SERVICE_STATE_UNVERIFIED` answer
    was the generic "This component's record could not be read" whose Retry
    kept failing until the Dashboard or the Components page ran its check. The
    page now answers that code as they do: one conditional
    `POST /api/v1/managed-services/scan?max_age_seconds=300` (a read), shared
    by everything on the page (the reloaded-page lookup, the sections, the
    header), no toast, then the record is read again. While it runs the page
    says so in a quiet line ("CelikPanel is checking the components now ...
    you do not need to do anything") with no Retry. A failed check keeps the
    existing "could not check" state and is not asked again by itself. A check
    held by a change in progress (409 `server_setup_busy` /
    `service_operation_busy`) says so and resumes by itself, as the Dashboard
    does: while the held state is on screen the page reads
    `GET /api/v1/host-mutation-readiness` (reads only; every 5 seconds, only
    while the tab is visible, one at a time, one poll however many readers the
    page has) and, when that read goes from busy to ready, asks for the record
    once more (one follow-up check, no loop). A change the poll never sees as
    busy, or a server that stays busy, leaves the held state in place; Retry
    stays and asks at once. A refusal that returns after a successful check is
    not checked a second time. Any other refusal is unchanged (negative
    control). `component.checkHeld` no longer tells the person to press Try
    again: "This page checks again by itself when the change finishes; Try
    again asks now." `err.SERVICE_STATE_UNVERIFIED` and
    `err.SERVICE_STATE_REFRESH_FAILED` now name the third place: "while the
    Dashboard, the Components page or a component's page is open" (the Go
    refusal text in `cmd/panel/managed_service_handlers.go` says the same since
    `a6bdf410b`; the web says it from the code).
    `lib/managedServices.ts` (`useStoredRecordCheck`, `runStoredRecordCheck`),
    `ServiceRecordLookup`, `ComponentPanels`, `ServiceShell`; EN/TR
    `component.checkingStored`, `component.checkHeld`. Tests: sixteen mounted
    cases in `tests/remote-state-mounted.test.mjs` (two pages, eight cases
    each: the check, checking, failed, held, held resumes by itself, held is
    not followed up when never or always busy, held reads only while the tab is
    visible, no loop) plus the negative control; the resume cases fail when the
    follow-up or the visibility rule is removed.
15. **The Store's state filter** lists the offerings whose component state is
    not known under their own entry, "State not known yet" / "Durum henüz
    bilinmiyor", and no longer under "Unsupported here" (which their badge had
    already stopped saying, `1f564fdb0`); the default view still shows them.
    `tests/store-state-not-known-mounted.test.mjs` mounts the filter in both
    languages and fails against the previous grouping.

Counts after items 8 to 15: `npm test` 1463 of 1463; `npx tsc --noEmit` clean;
`npm run build` passes with its bundle budget; the Go figures below are from
items 8 to 13 and were not re-run (items 14 and 15 are web only);
`go test -v ./cmd/panel/... ./internal/transport/... ./internal/auth/...`: 1602
top-level tests and 1655 first-level subtests passed, 6 skipped, 0 failed (WSL
guest `CelikPanel-S2-Debian`). The Agent was not run again.

16. **The licence gate during the update's own restart** (set17 D1; recorded
    in `deploy/e2e/release-recovery/evidence/set17-20261015/README.md`,
    "Defect D1", screenshot
    `debian13/upd86-good-a/browser/page/state-05-viewport.png`; that record
    stays as it was written). In candidate run a the gate drew "The Panel is
    not answering; an update may be restarting it" with "The latest result
    could not be read..." over the update's calm restart at T+55.9 s, and the
    update's navigation lock did not come back after reconnection. Cause: once
    the outage outlasted the access validity of the last good access read
    (`valid_for_seconds`; the gate appeared 41.8 to 60.3 s after the last good
    access read in the three runs of the records that showed it), the gate's
    decision lapsed
    to unknown (`LicenseOnboarding.tsx`, the deadline timer and the failed-read
    branch); the gate then drew its hold and raised its observation recovery,
    which App turns into `publishSystemUpdateAuthentication(false)`; the
    provider paused the tracking, the lock was no longer requested, and the
    navigation lease releases an engaged lock that is no longer requested for
    good (`useSystemUpdateNavigationLease.ts`, by design). The lease is
    unchanged; the gate no longer causes the pause. The provider publishes the
    followed update once the server has said it is active, with its first lost
    read (`lib/systemUpdateRestartSignal.ts`). While that update restarts the
    Panel, a read that got no answer (or "still starting") keeps the gate's
    last positive decision until the update's own restart window ends (the
    calm notice's bound: 6 minutes from the start, at least 2 minutes from the
    first lost read of the tracking or of the gate), never later than the
    decision's own end plus 6 minutes. The gate draws nothing then (no hold,
    no connection banner), reads the access every 5 s while the tab is
    visible, and once more at once when the update tracking reaches the Panel
    again. Any answer from the Panel is applied as before (a known negative
    still replaces the page); after the window the existing dialog appears.
    Only the browser's clock: the moment of asking plus `valid_for_seconds`,
    and the update's own moments (D-032). No new strings. Tests:
    `tests/license-onboarding-runtime.test.mjs`, five mounted tests with a
    controlled clock (the lab's figures: 45 s validity, an outage of 70 s
    inside the window, reconnection; the window's two bounds; a Panel answer
    during the restart; no followed update; the gate wired to the real
    navigation lease as App and the provider wire it: held through the outage
    and after reconnection, ended by its own 2-minute bound); four fail
    against the previous gate, the no-update control passes on both;
    `tests/update-restart-notice-mounted.test.mjs`, three more (the window
    function, the signal, the provider's wiring). Browser inspection batch 15
    (`d1restart`: the Panel down for 90 s with access valid for 45 s, then
    back on the new version), EN/TR, light/dark, 1280 and 390: at 60 s and
    88 s of outage only the update's calm dialog with its lock, no gate dialog,
    no held pages, no warning mark, no horizontal overflow; after
    reconnection "Update installed, being verified" with the lock still on;
    then the new version. Nothing measured natively or on an installed server.

    **The session gate during the new Panel's start** (the same class of
    defect, recorded open above and fixed in this candidate; not seen in set17
    or set17b; set17's sampling of other dialogs was partial, see its README).
    While the new Panel starts, its
    management answers `503 PANEL_STARTING`, the update tracking's own status
    read included. Cause: the fetch interception in `App.tsx` (AuthGate) marked
    the session unavailable on the first such answer to any request
    (`markUnavailable()`); `AccessHold` then held the pages with "The panel is
    starting", App published `publishSystemUpdateAuthentication(false)`, the
    provider paused the tracking, and the navigation lease released its engaged
    lock for good (`useSystemUpdateNavigationLease.ts`, unchanged). Now, while
    the followed update restarts the Panel, such an answer does not mark the
    session (`lib/useUpdateRestartStarting.ts`). The bound is the update's own
    restart window (6 minutes from the start, at least 2 minutes from the
    first lost read of the tracking or this page's first `PANEL_STARTING`
    answer; that first answer is never moved later, so repeated answers cannot
    extend it: `systemUpdateSessionGraceEnd`). Inside it nothing is drawn, the
    tracking keeps running, the lock ends only by its own 2-minute bound, and
    the Panel's readiness (`/api/v1/panel/availability`) is read every 5 s
    while the tab is visible, and at once when the tab is shown again or the
    tracking reaches the Panel again; a ready answer ends the wait, a 401 still
    ends the session. When the window ends without a ready answer the session
    is marked as before (its read, the hold and its explanation). Connection
    failures are not handled by the interception at all and were not a path to
    this hold. Reads only; nothing is retried or started. Browser clock only
    (D-032). No new strings. Tests: `tests/access-hold-runtime.test.mjs`, three
    mounted tests with a controlled clock on the real session, hold, lease and
    signal (`PANEL_STARTING` on the access read, the update status read and a
    page read: no hold, no pause, the lock kept and later released by its own
    bound, readiness read every 5 s and no more after a ready answer; the
    window's bound with repeated answers, then the hold as before; the
    control without a followed update: hold, pause, lock released); the first
    two fail against the previous `App.tsx`, the control passes on both;
    `tests/update-restart-notice-mounted.test.mjs`, one for the bound.
    Browser inspection batch 15 (`d1starting`: the Panel down for 25 s, then
    20 s of `PANEL_STARTING`, then back on the new version), EN/TR,
    light/dark, 1280 and 390: at 10 s and 18 s of the start only the update's
    calm restart dialog with its lock (4 and 2 requests refused with
    `PANEL_STARTING` in the two intervals); no session hold, no "The panel is
    starting", no gate dialog, no connection banner, no warning mark, no
    horizontal overflow; then "Update installed, being verified" with the lock;
    then the new version. Still open: when the 2-minute lock has ended and the
    window has not, pages the owner opens may show their own refusals of a
    still-starting Panel until the window ends (the update's notice remains);
    an `AUTH_STATUS_UNAVAILABLE` answer still marks the session at once. Not
    measured natively or on an installed server.

17. **The navigation lock through the update's own restart.**

    *Changed on 24 December 2026; this is what holds now.* In a real update the
    owner saw the lock's window gone at T+2:36 with the panel still restarting.
    The rule below made the lock longer only for a lost read seen inside the
    first two minutes, and ended it at the next answered read. So it went in the
    middle of an update whose restart began after two minutes, whose first lost
    read came later than that (reads are up to 15 seconds apart, a minute or more
    in a hidden tab), or whose panel answered once between two restarts. Now the
    lock stays while the update is known to be active: from the server's first
    word that it is (the start accepted, or a read answered queued or running) to
    its outcome, a success up to the reload that follows it, and at most six
    minutes from the start. A lost or unreadable read in between ends nothing. An
    update the server never answered for keeps the two minutes; "not found", a
    failure read after two minutes and the sign-in screen release the lock. A page
    reloaded in the middle begins locked when this browser had read that the
    update is active. A released lock never comes back. The lock line says: "It
    unlocks by itself after two minutes; while the update is known to be running
    it stays locked until the update ends, at the latest six minutes after the
    start." Tests: `tests/update-window-stays-mounted.test.mjs` (the real provider:
    a hidden tab, a restart after two minutes, no answer at all, a reload in the
    middle) and `tests/system-update-navigation-lease-mounted.test.mjs`. Not
    measured on an installed server.

    The record of 15 October 2026, as it was then (set17b F1;
    recorded in `deploy/e2e/release-recovery/evidence/set17b-20261015/README.md`,
    "F1", screenshot `debian13/upd86-good-a/browser/page/state-06-viewport.png`;
    that record stays as it was written). In both candidate runs the update's
    navigation lock (its full-page dialog) ended at T+120.3 s and T+120.5 s by
    its two-minute lease (`SYSTEM_UPDATE_BLOCKING_DEADLINE_MS`), while the
    Panel was down for another 82 s and 73 s (reconnection at T+202.8 s and
    T+193.6 s). Decision of the release preparer (2026-10-15), under D-033 and
    the owner's standing instruction of 2026-10-13, not an owner decision (the
    set17b record leaves the question to the release preparer): while the
    update's restart signal is active, the lock covers the restart. Now, when
    the update
    tracking has lost its read of the followed update before the two-minute
    lease ends (and the server had said the update is active), a lock that is
    still held is kept until the tracking reaches the Panel again and reads the
    update's record, or until the update's restart window ends (6 minutes from
    the start, at least 2 minutes from the first lost read), whichever comes
    first (`systemUpdateNavigationDeadline` in `lib/systemUpdateWatchdog.ts`,
    `systemUpdateNavigationRestart` in `lib/systemUpdateRestartSignal.ts`; the
    provider passes the restart signal it publishes, for its exact request, to
    `useSystemUpdateNavigationLease`). Bounds: never past 6 minutes from the
    start; a lost read at or after the two-minute lease extends nothing; a
    released lock is never re-opened; a lock that is no longer requested is
    still released for good; the deadline is measured against a monotonic
    anchor fixed once per update, so a wall-clock step back cannot lengthen it.
    Without a restart the two-minute lease is unchanged. Reconnection here is
    the first read of the update's record that is answered (verifying, running,
    an outcome, or not found); the lock does not wait for the outcome itself.
    One string changed, the lock line (`panelUpdate.interactionLocked`), which
    promised two minutes: "Navigation is temporarily locked while this update
    is checked. It unlocks by itself after two minutes; if the panel is still
    restarting then, once it answers again, at the latest six minutes after the
    start. Tracking continues." / "Bu güncelleme denetlenirken gezinme geçici
    olarak kilitlidir. İki dakika sonra kendiliğinden açılır; panel o sırada
    hâlâ yeniden başlıyorsa yeniden yanıt verdiğinde, en geç başlangıçtan altı
    dakika sonra açılır. İşlem arka planda izlenmeye devam eder." Tests:
    `tests/system-update-navigation-lease-mounted.test.mjs`, seven mounted tests
    with a controlled clock wired as the provider wires them (the real restart
    signal, its selector and the lease): the lock held at T+121 s and T+193 s
    through an outage that began at T+25 s, released for good at reconnection
    and not re-opened by a second outage; released at T+360 s without
    reconnection, and on wake in a throttled tab; the two-minute lease
    unchanged without a restart (no signal, reads answering, another request,
    another start, a restart after the lease, a lost read after a late timer);
    released for good when no longer requested inside the window; a wall-clock
    step back of 150 s at reconnection; the control (the restart withheld,
    which is the previous lease) ending at T+120 s mid-outage; the deadline
    function's bounds. Three fail against the previous lease; the unchanged
    lease, the control and the clock test pass on both.
    `tests/update-restart-notice-mounted.test.mjs`, one for the provider's
    wiring and the lock line; `tests/panel-update-ui-contract.test.mjs`, the
    line's bounds; `tests/license-onboarding-runtime.test.mjs` now wires its
    harness lease as the provider does (unchanged result). Browser inspection
    batch 15 (`d1restart`, now with the update's record 40 s old so that the
    90-second outage, about T+45 s to T+135 s, crosses the two-minute lease, and
    the lock's state recorded), EN/TR, light/dark, 1280 and 390: at 60 s of
    outage (T+01:43) and 88 s (T+02:11) the update's calm restart dialog with
    the lock line and the application made inert, no gate dialog, no held
    pages, no warning mark, no connection banner, no horizontal overflow; after
    reconnection (T+02:16) no dialog and no inert application, the card "being
    verified"; then the new version, in all eight. Not measured natively or on
    an installed server. Still open: the item 16 note about pages the owner
    opens after the lock has ended and before the window has, now only for a
    restart that begins after the two-minute lease or for the time between
    reconnection and the update's outcome.

Counts after item 17: `npm test` 1483 of 1483; `npx tsc --noEmit` clean;
`npm run build` passes with its bundle budget. Web only; Go not run again.

### Installed servers after the alpha.86 publication: what the owner has not yet reported (2026-10-15)

*Later: the owner's report of 2026-10-16 is in "Installed servers after the alpha.88 and alpha.89 publication" at the end of this file; this entry stays as history.*

No observation yet, and no change. v0.1.0-alpha.86 was published on 2026-10-15
and no installed server had been updated when this entry was written; only the
owner starts that, from the panel's own update screen. Nothing was measured on
an installed server for this entry, no text or screen was changed for it, and
it is not acceptance evidence. It is set against D-024 (the current reason, who
must act, the next action and how work resumes come before long lists), D-033
(a screen that makes the owner wait shows that it waits, or says that nothing
needs to be done) and the known-state rule.

1. **What the owner is asked to report after the update, and nothing else is
   recorded until then.** Five things: (a) each server's update result inside
   the panel and what the update page showed during the restart (the calm
   notice, no gate dialog, the lock); (b) whether the full-screen licence page
   appeared during the update; (c) the Agent's version; (d) Frankfurt's setup
   final step after the update; (e) the output of `postconf -n >/dev/null`.
   Until the owner reports them, each is "not recorded", not "worked" and not
   "failed".
2. **The restart notice of this release is not seen on the update that
   installs it.** The update from alpha.85 to alpha.86 runs on alpha.85's update
   screen, which is the screen that showed the warning and the toast the owner
   reported. The calm notice, the single notice and the lock through the
   restart are seen on an installed server only from the update after this one
   (release notes, "Limits of this release"). What the owner sees on the
   update to alpha.86 therefore says nothing about them, and must not be
   recorded as if it did.
3. **What was measured natively is a lab.** The calm restart was measured in
   two native records (set17 and set17b) on disposable guests with test-licence
   builds; the F1 lock extension and the session gate's `PANEL_STARTING` path
   were not measured natively. Nothing here is an installed-server observation.

### Second server as a full peer, part 1: what the owner can do from the panel now, and the three decisions still open (2026-10-16)

The owner wants the second installed server (Boston, the DNS secondary) to host
websites and mail as a full peer of the first (Frankfurt, the DNS primary). A
read-only investigation of the source at main `e3c8f735a` found eight places
where the panel could not take the owner there. Five need no owner decision and
are corrected in source on branch `feat/alpha87-second-server`; three need the
owner's decision and are left open below. Written 2026-10-16. Nothing here was
measured on an installed server, and the five items below were not measured in
a native record when this entry was first written (set18 and set18b did so
later, in a lab; see below). No installed panel was updated or contacted, and no P0 item is closed or advanced. It is set against
D-021 (purpose-led setup that never removes what is installed), D-024 (the
current reason, who acts, the next action and how work resumes; an unknown
result is not a failure), D-032 (the panel reads a state it can read) and D-033
(a screen says what it does and what it waits for). D-022 is unchanged: every
step below uses the native service configuration the setup path already used.

**What the owner can do now**

1. **Extend a completed setup.** Before: once setup was ready, the setup page
   and Settings → Server setup showed only "Your server is ready"; adding mail
   meant the Components page (item 2). Now the ready screen and Settings offer
   "Extend this server's setup", and say first what it does and does not do: it
   installs and configures only what is added, never removes, stops or replaces
   anything installed, the websites keep running, and nothing starts before the
   review. The wizard reopens with the completed values; components already
   installed are kept ("Keep existing installation"); the review of an extension
   says what changes (each setting before and after, what will be installed, and
   folded, what is kept), and the run is the existing runner with its single
   flight and its "setup in progress" refusals. "Stop extending" returns to the
   setup as it was completed. An extension never routes the owner into setup;
   the Dashboard says it is an extension and that the server keeps working.
   Code: `cmd/panel/server_setup_extend.go` (`POST /api/v1/setup/extend`,
   actions `begin` and `cancel`; typed refusals `server_setup_busy`,
   `server_setup_extend_not_ready`, `server_setup_extend_not_active`,
   `setup_conflict`), `cmd/panel/server_setup.go` (the state answers
   `extension` and `extension_base`, both additive; an extension is not
   `required`; a draft saved over a ready setup keeps the completed draft as the
   base; completing clears it), `cmd/panel/server_setup_revise.go` (reopening an
   extension run's plan keeps its completion record);
   `web/src/components/ServerSetup.tsx`, `ServerSetupChoice.tsx`,
   `ServerSetupGate.tsx`, `web/src/lib/serverSetup.ts`. Tests:
   `cmd/panel/server_setup_extend_test.go` (six, each with a control or a
   refusal; the extension marker and the revise rule were each broken once to
   see the tests fail); `web/tests/server-setup-runtime.test.mjs`, six mounted
   or decoder tests with controls (four fail when the extension is switched off
   in the wizard and the routing rule is removed).

2. **Mail from the Components page gets setup's steps.** Before:
   `POST /api/v1/service/profile/install` installed the profile and ended with
   the self-signed fallback certificate: no public DNS check of the mail host
   name, no trusted mail certificate, no renewal enrolment, no reverse DNS or
   port 25 check. Now, on a server whose setup has finished (or is being
   extended with no run active), the Components dialog adds the profile to a
   setup extension and opens setup on its access step; the review and the run
   are setup's own, so the steps and the guidance are the same (the public DNS
   wait, the trusted certificate and its renewal, and at the final check the
   reverse DNS wait at the provider with the propagation sentence and the
   resolver named, and an honest "not read"). Nothing starts in the dialog; a
   refusal (for example a setup run in progress) keeps the dialog open with its
   reason; a lost answer is settled by reading the setup again. If no mail host
   name is saved, the dialog asks for it. On a server without a finished setup
   the dialog installs directly as before and now says that this ends with a
   temporary self-signed certificate and that the full checks are setup's.
   Code: `serverSetupDraftWithMailProfile` in `server_setup_extend.go`;
   `addProfileThroughSetup` and `MailProfileInstallDialog` in
   `web/src/components/ServiceList.tsx`. Tests:
   `TestServerSetupExtendAddsAMailProfileWithItsHostName`,
   `TestServerSetupDraftWithMailProfile`;
   `web/tests/remote-state-mounted-batch3.test.mjs`, two mounted tests (the
   setup route and its control, a refused extension).

3. **A saved mail host name can be corrected.** Before: once a name was saved,
   the dialog only stated it. Now "Change" opens the field with the saved name;
   before anything is confirmed the note under the field says what the change
   does: the mail certificate is made for the new name, Postfix answers as the
   new name, and the reverse DNS (PTR) of the server's address must point to it,
   set at the provider. The name is validated as in setup. On a prepared server
   the correction goes through the setup extension (the review shows the old
   and the new name); on the direct path the name is saved only once the
   operation is admitted, so a refusal because a setup run or another
   operation holds the server leaves the saved name unchanged (before, the name
   was saved first). Code: `handleMailProfileInstall` in
   `cmd/panel/mail_profiles.go`; `MailProfileInstallDialog`. Tests:
   `TestMailHostnameCorrectionIsSavedOnlyWhenAdmitted` (fails on the previous
   order); one mounted test in batch 3.

4. **No "Configure DNS" dead end on a secondary DNS server.** Before: on a
   server whose DNS engine is the secondary of a pair (local mode), the mail
   box sent the owner to "Configure DNS", where a secondary cannot create a
   record. Now the box says that this server keeps copies of the primary's zones
   and cannot create records, names the primary DNS server and its address from
   the saved DNS settings, says that the record is made there or at the DNS
   provider, shows the exact record (the mail host name, A, this server's
   reviewed address), and offers "Extend this server's setup" (or "Open server
   setup" before setup has finished) to choose how this server's hosting
   records are managed; no DNS-settings button. Code:
   `mailProfileDNSGuidanceFor` in `cmd/panel/mail_dns_identity.go` and the
   additive `mail_dns_guidance` field of the Components payload;
   `MailProfileCards`. Tests: two Go tests (the secondary with its controls: a
   ready identity, external mode, a standalone server); one mounted test with a
   control.

5. **"Check requirements again" says the typed reason.** Before: after the
   owner's check the box under the button said the generic sentence for each
   open check while the guidance above said the typed one (for a reverse DNS
   wait: the address, the name found, the resolver). Now both use the same
   sentence (`setupCheckLine` in `web/src/lib/serverSetupGuidance.ts`); a check
   that could not be read is said as not read. Test:
   `web/tests/server-setup-runtime.test.mjs`, one new test and one updated
   (both fail with the previous box).

**Decisions the release preparer made (to be confirmed)**

None of these is an owner decision. The release preparer made them under D-021
and D-033 and the owner's standing instruction of 2026-10-13 (no need to ask
the owner about version numbers or commits); they are listed for the owner to
confirm or change.

- The extension is a new endpoint, `POST /api/v1/setup/extend`, rather than a
  flag on PUT: begin and stop each change the state row and one setting in one
  transaction, with the existing single flight. The existing PUT, plan and
  start already accepted a ready setup; the PUT now also keeps the base.
- An extension keeps `completed_at` and is not `required`: it never sends the
  owner back into setup, and the Dashboard links to it.
- "Stop extending" exists and restores the completed draft; whatever a partly
  run extension installed stays installed and is managed from Components.
- The extension opens on the purpose step; one started from Components opens on
  the access step.
- On a prepared server the Components dialog no longer installs mail directly;
  it routes to setup ("the same operation overlay and guidance" read as setup's
  own progress screen). A server without a finished setup keeps the direct
  install, with the self-signed sentence.
- Adding a profile to a draft without components turns it into the matching
  component selection; a DNS-only purpose becomes "Custom setup".
- On a secondary, the record's value is the setup's reviewed address, then the
  server's detected address.
- The commits carry the attribution of the model that wrote them.
- Added after set18b: adding mail to Web hosting through "Customize selection"
  turns the purpose label into "Custom setup" (set18b O5, truthful and stated
  before Start); the release preparer left the label as it is.

**The three decisions still open (the owner's)**

- Whether the primary's own setup should carry the second server's mail host
  name, so the primary publishes that record itself.
- Whether the panel should have an editor for the infrastructure zone on the
  primary (today it prepares its minimal records once, in setup).
- Whether host records for the second server should travel over the remote DNS
  connection to the primary automatically, or stay a step the owner takes by
  hand.

Until they are decided, on Boston the mail host name's record is made by the
owner on Frankfurt (or at the DNS provider), and the extension's public DNS
step waits for it with its guidance.

*Added 2026-10-16:* the owner decided all three the same day; they are in
source in part 2 below.

**Counts.** `npm test` 1494 of 1494; `npx tsc --noEmit` clean; `npm run build`
passes with its bundle budget. `go test ./cmd/panel` in the WSL guest: 1557
top-level tests pass, 6 skip, 1675 subtests pass (at `60ea75c1c`; when this
entry was first written there was no Go change after it, and `6b363ac46`
changed Go later, see below); gofmt and vet clean. The Agent was not touched and not run. Browser
inspection with the loopback mock (desktop EN light, phone TR dark): the ready
screen, the extension review, the secondary box and the dialog with a name
change; it found the rename sentence said twice, corrected in `32f0a3766`. Not
measured natively or on an installed server.

**What set18 found in the browser, and the corrections (2026-10-16).** The
native record `deploy/e2e/release-recovery/evidence/set18-20261015/README.md`
(lab DNS and lab ACME, Debian 13, candidate `5d54aba1e`) followed a fresh setup
and an extension adding Core Mail to ready. Three of its findings are corrected
in source; none of the corrections was measured natively or on an installed
server.

- **D1 (verified failure in the lab, both routes, two browsers): an extension
  opened on the completed run.** Cause: `GET /api/v1/setup/operation` without a
  request id answers the latest run, which during an extension in draft is the
  completed setup's own succeeded run; the page then reloaded the setup, saw
  `status: draft` and showed "Verifying the result" and "Completion could not
  be verified… the server has not been declared ready", polling every 3 s, with
  the access step, the review, Start and "Stop extending" out of reach. The
  server now says the truth: the operation answer carries the additive field
  `superseded: true` when the run succeeded and the setup is an extension in
  draft (`serverSetupRunSuperseded` in `cmd/panel/server_setup_operations.go`,
  the field on `serverSetupOperationResponse`); an older page ignores it, and
  the run itself is still answered. The page treats a superseded run as no
  current operation (`readExecution` in `web/src/components/ServerSetup.tsx`):
  the extension's wizard shows on its purpose step (or the access step from
  Components) with "Stop extending"; a start marker left from that finished run
  is dropped. The decoder keeps the flag only on a succeeded run, so it can
  never hide a run in progress or a failure. Starting the extension moves the
  state to running, so the extension's own run is never flagged and the page
  shows its steps; a first setup whose run succeeded without the state becoming
  ready still says "Completion could not be verified"; a revised extension
  still shows its reopened run. Tests:
  `TestServerSetupOperationMarksTheCompletedRunSupersededByAnExtension`
  (first setup not ready, ready, extension in draft by both read routes,
  stopped, again, running; fails when the flag is switched off);
  `web/tests/server-setup-runtime.test.mjs`: the wizard and "Stop extending"
  with the flag on both routes and with a stale marker, and the D1 screen
  without it (control); start shows the new run; "Stop extending" returns to
  the ready screen; the decoder. Both mounted D1 tests fail when the page
  ignores the flag.
- **O1 (wording): for about three seconds after "Start reviewed setup" the
  guidance said "No more specific requirement has been confirmed for this
  step… waiting alone may not resolve a missing requirement."** Cause: the
  start answer is the accepted run in phase `queued` with every step pending,
  and the guidance had no sentence for it, so it fell through to the generic
  one. Now the guidance block names the run's own first step and says
  "Setup has started with the step shown here. The panel begins it in a moment
  and this page updates by itself; you do not need to do anything." (TR "Kurulum
  burada gösterilen adımla başladı. Panel bu adımı birazdan başlatır ve bu sayfa
  kendiliğinden güncellenir; bir şey yapmanız gerekmiyor.";
  `setup.guide.queued`, `setupExecutionGuidance` in
  `web/src/lib/serverSetupGuidance.ts`, `guidanceStepItem` in the wizard).
  Mounted test (fails without the queued sentence).
- **O3: "Continue recorded operation" stayed enabled for about 4 s while the
  mail enrollment was running; the tool pressed it on four samples and three
  POSTs reached the Panel** (one request id, no second enrollment). Cause: the page was single-flight only while its
  own request and the read after it were in flight; the next read still showed
  the step continuable, so the button came back. Now the press is remembered
  until a read shows that operation moved on (another run, another state code,
  or the step no longer running): the button stays disabled with its spinner
  and reads "Checking the same operation" (TR "Aynı işlem denetleniyor";
  `setup.mailEnrollment.sent`). A press no read confirms is offered again after
  15 s; the server answers a repeat for the same request without a second
  operation. Mounted test (fails when the press is not remembered).

Counts after these corrections: `npm test` 1499 of 1499 (22 s); `npx tsc
--noEmit` clean (17 s); `npm run build` passes with its bundle budget (20 s);
`go test -run Setup ./cmd/panel` in the WSL guest: 181 top-level tests pass
(29 s), `go vet` and gofmt clean. Still open from set18: the extension review
blocks and the access step's secondary-DNS box have not been seen rendered on
a native server; O2 (no-SNI certificate) and O4 (the lab port in the handover
address) are not judged.

### Second server as a full peer, part 2: the owner's three decisions in source (2026-10-16)

On 2026-10-16 the owner decided the three questions left open by part 1 above,
in the words "önerin gibi olacak" (it will be as you proposed):

1. **The second server can be a full web and mail peer** of the first.
2. **The infrastructure zone is shown on the primary as a normal entry of
   Domains** (for example `celikhost.com`, the panels' own zone), with the
   existing DNS record editor, marked "Infrastructure zone · DNS only" and
   without hosting actions until a website is added for that name. Records that
   setup created stay managed by setup; the owner's own records are preserved
   (detected, never silently overwritten).
3. **The second server's host records travel to the primary automatically**
   over the existing authorized remote DNS connection, and manual entry stays
   possible: when the secondary adds its mail host or its panel host, it asks
   the primary to create the A/AAAA record in the infrastructure zone; the
   primary applies it to its own zone, which reaches the secondary by the
   standard zone transfer (replication never depends on this channel); with no
   channel or a refusal the secondary's guidance shows the exact record for
   manual entry (part 1). The primary's plan also gains a field for the peer's
   mail host name, so the record can be prepared from either side.

Corrected in source on branch `feat/alpha91-second-server-part2` (from main
`d93517081`). D-022 holds: replication is the native primary/secondary
transfer and needs no remote CelikPanel; the record request is the separate,
optional, authorized record-management automation. D-024 and D-033: every new
state names the reason, who acts and how work resumes; a state in which the
owner has nothing to do says so. **No native record was made, by the owner's
instruction of 2026-10-16** (quick, no long lab runs): the evidence is
component, mounted and Go tests and one mock browser batch. Nothing was
measured on an installed server; no installed panel was updated or contacted;
no P0 item is closed or advanced.

**Schema and version transition.** None. No migration: the schema stays at 44.
The infrastructure zone is identified by the ownership record setup already
writes (`server_setup_infrastructure_zone:<zone>` in `panel_settings`,
matching the zone's `pdns_domains` id), so no tenant `domains` row and no
`kind` column were added. New `panel_settings` keys:
`remote_dns_host_record:<zone>:<name>:<type>` (on the primary, the record a
request created, so a later request can tell it from an owner's change) and
`server_setup_peer_host_record:<request id>` (on the secondary, the outcome of
the request for one access DNS step; no credential). Additive JSON fields:
`infrastructure_dns.peer_mail_hostname` in the setup draft (an older plan has
none and keeps its identity), `managed_by` on DNS records of an infrastructure
zone, `peer_host_record` in the setup operation's context,
`peer_record_channel` in the Components mail DNS guidance. The remote DNS
transport now keeps the typed `code` of a refusal (additive). An older primary
answers the new request with a plain refusal; the secondary records
"unsupported" and shows the manual record.

**Gap 4: the peer's mail host name in the primary's plan.** The infrastructure
DNS selection has `peer_mail_hostname` beside `peer_panel_domain`; it is
canonicalized like the other names and prepared as an A record to the
reviewed peer address, so it appears in the plan review like the other
records. Typed refusals as plan blockers:
`server_setup_infrastructure_dns_peer_mail_own_name` (this server's panel,
mail or nameserver name, or the zone apex) and
`server_setup_infrastructure_dns_peer_mail_outside_zone`. Code:
`cmd/panel/server_setup.go`, `server_setup_infrastructure_dns.go`
(`serverSetupInfrastructureDNSDesired`), `server_setup_operations.go`;
`web/src/components/ServerSetup.tsx`, `web/src/lib/serverSetup.ts`. Tests:
`cmd/panel/server_setup_peer_mail_test.go` (three);
`web/tests/server-setup-runtime.test.mjs` (the field and its control, the
draft decoder).

**Gap 5: the infrastructure zone in Domains and its editor.** Administrator
only (`/api/v1/dns/` prefix): `GET /api/v1/dns/infrastructure-zones` lists the
zones setup created (zone, records, the peer's records, and the website's id
when one was added for the name); `GET …/{zone}/zone` and
`GET|POST|PUT|DELETE …/{zone}/records` reuse the domain record handlers. In
an infrastructure zone each record says who keeps it (`managed_by`: `setup`
for the address records setup prepares, from the current draft, the
completed draft an extension started from and the latest run's plan; `peer`
for a record the other server asked for). Changing or removing a setup record
is refused with `INFRASTRUCTURE_DNS_RECORD_MANAGED_BY_SETUP` (the action is
Settings → Server setup: extending the setup reviews the change first), on
this route and on a website's DNS route alike; the owner's records are edited
as before; an owner who changed a setup address keeps it (it is no longer
setup's, and setup's next review reports the difference). Adding a website
for the zone's own name goes through Add domain, which adopts the existing
zone untouched; removing that website keeps the zone
(`removeDomainDNSForDeletion`). The web: an administrator's Domains list shows
the zone as a row with "Infrastructure zone · DNS only", "DNS records only",
no selection, visit or removal and one action, "Manage DNS records"; a zone a
website now uses is that website with an "Infrastructure zone" badge; an
unreadable zone list is one line with Retry and never hides the domains. The
zone's page (`/domains/infrastructure/:zone`) first says what the zone is,
which records setup keeps and where they are changed, that the rest are the
owner's and what the peer's records are, then the existing editor on the
zone's own endpoints, without DNSSEC and republish. Code:
`cmd/panel/infrastructure_dns_zone.go`, `domain_dns_handlers.go`,
`domain_delete_saga.go`, `main.go`; `web/src/components/Domains.tsx`,
`InfrastructureZone.tsx`, `DomainDNSManager.tsx`,
`web/src/lib/infrastructureZones.ts`, `web/src/App.tsx`. Tests:
`cmd/panel/infrastructure_dns_zone_test.go` (five);
`web/tests/remote-state-mounted.test.mjs` (five, each with a control).

**Gap 6: host records over the remote DNS connection.** The primary accepts
`POST /api/v1/dns/remote/receiver/host-record` with the existing machine
credential of the connection: one name strictly inside an infrastructure zone
(not the apex), type A with the DNS pair's verified peer address or AAAA with
the address the request came from. It never overwrites: another record at the
name, an alias or delegation above it, a disabled record or a record the
owner changed after this channel wrote it is refused
(`REMOTE_DNS_HOST_RECORD_CONFLICT`); the channel's own unchanged record is
updated; an existing equal record is answered "present". Other typed
refusals: `REMOTE_DNS_HOST_RECORD_INVALID`, `…_OUTSIDE_ZONE`, `…_ADDRESS`,
`…_PENDING` (saved, publication not verified; the same request may be sent
again). It runs under the same locks as every DNS publication, publishes the
zone like any change of it and is audited (`dns.remote.host_record.*`). The
secondary sends the request from its setup's public DNS step (`access_dns`) on
a DNS secondary, which is also the path of the Components mail flow and of an
extension: once per step identity after a definite answer, an unknown result
again after two minutes, five times at most; a read of the page sends nothing
(audited as `server.setup.peer_host_record.*`). The check itself stays the
public one, so the step passes by itself once the primary has published the
record and it is visible. The connection is the saved default, or before it is
saved the one ready connection to the reviewed primary endpoint. The setup
page says what happened: asking; applied or already present ("nothing more is
needed from you", no manual instruction); refused, with the reason; the
primary does not accept such requests; not answered yet (asked again); no
connection (add by hand). The Components mail box on a secondary says whether
setup asks the primary or the record is added by hand. Code:
`cmd/panel/remote_dns_host_record.go`, `server_setup_access_dns.go`,
`server_setup_execution_context.go`, `setup_dns_remote.go`,
`setup_dns_remote_transport.go`, `remote_dns_auth.go`, `mail_dns_identity.go`,
`audit_actions.go`; `web/src/lib/serverSetupGuidance.ts`,
`serverSetupOperation.ts`, `web/src/components/ServiceList.tsx`,
`ServerSetup.tsx`. Tests: `cmd/panel/remote_dns_host_record_test.go` (ten,
among them the zone working with no connection at all), the extended
`TestMailProfileDNSGuidanceOnASecondaryNamesThePrimaryAndTheRecord`;
`web/tests/server-setup-guidance.test.mjs` (two),
`server-setup-runtime.test.mjs` (the context decoder),
`remote-state-mounted-batch3.test.mjs` (one).

**Decisions the implementer made (to be confirmed).**

- No schema change: the infrastructure zone is not a tenant `domains` row (a
  domain belongs to a subscription, and deleting it removes its zone); it is
  listed from setup's ownership record and edited through its own
  administrator route. Its Domains row and page are the owner's "normal
  entry".
- A website removed from the infrastructure zone's own name keeps the zone.
- "Managed by setup" means the A/AAAA records setup prepares with their exact
  value; SOA and the apex NS stay "managed by DNS settings" as for every zone.
  A record the owner changed is no longer setup's.
- The peer's records can be changed or removed by the owner; the channel then
  refuses to overwrite or recreate them.
- The primary accepts an A record only with the DNS pair's peer address, and
  an AAAA only with the request's own source address; the secondary sends the
  A record only.
- The request is sent from the setup's access DNS step, not from a separate
  step or button, so existing plans keep their steps.
- An unknown result is asked again after two minutes, five times at most; a
  refusal is not sent again for the same step (a revised plan is a new step).
- Once the primary applied the record, the setup page no longer draws the
  generic "follow the record instructions" line.

**Counts.** `npm test` 1534 of 1534 (it was 1494 at part 1; the new tests are listed above); `npx tsc --noEmit` clean; `npm run build` passes with its bundle budget. `go test ./cmd/panel` in the WSL guest at `5a749b5c6`: 1581 top-level tests pass, 6 skip, 1687 subtests pass; gofmt and vet clean. Eighteen new Go tests (three for gap 4, five for gap 5, ten for gap 6) and one extended; eleven new web tests. Negative controls: the setup-record refusal, the never-overwrite rule of the channel, the once-per-step rule of the secondary and the peer mail record were each switched off once in Go, and the Domains row, the editor's setup marker, the guidance outcome and the Components channel flag once in the web; each time the matching test failed. The Agent was not touched and not run.

**Mock browser, batch 18.** `web/tools/browser-inspect/scenarios-batch18.mjs`,
eight configurations (desktop 1440 and phone 390, EN and TR, light and dark),
nine states each: Domains with the zone, Domains with the zone list
unreadable, the zone's page, the plan field, the setup page with the record
applied, refused and without a connection, the Components box with and
without a connection. The scan of every state found no English in Turkish,
no raw key and no horizontal overflow. The inspection found two interface
defects, corrected in the same branch and re-shot once: the zone-list failure
sentence spoke of "the domains below" also on the zone's page, and once the
primary had applied the record the setup page still drew the generic "follow
the record instructions" line under "nothing more is needed from you" (the
second correction is checked by the source and the guidance tests; the
re-shot setup states were taken before it). The Components box with and
without a connection was not drawn by the script's mock (its scan answer was
not served); that state rests on the mounted test. On a phone the record
table scrolls sideways, as for every domain.

### Installed servers after the alpha.87 publication: what the owner has not yet reported (2026-10-16)

*Later: the owner's report of 2026-10-16 is in "Installed servers after the alpha.88 and alpha.89 publication" at the end of this file; this entry stays as history.*

No observation yet, and no change. v0.1.0-alpha.87 was published on 2026-10-16,
about 5.5 hours after v0.1.0-alpha.86, and no installed server had been
reported updated to either when this entry was written; only the owner starts
that, from the panel's own update screen. Nothing was measured on an installed
server for this entry, no text or screen was changed for it, and it is not
acceptance evidence. It is set against D-024 (the current reason, who must act,
the next action and how work resumes come before long lists), D-033 (a screen
that makes the owner wait shows that it waits, or says that nothing needs to be
done) and the known-state rule. It adds to the entry for the alpha.86
publication above, whose items (a) to (e) are still unreported.

1. **What the owner is asked to report after the update, and nothing else is
   recorded until then.** Six things: (a) each server's update result inside
   the panel, from whichever version it was updated; (b) what the update page
   showed during the restart; (c) whether the full-screen licence page
   appeared during the update; (d) the Agent's version; (e) Frankfurt's setup
   final step after the update, and the output of `postconf -n >/dev/null`;
   (f) whether "Extend this server's setup" appears on Boston's ready screen.
   Until the owner reports them, each is "not recorded", not "worked" and not
   "failed".
2. **Which update page the owner sees depends on where the update starts.** The
   updater's sequence floor admits an update from alpha.85 or from alpha.86
   straight to alpha.87 (the policy's `previous_commit` is a build-contract pin,
   not an install precondition; stated from reading
   `cmd/agent/system_update_contract.go` and from the absence of a
   `previous_commit` check under `cmd/`, not from a measured update). An update
   from alpha.85 runs on alpha.85's update screen, which is the one that showed
   the warning and the toast the owner reported. An update from alpha.86 runs on
   alpha.86's screen: there the calm restart notice, the single notice and the
   lock through the restart should be seen on an installed server for the first
   time. What the owner sees on an update from alpha.85 therefore says nothing
   about them, and must not be recorded as if it did.
3. **What was measured natively is a lab.** The calm restart (set17 and
   set17b) and the extension of a completed setup (set18 and set18b) were
   measured on disposable guests with test-licence builds and a lab DNS and
   ACME; the F1 lock extension and the session gate's `PANEL_STARTING` path
   were not measured natively, and the secondary-DNS boxes were not reached.
   Nothing here is an installed-server observation.

### The update drawn as one bar per step, and its restart as a planned step (2026-10-16)

**Observed by the owner.** On 2026-10-16 the owner updated the second installed
server (Frankfurt) from v0.1.0-alpha.85 to v0.1.0-alpha.87. That update ran on
alpha.85's own update screen (item 2 of the entry above), which still showed the
old warning that the connection was interrupted and the panel may be restarting,
and the corner notice beside it. In substance, the owner's words: while the
update runs, show a progress bar for each operation; as each completes, the next
bar appears below; when the update has really finished and the panel has
restarted, show the current state; show nothing alarming like "connection
interrupted, it may be updating"; there must be a more user-friendly way. The
design agreed with the owner the same day is the specification of this entry.
D-024 (current reason, who acts, next action), D-033 (a wait shows that it
waits, and ends) and D-032 (the browser never compares two clocks) apply; no
new decision is recorded.

**The design.** (1) The server declares the steps when the update is admitted
and reports each one's state, moments and elapsed seconds (server clock) with
every status answer; additive JSON. (2) The page draws one bar per step: done
steps with a check, the current step with a bar (determinate when measured,
otherwise a sliding segment), the next steps quiet below; the current step's
label is the only text; no corner notice while the update page is open; the
update button stays disabled without a sentence about it. (3) The restart is a
planned step: when the page loses the Panel after the update was active, the
restart bar runs on time against an expected length, with the one sentence "The
panel is restarting; this step can take a few minutes. This page reconnects by
itself."; reads every 3 s; `PANEL_STARTING` counts as restarting; the expected
length is max(last measured × 1.5, 90 s) with the 6-minute window as the hard
bound. (4) After reconnection the confirmation step completes and the page says
"Updated to {version}" with the new build id, then reloads as before. (5) The
only alarm is the honest one: past the 6-minute window, or on a verified
failure, the alpha.86 wordings appear, never before. (6) The navigation lock
through the restart (set17b F1), the licence and session gates' grace (set17
D1), the single notice, D-032 and D-033 are kept.

**The real phases, read from the code, and the steps.** The Agent's record
knows only queued, running, succeeded and failed
(`cmd/agent/system_update_worker_linux.go`, `RunWorker`); the worker runs the
reviewed installer (`/usr/libexec/celikpanel/get.sh`, from
`download-portal/get.sh`) as one child and then checks the floor, the installed
build and the final state. Inside that child:

| Step (id) | What really happens | What it is read from |
| --- | --- | --- |
| Download the update package (`download`) | get.sh verifies the signed manifest's signature, then `curl` writes the archive into a fresh `.download.XXXXXXXX` directory under `/var/backups/celikpanel/releases` | the archive's size against the signed size (byte progress), and its modification time once it reaches that size; no candidate or more than one: indeterminate |
| Check the signature and checksums (`verify`) | get.sh checks the archive's size and SHA-256 against the signed manifest, lists and extracts it, checks every file against `SHA256SUMS` and the provenance, then publishes the release floor ("only after the entire archive and its provenance are verified, but before the updater can mutate host services") | the floor naming this request's sequence and version, written at or after the request was created: its modification time ends the step |
| Check the server before installing (`prepare`) | `update.sh` from the verified archive checks the server (idle proofs, BIND and mail compatibility) while the Panel still answers | between the floor and the Panel stopping; nothing finer can be read |
| Install the new version and restart the panel (`restart`) | `update.sh` freezes and stops the Panel and the Agent, snapshots, installs, migrates and starts the new release | the Panel cannot answer: on the page, the lost reads; on the server, the new Panel being the target build, with the moment its management opened |
| Verify the new version (`confirm`) | the worker checks the floor, the installed build and the release's final state, then writes succeeded | the record's `phase: verifying`, then `succeeded` |

Installing the files and restarting are one step because the updater stops the
Panel before it installs anything: from outside they cannot be told apart. The
owner's list named them separately; this is said here rather than drawn as two
steps the page could not tell apart. A retry of the same release does not
rewrite the floor (get.sh returns early when the sequence is unchanged), so the
verify boundary is then not reported; the steps before the restart are shown
done when the Panel is lost or the new build answers.

**What changed.**

- Agent (`cmd/agent/system_update_progress_linux.go`, new;
  `system_update_rpc.go`; `system_update_store_linux.go`): `Progress` reads the
  floor and the download directory with `Lstat` only, checks owner and mode,
  ignores an archive older than the request, a link, a directory open to
  others, more than one candidate and more than the signed size; the status RPC
  adds `downloaded_bytes`, `downloaded_at` and `verified_at`
  (`internal/transport/system_update_contracts.go`, additive). Read-only and
  never an input to admission, recovery or the record's status.
- Panel (`cmd/panel/system_update_plan.go`, new;
  `system_update_handlers.go`; `server_lifecycle.go`): `buildPanelUpdatePlan`
  names a step finished only on evidence (`downloaded_at`, `verified_at`, this
  Panel being the target build, `succeeded`) and places a failure on a step
  only where the evidence places it (the confirmation, on the new build). The
  start and status answers carry `plan` (`steps` with `id`, `state`,
  `started_at`, `finished_at`, `elapsed_seconds`, `progress`;
  `expected_restart_seconds`; `restart_bound_seconds`). The startup gate keeps
  when management opened (`OpenedAt`). The new Panel measures its update's
  restart once, from `verified_at` to that moment, and keeps it in
  `panel_settings` under `panel_update_last_restart` (`{"request_id", "seconds"}`);
  the span includes the updater's own checks before it stops the Panel, so it
  is at least the outage the page sees.
- Page (`web/src/lib/systemUpdateSteps.ts` and
  `web/src/components/SystemUpdateSteps.tsx`, new; `SystemUpdateOperation.tsx`;
  `PanelUpdateCard.tsx`; `lib/systemUpdateTracking.ts`; `index.css`): the
  provider keeps the plan of the followed request from the start answer and
  every answered read, through lost reads; `systemUpdateStepsView` decides what
  is drawn; the dialog, the card and the compact corner notice draw it. The
  restart bar is linear to 90 % at the expected length and then approaches 99 %;
  it never ends by itself. Past the window the restart step keeps its label
  only (batch 17 found a stilled bar at 98 % beside the overdue wording). A page
  opened during the restart, with nothing read yet, now draws the restart inside
  the window counted from the update's start (alpha.86 said "not known" at
  once); the gates' grace and the lock still need the server's own word that the
  update is active. The card is the one notice on the update page for the
  success too; a failure keeps the corner notice and its own wording.

**New strings.** EN / TR, verbatim:

| Key | English | Turkish |
| --- | --- | --- |
| `panelUpdate.steps.label` | Update steps | Güncelleme adımları |
| `panelUpdate.steps.title` | Updating to {version} | {version} sürümüne güncelleniyor |
| `panelUpdate.steps.download` | Download the update package | Güncelleme paketini indirme |
| `panelUpdate.steps.verify` | Check the signature and checksums | İmzayı ve sağlama toplamlarını denetleme |
| `panelUpdate.steps.prepare` | Check the server before installing | Kurmadan önce sunucuyu denetleme |
| `panelUpdate.steps.restart` | Install the new version and restart the panel | Yeni sürümü kurma ve paneli yeniden başlatma |
| `panelUpdate.steps.confirm` | Verify the new version | Yeni sürümü doğrulama |
| `panelUpdate.steps.restarting` | The panel is restarting; this step can take a few minutes. This page reconnects by itself. | Panel yeniden başlıyor; bu adım birkaç dakika sürebilir. Bu sayfa kendiliğinden yeniden bağlanır. |
| `panelUpdate.steps.updated` | Updated to {version} | {version} sürümüne güncellendi |
| `panelUpdate.steps.state.done` | done | tamamlandı |
| `panelUpdate.steps.state.running` | in progress | sürüyor |
| `panelUpdate.steps.state.pending` | not started yet | henüz başlamadı |

The three state words are for screen readers only. No existing string changed;
"The connection was interrupted…" and "could not be read just now" are no longer
reached inside the window by a lost read, and the overdue texts are unchanged.

**Resilience contract.** Affected: the update's progress and evidence
presentation (D-024, D-033), not its lifecycle. No database schema migration;
one additive `panel_settings` key; additive fields on the Agent RPC (gob) and on
the Panel's start and status answers, ignored by older pages. No ledger, marker,
transaction or recovery behaviour changed; the status read starts nothing (its
one write is the bookkeeping measurement, once per update). No P0 item is
closed or advanced.

**When it is seen.** An update runs on the screen of the version installed
before it, and the plan comes from the Panel and Agent being replaced. An update
from alpha.87 to alpha.88 therefore still shows alpha.87's screen (alpha.86's
calm restart and single notice); the steps are first seen on an update from
alpha.88 to a later version. The new Panel of the first update to alpha.88 can
already measure its restart (its Agent reads the floor), so that later update
uses a measured length.

**Evidence.** Go: `cmd/agent/system_update_progress_linux_test.go` (the floor of
this request and of others, a partial and a complete download, six ambiguous
cases with a control, the RPC carrying and leaving out the fields, and a
contract test that pins the get.sh lines the read rests on);
`cmd/panel/system_update_plan_test.go` (the plan from each kind of evidence,
the expected length, the status answer with a measurement kept once, no
measurement without its evidence, the start answer's plan, no plan when not
found). Web: `tests/update-steps-mounted.test.mjs` (23: decoding, the start
answer, the time-based bar, plan rendering and download progress, the restart
with lost reads and `PANEL_STARTING`, the overdue path, reconnection to
"Updated to", no repeated notice, the mounted list, compact notice and card in
EN and TR, a control card without steps); every new test fails against the
previous source, where the modules and fields did not exist. Two alpha.86
assertions changed with the rule (a cold lost read inside the window; the
context and corner-notice wiring). Browser inspection batch 17
(`web/tools/browser-inspect/scenarios-batch17.mjs`), laptop 1280 and phone 390,
EN and TR, light and dark, 9 states each: inspected once, one defect fixed (the
stilled bar), re-shot once; in the re-shot run no alarming sentence in any of
the 64 states before the window, the overdue wording in all 8 after it, no
horizontal overflow, the lock on through the restart and the confirmation.
Counts at `b63da83e0`: `npm test` 1522 of 1522; `npx tsc --noEmit` clean;
`npm run build` passes with its bundle budget (entry file 242.40 KiB raw, 74.24
KiB gzip); `go test ./cmd/panel/... ./internal/transport/...` 1602 tests and
1695 subtests passed, 6 skipped, 0 failed (`cmd/panel` 1563 and 1675);
`go test ./cmd/agent/...` 1805 tests and 2838 subtests passed, 29 skipped, 0
failed, in the clean mount namespace of the 2026-10-14 audit entry. The Go runs
were in the WSL guest `CelikPanel-S2-Debian`.

**Not measured.** The owner instructed on 2026-10-16 that this release ships
without a native record. Nothing here was measured on a QEMU guest or on an
installed server: the Agent's read of get.sh's download directory and of the
floor's time was never observed during a real update; that `curl -o` writes the
archive at its final path as it arrives is known from curl, not measured here;
the 90-second default rests on set16 (Panel unanswered for at most 32 s) and the
measured length includes the updater's checks before it stops the Panel; the
`prepare` step may last only seconds; a retry of the same release reports no
verify boundary. The provider itself is still not mounted in a test (IndexedDB,
Web Locks, the authentication signal); its wiring is checked from source and in
the mock browser.

### Installed servers after the alpha.88 and alpha.89 publication: what the owner observed (2026-10-16)

*Later: the owner's report of the alpha.90 and alpha.92 updates is in "Installed servers after the alpha.90, alpha.91 and alpha.92 publication" at the end of this file; this entry stays as history.*

The owner reported two screenshots at about 09:30Z on 2026-10-16. They are
observations of installed servers, not acceptance evidence, and no text or
screen was changed for this entry. They are set against D-024 (the current
reason, who must act, the next action and how work resumes), D-033 (a screen
that makes the owner wait shows that it waits; a good state is not drawn as a
warning) and the known-state rule. This entry answers the alpha.86 and alpha.87
entries above for the items reported; their unreported items stay unreported.

1. **What happened.** The owner started both updates from the panel's own update
   screen. Both servers went **directly from their previous version to
   v0.1.0-alpha.89**: Frankfurt from alpha.87, Boston from the version it ran
   (not reported; alpha.85 or later). The updater's sequence floor admits it. No
   server ran alpha.88, so alpha.88 was published but never installed.
2. **What the screenshots show.** On both servers, Settings, CelikPanel updates
   reads "Current version v0.1.0-alpha.89" and "Current commit
   ac36fccf4e4238a8bc4624356a478ba8dab20b34"; the sidebar reads "CelikPanel ·
   v0.1.0-alpha.89 · build ac36fccf4e42"; and a card "Updated to v0.1.0-alpha.89
   — build ac36fccf4e42" lists five completed steps: download the update
   package; check the signature and checksums; check the server before
   installing; install the new version and restart the panel; verify the new
   version. The alpha.89 interface therefore renders the server's step plan of
   the completed update after the reload.
3. **What was not seen.** Each update ran on the previous version's page, so the
   live step view during the restart (one bar per step, the restart as a planned
   step with one calm sentence) was **not** seen. It is first seen on the next
   update, from alpha.89. What the owner saw on these updates says nothing about
   it and must not be recorded as if it did.
4. **A defect found in what was seen (D-033, for the next release).**
   Frankfurt's page shows "There is no new update on this channel." with a
   warning-triangle icon. That is a good state drawn with a warning icon; it
   should read as confirmation, for example "You are on the latest version", with
   a neutral or success icon. It is recorded as an item for the next release;
   nothing was changed here.
5. **Not reported, so not recorded.** The licence page, the Agent's version,
   Frankfurt's setup final step, Boston's "Extend this server's setup" and the
   output of `postconf -n`. Each is "not recorded", not "worked" and not
   "failed".

### The Frankfurt update of 2026-10-16: the renewal timer's catch-up run and the recovery screen (2026-10-16)

The owner updated Frankfurt (Debian 13) from alpha.89 to alpha.90 at about
15:00Z on 2026-10-16 (request `13193201ba7a3d832bb64cc6d972f8a5`). Boston
(Ubuntu) passed the same update. This entry records what happened, why, what
was changed for v0.1.0-alpha.92 and what is still open. It is set against
D-022 (Certbot renewal is the owner's workload), D-024 (the current reason, who
must act, the next action, how work resumes), D-025 (native service ownership
and recovery evidence) and D-033 (nothing alarming for what is being handled).

1. **What the owner saw.** The update died at its very last step with "reviewed
   updater failed: exit status 1: Certbot renewal scheduler state could not be
   restored". The page drew a red cross, "Last recorded step: recovery in
   progress" and the raw line. Sixteen seconds later the server's automatic
   recovery finished the update forward and the page said "Update verified" in
   the old notice form: no step view, a "Close notification" button, the
   failure acknowledgement, and "Reload CelikPanel" as text without a reload
   action. alpha.90 is installed and runs. After Ctrl+Shift+R the update card
   showed only "You are on the latest version.": the "Updated to
   v0.1.0-alpha.90" card that Boston shows was missing, because that update
   finished through the recovery record.
2. **Why (read-only investigation of the source).** Debian's and Ubuntu's
   `certbot.timer` has `OnCalendar=00,12:00`, `RandomizedDelaySec=43200` and
   `Persistent=true`. The update stops the timer for its whole transaction and
   turns it back on at the end. When an elapse was missed meanwhile (judged from
   the timer's stamp file), starting the timer starts `certbot.service` at once.
   The scheduler restore (`deploy/panel-tls-snapshot.sh`) then re-read every
   unit and required `certbot.service` to be exactly `inactive`; it read
   `activating` and the update failed. Depending on the hour, roughly one update
   in four or five meets this. Native records never did: their fresh guests had
   never triggered the timer, and the contract test's stand-in for systemctl
   never modelled a timer start that starts its service. Related latent defects:
   the pause stopped a running renewal (`systemctl stop certbot.service`); a
   `failed` `certbot.service` made every pause and restore fail (no
   `reset-failed`, rightly, so every recovery attempt failed too and a fully
   updated server would end at "recovery required"); and an update started
   while `certbot.service` was `failed` stopped at the TLS capture.
3. **What alpha.92 changes in the updater.** The renewal services are never
   stopped, started or reset by the update. Pausing stops the timers and then
   waits, read-only and at most 180 seconds per service, for a running renewal
   to finish; a failed last run is accepted as the owner's result. Restoring
   gives the timers back their load, enable and active state and checks their
   definitions; the services get back only their enable state and are checked on
   load and enable. A renewal that the timer starts (running, finished or
   failed) is the owner's renewal, not an update failure; the update's log says
   which, from the service's invocation before and after the timer start. The
   TLS capture accepts a failed renewal service and records it as "not
   running". The snapshot format is unchanged.
4. **What the page says now (from alpha.92 on).** The forward scheduler step
   has its own failure code, `update_finishing_scheduler`. While recovery owns
   the request the page keeps following: title **"Finishing the update"**, body
   "{version} is installed and running. One final step, turning automatic
   certificate renewal back on, did not confirm on the first try. The server is
   repeating it by itself. Nothing needs to be done; this page updates by
   itself.", the five steps with the last one **"Repeating automatically
   (attempt 1 of 3)"**, no red mark, no close button; the server's line sits
   behind a closed "Details" disclosure. When recovery verifies the update the
   page and the update card say **"Updated to {version}"** with the build line,
   the five steps done, one quiet line "One step was repeated automatically;
   nothing needs to be done." and a Reload button. Red is kept for
   `recovery_required`, a recovery paused at its retry limit, or an outcome that
   stays unreadable past two minutes; a verified return to the previous version
   is drawn as a warning and a read-only preflight stop as neutral. The update
   plan gains an additive step state, `retrying`, that older pages ignore. The
   recovery tool's status text (`cmd/recovery`) says the same in EN and TR. The build line on the card, in the dialog and in the sidebar now copies as
   it reads ("build 1743ac69edb0"); the full commit stays in the title and for
   screen readers.
5. **Who acts and how it resumes.** Nothing is asked of the owner while the
   server repeats the step. Only at a pause (all automatic attempts used) does
   the owner act, with the recovery journal command shown on the page.
6. **Tests.** Contract tests with a native-like stand-in for systemctl
   (`deploy/test-fixture-certbot-renewal.sh`): a timer start that starts its
   renewal (activating, active, finished, failed), a renewal failed before the
   update, a renewal running during capture and pause (waited for, never
   stopped; refused past the bound), an owner change of the timer still
   refused; the recovery runner's restore with the real helpers. Negative
   controls: the previous helper reproduces Frankfurt's line ("scheduler is not
   in a stable state for certbot.service (rc=3): activating"); a pause that
   stops the service and a capture that refuses a failed service each fail.
   Go: the plan's `retrying` state for each recovery record, the typed code
   through the shell publisher and the reader, the owner text. Web: the real
   update provider mounted (recovering, then succeeded, then a paused control),
   negative-controlled against the previous component; the card's repeated line
   and copy-clean build line.
7. **Native record set19.** [set19](../deploy/e2e/release-recovery/evidence/set19-20261016/README.md): four labs on Debian 13 (QEMU/KVM, test-licence builds, outbound 443 refused, the lab's changes to Certbot's units recorded), the owner's update in a real headless Chrome from alpha.90 to a candidate built from this branch. With `certbot.timer` made to catch up when the update turns it back on (run c), `certbot.service` started at 17:07:37Z during the update's last step and the update ended `update_verified` two seconds later, with `previous_failure=none` (no failure, no recovery). With `certbot.service` failed before the update and failing again at the timer start (cell failed), the update ended the same way and the service stayed failed. alpha.90's page drew the steps and "Updated to v0.1.0-alpha.92" with no alert and no red; after the reload the candidate's card copied its build line as exactly `build 16cbfc877bd4`. Two harness findings were corrected between runs (the lab preparation must come before the pre-update state is read; on a guest booted minutes earlier the timer's random delay pushes the catch-up hours ahead, so the lab removed it with a recorded drop-in). The calm "Finishing the update" view was not drawn there, because with the corrected updater the step did not fail; it rests on the mounted web tests.
8. **What stays open.** The calm view is drawn by the page of the version that
   runs during the update, so it is first seen when a server updates **from**
   alpha.92; an update from alpha.90 or alpha.91 to alpha.92 is drawn by the old
   page (with the fixed updater it should not reach this step's failure). A
   browser whose record of the Frankfurt update was already closed keeps no
   "Updated to" card for it. P0.1-P0.5 stay **partial**; nothing here closes or
   advances a P0 item.

### Installed servers after the alpha.90, alpha.91 and alpha.92 publication: what the owner observed (2026-10-16)

The owner reported screenshots of two updates on 2026-10-16: alpha.89 to
alpha.90 on both servers, and alpha.90 to alpha.92 on both servers (about
19:10Z). They are observations of installed servers, not acceptance evidence,
and no text or screen was changed for this entry. They are set against D-024
(the current reason, who must act, the next action and how work resumes), D-033
(a screen that makes the owner wait shows that it waits; a good state is not
drawn as a warning) and the known-state rule. This entry answers the alpha.88
and alpha.89 entry above for the items reported; its unreported items stay
unreported unless named below.

1. **What happened.** The owner started every update from the panel's own
   update screen. Both servers went from alpha.89 to alpha.90, then both from
   alpha.90 to alpha.92. No server ran alpha.91: it was tagged but deliberately
   not put on the download portal, because the Frankfurt update below showed the
   updater defect it shares.
2. **Alpha.89 to alpha.90, Boston.** A clean update: the card "Updated to
   v0.1.0-alpha.90", build `1743ac69edb0`, five steps done; after "Check for
   updates" a green "You are on the latest version." That is the D-033
   correction this release made, seen on a server. The owner's copy of the card
   pasted the build line as "build 1743ac69edb01743ac69edb0e5723…": the short
   and the full id run together (corrected in alpha.92; not re-checked on a
   server).
3. **Alpha.89 to alpha.90, Frankfurt.** At T+01:23 the page showed a red cross,
   "Last recorded step: recovery in progress" and the server's raw English line
   "reviewed updater failed: exit status 1: Certbot renewal scheduler state
   could not be restored"; at T+01:39 "Update verified" for the same request. For
   16 seconds the page said "failed" while the server was finishing the update
   itself, and, as reported, nothing on the page told the owner that no action
   was needed. This is what
   alpha.92 changes: the update never touches the owner's renewal run, and
   while recovery owns the request the page keeps a calm "Finishing the update"
   view and draws a recovered success as "Updated to". That view is drawn by the
   page of the running version, so it is first seen when a server updates
   **from** alpha.92. Two observations stay open and unexplained here: the
   browser kept alpha.89's interface until the owner pressed Ctrl+Shift+R (the
   sidebar read alpha.89 while "Current version" read alpha.90, with the old
   warning-triangle line), and after the reload the page said "You are on the
   latest version." but showed no "Updated to" card, because the update had
   finished through the recovery record. A page that shows a version different
   from the server's, with no sentence about it, is an item for a later release
   under D-024; nothing was changed for it here.
4. **Alpha.90 to alpha.92, both servers.** Settings, CelikPanel updates reads
   "Current version v0.1.0-alpha.92" and "Current commit
   961f2cb2fcaeb48c08fc58828d15fe0b231e1e1a"; the sidebar reads "CelikPanel ·
   v0.1.0-alpha.92 · build 961f2cb2fcae"; and a card "Updated to v0.1.0-alpha.92
   — build 961f2cb2fcae" lists five completed steps. On Frankfurt too: no
   failure and no recovery this time. It is one update on each server; whether a
   catch-up renewal began during Frankfurt's update was not reported, so this
   is not acceptance of the renewal correction.
5. **What was not seen.** The live step view during the two updates (drawn by
   alpha.89's page and by alpha.90's page) was not reported in a screenshot;
   what the owner saw says nothing about it and must not be recorded as if it
   did.
6. **Not reported, so not recorded.** Frankfurt's Domains "Infrastructure zone"
   row, Boston's mail extension with the peer host record (alpha.91's work,
   delivered in alpha.92), the licence page, the Agent's version and the output
   of `postconf -n`. Each is "not recorded", not "worked" and not "failed".

### Installed servers on alpha.92: six small corrections (2026-10-16)

The owner sent screenshots of both installed servers on v0.1.0-alpha.92 on
2026-10-16 and decided each correction the same day. They are observations of
installed servers, not acceptance evidence. Each is set against D-024 (the
current reason, who acts, the next action), D-032 (the panel reads what it can
read) and D-033 (a good state is not drawn as a warning). The corrections are
in source for v0.1.0-alpha.93; nothing was changed on an installed server.

1. **Core Mail asked for Repair although mail was verified (Frankfurt).** The
   Core Mail card on Components read "Components are running. Run Repair to
   verify and reconcile…" in amber, while setup had installed and reconciled
   Webmail and Spam-Protected Mail and the Dashboard said mail was Ready. Both
   larger profiles contain Postfix and Dovecot and run the same mail stack, mail
   TLS and authenticated-submission reconciliation. **Fix:** a complete profile
   is verified when another profile that contains all of its components is
   verified on the same scan. Nothing else is relaxed: component state alone
   still proves nothing, a larger profile not ready on this scan does not count,
   and a profile whose own latest attempt is running or failed keeps its own
   state and warning. The page's profile decoder accepts a verified profile
   whose own attempt reads "none". **Who acts:** nobody; the card turns calm by
   itself after the update.
2. **"Repair webmail" was drawn as a warning (both servers).** The button beside
   an installed Roundcube had an amber border and background on every server.
   **Fix:** it is drawn like Manage, an ordinary secondary action; it is amber
   only when the Webmail profile reports a webmail problem
   (`webmail_unverified`, `roundcube_not_ready`). The per-row repair icon was
   checked: it appears only on a stopped service, where amber is correct, so it
   is unchanged.
3. **Jargon on the Dashboard (Frankfurt).** The Mail stacks card said "At least
   one mail profile has a fresh component scan and completed reconciliation."
   **Fix:** "Mail is installed and verified on this server." / "Posta bu
   sunucuda kurulu ve doğrulanmış." The meaning is unchanged.
4. **"Partially installed" with no mail component (Boston).** Only Nginx was
   installed, and the Mail stacks card said "Partially installed" with
   "Webmail: Some components are already present…". **Fix:** a mail profile is
   installed only through its mail components (Postfix, Dovecot, Rspamd,
   Roundcube). With only web-server parts present it is "not installed": the
   Dashboard card says "Not installed" / "Kurulu değil" in the neutral tone, and
   the Webmail card on Components keeps its "Some components are already
   present…" note in the muted tone with its Install action. One mail component
   still makes a profile partial, with "Continue".
5. **Raw profile ids in Recent activity (both servers).** "admin prepared
   protected-mail during setup", "admin prepared webmail during setup".
   **Fix:** a mail profile prepared during setup is said by its name: "prepared
   Spam-Protected Mail during setup" / "kurulum sırasında Spam Korumalı Posta
   profilini hazırladı". Components keep their own sentence.
6. **"1 items total" (Domains).** **Fix:** counts are pluralised: "1 item" /
   "{n} items"; Turkish does not pluralise after a number: "1 öğe" / "{n} öğe".
   The same line on Components, Databases, DNS records, mail accounts, team
   members, users and plans follows.

**Tests.** Go: the superset proof with four negative controls (no receipt, an
unverified receipt, Core Mail's own running or failed attempt), a larger
profile not ready on the scan, and the one-way relation; web-only components
with Roundcube and Postfix as controls, and a guard that every profile
component is a mail component or a shared web part. Web: the decoder with
running and failed controls; the Repair webmail button mounted alone and on the
mounted Components page (neutral, then amber for each webmail code); the
Dashboard words and states; the setup audit sentences with a component and an
unknown id as controls; the plural keys at every call site. **Open:** the
corrections are first seen after the owner updates to alpha.93 from the panel's
own update screen; nothing was measured on an installed server; P0.1-P0.5 stay
**partial**.

### Installed servers after the alpha.93 publication: nothing observed yet (2026-10-16)

v0.1.0-alpha.93 was published on 2026-10-16 (release at 22:04:09Z, then the
download portal). When this was written, Boston and Frankfurt were still on
alpha.92 and the owner had not updated either of them; only the owner starts
that update, from the panel's own update screen. So there is **no** owner
observation to record: the six corrections in "Installed servers on alpha.92:
six small corrections" above are in the published release but have not been seen
on an installed server, and no text or screen was changed for this entry. The
first update from alpha.92 is also where the calm "Finishing the update" view
(D-024, D-033) could first be seen. Nothing is "worked" or "failed" until the
owner reports it. P0.1-P0.5 stay **partial**; this entry closes and advances
nothing.

### Ready bundles: installing a group of components, one at a time (D-034, 2026-10-17)

A ready bundle (D-034) is a shortcut over the catalogue's own components, shown
as one line at the head of a Components category. In source for the
v0.1.0-alpha.94 candidate; nothing was run on an installed server.

**What the owner sees and who acts.**

- **Offered.** The strip names the bundles; choosing one says what it installs,
  which parts are already installed and kept, and which are not needed because
  their role is already filled (an add-on under Apache needs no Nginx). The
  owner acts: Install….
- **A mail bundle** opens the existing mail install dialogue (host name, DNS
  notices, the setup route on a prepared server). Everything that dialogue and
  the mail profile operation already say applies unchanged. Before the DNS
  identity is ready the email strip says one line (where the record is created
  on a secondary DNS server) and offers no mail install; an installed mail
  bundle stays visible beside it.
- **A database or web bundle** asks once, listing what will be installed, what
  is already installed and what is not needed, and says how it runs. Then the
  panel acts: one ordinary component install per missing component, in the
  Panel's order. The operation screen names the step ("PHP-FPM (2/3,
  phpMyAdmin web tool)") and the strip says "2/3 · installing PHP-FPM" with a
  moving bar (D-033). Nobody needs to do anything while it runs.
- **One at a time, only its own.** The next install is sent only after the
  previous operation, this step's own component install, has ended and the
  operation tracker has read the components again; the host keeps one active
  operation. A poll never sends an install. Before each step the page reads its
  change gate again (an unverified page state, a host not ready for changes).
- **When it stops**, the strip says how far it got, why, and offers Continue,
  which installs only what is still missing:
  - a failed component: its own guidance (D-024) is shown by the operation
    screen, as for an install from its row; nothing installed is removed;
  - another operation (started elsewhere) ran instead of this step: "Another
    operation is running on this server; continue when it finishes.";
  - changes are paused (the reason is at the top of the page): continue when
    they are allowed again;
  - the install was not started: the notice says why.
- **How it resumes.** Continue lives in the page. After a reload nothing
  continues by itself: the bundle is offered again, and Install installs only
  the missing parts (a database or web bundle is never "partial").
- **Installed.** "… installed and verified" with a green check, or "installed,
  not verified" in grey. For a mail bundle the action is Repair (a text link
  when verified, a button when not): it opens the mail dialogue, which says
  that Repair completes what is missing and verifies the setup and that
  nothing installed is removed; there is no read-only verification of a mail
  setup. For a database or web bundle Verify reads the components again,
  changes nothing and stays usable while changes are held; a stopped component
  shows its own red "Stopped" in its row.
- **Reasons said again.** A mail bundle's last failed attempt (with the Panel's
  error), a running attempt, or the Panel's warning (webmail not verified yet,
  Repair to verify, parts already present, a webmail runtime that is not ready,
  the last in Amber Ink) is said under it in the strip; a failed or running
  mail attempt is also a line of the Dashboard's Ready bundles card.
- **Blocked.** The reason in grey, with no button: a conflicting component, a
  requirement outside the bundle, or a component not offered on this platform
  (an add-on is blocked alone, never its parent).
- **Not known.** Without a fresh component check the strip claims nothing: it
  says that the bundles are shown once the components have been checked, and
  the Components page checks by itself (D-032). The Dashboard card says "not
  checked yet" (with the check), "checking", "held by a change", "could not be
  checked" or "not checked in the last 5 minutes", each in its own words.

**Tests.** Go: the registry; the states of every bundle on an empty server,
Boston-like and Frankfurt-like scans; Repair for an unproven mail bundle; a
stopped component; a component bundle with parts present offered, never
partial; Apache filling the web-server role for an add-on; an add-on not
offered on pacman; an installed mail bundle beside the DNS refusal; the payload
at its fill points. The mail profile view tests pass unchanged; their blocking
and readiness moved into shared helpers, and the frontend source contract of the
former cards was rewritten for the strip (with the client's DNS gate kept). Web:
the decoder's closed states and actions per route, the strip's choices on both
servers, the reasons said again, and mounted: three states, Repair for mail and
a read-only Verify, the Apache split, the installed view, and the sequence
through a stand-in tracker (one at a time, no step without a fresh scan, a
failure, an operation that was not the step's, a closed gate, no continuation
after a reload). **Open:** nothing was measured on an installed server; the
sequence has not run against a real Agent; P0.1-P0.5 stay **partial**.

### Installed servers after the alpha.94 publication: nothing observed yet (2026-10-17)

v0.1.0-alpha.94 was published on 2026-10-17 (release at 00:30:13Z, then the
download portal at about 00:48Z). When this was written, Boston and Frankfurt
were still on alpha.92; the owner had not updated either of them, and had not
reported updating to alpha.93 either. Only the owner starts that update, from the
panel's own update screen. So there is **no** owner observation to record: the
ready bundles above are in the published release but have not been seen on an
installed server, and no text or screen was changed for this entry. Three small
items found in review stay open for a later release: the gate between a
bundle's install steps can miss a state-unverified flag for one render (the
server is still read fresh and refuses what it must); Verify can be pressed while
an install runs and then gets a busy refusal; and the strip says "installing"
briefly before anything is sent. Nothing is "worked" or "failed" until the owner
reports it. P0.1-P0.5 stay **partial**; this entry closes and advances nothing.

### Installed servers on alpha.94: one bundle list on every server (D-034 amendment, 2026-10-17)

The owner looked at Components and the Dashboard on Boston and Frankfurt after the
alpha.94 update and said "ok. sorunları tekrar değerlendir ve düzelt" (evaluate
the problems again and fix them). The observations below come from the owner's
words and screens as the release preparer understood them; they are not stored as
files here, and nothing was run on an installed server. In source for the
v0.1.0-alpha.95 candidate. This entry replaces "nothing observed yet" above.

**What the owner reported.**

- **Two servers, two lists.** On Boston the MariaDB bundle was not shown although
  it could be installed, and the Dashboard still counted it ("5 more bundles can be
  installed") while not counting the visible phpPgAdmin add-on. Core Mail was a
  chip on Boston and missing on Frankfurt. The cause was alpha.94's rule "the
  installed line plus at most one more offer", which hid sibling bundles. The rule
  was the release preparer's mistake, not the owner's, and it is withdrawn.
- **Row actions and columns.** Stop was an empty square that read as a checkbox;
  restart, stop and delete did not look like one family; the desktop version
  column showed dashes; "PHP-FPM" broke at its hyphen in a requirement badge;
  "Repair webmail" stood on a Roundcube row that reported no problem.
- **Roundcube leftovers on Boston** with nothing on the row to clean them up.
- **Counts.** The sidebar counts were filled pills; the Dashboard said "Domains 0"
  on Frankfurt while the Domains page lists the infrastructure DNS zone.

**What this candidate changes, and who acts.**

- **The strip.** Every Components category shows the same bundles in the same
  order on every server; only the state on each chip changes (words and form,
  never colour alone):
  - a check mark and the name: installed and verified (nothing to do);
  - "Core Mail · included": a verified mail bundle contains it and the contained
    bundle is itself installed and verified with no failed or running attempt of its
    own (nothing to do; otherwise it reads "not verified" with its reason);
  - a grey dot and "not verified": the owner opens the chip and chooses Repair
    (mail) or Verify (components);
  - outlined "Name · Install" or, for add-ons, "· Add": the owner acts;
  - "n of m installed · Continue": a mail attempt is partly done; the owner
    continues. A mail chip that says "Install" (Spam-Protected Mail beside an
    installed Webmail, which the Panel calls partial only because the parts are
    shared) opens the mail dialogue in its install form, not "continue";
  - muted text with a short reason ("phpMyAdmin · needs MariaDB"), a quiet button:
    pressing it, by keyboard or touch, shows the full reason on a line under the
    chips (the tooltip stays but is no longer the only way); the owner first installs
    what the reason names, and nothing else can be done on that chip;
  - under the chips, with the reason, only attempts that failed or are running and
    typed warnings on chips that are not verified or only partly installed (never
    the "some parts are already present" note);
  - a stale scan is one muted line, and the Components page checks by itself
    (D-032).
- **The Dashboard card** is one summary line ("7 installed and verified · 1 can be
  installed"), then only the problem lines, then "Open in Components". It counts
  exactly as the chips are drawn: every registry entry, add-ons included; "can be
  installed" is available or partial, blocked is not counted; "included" counts as
  installed and verified, but a bundle whose own last attempt failed or runs is
  never counted as installed and verified, and a bundle that is not verified and
  also has such an attempt is one line, with the reason. The never-checked,
  checking, held, could-not-check and
  not-recent sentences are unchanged. It installs nothing, and a poll never starts
  a change.
- **Installing a database or web bundle.** The sequence semantics are unchanged
  (one ordinary component install at a time, each only after the previous one, this
  step's own, has ended with a fresh scan; the first failure, a foreign operation
  or a closed gate stops it; Continue installs only what is missing; nothing
  continues after a reload). New wording: while the page reads the change gate and
  the install request is not yet accepted the chip says "Checking the server before
  installing X…"; only after the request is accepted does it say "2/3 · installing
  X" with a moving indicator. Nobody needs to do anything while it runs,
  and the other chips are disabled. The gate between steps reads the
  state-unverified flag through a reference set at the moment the flag changes
  (read before and after the readiness read), so a flag that changes between steps
  is not missed.
- **Verify of a component bundle** only reads. It is held, with its reason shown
  ("A component operation is running on this server; verify once it has
  finished."), while a component operation runs (the tracker is locked, a bundle
  sequence is active, or the host reports `panel_operation_active` or
  `agent_mutation_active`). The owner waits for the operation to end and presses
  Verify again. It stays usable while changes are held for other reasons, because it
  changes nothing: also on `host_lock_busy` and `package_manager_active`, because
  the rescan endpoint refuses only for a running server setup, an active service
  operation or an active Agent mutation.
- **Repair of a mail bundle** lives in the installed chip's dialogue (it completes
  what is missing and verifies the setup; nothing installed is removed). There are
  no Repair links on the strip. Roundcube's "Repair webmail" stands on the
  component row only when the server reports a webmail problem.
- **Roundcube leftovers.** The Roundcube row carries a muted note ("An earlier
  Roundcube install did not finish; its files may still be on this server." or "…
  removal did not finish; …") and a neutral secondary "Clean up leftovers…" button
  only when the Panel's own record shows an unfinished Roundcube install or removal
  (the newest Roundcube install or removal entry in the Panel's audit log is a
  failed install or a partial or failed removal, sent as the additive payload field
  `webmail_cleanup`) or the webmail profile's last attempt failed. A later clean
  install or removal ends the offer; without a record the row says nothing (Boston
  has no such record, so its row shows no leftovers offer). Roundcube's own
  component page always has a "Clean up leftovers…" link that opens the same
  confirmation on the Components page (`/components?cleanup=roundcube`). The Panel
  still cannot see whether files are actually left on disk; it relies on its own
  record. The owner decides; the
  confirmation lists exactly what the Agent removes: `/var/lib/celikpanel-webmail`
  (Roundcube's files, its own settings and address-book database),
  `/var/lib/.celikpanel-webmail.stage`, `/var/lib/.celikpanel-webmail.retired*`,
  `/var/lib/..celikpanel-webmail.stage.retired*` (copies from an interrupted
  install or removal), `/etc/nginx/conf.d/celikpanel-webmail.conf` (then Nginx is
  reloaded) and `/run/celikpanel-webmail.sock`; and that mailboxes and Maildir
  data, other sites, Nginx, PHP-FPM and packages are not touched. Danger style stays
  on the dialogue's confirm button only. A web test keeps the listed paths equal to
  the Agent's constants.
- **Versions.** A version is shown only where the scan knows it (PHP-FPM, Node.js)
  as small monospaced text under the description. The desktop column of dashes is
  gone. This is a limit, not a fix: see the open item below.
- **Row actions and counts.** Stop is a stop sign in a circle; restart, stop,
  start, repair and delete share one outlined icon button (neutral at rest, tone
  only on hover or focus); requirement badges and chips keep component names whole;
  sidebar counts are plain muted numbers (a count nobody took is a dash, never 0);
  the Dashboard Domains tile and the sidebar Domains badge use one helper
  (`domainsCount`): domains plus the DNS-only infrastructure zones the Domains page
  lists (a zone that became a website counts once, as that website), so tile,
  badge and page agree. It is a number only when both reads answered; while either
  is read the tile shows the loading mark; when one could not be read it is
  unknown, never "domains + 0" (an earlier number is kept only when both reads had
  one); non-administrators, who have no zone read, count domains alone. The
  Dashboard's "nothing needs your attention" sentence is
  now "Nothing needs your attention. CelikPanel checked the certificates, the
  firewall and the installed components."; it still appears only when every read
  was answered and the components scan is fresh.

**Tests.** Web: the bundle words against the Panel's code list, the decoder and the
strip's choices; mounted tests on a Boston-shaped and a Frankfurt-shaped payload
(the same chips; MariaDB visible on Boston; Core Mail included on Frankfurt; an
add-on blocked with its reason; the Dashboard count equal to the installable chips;
no Repair link on the strip; the installed chip's dialogue with Repair or Verify);
the three review items; the leftovers dialogue, its path list and the record rule
(record, no record, deep link); the row actions,
version rule, sidebar counts and Dashboard card contracts. Go: an add-on is always listed;
before its parent is installed it is blocked and names the parent it needs (MariaDB
or PostgreSQL); and the mail profile frontend contract. **Open:** nothing was measured on an installed server; the
bundle sequence has not run against a real Agent; installed package versions for
every component are not read (a new Agent read would be needed); whether Roundcube
leftovers are actually on disk cannot be seen (the Panel relies on its own record);
P0.1-P0.5 stay **partial**; this entry closes and advances nothing.

**Independent review of the candidate (2026-10-17).** An independent review found
ten problems; they are fixed and the entry above describes the
corrected behaviour. What changed: (1) Roundcube leftovers are offered on the row
only with the Panel's own record (or a failed webmail attempt), and always on
Roundcube's own page; (2) the installed bundle dialogue describes the bundle
("PostgreSQL for your sites' databases.") instead of "Installs …"; (3) the lines
under the chips are only failed or running attempts and typed warnings on chips
that are not verified or only partly installed; (4) "included" only for a contained
bundle that is itself installed and verified with no failed or running attempt;
(5) one Domains count for tile, sidebar badge and page; (6) one Dashboard line per
bundle that is not verified and has an attempt; (7) a blocked chip is a quiet button
that shows its full reason under the chips; (8) Verify stays usable on
`host_lock_busy` and `package_manager_active`; (9) wording "2/3 · installing
PHP-FPM" and "n of m installed"; (10) a mail chip that says "Install" opens the mail
dialogue in its install form. Evidence on the final candidate tree: web `npm test`
1599 passed, 0 failed, `npm run build` succeeded; Go `./cmd/panel/` and
`./internal/...` 7124 passed, 0 failed, 44 skipped, `go vet ./cmd/panel/` and
gofmt clean; the new Go test is webmail_cleanup_record_test. Browser batch 20 was
looked at twice before the review fixes; after the review its Boston scenario
opens the cleanup through `/components?cleanup=roundcube`, and **it was not re-run
after the review fixes.** No schema change (44), no Agent change, no native record,
P0 stays partial.

### Installed servers after the alpha.95 publication: nothing from alpha.95 observed yet (2026-10-17)

v0.1.0-alpha.95 was published on 2026-10-17 (release at 11:01:22Z, then the
download portal at about 11:09Z). The owner updated Boston and Frankfurt to
alpha.94 that day from the panel's own update screen and sent Dashboard and
Components screenshots; alpha.95 is the correction of what those screens showed
(see the entry above). One Boston Components screenshot was a stitched full-page
capture with repeated headings, not a page defect. Boston and Frankfurt are on
alpha.94 until the owner updates them, and only the owner starts that update. So
there is **no** observation of alpha.95 on an installed server to record, and no
text or screen was changed for this entry. Small items stay open for a later
release: Verify can still get a busy answer while the host's package manager or
host lock is busy; a failed Webmail attempt keeps the Roundcube cleanup offer on
the row after a later clean removal; the cleanup link from Roundcube's page
reopens the confirmation on a reload; dialog buttons are 34 px on a phone; the
browser screen check was not re-run after the last review fixes; and installed
package versions for every component are still not read. Nothing is "worked" or
"failed" until the owner reports it. P0.1-P0.5 stay **partial**; this entry
closes and advances nothing.

### Update discovery and the update screen (D-035, 2026-10-17)

The owner asked, while updating to alpha.95, that the panel check for updates at
regular intervals, warn that an update exists, and help with the update (the
owner's words are in D-035). In source for the v0.1.0-alpha.96 candidate; nothing
measured on an installed server; no native record, because the updater's mutation
path is unchanged.

**Who acts.** The panel looks by itself; nobody has to press anything to learn
that a release exists. The owner acts only to start an update, from the panel's own
update screen (Settings → CelikPanel updates). Nothing installs by itself, and an
available update is information, never an alarm.

**What the panel does by itself.**

- A read-only check of the signed release at celikpanel.net, made by the panel
  process, about 2 minutes after the panel starts and then every 12 hours (with a
  random spread of 30 seconds at the start and 30 minutes afterwards). It is the
  same check as the "Check for updates" button. One check is bounded at 40 seconds.
  It changes nothing on the server and writes no update record. (Its readiness
  read is the readiness check's: it takes the panel's own change lease only for a
  quick in-process check and releases it before asking the Agent. Writing a
  result holds the lease only for that check and the write itself.)
- After a failed check the next try is in 1 hour, then in 3 hours, then the
  12-hour period again; a successful check resets this. There is no retry storm.
- It is skipped, and tried again in 1 hour, when a check cannot be made safely:
  the panel accepted an update start in the last hour; the Agent reports another
  change in progress or a state it cannot verify; server setup is changing the
  server (setup waiting for a DNS record does not stop it); or the Agent does not
  answer. A skip is an unmet condition, not a failure. A busy package manager does
  not skip it, because reading the release does not touch packages. A skip is kept
  in memory only: it never replaces the known result, and the card says it beside
  that result.
- It never runs while the panel is shutting down; an interrupted check keeps
  nothing. Switched on again, the schedule continues 12 hours after the last
  completed check.
- The owner can switch it off in Settings → CelikPanel updates, "Check for updates
  automatically" (on by default): "Once every 12 hours the panel asks
  celikpanel.net whether a newer signed release exists. Nothing is installed by
  itself." Off means the schedule makes no network read at all; the "Check for
  updates" button still works. If saving the setting fails: "The setting could not
  be saved and is unchanged. Try again."
- The result is stored, but never while an update is admitted or running: right
  before writing, the panel reads again that no update was admitted and that the
  server reports no change in progress; otherwise it keeps the result in memory,
  shows it, and writes it on the next idle pass. (A write during the updater's
  read-only check would make that check stop.) A failed check keeps the release
  that was found before it, so a passing outage does not hide an update that is
  still waiting. After an update, a stored release that the panel already is (or
  that is older than it) is cleared, and the notice disappears.

**What the owner sees in each state.** Only administrators see or read any of it.
The update card opens already knowing the stored result, without a button press
and without a call to the release server. (Since the alpha.103 candidate, opening
it checks again when the known result is older than ten minutes and automatic
checks are on; see "Installed servers on alpha.100: an old offer on Frankfurt, an
empty card on Boston" below.) It has one status line:

| State | What the status line says |
|---|---|
| Never checked | "This panel has not checked for updates yet." |
| Current | "You are on the latest version (checked 2 hours ago, automatically)." (after a manual check: "You are on the latest version (checked 2 hours ago).") |
| Update available | "v0.1.0-alpha.96 is available (found 2 hours ago)." |
| Earlier attempt stopped | One notice above "Before you update", neutral because nothing was changed: "An earlier update to this version stopped before changing the installed version", then "{version} was tried on this server on {time} and stopped before changing the installed version or its data; this server runs {current} as before. Starting it again is safe; if the reason recorded for that attempt names a condition on this server, resolve it first." An attempt that was rolled back or failed keeps the attention mark and its own words. |
| Automatic check failed | "Last automatic check: 2 hours ago — could not get a verified answer from the release server (celikpanel.net)." then "The next check runs by itself at 15:30; you can also check now." |
| Result not known (timeout) | "Last automatic check: 2 hours ago — the check did not finish in time, so its result is not known." then the same next-check line |
| Skipped | Said under the known result, which stays: "The last automatic check was skipped 2 hours ago: another change was in progress on the server." Other reasons in the same place: "an update was in progress"; "server setup was changing the server"; "the server's change state could not be read"; "the panel's Agent did not answer". |
| Switched off | "Automatic checks are off. Press "Check for updates" to look now." |
| Reading | "Reading the last update check…"; if the stored result cannot be read: "The result of the last update check could not be read. Nothing was changed; you can check now." |

Other reasons a failed check can give, in the same sentence: "this panel and its
Agent cannot use signed updates as they are installed"; "the Agent reported a
different running version than the panel"; "the answer was not a valid signed
release for this server"; "the panel's Agent did not answer" (a manual check only:
an unanswered automatic check is skipped instead).

When an update is available, the card shows "Before you update": "The panel and
its Agent restart once, for about N seconds." (N comes from the last measured
restart, at least 90); "Hosted websites, mail, DNS and databases keep running
during the update."; "This is an alpha release: a current backup of important data
is recommended before you update." (plain muted text, not an amber box); "Nothing
starts by itself: the update begins only when you press the button below."; "You
can follow every step on this page; it reconnects by itself after the restart."
Then the readiness result ("The server is ready for the update." with a check
mark; a busy server keeps its attention box and reason) and one filled button,
"Update to v0.1.0-alpha.96". "Check for updates" is outlined. The version, commit,
platform, sequence, package size and SHA-256 are in a collapsed "Technical
details". While the button's own check runs the card says "Asking celikpanel.net
for a newer signed release…" with motion.

Outside the card, when a release is available (and only then): a small link under
the version line in the sidebar, "Update available · v0.1.0-alpha.96"; one quiet
row at the top of the Dashboard, "A new CelikPanel version is available:
v0.1.0-alpha.96", with "Review and update" and "Remind me later" (hides the row for
24 hours in this browser for that version; the sidebar link stays); and, in
Settings, a small dot and "Update available · v0.1.0-alpha.96" beside "CelikPanel
updates". The Dashboard row is not part of "Needs attention", because an update is
not a problem. **A failed, unknown or skipped automatic check shows nothing outside
the update card.** The browser reads the stored result once per screen when its
copy is older than 5 minutes, and again every 30 minutes and when the tab is shown
after that long, only while visible (reads only).

**How a failed check resumes.** Nothing needs to be done. The panel and the hosted
services work as before. The next try is in 1 hour, then in 3 hours, then at the
12-hour period; the status line gives the time of the next check. The owner can
press "Check for updates" at any time. A release found earlier stays offered
through a failed check.

**Three states that are kept apart** (D-024):

- *Verified failure.* The panel asked and got no verified answer ("could not get a
  verified answer from the release server"; "the answer was not a valid signed
  release for this server"; "the Agent reported a different running version than
  the panel"). Who acts: nobody, or the owner may check now.
- *Not known.* The check did not finish in time (the 40-second bound): the result
  is not known, which is not a failure and not "no update".
- *Skipped.* A condition was not met (an update, setup or another change is in
  progress; the Agent did not answer). The check was not made, so nothing is known
  from it; it is tried again in 1 hour and is not counted as a failure.

**Start is unchanged.** The panel runs the discovery again and requires the exact
same target before any start. An update never starts by itself, from a schedule, a
poll or a notice; only an administrator starts it, from the panel's own update
screen. Installed panels are updated only by their owners.

**API (administrators only).** `GET /api/v1/panel/update/discovery` returns the
stored result and the switch without calling the Agent or the network; `PUT` on the
same path saves the switch. The existing `/update/status` answers one update
request's status by its request id and kept its shape, so the new read has its own
path.

**Open.** Nothing is measured on an installed server. The scheduled check has not
run against a real Agent or the real release server (Go tests fake the Agent; the
browser batch uses a loopback mock). P0.1-P0.5 stay **partial**; this entry closes
and advances nothing.

### Frankfurt's update to alpha.95 stopped in the read-only check (2026-10-17)

**Observed by the owner.** The update of Frankfurt to v0.1.0-alpha.95, started from
the panel's own update screen, stopped in its read-only check. This is the owner's
report and screen as the release preparer understood them; nothing was run on
Frankfurt, and nothing from it is stored as a file here. Boston: nothing about its
alpha.95 update is recorded here.

**What is known now.**

- Frankfurt stayed on alpha.94. A stop in the read-only check happens before the
  installed version is changed or any service is stopped, so nothing installed was
  changed.
- The stop dialog showed only the generic reason: "Reason: a read-only check could
  not verify the current installation."
- The concrete cause is **not known**. The Details text of that dialog is pending
  from the owner. No cause is guessed here.

**What the alpha.96 candidate changes about it (in source).** Two steps of the
recovery tool's read-only check had no words and fell back to the generic reason;
they now say what they mean. `mode`: "Reason: the recovery tool was asked for a
kind of check it does not know, so it did not check the installation." `owner`:
"Reason: the read-only check was not running with the server's administrator (root)
rights, so it could not read the installation." For any other step the page has no
words for, the server's own first diagnostic line is now shown under the generic
reason ("The server reported: …", sanitized), instead of only inside the collapsed
Details. These texts do not say that either of these steps is what stopped
Frankfurt. Whether it was one of them, or something else, is decided by the owner's
Details text, not by this entry.

**Next action.** The owner sends the Details text of the stop dialog. When it
arrives, this entry is completed with the verified cause and, if the cause is on
the server, the owner's next step in the panel or with a short terminal command.
Until then nothing is guessed, and the owner decides when to start the update
again. P0.1-P0.5 stay **partial**; this entry closes and advances nothing.

### Installed servers after the alpha.96 publication: Frankfurt's alpha.95 stop still unexplained (2026-10-17)

v0.1.0-alpha.96 was published on 2026-10-17 (release at 18:03:34Z, then the
download portal at about 18:10Z). That day the owner started the updates of
Boston and Frankfurt to alpha.95 from the panel's own update screen. Frankfurt's
update stopped in the read-only check before changing anything ("a read-only
check could not verify the current installation"); the server stayed on alpha.94.
Boston's result had not been reported. **Who must act:** the owner, by sending the
Details text of the stop dialog; **the next action** is that text, and nothing is
guessed before it arrives. Starting the update again is the owner's decision, from
the panel's own update screen. alpha.96 is the answer to the owner's request for
periodic update checks, an update notice and help with updating (see the entries
above), but it cannot announce itself to a panel still on alpha.95, because the
scheduled check exists only from alpha.96 on: on those panels the owner looks on
the update screen. There is **no** observation of alpha.96 on an installed server
to record, and no text or screen was changed for this entry. Open: the cause of
Frankfurt's stop; the Turkish screen catalogues are nearly full; a manual check
result held in memory while the server is busy is lost on a restart; nothing
measured on an installed server or against the real release server; browser batch
21 was not re-run after the last review corrections; installed package versions
for every component are still not read. Nothing is "worked" or "failed" until the
owner reports it. P0.1-P0.5 stay **partial**; this entry closes and advances
nothing.

### Installed package versions on Components and the component pages (D-036, 2026-10-21)

In source for the v0.1.0-alpha.97 candidate; nothing measured on an installed
server.

**What the owner sees.** On Components, a row of an installed component says the
version its package database reports, in its short form (`1.26.3` for
`1.26.3-3+deb13u1`), in mono; the tooltip has the full version and "from the system
package database". On a desktop the versions stand in their own column, which is
drawn only when at least one installed component on the page has a known version;
on a phone, and when no version is known, the version is under the description.
PHP-FPM and Node.js keep their installed copies' versions. Every component page has,
under its name and status, "Installed version: 1:11.8.3-0+deb13u1" and "Read from the
system package database."

**States and their words.**

- Known: the short form on the row, the full form on the page, the source line.
- Several versions: the component's packages report different versions (for example
  SpamAssassin and its milter). The row says "several versions"; the page says "Its
  packages report different versions:" and names each package with its version. No
  single version is chosen.
- Kept: at the last check the server's package manager was busy, so the version was
  not read again; the earlier reading is shown, and said as such: "Read from the
  system package database on {time}. At the last check the package manager was
  busy, so this earlier reading is shown; the next check reads it again." Who acts:
  nobody; the next component check (opening Components, Rescan, or the conditional
  check of a component page) reads it again.
- Unknown: nothing is said. No dash, no "default", no guess. This covers a component
  that is not installed, a component without packages on this family, a read that
  failed or timed out (10 seconds), a version text that is not one a package
  database prints, a record from a Panel before alpha.97, and an Agent that does not
  have the read yet (during an update the Panel and the Agent can be on different
  builds for a moment).

**What it never does.** The read is a query of the package database only; it does
not install, upgrade, lock, refresh lists or reach the network, and it does not run
while a package operation holds the package manager (the check itself only reads
the process and lock tables). It adds no timer: it rides the existing component
scans. Nothing offers an update because of a version shown here.

**Where the texts are.** `services.version*` and `component.packageVersion*` in
`web/src/i18n/screens/components/` (EN and TR). The screen catalogue is split into
parts since alpha.97, one directory per group of screens under
`web/src/i18n/screens/` (setup, sites, siteConfig, dnsCertificates, components,
mailDatabases, security, dashboard, settings); older entries above that name
`web/src/i18n/screens/server` or `screens/en.ts` refer to the files before that
split, and the same keys are now in the part that holds their prefix. Where a new
key goes and how a part is split again is in the header of
`web/scripts/check-bundle-budget.mjs`.

P0.1-P0.5 stay **partial**; this entry closes and advances nothing.

### Why the alpha.95 stop on Frankfurt showed no reason (2026-10-21)

**The cause of the stop, confirmed.** The owner ran the read-only commands given on
2026-10-21 on Frankfurt. The stored line of the stopped request (its record under
`/var/lib/celikpanel-release-state/self-update/`, request
`717f77125027d4ad6b284f2d1f1bd3b0`) is
`!! CELIKPANEL_UPDATE_FAILURE code=package_manager_busy state=unchanged reason=the host package manager is active detail=`,
at 2026-10-17T12:25:23Z: Debian's automatic package updates were running at that
moment. The update stopped in its read-only check before anything was changed; the
server stayed on alpha.94, as recorded on 2026-10-17. Nothing about it needs
repairing. **Who acts:** the owner, when convenient: start the update again from the
panel's own update screen once the package manager is idle. Nothing starts by
itself.

**Why the dialog said only "a read-only check could not verify the current
installation".** A read-only code investigation of the alpha.94 to alpha.96 source
found four separate reasons, all in how the reason reached the page, none in the
update itself:

1. The recovery tool's check reported the busy package manager as a recovery
   runtime preflight stop, and `update.sh` records that code beside the request
   (the recovery record's cause), while the summary line it prints says
   `package_manager_busy`. The page took the record's code as a preflight stop and
   looked for a step in the summary; a `package_manager_busy` line has none, so the
   generic reason was drawn (`web/src/lib/systemUpdateOutcome.ts`,
   `web/src/lib/systemUpdateFailure.ts`).
2. Any update summary longer than 240 bytes or carrying a path was rebuilt by the
   Panel from its closed tokens, and the diagnostic was dropped
   (`cmd/panel/system_update_handlers.go`), so for a stop with a long or path-bearing
   line the dialog's Details, and alpha.96's "The server reported" line, had nothing
   to show. (Frankfurt's busy line itself is short and plain and was not cut; this
   affects other stops.)
3. A stop that happens before the recovery tool prints a `step=` line, for example
   when its launcher's metadata check fails, is reported with the step
   `compatibility` (`update.sh`, `fail_recovery_runtime_preflight compatibility`),
   for which the page had no words.
4. alpha.94's dialog showed the generic reason whenever the server screen catalogue
   had not loaded yet, even for a step it has words for (the five refused-check
   steps and two reason classes live in the screen catalogue).

**What the alpha.97 candidate changes (in source).**

- A busy package manager is a calm stop with its own words, in the stop dialog
  ("Reason: the server's package manager was busy, for example with automatic
  security updates. Nothing was changed." and "Start the update to {target} again
  when it has finished; the update card in Settings says when the package manager
  is free. Nothing starts by itself."), whether the record names a preflight stop
  (Frankfurt's shape) or no cause, and in the update card's notice for that earlier
  attempt ("… The server's package manager was busy, for example with automatic
  security updates. Nothing was changed; this server runs {current} as before.
  Start the update again when it has finished."). The card reads that attempt's own
  stored summary once (a GET) to know it; its existing quiet readiness re-read then
  says "The package manager has finished. The update can be started again." or "The
  package manager is still busy. This card checks again by itself and says when the
  update can be started; nothing starts by itself."
- A preflight stop keeps a bounded, sanitized diagnostic: the recovery tool's first
  line after its step, or the checker's line as the detail; first line only,
  printable ASCII, at most 240 characters, URLs and paths outside the product's own
  replaced, assignment values and long token-like runs hidden.
- `compatibility` has words: "Reason: the server's recovery tool could not be
  started or its installation could not be verified. The server administrator
  checks it, using the server's line below; starting the update again is safe once
  it is corrected." The server's first line is shown under it.
- While the screen catalogue is still loading, a step's reason line says "Reading
  the reason…" instead of the generic reason; the generic reason remains only when
  the screen copy could not be loaded at all.

These are changes to what the page says. The updater's mutation path is unchanged.
Nothing was run on Frankfurt or Boston by the release preparer; the owner's
commands were read-only. Boston's result of its alpha.95 update has not been
reported. P0.1-P0.5 stay **partial**; this entry closes and advances nothing.

### alpha.97 after its independent review: what changed in these two entries (2026-10-21)

In source for the v0.1.0-alpha.97 candidate; nothing measured on an installed
server.

- **Installed states.** A Debian or Ubuntu package counts as installed whenever dpkg
  says so (current state "i", no error flag), also when it is held or marked for
  removal; a package that needs reinstalling has no version shown.
- **A kept reading that stays kept.** When the package manager has been busy at
  every check for more than a day, the component page adds: "The package manager
  has been busy at every check for more than a day. If no installation or update is
  running on the server, the server administrator checks whether a package
  operation is stuck." Who acts: the server administrator, only if nothing is
  running. A pacman lock file left by a killed pacman no longer counts as busy
  without a pacman process.
- **The stop reason never waits for ever.** A reason whose words are already in the
  loaded copy is shown at once (the recovery tool's eleven steps and the generic
  reason are boot copy). One whose words are in the settings part of the screen copy
  (the busy package manager, the `compatibility` step, the refused-check steps) says
  "Reading the reason…" while that part loads, and after 10 seconds, or when the
  screen copy failed, the boot copy's own sentence (for a busy package manager the
  boot catalogue's busy sentence, otherwise the generic reason).
- **The server's line.** A path after `:`, `,`, `;`, `>`, `|`, a backtick or `@` is
  treated as a path; a base64-like value split by `/` is hidden as one token, and a
  `/`-leading run is kept only when it is in the product's own directories
  (`/usr/libexec/celikpanel`, `/var/lib/celikpanel*`, `/etc/celikpanel*`,
  `/run/celikpanel*`, `/opt/celikpanel*` and the product's log, backup and binary
  locations); a file mode after `mode=` stays readable (`mode=0775`).
- **Turkish wording.** The `compatibility` reason now says "Sunucu yöneticisi
  aşağıdaki sunucu iletisine bakarak bunu denetlemeli"; packages that differ read
  "Paketlerinin sürümleri farklı:".

P0.1-P0.5 stay **partial**; this entry closes and advances nothing.

### Installed servers after the alpha.97 publication: Frankfurt's alpha.95 stop explained (2026-10-21)

v0.1.0-alpha.97 was published on 2026-10-21 (release at 20:24:20Z, then the
download portal at about 20:36Z). That day the owner sent a screenshot of
Settings that shows Boston on v0.1.0-alpha.96, and ran the two read-only
commands for Frankfurt's alpha.95 stop. The stored line (`!!
CELIKPANEL_UPDATE_FAILURE code=package_manager_busy state=unchanged reason=the
host package manager is active detail=`, 2026-10-17T12:25:23Z) shows that
Debian's automatic package updates were running and that nothing changed on the
server; alpha.97 makes the stop dialog and the update card say so (see the
entries above). **Who must act:** the owner, who decides when to start the
update again, from the panel's own update screen, once the package manager is
free; nothing else is needed from the server. Frankfurt's update after that was
not reported, and nothing is inferred. **Open:** the versions alpha.97 reads
have not yet been seen on an installed server; the critical boot path has 1.8
KiB of budget left; the public portal still links the old `celikbros/...` GitHub
addresses, which redirect (the account is now `alicelik77`); the Settings
menu-layout proposal awaits the owner's decision. No text or screen was changed
for this entry. P0.1-P0.5 stay **partial**; this entry closes and advances
nothing.

### Where things are now: the menu layout (D-037, 2026-10-22)

In source for the v0.1.0-alpha.98 candidate; nothing measured on an installed
server. Only the place of each screen moved: the reads, the changes, the roles and
the words of the moved screens are the ones they had. Read this entry before
pointing someone at "Settings" for anything in the table.

**Where each moved thing is.**

| Was | Is now | Address |
| --- | --- | --- |
| Settings → DNS infrastructure | Server → DNS and peer servers | `/dns-infrastructure` |
| Settings → Server security (the exposed-services audit) | Server → Security | `/security` |
| The firewall box, opened from Components' firewall line | Server → Security (the full box, with its settings); Components keeps its calm line and a link | `/security#firewall` |
| Settings → System databases | Server → Maintenance | `/maintenance` |
| Settings → Account security (two-factor authentication) | My account, the first item of the menu at the top right | `/account` |
| "Change password" in the menu | A Password card on My account (the same dialog) | `/account` |
| Settings → Panel HTTPS | Settings → Panel address and HTTPS | `/settings` |

Settings keeps four things: Panel address and HTTPS, License, CelikPanel updates
and Server setup. Import stays under Server, Store and VPN stay under Hosting.

**Who sees what.** An administrator sees Server, Security, Maintenance, DNS and peer
servers and Settings in the rail, and My account in the menu. A reseller and a
customer no longer see Settings (it would have held only their own account); they
have My account. An additional user (team member) has neither Settings nor My
account, as before, and keeps "Change password" in the menu. A role that could not
open a page before still cannot; the server refuses it as it did.

**Old links, bookmarks and texts.** Every old `/settings?section=` address
(`account`, `security`, `dns`, `system-databases`) is replaced by the new page, with
no extra history entry, so the Back button does not return to a redirect. `/settings`
for a reseller or a customer goes to My account. The Panel's own links, the start
guide, the setup's next step ("Open DNS and peer servers") and the server's guidance
action links (the DNS engine workflow, DNSSEC, DNS-only children, import, remote DNS
authority, DNS setup, and the panel certificate's missing contact e-mail) name the new
place directly. A guidance text that said "Settings > DNS infrastructure" or
"Settings > Server security" now says "Server → DNS and peer servers" or "Server →
Security". An older Panel's links still work, because the browser redirects them.
While setup is required, the four new addresses stay reachable as Settings was, and
the offline recovery shell knows them.

**The Security page (D-024).** It answers "is this server safe?" in this order: the
firewall (with its settings), Fail2ban, and the read-only exposed-services audit.
Fail2ban's state is read from the stored component record only; the page does not
probe the machine, and managing Fail2ban stays on its component page. The words:

- Reading: "Reading the component record…" Nobody needs to act.
- Could not be read: "Whether Fail2ban is installed could not be read." with
  Retry. The administrator presses Retry; nothing was changed.
- Running: "Running."
- Installed, running state not read yet: "Installed. Whether it is running has not
  been read yet; its component page reads it." The administrator opens "Manage Fail2ban".
- Installed but not running: "Installed but not running: repeated failed sign-ins
  are not blocked now. Start it on its component page." The administrator starts
  it there.
- Not installed: "Not installed: repeated failed sign-ins are not blocked. You can
  install it from Components." with "Open Components".
- Not checked yet: "Not checked yet on this server. The Components page runs the
  check." A record nobody has taken is never drawn as "not installed".

When the server is busy (another change, an update, a package operation), the page
shows the same pause as Components: "Server changes are temporarily unavailable.",
then the reason, then "This page checks again every few seconds and lifts this pause
by itself; you do not need to reload it." The page reads readiness every 5 seconds while
it is open, a read only, and a poll never starts a change. A firewall that is off,
unreadable, without an engine or needing attention still shows its box on
Components, because that is where the owner is when it matters.

**Where the texts are.** `nav.dnsPeers`, `nav.security`, `nav.maintenance` and
`nav.account` in `web/src/i18n/`; the page subtitles and Fail2ban words under
`securityPage.*`, `dnsPeers.*` and `account.*` in
`web/src/i18n/screens/security/`, `screens/settings/`. The password dialog's words
stay in the shell catalogue (`profile.*`). The coded refusals that only screens
show are in the screen part `web/src/i18n/screens/errors/` since the review round;
a refusal whose words have not arrived shows the server's sentence or the generic
error, never its key.

**Review round (2026-10-22).** The panel certificate's missing contact email: the
refusal now says "The administrator account has no valid email address, which the
certificate authority needs as a contact. There is no screen to change it yet: it
is the address given when the administrator was created on the server." It carries
no action, because no screen can change it. **Who must act:** the server owner;
there is no in-panel fix yet (open item in D-037). The Security page's Fail2ban
line follows one running rule shared with the Dashboard and Components ("active
(exited)" is not running), and a component list without a Fail2ban record says
"Not installed".

P0.1-P0.5 stay **partial**; this entry closes and advances nothing.

### Installed servers: Boston's alpha.97 versions seen (2026-10-22)

On 2026-10-22 the owner sent a screenshot of Boston's Components page on
v0.1.0-alpha.97. It shows real versions: PowerDNS 4.8.3, Nginx 1.24.0, PostgreSQL
16.15, certbot 2.9.0, Fail2ban 1.0.2, nftables 1.0.9, cron 3.0pl1 and Node.js
24.21.0. This is the first time the versions of D-036 were seen on an installed
server. **Who must act:** nobody for this; it is an observation. **Open:**
Frankfurt's alpha.97 state was not reported; one screenshot is not a check of a
kept reading or of a busy package manager on a real server. No text or screen was changed for this entry. P0.1-P0.5 stay **partial**;
this entry closes and advances nothing.

### Installed servers after the alpha.98 publication (2026-10-22)

v0.1.0-alpha.98 was published on 2026-10-22 (release at 01:01:25Z, then the
download portal at about 01:11Z). From this release on, the release commit, the
tag and the pushes are made under the owner's own GitHub identity (Mehmet Ömer
Efe Çelik); this changes who signs the publication steps, not what a server shows.
**Who must act:** the owner, who decides when to update each server, from the
panel's own update screen; nothing else is needed. Nothing from alpha.98 is on an
installed server yet, and Frankfurt's update after its alpha.95 stop was not
reported, so nothing is inferred. **Open:** the new layout is seen on no installed
server; no screen changes the administrator's own email, which the panel
certificate needs as its contact; open sessions are not built. No text or screen
was changed for this entry. P0.1-P0.5 stay **partial**; this entry closes and
advances nothing.

### Installed servers on alpha.98: both updated (2026-10-22)

On 2026-10-22 the owner reported that both installed servers are on
v0.1.0-alpha.98: the Dashboards of Boston and Frankfurt show the new menu.
Frankfurt's update from alpha.94 went through; its alpha.95 update had stopped in
the read-only check because the package manager was busy (Debian's automatic
package updates; recorded with alpha.97), and nothing had changed on the server
then. **Who must act:** nobody for this; it is an observation. It answers two
open items of the alpha.98 publication: the new layout is now seen on both
installed servers, and Frankfurt's update after its alpha.95 stop is reported.
**Open:** what was seen is the Dashboard's menu, not every moved page; Frankfurt's
package versions on Components were not reported, so the D-036 item stays open
for Frankfurt. The release preparer measured nothing on either server. No text or
screen was changed for this entry. P0.1-P0.5 stay **partial**; this entry closes
and advances nothing.

### Changing one's own email (D-037 amendment, 2026-10-22)

In source for the v0.1.0-alpha.99 candidate; nothing measured on an installed
server. Read this before telling someone how to change the address the panel
certificate uses as its contact.

**Where.** My account (personal menu, top right) → the card "My email"
(`/account#email`), between Password and Two-step sign-in. An additional user
(team member), who has no My account page, uses "Change email" in the personal
menu, beside "Change password". Every role with a session changes its own
address there; nobody changes another account's address here.

**The card.** It shows the current address read from the panel. While it reads,
it says so; if the read fails, it says the address could not be read and offers
Retry (a read only; nothing was changed). "Change email" opens a dialog: the new address
and the current password. Enter saves; Escape closes the dialog.

**While saving (D-033).** The button shows a spinner, the fields and buttons are
locked, and a line says the change is being saved and nothing else is needed.
**Who must act:** nobody; wait. The wait is bounded: after 20 seconds the dialog
says:

- "It is not known yet whether your new address was saved. This is not a failure.
  The address shown on this page was read again; if it is still the old one, try
  again." / "Yeni adresinizin kaydedilip kaydedilmediği henüz bilinmiyor. Bu bir
  hata değil. Bu sayfadaki adres yeniden okundu; hâlâ eskisiyse yeniden deneyin."

This is an unknown result, not a failure. **Next action:** look at the address on
the card; if it is the new one, nothing more is needed; if it is the old one, try
again (a new click is a new request). Each click carries one request identity
(D-029): a lost answer (the connection failed, or a gateway answered) is asked
again once with the same identity, and the Panel answers it from the first
arrival, so one click never changes the address twice. A refusal the Panel itself
sent is not a lost answer and is shown as it is.

**Refusals.** Every refusal changes nothing. The screen shows each in this order:
what happened, that nothing was changed, what to do.

| Code | What the screen says (English / Turkish) | Who acts and the next action | How it resumes |
| --- | --- | --- | --- |
| `account_email_invalid` (400) | "This is not an email address the panel can use, so nothing was changed. Enter one address such as name@example.com; a domain with letters outside English goes in its ASCII form (xn--…)." / "Bu, panelin kullanabileceği bir e-posta adresi değil; hiçbir şey değiştirilmedi. name@example.com gibi tek bir adres girin; İngilizce dışı harfler içeren bir alan adı ASCII biçimiyle (xn--…) yazılır." | The person: one plain address with a full domain name, no display name, printable ASCII only. | Correct it in the same dialog and save again. |
| `account_email_unchanged` (409) | "This is already your email address, so nothing was changed." / "Bu zaten e-posta adresiniz; hiçbir şey değiştirilmedi." | Nobody; the address is already right. | Close the dialog. |
| `account_email_taken` (409) | "Another account already uses this email address, so nothing was changed. Enter a different address." / "Bu e-posta adresini başka bir hesap kullanıyor; hiçbir şey değiştirilmedi. Başka bir adres girin." | The person: another address (a different letter case is the same address). | Enter another address and save again. |
| `account_email_wrong_password` (403) | "Your current password is not correct, so nothing was changed. Enter the password you sign in with." / "Mevcut parolanız doğru değil; hiçbir şey değiştirilmedi. Giriş yaptığınız parolayı girin." | The person: the password they sign in with. Wrong attempts are counted. | Enter it and save again. |
| `account_email_too_many_attempts` (429) | "Too many attempts, so nothing was changed. Wait a few minutes, then try again." / "Çok fazla deneme yapıldı; hiçbir şey değiştirilmedi. Birkaç dakika bekleyip yeniden deneyin." | The person: wait. The limit is the password change's limiter. | Try again after a few minutes. |
| `account_email_changed_elsewhere` (409) | "Your account was changed somewhere else while this was being saved, so nothing was changed. Reload the page and try again." / "Bu kaydedilirken hesabınız başka bir yerde değiştirildi; hiçbir şey değiştirilmedi. Sayfayı yenileyip yeniden deneyin." | The person: reload, to see the account as it is now (its address or password changed in between). | Try again after the reload. |
| `account_email_request_invalid` (400) | "The request could not be read, so nothing was changed. Reload the page and try again." / "İstek okunamadı; hiçbir şey değiştirilmedi. Sayfayı yenileyip yeniden deneyin." | The person: reload (an old page or another client sent something the Panel cannot read). | Try again after the reload. |

The request-identity refusals of D-029 keep their own words: a request without an
identity (`REQUEST_ID_REQUIRED`, for example from a page opened before the
update) asks for a reload; `REQUEST_OUTCOME_UNKNOWN` says the result of that
identity is not known, and the card's address, read again after a reload, answers
it. While the panel is licence-locked, the change is refused with the licence's
own guidance, like the other routes; the password change stays reachable.

**Success.** "Your email address was changed." / "E-posta adresiniz değiştirildi."
The card shows the new address. Open sessions stay signed in (sign-in uses the user
name). The audit log records that the account changed its own address, without
the address.

**The panel certificate and server setup.** When the administrator has no usable
address, the panel certificate request and the setup plan's contact requirement
say:

- "The administrator account has no valid email address, which the certificate
  authority needs as a contact. Nothing was requested. Set your email on My account
  (top-right menu), then try again." / "Yönetici hesabının geçerli bir e-posta
  adresi yok; sertifika yetkilisi bunu iletişim adresi olarak ister. Hiçbir şey
  istenmedi. E-posta adresinizi Hesabım'da (sağ üst menü) ayarlayın, sonra yeniden
  deneyin."

with an "Open My account" button to `/account#email`. **Who must act:** the
administrator. **Next action:** set the address on My account. **How it resumes:**
request the certificate again; nothing is retried by itself, and an email change
requests or renews no certificate. The certificate request reads the address when
it is made. A server setup plan that was reviewed before the change is refused when
started ("requirements changed, review the current plan"); review it again and the
new address is in it. A setup that is already running keeps the address of the plan
it started with.

**The certificate authority judges the domain.** The panel checks the form of the
address (and refuses `admin@localhost`, a host name without a domain and non-ASCII
addresses with the coded refusal above, at both the certificate request and the
setup plan). The certificate authority may still refuse an address at a domain
that is not public, such as `.test`, `.local`, `.internal` or `example.com`.
**Who must act:** the administrator. **Next action:** set an address at a domain
that receives mail on the public internet, then request the certificate again. A
domain with letters outside English is written in its ASCII form (`xn--…`).

**Limits of this release.** Wrong passwords on the email change and the password
change share one limit (10 per 5 minutes per account and client address); after it,
both say to wait. Two simultaneous changes to addresses that differ only in letter
case can both pass, because the schema compares addresses exactly; no
case-insensitive index is added in this release. After an unknown result the
dialog's next Save of the same address carries the same request identity, so a
change the first send did make is answered, not made again. The Panel's
`REQUEST_OUTCOME_UNKNOWN` is final for that identity (it restarted while the change
ran; the identity is never run again): the dialog says the result is not known,
the card reads the address again, and the next Save is a new action with a new
identity.

P0.1-P0.5 stay **partial**; this entry closes and advances nothing.

### Installed servers after the alpha.99 publication (2026-10-22)

v0.1.0-alpha.99 was published on 2026-10-22 (release at 13:07:25Z, then the
download portal at about 13:16Z). **Who must act:** the owner, who decides when to
update each server, from the panel's own update screen; nothing else is needed.
Nothing from alpha.99 is on an installed server yet, so nothing is inferred.
**Open:** the email change is seen on no installed server. The same day the owner
looked at a proposed redesign of the Components page and asked why it would be
better. The review found that the current page already remembers the installed
view and folds the catalogue, so the broad redesign was withdrawn; the owner found
the proposed removal dialog, which names what is affected, better, and that is a
candidate for the next release, not part of alpha.99. No text or screen was
changed for this entry. P0.1-P0.5 stay **partial**; this entry closes and advances
nothing.

### Removing a component, the first Components visit and Server setup's new place (D-037 amendment, 2026-10-22)

In source for the v0.1.0-alpha.100 candidate; nothing measured on an installed
server. Read this before telling someone what removing a component does.

**The removal dialog.** Components → the remove (bin) button on a row opens "Uninstall
X?". The dialog reads, once, what the removal affects on this server.

- *While it reads:* "Reading what removing X affects on this server…" with a
  spinner. **Who must act:** nobody. Remove stays available; the read changes
  nothing.
- *What it shows:* "Affected on this server" first (what the Panel hosts on it by
  name, up to five and then "+N more"; for certbot the certificates it renews —
  the panel's unless the owner serves their own, the mail host certificates
  server setup recorded as issued, the sites' with automatic renewal — whose
  renewal stops; for the firewall engine the panel firewall's state (on with N
  open ports, off, or not known) and that CelikPanel can no longer apply, change or restore the panel firewall; rules already loaded may stay until the server restarts; for WireGuard the VPN
  peers that can no longer connect; for vsftpd the FTP accounts the Panel
  records; for Redis, Valkey and Memcached that CelikPanel
  does not record which sites use them; that server setup requires certbot and
  the firewall engine; the installed components that need it; the ready bundles
  it leaves incomplete; the ports it asked the firewall for; only with none of
  these, "CelikPanel records nothing else on this server that depends on X"), then "What is removed"
  (what the uninstall path does for this component, the packages and, on apt and
  pacman, the package manager command; for a database engine a warning line that
  the database files may be deleted by the package's removal script, so back them
  up first) and "What stays".
- *When hosted things block the removal:* "CelikPanel does not remove X while
  these exist: move or delete them first." **Who must act:** the administrator.
  **Next action:** move or delete the named sites, databases or mail addresses
  (Domains, Databases, a domain's Email tab). **How it resumes:** open the dialog
  again; the Panel's refusal (`SERVICE_HAS_DEPENDENTS`) still names them if Remove
  is pressed earlier, and nothing is changed by it.
- *When the read fails or takes more than 10 seconds:* "What removing X affects on
  this server could not be read. Nothing was changed. You can still remove it, but
  check first: Domains and Databases show what runs on this server." with Retry.
  This is an unknown result, not a failure and not a refusal. **Who must act:** the
  administrator, if they want the list: Retry (a read only). The old general
  warning is shown under it. The Panel's own refusals still answer Remove.
- *What it says is removed and kept (from the code):* a package component's units,
  when it has any, are stopped and disabled (a tool without units — certbot, the
  firewall engine, phpMyAdmin, phpPgAdmin — has nothing to stop); then apt
  (`apt-get purge -y --auto-remove`) removes its packages with their configuration
  files and any automatically installed package that nothing needs any more,
  system-wide and not only those installed for it, while pacman (`pacman -Rns
  --noconfirm`) removes them with their configuration files and the dependencies
  nothing else needs; on apt PHP-FPM and PostgreSQL take every installed version
  with them; a spam filter is taken out of Postfix's filter chain; phpMyAdmin and
  phpPgAdmin are taken out of the database tools' server; Roundcube's removal
  deletes its application tree (with its settings and address-book database) and
  the `/webmail/` entry, and the Nginx and PHP-FPM packages stay. Where this
  package manager has no catalogue packages for the component (Redis,
  SpamAssassin, phpPgAdmin on pacman) the dialog says Remove is refused ("cannot
  be removed automatically on this system yet") and nothing is changed; **who
  acts:** the server owner, with the operating system's package manager, if the
  component must go. CelikPanel deletes nothing else itself; a package's own
  removal script may delete data the package created. The full table is in the
  D-037 amendment.
- The DNS engines keep their own workflow (Server → DNS and peer servers); native
  cron is never removed; the leftovers cleanup of Roundcube keeps its own list.

**The first visit.** Components opens the installed view the first time, and
whenever the remembered choice is missing or unreadable. A remembered "Catalog"
still opens the catalogue. A not-installed Roundcube row stays in the installed
view while the Panel offers its leftovers cleanup.

**Server setup's new place.** Server → Server setup (`/server-setup`), directly
under Components: the setup's state, the server's purpose, "Extend this server's
setup" and the link to the setup wizard. The Dashboard's "Server purpose" card
links there. An old link or bookmark to Settings → Server setup
(`/settings?section=setup`) arrives at the new page; the Panel's guidance for a
DNS record managed by server setup points there too. Settings keeps Panel address
and HTTPS, License and CelikPanel updates. Administrators only, as before.

P0.1-P0.5 stay **partial**; this entry closes and advances nothing.

### Installed servers after the alpha.100 publication (2026-10-22)

v0.1.0-alpha.100 was published on 2026-10-22 (release at 19:03:06Z, then the
download portal at about 19:16Z). **Who must act:** the owner, who decides when to
update each server, from the panel's own update screen; nothing else is needed.
Nothing from alpha.99 or alpha.100 is on an installed server yet, so nothing is
inferred. **Open:** the new removal dialog, the installed view first and Server
setup's new place are seen on no installed server. The same day the owner approved
closing the September pull requests: all 53 (#151 to #203) were already on `main`
through pull request #204 (alpha.81) and were closed with that evidence; no open
pull requests remain. No text or screen was changed for this entry. P0.1-P0.5
stay **partial**; this entry closes and advances nothing.

### Installed servers on alpha.100: what the owner looked at, and ready bundles as services with their tools (D-034 amendment, 2026-10-22)

On 2026-10-22 the owner looked at both installed servers on v0.1.0-alpha.100.
The release preparer measured nothing on either server.

- **Boston.** Server setup in the sidebar under Server, the Dashboard's server
  purpose button that opens it, the removal dialog for PostgreSQL and the My email
  card on My account were looked at. **Who must act:** nobody; these are
  observations, and the v0.1.0-alpha.101 candidate does not change them.
- **Frankfurt: the installed bundles' dialogues and the one-component bundles.**
  Pressing an installed bundle opened a dialogue that said "Already installed"
  beside every part and offered Verify. The database category held "PostgreSQL"
  and "MariaDB" bundles of one component each, beside their own rows, with
  phpPgAdmin and phpMyAdmin as separate add-ons; the owner found those bundles
  redundant and decided that a bundle is a service with its companion tools
  (D-034 amendment). **In source for the v0.1.0-alpha.101 candidate:** the
  database bundles are "PostgreSQL + phpPgAdmin" and "MariaDB + phpMyAdmin" (each
  with the Nginx and PHP-FPM its tool runs on), the add-ons are gone, and the
  dialogue says each part's own state and version.
- **Frankfurt: phpMyAdmin's version.** The row read "5.2.2-really…", clipped by
  the narrow column. A Debian "really" version names the version actually shipped
  after "really"; the short form now shows it (5.2.1 for
  `5.2.2-really5.2.1-1`), and the full version stays in the tooltip and on the
  component page (D-036 note). Nothing on the server was wrong; only the short
  form was.

**What an installed bundle's dialogue says (alpha.101 candidate).** Components →
an installed ready bundle chip:

- *Installed and verified:* each part with its row's state and version
  ("Running · 1.26.3", "Installed · 5.2.1"), the full version in the tooltip, and
  Close. **Who must act:** nobody. A mail bundle also offers Repair, which runs the
  mail profile install again; it completes what is missing and removes nothing.
- *Installed, not verified (a part is not running):* the part that is not running
  says so in its row's red ("Stopped"), and the dialogue says: "A part above is
  not running. Start it from its row below; Rescan at the top of the page reads
  the components again. This window changes nothing on the server." **Who must
  act:** the administrator. **Next action:** start that component from its row
  (or find why it stopped on its own page). **How it resumes:** the panel reads
  the components after the start, or at once with Rescan; the bundle is then
  installed and verified. There is no Verify button any more.
- *Blocked because this system does not offer a part:* the chip says which part
  ("phpPgAdmin is not available on this system" on Arch). **Who must act:**
  nobody can install this bundle on this system; the components that are offered
  can still be installed from their own rows. Nothing is installed in part.
- *Install of a bundle:* unchanged — the dialogue lists what is kept, what is not
  needed (Nginx where Apache serves the web) and what is installed, then installs
  one component at a time and stops at the first failure with its reason and
  Continue.

Installed panels are updated only by their owner, from the panel's own update
screen. P0.1-P0.5 stay **partial**; this entry closes and advances nothing.

### Installed servers after the alpha.101 publication (2026-10-22)

v0.1.0-alpha.101 was published on 2026-10-22 (release at 23:13:34Z, then the
download portal at about 23:22Z). **Who must act:** the owner, who decides when to
update each server, from the panel's own update screen; nothing else is needed.
The owner had looked at both Boston and Frankfurt on alpha.100; alpha.101 is on no
installed server yet, so nothing is inferred. **Open:** the renamed database
bundles, the installed bundle's window and the corrected version on Frankfurt's
phpMyAdmin row are seen on no installed server; the owner's observation of
alpha.101 comes after he updates. The setup plan's contact-email requirement
applies to every server plan; that is left for a decision. No text or screen was
changed for this entry. P0.1-P0.5 stay **partial**; this entry closes and advances
nothing.

### The administrator's email at install time (D-021 amendment, 2026-10-23)

In source for the v0.1.0-alpha.102 candidate (not published). The owner decided
that the contact email stays mandatory for every server plan: the first setup
always requests the panel's HTTPS certificate, and the certificate authority
needs the administrator's address as its contact. The installer now checks that
address with the same rule as the setup plan and the certificate request, so a
typo is caught when the administrator is created.

- **Typing at the installer's prompt.** **What happened:** the address is not one
  the certificate authority would accept (for example `ali`, `ali@`,
  `ali@localhost`). **Who acts:** the person installing. **Next action:** type a
  real address such as you@example.com at the same prompt. **How work resumes:**
  the installer asks again and continues; nothing is undone and the value typed is
  not printed.
- **A credentials file (`CELIKPANEL_ADMIN_CREDENTIALS_FILE`).** **What happened:**
  the installer stops before anything is installed and says the file was left
  untouched. **Who acts:** the person installing. **Next action:** correct the
  file (a username the panel accepts, a real email address such as
  you@example.com, a password of at least 8 characters with an uppercase letter,
  a lowercase letter and a special character such as - _ . !). **How work
  resumes:** run
  the same installation command again.
- **An existing installation with an older invalid address.** Nothing changes on
  update; the Server setup screen's contact blocker and its "Open My account"
  button remain the way to correct it.

Upcoming acceptance, not a shipped claim: at Beta 1 the owner will wipe and
reinstall both servers for a clean first-install test, where this check will be
seen on a real installation for the first time. Installed panels are updated only
by their owners from the panel's own update screen. P0.1-P0.5 stay **partial**;
this entry closes and advances nothing.

### Installed servers after the alpha.102 publication (2026-10-23)

v0.1.0-alpha.102 was published on 2026-10-23 (release at 09:50:14Z, then the
download portal at about 10:02Z). **Who must act:** the owner, who decides when to
update each server, from the panel's own update screen; nothing else is needed.
The owner last observed Boston and Frankfurt on alpha.100; alpha.101 and alpha.102
are on the portal, and no installed server is known to run either yet, so nothing
is inferred. **Open:** the installer's email check is seen on no installed server
and on no real first installation; the owner's observation of alpha.102 comes
after he updates, and the clean reinstall of both servers at Beta 1 is the
upcoming acceptance step, not a shipped claim. The setup plan's contact-email
requirement is decided (it stays mandatory and is checked at install). No text or
screen was changed for this entry. P0.1-P0.5 stay **partial**; this entry closes
and advances nothing.

### Installed servers on alpha.100: an old offer on Frankfurt, an empty card on Boston (D-035 amendment, 2026-10-23)

What the owner saw on 2026-10-23, both servers on alpha.100, and what changes in
source for the v0.1.0-alpha.103 candidate (not published; nothing measured on an
installed server).

- **Frankfurt: the update screen offered alpha.101 while alpha.102 was out.** The
  sidebar said "Update available · v0.1.0-alpha.101"; the screen it opened offered
  alpha.101, the result of the 12-hour schedule, until "Check for updates" was
  pressed. The owner then updated Frankfurt to alpha.102 himself; the update
  succeeded. **Now:** opening Settings → CelikPanel updates checks again when the
  known result is older than ten minutes and automatic checks are on. **Who
  acts:** nobody. **What is shown:** "Checking celikpanel.net for the newest
  release…", "Known before this check: v0.1.0-alpha.101 is available (found 13
  hours ago).", "The update button waits for this answer, at most about a minute.
  Nothing starts by itself."; then the newest release, with the sidebar and the
  Settings item following it. **If it cannot check:** the offer stays with its
  age; a failed check keeps its existing line ("Last automatic check: just now —
  could not get a verified answer from the release server (celikpanel.net)."); a
  condition that was not met says so ("Not checked again on opening, because an
  update was started on this server less than an hour ago." or "Not checked again
  on opening: another change was in progress on the server."), an unanswered
  check says "The check made on opening did not answer in time, so its result is
  not known.", and an answer that could not be read (the panel answered with an error or an unreadable reply) says "The check made on opening could not be read: the panel answered with an error or an unreadable reply.", each followed by "What is shown is from the last check, 13 hours
  ago; you can check now." **Automatic checks off:** nothing is asked; the offer
  says "Last checked 13 hours ago." and the next line points to "Check for
  updates". Start still re-checks the exact target before anything is installed.
- **Boston: the update to alpha.102 stopped unchanged, and the card was empty.**
  The notice said the update stopped before changing the installed version
  because the server's package manager was busy, and that the Settings card would
  say when the package manager was free (T+01:58). While it was open, the card
  showed only "Kurulu: v0.1.0-alpha.100 · build 3eeff2456179", "Teknik
  ayrıntılar" and the switch; the sidebar and the Settings item said "Güncelleme
  var · v0.1.0-alpha.102". This was the second package-manager stop seen live
  (Frankfurt on alpha.95 was the first; Ubuntu and Debian unattended upgrades).
  **Why:** the card hid its status line, the offer, the earlier attempt and its
  readiness read while the update lock was held, and the notice of a failed
  outcome holds that lock until it is closed. **Now, while that notice is open:**
  the card shows the offer, "An earlier update to this version stopped before
  changing the installed version" with "The server's package manager was busy …",
  the package manager's state from its own read ("The package manager is still
  busy. This card checks again by itself …", then "The package manager has
  finished. The update can be started again."), and at the top: "Close the notice
  about the stopped update first ("Close notification"); this button then starts
  the update to v0.1.0-alpha.102. Nothing starts by itself." **Who acts:** the
  owner, by closing the notice and pressing the update button when the package
  manager has finished. **How work resumes:** nothing starts by itself; the card's
  quiet re-read only reads. Once the notice is closed, the card checks for the
  newest release if the known result is older than ten minutes (within an hour of
  the start the Panel answers it as skipped, and "Check for updates" reads at
  once).

Unchanged: nothing installs by itself; the Agent, the updater and the schema
(44). P0.1-P0.5 stay **partial**; this entry closes and advances nothing.

### Installed servers after the alpha.103 publication (2026-10-23)

v0.1.0-alpha.103 was published on 2026-10-23 (release at 14:08:46Z, then the
download portal at about 14:17Z). **Who must act:** the owner, who decides when to
update each server, from the panel's own update screen; nothing else is needed.
From the owner's screenshots: Frankfurt was updated by the owner from alpha.100 to
alpha.102 successfully; Boston's update to alpha.102 stopped unchanged because the
package manager was busy, and Boston still runs alpha.100 as far as is known. No
installed server is known to run alpha.103, so nothing is inferred. **Open:** the
opening check and the full card for a stopped update are seen on no installed
server and against no real release server; the owner's observation of alpha.103
comes after he updates (including Boston's retry once the package manager is
free), and the clean reinstall of both servers at Beta 1 is the upcoming
acceptance step, not a shipped claim. The known gaps of the alpha.103
release notes stay open. No text or screen was changed for this entry. P0.1-P0.5
stay **partial**; this entry closes and advances nothing.

### Frankfurt on alpha.103: removing PHP-FPM 8.4 took phpMyAdmin and stopped webmail; removals and PHP tools in alpha.104 (D-037 amendment, 2026-10-23)

What happened on 2026-10-23 (Frankfurt, Debian 13, alpha.103), what the owner did,
and what changes in source for the v0.1.0-alpha.104 candidate (not published;
nothing measured on an installed server).

**What happened.** PHP-FPM 8.6, 8.5 and 8.4 were installed (8.4 is Debian 13's own
PHP); phpMyAdmin, phpPgAdmin and Roundcube were installed and the Webmail bundle was
complete. The owner removed PHP-FPM 8.4 from the versions list. The dialog promised
only that sites would be checked. Two minutes later phpMyAdmin was "Not installed"
and webmail said "not verified — Roundcube is installed, but its Unix-socket runtime
is not ready" with "Repair webmail". Nothing else had been done. The server's apt
history (read by the owner with read-only commands) shows the cause: the Agent ran
`apt-get purge -y --auto-remove` on PHP 8.4's packages, and apt also purged
phpmyadmin (4:5.2.2-really+dfsg-1+deb13u1), the distribution's php-fpm, php-mysql,
php-mbstring, php-pgsql and php-xml packages, php8.4-readline, dbconfig-common,
dbconfig-mysql and about 35 libraries. phpPgAdmin stayed installed. All three tools
were served from `php8.4-fpm.sock` (the nginx configurations had not been rewritten
when 8.5 and 8.6 were installed), so webmail and phpPgAdmin stopped answering,
while phpPgAdmin still read "Installed".

**On alpha.103 (what the owner did; owner-operated, from the panel).** **Who
acts:** the owner. 1. In Components → PHP-FPM → versions, install PHP-FPM 8.4
again. That brings the 8.4 socket back; installing a PHP version does not rewrite
the tools' configuration, so webmail and phpPgAdmin answer again unchanged.
**Confirmed:** after it, the Components screen showed Webmail ✓ and Roundcube
without "not verified" (the owner's screenshot of 2026-10-23, Rescan at 7:56 PM).
phpPgAdmin's own health was not separately confirmed then. 2. **Do not press
"Repair webmail"** on alpha.103: it would move Roundcube to the newest PHP socket
(8.6). 3. **Do not install phpMyAdmin again on alpha.103**: its installation
rewrites the database tools' configuration and would move phpMyAdmin and
phpPgAdmin to the newest PHP socket (8.6). Wait for alpha.104.

**After alpha.104 (owner-operated).** **Who acts:** the owner.
1. Update the panel to alpha.104 yourself, from the panel's own update screen.
   **What you should see:** nothing moves when the panel updates; each tool stays
   on the PHP version its configuration names (8.4 on Frankfurt).
2. Open Components and press **Rescan** first. **What you should see:** Roundcube
   and phpPgAdmin "Installed"; in PHP-FPM → versions, beside 8.4, "Used by
   phpPgAdmin, Roundcube" (and any sites). **If a tool says "Not ready"** (its PHP
   version is not running or no longer installed), open that tool's **Manage → PHP
   version**, choose an installed version and press "Use PHP x.y"; wait for "now
   runs on PHP x.y and answered there". Do this before step 3.
3. Install phpMyAdmin again (its row, or the "MariaDB + phpMyAdmin" bundle).
   **What you should see:** phpMyAdmin "Installed" and working. It goes back to PHP
   8.4, because its old line in the tools' configuration still names 8.4, and the
   panel makes sure its PHP 8.4 extensions are installed. **Note:** apt may take
   newer php-* meta packages from the vendor repository with phpMyAdmin's
   dependencies; their default PHP can be another version. phpMyAdmin still runs
   on 8.4 until you choose otherwise in its Manage window. **If it does not
   answer:** open phpMyAdmin's Manage → PHP version; the card says which version it
   runs on and whether that PHP is running; choose a running version. **If another
   tool's PHP needs attention** (for example phpPgAdmin's version is gone),
   phpMyAdmin is still installed and a warning names that tool and the fix (choose
   an installed PHP version in its Manage window).
4. Optional: move the tools to another version in each tool's Manage → PHP version.
   Removing PHP-FPM 8.4 later is refused, before anything changes, for whatever the
   check finds on the server at that time — the sites and tools still on 8.4 and any
   packages the package manager would also remove — and the dialog names them and
   what to do first.

**What changes in alpha.104.** Every removal first asks the package manager what it
would remove, without changing anything; anything it would remove that the removal
does not name (another component, the distribution's own package of this version,
packages that depend on it) refuses the removal, by name, and nothing is stopped or
removed. The removal dialogs show this before the button:

- **What it removes:** "The package manager checked this removal: it takes exactly
  these N packages." and the list.
- **What refuses it:** "The package manager would also remove packages this removal
  does not name, so CelikPanel refuses it and nothing changes:", then, for example,
  "phpmyadmin belongs to phpMyAdmin: remove phpMyAdmin first, or keep PHP-FPM 8.4.",
  "php-fpm — the distribution's own package — depends on it: PHP-FPM 8.4 is this
  system's default. Keep it, or remove the whole component instead.", "php-mysql
  depend on PHP-FPM 8.4. If they are not needed, the server administrator removes
  them with the package manager first; otherwise keep PHP-FPM 8.4." Remove is not
  offered then.
- **Tools on a PHP version:** "phpPgAdmin, Roundcube run on PHP 8.4 and would stop
  working. Move them to another PHP version first, or keep this version." When only
  tools block, the dialog offers "Move them to [PHP 8.6], then remove": each tool is
  moved and tested, then the version is removed; while it runs: "Moving the tools to
  PHP 8.6 one by one: … This can take a few minutes; nothing needs to be done
  meanwhile." If a move fails, nothing is removed and the dialog says, for example,
  "phpPgAdmin now runs on PHP 8.6 and answered there. Roundcube did not work on PHP
  8.6 and runs on PHP 8.4 again. Reason: … PHP 8.4 was not removed."
- **Sites on a PHP version:** "Sites that run on PHP 8.4 (2): a.example, b.example.
  Move them to another version in each site's settings first." with "Open Domains".
- **When the check could not run:** "Another package operation is running, so the
  package manager could not be asked now. You can still press Remove: it is checked
  again then and refused if it would remove anything it does not name." (or "The
  package manager's answer could not be read. …"). A failed read never holds the
  removal.
- **The PHP-FPM versions list** says who uses each version ("Used by 3 sites,
  Roundcube" / "No site or tool uses it").
- **A PHP tool whose PHP is missing** reads "Not ready" with "PHP 8.4 is not
  running, so it cannot answer. Start PHP-FPM 8.4, or choose another PHP version in
  Manage." or "It runs on PHP 8.4, which is no longer installed, so it cannot
  answer. Choose an installed PHP version in Manage."
- **A tool's Manage → PHP version** says "phpPgAdmin runs on PHP 8.4.", offers only
  the other installed versions, and while moving: "Moving phpPgAdmin to PHP 8.6:
  installing the PHP extensions it needs if they are missing, checking and
  reloading the web server, then testing that phpPgAdmin answers. This can take a
  few minutes; nothing needs to be done meanwhile."; then "phpPgAdmin now runs on
  PHP 8.6 and answered there." or "phpPgAdmin did not work on PHP 8.6, so it was put
  back on PHP 8.4. Reason: …". A lost answer says that whether it moved is not known
  and the card reads the current version again.
- **Refusal codes:** REMOVAL_WOULD_REMOVE_OTHERS, REMOVAL_TOOLS_BOUND,
  REMOVAL_SIMULATION_FAILED ("the server administrator runs the package manager's
  own consistency check on the server"), REMOVAL_PLAN_CHANGED (another package
  operation ran between the check and the removal; nothing was removed and each
  stopped service was put back as it was; open the dialog again),
  REMOVAL_CHECK_UNAVAILABLE, REMOVAL_UNKNOWN_AFTER_MOVES, PHP_TOOL_MOVE_FAILED,
  PHP_TOOL_PROBE_FAILED, PHP_TOOL_EXTENSIONS_FAILED, PHP_TOOL_CONFIG_REJECTED,
  PHP_TOOL_CONFIG_OWNER_EDITED, PHP_VERSION_NOT_RUNNING, PHP_TOOL_NOT_INSTALLED,
  PHP_TOOL_UNSUPPORTED.
- **Corrections after the independent review (same candidate).**
  - **No tool moves before the package manager accepted the removal.** "Move them
    to …, then remove" first asks the package manager, for the same version, what
    the removal takes; it moves nothing unless the answer came and takes nothing
    else. Otherwise: "No tool was moved and nothing was removed: the package
    manager could not be asked now what removing this version takes (another
    package operation may be running). Wait a moment, then try again."
    (REMOVAL_CHECK_UNAVAILABLE), or the packages it would also take
    (REMOVAL_WOULD_REMOVE_OTHERS). The dialog offers the move only when its own
    check answered.
  - **Tools moved, then the removal refused or lost.** The dialog says both: "…
    now run on PHP 8.6 and answered there.", the refusal, and "PHP 8.4 was not
    removed."; when the removal's answer was lost: "Whether PHP 8.4 was removed is
    not known: the answer did not arrive. The list reads the versions again; check
    it before trying again." (REMOVAL_UNKNOWN_AFTER_MOVES). The versions, the check
    and the components are read again. The removal request carries a request
    identity (D-029): a lost answer is asked for again once, never run twice.
  - **Installed versions not read.** "The installed PHP versions could not be read
    now, so where the tools could move is not known. Nothing was changed." with
    Retry; "No other PHP version is installed" is said only when they were read.
  - **A tool's PHP extension packages missing for its version.** The row reads "Not
    ready": "PHP 8.4 lacks PHP extension packages this tool needs, so it may not
    work. Open Manage and choose PHP 8.4 again: the move installs them and tests
    the tool."; the card offers the same version again. This reads installed
    packages, not whether PHP has loaded them; a move's proof checks the loaded
    extensions through the tool's own PHP-FPM.
  - **Why a move failed, in the reader's language.** For example "PHP 8.6 lacks
    the PHP extensions pgsql", "its page answered with HTTP status 502", "the web
    server (nginx) rejected the new configuration"; a reason the screen does not
    know is quoted: "the server said: …". When the previous configuration could not
    be fully put back the sentence says which step failed: "the previous
    configuration could not be put back (…)", "the previous configuration was put
    back, but nginx rejected it (…)" or "… but nginx did not reload (…)".
  - **Another tool's PHP problem is a warning.** Installing phpMyAdmin or
    phpPgAdmin while another tool's PHP needs attention installs it and shows a
    warning naming that tool and the fix.
  - **Owner edits are not overwritten (D-022).** A database tools or webmail
    configuration changed outside CelikPanel (beyond the form CelikPanel writes) is
    not regenerated: the answer names the file and says that the server
    administrator sets the PHP version in it, or removes it so CelikPanel writes
    its own (PHP_TOOL_CONFIG_OWNER_EDITED). The database tools configuration is
    written atomically and, when nginx refuses it, the previous one is put back
    with its mode and owner.
  - **What a removal or an install may take.** A component removal leaves alone
    PHP extension packages of other PHP versions (sites may use them) and packages
    that were already unused. An install (a component, a tool's PHP extensions) is
    simulated first and refused, naming them, if it would remove any package.

Unchanged: sites still choose their PHP version in their own settings; nothing
moves a tool by itself; the updater and the schema (44). Open: nothing is measured
on an installed server; phpPgAdmin's health on Frankfurt was not confirmed
separately; the vendor repository's newer php-* meta packages may change which PHP
the distribution's packages depend on. P0.1-P0.5 stay **partial**; this entry
closes and advances nothing.

### Choosing versions in a bundle; installs that bring more than you chose; a tool that is not ready after its install (D-034 amendment, 2026-10-24)

In source for the v0.1.0-alpha.105 candidate (not published; nothing measured on an
installed server). **Who acts in every case below:** the administrator, from
Components. Nothing needs to be done on the server.

- **The dialogue lists packages you did not choose.** "This also installs packages
  you did not choose:" names them with a reason, for example "PHP 8.4 (…): another
  PHP version the packages ask for. It is installed beside the PHP you chose and is
  updated with the system." or "Apache (…): another web server. CelikPanel serves
  through Nginx; Apache would be installed as well and may try to use port 80."
  Install waits. **Next action:** tick "I have read this; install these packages as
  well." and press Install, or press Change and choose the recommended version (or
  another one) so the list goes away. **How it resumes:** the install starts when
  you press Install; nothing has changed before that.
- **A chosen PHP version is refused.** For example "phpPgAdmin cannot run on PHP
  8.6 here: php8.6-pgsql is not available from this server’s repositories. Choose
  another PHP version for PHP-FPM." Nothing has changed. **Next action:** press
  Change and choose another version. A warning such as "… PHP 8.5 usually works,
  but the distribution does not test it. You may go ahead." does not stop you.
- **"Could not be checked".** The read failed or the package manager was busy.
  Install is not held: the server checks again right before it installs and
  refuses, with nothing installed, if a package you did not confirm would come.
  **Next action:** install, or wait a moment and open the dialogue again to see the
  list first.
- **The install was refused on the server.** The answer names the packages that
  were not confirmed; nothing was installed. **Next action:** open the dialogue
  again, read the list and confirm it, or choose another version.
- **A tool reads "Not ready" after its install.** phpMyAdmin, phpPgAdmin or
  Roundcube was installed but did not answer on any installed PHP version that has
  its extensions; the row says the cause (for example which extension PHP lacks).
  The tool stays installed. **Next action:** open the tool's Manage window and
  choose a PHP version. **How it resumes:** when that move's proof passes, "Not
  ready" goes away.

Unchanged: sites choose their PHP in their own settings; installed panels are
updated only by their owners from the panel's own update screen. Open: nothing
measured on an installed server. P0.1-P0.5 stay **partial**; this entry closes and
advances nothing.

### Removing a component or a version: which version, and why it cannot go now (D-037 amendment, 2026-10-24)

In source for the v0.1.0-alpha.106 candidate (not published; nothing measured on an
installed server). **Who acts:** the administrator, from Components. When a runtime
has several versions its remove button first asks which version, with who uses each,
and "All versions" set apart; nothing changes there. The removal dialog then says
first whether it can go now ("PHP-FPM can't be removed now"), each cause once, and
**What you can do**: remove the named component first (the link opens its removal),
move the sites to another PHP version in each site's settings (Domains), or keep it
by closing the window, which changes nothing. **How it resumes:** after the named
components or sites are gone, press the remove button again; the Panel reads again
and offers Remove. The package list and the package manager's explanation are under
Details.

### Versions, updates and restarts of every component (D-038, 2026-10-24)

In source for the v0.1.0-alpha.107 candidate (not published; nothing measured on an
installed server). **Who acts:** the administrator; nothing here starts by itself.

- **Security → Security updates.** Says whether the operating system's automatic
  updates are on, when they last ran and what waits. **Frankfurt today:** PHP from
  the Sury repository is not installed by the automatic updates until the
  administrator first confines Sury on the PHP-FPM page (**Confine…**, below; an
  unconfined repository is never added, because the automatic updates would then
  replace Debian's packages with its builds), then presses **Add to the automatic
  updates…** and confirms the one
  file shown (`/etc/apt/apt.conf.d/52celikpanel-vendor-origins`); nothing else
  changes and no service restarts. To undo it, delete that file. Off is a warning
  with the command the administrator runs; CelikPanel never switches it off.
- **The repository card** (PHP-FPM and PostgreSQL pages) says whether the vendor
  repository is confined to its component, who enabled it and when, its key's
  expiry and what apt reported. **Confining is the administrator's choice:**
  **Confine…** shows the exact rule file and its SHA-256, the packages that keep
  following the repository, and what `apt upgrade` would do differently; only
  that text is written after confirming. **Frankfurt:** the packages installed
  from Sury (PHP 8.5, 8.6, their `php-common`) keep getting Sury's updates; what
  changes is that a later `apt upgrade` no longer replaces Debian's own packages
  (for example Debian's PHP 8.4) with Sury's builds — the dialog lists exactly
  which. Delete the file to undo; the card then says "removed by the owner" and
  never writes it again by itself. An owner's own rule is kept and named. A
  moving default package installed earlier (`php-fpm`, `postgresql` from the
  vendor) is named with the owner's optional command; nothing is removed.
- **Removing PostgreSQL or MariaDB keeps the data.** Before this release a removal
  purged the engine's packages: **do not remove PostgreSQL or MariaDB on a server
  that has not been updated to this release.** From this release the removal says
  where the data stays, and a later install says it found the data and uses it.
- **Webmail updates** (Roundcube page): "Update to 1.6.x…" asks first, keeps the
  configuration, plugins and database, archives the current webmail and puts it
  back if webmail does not answer. No service restarts.
- **Node.js:** the drawer says the newer patch of each installed line; install it,
  then move each site with **Move to …**: the application restarts on the new
  version and must answer, otherwise it is put back.
- **Maintenance → Restarts and reboot:** which services still run replaced code
  and whether a reboot waits. Each restart says what it interrupts first.
- **Server setup → Operating system:** this release's place in the supported list.
  After the owner upgrades the operating system, the card says what changed and
  what to do for each, until **Mark as reviewed**. CelikPanel never starts an
  operating-system upgrade.
- **Unsupported versions** are marked where they appear; choosing one for a site
  asks for confirmation, recorded in the audit log with its details.

**How work resumes:** each card reads again with **Check again**; an answer that did
not arrive is said as unknown and nothing is sent twice. Installed panels are
updated only by their owners from the panel's own update screen. P0.1-P0.5 stay
**partial**; this entry closes and advances nothing.

### Two lanes, PostgreSQL side by side and the owner's findings (D-038, 2026-10-25)

In source for the v0.1.0-alpha.108 candidate (not published; nothing measured on an
installed server). **Who acts:** the administrator; nothing here starts by itself,
and nothing already on the server is switched off or rewritten after the update.

- **Default lane.** A component that comes from the operating system says so on its
  page. Versions only a vendor repository ships are listed as locked, with where
  they come from and who patches them. **Next action, only if a site needs one:**
  **Use Sury PHP…** (PHP-FPM page) or **Use PGDG…** (PostgreSQL page). The dialog
  shows the repository with its pinned key, the confinement rule and the origin in
  the automatic updates, each with its file and SHA-256; one confirmation writes all
  three. If the operating system's automatic updates are off, the dialog says the
  command (`sudo dpkg-reconfigure -plow unattended-upgrades`) and enables nothing
  until they are on.
- **Frankfurt (Sury enabled, PHP 8.4 to 8.6 from Sury).** Open PHP-FPM → the
  repository card. It names what is missing (the confinement and/or the origin in
  the automatic updates). Press **Complete…**, read the files shown and confirm.
  Nothing is installed, removed or restarted; Sury's packages keep getting Sury's
  updates, now also through the operating system's automatic updates. The same
  button is on Security → Security updates beside Sury.
- **Boston (Sury enabled and confined by the owner on 2026-10-25).** The card names
  only the origin in the automatic updates if it is missing; **Complete…** adds it.
  The key line reads the key's current expiry (early 2028), not 2021.
- **Boston, phpPgAdmin.** Open phpPgAdmin → Manage and press **Check again**. It
  repairs the permissions of CelikPanel's check file (the cause of "did not answer
  as itself") and proves the tool; nothing is moved. If it still fails, the card
  says the real cause and the next action.
- **Installing a PHP version from the versions list** (for example PHP-FPM 8.6) now
  shows what the install brings and asks to confirm Sury's shared `php-common`
  before anything changes. If the package manager's answer changes in between, the
  install is refused with nothing installed: press Install again.
- **PostgreSQL 16 → 17 (or 17 → 18) without converting data in place.** PostgreSQL
  → Clusters → **Install PostgreSQL NN…** (the port is shown first; PGDG may be
  needed for a major the operating system does not ship) → **Move a database…** →
  read the per-table row counts → **Switch to the copy…** (the panel's record and
  the site's stored host and port change; change your own application's port
  yourself) → when everything works, **Remove the source…** → remove the old major
  from Components (refused while it still holds a database; its data stays). Since alpha.158 **Move a database…** is no longer offered: see "The copy of a PostgreSQL database to another cluster is closed" below.
  **Change port…** shows who is connected and the interruption first, and puts the
  old port back if the new one does not answer.
- **Disabling a vendor repository** removes nothing; what came from it is marked
  "no longer updated" until it is removed or the repository is used again.
- **Offered to customers** (PHP-FPM and Node.js pages): hide a version line from
  customers' choices; sites already on it keep it.

**How work resumes:** every card reads again on its own action; an answer that did
not arrive is said as unknown and is read back, never sent twice. A recovery command
starts with `sudo`; if you are signed in as root, leave out `sudo`. Installed panels
are updated only by their owners from the panel's own update screen. P0.1–P0.5 stay
**partial**; this entry closes and advances nothing.

### Frankfurt's webmail update and install confirmations (2026-10-26)

In source for the v0.1.0-alpha.109 candidate (not published; nothing measured on an
installed server). **Who acts:** the administrator, after updating the panel from
its own update screen.

- **Frankfurt: the Roundcube update to 1.6.20 failed and was put back.** Webmail
  still runs 1.6.15 as before; nothing needs repairing. The cause was the webmail
  configuration an older release wrote, without the location of CelikPanel's PHP
  check (the proof read HTTP 404). **Next action:** after updating the panel, open
  Components → Roundcube and press **Update to 1.6.20…** again. The panel first adds
  the check location to that configuration (only when it is CelikPanel's own form),
  then updates and proves. You can leave the page; the row says the result when you
  come back.
- **If an update's result is "not known"** (the server agent's answer did not
  arrive): reload the page in a minute; the version shown is the installed one. If
  it is not the new release, press Update again. Nothing is retried by itself.
- **Webmail opens with plain inputs on the panel's address.** This is by design for
  now: the panel's security policy, which protects your administrator session, stays
  on `/webmail/` and keeps Roundcube's interface from starting there. Nothing needs
  to be done on the server. Webmail gets its own address in a coming release; until
  then **Open webmail** is not shown, and mailbox users use a mail app (IMAP/SMTP, the
  domain's mail screen shows the settings).
- **If the update stops because the configuration was changed outside CelikPanel:**
  keep a copy (`sudo cp /etc/nginx/conf.d/celikpanel-webmail.conf /root/`), remove it
  (`sudo rm /etc/nginx/conf.d/celikpanel-webmail.conf`) and press Update again;
  CelikPanel first writes its own file, checks it with nginx and reloads, then
  updates. Put your own lines in another file in `/etc/nginx/conf.d` afterwards.
- **Install confirmations.** The dialog lists the packages a vendor repository would
  replace and the additional packages, one per line, with the reason. Tick the box
  only if that is what you want; otherwise press Cancel and choose the
  distribution's own version.

**How work resumes:** the update runs on the server; the screen only reads it, and a
lost answer is looked up, never sent twice. Installed panels are updated only by
their owners from the panel's own update screen. P0.1–P0.5 stay **partial**; this
entry closes and advances nothing.

### Webmail on its own address (2026-10-26)

In source for the v0.1.0-alpha.110 candidate (not published; nothing measured on an
installed server). **Who acts:** the administrator, after updating the panel from
its own update screen. **Why:** webmail must not run on the panel's address, where
a flaw in Roundcube could act as the signed-in administrator; it now opens on its
own name, served by the server's own web server.

- **Frankfurt (example `mail.celikhost.com`).** 1. Make the name point to the
  server: add the DNS record `mail.celikhost.com. A 72.62.38.15` where
  `celikhost.com` is managed; if this panel hosts that zone, the card adds it for
  you after you confirm it. 2. Open Components → Webmail (Roundcube) → Manage → **Webmail
  address**, type `mail.celikhost.com` (it is suggested when it is the mail host
  name) and press **Check**. 3. When the check says the name points to this server,
  press **Set up webmail on mail.celikhost.com…** and confirm. You can leave the
  page; the card says the result when you come back. 4. Open
  `https://mail.celikhost.com/`; mailbox users sign in there with their email
  address and password.
- **"No address record yet."** Add the record the card shows, then press Check
  again; a new record can take a few minutes to be seen by public DNS. **"Points to
  another server."** Correct the record to this server's address, or choose another
  name; webmail answers on one server per name. **"Not known."** Public DNS could
  not be asked; press Check again in a minute; nothing was changed.
- **"Ports 80 and 443 are closed."** Allow them on Server → Security → Firewall
  (CelikPanel never opens ports by itself), then press Check again. Port 80 is
  needed for the certificate check and its renewals.
- **"Could not obtain a certificate."** The web server file was put back; nothing
  else changed. Check that the name points to this server and that port 80 is
  reachable from the internet, then press Set up again.
- **"Another web server configuration already answers this name."** The card names
  the file. Choose another name, or remove that server block yourself, then try
  again. A webmail address file you changed by hand is left as it is; to let
  CelikPanel manage it again: `sudo cp
  /etc/nginx/conf.d/celikpanel-webmail-origin-<name>.conf /root/`, `sudo rm` it,
  `sudo nginx -t`, `sudo systemctl reload nginx`, then Set up again.
- **Removing or changing the address.** Remove address (confirmed) stops webmail on
  that name and keeps its certificate unless you tick the box; mailboxes and
  messages are not touched. Changing the name sets up the new one first and removes
  the old one after the new one works.
- **Without the panel.** Webmail on its address keeps answering while the panel is
  stopped; certbot's timer renews the certificate (`systemctl status certbot.timer`).

**How work resumes:** the operation runs on the server; the screen only reads it,
and a lost answer is looked up, never sent twice. A panel restart during it is
reconciled read only from the server's state. Installed panels are updated only by
their owners from the panel's own update screen. P0.1–P0.5 stay **partial**; this
entry closes and advances nothing.

### Website certificates renewed by the operating system (D-040, 2026-10-30)

In source on branch `fix/site-cert-native-renewal` (not published; nothing measured
on an installed server). **Who acts:** usually nobody: certbot's own timer renews a
website certificate and reloads nginx, also while CelikPanel is stopped or removed.
The certificate card's **Renewal** line says who renews it; when something needs the
server administrator, the card says the reason first, then who acts, the concrete
next action and that CelikPanel reads certbot's state again when the page opens and
every 12 hours. The Dashboard lists the domain whatever the days.

- **certbot's last renewal failed** (with certbot's own reason): make every name of
  the certificate point to this server and port 80 reachable, then `sudo certbot
  renew --cert-name <lineage>` (it renews only a certificate that is due) or wait for
  the next scheduled run. Its log: `/var/log/letsencrypt/letsencrypt.log`.
- **Renewal is overdue** (due, not renewed, no failure recorded): `sudo systemctl
  status certbot.timer`, then `sudo certbot renew --cert-name <lineage>`.
- **Nothing on this server runs certbot's renewal:** `sudo systemctl enable --now
  certbot.timer` (on some systems `certbot-renew.timer`).
- **Renewed, but the web server still serves the previous certificate:** nginx's
  configuration test failed after the renewal; `sudo nginx -t` shows why, fix it,
  then `sudo systemctl reload nginx`.
- **Renewed, the website serves it, but mail does not:** the hook could not rebuild
  Postfix's SNI map or reload Postfix/Dovecot; `sudo postfix check`, `sudo doveconf
  -n`, then `sudo postmap -F hash:/etc/postfix/celikpanel_sni` (`lmdb:` where there
  is no hash) and `sudo systemctl reload postfix dovecot`.
- **The reload hook is missing or was changed:** Reissue puts CelikPanel's hook back
  when it is missing; a changed one is the owner's and is kept.
- **Automatic renewal is off in certbot:** switch "Enable automatic renewal" on; it
  writes certbot's own `autorenew` line.
- **Renewal settings changed outside CelikPanel:** kept as they are; renewal is
  judged from the certificate's dates.
- **certbot no longer has this certificate / expired:** Reissue it.
- **Renewal state not known:** nothing is concluded; the page reads it again.
- **A certificate of an earlier release:** renewed only while CelikPanel runs until
  it is moved: at its next renewal the Panel moves it to the operating system's
  renewal by itself (see "A certificate of an earlier release moves to the operating
  system's renewal" below); Reissue does it at once.

**How work resumes:** reading the state never changes anything and never starts a
renewal; certbot's next scheduled run is the retry. Installed panels are updated only
by their owners from the panel's own update screen. P0.1–P0.5 stay **partial**.

### A setup step refused because the server was busy waits by itself (2026-10-30)

In source on `release/alpha113` (not published; not yet measured on an installed
server). Seen in the Arch run ap-e (`deploy/e2e/dns-pair-acceptance/evidence/arch-parity-20261030/`):
while setup ran, the mail renewal worker found the host lock held for a moment, gave
up, and setup waited for the owner's **Retry reviewed handoff**. What held the lock
is not established by that evidence; the Components install preview takes only the
Agent's in-process package lock (`pacman -S --print` / `apt-get -s` lock nothing),
and the install after it was refused by the Panel (`server_setup_busy`) before it
reached the Agent.

- **Who acts:** nobody, while the busy state lasts at most 30 minutes. The run reads
  `setup.v5.wait.server_setup_host_busy` ("… Nobody needs to act: setup continues
  this step by itself once the other change has finished") and offers no button.
- **Mail renewal hand-off:** the Agent now checks, just before the hand-off, the two
  locks the worker takes and answers `handoff: "busy"` (reason `host_lock_busy`)
  without starting a worker; the worker itself waits up to 15 s for a lock held for
  a moment. On a busy answer the Panel hands the same request (same request, owner
  and kit identity, one audit row) off again on its next pass, every 20 s. The
  durable fence still precedes every call; a lost reply, an untyped error, a busy
  answer for another request or a terminal-uncertain result stays "unknown" and is
  never re-sent.
- **Past 30 minutes:** `server_setup_mail_enrollment_host_busy`, titled "Action
  needed before continuing": the server stayed busy (with the cause when known),
  nothing was changed; the owner finishes or stops the other change and chooses
  **Retry reviewed handoff**. A retry refused as busy says so
  (`setup.mailEnrollment.busy`).
- **Firewall and mail certificate steps:** a pure busy refusal of the step's own
  request with no job for it in the Agent's ledger waits the same way and the next
  pass sends the same request; past 30 minutes `server_setup_host_stayed_busy`.
- **Left as they were:** the DNS steps (their own reconciliation), the panel
  certificate (its saga), mail DNS signing (already waits), service children (already
  wait since 2026-10-29), a worker refused after an accepted hand-off (it records
  nothing the Panel can read: the existing `not_recorded` owner path).

**How work resumes:** by itself, under the same identity; polling never sends.
`busy_reason` is an additive field of the setup execution record. Installed panels
are updated only by their owners. P0 items stay **partial**.

#### Who held the lock, and read-only probes no longer take it (2026-10-30, follow-up)

The ap-e evidence cannot name the holder: the archive has no journal of the
`celikpanel-mail-enrollment-<request>.service` worker, the driver sent no request
between 01:13:17 and 01:16:44 UTC (the window of the hand-off), the install preview
ended at 01:13:17 while setup was still at its certbot step, and the Fail2ban
install and the MariaDB write were refused (`server_setup_busy`, `PANEL_STARTING`)
before reaching the Agent. Two things followed from the code instead:

- **A read made a real change look busy.** The advisory probe used by readiness
  reads, release tooling and the pre-hand-off check took the exclusive flock for an
  instant; a writer whose non-blocking acquisition fell inside that instant was
  refused. The probe now reads the kernel's lock table (`/proc/locks`, matched by
  the file's mount device and inode) and takes no lock; only when that table cannot
  be read does it fall back to the earlier momentary flock.
- **The refusal names the holder.** When a lock the worker takes is held, the
  Agent's busy answer carries `holder` (the lock, the process id, its short name and
  systemd unit; never arguments or environment), the Agent and Panel journals log
  it, the step keeps it as `busy_holder` and the wait text in Technical details ends
  "At the last try the release lock (…) was held by process N (name, unit)". The
  worker writes the same line to its own journal at its first busy try and when it
  stops waiting. The next real run therefore answers the question.

A structural candidate for the release lock remains: `celikpanel-release-recovery.timer`
runs every 30 s and holds the release transaction lock while it classifies an empty
transaction directory (sub-second); the worker's 15 s wait outlasts it. It is not
changed here. P0 items stay **partial**.

### SSL at site creation (2026-10-30)

In source on `release/alpha113` (not published; not measured on an installed server).
"Enable SSL (Let's Encrypt)" on **Add domain** (not offered for DNS-only domains)
no longer records a site as having SSL while nothing was requested.

- **What happens:** the site is created first (`POST /api/v1/domains`) with
  `ssl_enabled` off; creating a site never issues a certificate. When that answer
  names the new domain, the same dialog sends **one** request to the route the
  SSL/TLS page's **Request certificate** uses: `POST /api/v1/domains/<id>/ssl/letsencrypt`
  with `auto_renew: true`, `include_mail: false`, `provider: "letsencrypt"`,
  `reissue: false` and **no contact address** (`web/src/lib/siteCertificateRequest.ts`).
  The same server code answers (`handleIssueLetsEncrypt`): the certificate covers the
  site's own names (the domain, `www.` for a registered domain, its aliases); it is a
  certificate the operating system's certbot renews (D-040); only an **active**
  certificate turns `ssl_enabled` on. The domain list reports SSL only while a
  certificate is active, so an older row that says SSL without one is shown as off.
- **Contact address:** the request names none, so the server uses the signed-in
  account's own address. When the account has no valid one nothing is requested:
  `409 ssl_contact_email_required`, "set your email on My account (top-right menu),
  then request the certificate again", with the action `/account#email`. **Who
  acts:** the person who added the site; the site stays created.
- **While it runs:** "Asking Let's Encrypt for the certificate of <name>…", up to about
  a minute; "You do not need to do anything … The certificate is requested only once;
  nothing is sent again if you wait." The request carries a request identity (D-029):
  a lost answer is asked for once more under the same identity and never run twice.
  Nothing polls or retries.
- **Issued and active:** the dialog closes with "The certificate for <name> was issued
  and is active. It renews automatically."
- **Failed** (`502 CERTIFICATE_ISSUE_FAILED`, reason `validation`,
  `authority_unreachable`, `rate_limited`, `timeout` or `tool`): the sentence of that
  kind, certbot's own line for an administrator, then "The site has no certificate
  from this request and is served as before. Nothing asks again automatically."
  **Next action:** fix the cause (usually the name does not point to this server yet,
  or port 80 is not reachable), then **Request certificate** under SSL/TLS; **Open
  SSL/TLS** goes there.
- **Issued, not served yet:** the site's configuration file is the owner's
  (`waiting_for_owner`; SSL/TLS says what the owner can choose); the web server could
  not start using it (`ssl_activation_pending`) or mail TLS did not follow
  (`ssl_dependents_pending`): **Retry activation** on SSL/TLS. Nothing retries by
  itself.
- **Not known:** no answer of its own arrived, or the create answer did not name the
  domain: "it is not known whether a certificate was issued. The request was not sent
  a second time. Open SSL/TLS … and request a certificate there only if none is shown."
- **DNS setup unfinished** (`409 DNS_PUBLICATION_PENDING` on create): the certificate
  is not requested ("its DNS setup is not finished"); request it under SSL/TLS once
  the name points to this server.
- **Other refusals** are the SSL page's own: a Panel and Agent of different builds
  (`503`), another certificate operation running (busy; nothing was changed, request
  again when it has finished), a configuration file the owner kept that stops the
  validation (named with its state).

**How work resumes:** only by a person's next request on SSL/TLS; the dialog never
sends a second request. Evidence: component tests only
(`cmd/panel/ssl_site_create_certificate_test.go`,
`web/tests/add-domain-certificate-runtime.test.mjs`). Installed panels are updated
only by their owners.

### A certificate of an earlier release moves to the operating system's renewal (D-040 amendment, 2026-10-30)

In source on `fix/cert-mail-known-gaps` (not published; component-tested only). A
website certificate issued before D-040 lives in CelikPanel's own certbot store and is
renewed only by the running Panel. At its next renewal (the Panel's 12-hour job,
within 30 days of expiry) the Panel now replaces it with a certificate in the standard
store that the operating system's certbot renews (`cmd/panel/site_cert_legacy_move.go`):
the same names (the mail name too when the old certificate covered it), automatic
renewal and secure mail as they were.

- **Who acts:** nobody. The card says "Nothing needs to be done: at its next renewal …
  CelikPanel replaces it …. The current certificate stays in use until the new one is
  active. Reissue certificate … does the same now." The earlier certificate keeps
  serving until the new one is recorded and nginx's tested configuration names it. A
  web server that does not take it keeps serving the earlier one and records **Retry
  activation** (`activation_pending`); mail that does not follow records
  `dependents_pending`; a configuration file the owner kept waits for the owner; all
  as for any renewal.
- **The move failed** (`renewal_status` `move_failed_<kind>`: `validation`,
  `authority_unreachable`, `rate_limited`, `timeout`, `tool`, `other`): the Renewal
  line reads "Not yet moved to the operating system's renewal"; the reason names the
  kind and says the current certificate is unchanged, in use and renewed only while
  CelikPanel runs. **Who acts:** the server administrator. **Next action:** check
  that every name points to this server, port 80 is reachable and the server can reach
  the certificate authority (`/var/log/letsencrypt/letsencrypt.log`; the Panel's log
  names the reason), then **Reissue certificate**, or wait.
- **How work resumes:** the move is tried again every 12 hours while the Panel runs;
  from 14 days before expiry the Panel renews the earlier certificate the earlier way
  instead (the site is never left without one) and the card keeps the move failure. A
  native lineage that was issued but never recorded (the Panel stopped in between) is
  removed by the startup lineage reconcile; a moved certificate is never moved again.
- **Not moved by itself:** a certificate from an authority that requires EAB
  credentials (ZeroSSL, Google Trust Services). CelikPanel does not keep those
  credentials, so the card keeps "Reissue it once" (with the credentials); until then
  the running Panel renews it.

Installed panels are updated only by their owners. P0.5 stays **partial**.

### Every site's mail is DKIM-signed by itself (2026-10-30)

A domain that can send mail from this server (the product's own rule: it has a
mailbox, forwarding or catch-all here, or CelikPanel installed the mail service on
this server) gets its DKIM key, its place in OpenDKIM's signing table and, where this
server keeps its DNS zone, its `celik._domainkey` record without the owner pressing
"Generate DKIM key" or "Add to DNS". It happens when the domain is created while mail
is installed, when the domain gets its first mailbox, and for every domain when a mail
profile is installed from Services (which now also sets up OpenDKIM). An existing key,
the owner's or CelikPanel's, is never replaced; a different DKIM record already at that
name is kept and the card names it. The work runs in the background and never blocks
or fails the creation.

The Mail authentication card shows the work while it is not finished
(`GET /api/v1/domains/{id}/mail/auth` → `automatic`; reading never starts it):

- **Being set up** (`pending`) or **waiting for another change on this server**
  (`waiting`, `host_busy`): nobody acts; it continues by itself (a busy server is
  retried for about ten minutes, then at the next Panel start).
- **Key failed** (`failed`, `key_failed`), **signing failed** (`signing_failed`, with
  the Agent's first line), **record not published** (`dns_publish_failed`; the record
  is saved in the zone): verified failures. **Who acts:** the server owner; **next
  action:** the reason on the card (the key store `/var/lib/celikpanel-dkim/keys`,
  OpenDKIM on the Services page, the DNS operation under DNS), then **Try again**
  (`POST /api/v1/domains/{id}/mail/auth/automatic`, answered 202; pressed again while
  the work is pending it queues nothing).
- **DNS not ready** (`blocked`, `dns_not_ready`): an unmet prerequisite; mail is
  already signed. Check the DNS engine under DNS, then **Try again**. A publication
  held behind another one is not a stop: the record is saved and published by the DNS
  publication reconciler.
- **Answer lost** (`unknown`): whether it finished is not known; **Try again** checks
  and completes it (the key is kept, nothing is done twice).
- **External DNS:** mail is signed; the card says so and shows the record to add at
  the provider. **A key outside the signing table** (an older key, or one placed by
  hand) is named with **Try again**.

Deleting a domain removes the key CelikPanel made (it carries an origin record next
to it, `celik.celikpanel`) and its signing-table lines, then refreshes OpenDKIM; a key
or table line CelikPanel did not make (placed by hand, or a key made before this
release) is kept and the deletion's answer names it, with the file to delete if it is
no longer needed. The record goes with the zone, or with the subdomain from its
parent's zone.

Downloading a file that no longer exists shows the file manager's guidance and reads
the folder again instead of opening a tab with the server's answer.

Schema unchanged (46): the work is a versioned `panel_settings` record per domain
(`dkim_automatic_v1:<id>`) and one signing refresh request (`dkim_signing_refresh_v1`).
Installed panels are updated only by their owners.

## Operating-system updates in the owner's hands (alpha.114)

Security → Security updates, the Dashboard and Server setup → Operating system.

- **Automatic or manual (Debian, Ubuntu).** The owner's choice is apt's own file
  `/etc/apt/apt.conf.d/20auto-upgrades` (`Update-Package-Lists "1"`,
  `Unattended-Upgrade "1"` or `"0"`) and apt's own timers, so it keeps working with the
  panel stopped or removed. The state shown is what `apt-config dump` and the timers
  report, never what the panel last wrote. **Automatic** installs what
  unattended-upgrades is set to take (by default the security updates; the origins are
  read from apt and shown); it does not restart the server and does not move to a new
  major version. **Manual** installs nothing by itself but keeps the lists fresh so the
  waiting count stays current.
- **Whose text it is.** The file is the panel's when it is exactly what the panel
  renders, the distribution's when it is exactly the two standard lines, and the
  owner's otherwise (also a link). A change shows the file now and after, sends the
  digest that was shown, and replaces an owner's text only after the owner ticks that
  they read it (`confirm_owner_edit`). A file that changed after it was shown is never
  replaced (`CURRENT_CHANGED`, the card reads again). The installer's earlier
  `20celikpanel-auto-upgrades` is removed only when it is exactly what the installer
  wrote; an edited one stays and the card says it wins.
- **Verified failure, unmet prerequisite, unknown result.** Refusals say "Nothing was
  changed", who acts and the command (`UNATTENDED_NOT_INSTALLED`: install the package;
  `OWNER_EDITED`: open the choice again and confirm; `NOT_REGULAR`: change it by hand).
  A written choice that apt does not use (another file wins, a masked or disabled apt
  timer) is a warning with the administrator's command; a disabled timer is enabled by
  choosing automatic, a masked one is never unmasked. A lost answer is unknown: the card
  says so, sends nothing again and reads the system.
- **Arch.** No switch. The card lists the steps (read archlinux.org/news, `sudo pacman
  -Syu`, failed units, `nginx -t`, PHP-FPM and mail, reboot if the kernel changed) and
  warns that a full upgrade can move php and PostgreSQL to a new major version.
- **Dashboard.** A compact card (waiting, security, when read, link). It is served from
  the Panel's last reading, refreshed in the background at most once at a time and not
  more often than every ten minutes; asking again starts neither a package operation
  nor a change, and unknown is never shown as "nothing waiting".
- **A new major version is not an update** (PostgreSQL 17 after 16, PHP 8.5 after 8.4):
  it is a separate program the owner moves to.

Schema unchanged (46). Installed panels are updated only by their owners.

## Components: PostgreSQL on its own, a tool left without its database, the security emergency tools (alpha.118)

In source for the alpha.118 candidate (owner's Boston screens, Ubuntu 24.04, alpha.117;
nothing measured on an installed server). **Who acts:** the administrator, from
Components. Nothing starts by itself; every action opens its ordinary dialog.

- **PostgreSQL is not installed and only the bundle is offered.** The installed view
  (first since alpha.100) hides what is not installed, and since alpha.101 the database
  bundle is PostgreSQL with phpPgAdmin. **Next action:** under the bundles of Databases,
  "Or install one on its own" names PostgreSQL (and MariaDB or Nginx when they are
  missing); it opens PostgreSQL's own install dialog with its versions (PGDG when chosen).
  The Catalogue view shows the same row.
- **phpPgAdmin (or phpMyAdmin) is installed but its database is not.** The tool's row
  says it cannot work and offers **Install PostgreSQL** or **Remove phpPgAdmin**; both
  open their ordinary dialogs and nothing changes before you confirm. Removing the tool
  removes its package and its web entry only; no database and no data are touched.
- **Removing PostgreSQL or MariaDB** offers its own web admin tool, ticked, in the same
  confirmation. Untick it to keep the tool. The tool is removed only after the engine's
  removal fully succeeded; if the tool's removal then fails, its row says what to do.
- **Security emergency tools** under MariaDB and PostgreSQL (and in the PHP-FPM and
  Node.js version drawers) are a quiet, closed tool: "Nothing is wrong. Use these only
  if … has a security hole and no fix is available yet." The section turns red, with
  the emergency's name, only while an emergency is open for that component. A click
  opens or closes it; it no longer opens the component's page.

Schema unchanged. Installed panels are updated only by their owners.

## Components: core servers have their own row, the security emergency on its component's page, Python's version (alpha.120)

In source for the alpha.120 candidate (owner's Boston screens, Ubuntu 24.04, alpha.119;
nothing measured on an installed server). **Who acts:** the administrator. Nothing
starts by itself.

- **A core server is not installed.** Nginx, PHP-FPM, MariaDB and PostgreSQL (what
  customer sites run on directly) keep their own row in the installed view, saying
  **Not installed**, with **Install**: it opens the component's ordinary install dialog
  with its versions (PostgreSQL: the distribution's, PGDG only when chosen). The line
  "Or install one on its own" under the bundles is gone. A core server another installed
  one excludes (Nginx beside Apache) or this system does not offer gets no row there;
  mail and DNS engines are chosen in mail setup and on DNS infrastructure; optional
  runtimes and tools stay in the Catalogue view.
- **Security emergency** (D-043, unchanged) is no longer in the Components list or the
  version drawers. It is a closed section near the bottom of the component's own page
  (PHP, Node.js, MariaDB, PostgreSQL), and Security → **Security emergency** says what it
  is for and links to each. **While an emergency is open** the component's row shows a
  red **Security emergency open** badge that opens the section. A component removed in
  step 4 keeps its section while its emergency is open, so it can be re-enabled.
- **Python** shows the distribution's version, read from the package database like
  other components, and **Versions** counts the one Python found (its drawer lists it).
- **Address.** The page is `/components` (and `/components/<id>`); old `/services`
  links lead there with their path, query and hash. API paths are unchanged.

Schema unchanged. Installed panels are updated only by their owners.

## The SSH command line's tools come before the command line (alpha.118)

Domain → Access. The owner: if something must be installed for SSH to work, the panel
makes sure it is installed before SSH is turned on.

- **Why.** The command line is a jail that copies the server's own programs (bash, ls,
  nano, vi, zip, unzip, rsync, scp and the rest of `fileaccess.JailCommands`). A program
  the server lacks cannot be in it; until alpha.117 the save only warned
  (`jail_programs_missing`), so customers got a command line without zip and unzip
  (Boston, Ubuntu 24.04).
- **Fresh installs.** install.sh's small prerequisites bring the packages a minimal image
  may lack: Debian/Ubuntu `less zip unzip nano vim-tiny rsync`; Arch `less zip unzip nano
  ex-vi-compat rsync diffutils` (Arch's `vi` is a script in ex-vi-compat that runs vim,
  so the jail copies vim with it). The full command-to-package map is
  `fileaccess.JailCommandPackages`, read from the packages themselves.
- **Existing servers, read only.** The Access view's state names the missing tools and
  their official packages (`jail_missing`, `jail_packages`, `jail_unknown`) from the same
  lookup that builds the jail. Reading starts nothing.
- **The gate.** While any tool is missing, "Command line (SSH)" is replaced by a notice
  naming them. FTP and SFTP stay available. The Panel refuses a change that turns SSH on
  (`FILE_ACCESS_SSH_TOOLS_MISSING`, 409, the tools in `details`), and so does the Agent
  (`FILE_ACCESS_REFUSED` / `jail_tools_missing`). An account that already has SSH keeps
  it; it sees the same notice and its saves still work.
- **Who acts.** The administrator's notice has "Install the tools":
  `POST /api/v1/service/file-access-tools` with the packages that were shown. It is
  administrator-only, single-flight (the panel's service-mutation lock), runs in its own
  durable Agent job (`file_access_tools`, qualifier = the sorted packages) through the
  package lock, and is audited as `service.install:<packages>`. The Agent works the list
  out again and installs only when it is the same (`FILE_ACCESS_TOOLS_CHANGED`
  otherwise); a tool with no known package is `FILE_ACCESS_TOOLS_UNSUPPORTED`; a package
  manager refusal is `FILE_ACCESS_TOOLS_FAILED` with its words. Customers and resellers
  read that the server administrator installs them and the option appears once they are.
- **Unknown result.** A lost answer sends nothing again; the page reads the server. A
  repeated request finds nothing missing and installs nothing.
- **Owner independence.** The packages are ordinary distribution packages and stay
  when CelikPanel is removed.

Still mandatory and already gated: the OpenSSH server (`sshd_missing`). Nothing else is
required for the command line. Schema unchanged; no migration.

### Removing a component: one dependency rule (D-045, alpha.123)

Every removal asks one question, "what requires the thing being removed?", answered by
the component dependency map (`internal/core/component_rules.go`) and the Panel's own
records (`cmd/panel/component_removal_plan.go`). The removal window, the uninstall, the
remove-together operation and the security emergency read the same plan.

- **Verified refusal (prerequisite).** Customer data or objects, the panel's own needs
  and components that are themselves in use: `SERVICE_HAS_DEPENDENTS` (whole component)
  or `RUNTIME_IN_USE` (one version), 409, every name in `details`, and the plan in
  `plan` with a link per item. Who acts: the administrator. Next: move or remove each
  item at its link (a site → its page to change the PHP or Node.js version; a database →
  Databases; a mailbox → the domain's Mail tab; a certificate → its SSL tab; a VPN peer →
  VPN; quarantined files → the site's Malware scan; the panel firewall → Security), then
  open the window again. There is no "force".
- **Remove together.** Leaf components nothing else uses (phpMyAdmin, phpPgAdmin,
  Roundcube, Rspamd, SpamAssassin) and settings (ClamAV's scan schedule) are listed
  ticked. Unticked, the removal is refused (`REMOVAL_NEEDS_TOGETHER`, nothing removed).
  Ticked, the Panel answers 202 with a durable operation (`service_remove_together`, one
  Agent lease, qualifier = the sorted members): settings first, then each dependent, then
  the target, each checked by a fresh scan. Closing the page does not stop it. The page
  shows the current step; the result lists what was removed. The global operation lock
  knows this operation: a page opened while it runs (a reload, or after a panel restart)
  re-attaches to it and says its step, that nobody needs to act and that it continues by
  itself, never the install wording or a lost connection.
- **Unknown result.** A lost answer starts nothing again: the operation is read by its
  id. After a panel restart the same run resumes; what is already gone is skipped and
  the plan is checked again first, so a use that appeared meanwhile refuses the rest
  (`removal_blocked`, with what was removed so far).
- **Unknown state.** The panel firewall's state that cannot be read refuses nftables'
  removal (`panel_firewall_unknown`); units on a Node.js version that cannot be read are
  a note, and the Agent checks them again when the removal runs (`RUNTIME_UNITS_BOUND`,
  the units named; the Panel names the service apps).
- **What stops.** A removal nothing requires is a plain confirmation that says what
  stops and what keeps working (webmail, spam filtering, ban protection, malware scans,
  FTP for N accounts while SFTP keeps working, usage the panel does not record).
- **Offerings.** Plans, reseller narrowings and custom sets lose the entries of the
  removed component or version (`rights_set_items`), audited with the removal. A Node.js
  line stays offered while another version of it is installed.
- **Security emergency (D-043).** Not blocked by the rule; its removal step shows the
  same dependents. A service app still running on a Node.js version stops the step as a
  prerequisite (the Agent's wall).
- **Install.** A component with unmet requirements opens "needs other components first"
  with **Install … first** for each; a seat lists the components that fill it.

Schema unchanged; no migration. Lab checks pending (D-025).

### Installing a component: what it needs, installed together (D-045, alpha.124)

The install window asks the mirror question, "what does this component need?", answered
by the same map (`cmd/panel/component_install_together.go`, `GET
/api/v1/service/install-plan`), at component level; no package names.

- **Installed / together / missing.** Each requirement says its state: installed (with
  its version), installed together with it first at the distribution's version, or
  missing and not installable from this window.
- **Unmet prerequisite.** A requirement that cannot be installed here turns Install off;
  the window says which, why and what next before anything else: mail engines come with
  the mail setup (Email card on Components), a component not offered on this system,
  another component holding the same role (remove it first), or a runtime installed from
  its own row. Who acts: the administrator. Nothing was changed.
- **Unknown.** A plan that cannot be read says so with Retry; Install stays off until the
  answer is in. A requirement whose state was never observed is "not known yet" with a
  scan as the next step.
- **Install together.** Confirming installs the missing requirements first, then the
  component, as one durable operation (`service_install_together`, 202, one Agent lease,
  qualifier = the sorted members). A list that is not the plan's is refused
  (`INSTALL_PLAN_CHANGED`, 409, with the new plan); a missing requirement that cannot be
  installed refuses (`INSTALL_REQUIREMENT_UNAVAILABLE`). Closing the page does not stop
  it; the global operation lock follows it, says the component being installed now, that
  nobody needs to act and that it goes on by itself, and re-attaches after a reload or a
  panel restart. A browser marker never starts one.
- **Failure.** A failed step keeps what was installed before it; the message names those
  ("Installed before this step and kept: …") and the step's own guidance follows. Next:
  read the step's reason, fix it, press Install again; the plan then lists only what is
  still missing.
- **Resume.** After a panel restart the same run resumes: the plan is read again with a
  fresh scan, what is already installed is skipped, and a requirement nobody confirmed
  stops the run (`install_plan_changed`) with nothing more installed.
- **PHP tools.** phpMyAdmin, phpPgAdmin and Roundcube run on the installed PHP-FPM version
  chosen in the window (the distribution's own when installed, otherwise the newest);
  the proof never moves a chosen version. If Roundcube cannot be moved to the chosen
  version, it stays installed on the version it had and the finished install says so,
  with the Manage window as the next step.
- **Repository change.** The only package-level confirmation left is a repository's
  version replacing the distribution's (for example libpq5 from PostgreSQL (PGDG) on
  Debian 12): the repository is named plainly, never "vendor".
- **PHP version removal.** A version that sites use is refused (`RUNTIME_IN_USE`) and the
  refusal also names the PHP tools on it, each linked to its own page to move it.

Schema unchanged; no migration. Lab checks pending (D-025).

## The real steps of a running change (alpha.127, 2026-11-06)

The owner's firm order of 6 Nov 2026: while work runs, the page is locked and
says, step by step, what is being done, until it ends. alpha.126 gave domain
deletion its real steps; every other confirmed change showed one "Working on the
server…" step. alpha.127 adds one shared store for the steps of a change that
runs under its request identity (D-029), `cmd/panel/operation_steps.go`:

- The handler names its plan and the step it is starting
  (`reportOperationPlan`, `reportOperationStep`). Steps are short stable codes;
  the screen owns their words (`web/src/lib/requestProgress.ts`, copy part
  `opsteps`).
- `GET /api/v1/operation-progress/{request id}` answers only the person who sent
  the change: `running` with the plan, the step and when it began; `done` with the
  answer's status and, when the guard kept it, the answer; `unknown` when the
  process that ran it is gone. It reads memory and the stored row only: it never
  starts, retries or rewrites anything. A one-time secret is never returned.
- The change's own answer carries the step it ended at
  (`X-CelikPanel-Operation-Step`). A refusal at a check that runs before anything
  is changed is shown as an unmet prerequisite; any other refusal as a failure
  at its step; a lost answer leaves the step "not known".
- The identity is kept in the tab's session while the change runs, so a reload
  reopens the locked window at the server's step and says how it ended.
- The steps are memory only, never saved evidence: a restart drops them with the
  request, and the row then says the outcome is unknown.

Flows: certificate request (check, the names point here, the web server is
prepared for the check, asking the authority and proving control, checking the
new certificate, installing it, reloading the web server, mail TLS), backup
restore (disk limit, reading and checking the backup, restoring, finishing),
backup creation (now in the locked window too), PHP version change (check,
moving the pool, saving, the web server), application install and WordPress
tools (their own durable status). A PHP version change sent with an identity is
now guarded (a request without the header runs as before). The first-login tour
waits while a question or progress window is open and sits below it.

The same release puts the other confirmed changes on their server-reported
steps too (`cmd/panel/operation_step_routes.go`, optional guarded routes): a
certificate upload (validate, install, reload, mail) or removal (detach, reload,
mail), mail encryption (check, mail TLS, TLSA records; now in the locked window),
DNS record add and delete (check, save, publish; adding now in the locked
window), PowerDNS repair (check, configure, publish every zone), php.ini (check,
apply), hosting type (check, switch), service start/stop/restart (check, the
action and its check, the state read again), malware quarantine/restore/delete
(check, the action, record), database and database-user deletion (check,
delete on the engine, records), CelikPanel's own database account (check,
remove, records), and account deletion (one real step). A team member's
removal reports its step on the server, but its page keeps the typed API call
and the single generic step: passing the identity there would grow the boot
path. Short
changes keep their two or three real steps; no step is drawn by the screen
alone. A reload does not yet reopen the window for these (the change goes on
on the server and the page shows its result); domain deletion keeps its own
step store and the deletion_already_running rule.

## A mailbox's recovery address and a forgotten mailbox password (alpha.130, 2026-11-08)

The security review came first and sets the rules
(docs/MAILBOX-RECOVERY-REVIEW.md). What each state says, who acts and how it
continues:

- **No address:** the mailbox list's recovery dialog says a forgotten
  password is changed only by whoever manages the mailbox (the existing
  password dialog).
- **Waiting for confirmation (unmet prerequisite):** the dialog names the
  address and when the link was sent; the person who reads that address opens
  the link within 24 hours. "Send confirmation again" replaces the link.
- **This server cannot send panel mail (unmet prerequisite):** the dialog says
  so at the top and next to the disabled Send button; the administrator makes
  the server's mail service answer on this server, a reseller or customer asks
  the provider. Nothing was saved.
- **The mail system refused the confirmation (verified failure):** the address
  is saved and still waiting; Send again in a few minutes, or the
  administrator checks the mail service.
- **Not active any more:** after a transfer to another subscription or owner,
  or when the address's own domain on this server was removed and added
  again. Whoever manages the mailbox sets it again; nothing is sent until then.
- **Forgot the mailbox password (public page `/account-link/mailbox-recovery`):**
  always the same answer, whatever the address; a link goes only to a
  confirmed, still valid address, at most three an hour per mailbox.
- **Reset page:** a weak password or a busy mail server keeps the link usable
  and says so; a used, replaced, expired or out-of-date link (the password was
  changed another way) says "ask for a new link"; a suspended mailbox names the
  provider; a lost answer is "not known" with the next step (try the new
  password, otherwise a new link). The fingerprint makes a second attempt
  harmless.
- **After a reset:** open IMAP/POP3 sessions end (when they cannot, the page
  says programs stop when they reconnect); a security pause of sending ends, an
  administrator's manual pause stays and the page names who opens it; the
  mailbox is told.

### Blocklist check: listed, not listed, or could not check (alpha.133, 2026-11-12)

The owner was told his mail server's address was on a spam blocklist. It was
not: Spamhaus refuses questions that arrive through a public DNS resolver
(answer `127.255.255.254`), and every address answer was read as "listed".
A refusal is not evidence about the address, so the check now has three
outcomes, read against each list's documented codes:

| Outcome | Shown as | Who acts | Next step |
|---|---|---|---|
| Listed (documented listing code) | the list named, red | administrator (customers: the provider) | look the address up on the list's own site, ask for removal, check again |
| Policy listing (Spamhaus PBL) | "policy list", not a spam complaint | hosting provider or the list's removal page | ask the provider to delist the range, check again |
| Not listed (NXDOMAIN) | clean | nobody | — |
| Could not check: public resolver refused, too many queries, an undocumented answer, no answer in time, or an older Agent that cannot tell a refusal from a listing | a grey line that never colours the card or the domain and says it tells nothing about the address | administrator for the resolver (use the provider's or a local resolver), otherwise nobody | check again later; after the panel update for the older-Agent case |

Customers and resellers get the short sentence without server details. A
"could not check" never turns into "listed" or "clean" by itself; only a new
check replaces it.

### A deletion waiting for the backup DNS server: which reasons are checked again (alpha.133, 2026-11-13)

In the lab a backup DNS server that was unreachable for about 45 seconds
turned one deletion check into "a person must act"; the deletion then waited
after the backup came back until someone pressed Delete again, and the screen
showed one technical sentence. The rule for every reason of a deletion's DNS
confirmation:

- **CelikPanel stops its own checks only in two cases:** another check
  provably cannot change the result (a check record CelikPanel cannot sort
  out, `dns_peer_journal_unresolved`), or this server's DNS may be being
  changed by hand (an owner edit found on this server or in the pair's
  identity). CelikPanel never acts over an owner's change by itself; the
  administrators get one notification, and after finishing the change More →
  Delete… on the domain's row continues the same deletion.
- **Every other reason is checked again** at the same slow pace (15 seconds,
  doubling to every 5 minutes), and the deletion finishes by itself, with
  nothing to press, once the cause is gone. After six pending checks in a row
  (whatever the reason) the administrators get one notification ("stuck");
  the checks go on. A check is the same one More → Delete… runs; status reads
  never start one.
- **A backup that does not answer needs nobody.** Switched off, restarting,
  unreachable or no answer in time is a wait, however the connection failed.
- **Who acts is the reason's own.** "You do not need to do anything" is said
  only where the next automatic check can finish the deletion.

| Reason | What the owner reads | Who acts | Checked again |
|---|---|---|---|
| backup has not caught up (`dns_peer_catching_up`) | the backup has not caught up yet | nobody (stuck: check the backup is on and reachable) | yes |
| backup did not answer (`dns_peer_proof_timeout:peer_exchange`) | the backup did not answer; finishes once it answers | nobody (stuck: same) | yes |
| this server's check ran out of time (`dns_peer_proof_timeout`, `:local_check`) | the check did not finish in time | nobody (stuck: is this server busy; else send the Agent's lines) | yes |
| this server's last check did not complete (`dns_peer_journal_unknown`) | the last check did not complete | nobody (stuck: send the Agent's lines) | yes |
| backup answered but did not confirm (`dns_peer_inspection_unknown`, incl. a failed key exchange or another service on the port) | the backup answered without confirming | administrator or the backup's operator | yes |
| no check access set up (`dns_peer_enrollment_required`) | the backup cannot be checked yet | administrator: Server setup on this server | yes |
| check access changed, or this server's own key unusable (`dns_peer_enrollment_changed`) | the check access changed or cannot be trusted | administrator | yes |
| the backup presented another host key (`dns_peer_enrollment_changed:host_key`) | the backup answered with a different identity | administrator: confirm a real reinstall or re-key before setting the access up again; otherwise a security problem | yes |
| backup's state did not show the removal (`dns_peer_native_unknown`; also `dns_peer_owner_edit_unknown:transfer_observed` / `:zone_answered`, the backup still serving the zone) | the backup's answer did not show the removal | administrator or the backup's operator | yes |
| backup refused its own transfer (`dns_peer_catalog_transfer_refused`) | the backup did not let its check read the list | administrator or the backup's operator | yes |
| this server could not run its check (`dns_peer_proof_internal`) | this server could not run its check | administrator: send the Agent's lines to support | yes |
| DNS of this server changed during the check (`dns_peer_owner_edit_unknown`, plain or `operation_attempt`, `engine_state`, `active_engine`, `native_binding`, `deletion_receipt`, `producer_catalog`, `catalog_probe`, `authority`) | DNS changed while confirming | administrator: finish the change, then More → Delete… | **no** (one notification) |
| check record CelikPanel cannot sort out (`dns_peer_journal_unresolved`) | the check record is in a state CelikPanel cannot sort out | administrator: send two command outputs to support | **no** (one notification) |

Customers and team members are told to contact the server's administrator
and never see a command. Technical detail and commands are in the
administrator's closed Details. Other deletion reasons (not about the backup
DNS server's confirmation) keep their single sentence for now. Open: a
re-checked reason can still make the Agent hold every change if the owner
edits this server's DNS during the wait (RESILIENCE-CONTRACT, "Branch
a133/proofwait").

### The main DNS server's answer to a host record request (alpha.139, 2026-11-19)

In the alpha.135 lab a backup DNS server asked its main DNS server for one
host record and got two wrong answers: "this name is already taken" for a
record that did not exist (a customer zone under the infrastructure zone
refused the whole zone), and "unknown" with nothing in the main server's
journal (a domain deletion held the DNS locks for about 29 seconds, past the
asking server's 10-second limit). What the main server answers now:

| Answer | Meaning | Who acts | How it continues |
|---|---|---|---|
| created / updated / present | the record is in the zone and published | nobody | public DNS shows it after the transfer and caches |
| `REMOTE_DNS_HOST_RECORD_CONFLICT` (409) | a clash at that very name: another record with other content, a CNAME/DNAME/delegation in the way, a disabled record, or this channel's record changed or removed by hand | the main server's administrator | correct that record in Domains, or add the record by hand |
| `REMOTE_DNS_HOST_RECORD_OUTSIDE_ZONE` (409) | the name is not answered by an infrastructure zone there; also when another zone hosted there (a customer zone under the infrastructure zone) answers for that name | the administrator | add the record where that name is managed |
| `REMOTE_DNS_HOST_RECORD_ZONE_REVIEW` (409, new) | the zone itself cannot take records from this connection now: not a local primary zone, DNSSEC-signed, ownership not verified, external or remote DNS, over its bounds; nothing was written | the main server's administrator | review the zone there, or add the record by hand |
| busy (503 with `Retry-After`, no code, new) | another DNS change holds the locks; the main server waited at most 3 seconds and applied nothing | nobody | the asking server sends the same request again (setup: after two minutes, five times at most) |
| `REMOTE_DNS_HOST_RECORD_PENDING` (409) | saved, publication not verified | nobody | the same request again is answered "present" once published |

A customer zone elsewhere under the infrastructure zone, or a zone above it,
no longer refuses a host record; the setup review's own zone-wide rule is
unchanged in this release. Every answer that applies nothing leaves a journal
line and an audit row (`dns.remote.host_record.refused`, its code in the
details), also when the asking server stopped waiting before the locks were
free (it was answered 401 without either before). The publication itself is
not cut to fit the asking server's 10 seconds: if it takes longer, the asking
server reads "unknown" and asks again; the repeat is "busy" while the first
still publishes and "present" afterwards, never a second write. The remote
DNS publication receiver waits for the same locks within the same bound and
answers 503 `REMOTE_DNS_BUSY`; every sending version keeps its saved
publication and sends it again. The busy host record answer has no code on
purpose: an alpha.137 secondary records any coded answer as a refusal for
good, and an uncoded 503 as "unknown", which it asks again. It reads the new
ZONE_REVIEW code as its generic refusal ("did not create this record; add it
by hand"). Schema: none. Code: `cmd/panel/remote_dns_host_record.go`,
`setup_dns_remote_receiver.go`, `server_setup_infrastructure_dns.go`;
`web/src/lib/serverSetupGuidance.ts`, `web/src/i18n/setupDNS/*.ts`. Tests:
`cmd/panel/remote_dns_host_record_receiver_test.go`,
`web/tests/server-setup-guidance.test.mjs`. Open: no lab run on a real pair
yet; an older (alpha.137) main server still answers CONFLICT for a zone-wide
reason, and the setup review still refuses a main domain with customer zones
under it. That refusal is now said as its own cause, in the plan review
(`server_setup_infrastructure_dns_zone_overlap`: another zone hosted here lies
inside the main domain's zone or around it; not a record clash; the
administrator reviews that zone in Domains, then reads the plan again) and at
the peer join (`server_setup_peer_zone_overlap`: not about the joining
server's names; setup continues by itself once the zone no longer overlaps).

### "Add…" for webmail's address record on the backup DNS server (alpha.139, 2026-11-19)

On the pair's backup DNS server, when the name checked for webmail lies in the
main domain and the DNS connection to the main server is ready, "Add…" beside
"Copy" asks the main DNS server to add the A record (and the AAAA record when
this server has a global IPv6 address; optional). Elsewhere only "Copy" is
offered. The request is shown before anything is sent, runs in the locked
progress window with its steps, and ends as one of:

| End | Who acts | Next |
|---|---|---|
| added / already there / confirmed after the re-ask | nobody | the page reads public DNS every 20 s for at most 5 minutes |
| busy (the main server applied nothing) | the owner, when they choose | "Ask again…" (a new request; never adds twice) |
| no answer within 10 s | nobody | asked again once by itself after 25 s; then "not known" with "Ask again…" or Check |
| refused: another record or a hand change there, or (older main server) the zone itself | the owner, on the main server | decide in its DNS editor, or Copy |
| refused: the zone there needs review (ZONE_REVIEW) | the main server's administrator | check that zone, then Add again or Copy |
| refused: not in a zone the main server keeps, or another zone there holds the name | the owner | add it where the name's DNS is managed (Copy) |

Audit: `webmail.address.dns_record.*` on this server (busy is new),
`dns.remote.host_record.*` on the main server. Code:
`cmd/panel/webmail_address_dns_record.go`, `web/src/lib/webmailAddressRecords.ts`,
`web/src/components/WebmailAddressCard.tsx` (now loaded only on Roundcube's
page). Tests: `cmd/panel/webmail_address_dns_record_test.go`,
`webmail_address_dns_record_tls_test.go` (over real TLS against the production
receiver), `web/tests/webmail-dns-add-alpha135.test.mjs`. Open: no lab run on a
real pair yet; Roundcube must be installed on the backup server for the card
to show.

### Corrections from the alpha.143 lab (alpha.144, 22 November 2026)

Component tests and one lab run (22 November 2026, see the alpha.144
release notes' "Checked in the lab" for what it proved and did not check).

- **A change is not lost because the page was left.** An administrator's
  close or undo of a PostgreSQL database other accounts can enter (and its
  "Read again"), creating a mailbox and saving an out-of-office reply run
  under the page's request identity (D-029) on a context the browser cannot
  cancel, to their own time limit. Whoever opens the page again reads the
  result; the same request arriving again is answered from its record and
  never runs twice. A new press is a new request: it finds the change made
  (closed already; "the mailbox already exists").
- **A failed close says what happened.** Its window ends on the step "Not
  done — nothing was changed" (TR "Yapılmadı — hiçbir şey değiştirilmedi");
  an unconfirmed result ends on "Result not confirmed yet — not sent again"
  (TR "Sonuç henüz doğrulanmadı — yeniden gönderilmez"). The reason names
  the kind of cause, then the database server's message quoted:
  `err.POSTGRESQL_PUBLIC_FAILED.<kind>` with kind `in_use` (a lock was not
  granted in time), `timeout`, `connection`, `rights`, `missing`, `refused`;
  the list's `pgpub.why.server.<kind>` says the same.
- **A mailbox on the server without a row in the panel** (a creation whose
  record could not be written) is never an internal error:
  `MAIL_ACCOUNT_ON_SERVER_ONLY`. The administrator (reason `admin`) is
  offered **Adopt into this domain**, allowed only while the mailbox's
  folder holds no message (no file in any `cur/` or `new/` folder of it):
  it reads the server's lines for the address, writes the row with the size
  limit found there and replaces the password with the one typed in the
  adoption window (the password change's own step), so no earlier password
  works; the domain's signing key and the first-day sending limit then
  apply as for a new mailbox. Afterwards it is kept or deleted like any
  other. Anybody else is told to ask the administrator; the
  sentence names only the address asked for, in the person's own domain.
  The adoption refuses (`MAIL_ACCOUNT_ADOPT_REFUSED`) when the server no
  longer holds it (`gone`), holds one of its two lines only (`incomplete`:
  the server owner removes the line that is left), or holds it in a form
  CelikPanel does not write (`elsewhere`: another folder, account, shell or
  no size limit — left to the server owner), `mail_found` (mail is in
  it: the server owner decides on the server) or `folder_unknown`.
- **An alias answers in DNS.** An alias inside a zone this server keeps for
  the same account gets the site's addresses there (`dns`: `published`;
  `pending` when the zone's publication did not finish — the Panel's hourly
  round publishes it, and the alias row says "waiting to be published —
  retried every hour, nothing to do"; `kept` when the name already has an
  address record CelikPanel did not add (nothing of either type is added);
  `elsewhere` when no zone of the account here holds it). The records go
  with the alias; only those CelikPanel added. A removal whose publication
  waits is shown the same way and never stops a domain's deletion.
- **Webmail's address in its earlier form** is a Problems-now line
  (`webmail_address_kept`: the owner's file is kept, CelikPanel's text lies
  beside it as `.celikpanel-pending`; `webmail_address_refused`: the
  rewrite was put back because nginx's test failed, naming the file it
  named). Who acts: the server owner. It goes by itself once the file is in
  the current form; the Agent tries again at each start.
- **Refusals in the page's language:** `ALIAS_CERTIFICATE_REISSUE_FAILED`
  (reasons `untrusted_source`, `not_acme`, `mail_name`),
  `ALIAS_CERTIFICATE_NOT_COVERING` (reason `custom`), `ALIAS_INVALID`,
  `ALIAS_NOT_FOUND`, `HSTS_REMOVAL_BLOCKED` (reasons `enabled`, `retiring`
  with `until`), `SSL_NO_ACTIVE_CERTIFICATE`. Texts in
  `web/src/i18n/screens/errors`.
- **One database** is said in the singular in Problems now and in the alert
  mail.

Code: `cmd/panel/operation_step_routes.go`, `postgresql_public_access.go`,
`mail_adopt_handlers.go`, `alias_dns.go`, `alias_certificates.go`,
`cmd/agent/mail_adopt.go`. Tests: `cmd/panel/a144_*_test.go`,
`cmd/agent/mail_adopt_test.go`.

### Corrections from the alpha.144 lab (alpha.145, 23 November 2026)

- **Security: webmail's local server answers only CelikPanel's own checks.**
  Its socket `/run/celikpanel-webmail.sock` is 0666 (nginx makes it so), so
  every account of the server can connect to it (not the network). Until
  alpha.144 it gave out every file of the Roundcube tree, with the linked
  plugins and skins folders (dot-files, copies such as `.bak`, settings), and
  ran every `.php` there. It now answers only `/webmail/` (Roundcube's entry
  point, the only PHP), style sheets under `/webmail/skins/` and CelikPanel's
  PHP check; everything else is not found. The Panel's readiness check and
  the Agent's proof (the PHP check, the page and its style sheet) ask only
  those. CelikPanel's earlier text is rewritten at the Agent's first start
  after the update (configuration test, one reload; a failure puts the file
  back and the start goes on); an owner's file is kept, CelikPanel's text lies
  beside it as `celikpanel-webmail.conf.celikpanel-pending`, and Problems now
  has the address line's variant with no address (who acts: the server
  owner). The PHP check tells a caller which PHP version runs and which of
  webmail's extensions are missing, nothing else.
- **Webmail sends.** From the first release Roundcube's configuration handed
  mail to this server's submission service on 587 without encryption
  (`smtp_host 'localhost:587'`), and the service takes a login only with
  encryption, so every message failed with "authentication failed". The
  configuration now says `tls://127.0.0.1:587` with the mailbox's own login;
  for 127.0.0.1 only, the certificate's name and chain are not checked (the
  connection never leaves the server, and the service may present the mail
  host's certificate or, before one exists, a self-signed one). Any other
  host keeps the full check.
- **Existing installations** are corrected at the Agent's first start after
  the update when the file is CelikPanel's own text (with or without the
  address lines; mode and owner kept; the new file has its final owner and
  mode before it is put in place). A file the owner changed is kept; when
  webmail cannot send with it, CelikPanel's current text (with the file's own
  `des_key`, readable by root only) lies beside it as
  `config.inc.php.celikpanel-pending`, and Problems now has one line
  (`webmail_cannot_send`, who acts: the server owner) naming that text, or the
  file itself with the two lines to write when no text could be put there.
  "Cannot send" means: a loopback host (`localhost`, `127.0.0.1`, `[::1]`)
  without `tls://` or `ssl://` on 587 or no port, or with `tls://`/`ssl://`
  while the file has no `smtp_conn_options` assignment at all. The line goes
  by itself once that is no longer so; an owner's own sending setting
  (another host, any `smtp_conn_options` of theirs, a value CelikPanel cannot
  read, the legacy key `smtp_server`) is not named. Known gap: an assignment
  inside a `/* … */` block comment is read as active. The pending file is
  CelikPanel's own and is removed by name once it is no longer needed.
- **CelikPanel's own earlier text that could not be rewritten** (a read-only
  file system, an immutable flag, a full disk) is the same Problems-now line
  with its own words: the cause is in the Agent's journal; the server owner
  removes it and restarts the Agent, which then rewrites the file by itself.
  The file must not be edited by hand: it would then be the owner's for good.
- The webmail profile is not "installed and verified" while the last
  component check reads that webmail cannot send; its Repair stays offered and
  cannot correct the file (the profile says to look at Problems now).
- **Going back to alpha.144** keeps webmail sending, but alpha.144 does not
  know the new text: it treats the configuration as changed by the owner and
  cannot switch webmail's own address lines until the server is updated
  again.
- **An alias's DNS record that waited** stops waiting when the zone's held
  change is published, or when the zone's own pending publication (the backup
  catching up) completes — then by the hourly round's own step, a fresh
  publication of the zone — not at the next hourly round; while it waits, the
  zone's notice says the alias records are published by themselves instead
  of asking to make the change again.
- **A PostgreSQL close or its undo** ends with a title that says the outcome
  (closed, not closed, not known), never the running "Closing …".

Code: `cmd/agent/webmail_sending.go`, `webmail_rpc.go`,
`cmd/panel/webmail_address_problem.go`, `mail_profiles.go`, `alias_dns.go`,
`dns_pending_publication.go`. Tests: `cmd/agent/webmail_sending_test.go`,
`cmd/panel/a145_webmail_send_test.go`, `web/tests/a145-webmail-send-lab.test.mjs`.

### A longer change never stays "in progress" for ever (alpha.145 lab, D1, 23 November 2026)

In the alpha.145 lab a webmail update stayed "in progress" on the panel and
every component and setup change was refused as "another operation is
running" until the panel's web process was restarted. The Panel had stopped
the update's worker after one renewal of its Agent lease went unanswered;
the Agent finished the step anyway, refused the Panel's Finish while the
step still ran, and the Panel gave up after 15 seconds without recording
the operation's end. The same path served component installs,
install-together, remove-together, mail profiles, Node.js runtimes, setup
steps and webmail addresses.

- **The row is settled by the running panel.** After a refused or lost
  Finish the same goroutine reads the Agent's job, changing nothing, until
  it has ended (bounded by the job's own deadline), then runs for that one
  row the reconciliation startup recovery runs: a succeeded job is recorded
  as succeeded, a failed one with its reason, and an interrupted one is
  handled as at a restart. A webmail update or address is only read again.
  An install, removal or mail profile is run once more from its start,
  after the first run has ended, and relies on its steps being safe to
  repeat; it may take as long again. The process lock is held throughout,
  so no two steps overlap, and a running panel runs a row again at most
  once (each restart allows one more, as before).
- **What the screen says meanwhile.** The operation reads "the panel could
  not record the end of this change on its agent; it is reading what the
  server did", then "the change has ended on the server; the panel is
  recording the result", each with what follows for its kind. Who acts:
  nobody; it ends by itself. A change refused meanwhile says the same
  (`service_operation_busy`, reason `settling`).
- **When it cannot be settled** — the Agent answers no read for two
  minutes, the Agent has no record of the job (its result is not known),
  the job's deadline passes, a run again stays refused because the host is
  busy for two minutes, or the panel's database refuses the write — the
  operation says so, the process lock is released (while the interrupted
  job is still active the Agent refuses every other lease; once it has
  ended, firewall, DNS and mail TLS changes are admitted again before the
  install is run again at the next start), a refused change names the server
  owner's steps (reason `unsettled`), and Problems now has one line
  (`service_operation_unsettled`, who acts: the server owner): first check
  the Agent (`sudo systemctl status celikpanel-agent`, start it if it is
  stopped), then `sudo systemctl restart celikpanel-panel`, which restarts
  only the panel's web process; its startup recovery records what was done
  (a webmail update or address is only read; an install, removal or mail
  profile is run once more from its start). While the lock is held (at most
  the Agent's silence bound of two minutes, or until the job ends), DNS,
  firewall and mail TLS changes wait for it.
- **One slow renewal is not a lost Agent.** The worker is stopped on the
  Agent's definite answer (lease lost or owned by another, job ended), or
  45 seconds after the last renewal the Agent answered, counted from when
  it was sent. A renewal may wait for the whole time that remains (a slow
  answer that comes in time keeps the step), an unanswered one is asked
  again about a second later, and the first one is scheduled from when the
  lease was asked for; so the stop comes at the latest 15 seconds before
  the Agent's 60-second lease can end, and one line in the panel's journal
  says when and why ("worker stopped: no lease renewal answered for …").
  Until v0.1.0-beta.11 it was 15 seconds of a 20-second lease, which a slow
  server did not meet while it installed packages. The
  rule governs every standalone mutation too (firewall, DNS, mail TLS,
  certificates, VPN, webmail). The Agent's lease rules are unchanged.
- **A running package manager is never stopped by our own clock.** A lease
  that ends, a cancelled operation, a deadline or a caller that gave up do
  not reach a command that changes packages or their lists (apt, dpkg,
  pacman, dnf). It finishes by itself, no further command of that operation
  starts, and the operation then ends with its recorded reason; the panel
  finds that result and goes on from it. Read-only calls (a simulation, a
  query) keep their limits. An install or a removal refused because an
  earlier run was cut off says so on the setup page, in the Components
  window and for a DNS server change, with the button **Finish** and, as the
  second way, the one command the server's owner runs. There are three states, each with its own sentence and command:
  "dpkg was interrupted" is finished with `sudo dpkg --configure -a`; a
  package that was cut off while its files were being unpacked (dpkg's
  `reinstreq` mark), on which that command fails, is repaired with
  `sudo apt-get install --reinstall <packages>`, and the command names every
  package dpkg marks; a run that was cut off before it unpacked packages that
  others depend on (apt: "Unmet dependencies. Try 'apt --fix-broken install'")
  is repaired with `sudo apt-get install --fix-broken`, which names no package
  and installs the half unpacked ones again too. When dpkg was also
  interrupted, the command finishes that first, then does the other. apt
  refuses even to simulate in the third state, so the question before an
  install or a removal and the setup review say it and offer **Finish** too.
  The panel never runs or sends that text. Which state it is comes from dpkg's
  own list, read once after a package run failed, also when the output named
  none; the package manager's own reason then stands beside it.
- **The first setup's DNS step** waits instead of failing while its packages are
  unfinished. It says that reason first and offers **Finish**; the Agent is asked
  what is unfinished at each look (a read), so the button goes when nothing is
  unfinished. The step goes on by itself then. Every check that needs a wholly
  installed package still refuses.
- **A start after a power cut** asks the Agent again every three seconds, for at
  most seven minutes, while the Agent has not decided the change the cut
  interrupted. Until then new changes are refused with that reason and the wait
  is shown; who acts: nobody. After the bound the result stays "not known" and
  Problems now names what the administrator does. A retry never cancels a
  change that began after the start.
- **A start that cannot decide because a package is unfinished** (27 December
  2026) says so when a change is refused; in Components and in Setup **Finish** and
  the command stand under that reason. Who acts: the administrator presses Finish or runs the shown command. Finish
  is the only change that is admitted, and only while the Agent names unfinished
  packages. The panel notices the end by itself with a read every 3 to 20
  seconds, for at most a day, settles the interrupted change and opens the
  changes; no restart is needed. A setup start that is held back says why and
  keeps the review.
- **An undone DNS step** of the first setup offers **Finish** as well while its
  packages are unfinished.
- **An update's checks after the new panel started** wait up to 60 seconds in all
  for a short package command; the log says so and that nothing needs to be done.
  A stop names the check's own reason. The automatic recovery completes it.
- **Finish** (26 December 2026, administrator only, dpkg systems). Pressing it
  first asks the Agent what is unfinished (`GET
  /api/v1/service/packages/finish`, a read). The panel's own window names the
  packages, says that the server's package manager finishes them, that a
  program among them may restart, that packages they still need are installed
  too, that nothing is removed and no other installed package is updated, and
  that existing settings files are kept.
  One confirm starts one recorded operation (`package_finish`); the request
  carries only its id, no command and no package name. The Agent reads again,
  runs `dpkg --configure -a`, and when packages are still unfinished one `apt-get
  install --fix-broken`: it installs again what dpkg marks `reinstreq` and
  installs what the unfinished packages depend on and is not there. A package
  dpkg still marks `reinstreq` after both is installed again by name, only when
  a simulation shows that nothing is removed and no other package changes; when
  the package sources do not offer it, the answer says so. Then it asks dpkg. Its ends stay apart: finished, with the names of what was added
  (or nothing was unfinished); still unfinished, with the names and the package
  manager's own line; stopped because a package would be removed or another
  installed one changed, with their names; another package task runs, named; did not begin, with the reason;
  not known. Who acts: the administrator, who presses Finish again (it does
  only what is left) or corrects the named reason on the server; then starts
  the interrupted work again with its own button. A program whose first
  installation never ended stays closed until it is installed again. Without
  the Agent's answer that it can do this (another package manager) the button
  is not shown and the command stands alone.
  Stopping the Agent's own service still ends what it runs.
- At startup a run again the host keeps refusing as busy (two minutes)
  ends the row, since there is no further step: "could not be run again
  because the server stayed busy; what its first run did is not known"
  (for a webmail update or address: "its result could not be read"); who
  acts: the administrator checks the component on its page and starts the
  change again if needed; other changes are admitted again.
- A setup install keeps its accepted point updates in its row, so a run
  again is asked as the review accepted it.
- The outcome sentences of an interrupted webmail update or address and the
  audit lines of operations finished after an interruption no longer say
  "after a panel restart": they say the operation was interrupted.
- **D-025.** Invariants 2 and 4 of the resilience contract; what changes,
  the bound, the assumption, the (absent) schema transition and what stays
  open are recorded there (branch fix/d1-stuck-operation).

Code: `cmd/panel/service_operation_settle.go`, `service_operations.go`
(`reconcileInterruptedServiceOperationLocked`, shared with startup
recovery), `service_mutation_agent.go`. Tests:
`cmd/panel/d1_stuck_operation_test.go`, `web/tests/d1-stuck-operation.test.mjs`.

### The copy of a PostgreSQL database to another cluster is closed (candidate alpha.158, 5 December 2026)

- **`PG_COPY_CLOSED`** (panel, 409) and **`COPY_CLOSED`** (Agent): a
  verified refusal, decided before anything is read or changed. Reason:
  CelikPanel does not copy a PostgreSQL database to another cluster: the
  copy would read and load the database with the rights of PostgreSQL's
  administrator. Nothing was changed. Who acts: the server's administrator,
  on the server. Next action: make the database's user and the database on
  the other cluster (roles belong to a cluster) and load a dump of it there
  signed in as that user, not as postgres. CelikPanel keeps managing the
  database on the cluster it is on; the one made by hand is managed on the
  server. Nothing resumes by itself and nothing is sent again. The
  PostgreSQL page does not offer the copy; one line there says the same
  without "Nothing was changed.".
- **Before a switch, the source is not proved unchanged**
  (`PG_SOURCE_CHANGED`, `PG_SOURCE_UNKNOWN`): nothing was switched;
  CelikPanel's record still uses the source. Who acts: the administrator.
  Next action: remove the copy; then the server's administrator can move
  the database on the server as above.
- **Before the source is removed, it is not proved unchanged**
  (`PG_DROP_SOURCE_CHANGED`, `PG_DROP_SOURCE_UNKNOWN`): nothing was
  removed. The copy may already be in use (CelikPanel's record uses it
  after a switch) and hold what was written since, so the copy is not the
  one to remove. Who acts: the server's administrator, on the server. Next
  action: compare the source with the copy, carry over what only the source
  has, and remove the database there when nothing on the source is needed
  any more, keeping its cluster running until **Remove the source…** has
  recorded it; **Remove the source…** then records it. For that the Agent
  checks exactly that the copy exists and that the source is gone; a proof
  without write counters is sent to the Agent as an empty expectation,
  which never removes a source that still exists. The panel's refusal codes
  are the Agent's (`PG_DROP_` + its code: `COPY_MISSING` when the copy is
  gone, `CLUSTER_DOWN` when a cluster does not run).
- In both, a read that could not be made says "Try again" first. A proof
  whose stored write counters are all zero proves nothing (PostgreSQL
  discards its statistics after an unclean stop) and is refused as
  unknown. The checks compare the write counters and the catalogue's list
  of tables; rows are not counted again. They do not see a `TRUNCATE`, an
  unclean stop of PostgreSQL between writes, large objects, a table
  rewritten in place, changes of structure only, or sequence values: make
  sure nothing writes to the source before it is removed.

Code: `cmd/panel/postgresql_clusters_handlers.go` (`handlePGCopy`),
`cmd/agent/pg_move.go` (`CopyPostgreSQLDatabaseV1`, `pgSourceUnchanged`).
Tests: `cmd/panel/postgresql_clusters_handlers_test.go`,
`cmd/agent/pg_move_closed_test.go`, `web/tests/pg-clusters-alpha108.test.mjs`.

### A new server's webmail is the newest signed release (16 December 2026)

- **What a fresh install takes.** Installing webmail (Roundcube) takes the
  newest stable release on the line CelikPanel pins (today 1.6), chosen by
  the same rule as the update offer and accepted only when its signature
  verifies with Roundcube's signing key, the same check as an update. It
  never takes a draft, a pre-release or another line, and never anything
  older than the pinned release (1.6.22). With the network reachable, the
  update check right after the install has nothing to offer.
- **When the newer release cannot be used.** If Roundcube's release list,
  the newer archive or its signature cannot be fetched, or the signature
  does not verify, the pinned release is installed instead, accepted only
  with its pinned checksum; nothing else from the network is used. The
  reason is in the Agent's log (`journalctl -u celikpanel-agent`, lines
  starting `roundcube install:`; a refused signature reads `REFUSED
  Roundcube <version>: …`). Who acts: nobody for the install itself; it
  finished. Next action: when the Roundcube page later says a newer release
  is available, update from there; a `REFUSED` line repeated on a server
  whose clock and network are right is worth reporting to CelikPanel.
- An already installed webmail is not changed by this; it is updated, as
  before, only when the administrator confirms **Update to …**.

Code: `cmd/agent/roundcube_install_source.go`
(`fetchRoundcubeInstallArchive`), `cmd/agent/webmail_rpc.go`
(`installRoundcubeWith`, `roundcubeVersion`). Tests:
`cmd/agent/roundcube_install_source_linux_test.go`,
`web/tests/mail-profile-ui-contract.test.mjs`.

### A Node.js download is installed only when the publisher's signature verifies (D-054, 16 December 2026)

- **What every Node.js install checks.** Installing a Node.js line from the
  runtime drawer, a newer patch of an installed line, or the version the setup
  wizard chose all take the same path: CelikPanel fetches the release's
  `SHASUMS256.txt` and its signature `SHASUMS256.txt.sig` from nodejs.org, uses
  the list only when the signature verifies with a Node.js releaser's key built
  into this panel, and then checks the archive against that signed list. There
  is no fallback to an unsigned list. Each refusal says what happened, that
  nothing was changed and what to do, and the three are told apart:
  *could not be fetched* (a network problem: check that the server reaches
  nodejs.org, then try again); *the signature is wrong or was made by a key
  this panel does not know* (do not install Node.js from another source; if
  Node.js has added a releaser, a CelikPanel update brings the new key); *the
  archive does not match the signed list, is not on it, or a downloaded file is
  larger than any file Node.js publishes* (try again later; never from another
  source). Who acts: the administrator, in Components.
- **When a release is refused.** Nothing is installed: no other release is
  tried in its place, and what was installed before stays as it is. A release
  refused for its signature is not downloaded again, and the drawer does not
  call it available, for one day; updating the panel clears that. How work
  resumes: when Node.js publishes the next release, or after a panel update
  that brings a new releaser's key, the drawer offers the newer patch again.
- **Which lines are offered.** The three newest LTS lines (26, 24 and 22 on
  16 December 2026). Line 20 is no longer offered: it has been past its end of
  life since 30 April 2026, and its newest release is signed only with a key
  Node.js revoked as compromised on 9 December 2026, which this panel does not
  trust. A Node.js 20 runtime already installed is shown as before and keeps
  running; it is offered no newer patch. Who acts: the administrator, when
  convenient, moves its sites to an offered line.

Code: `cmd/agent/node_release_signature.go` (`verifyNodeReleaseSums`,
`nodeVerifiedSum`), `cmd/agent/node_release_keys.go`, `cmd/agent/runtime_rpc.go`
(`installNodeVerified`, `parseNodeLTS`), `cmd/agent/node_patches.go`,
`cmd/panel/service_operations.go` (`runNodeInstall`). Tests:
`cmd/agent/node_release_signature_test.go`, `cmd/agent/node_patches_test.go`,
`cmd/panel/node_release_signature_test.go`, `web/tests/node-signature.test.mjs`.

### A committed DNS server change whose last step waits (17 December 2026)

A DNS server change (Server -> DNS) commits first and then runs its last step:
opening DNS (port 53) in the firewall, or, for a PowerDNS that was taken over,
bringing its zones in line; then the component check. The Authoritative DNS
server card says which of two states holds, only after a run of that step has
ended still pending for that exact change (never while the step is still
running right after the commit):

- **The step waits for the server.** Reason: another change or the package
  manager was running, and an automatic attempt is still due. Who acts:
  nobody; CelikPanel runs the step again by itself (about 15 s, doubling to 5 min,
  at most 24 attempts, never beside another change) and Refresh state on the
  card tries it at once. How work resumes: the step finishes and the notice
  goes away by itself; the card reads the state again on its own while the
  notice is shown (a read only).
- **The step did not finish.** Reason: it failed for another cause, or every
  automatic attempt found the server busy. Who acts: the server's
  administrator. Next step: Refresh state on the card runs the step again.
  How work resumes: the notice goes away when the step has finished.

A new DNS server change first runs the pending step. If it is still pending,
the new change is refused with 409 `DNS_ENGINE_FOLLOW_UP_PENDING` (reason
`host_busy` only while an automatic attempt is due): nothing was started, and
the new change is started again once the step has finished. A change from
PowerDNS to BIND refused because PowerDNS serves a zone, record or key that
CelikPanel did not publish answers `DNS_ENGINE_CHANGE_NOT_COMMITTED` with
reason `pdns_authority_outside_manifest`: nothing was changed, PowerDNS keeps
answering, and the administrator adds that zone in CelikPanel or removes it
from PowerDNS, then starts the same change again.

Code: `cmd/panel/dns_engine_follow_up.go`, `cmd/panel/dns_engine_post_commit.go`
(`reconcileDNSEnginePostCommitLocked`), `web/src/components/DNSEngineCard.tsx`.
Tests: `cmd/panel/dns_engine_follow_up_test.go`,
`web/tests/dns-engine-follow-up.test.mjs`.

## Changing an account's user name (19 December 2026)

In source; nothing measured on an installed server. Read this before telling
someone how to change the name an account signs in with.

**Where.**
- The person's own name: My account → the card "User name" (`/account#username`),
  above Password. "Change user name" opens the panel's own window: the current
  name, the new name and the current password.
- An account someone manages: Users → the row's "Change user name". An
  administrator can change every account except an administrator's; a reseller
  only its own customers. The manager's password is not asked, as for the
  manager's password reset.

**The rule.** The same rule as when an account is made
(`internal/auth/validate.go`): 3 to 32 characters, English letters, digits, dot,
hyphen or underscore, beginning with a letter or a digit; "system" is kept for
the panel. Names are compared exactly as at sign-in: letter case counts, so a
change of letter case only is a change. Save is offered only when the new name
differs from the current one (and, for the own change, the password is filled);
Cancel changes nothing.

**After a change.**
- The new name shows at once: the card and the header read who is signed in
  again, without a reload.
- The next sign-in uses the new name; the old name signs in nobody and can be
  given to another account.
- Own change: the browser that made it stays signed in; every other session of
  the account ends. Manager's change: every session of the renamed account ends,
  also a "Log in as" session it had opened. Sign-ins waiting for their two-step
  code start again; the account's open CelikDBManager windows end.
- The account's activity gets one entry `user.rename` with the old and the new
  name ("changed a user name to …" / "bir kullanıcı adını … olarak değiştirdi").
  Earlier entries keep the name they were written with.

**While saving (D-033).** The fields and buttons are locked and a line says the
change is being saved and nothing else is needed. Who acts: nobody; wait. After
20 seconds, or when the answer is lost, the window says the result is not known
yet (not a failure) and the name is read again. Next action: look at the name;
if it is still the old one, try again. The own change carries one request
identity per press (D-029): a lost answer is asked again once with the same
identity and never changes the name twice.

**Refusals.** Every refusal changes nothing.

| Code | What the screen says (English / Turkish) | Who acts and the next action |
| --- | --- | --- |
| `account_username_invalid` (400) | "This user name cannot be used, so nothing was changed. A user name has 3 to 32 characters: …" / "Bu kullanıcı adı kullanılamaz; hiçbir şey değiştirilmedi. Kullanıcı adı 3 ile 32 karakter arasıdır: …" | The person: a name that keeps the rule; save again. |
| `account_username_reserved` (400) | "This user name is kept for the panel itself, so nothing was changed. Enter a different name." / "Bu kullanıcı adı panelin kendisine ayrılmıştır; hiçbir şey değiştirilmedi. Başka bir ad girin." | The person: another name. |
| `account_username_unchanged` (409) | "This is already the account's user name, so nothing was changed." / "Bu zaten hesabın kullanıcı adı; hiçbir şey değiştirilmedi." | Nobody; close the window. |
| `account_username_taken` (409) | "Another account already uses this user name, so nothing was changed. Enter a different name." / "Bu kullanıcı adını başka bir hesap kullanıyor; hiçbir şey değiştirilmedi. Başka bir ad girin." | The person: another name. Two changes racing for one name: one wins, the other gets this. |
| `account_username_wrong_password` (403) | "Your current password is not correct, so nothing was changed. Enter the password you sign in with." / "Mevcut parolanız doğru değil; hiçbir şey değiştirilmedi. Giriş yaptığınız parolayı girin." | The person (own change only): the password; wrong attempts are counted with the password change's. |
| `account_username_too_many_attempts` (429) | "Too many attempts, so nothing was changed. Wait a few minutes, then try again." / "Çok fazla deneme yapıldı; hiçbir şey değiştirilmedi. Birkaç dakika bekleyip yeniden deneyin." | The person: wait a few minutes. |
| `account_username_changed_elsewhere` (409) | "The account was changed somewhere else while this was being saved, so nothing was changed. Reload the page and try again." / "Bu kaydedilirken hesap başka bir yerde değiştirildi; hiçbir şey değiştirilmedi. Sayfayı yenileyip yeniden deneyin." | The person: reload and try again. |
| `account_username_request_invalid` (400) | "The request could not be read, so nothing was changed. Reload the page and try again." / "İstek okunamadı; hiçbir şey değiştirilmedi. Sayfayı yenileyip yeniden deneyin." | The person: reload and try again. |

A manager who may not manage the account gets the usual refusals of Users
(403 for a customer or a team member, 404 for an account that is not theirs).
Such an answer, or any other without one of the codes above, is never shown in
the server's own words: the window says the panel's sentence, and the server's
line, if any, sits under Details.
- 404: "This account is not one you can change now, or it no longer exists, so nothing was changed. Reload the page to see the accounts as they are now." / "Bu hesap şu an değiştirebileceğiniz bir hesap değil ya da artık yok; hiçbir şey değiştirilmedi. Hesapları şimdiki hâliyle görmek için sayfayı yenileyin."
- 403: "Your account may not change this user name, so nothing was changed. An administrator, or the reseller the account belongs to, can change it." / "Hesabınız bu kullanıcı adını değiştiremez; hiçbir şey değiştirilmedi. Bunu bir yönetici ya da hesabın bağlı olduğu bayi değiştirebilir."
- Anything else: "The user name could not be saved, so nothing was changed. Try again; if it keeps happening, the server's administrator can read the reason under Details." / "Kullanıcı adı kaydedilemedi; hiçbir şey değiştirilmedi. Yeniden deneyin; sürerse sunucunun yöneticisi nedeni Ayrıntılar altında okuyabilir."

**"Log in as".** Inside a "Log in as" session the account is the one signed in
as: My account changes that account's name and asks that account's password,
not the operator's; Users acts with that account's rights. The activity entry
names the operator and the account acted as.

**What keeps the old name.** Nothing on the
server is named after a panel account: site, FTP, SSH and database accounts are
named after the domain, and no password or path holds the name. A
subscription transfer request keeps the receiver's name exactly as the customer
typed it, also when that account is renamed later: the customer reads that text
in their own list, so changing it would tell them the account's new sign-in
name. The approver's window shows it as "The customer wrote: …" and nothing is
chosen from it: the approver picks the receiving account from the list and
checks it is the one meant (after renames the account that holds a name now
need not be the one the customer meant). Past records keep the name they were
written with: activity entries, notices already stored, transfer requests and a
transfer's record of the previous owner, and mail already sent. An
authenticator app keeps showing the old name as its label; the code still works.

**A freed name and the command line.** `celikpanel create-admin` with a name
that a customer or a reseller account now holds changes nothing and stops with
"a customer account holds this user name, so nothing was changed. Give the
command a different name, or rename that account in the panel first." (and the
Turkish sentence in the same line); it updates an account only when that account
already is an administrator. The account recovery by name sends its link to the
current holder's own verified address, so a freed name cannot send it to anyone
else.

Code: `cmd/panel/account_username_handler.go`, `cmd/panel/admin_cli.go`, `web/src/components/ChangeUsernameModal.tsx`,
`web/src/components/AccountPage.tsx`, `web/src/components/UsersPage.tsx`,
`web/src/lib/ownIdentity.ts`. Tests: `cmd/panel/account_username_handler_test.go`,
`cmd/panel/admin_credentials_test.go`, `web/tests/username-change-mounted.test.mjs`,
`web/tests/access-hold-runtime.test.mjs`.

### A step whose result CelikPanel could not confirm (finding D4-1, 19 December 2026)

During a Debian 13 first setup the mail profile's certificate sub-step stopped
once with "durable mail_tls_sync terminal state is uncertain: agent service
mutation response identity does not match the requested durable operation":
the Agent answered the step's Finish with another request's job, so the Panel
could not confirm its own result and stopped instead of guessing. A second
start succeeded. The screen had said "the server administrator checks the
reason above on this server", where nothing needed repair.

This state is an unknown result, not a verified failure. The failure keeps its
code (`mail_profile_install_failed`) and the step `result_unknown`; the reason
line is only a technical detail. Reason: CelikPanel could not confirm the result
of this step. Who acts: the owner. Next step: Review a revised plan and start
setup again (on Components, start the same installation again). How work
resumes: setup keeps what is finished and applies the step once more under new
identities; nothing on the server is to be checked or repaired for it. If it
stops at the same step a second time, the line under Technical details is for
the server's administrator or for support. The first setup's card, the
Components operation window (title "installation stopped") and the mail
profile's last-attempt line say this.

Only that exact cause gets this guidance: the Finish of `mail_tls_sync` answered
with a job of another identity. A lost Finish answer, a status read that failed
or disagreed, a job still active, other kinds (DNS, firewall), a recovery that
needs privilege, a busy host and a verified failure keep the guidance they had.
No result, durable rule or Agent behaviour changed; the Panel rule that turns
this answer into an unknown result is corrected separately in a later release.

Code: `cmd/panel/service_failure_guidance.go` (`serviceFailureResultUnconfirmed`),
`cmd/panel/mail_profiles.go` (`latest_attempt_unconfirmed`),
`web/src/lib/serverSetupGuidance.ts`, `web/src/components/ServerSetup.tsx`,
`web/src/components/ComponentOperation.tsx`, `web/src/components/OperationOverlay.tsx`,
`web/src/lib/componentOperationGuidance.ts`, `web/src/lib/mailProfileText.ts`.
Tests: `cmd/panel/service_failure_result_unknown_test.go`,
`web/tests/server-setup-install-failure.test.mjs`,
`web/tests/component-operation-guidance-runtime.test.mjs`,
`web/tests/mail-profile-text.test.mjs`.

## Webmail gets its address by itself (20 December 2026)

The owner (20 December 2026): the panel gives webmail (Roundcube) an address of
its own without being asked, and the owner can change it. It happens at the end
of the first setup's webmail step, after an install from Components (a mail
profile included), and, on a server that already has webmail without an
address, by itself after the update.

- **The name** comes only from the panel's own records: the mail host name
  saved in the panel's settings, otherwise `webmail.` + the parent of the
  panel's host name, and only when that parent is a domain the panel has a
  record of owning (the setup's main domain, or an infrastructure zone the
  panel's host name lies in). A two-label host name or a parent such as
  `com.tr` or `co.uk` is never used: the panel carries no public-suffix list.
  Never one of the panel's own names (its certificate names, the setup's panel
  domain and the system's host name). The same rule gives **Check** its
  suggestion. With no name, nothing is assigned: the card says why (**This
  needs you**) and its form asks for a name; Problems now has one warning line.
- **The work is the person's own**: the same read-only check as **Check**, the
  record added through the zone's own record editor where this panel serves the
  zone, and the same durable operation as the confirmed **Set up** (certificate,
  web server file, Roundcube's lines, proof). There is no second path, and an
  owner-edited web server file is kept as before. The panel writes a record
  by itself only into a zone of its own infrastructure or of a domain the
  administrator owns, never while the first setup is changing the server, and
  writes one audit entry per record it adds. A customer's or a reseller's zone
  is left to the owner (**This needs you**, with the records and **Copy**).
- **Before it starts anything** the worker reads the address, the owner's
  choice and the newest operation again under the same lease the person's
  request takes; if any of them changed or cannot be read, it releases the
  lease and starts and records nothing. A read that fails is never taken for
  "no address" or "not removed".
- **Waiting is not a failure.** The card says the reason first, who acts and
  the next action: nobody while DNS spreads, a zone on this server is busy,
  another change runs, an earlier try was interrupted or a result is not known
  yet (the panel looks again by itself and says when); nobody for the first
  day public DNS cannot be asked, then the server owner (check the server's
  internet connection and resolvers), with a Problems now line; the server
  owner when this server's own public IPv4 address cannot be read, when a
  record must be added at the DNS provider or into a customer's zone (the
  records with **Copy**), when the name points elsewhere, when ports 80 or 443
  are closed, when a record the panel added is not public after two hours,
  when the zone already holds another record for the name, after the second
  certificate refusal in a row, or when the panel's own record cannot be read.
  Only the owner's part is a Problems now line; its alert says "finishes by
  itself" only for a state the panel tries again. A firewall whose state
  could not be read is said on the card. The Components row of Roundcube says
  what the address waits for, or that webmail has no address, with the way to
  the card, and reads again by itself while the address is on its way; so does
  the setup's ready screen.
- **One voice.** While the automatic state is working, waiting or stopped, the
  card does not also draw the manual result line of the panel's own
  operation (the operation says `automatic`).
- **Bounds.** The certificate authority is asked only after the panel's own
  look-up sees the name reach this server; at most three requests a UTC day
  (only tries that reached the authority count, and the count survives a
  change of name), the next one 30 minutes, then two hours after a refusal,
  then the next day; at most three results that are not known a day. Look-ups
  slow from one minute to thirty, hourly after a day. A zone editor's passing
  refusal (busy, locked, too many requests, server error) is tried again at
  most six times, and a partly added set is completed without duplicates. A
  refusal that does not pass by itself (a kept web server file, a name in use,
  a web server that is not Nginx) stops the automatic way until the owner acts
  or webmail is installed again. No internal code is shown: the card words it.
- **Reading starts nothing.** The card, the row, the ready screen and Problems
  now only read; the one worker in the panel starts the work (D-024). Saving
  the mail host name wakes the worker.
- **The owner's choice wins.** An address he removed is recorded and never given
  again by the panel, across restarts and updates; the card says so and offers
  **Give webmail an address**. An address he set is never replaced. Where the
  panel waits for him, the card also offers **Leave webmail without an
  address** behind the panel's own confirmation; it is recorded like a
  removal and audited, and nothing on the server changes. Records the panel
  added to a zone stay there after a removal or a leave (D-022: the owner's
  zone is his); the leave window names the zone when the panel waits for the
  records it added to become public.
- **Recovery.** The worker's state is a record in `panel_settings`
  (`webmail_address_auto`, version 1) beside the owner's choice
  (`webmail_address_owner_choice`, version 1); no schema change. A choice
  record that is not exactly a known version reads as removed and the card
  says it could not be read; an unreadable worker record stops the automatic
  way with **This needs you**. The worker records the request id before it
  starts an enable; after a restart it carries on from the record; an enable
  a restart interrupted is first settled read-only by the existing recovery,
  and its end is then read (its own reason, **interrupted**). An operation row
  that is gone is a result that is not known, with a bounded wait. The
  panel's own enable never ends the owner's removal.
- **Licence and web server.** Where the licence closes the panel's actions,
  nothing is assigned (the same gate as the person's request). On a server
  whose web server is not Nginx, the server refuses with its stated reason and
  nothing is assigned.
