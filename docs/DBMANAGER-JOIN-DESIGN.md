# CelikDBManager in place of the two PHP database tools — design

*Design record · written 2026-12-06, revised the same day after two independent reviews · decision D-050 in [DECISIONS.md](DECISIONS.md)*

> **This is a plan, not a statement of shipped capability.** Nothing described here is in a
> CelikPanel release. No date is promised: the build follows in the small releases of §I, each
> after its own reviews and lab, and the first of them waits for a signed release of the other
> program that delivers what §I S0 lists. Where this document says "the door does", read "the
> door is to do".

**The owner's decision** (5 December 2026): "iki PHP veritabanı aracının yerine CelikDBManager'ı
koy" ("put CelikDBManager in place of the two PHP database tools") and, asked whether inside the
first beta or right after it, "betanın içine koy" ("put it inside the beta").

CelikDBManager ("the tool" below) is the owner's separate Go program in its own repository: one
static program that browses and changes MariaDB and PostgreSQL databases. It has a "panel way"
built for this use: two sockets handed over by systemd, a control API on one of them, and a
binding header that names a sign-in on each request. This document designs how CelikPanel
carries it, opens it and ends it, and how phpMyAdmin and phpPgAdmin stop being offered.

Facts about CelikPanel are cited as `path:line` on `origin/main` at `8a6daa22e` (lines of
`docs/DECISIONS.md` as on this branch). Facts about the tool are cited as `celikdbmanager/path:line`
on its branch `core/first-program` at `2803a2e` (2026-12-06).

**Revision of 2026-12-06.** Two independent reviews found a cross-subscription risk in one shared
origin, an enter rule browsers would refuse, a request-header rule that removed a header the tool
needs, a user choice not tied to the database's subscription, ends the panel would not see,
socket-activation behaviour described wrongly, and leftovers after an automatic return. The
planner's decisions on them changed the fixed points where they differ: the door now serves the
tool's screens itself and proxies only the tool's API; every window carries its own key. Each
changed choice keeps the old one under "Rejected" with the reason.

Contents: A threat model · B the door · C opening, control calls and ends · D units · E delivery ·
F turning it on and the PHP tools' end · G screens and words · H rights, schema, records ·
I slices and proof · J the owner's decisions · K doubts · L where the tool's code differs from its
notes · M what is not established · N constitution and resilience contract.

---

## A. Threat model

What is protected: each customer's databases from every other account; the panel's sign-in, its
secrets and its own pages from anything served on the tool's origin; the server from a tool
instance that misbehaves. The tool is panel automation (D-022): nothing hosted depends on it.

**The shared origin is the risk to design against.** Every subscription's tool answers on the same
origin, `https://<host>:1925`. A browser keeps one cookie jar, one cache, one service-worker
registry and one same-origin policy for it. If any content on that origin could come from an
instance, or if a request were chosen by the cookie alone, one subscription's window could act on
another subscription's database in the same browser (an administrator or reseller supporting
several customers). The design therefore (B.3, B.9):

- serves every page, script and style of the tool **from the door**, from files of the pinned
  release verified at build; an instance is never asked for anything but its JSON API, and every
  proxied answer is forced to JSON, `nosniff`, `no-store`, with no redirect;
- refuses service-worker fetches, as the present door does (`cmd/panel/dbtool_gate.go:543–548`);
- gives **every window its own key**, made by the door at enter, held by the screens in memory
  only and sent on every API request; the door chooses the tools session by cookie **and** key, so
  a window can never act with another window's binding;
- requires the screens to clear `window.name` at start, and keeps `Cross-Origin-Opener-Policy:
  same-origin` on every answer, so a script in one window has no way to obtain a reference to
  another window of the same origin and read its key.

| Who is not trusted | What it could try | What stands in the way (choice) |
|---|---|---|
| A customer, against another customer's databases | Open a database or user that is not theirs; reach another subscription's instance | A pass is minted only under the database's own domain route after the domain's ownership, scope and the `databases` right are checked (`cmd/panel/database_tools_handlers.go:93–96`, `cmd/panel/domain_backup_handlers.go:62–92`, `cmd/panel/rights_model.go:30`). One function (C.1) proves in one query that the user is granted on exactly this database and that database, user and domain are of the same subscription and database server; it runs at the pass and again at enter, and the browser names a user only by an id that function checks. One instance per subscription with its own uid (§D). The database server's grants are the last wall, and for MariaDB the only wall between the user's own databases: the window reaches what the user is granted (C.2). |
| A compromised tool instance | Place script on the tool's origin, read panel secrets or other instances, set cookies, loosen the policy | An instance serves no page or script: the door serves those, and forces every proxied answer to `application/json` with `nosniff` and `no-store`, refuses any other type and any redirect, and drops `Set-Cookie` (B.5). A dynamic uid per instance, never in the panel's group; the sandbox profile generated from the uploaded programs' family (§D.2); no capabilities. It holds only its own subscription's sign-ins. What it can still do: misuse that subscription's open sign-ins and reach loopback services (D.3, stated plainly). |
| Hostile content on 1925 (a rendering flaw in the tool fed by stored data), against the panel on the same host | Same-site requests to the panel's port with the browser's cookies (cookies ignore ports) | The panel's defences today, unchanged: the sign-in proof header on the panel's own port (`cmd/panel/signin_proof.go:77`, `cmd/panel/middleware.go:173–184`); cross-site refusal of `/api/` by fetch metadata (`cmd/panel/signin_cookies.go:342`, `cmd/panel/middleware.go:149`); the Origin check for changes (`cmd/panel/security.go:94–153`); COOP (`cmd/panel/security.go:67`); HttpOnly session cookies (`cmd/panel/signin_cookies.go:39–40`, `:196`, `:211`); on 1925 itself `connect-src 'self'`. These are the defences the 1924 door relies on (`docs/TENANT-ISOLATION.md:820–867`). |
| The same content, against another subscription's window in the same browser | Use another window's binding | The per-window key (B.9), `window.name` cleared, COOP, no service worker, no instance-served script, `no-store` on every API answer. |
| An administrator's browser opening a customer's database | Content of the customer's database acting in the administrator's browser | The above; the administrator opens as the database's own user, never with the engine administrator's credentials (fixed point 5), so the window holds no more power than the customer's own. |
| Any local account on the server | Connect to an instance's sockets, list instances | Socket files mode 0600 owned by the panel's account, directory 0711 (§D.1); the tool checks every connection's peer uid with `SO_PEERCRED` against the panel's account (`celikdbmanager/internal/app/panelway_linux.go:489–509`). The lab proves it as a site's account and from inside a sandboxed site program (§I). |
| A stale binding | Use, or keep in memory, a sign-in after its window ended | The binding never reaches the browser. Every end goes through one place and queues the tool's end call; a door timer sweeps every 1925 window every 30 s, re-checks its panel session and re-runs the target function (C.5); the record is made before the registration, and a registration whose result is unknown is followed by an end call (C.3). C.5 gives the longest time a password can stay in an instance's memory in each failure case. |
| A replayed pass | Redeem a pass twice, or in another browser | Unchanged: 32 random bytes, kept hashed, single use, 60 s, bound to the panel session, user, tool and host, spent before anything else is decided, redeemed only with the cookie of the session it was made for (`cmd/panel/dbtool_gate.go:82`, `:186–225`, `:732–753`). New: it travels in a POST body, never in an address. |
| A copy of the browser's cookies used from the person's own address | A signed-in database window without a password | The same accepted limit as the 1924 door today (`docs/TENANT-ISOLATION.md:841–843`); on 1925 it also needs a window key, which never leaves the window's memory. |
| The tool at a version this panel does not carry | Other control shapes, other screens | The agent compares the program file with the checksum built into it from the verified archive (E.4); the door's screens come from the same pinned release; `/v1/about` is asked at enter before the registration (C.3). |

**Rejected:** the tool owning the whole origin and serving its own screens (one instance could then
place script that reaches other subscriptions' windows: a cached file, a service worker, a window
left open); passing the engine administrator's credentials (every administrator window would be a
superuser window); serving the tool on the panel's own origin under a path (hostile content in a
database would share the panel's origin).

---

## B. The door for the tool

### B.1 Listener

A second door beside the PHP door, built the way of `cmd/panel/dbtool_listener.go:117–200`:

- `panellisten.DBManagerPort = 1925` next to `DBToolsPort = 1924`
  (`internal/panellisten/panellisten.go:33`), refused as a panel port
  (`internal/panellisten/panellisten.go:215`, `cmd/panel/hosting_handlers.go:148`) and as an
  uploaded program's port.
- **Bound only while the tool is installed** (a change from 1924, which binds on every HTTPS
  panel). A Node.js site or program already recorded on 1925 keeps it, as for 1924
  (`cmd/panel/dbtool_listener.go:179–196`); the door then stays closed with `DBM_PORT_SITE` and
  the site is never stopped.
- TLS with the panel's own certificate; no plain HTTP. When the panel itself is not on HTTPS the
  door does not start (`DBM_NOT_HTTPS`, the present words at `cmd/panel/dbtool_pass.go:39`).
- A panic in the door is caught and the panel runs on (`cmd/panel/dbtool_listener.go:117–122`).
- The door answers only after the panel's start has stopped every instance (C.6).

### B.2 What is shared with the PHP door, and what differs

Shared (reused, not copied): the pass and its mint (`cmd/panel/dbtool_pass.go:69–143`), the per
panel-session limits (`cmd/panel/dbtool_gate.go:85–93`), full admission on every request through
`admitSessionCookie` (`cmd/panel/dbtool_gate.go:822–848`, `:923–1059`;
`cmd/panel/middleware.go:92–121`, `:135`, `:259–287`), the client-address binding
(`cmd/panel/dbtool_gate.go:389–407`, `:951–960`), host-name checks (`:360–384`, `:491–499`), the
ended causes and their records (`cmd/panel/dbtool_ended.go:48–51`), the activity admission
(`cmd/panel/dbtool_activity.go:188–213`), and the three places that end a panel session's tools
sessions (`cmd/panel/auth_handlers.go:158`, `cmd/panel/account_handlers.go:686`, `:767`).

Admission path: every 1925 request is admitted under the fixed path `/dbtool/celikdbmanager/`, as
the present door admits under `"/dbtool/" + tool + "/"` (`cmd/panel/dbtool_gate.go:1019–1022`), so
no path of the tool ever reaches the path-dependent gates (`cmd/panel/middleware.go:419`, `:428`,
`:448`). The name `celikdbmanager` is **not** added to `dbToolNames`
(`cmd/panel/dbtool_gate.go:101–104`): 1924 must never route it (`:571–572`, `:643–654`). The 1925
door keeps its own state type beside `dbToolsState`, with the same end point.

