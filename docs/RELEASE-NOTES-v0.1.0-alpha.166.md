# v0.1.0-alpha.166

[Türkçe](RELEASE-NOTES-v0.1.0-alpha.166.tr.md)

> **Published** on 2026-12-12 (UTC): release commit `98363c049`, GitHub pre-release at 13:52:00Z, download portal at about 13:55Z (public check 27/27).

**A small release with one correction.** When the panel does not answer for a
moment, for example while it restarts during an update, the page the browser
keeps for a lost connection now waits and goes back to the panel by itself as
soon as the panel answers. It no longer starts with "The panel connection is
unavailable" and SSH commands, and it no longer waits for a click once the
panel answers. The panel's database layout does not change (it stays schema
82). **Only the owner updates installed panels, from the panel's own update
screen.**

## Updating from alpha.165

1. Update from the panel's own update screen, as before.
2. **The panel's database layout does not change** (it stays schema 82). An
   update that fails before the new panel has started returns to alpha.165
   by itself. A completed update is not taken back; see "Going back to
   alpha.165" below.
3. Nobody is signed out. No site, web server, PHP service, database, mail
   service, DNS service, firewall, VPN or program is restarted by the
   update: each keeps its running process.
4. **The new page reaches a browser when it opens the panel of this release.**
   During this update itself, a browser still holds the earlier page: see
   "Before updating".

## What this release gives

### The page for a lost connection goes back to the panel by itself

**What a person saw:** an update ran without an error and was verified. The
browser then showed the page it keeps for a lost connection: "The panel
connection is unavailable", a part headed "If the connection does not
return" with SSH commands, and under the buttons a small line, "The panel is
responding. Open it…". The page stayed like that until "Open panel" was
pressed. Nothing was wrong, and the page had sent the person to a terminal
for nothing. The person asked why such a page exists at all.

**What a person sees now:** the page shows one of three things at a time.

- **For its first two minutes, a wait.** "The panel is restarting" when this
  browser started an update less than 30 minutes ago, otherwise "Waiting for
  the panel", with one
  sentence: during an update the panel restarts and this usually takes less
  than a minute (or: the panel did not answer just now); the page goes back
  to the panel by itself; nothing needs to be done. A sign on the screen
  moves while it waits. There is no command and no button. The page asks the
  panel every 3 seconds.
- **As soon as the panel answers, the panel.** The page goes back by itself:
  to the address that failed, or to the panel's start page. It does so at
  most twice within two minutes in a browser tab; if the panel answers a
  third time within that time, the page shows "The panel is answering
  again", one sentence and the "Open panel" button, and nothing else.
- **After two minutes without an answer, the help.** The page shows what it
  showed before: that it cannot see the server's state, the saved reference
  of the update, and the commands with which the server's administrator can
  read the recovery's state over SSH. It asks every 15 seconds and still goes
  back by itself when the panel answers.
- **In a tab left in the background, the same.** The page keeps asking while
  its tab is not shown (the browser may ask less often then) and goes back
  to the panel by itself when it answers. When a person comes back to the
  tab, the two minutes start again: they see the wait, and the page asks at
  once.

The page proves only that the panel answers. It never says whether an update
succeeded or failed, and it never starts anything on the server. What counts
as the panel's answer is unchanged.

**The panel's own reload waits for the panel too.** When a part of the panel
cannot be loaded, most likely because the panel was updated while the page
was open, the page reloads itself after a short notice. That reload now
waits until the panel answers, so it does not land on the page above while
the panel restarts. The reload after a finished update already followed the
panel's own answer and does not change.

## Before updating: what the server's owner should know

**Nothing has to be done before this update.**

During this update a browser still holds the earlier page. If it appears,
the small line under its buttons says when the panel answers again; "Open
panel" then goes back to the panel. No command is needed.

## What to expect after updating

- **Nobody is signed out.** The update restarts the panel and its helper on
  the server, as every update does.
- **No site, web server, PHP service, database, mail, DNS, FTP or SSH
  service, firewall, VPN or program is restarted by the update:** each keeps
  its running process.
- **The browser keeps the new page** the first time it opens the panel after
  the update. From then on, a moment without an answer shows the wait above.
- **What a visitor of a hosted site notices:** nothing, during the update or
  after it.

## What this release does not change

- **Hosted workloads, DNS, mail, databases, scheduled jobs and certificate
  renewal run without the panel, as before.**
