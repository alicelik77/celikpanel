# Resilient operation: architecture contract and implementation audit

*September 14, 2026 · [Türkçe](RESILIENCE-CONTRACT.tr.md) · D-025*

**Status: required direction and reviewed implementation plan, not completed capability.**
The owner requested an examination of the constitution and architecture after
repeated Frankfurt failures. Alpha80 corrects the observed BIND and rollback
faults; it does not complete this contract. No installed server is changed by
this document. Installed-panel updates remain user-initiated in CelikPanel.

> **Erratum on dates (recorded 2026-10-09).** Headings below, and some code comments,
> carry the labels 2026-10-10, 2026-10-11 and 2026-10-12 (also "10 Oct 2026" and so on).
> They are not calendar dates. The text was committed on 2026-10-08 and 2026-10-09
> (local time, UTC+3); the label was raised by one per round of work instead of being
> read from the clock. The labels stay, because entries cite each other by them
> ("merge of 2026-10-10"). Read each as the name of a round:
>
> - 2026-10-10: the first native measurement of settings writes and the work after it
>   (mail renewal, service actions, request identity). Committed 2026-10-09, 00:45-05:57:
>   `6746142ae`, `15818740a`, `874d12e43`, `faa5ef085`.
> - 2026-10-11: the second native measurement and its corrections. Committed 2026-10-09,
>   08:05-09:12: `76bef04b8`, `c523bbfd2`, `cfa329676`.
> - 2026-10-12: the final native round. Committed 2026-10-09, 09:12-13:06: `cfa329676`,
>   `47a28dad0`, `dd1710256`, `557b554eb`.
> - 2026-10-09 was used the same way earlier: the section "Database and mail
>   configuration: a file that could not be read is never an editor..." was committed on
>   2026-10-08 (`545b26337`).
>
> The evidence directories `set1-20261010`, `set2-20261011` and `set3-20261012` carry the
> same labels. They ran on 2026-10-08 21:18-22:15 UTC, 2026-10-09 03:29-04:49 UTC and
> 2026-10-09 07:00-08:46 UTC. Their names stay, because their checksum lists are sealed.
>
> Entries written after this note use the clock date. A section dated 10, 11 or 12 October
> 2026 that is not listed here is genuine. Sections of this document that carry a round
> label: "Corrections from the first native measurement of settings writes", "Mail
> certificate renewal and the Services page", "A state-changing request carries one
> identity", "Corrections from the second native measurement", "Corrections from the final
> native round".

## Finding

The privilege split between the unprivileged panel and root agent remains useful.
The missing boundary is between **permission to change a resource**, **knowledge
of its state**, and **availability of management and recovery**. Refusal to make
an unsafe change currently propagates into unavailable management in several
paths. Different components also interpret the same evidence independently.
More per-error exceptions will not establish a dependable operator.

The old constitution required security, simplicity, speed and flexibility. It
omitted explicit survival and recovery obligations. Its absolute formulations
also conflicted with later decisions: one UI path is not one recovery mechanism;
"only through the panel" cannot override native owner administration or recovery
when the panel is down; a minimal runtime is not a ban on an independent recovery
component. D-022 and D-024 described the intended direction but did not provide
complete executable boundaries or whole-lifecycle acceptance.

The same class was already recorded in the [August 26 incident](INCIDENT-2026-08-26-UPDATE-DNS-RECOVERY.md),
sections 5 and 6. This is also a process failure: documenting a lesson and fixing
one reproducer did not make the architectural obligation a release criterion.

## Source-grounded failure map

Baseline: Alpha79 incident evidence and Alpha80 source commit
`bd14d97efc5cfd19acd70ddf0edb9c6343317e2b`. References describe code or test
coverage; they do not assert an unobserved current fault on Frankfurt or Boston.

| Boundary | Observed mechanism | Required change |
|---|---|---|
| DNS state and ownership | `dnsEngineStateReceipt` mixes engine acquisition, publication generation/catalog, topology and mutation identity. Ordinary publication advances only some fields; whole-struct equality rejected it. [Writer](../cmd/agent/dns_engine_host.go), [ownership](../cmd/agent/dns_engine_ownership.go), [Alpha80 semantic check](../cmd/agent/dns_engine_ownership_publication.go). | Separate immutable acquisition identity from current publication evidence. Specify comparisons by role. Preserve exact-byte equality for a frozen journal or snapshot, not unrelated record roles. |
| TLS writer and snapshot reader | The Go issuer retained an operation receipt that the shell snapshot validator rejected as an unknown fourth file. [Issuer](../cmd/agent/panel_cert_issue_files_linux.go), [snapshot](../deploy/panel-tls-snapshot.sh), [incident](UPDATE-TLS-RECOVERY-INCIDENT.md). | One versioned artifact schema consumed by issuance, renewal, snapshot and restore; cross-version tests must use actual writer output. |
| Update checkpoints | A durable `active` phase spans both pre-mutation capture and later installed mutation. Several compatibility checks occur after coordinator stop. [Updater](../update.sh). | Explicit checkpoints describe installed-byte mutation, snapshot completeness, runtime verification and cleanup separately. Bind recovery decisions to the exact checkpoint and affected resources. |
| Capture and normalization | TLS normalization can change live permissions/ownership before capture and before the release-byte `mutation_started` flag. [Updater](../update.sh), [TLS helper](../deploy/panel-tls-snapshot.sh). | Observation and capture are read-only. Normalization is an explicit migration with a durable before-image and recovery checkpoint; its host changes cannot be labelled unchanged merely because binaries were not replaced. |
| Recovery implementation | The runner selects the failed target release and invokes its rollback script and checkers. Its own lock-parser defect disabled recovery. [Runner](../deploy/release-recovery-runner.sh), [rollback](../rollback.sh), D-001. | A separately versioned, minimal recovery executor and manifest contract that do not require executing arbitrary candidate lifecycle code. Retain a proven compatible predecessor until the new executor passes recovery drills. |
| Management availability | Initial Agent connection failure terminates panel startup before HTTPS begins. Update status also requires a compatible Agent. [Startup](../cmd/panel/main.go), [status](../cmd/panel/system_update_handlers.go). | Authenticated, narrowly scoped recovery/status remains available without the normal Agent or application migration succeeding. Never start unrestricted management against mixed schema/artifacts. |
| Unknown status | License absence, expiry and verification unavailability collapse into `can_use_panel=false`; first auth lookup also treats transport failure as no session. [License](../cmd/panel/license.go), [frontend auth](../web/src/App.tsx), [onboarding](../web/src/components/LicenseOnboarding.tsx). | Typed reasons and capability decisions; uncertainty cannot become a different diagnosis. Authentication or licensed mutation rights are not granted by missing evidence. |
| Workload lifecycle | Panel TLS capture suspends shared Certbot timers. Mail certificate deployment and firewall boot restore still invoke the Agent. [TLS helper](../deploy/panel-tls-snapshot.sh), [independence audit](OWNER-INDEPENDENCE.md). | Separate panel-only publication from native website/mail renewal and firewall boot operation. Test with management binaries absent, not merely idle. |
| Acceptance | Component tests, handoff fixtures and source-order assertions do not perform a complete failed installed update and automatic restoration with native services. [Recovery tests](../deploy/test-release-recovery-contract.sh), [handoff test](../deploy/test-release-recovery-rollback-handoff.sh). | Disposable-VM upgrade and fault drills using genuine prior-release state and real systemd, SQLite, TLS, DNS and workload probes. |

## Required invariants

### 1. The owner retains authority and working services

CelikPanel acts within an accepted owner operation. Native services continue
independently of panel availability and licensing. The agent must detect owner
changes; it cannot silently replace them with a cached preferred configuration.
A failed panel update must not stop native DNS, web, mail, database or cron
operation, or leave their independent renewal/boot mechanism suspended.

The supported fault model assumes the host can execute a trusted recovery
runtime, read its verified recovery material and authenticate the owner. Host
destruction, unreadable storage or lost authentication material cannot imply an
unconditional HTTPS guarantee. Record those dependencies and the applicable
external restore path; never weaken authentication to conceal their failure.

Authentication and least privilege remain mandatory. A recovery surface is not
a new general root API or a licensing bypass. Its status data must be bounded,
redacted and bound to the correct server and operation.

### 2. Evidence has a meaning and a lifecycle

Keep these concepts distinct in schemas and APIs:

- owner intent and the immutable accepted plan;
- authority/acquisition identity and its epoch;
- the current published configuration and its revision;
- an observation, its source/time and whether it is still usable;
- execution, verification and recovery results for the same operation.

Unknown, unavailable, absent, rejected and failed are different states. A timeout
is not proof of failure, success, license expiry, or permission to start again.
An installation step being completed does not establish current service health
or satisfaction of an external prerequisite.

Each durable record has one schema owner, explicit version/migration rules and
shared validators. Producers, readers and restorers agree on the fields and
allowed evolution. No "repair" copies one conflicting receipt over another merely
to make equality pass. A migration proves the relationship and preserves original
evidence until its result is verified.

### 3. Stop the unsafe action at its actual boundary

Admission and failure decisions name the affected resource/capability. A DNS
publication conflict blocks that publication; an uncertain entitlement blocks
the capabilities requiring fresh entitlement; an Agent outage blocks its
privileged actions. None alone justifies falsely diagnosing activation failure
or removing authenticated status and recovery.

Database migration or mixed binary state may require normal management to stop.
In that case independent recovery/status must remain available. Keeping that
surface alive is not permission to open the changing database with an unsafe
binary, release a mutation lock, or allow a competing operation.

### 4. Every mutation carries a recovery contract

Before changing a resource, define: exact identity and authorization, dependencies,
affected files/services, preconditions, observable checkpoints, compatibility
versions, recovery operation, and terminal proof. Discovery and preview are
read-only. Known incompatibilities are checked before avoidable downtime and
rechecked under the final mutation barrier. Metadata normalization is a mutation,
including permission or ownership changes. Capture its before-image durably and
record a recoverable migration phase before applying it. Snapshot capture must
not conceal a live migration inside a supposedly read-only validation step.

Recovery distinguishes at least: rejected before change; capture complete and
unchanged; partly applied; candidate verified; runtime verified; cleanup pending.
For every supported checkpoint, the executor must either resume the same accepted
operation, restore and verify its previous state, or retain evidence and expose
a concrete owner action through the independent recovery surface. Uncertain
restoration must not be reported as success.

The browser is an observer, not the authority for executing or abandoning work.
Retry policy is bounded, idempotent and tied to one operation. Retrying a known
transient read is different from rerunning a mutation whose outcome is unknown.
Automatic compensation is limited to the reviewed operation's effects; it cannot
undo later owner changes or unrelated successful operations. Retry exhaustion
produces a durable actionable state with the same operation, last verified
failure and next owner action. Repeated deterministic failure ends automatic
mutation attempts; the supported owner recovery path remains available.

### 5. Recovery must survive the candidate's failure

Introduce a stable recovery protocol and a minimal executor, separate from
normal application startup and from the candidate's update/rollback code. It
must verify trusted manifests, exact snapshots, schema compatibility, locks and
resource identities without depending on the license service or a working
candidate Agent. A UI and owner CLI consume the same contract.

This is a proposed migration, not permission to run another release's rollback
script today. Until implemented, the supported exact retained-release rollback
rules remain in force. A replacement executor may be activated only after proving
compatibility with existing snapshots and preserving a working predecessor.
Unknown manifest versions retain evidence and supported access; they are never
interpreted optimistically.

Keep the last verified usable release and its recovery material until candidate
runtime and recovery compatibility are established. Garbage collection is a
separate, retryable cleanup operation after those proofs.

### 6. Readiness, progress and access remain independent

Model execution, verification, recovery, connection and capability decisions
separately. The UI renders the reason and next action from the authoritative
state; it does not infer them from a route, spinner, HTTP success alone, or a
boolean permission. A subsystem recovering successfully clears only its own
recorded condition using new evidence for the same operation.

A layout or overlay load failure must leave a built-in recovery view. Navigation
availability and competing-mutation admission are different controls. Clear
instructions and an operation ID remain reachable after reload/reconnect.

The license verification policy is not changed by this contract: since D-039 a
panel in use checks about hourly and one successful check lasts up to seven days
offline (D-047 approves thirty days and a protection state, not yet implemented).
First align the typed decision and recovery capabilities with the actual enforced
policy; do not silently extend a lease to hide availability bugs. The historical
and current policy are reconciled in [MEMBERSHIP_LICENSING.md](MEMBERSHIP_LICENSING.md)
(30 October 2026). *(Corrected 2026-11-14: this paragraph said "one-minute", the
policy of alpha.64 to D-039.)*

## Implementation order and exit evidence

These are work items, not completed boxes. Prefer vertical, verifiable slices;
do not replace the entire product in one rewrite.

| Priority | Deliverable | Required acceptance |
|---|---|---|
| P0.1 | A reproducible native upgrade/automatic-rollback drill with real prior-release output; independent operation evidence capture. | First reproduce a known failed lifecycle using published artifacts in disposable VMs. A test must actually enter the restoration body, restart services, and inspect the result. Mocked systemctl or a child returning success is insufficient. |
| P0.2 | Typed access/observation and an authenticated recovery/status path independent of Agent and candidate startup. | Agent unavailable at initial startup and mid-operation; license verifier unavailable beyond current deadline; page reload and overlay load error. Same operation remains visible; no extra mutation or new privilege is admitted. |
| P0.3 | Stable recovery manifest/executor with explicit update checkpoints. | Inject failure at each checkpoint and during rollback; kill/reboot the recovery process; verify eventual supported terminal state and recoverable access without a developer-specific script. Prove old snapshot compatibility before activation. |
| P0.4 | Shared DNS/TLS artifact contracts and supported migrations. | Actual old/new issuance, renewal, record add/edit/delete, snapshot and restore producers compose. Normal revision changes pass; changed owner authority, malformed evidence and owner edits fail at the correct boundary. |
| P0.5 | Independent renewal and workload boot operation. | With management stopped/absent, DNS primary/secondary transfer, web request, DB transaction, mail delivery/authentication, cron, certificate renewal and firewall after reboot work for every claimed supported combination. |

### Acceptance register and change gate

The P0 identifiers above are the tracked work items. The summary was reviewed on September 26; dated trial notes below retain their original scope. The [current roadmap](../ROADMAP.md#where-we-are--september-26-2026) consolidates remaining work and dependency order:

| Item | Recorded status | Completion evidence |
|---|---|---|
| P0.1 | Partial â€” native old-release restoration passed at one checkpoint on Arch and Debian | [Unit-transition acceptance](../deploy/e2e/release-recovery/UNIT-TRANSITION.md) records real restoration and running old binaries after SIGKILL. The broader fault/workload matrix, consistent database semantics and signed candidate admission remain open. |
| P0.2 | Partial â€” typed access, Agent-independent startup observation and native recovery entrypoint implemented | [Access/observation acceptance](RECOVERY-ACCESS.md) and [independent runtime](RECOVERY-RUNTIME.md). Root/sudo status and recovery do not require Panel/Agent startup or licensing. [Native AJ](../deploy/e2e/release-recovery/BOUND-WORKER.md) proves a real worker kill, reboot during automatic recovery, verified rollback and matching CLI/authenticated HTTP/browser terminal results in a disposable Debian schema42-to42 fixture. [Native AK](../deploy/e2e/release-recovery/BOOT-WAIT.md) further proves real `starting` guidance in the root CLI and same-request timer retry to rollback. Other waits, prior-known-failure preservation through a native wait, HTTP/browser wait access, UI update-start admission, production signing and the full fault/access matrix remain open. |
| P0.3 | Partial â€” independent code/data, atomic publication and selected native recovery SIGKILL/reboot boundaries passed | [Independent runtime](../deploy/e2e/release-recovery/INDEPENDENT-RUNTIME.md) and [material acceptance](../deploy/e2e/release-recovery/RECOVERY-MATERIAL.md): three retained candidate files were unavailable; Arch payload_restored SIGKILL and Debian runtime_verified reboot automatically completed the same rollback. Selected-kit promotion now has a [separate source contract](RECOVERY-RUNTIME-PROMOTION.md) and [native acceptance record](../deploy/e2e/release-recovery/RUNTIME-PROMOTION.md). Separate Arch/Debian trials prove owner completion after an interrupted launcher transition and automatic application rollback after promotion. Failed earlier trials remain recorded; these bounded results do not close P0.3. [Forward completion material v2](RECOVERY-FORWARD-COMPLETION.md) has [scoped Arch/Debian native acceptance](../deploy/e2e/release-recovery/FORWARD-COMPLETION.md) after the database-ready checkpoint with three retained candidate files absent. [Isolated database migration material v3](RECOVERY-ISOLATED-DATABASE.md) now keeps normal updates active while the candidate migrates a separate copy, independently verifies it and atomically publishes it. Its [scoped native Q/R acceptance](../deploy/e2e/release-recovery/ISOLATED-DATABASE.md) includes a genuine Alpha64/schema38 baseline: Arch automatically rolls back with initial DB work preserved; Debian completes the real 38â†’42 migration and survives loss of three retained candidate files. Separate final-source R evidence verifies all old rows in 55 tables and the publication records. Separate [native WAL interruption evidence](../deploy/e2e/release-recovery/NATIVE-WAL.md) records one physical noncommit write boundary on populated schema38 in Debian and Arch, followed by same-operation automatic rollback. WAL evidence alone does not establish a successful populated 38â†’42 domain conversion. Subsequent [native exchange acceptance](../deploy/e2e/release-recovery/NATIVE-DATABASE-EXCHANGE.md) on Arch U and Debian W proves that conversion in the exchanged pair and automatic inverse-exchange rollback before the publication receipt, retaining all 55 old tables and every cut-time row. Earlier inconclusive Debian U/V attempts remain preserved. The separate [Debian X two-fault acceptance](../deploy/e2e/release-recovery/NATIVE-EXCHANGE-RECOVERY.md) then resets the VM at native rollback payload_restored after an actual exchange cut. The first boot invocation fails while systemd is starting; the existing watchdog retries and completes the same rollback, retaining all 99 cut-time rows. The failed invocation is preserved. This is eventual recovery, not uninterrupted service or power-loss durability. The subsequent [Arch Z acceptance](../deploy/e2e/release-recovery/NATIVE-EXCHANGE-RECOVERY.md#z-arch-native-acceptance) passes the same two-fault boundary: two early boot failures are preserved, the existing timer completes the same rollback, and all 100 old rows remain unchanged. Z also records the baseline kernel package upgrade and different running kernel after reset; firewall/VPN readiness is not claimed. The earlier Y preparation-only failure is retained and is not counted as a native fault trial. This does not close the remaining fault/workload matrix. [WAL and populated SQL prerequisites](../deploy/e2e/release-recovery/WAL-FIXTURE.md) separately record controlled-writer and private-copy tests; they are not native acceptance. The earlier v2 trials do not establish this new boundary. The full checkpoint matrix, signed admission, incomplete-capture data independence, metadata transitions and cleanup remain open. |
| P0.4 | Partial - shared DNS/TLS contracts and independent DNS observation; selected Agent-mediated recovery plus bounded protected owner-CLI inverse slices | [Mail contract](MAIL-CERTIFICATE-ARTIFACT.md), [DNS contract](DNS-ENGINE-ARTIFACT.md) and the [DNS trial index](../deploy/e2e/dns-kill-matrix/README.md) retain exact producer, owner-edit and fault evidence. A [terminal BIND V3 deletion](../deploy/e2e/dns-kill-matrix/NATIVE-BIND-V3-DELETION-TERMINAL-20260926.md) passed with an authoritative parent on the peer. Bounded Debian owner-CLI evidence now covers external PowerDNS adoption, rollback of a managed PowerDNS-to-BIND switch, and one static running-BIND adoption rollback. Other inverse kinds and platform/topology variants, native interrupted cleanup beyond these slices, complete producer/restore transitions, parentless peer deletion proof and the full DNS fault matrix remain open. P0.4 remains open. |
| P0.5 | Partial — scoped firewall/mail independence and native DNS serving after reboot | [Firewall](../deploy/e2e/release-recovery/FIREWALL-UPDATE.md), [mail enrollment without management](../deploy/e2e/release-recovery/MAIL-ENROLLMENT-MANAGEMENT-ABSENT-BE.json), [standalone PowerDNS reboot](../deploy/e2e/dns-kill-matrix/NATIVE-PDNS-MANAGEMENT-ABSENT-BOOT-20260925.md) and [BIND pair fault/reboot](../deploy/e2e/dns-kill-matrix/NATIVE-BIND-PAIR-TARGET-STAGED-20260926.md) provide bounded evidence. Complete native wizard/enrollment acceptance, old application rollback compatibility, cross-engine DNS combinations, Arch mail and the full workload/absence matrix remain open. Management-disabled, executable-absent and complete-removal conditions are distinct; no general removal claim is made. |

P0.4 native DNS fault evidence now includes seven scoped standalone BIND cells. Six Debian 13 cells used a real managed PowerDNS source at source-stopped, target-started and rolled-back before/after-write boundaries. A separate [Arch target-staged/before-write cell](../deploy/e2e/dns-kill-matrix/NATIVE-BIND-TARGET-STAGED-ARCH-20260925.md) used a proved uninitialized source. Every trial proved exit 137, same-request Agent-mediated convergence to BIND, authoritative UDP/TCP answers and 30 seconds of Agent/Panel/DNS post-recovery health. See the [DNS kill-matrix reports](../deploy/e2e/dns-kill-matrix/README.md). The persisted DNS switch journal v1 and recovery probe v1 are unchanged. These cells do not prove uninterrupted DNS during the cut, pre-existing source restoration on Arch, paired-peer behavior, reboot/power-loss recovery, owner-edit safety or an Agent-independent inverse; P0.4 and the remaining runnable matrix remain open.

The [PowerDNS pre-retry native observation](../deploy/e2e/dns-kill-matrix/NATIVE-PDNS-PRE-RETRY-OBSERVATION-20260925.md)
separates ordinary Agent startup from the same-request recovery RPC. At the
`rolled-back:before-write` kill boundary, the first observation after Agent
restart was valid but indeterminate: PowerDNS was active, the engine state
receipt was absent and the ledger was failed/interrupted. Two later retries
converged forward. This is scoped evidence that post-retry success cannot
be counted as independent startup rollback. Result v1 adds an optional harness
field; persisted DNS and probe schemas do not change. Agent-independent
inverse execution and owner-native terminal recovery remain open under P0.4.

The [managed-source pre-retry native trials](../deploy/e2e/dns-kill-matrix/NATIVE-DNS-PRE-RETRY-SERVING-20260925.md)
resolve that observation for a source with existing state and ownership
receipts. At the same `rolled-back:before-write` BIND boundary, ordinary
Agent startup restored and verified the prior PowerDNS state, exact failed
ledger verdict and retired journal before any retry. A second trial proved
authoritative UDP/TCP DNS answers at that point. The same request then
converged forward to BIND. This is scoped Agent-mediated startup rollback,
not Agent-independent recovery or continuous-service proof; P0.4 stays open.

Every PR changing lifecycle, persisted evidence, access gates, recovery or native
service ownership must cite affected P0/invariants, before/after behavior,
compatibility and rollback implications, and exact acceptance evidence. A change
cannot mark a P0 complete without the evidence listed here. Missing native fault
coverage blocks a claim of supported lifecycle resilience. Emergency corrections
must record the incident, narrowly affected contract, tests and remaining risks
in the PR and release notes; the unresolved register remains open. This manual
review gate is required now; an automated whole-lifecycle CI gate is not yet built.

New feature expansion must not be used to bypass these unresolved foundation
items. An emergency incident correction may still ship with its narrow evidence
and limits, but it cannot mark the foundation complete. Alpha80 is such a scoped
correction, not proof of the full contract.

The [systemd transition correction](RECOVERY-RUNTIME.md#deferring-recovery-during-an-operating-system-transition)
adds a bounded dispatch deferral and preserves the same pending operation and
previous failure evidence. It also prevents read-only final proof from dispatching
recovery for pending markers. Local contracts pass. The fresh
[AB Arch native drill](../deploy/e2e/release-recovery/NATIVE-EXCHANGE-RECOVERY.md#ab-changed-runner-completes-the-native-arch-recovery-reboot)
now verifies two boot deferrals followed by same-operation automatic rollback,
zero postboot recovery failures and all 102 old rows retained across 55 tables.
The separate [AD Debian drill](../deploy/e2e/release-recovery/NATIVE-EXCHANGE-RECOVERY.md#ad-changed-runner-completes-the-native-debian-recovery-reboot)
now verifies one boot deferral, same-operation automatic rollback, zero postboot
recovery failures and all 100 old rows retained across 55 tables. This closes
that changed-runner Debian boundary, not P0.1â€“P0.3 in full. Browser-specific
waiting guidance is now implemented with
[compatible optional observations](RECOVERY-ACCESS.md#operating-system-transition-guidance-2026-09-16);
its fresh native worker-to-UI binding acceptance and the wider matrix remain open.
Earlier X/Z failures,
inconclusive AA and preparation-only AC remain preserved.

The [bounded dispatch implementation](RECOVERY-DISPATCH-BUDGET.md) closes the
unbounded child-retry source gap with three persisted automatic admissions per
snapshot and explicit owner continuation. Shell/Go contracts passed. The scoped
AL native result follows; publication-edge faults and browser-specific guidance
remain open under P0.2/P0.3. Prior AJ/AK evidence does not validate this policy.

[Debian AL dispatch-budget acceptance](../deploy/e2e/release-recovery/DISPATCH-BUDGET.md)
now proves the new selected kit preserves three interrupted reservations across
one reboot, stops further automatic children and admits one explicit owner retry
to verified rollback. This closes that scoped native case; publication-edge
power loss, browser exhaustion guidance and the rest of P0.2/P0.3 remain open.

## Fault matrix

The VM fixture must start from a released installation with real state: populated
DNS catalog and native secondary; issued and renewed certificates with retained
history; a real panel database; active sample workloads; native renewal schedules.
Exercise update and rollback with failure before/after each durable checkpoint,
process termination, reboot, disk-write failure, package-lock contention,
Agent/API loss, license/DNS-provider unavailability, owner edits, and TLS renewal
racing the update. Include both ordinary UI flow and supported owner recovery.

For each case record the exact versions, phase/operation IDs, injected fault,
installed artifacts, database and workload evidence, management/recovery
availability, timers/units, owner changes and terminal outcome. Assertions must
check no duplicate mutation, no lost evidence or later owner change, no false
completion, and no unrelated workload lifecycle change. A test that cannot obtain
required evidence is inconclusive, not passed. Recovery time bounds must be
measured and set per supported operation; no invented universal uptime guarantee.

## What this review changes now

The constitution, D-025 and product principles make these requirements explicit
and resolve contradictory older wording. The original source audit and exit
matrix established the work; the acceptance register above records subsequent
implementation and its evidence. The independent recovery executor and access
path now have scoped implementations. Their full acceptance, artifact-schema
migration and native renewal migration remain open P0 work. The owner-operated
Frankfurt rollback and Alpha80 incident fixes are recorded separately in the
incident and release notes.

[Arch AN acceptance](../deploy/e2e/release-recovery/DISPATCH-BUDGET.md#arch-an-acceptance)
now passes the same three-admission exhaustion and explicit-owner continuation
boundary with the exact AL candidate. The earlier AM observer failure remains
inconclusive and retained. Repeated boot-wait publication is distinguished from
unchanged-wait preservation. This closes the scoped Arch budget case, not the
publication-edge, browser-guidance or full P0.2/P0.3 matrix.


[Bounded recovery owner guidance](RECOVERY-DISPATCH-BUDGET.md#compatible-pause-guidance-2026-09-22)
now has a compatible producer/reader contract and bilingual UI/CLI behavior.
Local cross-layer and browser-fixture checks pass. This does not close P0.2:
new-hint native acceptance and authenticated access with Panel stopped still need
proof. Existing AL/AN native dispatch evidence is not relabeled as that proof.

[Debian AO native acceptance](../deploy/e2e/release-recovery/DISPATCH-BUDGET.md#debian-ao-native-pause-guidance)
now proves the new exact-status pause hint reaches the selected CLI in EN/TR after
three interrupted native attempts, and retained stale guidance loses to verified
rollback after one owner continuation. Old binaries are restored and authenticated
HTTP agrees afterwards. This closes native Debian hint-to-CLI acceptance; it does
not close browser access while Panel is stopped or the full P0.2/P0.3 matrix.


[Debian AP independent browser acceptance](../deploy/e2e/release-recovery/DISPATCH-BUDGET.md#debian-ap-independent-owner-browser-acceptance)
now verifies the installed recovery reader while both normal Panel and Agent are
stopped. An owner SSH tunnel serves the actual exhausted-operation observation
in EN/TR desktop/mobile, with temporary-code authorization and no budget change.
Subsequent supported owner continuation restores baseline services and matching
CLI/authenticated HTTP results. This closes that Debian fallback boundary only;
automatic normal-address access, Arch/historical-launcher compatibility and the
remaining P0.2/P0.3 fault matrix stay open. The earlier local-only statement above
is superseded for this exact AP boundary, not relabeled as full access acceptance.


[Debian AR owner-interruption acceptance](../deploy/e2e/release-recovery/DISPATCH-BUDGET.md#debian-ar-interrupted-owner-continuation)
now proves a supported owner continuation can be killed after its admission,
remain honestly paused without replenishing automatic slots, and finish the same
rollback after a second explicit owner command. Both owner receipts and the three
automatic receipts remain; restored baseline processes and authenticated HTTP/CLI
agree. This closes that Debian admission-cut boundary only. Failed continuation,
Arch, other checkpoints and the remaining P0.3 matrix stay open.

[Arch AU firewall acceptance](../deploy/e2e/release-recovery/FIREWALL-UPDATE.md#arch-automatic-rollback-and-boot-au)
now verifies the actual update-unit publication cut, automatic rollback and a
new native boot. P0.5 remains partial. AU also exposed a separate P0.2 observation gap:
the baseline Agent caches a failed initial platform probe as permanent update
unsupported status. Read-only detection later succeeds, but only restarting that
Agent refreshes it. Source correction and same-process transition tests are
required; the fixture restart does not close this gap.

[Fresh update platform observation](UPDATE-PLATFORM-OBSERVATION.md) fixes the
process-wide admission cache exposed by AU. Same-process failure/readiness and
ready-to-invalid Start tests pass under race detection. No durable schema changes
or automatic update retry are introduced. Corrected-candidate native startup
acceptance and the broader P0.2 matrix remain open.

[Shared mail certificate artifact v1](MAIL-CERTIFICATE-ARTIFACT.md) now removes
Agent coupling from receipt/pending/lineage parsing and certificate verification.
Actual Alpha81 producer bytes remain exact in the new shared and Agent readers.
This advances P0.4/P0.5 groundwork only; the native renewal consumer, hook migration
and management-absent renewal acceptance remain open.

The [shared descriptor reader](MAIL-CERTIFICATE-ARTIFACT.md#shared-descriptor-reader)
now serves actual Agent mail certificate reads without an Agent dependency. It
preserves historical file trust and rejects observed concurrent owner selection
changes without rewriting them. Native deployment/reload and renewal absence
acceptance remain open; no new artifact version or installed migration is claimed.

[Arch AV forward update and boot](../deploy/e2e/release-recovery/PLATFORM-UPDATE-AV.md)
now passes with the exact candidate helper/unit, retained owner enablement, policy,
unrelated table and HTTPS. The corrected Agent also changes from a native starting
refusal to a ready update check in the same PID/start/invocation after boot. This
supersedes the scoped open Arch-forward/same-process items above, not the remaining
P0.2/P0.3/P0.5 matrix, production UI/trust or independent renewal acceptance.

[Shared certificate publication exclusion](MAIL-CERTIFICATE-ARTIFACT.md#shared-publication-exclusion)
now uses the historical fixed flock identity outside Agent code, supports bounded
waiting and refuses replaced/owner-modified locks without normalization. Actual
Agent calls use it; root cross-process death/exclusion tests pass. This advances
P0.4/P0.5 shared-contract groundwork; native renewal publication, outer mutation
exclusion, hook migration and management-absent acceptance remain open.

[Shared native Certbot reader](MAIL-CERTIFICATE-ARTIFACT.md#shared-native-certbot-source-reader)
now supplies both actual Agent source paths from the same confined live/archive
implementation. Existing chain/lifetime/purpose checks remain in the caller, and
its adversarial source tests pass. This removes another P0.4/P0.5 duplication risk;
it does not activate a native renewal hook or close management-absent acceptance.


[AX mail acceptance](../deploy/e2e/release-recovery/MAIL-CONTRACT-AX.md) now proves
real shared-contract renewal, retained native TLS after an orderly Debian reboot,
and preservation of an owner-selected certificate plus pending work after replay
of a completed renewal. P0.4/P0.5 evidence is partial: renewal still invokes Agent
code; independent helper enrollment, retries, hook migration and removal remain
open. No installed owner panel was changed.


The [accepted mail TLS plan](MAIL-CERTIFICATE-ARTIFACT.md#shared-accepted-mail-tls-plan)
now has one v1 contract shared by actual Agent production and recovery readers.
Actual Alpha81 empty/SNI producer bytes are preserved exactly. Parsing accepted
intent does not establish current health or authorize native helper mutations;
the independent renewal transaction and its native acceptance remain open.


[Shared immutable mail publication](MAIL-CERTIFICATE-ARTIFACT.md#shared-immutable-publication)
now serves the actual Agent producer and preserves observed owner changes to
staged material/current selection. The [AY native trial](../deploy/e2e/release-recovery/MAIL-CONTRACT-AY.md)
passes real renewed TLS, orderly boot and owner-drift replay with this producer
and the shared accepted-plan reader. No schema migration or independent renewal
helper is claimed; Agent commit/recovery and service convergence remain required.


[Mail recovery cleanup](MAIL-CERTIFICATE-ARTIFACT.md#recovery-cleanup-shares-the-artifact-contract)
now uses the shared complete-generation validator rather than receipt-only
removal. Observed owner changes, selected generations and extra files remain
intact. Component/race evidence advances P0.4; no new native interrupted-recovery
or independent renewal claim is made.


[Retained AY owner-reviewed cleanup](../deploy/e2e/release-recovery/MAIL-CLEANUP-AY.md)
adds real native evidence for the shared cleanup path: refusal preserves owner
files, explicit owner resolution allows exact cleanup, and native mail/queued
renewal remain intact. This controlled uncommitted stage does not establish
crash/startup recovery or full P0.4/P0.5 completion.


[Shared host exclusion](HOST-MUTATION-EXCLUSION.md) now serves actual Agent
observation and the independently built recovery checker. It refuses replaced
or malformed lock evidence without normalization or FIFO waits, preserves the
existing outer flock identity, and proves inherited exclusion without releasing
it. Native-filesystem component/process and standalone-checker tests pass. Native
renewal enrollment/runtime initialization and the full P0.3-P0.5 matrix remain open.


[Native mail configuration sharing](MAIL-CERTIFICATE-ARTIFACT.md#shared-native-mail-configuration-contract)
now gives actual Agent producers and retained-plan comparison one tested contract,
with historical Alpha81 byte fixtures and owner-change/missing-observation tests.
This advances P0.4; configuration comparison is not renewal authority or service
health. Agent-independent renewal and the full P0.5 absence matrix remain open.


The shared Dovecot dialect observation now accepts the implemented 2.3/2.4
syntax only after a successful version command. Missing, malformed and failed
observations are unknown; an observed unimplemented version is unsupported.
Neither becomes an assumed 2.4 host. Actual TLS preflight stops before snapshot,
map preparation or configuration mutation; direct TLS and virtual-mail writers
also require verified dialects. Retained-plan readback cannot certify an unknown
dialect. Native configuration bytes and on-disk schemas are unchanged. Component
race tests cover nonzero exit with plausible output, empty/malformed/unsupported
observations, preserved untouched outcome, no later command, no raw-output leak,
and successful 2.3/2.4 parsing; existing mail tests and vet pass. Native acceptance
is still pending at this source stage. Other version probes and the full
independent renewal transaction remain open.


[Subsequent AY native dialect acceptance](../deploy/e2e/release-recovery/MAIL-DIALECT-AY.md)
now verifies the shared host lock and native retained-plan readback on the exact
current source. A real failing version executable prevents configuration work;
configuration, ledger, queued renewal and trusted SMTP/IMAP leaf stay unchanged.
This closes the bounded native observation check, not independent renewal,
complete effective native configuration verification or crash recovery.


[Shared service mutation ledger](SERVICE-MUTATION-LEDGER.md) now puts actual
Agent producers and independent recovery readers behind one v1 artifact contract,
including every direct-publication receipt and active-pointer invariant. Old
producer bytes are retained as compatibility fixtures; unreadable oversized
writes are refused before staging. This advances P0.3/P0.4. It does not establish
host idleness by itself or complete native independent renewal and fault acceptance.

### Mail renewal pre-publication observation (2026-09-22)

The [current-configuration barrier](MAIL-RENEWAL-OBSERVATION.md) connects the
shared native observation to actual initial issuance and queued renewal. Owner
configuration disagreement/unknown observation now stops before certificate
staging; pending source and existing native settings are retained. No persisted
schema migration. Post-publication owner-safe recovery and independent renewal
remain open; this bounded change does not close P0.4/P0.5.

### Mail renewal admission authority (2026-09-22)

Actual queued renewal now uses the [scoped manager](MAIL-RENEWAL-OBSERVATION.md#scoped-unattended-admission-2026-09-22)
instead of acquiring the general recovery singleton. It cannot clean or recover
unrelated work, assume an interrupted job failed, take over another historical
owner or prune unrelated history. The existing host/publication locks and v1
ledger remain shared. This advances P0.5 admission isolation; it does not ship an
independent renewal binary or close native interrupted recovery acceptance.

### Mail certificate activation boundary (2026-09-22)

Scoped renewal and exact selected-version recovery now use
[reload-only activation](MAIL-RENEWAL-OBSERVATION.md#reload-only-renewal-and-selected-version-recovery-2026-09-22).
They observe current accepted configuration and active services, preserve owner
edits, and do not reapply historical mail settings or start stopped services.
The v1 records are unchanged. An interrupted initial configuration transition
without an adequate before-image remains an explicit owner-recovery gap;
independent renewal and full P0.4/P0.5 acceptance are not complete.


BB native mail acceptance now verifies scoped reload-only renewal, postboot
SMTP/IMAP continuity, and same-request recovery after a controlled publication
fault and explicit owner resolution. Owner edits and unknown activation remain
preserved. See [bounded evidence](../deploy/e2e/release-recovery/MAIL-CONTRACT-BB.md).
This does not close P0.3/P0.4/P0.5 or establish power-loss/independent renewal.


Pending mail renewal acknowledgement now requires the exact selected receipt's
successful published ledger job under common host/publication locks. Matching
certificate bytes alone cannot erase interrupted activation; different-host,
foreign/unknown work and newer queues are retained. No schema migration or
implicit general recovery. Native acceptance is tracked separately in
[renewal observation](MAIL-RENEWAL-OBSERVATION.md); P0.3/P0.5 remain partial.


A [separate mail renewal entry](MAIL-RENEWAL-EXECUTOR.md) now builds from the shared
implementation with only scoped queue/process actions and restricted supervised
native probes/reloads. It does not ship enrollment, hook/unit migration or change
installed services. Native acceptance, retained ownership/runtime prerequisites
and independent interrupted recovery remain separate P0.3/P0.5 work.


The independent mail entry now prepares an absent volatile runtime directory only
after existing durable enrollment is observed. Existing owner paths and pending
work on uncertainty are preserved. See [executor runtime](MAIL-RENEWAL-EXECUTOR.md#volatile-runtime-after-reboot).
There is no persistent schema transition or general recovery admission. Native
postboot evidence, enrollment/migration and remaining P0.5 acceptance stay explicit.

[BD/BE native runtime acceptance](../deploy/e2e/release-recovery/MAIL-RUNTIME-BE.md)
now verifies postboot same-leaf acknowledgement and new-leaf renewal with installed
management absent, empty-queue no-op, and owner-modified runtime preservation.
Scheduling/enrollment and independent interrupted recovery remain open.

[BE native scheduling evidence](../deploy/e2e/release-recovery/MAIL-KIT-BE.md)
now proves the actual hook, service sandbox, timer-triggered new-leaf publication
and automatic new-leaf deployment after reboot, with installed management absent.
Production enrollment/rollback and independent interruption recovery remain open.

[BE selected-renewal recovery](../deploy/e2e/release-recovery/MAIL-SELECTED-BE.md)
adds actual post-selection SIGKILL acceptance without installed management.
The independent helper preserves an owner-stopped service and unmodified
ledger/queue, then completes the same request after explicit owner resolution.
A second kill/reboot is recovered automatically by the native timer with the
same retained operation, preserved native settings and matching trusted SMTP
and IMAP listeners. Production enrollment, pre-selection interruptions, bounded
renewal retries and power-loss acceptance remain open; P0.3/P0.5 remain partial.

[BE mail recovery budget](../deploy/e2e/release-recovery/MAIL-BUDGET-BE.md)
now binds the independent selected-operation retry limit to the existing durable
attempt field: native failed reload consumes attempt two; an automatic boot
retry consumes attempt three; another automatic-mode call and a wrong-owner
request preserve exact evidence without another reload. Explicit owner
resolution/continuation completes attempt four for the same request. This is
P0.3/P0.5 evidence for that boundary, not production enrollment, pre-selection
retry, general Agent recovery or the full workload matrix.

### Native mail enrollment capture (2026-09-22)

P0.3/P0.5 now have a private [transition and before-image contract](MAIL-RENEWAL-KIT.md#native-enrollment-before-image-contract-2026-09-22).
Actual inherited-lock/SIGKILL component tests preserve native files and retained
owner evidence. This is preparation only: no dispatcher, timer enrollment or
rollback is enabled, and complete native update/power-loss acceptance stays open.

[Debian BE capture evidence](../deploy/e2e/release-recovery/MAIL-CAPTURE-BE.md)
records these process tests under the native kernel with unchanged running mail
workloads. It does not establish native enrollment or power-loss recovery.

### Native mail file compensation (2026-09-22)

The private [file transition contract](MAIL-RENEWAL-KIT.md#native-file-transition-and-inverse-exchange-2026-09-22)
adds durable inode plans, retained old files and monotonic rollback intent for
P0.3/P0.5. Process interruption tests cover publication and compensation, including
an interruption during rollback itself. Production schedule activation, recovery
dispatch, removal and the complete native update/workload matrix remain open.

[Debian BE native file compensation](../deploy/e2e/release-recovery/MAIL-FILES-BE.md)
now verifies actual hook/service exchange, a second kill during inverse exchange,
original inode restoration and unchanged trusted mail workloads. The initial
test-driver refusal is retained. Loaded-unit activation and whole-update acceptance
remain open.

[Debian BE loaded-schedule acceptance](../deploy/e2e/release-recovery/MAIL-LOADED-BE.md)
now proves actual daemon-reload in both directions, two process interruptions,
same-operation recovery and matching native ExecStart generations. Native timer
preferences and trusted mail workloads were preserved. Bootstrap, production
dispatch, historical application rollback and power-loss acceptance remain open.

### Failed mail renewal retry admission (2026-09-22)

P0.3/P0.5 now bound scoped terminal-failure retries at fresh, locked durable
admission using the existing v1 Attempt counter. Three automatic executions are
followed by retained failure and owner guidance; one exact root-owner retry
consumes another attempt without resetting the budget. No new operation or
selected recovery is authorized by this command. See [contract](MAIL-RENEWAL-KIT.md#failed-operation-retry-admission-2026-09-22).
Pre-selection interruption recovery, cross-build adoption, production enrollment
and the full native acceptance matrix remain open.

[Native failed-budget evidence](../deploy/e2e/release-recovery/MAIL-FAILED-BUDGET-BE.md)
proves real native configuration refusal across three helper processes, automatic
budget exhaustion, wrong-owner rejection and exact owner continuation to trusted
mail listeners. Timer dispatch, preselection interruption and production enrollment
are not established by that drill.

### Shared DNS engine evidence roles (2026-09-22)

P0.4 now uses one [v1 producer/reader and role contract](DNS-ENGINE-ARTIFACT.md).
Actual Alpha81 acquisition and add/edit/delete producers compose byte-for-byte
with the new shared reader. Engine tenure/owner/pair direction remains separate
from publication generation/catalog evolution; live tree proof is still required.
A durable split-schema migration and the full native producer/restore matrix
remain open; this source refactor does not perform an installed migration.

### Initial mail unit load boundary (September 22)

P0.3/P0.5 now distinguishes initial unit loading from activating renewal. A
separate bound bootstrap receipt proves only disabled/inactive loaded units;
inverse reload proves native absence after exact file compensation. Shared
observation accepts a missing native unit only with complete absence evidence,
not a failed command alone. Component process-kill and owner-change coverage is
recorded in [the mail renewal contract](MAIL-RENEWAL-KIT.md). Native enrollment,
timer activation and historical application rollback remain open.

### Native mail enablement identity (September 22)

P0.3/P0.5 now gives initial native enablement a separate inode-bound plan and
inverse. Exact publication cannot overwrite an owner link, and file compensation
is blocked until that enablement has been inversely restored. Both directions
require an inactive native schedule and verified daemon-reload. This remains a
private component; missing-parent publication, timer activity and production
admission are not established. See [the contract](MAIL-RENEWAL-KIT.md).

### Initial timer activity and bounded inverse (2026-09-22)

P0.3/P0.5 private activity/v1 binds fixed native start/stop to the exact initial
file/load/enablement chain with three durable attempts per direction. Owner
changes and unknown outcomes are preserved; activity inverse precedes enablement
and file inverse. [BE native evidence](../deploy/e2e/release-recovery/MAIL-ACTIVITY-BE.md)
proves real start/stop and double process interruption. An initial missing-parent
fixture failure is retained; automatic renewal success and production enrollment
remain open, alongside historical rollback compatibility and native fault matrix.

### Retained shared timer parent (2026-09-22)

P0.3/P0.5 now durably stages and publishes an absent shared systemd wants parent
under private parent/v1, preserving existing metadata/content and retaining the
shared directory after compensation. [BE native evidence](../deploy/e2e/release-recovery/MAIL-PARENT-BE.md)
proves missing-parent publication, automatic no-work execution without management
and double process-cut inverse. Private ledger/group bootstrap, actual renewal,
production admission, historical rollback and the full matrix remain open.


### Mail renewal before-image admission — September 22

P0.3/P0.5 now have an immutable `celikpanel-mail-renewal-before/v1` record for new
renewals, written before their active ledger admission. A shared read-only
selection identity binds actual prior selected material and detects equal-byte
owner replacement. The existing v1 request identity is checked against actual
prior native producer output, not only a mirrored formula. Tests cover owner
changes, unknown evidence, three real writer SIGKILL boundaries and durable
before-image/ledger ordering. Missing historical evidence remains missing: no
active operation is retrospectively enrolled. Native pre-selection recovery and
full production enrollment still require acceptance; all P0 items remain open.


### Unselected mail renewal interruption — September 22

[Native BE](../deploy/e2e/release-recovery/MAIL-UNSELECTED-BE.md) now proves recovery
from three before-selection boundaries and an additional SIGKILL during terminal
result publication. Exact immutable prior-selection evidence, same source/build,
unchanged native settings and worker absence permit only marking the interrupted
attempt failed; bounded same-request admission then continues. No stage is
promoted or removed by reconciliation, and prior failures are not erased. Forward
publication rechecks the prior selection after admission as well. Four actual
kills and trusted SMTP/IMAP results are recorded with management binaries absent.
Two failed preparations are retained and excluded. Production enrollment,
reboot/power-loss, missing historical evidence and cross-build adoption remain
open; this is a scoped P0.3/P0.5 acceptance advance, not full closure.

### Automatic unselected renewal after reboot — September 22

P0.3/P0.5: [BE native boot evidence](../deploy/e2e/release-recovery/MAIL-UNSELECTED-BOOT-BE.md)
proves the installed native timer completed the exact interrupted, unselected
renewal after a normal VM reboot, with management binaries absent. No manual
helper continuation ran after reboot. Owner configuration, old material,
unselected stage and prior history were preserved; both trusted mail listeners
served the new leaf. This closes that bounded reboot acceptance case, not
power-loss, cross-build adoption or production enrollment/rollback compatibility.


## Agent compatibility admission (2026-09-22)

P0.3/P0.4/P0.5 now have a [source-bound application contract](AGENT-NATIVE-CONTRACT.md)
for independent mail renewal. Current releases bind a declaration to exact Agent
bytes; read-only update/rollback gates refuse unverified historical writers before
coordinator stop and repeat before mutation. The declaration travels in the same
atomic bin exchange and exact inverse as Agent. This is not retroactive
certification of old releases, production enrollment or full native rollback
acceptance; those boundaries remain open.


[BE native compatibility evidence](../deploy/e2e/release-recovery/AGENT-COMPATIBILITY-BE.md)
now verifies read-only admission beside running independent Debian mail, absent
native enrollment on Arch, and private atomic-resource SIGKILL/inverse cases on
both kernels. This evidence preserves the stated production enrollment and whole
application rollback limits.


### Composite native mail enrollment execution (2026-09-22)

P0.3/P0.5 now have a private, scope-bound composite executor for file/load/enable/
activity and monotonic compensation. Both native locks and renewed outer authority
are required; terminal proof re-observes current resources. Per-phase native reload
budgets retain failures and permit verification of owner-completed work. Exact
known helper exclusion waits preserve pending work without poisoning native unit
health. [Contract and process evidence](MAIL-RENEWAL-KIT.md#composite-enrollment-execution-2026-09-22)
keep production fencing/admission, native composition and full acceptance open.


[BE composite native evidence](../deploy/e2e/release-recovery/MAIL-ENROLLMENT-BE.md)
now proves real Arch systemd enrollment, two process kills and exact same-operation
compensation with management absent. Preparation/inventory harness failures are
retained separately. Production fencing/admission, real mail workload and reboot
composition remain outside this bounded result.

### Durable mail enrollment reservation (2026-09-22)

P0.2/P0.3/P0.5: the common ledger now recognizes an exact native enrollment
reservation which generic startup, lease expiry and mutation RPCs cannot release.
The private writer reuses the common publication protocol under release/host/
publication locks, and requires fresh proof before forward or inverse completion.
The updater rejects active/unknown mutations before quiesce. Historical ledger
bytes remain v1; enrollment capability is an explicit optional Agent declaration.
[Scope, transition rules and twelve process cuts](MAIL-ENROLLMENT-RESERVATION.md)
leave authenticated production admission/dispatch and native full-transaction
acceptance open. No P0 item is closed by these component tests.


### Mail enrollment setup boundary (2026-09-23)

P0.2/P0.3/P0.5 now have an [accepted-plan execution adapter and read-only
observation contract](MAIL-ENROLLMENT-RESERVATION.md#accepted-setup-binding-and-read-only-observation-2026-09-23).
Exact owner/request/kit binding and a database-persisted pre-dispatch fence keep
lost replies and restart observation from creating another job. The shared reader
separates recorded completion from current native health and does not need the
installed management/runtime files. Agent IPC still requires its authenticated
connection; no independent HTTP status availability is claimed. The new step is
not yet offered by the plan builder. Native handoff/reboot, supported owner retry,
boot dispatch and the remaining workload matrix stay open; no P0 is closed.


September 23 native enrollment follow-up: [owner handoff evidence](../deploy/e2e/release-recovery/MAIL-OWNER-HANDOFF-BE.json)
retains an initial Arch verification interruption during normal oneshot startup,
then proves same-request owner continuation to publication and preservation of a
later owner timer stop. A bounded read-only native settling adapter addresses the
observed race with component tests; a subsequent exact-source Arch helper
trial completes fresh admission on its first start with successful worker exit
and active/enabled timer. Automatic boot admission, full mail workload and P0
completion remain open. See
[enrollment contract](MAIL-ENROLLMENT-RESERVATION.md#native-owner-handoff-and-transient-observation-2026-09-23).


September 23 completed enrollment reboot: [Arch BE boot evidence](../deploy/e2e/release-recovery/MAIL-ENROLLED-BOOT-BE.json)
proves the enrolled timer's new-boot no-pending-work invocation with management
files absent and durable records unchanged. It does not prove interrupted
enrollment recovery or certificate renewal. The recorded owner-continuation
consumer now atomically restores an absent volatile directory and its two locks
only after source, accepted scope and durable release exclusion are verified;
existing owner paths are preserved. This boundary has component/process tests;
its native interrupted-enrollment and automatic-dispatch acceptance remain open.


September 23 recorded-runtime native follow-up: exact source `3af32e7` passes
explicit owner continuation of a completed enrollment after an Arch reboot with
`/run/celikpanel` absent. Both shared volatile locks are published from verified
recorded authority; terminal verification succeeds with all durable ledger and
scope bytes unchanged. The preceding `f586e74` descriptor mismatch refusal is
retained. This is bounded owner-continuation acceptance only: automatic boot
dispatch, unfinished enrollment recovery and full P0 acceptance remain open.


September 23 recorded mail enrollment boot consumer: P0.1/P0.5 now include a
per-request native boot unit, separate v1 boot-registration/attempt evidence,
read-only terminal no-op and a three-attempt lifetime limit. It uses the same
recorded reservation, source binding, volatile-runtime proof and exclusion as
owner continuation; it cannot admit work or repair owner-edited registration.
Component cuts/authority tests, race checks, vet and helper builds passed.
The [enrollment contract](MAIL-ENROLLMENT-RESERVATION.md#recorded-boot-continuation-2026-09-23)
records the pre-reservation registration gap and retained-source requirement.
Native interrupted-boot, production UI and the remaining P0 matrix stay open
until their corresponding evidence is recorded.


September 23 [Arch BE automatic enrollment boot evidence](../deploy/e2e/release-recovery/MAIL-ENROLLMENT-AUTOMATIC-BOOT-BE.json)
now closes one forward native boundary: SIGKILL after timer start, QEMU reset,
production helper automatic continuation of the same reservation to verified
publication with one durable attempt, no management daemon and retained prior
history. A separate terminal reboot with management files absent preserves the
owner-disabled timer and all evidence without recreating volatile runtime.
Failed/inconclusive fixture preparations remain recorded. Inverse/early-admission
boot, Debian enrollment, pending management-file absence, production UI and full
P0 completion are not established by this result.


September 23 accepted-setup continuation follow-up: the explicit administrator
[mail enrollment continuation](MAIL-ENROLLMENT-RESERVATION.md#owner-continuation-from-the-accepted-setup-2026-09-23)
retains P0.2/P0.3/P0.5 request/owner/kit authority through HTTP, authenticated RPC
and the recorded-only native consumer. Missing evidence never admits a new job;
terminal work is not replayed; lost replies are observed without automatic POST
retry. No persisted schema changes. Race tests, real handler tests, UI runtime
checks and local production-bundle TR/EN mobile/desktop checks pass. This is not
production setup admission or old-release/native matrix completion. Remaining
acceptance stays open.


September 23 native inverse boot follow-up: [Arch BE](../deploy/e2e/release-recovery/MAIL-ENROLLMENT-INVERSE-BOOT-BE.json)
proves the unchanged installed helper automatically completes the same recorded
mail enrollment rollback after a real timer-stop reply is lost and the VM resets.
The result is known restored failure; original native absence, old jobs and
immutable precut receipts are preserved. One automatic attempt, no postboot owner
continuation and no management daemons. The test producer explicitly selected
inverse intent before reset; automatic inverse selection and the remaining
P0.1/P0.5 platform/early-admission/migration matrix remain open. No schema change.


September 23 Debian enrollment follow-up: [Debian 13 BE](../deploy/e2e/release-recovery/MAIL-ENROLLMENT-DEBIAN-BOOT-BE.json)
passes the same P0.1/P0.5 lost native timer-start reply plus reboot boundary as
Arch. Automatic same-request publication needs one boot attempt and no Panel or
Agent daemon. Old jobs, precut receipts and captured mail configuration/certificate
files are preserved; Postfix/Dovecot are active after boot. Lab teardown of the
previous test renewal installation is explicit, not a production migration claim.
Inverse/early-admission boot, production admission and the remaining matrix stay open.


The same Debian BE record now also proves recorded inverse completion after
actual timer-stop interruption and reboot, with one automatic attempt, known
restored failure, unchanged prior evidence and preserved mail files/services.
The selected forward/inverse boot boundaries pass on both Debian and Arch;
early admission, production enrollment, old-release migration and the wider
acceptance matrix remain open. These native enrollment results do not establish
all workload independence or complete P0 resilience.


September 23 pre-admission boundary: [Debian BE](../deploy/e2e/release-recovery/MAIL-ENROLLMENT-PREADMISSION-BOOT-BE.json)
proves a cut after bootstrap registration but before common admission cannot
cause boot to invent a job or alter existing evidence. The exact original owner
start tuple later publishes after a fixture-provided new-admission runtime
prerequisite. This closes that selected P0.1/P0.3/P0.5 boundary, not automatic
new admission, unrecorded-handoff UI retry or the remaining platform/migration
matrix. No persisted schema changes.


### Explicit reviewed mail handoff retry (2026-09-23)

P0.2/P0.3/P0.5 now exposes the [original accepted handoff retry](MAIL-ENROLLMENT-RESERVATION.md#explicit-retry-before-common-admission-2026-09-23)
when the common record is verifiably absent. Unknown evidence cannot start work;
recorded or terminal races do not replay it. The same plan/step authority and
initial fence remain intact, and polling/reload never grants retry permission.
No persisted schema changes. HTTP and UI evidence closes this owner-action gap,
not production plan admission, old-release migration or full P0 acceptance.


### Recognized legacy mail hook transition (2026-09-23)

[Arch native enrollment evidence](../deploy/e2e/release-recovery/MAIL-ENROLLMENT-LEGACY-BOOT-BE.json)
now covers real timer-stop/start cuts and independent boot continuation from the
exact recognized legacy hook. Inverse restores its bytes and inode; forward
publishes the independent native timer. Existing ledger/receipts are preserved.
P0.3/P0.4/P0.5 remain partial: this explicit legacy-byte fixture does not establish
an actual old-release migration or the complete workload/rollback matrix.


### New-plan independent mail enrollment review (2026-09-23)

P0.2/P0.3/P0.4/P0.5 now connects [verified native/source review](MAIL-ENROLLMENT-RESERVATION.md#new-plan-native-review-and-admission-2026-09-23)
to new mail plans. Only positively absent or recognized legacy configuration adds
the exact kit step after the certificate. Independent schedules preserve the
owner's existing kit and timer choices. Unknown/changed evidence blocks review;
a busy native renewal is a distinct wait. Missing parent observation is no-follow
and never provisions directories. Existing accepted plans and persistent schemas
are unchanged. Source/component checks plus earlier scoped native helper evidence
do not establish the complete native wizard/update/rollback chain; P0 stays open.


### Reviewed mail setup native handoff — September 23

P0.2/P0.3/P0.5 now has [Arch native RPC/boot evidence](../deploy/e2e/release-recovery/MAIL-ENROLLMENT-SETUP-RPC-BE.json):
real source/native preview preserves the existing independent schedule; a new
reviewed legacy enrollment reaches authenticated Agent IPC and the independent
systemd worker once, with SQLite fence reload and repeated terminal reads.
Following completed enrollment, QEMU reset retains identical receipts/ledger and
an enabled/active native timer with management daemons stopped and Panel absent.
Earlier setup steps and licensing are test prerequisites, not full wizard or
production entitlement acceptance. Prior-release transitions, full workload and
fault matrices remain open. No persistent schema or installed owner host changed.


The [Debian counterpart](../deploy/e2e/release-recovery/MAIL-ENROLLMENT-SETUP-RPC-DEBIAN-BE.json)
passes the same single-dispatch/new-plan and existing-schedule preservation
boundary. After reboot, 61 mail configuration/certificate files and all captured
enrollment/ledger bytes remain unchanged; native SMTP/IMAP TLS serves the same
system-trusted fixture certificate with management daemons stopped. This is a
P0.4/P0.5 continuity proof for that trial, not delivery/authentication, new renewal,
historical application rollback or full first-install/browser acceptance.


### September 23: recorded native mail continuation source separation

P0.3/P0.5 invariants: accepted recovery survives ordinary management failure;
new authority is never inferred from absence. Fresh enrollment retains compatible
Agent and reviewed-owner admission. Already accepted boot/owner continuation uses
its ledger-bound immutable scope and complete retained helper instead. The common
writer restricts that consumer to the recorded direction and verified terminal
transition before publication-stage cleanup. No durable schema migration or
historical receipt rewriting. Root race fixtures cover removed management files,
source edits, missing/wrong admission and forbidden direction changes. The
[native management-absence record](../deploy/e2e/release-recovery/MAIL-ENROLLMENT-MANAGEMENT-ABSENT-BE.json)
now proves same-operation Arch forward/inverse and Debian forward completion after
real timer interruption and reboot with Agent/Panel/declaration absent. The
production helper restored volatile locks; no manual postboot repair ran. Fresh
admission remained refused and explicit terminal continuation kept evidence
unchanged. Debian preserved 61 mail files and the verified SMTP/IMAP TLS leaf.
This closes the measured ordinary-management dependency, not P0.3/P0.5 in full;
old helper/application compatibility and the wider workload matrix remain open.


### DNS acquisition/publication schema boundary (2026-09-23)

P0.4 now has separate canonical acquisition and publication schemas with exact
content binding and shared legacy validators. Agent ownership/update/reinstall
comparisons consume that boundary without changing active on-disk producers.
The lossless legacy separation proposal preserves both original before-images;
its inverse refuses later publications or changed ownership evidence. Actual
Alpha81 producer fixtures cover the transition's byte contract. See
[DNS schema and migration boundary](DNS-ENGINE-ARTIFACT.md#separate-wire-records-and-retained-before-images-2026-09-23).

The operation-bound filesystem publisher, protected metadata/checkpoint protocol,
independent DNS executor and native historical update/restore matrix remain open.
This component contract is not an installed migration or closure of P0.4.


### DNS document publication and application admission (2026-09-23)

P0.4, invariants 1/2/3/4: [operation-bound DNS documents](DNS-ENGINE-ARTIFACT.md#operation-bound-document-publication)
now separate acquisition/publication on disk in self-contained state/v2 and
ownership/v2 documents, while preserving exact legacy frozen before-images.
Existing accepted DNS operations use the same native proof and atomic publication
barrier. Historical signed-update journal cleanup retains its current wire format.
An independent read-only compatibility gate checks live DNS evidence against the
exact target Agent before downtime and publication, including rollback targets.
Application rollback preserves native DNS instead of restoring stale zones.

Real SIGKILL/file inverse, old/new mixed input, owner-change refusal and build
capability checks provide component evidence. The standalone DNS recovery
executor, full signed application downgrade/automatic rollback matrix and wider
native workload matrix remain open. No installed owner server was changed.

[The native DNS document trial](../deploy/e2e/release-recovery/DNS-DOCUMENTS-BE.json)
now verifies actual Alpha81-to-current ordinary zone publication on Debian/Arch,
unchanged acquisition bytes, independent old-target refusal, and native BIND TCP/UDP
answers after reboot without management binaries. All DNS receipt and ledger bytes
survive exactly. It does not exercise signed UI update/automatic rollback or
secondary transfer, so the remaining P0.4/P0.5 matrix stays open.


## Offline guidance at the normal panel address (2026-09-23)

The [static browser recovery shell](OFFLINE-RECOVERY-SHELL.md) now survives a
normal reload after a prepared browser loses the panel connection. It preserves
the existing operation reference, exposes read-only owner guidance and offers
return after an actual availability response. Public static files alone are
cached; no authenticated status or mutation authority is retained. Real Chrome
listener-interruption and EN desktop/TR mobile checks pass. This is offline
guidance, not independent live authenticated status while Panel is stopped;
the latter and the wider P0.2 matrix remain open.

### DNS switch journal shared contract — September 23, 2026

P0.4 now shares the historical switch journal codec, frozen file/unit snapshots,
source acquisition and fixed host-layout rules between potential consumers.
[Evidence and limits](DNS-ENGINE-ARTIFACT.md#shared-switch-journal-contract--2026-09-23)
include exact historical Alpha81 producer bytes and Agent/shared race checks.
Journal v1 is unchanged; embedded source v1/v2 bytes are preserved. No independent
mutation entry point was added: accepted-ledger authority, worker/host locks and
native inverse execution must still be separated and proven. P0.4 stays open.
The same P0.4 boundary now shares exact accepted-operation and finalized-ledger
comparisons in `dnsengineartifact.SwitchIdentity`. Canonical expected identity
is required; registered worker shape is not recovery permission. Historical
phase and lease-expiry bytes are unchanged. Shared and Agent race checks pass;
independent host locks, liveness and native inverse execution remain open.
P0.4 now also has a shared [DNS switch recovery decision sequence](DNS-ENGINE-ARTIFACT.md#shared-switch-recovery-decision-sequence).
The Agent delegates its old post-crash decision order to that package; v1
journal and phase bytes are unchanged. Its fault tests guard write/verify/inverse
ordering and retained evidence after uncertainty. Host locks, independent native
inverse execution and full native release acceptance stay open.

P0.4 now fails closed on an unverified DNS switch target: a fresh automatic
inverse requires the exact frozen source-state proof, not a generic verifier
error. Historical journal v1 bytes are unchanged. Unknown probes retain evidence
and may need owner recovery; independent native execution and full fault-matrix
acceptance remain open.

P0.4 also preserves the v1 DNS switch decision across crash replay: a durable
inverse phase cannot recommit, and a rolled-back phase cannot regress to
rolling-back. Shared race tests cover the replay ordering. This is not yet
independent native recovery acceptance.

The exact frozen-source predicate is also shared in dnsengineartifact and
tested against all three Alpha81 journal fixtures. Agent still owns the host
observation and inverse; this is a reusable proof boundary, not independent
DNS recovery.

A component fixture further verifies v1 switch-journal/v2 source-document
compatibility and rejects a later publication as the original frozen source.
Installed migration and native rollback acceptance remain open.

The P0.4 independent DNS observer now shares the Agent's exact systemd
process parser and, for a selected BIND target, compares two running
named/bind9 process observations, no-pending-reload state, the Linux process
start token and the native executable inode. Vendor file and loaded unit
identity proofs surround the process reads. See the
[bounded evidence and tests](DNS-ENGINE-ARTIFACT.md#independent-selected-bind-runtime-observation-2026-09-24).
No persisted schema or recovery admission changed. Loaded named config,
authoritative answers, owner edits, independent inverse and the interrupted
native fault matrix remain open; this does not close P0.4.
The P0.4 native BIND disk observer now shares the Agent's exact managed
zone-include predicate and a descriptor-based fixed-path reader for APT
and pacman config owner modes. It refuses absent, inert, changed or unsafe
managed includes and rereads the selected generation. See
[the bounded config proof](DNS-ENGINE-ARTIFACT.md#shared-native-bind-include-and-disk-observation-2026-09-24).
This changes no persisted schema or recovery admission. Main-config
reachability, named's loaded config, authoritative answers, owner edits
outside the managed block, independent inverse and native fault acceptance
remain open; P0.4 is not complete.
The P0.4 APT disk observation additionally verifies active top-level main
config includes of the options and managed local anchor with a shared lexical
predicate. The [main-config evidence](DNS-ENGINE-ARTIFACT.md#apt-bind-main-config-include-reachability-2026-09-24)
is read-only and schema-neutral. It is not a full BIND parse, named loaded
config proof, DNS answer proof, independent inverse or native fault-matrix
acceptance; P0.4 remains open.
The P0.4 selected-primary observer can also compare the verified BIND
catalog receipt with two authoritative DNS/TCP SOA answers from a
locally owned literal address. See the
[bounded answer evidence](DNS-ENGINE-ARTIFACT.md#bounded-local-primary-catalog-answer-observation-2026-09-24).
This is read-only, schema-neutral and not recovery admission. Listener
PID binding, member zones, AXFR, secondary convergence, loaded config
and the native interrupted-switch matrix remain open.

The P0.4 selected-BIND observer also compares the native TCP/UDP
port-53 socket inventory with the verified systemd MainPID across
two bounded reads and then rechecks the process identity. For a
primary receipt it requires listeners on the local IPv4 address
or the IPv4 wildcard. See the
[bounded listener evidence](DNS-ENGINE-ARTIFACT.md#independent-bind-listener-inventory-observation-2026-09-24).
The shared parser prevents the Agent and observer from accepting
different ss grammar. This is read-only and schema-neutral, with
no recovery admission. Loaded config, answer/socket causality,
member zones, AXFR, secondary convergence, owner changes,
independent inverse and native fault acceptance remain open.

The P0.4 independent status reader now also observes the selected
PowerDNS target's APT/systemd package-owned vendor unit bytes and
loaded identity, unit topology,
exact running PID and public DNS listeners. See the
[bounded PowerDNS evidence](DNS-ENGINE-ARTIFACT.md#independent-selected-powerdns-runtime-observation-2026-09-24).
It is read-only, schema-neutral and does not extend recovery admission.
Config/database identity, zone answers, owner changes,
independent inverse and native fault acceptance remain open.
P0.4, constitutional invariants 1/2/3: the Agent and independent DNS status
reader now share the same immutable-journal native inverse classification.
It separates running owner BIND adoption from the stop/start switch inverse,
and PowerDNS adoption from its switch inverse. Manifest mismatch and
contradictory BIND alias preimages fail closed. Historical v1 journal,
receipt, ledger and phase schemas are unchanged; the independent reader
remains read-only and does not admit or execute an inverse. Fixture and
Agent/recovery tests cover this decision boundary. Worker exclusion, owner
edit and native-state proof, an Agent-independent inverse executor and the
interrupted-switch fault matrix remain open; P0.4 is not complete.
P0.4, constitutional invariants 1/2/3: the PowerDNS switch rollback's
native effects now run through a shared fail-stop sequence. A failed stop
cannot be followed by live SQLite restoration; a failed or interrupted
predecessor withholds later effects and leaves the same rolling-back journal
for recovery. No journal/receipt/ledger schema or phase transition changed.
Injected step-failure and cancellation tests plus the Agent suite verify
this component boundary. Native crash/reboot continuation, independent
host effects, owner-edit matrix and full P0.4 acceptance remain open.
The same P0.4 fail-stop boundary now covers managed BIND activation
rollback: a failed target-unit restore withholds configuration and state
writes, and any later failure withholds its successors. Running unmanaged
owner-BIND adoption retains its non-stopping inverse. The BIND target
preimage may be active for managed reconfiguration; native continuity
is not established by the ordered component test. No persisted schema
changed. Independent native inverse and interruption trials remain open.
The PowerDNS fail-stop inverse also requires two matching inactive
pdns.service and zero-PID/dead process readbacks after systemctl stop
and before SQLite restoration. A command exit code alone is insufficient.
Unknown or changing state withholds database and later writes and retains
the journal. This point-in-time proof cannot exclude a foreign writer or
future owner start; independent recovery and native fault acceptance
remain open.

P0.4, constitutional invariants 1/2/3: Agent DNS switch startup no longer
treats an unreadable registered worker as an exited worker. The common
process-identity proof requires a kernel procfs, a canonical recorded start
token, and a missing or replaced PID; unknown state retains the host lock
and journal without running an inverse. The independent status reader uses
the same point-in-time distinction. Agent recovery now also checks the
shared exact accepted ledger identity before native reconciliation and
across committed finalization. The historical Agent orphan-worker wait is
recognized only with its exact DNS operation, worker, phase and reason;
foreign or contradictory evidence stops before native effects. No
journal/ledger/receipt schema, phase producer or installed server was changed.
Process fault tests, exact orphan-exit startup, mismatched cancellation,
Agent/recovery package tests and vet are scoped evidence. A complete
Agent-independent native executor, owner-edit race proof and reboot/fault
matrix remain open; P0.4 is not complete.

P0.4, constitutional invariants 1/2/3: the independent DNS reader now returns
the validated frozen journal paired with its exact accepted ledger and receipt
observation from one bounded set of secured reads. A malformed ledger withholds
the journal. Under the existing release and host locks, the quiesced status
path compares that pair and native unit properties across two observations.
No persisted schema or phase changed, no installed server was modified, and
this read-only API supplies no inverse authority. Package tests and vet are
scoped evidence; exact worker exclusion at execution time, owner-edit and
loaded-native-state proof, an independent host-effects executor, and the
interrupted-switch native matrix remain open.

P0.4, constitutional invariants 1/2/3: an interrupted DNS switch whose boot
recovery deliberately released an undecidable lease now has one exact shared
terminal-job predicate. Agent replay and the independent status reader use the
same identity, phase, reason, timestamp and no-worker checks. The reader reports
this retained journal as a released interruption instead of treating it as
foreign evidence; unrelated terminal failures still fail closed. No persisted
schema, write sequence, installed panel or native DNS service changed. Full
affected package tests, adversarial classification tests and vet are scoped
evidence. The independent inverse executor, worker/native/owner rechecks at
effect time and interrupted-switch native matrix remain open.

The same read-only released-interruption observation now carries only its
validated reason code. Owner guidance distinguishes an unsupported or unreadable
host from a startup window timeout and names the next native inspection.
No error message, credential or arbitrary ledger text is displayed. This is
diagnostic guidance, not authority to resume or mutate DNS.

The independent DNS status command now prints the exact operation state and
owner action before lengthy BIND/PowerDNS observations. If a later native
probe fails, the owner still sees the retained operation and its next step.
This changes output order only; the observer remains read-only.

P0.4, invariants 2/4: DNS switch journal checkpoint encoding, uncertain-write
readback and error preservation now live in the shared recovery package;
the existing Agent producer calls that contract with its secure host adapter.
No v1 schema, phase transition or installed state changed. Fault-hook
ordering, Agent/recovery package tests and vet are scoped evidence.
Independent secure file publication, native inverse execution and the
interrupted-switch fault matrix remain open.

P0.4, invariants 1/2/4: DNS rollback journal removal now binds to the exact
rolled-back checkpoint before unlink and confirms absence afterward.
The v1 schema and phase order are unchanged. Shared removal fault tests,
full Agent/recovery package tests and vet are scoped evidence. External
owner rewrites between read and unlink, Agent-independent secure filesystem
effects and native interruption trials remain open; P0.4 is not complete.

P0.4/P0.3, constitutional invariants 1/2/4: Agent rollback now persists the
rolled-back DNS switch checkpoint and retains the frozen source until the exact
mutation ledger verdict is durably failed. The direct BIND switch/adoption and PowerDNS switch/adoption rollback producers
also retain this checkpoint. The running terminal path then removes only that
exact checkpoint; boot recovery recognizes the same failed operation,
reproves the native inverse and completes removal after an interrupted terminal
publication. A different owner, target, request, phase or missing verdict
withholds cleanup. A new DNS mutation only observes a retained prior switch
journal and refuses; it cannot replay that previous operation under its own
lease. The independent reader classifies a retained terminal
rollback without granting mutation authority. The historical v1 journal and
ledger schemas are unchanged; the ordering between their existing phases changed.
Shared ordering, exact-ledger, secure cleanup, direct-producer and local boot
replay tests are component evidence. A native kill/reboot trial at each boundary, owner-edit
races, an Agent-independent inverse and complete update/rollback matrix remain
open; P0.3 and P0.4 are not accepted as complete.

P0.4, constitutional invariant 3 follow-up: idle boot reconciliation of a
retained terminal DNS rollback keeps the journal and reports an unknown native
reproof or unreadable evidence without poisoning the global mutation manager.
A new DNS operation still refuses that journal at its own preflight boundary;
unrelated host operations retain their normal lock path. A local boot replay
test checks that the host lock is released on unknown reproof. This is scoped
component evidence, not proof of native workload continuity.


P0.4, constitutional invariants 1/2/3: after an exact DNS rollback has a
persisted failed ledger verdict, inability to retire its journal no longer
poisons the whole Agent or retains the common host mutation lock. The journal
and error remain available for DNS-specific review; new DNS work still refuses
that unresolved checkpoint. Active terminal publication and boot orphan
recovery use the same boundary. The v1 journal and ledger schemas are unchanged.
A focused component test proves that a mismatched journal survives while the
failed verdict is durable and the host lock becomes available. Native reboot,
owner-edit and Agent-independent inverse acceptance remain open.

P0.4, constitutional invariants 1/2/3: if Agent startup cannot verify an
interrupted DNS switch's native result, it may release only that dead worker's
accepted ledger lease when a canonical frozen journal still matches request,
owner, target and qualifier under the host lock. The new stable failure reason
`dns_native_recovery_unknown_after_restart` is accepted by the existing
released-undecided reader and gets explicit owner guidance in the read-only
`recovery dns-switch-status` command. The journal remains, new DNS work refuses it, and
idle boot may retry the exact recovery; unrelated host work can continue.
Missing, unreadable or mismatched journal evidence still retains fail-closed
host exclusion. The historical v1 journal/ledger schemas are unchanged; only
an additional terminal reason is recognized. Local exact/missing evidence and
shared-authority tests pass. Native reboot/owner-edit trials and an
Agent-independent inverse are still required for P0.4 acceptance.


P0.4 BIND inverse stop boundary: the Agent now requires two matching
inactive/dead/zero MainPID/ControlPID observations of a newly activated
named.service after restoring its unit preimage and before rewriting native
BIND configuration. Uncertain or active state retains the accepted rollback
journal and blocks later effects. The historical v1 artifacts do not change.
The focused and DNS/BIND/PowerDNS package tests pass; owner restarts, stray
processes, independent inverse execution and native interrupted recovery
remain open.


P0.4 shared native stop proof: BIND and PowerDNS inverses now consume one
fixed-unit, two-observation inactive/dead/zero-MainPID/ControlPID predicate.
This eliminates divergent Agent decisions and gives a future independent
executor the same read-only stop rule. The v1 evidence schemas and recovery
checkpoints are unchanged. Full Agent/shared-package tests and vet pass;
native post-extraction interruption, cgroup/owner-restart exclusion and
Agent-independent host effects remain open.

P0.4, constitutional invariants 1/2/3: the root-only independent `recovery dns-switch-status --quiesced` command can now give a bounded, fixed-unit, two-read stopped-target observation for a retained terminal DNS rollback with an originally inactive target. Missing/changed systemd or persisted evidence remains unknown; the journal is retained and no native mutation is started. Existing persisted schemas and the Agent's same-operation inverse behavior are unchanged. Package tests and vet establish this read-only path only. Cgroup emptiness, owner edits after observation, an Agent-independent native inverse and the native fault/reboot matrix remain unproven.

The post-extraction native BIND regression at commit `d4b8c0e` repeated one existing rolled-back/before-write standalone cell with exit 137, same-request convergence and 31/31 healthy post-recovery Agent/Panel/DNS samples. This is scoped Agent-path evidence, not new matrix coverage or proof of the independent `recovery` observer, stopped-target rejection, owner-edit exclusion or an Agent-independent inverse. P0.4 remains open.

P0.4 native matrix progress: the `bind__target-started__before-write__standalone__peer-reachable` cell now passed on a fresh Debian 13 managed-PowerDNS source: exit 137, same-request BIND convergence, and 31/31 healthy Agent/Panel/authoritative UDP+TCP samples over 30 seconds. The [native report](../deploy/e2e/dns-kill-matrix/NATIVE-BIND-TARGET-STARTED-BEFORE-WRITE-20260925.md) brings the passed runnable BIND count to six. It leaves paired DNS, power loss/reboot, owner edits, uninterrupted cutover and independent inverse acceptance open; P0.4 is not complete.

P0.4, constitutional invariants 1/2/3: BIND and PowerDNS Agent inverses and the independent read-only DNS rollback observer now share a fixed-unit cgroup-v2 population check in each stopped-target observation. The existing journal, ledger and DNS receipt schemas are unchanged; unknown/foreign/populated cgroup state retains the same operation without config or database restoration. Component tests and [one repeated native BIND trial](../deploy/e2e/dns-kill-matrix/NATIVE-DNS-CGROUP-GUARD-20260925.md) passed. That trial adds no new matrix cell and does not prove native rejection of an injected descendant, owner-restart exclusion, paired/reboot behavior or an Agent-independent inverse. P0.4 remains open.


P0.4, constitutional invariants 1/2/4: a Linux exact-preimage atomic writer
and the shared `ReplaceRollbackJournalPhase` adapter now supply the narrow
durable journal checkpoint boundary required by a future Agent-independent
DNS inverse. It refuses a missing or changed 0600 journal and any transition
outside `rolling-back` or `rolled-back`, and exact readback resolves uncertain
publication. V1 journal, ledger and receipt schemas are unchanged. Focused
adversarial filesystem/phase tests, Agent/recovery package tests and vet are
scoped evidence. The independent CLI remains read-only: it does not yet prove
native inverse admission, perform host effects or publish terminal ledger
results. External owner races and the native interrupted/reboot matrix remain
open; P0.4 is not complete.


P0.4 follow-up: the shared DNS recovery write callback now carries exact
before/after journals. A local filesystem-backed test proves interrupted
`rolling-back` retention and same-request `rolled-back` publication through
the independent checkpoint adapter. Agent/recovery package tests and vet pass.
This changes no installed format or native service effect. The Agent's existing
writer remains in place; a separate independently admitted inverse executor,
owner-edit/reboot trials and full matrix are still required.


P0.4 checkpoint safety: shared rollback no longer advances its caller's
in-memory phase when the durable writer reports uncertainty. The next attempt
must read the exact persisted journal; neither inverse admission nor terminal
success is inferred from memory. Focused first/terminal-write tests and the
Agent package suite pass. This is a component boundary, not native recovery
acceptance or P0.4 completion.


P0.4, constitutional invariants 1/2/4: exact terminal DNS journal retirement
now has a shared Linux private-evidence adapter with full-preimage comparison,
trusted descriptor unlink, directory sync and absence readback. It refuses
foreign or unsafe evidence and permits only a `rolled-back` checkpoint. This
changes no v1 schema or Agent producer. Focused adversarial tests, wider
Agent/recovery package tests and vet passed. The independent command still
needs a proved failed ledger verdict and native inverse under host locks before
it can call this adapter; native interruption and owner-edit acceptance remain
open.

The [shared phase checkpoint native regression](../deploy/e2e/dns-kill-matrix/NATIVE-DNS-PHASE-CHECKPOINT-20260925.md) at `e13ce5e` repeated the BIND rolled-back/before-write cell: exit 137, same-request BIND convergence and 31/31 healthy Agent/Panel/authoritative UDP+TCP samples. It adds no matrix coverage and does not exercise the independent exact-file adapters or prove an Agent-independent inverse. P0.4 remains open.

P0.4 native PowerDNS adoption progress: the [external-source intent/after-write trial](../deploy/e2e/dns-kill-matrix/NATIVE-PDNS-ADOPTION-INTENT-20260925.md) passed on a fresh Debian 13 guest with an unreceipted authoritative PowerDNS/SQLite source: exit 137, same-request adoption convergence and 31/31 healthy post-recovery Agent/Panel/UDP+TCP DNS samples. This is one new runnable `pdns-adopt` cell; it does not establish rollback at later phases, owner-edit/reboot behavior or an Agent-independent inverse. P0.4 remains open.

The [PowerDNS adoption rolled-back/before-write native trial](../deploy/e2e/dns-kill-matrix/NATIVE-PDNS-ADOPTION-ROLLBACK-20260925.md) also passed exit-137 and 31/31 post-recovery health checks from a retained `rolling-back` journal. The same request converged **forward** to PowerDNS; it did not prove native inverse completion or terminal journal cleanup. This adds a second `pdns-adopt` cell while P0.4 independent recovery and later-phase acceptance remain open.

P0.4, constitutional invariants 1/2/3: the exact accepted DNS switch worker
check is now shared by Agent boot recovery and the independent locked status
reader. The secured reader carries the matching ledger job with its frozen
journal; malformed or foreign running/cancelling/orphaned jobs and unknown
procfs state fail closed before a worker is called absent. A live worker stays
distinct from an exited one. No persisted v1 schema or native effect changed.
Linux recovery/Agent package tests are scoped evidence. The status reader is
still read-only; owner edits, an Agent-independent inverse and the remaining
native fault matrix keep P0.4 open.

P0.4, constitutional invariants 1/2/3: PowerDNS adoption rollback now uses
one shared fail-stop sequence for owner-aware config proof, frozen state
restoration and native source verification. Context cancellation is checked
before and after each effect; errors withhold later steps and retain the same journal.
The Agent supplies its existing certified host callbacks. No v1 document,
phase, installed host or native PowerDNS lifecycle changed. Focused order,
failure and cancellation tests plus the affected Linux Agent suite are scoped
evidence. An independently admitted native executor, owner-edit race drills
and the interrupted-switch matrix remain open; P0.4 is not complete.

The [shared PowerDNS rollback native regression](../deploy/e2e/dns-kill-matrix/NATIVE-PDNS-ADOPTION-SHARED-ROLLBACK-20260925.md) at commit `4044707` repeated the existing adoption rolled-back/before-write cell: proved exit 137, retained `rolling-back` journal, same-request forward convergence, and 31/31 healthy Agent/Panel/authoritative UDP+TCP DNS samples. This verifies the changed Agent path at one boundary; it adds no matrix coverage and does not establish a completed inverse, independent executor, cancellation race or P0.4 acceptance.

P0.4, constitutional invariants 1/2/3: the independent quiesced DNS status reader now gives PowerDNS adoption a fixed-path, no-follow, single-link database byte proof against the accepted journal. It brackets a stable certified native PowerDNS process and TCP/UDP listener observation with two exact database reads and a final private-evidence reread under the release and host locks. Unknown bytes, identity, service or listener state fail closed without a host effect. The Agent now uses the same secure database byte reader for adoption and switching; its persisted v1 producer formats are unchanged and the observer gains no mutation authority. Linux tests and vet pass; a native quiesced-adoption observer trial now passed at one interrupted boundary. SQLite/zone proof, owner-edit race drill and Agent-independent inverse remain open. P0.4 is not complete.

The [shared-reader PowerDNS native regression](../deploy/e2e/dns-kill-matrix/NATIVE-PDNS-SHARED-READER-20260925.md) at `df155f5` repeated the existing adoption rolled-back/before-write cell: proved exit 137, same-request forward convergence and 31/31 healthy Agent/Panel/authoritative UDP+TCP DNS samples. It adds no matrix cell and does not exercise the independent quiesced observer or prove an independent inverse. P0.4 remains open.

The [native PowerDNS quiesced-observer trial](../deploy/e2e/dns-kill-matrix/NATIVE-PDNS-QUIESCED-OBSERVER-20260925.md) repeated that cell with the independent root-only command immediately after proven exit 137 and before Agent restart. The retained rolling-back adoption journal, frozen database bytes, stable `pdns.service` process and TCP/UDP port-53 ownership were observed under the release and host locks. A later pre-retry observation found no journal after Agent startup; the same request converged forward through Agent retry, with 31/31 healthy post-recovery samples. This is point-in-time diagnostic evidence, not safe independent inverse execution, SQLite/zone proof or new matrix coverage. Persisted schemas are unchanged and P0.4 stays open.

P0.2/P0.4, constitutional invariants 2/3: the root-only DNS observer now passes one 30-second deadline through its context-aware native unit, process, listener, generation and database probes instead of starting each with an unbounded background context. Exhaustion returns unavailable with owner guidance, leaving the accepted operation and native DNS untouched; the inner PowerDNS adoption proof keeps its shorter ten-second limit. Persisted schemas and Agent behavior are unchanged. This bounds those probes, not every possible file/output stall, and does not establish independent recovery execution or P0.4 completion.

P0.2/P0.4 follow-up, invariants 2/3/6: the independent DNS status CLI now
accepts an exact request ID only with its quiesced lock mode. If the switch
journal has already retired, it double-reads the canonical ledger and reports
only that request's recorded status; a different active mutation or changing,
missing or invalid evidence remains unavailable. This narrows a demonstrated
post-Agent-start visibility gap without interpreting journal absence as
success or running an inverse. The journal/ledger schema stays v1. Focused
package tests and [one disposable native exact-request trial](../deploy/e2e/dns-kill-matrix/NATIVE-PDNS-EXACT-REQUEST-20260925.md)
pass; the independent inverse/fault matrix is still open.

P0.4, constitutional invariants 1/2/3: the read-only PowerDNS adoption
database verification is now shared between Agent and the independent
quiesced DNS observer. The observer reconstructs the journal's exact manifest,
checks zones, peer rows and SQLite integrity in a read-only transaction, and
brackets that transaction with secure frozen-byte reads. The existing v1
journal/ledger/state formats and Agent mutation path are unchanged. A
mismatch preserves the same operation and reports an unavailable result;
neither a matching transaction nor the status CLI authorizes a native inverse.
Affected package tests, vet and real SQLite changed-row/extra-zone/path tests
pass. One [disposable native SQL observer
trial](../deploy/e2e/dns-kill-matrix/NATIVE-PDNS-SQL-OBSERVER-20260925.md)
passes after an adoption rollback SIGKILL. Owner-edit races, live DNS answers
at that observation instant and Agent-independent inverse execution remain
open.

P0.4, constitutional invariants 1/2/3: the independent quiesced PowerDNS adoption observer now binds the frozen active-zone SOA serials to live nonrecursive authoritative UDP and TCP replies at a concrete local IPv4 endpoint covered by the verified native listener inventory. It brackets that point-in-time answer check with process, listener, database-byte and journal rereads under existing locks. Unknown answers fail closed; deleted-zone absence and other records are explicitly unproved. The installed state/journal/ledger and DNS receipt schemas remain v1, recovery behavior remains read-only, and no independent inverse authority is added. Linux tests and [one disposable SIGKILL native trial](../deploy/e2e/dns-kill-matrix/NATIVE-PDNS-SOA-OBSERVER-20260925.md) pass. Owner-edit race exclusion, loaded configuration, other/deleted record proof, independent inverse execution and the full interruption matrix remain open; P0.4 is not complete.

P0.4, constitutional invariants 1/2/3: the independent quiesced PowerDNS adoption observer now reads the journal-frozen native config files through fixed no-symlink descriptor paths. It verifies exact bytes, root/pdns ownership, mode, ACL absence, parent integrity and stable identities twice before and after the live SOA answer. Unknown or owner-changed configuration fails closed with the same accepted operation retained. No persisted schema/version transition or recovery write authority is added. Linux security tests and [one disposable native SIGKILL trial](../deploy/e2e/dns-kill-matrix/NATIVE-PDNS-CONFIG-OBSERVER-20260925.md) pass. Loaded configuration, later owner edits, independent inverse execution and the remaining DNS fault matrix are still unproved; P0.4 remains open.

P0.4, constitutional invariants 2/3: after native DNS observations, the
independent quiesced status reader now rechecks exact accepted evidence,
systemd unit properties and the recorded worker while holding release and host
locks. A mismatch or non-excluded worker fails closed and retains the same
journal. Persisted schemas stay v1 and this adds no inverse authority. Linux
package tests and vet pass; later owner edits and Agent-independent recovery
execution remain open.
P0.4, constitutional invariants 1/2/3: a shared Linux primitive can now
remove only an exact target state receipt during a frozen PowerDNS adoption
rollback. It uses the established private-path owner policy and byte-exact
CAS unlink; foreign or edited receipts are retained and absence is only an
idempotent no-op. Existing v1 schemas do not change. Linux tests cover exact,
foreign, symlinked and wrong-phase cases. The primitive has no standalone
authority or CLI route: locks, worker exclusion, native source reproof,
checkpoint/ledger publication and reboot/owner-edit matrix coverage still
separate it from an Agent-independent inverse. P0.4 remains open.
P0.4, constitutional invariants 1/2/3: the independent recovery package now
has a byte-exact v1 ledger CAS publisher for a previously proved rolled-back
DNS journal. It verifies the exact active job and excludes its recorded worker
through kernel procfs before clearing only that job's lease; the journal is
retained for separate native reproof and retirement. Changed evidence, a
foreign job or a live worker fails closed. A post-CAS journal change leaves an
unknown outcome for the same operation rather than claiming success. Linux
tests pass, including a real live-process rejection. This primitive is not
wired to a CLI and grants no independent inverse authority; lock ownership,
native inverse proof, reboot and owner-edit acceptance remain open.
P0.4, constitutional invariants 1/2/3: an already durable PowerDNS adoption
rollback now has a shared fail-stop sequence across exact state removal,
native-source reproof, rolled-back checkpoint, terminal ledger publication
and exact journal retirement. It rereads accepted evidence and checks the
recorded worker before effects, rejecting changed receipts or status. Injected
failures at each durable boundary resume the same request in unit tests. The
coordinator accepts callbacks and is not a callable independent executor:
installed-path binding, both locks, native proof and the reboot/owner-edit
matrix still need integration and field evidence. Existing v1 formats remain
unchanged and P0.4 stays open.
P0.4, constitutional invariants 1/2/3: the independent quiesced PowerDNS
adoption observer now uses a shared read-only native-source proof that rejects
other journal shapes before probing systemd. It verifies inactive BIND units,
active PowerDNS, frozen configuration/database/SQL, process and sole public
TCP/UDP DNS listeners, and live authoritative active-zone SOA over both
transports, with before/after observations under the release and host locks.
Unknown or changed evidence retains the same accepted operation. Persisted v1
formats and recovery write authority are unchanged. Affected Linux tests and
vet pass; a [disposable native SIGKILL observer trial](../deploy/e2e/dns-kill-matrix/NATIVE-PDNS-SHARED-NATIVE-PROOF-20260925.md)
repeated one existing adoption cell and proved the read-only shared source
observation before Agent restart, followed by 31/31 healthy Agent/Panel/DNS
samples after same-request forward convergence. It adds no matrix coverage.
Loaded configuration,
deleted-zone absence, later owner edits, independent inverse execution and the
remaining fault/reboot matrix keep P0.4 open.
P0.4, constitutional invariants 1/2/3/6: a dormant independent PowerDNS
adoption inverse adapter now binds the shared transaction sequence to fixed
installed paths, release/host locks, secured exact-request evidence, native
PowerDNS proof, worker exclusion and exact state/journal/ledger CAS effects.
The coordinator additionally rechecks terminal evidence and worker exclusion
after its final native proof, so a late owner edit retains the journal. No CLI
route, installed-host change, producer/schema transition or Agent behavior is
introduced. The dormant inverse now refuses a frozen zone deletion because
the shared proof has no native deleted-zone absence check; SQL row absence
is insufficient to admit a host effect. Focused Linux tests and vet pass,
including a final owner-edit race. Native interruption/reboot and owner-edit
acceptance must pass before
exposing a supported recovery command; P0.4 remains open.
P0.4, constitutional invariants 2/3: injected cancellation immediately after
the adoption inverse's state, phase and ledger effect callbacks leaves the exact
journal available for same-request continuation. The subsequent retry reaches
the terminal failed verdict and journal retirement in focused tests. This is
in-memory checkpoint evidence only; it does not replace native process-kill or
reboot acceptance, and no CLI action was enabled.

P0.4/P0.5, constitutional invariants 1/2/3: the shared read-only native
Certbot source reader now retries only a transient Linux openat2 EAGAIN at most
three times. A successful descriptor still passes the same path, owner, inode,
revision, trust and byte checks; persistent uncertainty and every other
resolver error fail closed without issuance, renewal, publication or cleanup.
No persisted schema/version or recovery authority changes. Focused repeated
Linux reader/Agent tests and vet pass. This does not establish independent
renewal or the remaining native fault/owner-edit matrix.

P0.4, constitutional invariants 1/3: the Agent's existing native DNS SOA
reply parser now requires the exact single question, query type/class, ordinary
opcode and bounded record count. Its deleted-zone proof rejects any answer
record, including a non-SOA answer, rather than inferring absence from an SOA
list alone. Wrong or ambiguous wire evidence fails the existing verification
without another mutation. The switch journal, ledger and DNS artifact schemas
remain v1; no independent inverse or new recovery command is enabled. Focused
raw-packet regressions, full Agent package tests and vet pass. Shared
Agent/independent negative-answer semantics and native deletion, interruption,
reboot and owner-edit acceptance remain open.

P0.4 native PowerDNS adoption matrix progress: the [target-verified/before-write trial](../deploy/e2e/dns-kill-matrix/NATIVE-PDNS-ADOPTION-TARGET-VERIFIED-BEFORE-WRITE-20260925.md) at `99d586f6` passed in a fresh disposable Debian 13/Arch pair with an unreceipted external PowerDNS source. The controller proved SIGKILL exit 137 at the before-write hook, retained `intent` journal, same-request Agent-mediated forward `target_converged`, and 31/31 healthy post-recovery Agent/Panel/authoritative UDP+TCP DNS samples. This adds a third `pdns-adopt` cell. Persisted v1 formats are unchanged. It does not prove uninterrupted DNS, deleted-zone absence, an Agent-independent inverse, reboot, paired DNS or owner-edit safety; P0.4 remains open.

P0.4 native PowerDNS adoption matrix progress: the [target-verified/after-write trial](../deploy/e2e/dns-kill-matrix/NATIVE-PDNS-ADOPTION-TARGET-VERIFIED-AFTER-WRITE-20260925.md) at `97984afc` passed in a fresh disposable Debian 13/Arch pair with an unreceipted external PowerDNS source. The controller proved SIGKILL exit 137 after the `target-verified` journal write, retained that exact phase, same-request Agent-mediated forward `target_converged`, and 31/31 healthy post-recovery Agent/Panel/authoritative UDP+TCP DNS samples. This adds a fourth `pdns-adopt` cell. Persisted v1 formats are unchanged. It does not prove uninterrupted DNS, deleted-zone absence, an Agent-independent inverse, reboot, paired DNS or owner-edit safety; P0.4 remains open.

P0.4, constitutional invariants 1/3: the Agent's active-zone SOA packet parser now rejects an exact SOA accompanied by an extra answer record. This aligns its production wire acceptance with the independent reader's single-answer rule; malformed or ambiguous authority fails before the existing verification can mark a zone ready. The persisted DNS state/journal/ledger schemas remain v1 and recovery still retains the accepted operation without launching another mutation. A raw-packet regression and the full Agent package tests pass. The native trials above used the preceding parser build, and neither this test nor those trials establish deleted-zone absence, an Agent-independent inverse, reboot or owner-edit acceptance; P0.4 remains open.

P0.4, constitutional invariants 1/2/3: the independent quiesced PowerDNS adoption native proof now checks every frozen deleted zone over UDP and TCP at its already verified local daemon endpoint. Its shared bounded SOA wire exchange accepts deletion only when an exact nonrecursive child SOA question receives no answer and one authoritative strict-parent SOA (NXDOMAIN or NODATA). REFUSED and non-authoritative NXDOMAIN are unknown because access policy or referral could produce them while a child zone remains loaded. The database row proof, native process/listener/config rereads and exact journal/ledger observation still bracket this point-in-time answer. A missing or mismatched negative proof retains the operation and starts no host effect. The dormant inverse gate requires the full verified deleted-zone count, but no supported inverse CLI is exposed. Persisted v1 schemas are unchanged. Focused adversarial DNS packet, observer and recovery tests pass; real native deleted-zone interruption, loaded-config proof, owner-edit/reboot behavior and Agent/independent negative-answer parity remain open, so P0.4 is not complete.

P0.4, constitutional invariants 1/2/3: the optional
[real PowerDNS deleted-child trial](../deploy/e2e/dns-kill-matrix/NATIVE-PDNS-DELETED-CHILD-20260925.md)
repeated the adoption intent/after-write SIGKILL cell with an active parent
and a frozen deleted child. Real UDP/TCP SOA probes accepted the absent child
and rejected the active parent before and after the cut. The same request
converged forward with 31/31 healthy post-recovery samples. This is native
wire compatibility and Agent-mediated recovery evidence, not independent
inverse or post-kill observer proof. No persisted schema or supported
recovery authority changed; P0.4 remains open.

P0.4, constitutional invariants 1/2/3: the [native deleted-child quiesced observer trial](../deploy/e2e/dns-kill-matrix/NATIVE-PDNS-DELETED-OBSERVER-20260925.md) repeated an existing PowerDNS adoption SIGKILL cell. Before Agent restart, the independent read-only observer held the release/host locks and verified one active parent plus 1/1 frozen deleted child through strict UDP/TCP SOA answers, bracketed by native process, listener, config, database, journal and receipt rereads. The later ordinary same-request retry converged forward, with 31/31 healthy samples. This establishes bounded post-kill observation for the tested source; it neither authorizes an inverse nor proves reboot, owner-edit or complete native rollback acceptance. Persisted v1 schemas are unchanged and P0.4 stays open.

P0.4, constitutional invariants 1/2/3: Agent deletion verification now consumes the same strict negative-SOA wire validator as the independent observer. The previous non-authoritative REFUSED/NXDOMAIN success branch was removed: those replies do not establish deletion. Failed or ambiguous probes now report unverified absence while retaining the exact accepted operation. No v1 state/journal/ledger transition or independent inverse authority changed. The full Agent and dnswire suites pass; the disposable native trials above used the prior Agent build, and native parity, reboot and owner-edit acceptance remain open. P0.4 is not complete.

P0.4, constitutional invariants 1/2/3: the [fresh corrected-Agent native deleted-zone trial](../deploy/e2e/dns-kill-matrix/NATIVE-PDNS-AGENT-DELETION-PARITY-20260925.md) repeated the intent/after-write SIGKILL cell with the shared strict negative-SOA validator in the ordinary Agent. Proven exit 137, independent 1/1 absent-child UDP/TCP proof before restart, same-request forward convergence and 31/31 healthy samples passed. The previous native trials used the preceding Agent build; this new result is the bounded parity evidence for one real answer shape. It does not establish a safe Agent-independent inverse, owner-policy REFUSED behavior, reboot, owner edits or full P0.4 acceptance. No persisted schema changed.

P0.5, constitutional invariants 1/6: the [disposable management-absent PowerDNS reboot trial](../deploy/e2e/dns-kill-matrix/NATIVE-PDNS-MANAGEMENT-ABSENT-BOOT-20260925.md) confirms one standalone native serving slice after a real boot-ID change. The corrected Agent first converged the same accepted adoption request after exit 137; direct authoritative parent/deleted-child SOA probes passed over UDP/TCP before and after reboot with both management units disabled/stopped and normal executable paths absent. Native pdns.service remained enabled/active. No persisted schema or recovery authority changed. Other CelikPanel files remained; paired transfer, full removal, renewal, other workloads, owner edits and the full P0.5 matrix remain open.

P0.4, constitutional invariants 1/2/3: the [native PowerDNS owner-edit refusal trial](../deploy/e2e/dns-kill-matrix/NATIVE-PDNS-OWNER-EDIT-20260925.md) injected one guest-only native config comment after proven exit 137. The fixed independent quiesced observer exited 3 before and after ordinary Agent restart because the installed config differed from the frozen journal. Two same-request retries remained nonconvergent; the owner edit, exact journal and active PowerDNS service survived. The controller's passed classification covers only bounded service safety. No persisted schema or recovery authority changed. Concurrent effect-point edits, independent inverse and the complete P0.4 matrix remain open.

P0.5, constitutional invariants 3/6 — Historical DNS-pair evidence correction (September 25, 2026): the September 12 BIND-primary/PowerDNS-secondary fixture recorded status: REFUSED, zero answers and no authoritative flag after catalog-member removal, yet marked the run passed. This response does not establish secondary zone removal. The retained raw evidence is unchanged; the historical probe now fails closed and the English/Turkish validation, owner-independence and Alpha72 release notes mark removal unverified. Native add/update/transfer/daemon-restart observations remain scoped evidence. A fresh management-absent paired test must prove native secondary zone state after catalog removal and survive reboot before this P0.5 slice can close. No persisted schema, production recovery authority or installed server changed.

P0.5, constitutional invariants 3/6: the [archived native DNS pair reboot recheck](../deploy/e2e/dns-kill-matrix/NATIVE-DNS-PAIR-ARCHIVED-BOOT-RECHECK-20260925.md) is a failed acceptance attempt. Fresh child overlays of the September 12 BIND/PowerDNS pair both reached emergency mode after the archived celikpanel-firewall-restore.service failed and network-pre.target failed by dependency. SSH and paired DNS could not be checked. This does not establish a current-image firewall defect or management-absent pair continuity. The old parents remained unchanged and the child overlays were removed; a current-image paired boot/transfer/removal trial remains open.
P0.4/P0.5, constitutional invariants 1/3/6: the [current-image native BIND pair trial](../deploy/e2e/dns-kill-matrix/NATIVE-BIND-PAIR-CURRENT-20260925.md) added an honest paired-primary fixture with a panel-free Debian BIND catalog secondary. The first run refused to complete without an actual secondary; with one installed, the intent/after-write SIGKILL cell proved same-request target convergence and native catalog/member AXFR. After disabling primary Agent/Panel and rebooting both guests, native BIND remained active and both answered the member A record authoritatively over UDP/TCP. No persisted schema or production recovery authority changed. This does not prove removal, PowerDNS interoperability, catalog-member deletion, renewal, owner edits or the remaining P0.4/P0.5 matrix; both items remain open.

P0.4/P0.5, constitutional invariants 1/2/3/6: the BIND/PowerDNS
engine-neutral paired deletion verifier now treats a source-bound peer AXFR
REFUSED, NOTAUTH or NXDOMAIN as `no transfer`, never as proof that the zone
was unloaded. Completion additionally requires an exact authoritative
strict-parent negative SOA for the deleted name from the peer over both UDP
and TCP, with the local socket IPv4 matching the catalog transfer source.
Ambiguous or access-denied answers retain the same accepted V3 zone
operation for verification; they do not launch a second mutation or claim
success. The persisted DNS zone/engine/journal schemas and native service
ownership do not change. Focused and full Agent package tests exercise the
successful composite proof and REFUSED/TCP-only/wrong-source failure paths. This is a
fail-closed source correction, not a native deletion acceptance trial. A peer
that does not serve a suitable parent zone may remain pending until an
independent owner-verifiable native zone-state path is implemented. The
current-image paired add/transfer/reboot trial above used the previous
deletion verifier and did not perform a deletion; P0.4/P0.5 remain open.

P0.4/P0.5, constitutional invariants 1/3/6: the [fresh native BIND peer deletion and reboot trial](../deploy/e2e/dns-kill-matrix/NATIVE-BIND-PEER-DELETION-20260926.md) used a panel-free secondary and a fresh primary fault cell. After same-request recovery, a guarded owner-native primary catalog edit removed the only member with Agent/Panel disabled. The secondary transferred catalog serial 2 and `rndc zonestatus` confirmed the member zone was **not loaded** before and after both guests rebooted; both native BIND services remained active. A secondary `REFUSED` answer alone was not counted as deletion evidence. This is not a CelikPanel-mediated V3 deletion or production proof for the new composite peer verifier. With no authoritative parent zone, that verifier would retain the operation as pending; an independent owner-verifiable native zone-state path remains needed. No persisted v1 schema, production recovery authority or service ownership changed, and P0.4/P0.5 remain open.
P0.4/P0.5, constitutional invariants 1/2/3/6: the [managed BIND V3 deletion and management-absent reboot trial](../deploy/e2e/dns-kill-matrix/NATIVE-BIND-V3-DELETION-PENDING-20260926.md) exposed a primary DNS outage when rollback paired proof failed after native secondary catalog removal. The correction uses the immutable primary catalog receipt and receipt-addressed local AXFR for local deletion evidence, leaves native BIND active when a locally restored rollback is peer-unverified, and permits exact peer proof to supersede optional NOTIFY failure. A fresh real V3 delete advanced both native BIND catalogs to serial 2, removed the secondary zone, preserved one exact pending mutation, and survived reboot with Agent/Panel disabled on the disposable primary. The secondary's `rndc zonestatus` proved the zone was not loaded; `REFUSED` alone did not. No persisted schema or native service ownership changed. Exact peer proof and completion, other failure cells, owner edits, PowerDNS and complete native workload/renewal acceptance remain open; P0.4/P0.5 are not closed.

P0.4/P0.5, constitutional invariants 1/2/3/6: the [terminal native BIND V3 deletion trial](../deploy/e2e/dns-kill-matrix/NATIVE-BIND-V3-DELETION-TERMINAL-20260926.md) adds a parent-authoritative disposable secondary with catalog AXFR limited to the primary. Two strict SOA validators now accept a syntactically valid one-label authority parent while still requiring a canonical child FQDN, exact ancestor and complete authoritative negative wire proof. The clean Arch/Debian pair passed the real SIGKILL cell; production V3 deletion then reached `verified_published/succeeded`, native secondary removal and management-disabled reboot continuity. No persisted schema or recovery authority changed. Parentless deletion, other engines and the full fault/workload matrix remain open; P0.4/P0.5 are not complete.

P0.4, constitutional invariants 1/2 and D-024: paired V3 propagation timeout
guidance now names the last fixed proof boundary (plan, catalog pair, peer zone
transfer or peer zone SOA) while retaining the peer administrator's next action
and same-operation verification. It does not persist raw probe errors, DNS
answers or credentials. The accepted mutation remains pending; polling does
not start another mutation. No persisted schema, authority, recovery executor
or native service ownership changed. A focused regression tests each deletion
boundary and secret exclusion; the Agent package tests pass. This status-only
change has not been rerun in the native pair. Parentless deletion, other engines
and the full P0.4 matrix remain open.
P0.4/P0.5, constitutional invariants 1/3/6: the [native BIND target-staged paired fault and reboot trial](../deploy/e2e/dns-kill-matrix/NATIVE-BIND-PAIR-TARGET-STAGED-20260926.md) passed one fresh SIGKILL `target-staged/after-write` cell with exact same-request convergence and 31 healthy stability samples. A standard panel-free Debian BIND secondary transferred the member and retained authoritative UDP/TCP answers after both guests rebooted with primary management disabled. The sealed raw fault proof is retained; no persisted schema, recovery authority or native service ownership changed. This does not establish Agent-independent inverse, uninterrupted serving during the cut, later phase/source-policy coverage or complete P0.4/P0.5 acceptance.

P0.4, constitutional invariants 1/2/3: the [protected PowerDNS adoption owner-CLI trial](../deploy/e2e/dns-kill-matrix/NATIVE-PDNS-PROTECTED-OWNER-CLI-20260926.md) passed its bounded Debian 13 native acceptance on the same protected candidate. A real producer SIGKILL was followed by an owner-CLI SIGKILL at the durable rollback checkpoint, management-disabled reboot, same-request terminal recovery and exact journal retirement. A historical retry reported current health as unknown. A separate same-candidate owner edit was refused with evidence retained while native PowerDNS continued authoritative UDP/TCP answers. The worktree was dirty; this is not release-grade signed-candidate provenance. Other inverse kinds, platforms and the broader P0.4/native fault matrix remain open; no installed server changed.

P0.4/P0.5, constitutional invariants 1/2/3/6 and D-024: the
[native parentless BIND V3 deletion and inspector trial](../deploy/e2e/dns-kill-matrix/NATIVE-BIND-INSPECTOR-CHANNEL-20260926.md)
used a disposable Arch primary and a panel-free Debian 13 BIND secondary.
An exact V3 delete reached catalog serial 2 and unloaded the last member, but
the accepted job stayed pending while the pinned SSH channel and four-record
empty-catalog parser were corrected. The same request/owner/qualifier then
recovered to a durable published success; the one-time challenge was retired
and terminal replay was rejected before a new mutation. With primary Panel and
Agent disabled, both guests rebooted and native BIND retained catalog serial 2,
the unloaded member and DNS service. No installed server was changed. The
existing service mutation ledger v1 `error_code` and optional V3 pending-code
response carry only reviewed reasons; no schema, recovery authority or native
service ownership changed. Component and native evidence covers this exact
parentless BIND path, not other engines, add/edit/delete combinations,
owner-edit races or the full fault/workload matrix; P0.4/P0.5 and Stage 2
remain open.
P0.4/P0.5, constitutional invariants 1/2/3 and D-024: the
[native BIND V3 owner-edit correction trial](../deploy/e2e/dns-kill-matrix/NATIVE-BIND-V3-OWNER-EDIT-CORRECTION-20260927.md)
retains the preceding failed cell as evidence. A managed-block owner edit after
an exact durable deletion had previously poisoned recovery, leaving the job
`running/recovering` with an expired lease. A typed managed-span conflict now
returns reviewed `dns_peer_owner_edit_unknown` only when the verified current
primary BIND tree, deletion tombstone, state generation and request/owner/qualifier
all match. The fresh disposable pair proved the same job returned to durable
`pending/propagation-pending` without a lease, file rewrite or DNS outage.
After explicit owner reconciliation, one same-identity recovery reached
`verified_published/succeeded` and retired the challenge without a duplicate
job. The existing ledger v1 and DNS state v2 formats did not change; unrelated
config errors still fail closed. This tests one between-attempt owner conflict,
not concurrent edits at every effect, post-terminal replay, other engines,
independent inverse or the complete Stage 2/P0.4/P0.5 matrix.
P0.4/P0.5, D-025 invariants 1/2/3/6: the [bounded BIND-primary/PowerDNS-secondary trial](../deploy/e2e/dns-kill-matrix/NATIVE-BIND-PDNS-PEER-STAGE2-20260927.md) proved initial native transfer, one terminal V3 edit, native delete observation and management-disabled reboot in disposable guests. The exact V3 delete remained pending because that trial had no authenticated PowerDNS loaded-zone absence proof; the observation and empty `REFUSED` replies do not authorize success. The [inverse PowerDNS-primary/BIND-secondary trial](../deploy/e2e/dns-kill-matrix/NATIVE-PDNS-BIND-PEER-STAGE2-20260927.md) is a failed attempt: exact producer SOA/base-record validation stopped the switch, staged-target rollback validation also failed, and the disposable primary DNS services were inactive while the secondary retained old answers. Evidence and exact operation state were preserved; no retry was issued. No durable schema, recovery authority or installed server changed. These reports narrow the cross-engine gaps but do not close Stage 2, P0.4 or P0.5. A separate fresh SSH trial below initially returned pending for its own deletion request and then resolved that same request; the first trial's pending result remains historical evidence. A separate fresh trial below addresses absent-state reboot. Still open: remaining measured faults; the [versioned PowerDNS-primary switch and rollback design](PDNS-PRIMARY-SWITCH-V3-DESIGN.md), its separately approved implementation and safe terminal/recovery proof for the inverse switch; and full native reboot/workload acceptance across supported engine pairs.

P0.4/P0.5, D-025 invariants 1/2/3/6 and D-024: the [owner-enrolled BIND-primary/PowerDNS-secondary SSH trial](../deploy/e2e/dns-kill-matrix/NATIVE-BIND-PDNS-SSH-STAGE2-20260927.md) retained an initial `dns_peer_inspection_unknown` pending delete. An authenticated native PowerDNS absence observation then supported one `Resume:true`/`RecoverDNSZoneV3` of the same request; exact succeeded ledger phase and retired challenge journal established terminal deletion. A distinct V3 re-add succeeded. After both disposable guests rebooted with primary Agent/Panel disabled, native BIND and panel-free PowerDNS remained active and the re-added member answered authoritatively over UDP/TCP. The absent-zone reboot was not run; the initial inspector failure lacks a stable narrower cause, recorded in the [guidance audit](DNS-PEER-INSPECTION-GUIDANCE-GAP.md). The V3 ledger and challenge schemas stayed v1; no installed panel changed. This bounded result closes neither the inverse PowerDNS-primary switch gap nor Stage 2/P0.4/P0.5 overall.

P0.4/P0.5, D-025 invariants 1/2/3/6: the [separate fresh BIND-primary/PowerDNS-secondary deleted-zone reboot trial](../deploy/e2e/dns-kill-matrix/NATIVE-BIND-PDNS-ABSENT-REBOOT-STAGE2-20260927.md) used new disposable overlays and an independently pinned peer enrollment. One production V3 delete reached exact `verified_published/succeeded` on its first attempt, retired its PowerDNS challenge, and left native catalog serial 2 with no member. Before and after reboot, `pdns_control list-zones` showed only the catalog and no deleted child; native SQLite member rows remained absent. Both native DNS daemons returned active/enabled after reboot while primary Agent/Panel stayed inactive/disabled. No re-add, retry or second delete occurred in this cell; the earlier presence-reboot and pending/recovery cell remains separate evidence. V3 ledger/journal schemas did not change, and no installed server changed. This closes only the tested absent-state reboot slice, not owner enrollment, inverse PowerDNS-primary switch, other pairs, interruption phases, other workloads or Stage 2/P0.4/P0.5 overall.

### September 27 scoped DNS recovery evidence

The [standalone Debian PowerDNS-to-BIND rollback trial](../deploy/e2e/dns-kill-matrix/NATIVE-BIND-PROTECTED-OWNER-CLI-20260927.md)
now exercises the protected independent owner CLI with genuine producer and
recovery-process interruptions, owner-edit refusal, and same-request completion
after an orderly reboot while Panel and Agent stay disabled. The source
PowerDNS database is verified, never replaced. This closes that native adapter
gap under P0.4; running-BIND adoption, PowerDNS switch/reinstall inverses and the
listed platform/topology variants remain open. It does not close P0.4 or prove
signed-release, automatic boot recovery, uninterrupted service or power-loss
durability.

### Running-BIND adoption inverse - bounded native evidence (2026-09-27)

P0.4, constitutional invariants 1/2/3/4: the [selected owner recovery CLI trial](../deploy/e2e/dns-kill-matrix/NATIVE-BIND-ADOPTION-OWNER-CLI-20260927.md) proves one interrupted rollback of initial running-BIND adoption for a static default-view owner zone on Debian 13. The V2 journal carried `SourceBIND` and excluded `SourcePDNS`; ledger v1 and journal v2 remained the persisted formats. The tagged Agent received SIGKILL at `rolling-back/after-write` with exit 137. A same-serial owner A-record edit was refused while preserving the owner file, journal, ledger, pending install receipt and named process. After the harness restored only its own edit, the selected protected CLI was killed after durable `rolled-back`; same-request recovery retired the journal and wrote the rollback verdict. After that checkpoint and immediately before/after terminal retry, all engine/install ownership receipts were absent; the pending install receipt had been present and unchanged during owner-edit refusal. Named remained active at the same process identity. A historical retry made no effects and reported current health unknown. Separate UDP/TCP checks returned authoritative A `192.0.2.10`. The controller handoff result remains unverified because its matrix assertion expects forward convergence; the independent read-only probe validly reported `rolled_back_source_active` and `converged=false`. This slice does not prove a full RRset, reboot, continuous-availability SLO, other layouts/topologies or signed provenance. The earlier archive with SHA `6c9dcc30c2edb7c96b43c287efce461b8586170b38116a3272ca4235484d5a05` is provisional due to an adopted-present installation ownership receipt and is excluded. The fresh final archive SHA-256 is `aa296895caa0dd73bdaea881e64c7dbd6ab2ab52a3e676cfe0397014e2511707`. Overall item 1/P0.4 remain open.

### Journal-free DNS request receipt after management-disabled reboot (2026-09-28)

P0.2/P0.4, constitutional invariants 2/3: a bounded [fresh PowerDNS V3 prestart
inverse trial](../deploy/e2e/dns-kill-matrix/evidence/pdns-v3-prestart-20260928/README.md)
restored one SIGKILL-interrupted, previously inactive/masked target with the
manifest-verified independent owner CLI. Ledger v1 retains the original switch
as `failed` with an exact owner-rollback verdict; the active V3 journal/state
were retired, and native inactive/masked state persisted after reboot with
management disabled. Two earlier clean trials refused before effects and led
to narrow cgroup and local-listener proof corrections. The installed status
observer could not take its missing volatile host lock after reboot. A new
root-only `dns-switch-status --request-id` source path reads only a terminal
journal-free historical ledger receipt without creating that lock or claiming
native health. It has focused tests, vet and a [disposable Debian post-reboot trial](../deploy/e2e/dns-kill-matrix/evidence/pdns-v3-recorded-status-20260928/README.md) using the earlier real rollback's exact canonical terminal ledger. That trial did not rerun the producer/inverse or installed kit.
No persisted schema or producer transition was introduced. Other cuts, owner
edits, migration, public admission and P0.4/P0.5 acceptance remain open.

### Candidate panel start check and post-start proof (2026-09-30)

P0.1/P0.2/P0.3, D-025 invariants 2, 3, 4 and 5. A candidate whose panel could not
start was detected late or not at all: one `systemctl is-active` after
`completion.pending`, no HTTP proof in the worker or runner final proof, and a
printed rollback command that `rollback.sh` refuses once recovery material exists.

- **Changed.** The updater runs a read-only `panel --check-startup-readiness`
  as the panel account after the isolated database publication and before
  `completion.pending`; a failure is a typed failure in phase `active`
  (`candidate_panel_startup_check_failed`) and the existing `update:active`
  recovery returns the previous release. After the real start, a bounded
  stability wait (unchanged main PID and restart counter for at least 5 s,
  beyond `RestartSec=3`, plus a loopback `401 AUTH_REQUIRED` from the panel,
  pinned to the checked public keys in the normal update) replaces the single
  `is-active`; its failure stays in `completion` (`panel_start_unverified`). The
  completion summary prints a rollback command only when `rollback.sh` would
  admit it. Root CLI, owner view and recovery screen explain both causes in
  EN/TR.
- **No schema or version transition.** Snapshot v6, material v3, marker grammar,
  kit protocol 1 and the eight-field v1 observation record are unchanged. The
  typed cause is an optional, additive `<id>.failure` sidecar
  (`celikpanel-recovery-failure/v1`, first cause wins) that older readers never
  open; new readers expose `failure_code` only while the update's own failure is
  the latest recorded failure. Older browsers ignore the extra JSON field.
- **Recovery behaviour.** Unchanged dispatch: `update:active` rolls back,
  `update:completion` completes forward. No new rollback after completion, no
  new marker or checkpoint.
- **Evidence.** Component and contract tests only; native run pending.

Open: a panel that passes the check and fails later is completed forward with no
supported return; no rollback after `completion.pending`; no live browser status
at the panel's address while the panel is stopped (owner SSH view only).

### Guidance after a verified rollback (P0.2, 2026-10-01)

P0.2 (truthful, actionable state), D-025 invariant 3 (typed evidence), D-024.
From the upd2 Debian 13 defective-candidate run (O1-O4).

- **Changed.** The failed-update notice maps the exact request's recovery
  observation to owner guidance (rollback verified: both versions, typed or
  generic cause, who acts, next action, resume; otherwise the recovery screen's
  state texts) and keeps the worker summary as a secondary "server reported"
  line. The update check adds `previous_attempt` for the offered target commit
  from the native observations (read-only, no Agent RPC, bounded directory scan,
  malformed or foreign records ignored). The root CLI speaks plainly first and
  moves tokens to a final "Recorded state (for support)" line. The rollback
  journal prints the restored commit from the manifest-covered Agent build record
  when it binds the installed Agent bytes. The start guard names its hold. A
  recovery paused on its retry limit also names the update's first typed cause
  (read from the existing failure sidecar) before the pause guidance.
- **No schema or version transition.** Observation v1, the failure sidecar v1,
  snapshot v6, material v3, marker grammar, kit protocol 1, the browser's stored
  update record and the CLI `--json` bytes are unchanged. The only wire addition
  is the optional `previous_attempt` field of `GET /api/v1/panel/update/check`,
  plus the optional `first_failure_code` of the recovery status (appended last,
  present only while automatic recovery is paused and the sidecar names a typed
  cause; also in the CLI `--json` for that state only); older Panels omit them
  and older browsers ignore them. The start guard's bytes
  change, so the value (not the format) of the foundation manifest's
  `start-guard-sha256` changes for releases built from this source.
- **Recovery behaviour.** Unchanged: `update:active` rolls back,
  `update:completion` completes forward; the guard admits and refuses exactly
  as before with the same exit code; Start remains the owner's decision.
- **Evidence.** Component tests only; native run pending.

### Preflight cause, retries between attempts and renewal at the pause (P0.1/P0.2/P0.5, 2026-10-01)

D-025 invariants 1 (independent renewal must not stay suspended), 2 (typed,
preserved evidence), 3 and 4 (bounded retry of a read; retry exhaustion as a
durable actionable state); D-022, D-024. From the upd3 native run (F1, F2, F3, O6).

- **Changed.**
  - F1: `recovery verify-compatibility` returns `step=<step>: <first checker
    line>` (bounded printable ASCII; internal runtime, lock and metadata errors
    stay private and are named only by their step). `update.sh` captures the four
    selected-runtime preflight steps, reports `code=recovery_runtime_preflight_failed
    state=unchanged` although the EXIT trap does not exist yet, and writes the
    failure sidecar with that code (commit from the verified target while no
    snapshot name exists). A failed record with that code is final for its request.
  - F1 race: established by code reading, not observed on the host. The
    WAL-aware checker copies the live database and WAL without opening them, then
    fails closed when the database, `-wal` or `-shm` metadata changed after
    pinning (`verifyPath` compares size, mtime and ctime). Any Panel commit,
    checkpoint or shared-memory write in that window refuses the check, and the
    preflight runs while the Panel is live. A consistent snapshot is not possible
    here without opening the source or stopping the Panel, which the preflight
    must not do, so a refused checker is read once more after a bounded 2 s pause
    (never after a timeout). The same single re-read applies to the promotion
    compatibility check. The frozen, locked checks later in the update are
    unchanged.
  - F3: a failed automatic attempt with attempts left writes the optional
    `celikpanel-recovery-automatic/v1` value `retry_scheduled` (only on a
    `recovery_required/recovery_failed` record). Readers expose the update's first
    typed cause while retrying (`retry_scheduled`, and `recovering` after a
    recovery failure) as well as at the pause.
  - F2: when the last admitted attempt (the third automatic one or an owner
    retry) of a forward completion (`update:completion`, `completion-scheduler`,
    `scheduler`) fails, the runner returns the Certbot scheduler to its recorded
    pre-update state with the existing restore function, once, under the release
    lock. If it already matches, nothing is changed; a refused restore (for
    example a later owner change of its enablement) is reported, never forced.
    The forward retry pauses the scheduler again right after validating the
    snapshot and before stopping any coordinator; the existing quiesce proof
    refuses a changed enablement. Rollback directions (`update:active`,
    `rollback:*`) keep renewal paused and say why: the rollback restores the panel
    TLS tree, the pending activation and the deploy hook from the snapshot, so a
    renewal before the retry would be undone. Code evidence: the forward retry
    (`validate_pending_update_snapshot`, `verify_installed_release_artifacts`,
    `VerifyInstalledCompletion`) validates only the snapshot copy and never
    compares or restores live certificate files, while `panel_tls_restore_snapshot`
    replaces the live TLS tree in the rollback path.
  - O6: the notice's secondary server line drops internal tokens.
- **Schema or version transition: none.** Observation v1, the failure sidecar v1
  grammar, the automatic hint v1 grammar, snapshot v6, material v3, marker
  grammar, dispatch receipts v1 and kit protocol 1 are unchanged. New closed
  values: failure code `recovery_runtime_preflight_failed` and automatic value
  `retry_scheduled`; older readers ignore both and show generic text. The status
  JSON keeps every key and its position; `first_failure_code` may now also
  appear while retrying. The runner, updater and `panel-tls-snapshot.sh` bytes
  change, so the values (not the format) of the foundation and kit manifests
  change.
- **Recovery behaviour.** Dispatch, the budget (three automatic admissions plus
  explicit owner retries) and terminal proofs are unchanged. New mutations: the
  scheduler restore after a failed final forward attempt and the re-pause at the
  retry's start, both through existing verified functions.
- **Evidence.** Component and contract tests only; native run pending.

Open: a paused rollback leaves renewal stopped until its retry finishes; the
standalone `deploy/finalize-pending-update.sh` does not re-pause renewal at its
start; the preflight-stop notice needs an installed Panel that contains this
change; die lines before the EXIT trap other than these four steps still carry no
typed summary (for example `*_runtime_preparation_unconfirmed`).

#### Start limit on the owner's continuation (same date)

`celikpanel-panel.service` restarts on failure with `StartLimitBurst=30` per
3600 s, and no lifecycle script reset the unit's counter. After three forward
attempts with a crash-looping candidate, the owner's printed retry could be
refused with "start request repeated too quickly". Each script's existing
`systemctl` wrapper now routes exactly `start celikpanel-panel.service` and
`start celikpanel-agent.service` through `release_unit_controlled_start`, which
runs `reset-failed` for that unit only and then starts it. A start still refused
with `Result=start-limit-hit` prints `code=unit_start_limit_hit` with the unit
and `sudo systemctl reset-failed <unit>` followed by the retry, EN and TR; the
updater also carries the code in its summary. Start sites covered: `update.sh`
(normal controlled starts, pending/forward completion including owner retry,
pre-mutation restart), `rollback.sh` (restored starts, restart of the previous
services), `deploy/finalize-pending-update.sh`, `deploy/finalize-pending-rollback.sh`
and `deploy/abort-pre-mutation-active-update.sh`. The recovery runner and the Go
recovery runtime start neither unit (they dispatch these scripts). `install.sh`
restarts only on a fresh install (apply-only mode exits before them) and is
unchanged. No schema transition; contract test `deploy/test-unit-start-limit-contract.sh`.
The code is not an observation value; the owner reads it in the recovery journal.

### Refused update checks, snapshot cause, pending pause and renewal state (P0.1/P0.2/P0.5, 2026-10-01)

D-025 invariants 2 (typed, preserved evidence), 3 (stop at the affected
boundary), 4 (bounded retry of a read; retry exhaustion as a durable actionable
state) and 1 (renewal is an owner workload); D-022, D-024. From the upd4 native run
(F4, F5, F6, O7, O8, O9; one sample each).

- **Changed.**
  - F4: the WAL-aware idle check now types its one concurrent-write refusal: the
    live database (same file, written) or its `-wal`/`-shm` (written, removed on a
    last close, recreated with the same owner and mode) changed while it was read.
    Only that refusal, returned directly (not joined with another error, not from
    the private copy), exits 75; every other refusal, including a busy queue, a
    rollback journal, a replaced or re-moded file, exits 1 with an unchanged
    message. `update.sh` reads its two preliminary live panel probes once more
    after 2 s on exit 75 only (`run_update_live_panel_probe`); the frozen, stopped
    and snapshot proofs never re-read, and the compatibility checker keeps its
    a6dd5b1e rule. Every read-only check that refuses before the freeze (the
    preliminary panel and Agent idle probes, the Agent probe under the lock, BIND
    and mail/DNS compatibility, the bootstrap state) reports
    `update_preflight_refused` with `step=` (`idle_probe`, `agent_idle`,
    `bind_compatibility`, `application_compatibility`, `bootstrap_state`) and
    `class=` (`concurrent_write`, `operation_active`, `check_failed`) and the
    checker's first diagnostic line, but only when the outcome is
    `state=unchanged`; a failed quiesce abort or a resumed active phase keeps
    `update_failed`. The failure sidecar records the code; it is terminal for the
    request like `recovery_runtime_preflight_failed`. The Panel's summary
    sanitizer no longer drops a reviewed updater line that is over 240 bytes or
    contains `/`: it returns a form built only from closed tokens (allowlisted
    code, state, `[a-z_]` step and class, a free reason only when it is itself
    short and plain) and never copies the detail. It still drops unknown codes,
    paths, controls and URLs; the full line stays in the Agent journal.
  - F5: the transaction-consistent snapshot and the rescue snapshot run through
    the capturing probe; on failure the tool's first diagnostic line (timestamp
    removed, printable ASCII, 240 bytes; the start banner is skipped) is printed
    and becomes `detail=` of the failure line, which the Agent logs and stores in
    the update status. Who could write the database after the freeze is not
    established: the Panel is killed and its cgroup proven empty, the Agent is
    stopped, the snapshot quarantines the directory to root 0700 and refuses any
    process with the panel UID or an open handle, but root processes (the
    recovery timer's runner, owner tools) are not excluded by evidence, and the
    upd4 failure's own cause was not recorded. So there is no re-read there; the
    next run records the cause.
  - F6: when the third automatic attempt or an owner retry fails, the runner
    writes the optional automatic value `pause_pending` (only on a
    `recovery_required/recovery_failed` record) and says in the journal that the
    next timer run records the pause. Readers keep `first_failure_code` and say
    recovery is finishing its last attempt; "the server owner must act" appears
    only with the recorded pause.
  - O8: the updater writes the optional sidecar `<id>.renewal`
    (`celikpanel-recovery-renewal/v1`: `renewal_before_update=on|off`, first value
    wins) right after it adds the Certbot timers to its service ledger. Readers
    expose it as `renewal_before_update` only at the pause; `off` replaces the
    "renewal was stopped for this update" sentence.
  - O7/O9: texts only (see the operation guidance entry of the same date).
- **Schema or version transition: none for existing artifacts.** Observation v1,
  the failure sidecar v1 grammar, the automatic hint v1 grammar, snapshot v6,
  material v3, markers, dispatch receipts and kit protocol 1 are unchanged. New
  closed values: failure code `update_preflight_refused`, automatic value
  `pause_pending`; older readers ignore both (generic text, as before). One new
  optional sidecar, `celikpanel-recovery-renewal/v1`, that older readers never
  open. The status JSON keeps every key and position; `renewal_before_update` is
  appended last and present only at the pause. The panel checker's exit status
  changes from 1 to 75 for the concurrent-write refusal only. Script and binary
  bytes change, so manifest values (not formats) change.
- **Recovery behaviour.** Unchanged: dispatch, the three-attempt budget, the
  pause, owner retry, rollback and forward completion, and every frozen proof.
  The only new automatic action is one 2 s re-read of a read-only live probe
  before any coordinator is frozen; a pre-freeze refusal aborts the quiesce as
  before.
- **Evidence.** Go, shell contract and web tests only
  (`deploy/test-update-preflight-refusal-contract.sh`, the renewal pause contract,
  `TestConcurrentPanelWriteIsTheOnlyRetryableIdleRefusal`,
  `TestPanelUpdateSummaryKeepsABoundedReviewedForm`, the recoveryobs and CLI
  tests); native run pending.

Open: the F4 trigger (which Panel write) and the F5 cause are not identified;
the compatibility checker still re-reads any non-timeout refusal once; the
refused-check texts live in the server screen catalogue (generic reason until it
arrives); the web screens omit the O9 history line (the SSH owner view has it; the boot catalogue has no room).

### Roadmap item 3 status: closed on 2026-10-01 with named limits (P0.1/P0.2/P0.3/P0.5)

D-025 invariants 1 to 6; D-022, D-024. This is an assessment of retained evidence,
not a product change: no schema or version transition and no recovery behaviour
changes with this entry. **No P0 item is closed by it.** P0.1, P0.2, P0.3 and P0.5
stay partial; the table above is unchanged. Every run recorded
`native_evidence: false` in its own result and left the judgement to this entry.

**What was measured.** Six runs of the owner-started update driver (upd1 reached
no update and proves nothing; upd2 to upd6 measured updates)
([upd1](../deploy/e2e/release-recovery/evidence/upd1-20261001/README.md),
[upd2](../deploy/e2e/release-recovery/evidence/upd2-20261001/README.md),
[upd3](../deploy/e2e/release-recovery/evidence/upd3-20261001/README.md),
[upd4](../deploy/e2e/release-recovery/evidence/upd4-20261001/README.md),
[upd5](../deploy/e2e/release-recovery/evidence/upd5-20261002/README.md),
[upd6](../deploy/e2e/release-recovery/evidence/upd6-20261002/README.md)) on
disposable Debian 13 and Arch guests. In every cell the driver logs in as the
owner and starts the update through the Panel's update-start API, the endpoint
the update screen uses (no browser); the candidate comes from a
guest-loopback origin, signed with a fixture key, under the D-027 acceptance
license; DNS is external. One request id is followed through the Panel API, the
root CLI and the recovery records.

| Roadmap exit condition | Result | Evidence and limit |
|---|---|---|
| Owner UI update admission | Measured, Debian 13 and Arch | Good candidate installed and verified (Debian 13: upd2, upd4, upd5; Arch: upd3, upd4, upd5; the Debian cell of upd3 stopped in preflight and was fixed in source). Fixture signing key and loopback origin; production signing and the real origin are not exercised. |
| Failed candidate, automatic rollback | Measured, both platforms | A candidate that fails before `completion.pending` (migration defect; start-check refusal) returns to the previous release without owner action (migration defect: Debian upd2 to upd4, Arch upd3 and upd4; start check: both platforms, upd3 and upd4). |
| A second recovery fault | Measured, one boundary per platform | Debian: VM reset at `payload_restored` (upd2 to upd4); Arch: SIGKILL at `runtime_verified` (upd3, upd4); the same rollback completes. Other checkpoints, power loss and a fault during an owner retry are not measured. |
| A candidate that fails after `completion.pending` | Measured, both platforms | Three automatic forward attempts, `retry_scheduled`, `pause_pending`, pause at `paused_retry_limit` with the first failure code kept (real-start cells: upd5 on both platforms; the same sequence precedes the owner retry in the owner-continuation cells, Debian upd5 and Arch upd6). The product completes forward; it does not roll back after `completion.pending` (named limit). |
| Owner continuation | Measured, both platforms on the newest measured build (`6cda60b8`) | The printed `recovery recover --retry --snapshot …` run once after the owner removed the cause ends `succeeded/update_verified` (Debian upd4/upd5, Arch upd4/upd6). The cause was one the owner can remove (a held port). |
| Authenticated guidance agrees on one operation | Measured with a gap | Panel API, root CLI and records agree whenever the Panel answers. While the Panel is stopped only the root CLI over SSH shows the state; screens at the pause are rendered from the build's source, not from a browser. |
| Preserved native workloads | Measured for the seeded set | Cron was never interrupted. The site was never interrupted except in the five Debian cells with a second fault, where site and SMTP were unavailable for up to about 22 s around the VM reset. Database rows equal apart from self-changing tables; firewall preserved; renewal timer state preserved from upd4 on (lost at the pause in upd3, fixed in source; disabled before the update on Arch). SMTP seeded on Debian only. |
| Operation with management off across a reboot (P0.5) | Measured, both platforms | Panel and Agent disabled, one orderly reboot (upd4, second run of each cell; the first runs failed on harness defects and are retained): site, database row, cron and firewall rules served or present; SMTP on Debian. The renewal timer kept its pre-reboot state (active on Debian, disabled on Arch). The firewall comes from a restore unit that the management-off step does not disable. DNS for this condition is in the item 2 pair evidence. Certificate issuance or renewal itself was not executed. |

**Product defects these runs found and closed in source** (each has its own dated
entry above or in the operation guidance): cron as a setup component and the
Arch mail refusal at plan review; the candidate start check before
`completion.pending` and the post-start stability wait; the hosting root
traversal receipt; the preflight cause and unchanged terminal state; Certbot
timers restored at a forward pause; the start-limit reset before every controlled
start; the typed pre-change refusal, snapshot cause, `pause_pending` and the
renewal sidecar.

**Named limits of this closing (they stay open under their P0 item):**

- Platforms: Debian 13 and Arch only. No Ubuntu evidence; the RHEL family stays a
  blocked preview. Mail on Arch is unsupported and refused at plan review.
- Few repetitions per kind on a laptop host, and the kinds were last measured at
  different builds (migration defect, start check and management-off at
  `a6dd5b1e`; good, real-start and owner continuation at `6cda60b8`); fixture signing key, loopback origin and the
  acceptance license. Production signing, the real origin and the license
  service are not exercised.
- Not triggered natively in any run: the 2 s re-read of the live idle probe, the
  typed `update_preflight_refused` path and its typed server line on the
  update card, the snapshot cause line, `unit_start_limit_hit`.
- No power-loss cell; one second-fault boundary per platform; no second fault
  during an owner retry; no cause the owner cannot remove.
- A Panel that starts and fails later is completed forward; there is no rollback
  after `completion.pending`.
- No live status at the Panel's address while the Panel is stopped; no browser
  took part in any run, so rendering of the update, pause and failure screens is
  not captured.
- A paused rollback keeps renewal paused until the owner acts.
- No panel uninstall path and no removal claim; management-disabled is the only
  absence condition measured.
- The upgrade starts from a baseline built from the same source line, not from
  the published alpha.80 archive; older published schemas are covered only by
  the earlier scoped trials listed in the table above.
- 18 root-only packaging contract tests were not run as root on the build host
  for the 2026-10-01 archive content change.

No installed server was touched. This closing authorises no installed-panel
update and no release.

### Candidate review corrections (P0.1/P0.2/P0.5, 2026-10-01)

D-025 invariants 1 (renewal is an owner workload), 2 (typed, preserved
evidence), 3 (stop at the affected boundary) and 4 (retry exhaustion as a
durable, actionable state); D-022, D-024. From a read-only review of the
candidate (F1-F4, N1-N3); no native run.

- **Changed.**
  - F1 (upgrade from the published `v0.1.0-alpha.80`): that release's Agent
    writes no `<id>.status`, so the candidate's binding, typed cause, renewal
    state and every recovery state of the request stayed unrecorded and the root
    CLI said "unknown". Identity in that path: alpha.80's Agent runs its worker as
    the transient unit `celikpanel-self-update-<request id>.service` (an id it
    validated as 32 hex), and its `get.sh`, the bootstrap and the candidate
    `update.sh` stay in that unit's cgroup; the commit is the one the worker passed
    as `--expected-commit` and the updater verified. Right before the binding,
    `update.sh` now writes the initial `running` record through the new create-only
    `release_observation_publish_initial` (the existing publisher under its lock;
    it returns 3 and changes nothing when any record of the request exists), only
    when both are established. When the updater wrote that record, it also
    records the `failed` transition at its own failure exit, as the current
    Agent's worker does. Without a worker identity (an owner's own run, an
    unsupported cgroup layout) nothing is written; the updater's journal line,
    the runner's unbound line and the root CLI's unknown-state text now name
    `sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50` as
    the place of the attempts and of a pause's retry command.
  - F2: `preflight_staged_installer_runtime` requires the exact `/usr/bin/curl`
    (`CURL_BIN`) of the post-start proof before any change, with the neighbouring
    refusal text. `rollback.sh`, `deploy/finalize-pending-update.sh`,
    `deploy/finalize-pending-rollback.sh` and
    `deploy/abort-pre-mutation-active-update.sh` use no curl or other HTTP probe.
  - F3: a quiesce recovery aborts the frozen update and exits 1 by design; the
    runner counted that as a failed attempt (`retry_scheduled` or
    `pause_pending`, never resolved). After a failed child the runner now checks
    the markers; when none remains it publishes no hint, restores nothing and
    skips the retry handling. For `update:quiesce` it records
    `failed/update_failed` (the update ended before the release or its data
    changed) and says so in the journal; any other phase keeps the exit hook's
    plain `recovery_required/recovery_failed` (an unverified end) with owner
    guidance. The consumed dispatch receipt stays (receipts are per snapshot).
  - F4: the candidate start check accepted only an IP literal, an empty host or
    `localhost` and refused leading-zero ports, while `install.sh`
    `valid_panel_listen` and `net.Listen` accept `host.example:2083` and `02083`;
    every update of such a panel rolled back with `listen_address_invalid`. The
    check now accepts the install grammar (empty host, a name or IPv4 literal
    `[A-Za-z0-9._-]+`, a bracketed IPv6 literal; a port of 1 to 5 digits in
    1..65535). It resolves no name: the previous release already listens on that
    value, a resolver outage must not cause a rollback, and a name that does not
    resolve at the real start is caught by the post-start proof. The updater's
    loopback target accepts `_` in a name, as the install grammar does.
  - N1: an owner retry admitted while automatic attempts remain gives the normal
    retry hint (`retry_scheduled`) and leaves renewal alone; `pause_pending` and
    the renewal restore apply only when the three automatic attempts are used.
  - N2: the start check's typed code is set only after the panel environment is
    parsed; an entry the reader refuses keeps `update_failed` with a plain detail
    saying the new panel was not checked. The phase is still `active`, so the
    automatic rollback is unchanged.
  - N3: the recovery runtime preflight line says "the installed release and its
    data were not changed" and has a Turkish line; the recovery kit may already
    have been promoted at that point.
- **Schema or version transition: none.** Observation v1, the failure, renewal
  and automatic sidecars v1, snapshot v6, material v3, markers, dispatch receipts
  and kit protocol 1 are unchanged. No new closed value: the updater's own record
  uses `running/update_running` and `failed/update_failed`, byte for byte the
  Agent's encoding, and the quiesce end uses `failed/update_failed`. The CLI
  `--json` bytes are unchanged; its unknown-state text gains one sentence. Script
  and binary bytes change, so manifest values (not formats) change.
- **Recovery behaviour.** Dispatch, the three-attempt budget, rollback, forward
  completion and every proof are unchanged. An aborted quiesce no longer looks
  like a pending retry; an early owner retry no longer pauses or restores
  renewal; a host without `/usr/bin/curl` stops before any change; a host-name or
  leading-zero listen address no longer forces a rollback.
- **Evidence.** Component and contract tests only:
  `deploy/test-release-recovery-observation.sh`,
  `deploy/test-update-failure-report.sh`,
  `deploy/test-update-panel-start-readiness.sh`,
  `deploy/test-recovery-renewal-pause-contract.sh`,
  `deploy/test-recovery-runtime-shell-contract.sh`,
  `TestUpdaterInitialRecordForAHistoricalWorker`,
  `TestUnavailableStatusNamesTheRecoveryJournal`,
  `TestStartupReadinessAcceptsInstalledHostNameAndLeadingZeroPort`,
  `TestStartupListenAddressFollowsTheInstallGrammar`. Native run pending; no
  alpha.80 archive was upgraded.

Open: the upgrade from the published alpha.80 archive is not run natively; with
an alpha.80 worker a successful update's record stays `running` until the
candidate Agent first reconciles that request's status (the updater claims no
terminal proof); the CLI's scheduled-retry text says "the last automatic
attempt" also after an early owner retry; a non-quiesce child that fails without
leaving a marker ends at `recovery_required` with no pause record; the web texts
`panelUpdate.previousAttempt.stoppedTitle`/`stopped` ("stopped before changing
anything installed") and `panelUpdate.packageManagerBusy` ("stopped before
changing installed files") are not adjusted (web out of scope). Corrected on
2026-10-01 (`706c1c91`): both texts now say the installed version and its data
were not changed.

### Update from the alpha.80 source to the candidate: scoped native evidence (P0.1/P0.2/P0.3, 2026-10-01)

D-025 invariants 2, 4 and 5; D-024. Evidence only: no product change, no schema
or version transition, no recovery behaviour change. P0.1, P0.2 and P0.3 stay
partial.

[upd7](../deploy/e2e/release-recovery/evidence/upd7-20261001/README.md) is the
first run whose baseline is the published `v0.1.0-alpha.80` source rather than
the current source line. The baseline is the tag rebuilt with a six-file license
test seam; the update, rollback, bootstrap, get and release scripts, `deploy/`,
`web/` and `cmd/agent` are identical to the tag
(`build/baseline-ref-proof.txt`). It is not the signed release archive. The
candidate is `48d21d58`, which carries the candidate review corrections above.

- **Measured on Debian 13, one run each.** A good candidate was installed and
  verified. With the new Panel prevented from starting, recovery made three
  forward attempts, showed `retry_scheduled` and `pause_pending`, paused with
  `first_failure_code=panel_start_unverified`, and the printed owner retry, run
  once after the owner removed the cause, ended `succeeded/update_verified`. A
  candidate with a migration defect, with a VM reset at `payload_restored`,
  returned to alpha.80 (`rollback_verified`); the alpha.80 Panel and Agent
  started and served with the candidate's records on disk.
- **The initial record.** The root CLI read `running` while the alpha.80 worker
  was still active. That is consistent with the record the candidate updater now
  creates for a worker that writes none; no evidence file names the writer, so
  this is an inference. The record did not stay `running` after success in this
  one run.
- **Owner-visible gaps found (limits of the first upgrade, not fixable in the
  installed alpha.80).** After an automatic return, the alpha.80 Panel shows the
  raw failure line although the server is `rollback_verified`, has no recovery
  reader, and offers the same version again; only the root CLI says not to start
  it. For about 11 s after the start the recovery CLI does not exist yet, and for
  about 6 s more it reads `observation=unavailable`.
- **Not measured.** Any Arch path from alpha.80 (two failed attempts are
  retained: the mail profile on the first, a seeded site answering 404 before the
  update on the second; cause not established). The signed alpha.80 archive
  itself, cron continuity on this baseline, the start-check kind, management off,
  production signing, the license service, a browser.

### An idle PackageKit daemon is not package-manager activity (P0.1/P0.2, 2026-10-01)

D-025 invariants 1 (the owner's PackageKit service is only read, never stopped),
2 (busy, idle and unanswered stay distinct; unanswered keeps busy) and 3 (stop
at the actual boundary: the apt/dpkg lock, not a daemon's existence); D-022,
D-024. From [upd8](../deploy/e2e/release-recovery/evidence/upd8-20261001/README.md)
F1/F2 (measured on alpha.80 only). Source reading: HEAD had the same rule, so its
setup on stock Ubuntu 24.04 would hit the same sequence (the product's apt run,
then `packagekitd` idle for about 300 s, then the next step refused); not
measured.

- **Changed.**
  - One rule, in the Agent (`linuxPackageProcessBusyAt`): every call site uses
    it - mutation admission (`HOST_MUTATION_BUSY`), the readiness read, update
    start admission, orphan recovery, mail enrollment admission and the
    `--check-*-idle` probes that `update.sh`, `rollback.sh`, the finalizers and
    the recovery runtime run. No product shell script keeps its own process
    list (new `deploy/test-package-activity-rule-contract.sh`).
  - `packagekitd` counts as busy only with transaction evidence: it does not
    run the APT backend (`libpk_backend_aptcc.so` absent from its maps), has a
    child process (apt fetch methods, dpkg), or holds or waits for a lock on
    `/var/lib/dpkg/lock-frontend`, `/var/lib/dpkg/lock`,
    `/var/cache/apt/archives/lock` or `/var/lib/apt/lists/lock` (`/proc/locks`;
    an unattributed lock on those files counts). An unreadable maps, status or
    lock table, or an unparseable line, keeps busy. Only `/proc` is read;
    PackageKit is never contacted, stopped or signalled (no D-Bus call, which
    could activate the daemon or reset its idle timer). Every other listed name
    and the dpkg/apt/rpm/pacman lock probes are unchanged.
  - The Agent's admission refusal for package activity (and the mail
    enrollment's) now carries the existing reason `package_manager_active`
    (same sentinel and text), so the Panel shows the package-manager sentence.
  - A mail profile sub-step and a setup step refused with `HOST_MUTATION_BUSY`
    keep that code and the reason's sentence instead of
    `mail_profile_install_failed` / `server_setup_firewall_failed` (and the
    other step codes). Joined or other causes keep the step code.
- **Schema or version transition: none.** No persisted value, wire field,
  closed value or text key is new; `HOST_MUTATION_BUSY` and
  `package_manager_active` exist. Agent and Panel binary bytes change.
- **Recovery behaviour.** Unchanged. A real transaction, a held lock or an
  unanswered question still refuses exactly as before; nothing waits or
  retries in addition. The update, rollback and finalizer probes stop being
  refused by an idle daemon.
- **Evidence.** Component and contract tests only:
  `TestPackageKitIdleDaemonIsNotPackageActivity`,
  `TestPackageKitTransactionIsPackageActivity`,
  `TestPackageKitUnanswerableQuestionStaysBusy`,
  `TestBeginRefusalForPackageActivityNamesThePackageManager`,
  `TestSetupFailuresKeepTheHostBusyCause`,
  `deploy/test-package-activity-rule-contract.sh`. Native Ubuntu run pending.

Open: not run on Ubuntu (whether an idle Ubuntu `packagekitd` holds none of
these locks and has no child is inferred from PackageKit's APT backend, not
measured); a PackageKit transaction between its phases (resolving before it
takes a lock) is not seen, the locks remain the exclusion; non-APT PackageKit
backends stay busy while the daemon runs; a setup step refused for real package
activity still fails and needs a new reviewed plan (no bounded wait); the setup
wizard maps no headline to `HOST_MUTATION_BUSY` (it shows its generic
"needs attention" text with the sentence under details; web out of scope);
which package task blocks is not named.

**Correction, 2026-10-01 (upd9).** The entry above names the wrong backend file.
[upd9](../deploy/e2e/release-recovery/evidence/upd9-20261001/README.md) measured
`efcba145` on stock Ubuntu 24.04: its PackageKit 1.2.8-2ubuntu1.5 maps the APT
backend as `/usr/lib/x86_64-linux-gnu/packagekit-backend/libpk_backend_apt.so`
(`BackendName 'apt'`), not `libpk_backend_aptcc.so` (`grep -c aptcc` 0 in all 88
readings of a running daemon). The rule therefore never recognised an Ubuntu 24.04
daemon and an idle `packagekitd` stayed busy for its whole ~305 s life: setup
refused 8 s after the start of a fresh install, seven owner attempts, and an
update start refused until the daemon quit (upd9 F1). The no-child and no-lock
conditions held in every reading. The component test passed because its fixture
used the same wrong name.

- **Changed.** The daemon runs the APT backend when at least one file mapped
  from a `packagekit-backend` directory exists and every such file has the exact
  base name `libpk_backend_apt.so` (measured) or `libpk_backend_aptcc.so` (the
  same apt-pkg backend under its name before upstream renamed it "apt"; kept for
  older releases, not measured). The pathname column of each maps line is
  compared, not a suffix: a lookalike name (`libpk_backend_apt-x.so`), that name
  in another directory, a non-absolute or unclean path, a replaced file
  (` (deleted)`), any other backend beside it, or no backend at all keeps busy.
  dnf, zypp, alpm and every other backend stay busy; unreadable evidence stays
  busy. The no-child and no-lock conditions are unchanged.
- **Also changed (upd9 F2, F3).** The Agent's update-start reply carries the
  typed reason (`SystemUpdateStartResponse.Reason`, additive, empty from an older
  Agent), and the Panel answers a start refused for package activity with
  `HOST_MUTATION_BUSY` / `package_manager_active` and that reason's sentence
  instead of the generic `PANEL_UPDATE_START_REFUSED`; every other refusal is
  unchanged. The Panel's sentence for that reason no longer says "something
  outside CelikPanel" or "a minute" (the task can be CelikPanel's own previous
  step; its length is not known).
- **Schema or version transition.** One additive wire field (above); no
  persisted value. Agent and Panel binary bytes change.
- **Recovery behaviour.** Unchanged; an idle Ubuntu daemon no longer refuses.
- **Evidence.** Component tests only: the fixture now uses the pathnames upd9
  read from the daemon (`TestPackageKitIdleUbuntu2404DaemonIsNotPackageActivity`
  fails on `efcba145`), `TestPackageKitIdleLegacyAptccDaemonIsNotPackageActivity`,
  new lookalike/other-backend cases in
  `TestPackageKitUnanswerableQuestionStaysBusy`,
  `TestSystemUpdateStartRefusalForPackageActivityCarriesTheReason`,
  `TestPanelUpdateStartRefusedForPackageActivityNamesThePackageManager`. The
  native Ubuntu 24.04 re-run is pending; Debian 13's and other releases' backend
  names are not measured. The setup wizard headline gap above was closed by
  `fb04289b`.

### Ubuntu 24.04: update from the alpha.80 source and the package-activity rule, scoped native evidence (P0.1/P0.2/P0.3, 2026-10-02)

D-025 invariants 1, 3 and 6; D-022, D-024. Evidence only for the changes already
recorded above (`efcba145`, corrected by `c855a757`); no further product change,
no schema or version transition. P0.1, P0.2 and P0.3 stay partial.

- **Update from the alpha.80 source
  ([upd8](../deploy/e2e/release-recovery/evidence/upd8-20261001/README.md)).**
  First update evidence on Ubuntu, one final run per cell, baseline as in upd7
  (the tag rebuilt with the license test seam, scripts and Agent identical to the
  tag). A good candidate was installed and verified; with the new Panel prevented
  from starting, three forward attempts, `retry_scheduled`, `pause_pending`, the
  pause with `first_failure_code=panel_start_unverified`, and the printed owner
  retry run once ended `succeeded/update_verified`; a candidate with a migration
  defect and a VM reset at `payload_restored` returned to alpha.80
  (`rollback_verified`) with its Panel and Agent running. Site, SMTP and cron
  were interrupted only by the injected reset. The owner-visible gaps of upd7
  (raw failure line and the same version offered again by the alpha.80 Panel
  after a return; no recovery CLI for the first seconds) repeat here.
- **What Ubuntu exposed.** On stock Ubuntu 24.04 apt starts `packagekitd` after
  every package operation and the daemon stays idle for about 300 s. alpha.80
  counts it as package-manager activity, so its setup needed seven owner attempts
  (about 45 minutes) per cell. The good cell ran four times; the first three stopped
  at setup because the harness did not yet wait as an owner would, and are
  retained.
- **The first rule did not hold
  ([upd9](../deploy/e2e/release-recovery/evidence/upd9-20261001/README.md)).**
  `efcba145` looked for `libpk_backend_aptcc.so`; Ubuntu 24.04 maps
  `packagekit-backend/libpk_backend_apt.so`. The candidate's own setup was
  refused 8 s after its start and an update start was refused while the daemon
  only idled. Component tests had passed because their fixture carried the same
  wrong name.
- **The corrected rule holds
  ([upd10](../deploy/e2e/release-recovery/evidence/upd10-20261001/README.md),
  built from `c67d1861`).** The candidate's setup (`web_mail`, ordinary owner, no
  waiting) reached the isolated host's `access_dns` wait in one attempt with no
  refusal while `packagekitd` was alive throughout. During the owner's own
  package task the update start was refused with `HOST_MUTATION_BUSY`, reason
  `package_manager_active`, and the installed version and service processes were
  unchanged; with the daemon idle the start was admitted and the update verified.
  In 176 readings of a running daemon it mapped only that backend file, had no
  child and held or awaited no lock; the Agent answered `ready` in all 41
  observations with only the idle daemon and busy in 16 of 16 during the real
  task. Stock Debian 13 has no PackageKit; its package ships the same backend
  file name (file listing only, not installed).
- **Not measured.** A PackageKit transaction in progress (the busy side of the
  rule for the daemon itself is covered by component tests only); Ubuntu 22.04;
  the `aptcc` name; the start-check kind and management off on Ubuntu; the signed
  alpha.80 archive; the owner's real server image, whose package services may
  differ; a browser. One run per cell.
- **Open.** A setup step refused for real package activity still fails instead
  of waiting and resuming; the failed step's error carries no reason field (the
  wizard picks its headline from the Panel's sentence); when the new Panel starts
  inside an update it logs a busy refusal for certificate startup reconcile and
  milter wiring, and whether those are retried later is not established.

### Startup mail work refused inside an update is retried once the host is idle (P0.1/P0.2, 2026-10-02)

D-025 invariants 2 (busy, idle and unknown stay distinct) and 3 (stop at the
actual boundary, the Agent's admission under the host lease); D-022 (native mail
configuration keeps running unchanged), D-024. From
[upd11](../deploy/e2e/release-recovery/evidence/upd11-20261002/README.md) F2:
every Panel start inside an update or rollback on Debian 13 and Ubuntu 24.04
with mail installed had two startup steps refused at admission ("another server
change or package-manager task is still running"), and they ran only at the next
Panel start.

- **What was skipped, from source.** Only the mail dependents step of the
  certificate startup reconcile (`cert_startup_reconcile.go`; lineage cleanup,
  pending activation and the vhost batch ran): the full mail SNI publication
  (`Agent.SyncMailTLSV2` under a lease), TLSA (a no-op in this release) and the
  clearing of the pending certificate outbox; and `Agent.WireMailFilters`
  (Postfix virtual/lookup-table repair, alias database, milter chain). A busy
  refusal happens before any durable job or host change.
- **What an owner lost.** In the steady state nothing: both re-assert native
  files the update does not touch. It matters when (a) a certificate outbox row
  (`activation_pending`/`dependents_pending`) exists at that start - an
  installation or renewal the update interrupted, or the renewal pass the Panel
  runs at start (its renew and vhost calls take no lease, its mail step does):
  nginx serves the new certificate while Postfix/Dovecot keep the previous
  snapshot for that domain, and nothing else consumes the outbox (the renewal
  pass only selects certificates within 30 days of expiry) until the domain's
  Retry or the next Panel start; (b) the host carries `hash:` maps on a Postfix
  without Berkeley DB, the case the wiring repairs "on upgrade" (every incoming
  message rejected with 451 until it runs); (c) a release changes what either
  writes. Source reading; not measured (the upd11 fixtures had no secure-mail
  certificate).
- **Changed.** Startup reports which of the two steps was refused for a busy
  host (`hostMutationBusyError`, not terminal-uncertain) and says in the same
  journal line that the Panel retries it. After HTTP admission one background
  loop then, every 30 s for at most 20 attempts (10 minutes), reads the existing
  advisory readiness (`Agent.ServiceMutationReadiness` plus the Panel's
  operation check, quiet) and only when it says idle repeats exactly the refused
  step: the full SNI publication once, then each startup outbox domain through
  the owner's Retry path under that domain's SSL lock, only if the row is still
  pending; and the wiring once, under `serviceMutationMu` like an HTTP
  operation. A completed step never runs again; a busy refusal is retried; a
  verified failure is logged once and left for the next start. At most one
  journal line per attempt: completion, failure, or at the cap the give-up line
  naming `sudo systemctl restart celikpanel-panel` (and "Retry activation" on
  the domain's SSL page). Nothing is retried when startup was not refused as
  busy.
- **Schema or version transition: none.** No persisted value, wire field,
  closed value or text key; Panel binary bytes change, the Agent is unchanged.
- **Recovery behaviour.** The Agent's admission under the host lease stays
  authoritative: while an updater, rollback or other change holds the host the
  step is refused again with no job, and the readiness read is advisory only. A
  Panel restart still runs the same steps at start. The outbox stays durable and
  owner-retryable throughout.
- **Evidence.** Component tests only, native run pending:
  `TestStartupDeferredRetryDecisionRetriesOnlyABusyRefusal`,
  `TestStartupDeferredRetryNoteMatchesThePolicy`,
  `TestStartupDeferredRetryStopsWithTheProcess`,
  `TestStartupDeferredRetryRunsOnceTheHostIsIdle`,
  `TestStartupDeferredRetryNothingDeferredStartsNothing`,
  `TestStartupDeferredRetryGivesUpWithTheOwnerLine`,
  `TestStartupDeferredRetryNeverRepeatsACompletedTask`,
  `TestStartupDeferredRetryDoesNotRepeatAVerifiedFailure`,
  `TestStartupCertificateDependentsRefusedAsBusyCompleteOnceIdle`,
  `TestStartupCertificateDependentsVerifiedFailureIsNotDeferred`,
  `TestStartupMilterWiringRefusedAsBusyIsWiredOnceIdle`.

Open: not run natively; how long an update or rollback keeps the host after its
Panel starts is not measured against the 10-minute window; an outbox row created
after startup (a renewal whose own mail step is refused as busy) is not retried
by this loop and keeps the domain's Retry; the renewal pass at Panel start is not
deferred while the host is busy; no screen shows the deferral (journal only); a
secure-mail certificate across an update is not measured.

### One candidate through the whole update matrix (P0.1/P0.2/P0.3/P0.5, 2026-10-02)

D-025 invariants 1 to 6; D-022, D-024. Evidence only; no product change in this
entry. P0.1, P0.2, P0.3 and P0.5 stay partial.

[upd11](../deploy/e2e/release-recovery/evidence/upd11-20261002/README.md) ran
every kind of the owner-started update matrix on one build, `48e54657` (the
alpha.80 cells use a second build of the same commit for their baseline),
instead of the successive builds the earlier runs used: 20 cells, 23 runs, three
cells run twice.

- **From the candidate's own baseline.** Debian 13: good, defective with a VM
  reset at `payload_restored`, start check, real start, owner continuation,
  management-off reboot. Arch: the same without real start, the second fault a
  SIGKILL at `runtime_verified`. Ubuntu 24.04: good, defective, owner
  continuation, start check, management-off reboot. Every good update was verified,
  every defective and start-check candidate returned automatically, every forward
  pause showed `pause_pending` and the restored renewal (Arch: "already in its
  state"), every owner retry ran once and ended `succeeded/update_verified`, and
  all three management-off reboots served. Setup on Ubuntu reached the `access_dns`
  wait in one attempt in all six runs.
- **From the alpha.80 source** (rebuilt with the license test seam): Debian 13
  good, defective and owner continuation; Ubuntu 24.04 good. All as in upd7 and
  upd8; the alpha.80 limits repeat (raw failure line, no recovery reader and the
  same version offered again after a return; no recovery CLI for about 10 s; seven
  setup attempts on Ubuntu).
- **Not clean.** Ubuntu start check: the rollback was recorded twice, but the
  first run failed on a harness race and the host slept during the second, so its
  workload checks are invalid; Arch management-off needed a second run after a
  harness cron-window defect; Debian real start needed a second run after one
  setup refusal (next bullet).
- **Recorded.** (1) The Panel starting inside an update or rollback on a server
  with mail skipped the mail SNI publication and milter wiring because the server
  was held, and they stayed undone until its next start; corrected in `6b6f8a0c`
  (next entry), not yet measured natively. (2) One Debian setup refusal
  (`HOST_MUTATION_BUSY`) about 10 s after the webmail package install, the busy
  process not named; the same step passed in nine other Debian runs. (3) The
  Agent never answered `package_manager_active` inside an update.
- **Changed paths exercised:** the initial status record for an alpha.80 worker
  (by inference, four cells), `pause_pending` (five runs), renewal restore at the
  forward pause, the curl preflight's passing branch only. **Not exercised:** the
  curl refusal, the no-marker end after a failed recovery child, host-name or
  leading-zero listen addresses, an update started while `packagekitd` idles, real
  start on Arch or Ubuntu.
- **Not proven.** Repeatability (one run per cell); the signed alpha.80 archive;
  production signing, the real origin, the license service, DNS, renewal itself,
  a browser, power loss; the effect of the skipped mail steps for an owner with
  mail certificates (the fixtures had none).

#### Measured on Debian 13 (same date)

[upd12](../deploy/e2e/release-recovery/evidence/upd12-20261002/README.md), built
from `6b6f8a0c`: good, defective with a reset at `payload_restored`, and owner
continuation, `web_mail` profile, one run each. In every cell the Panel that
started inside the operation wrote the two startup lines with the new sentence,
and 38 to 39 s after its start one attempt completed both steps with one journal
line; no second attempt and no further write 45 s later. Verification was not
disturbed: every operation had recorded its final state 17 to 25 s before the
first write, and timings match upd11. Recorded: every mail SNI publication,
before and after this change, logs `postfix/postmap … fatal: unsupported map
type: lmdb` although the step completes (an owner reading the journal sees a
"fatal" line that changes nothing; open); the retry rewrites the native mail
files with identical content (it re-asserts them, as the contract says). Not reached: a
second attempt, the give-up line, a verified failure, the pending-certificate
retry; the fixture has no secure-mail certificate; Ubuntu and Arch not run.

### The release candidate's exact code through the whole update matrix (P0.1/P0.2/P0.3/P0.5, 2026-10-03)

D-025 invariants 1 to 6; D-022, D-024. Evidence only; no product change. P0.1,
P0.2, P0.3 and P0.5 stay partial.

[upd13](../deploy/e2e/release-recovery/evidence/upd13-20261002/README.md) ran
the matrix of the entry above once more on `f6cdd5a0`, the commit that carries
every product change of this candidate (the alpha.80 cells start from the
`v0.1.0-alpha.80` source with the test-license seam and update to a second build
of the same commit): 20 cells, 21 runs, one Arch baseline install stopped by a
harness status-read race and re-run. Every complete run (20 of 21) ended as in
upd11:
every good update verified, every defective and start-check candidate returned
automatically after the platform's second fault, the real-start pause on Debian
with `pause_pending` and the restored renewal, every owner retry run once to
`succeeded/update_verified`, all three management-off reboots served, the
Ubuntu start check with its first clean run, setup on Ubuntu in one attempt in
all five runs. No candidate product defect.

- **The deferred mail steps (`6b6f8a0c`), now on three platforms' mail cells.**
  Thirteen Panels that started inside an operation logged both refusals with the
  retry sentence; the eleven that lived past 30 s completed both steps in one
  attempt between 38 and 40 s with one journal line each and no repeat; the two
  that the owner stopped before the first attempt (management off) did the work
  at their next start after the reboot. No operation's verification was
  disturbed. The retry beyond its first attempt (busy again, a verified failure,
  the give-up line, the pending-certificate retry) was not reached.
- **Changed paths not exercised** (same as upd11): the curl refusal, the
  no-marker end after a failed recovery child, host-name or leading-zero listen
  addresses, package activity reported inside an update. The initial status
  record for an alpha.80 worker is again inferred from the status sequence.
- **Repeat limits.** The alpha.80 Panel after a return shows the raw failure
  line, has no recovery reader, offers the same version again and skips its mail
  steps with no retry; about 17 s with no or unavailable status after the start;
  seven setup attempts on Ubuntu. The CLI read `failed/update_failed` once for
  18 s in one owner-continuation run before the recovery record appeared (seen
  once in upd11 too). The postmap lmdb "fatal" line is now seen on Ubuntu as
  well as Debian.
- **Not proven.** Repeatability (one run per cell); real start on Arch or
  Ubuntu; secure-mail certificates; the signed alpha.80 archive; production
  signing, the real origin, the license service, DNS, renewal itself, a
  browser, power loss; panel removal.

### A mounted page is replaced only by a known negative access result (P0.2, 2026-10-08)

D-025 invariants 2, 3 and 6; D-024. P0.2 stays partial and no acceptance item is
closed. Source state with component tests; inspected in one real browser against
a loopback mock on 2026-10-08 and corrected (see "Corrected after the browser
inspection" below); no native run, no installed panel touched, no license
service contacted.

**Reported.** An owner on an installed server running v0.1.0-alpha.81: after
leaving a page for a while the whole screen became "Lisans durumu kontrol
edilemedi" with the action "Panel erişimini kontrol et"; on return the panel came
back, but not where it had been left. An open dialogue, typed input and the
selected tab were gone. The same screen showed "Güncelleme ve kurtarma durumu:
Güncelleme doğrulandı" for an update that had finished days earlier. The license
was valid throughout.

**Mechanism (read from the source at `0f9e1067`, not observed on that server).**
The server's access decision is valid for at most 60 s
(`internal/licensing/license.go:28,197`, `cmd/panel/license.go:225`). In
`web/src/components/LicenseOnboarding.tsx` both the 60 s interval (`:55`) and the
refresh 15 s before the deadline (`:81-83`) skipped a hidden tab; the deadline
timer (`:84-88`) then set `allowed: null, failed: true`, and `:115` returned the
full recovery page in place of the application, which unmounted every page. Focus
(`:56,65`) read again and the application was built from nothing. A visible tab
whose reads were slow or failed past the deadline took the same path. Related
paths in `web/src/App.tsx`: any API reply with `PANEL_STARTING` or
`AUTH_STATUS_UNAVAILABLE` replaced a mounted application (`:492-501`,
`:509-513`); the readiness read after sign-in or on load was drawn as "Panel
readiness could not be checked" while it was only in flight (`:509-513` with
`RecoveryAccess.tsx:106-107`); a 401 showed the sign-in form with no reason
(`:486-491`, `:508`); `main.tsx:19-27` reloaded without a word when a part of the
interface failed to load. The recovery page drew the saved update record for
every administrator, whatever its result.

**Changed (browser only).** A gate replaces the screen only on a KNOWN negative:
a license reported missing, expired or invalid, a confirmed 401, or a sign-out.
An unknown or merely not yet refreshed state keeps the mounted pages.

- `AccessHold` (new) keeps the pages mounted and makes them unreachable while
  access is not confirmed: the subtree is `inert` and hidden from assistive
  technology, events aimed at it are stopped in the capture phase, and focus that
  lands in it is taken out. Nothing in it can be used until the server confirms
  access; the server refuses management requests without a current decision on
  its own, as before. On release, focus returns to the field it was in.
- A read that answers within 1.5 s draws nothing. A slower one draws a modal
  layer that says access is being checked. A read that answered without
  confirming access draws the reason, that nobody needs to act, and that the page
  continues where it was. The layer is the shared dialogue with no dismissal,
  outside the inert subtree and above the operation overlay.
- Hidden tab: at the deadline the decision stops being used; that is not recorded
  as a failed read and nothing is read. Returning (visibility or focus) applies
  the deadline by the clock, so a throttled timer cannot leave an expired decision
  in use, and starts one read.
- While unknown, the license answer is read every 5 s in a visible tab (before:
  every 60 s and on focus); session and readiness every 10 s, now also for an
  unreadable session (before: on focus only). After 30 s the layer adds "Reload
  CelikPanel" with its cost.
- `PANEL_STARTING` and `AUTH_STATUS_UNAVAILABLE` from a request of a mounted page
  use the same hold. Only the first report changes the session state and it
  starts one read; pages that keep being refused cannot restart it. The same
  applies to repeated license refusals.
- First load and sign-in: the session and readiness reads in flight are a
  "checking" state. "Could not be checked" needs a read that failed or timed out.
  The full recovery page remains for a load on which nothing is mounted yet.
- The saved update record is drawn in an access or readiness gate only for an
  operation that is still running, failed, rolled back after a failure, or whose
  result cannot be read. A verified update, or no saved operation, draws nothing
  and is not read. The page for an interface that failed to load keeps the full
  reader.
- A confirmed 401 under a mounted page shows the sign-in form with the reason.
  The address is kept, so signing in opens the same route.
- A part of the interface that fails to load after an update: the reason is
  shown, then the page reloads, once per 30 s as before (first one line for 4 s;
  since the browser inspection the shared dialogue for 7 s, see below). Before
  anything is drawn it reloads at once, as before.

**Not changed.** The server-side decision, its 60 s validity, what the server
refuses without it, and what a known negative does on screen (activation page,
redirect to `/activate`, tenant message). A decision is never used past its
deadline and never extended. The update tracker is paused while a hold is
explained exactly as it was while the recovery page was shown.

**Requests under the layer are not paused.** The server refuses each management
request while it has no current decision, so a poll under the layer cannot change
anything. Holding requests in the browser would need a list of exempt recovery
and update routes kept in step with the server, and a held request would run
later, at a time nobody chose. Read in the source for the six polling screens:
the dashboard figures and application status ignore a refused poll; the
host-change readiness on the dashboard and components page becomes "unverified"
until the next read; monitoring empties its chart until the next read; the
domain log viewer with automatic refresh raises its generic error toast on each
refused poll, behind the layer; setup shows its own reconnect guidance. None of
them discards typed input.

**Schema or version transition.** None. No server code, API field, stored record
or browser storage format changes. Eleven strings are added to the screen
catalogue (EN and TR); one sentence is removed from `recovery.startingHelp`. A
tab still running the previous interface keeps the previous behaviour until it
is reloaded.

**Recovery behaviour.** Access confirmed again: the hold ends and the same page
continues. Known negative while held: the pages are removed and the existing gate
is shown. Session ended: sign-in with the reason, same address, without what had
been typed. Still unknown: the layer stays, reads continue, and the owner can
check, or reload at the stated cost. If the wording part has not arrived, the
layer still blocks and says only that access is being checked.

**Evidence.** Component tests only: `web/tests/access-hold-runtime.test.mjs`
(new) and updated cases in `license-onboarding-runtime`, `recovery-access-runtime`
and `panel-handover`. They cover a decision that ran out in a hidden tab (no
unmount, no read while hidden, one read on return, nothing drawn), a throttled
timer, an explained hold over a page that keeps typed input, selected tab and an
open dialogue, stopped events and focus, each known negative from a hold, the
checking state on first load and after sign-in, refused background requests
through the real fetch interception, a finished update in a gate, the ended
session with an unchanged address, and the reload line. 576 web tests pass.
Production build: critical boot 302.29 KiB raw / 93.46 KiB gzip (limits 361 /
110), Settings route 272.99 / 79.77 KiB (limits 280 / 80); no limit raised. The
design detector reports no finding on the changed files.

**Corrected after the browser inspection (2026-10-08).** Invariants 2, 3 and 6;
D-024. P0.2 stays partial and no acceptance item is closed. A first pass in a
real browser against a loopback mock, on commit `8a65d4ca`, showed defects that
the component tests had not; they are corrected in the same change and the pass
was repeated. What it covered and did not is recorded in the
[operation guidance](OPERATION-GUIDANCE.md#access-and-readiness-checks-keep-the-page-explained-hold-checking-state-ended-session-2026-10-08).

- The layer is drawn above the component-operation overlay and the update lock
  (layer 120 over 100 and 110) and keeps keyboard focus against both. Before,
  the update lock (110) was above the layer (105). The update lock is still
  released when a hold begins, because the tracker pauses.
- While the layer or the reload dialogue is drawn it is the only scrim on the
  page: every scrim under it is cleared (`web/src/index.css`, `:has()`). Two
  stacked scrims had made the page that the layer says is kept unreadable. A
  browser without `:has()` draws both scrims, as before.
- The title of the layer takes programmatic focus without a focus ring; the
  "checking" layer has no empty body; the secure address wraps as an address.
- The activation page draws the saved update record only for an unfinished
  operation, like the other gates. It showed "No update operation ID is saved in
  this browser…" beside a license decision.
- The reload after a failed part is the shared dialogue above everything: the
  reason, that unsaved input is lost, and "Reload CelikPanel" to bring the reload
  forward. It reloads by itself after 7 s. The page under it is covered.
- A coded refusal answered by the access route itself no longer raises the
  refusal event, and while access stays unknown a refused request starts a read
  at most as often as the 5 s re-check. Not reachable with the current server,
  whose access route answers 200 with a typed body; found with a synthetic 503,
  which had produced 10,581 reads in 28.7 s.
- The hold text no longer states an interval ("every few seconds"); the first-load
  pages say that they read again by themselves.

Schema or version transition: none. No server code, API field, stored record or
browser storage format changes; one string is added to the screen catalogue and
five texts change (EN and TR). Recovery behaviour is as above, except that the
reload after a failed part can now be brought forward. Evidence: the updated
`access-hold-runtime`, `recovery-access-runtime`, `dialog-shape-contract` and
`boot-copy-contract` tests and the new `address-link` test; 616 web tests pass.
Production build: critical boot 303.73 KiB raw / 93.97 KiB gzip (limits 361 / 110),
Settings route 272.99 / 79.76 KiB (limits 280 / 80); no limit raised. The design
detector reports no finding on the changed files. The browser pass is one Chrome
against a mock: it is not a native run and closes nothing.

**Open.**

- Seen in one Chrome against a mock only (2026-10-08): timer throttling in a
  hidden tab, the order of visibility and focus events, `inert` on a
  `display: contents` element, the caret after focus returns, stacking against
  the operation overlay and the update lock, EN and TR at desktop and phone
  width. Not confirmed: the screen-reader announcement, any other browser, a
  real server.
- What each page does when its own request is refused under the layer is read
  for the six polling screens only, not audited page by page and not observed.
  The log viewer's repeated error toast and the emptied monitoring chart are
  left as they are. An operation whose reply is lost is reconciled by its own
  contract, as before.
- Unsent input is not kept across a real sign-in.
- Each tab holds on its own; nothing is shared between tabs.
- Cause not established on the owner's server; the mechanism is read from code.

### A failed read no longer lets three settings screens overwrite the owner's state (invariants 1-4 and 6, 2026-10-08)

D-025 invariants 1 (detect owner changes; never replace them with a preferred
configuration), 2 (unknown is not absent), 3 (stop the unsafe write at its own
boundary), 4 (a mutation reads its pre-image first) and 6 (the screen renders
the authoritative state, not a default); D-022, D-024. No P0 item is closed or
advanced. Found by a read-only source verification of `v0.1.0-alpha.81`; not
observed on an installed server.

- **Confirmed in alpha.81.** One failed read on an otherwise healthy server was
  enough in three places.
  - *Server mail policy.* A failed `GET /mail/policy` left the form on 25 MB,
    DNSBL off and no rate limit, with Save enabled. Save rewrote
    `smtpd_recipient_restrictions` to three fixed entries plus the zones, set
    `message_size_limit` and `smtpd_client_message_rate_limit` and reloaded
    Postfix. The Agent also answered a failed `postconf` read as zeros with
    success, and every save, even after a good read, dropped the restrictions
    the owner had added, because the read never returned them.
  - *Automatic backup schedule.* A failed schedule read left "off / daily /
    files / 7" editable. Turn on wrote it over the real schedule: a full backup
    became files-only and the next run pruned scheduled copies beyond 7.
  - *Scheduled tasks.* `crontab -l` failing for any reason was read as an empty
    crontab. The list said "No scheduled tasks" and one added task replaced the
    whole crontab.
- **Changed.**
  - *Unknown is an error.* The mail policy read, the crontab read and the cron
    list answer an error when the current state cannot be read; no zero, default
    or empty list stands in for it. `crontab -l` is accepted as "no crontab" only
    with exit status 1, no output and exactly `no crontab for <user>` on standard
    error (run with `LC_ALL=C`); every other failure is unknown. A `postconf`
    value is known only when the command succeeded and printed a value line.
  - *Versioned writes.* Each read returns a version of the native state: a hash
    of the four Postfix values (`message_size_limit`,
    `smtpd_recipient_restrictions`, `smtpd_client_message_rate_limit`,
    `anvil_rate_time_unit`), of the crontab bytes, or of the schedule's settings
    (run status excluded, so a background run does not make a save stale). Every
    write must carry it. No version: `409 SETTINGS_VERSION_REQUIRED`. A
    different current state: `409 SETTINGS_CHANGED`. An unreadable pre-image:
    `502 CURRENT_SETTINGS_UNREADABLE`. Nothing is written in any of the three.
    For mail and cron the Agent decides under one lock per resource (the Panel
    also refuses a missing version before calling it); the schedule write is a
    single statement conditional on the row still holding the settings read.
  - *Recipient restrictions are preserved.* The writer no longer rebuilds the
    list. Postfix splits it on commas and whitespace alike and reads an argument
    as the next element, so keeping every element in order keeps the owner's
    meaning. The Panel removes or adds only `reject_rbl_client <plain zone>`
    entries (next to the existing ones, else at the end), keeps the owner's
    separator style, and writes nothing when the wanted zones are already there.
    An empty value still receives the baseline `permit_mynetworks,
    permit_sasl_authenticated, reject_unauth_destination`. A DNSBL entry with a
    reply filter or behind `warn_if_reject` is the owner's and is left alone.
  - *Refused instead of guessed.* A DNSBL change is refused with
    `409 MAIL_POLICY_RESTRICTIONS_UNMANAGED` when the value refers to another
    setting (`variable`), has an unclosed brace or a `reject_rbl_client` without
    a zone (`malformed`), is a hand-written list without both permits
    (`no_baseline`) or ends with `permit`, `reject` or `defer` and has no DNSBL
    entry to place the new one beside (`terminal`). Message size and rate still
    save. The read reports the same reason, and the screen then offers no DNSBL
    control.
  - *Only what changed is written*, in one `postconf -e`, and Postfix is reloaded
    only then. A 10240000-byte limit shown as 9 MB is not rounded by a save that
    did not touch it. A value outside the Panel's range is refused with
    `400 MAIL_POLICY_INVALID` instead of replaced by 25 MB, and a zone that is
    not a plain host name is refused instead of silently dropped.
  - *Cron duplicates.* Adding the same schedule and command again is refused
    with `409 CRON_JOB_DUPLICATE` (a disabled copy counts; both lines would share
    one ID). A written crontab always ends with a newline.
  - *Screens.* The three screens hold `loading | known | unknown`. Loading shows
    a reading line; unknown shows "could not load" with Retry; neither shows a
    form, an "off" state or an empty list. A stale save keeps what was typed,
    disables Save and offers a reload.
- **Schema or version transition.** No persisted schema and no migration:
  `main.cf`, crontabs and `backup_schedules` keep their formats. Additive wire
  fields: `version` and `dnsbl_locked` on the mail policy, `version` on the cron
  list and on the three cron requests, `code` and `reason` on the Agent's mail
  policy answer, `version` on the schedule read and write answers. **Now
  required:** `version` in the body of `PUT /api/v1/mail/policy`,
  `PUT …/backups/schedule`, `POST` and `PUT …/cron`, and as a query value on
  `DELETE …/backups/schedule` and `DELETE …/cron`. New refusal codes:
  `CURRENT_SETTINGS_UNREADABLE`, `SETTINGS_VERSION_REQUIRED`,
  `SETTINGS_CHANGED`, `CRON_JOB_DUPLICATE`,
  `MAIL_POLICY_RESTRICTIONS_UNMANAGED`, `MAIL_POLICY_INVALID`. Panel and Agent
  of different releases cannot write these three: a new Panel refuses the
  version-less list of an older Agent, and a new Agent refuses an older Panel.
- **Recovery behaviour.** Every refusal comes before any write, so there is
  nothing to compensate. The owner reloads the page and decides again against
  the current state; no read is retried into a write. For a refused DNSBL change
  the owner edits `smtpd_recipient_restrictions` in `/etc/postfix/main.cf` and
  reloads Postfix. Postfix, cron and scheduled backups keep running without the
  Panel exactly as before.
- **Evidence.** Component tests only; no native run. Agent:
  `TestPlanRecipientRestrictionsPreservesWhatThePanelDoesNotManage`,
  `TestPlanRecipientRestrictionsRefusesWhatItCannotPlaceWithCertainty`,
  `TestGetMailPolicyReportsAFailedReadAsAnErrorNotAsZeros`,
  `TestSetMailPolicyRefusesWithoutACurrentVersion`,
  `TestSetMailPolicyWritesOnlyTheValuesThatChanged`,
  `TestSetMailPolicyKeepsOwnerAddedRestrictions`,
  `TestSetMailPolicyRefusesToRewriteRestrictionsItCannotPlace`,
  `TestSetMailPolicyRefusesInvalidValuesInsteadOfSubstitutingDefaults`,
  `TestReadCrontabTellsNoCrontabFromAFailedRead`,
  `TestListCronJobsReportsAFailedReadAsAnError`,
  `TestCronChangesNeverInstallACrontabBuiltFromAFailedRead`,
  `TestCronChangesRequireTheVersionOfTheCrontabTheyWereBuiltFrom`,
  `TestAddCronJobRefusesAnExactDuplicate`. Panel:
  `TestCronChangesWithoutAVersionAreRefusedBeforeTheAgent`,
  `TestCronHandlersAnswerCrontabProtectionRefusals`,
  `TestMailPolicyGetReportsAnUnreadablePolicyAndCarriesTheVersion`,
  `TestMailPolicyPutWithoutAVersionIsRefusedBeforeTheAgent`,
  `TestMailPolicyPutAnswersEachAgentRefusalWithItsTypedGuidance`,
  `TestBackupSchedulePutFromAFormThatNeverLoadedIsRefused`,
  `TestBackupScheduleWritesNeedTheVersionOfTheScheduleTheyReplace`. Web:
  `web/tests/current-settings-runtime.test.mjs`. Read-only observation on a
  Debian development guest (Postfix 3.10): `crontab -u <user> -l` without a
  crontab prints `no crontab for <user>` with exit status 1 and no output;
  `postconf -h` prints one line per value, an empty line for an empty value and
  a multi-line value folded to one line.

Open: nothing was run on a real server. cronie's "no crontab" answer on Arch is
taken from its source, not observed; another cron implementation that words it
differently now reads as unknown instead of empty. A failed Postfix reload
after a mail policy write is logged and not reported. An owner edit between the
Agent's version check and its write is not excluded (the Panel's own requests
are). A hand-written restriction list keeps DNSBL out of the Panel until the
owner changes it. The backup schedule read is the Panel's own database, so its
only unknown state is a failed query. Found beside this and not changed: a
disabled scheduled task cannot be enabled, edited or deleted (the writers skip
comment lines), deleting a task also removes a comment or disabled task on the
line above it, and the mail queue list shows "queue empty" after a failed read.
The app-wide `loading | known | unknown` layer is a later task; other screens
are not audited.

### Database and mail configuration: a file that could not be read is never an editor, and a save names what it replaces (invariants 1-4 and 6, 2026-10-09)

D-025 invariants 1 (the owner's native configuration is detected, not replaced),
2 (unknown is not absent or empty), 3 (the unsafe write is stopped at its own
boundary), 4 (a mutation reads its pre-image, validates, keeps what it replaces
and has a tested inverse) and 6 (the screen renders the authoritative state);
D-022, D-024. No P0 item is closed or advanced. Found by a read-only source
verification of `v0.1.0-alpha.81`; not observed on an installed server.

- **Confirmed in alpha.81.**
  - *The PostgreSQL and MariaDB configuration editors did not work, and were one
    repair from destroying the file.* `saveConfig` posted the file as
    `text/plain`; `POST /api/v1/config` reads JSON, so every Save answered 400.
    Behind that accident: after a failed read the three editors showed no
    settings (or "No access rules") with Save enabled, and the access-rule
    editor always wrote `pg_hba.conf` from scratch, without its comments. A
    repaired Save after one failed read would have written a comment-only
    `pg_hba.conf` (PostgreSQL then refuses every connection, the Panel's own
    included) or an empty `postgresql.conf` or option file. The Agent had no
    check for these paths: no validator, no refusal of empty content, no
    comparison with the file that was read, and it would have changed the file's
    owner and mode. The setting editors also rewrote every line they could
    parse, including all commented defaults, and gave two lines with the same
    name one value.
  - *"postgresql.conf not found" on an installed server* for as long as the
    component scan took, and for good when it failed.
  - *The catch-all field could be typed into before the address was read*, and
    what was typed replaced the unseen address by upsert; after a failed read
    "Disable" was hidden.
  - *A failed read was shown as a fact* in three more places: an empty mailbox
    list without a word, "Webmail is not available on this server", "The mail
    queue is empty". The Agent itself answered any failure of `postqueue -j` as
    "not installed, no items", and a queue action was announced as done whatever
    the server answered.
  - *Scheduled tasks.* A task the Panel had disabled could not be enabled,
    changed or deleted: the writers skipped every line that begins with `#`.
    Deleting a task also removed the line above it whenever that line began with
    `#` (the owner's header, or a disabled task) and every blank line of the
    crontab. The task ID was a 32-bit string sum that is the same for
    `…/Aa.sh` and `…/BB.sh`.
  - *A Postfix reload that failed after the policy was written* was logged and
    answered as a successful save.
- **Changed.**
  - *Unknown is an error.* `GET /api/v1/config` answers the file's text with the
    version of the exact bytes read, or `502 CURRENT_SETTINGS_UNREADABLE`; an
    empty file is a known answer with a version, a file that cannot be read is
    never one. The mail queue read answers `502 MAIL_QUEUE_UNREADABLE` when
    `postqueue -j` fails, prints a line that is not a queue entry or cannot be
    read to its end; "Postfix is not on this server" stays a known answer.
  - *Versioned writes.* `POST /api/v1/config` must carry `version`. Before
    anything is written the Agent reads the file with its owner and mode
    (unreadable: nothing is written), compares the version (`409
    SETTINGS_VERSION_REQUIRED`, `409 SETTINGS_CHANGED`), refuses empty content, a
    NUL byte and more than 1 MiB (`422 CONFIG_INVALID`, reasons `empty`,
    `shape`), and answers identical content without touching the file or the
    service. The replacement itself is conditional on the bytes that were read,
    so an owner edit made during the validation is not overwritten either. The
    catch-all `PUT` and `DELETE` carry `version` and are written by a statement
    conditional on the row that was read.
  - *Validated before it replaces the live file.*
    - `postgresql.conf`: the installed `postgres` reads a copy placed next to
      the file: `postgres -C config_file -D <dir> -c config_file=<copy> -c
      lc_messages=C`. It parses the file and every file it includes with the
      server's own parser and value checks, prints one setting and exits; it
      starts nothing and takes no lock. `-C` first is the form PostgreSQL allows
      root to run. On Debian and Ubuntu the cluster's own binary
      (`/usr/lib/postgresql/<major>/bin/postgres`) is used, else the one on
      `PATH`.
    - A MariaDB option file: the installed `mariadbd` reads the copy:
      `mariadbd --defaults-file=<copy> --datadir=<private empty directory>
      --help --verbose`. It refuses an unknown variable, an unusable value, a
      broken group header and an option before any group. The private data
      directory, given after the file, keeps it away from the real one.
    - `pg_hba.conf` cannot be shown to PostgreSQL before it is installed (the
      server reads only the file `hba_file` names). So the Agent itself refuses
      a changed or added line PostgreSQL's parser does not accept (the rules of
      `parse_hba_line`; lines carried over unchanged are the owner's and are not
      judged), and refuses a file that takes away the local administrator
      access: if the current file lets the operating system account `postgres`
      connect as `postgres` over the local socket by `peer` or `trust`, the new
      one must still do so, in a way that can be read from the file with
      certainty (`422 CONFIG_INVALID`, reason `lockout`). After the file is
      installed and before the reload, the running server is asked about it
      (`pg_hba_file_rules` parses the file on disk at the moment of the query);
      a file it refuses is put back before it was ever loaded.
    - Where the validating program cannot be run, nothing is installed (`422
      CONFIG_INVALID`, reason `no_validator`).
  - *Installed with its inverse.* The previous file is kept next to the file as
    `<name>.celikpanel-backup-<UTC time>` with its owner and mode (a name no
    `include_dir` or `!includedir` reads; the ten newest are kept). The new file
    replaces it atomically with the same owner and mode. PostgreSQL is reloaded,
    never restarted; if the unit is known to be stopped nothing is reloaded. If
    the reload fails, the previous file is put back (only while the file still
    is the one this write installed), reloaded, and the answer is `502
    CONFIG_RELOAD_FAILED` (`restored`, or `not_restored` with the name of the
    kept copy) carrying the first line of the unit's journal that names a
    failure, with password assignments blanked and 300 characters at most. After
    a reload the server is asked which settings it could not take and which wait
    for a restart. MariaDB re-reads its option files only when it starts and has
    no reload that does, so it is left alone and the answer says the change
    waits for the next restart, which is the owner's decision.
  - *Only the changed lines.* The three editors send the file that was read with
    only the changed lines replaced: a setting keeps its indent, spacing,
    quoting and trailing comment; a rule that was opened and left alone is not
    reformatted; rules with options, quoted names, a netmask, a continuation or
    a trailing comment, and include directives, are shown as written and are
    never rewritten or removed; new rules are added at the end.
  - *Scheduled tasks.* A task is the one line whose own text is its ID, enabled
    or disabled; a change replaces that line and a delete removes that line and
    nothing else. The ID is derived from the whole text. The same task on two
    lines is refused (`409 CRON_JOB_AMBIGUOUS`), and changing a task into a copy
    of another is refused (`409 CRON_JOB_DUPLICATE`).
  - *Mail policy.* A reload that fails after `postconf -e` succeeded is answered
    `502 MAIL_POLICY_NOT_RELOADED` with `mutation_applied: true`; nothing is
    rolled back, and the screen shows the saved values under the notice.
  - *Screens.* The PostgreSQL and MariaDB pages, the three editors, the raw file
    editor, a domain's mail tabs, the webmail card, the catch-all, the
    deliverability card and the mail queue hold `loading | known | unknown`
    through `lib/remote.ts`. Unknown shows "could not be read" with Retry and no
    editor; Save exists only for a known file; a stale save keeps what was
    typed, turns Save off and offers the reload; the service's own line is shown
    next to the field or rule it names.
- **Schema or version transition.** No persisted schema and no migration:
  `postgresql.conf`, `pg_hba.conf`, option files, crontabs and `mail_catch_all`
  keep their formats. A scheduled task's ID changes form (16 hexadecimal
  characters instead of 8); it was never stored and is read again with every
  list. **Now required:** `version` in the body of `POST /api/v1/config` and of
  `PUT …/mail/catch-all`, and as a query value on `DELETE …/mail/catch-all`.
  Additive wire fields: `Version` on the configuration read; `version`,
  `unchanged`, `backup`, `applied`, `daemon_check`, `restart_required` on the
  configuration write; `version` on the catch-all answers; `Version` and the
  result fields on the Agent's `UpdateConfig`, `Reason`, `Detail`, `Line`, `Name`
  on its typed error. New refusal codes: `CONFIG_RELOAD_FAILED`,
  `MAIL_QUEUE_UNREADABLE`, `MAIL_POLICY_NOT_RELOADED`, `CRON_JOB_AMBIGUOUS`;
  `CONFIG_INVALID` gains `reason` and `vars` (`detail`, `line`, `name`). A Panel
  and an Agent of different releases cannot write a configuration file: a new
  Panel refuses the version-less read of an older Agent, and a new Agent refuses
  the version-less write of an older Panel.
- **Recovery behaviour.** Every refusal except two comes before the live file is
  touched, so there is nothing to compensate. The two that follow a change: a
  `pg_hba.conf` the running server refuses and a failed reload both put the
  previous file back, conditional on the file still being the one this write
  installed; when that cannot be done the previous version stays in the named
  backup and the owner checks the file and reloads the service on the server.
  A mail policy that was written and not reloaded is not rolled back; the owner
  runs `sudo postfix check`, corrects what it names and runs `sudo systemctl
  reload postfix`. PostgreSQL, MariaDB, Postfix and cron keep running without
  the Panel exactly as before; the backups are ordinary files the owner can copy
  back.
- **Evidence.** Component tests, plus the validating programs run for real.
  - Agent: `TestGetConfigAnswersAnUnreadableFileAsAnErrorNotAsEmpty`,
    `TestUpdateConfigRequiresTheVersionOfTheFileItReplaces`,
    `TestUpdateConfigRefusesEmptyAndMalformedContent`,
    `TestUpdateConfigWithTheSameContentWritesNothing`,
    `TestDatabaseConfigTargets`,
    `TestPostgreSQLConfIsValidatedInstalledBackedUpAndReloaded`,
    `TestPostgreSQLConfRefusedByPostgresChangesNothing`,
    `TestDatabaseConfigIsNotInstalledWithoutItsValidator`,
    `TestFailedReloadPutsThePreviousFileBack`,
    `TestFailedReloadThatCannotBeUndoneSaysSoAndKeepsTheOtherVersion`,
    `TestStoppedServiceIsNotReloaded`,
    `TestPostgresReportingAnErrorAfterTheReloadPutsTheFileBack`,
    `TestDatabaseConfigIsNotInstalledOverAFileThatChangedMeanwhile`,
    `TestMariaDBOptionFileIsValidatedInstalledAndNotReloaded`,
    `TestMariaDBOptionFileRefusedByMariaDBChangesNothing`,
    `TestHBAIsRefusedBeforeAnythingIsWritten`,
    `TestHBAIsShownToTheRunningServerBeforeItIsLoaded`,
    `TestOnlyTheNewestBackupsOfAFileAreKept`,
    `TestHBALineVerdictsAgreeWithPostgreSQL`,
    `TestValidateHBAJudgesOnlyTheLinesTheWriteChanges`,
    `TestHBALocalAdminAccess`, `TestHBALockoutRefusal`,
    `TestADisabledCronJobCanBeEnabledChangedAndDeleted`,
    `TestDeletingACronJobRemovesOnlyItsOwnLine`,
    `TestUpdatingACronJobRewritesOnlyItsOwnLine`,
    `TestCronJobsAreIdentifiedByTheirWholeText`,
    `TestACronJobThatStandsTwiceIsNotChanged`,
    `TestChangingACronJobIntoACopyOfAnotherIsRefused`,
    `TestPostfixQueueTellsAFailedReadFromAnEmptyQueue`,
    `TestSetMailPolicyReportsAFailedReloadAsWrittenNotReloaded`.
  - Panel: `TestConfigReadCarriesTheVersionAndAnUnreadableFileIsAnError`,
    `TestConfigWriteWithoutAVersionIsRefusedBeforeTheAgent`,
    `TestConfigWriteAnswersEachAgentRefusalWithItsTypedGuidance`,
    `TestConfigWriteAnswersWhatHappenedToTheService`,
    `TestCatchAllWritesNeedTheVersionOfTheCatchAllTheyReplace`,
    `TestMailQueueThatCouldNotBeReadIsNotAnEmptyQueue`,
    `TestMailPolicyWrittenButNotReloadedIsAVerifiedFailureAfterAChange`,
    `TestCronJobThatStandsTwiceIsATypedRefusal`.
  - Web: `web/tests/remote-state-mounted-batch2b.test.mjs`,
    `web/tests/db-config-text.test.mjs`, the rewritten
    `web/tests/webmail-cta-ui-contract.test.mjs`.
  - With the real programs, on a Debian 13 development guest, from the
    distribution's packages unpacked into a private directory (not installed):
    `TestRealPostgresValidatesACandidateFile` against PostgreSQL 17.11 and
    `TestRealMariaDBValidatesACandidateFile` against MariaDB 11.8.6 (both skip
    where the program is absent). Observed by hand on the same guest, with a
    private, temporary PostgreSQL cluster and MariaDB data directory under
    `/tmp`, without a TCP listener, removed afterwards: `postgres -C` runs as
    root only with `-C` first, beside a running server and without changing it,
    and leaves no file behind; an empty `postgresql.conf` passes it (so the
    Agent's own refusal of empty content is what stops that); a `pg_hba.conf`
    the server refuses leaves `pg_ctl reload` at exit status 0 and the old rules
    in force, and `pg_hba_file_rules` names the line; the 44 lines of
    `TestHBALineVerdictsAgreeWithPostgreSQL` are what that server answered;
    after a reload `pg_file_settings` and `pending_restart` name
    `shared_buffers`; `mariadbd --help --verbose` with a private data directory
    touches no file of the real one, with the server stopped or running, writes
    nothing to the configured `log_error`, exits 7 for an unknown variable, 9
    for an unusable value and 1 for a broken group, and exits 0 for a missing
    `!include`, an out-of-range value it adjusts, and anything in a group the
    server does not read; a SIGHUP does not make MariaDB re-read the file.

Open: nothing was run on a real server, and no real `systemctl reload` of a
packaged PostgreSQL unit was exercised: the unit names (`postgresql@<major>-
<cluster>` on Debian and Ubuntu, `postgresql` elsewhere), the journal line picked
after a failed reload and `sudo -u postgres psql` reaching the edited cluster are
from source and component tests. PostgreSQL 15 and 16 and MariaDB 10.11 were not
run; `postgres -C` and `mariadbd --help --verbose` are long-standing, but a
different message wording would only cost the line and setting shown next to the
field, not the refusal. Oracle MySQL (`mysqld --validate-config`) is not handled:
`mysqld` is run the MariaDB way. Not validated by any program: what
`postgres -C` does not check (a `shared_buffers` the host cannot provide, a
certificate file that cannot be loaded) is caught only after the reload or at
the next start; option-file groups the server does not read; a missing
`!include`. The `pg_hba.conf` check without a reachable server (stopped, or
another cluster than the one `psql` reaches) is the Agent's line rules alone,
which accept every method and option name any PostgreSQL release has had. An
owner edit between the Agent's read and its conditional replacement is refused;
one made in the instant between the replacement and a restore is not overwritten
and leaves the restore undone. Deleting a scheduled task no longer removes the
comment above it, so a description the Panel wrote for a task stays in the
crontab after the task is deleted and is then listed with the task below it; the
Panel cannot tell its own descriptions from the owner's comments. A webmail
probe that times out is still answered as "not available" by the server. Not
migrated: the other 47 files of the remote-state allow-list (56 before the
first part of this batch stood in the same tree).

### Corrections from the first native measurement of settings writes (invariants 1-4 and 6, 2026-10-10)

D-025 invariants 1 (the owner's native configuration is detected, not replaced),
2 (unknown is not absent, empty or success), 3 (the unsafe write is stopped at
its own boundary), 4 (a mutation reads its pre-image, validates, keeps what it
replaces and has a tested inverse) and 6 (the screen renders the authoritative
state); D-022, D-024. No P0 item is closed or advanced. Source: the `set1` run of
2026-10-08, the first time the settings writes of the two entries above met the
packaged services (disposable QEMU/KVM guests: Debian 13, Ubuntu 24.04, Arch;
evidence `deploy/e2e/release-recovery/evidence/set1-20261010/`). Nothing here
was observed on an installed server. That run measured two candidate defects
(P1, P2) and five observations (O1-O5); this entry corrects them in source.

- **Measured.**
  - *P1, Ubuntu 24.04: a mail policy save answered `200 success` although
    Postfix did not reload.* The owner had left `default_process_limit = 200 #
    raised for the campaign` in `main.cf` without reloading. The Agent ran
    `systemctl reload-or-restart postfix`. On Ubuntu `postfix.service` is a
    oneshot wrapper (`ExecStart=/bin/true`, `ExecReload=/bin/true`) and the
    daemon belongs to `postfix@-.service`; the journal said `Reload failed for
    postfix@-.service`, `systemctl` exited 0, `main.cf` held rate 46 and Postfix
    ran with 45. Debian 13, whose `postfix.service` is the real unit, answered
    `502 MAIL_POLICY_NOT_RELOADED` for the same sequence.
  - *P2, all three platforms: after a reload that failed twice the answer said
    the previous `postgresql.conf` could not be put back, although it was.* The
    cause used was an owner's unit drop-in whose `ExecReload` signals PostgreSQL
    and then fails. The first reload failed, the previous file was put back
    (byte-identical, same owner, group and mode), the reload with it failed too,
    and the answer was `CONFIG_RELOAD_FAILED` / `not_restored`, naming a copy of
    that same file as "the other version". The same run showed why "the server
    still runs the old settings" may not be assumed either: the first, "failed"
    reload had already made the server read the NEW file.
  - *O1.* `max_connections = plenty` was saved with "MariaDB checked the file
    and accepts it": `mariadbd --help --verbose` exits 0 and prints `[Warning]
    ... option 'max_connections': unsigned value 0 adjusted to 10`.
  - *O2.* A `smtpd_recipient_restrictions` written one restriction per line came
    back as one line after a DNSBL save (elements, order and separators kept).
  - *O3.* Guidance named a cause that was not the cause. Unreadable scheduled
    tasks: "checks that the service behind this page is running" (the causes
    were `/etc/cron.allow` without the site user, and a relocated spool).
    Unreadable mail queue: "checks that Postfix is running" (the cause was the
    `main.cf` line above; with Postfix stopped `postqueue -j` reads the queue
    directly and succeeds).
  - *O4.* The `502 MAIL_POLICY_NOT_RELOADED` body carried no policy, although
    its sentence says "the saved values are the ones shown".
  - *O5.* The component scan listed `postgresql.conf` and `pg_hba.conf` twice on
    Debian and Ubuntu.
- **Changed.**
  - *P1: a Postfix or Dovecot reload, start or restart is verified, never
    inferred from `systemctl`'s exit status* (`cmd/agent/mail_service_verify.go`).
    Postfix: `postfix check` first (its refusal is a verified failure with its
    own line, and nothing is reloaded); a running master is reloaded with
    `postfix reload`, the command every packaging runs as the unit's reload
    (Debian 13 and Arch `ExecReload=postfix reload`; Ubuntu's instance
    `postmulti -i - -p reload`, which is `postfix reload` for the default
    instance), so the exit status is the instance's; afterwards `postfix status`
    must still report a running master. A start or restart still goes through
    systemd, so the unit keeps owning the daemon, and is judged by `postfix
    status` and the master's process ID (`<queue_directory>/pid/master.pid`), up
    to 15 seconds. Dovecot: `doveconf -n` first; after `systemctl restart`
    `dovecot.service` must be active and running with one main process across
    two readings, and after a restart that process must be a new one. Three
    outcomes exist: verified, verified failure (stage `check`, `reload`, `start`
    or `verify`), and unknown (a command could not be run or did not answer).
    Used by: the mail policy save; mail stack setup; mail filter wiring and DKIM
    (the reload after the milter chain was `reload-or-restart` with its result
    thrown away); mail submission setup and its Dovecot recovery; the mail TLS
    reconcile and its rollback; the raw-file editor's reload after a
    `/etc/postfix` file.
  - *P1, behaviour that changes with it.* A stopped Postfix is no longer started
    by a mail policy save, by filter wiring or by a raw-file save: it is left
    stopped and the answer says so (`applied: not_running`). Only setup (mail
    stack, TLS) starts it. Filter wiring and DKIM now fail when Postfix
    verifiably did not take the chain, instead of reporting success.
  - *P1, the answers.* `502 MAIL_POLICY_NOT_RELOADED` carries `reason` `check`,
    `reload` or `verify` with a sentence for each, and Postfix's own line in
    `vars.detail`. An outcome that could not be established is the new `502
    MAIL_POLICY_RELOAD_UNKNOWN`. The recovery command in every sentence is `sudo
    postfix reload`, which prints what Postfix objects to and is the same on
    every platform; `sudo systemctl reload postfix` on Ubuntu is the wrapper.
    `200` carries `applied`: `reloaded`, `not_running`, `unchanged` or, since
    the follow-up below, `unchanged_reloaded`.
  - *P2: the answer is classified by what is verified*
    (`cmd/agent/db_config.go`). (a) previous file back and the unit reloaded it:
    `restored`, as before. (b) previous file back and the unit's reload failed
    again: the server is told directly (`SELECT pg_reload_conf()` over the local
    socket as the `postgres` account) and asked what it did. It runs with the
    settings it had before the change only when all three hold: the answer is
    about this file (`config_file` / `hba_file`); `pg_conf_load_time()` is later
    than the moment the signal was sent (PostgreSQL sets it only when a re-read
    reached the end without a syntax or value error, and with such an error
    applies nothing); and `pg_file_settings` (or `pg_hba_file_rules`) reports no
    error in the files on disk. Then `restored_unit_reload_failed`. Anything
    less is `restored_running_unknown`. (c) the previous file could not be put
    back (the file on disk is no longer the one this write installed, or the
    write failed): `not_restored`, which alone names a copy, and that copy is
    the previous file. In (a) and (b) the copy is removed, because the file on
    disk is that file; no "other version" is named that does not exist. The
    same classification applies when PostgreSQL reports an error after a
    successful reload and the reload of the restored file then fails. The
    answer carries the unit whose reload fails (`vars.unit`).
  - *O1.* A `[Warning]` of `mariadbd --help --verbose` that says a value will
    not be used as written (`option '<name>': ... adjusted to ...`, `option
    '<name>': boolean value ... wasn't recognized`) refuses the save as
    `CONFIG_INVALID` / `daemon` with MariaDB's line and the option's name. Other
    warnings do not (the empty private data directory has no `mysql.plugin`
    table; a stock Debian or Ubuntu file sets `expire_logs_days` without a
    binary log; a removed option). A warning the file on the server already
    produces is not this change's: only then the current file is read the same
    way and what it already says is left out.
  - *O3.* No sentence names a cause that was not verified. The Agent's "could
    not be read" answers keep their fixed first line and may carry two more: a
    cause the Agent verified itself, and the first line the server's own program
    printed (bounded to 300 characters, password assignments blanked).
    `cron_allow`: `crontab` said it refuses the user AND `/etc/cron.allow`
    exists without that user. `cron_deny`: the same line, no `cron.allow`, and
    `/etc/cron.deny` lists the user. `postfix_config`: `postqueue` printed
    `fatal: bad ... configuration: ...` or a fatal naming `main.cf` or
    `master.cf` and a line. Everything else is "could not be read", with the
    line. The shared sentence of the settings screens no longer says to check
    that the service is running.
  - *O4.* The `502` body after a written policy carries `policy` with its new
    version; the screen shows it without a second read.
  - *O5.* The cause: the component has two units on Debian and Ubuntu
    (`postgresql.service`, a wrapper, and `postgresql@<version>-<cluster>`), and
    each unit's scan returns the component's files. The Panel's fold lists each
    file once, compared by the path it resolves to; of two names for one file
    the one that is the file itself is kept, because the Agent refuses to write
    through a symbolic link (`/etc/mysql/my.cnf` on Debian resolves to
    `mariadb.cnf`).
- **Not changed, and why.**
  - *O2.* Measured on the development guest with a private temporary
    configuration directory (Postfix 3.10): `postconf -e` with a value that
    spans lines exits 1, `postconf: fatal: -e, -X, or -# accepts no multi-line
    input`. Keeping the owner's layout therefore needs a second writer that
    edits `main.cf` in place (the last logical assignment, its continuation
    lines, comments between them, an atomic replacement that keeps owner and
    mode, and a check that Postfix reads the same value). That is a new write
    path into the owner's file with no native measurement behind it, for a
    difference that does not change what Postfix does. Left as it is.
- **Platform limitation, stated in the guidance.** On a server whose
  `/etc/cron.allow` does not list a site user, the Panel can neither read nor
  write that user's crontab: Debian's and Ubuntu's `crontab -u <user>` refuses
  the user even for root. The Panel says so and changes nothing; it does not
  edit `cron.allow`.
- **Schema or version transition.** No database schema and no persisted state.
  Agent RPC, additive: `MailPolicyResponse.Stage` and `.Applied`, code
  `mail_policy_reload_unknown`; `ConfigRPCError.Unit`, reasons
  `restored_unit_reload_failed` and `restored_running_unknown`; the two "could
  not be read" answers may be followed by `cause=` and `detail=` lines. HTTP,
  additive: `MAIL_POLICY_RELOAD_UNKNOWN`; `reason` and `policy` on
  `MAIL_POLICY_NOT_RELOADED`; `applied` on a successful policy save; the two
  `CONFIG_RELOAD_FAILED` reasons and `vars.unit`; `detail` (the cause token) and
  `vars.detail` on `CURRENT_SETTINGS_UNREADABLE` / `scheduled_tasks`; `reason`
  and `vars.detail` on `MAIL_QUEUE_UNREADABLE`. Panel and Agent are installed
  together by one release. A Panel older than this entry that meets a newer
  Agent's "could not be read" answer with evidence lines does not recognise it
  and answers its generic internal error, never an empty list; an older Panel
  shows `not_restored` for the two new reasons, as it did before.
- **Recovery behaviour.** Nothing retries by itself and nothing is rolled back
  that was not before. A written policy that Postfix did not take stays
  written; the owner corrects the line Postfix names and runs `sudo postfix
  reload`. A configuration change that was not kept leaves the previous file in
  place; when the unit's reload fails with it too, the owner is told which unit
  and that the cause is not only the change.
- **Evidence.** Component tests only; the native re-run is pending. Agent:
  `mail_service_verify_test.go` (the wrapper that exits 0 while the daemon did
  not reload, a reload refused by `postfix check`, success, a master that
  stops, an unknown outcome, a stopped Postfix, Dovecot exiting after a
  restart); `mail_policy_reload_test.go`; `db_config_set1_linux_test.go` (each
  P2 branch, every reading that falls short, `pg_hba.conf`, and the MariaDB
  lines recorded in the evidence folder as fixtures);
  `unreadable_evidence_test.go`. Panel: `set1_corrections_test.go`. Screens:
  four mounted cases in `web/tests/remote-state-mounted-batch2b.test.mjs`. By
  hand on the development guest, read-only or in a private temporary directory:
  the `postconf -e` refusal above, and `postfix` writing its `fatal:` line to a
  standard error that is not a terminal.
- **Open.**
  - No fix here has been measured on real services. The native re-run must
    show, per platform: P1 the Ubuntu sequence answering `502
    MAIL_POLICY_NOT_RELOADED` / `check` with `policy` in the body, and a healthy
    save answering `200` / `reloaded` with a `postfix/master ... reload` journal
    line and the same master process; P2 the drop-in sequence answering
    `restored_unit_reload_failed` with no copy named or left, `SHOW work_mem`
    at the previous value; O1 `plenty` refused with MariaDB's line and the stock
    files still accepted; O3 the three measured causes; O5 one entry per file.
  - Not changed: the certificate renewal path
    (`mail_host_certificate_reload.go`) still runs `systemctl reload
    postfix.service` and judges by `systemctl is-active`, which on Ubuntu are
    the wrapper's; its command scope is closed and it must not run `postfix
    check`. The generic service actions of the Services page still report
    `systemctl`'s exit status, also for the wrapper units `postfix` (Ubuntu) and
    `postgresql` (Debian, Ubuntu).
  - Follow-up, same date, component tests only
    (`cmd/agent/mail_policy_rpc.go`, `mail_policy_reload_test.go`,
    `cmd/panel/set1_corrections_test.go`): a save that changes nothing used to
    reload nothing, so after a "not reloaded" answer a second, unchanged save
    answered `200` / `unchanged` while Postfix still ran the earlier values.
    Every accepted save now ends with the same verified reload. Nothing is
    written, no state is recorded for it (Postfix cannot report what a running
    master holds, and the Agent does not remember the earlier outcome), a
    stopped Postfix is left stopped, and no schema, stored record or version
    changes. `200` then carries `unchanged_reloaded` (running, reloaded) or
    `unchanged` (stopped); a reload that still fails is the same `502` without
    `mutation_applied`, because that request changed nothing. Still open: this
    is not measured on a real service, and the reload is asked for on every
    such save, also when Postfix already runs the file.
  - `postfix check` also creates missing queue directories; it is what Debian
    13's unit runs before every start. Postfix has no interface that reports
    the values a running master holds, so "took the settings" is its own check,
    its own reload command and a master that is still running.
  - The PostgreSQL reading reaches the cluster `psql` reaches by default; for
    another cluster the answer is `restored_running_unknown`. That
    `pg_conf_load_time()` moves only on an error-free re-read is from
    PostgreSQL's source behaviour, not measured here. The reading waits one
    second.
  - MariaDB: only the two warning forms above are refusals; Oracle MySQL is not
    handled.
  - Follow-up, same date: the scheduled tasks screen shows the verified cause
    (`cron.unknown.cron_allow`, `cron.unknown.cron_deny`) as the server owner's
    rule, and crontab's line (`cron.unknown.said`) under the neutral sentence
    for every other answer; mounted cases in
    `web/tests/remote-state-mounted-batch4.test.mjs`. Still open: a refused
    write to the scheduled tasks shows the general sentence. The catalogue
    entries `postfix.queue.unknown` and `mailpolicy.unknown` are no longer
    used.

  - The scheduled tasks screen does not show the cause or the line yet: the
    answer and the catalogue entries (`cron.unknown.cron_allow`,
    `cron.unknown.cron_deny`, `cron.unknown.said`) exist, the screen still
    shows its one neutral sentence. The catalogue entries `postfix.queue.unknown`
    and `mailpolicy.unknown` are no longer used.

### Mail certificate renewal and the Services page: the outcome is what the daemon shows, not a wrapper unit's exit status (invariants 1, 2 and 4; P0.4/P0.5; 2026-10-10)

D-025 invariants 1 (the owner keeps authority and working services), 2 (unknown
is not success; evidence has a meaning) and 4 (a mutation carries its recovery
contract); D-022 (renewal works without the Panel and the Agent), D-024. P0.4
(the activation step of the mail TLS contract) and P0.5 (independent renewal).
No P0 item is closed or advanced. Source: the two items the entry above left
open after the `set1` measurement (P1). Nothing here was observed on an
installed server, and nothing here has been measured on real services.

- **Established: every reload or restart of Postfix or Dovecot after a
  certificate changes.**
  1. *First issue of the host certificate* (Agent RPC
     `IssueMailHostCertificateV1`): `applyMailHostCertificateSelection`
     (`cmd/agent/mail_host_certificate_rpc.go`) runs the mail TLS reconcile,
     whose `reloadMailTLSService` (`cmd/agent/mail_tls_rpc.go`) has used the
     verified helpers since the entry above (`postfix check`, `postfix status`,
     `postfix reload`, `postfix status`; Dovecot `doveconf -n` and a main
     process that stays). Correct on the wrapper unit. Customer certificates
     for mail names (SNI) take the same path, and only when the Panel asks for
     it (`resyncMailTLS`); there is no native hook for them.
  2. *Renewal of the host certificate.* Certbot's deploy hook only queues: the
     kit hook runs `<generation>/renew --queue`, the earlier Agent hook
     `agent --deploy-mail-host-certificate`
     (`internal/mailrenewalkit/deploy-hook`, `legacy-deploy-hook`). The queue is
     consumed by the Agent's worker every minute
     (`runMailHostCertificateRenewalWorker`) and, on an enrolled server, by
     `celikpanel-mail-renewal.service` (`renew --process-pending`, timer every
     five minutes), whichever takes the shared locks first. Both run the same
     code: `publishMailHostCertificateSource` ->
     `reloadMailHostCertificateSelection` -> `observeOrReloadMailHostTLS`
     (`cmd/agent/mail_host_certificate_reload.go`): `systemctl reload
     postfix.service`, then `systemctl reload dovecot.service`, each judged by
     that command's exit status and by `systemctl is-active --quiet` of the same
     two units, with the accepted configuration re-read before, between and
     after.
  3. *Recovery of an already selected certificate* (Agent start, the helper's
     automatic retry, `--retry-selected`):
     `reconcilePersistedMailHostCertificateHostAt`
     (`cmd/agent/mail_host_certificate_files_linux.go`) calls the same
     `reloadMailHostCertificateSelection`.
  4. *Rollback.* The mail TLS reconcile's rollback uses the verified helpers
     (path 1). A renewal has no service rollback: a certificate that was
     selected stays selected and the operation stays open.
  5. *The Panel certificate* reloads nginx only.
- **On Ubuntu 24.04, paths 2 and 3.** `postfix.service` is `Type=oneshot`,
  `RemainAfterExit=yes`, `ExecStart=/bin/true`, `ExecReload=/bin/true`; the
  daemon is `postfix@-.service` with `ReloadPropagatedFrom=postfix.service`
  (unit texts in `evidence/set1-20261010/set1-ubuntu/run-a/steps/09-s2-mail-policy/native-text/postfix-unit.txt`).
  `systemctl reload postfix.service` exits 0 whatever the instance's reload did
  (measured, P1), and `systemctl is-active postfix.service` answers "active"
  for the wrapper while the master is stopped (from the unit text; not
  measured). So a renewal was recorded as activated without evidence that
  Postfix had reloaded or was running. Debian 13's `postfix.service` is the
  real unit (`ExecReload=postfix reload`; same evidence folder), and so is
  Arch's; there the two commands are the daemon's. Dovecot: no unit text is in
  the evidence. From its upstream packaging `dovecot.service` is one real unit
  on the three platforms, with `ExecReload=doveadm reload`; that command only
  delivers a signal, so exit 0 does not say Dovecot read its configuration
  again. Mail setup is refused on Arch, so the renewal path runs on Debian and
  Ubuntu.
- **Why the renewal path's command scope is "closed".** It is not a field of
  the kit manifest and not a protocol version. It is a compiled list in the
  helper, `validateIndependentMailCommand` (`cmd/agent/mail_renewal_entry.go`):
  `dovecot --version`, `doveconf -n`, `postconf -h` for nine fixed settings,
  `systemctl reload` and `systemctl is-active --quiet` for the two fixed units,
  each as a canonical path in four system directories. The helper checks it
  before every launch (`runMailHostCertificateCommand`) and again in the
  re-executed supervisor (`service_mutation_supervisor_linux.go`). The guard
  test `TestIndependentMailSupervisorCommandScope` pins it and names
  `/usr/sbin/postfix check` among the refused. `MAIL-RENEWAL-EXECUTOR.md` and
  `MAIL-RENEWAL-OBSERVATION.md` state it as the helper's contract, and the
  native acceptance of the helper and its sandbox (BB, BD, BE) measured exactly
  this list. `postfix check` is excluded for a reason of its own: it creates
  missing queue directories, and a renewal may observe and reload but not
  change what the owner has. The kit manifest
  (`celikpanel-mail-renewal-runtime/v1`) binds the helper's bytes; a different
  list is a different helper and therefore a different generation, which is
  what every release build is. What would be a format change is the unit
  template (`ProtectSystem=full`, `NoNewPrivileges`, `PrivateTmp`): the reader
  recognises only the exact v1 template.
- **Changed, renewal (paths 2 and 3).** `systemctl reload` stays the only thing
  sent to a service: it is the unit's own reload with whatever its owner added
  to it, and the command list is unchanged. Its exit status and `is-active` are
  no longer the outcome. After each service's reload and re-observation, the
  helper performs a TLS handshake with that service's own listeners on this
  host and compares the certificate presented with the selected one
  (`cmd/agent/mail_served_certificate.go`): Postfix 465, then 587 and 25 with
  STARTTLS; Dovecot 993, 995, then 143 and 110 with STARTTLS/STLS; on
  `127.0.0.1` and `::1`, and on this host's other addresses only when nothing
  on loopback answers. No server name is sent, so the daemon presents its
  default certificate, which is the host certificate. No name is resolved and
  no other host is contacted. Bounded: one second to connect, three for an
  exchange, nine per service. Three answers: a listener presents the selected
  certificate (verified); listeners answer and none presents it within the
  wait (verified: not activated); no listener answers with TLS (unknown).
  Unknown and "not activated" both leave the operation open exactly as a
  failed reload did before; neither is recorded as activated. This needs no
  command, so it works in the helper's existing sandbox (the v1 unit does not
  restrict the network).
- **Changed, the Services page (`POST /api/v1/service/action`).** The Agent no
  longer answers with `systemctl`'s exit status alone
  (`cmd/agent/service_action_verify.go`).
  - *Postfix and Dovecot* use the verified helpers. Postfix: `postfix check`
    first for start, restart and reload, and a refusal is the answer; reload is
    `postfix reload` and a running master afterwards; start and restart go
    through systemd and are judged by `postfix status` and the master's process
    ID; stop is judged by `postfix status` saying the master is not running.
    Dovecot: `doveconf -n` first; `systemctl reload` (no longer able to start a
    stopped one), start, restart, each followed by a main process that stays
    across two readings; stop by the unit having no main process. "Start" on a
    running service changes nothing and says so; "Reload" on a stopped one
    fails and does not start it.
  - *Any other unit* is first asked what it is (`systemctl show`: `Type`,
    `ExecStart`, `Wants`, `ConsistsOf`, `PropagatesReloadTo`). A oneshot whose
    one start command is `/bin/true` is a wrapper: Debian's and Ubuntu's
    `postgresql.service`, with `postgresql@<version>-<cluster>.service` behind
    it. Its action is judged by the instance units systemd names: start, the
    units it wants are active; restart, those and the ones that were running
    are active with a new main process; stop, none is active; reload, each
    running one shows a reload command that ran since (`ExecReload`) with
    `ReloadResult=success` and is still active. A wrapper with nothing behind
    it for the action, or state that cannot be read, is unknown; when the state
    cannot be read before the action, nothing is sent.
  - *A unit that runs its own daemon* keeps its job result and its words (nginx,
    Arch's `postgresql.service`, an instance unit named directly, `wg-quick@`).
  - *In the catalogue only two units are wrappers:* `postfix` (Ubuntu 24.04;
    Debian before 13) and `postgresql` (Debian, Ubuntu). The other unit names
    are real units or aliases of them on the three platforms.
  - *The answers.* `502 SERVICE_ACTION_FAILED` with `reason` `check`, `reload`,
    `start`, `stop`, `verify` or `command`, and `502 SERVICE_ACTION_UNKNOWN`;
    both carry `vars.unit`, `vars.action`, `vars.command` (what the owner runs
    to read the service's own answer), `vars.detail` (one bounded line) and
    `vars.owner_unit` when another unit owns the daemon. A failed action used
    to answer `500` "internal server error". The audit entry says `unknown`
    for an unknown outcome instead of `failed`.
- **Not changed, and why.**
  - *The helper's command scope.* `postfix reload`, `postfix status`, `doveadm
    reload` and `systemctl show` stay outside it. Running Postfix's own
    commands from the helper's sandbox has never been measured, and it would
    bypass the unit's reload. The handshake answers the question the renewal
    asks.
  - *The check before publication* still uses `is-active`. A handshake that
    could refuse a publication would keep a renewed certificate from a server
    whose listeners it cannot reach; a certificate published while Postfix is
    stopped harms nothing, because Postfix reads it when it starts.
  - *The enrolled helper of an existing server.* See the transition below.
- **Schema or version transition.**
  - None in persisted state: ledger v1, accepted plan v1, receipt v1, the kit
    manifest schema and the three native templates are byte-identical, and no
    database schema changes.
  - The helper's bytes change, as with every release, so the kit generation of
    a release that contains this entry differs. An enrolled server keeps the
    generation it was enrolled with: its hook and unit name that generation's
    `renew`, a Panel update only publishes the new generation beside it
    (`prepare-mail-renewal-runtime`), and "existing independent schedules are
    preserved, including their current kit" (`MAIL-ENROLLMENT-RESERVATION.md`).
    Therefore: a server with the earlier Agent hook gets the check when its
    owner updates the Panel; a server enrolled from such a release on has it in
    its helper; an already enrolled server has it only when the updated Agent's
    worker takes the queue before the helper's timer does, and not at all when
    the Agent is absent. Moving an enrolled server to a newer generation is
    designed below and not implemented.
  - Agent RPC, additive: `ServiceActionResult.Outcome`, `.Stage`, `.Applied`,
    `.Detail`, `.Unit`. An older Panel ignores them and still sees `Error` for
    every answer that is not success. HTTP, additive: the two codes above; a
    successful answer gains `outcome`, `applied` and `unit`. Panel and Agent
    are installed together by one release.
- **Recovery behaviour.**
  - *Renewal.* The selected certificate stays selected; settings, ledger, queue
    and certificate evidence are untouched. The operation stays open and is
    retried by the same request within the existing budget (three executions,
    then the owner's explicit `--retry-selected` or `--retry-failed`), exactly
    as after a failed reload. The helper's journal line and the Agent's log
    line now say which service, whether it is "not complete" or "not
    confirmed", the command (`postfix reload`, `doveadm reload`, `postfix
    status`) and that the same operation resumes. While an operation is open, a
    later renewal is not admitted; that was already so.
  - *Services page.* Nothing retries and nothing is rolled back. A refused
    configuration stops start, restart and reload before anything is sent; a
    stop is always sent. The cached service scan is refreshed after a failed or
    unknown answer too.
- **Evidence.** Component tests only; native measurement pending.
  `cmd/agent/mail_served_certificate_test.go` (a wrapper that exits 0 while
  Postfix presents the previous certificate; Dovecot keeping it after its
  reload; a stale then a fresh process; no listener; a listener without TLS; a
  service bound to one host address; each STARTTLS; a cancelled operation; the
  sentences; the command scope not widened);
  `mail_host_certificate_reload_test.go` (the order reload, observe, ask; a
  reload without the check is refused); `service_action_verify_test.go`
  (Postfix and Dovecot actions on a wrapper that exits 0 while the daemon did
  not follow; a wrapper judged by the units behind it for each action, with the
  `ExecReload` text of the evidence folder as fixture; unknown; real units
  keeping their job result); `cmd/panel/service_action_outcome_test.go`. No
  test needs a mail server; the listeners are in-memory. No privileged-command
  guard entry was added: every command goes through the existing launchers,
  and the handshake is a connection, not a process.
- **Open.**
  - *Not measured on real services.* A native cell must show, on Ubuntu 24.04
    and Debian 13, with the Panel and Agent stopped and the enrolled helper
    doing the work: (a) a healthy renewal: the fingerprint presented on 465,
    587, 993 before and after equals the previous and then the selected
    certificate, the operation completes, the journal shows Postfix's and
    Dovecot's reload; (b) Ubuntu with the instance's reload failing (a line
    Postfix refuses in `main.cf`, as in P1): `systemctl reload postfix.service`
    exits 0 and the operation stays open or completes, with what the listeners
    present recorded each way; (c) Ubuntu with `postfix@-` stopped and the
    wrapper active: "not confirmed", nothing recorded as activated, completion
    after the owner starts Postfix; (d) Dovecot with a `local.conf` line it
    refuses: `doveadm reload` exits 0, the previous certificate stays, "not
    complete"; (e) the handshakes succeed inside the helper's sandbox; (f) what
    `systemctl is-active postfix.service` says on Ubuntu with the instance
    stopped. For the Services page: Reload and Restart of `postfix` on Ubuntu
    with a refused `main.cf`; `postgresql` on Debian and Ubuntu, each action,
    with a cluster that fails to start and with the owner's failing reload hook;
    the real `ConsistsOf`, `Wants`, `PropagatesReloadTo`, `ReloadResult` and
    `ExecReload` values; Dovecot's unit text on the three platforms.
  - *What "verified" proves for Postfix.* A Postfix server process started after
    the publication reads the selected certificate even when the master was not
    reloaded, and a process that was idle leaves within `max_idle`. The check
    proves that a listener presents the selected certificate; it does not prove
    that every process that was already running has been replaced.
  - *A server whose mail listeners cannot be reached on this host* (no TLS on
    25, 465, 587, or on 110, 143, 993, 995, on any of its own addresses), or
    whose owner gave every listener another certificate in `master.cf`: the
    renewal publishes the certificate, reloads, and then stays open as "not
    confirmed" or "not complete" until the owner continues it, and a later
    renewal waits behind it. Before this entry such a server was recorded as
    activated without evidence. The stack CelikPanel sets up opens these ports.
  - *Designed, not implemented: moving an enrolled server to a newer helper
    generation.* The file, loaded-unit and inverse primitives exist and have
    native evidence (`celikpanel-mail-renewal-transition/v1` with the complete
    previous kit, before-image v1, files v1, loaded v1; `MAIL-RENEWAL-KIT.md`).
    Missing are: a durable reservation and dispatcher for an "upgrade"
    operation beside enrollment's, admitted only by the owner's reviewed step;
    waiting for a running renewal instead of replacing its unit; the
    application rollback rule (an inverse back to the previous generation
    whenever the Agent declaration it was admitted with is restored); and the
    owner's view. The manifest schema stays v1 as long as the three templates
    do; a `v2` is needed only if a template or a manifest field changes, and
    then the reader must recognise both. The owner sees, on the mail
    certificate status, which release the renewal helper is from (the helper
    already answers `--inspect-build-identity`) and, when it predates this
    entry, that it reloads the services without confirming the certificate they
    present, with one reviewed action to move it and the same action as a
    root command of the new immutable helper for a server without the Panel.
    Until then the owner of an enrolled Ubuntu server checks after a renewal:
    `openssl s_client -connect localhost:465 </dev/null 2>/dev/null | openssl
    x509 -noout -fingerprint -sha256` against `openssl x509 -noout -fingerprint
    -sha256 -in /etc/ssl/celikpanel/_mail/host/current/fullchain.pem`, and runs
    `sudo postfix reload` when they differ.
  - *Screen text (merge of 2026-10-10).* The catalogue has the
    `err.SERVICE_ACTION_FAILED.*` and `err.SERVICE_ACTION_UNKNOWN` entries, in
    English and Turkish, and the Services screens show them in place with the
    service's line, the command and the unit that runs the service (operation
    guidance entry of this date). A verified failure stands on the failure
    surface and an unknown result on the attention surface. Inspected in a
    browser against a mock; not on a real service.
  - *A wrapper is recognised only on positive evidence.* When `systemctl show`
    cannot be read before the action, the unit keeps its own job result.
  - The `StartServiceMutation` RPC (Postfix and Dovecot, used when a mail
    service has been installed) now starts through the same verified path.

### A state-changing request carries one identity; a replay is answered, never run again (invariants 2, 4 and 6, 2026-10-10)

D-025 invariants 2 (a timeout is not proof of failure, success, or permission to
start again; unknown is its own state), 4 (the browser is an observer; retry is
bounded, idempotent and tied to one operation) and 6 (an operation's identity
stays reachable after reload or reconnect); constitution rule 3 ("refresh,
reconnect and timeout never authorize duplicate work"); D-024, D-029. No P0
item is closed or advanced. Found by a real-browser inspection and a read-only
inventory of the source at `7a64bda91`; not observed on an installed server.

- **Confirmed in the source at `7a64bda91`.**
  - *The browser repeats a request by itself.* When a connection is reset while
    a POST is being sent, Chrome sends it again: one click reached the Panel
    three times. Of about 115 state-changing routes, 12 are harmful when they
    run twice.
  - *A reset tore the first attempt.* Handlers passed the connection's context
    to the Agent call and to the database writes after it. The cancelled Panel
    returned while the Agent went on, and the replay ran against that state.
  - *The eight routes of this entry, each read in the code and reproduced by
    `TestRequestIdentityEightRoutesRepeatTheirEffectWithoutTheGuard`:*
    - restore of a domain backup: the Agent had no lock, so each arrival wrote
      a safety backup, replaced the document root and imported the databases,
      side by side;
    - cPanel import: stopped between two Agent calls with the site half
      imported (`TestImportApplyWithoutTheGuardStopsWhenTheConnectionGoesAway`);
      the replay was then refused as "domain already exists";
    - Let's Encrypt reissue: every arrival forced another issuance (three
      arrivals, three issuances);
    - manual backup: no job key, so no job lock and one archive per arrival;
    - the Panel's own account on a database engine: a new password per
      arrival, with nothing keeping two arrivals apart and the record written
      on the connection's context;
    - VPN peer: new keys and a new address per arrival (three peers);
    - database on a database server: MariaDB accepts the second `CREATE
      DATABASE IF NOT EXISTS`, the replay fails on the existing record, and its
      compensation drops the database the first request created and recorded;
    - database of a domain: created on the engine, not recorded by the Panel.
- **Changed.**
  - *The guard* (`cmd/panel/request_identity.go`), inside authentication and in
    front of the router. A request for one of the eight routes must carry
    `X-CelikPanel-Request-Id` (32 lowercase hexadecimal characters); without it
    the answer is `428 REQUEST_ID_REQUIRED` and the handler is not reached.
    The first arrival writes a `running` row and runs the handler on a context
    the connection cannot cancel, bounded by the route's time limit (restore 40
    min, import 2 h, issuance 25 min, backup 35 min, databases 15 min, engine
    account 12 min, VPN peer 10 min). The answer is stored, then sent. A
    handler never starts without its row.
  - *A replay* (same identity, actor and SHA-256 of method, path, query and
    body) is answered from the row. While the first is running it waits up to
    20 seconds, then gets `409 REQUEST_IN_PROGRESS` with the same identity. The
    same identity for anything else is `409 REQUEST_ID_REUSED`.
  - *Unknown stays unknown.* A row left `running` by a previous process, or by
    a handler that failed unexpectedly, is `interrupted`; its replay is `409
    REQUEST_OUTCOME_UNKNOWN` and the request is never executed again under
    that identity.
  - *Secrets are not retained.* The engine-account and VPN peer routes, a
    database answer that carries a password minted by that request, and any
    answer over 64 KiB keep only the status code; the replay is `409
    REQUEST_COMPLETED_RESULT_NOT_RETAINED` (reason `failed` when the first
    attempt ended with an error). The request body is never stored.
  - *At the Agent.* A second restore of a domain is refused while one is
    running, before anything is read or written (`409
    BACKUP_RESTORE_IN_PROGRESS` at the Panel). A manual backup sends its
    request identity as the job key (`request:<identity>`), so the Agent's job
    lock and its lookup of an archive this job already published apply.
  - *At the Panel.* Opening, re-keying and removing one database server's own
    account run one at a time, each reading the row again under the lock.
  - *In the browser.* The one fetch interceptor adds the header to every
    non-GET `/api/` call whose body does not carry `request_id`, one identity
    per action, never to another origin. On the eight routes a lost answer
    (connection failure, or a 408, 429, 502, 503 or 504 that is not JSON; the
    Panel's own refusal with one of these statuses is its answer and is shown)
    is asked for once more after 1.5 seconds with the same identity and that
    answer is used. When that brings no answer either, or the Panel answers
    `REQUEST_OUTCOME_UNKNOWN` or `REQUEST_IN_PROGRESS`, each of the eight
    screens shows the result as not known the way the fourth batch of the
    remote-state rule does for a change without an identity: a notice in place
    that says which happened, a read-only re-read, and the controls that
    change or remove off until that read answers. A change that was made while
    its one-time result reached nobody says what was made and what to do. The
    import page keeps the identity and the exact body of its request: starting
    again after the read-only check is the same request, which the server
    answers from the first run and cannot import twice.
  - Every other route behaves as before, with or without the header.
- **Schema or version transition.** Migration 43
  (`043_request_identities.sql`) creates `request_identities` and its expiry
  index through the ordinary ledger; no existing table changes. An older Panel
  refuses to start on a ledger that carries entry 43
  (`TestOlderReleaseRefusesALedgerWithTheRequestIdentitiesEntry`); rollback is
  the pre-update snapshot restore, as for every earlier migration. The table
  holds no owner data: after a restore that loses it a replay is a first
  arrival, which is what it was before this change. **Now required:** the
  header on the eight routes. Additive: the header on every other state-changing
  call (ignored), `X-CelikPanel-Request-Id` and `X-CelikPanel-Request-Replayed`
  on guarded answers, `vars.request_id` on the guard's refusals,
  `CreateRequest.JobKey` on manual backups (a field an older Agent already
  reads), the Agent answer `RESTORE_IN_PROGRESS`. New refusal codes:
  `REQUEST_ID_REQUIRED`, `REQUEST_ID_REUSED`, `REQUEST_IN_PROGRESS`,
  `REQUEST_OUTCOME_UNKNOWN`, `REQUEST_COMPLETED_RESULT_NOT_RETAINED`,
  `BACKUP_RESTORE_IN_PROGRESS`. A page opened before the update is refused on
  the eight routes until it is reloaded.
- **Recovery behaviour.** Nothing is retried or repaired automatically. At
  start the Panel marks every `running` row `interrupted` before it serves an
  application request; a `running` row that this process is not running is
  treated the same way when its replay arrives, so a failed start-up pass or a
  failed write of the outcome cannot turn into a wait for work nobody runs. An
  interrupted request has an unknown outcome: the owner checks the current
  state on the page and makes the change again only if it is missing. The
  Agent's work is not cancelled by the Panel's time limit or by a Panel
  restart; native services keep running without the Panel exactly as before,
  and rows expire after 24 hours.
- **Evidence.** Component tests; no native run.
  - Panel, the guard: `TestRequestIdentityFirstArrivalRunsAndReplayIsAnsweredFromTheRow`,
    `TestRequestIdentityNeverStoresTheRequestBody`,
    `TestRequestIdentityIsRequiredOnProtectedRoutesAndIgnoredElsewhere`,
    `TestRequestIdentityReusedForADifferentRequestIsRefused`,
    `TestRequestIdentityReplayWhileRunningWaitsThenSaysInProgress`,
    `TestRequestIdentityRunningRowsAreInterruptedAtStartAndNeverReExecuted`,
    `TestRequestIdentityOversizeAnswerKeepsOnlyItsStatus`,
    `TestRequestIdentitySecretAnswersAreNeverStored`,
    `TestRequestIdentityExpirySweep`,
    `TestRequestIdentityHandlerPanicLeavesATruthfulRow`,
    `TestRequestIdentityHandlerOutlivesTheConnection`,
    `TestRequestIdentityConcurrentArrivalsRunOnce`,
    `TestRequestIdentityHandlerDoesNotRunWithoutItsRow`,
    `TestKeyedLocksSerialisePerKeyAndForgetIdleKeys`.
  - Panel, the eight routes through the product's dispatcher with a fake Agent
    or database driver: `TestRequestIdentityEightRoutesSentThreeTimesInARow`,
    `TestRequestIdentityEightRoutesSentThreeTimesAtOnce` (one effect, the same
    answer; for a one-time answer exactly one arrival gets it),
    `TestRequestIdentityEightRoutesRepeatTheirEffectWithoutTheGuard`,
    `TestRequestIdentityRoutesMuxMirrorsMain`,
    `TestImportApplyIsNotCutWhenTheConnectionGoesAway`,
    `TestImportApplyWithoutTheGuardStopsWhenTheConnectionGoesAway`,
    `TestDatabaseAdminAccountChangesAreSerialisedPerServer`,
    `TestRestoreRefusedByTheAgentWhileAnotherRunsIsANamedRefusal`. The import
    case ends at the import's second Agent call; a whole import was not run.
  - Agent: `TestOnlyOneRestoreOfADomainHoldsTheLock`,
    `TestConcurrentRestoreClaimsNeverOverlap`,
    `TestRestoreBackupIsRefusedWhileAnotherRestoreOfTheDomainRuns`,
    `TestSecondRestoreOfADomainIsRefusedWhileTheFirstRuns`,
    `TestManualBackupWithTheRequestJobKeyPublishesOnce`.
  - Migration: `TestRequestIdentitiesMigrationContracts`,
    `TestRequestIdentitiesMigrationAppliesToAnExistingDatabase`,
    `TestOlderReleaseRefusesALedgerWithTheRequestIdentitiesEntry`.
  - Web: `web/tests/request-identity-runtime.test.mjs` (also: the Panel's own
    refusal is never asked for again; one definition of a result that is not
    known for the eight screens); the backup cases of
    `web/tests/remote-state-mounted-batch4.test.mjs`;
    `web/tests/service-action-outcome.test.mjs` (the status-only answers); the
    import case of `web/tests/remote-state-mounted.test.mjs`. Harness:
    `deploy/e2e/dns-pair-acceptance/test_panel_api.py` (the driver names its
    unsafe requests the way the web interface does);
    `test_populated_database.py`, `test_database_exchange_rows.py` and
    `test_guest_populated_baseline.py` (the schema 43 pin).

Open: a real, installed Chrome was run against a loopback mock that keeps this
guard's contract (`web/tools/browser-inspect`, scenarios `idbackup`,
`idrestore`, `idcertificate`, `iddomaindb`, `idserverdb`, `idaccount`,
`idpeer`, `idimport`, `idrefusal`, `serviceaction`; 53 states in each of eight
configurations: 1440x900 and 390x844, English and Turkish, light and dark).
With the connection really reset, one click reached the mock up to 10 times
(the requests Chrome repeats by itself and the page's one second asking), every
arrival under one identity, and each of the eight changes was made once. That
is the browser against a mock, not against this guard; no Panel was restarted
in the middle of one of the eight; no real restore, import, issuance, backup or
database engine was run. The route time limits and the 20-second wait are chosen, not measured. The
time limit bounds the Panel's handler, not the Agent's work, which the Agent
RPC cannot cancel. A Panel that stops while a guarded request runs leaves the
Agent's work unreconciled: the row says unknown and the owner checks. The
owner-started panel update does not yet look at `running` request identities
before it stops the Panel. The guard answers a repeat of the same request; two
separate clicks are two requests and both run, except where a lock of the
route itself refuses or orders them (restore, engine account, certificate). The
engine-account answer carries no password and is still kept as status only; the
screen treats that replay as the success it was. A manual backup now stops on
an unreadable `.cpbak` in the domain's backup directory, as a scheduled backup
already did. The update harness's populated-database proof
(`deploy/e2e/release-recovery/populated_database.py`) pins schema 43 beside 38
and 42 since the merge of 2026-10-10: the migration ledger digest
`a0b5c4247f83...` and the schema digest `48cbd3b47573...`, computed from the 43
migration files the way its offline tests build their input (the same
computation reproduces the two existing pins), 66 tables: the 65 of schema 42
and `request_identities`. `verify_copy` and `guest_populated_baseline.py verify
--expected-version` accept 43; `database_exchange_rows.verify_pair` reads from
the candidate's own ledger which pinned schema it reached, holds it to that
pin, and requires `request_identities` to be empty after a migration-only
exchange. A cell that verifies this candidate passes 43 where it passed 42. No
cell was run with it. The Panel has no control that sets a database user's
password, so "a minted database password is set again" (D-029) is done on the
engine; the screen says so. Not covered: the other harmful routes of the
inventory (service and application restart, plans, enrollments), the about 38
routes that report wrongly after a replay, the 7 unclassified routes and the
version-token routes.

### Corrections from the second native measurement (invariants 1-4 and 6, 2026-10-11)

D-025 invariants 1 (the owner's native configuration is detected, not
replaced), 2 (unknown is not absent, empty or success), 3 (the unsafe write is
stopped at its own boundary), 4 (a mutation reads its pre-image, validates and
has a tested inverse) and 6 (the screen renders the authoritative state);
D-022, D-024, D-029. No P0 item is closed or advanced. Source: the `set2` run
of 2026-10-09 (UTC) on disposable QEMU/KVM guests (Debian 13, Ubuntu 24.04,
Arch; evidence `deploy/e2e/release-recovery/evidence/set2-20261011/`), which
confirmed the corrections of the entry before this one and measured three
candidate defects (P3, P4, P5) and the observations O6-O15. Nothing here was
observed on an installed server. This entry corrects them in source; none of
the corrections has been measured on real services.

- **Measured.**
  - *O15, a secret answered to the browser.* `POST
    /api/v1/import/cpanel/inspect` answered each mailbox's password hash
    (`mail_accounts[].crypt_hash`): the handler encoded the Agent's answer as
    it came. The apply route already read the archive again on the server; the
    page sent the archive's path and the owner's choices, never the hashes.
  - *P3, a failed Reload answered "keeps running with the settings it had",
    which nobody had read.* (a) PostgreSQL with an owner's drop-in whose
    `ExecReload` signals the server and then fails: the instance's
    `ReloadResult` is `exit-code` and `pg_conf_load_time()` had moved; the
    server had re-read its files. (b) A Reload of a stopped Postfix or Dovecot
    got the same sentence.
  - *O8, Stop of Postfix with a refused `main.cf` answered `502
    SERVICE_ACTION_UNKNOWN` although the master was gone.* `postfix status`
    reads `main.cf` before it answers, so it cannot answer in that state.
  - *P4, the files step of an import refused an archive that holds the
    directory member `homedir/public_html/`* ("unsafe cpmove member path"), the
    route answered `202` with `status: pending`, and the domain, the mailbox
    and the database were imported while the site files were not. Nothing was
    pending: every step had ended.
  - *P5, Arch: a PHP site could not be created, so every import answered
    `500`.* The pool file was written to `/etc/php/8.5/fpm/pool.d/`, the Debian
    layout, and the reload named a unit `php8.5-fpm`.
  - *O9.* A certbot run that did not issue answered `500 INTERNAL` "internal
    server error".
  - *O10.* `database-servers/{id}/databases` answered the new user's password
    also when the caller had sent it, so the answer was not kept and a replay
    got the status-only refusal.
  - *O11.* A service action was refused `409 server_setup_busy` while the setup
    only waited for a public DNS record, for the moments in which its runner
    asked the resolvers again.
  - *O14.* The Databases page showed `15.1` for a MariaDB 10.11.14 (Ubuntu
    24.04: the client's version) and the literal `VERSION()` on Arch.
- **Changed.**
  - *The import preview and the hashes*
    (`internal/transport/cpmove_contracts.go`, `cmd/agent/cpmove_rpc.go`,
    `cmd/panel/import_handlers.go`). The browser is answered a type of its own,
    with every field named: a mailbox is its address, its quota and
    `has_password`. `CpmoveMailAccount.CryptHash` is never encoded as JSON
    (`json:"-"`); it travels from the Agent to the Panel over their local RPC,
    and only when the Panel asks for it
    (`CpmoveInspectRequest.IncludeMailHashes`), which only the apply of an
    import with mail does. The apply reads the archive again on the server, as
    before. A mailbox whose password field is not a crypt hash (a suspended
    one) is now listed with `has_password: false` instead of being left out,
    and an apply reports it as a step that was not imported instead of skipping
    it silently.
  - *A failed reload says only what was verified*
    (`cmd/agent/service_action_verify.go`,
    `cmd/panel/service_action_outcome.go`, `internal/transport/rpc.go`). Three
    new stages. `not_running`: a reload of a stopped Postfix or Dovecot, or of
    a wrapper with no running unit behind it; answered `409`, nothing was sent
    to the daemon. `reload_reread` and `reload_not_reread`: PostgreSQL only.
    Before a reload the Agent reads, over the local socket and without sending
    a signal, the postmaster's process ID (`postmaster.pid`),
    `pg_postmaster_start_time()` and `pg_conf_load_time()`; after a reload that
    the unit reported as failed it reads them again. Only when both readings
    are of the same server process and that process is the unit's main process
    is a later load time "it re-read its files" and an unchanged one, read
    twice, "it did not". In every other case, and for every service that cannot
    be asked, the stage is the plain `reload`, whose sentence claims neither
    state.
  - *Stop of Postfix is judged by the master's process*
    (`cmd/agent/mail_service_verify.go`). After `systemctl stop postfix` the
    Agent reads the process ID in `<queue_directory>/pid/master.pid` and
    `/proc/<pid>/comm`: the master is gone when that entry does not exist or
    belongs to another program. `postfix check` is no longer asked for a stop.
    Only when the process cannot be looked for is Postfix asked itself, as
    before, and only then can a refused configuration make the outcome unknown.
  - *Directory members of an archive* (`cmd/agent/cpmove_extract_linux.go`).
    One trailing slash is taken off the name of a member that is a directory,
    the way tar stores it. Basis: the tar format (POSIX ustar typeflag `5`; GNU
    tar, Python's `tarfile` and Go's `tar.FileInfoHeader` all write the slash)
    and the import's own inspection, which already cleaned the name; the
    repository holds no real cPanel archive, and none was available to the run.
    Every other refusal stands and is tested: a `..` component anywhere, a
    backslash, a NUL, a doubled trailing slash, a payload path that cleans to
    nothing, a file's name with a trailing slash, symbolic links, hard links,
    devices.
  - *An import answers what it came to* (`cmd/panel/import_handlers.go`). `200`
    with `status: "active"` when every chosen part was imported, or `status:
    "partial"`, `code: IMPORT_PARTIAL`, the lists `imported` and
    `not_imported`, `domain_status` and a `message` (D-024). It never answers
    `202` or `status: "pending"`. A site that could not be created is `502
    IMPORT_SITE_NOT_CREATED` instead of a bare `500`.
  - *PHP-FPM on a single-unit host* (`internal/services/php_layout.go` and the
    five files that built the Debian paths; `cmd/agent/site_rpc.go`,
    `cmd/agent/vhost_rpc.go`). Decision: PHP sites on Arch are meant to be
    supported. Basis in the source: the catalogue maps `php-fpm` for pacman and
    names Arch's single unit, the instance listing asks the program for the
    version on that layout, and the capability read was changed (B3b) so that
    Add Domain offers PHP there. The layout is read from the host, as the
    instance listing reads it: a version with its own tree under `/etc/php` is
    the versioned layout; a host without it but with `/etc/php/php-fpm.d` is
    the single-unit layout (pools in `/etc/php/php-fpm.d/`, unit `php-fpm`,
    program `php-fpm`, `/etc/php/php.ini`, sockets under `/run/php-fpm/`). The
    socket's owner is the web server account that exists (`www-data`, `nginx`,
    `http`).
  - *A certbot failure is typed* (`cmd/agent/certbot_failure.go`,
    `cmd/panel/certificate_issue_failure.go`). The Agent reads certbot's own
    output for three kinds (the authority could not be reached, it refused a
    validation, one of its limits was reached), adds `timeout` and `tool`, and
    one bounded line. The answer is `502 CERTIFICATE_ISSUE_FAILED` with the
    kind as `reason`; certbot's line goes to an administrator only.
  - *A waiting setup does not refuse service actions*
    (`cmd/panel/server_setup_operations.go`). The rule: an execution is
    mutating while its row is `running`, except when the step it is at is the
    public address check (`access_dns`), which only asks public resolvers. A
    row that cannot be read as an execution counts as mutating.
  - *A password the caller sent is not sent back*
    (`cmd/panel/database_v2_handlers.go`). The database and the database-user
    routes answer `password_set: true`, and `password` only when the request
    minted it. The first answer is therefore kept and replayed like any other.
    No other route was found that echoes a sent password.
  - *The MariaDB version is the server's*
    (`internal/services/mariadb_driver.go`, `version_detector.go`,
    `cmd/panel/database_admin_account_handlers.go`). The running engine is
    asked whenever the Panel has an account on it, with a statement that marks
    its own answer (`version=...`); the service scan asks the server program
    (`mariadbd --version`), never the client.
- **API changes (for the release notes).**
  - `POST /api/v1/import/cpanel/inspect`: `mail_accounts[].crypt_hash` is gone;
    `mail_accounts[].has_password` (boolean) is new. A mailbox without a
    password in the archive is now listed.
  - `POST /api/v1/import/cpanel/apply`: `200` in place of `202` for an import
    that ended with a part not imported; `status` is `active` or `partial` (it
    was `active` or `pending`); new fields `domain`, `domain_status`, `code`,
    `message`, `imported`, `not_imported`. New refusal `502
    IMPORT_SITE_NOT_CREATED`.
  - `POST /api/v1/service/action`: new reasons `not_running` (answered `409`),
    `reload_reread`, `reload_not_reread`; a Stop of Postfix with a refused
    `main.cf` answers `200` when the master is gone.
  - `POST /api/v1/domains/{id}/ssl/letsencrypt`: `502 CERTIFICATE_ISSUE_FAILED`
    with a `reason` in place of `500 INTERNAL` for a certbot run that did not
    issue.
  - `POST /api/v1/database-servers/{id}/databases` and `.../users`: `password`
    only when the request minted it; `password_set` is new.
- **Not changed, and why.**
  - O6 and O7 (a restarted Panel does not cut a running restore; after a killed
    Panel the Agent finished it while the row says the outcome is unknown) are
    what D-029 describes; reconciling the row with the Agent is not part of
    this entry.
  - O12: a Reload of MariaDB is answered with systemd's own line. The Services
    screens send Start, Stop and Restart only, so no screen offers that Reload;
    it is reachable through the API. O13 and O2 are unchanged.
  - The other DNS waits of a setup (`primary_dns`, `infrastructure_dns`) still
    refuse service actions while they are re-checked: their re-check can
    publish native DNS records. The wait for the final verification (which
    holds the reverse-DNS check) never sets the row to `running`, so it never
    refused.
  - On a single-unit host the extension directories (`mods-available`,
    `conf.d`) are still the Debian ones, and a PHP version switch still builds
    its socket path on the Panel; such a host has one version to switch to.
  - A version already recorded for an engine stays until the Panel's account on
    it is provisioned again.
  - The Domains page treats a domain's `pending` status as a deletion that may
    be waiting and asks for its marker; a domain left by a partial import has
    none and is drawn as an ordinary row.
- **Schema or version transition.** No database schema and no persisted state.
  The Agent's RPC gains fields that are transferred by name:
  `CpmoveMailAccount.HasPassword`, `CpmoveInspectRequest.IncludeMailHashes`,
  `IssueLetsEncryptResponse.Failure` and `FailureDetail`, and three
  `ServiceActionResult.Stage` values. The archive calls already require the
  Panel and the Agent to be the same build. A Panel that meets an Agent without
  the new fields shows a mailbox as having a password when a hash arrived,
  answers a certbot failure as before, and has no sentence to choose for a
  stage it is not sent. A `request_identities` row written before the update
  replays the answer it stored, in its old shape, until it expires.
- **Recovery behaviour.** Nothing retries by itself. A partial import leaves
  the domain and what was imported in place; the owner adds the missing parts
  by hand, or removes the domain and imports the archive again, and an import
  into an existing domain is refused. A certificate request that failed added
  nothing: what certbot left of it is removed before the answer, and a
  certificate the site had keeps serving. A reload that was reported as failed
  is not repeated by the Panel, and no signal is sent to PostgreSQL to learn
  what it did.
- **Evidence.** Component tests only; the native re-run is pending. Agent:
  `cpmove_set2_linux_test.go` (an archive as tar writes it, every refusal, the
  hashes handed over only to an apply), `service_action_verify_test.go` and
  `mail_service_verify_test.go` (each PostgreSQL reading, a stopped daemon,
  Stop judged by the master's process), `certbot_failure_test.go`. Panel:
  `set2_corrections_test.go` (no answer, stored answer or log line holds a
  hash-shaped value; the partial answer; the certificate answer; a sent
  password is not echoed and its answer is replayed; the engine is asked for
  its version), `server_setup_busy_rule_test.go`,
  `service_action_outcome_test.go`. Services: `php_layout_test.go`. Screens:
  `web/tests/set2-corrections.test.mjs`, and a real Chrome against the loopback
  mock (`web/tools/browser-inspect`, scenarios `importpreview`, `importresult`,
  `reloadwording`, `certfailure`; desktop and phone, English and Turkish, light
  and dark). No real cPanel archive, no certificate authority and no Arch host
  was used.
- **Open.**
  - No correction here has been measured on real services. The native re-run
    must show: the preview and every stored answer without a hash and the
    mailbox imported with its password; an archive with directory members
    imported completely, and a failed files step answered `200` / `partial`;
    the PostgreSQL hook sequence answered `reload_reread`, a stopped Postfix
    and Dovecot answered `409` / `not_running`, and Stop of Postfix with a
    refused `main.cf` answered `200` / `stopped`; on Arch a PHP site created,
    served and deleted, and an import completed; a certbot failure answered
    `502 CERTIFICATE_ISSUE_FAILED`; no `server_setup_busy` while the setup
    waits at `access_dns`; a sent database password not echoed and its replay
    answered from the row; the server's MariaDB version on all three platforms.
  - Whether a PHP page executes on Arch under the packaged unit's hardening,
    and whether `/run/php-fpm` is where a site's socket may live there, is
    established only by that run.
  - Real cPanel archives (the home directory as a nested `homedir.tar`,
    suspended mailboxes, large sites) have not been imported.

### Corrections from the final native round (invariants 1-4 and 6, 2026-10-12)

D-025 invariants 1 (the owner's native configuration is detected, not
replaced), 2 (unknown is not absent, empty or success), 3 (the unsafe write is
stopped at its own boundary), 4 (a mutation reads its pre-image, validates and
has a tested inverse) and 6 (the screen renders the authoritative state);
D-022, D-024, D-029. No P0 item is closed or advanced. Source: the `set3` run
of 2026-10-09 (UTC) on disposable QEMU/KVM guests (Debian 13, Ubuntu 24.04,
Arch; evidence `deploy/e2e/release-recovery/evidence/set3-20261012/`), which
passed every corrected item of the entry before this one on Debian 13 and
Ubuntu 24.04 and the whole update matrix from the published v0.1.0-alpha.81,
and measured one candidate defect on Arch (P5b) and the observations O16-O21.
Nothing here was observed on an installed server. This entry corrects them in
source; none of the corrections has been measured on real services.

- **Measured.**
  - *P5b, Arch: a PHP site still could not be created.* The pool was written
    and PHP-FPM accepted it; then nginx refused the virtual host (`open()
    "/etc/nginx/snippets/fastcgi-php.conf" failed`). The PHP vhost included
    `snippets/fastcgi-php.conf`, a file Debian's and Ubuntu's nginx packages
    ship (nginx-common) and Arch's does not; Arch ships `fastcgi.conf` and
    `fastcgi_params` in `/etc/nginx` and has no `snippets` directory. The Agent
    restored the vhost and removed the account; the Panel answered `500
    INTERNAL`, and an import `502 IMPORT_SITE_NOT_CREATED`. With that one file
    placed by hand (second reading, an owner action) the site was created,
    served PHP as its own account under the packaged unit and was deleted
    cleanly, and every import completed.
  - *O21.* On that guest the site's socket was
    `/run/php-fpm/php8.3-fpm-site2.sock` although the only PHP is 8.5.11: the
    create handler read `/etc/php/<version>/fpm` on the Panel's own disk and
    took the literal `8.3` when it found nothing.
  - *O16.* A Reload of a stopped nginx and of the stopped PostgreSQL wrapper
    answered `502` / `command` with systemd's line ("postgresql.service is not
    active, cannot reload."): systemd refused the reload before the Agent's own
    reading applied. Only Postfix and Dovecot were answered `409` /
    `not_running`.
  - *O17.* An archive member named by an absolute path was left out of the
    import and the answer was `200` / `active` without a word about it. Nothing
    had been written for it.
  - *O19.* After a Stop of Postfix with a main.cf it refuses, the answer was a
    truthful success (the master was gone) and systemd showed the unit as
    `failed`, `Result=exit-code` (`postfix.service` on Debian 13,
    `postfix@-.service` on Ubuntu 24.04). The journal shows why: the unit's own
    stop command (`postfix stop`) reads main.cf first and exits 1 ("fatal: bad
    numerical configuration"), and systemd then ends the processes itself.
  - *O18.* After an automatic return from a defective candidate the update
    check still offers the same version, with `previous_attempt: {phase:
    recovered}`; a typed cause is in it only when the recovery record holds one
    (the start-check candidate), not for a candidate whose migration failed.
- **Changed.**
  - *The PHP hand-off is written out in the vhost*
    (`internal/services/templates/nginx/vhost.conf.tmpl`). The six directives
    of Debian's `snippets/fastcgi-php.conf` are rendered in its place, in its
    order: `fastcgi_split_path_info`, the `try_files $fastcgi_script_name =404`
    guard, `set $path_info`, `fastcgi_param PATH_INFO`, `fastcgi_index
    index.php`, `include fastcgi.conf`. The lines that followed the include are
    unchanged. A vhost now includes only `fastcgi.conf` and `fastcgi_params`,
    nginx's own files, which every package installs. No file is added to the
    server and none of the owner's is touched. For a site that was generated
    with the include, a re-render is the same configuration with the include
    expanded: nginx reads an include as the included file's text in its place.
  - *A site the web server refused is answered as that*
    (`internal/services/nginx_generator.go`, `cmd/agent/site_rpc.go`,
    `internal/services/site_orchestrator.go`,
    `cmd/panel/domain_web_server_refused.go`). `nginx -t` that exits with its
    own status is typed (`NginxConfigRefusedError`), and so is a vhost change
    whose inverse ran to the end (`VhostRestoredError`: the file and link are
    what they were, nginx accepted the previous configuration and was
    reloaded). Only when both hold does the Agent answer
    `WebServerRefusedConfig` with nginx's first `[emerg]` line. The Panel
    answers `502 SITE_WEB_SERVER_REFUSED`; its `reason` says whether the site's
    deletion on the Agent (the orchestrator's compensation, which answers
    success only when the vhost, the pool, the account and the site's directory
    are gone) was confirmed. nginx's line is shown to an administrator only.
  - *The PHP version of a new site is one the server runs*
    (`cmd/panel/domain_handlers.go`, `domain_php_handlers.go`,
    `internal/services/service_scanner.go`). The create handler takes the
    newest version the Agent reports (the program's own answer on a host with
    one unversioned PHP-FPM) and refuses a named version the server does not
    run (`409 PHP_VERSION_NOT_INSTALLED`) before anything is created. A version
    switch records the socket the Agent wrote the pool with
    (`services.PHPFPMSocketPath`) instead of building Debian's path. The list
    answers no PHP version for a domain without a site (it answered `8.3`). The
    configuration files listed for PHP-FPM are those of the installed layout,
    with no assumed version.
  - *An application unit runs as the web server's account of the host*
    (`cmd/agent/app_rpc.go`). The Panel asks for `www-data`; where that account
    does not exist the unit is written with `nginx` or `http`, in the order the
    rest of the product reads them.
  - *A reload of anything that is not running is `not_running`*
    (`cmd/agent/service_action_verify.go`). Read before anything is sent: a
    wrapper when every unit its reload reaches is `inactive` or `failed`, any
    other unit when it is loaded and `inactive` or `failed` itself. A state in
    between, a unit that is not loaded and a state that could not be read keep
    the service manager's own answer.
  - *A Stop that left the unit marked as failed says so and leaves the mark*
    (`cmd/agent/ service_action_verify.go`,
    `cmd/panel/service_action_outcome.go`). Decision: the Agent does not run
    `systemctl reset-failed`. The mark is systemd's own record of what the
    unit's stop command did, and the same one the owner's own `systemctl stop
    postfix` leaves on that host, so the Panel adds no native state of its own;
    clearing it would remove from `systemctl --failed` and from monitoring the
    one native sign that the configuration is refused and that the service
    cannot be started as it is, and would reset the unit's start-limit
    counters, which a Stop was not asked to do. Nothing the Agent could send
    avoids the mark: systemd runs the unit's stop command for every way of
    stopping it. The unit is read before the stop and after a verified one; a
    unit that was not failed before and is failed after is reported in the
    success (`note`), with systemd's result and, for Postfix, the line its own
    check prints now.
  - *What the files step of an import leaves out is counted and named*
    (`cmd/agent/cpmove_left_out.go`, `cpmove_extract_linux.go`,
    `cmd/panel/import_handlers.go`). Every member ends in exactly one of:
    imported; the whole step refused, as before, now naming the member and what
    it is (a symbolic link, a hard link, a device node, a named pipe, a name
    with `..`, a backslash or a NUL, a payload over the size or count limit);
    refused by its name and left out (an absolute path), which is listed as a
    step `member:<name>`, at most 20 and then a count, and makes the import
    `partial`; or outside `homedir/public_html`, which is counted by the folder
    of the archive it is in and said on the files step's own line. An import
    whose only missing entries are refused members is `partial` with
    `domain_status: active`: every chosen part is there, and the same archive
    would be refused the same entries again.
  - *The update card says before Start what already happened*
    (`web/src/components/PanelUpdateCard.tsx`). A version that was tried here
    and returned has its own heading, says what the server runs now, the
    recorded cause or that none was recorded, and what starting it again does.
    The version is not hidden and Start is not disabled.
  - *H42* (`deploy/e2e/release-recovery/build-upd1-artifacts.sh`): a dist build
    that fails or is refused stops the builder instead of being followed by the
    archive an earlier build left under the same name.
- **Other assumptions of the Debian layout that were looked for.**
  - Corrected here: the snippet file; the literal `8.3`; the socket path of a
    version switch; `www-data` as the account of an application unit; the
    PHP-FPM file list of the configuration scan.
  - Already read from the host, and seen working in the second Arch reading:
    the vhost directories (`sites-available`, `sites-enabled`, added to Arch's
    `nginx.conf` by the web server's setup step), the web server account, the
    pool directory, unit and socket directory of PHP-FPM, `/var/log/nginx`.
  - Not corrected: on a single-unit host the PHP extension directories are
    still Debian's; MariaDB's settings file is
    `/etc/mysql/mariadb.conf.d/50-server.cnf`; `DetectInstalledPHPVersion`
    still reads versioned trees only (the webmail setup uses it for package
    names that exist on Debian only); a site that was created as static gets
    PHP through the hosting type change, which was not exercised on Arch.
- **API changes (for the release notes).**
  - `POST /api/v1/domains/create`: `502 SITE_WEB_SERVER_REFUSED` with `reason`
    `removed` or `cleanup_unconfirmed`, `vars` and, for an administrator,
    `details`, in place of `500 INTERNAL` when nginx refused the site; `409
    PHP_VERSION_NOT_INSTALLED` for a named PHP version the server does not run.
  - `POST /api/v1/import/cpanel/apply`: `502 SITE_WEB_SERVER_REFUSED`
    (`import_removed`, `import_cleanup_unconfirmed`) in place of `502
    IMPORT_SITE_NOT_CREATED` for that cause; steps `member:<name>` and
    `members:<n>`; `status: partial` with `domain_status: active` when only
    such entries are missing; the files step's `detail` is longer.
  - `POST /api/v1/service/action`: `409` / `not_running` for a reload of any
    stopped unit (it was `502` / `command`); a successful Stop may carry
    `note`.
  - `GET /api/v1/domains`: `php_version` is empty for a domain without a site.
- **Not changed, and why.**
  - An owner who had edited the package's
    `/etc/nginx/snippets/fastcgi-php.conf`: a site's vhost no longer reads that
    file after its next re-render. The file is left in place and nothing
    detects that it differs from the packaged one.
  - The same refusal by nginx during a change of hosting type, of a certificate
    or of a site's settings still answers its earlier error; only site creation
    and the import carry the new answer.
  - A `..` component, a link or a device below the site folder still refuses
    the whole files step; only an absolute name is left out by itself.
  - O18: the check still offers the version and the release floor file stays at
    the candidate's sequence after a return. The update's own line ("offline
    panel database migration failed ...") is shown by the outcome notice after
    the return; the card before Start shows the typed cause or that none was
    recorded.
  - O20 (the published alpha.81's `web_mail` plan on Arch) is a harness limit
    of the baseline, not of this source.
- **Schema or version transition.**
  - No database schema and no persisted state. The Agent's RPC gains fields
    that are transferred by name: `CreateSiteResponse.ErrorDetail` and the
    error code `web_server_refused_config`; `ServiceActionResult.Notice`,
    `NoticeUnit`, `NoticeResult`, `NoticeDetail`;
    `CpmoveExtractResponse.Refused`, `RefusedCount`, `OutsideCount`,
    `OutsideGroups`. A Panel that meets an Agent without them answers as
    before. (Corrected 2026-10-09 from the fourth native run; an earlier form
    of this sentence said vhost files on disk are not rewritten by an update.
    They are: measured on Debian 13 and Ubuntu 24.04, the updated Panel's own
    start renders the hosted sites again — its journal line is "certificate
    startup reconcile: restored 2 hosted vhosts with one nginx validation and
    reload" — so a site created by v0.1.0-alpha.81 had the new text, without
    the snippet include, before any owner action; ten requests were answered
    the same before the update, after it and after a later save. The Panel
    start of earlier releases does the same render; what an owner's own edit
    of a generated vhost file meets at that start was not measured.) A later
    render (a certificate, a setting, a hosting change) is the same
    configuration. Sites and sockets already recorded with a version keep it.
- **Recovery behaviour.**
  - Nothing retries by itself. A site nginx refused is removed again by the
    Agent's own inverse and by the Panel's compensation; when that is not
    confirmed the domain row is kept so that it can be deleted from the Domains
    page. A reload of a stopped unit sends nothing. A Stop is never followed by
    `reset-failed`. An import with refused members keeps everything it imported
    and marks the domain as finished.
- **Evidence.**
  - Component tests only; the native re-check on Arch is pending. Services:
    `nginx_php_handoff_test.go` (the rendered PHP location is, directive for
    directive, the old one with Debian's file put in for the include, whose
    text is pinned by the SHA-256 the set3 run recorded; no vhost of any
    project type names a file under `snippets/` or includes anything but
    nginx's two files), `set3_corrections_test.go`. Agent:
    `set3_corrections_test.go`, `cpmove_set3_linux_test.go`. Panel:
    `set3_corrections_test.go`. Screens: `web/tests/set3-corrections.test.mjs`,
    `panel-update-card-mounted.test.mjs`, and a real Chrome against the
    loopback mock (`web/tools/browser-inspect`, scenarios `siterefused`,
    `importentries`, `stopnote`, `updaterolledback`; desktop and phone, English
    and Turkish, light and dark).
  - A local check with Debian 13's own nginx (`nginx` and `nginx-common`
    1.26.3-3+deb13u7, fetched and unpacked into a private directory of the
    development guest, not installed; loopback only): the package's
    `snippets/fastcgi-php.conf` has the pinned SHA-256 (`a9dd98bf...411f2`);
    `nginx -t` accepts the vhost as the previous source renders it on a layout
    with the snippet and refuses it without it, with the line measured on Arch;
    `nginx -t` accepts the vhost as this source renders it on a layout that has
    no `snippets` directory; and for 17 requests (a script, a query string,
    `PATH_INFO`, a missing script, the front controller, a static file, a dot
    file, the ACME location) the status and every FastCGI parameter, in order,
    are the same under both. Not checked: Ubuntu's package, Arch's nginx,
    PHP-FPM itself.
- **Open.**
  - The native re-check must show, on Arch: a PHP site created on a stock host,
    a PHP page executed as the site's account, the site deleted, an import
    completed; the socket and the recorded version carrying the installed PHP's
    version. On Debian 13 and Ubuntu 24.04, because the vhost template changed:
    that `/etc/nginx/snippets/fastcgi-php.conf` has the pinned SHA-256; a PHP
    site created, a PHP page executed, `PATH_INFO` and a missing script
    answered as before; a site created by the published alpha.81 re-rendered by
    this source with `nginx -t` passing and the page still served.
  - Also to be measured: a refused site answered `502 SITE_WEB_SERVER_REFUSED`
    with nothing of it left; a reload of a stopped nginx, MariaDB and
    PostgreSQL wrapper answered `409`; the Stop of Postfix with a refused
    main.cf answered `200` with the note and the unit still `failed`; the
    absolute member listed and the domain `active`.
  - Real cPanel archives have not been imported; the count of entries outside
    the site folder was seen only on fixtures.

### Corrections after the set4 native measurement (invariants 2, 3 and 6, 2026-10-09)

D-025 invariants 2 (unknown is not absent, empty or success), 3 (the unsafe
action is stopped at its own boundary) and 6 (the screen renders the
authoritative state); D-022, D-024. No P0 item is closed or advanced. Source:
the `set4` run of 2026-10-09 (UTC) on disposable QEMU/KVM guests (evidence
`deploy/e2e/release-recovery/evidence/set4-20261009/`), which found one product
failure (its item 10 on Ubuntu 24.04) and two misstatements (its observations 5
and 6), and the `set4b` measurement of the same day (evidence
`deploy/e2e/release-recovery/evidence/set4b-20261009/`), which first measured
what the Agent reads around that Stop and then measured the correction. Nothing
here was observed on an installed server. 2026-10-09 is the calendar date; the
dates 2026-10-10 to 2026-10-12 of the entries above are labels of rounds.

- **Measured.**
  - *Item 10, Ubuntu 24.04: the Stop was answered before Postfix had stopped,
    and the unit was read while systemd was still stopping it.* On a guest with
    the product as set4 measured it, five Stops out of five through the Panel,
    with a main.cf that `postfix check` refuses, answered `200
    {"applied":"stopped","outcome":"verified","success":true}` without a
    `note`, and `postfix@-.service` ended `failed` (`Result=exit-code`) each
    time. `strace` on the Agent (two of the five) shows what it read. Before
    the stop both units answered `LoadState=loaded`, `ActiveState=active`,
    `Result=success`, so the instance unit was counted as not failed. After
    `systemctl stop postfix`, `postconf -h queue_directory` exited 0 and wrote
    "/usr/sbin/postconf: warning: /etc/postfix/main.cf: #comment after other
    text is not allowed: # raised for the campa..." to its error stream and
    then `/var/spool/postfix` to its output. The Agent reads both streams as
    one buffer and took the buffer whole as the directory: it opened a path
    made of the warning line, a line break and
    `/var/spool/postfix/pid/master.pid`, the kernel answered "no such file",
    and that was read as "no master ever started here". The master was looked
    for once and taken as gone 29 to 82 ms after the stop command had returned.
    The Agent then read the two units once: `postfix.service` `inactive`,
    `postfix@-.service` `ActiveState=deactivating`, `Result=success`. Not
    failed, so no note.
  - *The moments, on one clock.* A kernel trace of the programs the Agent
    started and systemd's own state timestamps (three Stops without `strace`):
    `systemctl stop postfix` returned 1 to 3 ms after `postfix@-.service` left
    `active`; the Agent's reading of that unit started 82 to 102 ms after it
    left `active`; the master ended 1008 to 1057 ms after, and the unit became
    `failed` 2 to 4 ms after the master ended. So the Agent had read the unit,
    and taken the stop as verified, about 0.9 seconds before Postfix had
    stopped. (Corrected after intake of the evidence, 2026-10-09: an earlier
    form of this sentence said the answer "was given" then. The HTTP answer
    itself took 1.9 to 3.3 seconds, so it reached the caller after Postfix
    had stopped; what came too early was the reading it rested on.) The
    owner's own `systemctl stop
    postfix` on the same guest, sampled every 10 ms: it returned after 24 ms;
    the unit showed `deactivating (stop)`, `Result=success`, until its stop
    command (`postmulti -i - -p stop`, which refuses main.cf and exits 1 after
    Postfix's own one-second pause) ended 1028 ms after the command was sent;
    the master ended 3 ms later and the unit became `failed (failed)`,
    `Result=exit-code`, 3 ms after that.
  - *What set4's record inferred, and what was measured instead.* set4's README
    read the journal's timestamps as "the unit was read once, before systemd
    marked it failed (the mark comes 4 ms after the master ends)", and said
    that this was an inference. The single reading is right; the cause is not a
    window of 4 ms. The unit was read about 0.9 seconds before the mark,
    because the master had been taken as gone at the first look.
  - *Debian 13.* The same Stop gave the note in set4, twice. There
    `postfix.service` runs the daemon itself, and `systemctl stop postfix`
    returns after that unit's whole stop, so the single reading saw `failed`.
    Whether the master lookup misread postconf's answer there too was not
    measured before the correction; the code and the warning are the same.
  - *Observation 5 of set4.* After an automatic return the update check carries
    one time, `previous_attempt.finished_at`; the card put it into a sentence
    that said "was started here on {time}". In the cell where both are known
    the owner's start was at 12:06:13Z and `finished_at` is 12:07:43Z.
  - *Observation 6 of set4.* An import with `do_dns: false` on a server in
    external DNS mode answered `imported: [domain, files, dns, ...]` on the
    three platforms: the `dns` step ended `ok` with "external DNS ownership
    preserved; ..." and every `ok` step was listed as imported.
- **Changed.**
  - *The queue directory is one line of postconf's answer*
    (`cmd/agent/mail_service_verify.go`, `postfixQueueDirectory`,
    `postconfOnePath`). A line that begins with the name postconf was started
    under, `: ` and `warning`, `error`, `fatal` or `panic` is postconf's own
    message and is left out; exactly one other line must remain and it must be
    a clean absolute path. Anything else (no line, two lines, a relative path)
    is not a directory and nothing is claimed. Both readers of the master use
    it (`postfixMaster`, `postfixMasterProcess`).
  - *"No master.pid" is a statement only where its directory exists*
    (`postfixMasterProcess`). A missing file used to mean "no master ever
    started with this queue directory" for any path. It means that only when
    `<queue_directory>/pid` is an existing directory; otherwise the master was
    not looked for, and with a refused main.cf the Stop is unknown, as it
    already was when the process could not be looked for.
  - *The unit is read once it has settled*
    (`cmd/agent/service_action_verify.go`, `noteStopLeftUnitFailed`). While
    systemd shows a watched unit as `activating`, `deactivating` or
    `reloading`, it is read again: at most 30 readings 500 ms apart for all the
    units of one stop together, the interval and bound every other verification
    in that file uses. Only `systemctl show` is sent meanwhile. A unit that
    ended `failed` is reported as before (`unit_marked_failed`), with Postfix's
    own line when its check prints one.
  - *A unit that did not settle is said as that*
    (`transport.ServiceActionNoticeUnitNotSettled`,
    `cmd/panel/service_action_outcome.go`, `ServiceActionNotice.tsx`). When the
    bound ends with the unit still between two states, or the unit cannot be
    read after the stop although it was read before it, the success carries
    `note` with `reason` `unit_not_settled` (and `vars.state`) or
    `unit_state_not_read`. Staying silent would read as "the unit was looked at
    and is clean". The note claims neither a mark nor its absence; its command
    is `systemctl status <unit>`, which changes nothing. The Stop itself stays
    `verified`: the service's own process was seen to be gone.
  - *The update card's sentence names the time as the attempt's end*
    (`web/src/i18n/screens/server/en.ts`, `tr.ts`,
    `panelUpdate.previousAttempt.recovered`). Text only; the card and what it
    passes are unchanged.
  - *An import step that imported nothing is neither imported nor failed*
    (`cmd/panel/import_handlers.go`, `web/src/components/ImportPage.tsx`). Such
    a step keeps `ok: true` and carries `state` (`left_to_owner`, `not_chosen`,
    `none_in_archive`, `none_imported`); the answer lists it under `left_out`.
    It applies to `dns` in every DNS mode when the archive's records were not
    imported, to `mail` and `forwarders` when none came in, and to `files` when
    the site folder of the archive is empty. `ok`, and with it `status` and
    `IMPORT_PARTIAL`, are decided as before: only a step that failed makes an
    import partial.
- **API changes (for the release notes).**
  - `POST /api/v1/service/action`: a Stop of Postfix is answered when its
    master process has ended (on Ubuntu 24.04 with a refused main.cf about one
    second later than before). A successful Stop may carry `note` with `reason`
    `unit_not_settled` or `unit_state_not_read` and `vars` `pending_unit`,
    `command`, `state`; and a Stop may take up to about 15 seconds longer while
    a unit is between two states.
  - `POST /api/v1/import/cpanel/apply`: `steps[].state` (optional) and the list
    `left_out` are new; `imported` no longer names a part whose step carries a
    `state`. `status`, `code`, `not_imported` and every `detail` are unchanged.
  - `GET /api/v1/panel/update/check`: unchanged.
- **Not changed, and why.**
  - Other readings of a postconf value from a buffer that may hold both streams
    (`cmd/agent/mail_tls_rpc.go` `snapshotMailTLSState`,
    `cmd/agent/mail_tls_sync_commit.go`, `cmd/agent/mail_stack_rpc.go`
    `postconfExpandedContext`): seen in the source while this was corrected,
    not measured, not changed here. Whether their runners mix the two streams
    was not established.
  - Instance units behind another wrapper (`postgresql@<version>-<cluster>`)
    are judged by `verifyWrapperAction`, which already reads them until they
    settle; they are not among the units the note reads.
  - The sentences of an attempt that failed without a return or stopped before
    changing anything say "tried on {time}" with the same time, and stay.
  - The import page has no list of the parts that were left out, and a step's
    `detail` stays the server's English.
- **Schema or version transition.**
  - No database schema and no persisted state. `ServiceActionResult.Notice`
    gains one value, transferred by name; a Panel that does not know it gives
    no note for it, which is the answer it gave before. `steps[].state` and
    `left_out` are additive; a page that does not know `state` lists such a
    step as imported, as before.
- **Recovery behaviour.**
  - Nothing retries by itself. The wait for a unit is bounded and sends nothing
    to the unit; a Stop is never followed by `reset-failed`. A Stop whose
    master cannot be looked for and whose configuration Postfix refuses stays
    unknown and is not repeated.
- **Evidence.**
  - Component tests. Agent: `set4_corrections_test.go` (the bytes postconf
    printed, as `strace` recorded them, give the directory; the measured
    sequence on a host whose master lives 1009 ms after the stop and whose unit
    is `deactivating` until 1013 ms: the Stop is answered after the master has
    ended, with the note; a unit that settles later, one that ends cleanly, one
    that never settles within the bound (the note `unit_not_settled`, 29
    readings, nothing but readings after the stop), one that cannot be read; an
    answer of postconf that is not one path stays unknown; Debian's shape gives
    the note at the first reading with no wait). Panel:
    `set4_corrections_test.go` (the two notes, the import's three lists, the
    handler's steps), `set2_corrections_test.go`, `set3_corrections_test.go`.
    Screens: `web/tests/set4-corrections.test.mjs`,
    `set3-corrections.test.mjs`, and a real Chrome against the loopback mock
    (`web/tools/browser-inspect`, scenarios `stopnote`, `updaterolledback`,
    `importentries`, `importleftout`; desktop and phone, English and Turkish).
  - Native, before the correction: `set4b-20261009/diagnostic/` (the record
    above; its `run-a` stopped at a defect of the driver before the first Stop
    and holds only the readings before it).
  - Native, after the correction: `set4b-20261009/remeasure/`, the candidate
    (the working tree's corrections as one commit of a disposable clone, built
    as set4 built its own) installed fresh. Ubuntu 24.04: four Stops out of
    four answered `200` with the note (`unit_marked_failed_config`,
    `failed_unit` `postfix@-.service`, `result` `exit-code`); the unit was
    still `failed` afterwards and no `reset-failed` was sent; Start worked
    after main.cf was restored. The kernel trace of three of them shows three
    looks at the master where there had been one, the last after the master had
    ended (1013 to 1025 ms after the unit left `active`), and the reading of
    the units starting 145 to 513 ms after the unit had become `failed`. Debian
    13: four Stops out of four answered `200` with the note for
    `postfix.service`, as in set4; `systemctl stop postfix` took 1066 to 1083
    ms there and one look at the master followed. On both, an import with
    `do_dns: false` answered `imported: [domain, files, mail, forwarders,
    database:...]`, `left_out: [dns]`, `status: active`. The Windows host slept
    for 43 minutes during the Ubuntu cell, before the candidate was installed;
    the evidence README says what that does and does not affect. Not measured
    natively: the two new notes, the other three import states, the update
    card, any screen, Arch.
- **Open.**
  - Before the correction the master lookup was not measured on Debian 13, and
    no Stop was measured with a main.cf that makes postconf warn while `postfix
    check` accepts it (an unused parameter, for one): there the old lookup
    would have answered a Stop early as well, without a unit left `failed`.
  - The other readings of a postconf value named above are to be measured with
    a main.cf that makes postconf warn, and corrected if they take the warning
    into a value.
  - No guest held a unit between two states for the whole wait; the two new
    notes have no native record.

### A value read from postconf is one line: Postfix's own warning is never taken as a value, and a setting that cannot be read stops the change before it starts (invariants 2 and 4, 2026-10-09)

D-025 invariants 2 (unknown is not absent, empty or success) and 4 (a mutation
reads its pre-image and has a tested inverse); D-022, D-024. The path is the
secure-mail certificate path: the mail TLS change with its snapshot and
rollback (P0.4 area: snapshot and restore producers that compose) and the
read-back that gates a mail certificate publication, also on the native renewal
path (P0.5 area). No P0 item is closed or advanced. Source: the entry before
this one, which named these readings as seen in the source and not measured;
and one native reading of the real postconf (evidence
`deploy/e2e/release-recovery/evidence/set4c-20261009/`). Nothing here was
observed on an installed server. The defect is in the published alpha.81 as
well. 2026-10-09 is the calendar date.

- **Confirmed in the source at `1f182a483`.**
  - Every mail command of the Agent is run with both output streams in one
    buffer (`cmd/agent/mail_command.go`: `runMailTLSCommand`,
    `runMailTLSMutationCommand`, `CombinedOutput`).
  - *The snapshot.* `snapshotMailTLSState` (`cmd/agent/mail_tls_rpc.go`) read
    nine Postfix settings with `postconf -h <name>` and kept the trimmed buffer
    of each as the value. It is called at the start of `reconcileMailTLSHost`,
    before the first change, by both mail TLS entry points. On any failure
    after that, `rollback` restored the files and then ran `postconf -e
    <name>=<kept text>` for every setting.
  - *The read-back.* `verifyMailTLSConfiguration`
    (`cmd/agent/mail_tls_sync_commit.go`) read the same settings the same way
    and compared the trimmed buffer with the committed value for equality. It
    runs after a mail TLS change and before a mail certificate is published, on
    the native renewal path as well. A warning in the buffer therefore could
    not make a differing setting match; it made a matching one differ.
  - *The expanded reading.* `postconfExpandedContext`
    (`cmd/agent/mail_stack_rpc.go`) feeds only the alias database repair of the
    mail installation, which splits the text at commas and at the first colon
    and looks for the file.
- **Measured** (the real postconf, `postconf -c <private directory>`, exit
  status 0 in every reading; `reading/`, `reading-2/`).
  - A line with a comment after other text: the warning is written first, then
    the value. An unused parameter: the value first, then the warning. A
    setting that is not set: an empty line, then the warning. Started by its
    path the message begins `/usr/sbin/postconf: warning: `, by its name
    `postconf: warning: `. `postconf -d mail_version` printed no warning with
    either line.
  - What the old snapshot kept, handed to the rollback's own command on a
    private main.cf. A setting that is set (two lines): postconf exits 1 with
    "fatal: -e, -X, or -# accepts no multi-line input" and main.cf is
    unchanged, so that setting would not have been restored. A setting that is
    not set, with an unused parameter in main.cf: the kept text is the warning
    line alone, postconf exits 0, and main.cf gains `tls_server_sni_maps =
    /usr/sbin/postconf: warning: ...: unused parameter: campaign_note=raised
    for the campaign`. So the statement "a rollback writes the warning into
    main.cf" is confirmed for a setting that is not set and refuted for one
    that is set.
  - Not measured: a mail TLS change, a rollback or a certificate publication
    themselves with such a main.cf (they need a certificate); Postfix 3.8.6 of
    Ubuntu 24.04 for these settings (its warning for `queue_directory` is in
    set4b); what Postfix does with the line that was written.
- **What followed from it, before this change** (from the source and the
  readings together; none of it was run).
  - With an unused parameter in main.cf, which `postfix check` accepts: a mail
    TLS change applied its settings and was then not verified (every read-back
    differed), so it ended as changed and unverified; a mail certificate
    publication was paused each time with "current Postfix/Dovecot TLS settings
    could not be verified"; and a change that failed half-way rolled back to a
    main.cf with the warning line as the value of every setting that had not
    been set.
- **Changed.**
  - *One rule for a value read from postconf* (`cmd/agent/postconf_value.go`,
    `postconfOneValue`). A line that is postconf's own message (the name it was
    started under, `: `, then `warning`, `error`, `fatal` or `panic`) is not
    part of the answer. What remains must be exactly one line ended by its line
    break; that line is the value, and it may be empty. Anything else is
    unknown. The queue directory of the entry before this one follows the same
    function now.
  - *The snapshot takes values and refuses otherwise*
    (`snapshotPostfixTLSSettings`). A setting that cannot be read ends the
    operation there with `postconfUnreadError`: nothing has been changed, the
    outcome is "untouched", and the reason names the setting, the reading and
    the two commands the owner runs.
  - *A restore writes values only* (`restorePostfixTLSSettings`). Text that
    holds a line break or a message of postconf's is not handed to `postconf
    -e`; the setting is reported as not restored.
  - *The read-back compares the value* (`verifyMailTLSConfiguration`). A
    reading that is not one value is "not verified", which is neither a match
    nor a difference.
  - *The expanded reading returns the value or an error*
    (`postconfExpandedContext`).
  - *The streams are still read as one buffer.* The three runners and their
    test doubles share one signature that returns a single buffer for every
    mail command; reading the streams apart would have changed that seam for
    every caller. The rule sits at the reading instead, and the doubles of the
    affected tests now answer as postconf does (a line per value, an empty line
    for a setting that is not set).
- **Other places that read the output of postconf or doveconf.**
  - Fixed here: the three above and `postfixQueueDirectory`.
  - Not affected, standard output alone (`exec.Command(...).Output()`):
    `postconfValue`, `postconfExpanded` (`mail_stack_rpc.go`), the mail health
    reading (`mail_health_rpc.go`), the mail policy reading
    (`mail_policy_rpc.go`, which already requires a value line), `doveconf -h
    mail_plugins` (`mail_rpc.go`).
  - Not affected, the exit status alone is used and the output only as the text
    of a failure: every `doveconf -n` (`dovecot_dialect.go`,
    `mail_service_verify.go`, `mail_stack_rpc.go`, `mail_submission_rpc.go`,
    `mail_tls_rpc.go`, `main.go`), `postfix check`, `postfix status`, and the
    writes `postconf -e`, `-M`, `-P`.
  - Reads both streams, not changed: `postconf -d mail_version` in
    `internal/services/version_detector.go` (the version shown for the service;
    measured: no warning is printed with `-d` for the two lines; with another
    message the version would be shown as unknown, nothing is written from it),
    and `dovecot --version` (`dovecotIs24WithRunner`: the first field must be a
    version or the dialect is unknown and the operation stops; whether Dovecot
    can write to its error stream there was not measured).
  - No place in `cmd/agent` or `internal/` parses the output of `postconf -n`
    or `postconf -M`.
- **API changes (for the release notes).** None in shape. A mail TLS change and
  a mail certificate publication on a server whose main.cf makes postconf warn
  now run as on any other server. A new reason text exists for a setting that
  cannot be read (operation guidance, same date).
- **Schema or version transition.** None: no database schema, no persisted
  state, no RPC field. The snapshot lives in memory for one operation.
- **Recovery behaviour.** Before: with a warning from postconf, a rollback
  wrote the warning line as the value of each setting that had not been set and
  could not restore any setting that had been set, which it reported as
  "rollback incomplete" (outcome "ambiguous", which holds the ledger). After:
  the snapshot holds values, so the same rollback restores them; a setting that
  cannot be read stops the operation before the first change; a restore never
  writes text that was not read as a value. Nothing retries by itself, as
  before.
- **Evidence.**
  - Component tests only, with the measured bytes
    (`cmd/agent/set4c_postconf_value_test.go`): the rule on every measured
    shape and on shapes that are not one value; the snapshot keeps values with
    a warning before, after, or after an empty line; the operation stops at the
    snapshot with nothing but readings sent; the restore writes two values of
    four and never a warning line; the read-back verifies committed settings
    behind a warning, refuses a differing one although the warning holds the
    committed value, and says "not verified" for a reading that is not one
    value; the expanded reading; and the rule against the real postconf with a
    private configuration directory where a postconf exists (it ran on the
    development guest, Postfix 3.10.13).
  - Native: the two readings of `set4c-20261009/`. They are readings of
    postconf, not of the Agent.
- **Open.**
  - A mail TLS change that fails after its first change, and a mail certificate
    publication, on a guest whose main.cf makes postconf warn: the rollback
    restoring every setting and the publication going through have not been
    measured.
  - Postfix 3.8.6 (Ubuntu 24.04) for these settings, and Arch's Postfix.

### Publication of v0.1.0-alpha.82, the seventh native record and the header observed on real servers (P0.2 area; invariants 2 and 6; D-030; 2026-10-10)

D-025 invariants 2 (unknown is not absent, empty or success) and 6 (a screen
says what was verified); D-024; D-030. **No P0 item is closed or advanced.**
P0.1 to P0.5 stay partial and every open acceptance item stays open. This entry
records a publication and one measurement; it changes no code, schema or
recovery behaviour. 2026-10-10 is the clock date.

- **Publication.** v0.1.0-alpha.82 was published by the owner on 2026-10-10:
  pull request #205 merged into `main` as `2a0af8866` (squash), the annotated
  tag `v0.1.0-alpha.82` on that commit, the tag's CI run with 22 of 22 jobs
  successful and exactly six assets (generic archive and checksum, linux/amd64
  archive and checksum, signed manifest v2 and signature; platform archive
  SHA-256 `a37671064f2ea0b08fd5e0e25c14218bb8b005067855bf9c13af2fc653ffe4bc`,
  65,894,979 bytes, sequence 82), the portal published by the owner with
  `deploy/publish-download-portal.ps1`. The merge, the tag, the CI run and the
  asset sizes and digests were read from the repository host for this entry;
  the local verification of the six assets, the portal build and its
  rehearsal, the portal transaction (`committed`, one pass of 26 requests) and
  the read of the public site are reported by the owner and the release
  preparer and are not recorded in a file here. The "Publication record" of the
  [release notes](RELEASE-NOTES-v0.1.0-alpha.82.md) lists them. No assistant
  updated or touched an installed panel.
- **Installed panels (owner-reported).** The owner updated both installed
  servers (one Ubuntu 24.04, one Debian 13) from the panel's own update screen
  on 2026-10-10; both report v0.1.0-alpha.82. This is the owner's test, not
  acceptance evidence for any item here.
- **D-030 observed on real servers.** The `Strict-Transport-Security` header
  of each installed Panel, read from the outside before and after the update:
  `max-age=31536000; includeSubDomains` before, `max-age=31536000` after. Not
  read in a browser. It adds to the sixth run (lab guests) the observation on
  two installed servers; it does not close an item.
- **The seventh native record**
  (`deploy/e2e/release-recovery/evidence/set7-20261010/`; not committed, and
  its intake check not finished, when this was written; the verdicts are the
  record's own): a real Chrome against disposable Debian 13 guests on the
  published code. (1) alpha.82 interface, update started from the card:
  PASS, the Settings page stayed mounted and inert under the hold layer for
  about 8 to 10 s of a 24 s outage and continued where it was. (2) alpha.81
  interface: the page replaced by the full-screen licence page for about 78 s,
  reproducing the owner's screen of the earlier update. (3) tab hidden 631 s:
  PASS, no request while hidden, one quiet read on return. (4) hidden across a
  Panel restart: PASS, with the limit that the restart lasted under 0.5 s,
  shorter than the probes' intervals. (5) cold full page load of `/setup`, `/`
  and `/settings?section=updates`: **FAIL on all three**, the full-page
  "Checking panel access" screen of `RecoveryAccess` (an unconverted gate in
  the ratchet list) was painted before any session read answered, about 80 to
  100 ms on a fast link and about 1.7 s throttled to 2 Mbit/s and 300 ms; the
  rule that nothing is drawn until the quiet time (1.5 s) has passed or a read
  answered without confirming access is not met by that gate. Not measured:
  Ubuntu, a headful browser, a phone viewport, Turkish, the HTTP cache enabled,
  any installed server.
- **Open presentation items, P0.2-area work (access gates and truthful
  status), none fixed in v0.1.0-alpha.82.** Four owner observations from the
  installed servers after the update; the seventh record's `RecoveryAccess`
  finding is the same gate as the third observation, not a fifth item, and the
  fifth entry below is the standing list of unconverted files:
  1. The full-screen "License status could not be checked" page during a
     Panel restart after an update started from the alpha.81 interface
     (owner-reported on the Ubuntu server, not on the Debian server; the lab
     reproduced it with the alpha.81 interface only).
  2. On the Debian server's updates page, the card showed v0.1.0-alpha.82
     installed while a corner notice still said the update was being applied
     and updates were locked, at T+02:03: the update notice and the card
     disagree (owner-reported). This bears on invariant 6 and on the P0.2 rule
     that terminal results agree.
  3. The `RecoveryAccess` first-load screen: reported by the owner for
     `/setup`, measured for three routes in the seventh record (cell 5).
  4. The setup wizard page says "This operation stopped" and "A required check
     needs attention" while its last step reads "In progress", the reason
     being under collapsed sections: a stopped/in-progress contradiction, and
     D-024's reason-and-actor-first rule not met (owner-reported; the same in
     alpha.81).
  5. The 31 interface source files that still read the server the old way,
     among them the gates above, remain unconverted (the ratchet list).
  The wording is in [operation guidance](OPERATION-GUIDANCE.md), same date.
- **Schema or version transition.** None. **Recovery behaviour.** Unchanged.
- **Evidence.** The records named above; the CI run and release assets as read
  from the repository host. Nothing was observed on an installed server by an
  assistant.
- **Open.** All of the above. The cold page load is the only measured failure
  of this entry; no exit is claimed.

### First page load without an unanswered access page, and the hold layer names the cause it read (P0.2 area; invariants 2 and 6; 2026-10-10)

D-025 invariants 2 (unknown is not absent, failed or a license verdict) and 6
(readiness, progress and access stay independent; a screen says what was
verified); D-024. **No P0 item is closed or advanced**; P0.2 stays partial and
every open acceptance item stays open. Source state with component tests and
one browser run against the loopback mock: component-tested and mock browser;
not measured on a real system. It answers item 3 of the open presentation
items in the entry above and, in words only, item 1 (the alpha.81 interface
that replaced the page is not changed). 2026-10-10 is the clock date.

- **Finding (seventh native record, cell 5).** On a cold full load of `/setup`,
  `/` and `/settings?section=updates`, signed in and healthy, the full page
  "Checking panel access" was painted before any session read had answered, on
  18 of 18 loads. **Cause in the source** (at `a9c95d437`):
  `web/src/components/RecoveryAccess.tsx:118` (`waiting` for cause `checking`)
  drew `:121-128`, title, help, "Checking…" and "Reload CelikPanel", from its
  first render, with no quiet time. Two parents render it during a load:
  `web/src/App.tsx:510` (`<Suspense fallback={<StandaloneRecovery loading />}>`
  while the lazily loaded update provider arrives; `:495-497` maps that wait to
  `checking`, and to `checking` again once session and readiness were
  confirmed) and `App.tsx:471` (`AuthGate`, `if (!shown)` while its own session
  read is in flight). Each mounts its own session read, so each load reads
  `auth/me` and `panel/availability` twice, as the record saw.
- **Finding (cell 1).** During the update's planned restart the hold layer said
  "could not read the license result". **Cause:**
  `web/src/components/LicenseOnboarding.tsx:169` passed `cause="license"` to the
  hold for every failed access read, and `:179` did the same for the full page;
  `:57`/`:63` turned a dropped connection, a refusal from in front of the Panel
  and an unreadable license result into the same `failed`.
- **Change.** A new hook, `web/src/lib/quietRead.ts` (`QUIET_READ_MS = 1500`,
  equal to `ACCESS_HOLD_QUIET_MS`), keeps a first wait off the screen until the
  quiet time has passed; a component that starts waiting while another one's
  explained wait is on screen continues it. `RecoveryAccess` draws only the page
  background during a first wait (`checking`, and the new `loading` for a
  confirmed session whose interface is still on its way), then the explained
  wait with the reload after 30 s (**since the ninth record, 2026-10-10: "Check
  now" at 15 s and the reload at 30 s, both counted from the page load; see the
  entry of that date below**); every other cause renders as before, at once.
  `LicenseOnboarding` does the same for its first access read, and records the
  cause each read showed (`AccessReadCause`: no answer or a non-Panel refusal →
  `availability`; `PANEL_STARTING` → `starting`; an answer whose license result
  was unavailable, or a license refusal of a request → `license`; a success
  status whose body cannot be parsed is also `license`, the cause being set
  before the parse), passed to the hold and to the full page. `AccessHold`
  names an unanswered Panel (cause `availability` only) as an update's restart
  while this browser's update record is `active`
  (`savedUpdateUnfinished` in `web/src/lib/recoveryObservation.ts`, a
  presentation hint only). **Corrected at the second reading of this entry
  (2026-10-10):** the record had no age limit, so a record this browser never
  saw end kept the hint for any later outage; it now names the update only
  within 30 minutes of the update's start (`UPDATE_CAUSE_WINDOW_MS`, read from
  the record's `created_at`; no start time, an older or a future start leaves
  the generic "The Panel did not answer just now"), and the words say a
  possibility, not a verdict: "The Panel is not answering; an update may be
  restarting it" and "Whether the license is valid is not known until the
  Panel answers; nothing about it has been decided" (before: "... during an
  update" and "This is not a license problem", which declared a license
  verdict the read had not established, against invariant 2). The record's key
  is declared once (`UPDATE_MARKER_KEY`) and imported by the update tracker.
  The loading wait has its own half-minute sentence
  (`recovery.waitingProlongedLoading`). `RecoveryAccess` reads its two addresses through
  `readRemote`; it leaves the remote-state ratchet list (31 to 30 files;
  `valueFromFailure` 1, `swallowedFailure` 1, `rawRead` 2 removed).
- **Schema or version transition.** None: no API, stored record or access rule
  changed. **Recovery behaviour.** Unchanged: the recovery page for a Panel
  that is down or starting, during the interface load or after it failed, is
  drawn as soon as its read answers; the quiet time applies only while no read
  has answered.
- **Evidence.** `web/tests/recovery-access-runtime.test.mjs`,
  `web/tests/access-hold-runtime.test.mjs` (component level, see the operation
  guidance entry of the same date). Browser run on the loopback mock
  (`web/tools/browser-inspect`, `coldload`, `coldslow`; throttled Chrome): the
  published code painted the gate for about 1.4 s on all three routes (the
  console output of that run is not kept in the repository; the seventh record
  measured about 1.7 s on a real Panel under the same throttle); the change
  drew no sentence before the page on any of them in the mock. The second
  reading: the same tests with the 30-minute window (a stale and an undated
  record, the window's limits, the single key) and a mock browser run
  (`waitcopy`: the hold with a 5-minute-old and a 31-minute-old record, the
  loading wait after half a minute; English and Turkish; screenshots looked
  at). Component-tested and mock browser; not measured on a real system.
- **Ninth native record (2026-10-10) and the 15 s correction.** The record
  (`deploy/e2e/release-recovery/evidence/set9-20261010/`, cell 2; real Chrome,
  real Panel on a guest, interface from `7c3a05809`) measured the cold load on
  a real system: it passes (quiet surface, then the explained wait at 1.57-1.62
  s after it, on three routes, EN and TR). With every session read held 35 s
  it found an older path: **cause in the source** (at `e1d14eb83`)
  `web/src/auth/usePanelSession.ts:35` aborted the read after 15000 ms and
  `:44`/`:51` set `auth_unavailable`, which `web/src/App.tsx:471-472` (and
  `:498` for the recovery route) passed to `RecoveryAccess` as the known
  negative `auth` (title "Your session could not be checked", "Reload
  CelikPanel" at once); each automatic re-read then drew
  `RecoveryAccess.tsx:174-175` (`checking && !user`: `recovery.checkingHelp`).
  The read's own limit thus turned an unknown into a reported failure (against
  invariant 2). **Change:** the hook records whether any read of the access
  check has answered (`answered`, reset by a sign-in) and what an answered
  failure said (`AccessReadFailure`: `network`, `status` with the HTTP status,
  `invalid`; `api.me` now throws `ApiResponseError` so the status is kept).
  Until a read has answered, a read that reaches its limit is `unanswered`, and
  both parents keep the wait (`cause` `checking`); the hold over mounted pages
  keeps its own cause. `RecoveryAccess` draws the wait in stages from
  `useAccessWaitStage` (`web/src/lib/quietRead.ts`): "Check now" at 15 s, the
  half-minute sentence and the reload at 30 s, counted from navigation start
  for the page's first wait (from the first read after a sign-in otherwise),
  never restarted by a re-read; only a check the owner asked for is drawn as
  busy, and it joins a read in flight instead of starting a second one. An
  answered failure is shown at once with its cause. **Schema or version
  transition:** none. **Recovery behaviour:** unchanged reads, limits and
  intervals. **Evidence:** `web/tests/recovery-access-runtime.test.mjs` (the
  stages, the re-read, the answered failures), `web/tests/access-hold-runtime.test.mjs`;
  mock browser `coldslow35` (35 s hold, EN and TR, screenshots at 1.6, 15.2,
  25.2 and 31 s looked at). The 15 s/30 s path is component-tested and mock
  browser; not re-measured on a real system. **Observation (not changed):**
  the recovery service worker was not registered in the signed-in
  browser contexts of the record (cell 4c, and set7), so a stopped Panel showed
  Chrome's own error page; the three no-session loads of cell 4a (a new
  context) were controlled by one (`sw_controlled: true`). **Cause narrowed
  in the eleventh record (set11 cell E, 2026-10-11); the mechanism is
  inferred:** the lab browser's on-disk Chrome profile at a long Windows path,
  not the product — the worker's registration failed opening CacheStorage
  (`installing → redundant`), while a profile at a short path, on a different
  guest, registered it and showed the product's offline page with the Panel
  stopped. That is not a controlled comparison (a different guest and browser
  process). That the path length is the mechanism is inferred, not read from a
  Chrome line naming the path, and the record gives no character counts. Since
  the commit of 2026-10-11 the live browser tools create short profiles and
  refuse a path over 120 characters (`web/tools/browser-inspect/profile-dir.mjs`).
- **Unknown after an earlier answer stays unknown (invariant 2; second round,
  2026-10-10; was open).** Before, once any read had answered, a later read
  that reached its own 15 s limit was drawn as the known negative with the
  cause last read. **Change:** a limit hit is always unknown. `usePanelSession`
  records it (`limitHit`, only where the read's own timer aborted it with its
  generation current; cleared by any answer and by a sign-in); `unanswered`
  holds for it whether or not an earlier read answered, so both parents keep
  `checking`; the wait is counted from when that read began
  (`beginAccessWaitAt`), so "Check now" is offered at once and the reload 15 s
  later, re-reads restart nothing, and a page that was showing an answer is not
  blanked for the quiet time (`afterAnswer`). An earlier answered failure is
  named only as "Last known, before this wait: …" (`recovery.lastKnown`), never
  as the verdict. **Schema or version transition:** none. **Recovery
  behaviour:** reads, limits and intervals unchanged; the hold over mounted
  pages unchanged. **Evidence:** `web/tests/recovery-access-runtime.test.mjs`
  (an answer, then a limit hit; a failure, then a limit hit; the next answer
  drawn at once), mock browser `a83session` (desktop and phone, EN and TR,
  samples at 4, 26.5 and 41 s, screenshots looked at). Component-tested and
  mock browser; not measured on a real system.
- **Open.** The real-system re-measurement of the 15 s/30 s path on a guest
  (the cold load itself was measured by the ninth record) and any installed
  server; a load with the HTTP cache enabled; the hold layer's words during a
  real update; the two session reads per load (not changed here); the
  recovery service worker with a certificate the browser trusts without a pin
  (why it was not registered in the signed-in lab contexts is narrowed, not
  established: the lab browser's on-disk profile at a long path, set11 cell E;
  the mechanism is inferred); the remaining
  30 files of the ratchet list.

### The setup page's final check and the update notice: a stopped run is not in progress, a running update on the installed target is "being verified" (P0.2 area; invariants 2 and 6; D-024; 2026-10-10)

D-025 invariants 2 (unknown is not absent, empty or success) and 6 (a screen
says what was verified); D-024; P0.2 area (truthful status: the update notice
and the update card agree). **No P0 item is closed or advanced**; every
acceptance item stays open. Component-tested and mock browser; not measured on
a real system. It answers items 2 and 4 of the open presentation items in the
seventh-record entry two entries above; items 1, 3 and 5 are not touched by
this entry (the entry directly above addresses 3, and the words of 1).
2026-10-10 is the clock date.

- **Causes, read from the code.** Item 4: a run whose plan is reopened while
  its final check waits is recorded `failed`, code `server_setup_plan_revised`,
  phase `verification` (`cmd/panel/server_setup_revise.go`); the page shows the
  latest run when it holds no marker and drew it as a failure with the generic
  sentence, while the step list called the final step in progress for that
  phase. Item 2: the Agent's update record stays `running` after the new Panel
  has started, until the updater exits and its final proof passes
  (`cmd/agent/system_update_worker_linux.go`); the notice said "being applied"
  for every running read and as its placeholder before any read, while the card
  read the version the answering Panel runs. Neither cause was read on the
  owner's servers.
- **Changed.** Setup: the mail identity check carries an additive typed
  `reason` and `vars` (`setupMailIdentityCheck`, `server_setup_readiness.go`);
  the page says a reopened plan as such, puts the open checks and their help
  above the step list unfolded, and names each step's state (waiting for you,
  waiting for requirements, could not be checked, failed, stopped, not
  started). Update: `GET /api/v1/panel/update/status` (and the abandon answer)
  carries an additive `phase: "verifying"` when the record is running and the
  Panel answering has the same version and commit as the update's target
  (`panelUpdateStatusPhase`; the archive digest and sequence are not
  compared; the abandon answer is covered by the test since the second
  reading); the
  notice and the card say "installed, being verified" then, "could not be read"
  with the read's reason when a read fails, and "reading" before the first
  read; a finished record leaves no notice (unchanged). The update dialog's
  time line is local time with its zone, not labelled "UTC".
- **Schema or version transition.** None stored: two additive JSON fields on a
  setup check (persisted inside the execution record, absent in older records,
  which keep their generic sentence) and one on the update status answer
  (ignored by an older interface). **Recovery behaviour.** Unchanged; nothing
  starts, retries or reverts differently. The setup flow, routing and
  prerequisites (D-021) are unchanged.
- **Evidence.** `cmd/panel/known_state_gates_test.go` (typed reasons; the phase
  for an old and a target Panel, each status); `go test ./cmd/panel/...` ok,
  `go vet` and `gofmt` clean, in the WSL Debian development guest.
  `web/tests/setup-final-check-mounted.test.mjs` (stopped by reopening, waiting
  for the owner, unmet prerequisite, unknown, failed; EN and TR; the reason
  above the list and unfolded) and `web/tests/update-tracking-mounted.test.mjs`
  (verifying, unknown, finished, reading; the time label). A real Chrome against
  the loopback mock, scenarios `finalcheck` and `updatephase`, desktop and
  phone, English and Turkish: screenshots looked at.
- **Open.** Not measured on a real system: a server whose reverse DNS is wrong
  (the typed reason was never read from a real Agent), the owner's own setup
  record, the verifying window of a real update, an installed server. On a
  phone the corner notice covers the card's status line in the mock
  (unchanged). **Gap in the typed reason, closed in the code at the second
  reading (2026-10-10):** a failed reverse-DNS lookup in the Agent was reported
  as no name and no error (`cmd/agent/mail_health_rpc.go:42-46`,
  `mail_health_dns.go:75-79` at `7c3a05809`), so the page said no reverse DNS
  name was found where the result was unknown (invariant 2). Now the Agent's
  health answer carries, additively, `reverse_dns_lookup` (`looked_up` or
  `failed`) and `reverse_dns_lookup_error` (`timeout`, `no_resolver`,
  `refused`, `other`); NXDOMAIN counts as an answer (a verified absence), not a
  failure; a failed lookup makes the check `unknown`
  (`mail_identity_unavailable`) with reason `reverse_dns_unknown` (`ip`,
  `error`), shown as "The reverse DNS of {ip} could not be looked up just now;
  this does not show whether it is set. Check requirements again." with the
  step state "Could not be checked". A verified owner action earlier in the
  order (canonical name, public address, mail name) still comes first. A plan
  whose mail host name is not canonical now has the reason
  `mail_name_not_canonical` (`name`). The sentence for an empty PTR from an
  older Agent, which sends no lookup field, no longer claims "was found" but
  "could be confirmed". A forward-lookup failure after a matching PTR is
  reported as the same unknown; the two lookups are not told apart.
  Schema: additive JSON fields on the Agent's health answer and on the setup
  check; nothing stored changes. Evidence: `cmd/agent/mail_health_dns_test.go`
  (NXDOMAIN for the PTR and for the address, REFUSED, SERVFAIL, a closed port, a
  silent resolver, no resolver, a name that cannot be looked up),
  `cmd/panel/known_state_gates_test.go` (the four reasons with and without a
  lookup outcome, the unknown with each error class, the non-canonical name, the
  abandon answer's phase), the mounted test and a mock browser run (`finalcheck`
  90e-90g). Component-tested and mock browser; not measured on a real system:
  no real Agent whose resolvers fail was read. The notice is drawn by the interface the tab loaded, so
  an update started from a tab on the previous release ignores `phase`. Items
  1 and 5 of the seventh-record entry stay open; item 3 is addressed in source
  by the entry above, not measured.

### A site configuration file the owner changed is kept and named, never overwritten by a render (invariants 1, 2, 4 and 6; D-031; 2026-10-10)

D-025 invariants 1 (the agent detects owner changes and does not replace them
with a cached preferred configuration), 2 (unknown, absent and failed are
different; one durable record per artifact with its version rules), 4 (a
mutation reads its pre-image, keeps it and restores it exactly; metadata is part
of the pre-image) and 6 (the screen renders the state the server read); D-022,
D-024, D-029 (the three choices are guarded routes). **No P0 item is closed or
advanced**; P0.4/P0.5 stay open. Implemented in source with component tests; the
native cells (audit §9) come after. 2026-10-10 is the clock date.

- **Before (measured, set8, published alpha.82, Debian 13 / Ubuntu 24.04 /
  Arch).** Every start, restart and General save rendered every hosted vhost
  from the database and wrote it over the file on disk: owner edits,
  replacements and includes silently gone; a removed vhost recreated; unchanged
  files rewritten (new inode) and nginx reloaded at every start; a save wrote no
  journal line; the creation render (`server_name X;`) differed from the start
  render (`server_name X www.X;`); an immutable file failed the whole start
  batch and its enabled link was deleted by the failed rollback; the Panel wrote
  `root:celikpanel 0644` over an owner's `root:root` file.
- **Changed.**
  - *File format v2.* Every vhost the Panel writes starts with
    `# celikpanel-render v2 sha256=<64 hex of every byte after this line>`
    (`internal/services/managed_vhost.go`, `SealManagedText`). The header is the
    authority for "is this still CelikPanel's text": it travels with the file,
    survives a database restore, and needs no Panel to read. The template's
    "do not edit" line is replaced by the owner include point and a sentence
    saying that an edit is kept.
  - *Classifier in the Agent* (`inspectSiteFile`): absent, managed and unchanged
    (header digest equals body digest, or a headerless file byte-equal to a
    frozen earlier render), owner-edited (header, digest differs), foreign (no
    header, the ledger has a recorded digest), unreadable (symlink, not regular,
    permission, larger than 4 MiB, read failed; never followed), unknown origin
    (no header, no record, matches no frozen render). It runs under the global
    nginx mutation lock before every render; the path is lstat'ed first, a link
    or non-regular file is never followed, and the opened file must be the same
    file. A headerless file byte-equal to a frozen render is reported as managed
    and unchanged with `adopted_from`; it is rewritten with the header by the
    first render that sees it. A first line that ends in CR (CRLF editors) is
    still read as the header, so that edit is owner-edited, not foreign.
  - *Render rule* (`ApplyManagedVhosts`): a managed-unchanged file is replaced
    only when the text differs (identical bytes: no write, no `nginx -t`, no
    reload); an absent file is written only at creation and on "recreate" (never
    at start, never by a setting); every other file is kept and the Panel's text
    is held in `<file>.celikpanel-pending` (not `.conf`, read by no include).
    Writes keep the previous file's mode, owner and group, go through a
    temporary file and one rename, and re-check that the file still is the one
    classified (`changed_since_shown` otherwise). A rename that fails (EPERM on
    an immutable file) leaves the file and its enabled link untouched and is
    that site's typed refusal (`write_refused`, with the system error name,
    `EPERM`); the other sites are written, tested once and reloaded once. Such a
    file read fine and was not replaced: the domain's page, its list row and
    badge answer it `unwritable` (not `unreadable`) while the file on disk is
    the one the refusal was recorded on; the ledger keeps migration 044's state
    set and stores `unreadable` + `write_refused`. The page names the system
    error and what refuses the replacement now, measured read-only by the Agent
    (immutable or append-only attribute of the file or its directory, a
    read-only file system), shows the text CelikPanel wanted to write and offers
    "check again", a read (tenth native record correction, 2026-10-11:
    component-tested; not measured; the record measured the page answering
    `managed_unchanged` with no reason). "Check again" (the page's read)
    records what it found on a refused replacement's row, so the Domains row
    agrees: still protected, only the time; no protection on the same bytes,
    CelikPanel's text is stored `managed_unchanged` with the reason
    `protection_removed` and the page offers "Write CelikPanel’s text now"
    (`POST …/site-config/apply`, request identity, the render of a settings
    change for that site only, no dated copy because nothing of the owner's is
    in the file; the next start or saved change writes it too), the owner's
    file is stored as what it is; other bytes, the file as it is now, never a
    write. A refused "take" on the owner's file: one precedence for the page,
    the row and the badge (unreadable > unwritable > missing > owner-edited /
    foreign / unknown origin > managed_unchanged; `services.SiteFileShownState`)
    makes all three `unwritable`, the page names both facts (`file_state`) and
    keeps the three choices; "take" is answered `409 SITE_CONFIG_UNWRITABLE`
    before any write while the Agent measures a protection (2026-10-11 second
    correction: component-tested and mock browser; not measured on a real
    system; schema: none, `protection_removed` is a `state_reason` value).
    A new or recreated file is
    `root:celikpanel 0644` (measured in the tenth native record). An enabled entry is created only when absent
    at creation/recreate and is never replaced. When `nginx -t` refuses or the
    reload fails, every file written in that call (and a link it made) is put
    back byte-exact with its mode and owner; the dated copy of "take" stays. A
    kept file's pending text is removed once the file is CelikPanel's text again.
  - *Typed answers, additive.* `ApplyVhostRequest` gains `FileTrigger`,
    `RecordedSHA256`, `ExpectedFileSHA256`, `ExpectedRenderSHA256`;
    `ApplyVhostResponse.File`, `ApplyVhostsResponse.Items/Counts`,
    `CreateSiteRequest.ServerNames`, `CreateSiteResponse.SiteFile`, the error
    code `site_config_exists`, and the RPC `Agent.InspectSiteFile` (read-only
    unless the request sets `probe_validation`, below)
    (`internal/transport/site_files.go`). A Panel that receives no `File`/`Items`
    (an Agent that predates them) records the state `unknown` with reason
    `agent_does_not_report` and never reads it as unchanged; a missing
    `InspectSiteFile` method is shown as "not known".
  - *Per-site isolation at start* (`cmd/panel/cert_startup_reconcile.go`): a
    site whose render input cannot be prepared is that site's failure, the
    others are sent; a pending certificate activation whose file was not
    written stays pending, the others complete. The start line counts written,
    unchanged, kept (owner-edited, foreign, unknown origin), unreadable or
    unwritable, missing, failed and adopted; every single-site render logs one
    line naming the site and the outcome (the save path included) when the
    Agent answered; a render the Agent never answered logs the error only.
  - *Creation equals start.* The orchestrator sends the Panel's own managed host
    names (`managedSiteHostnames`) with `CreateSite`; the creation vhost is the
    start render byte for byte (`TestCreationRenderIsTheStartRender`). A file at
    a new site's path that is not CelikPanel's unchanged text is kept and the
    site is refused (`SITE_CONFIG_EXISTS`); the Panel removes only the records,
    never asks the Agent to delete that file.
  - *Owner include point.* `include /etc/nginx/celikpanel-sites.d/<domain>/*.conf;`
    in every server block except the validation-only block of mail names and
    the plain-HTTP block that only redirects to HTTPS (a forwarding site's
    redirect blocks carry it); the directory is
    created (0755) when the vhost is written and nothing in it is ever written,
    changed or removed by the Panel (site deletion included). The tenth native
    record measured `root:celikpanel 0750` (the Agent's `UMask=0027`); since
    2026-10-11 the mode is set to 0755 explicitly after creation, for it, for
    CelikPanel's own include directory and for a parent CelikPanel creates
    (component-tested; not measured). The group does not decide who reads it:
    nginx's master process reads its configuration as root. A directory that is
    already there keeps its mode. A deleted site's
    vhost that is not CelikPanel's unchanged text is kept as a dated copy before
    removal.
  - *CelikPanel's own include point and certificates on a kept file (step 1b,
    2026-10-10; second round the same day).* Every server block also holds
    `include /etc/nginx/celikpanel-managed.d/<domain>/*.conf;`; the ACME HTTP-01
    location is written there (`acme-http-01.conf`, same header, classified
    like the vhost: an owner's change to it is kept) instead of into the vhost,
    written with the vhost and removed with the site
    (`internal/services/managed_vhost.go`, `ApplyManagedVhosts`: put back
    with the vhosts when nginx refuses). Whether a kept file lets the
    validation run is **measured** (invariant 2): only when an operation asks
    for it (`ApplyVhostRequest.ProbeValidation`: issuance, renewal, the
    alias-certificate path, and the site-config read while the ledger reason
    is `certificate_validation`), the Agent publishes CelikPanel's challenge
    file if absent (one `nginx -t` and reload, put back on refusal), writes a
    probe file with a random name and body into
    `<challenge root>/.well-known/acme-challenge/` (served per request, no
    reload), asks nginx on port 80 for it under every validation name as the
    Host, at the addresses the kept file's port-80 blocks of that name listen
    on (127.0.0.1 for a wildcard or a name no such block carries; since
    2026-10-11, `managed_vhost_listen.go`; a redirect followed only to the
    same name), and removes it
    (`internal/services/managed_vhost_probe.go`). `validation`: `ready` (every
    name served the body), `include_missing` (a site name not served),
    `names_missing` (a validation-only name not served), `challenge_kept`,
    `challenge_failed`, or `unknown` (no answer on port 80 for a name, even when
    an earlier name was not served; the challenge directory missing; or the
    probe file could not be created; never "not ready"), with the first name and
    nginx's HTTP status. Issuance (`cmd/panel/domain_ssl_handlers.go`,
    `prepareCertificateValidation`) on a ready kept file requests the
    certificate without touching the file; the final render is kept, so the
    certificate is activated in the ledger and held in CelikPanel's pending
    text, the ledger reason is `certificate`, the renewal status
    `waiting_for_owner` and the answer `200
    {"status":"waiting_for_owner","expires_at":…,"pending_reason":"certificate"}`;
    the site is not disabled and the file's certificate keeps being served (a
    site that had none stays without TLS); mail TLS follows the new certificate
    at once. A kept file that is not ready is refused before any request: `409
    SITE_CONFIG_OWNER_EDITED`, `reason` `certificate_validation`, `detail` the
    validation state, `vars.include`, `vars.name`, `vars.status`; ledger reason
    `certificate_validation`. Unknown: `503 CERTIFICATE_VALIDATION_UNKNOWN`, no
    ledger reason. Renewal (`cmd/panel/cert_renewal.go`) follows the same
    paths; a renewal the file stops is `waiting_for_owner`, not `failed`, before
    any request; one whose probe got no answer records nothing; only the
    schedule tries again (`runDueCertRenewals`: every 12 hours and at start,
    Let's Encrypt with automatic renewal, expiring within 30 days; a first
    issuance and a certificate renewed on a ready kept file are not retried,
    and the page's schedule sentence now says so). The certificate reasons live
    in `state_reason` and survive later renders while the file stays kept
    (`RecordSiteFileResult`). The `certificate` reason ends when CelikPanel's
    text is in place or a kept file names the active certificate
    (`observeSiteFileCertificate`), which also ends `waiting_for_owner`. The
    `certificate_validation` reason ends with CelikPanel's text, at the next
    certificate operation whose probe is ready, and at the site-config read
    whose probe is ready (`endCertificateValidationReason`: one conditional
    UPDATE, the renewal's `waiting_for_owner` released, `resolved_reason` in
    the answer; the page says the certificate can be requested again and
    re-reads the domains list, so the notice, the badge and the dashboard entry
    go). A missing or unreadable file still writes no reason, so restoring it
    does not end a `waiting_for_owner` set by a renewal until the next renewal
    completes (open). The dashboard lists each waiting certificate first and
    whatever its days, ordered by the certificate in use (expired first, then
    fewest days), an expired one worded "expired {days} days ago". The
    alias-certificate path (`cmd/panel/alias_certificates.go`,
    `issueAliasCertificateSnapshot`, `activateAliasCertificateVhost`) takes the
    same two paths (no restore render of a kept file; typed refusal; a ready
    kept file waits for the owner). The SSL answer names the cause
    (`waiting_for_owner_reason`: `certificate` or `certificate_validation`) and
    the tab says it; every customer-reachable sentence (SSL tab, refusals)
    names the server administrator as the actor, the Configuration file page
    staying administrator-only. The certificate tier (`web/src/lib/sslTier.ts`)
    puts `invalid`, `untrusted` and `expired` before `waitingForOwner`, which
    comes before a trust that could not be checked. Component-tested and mock
    browser; the probe has not asked a real nginx; not measured on a real
    system.
  - *The owner's choices* (`cmd/panel/site_config.go`): `GET
    /api/v1/domains/{id}/site-config` (read-only, except that while the ledger
    reason is `certificate_validation` it runs the probe: a probe file in the
    challenge root, CelikPanel's challenge file and one nginx check and reload
    when that file is absent or out of date, and a measured `ready` ends the
    reason; it returns the Agent's classification and a
    unified diff computed on the server, ≤ 4000 lines per side and 64 KiB;
    a line matching `authorization|password|passwd|secret|token|api[_-]?key|
    private[_-]?key|cookie` (case-insensitive) keeps its directive and its value
    is hidden, a comment line is replaced; other credentials are not
    recognised); `POST …/keep` (records `keep_mine` with the
    file digest; the file's bytes, header included, are not touched — rewriting
    the header would make the next render replace the owner's text); `POST
    …/take` (bound to the file and text digests shown; a dated
    `.celikpanel-backup-<UTC>` copy with the owner's bytes, mode and owner, then
    the Panel's text, `nginx -t`, reload, put back on refusal); `POST
    …/recreate` (absent only). Administrator only; the three POSTs are guarded
    routes of D-029 (`X-CelikPanel-Request-Id`, replay answered, never re-run).
- **Schema or version transition.** Migration 44 (`044_managed_site_files.sql`)
  creates `managed_site_files` and its domain index through the ordinary ledger;
  no existing table changes; the migration writes no row and touches no file.
  Rows are created by the first start that classifies the files. An older Panel
  (alpha.82, schema 43) refuses a ledger with entry 44
  (`TestOlderReleaseRefusesALedgerWithTheManagedSiteFilesEntry`); rollback is the
  pre-update snapshot restore, as for every migration (there is no down
  migration). File format: vhosts move
  from the unversioned "Generated by CelikPanel" header to `celikpanel-render
  v2`; readers: this release reads both (an old file through the frozen
  templates); an older release does not read the header at all, it overwrites
  the file (below). Version skew: the build match (`ExpectedBuildCommit`) keeps
  an Agent of another release from answering the Panel's renders; the start
  refuses the batch; an Agent that answers without a per-file result, or lacks
  `Agent.InspectSiteFile`, is recorded and shown as `unknown`
  (`agent_does_not_report`). The harness
  pins schema 44 beside 38, 42 and 43 (`deploy/e2e/release-recovery/
  populated_database.py`: ledger `55efb384c7d1…`, schema `afcb7db4bf3b…`,
  computed the way its offline tests build input, which reproduces the 38/42/43
  pins; 67 tables; `guest_populated_baseline.py --expected-version` accepts 44;
  `database_exchange_rows.py` requires `managed_site_files` empty after a
  migration-only exchange).
- **Migration first state (pre-D-031 files).** Not done by the SQL of migration
  44 (it writes no row and touches no file) but by the first render that sees a
  headerless file, normally the first start after the update. The frozen templates of
  v0.1.0-alpha.81 (commit `a0beb7263`) and v0.1.0-alpha.82 (commit `2a0af8866`)
  are embedded (`internal/services/templates/nginx/legacy/`, SHA-256 pinned by
  `TestLegacyVhostTemplatesAreTheFrozenReleaseTexts`). A headerless file is
  compared byte for byte with four texts rendered from the same validated data
  the Panel sends now: each release's start/save text and each release's
  creation text (domain alone as `server_name`, no alias, no validation name, no
  certificate, no redirection, same project type, document root and PHP
  socket). Equal → adopted: rendered again as this release's text with the
  header — not the old bytes plus a header; the owner's additions could not have
  been in it, because it was byte-equal to CelikPanel's own text (measured in the
  tenth native record) — `adopted_from` recorded, `v0.1.0-alpha.8x` or
  `v0.1.0-alpha.8x (creation)`, the newest release whose text matches
  (alpha.82 when both match; measured), kept in the ledger for good;
  otherwise → unknown origin, never written. No normalisation "modulo" inputs is
  done on purpose: a file whose certificate path, aliases, PHP version or
  validation names changed after the earlier release's last render, or that was
  created with a temporary name, is unknown origin — a false positive on the safe
  side that the owner resolves with "take CelikPanel's"; normalising those lines
  could adopt an owner's edit of exactly them. The step is resumable (each start
  re-classifies; adopted files are managed afterwards) and writes no file whose
  verdict is not adopt. First state: the start line "N adopted, M left alone
  because they differ from every known CelikPanel text" and the Domains list
  line.
- **Recovery behaviour.** Before: the Panel's start was a silent repair that
  replaced the owner's files. After: the start repairs only CelikPanel's own
  unchanged files; the owner's files are evidence and are kept; the owner
  decides; nothing retries by itself. **A return to an older release loses the
  protection** (it overwrites every vhost at its start, as before); after
  returning forward the older release's text is recognised and adopted. The
  release notes must say so. Measured since: the tenth native record's return
  cell measured alpha.81's start rewriting every vhost, and the eleventh
  record's start-check cell (set11 F) measured it again; that cell's
  candidate fails its start check before it starts, so in that path no file
  ever gets a header. An automatic return runs only on a failed candidate
  start or start check, never after a successful candidate start, so what the
  older release does with a headed file arises only through a manual
  downgrade, which is out of scope (whether a candidate start can fail after
  its vhost reconcile has written headers was not measured; the older start
  would rewrite those files as it rewrites every vhost). What the old start
  does to a headed file (read in
  `cmd/panel/cert_startup_reconcile.go` and `NginxGenerator.ApplyVhosts` of
  `2a0af8866`, the same path in `a0beb7263`; not run): it renders every hosted
  site from the database and writes it unconditionally, so the header line, an
  owner's edit and the `include …/celikpanel-sites.d/<domain>/*.conf` line are
  gone from the file; the owner's `.conf` files, the dated copies, the pending
  files and the include directories stay on disk but nginx stops reading the
  owner's additions until the Panel of this release has run again (and its
  ledger, if the snapshot restore lost it, is rebuilt from the files). Native
  services keep running without the Panel: the header is an nginx comment and
  the include directory is ordinary nginx. **Nothing in this entry was
  measured on a real system.**
- **Evidence (component tests, no native run).** Services (14):
  `TestManagedHeaderSealsTheBodyDigest`, `TestClassifierStates`,
  `TestLegacyVhostTemplatesAreTheFrozenReleaseTexts`,
  `TestLegacyRendersOfferCreationAndStartTexts`,
  `TestStartWithEveryFileUnchangedWritesNothingAndDoesNotReload`,
  `TestRenderRulePerState`, `TestLegacyFileIsAdoptedAndUnknownOriginIsNeverWritten`,
  `TestTakeCelikPanelsKeepsADatedCopyAndPreservesModeAndOwner` (group preserved,
  as root), `TestRecreateWritesAMissingFileOnlyWhenAsked`,
  `TestAnUnwritableFileIsKeptAndDoesNotStopTheOtherSites` (EPERM on rename),
  `TestNginxRefusalPutsBackEveryWrittenFileExactlyAndLeavesKeptFiles`,
  `TestRemovingASiteKeepsACopyOfAnEditedVhostAndTheOwnerDirectory`,
  `TestInspectionDiffIsBoundedAndHidesCredentials`, `TestUnifiedDiffHunks`; each
  table carries the Debian 13, Ubuntu 24.04 and Arch PHP-FPM socket layouts.
  Agent (6 + the build-gate matrix): `TestApplyVhostsIsolatesOneSitesRefusedInput`,
  `TestSiteFileCountsNameEveryOutcome`, `TestApplyVhostReturnsTheTypedKeptFile`,
  `TestCreationRenderIsTheStartRender`, `TestCreateSiteKeepsAnExistingOwnerFileAndRefuses`,
  `TestCreateSiteNginxRefusalKeepsItsTypedAnswer`. Panel (7):
  `TestStartupRecordsEverySiteAndCountsThem`, `TestStartupWithAnOlderAgentRecordsUnknownState`,
  `TestASettingsRenderOnAKeptFileIsATypedRefusal`,
  `TestASingleRenderFromAnOlderAgentIsUnknownNotUnchanged`,
  `TestSiteConfigReadAndTheOwnersChoices`, `TestSiteConfigReadFromAnOlderAgentIsUnknown`,
  `TestSiteConfigRoutesAreGuardedAndAdministratorOnly`. Orchestrator (2):
  `TestCreateSiteSendsThePanelsHostNamesAndRecordsTheLedgerRow`,
  `TestCreateSiteWithAKeptOwnerFileRemovesOnlyTheRecords`. Migration (3):
  `TestManagedSiteFilesMigrationContracts`,
  `TestManagedSiteFilesMigrationAppliesToASchema43Database`,
  `TestOlderReleaseRefusesALedgerWithTheManagedSiteFilesEntry`. Web:
  `web/tests/site-config-mounted.test.mjs` (14). Harness:
  `test_populated_database.py` and `test_database_exchange_rows.py` (schema 44).
  Browser: real Chrome against the loopback mock, scenario `siteconfig`, desktop
  and phone, English and Turkish, light and dark; screenshots looked at.
- **Open / not measured.** Every native cell of the audit's §9 on Debian 13,
  Ubuntu 24.04 and Arch (owner edit kept at start and at every render path,
  immutable file, update/return/forward, database restore from before the
  header, keep-mine then certificate issuance, take with its backup, include
  directory through renewals and switches, removed file not recreated). The
  second step (PHP-FPM pool, application unit) was not implemented when this
  paragraph was written; it is superseded by the second-step entry below
  (2026-10-11: in source, component-tested, not measured), so a pool save and
  a PHP switch no longer rewrite a pool the owner changed. `nginx -t` still judges the
  whole configuration: an owner's broken file elsewhere fails every render
  batch (its files are put back), as before. The Panel's own ACME vhost, the
  webmail and database-tools vhosts are not covered. A temporary name
  (`<domain with dashes>.celik.panel`, from `CreateSiteRequest.UseTemporary`;
  no Panel route or screen sets it) is no longer written into a new site's
  vhost when the Panel sends its host names (`SetSiteServerNames`, always set
  in `cmd/panel/main.go`): the Panel's derivation (`managedSiteHostnames`: the
  domain, `www.` for a top-level domain, the aliases) has no temporary name, so
  the next start or save had always removed it; creation now writes the text
  the start writes. The audit's "keep mine, then certificate issuance" cell is
  addressed in source by step 1b above (component tests
  `TestIssuanceOnAKeptFile…`, `TestRenewalOnAKeptFile…`,
  `TestCertificateReasonEnds…`, the services tests of
  `managed_vhost_certificate_test.go`, the mounted test and the mock browser);
  not measured on a real system: no real certbot validation through the Panel's
  include directory, no real nginx with a kept file. A file kept from before
  step 1b has no include line and waits for the owner. **Open after the second
  round of step 1b (only (1) answered):** (1) answered on 2026-10-11 (set11
  cell A6 measured a block bound to `10.0.2.15:80` refused as
  `include_missing` because the probe asked 127.0.0.1): the probe now asks
  the addresses the kept file's port-80 blocks of each name listen on — an
  IPv4 wildcard on 127.0.0.1, an IPv6 wildcard on `::1` when none of the
  name's listens is an IPv4 wildcard, an explicit address of this server (equal
  to an interface address) on that address, a name no port-80 block carries (or
  a kept file that is unreadable or over 1 MiB) on 127.0.0.1 as before; ready =
  every name served on each of its addresses; the address that answered is
  `vars.address`; an explicit address among a name's listens that is not this
  server's (a host name in `listen` included) is unknown, not a refusal:
  issuance, the alias path and renewal go ahead as for a ready probe (the
  authority's attempt is the test; only the SSL tab's issuance answers a
  refused validation typed, `CERTIFICATE_ISSUE_FAILED` reason `validation`,
  when the Agent classified certbot's output so; the alias reissue path answers
  a plain `409` and a renewal records its failure without a typed reason),
  the success answer carries `validation_probe` `not_run`,
  `validation_unknown_reason` `address_not_local`, the address and the
  sentence, and the Panel's journal records it (no ledger column, no schema
  change); `503 CERTIFICATE_VALIDATION_UNKNOWN` stays for a probe that could
  not run for a local reason (`internal/services/managed_vhost_listen.go`,
  `cmd/panel/site_config_certificate.go`; component-tested; not measured on a
  real system); (2) at the site-config read a failed
  `nginx -t` or reload while CelikPanel publishes its challenge file is
  reported as `challenge_failed`, though the cause may be an unrelated file;
  (3) a missing or unreadable file writes no reason, so a renewal it stopped
  ends its waiting state only at the next completed renewal; (4) the SSL
  tab's expiry detail printed negative days for an expired certificate
  (`ssl.days`) — fixed 2026-10-11 in `ead69cdcc` (`ssl.daysAgo`, "expired {n}
  days ago"; the commit's suites passed but no test pins this wording; not
  measured on a real system); (5) no browser run is recorded in a real hosting-customer
  session; (6) a ready probe shows that nginx serves the path on the addresses
  the file listens on, not that DNS or the firewall lets the certificate authority in;
  nothing was measured against a real nginx. The domains list line is
  computed from the owner's decisions: drawn while an unknown-origin file has
  no current "keep mine" decision, gone once each has one; it is not drawn when
  nothing was left alone. Schema: none (the reasons use the existing
  `state_reason`; `renewal_status` gains the value `waiting_for_owner`); the
  additive Agent fields are in `internal/transport/site_files.go`.
- **Second step: the PHP-FPM pool and the application unit (2026-10-11;
  component-tested and mock browser; not measured on a real system).** Affected:
  invariants 1, 2, 4 and 6 for the two other files CelikPanel writes for a
  site. *Format:* the pool (`/etc/php/<v>/fpm/pool.d/site<N>.conf`, or the
  host's single `php-fpm.d`) starts with an INI comment header
  `; celikpanel-render v2 sha256=<digest of the body>`; the unit
  (`/etc/systemd/system/celikapp-<N>.service`) with
  `# celikpanel-render v2 sha256=…`. *Classification point:* the pool in
  `services.ApplyManagedSiteFile`, called by `applySitePoolLocked` (save, take,
  recreate, apply), `switchSitePoolLocked` (a PHP switch classifies the source
  first and writes the target only where nothing is), `CreatePool`
  (creation) and `DeletePoolByName` (a dated copy of a file that is not
  CelikPanel's unchanged text before removal); the unit in `ApplyAppUnit`
  (`cmd/agent/app_rpc.go`, through the same function) and `RemoveAppUnit`
  (dated copy before removal). The Agent's older pool RPCs (`UpdatePHPPoolConfig`,
  `MigratePHPPool`) still go through the same rule and answer a kept file with
  an error whose tokens the Panel reads back (`site_file_held kind=…
  state=…`); the Panel itself now routes pool saves and PHP switches through
  `Agent.ApplySitePool`, and `Agent.MigratePHPPool` is removed from its call
  policy (the generic PHP page's pool save by name still uses
  `UpdatePHPPoolConfig`).
  *Render rule:* as the vhost's (identical bytes: no write, no reload; kept:
  the text beside it in `<file>.celikpanel-pending`, typed 409; take bound to
  the digests shown, with a dated copy; unreadable or a symlink: refused);
  after a write, `php-fpm -t` and the reload for a pool, `systemctl
  daemon-reload` for a unit; when either fails, the previous bytes are put
  back with their mode and owner and the service reloaded again
  (`SITE_CONFIG_SERVICE_REFUSED`). A unit's change then enables and restarts
  the app as before; a unit's take restarts it only if it runs
  (`try-restart`). *Owner extension points:* a pool's directives in place
  (kept and named, never dropped); a unit's drop-in directory
  `<unit>.service.d/*.conf`, never written or removed (removing the unit
  leaves it). *Values:* no database column holds a pool's process-manager
  values; CelikPanel's text takes them from the save, else its own held text
  (a pending file whose header verifies), else the file's values for those
  keys, else defaults, clamped as a save clamps them. *Adoption:* a headerless
  pool byte-equal to `legacyPoolFormat` (alpha.81/82's `renderPool`, frozen in
  `internal/services/legacy_site_file_texts.go`) rendered with each release's
  creation identity and the values it carries, or a headerless unit
  byte-equal to alpha.81's or alpha.82's unit for the same request and the
  Agent's own `PATH`, is adopted (newest release named) and written as this
  release's text at its next write; any other is unknown origin. *Schema:*
  none; migration 044's `kind` carries `php_pool` and `app_unit` (one row per
  file path; a PHP switch starts a row for the new path). *API:* `GET
  …/site-config` keeps the vhost's top-level fields and adds `files[]` (each
  file in the same shape with `kind` and its `actions`), `overall_state` and
  `overall_kind`; the POST routes take `kind` (default `nginx_vhost`); the
  page's read records the pool's and the unit's observed state when the row
  says otherwise (database only, nothing on the server). The Domains row shows
  the worst presented state across the site's current files (vhost first on a
  tie) with `kind` when it is not the vhost. *Recovery:* the owner's file
  stays in service through every refused operation; take keeps a dated copy;
  removing a site keeps a copy of an edited pool or unit. *Version pairing:* `Agent.InspectSitePool` and `Agent.ApplySitePool` are
  bound to the Panel's build commit (`cmd/agent/build_gate_contract_test.go`)
  and the Panel never falls back to the older pool RPCs; `Agent.InspectAppUnit`
  and `Agent.ApplyAppUnit` are gated the same way (2026-10-11; the request's
  additive `ExpectedBuildCommit`, the build-gate matrix entries; an Agent of
  another build answers "panel/agent build mismatch" and writes nothing).
  *HTTP:* the refusals are `409 SITE_CONFIG_{OWNER_EDITED,MISSING,UNWRITABLE,
  EXISTS}` with `reason` the kind and `detail` the state (reason for
  UNWRITABLE), `502 SITE_CONFIG_SERVICE_REFUSED` with `detail`
  `config_refused` or `reload_failed` and `restore` `confirmed` |
  `unconfirmed` (2026-10-11; also on the vhost's `SITE_CONFIG_NGINX_REFUSED`;
  transport: the additive `SiteFileResult.Restore`, set by
  `services.ApplyManagedSiteFile`, the PHP switch and the vhost batch's
  rollback; the Panel says `confirmed` only when the Agent reports it and its
  error does not say "rollback incomplete", so no restore fact is
  `unconfirmed`; the Agent's line goes in `details` for an administrator only,
  and the unconfirmed sentence says the server administrator checks the file
  on the server); a kind is `400` when unknown and `409
  SITE_CONFIG_NOT_APPLICABLE` when the site lacks it; "take" on a measured
  protection is `409 SITE_CONFIG_UNWRITABLE` before any write, for every kind.
  The worst state across files uses the one precedence of the vhost
  (`services.SiteFileWorstState`; the vhost first on a tie); a file the Agent
  did not read (`unknown`, `not_read` or `agent_does_not_report`) is not
  known-good, so it outranks `managed_unchanged` and every observed problem
  outranks it (2026-10-11: unreadable > unwritable > missing > kept > unknown >
  managed_unchanged; the page's `overall_state` and the Domains row, whose
  badge then says a configuration file could not be read, with `kind`).
  *Not done:* pools
  and units are not rendered or observed at the Panel's start, so the start
  line does not count them; site creation writes no pool or unit ledger row
  (a row begins at the page's first read or at the first save, switch or unit
  change); a pool's values are kept nowhere outside the pool
  file and its pending text; the generic PHP page's pool save (by pool name)
  answers the typed refusal only through the error tokens. *Evidence:*
  services (`site_pool_file_test.go`), Agent (`app_unit_site_file_test.go`),
  Panel (`site_config_files_test.go`), the mounted page test, browser-inspect
  batch10 `siteconfigfiles` (EN/TR, desktop/phone); set10's harness gains
  sections m, n and o with offline tests. Not run on a guest. The 2026-10-11
  corrections (unknown outranks unchanged; the restore fact; the unit's build
  gate) are component-tested and mock browser (services
  `TestSitePoolFailedSaveSaysWhetherTheRestoreHeld`,
  `TestNginxRefusalWhoseRestoreHeldIsConfirmed`; Panel
  `site_config_restore_test.go`; Agent build-gate matrix; web
  `api-error.test.mjs`, the mounted page test; batch10 shots `100p6a`,
  `100p8`); not measured on a real system.
- **Corrections from the twelfth native record (set12, 2026-10-11).**
  Findings measured in the twelfth record on Debian 13, Ubuntu 24.04 and Arch
  (`deploy/e2e/release-recovery/evidence/set12-20261011/`); the new code is
  component-tested and checked in a real Chrome against the loopback mock; not
  measured on a real system. Affected: invariants 2, 4 and 6 (an unread file
  is not shown as known-good; a put-back must not take a service down; the
  owner's service keeps running on CelikPanel's failure). *(1) Unread file
  (cell U):* the row was built from ledger rows only and a failed read wrote
  none (row `managed_unchanged` while the page said `unknown`/`not_read`).
  `services.RecordSiteFileUnread` now records the observation on the newest
  row of the kind the way `RecordSiteFileRecheck` records a recheck: state
  `unknown`, `state_reason` `not_read` with the error class after a ":"
  (`timeout`, `agent_unreachable`, `agent_error`,
  `render_input_unavailable`) or `agent_does_not_report` (no class),
  `observed_at`; no digest, path or decision
  changes; only a row stored `managed_unchanged` (not `protection_removed`) or
  `unknown` changes, so a known problem is not hidden; the next answered read
  replaces it (`observeOtherSiteFile`). Called from the page's read
  (`withOtherSiteFiles`, with its own 5 s context because a timed-out read has
  used up the request's) and for `agent_does_not_report`; the single-file
  choices (keep, take, recreate, apply) do not record. Any other stored state
  (owner-edited, foreign, unknown origin, unwritable, missing, unreadable)
  is kept. Additive API:
  `site_config.reason`, `site_config.read_error`, the page file's `read_error`.
  Schema: none (migration 044's `state_reason` is free text). *(2) Put-back
  (cell RP1):* the Agent reloaded PHP-FPM with a configuration `php-fpm -t`
  had just refused (an owner's file elsewhere in the pool directory); PHP-FPM
  ended `failed` on all three while the answer said `confirmed`.
  `ApplyManagedSiteFile` now reads the put-back file back, reads the service's
  state before the write (`ManagedSiteFile.ServiceActive`, `systemctl
  is-active`, 5 s), and after a put-back runs `restoreService`: for a unit the
  `daemon-reload` runs first, unconditionally; not running before → no check,
  no reload (`not_running`); else the check (`RestoreCheck`,
  default the validate step: `php-fpm -t`; a unit's `systemd-analyze verify`,
  15 s, `ErrServiceCheckUnavailable` without the tool) and only a passed check
  reloads (`RestoreReload`: a unit's `try-restart`); refused → `not_reloaded`,
  `config_refused_elsewhere`, the check's line (without the tool,
  `check_unavailable`, unit only); a failed reload or daemon-reload →
  `reload_failed`, `restore: unconfirmed`; a put-back that cannot be read back
  → `restore: unconfirmed`, the reload as it always was, no `service`. The vhost batch does the same in `finishManagedRollbackFrom`
  (nginx -t refused after the put-back → `VhostRestoredError` with Service
  `not_reloaded`, no reload; site creation's `WEB_SERVER_REFUSED_CONFIG` stays
  limited to a reloaded restore). Transport: additive `SiteFileResult.Service`,
  `ServiceReason`, `ServiceCheck`, `ServiceActive`; HTTP: additive `service`,
  `service_reason`, `service_active` (`true|false|unknown`) on
  `SITE_CONFIG_SERVICE_REFUSED` and `SITE_CONFIG_NGINX_REFUSED`, `vars.line`
  and the line in `details` for an administrator only. Recovery: the service
  keeps the configuration it loaded before; the administrator fixes the named
  file and reloads; "confirmed" now means the previous bytes are back (read
  back), and `service` says what happened to the service. *(3) Unit PATH
  (observation, Debian run a):* measured: a bare `node` exited 127
  (`node: not found`) under `/bin/sh -lc` although the unit's
  `Environment=PATH=` named the Node directory; the cause (`/bin/sh -l`
  re-reads `/etc/profile`) is an inference, no file of the record shows the
  profile. This release's unit writes an explicit `Environment=PATH=` (the
  Panel's Node directory when it has a Node version, then the system
  directories) and `ExecStart=/bin/sh -c '…'`; alpha.82/81 texts stay frozen
  for adoption (`AppUnitParams.LegacyPathEnv`, `-lc`). The new unit has not
  run on a real system. *(4) Answer in view:*
  the page's answer scrolls into view on appearance and is a `role="status"`.
  *Not done:* the PHP version switch's second step (removing the source
  version's pool) and the clean-up after a failure there still reload without
  the check (its first step, writing the target pool, takes this rule); a file
  with no ledger row is still not in the Domains list; restoring a failing
  put-back itself is not measured. *Corrected in the alpha.83 candidate
  (component-tested; not measured on a real system):* the `not_reloaded`
  sentences end "After that, choose again if you still want CelikPanel’s
  text."; with `service_active: false` the web selects a `…not_reloaded.stopped`
  sentence ("… is not running now, so it was not reloaded; its configuration is
  refused by another file. Fix what the check names ({line}), then start …
  yourself.") instead of one that says the service keeps running; a
  `systemd-analyze verify` that timed out, could not be launched or failed
  without output is `check_unavailable` ("the unit’s check could not be run on
  this server … the administrator checks the unit and restarts the application
  by hand"), only a non-zero exit with output is a refusal
  (`appUnitVerifyOutcome`). Still open: the server's own fallback sentence
  (screen catalogue not loaded) does not know the stopped case.
  *Evidence:* services `TestSitePoolPutBackReloadsOnlyAConfigurationTheCheckAccepts`,
  `TestNginxPutBackLeavesAStoppedNginxAlone`,
  `TestNginxRefusalPutsBackEveryWrittenFileExactlyAndLeavesKeptFiles`
  (updated: confirmed, not reloaded); Agent
  `TestAppUnitRestoreRestartsOnlyAVerifiedUnit`,
  `TestAppUnitPathDoesNotDependOnALoginShell`,
  `TestAppUnitVerifyOutcomeSortsRefusalFromAnUnknownResult`; Panel
  `site_config_set12_test.go`; web `site-config-mounted.test.mjs`; batch10
  shots `100p6a`, `100p8`, `100p9`. The privileged-launch guard names the two
  new launches (`internal/hostcmd/privileged_command_guard_test.go`:
  `internal/services/site_file_service.go:systemctl`, `systemctl is-active`,
  5 s; `cmd/agent/app_rpc.go:<computed>`, `systemd-analyze verify`, 15 s,
  read-only); this contract does not otherwise document the guard's inventory.

- **Corrections from the thirteenth native record (set13, 2026-10-11).**
  One observation of the thirteenth record
  (`deploy/e2e/release-recovery/evidence/set13-20261011/`, Observations) and one
  symmetry; component-tested; not measured on a real system. Affected:
  invariants 2 and 4 (the Domains row must not ask for a choice the page no
  longer offers; the answer of a write names the service's state). No schema
  or version transition; the ledger columns are the existing ones. *(1)
  Vhost row after a refused take:* the row stayed `foreign` / `nginx_refused`
  after the owner restored CelikPanel's text by hand, until the next write.
  `services.RecordSiteFileObservation` (called by `inspectSiteConfig`'s probe
  read after `recheckWriteRefusal`) stores the state, reason, file digest and
  time of a `managed_unchanged` or kept reading when the row differs; it never
  changes the body digest, written release, pending text, backup or decision,
  leaves a refused replacement to the recheck, keeps `protection_removed` on the same bytes, and
  ends a refusal reason on `managed_unchanged`. Recovery behavior: the next
  answered read repairs a row that disagrees; a failed or unreadable read
  stores nothing here (set12's unread observation covers that). The pool and
  unit rows (`observeOtherSiteFile`) also end a refusal reason carried by a
  `managed_unchanged` row on the same bytes. *(2) `service` on a 200:* a write
  that reloaded the service answers `service: reloaded` and `service_active`
  (`true` when the Agent did not measure). Evidence: Panel
  `site_config_observe_test.go` (refused take → restored by hand → edited
  again, row and list; decision digest; `protection_removed` kept; pool
  `config_refused` ended; the 200's fields for the vhost and the pool). Open:
  not measured on a real system; absent, unreadable and unwritable readings of
  a vhost are still stored only by the write paths and the recheck; the
  acceptance items of native update/automatic-rollback resilience are
  unchanged and stay open.

### Publication of v0.1.0-alpha.83 (P0.2 area; invariants 2 and 6; D-031; 2026-10-11)

D-025 invariants 2 (unknown is not absent, empty or success) and 6 (a screen
says what was verified); D-024; D-031. **No P0 item is closed or advanced.**
P0.1 to P0.5 stay partial and every open acceptance item stays open. This entry
records a publication and what was read and reported afterwards; it changes
no code, schema or recovery behaviour. 2026-10-11 is the clock date of the
publication; the read of the installed servers and the owner's report are
dated 2026-10-12.

- **Publication.** v0.1.0-alpha.83 was published by the owner on 2026-10-11:
  pull request #206 squash-merged into `main` as
  `0447558e956d4c02c7bf06b368def0924856f8fc` (its tree equals the tree of the
  pull request's last commit, `304da2466`; CI on that commit, 23 of 23 jobs
  that ran, the publish job skipped because it runs only for a tag), the
  repository variable `CELIKPANEL_RELEASE_SEQUENCE` set to 83 before tagging,
  the annotated tag `v0.1.0-alpha.83` on that commit, the tag's CI run with 24
  jobs, successful, publishing a pre-release at 16:22:31 UTC with six assets
  (platform archive SHA-256
  `6275bebed2b581bad58d4323217ed14defb54d06c23cef5af94218da573aefe5`,
  66,132,418 bytes, sequence 83), and the download portal published by the
  owner with `deploy/publish-download-portal.ps1` (status `committed`, one
  public verification pass of 26 requests, `status: ok`). The local
  verification of the assets, the portal build and its rehearsal, and the read
  of the public site afterwards are reported by the release preparer and are
  not recorded in a file here. The "Publication record" of the
  [release notes](RELEASE-NOTES-v0.1.0-alpha.83.md) lists them.
- **Installed panels.** Not updated when this entry was written on
  2026-10-11. Each owner starts that from the panel's own update screen. On
  2026-10-12 at 18:36 UTC a read from outside (read-only, over HTTPS, without
  logging in; nobody other than the owner touched the servers, and the release
  preparer did not start, watch or verify the update) found both installed
  servers serving the interface build of v0.1.0-alpha.83: the same built
  interface files as `web/dist/index.html` in the verified archive, one of
  them byte-identical (same SHA-256) to the archive's copy, with
  `Last-Modified` 2026-10-11 19:27:52 UTC and 19:28:17 UTC. So the owner
  updated both from the panel's own update screen on 2026-10-11. That read
  does not show the update's verification result inside the panel, the Agent's
  version, what the first start did with the site configuration files, or
  anything the owner saw. **The owner reported on 2026-10-12** (two
  screenshots, English interface, one per server; the owner's observation,
  nothing measured in the lab): both sidebars read `CelikPanel ·
  v0.1.0-alpha.83 · build 0447558e956d`, and the build id wraps in the middle
  of the word, so it can read as a different number (cosmetic, open for the
  next release). The first server (no domains) lands on the Dashboard with
  "System services" saying "Unknown" and the sentence that component status is
  outdated and Components should be rescanned; no error and no licence page is
  reported for it. The second server lands on the setup page, step 5, because
  its plan was reopened before the update and its final check never finished.
  The page says "Setup stopped: its plan was reopened", that this is not a
  failure and nothing continues by itself, which check was still waiting (the
  mail host name and its public DNS and reverse DNS (PTR) records), and the
  next action (review the plan and start it again); every step reads
  "Completed" except the last, "Stopped", and none reads "In progress". That
  is the fourth owner observation of the alpha.82 entry above (stopped and in
  progress together) seen resolved on an installed server, on the owner's
  screenshot only. Read from outside by the release preparer on 2026-10-12:
  that server's mail host name resolves to its address, but the reverse (PTR)
  record of the address names a different host name, so the pending check will
  not pass until the owner changes that record at the hosting provider, outside
  CelikPanel; this is an unmet prerequisite on the owner's side, not a Panel
  fault. **Not reported:** whether the full-screen licence page appeared
  during the restart; whether the update notice and the card agreed; whether
  the momentary licence page still appears on a direct load of the setup
  address; the update's verification result inside the panel; the Agent's
  version; the `postconf -n >/dev/null` output. Both servers have no domains,
  so the first start's adoption of site configuration files had nothing to
  adopt on them and the Domains list's "left as they were" row cannot appear:
  what an owner's hand edit meets at a Panel start has not been seen on an
  installed server. The [release notes](RELEASE-NOTES-v0.1.0-alpha.83.md)
  ("Publication record", items 12 and 13) hold the details. This entry is not
  acceptance evidence for any item.
- **Schema or version transition.** None in this entry (the release itself
  carries database schema 43 to 44, recorded in the D-031 entry above).
  **Recovery behaviour.** Unchanged.
- **Open.** Everything the entries above leave open, among them that the last
  changes made after the thirteenth native record have component tests only.

### Publication of v0.1.0-alpha.84 (P0.2 area; invariants 2 and 6; D-024; D-032; 2026-10-13)

D-025 invariants 2 (unknown is not absent, empty or success) and 6 (a screen
says what was verified); D-024; D-032. **No P0 item is closed or advanced.**
P0.1 to P0.5 stay partial and every open acceptance item stays open. This entry
records a publication and what was read afterwards; it changes no code, schema
or recovery behaviour. 2026-10-13 is the clock date of everything in it.

- **Publication.** v0.1.0-alpha.84 was published by the owner on 2026-10-13.
  The record of the publication of v0.1.0-alpha.83 (pull request #207,
  documents only) was squash-merged first, and `main` became `c1623ff71`; the
  candidate branch then took `main` in (merge commit `dc0ed2747`, the only
  conflict being the roadmap's alpha.83 entry, resolved to `main`'s text), and
  CI on that head passed 24 of 24 jobs. Pull request #208 was squash-merged
  into `main` as `f0157e6c8f1614cff176821172f8a9067493e625` (its tree equals
  the tree of the pull request's last commit, `dc0ed2747`; CI on that commit,
  run 38418859503, 23 of 23 jobs that ran, the publish job skipped because it
  runs only for a tag). The repository variable `CELIKPANEL_RELEASE_SEQUENCE`
  was set to 84 before tagging, and the annotated tag `v0.1.0-alpha.84` (tag
  object `e735308d19fab5166a2f2f4a2860b857ad0e9362`) was created on that
  commit. **Process note.** The owner pushed the tag while the run on the main
  commit was still in progress (8 of its jobs had finished, none had failed);
  it completed successfully afterwards. The order "the run on main finished,
  then the tag" is the intended one and was not followed this time (corrected
  2026-10-14: an earlier version of this note said the publishing job depends
  only on the packaging job and not on the test jobs; in fact the publishing
  job depends on the packaging job, which depends on every test and build job
  of the same run, so a tag's assets are published only after that run
  passed; the note about the order between the two runs stands); the same
  tree had passed 24 of 24 jobs on the pull request. This is a process note,
  not a defect of the release. The tag's CI run (38419289967),
  24 jobs, successful, published a pre-release at 15:30:58 UTC with six assets
  (platform archive SHA-256
  `6dc899e5dabaf471978cde47bfde4a0a649b7c3f6941b1431284c84c9743c301`,
  66,131,994 bytes, sequence 84), and the download portal was published by the
  owner with `deploy/publish-download-portal.ps1` (status `committed`, one
  public verification pass of 26 requests, `status: ok`; owner-reported). The
  local verification of the assets, the portal build and its rehearsal, and the
  read of the public site afterwards at 16:16 UTC are reported by the release
  preparer and are not recorded in a file here. The "Publication record" of the
  [release notes](RELEASE-NOTES-v0.1.0-alpha.84.md) lists them.
- **Installed panels.** Not updated when this entry was written on
  2026-10-13. At the read of the public site both installed servers still
  served the interface build of v0.1.0-alpha.83 (their start page references
  the alpha.83 archive's built interface file, not the alpha.84 one). Each
  owner starts the update from the panel's own update screen. Later the same
  day, at 16:59 UTC, a read from outside (read-only, over HTTPS, without
  logging in; nobody other than the owner touched the servers, and the release
  preparer did not start, watch or verify the update) found both installed
  servers serving the interface build of v0.1.0-alpha.84: the same built
  interface file as `web/dist/index.html` in the verified archive,
  byte-identical (same SHA-256) on each server, with `Last-Modified`
  2026-10-13 16:57:37 UTC and 16:57:50 UTC. So the owner updated both from the
  panel's own update screen on 2026-10-13. That read does not show the
  update's verification result inside the panel, the Agent's version, or what
  the first start did. The owner then reported two screenshots (English
  interface, one per server): the sidebar of both reads v0.1.0-alpha.84 with
  its build id still wrapped mid-word; the first server lands on a Dashboard
  whose "System services" card reads "5 / 5 running / installed" without the
  owner pressing anything; the second lands on the setup page, unchanged from
  alpha.83, its final check waiting for a reverse DNS (PTR) record that only
  its owner can change (not a defect of this release). Not reported: the
  update's verification result inside the panel, the Agent's version, the
  full-screen licence page during the update, the `postconf -n >/dev/null`
  output; both servers have no domains, so the site-file adoption of the first
  start had nothing to adopt and the D-031 question stays open on installed
  servers. The [release notes](RELEASE-NOTES-v0.1.0-alpha.84.md) ("Publication
  record", items 14 and 15) hold the details. This is the owner's observation
  and an outside read, and this entry is not acceptance evidence for any item.
- **Schema or version transition.** None: this release carries no schema
  change at all (the database schema stays 44). **Recovery behaviour.**
  Unchanged.
- **Open.** Everything the entries above leave open, among them the two open
  items the seventeenth native record left and the limits listed in the
  [release notes](RELEASE-NOTES-v0.1.0-alpha.84.md).

### Candidate v0.1.0-alpha.85 (P0.1/P0.2 area; invariants 2 and 6; D-024; D-032; D-033; 2026-10-15)

D-025 invariants 2 (unknown is not absent, empty or success) and 6 (a screen
says what was verified); D-024; D-032; D-033. **No P0 item is closed or
advanced.** P0.1 to P0.5 stay partial and every open acceptance item stays
open. This entry records a candidate that is not published; 2026-10-15 is the
clock date of the entry, and the measurement it cites ran on 2026-10-14 and
2026-10-15 UTC.

- **What the candidate changes.** Screens that wait (D-033): setup finishes on
  the owner's passing check (`GET /api/v1/setup?check=1&manual=1` wakes the
  waiting run; the request completes nothing and starts nothing), shows
  "Finishing setup" with a 60 s bound that ends in "not known yet", and names
  the reverse DNS wait; an audit of 37 waiting states changed 19, each
  automatic re-read a GET (the update card's and a spreading domain's one at a
  time and only while visible; the install dialog's and setup's not gated on
  visibility); observations O4
  to O6 of alpha.84, the Mail stacks card, typed mail profile sentences, the
  HSTS time left on the server's clock (`hsts_retire_remaining_seconds`) and
  the sidebar build id. In the Agent, the mail identity lookup asks the next
  resolver when the first reverse DNS answer is stale. No change to the update
  path, the recovery runner, the release floor or the native services. The
  [release notes](RELEASE-NOTES-v0.1.0-alpha.85.md) say which check rests on
  which code.
- **Invariants touched.** Invariant 2: a bounded wait ends in "not known yet",
  not in a failure or a negative state, and a known failure keeps its own
  wording; the screenshot round replaced a "Waiting for requirements" label
  that read as an unmet prerequisite while the result was unknown. Invariant 6:
  a screen no longer says "Waiting for you" when the owner's part is done, and
  a refused read stands on the attention surface, not the failure one.
  Polling never starts or admits a mutation (D-024).
- **Schema or version transition.** None: no migration between the alpha.84 tag
  and the candidate (the database schema stays 44). The release sequence moves
  from 84 to 85 in the release preparation `5443fe055`, with the alpha.84
  release commit `f0157e6c8` as previous; the transition rules are unchanged.
  **Recovery behaviour.** Unchanged.
- **Evidence.** The eighteenth native record,
  [set16](../deploy/e2e/release-recovery/evidence/set16-20261014/README.md)
  (2026-10-14 22:16:46Z to 2026-10-15 00:01:17Z UTC; disposable QEMU/KVM
  guests; test-licence builds; `native_evidence: false`). It measured the update
  and the automatic return on two distributions: a fresh install on Debian 13;
  the update from a local rebuild of the alpha.84 tag (`9f86eb43…`, not
  byte-identical to the published `6dc899e5…`) to the fixture commit
  `d5d673eb` (`89cf88397` plus the sequence policy) on Debian 13 and Ubuntu
  24.04, each `succeeded / update_verified`, floor 85, ledger 44; and a
  defective candidate (`524f86dd`, a migrate-only defect, one guest reset) that
  returned by itself on both, `recovered / rollback_verified`, two automatic
  attempts, the Panel and Agent answering as alpha.84. After each return the
  database comparison was `equal-except-volatile`: in `managed_site_files` only
  `observed_at` changed, the stable digest equal (Debian `a39f9b86…`, Ubuntu
  `985eed03…`), which answers set15's open finding for this fixture (the probe
  change `a87ce0b97`). Component tests: `go test ./cmd/panel/...` 1542 passed,
  6 skipped; `go test ./cmd/agent/...` 1798 passed, 29 skipped under a clean
  mount namespace; `npm test` 1391 of 1391.
- **Open.** After each return the recovery foundation file still names the
  defective candidate (`524f86dd…`, sequence 85) while the running build is
  alpha.84, and the floor reads 85: the pattern of set12 and set15, recorded
  and not judged. One run per cell on one host; Arch not run; no fresh
  Ubuntu install; the release preparation commit (bootstrap pins 85) is in no
  measured build; "Finishing setup" and the update card's busy state were not
  reached natively; no installed server was measured. set16 is a measurement,
  not acceptance evidence, and closes no P0 row. Everything the entries above
  leave open stays open.

### Publication of v0.1.0-alpha.85 (P0.1/P0.2 area; invariants 2 and 6; D-024; D-032; D-033; 2026-10-15)

D-025 invariants 2 (unknown is not absent, empty or success) and 6 (a screen
says what was verified); D-024; D-032; D-033. **No P0 item is closed or
advanced.** P0.1 to P0.5 stay partial and every open acceptance item stays
open. This entry records a publication; it changes no code, schema or recovery
behaviour. 2026-10-15 is the clock date of everything in it.

- **Publication.** v0.1.0-alpha.85 was published on 2026-10-15. The owner
  squash-merged pull request #210 into `main` as
  `36c33c4531ee6c1306d324db7a666403176f3bf7` (tree
  `c451c26de3cb179251e8dfd4b033ec7a9e18005e`; CI on the pull request: 23 jobs
  succeeded, 1 skipped, the publish job, which runs only for a tag). The run on
  the main commit (38685686782) first concluded failure: two jobs ("Platform
  portability - Linux arm64 compile only" and "Panel race - Server setup")
  failed before any step ran, both with GitHub's error that an action could not
  be found at the codeload URI of `actions/setup-go@v6`. The release preparer
  re-ran the failed jobs and the run concluded success, 24 jobs, 0 failed. The
  tag was pushed only after that, so the order "the run on main finished, then
  the tag" was followed this time. The owner set the repository variable
  `CELIKPANEL_RELEASE_SEQUENCE` from 84 to 85 and created and pushed the
  annotated tag `v0.1.0-alpha.85` (tag object
  `c491a103f2f6913f58e5ba418a3361188ef11dde`). The tag's CI run (38688902643),
  24 jobs, successful, published a pre-release at 2026-10-15T06:10:06Z with six
  assets (platform archive SHA-256
  `cb6424b712052df2768f6c16dd6a66c8ea05a13393e71933c38ae639c3fb0792`,
  66,146,417 bytes, sequence 85). The release preparer, not the owner,
  published the download portal with `deploy/publish-download-portal.ps1`
  (status `committed`, one public verification pass `status: ok` with 26
  requests of a limit of 26), under the owner's instruction of 2026-10-15; from
  this release on the merge, the repository variable, the tag and the portal
  publication are the preparer's, and installed-panel updates remain the
  owner's only. The assets and the portal package were checked by the preparer
  from a download and the public site was read from outside at 06:24:40Z
  (reported by the preparer, not recorded in a file here). Limits: the tag's
  files were taken with `git archive` on Windows, not from a clone in a build
  guest, and no promoter rehearsal against a copy of the live site was made.
  The "Publication record" of the
  [release notes](RELEASE-NOTES-v0.1.0-alpha.85.md) lists them.
- **Open defect of the publishing script.** The first invocation of
  `deploy/publish-download-portal.ps1` with a relative script path stopped at
  parameter binding before any transfer (`$PSScriptRoot` is empty in a
  parameter default); the invocation with the absolute path succeeded. Open for
  the next release: compute the defaults in the script body.
- **Installed panels.** Not updated when this entry was written on 2026-10-15;
  updated by the owner afterwards, from the panel's own update screen, and
  reported the same day (six screenshots and a message received about 07:00Z;
  recorded 09:58Z). Both show Current version v0.1.0-alpha.85 and commit
  `36c33c45…`, and the sidebar build id on one line. Owner observations, an
  outside read and not acceptance evidence: during Frankfurt's update the page
  showed a warning-coloured "could not be read just now, so it is not known
  whether it has finished" notice and a toast saying the same, inside the
  update's own expected restart; the owner finds this reads like a problem when
  nothing is wrong. **Open for the next release (D-033, D-024; invariant 2 stays
  as it is, an unknown result is not a failure):** calm progress with the T+
  counter during the expected restart window, the warning surface and the "not
  known" wording only after the window passes or on a verified failure, and one
  notice instead of a banner plus a toast
  (`web/src/components/SystemUpdateOperation.tsx`,
  `web/src/components/PanelUpdateCard.tsx`). Boston's Dashboard after the update
  read 5 / 5 services, the typed partial mail-profile text and "Nothing
  CelikPanel read needs action"; before it (alpha.84) its Needs attention had
  failed a read, cause not known. Frankfurt's Dashboard showed the "Checking…"
  states right after the update; the result was not captured. "Recent activity"
  still shows raw audit ids (set16 O3). Not reported, so not recorded: the
  full-screen licence page during the update, the Agent's version, Frankfurt's
  setup final step after the update, and the output of `postconf -n >/dev/null`.
  The [release notes](RELEASE-NOTES-v0.1.0-alpha.85.md), "Owner's observations
  after the installed-panel updates", hold the full list. This entry closes no
  item and advances no P0 item.
- **Schema or version transition.** None: this release carries no schema
  change (the database schema stays 44); the release sequence moved from 84 to
  85 in the release preparation `5443fe055`, with the alpha.84 release commit
  `f0157e6c8` as previous. **Recovery behaviour.** Unchanged.
- **Open.** Everything the entries above leave open, among them the limits
  listed in the [release notes](RELEASE-NOTES-v0.1.0-alpha.85.md): that no
  installed server was measured (the owner's observations after the
  installed-panel updates are screenshots and an outside read, not
  measurements), that "Finishing setup" and the update card's busy state were
  not reached natively, and that set16 ran a fixture commit. The update
  screen's problem-looking notice during the expected restart is open for the
  next release.

### Candidate v0.1.0-alpha.86 (P0.1/P0.2 area; invariants 2 and 6; D-024; D-032; D-033; 2026-10-15)

D-025 invariants 2 (unknown is not absent, empty or success) and 6 (a screen
says what was verified); D-024; D-032; D-033. **No P0 item is closed or
advanced.** P0.1 to P0.5 stay partial and every open acceptance item stays
open. This entry records a candidate that is not published; 2026-10-15 is the
clock date of the entry.

- **What the candidate changes.** The update screen during the update's own
  planned restart (the owner's observation of 2026-10-15 during the real
  update of the second installed server to alpha.85): a read that loses the
  connection, or meets a 5xx answer, after the server last said that exact
  request was active is shown as "restarting" with a spinner and the T+
  counter; the warning and the "not known" wording come only after 6 minutes
  from the update's start and at least 2 minutes from the first lost read, or
  with a verified failure, which keeps its own wording; one notice instead of
  the card and the corner notice saying the same thing
  (`web/src/lib/systemUpdateTracking.ts`, `SystemUpdateOperation.tsx`,
  `PanelUpdateCard.tsx`). The automatic re-reads named here stay GET reads: the
  component install dialog's and the setup page's reads, which alpha.85 listed
  as not checking the tab's visibility, now run only while it is visible
  (`web/src/lib/visibleReads.ts`), as the update card's and the spreading
  domain's re-reads already did; the other re-reads were not audited for this.
  No sentence asks the owner
  to rescan; the Dashboard, the Components page and a component's own page
  answer an unverifiable stored component record with a conditional check (a
  read, once, no loop; a held check resumes by itself with one follow-up). The
  username `system` is reserved (`400 USERNAME_RESERVED`); no existing row is
  changed. The Agent's mail health answer gains two additive fields that name
  the resolver behind the reverse DNS answer. Besides: the page's language
  attribute, component names and descriptions and audit actions in the
  interface language, mail-profile sentences, the Store's unknown state, and
  the publishing script's defaults. After the native records (below), three
  web-only corrections: while the followed update restarts the Panel, the
  licence gate keeps its last positive decision and draws nothing
  (`e8aa9c5c0`, set17 D1), a `503 PANEL_STARTING` answer does not mark the
  session (`b7b0f4766`), and a navigation lock still held when the tracking
  lost its read before two minutes lasts until the tracking reads the update's
  record again, at the latest 6 minutes from the start (`7265d3c99`, set17b F1,
  the release preparer's decision of 2026-10-15 under D-033 and the owner's
  standing instruction of 2026-10-13, not an owner decision); all bounded by the
  update's own
  restart window on the browser's clock, reads only. No change to the update
  path itself, the recovery runner, the release floor or the native services.
  The [release notes](RELEASE-NOTES-v0.1.0-alpha.86.md) say which check rests
  on which code.
- **Invariants touched.** Invariant 2: an outage inside the update's expected
  restart is not shown as an unknown result until the bound passes, and after
  it is "not known yet", not a failure; a verified failure keeps its own
  wording. Inside that window neither the licence gate nor the session gate
  turns the expected outage into a hold; any answer from the Panel is applied
  as before, and after the window the existing dialogs appear. A Store
  offering whose component state is unknown is no longer called unsupported.
  Invariant 6: the audit log names the actor that wrote an
  action, and a new account or team member cannot be named `system`, so a person
  is not shown as "System" (an existing row of that name is not touched).
  Polling never starts
  or admits a mutation (D-024); the held-check follow-up is a read.
- **Schema or version transition.** None: no migration between the alpha.85 tag
  and the candidate (the database schema stays 44). The release sequence moves
  from 85 to 86 in the release preparation `313f3eea2`, with the alpha.85
  release commit `36c33c4531ee6c1306d324db7a666403176f3bf7` as previous; the
  transition rules are unchanged. **Recovery behaviour.** Unchanged.
- **Evidence.** Component tests: `go test -v ./cmd/panel/...
  ./internal/transport/... ./internal/auth/...` 1602 top-level tests passed, 6
  skipped, 0 failed (at `8fe746582` and again at `21f07e7a8`);
  `go test ./cmd/agent/...` 1799 passed, 29 skipped under a clean mount
  namespace (at `1abe1717d`); no Go file changed after `21f07e7a8`;
  `npm test` 1463 of 1463 before the three web corrections and 1483 of 1483 at
  `7265d3c99`. Browser inspections against the mock: batch 13 (the restart
  notice, three states in 8 configurations), batch 14 (23 states in 8
  configurations) and batch 15 (the licence gate, `PANEL_STARTING` and the
  lock through a restart, in 8 configurations). Native records (QEMU/KVM
  guests, test-licence builds; measurements, not acceptance):
  `deploy/e2e/release-recovery/evidence/set17-20261015/README.md` at
  `313f3eea2` and `deploy/e2e/release-recovery/evidence/set17b-20261015/README.md`
  at `ecd2a5f08` (its restart outage of about 3 minutes made by a lab delay,
  not a product property). Outcome: in all five candidate runs the update page
  showed the calm restart with 0 samples of the "not known" wording or the
  warning surface, where alpha.85's page showed both in its three control
  runs; every good update ended `update_verified`, both defective updates
  `recovered`/`rollback_verified`, every ledger comparison
  `equal-except-volatile`; set17 D1 was not reproduced in set17b's two runs
  (mechanism not established); set17b F1 was changed afterwards.
- **Open.** The native records measured `313f3eea2` and `ecd2a5f08`; the F1
  lock extension of `7265d3c99` is not measured natively; the session gate's
  `PANEL_STARTING` path was not exercised natively (0 answers in set17b); the
  6-minute overdue wording was not produced natively; Ubuntu 24.04 and Arch
  were not run in set17b, Arch and a fresh Ubuntu install in neither; the
  resolver sentence was not reachable; the 6-minute bound rests on lab
  updates and one owner observation; the new update screen is seen only from the
  update after this one; the resolver fields reach a server only with an Agent
  update; the audit log stores no actor kind; no installed server measured.
  The open items of the alpha.85 entries stay open, among them the recovery
  foundation file after a return (set12, set15, set16, and again set17) and "Finishing setup"
  and the update card's busy state not reached natively. Everything the
  entries above leave open stays open.

### Publication of v0.1.0-alpha.86 (P0.1/P0.2 area; invariants 2 and 6; D-024; D-032; D-033; 2026-10-15)

D-025 invariants 2 (unknown is not absent, empty or success) and 6 (a screen
says what was verified); D-024; D-032; D-033. **No P0 item is closed or
advanced.** P0.1 to P0.5 stay partial and every open acceptance item stays
open. This entry records a publication; it changes no code, schema or recovery
behaviour. 2026-10-15 is the clock date of everything in it.

- **Publication.** v0.1.0-alpha.86 was published on 2026-10-15, all of it by
  the release preparer under the owner's instruction of 2026-10-15 (the merge,
  the repository variable, the tag and the portal publication are the
  preparer's; installed-panel updates remain the owner's only). Pull request
  #213 (CI: 24 jobs, all success or skipped) was squash-merged into `main` as
  `8d260f317e58bed7fcd84c6cbb01823c4fe3f166` (tree
  `5aaee3d01a4c80632ee3e1abec2c11c986da90df`). The run on the main commit
  (38795120470) concluded success, 24 jobs, and the tag was pushed only after
  it finished, so the order "the run on main finished, then the tag" was
  followed. The preparer set the repository variable
  `CELIKPANEL_RELEASE_SEQUENCE` from 85 to 86 and created and pushed the
  annotated tag `v0.1.0-alpha.86` (tag object
  `8399668a3fc600ed3951c1c3c22739b3f4ffa35d`). The tag's CI run (38797990342),
  24 jobs, successful, published a pre-release at 2026-10-15T20:18:29Z with six
  assets (platform archive SHA-256
  `5949a0fd36f8a9f9f0308749962ec92c641df0e8cdbce72ed6b6316578a16a7d`,
  66,159,282 bytes, sequence 86). The preparer published the download portal
  with `deploy/publish-download-portal.ps1` (status `committed`, one public
  verification pass `status: ok` with 26 of 26 requests). The assets and the
  portal package were checked by the preparer from a download and the public
  site was read from outside at 20:27:35Z (reported by the preparer, not
  recorded in a file here). Limits: the tag's files were taken with
  `git archive` on Windows, not from a clone in a build guest; no promoter
  rehearsal against a copy of the live site was made; the archive was not
  compared file by file with alpha.85's package; the publisher's own test
  (`deploy/test-download-portal-publisher.ps1`) was not run. The "Publication
  record" of the [release notes](RELEASE-NOTES-v0.1.0-alpha.86.md) lists them.
- **The publishing script.** The portal was published with the script's
  absolute path, so that invocation did not exercise the correction of the
  relative-path defect that the candidate made.
- **Installed panels.** Not updated when this entry was written on 2026-10-15.
  Only the owner starts that, from the panel's own update screen. To be
  reported by the owner and not recorded until then: each server's update
  result and what the update page showed during the restart (the calm notice,
  no gate dialog, the lock), the full-screen licence page during the update,
  the Agent's version, Frankfurt's setup final step after the update, and the
  output of `postconf -n >/dev/null`. This entry is not acceptance evidence for
  any item.
- **Schema or version transition.** None: this release carries no schema
  change (the database schema stays 44); the release sequence moved from 85 to
  86 in the release preparation `313f3eea2`, with the alpha.85 release commit
  `36c33c4531ee6c1306d324db7a666403176f3bf7` as previous. **Recovery
  behaviour.** Unchanged.
- **Open.** Everything the entries above leave open, among them the limits
  listed in the [release notes](RELEASE-NOTES-v0.1.0-alpha.86.md): that no
  installed server was measured, that the F1 lock extension of `7265d3c99` and
  the session gate's `PANEL_STARTING` path were not measured natively, and that
  the new update screen is seen on an installed server only from the update
  after this one.

### Candidate v0.1.0-alpha.87 (P0.2 area; invariants 1, 2 and 6; D-021; D-024; D-033; 2026-10-16)

D-025 invariants 1 (the owner retains authority and working services), 2
(evidence has a meaning and a lifecycle: unknown is not absent, empty or
success) and 6 (readiness, progress and access remain independent); D-021; D-024; D-033. **No P0 item is closed or
advanced.** P0.1 to P0.5 stay partial and every open acceptance item stays
open. This entry records a candidate that is not published; 2026-10-16 is the
clock date of the entry.

- **What the candidate changes.** Part 1 of the second installed server as a
  full peer. A completed setup can be extended
  (`POST /api/v1/setup/extend`, actions `begin` and `cancel`): the wizard
  reopens with the completed values, the review says what changes, what is
  installed and what is kept, and the run is the existing reviewed runner with
  its single flight; an extension keeps the completion record and is not
  required, so a prepared server is never routed back into setup; "Stop
  extending" restores the completed draft and removes nothing. On a prepared
  server the Components mail dialog adds the profile to an extension, so mail
  gets setup's public DNS check, trusted certificate and renewal, reverse DNS
  and port 25 checks; a server without a finished setup keeps the direct
  install, which now says that it ends self-signed. A corrected mail host name
  is saved only once its operation is admitted. On the secondary of a DNS pair
  the mail box names the primary and the exact record (`mail_dns_guidance`)
  instead of a DNS page that cannot create it; the panel creates no record.
  After set18: the setup operation answer carries the additive `superseded`
  for the completed run while an extension is in draft (D1), a started run
  names its first step (O1), and a pressed "Continue recorded operation" stays
  single-flight until a read shows the operation moved on (O3; reads only).
  Nothing under `internal/` or `cmd/agent/` changed; no change to the update
  path, the recovery runner, the release floor or the native services. The
  [release notes](RELEASE-NOTES-v0.1.0-alpha.87.md) say which check rests on
  which code.
- **Invariants touched.** Invariant 1: an extension never removes, stops or
  replaces an installed component, and stopping it removes nothing a partly
  run extension installed. Invariant 2: a superseded completed run is not
  shown as "Completion could not be verified" on a server whose completed setup
  is being extended; the flag is
  kept only on a succeeded run, so it cannot hide a run in progress or a
  failure; the review shows each setting before and after and what is kept,
  and a mail host name refused by a busy server is not saved. Invariant 6: an
  extension keeps the completion record, so a prepared server's readiness is
  not withdrawn and the owner is not routed into setup while it is extended or
  runs.
  Polling never starts or admits a mutation (D-024).
- **Schema or version transition.** None: no migration between the alpha.86
  tag and the candidate (`git diff --stat 8d260f317..HEAD -- internal/ cmd/`
  names no migration file; the database schema stays 44). The extension base
  is one `panel_settings` row (`server_setup_extension_base`), written and
  removed in the same transaction as the setup state row. The release
  sequence moves from 86 to 87 in the release preparation `471377d60`, with
  the alpha.86 release commit `8d260f317e58bed7fcd84c6cbb01823c4fe3f166` as
  previous; the transition rules are unchanged. **Recovery behaviour.**
  Unchanged. An extension is a normal reviewed setup run with the existing
  runner, its single flight and its recovery; stopping an extension changes
  only the setup record.
- **Evidence.** Component tests: `go test -count=1 -v ./cmd/panel/...` 1558
  top-level tests passed, 6 skipped, 0 failed, 1675 subtests passed (at
  `bef12820e`, the same Go code as `6b363ac46`; the release preparer's
  measurement in the WSL guest, not recorded in a file); `npm test` 1499 of
  1499, re-run by the fact-check of these documents at `b6c43a4b5`. The
  Agent was not run (unchanged). Browser inspection batch 16 against the mock
  (36 states in 8 configurations; seven defects corrected). Native records
  (QEMU/KVM guests on Debian 13, test-licence builds, a lab DNS responder and
  a lab ACME server inside the guest; measurements, not acceptance):
  `deploy/e2e/release-recovery/evidence/set18-20261015/README.md` at
  `5d54aba1e` and `deploy/e2e/release-recovery/evidence/set18b-20261016/README.md`
  at `6b363ac46`, both as corrected at intake in `90b3fe2f2`. Outcome: setup
  and an extension adding Core Mail reached ready natively, for the first time
  in this evidence folder through the public DNS check, the trusted
  certificates and "Finishing setup"; set18 recorded D1, set18b observed D1,
  O1 and O3 fixed and no new defect.
- **Open.** Part 2 (three owner decisions: the primary carrying a peer's mail
  host name, an editor for the infrastructure zone, automatic transfer of host
  records over the remote DNS connection); the secondary-DNS boxes not reached
  natively; the resolvers-disagree sentence and the slow "Finishing setup"
  variant not produced; the public ACME and DNS path not measured (lab only);
  Ubuntu 24.04 and Arch not run; observed in the raw files and not judged: a
  "not a valid FQDN" journal line at each Panel start on a web-only setup,
  `cron DEATH` lines, a self-signed-fallback toast while a trusted mail
  certificate followed, and the licence gate's access banner around setup's
  own planned restart (alpha.86's restart grace covers the update's restart
  only); O2 and O4 not judged, O5 (the "Custom setup" label) left as it is by the
  release preparer's decision under D-021 and D-033; every choice the release
  preparer made for part 1 is for the owner to confirm, none is an owner
  decision; no installed server measured. Everything the
  entries above leave open stays open.

### Publication of v0.1.0-alpha.87 (P0.2 area; invariants 1, 2 and 6; D-021; D-024; D-033; 2026-10-16)

D-025 invariants 1 (the owner retains authority and working services), 2
(evidence has a meaning and a lifecycle: unknown is not absent, empty or
success) and 6 (readiness, progress and access remain independent); D-021;
D-024; D-033. **No P0 item is closed or advanced.** P0.1 to P0.5 stay partial
and every open acceptance item stays open. This entry records a publication; it
changes no code, schema or recovery behaviour. 2026-10-16 is the clock date of
everything in it.

- **Publication.** v0.1.0-alpha.87 was published on 2026-10-16, all of it by
  the release preparer under the owner's instruction of 2026-10-15 (the merge,
  the repository variable, the tag and the portal publication are the
  preparer's; installed-panel updates remain the owner's only). Pull request
  #215 (CI: 24 jobs, all success or skipped) was squash-merged into `main` as
  `a8cddcb546302daa0f5eb65b18fe6b9566b69e66` (tree
  `c63a9600572cba0dc6bd19ecb0388acb45b395c4`). The run on the main commit
  (38834849023) concluded success, 24 jobs, and the tag was pushed only after
  it finished, so the order "the run on main finished, then the tag" was
  followed. The preparer set the repository variable
  `CELIKPANEL_RELEASE_SEQUENCE` from 86 to 87 and created and pushed the
  annotated tag `v0.1.0-alpha.87` (tag object
  `f277e0b469acd3a33b9fb87c3327566ef1c2ba04`). The tag's CI run
  (38836331003), 24 jobs, successful, published a pre-release at 2026-10-16T01:57:38Z with six
  assets (platform archive SHA-256
  `d7b33548d431c05f99e2d98d3052692647a3c662c9cb57d60fb03bf5e5a91d60`,
  66,182,207 bytes, sequence 87). The preparer published the download portal
  with `deploy/publish-download-portal.ps1` (status `committed`, one public
  verification pass `status: ok` with 26 requests). The assets and the portal
  package were checked by the preparer from a download and the public site was
  read from outside at 02:04:42Z (reported by the preparer, not recorded in a
  file here). Limits: the tag's files were taken with `git archive` on Windows,
  not from a clone in a build guest; no promoter rehearsal against a copy of
  the live site was made; the archive was not compared file by file with
  alpha.86's package; the publisher's own test
  (`deploy/test-download-portal-publisher.ps1`) was not run. The "Publication
  record" of the [release notes](RELEASE-NOTES-v0.1.0-alpha.87.md) lists them.
- **Installed panels.** Not reported updated when this entry was written on
  2026-10-16, and the owner has not yet reported the alpha.86 updates either:
  alpha.87 was published about 5.5 hours after alpha.86. Only the owner starts
  an update, from the panel's own update screen. The updater's sequence floor
  admits an update from alpha.85 or alpha.86 straight to alpha.87 (the policy's
  `previous_commit` is a build-contract pin, not an install precondition),
  which is read from `cmd/agent/system_update_contract.go` and from the absence
  of a `previous_commit` check under `cmd/`, not measured. To be reported by the
  owner and not recorded until then: each server's update result (from
  whichever version), what the update page showed during the restart (on an
  update from alpha.86 the calm restart notice should be seen for the first
  time on an installed server; on an update from alpha.85 the page shown is
  alpha.85's), the full-screen licence page, the Agent's version, Frankfurt's
  setup final step, the output of `postconf -n >/dev/null`, and whether
  "Extend this server's setup" appears on Boston's ready screen. This entry is
  not acceptance evidence for any item.
- **Schema or version transition.** None: this release carries no schema
  change (the database schema stays 44; the extension base is one
  `panel_settings` row); the release sequence moved from 86 to 87 in the
  release preparation `471377d60`, with the alpha.86 release commit
  `8d260f317e58bed7fcd84c6cbb01823c4fe3f166` as previous. **Recovery
  behaviour.** Unchanged.
- **Open.** Everything the entries above leave open, among them the limits
  listed in the [release notes](RELEASE-NOTES-v0.1.0-alpha.87.md): part 2 (three
  owner decisions) is not in the release, no installed server was measured, the
  secondary-DNS boxes were not reached natively, and the public ACME and DNS
  path, Ubuntu and Arch were not run.

### Candidate v0.1.0-alpha.88 (P0.1/P0.2 area; invariants 2 and 6; D-024; D-032; D-033; 2026-10-16)

D-025 invariants 2 (evidence has a meaning and a lifecycle: unknown is not
absent, empty or success) and 6 (readiness, progress and access remain
independent); D-024; D-032; D-033. **No P0 item is closed or advanced.** P0.1
to P0.5 stay partial and every open acceptance item stays open. This entry
records a candidate that is not published; 2026-10-16 is the clock date of the
entry.

- **What the candidate changes.** How the update's progress is presented, not
  its lifecycle (the owner's design of 2026-10-16): the Agent reads the
  updater's download and verification progress (read-only, `Lstat` only,
  never an input to admission, recovery or the record's status); the Panel
  declares five steps on the start and status answers (additive `plan`), names
  a step finished only on evidence, and measures its update's restart once;
  the page draws one bar per step, the restart as a planned step, and the
  overdue or failure wording only after the 6-minute window or on a verified
  failure. The [release notes](RELEASE-NOTES-v0.1.0-alpha.88.md) say which
  check rests on which code.
- **Invariants touched.** Invariant 2: a step is drawn done only on the
  server's evidence; a lost read inside the window is the planned restart, an
  unknown read past it keeps the overdue wording. Invariant 6: the navigation
  lock, the licence and session gates' grace and the single notice are
  unchanged. Polling starts nothing; the status read's one write is the
  bookkeeping measurement, once per update (D-024).
- **Schema or version transition.** None: no migration between the alpha.87
  tag and the candidate (`git diff --name-only a8cddcb5..HEAD` names no
  migration file; the database schema stays 44). One additive `panel_settings`
  key, `panel_update_last_restart` (`{"request_id", "seconds"}`); additive
  fields on the Agent RPC and on the Panel's start and status answers, ignored
  by older pages. The release sequence moves from 87 to 88 in the release
  preparation `7231afdbf`, with the alpha.87 release commit
  `a8cddcb546302daa0f5eb65b18fe6b9566b69e66` as previous; the transition rules
  are unchanged. **Recovery behaviour.** Unchanged: no ledger, marker,
  transaction, release floor or recovery runner changed.
- **Evidence.** Component tests: `npm test` 1523 of 1523 at `07aaa50d5`;
  `go test ./cmd/panel/... ./internal/transport/...` 1602 tests and 1695
  subtests passed, 6 skipped, and `go test ./cmd/agent/...` 1805 tests and
  2838 subtests passed, 29 skipped, both at `b63da83e0` in the WSL guest (the
  Agent in the clean mount namespace); browser batch 17 against the mock (9
  states in 8 configurations, one defect fixed). **No native evidence, by the
  owner's instruction of 2026-10-16.**
- **Open.** The Agent's progress read, the floor timestamp and the restart
  measurement have not been observed during a real update; the steps are first
  seen on the update from alpha.88; a retry of the same release reports no
  verify boundary; no installed server measured. Everything the entries above
  leave open stays open.

### Candidate v0.1.0-alpha.89 (no code change since alpha.88; D-024; D-032; D-033; 2026-10-16)

- **No code change since alpha.88.** `git diff --stat 1cb3628ff HEAD -- cmd internal web` is empty; the release sequence moves from 88 to 89 (release preparation only). **No P0 item is closed or advanced**; P0.1 to P0.5 stay partial.
- **Schema and recovery.** Schema 44, no migration; recovery behaviour unchanged. No native evidence, by the owner's instruction of 2026-10-16.
- **Open.** Everything the alpha.88 entry leaves open stays open; the step view is first observed on the update from alpha.88. See the [release notes](RELEASE-NOTES-v0.1.0-alpha.89.md).

### Publication of v0.1.0-alpha.88 and v0.1.0-alpha.89 (no code change in the publication; invariants 2 and 6; D-024; D-032; D-033; 2026-10-16)

D-025 invariants 2 (evidence has a meaning and a lifecycle: unknown is not
absent, empty or success) and 6 (readiness, progress and access remain
independent); D-024; D-032; D-033. **No P0 item is closed or advanced.** P0.1 to
P0.5 stay partial and every open acceptance item stays open. This entry records
two publications and the owner's report of the updates; it changes no code,
schema or recovery behaviour. 2026-10-16 is the clock date of everything in it.

- **Publication.** Both releases were published on 2026-10-16 by the release
  preparer under the owner's instruction of 2026-10-15 (installed-panel updates
  remain the owner's only). v0.1.0-alpha.88: pull request #217 squash-merged as
  `1cb3628ff1969f3fc2e9f0d848b7adf629a815b0` (tree
  `abc2a0a3ee177f064d6b8af8304d66ae1feb1c63`); main run 38865909812 success, 24
  jobs (the preparer's chain script first stopped early because `gh run watch`
  returned before the run completed, safely before any variable or tag step,
  and was resumed); variable 87 to 88; annotated tag (object
  `851766854005a2a223edd9e097afd7853a02ff30`) after the main run; tag run
  38867798325 success; release at 2026-10-16T07:49:41Z; archive SHA-256
  `feaf77476a100425a2f048b47ece9da85a45585b5b8f3387692b497ad04a45d3`, 66,196,013
  bytes. v0.1.0-alpha.89: pull request #218 squash-merged as
  `ac36fccf4e4238a8bc4624356a478ba8dab20b34` (tree
  `29f08b6bef1ca6e19c4f02890f83cfeb3f678433`); main run success; variable 88 to
  89; tag run 38874797963 success; release at 2026-10-16T08:57:23Z; archive
  SHA-256 `58c6911be7a1b640b0bafb595a8c2b54451d70d8238d51b1c726a76bb7f59526`,
  66,195,105 bytes; its interface bundle is byte-identical to alpha.88's. Assets
  and portal packages were checked by the preparer from a download and the
  portal was published by the preparer for each (committed, public verification
  ok, 26 requests, then read from outside); reported by the preparer, not
  recorded in a file here. Limits: tag files via `git archive` on Windows, no
  promoter rehearsal against a copy of the live site, no file-by-file
  comparison with the previous package, the publisher's own test not run. The
  "Publication record" of each set of release notes lists them.
- **Installed panels (the owner's report, two screenshots, about 09:30Z).** The
  owner started both updates from the panel's own update screen. Both servers
  went directly from their previous version to alpha.89 (the sequence floor
  admits it): Frankfurt from alpha.87, Boston from a version not reported
  (alpha.85 or later). No server ran alpha.88. Both show current version
  v0.1.0-alpha.89, commit `ac36fccf4e42…` and a card with five completed steps.
  The update ran on the previous version's page, so the live step view during
  the restart (invariant 6: progress shown independently of access) was not
  seen; it is first seen on the next update, from alpha.89. The restart
  measurement the alpha.88 design records and the Agent's progress read are not
  confirmed by this report. Not reported: the licence page, the Agent's
  version, Frankfurt's setup final step, Boston's "Extend this server's setup",
  `postconf -n`. This entry is not acceptance evidence for any item.
- **Schema or version transition.** None: schema 44 in both; the release
  sequence moved 87 to 88 and 88 to 89 in the release preparations (`7231afdbf`
  and the alpha.89 preparation). **Recovery behaviour.** Unchanged. No native
  record, by the owner's instruction of 2026-10-16.
- **Open.** Everything the alpha.88 and alpha.89 candidate entries leave open,
  among them: the Agent's progress read, the floor timestamp and the restart
  measurement not observed in a real update; the live step view not yet seen;
  a retry of the same release reports no verify boundary; the D-033 item that a
  good "no new update" state is drawn with a warning icon on Frankfurt's page.

### Candidate v0.1.0-alpha.90 (one D-033 interface correction since alpha.89; D-024; D-033; 2026-10-16)

- **Change.** The update card draws a check that found no new update as a confirmation ("You are on the latest version.", check mark) and a found update or a readiness read in progress as neutral; the warning mark stays for a check that could not be read, a server that is not ready, a failed start and an earlier failed attempt. Interface only; the release sequence moves from 89 to 90. **No P0 item is closed or advanced**; P0.1 to P0.5 stay partial.
- **Schema and recovery.** Schema 44, no migration; recovery behaviour unchanged. No native evidence, by the owner's instruction of 2026-10-16.
- **Open.** Everything the alpha.88 and alpha.89 entries leave open stays open; the live step view and the restart measurement are first observed on the update from alpha.89. See the [release notes](RELEASE-NOTES-v0.1.0-alpha.90.md).

### Candidate v0.1.0-alpha.91 (the second server as a full peer, part 2: gaps 4, 5 and 6; D-022; D-024; D-033; 2026-10-16)

- **Change.** The infrastructure zone is listed on the primary as a Domains entry with its record editor (administrator routes under `/api/v1/dns/infrastructure-zones`; setup-created records are `managed_by` setup and a change is refused with `INFRASTRUCTURE_DNS_RECORD_MANAGED_BY_SETUP`); the primary's plan gains the peer's mail host name; the secondary asks the primary for its host record over the existing authorized remote DNS connection, once per setup step, and shows the exact record to enter by hand when there is no connection or a refusal. **No P0 item is closed or advanced**; P0.1 to P0.5 stay partial.
- **Schema and recovery.** Schema 44, no migration. New `panel_settings` keys (`remote_dns_host_record:<zone>:<name>:<type>`, `server_setup_peer_host_record:<request id>`) and JSON fields are additive; an older plan keeps its identity. One new machine endpoint on the remote DNS receiver, `POST /api/v1/dns/remote/receiver/host-record`, using the connection's existing machine credential; it never overwrites, runs under the same locks as every DNS publication and is audited. Recovery behaviour is unchanged. Zone replication stays the native primary/secondary transfer and does not depend on this endpoint (D-022); a primary or a connection that is missing leaves the manual record, not a stopped service.
- **Evidence.** Component, mounted and Go tests (`go test ./cmd/panel` 1581 top-level tests pass, 6 skip, 1687 subtests pass; web 1534 of 1534, before the merge of alpha.90) and one mock browser batch; no native record, by the owner's instruction of 2026-10-16; nothing measured on an installed server.
- **Open.** Everything the alpha.88, alpha.89 and alpha.90 entries leave open stays open; the automatic record needs the channel between the two installed panels, which has not been observed. See the [release notes](RELEASE-NOTES-v0.1.0-alpha.91.md).

### Candidate v0.1.0-alpha.92 (Certbot renewal stays the owner's workload through the update; the recovery screen; D-022; D-024; D-025; D-033; 2026-10-16)

- **Invariant (D-025, native service ownership).** The update pauses and returns only what it owns, the renewal timers' scheduling; it never stops, starts or resets the owner's renewal service. A run the restored timer starts, a run already in progress and a run that failed before the update are the owner's results, not update failures. Incident: the Frankfurt update of 2026-10-16 (alpha.89 to alpha.90) died at "Certbot renewal scheduler state could not be restored" because turning `certbot.timer` (Persistent=true) back on started its catch-up renewal at once.
- **Change.** `deploy/panel-tls-snapshot.sh`: pause stops the timers and waits read-only (at most 180 s per service) for a running renewal; restore gives the timers their load, enable and active state and checks their definitions, the services only their enable state, and logs whether the timer start began a renewal (invocation before and after); the TLS capture accepts a failed renewal service. `update.sh`: the forward scheduler-only phase reports `update_finishing_scheduler` (typed sidecar `celikpanel-recovery-failure/v1`). Panel: the update plan's additive `retrying` step while recovery owns a failed request, every step done when recovery verified it. Web: calm "Finishing the update" while recovery owns the request, the recovered success as "Updated to" on the page and the card (the browser record's additive `recovered` flag), red only when the owner must act, the server's line behind "Details", a copy-clean build line. **No P0 item is closed or advanced**; P0.1 to P0.5 stay partial.
- **Schema and recovery.** Schema 44, no migration; the update snapshot format is unchanged (a failed renewal service is recorded as `inactive`, not running). A recovery attempt that repeats the scheduler restore now waits for a renewal the previous attempt's timer start began, instead of stopping it, and a failed renewal service no longer makes every attempt fail. A renewal that outlasts the 180 s bound refuses the pause (the update stops before changing anything, or recovery retries); it is never interrupted.
- **Evidence.** Contract tests with a native-like stand-in for systemctl and negative controls (the previous helper reproduces Frankfurt's line): `deploy/test-panel-tls-snapshot-contract.sh`, `deploy/test-recovery-renewal-pause-contract.sh`, `deploy/test-update-failure-report.sh`. Of the 38 shell contracts that read the changed scripts, 34 pass in the Windows worktree mount; three more pass from an LF export of the same commit (the worktree's CRLF checkout and the mount's speed made them fail or time out there) and one needs `make dns-owner-tools` first. Go: `./cmd/panel` 1583 top-level tests pass, 6 skip; `./cmd/recovery` 185 pass; `./internal/recoveryobs` 22 pass, 1 skip (1911 subtests); `./cmd/agent/...` 1805 pass, 29 skip, 2838 subtests (clean mount namespace). Web 1551 of 1551; the production build and bundle budget pass. Native lab record [set19](../deploy/e2e/release-recovery/evidence/set19-20261016/README.md): the update's own timer start began the renewal and the update ended `update_verified` with `previous_failure=none`; with the renewal service failed before the update the update ended the same way and the service stayed failed; the page never drew an alert or red. Nothing measured on an installed server.
- **Open.** The calm view is drawn by the page of the running version, so it is first seen on updates from alpha.92; the rollback paths that share the helpers were exercised by contract tests only; a browser whose record of the Frankfurt update was closed keeps no "Updated to" card for it; everything the alpha.88 to alpha.91 entries leave open stays open. See the [release notes](RELEASE-NOTES-v0.1.0-alpha.92.md).

### Publication of v0.1.0-alpha.90, v0.1.0-alpha.91 (tagged, not on the portal) and v0.1.0-alpha.92 (no code change in the publication; invariants 2 and 6; D-022; D-024; D-025 native service ownership; D-033; 2026-10-16)

D-025 invariants 2 (evidence has a meaning and a lifecycle: unknown is not
absent, empty or success) and 6 (readiness, progress and access remain
independent), and the native-service-ownership invariant the alpha.92 candidate
entry names; D-022; D-024; D-033. **No P0 item is closed or advanced.** P0.1 to
P0.5 stay partial and every open acceptance item stays open. This entry records
three releases and the owner's reports of two updates; it changes no code,
schema or recovery behaviour. 2026-10-16 is the clock date of everything in it.

- **Publication.** All steps were done by the release preparer under the owner's
  instruction of 2026-10-15; installed-panel updates were the owner's only.
  v0.1.0-alpha.90: pull request #220 squash-merged as
  `1743ac69edb0e5723dc60d992b53094dcc4b1431` (tree
  `bbfa5305cc8c5b6bb4a34a2e640633582dc7534b`); main run success; variable 89 to
  90; annotated tag (object `9c98483d71b4a747f522f87c476f22125868bca7`); tag run
  success; release at 2026-10-16T14:42:18Z; archive SHA-256
  `3719aba4f60b3eb3da0762b2d1c57302b628cdb6c958d72c2a5ac0430e2ff3e1`, 66,194,918
  bytes; portal published and read from outside at 14:51:50Z.
  v0.1.0-alpha.91: pull request #221 squash-merged as
  `356109b532b9d0d0df5dd31fc19e9932918a9648`; main run success; variable 90 to
  91; tag; tag run success; release at 2026-10-16T15:48:29Z; **deliberately not
  put on the portal**, because the Frankfurt incident below showed the updater
  defect is also in it; no asset verification, no portal package.
  v0.1.0-alpha.92: pull request #222 squash-merged as
  `961f2cb2fcaeb48c08fc58828d15fe0b231e1e1a` (tree
  `091d5fb23cb16cbd217c8c1191033185a7d50b81`; the first CI run failed because
  the offline fixture harness's mirrored code lists lacked
  `update_finishing_scheduler`, corrected in `5f662635f`, then 24 of 24); main
  run success; variable 91 to 92; annotated tag (object
  `16a8a961aa9f06948902e4c972c4ce6603cc50fc`); tag run success; release at
  2026-10-16T18:51:22Z; archive SHA-256
  `3e243da119a252988df80745d77f3e500b6856c60717fa4b2b8f94e1e54e4795`, 66,240,132
  bytes, whose `update.sh` and `deploy/panel-tls-snapshot.sh` contain the new
  code; portal published with `-PreviousVersion v0.1.0-alpha.90` (the live
  portal never served alpha.91) and read from outside at 18:59:09Z. Assets and
  portal packages were checked by the preparer from a download; reported by the
  preparer, not recorded in a file here. The earlier publication limits are not
  reported as lifted. The "Publication record" of each set of release notes
  lists them.
- **Installed panels, alpha.89 to alpha.90 (the owner's screenshots).** Boston
  updated cleanly. Frankfurt's update showed a red cross at T+01:23 with the
  server's raw line "Certbot renewal scheduler state could not be restored" and
  "Update verified" at T+01:39 for the same request: the server's own recovery
  finished the update 16 s after the updater died (invariant 2: the failure was
  verified by the server, not by the page, and the final state was reached
  without the owner acting). That is the incident the alpha.92 candidate entry
  corrects (D-025 native service ownership: the update must not treat a renewal
  the restored timer starts as its own failure). Observed beside it: the browser
  kept alpha.89's interface until a hard reload (cause not investigated); after
  the reload there was no "Updated to" card, because the update finished through
  the recovery record; copying the card pasted the short and the full build id
  run together. The live step view was not reported as seen (invariant 6).
- **Installed panels, alpha.90 to alpha.92 (the owner's screenshots, about
  19:10Z).** Both servers show version, commit `961f2cb2fcae…`, sidebar build
  and a card "Updated to v0.1.0-alpha.92" with five completed steps; Frankfurt
  too, without a failure or a recovery. One update on each server: it is not
  acceptance of the renewal correction (whether a catch-up renewal began on
  Frankfurt was not reported), and the calm "Finishing the update" view is only
  first seen when a server updates from alpha.92. Not reported: the live step
  view during the update, Frankfurt's Domains infrastructure-zone row, Boston's
  mail extension with the peer host record, the licence page, the Agent's
  version, `postconf -n`. This entry is not acceptance evidence for any item.
- **Schema or version transition.** None: schema 44 in all three; the release
  sequence moved 89 to 90, 90 to 91 and 91 to 92 in the release preparations.
  **Recovery behaviour.** Unchanged by the publication. No native record for
  alpha.90 or alpha.91, by the owner's instruction of 2026-10-16; alpha.92's own
  code was measured by set19 (a lab record).
- **Open.** Everything the alpha.90, alpha.91 and alpha.92 candidate entries
  leave open, among them: the live step view not yet reported as seen; the calm
  "Finishing the update" view first seen on an update from alpha.92; a browser
  that keeps the previous interface after an update and a card missing after a
  recovery-finished update on a browser whose record was closed; the rollback
  paths that share the changed helpers exercised by contract tests only; the
  second-server work (alpha.91's code, delivered in alpha.92) not reported from
  an installed server.

### Candidate v0.1.0-alpha.93 (six small corrections from the installed servers on alpha.92; D-024; D-032; D-033; 2026-10-16)

- **Change.** A complete mail profile is verified when another profile that contains all of its components is verified on the same scan (Frankfurt's Core Mail asked for Repair while Webmail and Spam-Protected Mail were verified); component state alone still proves nothing, and a profile whose own latest attempt is running or failed keeps its state. A mail profile is installed only through its mail components (Postfix, Dovecot, Rspamd, Roundcube), so Boston's Nginx alone no longer reads "Partially installed". The page draws "Repair webmail" as an ordinary action, says verified mail plainly, names mail profiles in Recent activity and pluralises counts. **No P0 item is closed or advanced**; P0.1 to P0.5 stay partial.
- **Schema and recovery.** Schema 44, no migration; recovery behaviour unchanged; no new typed failure or warning code. The managed-services payload may now carry a mail profile with `verified: true` and its own `latest_attempt_status: none`; the bundled page's closed decoder accepts it and still refuses a verified profile whose own attempt is running or failed.
- **Evidence and open.** Go `./cmd/panel/...`: vet clean; 1585 top-level tests pass, 6 skip, 1696 subtests pass, with two new tests and their negative controls (no receipt, an unverified receipt, Core Mail's own running or failed attempt, a larger profile not ready on the scan, the one-way relation; Roundcube and Postfix as controls for web-only parts). Web 1558 of 1558 (a new test file and a mounted Components test for the Repair webmail tone); `tsc --noEmit` and the production build with the bundle budget pass. No native record, by the owner's instruction of 2026-10-16; nothing measured on an installed server. The corrections are first seen after the owner updates to alpha.93 from the panel's own update screen; everything the alpha.88 to alpha.92 entries leave open stays open. See the [release notes](RELEASE-NOTES-v0.1.0-alpha.93.md).

### Publication of v0.1.0-alpha.93 (no code change in the publication; invariants 2 and 6; D-022; D-024; D-025; D-033; 2026-10-16)

D-025 invariants 2 (evidence has a meaning and a lifecycle: unknown is not
absent, empty or success) and 6 (readiness, progress and access remain
independent); D-022; D-024; D-033. **No P0 item is closed or advanced.** P0.1 to
P0.5 stay partial and every open acceptance item stays open. This entry records
one release; it changes no code, schema or recovery behaviour. 2026-10-16 is the
clock date of everything in it.

- **Publication.** All steps were done by the release preparer under the owner's
  standing instruction; installed-panel updates are the owner's only. Pull
  request #224 merged as `0897ee9238bdfee295149adfe8b16968dd6fe0de`; annotated
  tag `v0.1.0-alpha.93` (object `c64b60021c3fc6b6bb506e99bdaf6b1354f531cf`, tree
  `7b18e5252045eef74264a946d41efcbbc927b545`); pre-release at
  2026-10-16T22:04:09Z with six assets; archive SHA-256
  `887fbe30a29c6fa364bfafc44ec676414c32e41758417738ff4cecc287f9fc39`, 66,240,206
  bytes; manifest sequence 93 with a verifying signature (the same key);
  `get.sh` pins 93; policy 93 after 92. The portal package (SHA-256
  `b27504acc26d7c291d7e0ec3ebfb051ac04996b27af65e78e99c3a0ea934f83c`, built twice
  identical) was published with previous v0.1.0-alpha.92: committed, public
  verification 26 of 26, `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`, and read from
  outside afterwards. Checked by the preparer from a download in a WSL guest;
  reported by the preparer, not recorded in a file here.
- **A release-chain incident, with no effect on a release.** The chain's first
  run tagged the wrong commit after the pull request's merge was refused for
  conflicts and the script carried on; CI's policy guard rejected the tag
  ("tag does not match policy version") before any release or asset existed
  (invariant 2: the guard, not the script's belief, decided that the tag was
  wrong). The tag was deleted and the script now aborts unless the pull request
  is merged, `main` equals its merge commit and `main`'s policy version equals
  the tag. This is a correction to release tooling, not to the product, and it
  is not evidence about any installed server.
- **Native record.** None for the publication, and none for alpha.93, by the
  owner's instruction of 2026-10-16. alpha.93's code is covered by component
  and mounted tests only (see its candidate entry above).
- **Installed panels.** Boston and Frankfurt were on alpha.92 when this was
  written; the owner had not yet updated either to alpha.93. Nothing from an
  installed server is recorded, and none should be inferred (invariant 6: the
  publication of a release is not the state of any server).
- **Schema or version transition.** None: schema 44; the release sequence moved
  92 to 93 in the release preparation. **Recovery behaviour.** Unchanged by the
  publication and by alpha.93.
- **Open.** Everything the alpha.93 candidate entry and the alpha.90 to alpha.92
  entries leave open, among them: the six corrections not yet seen on an
  installed server; the calm "Finishing the update" view first seen on an update
  from alpha.92; the live step view not reported as seen; the rollback paths
  that share the changed helpers exercised by contract tests only.

### Candidate v0.1.0-alpha.94 (ready bundles and the Components colour corrections; D-034; D-024; D-033; 2026-10-17)

- **Change.** Ready bundles (D-034): a registry in the Panel (`cmd/panel/bundles.go`) derives each bundle's state from the same component scan and mail profiles and adds it to the managed-services answer as the additive `bundles` field. Components draws one strip per category; a database or web bundle installs its missing components through the ordinary component install, one operation at a time, each sent only after the previous operation, this step's own, ended with a fresh scan and after the page's change gate was read again; a failure, an operation that was not the step's or a closed gate stops the sequence with its reason, and only the owner's Continue resumes it. A mail bundle's action is Repair (the profile install, unchanged); a database or web bundle's Verify only reads. Mail failures and warnings are said again in the strip and on the Dashboard's read-only Ready bundles card, which replaced the Mail stacks card. The Components colour corrections change only drawing. **No P0 item is closed or advanced**; P0.1 to P0.5 stay partial.
- **Schema and recovery.** Schema 44, no migration; no new Agent job kind, operation kind or typed failure code; the updater, rollback and recovery paths are untouched, so no native record is needed for this release (and none was made, by the owner's instruction of 2026-10-16). The blocking checks and readiness of the mail profiles moved into shared helpers with no change of behaviour (the mail profile view tests pass unchanged; the frontend source contract of the former mail cards was rewritten for the strip). A sequence lives in the page's memory only: a reload or a lost page leaves the components as the operations left them, and the bundle is then offered again with only the missing parts to install; the operation tracker's own recovery of an in-flight operation is unchanged.
- **Evidence and open.** Go `./cmd/panel/` and `./internal/...` (66 packages): vet and gofmt clean; 2844 top-level tests pass, 42 skip, 4278 subtests pass, none fail; in `./cmd/panel/` 1594 top-level tests pass and 6 skip (nine new ready-bundle tests; the mail profile view tests pass unchanged). Web 1582 of 1582, with a contract test of the bundle words against the Panel's code list, the decoder per route and the strip's choices, and mounted tests of the states, Repair and Verify, the Apache split, the installed view and the sequence through a stand-in tracker (one step at a time; no step without a fresh scan; a failure, another screen's operation and a closed gate each stop it; no continuation after a reload); `tsc --noEmit` and the production build with the bundle budget pass. Browser batch 19 on the mock only. Nothing measured on an installed server; the sequence has not run against a real Agent; everything the alpha.88 to alpha.93 entries leave open stays open. See the [release notes](RELEASE-NOTES-v0.1.0-alpha.94.md).

### Publication of v0.1.0-alpha.94 (no code change in the publication; invariants 2 and 6; D-022; D-024; D-025; D-034; 2026-10-17)

D-025 invariants 2 (evidence has a meaning and a lifecycle: unknown is not
absent, empty or success) and 6 (readiness, progress and access remain
independent); D-022; D-024; D-034. **No P0 item is closed or advanced.** P0.1 to
P0.5 stay partial and every open acceptance item stays open. This entry records
one release; it changes no code, schema or recovery behaviour. 2026-10-17 is the
clock date of everything in it.

- **Publication.** All steps were done by the release preparer under the owner's
  standing instruction; installed-panel updates are the owner's only. Pull
  request #226 merged as `d506a05e8c003dffee8de2e1268402865520bd6b`; the release
  sequence variable moved 93 to 94 before tagging; the main run and the tag run
  succeeded; annotated tag `v0.1.0-alpha.94` (object
  `d17aa39f13568a6254eeb5f1ab271eccff5eb5be`, tree
  `7c1fd69a4dd1c43953037a344f7850dc150922b6`); pre-release at
  2026-10-17T00:30:13Z with six assets; archive SHA-256
  `bec3c015317fecc226d0a282ecf7e30547e305a621e7fa70943947c6ef0a6788`, 66,259,323
  bytes; manifest sequence 94 with a verifying signature (the same key);
  `get.sh` pins 94; policy 94 after 93. The portal package (SHA-256
  `b493b72b09e49301fdce059a52ad2d0b92f892dd0e82c1ce1f1550c4b6dcf215`, built twice
  identical) was published at about 00:48Z with previous v0.1.0-alpha.93:
  committed, public verification 26 of 26, `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`,
  and read from outside afterwards. Checked by the preparer from a download in a
  WSL guest; reported by the preparer, not recorded in a file here. The release
  chain ran cleanly; there was no incident.
- **Native record.** None for the publication, and none for alpha.94, by the
  owner's instruction of 2026-10-16. alpha.94's code is covered by component and
  mounted tests only (see its candidate entry above).
- **Installed panels.** Boston and Frankfurt were on alpha.92 when this was
  written; the owner had not yet updated either, and had not reported updating
  to alpha.93 either. Nothing from an installed server is recorded for alpha.93
  or alpha.94, and none should be inferred (invariant 6: the publication of a
  release is not the state of any server).
- **Schema or version transition.** None: schema 44; the release sequence moved
  93 to 94 in the release preparation. **Recovery behaviour.** Unchanged by the
  publication and by alpha.94.
- **Open, found in review and left for a later release.** (1) The page's gate
  between the install steps of a bundle can miss a state-unverified flag for one
  render; the host's readiness is still read fresh before each step and the
  server refuses a change it must not accept (invariant 2: the unverified flag
  is not read as absent for that render). (2) On the Components route, Verify (a
  rescan) can be pressed while an install is running and then receives a busy
  refusal. (3) While the gate is being read, the strip already says "installing"
  before anything is sent (brief). None of the three changes a P0 item.
- **Open, carried over.** Everything the alpha.94 candidate entry and the
  alpha.90 to alpha.93 entries leave open, among them: the bundle sequence not
  run against a real Agent; the ready bundles, the Dashboard card and the
  colours not yet seen on an installed server; the calm "Finishing the update"
  view first seen on an update from alpha.92; the live step view not reported as
  seen; the rollback paths that share the changed helpers exercised by contract
  tests only.

### Candidate v0.1.0-alpha.95 (one ready bundle list on every server and the three open alpha.94 review items; invariants 2, 3 and 6; D-034 amendment; D-024; D-033; 2026-10-17)

- **Affected invariants and P0 area.** D-025 invariant 2 (evidence has a meaning and a lifecycle: the owner-visible state is what the scan and the Panel's bundle states establish; unknown is not absent, not installed or zero, so a stale scan is one muted line and a count nobody took stays a dash), invariant 3 (the unsafe action is stopped at its actual boundary: the gate between a bundle's steps and the hold on Verify) and invariant 6 (readiness, progress and access stay independent: the Dashboard card and the chips count by one rule, and a poll never starts a change). The P0.1/P0.2 area (truthful, actionable state). **No P0 item is closed or advanced**; P0.1 to P0.5 stay partial.
- **Change.** (1) The strip draws the same ready bundles in the same registry order on every server, a state on each chip (alpha.94's "installed line plus at most one more offer" is withdrawn), and the Dashboard card counts exactly as the chips are drawn (every registry entry including add-ons; "can be installed" is available or partial; blocked is excluded; "included" counts as installed and verified). (2) The three open alpha.94 review items are closed: the gate between a bundle's install steps reads the state-unverified flag through a reference set synchronously when it changes, read before and after the host's readiness read (invariant 2: the flag is not read as absent for one render); Verify of a component bundle is held, with its reason, while a component operation runs (a locked tracker, an active bundle sequence, or the host reporting `panel_operation_active` or `agent_mutation_active`) and stays usable while changes are held for other reasons, because it only reads (invariant 3); the chip says "Checking the server before installing X…" until the install request is accepted, and "installing X" only afterwards (invariant 6: progress is not claimed before it exists). (3) Roundcube leftovers: a muted note and a neutral "Clean up leftovers…" button with a confirmation that lists the Agent's removal paths and what is never touched, offered on the Components row only when the Panel's own audit record shows an unfinished Roundcube install or removal (the additive payload field `webmail_cleanup`) or the webmail profile's last attempt failed, and always on Roundcube's own page; the Panel does not claim whether files are left on disk, because it has no Agent read for it. (4) Drawing only: row action icons and the Stop icon, requirement badges, sidebar counts, the Dashboard attention-none sentence (which still requires every read answered and a fresh components scan), and the Domains count, which the Dashboard tile and the sidebar badge now share (`domainsCount`: domains plus standalone infrastructure DNS zones, a number only when both reads answered and unknown rather than "domains + 0"), so tile, badge and page agree. Versions: no change to what is read; the desktop column of dashes is removed and a version is shown only where the scan has one.
- **Schema, Agent and recovery.** Schema 44, no migration; no Agent change; no new Agent job kind, operation kind or typed failure code; the updater, rollback and recovery paths are untouched, so **no native record** is needed for this release (and none was made, by the owner's instruction of 2026-10-16). A sequence still lives in the page's memory only; a reload leaves the components as the operations left them and the bundle is offered again with only the missing parts. The browser mock no longer invents versions.
- **Evidence and open.** Web tests: ready-bundles-ui-contract and ready-bundles-mounted (a Boston-shaped and a Frankfurt-shaped payload with the same chips, MariaDB visible on Boston, Core Mail included on Frankfurt, an add-on blocked with its reason, the Dashboard count equal to the installable chips, no Repair link on the strip, the installed chip's dialogue with Repair or Verify, the three review items, the leftovers dialogue), installed-alpha94-corrections, dashboard-mail-stack-card-contract, service-list-layout-contract, remote-state-mounted-batch3, mail-profile-ui-contract and service-availability-contract; Go: the bundles test (an add-on before its parent needs MariaDB or PostgreSQL) and the mail profile frontend contract. Component and mounted tests do not establish native behaviour. Nothing measured on an installed server; the sequence has not run against a real Agent; installed package versions for every component are not read (open roadmap item); whether Roundcube files are left on disk cannot be seen by the Panel (it relies on its own audit record); everything the alpha.88 to alpha.94 entries leave open stays open. See the [release notes](RELEASE-NOTES-v0.1.0-alpha.95.md).
- **Independent review of the candidate (2026-10-17).** An independent review found ten problems; they are fixed in the candidate, and the entry above describes the corrected behaviour. Invariant 2 (unknown is not installed, absent or zero): "included" is drawn and counted only for a contained bundle that is itself installed and verified with no failed or running attempt of its own, otherwise "not verified" with its reason; the Domains count is never "domains + 0" for an unread zone list. Invariant 3 (the unsafe action is stopped at its actual boundary, the safe one is not): Verify stays held while a component operation runs and stays usable on `host_lock_busy` and `package_manager_active`, because the rescan endpoint refuses only for a running server setup, an active service operation or an active Agent mutation. Invariant 6 (progress is not claimed before it exists): the Roundcube leftovers offer rests on the Panel's own record, not on a guess. The ten changes: (1) leftovers offered only with a Panel record or a failed webmail attempt, always on Roundcube's own page; (2) the installed bundle dialogue describes the bundle; (3) lines under the chips are failed or running attempts and warnings on chips that are not verified or only partly installed, never "parts already present"; (4) "included" as above; (5) one Domains count; (6) one Dashboard line per bundle that is not verified and has an attempt; (7) a blocked chip is a quiet button that shows its full reason under the chips; (8) Verify as above; (9) wording "2/3 · installing PHP-FPM" and "n of m installed"; (10) a mail chip that says "Install" opens the mail dialogue in its install form. Schema and version transition: none (schema 44; the payload field is additive JSON read from the existing audit log); no Agent change; no native record; recovery behaviour unchanged. Evidence on the final candidate tree: web `npm test` 1599 passed, 0 failed, `npm run build` succeeded; Go `./cmd/panel/` and `./internal/...` 7124 passed, 0 failed, 44 skipped, `go vet ./cmd/panel/` and gofmt clean (new Go test webmail_cleanup_record_test); release contracts passed on the earlier tree and their inputs are unchanged. Browser batch 20 was looked at twice before the review fixes and **was not re-run after them**. Still open: the Panel cannot see leftovers on disk; nothing measured on an installed server; P0.1 to P0.5 stay partial.

### Publication of v0.1.0-alpha.95 (no code change in the publication; invariants 2 and 6; D-022; D-024; D-025; D-034; 2026-10-17)

D-025 invariants 2 (evidence has a meaning and a lifecycle: unknown is not
absent, empty or success) and 6 (readiness, progress and access remain
independent); D-022; D-024; D-034. **No P0 item is closed or advanced.** P0.1 to
P0.5 stay partial and every open acceptance item stays open. This entry records
one release; it changes no code, schema or recovery behaviour. 2026-10-17 is the
clock date of everything in it.

- **Publication.** All steps were done by the release preparer under the owner's
  standing instruction; installed-panel updates are the owner's only. Two
  independent reviews came first (ten problems found by the first, all fixed; the
  second found the release ready). Pull request #228 merged as
  `5f3cb1a2fa336c529740a20e9a543b8ac086dc8d`; the release sequence variable
  moved 94 to 95 before tagging; the main run and the tag run succeeded;
  annotated tag `v0.1.0-alpha.95` (object
  `44764f09aa74546bb5b5704fabde8bf1930fc803`, tree
  `0e9d3c486cae7250c4d4c4d525d50fd37c56920a`); pre-release at
  2026-10-17T11:01:22Z with six assets; archive SHA-256
  `9d9116f3199f453c508a605403cf4e6c63c099145dbef0b98cc402abc0852ef5`, 66,259,462
  bytes; manifest sequence 95 with a verifying signature (the same key); `get.sh`
  pins 95; policy 95 after 94. The portal package (SHA-256
  `4f11dc01376626e6db9160f4716b65fa044b4084bd9b24991bced6b5a9985ca1`, built twice
  identical) was published at about 11:09Z with previous v0.1.0-alpha.94:
  committed, public verification 26 of 26, `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`,
  and read from outside afterwards. Checked by the preparer from a download in a
  WSL guest; reported by the preparer, not recorded in a file here. The release
  chain ran cleanly; there was no incident.
- **Native record.** None for the publication, and none for alpha.95, by the
  owner's instruction of 2026-10-16 and because the updater is unchanged.
  alpha.95's code is covered by component and mounted tests only (see its
  candidate entry above).
- **Installed panels.** The owner updated Boston and Frankfurt to alpha.94 on
  2026-10-17 from the panel's own update screen and sent Dashboard and Components
  screenshots (both build `d506a05e8c00`); those are what alpha.95 corrects (see
  its candidate entry). One screenshot of Boston's Components page was a stitched
  full-page capture with repeated headings and is not read as a page defect.
  Nothing from alpha.95 on an installed server is recorded, and none should be
  inferred (invariant 6: the publication of a release is not the state of any
  server).
- **Schema or version transition.** None: schema 44; the release sequence moved
  94 to 95 in the release preparation. **Recovery behaviour.** Unchanged by the
  publication and by alpha.95. The release preparer bounded the new Roundcube
  record read to the newest 20,000 audit entries, so a very old unfinished
  install or removal beyond that window is not seen by that read (invariant 2:
  not seen is not absent; the link on Roundcube's own page stays).
- **Open, found in review and left for a later release.** (1) Verify (a rescan)
  can still get a busy answer while the host's package manager or host lock is
  busy. (2) A failed Webmail attempt keeps the Roundcube cleanup offer on the row
  even after a later clean removal. (3) The cleanup link from Roundcube's page
  reopens the confirmation if the page is reloaded. (4) Dialog buttons are 34 px
  on a phone. (5) The browser screen check (batch 20) was not re-run after the
  last review fixes. (6) Reading installed package versions for every component
  remains open. None of them changes a P0 item.
- **Open, carried over.** Everything the alpha.95 candidate entry and the
  alpha.90 to alpha.94 entries leave open, among them: the bundle sequence not
  run against a real Agent; the corrected ready bundle list, the Dashboard card,
  the cleanup offer and the Domains count not yet seen on an installed server;
  the live step view not reported as seen; the rollback paths that share the
  changed helpers exercised by contract tests only.

### Candidate v0.1.0-alpha.96 (update discovery, read-only, and the update screen; invariants 2, 3 and 6; D-035; D-022; D-024; D-032; D-033; 2026-10-17)

D-025 invariants 2 (evidence has a meaning and a lifecycle: a stored discovery
result is cleared by rule, and unknown is not absent, empty or success), 3 (the
unsafe action is stopped at its actual boundary: Start still re-runs discovery and
requires the exact same target, and nothing starts from a schedule, a poll or a
notice) and 6 (readiness, progress and access remain independent: the scheduled
check is skipped, not failed, while a change is in progress, and a poll never
starts a change). The P0.1/P0.2 area (truthful, actionable state) is touched only
in what the owner sees before an update. **No P0 item is closed or advanced**; P0.1
to P0.5 stay partial and every open acceptance item stays open. 2026-10-17 is the
clock date of everything in it.

- **What this release touches.** Update discovery (read-only) and the update
  screen. It does **not** touch the updater's mutation path: `update.sh`, the
  behaviour of `get.sh`, the Agent's system update worker, rollback and recovery
  are unchanged, and there is no Agent change and no new Agent RPC or job kind.
  Therefore **no native record is made** for this release, by the owner's
  instruction of 2026-10-16 (no native record unless the updater's mutation path
  changes).
- **Change.** (1) A loop in the Panel process makes the same read-only discovery
  as the "Check for updates" button, through one shared function: about 2 minutes
  after the Panel starts, then every 12 hours (jitter 30 seconds at the start, 30
  minutes afterwards); one check bounded at 40 seconds; no host mutation, no update
  record (its readiness read is the readiness endpoint's: the Panel's mutation
  lease is taken with `TryLock` only for the in-process check of an active
  operation and released before the advisory Agent read). After a failure the
  next try is in 1 hour, then 3 hours, then the 12-hour period; a success resets
  this. It is skipped, not counted as a failure, and tried again in 1 hour while
  the Panel admitted an update start in the last hour, while the Agent's advisory
  readiness read reports a change in progress or a state it cannot verify, while a
  server setup run is changing the server (not while one waits for a DNS record),
  and when the Agent does not answer; a busy package manager does not skip it. A
  skip is kept in memory only. It never runs while the Panel shuts down; an
  interrupted check keeps nothing. The owner can switch it off ("Check for updates automatically", on by
  default); off means no network read by the schedule. (2) The result is stored in
  the Panel's settings table (key `panel_update_discovery`, the mechanism of
  `panel_update_last_restart`; no schema change). **The scheduled check never
  writes while an update is admitted or running**, and neither does the button:
  right before a write the Panel reads the Agent's readiness with no lock held,
  then holds its mutation lease (`TryLock`) only to read again that no update was
  admitted and no Panel operation is active and to write the setting;
  otherwise the result is kept in memory, shown, and written on the next idle
  pass, because a write to the Panel's database during the updater's pinned
  read-only preflight makes that preflight stop (invariants 2 and 3). A skip is
  never written and never replaces a known result. A failed check keeps the
  release found before it. At start, before management opens, a record made by
  another build, or naming a release this build already is or is older than this
  build, is cleared. Reason codes keep a verified failure, an unknown result
  (timeout) and a skip apart (invariant 2). These rules are the ones corrected
  after an independent review of the candidate (2026-10-17): its first form wrote
  skips and could write while an update was being admitted.
  (3) New read `GET /api/v1/panel/update/discovery` (administrators; no Agent call,
  no network read; also readable while the licence is locked, like the other update
  reads) and `PUT` for the switch (not allowed through the licence lock); ages are
  measured on the server's clock (the D-032 clock rule). `/update/status` already
  exists and answers one update request by its request id, so the read has its own
  path. (4) Administrators see a sidebar link, one quiet Dashboard row with
  "Remind me later" (24 hours in that browser, localStorage with try/catch) and a
  Settings dot only when a release is available; a failed or unknown automatic
  check shows nothing outside the update card; no alarm colour. (5) The update card
  opens knowing the stored result: one status line, at most one notice, a plain
  "Before you update" list, the readiness result, one filled button. (6) Texts for
  the recovery tool's `mode` and `owner` steps, and the server's first diagnostic
  line under a generic preflight reason. (7) Four alpha.95 open items: Verify held
  with the server's readiness reason while the host is not ready for any reason (it
  reverses the alpha.95 note that Verify stayed usable on a busy host lock or
  package manager; invariant 3); the Roundcube cleanup record as the newer of the
  Panel's audit entry and the webmail profile's last attempt (invariant 2);
  `?cleanup=roundcube` removed from the address after the confirmation opens; dialog
  footer buttons at least 44 px on phones.
- **Schema, version transition and recovery.** Schema 44, no migration; the release
  sequence moves 95 to 96 in the release preparation. A discovery record made by an
  older or different build is cleared at start, so the notice cannot outlive an
  update. Recovery behaviour is unchanged: nothing in this release is part of an
  update, a rollback or a recovery, and no hosted workload depends on the check
  (D-022).
- **Evidence and open.** On the final tree after the review corrections: Go
  `./cmd/panel/` and `./internal/...` 7147 passed, 0 failed, 43 skipped (the
  discovery tests also under `-race`); web `npm test` 1623 passed, 0 failed, and
  the build within its budget. The browser batch (21, not re-run after the review
  corrections) and the release contract tests are in the
  [release notes](RELEASE-NOTES-v0.1.0-alpha.96.md).
  Component, mounted and mock-browser tests do not establish native behaviour.
  **Nothing was measured on an installed server**; the scheduled check has not run
  against a real Agent or the real release server (the Agent is faked in Go tests;
  the browser batch uses a loopback mock); the cause of the stop of Frankfurt's
  update to alpha.95 in its read-only check is **not known** (the Details text is
  pending from the owner); reading installed package versions for every component
  remains open; everything the alpha.88 to alpha.95 entries leave open stays open.
  Installed panels are updated only by their owners, from the panel's own update
  screen. P0.1 to P0.5 stay partial.

### Publication of v0.1.0-alpha.96 (no code change in the publication; invariants 2 and 6; D-022; D-024; D-025; D-035; 2026-10-17)

D-025 invariants 2 (evidence has a meaning and a lifecycle: unknown is not
absent, empty or success) and 6 (readiness, progress and access remain
independent); D-022; D-024; D-035. **No P0 item is closed or advanced.** P0.1 to
P0.5 stay partial and every open acceptance item stays open. This entry records
one release; it changes no code, schema or recovery behaviour. 2026-10-17 is the
clock date of everything in it.

- **Publication.** All steps were done by the release preparer under the owner's
  standing instruction; installed-panel updates are the owner's only. Two
  independent reviews came first (twelve problems found by the first, among them
  that the scheduled check wrote the panel database during an update's read-only
  check, all fixed; the second found the release ready and two cleanups were
  done). Pull request #230 merged as
  `08faa91e5a8c6622072b40f0f87c9c388035c9a3`; the release sequence variable moved
  95 to 96 before tagging; the main run and the tag run succeeded; annotated tag
  `v0.1.0-alpha.96` (object `61eb922045079c0828e4872ad90d1b76d39007c2`, tree
  `aa73450d100c10e2a8fccdc45862e8da0deb5a9e`); pre-release at
  2026-10-17T18:03:34Z with six assets; archive SHA-256
  `eeb14706f7dc57f1824ff2f22f3794d0e65adbb7d456000e978f6b3ebc5fac02`, 66,291,958
  bytes; manifest sequence 96 with a verifying signature (the same key); `get.sh`
  pins 96; policy 96 after 95. The portal package (SHA-256
  `890ef8f1c90b960b9935b5207ef4d5ec624d368b800b525e372fc1b80868b730`, built twice
  identical) was published at about 18:10Z with previous v0.1.0-alpha.95:
  committed, public verification 26 of 26, `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`,
  and read from outside afterwards. Checked by the preparer from a download in a
  WSL guest; reported by the preparer, not recorded in a file here.
- **Release chain incidents.** Two, neither affecting a release. The first CI run
  failed two release-recovery harness tests because the harness mirrors the
  update card's Turkish text and outcome logic and the new wording and a changed
  expression had not been mirrored; fixed on the branch. A helper's harness run
  then left a stray working-tree setting in the shared repository's git
  configuration, which made git unusable on the preparer's machine and timed the
  chain out; that one line was removed and the chain run again. The harness is a
  copy of the card's logic, so it can drift from the card; it is not a check of
  the card itself.
- **Native record.** None for the publication, and none for alpha.96, by the
  owner's instruction of 2026-10-16 and because the updater's mutation path is
  unchanged. alpha.96's code is covered by component, mounted and mock-browser
  tests only (see its candidate entry above).
- **Installed panels.** On 2026-10-17 the owner started the updates of Boston and
  Frankfurt to alpha.95 from the panel's own update screen. Frankfurt's update
  stopped in the read-only check before changing anything ("a read-only check
  could not verify the current installation"); the server stayed on alpha.94 and
  the cause is **not known** (the Details text had not arrived; invariant 2:
  unknown is not a verified failure of any particular step). Boston's result had
  not been reported. Nothing from alpha.96 on an installed server is recorded,
  and none should be inferred (invariant 6: the publication of a release is not
  the state of any server). alpha.96 cannot announce itself to a panel still on
  alpha.95, because the scheduled check exists only from alpha.96 on; that owner
  has to look on the update screen.
- **Schema or version transition.** None: schema 44; the release sequence moved
  95 to 96 in the release preparation. **Recovery behaviour.** Unchanged by the
  publication and by alpha.96.
- **Open, left for a later release.** (1) The Turkish screen catalogues are nearly
  full and must be split before more text is added. (2) A manual check result
  held in memory while the server is busy is lost on a restart. (3) Nothing
  measured on an installed server or against the real release server. (4) Browser
  batch 21 was not re-run after the last review corrections. (5) The cause of
  Frankfurt's alpha.95 stop. (6) Reading installed package versions for every
  component remains open. None of them changes a P0 item.
- **Open, carried over.** Everything the alpha.96 candidate entry and the
  alpha.90 to alpha.95 entries leave open, among them: the scheduled check not run
  against a real Agent or the real release server; the new update card and
  notices not yet seen on an installed server; the rollback paths that share the
  changed helpers exercised by contract tests only.

### Candidate v0.1.0-alpha.97 (installed package versions, a read-only Agent capability; the screen catalogue split; why an update stopped; invariants 2, 3 and 6; D-036; D-024; D-034 amendment; D-035; 2026-10-21)

D-025 invariants 2 (evidence has a meaning and a lifecycle: a version shown is the
package database's answer, a kept reading is marked with when it was read, and
unknown is never a dash, a default or a guess), 3 (the unsafe action is stopped at
its actual boundary: the version read never runs while a package operation holds
the package manager, and takes no lock itself) and 6 (readiness, progress and
access remain independent: a busy package manager skips the read without failing
the scan, and a poll never starts a change). The P0.1/P0.2 area (truthful,
actionable state) is touched in what the owner sees on Components, the component
pages and a stopped update. **No P0 item is closed or advanced**; P0.1 to P0.5 stay
partial and every open acceptance item stays open. 2026-10-21 is the clock date of
everything in it.

- **What this release touches.** (1) **An Agent change**: a new read-only
  capability, `Agent.InstalledPackageVersionsV1` (D-036). Fixed argv
  (`dpkg-query -W -f=…` on Debian/Ubuntu, `pacman -Q` on Arch), no shell, no
  network, 10-second timeout, 8 MiB output ceiling, one query per component scan
  for the whole catalogue; the packages asked about come from the Agent's own
  catalogue, never from the caller. Before the query it reads the process table
  and the kernel lock table for the apt/dpkg lock files and pacman's lock file;
  it never takes a lock, not even the momentary probe the mutation readiness check
  uses. A busy or unreadable state answers "busy" and nothing is queried. (2) The
  Panel's RPC policy admits the method as a read (quick read timeout, no host
  capability), like the other component scan reads; it is admitted on every
  package family because it changes nothing. (3) The Panel stores the answer with
  the existing scan cache as an additive JSON field and keeps the previous
  versions, marked as kept, when the Agent answers busy. (4) Components rows and
  the shared component page header show the versions (D-036). (5) The screen
  catalogue is split into nine parts per locale with their own bundle budgets.
  (6) What a stopped update says: a busy package manager, the `compatibility`
  step, a bounded sanitized diagnostic, no generic reason while a step's words
  load. It does **not** touch the updater's mutation path: `update.sh`, the
  behaviour of `get.sh`, the Agent's system update worker, rollback and recovery
  are unchanged, and there is no new Agent job kind. Therefore **no native record
  is made** for this release, by the owner's instruction of 2026-10-16 (no native
  record unless the updater's mutation path changes).
- **The confirmed cause of Frankfurt's alpha.95 stop.** The owner's read-only
  commands on Frankfurt (2026-10-21) returned the stored line
  `code=package_manager_busy state=unchanged reason=the host package manager is active`
  (2026-10-17T12:25:23Z; Debian's automatic package updates were running). The
  update ended before changing anything (invariant 3 held: the updater stopped at
  its own boundary). The page showed only the generic reason because the record's
  cause (a recovery runtime preflight stop) and the summary's code differed, the
  Panel dropped diagnostics of long summaries, the `compatibility` step had no
  words, and alpha.94 showed the generic reason until the screen catalogue loaded
  (invariant 2: what reached the owner was less than what was known). The
  candidate corrects how that is said; the updater is unchanged. Details are in
  [OPERATION-GUIDANCE](OPERATION-GUIDANCE.md), "Why the alpha.95 stop on Frankfurt
  showed no reason".
- **Schema, version transition and recovery.** Schema 44, no migration; the
  release sequence moves 96 to 97 in the release preparation. A scan cache row
  written before alpha.97 decodes with every version unknown. During an update the
  Panel and the Agent may briefly be on different builds; a Panel that calls an
  Agent without the read gets an error and shows no versions, and the scan goes
  on. Recovery behaviour is unchanged: nothing in this release is part of an
  update, a rollback or a recovery, and no hosted workload depends on the version
  read (D-022).
- **Evidence and open.** On the candidate tree: Go `./cmd/panel/` and
  `./internal/...` and the Agent `./cmd/agent/` (the Agent in a clean mount
  namespace, as the WSL notes require), `go vet` and gofmt clean; web `npm test`
  and the build within the new per-part budgets; the release-recovery harness in a
  fresh clone; browser batch 22 (mock server). The numbers are in the
  [release notes](RELEASE-NOTES-v0.1.0-alpha.97.md). Component, mounted and
  mock-browser tests do not establish native behaviour. **Nothing was measured on
  an installed server**: the version read has not run against a real package
  database outside unit tests with a faked runner, and the busy probe's lock-table
  reading is tested against fixtures. Open: installed servers not measured; the
  critical boot path has 1.8 KiB of its budget left (only the line that waits for a
  reason is new boot copy, because the update dialog is mounted above the routes); everything the
  alpha.88 to alpha.96 entries leave open stays open. Installed panels are updated
  only by their owners, from the panel's own update screen. P0.1 to P0.5 stay
  partial.
- **Corrected after an independent review of the candidate (2026-10-21).**
  Invariant 3: the version query now runs in its own process group with a fixed
  environment (`LC_ALL=C`, `LANG=C`, a fixed `PATH`, nothing inherited, so no
  `DPKG_ADMINDIR` or similar can redirect it), and the moment its output passes the
  8 MiB ceiling the group is killed and the answer is "larger than the read
  ceiling", never a partial answer (tests run a real process past a small ceiling
  and past a small timeout and check that its child is gone). Invariant 2: every
  dpkg installed state counts, not only "ii"; the lock-table read is bounded at
  1 MiB and skips a lock without an inode; a pacman lock file without a live pacman
  no longer means busy for ever; a reading kept for more than a day adds a short
  line on what the server administrator checks. Invariant 6: the page's own scan
  reads the versions before taking the Panel's mutation lease (the fresh scan at
  the end of an operation still reads them inside that operation's lease, because
  that lease is what makes it the state after the change). The stop dialog's
  reason never waits for ever: words already loaded are shown at once, others wait
  at most 10 seconds, and the alpha.97 reason texts moved out of the boot copy
  into the settings screen part (boot path 359.20 of 361 KiB).
- **The reverse transition, alpha.97 to alpha.96.** Should an installed panel be
  taken back to alpha.96 without the pre-update snapshot of its database, the
  component scan cache keeps the additive `package_versions*` fields, and alpha.96
  reads that row in two ways. Its Components page, Dashboard and component pages
  decode it with Go's lenient `encoding/json`, which ignores unknown fields, so they
  read it. Its Store does not: `strictScanObservations` (`cmd/panel/store_backend.go`
  in alpha.96) refuses unknown fields, so alpha.96's Store says
  `component_state_invalid` ("The stored record of this server's components could
  not be read …") until alpha.96's next component scan writes the row again
  without the fields. That scan comes by itself while an administrator has the
  Dashboard, Components or a component page open (the Store also needs a scan no
  older than its 15-minute freshness window). **Known, recoverable gap**: nothing
  is lost and nothing needs repairing; it heals with the next scan. A Go test
  decodes an alpha.97 row with mirrors of both alpha.96 decoders and checks that
  the lenient one reads it and the strict one refuses it. Not measured on an
  installed server.

### Publication of v0.1.0-alpha.97 (no code change in the publication; invariants 2 and 6; D-022; D-024; D-025; D-036; 2026-10-21)

D-025 invariants 2 (evidence has a meaning and a lifecycle: unknown is not
absent, empty or success) and 6 (readiness, progress and access remain
independent); D-022; D-024; D-036. **No P0 item is closed or advanced.** P0.1 to
P0.5 stay partial and every open acceptance item stays open. This entry records
one release; it changes no code, schema or recovery behaviour. 2026-10-21 is the
clock date of everything in it.

- **Publication.** All steps were done by the release preparer under the owner's
  standing instruction; installed-panel updates are the owner's only. Three
  independent review rounds came first (their findings, all fixed: held dpkg
  states, the output-cap label and real-process tests, a reason line that could
  wait for ever, gaps in the sanitizer's path handling, the note on the alpha.97
  to alpha.96 Store decoder). Pull request #232 merged as
  `0c1a8917ef3f8141702fa41ae085f64d62a713f0`; the release sequence variable
  moved 96 to 97 before tagging; the main run and the tag run succeeded;
  annotated tag `v0.1.0-alpha.97` (object
  `e5c64bcc3569513050ebfc89c01185a69cabbfb0`, tree
  `67db021959466f61a2defc232194d897c1eb9cb7`); pre-release at
  2026-10-21T20:24:20Z with six assets; archive SHA-256
  `3784fa392b016a9fbd18ffc372f7017c8c2aab5d3643bf319c25e53514800aa3`, 66,312,385
  bytes; manifest sequence 97 with a verifying signature (the same key);
  `get.sh` pins 97; policy 97 after 96; `bin/agent` contains
  `InstalledPackageVersionsV1`. The portal package (SHA-256
  `61ade15eee9ecd7e136d0eee599534a96c628d6bb38ae2365c0c74f56e339197`, built
  twice identical) was published at about 20:36Z with previous v0.1.0-alpha.96:
  committed, public verification 26 of 26,
  `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`, and read from outside afterwards.
  Checked by the preparer from a download in a WSL guest; reported by the
  preparer, not recorded in a file here. The release chain ran cleanly, with no
  incident.
- **Native record.** None for the publication, and none for alpha.97, by the
  owner's instruction of 2026-10-16 and because the updater's mutation path is
  unchanged. alpha.97's code, including the read-only Agent capability, is
  covered by component, mounted, mock-browser and real-process tests only (see
  its candidate entry above).
- **Installed panels.** On 2026-10-21 the owner's screenshot of Settings showed
  Boston on v0.1.0-alpha.96 (build 08faa91e5a8c). The owner ran the two
  read-only commands for Frankfurt's alpha.95 stop; the stored line was `!!
  CELIKPANEL_UPDATE_FAILURE code=package_manager_busy state=unchanged reason=the
  host package manager is active detail=` (2026-10-17T12:25:23Z). That turns the
  earlier unknown into a verified reason (invariant 2): Debian's automatic
  package updates were running, and the server was left unchanged. Frankfurt's
  update after that was not reported. Nothing from alpha.97 on an installed
  server is recorded, and none should be inferred (invariant 6: the publication
  of a release is not the state of any server). The owner also renamed the
  GitHub account (celikbros to alicelik77); the repository is
  `alicelik77/celikpanel` and the old name redirects permanently.
- **Schema or version transition.** None: schema 44; the release sequence moved
  96 to 97 in the release preparation. **Recovery behaviour.** Unchanged by the
  publication and by alpha.97, apart from what the candidate entry describes (a
  record written by alpha.97 and read by alpha.96 heals with alpha.96's next
  component scan).
- **Open, left for a later release.** (1) The versions are not yet seen on an
  installed server. (2) The critical boot path has 1.8 KiB of budget left. (3)
  The public portal still links `celikbros/...` GitHub addresses (they redirect;
  to be updated when the portal next changes). (4) The menu-layout proposal for
  Settings awaits the owner's decision. (5) Frankfurt's update after its
  alpha.95 stop was not reported. None of them changes a P0 item.
- **Open, carried over.** Everything the alpha.97 candidate entry and the
  alpha.90 to alpha.96 entries leave open, among them: the scheduled update
  check not run against a real Agent or the real release server; the update card
  and notices not yet seen on an installed server; the rollback paths that share
  the changed helpers exercised by contract tests only.

### Candidate v0.1.0-alpha.98 (navigation only: every page where its name says it is; no Agent, updater or schema change; invariants 2 and 6; D-037; D-024; D-025; 2026-10-22)

D-025 invariants 2 (evidence has a meaning and a lifecycle: the Security page reads
Fail2ban from the stored component record only, and a record nobody has taken is
"not checked yet", never "not installed") and 6 (readiness, progress and access
remain independent: the Security page reads host-mutation readiness every 5 seconds
while open as a read, and a poll never starts a change; the setup gate and the
offline recovery shell keep the moved addresses reachable). The P0.1/P0.2 area
(truthful, actionable state) is touched only in where a screen and its guidance
live. **No P0 item is closed or advanced**; P0.1 to P0.5 stay partial and every open
acceptance item stays open. This entry is not a claim that the native update and
automatic-rollback resilience is complete. 2026-10-22 is the clock date of
everything in it.

- **What this release touches.** The web interface: the rail, three new Server
  pages (DNS and peer servers, Security, Maintenance), My account, a Settings with
  four sections, the redirects from the old addresses, and the texts and links that
  named the old places (D-037). On the server side, only strings: the action
  addresses carried by guidance answers (`/settings?section=dns` became
  `/dns-infrastructure`; the panel certificate's missing contact email no longer
  carries an action, because no screen can change it) and two English fallback
  messages.
  It does **not** touch the Agent, the updater (`update.sh`, `get.sh`, the system
  update worker, rollback and recovery), any API, role, schema, polling or component
  behaviour. Therefore **no native record is made** for this release, by the owner's
  instruction of 2026-10-16 (no native record unless the updater's mutation path
  changes).
- **Owner-operated recovery path: unchanged.** CelikPanel updates stays in Settings,
  where the update card and its notices are; the owner starts every installed-panel
  update from the panel's own update screen, as before. The offline recovery
  shell's route list gained the new addresses; its behaviour is otherwise the same.
  Nothing the owner can do without the panel depends on where a screen is (D-022).
  **Installed-panel update path: unchanged.**
- **Access gates.** The setup gate keeps `/account`, `/security`,
  `/dns-infrastructure` and `/maintenance` reachable while setup is required, as
  `/settings` was. Roles of every page and API are unchanged: only the place moved.
  A redirect from an old address leads to the destination's own role guard; an
  additional user (team member), who never had Settings or the account section, is
  still sent home, and a reseller or a customer who opens `/settings` is sent to
  `/account`. A web test checks that every in-product link and every Go guidance
  action resolves to a route and to an existing Settings section.
- **Schema, version transition and recovery.** Schema 44, no migration; the release
  sequence moves 97 to 98 in the release preparation. alpha.98 writes nothing new and
  changes nothing persisted, so there is no stored record to translate. *alpha.97 to
  alpha.98:* alpha.98 reads everything alpha.97 wrote; an old address from a bookmark
  or an older Panel's guidance link (`/settings?section=account`, `security`, `dns`,
  `system-databases`) is redirected forward to the new page. *alpha.98 back to
  alpha.97* (for example after a rollback): the new addresses `/security`,
  `/maintenance`, `/dns-infrastructure` and `/account` are unknown to alpha.97, so a
  bookmark or a link to one of them falls back to alpha.97's Dashboard, and
  alpha.97 shows its own Settings sections at their old addresses. **Known,
  harmless downgrade behaviour:** nothing is lost, nothing needs repairing, and the
  person reaches the same screens through alpha.97's own menu. Whether any stored
  record keeps a guidance action address was not audited here; if one did, following
  it on alpha.97 would end on the Dashboard in the same way. Not measured on an
  installed server.
- **Evidence and open.** On the candidate tree: web `npm test` 1697 passed (1675 on
  alpha.97), with the new tests in `web/tests/menu-layout-alpha98.test.mjs` (the
  rail per role, the redirects, every web link and every Go guidance action
  resolving, the personal menu mounted, Fail2ban's states, the new labels in both
  languages, each new page with its header and moved content); Go 7156 passed, 0 failed; the
  build within its budgets, with the critical boot path at 329.16 of 361 KiB raw and
  100.37 of 110 KiB gzip after the review round moved the coded refusals only screens
  show into the screen part "errors" (360.75 before; the ceiling was not raised). A
  refusal whose words have not arrived shows the server's sentence or the generic
  error, never its key; the codes the shell shows before any screen loads (access,
  licence, update tracker, operation overlay, request identity) stay in the shell. The numbers are in the
  [release notes](RELEASE-NOTES-v0.1.0-alpha.98.md). Component and mounted tests do
  not establish native behaviour. **Nothing was measured on an installed server**:
  the new layout has not been seen on one. Open: no screen changes the administrator's
  own email, which the panel certificate needs as its contact (the refusal says so
  and carries no action); everything the alpha.88 to alpha.97 entries
  leave open stays open. Installed panels are updated only by their owners, from the
  panel's own update screen. P0.1 to P0.5 stay partial.
- **What the owner saw of alpha.97 (2026-10-22).** The owner's screenshot shows
  Boston on alpha.97 with real versions on Components (PowerDNS 4.8.3, Nginx 1.24.0,
  PostgreSQL 16.15, certbot 2.9.0, Fail2ban 1.0.2, nftables 1.0.9, cron 3.0pl1,
  Node.js 24.21.0). That is the first measurement of D-036 on an installed server
  and turns "not measured" into "seen on one server" for those components (invariant
  2: what was seen is said, and no more). Frankfurt's alpha.97 state was not
  reported, so the open item of the D-034 amendment stays open, and a kept reading or
  a busy package manager on a real server has still not been seen.

### Publication of v0.1.0-alpha.98 (no code change in the publication; invariants 2 and 6; D-022; D-024; D-025; D-037; 2026-10-22)

D-025 invariants 2 (evidence has a meaning and a lifecycle: unknown is not
absent, empty or success) and 6 (readiness, progress and access remain
independent); D-022; D-024; D-037. **No P0 item is closed or advanced.** P0.1 to
P0.5 stay partial and every open acceptance item stays open. This entry records
one release; it changes no code, schema or recovery behaviour. 2026-10-22 is the
clock date of everything in it.

- **Publication.** All steps were done by the release preparer under the owner's
  standing instruction; installed-panel updates are the owner's only. One
  independent review came first (12 findings and one more, all fixed) and a
  re-check found the release ready. Pull request #234 merged as
  `c249a9ba236212bfcdf6eddb590f55bccc5bac9c`; the release sequence variable moved
  97 to 98 before tagging; the main run and the tag run succeeded; annotated tag
  `v0.1.0-alpha.98` (object `8696ddbc3880bf2fd2cf794f0c1cc03e27065c86`, tree
  `838d69121bf3213d7a71ec6fbf7437f7575413aa`); pre-release at
  2026-10-22T01:01:25Z with six assets; archive SHA-256
  `23820e87c8266e8321937ae9a2ea2a4b9864b1fd6fa30dace900836365948279`, 66,317,470
  bytes; manifest sequence 98 with a verifying signature (the same key); `get.sh`
  pins 98; policy 98 after 97. The portal package (SHA-256
  `1cb3374ee47f73f3b45a2b5a9ce12888bda0dd59d9a2ef2bb3a0ef64de416174`, built
  twice identical) was published at about 01:11Z with previous v0.1.0-alpha.97:
  committed, public verification 26 of 26,
  `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`, and read from outside afterwards.
  Checked by the preparer from a download in a WSL guest; reported by the
  preparer, not recorded in a file here. The release chain ran cleanly, with no
  incident.
- **Identity.** From alpha.98 on, the release commit on `main`, the annotated tag
  and the pushes are made as Mehmet Ömer Efe Çelik <momerefe@gmail.com>: on
  2026-10-21 and 22 the owner gave the `momerefe` account write access and logged
  the GitHub CLI in as that account. This changes who signs the publication
  steps, not what they check; the signed manifest and its key are the same as
  before.
- **Native record.** None for the publication, and none for alpha.98, by the
  owner's instruction of 2026-10-16 and because the updater's mutation path is
  unchanged. alpha.98's code is covered by component, mounted and mock-browser
  tests only (see its candidate entry above).
- **Installed panels.** Boston's alpha.97 versions are recorded in the entry
  above. Nothing from alpha.98 on an installed server is recorded, and none should
  be inferred (invariant 6: the publication of a release is not the state of any
  server). Frankfurt's update after its alpha.95 stop was not reported.
- **Schema or version transition.** None: schema 44; the release sequence moved
  97 to 98 in the release preparation. **Recovery behaviour.** Unchanged by the
  publication and by alpha.98, apart from what the candidate entry describes (an
  old address from a bookmark lands on alpha.97's Dashboard after a return to
  alpha.97).
- **Open, left for a later release.** (1) The new layout is seen on no installed
  server. (2) No screen changes an administrator's own email, which the panel
  certificate needs as its contact (D-037). (3) Open sessions are not built. (4)
  Frankfurt's update after its alpha.95 stop was not reported. None of them
  changes a P0 item.
- **Open, carried over.** Everything the alpha.98 candidate entry and the
  alpha.90 to alpha.97 entries leave open, among them: the scheduled update check
  not run against a real Agent or the real release server; the update card and
  notices not yet seen on an installed server; the rollback paths that share the
  changed helpers exercised by contract tests only.

### Candidate v0.1.0-alpha.99 (one new state-changing route: one's own email; no Agent, updater or schema change; invariants 2, 4 and 6; D-037 amendment; D-029; D-024; D-025; 2026-10-22)

D-025 invariants 2 (evidence has a meaning and a lifecycle: an answer that did not
arrive is "not known", never failure or success; the card reads the stored address
again), 4 (every mutation carries a recovery contract: a lost answer or a replay
never authorises a second change, so the route is under the D-029 request-identity
guard) and 6 (readiness, progress and access remain independent: the dialog's
bounded wait ends in a read, and a read or a second asking never starts a second
change). The P0.1/P0.2 area (truthful, actionable state) is touched by the new
refusals and the panel certificate's guidance. **No P0 item is closed or
advanced**; P0.1 to P0.5 stay partial and every open acceptance item stays open.
This entry is not a claim that the native update and automatic-rollback
resilience is complete. 2026-10-22 is the clock date of everything in it.

- **What this release touches.** One new state-changing route, `PUT
  /api/v1/auth/email`, with which the signed-in person changes their own address
  in the Panel's `users` table after giving the current password (D-037
  amendment); the panel certificate's missing-contact refusal, which now carries
  the action `/account#email`; and the web interface (a "My email" card on My
  account, "Change email" in an additional user's personal menu, the dialog, the
  guidance texts and "Open My account" buttons). It does **not** touch the Agent,
  the updater (`update.sh`, `get.sh`, the system update worker, rollback and
  recovery), the schema, polling, any component, or the split of the catalogue
  parts. Therefore **no native record is made** for this release, by the owner's
  instruction of 2026-10-16 (no native record unless the updater's mutation path
  changes), and the release-recovery harness, which mirrors the update card's
  texts and outcome logic, is not run, because no update-related file changed.
- **The request identity (D-029).** The guard protects this route: it is the first
  `PUT` it guards (it guarded `POST` routes only). The request carries
  `X-CelikPanel-Request-Id`; a request without one is `428 REQUEST_ID_REQUIRED`
  before the handler, and the handler itself refuses to run if it is reached
  without the guard. The same identity is answered from the first arrival's stored
  answer (`X-CelikPanel-Request-Replayed: 1`) and never changes the address a
  second time; the same identity with another address is `409 REQUEST_ID_REUSED`.
  The route's time limit is 30 seconds. **The stored digest is of the new address
  alone:** the body's keys must be exactly `email` and `current_password` (Go's
  JSON decoding matches keys without regard to case, so any other spelling is
  refused), and a digest hook per route hashes only the new address, re-encoded; an
  unreadable body hashes to a constant. The success answer carries no address, so
  a `request_identities` row holds neither the password nor the address. The web
  interface sends one identity per click, asks again once with the same identity
  when the answer was lost (the connection failed or a gateway answered), and after
  an unknown result sends the next Save of the same address under the same
  identity, until a definite answer.
- **The write.** One validator (`mutationpayload.CanonicalContactEmail`, the panel
  certificate's own contact check, exported); an address another account uses is
  refused, compared without regard to letter case, and the `UNIQUE` constraint on
  `users.email` (since `001_full_schema.sql`) is the last word; the write is a
  compare-and-set on the verified address and password hash, so a change made
  elsewhere in between is reported (`account_email_changed_elsewhere`), never
  overwritten. Every refusal changes nothing. Every attempt counts against one
  re-authentication limit shared with the password change (`reauth`, per account
  and client address, 10 per 5 minutes). Sessions are not ended.
  One audit entry `account.email.changed` names the user, not the address.
- **Owner-operated recovery path: unchanged.** CelikPanel updates stays where it
  is; the owner starts every installed-panel update from the panel's own update
  screen. Nothing the owner can do without the panel depends on a panel user's
  address (D-022): no hosted service is reconfigured, and nothing about any
  certificate is requested, renewed or retried by an email change. The panel
  certificate request reads the address when it is made. A server setup plan keeps
  the address it was reviewed with in its identity, so after a change an
  already-reviewed plan is refused at start ("requirements changed, review the
  current plan") and the new review picks up the new address; a setup that is
  already running keeps the address of the plan it started with. **Installed-panel
  update path: unchanged.**
- **Access gates.** The route is open to every role that may change its own
  password (administrator, reseller, customer, additional user); it is neither
  administrator-only nor in the additional-user restricted list. A cross-origin or
  origin-less `PUT` is blocked by the existing CSRF check. **The licence gate is
  unchanged:** the route is not added to the licence-locked recovery list (the
  password change is on it); while the panel is licence-locked, the email change is
  refused like the other routes. Changing that list is licence policy and outside
  this release.
- **Schema, version transition and recovery.** Schema 44, no migration; no new
  index (the `UNIQUE` constraint already exists). The release sequence moves 98 to
  99 in the release preparation. *alpha.98 to alpha.99:* alpha.99 reads everything
  alpha.98 wrote; the address column is the one it always was. *alpha.99 back to
  alpha.98* (for example after a rollback): alpha.98 reads the same `users` row;
  an address changed on alpha.99 stays, and alpha.98 simply has no screen for
  changing it again (its certificate refusal says so). A `request_identities` row
  for the new route is harmless there: alpha.98 does not guard the route, and the
  hourly sweep removes the row after 24 hours. **Recovery behaviour:** a Panel
  restart while a change's row is `running` turns that row `interrupted`; a replay
  of that identity is answered `409 REQUEST_OUTCOME_UNKNOWN` and is never run
  again. The person reloads; the card reads the address that is stored and shows
  it; if it is still the old one, a new click (a new identity) changes it. Not
  measured on an installed server.
- **Evidence and open.** On the candidate tree: Go `go test ./cmd/panel/ ./internal/...` (-timeout 45m, CGO off) in the `CelikPanel-S2-Debian` guest on the candidate tree: 64 packages ok, 2895 top-level tests passed, 42 skipped, 0 failed (4279 subtests passed); gofmt and go vet clean, with handler tests
  for all four roles (sessions kept, one audit row, no address in it), every
  refusal changing nothing (invalid forms, the same address, a taken one including
  another letter case, a wrong or missing password, an unknown field, two JSON
  objects, no or a bad identity, a wrong method), cross-origin and origin-less
  `PUT` blocked, wrong passwords counted toward the lockout (the test's third
  attempt is refused even with the right password; another account is unaffected),
  the replay of one identity (the same answer, one audit row; a reused identity
  with another address refused; the stored digest without the password), the
  compare-and-set against a stale read, the handler refusing to run without the
  guard, the route gates, and the panel certificate request refused with
  `/account#email` and then carrying the new address after the change, with no
  certificate requested by the change; a validator test in
  `internal/mutationpayload`. Web `npm test` 1709 of 1709 passed (the new `tests/own-email-mounted.test.mjs`: 11 tests in English and Turkish; one new mounted test of the certificate refusal's banner on Settings; the additional user's menu item), `npm run build` passed within every budget (critical boot path 329.93 of 361 KiB). Browser batch 24 13 states in each of 8 configurations (104 screenshots), looked at twice: the first look found the refusal banner's button 28 px tall on a phone, now at least 44 px; the second look found nothing else; the language switcher inside the personal menu (28 px on a phone) is older than this release and unchanged; screenshots and the browser driver deleted afterwards. The
  release sequence policy (98 to 99), download portal and signed release manifest
  contracts passed. The numbers are in the [release
  notes](RELEASE-NOTES-v0.1.0-alpha.99.md). Component and mounted tests do not
  establish native behaviour. **Nothing was measured on an installed server.**
  Open: the email change is seen on no installed server; the new address is not
  confirmed by a message to it; open sessions are not built; everything the
  alpha.88 to alpha.98 entries leave open stays open. Installed panels are updated
  only by their owners, from the panel's own update screen. P0.1 to P0.5 stay
  partial.
- **Security review corrections (2026-10-22, before any publication).** The
  panel certificate's contact gate and the setup plan's contact blocker now use
  `CanonicalContactEmail` instead of `mail.ParseAddress`, so `admin@localhost`,
  `root@myhost` or a non-ASCII address (possible through `--create-admin`, which
  does not check it) get the coded refusal with `/account#email` and the setup
  blocker instead of failing later without guidance. The body's keys are exact
  (a `Current_Password` or `current_paſsword` key no longer reaches the password
  field past the digest); the digest is of the address alone; the success answer
  carries no address; the email and password changes share one limit; after an
  unknown result the same identity is reused, except after the Panel's final
  `REQUEST_OUTCOME_UNKNOWN`, after which the next Save is a new action (re-check of
  2026-10-22). Known limits: two simultaneous
  changes to addresses that differ only in letter case can both pass (the
  `UNIQUE` constraint compares exactly; no index added in this release); the
  certificate authority may still refuse a non-public domain (`.test`, `.local`,
  `example.com`). Tests and evidence above are of the corrected tree.
- **What the owner saw of alpha.98 (2026-10-22).** The owner reported both
  installed servers on alpha.98: the Dashboards of Boston and Frankfurt show the
  new menu. Frankfurt's update from alpha.94 went through, after its alpha.95 stop
  on a busy package manager. That turns "the new layout is seen on no installed
  server" into "seen on both, on the Dashboard" and answers "Frankfurt's update
  after its alpha.95 stop was not reported" (invariant 2: what was seen is said,
  and no more). Frankfurt's package versions were not reported, so the open item of
  the D-034 amendment stays open for Frankfurt; a kept reading or a busy package
  manager on a real server has still not been seen.

### Publication of v0.1.0-alpha.99 (no code change in the publication; invariants 2 and 6; D-022; D-024; D-025; D-037; 2026-10-22)

D-025 invariants 2 (evidence has a meaning and a lifecycle: unknown is not
absent, empty or success) and 6 (readiness, progress and access remain
independent); D-022; D-024; D-037. **No P0 item is closed or advanced.** P0.1 to
P0.5 stay partial and every open acceptance item stays open. This entry records
one release; it changes no code, schema or recovery behaviour. 2026-10-22 is the
clock date of everything in it.

- **Publication.** All steps were done by the release preparer under the owner's
  standing instruction; installed-panel updates are the owner's only. Two
  independent security review rounds came first (the first: contact gates too
  loose, a password able to reach the replay digest through case-folded keys, a
  missing ordering test, the address in the stored answer, separate limiter
  counters; the second: one must-fix, a dialog that looped on "result not known"
  after `REQUEST_OUTCOME_UNKNOWN`), and all of it was fixed. Pull request #236
  merged as `7ce52a17b416f8ffcf64931e08a2c3234bfa2f51`; the release sequence
  variable moved 98 to 99 before tagging; the main run and the tag run succeeded;
  annotated tag `v0.1.0-alpha.99` (object
  `e9de364565e1e87c92f3e419369fda1f78bc1708`, tree
  `971776526f398812b66921482f8d779e57c132a9`); pre-release at
  2026-10-22T13:07:25Z with six assets; archive SHA-256
  `b749b7f469cf4d78c3b3ce7bc8cd0f9ef8f864a96f097f8b4258810d359f68e6`, 66,326,418
  bytes; manifest sequence 99 with a verifying signature (the same key); `get.sh`
  pins 99; policy 99 after 98. The portal package (SHA-256
  `95fcb5c61dc0c15321078bb7e9b36a6722e0fe629fe228541faf75f5566937a3`, built
  twice identical) was published at about 13:16Z with previous v0.1.0-alpha.98:
  committed, public verification 26 of 26,
  `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`, and read from outside afterwards.
  Checked by the preparer from a download in a WSL guest; reported by the
  preparer, not recorded in a file here. The release chain ran cleanly, with no
  incident.
- **Native record.** None for the publication, and none for alpha.99, by the
  owner's instruction of 2026-10-16 and because no Agent, updater or schema file
  changed. alpha.99's code is covered by component, mounted and mock-browser
  tests only (see its candidate entry above).
- **Installed panels.** The owner's report that both servers are on alpha.98 is in
  the entry above. Nothing from alpha.99 on an installed server is recorded, and
  none should be inferred (invariant 6: the publication of a release is not the
  state of any server).
- **Schema or version transition.** None: schema 44; the release sequence moved
  98 to 99 in the release preparation. **Recovery behaviour.** Unchanged by the
  publication and by alpha.99, apart from what the candidate entry describes (a
  return to alpha.98 keeps an address changed on alpha.99; a restart during a
  change answers `REQUEST_OUTCOME_UNKNOWN`, never running that identity again).
- **Open, left for a later release.** (1) The email change is seen on no installed
  server. (2) The recorded limits stay: two simultaneous changes to addresses that
  differ only in letter case can both pass; Let's Encrypt may refuse an address at
  a domain that is not public; `--create-admin` does not validate the address it
  is given. (3) The setup plan's contact blocker still applies to every plan; that
  is left for a later decision. None of them changes a P0 item.
- **Open, carried over.** Everything the alpha.99 candidate entry and the
  alpha.90 to alpha.98 entries leave open, among them: the new address not
  confirmed by a message; open sessions not built; the scheduled update check not
  run against a real Agent or the real release server; the rollback paths that
  share the changed helpers exercised by contract tests only.

### Candidate v0.1.0-alpha.100 (one new read-only route for the removal dialog; the first Components view; Server setup's place; the first three-digit prerelease number; no updater or schema change; invariants 2, 3 and 6; D-037 amendment; D-010; D-024; D-033; D-025; 2026-10-22)

D-025 invariants 2 (evidence has a meaning and a lifecycle: the removal dialog says
only what the uninstall path in the code does and what the Panel records; a
distribution package's own removal script is named as the one that decides about
its data, never described), 3 (native service ownership: nothing the uninstall
does changed; the dialog now says that CelikPanel deletes nothing else itself) and
6 (readiness, progress and access remain independent: the dialog's read is one
bounded GET that never holds the removal and never starts a change; the setup gate
and the offline recovery shell know the new `/server-setup` address). The P0.1/P0.2
area (truthful, actionable state) is touched. **No P0 item is closed or advanced**;
P0.1 to P0.5 stay partial and every open acceptance item stays open. This entry is
not a claim that the native update and automatic-rollback resilience is complete.
2026-10-22 is the clock date of everything in it.

- **What this release touches.** One read-only Panel route,
  `GET /api/v1/service/removal-impact` (administrators only through the
  `/api/v1/service/` prefix; `no-store`; it reads the catalogue, the stored component
  record, the Panel's database and the panel certificate file; no new Agent call
  and no mutation: the host profile may come from cached Agent facts, and for the
  firewall engine the firewall's state is read through the existing read, bounded;
  no stored record answers `SERVICE_STATE_UNVERIFIED`). The uninstall handler and
  `Agent.UninstallService` now ask the same named conditions the route reports
  (`uninstallRewiresMailFilters`, `uninstallReconfiguresDatabaseTools`,
  `core.UninstallPurgesAllVersions`); what they do is unchanged. The web interface:
  the removal dialog, the Components page's first view, the Server setup page and
  its links, and Settings with three sections. One guidance action address
  (`/settings?section=setup` became `/server-setup`). The release sequence moves 99
  to 100, the first three-digit number; the audit of every version comparison is in
  the release notes and found no text ordering.
  It does **not** touch the updater (`update.sh`, `get.sh` beyond its pins, the
  system update worker, rollback and recovery), any role, the schema or polling.
  Therefore **no native record is made** for this release, by the owner's
  instruction of 2026-10-16.
- **Owner-operated recovery path: unchanged.** CelikPanel updates stays in
  Settings; the owner starts every installed-panel update from the panel's own
  update screen. The removal dialog changes no removal: the existing guard
  (`SERVICE_HAS_DEPENDENTS`), the conflict and requirement refusals, the DNS
  engines' own workflow and native cron's refusal stay. **Installed-panel update
  path: unchanged.**
- **Access gates.** The new route is administrator-only (authorization matrix:
  administrator allowed, reseller and customer refused, anonymous unauthenticated).
  `/server-setup` is administrator-only as Settings → Server setup was; the setup
  gate keeps it reachable while setup is required; a redirect leads to the page's
  own guard.
- **Schema, version transition and recovery.** Schema 44, no migration; nothing new
  is persisted (the view choice stays in the browser as before). *alpha.99 to
  alpha.100:* alpha.100 reads everything alpha.99 wrote; a remembered "catalog" or
  "installed" view is honoured, a missing one now opens the installed view; an old
  `/settings?section=setup` link is redirected. *alpha.100 back to alpha.99* (for
  example after a rollback): `/server-setup` is unknown to alpha.99, so a bookmark
  falls back to alpha.99's Dashboard, and alpha.99 shows Server setup in Settings
  again; the dialog reverts to its general warning. **Known, harmless downgrade
  behaviour:** nothing is lost or needs repairing. The sequence floor ordering of
  100 over 99 is proven by the Agent, Panel, policy and recovery-foundation tests.
  Not measured on an installed server.
- **Evidence and open.** On the candidate tree: Go `go test ./cmd/panel/ ./internal/...` (-timeout 45m, CGO off) in the `CelikPanel-S2-Debian` guest: 64 packages ok, 2913 top-level tests passed, 42 skipped, 0 failed (4282 subtests passed); `go test ./cmd/agent/...` in a clean mount namespace: 1821 top-level tests passed, 29 skipped, 0 failed (2838 subtests passed); gofmt clean and `go vet ./cmd/... ./internal/...` clean; web `npm test`
  1740 of 1740 passed; the build within its budgets (critical boot path
  331.08 KiB of 361 KiB; no limit raised); the release sequence policy, download
  portal and signed release manifest contracts and the release-recovery harness
  passed; browser batch 25 looked at twice. The numbers are in the [release
  notes](RELEASE-NOTES-v0.1.0-alpha.100.md). Component and mounted tests do not
  establish native behaviour. **Nothing was measured on an installed server.**
  Open: what a distribution package's own removal script deletes is not read; the
  dialog's lists hold only what the Panel records; everything the alpha.90 to
  alpha.99 entries leave open stays open. Installed panels are updated only by
  their owners, from the panel's own update screen. P0.1 to P0.5 stay partial.
- **Review corrections (2026-10-22, before any publication).** Invariant 2 again:
  the dialog said "Nothing else on this server depends on X" for certbot and the
  firewall engine, which server setup requires and through which the Panel renews
  its certificates and enforces its firewall; it now names those certificates and
  the firewall's state and says that server setup requires both, says only that
  CelikPanel does not record which sites use a cache, says apt's system-wide
  `--auto-remove` and pacman's dependency removal per family, puts the database
  warning on its own line, does not say a unit-less tool is stopped, says a
  family without catalogue packages is refused (as the Agent refuses it), and
  names Roundcube's kept packages exactly. A second round made a firewall answer that carries its own error "not known", words the firewall engine as CelikPanel no longer able to apply, change or restore the panel firewall (rules already loaded may stay until the server restarts), adds WireGuard's VPN peers and vsftpd's FTP accounts, narrows certbot's list to what the Panel renews and setup recorded, keeps the firewall read from waiting on a firewall change, and narrows the empty case to "CelikPanel records nothing else on this server that depends on X". The Agent tests are recorded above.
  The removal itself is unchanged.

### Publication of v0.1.0-alpha.100 (no code change in the publication; invariants 2 and 6; D-022; D-024; D-025; D-037; 2026-10-22)

D-025 invariants 2 (evidence has a meaning and a lifecycle: unknown is not
absent, empty or success) and 6 (readiness, progress and access remain
independent); D-022; D-024; D-037. **No P0 item is closed or advanced.** P0.1 to
P0.5 stay partial and every open acceptance item stays open. This entry records
one release; it changes no code, schema or recovery behaviour. 2026-10-22 is the
clock date of everything in it.

- **Publication.** All steps were done by the release preparer under the owner's
  standing instruction; installed-panel updates are the owner's only. Three
  independent review rounds came first (the removal dialog said "nothing depends"
  for certbot, nftables and WireGuard; the wording about apt's automatic removal;
  the database warning's place; an unknown firewall state shown as off; how
  certificates were counted; FTP accounts mixed up with SFTP accounts), and all
  of it was fixed; the uninstall behaviour was verified unchanged. Pull request
  #238 merged as `3eeff24561799fb028c3c14f5da55a5de5bba866`; the
  release sequence variable moved 99 to 100 before tagging; the main run and the
  tag run succeeded. **One incident, which affected no release:** the first CI run
  stopped on the Go toolchain contract because the decisions record contained a
  literal test command line; the sentence was reworded and the chain run again.
  Annotated tag `v0.1.0-alpha.100` (object
  `7fc97f6efbc222d370b3518fa3fbde3fa854601f`, tree
  `ffd7b6b6cbf90e9da0975bf298712d6a7db6268b`); pre-release at
  2026-10-22T19:03:06Z with six assets; archive SHA-256
  `2f3855ac9d31b1484b52da681b388b77fbe7ee318560244e9a7d2fcc8e2667b8`, 66,343,534
  bytes; manifest sequence 100 with a verifying signature (the same key); `get.sh`
  pins 100; policy 100 after 99. This is the first three-digit prerelease; every
  place that carries or orders the version was read and none truncates or sorts it
  as text. The portal package (SHA-256
  `f59809d953ddd1a61095acc10b8a053bb87e50904a9bafbaf23f61416510198f`, built
  twice identical) was published at about 19:16Z with previous v0.1.0-alpha.99:
  committed, public verification 26 of 26,
  `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`, and read from outside afterwards.
  Checked by the preparer from a download in a WSL guest; reported by the
  preparer, not recorded in a file here.
- **Native record.** None for the publication, and none for alpha.100, by the
  owner's instruction of 2026-10-16 and because no updater mutation path or schema
  file changed. alpha.100's code is covered by component, mounted and mock-browser
  tests only (see its candidate entry above).
- **Installed panels.** Nothing from alpha.99 or alpha.100 on an installed server
  had been reported when this was written, and none should be inferred (invariant
  6: the publication of a release is not the state of any server). The same day
  the owner approved closing the September pull requests; all 53 (#151 to #203)
  were already on `main` through pull request #204 (alpha.81) and were closed with
  that evidence, so no open pull requests remain; this changes no code or P0 item.
- **Schema or version transition.** None: schema 44; the release sequence moved
  99 to 100 in the release preparation. **Recovery behaviour.** Unchanged by the
  publication and by alpha.100; the new route is read-only and starts no change.
- **Open, left for a later release.** (1) Nothing from alpha.99 or alpha.100 is
  measured on an installed server. (2) What a distribution package's own removal
  script deletes is not read. (3) The setup plan's contact blocker still applies
  to every plan; that is left for a later decision. (4) The pacman `-Rns` wording
  in the removal dialog is slightly broad (harmless). None of them changes a P0
  item.
- **Open, carried over.** Everything the alpha.100 candidate entry and the
  alpha.90 to alpha.99 entries leave open, among them: the new address not
  confirmed by a message; open sessions not built; the scheduled update check not
  run against a real Agent or the real release server; the rollback paths that
  share the changed helpers exercised by contract tests only.

### Candidate v0.1.0-alpha.101 (ready bundles are services with their tools; the installed bundle's dialogue; the Debian "really" short form; no Agent, updater or schema change; invariants 2, 3 and 6; D-034 amendment; D-036 note; D-022; D-024; D-033; D-025; 2026-10-23)

D-025 invariants 2 (evidence has a meaning and a lifecycle: the installed bundle's
dialogue says each part's state and version from the same scan data the rows use,
a part that is not running is named as such, and a version is shortened only to
the version the package actually ships), 3 (native service ownership: a bundle
installs ordinary catalogue components and nothing else; a role another installed
component fills, such as Apache's, is reused and never replaced; a part the system
does not offer blocks the whole bundle instead of installing a subset) and 6
(readiness, progress and access remain independent: the withdrawn Verify was a
read the page's Rescan already does, and no poll starts an install). The P0.1/P0.2
area (truthful, actionable state) is touched. **No P0 item is closed or
advanced**; P0.1 to P0.5 stay partial and every open acceptance item stays open.
This entry is not a claim that the native update and automatic-rollback resilience
is complete. The owner's decision and the code are of 2026-10-22; this entry was
written on 2026-10-23 (clock dates).

- **What this release touches.** The Panel's compiled bundle registry
  (`bundleDefinitions` in `cmd/panel/bundles.go`): "PostgreSQL + phpPgAdmin" and
  "MariaDB + phpMyAdmin" replace the one-component database bundles and their
  add-ons (ids kept, name codes changed); the web server and PHP-FPM a tool runs
  on are prerequisites that reuse a role; the Panel sends `none` instead of
  `verify`. The Panel's version short form
  (`upstreamPackageVersion`, a Debian "really" version), derived when the answer is
  built. The web interface: the chips' names, the installed bundle's dialogue
  (each part's state and version, no Verify), the page's reading of the bundle
  answer (an id the answer does not carry is left out instead of refusing the
  list; an older Panel's `verify` is accepted and draws no button), a single
  runtime version that ends in an ellipsis with its full text as the tooltip. The
  release sequence moves 100 to 101.
  It does **not** touch the Agent, any Agent job kind or RPC, the updater
  (`update.sh`, `get.sh` beyond its pins, the system update worker, rollback and
  recovery), any role, the schema or polling. Therefore **no native record is
  made** for this release, by the owner's instruction of 2026-10-16.
- **Owner independence (D-022): unchanged.** Bundles are shortcuts over catalogue
  components installed through native packages; nothing a bundle installs depends
  on the panel to keep running, and nothing is removed by a bundle.
- **Recovery behaviour (D-033, D-024): unchanged.** A bundle install is still one
  ordinary component install at a time, each after the previous one has ended with
  a fresh scan; the first failure stops the sequence with its reason, the failed
  component's own guidance stays on screen, and Continue installs only what is
  missing. Nothing installed is removed. An installed bundle that is not verified
  says which part is not running, who acts and how it resumes (start the part from
  its row, or Rescan). **Installed-panel update path: unchanged**; the owner starts
  every installed-panel update from the panel's own update screen.
- **Access gates.** Unchanged: the bundle answer and the component installs keep
  their existing authorisation; no route was added.
- **Schema, version transition and recovery.** Schema 44, no migration; nothing new
  is persisted. *alpha.100 to alpha.101:* stored scans are read as before, and the
  short form of a "really" version is correct at once because it is derived when
  the answer is built; a link to `db.postgresql` or `db.mariadb` lands on the same
  bundle, which now holds its tool. *alpha.101 back to alpha.100* (for example
  after a rollback): alpha.100's own registry and dialogue return (one-component
  database bundles, the add-ons, Verify); an alpha.101 page still open in a
  browser reads alpha.100's answer, names its one-component bundles by their
  components (it has no words for the retired name codes) and draws no button for
  `verify`.
  **Known, harmless downgrade behaviour:** nothing is lost or needs repairing; the
  components themselves are untouched. Not measured on an installed server.
- **Evidence and open.** On the candidate tree: the Go tests (the registry
  contract test enforcing the owner's rule; Boston-, Frankfurt-, Apache- and
  Arch-shaped bundle tests; the removal-impact test naming the merged bundles;
  the short-form tests with real Debian and Ubuntu version strings) and the web
  tests (the ready-bundle mounted and contract tests, the version cell tests, the
  removal dialog tests with the new names). Results: the Go tests of the Panel and the internal packages in the `CelikPanel-S2-Debian` guest passed on the final tree: 7,199 passed, 44 skipped, 0 failed in 64 packages (gofmt and vet clean; a frontend contract test that still required the withdrawn Verify wiring was corrected first); the web tests passed: 1,745 of 1,745; the build passed with every bundle budget unchanged. Browser inspection (batches 19 and 20 with the alpha.101 registry; 1440 px and 390 px, English and Turkish, light and dark): the Boston- and Frankfurt-shaped strips, Boston's PostgreSQL + phpPgAdmin plan and its install (step 2 of 2 is phpPgAdmin), Frankfurt's installed dialogues and one with MariaDB stopped, and the Dashboard card; one defect was found and fixed (the version ran into the dot after the state word; it is now set apart in mono) and the screens were looked at again; no raw codes, no English on the Turkish page, no horizontal overflow. The screenshots were deleted. The release sequence policy contract passed in Git
  Bash; the download portal and signed release manifest contracts passed in the
  `CelikPanel-S2-Debian` guest. Component and mounted tests do not establish
  native behaviour. **Nothing was measured on an installed server.** Open: whether
  the bundles move to a data catalogue is left to the owner; the D-036 item stays
  open for Frankfurt until the corrected short form is seen there; everything the
  alpha.90 to alpha.100 entries leave open stays open. Installed panels are updated
  only by their owners, from the panel's own update screen. P0.1 to P0.5 stay
  partial.

### Publication of v0.1.0-alpha.101 (no code change in the publication; invariants 2 and 6; D-022; D-024; D-025; D-034; D-036; 2026-10-22)

D-025 invariants 2 (evidence has a meaning and a lifecycle: unknown is not
absent, empty or success) and 6 (readiness, progress and access remain
independent); D-022; D-024; D-034; D-036. **No P0 item is closed or advanced.**
P0.1 to P0.5 stay partial and every open acceptance item stays open. This entry
records one release; it changes no code, schema or recovery behaviour.
2026-10-22 (UTC) is the date of everything in it; the release commit carries
2026-10-23T01:34:29+03:00, the same instant as 22:34:29Z.

- **Publication.** All steps were done by the release preparer under the owner's
  standing instruction; installed-panel updates are the owner's only. Pull request
  #240 merged as `f860053bea4772f008337238e5787c857fbb5efb` (author Mehmet Ömer
  Efe Çelik); the pre-release `v0.1.0-alpha.101` was published at
  2026-10-22T23:13:34Z. Before the publication the preparer checked the assets:
  archive SHA-256 `6de8f594705e22250c56a6c45fe6a2b10c6c1e7db270eeb706878f3069c5f549`,
  66,346,084 bytes; the checksums, the manifest and the archive members; the
  manifest's signature, verified with the release key (SHA-256 `7eadeb0b…c68bb`);
  the content guards; `get.sh` pins 101; the policy says 101 after 100; the
  interface bundle `app-EnAd5I-6.js`. The portal package was built twice
  byte-identical and accepted by the promoter's extract and normalize step; the
  portal was published at about 23:22Z: committed, public verification 26 of 26,
  and read from outside afterwards (`latest.txt` v0.1.0-alpha.101, `latest.json`
  sequence 101 with commit `f860053…`). Checked by the preparer; reported by the
  preparer, not recorded in a file here.
- **Native record.** None for the publication, and none for alpha.101, by the
  owner's instruction of 2026-10-16 and because no updater mutation path or schema
  file changed. alpha.101's code is covered by component, mounted and mock-browser
  tests only (see its candidate entry above).
- **Installed panels.** The owner had looked at both Boston and Frankfurt on
  alpha.100. alpha.101 is on no installed server yet and nothing from it had been
  reported when this was written, and none should be inferred (invariant 6: the
  publication of a release is not the state of any server).
- **Schema or version transition.** None: schema 44; the release sequence moved
  100 to 101 in the release preparation. **Recovery behaviour.** Unchanged by the
  publication and by alpha.101.
- **Open, left for a later release.** (1) Nothing from alpha.101 is measured on an
  installed server; the owner's observation of alpha.101 after he updates is still
  to come, and the D-036 item stays open for Frankfurt until the corrected short
  form is seen there. (2) The setup plan's contact-email requirement applies to
  every server plan; that is left for a decision. (3) Whether the bundles move to a
  data catalogue is left to the owner. None of them changes a P0 item.
- **Open, carried over.** Everything the alpha.101 candidate entry and the alpha.90
  to alpha.100 entries leave open.

### Candidate v0.1.0-alpha.102 (the installer checks the administrator's email with the certificate contact rule; no Agent, updater or schema change; invariants 1 and 3; D-021 amendment; D-022; D-024; D-025; 2026-10-23)

D-025 invariants 1 (the owner retains authority: stored addresses of existing
installations are neither re-validated nor rewritten, and the owner's decision
keeps the contact email mandatory) and 3 (stop the unsafe action at its actual
boundary: an address the certificate request would refuse is now refused where it
is first given, at the interactive prompt or by the validate-only check that runs
before anything is installed, instead of at Server setup after the installation).
The P0.1/P0.2 area (truthful, actionable state) is touched. **No P0 item is closed
or advanced**; P0.1 to P0.5 stay partial and every open acceptance item stays
open. This entry is not a claim that the native update and automatic-rollback
resilience is complete. The owner's decisions and the code are of 2026-10-23.

- **What this release touches.** The Panel's create-administrator path
  (`cmd/panel/admin_cli.go`): the interactive prompt, the strict credentials
  parser and the validate-only mode use `mutationpayload.CanonicalContactEmail`,
  and the address is stored in that canonical form, as the own-email change
  stores it. One refusal sentence in `install.sh`'s first-administrator
  preflight, which is reached only on an installation (it returns at once in the
  updater's apply-only mode). The release sequence moves 101 to 102 with the
  pins. It does **not** touch the Agent, any Agent job kind or RPC, the updater
  (`update.sh`, `get.sh` beyond its pins, the system update worker, rollback and
  recovery), any role, the web interface, the schema or polling. Therefore **no
  native record is made** for this release, by the owner's instruction of
  2026-10-16.
- **Order of checks (verified in `install.sh`).** The credentials file is read
  and checked by the candidate panel's validate-only mode inside
  `preflight_first_administrator_admission`, which runs before any package,
  product, trust or service change (after the root, platform and
  signed-trust-lock preflights). The interactive prompt runs in
  `ensure_first_administrator`, after the installation, as before; it asks again
  rather than stopping.
- **Owner independence (D-022): unchanged.** The check concerns the panel's own
  user record; no hosted service is configured differently.
- **Recovery behaviour (D-024): improved guidance, same path.** A refused
  credentials file stops the installation before anything is installed, leaves the
  file untouched and says what to correct and that the same command is run again;
  a refused interactive answer is asked again. An older installation with an
  address the certificate request would refuse keeps the Server setup blocker and
  its "Open My account" link. **Installed-panel update path: unchanged**; the
  owner starts every installed-panel update from the panel's own update screen.
- **Access gates.** Unchanged; no route was added. No other path creates an
  administrator-role account (the account API refuses administrator targets, team
  members are customer-role additional users that cannot open server setup, a
  control-plane restore brings the archive's administrators unchanged).
- **Schema, version transition and recovery.** Schema 44, no migration; nothing
  new is persisted. *alpha.101 to alpha.102:* no stored address is touched.
  *alpha.102 back to alpha.101* (for example after a rollback): alpha.101's
  weaker installer check returns; addresses stored by alpha.102 stay valid for it.
  Nothing is lost or needs repairing.
- **Evidence and open.** On the candidate tree: Go tests of the prompt (it takes
  exactly what the validator takes), the strict parser, the create path (refusal
  before any database change, canonical storage, an existing administrator
  unchanged on refusal), the validate-only mode (an error naming the field, no
  value) and the credentials-file create path. Passed on the final tree in the `CelikPanel-S2-Debian` guest (the Panel and the internal packages, 45-minute limit, CGO off): 7,219 passed, 44 skipped, 0 failed in 64 packages (2,921 top-level tests); gofmt and go vet clean. In a fresh clone in the `archlinux` guest the release sequence policy ("101 -> 102; historical bootstrap sequence 101"), download portal, signed release manifest, bootstrap update, first-install signed trust, fresh-install entry boundary and install localization contracts passed, and the offline release-recovery harness passed (1,109 tests, 1 skipped), run because `install.sh` changed; the Go toolchain contract passed in the `CelikPanel-S2-Debian` guest (it refuses the `archlinux` guest's Go 1.27 by design, as only the pinned 1.26.5 is accepted). No fixture needed changing: every sample administrator address in the shell and harness fixtures already passes the rule. Component
  tests do not establish native behaviour. **Nothing was measured on an
  installed server or a real first installation.** Open: the owner's Beta 1 clean
  reinstall of both servers is the upcoming acceptance step for the first-install
  path, not a shipped claim; the certificate authority may still refuse an address
  at a domain that is not public; everything the alpha.90 to alpha.101 entries
  leave open stays open. Installed panels are updated only by their owners, from
  the panel's own update screen. P0.1 to P0.5 stay partial.

### Publication of v0.1.0-alpha.102 (no code change in the publication; invariants 2 and 6; D-021 amendment; D-022; D-024; D-025; 2026-10-23)

D-025 invariants 2 (evidence has a meaning and a lifecycle: unknown is not
absent, empty or success) and 6 (readiness, progress and access remain
independent); D-021 amendment; D-022; D-024. **No P0 item is closed or advanced.**
P0.1 to P0.5 stay partial and every open acceptance item stays open. This entry
records one release; it changes no code, schema or recovery behaviour.
2026-10-23 (UTC) is the date of everything in it; the release commit carries
2026-10-23T12:08:45+03:00, the same instant as 09:08:45Z.

- **Publication.** All steps were done by the release preparer under the owner's
  standing instruction; installed-panel updates are the owner's only. Pull request
  #242 merged as `085cc400131072f3bcda81b560bfcf98dad47f03` (author Mehmet Ömer
  Efe Çelik); the pre-release `v0.1.0-alpha.102` was published at
  2026-10-23T09:50:14Z. Before the publication the preparer checked the assets:
  archive SHA-256 `84d281de4cd983f7fb1c1ab4097ccecdd07397ec99870c053d98afbb07cc2753`,
  66,350,990 bytes; the checksums, the manifest and the archive members; the
  manifest's signature, verified with the release key (SHA-256 `7eadeb0b…c68bb`);
  the content guards; `get.sh` pins 102; `install.sh` is the tag's; the policy
  says 102 after 101; the Panel binary carries the new installer email message.
  The portal package was built twice byte-identical and accepted by the
  promoter's extract and normalize step; the portal was published at about
  10:02Z: committed, public verification 26 of 26, and read from outside
  afterwards (`latest.txt` v0.1.0-alpha.102, `latest.json` sequence 102 with
  commit `085cc40…`). Checked by the preparer; reported by the preparer, not
  recorded in a file here.
- **Native record.** None for the publication, and none for alpha.102, by the
  owner's instruction of 2026-10-16 and because no updater mutation path or schema
  file changed. alpha.102's code is covered by component and shell-contract tests
  and the offline release-recovery harness only (see its candidate entry above).
- **Installed panels.** The owner last observed Boston and Frankfurt on
  alpha.100. alpha.101 and alpha.102 are on the portal; no installed server is
  known to run either yet, nothing from alpha.102 had been reported when this was
  written, and none should be inferred (invariant 6: the publication of a release
  is not the state of any server).
- **Schema or version transition.** None: schema 44; the release sequence moved
  101 to 102 in the release preparation. **Recovery behaviour.** Unchanged by the
  publication and by alpha.102.
- **Open, left for a later release.** (1) Nothing from alpha.102 is measured on
  an installed server or a real first installation; the owner's observation of
  alpha.102 after he updates is still to come, and the clean reinstall of both
  servers at Beta 1 is the upcoming acceptance step, not a shipped claim. (2) The
  certificate authority may still refuse an address at a domain that is not
  public. (3) Whether the bundles move to a data catalogue is left to the owner.
  The setup plan's contact-email item is closed by the owner's decision. None of
  these changes a P0 item.
- **Open, carried over.** Everything the alpha.102 candidate entry and the alpha.90
  to alpha.101 entries leave open.

### Candidate v0.1.0-alpha.103 (the update screen checks again when opened; a stopped update leaves the card full; no Agent, updater or schema change; invariants 2 and 6; D-035 amendment; D-022; D-024; D-025; 2026-10-23)

D-025 invariants 2 (evidence has a meaning and a lifecycle: with automatic
checks on, opening the update screen checks a known result older than ten
minutes again unless a stated condition holds it; whatever is offered is shown
with its age, and a failed, skipped, unanswered or unreadable check keeps the
known offer and says which it was) and 6 (readiness, progress and
access remain independent: a stopped update's open notice no longer hides the
offer, the earlier attempt and the readiness read, while the update lock that
holds Start is unchanged; no read starts a change). The P0.1/P0.2 area (truthful,
actionable state) is touched. **No P0 item is closed or advanced**; P0.1 to P0.5
stay partial and every open acceptance item stays open. This entry is not a claim
that the native update and automatic-rollback resilience is complete. The owner's
observations and the code are of 2026-10-23.

- **What this release touches.** The Panel's update discovery
  (`cmd/panel/system_update_discovery.go`): a new administrator-only read,
  `GET /api/v1/panel/update/discovery/refresh`, that runs the existing discovery
  when automatic checks are on and the known result is older than ten minutes,
  under the schedule's skip and write rules, bounded at 50 seconds; one gate so
  that the schedule, the "Check for updates" handler and the opening never run a
  release check side by side (`cmd/panel/system_update_handlers.go` takes it for
  the button, whose read is now bounded at 40 seconds like the schedule's); a
  scheduled check that waited reads its conditions again (it does not read right
  after a check completed within ten minutes and skips a start admitted
  meanwhile); the opening check and its save run on a context detached from the
  request, bounded at 50 seconds, so a completed read is kept when the browser
  leaves. The licence-lock exception admits the new read for administrators
  (GET only), as it admits the other update reads. The web update card, its
  shared discovery reader and the update provider's additive `stopped` value
  (`web/src/components/PanelUpdateCard.tsx`, `web/src/lib/panelUpdateDiscovery.ts`,
  `web/src/components/SystemUpdateOperation.tsx`). The release sequence moves 102
  to 103 with the pins. It does **not** touch the Agent, any Agent job kind or RPC,
  the updater (`update.sh`, `get.sh` beyond its pins, the system update worker,
  rollback and recovery), the start handler and its exact-target re-check, the
  browser's update lock, any role, the schema or the 12-hour schedule's timing.
  Therefore **no native record is made**, by the owner's instruction of
  2026-10-16.
- **Root cause of Boston's empty card.** The card hid its status line, the offer,
  the earlier attempt and its readiness read whenever the provider's `active` was
  true; `active` is the update lock (`systemUpdateMutationLocked`), and a failed
  terminal outcome holds it until acknowledged (`terminalBlocks`). The sidebar and
  the Settings item read the stored discovery directly, so they kept saying
  "Update available". The provider now also says when the followed request ended
  unchanged or verified back (`failedUpdateGuidance` state `unchanged` or
  `rolled_back`); the card treats that as not in progress and shows the offer, the
  attempt with its cause and the package-manager line, with Start held and the
  reason at the top of the card. The lock is not relaxed.
- **Owner independence (D-022): unchanged.** A failed or skipped check blocks
  nothing; the panel and hosted services work as before; with automatic checks off
  opening the screen contacts nothing.
- **Recovery behaviour (D-024).** Verified failure, unmet condition and unknown
  result stay apart on the card ("Last automatic check: … — could not get a
  verified answer …"; "Not checked again on opening: …"; "… did not answer in
  time, so its result is not known."; and the read's own failure, "The check made
  on opening could not be read: the panel answered with an error or an unreadable
  reply."), each with the age of what is shown and that
  the owner can check now. A stopped update says who acts (the owner closes the
  notice and starts again when the package manager is free) and how work resumes
  (nothing starts by itself; the card's quiet re-read only reads). **Installed-panel
  update path: unchanged**; the owner starts every installed-panel update from the
  panel's own update screen.
- **Writes during an update.** The opening check never runs while the Panel
  admitted an update start in the last hour or while the server reports a change
  in progress, and its result is written by the existing rule (never while an
  update is admitted or running; kept in memory until an idle pass).
- **Schema, version transition and recovery.** Schema 44, no migration; the stored
  discovery record keeps its shape. *alpha.102 to alpha.103:* the stored record is
  read as before. *alpha.103 back to alpha.102* (for example after a rollback):
  the new read is gone and the card shows the stored result as alpha.102 did;
  nothing is lost or needs repairing.
- **Evidence and open.** On the candidate tree: the opening check (a stale result is checked again, a fresh one within ten minutes is not, automatic checks off make no Agent call, no check while an update was admitted or the host lock is held, a busy package manager does not hold it, a failed check keeps the offer, an unanswered Agent is a skip, a request that ends while waiting for the gate keeps nothing, a completed opening check is kept when the browser leaves, one release check at a time across the button, the openings and the schedule, a scheduled check that waited reads its conditions again (no read right after a completed check, a skip for a start admitted meanwhile), the button's read bounded at 40 seconds, administrators only, readable while the licence is locked); passed on the final Go tree in the `CelikPanel-S2-Debian` guest (the Panel and the internal packages, 45-minute limit, CGO off): 7,229 passed, 44 skipped, 0 failed (2,973 top-level tests), no package failed; gofmt and go vet clean; web 1,757 tests
  passed (mounted tests of the stale-then-newest offer, a fresh result, automatic
  checks off, failed/skipped/unanswered/unreadable checks, no check while an
  update is followed, Boston's stopped state consistent with the sidebar, the
  check after the stopped update's notice is closed, and the recorded cause on
  the attempt drawn from the notice) and the
  production build within its budgets; browser inspection batch 26 (40 states,
  EN/TR, light/dark, 1440/390; looked, fixed, looked again; loopback mock); in a
  fresh clone in the `archlinux` guest the offline release-recovery harness (1,109
  tests, 1 skipped) and the release sequence, download portal and signed manifest
  contracts passed. Component tests do not establish native behaviour. **Nothing
  was measured on an installed server**; the opening check has not run against a
  real Agent or the real release server. Open: Recorded gaps for a later release: (a) for a failed update whose
  notice is in an unknown, recovery or attention state, the card still shows only
  the version and the switch while the sidebar says "Update available" (holding
  Start is right; the card saying nothing is the gap); (b) the opening check is a
  GET with a side effect (one release read and a settings write), reachable by a
  top-level cross-site navigation of a signed-in administrator because the
  session cookie is SameSite=Lax; it is bounded to one completed read per ten
  minutes and has the same exposure as the existing `/update/check`; (c) the
  corner notice still covers part of the card on a wide screen while a stopped
  update's notice is open.
  Everything the alpha.90 to alpha.102 entries leave open stays open. Installed
  panels are updated only by their owners, from the panel's own update screen.
  P0.1 to P0.5 stay partial.

### Publication of v0.1.0-alpha.103 (no code change in the publication; invariants 2 and 6; D-035 amendment; D-022; D-024; D-025; 2026-10-23)

D-025 invariants 2 (evidence has a meaning and a lifecycle: unknown is not
absent, empty or success) and 6 (readiness, progress and access remain
independent); D-035 amendment; D-022; D-024. **No P0 item is closed or advanced.**
P0.1 to P0.5 stay partial and every open acceptance item stays open. This entry
records one release; it changes no code, schema or recovery behaviour.
2026-10-23 (UTC) is the date of everything in it; the release commit carries
2026-10-23T16:23:04+03:00, the same instant as 13:23:04Z.

- **Publication.** All steps were done by the release preparer under the owner's
  standing instruction; installed-panel updates are the owner's only. Before the
  pull request one independent review of the candidate found one must-fix (an
  open stop notice disabled the opening check across reloads) and smaller items,
  all fixed. Pull request #244 merged as
  `f780d5f08d0f295fbf7d249a853d9c130cd28779` (author Mehmet Ömer Efe Çelik); the
  pre-release `v0.1.0-alpha.103` was published at 2026-10-23T14:08:46Z. Before the
  publication the preparer checked the assets: archive SHA-256
  `8a065499b59764cbefbdbe1dc16cfe754b240d865f00191484f75ec2e4ae9a00`,
  66,351,430 bytes; the checksums, the manifest and the archive members; the
  manifest's signature, verified with the release key (SHA-256 `7eadeb0b…c68bb`);
  the content guards; `get.sh` pins 103; `install.sh` is the tag's; the policy
  says 103 after 102; the Panel binary carries the new opening-check route; the
  interface bundle is `app-DVVjTxvw.js`. The portal package was built twice
  byte-identical and accepted by the promoter's extract and normalize step; the
  portal was published at about 14:17Z: committed, public verification 26 of 26,
  and read from outside afterwards (`latest.txt` v0.1.0-alpha.103, `latest.json`
  sequence 103 with commit `f780d5f…`). Checked by the preparer; reported by the
  preparer, not recorded in a file here.
- **Native record.** None for the publication, and none for alpha.103, by the
  owner's instruction of 2026-10-16 and because no Agent, updater mutation path or
  schema file changed. alpha.103's code is covered by component and shell-contract
  tests and the offline release-recovery harness only (see its candidate entry
  above); component tests do not establish native behaviour.
- **Installed panels.** From the owner's screenshots of 2026-10-23: Frankfurt was
  updated by the owner from alpha.100 to alpha.102 successfully; Boston's update to
  alpha.102 stopped unchanged because the package manager was busy, and Boston
  still runs alpha.100 as far as is known. No installed server is known to run
  alpha.103, nothing from alpha.103 had been reported when this was written, and
  none should be inferred (invariant 6: the publication of a release is not the
  state of any server).
- **Schema or version transition.** None: schema 44; the release sequence moved
  102 to 103 in the release preparation. **Recovery behaviour.** Unchanged by the
  publication and by alpha.103 (the candidate entry above describes the
  alpha.103 to alpha.102 direction).
- **Open, left for a later release.** (1) The three known gaps recorded in the
  alpha.103 candidate entry above. (2) Nothing from alpha.103 is measured on an
  installed server or against the real release server; the owner's observation of
  alpha.103 after he updates from the panel's own update screen (including
  Boston's retry) is still to come, and the clean reinstall of both servers at
  Beta 1 is the upcoming acceptance step, not a shipped claim. (3) Whether the
  bundles move to a data catalogue is left to the owner. None of these changes a P0
  item.
- **Open, carried over.** Everything the alpha.103 candidate entry and the alpha.90
  to alpha.102 entries leave open.

### Candidate v0.1.0-alpha.104 (a removal never removes anything it did not name; PHP tools run on a chosen, proved PHP version; Agent removal path changed; invariants 1, 2, 3 and 6; D-037 amendment; D-022; D-024; D-025; D-029; D-036; 2026-10-23)

D-025 invariants 1 (the owner retains working services: a removal the owner asked
for must not take another component or stop a hosted tool without naming it; this
release was caused by exactly that on Frankfurt, where removing PHP-FPM 8.4 purged
phpMyAdmin and stopped webmail and phpPgAdmin), 2 (evidence has a meaning: the
package manager's own simulation is the evidence of what a removal takes; an
unknown or busy read stays unknown and never becomes "nothing else is affected"),
3 (the unsafe action is stopped at its boundary: the Agent refuses before any unit
is stopped or package removed, not the browser) and 6 (progress and readiness stay
truthful: a PHP tool whose PHP is missing is not "Installed"; a move is shown while
it runs and kept only after its proof). The P0.1/P0.2 area (truthful, actionable
state) is touched, and P0.5's concern (owner workloads keep running) is where the
incident sat. **No P0 item is closed or advanced**; P0.1 to P0.5 stay partial and
every open acceptance item stays open. This entry is not a claim that the native
update and automatic-rollback resilience is complete.

- **What this release touches.** *Agent:* every package removal
  (`cmd/agent/package_removal_plan.go`, `pkg_rpc.go`, `install_rpc.go`): apt is
  simulated three ways (purge without autoremove, with autoremove, and the
  pre-existing autoremove set) and the final explicit list once more, with the same
  arguments as the real `apt-get purge -y -o APT::Get::AutomaticRemove=false
  <list>`, repeated right before it, all under `packageOperationMu`; pacman's
  `-Rns --print` and its "breaks dependency" refusal; DNF stays unreachable. The
  uninstall plans before any unit is stopped. New read-only
  `Agent.ServiceRemovalPreviewV1` (never waits for the package lock; bounded at 25
  seconds, under the Panel's 30) and `Agent.PHPToolBindingsV1`; new host mutation
  `Agent.BindPHPToolV1` in its own `php_tool_bind` job and step claim. Webmail,
  phpMyAdmin and phpPgAdmin bindings (`php_tool_binding.go`): the generated nginx
  line is the truth (an owner's edit wins), remembered in
  `/var/lib/celikpanel-agent-private/php-tool-bindings.json`; regenerations keep the
  bound version and ensure the tool's extension packages; the lexical "newest
  socket" choice is gone; a CelikPanel-owned PHP check script
  (`/var/lib/celikpanel-php-check/check.php`) is served through each tool's own
  socket at `/__celikpanel_php_check/<tool>`, a path the Panel's proxies never
  forward. *Panel:* the removal read carries the simulation (`?package=` for one
  version); `GET /api/v1/service/php-tools`; `POST /api/v1/service/php-tools/bind`
  (request-identity guarded, one service change at a time, audited); uninstall
  `move_tools_to`; typed refusals; the scan stores each installed tool's binding.
  *Web:* the dialogs, the versions list, the not-ready row and the tool's PHP
  version card. The release sequence moves 103 to 104. It does **not** touch the
  updater (`update.sh`, `get.sh` beyond its pins, the system update worker,
  rollback and recovery), the schema, sites' PHP choice or any role.
- **Root cause (incident).** `removePackagesContext` ran `apt-get purge -y
  --auto-remove <packages>` with no preview: APT removes every package that depends
  on what is purged (phpmyadmin through php-mysql, the distribution's php-* meta
  packages) and every automatically installed package left unused, system-wide.
  The dialog's promise covered only sites. Separately, `detectFPMSocket` chose the
  lexically last `/run/php/php*-fpm.sock` for webmail and the database tools on
  every regeneration, so the tools' PHP version was never a decision; the three
  configurations still named `php8.4-fpm.sock` when 8.4 was removed.
- **Owner independence (D-022).** Native configuration stays the truth: the tool's
  nginx line is read, an owner's edit is kept; nothing moves a tool without the
  owner's explicit choice; a removal that would take an owner's package is refused
  instead of performed. The check script and the record are CelikPanel's own files.
- **Recovery behaviour (D-024).** A refused removal changes nothing and names what
  is in the way and the next action; a failed simulation and a changed answer are
  their own refusals (REMOVAL_SIMULATION_FAILED, REMOVAL_PLAN_CHANGED); an answer
  that changes after units were stopped is reported as a partial change
  (MutationApplied). A move that fails its proof restores the previous
  configuration byte for byte, reloads nginx and says so (PHP_TOOL_PROBE_FAILED,
  `restored`); if the restore itself fails, the server administrator is named with
  the file. A "move, then remove" stops at the first failed move: moved tools stay
  on their verified version, the failed one is put back, the rest are untouched,
  and the version is not removed. **Installed-panel update path: unchanged**; the
  owner starts every installed-panel update from the panel's own update screen.
- **Schema, version transition and recovery.** Schema 44, no migration; the scan
  record gains an additive `php_binding` field. *alpha.103 to alpha.104:* nothing
  moves; each tool's binding is read from its existing nginx line (Frankfurt:
  8.4); the record file is written the first time a tool is configured or moved.
  Configurations regenerated by alpha.104 carry the PHP check location. *alpha.104
  back to alpha.103* (for example after a rollback): alpha.103 ignores the record
  and the check location; its next regeneration would again choose the lexically
  last socket (alpha.103's behaviour); the check script stays harmless and unused.
- **Review corrections (same candidate, after an independent review).** Invariant
  1 and 3: the Panel asks the Agent's read-only removal check for the same package
  before moving any tool and moves nothing unless it answered "checked" with
  nothing else to take (REMOVAL_CHECK_UNAVAILABLE / REMOVAL_WOULD_REMOVE_OTHERS);
  once tools moved, every non-removal answer carries them
  (REMOVAL_UNKNOWN_AFTER_MOVES for a lost Agent answer) and the components are
  scanned again; `/api/v1/service/uninstall` is request-identity guarded (D-029)
  with a limit covering three moves and the removal. The removal plan is simulated
  again before the units stop and once more after; a change after the stop puts back
  each unit's recorded enabled/active state (alias names by their real unit) (PLAN_CHANGED means nothing changed; a failed restart is a
  partial change). Orphan extras that are PHP extension packages of another
  version, and pre-existing orphans, are left alone (no false refusal). Installs
  (`installPackagesContext`, the pinned install) simulate their exact arguments and
  refuse any removal. Invariant 2 and 6: a failed move carries a structured cause
  (`missing_extensions`, `wrong_version`, `http_status`, `nginx_rejected`, …)
  translated on the screen, unknown kinds quoted; restore wording names the step
  that failed; a gateway's page in place of an answer is "unknown"; "no other
  version" is said only when the versions were read; each binding carries
  `extensions_present` (package presence, not proof of load) and the row says "Not
  ready" when it is false. D-022: a database tools or webmail configuration changed
  beyond CelikPanel's own forms (every form since alpha.1; an empty file counts as
  its own) is not regenerated
  (PHP_TOOL_CONFIG_OWNER_EDITED); the tools configuration is written atomically and
  restored from a snapshot with its mode and owner. A remembered binding whose
  version is gone is not used. Another tool's PHP problem after a tools install is
  a warning (`php_tool_problems`), not a failed install. Schema unchanged; the
  additive fields (`cause`, `extensions_present`, `tool_problems`) are ignored by
  alpha.103.
- **Evidence.** Agent package in a clean mount namespace: 4,709 passed (1,864
  top-level), 29 skipped, 0 failed. Panel and internal packages (45-minute limit,
  CGO off): 7,239 passed, 44 skipped, 0 failed, 64 packages; gofmt and go vet clean.
  Web 1,783 passed; build within its budgets. Browser batch 27 (17 states × 8
  configurations, including the review states; looked, fixed, looked again). Fresh
  clone in `archlinux`: the sequence (103 → 104), portal and manifest contracts and
  the offline release-recovery harness (1,109 tests, 1 skipped). **Real system, two
  disposable Debian 13 VMs (QEMU/KVM)**, the build-tagged Agent test from a fresh
  clone of the candidate branch (each archive's `evidence/commit.txt`). First run:
  the Frankfurt removal refused with phpmyadmin and phppgadmin named and the
  package set unchanged; a clean removal removed exactly the simulated list;
  phpPgAdmin moved to PHP 8.5 and proved; a move whose proof failed restored byte
  for byte ([evidence](../deploy/e2e/removal-safety/alpha104-debian13-20261023/README.md),
  archive SHA-256 `617147598c5cdbb67e2356aa1cc486a1c649837433c142101933d6c536982ec1`;
  two earlier runs failed and are recorded there: the page alone did not prove the
  extensions, and old nginx workers answered right after a reload). Second run,
  after the review, on the final Agent code: the same two removals; Roundcube
  installed by the Agent's own code and answering on 8.4; webmail moved to 8.5,
  proved, moved back, and a failing proof (intl off for 8.5's FPM) refused with the
  cause `missing_extensions`/intl and restored byte for byte; the Agent's real
  uninstall of PHP-FPM 8.4 refused with REMOVAL_TOOLS_BOUND, the package set
  unchanged and php8.4-fpm active
  ([evidence](../deploy/e2e/removal-safety/alpha104-review-debian13-20261023/README.md),
  archive SHA-256 `8f9dca047f4412fa1196269ca02a199ac740bcb879b6846aa57b892492a44ce2`).
  Component tests and two virtual machines do not establish behaviour on installed
  servers.
- **Open.** Nothing measured on an installed server; pacman's removal and
  install-guard paths by component tests only, DNF unreachable; the Panel's
  "move, then remove" request, the browser and the Agent RPCs were not part of the
  VM runs; "Not ready · missing extensions" reads package presence (a PHP that has
  the packages but does not load an extension is found by a move's proof).
  Everything the alpha.90 to alpha.103 entries leave open stays open. P0.1 to P0.5
  stay partial.

### Candidate v0.1.0-alpha.105 (bundles show and let the owner choose versions; tools proved on first install; unexpected installs shown first; Agent install path changed; invariants 1, 2, 3 and 6; D-034 amendment; D-022; D-024; D-025; D-029; D-033; D-036; 2026-10-24)

D-025 invariants 1 (the owner retains working services and his choice: an install
must not bring another PHP, a second web server or a database server without naming
it), 2 (evidence has a meaning: the package manager's own simulation is the evidence
of what an install brings; a read that fails or is busy stays "could not be
checked"), 3 (the unsafe action is stopped at its boundary: the Agent checks again
under the package lock right before installing and refuses an unconfirmed notable
package) and 6 (readiness stays truthful: a tool whose proof fails is "Not ready",
not "Installed"). **No P0 item is closed or advanced**; P0.1 to P0.5 stay partial
and every open acceptance item stays open. This entry is not a claim that the
native update and automatic-rollback resilience is complete.

- **What this release touches.** *Agent:* the install path. Installs run under a
  simulation guard (APT `-s`, pacman `--print`; DNF unreachable) that refuses a
  notable package the request did not confirm. New read-only
  `Agent.ServiceInstallPreviewV1` (no step claim; never waits for the package
  lock). New `Agent.ProvePHPToolV1` with its own step claim, run inside the tool's
  own install job; on a first install it may fall back to another installed PHP
  through the verified alpha.104 move. EnableRepo, InstallService and
  ConfigureDBTools keep their work in helpers that run under the held step.
  *Panel:* `GET /api/v1/service/install-preview`; install request fields
  `php_version`, `check_installs`, `confirmed_installs` (in the running operation
  only). *Web:* the bundle dialogue's versions, Change, warnings, refusals and the
  confirmation; the component install dialogue's confirmation. *CI:* the "Panel
  race — Server setup" shard split into "(1/2)" and "(2/2)" (54 and 70 tests),
  timeout unchanged. It does **not** touch the updater (`update.sh`, `get.sh`
  beyond its pins, the system update worker, rollback and recovery), the schema or
  any role; the release-recovery harness was not run because no update file
  changed.
- **Owner independence (D-022).** Native configuration stays the truth; the
  recommended version is marked, never forced; the owner may go ahead past a
  warning. No new repository is added.
- **Recovery behaviour (D-024).** A refused install changes nothing and names the
  packages and the next action (confirm, or choose another PHP version). A failed
  proof leaves the tool installed and "Not ready" with the cause and the next
  action (choose a PHP version in Manage). A failed fallback move puts the previous
  configuration back. Every install is checked on the server; a resumed install
  restores the PHP version and the confirmed names from its operation record
  (`operation_data`, no schema change) and is checked again. **Installed-panel update path: unchanged**; the owner starts
  every installed-panel update from the panel's own update screen.
- **Schema, version transition and recovery.** Schema 44, no migration; the
  release sequence moves 104 to 105. *alpha.104 to alpha.105:* nothing moves or is
  installed by the update; tools already installed keep their binding. A failed
  install proof is recorded in a new Agent file
  (`/var/lib/celikpanel-agent-private/php-tool-proofs.json`, version 1) and cleared
  by a later proof that passes. *alpha.105 back to alpha.104:* alpha.104 does not
  read that file, so such a tool reads by alpha.104's rule; installs return to the
  alpha.104 guard (an install never removes a package).
- **Evidence.** Agent 4723 passed, 29 skipped (in a clean mount namespace); Panel and internal packages
  7243 passed, 44 skipped; web 1796 passed, and the production build within its budgets. **Real system, one disposable Debian 13 VM
  (QEMU/KVM)**, the build-tagged Agent test from the candidate branch: phpMyAdmin
  alone on a bare PHP 8.3 was simulated to bring PHP 8.4's packages and its
  unconfirmed install was refused with nothing installed; PostgreSQL + PHP-FPM 8.3
  + phpPgAdmin had no notable package, installed with no `php8.4-*` or `apache2*`
  package, and phpPgAdmin was proved on 8.3; a PHP version without an FPM package
  was refused; with pgsql off for 8.3's FPM, a repair proof failed with the cause
  and did not move, while a first-install proof fell back to 8.4 and was proved
  ([evidence](../deploy/e2e/bundle-versions/alpha105-debian13-20261024/README.md),
  archive `cp-a105-evidence.tar.gz`, SHA-256
  `183e4275b0a5811e3b7330f969965fdef03157d5696a6e836356829361d1f2f8`). The VM ran
  as an overlay of the reusable base image
  `/var/tmp/cp-base-images/debian13-base.qcow2` in the `archlinux` WSL guest (built
  2026-10-24; nginx and the vendor PHP repository configured, no PHP; SHA-256
  `e1c1173b677dcd4b19686241d3980804200106b6844868e9a0d55b4d4453caec`), kept for
  later releases. Component tests and one virtual machine do not establish
  behaviour on installed servers.
- **Open.** Nothing measured on an installed server; pacman's preview by component
  tests only, DNF unreachable; the Panel's preview route, the browser dialogue and
  the bundle sequence were not part of the VM run; Apache as a notable install by
  component tests only. Where no window lists the packages (Server setup, mail
  profiles, a version added, Repair) a notable install is refused, not confirmed.
  The Apache rule knows Debian's and Ubuntu's names only; pacman's check is not the
  real `-Syu` transaction.
  Everything the alpha.90 to alpha.104 entries leave open stays open. P0.1 to P0.5
  stay partial.

### Candidate v0.1.0-alpha.106 (a removal says which version and leads with the answer; web only; invariant 2; D-037 amendment; D-024; 2026-10-24)

D-025 invariant 2 (evidence has a meaning): a refused removal is said as a refusal
first and never described as what it would take; the package manager's list stays
under Details. **No P0 item is closed or advanced**; P0.1 to P0.5 stay partial and
every open acceptance item stays open. UI only: no Agent or Panel change, no schema
or sequence transition beyond the release sequence (106; schema 44). Recovery
behaviour is unchanged: a refused removal changes nothing and offers Close; a read
that fails still never holds the removal, and the Agent checks again when Remove is
pressed. Evidence: web 1805 tests passed (mounted dialog tests for the version
question, the refused whole removal and the refused version), the production build
within its budgets, and a browser look (EN and TR, 1440 and 390, light) on a mock.
Not measured on an installed server.

### Candidate v0.1.0-alpha.107 (versions, use and security of every component; Agent repository, package and install paths; schema 44 to 45; invariants 1, 2 and 4; D-038; D-022; D-024; 2026-10-24)

D-025 invariant 1 (the owner's services run without the panel): every file this
release writes on the host is native configuration the operating system reads on
its own and the owner can remove (`/etc/apt/preferences.d/celikpanel-<id>.pref`,
`/etc/apt/apt.conf.d/52celikpanel-vendor-origins`); an edited one is kept and
named, never rewritten; automatic updates are never switched off. Invariant 2
(evidence has a meaning): unknown stays unknown on every new card (updates,
restarts, support dates, operating-system release); a refused install names the
packages. Invariant 4 (no silent move): versions, application accounts and
webmail move only on request, proved, and put back otherwise.

- **Agent changes.** Vendor repositories are confined only by the owner's
  confirmed action from the repository card (the plan, its SHA-256 and the
  `apt-get -s upgrade` difference shown first; a file the owner deleted is never
  rewritten; review of 2026-10-24); a plain
  install with a vendor repository takes the distribution's exact default
  package; the install guard classifies upgrades and refuses a vendor
  replacement of a distribution package; PostgreSQL and MariaDB are removed, not
  purged; new read-only RPCs for updates, restarts, Node.js patches and the
  operating-system facts; new confirmed mutations, each in its own service
  mutation job (repository confinement, the updates drop-in, the webmail update,
  an application's file owner move, which stops the application and changes
  owners only through its directory opened as a root).
- **Schema 44 to 45.** Migration 045 adds `audit_logs.details` (JSON, at most
  8 KiB) and `sites.app_run_as` (`site`, `web` or NULL), both nullable and
  additive. An alpha.106 Panel refuses ledger 45, so recovery to it is the
  pre-update snapshot restore; the release-recovery harness pins migration 45
  and its schema digest. The operating-system record is a `panel_settings` row.
- **Recovery.** The webmail update archives the tree and database first, swaps
  atomically and swaps back byte for byte when webmail does not answer; a Node.js
  move or an application account move puts the unit (and the files) back; a
  confinement that cannot be written refuses the enable with nothing published;
  a drop-in whose text changed after confirmation is refused.
- **Evidence.** Agent, Panel and internal packages, the release-recovery harness
  pins and web tests (counts in the release notes); a browser look (EN and TR,
  1440 and 390, light) on a mock; one real-system run on a disposable Debian 13
  virtual machine
  ([deploy/e2e/d038/alpha107-debian13-20261024](../deploy/e2e/d038/alpha107-debian13-20261024/README.md)),
  plus a second short run after the review for the owner's confinement (archive
  SHA-256 `6a360711…24f72f7`). Not measured on an installed server; a Panel
  restart was not part of the VM runs; pacman and DNF paths by component tests
  only. **No P0 item is closed or advanced**; P0.1 to P0.5 stay partial and every
  open acceptance item stays open.

### Candidate v0.1.0-alpha.108 (two lanes, PostgreSQL majors side by side, the owner's alpha.107 findings; Agent repository, install, PHP tool and PostgreSQL paths; schema 45 to 46; invariants 1, 2 and 4; D-038 amendment; D-022; D-024; 2026-10-25)

D-025 invariant 1 (the owner's services run without the panel): a vendor
repository is enabled only together with its confinement and its origin in the
operating system's own automatic updates, so its packages are patched without the
panel; every file is native apt configuration the owner can remove; nothing the
owner wrote is rewritten, and nothing already enabled is switched off. PostgreSQL
clusters are postgresql-common's own clusters, each on its own port, run by the
operating system. Invariant 2 (evidence has a meaning): a key's expiry is the
newest valid self-signature's, and "apt no longer accepts" is said only when apt
reported it; a PHP tool's failed proof names its own cause; a database move is
proved by every table's row count; unknown stays unknown. Invariant 4 (no silent
move): a database's record and a site's stored host and port change only on the
owner's separate confirmation after the proof, reversibly until the source is
dropped; the panel's tools stay on the distribution's PHP by default.

- **Agent changes.** Agent.VendorLanePlanV1 (read only) and Agent.EnableVendorLaneV1
  (`vendor_lane` job): confinement, origin, then source, confirmed by one plan
  digest; a failed first enable takes back what it wrote; automatic updates off
  refuse a first enable. The repository record keeps what stays installed from a
  disabled repository. The key's validity is read packet by packet. The PHP check
  file is written 0755/0644 under the unit's umask and repaired by a proof
  (`php_tool_prove` job; a same-version bind only proves). PostgreSQL: a clusters
  read, a port change with proof and rollback (`pg_cluster_port`), a database copy
  with row-count proof (`pg_database_copy`), a source drop (`pg_database_drop`),
  and a removal refused while a cluster holds databases. Removal previews add the
  system's own traces (read only, bounded).
- **Schema 45 to 46.** Migration 046 adds `database_servers.cluster` (nullable;
  NULL in every old row means the cluster on that record's port) and the table
  `postgresql_database_moves`. An alpha.107 Panel refuses ledger 46, so recovery to
  it is the pre-update snapshot restore; the release-recovery harness pins
  migration 46 (ledger `6ae06313…`, schema `b5b65789…`). The offered-versions
  choice is a `panel_settings` row.
- **Recovery.** A lane step that cannot be written leaves a fresh repository
  without its source; a port change that does not answer puts the old file back,
  restarts and proves it; a copy that fails or does not prove is removed with the
  roles it created, and the source is never touched; a lost answer is read back,
  never resent.
- **Evidence.** Agent 4822 passed, 29 skipped; Panel and internal packages 7945
  passed, 45 skipped, 0 failed; web 1906 passed; the release-recovery harness pins
  migration 46; a browser look (EN and TR, 1440 and 390, light) on a mock; one
  real-system run on a disposable Debian 13 virtual machine
  ([deploy/e2e/d038/alpha108-debian13-20261025](../deploy/e2e/d038/alpha108-debian13-20261025/README.md),
  archive SHA-256 `effaf7ce…a1604698`), whose first run found a PGDG major installed
  without its cluster, fixed in this release. Not measured on an installed server; a Panel
  restart was not part of the VM run; pacman and DNF paths by component tests
  only; Ubuntu 24.04 by the real package's page fixtures, not a VM run.
  **No P0 item is closed or advanced**; P0.1 to P0.5 stay partial and every open
  acceptance item stays open.

### Candidate v0.1.0-alpha.109 (the webmail update as a durable operation from older configurations; webmail's interface held back on the panel's origin; install confirmations; Agent webmail update and PHP tool proof paths; no schema change; invariants 1, 2 and 6; D-022; D-024; D-038; 2026-10-26)

D-025 invariant 2 (evidence has a meaning): a webmail update's outcome is recorded
in the panel's operation record and read back by the screen; an answer that did not
arrive is said as unknown, and a panel restart during the update is reconciled read
only from the installed version, never by starting it again. The proof requires the
check, the login page and its stylesheet as CSS. Invariant 1 (the owner's services
run without the panel): the check location is added only to a configuration in
CelikPanel's own form, keeping its addresses and sockets; nginx validates it; an
owner-edited file is refused with the reason (D-022). Invariant 6 (one change at a
time): the update holds the service mutation lock and its agent lease until its
row is terminal; the same request id returns the same operation.

- **Agent changes.** Before `Agent.UpdateRoundcubeV1` changes anything, and before a
  PHP tool's proof, the check script and its nginx location are put in place
  (`CONFIG_OWNER_EDITED` stops the update with nothing changed). The response says
  whether the previous tree answered after a put-back. The webmail proof fetches the
  stylesheet the login page names (`asset_unreadable`).
- **Panel changes.** `POST /api/v1/service/roundcube/update` records a
  `webmail_update` service operation and returns 202; the work runs on a context
  detached from the request; `GET` adds `last_update` and `webmail_ready`. Webmail on
  the panel's origin keeps the panel's strict policy (`script-src 'self'`,
  `X-Frame-Options: DENY`), so its interface does not render there by design until
  it has its own origin; an interrupted update says "updated" only after the
  read-only `Agent.WebmailProofV1` passes.
- **Schema.** None (46): the existing `service_operations` table.
- **Recovery.** A failed proof puts the previous tree back byte for byte (as since
  alpha.107); a refused check location puts the previous nginx file back; an
  interrupted update is reconciled read only.
- **Evidence.** Agent 4828 passed, 29 skipped (also as `nobody`); Panel 3448 passed, 6 skipped; internal packages pass; web 1921 passed; a browser look on a mock; one real-system run on a disposable Debian 13 virtual machine ([deploy/e2e/d038/alpha109-debian13-20261026](../deploy/e2e/d038/alpha109-debian13-20261026/README.md), archive SHA-256 `e77d1ab4…960f7ee`) that reproduced Frankfurt's 404 and proved the update; race shards not run locally. Not measured on an installed server. **No P0 item is
  closed or advanced**; P0.1 to P0.5 stay partial and every open acceptance item
  stays open.

### Candidate v0.1.0-alpha.110 (webmail on its own address served by the server's own nginx; the panel's /webmail/ only redirects; Agent webmail address paths; no schema change; invariants 1, 2 and 6; D-022; D-024; D-038; 2026-10-26)

D-025 invariant 1 (the owner's services run without the panel): webmail on its
address is one native nginx file served with Roundcube's tree and webmail's bound
PHP-FPM; its certificate is a certbot lineage renewed by the operating system's
timer, nginx reloaded by certbot's own deploy hook; it answers while the panel is
stopped. A file the owner changed is never overwritten or removed (D-022), also when
it changes while certbot runs. Invariant 2 (evidence has a meaning): an address is
recorded only after the Agent proved it over HTTPS on the name (the served
certificate is the lineage's; PHP version and extensions; the login page with its
policy; its stylesheet as CSS); DNS that not every public resolver sees is not
ready; an answer that did not arrive is unknown. Invariant 6 (one change at a time):
enabling and removing are durable service operations under the service mutation
lock and their own agent jobs; the same request id returns the same operation.

- **Agent changes.** `Agent.EnableWebmailAddressV1` (job `webmail_address`),
  `Agent.RemoveWebmailAddressV1` (job `webmail_address_remove`),
  `Agent.WebmailAddressStatusV1` (read only). Name conflicts in `nginx -T` (HTTPS,
  port 80, explicit public listen addresses) refuse before anything changes; the
  file comes back as it was on any later failure and the certificate stays. A
  rebind of webmail's PHP version and Roundcube's removal follow the address files.
  Roundcube's own lines (`use_https`, `session_samesite`) only in CelikPanel's form
  of its configuration.
- **Panel changes.** `GET/POST /api/v1/service/roundcube/address`, `POST
  .../check` (read only), `POST .../remove`, admin only. `/webmail/` redirects to
  the address or shows a static page under the panel's strict policy; the
  Roundcube reverse proxy is removed. Interrupted operations are reconciled read
  only from `Agent.WebmailAddressStatusV1`.
- **Schema.** None (46): `panel_settings` (`webmail_address`) and the existing
  `service_operations` table.
- **Recovery.** Going back to alpha.109 leaves an enabled address serving (its file
  and certificate are native); alpha.109's `/webmail/` is the held-back proxy again.
  The address is removed by hand with `rm`, `nginx -t` and a reload.
- **Evidence.** Agent 4840 passed, 29 skipped (also as `nobody`); Panel 3450 passed, 6 skipped; internal packages pass; web 1947 passed; a browser look on a mock (batch 33); one real-system run on a disposable Debian 13 virtual
  machine with a disposable test CA ([deploy/e2e/d038/alpha110-debian13-20261026](../deploy/e2e/d038/alpha110-debian13-20261026/README.md), archive SHA-256 `cf485342…888497b6`).
  Not measured on an installed server. **No P0 item is closed or advanced**; P0.1
  to P0.5 stay partial and every open acceptance item stays open.

### Branch fix/site-cert-native-renewal (website certificates renewed by the operating system's certbot; Agent certificate issue, renewal-state and lineage paths; no schema change; invariants 1, 2 and 3; D-040; D-022; D-024; D-031; 2026-10-30)

D-025 invariant 1 (the owner's services run without the panel): a website
certificate issued by this change is a certbot lineage in `/etc/letsencrypt`
renewed by the operating system's timer; nginx names certbot's live files and a
plain-sh deploy hook reloads it, so a renewal is issued, validated, deployed and
served with no Panel or Agent. Invariant 2 (evidence has a meaning): the Panel's
renewal state is read from the operating system's own files (renewal configuration,
the certificate the live files name, the hook's record, certbot's own log line, the
scheduler); unknown records nothing and never replaces a known failure; a renewal
setting the owner changed is reported as `owner_configured` and kept. Invariant 3
(one renewer): the Agent refuses to renew a native lineage, and a replaced native
lineage gets `autorenew = False`.

- **Agent changes.** `IssueLetsEncryptCertificate` issues every certificate as a
  fresh native lineage (EAB through a private `--config` file); new
  `SiteCertificateRenewalStateV1` (read), `SetSiteCertificateAutoRenewV1`,
  `SnapshotSiteCertificateV1` (build-gated mutations); `RenewLetsEncryptCertificate`
  refuses native lineages; `InspectInstalledCertificate`, the vhost path validation,
  `DeleteCertLineage` and `ReconcileSiteCertLineages` accept native lineages of the
  same domain identity only.
- **Panel changes.** The 12-hour job observes native certificates and renews only
  earlier-release ones; the certificate page carries `renewal_owner`, `renewal` and
  the guidance; the Dashboard lists native renewal problems; a mail SNI entry names
  the native lineage's live files and the deploy hook rebuilds the map and reloads
  Postfix and Dovecot.
- **Schema.** None (46); additive `renewal_status` values `os_<state>`. New on-disk
  artifacts: deploy hook v1, deploy record v1.
- **Recovery.** Going back to an earlier release keeps the native files serving and
  renewing; that release cannot re-render a native site's vhost (the file on disk is
  kept) and shows its renewal as failed; forward again reads everything as it is.
  Earlier-release certificates are not migrated: they keep the Panel's renewal until
  reissued.
- **Evidence.** Component tests (Agent, Panel, web) and one disposable Debian 13
  chroot run with Debian's certbot 4.0.0 and Pebble 2.6.0 (EAB required), no network
  route out ([deploy/e2e/d040](../deploy/e2e/d040/README.md)). Not measured on an
  installed server, under a booted systemd, on Ubuntu or Arch, or against a real CA.
  **P0.5 is advanced for website certificate renewal (web and its mail SNI) only**;
  reboot, Dovecot 2.3, other releases and the rest of the absence matrix stay open;
  P0.1 to P0.5 stay partial. Mail TLS plan v1's reader accepts native lineage paths
  (additive); an earlier release refuses such a committed plan (mail keeps serving).

### Branch fix/cert-mail-known-gaps (earlier-release website certificates move to the operating system's renewal; Dovecot 2.3 mail SNI, Ubuntu 24.04 and Arch measured; no schema change; invariants 1, 2 and 4; D-040 amendment; D-022; D-024; 2026-10-30)

Invariant 1: a website certificate of an earlier release no longer depends on the
running Panel past its next renewal; the 12-hour job moves it to a native lineage
(`cmd/panel/site_cert_legacy_move.go`) through the Reissue path, except an
EAB-authority certificate (credentials are not kept; its card says Reissue).
Invariant 2: a failed move is `move_failed_<kind>` with its next action; an answer
that never arrived records nothing; a later earlier-way renewal does not erase the
move failure. Invariant 4: the earlier certificate serves until the native row is
active and nginx's tested configuration names it; later failures are the renewal
outbox's (`activation_pending`, `dependents_pending`, owner's file); a lineage
issued but never recorded is removed by the startup lineage reconcile; a moved
certificate is never moved again; from 14 days before expiry a failing move falls
back to the earlier renewal.

- **Panel changes.** The move, the fallback window, the `legacy_move` card field and
  the `move_failed_<kind>` statuses (additive). **Agent changes.** None in
  production code; the realsystem test also prepares nginx's includes and the Arch
  Dovecot layout as the product's own setup does.
- **Matrix.** Certbot's real archive/live layout for the native SNI fixture; IMAPS
  and SMTP STARTTLS handshakes per SNI name on the real daemons, before and after a
  simulated `certbot renew` that runs the site deploy hook; Arch Dovecot (CelikPanel's
  main file) and Arch MariaDB measured instead of N/A.
- **Schema.** None (46).
- **Evidence.** [cert-mail-20261030](../deploy/e2e/dns-pair-acceptance/evidence/cert-mail-20261030/):
  the matrix on its five releases and real QEMU boots of Ubuntu 24.04 and Arch
  against a local Pebble. Not measured: an installed server, a real CA, the move
  itself against a real Agent and CA (component tests only), snap certbot.
  **P0.5 stays partial**; every open acceptance item stays open.

### Candidate v0.1.0-alpha.111 (the Beta 1 setup: setup wizard v2, join by code, the setup link, the DNS page; Agent DNS install, rollback, certificate and point-update paths; no schema change; invariants 1, 2, 4 and 6; D-021 amendments; D-022; D-024; D-025; D-028 amendment; 2026-10-29)

D-025 invariant 1 (the owner retains authority and working services): the two
servers replicate DNS by the DNS software's own zone transfer, never through the
panel; with the panel and the agent stopped an owner's native `rndc` edit reached
the backup and was then detected and kept, one notice on the engine card and the
DNS page, never overwritten. A record setup wrote that the owner removed or
changed is not added back by a later plan. Invariant 2 (evidence has a meaning):
a lost or unread answer is unknown, never "not yet" or a failure (the registrar
check, the public-records read, the DNS overview, the join); a verified failure,
an unmet prerequisite and an unknown result keep their own codes; a just-issued
certificate is waited for by this server's clock and a larger skew is coded with
its seconds. Invariant 4 (every mutation carries a recovery contract): a step
resumes as the same operation after a reboot or a panel restart; a booting host
is a wait and nothing is sent; a busy host holds the start, and a child is
admitted again only with proof that nothing ran; a lost join answer is the same
request and gives one join; a DNS install that placed nothing proves its own
rollback. Invariant 6 (readiness, progress and access apart): polling never
mutates; every wait names who acts and the next action; the main keeps the link
until the backup reports ready.

- **Agent changes.** Panel and mail-host certificates wait (at most two minutes,
  read only) for a leaf valid by this clock and code a larger skew
  (`panel_cert_source_wait.go`); a DNS first install that placed no package
  proves its rollback (exact receipt, no unit, nothing on port 53); PowerDNS as
  the main DNS server only from Debian's own archive build of the tested 4.9
  series; the install preview lists distribution point updates and the install
  accepts only the exact confirmed ones; helper units of SpamAssassin and ClamAV
  are not the service.
- **Panel changes.** The wizard's draft fields and component list; `GET
  /api/v1/setup/provider-records`, `/public-records`, `/delegation` and `GET
  /api/v1/dns/overview` (admin only, read only, shared bounded answers); join
  codes and the setup link (`/api/v1/setup/peer/...`: names, ready report,
  retire, DKIM), keyed hashes and secrets sealed under the key file (`k1:`); the
  join binding once per execution; mail after the DNS steps; one mail receiver;
  coded waits for a starting or busy host and for clock skew; `expected_content`
  on the record update.
- **Schema.** None (46): `panel_settings` and the existing setup, DNS and
  enrollment tables.
- **Recovery.** Interrupted steps continue as the same operation; known failures
  stay on the step with their next action; Edit plan recovers a failed step.
  Going back to alpha.110 in the middle of a setup is not measured; the test
  servers are reinstalled, and no upgrade path from earlier alpha setups is
  promised.
- **Evidence.** Agent 4870 passed, 29 skipped, one known environment failure;
  Panel 3601 passed, 6 skipped; internal packages pass; web 1980 passed; four runs
  on disposable VMs in a lab network from fresh installs, the fourth on the
  candidate's product code `68a9915a0` end to end for both two-server layouts
  ([deploy/e2e/dns-pair-acceptance/evidence/beta1d-20261029](../deploy/e2e/dns-pair-acceptance/evidence/beta1d-20261029/SUMMARY.md)
  and the three earlier folders beside it). Not measured natively: licence
  behaviour, a busy wait mid-run, the mail certificate at a large skew, a bare-401
  link refusal, IPv6 and reverse DNS. Nothing measured on an installed server.
  **No P0 item is closed or advanced**; P0.1 to P0.5 stay partial and every open
  acceptance item stays open.

### Branch fix/a114-f1-update (an alpha.113 PowerDNS main server can take the update and return to alpha.113; v3 DNS evidence gets an explicit Agent declaration; no schema change; invariants 1, 2, 3 and 6; D-022; D-024; D-025; 2026-11-01)

- **Incident.** Lab run 1 of alpha.114 (E7): the owner's update from alpha.113
  stopped in the read-only check (`update_preflight_refused`,
  `application_compatibility`, `state=unchanged`) on both PowerDNS main servers.
  The independent `verify-dns-application` refused every state-v3,
  ownership-v3 and v3 journal document outright, a gate set in alpha.81 before
  any release wrote v3; fresh PowerDNS main servers have written it since. The
  joined PowerDNS backup updated: v3 is a main-server-only tenure
  (`ValidateNativeCatalogStateV3` requires the primary role), and the backup's
  separated v2 documents are admitted by the v2 declaration both releases carry.
  The checker's 210-byte preamble also cut the cause from the 240-byte updater line.
- **Contract.** The Agent native contract gains the optional, bytes-bound
  `dns_native_catalog_policy: pdns-native-catalog-v3`; the checker pins it to the
  Debian 4.9 and Arch 5.1 markers and never widens it (a new marker or document
  schema needs a new value). alpha.113 wrote v3 before any Agent could declare it:
  its Agent is admitted by the exact source commit in its signed contract
  (`d3f3a323d`, with the v2 evidence and adoption-reader declarations), because
  the DNS evidence package, the Agent DNS engine code, the recovery runtime and the
  contract were byte-identical between that commit and the alpha.114 integration
  base. Agents of earlier releases stay refused for v3; v4 journals stay refused.
- **Recovery.** Application rollback to alpha.113 keeps native DNS evidence in
  place, and the candidate's runtime admits the restored alpha.113 Agent for it.
  A refusal still changes nothing; its line now reaches the owner whole, and the
  notice says that services keep running, that nothing is to be done on the
  server, that the same version stops the same way and that a corrected version
  is the next step (EN/TR).
- **Evidence.** Component tests only: both markers × state, ownership, both,
  journal and state with a v1 journal × the current, alpha.113, undeclared and
  foreign-shaped Agents, with evidence bytes unchanged; the joined backup's v2
  evidence; a test that fails when the newest published release in ROADMAP.md is
  not declared in `NativeCatalogV3Releases` or its markers are not covered in both
  directions. The native 113 → 114 update and 114 → 113 rollback of a PowerDNS
  main server is not yet measured. **No P0 item is closed**; P0.3/P0.4 stay partial.

### Branch fix/a114-h2-update-quiesce (a refused update leaves the panel and Agent running; a stopped quiesce phase is recoverable; no schema change; invariants 1, 3 and 4; P0.3; D-024; D-025; 2026-11-01)

- **Incident.** Lab run 3 of alpha.114 (Arch): 11 s after a completed rollback
  probe, an update from alpha.113 published its quiesce phase while the panel's
  own 30-second retry had just started a privileged Agent mutation. The
  preliminary Agent probe refused (`agent_idle`), which is correct. The abort
  then required each coordinator's cgroup to hold only its MainPID; the busy
  Agent's cgroup also held that mutation's helper processes, so the abort failed
  closed and stopped both coordinators with `quiesce.pending` kept. Every later
  recovery attempt, and the owner's printed one-time retry, required the original
  processes to be alive again, so it could never succeed: panel `failed`, Agent
  `inactive`, recovery paused after three attempts. Hosted services kept running.
  The abort code was unchanged from alpha.113.
- **Contract.** The abort classifies each coordinator once: the exact captured
  process (state, MainPID, start time) is resumed, with helper processes allowed
  beside the MainPID; a captured active process proven gone (an earlier fail-closed
  abort, a crash or a reboot; the start guard kept systemd from replacing it) is
  started again only after the exact marker is removed, Agent before panel, and
  verified; any other process stays fail-closed. Freeze and promotion proofs keep
  the strict one-PID rule. The unlocked preliminary Agent probes (before and just
  after quiesce publication) wait at most 60 s, polling every 3 s, for a running
  Agent operation or package-manager run to end; unknown or unsafe evidence and
  every locked or frozen proof are never waited for.
- **Recovery.** A refusal now ends `update_preflight_refused`, step `agent_idle`,
  `state=unchanged`, with both coordinators running. A host left in the run 3
  state recovers on the next automatic attempt or the owner's retry with a
  release that carries this updater. A failed restart recreates the exact marker
  and stays bounded by the recovery timer. Remaining gap: if the recovery process
  is killed between marker removal and the restart, the coordinators stay stopped
  without a marker until a reboot or `systemctl start`.
- **Evidence.** Component tests only (`deploy/test-update-quiesce-exit-contract.sh`,
  `deploy/test-update-enrollment-preflight.sh`, `deploy/test-bootstrap-update-contract.sh`):
  the run 3 refusal with a busy, unfrozen Agent and a helper; a frozen Agent with a
  helper; both coordinators stopped; one running and one stopped; a failed restart;
  an unexpected running unit. The native Arch sequence is not yet re-measured.
  **No P0 item is closed**; P0.1/P0.3 stay partial.

### Branch fix/a118-setup-dns (a setup DNS install the Agent never admitted waits and resumes instead of staying unknown; no schema change; invariants 2 and 4; P0.4; D-021; D-024; D-025; 2026-11-03)

- **Incident.** Lab D1, alpha.118 candidate, 1 of 2 fresh Debian 13 installs:
  setup `01-dns` stayed `server_setup_dns_result_unknown`, the audit showed
  `setup.accepted` and `setup.reconcile_required` in the same second, the switch
  stayed `activating`, PowerDNS was never installed, and the Agent's mutation
  ledger had no job for the request (unchanged since install). The setup DNS step
  records its switch before it asks the Agent for the host lease; the Agent refused
  that lease before writing its ledger (for example a busy package manager or host
  lock), so no failed job and no rollback evidence could ever exist. Nothing was
  logged. The code path is unchanged since alpha.117 (and the unknown bound since
  alpha.81): an older, intermittent defect, not an alpha.118 regression.
- **Contract.** "Never admitted" is proven read-only: the exact first-install switch
  is still the attached one in phase `activating` with its accepted marker; the
  Agent reports no job for the request and no hold; no DNS switch journal is
  retained; no DNS engine runs; the job absence is read again after the runtime
  read. With that proof the step waits (`server_setup_host_busy` for a typed busy
  refusal, otherwise `server_setup_dns_not_admitted`) and the next pass admits the
  same request under the same owner identity. The Agent admits one lease per
  request and one per host, so no second mutation can start. Past the 30-minute
  bound the proof is repeated under the DNS locks and the reservation is released
  as unchanged (`rolled_back`, audit `change_not_committed`); the step fails with
  `server_setup_host_stayed_busy` or `server_setup_dns_not_admitted_failed` and
  "Review a revised plan". The owner's DNS reconcile (Server → DNS), which needs a
  failed Agent job to prove a rollback, uses the same proof to release such a switch.
  Without the proof the earlier reconcile/unknown path is unchanged. The setup DNS failure is now logged.
- **Recovery.** A server already left in the D1 state: the owner's panel update
  restarts the panel, and startup recovery (unchanged; it finishes a source-empty
  install switch from the runtime proof) records it rolled back without degrading
  anything; setup then shows `server_setup_dns_rolled_back` and the owner chooses
  Review a revised plan. Without a restart, the next setup pass admits the same
  request. Remaining gaps: the exact refusal reason of the lab
  run was not recorded and is not reproduced natively; an absent job together with a
  running engine or a retained journal stays an unknown result for the owner's
  status command; only source-empty first installs are covered (a refused lease of
  an engine change or reinstall keeps the earlier path); the Agent still writes
  nothing for a refused lease.
- **Evidence.** Component tests only (`cmd/panel/server_setup_dns_not_admitted_test.go`):
  the lab interleaving (accepted, then lease refused; fails on the previous code with
  the unknown result), busy retry, resume of the same request with one switch call,
  a running job / retained journal / running engine never treated as unstarted, the
  runner wait and the bounded release for a busy and a plain refusal, then a revised
  plan installing; the owner's reconcile releasing it; startup after a restart
  finishing it without degrading. No native run. **No P0 item is closed**; P0.4 stays partial.

### Branch a133/dnsproof4 (an interrupted change of the DNS peer check record is finished by the next attempt; what cannot be proved has its own reason; no schema change; invariants 2, 3 and 4; P0.4; D-024; D-025; 2026-11-13)

- **Incident.** alpha.133 lab, idle host, PowerDNS primary with a BIND backup:
  on alpha.132 an automatic re-check ran out of prepare's 8 s inside the
  retirement of the previous deletion's consumed check record. alpha.132's
  retirement exchanged the record with an empty tombstone and then ran the
  terminal check (with the full local DNS recheck, under the step's context)
  before removing anything (`internal/dnspeerjournal/store_linux.go` 231-288 at
  `v0.1.0-alpha.132`); the deadline failed that check after the exchange, the
  function returned with both files retained: a 0-byte record file and
  `.dns-peer-retired-*` holding the consumed record. `455b31173` refused every
  private stage (`countOrphanStages`) and nothing repaired it; the deletion never
  finished while the screen said nobody needed to act.
- **Cause still present in `455b31173`.** No context reached the journal any more
  (held checks), but a kill, a power loss, or any error between the exchange
  and the last unlink (a held check failing, an fsync or unlink error) left the
  same state, and a write killed before or after its exchange left a challenge
  stage; every such stage blocked all later proofs. Also, every stage listing
  after the first on one directory descriptor read from its end and saw nothing.
- **Change.** A retirement is one `RENAME_NOREPLACE` of the record to a private
  retired name, after the same terminal proof under the held locks; nothing can
  veto it afterwards, and its completion (identity check, fsync, unlink, fsync)
  is the routine the repair uses. `Recover` (both journals) runs first in
  prepare under the held checks and finishes or rolls back exactly these states:
  an empty stage beside an absent or valid record (removed); a retired record
  beside an absent or 0-byte record whose operation the ledger, read under the
  held locks, shows terminal-published (removed, 0-byte record first); a
  challenge stage beside an absent record (never published, removed); a challenge
  stage that is the record's before-image or its never-published successor by
  content (removed). It never writes or restores a record. Everything else (two
  stages, foreign or unsafe files, a 0-byte record alone, a retired record beside
  a record, a retired record whose operation is not finished) and a record of
  another operation the ledger does not show finished are
  `dns_peer_journal_unresolved`: kept untouched, not re-checked automatically,
  one administrator notification, the screen names the administrator and the one
  next step. Stage listings rewind the directory.
- **Why single use holds.** An answer is accepted only by ConsumeOnce against the
  journal's current outstanding record of the active attempt. The repair only
  removes files that are not that record, or a record whose operation is
  terminal; it can only make fewer answers acceptable, and every next challenge
  has a fresh nonce. A never-published stage was never sent (publish precedes the
  exchange). The ledger's terminal receipt, not the consumed record, is the
  evidence of a finished deletion; owner edits that are not such a state stay
  for review.
- **Screen.** Deletion status gains `follow_up` (`automatic`, `stuck`,
  `stopped`, `person`) and `next_check_at`. The Domains banner is the kit's
  Guidance: what waits, why in one sentence, who acts ("You do not need to do
  anything" only for `automatic`), the next step, the next check's time, the
  page's own button, and the commands under a closed Details for administrators
  only. The deletion window and the notification use the same sentences (new
  lazily loaded screen part `deletionGuide`; boot path 0.11 KiB gzip left).
- **Evidence.** Component and production-path tests in the WSL guest: the lab
  state, Frankfurt's intact state, a stop at every file operation of the
  alpha.133 and alpha.132 retirement and of every write (copied directory at that
  operation), a stop inside the repair, the refused states unchanged, nothing left
  in the directory, prepare running out of time after the repair, an expired step
  context; panel: no automatic attempt and one notice for the unresolved reason,
  follow-up values. No native run yet; the lab re-runs the `a133-idle` snapshot.
- **Remaining.** A record of an operation pruned from the ledger (beyond 128 jobs)
  or failed is unresolved, not retired. No owner action for the unresolved state
  (proposal: a typed-confirmation "set the check record aside and re-check").
  Power-loss durability depends on the filesystem honouring file and directory
  fsync, and a power loss between a stage's write and its fsync can leave a
  full-size stage whose bytes are not a record: that state is unresolved, not
  repaired. Other deletion reasons keep their earlier long texts. **No P0 item is
  closed**; P0.4 stays partial.
- **Review corrections (same branch, 2026-11-13).** The administrators' one
  notification of an exact publication now says its current state: when a stuck
  publication turns into "a person must act", the same notification takes the new
  text and is shown and mailed again (`reviseAccountNotice`); it is retired when
  the cause changes after the administrator acted and when the publication ends.
  The deletion window, the bulk notes and the DELETE answer follow the server's
  `follow_up`: only `automatic` says nobody needs to act; the window points to the
  banner's Details for the commands; only an administrator is sent to More →
  Delete…, and never for a reason whose row offers no Delete (the stuck notice of
  `dns_peer_catching_up` included). A state found after a proof step's deadline
  (unresolved record, enrollment, the Agent's own precondition) keeps its code.
  The API fallback text of the unresolved reason carries no command or private
  path. Test added in the shape of the owner's server (request attempt 4, ledger
  attempt 183, this deletion pending at attempt 162).
- **Root-only tests.** The journal-store tests (`internal/dnspeerjournal`,
  `internal/pdnspeerjournal`) need root; the production-path tests in
  `cmd/agent/dns_engine_peer_journal_repair_linux_test.go` also need an empty,
  private agent-private directory and `CELIKPANEL_TEST_REAL_PEER_JOURNAL=1`. CI
  skips them. Run them in the development guest as root:
  `unshare --mount --propagation private bash -c 'mkdir -p /var/tmp/peer-iso /var/lib/celikpanel-agent-private && chmod 700 /var/tmp/peer-iso && mount --bind /var/tmp/peer-iso /var/lib/celikpanel-agent-private && go test -count=1 -v ./internal/dnspeerjournal ./internal/pdnspeerjournal && CELIKPANEL_TEST_REAL_PEER_JOURNAL=1 go test -count=1 -v ./cmd/agent -run "^Test(LabTorn|IntactEarlier|EveryStateOfAnInterrupted|RepairSurvives|UnprovableJournal|PrepareJournalWorkIgnores|OwnerServerShaped|NativePeerTailConsumedChallengeIsSupersededOnTheRealStore)"'` (from the source root; 58 PASS lines, no SKIP)
  and check that no test of `dns_engine_peer_journal_repair_linux_test.go` reports SKIP.

### Branch a133/proofwait (a backup DNS server that does not answer is always a wait; automatic re-checks stop only for an unresolved check record or an owner edit of this server; no schema change; invariants 1, 3 and 4; P0.4; D-022; D-024; D-025; 2026-11-13)

- **Incident.** alpha.133 lab, second idle run (`194a4b4e4`), PowerDNS primary
  with a BIND backup whose SSH port was blocked: two re-checks of `w9.test`
  ended `dns_peer_proof_timeout:peer_exchange` (`exchange=10.001s`), the third
  `dns_peer_inspection_unknown` (`exchange=10s`). The deletion then waited after
  the backup answered again, until a person pressed More → Delete…; the
  banner was one jargon row.
- **Cause.** The exchange step's context and the dialer's own poller deadline
  are two timers for the same instant: `net` sets the connect's write deadline
  from `ctx.Deadline()` (`net/fd_unix.go` 78-82 in Go 1.26.5) and returns the
  poller's timeout while `ctx.Done()` is still open (119-125). The transport
  then returned `peer_inspection_unavailable`
  (`internal/dnspeertransport/transport_linux.go` 239-241 at `194a4b4e4`) and
  `stepWithin` read `ctx.Err()` as nil (`cmd/agent/dns_engine_peer_budget.go`
  183), so the inspection code was kept; one in nine is which timer the
  runtime fired first. The Panel's worker logged "next automatic re-check in
  1m0s" for every code, but `dns_peer_inspection_unknown` was not re-checked
  (`cmd/panel/dns_peer_pending_guidance.go` 61-77): `recordAttempt` set
  `Automatic=false` and the scan only read the status every minute. The
  behaviour matched the code; the log line was wrong.
- **Transport.** The SSH exchange classifies its failures. No answer
  (`peer_no_answer`): the dial failed (refused, no route, timed out), the
  connection ended, was reset or ran out of time before a host key, or was
  lost before the command's result. An answer this server cannot accept: a
  failed key exchange before the host key callback (a host key signature that
  does not verify, no common host key algorithm, a protocol error, another
  service on the port, whose first bytes are not `SSH-`), the enrolled key or
  the session refused, an oversized answer, a non-zero exit (with its
  digest-bound reason). Another SSH host key than the pinned one is
  `peer_host_key_changed`; this server's own enrollment or key file is
  `peer_enrollment_invalid`, passed through by `Inspect`. The Agent maps no
  answer to `dns_peer_proof_timeout:peer_exchange`, another host key to the new
  reviewed `dns_peer_enrollment_changed:host_key`, this server's key to
  `dns_peer_enrollment_changed`, the rest to `dns_peer_inspection_unknown`.
- **Step bound.** A step also reads whether it ran out of time from its
  deadline (`dnsPeerStepDeadlineMargin`, 100 ms), but only for a check that
  ran out of time, the exchange's "no answer" or an error without a reviewed
  code or finding. A reviewed code or finding (an owner edit found by a probe
  or by the final recheck, an answer the backup gave) keeps its code; for it
  only `ctx.Err()` decides.
- **The re-check rule** (`transport.DNSPeerPendingStopsAutomaticRechecks`, one
  rule for the Agent's log line, the Panel and the web). Automatic re-checks
  stop when another check provably cannot change the result
  (`dns_peer_journal_unresolved`), or when the state says the server owner may
  be changing this server's DNS by hand (`dns_peer_owner_edit_unknown`, plain
  or with the checks `operation_attempt`, `engine_state`, `active_engine`,
  `native_binding`, `deletion_receipt`, `producer_catalog`, `catalog_probe`,
  `authority`): CelikPanel does not act on its own over an owner's change
  (D-022), and a re-check runs `RecoverZone`, whose pre-checks treat several
  such edits as ambiguity that holds every Agent change
  (`cmd/agent/dns_engine_rpc.go` 313-345 and 412-443; PowerDNS zone rows,
  `dns_engine_pdns.go` 975-987; the only active engine, `dns_engine_host.go`
  3218; the BIND epoch, legacy state and only-active checks, 1209-1251 and
  1331). The backup-side checks `transfer_observed` and `zone_answered` are
  observed inside the propagation, after those local pre-checks, and every
  propagation outcome is wrapped as pending (`dns_engine_pdns_propagation.go`
  263-276, `dns_engine_bind_propagation.go` 184); they stay automatic.
  `authority` can follow this server's catalog serial and is a person state.
  Every other reason is re-checked at 15 s doubling to 5 min, "stuck" after six
  pending re-checks in a row whatever their reason; it never becomes a state in
  which nothing checks again. Repeated failures that are not a reviewed
  pending result still end the automatic attempts (`stopped`, invariant 4).
- **Notifications.** Every person state raises one notification to the
  administrators (`takePersonNotice`), retired when the cause changes. A
  stuck episode is told once; when the stuck cause changes, the stored words
  are brought up to date in place without being shown or mailed again; a
  notice whose words would not change is left as it is. A deletion's
  notification opens Domains.
- **Screen.** Every reviewed reason has why, who acts, the one next step and
  how it continues (web guide, parts `deletionGuide` and `deletionGuidePeer`);
  an owner edit of this server names the administrator, "finish the change,
  then More → Delete…", and never says it finishes by itself; a changed host
  key asks to confirm a real reinstall or re-key before setting the access up
  again (there is no button for that; the steps are the dns-peer-enroll owner
  tool under Details). The list keeps reading a waiting deletion in every
  state, also after a failed read.
- **Recovery.** A deletion waiting with a re-checked code on an updated Panel
  is re-checked by the next scan and finishes once the cause is gone. One
  waiting with an owner edit of this server is not touched; the administrator
  presses More → Delete… after finishing the change. No stored format changes;
  `dns_peer_enrollment_changed:host_key` is a new composite in the existing
  error-code field (an older Panel shows the plain reason's text).
- **Evidence.** Component and production-path tests in the WSL guest: the
  real SSH exchange against loopback servers and dialers for every shape
  (refused, the racing dial timer, the context first, no route, silent port,
  reset, lost after the command, another host key, a bad host key signature,
  an RSA-only host, another service on the port, the key refused, the session
  refused, a non-zero exit, a missing local key); the w9 wave; reviewed
  findings 50 ms before the bound; the Panel's reconciler through the w9
  sequence, a refusing backup, every owner-edit check of this server (no
  Agent call across scans and after a restart, one notification, a press
  continues it), alternating reasons; the web guard over every code and
  composite; the list in a second tab and after a failed read. No native run.
- **Re-review corrections.** A backup that stops answering within the
  post-inspection catalog check (its probe is `dnsPeerBehind` while this
  server's own catalog matched) is `dns_peer_catching_up`, the wave's reading
  of the same observation, not `owner_edit_unknown:catalog_probe`
  (`dns_engine_peer_after_inspection.go`); `catalog_probe` stays for this
  server's own mismatch. Producers of the person codes, walked once, all
  read local evidence only: the local rechecks (`recheckBINDPeerLocalEvidence`,
  `recheckPDNSPeerLocalEvidence*`, `recheckPDNSNativeBindingAt`, the recorded
  producer catalog), the ledger attempt (`peerCurrentPendingCodeAt`), the BIND
  configuration (`pendingExactBINDV3OwnerEdit`), `catalog_probe` and
  `authority` (this server's record), and the check-record reconciliation
  (`dns_peer_journal_unresolved`). The reconciler's own attempt that waited
  for a running job no longer runs the recovery when it ends pending with a
  stop code (`reconcileDNSZoneEngineLease`); a person's press still does.
  The host-key Details give the sequence the tool accepts (`primary-revoke`,
  which only renames the enrollment record aside and leaves DNS replication
  running, then the first-time steps); setup never replaces an existing
  access, and the guidance no longer says it does.
- **Open.**
  - Codes that were automatic before this release (`dns_peer_catching_up`,
    `dns_peer_proof_timeout`, `dns_peer_journal_unknown`) and the codes this
    release re-checks can still reach the same Agent hold when the owner edits
    this server's DNS during a wait: the next re-check's `RecoverZone`
    pre-checks treat the edit as ambiguity. The proper fix is to classify each
    owner-edit-shaped pre-check failure in both `RecoverZone` paths as a
    waiting owner edit, as `pendingExactBINDV3OwnerEdit` does for the BIND
    configuration check. Not attempted.
  - A re-checked attempt whose result does not change logs about four lines
    (the Agent's "stopped at step", "step times … outcome" and "recovery
    remains pending", and the Panel's "still waits"), every 5 minutes at the
    slow pace; folding the Agent's three into one is more than a small change
    and is left.
  - A new person episode whose words are identical to a retired notice is
    not shown again (acceptable: only a press changes those codes).
  - For the few seconds an alpha.132 Panel talks to the updated Agent during
    the update, it rejects the new composite `dns_peer_enrollment_changed:host_key`
    as an unreviewed code (the same class as earlier composites).
  - Not measured natively; the lab repeats w9. **No P0 item is closed**; P0.4
    stays partial.

### Branch a134/certcover (a domain's certificate says what it protects and covers mail.<domain> by default; schema 77 -> 78; invariants 1, 2 and 4; P0.5 unchanged; D-022; D-024; D-025; 2026-11-13)

- **Defect.** Owner report: a site's certificate did not cover `mail.<domain>`,
  so programs set up with that name (the MX and hand-typed settings) warned, and
  no screen said which names a certificate protects. Design:
  [CERTIFICATE-COVERAGE.md](CERTIFICATE-COVERAGE.md).
- **Contract.** A new certificate request includes `mail.<domain>` only when mail
  is on this server and the public DNS shows the name here; a name that points
  elsewhere, has no address or could not be checked is left out and the request
  goes on, so no certificate authority is asked for a name that will fail. Mail
  then serves the certificate for that name only (Postfix SNI entry, Dovecot
  `local_name`); the server's mail name keeps its certificate on every port and
  the name programs are told does not change. Existing certificates are never
  re-issued by themselves: the list shows the gap with one action ("Cover the
  mail name too"), which asks for the name explicitly and is refused before any
  authority when the name no longer points here. A name that does not point here
  is an unmet prerequisite (its own badge, who acts, the address to point to, a
  read-only "Check again"), never a failure.
- **Schema transition.** Migration 078 adds `domains.mail_clients_use_own_name`
  (0/1, default 0) and sets 1 for every domain whose active certificate secured
  mail before, so no program is told another name after the update. Additive; the
  release before refuses a ledger with 078; going back is the pre-update snapshot
  restore (D-025).
- **Recovery.** A request is staged as before (D-029): a refused or failed request
  leaves the old certificate, its files and mail unchanged. If mail says a known
  no to serving the new name, the ledger and mail are put back and the answer says
  so ("Use it for mail too" retries); an unknown result keeps the existing
  dependents-pending state and its retry. Renewal with the panel absent is
  certbot's lineage and its native deploy hook, unchanged (P0.5); a certificate
  the panel still renews itself keeps the mail name and requires it in the renewed
  certificate.
- **Evidence.** Component tests in the WSL guest: `TestCertificateCoverageTable`,
  `TestCertificateCoverageEndpointReadsOnly`, the five request tests of
  `certificate_mail_default_test.go`, `TestARenewalKeepsTheMailNameTheCertificateCovers`,
  the migration tests in `internal/db`, `internal/mailtlsconfig`; mounted web tests
  `web/tests/certificate-coverage-alpha134.test.mjs`. No real authority, no native
  run: the lab steps are in CERTIFICATE-COVERAGE.md §8. **No P0 item is closed.**

### Branch a134/progbackup (a site backup holds the site's program, Python app and service-app data; package manifest version 3; Agent backup and restore paths; no schema change; invariants 1, 2 and 4; D-022; D-024; D-025; 2026-11-12)

- **Defect.** Found read-only on an owner's server: files and full backups
  archived only `public_html`; a program site's `app/` (binary, configuration,
  data) was in no backup and the screen did not say so. Python apps and service
  apps (`apps/<app>`) were outside every backup as well. Design:
  [SITE-BACKUP-CONTENTS-DESIGN.md](SITE-BACKUP-CONTENTS-DESIGN.md).
- **Contract.** A files or full backup holds `public_html` as before and the
  site-home areas the Agent finds (`app`, `apps/<app>`), each leaving out only
  the named build caches, temporary build folders, service apps' reinstalled
  program files, special files and files not owned by the site's account; every
  left-out item is recorded with its reason and size. Links inside an area are
  stored as links and never followed. Environment files are never archived.
  Restore replaces `app` like `public_html` (staged, owner the site's account,
  archived modes, one rename, the earlier folder put back when a later step
  fails); service-app areas are named and not restored. A restore of a backup
  holding the program stops a running program first and starts it again after,
  with the Programs tab's own control and gates; a program the owner stopped
  stays stopped; after a failed put-back it is left stopped.
- **Format transition.** Manifest version 3 (`home`, `areas`, `left_out`) is
  written only when an area exists; a site without one gets the unchanged
  version-2 package. The RPC protocol stays 2; `Info`, `RestoreResponse` and the
  new read-only `Agent.BackupContentsV1` are additive. Older packages restore as
  before. An older release does not list, restore or import a version-3 package
  (fail closed before anything is written) and leaves it on disk; it reappears
  after the owner updates again. Remote copies are the same bytes.
- **Recovery.** Nothing is retried. A Panel stopped between stopping and
  starting the program leaves it stopped and disabled; the guarded request's
  outcome is unknown and the owner starts the program on the Programs tab. The
  program operation lock is not shared with the restore: an operation started
  after the restore's check is a remaining gap.
- **Evidence.** Component tests: `cmd/agent/backup_home_linux_test.go` (file
  set per site kind, rules, links, ownership, special files, measurement equal
  to the archive, time limit, manifest versions both ways, restore of old and
  new packages with owner, modes and links, a missing folder made, service apps
  left, crafted packages never escaping, a failed full restore putting the
  program back, remote verification), `cmd/panel/domain_backup_program_test.go`
  (stop and start around the restore, owner-stopped, without the program,
  operation running, failed and unanswered restores, a held offering, no
  program record, the contents endpoint), and
  `web/tests/site-backup-contents-mounted.test.mjs`. No native run. **No P0
  item is closed.**

### Branch a134/dbrights (database rights by exact name, earlier rights narrowed, a deleted database's rights removed everywhere; schema 78 -> 79; constitution 1, 2 and 3; P0.1-P0.3 stay open; D-022; D-024; D-025; 2026-11-14)

- **Defect.** MariaDB reads the database name of a database-level grant as a
  pattern (`_` is any one character). Every name CelikPanel makes holds `_`,
  so one customer's right could reach another customer's database: measured
  in the alpha.133 lab on MariaDB 11.8.6 and 10.11.14 (a right on
  `labd_1__wp` created a table in `labd_12_wp`). Design and every rule:
  [DATABASE-USERS.md](DATABASE-USERS.md).
- **Contract.** Every grant CelikPanel writes names the exact (escaped)
  database name, runs with `NO_AUTO_CREATE_USER` in its session and is read
  back; a failed read-back is an unknown result. Earlier grants are narrowed
  only for user/database pairs on record (constitution 1: the exact
  resource; owner rows are listed with their statement, never changed). A
  deleted database's rights go from every account and role. An exact name
  that does not fit MariaDB's 64 characters (measured: stored cut) is
  refused for a new database, shortened for generated names, skipped and
  named in a cPanel import, kept in its pattern form and listed when it
  exists. MySQL 8 is listed, not converted.
- **Mutation and checkpoints (constitution 2).** The narrowing is a
  mutation: per row the before-image is written to `database_grant_forms`
  first; then grant exact, check, revoke pattern, check, under the engine's
  gate one row at a time; an interruption continues from the engine; three
  failures wait a day. It runs only after the latest update to this build is
  verified, not in the first minutes after a start, not while the server is
  busy, and on this machine only with an Agent of the same build.
- **Truthful state (constitution 3).** Per engine `database_grant_form_engines`
  keeps waiting (with `waiting_since`), blocked (with its reason) and unknown
  (records unread) apart, and `grants_unverifiable_since` for an account that
  may not read `mysql.db`; one notification after 24 hours of one cause, one
  while rows are left.
- **Schema transition.** Migration 079 `database_grant_forms` (two tables;
  additive). alpha.133 refuses a ledger with 078 or 079; going back is the
  pre-update snapshot restore. Narrowed grants stay on the engine and keep
  working; alpha.133's behaviour with them is documented in
  DATABASE-USERS.md. Updating again continues from the engine. The
  release-recovery lab proof pins 079.
- **Evidence.** `internal/mariadbgrant` (forms, migrate, dropped),
  `cmd/panel/database_grant_forms_test.go`,
  `database_grant_forms_review_test.go`, `database_grant_readback_engine_test.go`,
  `database_delete_sweep_test.go`, `import_database_names_test.go`,
  `cmd/agent/database_grant_forms_engine_test.go`,
  `database_dropped_rights_engine_test.go`, the migration test in
  `internal/db`, `internal/recoveryobs`; mounted web tests
  `database-grant-forms-mounted` and `database-name-too-long-alpha134`. The
  engine tests ran in development against a real MariaDB 11.8.6; MariaDB
  10.11, a second registered server and the two-customer check are the
  lab's. Open: MySQL 8 with `partial_revokes`; one-press narrowing of a
  listed row; a registered server's "no permission" still shown as
  "credential refused". **No P0 item is closed.**

### Branch a134/deldomain (a domain deletion asks about its databases and leaves nothing of the site; what a deletion leaves is held 30 days, then removed; no schema change; constitution 1, 2, 3 and 6; D-022; D-024; D-025; 2026-11-14, released in alpha.135)

- **Defect.** Found read-only on an owner's server and in the alpha.133
  review: a domain deletion removed the panel's database records by cascade
  while the databases stayed in the engine, invisible; the site's crontab,
  logs and certificate check folder stayed; the mail of a deleted domain or
  mailbox stayed in the quarantine (or, for a mailbox, in the live folder,
  where a mailbox made again under the address saw it) with no list and no
  end.
- **Contract.** The database choice ("keep", the default, or "delete") is
  the accepted plan, saved with the deletion marker (versioned
  `panel_settings` record); a retry repeats it and a retry naming the other
  choice is refused before any change (`DOMAIN_DELETION_PLAN_FIXED`).
  "Keep" unbinds the databases; "delete" deletes each one through the one
  database deletion (`deleteDatabaseRecord`, alpha.134's rights removal
  included), one at a time, so a retry continues with what remains. The
  final step unbinds any database still bound in the same transaction as
  the row removal, so no deletion cascades a database record away. The
  stored mail of a deleted domain or mailbox and a deleted domain's
  backups on this server are held 30 days (owner, 14 Nov 2026) in one list
  (`deletion_hold_v1:<id>`), then removed by the periodic step once their
  domain or mailbox is gone; remote backup targets are never touched.
- **Mutation and checkpoints (constitution 2).** Each deletion stage is
  typed; a verified failure is kept with the marker and named by the status
  read, a lost answer is unknown and keeps nothing. A held item's removal
  is derived by the Agent from the item's kind and identifier (exactly one
  folder under one of two holding places, through an `os.Root`, links never
  followed, an item that is a link refused, an item already gone answered
  as removed, build-gated); a removal that failed (the Agent answered) or
  is unknown (no answer) is kept with its reason and retried after an
  hour, then at most daily. A status read never removes anything.
- **Owner data and independence (constitution 1 and 6).** The holding
  places are plain folders under the mail root and the backup store; with
  the panel absent nothing is removed and the owner copies or deletes them
  natively. Items earlier releases left (the mail quarantine, backups of
  domains that no longer exist) are adopted at the first step after the
  update with their 30 days starting then; adoption changes nothing on
  disk. The release notes ask the owner to look at the list after the
  update.
- **Schema / version transition.** No schema change (079). Going back to
  alpha.134 needs no database restore: alpha.134 ignores the records and
  leaves the held folders on disk untouched (it neither lists nor removes
  them); updating again finds them by their records. New Agent RPCs
  `DeletionHoldingInventoryV1` (read) and `RemoveHeldItemV1` (build-gated);
  additive mail and site transport fields.
- **Evidence.** `cmd/panel/deletion_holding_test.go`,
  `cmd/panel/domain_delete_cleanup_test.go` (with the administrator-only
  rights facts through `databaseDeletionAnswerFor`),
  `cmd/panel/domain_delete_saga_test.go`,
  `cmd/agent/deletion_holding_linux_test.go`,
  `cmd/agent/site_delete_cleanup_test.go`, the build-gate matrix;
  `web/tests/domain-delete-question-mounted.test.mjs`,
  `web/tests/remote-state-mounted.test.mjs`. One lab run on `90293c5c2`
  (Debian 13 and Ubuntu 24.04, both updated from alpha.134 through the
  panel's own page; no hard failure): adoption changed nothing on disk
  over the update, a restart and two rounds; due removal, a failed removal
  and its retry, "Delete now" and "Delete all now" removed exactly the
  listed items; links inside held folders were removed as links and a
  folder replaced by a link was refused; domain deletion with and without
  the database choice on both engines left nothing of the site. Not run:
  going back to alpha.134. Open: no "give back" for held items; older
  backups under a domain-name folder are not listed; a held empty backup
  folder shows 0 B; what earlier releases' deletions left besides mail and
  backups (logs, crontab, ACME folder, databases and users) is neither
  listed nor removed; the periodic removal is not tied to the update's
  verification (the 30-day minimum is its only guard); a held folder
  replaced by a link is refused but then dropped from the list as gone
  while the link stays; a removal that fails part-way has already removed
  the rest of that folder. **No P0 item is closed.**

### Branch a135/mailrow (each mailbox opens its own webmail; sending limits on the row; mail left in place is held before a mailbox is made there; no schema change; constitution 1, 2 and 3; D-024; 2026-11-14)

- **Defect.** Before alpha.135 deleting a mailbox left its folder in the
  domain's live mail folder, so a mailbox made again under the address (for
  another person) saw the old mail. Owner requests (13 Nov 2026): a webmail
  link per mailbox; the sending-limits card was unclear.
- **Contract.** `AddMailAccount`, given the domain's record, first moves a
  folder no account owns at that address into the holding folder
  (`left-<domain id>-<16 hex>`, held 30 days like other deletions) and then
  makes the mailbox empty; a failure later in the step puts the folder
  back. `LeftMailFoldersV1` lists, read only, such folders in live domain
  folders (at most 500 per answer; the list says when it is cut);
  `HoldLeftMailFolderV1` (build-gated) moves one when the administrator
  asks, deriving the folder from the address and refusing an address with a
  mailbox. Nothing moves at an update or by a read. The row's "Webmail"
  opens webmail's own address with `_user` only (no password, token or
  sign-in). Sending limits are shown only while applied; a limit change is
  saved once, a lost answer is checked by reading again.
- **Schema / version transition.** No schema change; additive transport
  fields (`LeftDomainID`, the outgoing view's hour and 7-day counts). Going
  back to alpha.134 leaves held folders where they are.
- **Evidence.** `cmd/panel/deletion_holding_left_test.go`,
  `cmd/panel/mail_outgoing_test.go`, `cmd/panel/domain_mail_handlers_test.go`,
  `cmd/agent/deletion_holding_left_linux_test.go`;
  `web/tests/mail-rows-alpha135.test.mjs` and the adapted mail tests.
  Lab run on `90293c5c2`: a re-created mailbox started empty, also over a
  folder alpha.134 had left; "Keep 30 days" moved a left folder. Not run:
  opening webmail from a row, the limit line while limits are applied.
  Open: a browser with another mailbox's webmail session opens that
  session. **No P0 item is closed.**

### Branch a136/idle-probe (the host mutation lock's read-only probe finds a holder the lock table skipped; an incomplete read decides with the momentary flock; no schema change; invariants 2 and 3; P0.2/P0.3 admission inputs; D-024; D-025; 2026-11-15, candidate alpha.136)

- **Defect.** `hostmutationlock.ProbeIdle` and `Holders` read `/proc/locks`,
  which the kernel produces one read() chunk at a time and resumes by line
  number; when other locks are released between two chunks a holder's line
  is skipped. Guest evidence (alpha.135): 1094 of 5000 probes answered idle
  while a child held the lock, each confirmed held by an independent
  EWOULDBLOCK; CI's `TestHoldersNameAnotherProcess` failed now and then.
  The probe feeds `--check-service-mutation-idle` (update preflight,
  recovery-runtime promotion, Panel readiness) and the mail enrollment
  handoff.
- **Contract.** A holder the lock table names is authoritative (busy).
  When it names nobody, every process's descriptors are read
  (`descriptorFlockHolders`): one `statx` with `AT_STATX_DONT_SYNC` per
  `/proc/<pid>/fd/<n>`, and the `fdinfo` lock line only for a descriptor of
  the lock file itself (same device and inode). `/proc` and each fd
  directory are listed by ascending number, so a process holding the lock
  for the whole probe is always visited; inherited descriptors show the
  lock in every sharing process. The walk takes no lock (the 2026-10-30
  rule that a read-only probe never makes a writer busy is kept wherever it
  completes, which includes the Agent and the update checkers running as
  root). When it cannot complete and finds nobody (no CAP_SYS_PTRACE, an
  unreadable process, past its 5 s bound), `ProbeIdle` decides with the
  existing momentary flock: exact, never "not established", so no host is
  left unable to update; a writer whose non-blocking acquisition falls in
  that instant is refused as busy, and two such probes at one instant can
  make one answer busy, never idle. `Holders` returns `ErrUnknown` instead
  of an empty answer when it cannot name a holder; the mail journal's
  "released it before it could be named" requires a complete read.
- **Schema / version transition.** None. No persisted record or wire field
  changes; going back to alpha.135 restores the old probe.
- **Recovery behaviour.** Unchanged paths: the probe mutates nothing; a busy
  answer is waited for or retried by the same operation as before (update
  preflight 60 s, promotion re-reads, mail handoff re-sent by the Panel).
- **Evidence.** `internal/hostmutationlock/descriptors_linux_test.go`: a
  churn regression test (on alpha.135's code 20 of 20 runs failed as root
  and unprivileged, 5 of 5 under `-race`; on this branch none), a holder
  missing from the table, an incomplete walk, an exhausted budget, no
  capability, and the momentary flock's extent; the unchanged
  `TestHoldersNameAnotherProcess` under external churn failed 47 and 38 of
  300 runs on alpha.135 and 0 here. Idle probe cost: 96,908 descriptors in
  0.41 s (median). A CI step runs the probe and the Agent idle checks as
  root. No native lifecycle run yet.
- **Open.** Recovery-runtime promotion (`runPromotionCompatibility`) checks
  idleness but does not hold the host mutation lock through its
  launcher/selection exchange, so an Agent mutation can start in between
  and a later recovery can meet evidence the new runtime was never proven
  against; listed for its own change. Holders invisible to the probe: a
  process in a PID namespace this `/proc` does not show, a lock kept
  without any descriptor. A checker that cannot be started is still
  reported as unsupported protocol. **No P0 item is closed.**

### Branch a137/update-preflight (an update waits for a short host package run before its non-waiting checks; a process that ends during the package scan is gone; no schema change; invariants 2 and 3; P0.2/P0.3 admission inputs; D-024; D-025; 2026-11-15, candidate alpha.137)

- **Defect.** On Ubuntu 24.04 the first update press stopped
  `package_manager_busy` (state unchanged) while nothing changed packages
  (alpha.133 and alpha.136 labs). The updater's own `systemctl
  daemon-reload`s (`update.sh` unit guards via
  `deploy/release-transaction-guard.sh`, recovery foundation) re-draw
  `apt-daily.timer`'s random delay: systemd v255 re-enters waiting on
  coldplug after every reload (`timer_coldplug` → `timer_enter_waiting` →
  `add_random`, `FixedRandomDelay=no`), and apt 2.7.14's timer has
  `RandomizedDelaySec=12h`, so a reload can start `apt-daily.service` at
  once. Its first steps (`apt-helper wait-online`, `apt.systemd.daily`) were
  not package activity for the Agent; `apt-get check` and `apt-get update`
  were, a few seconds later. Ubuntu Pro's `APT::Update::Pre-Invoke` hook
  then starts `apt-news.service` and `esm-cache.service` (`python3`;
  esm-cache uses its own apt root, apt-news fetches one file; neither takes
  a system apt/dpkg lock). The bounded 60 s wait
  (`preflight_mutations_before_quiesce`) ran after
  `preflight_bind_before_quiesce`, which repeats every idle proof, package
  manager included, under the held lock and never waits. Separately, the
  package scan returned an error when a process ended between listing and
  reading `/proc/<pid>/comm` (ESRCH), which the update does not treat as
  transient (about one check in a thousand in the lab).
- **Contract.** The Agent alone decides package activity
  (`cmd/agent/service_mutation_lock_linux.go`); it now also counts
  `apt.systemd.dai` (the kernel name of `/usr/lib/apt/apt.systemd.daily`,
  runner of `apt-daily` and `apt-daily-upgrade`) and `apt-helper`, so a
  daily apt run is busy from its first moment, including unattended-upgrade
  between its own lock holds. Nothing that counted before stops counting.
  The updater's preliminary, unlocked check waits first (at most 60 s,
  polled every 3 s, reads only) and announces what it waits for: the host
  package manager or an Agent operation. Every later proof (the BIND
  preflight under the lock, the locked check before freeze, the final
  frozen proof) still refuses package activity without waiting. A
  per-process `/proc` read failing with ENOENT or ESRCH is a process that
  ended (`comm`, `status`); for PackageKit's `maps` a missing file counts
  only when the process directory is gone too; any other error still
  refuses.
- **Schema / version transition.** None. Release sequence 136 → 137; no
  persisted record or wire field changes; going back to alpha.136 restores
  the old order and scan. The announcement is in the target release's
  `update.sh` output, which no owner-visible log keeps (lab correction
  below).
- **Recovery behaviour.** Unchanged. A refusal still ends as the typed
  `package_manager_busy`, `state=unchanged` stop with the existing
  sentences; no retry loop from the screen and no second update from
  polling (D-024).
- **Evidence.** Agent tests with a fake `/proc`: ESRCH and ENOENT on
  `comm`, ESRCH on `status` and `maps`, a live daemon with a missing map
  stays busy, EACCES/EIO still refuse, `apt.systemd.dai` and `apt-helper`
  busy, python3 readers not. Shell contract
  `deploy/test-update-enrollment-preflight.sh`: a package refusal is waited
  for at most 60 s with its own TR/EN lines, its end announced, the wait
  runs before the BIND preflight. Full `./internal/... ./cmd/agent
  ./cmd/panel` compared with alpha.136: the same failing set. Sources read:
  systemd v255 `timer.c`, apt 2.7.14 units and `apt.systemd.daily`,
  ubuntu-pro-client hook, units and scripts (upstream `main`, not the
  noble package). No native lifecycle run yet.
- **Open.** A package run that starts in the seconds between the wait and
  the final frozen proof still stops the update unchanged without waiting.
  The update window shows a standing note, not a live "waiting for …"
  line (that needs a new updater-to-panel channel). Not measured: which
  check refused in the alpha.136 lab, and the `comm` names on Ubuntu 24.04.
  **No P0 item is closed.**

### Branch a137/update-preflight, lab correction (a host busy at the recovery kit's preparation ends as a typed unchanged stop; a page left locked by that stop can be closed; no schema change; invariants 2 and 3; P0.2/P0.3 admission inputs; D-024; D-025; 2026-11-15, candidate alpha.137)

- **Defect (alpha.137 lab, `cbb6e0f27`, Debian 13).** An `apt-get install`
  took the dpkg locks seven seconds after the press. The first idle check of
  the update is the recovery kit's own promotion checker
  (`internal/recoveryruntime` `runPromotionChecker`, run by `recovery
  prepare-runtime` from `update.sh` `prepare_independent_recovery_runtime`,
  before the release-recovery intent, the unit guards and every reload). It
  waited its 60 s and then refused as `runtime_unsupported_protocol`;
  `update.sh` died with the untyped "independent recovery runtime
  preparation is unconfirmed" before its EXIT trap existed, so no typed
  summary or failure sidecar was written. The Agent kept the worker unit
  failed (`systemUpdateStoppedUnchanged` matched only typed unchanged
  lines); the recovery observation stayed "failed, update_failed, terminal
  proof none" with nothing that would ever change it (release recovery had
  no transaction); the window read that as a recovery still to come
  (`failedUpdateGuidance`: tone progress, no close), kept its stored
  operation and so the update lock, and the card offered no update. The
  code keeps the lock in the browser's stored operation, not in server
  state. Lab run 2 (19 Nov 2026) confirmed on a server left stuck by the
  earlier build that a fresh browser session is not locked and offers the
  update, which then succeeded; the original profile no longer existed, so
  "the same browser stays locked" was not re-checked.
- **Contract.** The bounded 60 s wait now runs first
  (`preflight_host_idle_before_recovery_runtime`, before the kit's
  preparation); a refusal still present after it is the typed unchanged stop,
  written by `fail_update_preflight` itself for that check only (review
  correction below).
  A promotion checker that still finds the host busy after its bound, before
  the promotion intent, returns `runtime_package_manager_busy` or
  `runtime_operation_active`; `recovery prepare-runtime` reports it with the
  step and sentence `update.sh` already types, and `update.sh` ends with the
  `recovery_runtime_preflight_failed` / `package_manager_busy` unchanged stop
  (`recovery_runtime_preparation_attempted=0`: nothing was selected; the
  inert kit copy selects nothing and runtime-status says "none"). After an
  intent the same refusal is the existing `runtime_unsupported_protocol`
  and the promotion stays pending. Every other preparation failure keeps
  "unconfirmed". The Agent also clears the unit of the untyped preparation
  stop (record kept). The window shows that stop as closable ("stopped
  before changing the installed version"), with the read-only `sudo
  /usr/libexec/celikpanel/recovery runtime-status --lang en|tr` and what
  each answer means (review correction below); closing it gives the card
  back its update.
- **Schema / version transition.** None; two new recovery-runtime reason
  codes, produced and read only by the same release. The fixes are in the
  target release's `update.sh` and recovery kit, so they act on the update
  to alpha.137; a browser already locked by an earlier version is to be
  opened elsewhere, as lab run 2 confirmed (release notes).
- **Recovery behaviour.** Unchanged for anything after an intent or after
  services stop; a busy host before any change is no longer reported as
  something to recover.
- **Evidence.** Recovery-runtime tests (checker past its bound names package
  manager or operation; a busy answer then another refusal is the existing
  refusal; native child scenarios: busy before intent leaves no intent and
  runtime-status "none", busy after intent stays pending); `cmd/recovery`
  report; shell contracts (first wait before the preparation with its typed
  stop before the trap; a busy preparation is typed, an unsupported one is
  still "unconfirmed"); the Agent's clearing rule on the lab's exact record;
  the window on the lab's exact record (both languages). The live waiting
  line was found not observable (the Agent keeps only a failure's last
  line) and is not built.
- **Open.** A package run starting between the waits and the final checks,
  or between the promotion's two compatibility reads, still stops the
  update (unchanged, or an existing pending promotion). No live waiting
  state in the window. **No P0 item is closed.**

### Branch a137/update-preflight, review correction (what the owner is told about the untyped preparation stop; one first-check flag; no kit copy per retry; package scan counts only root-owned processes; no schema change; invariants 2 and 3; P0.2/P0.3 admission inputs; D-024; D-025; 2026-11-19, candidate alpha.137)

- **Defects (independent review of `ca652f6f9`, `b79309eac`).** The window
  said "Nothing was changed" for the untyped "preparation is unconfirmed"
  stop, which also covers failures after the kit's transition intent
  (prepared, launcher or selection published); its command had no
  `--lang`, while the notes quoted Turkish answers; the notes' manual
  `systemctl reset-failed 'celikpanel-self-update-*'` would also clear
  unresolved real failures the Agent keeps on purpose; the closed window
  left the card saying "did not complete"; "the lock is the browser's"
  was stated as fact unverified; `fail_update_preflight` took "no EXIT trap
  yet" for "nothing changed"; the early probe ran the preflight Agent
  before `validate_preflight_binary`; each retry after a busy stop left a
  `.promote-*` kit copy (`installPromotionBundle`: the rename met EEXIST
  and the stage stayed); `promotionHostBusyError` said
  `runtime_unsupported_protocol` by `Error` and `runtime_read_failed` by
  `ReasonCode`; the package scan counted any process by its `comm`, so an
  ordinary hosting account could hold every update, security releases
  included, with a process named `apt` or `dpkg`.
- **Contract.** The window and the card say what is verified: the
  installed version and its data were not changed; the recovery tool's own
  preparation may be partly done; the server owner runs
  `sudo /usr/libexec/celikpanel/recovery runtime-status --lang en|tr` (the
  page's language; the tool has had `--lang` since alpha.81), which only
  reads, and does what its answer says: no transition, prepared or verified
  complete -> start again; launcher installed or kit selected -> `recover`
  first; evidence unverifiable -> keep files and log, do not start. The
  notes, this contract and the page quote the same sentences. The notes'
  manual reset step is removed (the Agent clears the attempt's unit after
  the successful update). Typed preflight summaries
  (`package_manager_busy`, `update_preflight_refused`,
  `recovery_runtime_preflight_failed`, each `state=unchanged`) and the
  unconfirmed-preparation line read as "stopped before changing the
  installed version" on the card; any other summary keeps its words.
  `fail_update_preflight` writes its own summary only when the first
  check's local `update_preflight_reports_unchanged_stop` is set; every
  other caller keeps `die` / `fail_before_active`. The preflight binaries
  are validated before the first check. The promotion stage is removed
  unless it became the digest directory. `promotionHostBusyError` unwraps
  to `runtime_unsupported_protocol`. The package scan counts a
  package-manager name only for a process with a root real, effective,
  saved or filesystem user id; a process whose status cannot be read or
  has no well-formed `Uid:` line counts as before; one that ended while
  read is gone. PackageKit's daemon name gets the same owner rule before
  its idle proof.
- **Schema / version transition.** None. The update's own idle checks run
  the target release's Agent (`update.sh` requires `PREFLIGHT_AGENT` to be
  the trusted release's `bin/agent`; lab run 2 saw it) and the new kit's
  checker, so the scan rule acts during the update to alpha.137 already;
  only the panel's readiness gate before the press (the installed Agent)
  keeps the old rule until that update finishes.
- **Recovery behaviour.** Unchanged. A retry never had a safety problem; it
  no longer accumulates kit copies. Copies left by earlier releases stay
  (inert; removal listed for alpha.139).
- **Evidence.** Native child scenario "busy twice": no `.promote-*` left;
  checker test: `Error` and `ReasonCode` agree; Agent scan tests: an
  ordinary account's same-named process is not counted, root's and any
  root id is, an unreadable or malformed owner is, an ending one is gone;
  mounted window test (both languages: command with `--lang`, the note
  that it only reads, then the answers; never "nothing was changed");
  mounted card test (unconfirmed preparation and two typed stops with no
  recorded cause read as stopped, with the command only for the first);
  `deploy/test-update-preparation-stop-contract.sh` (the die line occurs
  once, both readers match it as recorded and nothing else, its only call
  precedes the release-recovery intent and the EXIT trap, the typed busy
  reports are the recovery tool's own text); the enrollment preflight test
  pins the flag and the validation order. Both shell tests now run in CI.
- **Lab (run 2, 19 Nov 2026, `e83a0fc41`).** A fresh browser session on a
  server left stuck by the earlier build: no lock, "check for updates"
  enabled, server ready, update offered; it succeeded and the new Agent
  cleared the old attempt's failed unit. No previous-attempt notice was
  shown in that session; "the same browser stays locked" was not re-checked
  (the original profile no longer existed). An ordinary account's processes
  named `apt` and `dpkg`: readiness ready and 50 of 50 checks idle; the same
  under root: busy. Found: after the unconfirmed stop the attempt unit's
  `OnFailure=` release recovery completed the kit transition once the lock
  was free, then logged "selected recovery entry could not be verified …
  runtime_changed" and exited failed until its next timer run (alpha.139).
- **Open.** What `comm` and user ids package tools have on every supported
  distribution was established from their sources and packaging, not
  measured on each. **No P0 item is closed.**

### Branch a139/programs-tab (a program and an AI app no longer take a domain from each other; what a domain holds is shown where it is removed; no schema change; invariants 1 and 3; D-022; D-024; D-025; 2026-11-19, candidate alpha.138)

- **Why it is here.** The three refusals below are admission decisions of
  lifecycle operations (an AI app's install and update, a program's deploy)
  that publish a service at a domain: by this contract's invariant 3 they
  stop the unsafe action at its boundary, and by invariant 1 a running
  service is not silently replaced.
- **Defect.** A domain is published to one of them at a time (the site's
  type is `runtime_app` or `service_app`). An AI app could be installed on a
  domain whose program was created (the type changes only at the program's
  deploy) or deployed, an AI app could be updated over a deployed program
  (the update publishes it again), and a program could be deployed while an
  AI app served the domain. Each took the domain from the other, while that
  one's unit kept running unreachable; the domain could then not be deleted
  (`refuseDomainDeleteWithRuntimeApp` / `...WithServiceApp`), and the page,
  following the plan and the type, no longer drew the card that removes it.
- **Contract.** `handleServiceAppInstall` refuses with `program_created`
  when the domain has a `runtime_apps` record or its type is `runtime_app`,
  before the availability probe, the confirmation or any record; the
  install's transaction (`createServiceAppInstall`) counts `runtime_apps`
  again, so a program created in between is refused the same way.
  `handleServiceAppUpdate` refuses with the same reason. `handleRuntimeAppDeploy`
  refuses with `app_installed` while a `service_app_installs` record exists,
  before any operation is recorded. Stop, start, logs, keys, settings and
  removal stay allowed on both sides. The domain list carries
  `holds_program` / `holds_app` (one query each for the whole list; absent
  when false and for a team member), and the page draws the card of
  anything a domain holds whatever the plan or the type say; a create or
  install form appears only where the plan includes it and the type takes a
  new one (`NEW_REFUSED_ON`, identical to the server's conditions), and on a
  domain serving the other kind nothing that would publish it again.
- **Schema / version transition.** No schema change; two additive response
  fields. Going back to alpha.137 brings back the earlier admissions.
- **Recovery.** A domain that already holds both (from an earlier release)
  shows both cards; the owner removes the one not wanted through its
  existing removal operation, after which the domain can be deleted.
- **Evidence.** `cmd/panel/service_apps_test.go`
  (`TestServiceAppRefusedWhereAProgramUsesTheDomain`,
  `TestServiceAppInstallTransactionRefusesAProgram`,
  `TestServiceAppUpdateRefusedWhereAProgramUsesTheDomain`),
  `cmd/panel/runtime_apps_test.go`
  (`TestRuntimeDeployRefusedWhileAnAppUsesTheDomain`),
  `cmd/panel/domain_app_records_test.go`;
  `web/tests/programs-section-alpha138.test.mjs` (the screen's refusal table
  read against the server's conditions in its source, the held cards per
  role, type and plan; the screen's rule checked against both server refusals, the type and a record of the other kind). Lab (one run, alpha.138 candidate): a direct AI app install on a deployed program's domain was refused with `program_created`, nothing recorded, the program answering 45 of 45 checks; a created program with its plan right closed was shown, removed and its domain deleted. Not producible in the lab: a domain holding both (no AI app installs on its Debian 13 / Ubuntu 24.04 servers).
- **Open.** The server's English fallback refusals still name "the Programs
  tab". **No P0 item is closed.**

### Branches a140/host-record-receiver and a140/dnsadd (the host-record receiver answers truthfully and in time; "Add…" for webmail's record; no schema change; invariants 2 and 3; D-022; D-024; D-025; 2026-11-20, candidate alpha.139)

- **Why it is here.** The host-record receiver and the remote DNS
  publication receiver are admission points of DNS mutations: invariant 3
  (stop at the boundary, nothing half applied) and invariant 2 (unknown is
  never said as a failure or a success) govern their answers.
- **Defect (alpha.135 lab).** A backup's request was answered CONFLICT for a
  record that did not exist: `applyRemoteDNSHostRecord` read the setup
  snapshot, which refuses the whole infrastructure zone when any hosted zone
  lies under or above it, and turned every review error into CONFLICT. Behind
  a domain deletion holding `serviceMutationMu` / `dnsPublicationMu` ~29 s, a
  request waited with an unbounded `Lock()` past the sender's 10 s header
  limit; the cancelled request then failed its re-authorization on the
  cancelled context and was answered 401 through a path that neither logged
  nor audited.
- **Contract.** A host record is refused because of another hosted zone only
  when that zone answers for the name (`readInfrastructureDNSSnapshotForHost`,
  exact candidate names; `OUTSIDE_ZONE`); zone-state refusals have
  `REMOTE_DNS_HOST_RECORD_ZONE_REVIEW`; CONFLICT is a clash at the name. Both
  receivers take the two locks by `TryLock` within 3 s
  (`lockRemoteDNSReceiver`) and otherwise answer 503 with `Retry-After`,
  nothing applied (host record: uncoded, so older secondaries read unknown;
  publication: `REMOTE_DNS_BUSY`); a credential read error after the locks is
  503, a definite revocation 401. Every host-record answer that applies
  nothing writes a journal line and an audit row with its code. The publish
  after a write is not cut short; a repeat is busy while it runs and `present`
  after. The setup review's zone-wide rule is unchanged; its overlap cause has
  its own blocker (`server_setup_infrastructure_dns_zone_overlap`) and peer
  join wait (`server_setup_peer_zone_overlap`).
- **"Add…".** The backup server's request (`webmail_address_dns_record.go`)
  maps any 503 to `busy` (licence codes keep their reason) and a delivered
  request without an answer to `unknown/no_answer`; the page re-asks once
  after 25 s with a new request identity and then leaves the decision to a
  person ("Ask again", the same confirmation). No polling sends a change.
- **Schema / version transition.** None; additive wire answers and one more
  outcome in this server's own answer. An older secondary reads ZONE_REVIEW as
  its generic refusal and the busy 503 as unknown; a newer secondary paired
  with an older primary keeps that primary's CONFLICT and unbounded wait.
- **Recovery.** A busy or unknown end applies nothing that a repeat could
  duplicate: the receiver is idempotent by content.
- **Evidence.** `cmd/panel/remote_dns_host_record_receiver_test.go` (busy over
  real TLS within the bound, child zone beside the main zone, zone-state
  codes, a sender that left, a repeat during and after a slow publication,
  the setup secondary's handling); `webmail_address_dns_record_tls_test.go`
  (the request over real TLS against the production receiver: the lab's
  situation ends added, busy, no answer then present, an older primary's
  CONFLICT); `server_setup_zone_overlap_test.go`; web
  `webmail-dns-add-alpha135.test.mjs`, `setup-zone-overlap-alpha139.test.mjs`.
- **Open.** The lab run on a real pair. The authentication layer's own 401s
  write no journal line. The setup review's zone-wide rule itself (a narrower
  rule is a separate lane). **No P0 item is closed.**

### Branches fix/db-delete-once and fix/ai-apps-truthful (a database is dropped once, bound to its identity; a held domain deletion says it waits; AI apps say what is missing; no schema change; invariants 2 and 4; D-024; D-025; 2026-11-20, candidate alpha.140)

- **Why it is here.** A database deletion is a two-step mutation (the
  engine's drop, then the panel's records) whose retry is the owner's
  recovery path: invariant 4 (durable checkpoint before the engine step,
  bounded idempotent continuation, never a second unknown mutation) and
  invariant 2 (unknown is not absent or failed).
- **Defect (carried item 12, shown before the fix).** Every press
  sent `DROP DATABASE IF EXISTS <name>`. After a lost answer, users or rights
  not all removed, or records not written, the record stayed listed; a
  database of the same name made meanwhile (the customer's own user keeps its
  exact-name rights until the deletion finishes; by hand; by a restore or an
  installer) was dropped by the next press with its content; the same on a
  domain deletion's retry.
- **Contract.** Before the first drop the panel reads the database's identity
  (`Agent.DatabaseIdentityV1`: PostgreSQL oid; this machine's MariaDB: the
  database directory's device, inode, inode generation and birth time;
  through a record's own credential: PostgreSQL oid, MariaDB none) and writes
  it to `panel_settings` `database_delete_v1:<id>` (state `sent`) before
  anything is dropped. `Agent.DropDatabaseOnceV1` drops only while the engine
  shows that identity (dropped / absent / replaced; a drop statement whose
  client failed is read again). After any of the three the marker is
  `dropped` and later presses only finish users and records; a database of
  the name made meanwhile is left with its users. A later press without an
  identity drops nothing (`DATABASE_DELETE_UNVERIFIED`). A verified refusal
  or failure clears the marker this press wrote; an unknown result keeps it;
  the records' transaction removes it (and markers orphaned by a cascade).
- **Held domain deletion (alpha.138 lab).** A removal held for the backup's
  zone-list confirmation with the reconciler armed reads as the same wait when
  the publisher is ready (the backup confirmed; the next check publishes it);
  "incomplete" only when the reconciler is not armed, set the removal aside,
  or no engine is ready. Read only.
- **AI apps (PR #338).** The generic install request for a component
  installed by version is refused before anything is queued
  (`COMPONENT_INSTALLED_BY_VERSION`); the AI apps' facts are additive; no
  lifecycle mutation is added.
- **Schema / version transition.** None. Additive panel setting rows, Agent
  RPCs and refusal codes. An older Agent has neither RPC, so a mixed pair
  drops nothing; alpha.139 ignores the marker rows (its deletion behaves as
  before).
- **Recovery.** A deletion interrupted anywhere is continued by the same
  Delete: before the marker nothing happened; with `sent` the next press is
  bound to the stored identity; with `dropped` it finishes without a drop.
  Nothing is retried automatically.
- **Evidence.** `cmd/panel/database_delete_once_test.go` (failed on
  alpha.139: lost answer on MariaDB and PostgreSQL, users left, no identity,
  the domain retry, a record's own credential), `database_delete_test.go`,
  `domain_deletion_pending_dns_test.go`; `cmd/agent/database_drop_once_test.go`
  (directory identity on real ext4); `component_installed_by_version_test.go`,
  `service_apps_os_test.go`; web `databases-page-alpha133.test.mjs`,
  `ai-apps-truthful-alpha140.test.mjs`.
- **Open.** No real MariaDB or PostgreSQL ran (lab). The create
  compensations still drop by name what their own request made; the
  "another database has the name" end has no in-panel way to close the
  record. **No P0 item is closed.**

### Branches security/s1-sql-rights, fix/pg-utf8 and fix/withdraw-open-webui (SQL from a file runs with the database owner's rights; administrator PostgreSQL sessions with a fixed search path; new PostgreSQL databases UTF-8 and closed to other accounts; Open WebUI withdrawn; no schema change; constitution 1; invariant 4; D-022; D-024; D-025; 2026-11-20, candidate alpha.141)

- **Why it is here.** A database restore is the owner's recovery path, and
  its load changes from the engine's administrator to the database's own
  account: invariant 4 (every refusal decided before the safety backup and
  before anything is written) and constitution 1 (the privileged Agent never
  runs customer content with root or engine-administrator rights).
- **Defect (tenant-isolation audit of 20 November 2026, shown before the
  fix on private engines).** A restore (local or from a remote destination
  the customer controls), the safety copy put back after a failed one,
  database, site and WordPress copies and the cPanel import loaded the file
  through `mysql` as root without sandbox mode or `psql` as postgres; the
  administrator's PostgreSQL sessions inside a customer database used that
  database's search path.
- **Contract.** One loader (`cmd/agent/database_owner_load.go`): MariaDB by
  the client with `--no-defaults --sandbox --local-infile=0` as the database's own user under
  the site's account (a client without sandbox mode is refused, never
  replaced; DEFINER written as the loading user; a binary-log gate read
  before anything is loaded); PostgreSQL over the protocol as the owner role
  in one transaction (an administrator role or a non-owner refused). The
  panel sends each database's stored account. Every administrator
  PostgreSQL client starts with `search_path=pg_catalog,pg_temp`
  (`cmd/agent/pg_admin_session.go`, guarded by a test). New PostgreSQL
  databases: template0, UTF-8, `ALLOW_CONNECTIONS false`, `REVOKE ALL … FROM
  PUBLIC`, open, read back; a database that cannot be closed is removed with
  the role this call made.
- **Schema / version transition.** None (schema 079). Additive request
  fields, refusal codes, the read-only `PostgreSQLDatabaseEncodingsV1` and
  the catalogue's `withdrawn`. A new Agent with an older Panel refuses
  restores and copies for lack of an account, before anything is written;
  going back to alpha.140 restores the earlier load path.
- **Recovery.** A refused restore changed nothing (no safety backup made);
  PostgreSQL keeps its single transaction; MariaDB puts the safety copy back
  with the same account's rights. Without the panel the package format is
  unchanged and the documented manual restore loads each dump as the
  database's own user.
- **Evidence.** `cmd/agent/sql_rights_engine_test.go` (four attacks fail on
  alpha.140 and pass here on real MariaDB 11.8.6 and PostgreSQL 17.12),
  `sql_rights_replay_engine_test.go`, `pg_admin_session_test.go`,
  `database_owner_load_test.go`, `sql_rights_linux_test.go`,
  `pg_utf8_engine_test.go`, `service_apps_withdrawn_test.go`.
- **Open.** No lab run yet. Moving a database to another PostgreSQL cluster
  still restores it with the cluster owner's rights; databases made before
  alpha.141 stay open to other accounts' sign-in; added PostgreSQL users
  lose their rights on what a restore makes again. **No P0 item is closed.**

### Branches security/s2-names and security/s3-files-mail (names, ports and files of another account or of the server are out of a customer's reach; schema 79 -> 80, triggers only; constitution 1; invariants 1 and 4; D-022; D-024; D-025; 2026-11-20, candidate alpha.142)

- **Why it is here.** Domain creation and deletion are lifecycle paths, a
  database trigger is a schema transition, and a site deletion's account
  steps and the one-time file-mode correction change native state:
  constitution 1 (authorize each action for its exact resources) and
  invariants 1 (the owner keeps authority: owner-changed modes and the
  owner's own `disable_symlinks` are kept) and 4 (refusals decided before
  anything is made; a compensation removes only what its operation made).
- **Defects (tenant-isolation audit of 20 November 2026, each shown before
  the fix by a test).** A customer's subscription could receive a name
  equal to, under or above another account's name or one of the server's
  own names (an existing infrastructure zone was handed to the new domain);
  two domain names derive one system account, and the compensation of a
  refused creation removed the other site's scheduled tasks and FTP logins;
  a Node.js site's port could be a port of the server's own services; nginx
  followed a link to another account's file; per-site configuration files
  were world-readable; customer directives could lift PHP limits or make
  nginx read files as root; Add domain read a subscription named in the
  request before the access check.
- **Contract.** One name rule in the panel (`cmd/panel/hostname_claim.go`)
  for every path that gives a subscription a name (create, alias, import,
  transfer) and again in the database (migration 080: domain insert, rename
  and move; alias insert and update; subscription owner change). An
  administrator's own subscription may hold such a name on purpose; an
  ordinary account is told the same whoever holds it. The account a name
  would get is checked before creation; the Agent proves an account's home
  before every step keyed by its name. Node.js ports from 3001-3999, never a
  server service's, refused again by the Agent. `disable_symlinks
  if_not_owner` in every block that serves files; per-site files 0640, the
  hosting base 0711, corrected once with owner-changed modes kept.
- **Schema / version transition.** 79 -> 80: six triggers, no table,
  column or row changed. A database that already holds an overlap migrates
  and keeps working (only a newly given or moving name is compared); an
  older release refuses the ledger, and going back to alpha.141 is the
  pre-update snapshot restore. Additive: the refusal codes
  `HOSTNAME_NOT_AVAILABLE`, `APP_PORT_NOT_ALLOWED`, `TRANSFER_NAME_OVERLAP`,
  the Agent answer `site_identity_exists`, the site-part outcome `refused`,
  three kinds in Problems now, one Agent receipt file
  (`tenant-file-modes-v1.done`).
- **Recovery.** The update deletes and renames nothing: names and ports an
  installation already holds stay and are listed in Problems now with what
  to do; a deletion that meets another site's account completes for its own
  parts. Every file change is native nginx configuration or a file mode
  that keeps working without the panel; the owner undoes it with `chmod` or
  his own `disable_symlinks`, and CelikPanel keeps his choice.
- **Evidence.** Proof tests that fail on alpha.141 and pass here:
  `TestNameRuleProof*`, `TestNameRuleParentLookupWaitsForTheAccessCheck`
  (cmd/panel), `TestDeleteSiteLeavesAnotherSitesAccountCrontabAndLoginsAlone`,
  `TestNodeVhostRefusesAPortOfTheServersOwnServices`, `TestTenantIsolation*`
  (cmd/agent, internal/services); `TestSchema79DatabaseWithOverlapsUpgradesAndKeepsWorking`;
  the link rule against Debian 13's nginx 1.26.3; the release-recovery lab
  pins schema 80.
- **Open.** No lab run yet. The web server's group can still read every
  site folder (the link rule is the barrier until one group per site);
  account names are derived from domain names; mail is signed for any
  hosted domain (the next release). **No P0 item is closed.**

### Branches security/s3b-mail-signing, security/s1b-pg-leftovers and fix/a143-lab-corrections (mail signed only for the sender's own domain, corrected after the independent review in fix/a143-mail; PostgreSQL databases made before alpha.141, corrected after the independent review in fix/a143-pg, the cluster move taken out; the alpha.142 lab's four corrections; schema 80 -> 81, triggers only; constitution 1; invariants 1, 2, 3 and 4; D-022; D-024; D-025; 2026-11-21, candidate alpha.143)

- **Why it is here.** The mail repair step at the panel's start writes
  native OpenDKIM and Postfix settings; the PostgreSQL loop changes native
  database rights; a database trigger is a schema
  transition; a site deletion's application-unit cleanup and the one-time
  mode correction are lifecycle steps: constitution 1 (authorize each action
  for its exact resources) and invariants 1 (owner authority: owner-edited
  `opendkim.conf`, milter settings and file modes are kept), 2 (verified
  state before claims: every close and undo reads its result back; an
  answer lost after the transaction began is unknown and settled from the
  engine, never taken as nothing changed), 3 (no duplicate mutation from
  polling: reading the PostgreSQL page or Problems now changes nothing;
  closes are serialised and a failed one is not retried every hour) and 4
  (refusals decided before anything is made).
- **Defects (each shown before the fix by a test).** OpenDKIM signed any
  message whose `From:` named a hosted domain, for authenticated and local
  clients and on port 25, so mail with another customer's address left with
  that customer's signature (the independent review of the first version
  found: an out-of-office reply could answer, signed, from another account's
  address; site mail was signed by its `From:` while `authorized_submit_users`
  was not the panel's, yet shown as in place; the port-25 list overrode the
  owner's later filters and outlived OpenDKIM; a restart missed after the
  rename was never made; the state was recorded only at the start; Arch was
  advised a line its OpenDKIM refuses; rollback wrote defaults out);
  PostgreSQL databases made before alpha.141 kept
  PUBLIC's CONNECT and TEMPORARY (the independent review of the first
  version found: an answer lost after COMMIT deleted the undo's record, a
  failing close was retried hourly and hidden, roles using a database
  without owning anything were not seen, a role name could end a guard's
  dollar-quoted body, the scan grew with the page, and a database an
  administrator opened again warned forever); from the alpha.142 lab: a customer's
  subdomain inside its own domain under a server or administrator name was
  refused, the administrator was told a far holder, a failed Node.js unit
  blocked its site's deletion, and kept owner modes were not named.
- **Contract.** `SenderMacro {auth_authen}` ties the signing key to the
  login; the port-25 smtpd gets `main.cf`'s milter list without OpenDKIM,
  recomputed at every start and mail filter step and removed at the first of
  them after OpenDKIM is no longer set up or listed (a `main.cf` list with
  `$variables` or `{ }` groups keeps CelikPanel's earlier port-25 value and
  says so, `port25_variable_own`, or reports `port25_variable`); an
  out-of-office reply answers only from the mailbox's own address or a
  forwarder to it from the same account's domains (panel and Agent; earlier
  replies are rendered again without a foreign address, said once and
  audited, at every start, every hour and right after every operation that
  changes who holds a name or where an address delivers, under the mail lock;
  a rewrite that cannot be made turns the reply off, or, where that cannot be
  applied either, is a Problems-now line per mailbox retried hourly); signing is shown as in
  place only when `authorized_submit_users` is `root, vmail`, and every path
  that changes signing records its state (an early return is unknown); a
  build without `SenderMacro` keeps the earlier configuration, says so and is
  never advised the option.
  An older database is closed by itself only with untouched default rights,
  no unrecorded role with any footprint inside it, every recorded user's role
  present, no monitoring or replication role on its cluster, and after a
  day's watch (the first round at least 24 hours and at least 24 rounds after
  the watch began; a change of its rights, roles inside, owner or recorded
  users starts it again; a role outside the records seen connected once ends
  it); otherwise listed with one confirmed close. A close answers closed,
  verified not closed, or unknown; unknown keeps the record and is settled
  from the engine's state before anything else; a failed close keeps its
  reason and is tried again only when the facts change or the administrator
  presses; closes are serialised. Every close has an exact undo (panel and
  plain SQL); a database an administrator opened again stays on the page as
  that choice, out of Problems now, never closed by itself. The cluster move
  is unchanged from alpha.142 (its owner-rights load was taken out; ROADMAP
  security series item 6). The name rule exempts N when the receiving
  account holds R with N under R and R under a server name or an
  administrator-held name; everything else stays refused, in the panel and
  in migration 081. `RemoveAppUnit` runs `systemctl reset-failed` for the
  exact unit before its unchanged proof; the mode correction names every
  kept mode.
- **Schema / version transition.** 80 -> 81: migration 081 drops and
  recreates the six triggers of 080 under the same names; no table, column
  or row, so it applies on a database that holds overlaps; an older release
  refuses the ledger and going back to alpha.142 is the pre-update snapshot
  restore. Additive: `WireMailFiltersResponse.signing`, the Problems-now
  kinds `mail_signing` and `postgresql_databases_open`, the build-gated Agent
  calls `PostgreSQLPublicAccessScanV1/CloseV1/UndoV1` (answers `unknown`,
  `missing`, `replication`), panel_settings rows
  `postgresql_public_v1:<id>` and `postgresql_public_list_v1`.
- **Recovery.** A new `opendkim.conf` is checked with `opendkim -n` before
  the rename and put back if OpenDKIM does not run with it, at the start and
  (since the second review) in `ConfigureDKIMSigning`; Postfix writes
  are undone in reverse order on any failure (a setting that was at its
  default is removed again) and Postfix reloaded; an OpenDKIM restart is
  recorded as owed before the rename and made at the next start after an
  interruption; during a restart mail passes unsigned where both milter
  lists are CelikPanel's (`milter_default_action = accept`), and where either
  is the owner's his `milter_default_action` or Postfix's default
  `tempfail` applies (a sending server retries; a person on 587 sends again). A close interrupted anywhere leaves the database untouched or closed with
  its grants, and the panel's record of it until the engine shows which; an undo whose database changed since is refused
  and changes nothing. Everything is native configuration and rights that
  work without the panel; the owner undoes them with the plain settings or
  statements named in `docs/TENANT-ISOLATION.md` and `docs/DATABASE-USERS.md`.
- **Evidence.** `TestMailSigningKeyFollowsTheLoginNotTheFromHeader` and the
  distribution matrix's real OpenDKIM on Debian 12/13 and Ubuntu 22.04/24.04;
  the mail fix round's `TestMailAutoresponderRefusesAnotherAccountsAddress`,
  `TestMailAutoresponderStoredForeignAddressIsRemovedAtStart`,
  `TestMailSigningLocalSubmitDecidesTheState`,
  `TestMailSigningPort25FollowsTheOwnersLaterMainList`,
  `TestMailSigningOwedRestartIsMadeAtTheNextStart` and the matrix's real
  `postconf` cases;
  `TestS1bClosingAnOldDatabaseKeepsItsUsersAndRefusesOthers` and the fix
  round's `TestS1bFix*` on a private PostgreSQL 17.12 (an answer lost after
  COMMIT, column rights, settings, policies and user mappings, a role named
  to end a dollar-quoted body, a recorded user without its role, a logical
  replication subscriber, 300 databases in one scan session), the panel's
  `TestPGPublic*`; `TestOwnSubdomainUnder*RuleAndTriggersAgree`,
  `TestSchema80DatabaseWithServerZoneOverlapsUpgradesAndLetsOwnSubdomainsIn`,
  `TestOlderReleaseRefusesALedgerWithTheOwnSubdomainEntry`,
  `TestAppUnitRemovalForgetsAFailedUnit`,
  `TestTenantIsolationModesAreTightenedOnceThenLeftToTheOwner`; the
  release-recovery lab pins schema 81.
- **Open.** No lab run yet. Arch Linux's OpenDKIM has no `SenderMacro`:
  mail sent with a login is still signed for any hosted domain its `From:`
  names there; databases the panel does not record are not touched; a
  subdomain made under the exemption is still listed in Problems now; a
  SQL_ASCII PostgreSQL server is still unchecked in a lab; the closing was
  run on PostgreSQL 17 only; a move still runs customers' database code with
  the administrator's rights. **No P0 item is closed.**

### Branch fix/a144-lab-corrections (the alpha.143 lab's six findings and one security correction of webmail's address; no schema change; constitution 1 and 3; invariants 2, 3 and 4; D-022; D-024; D-025; 2026-11-22, candidate alpha.144)

- **Changes that outlive the page (invariant 4, constitution 3: refresh and
  timeout never authorize duplicate work).** An administrator's PostgreSQL
  close or undo, a new mailbox and an out-of-office reply ran on the
  browser's connection: leaving the page cut the Panel between the Agent's
  work and its record (lab: "sent, not yet confirmed" for a close that had
  finished; a mailbox on the server without a row). They now run under the
  request identity (D-029) on a detached context with their route's limit.
  What each interruption leaves: the page left — nothing (the change and
  its record complete); the Panel stopped mid-change — the request row
  `interrupted` (answered "not known"), a close's record `sending` settled
  from the engine once the Agent confirms nothing of it runs, a mailbox
  possibly on the server without a row (now said plainly, with the
  administrator's adoption); who acts: nobody for the first, the
  administrator reads the page again for the second.
- **Adoption.** `Agent.MailboxOnServerV1` reads, changing nothing,
  Dovecot's users file, Postfix's map and the message count of the folder
  under the mail lock; the Panel adopts only CelikPanel's own form (the
  address's own folder, no uid/gid/home/shell, a size limit) with no
  message, looks for an existing row again under the mail lock, and
  replaces the password through `Agent.UpdateMailPassword` before the row
  is committed; everything else stays the owner's (D-022).
- **Alias DNS (invariant 2).** What CelikPanel added for an alias is kept in
  `panel_settings` `alias_dns_v1:<alias>` (version 1, zone and records),
  written in the same transaction as the records; removal deletes exactly
  those, while the zone belongs now to the account of the alias's domain now
  (after a subscription transfer both moved, and the records go; in a zone
  held by another account nothing is removed, the note is cleared and the
  Panel's log names the record). A publication that does not finish marks the zone
  (`alias_dns_unpublished_v1:<zone>`) and the Panel's hourly round publishes
  it; it never stops a domain's deletion, also for a domain whose own DNS
  is managed elsewhere; a mark whose zone's DNS mode cannot be read is kept
  for the next round. Aliases made before alpha.144 have no such note and
  get no record until they are added again.
- **Webmail's address (constitution 1).** Only `index.php` runs; the linked
  folders give out static files only; dot-files and backup-looking names
  are refused. Earlier address files are CelikPanel's own form, read as
  stale, and rewritten once at the Agent's start (nginx -t, reload, the
  earlier file put back on failure); an owner's file is kept with the text
  beside it. Either outcome is a Problems-now line until the file is in the
  current form (`Agent.WebmailAddressFormsV1`). An automatic rollback to
  alpha.143 treats the new file as the owner's and keeps it: webmail keeps
  serving, nothing is reopened, and later webmail address changes are
  refused as owner-edited until the update is made again.
- **Traffic logs after the nightly rotation (invariant 4, constitution 2:
  permission normalization is a mutation).** nginx's workers (`www-data`)
  could not pass through `/var/log/celikpanel` (0750 `root:celikpanel` on the
  owner's server, read on 22 November 2026), so after each rotation they
  logged `[emerg] … (13: Permission denied)` and kept writing into the
  rotated file. Once at the Agent's start (receipt `log-root-modes-v2.done`):
  the folder, root-owned at a mode CelikPanel produced, 0700 → 0711 or
  0750 → 0751; its traffic folder 0755 → 0710 owned by root and the web
  server's group (only the workers pass; no site account opens another
  site's log); traffic logs readable by others 0644 → 0640; the certificate
  tool's log folder stays 0700; any other mode (kept with its owner and
  group), a traffic folder at 0710 whose group is neither the web server's
  nor one CelikPanel gave it (root, celikpanel), a link or another owner is
  kept and named. New installations make the log folder 0711 and the
  traffic folder 0710 with that group whatever the umask, and a site's
  first log 0640 before nginx opens it; the web server's account is looked
  up only to make them (a failed lookup leaves the site's traffic setting
  as it was, one journal line). CelikPanel's rotation file makes each new
  log 0640 for that account (managed text: an owner-edited file is kept).
  No reload: the workers reach the current files at the next rotation.
  Still readable by programs that run as the web server's own shared
  account (Node.js sites not yet moved into their own account, the
  distribution's default PHP pool where it is on): the logs hold time and
  byte counts, no addresses, and those programs already read every site's
  served files.
- **Evidence.** `TestA144*` (panel), `TestMailboxOnServerReadsOnlyCelikPanelsOwnForm`,
  `TestLogRootIsMadePassableWhateverTheUmask`, `TestLogRootBecomesPassableOnceAndKeepsTheOwnersModes`,
  `TestTrafficLogsReachOnlyTheWebServerWorkers`,
  `TestTrafficFolderAt0710WithTheOwnersGroupIsKept`,
  `TestTrafficLogrotateMakesEachNewLogClosed`, `TestTrafficLogNeedsTheWebServerAccountOnlyToMakeIt`,
  `TestTrafficSettingStaysWhenTheWebServerAccountCannotBeRead`,
  `TestWebmailAddress*` (agent); the detached tests fail with the guard
  removed (the lab's "sending/lost" record, no mailbox row, no reply copy).
- **Lab.** One run on 22 November 2026 (a Debian 13 PowerDNS main and an
  Ubuntu 24.04 BIND backup, both updated from the alpha.143 state through
  the panel's own update page; lab-only label alpha.152 built from
  `6ed1f94a0`): no hard failure; the webmail address correction, the
  detached routes, the adoption refusals, the alias records and the
  traffic folder modes behaved as stated above (see the release notes'
  "Checked in the lab"). It found that webmail cannot send mail (its
  configuration hands mail to port 587 without STARTTLS; older than this
  branch) and two display findings, planned for alpha.145.
- **Open.** The other Panel handlers that pass the browser's
  context into an Agent change are listed in the pull request for a later
  lane; an alias that is a zone of its own still gets no DNS (no zone is
  created for it); the lab's not-checked items are listed in the release
  notes. **No P0 item is closed.**

### Branch fix/a145-webmail-send (webmail's local door closed; webmail can send; the alpha.144 lab's two display findings; no schema change; constitution 1 and 3; invariants 2 and 4; D-022; D-024; D-025; 2026-11-23, candidate alpha.145)

- **Webmail's local door (constitution 1).** The socket
  `/run/celikpanel-webmail.sock` is 0666 (nginx makes it so): every account
  of the server could read every file of Roundcube's `public_html` (plugins,
  skins, `program/`) and run any `.php` there. It now answers a closed list
  (`/webmail/`, `/webmail/index.php`, style sheets under `/webmail/skins/`,
  CelikPanel's PHP check), which is all the Panel's readiness check and the
  Agent's PHP-tool proof ask. Earlier forms are CelikPanel's own (exact
  text) and rewritten once at the Agent's start before the RPC service
  (`nginx -t`, one reload, the earlier file put back on failure, the start
  goes on); an owner's file is kept with CelikPanel's text beside it and a
  Problems-now line (the address kinds with no address); the text beside it
  goes by name with webmail. The socket is not moved and its mode is not
  changed.
- **Webmail's configuration (invariant 4: a rewrite is a mutation).**
  `config.inc.php` in CelikPanel's earlier text (exact equality, with or
  without the address lines) is rewritten once at the Agent's start, owner
  and mode set on the new file before the rename, `des_key` kept; a failed
  write leaves the file as it was, is said as "rewrite failed" (the cause
  and a restart, never a hand edit) and is tried again at the next start.
  An owner's file is kept, CelikPanel's text beside it (0600), one
  Problems-now line while it cannot send (read live; goes by itself).
- **Alias DNS (invariant 2).** A zone's alias wait mark is cleared only
  after a publication of the zone's current ledger completes under the
  publication locks (the held republish, the follow-up after a pending
  publication, or a fresh publication by the hourly round's step); a record
  saved later keeps its mark.
- **Rollback.** Going back to alpha.144 keeps webmail sending and the local
  door closed; alpha.144 treats both new texts as owner-edited (webmail's
  configure step, its PHP move and the address lines are refused until the
  update is made again).
- **Evidence.** `TestA145*` (agent and panel), `web/tests/a145-webmail-send-lab.test.mjs`;
  the distribution configuration matrix renders the new local-door file and
  checks it with nginx; an independent review ran it on a real nginx.
- **Lab.** Open (the list is in PR #357).
- **Open.** The Webmail card still offers Repair while webmail cannot send;
  the "cannot send" reading skips an owner's own certificate options and
  `/* */` comments; an owner's own block proxying to the socket gets only
  the sign-in page and style sheets. **No P0 item is closed.**

### Branch fix/d1-stuck-operation (a durable operation whose Finish failed is settled by the running panel; the heartbeat stops before the lease can end; no schema change; constitution 2 and 3; invariants 2 and 4; P0.2; D-024; D-025; 2026-11-23, after the alpha.145 lab)

- **The defect (alpha.145 lab, D1).** One unanswered lease renewal stopped
  an operation's worker while its Agent step ran on; the Agent refused
  Finish while the step was active, and the Panel returned without settling
  its row. The row stayed `running` and every component or setup change was
  refused until `celikpanel-panel` restarted.
- **Invariant 2 (a timeout is not proof of failure, success or permission
  to start again).** The running panel now reads the Agent's job, changing
  nothing, until the job has ended, then settles the one row with the code
  startup recovery runs (`reconcileInterruptedServiceOperationLocked`, one
  function for both). A job the Agent has no record of is unknown, not
  ended: the row is left unsettled. An Agent that answers no read for two
  minutes leaves the row unsettled and the process lock released. While
  the interrupted job is still active, the Agent refuses every other lease,
  so no two privileged steps run at once; once it has ended, firewall,
  DNS, mail TLS and similar standalone changes are admitted again (they
  take the lock, not the row) before the interrupted install is run again
  at the panel's next start, and may run beside a half-finished component.
  What the administrator sees meanwhile: component and setup changes are
  refused with the unsettled words (check the Agent, then restart the
  panel's web process); while the old job is active, a standalone change
  gets the Agent's "another change is still running" refusal. Not gated by
  design: a half-finished install must not block a firewall change.
- **Invariant 4 (retrying a transient read is not re-running a mutation
  whose outcome is unknown).** What changes: an install, install-together,
  remove-together, mail profile, runtime or setup install whose job ended
  `service_mutation_lease_expired` (its step may have succeeded) is run
  again from its start by the running panel about 20 s after the Agent
  hiccup, instead of after a person's restart. The bound: once per row and
  running panel, held in memory; every restart allows one more, as before.
  The assumption it rests on: the install steps are safe to repeat (the
  startup design already assumed it). A webmail update or address is only
  read. The settle's retry loop asks again only errors raised before the
  first privileged sync. A run again the Agent refuses because the host is
  busy is asked again for two minutes, then left unsettled in a running
  panel; at startup, where there is no further step, the row ends with
  what is true ("could not be run again because the server stayed busy;
  what its first run did is not known"; the administrator checks the
  component) and other changes are admitted again. Never "not started".
- **Heartbeat.** The worker is stopped on the Agent's definite answer, or
  45 s after the last renewal the Agent answered (counted from when it was
  sent). A renewal may wait for the whole time that remains, an unanswered
  one is asked again about a second later, and the first one is scheduled
  from when the lease was asked for: the stop comes at the latest 15 s before
  the Agent's 60-second lease can end, and is logged with its cause (15 s and 20 s until
  v0.1.0-beta.11). A running package manager is outside this stop: it finishes by itself. The rule governs every standalone
  mutation too (firewall, DNS, mail TLS, certificates, VPN, webmail). The
  Agent's lease rules are unchanged.
- **Schema or version transition.** None. The settling phases and refusal
  reasons live in memory (laid over reads); rows are written with existing
  phases and codes. The one new stored value is the alert kind
  `service_operation_unsettled`, which the previous release shows with its
  general alert line. A setup install's row also keeps its accepted point
  updates in `operation_data` (an additive key the previous release
  ignores).
- **Recovery behaviour.** Startup recovery is the same function; a row that
  cannot be settled is named on its screen, in every refusal and in
  Problems now (the server owner checks the Agent, then restarts the
  panel's web process).
- **Evidence.** `cmd/panel/d1_stuck_operation_test.go` (a step-counting
  fake Agent: no overlap, a restart during the second run, webmail update
  and address, install, mail profile, the bounds, the heartbeat stop
  measured against a scaled lease), `web/tests/d1-stuck-operation.test.mjs`.
- **Open.** No real-system proof yet (lab steps L1–L8 in the pull
  request); whether every install path is truly safe to repeat after a
  successful first run is observed in the lab (L3), not proved; P0.2 is
  advanced for an Agent unavailable mid-operation, not closed. **No P0
  item is closed.**

### Branch fix/a149-db-limits (the Agent changes no privileged database account on the panel's word; database users' limits through the Agent; no schema change; constitution 1; invariant 4; D-022; D-024; D-025; 2026-11-26, candidate alpha.149)

- **Why it is here.** It changes an access gate of the privileged Agent:
  every Agent call that acts on a database account the panel names (a
  password, a lock, a drop, a revoke, limits, a database's owner as owner and
  recipient of objects) or drops, empties, loads into or opens a database.
- **Contract.** The Agent itself reads what the account holds and refuses,
  nothing changed, unless it is an ordinary account; the same test runs again
  in the write's own transaction (PostgreSQL) or compound statement
  (MariaDB); a state that cannot be read refuses
  (`cmd/agent/database_account_guard.go`, docs/DATABASE-USERS.md). A
  database's owner passes the same rule (only `celikpanel_admin` while it is
  not a superuser and a member of no `pg_*` role). No Agent call touches the
  engine's own system databases. A refusal is a code the screens word.
- **The trust boundary this gives.** On PostgreSQL 16 and later it is a real
  boundary against a taken-over panel. On MariaDB and on PostgreSQL 15 or
  older the panel's own database account already holds rights of that weight
  (DATABASE-ADMIN-ACCOUNT.md: `ALL PRIVILEGES ON *.* WITH GRANT OPTION`;
  CREATEROLE before 16 can grant itself the `pg_*` roles), so there the
  refusal guards against mistakes, not against a taken-over panel. A database
  of another site is protected by the panel's checks only.
- **Schema / version transition.** None. Additive answer fields
  (`account_refused`, `account_refused_name`) and records in
  `panel_settings` (`db_role_limits_v1` gains `connections`, `unknown`,
  `prev`; `db_limits_unapplied_v1`), which alpha.148 ignores. Going back to
  alpha.148 restores the earlier calls; the refusal keeps no state.
- **Recovery.** A refusal changed nothing; the server's administrator acts on
  the server itself. A local MySQL in MariaDB's place is not managed
  (`unsupported_engine`); an account the administrator removed by hand counts
  as gone, so a deletion then goes through.
- **Evidence.** Unit tests per call and engine in `cmd/agent` (the guard,
  the owner, system databases, MySQL in MariaDB's place) and `cmd/panel`
  (limits records); the real-engine test
  `database_account_guard_engine_test.go` (a lab step).
- **Open.** No lab run yet (the pull request's lab list). The PostgreSQL rule
  does not look at parameter privileges, direct EXECUTE grants on
  administrator functions or roles that own objects a superuser runs.
  **No P0 item is closed.**

### Branch security/s1-signin-proof (security lane A2, slice S1: the sign-in proof is handed out and checked when present; no schema change; constitution 1 and 3; invariants 1, 2 and 6; D-022; D-024; D-025; 2026-11-29)

- **Why it is here.** It changes the panel's access gate (`requireAuth`).
  The sign-in cookies (security lane A1, alpha.148) carry `__Host-` names, so
  another host name under the same domain can no longer set them; cookies do
  not separate ports, so a website or service on the panel's own host name
  still receives them and can set them. That stays true after this slice:
  **that host name should serve the panel alone.**
- **Contract.** Every place that puts a new session token in the session
  cookie (sign-in, its second step, the three two-factor changes, "Log in as",
  Return) goes through `issueSessionCookie` (`cmd/panel/signin_proof.go`),
  which also sends `X-CelikPanel-Session-Proof` = HMAC-SHA256 under a key
  derived from `secret.key` of the label `celikpanel-signin-proof/v1` and the
  token, with `Cache-Control: no-store`. The transition's carry-over and
  `/auth/me` never send it; no endpoint hands out the proof of an existing
  session for the cookies alone: "Log in as" and Return send the new
  cookie's proof only when the request carried the proof of the session it
  came on (for Return, the "Log in as" session's proof), and set the cookie
  alone for a request without the header. The panel's page
  (`web/src/auth/sessionProof.ts`, imported first) keeps the proof in the
  panel origin's local storage (in memory for the tab when the browser blocks
  storage; the person then signs in again when the tab closes, when the page
  reloads and in every new tab) and sends it, or `absent`, with every
  same-origin `/api/` request. When a sign-in's answer arrives without the
  proof (something in front of the panel removed the header), the page sends
  no header until a proof arrives, as the release before, and the sign-in
  page says so once. `requireAuth` checks it right after the
  session is read and before anything that writes or ends a session: a
  request whose header is wrong or `absent` is answered 401
  (`SIGNIN_PROOF_MISMATCH`, `SIGNIN_PROOF_MISSING`, or
  `SIGNIN_FROM_BEFORE_UPDATE` for a session from before the first start) and
  writes nothing (no `last_seen`, no session ended, no `Set-Cookie`). Only
  `POST /api/v1/auth/logout` is accepted with a wrong proof. A request without
  the header passes as before (`proofRequired = false`). The `/dbtool/` proxy
  removes every `X-CelikPanel-*` header both ways.
- **What it does.** A cookie that a service on the panel's host name plants
  in the browser no longer puts the person into another account: every
  request of a page of this release is refused before anything is done, and
  the sign-in page says what happened. Two exceptions: for 24 hours after the
  first start, a session opened before the update, planted into a browser
  whose page holds no proof, is carried (such a session has no proof); and a
  browser whose sign-in answers arrive without the proof (something in front
  of the panel removes the header) sends no proof and is protected only as in
  the release before, until a sign-in's answer delivers the proof.
- **What it does not do.** A cookie read by such a service still works alone
  (a request without the header passes) until the proof is required in a
  later slice; such a service can still sign the person out (planting or
  flooding cookies). Nothing defends against a script running on the panel's
  own pages. The database tools still open on the panel's origin.
- **Schema / version transition.** None. One `panel_settings` row,
  `auth.signin_proof_since`, written once (`INSERT OR IGNORE`) by the first
  real start before the panel serves; `--check-startup-readiness` returns
  before that point and writes nothing. A failed write leaves it unknown:
  then no session from before is carried and everyone signs in once (the
  failure is only written to the panel's log; no "Problems now" line shows it).
  Sessions from before the first start are carried for a page that sends
  `absent` (not "Log in as", only on `/api/`); they end by their own 24
  hours. A carried session cannot open "Log in as" (401
  `SIGNIN_FROM_BEFORE_UPDATE`; nothing is created: no session, no cookie, no
  audit row of a "Log in as"; the carried session's own use is recorded as
  for any request it makes; one sign-in ends it). A
  wrong proof is never carried. The slice that makes the proof required
  comes at least 48 hours after this one was installed: a session from
  before the update lives up to 24 hours after the first start, and a "Log
  in as" session opened from it by a page of the earlier release (no header)
  can live 24 hours more.
- **Recovery.** An update that returns before the new panel starts leaves
  nothing of this slice (the row is written only by the real start). An
  older release that runs again ignores the row, the header and the stored
  proofs; if this release later starts again, the row keeps its first
  moment, so sessions opened under the older release are refused once
  (`SIGNIN_PROOF_MISSING` or `SIGNIN_PROOF_MISMATCH`) and the person signs in.
- **Evidence.** `cmd/panel/signin_proof_test.go` (`TestSigninProof*`) and
  `web/tests/session-proof.test.mjs`; lab steps in the pull request.
- **Open.** No lab run. The proof is not required yet. **No P0 item is closed.**

### Branch security/b1-dbtools-port (security lane A2, slice B1: the database tools open on their own door, port 1924; no schema change; constitution 1 and 3; invariants 1, 3 and 6; D-022; D-024; D-025; 2026-11-30)

- **Why it is here.** It changes the panel's access gate (the admission
  after the session cookie is read becomes one function, used by
  `requireAuth` and by a new door), adds a second listener to the panel
  process and a firewall step after the panel's start.
- **Contract.** `admitSessionCookie` (`cmd/panel/middleware.go`) is the
  admission `requireAuth` ran inline before: on the panel's port it behaves
  exactly as before (the existing `requireAuth`, sign-in cookie and sign-in
  proof tests run unchanged). The tools' door (`dbtool_gate.go`) uses it for
  `/dbtool/<tool>/` paths without the sign-in proof (a navigation carries
  none; the one-time pass and the tools record's binding to the panel
  session stand in its place) and counts a tool request as use of the
  session only when the person made it (a form or a query sent - an unsafe
  method - or a navigation, in a window or a frame, with the browser's user
  mark; fix round 1, words of the second fix round). The pass (`POST /api/v1/dbtools/<tool>/pass`, `dbtool_pass.go`)
  goes through every gate of an `/api/` request; team members are refused
  there. The listener (`dbtool_listener.go`) is a second `http.Server` with
  its own handler and the panel's TLS configuration, started in `main` only
  after the startup gate opened; a bind failure, the end of serving or a
  panic is recovered, logged and shown (Problems now, the tools card) and
  never ends the process. `/dbtool/` on the panel's port is a redirect that
  reads no cookie (`dbToolPanelOriginRedirect`, before every
  authentication). Port 1924 is reserved where a port is newly chosen
  (`internal/panellisten` `ChoiceRefusal`: the panel port, by the panel and
  the Agent; a Node.js site's new port, by the panel); it is not in the
  shared rule that decides whether an existing site is rendered or moved
  into its limits (second fix round, point 1), so a Node.js site whose
  recorded port is 1924 keeps it and everything it had, asked for before every bind (a program the
  panel does not know about that uses 1924 and is stopped at that moment
  cannot be detected); both tools' catalogue entries ask the firewall for
  TCP 1924, which the desired set holds only while the door can use the
  port (no conflict of any cause, HTTPS on; second fix round, point 2).
- **What it does.** phpMyAdmin and phpPgAdmin open from the panel on their
  own origin (`https://<host>:1924`), with their own page policy; no tool
  content is served on the panel's origin any more. Every tool request is
  admitted again with the panel's sign-in, licence, suspension and role.
- **What it does not do.** The sign-in proof is still not required (slice
  S2): until then a panel cookie read by a service on the panel's host name
  is the whole panel session from anywhere, and with it a pass and the
  person's open tool sign-in. The tools cookie and the panel cookie together
  reach an open tools session only from the person's own network address
  (the same NAT, a VPN exit, the same IPv6 /64). A tool's own cookies stay
  in the panel's memory (fix round 1): such a service can no longer read or
  plant a tool sign-in. The tools' local server still listens on
  `127.0.0.1:8306` for every local account; without a live tool session's
  cookie a local program has only what it had in alpha.152; uploads through
  phpMyAdmin stay limited to 1 MiB (slice C). A page on another origin of
  the same site can still navigate the person into a tool (it cannot read
  the answer). A script on the tools' port can still sign the person out and
  act with the database login open in either tool. **That host name should
  serve the panel alone.**
- **Schema / version transition.** No schema change. What is written: one
  `panel_settings` row, `dbtools.firewall_opened` (written like
  `auth.signin_proof_since`, only by the real start's firewall step), when
  that step lets 1924 in by itself or first finds it applied; the existing
  `monitoring_alerts` rows and alert mail of the door's Problems now kinds;
  `sessions.last_seen_at` when a tool request is use of the panel session.
  Passes, tools sessions and the tools' cookie jars live in the panel's
  memory (a restart ends them). The firewall step uses the existing sync
  (`syncFirewallLocked`, an Agent firewall job) at most once per
  installation, at least three minutes after a start, on a quiet server (no
  update just admitted, no panel or Agent change, no host lock or package
  manager), and only when the firewall is on, a tool is installed, 1924 is
  not applied and the applied set is otherwise CelikPanel's own (so it
  changes that one port). An older release ignores the row.
  `--check-startup-readiness` returns before any of it: it binds nothing
  and writes nothing.
- **Recovery.** An update that returns before the new panel starts leaves
  nothing of this slice (the listener and the firewall step exist only after
  the real start). A start "completed forward" with the panel down: nothing
  listens on 1924 and the firewall was not touched. The update's wait for
  the Agent and its ledger check are never extended (the step's first Agent
  call is three minutes after the start). If an older release runs again, it
  serves `/dbtool/` on the panel's origin again (never rendering, as
  before) and accepts 1924 as a port again; 1924 may stay open in
  CelikPanel's firewall until that release's next firewall sync removes it,
  and nothing listens there.
- **Evidence.** `cmd/panel/dbtool_gate_test.go`,
  `dbtool_listener_test.go`, `dbtool_fixround1_test.go`,
  `dbtool_jar_test.go` and `dbtool_firewall_once_test.go` (`TestDBTools*`),
  the updated route matrix and proxy test, and
  `web/tests/dbtools-door-b1.test.mjs`; lab steps in the pull request.
- **Open.** No lab run. The proof is not required yet (S2); the tools'
  local server on a private socket and larger uploads (C). **No P0 item is
  closed.**

### Branch security/s2-proof-required (security lane A2, slice S2: the sign-in proof is required; no schema change; constitution 1 and 3; invariants 1, 2 and 6; D-022; D-024; D-025; 2026-12-01)

- **Why it is here.** It changes the panel's access gate (`requireAuth`,
  `admitSigninProof`): `proofRequired` is `true`. The sentences of the S1
  and B1 entries above that say the proof is not required yet describe
  those branches; this entry replaces them.
- **Contract.** Every request the panel's port admits with the session
  cookie (the start-up recovery view included, through the same
  `requireAuth`) must carry the proof of the session its cookie names; a
  request without the header counts as `absent`. A refused request is
  answered 401 (`SIGNIN_PROOF_MISMATCH` for any value other than `absent`,
  whatever the session's age; for no header or `absent`,
  `SIGNIN_FROM_BEFORE_UPDATE` on a session from before the first start and
  `SIGNIN_PROOF_MISSING` otherwise) and writes nothing: no `last_seen`, no
  session ended, no `Set-Cookie`, no audit row, no log line. The one
  request accepted without the proof is `POST /api/v1/auth/logout`, which
  only signs out (it is not counted as use). API tokens and the remote DNS
  machine requests are decided before the cookie and are unchanged; the
  anonymous probe of the update still answers 401 `AUTH_REQUIRED`. The
  database tools' door on port 1924 does not check the proof (a navigation
  cannot carry a header); its pass is minted by an `/api/` request that
  needs it, and the panel cookie alone opens nothing there. The page
  (`web/src/auth/sessionProof.ts`) always sends the header; when an answer
  that gives a new session (sign-in, its second step, the three two-factor
  changes, "Log in as", Return) arrives without its proof, or a request
  that left with the stored proof is answered `SIGNIN_PROOF_MISSING` (the
  header did not arrive: something on the way removes it from requests),
  it ends that session with its own sign-out, stays on the sign-in page and
  says why on every load until the panel's own access check (`auth/me`,
  `panel/availability`) answers a request that carried the proof, so a
  sign-in whose answer carries the proof does not hide the reason while
  requests still lose it. The proof rule gives `SIGNIN_FROM_BEFORE_UPDATE`
  only for no header or `absent` on a session from before the first start,
  but the cookie-names transition gives the same code after the proof was
  accepted (a session cookie under the plain name), so the page reads only
  `SIGNIN_PROOF_MISSING` as "the header did not arrive".
- **What it does.** A cookie that a website or service on the panel's host
  name read is useless alone; a cookie it planted does not put the person
  into another account; a script that signs in with a password must send
  the proof from the sign-in's answer.
- **What it does not do.** Such a service can still sign the person out,
  and while a database tool is open it can reuse that tool's sign-in with
  both cookies from the person's own network address. Nothing defends
  against a script on the panel's own pages.
- **Schema / version transition.** None; no new row. The row
  `auth.signin_proof_since` (written by alpha.152's first start, or by this
  release's first start on a direct jump; never by
  `--check-startup-readiness`) decides the transition. From alpha.152 or
  alpha.153: sessions opened by a page of those releases hold their proof,
  nothing is asked. On a direct jump from an earlier release the carry
  covers exactly the administrator sessions that existed when the panel
  process whose own start wrote that row started (read once then, before
  it served anything), and it lasts at most one hour of that process's
  running time: it is measured on the process's monotonic clock, so setting
  the server's clock, back or forward, neither extends it nor adds a
  session to it, and a suspended machine does not count the time it was
  suspended (so the update page reaches its end by itself); resellers,
  customers, team members, "Log in as" sessions and any session opened
  after that start (whatever its stored time says) sign in once
  (`SIGNIN_FROM_BEFORE_UPDATE`, or `SIGNIN_PROOF_MISSING` for a session
  whose stored time is after the recorded moment); a carried session
  cannot open "Log in as". A start that finds the row already there
  carries nobody, whatever time it holds: a panel restart inside that hour
  ends the carry
  (the administrator signs in once), and a server that already ran
  alpha.152 or alpha.153 never carries unless the row is missing
  (alpha.152 could not write it, a database restored from a copy without
  it, the row deleted by hand); then the administrator sessions that
  existed when that start ran are usable with the cookie alone for at most
  that hour of its running time. A
  session opened after alpha.152's first start by a page of an
  earlier release holds no proof: this release's page shows
  `SIGNIN_PROOF_MISSING` and one sign-in ends it; a page of a release
  before alpha.152 that is still open shows its own words ("your browser
  did not keep" the sign-in, open the panel at its own address) after each
  sign-in until it is reloaded, which its words ask for.
- **Recovery.** An update that returns before the new panel starts leaves
  nothing of this slice. If alpha.153 runs again, it checks the proof only
  when present: the page of this release keeps working, and a cookie alone
  works again until this release runs again; then that release's sessions
  keep their proofs and nothing more is asked.
- **Evidence.** `cmd/panel/signin_proof_test.go` (`TestSigninProofIsRequired`,
  `TestSigninProofTransition`, `TestSigninProofCarryBelongsToTheStartThatWroteTheRow`,
  `TestSigninProofCarryIsTheSessionsThatExistedAtTheStart`,
  `TestSigninProofCookieAloneNeitherKeepsNorEndsASession`,
  `TestSigninProofNoRouteAnswersTheCookieAlone`,
  `TestSigninProofDBToolsPassNeedsTheProofAndTheCookieAloneOpensNothing`,
  `TestSigninProofSessionAnswersAreThePanelsOwn` and the others) and
  `web/tests/session-proof.test.mjs`; lab steps in the pull request.
- **Open.** No lab run. **No P0 item is closed.**

### Branch security/c1-dbtools-activity (security lane A2, slice C1: the idle setting holds against an open tool window; the tools' door says what happened; no schema change; constitution 1 and 3; invariants 1, 3 and 6; D-022; D-024; D-025; 2026-12-01)

- **Why it is here.** It changes an access gate: which request on the tools'
  door counts as use of the panel session (the idle setting is part of the
  admission), adds two paths of the door's own on port 1924 and changes what
  the door forwards (a tag in the tools' documents; a tools' 413 to a
  document becomes the door's page).
- **Contract.** `admitSessionCookie` (`cmd/panel/middleware.go`) records no
  use on the tools' door by itself any more: `toolsDoorUse` only prepares
  the record, and the door writes it (`recordToolsDoorUse`) once every
  check, the admission's and its own, passed; on the panel's port nothing
  changed (`panelDoor`, the existing tests unchanged). Use on the tools'
  door is only a navigation the person started (`dbToolsRequestIsUse`:
  `Sec-Fetch-Mode: navigate` with `Sec-Fetch-User: ?1`) and the door's own
  report `POST /.celikpanel/activity` (`dbtool_activity.go`), which passes
  the same admission as a tool request (`admitDBToolsSession`, shared; it
  checks the client address right after the host name, before the
  session's tool, life and idle time: a request from another address gets
  only the address words and changes nothing) plus
  a present `Sec-Fetch-Site: same-origin`, is limited per tools session
  (asked only after the tools session, its address and its panel cookie
  matched) and answers 204. `GET /.celikpanel/activity.js` is a constant
  embedded file that reads no cookie. The door adds one constant tag to a
  tool's 200 `text/html` document that is not encoded and whose `</head>` it
  finds within the first 256 KiB, on the document's own bytes as the HTML
  standard's tokenizer reads them (none where it is not sure); it holds only
  that part, streams the rest untouched, reads at most 32 documents at once
  and 4 for one client address (the next passes untouched; people who reach
  the panel from one shared address share those four, an IPv6 client counts
  by its /64, and a client that does not read its answers holds its places
  until the write fails, so several such addresses, each with a rightful
  tools session of its own, can still take all the places for a while, and
  pages then pass without the tag), finds the place
  with work linear in the document's length, adds no tag to a download
  (`Content-Disposition` other than inline), and asks for documents with
  `Accept-Encoding: identity`; every other answer passes byte for byte. A
  tools session's end is recorded with its cause in memory (2000 entries,
  24 hours, told only to the address the session was bound to, of which it
  keeps a hash; `dbtool_ended.go`); the tools cookie begins with a
  non-secret name of the panel process. Every removal of a tool (the three
  callers of `Agent.UninstallService`) marks it being removed inside the
  admitted change, right before the Agent's removal call, until that call
  ended (`dbtool_removal.go`). The door sets no body limit of its own (as
  alpha.153); the tools' server's 413 to a document request becomes the
  door's page, and an upload the browser stops gets a page of its own
  (`dbtool_upload.go`). The status
  carries `opening` and `not_let_in` for every role; the firewall step's
  retry stays five minutes (an attempt holds the panel's mutation lock, so
  an administrator's change in that moment is told "busy").
- **What it does.** An open tool window no longer keeps the panel sign-in
  alive against the idle setting; the person's clicks, keys, wheel and
  touches in it do, at most once a minute. A closed window says the one
  cause; a tool being removed, a file above what the tools' server takes and
  the first minutes after a start are said by the panel, not by nginx's bare
  pages or by two causes that are not true. A tool's page that gets no tag
  (its head not within 256 KiB, the scanner not sure, 32 documents or 4 of
  the same address - shared by everybody behind it, an IPv6 client by its
  /64 - being read, a download, an encoded or non-HTML answer) counts less,
  never more.
- **What it does not do.** A script on a tool's page can still send the
  report and keep its own person's sessions alive while the window is open;
  a website on the panel's host name with both cookies, from the person's
  own network address, can too (as it can reach the open tool). A browser
  without fetch metadata is signed out after the idle setting even while it
  works in a tool. The tools' local server, its body limit (nginx's) and its
  time limits and its loopback address are unchanged (the Agent's slice).
  One tool at a time in a browser stays.
- **Schema / version transition.** None. Nothing is written but
  `sessions.last_seen_at` for the two kinds of use; the cause record, the
  removal mark and the limits live in memory.
- **Recovery.** An update that returns before the new panel starts leaves
  nothing of this slice. If alpha.154 runs again: its door counts every tool
  `POST` as use again (the known limit returns), answers
  `/.celikpanel/activity.js` and `/.celikpanel/activity` with its own page,
  so a tag in a page left open does nothing, and treats this release's
  tools cookies as unknown (the person opens the tool again); nothing stored
  needs undoing.
- **Evidence.** `cmd/panel/dbtool_activity_test.go`
  (`TestDBToolsUseIsOnlyThePersonsNavigation`,
  `TestDBToolsActivityReportIsTheOnlyOtherUse`,
  `TestDBToolsActivityScriptIsTheDoorsConstantFile`,
  `TestDBToolsActivityPathsAreNotThePanels`,
  `TestDBToolsDoorAddsItsTagOnlyToToolDocuments`,
  `TestDBToolsAsksOnlyDocumentsUnencoded`,
  `TestDBToolsHeadEndFollowsTheTokenizer`,
  `TestDBToolsActivityTagIsAConstant`,
  `TestDBToolsPoliciesLetTheSameOriginScriptRun`,
  `TestDBToolsRefusedReportsSpendNobodysLimit`),
  `dbtool_activity_scan_test.go` (`TestDBToolsTagLandsOnTheDocumentsOwnBytes`,
  `TestDBToolsHeadScanNeverPanicsAndKeepsTheBytes`),
  `dbtool_activity_stream_test.go` (`TestDBToolsRewriteHoldsABoundedPart`,
  `TestDBToolsRewritesInFlightAreLimited`,
  `TestDBToolsRewritesShareIsPerClientAddress`),
  `dbtool_activity_linear_test.go` (`TestDBToolsHeadScanIsLinear`),
  `dbtool_activity_round2_test.go` (`TestDBToolsDownloadGetsNoTag`,
  `TestDBToolsFirstPartIsNoLargerThanTheDeclaredLength`),
  `dbtool_address_test.go` (`TestDBToolsAnotherAddressIsToldOnlyTheAddress`),
  `dbtool_ended_test.go`,
  `dbtool_removal_test.go` (with `TestDBToolsRefusedRemovalClosesNoWindow`,
  `TestDBToolsRemovalMarkOutlivesACancelledRequest`,
  `TestDBToolsRefusedRemovalCallLeavesTrueWords`), `dbtool_upload_test.go`,
  `dbtool_opening_test.go`, the updated
  `TestDBToolsToolPollingDoesNotKeepThePanelAwake`;
  `web/tests/dbtools-activity-c1.test.mjs`,
  `web/tests/dbtools-door-c1.test.mjs`; lab steps in the pull request.
- **Open.** No lab run. **No P0 item is closed.**

### Branch sandbox/r3-0-php-readers (R3-0: the panel and the Agent read and accept a site whose PHP runs in a PHP service of its own; nothing writes that form; no schema change; constitution 1 and 3; invariants 1, 2 and 4; D-022; D-024; D-025; 2026-12-01)

- **Why it is here.** It changes the native service ownership of hosted PHP
  only in what is read: the R3 lane will move each PHP site out of the
  distribution's shared `php<ver>-fpm` into `celikphp-<id>.service`
  (configuration `/etc/celikpanel-php/<id>.conf`, socket
  `/run/celikphp/<id>/php.sock`). This release must understand that form so
  that a server taken back to it from a later release keeps serving and
  showing such sites.
- **Contract.** The site's recorded socket (`sites.php_fpm_socket`) is the
  one source of its form (`services.SitePHPPlaceOf`). The Agent's vhost
  check accepts `/run/celikphp/<id>/php.sock` for that site's own number
  only. The pool page, the PHP settings screen, a plan's preview and the
  site configuration page read the site's own configuration's `[site<id>]`
  section. The site configuration page offers no action on it but Check
  again; the pool page and the PHP settings screen still show their
  controls, and a save there is refused with the reason (below). Every pool write for such a site (save,
  settings, version switch, plan and disk re-render, take, recreate, apply,
  create, the security emergency's move) and its deletion are refused with
  `SITE_PHP_OWN_SERVICE` before anything is written, after one read of the
  Agent's whether that service's unit file or configuration is still on the
  server; the Agent refuses the same writes on its own (`per_site_php`).
  If the newer release cannot be installed, the owner stops and removes the
  site's service on the server (`sudo systemctl disable --now
  celikphp-<id>`, then remove `/etc/systemd/system/celikphp-<id>.service`
  and `/etc/celikpanel-php/<id>.conf` and run `sudo systemctl
  daemon-reload`; an administrator's refusal prints these for the site);
  once neither file is there, the panel deletes the site as any site, and a
  PHP version choice or the pool page's save gives it this release's own
  pool and record. The security emergency on a PHP
  version also stops that version's per-site services (read from their unit
  files' `ExecStart=`) and starts them again at the unlock only when they ran
  before; it does not mask them. Restart-needs counts them as PHP. A later
  release's site-move record (version 4 with a `php` part) and a `php` part
  of `site_auto_move_v1` are kept byte for byte, never settled or rewritten.
- **What it does not do.** It writes no unit, configuration, socket, record
  or vhost of the new form, starts nothing and moves nothing (a source scan
  proves it). It does not keep a per-site service stopped across a reboot
  during an emergency (the mask cannot be placed beside a unit file in
  `/etc/systemd/system`); that is the writing release's to decide.
- **Schema / version transition.** None; no settings row. The transport
  fields are additive (`PHPForm`, `SiteID`); an empty form is the shared
  form, as every earlier request.
- **Recovery.** Going back to alpha.154 leaves nothing: nothing of the new
  form exists on any server, and nothing was written. On a server where no
  site is in the new form nothing anyone sees changes.
- **Evidence.** `internal/services/site_php_form_test.go`,
  `internal/services/site_php_form_writers_test.go`
  (`TestNothingInThisReleaseWritesThePerSitePHPForm`),
  `cmd/agent/site_php_form_test.go`, `cmd/panel/site_php_form_test.go`; each
  test fails with its part taken out.
- **Open.** No lab run (there is no per-site service to read yet). **No P0
  item is closed.**

### Branch sandbox/r3a-php-service (a new PHP site's PHP runs in a service of its own, written, changed, locked and removed by CelikPanel; existing sites untouched; no schema change; constitution 1 and 3; invariants 1, 2 and 4; D-022; D-024; D-025; D-031; 2026-12-02)

- **Why it is here.** It changes the native service ownership of hosted PHP:
  a PHP site created from this release on (a domain with the PHP type, an
  import, a type changed to PHP) gets `celikphp-<id>.service`, its
  configuration `/etc/celikpanel-php/<id>.conf` and socket
  `/run/celikphp/<id>/php.sock`, in the site's slice and sandbox, instead of
  a pool in the distribution's shared `php<ver>-fpm`. Existing sites, the
  shared services and the tools' and webmail's pools are not changed,
  reloaded or restarted by it. Full description: SITE-SANDBOX.md §10;
  what such a PHP can reach: TENANT-ISOLATION.md §3a.
- **Contract.** The site's record stays the one source of its form. The
  Agent's writer is one recoverable operation (preconditions first; the
  configuration checked by `php-fpm<ver> -t` as the site's account; the unit;
  `daemon-reload`; `enable --now`; the sandbox proof; the FPM ping) and the
  vhost names the socket only after it answers; a failure after a write
  takes back only what that call did (since 3 December 2026, block below).
  Each change reloads or restarts only that site's service; the version
  switch checks the new program first and puts the previous version's files
  back and restarts on them on any failure. A server event (extension,
  server php.ini) reaches the version's running sites' services, at most
  eight at once, after the shared service took it; one failure never stops
  the others. `PartOf=php<ver>-fpm.service` carries a stop or restart of the
  shared service to them; the install section's second link
  (`WantedBy=php<ver>-fpm.service`, since 3 December 2026) makes its start
  start them.
  The security emergency keeps them from starting and stops them in one step
  (`disable --now`; not masked) and the unlock enables and starts exactly
  those that were enabled and running before; the before-image gains
  `Disabled`. The unlock starts the shared service first and only then
  enables the sites' services and starts those that ran (since 4 December
  2026): its start starts every site's service enabled at that moment, so
  one enabled but not running before the lock stays stopped.
  Deletion and a type changed away from PHP remove the service (owner-changed
  files moved aside); a removal that fails stops the deletion (reported
  incomplete) or undoes the type change and starts the service again. A
  unit file at the site's number that runs as another account and does not
  bind this site's home is another site's: a deletion, a creation's undo and a type
  change leave it untouched with its service, and the Agent's log names it
  (since 4 December 2026; D-022: a hosted workload is never stopped; D-025:
  an undo takes back only what its operation made). A gone
  service is set up again by applying the site's PHP version again. A
  service that does not run while the record says it should (enabled, or
  disabled outside the emergency's lock) is a Problems now line (read in
  the background, at most once a minute, in one call; reading starts
  nothing).
- **What it does not do.** It moves no existing site, does not keep the old
  service running until the new version answers (one unit and one socket per
  site cannot run two programs), starts nothing at a read, and gives the
  security emergency no way to stop the owner starting a service by hand.
  The panel's figures of a site include its PHP service (its slice); the
  site card lists no unit for it.
- **Schema / version transition.** None; no settings row. The transport
  fields are additive (`OwnServiceStart`, `OwnServiceEnable`, `Disabled`,
  two new Agent calls `Agent.SitePHPServicesV1` (read) and
  `Agent.RemoveSitePHPServiceV1`); an Agent without the read is taken as one
  with no such services, and alpha.156's (and earlier releases')
  before-images (no `Disabled`) are read as before.
- **Recovery.** Interrupted creation leaves at most the configuration, the
  unit and an enabled service no vhost names; the creation's rollback (the
  site's deletion) stops and disables it and removes CelikPanel's unchanged
  files. An interrupted change leaves the previous or the new configuration
  whole (each is written atomically), the new one loaded at the service's
  next reload or start; an interrupted switch can leave the unit on
  another version than the record (SITE-SANDBOX.md §10: choose the version
  the page shows again). An interrupted removal is reported incomplete and
  is repeated.
  Going back to alpha.156: the services keep starting from native files
  alone (the Recovery of the block of 3 December 2026 below lists what
  stays). alpha.156 serves, shows and refuses to change or delete such a
  site with its own readers and words, and names the commands that remove
  its service; alpha.156's lock stops these services but does not disable
  them (nor mask them), so while it holds a reboot starts them again
  (SITE-SANDBOX.md §10 names the administrator's commands), and its unlock
  starts those that ran before the lock. Known gap: a service this release disabled at a lock that
  alpha.156 then unlocks is started but stays disabled, so after a reboot it
  does not start until `sudo systemctl enable --now celikphp-<id>` or this
  release's Apply beside the site's PHP version. Going back changes no
  existing site; the egress guard's text goes back to alpha.156's.
- **Evidence.** Component tests in `cmd/agent` (`site_php_service_test.go`,
  `site_php_create_test.go`, `site_php_change_test.go`,
  `site_php_events_test.go`, `site_php_service_transition_test.go`,
  `site_php_form_test.go`), `cmd/panel` (`site_php_form_test.go`,
  `site_php_service_create_test.go`, `site_php_service_events_test.go`,
  `hosting_php_own_service_test.go`, `hosting_php_transition_test.go`),
  `internal/services` (`site_php_service_test.go`,
  `site_php_form_writers_test.go`: only the listed functions write the
  form), `internal/sitesandbox`, `internal/sandboxbind`,
  `web/tests/site-php-own-r30.test.mjs`,
  `web/tests/site-php-service-r3a.test.mjs`; each fails with its part taken
  out. No real PHP-FPM, nginx or unit was started.
- **Open.** Tested as components only, not yet proven on a real system: the
  check on Debian 13 and Ubuntu 24.04 (creating, changing, switching,
  locking and deleting such a site's service on a real server) has not been
  made. Existing sites are not moved. **No P0 item is closed.**

### Branch sandbox/r3a-php-service (the catalogue installers and WordPress tools of a site whose PHP runs in a service of its own run inside that site's limits and sandbox; earlier-form sites untouched; no schema change; constitution 1 and 3; invariants 1, 2 and 4; D-022; D-024; D-025; 2026-12-02)

- **Why it is here.** It changes where the panel runs commands as a site's
  account (lifecycle and native service ownership): for a site whose PHP
  runs in a service of its own (the block above), every application
  catalogue step (installer, the steps
  after it, its file writes, the removal) and every WordPress tool step
  (inventory, verified copies, WordPress's database step, maintenance, a
  copy's reading of its source) runs as the transient unit
  `celiktool-<site id>.service` (`systemd-run --wait --pipe --collect
  --quiet`) in the site's slice, with the sandbox of the site's own PHP
  service, instead of a direct child of the Agent outside any sandbox. Full
  description: SITE-SANDBOX.md §10.1; reach: TENANT-ISOLATION.md §3a.
- **Contract.** The step's properties are rendered by the php kind's own
  directives for the site's service, with exactly two lines substituted (the
  step's own home bind source, the runner's `UMask=0027`) and the panel's
  tool folders shown empty and read-only with only the named files bound
  back. No secret travels in the unit's command or environment (stdin only);
  a word with `$` is refused, so `sh -c`/`php -r` texts become fixed,
  content-named root scripts under `/var/lib/celikpanel-app-setup/steps`.
  One step per site at a time; a leftover unit of that name is cleared before
  a step. When the caller's time ends the unit is killed and cleared and the
  runner's own time-out answer is returned; `RuntimeMaxSec=` a minute above
  is systemd's backstop. An Agent that starts kills and clears every
  `celiktool-*` unit before serving. Outcomes beyond the program's own exit
  code are told apart (not started, the site's memory limit, its task limit)
  from systemd's own journal lines (`_PID=1`) and the slice's counters, with
  their own codes and words (administrators alone read the unit and the
  journal command). Nothing reloads, restarts or stops a service that serves
  visitors.
- **What it does not do.** It changes nothing for an earlier-form site (its
  runners, environment and groups are as before; tests pin both forms),
  moves no existing site, and does not change the database tools' clients,
  the fixed commands of runtime and service applications, the PHP
  configuration check or the SQLite owner worker (fixed programs, not
  customer code). A step runs with its account's supplementary groups, as
  the site's own PHP service does; the earlier runners set none. The site
  card is unchanged.
- **Schema / version transition.** None. Transport additive: `StepLimit` on
  the catalogue's setup and removal answers, the WordPress codes
  `WORDPRESS_TOOL_NOT_STARTED`, `WORDPRESS_SITE_MEMORY_LIMIT`,
  `WORDPRESS_SITE_TASK_LIMIT`; a panel that does not know them shows the
  runner's text as before. The egress guard's lists and the bind helper's
  whole-home rule gain `celiktool`.
- **Recovery.** An interrupted step is a killed step, as when its Agent
  stopped before: the catalogue and WordPress operations' own recovery
  (start again; it continues where it stopped) is unchanged. Going back to
  alpha.156: it runs these steps with its own runners again; the `steps/`
  scripts and the guard text's `celiktool` names stay and are harmless; a
  step running at the downgrade is not stopped by alpha.156's Agent and ends
  at its `RuntimeMaxSec=`.
- **Evidence.** Component tests: `internal/sitesandbox/tool_test.go` (the
  properties on systemd 249, 252, 255, 256, 257, 258 and 262, the
  refusals), `egress_r2b_test.go` and `php_kind_test.go` (the guard),
  `internal/sandboxbind/php_home_test.go`, `cmd/agent/site_tool_step_test.go`
  (both forms of both runners, the scripts, the time-out kill, the outcomes,
  one step at a time, the Agent start), `cmd/panel/site_tool_step_words_test.go`,
  `internal/services/site_php_form_writers_test.go`,
  `web/tests/site-tool-steps-r3a2.test.mjs`. `systemd-run` was not run; no
  unit was started.
- **Open.** Tested as components only, not yet proven on a real system (the
  check on Debian 13 and Ubuntu 24.04 has not been made); existing sites are
  not moved. **No P0 item is closed.**

### Branch sandbox/r3a-php-service (corrections after two independent reviews: the native files a site's service starts from, its socket folder, its writer and operations, the tool steps; no schema change; constitution 1 and 3; invariants 1, 2 and 4; D-022; D-024; D-025; D-031; 2026-12-03)

- **Why it is here.** Two independent reviews of the two blocks above found
  that a site's code could point nginx at another account's PHP pool
  through its own socket folder, that going back to alpha.155 stopped every
  new-form site at its next start, that every new PHP site was refused
  under the Agent's umask, and a list of lifecycle gaps. The corrections
  change native service ownership (the files a unit starts from, the socket
  folder's owner), lifecycle (Apply, the switch, the lock, deletion) and
  access gates (the change request's identity). Full description:
  SITE-SANDBOX.md §10 and §10.1; reach: TENANT-ISOLATION.md §3a.
- **Contract.** Everything `celikphp-*` and `celiktool-*` call at a start is
  in `/usr/lib/celikpanel-sandbox/sandbox-site-helper` and
  `celikpanel-sitebind@.service`, names no earlier release writes,
  replaces or removes. The master listens in the account's listening folder
  `/run/celikphp/<id>/fpm`; the unit asks systemd for no runtime folder,
  names `/run/celikphp/<id>` as its one writable path
  (`ReadWritePaths=-/run/celikphp/<id>`), and its root step before the start
  (`php-socket-prepare`) makes the folders root's without following links,
  empties a leftover `fpm` within a fixed bound and gives it to the account;
  nginx, the record and every root reader use only
  `/run/celikphp/<id>/php.sock` in root's folder. The unit's root step after the
  start (`php-socket-lock`) opens the folders without following links,
  refuses a `<id>` folder that is not root's alone, removes a leftover
  published name, gives `fpm` to `root:root 0711` first, then accepts
  exactly one entry, `php.sock`, a socket of the unit's account whose
  listener (read from the kernel) is the unit's main process, and only then
  publishes it as a hard link read back to be the same inode; anything else
  fails the start with a fixed line and nothing is published.
  `ExecStopPost=+… php-socket-unpublish` removes the published name at
  every stop, then `fpm/php.sock` and an empty `fpm`; a deletion and a
  failed creation or Apply remove `/run/celikphp/<id>` by descriptors,
  following no link, `fpm` first made root's and closed to the account, and
  bounded (1024 entries and 4 levels of folders in all); past the bound, or
  when a program of the site's account changes it meanwhile, the deletion or
  the undo goes on, the folder is left root's and closed to the account, the
  Agent's log names it, and a restart of the server clears it; every root
  reader checks the published path before it connects.
  `/etc/celikpanel-php` is made and kept `root:root 0711` explicitly. The
  install section names `multi-user.target` and `php<ver>-fpm.service`; a
  switch re-enables an enabled unit so its link moves. The php kind and the
  tool step hide `/run/dbus`. A change request carries the site's
  subscription and domain and the Agent proves the account from them, never
  by name alone. Apply reads the unit's states first, clears a failed state,
  keeps an owner's file and says so, never stops a service it could not
  prove, reloads only on a change, and a failed Apply takes back only what
  it did and names the state left. The emergency lock is one step per unit
  (`disable --now`, `mask --now`) and Apply is refused under it. Since the
  sixth fix round (3 December 2026) nothing that can enable or start such a
  unit runs at once with a lock or unlock: Apply, a switch, a new site's
  creation and a server PHP settings change that restarts the version's
  services each hold the Agent's emergency lock mutex for their whole
  duration (taken before the managed configurations' lock, the one order
  everywhere), and Apply, a switch to a version and a new site at it are
  refused under it while the version's shared service is masked, before
  anything is written; a switch's time limit starts after that wait. The
  refusal is called a version withdrawn for security only while the Panel
  holds a lock of that version; a shared service the server's owner masked
  himself is called a version turned off on this server (the Agent's line
  for administrators). The lock's answer names each unit it changed with its
  state just before, and the Panel adds each one its stored before-image
  lacks (a service a switch moved onto the version after the Panel read the
  units) before the step can be done, so the unlock puts it back; one the
  image still lacks is left stopped and its line names it apart, with Apply
  beside the site's PHP version as the way on, never as started. Before
  each disable of such a unit (the lock, a failed Apply's undo, a failed
  move's put-back) the links the server's owner made to it by hand
  (`add-wants`/`add-requires`: a link to the unit's file in a real `.wants`
  or `.requires` folder of `/etc/systemd/system` that is not one of its
  install folders) are recorded (a folder name with systemd's own `\xNN`
  escapes counts; a folder whose name is not read as a unit's but which
  holds such a link is named in the answer and the journal, never
  recorded); after each enable (the unlock, Apply, a switch or move) each
  recorded link that is absent is made again, with its folder where
  `systemctl disable` removed the folder it emptied (one `0755` folder made
  directly in `/etc/systemd/system`; a path there that is not a real folder
  is never used), and the record is removed once every link is back; one
  that cannot be put back is named with its command and its record is kept
  for the next enable (since 4 December 2026). Server
  events reload eight services at once. A deletion closes the site for tool
  steps first (the running one killed and cleared); an operation's runner is
  decided once and a step whose service's files are gone is refused. A tool
  step is "not started" only by systemd's own start-job line (`Type=exec`),
  a memory end by the unit's own result; the step files' folders are checked
  (root's, not writable by others, no link) before use; the database user
  and the administrator's e-mail travel on standard input. The MariaDB
  client that loads a file runs with `--local-infile=0` beside `--sandbox`.
- **What it does not do.** It does not compare a crashed switch's unit
  program with the record and the running master (documented windows and
  the way back only); it does not drop a tool step's supplementary groups
  (systemd cannot; a group the owner adds by hand carries over); the
  Node.js/Python kinds keep the system bus; a WordPress operation has no
  Panel gate against a deletion (the Agent's deletion stops its step); the
  task limit is still read from the slice's counter.
- **Schema / version transition.** None; no settings row. Transport fields
  are additive: `SitePoolRequest.SubscriptionID`, `.DomainID` (an Agent
  request without them for a new-form site is refused with
  `per_site_php_identity` and its words, never taken by name),
  `SitePHPServiceState.SocketUnsafe`, `.OwnerFiles`, `.ListensEarlier`
  (a configuration an earlier build of this branch wrote; Apply rewrites it
  and restarts once), the reasons
  `per_site_php_kept`, `per_site_php_limits_unconfirmed`,
  `per_site_php_version_locked`, the success answer's `own_service`,
  `SitePHPServiceState.LimitsUnconfirmed` and `SiteFileResult.LimitsWhy`
  (what the sandbox proof could not confirm; administrators alone read it),
  `SetEmergencyUnitLockResponse.OwnerLinks` (`owner_links`: an owner's link
  the lock could not record or the unlock could not put back, with the
  owner's command; an earlier Panel ignores it),
  `SetEmergencyUnitLockResponse.ChangedFrom` (`changed_from`, sixth fix
  round: each unit the lock changed, with its state read under the lock's
  mutex just before; absent from an earlier Agent, ignored by an earlier
  Panel), and the refusal reason `version_off` of `SITE_PHP_OWN_SERVICE`.
  The Panel's stored before-image of a units step
  (`security_emergency_before_images`, no schema change) is still never
  replaced; since the sixth fix round it is completed after a lock with the
  units of `changed_from` it lacks (compare-and-set on the stored text; a
  stored unit keeps its state). The pinned egress guard hash moved
  (`internal/sitesandbox/egress_r2b_test.go` pins the guard's new text, which
  names `celikphp-*` and `celiktool-*` and the site helper's `egress-add`). New persisted
  evidence, root's alone: the record of the owner's links,
  `/var/lib/celikpanel-agent-private/sandbox/celikphp-<id>.owner-links.json`
  (`0600`, JSON `{"unit": "celikphp-<id>.service", "folders": ["<name>.wants",
  …]}`, written whole by an atomic rename). Writer: the Agent, before each
  disable named above, merged with an earlier record (a scan that finds no
  link never empties it). Reader: the Agent, after each enable named above,
  which then removes it once every link it names is back (a link that cannot
  be put back keeps it, and the next enable tries again); a site's deletion
  removes it. A record that cannot
  be read is kept and named in the answer and the journal, never taken as
  "none". An earlier build (alpha.156 and before) neither reads, writes nor
  removes it.
- **Recovery.** Going back to alpha.156, what stays first: alpha.156 does not
  show or manage these services (it reads them, serves them and refuses
  their changes and deletion with the commands that remove them); they keep
  starting, restarting and coming back after a reboot from native files
  alone (alpha.156 manages none of the two new names); after alpha.156
  loaded its own mail table and guard, a running new-form site's PHP is out
  of the mail limit until its next start (its own `ExecStartPre` puts it
  back; `sudo systemctl restart celikphp-<id>` does it at once); a
  `.celikpanel-pending` file beside a kept file is neither read nor removed;
  alpha.156's PHP screens of such a site cannot read its values (its
  `listen =` names the `fpm` folder) and say so or read none, while every
  write they could start is refused before anything is sent, as it was.
  The record of the owner's links stays and is harmless: alpha.156's unlock
  neither enables these units nor reads it (it only unmasks and starts what
  its lock stopped: `cmd/agent/security_emergency.go:234-239` at
  `v0.1.0-alpha.156`), so links recorded at a lock this release took stay
  absent after alpha.156's unlock until, after coming forward, the next
  enable (Apply beside the site's PHP version) puts them back, or the
  server's owner runs `sudo systemctl add-wants|add-requires <target>
  celikphp-<id>.service`.
  Coming forward again changes nothing that was kept. A refused socket step
  is a failed start: `sudo systemctl restart celikphp-<id>` after the cause
  is removed. A failed Apply leaves the state it names. A before-image
  completed after a lock (sixth fix round) is the same JSON an earlier Panel
  reads. If the Panel cannot complete it (its database refuses the write),
  the step is not done and is tried again, but the lock's next answer no
  longer names a unit it already locked: the unlock then leaves that
  service stopped and says so, and Apply beside the site's PHP version
  starts it.
- **Evidence.** Component tests, each shown failing without its change:
  `internal/sandboxbind/php_socket_linux_test.go`,
  `internal/sitesandbox` (`site_helper_test.go`, `php_kind_test.go`,
  `tool_test.go`, `egress_r2b_test.go`), `internal/services`
  (`site_php_service_test.go`, `site_php_config_owner_linux_test.go`),
  `cmd/agent` (`site_php_fix_round_test.go`, `site_php_fix_round2_test.go`,
  `site_tool_close_test.go`, `site_tool_step_test.go`,
  `site_php_events_test.go`, `security_emergency_test.go`,
  `database_owner_load_test.go`), `cmd/panel` (`site_php_fix_round_test.go`,
  `site_php_fix_round2_test.go`). The published socket:
  `internal/sitesandbox/php_publish_proof_test.go`,
  `cmd/agent/site_php_socket_publish_test.go`,
  `cmd/panel/site_php_socket_earlier_test.go`, and the reviewer's sequence
  in `php_socket_linux_test.go`, shown failing on the earlier step. The
  owner's links, the switch under the lock, what failed beside the
  drop-ins and the socket step's refusals: `cmd/agent/site_php_fifth_round_test.go`,
  `cmd/panel/site_php_fifth_round_test.go`,
  `cmd/panel/site_php_fourth_round_test.go`,
  `internal/sandboxbind/php_socket_fifth_round_linux_test.go`,
  `web/tests/site-php-fifth-round-r3a.test.mjs`. What may start such a
  service while a lock holds its version, the lock's record and the
  unlock's words, a version masked by its owner, and the owner's link to an
  escaped unit (sixth fix round): `cmd/agent/site_php_sixth_round_test.go`,
  `cmd/panel/site_php_sixth_round_test.go`,
  `web/tests/site-php-service-r3a.test.mjs`,
  `web/tests/site-php-third-round-r3a.test.mjs`. No PHP-FPM, nginx, unit or
  `systemd-run` was started.
- **Open.** Tested as components only, not yet proven on a real system: the
  check on Debian 13 and Ubuntu 24.04 (creating, changing, switching,
  locking, unlocking and deleting such a site's service, its socket step,
  the owner's links and settings beside it, Apply or a switch pressed while
  a lock is taken, and the tool steps of such a site) has not been made;
  existing sites are not moved. **No P0 item is closed.**

### Branch security/c2-dbtools-upstream-key (security lane A2, slice C2: the database tools' local server answers only the panel; no schema change; constitution 1, 2 and 3; invariants 1, 3 and 6; D-022; D-024; D-025; 2026-12-01)

- **Why it is here.** It changes a file the Agent owns in the server's nginx
  (`/etc/nginx/conf.d/celikpanel-dbtools.conf`), adds an Agent file
  (`/etc/celikpanel/dbtools-upstream.key`), a sub-step of the side doors
  job, and what the panel's door sends inward: an access gate between the
  hosted sites and the server itself.
- **Contract.** The Agent makes the key (32 random bytes, hex; 0640
  root:celikpanel; `cmd/agent/dbtools_upstream_key.go`); a key lives only
  as long as the keyed form it was written for: a new key is made whenever
  a form that does not check it (an earlier form, or no file) becomes the
  keyed form, and when the step puts an earlier form back after nginx had
  loaded the keyed one (and reloaded the earlier form); a keyed form that
  is only rewritten keeps its key (second fix round, point 1). A key file
  that is there and not exactly so is never used nor replaced by itself. The keyed
  form of the tools' file (0600 root) refuses with 403 every request
  without the key at the server level, before any location (nginx's rewrite
  phase); every location that hands a request to PHP sets
  `fastcgi_param HTTP_X_CELIKPANEL_TOOLS ""` (nginx then leaves the header
  out) and `HTTPS on`; `client_max_body_size 8m` and
  `fastcgi_read_timeout 300s` are written only where `nginx -T` shows
  that the server's owner set no such value the tools' server inherits
  (`dbtools_upstream_limits.go`; anything uncertain counts as set). Only
  the side doors job (after a start, three minutes on, when quiet, never
  inside an update) and the administrator's Try again turn CelikPanel's own
  earlier forms into the keyed form (`dbtools_upstream_step.go`): `nginx -T`
  first (a refusal for the owner's reasons changes nothing), a current file
  not written, otherwise write, `nginx -t`, a graceful reload, and the tools
  that answered before must answer with the key; any refusal puts the
  previous file back. "Current" includes "loaded" (third fix round, point
  3): the tools' server is asked once without the key through the Agent's
  checked dial; only its refusal makes the file current; otherwise
  `nginx -t` and one graceful reload, the question again, and a server that
  still does not refuse is "failed". The keyed form is published exactly 0600 and root's
  even over an earlier 0644 file (the writer's `ForceMode`; its temporary
  file has that mode from its first byte) and read back; a file that is not
  so is put back before nginx reads it, and a keyed form put back is 0600
  too (first fix round, point 1). A tools' file that is not exactly one of
  CelikPanel's own forms is the server owner's, whatever it holds (third
  fix round, point 1): it is never written, no key is made for it or put in
  it, the Agent's own check asks it without a key only, and it has one
  state (`owner_config`) with one warning line for the server's owner (what
  was found, what it means, the two ways on: delete it and choose each
  tool's PHP version again so that CelikPanel writes its own form, or keep
  it). CelikPanel keys only the file it wrote itself. Installs, removals and
  moves keep the form the file has; a missing file is written keyed, the
  key made then (point 5), without the two optional lines, which only the
  step writes: they come at its next run (the next start, or Try again on
  one of its Problems now lines where one is shown). They and the step
  cannot overlap: all are steps
  of a service mutation under the host's one mutation lease. The door
  (`cmd/panel/dbtool_upstream_key.go`) connects to `127.0.0.1:8306` only
  when the listener there is root's: the kernel's socket table
  (`internal/loopbackowner`) is read in the transport's dial immediately
  before every new connection, with no answer kept (second fix round,
  point 2; a pooled connection was checked when it was made, and a TCP
  connection cannot change its peer); another account's listener or an
  unreadable table gets the door's own page. It sends the key only after
  the tools' server refused a request with its refusal text (it then reads
  the key, keeps it in memory, reads it again at the next refusal and sends
  a request without a body once more), and only while each answer to a
  keyed request carries the keyed form's mark (`X-CelikPanel-Tools-Keyed`,
  point 3); any other refusal gets the door's own page; every
  `X-CelikPanel-*` header is removed both ways. The Agent's own check asks
  without the key first and sends it only after the refusal text; each of
  its requests goes on a new connection checked the same way, and it
  follows no redirect. A configuration dump the limits' reader cannot read
  with certainty (a name printed twice, unreadable text), or in which any
  file's text is not that file's content on disk, counts as set (point 4;
  second fix round, point 4).
- **What it does.** A site's program, a PHP site, a scheduled task or any
  other local account that asks `127.0.0.1:8306` gets 403 before any PHP
  of the tools runs. The tools open through the door as before. The only
  disturbance is one graceful nginx reload per write of the file (the step
  writes it once per server, and again only when it must change, and
  reloads a current file once only when nginx has not loaded it; an
  install, a removal or a move reloads once, as before); nothing of a
  customer's or the owner's is restarted; PHP-FPM is not touched.
- **What it does not do.** Root can read the key, and so can a process of
  nginx's worker account where the kernel lets it read a worker's memory
  (as it could read the TLS keys every worker holds); the side doors step
  turns the distribution's own PHP pool of that account off where nothing
  uses it. An older gap stays open: the tools' PHP-FPM sockets are the web
  server account's (mode 0660, `cmd/agent/php_tool_pool.go`), so a process
  of that account can talk FastCGI to the tools' PHP directly, past nginx.
  With nginx stopped, another account may listen on 8306; it receives
  nothing from the door or the Agent (no connection is made to it; a
  connection already open when nginx stops belongs to nginx and dies with
  it; what remains is the moment between reading the kernel's table and
  connecting). Before the first fix round the door forwarded its requests
  there; before the second, for up to a second after nginx stopped. An
  older residual stays: while nginx is stopped, another account on the
  server can take the tools' local port, and nginx then cannot start until
  that program is stopped (the panel's listener page and the Agent's check
  name the port). When the keyed form is taken back, the door's requests
  sent before the earlier form's first answer came back (usually one)
  carry the key to that form's PHP: after the step's put-back that key has
  been replaced; after the owner's own replacement it is the key file's
  key, which nothing checks any more, until the next keying makes a new
  one. A residual of the server owner's own doing: the door answers the
  refusal text with the key, so an owner who writes CelikPanel's refusal
  text into a tools' file of their own will be sent the key by the door;
  CelikPanel does not check what that file does with it. A request inside the
  tools' own window still goes through the door with the person's rightful
  sessions, as in C1. Webmail's local socket is unchanged.
- **Schema / version transition.** None in the panel's database. On the
  server: the key file (new) and the tools' file in its keyed form; neither
  is written by an update.
- **Recovery.** An update that returns before the sub-step leaves nothing
  of it. After it, the earlier release reads the keyed file as changed
  outside CelikPanel: its door sends no key (the tools answer 403), its
  Agent refuses installs, removals and moves of the tools with its own
  words, and at each start reloads nginx gracefully once per tool on its
  own account while it tries the tools, which do not answer it. The one
  action: delete
  `/etc/nginx/conf.d/celikpanel-dbtools.conf`, then choose the tool's PHP
  version again in its Manage window (the earlier release writes its own
  form). The key file left behind is harmless; this release keys that form
  again at its next start, with a new key. Removing CelikPanel leaves a file that
  needs nothing of CelikPanel's: nginx starts and answers 403 on the
  loopback address.
- **Evidence.** `cmd/agent/dbtools_upstream_key_test.go`,
  `dbtools_upstream_limits_test.go`, `dbtools_upstream_step_test.go`,
  `dbtools_upstream_orders_test.go`, `dbtools_upstream_mode_linux_test.go`
  (the real writer on a temporary folder);
  `internal/secureconfigwriter/writer_linux_test.go`,
  `internal/loopbackowner/loopbackowner_test.go`;
  `cmd/panel/dbtool_upstream_key_test.go`,
  `dbtool_upstream_listener_test.go`, `dbtool_server_side_doors_test.go`;
  `web/tests/side-doors-problems.test.mjs`; lab steps in the pull request.
- **Open.** No lab run; no real nginx was started or reloaded. **No P0 item
  is closed.**

### Branch sandbox/mail-rule-outside-submission (the sites' outgoing mail rule: port 25 refused everywhere, this server's own 465 and 587 as before, 465 and 587 at other servers allowed; no schema change; constitution 1 and 2; invariants 1, 3 and 4; D-022; D-024; D-025; 2026-12-02)

- **Invariant.** For every member of the SMTP block's set (a site's
  programs and tasks), on IPv4 and IPv6: port 25 is refused on every
  address; this server's own 465 and 587 (traffic that leaves through `lo`)
  are refused unless the file carries the submission exception, which the
  Agent writes only while those ports are CelikPanel's own unchanged
  submission services (unchanged condition and check); 465 and 587 at every
  other server are allowed (the owner's decision of 2 December 2026). The
  rule names no outside address. The table's name, set, counter (it counts
  every refusal), input chain, atomic reload that keeps the set's members,
  and fail-closed start of a unit are unchanged; the firewall's own table is
  not touched.
- **Schema / version transition.** None in the database and no settings
  row: the transition is the text of `/usr/lib/celikpanel-sandbox/egress.nft`
  on the server. The Agent replaces CelikPanel's unchanged earlier text at
  its next write of the block (the panel's start-up side doors step, the mail
  sending step, or the first program, task or site move it writes) and loads
  it once; the update itself writes nothing of it, and no site's unit is
  restarted (only `daemon-reload` and the guard timer's `enable --now`). A
  file the server owner changed is kept and decides, with CelikPanel's text
  beside it (unchanged rule, D-022).
- **Recovery.** The guard (its reading of the table unchanged since
  alpha.150; a site's own PHP service, joined into the same release, changes
  only its list of units) takes the new and the
  earlier texts as present, so it loads nothing every 30 seconds, and loads
  the file on disk after `nft flush ruleset`. A failed update returns before
  this release's Agent starts and finds the earlier file. Were the earlier
  release brought back after a completed update, it writes its own file at
  its first such step; until then the new rule stays loaded, its guard takes
  it as present and its helper loads the file on disk at each unit start.
  Nobody acts and every unit starts.
- **Evidence.** `internal/sitesandbox/egress_outside_submission_test.go`
  (both texts pinned; the decision table over port, destination and
  exception derived from the rendered rules' order);
  `internal/sitesandbox/egress_going_back_test.go` (this release's and
  alpha.155's guard, byte for byte alpha.156's, recognise both new texts and both earlier ones and load
  a flushed chain again); `cmd/agent/sandbox_egress_update_test.go` (an
  updated server's start-up step replaces the earlier file, loads it once,
  restarts no unit, loads nothing the second time, keeps the owner's file).
  Each fails with its part taken out (listed in the pull request). `nft -c`
  of both texts in a throwaway namespace on nft 1.1.3, with the cgroup match
  replaced (that guest cannot resolve it; the earlier release's proven text
  fails the same way there); the CI's configuration matrix checks both texts
  on the supported systems.
- **Open.** No lab run yet: a task and a program reaching an outside 587 and
  refused on 25 everywhere and on local 465/587 without the exception; the
  table after an update without a unit restart; `nft flush ruleset` repaired
  by the guard; a reboot. Password guessing at this server's 465 and 587 is
  still not limited by CelikPanel (R4). **No P0 item is closed.**

### Branch security/pg-peer-name-collision (security slice R4a: a site's account and a PostgreSQL user never share a name; no schema change; constitution 1 and 3; invariants 1, 3 and 6; D-022; D-024; D-025; 2026-12-03)

- **Why it is here.** It adds an access gate between hosted sites and the
  server's databases (new sites and new PostgreSQL users are refused by
  name), a read the Agent makes of every PostgreSQL cluster's roles, and a
  Problems now line.
- **Contract.** PostgreSQL's `peer` rule on local socket connections
  (`pg_createcluster`'s default) lets a system account X sign in as the
  role X without a password; CelikPanel does not change `pg_hba.conf` (the
  owner's file, D-022). Instead, before anything is written: a new site
  whose account is a PostgreSQL user CelikPanel records on this server, or a
  role of any cluster here (`Agent.PostgreSQLRoleNamesV1`, read only: a
  running cluster is asked as its owner, a stopped one is read from
  `global/1260`), is refused by the panel (the one name rule:
  `HOSTNAME_NOT_AVAILABLE`, reason `database_role` for the administrator,
  the generic answer for others) and again by the Agent's `CreateSite`
  (`site_account_database_role`); roles that cannot be read refuse the site
  with that reason (`database_roles_unread`, "Try again"), and a server
  without PostgreSQL has none. A new PostgreSQL user of this server whose
  name is a system account's or a site's account is refused by the panel
  (`DATABASE_USER_NAME_RESERVED`) and by the Agent (`name_reserved`). The
  Agent's checks share one lock until the account or role exists; for the
  account-level users the panel makes itself, the panel keeps a list, in its
  own process, of the names being made: a site's account and such a user
  each put their name in before the check and take it out when the creation
  has ended, and a name the other side holds is refused with "try again in
  a moment" (`HOSTNAME_NOT_AVAILABLE` reason `database_name_busy`,
  `DATABASE_USER_NAME_BUSY`); a new site puts its name in only after the
  caller's access check. The name of CelikPanel's own PostgreSQL account
  (`celikpanel_admin`, from `transport.PostgreSQLRoleNameKept`, the only
  fixed role name CelikPanel makes in PostgreSQL that a site's account can
  equal) is refused for a site whether PostgreSQL is installed or not, by
  the panel (`account_kept`) and by the Agent (`site_account_name_kept`),
  before the server's accounts and PostgreSQL's roles are read and before
  anything is made. The Agent does not make that account, nor
  give it a new password, while a system account has its name: it looks the
  name up under the same lock before anything is sent and answers
  `NameIsSystemAccount`; the panel answers the administrator
  `DATABASE_ADMIN_ACCOUNT_NAME_TAKEN` with the site's domain, and the
  PostgreSQL account card says the same. A read only audit at the panel's start and
  hourly shows one line per site whose account is a PostgreSQL role that
  can sign in (`postgresql_role_account`), except where every record of the
  name is the site's own subscription's: another subscription's user
  (critical), CelikPanel's own database account (critical) or a role
  CelikPanel has no record of (a warning, not given to the alert check).
  The audit judges a name, not a role on one cluster; its link opens
  Databases for another subscription's user and Domains otherwise.
  The audit's result is kept in memory; it asks the Agent in parts of at
  most 20,000 names and leaves out names that are not letters, digits and
  underscores. The read sends one constant `SELECT` with no name put into
  it and opens a stopped cluster's role file read only; a role file over 16
  MiB, not whole pages, read short or grown while read makes that cluster
  "unread", never a shorter list.
- **What it does.** Nothing changes for existing sites, users or files;
  adding a site asks the Agent once more (bounded at 45 seconds; a timeout
  refuses the site with a reason and Try again).
- **What it does not do.** No existing account or role is renamed or
  removed and `pg_hba.conf` is not touched; no answer tells anyone to
  remove a database user an application still signs in with. `pg_ident.conf` maps are not read. Only
  the accounts in `/etc/passwd` are compared (LDAP, sssd and systemd's own
  users are not). A role that exists only in the write-ahead log of a
  cluster stopped without a clean shutdown is missed until that cluster
  runs again. A customer can tell a guessed name is in use from a refusal,
  as account names already answered, and a name being made at this moment
  from one that is taken. The panel's own calls to a PostgreSQL of this
  server have no time limit: a hung engine keeps an account-level user's
  name in the list for as long as it hangs. A stopped cluster whose role
  table was rewritten (`VACUUM FULL pg_authid`) reads as unread. A local PostgreSQL recorded by hand
  under the server's own address is treated as another server by the
  panel's account-level user check (the Agent still refuses such a site,
  and the audit lists the pair). If the panel stops waiting for the Agent
  while the Agent still makes a site, the panel's list has already let the
  name go. Moving a database to another cluster recreates its existing
  roles there (no new name), except that a missing role named like any
  system account of this server refuses the move (`ROLE_NAME_IS_ACCOUNT`,
  looked up under the same lock before the role definitions are read;
  accounts that cannot be read refuse it too, `ROLE_ACCOUNTS_UNREADABLE`):
  nothing is created or copied, the source is unchanged, and the
  administrator resolves the pair and moves the database again.
- **Schema / version transition.** None: no table, column or setting. The
  existing alerts table (`monitoring_alerts`) gets rows of the new kind
  `postgresql_role_account` when a critical line lasts past the alert
  delay, whether alert mail is on or not.
- **Recovery.** While a system account has the name of CelikPanel's own
  PostgreSQL account, that account is not made or changed: hosted databases
  and sites keep running, and only the panel's management of that
  PostgreSQL (adding databases and users from the panel) waits. The
  administrator reads the reason, the site and the action on the PostgreSQL
  account card and on the press; once the site is gone (backup, remove, add
  again under another name), pressing "Open CelikPanel's account" makes the
  account. Nothing asks again by itself: autodiscovery opens the account
  only on a record it has just made, once, and logs the reason; no loop
  retries it. Going back to an earlier release: the refusals and the line
  stop, a site whose account is `celikpanel_admin` is accepted again, and
  the account is made again while such a system account exists. Version
  alpha.157 does not know the alert kind (checked at the tag
  `v0.1.0-alpha.157`, `cmd/panel/monitoring_alerts.go:243-275`): a pending
  row is deleted at its first minute, an open row is marked resolved ten
  minutes later, and resolved rows stay in the table until the 30-day
  clean-up (`cmd/panel/metrics.go:362`). alpha.157 does not show them:
  `decodeAlerts` (`web/src/components/MonitoringDetail.tsx:78-79`) drops
  every alert whose kind it does not know, and the unseen count is taken
  from that filtered list (`:88`). A mail of such a row not sent yet goes
  with the general words (`monitoring_alerts.go:896-897`). Nothing else
  changes. Removing CelikPanel leaves PostgreSQL as it is.
- **Evidence.** `cmd/panel/pg_peer_names_test.go` (the collision built from
  the product's own names, each refusal and its words, unread roles, the
  Agent's refusal, a customer reads nothing that is not theirs);
  `cmd/panel/pg_peer_register_test.go` (the list of names being made: a
  site first, paused in the name check and in the Agent, and a user first,
  the import, release on every return, the hold after the access check);
  `cmd/panel/pg_peer_kept_name_test.go` (CelikPanel's own account's name
  refused without PostgreSQL, the customer's answer byte for byte an
  ordinary refusal, the Agent's refusal, the provisioning's refusal on the
  press, the card and autodiscovery, asked once);
  `cmd/agent/pg_kept_name_test.go` (CreateSite refuses that name before
  anything is read; the provisioning sends nothing while a system account
  has the name);
  `cmd/agent/pg_move_names_test.go` (a move that would create a role named
  like a system account sends nothing to the target and copies nothing;
  unreadable accounts refuse it; a role the target has is not concerned;
  the lock is released on every return);
  `cmd/panel/pg_peer_audit_test.go` (the three kinds, the alert check's
  lines, asking in parts and leaving out names that cannot be asked);
  `cmd/agent/pg_role_names_test.go` (every cluster read, stopped clusters
  from their files, a role file over the bound or not whole pages is
  unread, no PostgreSQL, unread clusters, CreateSite and the two database
  user paths refuse before any statement, and
  `TestPGRoleNamesRunsOnlyItsOneConstantStatement` on the code's syntax);
  `web/tests/pg-peer-names.test.mjs`; lab steps in the pull request.
- **Open.** No lab run; no real PostgreSQL was contacted. **No P0 item is
  closed.**

### Branch security/pg-move-closed (the copy of a PostgreSQL database to another cluster is closed; a move made earlier is finished without counting rows; no schema change; constitution 1; invariants 1 and 4; D-022; D-024; D-025; 2026-12-05, candidate alpha.158)

- **Why it is here.** It changes an access gate (a copy to another cluster
  is refused) and the recovery path of a move made earlier (the checks
  before its switch and before its source is removed): constitution 1 (the
  privileged Agent never runs customer content with root or
  engine-administrator rights) and invariants 1 (the owner keeps authority:
  the owner moves the database on the server with PostgreSQL's own tools)
  and 4 (the refusal is decided before anything is read or written).
- **Defect.** The copy read and loaded the database with the rights of
  PostgreSQL's administrator. A rebuild that loads as the database's own
  user needs more design; until then the copy is closed.
- **Contract.** The panel's `POST /api/v1/service/postgresql/moves`
  (sessions and API tokens) answers 409 `PG_COPY_CLOSED` after the
  request's shape is checked, before a service mutation begins and before
  the Agent is asked, and audits the refused request (database and the
  clusters' ports). The Agent's `CopyPostgreSQLDatabaseV1` answers
  `COPY_CLOSED` after the shape check, before any service-mutation step,
  query or client tool. The function that made the copy stays in the tree,
  called from no production code (a test reads the sources). The
  PostgreSQL page offers no copy; one line says why and who acts. The
  checks before a switch and before a source is removed
  (`PostgreSQLSourceCheckV1`, `DropPostgreSQLDatabaseV1` with the expected
  source) send into the database only the write counters and a
  catalogue-only list of its ordinary tables: the number of tables must be
  the proof's and every table the proof kept must still exist; rows are not
  counted again. The service-mutation kind `pg_database_copy` and its step
  name stay known, so earlier jobs' records read.
- **Recovery behaviour.** A move an earlier release made is switched,
  switched back, and its source or copy removed as before. When its source
  cannot be proved unchanged (written after the copy, a table gone or added,
  statistics reset, a proof without write counters, a stored mark whose
  three counters are zero: PostgreSQL discards its statistics after an
  unclean stop) nothing is switched or removed and the words name the way
  on of the step that asked. Before a switch (the record still uses the
  source): remove the copy, then the server's administrator can move the
  database on the server, making its user and the database on the other
  cluster and loading as that user. Before the source is removed (the copy
  may already be in use, CelikPanel's record using it after a switch, and
  hold what was written since): neither is removed; the administrator
  compares the two on the server, carries over what only the source has and
  removes the database there, keeping its cluster running until Remove the
  source has recorded it, and Remove the source then records it (the Agent
  checks exactly that the copy exists and that the source is gone, and
  answers Dropped for a source already gone while the copy is there, before
  any check; for a proof without write counters the panel sends the Agent
  an empty expectation, a write mark of zeros, which the Agent never takes
  as proof, so it never removes a source that still exists, and the panel
  never decides from its cluster list that a source is gone). CelikPanel keeps managing a
  database on the cluster its record names; one made by hand is managed on
  the server. Removing the copy is unchanged. A database is never left without its
  source by this change. Without the panel nothing changes: the clusters,
  the databases and an earlier copy stay as they are.
- **Schema / version transition.** None: no table, column or setting; two
  additive refusal codes (`transport.PostgreSQLCopyClosedCode`,
  `PostgreSQLCopyClosedPanelCode`). An older panel with this Agent gets
  `COPY_CLOSED` as a failed copy (nothing recorded). Going back to
  alpha.157 offers the copy again, with the administrator's rights again,
  and the checks count rows again as the administrator.
- **Evidence.** `cmd/agent/pg_move_closed_test.go` (the RPC refuses and the
  host saw no query, stream, client tool or step, nor its working
  directory; `copyPGDatabase` is named in production code only by its
  definition, as a call or a value, and the parts only the closed copy uses
  (the roles it creates, the rows it counts) only by their definitions and
  inside the closed copy; `"pg_restore"` and `"pg_dumpall"`
  appear only inside the closed copy; the table list keeps the counts'
  catalogue clause; the source check and the drop of the source send into
  the database exactly the two allowed statements, none with `count(` or
  `query_to_xml`, each case keeps today's codes and names its own step's
  way on; a stored mark of zeros is refused by both steps before anything
  is read; a source already removed on the server is recorded by the
  drop; an empty expectation never drops a source that exists and answers
  Dropped, `COPY_MISSING` or `CLUSTER_DOWN` as the clusters are);
  `service_mutation_step_policy_test.go` (the closed
  RPC takes no step); `pg_move_test.go` (the closed copy's own tests still
  run against the function); `cmd/panel/postgresql_clusters_handlers_test.go`
  (refusal before a mutation and before the Agent, for a session and a
  token; the sentences equal the Agent's; `pgCopyToCluster` is named only
  by its definition; a planted earlier move is switched and its source
  removed; removing the source of a proof without write counters asks the
  Agent with an empty expectation, passes its refusal on with the source's
  own way on and records the removal only on the Agent's Dropped, also when
  the cluster list would not have shown the source);
  web `pg-clusters-alpha108.test.mjs` (also: a refused removal of the source
  in the switched state shows its own words in both languages),
  `pg-leftovers-alpha130.test.mjs`, `dialog-shape-contract.test.mjs`.
- **Open.** The copy is rebuilt before it is opened again. The checks no
  longer count rows. Before a switch or a removal they do not see: a
  change the write counters do not count (a `TRUNCATE`); an unclean stop
  of PostgreSQL between writes; large objects; a table rewritten in place;
  changes of structure only; sequence values. The administrator makes sure
  nothing writes to the source before it is removed. The
  refusal of a move for a database user named like a system account (the
  entry above) is no longer reached. The line alpha.141's entry left open
  about moving a database to another cluster stays open. No lab run; no
  real PostgreSQL was contacted. **No P0 item is closed.**

### Branch sandbox/r4a-reach-table (what a site may reach on its own server, one native nftables table by the site account's uid; no schema change; constitution 1 and 3; invariants 1, 2 and 3; D-022; D-024; D-025; D-031; 2026-12-02, corrected 2026-12-03)

- **Why it is here.** It adds a native service CelikPanel owns on the
  server (a table, its file, the owner's file, a boot unit and the table's
  own guard service and timer) and access gates for hosted programs: a
  site's program is not started until its own port's entry is written (at
  the unit's write and at every start or restart through the panel), and a
  PostgreSQL cluster is not made or moved until its port is open to sites.
- **Contract.** `/usr/lib/celikpanel-sandbox/reach.nft` (0600) is a D-031
  managed file: checked with `nft --check`, loaded in one atomic `nft -f`,
  the previous file put back and loaded when nft refuses the new one, a
  file changed on the server kept and loaded as it is (CelikPanel's text
  beside it; the current sites' elements applied after it; a version
  without those sets is its own Problems line). Its rules, in order:
  CelikPanel's own and the system's accounts untouched; DNS only at the
  resolvers `/etc/resolv.conf` names (UDP only at an address the product's
  DNS engine holds); the cloud metadata addresses refused; other servers
  untouched; a site's own programs' ports; the owner's exact entry (one
  account, one port), which stands before the closed list and opens to that
  one account only Redis, Memcached and SSH of the closed ports (an entry
  for any other closed port, FTP's included, or a panel port opens
  nothing, toward a broadcast or multicast address too; an `owner_listen`
  entry on such a port gives nothing); the
  closed list (the panel's ports, the
  database tools' door and local server, FTP, SSH, port 25, the mail
  signing, limit and filter services, Redis, Memcached, the DNS control
  channels and the PowerDNS API), refused in every connection state when
  the port is below the server's local port range; the mail sign-in ports
  at most four at a time; the owner's `owner_any` entries, which never
  open a closed port, wherever it lies; the server's web, mail and database ports; replies
  from a site's own ports; everything else refused and recorded (24 hours,
  by site account and port). A port guard drops a site's handshake answer
  on any port that is not its own (TCP; without its socketless part when
  `net.ipv4.tcp_syncookies` is 2).
  `/etc/celikpanel-reach/allow.nft` is the owner's: created once (0600,
  root alone reads it; an existing file's mode is the owner's), never
  rewritten or recreated, loaded after CelikPanel's file; its refusal never
  leaves the server without CelikPanel's table. `celikpanel-reach.service`
  loads both at boot after `nftables.service` and before the network,
  without CelikPanel. `celikpanel-reach-guard.timer` (30 s; 20 s after
  boot) restarts it only when it is enabled, its file is there and nft
  answers "no such table"; a failed load is tried again after a minute,
  after five such tries every ten minutes, and at once when the file
  changes; it always exits 0 and logs once per change. The unit's loads
  and the Agent's writes share `flock` on `/run/celikpanel-reach.lock`.
  "Off" is the owner's: the unit disabled, masked or its file removed (a
  deleted `reach.nft` is not off: it is written again). Loaded or not is a
  second fact: off but loaded keeps getting new programs' entries until the
  next boot; off and not loaded is left off, its file kept current, never
  loaded. One press, Turn on again, undoes either (not while a unit is
  masked). A port is given to one account at a time; an entry is removed
  only when the records no longer hold it, no process of that account
  listens on it and it is older than 15 minutes. Every state has its
  Problems line with who acts (`docs/SITE-SANDBOX.md` §11.2).
- **What it does not do.** It does not touch any account that is not a
  site's, connections to other servers (except the metadata addresses and
  broadcast/multicast), the mail table's rules or its guard (`egress.go` is
  byte for byte main's), or unix sockets. It does not see an owner's
  redirect from an outside address, nor a proxy-type site whose host-name
  target the web server resolves to this server. It does not change
  PostgreSQL's same-name roles over the local socket, the names other
  customers can list, where tasks and PHP may bind, or the panel's
  treatment of 127.0.0.1 as inside the address list. It does not stop a
  site's program from holding a free port of a service while that service
  restarts (it only keeps that program from receiving TCP from this
  server's programs there).
- **Schema / version transition.** None; no settings row, no panel table.
  The Agent's own record is
  `/var/lib/celikpanel-agent-private/sandbox/reach-model.json`: `installed`,
  `enabled_once`, `enable_pending` (written before the boot unit is first
  written, cleared with `enabled_once`, so a step cut between the write and
  the enable is finished, not read as the owner's off; without it a unit
  CelikPanel wrote that systemd says is disabled or masked is the owner's
  off), `guard_enabled_once`, `sites` (account, uid, ports, when each port
  was added), `database_ports`, `refused` (one note per site account),
  `unresolved`, `kept_sets_missing`, `unproven`, `dns_engine_held`,
  `dns_engine_seen_at` (an address not seen held for 24 hours is dropped).
  A field a build does not know is ignored; an absent one reads as empty
  or "not yet", so a record of an earlier build of this change gets the
  guard enabled once at the next step and its DNS times at the next sync;
  an earlier build's one `last_refused` slot is read once into `refused`
  and not written again. A record that cannot be read is moved aside to
  `reach-model.json.unreadable` by the next write and rebuilt from this
  server (the accounts, programs' ports and database ports in the file;
  installed and enabled from the Agent's list of native files; each port
  kept for 15 minutes from then; the last refused start is not known any
  more); a read rebuilds it in memory only and moves nothing. Three RPCs
  (`Agent.SyncReachV1` in its own job step, with `turn_on`;
  `Agent.ReadReachV1` and `Agent.ReachHeldPortsV1` read only); an earlier
  Panel never calls them, and this Panel treats an earlier Agent's "can't
  find method" as "not yet". The state read gains fields an earlier Panel
  ignores (`seen`, `seen_full`, `wide`, `masked`, `guard_off`,
  `render_stale`, `syncookies_always`, the unprivileged and local port
  starts). The program-control requests gain the program's account and
  port (an earlier Agent ignores them).
- **Recovery.** A reload is one transaction; a flush is repaired within 30
  seconds by the table's own guard while the unit is enabled; a broken
  owner's file leaves CelikPanel's table in force; a refused new file puts
  the previous one back; a step after the start that got no answer is a
  line with Try again; a refused program start is refused with one
  sentence to whoever pressed Start, and the administrator's line says
  why. Going back to an earlier release leaves the table, its unit and its
  guard working; that release adds no entry, so a port given afterwards
  cannot answer and a reused account number inherits a deleted site's
  entries: the owner's action is three lines, each on its own,
  `sudo systemctl disable --now celikpanel-reach-guard.timer`,
  `sudo systemctl disable celikpanel-reach.service` and
  `sudo nft delete table inet celikpanel_reach` (`docs/SITE-SANDBOX.md`
  §11.5). After the panel is removed the table stays; the same three lines
  remove it. The way on by hand, where the unit file is there, is
  `sudo systemctl enable celikpanel-reach.service`,
  `sudo systemctl restart celikpanel-reach.service` and
  `sudo systemctl enable --now celikpanel-reach-guard.timer`; a masked unit
  is first unmasked with
  `sudo systemctl unmask celikpanel-reach.service celikpanel-reach-guard.timer`.
- **Evidence.** `internal/sitesandbox/reach_test.go` (golden file and
  fixture, every rule pinned, the five-view verdict matrix
  `TestReachFlowMatrix`, the port guard, the closed list,
  `TestReachOwnerAnyNeverOpensClosed`, the unit and owner template),
  `internal/sitesandbox/reach_guard_test.go` (the guard's text pinned, its
  "does nothing" states, its retry, exit 0), `cmd/agent/site_reach_test.go`
  (`TestReachUnreadableRecordIsRebuilt`,
  `TestReachUnfinishedEnableIsFinished`,
  `TestReachLostRecordKeepsTheOwnersOff`,
  `TestReachMaskedTurnOnChangesNothing`, `TestReachDeletedFileIsNotOff`
  among them), `cmd/agent/site_reach_control_test.go`,
  `cmd/agent/site_reach_source_test.go`,
  `cmd/agent/site_reach_lock_linux_test.go`, `cmd/panel/site_reach_test.go`,
  the configuration matrix's `nftables.sandbox-reach` and
  `nftables.sandbox-reach-owner` cases, `web/tests/reach-r4a.test.mjs`,
  `web/tests/reach-mail-card-r4a-mounted.test.mjs` and the mounted
  Problems now test; `nft -c` on the rendered files.
- **Open.** The lab round on Debian 13 and Ubuntu 24.04 (the pull
  request's list) has not run: the port guard and the socketless drop on a
  real loopback, the closed list in every connection state, the off and
  masked states and Turn on again, the guard after a flush and its retry,
  the seen sets filling and leaving, the first load on a server with a
  Redis-session site and a contact form on 25, an unreadable record, a
  reboot with a broken owner's file, and an update that returns by itself
  before the step. **No P0 item is closed.**

### Branch dbmanager/s2a-delivery (the database tool's slice S2a: a release carries CelikDBManager's program and screens, verified at release build; the recovery publication gains the program's slot; no schema change; constitution 2 and 3; invariants 2, 4 and 5; P0.1 and P0.3 inputs; D-022; D-024; D-025; D-050; 2026-12-12)

- **Why it is here.** It changes the recovery executor's contract (a new
  fixed slot in the resource publication, P0.3), what an update, a return
  and the release's checks prove about the installed bin (invariants 2 and
  5) and what a release build trusts (invariant 4: a release file is placed
  only after it verified). It offers, starts, opens and binds nothing.
- **Contract.** `make dist` verifies the pinned release
  (`deploy/dbmanager/PIN`, the tool's public key
  `deploy/dbmanager/signing-key.pem`) with `internal/dbmanagerrelease`
  (Go standard library only; one refusal word per cause), then places
  `bin/celikdbmanager` (0755), `third-party/celikdbmanager/` (LICENSE,
  RELEASE, SOURCE, THIRD-PARTY-NOTICES), the release's `screens/` folder
  embedded unchanged in the panel, and the pin's program checksum, memory
  figure and bound on large answers in the Agent (a generated file read
  under the build tag `celikpanel_dbmanager_carried`, never link-time
  variables). The producer of the Agent's native compatibility
  declaration (`deploy/agent-native-contract`) admits a management Agent
  built with exactly that tag; the mail-renewal helper's tag, the
  acceptance-licence tag and any tag beside the carrying one are still
  refused as a helper's build. `make build`, the unit tests and a source install carry
  none: `dbmanagerpin.Current()` is false and the door answers
  `DBM_NO_SCREENS`. The fresh install places the program from a verified
  prebuilt release (0755 root) and removes one a source build would leave,
  saying so in one line; anything at that path that is not a regular file
  stops the installer with a sentence naming the path.
  The recovery publication's bin resource has a fourth managed slot,
  `celikdbmanager`, published 0755: on an update it follows the candidate
  (the candidate's bytes, or absent when the candidate carries none); on a
  return the snapshot's bin tree is restored exactly, with or without it.
  `update.sh` requires the program's bytes equal to the trusted release's
  in a root-owned 0755 file with one link; `rollback.sh` and the two
  pending finalizers compare its type and bytes (the return's publication
  restores the snapshot's tree exactly, metadata included). All four
  require it absent where the release or snapshot holds none.
  A carrying panel runs the door's start (`StopInstances` through the
  Agent, retried until it succeeds) and its 30-second reading of the
  Agent's `State` on every server, the tool installed or not: the first
  release in which that code runs on a released server. Both write
  nothing; with the tool not installed the door stays closed and nothing
  binds. The panel's pages name the door's origin in their content
  security policy only while the door listens.
- **Recovery behaviour.** The update promotes the candidate's recovery kit
  before any coordinator stops (`update.sh` `prepare_independent_recovery_runtime`),
  so the carrying release's own kit writes and reads every intent, receipt
  and material record of that transaction; an earlier kit is the selected
  one only when promotion did not complete, and then nothing was stopped
  or published. A return to a release from before the tool removes the
  program with the rest of the bin exchange (D.8's "the program file if the
  restored bin keeps extra files" does not arise). An earlier release's own
  `rollback.sh` is not the code of a return from the carrying release: the
  return runs the candidate's `rollback.sh` or the selected kit's.
- **Schema / version transition.** No schema, no record format and no
  version change. The intent and material schemas are unchanged; what
  changes is which candidate file the bin target holds. The writer and the
  reader of a transaction's records are the same selected kit. A kit
  without the slot that read a carrying transaction's record would refuse
  it (`ErrUnavailable` from the material check, `ErrOwnerChanged` from the
  intent check), never publish another tree; every later kit keeps the
  slot. The native compatibility
  declaration (`bin/agent-native-contract.json`) keeps its format; the
  carrying Agent's embedded build settings name the carrying tag, and no
  reader on a server inspects build tags. A file named `celikdbmanager` that
  the owner put in the bin before the carrying release now follows the
  candidate instead of staying.
- **Evidence.** `internal/dbmanagerrelease/verify_test.go` (each mismatch
  with its word; the committed pin and key; the real release files when
  present), `internal/recoverypublication/dbmanager_program_linux_test.go`
  (SIGKILL at every publication checkpoint of the update and of the
  return, four snapshot/candidate pairs, on the path a real update runs:
  recovery material v3 prepared, bin and web published, then returned
  from the material alone; the same on the older path without material;
  SIGKILL at each point of the material's preparation for the first
  carrying release; an interrupted update returned; a program changed
  after the update stops the return and is kept as evidence; material v3
  binds the program, its completion proof and a return without the
  candidate),
  `internal/dbmanagerpin` tests with and without the carrying tag, the
  panel's carried-screens test, `deploy/agent-native-contract`'s tag
  admission test (and its real-artifact test with a carrying Agent and the
  mail helper; a test that names every file the tag gates),
  `deploy/test-dbmanager-carried-return.sh` with the real `rollback.sh` of
  `v0.1.0-alpha.165` (also `update.sh`'s mode and link refusals on real
  files, the fresh install's placement, and that the four scripts are
  UTF-8), the panel's page-policy test with the real door, the CI package
  job's fetch, real-file test and reproducible double build.
- **Open.** Debian 13 and Ubuntu 24.04 lab run (the pull request's list):
  the owner's fresh install, an update from the previous release, a failing
  update's return, a return after a completed update, the recovery drill
  with management stopped, and a reboot; the update's controlled start
  beside the panel's door start, and the panel's journal, the door's
  state, port 1925 and the tool's units over five minutes after an update
  on a server without the tool; interrupted updates and returns, a source
  install, an owner's file of that name. Unit files a direct Agent
  install wrote (no panel route offers it in this slice) are left on a
  return to a release from before the tool, inert. **No P0 item is
  closed.**

### Branch fix/bag1-package-original-is-not-the-owners (a new server signs its mail: the opendkim package's own `/etc/opendkim.conf` is not the owner's change; an owner's file that leaves mail unsigned says so; no schema change; constitution 1 and 3; invariants 1 and 2; D-022; D-024; D-025; 2026-12-16)

- **Why it is here.** It changes how the Agent decides whose a native
  service's configuration file is (invariant 1: the owner's changes are
  detected and kept, never overwritten) and what the signing state reports
  (invariant 2: a file the package manager cannot place is "not known", not
  the package's).
- **Defect.** From alpha.143 `openDKIMConfKind` (`cmd/agent/mail_signing_bind.go`)
  counted every text that was not CelikPanel's as the owner's. A fresh
  install's mail setup installs OpenDKIM and then sets up signing, so it
  always met the package's own file, kept it and left mail unsigned. The
  labs since alpha.143 ran on servers updated from releases that had
  already written CelikPanel's earlier text, which is recognised.
- **Contract.** A fourth kind, the package's original, is proved only by
  the package manager's record: one read of the file, its MD5 compared with
  the checksum `dpkg-query -W -f '${Conffiles}'` records for the one
  package `dpkg-query -S` names (no diversion), or with the `%BACKUP%`
  line of the package `pacman -Qqo` names in pacman's local database.
  Fixed arguments, no shell. A failed query, no record, an obsolete or not
  yet installed record, a diversion, two owners or another package manager
  is "not known" and the file is kept and reported as the owner's. The
  package's original is replaced on the same path as CelikPanel's earlier
  text (`opendkim -n`, the owed restart recorded before the rename, the
  rename, the restart that puts the earlier bytes back when OpenDKIM does
  not run). Its bytes are first copied once to
  `/etc/opendkim.conf.package-original` (0644, never overwritten); when the
  copy cannot be written, nothing is replaced. A `.celikpanel-pending` text
  is removed when the file is replaced or already is CelikPanel's text,
  and only when it is CelikPanel's own text. An owner's file read as
  OpenDKIM reads it that does not listen at `inet:8891@127.0.0.1` (or on
  all addresses at 8891) with a `KeyTable`, a `SigningTable` and signing
  mode is the new state `conf_kept_unsigned`: Problems now and monitoring
  say outgoing mail leaves unsigned, that the server owner adds those
  settings and restarts OpenDKIM and the panel; a file with `Include`, a
  host name or anything the reading cannot judge stays `conf_kept`.
- **Schema / version transition.** No schema, record or version change.
  `conf_kept_unsigned` is a new value of the signing state the Agent
  reports and the panel stores as text; a panel from before reads an
  unknown state as unknown (Problems now's "unknown" words).
- **Recovery behaviour.** Interrupted between the rename and the restart,
  the owed-restart record makes the next start restart OpenDKIM, as for
  CelikPanel's earlier text. When OpenDKIM does not start with CelikPanel's
  text, the package's bytes are put back, OpenDKIM runs with them and the
  note says mail stays unsigned until the next panel start tries again.
  The owner gets the package's file back by copying
  `/etc/opendkim.conf.package-original` over `/etc/opendkim.conf`; the
  next panel start proves it is the package's again and replaces it; to
  keep it in use he changes it in at least one place, which makes it his.
- **Evidence.** `cmd/agent/opendkim_package_original_test.go` with the
  real `/etc/opendkim.conf` of Debian 13's `opendkim`
  2.11.0~beta2-9.1+b1 (`cmd/agent/testdata/opendkim/`): replaced and
  bound with the copy and no pending text; put back when OpenDKIM does not
  start (start and signing setup); ten records that prove nothing; one
  changed byte; a pending text with the wanted file; the owner's unsigned
  file; pacman's record; the parsers. `cmd/panel/mail_signing_problem_test.go`
  and `web/tests/mail-signing-unsigned.test.mjs` for the new state.
- **Open.** Ubuntu 24.04's package file was not fetched (the guest's
  mirror is Debian's); Arch's record was not read on a real Arch. The
  combined Debian 13 and Ubuntu 24.04 run before the beta checks a fresh
  install with mail (`docs/TENANT-ISOLATION.md` §6, bag 1 steps). Other
  package files judged the owner's are listed in the pull request. **No P0
  item is closed.**
- **Correction round after the independent review (16 December 2026).**
  `conf_kept_unsigned` is given only when Postfix's `smtpd_milters`
  (`postconf -h`, the list submission uses) names CelikPanel's OpenDKIM at
  `127.0.0.1:8891`; the owner's own list naming another socket, a list that
  cannot be read and a `Mode` without `s` are not judged and take the
  earlier `conf_kept`/`bound` path. The package's original is replaced only
  while both milter lists are CelikPanel's own (an empty list counts) or
  name `127.0.0.1:8891`; otherwise it is kept and the note says it is the
  package's file. The alert and the Problems now words cover a file without
  keys too. That nothing changes when the copy cannot be written is tested
  on both paths; a `.package-original` with other content is left as it is
  and the journal line says so. Evidence: in the same test file
  `TestOwnersWorkingSetupOnItsOwnSocketIsNotUnsigned`,
  `TestPackageOriginalIsKeptWhenTheOwnersMilterListPointsElsewhere`,
  `TestPackageOriginalIsNotReplacedWhenItsCopyCannotBeWritten` and the
  bare-path socket row. No schema change.

### Branch fix/dns-engine-follow-up-and-deleted-zone (a committed DNS server change finishes its last step after a busy server; a zone deleted under PowerDNS no longer blocks the change to BIND; no schema or marker format change; invariants 4 and 6; P0.4 input; D-022; D-024; D-025; 2026-12-17)

- **Scope.** The last step of a committed DNS server change (firewall sync, or
  the normalization of a taken-over PowerDNS, and the component scan) that was
  refused only because the host was busy is run again by itself: bounded
  (24 attempts, the publication waiter's backoff), one at a time, only when no
  other change holds the host lock, through the same path as the card's
  Refresh state; it can never start a switch. A new DNS server change first
  runs that step and otherwise answers 409 `DNS_ENGINE_FOLLOW_UP_PENDING`
  before anything is persisted. The PowerDNS source check accepts the
  deletion receipt of a zone deleted under PowerDNS; every other leftover is
  still refused, now with reason `pdns_authority_outside_manifest`.
- **Correction round after the independent review (17 December 2026).** What
  the card and the 409 say is now true in three cases that were not: (C1)
  "finishes by itself" is said only while an automatic attempt is still due;
  after the last attempt (also when that attempt itself was refused as busy)
  the administrator and Refresh state are named. (C2) The notice is shown
  only after a run of the step has ended still pending for that exact change
  (the change's identity is kept where the result is noted and compared where
  the view is made), so the seconds between a change's commit and the end of
  its step no longer show a false "did not finish". After a panel restart
  memory is empty: the start-up recovery runs the step once before the
  panel's pages are served and notes its result. (C3) While the notice is
  shown the card reads the state again by itself (a GET only, about 5 s after
  the next automatic attempt, otherwise every 30 s, between 10 s and 5 min),
  so the notice goes away when the step finishes. The busy rule is the
  publication waiter's strict one (a busy refusal joined with another failure
  is not busy). Evidence: `cmd/panel/dns_engine_follow_up_test.go`
  (`TestDNSEngineBusyFollowUpStopsAfterItsAttempts`,
  `TestDNSEngineFollowUpNoticeIsNotShownWhileTheStepStillRuns`,
  `TestDNSEngineFollowUpNoticeAfterAPanelRestart`,
  `TestDNSEngineFollowUpBusyClassification`) and
  `web/tests/dns-engine-follow-up.test.mjs`; component tests only.
- **Open.** The waiter's state is memory only. An unreadable post-commit
  marker makes the whole DNS server card "state unavailable" (fails closed).
  If recovery stops before it runs the step (a marker that does not match the
  active authority), the 409 repeats the last noted busy state, the
  `pending` text's Refresh state fails the same way, and after a restart the
  card shows no notice. The reinstall action has no marker and no retry after
  a busy refusal. First setup's words while its DNS step waits ("being
  reconciled", "result unknown") are not the true reason, although the step
  finishes by itself. Nothing here was shown on a real machine; the combined
  Debian 13 and Ubuntu 26.04 check before the beta carries the steps. **No P0
  item is closed.**

### A slow server finishes its first setup, or stops where it can go on (2026-12-26)

Seen on a slow virtual machine on 2026-12-25 (v0.1.0-beta.11): the review gave
up, a package run was killed half-way, and the setup page stayed paused after a
clean rollback. Invariants 2, 3, 4 and 6; D-024 and D-025.

- **Package manager.** A command that changes packages or their lists runs
  outside the operation's lease, cancellation and deadline
  (`cmd/agent/package_manager_run.go`). It stays recorded as the operation's
  worker until it ends; the operation then ends with its recorded reason and
  the panel's existing settling reads it. An ended operation starts no
  package run. Read-only simulations and queries keep their limits.
- **Late answer from systemd.** A unit question without an answer is asked
  again for 30 seconds and is then unknown, never "not enabled". An answered
  refusal stays a verified failure. The question whether systemd is ready
  (`internal/hostplatform`, until now one question of 3 seconds) follows the
  same rule: 10 seconds each, asked again for 30. Without an answer an update
  check says "not known yet", never "not supported"; a setup step, an install,
  a removal and a DNS software change that has not begun waits up to 10 minutes
  and then stops naming systemd, not the package manager.
- **Rollback proof.** A first BIND install undone after its activation began
  leaves named stopped, disabled and without a mask. The Agent now proves that
  shape too (`dns_engine_rollback_stopped_again.go`): exact failed request, no
  journal, no engine state, its own install receipt, BIND not there before,
  no unit enabled, masked, failed or active, no process, no public port-53
  listener. Setup then shows the rolled-back step and offers a revised plan.
- **The last check.** The questions of setup's final check run one after
  another, each with its own time (15 s to ask a local listener, 45 s for one
  question to the Agent, 60 s for the mail host's identity, 150 s for DNS), not
  18 s for all of them. A question without an answer is unknown, never "not
  ready" and never met; the answers of the others stay. A pass asked for by the
  page ends after 10 minutes at the latest and the page waits longer than that.
- **Schema or version transition.** None; no stored evidence changed.
- **Evidence.** Component tests with stand-in package managers and systemctl.
- **Open.** Not shown on a real slow machine. Stopping the Agent's own service
  (`KillMode=control-group`, 30 seconds) still ends a package run. **No P0
  item is closed.**

### Branch fix/recheck-update (an update that stopped cleanly says so; it waits for the Agent's short task; a slow server gets time to prove its DNS; a paused recovery keeps its cause; no schema change; invariants 1, 3 and 4; P0.3; D-024; 2026-12-26)

- **The defects (real-system re-try, 26 December 2026).** A clean stop was
  reported as `recovery_required`, so the update page stayed locked. A short
  command of the Agent refused the update. On a slow server the proof of the new
  DNS records ran out of its 45 seconds, timed jobs gave up on a busy database,
  and a failed database step left no reason. The pause of the recovery pushed its
  cause out of the lines the owner reads.
- **Now.** The updater reads its marker again after the stop: `unchanged` only
  when marker, services and clean-up are all proven, else `recovery_required`.
  `nothing_open` tells the page that no transaction, worker or recovery of this
  request is left; without it the page stays locked. Setup publishes its DNS
  records again by itself only after the Agent proved the undo, at most twice.
- **Kept.** The frozen one-process, ledger and lock proofs, the recovery's guard,
  its three tries and its commands. An unknown result is never read as success.
- **Recovery.** A cut during the wait for the Agent leaves the quiesce marker,
  which the existing recovery resolves. The count of DNS tries is stored with the
  setup and survives a restart.
- **Schema or version transition.** None: `nothing_open` is an additive answer.
- **Evidence.** Component tests in `cmd/agent`, `cmd/panel`, `cmd/recovery`,
  `web/tests` and the update and recovery script tests in `deploy/`.
- **Open.** Not shown on a real server yet. The cause of the empty reason itself
  is not known. **No P0 item is closed.**

### An interrupted package installation is finished from the panel (2026-12-26)

Until now the panel named the one command and the server's owner ran it. The
button Finish does the same work through the Agent; the command stays as the
second way. Invariants 2, 4 and 6; D-022, D-024, D-025 and D-056.

- **What is read, what acts.** `Agent.UnfinishedPackagesV1` only reads dpkg's
  own state. `Agent.FinishPackagesV1` acts once per confirmed request, in the
  one place that runs the package manager (`cmd/agent/package_finish.go`,
  `package_manager_run.go`): one operation with its lease and record, never two
  at once, not while another package manager runs, never stopped by our clock.
- **What it may do.** `dpkg --configure -a`, then, when packages are still
  unfinished, one `apt-get install --fix-broken --no-remove` with existing
  settings files kept. It may install again what is marked `reinstreq` and
  install packages that are not on the server because an unfinished one depends
  on them. A simulation that would remove a package or change any other
  installed one stops it before apt starts, and the answer names them.
- **Closed programs stay closed.** A program that was never set up is held
  masked with the install's own marker, so its package cannot open it with the
  distribution's settings. A program that arrives with a missing package is held
  the same way before apt starts; when that fails, apt does not start.
- **Recovery.** After a power cut or a restart in the middle, the row is settled
  by reading only (nothing unfinished, still unfinished, not known); nothing is
  started again by itself, and the same button does what is left.
- **Schema or version transition.** None: a new kind value in
  `service_operations`, no new record.
- **Evidence.** `cmd/agent/package_finish_test.go`,
  `cmd/panel/package_finish_handlers_test.go`,
  `web/tests/package-finish.test.mjs`; component tests with a stand-in dpkg and apt. The two commands themselves ran
  with real apt and dpkg on a throwaway Debian 13 after real cuts.
- **Open.** Not shown on a real server yet. An Agent that dies while a DNS
  server's units are masked leaves that mask: closed, not open. A removal
  that was cut off still needs the owner on the server, and so does a missing
  package whose version in the package sources has moved on, when installing it
  would change an installed package. A FTP or Exim package held closed is opened by installing the
  component again, which setup does not do for a component it already sees as
  installed. **No P0 item is closed.**

### Branch fix/recheck-setup (a start after a power cut waits for the Agent's decision; held mail programs are opened by their own step; unfinished packages are a state of their own; no schema change; invariants 2, 3 and 4; P0.2; D-024; 2026-12-26)

- **The defects (real-system re-try, 26 December 2026).** The panel's start read
  an interrupted change once, before the Agent had decided it, and then stayed
  on "installing". Setup could not go on after **Finish** held Dovecot closed.
  The setup's DNS step did not name packages that were cut off. A changed
  settings file stopped an install.
- **Now.** The Agent answers "not decided yet" as an answer of its own, and the
  panel asks again within seven minutes without holding its start. The mail step
  opens a held program only after the program's own check accepted the panel's
  settings, and proves that it runs. Every apt install and its simulation keep a
  settings file the owner changed.
- **Kept.** An unfinished package still fails every proof that needs it whole. An
  unknown result is never read as success, and a retry only reads until the
  Agent has decided.
- **Recovery.** A cut during the wait starts the same wait again. A cut between
  opening a program and starting it leaves settings that were already accepted.
- **Schema or version transition.** None.
- **Evidence.** Component tests in `cmd/agent`, `cmd/panel` and `web/tests`.
- **Open.** Not shown on a real server yet. Certificate clean-up and rewriting
  the site files of an interrupted start run at the next start only. **No P0
  item is closed.**

### Branch fix/beta12-corrections, retry corrections (Finish and the interrupted change after a power cut inside a package; an update's last checks wait for a short package command; no schema change; invariants 2, 3 and 4; P0.2; D-024; 2026-12-27)

- **The defects (real-system re-try, 26 December 2026).** Power went while the
  DNS server's package was being unpacked. The panel's start could not decide
  the change and closed component changes, and with them **Finish**, the one
  thing that would have opened them; it asked to restart the panel. An update
  whose new panel already answered stopped at a check after the controlled
  starts because one question met a short package command, and the record named
  the Agent's ledger. Saving the setup plan failed while another write ran, and
  an undone DNS step did not offer Finish.
- **Now, the start.** Finish passes the closed state when three things hold: the
  state comes from the start-up recovery that failed, the Agent names unfinished
  packages at that moment, and neither the Agent nor the panel has another
  operation. A bounded background question only reads; when the packages are
  whole, also after the owner's own command, the panel runs the same start-up
  reconciliation again, and only when it ran to its end is the state opened.
- **Now, the update.** The idle check under the release lock ends with 75 when
  package activity is its only reason; everything else was proven before that
  was asked. After a controlled start the update, the rollback and both
  finalizers ask the whole check again for exactly that status, 60 seconds in
  all for one run. The stop and the record carry the check's own reason.
- **Kept.** Every other operation stays closed. The proof of a rolled-back DNS
  change is unchanged. A failure after the reconciled write is never repeated. An
  active or unreadable ledger refuses at once. No process is exempt from the
  package check, and nothing is remembered from an earlier question. An earlier
  checker without 75 refuses at once, as before.
- **Recovery.** A restart during the question starts it again from the same
  evidence. A Finish that was cut off is settled first and can be pressed again.
  An update stopped by the bound keeps its pending marker, and the automatic
  recovery completes it.
- **Schema or version transition.** None.
- **Evidence.** Component tests in `cmd/panel`, `cmd/agent` and `web/tests`;
  `deploy/test-idle-after-start-wait.sh`; the real checker beside a running
  `apt-get -s` in `TestRecoveryAgentCheckerStandalone`.
- **Open.** Not shown on a real server yet. The panel reads for at most a day;
  after that Finish or a restart asks again. **No P0 item is closed.**
