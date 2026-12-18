# v0.1.0-beta.1

[Türkçe](RELEASE-NOTES-v0.1.0-beta.1.tr.md)

> **Published** on 2026-12-18 (UTC): release commit `82ea7e35c`, GitHub pre-release at 04:21:58Z, download portal at about 04:28Z (public check 27/27).

**The first beta: one site no longer sees another, a new server sets itself up and signs its mail, and Ubuntu 26.04 is supported.**
A site's own code (its PHP, programs and scheduled tasks) and whatever
CelikPanel runs with a site's account no longer see other customers'
accounts, processes, mailbox lists or folders. A newly installed server's
first setup works for one server on its own, signs its mail and asks for
its site certificates without the server's mail name. Node.js downloads are
installed only when the publisher's signature verifies. The panel's
database layout does not change (it stays schema 82). **Only the owner
updates installed panels, from the panel's own update screen.**

## Installed like alpha.170

- **This version is installed on a newly installed server** with the
  installation command, or by the owner from the update screen of a server
  that runs alpha.170.
- **A server set up by a version before alpha.169 is still not updated to
  this one** once websites were made on it; the update is refused before
  anything starts, as with alpha.169 and alpha.170.

## What this release gives

### Ubuntu 26.04 LTS

- **Ubuntu 26.04 LTS is a supported system.** The installation command
  accepts it, and the systems page lists it. PHP 8.5 and PostgreSQL 18 come
  from the distribution's own packages.
- **Other PHP and PostgreSQL versions and the Netdata monitoring agent are
  offered there as on the other apt systems,** from their vendors'
  repositories, as a deliberate choice.
- **In the first setup of one Ubuntu 26.04 server, PowerDNS can be chosen
  as that server's own DNS server,** beside BIND. The setup installs
  Ubuntu's own PowerDNS 5.0 package, and offers it only when the build the
  server would install is Ubuntu's own archive build of that series; with a
  build from another source the screen names what it found and BIND stays
  offered. As the main DNS server of a pair PowerDNS is not offered on
  Ubuntu, and the setup says so.
- **PowerDNS is also offered there where Ubuntu 24.04 offers it:** on
  Server → DNS and peer servers for a server that has no DNS server yet, as
  the backup DNS server in the first setup, and on a server that joins
  another by code. On Ubuntu 24.04 a server's own DNS server in the first
  setup stays BIND.
- **A PHP version from the vendor's repository that needs a newer system
  library** (`libpcre2-8-0`) says so in the install confirmation before
  anything is installed: one sentence says that this library, which other
  programs use too, is updated from that repository from then on.

### First setup of one server

- **A server set up on its own no longer shows a paired server's fields.**
  Its DNS step can be continued, also after the setup was left and opened
  again, and every sentence speaks of this server's two names, never of a
  backup DNS server.
- **When a certificate cannot be issued, the setup names the real cause:**
  "point the name to this server" only when the certificate authority's own
  answer says the name has no address or no valid one; a failed CAA lookup
  and a DNSSEC failure have sentences of their own.
- **An installed program that takes a role's place (Exim, which blocks
  mail) is named in the roles and components steps** with what it blocks
  and the command the server's owner runs to remove it, with what that
  command also deletes. The panel never removes it, and the step notices the
  removal by itself.
- **The ready page names the webmail address step** when webmail was
  installed without an address of its own, with the way to its settings.
- **When the plan cannot be made because the server's check refused a system
  tool or file,** the setup says so with the reason, instead of a general
  error.
- **A new server installs the newest signed webmail** (Roundcube) of its
  line, verified with Roundcube's signing key; when that cannot be fetched
  or verified, the pinned release is installed after its checksum is
  checked.
- **PHP installed in the first setup, or from Components without a chosen
  version on a server without PHP, brings the extensions a chosen version
  gets** (the MySQL and PostgreSQL drivers among them), so an application
  that uses MySQL installs without a further step in Components.
