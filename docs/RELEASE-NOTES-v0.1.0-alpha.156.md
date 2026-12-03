# v0.1.0-alpha.156

[Türkçe](RELEASE-NOTES-v0.1.0-alpha.156.tr.md)

> **Published** on 2026-12-03 (UTC): release commit `f8cd228ce`, GitHub pre-release at 00:26:43Z, download portal at about 00:30Z (public check 27/27).

**A security release: the database tools' own local web server answers only
the panel.** Until now a hosted site's program, a PHP site, a scheduled task
or any other account on the server could ask the tools' local web server
directly and reach phpMyAdmin's and phpPgAdmin's sign-in pages, with no panel
sign-in, licence, suspension or limit in front. Now every such request is
refused before any program of the tools runs. The tools open through the
panel as before. Nothing else is added. The panel's database layout does not
change. **Only the owner updates installed panels, from the panel's own
update screen.**

## Updating from alpha.155

1. Update from the panel's own update screen, as before.
2. **The panel's database layout does not change** (it stays schema 81).
   An update that fails before the new panel has started returns to
   alpha.155 by itself. A completed update is not taken back; see "Going
   back to alpha.155" below.
3. **Nothing needs to be done before the update.** Nobody is signed out. The
   update itself changes nothing of the tools' web server; the change is
   made a few minutes after the panel's start (see "What to expect after
   updating"), with one graceful reload of the server's web server. A
   database tool window that is open during the update closes, as at every
   update; one press of Open continues.

## What this release gives

- **Other accounts on the server are refused by the tools' local web
  server.** The database tools are served on the server by a web server of
  their own that listens only on the server itself (`127.0.0.1:8306`). It
  now answers only requests that carry a key that only the panel holds. A
  hosted site's program, a PHP site, a scheduled task or any other account
  on the server that asks it gets a short refusal, before any static file,
  PHP check or program of the tools is reached.
- **The tools open through the panel as before:** Databases, Open; nothing
  changes in how a person signs in to a tool or works in it. The panel
  sends the key only to the server's own web server, never to the browser,
  and that web server does not pass it on to the tools' programs.
- **Larger files and longer work in the tools.** Where the server's owner
  set no such value for the server's web server, the tools' web server now
  takes files up to 8 MB (until now 1 MB) and waits up to 300 seconds for
  the tools' work (until now 60). PHP's own limit for uploaded files, set by
  the PHP version's own settings and often 2 MB, still applies, and
  phpMyAdmin's Import page names it. Where the server's owner set a value of
  their own, it keeps applying. The two values come with the panel's step
  after a start (see "What to expect after updating"); a tools' file
  written where there was none gets them at the panel's next start (see
  "Known limits").
- **The Databases box no longer names a figure.** It said "the tools take
  files up to 1 MB", which was not true where the server's owner had set a
  larger limit. It now says: "Large files: use the panel’s own Import of the
  database on this page. The tools take only smaller files: phpMyAdmin’s
  Import page names its limit, and a larger file is refused with a message
  that says so."
- **A program that is not the server's own web server on the tools'
  address.** If a program other than the server's own web server (nginx)
  listens on the tools' local address, which can happen only while nginx is
  stopped, the panel sends it nothing (no request, no sign-in, no cookie)
  and the tool's window shows: "A program that is not this server's own web
  server (nginx) listens on the tools' local address 127.0.0.1:8306, so the
  panel sent nothing to it: no request, no sign-in, no cookie. The server
  administrator looks at what listens on port 8306 (sudo ss -ltnp 'sport =
  :8306'), stops it and makes sure nginx runs (sudo systemctl start nginx);
  then reload this page."

## Before updating: what the server's owner should know

- **Nothing needs to be done before the update.**
- **From which releases.** A server on alpha.155 updates as before. A
  server on an earlier release updates directly too; what such an update
  does with sign-ins is described in "Before updating" of the
  [alpha.154 release notes](RELEASE-NOTES-v0.1.0-alpha.154.md).
- **What of the earlier notes this release answers.** The point of the
  alpha.153 notes that the tools' local web server answers every account on
  the server, carried by the alpha.154 and alpha.155 notes, is answered once
  the change described below has run on the server. The known limit of the
  alpha.155 notes that the tools take files up to 1 MB unless the server's
  owner set more, and that the Databases page says 1 MB, is replaced by the
  8 MB above and the box's new words.
- **If you changed the tools' web server file yourself**
  (`/etc/nginx/conf.d/celikpanel-dbtools.conf`): a file that is not exactly
  one of CelikPanel's own forms is yours, whatever it holds. CelikPanel does
  not write it, makes no key for it and never puts its key in it, and its
  own check of the tools asks it without a key only. Who on the server
  reaches the tools' local web server is then as your file makes it. The
  tools keep opening through the panel while your file lets the panel in:
  without a key, or with CelikPanel's key where your file still asks for it
  as CelikPanel's own form does (CelikPanel makes no new key while the file
  is yours). Problems now shows a warning for the server's owner,
  "The database tools’ local server file was changed outside CelikPanel",
  with the two ways on: delete the file, then choose each tool's PHP
  version again in its Manage window (CelikPanel then writes its own form,
  which answers only the panel) and press Try again; or keep the file as it
  is. Where your file refuses a request without a key, it refuses that
  check too; what Problems now then shows is under "Known limits".

