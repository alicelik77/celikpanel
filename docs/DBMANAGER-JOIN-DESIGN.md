# CelikDBManager in place of the two PHP database tools — design

*Design record · written 2026-12-06, revised twice the same day after three independent reviews · decision D-050 in [DECISIONS.md](DECISIONS.md)*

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
on its branch `core/first-program` at `2a11d25` (2026-12-06 04:36 +0300).

**Revision of 2026-12-06.** Two independent reviews found a cross-subscription risk in one shared
origin, an enter rule browsers would refuse, a request-header rule that removed a header the tool
needs, a user choice not tied to the database's subscription, ends the panel would not see,
socket-activation behaviour described wrongly, and leftovers after an automatic return. The
planner's decisions on them changed the fixed points where they differ: the door now serves the
tool's screens itself and proxies only the tool's API; every window carries its own key. Each
changed choice keeps the old one under "Rejected" with the reason.

**Second revision of 2026-12-06.** A third review found that the tool would not have installed on
Ubuntu 24.04, that answers without a body would have been refused, that a password could outlive
the stated bound, and that the instances' slice was never applied. The planner's decisions: the
tool installs on every supported system and each address rule is proven by a probe (D.3); a 204
passes (B.5); every end is confirmed or the instance is stopped (C.5); the instances run in a slice
of their own with a fixed limit (D.1); the panel writes the opening form into the new window itself
(C.3); the panel's start retries the stop by itself (C.6); the licence is decided before the slice
that embeds the screens starts, with a new recommendation (§J.3); the target function carries the
suspension and the database server's subscription (C.1); owner changes follow one rule (D.6); four
races have one rule each (D.10); nothing shown comes from an instance's word (B.11); the first
slice runs the real program under the rendered unit (§I).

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
  proxied answer is JSON or an empty 204, `nosniff`, `no-store`, with no redirect;
- shows nothing the instance could choose as the door's own: the link back to the panel, the time
  left and the door's pages come from the door's record, and the screens follow only codes in
  answers the door marks as its own (B.10, B.11);
- refuses service-worker fetches, as the present door does (`cmd/panel/dbtool_gate.go:543–548`);
- gives **every window its own key**, made by the door at enter, held by the screens in memory
  only and sent on every API request; the door chooses the tools session by cookie **and** key, so
  a window can never act with another window's binding;
- requires the screens to clear `window.name` at start, and keeps `Cross-Origin-Opener-Policy:
  same-origin` on every answer, so a script in one window has no way to obtain a reference to
  another window of the same origin and read its key.

| Who is not trusted | What it could try | What stands in the way (choice) |
|---|---|---|
| A customer, against another customer's databases | Open a database or user that is not theirs; reach another subscription's instance | A pass is minted only under the database's own domain route after the domain's ownership, scope and the `databases` right are checked (`cmd/panel/database_tools_handlers.go:93–96`, `cmd/panel/domain_backup_handlers.go:62–92`, `cmd/panel/rights_model.go:30`). One function (C.1) proves in one query that the user is granted on exactly this database and that database, user, domain and database server are of the same subscription, which is not suspended; it runs at the pass, again at enter and in every sweep, and the browser names a user only by an id that function checks. One instance per subscription with its own uid (§D). The database server's grants are the last wall, and for MariaDB the only wall between the user's own databases: the window reaches what the user is granted (C.2). |
| A compromised tool instance | Place script on the tool's origin, read panel secrets or other instances, set cookies, loosen the policy, show a false link or a false door page | An instance serves no page or script: the door serves those, passes only `application/json` answers and empty 204s with `nosniff` and `no-store`, refuses any other answer and any redirect, and drops `Set-Cookie` and every `X-CelikPanel-*` header (B.5). The link back, the time left and the door's codes come only from the door (B.10, B.11). A dynamic uid per instance, never in the panel's group; the sandbox profile generated from the uploaded programs' family (§D.2), in a slice with a fixed limit (D.1); no capabilities. It holds only its own subscription's sign-ins. What it can still do: misuse that subscription's open sign-ins and reach loopback services (D.3, stated plainly). |
| Any site on the Internet | Link a person to a screen file or a door page on 1925 | Cross-site navigations to screen files get the door's start page; a door page tells its cause only to a same-origin navigation (B.3, B.10). |
| Hostile content on 1925 (a rendering flaw in the tool fed by stored data), against the panel on the same host | Same-site requests to the panel's port with the browser's cookies (cookies ignore ports) | The panel's defences today, unchanged: the sign-in proof header on the panel's own port (`cmd/panel/signin_proof.go:77`, `cmd/panel/middleware.go:173–184`); cross-site refusal of `/api/` by fetch metadata (`cmd/panel/signin_cookies.go:342`, `cmd/panel/middleware.go:149`); the Origin check for changes (`cmd/panel/security.go:94–153`); COOP (`cmd/panel/security.go:67`); HttpOnly session cookies (`cmd/panel/signin_cookies.go:39–40`, `:196`, `:211`); on 1925 itself `connect-src 'self'`. These are the defences the 1924 door relies on (`docs/TENANT-ISOLATION.md:820–867`). |
| The same content, against another subscription's window in the same browser | Use another window's binding | The per-window key (B.9), `window.name` cleared, COOP, no service worker, no instance-served script, `no-store` on every API answer. |
| An administrator's browser opening a customer's database | Content of the customer's database acting in the administrator's browser | The above; the administrator opens as the database's own user, never with the engine administrator's credentials (fixed point 5), so the window holds no more power than the customer's own. |
| Any local account on the server | Connect to an instance's sockets, list instances | Socket files mode 0600 owned by the panel's account, directory 0711 (§D.1); the tool checks every connection's peer uid with `SO_PEERCRED` against the panel's account (`celikdbmanager/internal/app/panelway_linux.go:489–509`). The lab proves it as a site's account and from inside a sandboxed site program (§I). |
| A stale binding | Use, or keep in memory, a sign-in after its window ended | The binding never reaches the browser. Every end goes through one place and queues the tool's end call, which is repeated until the tool confirms it; an end that stays unconfirmed, or an instance whose control calls time out, has its instance stopped by the agent (C.5). A door timer sweeps every 1925 window every 30 s, re-checks its panel session, the licence, the address list and the account's suspension, and re-runs the target function (C.5); the record is made before the registration, and a registration whose result is unknown is followed by an end call the tool remembers (C.3). C.5 gives the longest time a password can stay in an instance's memory in each failure case. |
| A replayed pass | Redeem a pass twice, or in another browser | Unchanged: 32 random bytes, kept hashed, single use, 60 s, bound to the panel session, user, tool and host, spent before anything else is decided, redeemed only with the cookie of the session it was made for (`cmd/panel/dbtool_gate.go:82`, `:186–225`, `:732–753`). New: it travels in a POST body, never in an address. |
| A copy of the browser's cookies used from the person's own address | A signed-in database window without a password | The same accepted limit as the 1924 door today (`docs/TENANT-ISOLATION.md:841–843`); on 1925 it also needs a window key. The address the browser's history keeps holds only a one-time value, spent by the screens' first request; the working key never leaves the window's memory (B.9). |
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
    Origin: absent, "null", or exactly https://<host>:<port> for one of the panel's ports
            (panelFirewallPorts(), as the ping does); any other value refused
    Sec-Fetch-Site: same-site or absent; Sec-Fetch-Mode: navigate; Sec-Fetch-Dest: document
    -> the pass is taken (spent) first; full admission; target re-checked (C.1); window record
       made (state "registering"); /v1/about; /v1/register; record re-checked (C.3);
       303 Location: /#k=<one-time value>; an existing cookie is kept only when the door made
       it for this same panel session, otherwise it is replaced
POST /.celikpanel/window
    from the screens at start; Sec-Fetch-Site same-origin; X-CDM-Window: <one-time value>
    -> the one-time value is spent; 200, X-CDM-Window: <working key>, the door's JSON (B.11);
       a one-time value shown twice, or not spent within 60 s, ends its window
POST /.celikpanel/activity
    from the screens after the person's input; Sec-Fetch-Site same-origin; X-CDM-Window
    -> admitted as use; the window's clock touched; the door then sends /v1/touch for the
       window's binding on the control socket (C.4); 200 with the door's JSON (B.11)
GET /.celikpanel/state                X-CDM-Window; never counts as use; the door's JSON (B.11)
GET /.celikpanel/back                 303 to the panel's Databases page (B.11)
GET|HEAD /.celikpanel/ping            the card's reachability check (dbtool_gate.go:691-715)
GET /.celikpanel/ended?c=<code>       the door's page for that code (B.10)
any other /.celikpanel/...            the door's 404 page
/api/v1/presence                      refused: presence goes only through the door's route
/api/v1/...                           window key required; GET, POST, PUT and DELETE only;
                                      admitted (use only when the door says so); proxied to
                                      the window's instance (B.4, B.5)
GET|HEAD anything else                a screen file from the pinned release, or the screens'
                                      index.html for an unknown path; no instance is asked; a
                                      request with Sec-Fetch-Site cross-site gets the door's
                                      start page instead
```

Every answer the door writes itself under `/.celikpanel/` and `/api/v1/` carries
`X-CelikPanel-Door: 1`; no answer from an instance can carry it (B.5).

**Who may fetch the screens.** The screen files are the pinned release's and hold nothing of any
person, so a same-origin or same-site request, or one with no fetch metadata (an address typed in),
gets them; without a window key they show only the door's "open the database from the panel"
page. A cross-site request gets the door's start page, so a link on another site cannot run the
screens with an address it chose. That the screens and their version can be read by anyone who
reaches the port is accepted: the version is also in the panel's own release notes.

**Enter.** Browsers send `Origin: null` on this POST: the panel's pages carry
`Referrer-Policy: no-referrer` (`cmd/panel/security.go:62`), and for a non-CORS, non-GET request
that policy makes the serialized origin `null` (the Fetch standard; the tool's own comment says the
same, `celikdbmanager/internal/core/httpapi/server.go:833–837`). Accepting `null` or no Origin
costs nothing: a forged enter can only spend a pass the attacker cannot obtain, and a pass is
redeemed only by the browser whose panel cookie matches the pass's session
(`cmd/panel/dbtool_gate.go:748–753`), so an attacker cannot make a victim redeem the attacker's own
pass either. The navigation metadata confirms a top-level form navigation. A real Origin is
accepted for any of the panel's ports (`panelFirewallPorts()`, used the same way by the ping at
`cmd/panel/dbtool_gate.go:707`), because the panel answers on more than one. An existing
`__Host-celikpanel_dbm` cookie is kept only when the door's record for it names this same panel
session; any other value (left from an earlier sign-in, or set by a script on another port of the
host) is replaced, so a window set never spans two panel sessions. **Rejected:** requiring the
panel's Origin (every Open would be refused); a referrer policy for the form page alone (more parts
for nothing gained); `Clear-Site-Data: "cache"` at every enter (every API answer is `no-store`
and the screen files are the pinned release, so it only cost time).

**Fallback when the window could not be opened.** The card shows one button, "Open the database
tool", whose second click submits a POST form on the panel page with `target="_blank"`; a click
on a submit button may open a window, and the pass never goes into an address. The card asks for
the button's pass when it shows the button; when that pass is 50 seconds old the button gives way
to the card's ordinary Open, so no pass is minted while nobody acts. **Rejected:** the present
link with the pass (`web/src/lib/dbToolsOpen.ts`, `cmd/panel/dbtool_pass.go:140`).

### B.4 The request on its way to an instance: allowlist

Only these headers pass, each for a reason:

| Header | Why it passes |
|---|---|
| `Host` | the tool holds a request naming a live sign-in to its registered host and port (`celikdbmanager/internal/core/httpapi/panelway.go:136–159`) |
| `Origin` | the tool checks it on every changing request (`server.go:826–857`) |
| `Content-Type`, `Content-Length` | the tool requires JSON for changes; the body's length |
| `Accept`, `Accept-Language` | the screens send JSON `Accept`; texts follow the language |
| `Sec-Fetch-Site`, `Sec-Fetch-Mode`, `Sec-Fetch-Dest` | the tool checks `Sec-Fetch-Site` on changes |
| `X-CDM-Request` | only when its value is exactly `1`; the tool refuses a change without it (`server.go:849–851`); the screens send it on every non-GET request (`celikdbmanager/web/src/lib/api.ts:183–192`) |

Conditional-request headers (`If-None-Match`, `If-Modified-Since` and the rest) are not forwarded:
every API answer is `no-store`, the screens fetch with `cache: 'no-store'` (`api.ts:184`), and a
`304` would carry no body and no type. Everything else is dropped, including `Cookie`, `Authorization`, `Forwarded`, every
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

- Allowed only under `/api/v1/`, and only two shapes: a `204` with no body (no `Content-Type`, no
  `Content-Length` other than `0`), or any other status with `application/json` (with
  `charset=utf-8` at most). Every other answer (a body of another type, a body without a type, a
  `204` with a body, any `1xx` other than the transport's own, any `3xx` including `304`) is
  refused with the door's own JSON error, marked as the door's (B.3), and the screens show the
  door's page.
- Headers kept: `Content-Type`, `Content-Length`, `Vary`, `Content-Language`, `Retry-After`,
  `Allow`, `Date`. Everything else is dropped, `Set-Cookie`, `ETag`, `Content-Encoding` and every
  `X-CelikPanel-*` included.
- The door writes `X-Content-Type-Options: nosniff`, `Cache-Control: no-store` (overwriting any
  value) and the policy headers of B.7.

**The answers the screens need, read from the tool's code** (`celikdbmanager/internal/core/httpapi`):

| Answer | Where | Passes |
|---|---|---|
| `200`/`201` JSON | every route's result (`wire.go:289–302`) | yes |
| `204`, no body, no type (`wire.go:309`) | closing a connection (`routes.go:327`), stopping an activity entry (`:926`), closing a console (`:989`), stopping a console's run (`:1032`); presence (`:150`) is the door's own route | yes |
| `4xx`/`5xx` JSON error, `Retry-After` on `429` | every refusal (`wire.go:328–512`, `Retry-After` at `:347–360`, `:446–449`), an unknown `/api/` path or method (`routes.go:93–95`), no live sign-in: `401 sign_in_required` (`wire.go:495–496`) | yes |
| `HEAD` | the screens never send it (their methods are GET, POST, PUT, DELETE, `api.ts:119`) | refused by the door with its own `405` |
| a result download | none: the tool's API has no answer of another type; Export and Import stay the panel's pages (fixed point 8) | — |

A header table test holds each line: a `204` passes, a `204` with a body, a `3xx`, a `304` and a
text body are refused.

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

At enter the door makes a one-time value (32 random bytes, kept hashed) and puts it in the 303's
fragment (`/#k=<value>`; a fragment never reaches a server or a log). The screens remove it from
the address and, as their first request, send it to `POST /.celikpanel/window`; the door spends it
and answers with the working window key (32 random bytes, kept hashed) in the `X-CDM-Window`
header. The screens keep that key in memory only and send it as `X-CDM-Window` on every
`/api/v1/` and `/.celikpanel/` request. The door checks it against the browser's window set; the
tool never sees it. A browser records the address it navigated to, fragment included, before the
screens can remove it, and history may be copied to other devices: what it keeps is a value
already spent. A one-time value not spent within 60 seconds, or shown a second time, ends its
window (the second showing means someone else holds it). **Rejected:** the working key in the
fragment (it would stay usable in the browser's history).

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

The screens navigate to `/.celikpanel/ended?c=<code>` when an answer marked as the door's
(`X-CelikPanel-Door: 1`, B.3) carries a door code; an error from an instance that copies a door
code is shown as the tool's own error, never followed. The door renders the page for the code (it
never echoes text from the address), and names the cause only to a request with
`Sec-Fetch-Site: same-origin`, the screens' own navigation; any other request gets the generic
"open the database again from the panel" page, as the present door tells a cause only to the
holder of its cookie (`cmd/panel/dbtool_gate.go:937–943`). The page
(`cmd/panel/dbtool_gate.go:1309–1352`) says what happened, who acts and the next step, with a link
back to the panel's Databases page (`:1322`). Words in §G.4.

