# v0.1.0-alpha.157

[Türkçe](RELEASE-NOTES-v0.1.0-alpha.157.tr.md)

> **Published** on 2026-12-04 (UTC): release commit `0c491324d`, GitHub pre-release at 12:02:09Z, download portal at about 12:06Z (public check 27/27).

**A security release: every new PHP site runs its PHP in a service of its
own, inside the site's limits.** Until now every PHP site's PHP ran in the
PHP version's shared service, outside the site's memory, processor and
process limits and outside the protection the site's other programs run
in. A PHP site created after this update runs its PHP in a service of its
own, as the site's own account, inside those limits and that protection;
the panel's installers and WordPress tools run for such a site inside the
same limits. PHP sites that exist before the update keep running in the
shared service exactly as before. With it, a site's programs and scheduled
tasks may send mail through an outside mail provider on ports 465 and 587;
port 25 stays closed to them everywhere. Nothing else is added. The panel's
database layout does not change. **Only the owner updates installed
panels, from the panel's own update screen.**

## Updating from alpha.156

1. Update from the panel's own update screen, as before.
2. **The panel's database layout does not change** (it stays schema 81).
   An update that fails before the new panel has started returns to
   alpha.156 by itself. A completed update is not taken back; see "Going
   back to alpha.156" below.
3. **Nothing needs to be done before the update.** Nobody is signed out. No
   existing site's PHP is restarted, reloaded or moved by the update (see
   "What to expect after updating").

## What this release gives

- **A new PHP site's PHP runs in a service of its own.** A domain added
  with the PHP type, a site an import creates and a site whose hosting type
  is changed to PHP get it (a site that had PHP in the shared service
  before keeps it there); nothing is chosen or pressed for it. The service
  runs as the site's own account, inside the site's memory, processor and
  process limits, the same limits as the site's programs and scheduled
  tasks, and inside the site's protection. Its PHP sees no other site's
  files, cannot read another site's PHP settings, cannot connect to another
  site's PHP or to the version's shared PHP service, cannot listen on a
  port and cannot send mail on port 25. The web server reaches the site's
  PHP only at a place on the server that only root changes, after a check
  that what is there is that service's own, so a site's code cannot put
  another site's PHP in its place.
- **What the site's PHP page says.** For such a site: "This site’s PHP runs
  in a PHP service of its own, inside the site’s limits. A change here
  reaches this site alone." An administrator also reads the service's name
  (`celikphp-<number>`) with the commands that show it and its log; a
  customer never sees a service name. When the service does not run, the
  page says so beside the version's Apply: "This site’s own PHP service is
  not running, so its PHP pages answer with an error. Press Apply beside
  its PHP version: CelikPanel starts that service again and checks that it
  answers." The Restarts card says: "Restarting it interrupts this one
  site’s PHP for about a second; no other site is touched."
- **Every change of such a site reaches that site alone:** its PHP
  settings, its pool page, its plan's limits, a full disk, its
  configuration page and its PHP version. Its own service is reloaded
  gracefully, and only when its settings changed; a version change
  restarts it once. The shared PHP service and the other sites are not
  touched.
- **The installers and WordPress tools run inside the same limits.** For
  such a site the application catalogue's installer, the steps after it
  and its removal, and the WordPress tools (the status, the core and plugin
  updates, maintenance mode, a copy to a new site) run as the site's
  account inside the site's limits and protection. A step that reaches the
  site's memory says: "This step of {app} was ended because the site
  reached the memory its plan gives. Nothing else was stopped. Start the
  same action again when the site uses less memory, or ask for a plan with
  more memory; it continues where it stopped." The process limit and a step
  the server could not start inside the site's protection have words of
  their own; an administrator also reads where the server's journal says
  why.
- **No e-mail address or database user on a command line.** For every
  site, the database user and the administrator's e-mail address of an
  installer travel with the passwords on standard input, not on a command line other
  accounts of the server can read; a `$` in the e-mail address is carried
  as written.
- **A dump cannot read a file of the server.** For every site, the MariaDB
  client that loads a dump (a restore, a copy, an import) starts with local
  file loading off, so a `LOAD DATA LOCAL INFILE` line in the dump cannot
  make it read a file of the site's account.
- **PHP sites that exist before the update are not moved.** Their PHP
  stays in the version's shared service, with their installers and
  WordPress tools as before.
- **Mail through an outside provider.** A site's programs, scheduled tasks,
  Node.js and Python applications, and the PHP of a new PHP site, may now
  reach another server's ports 465 and 587, so they can send mail through
  an outside mail provider, signing in there with an account of their own.
  Until now those two ports were refused to them at every address. What
  stays refused: port 25, at every address, this server's own included;
  and this server's own ports 465 and 587 (at the addresses configured on
  its interfaces), except while they are CelikPanel's own unchanged mail
  sending service, which takes only a mailbox's name and password. The
  tasks card, the cards of programs and applications and the Node.js card
  say where mail can go; on a server that cannot hold the block they say
  nothing of mail ports.

## Before updating: what the server's owner should know

- **Nothing needs to be done before the update.**
- **From which releases.** A server on alpha.156 updates as before. A
  server on an earlier release updates directly too; what such an update
  does with sign-ins is described in "Before updating" of the
  [alpha.154 release notes](RELEASE-NOTES-v0.1.0-alpha.154.md).
- **What of the earlier notes this release answers.** The known limit "A
  site's PHP runs outside its limits" of the
  [alpha.150 release notes](RELEASE-NOTES-v0.1.0-alpha.150.md) is answered
  for every PHP site created after the update; PHP sites that exist before
  it keep it (see "Known limits"). The alpha.156 notes' known limits about
  a site whose PHP runs in a service of its own (that such a site exists
  only after going back from a newer release, that its PHP cannot be
  changed, and that the security emergency does not keep it stopped across
  a restart of the server) no longer hold: this release sets such sites up
  and manages them, and its emergency keeps them stopped across a restart.
  The known limit of the alpha.119 notes that only mail ports 25, 465 and
  587 are blocked now reads: port 25 at every address, and ports 465 and
  587 at this server's own addresses.