## What to expect after updating

- **Nobody is signed out,** and the update itself changes nothing of the
  tools' web server: no file of it is written and nothing is reloaded by
  the update.
- **When the change is made.** Once per server, by the panel's own step
  after a start: about three minutes after the panel has started, when the
  server is quiet, never during an update; while the server is busy it
  tries again every five minutes for about an hour, and otherwise at the
  panel's next start. Where Problems now shows a line for the tools' local
  server, the administrator can run the step at once with that line's Try
  again. Until it has run, the tools' local web server answers as in
  alpha.155.
- **What it does.** It writes the key file and then the tools' file in the
  form that asks for the key, checks nginx's configuration (`nginx -t`) and
  reloads nginx gracefully, once per write; then each tool that answered
  before must answer with the key, or the previous file is put back. A file
  that is already in that form and loaded by nginx is not written again,
  and nothing is reloaded at later starts. A server where neither tool is
  installed gets only the key file; nothing is reloaded there. A tool
  installed later is written in the form that asks for the key at once.
  Where the tools' file was missing at that moment (a server that then had
  no tool, or a file that was deleted), the form written by installing a
  tool, or by choosing a tool's PHP version in its Manage window, does not
  yet have the larger-file and longer-wait values: the panel's step adds
  them at the panel's next start, with one more graceful reload of nginx.
- **What a visitor of a hosted site notices: nothing in ordinary use.** A
  graceful reload is nginx's own: nginx starts new worker processes with
  the new configuration and lets the old ones finish the requests they are
  serving before they exit, so no connection is refused and no request is
  cut. Idle connections kept open by browsers are closed and the browser
  opens a new one by itself. A long-lived connection, such as a WebSocket,
  stays with an old worker until it ends; only where the server's owner set
  nginx's `worker_shutdown_timeout` is it closed after that time. No
  program, PHP pool, database or scheduled task is restarted; PHP-FPM is
  not touched. Installing or removing a tool, or moving it to another PHP
  version, reloads nginx once, as before.
- **At the moment of the change** a form sent in an open tool window (a
  query, an import, a sign-in) may once get the panel's own page: "The
  tools' own web server on this server and the panel do not agree yet on
  the key that lets only the panel in, so the tool could not open and
  nothing was sent to it. If CelikPanel changed that server in the last few
  minutes, reload this page; if this stays, the server administrator opens
  Problems now in the panel, which says what to do." Reloading the page, or
  sending the form again, continues. A page the person opens is sent again
  by the panel with the key and shows normally.
- **The two files.** The key: `/etc/celikpanel/dbtools-upstream.key`, mode
  0640, owner root, group `celikpanel` (root and the panel read it; no site
  account does). The tools' web server file:
  `/etc/nginx/conf.d/celikpanel-dbtools.conf`, mode 0600, owner root, also
  where it was readable by every account before. A new key is made
  whenever a form that does not ask for the key becomes the form that does.
