# CelikDBManager in place of the two PHP database tools — design

*Design record · written 2026-12-06, revised three times the same day after four independent reviews · decision D-050 in [DECISIONS.md](DECISIONS.md)*

> **This is a plan, not a statement of shipped capability.** What a published release carries
> of it is said in that release's notes; nothing else described here is in a CelikPanel
> release. No date is promised: the build follows in the small releases of §I, each after its
> own reviews and lab. Where this document says "the door does", read "the door is to do"
> unless a release's notes say that part is in the release.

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

**Revisions of 2026-12-06.** The first two reviews moved the screens into the door, gave every
window its own key, and corrected the enter, the request headers, the user choice, the ends, socket
activation and the automatic return. The third review led to: an install on every supported system,
with address rules proven by a probe (D.3); confirmed ends (C.5); a slice of the instances' own
(D.1); the opening form written into the new window (C.3); a start that retries by itself (C.6);
one rule for owner changes (D.6) and for each race (D.10); and nothing shown taken from an
instance (B.11). Each changed choice keeps the old one under "Rejected" with the reason.

**Third revision of 2026-12-06.** A fourth review found that the sweep never re-checked the
person's own standing on the subscription. The target function now proves it, with the
`databases` right, at the pass, at enter and in every sweep (C.1). In the panel way the tool
connects only to the databases the registration lists (C.2, S0). Several parts were cut: the
one-time value (the window key travels in the fragment, B.9; *overturned on 10 December 2026: a
one-time start code travels there and is traded for the key, B.9's amendment*), `/v1/about` at every enter, the
tool's own idle exit as a requirement, and a code that could not occur. What can wait without a
known gap moved after the beta. S2 is split in two (§I), and the remaining findings are answered
where they apply.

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
- keeps `Cross-Origin-Opener-Policy: same-origin` on every answer, so each tool window has a
  browsing-context group of its own and a script in one window has no way to obtain a reference
  to another window of the same origin and read its key.

| Who is not trusted | What it could try | What stands in the way (choice) |
|---|---|---|
| A customer, against another customer's databases | Open a database or user that is not theirs; reach another subscription's instance; keep a window after losing the customer or the right | One function (C.1) proves that the person may still act on the database's subscription (as its owner, its reseller, an administrator, or through a "log in as" the admission still honours) with the `databases` right, that the main user is granted on exactly this database, and that database, user, domain and database server are of the same subscription, which is not suspended. It runs at the pass, again at enter and in every sweep (30 s); the window whose check fails ends. The browser names nothing but the database; the pass record holds the rest (B.2). One instance per subscription with its own uid (§D). In the panel way the tool connects only to the databases the registration lists (C.2, S0). The database server's grants are the last wall, and for MariaDB the only wall between the user's own databases: the window reaches what the user is granted (C.2). |
| A compromised tool instance | Place script on the tool's origin, read panel secrets or other instances, set cookies, loosen the policy, show a false link or a false door page | An instance serves no page or script: the door serves those, passes only `application/json` answers and empty 204s with `nosniff` and `no-store`, refuses any other answer and any redirect, and drops `Set-Cookie` and every `X-CelikPanel-*` header (B.5). The link back, the time left and the door's codes come only from the door (B.10, B.11). A dynamic uid per instance, never in the panel's group; the sandbox profile generated from the uploaded programs' family (§D.2), in a slice with a fixed limit (D.1); no capabilities. It holds only its own subscription's sign-ins. What it can still do: misuse that subscription's open sign-ins and reach loopback services (D.3, stated plainly). |
| Any site on the Internet | Link a person to a screen file or a door page on 1925 | Cross-site navigations to screen files get the door's start page; a door page tells its cause only to a same-origin navigation (B.3, B.10). |
| Hostile content on 1925 (a rendering flaw in the tool fed by stored data), against the panel on the same host | Same-site requests to the panel's port with the browser's cookies (cookies ignore ports) | The panel's defences today, unchanged: the sign-in proof header on the panel's own port (`cmd/panel/signin_proof.go:77`, `cmd/panel/middleware.go:173–184`); cross-site refusal of `/api/` by fetch metadata (`cmd/panel/signin_cookies.go:342`, `cmd/panel/middleware.go:149`); the Origin check for changes (`cmd/panel/security.go:94–153`); COOP (`cmd/panel/security.go:67`); HttpOnly session cookies (`cmd/panel/signin_cookies.go:39–40`, `:196`, `:211`); on 1925 itself `connect-src 'self'`. These are the defences the 1924 door relies on (`docs/TENANT-ISOLATION.md:820–867`). |
| The same content, against another subscription's window in the same browser | Use another window's binding | The per-window key (B.9), COOP, no service worker, no instance-served script, `no-store` on every API answer. |
| An administrator's browser opening a customer's database | Content of the customer's database acting in the administrator's browser | The above; the administrator opens as the database's own user, never with the engine administrator's credentials (fixed point 5), so the window holds no more power than the customer's own. |
| Any local account on the server | Connect to an instance's sockets, list instances | Socket files mode 0600 owned by the panel's account, directory 0711 (§D.1); the tool checks every connection's peer uid with `SO_PEERCRED` against the panel's account (`celikdbmanager/internal/app/panelway_linux.go:489–509`). The lab proves it as a site's account and from inside a sandboxed site program (§I). |
| A stale binding | Use, or keep in memory, a sign-in after its window ended | The binding never reaches the browser. Every end goes through one place and is confirmed by the tool, or the instance is stopped (C.5). A sweep every 30 s re-checks each window's panel session, licence, address list and suspension, and re-runs the target function (C.1, C.5). The record is made before the registration, and a registration of unknown result is followed by an end the tool remembers (C.3). An unused instance is stopped five minutes after its last window (D.5). C.5 bounds, per case, how long a password stays in an instance's memory. |
| A replayed pass | Redeem a pass twice, or in another browser | Unchanged: 32 random bytes, kept hashed, single use, 60 s, bound to the panel session, user, tool and host, spent before anything else is decided, redeemed only with the cookie of the session it was made for (`cmd/panel/dbtool_gate.go:82`, `:186–225`, `:732–753`). New: it travels in a POST body, never in an address. |
| A copy of the browser's cookies used from the person's own address | A signed-in database window without a password | The same accepted limit as the 1924 door today (`docs/TENANT-ISOLATION.md:841–843`); on 1925 it also needs a window key, which the browser's history may keep (B.9); the key is useless without that cookie used from the address the window was opened from. |
| The tool at a version this panel does not carry | Other control shapes, other screens | The agent compares the program file with the checksum built into it from the verified archive before every start (D.4, E.4); every instance is stopped at the panel's start (C.6); the door's screens come from the same pinned release. |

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
- **Closed when the tool goes, bound again when it comes back** *(fix round 4 of 12 December
  2026)*: a removal through the panel ends every window and closes the listener before the removal
  answers (C.5); a removal beside the panel (the Agent's removal called directly) closes it at the
  timer's next beat (the timer waits one sweep period, 30 s, after each beat's work, C.5, and the
  beat's first step is the Agent's read, at most 5 s), or at once when a live window's
  request finds no instance first (C.7, the amendment of 12 December 2026, point 7). A request in
  between gets the door's own answer for a tool that is not installed, never a wait. The listener
  binds again at the beat after the tool is installed again, without a panel restart.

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
`:448`). *(Fix round 3 of 11 December 2026: the fixed path is the admission's copy only; what is
forwarded to an instance is the person's own request with its own method, path, query and body.
The real-system step found the admission's copy forwarded, see the note after part C.)* The name `celikdbmanager` is **not** added to `dbToolNames`
(`cmd/panel/dbtool_gate.go:101–104`): 1924 must never route it (`:571–572`, `:643–654`). The 1925
door keeps its own state type beside `dbToolsState`, with the same end point.

**The pass record is the 1925 door's own.** The mint (random value, hash, single use, 60 s) is
shared; the record is not. The present `dbToolPass` holds the session hash, the user, the tool and
the host (`cmd/panel/dbtool_gate.go:142–148`). The 1925 record holds these and also the domain,
the database id and the database user id,
all chosen at mint time by the target function. Enter takes all of them from the record alone;
its body carries only `t`, and nothing in the address or the body can name another database.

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
    Sec-Fetch-Site: same-site or absent; when present, also Sec-Fetch-Mode: navigate and
            Sec-Fetch-Dest: document
    -> the pass is taken (spent) first; full admission; target re-checked (C.1); window record
       made (state "registering"); /v1/register; record re-checked (C.3);
       303 Location: /#s=<start code>   [amended 10 December 2026; was /#k=<window key>]
       an existing cookie is kept only when the door made it
       for this same panel session, otherwise it is replaced and the windows of the old set end
POST /.celikpanel/start               [added 10 December 2026] X-CDM-Start: <start code>; no
                                      body; the door's cookie; Sec-Fetch-Site same-origin or
                                      absent -> 200, the door's JSON (B.11) plus "window": <key>
POST /.celikpanel/end                 [added 10 December 2026] the key in X-CDM-Window, or for a
                                      beacon the form body k=<key>; the door's cookie;
                                      Sec-Fetch-Site same-origin or absent -> the window ends
                                      (its end call follows, C.5); 204
POST /.celikpanel/activity
    from the screens after the person's input; Sec-Fetch-Site same-origin or absent; X-CDM-Window
    -> admitted as use; the window's clock touched; the door then sends /v1/touch for the
       window's binding on the control socket (C.4); 200 with the door's JSON (B.11)
GET /.celikpanel/state                X-CDM-Window; Sec-Fetch-Site same-origin or absent; never
                                      counts as use; the door's JSON (B.11)
GET /.celikpanel/back                 303 to the panel's Databases page (B.11)
GET|HEAD /.celikpanel/ping            the card's reachability check (dbtool_gate.go:691-715)
GET /.celikpanel/ended?c=<code>       the door's page for that code (B.10)
any other /.celikpanel/...            the door's 404 page
/api/v1/presence                      refused: presence goes only through the door's route
/api/v1/...                           window key required; Sec-Fetch-Site same-origin or
                                      absent (as dbToolsFetchAllowed); GET, POST, PUT and DELETE only;
                                      admitted (use only when the door says so); proxied to
                                      the window's instance (B.4, B.5)
GET|HEAD anything else                a screen file from the pinned release, or the screens'
                                      index.html for an unknown path; no instance is asked; a
                                      request with Sec-Fetch-Site cross-site gets the door's
                                      start page instead
```

Every answer the door writes itself under `/.celikpanel/` and `/api/v1/` carries
`X-CelikPanel-Door: 1`; no answer from an instance can carry it (B.5).

> **Amendment of 10 December 2026 (decisions given to the other project that day, `ORTAK/NOTLAR.md`;
> built in slice S2b part A on 11 December 2026).** Four decisions change this section and B.9-B.11.
> What each replaces is marked where it stood.
>
> 1. **The start exchange.** The 303 after enter goes to `/#s=<start code>`, never `#k=`. The start
>    code is 32 random bytes, kept hashed, lives 60 s and is accepted once. It is bound to the
>    window record and to the browser's set (the `__Host-celikpanel_dbm` cookie) and is taken only
>    from the address and host name the window was opened from. As its first statement, the page
>    removes the fragment and sends `POST /.celikpanel/start` with `X-CDM-Start: <start code>`, no
>    body, the door's cookie, and `Sec-Fetch-Site` same-origin or absent. Only then does the door
>    make the window key (32 random bytes, kept hashed). It answers `200`, `application/json`,
>    `Cache-Control: no-store`, marked: the state object of B.11 plus `"window": "<key>"`. A code
>    that is unknown, spent or older than 60 s gets `410` with the generic page's code. A started
>    window's code is gone, so such a code names no live window and nothing ends. A code sent
>    with another set's cookie or from another address is refused with `403`. The window it
>    would have started has never been started, and no page can ever hold its key, so it ends
>    then (end call, C.5). A code that is not used ends its window the same way when it
>    expires. When the panel cannot check the sign-in, the start is refused with a passing
>    `503`. The code is kept and the page may send it again within its 60 s. A reload still
>    loses the key (memory only) and shows the generic page.
> 2. **`POST /.celikpanel/end`.** The key comes in `X-CDM-Window`, or for a beacon as the form
>    body `k=<key>` (`application/x-www-form-urlencoded`, at most 1 KiB). `Sec-Fetch-Site` must be
>    same-origin or absent, and the request comes with the door's cookie. The door ends that
>    window (its end call follows, C.5) and answers `204`, marked, whether or not the key named a
>    window, so the answer tells nothing. The screens call it from "Back to the panel" before they
>    go to `/.celikpanel/back`, and send it as a beacon on `pagehide`. A window whose page is gone
>    then ends within seconds, not at its idle limit. Only the window's own page holds its key:
>    memory only, never in an address, never sent to the instance (B.4).
> 3. **The cookie** is `__Host-celikpanel_dbm`: `Secure`, `Path=/`, no `Domain`, `HttpOnly`,
>    `SameSite=Strict`, a browser-session cookie (no `Expires`, no `Max-Age`). Its value is this
>    panel process's prefix, a dot, and 32 random bytes. ~~so a cookie of an earlier panel process
>    is read as "the panel was restarted".~~ *(Fix round 3: nothing is told from the prefix; a
>    cookie the door never issued, of an earlier process or made up, reads the general page.)*
>    The state object also carries `"panel_user"`, the
>    signed-in panel user's name, the door's value and never the instance's.
> 4. **One "over" rule.** On an answer marked `X-CelikPanel-Door: 1`, a `429`, or a `503` with
>    `Retry-After`, is passing: the screens show it in place and keep the window. Every other
>    error status on a marked answer means the window is over. If the request named a live
>    window, the door has ended that window before it writes the answer. The door's passing
>    troubles are all `503` with `Retry-After`: the panel cannot check the sign-in or the licence
>    right now; the instance did not answer; an instance answer the door refuses (B.5); a part of
>    the door this build does not carry; an error the door caught. When such a trouble does not
>    pass, the door stops the instance (part C of this slice) and the next answer is an end. An
>    answer not marked is the tool's own and is never followed (B.10).
>
> **Which request names a window.** A request names the window its `X-CDM-Window` key belongs to,
> and only when it comes from the window's own page. That page's requests are same-origin and
> carry the key; no other page can learn the key. So the door ends a window only for a refused
> request that carries the window's live key and that is refused after the fetch rule has passed.
> A refusal before the key is read, or with no key or an unknown key, ends nothing. Such a
> request is not the window's page, whatever status it is given, and a page that never held the
> key cannot end the window. The screens follow only their own window's answers.
>
> **Every answer the door writes, under the rule** (`cmd/panel/dbmanager_door.go`,
> `dbmanager_proxy.go`, `dbmanager_words.go`; `TestDBManagerOverRule` holds each row). *Fix round
> 1 of 11 December 2026 rebuilt this table from the code; the rebuilt table is in the as-built note
> after part C's amendment and replaces this one.*
>
> | Answer | Status | Side of the rule | The window it ends |
> |---|---|---|---|
> | Too many: requests in flight for a window (8), activity reports (10 a minute), enters from one address (30 in 5 minutes), screen requests without a live set (120 in 5 minutes) | `429` + `Retry-After` | passing | none |
> | The panel cannot check the sign-in or the licence right now (the admission's "status unavailable" codes) | `503` + `Retry-After` | passing | none |
> | The instance did not answer (no socket, refused, reset, past the ~~300 s~~ ~~345 s~~ 360 s deadline *(fix round 3; 23 December 2026)*) | `503` + `Retry-After` | passing | none |
> | An instance answer the door refuses (B.5, its headers over 64 KiB included) | `503` + `Retry-After` | passing | none |
> | A part of the door this build does not carry (a seam's production value) | `503` + `Retry-After` | passing | none |
> | An error caught in the door, nothing written yet | `503` + `Retry-After` | passing | none |
> | The key's window, without the door's cookie | `401` | over | the key's window |
> | The key's window, with another set's cookie | `403` | over | the key's window |
> | The key's window, from another host name of the panel | `421` | over | the key's window |
> | The key's window, from another address | `403` | over | the key's window |
> | The key's window, without the panel's cookie, or with another panel session's | `401` / `403` | over | the key's window |
> | The admission refuses (signed out, Log in as, Return, suspended, team member, address list, licence, any other refusal) | the admission's status | over | the key's window |
> | The window's idle or life is past | `401` | over | the key's window |
> | A method a route does not take; an upgrade; `/api/v1/presence`; an unknown `/.celikpanel/` path or a path under `/api/` outside `/api/v1/`, with a live key | `405` / `400` / `404` | over | the key's window |
> | A body over 1 MiB + 64 KiB, or of unknown length | `413` | over | the key's window |
> | A start code from another set or another address; the panel's cookie missing at start | `403` / `401` | over | the window never started |
> | Enter: an answer that failed while registering and is unknown | `503` + `Retry-After` | passing | the record that was being made (its end call is sent) |
> | A window the sweep could not check (the session row, the account, a rights read or the target could not be read; C.5) | `503` + `Retry-After` | passing | none |
> | The instance holds no sign-in for the window's binding (its `401` with `sign_in_required`, or a touch answering `touched: 0`) | `401` | over | the key's window (`DBM_ENDED_OPEN_AGAIN`) *(fix round 1, 11 December 2026: the "restarted" page and its ending of every window of the subscription are removed; see the as-built note after part C)* |
> | An instance's own `401` with any other code | the instance's `401` | passing: the instance's answer, unmarked | none |
> | A key whose window has ended | `410` | over | none: already ended (the cause is told only to its set at its address) |
> | An activity report for a window that ended while its touch ran | `410` | over | none: already ended (its cause) |
>
> **Refusals that never end a live window, with their stated statuses.** These come from a page that
> is not the window's, so they cannot be used to end someone's window:
>
> | Refusal | Status | Why it cannot end someone's window |
> |---|---|---|
> | `Sec-Fetch-Site` other than same-origin on `/api/v1/`, start, end, activity or state | `403` | Refused before the key is read. The window's page only makes same-origin requests. A page of another site, or of another port of this host, cannot end, start or act on a window, even with a key. |
> | A service worker's fetch (`Service-Worker` header) | `403` | Refused before anything else. The screens register none, so it is never the window's page. |
> | No key | `401` | Names nothing. |
> | A key that names no live window (wrong, made up, or of an ended window) | `410` | Names nothing. A made-up key cannot name a window. |
> | A start code that is unknown, spent or late | `410` | A started window's code is gone, so it names no live window. Opening an old history entry harms nobody. |
> | Too many from one address | `429` | Passing. |
> | A host name that is not the panel's | `421` | Refused before the routes. |
> | Enter refused: the pass spent, unknown, late or of another session; another site; a foreign Origin; the target check's refusal (C.7, its status or `409`); a stop of the instance owed (`DBM_STOP_PENDING`, `409`) | `403` / `409` | Enter creates; it names no existing window. |

**Who may fetch the screens.** The screen files are the pinned release's and hold nothing of any
person, so a same-origin or same-site request, or one with no fetch metadata (an address typed in),
gets them; without a window key they show only the door's "open the database from the panel"
page. A cross-site request gets the door's start page, so a link on another site cannot run the
screens with an address it chose. That the screens and their version can be read by anyone who
reaches the port is accepted: the version is also in the panel's own release notes. A screen file
requested with a valid `__Host-celikpanel_dbm` cookie does not count against the per-address limit
for requests without a tools session (120 in 5 minutes, `cmd/panel/dbtool_gate.go:164`); one
without it does, as today (`:670–671`).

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
host) is replaced, and every window of the replaced set ends with its end call (C.5), so a window
set never spans two panel sessions and no unreachable window keeps a binding. **Rejected:** requiring the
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
- The door bounds what an instance can send back, since the panel serves every customer: answer
  headers at most 64 KiB (the transport's `MaxResponseHeaderBytes`), control answers at most 64 KiB
  of body, and informational `1xx` answers are never forwarded (Go's reverse proxy forwards them
  unless told not to, so the door's proxy drops them explicitly and a test holds it).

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

> **Amendment of 14 December 2026 (a held request says whether it was passed on; D-024).** Every
> hold the door writes (an answer of its own, marked, that the one rule reads as passing: `429`,
> or `503` with `Retry-After`) carries `X-CelikPanel-Door-Sent` with exactly one of two values,
> and silence means nothing. `0`: the request was certainly not written to the tool's socket
> (the door answered before proxying, the dial found nothing, a limit of the door such as too
> many in flight, the screens' or the reachability check's own limit, the browser's side ending
> before the request was written). `1`: it was written, or may have been: the tool may have
> received it, and a change may have run. That covers a hold after the tool closed without an
> answer, after an answer the door refuses (`DBM_BAD_ANSWER`), after the browser's side ended
> while the door waited, after the door's own fault caught once the request was handed on, and
> an Open whose registration's result is not known (its connection to the tool's control socket
> was made, or the result is unknown); when in doubt, `1`. The door notes the hand-over with the
> standard library's client trace on the outgoing request: headers handed to the connection count
> as written even if the write then fails, since the door cannot tell that from a request the
> tool read. One place writes the header, the door's outermost writer (`dbmMarkSent` in
> `dbmWriter`), so no hold can be written without it. A reader that finds no header, or another
> value, reads "not known", as with a door that does not have this amendment. No other answer
> carries it: not an end, not a refusal, not the general answer a reader who is not the
> administrator gets in place of a cause, not an answer of the tool passed through. Status, code,
> `Retry-After` and the door's mark do not change, and neither do the errors that end a window.
> *(Corrected on 15 December 2026, after the alpha.169 real-system check:)* the words of a hold of
> `DBM_NOT_ANSWERING` or `DBM_BAD_ANSWER` follow the header. Marked `0`, they stay as they were
> ("… so nothing was done. Try again in a moment …"). Marked `1`, each code has its own sentence,
> the same for every reader, that never says nothing was done or to try again: the tool's answer
> did not come back (`DBM_BAD_ANSWER`: it was not one the panel passes on, so it did not come back
> to this window), so whether the request was done is not known; look at the result in the
> database before sending it again, since the change may already have been made (EN "The database
> tool's answer to this request did not come back, so it is not known whether the request was
> done. Look at the result in the database before you send it again: the change may already have
> been made. If the tool still does not answer, open the database again from the panel."; TR
> "Veritabanı aracının bu isteğe yanıtı geri gelmedi; bu yüzden isteğin yapılıp yapılmadığı
> bilinmiyor. Yeniden göndermeden önce veritabanında sonuca bakın: değişiklik zaten yapılmış
> olabilir. Araç hâlâ yanıt vermiyorsa veritabanını panelden yeniden açın."). The sentence is
> chosen in one place (`dbmAnswerWords`) from the mark the door's writer puts on that answer
> (`dbmAnswerMark`, the same reading `dbmMarkSent` writes; the writer reads its note once per
> answer, so the words and the header of one hold never disagree). Other holds keep their words
> whatever the mark. The header is the door's own: it is never taken from the browser's request and never
> passed from the instance's answer (B.4's allowlist and B.5's kept headers both leave it out).
> Go's transport sends a request again only on a connection it kept from an earlier answer, and
> then only a read (a `GET` without a body); a `POST`, `PUT` or `DELETE` is never sent twice.
> Tests through the real door: `cmd/panel/dbmanager_door_sent_test.go` and the over rule's table
> in `cmd/panel/dbmanager_door_test.go`.

### B.6 Limits

Request body at most 1 MiB plus 64 KiB headroom, the tool's own bound for signed-in routes
(`celikdbmanager/internal/core/httpapi/server.go:24–30`); header read 10 s; one total deadline per
proxied request of ~~300 s~~ ~~345 s~~ 360 s (*23 December 2026, the amendment that names
`v0.1.0-beta.6`*; long queries; *fix round 3 of 11 December 2026: above the
tool's own 330 s request for a structure change or a definition run, so the tool's own answer
comes first; the door's listener reads with a deadline of 360 s, above it*; *fix round 4 of 12
December 2026: 345 s is the one time at which the door gives up on an instance's answer, on
HTTP/1.1 and HTTP/2; nothing else in its way to an instance cuts a request earlier*); at most 8 requests in flight per window; the present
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

> **As built, 11 December 2026 (slice S2b, part A).** The panel's headers are set by a function
> that holds no panel state (`securityHeaders`, `cmd/panel/security.go`). To widen the policy
> only while the door listens, a new moving part would be needed: a flag kept in step with the
> listener. So the widening is in force in a build that carries the tool's screens, on HTTPS
> (`panelContentSecurityPolicyWith`). No released build carries them yet, so released panels
> are unchanged. When the tool is not installed, the widened policy allows a form post and a
> ping to a port where nothing answers.

### B.9 Window keys, and several databases per browser

~~At enter the door makes the window key (32 random bytes, kept hashed) and puts it in the 303's
fragment (`/#k=<key>`; a fragment never reaches a server or a log). The screens read it at start,
keep it in memory only, and remove the fragment from the address at once by replacing the history
entry.~~ *(Amended 10 December 2026: at enter the door puts a start code in the fragment,
`/#s=<start code>`. The screens remove the fragment at once and trade the code, once, for the key
at `POST /.celikpanel/start`, B.3's amendment. The key is never in an address.)* They send it as
`X-CDM-Window` on every `/api/v1/` and `/.celikpanel/` request. The door
checks it against the browser's window set; the tool never sees it. A request that carries a live
window's key beside a door cookie the door did not make for that window's set is refused
`403 DBM_ENDED_OTHER_SIGNIN`, and the window ends. Only someone who already holds the key can send
it, and a key that turns up beside a wrong cookie is treated as taken. *(Written down 12 December
2026, fix round 4: the code did this since part A, and the real-system step saw it.)*

~~A browser may record the address with the fragment before the screens remove it, and history may be
copied to other devices. That is enough protection because the key alone does nothing: the door
accepts it only together with the `__Host-celikpanel_dbm` cookie of the set it belongs to, which is
HttpOnly, and only from the client address the window was opened from (B.2). Whoever holds that
cookie at that address can already have the panel mint passes, which is the accepted limit of §A.
**Rejected:** a one-time value in the fragment exchanged for the working key (one more route, one
more state and two timing rules, and it defended only the case that limit already covers).~~

> **Amendment of 10 December 2026: the rejection above is overturned.** The other project showed
> with a real browser that the address with the fragment is recorded in the browser's history
> before the page can remove it, and it builds the page's half of the exchange. That changes the
> cost the rejection weighed. A key in history would work for as long as the window lives. A
> start code in history is spent within seconds, at the window's first request, and dies unused
> after 60 s. The key itself never enters an address. The door's cookie and the client address
> still bind the key as before. The exchange is B.3's amendment, point 1.

**Choice: several databases per browser, up to the existing limit of tools sessions per panel
session (5, `cmd/panel/dbtool_gate.go:88`).** The cookie names the browser's set; the key chooses
the window, its subscription, database, user and binding. Opening the same database as the same
user again replaces that window: the old window's next request gets the door's "this window was
replaced" answer and page. A sixth Open ends that panel session's oldest window, which then says
so. This is simple once each window has its own key: the cookie no longer chooses a binding, so
nothing about one window decides another. The 1924 door keeps one tool at a time.

A window that is reloaded loses its key (memory only): the screens start with no fragment and
show the door's generic "open the database again from the panel" page, the same as a visit without
a key; there is no separate "reloaded" page, since the door cannot tell the two apart. ~~The window
it held ends at its idle time.~~ *(Amended 10 December 2026: the page sends `/.celikpanel/end` as
a beacon on `pagehide`, so the window it held ends within seconds; only when the beacon is lost
does it end at its idle time.)* **Rejected:** keeping the key in `sessionStorage` (it would survive
a reload, but memory only was chosen); one database per browser at a time
(the reason for it was the cookie choosing the binding, which the key removes).

### B.10 The door's pages

The screens navigate to `/.celikpanel/ended?c=<code>` when an answer marked as the door's
(`X-CelikPanel-Door: 1`, B.3) carries a door code ~~;~~ *(amended 10 December 2026: and its status
means "over" under B.3's one rule; a marked `429`, or `503` with `Retry-After`, is shown in place
and the window kept)*; an error from an instance that copies a door
code is shown as the tool's own error, never followed. *(As built, 11 December 2026: the door has
already ended the window it names before it writes an "over" answer, so every page under
`/.celikpanel/ended` is served for a window that has ended; the cause is told only to a request
with `Sec-Fetch-Site: same-origin` and `Sec-Fetch-Mode: navigate`.)* The door renders the page for the code (it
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
  `/.celikpanel/back` *(amended 10 December 2026: after `POST /.celikpanel/end` for the window)*; the door answers it with a 303 to `https://<host>:<port>/databases`, where
  the port is the panel port recorded for the browser's window set at its first enter (the
  Origin's port when one was sent, otherwise the panel's first port). The `return_link` the
  instance's state carries (`celikdbmanager/internal/core/httpapi/panelway.go:181–191`) is never
  used by the screens.
- **The time left.** `GET /.celikpanel/state` (the screens' first request) and
  `POST /.celikpanel/activity` answer with the door's own JSON:
  `{"idle_seconds_left": n, "idle_minutes": m, "life_seconds_left": l}` *(amended 10 December 2026:
  plus `"panel_user": "<the signed-in panel user's name>"`, the door's value, which the screens show
  beside the connection's name; `POST /.celikpanel/start` answers the same object plus
  `"window": "<key>"`)*. The screens count down
  from it on their own clock, read `/.celikpanel/state` again before they warn, and show the warning
  "This window closes in 2 minutes without use" two minutes before the door's end, so the warning
  always comes before the door ends the window. They never take the time from the tool's
  `/api/v1/state`, whose idle is the registered backstop (C.4), 120 seconds later than the door's.
  **Rejected:** the screens polling the instance for the time left (the warning would come two
  minutes late, after the door had already ended the window).

---

## C. Opening, control calls and ends

### C.1 The target function

One function, `dbManagerTarget(caller, domainID, databaseID)`, decides the target, and answers
only when every condition holds. It has two parts, run back to back for every check.

**Part 1, one query:** the target, and the person's standing on its subscription.

```sql
SELECT d.id, d.name, s.id, u.id, u.username, u.password, ds.id, dst.name, ds.port, ds.cluster
  FROM databases_v2 d
  JOIN subscriptions s           ON s.id = d.subscription_id
  JOIN domains dm                ON dm.id = d.domain_id
  JOIN database_servers ds       ON ds.id = d.server_id
  JOIN database_server_types dst ON dst.id = ds.type_id
  JOIN database_user_grants g    ON g.database_id = d.id
  JOIN database_users u          ON u.id = g.user_id
 WHERE d.id = :database
   AND d.domain_id = :domain
   AND dm.subscription_id = d.subscription_id
   AND g.id = (SELECT MIN(g2.id) FROM database_user_grants g2 WHERE g2.database_id = d.id)
   AND s.status = 'active'
   AND ds.subscription_id = d.subscription_id
   AND u.subscription_id  = d.subscription_id
   AND u.server_id        = d.server_id
   AND ds.host IN ('localhost', '127.0.0.1', '::1')
   AND (   :caller_is_admin = 1
        OR s.owner_id = :caller
        OR s.owner_id IN (SELECT id FROM users WHERE parent_id = :caller))
```

**Part 2, the right:** unless the caller is an administrator acting as itself,
`effectiveSubscriptionRights(s.id).permissionRefusal("databases")` must be empty
(`cmd/panel/rights_gate.go:453–484`, `:487–505`, as `requireSubscriptionRight` uses it, `:805–818`).
The right cannot go into the same query: it is layered (the administrator's offer, the reseller's
set, the subscription's own set and an older add-on grant), and Go code reads and combines those
layers. Writing them again in SQL would make a second copy of the rights model that could drift
from the first. A change that lands between the two parts is seen by the next sweep, 30 s later.

**Last, the engine:** the returned engine (`dst.name`, `ds.port`, `ds.cluster`) must be one the
agent reported as running on this server at the last `Prepare` (D.4): MariaDB, or the PostgreSQL
cluster with that port. Anything else is refused with `DBM_NOT_LOCAL` (C.7).

What each condition does:

- `:caller` and `:caller_is_admin` come from the caller the admission rebuilt from the account's
  current row on this request, or in this sweep (C.5). The condition is the panel's own visibility
  rule (`visibleOwnerIDs`, `cmd/panel/authz.go:104–136`): an administrator reaches every
  subscription; a reseller reaches its customers' subscriptions (`users.parent_id`,
  `internal/db/migrations/003_authz.sql:14`); a customer reaches its own. A team member reaches
  none, and the admission refuses one first under the tools path (`cmd/panel/middleware.go:419–420`, `:631`). Under "log in as" the
  caller is the account being acted as. The admission honours that session only while its operator
  may still manage the account (`cmd/panel/middleware.go:227`,
  `cmd/panel/accounts_tenancy.go:297–316`).
- `s.status = 'active'` refuses a suspended or an expired subscription for every caller,
  administrators included. The suspension writes that column (`cmd/panel/suspension_state.go:287`;
  the values are at `internal/db/migrations/001_full_schema.sql:28`). The admission's own suspension
  check does not apply to an administrator (`cmd/panel/middleware.go:428`).
- `ds.subscription_id = d.subscription_id` is the condition today's `databaseIdentity` already
  makes (`cmd/panel/domain_backup_handlers.go:81–92`). Each `database_servers` row belongs to one
  subscription (`internal/db/migrations/001_full_schema.sql:211–226`), and its `host` defaults to
  `localhost`. A PostgreSQL row names its cluster
  (`internal/db/migrations/046_postgresql_clusters.sql:20`).
- **The main user** is the first grant by id, as today
  (`cmd/panel/database_tools_handlers.go:177–185`). The condition `g.id = (SELECT MIN …)` fixes that
  grant before the other conditions apply. So a first grant that fails them (a crafted row across
  subscriptions) refuses the Open; it never falls through to the next grant. If the main user has
  no stored password, the answer says so and Open is closed with the fix (G.3).

**When it runs:** when the pass is made, again at enter, and in every door sweep (every 30 s,
C.5), for each live window. A window whose check fails in the sweep ends at once with its page
(the cause names what changed: access, right, suspension or password). The function does not run
per proxied request or per screen file. A screen file is served without any window being named
(B.3), and a proxied request is decided by the window key and the window's record. At enter the
window record keeps the sealed password value the query returned, which is ciphertext already in
the panel's database. The sweep compares the value the query returns now with it, never decrypts
either, and ends the window when they differ (cause "password changed").

The pass route (H) checks rights before it asks for a pass, as every panel route does; the function
does not rely on that check, and neither does the door.

**A password changed outside the panel** (by the server's owner in the engine, by a program's own
installer, by a restore of the engine's data) is not seen by the panel. The stored value stays the
same, so the function still answers, and the open window keeps its engine session, which the engine
does not close on a password change. It is found only when the engine refuses the stored password.
At the next Open that is `DBM_PASSWORD_REFUSED` (C.7), with its fix on the card (C.3, G.3). Inside an
open window, it shows when the tool opens a new connection: the tool's own "the database refused
the sign-in", with "Open the database again from the panel" (S0).

Tests:

- A crafted grant row across subscriptions or database servers is refused, also when it is the
  database's first grant.
- A suspended and an expired subscription are refused to an administrator.
- A database server row of another subscription is refused, and so is one whose host is not local.
- **A raw change that no handler saw** (`TestDBManagerSweepEndsOnRawChange`): with a window open,
  the test changes rows directly in the panel's database, with no handler and no hook. It moves the
  subscription to another owner, moves the customer to another reseller, removes the `databases`
  right from the subscription's stored set, and replaces the sealed password. Each change ends the
  window within one sweep, with its page and its end call.

Today the user's query has no subscription condition
(`cmd/panel/database_tools_handlers.go:177–185`), and the schema allows a grant between any user
and any database (`internal/db/migrations/001_full_schema.sql:228–257`).

**Not in the beta:** "Open as {user}" for a user other than the main one, and Open for a database
whose domain was deleted (from its database server's list). Neither leaves a gap. The first needs
only `u.id = :user` taken from the database's grant list in place of the first grant. The second
needs a database-server pass route. Until then, such a database is managed from its database
server's page as today.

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
  read-only from the engine's configuration (the `socket` setting of every group the server reads,
  `[mysqld]`, `[server]`, `[mariadb]`, `[mariadbd]` and their versioned forms, as the engine's own
  `my_print_defaults --mysqld` prints them; the last value wins) and returns it to the door; with no
  setting it is the distribution's default, `/run/mysqld/mysqld.sock` on the supported systems
  (`internal/core/removal_traces.go:30` lists it). A socket that is not there, or that lies under
  a path the instance's sandbox hides (D.2), is a stated mismatch (`DBM_ENGINE_SOCKET`, C.7)
  rather than a failed connect.

  > **Amendment of 10 December 2026 (decision given to the other project that day).** A MariaDB
  > registration also carries `"connections": 2`, the bound of §I S0 item 9: one connection for
  > work and one to stop a running statement, so the tool can send the stop when the door ends a
  > window during a console statement. One case is accepted. The account's own connection limit
  > may already be used up by the customer's sites, so that the second connection cannot be made.
  > The running statement then goes on to its own time limit; the window is ended all the same.
  > PostgreSQL registrations are unchanged. Built with the registration in part B of slice S2b.

  > **Amendment of 13 December 2026 (slice S3, the planner's decisions 3 and 4).** PostgreSQL
  > registrations carry `"connections": 2` as well (the tool's member is engine-neutral,
  > `celikdbmanager/internal/core/control/control.go:555–556` at `a32c4f5`), for the same reason
  > and with the same accepted case. The registration's `language` is the panel page's interface
  > language, sent in the pass request's body (`{"language": "en" | "tr"}`, anything else refused
  > with `DBM_BAD_LANGUAGE` before a pass is made), kept with the pass and used at enter; without
  > it, the browser's `Accept-Language` as before (`cmd/panel/dbmanager_door.go`, `dbmPassLanguage`).

  > **Amendment of 25 December 2026 (the owner's word of that day: the tool wears the panel's
  > look).** A registration may end with two more members, each without the other: `"look"`
  > (`light` or `dark`) and `"style"` (`celik`, `sky`, `forest` or `amber`). The panel page reads
  > both off itself at the click, so a choice that follows the device is `light` or `dark` by then,
  > and sends them in the pass request's body beside `language`. They are untrusted text there: the
  > pass keeps one of these words or nothing, and what is not one of them is left out, never an
  > error (`cmd/panel/dbmanager_look.go`). They are sent only when the Agent's last `Prepare` for
  > the subscription named the installed release (`tool` in its answer, set after it compared the
  > program with the one it carries) and that release is `v0.1.0-beta.7` or later; an earlier one
  > refuses the whole registration. If the tool answers `unknown_field` all the same, the same
  > registration is sent once more without the two members, inside the one deadline of C.3. The
  > tool reads them once per window: after the panel's look is changed, the database is opened
  > again.

- **The databases the window may reach.** `databases` lists the databases of the same
  subscription and database server on which the panel records a grant for this user. In the panel
  way the tool connects only to the databases listed (S0, a requirement). Today the list is for
  display only (`celikdbmanager/internal/core/panel/panel.go:156–157`), and the PostgreSQL session
  opens a pool for any database it is asked for (`celikdbmanager/internal/engine/postgres/session.go:153–170`).
  Within the list, the user's own engine grants decide, as in any client.
- Older PostgreSQL databases on installed servers may still let every account connect. The
  panel removes that for new databases and offers to close it for older ones on the PostgreSQL
  page (`cmd/agent/pg_public_access.go:791`, `web/src/components/PostgreSQLManagement.tsx:166`).
  That is an existing condition of those servers and outside this design; the list above keeps
  the window from reaching such a database.

  > **Amendment of 10 December 2026: no separate word for `PUBLIC`.** On MariaDB 10.11 and later,
  > the sample rows a first-run step writes belong to the role `PUBLIC`. The tool names a
  > `PUBLIC` grant as `schema` (or `global`), which is enough for the door: no word of its own is
  > registered or shown. What is owed instead is an agent line that names three things to the
  > administrator: the `PUBLIC` rows, the nameless accounts, and the pre-10.11 rows of a
  > nameless account on a pattern that matches no existing database (rows the tool shows
  > nowhere). The line is assigned to the door's slice S2b, part C, beside the agent's other
  > reads for the door. Listed, not built.
- `secrets.password` is decrypted only for this call (as the import does,
  `cmd/panel/database_tools_handlers.go:474`); it is never sent to a browser, a log or an audit
  record, and no record keeps it. The registration's body is written by the door into one byte
  slice, sent, and cleared. The decrypted value is a Go string (`internal/secrets/secrets.go:185`)
  and cannot be cleared: it stays in the panel's freed memory until that memory is reused, as it
  does today for the import. *(Fix round 2, 11 December 2026, a limit of this part: `Decrypt`
  returns `string(plain)` (`internal/secrets/secrets.go:201`), so neither that string nor the
  opened buffer it was made from can be cleared, and the one retry after a failed connection
  (D.4) decrypts once more, leaving a second such copy; the byte slice of each body is cleared.)*
  The same holds in the instance: the tool
  hands the password to its drivers as strings
  (`celikdbmanager/internal/engine/postgres/driver.go:256`, `celikdbmanager/internal/engine/mariadb/driver.go:245`),
  so copies remain in the instance's memory until the instance exits. That is why the door stops
  every instance five minutes after its last window ended (D.5), and why C.5's bound counts that
  stop.

### C.3 The order of one Open

1. Panel page, click: an empty window is opened in the click, as today, and its way back to the
   panel page is cut (`web/src/lib/dbToolsOpen.ts:6–7`); the page keeps its own reference to it.
   While the window is still the empty `about:blank` document it has the panel's origin, so the
   page writes into that document itself, with DOM calls from the panel's own script (no script
   runs in the window): the sentence "Opening the database tool…" (G.2).
2. The page asks for a pass under the database's route (H). The panel runs the target function, asks the agent `DBManager.Prepare(sub)` (D.4), and
   mints the pass. No instance is started here. The page replaces the window's sentence with
   "Signing in as {user}…".
3. The page builds, in the window's own document, a form with `method="post"`,
   `action="https://<host>:1925/.celikpanel/enter"` and one hidden field `t`, and calls its
   `submit()` there. The form navigates its own window: nothing is posted into a named window from
   another document, no window name is looked up, and no new window is opened outside the click.
   The window keeps showing the sentence until the door's answer arrives.
4. The door spends the pass, admits, re-runs the target function, and **makes the window record
   first** (state "registering", holding the binding), then sends `/v1/register` (one total
   deadline of 20 s: connect, write, read, which covers a cold start). The tool bounds its own
   database sign-in at registration at 10 s (S0), so the door's deadline is the longer one: a
   registration the door gives up on is one the tool was still starting, not one still signing
   in.
5. After the answer it re-checks the record. If the record ended meanwhile, or the answer is a
   timeout, a reset or unreadable (the result is unknown), it queues `/v1/end` for that binding.
   The tool remembers a binding an end named while no sign-in had it, and refuses a registration
   with that binding at the moment it would become live (S0 item 6); so no registration can
   outlive its record, even one still signing in. On success the door answers 303 with ~~the window key~~ *(amended 10 December 2026: a start code, traded once for the window key, B.3's amendment)* (B.9).

> **Amendment of 13 December 2026 (slice S3, fix round 4).** As built in S3, the window opened in
> step 1 loads the panel's opening page (`GET /api/v1/dbmanager/opening`, same origin as the
> panel), a fixed empty document the page writes into, instead of staying `about:blank`. S3 first
> answered that page only to a browser signed in to the panel; on real systems Open then never
> worked, because the window's first document is a navigation and a navigation cannot carry the
> panel's sign-in proof (`401 SIGNIN_PROOF_MISSING`). The page is therefore a public path for
> exactly `GET` and `HEAD` of that path: it reads no session and answers the same bytes to
> everybody, since it holds nothing of the person. Nothing else became public: the pass request
> of step 2 is sent by the panel page and still carries the sign-in proof, and a request carrying
> an API token is still refused by the token layer before the page.

**A refusal at enter reaches the card.** States that arise only at enter (a refused password, a
privileged user, too many connections, a cap, a failed start, an unknown result) are shown in the
tool's window, which has left the panel's browsing-context group. The panel's reference reads
`closed`, so the card cannot see them, and the fixes (such as [Enter current password]) are on the
card. So the door keeps, in memory, the last enter refusal for each (panel session, database), for
ten minutes. The card's state read and the pass route consult it: the card shows that state with
its fix (G.3), and the pass route refuses with it until the cause is fixed or ten minutes pass.
The window's page says what happened and that "the panel's Databases page shows what to do",
with the link `/.celikpanel/back`.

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
click opens the tool; the address bar shows no fragment once the screens have started.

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
- *(Fix round 1, 11 December 2026, as built.)* A window's idle is fixed when it is entered: a
  later change of the panel's idle setting applies to windows opened after the change, so the
  door's clock never ends a window after the tool's registered idle would have.
- `life` = min(24 h, the panel session's remaining life). The tool refuses a life shorter than its
  idle or than 120 s (`check.go:36–46`): registered `idle` = min(idle, life), and when the remaining
  life is under 120 s nothing is sent; the door's page says the panel sign-in is about to end.

### C.5 Ends

**The sweep that sees 1925.** A door timer every 30 s walks every 1925 window (not the jars: the
present sweep walks jars, `cmd/panel/dbtool_jar.go:375–409`, and runs only when a 1924 request or a
pass triggers it, `cmd/panel/dbtool_gate.go:898`, `cmd/panel/dbtool_pass.go:117`). For each window
it reads the panel session row by its hash, as `dbtool_jar.go:391` does, rebuilds the caller from
the account's current row as the admission does, and decides by the table of admission refusals
below: the row gone, expired or idle; a "log in as" whose operator may no longer manage the account
(`cmd/panel/middleware.go:227`); the window's own idle or life past; the
licence (`panelLicenseStatus`, `cmd/panel/license.go:303`, read as `allowLicensedPanel` reads it,
`:279–300`); the administrators' address list for the address recorded at enter
(`adminSessionAddressAllowed`, `cmd/panel/panel_sessions.go:242`); the acting account's suspension
(`accountServiceSuspension`, `cmd/panel/suspension_handlers.go:771`); and the target function
(the person's standing on the subscription, the `databases` right, the grant, the subscription's
suspension, the sealed password value, C.1).

**Every end is confirmed.** Each end queues `POST /v1/end {"binding"}` for that subscription's
control socket. Each subscription has its own end worker, sending outside the lock, so a slow or
hung instance never delays another subscription's ends. An end's deadline is 25 s: the tool's end
waits up to 15 s for the ended sign-in's work to close (`celikdbmanager/internal/core/panel/panel.go:47`,
`:310–323`, with a one-minute write allowance, `celikdbmanager/internal/app/panelway.go:55–62`),
and a window ended during a running statement must not look like a failure. It is confirmed when
the tool answers `{"ended": 1}`, or `{"ended": 0}` with the binding remembered (S0: the tool keeps
a binding an end named while no sign-in had it, and refuses a later registration with it). An end
without a confirming answer (a timeout, a reset, an error) is sent again, three times in all over
about a minute and a half.
When it is still not confirmed, the door asks the agent to `Stop` that subscription (D.4): the
instance and everything in its memory go. That stop ends every window of that subscription, and
each of them shows the page "stopped to close a window safely" (G.4). If the agent cannot be
reached either, the subscription is marked "stop pending": its Opens are refused with
`DBM_STOP_PENDING` and the door asks the agent again every 30 seconds until the stop succeeds;
Services shows it.

**A hung instance.** When two `/v1/touch` calls in a row to an instance that has live windows
time out (each under its 15 s deadline; a touch does no work, so only a hang delays it), the door
asks the agent to
`Stop` that subscription at once, with the same page in its windows. A proxied request that takes
long is not a sign of a hang (a long statement may run up to the ~~300 s~~ ~~345 s~~ 360 s bound, B.6); the control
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

"Ends at once" means at the request that meets the refusal, or, when no request comes, at the next
sweep (within 30 s). So no window stays refused longer than its idle time, and every window that
ends sends its end call.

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
| Idle, life, other sign-in, refused address, window replaced, window set replaced at enter (B.3) | the door's own checks |
| *(Fix round 1, 11 December 2026, as built.)* A database user's password rotated after a transfer | `cmd/panel/transfer_rotation.go` (`runDatabaseUserRotation`): a check of that user's windows, after the write |
| *(Fix round 1.)* An application's database and user removed after its install failed | `cmd/panel/apps_handlers.go` (`removeAppDatabaseLedger`): a check of that database's windows, after the commit |
| *(Fix round 1.)* A started window that no request carrying its key named within 60 s of its start | the door's own timer: it ends with the general page and its end call |
| *(Fix round 1.)* At the next sweep (within 30 s), not at once: a domain's databases unbound when the domain is deleted (`domain_delete_saga.go`, `domain_delete_cleanup.go`); a copy's database and user removed after a failed copy (`database_tools_handlers.go`, `site_copy.go`); stored passwords sealed again (`secrets_migration.go`); the administrators' address list changed; the licence lapsed; a database or a user renamed | the sweep alone |

The sweep covers, within 30 s, any writer this list misses whose change the panel's database
shows (a grant, a right, an owner or reseller, a suspension, the stored password's value). A password
changed outside the panel is not such a change (C.1).

**How long a password can stay in an instance's memory after its window ended.** The tool's
registry wipes its copy when the end is confirmed. The copies its database drivers made stay in
the instance's memory until the instance's process exits (C.2). So the bound is the instance's
stop: the door stops every instance five minutes after the last window of its subscription ended
(D.5), whatever the tool's own state. While other windows of the same subscription stay open, the
instance runs on, and earlier passwords of that subscription may remain in its memory until their
last window has ended too. They are that subscription's own passwords, which the same instance
already serves. The tool's own idle clock (window idle + 120 s, ≤ 4 h 2 min, never past `life`,
≤ 24 h) is a further backstop.

| Case | At most |
|---|---|
| Normal: the end call is confirmed | the registry's copy: the call's time; the drivers' copies: until the instance stops, five minutes after the subscription's last window ended |
| Registration result unknown (the door gave up waiting) | the end is queued at once and the tool remembers the binding, so a registration still on its way is refused when it becomes live; then as the first row |
| The end call is not confirmed | three tries over about a minute and a half, then the agent's `Stop`: that time and the stop's time |
| Touch calls time out while windows exist (instance hung) | two timed-out calls (up to 30 s), then the agent's `Stop` |
| The agent cannot be reached for that stop | until the agent answers: the door asks again every 30 s, Opens of that subscription are refused (`DBM_STOP_PENDING`) and Services says so; a hung instance whose agent is also gone is the one case only a restart of the agent or the server ends |
| A lasting admission refusal (licence, suspension, address list, other) | the window ends at its next request or the next sweep (within 30 s); then as the first row |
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
| `DBM_REDUCED_PROTECTION` | verified, not blocking | the probe proved that an address rule the profile needs is not enforced on this server (D.3) | administrator → reads which rule and what it means; Open works; nobody can change it from the panel |
| `DBM_PROTECTION_UNKNOWN` | unknown, not blocking | the probe has never given a result on this server, or its latest run could not confirm the verdict proven earlier (D.3) | nobody → ~~the agent probes again at the next `Prepare`~~ *(amended 10 December 2026, as built: the agent probes again at its next `Render`: the first `Prepare` after an agent start, a `Prepare` after a failed `Render` or while work is owed, and the end of an engine's operation; and at `Install`)*; Open works with the rules rendered as last proven, or left out if never proven |
| `DBM_NOT_HTTPS` | prerequisite | panel without TLS | administrator → set `CELIKPANEL_TLS=1` and restart the panel (present words) |
| `DBM_PORT_IN_USE` / `DBM_PORT_SITE` | verified | 1925 taken by another program / recorded for a site | administrator → free it / move the site; the door retries by itself |
| `DBM_NO_PASSWORD` | prerequisite | target function: no stored password | the person → enter the user's current password (G.3) |
| `DBM_PROGRAM_CHANGED` | verified | program checksum differs from the one built into the agent | administrator → Services steps; Open closed |
| `DBM_TEMPLATE_CHANGED` | verified | a sealed template differs from CelikPanel's text (D.6) | administrator → "Take CelikPanel's" or keep it; Open works unless a breaking setting is in it |
| `DBM_BREAKING_SETTING` | verified | an effective setting breaks the tool or its isolation, named with its file (D.6) | the server's owner → removes or changes that setting in that file (or takes CelikPanel's template when the file is one); Open closed until then |
| `DBM_STATIC_ACCOUNT_CONFLICT` | verified | `Prepare`: a static account with the instance's name exists (D.4) | administrator → Services steps |
| `DBM_DID_NOT_START` | verified | deadline, reset or refused connect, and the agent reads the units failed (`start-limit-hit`, `exit-code`, `timeout`) | administrator → Services shows the result and last log line; Prepare resets on the next Open |
| `DBM_START_UNKNOWN` | unknown | deadline, reset or refused connect, unit state unreadable | anyone → try again; the panel resets the tool first |
| `DBM_PANEL_TOOL_DISAGREE` | verified | `422 invalid_field` or `409 binding_in_use` (`control.go:76–109`) | administrator → Services names the field |
| `DBM_CONTROL_REFUSED` | verified | the control socket refuses the panel | administrator → Services steps |
| `DBM_CAP_OWN` | verified | `409 cap_reached`, cap `account` or `panel_session` (`control.go:103–106`) | the person → sign out of the panel in other browsers, or wait {n} minutes after stopping use of a tool window; then Open works |
| `DBM_CAP_ALL` | verified | `409 cap_reached`, cap `all` | the person → try again in a few minutes (not their doing) |
| `DBM_PASSWORD_REFUSED` | verified | the tool's registration code (S0) | the person → enter the current password, or set a new one |
| `DBM_PRIVILEGED_USER` | verified | the tool's code (S0) | the person → give the database a user of its own as its first user |
| `DBM_TOO_MANY_CONNECTIONS` | verified | the tool's code (S0) | the person → stop another program on this database, or wait |
| `DBM_ENGINE_DOWN` | verified | the agent reads the engine unit stopped | administrator → start it on Services |
| `DBM_ENGINE_SOCKET` | verified | the MariaDB socket the engine is configured with is missing or hidden from the sandbox (C.2) | administrator → Services names the path |
| `DBM_RESTARTED` | verified | the door holds a live window, the instance answers `401 sign_in_required` (`wire.go:495–496`), and the agent reads a service invocation newer than the one recorded at enter (or the unit's last result is a kill); a `401` without that is the tool's own end of the sign-in and gets the generic page | the person → open again; every window of that subscription says so. *(Amended 11 December 2026, fix round 1: **not built.** Telling one instance from the next needs an instance identity, from the agent or from the tool; it was asked of the tool's project on 11 December 2026. Until then a `401 sign_in_required` or `touched: 0` ends only that window, with the general page.)* |
| `DBM_STOPPED_FOR_SAFETY` | verified | the door stopped the instance because an end was not confirmed or the instance hung (C.5) | the person → open again; every window of that subscription says so |
| `DBM_STOP_PENDING` | verified | that stop could not yet be done (C.5) | nobody → the panel keeps trying by itself; Opens of that subscription are refused until then; administrator → Services shows why |
| `DBM_STARTING` | prerequisite | the panel's start has not yet stopped the earlier instances (C.6) | nobody → the panel keeps trying by itself |
| `DBM_STOP_FAILED` | verified | the same, after two minutes (C.6) | administrator → Services shows the agent's reason; the panel keeps trying and opens the tool by itself *(fix round 3: while the Agent is away at the panel's start the panel's own `PANEL_STARTING` gate answers first, so no person sees this or `DBM_STARTING` then)* |
| `DBM_SUSPENDED` | prerequisite | the subscription is suspended | reseller or administrator → unsuspend |
| `DBM_LIFE_TOO_SHORT` | prerequisite | the panel sign-in ends in under two minutes | the person → sign in to the panel again |
| `DBM_INTERNAL` | verified | `500 internal`: nothing was registered (`control.go:107`) | anyone → try again; Services keeps the log line |
| `DBM_BAD_ANSWER` | unknown | a malformed or oversized control answer (B.5); *(fix round 3)* also the door's answer to a web answer of the instance that the door does not pass on (B.5: not JSON or an empty `204`, a `3xx`, headers over 64 KiB), passing, `503` with `Retry-After` | anyone → try again; the door sends an end for the binding first (C.3) |
| `DBM_NOT_LOCAL` | prerequisite | the target's engine is not one the agent reports running on this server (C.1) | administrator → none from the tool; the database is managed from its own page |
| `DBM_NO_SCREENS` | prerequisite | a build of the panel without the tool's screens (E.2) | administrator → install a published release |
| `DBM_PREPARING` | prerequisite | `Prepare` met a `Render` holding the tool lock past its wait (D.5) | nobody → try again in a moment |

The present door reasons stay for every admission refusal (the address change among them).

> **Amendment of 11 December 2026 (slice S2b part B, as built; nothing here changes a decision).**
> - **The pass route** is `POST /api/v1/domains/{id}/databases/{id}/tool-pass`. It answers
>   `{"action","pass","expires_in"}`: the form's action on 1925 and the pass in the body, never in
>   an address. Its order: the dispatcher's ownership and `databases` checks, an explicit refusal
>   of team members, a browser session only, `DBM_NOT_AVAILABLE` where the door is not bound, the
>   target function, the kept refusal (below), 20 presses per panel session in five minutes,
>   `DBManager.Prepare`, the engine check, the mint.
> - **The target function's words.** When the one query finds nothing, a second query with the
>   same joins and the same standing condition, but without the status and the host, only chooses
>   the words: `DBM_SUSPENDED`, `DBM_NOT_LOCAL`, or otherwise `DBM_NOT_YOURS` (403: deleted, not
>   the caller's, or a crossing row; the same words for all, so nothing can be probed). It never
>   turns a refusal into an answer.
> - **A kept refusal that refuses the pass.** Five refusals cannot be fixed by pressing again:
>   `DBM_PASSWORD_REFUSED`, `DBM_PRIVILEGED_USER`, `DBM_NO_PASSWORD_CHECK`,
>   `DBM_DATABASE_NOT_LISTED` and `DBM_PANEL_TOOL_DISAGREE`. Each refuses the next pass for the
>   same panel session and database until one of these happens: the main user, its stored
>   password, the engine, the port or the cluster changes; ten minutes pass; or an Open succeeds.
>   Every other refusal is kept for the card only.
> - **Codes added beside the table**, each mapped from the tool's code at `47879fe`:
>   - `DBM_NOT_YOURS` (403): the target function.
>   - `DBM_NO_PASSWORD_CHECK`: `no_password_check`.
>   - `DBM_DATABASE_NOT_LISTED`: `database_not_listed`, or `sign_in_failed` with that
>     `engine_code`. At `47879fe` it is a use-time answer (`403`); the registration does not send it.
>   - `DBM_ENGINE_UNREACHABLE`: `unreachable`.
>   - `DBM_SIGN_IN_SLOW`: `time_limit`.
>   - `DBM_SIGN_IN_FAILED`: `sign_in_failed`.
>   - `DBM_ENDED_WHILE_OPENING`: `ended`.
>
>   Each is a refusal at enter and over for its page. The tool's other request codes
>   (`unknown_field`, `duplicate_field`, `invalid_json`, `unsupported_content_type`,
>   `method_not_allowed`, `not_found`, `too_large`, `tls_failed`) are `DBM_PANEL_TOOL_DISAGREE`.
>   `unreadable_body` and `body_timeout` are `DBM_INTERNAL`. A code the door does not know, a
>   `cap_reached` without a known cap, and any answer other than `201` with a `connection` are
>   `DBM_BAD_ANSWER` (unknown: the binding goes to the end seam).
> - **`DBM_CONTROL_REFUSED`** is a connect to the control socket refused for lack of right
>   (`EACCES`, `EPERM`). Nothing was sent, and no second Prepare is made.
> - **No listener** (no socket file, or the connection refused) means nothing was sent. The
>   panel runs `DBManager.Prepare` once more and tries once more, within the same 20 seconds. If
>   there is still no listener, the answer is `DBM_DID_NOT_START` when the agent reads a unit
>   failed, and otherwise `DBM_START_UNKNOWN` (passing). Neither sends an end.
> - **The agent's calls.** `DBManager.State` is a read; `DBManager.Prepare` is a host change
>   under the service-lifecycle capability (3 minutes; the door's own deadline is 90 seconds).
>   Before this, the panel's call policy had no entry for either.

> **Amendment of 11 December 2026 (slice S2b part C, as built; nothing here changes a decision
> except where it says so).**
> - **The clock (C.4)** is as written. The window keeps its own life end, set at enter
>   (`dbmanager_door.go`, `lifeEnd`), so the sweep and each request read one value.
> - **The sweep (C.5)** runs every 30 seconds while the door listens (`dbmanager_sweep.go`). It
>   copies the live windows under the door's lock, checks each one outside it, and applies the
>   verdicts under the lock again. An idle verdict is dropped when the window was used in the
>   meantime. The order of the checks: the window's own idle and life; the panel session row by
>   its hash (gone, expired, idle, another account); the acting account as the admission reads it
>   (`403` suspended, `401` signed out); a "log in as" whose operator may no longer manage the
>   account; the administrators' address list for the address recorded at enter; the remaining
>   admission gates (licence, team member, any other); the target function; and then a comparison
>   with the target recorded at enter (the subscription or the user changed: `DBM_ENDED_DELETED`;
>   the sealed password changed: ~~`DBM_ENDED_PASSWORD`~~ `DBM_ENDED_OPEN_AGAIN` *(fix round 1)*; the server, engine, port, cluster, socket,
>   database or database user changed: `DBM_ENDED_OPEN_AGAIN`). A check that cannot be read
>   (the database, the account, a rights read, the target) ends nothing: the window is held, its
>   requests answer the passing `503` "the panel cannot check right now", and the next sweep
>   decides again. Raw changes in the panel's database (an owner or reseller moved, a right set
>   removed, the stored password replaced) are ended by the sweep alone.
> - **Immediate ends** go through `endWhere(filter, cause)`. The filter names a panel session, an
>   account, a subscription, a database, a database user or all windows; an empty filter matches
>   nothing. Sign-out, Log in as, Return and a database user's password change end at once with
>   their own page. Every other writer asks for a check (`recheck`): the sweep runs at once for
>   the windows the filter names, outside the writer's transaction and lock, so the verdict is
>   the sweep's own. Each call stands after the writer's commit and outside every transaction
>   and lock. A suspension change is covered where every committed suspension change already
>   wakes the suspension worker (`suspension_run.go`), not in each handler. Grants and users
>   removed sit in `database_access_users_change.go`, `database_v2_handlers.go` and
>   `database_grant_forms.go`; a database deleted in `database_delete.go`; a database or a port
>   moved in `postgresql_clusters_handlers.go`. The tool turned off ends every window before the
>   agent's removal (`dbtool_removal.go`), which is reached once slice S3 lists the tool.
>   `TestDBManagerImmediateEndsStayBesideTheirWriters` holds each placement.
> - **Every end is confirmed** as C.5 says, by one worker per subscription: three tries 20
>   seconds apart, each within the end's 25 seconds. When the third is not confirmed, the door
>   stops that subscription's instance for safety: every window of the subscription ends with
>   `DBM_ENDED_STOPPED`, a window still registering ends with it as soon as its registration
>   returns, and the agent's `Stop` is called (two minutes). While that stop is owed, the pass, the
>   enter and the registration of that subscription refuse with `DBM_STOP_PENDING` (`409`), and
>   the door asks the agent again every 30 seconds. After the stop succeeds, the ends still queued
>   are dropped: the instance and its bindings are gone.
> - **A hung instance.** Two touches in a row that pass their deadline, while windows of the
>   subscription are live, start the same stop for safety.
> - **The unused-instance stop.** An instance is stopped five minutes after the last window of its
>   subscription ended, or at the next tick after a suspension verdict, when nothing is open for
>   the subscription (no window, no unspent pass), no end is queued and the panel started that
>   instance itself since its own start. ~~A failed unused stop is not retried: the next Open starts
>   the instance again, and the next unused period stops it.~~ *(Corrected by fix round 1: a failed
>   unused stop is asked again at every tick while it is due.)*
> - **Use.** Only the window's activity report (`/.celikpanel/activity`) counts as use. A proxied
>   request does not, so the door's idle clock is the person's activity, as C.4 says.
> - **The tool lost the sign-in.** When the instance answers `401 sign_in_required`, or a touch
>   answers `touched: 0`, the window ends with `DBM_ENDED_OPEN_AGAIN` and its end call. ~~The page
>   "the tool was restarted" (`DBM_ENDED_TOOL_RESTARTED`, the design's `DBM_RESTARTED`) is shown
>   only with proof that the instance was killed: the agent's state reads the service's result as
>   a signal, a core dump, the memory killer or the watchdog. Then every live window of that
>   subscription ends with that page.~~ *(Removed by fix round 1: the unit's result is no proof
>   once the service has started again; the page and its code are gone.)* **Differs from the design, and is open:** the design proves
>   a restart by a newer instance; the agent reports no instance identity and the tool's answers
>   carry none, and systemd clears the result when the service starts again. So after a
>   re-activation the generic page is shown. Proving the restart needs an instance identity from
>   the agent (its invocation) or from the tool.
> - **The panel's start (C.6)** is as written: the door stays closed with `DBM_STARTING`, asks
>   the agent's `StopInstances` (one minute per call) after 2, 4, 8, 16 and 30 seconds and then
>   every 30 seconds, and binds only after a success. After two minutes the state is
>   `DBM_STOP_FAILED` with the agent's reason, or `DBM_AGENT_NOT_ANSWERING`; the line is logged
>   once. *(Fix round 3, as seen on real systems: with the Agent away at the panel's start, a
>   person meets the panel's own "starting" gate first, `503 PANEL_STARTING`, and never sees
>   `DBM_STARTING` or `DBM_STOP_FAILED`; see the note after part C.)* **The clean stop:** closing the door stops the timers, closes the listener and asks
>   `StopInstances` in the same moment, for at most five seconds. If it fails, the next start's
>   stop covers it. *(Fix round 1: the panel now waits for that close before it exits; see the
>   note below.)*
> - **The agent's calls.** `DBManager.Stop` and `DBManager.StopInstances` are host changes under
>   the service-lifecycle capability, with three minutes, like `Prepare`. They change unit state
>   under the tool's lock and may wait behind an `Install`, a `Remove` or a `Render`. The door
>   bounds its own calls: two minutes for a stop, one minute at start, five seconds at the clean
>   stop.
> - **States (C.7).** Every code the door can show has a row of kind, who acts and the next action
>   (`dbmanager_states.go`). The enter page and the JSON answer carry them. ~~`DBM_RESTARTED` is
>   `DBM_ENDED_TOOL_RESTARTED`, and~~ *(removed by fix round 1)* `DBM_STOPPED_FOR_SAFETY` is `DBM_ENDED_STOPPED`. Codes added:
>   `DBM_STOP_PENDING` (verified; nobody acts, Opens resume when the stop succeeds) and
>   `DBM_AGENT_NOT_ANSWERING` (unknown; nobody acts, the panel keeps trying by itself).
> - **No schema step.** Part C keeps everything in memory. A panel restart forgets the stops it
>   owed, and its start stops every instance (C.6).

> **As built, 11 December 2026 (slice S2b, fix round 1 after the two independent reviews).** Each
> point below is what the code does now; where it corrects the notes above, it says so.
>
> 1. **The door is bound exactly while the tool is installed.** A removal first sets a "being turned
>    off" mark that refuses passes and enters (`DBM_REMOVING`), ends every window with its end
>    call, and then calls the agent; when the removal went through, the 1925 listener closes
>    (`DBM_OFF`); when it failed, the mark goes and the door stays as it was. While the door listens,
>    every tick reads the installation: "not installed" ends every window and closes the listener; a
>    read that failed closes nothing. A door closed as not installed binds again only through the
>    timer, which reads the installation, asks `StopInstances` first and then binds, so B.1's
>    sentence (the door binds only while the tool is installed) holds in every direction.
> 2. **The panel's stop.** The 1925 door now closes beside the panel's own shutdown with its own
>    five seconds, and the panel waits for that close (at most five seconds and one more) before it
>    exits, so `systemctl stop` and an update's stop ask `StopInstances` once before the process
>    ends; when the agent does not answer in time, the next start's stop covers it (M says what
>    holds the bindings meanwhile).
> 3. **No "restarted" page.** A `401 sign_in_required` or a touch answering `touched: 0` ends that
>    window alone, with the general page and its end call; the unit-result reading and
>    `DBM_ENDED_TOOL_RESTARTED` are removed. C.7's `DBM_RESTARTED` is not built (see its row).
> 4. **One safety stop.** A confirmed stop covers the ends of the bindings whose registration
>    connected before it (they are dropped, the instance's memory is gone); a window that registers
>    after the stop, or while a `Prepare` ran during it, is ended by its own end call as usual, so a
>    later window is never cut by an earlier stop.
> 5. **A stranger cannot end, start or wear down a window.** No request runs the sweep (only the
>    timer and a writer's check do), and the sweep's set check is linear. A key or start code that
>    names no live window is counted against the address's limit first (`429` when over). `/end`
>    ends a window only when it carries the window's key and the cookie of the window's own set (a
>    beacon carries the cookie). After the fetch rule passed, an unknown door path, a path under
>    `/api/` outside `/api/v1/`, and the other refusals name the window only for a same-origin
>    request; a cross-site request is refused with `403` and ends nothing.
> 6. **What the browser never gets, and what never sticks.** No trailer of an instance's answer
>    reaches the browser, announced or not. Every goroutine of the door recovers; an agent or
>    control call that panics is a failed call with no known result, and every section under the
>    door's lock releases it by `defer`; a record left registering on any way out (a panic
>    included) ends with its end call. A started window that no request carrying its key named
>    within 60 seconds ends with its end call (C.5's table).
> 7. **An instance that is gone.** Two dials in a row that find nothing to connect to (the HTTP
>    socket, or the control socket at a touch) end the subscription's windows with "not reachable";
>    one such dial stays passing.
> 8. **The pass route.** Its press limit comes before anything is read or audited. A refused press
>    is audited at most once per panel session, database and code within ten minutes. One
>    `Prepare` runs per subscription at a time (the Opens meanwhile share its result); at most
>    eight Opens wait for one, and the ninth is told "busy" (`DBM_BUSY`, passing) without an agent
>    call. No page load or poll reaches `Prepare`: only the Open button's press and enter's one
>    retry do.
> 9. **The registered list.** The list of databases registered with a window is read with the same
>    domain and subscription condition as the target function. Every sweep reads it again (one
>    read per database user and server in a sweep): a database that left it ends the window with
>    the general page; a database added ends nothing. With 50 windows a sweep makes about 200 small
>    reads every 30 seconds.
> 10. **Checks beside two more writers.** A database user's password rotated after a transfer and
>     an application's database removed after a failed install are checked at once, after their
>     writes. The other writers C.5's table names are seen at the next sweep. A stored password
>     changed by anything but the password's own page reads the general page; the sweep compares
>     the stored values and decrypts nothing.
> 11. **The window's idle** is fixed at enter (C.4).
> 12. **Words.** A suspended subscription has its own page (`DBM_ENDED_SUBSCRIPTION_SUSPENDED`);
>     "stop pending" says the tool is being stopped for safety and to open again in a minute; each
>     refusal at enter says its own next step (the shared "the Databases page shows what to do" is
>     gone). The panel's own call policy refusing a service call on this server's system is its own
>     state, `DBM_PLATFORM_REFUSED`, at the panel's start and at an Open (the policy's classes are
>     unchanged).
> 13. **Corrections to the notes above.** A failed unused stop is asked again at every tick while it
>     is due. A stored password that changed is the general page, not `DBM_ENDED_PASSWORD`.
>
> **Every answer the door writes, under the one rule, rebuilt from the code** (`dbmanager_door.go`,
> `dbmanager_proxy.go`; `TestDBManagerOverRule` holds the rows):
>
> | Answer | Status | Side | The window it ends |
> |---|---|---|---|
> | Too many: in flight for a window (8), activity reports (10 a minute), enters from one address (30 in 5 minutes), screen requests and unknown keys or start codes from one address without a live set (120 in 5 minutes) | `429` | passing | none *(fix round 2, a note: behind a busy shared address, the page of a window that has ended may read this "wait" before its cause, since its ended key counts against that address's budget; a live window is never counted, so nobody is kept out of a live window)* |
> | The panel cannot check the sign-in or the licence; a window the sweep could not check | `503` + `Retry-After` | passing | none |
> | The instance did not answer (once); an instance answer the door refuses; a part this build does not carry; an error caught in the door | `503` + `Retry-After` | passing | none |
> | Enter: the tool is busy preparing (`DBM_BUSY`, `DBM_BUSY_OTHERS`), or the start is unknown (`DBM_START_UNKNOWN`), or the registration's answer could not be read (`DBM_BAD_ANSWER`) | `503` + `Retry-After` | passing | the record being made, when its registration result is unknown (end call sent) |
> | Enter: the registration's result is unknown and the agent reads the tool's start as failed (`DBM_DID_NOT_START`) *(fix round 2: the row follows the code; enter is a navigation, so the page is what counts)* | `409` | over | the record being made (end call sent); its page says to open again from the panel once the tool starts |
> | Enter: the door closed, stopped listening, or a removal was marked while the registration was under way *(fix round 2)* | `409` (`DBM_OPEN_AGAIN`) | over | the record being made (end call sent when it was registered) |
> | The key's window: no door cookie / another set's cookie / another host name / another address | `401` / `403` / `421` / `403` | over | the key's window |
> | The key's window: no panel cookie, another panel session, another account | `401` / `403` | over | the key's window |
> | The admission refuses (signed out, Log in as, Return, suspended, team member, address list, licence, any other) | the admission's status | over | the key's window |
> | The window's idle or life is past | `401` | over | the key's window |
> | A method a route does not take; an upgrade; `/api/v1/presence`; a body over the bound or of unknown length | `405` / `400` / `404` / `413` | over | the key's window |
> | An unknown `/.celikpanel/` path, or a path under `/api/` outside `/api/v1/`, same-origin with a live key | `404` | over | the key's window |
> | The instance holds no sign-in for the binding (`401 sign_in_required`, `touched: 0`) | `401` | over | the key's window |
> | The second dial in a row that finds no instance (HTTP or control socket) | `410` | over | the key's window, and every live window of its subscription |
> | A start code from another set or address; the panel's cookie missing at start | `403` / `401` | over | the window never started |
> | *(Fix round 3, as seen on real systems)* Concurrent Opens of the same database as the same user in one browser: each new window replaces the earlier one (B.9), so the earlier start codes name nothing; a code traded a second time | `410` (`DBM_OPEN_AGAIN`) | over | none: the replaced windows already ended |
> | A key whose window has ended; an activity report for a window that ended while its touch ran | `410` | over | none: already ended |
>
> | Refusal that never ends a window | Status |
> |---|---|
> | `Sec-Fetch-Site` other than same-origin on `/api/v1/`, start, end, activity, state; a cross-site unknown door path or path outside `/api/v1/` | `403` |
> | A service worker's fetch | `403` |
> | No key; a key or start code that names no live window | `401` / `410` (`429` over the address's limit) |
> | `/end` without the window's own set cookie | `204`, nothing ends |
> | A host name that is not the panel's | `421` |
> | Enter refused (pass, origin, target check, a stop owed, the tool being turned off) | `403` / `409` |
> | The pass route: an API token, even beside a panel session *(held by a test since fix round 2)* | `403` |
> | The pass route: Opens of eight subscriptions are being prepared and this Open is for another (`DBM_BUSY_OTHERS`), or eight Opens already wait for this subscription's preparation (`DBM_BUSY`) *(fix round 2)* | `503` + `Retry-After` |

> **As built, 11 December 2026 (slice S2b, fix round 2 after the re-review of round 1).** Each point
> is what the code does now; where it corrects the notes above, it says so.
>
> 1. **The eight places count subscriptions, not Opens.** At most eight subscriptions are prepared
>    at once; an Open for another subscription meanwhile is told the tool is busy getting ready for
>    other accounts (`DBM_BUSY_OTHERS`, passing, its own words and its own row). An Open that joins
>    the preparation already under way for its own subscription takes no place; at most eight Opens
>    wait for one subscription's preparation, and the next is told the panel is already getting the
>    tool ready for that subscription (`DBM_BUSY`). A preparation keeps its place until the agent
>    answered, even when every Open waiting for it has left. This corrects point 8 of round 1's note.
> 2. **Nothing registers once the door is closing.** The door's close (the panel's clean stop, the
>    tool found not installed by the timer or after its removal, the listener lost) marks the door
>    shut before it ends any window, and a removal marks itself before it ends any window. While
>    either mark holds, no registration is sent (the check is made immediately before each send) and
>    a registration that returns ends its record with its end call instead of going live; the enter
>    answers "open again" (`409`). A registration already on its way when the mark is set can still
>    reach the tool; its window never goes live and its end is sent (or, at the panel's stop,
>    covered by the instances' stop).
> 3. **The end of a registration whose window is already gone** carries the subscription's stop count
>    taken when the registration connected: when the window ended before its registration
>    connected, the connection owes one more end of its binding, so a stop confirmed before that
>    connection is never taken as its cover (a second end of a binding the tool already ended is
>    answered "remembered").
> 4. **The tool removed beside the panel** (the timer reads "not installed" while the door listens)
>    covers every end owed, as the removal through the panel does: no queued end retries into a
>    safety stop whose cause would be wrong.
> 5. **A removal's first step** ends every window with "the server's administrator is changing the
>    database tool; open it again from the panel" (`DBM_ENDED_TOOL_CHANGING`), true also when the
>    removal then fails and the tool stays. A removal that went through closes the door, and the
>    windows left then read "turned off".
> 6. **Words for who reads them.** The pages of the tool's own state (not reachable, panel and tool
>    disagree, did not start, refused the panel's connection, cannot open now) name no page this
>    slice does not build. A customer or reseller reads that the server's administrator acts; the
>    administrator, and only the administrator (the window's or the Open's person, the account
>    acted as under Log in as), reads the tool's unit names to look at on the server. The ended page
>    rendered from its address alone gives the plain words.
> 7. **The "restarted" lines** of D.1, D.4, D.10, G.3, G.4, part I and part L now say what the code
>    does: a window whose instance holds no sign-in for it ends at its own next request or touch,
>    with the general "open again" page and its end call.

> **As seen on real systems, 11 December 2026 (slice S2b with part D, the real-system step on
> Debian 13 and Ubuntu 24.04 with a lab-only build, and fix round 3 after it).** No security
> failure was found. Each point is what the code does now; where it corrects the notes above, it
> says so.
>
> 1. **The forwarded path was wrong, and is corrected (B.2, B.3).** The door forwarded the
>    admission's copy of the request, whose path is the fixed admission path, so every `/api/v1/`
>    request reached the instance as `/dbtool/celikdbmanager/`; the tool answered its index page and
>    the door refused that answer (`503 DBM_BAD_ANSWER`). No database could be used through the
>    door. Now the person's own request is forwarded: its method, path, query and body, exactly as
>    the door's path rules admitted them; the admission still sees the fixed path. No test had
>    caught it because the test instance recorded only the headers and the host and answered the
>    same JSON to every path; it now records the request line and the body, and a test fails if the
>    admission path ever reaches an instance. B.2's sentence ("`/api/v1/` through the reverse proxy
>    to a Unix socket per subscription") is true now.
> 2. **The door's path rules against the forwarded path, looked at again.** Each of these is
>    refused by the door before any instance is asked, and a test holds each with the instance's
>    count of requests unchanged: an encoded separator (`%2F`, `%5C`, and a raw `\`, which the
>    request's escaped form carries as `%5C`), an encoded dot (`%2E`), a double slash (also at the
>    start), dot segments, a path under `/api/` outside `/api/v1/`, and `/api/v1/presence`. An
>    absolute-form target is admitted only for the panel's own host names and reaches the instance
>    in origin form (its path and query only). A path below `/api/v1/presence/` reaches the
>    instance and is the tool's own `404` (its presence route takes the exact path only).
> 3. **State and Prepare name a failed unit (D2).** In the lab the Agent's State answered OK with no
>    finding while the three units of an instance had hit their start limit. Both now carry, for
>    each failed unit of the subscription, the finding below; it does not close Open, and a State
>    read changes nothing. What resumes it: the next Open's Prepare resets the failed units
>    (`systemctl reset-failed`) and starts the sockets again (D.4 step 7), as the code did before.
>
>    | Code | Kind | When |
>    |---|---|---|
>    | `DBM_UNIT_FAILED` | verified | State's and Prepare's finding: a unit of the subscription's instance is failed, with its result, and for the service the restarts systemd counts *(fix round 4: systemd counts none for a socket, whose words name its result alone)*; the server's administrator reads why in its log (`journalctl -u <unit>`); the next Open resets the failed units and starts the sockets again (Prepare says that it does so); State changes nothing |
>
> 4. **The administrator's copy names the real unit (D3).** Where the door knows the subscription
>    (a window, an enter or an Open past the target check, an ended window's own key), the
>    administrator's words for "did not start", "not reachable", "panel and tool disagree" and
>    "refused the panel's connection" name `celikpanel-dbmanager@<N>.service` (and the sockets
>    with their number) in place of "@N, where N is the subscription's number". Where it does not,
>    the earlier words stay. Nobody else reads a unit name.
> 5. **No "the panel was restarted" (D4).** A made-up cookie with a made-up key was told "the panel
>    was restarted". The door cannot tell a cookie of an earlier panel process from a made-up one
>    (its prefix is random and no earlier process's prefix is kept), so every key or cookie the
>    door never issued reads the general `DBM_OPEN_AGAIN` page; the code
>    `DBM_ENDED_PANEL_RESTARTED` and its words are gone (B.3's amendment point 3 and G.4 are
>    corrected in place).
> 6. **"Did not answer" says what helps (D9).** With the instance's sockets gone only a new Open
>    brings them back, so `DBM_NOT_ANSWERING` now reads: EN "The database tool did not answer just
>    now, so nothing was done. Try again in a moment; if it still does not answer, open the
>    database again from the panel." / TR "Veritabanı aracı az önce yanıt vermedi; hiçbir şey
>    yapılmadı. Birazdan yeniden deneyin; yine yanıt vermezse veritabanını panelden yeniden açın."
> 7. **`DBM_BAD_ANSWER`** is also the door's answer to a web answer of the instance that the door
>    does not pass on (C.7's row is corrected in place).
> 8. **The panel's start with the Agent away (C.6).** A person meets the panel's own "starting" gate
>    first: the pass route answers `503 PANEL_STARTING` ("Panel management is still starting…") and
>    the page "The panel is starting"; `DBM_STARTING` and `DBM_STOP_FAILED` are not seen, also at
>    2 min 18 s. What the step saw: with the Agent unable to start, an instance ran with no window
>    for 2 min 52 s, from the panel's stop until the Agent was back and the new panel stopped it;
>    it could not be reached meanwhile (the door was not bound, and its sockets are the panel
>    account's only, 0600). Only the Agent can stop an instance; this is C.6's behaviour.
> 9. **Concurrent Opens in one browser** answer `410 DBM_OPEN_AGAIN` for the earlier start codes
>    (the rebuilt table above has the row): each new window of the same database and user replaces
>    the earlier one (B.9), so their codes name nothing.
> 10. **An owner's edit of the template (D).** Taking the helper's line out of the rendered template
>     is the server owner's change: `DBM_TEMPLATE_CHANGED` and `DBM_PROTECTION_REDUCED_BY_OWNER`
>     name the file, nothing is rendered over it, and Open keeps working; the lab saw exactly that.
>     Part D's fix round 1 closes Open only for a line that is missing with no file of the owner's
>     to explain it. No sentence of this design says otherwise.
> 11. **The door's two bounds against the tool's (fix round 3, from the tool's project's note of
>     11 December 2026).** The door's transport keeps an idle connection to an instance 20 s, under
>     the tool's 30 s idle close, so a write is never sent on a connection the tool has just closed.
>     The door's deadline for one proxied request is 345 s, above the tool's 330 s request for a
>     structure change or a definition run (300 s for the statement), so the tool's own answer comes
>     first; the door's listener reads with a deadline of 360 s, since on HTTP/1.1 Go's server ends
>     a request whose read deadline passes. **Known bounds, not changed:** a console script in the
>     tool has no total bound, so the door's cut can still end one, and the page then cannot say how
>     far it got; a registration can take about 25 s in the tool's worst case against the door's
>     20 s, and the door's end call for that unknown result is remembered by the tool, so nothing
>     goes live behind it; the tool's HTTP socket takes 32 connections at once and closes one more
>     as it is accepted, which the door reads as "did not answer" (passing, `503` with
>     `Retry-After`).
> 12. **What waits (open acceptance items; no release is promised).** The checks that need the
>     tool's screens behind the door (the page's half of the contract is the other project's work);
>     port 1925 opened by the panel's firewall, which comes with the screens slice (S3); the words
>     that point to a card and a control the screens slice brings (`DBM_OFF` "turn it on in the
>     panel", `DBM_NOT_AVAILABLE` "the panel says why on the database's card"); and the next
>     real-system check: point 1 with a real instance on both systems, and the items the step did
>     not run (MariaDB only, a kept guard and helper copy, the submission exception on and off,
>     Log in as and Return).

> **As seen on real systems, 12 December 2026 (slice S2b, the second real-system step on Debian 13
> and Ubuntu 24.04 with a lab-only build of fix round 3, and fix round 4 after it).** No security
> failure was found. Each point is what was seen, or what the code does now.
>
> 1. **The release and its check.** The tool's signed release `v0.1.0-beta.1` was checked against
>    the pinned key before use, and the check said yes. The door served its screens unchanged.
> 2. **The page's side held behind the real door.** The start code left the address before
>    anything else; nothing was kept in the browser's storage, and the page could read no cookie;
>    every file came from the door's own origin with its right type; activity was sent at most once
>    a minute after input; tab close and Back ended the window at once; marked errors went to the
>    door's ended page. Sign-out, a panel restart, Log in as, Return and a suspension each ended the
>    window with its own words.
> 3. **What reached the instance** (a tap on its socket). Only the allowed header names (`Host`,
>    `Accept`, `Accept-Encoding`, `Accept-Language`, the three `Sec-Fetch-*`; for writes also
>    `Content-Length`, `Content-Type`, `Origin`, `X-CDM-Request`) and the binding; never a cookie,
>    the window key, `Authorization` or the start code. No path the door refuses reached it. The
>    bodies were equal on both sides, both ways.
> 4. **Body bounds.** Bodies of up to 1,048,000 B passed. At 1,100,000 B the tool answered its own
>    `400` ("larger than 1 MiB") and the window stayed. At 1,200,000 B, above the door's bound, the
>    door answered `413 DBM_ENDED_TOO_LARGE` and ended the window. A 3 MiB answer arrived whole,
>    streamed.
> 5. **The tool's console stops a statement at about 58 s** (its own 60 s limit) and answers `200`;
>    statements meant to sleep 280 s and 400 s ended there. The door's 345 s deadline was reached
>    only with an instance frozen by hand: `503 DBM_NOT_ANSWERING` with `Retry-After`, the window
>    kept, and the first request after the instance went on was answered `200`.
> 6. **One connection per PostgreSQL sign-in.** While a console statement runs, every other request
>    of the same sign-in waits about 10 s and gets the tool's `409 connection_busy`. On MariaDB the
>    short requests were answered at once.
> 7. **The door after a removal beside the panel (B.1).** One second after the Agent's removal was
>    called directly, 1925 was still bound. The code closed it only at the timer's next beat, and
>    a live window's request meanwhile was answered "did not answer", then "not reachable" (read
>    from the code; the step sent no such request). Now a live
>    window's request whose dial finds no instance reads the installation once (the dials of the
>    same moment share that read). When the Agent answers "not installed", the request is answered
>    `410 DBM_ENDED_TURNED_OFF`, every window ends, and the listener closes at once. A read that
>    fails, a tool partly installed or still installed keep the dial's own count as before. An Open
>    meanwhile is told `DBM_OFF` by the Agent's Prepare. Otherwise the timer's next beat closes
>    the listener, and the beat after the next install binds it again, without a panel restart. A
>    removal through the panel is unchanged: its windows end first ("being changed"), and the
>    listener closes when the removal answers.
> 8. **One time at which the door gives up (B.6).** The step's "335.6 s" was the driving page's own
>    timer. By the clock the answer came 345 s after the request, and the door's own clock of the
>    window agreed. There is no second bound. A test holds the time on HTTP/1.1 and HTTP/2. The
>    listener's 360 s read deadline is not a second time either: with Go 1.26.5 a read deadline
>    that passed while the door waited for the answer did not end an HTTP/1.1 request whose body
>    was read (point 11 of the 11 December note said it would); it bounds the reading of a request
>    and stays above 345 s.
> 9. **`DBM_UNIT_FAILED` for a socket** read "failed with result service-start-limit-hit after -
>    restarts". systemd counts no restarts for a socket, so a socket's words now name its result
>    alone, and the count is named only where systemd gives one (the service). These words are the
>    Agent's finding; no page shows them.
> 10. **Three more denied groups of system calls (D.2).** The release's own unit denies `@privileged`,
>     `@resources` and `@clock` besides the family's list; the panel's unit did not (`ProtectClock=yes`
>     already filtered the calls that set the clock, and both capability sets are empty). The
>     `dbmanager` kind now renders `SystemCallFilter=~@privileged @resources @clock` after the
>     family's deny line; no other kind changes. This changes the sealed service template, under
>     D.6's rule. On a server whose template the earlier build wrote (lab servers only; no release
>     has carried the tool), the first Render after the update finds the file matching its seal, so
>     it is CelikPanel's own: it is rewritten and sealed for the new release, systemd reloads, the
>     running instances are stopped, and the next start runs under the new filter. The record's
>     format does not change. A return to the earlier build writes its text back the same way and
>     names no owner change.
> 11. **Two answers stay as they are.** A live window's key beside a door cookie the door did not
>     make for that window is `403 DBM_ENDED_OTHER_SIGNIN` and ends the window; B.9 now says why.
>     The step saw this with a made-up cookie. A second Open of the same database replaces the
>     first window (`DBM_ENDED_REPLACED`, B.9).
> 12. **Not run in this step; open for the next real-system step:** "refused the panel's
>     connection" as the administrator reads it; the exception for the server's own 465 and 587
>     turned on and off while an instance runs; a kept owner-edited guard file and a helper copy
>     that is not this build's; a MariaDB-only server; five windows each sending eight requests at
>     once; the program started and used under the new system-call filter on systemd 255 and 257;
>     the "turned off" answer at a dial after a removal beside the panel, with a real instance.

---

## D. Units

The repository writes no socket units today: the agent writes service units for uploaded programs
(`cmd/agent/runtime_apps.go:402`). The agent learns to write template socket and service units,
seal them, read their effective settings and start and stop template instances.

### D.1 Choice: templates, one set per server

Three template units and a slice (`celikpanel_dbmanager.slice`, below), written when the tool is turned on, removed when it is turned off; instances are named by the subscription's id (`%i`), which the agent validates as a positive
integer naming an existing subscription before any `systemctl` call. No `[Install]`: nothing starts
at boot. **Rejected:** files per subscription (more files and seals for nothing).

> **Amendment of 9 December 2026 (`%i` is checked for its form).** The agent checks the instance
> name's FORM only: a positive integer from 1 to 9 999 999 999 999 999 (sixteen digits keep
> `celikpanel-dbm-<id>` within the 31 characters systemd accepts for an account name; the panel's
> ids are SQLite row ids counted from 1), and nothing else in the name
> (`sitesandbox.ValidDBManagerSubscription`). "Exists and is not suspended" is not checked by the
> agent. Reason: today's agent keeps no record of subscriptions or of their suspension (a
> subscription without a site has no folder; suspension is the panel's record), and neither a list
> of the agent's own nor a proof handed by the panel would be more than the panel's word again.
> Existence and suspension rest on the panel's target function (C.1: at the pass, at enter and in
> every sweep) and on its stop at a suspension (D.7). A wrong form is refused with
> `DBM_INVALID_SUBSCRIPTION` before any `systemctl` call.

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
  proven figure of at most 256 MiB, the figure this design aims at.
- **The slice:** `MemoryMax` = the larger of one instance's `MemoryMax` and 15 % of the server's
  memory, written in MiB by the agent from `MemTotal` at `Install` and at every `Render` (a server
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
    stops, hosted workloads are not touched. *(Fix round 2, 11 December 2026: each of its windows
    ends at its own next request or touch, which the next instance answers with no sign-in for
    its binding: that window ends with the general "open again" page and its end call.)*
- **When the slice is full** the slice's `MemoryMax` is the wall, as above. A courtesy check that
  refuses an Open while the slice is near its limit is not in the beta (§J, "Not in the beta"): it
  could not be the wall (two Opens of different subscriptions can pass it together), and the
  kernel's reclaim keeps the slice's use just under `MemoryHigh`, so it would seldom fire.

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
| `AF_NETLINK` in `RestrictAddressFamilies=` (`directives.go:185`) | not needed; on a server with MariaDB and no PostgreSQL also `AF_INET AF_INET6`, and `PrivateNetwork=yes` is added (D.3) |

What it **adds**: `InaccessiblePaths=` of the family (`directives.go:18–30`: `/run/celikpanel`,
`/run/php`, `/run/php-fpm`, `/etc/celikpanel`, `/var/lib/celikpanel`, `/var/lib/celikpanel-agent`,
`/var/lib/celikpanel-agent-private`, `/var/log/celikpanel`, `/root`, `/opt/celikpanel/toolchains`,
`/var/spool/postfix`) plus `/var/backups/celikpanel`, the hosting base and `/run/dbus` (the system
bus shows every unit's command line, `directives.go:32–41`); where PostgreSQL is installed and the
probe proves the rule enforced, `IPAddressDeny=any` with `IPAddressAllow=localhost` (D.3);
`ProcSubset=pid`; *(fix round 4 of 12 December 2026)* `SystemCallFilter=~@privileged @resources
@clock`, a deny line of the kind's own right after the family's (systemd joins deny lines): the
three groups the tool's own release unit denies besides the family's list. No other kind's lines
change; a render test holds that.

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
`ProtectControlGroups=yes` (`:256–265`, minimums `:85–95`). ~~If the lab shows the tool's handed-socket
check fails under `PrivatePIDs=` (`panelway_linux.go:284–290`), the profile leaves `PrivatePIDs=`
out on 257 too.~~

> **Amendment of 8 December 2026 (resolved: `PrivatePIDs=yes` is kept).** The other project
> proved on Debian 13 (systemd 257) that the tool's panel way takes the handed sockets under
> `PrivatePIDs=yes` with `ProtectControlGroups=strict` (its S0 item 11), and found that
> `systemctl stop` of a one-process unit in a process namespace of its own sends SIGTERM and
> SIGKILL at once. Decision: the profile keeps `PrivatePIDs=yes` on 257 and the kill at a stop is
> accepted. No `SendSIGKILL=` and no `KillMode=` that weakens the stop is rendered: a hung program
> must not survive a stop. Reason: a unit stop is never the first way a person's work ends (C.5:
> every end goes through the confirmed end call first). The Agent's `Stop` reads a unit that ends
> with `Result=signal` after its own stop as a successful stop, never as a failure the screens
> show. The render of slice S1 (`internal/sitesandbox/dbmanager.go`) carries this.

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
- On a server with PostgreSQL the instance shares the host's network namespace, so it can also
  reach the host's abstract Unix sockets, which carry no file permissions; it is stated with the
  loopback reach above and closes with it when such servers can use a private network.
- On a server with MariaDB and no PostgreSQL the profile allows `AF_UNIX` only and adds
  `PrivateNetwork=yes`, as the tool's own panel unit does (`celikdbmanager/release/systemd/celikdbmanager-panel.service:93–95`).
  So no IP and no abstract socket of the host is reachable, and no address rule is needed. The
  tool's protection there does not depend on any BPF support; the MariaDB socket is a file and
  stays reachable inside a private network namespace.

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

- **The probe.** It runs only while the tool is installed: at `Install`, at the first `Prepare`
  after each agent start, and at `Render` when an engine is installed or removed (D.10), always
  under the tool lock (D.5). The agent opens two TCP listeners of its own, each on a random free
  port: one on `127.0.0.1`, and one on one of the server's own non-loopback addresses that is
  configured and not tentative. The second accepts connections only from the server's own
  addresses. The agent then starts two transient services with `systemd-run --wait --collect`,
  each under a unit name with a random suffix, with `DynamicUser=yes`,
  `RestrictAddressFamilies=AF_INET AF_INET6`, `NoNewPrivileges=yes`, `PrivateTmp=yes` and
  `RuntimeMaxSec=10`. Each runs a command of fixed text the agent writes: `bash` (named
  explicitly; Debian's `/bin/sh` has no TCP connect) connects to each listener with a timeout of
  its own of two seconds. Nothing in the command comes from anyone else.
  - The **control run** has no address rules, and it must reach both listeners. If it does not
  (an owner's firewall, an address that does not answer locally), the result is **unknown**.
  - The **rule run** adds `IPAddressDeny=any` and `IPAddressAllow=localhost`.

  The verdict is read from the listeners, not from the unit's result. **Enforced:** the control run
  reached both and the rule run reached only the loopback listener. **Not enforced:** the rule run
  reached both. Anything else is **unknown**. On unknown, the last proven verdict stays in force,
  so a slow start at boot never removes rules proven before. Nothing leaves the server: both
  addresses are the server's own, and the listeners close when the probe ends. The verdict, with
  its time and its evidence, is kept beside the sandbox ledger and shown on Services.

  > **Amendment of 10 December 2026 (fix round 2 of slice S1: what "unknown" allows).** Any
  > connection to the probe's listeners that does not present the run's own secret makes the run
  > "unknown" (fix round 1); that is the safe choice, and it means that any account on the server
  > can keep every run "unknown" for as long as it likes. "Not enforced" can no longer be forged
  > that way, and "unknown" never changes the render. The effect: where no verdict was ever
  > proven, the address rules are never rendered (`DBM_PROTECTION_UNKNOWN` says so with the
  > evidence); where a verdict was proven, it stays in force, and Prepare and State add a
  > `DBM_PROTECTION_UNKNOWN` note that does not close Open, saying when the verdict was proven,
  > when the latest run could not confirm it and that run's evidence. A change of the server's
  > enforcement after the verdict was proven is therefore not seen while the runs stay "unknown";
  > the note is what says that it has not been confirmed since.
- **Enforced:** the address rules are rendered and the instance reaches loopback only.
- **Not enforced, or never proven:** the tool still installs and opens. The rules are left out (a
  rule systemd accepts but does not apply would only look like protection). The administrator reads
  `DBM_REDUCED_PROTECTION` (or `DBM_PROTECTION_UNKNOWN`) on the tool's Components entry and its
  Services line. It appears in the same block in which the panel lists the server's sandbox gaps
  for programs (`web/src/components/AdminServiceApps.tsx:235–244`, keys `svcapps.sandbox.gap.*`).
  It says which rule is not enforced and what that means ("the database tool's instances can open
  network connections beyond this server; everything else of their sandbox is in force"), and
  that the panel cannot change it. The customer reads nothing of it. `SocketBindDeny=any` stays
  placed by the BPF-framework flag, as for programs; without it an instance could listen on a TCP
  port, which with the address rules in force only this server's own loopback can reach.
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
the address rules need); `PrivateNetwork=yes` where PostgreSQL is installed (PostgreSQL would then
need its Unix socket with password authentication, a change to the owner's `pg_hba` configuration,
D-022); rendering the address rules everywhere and letting the probe decide only the
administrator's line (systemd warns and goes on where they are not enforced, but the family's rule
is to leave out lines that are not enforced, and changing that rule is not this design's to make).

### D.4 Socket activation as it behaves, and Prepare

- A connection to a listening activation socket succeeds at once, queued by the kernel, whether or
  not the service ever starts. The start shows up as the wait for an answer, not as a refused
  connect. The panel therefore uses one total deadline per control call (15 s: connect, write,
  read; 20 s for `/v1/register`, C.3; 25 s for `/v1/end`, C.5) and, on a deadline, a reset, a refused connect or an
  unreadable answer, asks the agent for the three units' `ActiveState`, `SubState` and `Result`.
- With `Restart=no`, an instance that exits at start leaves the connection queued; systemd starts
  it again, and after five failures in 60 s the service hits its start limit and the sockets enter
  `failed` (result `service-start-limit-hit`), closing their listeners. A later start is refused
  until `reset-failed` or the interval passes.
- An instance that exits by itself (idle, crash, memory kill) is not a stop job; its sockets stay
  and the next connection starts it again with an empty registry. *(Fix round 2, 11 December
  2026: a window that still exists ends at its own next request or touch, which that registry
  answers with no sign-in for its binding, with the general "open again" page and its end call.)*

`DBManager.Prepare(sub)`, run once per Open (bounded by clicks, never by polling):

1. refuse at once while `Install` or `Remove` holds the agent's tool lock (D.10);
2. the first `Prepare` after each agent start runs `Render` first (D.5): the probe, `MemTotal`,
   the templates and the slice of the running release compared with the seals (D.6);
3. validate `sub` (positive integer, existing, not suspended); *amended 9 December 2026: the
   agent checks the form only, see D.1's amendment; existence and suspension are the panel's
   target function (C.1);*
4. refuse when a static account or group named `celikpanel-dbm-<sub>` exists
   (`DBM_STATIC_ACCOUNT_CONFLICT`: with `DynamicUser=` systemd would use that account instead of a
   dynamic one, and a static group without a static user makes the start fail). The agent reads
   `/etc/passwd` and `/etc/group` themselves, never the system's account lookup: where systemd's
   name service is configured (the default on Ubuntu 24.04), that lookup also returns the running
   instance's dynamic account and would refuse every Open after the first;
5. compare the program's checksum with the one built into the agent (E.4) and the templates'
   seals and effective settings (D.6);
6. read the MariaDB socket the engine is configured with, and the running engines with their
   PostgreSQL clusters and ports (C.1, C.2);
7. `systemctl reset-failed` on the three units of `sub`;
8. `systemctl start` its two sockets (idempotent);
9. answer a typed state, with the socket path and the engines read in step 6.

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
DBManager.Render         {}                -> probe, templates and slice for the engines present; daemon-reload   lease + tool lock (exclusive)
DBManager.Prepare        {subscription}    -> typed state (D.4); Render first after an agent start              tool lock (shared, never waits) + lock per subscription
DBManager.Stop           {subscription}    -> real stop (D.4)                                 tool lock (shared) + lock per subscription
DBManager.StopInstances  {}                -> every service stopped, sockets kept             tool lock (shared)
DBManager.State          {subscription?}   -> units, seals, effective settings, probe, results read only
```

Only `Install`, `Remove` and `Render` write `/etc/systemd/system`, and each runs under the
server-wide service mutation lease (`cmd/agent/dbtools_rpc.go:56–76`, `cmd/agent/service_mutation_rpc.go:2275–2283`)
as a recorded step with its preflight and its terminal proof; `Install` and `Remove` also change the
firewall. `Render` runs at the end of an engine's catalogue operation, inside the lease that
operation holds, and in the first `Prepare` after each agent start, which takes the lease without
waiting: when the lease is held (an update, an install), that `Prepare` answers `DBM_PREPARING` and
the person tries again in a moment. The agent's start itself writes nothing, so an update's idle
check after it hands the lock over (`update.sh:4664–4673`) sees every write the tool makes, and the
agent's readiness never waits for the probe. `Prepare`, `Stop` and
`StopInstances` change only transient unit state, as starting a site's program does: under the
agent's tool lock taken shared and, where they name one, a lock per subscription, with typed
outcomes and no ledger entry, so a customer's Open never waits for, or blocks, an administrator's
install or the update (`cmd/panel/dbtool_firewall.go:59–69` records what holding the lease costs).
`State` only reads. The tool lock is the one order between them (D.10).

**The one stop for an unused instance: the door's.** The door asks the agent to `Stop` every
subscription that has had, for five minutes, no live window, no outstanding pass, no `Prepare` and
no control call (D.10). That stop is unconditional: it is what bounds the password copies the
instance's drivers keep (C.2, C.5), and it also stops an instance started for a pass never
redeemed. An exit of the tool's own when idle may come later; nothing here depends on it.

### D.6 Seals, drop-ins and owner changes (D-022, D-031)

- **What is sealed:** the four files the agent writes (three templates and the slice), each by the
  SHA-256 of its exact content, written through `services.ApplyManagedSiteFile`
  (`internal/services/managed_site_file.go:253`).
- **Where the seal is kept:** in a versioned record in the agent's private directory, beside the
  sandbox ledger (`cmd/agent/sandbox_probe.go:152–160`), with the same lock and the same rule: a
  record that cannot be read is never written over. Each entry holds the file's path and the
  SHA-256 of the text CelikPanel wrote, with the release that wrote it. Later releases only add
  fields, and an agent ignores fields it does not know. So an older agent can still read a record
  that a newer one wrote.
- **Whose file it is:** a file whose SHA-256 matches its sealed entry is CelikPanel's own,
  whichever release wrote it, and the agent rewrites it with its own render. Only a file that
  matches no sealed entry is the owner's. So after a return between two releases that both carry
  the tool, the older agent takes back the newer release's text as its own and never names the
  owner for a change he did not make. A test returns from release N+1 to release N with a changed
  `ExecStart` and expects no `DBM_TEMPLATE_CHANGED` and no `DBM_BREAKING_SETTING`.
- **Reading:** `State` reads, for the service template, both socket templates and every running
  instance, `FragmentPath`, `DropInPaths` and the effective value of every directive the render
  writes (`systemctl show`). It compares each value with the render, and each sealed file with its
  seal. A difference in `ExecStart`, `User`, `DynamicUser`, `PrivateUsers` or `Slice` is breaking.
  So is a socket's `ListenStream`, `SocketUser`, `SocketGroup` or `SocketMode` that keeps the panel
  from connecting or lets another account connect. Any other sandbox value looser than the render
  is "protection reduced by your settings in {file}".

One rule, in four cases (C.7 uses the same codes):

| What the owner changed | What the panel does | Open | Button |
|---|---|---|---|
| A drop-in (`celikpanel-dbmanager@.service.d/*.conf`, an instance's own `.d/`, a full instance file in `/etc/systemd/system`, anything under `/run/systemd/system`) that does not break the tool | shown on Services with its file, as the owner's supported way to change a unit (systemd's own); a drop-in that loosens a sandbox line is named "protection reduced by your settings in {file}"; never overwritten or removed | works | none |
| A drop-in whose effective setting breaks the tool or its isolation (another `ExecStart`, `PrivateUsers=yes`, `DynamicUser=no`, another `User=`, another `Slice=`, a socket's owner, group, mode or path as above) | `DBM_BREAKING_SETTING`, naming the file and the setting; the server's owner removes or changes it | closed | none: the panel never edits the owner's drop-in, so no button could repair it |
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
| Instance idle | the door's stop, five minutes after the subscription's last window (D.5) |
| Subscription suspended or removed | its windows end, then `Stop` |
| Panel start | `StopInstances`, retried until it succeeds (C.6) |
| Panel stopped cleanly | `StopInstances`, best effort (C.5) |
| Agent start | nothing is written; the first `Prepare` after it runs `Render` (D.5) |
| `Render` (first `Prepare` after an agent start, or the end of an engine's operation) | runs the address-rule probe (D.3), reads `MemTotal`, renders the templates and the slice of the running release and compares with the seals: CelikPanel's own → rewritten if the rendered text changed; owner-changed → kept and named (`DBM_TEMPLATE_CHANGED`, D.6); if a socket template was rewritten, every subscription's sockets are stopped (D.10) |
| A database engine installed or removed (MariaDB or PostgreSQL) | the engine's catalogue operation ends with `Render` (D.10): the service template gets the profile for the engines now present, and running instances are stopped so the next start uses it |
| Update | instances stopped by the panel's restart; the first `Prepare` renders |
| Automatic return | D.8 |
| The tool turned off | `Remove`: every instance stopped, files removed, daemon-reload; the firewall sync closes 1925 |

### D.8 The automatic return

The return is carried out by the candidate's own `rollback.sh` (`update.sh:284`, with `CODE_ROOT`
from the trusted release or its recovery runtime, `update.sh:1187`, `:1211`). In a release that
carries the tool it stops every `celikpanel-dbmanager*` socket and service at its locked stop,
next to the agent's (`rollback.sh:1568`), before the older panel starts. This is idempotent and
harmless where none exist.

- **Return to a release that carries the tool:** the snapshot's bin brings its program; the older
  agent's first `Prepare` renders its templates, and the seal rule takes back the newer release's
  text as CelikPanel's own (D.6).
- **Return to a release from before the tool:** the older panel and agent know nothing of the
  tool. What stays: the four unit files (inert: not enabled, nothing starts them), the program file
  if the restored bin keeps extra files, and port 1925 in the firewall rule set. The return records
  this list with its evidence, the carrying release's notes name it with the commands that remove
  it (as D-031 point 7 does for site files, `docs/DECISIONS.md:3241`), and the next carrying
  release adopts or cleans it at its first `Render`.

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
| A socket template changed while sockets listen | socket settings apply only when a socket starts, so after `Render` rewrites a socket template it stops every subscription's sockets and instances, and the next `Prepare` starts them with the new settings. Rendered text changes only with a new release, after an update whose panel restart already stopped every instance (C.6); a window that exists anyway ends at its own next request or touch with the general "open again" page (the new instance holds no sign-in for it; fix round 2) | `Render` holds the tool lock exclusively; every other `Prepare` waits for nothing and refuses while it runs (`DBM_PREPARING`) |
| A database engine installed or removed after the tool | the engine's catalogue operation, under the server-wide lease it already holds, ends with `Render`: the probe runs again (D.3), the service template gets the profile for the engines now present (`AF_UNIX` only, or `AF_INET`/`AF_INET6` with the address rules where proven), and running instances are stopped so their next start uses it; until then a PostgreSQL database is not offered an Open (its engine is not yet in the profile) | the server-wide service mutation lease, then the tool lock (exclusive) |

> **Amendment of 9 December 2026 (slice S1 as built; nothing here changes a decision).**
>
> - **Where the pin's values come from before S2a.** S1 ships no program and no pin. The agent
>   asks one seam, `internal/dbmanagerpin` (`Current()`), for the carried program's checksum, its
>   memory figure and its bound on large answers, or "this build carries none". S2a fills it from
>   the verified pin at release build (E.3, E.4), not with link-time variables. Every S1 build
>   answers "none": `Install` and `Prepare` refuse with `DBM_NOT_CARRIED` (prerequisite) before
>   they write or start anything, `Render` writes nothing, and `Stop`, `StopInstances` and
>   `Remove` still work, for a return from a later release.
> - **How the calls are reached.** The agent's RPC service `DBManager` offers `Prepare`, `Stop`,
>   `StopInstances` and `State`, the calls the door makes. `Install` and `Remove` are the
>   catalogue's carried-program kind (F): `Agent.InstallService` and `Agent.UninstallService` with
>   the id `dbmanager`, under the catalogue's own held step. `Render` is the agent's own: at the
>   end of an engine's catalogue operation (inside the step that operation holds) and in the first
>   `Prepare` after an agent start, under a lease of its own (kind `dbmanager-render`) taken
>   without waiting. `Prepare` tries the tool lock and never waits; `Stop` and `StopInstances`
>   wait for it shared.
> - **The seal check comes first.** `services.ApplyManagedSiteFile` takes any file whose render
>   header matches its own body for CelikPanel's unchanged text, whoever wrote it. So before it
>   is called for one of the four files, the whole file's SHA-256 is compared with the sealed
>   entries for that path (one per release text); a file that matches none is the owner's and is
>   not handed to it. The seals of the texts about to be written are recorded before the write.
> - **The probe** runs where PostgreSQL is installed, the only case in which its verdict changes
>   the render (D.3).
> - **Codes added to C.7's family:** `DBM_NOT_CARRIED` (prerequisite: this build carries no
>   program); `DBM_NO_ENGINE` (prerequisite: neither MariaDB nor PostgreSQL, G.3's "No database
>   server installed"); `DBM_INVALID_SUBSCRIPTION` (verified: an instance name of another form);
>   and two findings that do not close Open, as D.6's table shows them: `DBM_OWNER_SETTING` (an
>   owner's drop-in or instance file, or a tightening) and `DBM_PROTECTION_REDUCED_BY_OWNER`
>   ("protection reduced by your settings in {file}"). The complete list of the agent's codes,
>   each with its one kind, is the table of the fix-round amendment below.
> - **The return's stop (D.8)** is in `rollback.sh`, after the locked agent stop of every
>   transition phase. The return's list of what stays (D.8, §N invariant 2) is not built in S1.

> **Amendment of 9 December 2026, fix round 1 of slice S1 (as built; nothing here changes a
> decision).**
>
> - **Every code the agent answers has one kind** (D-024; `cmd/agent/dbmanager_units.go`,
>   `dbmCodeKind`; a test reads this table). The install and removal answers of the carried kind
>   carry the code as a code (`ErrorCode`), and an agent that has these calls lists the capability
>   `dbmanager_v1` in `Agent.Version`, so a panel tells Install, Remove and an older agent apart
>   without reading text.
>
>   | Code | Kind | When |
>   |---|---|---|
>   | `DBM_NOT_CARRIED` | prerequisite | this build carries no program; nothing written or started |
>   | `DBM_NO_ENGINE` | prerequisite | neither MariaDB nor PostgreSQL (Install, and Prepare when the last engine went after the tool) |
>   | `DBM_OFF` | prerequisite | the tool is not installed (no seal) |
>   | `DBM_PARTLY_INSTALLED` | prerequisite | some files are sealed, but not every one of the four is present and sealed; ~~turning the tool on completes it, turning it off clears it~~ *(fix round 2: the text says per file what is true: a missing file is written by turning the tool on; a file that is not CelikPanel's is the server owner's to move away; turning it off clears what is CelikPanel's)* |
>   | `DBM_INSTALLING` | prerequisite | Install holds the tool lock; Prepare refuses at once |
>   | `DBM_REMOVING` | prerequisite | Remove holds the tool lock; Prepare refuses at once |
>   | `DBM_PREPARING` | prerequisite | a Render holds the tool lock, or another operation holds the server-wide lease a Prepare's Render needs |
>   | `DBM_INVALID_SUBSCRIPTION` | verified | an instance name of another form |
>   | `DBM_RECORD_UNREADABLE` | verified | the agent's seal and probe record exists but cannot be read; never written over |
>   | `DBM_PROGRAM_CHANGED` | verified | the program on disk is not the one this panel carries |
>   | `DBM_PROGRAM_MISSING` | verified | the program is not on the server |
>   | `DBM_STATIC_ACCOUNT_CONFLICT` | verified | `/etc/passwd` or `/etc/group` names the instance's account |
>   | `DBM_STOP_FAILED` | verified | a unit read after the stop is still running, or a process is left in its cgroup, or a socket file is left |
>   | `DBM_DID_NOT_START` | verified | `systemctl start` failed and the units were read; *(fix round 2)* or `reset-failed` of a failed unit failed, so start was not run |
>   | `DBM_WRITE_FAILED` | verified | a unit file or the record could not be written; the same operation completes it |
>   | `DBM_RELOAD_FAILED` | verified | `systemctl daemon-reload` failed; the reload stays owed in the record |
>   | `DBM_RENDER_FAILED` | verified | the render refused this host (its systemd or memory figures) |
>   | `DBM_REDUCED_PROTECTION` | verified | finding: PostgreSQL gives the instances a network and the probe proved the address rules are not enforced here |
>   | `DBM_BREAKING_SETTING` | verified | a file of the owner's sets a property that breaks the tool or its isolation; closes Open |
>   | `DBM_TEMPLATE_CHANGED` | verified | finding: a sealed template matches no seal (the owner changed it) |
>   | `DBM_PROTECTION_REDUCED_BY_OWNER` | verified | finding: an owner's file loosens a compared property, or sets a key of the fixed list below |
>   | `DBM_OWNER_SETTING` | verified | finding: an owner's file that neither breaks nor loosens |
>   | `DBM_HOST_UNREADABLE` | unknown | the server's memory, the account files, the engines, the program or a unit could not be read |
>   | `DBM_STOP_UNKNOWN` | unknown | whether a unit stopped could not be read (never a failure, never a success) |
>   | `DBM_START_UNKNOWN` | unknown | the sockets' states could not be read around the start~~, or `reset-failed` failed~~ *(fix round 2: that is `DBM_DID_NOT_START`)* |
>   | `DBM_LEASE_UNKNOWN` | unknown | the server-wide lease could not be used; ~~whether the Render ran is not known~~ *(fix round 2: the answer says whether the Render ran: not run when the lease could not be taken, run and succeeded when only the lease's end could not be recorded)* |
>   | `DBM_PROTECTION_UNKNOWN` | unknown | finding: PostgreSQL gives the instances a network and the probe never gave a verdict here |
>   | `DBM_UNITS_DIFFER` | unknown | an effective value differs from the render and no file of the owner's explains it: CelikPanel's own state (a reload not yet done) or a form of `systemctl show` the reading does not know; it closes Open on a breaking property, and its text says whether systemd reports `NeedDaemonReload=yes` and whether CelikPanel owes a reload |
>
> - **"Installed"** is every one of the four files present and sealed. The seals (and the work the
>   writes owe) are recorded before the files are written, so a crash between them reads
>   `DBM_PARTLY_INSTALLED`, never "installed" with a file absent. Remove forgets the seals of
>   every path, also of a file the owner changed, which it keeps and names ("left with the
>   server's owner"); after it the tool reads `DBM_OFF`. On a server where the tool never was,
>   Remove writes nothing and reloads nothing.
> - **Owed work survives a retry.** The record holds `pending` (`reload`, `stop_sockets`,
>   `stop_instances`, `since`), recorded with the seals before any file is written and cleared
>   only when the reload and the stops are confirmed. Install, Render, Remove and the next
>   Prepare do what it holds, although no file changes then. A Prepare renders first after an
>   agent start, after a Render that failed, and while work is owed; a Render that keeps failing
>   takes the server-wide lease (and runs the probe) at most once a minute, and in between a
>   Prepare answers the last failure with the time of the next attempt. The lease records the
>   Render's real result. The note an engine's operation shows after a failed Render says that
>   the next Open of the tool renders again; on a build without the program it says the units
>   were left as they are; an unreadable record is said, not skipped.
> - **The record keeps a newer release's fields** at the top, in every seal, in the probe and in
>   the pending work. After a write each path keeps only the seal of the text on disk~~, and seals of
>   paths that are not one of the four files are dropped~~ *(fix round 2: they are kept)*. State and the write path share one
>   rule: a file is CelikPanel's when it matches a seal or is byte for byte the text this build
>   renders.
> - **What a stop did to one unit** is decided in one place (`dbManagerStopVerdict`), from the
>   unit as this call found it and as it is after:
>
>   | After the stop | Verdict |
>   |---|---|
>   | could not be read | unknown (`DBM_STOP_UNKNOWN`) |
>   | ~~`LoadState=not-found`~~ | ~~stopped: nothing to stop~~ *(fix round 2: judged by its state first; the corrected table is in the fix round 2 amendment below)* |
>   | active, activating, deactivating, reloading | not stopped (`DBM_STOP_FAILED`) |
>   | inactive or failed with a process in its cgroup | not stopped (`DBM_STOP_FAILED`) |
>   | inactive, no process | stopped |
>   | failed, no process, and already failed when this call came | stopped; its result is reported as found |
>   | failed with `Result=signal`, a service this call saw running | stopped: this stop's signal (`PrivatePIDs=yes` on 257) |
>   | failed otherwise | stopped; its result is reported |
>
>   A crash, an out-of-memory kill or a start limit before the stop never makes Remove refuse or
>   StopInstances fail. Each unit's state as found (result and restarts) is in the answer and the
>   log before `reset-failed`, which is run only for failed units. The stops list the loaded units
>   first: with none loaded no `systemctl stop` is run. Prepare also returns a failed instance's
>   result before it resets it, then starts the sockets.
> - **The read-back** no longer reads `ControlGroup=`: systemd shows it empty for an instance that
>   does not run, which is every instance at its first Open (seen on 257); `Slice=` carries the
>   placement check. The address rules are compared as exact sets in systemd's order-free form:
>   with the rules proven, `IPAddressDeny=` is the metadata prefixes with `0.0.0.0/0 ::/0` (as 257
>   prints it) or `0.0.0.0/0 ::/0` alone, and `IPAddressAllow=` is `127.0.0.0/8 ::1/128`. A fixed
>   list of keys the reading does not compare but which weaken the sandbox or open the sockets
>   (`DBManagerUnreadServiceKeys`, `DBManagerUnreadSocketKeys`: extra groups and bind paths,
>   writable paths, an `InaccessiblePaths=` reset, extra commands, environment files, kill
>   settings, runtime directories, credentials, namespaces; for sockets `DirectoryMode=`,
>   `Service=`, `Accept=`, `Symlinks=` and their commands) in an owner's drop-in, own unit file or
>   changed template is `DBM_PROTECTION_REDUCED_BY_OWNER`.
> - **The metadata deny** (`IPAddressDeny=` of the link-local and cloud metadata prefixes) stays on
>   the program kind's own condition, whatever the probe says: the tool never has less than the
>   program kind on the same host. Since v0.1.0-alpha.163 that condition is the address block's own
>   (`AddressBlockEnforced`: the unified hierarchy, and no name server of the server inside the
>   refused addresses), no longer systemd's BPF framework. Only `IPAddressDeny=any` with
>   `IPAddressAllow=localhost` waits for the probe.
> - **The probe's runs carry a secret.** Each run is handed a fresh random secret on its standard
>   input (`systemd-run --pipe`), which the unit copies into its private `/tmp` and sends on each
>   connection; it is in none of the unit's properties, its command line or its environment, and
>   the fixed text holds no `$` (systemd expands one in a transient command line). Only a
>   connection that presents the run's own secret from an allowed peer counts. Any other
>   connection (another account on the server, an earlier run's secret) and a run that failed
>   give "unknown", never "not enforced"; "unknown" never changes the render.
> - **Two gaps, named, not closed in S1.** (1) Port 25 and the SMTP block: the program kind loads
>   its SMTP block through the helper lines of `internal/sitesandbox`, whose unit-name rule
>   (`ValidUnitName`) refuses `celikpanel-dbmanager@N.service`, whose cgroup rule
>   (`UnitControlGroupAllowed`) allows only `system.slice` and the sites' slices, and whose egress
>   guard's unit patterns do not name the tool. So where PostgreSQL gives the instances a network,
>   nothing in S1 blocks their connections to port 25: without proven address rules to any
>   address, and with them to a mail server on the server itself (localhost is allowed). A test
>   (`TestDBManagerSMTPBlockDoesNotReachTheTool`) names the gap and fails when it closes. *(Part D,
>   11 December 2026: gap (1) is closed by part D and its fix round 1, pending its real-system
>   check; that test is replaced by tests that hold it closed. See the amendment at the end of
>   this section.)* (2)
>   Without the BPF framework
>   (`SocketBindDeny=` not enforced) an instance with a network can listen on any TCP port.
> - **Owner independence:** sockets and instances already started keep running after the panel or
>   the agent stops, until they are stopped or the server restarts (`systemctl stop
>   'celikpanel-dbmanager*'`).

> **Amendment of 10 December 2026, fix round 2 of slice S1 (after the re-check of fix round 1; as
> built; nothing here changes a decision).**
>
> - **Codes added** (each with one kind, D-024):
>
>   | Code | Kind | When |
>   |---|---|---|
>   | `DBM_OWNER_FILE` | verified | Install: a file at one of the four paths is the server owner's (no seal of that path: his own file, or one he changed that Remove left with him), or is not a regular file. Install writes no unit file and does not answer OK; the server's owner moves the file away, and turning the tool on then writes CelikPanel's text, or he keeps it and leaves the tool off |
>   | `DBM_RUNS_WITHOUT_TEMPLATE` | verified | State's finding: a unit of the tool runs although systemd no longer finds its file (the server's owner removed a template while an instance ran, D-022); the administrator stops it with the tool's Stop of that subscription, or `systemctl stop <unit>` |
>
> - **What a stop did to one unit**, corrected (`dbManagerStopVerdict`). systemd keeps a running
>   unit after its file is deleted and reloaded and shows it `LoadState=not-found` while it is
>   still active (inferred from systemd's behaviour; on the real-system list), so the state is
>   judged before the load state:
>
>   | After the stop | Verdict |
>   |---|---|
>   | could not be read | unknown (`DBM_STOP_UNKNOWN`) |
>   | active, activating, deactivating, reloading, refreshing, whether or not its file is found | not stopped (`DBM_STOP_FAILED`); a unit whose file is gone says so |
>   | any other state but inactive or failed | not stopped (`DBM_STOP_FAILED`) |
>   | inactive or failed with a process in its cgroup, whether or not its file is found | not stopped (`DBM_STOP_FAILED`) |
>   | `LoadState=not-found`, inactive, no process | stopped: nothing to stop *(fix round 3: the words follow what this call found: "was running, stopped" when it found the unit running, or a process left, and stopped it)* |
>   | inactive, no process | stopped |
>   | failed, no process, and already failed when this call came | stopped; its result is reported as found |
>   | failed with `Result=signal`, a service this call saw running | stopped: this stop's signal (`PrivatePIDs=yes` on 257) |
>   | failed otherwise (its file found or not) | stopped; its result is reported |
>
>   `Stop` leaves a unit out of its `systemctl stop` only when systemd does not find its file and
>   it is inactive or failed with no process left; a unit that runs without its file is stopped
>   and confirmed like any other. State names such a unit (`DBM_RUNS_WITHOUT_TEMPLATE`).
> - **The return's stop judges as the Agent does.** `rollback.sh` lists every unit of the tool
>   systemd holds (`list-units --all`), counts as running every state but inactive and failed
>   (so `refreshing` too), and reads `ControlGroup` of each inactive or failed unit: a process
>   left there is not stopped. With nothing to stop it runs no stop; after the stop it lists
>   again and refuses the return while a unit is not stopped or cannot be read. The committed
>   contract has ten cases; "none" and "a failed and an inactive unit, nothing to stop" are now
>   different inputs.
> - **Every key the templates write is judged.** Each key CelikPanel's service and socket
>   templates write is read back and compared, or is on a fixed list that an owner's file
>   changing it makes `DBM_PROTECTION_REDUCED_BY_OWNER` or `DBM_BREAKING_SETTING`, or is one of
>   three neutral keys; a test derives this from the rendered templates for every supported
>   systemd and engine set, so a key added later fails until it is judged. A line that is the same
>   as a line of CelikPanel's render changes nothing; a changed template or an owner's own unit
>   file is judged by the lines it adds and the lines it leaves out (so CelikPanel's own lines in
>   it are never read as the owner's). Per family:
>
>   | Keys | Verdict | Why |
>   |---|---|---|
>   | `SystemCallFilter`, `SystemCallArchitectures`, `RestrictNamespaces` | reduced | they widen what the program may ask of the kernel; their printed form is too long or too varied to compare exactly, so any change by the owner is named |
>   | `LimitCORE`, `LimitNOFILE`, `CPUQuota`, `LogRateLimitIntervalSec` | reduced | limits: a core file of an instance holds database passwords; the others bound files, processor time and the journal |
>   | `Environment`, `UnsetEnvironment`, `EnvironmentFile`, `PassEnvironment` | reduced | the environment steers the program and its memory limit (`GOMEMLIMIT`) |
>   | `Type`, `Restart`, `StartLimitIntervalSec`, `StartLimitBurst` | reduced | they change how often and how a failing instance is started again; the reading cannot judge the effect, and it never calls harmless what it cannot judge |
>   | `SocketBindAllow` | reduced | it widens `SocketBindDeny=any`, which is compared only as "contains" |
>   | `Delegate`, `DeviceAllow`, `DevicePolicy` | reduced | the instance's own control of its cgroup, and devices beyond `PrivateDevices=` |
>   | `StandardInput`, `StandardOutput`, `StandardError` to a file (`file:`, `append:`, `truncate:`) | reduced | the service manager opens that file outside the sandbox and hands it to the instance |
>   | `PAMName` | reduced | a session opened for the instance's account through the server's own sign-in modules |
>   | `RootImage`, `MountImages`, `ExtensionImages`, `ExtensionDirectories` | reduced | files placed over the instance's view of the system |
>   | `TimeoutStopSec`, `TimeoutSec`, `TimeoutStopFailureMode`, `KillSignal`, `FinalKillSignal` (beside `KillMode`, `SendSIGKILL`) | reduced | they can let a hung program outlive a stop; the stop is still confirmed by reading the unit after it, so such a program reads `DBM_STOP_FAILED`, never stopped |
>   | the keys of fix round 1 (extra groups and bind paths, writable paths, an `InaccessiblePaths=` reset, extra commands, `Sockets`, runtime directories, credentials, namespaces) | reduced | unchanged |
>   | socket `Service`, `Accept` | breaking | the panel's connections would go to another unit |
>   | socket `FileDescriptorName` | breaking | the tool tells its two sockets apart by it |
>   | socket `RemoveOnStop` | breaking | a stop is confirmed when the socket files are gone (D.4); without it no stop of the subscription can be confirmed |
>   | socket `DirectoryMode`, `Symlinks`, extra commands | reduced | unchanged |
>   | `Description`, `Requires`, `After` | neutral | they name the unit, or order it and the other units it starts with; nothing of the instance's sandbox, limits, account, command, sockets or stop |
>
>   The slice's own file is sealed but not read back: its drop-ins and effective limits are not
>   compared (named in the pull request's "NOT covered").
>
>   **alpha.169 fix round (S3 (b)): the harmless keys are a named list, not the rest.** The
>   real-system check found an owner's drop-in with `ProtectHome=no`, `NoNewPrivileges=no`,
>   `MemoryMax=infinity` or `AmbientCapabilities=` called an ordinary owner setting by the
>   tool-wide reading, which judged only the lists above. Now an owner's file is an ordinary
>   owner setting only when every key it changes is on `DBManagerHarmlessKeys`
>   (`internal/sitesandbox/dbmanager_state.go`): the three neutral keys above, and `Nice`,
>   `CPUWeight`, `StartupCPUWeight`, `IOWeight`, `StartupIOWeight` (how much processor and disk
>   time it gets against its neighbours; the quota and the slice's limits stay). Every other key
>   is `DBM_PROTECTION_REDUCED_BY_OWNER` (or breaking), listed or not, in the instance's reading
>   and the tool-wide one. The tool-wide reading also reads the slice's drop-ins in the four
>   places (the unit directory, the runtime one and the two `system.control` places where
>   `systemctl set-property` writes). The lists above stay the documentation of why each key
>   matters.
> - **"Partly installed" always has a way out, and Install never answers OK into it.** A gap is
>   either a file that is absent (turning the tool on writes it) or a path that holds a file that
>   is not CelikPanel's (the owner's to move away). Install refuses the second with
>   `DBM_OWNER_FILE` before it writes any unit file, and answers OK only when the tool then reads
>   installed. Turning the tool off clears what is CelikPanel's and leaves the owner's files.
>   The text of `DBM_PARTLY_INSTALLED` says per file which case it is.
> - **Owed work is said, and who settles it.** State answers the work still owed (`owed`, with
>   `owed_since`) and says who does it: on a build that carries the program the next turning on,
>   `Render`, turning off or Open; on a build without the program (where Install, Prepare and
>   Render refuse before they reach it) only turning the tool off, which works on every build.
>   A Prepare that finds work owed again after it holds the shared lock (an engine's `Render`
>   took the tool lock in between and failed at its reload) starts nothing and answers
>   `DBM_PREPARING`.
> - **The probe's denial** is named in §D.3 (amendment of this date), with the note Prepare and
>   State add when a proven verdict could not be confirmed since.
> - **Seals of paths this release does not manage are kept** by the write and by Remove: a newer
>   release may manage a file this one does not know. `KeepSeal` still keeps one seal per path.
> - **Answers that say what is known:** State answers `OK: false` whenever it answers a code (not
>   installed, partly installed, no program carried, something unreadable); a failed
>   `reset-failed` is `DBM_DID_NOT_START`; `DBM_LEASE_UNKNOWN` says whether the Render ran; a
>   failing Render's once-a-minute bound counts from the end of the failing attempt.
> - **Port 25 is an open acceptance item with a gate.** The gap named in fix round 1 (the SMTP
>   block does not reach the tool's instances) must be closed, or accepted by the owner, before
>   the first build that carries the program (S2a). S1 carries none, so nothing can run.
>   *(Part D, 11 December 2026, with its fix round 1: the gate is closed by part D, pending its
>   real-system check on Debian 13 and Ubuntu 24.04: where the server holds the block the
>   instances are in it, and where it verifiably cannot the tool is not opened for PostgreSQL
>   databases; see the amendment at the end of this section.)*

> **Amendment of 10 December 2026, the real-system step of slice S1 and fix round 3 (as seen
> and as built; nothing here changes a decision).** The step ran on Debian 13 (systemd 257) and
> Ubuntu 24.04 (systemd 255), system manager, as root, on the pull request's head `ac85ada90`.
>
> - **Seen, confirming fix round 2's inference:** a running instance whose template is moved
>   away and systemd reloaded shows `LoadState=not-found` with `ActiveState=active` on 257 and
>   on 255; the tool's Stop stops it and no process is left.
> - **Seen, narrowing §D.4 and the stop table:** our stop of a running instance read
>   `inactive/dead/success` on both systems, with `ControlGroup=` empty and the socket files
>   gone. `failed/signal` after our stop (`PrivatePIDs=yes` on 257), which the table allows,
>   was not seen; the row stays.
> - **Seen:** a listening socket's `ControlGroup` is empty while its instance is inactive and set
>   while the instance runs. Neither system has a distribution drop-in for the tool's service or
>   sockets: `DropInPaths=` is empty on a clean system.
> - **Seen, as a fact for §D.8, which stays open:** after an automatic return to a release that
>   carries the tool, what stays is the four unit files (sealed; State reads the tool
>   installed), the Agent's record, the program `/opt/celikpanel/bin/celikdbmanager` (restored
>   with the release's files), the empty folder `/run/celikpanel-dbmanager`, the slice systemd
>   keeps loaded, and copies of the program in the update's recovery folder under
>   `/opt/celikpanel/.recovery-publications/`. The return's list of what stays is not built.
> - **Seen, the gap fix round 1 names:** Ubuntu 24.04's systemd is built without the BPF
>   framework, so its render has no `SocketBindDeny=`, and an instance with a network there could
>   listen on a TCP port. The address rules were enforced there (the probe, and connections tried
>   from inside a running instance's cgroup).
> - **Fix round 3, what the answers say:**
>   - Stop's words follow what the call found: a unit this call found running (also one whose
>     file is gone) and stopped reads "was running, stopped", never "not loaded: nothing to
>     stop"; the verdict is unchanged.
>   - Where the tool is off, State names a file of the server owner's at one of the four paths
>     with `DBM_OWNER_FILE`, as a finding that closes nothing, and with Install's meaning: the
>     server's owner moves it away and then turns the tool on, which writes CelikPanel's text, or
>     keeps it and leaves the tool off. State reads no file beyond the four paths for it.
>   - Remove names what it keeps on purpose, one clause each: the Agent's record, the program,
>     the sockets' folder under `/run`, and the slice systemd may keep loaded without its file;
>     it deletes nothing more. A Remove that found nothing to stop or remove answers the
>     catalogue `MutationApplied=false`, as for a package that is not installed.
>   - **State's `OK` means that the state could be read, never that an Open would work (10
>     December 2026);** for a subscription State answers `prepare`: whether Prepare would refuse
>     now on what was read, with the code, the words and the finding, decided by the function
>     Prepare uses (`dbmPrepareVerdict`). Prepare's other checks (the locks, owed work, the
>     instance's account, the program's checksum, an engine present) remain Prepare's alone.

> **Amendment of 11 December 2026 (slice S2b part D: the SMTP block reaches the tool's instances;
> as built with its fix round 1, pending its real-system check on Debian 13 and Ubuntu 24.04).**
> Gap (1) of fix round 1 is closed; gap (2) (listening without the BPF framework) is unchanged and
> stays named above.
>
> - **The template carries the program kind's two lines.** Where PostgreSQL gives the instances a
>   network and the server holds the SMTP block (`Caps.EgressEnforced`: nftables matches a
>   socket's cgroup and the unified hierarchy is mounted), the service template carries, after
>   `Environment=`:
>
>   ```
>   ExecStartPre=+/usr/lib/celikpanel-sandbox/sandbox-helper egress-add --unit=celikpanel-dbmanager@%i.service
>   ExecStopPost=-+/usr/lib/celikpanel-sandbox/sandbox-helper egress-remove --unit=celikpanel-dbmanager@%i.service
>   ```
>
>   (`DBManagerEgressLines`). The first refuses the instance's start when its cgroup cannot be
>   put into the set (fail closed); the second takes it out after the stop. With MariaDB alone
>   (`PrivateNetwork=yes`) there is no network to block and the template has neither line.
>   Before it writes a template that names them, the Agent puts the sandbox helper and the
>   block's table, guard and timer in place as every sandboxed write does; if that fails, no unit
>   file is written (`DBM_WRITE_FAILED`) and the same operation completes it. *(Fix round 1:)* the
>   copy at the helper's path must then be this Agent's own (the record of its sandbox files; its
>   own older copy is replaced as before). A copy that is kept (the server owner's file, or one
>   CelikPanel has no record of), or a record that cannot be read, also writes no unit file:
>   `DBM_WRITE_FAILED` names the file and says that the server's administrator moves it aside (or
>   checks the record), and that the next Open tries again by itself; the file is never
>   overwritten (D-022).
> - **The same block, unchanged.** The instance's cgroup is
>   `/celikpanel_dbmanager.slice/celikpanel-dbmanager@<N>.service`, depth two, which the set's
>   `socket cgroupv2 level 2` matches. The table refuses the tool what it refuses a site's
>   program: port 25 on every address, the server's own included, and 465 and 587 through the
>   loopback interface (the server's own addresses) unless the exception for the server's own
>   submission ports is on, which then opens them to the tool as to the sites. Its connections to
>   PostgreSQL are not touched. Read from `internal/sitesandbox/egress.go`; on the real-system list.
> - **Accepted by a rule of the instance's own.** The helper's `egress-add` and `egress-remove`
>   and the guard take exactly `celikpanel-dbmanager@<N>.service` (N one to sixteen digits
>   without a leading zero) and only in exactly its own slice; anywhere else the start is refused
>   with a place error and the guard names it in the journal and leaves it out. The sites' rules
>   (`ValidUnitName`, `UnitControlGroupAllowed`) answer as before for every name: a table test
>   holds that for the functions themselves and the package's functions built on them
>   (`TestDBManagerSitesRulesAnswerAsBefore`), and a helper test for `bind`, `unbind` and its
>   start; the callers outside the package (`cmd/agent`, the escape kit's renderer) are not
>   exercised by those tests and are unchanged by this part's diff, so they answer as before by
>   construction. CelikPanel's guard lists the running instances with the sites' units and
>   re-adds each whose helper line loads the block, after an `nft flush ruleset` or a reload of
>   the table; a guard of the server owner's without the tool's part does not (see "the owner's
>   guard" below). A misplaced instance fails the guard's run and the units after it are still
>   added in the same run (a test). The element is quoted as every other
>   (`{ "celikpanel_dbmanager.slice/celikpanel-dbmanager@7.service" }`): nft reads `@` inside
>   quotes as part of the path (it names a set only outside quotes); on the real-system list.
> - **Read back and the owner's change.** The read-back compares both lines (`ExecStartPre`,
>   `ExecStopPost`, with `%i` expanded). A file of the server owner's that takes them out (a
>   drop-in's `ExecStartPre=` reset, or the template changed without them) is
>   `DBM_PROTECTION_REDUCED_BY_OWNER` naming that file, named once, and Open keeps working
>   (§D.6's rule). Missing lines that no file of the owner's explains are `DBM_UNITS_DIFFER`;
>   *(fix round 1)* where the lines are expected, such a difference on `ExecStartPre` or
>   `ExecStopPost` closes Open for the subscription (`DBManagerBlockingUnexplained`): the instance
>   would run with a network outside the block. Its words name the unit and say that the next
>   Open renders the tool's files again first, which puts the lines back; that Open then works.
>   The instance is one for all of a subscription's databases, so this closes it for its MariaDB
>   databases too on a server that has both engines (their instance has the same network). A drop-in
>   of the owner's that resets only `ExecStopPost=` is named as reduced protection, as the
>   `ExecStartPre=` reset is, and closes nothing.
> - **Three answers, kept apart (fix round 1).** Whether the server holds the block is one of the
>   render's inputs, with three answers (`Caps.EgressAnswer`): it holds it; it verifiably cannot
>   (the unified cgroup hierarchy is not mounted, nft is not installed, or nft checked the table
>   and refused it); the check gave no answer (nft could not be run, was killed or ran out of
>   time). Where PostgreSQL is present the write reads the answer anew when the cached one is not
>   "holds". "Cannot" while the server shows the block (the table is loaded, or the tool's sealed
>   service template carries the lines), on a server with the unified hierarchy, is counted as no
>   answer: a check that failed once never takes the lines away. No answer refuses the write:
>   nothing is written, the template and the instances stay as they are, and the answer is
>   `DBM_HOST_UNREADABLE` (unknown) whose words give the reason, say that the server's
>   administrator checks it with `nft -c -f /usr/lib/celikpanel-sandbox/egress.nft` (and `nft
>   list table inet celikpanel_egress`), and that the next Open tries again by itself; where only
>   the tool's own template shows the block, they add that turning the tool off and on again lets
>   the panel take a lasting "cannot". A change from "cannot" to "holds" renders again at the next
>   Open, as an engine's change does: every Prepare after a "cannot" render reads the answer anew,
>   and "holds" takes the Prepare's own lease and renders; nobody presses anything and the Agent
>   need not restart.
> - **A server that verifiably cannot hold the block does not open the tool for PostgreSQL
>   databases (fix round 1, the planner's decision of 11 December 2026; this replaces the
>   `DBM_REDUCED_PROTECTION` warning "naming the mail ports" of the first build of this part,
>   which is gone).** There the service template is rendered in the MariaDB-only form
>   (`PrivateNetwork=yes`, no helper line, no block file): no instance has a network, so none can
>   run outside the block. Instances started from an earlier template are stopped when it is
>   rewritten, as for an engine's change. Prepare and State mark each PostgreSQL engine
>   `closed: DBM_NO_MAIL_BLOCK` and the door refuses Open for those databases with that code;
>   MariaDB databases open as before, and PostgreSQL, its databases and the sites run as before.
>   Prepare and State also carry the finding `DBM_NO_MAIL_BLOCK` (it does not close Open for the
>   subscription). The address rules' findings are not given there: the instances have no
>   network. The words:
>   - Administrator, EN: "This server cannot keep the database tool away from the mail ports: its
>     firewall program, nftables, cannot match a program's group, or the unified cgroup hierarchy
>     is not mounted. So the tool does not open PostgreSQL databases here; MariaDB databases open
>     as before, and PostgreSQL and its databases run as before. Give the server an nftables that
>     matches a program's group and the unified cgroup hierarchy; the next Open then opens this
>     database by itself."
>   - Administrator, TR: "Bu sunucu veritabanı aracını posta portlarından uzak tutamıyor: güvenlik
>     duvarı programı nftables bir programı grubundan tanıyamıyor ya da birleşik cgroup
>     hiyerarşisi bağlı değil. Bu yüzden araç burada PostgreSQL veritabanlarını açmıyor; MariaDB
>     veritabanları önceki gibi açılır, PostgreSQL ve veritabanları önceki gibi çalışır. Sunucuya
>     bir programı grubundan tanıyan bir nftables ve birleşik cgroup hiyerarşisini sağlayın;
>     sonraki Aç bu veritabanını kendiliğinden açar."
>   - Everyone else, EN: "The database tool does not open PostgreSQL databases on this server yet.
>     The database itself works as before, and your sites and programs still reach it. Tell the
>     server's administrator; the tool opens it once the server is ready."
>   - Everyone else, TR: "Veritabanı aracı bu sunucuda PostgreSQL veritabanlarını henüz açmıyor.
>     Veritabanının kendisi önceki gibi çalışır; siteleriniz ve programlarınız ona ulaşmaya devam
>     eder. Sunucu yöneticisine söyleyin; sunucu hazır olunca araç onu açar."
>
>   | Code | Kind | When |
>   |---|---|---|
>   | `DBM_NO_MAIL_BLOCK` | prerequisite | PostgreSQL is present and the server verifiably cannot hold the SMTP block: the tool is not opened for PostgreSQL databases (a PostgreSQL engine's `closed`, and a finding of Prepare and State that does not close Open for MariaDB databases); the server's administrator gives the server an nftables that matches a program's group and the unified cgroup hierarchy; the next Open renders again by itself and opens them |
>
> - **The owner's guard (fix round 1).** Where the instances carry the lines and the block's guard
>   (`/usr/lib/celikpanel-sandbox/egress-guard.sh`) is a file of the server owner's (kept, never
>   overwritten) that lacks the tool's part, Prepare and State carry
>   `DBM_PROTECTION_REDUCED_BY_OWNER` naming it: after the firewall's rules are reloaded a running
>   instance is put back into the block only at its next start, not within the guard's half
>   minute; the way back is CelikPanel's text, which is beside it when CelikPanel left it there,
>   or moving the file aside (CelikPanel writes its own text the next time it renders the tool's
>   files). Open is not closed.
> - **A refused start says who acts (fix round 1).** Every failure of `egress-add` for the tool's
>   instance prints guidance in English and Turkish to the journal: for a table that cannot be
>   loaded its file and the check `nft -c -f /usr/lib/celikpanel-sandbox/egress.nft`; for any
>   other failure the command that shows the block; for a place error the place, as before. Each
>   says that the next Open starts the instance again by itself. A site's unit keeps its words.
> - **Without the panel.** The lines, the helper, the table and the guard's timer are native files;
>   an instance started after the panel or the Agent stopped is put into the block by its own
>   start, and CelikPanel's guard keeps re-adding it (a guard of the owner's without the tool's
>   part does not: it is named, above).
> - **The gate is closed by this part (pending its real-system check).** Where the server holds
>   the block, the instances are in it; where it verifiably cannot, the tool is not opened for
>   PostgreSQL databases and its instances have no network; where the answer is unknown, nothing
>   is written and the files stay as they were. Open acceptance items stay open: the real-system
>   check on Debian 13 and Ubuntu 24.04 (the block refusing the mail ports for an instance started
>   through its socket, PostgreSQL still working, the guard after a reload, a refused start's
>   words, MariaDB only, an owner's drop-in).
> - **Not established here:** how the helper's line runs for a socket-activated `Type=exec`
>   instance with `DynamicUser=yes`, `PrivatePIDs=yes` and `ProtectControlGroups=strict` on 257 is
>   read from systemd's documented rule for `+` (full privileges, outside the sandbox) and from the
>   program kind, which runs the same line under the same options; the real-system check confirms
>   it, with the connection tests above.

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
stays closed and Open says the screens are not part of this build (`DBM_NO_SCREENS`; tests use a
small fake set). On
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
B.9–B.11 (the window key read from the fragment and kept in memory, door codes followed only when
marked, activity, time left and the way back from the door).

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
and builds `program_sha256`, `large_answers` and `memory_max_mib` into the agent (used by
`Prepare` and the unit's `MemoryMax=` and `GOMEMLIMIT`). The CI's reproducible double build (`.github/workflows/ci.yml:650–670`) and signing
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

> **Amendment of 8 December 2026 (the licence is settled).** The tool's `LICENSE` is the
> "CELIKBROS FREE-USE LICENSE", version 1.3, copyright CELIKBROS: free use; complete unmodified
> copies may be passed on free of charge, also beside a paid product; no sale, no modification,
> no use of its code elsewhere. Path B of §J.3 applies with no grant between parties: the panel
> carries the tool unmodified, `third-party/celikdbmanager/` holds its `LICENSE` and
> third-party notices, and the panel charges nothing for the tool by itself. E.4's "Rejected:
> porting their `release-verify` (GPLv3 code)" keeps its result for the new reason that the
> tool's licence forbids use of its code elsewhere.

### E.6 Update, automatic return, recovery

The update's bin snapshot copies the whole directory (`update.sh:4328`); the return restores it and
compares panel and agent (`rollback.sh:2612–2615`), and gains the program. The return also stops the
tool's units (D.8). A security fix in the tool ships as a CelikPanel release of its own that changes
only the pin.

> **Amendment of 12 December 2026: slice S2a as built (nothing here changes a decision).**
>
> - **The pin** (E.3) names CelikDBManager `v0.1.0-beta.1`: commit `4bf64d1…`, the archive's,
>   manifest's and program's SHA-256, `large_answers=2`, `memory_max_mib=256` (the figure the
>   tool's `release/RELEASE.md` at that tag proves under `MemoryMax=256M` with two large answers:
>   eight sign-ins at once, peak 163.8 MiB, no OOM) and the SHA-256 of
>   `deploy/dbmanager/signing-key.pem`, the tool's public key taken from the tag. The pin is read
>   strictly: exactly its fourteen lines in E.3's order, no comment line.
> - **Where a build takes the files** (E.4). From CelikPanel's own copy: the assets of the release
>   tag `carried-celikdbmanager-<version>` of CelikPanel's repository, fetched over HTTPS by
>   `make dbmanager-fetch` into a cache folder named by the pinned archive checksum
>   (`DBM_CACHE`), or read from a folder given in `DBM_FILES`. They are kept only when they
>   verify. No workflow runs on that tag. The CI's package job fetches them before its double
>   build; they are public, so a pull request from a fork fetches them the same way.
> - **The verifier** (`internal/dbmanagerrelease`, Go standard library only) checks in this order:
>   the key's checksum and canonical form, the manifest's size, checksum, Ed25519 signature,
>   format line, exactly eight lines and values equal to the pin's, the archive's size and
>   checksum, then every archive entry: within bounds (archive 64 MiB, 1024 entries, 128 MiB an
>   entry, 256 MiB in all), only files and folders, a clean path inside the one top folder, the
>   release's exact modes (folders and the program 0755, other files 0644; a set-user-ID,
>   set-group-ID or sticky bit is refused), no entry twice (also when case is ignored), no entry
>   before the folder it is in, and a file never standing for a folder (the tool's own archive
>   check refuses these), and only the release's layout (the
>   program, `LICENSE`, `RELEASE`, `THIRD-PARTY-NOTICES`, `screens/` by the screens' name rule,
>   `systemd/`). The screens' name rule refuses, besides other letters, what would change the
>   package folder the screens are placed in (a Go source file, `go.mod`, `go.work`, `go.sum`)
>   and what the tool's own check refuses (a name ending in a dot or a space, a Windows device
>   name). The program must have the pinned checksum and be a 64-bit little-endian x86-64
>   executable with no interpreter and no dynamic section; `screens/` must hold `index.html`;
>   `RELEASE` must name the pinned version, commit, os and arch. Each refusal has one stable word.
>   The release's `systemd/` units are verified, not carried: the Agent writes its own units (D).
> - **The build.** `make dist` verifies and places, then builds the panel and the Agent with the
>   tag `celikpanel_dbmanager_carried`, then proves the built Agent holds the pin's program
>   checksum and the built panel every screen's bytes. The Agent's values come from a file the
>   carry step generates from the verified pin (`internal/dbmanagerpin`), never link-time
>   variables. The producer of the Agent's native compatibility declaration
>   (`deploy/agent-native-contract`), which refuses a tagged build as a helper's, admits a
>   management Agent built with exactly this one tag; any other tag, alone or beside it, is still
>   refused. No reader on a server looks at the Agent's build tags. A build without the tag (`make build`, the unit tests, a source install, a
>   bootstrap source update) embeds no screens (`dbManagerScreens` stays nil, the door answers
>   `DBM_NO_SCREENS`; E.2's "placeholder" is that state) and answers "none". `make dist` without
>   the files stops with one sentence naming `make dbmanager-fetch` and `DBM_FILES`. The
>   packaging (staged tree, manifest, archive) is `make dist`'s last step, the target
>   `dist-assemble`, which refuses to run unless its caller is named (`dist`, or `inert-test`
>   for the archive test on inert stand-ins, which it marks as an unverified fixture) and
>   otherwise stops with the sentence to run `make dist`.
> - **What a carrying panel does that a build without screens does not.** On HTTPS its door
>   starts as S2b built it, on every server, the tool installed or not: the start's
>   `StopInstances` (retried until it succeeds) and, every 30 seconds, the timer that reads the
>   Agent's `State`. The first carrying release is the first in which this code runs on a
>   released server. Both write nothing. The tool is not installed by any panel route (the
>   catalogue hides it), so `State` answers off and the door stays closed (`DBM_OFF`); no port is
>   bound. The panel's `Content-Security-Policy` names the door's origin (B.8) in `form-action`
>   and `connect-src` only while the door listens, the condition the Open route requires; with
>   the door closed no page of the panel names port 1925.
> - **The release and the server** (E.1, E.5). The archive holds `bin/celikdbmanager` (0755) and
>   `third-party/celikdbmanager/` (`LICENSE`, `RELEASE`, `SOURCE`, `THIRD-PARTY-NOTICES`).
>   `NOTICE` and `LICENSE` §3 say that the tool is carried unmodified under its own licence and
>   that nothing is charged for it by itself. The fresh install places the program from a
>   verified prebuilt release (0755, root) and removes a program file a source build would leave
>   beside an Agent that carries none, saying so in one line; anything at that path that is not a
>   regular file stops the installer with a sentence naming the path and the owner's step. The
>   update's preparation sets the staged program 0755. The
>   recovery publication's bin resource has a fourth managed slot, `celikdbmanager`, published
>   0755: an update publishes the candidate's program, or none when the candidate carries none; a
>   return restores the snapshot's bin tree exactly. `update.sh` requires the program's bytes equal
>   to the trusted release's in a root-owned 0755 file with one link; `rollback.sh` and the two
>   pending finalizers compare its type and bytes only (the return's publication restores the
>   snapshot's tree exactly, metadata included, so no metadata line is added there). All four
>   require it absent where the release or snapshot holds none.
> - **D.8 as built.** A return to a release from before the tool leaves no program file: the
>   return's whole-bin exchange restores the snapshot exactly. The return runs the candidate's
>   `rollback.sh` or the selected recovery kit's; the carrying release's kit is selected before
>   any coordinator stops, and it writes and reads every record of that transaction.

> **Amendment of 14 December 2026: the pin names `v0.1.0-beta.2`** (nothing here changes a
> decision).
>
> - **The pin** names CelikDBManager `v0.1.0-beta.2`: commit `1c602de…`, the archive's,
>   manifest's and program's SHA-256 and its source at that commit. The signing key is the same
>   file (its SHA-256 in the pin is unchanged), and the manifest stays format 1.
> - **Our copy** is the pre-release `carried-celikdbmanager-v0.1.0-beta.2` of CelikPanel's
>   repository, holding the four release files unmodified; `make dbmanager-fetch` reads it. The
>   copy of `v0.1.0-beta.1` stays: published CelikPanel releases were built from it.
> - **What the join needs, read in the two archives and at the two tags:** the three units of the
>   panel way are byte for byte the same; the command line's flags (`-panel`, `-panel-user`,
>   `-http-socket`, `-control-socket`, `-large-answers`) are the same (`cmd/celikdbmanager/main.go`
>   is unchanged); the sockets' names (`http`, `control`), the control routes and the binding
>   header differ only in comments; `RELEASE` names the pinned version, commit, os and arch; the
>   layout, the licence and the third-party notices are unchanged. The tool's new export and
>   import are not offered in the panel way (its server answers their routes `not_supported`
>   before reading anything, and no connection offers them), so the door needs nothing new.
> - **`large_answers=2` and `memory_max_mib=256` stay.** The tool's `release/RELEASE.md` at the
>   new tag states the panel way's limits and memory figure as before (two large answers,
>   `MemoryMax=256M`); the panel way starts no client program. That file's text on memory is
>   unchanged and the release's notes name no new measurement, so the combined check on real
>   systems measures the figure again with `v0.1.0-beta.2`.

> **Amendment of 15 December 2026: the pin names `v0.1.0-beta.3`** (nothing here changes a
> decision).
>
> - **The pin** names CelikDBManager `v0.1.0-beta.3`: commit `9d96dd1…`, the archive's,
>   manifest's and program's SHA-256 and its source at that commit. The signing key is the same
>   file (byte for byte the tool's `release/signing-key.pem` at that commit; its SHA-256 in the
>   pin is unchanged), and the manifest stays format 1.
> - **Our copy** is the pre-release `carried-celikdbmanager-v0.1.0-beta.3` of CelikPanel's
>   repository, holding the four release files unmodified (read back equal); `make
>   dbmanager-fetch` reads it. The copies of `v0.1.0-beta.1` and `v0.1.0-beta.2` stay.
> - **What the join needs, read in the two archives and between the two tags:** the three units
>   of the panel way, the tool's stand-alone unit, the licence and the third-party notices are
>   byte for byte those of `v0.1.0-beta.2`; between the tags nothing under `cmd/` or
>   `internal/` changed but one test file, so the command line's flags, the sockets' names,
>   the control routes and the headers are those of `v0.1.0-beta.2`; `RELEASE` names the pinned
>   version, commit, os and arch. The program differs only in the screens it embeds and the
>   version it reports; the screens' page and script are new builds. The page reads one more
>   header of the door, `X-CelikPanel-Door-Sent` (B.5), on a hold only; the door needs nothing
>   new.
> - **`large_answers=2` and `memory_max_mib=256` stay.** The tool's `release/RELEASE.md` at the
>   new tag keeps the panel way's limits (two large answers, `MemoryMax=256M`) and adds a
>   measurement with this release's program: two large answers and eight sign-ins at once
>   peaked at 134.6 MiB, the largest answers of 5 and 10 sign-ins at 172.1 and 158.6 MiB, with
>   no memory event. Our own measurement on real systems stays the one that counts.

> **Amendment of 19 December 2026: the pin names `v0.1.0-beta.4`** (nothing here changes a
> decision).
>
> - **The pin** names CelikDBManager `v0.1.0-beta.4`: commit `555f3f0…`, the archive's,
>   manifest's and program's SHA-256 and its source at that commit, each computed from the
>   carried files. The signing key is the same file (byte for byte the tool's
>   `release/signing-key.pem` at that commit; its SHA-256 in the pin is unchanged), the new
>   manifest's signature verifies with it, and the manifest stays format 1.
> - **Our copy** is the pre-release `carried-celikdbmanager-v0.1.0-beta.4` of CelikPanel's
>   repository, holding the four release files unmodified (their SHA-256 equal those of the
>   tool's own release); `make dbmanager-fetch` reads it. The copies of `v0.1.0-beta.1` to
>   `v0.1.0-beta.3` stay.
> - **What the join needs, read in the two archives and between the two tags:** the three units
>   of the panel way, the tool's stand-alone unit, the licence, the third-party notices and,
>   of the screens, `favicon.svg` and `look.js` are byte for byte those of `v0.1.0-beta.3`;
>   between the tags no Go file changed and nothing under `cmd/`, `internal/` or `release/`,
>   so the command line's flags, the sockets' names, the control routes, the headers and
>   `release/RELEASE.md` are those of `v0.1.0-beta.3`; the program's build record names the
>   same Go release, modules and build settings; `RELEASE` names the pinned version, commit,
>   os and arch. The program differs only in the screens it embeds and the version it
>   reports. The screens' page, script and style are new builds (`index.html` names the new
>   file names); the page's code that talks to the door (`web/src/lib/api.ts`) is unchanged,
>   so the door needs nothing new.
> - **What the release carries for the server's owner.** In the tool, a database or schema
>   with nothing in it shows its groups with 0, and the tables' row carries a "New table"
>   button that opens the table designer; the page no longer sends a request that could sign
>   in again for a connection it shows closed; an open or an SQL tab's session whose outcome
>   is not known is said as not known, not as a failure.
> - **`large_answers=2` and `memory_max_mib=256` stay.** The tool's `release/RELEASE.md` is
>   unchanged at the new tag (two large answers, `MemoryMax=256M`); its release notes say the
>   memory was not measured again in its variants, the program's code being unchanged. The
>   page behind our real door is first looked at, and our own measurement on real systems
>   made, in the combined check before the release.

> **Amendment of 23 December 2026: the pin names `v0.1.0-beta.6`, and the door waits 360 s**
> (nothing here changes a decision). `v0.1.0-beta.5` was never pinned; both steps are read here.
>
> - **The pin** names CelikDBManager `v0.1.0-beta.6`: commit `82f865a…`, the archive's,
>   manifest's and program's SHA-256 and its source at that commit, each computed from the four
>   files of the tool's own release. The signing key is the same file, the new manifest's
>   signature verifies with it, and the manifest stays format 1. `make dbmanager-fetch` reads
>   our copy, the pre-release `carried-celikdbmanager-v0.1.0-beta.6`, which has to exist before
>   a release is built.
> - **Unchanged, byte for byte:** the three units of the panel way (so the sandbox, the
>   network rules and `MemoryMax=256M`), the stand-alone unit, the licence, the third-party
>   notices, `favicon.svg`, `look.js`; at the tag also the command line, the registration, the
>   sockets' names, the headers, `release/RELEASE.md` (two large answers), the Go modules and
>   the page's code that talks to the door. No new right and no new network path is asked for.
> - **Changed and without effect on us:** the control API's `about` answer carries `start_id`;
>   the panel does not ask `about`. One route is new under `/api/v1/` (a trigger's starting
>   text); the door passes that prefix as it did.
> - **Changed, and the door follows:** the tool now waits for the answer to a commit it has
>   sent, up to 15 s past the request's own end (10 s, then up to 5 s until the connection is
>   given up). Its longest request, 330 s, can so last 345 s, exactly the door's old deadline:
>   the door could have cut the one answer this release corrects ("made", "refused" or "not
>   known"). `dbmProxyDeadline` is 360 s, 15 s above it as before, and the listener's read
>   deadline, which is derived from it, is 375 s.
> - **What the release carries for the server's owner.** A change whose time limit or stop falls
>   into its commit is no longer said as "not made". Views, functions, procedures and a table's
>   triggers are read, made, changed and dropped on the screens; a PostgreSQL materialized
>   view's rows can be read; changes that were not run are asked about before a tab, the
>   connection or the way back to the panel closes them.
> - **`large_answers=2` and `memory_max_mib=256` stay.** The tool's own measurement with this
>   archive peaked at 168.6 MiB under the default load, with no memory event.
> - **Not sent:** the two members `look` and `style` of a later release. This one refuses a
>   registration that carries them.

> **Amendment of 25 December 2026: the build signs in to fetch our copy** (E.4; the source, the pin
> and every check stay as they are). The plain address answers only while CelikPanel's repository is
> public. CI's package job therefore downloads the three files with `gh` and its own read-only token
> (`deploy/dbmanager/download.sh`), in a step of its own; the later steps read them from `DBM_FILES`
> without the token, and they count only once verified. On a developer's computer
> `make dbmanager-fetch-gh` does the same with the person's own `gh` sign-in and fills the cache.
> `make dbmanager-fetch` stays and, when its address gives no file, names that way. The pin's
> `source=` line is a record that is carried in the release's `SOURCE` text; nothing fetches it.

> **Amendment of 25 December 2026: the pin names `v0.1.0-beta.9`** (nothing here changes a
> decision). `v0.1.0-beta.7` and `v0.1.0-beta.8` were never pinned; all three steps are read here.
>
> - **The pin** names CelikDBManager `v0.1.0-beta.9`: commit `fcc84e1…`, the archive's (7,059,415
>   bytes), manifest's and program's SHA-256, each computed from the three files the tool's website
>   publishes for that release, which pass `internal/dbmanagerrelease` with the same signing key.
>   The tool's repository is private since 24 December 2026, so the `source=` address answers only
>   an account that has access. `make dbmanager-fetch` reads our copy, the pre-release
>   `carried-celikdbmanager-v0.1.0-beta.9`, which has to exist before a release is built.
> - **Unchanged, byte for byte:** the three units of the panel way (so the sandbox, the network
>   rules and `MemoryMax=256M`), the stand-alone unit, the licence and `favicon.svg`. No new right
>   and no new network path is asked for. The longest request has not grown, so 360 s stays.
> - **Changed at the registration:** the two optional members `look` and `style` (C.2). The tool
>   gives them back to its own screens in the state answer; the door passes that answer as it did.
>   In these releases `sky`, `forest` and `amber` wear the colours of `celik`.
> - **Changed behind the door:** PostgreSQL schemas are made, renamed and dropped (an empty one
>   only); sequences are made, set, renamed and dropped on both engines; comments of objects are
>   written; a materialized view is refreshed; the tool asks before rows typed and not saved are
>   lost. The database user's own rights decide, as in the SQL window. Making and dropping whole
>   databases is refused there.
> - **Not offered behind the door:** accounts, memberships and rights (`v0.1.0-beta.9`). A sign-in
>   that carries a list of databases, as every one of ours does, is refused them by the program
>   itself, before anything is sent to the engine, and its screens show none of them.
> - **`large_answers=2` and `memory_max_mib=256` stay.** The tool's own measurement with this
>   archive peaked at 191.1 MiB, with no memory event.

---

## F. Turning it on, and the PHP tools' end

The tool is a catalogue component of kind tool (`internal/core/managed_services.go:197–206`) whose
program is carried by the panel; installed means its four files are present and sealed (`State`).
It installs on every supported system (D.3). Its catalogue entry asks the firewall for TCP 1925
(`FirewallPorts`, `internal/core/managed_services.go:262–273`), so install and removal open and
close it with the sync those already make; no `panel_settings` row is needed.

The catalogue cannot yet say one thing this entry needs, and S1 adds it (the entry stays hidden
until S3):

- **A carried program.** The catalogue installs from distribution packages (`Packages`); this
  component has none. S1 adds an install kind whose install and removal are the agent's
  `DBManager.Install` and `DBManager.Remove` (D.5).

> **Amendment of 9 December 2026 (slice S1 as built).** The entry is `core.DBManagerComponent`
> with the install kind `carried`. Until S3 it is kept OUT of the catalogue's list
> (`ManagedServices`): no screen, bundle, setup step, store or firewall sync sees it, and only the
> agent's install and removal reach it by its id. Its `FirewallPorts` (1925) take effect only when
> S3 joins it to the list.

"Requires MariaDB or PostgreSQL" needs no new catalogue field. `Requires` holds service IDs or
conflict-group names, each of which must be satisfied (`internal/core/managed_services.go:322–334`),
and cannot say "any of these". So `DBManager.Install` refuses as an unmet prerequisite, with the
words of G.3, when neither engine is installed. An "any of" requirement in the catalogue is not in
the beta.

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
- **Services page:** one line from `DBManager.State`: installed and its version (from the pin),
  the address-rule probe's result when it is not "enforced", and each failure of C.7 with its fix.
  Counts of open tools and the slice's figure are not in the beta.

**A server that has the PHP tools:** nothing is removed; 1924 keeps working; the administrator's
Databases card shows one note with the way to remove them in Components (G.5), using the present
removal path (`cmd/panel/dbtool_removal.go:54–77`); customers see the new Open above the PHP tools'
Open until those are removed.

**When:** from slice S4 the PHP tools are no longer offered for a new install (their entries,
`internal/core/managed_services.go:741–770`, get the existing "not offered, still visible and
manageable" reason, `:300–305`). When their door and code leave the repository is the owner's
decision (§J.4); until then nothing a running server needs is cut.

> **Amendment of 13 December 2026 (slice S3 as built; the planner's decisions of that day).**
> - **The entry joins the list.** `core.DBManagerComponent` is in `ManagedServices`, `AdminOnly`
>   (no plan, reseller set, store product, bundle or setup step names it; only the administrator
>   installs or removes it), with no `Requires` (the "MariaDB or PostgreSQL" refusal stays the
>   panel's and the agent's own, `DBM_NO_ENGINE`). Whether it is installed is the agent's own
>   record: `core.EvidenceCarried`, true only when the four files are present and sealed. A record
>   that cannot be read reads "not installed" for the catalogue's set in the strict scans and the
>   inventory probe (logged once per change), so one damaged file of this optional tool never
>   stops the firewall's or another screen's scan; every other probe's failure still stops a strict
>   scan. The tool's own reading carries `DBM_RECORD_UNREADABLE` to its entry and the card, and the
>   door is closed on it: the tool fails closed, port 1925 leaves the set, and every other rule
>   stays. A verified partly installed reading also closes the door (`DBM_PARTLY_INSTALLED`, with
>   Turn on and Turn off on its Components entry). Its removal plan says `removal: "carried"` with
>   no packages; the package preview answers `unsupported`.
> - **`FirewallPorts` (1925)** take effect with the list and follow the door (fix round 1): in the
>   desired set while the tool is installed and the panel's door listens on the port. A door that
>   is getting ready (the panel just started, or the tool was just turned on) keeps the rule the
>   firewall holds, so a panel restart does not flap it; every other closed reason (off, partly
>   installed, record unreadable, state unknown, stop failed, port in use, the panel's own port is
>   1925, a site on 1925, the site check cannot be read, no HTTPS, no screens, the platform refuses
>   the tool's calls) leaves it out, and a site on 1925 or an unreadable site check leaves it out in
>   every state. ~~When the door moves between listening and not listening, the door's own timer
>   asks for one coalesced sync through the existing locked sync, on a quiet server and not in
>   the panel's first three minutes; any successful sync that read the door's side covers it, and
>   one that failed or could not run is tried again at the next beat. No read route and no
>   polling syncs. While the door listens and its last sync did not succeed, the administrator's
>   firewall note says so beside the ready line.~~ *(Fix round 2, 13 December 2026: the panel
>   never lets 1925 in without a person's action and never applies its rules over the owner's
>   changes to CelikPanel's firewall. 1925 is let in only by the turn-on operation's own firewall
>   sync and by the administrator's "Let port 1925 in" beside the note (one sync of CelikPanel's
>   firewall through the existing administrator route `POST /api/v1/metrics/dbtools-port`,
>   audited). The door's unattended step never adds it; it takes 1925 out by itself only when the
>   door does not listen (and is not getting ready), CelikPanel's firewall is on, 1925 is applied,
>   and the applied set equals CelikPanel's rules except for 1925 alone; otherwise it changes
>   nothing. It keeps the gates (no update just admitted, a quiet server, the background lease
>   taken without waiting, not in the panel's first three minutes); a take-out that could not run
>   is tried again after five minutes, at most twelve times for one change of the door; then it
>   stops and the note stays. The step also runs while the door cannot start and on a panel
>   without HTTPS. The administrator's note comes from the last reading, never from a read route:
>   beside "ready" while CelikPanel's firewall does not let 1925 in, with "Let port 1925 in"; beside
>   a closed door while 1925 is still let in, naming the Firewall page, with a link. No second
>   sync follows a turn-on.)* The install waits (bounded, 20 seconds) for the
>   door to settle after a kick; a failed state read or a failed stop does not count as settled.
>   The saved ruleset's format does not change.
> - **New installs** are not turned on by setup or bundles; an update never turns it on, and no
>   panel start or update step installs it (`TestDBManagerOnlyAnAdministratorsInstallReachesTheAgent`,
>   `TestDBManagerOnlyItsInstallCallTurnsItOn`). Turning it on by default on a new install is not
>   part of this change. The administrator turns it on from Components or from the Databases
>   card's one-action offer (the same Components install).
> - **"Being turned on or off"** is read from what is durable and bounded: the install operation's
>   row while it is queued or running, the removal's own mark, and, after an install that
>   succeeded, at most 60 seconds in memory while the door has not bound. No new record.
> - **Services** reads the entry's `dbmanager.services_line`; the Components entry carries the
>   agent's last reading (protection, findings, owed work) from the door's 30-second beat; a page
>   load never calls the agent for it, and a reading that failed is said on the entry while the
>   findings known before it stay. When CelikPanel's firewall is off and the tool is
>   installed, the administrator reads a note (not a state) that the server owner's own firewall
>   must let TCP 1925 in.
> - **Turning it off** (fix round 1): a refusal answers with the tool's own state in both
>   languages, shown in the turn-off window; the end message names the files of the server's owner
>   that were left where they are. *(Fix round 2: the refusal's sentence is the turn-off's own for
>   each code the agent's removal answers: what is true now, what was or was not changed, "turn
>   the tool off again" where that is the way, and the panel's log command where the cause is only
>   there; the agent's message goes to the panel's log. No sentence there speaks of Open.)*
> - **An owner's file in the tool's place** (fix round 2): while the tool reads off or partly
>   installed and the agent's last reading names such a file, the administrator's state on the
>   entry and the card is `DBM_OWNER_FILE` (the server's owner acts); Turn on is not offered while
>   it stands, and Turn off is for a tool partly installed.
> - **A customer** (fix round 2) receives the general code with one status, the general code in
>   the door's refusal header and no `Retry-After`, whatever the cause behind it; the reader's
>   own limits keep theirs.

> **Amendment of 13 December 2026 (slice S4 as built; the owner's decision of that day, J.2).**
> This amendment replaces, for new servers and the bundles, the S3 bullet above that says new
> installs are not turned on by setup or bundles; the rest of the S3 amendment stands.
> - **The PHP tools are no longer installed new.** Their catalogue entries carry an install-disabled
>   reason (`core.PHPDBToolReplacedReason`): Components does not list one that is not installed
>   (since 19 December 2026, D-055, `cmd/panel/components_listed.go`; until then it listed them as
>   replaced by the database tool), no install route, bundle, setup step or store installs one, and
>   the agent's install refuses too. A saved setup draft that names one loads and installs nothing for it. Where one is
>   installed it stays listed, manageable and removable as before; 1924 and its door keep working,
>   and an update changes nothing. Their code and door stay (J.4).
> - **The note of G.5** is on the administrator's Databases card while a PHP tool is installed and
>   the tool can run in this build, naming only the installed one(s), with a link to its own entry
>   in Components, where its existing removal runs (no second removal path). It travels only on
>   the administrator's catalogue route; a customer reads nothing of it.
> - **Bundles.** `db.mariadb` = MariaDB + the database tool, `db.postgresql` = PostgreSQL + the
>   database tool; Nginx and PHP-FPM left them. Installing such a bundle is the administrator's own
>   action, so the tool is turned on there on any server. In a build that cannot run the tool the
>   bundle says so (`database_tool_unavailable`, with the fix) and installs the engine only.
> - **On by default on a NEW server.** A new server is told by existing records only, no new
>   record: `server_setup_state.origin` is `fresh` (the panel's database was empty at its first
>   start) and `completed_at` is empty (its first setup has not finished), the reviewed plan
>   installs MariaDB or PostgreSQL, the tool is not installed at review, and the build carries it.
>   Then the plan holds one `database_tool` step after every other step but the final check: the
>   catalogue install of `dbmanager`, the same operation as "Turn on" in Components (its progress
>   steps, the door's kick and bounded wait, its own firewall sync), audited as the setup's child.
>   The review names the step and port 1925; the administrator's start of the plan is the person's
>   action. Port 1925 is never in the plan's own port list: the setup's firewall step never opens
>   it, and only the turn-on's own sync lets it in, while the door listens (the rule of S3's fix
>   round 2 is unchanged). The step never fails setup: when the tool cannot be turned on, the
>   engine stays installed, setup finishes, and the ready screen says the tool is off, why, and
>   that it is turned on in Components (D-024). A tool turned on or off in Components while setup
>   ran is left as it is. An update, a restart, a recovery, an import, an extension of a finished
>   setup, a legacy installation, or an engine installed later never adds the step; a plan
>   reviewed before an update is bound to its build. An owner who turns the tool off later is never
>   turned on again by setup. The table of cases and a test for each are in
>   `cmd/panel/dbmanager_s4_setup_test.go`.
> - Two small corrections in the setup made with it: an installed tool's 1925 enters a setup
>   review's port list only while its door can use the port, and the setup's final firewall check
>   does not wait on 1925.
>
> **Amendment of 14 December 2026 (the fix round after the lane's two reviews).**
> - **"Turned on or off in Components" is a person's action only.** The setup leaves the tool as
>   it is when a person turned it on (an install of `dbmanager` that no setup started: Components,
>   the card's offer, a bundle) or off (the removal's audit row `service.uninstall:dbmanager`, its
>   `.partial` or `.failed` row, also while it still waits in the audit queue because the panel's
>   database was busy *(the small last round, 14 December 2026)*, or a removal that took the tool
>   along). The tool step of an earlier plan of this same first setup (abandoned, failed or
>   refused at admission) is the setup's own attempt and is not counted: it is told by its request
>   identity, which every saved setup execution keeps on its step
>   (`serverSetupDatabaseToolDecided`).
> - **An unknown result is not called "off" (D-024).** When the step ends with an error that is
>   not a verified failure of the turn-on, the setup reads the step's own operation and the
>   installed set: the tool there, or its operation succeeded: on (listening or not); its turn-on
>   failed: off with its reason; the licence kept it from starting: off with the licence's own
>   sentence; anything else: a third outcome, `unknown` (`server_setup_database_tool_unknown`),
>   which the ready screen says as EN "The database engine is installed. Whether the database tool
>   was turned on is not known; Components shows its state and turns it on." / TR "Veritabanı
>   motoru kuruldu. Veritabanı aracının çalıştırılıp çalıştırılmadığı bilinmiyor; Bileşenler aracın
>   durumunu gösterir ve onu çalıştırır." Setup still finishes.
> - **1925 in a setup child's firewall list** comes only while the door listens now: the turn-on
>   step itself (and a child after it turned the tool on) keeps it; a child before it with 1925
>   desired is refused as a changed requirement; a 1925 that a review saw while the door listened
>   is not let in again by a later child after the tool was turned off, and its absence is not a
>   changed requirement. Tests go through `setupChildFirewallPorts`.
> - **An installed PHP tool** can be opened, and removed in Components, as before; it is not
>   reinstalled or repaired through the panel (its install is refused, as for a new install).
>   Accepted.
> - **The panel's public responses show whether the tool's door listens** (the opening page's and
>   the screens' policy names port 1925 only then); that is the same fact a connection to port 1925
>   shows. Accepted.


> **Note of 18 December 2026 (J.1 decided).** From 18 December 2026 the screens say
> "CelikDBManager" where the sentences and tables of this section say "the database tool" (TR
> "CelikDBManager", with its endings after an apostrophe, where they say "veritabanı aracı"). The
> sentences below are kept as written; the built words are in the panel's code.

Plain words, no technical line for a customer, problem and fix together, one status sentence at a
time, lists refresh by themselves, no browser dialog, explicit Save, EN and TR say the same.

### G.1 The database card

- Row of a database: **Open** / **Aç** (as the main user). "Open as {user}" for another user, and
  Open on a database server's list for a database whose site was deleted, are not in the beta
  (C.1).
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
| Reduced protection (not beside Open: on the tool's Components entry and Services line) | nothing is shown | "On this server the database tool's address rules are not enforced, so its instances can open network connections beyond this server; the rest of their sandbox is in force. The panel cannot change this; it checks again after every start of its agent." · "Bu sunucuda veritabanı aracının adres kuralları uygulanmıyor; bu yüzden örnekleri bu sunucunun dışına ağ bağlantısı açabilir. Korumalı alanlarının geri kalanı yürürlüktedir. Panel bunu değiştiremez; ajanı her başladıktan sonra yeniden denetler." When the probe has never given a result, the first sentence reads: "The panel has not yet been able to confirm that the database tool's address rules are enforced on this server, so it treats them as not enforced." · "Panel, veritabanı aracının adres kurallarının bu sunucuda uygulandığını henüz doğrulayamadı; bu yüzden onları uygulanmıyor sayar." |
| Not HTTPS | "The tool opens only at the panel's secure address, which this server does not have yet. Your administrator must set it up; then Open works." · "Araç yalnız panelin güvenli adresinde açılır; bu sunucuda henüz yok. Yöneticinizin bunu ayarlaması gerekir; sonra Aç çalışır." | the present words: set `CELIKPANEL_TLS=1` and restart the panel (`cmd/panel/dbtool_pass.go:39`) |
| Port in use or held by a site | "The database tool cannot open right now. Try again later; it opens again once your administrator has fixed it." · "Veritabanı aracı şu an açılamıyor. Daha sonra yeniden deneyin; yöneticiniz düzelttiğinde yeniden açılır." | "Port 1925, which the tool uses, is taken by {program or site}. Stop that program or move the site to another port; the panel tries again by itself." · "Aracın kullandığı 1925 portunu {program ya da site} tutuyor. O programı durdurun ya da siteyi başka bir porta taşıyın; panel kendiliğinden yeniden dener." |
| Did not start | "The database tool did not start. Try again in a minute; if it fails again, your administrator can see why." · "Veritabanı aracı başlamadı. Bir dakika sonra yeniden deneyin; yine olmazsa yöneticiniz nedenini görebilir." | "The database tool did not start: {result}. Services shows its last message; the next Open starts it afresh." · "Veritabanı aracı başlamadı: {sonuç}. Son iletisi Hizmetler'de; bir sonraki Aç onu baştan başlatır." |
| Start unknown | "The panel could not tell whether the tool started. Try again; the panel starts it afresh." · "Panel aracın başlayıp başlamadığını anlayamadı. Yeniden deneyin; panel onu baştan başlatır." | same |
| Program differs; panel and tool disagree; the control socket refuses the panel | as Port in use | "The database tool on this server is not the one this panel version carries, so the panel does not start it. Services shows the steps; Open stays closed until then." · "Bu sunucudaki veritabanı aracı, bu panel sürümünün taşıdığı araç değil; bu yüzden panel onu başlatmıyor. Adımlar Hizmetler'de; o zamana kadar Aç kapalı kalır." |
| A template changed, tool still works | — | "You changed the database tool's file {file}. The panel keeps it and does not overwrite it, but while you keep it, CelikPanel's later protection changes to that file do not reach it. Take CelikPanel's to have them again; your file is kept as a dated copy." · "Veritabanı aracının {dosya} dosyasını değiştirdiniz. Panel onu korur ve üzerine yazmaz; ama siz onu tuttukça CelikPanel'in o dosyadaki sonraki koruma değişiklikleri ona ulaşmaz. Onları yeniden almak için CelikPanel'inkini alın; sizin dosyanız tarihli bir kopya olarak saklanır." [Take CelikPanel's · CelikPanel'inkini al] |
| A breaking setting in a drop-in | as Port in use | "The setting {setting} in {file} on this server stops the database tool from working, so Open stays closed. The server's owner removes or changes that setting; then Open works again." · "Bu sunucudaki {dosya} dosyasında bulunan {ayar} ayarı veritabanı aracının çalışmasını engelliyor; bu yüzden Aç kapalı kalıyor. Sunucunun sahibi bu ayarı kaldırır ya da değiştirir; sonra Aç yeniden çalışır." (no button) |
| A breaking setting in a changed template | as Port in use | "The setting {setting} in the database tool's file {file}, which was changed on this server, stops the tool from working, so Open stays closed. Take CelikPanel's to repair it; your file is kept as a dated copy." · "Veritabanı aracının bu sunucuda değiştirilen {dosya} dosyasındaki {ayar} ayarı aracın çalışmasını engelliyor; bu yüzden Aç kapalı kalıyor. Onarmak için CelikPanel'inkini alın; sizin dosyanız tarihli bir kopya olarak saklanır." [Take CelikPanel's · CelikPanel'inkini al] |
| Password refused | the no-stored-password block, first sentence: "The database did not accept this user's stored password." · "Veritabanı bu kullanıcının kayıtlı parolasını kabul etmedi." | same |
| Privileged user | "This database's first user has rights over the whole server, and the tool does not open as such a user. Give the database a user of its own as its first user; then Open works." · "Bu veritabanının ilk kullanıcısı bütün sunucu üzerinde yetkili ve araç böyle bir kullanıcıyla açılmaz. Veritabanına ilk kullanıcısı olarak kendine ait bir kullanıcı verin; sonra Aç çalışır." | same |
| Too many connections | "The database has no free connection for this user right now. Stop another program that uses it, or try again in a minute." · "Veritabanında bu kullanıcı için şu an boş bağlantı yok. Onu kullanan başka bir programı durdurun ya da bir dakika sonra yeniden deneyin." | same |
| Too many of the person's own windows | "You have the database tool open in too many places. Sign out of the panel in your other browsers, or wait {n} minutes after you stop using a tool window; then Open works." · "Veritabanı aracını çok fazla yerde açtınız. Diğer tarayıcılarınızda panelden çıkış yapın ya da bir araç penceresini kullanmayı bıraktıktan sonra {n} dakika bekleyin; sonra Aç çalışır." | same |
| Too many sign-ins in the subscription's tool (not the person's doing) | "The database tool has as many sign-ins as it takes at once. Try again in a few minutes; this is not caused by you." · "Veritabanı aracı aynı anda alabileceği kadar oturum açmış durumda. Birkaç dakika sonra yeniden deneyin; bunun nedeni siz değilsiniz." | "The database tool of this subscription has reached its limit of {n} sign-ins at once. A sign-in frees its place {m} minutes after its window was last used, or when its person signs out of the panel." · "Bu aboneliğin veritabanı aracı aynı anda {n} oturum sınırına ulaştı. Bir oturum, penceresi son kullanıldıktan {m} dakika sonra ya da kişisi panelden çıkış yapınca yerini boşaltır." |
| Engine stopped | "The database server is not running. Your administrator must start it; then Open works." · "Veritabanı sunucusu çalışmıyor. Yöneticinizin onu başlatması gerekir; sonra Aç çalışır." | "{engine} is not running. Start it on Services; then Open works." · "{engine} çalışmıyor. Hizmetler'den başlatın; sonra Aç çalışır." |
| MariaDB socket out of reach | as Port in use | "MariaDB is set to use the socket {path}, which the database tool cannot reach ({reason}). Set MariaDB's socket to a place outside the panel's protected folders; then Open works." · "MariaDB {yol} soketini kullanacak biçimde ayarlı; veritabanı aracı oraya ulaşamıyor ({neden}). MariaDB'nin soketini panelin korunan klasörleri dışında bir yere ayarlayın; sonra Aç çalışır." |
| Not this server's engine | "This database is not on this server's own database server, so the tool does not open it. Its page still shows its details." · "Bu veritabanı bu sunucunun kendi veritabanı sunucusunda değil; bu yüzden araç onu açmaz. Sayfası ayrıntılarını göstermeye devam eder." | same |
| Account conflict | as Port in use | "A system account named {name} exists on this server, and the database tool needs that name for its own temporary account, so Open stays closed for this subscription. The server's owner removes or renames that account; then Open works." · "Bu sunucuda {ad} adlı bir sistem hesabı var; veritabanı aracı geçici hesabı için bu adı kullanır, bu yüzden bu abonelikte Aç kapalı kalıyor. Sunucunun sahibi o hesabı kaldırır ya da adını değiştirir; sonra Aç çalışır." |
| Screens not in this build | as Port in use | "This panel was built without the database tool's screens, so the tool cannot open. Install a published CelikPanel release; then Open works." · "Bu panel veritabanı aracının ekranları olmadan derlenmiş; bu yüzden araç açılamıyor. Yayımlanmış bir CelikPanel sürümü kurun; sonra Aç çalışır." |
| Preparing (the panel is updating its own files) | "The database tool is getting ready. Nothing to do; try again in a moment." · "Veritabanı aracı hazırlanıyor. Bir şey yapmanız gerekmez; birazdan yeniden deneyin." | same |
| No database server installed (turning it on) | — | "The database tool needs MariaDB or PostgreSQL on this server. Install one of them first; then turn the tool on." · "Veritabanı aracı bu sunucuda MariaDB ya da PostgreSQL ister. Önce birini kurun; sonra aracı açın." |
| Suspended | the present suspended words, naming the reseller or administrator | "This subscription is suspended. The database tool opens again when it is unsuspended; Export on this card still works." · "Bu abonelik askıya alındı. Veritabanı aracı askı kalkınca yeniden açılır; bu karttaki Dışa aktar çalışmaya devam eder." |
| Panel sign-in about to end | "Your panel sign-in ends in under two minutes. Sign in to the panel again; then Open works." · "Panel oturumunuz iki dakikadan kısa sürede bitiyor. Panele yeniden giriş yapın; sonra Aç çalışır." | same |
| Getting ready at the panel's start | "The database tool is getting ready after the panel started. Nothing to do; Open works in a moment." · "Veritabanı aracı panel başladıktan sonra hazırlanıyor. Bir şey yapmanız gerekmez; Aç birazdan çalışır." | the same for two minutes, then: "The panel has not yet been able to close the database tool's earlier instances: {reason}. It keeps trying by itself and opens the tool when that succeeds; Services shows the agent's state." · "Panel, veritabanı aracının önceki örneklerini henüz kapatamadı: {neden}. Kendiliğinden denemeyi sürdürür ve başarınca aracı açar; ajanın durumu Hizmetler'de." |
| Stop pending for this subscription | "The panel is stopping this subscription's database tool for safety, so it did not open. Nothing to do; open the database again from the panel in a minute." · "Panel bu aboneliğin veritabanı aracını güvenlik için durduruyor; bu yüzden açılmadı. Bir şey yapmanız gerekmez; bir dakika sonra veritabanını panelden yeniden açın." *(fix round 2: the words as built)* | "The panel is stopping the database tool of this subscription to close a window safely, and the agent has not answered yet: {reason}. The panel keeps trying by itself; Open works again when the stop succeeds." · "Panel, bir pencereyi güvenle kapatmak için bu aboneliğin veritabanı aracını durduruyor ve ajan henüz yanıt vermedi: {neden}. Panel kendiliğinden denemeyi sürdürür; durdurma başarınca Aç yeniden çalışır." |
| Not reachable or internal | "The panel could not reach the database tool. Try again; if it happens again, tell your administrator." · "Panel veritabanı aracına ulaşamadı. Yeniden deneyin; yine olursa yöneticinize söyleyin." | "The panel could not reach the database tool. Try again; if it happens again, Services shows why." · "Panel veritabanı aracına ulaşamadı. Yeniden deneyin; yine olursa nedeni Hizmetler'de görünür." |

Existing keys reused where they fit: `dbt.importBlockedUser` (`web/src/i18n/dataTools/en.ts:41`) for
"no user", the present card's ping keys.

> **Amendment of 13 December 2026 (slice S3, the planner's decisions 1, 2 and 8).**
> - **No "Enter current password".** It is not part of this change. A user without a stored
>   password, and a password the database refused, show the first sentence of the block above and
>   the existing "Set a new password" window, with its honest warning ("Sites and programs that
>   use the old password stop connecting until you give them the new one."). There is no agent
>   password check, no store route and no new record. The two codes' `next` is `set_new_password`.
> - **No "Take CelikPanel's".** The agent has no call that takes CelikPanel's template back. A
>   changed template's words say what is true and that the server's owner moves the file away and
>   the administrator turns the tool on again in Components (the install writes an absent file);
>   `next` is `components`. "A breaking setting in a changed template" says the same.
> - **Every state leaves the panel in one shape**: code, kind, who, the fix as a named action for
>   this reader, and the sentence for this reader in both languages (`cmd/panel/dbmanager_card.go`).
>   A customer never receives an administrator's action (`next` `none`) and no customer sentence
>   holds a path, a unit name or a code, and a customer receives one general code
>   (`DBM_NOT_AVAILABLE`) for every cause only the administrator acts on. No sentence holds a
>   literal `{file}`, `{setting}`, `{unit}` or `{site}`: where the reading names it, it is filled;
>   otherwise the same sentence is said without the name.
> - **Components** (fix round 1) shows what the agent's tool-wide reading (the door's timer's, no
>   subscription; read only, at most 16 drop-ins of 64 KiB a directory, links not followed)
>   finds, each with the administrator's words: a changed template (`DBM_TEMPLATE_CHANGED`, with
>   `DBM_PROTECTION_REDUCED_BY_OWNER` or `DBM_BREAKING_SETTING` when it leaves out or changes a
>   protection key), the server owner's drop-ins on the template units in /etc/systemd/system and
>   /run/systemd/system (`DBM_OWNER_SETTING`, `DBM_PROTECTION_REDUCED_BY_OWNER`,
>   `DBM_BREAKING_SETTING`), failed instances (`DBM_UNIT_FAILED`), instances running without
>   their template (`DBM_RUNS_WITHOUT_TEMPLATE`, who acts: the server's owner), an owner's file
>   in the tool's place while it is partly installed (`DBM_OWNER_FILE`), and owed work
>   (`DBM_WORK_OWED`). One protection line; a second protection finding is among the findings.
>   `DBM_UNITS_DIFFER` (an effective value no file explains) is read for one subscription's
>   instance at its Open and said there.
> - *Fix round 2 (13 December 2026):* the tool-wide reading reads the drop-ins of the template
>   units in the four places systemd reads them: /etc/systemd/system, /run/systemd/system,
>   /etc/systemd/system.control and /run/systemd/system.control (where `systemctl set-property`
>   writes). A `.d` path must be a real directory; it is opened without following a link and
>   listed with a bound (at most 64 names, never the whole directory first), and at most 16 of its
>   `.conf` files are read, in systemd's order, each opened without following a link and without
>   waiting, and read only when the opened file is a regular file of at most 64 KiB. What the
>   reading does not read is said with its path, never skipped silently:
>
>   | Code | Kind | When |
>   |---|---|---|
>   | `DBM_SETTING_UNREAD` | unknown | finding: a `.d` path that is not a real directory, or a drop-in that is not a regular file (a link, a pipe), is larger than 64 KiB or cannot be read; it is not read, so whether it changes the tool's units is not known |
>   | `DBM_SETTINGS_MORE` | unknown | finding: a drop-in directory holds more settings than the panel reads here |
>
>   Both are the administrator's (the server's owner acts); no value of any setting is returned,
>   only codes, paths and key names.
> - A database the tool did not list has its words by the right the tool named (a right on
>   another database, a database shown to the user, a right across the server, a role, a proxy,
>   rights not read).
> - **"By itself" only where it is true** (fix round 1). Owed work and a reload the service
>   manager has not taken are done "the next time the tool is opened or turned on" (TR "araç bir
>   sonraki kez açıldığında ya da çalıştırıldığında"), and the words say so. The row "Getting
>   ready at the panel's start" reads, for both readers: "The database tool is getting ready.
>   Nothing to do; Open works in a moment." · "Veritabanı aracı hazırlanıyor. Bir şey yapmanız
>   gerekmez; birazdan Aç'a basabilirsiniz." (the cause may be a turn-on as well as a start). Its
>   administrator's sentence after two minutes says the panel "opens the tool's door when that
>   succeeds" · "başarınca aracın kapısını açar".
> - The licence texts, a failed update's cause and the panel-port refusal's words are not part of
>   this change.
> - *13 December 2026 (the join):* where the table above says "Services", the built words name a
>   place that exists, by meaning: the tool's state, a finding or owed work names Components (the
>   `dbmanager` entry); a stopped engine names the engine's page under Components
>   (`/components/<engine>`); the agent's message names the server's log with the exact command
>   (`sudo journalctl -u celikpanel-agent`, or `sudo journalctl -u {unit}` for a unit), in the
>   administrator's words only. No customer sentence holds a command
>   (`cmd/panel/dbmanager_s3_join_test.go`).

> **Amendment of 13 December 2026 ("Enter current password" as built; this reverses the first
> point of the S3 amendment above).** A user without a stored password (`DBM_NO_PASSWORD`, `next`
> `enter_current_password`) shows the block's own words above, [Enter current password] beside
> them, and under them, smaller, the second offer with the existing [Set a new password] window.
> A password the database refused when it was kept (`DBM_PASSWORD_REFUSED`) keeps
> `set_new_password`.
> - **Route.** `POST /api/v1/domains/{id}/databases/{db}/users/{user}/current-password` with
>   `{"password": "..."}` (1 to 1024 bytes of text; the password only in the body). Who may: the
>   set-password route's own rule, reused (the same right and team-member requirement in the
>   domain dispatcher, the same resolution of the user, `resolveDomainDatabaseUser`); an API
>   token reaches neither route. Answers: 200 `{"kept": true}`, or a refusal with its state
>   (`{error, code, state}`).
> - **The check** (`cmd/agent/database_password_check.go`, `Agent.CheckDatabaseUserPasswordV1`,
>   a read call of 20 s). First, read only, whether the account has rights over the whole engine
>   (the password change's inspection): such an account is never signed in to; an account the
>   engine does not have answers as a wrong password. Then a sign-in as the user and out again,
>   within 10 s: PostgreSQL over loopback naming the user's database (the import's connection);
>   the engine must have asked for the password; MariaDB with the load's client over the socket
>   as the site's account, the password in `MYSQL_PWD`, and `SELECT CURRENT_USER();`, which must
>   name the user. Nothing on the database server changes.
> - **Keeping.** Only after the database accepted it, sealed as every kept password, and only
>   where the panel still keeps none (a kept password is never replaced:
>   `DBM_PASSWORD_ALREADY_KEPT`). No schema change.
> - **Limits.** Per database user (its server and name): five refused passwords in ten minutes,
>   then refused without asking the database (`DBM_PASSWORD_TRIES`, 429 with `Retry-After`,
>   the minutes said). Per person (the operator behind a "Log in as"): twenty passwords sent to a
>   database in ten minutes. One check at a time per database user.
> - **States** (`cmd/panel/dbmanager_states.go`): `DBM_PASSWORD_NOT_ACCEPTED` verified, person
>   (the refused password's words above); `DBM_PASSWORD_TRIES` verified, person, `try_later`;
>   `DBM_PASSWORD_UPDATE_UNFINISHED` prerequisite, administrator, `finish_update` (an Agent
>   older than the panel; never a refused password); `DBM_PASSWORD_NO_ANSWER` unknown, anyone,
>   `try_again`; `DBM_PASSWORD_ENGINE_DOWN` prerequisite, administrator, `start_engine`;
>   `DBM_PASSWORD_NOT_CHECKABLE` verified, server's owner (the engine lets the user in without
>   asking, refuses it by its access rules or for this database, or the account is locked; and,
>   since 14 December 2026, the lasting states the amendment below names);
>   `DBM_PASSWORD_ALREADY_KEPT` verified, person, `set_new_password`; an administrator account
>   is `DBM_PRIVILEGED_USER` and another server's database `DBM_NOT_LOCAL`.
> - **Audit** (H): one record per attempt, `database_user_password_stored`,
>   `database_user_password_refused`, `database_user_password_limited` or
>   `database_user_password_unchecked` (its code in the details), never the password.
> - **The window** is the panel's own dialog (`web/src/components/dbmanager/DBManagerCurrentPassword.tsx`),
>   loaded only when opened, with its words beside the card's (`web/src/i18n/dbManagerPassword/`).
>
> **Amendment of 14 December 2026 (the fix round after the lane's two reviews; this changes the
> check's account and its order in the amendment above).**
> - **No sign-in without the reading.** The reading made as the engine's administrator answers
>   whether the account exists, whether it has rights over the whole engine, and how the engine
>   lets it in. If the reading fails for any reason other than those rights, nothing signs in: the
>   answer is `engine_down` when nothing answers at the engine; `not_checkable` for a lasting state
>   the reading found (MySQL in MariaDB's place, which the check does not support; a name with no
>   `'user'@'localhost'` account) *(the small last round, 14 December 2026)*; otherwise `no_answer`,
>   which stays for an answer that did not come or could not be read. The second reading after a
>   sign-in is gone.
> - **How MariaDB lets the account in** is read from `mysql.global_priv` (MariaDB 10.4 and later,
>   so 10.11 and 11.8): the account is checked only when its `Priv` JSON has no `auth_or` (one way
>   in), its `plugin` is `mysql_native_password`, `ed25519` or `parsec`, and its
>   `authentication_string` is not empty. Any other way (the system account's socket way, an empty
>   password, several ways, another plugin) is `not_checkable` without a sign-in. PostgreSQL keeps
>   its rule: the sign-in must have asked for the password.
> - **The MariaDB client runs as the panel's own service account** (`celikpanel`, the account
>   `celikpanel-panel.service` runs as, by the name the Agent already uses), never as a site's
>   account or `nobody`: that process handed the password over, and no hosted program runs as
>   it. It must be a system account (uid 1 to 999, its group not root's); otherwise the answer is
>   `not_checkable` (`no_answer` until the small last round of 14 December 2026: the state lasts and
>   is not an answer that did not come), with no sign-in and no other account to fall back to.
>   The password is only in `MYSQL_PWD`; the client has no supplementary groups, a minimal
>   environment, `/` as its folder, its own process group, and is killed with its parent. The
>   request no longer names the site.
> - **Error 1698** (the engine refuses a sign-in it takes another way) is `not_checkable`, not a
>   wrong password; 1045 stays the wrong password's answer.
> - **One deadline.** The Agent's whole check (the reading included) ends within 15 seconds
>   (`transport.CurrentPasswordCheckDeadline`), inside the panel's 20 seconds; the sign-in's own
>   10 seconds are inside it. Pinned by `TestCurrentPasswordCheckEndsBeforeThePanelStopsWaiting`.
> - **Words.** The person's own limit has its own sentence (EN "You tried many passwords in the
>   last ten minutes, for this or other database users, so the panel did not ask the database this
>   time. Nothing was kept. Wait {n}, then try again."); a name the Agent does not use is the new
>   `DBM_PASSWORD_NAME_UNUSABLE` (verified, person, `set_new_password`); an administrator account
>   is said in this window's own words (the panel does not keep such a user's password; nothing was
>   kept). The field asks the browser not to fill it with the panel's saved password
>   (`autocomplete="new-password"`, the value browsers honour on a password field; `"off"` until
>   the small last round of 14 December 2026, which they largely ignore there; a browser may still
>   offer to save what was typed).
> - **Audit.** A limit's row names the limit that fired (`limit`: `user` or `person`). Refusals
>   before the check (already kept, not on this server, a limit, no turn) write at most one row per
>   person, user and kind in ten minutes, remembered in memory beside the limits (bounded).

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
- The tool holds no sign-in for this window (fix round 2, 11 December 2026, in place of the
  "tool restarted" words, which are not built): the general page, EN "Open the database again
  from the panel." / TR "Veritabanını panelden yeniden açın."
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
- ~~Panel restarted: EN "The panel was restarted, so this window was closed. Open the database again
  from the panel." / TR "Panel yeniden başlatıldı, bu yüzden bu pencere kapatıldı. Veritabanını
  panelden yeniden açın."~~ *(Removed by fix round 3 of 11 December 2026: the door cannot tell a
  cookie of an earlier panel process from a made-up one, so such a cookie or key reads the general
  "open the database again from the panel" page.)*
- Not reachable: EN "The database tool stopped answering. Open the database again from the panel;
  if it happens again, tell your administrator." / TR "Veritabanı aracı yanıt vermeyi bıraktı.
  Veritabanını panelden yeniden açın; yine olursa yöneticinize söyleyin."
- A refusal at enter (C.3): the first sentence of G.3 for that state, then EN "The panel's
  Databases page shows what to do." / TR "Ne yapılacağı panelin Veritabanları sayfasında
  görünür."; the card shows the state with its fix.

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
and ownership of the domain (`cmd/panel/domain_backup_handlers.go:62–92`). These route checks are
not what keeps a window open: the target function (C.1) proves the person's standing and the right
itself, at the pass, at enter and in every sweep. Today's pass is gated by role and the team-member path
restriction only (`cmd/panel/dbtool_pass.go:11–25`): the new rule is narrower. **Team members:** the
new route refuses them by an explicit check at its start, with a test per method. Today they would
also be refused by the domain sub-route's deny-by-default for an unmapped kind
(`cmd/panel/team_member_authz.go:239–242`), but the refusal must not rest on that.
**Suspended subscriptions:** Open is refused for everyone, administrators included, by the target
function's `s.status = 'active'` (C.1) (the instance is stopped); Export stays.

**Schema.** No table, no column, no migration (082 is taken on `feature/program-jit`). No
`panel_settings` row (F). New durable records, each versioned with one producer and its readers
(§N): the agent's seal and probe record, the PIN, the bin slot, the return's list of what stays.

**Audit.** One record per Open through `auditDetailed` (`cmd/panel/audit.go:61–74`) with the acting
person and the account acted as (`cmd/panel/audit.go:37–46`): action `database_tool_open`, details
`{engine, database, user, outcome}`, outcome `opened` or a C.7 code; one record per stored or
replaced password (`database_user_password_stored`). Never a password, binding, pass, window key or
derived value. *(13 December 2026, as built: one record per "Enter current password" attempt,
`database_user_password_stored`, `_refused`, `_limited` or `_unchecked`, G.3's amendment.)*
Changes made inside the tool are the tool's (ROADMAP's "every change is logged",
`ROADMAP.md:1249`, stays the tool's goal; the beta's panel records the Opens).

---

## I. Slices and proof

Each slice ships alone; S1, S2a and S2b change nothing a customer sees.

> **Amendment of 13 December 2026.** The owner changed how the slices that remain are checked and
> released: each still gets its two independent reviews and a short check in a real browser on one
> system when it is built, but they are no longer released one at a time after their own long
> check on real systems; all work up to the first beta is checked together, once, on Debian and
> Ubuntu, and none of it is published before that check passes. See D-050's amendment of
> 13 December 2026 in `docs/DECISIONS.md`.

| Slice | Content | Needs from the tool | Tests |
|---|---|---|---|
| S0 (theirs) | see the list below | — | theirs |
| S1 Agent | the `dbmanager` sandbox kind with its own slice, template and slice rendering per systemd version and per engines present, the address-rule probe with its control run (D.3), seal and probe record with the forward-compatible seal rule (D.6), reading every rendered directive and the four owner cases (D.6), `DBManager.*` with the lease, the tool lock and the per-subscription locks (D.5, D.10), `Render` at the end of an engine's catalogue operation and in the first `Prepare` after an agent start, Prepare's steps (static account read from the files, MariaDB socket, engines present), real stop, `%i` validation, the return's stop (D.8), the carried-program install kind with its "MariaDB or PostgreSQL" refusal (F, entry hidden), the owner-independence inventory; and a **real-system step** that starts the tool's program under the rendered units | a build of the tool at a pinned commit, used only in this step's tests and lab and never shipped, until S0's first signed release replaces it | render tables per version and per engine set; diff against `program`'s lines (every difference named in D.2); `Slice=` present; `PrivateNetwork=yes` where only MariaDB is installed; seal kept on owner change; a return from N+1 to N with a changed `ExecStart` names no owner change; drop-in detected; a loosening drop-in named; breaking drop-in closes Open and offers no button; stop leaves no socket; service stop leaves sockets; start-limit reset; refused static account and static group, and no refusal for a running instance's dynamic account; the tool lock refuses `Prepare` during `Remove` and `Render`; the agent's start writes nothing; the probe's verdicts (control run failing gives unknown and keeps the last verdict); `systemd-analyze verify`. **Real-system step** on Debian 13 and Ubuntu 24.04: start through a socket; the peer check refusing another account and a member of the panel's group; `PrivatePIDs=` with the handed-socket check on 257 (`celikdbmanager/internal/app/panelway_linux.go:280–290`); `ExecPaths=` naming one file; `DynamicUser=` with the peer check; threads under `TasksMax=64` with `GOMAXPROCS=1`; a forced start-limit hit followed by `Prepare`; `systemctl show -p Slice` naming the slice; the probe's result on each; the other program's own `release/lab/panel-service-check.sh` steps as acceptance cases (L). A failure here changes §D before S2b builds on it; the step runs when no other lab is up |
| S2a Delivery | PIN, key, our verifier, `make dist` placing the program, licence and notice files, the program's slot in the recovery publication with its P0.3 drill, update, return and recovery carrying the program; nothing is offered and no port opens | S0 items 1 and 3; the licence answer for the program (§J.3) | build fails on each mismatch (manifest format, checksums, signature, key, program checksum, missing notices); reproducible double build; recovery publication with the slot and the P0.3 checkpoint drill; update and return keep the right program |
| S2b Door | embedded screens (Path B), the door on 1925 (bound while installed), routes, the request and answer tables with their bounds, window keys, the door's JSON and `/.celikpanel/back`, the last enter refusal kept for the card, control client with `/v1/touch`, record-before-register, the target function with the person's standing and right, end confirmation per subscription and the stop that follows, the hung-instance stop, the sweep with the admission table, immediate ends, the door's stop of unused instances, start-time stop with its retries, the clean-stop call, D-024 codes; nothing offered on screens | S0 items 2 and 4–12; the licence answer for the screens (§J.3) | build fails without `screens/`; header tables (`X-CDM-Request` passes, no forwarding or conditional header, every binding spelling dropped, a `204` passes, a `204` with a body, a `1xx`, a `3xx`, a `304` and a text body refused, `X-CelikPanel-*` from an instance dropped, oversized answers refused); enter with `Origin: null` and with each panel port; a stale cookie replaced and its windows ended; replayed pass; a key without the cookie, or from another address, refused; window replaced; old window cannot act; `TestDBManagerSweepEndsOnRawChange` (C.1); every end sends its call and is retried until confirmed, then `Stop`; a slow end (15 s) is not a failure; two timed-out touch calls stop the instance; one subscription's hung instance does not delay another's ends; each admission refusal ends or holds the window as the table says; the start-time stop retried while the agent is away; restart page |
| S3 Screens and turning on | Open as the main user, the password window, states, door pages, the idle warning from the door, Components entry with the reduced-protection line, the existing-server offer, rights, team-member check, audit | S0's codes | words EN = TR; rights tables (customer, reseller, administrator, team member, suspended, expired); a refusal at enter shown on the card with its fix; lists refresh |
| S4 PHP tools' end | not offered on new installs, bundles changed, the removal note | — | catalogue and bundle tables; an existing server keeps 1924 |

> **Amendment of 8 December 2026.** The licence answers that S2a and S2b need from the tool exist
> (§J.3, E.5): program and screens are carried under Path B. What S2a and S2b still need from the
> tool is S0's other items.

S2a can ship as soon as S0's signed release and the program's licence answer exist: it carries the
program unused. The recovery drill is the longest part of the delivery, and it no longer waits for
the door. **S2b starts only after the licence decision for the screens** (§J.3), because it is the
slice that embeds them in the panel's program.

**S0: what the other program must deliver** (the complete list; §L says what its code has today).
Every item is required for the beta unless it says "may come later".

> **Amendment of 8 December 2026.** On 8 December 2026 the owner said that CelikDBManager need not
> be complete in the first beta and is completed through its own releases; a newer release of the
> tool reaches a server with the CelikPanel release that pins it. This relaxes features inside the
> tool, not the join: the door's and the units' security conditions (S0 items 1 to 12) and the two
> independent reviews and the check on real systems for every slice stay as written. The two PHP
> database tools are no longer offered once the tool is (S4); on a server that has them nothing is
> removed silently, the removal is offered on the screen and is the server owner's action.

1. A signed linux/amd64 release, its public key published, the exact source published.
2. The screens as a `screens/` folder inside the release archive, so the archive's checksum in the
   signed manifest covers them; the manifest stays format 1 (eight lines), which the pin reads.
3. A third-party notices file in the archive: the licence texts of the Go modules in the program
   and of the packages bundled into the screens, and where the source of the MPL-2.0 module can be
   obtained.
4. Screens that work when served by the door (B.3, B.9–B.11):
   - (a) the API at the fixed prefix `/api/v1/`;
   - (b) the window key read from the fragment at start, the fragment removed at once by replacing
     the history entry, the key kept in memory only and sent as `X-CDM-Window`;
   - (c) a door code followed (navigation to `/.celikpanel/ended?c=`) only from an answer marked
     `X-CelikPanel-Door: 1`;
   - (d) activity sent to `/.celikpanel/activity` after the person's input, never to the tool's own
     presence route;
   - (e) the time left and the idle warning taken from the door's JSON (`/.celikpanel/state`,
     `/.celikpanel/activity`), never from `/api/v1/state`, with the warning two minutes before the
     door's end;
   - (f) "Back to the panel" as the fixed link `/.celikpanel/back`, never the instance's
     `return_link`;
   - (g) no origin-wide storage other than look, language and density, each read back only as one
     of its known values.
5. Registration that signs in to the database, bounded at 10 seconds for the panel way, with
   distinct codes for a refused password, a privileged user and too many connections.
6. A remembered end: an end that finds no live sign-in keeps the binding's hash for at least
   120 seconds and answers that it did (for example `{"ended": 0, "remembered": true}`). A
   registration with a remembered binding is refused with a code of its own. The check is made
   under the registry's lock at the moment the registration would become live, not only when it
   arrives, so an end that comes while the registration is still signing in is honoured.
7. A control route `POST /v1/touch {"binding"}` that counts as the sign-in's presence.
8. In the panel way, connections only to the databases the registration lists (C.2).
9. Bounded connections per sign-in: for MariaDB at most two (one for work, one to stop a running
   statement), for PostgreSQL at most two. A customer's connection limits in the engine are shared
   with that customer's sites, and a tool window must not take them all.
10. A panel-way bound on large answers in flight per instance (today the constant eight), and the
    memory figure proven under the unit of §D with the bound the panel sets (two), with eight
    concurrent large answers attempted.
11. The panel way proven under `PrivatePIDs=` on systemd 257, or a statement that it cannot be.
12. The tool's own idle, life and refused-sign-in words matching the door's (G.4).
13. May come later: exit when idle (no live sign-in for a set time). The door's own stop bounds
    an unused instance (D.5), so nothing here depends on it.

**Reviews.** S1, S2a, S2b and S3 are the security lane (S3 carries rights, audit and the firewall
port): two independent reviews each, and S2b one more after its fix round.

**Lab** on Debian 13 (systemd 257) and Ubuntu 24.04 (systemd 255), with the owner's path (install
and update from the published archive). It must show:

1. a customer opens MariaDB and PostgreSQL databases as the main user with no password typed; a
   user without a stored password is opened after "Enter current password";
2. no request the screens make opens another customer's database; a crafted cross-subscription
   grant row is refused; a database of another subscription that still lets every account connect
   cannot be reached through the window;
3. in one browser, an administrator opens databases of two subscriptions: each window acts only on
   its own; a window left open after the same database is reopened gets the "replaced" page; no
   service worker can be registered on 1925; no instance answer reaches the browser as anything
   but JSON or an empty 204; a running statement is stopped from the tool's screen through the
   door, on MariaDB with at most two connections;
4. the browser check of C.3 in current Firefox, Chrome and Safari, and through the second-click
   fallback;
5. the instance runs under a dynamic uid outside the `celikpanel` group, in
   `celikpanel_dbmanager.slice` (`systemctl show -p Slice`); socket files 0600, the directory 0711;
   connecting is refused as a site's account and from inside a sandboxed site program;
6. sign-out, sessions revoked, Log in as, Return, idle, password change, grant removed, transfer,
   a reseller losing the customer, the `databases` right removed, suspension, a lapsed licence and
   database delete each end the window with its page and the instance's binding within one sweep
   (the lab reads the tool's `/v1/about` counts itself);
7. a registration slower than the door's deadline: the end that follows is remembered and the late
   registration refused; an instance made to stop answering is stopped by the agent and its
   windows show the "stopped to close a window safely" page; a window ended during a long
   statement is not stopped as hung;
8. a panel restart stops instances; the old window shows the restart page; the agent stopped
   while the panel starts: the door stays in "getting ready", then opens by itself once the agent
   is back, with no restart of the panel;
9. an instance is stopped five minutes after its last window ended; a failing instance, its start
   limit, then Open works again; reboot, then the first Open;
10. eight large pages at once stay under the unit's memory limit; two instances at their peak
    against the slice's limit on a 2 GiB guest: the slice holds and hosted workloads keep
    answering; after a forced memory kill each window of that subscription shows the general
    "open again" page at its next request or touch;
    tasks stay under 64;
11. Ubuntu 24.04 with PostgreSQL installed: the probe's result and its evidence, then as D.3 says;
    behind an owner's firewall that drops the non-loopback test, the result is unknown and earlier
    rules stay; the same guest without PostgreSQL: `AF_UNIX` and a private network only;
    PostgreSQL installed after the tool: the profile changes and a PostgreSQL database opens;
12. a failed update into the first carrying release with its automatic return: no tool unit runs
    afterwards and the list of what stays is recorded; a kill or reboot during that update; the
    update's idle check after the agent's start passes;
13. update from the previous release and return keep the right program and screens; a socket
    template changed by an update reaches the sockets; a return between two carrying releases
    with a changed `ExecStart` names no owner change;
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

> **Amendment of 13 December 2026 (slice S3 as built).** Item 1: a user without a stored password
> is opened after "Set a new password" (no "Enter current password", G.3). Item 8: there is no
> restart page (G.4, fix round 3 of 11 December): after a panel restart the old window shows the
> general "open the database again from the panel" page. Item 14: there is no "Take CelikPanel's";
> the changed file is shown and kept, and the way back is the owner moving it away and the
> tool turned on again in Components. Item 17: "a fresh install offers only the tool" is not part
> of this change; a fresh install offers the tool in Components and on the Databases card like an
> updated server. S3's row of the table above: the card's states (one shape, both readers), the
> opening page, the pass's language, the administrator's one-action offer and the Components entry; the
> screens' own part is the web builder's.
>
> **Amendment of 13 December 2026 ("Enter current password" as built, G.3).** Item 1 again reads
> "a user without a stored password is opened after Enter current password": the panel checks
> the password by signing in to the database as the user (both engines), keeps it only when the
> database accepts it, and Open works without a reload; a wrong password is refused with nothing
> kept, the sixth refused one in ten minutes is refused without asking the database, and nothing
> on the database server changes. "Set a new password" stays the second offer. Not yet checked
> on real systems: part of the one combined check before the beta.

**Not in the beta:**

- export and import inside the tool; a server-wide view; arm64; Arch in the lab; databases on
  another server; the PHP door's code removal;
- the address-rule probe deciding the uploaded programs' own address rules (a separate later item,
  D.3);
- "Open as {user}" for a user other than the main one, and Open for a database whose domain was
  deleted (C.1);
- a courtesy refusal of an Open while the instances' slice is near its limit (D.1);
- counts of open tools and the slice's figure on Services (F);
- an "any of" requirement in the catalogue (F);
- the tool's own exit when idle (S0 item 13).

---

## J. The owner's decisions

1. **The tool's name on screens.** Recommendation: "Veritabanı aracı / Database tool" on every
   screen; "CelikDBManager" only in Components' detail and the notices. A product name instead
   changes every sentence of §G once.

   > **Amendment of 18 December 2026: decided, the other way.** The owner's words: "her ekranda
   > CelikDBManager yazsın" (every screen shall say CelikDBManager). This replaces the
   > recommendation above. Every screen of the panel names the tool "CelikDBManager", in English
   > without an article ("Open CelikDBManager", "CelikDBManager's state") and in Turkish with its
   > endings after an apostrophe by its Turkish reading (CelikDBManager'ı, 'a, 'ın, 'da, 'dan,
   > 'la; a compound drops the old possessive: "CelikDBManager penceresi"). Where a screen
   > introduces the tool (its Components entry, the first setup's choice, the door's start page),
   > one short sentence still says what it is. Keys, codes, routes, unit names and log lines keep
   > their words, and "database tools" in the plural still means the PHP tools or the tools as a
   > kind. D-050's amendment of 18 December 2026 records it.
2. **On by default on new installs.** Recommendation: on wherever MariaDB or PostgreSQL is
   installed, removable. If off, every new server's cards show "turned off" until an administrator
   acts. (Existing servers are never turned on by an update.)

   > **Amendment of 13 December 2026: decided.** The owner's words: "yeni kurulan sunucularda
   > veritabanı aracı kendiliğinden açık gelsin." (On newly installed servers the database tool
   > comes on by itself.) Built in slice S4 as F's amendment of that date says: a new server is
   > one whose panel database was empty at its first start and whose first setup has not finished;
   > its setup turns the tool on after installing MariaDB or PostgreSQL, through the same
   > operation as "Turn on" in Components, and the bundles do it as the administrator's own
   > action. Existing servers are never turned on by an update.
3. **The licence of the carried copy (program and screens).** The answer for the program is needed
   before S2a starts, and the answer for the screens before S2b starts, because S2b is the slice
   that embeds them in the panel's own program. The tool is GPLv3
   (`celikdbmanager/LICENSE`); the panel's `LICENSE` is commercial and forbids modification and
   redistribution (`LICENSE:6–7`, §1). With the screens inside `bin/panel`, "a separate program
   carried beside the panel" no longer describes the whole delivery.
   - **Path B, the carried copy under the panel's own terms (recommended):** whoever holds the
     tool's copyright licenses the copy CelikPanel carries, program and screens, on the panel's
     terms. If that holder is CELIKBROS itself, no grant between parties is needed: `LICENSE` only
     names the carried copy. Otherwise `LICENSE` names the holder's grant. `NOTICE` still carries
     the libraries' and the screens' packages' notices (MPL-2.0, MIT, BSD), and `SOURCE` says where
     the MPL-2.0 module's source can be obtained. The design stands as written. The tool's
     `LICENSE` is the bare GPLv3 text and names no copyright holder, so the owner confirms who holds
     it. If any part came from someone else under the GPL, Path B covers only the holder's parts,
     and Path A applies to the rest.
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
     and S2b grows by that slot, its drill and its tests, roughly a third more work in the slice
     with the most risk.
   Recommendation: Path B.

   > **Amendment of 8 December 2026: settled.** The tool is no longer under the GPL; its
   > `LICENSE` is the "CELIKBROS FREE-USE LICENSE" 1.3, copyright CELIKBROS. Both works are
   > CELIKBROS's own, so Path B stands with no grant between parties (E.5). Path A and the GPL
   > text above are kept only as considered; they no longer apply.
4. **When the PHP door and its code leave.** Paths: (a) at 1.0, where the release that removes the
   door refuses to update (a preflight with the reason and the fix) while a PHP tool is installed;
   (b) only when the owner decides, release by release. Recommendation: (a), with removal offered
   on the screen from S4 and the removal path kept one release longer than the door.
5. **A plan item of its own.** Recommendation: no; the `databases` right governs it.

---

## K. Doubts

1. **The window key in memory only** means a reloaded window must be opened again from the panel.
   Kept as decided; `sessionStorage` would avoid it at no loss of isolation between windows.
2. **Isolation between windows rests on the screens** holding the key only in memory (S0). The
   door enforces the key, but a screen that put it in shared storage would undo B.9; the review of
   S0's screens must check it.
3. **The release, key, screens folder, notices, memory proof and date** depend on the other
   project: S2a and S2b cannot start without them, and nothing here can be dated before then.
4. **A provider's cloud firewall** in front of the server must also allow 1925; the panel cannot see
   it. The card's ping tells the person the door is not reachable and the administrator's sentence
   says to check the provider's firewall.
5. **Socket activation on 255 and 257** (start limit, results) is reasoned from systemd's
   documented behaviour; S1's real-system step settles it before S2b. That `ExecPaths=` may name a
   single file is in the manual ("Non-directory paths may be specified as well", systemd.exec(5));
   the real-system step still runs it.
6. **A server where the address rules are not enforced** runs the tool with PostgreSQL reachable
   and with the network beyond the server reachable too (D.3). The choice is to install there and
   say so to the administrator; the alternative, keeping PostgreSQL databases closed on such a
   server, would keep the protection but take the tool away where the owner most needs it.
7. **The 15 % slice** keeps one instance at its peak on a 2 GiB server; a second subscription's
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
    died comes back empty only at the next connection, and each of its windows ends with the
    general "open again" page at its own next request or touch (fix round 2).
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
  exit when idle (S0 item 13, which may come later).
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
  item 10). Database connections per sign-in are pooled: up to four per PostgreSQL database, and a
  pool for any database asked for (`celikdbmanager/internal/engine/postgres/session.go:153–170`);
  for MariaDB a session pool with no upper bound and a control pool of two, which sends the
  statement stops (`celikdbmanager/internal/engine/mariadb/session.go:51`, `:55`,
  `celikdbmanager/internal/engine/mariadb/driver.go:383–393`, `place.go:87`; S0 item 9).
- The request-body bound (1 MiB, `server.go:24–30`) is in its code. The registration's `databases`
  list is for display only (`panel.go:156–157`; S0 item 8). The stored look, language and density
  are read back only as known values (`celikdbmanager/web/src/lib/look.ts:27–53`; S0 item 4 (g):
  present).

---

## M. What is not established

- ~~Whether `LISTEN_PID` and the tool's handed-socket check hold under `PrivatePIDs=` on systemd 257.~~
  *Established 8 December 2026 by the other project on Debian 13 (systemd 257): they hold
  (D.2's amendment); S1's real-system step repeats it under CelikPanel's own render, and shows
  that a stop there ends with `Result=signal` and is read as stopped.*
- *Established 8 December 2026:* the licence of the carried copy (§J.3, E.5).
- Each browser's `Origin` and `Sec-Fetch-Site` for the form submitted from the panel's empty window
  (expected `null` and `same-site`), and that the panel's reference reads `closed` after the
  answer (C.3's browser check).
- The exact unit results and socket state after the start-limit sequence on 255 and 257.
- The probe's verdict on both systems, with its control run, and behind a restrictive owner
  firewall (D.3).
- Whether systemd's name service answers for dynamic accounts on each server (D.4 reads the files,
  so the answer changes nothing in the design).
- The time an end takes during a long statement on each engine (C.5's 25 s), and the time of a
  MariaDB statement stop with two connections (S0 item 9).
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
- *Added 11 December 2026 (S2b fix round 1).* Whether the panel's stop reaches `StopInstances`
  within its five seconds on each server, under `systemctl stop` and under an update's stop. When
  the agent does not answer in time, by reading: the door on 1925 is closed with the panel; each
  instance's sockets are mode `0600` and owned by the panel's account, so only that account and
  `root` can connect; a binding's random values lived only in the panel's memory (gone) and the
  instance's; a sign-in ends at its registered idle or life; and the next start stops every
  instance, asked again until it is confirmed, before the door binds. The real-system step
  confirms it.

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
  - the agent's seal and probe record, version 1: written by `Install` and `Render`, read by
    `State`, `Prepare` and `Render`; later releases only add fields, and an older agent ignores
    the fields it does not know (D.6); a release from before the tool ignores the record;
  - the PIN, format 1: read only at build;
  - the program slot of the recovery publication: read by the recovery executor;
  - the return's list of what stays, version 1: written by the return, read by the next carrying
    release's agent.
- **3** (stop the unsafe action at its boundary, `:120`): checksum and seal checks before start;
  Open closed on a breaking setting; an unconfirmed end or a hung instance stops that subscription's
  instance only.
- **4** (every mutation carries a recovery contract, `:133`, `:144–149`): `Install`, `Remove` and
  `Render` with partial states and resume (D.7, D.10), each under the server-wide service
  mutation lease as a recorded step. That includes the `Render` in the first `Prepare` after an
  agent start; the agent's start itself writes nothing, so an update's idle check sees every write
  (D.5). The return's stop and record (D.8).
- **5** (recovery survives the candidate's failure, `:160`): the bin snapshot and the new slot; the
  stop lives in the candidate's own `rollback.sh`.

P0 items: P0.1 and P0.3 (`:207`, `:209`), because the recovery executor gains a slot and the return
gains a step; the drill is required before S2a ships. P0.2 (`:208`), because the panel's start must
keep the door's state visible and recover by itself while the agent is unavailable, with no extra
mutation (C.6). P0.5 (`:211`), because port 1925 can stay in the saved firewall rule set after a
return or a removal and is restored at boot with management absent (D.9). Schema transition: none
in the panel's database. Evidence: the lab of §I on both servers.