### B.11 What the screens show comes from the door

Two things the screens show could mislead if an instance chose them: the way back to the panel
and the time left. Both come from the door's record of the window, never from an instance's JSON.

- **The way back.** The screens' "Back to the panel" is the fixed same-origin address
  `/.celikpanel/back`; the door answers it with a 303 to `https://<host>:<port>/databases`, where
  the port is the panel port recorded for the browser's window set at its first enter (the
  Origin's port when one was sent, otherwise the panel's first port). The `return_link` the
  instance's state carries (`celikdbmanager/internal/core/httpapi/panelway.go:181–191`) is never
  used by the screens.
- **The time left.** `POST /.celikpanel/window`, `POST /.celikpanel/activity` and
  `GET /.celikpanel/state` answer with the door's own JSON:
  `{"idle_seconds_left": n, "idle_minutes": m, "life_seconds_left": l}`. The screens count down
  from it on their own clock, read `/.celikpanel/state` again before they warn, and show the warning
  "This window closes in 2 minutes without use" two minutes before the door's end, so the warning
  always comes before the door ends the window. They never take the time from the tool's
  `/api/v1/state`, whose idle is the registered backstop (C.4), 120 seconds later than the door's.
  **Rejected:** the screens polling the instance for the time left (the warning would come two
  minutes late, after the door had already ended the window).

---

## C. Opening, control calls and ends

### C.1 The target function

One function, `dbManagerTarget(caller, place, databaseID, userID)`, answers in one query, and
only when every condition holds. `place` is either the database's domain (the card under a site)
or, for a database whose domain was deleted, its database server (H). The query, as text:

```sql
SELECT d.id, d.name, u.id, u.username, u.password, ds.id, dst.name, ds.port
  FROM databases_v2 d
  JOIN subscriptions s           ON s.id = d.subscription_id
  JOIN database_servers ds       ON ds.id = d.server_id
  JOIN database_server_types dst ON dst.id = ds.type_id
  JOIN database_user_grants g    ON g.database_id = d.id
  JOIN database_users u          ON u.id = g.user_id
  LEFT JOIN domains dm           ON dm.id = d.domain_id
 WHERE d.id = :database
   AND (   (:domain > 0 AND d.domain_id = :domain AND dm.subscription_id = d.subscription_id)
        OR (:domain = 0 AND d.domain_id IS NULL AND d.server_id = :server))
   AND s.status = 'active'
   AND ds.subscription_id = d.subscription_id
   AND u.subscription_id  = d.subscription_id
   AND u.server_id        = d.server_id
   AND (:user = 0 OR u.id = :user)
   AND <ds is this server's local default engine of its type>
 ORDER BY g.id LIMIT 1
```

- `s.status = 'active'` refuses a suspended or an expired subscription for every caller,
  administrators included: the suspension writes that column (`cmd/panel/suspension_state.go:287`;
  the values, `internal/db/migrations/001_full_schema.sql:28`), and the admission's own suspension
  check does not apply to an administrator (`cmd/panel/middleware.go:428`).
- `ds.subscription_id = d.subscription_id` is the condition today's `databaseIdentity` already
  makes (`cmd/panel/domain_backup_handlers.go:81–92`); `database_servers` rows belong to one
  subscription (`internal/db/migrations/001_full_schema.sql:211–226`).
- The engine's name comes from `database_server_types` (`dst.name`), as `databaseIdentity` reads
  it.

The caller's rights on the place are checked first by the route (H). `:user = 0` picks the main
user (the first grant by id, as today, `cmd/panel/database_tools_handlers.go:177–185`); a named user
comes only as an id from that database's grant list. If the chosen user has no stored password the
answer says so and Open is closed with the fix (G.3); the function never silently picks another
user.

**When it runs:** when the pass is made, again at enter, and in every door sweep (every 30 s,
C.5), for each live window. It does not run per proxied request or per screen file: a screen file
is served without any window being named (B.3), and a proxied request is decided by the window key
and the window's record. At enter the window record keeps `HMAC-SHA256(K, sealed password value)`;
the sweep compares the value the function returns with it in memory, never decrypts it, and ends
the window when it differs (cause "password changed").

