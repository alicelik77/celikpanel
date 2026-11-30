# v0.1.0-alpha.152

[Türkçe](RELEASE-NOTES-v0.1.0-alpha.152.tr.md)

**A security release: a sign-in cookie that another website or service on
the panel's own host name planted or replaced no longer puts a person into
another account.** Nothing else is added. The panel's database layout does
not change. **Only the owner updates installed panels, from the panel's own
update screen.**

## Updating from alpha.151

1. Update from the panel's own update screen, as before.
2. **The panel's database layout does not change** (it stays schema 81).
   An update that fails before the new panel has started returns to
   alpha.151 by itself. A completed update is not taken back; see "Going
   back to alpha.151" below.
3. **Sign-ins made before the update keep working.** The few cases that ask
   for one sign-in are listed under "What to expect after updating".
   Nothing of a customer's is restarted, reloaded or interrupted.

## What this release protects against, and what it does not

- **The panel's own host name is shared by every port.** A browser sends
  the panel's sign-in cookie to every website or service on the panel's
  exact host name, whatever the port, and such a website or service can
  also set a cookie under the panel's name in the browser.
- **From this release, a cookie that such a website or service planted or
  replaced is refused.** The panel's pages of this release refuse it before
  anything is done or written in any account. The person reads on the
  sign-in page that the cookie the browser sent does not belong to this
  page's sign-in, and signs in once to continue in their own account.
- **What it does not do: a cookie that such a website or service read can
  still be used by it,** as before this release. So the sentence of the
  alpha.148 release notes stays true: that host name should serve the panel
  alone.

## How it works

At every sign-in the panel gives its own page a second value, the sign-in
key, in a header of its answer (`X-CelikPanel-Session-Proof`). Only the
panel's page keeps it, in the browser's storage for the panel's exact
address and port, and sends it with each of its requests to the panel; a
cookie that someone else put into the browser does not belong to that key,
so the panel refuses the request. The key is computed from the panel's own
secret key file and the sign-in, so nothing new is stored on the server and
there is nothing new to back up.

## What to expect after updating

- **The update ends no sign-in and restarts, reloads or interrupts nothing
  of a customer's:** no program, no scheduled task, no PHP pool, no web
  server, no database session. While it runs the panel is not available;
  hosted sites, mail, DNS and databases keep running. At its first start
  the new panel writes one setting: the moment this release first started.
- **The update page reaches its end by itself,** as before. Pages that were
  open during the update keep working without a new sign-in, also after
  they have loaded this release.
- **"Log in as" from a sign-in older than the update asks for one sign-in
  first.** Once the page has loaded this release, the first "Log in as" of
  a person who signed in before the update opens the sign-in page with "The
  panel was updated, and this sign-in is from before the update. Sign in
  again to continue; nothing on the server was changed." After that one
  sign-in, "Log in as" and "Return to my account" work as before. A person
  who was inside a "Log in as" session during the update is asked the same
  once the page has loaded this release.
- **Another port, or cleared site data.** The sign-in key is kept for the
  panel's exact address and port. For a sign-in made on this release,
  opening the panel at another port of the same host name (for example
  while a new panel port is being tried), or clearing the browser's site
  data for the panel, asks for one sign-in; the
  sign-in page says "This browser no longer holds the panel's sign-in key
  for this page: its site data was cleared, or the panel was opened at
  another address or port. Sign in again; nothing on the server was
  changed."
- **A browser that does not let the page keep anything** (some hardened or
  private modes) signs in again at each reload and in each new tab. The
  sign-in page says so once: "This browser does not let the panel keep its
  sign-in key, so you will have to sign in again when this tab closes, when
  the page reloads, and in every new tab."
- **A proxy or a security program in front of the panel that removes
  unknown headers from the panel's answers:** signing in keeps working as
  before, and the sign-in page says once that something between the browser
  and the panel removed the panel's sign-in key. Such a browser is protected
  only as before this release. The administrator should let the response
  header `X-CelikPanel-Session-Proof` through.
- **About five minutes after the updated panel has started,** the panel
  looks once more, as after every update since alpha.150, at the sites that
  are still outside their limits; a site inside its limits is not touched
  (see the alpha.151 release notes).

## Scripts that use the panel with a sign-in cookie

