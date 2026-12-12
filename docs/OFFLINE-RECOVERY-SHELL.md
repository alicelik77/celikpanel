# Browser recovery during a panel connection outage

D-025 invariants 2, 3, 5, 6 / P0.2; additive browser cache format v1.
No server observation schema, session authority, license policy, recovery runtime
or native service ownership changes. No installed owner server was updated.

After a successful trusted visit, the browser prepares a small standalone recovery
page. A network failure, a navigation deadline or a server 5xx on a recognized
panel route opens that page at the same address. It retains the existing browser
operation ID **as an unverified reference only**. It does not infer an update
outcome from the browser marker or display private API responses without current
authentication. Since alpha.166 it shows one of three states at a time (see
"Three states" below): for its first two minutes a wait, without commands or
buttons, asking the existing availability endpoint every 3 seconds; after that,
if nothing answered, who can act and two read-only owner SSH commands, asking
every 15 seconds, whether the tab is shown or not. An answer takes the page back
to the panel by itself, at most twice in two minutes in a tab; it does not restart work, change
update locks, reload in a loop or authorize management.

This is automatic **offline guidance**, not authenticated live server status while
the Panel process is stopped. The existing independent owner CLI/SSH view supplies
that status. A new browser, cleared/evicted storage, forced bypass reload, an
unsupported browser or an untrusted TLS connection may have no saved shell.
[Service-worker registration requires a secure context](https://developer.mozilla.org/en-US/docs/Web/API/ServiceWorkerContainer/register).
This does not resolve IP certificate mismatch or make unavailable authentication
material usable. The wider P0.2 automatic live recovery surface remains open.

## Cache and compatibility boundaries

The production build derives the exact public resource graph from the Vite
manifest, caps it at 64 KiB and embeds content hashes, sizes and content types in
the worker. Every resource is fetched without credentials and checked before the
new shell can activate. A partial/mixed build cannot replace the selected shell.
Only that shell's namespaced caches are retired; unrelated caches are preserved.
The normal application HTML, APIs, sessions, license data and operation responses
are never cached. Unknown routes, hosted proxies, non-navigation application
fetches and every non-GET request bypass the navigation fallback. Deliberate
401/403/404/429 responses and redirects retain their original meaning.

Registration is optional and bounded; unsupported/denied registration does not
change update admission. Reviewed update dispatch briefly waits for the same
preparation without relaxing its existing authorization and cross-tab guards.
An existing different root worker is not replaced. Missing reserved files return
404 rather than the SPA, including on supported rollback paths. A previously
installed worker always attempts the network first, so it cannot hold a restored
older application behind a cached version. The offline shell has no mutation
control or persisted credential. Its CSP disallows forms and foreign resources.

## Evidence and remaining acceptance

- Twelve executed worker/registration tests cover immutable resource admission,
  corrupt/mixed responses, cache namespace retention, offline/5xx navigation,
  deliberate refusal, API/proxy/mutation bypass, missing cache and bounded denial.
- 480 web tests pass. Production build passes the unchanged main bundle budgets;
  the separate static shell is approximately 12 KiB.
- Race-enabled Go frontend tests verify JavaScript MIME/revalidation and missing
  reserved-file refusal.
- `web/scripts/test-recovery-browser.mjs` launches an isolated real headless Chrome
  and a loopback-only fixture. It stops the actual HTTP listener, reloads the same
  settings URL, checks EN desktop/TR mobile, exact ID retention, forged-result
  rejection, unchanged storage, API exclusion and no overflow. A real subsequent
  401 response permits returning to the ordinary UI. No mutation or page exception
  occurred. The API auth response is a fixture, not a native installed update.
- The first browser harness attempt stopped before its fault because a CDP
  expression lacked an async wrapper; it is not counted as acceptance. The
  corrected run passed. Screenshots were inspected together.

Normal-address independent authenticated **live** observations, fresh-browser
recovery, the native update/interrupted-restore browser matrix and complete P0.2
acceptance remain open. DNS native evidence and this browser evidence cover
separate boundaries and must not be combined into a full resilience claim.

## Three states (alpha.166, 12 December 2026)

D-025 invariant 2 (truthful state) / P0.2; no schema, cache format or worker
change. An owner met this page after an update that had run and been verified:
it said the connection was unavailable, gave SSH commands and stayed until he
pressed "Open panel", although the panel answered. The page (`web/src/offline/`)
now shows one state at a time, counted from the moment it appeared or was shown
again (the tab shown again, or the kept page shown again by Back):

| State | When | What it shows | Asks every |
| --- | --- | --- | --- |
| Waiting | the first two minutes | "The panel is restarting" when this browser's update record carries a start (`created_at`) less than 30 minutes ago and not in the future, otherwise "Waiting for the panel"; what usually happens and that the page goes back by itself; a moving sign; no command, no button | 3 s |
| Unavailable | no answer after two minutes | the earlier page: the help, the saved operation reference, the read-only owner commands, "Check connection" | 15 s |
| Answering | an answer while the automatic return is used up or cannot be counted | "The panel is answering again", one sentence and "Open panel" | 15 s |

The check's rule is unchanged and now lives in `web/src/lib/panelAnswer.ts`
(availability `starting`/`ready`, or a 401 with one of the four sign-in codes),
sent without credentials. An answer in any state goes back to the panel as the
button does: the panel's start page from the page's own address, otherwise the
failed address again. The return is counted in the tab's session storage, read
back only as numbers: at most two within two minutes; a third answer within
that time, or storage that cannot be written, shows the "answering" state
instead. The marker's wording says what usually happens during an update and
never what happened. The page asks on its timer whether its tab is shown or not
(the browser slows a hidden tab's timers by itself) and an answer takes even a
hidden tab back. When the tab is shown again the two minutes start again and the
page asks at once, so a person who returns sees the wait first and sees the help
only if the panel has not answered for two minutes while they were looking. The Content-Security-Policy set by the worker is unchanged;
the moving sign is a style-sheet animation.

The application's own reload after a part failed to load (`vite:preloadError`)
now waits for the same answer before it reloads (`reloadWhenPanelAnswers`),
since such a part can fail while the panel restarts for an update. The reload
after a verified update already follows the panel's own `succeeded` answer.

Evidence: `web/tests/recovery-page-returns.test.mjs` runs the real page module
against a document built from `recovery-offline.html` on a controlled clock;
`web/tests/access-hold-runtime.test.mjs` holds the waiting reload; the worker's
tests are unchanged; `web/scripts/test-recovery-browser.mjs` checks the wait,
the help after two minutes and the return without a click in real Chrome. Open:
the check on real systems (an update on Debian 13 and Ubuntu 24.04 with the
browser left on the update screen, with a reload during the restart, and with
the panel held stopped for three minutes).
