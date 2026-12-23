# Membership and annual server licensing

*Current-policy reconciliation: October 30, 2026 (seven-day offline window, D-039) · [Türkçe](MEMBERSHIP_LICENSING.tr.md) · D-025*

This document distinguishes the annual license term, the access verification
window (seven days offline since D-039, approved by the owner on 2026-10-29), and
historical behavior. It records existing code and required recovery work; it does
not authorize an update on an installed panel.

Approved product model: one CelikPanel product, four existing authorization
roles, and a celikpanel.net member account independent of panel administrators.
Initially a verified member may issue free server licenses. Each license binds
to one verified public server IP and lasts one calendar year from creation.
Existing activated licenses retain their already-granted expiry; legacy unactivated
licenses receive creation plus one calendar year during the additive migration.
Retrying activation preserves the original term. Server transfer preserves the
term and requires the member's password. No payments or automatic billing yet.

The central service uses PHP 8.3/PDO SQLite on the existing portal host. Its
database, sessions and Ed25519 license signing secret live outside httpdocs and
outside atomic website releases. Each portal wrapper pins an immutable private
application release by its source manifest hash, so website rollback selects
the prior application too. Stage it with deploy/stage-membership.py before the
supported portal publisher; never put the private state in a portal archive. Release-signing and license-signing keys are
separate. Clients receive signed entitlements, never database access. Mail is
sent through the configured authenticated SMTP transport; verification/reset
tokens are short-lived, single-use, hashed and never written to access URLs.

Member UI: registration, email verification, sign-in, password reset, licenses,
issue, copy key, renewal and server release. Match the portal's existing
navy/white typography and provide Turkish and English. License secrets can be shown again after owner-password verification. Stored hashes
authenticate activation; authenticated secretbox encryption permits redisplay. The
storage key is domain-separated from the private license signing secret. A signing
secret rotation must re-encrypt existing keys before retiring the old secret.
Legacy hash-only keys cannot be reconstructed: valid activation stores the supplied
key, or the owner can explicitly save their existing key without rotating it. Panel credentials
remain on the customer's server and are still created in the terminal.

License authentication is not panel authentication. The installer requests a
license without echo or command-line arguments. Activation persists before
continuing installation; an interrupted installation reuses its identity and
entitlement. Panel administrators may activate/refresh in Settings. The current
HTTP access gate applies to normal panel management across all four roles, with
the exact recovery exceptions listed below. Older provisioning-only descriptions
and broad maintenance exemptions are historical, not the current API contract.
A central-service outage retains the existing signed receipt; it cannot extend
that receipt's effective access deadline (at most seven days after its last
successful check, never past the annual expiry).

Server transfer, key replacement and license removal invalidate the old binding
centrally; the panel learns of it at its next check, about hourly while in use.
Signed cached receipts remain usable only until the effective access deadline
described below. If the annual term is still valid but that deadline has passed,
an unreachable verifier produces `verification_unavailable` with reason
`offline_ended` (or `clock_behind`, below). The access endpoint answers
`can_use_panel=false` with that reason, and the browser shows the recovery screen
with the cause, who acts and what to do; it does not route to activation. Existing
workloads are not stopped by this HTTP gate.

Before publication: transactional activation/transfer/renewal tests, auth/CSRF/
token abuse tests, signed entitlement and server-binding tests, provisioning
route coverage, interrupted installation, role isolation, and one bounded
desktop/mobile TR/EN browser inspection plus one correction pass. Production
mail delivery and PHP web-handler capabilities must be verified explicitly;
CLI PHP availability alone does not prove the web handler.

## Current enforced access policy

Source: [license manager](../internal/licensing/license.go),
[panel access gate and exceptions](../cmd/panel/license.go), and
[browser access gate](../web/src/components/LicenseOnboarding.tsx).
The annual term and this access-verification window are separate:

| Decision | Current implementation |
|---|---|
| Effective authorization deadline | The earliest of annual expiry, the signed `offline_until` and `issued_at + 7 days`. The service signs `offline_until = min(now + 7 days, expiry)`. A receipt from a service before D-039 (`offline_until = issued_at + 60 s`) keeps exactly that minute. |
| Ordinary refresh eligibility | At the earlier of signed `refresh_after` (service: `now + 1 hour`) and `issued_at + 1 hour`, minus up to a fifth as deterministic per-server jitter (48–60 minutes). Only authenticated use triggers it; there is no server timer polling an idle installation. Concurrent requests share one refresh. |
| Request wait for a due refresh | A receipt that no longer opens management waits for the shared refresh. A still-valid receipt waits at most 3 seconds, then the request proceeds on it while the refresh finishes in the background; a reachable service's rejection therefore applies to the discovering request. |
| Failed refresh retry | While the receipt is valid: 1, 2, 4, 8, 16, then 30 minutes (each shortened by up to a fifth per server), and never later than the moment the receipt lapses. After it lapses: every 30 seconds on use. The administrator's "Check again" bypasses the backoff, never signature or binding verification. |
| Explicit rejection | `invalid_license`, `invalid_activation`, `license_in_use` or `license_expired` on refresh is persisted at once (`rejected`) and closes management immediately, inside or outside the offline window. |
| Clock safety | `issued_at` is the service's clock. A server clock more than 5 minutes before `issued_at`, more than 5 minutes below the highest clock reading recorded with the receipt (`seen_at`, local, unsigned), or set back while the panel runs (wall clock vs. monotonic time) gives `verification_unavailable` with reason `clock_behind` until a check succeeds; a reachable service is asked at once. A fresh answer dated more than 5 minutes after this clock is refused with check `clock_behind`. |
| HTTP refresh budget | The license client has a 15-second timeout; the shared background refresh is bounded at 20 seconds. |
| Missing/expired/rejected/unverifiable entitlement | Normal management is denied. The access endpoint answers `can_use_panel=false` with state, observation and, for `verification_unavailable`, the reason. The license page (`/api/v1/panel/license`, administrators) also reports `check` (last failed attempt: `unreachable`, `rate_limited`, `invalid_answer`, `clock_behind`), `offline_for_seconds` and `verified_seconds_ago`. |
| Browser behavior | A failed access request retains only a still-valid decision for the same user, without extending its deadline. Unknown access shows connection recovery; a server denial or `license_required` response locks management. |

The current authenticated exceptions are deliberately narrow. All role,
ownership and method checks still apply:

- Session identity and access-status reads; logout, password change and ending
  impersonation remain available.
- License reads, activation and refresh remain available to administrators.
- Administrators can read panel version, update check/status and host-mutation
  readiness, and use the signed-update start/abandon endpoints. Release trust,
  operation identity and mutation admission remain enforced. The user must
  initiate every installed-panel update in the panel interface; API capability
  does not authorize assistant-side installation.

These exceptions do **not** provide general panel access to backups, deletion,
service configuration or other maintenance when the entitlement cannot authorize
management. Existing native workloads and their independent schedules are not
stopped by this HTTP license gate. Full operation after removal of management
binaries is a separate, unfinished [owner-independence requirement](OWNER-INDEPENDENCE.md).

An unreachable verifier after the effective deadline produces
`verification_unavailable` in the manager; it is not proof that the annual
license expired. Explicit rejection of this installation's refresh can invalidate
its local receipt. A mistyped replacement key must not revoke a currently valid
binding. The seven-day window is the whole offline allowance; nothing extends it.

Clock rollback, stated plainly: the window is anchored on the service's
`issued_at` and capped by the signed `offline_until`, so moving the clock forward
never helps and a clock before `issued_at` is refused. Setting the clock back
inside the window is detected while the panel runs and, across a restart, down to
the granularity of `seen_at` (written at every successful check and every failed
attempt, i.e. at least every 30 minutes of use during an outage). The owner is
root on their own server: restoring an old license file together with a clock set
back, or patching the binary, is outside what a local check can stop; that is the
same limit as before D-039, with the window now seven days instead of one minute.

## Operator licence (CelikPanel's own servers, v0.1.0-alpha.170)

Source: [operator licence format](../internal/licensing/operatorlicense/operatorlicense.go),
[panel side](../internal/licensing/operator.go), [signing tool](../cmd/operator-licence/main.go);
decision: D-047's amendment of 15 December 2026.

