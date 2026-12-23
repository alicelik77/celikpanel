# Browser inspection of access and setup states

A development tool. It opens the built interface in a real, installed Chrome
against a mock of the Panel API, walks through the states that component tests
cannot show, and saves a screenshot and a text record of each one. A person (or
an assistant) then looks at the screenshots.

It was written on 2026-10-08, after two interface changes had passed their
component tests and still showed eight defects on screen: text broken inside a
word, a notice below the fold, two stacked scrims, a failure colour on a state
that was not a failure. None of those is visible to a test that renders React to
a tree.

## What it never does

- It contacts nothing but `127.0.0.1`. `mock.mjs` listens on the loopback
  address only, and `run.mjs` opens only that address.
- It does not contact an installed server, celikpanel.net or a license service,
  and it holds no credentials. Host names such as `panel.example.com` are text
  on the page; nothing resolves or opens them.
- It starts no update, setup or other change anywhere. Every "server" answer is
  a constant in `mock.mjs`.

## What it needs

- Node.js (the version the web build uses).
- A build of the interface: `npm run build` in `web/`, which writes `web/dist`.
- An installed Chrome or Chromium. Set `CHROME_PATH` if it is not in a usual place.
- `puppeteer-core`, installed **outside the repository**:

  ```
  npm install --prefix ~/.celikpanel-browser-inspect puppeteer-core
  ```

  It is deliberately not a dependency of `web/package.json`. The release build
  runs `npm ci` on exactly what that file and its lock name, and its result is
  signed and reproducible; a browser driver that no build step and no shipped
  file uses does not belong in that set. `puppeteer-core` downloads no browser.

## How to run it

From the repository root, after `npm run build` in `web/`:

```
export BROWSER_INSPECT_MODULES=~/.celikpanel-browser-inspect
export BROWSER_INSPECT_OUT=/tmp/celikpanel-shots        # default: the system temp directory
node web/tools/browser-inspect/run.mjs desktop en light 4801
node web/tools/browser-inspect/run.mjs phone tr dark 4802 setup,busy
```

Arguments: viewport (`desktop` 1440×900 or `phone` 390×844), language (`en` or
`tr`), theme (`light` or `dark`), a free loopback port, and optionally a
comma-separated list of scenarios. Each run starts its own mock on that port, so
several runs can go side by side on different ports. The whole set for one
configuration takes about eight minutes; `hold` alone is four and a half of
them, because it waits twice for a real access decision to run out in a hidden
tab.

`BROWSER_INSPECT_DIST` serves another build than `web/dist`.

