# CelikDBManager in place of the two PHP database tools — design

*Design record · written 2026-12-06 · decision D-050 in [DECISIONS.md](DECISIONS.md)*

> **This is a plan, not a statement of shipped capability.** Nothing described here is in a
> CelikPanel release. No date is promised: the build follows in the small releases of §I, each
> after its own reviews and lab, and the first of them waits for a signed release of the other
> program. Where this document says "the door does", read "the door is to do".

**The owner's decision** (5 December 2026): "iki PHP veritabanı aracının yerine CelikDBManager'ı
koy" ("put CelikDBManager in place of the two PHP database tools") and, asked whether inside the
first beta or right after it, "betanın içine koy" ("put it inside the beta").

CelikDBManager ("the tool" below) is the owner's separate Go program in its own repository: one
static program that browses and changes MariaDB and PostgreSQL databases. It has a "panel way"
built for exactly this use: two sockets handed over by systemd, a control API on one of them, and
a binding header that names a sign-in on each request. This document designs how CelikPanel carries
it, opens it and ends it, and how phpMyAdmin and phpPgAdmin stop being offered.

Facts about CelikPanel are cited as `path:line` on `origin/main` at `8a6daa22e`. Facts about the
tool are cited as `celikdbmanager/path:line` on its branch `core/first-program` at `2803a2e`
(2026-12-06). Points fixed by the planner are taken as given; §K lists the doubts about them.

Contents: A threat model · B the door · C control calls · D units · E delivery · F turning it on
and the PHP tools' end · G screens and words · H rights, schema, records · I slices and proof ·
J the owner's decisions · K doubts · L where the tool's code differs from its notes · M what is not
established · N constitution and resilience contract.

---

## A. Threat model

What is protected: each customer's databases from every other account; the panel's sign-in, its
secrets and its own pages from anything served on the tool's origin; the server from a tool
instance that misbehaves. The tool is panel automation (D-022): nothing hosted depends on it.

| Who is not trusted | What it could try | What stands in the way (choice) |
|---|---|---|
| A customer, against another customer's databases | Open a database that is not theirs; reach another subscription's instance | The pass is minted only under the database's own domain route, after the domain's ownership, scope and the `databases` right are checked (`cmd/panel/database_tools_handlers.go:93–108`, `cmd/panel/domain_backup_handlers.go:62–92`, `cmd/panel/rights_model.go:30`). The registration carries one database and one database user of that domain, chosen by the panel, never by the browser. One instance per subscription with its own uid (§D). The database server's own grants are the last wall: the user can reach only what its grants allow. |
| A compromised tool instance | Read panel secrets, other instances' memory, other customers' files; loosen the page policy; set cookies | A dynamic uid per instance, never in the panel's group; the sandbox directives of §D with the panel's directories made inaccessible; no capabilities; the door rewrites every answer: response headers by an allowlist, its own exact page policy, no `Set-Cookie` passes (§B). An instance only holds the sign-ins of its own subscription. |
| Hostile content on the tool's origin (port 1925), against the panel on the same host | Same-site requests to the panel's port with the browser's cookies (cookies ignore ports) | The panel's defences today, unchanged: the sign-in proof header required on the panel's own port (`cmd/panel/signin_proof.go:77`, `cmd/panel/middleware.go:173–184`); cross-site refusal by fetch metadata (`cmd/panel/signin_cookies.go:342`, `cmd/panel/middleware.go:149`); the Origin check for changes (`cmd/panel/security.go:94–153`); COOP same-origin (`cmd/panel/security.go:67`); HttpOnly session cookies (`cmd/panel/signin_cookies.go:39–40`, `:196`, `:211`). These are the same defences the present door on 1924 relies on (`docs/TENANT-ISOLATION.md:820–867`). What the new origin adds: the door's page policy allows only the tool's own scripts (`script-src 'self'`, no inline script, no eval; the PHP door must allow both, `cmd/panel/dbtool_gate.go:505–506`), JSON answers carry `nosniff`, the door drops every `Set-Cookie`, and the tool's screens set no cookie. What it needs from the panel: `form-action` of the panel's policy gains exactly the 1925 origin (§B.6), nothing else. |
| An administrator's browser opening a customer's database | Content of the customer's database (stored strings) acting in the administrator's browser | The same defences as above; the administrator opens as the database's own user, never with the engine administrator's credentials (fixed point 5), so the window holds no more power than the customer's own. The tool renders data as text under the strict policy. One tools cookie on 1925 at a time. |
| Any local account on the server | Connect to an instance's sockets | Socket files mode 0600, owned by the panel's account (`SocketUser=`/`SocketMode=`, §D), in a directory of their own; and the tool itself checks the peer's uid (`SO_PEERCRED`) on every connection against the panel's account (`celikdbmanager/internal/app/panelway_linux.go:23`, `:127–163`). |
| A stale binding | Use a sign-in after its tools session ended | The binding never reaches the browser: only the door holds it, in memory, and adds it per request (§B.3). Every end of a tools session goes through one place (`cmd/panel/dbtool_ended.go:87`) and queues the tool's end call (§C.4). The panel's sweep ends bindings whose panel session is gone. At the panel's start, every instance is stopped before the door answers (§C.5). The tool's own idle and life limits end it too. |
| A replayed pass | Redeem a pass twice, or from another browser | Unchanged from today: 32 random bytes, kept hashed, single use, 60 s, bound to the panel session, user, tool and host name, spent before anything else is decided (`cmd/panel/dbtool_gate.go:82`, `:186–225`, `:732–733`). New: it travels in a POST body, never in a URL, and the enter route requires an Origin that is the panel's own origin. |
| The tool at a version this panel does not carry | Different control shapes or page policy | The agent checks the program file's checksum against the release before starting units (`DBM_PROGRAM_CHANGED`); the panel asks the instance `/v1/about` before each registration and refuses a version other than the pinned one (`DBM_VERSION_DIFFERS`, §C.6). |

**Rejected:** passing the engine administrator's credentials so administrators get a server-wide
view (fixed point 5; it would make every administrator window a superuser window); serving the
tool on the panel's own origin under a path (then hostile content in a database would share the
panel's origin; a separate port is a separate origin, which the browser enforces).

---

## B. The door for the tool

### B.1 Listener

A second door, beside the PHP door, built the same way as `cmd/panel/dbtool_listener.go:117–200`:

- `panellisten.DBManagerPort = 1925` next to `DBToolsPort = 1924` (`internal/panellisten/panellisten.go:33`);
  refused as a panel port (`internal/panellisten/panellisten.go:215`, `cmd/panel/hosting_handlers.go:148`)
  and as an uploaded program's port, as 1924 is (`cmd/panel/dbtool_listener.go:145–200`).
- TLS with the panel's own certificate and configuration; no plain HTTP. When the panel itself is
  not on HTTPS, the door does not start and Open says why (`DBM_NOT_HTTPS`).
- A panic in the door is caught and logged, and the panel runs on without it, as for 1924
  (`cmd/panel/dbtool_listener.go:117–122`).
- The door starts only after the panel's start has stopped every instance (§C.5).

### B.2 What is shared with the PHP door, and what differs