| Decision | Current implementation |
|---|---|
| What it is | `/etc/celikpanel/operator-license.json`, signed offline with a second Ed25519 key (not the service's), for one server id, with an end date at most 366 days after its issue date. Envelope `{"payload","signature"}`, both in canonical base64; unknown fields and trailing data are refused, the signature covers the decoded payload, and the claims are trusted only after it. Claims `format` (`celikpanel-operator-license-v1`), `product`, `license_id`, `server_id`, `holder`, `issued_at`, `expires_at`, nothing else. The signature covers `celikpanel-operator-license-v1\n` followed by the payload. |
| The file | Opened without following a link; it must be a regular file owned by root, not writable by group or others, at most 8 KiB. Placed by root (`root:celikpanel`, mode `0640`); the panel only reads it. Only Linux reads it. |
| The key | `OperatorPublicKeyHex` beside `PublicKeyHex`. Empty, malformed, all-zero, small-order or equal to the service's key: no operator licence verifies. `make dist` refuses to build a release while it is so; the release guard refuses a release tree holding the signing tool. |
| Valid | `active`, `can_provision`, `kind=operator`, the holder and the end date on the administrator's license page; the effective deadline is the end date. The service is never contacted for it: no refresh, no shared flight, no retry; "Check again" answers from the file; activation is refused with one sentence; `license.json` is neither read for the decision nor written. |
| Clock | A clock more than 5 minutes before `issued_at`, or set back while the panel runs, gives `verification_unavailable` with reason `clock_behind`. No `seen_at` is kept for the file. |
| Ended | `expired` with `kind=operator`, unless the ordinary licence on the server opens the panel; a licence key can be entered. Thirty days before the end, the license page and the dashboard ask for a new file. |
| Not accepted | Opens nothing and changes nothing: the ordinary licence is judged as without the file. Administrators see one sentence with a closed reason (`malformed`, `unknown_format`, `bad_signature`, `other_server`, `no_key`, `not_regular`, `not_root_owned`, `writable`, `too_large`, `unreadable`); the access answer and other roles see nothing of it. |
| Removed | The next request judges the ordinary licence as before. |

Customers' licences are unchanged: every other server keeps the ordinary
licence path above. The signing tool (`cmd/operator-licence`) runs on the key
holder's own computer and refuses to run on a CelikPanel server. Without
`--dir` it uses the folder that holds the program when its key file is there,
otherwise `celikpanel-operator-licence` in the user's home folder. It has no
network code; on Windows the terminal library it uses (`golang.org/x/term`,
through `golang.org/x/sys/windows`) links Go's standard network package for
one type only, and a test allows exactly that one importer.

## Required recovery behavior — not yet fully implemented

[D-025 and the resilience contract](RESILIENCE-CONTRACT.md) require typed access
reasons and separately scoped authenticated status/recovery capabilities.
A failed observation must not be converted into a different diagnosis: verifier
unavailability must not imply that the owner needs a new license key; a failed
session lookup must not be treated as a confirmed unauthenticated response.

The current boolean access response and shared `license_required` denial do not
preserve that distinction across the frontend/backend boundary. An authenticated
recovery/status surface independent of the normal Agent and candidate startup
also remains open work. Its implementation must preserve identity, server and
operation scope, sensitive-data boundaries, current license deadlines and the
user-only panel update rule. This is not permission to extend leases, bypass
licensing or expose unrestricted privileged actions.

## Historical activity policy (Alpha 59) — superseded

The following timing and admission description records Alpha59 behavior. It is
retained to explain older installations and receipts; use the current policy
above for present code. The daily refresh, 15-minute failure backoff, seven-day
cached access and broad maintenance access are no longer the current client
contract.

Alpha59 had no startup/hourly licensing poll. Authorized API requests from admin,
reseller, customer and additional-user sessions used one shared activity hook.
The first request after the signed daily refresh deadline started one coalesced,
bounded refresh, with a 15-minute backoff after failure and no idle retry timer.
Provisioning used the local signed receipt; login and maintenance remained open.
This paragraph is historical evidence, not a promise of those exemptions today.

## The member service as a program (PostgreSQL)

`cmd/membership` serves the account pages and the panel API at `/account/` (D-047's amendment of 22
December 2026). It listens on the loopback, or with `-listen=unix:/PATH` on a socket file,
behind the web server of its own machine.

- **Start:** `membership serve -private=DIR -behind-web-server -create-tables`. `HOST` and `PORT`
  come from the environment. `membership public-key -private=DIR` prints the public half of the key
  in `DIR` and ends with an error when it is not the one installed panels know.
- **`DIR`** is private to the program's own account and outside every web folder. It holds
  `signing.key` (base64, mode 0600; a link or a wider mode is refused) and the session files of
  signed-in members. The program never makes or writes a key. A backup that contains `DIR` contains the key.
- **Environment:** `SITE_ORIGIN`; `PGDATABASE`, `PGUSER`, `PGPASSWORD` and, when needed, `PGHOST`
  and `PGPORT`; `SMTP_HOST`, `SMTP_USERNAME`, `SMTP_PASSWORD` and, when needed, `SMTP_PORT` (465) and
  `MAIL_SENDER` (the mailbox that signs in). A database on another machine needs
  `PGSSLMODE=verify-full`. Mail leaves only over verified TLS with a signed-in mailbox.
- **Tables** are made by `-create-tables` only, only in a completely empty database, all or none. A
  database that holds anything else is refused and left alone; one that already holds the tables is
  used as it is.
- **Changes that decide from what they read** (registration, activation, the one-server rule, release,
  replacement, removal) take one lock for the database first; the tables' own constraints refuse
  what must never be true.
- **The visitor's address** is the last value of `X-Forwarded-For`, and only from the machine's own
  web server, which must write that header itself (`proxy_set_header X-Forwarded-For $remote_addr`).
  Without a usable value the answer is 503. Another program on the same machine that can reach the
  port could name an address of its choice: do not run programs you do not trust beside it.
- **Mail waits in an outbox.** A request only records that a member is owed a mail; the program sends
  it, and tries again after 1, 5, 15, 60 and 180 minutes when the mail server is away. A confirmation
  or a notice is given up after a day, a password reset after half an hour. The link is made when the
  mail is sent, so none is ever stored readable. The answer is the same for an address without an
  account and does not depend on the mail server; the forms that may owe a mail take at least a tenth of a
  second to answer, so that the time does not tell the two apart.
- **A mail is in one language**, Turkish or English, that of the page the person used, and its
  link opens the page in that language. The program remembers it in memory only: a mail still waiting
  when the program is started again goes out in English. The mail server is greeted with the host name
  of `SITE_ORIGIN`.
- **How many mails one mailbox gets** is counted when a mail was really sent, each kind for itself: three
  confirmations in an hour, `name+anything@` counted as `name@`, and three resets of one account in the
  half hour a link works. So an outsider who asks again and again cannot leave a member without a link
  that works. Past the limit nothing is sent and the answer stays the same.
- **Signing up is guarded**, because it mails an address nobody has confirmed. The two forms that can do
  so (create an account, send the confirmation again) need a short silent computation by the page's
  script; without scripts they say so and cannot be used. A ticket counts once, for one form and one
  session, for half an hour, and not before three seconds; a field no person sees must stay empty.
  All visitors together get 20 such mails an hour and 60 a day; past that only signing up waits. A
  password reset goes to confirmed addresses only and is not counted there. An account whose address
  is not confirmed is deleted after three days.
- **Passwords** have 8 to 128 characters with a letter and a digit. For one account, ten tries in 15
  minutes from one address, and twenty wrong ones in 15 minutes from all addresses together. An outsider
  can reach the second limit, so it ends by itself. A new password by mail lifts it at once, and the first one for the
  address it is set from; who goes
  on trying from ever new networks can reach it again. Signed in, every form that asks for the password
  shares ten tries in 15 minutes.
- **Request limits by address:** an IPv6 address counts as its /64. Panels have 60 requests a minute from
  one address, which servers in one /64 share; one that finds it used up asks again later. The pages'
  forms are counted per /64 (30 in 15 minutes) and per /48 (120). Many IPv4 addresses together can still
  slow signing in, because only two passwords are checked at a time; it recovers when they stop.
- **Sessions.** Only a signed-in member has a session file, for 12 hours at most. A visitor's form value,
  language and notice are in a signed cookie; nothing is stored for him. Requests of one session are
  answered one after the other; past eight waiting, or five seconds, the answer is 503.
- **A member** changes the password (the present one is asked) or signs out everywhere on the account
  page. Every other session ends, unused reset links with it, and after a change a notice is mailed.
- **When the database does not answer**, is of another version, or holds no licence yet, the answer
  is 503 and panels keep their receipts. So is the answer to a token made by our key for a licence
  this database does not know. `-database-is-authority` ends the last rule after a deliberate restore.
- **When a licence's own server calls from its other address family** (IPv6 while it is bound to IPv4, or
  the other way round), proved by its server id and its token, a refresh is answered 503, not
  `license_in_use`: the panel keeps its receipt and asks again. The binding stays; a server that has
  changed for good needs the licence released. Another address of the same family is refused as before.

