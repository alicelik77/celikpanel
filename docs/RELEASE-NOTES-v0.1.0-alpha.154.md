# v0.1.0-alpha.154

[Türkçe](RELEASE-NOTES-v0.1.0-alpha.154.tr.md)

> **Published** on 2026-12-01 (UTC): release commit `4e106d35c`, GitHub pre-release at 21:10:58Z, download portal at about 21:15Z (public check 27/27).

**A security release: the panel's sign-in cookie alone no longer works.
Every request to the panel must also carry the sign-in key that the panel
gives its own page at each sign-in.** One correction comes with it: on a
server where CelikPanel's remote access to MariaDB is on and MariaDB's host
name lookup is off, the panel reaches its own MariaDB again. Nothing else is
added. The panel's database layout does not change. **Only the owner
updates installed panels, from the panel's own update screen.**

## Updating from alpha.153

1. Update from the panel's own update screen, as before.
2. **The panel's database layout does not change** (it stays schema 81).
   An update that fails before the new panel has started returns to
   alpha.153 by itself. A completed update is not taken back; see "Going
   back to alpha.153" below.
3. **Read "Before updating" below** if a script or a program uses the panel
   with a sign-in cookie, if a proxy or a security program stands between
   browsers and the panel, or if a panel tab has been open since before
   alpha.152's update. On the ordinary path nobody is signed out, and
   nothing of a customer's is restarted, reloaded or interrupted.

## What this release gives

- **The sign-in key is now required.** Since alpha.152 the panel gives its
  own page a sign-in key at every sign-in, in the header
  `X-CelikPanel-Session-Proof` of its answer, and the page sends that key
  with each of its requests. From this release the panel refuses every
  request that carries the panel's sign-in cookie without the key of that
  sign-in, before anything is done or written. The one exception is the
  sign-out, which only signs out.
- **What that closes.** A browser sends the panel's sign-in cookie to every
  website or service on the panel's own host name, whatever its port. Until
  this release, such a website or service that read the cookie could act
  with it alone as the person in the panel, from anywhere. From this
  release the cookie alone does nothing in the panel: it reads nothing,
  changes nothing, does not keep the sign-in from ending when it is idle,
  and opens no database tool. A cookie that such a website or service puts
  into the browser does not belong to the key that the person's page holds,
  and is refused, so the person never works inside another account.
- **One correction comes with it.** Since alpha.130, on a server where
  CelikPanel's remote access to MariaDB is on and MariaDB's host name lookup
  had been turned off, the panel could not reach its own MariaDB and said
  that MariaDB did not answer. The panel now reaches it; see "The MariaDB
  correction" below.

## Before updating: what the server's owner should know

- **Updating from alpha.153 or alpha.152 signs nobody out.** Sign-ins made
  on a page of alpha.152 or later hold their key, and nothing is asked. A
  sign-in made before alpha.152's update that is still open (a sign-in lasts
  at most 24 hours) signs in once, with "The panel was updated, and this
  sign-in is from before the update. Sign in again to continue; nothing on
  the server was changed."
- **Updating directly from a release before alpha.152.** The administrator
  sign-ins that existed when the updated panel first started are accepted
  without a key for the first hour of that panel's running, so that the
  update page reaches its end by itself; such a sign-in cannot start "Log in
  as". Everyone else (resellers, customers, team members, "Log in as"
  sessions) signs in once, with the words above. The update page may ask
  for one sign-in before it shows the result, when the panel is started a
  second time during the update. If you return to the update page after
  more than an hour, reload it. After that hour, or after a restart of the
  panel within it, the administrator signs in once too.