Shared (reused code, not copied): the pass and its mint (`cmd/panel/dbtool_pass.go:69–143`), the
tools-session state and its limits (`cmd/panel/dbtool_gate.go:85–93`, `:111–140`), full admission
on every request (`cmd/panel/dbtool_gate.go:822–848`, `:923–1059`, through
`admitSessionCookie` with `toolsDoor`/`toolsDoorUse`, `cmd/panel/middleware.go:92–121`, `:135`,
`:259–287`), the client-address binding (`cmd/panel/dbtool_gate.go:389–407`, `:951–960`), host-name
checks (`:360–384`, `:491–499`), the ended causes and their records (`cmd/panel/dbtool_ended.go:48–51`,
`:87`), the sweep (`cmd/panel/dbtool_jar.go:74`, `:375–409`), the activity report's admission
(`cmd/panel/dbtool_activity.go:188–213`), and every place a tools session ends today (sign-out
`cmd/panel/auth_handlers.go:158`, Log in as `cmd/panel/account_handlers.go:686`, Return
`cmd/panel/account_handlers.go:767`, idle, other sign-in, removal; `cmd/panel/dbtool_gate.go:976–1055`).
The state gains a third tool name beside `phpmyadmin` and `phppgadmin`
(`cmd/panel/dbtool_gate.go:101–104`), and each tools session of that tool carries its subscription,
database, database user and binding.

Different:

| Present door (1924) | New door (1925) | Why |
|---|---|---|
| Cookie `__Host-celikpanel_dbtool` (`cmd/panel/dbtool_gate.go:77`) | Cookie `__Host-celikpanel_dbm`, same attributes (Secure, HttpOnly, SameSite=Strict, Path=/; `cmd/panel/dbtool_gate.go:783–785`) | Cookies ignore ports: a distinct name keeps a 1924 window and a 1925 window from ending each other, and the door strips it before forwarding. |
| Pass in the URL `?t=` (`cmd/panel/dbtool_pass.go:140`) | Pass in a POST body (form field `t`) | Fixed point 2: a pass never in a URL, history or log. |
| Upstream `127.0.0.1:8306` with an upstream key file (`cmd/panel/dbtool_gate.go:98`, `cmd/panel/dbtool_upstream_key.go:101`, `:116`) | A Unix socket per subscription, `/run/celikpanel-dbmanager/<sub>-http.sock` | No TCP port to share; the socket's owner and the tool's peer check replace the key. |
| A cookie jar for the PHP tools' own cookies (`cmd/panel/dbtool_jar.go:350–409`) | No jar | The tool's sign-in is the binding; it sets no cookie. |
| An activity script injected into documents (`cmd/panel/dbtool_activity.go:61–100`, `:254`) | No injection | The tool's own screens call `POST /.celikpanel/activity` (fixed point 3). |
| `X-Forwarded-Proto`/`X-Forwarded-For` added (`cmd/panel/dbtool_proxy.go:72–87`) | No `X-Forwarded-*`, Host and Origin forwarded as received | Fixed point 3; the tool checks Host and Origin against the registered origin (`celikdbmanager/internal/core/httpapi/panelway.go:148–173`). |
| The tools' policy is loose (`cmd/panel/dbtool_gate.go:505–506`) | The tool's strict policy, set by the door (B.5) | The tool needs no inline script. |

### B.3 Routes

```
POST /.celikpanel/enter      body: application/x-www-form-urlencoded, t=<pass>
                             Origin must be https://<host>:<panel port>; Sec-Fetch-Site same-site
                             -> the pass is taken (spent) first; full admission; the binding is
                                made and registered (§C); the cookie is set; 303 to "/"
POST /.celikpanel/activity   from the tool's own screens, Sec-Fetch-Site same-origin, after the
                             person's input -> admission as use (dbtool_activity.go:188-213); 204
GET|HEAD /.celikpanel/ping   the card's reachability check, as today (dbtool_gate.go:691-715)
any other /.celikpanel/...   the door's page (404 words), never proxied
everything else              admitted as non-use, then proxied to the instance
```

Proxied request, request side: remove `Cookie`, `Authorization`, `Proxy-Authorization`,
`Forwarded`, every `X-Forwarded-*`, every `X-CelikPanel-*` and every `X-CDM-*` header (also when
spelled with `_`; the present `stripClientForwarding`/`dropPanelNamedHeaders`/`stripPanelCredentials`
at `cmd/panel/dbtool_proxy.go:152–190`, `:252–256` are the model); then add exactly one
`X-CDM-Binding: <43 base64url characters>` (`celikdbmanager/internal/core/httpapi/panelway.go:42`,
`:59–66`). Upgrade requests (websockets) are refused: the tool uses none.

Proxied request, response side: only these headers pass: `Content-Type`, `Content-Length`,
`Cache-Control`, `ETag`, `Last-Modified`, `Vary`, `Content-Language`, `Retry-After`, `Allow`,
`Date`, and `Location` when it is a path or exactly the 1925 origin (the present redirect rule at
`cmd/panel/dbtool_proxy.go:305–320` is the model). `Set-Cookie` and everything else are dropped.

### B.4 Limits

Request body at most 16 MiB (the tool's own uploads are small: Import stays the panel's page,
fixed point 8; lowered to the tool's own bound once it is published, §M); header read 10 s; an
answer from the instance within 300 s (long queries); at most 8 requests in flight per tools
session; the present limits of passes and sessions stay (`cmd/panel/dbtool_gate.go:85–93`).

### B.5 Policy headers: the door sets its own exact copy

On every answer, proxied or the door's own page:

```
Content-Security-Policy: default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:;
  connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'
X-Content-Type-Options: nosniff
Referrer-Policy: no-referrer
Cross-Origin-Opener-Policy: same-origin
Cross-Origin-Resource-Policy: same-origin
X-Frame-Options: DENY
Strict-Transport-Security: <the panel's own value, cmd/panel/security.go:81>
Cache-Control: no-store            (on /api/ and on the door's pages)
```

The policy text is the tool's own (`celikdbmanager/internal/core/httpapi/server.go:190–191`,
headers `:662–670`). **Choice:** the door drops the instance's copies and writes its own constant.
**Why:** a compromised instance must not be able to loosen the page policy on an origin the
panel's certificate vouches for; the door already owns the policy on 1924 the same way
(`cmd/panel/dbtool_gate.go:511–538`). **Rejected:** passing the tool's headers (trusts the
instance); taking the stricter of the two (complex, and the result would depend on the instance).
A test in the build (§I, S3) holds the door's constant equal to the pinned version's text, and the
lab checks the tool's screens work under it.

### B.6 The panel's own policy

The panel's `form-action 'self'` (`cmd/panel/security.go:48–56`) gains exactly
`https://<host>:1925`, the one origin the Open form posts to; `connect-src` gains the same origin
for the ping, as it gained 1924's (`cmd/panel/security.go:21`, `:54`). Nothing else changes.

### B.7 Pages the door shows

The door's page (the present `writeDBToolsPage`, `cmd/panel/dbtool_gate.go:1309–1352`) gains words
for the new causes; each page says what happened, who acts and the next step, with a link back to
the panel's Databases page (`:1322`). Words in §G.4:

- the tools session ended (each present cause, `cmd/panel/dbtool_gate.go:1096–1142`, plus: the
  database or the user was deleted, the user's password changed, the subscription was suspended,
  the tool was turned off);