- **The first press of Start is no longer lost on a small server.** The
  server checks the plan once more before the setup begins; on a small
  machine that took almost twenty seconds, the page stopped waiting at
  twenty, nothing was started, and the page said that nothing needed to be
  done. A start that reached the server now runs to its end whatever the
  page does, and stays one start. The page waits longer, says that the
  server received the start and is preparing it, and, when the server has
  no setup for it, says so and names the press that continues.

### Mail signing on a new server

- **A new server signs its outgoing mail.** The OpenDKIM package's own,
  unchanged configuration file is no longer taken for one changed by the
  server's owner: CelikPanel puts its own text in place and keeps the
  original beside it as `/etc/opendkim.conf.package-original`. A file the
  owner changed is still kept.
- **When a kept file cannot sign mail for this server's Postfix,** Problems
  now says that outgoing mail leaves without a DKIM signature, instead of
  saying that the file was changed by hand.

### An FTP server installed before CelikPanel

- **An FTP server (vsftpd) whose files are still the package's own** is no
  longer reported as "configured by hand". At the next save of a site's file
  access or an FTP login, CelikPanel puts its FTP-over-TLS configuration in
  place and keeps the originals beside it as `.package-original`.
- **When CelikPanel takes such an FTP server over** (at a save of a site's
  file access, or when an FTP login is added, changed or removed), **it
  opens FTP's ports in the server's firewall,** as an install from
  Components does. If that fails, the file access card or the FTP login
  screen says so, with who acts and the next step. An FTP server with the
  owner's own configuration opens no port.

### Site certificates and the server's mail name

- **A site's certificate is requested without the server's own mail name,**
  the panel's name and webmail's name, which have certificates of their own;
  a request that named it failed before.
- **The SSL page says that the server's own mail name is covered by the
  server's mail certificate,** with that certificate's state, and no longer
  offers to add it to the site's certificate.

### The SSH setting on the Security page

- **The Security page can read again whether passwords can sign in over
  SSH.** CelikPanel writes its SSH file for file access owned by root, and an
  earlier one of its own is set to root at the Agent's start, without
  touching its content or restarting SSH.

### Node.js downloads are checked against the publisher's signature

- **A Node.js release is installed only when the signature on Node.js's
  checksum list verifies** with a key of Node.js's releasers that the panel
  carries, and the archive matches that list. Otherwise nothing is installed
  and nothing else is tried.
- **The three newest long-term lines are offered** (today 26, 24 and 22).
  Line 20 is no longer offered: its newest release was signed with a key
  that Node.js has revoked.

### What one site can see of another

- **A site's own PHP, programs and scheduled tasks no longer see other
  customers' processes, accounts or mailbox lists,** and no longer see other
  sites' folders or names in the server's mount table.
- **What the panel itself runs with a site's account** (a MariaDB import,
  restore or move, an application install, PHP's own checks) now sees no
  more than that site's scheduled task, runs inside that site's own memory,
  process and network limits, and leaves nothing running behind. A database
  import, restore or move and PHP's own checks have no IP network (a
  database is reached over its local socket); the install step of an
  application on a site whose PHP or program runs in a service of its own
  has that service's network and rules, because an install can need to
  fetch parts of the application.
- **A site account's SSH and SFTP sign-in sessions run within the site's
  limits** (memory, processes and processor): a budget of their own beside
  the site's programs, not added to it. A `systemctl set-property` of the
  server's owner on the account's `user-<uid>.slice` decides over
  CelikPanel's numbers, and the Agent's journal names it when it reads the
  unit back.
- **A database file that is imported can start no program on the server.**
- **A site's programs, PHP and scheduled tasks, and what the panel runs with
  the site's account, open only internet and local sockets, whichever way
  they ask,** and get no io_uring: a program that asks for it is told it is
  not permitted, and Node.js goes on without it.
- **A site's scheduled task runs in a closed view:** its `/tmp` and
  `/var/tmp` are its own and are emptied when a run ends, it does not see the
  server's mail, web or name server settings and logs, and where systemd can
  enforce it, it cannot listen on a port.