- **Reload every panel tab that has been open since before alpha.152's
  update.** A page that old cannot keep the sign-in key: signing in on it
  repeats its own words ("Your sign-in was accepted, but your browser did
  not keep it …") until the page is reloaded. The server cannot reload such
  a page.
- **Scripts and programs that use the panel with a sign-in cookie.** A
  script that signs in with a password and then calls the panel's API with
  the sign-in cookie must read the header `X-CelikPanel-Session-Proof` from
  the answer that completed the sign-in and send it with every request;
  otherwise every request is refused (401 `SIGNIN_PROOF_MISSING`). A
  program that uses an API token (`Authorization: Bearer …`) needs nothing
  new: API tokens are not affected.
- **Something in front of the panel that removes the header
  `X-CelikPanel-Session-Proof`** (a proxy or a security program, in front
  of the server or on the person's own network or computer): the panel
  cannot be used through it, licence entry and the panel's own update
  included. The page ends such a sign-in at once, and the sign-in page says,
  on every load until a sign-in works, that something on the way removed
  the panel's sign-in key and who acts. Whoever runs that thing lets the
  header through in both directions (in the panel's answers and in the
  page's requests), or the panel is opened directly, not through it.
  Nothing on the server is changed by this. If anyone reaches the panel that
  way, check it before updating.

## What to expect after updating

- **The update ends no sign-in made on a page of alpha.152 or later and
  restarts, reloads or interrupts nothing of a customer's:** no program, no
  scheduled task, no PHP pool, no web server, no database session. While it
  runs the panel is not available; hosted sites, mail, DNS and databases
  keep running. The update page reaches its end by itself, as before. The
  panel reads the moment at which alpha.152 first started and writes
  nothing new; only on a direct update from an earlier release, or when
  that record is missing, does the new panel's first start write it.
- **As after every update since alpha.150,** about three minutes after its
  start the panel decides again whether hosted sites may reach this
  server's own ports 465 and 587, and about five minutes after its start it
  looks once more at the sites that are still outside their limits; a site
  inside its limits is not touched.
- **The panel's own connection to this server's MariaDB** goes through
  MariaDB's local socket from the first change the panel makes there.
  Nothing in MariaDB is changed, restarted or reloaded; see "The MariaDB
  correction".
- **The words a person can meet on the sign-in page.** Each case asks for
  one sign-in, and nothing on the server is changed:
  - **the key is missing** (site data cleared, the panel opened at another
    address or port, or a sign-in made by a page of an earlier release):
    "This browser does not hold the panel's sign-in key for this sign-in:
    its site data was cleared, the panel was opened at another address or
    port, or the sign-in was made by a page of an earlier panel release.
    Sign in again; nothing on the server was changed."
  - **the cookie does not belong to this page's sign-in** (a cookie put
    into the browser by something else): "The sign-in cookie this browser
    sent does not belong to this page's sign-in, so it was not used and
    nothing was changed. Sign in again. If this keeps happening, another
    website or service on <the host name> is replacing the panel's cookie:
    the server administrator should check what runs on that host name."
  - **the key removed on the way:** "Something on the way between this
    browser and the panel removed the panel's sign-in key, so the panel
    cannot be used from here: it requires that key with every request. This
    browser was signed out; nothing on the server was changed." The words go
    on to say who acts and what to do (see "Before updating"); they stay on
    every load and go away by themselves once a sign-in works.
  - **a browser that does not let the panel keep its key** (some private or
    hardened modes): "This browser does not let the panel keep its sign-in
    key, so you will have to sign in again when this tab closes, when the
    page reloads, and in every new tab."
  - **two-factor authentication turned on while the key was removed on the
    way:** the sign-in page adds that the change was applied: two-factor
    authentication is on, the authenticator entry just set up gives the code
    at the next sign-in, and new recovery codes are made under My account,
    Recovery codes, Make new codes.
- **The database tools.** Open asks the panel for the tool's one-time pass
  with the page's key, like every request of the page. The tool's window on
  port 1924 is admitted by the tools' own cookie, as in alpha.153; the
  panel's cookie alone opens nothing there.
- **Trying a new panel port.** The browser keeps the sign-in key for each
  port, so the new port asks for one sign-in. Press "Keep port …" at the new
  port first: until the port is kept, the tab on the old port asks for one
  sign-in too if it is used.

## What this release does not protect against

- **A website or service on the panel's own host name** still receives the
  panel's cookie and the tools' cookie, whatever its port. It can still:
  - sign the person out: the sign-out is the one request the panel accepts
    without the key; by writing very many cookies of its own it can also
    push the panel's cookie out of the browser;
  - put a cookie into the browser that makes the person's next request
    refused; the person reads the words for a cookie that does not belong
    to the sign-in and signs in once;
  - with the panel's cookie and the tools' cookie together, reach a
    database tool that the person has open, only from the person's own
    network address (the same shared connection, the same VPN exit, the
    same IPv6 network), until that tool's sign-in ends;
  - for one hour after a direct update from a release before alpha.152,
    use with the cookie alone the administrator sign-ins that existed when
    the updated panel first started. Within that hour such a cookie can do
    anything that administrator can, including creating lasting
    credentials such as an API token or another administrator account. The
    same hour applies on a server whose panel database has lost the record
    of the moment the sign-in key first started (for example a database
    restored from a copy without it).

  That host name should serve the panel alone.
- **A script that runs on the panel's own pages** can read the sign-in key
  and act as the person; this release does not defend against that.
- **The other points of the alpha.153 notes under "What this release does
  not protect against" stay as they were:** a fault in a tool's own pages,
  the tools' local server on the server, a page at another address of the
  same site, and a browser that sends no fetch metadata headers
  ([alpha.153 release notes](RELEASE-NOTES-v0.1.0-alpha.153.md)).

## The MariaDB correction

- **What a person saw.** On a server where CelikPanel's remote access to
  MariaDB is on and the administrator agreed to turn MariaDB's host name
  lookup off, creating a MariaDB database from the panel failed once
  MariaDB had restarted with the lookup off. The administrator read
  "MariaDB did not answer at the address recorded for it, so nothing was
  changed. You fix it: start it on Components → MariaDB …", a customer that
  only the server administrator can fix it, although MariaDB was running.
  The panel's other work in MariaDB (database users, passwords, rights,
  deletion, connection limits) failed the same way. This could happen
  since alpha.130, the release in which CelikPanel first turns MariaDB's
  host name lookup off in its own option file, with the administrator's
  agreement.
- **Why.** The panel's own MariaDB account, `celikpanel_admin`, is an
  account for local connections (`localhost`). The panel connected to it
  over the network to `localhost`; with the lookup off, MariaDB no longer
  takes such a connection as local and refuses it, and the panel took that
  refusal for "did not answer".
- **What changes.** The panel's own account now connects to this server's
  MariaDB through MariaDB's local socket, where it is matched as local
  whether the lookup is on or off. Nothing in MariaDB is changed: no
  account, no right and no option file is written, and nothing is
  restarted or reloaded. A server in this state works again after the
  update, with no step by anybody.
- **What stays.** A MariaDB server record that an administrator registered
  (another machine, an address such as `127.0.0.1`, another port, or an
  account of their own) is still reached over the network exactly as it is
  recorded, so its account must be allowed from the address the panel
  connects from.
- **The new words.** When MariaDB answers but does not allow the account
  from the address the panel connects from, the panel now says so instead
  of "did not answer". The administrator reads: "MariaDB answered but does
  not allow the account CelikPanel connects with from the address
  CelikPanel connects from, so nothing was changed. You fix it on MariaDB
  itself: allow that account from this server’s address (for an engine on
  this machine, also from 127.0.0.1 and ::1 when its host name lookup is
  off). Then try again." A customer reads that only the server
  administrator can fix it, and what to ask for. A database server that
  really does not answer is still reported as not answering.

## Going back to alpha.153

- **An update that fails returns to alpha.153 by itself** and leaves
  nothing of this release behind.
- **A completed update is not taken back.** The panel offers no way back,
  and the release's `rollback.sh` refuses a completed update.
- **Do not bring alpha.153 back by hand.** If it were brought back, it
  would check the sign-in key only when a request carries one: the pages of
  this release keep working, and the panel's cookie alone would work again
  until this release runs again. When this release returns, sign-ins made
  meanwhile on a page of alpha.152 or later keep their keys, and nothing is
  asked. alpha.153 would also connect to MariaDB over the network again: on
  a server with MariaDB's host name lookup off, every panel action in
  MariaDB would fail again with "did not answer". This release leaves
  nothing behind that alpha.153 would read differently.

## Known limits

- **A server whose clock was set back** behind the moment at which the
  panel first started with the sign-in key, with something on the way that
  removes the key from the page's requests: after each sign-in the sign-in
  page shows "The panel was updated, and this sign-in is from before the
  update …" instead of the words for a key removed on the way, until the
  server's clock passes that moment. Opened directly, not through that
  thing, the panel works.
- **Something on the way that empties the header's value instead of
  removing it:** the sign-in page shows the words for a cookie that does not
  belong to this sign-in, which name another website or service on the host
  name, not the words for a key removed on the way. What to do is the same:
  let the header through unchanged, or open the panel directly.
- **A browser that does not let the panel keep its key** asks for a sign-in
  at each reload, in each new tab and when the tab closes.
- **A page of a release before alpha.152** that is still open shows its own
  words after each sign-in until it is reloaded.
- **After a direct update from a release before alpha.152,** the update
  page may ask for one sign-in before it shows the result; reload it if you
  return after more than an hour. If the panel cannot record the moment of
  its first start (its own database refuses the write), no sign-in from
  before the update is carried: everyone signs in once, and the panel's log
  says so.
- **A MariaDB server record that an administrator registered at
  `127.0.0.1` or `::1`,** with an account that exists only for
  `localhost`, is refused by MariaDB while its host name lookup is off. The
  panel now names that refusal; the administrator allows that account from
  that address on MariaDB itself.
- **The "Database rights by exact name" box** on the MariaDB page still
  says "The database server did not answer." and "Check that MariaDB runs
  on that server and can be reached from this one." when MariaDB refused
  the address, not the new words.
- The open list of alpha.153 stays open where this release does not close
  it ([alpha.153 release notes](RELEASE-NOTES-v0.1.0-alpha.153.md)). Its
  point that a website or service on the panel's host name can act as the
  person in the panel from anywhere with the panel's cookie alone is closed
  by this release, and so are the two cases of the alpha.152 notes in
  which a planted cookie was still accepted (apart from the hour after a
  direct update described above).

## Checked in the lab

Lab check finished: one run on the pair of test servers, a Debian 13 server
and an Ubuntu 24.04 server, on 1 December 2026, between about 09:20 and
10:35 UTC. Both servers started on alpha.153 with an administrator, a
reseller and a customer signed in, and were updated through the panel's own
update page. On the Ubuntu 24.04 server CelikPanel's remote access to
MariaDB was on, with MariaDB's host name lookup off. The browser was
Chromium. The figures below are as measured; what the lab met is in "Known
limits".

- **The update** brought the panel back 74 seconds after the press on both
  servers, and each page said by itself that it had finished. Nobody was
  signed out: the reseller's and the customer's open tabs went on with their
  key. A reader outside asked the hosted sites throughout: 709 rounds, no
  answer lost. The web server, PHP, the sites' programs, MariaDB and
  PostgreSQL kept their processes and start times. A second update, between
  two builds of this release, succeeded on both servers, and every open tab
  went on with the same key.
- **The key goes with every request.** After a fresh sign-in, in English and
  in Turkish on both servers, 617 of 617 requests of the page to the panel
  carried the key.
- **The cookie alone opens nothing.** A website made for the run on the
  panel's own host name read the signed-in administrator's cookie. Sent from
  another machine without the key, with `absent` and with a wrong value, on
  reading, changing, "Log in as", a database tool's pass, the licence and
  the update pages' requests, and on port 1924: 31 of 31 refused. Nothing
  was done, no cookie was set, the sign-in's last use did not move and no
  audit line was written. The sign-out with the cookie alone ended the
  sign-in, as these notes say. A planted customer's cookie in the
  administrator's browser gave the words for a cookie that does not belong
  to the sign-in; nothing was done or recorded in the customer's account,
  and one sign-in brought the administrator back. A request with an API
  token worked without the key.
- **The key removed on the way** (a proxy made for the run that removes only
  this header, first from the panel's answers, then only from the page's
  requests): one sign-in ended at once on the sign-in page with the reason,
  in English and in Turkish, on every reload and through a second attempt;
  the sign-in was ended on the server; no loop. With the header let through,
  one sign-in worked and the notice went by itself. The second step of a
  two-step sign-in, "Log in as" and "Return to my account" ended the same
  way. Turning two-step sign-in on through the proxy showed the added
  sentence; afterwards the authenticator's code signed in directly and new
  recovery codes were made. Behind the proxy the licence page and the update
  page showed the sign-in page with the reason.
- **A browser that cannot write its storage** (made to fail by the lab): the
  sign-in page said so once; a reload, a new tab and the update page each
  asked for one sign-in.
- **The first hour after the record of the first start was missing**
  (produced on a copy of one server that was thrown away, by removing the
  record and starting this release): the administrator's sign-in that
  existed at that start was answered with the cookie alone, as these notes
  say, but could not start "Log in as"; a reseller's and a customer's were
  refused; a new administrator sign-in made after the start was refused with
  the cookie alone, also with the server's clock set back two hours; after a
  restart of the panel inside the hour the administrator's old cookie alone
  was refused too.
- **The database tools** opened from the panel for a customer on both
  servers (phpMyAdmin on both, phpPgAdmin on Debian 13) and ran a query in
  each.
- **MariaDB with host name lookup off** (Ubuntu 24.04): as a customer and as
  the administrator, creating a database and a user, changing a password,
  granting and revoking a right and deleting both worked. MariaDB saw the
  panel's 42 connections as its local account; MariaDB was not restarted,
  and its accounts, rights and option file were unchanged. The same list
  worked on Debian 13, where the lookup is on. A record registered at
  `127.0.0.1` with an account that exists only for `localhost` was refused
  with the new words, in English and in Turkish.
- **An update made to fail** (Debian 13, from alpha.153): the server
  returned to alpha.153 by itself and the page said so; every sign-in from
  before kept working, and the cookie alone was accepted again, as "Going
  back to alpha.153" says.
- **Not checked in the lab:** a direct update from a release before
  alpha.152 (the pair holds no such state; its first hour was produced as
  described above); a page of a release before alpha.152 left open; the
  panel opened at another port (the two test servers are linked, and a
  linked server refuses a port trial); a browser in which reading the page's
  storage fails as well (alpha.152's known limit: the page shows its general
  error); a database server that does not answer at all; browsers other than
  Chromium.

## Evidence

No schema change: no file under `internal/db/migrations/` changes; the
layout stays 81. No new settings row: the panel reads
`auth.signin_proof_since` in `panel_settings`, which alpha.152's first start
wrote, and writes it only when it is missing (a direct update from an
earlier release), once, at the real start, never by its start check. The
refusals are alpha.152's codes, each a 401 that writes nothing (no
`last_seen`, no session ended, no `Set-Cookie`, no audit row, no log line):
`SIGNIN_PROOF_MISMATCH` for any value other than `absent`; for no header or
`absent`, `SIGNIN_FROM_BEFORE_UPDATE` for a sign-in from before the first
start and `SIGNIN_PROOF_MISSING` otherwise. A request without the header
now counts as `absent`. Only `POST /api/v1/auth/logout` is accepted without
the key; it only signs out and does not count as use. API tokens, and the
requests that linked servers send each other for DNS, are decided before
the cookie and are unchanged. One new refusal code,
`DATABASE_ENGINE_HOST_REFUSED` (409), when MariaDB answered and refused the
address. The panel's client file for its own MariaDB account on this server
names `host="localhost"` and `protocol=socket`; every other record keeps
`protocol=tcp` to exactly what it names. The page's first-load path's
compressed ceiling went from 111 to 112 KiB; it measures 111.03 KiB
compressed (357.78 of 361 KiB raw, whose ceiling is unchanged).