- the instance cannot be reached (the socket refuses or the answer times out);
- the panel restarted (the tools cookie names a session the new process does not know);
- the version differs, the program file differs, a registration refused (§C.6).

One database per browser at a time on 1925: opening another ends the earlier 1925 window, as
1924 holds one tool at a time (`docs/TENANT-ISOLATION.md:1205–1208`). A 1924 window is not ended
by a 1925 Open (different cookies).

---

## C. Control calls

The panel talks to an instance on `/run/celikpanel-dbmanager/<sub>-control.sock`: HTTP/1.1, POST,
`Content-Type: application/json`, connect within 5 s (this includes systemd starting the
instance), answer within 10 s. Routes and shapes are the tool's
(`celikdbmanager/internal/core/control/control.go:41–52`, `:439–596`).

### C.1 Registration, from our side

```json
{
  "binding":       "<32 bytes from crypto/rand, base64url without padding: 43 characters>",
  "panel_session": "<base64url(HMAC-SHA256(K, \"cdm/panel_session\\0\" || token_hash))>",
  "account":       "<base64url(HMAC-SHA256(K, \"cdm/account\\0\" || decimal user id))>",
  "origin":        "https://<host>:1925",
  "return_link":   "https://<host>:<panel port>/databases",
  "language":      "en" | "tr",
  "idle":          <seconds>,
  "life":          <seconds>,
  "driver":        "postgresql" | "mariadb",
  "name":          "<database name>",
  "values":        { ... per engine, below ... },
  "secrets":       { "password": "<the user's stored password>" },
  "databases":     [ "<database name>" ]
}
```