- **Your own settings and links for a new site's PHP service.** No such
  service exists before the update. For each one made after it, the
  server's owner may add systemd settings of their own (drop-ins, for
  example `/etc/systemd/system/celikphp-<number>.service.d/*.conf`) and
  links of their own (`sudo systemctl add-wants <target>
  celikphp-<number>.service`, or `add-requires`). What CelikPanel keeps:
  - **Your drop-ins** are never read, written or removed while the site
    exists. When the site's limits and protection cannot be confirmed with
    them in place, the service is started and not stopped again; Apply's
    answer and a Problems now warning for the server's owner say that the
    limits could not be confirmed, what failed ("What failed: …"), and
    that these settings are present and may be the cause. The warning goes
    once the limits are confirmed.
  - **Your links** stay. The security emergency's lock on the site's PHP
    version and its end, Apply, and the change of the site's PHP version
    keep them: before CelikPanel keeps the service from starting it
    records them in a record only root reads
    (`/var/lib/celikpanel-agent-private/sandbox/celikphp-<number>.owner-links.json`)
    and puts them back when the service may start again. So it does with a
    link in a folder whose name carries systemd's escapes (for example
    `srv-my\x2ddata.mount.wants`, the folder of the mount unit for
    `/srv/my-data`). A link that cannot be put back is named in the answer and in the panel helper's
    log with the command that makes it again. **One exception:** a link to
    the site's service in another PHP version's own folder (`sudo systemctl
    add-wants php<other version>-fpm.service celikphp-<number>.service`)
    cannot be told from the link CelikPanel itself leaves after an
    interrupted version change, so Apply, a version change and the
    emergency's lock remove it.
  - **A unit or settings file of the service that you change** is kept:
    the service runs from your file, Apply says so, and Problems now shows
    the warning "The PHP of {domain} runs from a file changed on the
    server" with the way to CelikPanel's own text. Deleting the site moves
    your changed files and drop-ins aside (`.celikpanel-aside-<time>`).
- **Mail through another provider.** An application that sends mail
  through another provider on port 465 or 587 works after the update, from
  a program, a scheduled task or a new PHP site alike. An application on a
  new PHP site that sends mail straight to the recipients' mail servers on
  port 25 does not: it sends through a provider on 465 or 587, or through
  this server's mail service. PHP sites that exist before the update send
  as they do today.
- **Mail through this server's own ports 465 and 587 from a site's code**
  works only where those ports are CelikPanel's own unchanged mail sending
  service: CelikPanel then opens them to sites by itself, about three
  minutes after each start of the panel, and the code signs in with a
  mailbox's name and password, connecting to this server's own host name.
  Where a program of the server's owner listens there, the tasks card says:
  "Port 465 or 587 here is the server owner’s own mail service (or another
  program listens there); CelikPanel opened nothing there for sites’ tasks
  and programs, and they reach that program only if the way it is
  published lets them. They can send through an outside mail provider, or
  the server owner gives those ports back to CelikPanel’s mail service."
  Where CelikPanel's mail is not set up, it says that setting up mail on
  this server opens it to them, with a mailbox's password. PHP's own
  `mail()` does not send from a new PHP site: the server's `sendmail` is
  closed to site accounts where CelikPanel's mail settings are in place,
  as for every site since alpha.125, and inside the site's protection it
  cannot hand a message over in any case; such a site sends by SMTP with a
  login.

## What to expect after updating

