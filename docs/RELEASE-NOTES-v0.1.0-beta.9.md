# v0.1.0-beta.9

[Türkçe](RELEASE-NOTES-v0.1.0-beta.9.tr.md)

> **Published** on 2026-12-24 (UTC): release commit `b60e7f5f5`, GitHub pre-release at 14:09:48Z, download portal at about 14:13Z (public check 27/27).

**The panel now also speaks Spanish and German:** its screens, its guide and
the letters it writes about an account. You choose the language in a small
menu. The window that covers the page during an update now stays until the
update has ended. The panel's database layout changes (schema 89 to 90).
**Only the owner updates installed panels, from the panel's own update
screen.**

## Installed like beta.8

- **This version is installed on a newly installed server** with the
  installation command, or by the owner from the update screen of a server
  that runs beta.8.
- **A server set up by a version before alpha.169 is still not updated to
  this one** once websites were made on it; the update is refused before
  anything starts, as with beta.8.

## What this release gives

### The panel in Spanish and German

- **Four languages:** Turkish, English, Spanish and German. The screens, the
  first setup, the help and the user guide inside the panel are in all four,
  and dates, numbers and sorting follow the language.
- **A small language menu** stands in the header, on the sign-in page and in
  the first setup, with each language in its own name. On a phone it is in your
  personal menu. It takes the place of the switch between Turkish and English.
- **On a first visit** the panel opens in your browser's language, and in
  English when the panel does not speak it. A browser you have used before
  keeps the language it had until you choose another one.
- **If you keep Turkish or English,** nothing changes on the screens except
  this menu and the corrected sentences below.

### Letters in one language

- **The letters and notices about your account** now come in your language
  alone, for example about limits, outgoing mail, security, malware or, for
  administrators, monitoring alerts.
- **Your language is the one you choose in the menu.** The first time you are
  signed in with this version, the panel keeps the language of your screen.
  After that only a choice in the menu changes it. Signing in from a browser in
  another language does not.
- **For an account without a kept language** these letters stay in English and
  Turkish together, as before. So do letters to an extra address, because the
  panel does not know who reads it there.
- **The letter for a forgotten password** comes in the language of the sign-in
  page it was asked for on.

### The welcome page of a new website

- **The page a new, still empty website shows** follows the visitor's browser:
  Turkish, English, Spanish or German, and English for everyone else.
- **Pages that are already there stay as they are.**

### Corrections

- **The window during an update stays until the update has ended,** at most six
  minutes from its start, also when you reload the page. Until now it could go
  away after about two minutes while the panel was still restarting. When the
  server never confirms that the update has begun, the window still goes away
  after two minutes. **This is true for updates you start from beta.9 on:** the
  update to beta.9 itself still shows the old window.
- **English and Turkish sentences that contradicted each other** or named a
  button or page wrongly were corrected, on the screens and in the guide. For
  example, the Turkish button of the mail queue said that it empties the
  queue; it sends the waiting mail and deletes nothing, and now says so.

## What the update does by itself

- **It adds one empty field to each account** for the language of its letters.
  Nobody's language is guessed: it is kept when the person is next signed in.
- **It changes no website, mailbox, DNS record or plan.**

## What this release does not change

- **Hosted workloads, DNS, mail, databases, scheduled jobs and certificate
  renewal run without the panel, as before.**
- **Existing data stays.** Accounts, rights, passwords and sign-in are as they
  were.

## Going back to beta.8

**A completed update is not taken back.** The panel offers no way back, and the
release's `rollback.sh` refuses a completed update before it stops anything. A
server returns to beta.8 only by restoring a snapshot or backup of the whole
server taken before the update.

## Known limits

- **The known limits of the earlier betas remain;** they are listed in the
  notes of [beta.1](RELEASE-NOTES-v0.1.0-beta.1.md#known-limits),
  [beta.3](RELEASE-NOTES-v0.1.0-beta.3.md#known-limits),
  [beta.4](RELEASE-NOTES-v0.1.0-beta.4.md#known-limits),
  [beta.5](RELEASE-NOTES-v0.1.0-beta.5.md#known-limits),
  [beta.6](RELEASE-NOTES-v0.1.0-beta.6.md#known-limits),
  [beta.7](RELEASE-NOTES-v0.1.0-beta.7.md#known-limits) and
  [beta.8](RELEASE-NOTES-v0.1.0-beta.8.md#known-limits).
- **The Spanish and German texts were not read by a native speaker.** Please
  report a wrong or odd word with
  ["Report a bug"](https://github.com/alicelik77/celikpanel-feedback).
- **CelikDBManager speaks only English and Turkish.** Opened from the panel in
  Spanish or German, it is in English.
- **Pages your visitors see** when a website is suspended, under maintenance,
  over its monthly traffic or still being set up are in English and Turkish
  together.
- **The message a mailbox receives when it is 90% full** stays in English and
  Turkish.
- **The command-line tools and the logs** stay in English and Turkish.
- **A few rare messages from the server,** for example about a domain deletion
  that is waiting for something, may still appear in English.
- **Arch Linux is experimental:** this release was not tried on it.

## Checked by tests

The letters and the server's sentences were compared before and after in
English and Turkish: 38,485 generated texts, none different. An automated test
refuses a language that is offered while one of its sentences is missing or was
made from an older English sentence. The new field in the accounts was tried
with automated tests on a filled database. The window during an update was tried
with automated tests and a controlled clock, with a page left in the background
too. The welcome page was looked at in a real browser in English and Turkish.

## Checked on real systems

- Ubuntu 26.04 only; this release was not tried on Debian.
- The update from beta.8 was started on the panel's own update screen; mail,
  websites, webmail and DNS kept answering, and plans, accounts and mailboxes
  were the same afterwards.
- The window of the next update stayed until the end with the tab in the
  background, came back after the page was reloaded, and ended in "updated".
- A customer used the panel in Spanish, a reseller in German and the
  administrator in Turkish; each choice was kept after signing out and in
  another browser.
- Password, limit, stopped mailbox and alert letters were delivered and read in
  Spanish and German; a customer who had never signed in got the limit and
  stopped mailbox letters in English and Turkish.
- The page of a new, empty site appeared in Spanish, German, Turkish or English
  by the visitor's browser; the page of a site made under beta.8 did not change.
- A first setup done in German ended in a working server; after a restart of the
  whole updated server every service came back.