**A password changed outside the panel** (by the server's owner in the engine, by a program's own
installer, by a restore of the engine's data) is not seen by the panel: the stored value stays the
same, so the function still answers and the open window keeps its engine session, which the engine
does not close on a password change. It is found only when the engine refuses the stored password:
at the next Open, as `DBM_PASSWORD_REFUSED` (C.7) with its fix beside the closed Open (G.3); inside
an open window, when the tool opens a new connection, as the tool's own "the database refused the
sign-in" with "Open the database again from the panel" (S0).

Tests: a crafted grant row across subscriptions or database servers is refused, for the main user
and a named user; a suspended and an expired subscription are refused to an administrator; a
database server row of another subscription is refused. Today the user's query has no such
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
  { "via": "socket", "socket": "<the engine's configured socket>", "user": "<database user>" }
  ```

  The socket is the one the server's owner configured, not a fixed path: `Prepare` (D.4) reads it
  read-only from the engine's configuration (the `socket` setting of its server group, as the
  engine's own `my_print_defaults mysqld` prints it) and returns it to the door; with no
  setting it is the distribution's default, `/run/mysqld/mysqld.sock` on the supported systems
  (`internal/core/removal_traces.go:30` lists it). A socket that is not there, or that lies under
  a path the instance's sandbox hides (D.2), is a stated mismatch (`DBM_ENGINE_SOCKET`, C.7)
  rather than a failed connect.

- **What the registration can and cannot limit.** `databases` is for display only
  (`celikdbmanager/internal/core/panel/panel.go:156–157`). For MariaDB the window reaches every
  database the user is granted; a user the customer shares across several of their databases
  reaches all of them, as it would in any client. For PostgreSQL the connection names one
  database, and the engine's CONNECT privilege decides any other. The user's own grants are the
  wall; the registration is not.
- `secrets.password` is decrypted only for this call (as the import does,
  `cmd/panel/database_tools_handlers.go:474`) and not kept after it; never sent to a browser, a log
  or an audit record. Go strings cannot be cleared, so the registration's body is written by the
  door into one byte slice, sent, and cleared; the decrypted value itself is not kept in any record.

### C.3 The order of one Open

1. Panel page, click: an empty window is opened in the click, as today, and its way back to the
   panel page is cut (`web/src/lib/dbToolsOpen.ts:6–7`); the page keeps its own reference to it.
   While the window is still the empty `about:blank` document it has the panel's origin, so the
   page writes into that document itself, with DOM calls from the panel's own script (no script
   runs in the window): the sentence "Opening the database tool…" (G.2).
2. The page asks for a pass under the database's route with an optional user id (H). The panel
   checks rights and runs the target function, asks the agent `DBManager.Prepare(sub)` (D.4), and
   mints the pass. No instance is started here. The page replaces the window's sentence with
   "Signing in as {user}…".
3. The page builds, in the window's own document, a form with `method="post"`,
   `action="https://<host>:1925/.celikpanel/enter"` and one hidden field `t`, and calls its
   `submit()` there. The form navigates its own window: nothing is posted into a named window from
   another document, no window name is looked up, and no new window is opened outside the click.
   The window keeps showing the sentence until the door's answer arrives.
4. The door spends the pass, admits, re-runs the target function, and **makes the window record
   first** (state "registering", holding the binding), then asks `/v1/about` (version; one total
   deadline of 15 s: connect, write, read, which covers a cold start) and sends `/v1/register`
   (one total deadline of 20 s). The tool bounds its own database sign-in at registration at
   10 s (S0), so the door's deadline is the longer one: a registration the door gives up on is
   one the tool was still starting, not one still signing in.
5. After the answer it re-checks the record. If the record ended meanwhile, or the answer is a
   timeout, a reset or unreadable (the result is unknown), it queues `/v1/end` for that binding.
   The tool remembers a binding an end named while no sign-in had it, and refuses a registration
   with that binding when it arrives later (S0); so no registration can outlive its record, even
   one still on its way. On success the door answers 303 with the one-time value (B.9).

**Against the page policies.** The empty window inherits the panel's policy container: its
`Content-Security-Policy` (`cmd/panel/security.go:48–56`), whose `form-action` gains exactly the
1925 origin (B.8), and its `Referrer-Policy: no-referrer` (`:62`), so the POST carries
`Origin: null` and the initiator is the panel's origin (`Sec-Fetch-Site: same-site`), which B.3
accepts. The panel's `script-src 'self'` is not touched: the page's own script builds the form.
The door's answer, and the screens after it, carry `Cross-Origin-Opener-Policy: same-origin`
(B.7), so the window moves to a browsing-context group of its own and the panel's reference sees it
closed. The fallback (B.3) posts from the panel page itself with `target="_blank"`, under the same
`form-action`.

**What the lab's browser check must show** (current Firefox, Chrome and Safari): the window opens
in the click with no popup prompt and shows each sentence; the POST carries `Origin: null` (or
none) and `Sec-Fetch-Site: same-site`; after the answer the panel's reference reads `closed` and
the tool's window has no `opener`; with pop-ups blocked the card shows the fallback button, whose
click opens the tool; the browser's history holds only the spent one-time value.

**Rejected:** posting into a named window from the panel page (it depends on the browser finding
the window by name, which a cut opener and a browsing-context group change can defeat, and the
person would see an empty window for the whole wait).

### C.4 One clock: the door's

The door owns the idle clock. The screens report activity only to `/.celikpanel/activity`; the door
admits it, touches the window, and then sends `POST /v1/touch {"binding"}` on the instance's
control socket (S0), under the control calls' deadline of 15 s. The browser's own calls to the
tool's presence route are refused (B.3). **Rejected:** the door posting to the tool's HTTP
presence route (it would have to make up a browser's `Origin`, `Sec-Fetch-Site` and
`X-CDM-Request` to pass the tool's checks on changing requests, `server.go:826–857`).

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
it reads the panel session row by its hash, as `dbtool_jar.go:391` does, and decides by the table
of admission refusals below: the row gone, expired or idle; the window's own idle or life past; the
licence (`panelLicenseStatus`, `cmd/panel/license.go:303`, read as `allowLicensedPanel` reads it,
`:279–300`); the administrators' address list for the address recorded at enter
(`adminSessionAddressAllowed`, `cmd/panel/panel_sessions.go:242`); the acting account's suspension
(`accountServiceSuspension`, `cmd/panel/suspension_handlers.go:771`); and the target function
(ownership, grant, right, the subscription's suspension, the stored password's HMAC, C.1).

**Every end is confirmed.** Each end queues `POST /v1/end {"binding"}` for that subscription's
control socket, sent outside the lock by one worker. It is confirmed when the tool answers
`{"ended": 1}`, or `{"ended": 0}` with the binding remembered (S0: the tool keeps a binding an end
named while no sign-in had it, and refuses a later registration with it). An end without a
confirming answer (a timeout, a reset, an error) is sent again, three times over about a minute.
When it is still not confirmed, the door asks the agent to `Stop` that subscription (D.4): the
instance and everything in its memory go. That stop ends every window of that subscription, and
each of them shows the page "stopped to close a window safely" (G.4). If the agent cannot be
reached either, the subscription is marked "stop pending": its Opens are refused with
`DBM_STOP_PENDING` and the door asks the agent again every 30 seconds until the stop succeeds;
Services shows it.

**A hung instance.** When two control calls in a row to an instance that has live windows time
out (an end, a touch or `/v1/about`, each under its 15 s deadline), the door asks the agent to
`Stop` that subscription at once, with the same page in its windows. A proxied request that takes
long is not a sign of a hang (a long statement may run up to the 300 s bound, B.6); the control
socket answers beside it.

**Admission refusals.** The present door ends a tools session only on `401`
(`cmd/panel/dbtool_gate.go:1024–1034`). The 1925 door decides each refusal it meets, on a request
or in the sweep, by this table:

| Refusal (present code, `cmd/panel/dbtool_gate.go:1069–1093`) | The window | Why |
|---|---|---|
| panel session over or idle (`401`) | ends at once | as today |
| licence required (`license_required`) | ends at once | without a licence the panel's own screens are closed (AGENTS.md, 23 November 2026) |
| licence or sign-in status cannot be read (`503`: verification or status unavailable) | stays refused: no request reaches the instance, the screens show the door's "the panel cannot check right now" page; it ends when the window's idle passes, since refused requests are not use | unknown is not a refusal (D-024): it may clear within seconds |
| account or subscription suspended | ends at once (the subscription's instance is stopped too, D.7) | a suspension is a decision |
| address not on the administrators' list (`PANEL_ACCESS_ADDRESS_NOT_ALLOWED`) | ends at once | the administrator's own setting; reopening from a listed address costs one click |
| team member (`errCodeAdditionalUserScope`) | ends at once | cannot arise after a pass (H), ended if it does |
| any other refusal (`403`) | ends at once | a refusal the door cannot name is not waited out |

So no window stays refused longer than its idle time, and every window that ends sends its end
call.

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
| The panel stopped cleanly (`systemctl stop`, an update's stop) | the panel's stop path asks the agent for `StopInstances`, best effort, before it exits |
| Idle, life, other sign-in, refused address, window replaced | the door's own checks |

The sweep covers, within 30 s, any writer this list misses whose change the panel's database
shows (a grant, a right, an ownership, a suspension, the stored password's value). A password
changed outside the panel is not such a change (C.1).

**How long a password can stay in an instance's memory after its window ended.** Each row is
bounded by the door's own actions; the tool's own idle clock (window idle + 120 s, ≤ 4 h 2 min,
never past `life`, ≤ 24 h) is a further backstop that applies only while the instance still runs
its own sweep.

| Case | At most |
|---|---|
| Normal: the end call is confirmed | the call's time (seconds) |
| Registration result unknown (the door gave up waiting) | the end is queued at once and the tool remembers the binding, so a registration still on its way is refused when it arrives: the password is held only while that registration runs, within the tool's 10 s bound for its sign-in |
| The end call is not confirmed | three tries over about a minute, then the agent's `Stop`: about one minute and the stop's time |
| Control calls time out while windows exist (instance hung) | two timed-out calls (up to 30 s), then the agent's `Stop` |
| The agent cannot be reached for that stop | until the agent answers: the door asks again every 30 s, Opens of that subscription are refused (`DBM_STOP_PENDING`) and Services says so; a hung instance whose agent is also gone is the one case only a restart of the agent or the server ends |
| A lasting admission refusal (licence, suspension, address list, other) | the window ends at once: as the first row |
| Licence or sign-in status cannot be read | the window does not end while the state is unknown, but no request reaches the instance; it ends at its idle time, then as the first row |
| The panel stops cleanly | the stop path's `StopInstances`: seconds; if that call fails, as the next row |
| The panel crashes | until the panel's next start stops every instance (C.6, retried until it succeeds); if the panel never starts again, the tool's own idle clock |
| The instance is killed (memory, crash) | gone with the process |
| Automatic return to a release before the tool | until the return stops every unit (D.8), before the old panel starts |

### C.6 The panel's start

The panel cannot learn which instances run by connecting (a connection starts one). At start it
asks the agent `DBManager.StopInstances`, which stops every `celikpanel-dbmanager@*.service` and
leaves the sockets listening (no `PartOf=`, §D.1); the door binds only after that returns.
Bindings of the old process vanish with the instances' memory.

**When the stop cannot be done at once.** Every update restarts the agent and then the panel
(`update.sh:4664–4666`, `:4682–4683`), and an owner's restart or a crash restart can meet an agent
that is busy or not yet listening. `StopInstances` is idempotent, so the panel tries it again by
itself, without anyone's action: after 2, 4, 8, 16 and 30 seconds and then every 30 seconds,
until it succeeds. Meanwhile the door stays closed in the state "starting" (`DBM_STARTING`), and
the card says the panel is closing the database tool's earlier instances by itself. If it has not
succeeded after two minutes, the administrator's state becomes `DBM_STOP_FAILED` with the reason
the agent gave (or "the agent does not answer") and the sentence that the panel keeps trying and
opens the tool by itself when the stop succeeds; no restart of the panel is asked for. Reading the
state never repeats the stop: only the panel's own timer does. This is the case of P0.2 ("Agent
unavailable at initial startup and mid-operation … Same operation remains visible; no extra
mutation", `docs/RESILIENCE-CONTRACT.md:208`), named in §N.

**Rejected:** `/v1/end-all` on each control socket (starts every instance); one attempt and a
closed door until someone restarts the panel (the earlier choice: a busy agent during an update
would have left the tool closed until an administrator acted).

### C.7 Failures as D-024 states

Verified failure, unmet prerequisite or unknown result; who acts; the next action
(`docs/OPERATION-GUIDANCE.md:37–152`). Reading a state never repeats an action.

| Code | Kind | Detected by | Who acts → next action |
|---|---|---|---|
| `DBM_OFF` | prerequisite | not installed | administrator → turn it on (F) |
| `DBM_INSTALLING` / `DBM_REMOVING` | prerequisite | `Install` or `Remove` in progress (D.10) | nobody → the state clears when the operation ends; Open is refused meanwhile |
| `DBM_REDUCED_PROTECTION` | verified, not blocking | an address rule the profile needs is not enforced on this server (D.3) | administrator → reads which rule and what it means; Open works; nobody can change it from the panel |
| `DBM_NOT_HTTPS` | prerequisite | panel without TLS | administrator → set `CELIKPANEL_TLS=1` and restart the panel (present words) |
| `DBM_PORT_IN_USE` / `DBM_PORT_SITE` | verified | 1925 taken by another program / recorded for a site | administrator → free it / move the site; the door retries by itself |
| `DBM_NO_PASSWORD` | prerequisite | target function: no stored password | the person → enter the user's current password (G.3) |
| `DBM_PROGRAM_CHANGED` | verified | program checksum differs from the one built into the agent | administrator → Services steps; Open closed |
| `DBM_TEMPLATE_CHANGED` | verified | a sealed template differs from CelikPanel's text (D.6) | administrator → "Take CelikPanel's" or keep it; Open works unless a breaking setting is in it |
| `DBM_BREAKING_SETTING` | verified | an effective setting breaks the tool or its isolation, named with its file (D.6) | the server's owner → removes or changes that setting in that file (or takes CelikPanel's template when the file is one); Open closed until then |
| `DBM_STATIC_ACCOUNT_CONFLICT` | verified | `Prepare`: a static account with the instance's name exists (D.4) | administrator → Services steps |
| `DBM_BUSY` | verified | `Prepare`: the instances' slice has no room for one more instance (D.1) | the person → try again in a few minutes; administrator → Services shows the open tools |
| `DBM_DID_NOT_START` | verified | deadline, reset or refused connect, and the agent reads the units failed (`start-limit-hit`, `exit-code`, `timeout`) | administrator → Services shows the result and last log line; Prepare resets on the next Open |
| `DBM_START_UNKNOWN` | unknown | deadline, reset or refused connect, unit state unreadable | anyone → try again; the panel resets the tool first |
| `DBM_VERSION_DIFFERS` | verified | `/v1/about` product or version differ from the pin | administrator → Services steps |
| `DBM_PANEL_TOOL_DISAGREE` | verified | `422 invalid_field` or `409 binding_in_use` (`control.go:76–109`) | administrator → Services names the field |
| `DBM_CONTROL_REFUSED` | verified | the control socket refuses the panel | administrator → Services steps |
| `DBM_CAP_OWN` | verified | `409 cap_reached`, cap `account` or `panel_session` (`control.go:103–106`) | the person → close some of their tool windows, or sign out of the panel in other browsers |
| `DBM_CAP_ALL` | verified | `409 cap_reached`, cap `all` | the person → try again in a few minutes (not their doing) |
| `DBM_PASSWORD_REFUSED` | verified | the tool's registration code (S0) | the person → enter the current password, or set a new one |
| `DBM_NO_PASSWORD_CHECK` | unknown | the pinned tool does not check at registration | nobody now; the tool's own screen shows a refused sign-in |
| `DBM_PRIVILEGED_USER` | verified | the tool's code (S0) | the person → open as the database's own user |
| `DBM_TOO_MANY_CONNECTIONS` | verified | the tool's code (S0) | the person → stop another program on this database, or wait |
| `DBM_ENGINE_DOWN` | verified | the agent reads the engine unit stopped | administrator → start it on Services |
| `DBM_ENGINE_SOCKET` | verified | the MariaDB socket the engine is configured with is missing or hidden from the sandbox (C.2) | administrator → Services names the path |
| `DBM_RESTARTED` | verified | the door holds a live window and the instance answers `401 sign_in_required` (`wire.go:495–496`), or the unit's last result is a kill | the person → open again; every window of that subscription says so |
| `DBM_STOPPED_FOR_SAFETY` | verified | the door stopped the instance because an end was not confirmed or the instance hung (C.5) | the person → open again; every window of that subscription says so |
| `DBM_STOP_PENDING` | verified | that stop could not yet be done (C.5) | nobody → the panel keeps trying by itself; Opens of that subscription are refused until then; administrator → Services shows why |
| `DBM_STARTING` | prerequisite | the panel's start has not yet stopped the earlier instances (C.6) | nobody → the panel keeps trying by itself |
| `DBM_STOP_FAILED` | verified | the same, after two minutes (C.6) | administrator → Services shows the agent's reason; the panel keeps trying and opens the tool by itself |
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

Three template units and a slice (`celikpanel_dbmanager.slice`, below), written when the tool is turned on, removed when it is turned off; instances are named by the subscription's id (`%i`), which the agent validates as a positive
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
ExecStart=/opt/celikpanel/bin/celikdbmanager -panel -panel-user celikpanel <the bound on large answers in flight, from the pin (S0)>
Sockets=celikpanel-dbmanager-http@%i.socket celikpanel-dbmanager-control@%i.socket
Restart=no
DynamicUser=yes
User=celikpanel-dbm-%i
Environment=GOMEMLIMIT=<pin memory_max_mib × 0.8>MiB GOMAXPROCS=1
# --- generated: internal/sitesandbox, kind dbmanager, for this host's systemd (D.2) ---
# (its first line is Slice=celikpanel_dbmanager.slice)
<the rendered directive lines>
```

```ini
# /etc/systemd/system/celikpanel_dbmanager.slice
[Unit]
Description=CelikPanel database tool instances

[Slice]
MemoryHigh=<0.9 × the slice's MemoryMax>M
MemoryMax=<the slice's figure, below>M
MemorySwapMax=0
TasksMax=512
```

**The slice, and why its figures keep hosted workloads safe.** Every instance runs in
`celikpanel_dbmanager.slice`: the `dbmanager` kind's profile names that slice, so the render
writes `Slice=celikpanel_dbmanager.slice` as its first line (the family's render writes `Slice=`
from the profile, `internal/sitesandbox/directives.go:146`, and `SliceUnit()` gives
`system.slice` to any profile not in a slice of its own, `internal/sitesandbox/sitesandbox.go:130–135`;
the kind adds its own case). The name has no dash: systemd reads a dash in a slice's name as
nesting, which would put the instances one level deeper than every other unit CelikPanel starts;
without it the instances sit at `/celikpanel_dbmanager.slice/<unit>`, depth two, as the site slices
do for the same reason (`internal/sitesandbox/slice.go:20–25`), so any cgroup rule written for
depth two attaches to them unchanged.

- **One instance:** `MemoryMax=` is the pin's `memory_max_mib`, the figure the pinned release
  proves under this unit with the bound on large answers the panel sets (S0 asks for that bound;
  the tool holds up to eight such answers today, `celikdbmanager/internal/core/httpapi/server.go:65–69`,
  and its own comment measures 466–628 MiB of heap for eight at once, `:155–176`). The panel sets
  two, which by the tool's own arithmetic (72 MiB per answer at its peak, `:147–157`) aims at a
  proven figure of at most 256 MiB, the figure the planner had in mind.
- **The slice:** `MemoryMax` = the larger of one instance's `MemoryMax` and 15 % of the server's
  memory, written in MiB by the agent from `MemTotal` at `Install` and at its start (a server
  given more memory gets a new figure, D.7). `MemoryHigh` is 90 % of it, so the kernel reclaims
  inside the slice before it reaches the limit. With 256 MiB per instance:
  - **2 GiB server** (2 048 MiB): 15 % is 307 MiB, so `MemoryMax=307M`, `MemoryHigh=276M`. One
    instance at its peak and several idle ones fit; hosted workloads keep at least 1 741 MiB that
    the tool can never take.
  - **8 GiB server** (8 192 MiB): 15 % is 1 229 MiB, so `MemoryMax=1229M`, `MemoryHigh=1106M`:
    four instances at their peak at once (1 024 MiB) and room for idle ones; hosted workloads keep
    at least 6 963 MiB.
  - `TasksMax=512` on every server: eight instances at their own limit of 64; 1.6 % of 32 768,
    the smallest default ceiling on processes, so hosted workloads keep theirs. Memory, not tasks,
    is what bounds the number of instances.
  - When the slice reaches its `MemoryMax`, the kernel ends a process inside the slice, never
    outside it (a limit on a slice confines its out-of-memory handling to the slice): one instance
    stops, its windows show `DBM_RESTARTED`, hosted workloads are not touched.
- **What an Open shows when the slice is full:** `Prepare` reads the slice's `MemoryCurrent`; when
  it is at or above `MemoryHigh` and the subscription's own instance is not running, nothing is
  started and Open shows `DBM_BUSY` (G.3): the person tries again in a few minutes; the
  administrator's Services line shows how many tools are open and the slice's figure. The check is
  a courtesy, not the wall (two Opens of different subscriptions can pass it together); the
  slice's `MemoryMax` is the wall.

**Rejected:** no `Slice=` line, which left every instance in `system.slice` and the slice empty
(the first revision); `MemoryMax=25%` with `TasksMax=1024` (a quarter of a 2 GiB server for a
management tool, and a percentage that would not stay at least one instance's figure); a dash in
the slice's name (nesting under a `celikpanel.slice` and depth three).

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

| Turned off or changed | Why |
|---|---|
| `Slice=system.slice` or a site's slice (`directives.go:146`) | `Slice=celikpanel_dbmanager.slice`, the kind's own slice with fixed limits (D.1) |
| `IPAddressDeny=`/`IPAddressAllow=` lines placed by the BPF-framework flag (`directives.go:271–273`) | placed by the address-rule probe instead (D.3); the uploaded programs' own rule is not changed |
| `TemporaryFileSystem=<hosting base>:ro` and `BindPaths=` of an app folder (`directives.go:195–196`) | the tool has no folder of its own; the whole hosting base is hidden instead (below) |
| `SocketBindAllow=` of a program port | it listens on nothing of its own: only `SocketBindDeny=any` remains, placed as for programs, by the BPF-framework flag (D.3) |
| `ExecPaths=<app folder> /usr/lib …` (`directives.go:252–253`) | a static program: `ExecPaths=/opt/celikpanel/bin/celikdbmanager` only |
| `AF_NETLINK` in `RestrictAddressFamilies=` (`directives.go:185`) | not needed; on a server with MariaDB and no PostgreSQL also `AF_INET AF_INET6` (D.3) |

What it **adds**: `InaccessiblePaths=` of the family (`directives.go:18–30`: `/run/celikpanel`,
`/run/php`, `/run/php-fpm`, `/etc/celikpanel`, `/var/lib/celikpanel`, `/var/lib/celikpanel-agent`,
`/var/lib/celikpanel-agent-private`, `/var/log/celikpanel`, `/root`, `/opt/celikpanel/toolchains`,
`/var/spool/postfix`) plus `/var/backups/celikpanel`, the hosting base and `/run/dbus` (the system
bus shows every unit's command line, `directives.go:32–41`); where PostgreSQL is installed and the
probe proves the rule enforced, `IPAddressDeny=any` with `IPAddressAllow=localhost` (D.3);
`ProcSubset=pid`.

What it **keeps** from the family (`directives.go:134–280`): `NoNewPrivileges`, `ProtectSystem=strict`,
`ProtectHome`, `PrivateTmp`, `PrivateDevices`, the `Protect*` set, `ProtectProc=invisible`,
`PrivateIPC`, `RestrictSUIDSGID`, `RestrictRealtime`, `RestrictNamespaces`, `LockPersonality`,
`RemoveIPC`, empty capability sets, `SystemCallArchitectures=native`, `@system-service` minus the
deny list (`directives.go:64`), **`SystemCallErrorNumber=EPERM`** (`:184`; without it a filtered call
kills the process), `UMask`, `IPAddressDeny=` of the metadata addresses (`:51–58`; placed by the
same probe, and needless on a server with `AF_UNIX` only),
`LogRateLimit*` (`:199–200`), `MemoryMax=`, `MemorySwapMax=0`, **`CPUQuota=100%`** with
`GOMAXPROCS=1` in the unit (so Go never sizes its threads for every core and stays under
`TasksMax=64`), `TasksMax=64`, `LimitNOFILE`, `LimitCORE=0`, `MemoryDenyWriteExecute`,
`NoExecPaths=/`, and on systemd 257 `PrivatePIDs=yes` and `ProtectControlGroups=strict`, otherwise
`ProtectControlGroups=yes` (`:256–265`, minimums `:85–95`). If the lab shows the tool's handed-socket
check fails under `PrivatePIDs=` (`panelway_linux.go:284–290`), the profile leaves `PrivatePIDs=`
out on 257 too: `ProtectProc=invisible` and the per-instance uid already hide other processes.

`MemoryMax=` is the pin's `memory_max_mib` (E.3), the figure the pinned release proves under such a
unit with the bound on large answers the panel sets (D.1). **Rejected:** 256 MiB with the tool's
present bound of eight large answers: its own comment measures 466–628 MiB of heap at that peak
(`celikdbmanager/internal/core/httpapi/server.go:155–176`), and a limit below the real peak kills
every sign-in of the subscription. Until a release proves a figure, no CelikPanel release offers
the tool (§I S3 waits).

### D.3 What the network rules still allow

- `IPAddressAllow=localhost` with `AF_INET`/`AF_INET6` lets an instance reach every service on the
  server's loopback addresses: shared caches, uploaded programs' local ports, the panel's own port
  (which still requires a sign-in). Sites reach these today too; the pending reach table (R4a) is
  to close it for sites. Until then this is an accepted, stated gap on servers with PostgreSQL.
  When R4a lands, the slice `celikpanel_dbmanager.slice` gets the same cgroup rule, allowing only
  the cluster ports (its depth-two place, D.1, is what lets that rule attach unchanged).
- On a server with MariaDB and no PostgreSQL the profile allows `AF_UNIX` only, so no IP is
  reachable at all and no address rule is needed: the tool's protection there does not depend on
  any BPF support.

**The tool installs on every supported system.** Where PostgreSQL is installed, the instance needs
`AF_INET`/`AF_INET6` and the address rules `IPAddressDeny=any` with `IPAddressAllow=localhost`
(and the family's metadata deny). Those two rules need only the kernel's cgroup eBPF support
(systemd.resource-control(5), `IPAddressAllow=`: "might not be supported … if eBPF control group
support is not enabled in the underlying kernel"); the socket-bind rules (`SocketBind*`) are the
ones built on systemd's BPF framework. The panel's present probe treats both as one, from the
`+BPF_FRAMEWORK` build flag (`internal/sitesandbox/caps.go:16–18`, `:36–37`, `:93`), which Ubuntu
24.04's systemd lacks: our own lab recorded the Ubuntu 24.04 server as "without … BPF support"
(`docs/RELEASE-NOTES-v0.1.0-alpha.159.md:309–310`). So, for the tool's profile only, whether the
address rules are rendered is decided by a probe of those rules themselves:

- **The probe.** At `Install`, at every agent start, and when an engine is installed or removed
  (D.10), the agent opens two TCP listeners of its own, one on `127.0.0.1` and one on one of the
  server's own non-loopback addresses, each on a random free port, and starts one transient
  service with `systemd-run --wait --collect` under a unit name with a random suffix, with
  `DynamicUser=yes`, `IPAddressDeny=any`, `IPAddressAllow=localhost`,
  `RestrictAddressFamilies=AF_INET AF_INET6`, `NoNewPrivileges=yes`, `PrivateTmp=yes`,
  `RuntimeMaxSec=10`, and a command of fixed text the agent writes (the shell's own TCP connect to
  each listener, no input from anyone). **Enforced** means: the loopback listener received the
  connection and the other listener received none. **Not enforced** means: both received it.
  Anything else (the unit did not run, no non-loopback address, a timeout) is **unknown**. Nothing
  leaves the server: both addresses are the server's own, and the listeners close when the probe
  ends. The result, with its time, is kept beside the sandbox ledger and shown on Services.
- **Enforced:** the address rules are rendered and the instance reaches loopback only.
- **Not enforced, or unknown:** the tool still installs and opens. The rules are left out (a rule
  systemd accepts but does not apply would only look like protection); the administrator reads
  `DBM_REDUCED_PROTECTION` on the tool's Components entry and its Services line, in the same block
  in which the panel lists the server's sandbox gaps for programs
  (`web/src/components/AdminServiceApps.tsx:235–244`, keys `svcapps.sandbox.gap.*`): which rule is
  not enforced and what that means ("the database tool's instances can open network connections
  beyond this server; everything else of their sandbox is in force"), and that the panel cannot
  change it. An unknown result is said as unknown and is tried again at the next agent start. The
  customer reads nothing of it. `SocketBindDeny=any` stays placed by the BPF-framework flag, as for
  programs; without it an instance could listen on a TCP port, which with the address rules in force
  only this server's own loopback can reach.
- **What the lab must show on Ubuntu 24.04** (a lab guest with PostgreSQL installed; the owner's
  Ubuntu server has none, `docs/RELEASE-NOTES-v0.1.0-alpha.159.md:310`): the probe's result and its
  evidence (which listener was reached); when enforced, the rendered unit with the two rules, a
  PostgreSQL database opened through the tool, and an instance unable to reach the server's own
  non-loopback address; when not enforced, the tool installed, Open working and the administrator's
  line. On the same guest without PostgreSQL: `AF_UNIX` only and a MariaDB database opened.
- **Not changed by this design:** the uploaded programs' own gating on the BPF-framework flag
  (`internal/siteruntime/siteruntime.go:265`, `svcapps.sandbox.gap.bpf_missing`). Whether the same
  probe should decide their address rules is a separate later item.

**Rejected:** refusing the install where the BPF framework is missing (`DBM_NO_BPF`, the first
revision: it rested on a wrong reading that Ubuntu 24.04 enforces the framework, and it would have
kept the tool off the owner's Ubuntu 24.04 server); deciding from `+BPF_FRAMEWORK` (it is not what
the address rules need); `PrivateNetwork=yes` (PostgreSQL would then need its Unix socket with
password authentication, a change to the owner's `pg_hba` configuration, D-022).

### D.4 Socket activation as it behaves, and Prepare

- A connection to a listening activation socket succeeds at once, queued by the kernel, whether or
  not the service ever starts. The start shows up as the wait for an answer, not as a refused
  connect. The panel therefore uses one total deadline per control call (15 s: connect, write,
  read; 20 s for `/v1/register`, C.3) and, on a deadline, a reset, a refused connect or an
  unreadable answer, asks the agent for the three units' `ActiveState`, `SubState` and `Result`.
- With `Restart=no`, an instance that exits at start leaves the connection queued; systemd starts
  it again, and after five failures in 60 s the service hits its start limit and the sockets enter
  `failed` (result `service-start-limit-hit`), closing their listeners. A later start is refused
  until `reset-failed` or the interval passes.
- An instance that exits by itself (idle, crash, memory kill) is not a stop job; its sockets stay
  and the next connection starts it again with an empty registry (`DBM_RESTARTED` for windows
  that still exist).

`DBManager.Prepare(sub)`, run once per Open (bounded by clicks, never by polling):

1. refuse at once while `Install` or `Remove` holds the agent's tool lock (D.10);
2. validate `sub` (positive integer, existing, not suspended);
3. refuse when a static account named `celikpanel-dbm-<sub>` exists
   (`DBM_STATIC_ACCOUNT_CONFLICT`: with `DynamicUser=` systemd would use that account instead of a
   dynamic one);
4. compare the program's checksum with the one built into the agent (E.4) and the templates'
   seals and effective settings (D.6);
5. when the subscription's instance does not run, read the slice's `MemoryCurrent` against its
   `MemoryHigh` (`DBM_BUSY`, D.1);
6. read the MariaDB socket the engine is configured with, when the database is MariaDB (C.2);
7. `systemctl reset-failed` on the three units of `sub`;
8. `systemctl start` its two sockets (idempotent);
9. answer a typed state, with the socket path.

So "try again" is true: the next Open resets a failed start limit. After a start-limit hit the
sockets are failed and their files gone, so a connect is refused at once (no such file, or
refused) rather than queued: the door treats a refused connect like a deadline, asks the agent for
the units' state, and, at enter, runs `Prepare` once more and tries again once before it shows the
state (bounded by the click, never repeated by polling). A real stop is
`systemctl stop celikpanel-dbmanager-http@<sub>.socket celikpanel-dbmanager-control@<sub>.socket
celikpanel-dbmanager@<sub>.service`; `RemoveOnStop=yes` removes the socket files.

### D.5 Agent calls and their locks

```
DBManager.Install        {}                -> templates, slice, seals, probe; daemon-reload   lease + tool lock (exclusive)
DBManager.Remove         {}                -> every instance stopped, files removed           lease + tool lock (exclusive)
DBManager.Render         {}                -> templates for the engines present; daemon-reload lease (inside an engine's operation) + tool lock (exclusive)
DBManager.Prepare        {subscription}    -> typed state (D.4)                               tool lock (shared, never waits) + lock per subscription
DBManager.Stop           {subscription}    -> real stop (D.4)                                 tool lock (shared) + lock per subscription
DBManager.StopInstances  {}                -> every service stopped, sockets kept             tool lock (shared)
DBManager.State          {subscription?}   -> units, seals, effective settings, probe, results read only
```

Only `Install`, `Remove` and `Render` are steps of catalogue operations under the server-wide
service mutation lease (`cmd/agent/dbtools_rpc.go:56–76`, `cmd/agent/service_mutation_rpc.go:2275–2283`):
they write `/etc/systemd/system` and, for the first two, change the firewall. `Prepare`, `Stop` and
`StopInstances` change only transient unit state, as starting a site's program does: under the
agent's tool lock taken shared and, where they name one, a lock per subscription, with typed
outcomes and no ledger entry, so a customer's Open never waits for, or blocks, an administrator's
install or the update (`cmd/panel/dbtool_firewall.go:59–69` records what holding the lease costs).
`State` only reads. The tool lock is the one order between them (D.10).

**An instance started and not used is stopped.** The door asks `/v1/about` at enter, immediately
before the registration, so the version question does not start instances for passes never
redeemed. If the registration then does not happen, or the tool cannot yet exit when idle, the
door asks the agent to `Stop` a subscription that has had, for five minutes, no live window, no
outstanding pass, no `Prepare` and no control call (D.10).

### D.6 Seals, drop-ins and owner changes (D-022, D-031)

- **What is sealed:** the four files the agent writes (three templates and the slice), each by the
  SHA-256 of its exact content, written through `services.ApplyManagedSiteFile`
  (`internal/services/managed_site_file.go:253`).
- **Where the seal is kept:** in a versioned record in the agent's private directory, beside the
  sandbox ledger (`cmd/agent/sandbox_probe.go:152–160`), with the same lock and the same rule: a
  record that cannot be read is never written over.
- **Reading:** `State` reads, per unit and per running instance, `FragmentPath`, `DropInPaths`,
  and the effective `ExecStart`, `User`, `DynamicUser`, `PrivateUsers` and `Slice`
  (`systemctl show`), and compares each sealed file with its seal.

One rule, in four cases (C.7 uses the same codes):

| What the owner changed | What the panel does | Open | Button |
|---|---|---|---|
| A drop-in (`celikpanel-dbmanager@.service.d/*.conf`, an instance's own `.d/`, a full instance file in `/etc/systemd/system`, anything under `/run/systemd/system`) that does not break the tool | shown on Services with its file, as the owner's supported way to change a unit (systemd's own); a drop-in that loosens a sandbox line is named "protection reduced by your settings in {file}"; never overwritten or removed | works | none |
| A drop-in whose effective setting breaks the tool or its isolation (another `ExecStart`, `PrivateUsers=yes`, `DynamicUser=no`, another `User=`, another `Slice=`) | `DBM_BREAKING_SETTING`, naming the file and the setting; the server's owner removes or changes it | closed | none: the panel never edits the owner's drop-in, so no button could repair it |
| A sealed template whose text changed, without a breaking setting | `DBM_TEMPLATE_CHANGED`: shown with its difference from CelikPanel's text; the panel keeps the file and does not overwrite it at any start; while it is kept, CelikPanel's later protection changes to that template do not reach it, and the line says so | works | "Take CelikPanel's" (D-031's action: CelikPanel's text written, the owner's file kept as a dated backup) |
| A sealed template whose text changed with a breaking setting | `DBM_BREAKING_SETTING` naming that template | closed | "Take CelikPanel's", which repairs it |

A changed template is never re-sealed as accepted: it stays "changed" until the owner takes
CelikPanel's text. The owner who wants to change a setting
for good is pointed to a drop-in, which survives every later release.

**Rejected:** re-sealing a kept template as the owner's file (every later protection change of
ours would have been skipped without a word); a "Put back" button for a breaking drop-in (the
panel does not touch drop-ins, so the button would have changed nothing).

### D.7 When units are written, started and removed

| Event | What happens |
|---|---|
| The tool turned on | `Install`: templates and slice written and sealed, daemon-reload; the catalogue's firewall sync opens 1925 |
| A half-finished `Install` or `Remove` (some files written, daemon-reload or the firewall failed) | `State` reports "partly installed" with the missing parts; the same operation is offered again and resumes; a file the owner deleted is offered back, never recreated by itself |
| First Open of a subscription after a boot or a stop | `Prepare` (D.4); the first connection at enter starts the instance |
| Instance idle | the tool exits by itself (S0); until then the door's stop of D.5 |
| Subscription suspended or removed | its windows end, then `Stop` |
| Panel start | `StopInstances`, retried until it succeeds (C.6) |
| Panel stopped cleanly | `StopInstances`, best effort (C.5) |
| Agent start (the one place that renders after an update) | runs the address-rule probe (D.3), reads `MemTotal`, renders the templates and the slice of the running release and compares with the seals: unchanged → rewritten if the rendered text changed; owner-changed → kept and named (`DBM_TEMPLATE_CHANGED`, D.6); if a socket template was rewritten, every subscription's sockets are stopped (D.10) |
| A database engine installed or removed (MariaDB or PostgreSQL) | the engine's catalogue operation ends with `Render` (D.10): the service template gets the profile for the engines now present, and running instances are stopped so the next start uses it |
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

`systemctl list-units 'celikpanel-dbmanager*' 'celikpanel_dbmanager.slice'` lists the sockets, the
instances that run and their slice. The tool is panel automation: no website, mail, DNS, database,
scheduled job or certificate depends on it. Panel removal is not certified
(`docs/OWNER-INDEPENDENCE.md:8`, `:234`); S1 adds to that document's inventory the four unit
files, the program, the agent's seal and probe record and port 1925 ("the saved firewall rule set
still lets 1925 in until the owner removes it"), with the commands to stop and remove them. The
owner keeps full access to the databases with the engines' own clients.

Port 1925 left in the saved firewall rule set (after a return to a release from before the tool,
or after the panel is removed) is restored at every boot by the firewall's own mechanism, with
nothing listening behind it. This touches P0.5 (firewall after reboot with management absent,
`docs/RESILIENCE-CONTRACT.md:211`); the lab checks it (§I).

### D.10 Races, one rule each

| Race | The rule | What makes it true |
|---|---|---|
| `Remove` (or `Install`) against an Open's `Prepare` | the door first marks the tool "being turned off" (refusing new passes and ending every 1925 window, as the present door's removal mark does, `cmd/panel/dbtool_removal.go:50–77`); the agent's `Remove` then takes the tool lock exclusively, stops every instance and socket, and only then deletes files; a `Prepare` that finds the lock taken refuses at once (`DBM_REMOVING`), never waits, so no socket is started from a template being deleted | the agent's tool lock: exclusive for `Install`, `Remove` and `Render`, shared and non-waiting for `Prepare` |
| The door's delayed stop against an Open | `Prepare` counts as activity; the stop is sent only when the subscription has had, for five minutes, no live window, no outstanding pass (a pass lives 60 s), no `Prepare` and no control call; the door decides it under its own state lock, and `Stop` and `Prepare` of one subscription are serialized by the agent's lock per subscription, so a `Prepare` after a stop always starts the sockets again, and an enter that meets a refused connect runs `Prepare` once more (D.4) | the door's state lock, then the agent's lock per subscription |
| A socket template changed while sockets listen | socket settings apply only when a socket starts, so after the agent's start rewrites a socket template it stops every subscription's sockets (no window exists then: the panel's restart stopped the instances, C.6) and the next `Prepare` starts them with the new settings; the panel's `StopInstances` waits for that render | the agent's start renders under the tool lock (exclusive) before it answers `StopInstances` (shared) |
| A database engine installed or removed after the tool | the engine's catalogue operation, under the server-wide lease it already holds, ends with `Render`: the probe runs again (D.3), the service template gets the profile for the engines now present (`AF_UNIX` only, or `AF_INET`/`AF_INET6` with the address rules where proven), and running instances are stopped so their next start uses it; until then a PostgreSQL database is not offered an Open (its engine is not yet in the profile) | the server-wide service mutation lease, then the tool lock (exclusive) |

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

**Where, with the licence of §J.3 Path B (recommended):** inside the panel binary. At release
build the `screens/` folder of the pinned release is taken from its verified archive (the archive's
checksum, which the signed manifest names, covers every file in it) and placed in a generated
directory the panel embeds. A build without them (a developer's) embeds a placeholder, the door
stays closed and Open says the screens are not part of this build (tests use a small fake set). On
the server they are part of `/opt/celikpanel/bin/panel`, covered by its slot, the release
manifest, update, return and recovery with no new resource. No hash check at start: a check of the
embedded files against a list embedded in the same binary cannot fail without the binary itself
being damaged, which the release manifest and signature already detect. **Under Path A** the
screens leave the binary (§J.3), and a check of the files on disk becomes real.

**Rejected:** a directory beside the panel's web files (the recovery publication's web resource
publishes only `web/dist`, `internal/recoverypublication/publication_linux.go:292–298`, so a sibling
would need a second contract change; and anything under `web/dist` would also be served on the
panel's own origin); the program's own embedded screens (the tool embeds them,
`celikdbmanager/internal/webui/webui.go:1–25`, but the door must never ask an instance for a page);
the start-time hash check and `DBM_SCREENS_CHANGED` of the first revision (it could not fail as
described).

**What this asks of the other program (S0, §I):** its release carries the screens as a `screens/`
folder in the archive, the manifest unchanged (format 1, eight lines, `celikdbmanager/release/RELEASE.md:61–78`); screens
that work when served by someone else at the same origin, with the API at a fixed prefix
`/api/v1/` (`celikdbmanager/internal/core/httpapi/routes.go:39`); and the panel-way behaviour of
B.9–B.11 (the one-time value exchanged for a key kept in memory, `window.name` cleared, door codes
followed only when marked, activity, time left and the way back from the door).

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
manifest_format=celikdbmanager-release-manifest-1
manifest_sha256=<64 hex>
program_sha256=<64 hex of the program inside the archive>
large_answers=<the bound on large answers in flight the panel sets, D.1>
memory_max_mib=<the figure the release proves under the unit of §D with that bound>
signing_key_sha256=<64 hex of deploy/dbmanager/signing-key.pem>
source=<where the exact source of this version is published>
```

`deploy/dbmanager/signing-key.pem` holds the tool's public key. The pin reads exactly the manifest
format it names: today's eight fixed lines (`celikdbmanager/release/RELEASE.md:61–78`). The screens
need no manifest line of their own: they are a folder inside the archive whose checksum the
manifest already names. If the other program ever changes the manifest, the pin's
`manifest_format` changes with it and our verifier refuses every other format.

### E.4 Release build

**Our own verifier:** an Ed25519 check over the pinned manifest, written in CelikPanel's tree from
the Go standard library against the rules the tool's procedure states
(`celikdbmanager/release/RELEASE.md:63–100`); nothing of the other program's code is copied.
**Rejected:** porting their `release-verify` (it would put GPLv3 code into the commercial tree).

`make dist` reads the pinned archive from a copy CelikPanel controls, addressed by its SHA-256 (an
asset of a CelikPanel-owned release or the CI build cache; the tool's release page is only where it
is first taken), then fails on: a manifest or archive checksum other than the pin; a signature that
does not verify with the pinned key; a key whose checksum differs; a program whose checksum is not
`program_sha256`, or that is not a static linux/amd64 ELF; a manifest of another format than
`manifest_format`; an archive without its `screens/` folder; a missing `LICENSE`, `RELEASE` or
third-party notices file (S0 item 3). It places the program and the licence and notice texts,
embeds the screens in the panel (Path B; under Path A it places them in their own folder, §J.3),
and builds `program_sha256` and `large_answers` into the agent (used by `Prepare` and the unit). The CI's reproducible double build (`.github/workflows/ci.yml:650–670`) and signing
(`:676–719`) stay; the publish step's file count (`:773`) does not change. Nothing is fetched at
install time.

### E.5 Licence and notices

`third-party/celikdbmanager/` holds the tool's `LICENSE`, `RELEASE`, `SOURCE` (version, commit and
where its exact source is published) and the third-party notices file of its release (S0 item 3):
the licence texts of the Go modules inside the program (`go-sql-driver/mysql` MPL-2.0, `jackc/pgx`
and its helpers MIT, `golang.org/x/*` and `filippo.io/edwards25519` BSD;
`celikdbmanager/go.mod:5–19`) and of the packages bundled into the screens (React and React DOM,
MIT; `celikdbmanager/web/package.json`). The tool's archive holds none of them today (only
`LICENSE`, `RELEASE` and a unit, `celikdbmanager/release/RELEASE.md:48–54`). `NOTICE` gains a
paragraph naming them. `NOTICE` is not a licence (`NOTICE:3–6`) and `LICENSE` governs "the
CELIKBROS-owned portions of CelikPanel" (`LICENSE:6–7`); which licence governs the carried program
and its screens is the owner's decision (§J.3), and each path names what `LICENSE` and `NOTICE`
must then say.

### E.6 Update, automatic return, recovery

The update's bin snapshot copies the whole directory (`update.sh:4328`); the return restores it and
compares panel and agent (`rollback.sh:2612–2615`), and gains the program. The return also stops the
tool's units (D.8). A security fix in the tool ships as a CelikPanel release of its own that changes
only the pin.

---

## F. Turning it on, and the PHP tools' end

The tool is a catalogue component of kind tool (`internal/core/managed_services.go:197–206`) whose
program is carried by the panel; installed means its four files are present and sealed (`State`).
It installs on every supported system (D.3). Its catalogue entry asks the firewall for TCP 1925
(`FirewallPorts`, `internal/core/managed_services.go:262–273`), so install and removal open and
close it with the sync those already make; no `panel_settings` row is needed.

The catalogue cannot yet say two things this entry needs, and S1 adds both (the entry stays hidden
until S3):

- **"Requires MariaDB or PostgreSQL".** `Requires` holds service IDs or conflict-group names, each
  of which must be satisfied (`internal/core/managed_services.go:322–334`); no entry means "any of
  these". S1 adds an "any of" requirement (`RequiresAny`), enforced by the agent as `Requires` is.
- **A carried program.** The catalogue installs from distribution packages (`Packages`); this
  component has none. S1 adds an install kind whose install and removal are the agent's
  `DBManager.Install` and `DBManager.Remove` (D.5).

Kind tool means "no daemon of our own to start or stop … 'Running' is meaningless and is not drawn"
(`:197–205`), which is true here: the catalogue draws no Running and no start or stop. The line on
Services comes from `DBManager.State`, not from the catalogue.

- **New installs:** on by default where MariaDB or PostgreSQL is installed (setup and the bundles);
  removable in Components (the owner confirms, §J.2).
- **Existing servers:** an update never turns the tool on by itself, because that would open a
  port without the administrator. The administrator's Databases page offers it with one action,
  "Turn on the database tool", which is the Components install; customers' cards say it is off
  and that their administrator decides (G.3).
- **Bundles:** `db.mariadb` and `db.postgresql` become MariaDB + the database tool and PostgreSQL +
  the database tool; Nginx and PHP-FPM leave them, since they were there only as the PHP tools'
  prerequisites (`docs/DECISIONS.md:2702–2703`).
- **Services page:** one line from `DBManager.State` ("open for 2 subscriptions" or "waiting for
  the first Open"), the slice's memory figure, the address-rule probe's result when it is not
  "enforced", and each failure of C.7 with its fix.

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
- A database whose site was deleted (its domain is gone, the database kept) has the same Open on
  its database server's list (H), with nothing else to do.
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

Shown inside the new window (written there by the panel page, C.3) and, the same sentence, on the
card until the window is gone:

1. EN "Opening the database tool…" / TR "Veritabanı aracı açılıyor…"
2. EN "Signing in as {user}…" / TR "{user} olarak giriş yapılıyor…"
3. The tool's screen.

If the pass is refused, the window is closed and the card shows the state of G.3.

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
| Tool off | "The database tool is turned off on this server. Your administrator decides whether to turn it on; Open works once it is on." · "Veritabanı aracı bu sunucuda kapalı. Açılıp açılmayacağına yöneticiniz karar verir; açıldığında Aç çalışır." | "The database tool is turned off. Turn it on here; then Open works." · "Veritabanı aracı kapalı. Buradan açın; sonra Aç çalışır." [Turn on the database tool · Veritabanı aracını aç] |
| Being turned on or off | "The database tool is being turned on or off on this server right now. Nothing to do; Open works again when that is done." · "Veritabanı aracı şu anda bu sunucuda açılıyor ya da kapatılıyor. Bir şey yapmanız gerekmez; bu bitince Aç yeniden çalışır." | same |
| Reduced protection (not beside Open: on the tool's Components entry and Services line) | nothing is shown | "On this server the database tool's address rules are not enforced, so its instances can open network connections beyond this server; the rest of their sandbox is in force. The panel cannot change this; it checks again at every start." · "Bu sunucuda veritabanı aracının adres kuralları uygulanmıyor; bu yüzden örnekleri bu sunucunun dışına ağ bağlantısı açabilir. Korumalı alanlarının geri kalanı yürürlüktedir. Panel bunu değiştiremez; her başlangıçta yeniden denetler." When the probe's result is unknown, the first sentence reads: "The panel could not confirm that the database tool's address rules are enforced on this server, so it treats them as not enforced." · "Panel, veritabanı aracının adres kurallarının bu sunucuda uygulandığını doğrulayamadı; bu yüzden onları uygulanmıyor sayar." |
| Not HTTPS | "The tool opens only at the panel's secure address, which this server does not have yet. Your administrator must set it up; then Open works." · "Araç yalnız panelin güvenli adresinde açılır; bu sunucuda henüz yok. Yöneticinizin bunu ayarlaması gerekir; sonra Aç çalışır." | the present words: set `CELIKPANEL_TLS=1` and restart the panel (`cmd/panel/dbtool_pass.go:39`) |
| Port in use or held by a site | "The database tool cannot open right now. Try again later; it opens again once your administrator has fixed it." · "Veritabanı aracı şu an açılamıyor. Daha sonra yeniden deneyin; yöneticiniz düzelttiğinde yeniden açılır." | "Port 1925, which the tool uses, is taken by {program or site}. Stop that program or move the site to another port; the panel tries again by itself." · "Aracın kullandığı 1925 portunu {program ya da site} tutuyor. O programı durdurun ya da siteyi başka bir porta taşıyın; panel kendiliğinden yeniden dener." |
| Busy (the slice is full) | "The database tool is in use by many people on this server right now. Try again in a few minutes; it opens when some of them are done." · "Veritabanı aracı şu an bu sunucuda çok kişi tarafından kullanılıyor. Birkaç dakika sonra yeniden deneyin; bazıları bitirince açılır." | "The memory set aside for the database tool ({size}) is in use by {n} open tools. It frees itself as they close; Services lists them." · "Veritabanı aracına ayrılan bellek ({boyut}) açık {n} araç tarafından kullanılıyor. Kapandıkça kendiliğinden boşalır; Hizmetler'de listelenir." |
| Did not start | "The database tool did not start. Try again in a minute; if it fails again, your administrator can see why." · "Veritabanı aracı başlamadı. Bir dakika sonra yeniden deneyin; yine olmazsa yöneticiniz nedenini görebilir." | "The database tool did not start: {result}. Services shows its last message; the next Open starts it afresh." · "Veritabanı aracı başlamadı: {sonuç}. Son iletisi Hizmetler'de; bir sonraki Aç onu baştan başlatır." |
| Start unknown | "The panel could not tell whether the tool started. Try again; the panel starts it afresh." · "Panel aracın başlayıp başlamadığını anlayamadı. Yeniden deneyin; panel onu baştan başlatır." | same |
| Program or version differ; panel and tool disagree | as Port in use | "The database tool on this server is not the one this panel version carries, so the panel does not start it. Services shows the steps; Open stays closed until then." · "Bu sunucudaki veritabanı aracı, bu panel sürümünün taşıdığı araç değil; bu yüzden panel onu başlatmıyor. Adımlar Hizmetler'de; o zamana kadar Aç kapalı kalır." |
| A template changed, tool still works | — | "You changed the database tool's file {file}. The panel keeps it and does not overwrite it, but while you keep it, CelikPanel's later protection changes to that file do not reach it. Take CelikPanel's to have them again; your file is kept as a dated copy." · "Veritabanı aracının {dosya} dosyasını değiştirdiniz. Panel onu korur ve üzerine yazmaz; ama siz onu tuttukça CelikPanel'in o dosyadaki sonraki koruma değişiklikleri ona ulaşmaz. Onları yeniden almak için CelikPanel'inkini alın; sizin dosyanız tarihli bir kopya olarak saklanır." [Take CelikPanel's · CelikPanel'inkini al] |
| A breaking setting in a drop-in | as Port in use | "The setting {setting} in {file} on this server stops the database tool from working, so Open stays closed. The server's owner removes or changes that setting; then Open works again." · "Bu sunucudaki {dosya} dosyasında bulunan {ayar} ayarı veritabanı aracının çalışmasını engelliyor; bu yüzden Aç kapalı kalıyor. Sunucunun sahibi bu ayarı kaldırır ya da değiştirir; sonra Aç yeniden çalışır." (no button) |
| A breaking setting in a changed template | as Port in use | "The setting {setting} in the database tool's file {file}, which was changed on this server, stops the tool from working, so Open stays closed. Take CelikPanel's to repair it; your file is kept as a dated copy." · "Veritabanı aracının bu sunucuda değiştirilen {dosya} dosyasındaki {ayar} ayarı aracın çalışmasını engelliyor; bu yüzden Aç kapalı kalıyor. Onarmak için CelikPanel'inkini alın; sizin dosyanız tarihli bir kopya olarak saklanır." [Take CelikPanel's · CelikPanel'inkini al] |
| Password refused | the no-stored-password block, first sentence: "The database did not accept this user's stored password." · "Veritabanı bu kullanıcının kayıtlı parolasını kabul etmedi." | same |
| Privileged user | "The tool does not open as a user with rights over the whole server. Open the database as its own user." · "Araç bütün sunucu üzerinde yetkisi olan bir kullanıcıyla açılmaz. Veritabanını kendi kullanıcısıyla açın." | same |
| Too many connections | "The database has no free connection for this user right now. Stop another program that uses it, or try again in a minute." · "Veritabanında bu kullanıcı için şu an boş bağlantı yok. Onu kullanan başka bir programı durdurun ya da bir dakika sonra yeniden deneyin." | same |
| Too many of the person's own windows | "You have the database tool open in too many windows. Close some of them, or sign out of the panel in your other browsers; then Open works." · "Veritabanı aracını çok fazla pencerede açtınız. Bazılarını kapatın ya da diğer tarayıcılarınızda panelden çıkış yapın; sonra Aç çalışır." | same |
| Too many sign-ins in the subscription's tool (not the person's doing) | "The database tool has as many sign-ins as it takes at once. Try again in a few minutes; this is not caused by you." · "Veritabanı aracı aynı anda alabileceği kadar oturum açmış durumda. Birkaç dakika sonra yeniden deneyin; bunun nedeni siz değilsiniz." | "The database tool of this subscription has reached its limit of {n} sign-ins at once. They free themselves as windows close; Services shows the count." · "Bu aboneliğin veritabanı aracı aynı anda {n} oturum sınırına ulaştı. Pencereler kapandıkça kendiliğinden boşalır; sayı Hizmetler'de görünür." |
| Engine stopped | "The database server is not running. Your administrator must start it; then Open works." · "Veritabanı sunucusu çalışmıyor. Yöneticinizin onu başlatması gerekir; sonra Aç çalışır." | "{engine} is not running. Start it on Services; then Open works." · "{engine} çalışmıyor. Hizmetler'den başlatın; sonra Aç çalışır." |
| MariaDB socket out of reach | as Port in use | "MariaDB is set to use the socket {path}, which the database tool cannot reach ({reason}). Set MariaDB's socket to a place outside the panel's protected folders; then Open works." · "MariaDB {yol} soketini kullanacak biçimde ayarlı; veritabanı aracı oraya ulaşamıyor ({neden}). MariaDB'nin soketini panelin korunan klasörleri dışında bir yere ayarlayın; sonra Aç çalışır." |
| Suspended | the present suspended words, naming the reseller or administrator | "This subscription is suspended. The database tool opens again when it is unsuspended; Export on this card still works." · "Bu abonelik askıya alındı. Veritabanı aracı askı kalkınca yeniden açılır; bu karttaki Dışa aktar çalışmaya devam eder." |
| Panel sign-in about to end | "Your panel sign-in ends in under two minutes. Sign in to the panel again; then Open works." · "Panel oturumunuz iki dakikadan kısa sürede bitiyor. Panele yeniden giriş yapın; sonra Aç çalışır." | same |
| Getting ready at the panel's start | "The database tool is getting ready after the panel started. Nothing to do; Open works in a moment." · "Veritabanı aracı panel başladıktan sonra hazırlanıyor. Bir şey yapmanız gerekmez; Aç birazdan çalışır." | the same for two minutes, then: "The panel has not yet been able to close the database tool's earlier instances: {reason}. It keeps trying by itself and opens the tool when that succeeds; Services shows the agent's state." · "Panel, veritabanı aracının önceki örneklerini henüz kapatamadı: {neden}. Kendiliğinden denemeyi sürdürür ve başarınca aracı açar; ajanın durumu Hizmetler'de." |
| Stop pending for this subscription | "The database tool of this subscription is being restarted. Nothing to do; Open works again when that is done." · "Bu aboneliğin veritabanı aracı yeniden başlatılıyor. Bir şey yapmanız gerekmez; bu bitince Aç yeniden çalışır." | "The panel is stopping the database tool of this subscription to close a window safely, and the agent has not answered yet: {reason}. The panel keeps trying by itself; Open works again when the stop succeeds." · "Panel, bir pencereyi güvenle kapatmak için bu aboneliğin veritabanı aracını durduruyor ve ajan henüz yanıt vermedi: {neden}. Panel kendiliğinden denemeyi sürdürür; durdurma başarınca Aç yeniden çalışır." |
| Not reachable or internal | "The panel could not reach the database tool. Try again; if it happens again, tell your administrator." · "Panel veritabanı aracına ulaşamadı. Yeniden deneyin; yine olursa yöneticinize söyleyin." | "The panel could not reach the database tool. Try again; if it happens again, Services shows why." · "Panel veritabanı aracına ulaşamadı. Yeniden deneyin; yine olursa nedeni Hizmetler'de görünür." |

Existing keys reused where they fit: `dbt.importBlockedUser` (`web/src/i18n/dataTools/en.ts:41`) for
"no user", the present card's ping keys.

### G.4 The door's pages (in the tool window)

Every page ends with EN "Back to the panel's databases" / TR "Panelin veritabanlarına dön", a link
to `/.celikpanel/back` (B.11). A page reached by anything but the screens' own navigation shows
only the generic sentence "Open the database again from the panel." / "Veritabanını panelden
yeniden açın." (B.10).

While a window is open, the screens show two minutes before the door's idle end (B.11): EN "This
window closes in 2 minutes without use. Move the pointer or press a key to keep it open." / TR "Bu
pencere 2 dakika kullanılmazsa kapanacak. Açık tutmak için imleci oynatın ya da bir tuşa basın."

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
- Turned off: EN "The database tool was turned off on this server. Your administrator decides
  whether to turn it on again." / TR "Veritabanı aracı bu sunucuda kapatıldı. Yeniden açılıp
  açılmayacağına yöneticiniz karar verir." (the administrator reads "Turn it on in Components." /
  "Bileşenler'den açın.")
- Tool restarted: EN "The database tool was restarted, so this window was closed. Open the
  database again from the panel; it works again." / TR "Veritabanı aracı yeniden başlatıldı, bu
  yüzden bu pencere kapatıldı. Veritabanını panelden yeniden açın; yeniden çalışır."
- Stopped to close a window safely (every window of the subscription, C.5): EN "The panel stopped
  this subscription's database tool to make sure a closed window cannot be used again, so this
  window was closed too. Open the database again from the panel." / TR "Panel, kapatılan bir
  pencerenin yeniden kullanılamayacağından emin olmak için bu aboneliğin veritabanı aracını
  durdurdu; bu yüzden bu pencere de kapatıldı. Veritabanını panelden yeniden açın."
- The panel cannot check right now (licence or sign-in status unknown, C.5): EN "The panel cannot
  check your sign-in right now, so this window waits. Nothing to do; it works again as soon as the
  panel can check." / TR "Panel şu an oturumunuzu denetleyemiyor; bu yüzden bu pencere bekliyor. Bir
  şey yapmanız gerekmez; panel denetleyebildiği anda yeniden çalışır."
- Licence: the present licence words (`dbToolsReasonLicence`, `cmd/panel/dbtool_gate.go:1076`).
- Panel restarted: EN "The panel was restarted, so this window was closed. Open the database again
  from the panel." / TR "Panel yeniden başlatıldı, bu yüzden bu pencere kapatıldı. Veritabanını
  panelden yeniden açın."
- Not reachable: EN "The database tool stopped answering. Open the database again from the panel;
  if it happens again, tell your administrator." / TR "Veritabanı aracı yanıt vermeyi bıraktı.
  Veritabanını panelden yeniden açın; yine olursa yöneticinize söyleyin."
- A registration refused or of unknown result: the sentence of G.3 for that state.

The tool's own screen, when its own idle or life ends a sign-in (a backstop that should not show),
uses the same Idle sentence, EN and TR (S0). When the database refuses a new connection inside an
open window (a password changed outside the panel, C.1), the tool's own screen says: EN "The
database did not accept the sign-in. Open the database again from the panel." / TR "Veritabanı
girişi kabul etmedi. Veritabanını panelden yeniden açın." (S0).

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
**Suspended subscriptions:** Open is refused for everyone, administrators included, by the target
function's `s.status = 'active'` (C.1) (the instance is stopped); Export stays.

**A database whose domain was deleted.** Deleting a domain can keep its databases with
`domain_id = NULL` (`cmd/panel/domain_delete_cleanup.go:412`, `cmd/panel/domain_delete_saga.go:442`),
and such a database is not under any domain's route. Its pass route sits under its database server
(`/api/v1/database-servers/{server}/databases/{database}/tool-pass`), admitted by the same checks
the server's own lists use: `canAccessDBServer` (`cmd/panel/database_v2_authz.go:196`) and
`requireDatabaseServerRights`, the `databases` right and the engine's offering
(`cmd/panel/database_v2_handlers.go:150–159`); the same explicit team-member refusal; then the
target function with `:domain = 0`, which answers only for a database with no domain on that
server (C.1). **Rejected:** only a stated reason beside such a database (the panel has no action
that attaches a database to a site, so the reason would name no fix).

**Schema.** No table, no column, no migration (082 is taken on `feature/program-jit`). No
`panel_settings` row (F). New durable records, each versioned with one producer and its readers
(§N): the agent's seal and probe record, the PIN, the bin slot, the return's list of what stays.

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
| S1 Agent | the `dbmanager` sandbox kind with its own slice, template and slice rendering per systemd version and per engines present, the address-rule probe (D.3), seal and probe record, drop-in reading and the four owner cases (D.6), `DBManager.*` with the tool lock and the per-subscription locks (D.5, D.10), `Render` at the end of an engine's catalogue operation, Prepare's steps (static account, slice room, MariaDB socket), real stop, `%i` validation, the return's stop (D.8), the catalogue's "any of" requirement and carried-program install kind (F, entry hidden), the owner-independence inventory; and a **real-system step** that starts the tool's program under the rendered units | a build of the tool at a pinned commit, used only in this step's tests and lab and never shipped, until S0's first signed release replaces it | render tables per version and per engine set; diff against `program`'s lines (every difference named in D.2); `Slice=` present; seal kept on owner change; drop-in detected; breaking drop-in closes Open and offers no button; stop leaves no socket; service stop leaves sockets; start-limit reset; refused static account; the tool lock refuses `Prepare` during `Remove`; `systemd-analyze verify`. **Real-system step** on Debian 13 and Ubuntu 24.04: start through a socket; the peer check refusing another account and a member of the panel's group; `PrivatePIDs=` with the handed-socket check on 257 (`celikdbmanager/internal/app/panelway_linux.go:280–290`); `ExecPaths=` naming one file; `DynamicUser=` with the peer check; threads under `TasksMax=64` with `GOMAXPROCS=1`; a forced start-limit hit followed by `Prepare`; `systemctl show -p Slice` naming the slice; the probe's result on each; the other program's own `release/lab/panel-service-check.sh` steps as acceptance cases (L). A failure here changes §D before S2 builds on it; the step runs when no other lab is up |
| S2 Delivery and door | PIN, key, our verifier, `make dist`, licence and notice files, embedded screens (Path B), the program slot, update/return/recovery; the door on 1925 (bound while installed), routes, the request and answer tables, one-time values and window keys, the door's JSON and `/.celikpanel/back`, control client with `/v1/touch`, record-before-register, end confirmation and the stop that follows, the hung-instance stop, the sweep with the admission table, immediate ends, start-time stop with its retries, the clean-stop call, D-024 codes; nothing offered on screens | S0's release | build fails on each mismatch (manifest format, missing `screens/`, missing notices); reproducible double build; recovery publication with the slot and the P0.3 checkpoint drill; header tables (`X-CDM-Request` passes, no forwarding or conditional header, every binding spelling dropped, a `204` passes, a `204` with a body, a `3xx`, a `304` and a text body refused, `X-CelikPanel-*` from an instance dropped); enter with `Origin: null` and with each panel port; a stale cookie replaced; replayed pass; one-time value shown twice ends the window; window replaced; old window cannot act; every end sends its call and is retried until confirmed, then `Stop`; two timed-out control calls stop the instance; each admission refusal ends or holds the window as the table says; the start-time stop retried while the agent is away; restart page |
| S3 Screens and turning on | Open per user, the password window, states, door pages, the idle warning from the door, Components entry with the reduced-protection line, the existing-server offer, rights, the database-server route for databases whose domain was deleted, team-member check, audit | S0's codes | words EN = TR; rights tables (customer, reseller, administrator, team member, suspended, expired, a database without a domain); lists refresh |
| S4 PHP tools' end | not offered on new installs, bundles changed, the removal note | — | catalogue and bundle tables; an existing server keeps 1924 |

**The licence decision comes before S2 starts** (§J.3), because S2 is the slice that embeds the
screens in the panel's program.

**S0: what the other program must deliver** (the complete list; §L says what its code has today).

1. A signed linux/amd64 release, its public key published, the exact source published.
2. The screens as a `screens/` folder inside the release archive, so the archive's checksum in the
   signed manifest covers them; the manifest stays format 1 (eight lines), which the pin reads.
3. A third-party notices file in the archive: the licence texts of the Go modules in the program
   and of the packages bundled into the screens.
4. Screens that work when served by the door (B.3, B.9–B.11):
   - (a) the API at the fixed prefix `/api/v1/`;
   - (b) the one-time value read from the fragment, removed from the address, exchanged at
      `POST /.celikpanel/window` for the working key, which is kept in memory only and sent as
      `X-CDM-Window`; no other origin-wide storage than look, language and density;
   - (c) `window.name` cleared at start;
   - (d) a door code followed (navigation to `/.celikpanel/ended?c=`) only from an answer marked
      `X-CelikPanel-Door: 1`;
   - (e) activity sent to `/.celikpanel/activity` after the person's input, never to the tool's own
      presence route;
   - (f) the time left and the idle warning taken from the door's JSON (`/.celikpanel/window`,
      `/activity`, `/state`), never from `/api/v1/state`, with the warning two minutes before the
      door's end;
   - (g) "Back to the panel" as the fixed link `/.celikpanel/back`, never the instance's
      `return_link`.
5. Registration that signs in to the database, bounded at 10 seconds for the panel way, with
   distinct codes for a refused password, a privileged user and too many connections.
6. A remembered end: an end that finds no live sign-in keeps the binding's hash for at least
   120 seconds and answers that it did (for example `{"ended": 0, "remembered": true}`), and a
   registration with a remembered binding is refused with a code of its own.
7. A control route `POST /v1/touch {"binding"}` that counts as the sign-in's presence.
8. Exit when idle (no live sign-in for a set time).
9. One database connection per sign-in.
10. A panel-way bound on large answers in flight per instance (today the constant eight), and the
    memory figure proven under the unit of §D with the bound the panel sets (two), with eight
    concurrent large answers attempted.
11. The panel way proven under `PrivatePIDs=` on systemd 257, or a statement that it cannot be.
12. The tool's own idle, life and refused-sign-in words matching the door's (G.4).
13. Optional: an initial database member, for display (not a wall).

**Reviews.** S1, S2 and S3 are the security lane (S3 carries rights, audit and the firewall port):
two independent reviews each, and S2 one more after its fix round.

**Lab** on Debian 13 (systemd 257) and Ubuntu 24.04 (systemd 255), with the owner's path (install
and update from the published archive). It must show:

1. a customer opens MariaDB and PostgreSQL databases as the main user and as a second user, with no
   password typed; a user without a stored password is opened after "Enter current password"; a
   database whose domain was deleted opens from its database server's list;
2. no request the screens make opens another customer's database; a crafted cross-subscription
   grant row is refused;
3. in one browser, an administrator opens databases of two subscriptions: each window acts only on
   its own; a window left open after the same database is reopened gets the "replaced" page; no
   service worker can be registered on 1925; no instance answer reaches the browser as anything
   but JSON or an empty 204; a running statement is stopped from the tool's screen through the
   door;
4. the browser check of C.3 in current Firefox, Chrome and Safari, and through the second-click
   fallback;
5. the instance runs under a dynamic uid outside the `celikpanel` group, in
   `celikpanel_dbmanager.slice` (`systemctl show -p Slice`); socket files 0600, the directory 0711;
   connecting is refused as a site's account and from inside a sandboxed site program;
6. sign-out, sessions revoked, Log in as, Return, idle, password change, grant removed, transfer,
   suspension, a lapsed licence and database delete each end the window with its page and the
   instance's binding (checked through `/v1/about`'s counts) within one sweep;
7. a registration slower than the door's deadline: the end that follows is remembered and the late
   registration refused; an instance made to stop answering is stopped by the agent and its
   windows show the "stopped to close a window safely" page;
8. a panel restart stops instances; the old window shows the restart page; the agent stopped
   while the panel starts: the door stays in "getting ready", then opens by itself once the agent
   is back, with no restart of the panel;
9. the instance exits when idle; a failing instance, its start limit, then Open works again;
   reboot, then the first Open;
10. eight large pages at once stay under the unit's memory limit; two instances at their peak
    against the slice's limit on a 2 GiB guest: the slice holds, hosted workloads keep answering, an
    Open shows "busy" when the slice is full; a forced memory kill shows the restarted page in every
    window of that subscription; tasks stay under 64;
11. Ubuntu 24.04 with PostgreSQL installed: the probe's result and its evidence, then as D.3 says;
    the same guest without PostgreSQL: `AF_UNIX` only; PostgreSQL installed after the tool: the
    profile changes and a PostgreSQL database opens;
12. a failed update into the first carrying release with its automatic return: no tool unit runs
    afterwards and the list of what stays is recorded; a kill or reboot during that update;
13. update from the previous release and return keep the right program and screens; a socket
    template changed by an update reaches the sockets;
14. an owner-edited template (shown, kept, "Take CelikPanel's" restores the text and keeps a
    dated copy) and an owner drop-in (kept and shown; a breaking one closes Open and offers no
    button) across an update;
15. `systemd-analyze verify` and `systemd-analyze security` on the rendered units on both versions;
16. panel and agent stopped: nothing hosted changes; after a return to a release from before the
    tool and a reboot, the firewall rule set restores 1925 with nothing listening behind it, and
    hosted workloads answer (P0.5);
17. a server with the PHP tools keeps them working and shows the removal note; a fresh install
    offers only the tool; an updated server shows the one-action offer and opens 1925 only after it;
18. `Remove` started while a customer presses Open: no socket remains afterwards.

**Not in the beta:** export and import inside the tool; a server-wide view; arm64; Arch in the
lab; databases on another server; the PHP door's code removal; the address-rule probe deciding the
uploaded programs' own address rules (a separate later item, D.3).

---

## J. The owner's decisions

1. **The tool's name on screens.** Recommendation: "Veritabanı aracı / Database tool" on every
   screen; "CelikDBManager" only in Components' detail and the notices. A product name instead
   changes every sentence of §G once.
2. **On by default on new installs.** Recommendation: on wherever MariaDB or PostgreSQL is
   installed, removable. If off, every new server's cards show "turned off" until an administrator
   acts. (Existing servers are never turned on by an update.)
3. **The licence of the carried copy (program and screens). Needed before S2 starts**, because S2
   is the slice that embeds the screens in the panel's own program. The tool is GPLv3
   (`celikdbmanager/LICENSE`); the panel's `LICENSE` is commercial and forbids modification and
   redistribution (`LICENSE:6–7`, §1). With the screens inside `bin/panel`, "a separate program
   carried beside the panel" no longer describes the whole delivery.
   - **Path B, a grant (recommended):** the owner, who holds both programs, grants CELIKBROS a
     licence for the copy CelikPanel carries, program and screens; `LICENSE` names that grant;
     `NOTICE` still carries the libraries' and the screens' packages' notices (MPL-2.0, MIT, BSD).
     The design stands as written. This presumes the owner holds every copyright in the tool; if
     any part came from someone else under the GPL, Path B covers only the owner's parts and Path A
     applies to the rest.
   - **Path A, GPLv3 kept for the carried copy:** the program can still be carried as a separate
     work beside the panel (`bin/celikdbmanager` and `third-party/celikdbmanager/` under a carve-out
     in `LICENSE`, the exact source of each carried version published before the release that
     carries it). The screens, embedded in the panel's executable and adapted to its door, would
     make `bin/panel` itself a work that includes GPLv3 code, which the panel's commercial licence
     cannot allow; so under Path A the screens must stay out of the panel's program.
     *The cost of keeping them out, in one paragraph:* the screens go to a directory of their own,
     `/opt/celikpanel/dbmanager-screens/`, placed by `make dist` from the pinned archive; the
     recovery publication gains a second managed slot for that directory (one more change to the
     recovery executor's contract, with its own P0.3 drill), the update's snapshot and the return
     carry it, and `rollback.sh` compares it as it compares the bin; the door reads the files from
     disk and checks each against a hash list built into the panel at release build, refusing to
     serve any screen when one differs (`DBM_SCREENS_CHANGED` returns, now meaningful because files
     on disk can change); a build or a server without the directory shows the placeholder state;
     and S2 grows by that slot, its drill and its tests, roughly a third more work in the slice
     with the most risk.
   Recommendation: Path B.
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
4. **The release, key, screens folder, notices, memory proof and date** depend on the other
   project: S2 cannot start without them, and nothing here can be dated before then.
5. **Licence** (§J.3) must be settled before S2 starts.
6. **A provider's cloud firewall** in front of the server must also allow 1925; the panel cannot see
   it. The card's ping tells the person the door is not reachable and the administrator's sentence
   says to check the provider's firewall.
7. **The loopback gap** on servers with PostgreSQL (D.3) remains until R4a.
8. **Socket activation on 255 and 257** (start limit, results, `ExecPaths=` naming one file) is
   reasoned from systemd's documented behaviour; S1's real-system step settles it before S2.
9. **A server where the address rules are not enforced** runs the tool with PostgreSQL reachable
   and with the network beyond the server reachable too (D.3). The planner chose to install there
   and say so to the administrator; the alternative, keeping PostgreSQL databases closed on such a
   server, would keep the protection but take the tool away where the owner most needs it.
10. **The 15 % slice** keeps one instance at its peak on a 2 GiB server; a second subscription's
    large answers at the same moment end one of the two instances (D.1). That is the price of
    never putting hosted workloads at risk on small servers.

---

## L. Where the tool's code differs from its notes, and from this design

At `2a11d25` (2026-12-06 04:36 +0300; the branch moved from `2803a2e` through `e2a4169` and
`57b8150` while this design was written):

- **Panel-way units are committed** (`e2a4169`): `celikdbmanager/release/systemd/celikdbmanager-panel.service`
  and the two socket units, with a real-system check, `celikdbmanager/release/lab/panel-service-check.sh`,
  and a stand-in door for the tool's browser tests (`celikdbmanager/lab/door/`). This design does
  not install their units; it renders its own (§D). Where ours differ, and why:
  - `PrivateNetwork=yes`, `RestrictAddressFamilies=AF_UNIX` (`celikdbmanager-panel.service:93–94`):
    ours too where only MariaDB is installed; where PostgreSQL is, ours keeps loopback and proves the
    address rules by probe (D.3), because a PostgreSQL connection over its Unix socket would need a
    change to the owner's `pg_hba` (D-022).
  - `MemoryHigh=1G`, `MemoryMax=1536M`, `TasksMax=256` (`:100–103`): ours takes the instance's
    figure from the pin, proven with two large answers in flight, inside a slice with a fixed
    limit (D.1), and `TasksMax=64` with `GOMAXPROCS=1`, measured in S1's real-system step.
  - `Restart=on-failure` with `RestartSec=5s` (`:39–40`): ours `Restart=no`, so an instance that
    died comes back empty only at the next connection and its windows say so (`DBM_RESTARTED`).
  - Sockets owned by root and a group, mode `0660`, folder `0755` (`celikdbmanager-panel-http.socket:21–24`):
    ours owned by the panel's account, `0600`, folder `0711`, because the group `celikpanel` also
    holds the agent's account (`install.sh:2640–2643`, `deploy/systemd/celikpanel-agent.service:39–44`),
    and other accounts must not list the subscriptions' ids.
  - `[Install] WantedBy=sockets.target` (`:29–30`): ours has none; nothing starts at boot, and
    `Prepare` starts a subscription's sockets at its first Open.
  - Their check's steps (both sockets tried from the panel's account, another member of the
    panel's group and root; sign-ins registered and used on both engines; the service stopped with
    the sockets kept; the socket units stopped and their files gone; `systemd-analyze security`)
    are acceptance cases for S1's real-system step.
- The Host check applies to a request that names a live sign-in; a request naming none passes it and
  is refused for want of a sign-in, `401 sign_in_required`
  (`celikdbmanager/internal/core/httpapi/panelway.go:136–159`, `wire.go:495–496`). The Origin check
  applies to changing requests, with `X-CDM-Request: 1`
  (`celikdbmanager/internal/core/httpapi/server.go:826–857`).
- The panel way runs until SIGINT/SIGTERM (`celikdbmanager/cmd/celikdbmanager/main.go:129–143`): no
  exit when idle (S0 item 8).
- Registration does not sign in to the database (`celikdbmanager/internal/core/control/control.go:439–506`;
  S0 item 5). An end that finds no live sign-in answers `{"ended": 0}` and remembers nothing
  (`control.go:532–549`, `celikdbmanager/internal/core/panel/panel.go:310–323`; S0 item 6). The
  control routes are register, end, end-panel-session, end-all and about (`control.go:40–52`); no
  touch (S0 item 7).
- The screens keep their page key in `sessionStorage` (`celikdbmanager/web/src/lib/api.ts:23`,
  `:127–135`), report presence to the tool's own route (`celikdbmanager/web/src/lib/watch.ts:167`)
  and read the time left from `/api/v1/state` (`watch.ts:192–210`); they show no link back to the
  panel (the instance's state carries `return_link`, `panelway.go:181–191`, which the screens do
  not use today). S0 item 4 changes each.
- The screens are embedded in the program (`celikdbmanager/internal/webui/webui.go:1–25`), and the
  archive holds only the program, `LICENSE`, `RELEASE` and the stand-alone unit
  (`celikdbmanager/release/RELEASE.md:48–54`): no `screens/` folder, no third-party notices (S0
  items 2, 3). The panel units are not in the archive yet (`RELEASE.md:318`).
- No signing key file, no tag and no release exist; the procedure is written
  (`celikdbmanager/release/RELEASE.md:132–153`) and the verifier exists
  (`celikdbmanager/release/cmd/release-verify`; S0 item 1).
- Large answers in flight are bounded by a constant, eight (`server.go:65–69`); the tool's own
  arithmetic and measurement for eight are 576 MiB and 466–628 MiB of heap (`server.go:147–176`; S0
  item 10). Database connections per sign-in are pooled: up to four per PostgreSQL database
  (`celikdbmanager/internal/engine/postgres/session.go:155–165`) and a session and a control pool
  for MariaDB (`celikdbmanager/internal/engine/mariadb/driver.go:383–393`; S0 item 9).
- The request-body bound (1 MiB, `server.go:24–30`) is in its code. The registration's `databases`
  list is for display (`panel.go:156–157`; S0 item 13: present).

---

## M. What is not established

- Whether `LISTEN_PID` and the tool's handed-socket check hold under `PrivatePIDs=` on systemd 257
  (the fallback is decided, D.2); S1's real-system step settles it.
- Each browser's `Origin` and `Sec-Fetch-Site` for the form submitted from the panel's empty window
  (expected `null` and `same-site`), and that the panel's reference reads `closed` after the
  answer (C.3's browser check).
- The exact unit results and socket state after the start-limit sequence on 255 and 257.
- Whether `ExecPaths=` naming a single file behaves as expected on both versions.
- Whether Ubuntu 24.04's systemd 255, built without the BPF framework, enforces `IPAddressDeny=`
  (the systemd manual says the kernel's cgroup eBPF support is what it needs; the probe of D.3
  decides on each server).
- The thread count under `TasksMax=64` with `GOMAXPROCS=1`.
- Whether the restored bin keeps or removes a file it did not have (D.8's "if").
- What systemd does when a static account with the dynamic name exists (refused before start).
- The memory figure the tool will prove with two large answers in flight, and whether 256 MiB is
  reached.
- Whether any grant row crossing subscriptions can be written today (C.1 refuses one either way).
- The tool's release date.
- Read but to be measured: that the first carrying release's own recovery kit publishes the bin
  (`update.sh:715–781`); the P0.3 drill confirms it.

---

## N. Constitution and resilience contract

Constitution (`ROADMAP.md:7–60`): security and owner authority (separate origin with door-served
screens and window keys, a generated sandbox in a slice of its own, no engine administrator
credentials, owner's drop-ins kept and owner-changed templates kept and named); continuity (update
and return carry and stop the tool; the panel's start retries its stop by itself); truthful state
(D-024 codes, unknown kept apart from refused, no polling mutation, the password bound per failure
case); simplicity (templates, no schema, reuse of the present door). The honesty rule
(`ROADMAP.md:52–60`) is met by the lab of §I (previous-release state, failed update, actual
automatic return, interruption and reboot, kept owner changes, management stopped).

Invariants of `docs/RESILIENCE-CONTRACT.md`:

- **1** (owner authority and working services, `:81`): the tool is optional automation; owner
  changes are detected and kept (D.6); its slice bounds what it can take from hosted workloads (D.1).
- **2** (evidence has a meaning and a lifecycle, `:99`, `:114–118`): the new durable records, each
  with one producer and its readers on return —
  - the agent's seal and probe record, version 1: written by `Install`, `Render` and the agent's
    start, read by `State`, `Prepare` and the agent's start; a release from before the tool
    ignores it;
  - the PIN, format 1: read only at build;
  - the program slot of the recovery publication: read by the recovery executor;
  - the return's list of what stays, version 1: written by the return, read by the next carrying
    release's agent.
- **3** (stop the unsafe action at its boundary, `:120`): checksum and seal checks before start;
  Open closed on a breaking setting; an unconfirmed end or a hung instance stops that subscription's
  instance only.
- **4** (every mutation carries a recovery contract, `:133`, `:144–149`): `Install`, `Remove` and
  `Render` with partial states and resume (D.7, D.10); the return's stop and record (D.8).
- **5** (recovery survives the candidate's failure, `:160`): the bin snapshot and the new slot; the
  stop lives in the candidate's own `rollback.sh`.

P0 items: P0.1 and P0.3 (`:207`, `:209`), because the recovery executor gains a slot and the return
gains a step; the drill is required before S2 ships. P0.2 (`:208`), because the panel's start must
keep the door's state visible and recover by itself while the agent is unavailable, with no extra
mutation (C.6). P0.5 (`:211`), because port 1925 can stay in the saved firewall rule set after a
return or a removal and is restored at boot with management absent (D.9). Schema transition: none
in the panel's database. Evidence: the lab of §I on both servers.