- **Nobody is signed out, and no existing site's PHP is restarted,
  reloaded or moved.** The update and the first start touch only this:
  - at its start the panel's helper brings its own helper programs for the
    sites' protection (in `/usr/lib/celikpanel-sandbox/`) up to this
    release where they are on the server; a copy the server's owner put
    there is kept; running programs keep running;
  - about three minutes after the panel's start, the mail block's file and
    its guard are written in this release's form, systemd reads its unit
    files again twice (`systemctl daemon-reload`, then once more as the
    guard's timer is enabled) and the block's table is
    loaded once (`nft -f`, which replaces the table's rules in one step and
    keeps the list of programs it covers). No program, scheduled task or
    site is restarted, and no connection that was allowed before is
    refused.
- **What a visitor of a hosted site notices: nothing.** No web server, PHP
  service, program, database or scheduled task is restarted or reloaded by
  the update or at the first start after it.
- **A PHP site created after the update is the new form.** When its
  service cannot be set up, the site is not created and the answer says
  why and who acts, for example: "The site {domain} was not created: its
  own PHP service did not start or did not answer. Nothing was left behind
  and no other site was touched. Try again. If it fails again, the server
  administrator reads the reason in the details, fixes it, then creates the
  site again." A missing PHP-FPM program, a file of the service already on
  the server that CelikPanel did not write, a reason on the server itself
  ("Trying again will not help until the server administrator fixes that
  reason") and a removal that could not be confirmed (the domain stays in
  the list to be deleted) have words of their own. A server that cannot
  hold a site's limits keeps giving new sites the shared service, and the
  panel helper's log says why.
- **How to tell the two forms apart.** A site in the new form says on its
  PHP page that its PHP runs in a PHP service of its own; an administrator
  reads the service's name there. On the server such a site has
  `/etc/systemd/system/celikphp-<number>.service` and
  `/etc/celikpanel-php/<number>.conf` (`systemctl list-unit-files
  'celikphp-*'` lists them). A site in the shared service has neither and
  its PHP page does not say it.
- **What Problems now can show for a site in the new form,** read at most
  once a minute, each line opening the site's own page:
  - "The PHP of {domain} is not running": its service stopped, failed or
    was kept from starting outside the security emergency. The
    administrator opens the site's PHP settings and presses Apply beside
    its PHP version; CelikPanel starts the service again, makes it start
    with the server again, and checks that it answers. The site's "down"
    line then names this cause, and the alert mail names `sudo systemctl
    status` and `sudo journalctl -u` for the service.
  - "The PHP of {domain} runs, but the web server cannot reach it": the
    place the web server uses for the site's PHP is missing or is not that
    service's own. Nothing connects to it and nothing is changed; the
    site's PHP pages answer with an error and no other site's PHP is
    reached. The administrator presses Apply beside the version, which
    restarts that service once and checks its place again.
  - "The PHP of {domain} runs from a file changed on the server" (a
    warning): the administrator keeps the change, or CelikPanel's text is
    put back on the server (see "Known limits"), then presses Apply.
  - The same warning with drop-ins (see "Before updating"): the server's
    owner acts, on the server.
- **What Apply can answer** besides success: that a changed file was kept;
  that the service was running but unreachable and was restarted once;
  that the limits could not be confirmed with your settings and what
  failed; and: "This site’s PHP was not started: in the place where the
  site’s PHP takes requests the server found something CelikPanel did not
  put there, and refused to connect the web server to it. Pressing Apply
  again does not help until the server administrator has dealt with it on
  the server (the details say what was found); then apply the site’s PHP
  version again."
- **The security emergency on a PHP version** stops the new-form sites'
  services of that version and keeps them from starting when the server
  restarts; they are not locked, so the server's owner can still start one
  by hand. The emergency's result says so. While it lasts, Apply beside
  that version says: "This site’s PHP was stopped and kept from starting
  because its PHP version has a security problem, so CelikPanel did not
  start it again and nothing was changed. Choose another PHP version for
  the site here, then press Apply: its PHP starts again on that version."
  One press does it: on a version no emergency holds, the service starts
  with the server again where it did before the emergency, and is started
  where it ran before it; one stopped before the emergency stays stopped.
  Choosing a version the emergency holds is refused: "{name} is withdrawn
  for security on this server. Choose another one. Nothing was changed."
  A new PHP site at that version is refused with the same words. This
  holds at the very moment the emergency takes hold of the version too:
  Apply beside that version, a choice of it and a new site at it either
  finish first, and the emergency then stops that site's service as well,
  or are refused with nothing changed (a new site with "The site {domain}
  was not created: this server refused to set up its own PHP service, for
  a reason on the server itself. Nothing was left behind and no other site
  was touched."). Ending the emergency starts again those that ran before
  it, with your links, a site's service that a version change moved onto
  that version at that very moment included. Its result names what it
  started and, apart, what it left stopped because it did not run before
  the emergency; a site's service it did not start because the emergency's
  record lacks it is named apart as left stopped, with the way on:
  "Apply beside the site’s PHP version starts it." (see "Known limits").
- **A PHP version turned off on the server by its owner** (its shared
  PHP-FPM service masked, while no security emergency of the panel holds
  it) is not called withdrawn for security. For a site whose PHP runs in a
  service of its own, Apply beside it and a choice of it are refused: "The
  chosen PHP version is turned off on this server, so nothing was changed
  and the site keeps its PHP version. Choose another version, or ask the
  server administrator to turn it on again (the details say what the
  server reports)." An administrator's details carry what the server
  reports. A new PHP site at such a version is not created: "this server
  refused to set up its own PHP service, for a reason on the server
  itself".
- **When the version's shared PHP service stops or restarts** (the
  server's owner, a package upgrade), the new-form sites of that version
  stop or restart with it, and a start of it starts them again. An
  extension switched on or off, or a change of the server's PHP settings,
  reloads them gracefully, at most eight at once. More than ten restarts
  in ten minutes that CelikPanel did not make stop a site's service; it is
  then a Problems now line (see "Known limits").

## What this release does not protect against

- **PHP sites that exist before the update** keep their PHP in the
  version's shared service, outside their limits and protection, as
  before. This release does not move them.
- **What a new PHP site's PHP can still reach:** services on this server's
  loopback addresses and their sockets that are not hidden (the databases,
  Redis or Memcached if installed, the loopback ports of other sites'
  programs), and outside addresses. `/etc/passwd` and the names of the
  folders in `/etc/nginx` and `/var/log/nginx` stay readable to it; other
  accounts' processes are hidden from it. This release limits nothing
  further of what a site can reach inside the server.
- **A group the server's owner adds to a site's account by hand** carries
  over into that site's PHP service and its installer and WordPress steps:
  systemd gives them the account's groups and offers no way to drop them.
  The only group CelikPanel gives a site account opens no file.
- **A site's own programs can mislabel only their own installer step:**
  they share the site's counters and choose their own exit status, so they
  can make that step read as ended by the site's memory or process limit
  or by its program; "could not be started" still needs the server's own
  line, and no other site's step is touched.
- **Node.js and Python applications** can still read, through the system's
  message bus, the settings of the server's services, an installer step's
  command line among them; no secret is on those command lines. A new PHP
  site's PHP and its steps cannot.
- **Mail through an outside provider** means a site's code can reach any
  outside server's ports 465 and 587 and try passwords there, as any
  machine on the internet can; that is the provider's matter.
- **A server that accepts mail from this server's address without a login**
  on 465 or 587 (a mail container on this machine reached over its bridge,
  a relay on the local network, a provider that authorises by address)
  can now be used by a site to send mail. Its owner gives it a login
  requirement.
- **A port a container publishes here** (465 or 587) is reached by a site
  at the bridge address or the server's public address; the container's
  own login requirement is what keeps it.
- **A public address that is not on one of the server's interfaces** (an
  address the provider maps one to one, as in many clouds), or a server
  that routes its own traffic through a separate routing table: there a
  site reaches this server's own 465 and 587 as any internet client does,
  but with this server's own address as its source. A mail service or
  firewall here that trusts that address trusts the sites too on those
  ports. Do not list the server's own public address as trusted. Port 25
  stays refused there.
- **A redirect the server's owner sets up** (a port 25 redirected to
  another port, or outside traffic to a local listener) is judged where it
  lands. Ports other than 25, 465 and 587 (2525, for example) and mail
  sent through a provider's HTTP interface were never covered.