### Together with the support form

A site has one program and one port. `membership site` takes the place of `membership serve`, with the same
arguments, and runs two parts behind that port: the member service at `/account/` and the support form
(`support/`) at `/support/` and `/tr/destek/`. Every other address answers 404.

- **Each part is a process of its own.** When one ends, the other goes on; the ended one is started again
  after 1, 2, 5, 15 and then every 30 seconds, and its pages answer 503 meanwhile. If the member service
  cannot start at all, the program ends, so that the panel shows the failed start.
- **The form is shut off from the member service** by the kernel (Landlock, version 6, Linux 6.12): it can
  open its own folder, `/etc`, `/usr/share` and the name service's files, and nothing else: not the signing
  key, the sessions, the website or what other processes show under `/proc`. It reaches no TCP port but the mail
  server's and signals nobody outside. Landlock does not look at everything; a filter over the system calls
  (seccomp) refuses the rest: MPTCP, Unix sockets and other ways to the same servers, PostgreSQL among them,
  which the panel's own limits leave open; any new listening; changing the mode, owner or attributes of any
  file, the signing key's among them; and setting another process's limits or priority. What stays open: UDP, for
  name lookup; seeing that a file of a known name exists, its size and owner; and setting such a file's times. It
  checks at every start that the key's folder is shut and the filter is in place.
  **Where this is not possible the form stays closed** and the member service runs; the log says why.