The scenarios from `twofactor` on never let the browser leave the loopback
address: `panelcert` watches for the one move the product makes on purpose (to
the Panel's secure address after its certificate was issued), records where it
was going and stops it before anything is contacted. `monitoring` waits a
minute for the page's own poll, and `lookup` half a minute for a capability
answer to age, so the whole second set takes about six minutes per
configuration.

Output: `<out>/<viewport>-<theme>-<language>/<state>.png` and a `report*.json`
with, for every state, the visible text, the open dialogues, what has focus,
horizontal overflow and clipped text, plus the measurements a scenario adds
(where the notice is relative to the fold, which text is drawn in the failure
colour, which layer is on top, how many scrims darken the page, where the
browser broke an address). The scenarios from `adddomain` on add, for every
state, which negative sentences were on screen (`negativeText`), which checking
lines and notices were, which buttons were disabled, and what changed place or
size when the answer arrived (`moved`).

## Scenarios

| Name | States |
| --- | --- |
| `setup` | review and progress with the planned-restart notice, the restart itself, the hold over the wizard, the readiness page, continuation, completion (01, 02) |
| `otherdrop` | a lost connection at another step keeps the unknown-result wording (03) |
| `busy` | a step refused because the server was busy, for each typed reason and for none (04) |
| `stops` | the same lead area for a verified step failure, an unmet prerequisite, a license wait, a run in progress and a result being confirmed (04b–04g) |
| `hold` | the access hold over a dialogue with unsent input: quiet return, failed read, keyboard and pointer, the reload offer, a slow read, a dropped connection, a visible refusal, then the reload dialogue (05, 10) |
| `overlays` | the hold over the component-operation overlay and over the update lock, and the reload dialogue over the hold (11–13) |
| `address` | a long secure address in the wizard, at the restart, in the hold and on the readiness page (14) |
| `negative` | a known missing or expired license still takes the whole screen (06) |
| `firstload` | first load with a slow, failed or dropped session, readiness and license read (07) |
| `session` | the session ended under a page in use (08) |
| `capabilities` | reference: a dialogue opened while its data is slow (09) |
| `adddomain` | the Domains page and the Add domain dialogue while this server's capabilities are slow (frames during the read), failing (then Retry), known negative and known positive; the dialogue over a page that already has the answer (20–23) |
| `domainslist` | the domain list slow, failing (then Retry) and known empty (25) |
| `databases` | the Databases page: engines and one engine's lists slow, failing, empty and populated; a list that could not be read again after a delete; the panel's own account after it was removed (30–33) |
| `connection` | one domain's page: the connection card slow, failing, not checked by the server (`status: unknown`, every list `null`), known negative and known positive; the domain's own database list (40–41) |
| `twofactor` | Settings, two-factor sign-in: the status slow, failing (then Retry), known off and known on (50) |
| `panelcert` | Settings, the certificate the Panel serves: its state slow, failing, known, and not readable by the Panel; a request that succeeds on the page that asked (what it says before it moves, "Stay here", and the one move when left alone), in another section and in another tab (neither is moved); a poll that gets no answer; a request reported as failed (51) |
| `accounts` | Accounts: the list slow, failing, known empty and populated; the plans failing on both tabs; a list that could not be read again after a change (52) |
| `files` | a domain's files: a folder slow, failing, populated; another folder opened while it is slow (53) |
| `domainssl` | a domain's certificate: the tab opened while the page's first read is slow, known none, the tab opened over the answer the page already has (shown as the earlier answer with its controls off while it is read again; since 2026-10-10 the strip under the domain's name reads this address on every tab), failing; a successful request whose re-read is slow, and one whose re-read fails. A request must arrive at the mock exactly once, or the scenario fails (54) |
| `importer` | import: the subscriptions slow and failing; an apply that loses its connection, then the check that only reads, with the domain present and absent (55) |
| `dashboard` | the dashboard: the four counts and the navigation badge slow, failing and known; the license notice for "could not be verified", for a known expired license and for a failed read (56) |
| `monitoring` | monitoring: slow, known, a poll that fails a minute later, failing (57) |
| `lookup` | pages opened by their address: a domain whose list could not be read or that the server does not list, a component after a reload, and a domain's tabs after a later capability read failed (58) |
| `component` | one component's page: its record known, could not be read, installed without a unit; its log failing; the help drawer and a help text that cannot be fetched (59) |
| `installdialog` | the install dialogue of the components list: whether a repository is required, slow, known required and failing (60) |
| `scrim` | the page under the access hold, with the colour of the scrim and of a muted text under it (61) |

## Limits

The mock answers what these screens read and nothing more; a route it does not
know gets a 404, as the report shows. It proves nothing about a real server, a
real certificate, a real restart or real timing. It is one Chrome on one machine:
no Safari, no Firefox, no screen reader, no touch device. Looking at the
screenshots is the inspection; the script only makes them.

## The browser profile of the live tools (2026-10-11)

`live-restart.mjs` and `cold-load-set11.mjs` open Chrome with an on-disk profile.
They put it under a short path (`profile-dir.mjs`): `%TEMP%\cpb\<8 hex>` on
Windows, `/tmp/cpb-<8 hex>` elsewhere, or `<LIVE_PROFILE_ROOT>\cpb-<8 hex>` when
that variable is set. Each run prints the path and its length and writes
`browser-profile-<8 hex>.json` (the length and where the path came from, not the
path) into its out-dir. A path longer than 120 characters is refused before
Chrome starts: set `LIVE_PROFILE_ROOT` or `TEMP` to a shorter directory.

The eleventh native record (set11, cell E) found that a profile 177 characters
deep could not open CacheStorage ("Failed to execute 'open' on 'CacheStorage':
Unexpected internal error"), so the recovery service worker never installed in
that browser, while the same Chrome with a short profile path registered it and
showed the product's offline page. That Windows' 260-character limit is the
mechanism is inferred from the error, the empty CacheStorage directory and the
path arithmetic, not read from a Chrome line naming the path. `run.mjs` passes
no profile: puppeteer makes its own under the system's temporary directory.
`cold-load-set9.mjs` is kept as set9 ran it: its profile is still under the
out-dir, so a long out-dir path on Windows meets the same limit there, and it
neither checks nor records the length. The tool refuses a long path but also
prints it (it can hold the user's name); only the `browser-profile-<8 hex>.json`
record leaves it out.

## Not shipped

The customer archive is assembled by `make dist`, which copies `web/dist` and
never `web/` itself, so nothing in this directory can reach an installed server.

## Scenarios of the second batch (2026-10-09)

These live in `scenarios-batch2b.mjs`, with their mock routes in
`mock-batch2b.mjs`, so two batches of scenarios can be merged without touching
each other's lines; `run.mjs` and `mock.mjs` each load them in one marked block.
A scenario can also set the whole component scan the mock answers
(`managedScan`, cleared by every reset), because a component page treats a scan
with a part missing as one it could not read. An override can carry `times`
beside `after` (apply to that many requests, then let the rest through), and
`clearAll` removes every override, whichever batch set it.

| Name | States |
| --- | --- |
| `dbconfig` | the Components list as the scan of this batch draws it (50-0); the PostgreSQL page, opened from that list with Manage, while the one read shared by the file list and the sections under it is slow and failing (then the one Retry), and known without the file; `postgresql.conf` slow, failing, changed, saved, refused because the file changed (409), refused by PostgreSQL next to the field, reload failed and restored, reload failed with the previous file back and the unit still not reloading (the server runs its previous settings; what it runs is unknown), answer lost; `pg_hba.conf` loaded, failing, a rule marked for removal, the lockout refusal, a new rule incomplete and refused next to the rule; a MariaDB option file failing, loaded, refused next to the field, saved and waiting for a restart; the raw file loaded and failing (50–54) |
| `mailscreens` | one domain's Mail tab: the mailbox list and the webmail card slow, failing (then one Retry), known empty and known unavailable, usage that could not be read; the catch-all address slow, failing, known none, known set, refused because it changed (60–62) |
| `mailqueue` | the Postfix page: the queue slow, failing (also with the cause the server verified and Postfix's line), known empty and populated; a mail policy that was written and not reloaded, for an Agent that names no stage and for each stage (`check`, `reload`, `verify`) and the unknown outcome, with the saved values in the form from that answer; then a save without a change that reloads Postfix, and one that Postfix still refuses (70) |
| `cron` | a domain's scheduled tasks with a disabled task, and that task enabled again; a crontab that could not be read because the site user is not in `/etc/cron.allow`, is in `/etc/cron.deny`, with no verified cause and a line crontab printed, and with neither, each followed by Retry (80) |

Each state's record adds which negative sentences were on screen, the checking
lines and notices, how many fields existed and were enabled, the enabled and
disabled buttons, the fields marked invalid with the message tied to them, and
targets smaller than 24 px. The per-row column names of the access rules are
hidden on a wide screen on purpose (the first row names them) and are recorded
as "truncated"; that is the record, not a defect.

## Scenarios of the third batch (2026-10-09)

These live in `scenarios-batch3.mjs`, with their mock routes in
`mock-batch3.mjs` (state under `state.b3`, sent whole through `/__ctl`; without
it the defaults answer, so the scenarios of the earlier batches see a server
whose firewall is on). `run.mjs` and `mock.mjs` each load them in one marked
block. `dnsreconcile` waits 34 s and then 20 s on purpose: slow polls with
nobody touching the page.

| Name | States |
| --- | --- |
| `servicepages` | the Fail2ban page: the jails slow then known, the banned addresses failing (then Retry), a ban lifted whose re-read fails, both lists known empty; the Nginx page: global settings slow then known, TLS settings failing (then Retry), rate limits known empty; the PHP page: the extensions slow, known, failing (then Retry), a switch the server refuses, php.ini failing (then Retry); the Dovecot page: its two figures slow, known, failing (then Retry); the PowerDNS page with its file list (70–74) |
| `attention` | the dashboard's attention list: checking and known with nothing to list (what stands under it must not move), one item that arrives late and the firewall confirmation, an item already listed while another read is on its way, a firewall answer without a state (the Agent's error sent with a 200), a refused read (then Retry), component records that could not be read, and component records that are not current, measured from the checking state (80–82). The section is below the fold on a phone and is scrolled into the window before each screenshot |
| `dnssettings` | Settings → DNS: the saved settings slow, known, failing (then Retry) (83) |
| `dnsreconcile` | a DNS engine change that has recorded nothing for four minutes: what the lock offers, how many reconcile requests arrive while nobody acts (none) and after each "Check now" (one), for a check that changes nothing, one the server refuses and one that finishes the change; then a change accepted forty minutes ago, past the card's safety limit: the lock is released, nothing reads or sends by itself, and the card's notice offers the same check (84) |
| `editorheight` | the PostgreSQL page while `postgresql.conf` is read and after: where the raw files under the editor's card stand relative to the fold (85) |

Each state's record adds which negative sentences were on screen, the checking
lines and notices, the enabled and disabled buttons and switches, and, where a
scenario measures it, where the element under the changing part stood before
and after (`under`, `moved`). A place is recorded only for an element that was
found; a scenario that should measure one and finds none fails. The Fail2ban,
Nginx and PHP pages have nothing under their tabs and record no `moved`.

`mock.mjs` answers the tracker's read of the active component operation with
the envelope the Panel sends, `{"operation": null}` when nothing is running.
Until this batch it answered a bare `null`, which the tracker reads as "could
not find out"; a lock held by another screen then drew the "connection
interrupted" treatment, which a real Panel does not cause.

## Scenarios of the fourth batch (2026-10-09)

These live in `scenarios-batch4.mjs`, with their mock routes in
`mock-batch4.mjs` (state under `state.b4`; the routes answer only while a
scenario of this batch has set it, and each scenario clears it at its end).
`run.mjs` and `mock.mjs` each load them in one marked block.

A read is made slow or failing with the overrides of `mock.mjs`, which are per
address. A change whose answer is lost is set in `state.b4` (`lose`, `loseAs`,
`loseApplied`), so that it does not touch the read of the same address. The
mock ends that connection with bytes that are not an answer. It does not merely
reset it: when a connection had carried an earlier request, Chrome sends the
request again by itself, change or not (one click, three arrivals, seen on
2026-10-09), which is the browser's doing and not the page's.

| Name | States |
| --- | --- |
| `domaindns` | a domain's DNS tab: the zone, the records and the signing state each slow, known, failing (then Retry); the place of the records table while the signing card checks; the row actions; a zone the server says is missing; a zone with no records; a record added whose answer is lost (90) |
| `domainhosting` | Hosting type: the saved settings slow, known, failing (then Retry); a Node.js project's application slow and known; polls that fail and the poll that answers again; Apply with a gateway answering in the Panel's place (91) |
| `domainphp` | PHP: slow, known, failing (then Retry); the pool form's values (92) |
| `domaingeneral` | General: slow, known, failing (then Retry); the alias actions; an alias removed whose answer is lost (93) |
| `domainapps` | Applications: slow, known, failing (then Retry), known empty; an install whose answer is lost (94) |
| `domainmailauth` | Mail → Authentication: slow, known, failing (then Retry); a record published whose answer is lost (95) |
| `domainlogs` | Advanced → Logs: slow, known, failing (then Retry), known empty; auto-refresh with refused polls, then one that answers (96) |
| `domainbackups` | Advanced → Backups: the list slow, known, failing (then Retry), known empty; the row actions; a backup whose answer is lost and that was not made; the linked databases failing (97) |
| `sslcard` | the certificate card of a domain's overview: checking, known none, could not check (then Retry), with the card's height in each (98) |
| `lostforms` | what a form does once the state was read again after a lost answer (2026-10-10): a DNS record the server did not make (the form keeps what was typed) and one it finished late (found by "Check again", the form closes); an alias made and not made; Apply of the hosting type and the PHP pool not taken, with the entered value kept (100) |
| `sslfact` | the certificate line of the strip under a domain's name, on the overview and on the DNS tab: checking, known, could not be checked with its own Retry, after Retry (101) |
| `rowactions` | the Domains list, the Databases page and Fail2ban's banned addresses: whether each row action is within the width of the screen and on top, with the table scrolled to its start, and on how many lines its label is drawn (99) |

A scenario of this batch **fails**, and its error is in the report, when a state
that should show a checking line, a notice or a result-unknown notice shows
none; when a negative sentence is on screen while its read is slow or failing
(matched as whole words: "Durdu" is not the button "Durdur"); when the page
sent a lost change more than once, or it arrived more than once; when "Retry"
or "Check again" sent anything but reads; when a poll did not run; or when a
row action is off the edge or covered at the width of the screen, or its label
is on more than one line. Since 2026-10-10 a lost change names the state its
notice must be in once the state was read again (`read`, `made` or
`not-made`), and the scenario fails on any other. Each state is
brought into the window before it is photographed (on a phone the tabs of a
domain fill the first screen); where the result-unknown notice stood before
that is recorded as `notice.inView`.

## Scenarios of the request identity and the service actions (2026-10-10)

These live in `scenarios-batch5.mjs`, with their mock routes in
`mock-batch5.mjs` (state under `state.b5`; the routes answer only while a
scenario of this batch has set it, and they are asked before the routes of
`mock.mjs`, because some addresses are the same). `run.mjs` and `mock.mjs`
each load them in one marked block.

The mock keeps the contract of the Panel's guard (D-029,
`cmd/panel/request_identity.go`) for the eight routes that carry an identity:
no header is `428 REQUEST_ID_REQUIRED`; the first arrival of an identity makes
the change once and stores its answer (the status only for the two routes
whose answers are never stored and for an answer that carries a minted
password); the same identity with the same request again is answered from that
row, `409 REQUEST_IN_PROGRESS` while the first still runs (after 1.2 s here;
the Panel waits 20 s), `409 REQUEST_OUTCOME_UNKNOWN` after a "restart" and
`409 REQUEST_COMPLETED_RESULT_NOT_RETAINED` where the answer was not kept.
Here the connection IS reset, as a real one: what Chrome then sends again by
itself carries the same identity. The mock counts, per change, how often it
arrived, how often it was made, how often it was answered from the row and
which identity each arrival carried.

A scenario sets `state.b5.plan["METHOD path"]`: `loseFor` (ms after the first
arrival during which every answer is lost; 1000 lets the page's own second
asking, 1.5 s later, be answered; -1 loses every one), `loseAs: 'gateway'`,
`restart` (with `applied`), `slow`, `fail` (the Panel's own refusal) and
`noHeader` (a page that predates the update). An override of `mock.mjs` can
carry `method`, so that a read is slowed down at an address that also takes the
change.

| Name | States |
| --- | --- |
| `idbackup`, `idrestore`, `idcertificate`, `iddomaindb`, `idserverdb`, `idaccount`, `idpeer`, `idimport` | one scenario per change (manual backup, restore, Let's Encrypt, a domain's database, a database on a server, the engine account, a VPN device, cPanel import): (a) the answer arrives; (b) the connection is reset and the second asking is answered from the first run (for a one-time result: the notice that says what was made and what to do); (c1, c2) the second asking is lost too: the notice while nothing was read again, with the controls it holds, and after the read; (d) the Panel restarted while the change ran; for the backup and the import also (e, f) the first arrival still running, then finished, and (g) with the VPN device a page that sends no header (110–117) |
| `idrefusal` | the Panel's own 502 with a sentence on a route whose answers are never stored: shown, and not asked for again (118) |
| `serviceaction` | Restart on a component's page, on Postfix's page and from a row of the components list, answered with a verified failure (the check refuses; sent and not in that state, with the unit that runs the service) and with an unknown result (120) |

A scenario of this batch **fails** when one click made the change more than
once or its arrivals carried more than one identity; when the second asking was
answered and the page still says the result is not known; when a result that is
not known is a toast, is drawn on the failure surface or says that nothing was
sent a second time; when the notice does not hold the controls it should while
nothing was read again; when a change that was made while its one-time result
reached nobody does not say what was made and what to do; when a service
action's outcome is not on the page with the service's line and the command,
is also a toast, or an unknown one stands on the failure surface. Since this
batch the lost backup of `domainbackups` expects what the page now does on that
address: the request and one second asking under one identity, and a notice
that says so. `dbconfig` also measures the surface of the two configuration
reload answers (failure for settings verified unchanged, attention for
settings that could not be established) and the label of the line under them.

## Scenarios of the sixth batch (corrections from the second native measurement)

These live in `scenarios-batch6.mjs`. They use the mock routes of the fifth
batch; a service action's answer may now name its own status (`status`, 502
when it does not), because a reload of a stopped service is answered 409.

| Name | States |
| --- | --- |
| `importpreview` | the archive preview with two mailboxes that have no password in the archive, with every mailbox having one, and an answer that is not a preview (130a-130c). Fails when a hash-shaped value is on the page or in an answer the page received |
| `importresult` | an import that ended with a part not imported (the summary, then the steps), a complete one, and a site that could not be created (131a-131d) |
| `reloadwording` | the four sentences of a reload that failed: not running, PostgreSQL re-read its files, PostgreSQL did not, and the plain one (132a-132d). The Services screens send Start, Stop and Restart only, so the answers are given to a Restart press: the scenario shows the sentences in the notice, not a Reload control |
| `certfailure` | a certificate request certbot did not fulfil: the authority could not be reached, a validation was refused, a limit was reached without a line of certbot's (133a-133c) |

Every record of this batch fails when the page scrolls sideways, when a text
is cut inside its box, when a placeholder is on screen, or when a value shaped
like a password hash is on screen.

## Scenarios of the seventh batch (corrections from the final native round)

These live in `scenarios-batch7.mjs`. They add no mock route: each answer of
this batch is given through the mock's own `override` of one address (the
update check, the domain creation, a successful service action with a note),
and the import's answers through the plan of the fifth batch.

| Name | States |
| --- | --- |
| `siterefused` | a site the web server refused, in the Add Domain dialog and on the import page, each with the removal confirmed and not confirmed (140a-140d). Fails when the sentence says more or less than its reason, when nginx's own line is not under it in the face of program output, or when it leaves with a toast |
| `importentries` | an import whose only missing entries are archive entries refused by their names: the summary and the steps (141a, 141b). Fails when the result reads as an unfinished domain or shows a step by its internal name |
| `stopnote` | a Stop that succeeded and left the unit marked as failed, with and without a line of the service's own (142a, 142b). Fails when it stands on the failure surface or is not announced as a status. Since 2026-10-09 also a Stop whose unit had not settled when the wait ended, and one whose unit could not be read (142c, 142d): fails when the note claims a mark that was not read, or offers a command that changes the unit |
| `updaterolledback` | the update card when the offered version was already tried here and rolled back, with a recorded cause and without one, and with no earlier attempt (143a-143c). Fails when Start is disabled, when the version is hidden, or when the notice is not above Start. Since 2026-10-09 it also fails when the sentence does not say its time as the end of that attempt, or puts it beside "started" |
| `importleftout` | (2026-10-09) an import that ended complete while its DNS was left to the owner's external provider and the archive held no forwarders: the result and the steps (144a, 144b). Fails when the result is drawn as partial, when such a step carries the mark of an imported or a failed step, or is read out as either. `importentries` checks the same two steps in a partial result, and that neither is in a list of the summary |

Every record of this batch fails when the page scrolls sideways, when a text
is cut inside its box, or when a placeholder is on screen.

## Scenarios of the twelfth batch (the waiting states, 2026-10-14)

These live in `scenarios-batch12.mjs`, with two mock routes in
`mock-batch12.mjs` (state under `state.b12`; asked before the routes of
`mock.mjs`, because the owner's explicit setup check is the same address as the
snapshot read). `run.mjs` adds a `laptop` viewport (1280×800) for them. Each
state is also copied to `BROWSER_INSPECT_SHOTS` (default: the run's out dir) as
`<state>-<lang>-<theme>-<width>.png`.

A state behind a 60 s bound (setup finishing, setup reconnecting, the component
operation lock) or behind the 30 s spreading cadence is reached with a
test-side clock control, not a product change: before the page loads,
`window.setTimeout` called with exactly that delay waits a shorter one
(`fastTimers`); the record names the shortening.

| Name | States |
| --- | --- |
| `w85setup` | the final setup step waiting for reverse DNS (lead and step), "Finishing setup" after a passing check (lead and step), and its unknown-result notice |
| `w85reconnect` | setup reconnecting after a lost operation read, and its notice |
| `w85components` | the Components page: the firewall banner refused with `AGENT_UNREACHABLE`, the readiness pause, the mail profile cards with typed codes and with an older Panel's text only; a component page's install dialog while the server is busy |
| `w85dashboard` | "Needs attention" naming the Agent; the System services and Mail stacks cards checking, known, could not check, not checked recently and held by a change |
| `w85overlay` | the component operation lock after a lost connection, and its notice |
| `w85update` | the panel update card while the server is busy |
| `w85spread` | a domain's DNS change spreading, and the automatic checks stopped after 60 of them |
| `w85ssl` | a certificate request running; the HSTS retirement dated by the time left the server states, with its clock 7 minutes behind |
| `w85sidebar` | the sidebar build id (the menu opened on a phone) |

Each record adds the number of spinners on screen, the visible buttons with
their disabled state, and whether the page scrolls sideways. The screenshots
are the inspection; these scenarios do not fail on a finding.

## Scenarios of the fourteenth batch (the alpha.86 candidate's smaller corrections, 2026-10-15)

These live in `scenarios-batch14.mjs` and need no mock routes of their own: the
audit log, the Store and the refused reads and actions are answered by
`mock.mjs` overrides, the fresh component scan by `mock-batch12.mjs`. Run them
with `laptop` and `phone`, both languages and both themes; each state is also
copied to `BROWSER_INSPECT_SHOTS` as `<state>-<lang>-<theme>-<width>.png`.

| Name | States |
| --- | --- |
| `c86components` | the Components page with the whole catalogue (27 ids) at the top and whole (the viewport made as tall as `<main>`), a search by a translated description, the install and uninstall dialogs, a component page whose record read is refused with `SERVICE_STATE_UNVERIFIED`, an action answered with `SERVICE_STATE_REFRESH_FAILED` (toast and banner, then the locked rows), and a stored record that cannot be verified on load (checking, checked) |
| `c86mail` | the mail profile cards: `component_not_installable` with a platform, `component_requires` with a role token and with a mixed list |
| `c86dashboard` | Recent activity (setup, mail, certificate, repeated sign-in, an unknown action, the `system` actor) and the stopped-service lines |
| `c86rdns` | the setup final step's reverse DNS sentence: a resolver named, resolvers disagreeing with and without a PTR, no PTR, an older Agent |
| `c86store` | the Store with the three `component_state_*` sentences |
| `c86lang` | `document.documentElement.lang` before and after a switch TR↔EN and back (printed to the console and kept in the record) |

## Scenario of the fifteenth batch (set17 D1, 2026-10-15)

`scenarios-batch15.mjs`, no mock routes of its own (`mode: 'down'`, `validity`,
`update` and an override of `/api/v1/panel/version`). Run it with `laptop` and
`phone`, both languages and both themes; it takes about 110 seconds of real
time, because the outage is not shortened. Each state is also copied to
`BROWSER_INSPECT_SHOTS` as `<state>-<lang>-<theme>-<width>.png`.

| Name | States |
| --- | --- |
| `d1restart` | an update this browser started (its stored record, 40 s old, inside the navigation lock) with access valid for 45 s; the Panel down for 90 s, about T+45 s to T+135 s, across the two-minute lease (photographed at 60 s and 88 s: the update's dialog, the licence gate's dialog if any, held pages, a connection banner, and the navigation lock: its dialog, its line, the application made inert, the dialog's T+); the Panel back on the new version ("verifying"; past the lease the lock ends here, set17b F1); the update completed and the page reloaded |
| `d1starting` | the same update; the Panel down for 25 s, then answering for 20 s with its management still starting (`mode: 'starting'`: management refused with 503 `PANEL_STARTING`, readiness "starting"; photographed at 10 s and 18 s with the requests refused and the readiness reads since the last state, and whether "The panel is starting" is shown); the Panel back on the new version ("verifying", the lock); the update completed and the page reloaded. About 65 seconds |

Each record adds the document language, English catalogue text on a Turkish
page (`englishLeaks`), raw action ids, codes and tokens (`rawTokens`), visible
toasts, the buttons with their disabled state (a button in a disabled fieldset
counts as disabled) and sideways scrolling of the page and of `<main>`. The
screenshots are the inspection; these scenarios do not fail on a finding.

## Scenarios of the sixteenth batch (second server as a full peer, part 1, 2026-10-16)

`scenarios-batch16.mjs`, with the setup record of an extension and
`POST /api/v1/setup/extend` answered by `mock-batch16.mjs` while `state.b16` is
set (status, guidance, draft, the completed base, a typed refusal of the
extension and a delay before its answer, the setup component catalogue and the
plan built from the draft). The owner's explicit check stays with
`mock-batch12.mjs`, the running extension's operation is an override. Run it
with `laptop` and `phone`, both languages and both themes (about a minute each);
each state is also copied to `BROWSER_INSPECT_SHOTS` as
`<state>-<lang>-<theme>-<width>.png`.

| Name | States |
| --- | --- |
| `x16extend` | the ready screen with "Extend this server's setup", a begin refused with `server_setup_busy`, the begin held 1.5 s, the extension wizard (purpose prefilled, "Customize selection" with installed components kept, access with a new mail host name, the review's what-changes / to-be-installed / kept blocks, opened and whole), "Stop extending" and the ready screen it returns to |
| `x16notice` | Settings → Server setup for a completed setup; the Dashboard notice and Settings while an extension is in draft and while its run is active; the setup page of that run |
| `x16mail` | the Components mail cards; the profile dialog on a prepared server (the setup route and its note), "Change" with the effects note, the request held 2.5 s (what is locked) then refused as busy, the admitted route into setup's access step and its review; on a server without a finished setup the direct route with the self-signed note, and "Change" there |
| `x16secondary` | the DNS-secondary box with the primary named and the exact record, the cards under it, where its button leads; the box with no primary name on a server whose setup has not finished |
| `x16check` | the setup final step after "Check requirements again": the typed reverse DNS sentence with its resolver and a check that was not read; the record keeps where the button and the answer's box were before and after (`where`) |

Each record adds the document language, English text on a Turkish page
(`englishLeaks`), raw ids and tokens (`rawTokens`), visible alerts, the
buttons, links and dialog fields with their disabled and busy state, and
sideways scrolling of the page, `<main>` and an open dialog. The screenshots
are the inspection; these scenarios do not fail on a finding.

## Scenarios of the seventeenth batch (the update's steps, 2026-10-16)

`scenarios-batch17.mjs`, no mock routes of its own: the status answer carries
the plan as `cmd/panel/system_update_plan.go` writes it (`update.plan`), with
`mode: 'down'`, `mode: 'starting'`, a dropped status read and an override of
`/api/v1/panel/version`. Run it with `laptop` and `phone`, both languages and
both themes (about 75 seconds each, the outage is not shortened); each state
is also copied to `BROWSER_INSPECT_SHOTS` as `<state>-<lang>-<theme>-<width>.png`.

| Name | States |
| --- | --- |
| `steps88` | an update this browser started (its stored record 10 s old, inside the navigation lock): the download with 42 % measured (`download`); the server check with its note on what the update waits for, another server change or the host package manager, at most a minute (`prepare`, a137); the Panel down for 25 s, the restart step time-based (`restart`); 9 s of `PANEL_STARTING` (`starting`); the new version answering, "verify the new version" (`confirm`); succeeded, "Updated to" with the build id before the page's own reload (`updated`) |
| `steps88card` | past the lock (record 170 s old): the update card with the steps (`card`); the status read dropped, the restart on the card (`card-restart`); the same page with `Date.now` moved 7 minutes ahead, the overdue wording under the restart step, whose bar and sentence are no longer drawn (`overdue`) |
| `steps88corner` | Domains during the restart: the compact corner notice with the restart step (`corner`) |
| `stuck137` | a137 lab: an update that stopped because the recovery tool could not confirm its preparation, recorded as the lab recorded it (request failed with that line, recovery record "failed" only): the window is a stop the owner closes, with the read-only `recovery runtime-status` command (`stuck`) |

Each record adds the running step and every bar (its kind: measured, time,
indeterminate; its fill), whether the restart sentence is shown, the dialog,
the card and the corner notice, alarming sentences found on the page (past the
window the overdue wording is expected there), warning marks, the navigation
lock and sideways scrolling.

## Scenarios of the nineteenth batch (ready bundles and the Components colours, 2026-10-17)

`scenarios-batch19.mjs`, with a small server answered by `mock-batch19.mjs`
while `state.b19` is set: its components, the ready bundles derived from them as
`cmd/panel/bundles.go` derives them, `POST /api/v1/service/install` and the
operation reads. An install the page asks for is a mock operation that runs for
1.5 s and then succeeds; a component listed in `hold` keeps running. Nothing is
installed anywhere. Run it with `desktop` and `phone`, Turkish, both themes
(about 20 seconds each); each state is also copied to `BROWSER_INSPECT_SHOTS` as
`<state>-<lang>-<theme>-<width>.png`.

| Name | States |
| --- | --- |
| `y19boston` | Components on a server with only its DNS engine installed: every category's strip offers its bundles (`components-boston`, the whole page) |
| `y19bostondns` | Components on a Boston-like PowerDNS secondary with Nginx installed and its DNS identity not ready: the email strip says the DNS line once; Nginx + PHP-FPM is offered and installs only PHP-FPM (`components-boston-dns`, the whole page) |
| `y19frankfurt` | webmail verified (one line with Repair, spam protection as the one add-on), MariaDB installed (phpMyAdmin offered), Nginx + PHP-FPM installed, the firewall active as one line and, as mock data, a stopped Fail2ban with its red dot (`components-frankfurt`, the whole page); the phpMyAdmin offer opened (`components-frankfurt-offer`) |
| `y19running` | the phpMyAdmin add-on installed through the page: Nginx's operation ends, PHP-FPM's keeps running, the strip and the operation say 2/3 (`components-bundle-running`) |
| `y19dashboard` | the Dashboard's Ready bundles card on the Frankfurt mock (`dashboard-bundles-card`) |

Each record adds the text of every strip, raw codes (`rawTokens`), English on
the Turkish page (`englishLeaks`), the filled buttons in `<main>`, the leaf
text drawn in Amber Ink, phone targets under 44 px and sideways scrolling. The
screenshots are the inspection; these scenarios do not fail on a finding.

## Scenarios of the twentieth batch (one bundle list on every server, 2026-10-17)

`scenarios-batch20.mjs`, with a small server answered by `mock-batch20.mjs`
while `state.b20` is set. It is the batch-19 mock made honest for alpha.95:
managed services carry `versions` only for the runtimes (PHP-FPM, Node.js);
every other component has `versions: []`, as the real scan reports. The bundles
are derived as `cmd/panel/bundles.go` and `cmd/panel/mail_profiles.go` derive
them: a mail bundle is installed once all its parts are ready, partial only when
a mail component is present (Nginx or PHP-FPM alone leave it available, with the
partly-present note), an add-on whose database is missing is `blocked` with
`component_requires` (phpMyAdmin needs MariaDB, phpPgAdmin needs PostgreSQL),
and a component bundle's missing components skip the installed ones. An install
the page asks for is a mock operation that runs for 1.5 s and then succeeds; a
component listed in `hold` keeps running. Nothing is installed anywhere. Run it
with `desktop` and `phone`, Turkish and English, both themes; each state is also
copied to `BROWSER_INSPECT_SHOTS` as `<state>-<lang>-<theme>-<width>.png`.

| Name | States |
| --- | --- |
| `y20boston` | Components on a Boston-like PowerDNS secondary (Nginx, Node.js, PostgreSQL, Fail2ban, certbot, firewall engine, cron installed; no PHP-FPM, MariaDB or mail): Email Install x3, Databases "PostgreSQL verified, MariaDB Install, phpPgAdmin Add, phpMyAdmin needs MariaDB", Web "Nginx + PHP-FPM Install", the Roundcube row without a leftovers offer, since Boston has no record of an unfinished Roundcube install or removal (`components-boston`, the whole page); the cleanup dialogue opened as Roundcube's own page opens it, `/services?cleanup=roundcube` (`components-boston-leftovers`); the PostgreSQL installed dialogue with Verify (`components-boston-installed-dialog`) |
| `y20bostondns` | the same server with its DNS identity not ready: the email strip says the DNS line once (`components-boston-dns`) |
| `y20frankfurt` | everything installed and verified: Core Mail included, Webmail and Spam-Protected Mail verified, both databases with their admin tool, Nginx + PHP-FPM, firewall active (`components-frankfurt`); the Webmail chip's dialogue with Repair (`components-frankfurt-webmail-dialog`) |
| `y20running` | phpPgAdmin added on the Boston mock: the install plan (`components-bundle-plan`), then step 2 of 2 while every other chip is disabled (`components-bundle-running`; the operation dialogue stands over the strip) |
| `y20dashboard-boston` | the Dashboard: Ready bundles card "1 installed and verified, 6 can be installed", the attention-none sentence (`dashboard-boston`) |
| `y20dashboard-frankfurt` | the Dashboard: "8 installed and verified"; `/api/v1/domains` is empty and `/api/v1/dns/infrastructure-zones` answers one zone, so the Domains tile shows 1 (`dashboard-frankfurt`) |

Since alpha.101 (owner decision of 2026-10-22, D-034 amendment) the mocks of
batches 19 and 20 carry the new registry: a database bundle is the database
with its browser tool and the web server and PHP-FPM the tool runs on
("PostgreSQL + phpPgAdmin", "MariaDB + phpMyAdmin"); the add-on bundles are
gone, a database bundle's web server is "not needed" where Apache serves, and
an installed component bundle with a stopped part has no action of its own.
The states read accordingly: on Boston both database bundles say Install, and
PostgreSQL + phpPgAdmin's plan keeps PostgreSQL and Nginx and installs PHP-FPM
and phpPgAdmin (`components-boston-bundle-plan`, in place of the installed
PostgreSQL dialogue); `y20running` installs that bundle (step 2 of 2 is
phpPgAdmin); `y20frankfurt` also opens both database bundles' installed
dialogues, each part with its row's state and version and Close only
(`components-frankfurt-db-postgresql-dialog`, `components-frankfurt-db-mariadb-dialog`);
the new `y20stopped` stops MariaDB on Frankfurt (`b20.stopped`) and opens
MariaDB + phpMyAdmin's dialogue with MariaDB "Stopped" and the Rescan sentence
(`components-frankfurt-stopped`, `components-frankfurt-stopped-dialog`). The
Dashboard reads "None installed yet · 6 can be installed" on Boston and "6
installed and verified" on Frankfurt. `sample-package-versions.mjs` now has
Debian 13 samples for phpMyAdmin (shaped as a Debian "really" version) and
phpPgAdmin; they are sample strings, not Frankfurt's own.

Each record adds the text and chip state of every strip (`strips`, `chipStates`),
chips drawn past the right edge (`chipsOutside`), product names broken across
two lines (`brokenWords`), the versions shown under rows (`rowVersions`), raw
codes, English on the Turkish page, the filled buttons in `<main>`, leaf text in
Amber Ink and in the failure colour, phone targets under 44 px, sideways
scrolling, and on the Dashboard the card text and the Domains tile. The
screenshots are the inspection; these scenarios do not fail on a finding.

## Scenarios of the twenty-first batch (the stored update check, 2026-10-17)

`scenarios-batch21.mjs`, with a small server answered by `mock-batch21.mjs`
while `state.b21` is set: `GET/PUT /api/v1/panel/update/discovery` in the exact
shape `decodePanelUpdateDiscovery` reads (the stored result, the owner's switch,
the ages measured on the server's clock, `previous_attempt`), `/panel/version`
for the running build (v0.1.0-alpha.95), `/panel/update/check` and the
readiness read. The release it "finds" (v0.1.0-alpha.96, a made-up commit and
SHA-256) is never downloaded or verified; nothing is started. Run it with
`desktop` and `phone`, Turkish and English, both themes (about 40 seconds
each); each state is also copied to `BROWSER_INSPECT_SHOTS` as
`<state>-<lang>-<theme>-<width>.png`.

| Name | States |
| --- | --- |
| `y21current` | Settings, CelikPanel updates: the stored result "current" (automatic, 2 hours ago), the switch on (`settings-current`) |
| `y21available` | the card with an update found and the server ready: one status line, "Before you update", the readiness box, one filled button, collapsed Technical details (`settings-available`); the sidebar link (`settings-available-sidebar`, the menu opened on a phone) |
| `y21stopped` | the same with an earlier attempt that stopped before changing anything: one neutral notice (`settings-stopped`) |
| `y21failed` | a failed automatic check with no release found: the calm line and the next check time on the card (`settings-failed`); the Dashboard and the sidebar say nothing (`dashboard-failed`, `dashboard-failed-sidebar`) |
| `y21off` | automatic checks switched off: the card says so, the switch is off (`settings-off`) |
| `y21dashboard` | the Dashboard's quiet row at the top (`dashboard-available`, `-top`, the sidebar on a phone), then after "Remind me later": the row gone, the sidebar link kept (`dashboard-later-top`, `dashboard-later-sidebar`) |

Each record adds the main text, raw keys (`rawKeys`), English on the Turkish
page (`englishLeaks`), the filled buttons, the text and surfaces drawn in
amber, the failure colour and green (`amberUsed`, `redUsed`, `greenUsed`),
phone targets under 44 px, sideways scrolling, the switch, the sidebar link and
the Dashboard row with their places. The screenshots are the inspection; these
scenarios do not fail on a finding.

## Scenarios of the twenty-second batch (the installed package versions, 2026-10-21)

`scenarios-batch22.mjs`, with a small server answered by `mock-batch22.mjs`
while `state.b22` is set: it is the batch-20 server asked through its own state
key, with the package versions of alpha.97 (`package_version`,
`package_version_short`, `package_versions_differ`, `package_versions`,
`package_version_kept`, `package_version_read_at`) added by
`sample-package-versions.mjs` (batches 19 and 20 use the same helper). **Every
version string is sample data, not measured**: Debian 13 strings for the
Frankfurt-shaped server, Ubuntu 24.04 strings for the Boston-shaped one. A
component the sample does not know (tools such as phpMyAdmin and Roundcube, cron,
Rspamd) carries no field, which the interface reads as unknown. Run it with
`desktop` and `phone`, Turkish and English, both themes (about 40 seconds each);
each state is also copied to `BROWSER_INSPECT_SHOTS` as
`<state>-<lang>-<theme>-<width>.png`.

| Name | States |
| --- | --- |
| `y22boston` | Components on the Boston-shaped server: the version column, the upstream part in mono (`components-boston`, the whole page) |
| `y22frankfurt` | the Frankfurt-shaped server with SpamAssassin installed ("several versions") and Postfix's reading kept from an earlier scan (`components-frankfurt`) |
| `y22none` | both servers with no package version known: no column, no dash, nothing (`components-boston-none`, `components-frankfurt-none`) |
| `y22component` | one component's page, whose header says the installed version once under the name and status line on every page, generic and specialised: Nginx, MariaDB (the full version with its epoch), SpamAssassin (two packages, two versions), BIND (an earlier reading) and phpMyAdmin (a tool without a version: no line) (`component-nginx`, `-mariadb`, `-spamassassin`, `-bind-kept`, `-phpmyadmin-unknown`) |

Each record adds the version cells (`rowVersions`: the text shown, the full
version, the tooltip, whether it is drawn in mono and its colour), the number of
column cells and how many are visible, the header's version line (`detailVersion`), raw
keys, English on the Turkish page, amber, failure and green text, text past the
right edge and sideways scrolling. The screenshots are the inspection; these
scenarios do not fail on a finding.

## Scenarios of the twenty-third batch (the menu layout, 2026-10-22)

`scenarios-batch23.mjs`, with no mock of its own: the audit
(`/api/v1/security/audit`, in the closed shape `SecurityAuditCard` reads), the
system SQLite list (`/api/v1/system-databases`) and the three roles
(`/api/v1/auth/me` as administrator, reseller and customer) are constants set
through the mock's overrides; the firewall comes from `mock-batch3.mjs`
(`state.b3`), the components, Fail2ban's stored record included, from
`mock-batch20.mjs` (a Boston-shaped scan, whose status strings are the scan's
real dialect "active (running)" and "inactive (dead)"), the Settings update card
from `mock-batch21.mjs`. Nothing is installed, changed or contacted; every
value is sample data. Run it with `desktop` and `phone`, Turkish and English,
both themes (about 2 minutes each); each state is also copied to
`BROWSER_INSPECT_SHOTS` as `<state>-<lang>-<theme>-<width>.png`.

| Name | States |
| --- | --- |
| `y23sidebar` | the rail as administrator (on `/security`, so the active item shows), reseller and customer; on a phone the drawer opened with the Menu button (`sidebar-admin`, `sidebar-reseller`, `sidebar-customer`; on a wide screen also the whole page, `sidebar-<role>-page`) |
| `y23security` | `/security` with the healthy firewall and Fail2ban "active (running)" (`security`); Fail2ban "inactive (dead)" (`security-f2b-stopped`); the firewall off and Fail2ban not installed, so the box shows its warning (`security-off`); `/security#firewall` at the window's own size, to see where the page lands (`security-hash`) |
| `y23maintenance` | `/maintenance`: four system SQLite files, two of them not present (`maintenance`) |
| `y23dns` | `/dns-infrastructure`: the DNS infrastructure content that moved from Settings (`dns-infrastructure`) |
| `y23account` | `/account` as administrator, reseller (two-factor off) and customer (two-factor on) (`account-admin`, `account-reseller`, `account-customer`) |
| `y23settings` | `/settings` as administrator and its four sections: Panel address and HTTPS, License, CelikPanel updates, Server setup (`settings`, `settings-license`, `settings-updates`, `settings-setup`) |
| `y23menu` | the personal menu open, administrator and customer: My account first, the language switcher on a phone, Sign out (`menu-admin`, `menu-customer`); then focus moved to the page, which closes it (`menu-admin-after-focus-left`, `menu-customer-after-focus-left`; aria-controls is recorded before opening and after closing) |
| `y23redirects` | an old address opened cold: `/settings?section=account`, `?section=security`, `?section=dns`, `?section=system-databases` as administrator, `/settings` as customer, `/settings?section=updates` as reseller (`redirect-account`, `redirect-security`, `redirect-dns`, `redirect-system-databases`, `redirect-customer-settings`, `redirect-reseller-settings`); each record carries the final `location` (path, search, hash, `historyLength`) beside `baselineHistoryLength` of a page opened without a redirect, so a redirect that added a history entry shows |
| `y23components` | Components with the healthy firewall as one calm line, whose Settings link must be `/security#firewall` (`components-firewall-line`); the link pressed (`components-firewall-line-followed`); the firewall off, whose box stays on Components (`components-firewall-off`) |

Each record adds the headings, the rail (its group headings and every link with
its address, the current one marked), the personal menu's items, raw keys
(`rawKeys`), English on the Turkish page (`englishLeaks`: known phrases;
`englishLines`: lines with common English words, a heuristic), the filled
buttons, the text and surfaces drawn in amber, the failure colour and green
(`amberUsed`, `redUsed`, `greenUsed`), phone targets under 44 px (rail, top bar,
personal menu and page), sideways scrolling, elements past the right edge, the
firewall line's link, Fail2ban's state and the Security page's sections. The
screenshots are the inspection; these scenarios do not fail on a finding.

## Scenarios of the twenty-fourth batch (one's own email, 2026-10-22)

`scenarios-batch24.mjs`, with no mock of its own: the signed-in identity
(`/api/v1/auth/me`, an administrator or an additional user), the answer to the
email change (`PUT /api/v1/auth/email`: held open, a coded refusal, a cut
connection, or a success) and the panel certificate's contact refusal
(`POST /api/v1/panel/certificate`) are constants set through the mock's
overrides. Nothing is installed, changed or contacted; every value is sample
data. Run it with `desktop` and `phone`, Turkish and English, both themes
(about half a minute each); each state is also copied to
`BROWSER_INSPECT_SHOTS` as `<state>-<lang>-<theme>-<width>.png`.

| Name | States |
| --- | --- |
| `y24account` | `/account` as administrator, the whole page with the three cards (`account`); the email dialog empty, filled, and saving with the answer held open (`dialog-empty`, `dialog-filled`, `dialog-saving`) |
| `y24refusals` | the dialog after a wrong password, an address another account uses, an address the panel cannot use (`refusal-wrong_password`, `refusal-taken`, `refusal-invalid`) |
| `y24unknown` | the dialog when the connection is cut on the first send and on the one asking again: the result is not known (`unknown`) |
| `y24success` | the card after a change: the toast and the new address read again (`success`) |
| `y24guidance` | Settings → Panel address and HTTPS after the contact refusal: the banner and its button on the card (`certificate-refusal`); the button followed to `/account#email` (`certificate-refusal-followed`) |
| `y24member` | an additional user's personal menu with "Change email" beside "Change password" (`member-menu`) and its dialog (`member-dialog`) |

Each record adds raw keys, English on the Turkish page, where the email card is
and whether it is in view, the dialog (its text, `aria-busy`, focus), which
refusal code it shows, whether it says it is saving or that the result is not
known, the certificate card's refusal, the personal menu's items, the toasts,
phone targets under 44 px in the dialog, the card, the menu and the banner, and
sideways scrolling. The screenshots are the inspection; these scenarios do not
fail on a finding.

## Scenarios of the twenty-fifth batch (removal dialog, first visit, Server setup, 2026-10-22)

`scenarios-batch25.mjs`, with no mock of its own: the answer of
`GET /api/v1/service/removal-impact` is a constant set through the mock's
overrides (held open, a refusal, or a sample answer shaped as the Panel's), and
the server is batch 20's Frankfurt-shaped catalogue. Nothing is installed,
removed or contacted; every value is sample data. Run it with `desktop` and
`phone`, Turkish and English, both themes; each state is also copied to
`BROWSER_INSPECT_SHOTS` as `<state>-<lang>-<theme>-<width>.png`.

| Name | States |
| --- | --- |
| `y25firstvisit` | `/services` in a fresh browser: the installed view (`components-first-visit`); with a remembered "catalog" (`components-stored-catalog`) |
| `y25removal` | the removal dialog for Nginx, PostgreSQL, Postfix, certbot and the firewall engine (`removal-nginx`, `removal-postgresql`, `removal-postfix`, `removal-certbot`, `removal-nftables`); Nginx while the read is held open (`removal-nginx-checking`) and when it is refused (`removal-nginx-unknown`) |
| `y25setup` | `/server-setup` (`server-setup-page`), the rail with Server setup under Components (`server-setup-sidebar`, the drawer on a phone), `/settings?section=setup` replaced by `/server-setup` (`settings-section-setup-redirect`), Settings with three sections (`settings-three-sections`), the Dashboard's purpose card and its link (`dashboard-purpose-card`) |

Each record adds raw keys, English on the Turkish page, the view the Components
page opened in, the dialog's state, lines, removed and kept sentences, command,
scrolling and buttons (colour and border), the rail's links, Settings' tabs, the
links to `/server-setup`, phone targets under 44 px and sideways scrolling. The
screenshots are the inspection; these scenarios do not fail on a finding.

## Scenarios of the twenty-sixth batch (the update screen, 2026-10-23)

`scenarios-batch26.mjs`, with a small server answered by `mock-batch26.mjs`
while `state.b26` is set: the stored update check
(`GET /api/v1/panel/update/discovery`), the check made when the update screen
opens (`GET /api/v1/panel/update/discovery/refresh`, answered after a set delay
and then with a newer stored result), the running build (v0.1.0-alpha.100), the
readiness read and one stopped update request's status. The releases it "finds"
(v0.1.0-alpha.101 and v0.1.0-alpha.102, made-up commits and SHA-256) are never
downloaded or verified; nothing is started. Run it with `desktop` and `phone`,
Turkish and English, both themes (about 20 seconds each); each state is also
copied to `BROWSER_INSPECT_SHOTS` as `<state>-<lang>-<theme>-<width>.png`.

| Name | States |
| --- | --- |
| `y26stale` | Frankfurt's case: the stored result names alpha.101, checked 13 hours ago. Opening the screen checks again: the waiting line with the known offer kept and marked, Start held (`settings-rechecking`), then alpha.102 offered (`settings-newest`) and the sidebar link following it (`settings-newest-sidebar`, the menu opened on a phone) |
| `y26stopped` | Boston's case: the update to alpha.102 stopped unchanged on a busy package manager and its notice is still open (seeded as this browser's stored outcome). The card shows the offer, the earlier attempt with its cause, "still busy", and at the top that Start waits for the notice to be closed (`settings-stopped-busy`); after the package manager is free and the card's quiet re-read ran: "has finished" (`settings-stopped-free`) |

Each record adds the status line (tone and text), whether the offer is marked as
being checked again, the Start button (text, disabled), the earlier attempt and
its cause, the package-manager line, the corner notice or dialog, the sidebar
link, raw keys, English on the Turkish page, phone targets under 44 px and
sideways scrolling. The screenshots are the inspection; these scenarios do not
fail on a finding.

## Scenarios of the twenty-seventh batch (removals and PHP tool versions, 2026-10-23)

`scenarios-batch27.mjs` answers through the mock's overrides only (no new mock
file): a Frankfurt-shaped component list (PHP-FPM 8.6, 8.5 and 8.4; phpPgAdmin
bound to a PHP version that is gone), `GET /api/v1/service/php-tools`, the
removal reads with the package manager's simulation, a version removal that
moves the tools first and one whose move fails, and a tool move held open or put
back. SAMPLE data shaped as the Panel answers, not measured; nothing is
installed, removed or contacted. Run it with `desktop` and `phone`, Turkish and
English, both themes (about 40 seconds each); each state is also copied to
`BROWSER_INSPECT_SHOTS` as `<state>-<lang>-<theme>-<width>.png`.

| Name | States |
| --- | --- |
| `y27versions` | the versions list saying who uses each version (`versions-usage`); removing PHP 8.4 when the package manager would also take phpMyAdmin, phpPgAdmin and the distribution's PHP packages and the tools run on it (`version-removal-frankfurt`, Remove not offered); only tools on it (`version-removal-move`), the move running (`version-removal-moving`) and failing for Roundcube (`version-removal-move-failed`); the read held open (`version-removal-checking`) |
| `y27removal` | the Components page with phpPgAdmin "Not ready" (`components-not-ready`); removing MariaDB when the package manager would also take phpMyAdmin (`removal-collateral`) |
| `y27tool` | phpPgAdmin's Manage window: the PHP version card (`tool-php-version`), a move running (`tool-php-version-moving`) and a move put back (`tool-php-version-restored`) |
| `y27review` | The review corrections: tools moved, then the removal refused (`review-moved-then-refused`); the installed versions not read (`review-versions-unknown`); the package manager busy, no move offered (`review-check-busy`); a tool lacking extension packages on the row (`review-row-extensions`) and the card (`review-tool-extensions`); a failed move's cause in the reader's language (`review-tool-cause`) |

Each record adds raw keys, English on the Turkish page, the usage lines, the row
states and not-ready lines, the dialog's simulation lines, move choice and
failure note, its last buttons, the tool card's text, phone targets under 44 px
and sideways scrolling. The screenshots are the inspection; these scenarios do
not fail on a finding.

## Scenarios of the thirtieth batch (versions, use and security, 2026-10-24)

`scenarios-batch30.mjs` draws the new cards and dialogs of the v0.1.0-alpha.107
candidate (D-038) from overrides only: the operating system's updates card and
its drop-in question (`y30security`), restarts and reboot with the restart
question (`y30restarts`), the operating-system card after a Debian 13 to 14
upgrade (`y30os`), the Node.js drawer's newer patch and the move question
(`y30node`), the PHP-FPM page's repository card with an expiring key and apt's
warning (`y30php`), and Roundcube's update card and question (`y30webmail`).
SAMPLE data shaped as the Panel answers; nothing is installed, moved or
contacted. Each state is also copied to `BROWSER_INSPECT_SHOTS` as
`<state>-<lang>-<theme>-<width>.png`. The screenshots are the inspection; these
scenarios do not fail on a finding.

`scenarios-batch31.mjs` draws the v0.1.0-alpha.108 candidate (D-038 amendment:
two lanes, PostgreSQL majors side by side) from overrides only: the PHP-FPM page
on the default lane and the vendor lane dialog (`y31lane`), an enabled repository
with its missing steps and the Complete dialog (`y31complete`), the versions
drawer's locked versions and tested marks (`y31locked`), the security updates
card's direct action (`y31security`), the PostgreSQL clusters card (`y31pg`) and
the Components rows with the webmail Update button and the collapsed sidebar
(`y31rows`). Same conventions as batch 30.

`scenarios-batch32.mjs` draws the v0.1.0-alpha.109 candidate from overrides only:
phpMyAdmin's install dialog on Ubuntu with the grouped confirmation (packages a
vendor repository replaces, the additional packages under their reasons;
`y32confirm`) and the Roundcube row and Manage card after Frankfurt's failed and
rolled-back update; Open webmail is held back until webmail has its own address (`y32webmail`). Same conventions as batch 30.

`scenarios-batch33.mjs` draws the v0.1.0-alpha.110 candidate from overrides only:
Roundcube's Manage page with the Webmail address card without an address (the
suggestion), a check with no record yet (the record and the zone hosted here), a
ready check and its set-up confirmation, and an enabled, proved address with its
removal confirmation (`y33address`). Since alpha.135 it also draws "Add…"
beside "Copy" on a pair's backup DNS server: the check, the confirmation, the
steps, the end, the wait and its bound, each refusal, an unknown result and an
optional AAAA record, with example names only (`y33dnsadd`); since alpha.139
also a busy main server, the pause before the one automatic re-ask and the end
after it. Same conventions as batch 30.

`scenarios-batch34.mjs` draws alpha.134's "Database rights by exact name" block
on the MariaDB page from overrides only: nothing to do, being rewritten, waiting
for a verified panel update, a registered server whose account is refused with
narrowed rights and rights left as they are (Details open), a server that is not
MariaDB, and the one home notification about rights left as they are
(`y34grants`). Same conventions as batch 30.

`scenarios-batch36.mjs` draws the alpha.135 screens its integration touched,
from overrides only: Maintenance → What deletions left with held mail and
backups, mail left in place and a list cut at the Agent's limit
(`y36holding`); a domain's mailboxes while the sending limits are applied, for
an administrator and a customer, recording any quota the browser broke over two
lines and any "·" set against the next word (`y36mail`); and a domain deleted
with its databases as the administrator, the question and the finished window
with the database deletion's own lines (`y36deleted`). Same conventions as
batch 30.

## Scenarios of the thirty-seventh batch (the public website's screens, 2026-11-19)

`sitescreens` takes the product screens the public website shows (`site/`,
published under `download-portal/assets/shots/`): Domains, one domain's
Overview and Databases (and the Dashboard) of batch 20's sample "everything
installed" server, with six example domains, five example databases of
example owners, a connected domain with a valid certificate, complete mail
authentication and today's backup, and the version of the build being
photographed. A desktop run takes them at 1280×800 CSS pixels at twice the
density; a phone run at 390×844, also at twice the density. They are written
beside the record as PNG into `BROWSER_INSPECT_SITE` (default
`<out>/site`) as `product-<page>-<locale>-<theme>.png`. Every name, address
and number is sample data (since 2026-11-28 names under our own domain such
as magaza.celikpanel.net, ajans.celikpanel.net and blog.celikpanel.net, which
the harness never resolves or opens; 192.0.2.10). For the site (domain,
domains, databases) each desktop shot is cropped to its top 2560×1360 and
saved as `<page>-<locale>-<theme>-2x.webp`, that crop halved (Pillow,
Lanczos) to 1280×680 as `<page>-<locale>-<theme>.webp`, and each phone shot
saved as is (780×1688) as `<page>-<locale>-<theme>-phone.webp`, all lossy
WebP with Pillow at quality 82 (1x), 76 (2x) and 80 (phone), which keeps
every file under the 120 KiB that `go test ./site` allows; look at every
one, then run `go test ./site`. The site's pictures were last retaken on
2026-11-28, from the alpha.150 release content, with these names.

`scenarios-batch39.mjs` draws alpha.138's Programs section from overrides
only: a program site as the administrator and as a customer (the row with
Programs after Site, the Programs section, the Site section that is left, the
Overview's tiles; `y39programs`), an AI app site with its own card only
(`y39service`), a Node.js site without Programs (`y39node`), a domain that
holds both a program and an app (`y39mixed`), a PHP site holding a created
program with its right closed (`y39held`), the same with every right open and
no AI card (`y39created`), where the section's "?" opens the guide
(`y39guide`, the Programs heading's place in the drawer), the four styles'
names with a style stored under its earlier id (`y39styles`), and a PHP site's
Site section and Programs section with both create parts, a customer whose plan has no
program or app right (no Programs in the row) and the alpha.132–137 address
`?section=site&part=programs` (`y39php`). Each state records the row, whether
it wraps or scrolls and its spare width. The mock does not answer a site's
hosting settings, applications or redirects, so those cards say they could not
be read; that is the mock, not the screen. Same conventions as batch 30.

`scenarios-batch41.mjs` draws alpha.139's wording of the setup review's
zone-wide rule from overrides only: the plan review's blocker when another DNS
zone hosted on this server lies inside the main domain's zone or around it
(`y41overlapplan`, opened at the Summary from the wizard's own session
checkpoint) and the main server's run waiting at the peer join for the same
cause (`y41overlapwait`). The mock has no join state, so the join card above
the sentence shows its generic text; that is the mock, not the screen. Same
conventions as batch 30.

`scenarios-batch42.mjs` takes the screens of the public website's home page
(`sitehome`): a domain's Overview, the application catalogue, mailboxes, a
running mail copy, a site's backups and Security, desktop and phone, each cut
to its own card, with version numbers hidden before the picture is taken. The PNG files go to
`BROWSER_INSPECT_SITE`; `site/tools/shots.py` makes the site's WebP files from
them. Some Security cards further down are not answered by the mock and say so;
they are outside the cut.