| Present door (1924) | New door (1925) | Why |
|---|---|---|
| Cookie `__Host-celikpanel_dbtool` (`cmd/panel/dbtool_gate.go:77`), one tools session | Cookie `__Host-celikpanel_dbm`, same attributes (`:783–785`), naming the browser's set of windows | Distinct names keep 1924 and 1925 apart; the set allows several databases per browser (B.9). |
| Pass in the address `?t=` (`cmd/panel/dbtool_pass.go:140`) | Pass in a POST body | Fixed point 2. |
| The tool's pages come from the PHP server | The door serves the screens from the pinned release (E.2) | §A. |
| Upstream `127.0.0.1:8306` with a key file (`cmd/panel/dbtool_upstream_key.go:101`, `:116`) | A Unix socket per subscription | No shared TCP port; socket owner and peer check replace the key. |
| Cookie jar (`cmd/panel/dbtool_jar.go:350–409`), activity script injected (`cmd/panel/dbtool_activity.go:61–100`) | Neither | The tool sets no cookie; its screens call the door's activity route. |
| `X-Forwarded-*` added (`cmd/panel/dbtool_proxy.go:72–87`) | Request headers by allowlist (B.4) | Fixed point 3. |
| Fetch rule `dbToolsFetchAllowed` (`cmd/panel/dbtool_gate.go:606–621`) | Its own rules per route (B.3) | The present rule refuses a same-site POST (`:614–615`), which the enter is. |

### B.3 Routes

```
POST /.celikpanel/enter
    Content-Type: application/x-www-form-urlencoded; body t=<pass>
    Origin: absent, "null", or exactly https://<host>:<panel port>; any other value refused
    Sec-Fetch-Site: same-site or absent; Sec-Fetch-Mode: navigate; Sec-Fetch-Dest: document
    -> the pass is taken (spent) first; full admission; target re-checked (C.1); window record
       made (state "registering"); /v1/about; /v1/register; record re-checked (C.3);
       303 Location: /#k=<window key>; the cookie set or kept; Clear-Site-Data: "cache"
POST /.celikpanel/activity
    from the screens after the person's input; Sec-Fetch-Site same-origin; window key header
    -> admitted as use; the window's clock touched; the door then reports presence to the
       instance on its own connection (C.4); 204
GET|HEAD /.celikpanel/ping            the card's reachability check (dbtool_gate.go:691-715)
GET /.celikpanel/ended?c=<code>       the door's page for that code (B.10)
any other /.celikpanel/...            the door's 404 page
/api/v1/...                           window key required; admitted (use only when the door
                                      says so); proxied to the window's instance (B.4, B.5)
/api/v1/presence                      refused: presence goes only through the door's route
GET|HEAD anything else                a screen file from the pinned release, or the screens'
                                      index.html for an unknown path; no instance is asked
```

**Enter.** Browsers send `Origin: null` on this POST: the panel's pages carry
`Referrer-Policy: no-referrer` (`cmd/panel/security.go:62`), and for a non-CORS, non-GET request
that policy makes the serialized origin `null` (the Fetch standard; the tool's own comment says the
same, `celikdbmanager/internal/core/httpapi/server.go:833–837`). Accepting `null` or no Origin
costs nothing: a forged enter can only spend a pass the attacker cannot obtain, and a pass is
redeemed only by the browser whose panel cookie matches the pass's session
(`cmd/panel/dbtool_gate.go:748–753`), so an attacker cannot make a victim redeem the attacker's own
pass either. The navigation metadata confirms a top-level form navigation. **Rejected:** requiring
the panel's Origin (every Open would be refused); a referrer policy for the form page alone (more
parts for nothing gained).

**Fallback when the window could not be opened.** The card shows one button, "Open the database
tool", whose second click submits the same POST form with `target="_blank"`; the pass never goes
into an address. **Rejected:** the present link with the pass (`web/src/lib/dbToolsOpen.ts`,
`cmd/panel/dbtool_pass.go:140`).

### B.4 The request on its way to an instance: allowlist

Only these headers pass, each for a reason:

| Header | Why it passes |
|---|---|
| `Host` | the tool holds a request naming a live sign-in to its registered host and port (`celikdbmanager/internal/core/httpapi/panelway.go:136–159`) |
| `Origin` | the tool checks it on every changing request (`server.go:826–857`) |
| `Content-Type`, `Content-Length` | the tool requires JSON for changes; the body's length |
| `Accept`, `Accept-Language` | the screens send JSON `Accept`; texts follow the language |
| `Sec-Fetch-Site`, `Sec-Fetch-Mode`, `Sec-Fetch-Dest` | the tool checks `Sec-Fetch-Site` on changes |
| `X-CDM-Request` | only when its value is exactly `1`; the tool refuses a change without it (`server.go:849–851`); the screens send it on every non-GET request (`celikdbmanager/web/src/lib/api.ts:166–175`) |
| `If-None-Match`, `If-Modified-Since` | conditional reads |

Everything else is dropped, including `Cookie`, `Authorization`, `Forwarded`, every
`X-Forwarded-*`, every `X-CelikPanel-*`, the window key header, `X-CDM-Key`, and every spelling of
`X-CDM-Binding` (case ignored, `_` read as `-`). Then the door adds exactly one
`X-CDM-Binding: <43 base64url characters>` (`celikdbmanager/internal/core/httpapi/panelway.go:42`,
`:59–66`) and `Accept-Encoding: identity`.

Go's reverse proxy adds `X-Forwarded-For` by itself when the director leaves the header absent. The
door uses the proxy's `Rewrite` hook, which starts from an outgoing request with no forwarding
headers and never adds one, and builds the outgoing header from the allowlist alone. A test holds
that no `X-Forwarded-*`, `Forwarded`, cookie or browser copy of the binding reaches the instance.
Upgrade requests (websockets) are refused.

### B.5 The answer from an instance

- Allowed only under `/api/v1/` and only `application/json` (with `charset=utf-8` at most); any
  other type is refused with the door's own JSON error, and the screens show the door's page.
- No redirect passes: a 3xx answer is refused the same way.
- Headers kept: `Content-Type`, `Content-Length`, `ETag`, `Vary`, `Content-Language`,
  `Retry-After`, `Allow`, `Date`. Everything else is dropped, `Set-Cookie` and `Content-Encoding`
  included.
- The door writes `X-Content-Type-Options: nosniff`, `Cache-Control: no-store` (overwriting any
  value) and the policy headers of B.7.

### B.6 Limits

Request body at most 1 MiB plus 64 KiB headroom, the tool's own bound for signed-in routes
(`celikdbmanager/internal/core/httpapi/server.go:24–30`); header read 10 s; one total deadline per
proxied request of 300 s (long queries); at most 8 requests in flight per window; the present
limits of passes and of tools sessions per panel session stay (`cmd/panel/dbtool_gate.go:85–93`).

### B.7 Policy headers

On the screens and on every proxied answer, the door's constant, the tool's own text
(`celikdbmanager/internal/core/httpapi/server.go:190–191`):

```
Content-Security-Policy: default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:;
  connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'
X-Content-Type-Options: nosniff
Referrer-Policy: no-referrer
Cross-Origin-Opener-Policy: same-origin
Cross-Origin-Resource-Policy: same-origin
X-Frame-Options: DENY
Strict-Transport-Security: <the panel's own value, cmd/panel/security.go:81>
```

The door's own pages keep the present door's own policy (`cmd/panel/dbtool_gate.go:530–538`).
Since every byte of script on 1925 is the door's or the pinned release's, the policy covers content
the panel owns; no policy-equality test against the tool is needed. **Rejected:** passing the
instance's headers (it would trust the instance).

### B.8 The panel's own policy

The panel's `form-action 'self'` (`cmd/panel/security.go:48–56`) gains exactly
`https://<host>:1925`, the origin the Open form posts to; `connect-src` gains the same origin for
the ping, as it gained 1924's (`cmd/panel/security.go:21`, `:54`).

### B.9 Window keys, and several databases per browser

At enter the door makes a window key (32 random bytes, kept hashed), puts it in the 303's fragment
(`/#k=<key>`; a fragment never reaches a server or a log), and the screens move it into memory,
remove it from the address and send it as `X-CDM-Window` on every `/api/v1/` and activity request.
The door checks it against the browser's window set; the tool never sees it.

**Choice: several databases per browser, up to the existing limit of tools sessions per panel
session (5, `cmd/panel/dbtool_gate.go:88`).** The cookie names the browser's set; the key chooses
the window, its subscription, database, user and binding. Opening the same database as the same
user again replaces that window: the old window's next request gets the door's "this window was
replaced" answer and page. A sixth Open ends that panel session's oldest window, which then says
so. This is simple once each window has its own key: the cookie no longer chooses a binding, so
nothing about one window decides another. The 1924 door keeps one tool at a time.

A window that is reloaded loses its key (memory only), and its next request gets the door's "open
the database again from the panel" page. **Rejected:** keeping the key in `sessionStorage` (it
would survive a reload, but the planner chose memory only); one database per browser at a time
(the reason for it was the cookie choosing the binding, which the key removes).

### B.10 The door's pages

The screens navigate to `/.celikpanel/ended?c=<code>` when an API answer carries a door code; the
door renders the page for the code (it never echoes text from the address). The page
(`cmd/panel/dbtool_gate.go:1309–1352`) says what happened, who acts and the next step, with a link
back to the panel's Databases page (`:1322`). Words in §G.4.

---

## C. Opening, control calls and ends

### C.1 The target function

One function, `dbManagerTarget(caller, domainID, databaseID, userID)`, answers in one query, and
only when every condition holds:

```sql
SELECT d.id, d.name, u.id, u.username, u.password, ds.id, ds.type, ds.port
  FROM databases_v2 d
  JOIN domains dm               ON dm.id = d.domain_id
  JOIN database_user_grants g   ON g.database_id = d.id
  JOIN database_users u         ON u.id = g.user_id
  JOIN database_servers ds      ON ds.id = d.server_id
 WHERE d.id = :database AND d.domain_id = :domain
   AND d.subscription_id = dm.subscription_id
   AND u.subscription_id = d.subscription_id
   AND u.server_id = d.server_id
   AND (:user = 0 OR u.id = :user)
   AND <ds is this server's local default engine of its type>
 ORDER BY g.id LIMIT 1
```