- **Passwords are not shared.** The form is told only its own settings. It signs in to the same mail server
  with a mailbox of its own; without one it sends nothing, and never uses the member service's.
- **The member's session does not reach the form.** Both parts are one origin, so the browser sends the session
  cookie to both; the program takes it out of what the form gets, and the form cannot set one either. A page of
  the form still belongs to the same origin as the account pages.
- **Memory:** the form is refused more at 300 MB and ends alone; the member service gives memory back above
  180 MB. With a flood of heavy pictures and one of sign-ins at once all parts together reached 407 MB; at 512 MB
  the panel's limit would end the whole program.
- **The parts' sockets** are in two folders of the temporary folder, held with a lock (`flock`) for as long as the
  program runs: the system's daily clean-up (`systemd-tmpfiles`) passes by such a folder.
- **More environment:** `SUPPORT_SMTP_USER`, `SUPPORT_SMTP_PASSWORD`, `SUPPORT_TO`, `DESK_PASSWORD` and, when needed,
  `DESK_LANGUAGE`, `KEEP_CLOSED_DAYS`, `KEEP_SUSPICIOUS_DAYS`, `DATA_LIMIT_MB`, `REQUEST_LIMIT_KB`
  ([support/README.md](../support/README.md)). The messages are in `support` inside the private folder.
- **The web server** must send the three addresses to the program and leave their headers alone. It waits 60
  seconds for an answer in the panel's own setup; the form has needed under 10 with eight senders at once.

## IP binding and retained receipt compatibility

The PHP service takes the source IP only from web-server REMOTE_ADDR, never client
JSON or forwarded headers. Its front proxy must reliably restore the real peer IP.
IPv4-mapped IPv6 is normalized. Private/reserved source addresses are rejected.
The explicit loopback development mail fixture maps its local peer to a fixed test
public IP; this is not enabled on the production HTTPS origin.

The fixed public IP identifies a license's server assignment, not physical hardware.
Shared NAT is unsuitable for distinguishing servers; use a dedicated fixed egress
IP. Dual-stack egress changes require a binding change just like any IP change.
Receipts remain v1 and machine-bound locally for compatibility with installed
clients. Reinstalling at the same bound IP with the key replaces the machine binding
and invalidates the previous refresh credential, preserving key and expiry.
The signed v1 format permits an offline deadline up to seven days after
issuance, bounded by annual expiry; since D-039 the service signs exactly that
and current panels honour it. Panels from v0.1.0-alpha.64 (#134) up to the
release carrying D-039 still apply their own one-minute cap to a seven-day
receipt; panels before alpha.64 already honoured the signed window. Older receipt formats do not grant
a current client a longer authorization window.
Legacy machine-bound licenses bind the observed IP after proving the original
machine and key/refresh credential; an already reinstalled legacy server requires
the owner to release its old binding first.

Changing server/IP requires the member password, clears the binding and increments
credential generation, but keeps the key and term. Key replacement is separate and
preserves IP and term. None of these operations stop existing workloads.