- **Postfix's mailbox and forwarding lists** can be read only by root and
  Postfix.
- **A running site program keeps its own short list of accounts after an
  account change.** A site's program reads a short copy of the server's
  account lists: its own account and the system's, not the other
  customers'. Adding or removing any account on the server (a site, an FTP
  or SFTP login, SSH switched on or off for a site) replaced those lists,
  and every running site program read the full lists from then until its
  next start. CelikPanel now puts each running program's short copy back by
  itself: at once after its own account changes, when anyone else replaces
  the lists, at the Agent's start and every ten minutes. When a copy cannot
  be put back for more than ten minutes, Problems now names the programs
  and says what the administrator does.

### Scheduled tasks

- **A percent sign in a task's command is an ordinary character,** so
  `date +%F` works as written.
- **A task added after the site moved to its own task units can be edited.**
- **A limit on tasks is said in words:** how many minutes must lie between
  two runs, or how many tasks a site may have.
- **A customer's or reseller's task output no longer shows the path of the
  task's script on the server.**
- **A removed task whose unit had failed leaves no failed unit behind,** and
  neither do the tasks of a deleted site.

### The application catalogue's current releases

- **The catalogue installs current releases:** PrestaShop 9.2.1, Nextcloud
  35.0.4, Drupal 11.5.0, Joomla 5.4.12 and MediaWiki 1.43.14.

### Small screen corrections

- **The SQLite page no longer refuses after the Agent was restarted.**
- **The ready page of a server whose own name cannot be told** gives a plain
  refusal and the next step, not an error page.
- **Components shows webmail's version,** and the two PHP database tools'
  rows only on a server where one of them is installed.
- **The line that the file system does not enforce disk limits is shown
  under Problems now only when a disk limit is set.**
- **A browser that blocks site data no longer shows an unexpected error**
  for the theme preference.
- **On a server with a licence file, a clock that is behind is compared with
  the date the file was signed,** and the message names what the
  administrator does.
- **Recent activity says that an install waiting for the administrator's
  confirmation is waiting,** not that it could not be installed.
- **A domain with DNS only is no longer listed under Problems as a site that
  failed to move into its limits,** and it is not moved. It is no longer
  reported there as a site outside the reach table either: it has no
  account and no program to keep apart.
- **Right after a panel update, Problems now no longer says that site
  programs lack a protection when CelikPanel has only not looked at them
  yet.** Such a line now says that CelikPanel has not checked them yet; it
  leaves by itself at the next check, within about an hour.
- **A site can be deleted on a server where file access was never saved.**
  Until SFTP or FTP had been saved for some site, a site's deletion stopped
  at its cleanup, at Retry too. A deletion that waits in this state
  finishes with Retry after the update.

### Signed zones and the switch to BIND with PowerDNS