- **binding:** new for every Open; held only in the door's memory with the tools session.
- **panel_session and account:** derived with a key `K` of 32 random bytes made at each panel
  start, kept only in memory. The panel's own lookup key for a session is the SHA-256 of its token
  (`cmd/panel/dbtool_gate.go:180–183`, `cmd/panel/dbtool_jar.go:391`); a keyed HMAC of it is not that
  key, cannot be turned back into it, and means nothing after a restart (when every instance is
  stopped anyway, §C.5). Both fit the tool's rule of 1–128 printable characters
  (`celikdbmanager/internal/core/panel/check.go:21–67`). **Rejected:** the token hash itself (it is
  the panel's lookup key); random values kept in a table (state to keep for nothing).
- **origin:** the host the panel was opened at (`cmd/panel/dbtool_gate.go:360–384`) with port
  1925; the tool requires Host to equal it on every request and Origin on every change
  (`celikdbmanager/internal/core/httpapi/panelway.go:148–173`, `server.go:822–850`).
- **return_link:** the panel's Databases page on the panel's port (as the door's page today,
  `cmd/panel/dbtool_gate.go:1322`).
- **language:** the language of the panel page that minted the pass; the tool takes `en` or `tr`.
- **idle:** the panel's idle setting in minutes (`cmd/panel/panel_sessions.go:53`, `:75`) × 60,
  clamped to the tool's 120–14400 s (`celikdbmanager/internal/core/panel/check.go:21–67`).
- **life:** the shorter of 24 h and the panel session's remaining life, at least 120 s.
- **values, PostgreSQL:** over loopback with the cluster's port, as the panel's own Import connects
  (`cmd/agent/database_import_pgconn.go:79–110`; the port from the target query,
  `cmd/panel/database_tools_handlers.go:177–185`):

  ```json
  { "via": "network", "host": "127.0.0.1", "port": "<cluster port>", "tls": "off",
    "user": "<database user>", "database": "<database name>" }
  ```

- **values, MariaDB:** over the server's socket, since the panel makes its users at `localhost`
  (`cmd/agent/database_access_users.go:234`; socket path `internal/core/removal_traces.go:30`):

  ```json
  { "via": "socket", "socket": "/run/mysqld/mysqld.sock", "user": "<database user>",
    "database": "<database name>" }
  ```

  (field names per the tool's driver forms, `celikdbmanager` postgres and mariadb drivers,
  `driver.go:26`, `:33`, fields `:126–142`).
- **secrets:** the stored password, decrypted only for this call
  (`cmd/panel/database_tools_handlers.go:469–474`) and cleared after it. It never goes to the
  browser, a log or an audit record.

The answer `201 {"connection","idle","life"}` is kept for the record; refusals are mapped in §C.6.

### C.2 Who is opened as

The database's main user by default: the first grant by id, as the target query already chooses
(`cmd/panel/database_tools_handlers.go:177–185`). Each further user's row has its own Open, which
sends that user. A user without a stored password: Open is closed with the reason and the fix next
to it (`cmd/panel/database_tools_handlers.go:469–473` is today's test).

### C.3 The order of one Open

1. Panel page, click: an empty named window is opened in the click and its way back cut, as today
   (`web/src/lib/dbToolsOpen.ts:7`, `:18–47`).
2. The page asks the panel for a pass under the database's route (§H). The panel checks rights,
   the target and the user's stored password, asks the agent `DBManager.Prepare(sub)` (writes
   nothing when the templates exist; starts the two socket units; checks the program's checksum),
   then calls `/v1/about` on the instance (version, §C.6), then mints the pass.
3. The page posts a form `t=<pass>` to `https://<host>:1925/.celikpanel/enter` with the named
   window as target.
4. The door spends the pass, admits, makes the binding, sends `/v1/register`, sets the cookie and
   answers 303 to `/`. A refusal shows the door's page with its state.

### C.4 Ends

Every end of a tools session passes through `endLocked` (`cmd/panel/dbtool_ended.go:87`). For a
1925 session it queues `POST /v1/end {"binding": "..."}` for that subscription's control socket,
sent outside the lock by one worker; a failed send is retried a few times and then left to the
tool's own idle and life limits. The places that end, and the call each makes:

| End (today's code) | Control call |
|---|---|
| Sign-out (`cmd/panel/auth_handlers.go:158`) | `/v1/end-panel-session {"panel_session"}` on each instance that has a binding of it, then `/v1/end` per binding |
| Log in as (`cmd/panel/account_handlers.go:686`), Return (`:767`) | the same, for the session that ends |
| Idle, other sign-in, no panel cookie, refused address (`cmd/panel/dbtool_gate.go:951–1037`) | `/v1/end` |
| Opening another database in the same browser | `/v1/end` for the earlier binding |
| The sweep finds the panel session gone (`cmd/panel/dbtool_jar.go:375–409`) | `/v1/end` |
| New: database or user deleted, user's password changed, subscription suspended or removed | `/v1/end` per binding; for suspend/remove the agent then stops the instance (§D.5) |
| New: the tool turned off | the agent stops every instance; no call needed |

An end call goes only to an instance that has a live binding of this panel process, so it never
starts an idle instance just to end nothing.

### C.5 The panel's start

The panel cannot learn which instances run by connecting (a connection starts the instance). At
start it asks the agent `DBManager.StopInstances`, which stops every `celikpanel-dbmanager@*.service`
and keeps the sockets; the 1925 door answers only after that call returns. Every binding of the old
process is thereby gone with the instances' memory, and the door's "panel restarted" page explains
a window that still holds the old cookie. **Rejected:** `/v1/end-all` on every control socket
(starts every instance); keeping bindings across restarts (a secret on disk for no gain).

### C.6 Failures as D-024 states

Each state names whether it is a verified failure, an unmet prerequisite or an unknown result, who
acts and the next action (D-024, `docs/OPERATION-GUIDANCE.md:37–152`). Polling never starts a
second mutation; a state is read, never re-tried by reading.

| Code | Kind | Detected by | Who acts → next action |
|---|---|---|---|
| `DBM_OFF` | prerequisite | the component is not installed | administrator → turn it on in Components |
| `DBM_NOT_HTTPS` | prerequisite | the panel is not on HTTPS | administrator → open the panel at its HTTPS address |
| `DBM_PORT_IN_USE` / `DBM_PORT_REFUSED` | verified | the door could not bind 1925 / another program owns it | administrator → free the port; the door retries by itself |
| `DBM_STARTING` | progress | Prepare running | nobody → wait; the window opens |
| `DBM_PROGRAM_CHANGED` | verified | the agent's checksum of `/opt/celikpanel/bin/celikdbmanager` differs from the release | administrator → the steps on Services; Open stays closed |
| `DBM_UNITS_CHANGED` | verified | a unit file's seal differs (owner changed it, D-031) | administrator → keep theirs or put back the panel's; never overwritten |
| `DBM_STATIC_ACCOUNT_CONFLICT` | verified | a system account with the instance's user name exists | administrator → the steps on Services |
| `DBM_DID_NOT_START` | verified | connect failed and the agent reads the unit failed (`ActiveState`, `Result`) | administrator → Services shows the last message; try again |
| `DBM_START_UNKNOWN` | unknown | connect timed out, unit state not readable | anyone → try again in a moment; nothing changed |
| `DBM_VERSION_DIFFERS` | verified | `/v1/about` product/version differ from the pin | administrator → the steps on Services |
| `DBM_CONTROL_REFUSED` | verified | the control socket refuses the panel (peer check, permission) | administrator → the steps on Services |
| `DBM_CAP_REACHED` | verified | `409 cap_reached` (`control.go:76–109`; caps `celikdbmanager/internal/core/panel/panel.go:40–42`) | the person → close another tool window |
| `DBM_PASSWORD_REFUSED` | verified | needs the tool's sign-in at registration (§I, S0) | customer or administrator → set a new password for the user |
| `DBM_NO_PASSWORD_CHECK` | unknown | the pinned tool does not check at registration | nobody now; the tool's own screen shows a refused sign-in |
| `DBM_PRIVILEGED_USER` | verified | needs the tool's code | the person → open as the database's own user |
| `DBM_TOO_MANY_CONNECTIONS` | verified | needs the tool's code | the person → close another program on this database, or wait |
| `DBM_ENGINE_DOWN` | verified | the agent reads the engine's unit stopped | administrator → start it on Services |
| `DBM_INTERNAL` | unknown | `500 internal`, malformed answer | anyone → try again; Services keeps the panel's log line |

The present door reasons stay for every admission refusal.

**What the panel needs from the tool** (§I, S0): distinct codes at registration for a refused
password, a privileged user and too many connections, which means a database sign-in at
registration (today the tool signs in later, `control.go:439–506`); exit when idle; one database
connection per sign-in; the panel way working under `PrivatePIDs=`.

---

## D. Units

The repository writes no socket units today: the agent writes service units for uploaded programs
(`cmd/agent/runtime_apps.go:402`) and only reads distribution sockets. The agent learns: to render
template socket and service units with directives gated per host systemd version (the way of
`internal/sitesandbox/directives.go:85–95`, `:142–265`), to seal them so owner changes are detected
(D-031), and to start and stop template instances.

### D.1 Choice: templates, one set per server

Three template units and a slice, written once when the tool is turned on, removed when it is
turned off; instances are named by the subscription's id (`%i`). **Rejected:** files written per
subscription (more files to keep in step, more seals, nothing gained); `[Install]` sections
(nothing should start at boot; Prepare starts sockets on the first Open after a boot).

```ini
# /etc/systemd/system/celikpanel-dbmanager-http@.socket
[Unit]
Description=CelikPanel database tool, web socket of subscription %i
PartOf=celikpanel-dbmanager@%i.service

[Socket]
ListenStream=/run/celikpanel-dbmanager/%i-http.sock
FileDescriptorName=http
Service=celikpanel-dbmanager@%i.service
SocketUser=celikpanel
SocketGroup=celikpanel
SocketMode=0600
DirectoryMode=0755
RemoveOnStop=yes
Accept=no
```

```ini
# /etc/systemd/system/celikpanel-dbmanager-control@.socket
[Unit]
Description=CelikPanel database tool, control socket of subscription %i
PartOf=celikpanel-dbmanager@%i.service

[Socket]
ListenStream=/run/celikpanel-dbmanager/%i-control.sock
FileDescriptorName=control
Service=celikpanel-dbmanager@%i.service
SocketUser=celikpanel
SocketGroup=celikpanel
SocketMode=0600
DirectoryMode=0755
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
Slice=celikpanel-dbmanager.slice
DynamicUser=yes
User=celikpanel-dbm-%i
Environment=GOMEMLIMIT=200MiB
MemoryMax=256M
MemorySwapMax=0
TasksMax=64
LimitCORE=0
UMask=0077
NoNewPrivileges=yes
CapabilityBoundingSet=
AmbientCapabilities=
ProtectSystem=strict
ProtectHome=yes
PrivateTmp=yes
PrivateDevices=yes
PrivateIPC=yes
ProtectKernelTunables=yes
ProtectKernelModules=yes
ProtectKernelLogs=yes
ProtectClock=yes
ProtectHostname=yes
ProtectProc=invisible
ProcSubset=pid
RestrictNamespaces=yes
RestrictSUIDSGID=yes
RestrictRealtime=yes
LockPersonality=yes
MemoryDenyWriteExecute=yes
RemoveIPC=yes
KeyringMode=private
SystemCallArchitectures=native
SystemCallFilter=@system-service
SystemCallFilter=<the sandbox's deny list, internal/sitesandbox/directives.go:64>
RestrictAddressFamilies=AF_UNIX AF_INET AF_INET6
IPAddressDeny=any
IPAddressAllow=localhost
SocketBindDeny=any
NoExecPaths=/
ExecPaths=/opt/celikpanel/bin/celikdbmanager
InaccessiblePaths=-/etc/celikpanel -/var/lib/celikpanel -/var/lib/celikpanel-agent-private
InaccessiblePaths=-/run/celikpanel -/var/backups/celikpanel -<the hosting base directory>
# systemd 257 and later only:
PrivatePIDs=yes
ProtectControlGroups=strict
# systemd before 257 instead:
# ProtectControlGroups=yes
```

```ini
# /etc/systemd/system/celikpanel-dbmanager.slice
[Unit]
Description=CelikPanel database tool instances

[Slice]
MemoryMax=25%
TasksMax=1024
```

### D.2 Directive reasons

- `-panel -panel-user celikpanel`: the tool's panel way (`celikdbmanager/cmd/celikdbmanager/main.go:33–43`,
  `:130–140`); it finds the two sockets by name (`celikdbmanager/internal/app/panelway.go:47–48`,
  `panelway_linux.go:212–233`, `:280–303`) and allows only the uid of `celikpanel`
  (`panelway_linux.go:146–163`), the panel's account (`deploy/systemd/celikpanel-panel.service:37–38`).
- Two socket units, not one with two `ListenStream=`: each carries its own `FileDescriptorName=`,
  which is how the tool tells `http` from `control`; `Accept=no` hands both listening sockets to
  one process.
- `SocketUser=celikpanel`, mode 0600: only the panel's account may connect. **Rejected:** a group
  with mode 0660. The panel's group `celikpanel` (`install.sh:2640–2643`) also holds the agent's
  process group (`deploy/systemd/celikpanel-agent.service:39–44`) and is the group the instance must
  never be in; a new group would be one more thing to keep empty. The tool's `SO_PEERCRED` check
  stands behind the mode either way.
- `DynamicUser=yes` with `User=celikpanel-dbm-%i`: a different uid per instance, allocated by
  systemd, never in any group of the panel, released when the instance stops. The hyphen keeps the
  name apart from every name the panel makes for sites and database users, which use underscores
  (`cmd/panel/pg_peer_names.go:18–39`), and from the PHP tools' accounts (`celikpanel-phpmyadmin`
  and the like, `cmd/agent/php_tool_pool.go:60–84`). **Rejected:** accounts made by the agent (state
  to make, record and remove per subscription; a stale one survives a failed removal). If a static
  account of that name exists, systemd would use it; Prepare refuses that case
  (`DBM_STATIC_ACCOUNT_CONFLICT`).
- Never `PrivateUsers=`: the tool refuses it (`celikdbmanager/internal/app/panelway_linux.go:172–193`),
  because inside a user namespace the peer's uid cannot be checked.
- Memory and tasks: 256 MiB and 64 tasks per instance (fixed point 6), `GOMEMLIMIT` under the
  hard limit so the Go runtime collects before the kernel kills; the slice caps all instances
  together. `Restart=no`: a crashed instance starts again on the next connection through its
  sockets; the start limit stops a loop.
- Network: loopback only, and no listening socket of its own (`SocketBindDeny=any`); it reaches
  PostgreSQL on 127.0.0.1 and MariaDB through `/run/mysqld/`. `IPAddress*` and `SocketBind*` need
  BPF; the same gating as uploaded programs applies.
- File system: everything read-only, the panel's secrets, state and backups and every site's
  files made inaccessible, execution only of the program itself. `UMask=0077` and `ProcSubset=pid`
  as for uploaded programs (`internal/sitesandbox/directives.go:290`, `:303–308`).
- systemd 255 (Ubuntu 24.04) against 257 (Debian 13): `PrivatePIDs=` and
  `ProtectControlGroups=strict` need 257 (`internal/sitesandbox/directives.go:93–94`); on 255 the
  agent writes `ProtectControlGroups=yes` and leaves `PrivatePIDs=` out. Whether the tool's
  process check accepts its view under `PrivatePIDs=` is a lab item (§M).

### D.3 Agent calls

```
DBManager.Prepare        {subscription}            -> {state, code}
DBManager.Stop           {subscription}            -> {state, code}   (both sockets and the service)
DBManager.StopInstances  {}                        -> {stopped}       (services only; at panel start)
DBManager.State          {subscription?}           -> {units, instances[], seal, program_sha256, code}
DBManager.Install        {}                        -> writes the templates and the slice, daemon-reload
DBManager.Remove         {}                        -> stops every instance, removes the files, daemon-reload
```

Each is a held mutation step, as `ConfigureDBTools` is (`cmd/agent/dbtools_rpc.go:56–76`).

### D.4 A real stop

Stopping only the service leaves the sockets listening, and the next connection starts it again.
A real stop is `systemctl stop celikpanel-dbmanager-http@<sub>.socket
celikpanel-dbmanager-control@<sub>.socket celikpanel-dbmanager@<sub>.service`; `RemoveOnStop=yes`
removes the socket files.

### D.5 When units are written, started and removed

| Event | What happens |
|---|---|
| The tool turned on (Components) | `Install`: templates and slice written, sealed, daemon-reload; firewall 1925 opened |
| First Open of a subscription after a boot or a stop | `Prepare` starts its two sockets; the first connection starts the instance |
| The instance idle | the tool exits by itself (§I, S0); until it can, the panel asks `Stop` some minutes after a subscription's last binding ended |
| Subscription suspended or removed | its bindings end, then `Stop` |
| Panel start | `StopInstances` (services only) |
| Agent start | nothing written; seals checked and a changed file reported |
| Update | the templates are rendered from the new release; a file whose seal differs is kept and named (`DBM_UNITS_CHANGED`); running instances are stopped by the panel's restart |
| Automatic return | the previous release's binary and its templates come back with the bin snapshot and the agent's render |
| The tool turned off | `Remove`: every instance stopped, files removed, daemon-reload; firewall 1925 closed |

### D.6 What the owner sees, and owner independence (D-022)

`systemctl list-units 'celikpanel-dbmanager*'` lists the sockets and instances that run;
`systemctl status celikpanel-dbmanager@<sub>` shows one. The tool is panel automation: no website,
mail, DNS, database, scheduled job or certificate depends on it, and stopping it changes nothing
hosted. If the panel is removed, the three template files and the slice stay inert under
`/etc/systemd/system/` (not enabled, nothing starts them) until removed; the panel's removal steps
gain `systemctl stop 'celikpanel-dbmanager*'`, removing those four files and
`/opt/celikpanel/bin/celikdbmanager`, and `systemctl daemon-reload`. The owner keeps full access to
the databases with the engines' own clients.

---

## E. Delivery

### E.1 Place

In the archive: `bin/celikdbmanager` next to `bin/panel` and `bin/agent` (`Makefile:102–157`, copy
at `:112`, modes at `:133`). On the server: `/opt/celikpanel/bin/celikdbmanager`, mode 0755, owned
by root (`update.sh:20`; fresh install `install.sh:3131–3134`; apply-only publish
`install.sh:2166–2179`).

**Choice:** a new managed slot. The recovery publication swaps the bin directory but follows only
fixed slots (`internal/recoverypublication/publication_linux.go:405–407`, modes `:429`, exchange
`:920`); the program becomes a third slot. This changes the recovery executor's contract (D-025,
P0.3, `docs/RESILIENCE-CONTRACT.md:209`) and needs its checkpoint drill. **Rejected:** a versioned
`libexec` directory (a second place for update, rollback and recovery to learn, for one file).