- **What the browser keeps** does not change: only the page's own public
  files, never the panel's answers, a sign-in or an update's state. The
  page's security rules stay as they were.
- **No right changes.**
- **The points of the alpha.165 notes under "What this release does not
  change" stay as they were.**

## Going back to alpha.165

- **An update that fails returns to alpha.165 by itself**, before the new
  panel has started.
- **A completed update is not taken back.** The panel offers no way back,
  and the release's `rollback.sh` refuses a completed update.
- **If alpha.165 ran again,** a browser would keep alpha.165's page again
  the next time it opens the panel.

## Known limits

- **The update to this release** still meets the earlier page in a browser
  that holds it (see "Before updating").
- **"The panel is restarting"** is shown for 30 minutes after this browser
  started an update, also when the panel stopped answering for another
  reason in that time; after two minutes the page shows the help as before.
- **A browser that does not let the page keep anything for the tab** shows
  "The panel is answering again" and "Open panel" when the panel answers,
  instead of going back by itself: without that the page could not count its
  returns.
- **A browser that has not opened the panel since it was cleared**, a new
  browser, or an address the browser does not trust has no saved page at
  all; it shows its own error page, as before.
- **The panel signs an administrator out after 60 minutes without a click or
  a key press.** The time is a setting ("Panel access", "Sign out after this
  long without use"). Watching a long operation, such as an update, does not
  count as use, and nothing warns before the sign-out happens.
- **Arch Linux is experimental:** this release was not tried on it.
- **The known limits of alpha.165 stay as they were**
  ([alpha.165 release notes](RELEASE-NOTES-v0.1.0-alpha.165.md)).

## Checked in the lab

The final build was checked on 12 December 2026 on two lab servers: Debian
13 and Ubuntu 24.04. Both ran alpha.165 and were updated from the panel's
update screen with the browser left on that screen: first to this
release's final build, then once more to a second copy of the same build,
so that the browser already held the new page.

- **The updates:** nobody was signed out, and every service kept its
  running process (the mail service re-read its configuration once). Both
  times the person stayed on the panel's update screen and saw the update's
  result without a click; the second time that was about 17 seconds after
  the panel answered again. The earlier page did not appear during the
  first update. A second tab left in the background moved to the new
  version by itself.
- **The panel stopped on purpose and the page reloaded:** the browser
  showed "The panel is restarting" where it had started an update in the
  last 30 minutes and "Waiting for the panel" where it had not, in English
  and in Turkish, with its moving sign, no command and no button. The page
  asked the panel every 3 seconds and went back to the panel by itself
  within 6 seconds of the panel's start, the person still signed in.
- **Two minutes without an answer:** the help appeared after two minutes.
  The page then asked every 15 to 17 seconds and still went back by itself
  when the panel started.
- **A tab left in the background** kept asking and went back by itself. A
  tab that had reached the help in the background and was brought to the
  front while the panel was still stopped showed the wait again and asked at
  once (Ubuntu).
- **After each return** the panel showed its own "The panel is starting"
  screen for 10 to 32 seconds and then the page, without a click.
- **What the page asks:** its only request was the panel's own check of
  whether it answers. Each page went back once.

Not checked: the earlier page during the update to this release (it did
not appear), a third return within two minutes, a browser that lets the
page keep nothing for the tab, an update that fails, Arch Linux.

## Evidence

No schema change: schema stays 82 (no migration, no new table, no new
setting row). No change to the panel's or its helper's programs: the change
is in the panel's web pages only. The browser's saved page keeps its format;
the browser replaces it with this release's page the first time it opens
the panel. Release sequence 165 → 166. The risk summary's digest does not
change.

Tests:

- The page's three states by time and by the update's record, the return by
  itself in each state and in a tab that is not shown, the wait that starts
  again when the tab is shown again, the 30 minutes of the restart's
  heading, its limit of two returns in two minutes, the single
  "answering again" state, no command and no button in the wait, the rule of
  what counts as the panel's answer, and the words in English and Turkish key
  for key: `web/tests/recovery-page-returns.test.mjs`.
- The panel's own reload that waits for the panel:
  `web/tests/access-hold-runtime.test.mjs` ("a part that fails to load after
  an update says so before the page reloads, and the reload waits for the
  panel to answer").
- The browser worker's tests (`web/tests/recovery-worker.test.mjs`) are
  unchanged and pass.