Tests by part:

- The requirement and the one exception: `TestSigninProofIsRequired`,
  `TestSigninProofRuleForBothSlices`,
  `TestSigninProofLogoutExemptionIsNotUse`,
  `TestSigninProofAnonymousStillAuthRequired`,
  `TestSigninProofInTheStartupRecoveryView`.
- A refusal writes nothing, and no route answers the cookie alone:
  `TestSigninProofCookieAloneNeitherKeepsNorEndsASession`,
  `TestSigninProofNoRouteAnswersTheCookieAlone` (797 paths, seven methods,
  without the header and with `absent`, with an administrator's cookie:
  only the public paths and the sign-out reach a handler).
- Sign-ins from before the update:
  `TestSigninProofTransition`,
  `TestSigninProofCarryBelongsToTheStartThatWroteTheRow`,
  `TestSigninProofCarryIsTheSessionsThatExistedAtTheStart`,
  `TestSigninProofLogInAsAndReturnNeedTheSessionsProof`,
  `TestSigninProofCarriedLogInAsIsRefusedWhenTheProofIsRequired`,
  `TestSigninProofSinceIsWrittenOnceAndAFailureCarriesNothing`.
- Where the key is handed out: `TestSigninProofSessionAnswersAreThePanelsOwn`.
- The database tools' pass:
  `TestSigninProofDBToolsPassNeedsTheProofAndTheCookieAloneOpensNothing`.