- **A zone signed with DNSSEC stays changeable and deletable.** Before,
  signing answered with an error and left the zone unable to take any
  change, its deletion included. A signed zone is put in order again
  (PowerDNS's rectify) after each change, before the change is passed on.
- **The switch from PowerDNS to BIND is no longer refused because of side
  files beside PowerDNS's database:** CelikPanel's PowerDNS setting now
  keeps that database as one file. When such files really are in the way
  (left by an unfinished write), the screen says what happened, that
  nothing was changed, and what the server's owner does.
- **A zone deleted under PowerDNS no longer blocks the switch to BIND.**
  The record PowerDNS keeps of a finished deletion was counted as
  something the switch would leave behind, so the switch was refused for
  good once any zone had been deleted. When PowerDNS really serves a zone,
  record or key that CelikPanel did not publish, the refusal now says so
  and what the server's owner does.
- **A DNS server change that ended while the package manager was busy
  finishes its last step by itself.** That step opens DNS in the firewall
  and checks the components. Refused because the server was busy, it was
  not tried again: port 53 stayed closed from outside until the panel
  restarted, and a new change answered with a server error. CelikPanel now
  runs the step again once the server is free; the Authoritative DNS
  server card says that the change is done and what its last step waits
  for, and a new change started meanwhile is refused with that reason.

### Operations that wait now say why and go on by themselves

- **A domain or subdomain deletion that waits while the operating system
  installs or updates packages** says so, then finishes by itself once the
  server is free; pressing Retry meanwhile sends nothing again. A deletion
  whose answer was lost reads its result by itself. While a site is being
  deleted, Problems does not list it as a site outside its limits.
- **A MariaDB import or restore that the site's memory limit stopped says
  so in one sentence:** what became of the database (put back from the
  safety copy taken just before), who acts (the administrator, on the
  site's page or in its plan; a customer asks the provider) and the next
  step.
- **The update screen names what holds the package system** after five
  minutes: the periodic package list refresh (with the command that stops
  only that refresh), an automatic upgrade, PackageKit or a package command,
  and for how long.
- **A disk notice that is no longer true goes away** at the next read, after
  a limit is lifted or raised, and a notice names a built-in subscription in
  words, not as "Unlimited".

### Updates in a row

- **The database check of a returned update and the new version's start
  check read the database again** when it was changed while they read it,
  and a start check that refuses names which part it refused.
- **A returned update no longer leaves its update unit failed.**
- **An unreachable release server is named as such** (a name that does not
  resolve, no connection, a certificate problem or a server error), not as a
  signed-update trust problem. A release server that refuses the TLS
  connection is named as a TLS failure, not as unreachable.

### The daily virus-definition one-shot

- **Where CelikPanel's ClamAV runs its definition updater,** the
  distribution's one-shot updater is switched off, both its daily timer and
  its start at every boot, so it no longer fails beside it and no longer
  makes the updater fail at boot. An updater that a boot left failed is
  started again once. This happens when ClamAV is installed and at the
  Agent's start (after a boot, once the boot has finished), and the Agent's
  journal says so.

## What changes at the update from alpha.170

- **Sites' programs and PHP are restarted once,** a few minutes after
  the update, to receive the new protection: a short interruption per site.
  `@reboot` tasks are not run again. A program the server's owner changed by
  hand is left as it is and named under Problems now.
- **In a scheduled task's command a percent sign is now an ordinary
  character.** It no longer starts the task's standard input as in cron: a
  task that relied on that is edited once.
- **Scheduled tasks run in their closed view from their next run.** A task
  that kept files in `/tmp` between runs keeps them in the site's folder
  instead; a program that must listen on a port belongs under the site's
  Programs.
- **A MariaDB import or restore now counts against the site's own memory
  limit:** its client runs inside the site's limits (a static site without
  programs or tasks keeps the fixed limit named under Known limits). A file
  with one very large statement may stop where it ran before: the site's
  limit is raised, or the file is split. A PostgreSQL import or restore is
  sent by the Agent's own process and is bounded by no site limit.
- **What the panel runs with a site's account for a database (an import,
  restore or move) and PHP's own checks never have the IP network;** a
  database is reached over its local socket.
- **The sign-in sessions of every existing site account get the site's
  limits** after the update, with no action of the owner: CelikPanel writes
  one systemd file per site account,
  `/etc/systemd/system/user-<uid>.slice.d/40-celikpanel-site-limits.conf`.
  A session that is open keeps running and gets the numbers. Nothing is
  written on a server that cannot hold a site's limits.
- **A scheduled task can no longer run a 32-bit program.**
- **A site's programs, PHP and scheduled tasks get no io_uring.** Node.js
  asks for it, is told it is not permitted and goes on without it; a program
  that requires io_uring does not run.
- **Node.js line 20 is no longer offered.** An installed Node.js 20 keeps
  running and gets no newer patch from the panel.
- **Node.js is installed only when the publisher's signature verifies.**
- **An FTP server whose configuration files are still the package's own** is
  configured by CelikPanel at the next save of file access, which also opens
  FTP's ports in the server's firewall; the originals are kept beside them
  as `.package-original`.
- **An OpenDKIM file that is still the package's own** is replaced at the
  Agent's start, with the original kept as
  `/etc/opendkim.conf.package-original`, and a pending text of CelikPanel's
  left beside it is removed.