- **What Problems now can show for this,** each line with Try again:
  - "The database tools’ local server file was changed outside
    CelikPanel": the server's owner chooses one of the two ways described
    above.
  - "The database tools’ key file cannot be used": the key file is not as
    CelikPanel writes it (another mode, owner or group, empty, not a key),
    so CelikPanel writes nothing with it; the line says what that means for
    the tools now. The server's owner deletes that file and presses Try
    again; CelikPanel makes a new key.
  - "CelikPanel could not write the database tools’ key file": the disk is
    full or `/etc/celikpanel` is read-only; the line gives the system's
    words. The server's owner frees space or makes that folder writable,
    then presses Try again.
  - "nginx refuses its configuration, so the database tools’ server was not
    changed": a file outside the tools' file holds nginx back; nginx's first
    line is quoted. The server's owner fixes that file, then presses Try
    again.
  - "The database tools’ local server does not answer only the panel yet":
    the change did not complete (its line says what was found), the key
    file is missing, the file asks for another key than the key file holds,
    or the file is readable by other accounts. The administrator presses
    Try again: CelikPanel writes the file again where it must change, or
    reloads nginx once where nginx has not loaded it yet; if the line stays,
    the server administrator checks nginx with `sudo nginx -t`.
  The panel's activity record says when the tools' local server was set to
  answer only the panel, or why it could not be.

## What this release does not protect against

- **The tools' programs through their own sockets.** The tools' PHP
  processes take requests on sockets that belong to the web server's
  account. A program running as that account can talk to them directly,
  past the web server and its key check. The panel's step turns the
  distribution's own PHP pool of that account off where nothing uses it;
  where it stays on because something uses it, PHP running in it can do
  this.
- **Root, and the web server's account,** can read the key: root reads its
  file, and a program of the web server's account could read it from a web
  server process's memory where the system allows that, as it could read
  the certificate keys those processes hold. No site account reads either
  file, and the key never appears in a log, a Problems line, an answer or a
  page.
- **While nginx is stopped,** another account can listen on the tools'
  local address in its place. It receives nothing from the panel or its
  helper: the panel checks, immediately before every new connection, that
  what listens there is the server's own web server, and sends nothing
  otherwise. What remains is the moment between that check and the
  connection, in which nginx would have to stop and the other program take
  the address.
- **When the form that asks for the key is taken back** (by the panel's
  step putting the earlier file back, or by the server's owner replacing
  the file), the panel's requests sent before the earlier file's first
  answer came back, usually one, still carry the key to the tools' programs.
  After the step's own put-back that key has just been replaced and opens
  nothing; after the owner's replacement it is the key file's key, which
  then guards nothing, until the next change makes a new one.
- **An owner's own tools' file that answers with CelikPanel's refusal
  text** is sent the key by the panel. CelikPanel does not check what such
  a file does with it.