The caller's rights on the domain are checked first by the route (H). `:user = 0` picks the main
user (the first grant by id, as today, `cmd/panel/database_tools_handlers.go:177–185`); a named user
comes only as an id from that database's grant list. If the chosen user has no stored password the
answer says so and Open is closed with the fix (G.3); the function never silently picks another
user. It runs when the pass is made and again at enter, in the door's sweep (C.5), and on every
screen-document navigation and activity report. Tests: a crafted grant row across subscriptions or
database servers is refused, for the main user and a named user. Today the user's query has no such
condition (`cmd/panel/database_tools_handlers.go:177–185`) and the schema allows a grant between
any user and database (`internal/db/migrations/001_full_schema.sql:228–257`).

Only databases on this server's own local engine of each type are opened; anything else gets a
stated reason beside a closed Open.

### C.2 The registration, from our side

```json
{
  "binding":       "<32 bytes from crypto/rand, base64url without padding: 43 characters>",
  "panel_session": "<base64url(HMAC-SHA256(K, \"cdm/panel_session\\0\" || token_hash))>",
  "account":       "<base64url(HMAC-SHA256(K, \"cdm/account\\0\" || decimal user id))>",
  "origin":        "https://<host>:1925",
  "return_link":   "https://<host>:<panel port>/databases",
  "language":      "en" | "tr",
  "idle":          <seconds, C.4>,
  "life":          <seconds, C.4>,
  "driver":        "postgresql" | "mariadb",
  "name":          "<database name>",
  "values":        { per engine, below },
  "secrets":       { "password": "<the user's stored password>" },
  "databases":     [ "<database name>" ]
}
```

- `panel_session` and `account` are keyed with `K`, 32 random bytes made at each panel start and
  kept only in memory, so neither is the panel's session lookup key (the SHA-256 of the token,
  `cmd/panel/dbtool_gate.go:180–183`, `cmd/panel/dbtool_jar.go:391`) and both mean nothing after a
  restart, when every instance is stopped anyway. They feed the tool's caps
  (`celikdbmanager/internal/core/panel/panel.go:40–42`). Ends go per binding only (C.5).
- **PostgreSQL** values, the driver's form keys, over loopback with the cluster's port, as the
  panel's own import connects (`cmd/agent/database_import_pgconn.go:79–110`):

  ```json
  { "via": "network", "host": "127.0.0.1", "port": "<cluster port>", "tls": "off",
    "user": "<database user>", "database": "<database name>" }
  ```

- **MariaDB** values, exactly the form's keys `via`, `socket`, `user` (the form has `via`, `host`,
  `port`, `socket`, `user`, `password`, `tls` and no database key,
  `celikdbmanager/internal/engine/mariadb/driver.go:124–147`; a key outside the form is refused,
  `celikdbmanager/internal/core/work/form.go:70–74`). The panel makes its users at `localhost`
  (`cmd/agent/database_access_users.go:234`), which a socket connection matches:

  ```json
  { "via": "socket", "socket": "/run/mysqld/mysqld.sock", "user": "<database user>" }
  ```

- **What the registration can and cannot limit.** `databases` is for display only
  (`celikdbmanager/internal/core/panel/panel.go:156–157`). For MariaDB the window reaches every
  database the user is granted; a user the customer shares across several of their databases
  reaches all of them, as it would in any client. For PostgreSQL the connection names one
  database, and the engine's CONNECT privilege decides any other. The user's own grants are the
  wall; the registration is not.
- `secrets.password` is decrypted only for this call (`cmd/panel/database_tools_handlers.go:474`)
  and cleared after it; never sent to a browser, a log or an audit record.

### C.3 The order of one Open

1. Panel page, click: an empty named window (a random name per Open) is opened in the click and
   its way back cut (`web/src/lib/dbToolsOpen.ts:7`).
2. The page asks for a pass under the database's route with an optional user id (H). The panel
   checks rights and runs the target function, asks the agent `DBManager.Prepare(sub)` (D.4), and
   mints the pass. No instance is started here.
3. The page posts `t=<pass>` to `https://<host>:1925/.celikpanel/enter` into the named window.
4. The door spends the pass, admits, re-runs the target function, and **makes the window record
   first** (state "registering", holding the binding), then asks `/v1/about` (version) and sends
   `/v1/register`, each under one total deadline of 15 s (connect, write, read).
5. After the answer it re-checks the record. If the record ended meanwhile, or the answer is a
   timeout, a reset or unreadable (the result is unknown), it queues `/v1/end` for that binding;
   so no registration can outlive its record. On success it answers 303 with the window key.

### C.4 One clock: the door's

The door owns the idle clock. The screens report activity only to `/.celikpanel/activity`; the door
admits it, touches the window, and then reports presence to the instance itself on its own
connection (`POST /api/v1/presence` with the binding and the headers the tool requires). The
browser's own calls to the tool's presence route are refused (B.3).