- **The virus-definition one-shot is switched off,** its daily timer and its
  start at boot, where CelikPanel's ClamAV runs its updater; an updater that
  had failed is started again.
- **A server where alpha.170 installed PowerDNS keeps working as it is.**
  A PowerDNS that CelikPanel installs from this release on has one more
  line in CelikPanel's setting file,
  `gsqlite3-pragma-journal-mode=DELETE`. The update does not rewrite that
  file: alpha.170's file stays, the panel goes on managing zones, records
  and DNSSEC with it, and Components → PowerDNS → Run auto-repair writes
  the new line and restarts PowerDNS when the server's owner chooses (see
  Known limits for the switch to BIND).
- **Three folders are mount points of their own:** `/run/celikpanel-sandbox`,
  `/run/celikpanel-ftp` and, on servers with file access,
  `/var/www/celikpanel/access`. Before you unmount `/var/www` or remove
  `/var/www/celikpanel`, run `umount -R /var/www/celikpanel/access`, as
  `docs/OWNER-INDEPENDENCE.md` says.
- **Where a server (an unusual container) does not let a command have a
  mount table of its own,** the panel does not run database imports, new PHP
  sites, PHP changes or application installs with a site's account until it
  can, and says why. Sites that run keep running.
- **The SSH file for file access and Postfix's mailbox lists** are set to
  their new owners at the Agent's start; nothing is restarted.

## What an update does NOT do

- **It does not reissue a certificate.**
- **It removes nothing:** no PHP database tool, no site, no database and no
  file of the server's owner.
- **It changes no licence and no right.**

## What this release does not change

- **Hosted workloads, DNS, mail, databases, scheduled jobs and certificate
  renewal run without the panel, as before.**
- **A configuration file the server's owner changed is kept,** and the panel
  says so.

## Known limits

- **A site's scheduled task can still confirm that a domain it guesses has a
  site on this server;** it cannot list the sites or read their folders.
- **A site program that the server's owner changed by hand, and the database
  tool's own service,** still see in their mount table the other sites'
  folders that are bound while they run.
- **In PostgreSQL every database user can read the names of the server's
  other database users and databases,** not their data.
- **Scheduled tasks of different sites share the server's `/dev/shm`.**
- **A site certificate issued before this release with the server's own mail
  name keeps that name until "Reissue certificate"** is pressed on the site's SSL page;
  until then its renewal can fail for that name, and the SSL page says so.
- **A static site without scheduled tasks or programs runs its MariaDB
  imports within a fixed limit** of 2304 MiB of memory and 32 processes, not
  within its own limit; imports for several domains without hosting at once
  have no common limit.
- **On a server that cannot hold a site's limits (an unusual container),**
  what the panel runs with a site's account runs without those limits and
  without the network block; Problems now says that the server cannot hold
  site limits.
- **A PostgreSQL import or restore is sent by the Agent itself:** a file
  with one very large statement is held in the Agent's own memory, bounded
  only by the server's memory.
- **When a site's memory limit stops a database load during a site copy, a
  database copy, a WordPress tool or an account brought in with Import,**
  the answer is still a short technical line, not a plain sentence.
- **A site account's SSH and SFTP sessions get the site's limits, not the
  closed view and system-call rules** of the site's programs and tasks.
- **When a site account's sessions use every process its limit allows,** a
  new SSH or SFTP sign-in is accepted and then cut, and no screen says why;
  the server's owner ends the account's sessions with
  `loginctl terminate-user <account>`.
- **If the server starts refusing the panel's steps with a site's account in
  the seconds of a MariaDB import,** the database can be left empty; the
  safety copy taken before the import is kept and brings it back.
- **A scheduled task that starts at boot before any site's program** can see
  in its mount table a file-access view that is mounted in that moment.
- **On a server updated from alpha.170, save each site's file access once:**
  until then its view is mounted at boot the earlier way.