- **The points of the alpha.155 notes under "What this release does not
  protect against" stay as they were:** a script on a tool's own page can
  keep its own person's panel sign-in alive while that window is open; a
  website or service on the panel's own host name can do the same with both
  cookies from the person's own network address; a tool page that gets no
  activity script counts less; and the points of the alpha.154 notes (a
  website or service on the panel's own host name can sign the person out,
  make the next request refused, reach an open database tool of the person
  from the person's own network address, and use the cookie alone for the
  hour after a direct update from a release before alpha.152; a script on
  the panel's own pages can act as the person) and of the alpha.153 notes
  (a fault in a tool's own pages, a page at another address of the same
  site, a browser that sends no fetch metadata headers)
  ([alpha.155 release notes](RELEASE-NOTES-v0.1.0-alpha.155.md)). The
  alpha.153 point about the tools' local web server is answered by this
  release, apart from what is said above.

  That host name should serve the panel alone.

## Going back to alpha.155

- **An update that fails returns to alpha.155 by itself** before this
  release's change has run, and leaves nothing of it behind.
- **A completed update is not taken back.** The panel offers no way back,
  and the release's `rollback.sh` refuses a completed update.
- **Do not bring alpha.155 back by hand.** Before this release's change has
  run on the server, nothing differs. After it, alpha.155 does not know the
  key: its tools answer it with a short refusal and do not open, and it
  reads the tools' file as changed outside CelikPanel, so it refuses
  installing, removing or moving a tool with: "/etc/nginx/conf.d/celikpanel-dbtools.conf
  was changed outside CelikPanel, so CelikPanel does not overwrite it; move
  your changes to another file in /etc/nginx/conf.d (or delete this one to
  let CelikPanel write it again), then try again". Its own check says that
  the tools do not answer, and at each of its starts it reloads nginx
  gracefully once per tool while it tries them. **The one action:** delete
  `/etc/nginx/conf.d/celikpanel-dbtools.conf`, then choose each tool's PHP
  version again in its Manage window; alpha.155 then writes its own form
  and the tools open. The key file left behind is harmless; this release,
  installed again, makes a new key at its next start.
- **If CelikPanel is removed,** the tools' file left behind needs nothing of
  CelikPanel's: nginx starts and the tools' local address answers every
  request with the refusal.

## Known limits

- **Until the panel's step has run after a start,** the tools' local web
  server answers every account on the server, as in alpha.155, and takes
  files up to 1 MB unless the server's owner set more. If the server stays
  busy for about an hour after a start, the step waits for the next start,
  or for Try again where Problems now shows a line for the tools' local
  server.
- **While nginx is stopped, another account can take the tools' local
  port,** and nginx then cannot start until that program is stopped, and
  on a server with webmail perhaps not even then (see the next item). The
  panel's page for a program that is not the server's own web server, and
  its check of the tools under Components, name the port.
- **nginx may not start again after a start that failed.** Seen once in
  the lab, on a server with webmail: a start of nginx failed because
  another program listened on the tools' address 127.0.0.1:8306, and it
  left behind the file `/run/celikpanel-webmail.sock`, the socket of
  webmail's local server, which only
  `/etc/nginx/conf.d/celikpanel-webmail.conf` names. Every later start then
  failed with a line that names it ("bind() to
  unix:/run/celikpanel-webmail.sock failed (98: Address already in use)"),
  and the server's sites stayed without an answer. The way on, once the
  other program is stopped and while nginx is not running:
  `sudo rm /run/celikpanel-webmail.sock`, then `sudo systemctl start nginx`.
  This is not new in this release. It concerns the panel's page for a
  program that is not the server's own web server too: its "make sure
  nginx runs" may need this step first.
- **The first form after the change** may get the panel's "do not agree
  yet" page once; reloading the page sends it again.
- **Try again right after it reloaded nginx** may say once that the tools'
  local server "still answers a request without the key after nginx was
  reloaded once" and ask to check which configuration nginx runs: it asks
  once, immediately after the graceful reload. Seen once in the lab, where
  a request a second later was already refused. The way on: press Try
  again once more; in the lab that showed the true state and reloaded
  nothing, and nothing else was needed.
- **PHP's own limit for uploaded files** is not changed: a file above it
  and below 8 MB is refused by phpMyAdmin with its own words, and a file
  above 8 MB gets the panel's own page that names the panel's own Import.
- **A tools' file written where there was none** (a tool installed on a
  server that then had no tool, or a tool's PHP version chosen after the
  file was deleted) asks for the key at once, but until the panel's step
  runs at the panel's next start it takes files only up to 1 MB and waits
  only 60 seconds, unless the server's owner set more. Meanwhile a file
  above 1 MB sent in a tool gets the panel's own page that names the
  panel's own Import, even where phpMyAdmin's Import page names a larger
  limit, and work in a tool that takes longer than a minute ends with the
  web server's own time-out page. The panel's own Import takes large files
  meanwhile. The server's owner can bring the step sooner by restarting the
  panel on the server (`sudo systemctl restart celikpanel-panel`): about
  three minutes later, when the server is quiet, the step adds the two
  values with one graceful reload of nginx; an open tool window then asks
  for one press of Open.
- **An owner's own tools' file** is not made to answer only the panel; the
  Problems now warning stays until the file is gone or is CelikPanel's own
  form again.
- **Your own tools' file that still asks for CelikPanel's key** (for
  example CelikPanel's form with a comment line added): the tools open
  through the panel, but after each start of the panel Problems now shows
  "phpMyAdmin does not answer" and "phpPgAdmin does not answer", and nginx
  is reloaded gracefully once per tool (in the lab no visitor's answer was
  lost). Why: CelikPanel's own check asks the tools without a key, as said
  under "If you changed the tools' web server file yourself", and your
  file refuses it. The two lines stay while the file stays: the hourly
  check asks the same way, and Try again on the warning does not ask the
  tools. They go when the file is CelikPanel's own form again: the check
  that follows choosing a tool's PHP version then finds both tools
  answering. The ways on: the first of the two ways given there (delete
  the file, choose each tool's PHP version again), or keep your
  file and know that those two lines are not true for it; they come back
  at each start of the panel.
- **Your own tools' file that asks for a key other than CelikPanel's:**
  the tools do not open, and the tool window's page sends the
  administrator to Problems now. There nothing about it appears until
  CelikPanel's next check. After Try again on a line for the tools' local
  server only the warning appears, which says that the file was changed
  outside CelikPanel, not that the tools do not open; after the hourly
  check or a start of the panel, "phpMyAdmin does not answer" and
  "phpPgAdmin does not answer" come with it, and here they are true (at a
  start nginx is again reloaded once per tool). Why: the panel sends only
  the key in the key file, and CelikPanel does not look into what an
  owner's file asks for. The way on is the same as in the item above.
- **Someone who only reads** in a tool's window for longer than the idle
  setting, touching nothing, is signed out, as on the panel's own pages.
- **A browser that sends no fetch metadata** is signed out after the idle
  setting even while someone works in a tool in it.
- **A tool page that gets no activity script** ends with the idle setting
  even while someone works in it.
- **The cause of a closed window** is kept for 24 hours (at most 2000 on a
  server) and told only at the network address the window was opened from;
  later, or from another address, a closed window says that its sign-in is
  not known.
- **One tool at a time in a browser:** opening the other tool closes the
  first tool's window.
- **The first minutes after a start:** the panel's step for port 1924
  first runs about three minutes after its start and, while the server is
  busy, tries again every five minutes for about an hour. If the server
  stays busy that long, the step waits for the panel's next start, and a
  customer's or reseller's Databases page names again the two causes its
  check cannot tell apart: a firewall in front of the server, or the
  certificate.
- **Where the server's owner closed port 1924 again,** a customer's or
  reseller's Databases page says for the first minutes after a panel start
  that the tools become reachable by themselves, although the panel does not
  let that port in a second time. After the panel's step has run the page
  says that the server's administrator lets the port in from Problems now.
- **The words for an idle end are often not seen.** The first request that
  meets the end is told so, and the window's sign-in is removed with it;
  the click that follows then reads the general page that says the tools
  open from the panel. Opening the tool again from Databases continues.
- **A site whose PHP runs in a PHP service of its own** exists only on a
  server that ran a newer CelikPanel release that set the service up and was
  then taken back to this one. On this release such a site keeps serving and
  is shown, but its PHP cannot be changed, as described in the
  [alpha.155 release notes](RELEASE-NOTES-v0.1.0-alpha.155.md), with the
  same way out and the same two shortcomings once the service is gone.
- **The security emergency** on a PHP version also stops the sites' own PHP
  services of that version, but does not lock them: they start again if
  the server restarts while the emergency lasts, and the emergency's result
  says so.
- **An unfinished move of a site's PHP by a newer release** is kept as it
  is: this release neither finishes nor undoes it, and until it is finished
  no other site is moved into its limits. The site's card and Problems now
  say so.
- The open list of alpha.155 stays open where this release does not close
  it ([alpha.155 release notes](RELEASE-NOTES-v0.1.0-alpha.155.md)). Its
  limit that the tools take files up to 1 MB and that the Databases page
  says 1 MB is replaced as described above.

## Checked in the lab

Lab check finished: two runs on the pair of test servers, a Debian 13
server and an Ubuntu 24.04 server, on 2 December 2026, between about 18:15
and 19:50 UTC and between about 21:05 and 22:30 UTC. The first run updated
both servers from alpha.155 to this release; the second updated them from
the first run's build of this release to a later build of it, and then
once more between two builds of the same program. An administrator, a
reseller and a customer were signed in on each server, and every update
was made through the panel's own update page. The figures below are as
measured; what the lab met is in "Known limits".

- **The update** brought the panel back 68 to 84 seconds after the press,
  in all three updates on both servers, and each page said by itself that
  it had finished. No update signed anybody out: the reseller's and the
  customer's open tabs went on (two tabs not used for an hour ended later
  by the panel's 60-minute idle setting, as they should). The web server,
  PHP, the sites' programs, MariaDB and PostgreSQL kept their main
  processes and start times.
- **The change after the update** was made three minutes and one second
  after the panel's start on both servers, with one graceful reload of
  nginx: its main process stayed and its workers were replaced once. A
  reader outside asked a hosted site of each server about every four
  seconds and got all 721 answers of each site, across the update, the
  change and the work with the tools that followed. Problems now showed no
  line for the tools. The key file was 0640, owner root, group
  `celikpanel`; the tools' file became 0600, owner root (it was 0644).
- **Every other account is refused.** As a site's own account, from a PHP
  site, from a site's scheduled task and from a program running in a
  site's own limits, every request to the tools' local web server, with no
  key or with a made-up one, to phpMyAdmin, phpPgAdmin, a static file of a
  tool or CelikPanel's PHP check, got the short refusal. A site's account
  could read neither the key file nor the tools' file, and nginx refused
  to show it its configuration. The key was in no log of the server, in no
  process's arguments or environment, and in none of the 240 answers the
  browser received from the tools; a tool's own PHP did not see it.
- **The tools after the change.** A customer opened phpMyAdmin on both
  servers and phpPgAdmin on Debian 13 from Databases, without signing in to
  the tool a second time, and ran a query in each. A window that was open
  when the key changed showed its next page normally.
- **Files and long work:** a 1.5 MB file was imported in phpMyAdmin (6546
  queries); an import that waited 125 seconds for one query finished
  without a time-out; an export that took two minutes was downloaded. A
  5 MB file got phpMyAdmin's own words about PHP's limit; a 20 MB file got
  the panel's own page, in English and Turkish, and nothing was imported.
  With `client_max_body_size 100m` set by the owner for the whole web
  server, the tools' file left out its own 8 MB line, and a 20 MB file
  reached phpMyAdmin, which answered with its own words.
- **Later changes to the tools:** the only tool of the Ubuntu server,
  removed and installed again, was written asking for a new key at once;
  until CelikPanel's step for the tools' server ran again and added the
  larger-file values, a 1.5 MB file got the panel's own page (see "Known
  limits"); afterwards it was imported. Choosing a tool's PHP version again
  wrote and reloaded nothing. After a restart of each server nothing was
  written or reloaded, and the tools opened.
- **Updating a server where the change had already run** (twice on both
  servers) wrote nothing of the tools' setup and reloaded nothing, neither
  during the update nor at the panel's step after it: the files kept their
  times, the key stayed the same and nginx's processes stayed. The outside
  reader got all 113 answers of each site across the first of these
  updates. Problems now showed no line for the tools.
- **The tools' file changed by the server's owner** (Debian 13):
  - one comment line added: Problems now showed the warning quoted above,
    nothing was written or reloaded, a site's account was still refused,
    and the tools opened through the panel;
  - the key check taken out of the file: a site's account reached
    phpMyAdmin's page, as the file makes it, and the tools opened through
    the panel without a key;
  - another key in the file: the tools did not open, the window showed the
    panel's "do not agree yet" page and nothing was sent to the tool (see
    "Known limits").

  Deleting the file, choosing each tool's PHP version again and pressing
  Try again gave CelikPanel's own form with a new key in about a minute,
  and the warning went from the panel's open home page without a reload.
  One character of the key changed in CelikPanel's own form, with nothing
  else changed, gave the "do not agree yet" page; Try again put
  CelikPanel's form back.
- **The key file:** made readable by others (mode 0644), it gave "The
  database tools’ key file cannot be used" and nothing was written;
  deleted, then Try again: a new key, one graceful reload, and the tools
  opened without a restart of the panel. With `/etc/celikpanel` read-only,
  the line was "CelikPanel could not write the database tools’ key file"
  and nothing was reloaded; made writable again, then Try again: the change
  was made.
- **nginx refusing its configuration because of another file** (a broken
  line in a file of the owner's): Try again gave "nginx refuses its
  configuration, so the database tools’ server was not changed" with
  nginx's first line, and nothing was written or reloaded; with that file
  removed, Try again found the tools' local server answering only the
  panel, and the line went.
- **Another program on the tools' address** while nginx was stopped: the
  tool's window showed the panel's page quoted above, in English and
  Turkish, and the program received nothing (its log stayed empty). nginx
  could not start while it listened and, after it was stopped, not until a
  file left by the failed start was removed (see "Known limits"); the
  server's sites did not answer while nginx was not running.
- **A restart of the panel with the owner's comment line in the tools'
  file:** about three and a half minutes after the start nginx was
  reloaded gracefully twice, its main process stayed, the outside reader
  lost no answer, and the tools opened; Problems now then showed two lines
  that are not true for that file (see "Known limits").
- **CelikPanel's current file not yet loaded by nginx:** Try again reloaded
  nginx once, after which a site's account was refused again; what its
  first answer said is under "Known limits".
- **An update made to fail** (Ubuntu 24.04, from alpha.155): the server
  returned to alpha.155 by itself, nothing of this release's change was
  left (no key file, the tools' file untouched), and the update page said
  so.
- **Not checked in the lab:** going back to alpha.155 by hand (these notes
  give no way for it); the hourly check while an owner's own tools' file
  is in place (its lines were not waited for); the line "The database
  tools’ local server does not answer only the panel yet" in Problems now
  (its state lasted a few seconds); moving a tool to another PHP version
  (each server had one PHP-FPM version); the words of the tools' check
  under Components (none were shown in any state).

## Evidence

No schema change: no file under `internal/db/migrations/` changes; the
layout stays 81. No new settings row. On the server, the key file is new
and the tools' web server file takes its new form; neither is written by
the update. The page's first-load path is unchanged: 357.78 KiB of its
361 KiB ceiling, 111.03 of its 112 KiB ceiling compressed. One new screen
part, `dbtoolsServer` (the Problems now lines above), with a budget of
8 KiB (3 KiB compressed); it measures 4.66 KiB (1.31 KiB compressed) in
English and 5.20 KiB (1.51 KiB compressed) in Turkish.

Tests by part:

- The key and the tools' file in its new form:
  `TestDBToolsKeyedFormShape`, `TestDBToolsKeyedFileIsRootOnlyOverAnEarlierFile`,
  `TestWriteForceModeOverAnExistingFile`, `TestDBToolsFirstInstallIsKeyed`,
  `TestDBToolsNextFormKeepsTheFilesForm`,
  `TestDBToolsLimitsOnlyWhereTheOwnerSetNone`,
  `TestDBToolsLimitsTrustOnlyWhatIsOnDisk`; the helper's own check of the
  tools: `TestDBToolsProbeSendsTheServedKey`,
  `TestDBToolsProbeSendsNoKeyToAnOwnersFile`,
  `TestDBToolsProbeFollowsNoRedirect`,
  `TestDBToolsServerRefusesKeylessAsksThroughTheCheckedDial`.
- The step after a start and Try again:
  `TestDBToolsServerStepKeysCelikPanelsForm`,
  `TestDBToolsServerStepCurrentMeansLoaded`,
  `TestDBToolsServerStepKeyLivesOnlyWithItsKeyedForm`,
  `TestDBToolsServerStepOwnersFileHasOneState`,
  `TestDBToolsServerStepRefusalsPutBack`,
  `TestDBToolsServerStepRealWriterWritesOnce`,
  `TestDBToolsServerReadChangesNothing`, `TestDBToolsOwnerKeyedStateIsGone`,
  `TestDBToolsServerProblemLines`, `TestDBToolsServerStateMerges`; the web
  tests of the Problems now lines in English and Turkish.
- The panel's side: `TestDBToolsDoorSendsNoKeyToAServerThatDoesNotAsk`,
  `TestDBToolsDoorLearnsTheKeyAndAReplacedOne`,
  `TestDBToolsDoorStopsTheKeyWithoutTheMark`,
  `TestDBToolsDoorReadsTheKeyFileAgainAfterAReKeying`,
  `TestDBToolsDoorNeverSendsTheKeyForTheMarkAlone`,
  `TestDBToolsDoorRefusalIsItsOwnPage`,
  `TestDBToolsDoorNeverForwardsABrowsersKeyHeader`,
  `TestDBToolsDoorStripsTheMarkOutward`.
- Only the server's own web server: `TestListenersWhereALoopbackConnectionLands`,
  `TestDBToolsDoorForwardsOnlyToTheServersOwnNginx`,
  `TestDBToolsDoorChecksTheListenerBeforeEveryNewConnection`,
  `TestDBToolsDoorListenerCheckKeepsNoAnswer`,
  `TestDBToolsDoorKeepsConnectionsForParallelRequests`.
- Every order of events: `TestDBToolsOrderTheEarlierReleaseAfterTheStep`,
  `TestDBToolsOrderTheLeftoverFileNeedsNothingOfCelikPanels`,
  `TestDBToolsOrderToolsChangedAfterTheStep`.