- Window idle = min(the panel's idle setting, 14 280 s); the panel offers up to 480 minutes
  (`cmd/panel/panel_sessions.go:75`) and the tool at most 4 h
  (`celikdbmanager/internal/core/panel/check.go:36–46`). When the panel's setting is longer, the
  card says once: "The database tool closes after 4 hours without use."
- Registered `idle` = window idle + 120 s, so the tool's clock is a backstop that never fires
  before the door's.
- `life` = min(24 h, the panel session's remaining life). The tool refuses a life shorter than its
  idle or than 120 s (`check.go:36–46`): registered `idle` = min(idle, life), and when the remaining
  life is under 120 s nothing is sent; the door's page says the panel sign-in is about to end.

### C.5 Ends

**The sweep that sees 1925.** A door timer every 30 s walks every 1925 window (not the jars: the
present sweep walks jars, `cmd/panel/dbtool_jar.go:375–409`, and runs only when a 1924 request or a
pass triggers it, `cmd/panel/dbtool_gate.go:898`, `cmd/panel/dbtool_pass.go:117`). For each window
it reads the panel session row by its hash, as `dbtool_jar.go:391` does, and ends the window when
the row is gone, expired or idle, when the window's own idle or life is past, or when the target
function no longer answers (ownership, grant, right, suspension, password). Each end queues
`POST /v1/end {"binding"}` for that subscription's control socket, sent outside the lock by one
worker, retried three times over a minute.

**Immediate ends**, each calling one function `p.dbManager.endWhere(filter, cause)`:

| Change | Where the code changes |
|---|---|
| Sign-out, Log in as, Return | `cmd/panel/auth_handlers.go:158`, `cmd/panel/account_handlers.go:686`, `:767` (beside the present calls) |
| Panel sessions revoked, account password changed or recovered, two-step sign-in changed | the session-deleting writers in `cmd/panel/panel_sessions.go`, `cmd/panel/account_recovery_handlers.go`, `cmd/panel/totp_handlers.go` |
| Subscription suspended or removed | `cmd/panel/suspension_handlers.go:333` (the action), then the agent's `Stop` |
| Subscription or domain transferred | `cmd/panel/transfer_handlers.go:95` |
| A right or plan changed (D-042) | `cmd/panel/rights_handlers.go`, `cmd/panel/rights_admin_handlers.go`, `cmd/panel/plan_handlers.go`, `cmd/panel/plan_assignment.go` |
| Grant removed | `cmd/panel/database_grant_forms.go`, `cmd/panel/database_access_users.go` |
| Database user's password changed | `cmd/panel/database_user_password_handlers.go` |
| Database or user deleted, database moved | `cmd/panel/domain_database_handlers.go`, `cmd/panel/database_v2_handlers.go` |
| The tool turned off | the agent stops every instance (D.5) |
| Idle, life, other sign-in, refused address, window replaced | the door's own checks |

The sweep covers any writer this list misses within 30 s.

**How long a password can stay in an instance's memory after its window ended:**

| Case | At most |
|---|---|
| Normal: the end call is answered | the call's time (seconds) |
| The end call fails three times (instance hung) | the registered idle from the window's last presence: ≤ 4 h; never past `life` (≤ 24 h) |
| Registration result unknown | as the two rows above (an end call is always queued) |
| The panel stops or crashes | until the panel's next start stops every instance; if it does not start again, the registered idle |
| The agent cannot stop instances at the panel's start | the registered idle; the door stays closed (`DBM_STOP_FAILED`) |
| The instance is killed (memory, crash) | gone with the process |
| Automatic return to a release before the tool | until the return stops every unit (D.8), before the old panel starts |

### C.6 The panel's start

The panel cannot learn which instances run by connecting (a connection starts one). At start it
asks the agent `DBManager.StopInstances`, which stops every `celikpanel-dbmanager@*.service` and
leaves the sockets listening (no `PartOf=`, §D.1); the door binds only after that returns.
Bindings of the old process vanish with the instances' memory. If the call fails, the door stays
closed with `DBM_STOP_FAILED`, administrator, Services. **Rejected:** `/v1/end-all` on each control
socket (starts every instance).

### C.7 Failures as D-024 states

Verified failure, unmet prerequisite or unknown result; who acts; the next action
(`docs/OPERATION-GUIDANCE.md:37–152`). Reading a state never repeats an action.

| Code | Kind | Detected by | Who acts → next action |
|---|---|---|---|
| `DBM_OFF` | prerequisite | not installed | administrator → turn it on (F) |
| `DBM_NO_BPF` | prerequisite | systemd's BPF framework not enforced (D.3) | administrator → the reason on Components; the tool is not installed here |
| `DBM_NOT_HTTPS` | prerequisite | panel without TLS | administrator → set `CELIKPANEL_TLS=1` and restart the panel (present words) |
| `DBM_PORT_IN_USE` / `DBM_PORT_SITE` | verified | 1925 taken by another program / recorded for a site | administrator → free it / move the site; the door retries by itself |
| `DBM_NO_PASSWORD` | prerequisite | target function: no stored password | the person → enter the user's current password (G.3) |
| `DBM_PROGRAM_CHANGED` | verified | program checksum differs from the one built into the agent | administrator → Services steps; Open closed |
| `DBM_SCREENS_CHANGED` | verified | a screen file differs from its pinned hash (E.2) | administrator → Services steps; Open closed |
| `DBM_UNITS_CHANGED` | verified | a sealed file changed, or effective settings break the tool (D.6) | administrator → keep theirs (accepted, Open works) or put back |
| `DBM_STATIC_ACCOUNT_CONFLICT` | verified | a static account with the instance's name exists | administrator → Services steps |
| `DBM_DID_NOT_START` | verified | deadline or reset, and the agent reads the units failed (`start-limit-hit`, `exit-code`, `timeout`) | administrator → Services shows the result and last log line; Prepare resets on the next Open |
| `DBM_START_UNKNOWN` | unknown | deadline or reset, unit state unreadable | anyone → try again; the panel resets the tool first |
| `DBM_VERSION_DIFFERS` | verified | `/v1/about` product or version differ from the pin | administrator → Services steps |
| `DBM_PANEL_TOOL_DISAGREE` | verified | `422 invalid_field` or `409 binding_in_use` (`control.go:76–109`) | administrator → Services names the field |
| `DBM_CONTROL_REFUSED` | verified | the control socket refuses the panel | administrator → Services steps |
| `DBM_CAP_REACHED` | verified | `409 cap_reached` | the person → sign out of the panel in other browsers, or wait |
| `DBM_PASSWORD_REFUSED` | verified | the tool's registration code (S0) | the person → enter the current password, or set a new one |
| `DBM_NO_PASSWORD_CHECK` | unknown | the pinned tool does not check at registration | nobody now; the tool's own screen shows a refused sign-in |
| `DBM_PRIVILEGED_USER` | verified | the tool's code (S0) | the person → open as the database's own user |
| `DBM_TOO_MANY_CONNECTIONS` | verified | the tool's code (S0) | the person → stop another program on this database, or wait |
| `DBM_ENGINE_DOWN` | verified | the agent reads the engine unit stopped | administrator → start it on Services |
| `DBM_RESTARTED` | verified | the door holds a live window and the instance says the binding names no sign-in (S0 code), or the unit's last result is a kill | the person → open again; every window of that subscription says so |
| `DBM_STOP_FAILED` | verified | `StopInstances` failed at the panel's start | administrator → Services; the door stays closed |
| `DBM_SUSPENDED` | prerequisite | the subscription is suspended | reseller or administrator → unsuspend |
| `DBM_LIFE_TOO_SHORT` | prerequisite | the panel sign-in ends in under two minutes | the person → sign in to the panel again |
| `DBM_INTERNAL` | unknown | `500 internal` or a malformed answer | anyone → try again; Services keeps the log line |

The present door reasons stay for every admission refusal (the address change among them).

---

## D. Units

The repository writes no socket units today: the agent writes service units for uploaded programs
(`cmd/agent/runtime_apps.go:402`). The agent learns to write template socket and service units,
seal them, read their effective settings and start and stop template instances.

### D.1 Choice: templates, one set per server

Three template units and a slice, written when the tool is turned on, removed when it is turned
off; instances are named by the subscription's id (`%i`), which the agent validates as a positive
integer naming an existing subscription before any `systemctl` call. No `[Install]`: nothing starts
at boot. **Rejected:** files per subscription (more files and seals for nothing).

```ini
# /etc/systemd/system/celikpanel-dbmanager-http@.socket
[Unit]
Description=CelikPanel database tool, web socket of subscription %i

[Socket]
ListenStream=/run/celikpanel-dbmanager/%i-http.sock
FileDescriptorName=http
Service=celikpanel-dbmanager@%i.service
SocketUser=celikpanel
SocketGroup=celikpanel
SocketMode=0600
DirectoryMode=0711
RemoveOnStop=yes
Accept=no
```

```ini
# /etc/systemd/system/celikpanel-dbmanager-control@.socket
[Unit]
Description=CelikPanel database tool, control socket of subscription %i

[Socket]
ListenStream=/run/celikpanel-dbmanager/%i-control.sock
FileDescriptorName=control
Service=celikpanel-dbmanager@%i.service
SocketUser=celikpanel
SocketGroup=celikpanel
SocketMode=0600
DirectoryMode=0711
RemoveOnStop=yes
Accept=no
```

```ini
# /etc/systemd/system/celikpanel-dbmanager@.service
[Unit]
Description=CelikPanel database tool of subscription %i
Requires=celikpanel-dbmanager-http@%i.socket celikpanel-dbmanager-control@%i.socket
After=celikpanel-dbmanager-http@%i.socket celikpanel-dbmanager-control@%i.socket
StartLimitIntervalSec=60
StartLimitBurst=5

[Service]
Type=exec
ExecStart=/opt/celikpanel/bin/celikdbmanager -panel -panel-user celikpanel
Sockets=celikpanel-dbmanager-http@%i.socket celikpanel-dbmanager-control@%i.socket
Restart=no
DynamicUser=yes
User=celikpanel-dbm-%i
Environment=GOMEMLIMIT=<pin memory_max_mib × 0.8>MiB GOMAXPROCS=1
# --- generated: internal/sitesandbox, kind dbmanager, for this host's systemd (D.2) ---
<the rendered directive lines>
```

```ini
# /etc/systemd/system/celikpanel-dbmanager.slice
[Unit]
Description=CelikPanel database tool instances

[Slice]
MemoryMax=25%
TasksMax=1024
```

- No `PartOf=` on the sockets: stopping the service leaves its sockets listening (C.6); stopping a
  socket stops the service through the service's `Requires=`. A real stop names all three (D.4).
- `DirectoryMode=0711`: the panel connects by path and needs only search permission; other
  accounts cannot list the subscription ids.
- Two socket units, each with its own `FileDescriptorName=`, which is how the tool tells `http`
  from `control` (`celikdbmanager/internal/app/panelway.go:47–48`,
  `celikdbmanager/internal/app/panelway_linux.go:212–233`, `:284–303`).
- `SocketUser=celikpanel`, mode 0600, rather than a group: the group `celikpanel`
  (`install.sh:2640–2643`) is also the agent's (`deploy/systemd/celikpanel-agent.service:39–44`),
  and a new group would be one more thing to keep empty. The tool's peer check stands behind it.
- `DynamicUser=yes` with `User=celikpanel-dbm-%i`: a different uid per instance, never in a group
  of the panel. The hyphen keeps the name apart from the panel's site and database-user names
  (underscores, `cmd/panel/pg_peer_names.go:18–39`) and from the PHP tools' accounts
  (`cmd/agent/php_tool_pool.go:60–84`). Subscription ids are never reused. **Rejected:** accounts
  made by the agent (state to make and remove per subscription).
- Never `PrivateUsers=`: the tool refuses it (`panelway_linux.go:172–193`).

### D.2 The sandbox is generated from the uploaded programs' family

`internal/sitesandbox` gains a kind `dbmanager` (beside `program`,
`internal/sitesandbox/sitesandbox.go:40–60`), and the agent renders the service's sandbox block with
`Directives(profile, caps)` (`internal/sitesandbox/directives.go:120–280`), one source for both. A
render test compares this kind's lines with `program`'s, and fails on any difference not named
here. No sandbox line carries `%i`, so the renderer's refusal of specifier characters
(`directives.go:312–322`) needs no change: `User=` and the sockets are written by the template
writer, outside the render.

What the profile **turns off** compared with `program`, and why:

| Turned off | Why |
|---|---|
| `TemporaryFileSystem=<hosting base>:ro` and `BindPaths=` of an app folder (`directives.go:195–196`) | the tool has no folder of its own; the whole hosting base is hidden instead (below) |
| `SocketBindAllow=` of a program port | it listens on nothing of its own: only `SocketBindDeny=any` remains |
| `ExecPaths=<app folder> /usr/lib …` (`directives.go:252–253`) | a static program: `ExecPaths=/opt/celikpanel/bin/celikdbmanager` only |
| `AF_NETLINK` in `RestrictAddressFamilies=` (`directives.go:185`) | not needed; on a server with MariaDB and no PostgreSQL also `AF_INET AF_INET6` (D.3) |

What it **adds**: `InaccessiblePaths=` of the family (`directives.go:18–30`: `/run/celikpanel`,
`/run/php`, `/run/php-fpm`, `/etc/celikpanel`, `/var/lib/celikpanel`, `/var/lib/celikpanel-agent`,
`/var/lib/celikpanel-agent-private`, `/var/log/celikpanel`, `/root`, `/opt/celikpanel/toolchains`,
`/var/spool/postfix`) plus `/var/backups/celikpanel`, the hosting base and `/run/dbus` (the system
bus shows every unit's command line, `directives.go:32–41`); `IPAddressDeny=any` with
`IPAddressAllow=localhost`; `ProcSubset=pid`.

What it **keeps** from the family (`directives.go:134–280`): `NoNewPrivileges`, `ProtectSystem=strict`,
`ProtectHome`, `PrivateTmp`, `PrivateDevices`, the `Protect*` set, `ProtectProc=invisible`,
`PrivateIPC`, `RestrictSUIDSGID`, `RestrictRealtime`, `RestrictNamespaces`, `LockPersonality`,
`RemoveIPC`, empty capability sets, `SystemCallArchitectures=native`, `@system-service` minus the
deny list (`directives.go:64`), **`SystemCallErrorNumber=EPERM`** (`:184`; without it a filtered call
kills the process), `UMask`, `IPAddressDeny=` of the metadata addresses (`:51–58`),
`LogRateLimit*` (`:199–200`), `MemoryMax=`, `MemorySwapMax=0`, **`CPUQuota=100%`** with
`GOMAXPROCS=1` in the unit (so Go never sizes its threads for every core and stays under
`TasksMax=64`), `TasksMax=64`, `LimitNOFILE`, `LimitCORE=0`, `MemoryDenyWriteExecute`,
`NoExecPaths=/`, and on systemd 257 `PrivatePIDs=yes` and `ProtectControlGroups=strict`, otherwise
`ProtectControlGroups=yes` (`:256–265`, minimums `:85–95`). If the lab shows the tool's handed-socket
check fails under `PrivatePIDs=` (`panelway_linux.go:284–290`), the profile leaves `PrivatePIDs=`
out on 257 too: `ProtectProc=invisible` and the per-instance uid already hide other processes.

`MemoryMax=` is the pin's `memory_max_mib` (E.3), the figure the pinned release proves under such a
unit. **Rejected:** 256 MiB "in mind": the tool's own comment measures 466–628 MiB of heap at its
peak with eight large answers (`celikdbmanager/internal/core/httpapi/server.go:155–176`); a limit
below the real peak kills every sign-in of the subscription. Until a release proves a figure, no
CelikPanel release offers the tool (§I S3 waits).

### D.3 What the network rules still allow

- `IPAddressAllow=localhost` with `AF_INET`/`AF_INET6` lets an instance reach every service on the
  server's loopback addresses: an unauthenticated shared Redis or Memcached, uploaded programs'
  local ports, the panel's own port (which still requires a sign-in). Sites reach these today too;
  the pending reach table (R4a) is to close it for sites. Until then this is an accepted, stated
  gap on servers with PostgreSQL. When R4a lands, the slice `celikpanel-dbmanager.slice` gets the
  same cgroup rule, allowing only the cluster ports.
- On a server with MariaDB and no PostgreSQL the profile allows `AF_UNIX` only, so no IP is
  reachable at all.
- `IPAddress*` and `SocketBind*` are enforced only with systemd's BPF framework; the renderer leaves
  them out where it is not enforced (`directives.go:271–273`), and an instance would then reach the
  network. **Choice:** the tool is not installed on such a server (`DBM_NO_BPF`), and the
  Components entry and Services say why. Ubuntu 24.04 and Debian 13 enforce it.
- **Rejected:** `PrivateNetwork=yes` (PostgreSQL would then need its Unix socket with password
  authentication, a change to the owner's `pg_hba` configuration, D-022).

### D.4 Socket activation as it behaves, and Prepare

- A connection to a listening activation socket succeeds at once, queued by the kernel, whether or
  not the service ever starts. The start shows up as the wait for an answer, not as a refused
  connect. The panel therefore uses one total deadline per control call (15 s: connect, write,
  read) and, on a deadline, a reset or an unreadable answer, asks the agent for the three units'
  `ActiveState`, `SubState` and `Result`.
- With `Restart=no`, an instance that exits at start leaves the connection queued; systemd starts
  it again, and after five failures in 60 s the service hits its start limit and the sockets enter
  `failed` (result `service-start-limit-hit`), closing their listeners. A later start is refused
  until `reset-failed` or the interval passes.
- An instance that exits by itself (idle, crash, memory kill) is not a stop job; its sockets stay
  and the next connection starts it again with an empty registry (`DBM_RESTARTED` for windows
  that still exist).

`DBManager.Prepare(sub)`, run once per Open (bounded by clicks, never by polling):

1. validate `sub` (positive integer, existing, not suspended);
2. compare the program's checksum with the one built into the agent (E.4) and the templates'
   seals and effective settings (D.6);
3. `systemctl reset-failed` on the three units of `sub`;
4. `systemctl start` its two sockets (idempotent);
5. answer a typed state.

So "try again" is true: the next Open resets a failed start limit. A real stop is
`systemctl stop celikpanel-dbmanager-http@<sub>.socket celikpanel-dbmanager-control@<sub>.socket
celikpanel-dbmanager@<sub>.service`; `RemoveOnStop=yes` removes the socket files.

### D.5 Agent calls and their locks

```
DBManager.Install        {}                -> templates, slice, seals; daemon-reload       server-wide lease
DBManager.Remove         {}                -> every instance stopped, files removed         server-wide lease
DBManager.Prepare        {subscription}    -> typed state (D.4)                             lock per subscription
DBManager.Stop           {subscription}    -> real stop (D.4)                               lock per subscription
DBManager.StopInstances  {}                -> every service stopped, sockets kept           its own lock
DBManager.State          {subscription?}   -> units, seals, effective settings, results     read only
```

Only `Install` and `Remove` are steps of the catalogue operation under the server-wide service
mutation lease (`cmd/agent/dbtools_rpc.go:56–76`, `cmd/agent/service_mutation_rpc.go:2275–2283`):
they write `/etc/systemd/system` and change the firewall. `Prepare`, `Stop` and `StopInstances`
change only transient unit state, as starting a site's program does: under their own lock (per
subscription where they name one), with typed outcomes and no ledger entry, so a customer's Open
never waits for, or blocks, an administrator's install or the update
(`cmd/panel/dbtool_firewall.go:59–69` records what holding the lease costs). `State` only reads.

**An instance started and not used is stopped.** The door asks `/v1/about` at enter, immediately
before the registration, so the version question does not start instances for passes never
redeemed. If the registration then does not happen, or the tool cannot yet exit when idle, the
door asks the agent to `Stop` a subscription five minutes after its last control call or window
end, whichever is later.

### D.6 Seals, drop-ins and owner changes (D-022, D-031)

- **What is sealed:** the four files the agent writes (three templates and the slice), each by the
  SHA-256 of its exact content, written through `services.ApplyManagedSiteFile`
  (`internal/services/managed_site_file.go:253`).
- **Where the seal is kept:** in a versioned record in the agent's private directory, beside the
  sandbox ledger (`cmd/agent/sandbox_probe.go:152–160`), with the same lock and the same rule: a
  record that cannot be read is never written over.
- **Drop-ins and overrides:** `State` reads, per unit and per running instance, `FragmentPath`,
  `DropInPaths`, and the effective `ExecStart`, `User`, `DynamicUser` and `PrivateUsers`
  (`systemctl show`). A drop-in (`celikpanel-dbmanager@.service.d/*.conf`, an instance's own
  `.d/`, a full instance file in `/etc/systemd/system`, anything under `/run/systemd/system`) is
  detected and shown to the administrator, never overwritten or removed.
- **When Open closes:** only when the effective settings break the tool or its isolation: another
  `ExecStart`, `PrivateUsers=yes`, `DynamicUser=no` or another `User=`. A drop-in that loosens a
  sandbox line is shown as the owner's choice ("protection reduced by your settings") and Open
  keeps working. A changed template that the administrator keeps is re-sealed as accepted and
  recorded as the owner's file; Open works with it.

### D.7 When units are written, started and removed

| Event | What happens |
|---|---|
| The tool turned on | `Install`: templates and slice written and sealed, daemon-reload; the catalogue's firewall sync opens 1925 |
| A half-finished `Install` or `Remove` (some files written, daemon-reload or the firewall failed) | `State` reports "partly installed" with the missing parts; the same operation is offered again and resumes; a file the owner deleted is offered back, never recreated by itself |
| First Open of a subscription after a boot or a stop | `Prepare` (D.4); the first connection at enter starts the instance |
| Instance idle | the tool exits by itself (S0); until then the door's stop of D.5 |
| Subscription suspended or removed | its windows end, then `Stop` |
| Panel start | `StopInstances` |
| Agent start (the one place that renders after an update) | renders the templates of the running release and compares with the seals: unchanged → rewritten if the release changed them; owner-changed → kept and named (`DBM_UNITS_CHANGED`) |
| Update | instances stopped by the panel's restart; the agent's start renders |
| Automatic return | D.8 |
| The tool turned off | `Remove`: every instance stopped, files removed, daemon-reload; the firewall sync closes 1925 |

### D.8 The automatic return

The return is carried out by the candidate's own `rollback.sh` (`update.sh:284`, with `CODE_ROOT`
from the trusted release or its recovery runtime, `update.sh:1187`, `:1211`). In a release that
carries the tool it stops every `celikpanel-dbmanager*` socket and service at its locked stop,
next to the agent's (`rollback.sh:1568`), before the older panel starts. This is idempotent and
harmless where none exist.

- **Return to a release that carries the tool:** the snapshot's bin brings its program; the older
  agent renders its templates at its start.
- **Return to a release from before the tool:** the older panel and agent know nothing of the
  tool. What stays: the four unit files (inert: not enabled, nothing starts them), the program file
  if the restored bin keeps extra files, and port 1925 in the firewall rule set. The return records
  this list with its evidence, the carrying release's notes name it with the commands that remove
  it (as D-031 point 7 does for site files, `docs/DECISIONS.md:3241`), and the next carrying
  release adopts or cleans it at its agent's start.

### D.9 What the owner sees, and owner independence (D-022)

`systemctl list-units 'celikpanel-dbmanager*'` lists the sockets and instances that run. The tool
is panel automation: no website, mail, DNS, database, scheduled job or certificate depends on it.
Panel removal is not certified (`docs/OWNER-INDEPENDENCE.md:8`, `:234`); S1 adds to that
document's inventory the four unit files, the program, the agent's seal record and port 1925 ("the
saved firewall rule set still lets 1925 in until the owner removes it"), with the commands to stop
and remove them. The owner keeps full access to the databases with the engines' own clients.

---

## E. Delivery

### E.1 The program

In the archive: `bin/celikdbmanager` beside `bin/panel` and `bin/agent` (`Makefile:102–157`, copy
`:112`, modes `:133`). On the server: `/opt/celikpanel/bin/celikdbmanager`, 0755, root
(`update.sh:20`; fresh install `install.sh:3131–3134`; apply-only `install.sh:2166–2179`). A new
managed slot in the recovery publication, which follows only fixed slots
(`internal/recoverypublication/publication_linux.go:405–407`, `:429`, `:920`): a change to the
recovery executor's contract (D-025, P0.3, `docs/RESILIENCE-CONTRACT.md:209`), with its drill. The
update prepares and promotes the candidate's recovery kit before `publish-resource` runs
(`update.sh:715–781`, `install.sh:2166–2179`), so the first carrying release's own kit publishes the
bin it needs; the drill confirms it. **Rejected:** a versioned `libexec` directory.

### E.2 The screens

**Where:** inside the panel binary. At release build the screen files of the pinned release are
taken from its verified archive, each checked against the hash list the pin names, and placed in a
generated directory the panel embeds. A build without them (a developer's) embeds a placeholder,
the door stays closed and Open says the screens are not part of this build (tests use a small fake
set). On the server they are part of `/opt/celikpanel/bin/panel`, covered by its slot, the
release manifest, update, return and recovery with no new resource. At the panel's start the door
hashes each embedded file against the list built in with it and refuses to serve any screen if one
differs (`DBM_SCREENS_CHANGED`; only a damaged binary can cause it).

**Rejected:** a directory beside the panel's web files (the recovery publication's web resource
publishes only `web/dist`, `internal/recoverypublication/publication_linux.go:292–298`, so a sibling
would need a second contract change; and anything under `web/dist` would also be served on the
panel's own origin); the program's own embedded screens (the tool embeds them,
`celikdbmanager/internal/webui/webui.go:1–25`, but the door must never ask an instance for a page).

**What this asks of the other program (S0):** its release carries the screens as a separately
verifiable part (a `screens/` folder in the archive and a list of `<sha256> <path>` lines whose own
hash the signed manifest names); screens that work when served by someone else at the same origin,
with the API at a fixed prefix `/api/v1/` (`celikdbmanager/internal/core/httpapi/server.go:1`,
`:667`); the window key of B.9 in the panel way (read from the fragment, memory only, sent as
`X-CDM-Window`); `window.name` cleared at start; door codes handled by navigating to
`/.celikpanel/ended?c=`; activity sent to `/.celikpanel/activity` instead of the tool's presence
route.

### E.3 Pin and key

```
# deploy/dbmanager/PIN
format=1
version=<the tool's release version>
os=linux
arch=amd64
commit=<the tool's release commit>
archive=<archive file name>
archive_sha256=<64 hex>
manifest_sha256=<64 hex>
program_sha256=<64 hex of the program inside the archive>
screens_list_sha256=<64 hex of the screens' hash list>
memory_max_mib=<the figure the release proves under the unit of §D>
signing_key_sha256=<64 hex of deploy/dbmanager/signing-key.pem>
source=<where the exact source of this version is published>
```

`deploy/dbmanager/signing-key.pem` holds the tool's public key.

### E.4 Release build

**Our own verifier:** an Ed25519 check over the pinned manifest, written in CelikPanel's tree from
the Go standard library against the rules the tool's procedure states
(`celikdbmanager/release/RELEASE.md:63–100`); nothing of the other program's code is copied.
**Rejected:** porting their `release-verify` (it would put GPLv3 code into the commercial tree).

`make dist` reads the pinned archive from a copy CelikPanel controls, addressed by its SHA-256 (an
asset of a CelikPanel-owned release or the CI build cache; the tool's release page is only where it
is first taken), then fails on: a manifest or archive checksum other than the pin; a signature that
does not verify with the pinned key; a key whose checksum differs; a program whose checksum is not
`program_sha256`, or that is not a static linux/amd64 ELF; a screens list or screen file other than
pinned; a missing `LICENSE`, `RELEASE` or third-party notice. It places the program and the
licence texts, embeds the screens in the panel, and builds `program_sha256` into the agent (used by
`Prepare`). The CI's reproducible double build (`.github/workflows/ci.yml:650–670`) and signing
(`:676–719`) stay; the publish step's file count (`:773`) does not change. Nothing is fetched at
install time.

### E.5 Licence and notices

`third-party/celikdbmanager/` holds the tool's `LICENSE`, `RELEASE`, `SOURCE` (version, commit and
where its exact source is published) and the notices of the libraries inside the program
(`go-sql-driver/mysql` MPL-2.0, `jackc/pgx` MIT, `golang.org/x/*` and `filippo.io/edwards25519`
BSD; `celikdbmanager/go.mod`). `NOTICE` gains a paragraph naming them. `NOTICE` is not a licence
(`NOTICE:3–6`) and `LICENSE` governs "the CELIKBROS-owned portions of CelikPanel" (`LICENSE:6–7`);
which licence governs the carried program is the owner's decision (§J.3), and each path names what
`LICENSE` and `NOTICE` must then say.

### E.6 Update, automatic return, recovery

The update's bin snapshot copies the whole directory (`update.sh:4328`); the return restores it and
compares panel and agent (`rollback.sh:2612–2615`), and gains the program. The return also stops the
tool's units (D.8). A security fix in the tool ships as a CelikPanel release of its own that changes
only the pin.

---

## F. Turning it on, and the PHP tools' end

The tool is a catalogue component of kind tool (`internal/core/managed_services.go:197–206`) whose
program is carried by the panel; installed means its four files are present and sealed (`State`).
It requires a database engine (`internal/core/managed_services.go:322–334`) and BPF enforcement
(D.3). Its catalogue entry asks the firewall for TCP 1925 (`FirewallPorts`,
`internal/core/managed_services.go:262–273`), so install and removal open and close it with the sync
those already make; no `panel_settings` row is needed.

- **New installs:** on by default where MariaDB or PostgreSQL is installed (setup and the bundles);
  removable in Components (the owner confirms, §J.2).
- **Existing servers:** an update never turns the tool on by itself, because that would open a
  port without the administrator. The administrator's Databases page offers it with one action,
  "Turn on the database tool", which is the Components install; customers' cards say it is off
  and that the administrator can turn it on.
- **Bundles:** `db.mariadb` and `db.postgresql` become MariaDB + the database tool and PostgreSQL +
  the database tool; Nginx and PHP-FPM leave them, since they were there only as the PHP tools'
  prerequisites (`docs/DECISIONS.md:2702–2703`).
- **Services page:** one line ("running for 2 subscriptions" or "waiting for the first Open"), and
  each failure of C.7 with its fix.

**A server that has the PHP tools:** nothing is removed; 1924 keeps working; the administrator's
Databases card shows one note with the way to remove them in Components (G.5), using the present
removal path (`cmd/panel/dbtool_removal.go:54–77`); customers see the new Open above the PHP tools'
Open until those are removed.

**When:** from slice S4 the PHP tools are no longer offered for a new install (their entries,
`internal/core/managed_services.go:741–770`, get the existing "not offered, still visible and
manageable" reason, `:300–305`). When their door and code leave the repository is the owner's
decision (§J.4); until then nothing a running server needs is cut.

---

## G. Screens and words

Plain words, no technical line for a customer, problem and fix together, one status sentence at a
time, lists refresh by themselves, no browser dialog, explicit Save, EN and TR say the same.

### G.1 The database card

- Row of a database: **Open** / **Aç** (as the main user). Each user row: **Open as {user}** /
  **{user} olarak aç**.
- A new key for the tool's hint; `dbtools.hint` stays for the PHP tools' card, whose sentence
  about typing the database's password stays true for them
  (`web/src/i18n/screens/mailDatabases/en.ts:21`):
  - EN: "See and change this database's tables in your browser. The tool opens as the database's
    user; you do not type a password."
  - TR: "Bu veritabanının tablolarını tarayıcınızda görün ve değiştirin. Araç veritabanının
    kullanıcısıyla açılır; parola yazmanız gerekmez."
- When the panel's idle setting is longer than 4 hours, once: EN "The database tool closes after 4
  hours without use." / TR "Veritabanı aracı 4 saat kullanılmadığında kapanır."

### G.2 Progress while the window opens (one sentence at a time)

1. EN "Opening the database tool…" / TR "Veritabanı aracı açılıyor…"
2. EN "Signing in as {user}…" / TR "{user} olarak giriş yapılıyor…"
3. The tool's screen.

When the window could not be opened: EN "Your browser did not open the window. Press the button
to open the database tool." [Open the database tool] / TR "Tarayıcınız pencereyi açmadı.
Veritabanı aracını açmak için düğmeye basın." [Veritabanı aracını aç]

### G.3 States beside a closed Open

**A user without a stored password** (customer and administrator alike):

- EN "This user's password is not stored in the panel, so the tool cannot open as it. Enter the
  user's current password; the panel checks it and keeps it." [Enter current password]
- TR "Bu kullanıcının parolası panelde kayıtlı değil, bu yüzden araç onunla açılamıyor.
  Kullanıcının şu anki parolasını girin; panel onu dener ve saklar." [Şu anki parolayı gir]

The button opens the panel's own window (never a browser dialog). The panel checks the password by
signing in to the database as the user (PostgreSQL: the import's connection,
`cmd/agent/database_import_pgconn.go:79–110`; MariaDB: an agent call of the same shape over the
server's socket), then keeps it sealed like the others; nothing on the server changes. A refused
password: EN "The database did not accept this password. Check it and try again." / TR "Veritabanı
bu parolayı kabul etmedi. Denetleyip yeniden deneyin."

Second, smaller: EN "Don't know it? Set a new password. Sites and programs that use the old
password stop connecting until you give them the new one." [Set a new password] / TR "Bilmiyor
musunuz? Yeni bir parola verin. Eski parolayı kullanan siteler ve programlar, yenisini onlara
verene kadar bağlanamaz." [Yeni parola ver]

| State | Customer (EN · TR) | Administrator (EN · TR) |
|---|---|---|
| Tool off | "The database tool is turned off on this server. Your administrator can turn it on." · "Veritabanı aracı bu sunucuda kapalı. Yöneticiniz açabilir." | "The database tool is turned off. Turn it on here; then Open works." · "Veritabanı aracı kapalı. Buradan açın; sonra Aç çalışır." [Turn on the database tool · Veritabanı aracını aç] |
| No BPF | as Tool off | "The database tool cannot be installed on this server: its network protection needs a newer systemd. Use Export on this card meanwhile." · "Veritabanı aracı bu sunucuya kurulamıyor: ağ koruması daha yeni bir systemd ister. Bu arada bu karttaki Dışa aktar'ı kullanın." |
| Not HTTPS | "The tool opens only at the panel's secure address. Try again later; it opens once your administrator has set it up." · "Araç yalnız panelin güvenli adresinde açılır. Daha sonra yeniden deneyin; yöneticiniz ayarladığında açılır." | the present words: set `CELIKPANEL_TLS=1` and restart the panel (`cmd/panel/dbtool_pass.go:39`) |
| Port in use or held by a site | "The database tool cannot open right now. Try again later; it opens again once your administrator has fixed it." · "Veritabanı aracı şu an açılamıyor. Daha sonra yeniden deneyin; yöneticiniz düzelttiğinde yeniden açılır." | "Port 1925, which the tool uses, is taken by {program or site}. Stop that program or move the site to another port; the panel tries again by itself." · "Aracın kullandığı 1925 portunu {program ya da site} tutuyor. O programı durdurun ya da siteyi başka bir porta taşıyın; panel kendiliğinden yeniden dener." |
| Did not start | "The database tool did not start. Try again in a minute; if it fails again, your administrator can see why." · "Veritabanı aracı başlamadı. Bir dakika sonra yeniden deneyin; yine olmazsa yöneticiniz nedenini görebilir." | "The database tool did not start: {result}. Services shows its last message; the next Open starts it afresh." · "Veritabanı aracı başlamadı: {sonuç}. Son iletisi Hizmetler'de; bir sonraki Aç onu baştan başlatır." |
| Start unknown | "The panel could not tell whether the tool started. Try again; the panel starts it afresh." · "Panel aracın başlayıp başlamadığını anlayamadı. Yeniden deneyin; panel onu baştan başlatır." | same |
| Program, screens or version differ; panel and tool disagree | as Port in use | "The database tool on this server is not the one this panel version carries, so the panel does not start it. Services shows the steps; Open stays closed until then." · "Bu sunucudaki veritabanı aracı, bu panel sürümünün taşıdığı araç değil; bu yüzden panel onu başlatmıyor. Adımlar Hizmetler'de; o zamana kadar Aç kapalı kalır." |
| Unit files changed in a way that breaks the tool | as Port in use | "Settings added to the database tool's service on this server stop it from working ({setting}). Keep them and the tool stays closed, or put back the panel's files." · "Bu sunucuda veritabanı aracının hizmetine eklenen ayarlar onun çalışmasını engelliyor ({ayar}). Tutarsanız araç kapalı kalır ya da panelin dosyalarını geri koyun." [Put back · Geri koy] |
| Unit files changed, tool still works | — | "You changed the database tool's service files. The panel uses your files and does not overwrite them." · "Veritabanı aracının hizmet dosyalarını değiştirdiniz. Panel sizin dosyalarınızı kullanır, üzerine yazmaz." |
| Password refused | the no-stored-password block, first sentence: "The database did not accept this user's stored password." · "Veritabanı bu kullanıcının kayıtlı parolasını kabul etmedi." | same |
| Privileged user | "The tool does not open as a user with rights over the whole server. Open the database as its own user." · "Araç bütün sunucu üzerinde yetkisi olan bir kullanıcıyla açılmaz. Veritabanını kendi kullanıcısıyla açın." | same |
| Too many connections | "The database has no free connection for this user right now. Stop another program that uses it, or try again in a minute." · "Veritabanında bu kullanıcı için şu an boş bağlantı yok. Onu kullanan başka bir programı durdurun ya da bir dakika sonra yeniden deneyin." | same |
| Account cap | "This account has the tool open in too many places. Sign out of the panel in your other browsers, or try again in {n} minutes." · "Bu hesap aracı çok fazla yerde açmış. Diğer tarayıcılarınızda panelden çıkış yapın ya da {n} dakika sonra yeniden deneyin." | same |
| Engine stopped | "The database server is not running. Try again later; your administrator can start it." · "Veritabanı sunucusu çalışmıyor. Daha sonra yeniden deneyin; yöneticiniz başlatabilir." | "{engine} is not running. Start it on Services; then Open works." · "{engine} çalışmıyor. Hizmetler'den başlatın; sonra Aç çalışır." |
| Suspended | the present suspended words, naming the reseller or administrator | "This subscription is suspended. The database tool opens again when it is unsuspended; Export on this card still works." · "Bu abonelik askıya alındı. Veritabanı aracı askı kalkınca yeniden açılır; bu karttaki Dışa aktar çalışmaya devam eder." |
| Panel sign-in about to end | "Your panel sign-in ends in under two minutes. Sign in to the panel again; then Open works." · "Panel oturumunuz iki dakikadan kısa sürede bitiyor. Panele yeniden giriş yapın; sonra Aç çalışır." | same |
| Door closed at the panel's start | as Port in use | "The panel could not stop the database tool's earlier instances, so the tool stays closed. Services shows why; restart the panel after fixing it." · "Panel veritabanı aracının önceki örneklerini durduramadı, bu yüzden araç kapalı kalıyor. Nedeni Hizmetler'de; düzelttikten sonra paneli yeniden başlatın." |
| Not reachable or internal | "The panel could not reach the database tool. Try again; if it happens again, tell your administrator." · "Panel veritabanı aracına ulaşamadı. Yeniden deneyin; yine olursa yöneticinize söyleyin." | "The panel could not reach the database tool. Try again; if it happens again, Services shows why." · "Panel veritabanı aracına ulaşamadı. Yeniden deneyin; yine olursa nedeni Hizmetler'de görünür." |

Existing keys reused where they fit: `dbt.importBlockedUser` (`web/src/i18n/dataTools/en.ts:41`) for
"no user", the present card's ping keys.

### G.4 The door's pages (in the tool window)

Every page ends with EN "Back to the panel's databases" / TR "Panelin veritabanlarına dön".

- Idle: EN "This window was closed after {n} minutes without use. Open the database again from the
  panel." / TR "Bu pencere {n} dakika kullanılmadığı için kapatıldı. Veritabanını panelden yeniden
  açın."
- Signed out, Log in as, Return, address changed: the present words
  (`cmd/panel/dbtool_gate.go:1146–1299`) with the tool's screen name.
- Window replaced: EN "This database was opened in another window, so this one was closed." / TR
  "Bu veritabanı başka bir pencerede açıldı, bu yüzden bu pencere kapatıldı."
- Oldest window closed: EN "You opened more databases than the panel keeps open at once, so the
  oldest window was closed. Open it again from the panel if you need it." / TR "Panelin aynı anda
  açık tuttuğundan fazla veritabanı açtınız, bu yüzden en eski pencere kapatıldı. Gerekirse panelden
  yeniden açın."
- Reloaded: EN "This window was reloaded, so it needs to be opened again. Open the database again
  from the panel." / TR "Bu pencere yeniden yüklendi, bu yüzden yeniden açılması gerekiyor.
  Veritabanını panelden yeniden açın."
- Deleted or no longer yours: EN "This database or its user was deleted, or is no longer yours to
  open, so this window was closed." / TR "Bu veritabanı ya da kullanıcısı silindi ya da artık
  sizin açabileceğiniz bir veritabanı değil, bu yüzden bu pencere kapatıldı."
- Password changed: EN "The user's password was changed, so this window was closed. Open the
  database again from the panel." / TR "Kullanıcının parolası değiştirildi, bu yüzden bu pencere
  kapatıldı. Veritabanını panelden yeniden açın."
- Suspended: the present suspended words, naming who acts.
- Turned off: EN "The database tool was turned off on this server. Your administrator can turn it
  on again." / TR "Veritabanı aracı bu sunucuda kapatıldı. Yöneticiniz yeniden açabilir." (the
  administrator reads "Turn it on in Components." / "Bileşenler'den açın.")
- Tool restarted: EN "The database tool was restarted, so this window was closed. Open the
  database again from the panel; it works again." / TR "Veritabanı aracı yeniden başlatıldı, bu
  yüzden bu pencere kapatıldı. Veritabanını panelden yeniden açın; yeniden çalışır."
- Panel restarted: EN "The panel was restarted, so this window was closed. Open the database again
  from the panel." / TR "Panel yeniden başlatıldı, bu yüzden bu pencere kapatıldı. Veritabanını
  panelden yeniden açın."
- Not reachable: EN "The database tool stopped answering. Open the database again from the panel;
  if it happens again, tell your administrator." / TR "Veritabanı aracı yanıt vermeyi bıraktı.
  Veritabanını panelden yeniden açın; yine olursa yöneticinize söyleyin."
- A registration refused or of unknown result: the sentence of G.3 for that state.

The tool's own screen, when its own idle or life ends a sign-in (a backstop that should not show),
uses the same Idle sentence, EN and TR (S0).

### G.5 The PHP tools on a server that has them (administrator only)

- EN "phpMyAdmin and phpPgAdmin are still installed on this server. The database tool replaces
  them; remove them in Components when you no longer use them."
- TR "phpMyAdmin ve phpPgAdmin bu sunucuda hâlâ kurulu. Veritabanı aracı onların yerini alır;
  artık kullanmadığınızda Bileşenler'den kaldırın."

(only the installed one named). A customer reads nothing of it.

### G.6 Components entry

- EN "Database tool — see and change MariaDB and PostgreSQL databases in the browser. It comes with
  the panel; nothing is downloaded."
- TR "Veritabanı aracı — MariaDB ve PostgreSQL veritabanlarını tarayıcıda görün ve değiştirin.
  Panelle birlikte gelir; hiçbir şey indirilmez."

---

## H. Rights, schema, records

**Right.** The pass route sits under the domain's databases route and requires the `databases`
right (`cmd/panel/rights_model.go:30`, D-042) with scope (`cmd/panel/database_tools_handlers.go:93–96`)
and ownership of the domain (`cmd/panel/domain_backup_handlers.go:62–92`), then the target function
(C.1) for the database and the user. Today's pass is gated by role and the team-member path
restriction only (`cmd/panel/dbtool_pass.go:11–25`): the new rule is narrower. **Team members:** the
new route refuses them by an explicit check at its start, with a test per method. Today they would
also be refused by the domain sub-route's deny-by-default for an unmapped kind
(`cmd/panel/team_member_authz.go:239–242`), but the refusal must not rest on that.
**Suspended subscriptions:** Open is refused for everyone, administrators included (the instance is
stopped); Export stays.

**Schema.** No table, no column, no migration (082 is taken on `feature/program-jit`). No
`panel_settings` row (F). New durable records, each versioned with one producer and its readers
(§N): the agent's seal record, the PIN, the bin slot, the return's list of what stays.

**Audit.** One record per Open through `auditDetailed` (`cmd/panel/audit.go:61–74`) with the acting
person and the account acted as (`cmd/panel/audit.go:37–46`): action `database_tool_open`, details
`{engine, database, user, outcome}`, outcome `opened` or a C.7 code; one record per stored or
replaced password (`database_user_password_stored`). Never a password, binding, pass, window key or
derived value. Changes made inside the tool are the tool's (ROADMAP's "every change is logged",
`ROADMAP.md:1249`, stays the tool's goal; the beta's panel records the Opens).

---

## I. Slices and proof

Each slice ships alone; S1 and S2 change nothing a customer sees.

| Slice | Content | Needs from the tool | Tests |
|---|---|---|---|
| S0 (theirs) | see the list below | — | theirs |
| S1 Agent | the `dbmanager` sandbox kind, template rendering per systemd version, seal record, drop-in reading, `DBManager.*` with their locks, Prepare's steps, real stop, static-account check, `%i` validation, the return's stop (D.8), the owner-independence inventory | — | render tables per version; diff against `program`'s lines; seal kept on owner change; drop-in detected; stop leaves no socket; service stop leaves sockets; start-limit reset; refused static account; `systemd-analyze verify` |
| S2 Delivery and door | PIN, key, our verifier, `make dist`, licence files, embedded screens, the program slot, update/return/recovery; the door on 1925 (bound while installed), routes, header allowlists, window keys, control client, record-before-register, sweep, immediate ends, start-time stop, D-024 codes; nothing offered on screens | S0's release | build fails on each mismatch; reproducible double build; recovery publication with the slot and the P0.3 checkpoint drill; header tables (`X-CDM-Request` passes, no forwarding header, every binding spelling dropped); enter with `Origin: null`; replayed pass; window replaced; old window cannot act; every end sends its call; restart page |
| S3 Screens and turning on | Open per user, the password window, states, door pages, Components entry, the existing-server offer, rights, team-member check, audit | S0's codes | words EN = TR; rights tables (customer, reseller, administrator, team member, suspended); lists refresh |
| S4 PHP tools' end | not offered on new installs, bundles changed, the removal note | — | catalogue and bundle tables; an existing server keeps 1924 |

**S0: what the other program must deliver.**

1. A signed linux/amd64 release, its public key published, the exact source published.
2. The screens as a separately verifiable part of the release (a folder and a hash list the signed
   manifest names).
3. Screens that work when served by the door: the API at the fixed prefix `/api/v1/`; the window key
   read from the fragment, kept in memory only, sent as `X-CDM-Window`; `window.name` cleared at
   start; door codes handled by navigating to `/.celikpanel/ended?c=`; activity sent to
   `/.celikpanel/activity` after input.
4. Registration that signs in to the database, with distinct codes for a refused password, a
   privileged user and too many connections; a distinct answer for a binding that names no live
   sign-in.
5. Exit when idle (no live sign-in for a set time).
6. One database connection per sign-in.
7. The memory figure proven under the unit of §D (eight concurrent large answers), or panel-way
   bounds that make 256 MiB true, proven the same way.
8. The panel way proven under `PrivatePIDs=` on systemd 257, or a statement that it cannot be.
9. The tool's own idle and life words matching the door's (G.4).
10. Optional: an initial database member, for display (not a wall).

**Reviews.** S1, S2 and S3 are the security lane (S3 carries rights, audit and the firewall port):
two independent reviews each, and S2 one more after its fix round.

**Lab** on Debian 13 (systemd 257) and Ubuntu 24.04 (systemd 255), with the owner's path (install
and update from the published archive). It must show:

1. a customer opens MariaDB and PostgreSQL databases as the main user and as a second user, with no
   password typed; a user without a stored password is opened after "Enter current password";
2. no request the screens make opens another customer's database; a crafted cross-subscription
   grant row is refused;
3. in one browser, an administrator opens databases of two subscriptions: each window acts only on
   its own; a window left open after the same database is reopened gets the "replaced" page; no
   service worker can be registered on 1925; no instance answer reaches the browser as anything
   but JSON;
4. the enter POST works with the panel's real `Referrer-Policy` and COOP in current Firefox, Chrome
   and Safari, into the named window and through the second-click fallback;
5. the instance runs under a dynamic uid outside the `celikpanel` group; socket files 0600, the
   directory 0711; connecting is refused as a site's account and from inside a sandboxed site
   program;
6. sign-out, sessions revoked, Log in as, Return, idle, password change, grant removed, transfer,
   suspension and database delete each end the window with its page and the instance's binding
   (checked through `/v1/about`'s counts) within one sweep;
7. a panel restart stops instances; the old window shows the restart page; the agent unavailable at
   the panel's start keeps the door closed with its state;
8. the instance exits when idle; a failing instance, its start limit, then Open works again;
   reboot, then the first Open;
9. eight large pages at once stay under the unit's memory limit; a forced memory kill shows the
   restarted page in every window of that subscription; tasks stay under 64;
10. a failed update into the first carrying release with its automatic return: no tool unit runs
    afterwards and the list of what stays is recorded; a kill or reboot during that update;
11. update from the previous release and return keep the right program and screens;
12. an owner-edited template and an owner drop-in are kept across an update and shown;
13. `systemd-analyze verify` and `systemd-analyze security` on the rendered units on both versions;
14. a server without BPF enforcement (a guest built for it) refuses the install with its reason;
15. panel and agent stopped: nothing hosted changes;
16. a server with the PHP tools keeps them working and shows the removal note; a fresh install
    offers only the tool; an updated server shows the one-action offer and opens 1925 only after it.

**Not in the beta:** export and import inside the tool; a server-wide view; arm64; Arch in the
lab; databases on another server; the PHP door's code removal.

---

## J. The owner's decisions

1. **The tool's name on screens.** Recommendation: "Veritabanı aracı / Database tool" on every
   screen; "CelikDBManager" only in Components' detail and the notices. A product name instead
   changes every sentence of §G once.
2. **On by default on new installs.** Recommendation: on wherever MariaDB or PostgreSQL is
   installed, removable. If off, every new server's cards show "turned off" until an administrator
   acts. (Existing servers are never turned on by an update.)
3. **The licence of the carried program.** The tool is GPLv3; the panel's `LICENSE` is commercial.
   - Path A, GPLv3: the program is a separate work carried beside the panel; `LICENSE` gains a
     carve-out ("`bin/celikdbmanager`, the screens taken from its release and
     `third-party/celikdbmanager/` are licensed under the GNU GPL v3, not under this licence"), the
     exact source of each carried version is published before the release that carries it, and
     `NOTICE` names it and the libraries' notices. The panel's licence conditions never apply to it.
   - Path B, a separate grant: the owner, if he holds every copyright in the tool, grants
     CELIKBROS a licence for the carried copy; `LICENSE` names that grant; `NOTICE` still carries the
     libraries' notices (MPL-2.0, MIT, BSD).
   Recommendation: Path A, with a short legal check before S2 ships.
4. **When the PHP door and its code leave.** Paths: (a) at 1.0, where the release that removes the
   door refuses to update (a preflight with the reason and the fix) while a PHP tool is installed;
   (b) only when the owner decides, release by release. Recommendation: (a), with removal offered
   on the screen from S4 and the removal path kept one release longer than the door.
5. **A plan item of its own.** Recommendation: no; the `databases` right governs it.

---

## K. Doubts

1. **The window key in memory only** means a reloaded window must be opened again from the panel.
   Kept as decided; `sessionStorage` would avoid it at no loss of isolation between windows.
2. **Isolation between windows rests on the screens** clearing `window.name` and holding the key
   only in memory (S0). The door enforces the key, but a screen that put it in shared storage would
   undo B.9; the review of S0's screens must check it.
3. **Ending when idle:** the tool has no idle exit today (§L); until it does, the door's stop of
   D.5 stands in.
4. **The release, key, screens split, memory proof and date** depend on the other project: S2
   cannot start without them, and nothing here can be dated before then.
5. **Licence** (§J.3) must be settled before a release carries the program.
6. **A provider's cloud firewall** in front of the server must also allow 1925; the panel cannot see
   it. The card's ping tells the person the door is not reachable and the administrator's sentence
   says to check the provider's firewall.
7. **The loopback gap** on servers with PostgreSQL (D.3) remains until R4a.
8. **Socket activation on 255 and 257** (start limit, results, `ExecPaths=` naming one file) is
   reasoned from systemd's documented behaviour; S1's tests and the lab settle it.

---

## L. Where the tool's code differs from its notes

- The local branch is at `2803a2e` (2026-12-06), not the `0044673` the notes name.
- No panel-way unit is committed; the only unit is stand-alone, with `DynamicUser=yes`
  (`celikdbmanager/release/systemd/celikdbmanager.service:30`) and `PrivateUsers=yes` (`:38`), which
  the panel way refuses.
- The Host check applies to a request that names a live sign-in; a request naming none passes it and
  is refused for want of a sign-in (`celikdbmanager/internal/core/httpapi/panelway.go:136–159`). The
  Origin check applies to changing requests, with `X-CDM-Request: 1`
  (`celikdbmanager/internal/core/httpapi/server.go:826–857`).
- The panel way runs until SIGINT/SIGTERM (`celikdbmanager/cmd/celikdbmanager/main.go:130–140`): no
  exit when idle.
- The screens report presence to the tool's own route (`celikdbmanager/web/src/lib/watch.ts:167`),
  not to `/.celikpanel/activity`.
- The screens are embedded in the program (`celikdbmanager/internal/webui/webui.go:1–25`), not a
  separately verifiable part of a release.
- No signing key file, no tag and no release exist; the procedure is written
  (`celikdbmanager/release/RELEASE.md:48–153`).
- Registration does not sign in to the database (`celikdbmanager/internal/core/control/control.go:439–506`).
- The tool's request-body bound (1 MiB, `server.go:24–30`) and its memory bound
  (`server.go:155–176`) are in its code, above the 256 MiB the notes had in mind.

---

## M. What is not established

- Whether `LISTEN_PID` and the tool's handed-socket check hold under `PrivatePIDs=` on systemd 257
  (the fallback is decided, D.2).
- Each browser's `Origin` value for the enter POST (expected `null`), and whether the POST reaches a
  named window whose opener was cut.
- The exact unit results and socket state after the start-limit sequence on 255 and 257.
- Whether `ExecPaths=` naming a single file behaves as expected on both versions.
- Whether the restored bin keeps or removes a file it did not have (D.8's "if").
- What systemd does when a static account with the dynamic name exists (refused before start).
- The memory figure the tool will prove, and whether it fits the slice on small servers.
- Whether any grant row crossing subscriptions can be written today (C.1 refuses one either way).
- The tool's release date.
- Read but to be measured: that the first carrying release's own recovery kit publishes the bin
  (`update.sh:715–781`); the P0.3 drill confirms it.

---

## N. Constitution and resilience contract

Constitution (`ROADMAP.md:7–60`): security and owner authority (separate origin with door-served
screens and window keys, a generated sandbox, no engine administrator credentials, owner's unit
changes and drop-ins kept); continuity (update and return carry and stop the tool); truthful state
(D-024 codes, no polling mutation, the password bound per failure case); simplicity (templates, no
schema, reuse of the present door). The honesty rule (`ROADMAP.md:52–60`) is met by the lab of §I
(previous-release state, failed update, actual automatic return, interruption and reboot, kept
owner changes, management stopped).

Invariants of `docs/RESILIENCE-CONTRACT.md`:

- **1** (owner authority and working services, `:81`): the tool is optional automation; owner
  changes are detected and kept (D.6).
- **2** (evidence has a meaning and a lifecycle, `:99`, `:114–118`): the new durable records, each
  with one producer and its readers on return —
  - the agent's seal record, version 1: written by `Install`, read by `State` and the agent's
    start; a release from before the tool ignores it;
  - the PIN, format 1: read only at build;
  - the program slot of the recovery publication: read by the recovery executor;
  - the return's list of what stays, version 1: written by the return, read by the next carrying
    release's agent.
- **3** (stop the unsafe action at its boundary, `:120`): checksum, screens and seal checks before
  start; Open closed on a breaking setting.
- **4** (every mutation carries a recovery contract, `:133`, `:144–149`): `Install` and `Remove`
  with partial states and resume (D.7); the return's stop and record (D.8).
- **5** (recovery survives the candidate's failure, `:160`): the bin snapshot and the new slot; the
  stop lives in the candidate's own `rollback.sh`.

P0 items: P0.1 and P0.3 (`:207`, `:209`), because the recovery executor gains a slot and the return
gains a step; the drill is required before S2 ships. Schema transition: none in the panel's
database. Evidence: the lab of §I on both servers.