- **If CelikPanel's sandbox helper is stopped at one exact moment,** some
  site folders can stay hidden until the server restarts; Problems now names
  them.
- **A site whose account the server's owner names in his own
  `/etc/cron.allow` stays on the system's cron,** and its jobs run outside
  the site's limits and view.
- **A task with a percent sign that the administrator puts back into the
  system's cron** (undoing the move to task units) is read the cron way
  there again.
- **If a customer names an additional login exactly like a group of the
  system** (for example `ssl-cert`), sites show that group's files with its
  number instead of its name.
- **When the server's owner hands Postfix's mail to OpenDKIM another way than
  CelikPanel's** (his own socket, for example), Problems now can say that
  mail leaves unsigned although it is signed.
- **A package's own OpenDKIM or FTP file copied back unchanged is replaced
  again** by CelikPanel; to keep the package's text, change it in at least
  one place.
- **Only Exim gets a removal command in the first setup.** Another installed
  program that blocks a choice is named with what it blocks, without a
  command.
- **A certificate stop of any other cause** is said in the first setup as
  not known, with the log to read.
- **The mail setup window outside the first setup** still says only that the
  plan could not be made when the server's check refuses a system tool.
- **The e-mail of a disk notice** still names the subscription by its stored
  name.
- **While a server still runs alpha.170,** its update screen says that an
  unreachable release server is a trust problem; this release names the true
  cause from then on.
- **The closed panel's page** still explains a clock set back with the words
  for a licence check, also for a licence file.
- **After ClamAV is removed,** the one-shot definition updater that
  CelikPanel switched off stays off where the server's owner kept its
  package; the Agent's journal names the command that turns it on again.
- **If ClamAV's definition updater fails again for another cause,** the
  Agent's journal says so once and no screen names it; it is started again
  at the Agent's next start.
- **On a server where alpha.170 installed PowerDNS, the switch from
  PowerDNS to BIND is refused until PowerDNS's settings are this
  release's:** the screen says so and names Components → PowerDNS → Run
  auto-repair, which writes them and restarts PowerDNS. On a server that is
  one of a main and backup DNS pair that repair is not offered, and the
  screen says that the switch is not possible there in this release;
  everything else keeps working.
- **Between an account change and the moment a running site program's short
  copy of the account lists is back** (tens of milliseconds with a few
  sites, a few hundred on a small, busy server, longer on a server with
  many sites), a program of a site that reads in
  a loop can read every account's name and home folder on the server,
  never their files. A site's own panel user can cause such a change, for
  example by adding and removing an FTP login. While the Agent is stopped,
  a running program reads the full lists after an account change until its
  next start.
- **When the switch to BIND is refused because of side files beside
  PowerDNS's database,** the DNS server card shows the reason in English;
  the refusal itself is shown in the panel's language.
- **A DNS server change on Server → DNS and peer servers that another
  package task blocks** (right after the first setup, for example) is
  refused with the words that the change was not committed, not that the
  server was busy; start it again once that task has ended.
- **A server whose DNS server is BIND cannot be changed to PowerDNS from
  Server → DNS and peer servers,** on any system: the screen says so and
  BIND keeps serving. A server that should run PowerDNS chooses it in the
  first setup.
- **The switch from PowerDNS to BIND is refused while any zone is signed
  with DNSSEC,** and the panel cannot switch DNSSEC off for a zone. The
  screen says that a zone uses DNSSEC, without naming the zone. PowerDNS
  keeps answering.
- **A record change made while the operating system installs or updates
  packages** answers that it was saved but could not be published, and
  asks to retry; CelikPanel publishes it by itself once the server is free.
- **In the first setup, while the last part of the DNS step waits for the
  package manager,** the page says that the step's result is being
  confirmed, not what it waits for; the step finishes by itself.
- **On Ubuntu 26.04, `libpcre2-8-0` stays at the vendor's version when the
  vendor's PHP repository is switched off later,** and is not updated until
  Ubuntu's own version is newer.
- **A task that is still running when it is removed is not stopped;** if it
  then fails, the server lists its unit as failed until
  `systemctl reset-failed` is run.