- API tokens: `TestSigninProofLeavesAPITokensAndRemoteDNSAlone`.
- Scripts: the test panel client of `deploy/e2e`
  (`test_sign_in_proof_is_kept_sent_and_never_recorded`).
- The page: web `session-proof` (a sign-in answered without the key, the
  key removed from the page's requests, no repeated sign-in loop, the reason
  kept on every load until a sign-in works, two-factor authentication
  turned on, storage blocked, the words in English and Turkish).
- MariaDB: `TestMariaDBOwnAccountOnThisMachineConnectsThroughTheSocket`,
  `TestMariaDBOtherRecordsKeepTheirTCPConnection`,
  `TestMariaDBDriverCallsReachAServerWithNameLookupOff`,
  `TestMariaDBHostRefusalTravelsFromTheClient`,
  `TestClassifyDatabaseEngineRefusalTellsARefusedHostFromNoAnswer`,
  `TestDatabaseHostRefusedMessageSaysTheEngineAnswered`,
  `TestDatabaseEngineHostRefusalIsNotNoAnswer`,
  `TestDatabaseEngineHostRefusalReadersElsewhere`,
  `TestDatabaseClientMeaningTellsARefusedHostFromNoAnswer` (the agent);
  the web tests of the refused-address words in English and Turkish.