- **The points of the alpha.156 notes under "What this release does not
  protect against" stay as they were:** the database tools' programs
  through their own sockets; root and the web server's account can read
  the tools' key; another account on the tools' local address while nginx is
  stopped; the requests sent while the keyed form is taken back; an
  owner's own tools' file that answers with CelikPanel's refusal text; and
  the points of the earlier notes it lists
  ([alpha.156 release notes](RELEASE-NOTES-v0.1.0-alpha.156.md)).

  That host name should serve the panel alone.

## Going back to alpha.156

- **An update that fails returns to alpha.156 by itself.** No PHP site of
  the new form has been created then, and the mail block stays
  alpha.156's.
- **A completed update is not taken back.** The panel offers no way back,
  and the release's `rollback.sh` refuses a completed update.
- **Do not bring alpha.156 back by hand.** If it were brought back:
  - **The new PHP sites keep serving.** Their services keep starting,
    restarting and coming back after a restart of the server from their
    own files, which alpha.156 neither writes nor removes.
  - **alpha.156 shows such a site and refuses every change of its PHP and
    its deletion,** with the commands that remove the service. Its PHP
    settings page shows no pool, its pool page answers with a server error,
    a plan's preview of a lowered
    limit does not name it and an application's upload size reads zero;
    nothing of the site is changed. Installing this release again brings
    these screens back. No hand action is needed.
  - **Do not restart the server while an alpha.156 security emergency
    holds a PHP version that such sites use** without this step first:
    alpha.156's lock stops these sites' services but does not keep them
    from starting, so a restart starts them on the locked version, and
    alpha.156 shows nothing about it. While such a lock holds, the
    server's administrator runs `sudo systemctl disable --now
    celikphp-<number>` for each site on that version (`grep -l
    "php-fpm<version> " /etc/systemd/system/celikphp-*.service` lists
    them); after the emergency ends, `sudo systemctl enable --now
    celikphp-<number>` starts each again.
  - **Going back while this release's emergency holds a PHP version:**
    alpha.156's unlock starts these sites' services again but does not make
    them start with the server, so after the next restart they stay
    stopped: `sudo systemctl enable --now celikphp-<number>`. Links you
    added by hand that this release recorded at its lock are not put back
    by alpha.156: `sudo systemctl add-wants <target>
    celikphp-<number>.service` (or `add-requires`), or Apply beside the
    site's PHP version after coming forward again.
  - **The installers and WordPress tools** of such a site run outside the
    site's limits again, as for every site in alpha.156.
  - **Mail:** sites' programs, scheduled tasks and these PHP services are
    refused at other servers' ports 465 and 587 again once alpha.156's
    first step after its start has written its own mail block; until then
    this release's table stays loaded. Nobody has to do anything. After
    that, if the block's table is removed (for example by `nft flush
    ruleset`), alpha.156's guard loads it again but does not put a running
    new-form PHP service back into it until that service's next start;
    `sudo systemctl restart celikphp-<number>` does it at once.
  - **What stays behind is harmless:** the record of your links, a
    `.celikpanel-pending` file beside a kept file, `/etc/celikpanel-php`
    and the installer steps' script folder.
- **If CelikPanel is removed,** a new-form site's service and its settings
  file stay and the site keeps serving PHP.

## Known limits

- **PHP sites that exist before the update are not moved** into a service
  of their own by this release: their PHP stays in the version's shared
  service, outside the site's limits and protection, and their installers
  and WordPress tools run as before.
- **The site's card** does not list the site's PHP service; its figures
  include it, because it runs inside the site's limits.
- **An interrupted version change** (the panel's helper stopped by a crash
  in the middle) can leave the version the page shows different from the
  one that runs, and nothing shows it. The way on: choose the version the
  page shows again; a PHP still running on the other version takes it at
  its next restart (`sudo systemctl restart celikphp-<number>`).
- **Ten starts in ten minutes.** Each restart of the version's shared PHP
  service counts as a start of the new-form sites of that version. Before
  its own restarts CelikPanel clears the count; restarts it does not make
  (the server's owner's, a package upgrade's, and the restart of the single
  PHP-FPM service after a package step on a system that has only one) are
  not cleared. After more than ten in ten minutes the site's service stays
  stopped, Problems now shows it, and Apply starts it again.
- **A link you add in another PHP version's own folder** is removed by
  Apply, a version change and the emergency's lock (see "Before
  updating").
- **A site's own PHP service left stopped when the emergency ends.** When
  the panel could not record, as the emergency took hold of a version, a
  site's service that a version change had just moved onto it (the panel's
  database refused the record, or its call to the server ran out of time
  while a long version change was still running), the emergency's step is
  tried again but no longer finds that service to record. Ending the
  emergency then leaves it stopped and says so ("left stopped"); Apply
  beside the site's PHP version starts it.
- **A version change whose new start the server refuses** because of what
  it found in the place the site's PHP takes requests is answered as a
  failed version change (the previous version is put back), not with
  Apply's words for that case.
- **Apply after the server refused to start a site's own PHP service**
  because of what it found in that place (seen in the lab while a program
  of the site's account kept writing there) can answer that PHP-FPM did
  not accept CelikPanel's pool text, although the pool text is not the
  cause; the panel helper's log names the folder. Once the cause is gone,
  Apply may have to be pressed twice: the first press clears the place,
  the second starts the service.
- **The process limit of an installer step** is read from the site's
  counters: a step that fails while the site's PHP service has reached the
  process limit is reported as stopped by the process limit.
- **Deleting a domain while a WordPress tool works on it** stops that
  work first. While an application is being set up or removed the deletion
  is refused: "Nothing was deleted: an application is being set up or
  removed on {domain} right now. Wait until that ends (the site’s
  Applications tab shows it), then delete the domain again."
- **Port 25 and PHP's `mail()`** do not send from a new PHP site (see
  "Before updating").
- **A MariaDB dump with a `LOAD DATA LOCAL INFILE` line** fails at that
  line when it is restored, copied or imported.
- **The Problems now lines** come from a reading at most a minute old; the
  site's PHP page reads a stopped service again at once.
- **An unfinished move of a site's PHP by a newer release** is kept as it
  is: this release neither finishes nor undoes it, and until it is
  finished no other site is moved into its limits. The site's card and
  Problems now say so.
- **Ending the security emergency after a site's own PHP service was
  enabled by hand during it, or when one cannot start.** Re-enabling then
  stops at its first step and every site of that PHP version stays on the
  maintenance page. The words name the service, and add that a removed
  package should be installed again first, which is not the cause here.
  Continue finishes the re-enabling; a service enabled by hand during the
  emergency is left as systemd started it, running. When a site's own
  service could not start, the result can still name it among those
  "started as before", and that site's PHP pages answer with an error
  until, once the cause is gone, Apply beside the site's PHP version
  starts it.
- **A new PHP site's service stopped by hand but left enabled** starts
  again whenever the version's shared PHP service starts or restarts, for
  example when a re-installation or an upgrade of its package restarts it:
  an enabled service starts with that shared service (`WantedBy=`). To keep
  it stopped: `sudo systemctl disable --now celikphp-<number>`. Apply
  beside the site's PHP version enables and starts it again.
- **"Take CelikPanel's" for a new PHP site's own files.** When the
  server's owner changed the site's PHP settings file
  (`/etc/celikpanel-php/<number>.conf`) or its unit, the warning "The PHP
  of {domain} runs from a file changed on the server" opens the site's
  configuration files, but there "Take CelikPanel's" is refused, and a
  changed unit is not shown at all. The way on, on the server: CelikPanel
  keeps its own text beside the changed file as
  `<file>.celikpanel-pending`; the server's owner copies it over the
  changed file (for example `sudo cp
  /etc/celikpanel-php/<number>.conf.celikpanel-pending
  /etc/celikpanel-php/<number>.conf`) or removes the changed file, then
  presses Apply beside the site's PHP version. The warning goes at the
  next reading; a running service may keep the changed settings until its
  next start (`sudo systemctl restart celikphp-<number>`).
- **An application's setup cut short by a restart of the panel's helper.**
  When the panel's helper restarts while an application from the
  catalogue is being set up on a new PHP site, the press answers only
  "internal server error", and the site's Applications tab offers Retry
  setup. Retry can then report the application as set up although its
  database was not filled (seen in the lab with PrestaShop, whose shop
  then answered with an error). The way on: on the site's Applications
  tab, remove the application with its database, then install it again.
- **A panel database restored from a backup older than sites that are
  still on the server.** A new site can then get the number of such a
  site. When that site is a PHP site with a service of its own, the new
  site's creation is refused and that service, its settings and its unit
  are left untouched. The clean-up of the refused creation still removes
  what the server keeps under that number for the older site, its limits
  file and the timers of its scheduled tasks, and stops an application
  step of it that is running; the words "no other site was touched" are
  not true then. Until the panel's database knows every site that is on
  the server, do not create new sites.
- **The database tools,** as in the alpha.156 notes: until the panel's step
  has run after a start, the tools' local web server answers every account
  on the server; while nginx is stopped another account can take the
  tools' local port; nginx may not start again after a start that failed
  (`sudo rm /run/celikpanel-webmail.sock`, then `sudo systemctl start
  nginx`, once the other program is stopped); the first form after the
  change may get the panel's "do not agree yet" page once; Try again right
  after a reload may ask once more; PHP's own limit for uploaded files
  applies; a tools' file written where there was none takes 1 MB and waits
  60 seconds until the panel's next start; an owner's own tools' file is
  not made to answer only the panel, and the lines Problems now shows for
  it are as described there.
- **The tool windows,** as in the alpha.156 notes: someone who only reads
  is signed out after the idle setting; a browser that sends no fetch
  metadata, and a tool page that gets no activity script, end with the
  idle setting while someone works; the cause of a closed window is kept
  for 24 hours and told only at the address the window was opened from;
  one tool at a time in a browser; the first minutes after a start and a
  port 1924 the server's owner closed again; the words for an idle end are
  often not seen.
- The open list of alpha.156 stays open where this release does not close
  it ([alpha.156 release notes](RELEASE-NOTES-v0.1.0-alpha.156.md)). Its
  limits that a site whose PHP runs in a service of its own can be read
  but not changed, and that the emergency does not keep such a site's
  service stopped across a restart, are closed by this release.

## Checked in the lab

Lab check finished: two runs on the pair of test servers, a Debian 13
server and an Ubuntu 24.04 server, on 4 December 2026, between about 05:10
and 06:55 UTC and between about 07:10 and 09:05 UTC. The first run updated
both servers from alpha.156 to a build of this release; the second updated
them from that build to a later build of this release. An administrator, a
reseller and a customer were signed in on each server, and every update
was made through the panel's own update page. The figures below are as
measured.

- **The update** brought the panel back 70 to 75 seconds after the
  press, and each page said by itself that it had finished, with no
  sign-in form. Nobody was signed out: the reseller's and the customer's
  open tabs went on with their next pages. nginx, PHP-FPM, MariaDB,
  PostgreSQL and the sites' programs kept their main processes and start
  times and wrote no line in their logs; the existing sites' PHP pages
  showed the same values as before; no site's own PHP service and none of
  its files appeared. A reader outside asked a hosted site of each server
  about once a second and got all 403 answers of each site across the
  update. Across the restart of the servers later on, it missed only the
  answers while each server was down, and got one error answer from the
  Debian server as it started, when nginx answered before the version's
  shared PHP service was up.
- **The mail block** was written once on each server, three minutes and
  one second after the panel's start, in this release's form; systemd read
  its unit files twice then (see "What to expect after updating").
  Afterwards the existing sites' PHP reached exactly the mail ports it
  reached before the update.
- **A new PHP site, made by a customer on each server,** got its own PHP
  service, running as the site's account inside the site's limits, and its
  page answered through nginx. A graceful reload of that service and a
  save of the site's PHP limits by the customer (the upload size from 2 to
  3 MB) kept its main process, and its page answered at once; the
  version's shared PHP service and nginx's main process were not touched.
  After a restart of both servers every site's service, the new ones
  included, started by itself and every hosted site answered from outside.
  At the first start of the panel after a new site was made, that site's
  web server file was written once more, with one graceful reload of
  nginx; no answer was lost to it.
- **WordPress from the catalogue** was installed by the customer on the
  new site on each server (WordPress 7.1.5, in 37 to 39 seconds) and set
  up in the browser; an image uploaded in its Media Library was stored and
  then served by nginx. The installer's step ran as the site's account
  inside the site's limits and protection. A WordPress session stayed
  signed in across a save of the site's PHP settings. The site's PHP could
  not make a program that runs with the web server's group: every way
  tried dropped the set-group-ID bit, or kept it only on a file without
  the group's execute permission, which gives nobody the group and which
  the account could not change afterwards; a set-user-ID program it made
  ran as the site's own account and gained nothing; a hard link to a file
  of the system was refused.
- **The boundary and staying up.** From inside an installer step and a
  WordPress tool step, port 25 was refused at the loopback address and at
  both servers' addresses, the database tools' local web server refused
  the step, other accounts' homes and the folder of the sites' PHP
  settings could not be read, and two installer steps running at the same
  time did not see each other's files. A process started from a site's
  PHP that grew past 2816 MB was ended by the kernel at the site's memory
  limit (3 GiB on that plan); the site's PHP service stayed up with the
  same main process and its pages answered at once. A re-installation of
  the PHP 8.4 package restarted the version's shared service and with it
  the sites' own services; every site answered afterwards.
- **The security emergency** on both servers: the lock stopped the sites'
  own services first and the shared PHP service last, 2.5 seconds (Debian)
  and 1.8 seconds (Ubuntu) after the first of them had stopped, and put
  the version's sites on the maintenance page (10 on the Debian server, 7
  on the Ubuntu server, 33 in a later check). Through a restart
  of the server under the lock all of them stayed stopped and the sites
  stayed on the maintenance page. Apply beside the locked version, by the
  customer and by the administrator, was refused with the words quoted
  under "What to expect after updating" and started nothing. Ending the
  emergency took 7 seconds on the Ubuntu server and 36 seconds with 31
  site services: the shared service started first, then every site
  service that ran before the lock; one stopped before it stayed stopped,
  one disabled by hand while it ran kept running and stayed disabled, the
  links the owner had added by hand came back with their folders (one with
  systemd's escapes in its name), and no site was left on the maintenance
  page. On the later build the result named the services it started and,
  apart, "unlocked, stopped as before the lock: …". A link that could not
  be put back was named with the command that makes it again, and Apply
  put it back once the obstacle was gone. With a second PHP version
  installed: one Apply moved a site from the locked version to it, with
  the owner's links; an Apply pressed as the lock began finished first,
  and the lock then stopped that service too; a version change and a lock
  of the target version at the same moment, in both orders, never left a
  service running on the locked version. An end of the emergency cut short
  by killing the panel's helper finished by itself about a minute after
  the helper was back, with the same result.
- **A defective build of an update** (made to fail in the lab, on the
  Ubuntu server, from alpha.156) returned the server to alpha.156 by
  itself, 79 seconds after the press. Nothing of this release was left: no
  site's own PHP service, none of its files, and alpha.156's mail block.
  The update page said that the update had been tried and taken back.
- **Going back by hand:** the installer refused to put alpha.156 over this
  release, also when given alpha.156's signed values. With alpha.156's
  programs put in place in the lab, the new site kept serving WordPress
  and its uploaded image, alpha.156 refused a change of its PHP with its
  own words and changed nothing, its pool page answered with a server
  error, and the site's service restarted and came back by itself after a
  restart of the server.
- **The owner's hand:** a settings file and a unit of a site's own service
  changed by the server's owner were kept by Apply: the service ran from
  them, Apply said so and Problems now showed the warning (see "Known
  limits" for the way back). The owner's `add-wants` links stayed across
  Apply and a version change. CelikPanel's own link left in another
  version's folder was removed; a file of the owner's there was left, with
  a line saying that a start of that version may start the site's service
  too. Of the owner's drop-ins, an empty folder and one that keeps the
  protection changed nothing, and a memory limit set with `systemctl
  set-property` was accepted; one that weakens the protection was kept,
  the service kept running, and Apply and a Problems now line for the
  server's owner said what failed and named the files; the line went by
  itself once the owner moved them away. With the site's socket removed by
  hand its page answered with an error; Apply restarted the service once
  and the page answered; a second press restarted nothing. With the panel
  and its helper removed and the server restarted, every site's service,
  PHP-FPM, nginx, MariaDB and the mail block came up and every site
  answered, WordPress and its uploaded image included.
- **A site's changes:** a version change of a running site restarted its
  service once on the new version, with the owner's links; one of a
  stopped site switched it without starting it, and the answer said so.
  Switching a PHP extension off and changing the server's PHP settings
  reloaded the version's shared service first and then that version's
  running site services gracefully, with their main processes kept; a
  stopped one stayed stopped. A save of one site's PHP settings reloaded
  only that site's service. Changing a site from PHP to static and back
  removed its service and its files and made them again. Deleting a site
  removed its service, its settings, its links, its socket folder and its
  account (in 25 seconds); deleting one while a program of its account
  kept writing in its socket folder finished too (in 23 seconds).
- **The tools:** Joomla 5.4.10 and Drupal 11.4.11 were installed at the
  same time on two new sites (in 47 and 53 seconds), their steps running
  as the site's account inside its limits; WordPress 7.1.5 on new sites
  took 21 to 39 seconds. The database passwords appeared on no command
  line, in no environment and in no log line. An e-mail address with `$`
  in it was stored as written, on a new and on an existing site. Removing
  an application with its database took 4 to 5 seconds. WordPress's core
  update made a backup first and kept the site on the maintenance page for
  about 20 seconds (65 of 180 answers); a plugin update for 8 of 180
  answers. A copy of a WordPress site to a new site took 43 seconds. A
  step that reached the site's memory ended with the words for that; one
  that the site's process limit or the server kept from starting got the
  words for a step that could not be started; the site's PHP went on
  serving.
- **Twenty new sites,** made one after another in 218 seconds, added
  294 MB of used memory on a server with 4.3 GB, read after a minute
  idle; the sites' PHP services used 276 MB more, about 14 MB for each
  new idle one, and the largest site service used 56 MB. With 31 site services, stopping the version's shared service
  took 2.18 seconds and stopped all 31; starting it took 0.43 seconds and
  all 31 were running 7.79 seconds later. Eight Applies pressed at once
  all succeeded, one after another on the server at about two seconds
  each, the last after 15.9 seconds.
- **The second update,** between two builds of this release on both
  servers, brought the panel back 62 to 63 seconds after the press, each
  page said by itself that it had finished, and the administrators' and
  the customer's tabs stayed signed in (three tabs not used for more than
  an hour ended by the panel's 60-minute idle setting). No site's own PHP
  service was restarted (31 on the Debian server, 3 on the Ubuntu server:
  the same main processes, start times and files), nothing was written
  for the sites, and nginx was reloaded gracefully once, its main process
  kept.
- **A third, short run** on the same day, between about 09:35 and 10:10
  UTC, updated both servers to the final build of this release: the panel
  was back 67 to 83 seconds after the press, nobody was signed out and no
  site's own PHP service was restarted. With a unit of another account
  put, in the lab, at the number a new site would get, the new site's
  creation was refused and that unit was still there byte for byte, on
  both servers; when that unit's service was running it kept running with
  the same main process and its site answered. A site's deletion, and a
  change of its type away from PHP and back, still removed its own service
  and made it again, and a new PHP site made right afterwards worked on
  both servers.
- **Not checked in the lab:** a dump with a `LOAD DATA LOCAL INFILE`
  line; the catalogue's time-out; Nextcloud (the servers lacked the disk
  room or the PHP extensions it needs); deleting a new PHP site on
  alpha.156 brought back by hand, and going back while this release's
  emergency holds a version; more than ten starts in ten minutes.

What the lab met is in "Known limits".

## Evidence

No schema change: no file under `internal/db/migrations/` changes; the
layout stays 81. No new settings row. On the server, for each PHP site
created after the update: its unit `/etc/systemd/system/celikphp-<number>.service`
(0644), its settings `/etc/celikpanel-php/<number>.conf` (root and the
site's group, 0640) in `/etc/celikpanel-php` (root, 0711), and, where the
server's owner added links, the root-only record of them; for the first
such site, the helper copy `/usr/lib/celikpanel-sandbox/sandbox-site-helper`
and `/etc/systemd/system/celikpanel-sitebind@.service`. The update writes
none of these. The page's first-load path: 357.82 KiB of its 361 KiB
ceiling, 111.04 of its 112 KiB ceiling compressed. New screen parts, each
with its own budget, none raised: the site's own PHP service (3.17 KiB in
English, 3.35 KiB in Turkish, of 3.5 KiB), its changes (3.04 and 3.38 KiB
of 3.5 KiB), the owner's settings (1.72 and 1.71 KiB of 2 KiB) and the
installer and WordPress steps (1.81 and 1.91 KiB of 3.5 KiB).

Tests by part:

- The service and its files: `TestThePerSitePHPUnitTextIsPinned`,
  `TestThePerSitePHPConfigurationTextIsPinned`,
  `TestASitesOwnPHPServiceIsTiedToItsVersionByPartOfAlone`,
  `TestTheConfigurationFolderIsPassableUnderTheAgentsUmask`,
  `TestASitesOwnPHPConfigurationIsCreatedRootAndTheSitesGroup`,
  `TestThePHPKindHidesThePHPSocketsAndTheSystemBus`,
  `TestTheSitesHelperNamesAreNoEarlierReleases`.
- Creation, type changes and deletion:
  `TestANewPHPSiteGetsItsOwnPHPServiceBeforeItsVhostNamesIt`,
  `TestARefusedHostRefusesTheNewPHPSiteBeforeAnythingIsMade`,
  `TestAHostThatCannotHoldASitesLimitsKeepsTheSharedForm`,
  `TestAFailedPHPServiceLeavesNoHalfMadeSite`,
  `TestANewSiteRefusedByTheServerIsNotTryAgain`,
  `TestImportersAndRestoresGiveASiteNoOtherPHPForm`,
  `TestASiteChangedToPHPGetsItsOwnPHPServiceThroughTheSameWriter`,
  `TestASiteThatHadASharedPoolKeepsItWhenItBecomesAPHPSiteAgain`,
  `TestAChangeAwayFromPHPIsUndoneWhenItsOwnServiceCannotBeRemoved`,
  `TestADeletionRemovesTheSitesOwnPHPServiceBeforeItsAccount`.
- The place the web server uses:
  `TestALinkPutInTheAccountsFolderBeforeTheStepIsNeverReachedThroughThePublishedPath`,
  `TestThePHPSocketStepLocksTheFolderAndPublishesTheMastersOwnSocket`,
  `TestThePHPSocketStepRefusesEverythingElseAndPublishesNothing`,
  `TestUnpublishRemovesThePublishedNameWhateverItIsAndFollowsNothing`,
  `TestTheReadersCheckThePublishedPathAndRefuseAFolderThatIsNotRoots`,
  `TestOnlyALinkOrANonFolderInAFoldersPlaceIsARefusal`,
  `TestTheSocketStepsExitStatusPerClass`.
- Changes, Apply and version changes:
  `TestEveryChangeOfASiteWithItsOwnPHPReloadsOnlyThatService`,
  `TestAVersionSwitchOfASitesOwnPHPServiceIsPutBackOnFailure`,
  `TestAGoneServiceIsRefusedForEveryChangeButTheVersionChoice`,
  `TestApplyEnablesThenStarts`, `TestApplyKeepsTheOwnersFileAndSaysSo`,
  `TestAFailedApplyTakesBackOnlyWhatItDid`,
  `TestApplyRemovesOnlyItsOwnStaleVersionLink`,
  `TestAVersionSwitchKeepsTheOwnersLinks`,
  `TestApplyRestartsARunningServiceWhoseSocketFailsTheCheck`,
  `TestAChangeOfASitesOwnPHPServiceProvesTheAccountFromTheSitesIdentity`,
  `TestAChangeNamingAnotherSitesNumberIsRefusedByThatSitesUnitFile`,
  `TestASitesOwnPHPServiceHasItsOwnStartLimitAndTheOtherKindsKeepTheirs`,
  `TestTheProductsOwnRestartsClearTheStartCountFirst`,
  `TestADropInIsWhatSystemdLoadsNotAnEmptyFolder`,
  `TestWhatTheProofCouldNotConfirmGoesWithTheDropIns`,
  `TestWhatFailedReachesTheLineTheAlertAndApply`.
- The server's own events and the security emergency:
  `TestEveryServerPHPChangeReachesTheSitesOwnServices`,
  `TestAServerPHPChangeReloads200ServicesEightAtOnce`,
  `TestTheEmergencyKeepsSitesOwnPHPServicesStoppedAcrossAReboot`,
  `TestTheEmergencyDisablesTheSitesOwnServicesBeforeItMasksTheSharedOne`,
  `TestTheEmergencysMoveRunsASitesOwnServiceOnlyAsItRanBefore`,
  `TestALockedVersionsSwitchStartsTheSitesOwnServiceInOnePress`,
  `TestASwitchToAVersionTheLockHoldsIsRefused`,
  `TestALockTakenDuringASwitchFindsTheMovedUnit`,
  `TestASwitchTheAgentRefusesForTheLockIsAWithdrawnVersion`,
  `TestAPutBackThatCannotDisableSaysTheServiceMayStartAtBoot`,
  `TestAnEarlierReleasesLockOfASitesOwnPHPServiceIsUndone`,
  `TestApplyBesideALockedVersionIsRefused`,
  `TestANewSiteAtALockedVersionIsRefused`,
  `TestAnApplyThatBeganFirstHoldsTheLocksMutex`,
  `TestASwitchThatWaitedBehindTheLockStillProves`,
  `TestTheLocksAnswerCarriesWhatItChanged`,
  `TestAServiceASwitchMovedOntoTheLockedVersionIsPutBack`,
  `TestTheMergeKeepsWhatTheRecordHeld`,
  `TestAnUnlockNamesWhatItLeftStopped`,
  `TestAVersionItsOwnerMaskedIsNotWithdrawnForSecurity`,
  `TestWhatCountsAsThePanelsLockOfAVersion`; the owner's
  links: `TestALockAndItsEndKeepTheOwnersLinks`,
  `TestAnOwnersLinkThatCannotBePutBackIsNamed`,
  `TestTheOnePressMoveKeepsTheOwnersLinks`,
  `TestAnOwnersLinkToAnEscapedMountUnitComesBack`.
- The screens and Problems now:
  `TestThePHPPageNamesTheSitesOwnServiceToTheAdministratorOnly`,
  `TestTheStateReadIsOneShowAndChecksEachRunningSocket`,
  `TestASitesOwnPHPServiceThatDoesNotRunIsAProblemsLine`,
  `TestASocketFolderThatIsNotAsTheServiceMadeItIsAProblemsLine`,
  `TestASiteDownBecauseItsOwnPHPStoppedSaysSo`; the web tests of the PHP
  page, the Problems now lines and the steps' words in English and
  Turkish.
- The installers and WordPress tools: `TestCatalogStepRunsAsTheSitesToolStep`,
  `TestCatalogStepOfAnEarlierFormSiteKeepsItsRunner`,
  `TestWordPressCommandRunsAsTheSitesToolStep`,
  `TestWordPressCommandOfAnEarlierFormSiteKeepsItsRunner`,
  `TestToolStepHasThePHPServicesSandboxOnEverySystemd`,
  `TestToolStepOutcomes`,
  `TestThePanelSendsItsRecordOfTheSitesFormWithEveryToolRequest`,
  `TestSiteToolStepFoldersAreCheckedBeforeTheirFilesAreUsed`,
  `TestCatalogSetupStepsCarryTheEmailAndTheDatabaseUserOnStandardInput`,
  `TestADeletionStopsTheSitesToolStepAndNoneStartsUntilItEnds`,
  `TestADeletionWaitsForTheSitesApplicationStep`,
  `TestTheLoadClientStartsWithLocalInfileOff`.
- The update and the first start: `TestTheAgentsStartBringsTheHelperCopiesUpToDate`,
  `TestUpdatedServerGetsTheNewMailRuleWithoutARestart`.
- The mail rule: `TestEgressRulesPinned`, `TestEgressMailDecisionTable`,
  `TestEgressGuardRecognisesTheNewAndTheEarlierTable`,
  `TestEgressRulesNameNoOutsideAddress`,
  `TestTheGuardIsTheNextReleasesByteForByte`,
  `TestTasksMailSentenceFollowsTheHostsMailBlock`,
  `TestNodeSandboxPageSaysTheMailBlockFileState`; the web tests of the
  cards' mail sentences.