- **Arch Linux is experimental:** this release was not tried on it.
- **Limits named in the notes of earlier releases** and not fixed since stay
  as those notes say.

## Checked by tests

Every change carries its own tests on Linux: the site view of programs, PHP,
tasks and steps; the mount table; the steps' limits, network and leftovers;
the database client that starts no program; the Node.js signature and keys;
the OpenDKIM and FTP package files; the certificate names; the first setup
of one server; the waiting operations; the update checks; the
virus-definition one-shot; the sessions' limits; the import's memory
sentence; PowerDNS's signed zones and its setting file in both forms; the
PHP extensions, the FTP ports and the removed tasks' units; the running
programs' account lists after an account change; the first setup's PowerDNS
rule for each system and Ubuntu's build rule; the sites the reach table is
made from; the DNS server change's last step after a busy server and a
deleted zone's record at the switch to BIND; a site's deletion with no file
access folder; a start that outlives its request. The whole Agent and Panel test
runs, the site's tests and the web tests ran on the release's tree.

## Checked in the lab

Three runs on real systems on 17 and 18 December 2026: virtual machines with
2 GB of memory, Debian 13 and Ubuntu 26.04.1, with a lab portal, a lab
licence and a lab certificate authority. The first two used earlier builds
of this release and found the defects these notes name as corrected; the
third walked those corrections on the code of this release.

In the third run a new Ubuntu 26.04.1 server was installed with the owner's
one command (about a minute) and set up as one server with PowerDNS 5.0.2 as
its own DNS server and with mail: the setup began at the first press of
Start and finished its twenty steps in under seven minutes with nothing done
by hand; port 53 answered from outside over UDP and TCP, mail left signed
and no unit had failed. A start whose answer was lost, pressed again and
reloaded stayed one setup; a start that never reached the server was said as
such, with the press that continues on the screen, in English and Turkish. A
hosted domain was deleted in twelve seconds on that server, where file
access had never been saved. A zone was deleted under PowerDNS, added and
deleted again, and the change to BIND then went through in 33 seconds with
every kept zone answering. A Debian 13 server was installed with alpha.170,
set up with BIND and mail, and updated to this release from the panel's own
update screen: the sites answered, mail left signed, Problems now showed
only what was true in the minutes after the update, a domain kept with DNS
only was named nowhere in it, and a hosted domain was deleted afterwards.
PowerDNS was installed from Server → DNS and peer servers on Debian 13 while
a package installation held the server: the card said that the change was
done and what its last step waited for, a second change was refused with
that reason, and port 53 opened from outside by itself within a minute of
the server being free, also when the panel's service was restarted
meanwhile.

In the first two runs: a Debian 13 server updated from alpha.170 and
restarted, with its sites, signed mail, an import, FTP's ports and the virus
definitions; a running site's own account lists after an account change on
both systems, with the dangerous steps and the owner's mounts; the sessions'
limits; the dialog of the vendor's PHP repository; PowerDNS installed from
Server → DNS and peer servers on both systems, zones signed and records
changed while every name kept answering; a server that served PowerDNS under
alpha.170, updated, put right with Run auto-repair and changed to BIND;
a new Ubuntu 26.04.1 server set up with BIND and mail; with PowerDNS from
the first setup also WordPress with a certificate, a signed zone, a restart
and an update between two builds; a setup started while the package manager
was busy, which waited and then finished; a draft for two servers, which
refused PowerDNS as the main server on Ubuntu; and a new Debian 13 server
set up with PowerDNS 4.9.

Not checked: two servers as a pair; a licence from the licence service and a
certificate from a public authority (the lab's own stood in for both);
Ubuntu 24.04, Ubuntu 22.04 and Debian 12 with this release; Arch Linux; the
line that says CelikPanel has not checked the site programs yet (that state
did not occur in the third run); a deletion that waited under alpha.170 and
is finished with Retry after the update; the refusal for a zone that
PowerDNS serves and CelikPanel did not publish; a server with more than a
few sites.