A script that signs in and then sends the panel's sign-in cookie (not an
API token) has nothing to do in this release: a request that does not carry
the sign-in key is accepted as before. API tokens are not affected.

## Going back to alpha.151

- **An update that fails returns to alpha.151 by itself** and leaves
  nothing of this release behind: the one setting is written only when the
  new panel really starts.
- **A completed update is not taken back.** The panel offers no way back,
  and the release's `rollback.sh` refuses a completed update.
- **Do not bring alpha.151 back by hand.** If it were brought back, it
  would ignore what this release wrote: the setting, the header and the
  keys that browsers hold. After a later update to this release or a later
  one, people who signed in under alpha.151 sign in once (the setting keeps
  the moment this release first started).

## Known limits

- **When a planted cookie is still accepted.** Two cases:
  - for 24 hours after the update, a cookie of a sign-in made before the
    update, planted into a browser whose page holds no sign-in key (for
    example a browser in which the person signed out, or which has not
    signed in since the update);
  - a browser whose sign-in answers arrive without the header (see "What
    to expect after updating"): it is protected only as before this
    release.

  A page of alpha.151 that was left open and has not loaded this release
  sends no key either: it is protected once it has loaded this release.
- **A script that runs on the panel's own pages** can read the sign-in key
  and act as the person; this release does not defend against that. The
  database tools the panel opens are served under the panel's own address.
- **Repeated planting can keep signing a person out.** Such a website or
  service can replace the panel's cookie again and again; each time the
  person is asked to sign in, and the sign-in page names the host name on
  which the administrator should look for what replaces it.
- **If the panel cannot record the moment of its first start** (its own
  database refuses the write), sign-ins from before the update are not
  carried over: everyone signs in once. The panel's log says so.
- The open list of alpha.151 stays open where this release does not close
  it ([alpha.151 release notes](RELEASE-NOTES-v0.1.0-alpha.151.md)).

## Checked in the lab

**OPEN** (filled in after the lab).

## Evidence

No schema change: no file under `internal/db/migrations/` changes; the
layout stays 81. One settings row, `auth.signin_proof_since` in
`panel_settings`, written once by the first real start of this release
(never by its start check) and never moved. New refusal codes, each a 401
that writes nothing (no `last_seen`, no session ended, no `Set-Cookie`):
`SIGNIN_PROOF_MISSING` and `SIGNIN_PROOF_MISMATCH`; the existing
`SIGNIN_FROM_BEFORE_UPDATE` also answers a "Log in as" from a sign-in older
than the update and a wrong key sent with such a sign-in. Only
`POST /api/v1/auth/logout` is accepted with a wrong key, and it does not
move the idle clock. The key goes out in `X-CelikPanel-Session-Proof` with
`Cache-Control: no-store` at sign-in, its second step, the two-step changes,
"Log in as" and Return; "Log in as" and Return hand it out only to a
request that carried the key of the sign-in it came on. The database
tools' proxy removes every `X-CelikPanel-*` header both ways. The page's
first-load path carries the key's wrapper: its compressed ceiling went from
110 to 111 KiB; it measures 110.83 KiB compressed (357.51 of 361 KiB raw,
whose ceiling is unchanged).

Tests by part:

- The check and what a refusal writes: `TestSigninProofIsCheckedWhenPresent`,
  `TestSigninProofLogoutExemptionIsNotUse`,
  `TestSigninProofAnonymousStillAuthRequired`,
  `TestSigninProofLeavesAPITokensAndRemoteDNSAlone`,
  `TestSigninProofRuleForBothSlices`.
- Sign-ins from before the update and the setting:
  `TestSigninProofTransition`,
  `TestSigninProofSinceIsWrittenOnceAndAFailureCarriesNothing`.
- Where the key is handed out: `TestSigninProofHasThePagesForm`,
  `TestSigninProofIsIssuedAtEverySite`,
  `TestSigninProofLogInAsAndReturnNeedTheSessionsProof`,
  `TestSigninProofNeverOnCarryOverOrMe`,
  `TestSigninProofSourceHasOneIssuer`.
- What stays as it was: `TestSigninProofInTheStartupRecoveryView`,
  `TestSigninProofDBToolProxyStripsPanelHeadersBothWays`.
- The page: web `session-proof` (the wrapper, the form of the key read
  from the Go test, a sign-in answered without the key, the reasons and the
  notices in English and Turkish, the offline page's check without
  credentials).