### E.2 Pin and key in our repository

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
signing_key_sha256=<64 hex of deploy/dbmanager/signing-key.pem>
source=<the tool's public release page for this version>
```

`deploy/dbmanager/signing-key.pem` holds the tool's public signing key. A verifier for their
manifest is copied from their release code with a source note (their procedure:
`celikdbmanager/release/RELEASE.md:48–109`).

### E.3 Release build

`make dist` fetches the pinned archive into a build cache (or uses it if present), then fails on:
an archive checksum other than the pin; a manifest checksum other than the pin; a signature that
does not verify with the pinned key; a key whose checksum differs; a binary that is not a static
linux/amd64 ELF; a missing `LICENSE` or `RELEASE`; a version line other than the pin. It then
places the binary and the licence texts. The CI package job's reproducible double build
(`.github/workflows/ci.yml:650–670`) and signing (`:676–719`) stay; the cache makes both builds
use the same bytes. The publish step's file count (`:773`) does not change: the program is inside
the archive. Nothing is fetched at install time.

### E.4 Licence and notice

`third-party/celikdbmanager/LICENSE` (GPLv3, theirs), `RELEASE` and `SOURCE` (the version, commit
and where the exact source is published), placed in the archive beside the program; a paragraph in
`NOTICE` naming the program, its licence and its source. The panel is under the CELIKBROS
commercial licence; the tool is a separate program run as a separate process. The owner decides the
licence path (§J.3).

### E.5 Update, automatic return, recovery

The update's bin snapshot already copies the whole directory (`update.sh:4328`), and the return
restores it (`rollback.sh:2612–2615` compares panel and agent; it gains the program). The panel's
restart in an update stops instances (§C.5); the agent's render after the update brings the
templates of the new release. A security fix in the tool ships as a CelikPanel release of its own
that changes only the pin (the owner's release pace rule).

---

## F. Turning it on, and the PHP tools' end

**Choice:** a catalogue component of kind tool (`internal/core/managed_services.go:197–206`) whose
program is carried by the panel: installed = its templates are present (the agent's `State`), so
there is one truth, on the server. On by default where MariaDB or PostgreSQL is installed (fresh
setup and the bundles); removable in Components. Firewall 1925 is opened while it is installed and
closed when removed, recorded in `panel_settings` like 1924 (`cmd/panel/dbtool_firewall.go:105`,
`internal/core/managed_services.go:262–273`). This matches the roadmap's "installed from
Components" (`ROADMAP.md:1233–1258`). **Rejected:** part of every install with no off switch (an
administrator who wants no browser tool must be able to say so); off by default (a protection-free
choice nobody makes, and the PHP tools are no longer offered).

The bundles `db.mariadb` and `db.postgresql` become MariaDB + the database tool and PostgreSQL +
the database tool (`docs/DECISIONS.md:2656–2657`); the database tool requires a database engine
(`internal/core/managed_services.go:322–334`).

Services page: one line for the tool ("running for 2 subscriptions" or "waiting for the first
Open"), each failure state of §C.6 with its fix.

**A server that has the PHP tools:**

- nothing is removed; 1924 and its door keep working for them;
- the administrator's Databases card shows one note with the way to remove them in Components
  (§G.5); removal uses the present removal path (`cmd/panel/dbtool_removal.go:54–77`);
- the customers' cards show the new Open; the PHP tools' Open stays on servers that have them,
  under the new one, until they are removed.

**When:** from the release of slice S5 on, the PHP tools are no longer offered for a new install
(their catalogue entries `internal/core/managed_services.go:741–770` become not offered; still
detected and removable). Their door, pool and catalogue code is removed in the first release after
which no supported server can still carry them, proposed at 1.0 (§J.4); the removal path stays
until then. No leftovers, and nothing a running server needs is cut early.

---

## G. Screens and words

Rules: plain words, no technical line for a customer, problem and fix together, one status
sentence at a time, lists refresh by themselves, no browser dialog, EN and TR say the same. The
tool has no settings in the panel beyond on/off in Components (explicit Save there as everywhere).

### G.1 The database card

- Row of a database: **Open** / **Aç** (opens as the main user). Each user row: **Open as
  {user}** / **{user} olarak aç**.
- Card hint (replaces `dbtools.hint`, `web/src/i18n/screens/mailDatabases/en.ts:21`, whose
  sentence about typing the database's password no longer holds):
  - EN: "See and change this database's tables in your browser. The tool opens as the database's
    user; you do not type a password."
  - TR: "Bu veritabanının tablolarını tarayıcınızda görün ve değiştirin. Araç veritabanının
    kullanıcısıyla açılır; parola yazmanız gerekmez."
- Beside Open, once:
  - EN: "Opening a database closes the tool window of the one you opened before."
  - TR: "Bir veritabanını açmak, daha önce açtığınızın araç penceresini kapatır."
- Title key `dbtools.title` becomes EN "Database tool" / TR "Veritabanı aracı" (§J.1).

### G.2 Progress while the window opens (one sentence at a time, in the new window)

1. EN "Opening the database tool…" / TR "Veritabanı aracı açılıyor…"
2. EN "Signing in as {user}…" / TR "{user} olarak giriş yapılıyor…"
3. The tool's screen.

The present link fallback for a blocked window stays (`web/src/lib/dbToolsOpen.ts`).

### G.3 States beside a closed Open (customer / administrator)

| State | Customer (EN · TR) | Administrator (EN · TR) |
|---|---|---|
| No stored password | "This user's password is not stored in the panel, so the tool cannot open as it. Set a new password for the user here; then Open works." · "Bu kullanıcının parolası panelde kayıtlı değil, bu yüzden araç onunla açılamıyor. Kullanıcıya buradan yeni bir parola verin; sonra Aç çalışır." [Set password · Parola ver] | same |
| Tool off | "The database tool is turned off on this server. Your administrator can turn it on." · "Veritabanı aracı bu sunucuda kapalı. Yöneticiniz açabilir." | "The database tool is turned off. Turn it on in Components; then Open works." · "Veritabanı aracı kapalı. Bileşenler'den açın; sonra Aç çalışır." [Components · Bileşenler] |
| Not HTTPS | "The tool opens only at the panel's secure address. Open the panel at its secure address, or ask your administrator." · "Araç yalnız panelin güvenli adresinde açılır. Paneli güvenli adresinden açın ya da yöneticinize sorun." | "The tool opens only when the panel is opened over HTTPS with its certificate. Open the panel at its HTTPS address; then try again." · "Araç yalnız panel sertifikasıyla HTTPS üzerinden açıldığında açılır. Paneli HTTPS adresinden açın; sonra yeniden deneyin." |
| Port in use | "The database tool cannot open right now. Your administrator can see why." · "Veritabanı aracı şu an açılamıyor. Yöneticiniz nedenini görebilir." | "Port 1925, which the tool uses, is taken by another program. Stop that program or free the port; the panel tries again by itself." · "Aracın kullandığı 1925 portunu başka bir program tutuyor. O programı durdurun ya da portu boşaltın; panel kendiliğinden yeniden dener." |
| Did not start | "The database tool did not start. Try again later; your administrator can see why." · "Veritabanı aracı başlamadı. Daha sonra yeniden deneyin; yöneticiniz nedenini görebilir." | "The database tool did not start on this server. Services shows its last message; then try again." · "Veritabanı aracı bu sunucuda başlamadı. Son iletisi Hizmetler'de görünür; sonra yeniden deneyin." |
| Start unknown | "The panel could not tell whether the tool started. Try again in a moment; nothing was changed." · "Panel aracın başlayıp başlamadığını anlayamadı. Biraz sonra yeniden deneyin; hiçbir şey değiştirilmedi." | same |
| Program or version differs | "The database tool cannot open right now. Your administrator can see why." · "Veritabanı aracı şu an açılamıyor. Yöneticiniz nedenini görebilir." | "The database tool on this server is not the one this panel version carries, so the panel does not start it. Services shows the steps; Open stays closed until then." · "Bu sunucudaki veritabanı aracı bu panel sürümünün taşıdığı değil, bu yüzden panel onu başlatmıyor. Adımlar Hizmetler'de; o zamana kadar Aç kapalı kalır." |
| Unit files changed | as above | "The database tool's service files on this server were changed, so the panel leaves them as they are. Keep yours, or put back the panel's; Open stays closed until then." · "Veritabanı aracının hizmet dosyaları bu sunucuda değiştirilmiş, bu yüzden panel onlara dokunmuyor. Sizinkileri tutun ya da panelinkileri geri koyun; o zamana kadar Aç kapalı kalır." [Put back · Geri koy] |
| Password refused | "The database refused this user's stored password. Set a new password for the user here; then Open works." · "Veritabanı bu kullanıcının kayıtlı parolasını kabul etmedi. Kullanıcıya buradan yeni bir parola verin; sonra Aç çalışır." [Set password · Parola ver] | same |
| Privileged user | "The tool does not open as a user with rights over the whole server. Open the database as its own user." · "Araç bütün sunucu üzerinde yetkisi olan bir kullanıcıyla açılmaz. Veritabanını kendi kullanıcısıyla açın." | same |
| Too many connections | "The database has no free connection for this user right now. Close another program that uses it, or try again in a minute." · "Veritabanında bu kullanıcı için şu an boş bağlantı yok. Onu kullanan başka bir programı kapatın ya da bir dakika sonra yeniden deneyin." | same |
| Too many windows | "Too many tool windows are open for this account. Close one of them; then Open works." · "Bu hesap için çok fazla araç penceresi açık. Birini kapatın; sonra Aç çalışır." | same |
| Engine stopped | "The database server is not running. Your administrator can start it." · "Veritabanı sunucusu çalışmıyor. Yöneticiniz başlatabilir." | "{engine} is not running. Start it on Services; then Open works." · "{engine} çalışmıyor. Hizmetler'den başlatın; sonra Aç çalışır." |
| Not reachable / internal | "The panel could not reach the database tool. Try again; if it happens again, tell your administrator." · "Panel veritabanı aracına ulaşamadı. Yeniden deneyin; yine olursa yöneticinize söyleyin." | "The panel could not reach the database tool. Try again; if it happens again, Services shows why." · "Panel veritabanı aracına ulaşamadı. Yeniden deneyin; yine olursa nedeni Hizmetler'de görünür." |

Existing keys reused where they fit: `dbt.importBlockedUser` (`web/src/i18n/dataTools/en.ts:41`)
for the "no user" case; the open/ping keys of the present card.

### G.4 The door's pages (in the tool window)

Every page ends with the link EN "Back to the panel's databases" / TR "Panelin veritabanlarına dön".

- Idle: EN "This tool window was closed after {n} minutes without use. Open the database again
  from the panel." / TR "Bu araç penceresi {n} dakika kullanılmadığı için kapatıldı. Veritabanını
  panelden yeniden açın."
- Signed out, Log in as, Return: the present words (`cmd/panel/dbtool_gate.go:1146–1299`), with
  "phpMyAdmin"/"phpPgAdmin" replaced by the tool's screen name where the 1925 door shows them.
- Another database opened: EN "You opened another database, so this window was closed." / TR
  "Başka bir veritabanı açtınız, bu yüzden bu pencere kapatıldı."
- Database or user deleted: EN "This database or its user was deleted, so this window was
  closed." / TR "Bu veritabanı ya da kullanıcısı silindi, bu yüzden bu pencere kapatıldı."
- Password changed: EN "The user's password was changed, so this window was closed. Open the
  database again from the panel." / TR "Kullanıcının parolası değiştirildi, bu yüzden bu pencere
  kapatıldı. Veritabanını panelden yeniden açın."
- Suspended: EN "This subscription is suspended, so the database tool is closed." / TR "Bu
  abonelik askıya alındı, bu yüzden veritabanı aracı kapalı."
- Turned off: EN "The database tool was turned off on this server." / TR "Veritabanı aracı bu
  sunucuda kapatıldı."
- Panel restarted: EN "The panel was restarted, so this tool window was closed. Open the database
  again from the panel." / TR "Panel yeniden başlatıldı, bu yüzden bu araç penceresi kapatıldı.
  Veritabanını panelden yeniden açın."
- Not reachable: EN "The database tool stopped answering. Open the database again from the panel;
  if it happens again, tell your administrator." / TR "Veritabanı aracı yanıt vermeyi bıraktı.
  Veritabanını panelden yeniden açın; yine olursa yöneticinize söyleyin."
- Registration refused: the sentence of §G.3 for that state.

### G.5 The PHP tools on a server that has them (administrator only)

- EN "phpMyAdmin and phpPgAdmin are still installed on this server. The database tool replaces
  them; remove them in Components when you no longer use them."
- TR "phpMyAdmin ve phpPgAdmin bu sunucuda hâlâ kurulu. Veritabanı aracı onların yerini alır;
  artık kullanmadığınızda Bileşenler'den kaldırın."

(with only the installed one named). A customer reads nothing of it.

### G.6 Components entry

- EN "Database tool — see and change MariaDB and PostgreSQL databases in the browser. It comes
  with the panel; nothing is downloaded."
- TR "Veritabanı aracı — MariaDB ve PostgreSQL veritabanlarını tarayıcıda görün ve değiştirin.
  Panelle birlikte gelir; hiçbir şey indirilmez."

---

## H. Rights, schema, records

**Right.** Opening requires the `databases` right (`cmd/panel/rights_model.go:30`, D-042) through
the domain's route and its scope (`cmd/panel/database_tools_handlers.go:93–96`), and ownership of
the database and user by that domain (`cmd/panel/domain_backup_handlers.go:62–92`). Today's pass
is gated by role and the team-member restriction, not by that right
(`cmd/panel/dbtool_pass.go:11–25`): the new rule is narrower, never wider. Team members stay
refused in the beta, as today (`cmd/panel/middleware.go:605–643`, `:631`, `:633`). An administrator
or a reseller opening a customer's database goes through the same route, as that database's user.

**Schema.** No table, no column, no migration (082 is taken on `feature/program-jit`; if a later
slice ever needs one it takes the next free number). `panel_settings` gains
`dbmanager.firewall_opened` (the 1924 model, `cmd/panel/dbtool_firewall.go:105`). The tools
sessions live in memory as today.

**Audit.** One record per Open, through `auditDetailed` (`cmd/panel/audit.go:61–74`), with the
acting person and the account acted as (`cmd/panel/audit.go:37–46`): action `database_tool_open`,
details `{engine, database, user, outcome}` where outcome is `opened` or a §C.6 code. Never a
password, binding, pass or derived value. Ends are recorded as today's ended causes.

---

## I. Slices and proof

Each slice ships alone; S1–S3 change nothing a customer sees.

| Slice | Content | Needs from the tool | Tests |
|---|---|---|---|
| S0 (theirs) | A signed linux/amd64 release with its public key; the panel-way units proven by them; registration codes for refused password, privileged user, too many connections (sign-in at registration); exit when idle; `.celikpanel/activity` called after input; one connection per sign-in; the panel way under `PrivatePIDs=` | — | theirs |
| S1 Delivery | PIN, key, verifier, `make dist` steps, licence files, the managed slot, update/return/recovery handling | S0's release | build fails on each mismatch of §E.3; the reproducible double build; recovery publication with the third slot; a checkpoint drill (P0.3) |
| S2 Agent | template rendering per systemd version, seals, the `DBManager.*` calls, real stop, static-account check | — | render tables per version; seal kept on owner change; stop leaves no socket; refused static account |
| S3 Door | listener on 1925, enter by POST, routes, header rules, policy constant, control client, ends, start-time stop, D-024 codes; nothing offered on screens | S0's codes | request/response header tables; policy equal to the pin's; pass replay, wrong Origin, wrong host; every end sends its call; restart page |
| S4 Screens | Open per user, states, progress, door pages, Components entry, firewall 1925, rights, audit | — | words EN = TR keys; rights tables (customer, reseller, administrator, team member); list refresh |
| S5 PHP tools' end | not offered on new installs, bundles changed, the removal note | — | catalogue and bundle tables; an existing server keeps 1924 |

**Reviews.** S1, S2 and S3 are the security lane: each gets two independent reviews before it
merges, and S3 a further one after its fix round.

**Lab** on the real pair (Debian 13 / systemd 257 and Ubuntu 24.04 / systemd 255), with the
owner's path (install from the published archive, not a copied binary). It must show:

1. a customer opens MariaDB and PostgreSQL databases as the main user and as a second user; no
   password typed;
2. a customer cannot open another customer's database by any request the screens make;
3. the instance runs under a dynamic uid, not in the `celikpanel` group; the socket files are
   0600 `celikpanel`; another local account is refused;
4. the page policy on 1925 is the door's; no `Set-Cookie` reaches the browser; a 1924 window and a
   1925 window live side by side;
5. sign-out, Log in as, Return, idle, password change, database delete each close the window with
   its page, and the instance ends the binding;
6. a panel restart stops instances and the old window shows the restart page;
7. the instance exits when idle; `systemctl list-units 'celikpanel-dbmanager*'` shows the truth;
8. memory stays under 256 MiB with a large table; tasks under 64;
9. update from the previous release and automatic return keep the right binary;
10. a server with the PHP tools keeps them working and shows the removal note; removing them
    works; a fresh install offers only the tool;
11. the window opens by POST into the named window in current Firefox, Chrome and Safari.

**Not in the beta:** export and import inside the tool; a server-wide view; several databases in
one browser at once; arm64; Arch in the lab; the PHP door's code removal.

---

## J. The owner's decisions

1. **The tool's name on screens.** Recommendation: "Veritabanı aracı / Database tool" on every
   screen, with "CelikDBManager" only in Components' detail and the licence notice. If a product
   name is chosen instead, every sentence of §G changes once, EN and TR.
2. **On by default.** Recommendation: on wherever MariaDB or PostgreSQL is installed, removable in
   Components. If off by default, every new server's Databases card shows the "turned off" state
   until an administrator acts.
3. **The licence of the carried program.** The tool is GPLv3; the panel is commercial.
   Recommendation: carry it as a separate program under GPLv3 and publish its exact source for each
   carried version where the release notes point; if the tool's repository is not to be public, the
   owner as the holder of both grants CelikPanel a separate licence for the carried copy. Either way
   a short legal check before S1 ships.
4. **When existing servers lose port 1924.** Recommendation: the PHP tools are not offered for new
   installs from S5; their door and code are removed at 1.0, with removal offered on the screen
   until then. An earlier date would remove a working tool from servers whose administrators have
   not acted.
5. **A plan item of its own.** Recommendation: no; the `databases` right governs it. A separate
   item would let a plan sell databases without the tool, which adds a choice nobody asked for.

---

## K. Doubts about the fixed points

1. **One database per browser at a time** (from one tools cookie): a person comparing two
   databases must use two browsers. Kept as given; several databases per browser can follow
   after the beta with one cookie holding several bindings.
2. **Ending when idle:** the tool has no idle exit today (§L); until it does, the panel's stop
   after the last binding stands in.
3. **Release, key and date depend on the other project:** S1 cannot start without a signed
   release and a published key; nothing in this plan can be dated before then.
4. **GPL conveying** (§J.3) must be settled before a release carries the program.
5. **A provider's cloud firewall** in front of the server must also allow 1925; the panel cannot
   see it. The card's ping (present behaviour) tells the person that the door is not reachable
   from their browser and names the port; the administrator's sentence says to check the
   provider's firewall.
6. **POST into a named window whose opener was cut** (fixed points 2 and 3 together): browsers
   are expected to keep the window's name, but this needs the browser lab (§I item 11) before S4.
7. **Presence only through `/.celikpanel/activity`:** until the tool's screens call it, a window
   in use would end at the idle limit; this makes S0's call a hard requirement for S4.

---

## L. Where the tool's code differs from its notes

- The local branch is at `2803a2e` (2026-12-06), not the `0044673` the notes name.
- No panel-way unit is committed; the only unit is a stand-alone one with `DynamicUser=yes`
  (`celikdbmanager/release/systemd/celikdbmanager.service:30`) and `PrivateUsers=yes` (`:38`), which
  the panel way refuses. The units "proven on systemd 257" are not in the repository.
- The Host check applies to every request; the Origin check applies only to changing requests,
  together with `X-CDM-Request: 1` (`celikdbmanager/internal/core/httpapi/panelway.go:148–159`,
  `server.go:822–850`).
- The panel way runs until SIGINT/SIGTERM (`celikdbmanager/cmd/celikdbmanager/main.go:130–140`):
  no exit when idle.
- The screens do not call `/.celikpanel/activity` yet (they call the tool's own presence route).
- No signing key file (`release/signing-key.pem` absent), no tag and no release exist; the
  procedure is written (`celikdbmanager/release/RELEASE.md:48–153`).
- Registration does not sign in to the database (`control.go:439–506`): a wrong stored password is
  found only later, inside the tool.

---

## M. What is not established

- Whether `LISTEN_PID` and the tool's process check hold under `PrivatePIDs=` on systemd 257.
- Whether every supported browser posts a form into a named window whose opener was cut.
- Which recovery runtime publishes the bin directory in the first release that carries the
  program (the slot change must reach it in time).
- Whether re-applying the same release repairs a damaged program file (the `DBM_PROGRAM_CHANGED`
  steps depend on it).
- What systemd does on these two versions when a static account with the dynamic name exists
  (the design refuses that case before starting).
- The tool's own memory use and request-body bound.
- The tool's release date.

---

## N. Constitution and resilience contract

Constitution (`ROADMAP.md:7–60`): security and owner authority (separate origin, sandbox, no
engine administrator credentials, owner's unit changes kept); continuity (update and return carry
the program); truthful state (D-024 codes, no polling mutation); simplicity (templates, no schema,
reuse of the present door).

Invariants of `docs/RESILIENCE-CONTRACT.md` touched: 1 (owner authority and working services: the
tool is optional automation, nothing hosted depends on it, `:81`); 3 (stop the unsafe action at its
boundary: the agent's checksum and seal checks before start, `:120`); 4 (every mutation carries a
recovery contract: install/remove/stop are held steps with their undo, `:133`); 5 (recovery
survives the candidate's failure: the bin snapshot and the new managed slot, `:160`). P0 items:
P0.1 and P0.3 (`:207`, `:209`), because the recovery executor gains a slot; the drill is required
before S1 ships. Schema transition: none. Evidence: the lab of §I on both servers.
