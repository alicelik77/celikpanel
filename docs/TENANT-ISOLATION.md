# Tenant isolation: files, links, names and mail signing

*20 November 2026 · In source and component-tested. The link rule was also
run against Debian 13's own nginx 1.26.3 binary in a private test folder. The
lab round on Debian 13 and Ubuntu 24.04 with two customers is still open
(steps at the end).*

Turkish: [TENANT-ISOLATION.tr.md](TENANT-ISOLATION.tr.md).

The owner's rule of 20 November 2026: only the administrator has root. A
reseller or customer must not read, change or even list what belongs to
another customer or to the server. This page covers what CelikPanel does
about a customer reading another customer's files through the web server,
and about a site account learning which other sites are hosted.

## 1. Links in a site's folder

**The problem.** nginx's worker reads every site's files through the web
server's group (`www-data`, `nginx` or `http`): each site home is
`<site account>:<web group> 0750`. Before this change, a link a customer put
in their own folder (with a scheduled task, SFTP, PHP's `symlink()` or a
Node.js site) was followed by nginx to any file that group can read: another
site's configuration file with its database password, or the secrets of
webmail and the database tools. nginx's default is `disable_symlinks off`.

**What CelikPanel writes now.** Every server block that serves a site's files
(PHP and static sites, a Node.js site's `public/` folder, with their
password-protected folders, error pages and the certificate check location
inside them) has

```nginx
disable_symlinks if_not_owner;
```

nginx then follows a link only when the link and the file or folder it points
to have the same owner. There is no `from=` part on purpose: with
`from=<document root>` nginx does not check the document root itself, and the
site's account owns its home, so it can replace `public_html` with a link to
another site's folder. Without `from=` the whole path is checked.

Source: nginx documentation, `disable_symlinks` (ngx_http_core_module,
<https://nginx.org/en/docs/http/ngx_http_core_module.html#disable_symlinks>,
read 20 November 2026). The directive exists since nginx 1.1.15, so Debian 13
(1.26) and Ubuntu 24.04 (1.24) both have it; the distribution configuration
matrix checks the rendered file with each release's own `nginx -t`. "Parameters
`on` and `if_not_owner` add a processing overhead": each component of the path
is opened (O_PATH) and its owner compared, a few system calls per request.

Measured with Debian 13's nginx 1.26.3 binary on a private test tree (two
sites owned by different accounts):

| Request | Before | Now |
|---|---|---|
| A link in site A to a file of site B | 200, B's file | 404 (403 without `try_files`) |
| A link in site A to a root-owned shared file | 200 | 404 |
| A link in site A to A's own file | 200 | 200 |
| Site A's `public_html` replaced by a link to B's folder | 200 | 404 (403); with `from=` naming the document root's path, 200 |
| A's `public_html` is a link to another folder of A (a deployment layout) | 200 | 200 |

**What changes for a legitimate site.** A link to the site's own file or folder
keeps working. A link to a file owned by another account or by root (for
example a shared library under `/usr/share`) is no longer served: copy the
file into the site instead. Files a backup restores keep working: restore
gives the restored links to the site's account.

**How a person learns why a link stopped working (D-024).** nginx writes the
reason to the site's error log: `openat() "<path>" failed (40: Too many
levels of symbolic links)`. Hosting → Logs → Error log shows these lines with
one plain sentence above them: what the line means and what to do.

**The owner's own rule is kept (D-022).** When the server owner set
`disable_symlinks` for a site himself (a file in
`/etc/nginx/celikpanel-sites.d/<domain>/`, a site setting file he edited, or the
administrator's additional directives), CelikPanel leaves its own line out: nginx refuses the directive
twice in one block, and the owner's choice stands.

**Existing sites.** At the Panel's start after the update every site's vhost
is rendered again. A vhost that is still CelikPanel's unchanged text gets the
new line. A vhost the owner edited is kept as it is, with CelikPanel's new text
beside it in `<file>.celikpanel-pending` and the site listed in Hosting →
Configuration; the owner decides when to take it (D-031).

Webmail's and the database tools' vhosts are not changed: their folders are
package files that only root can change, so no customer can put a link there.
The validation-only blocks (`mail.<domain>`, the mail set-up names) serve only
the certificate check from a root-owned folder.

## 2. Additional nginx directives of resellers and customers

Only when the administrator offers them and the plan includes them. These are
now refused for a reseller's or customer's text (the administrator's text is
not limited):

| Directive | Why |
|---|---|
| `disable_symlinks` | it would lift the link rule above in a location |
| `autoindex`, `random_index` | nginx's documentation: they ignore `disable_symlinks`, so through a link they would list another site's folder |
| `xslt_stylesheet` | nginx's master process reads the file as root whenever it loads its configuration |
| `fastcgi_param` / `scgi_param` / `uwsgi_param` `PHP_VALUE` or `PHP_ADMIN_VALUE` | php-fpm applies them as php.ini settings for the request, so they could lift the plan's PHP limits ([php.net, FPM configuration](https://www.php.net/manual/en/install.fpm.configuration.php); php-src `sapi/fpm/fpm/fpm_main.c` reads exactly these two) |

`auth_basic_user_file` stays allowed for a file inside the site's home. The
Agent now also proves, before it writes the text, that the file is a regular
file reached from `/` without any link (openat2 with RESOLVE_NO_SYMLINKS);
before, the check was only on the path's letters. A file that becomes a link
later is refused at the next render of the site. The Protected folders feature
needs none of this.

A text saved before the update that the new rules refuse is not used any
more: at the next render CelikPanel removes its own copy of it (a copy the
owner edited is kept), and the Web server screen says which line is no longer
allowed. Nothing else of the site changes.

## 3. What a site account can learn about other sites

- **Per-site configuration files.** The vhosts, CelikPanel's include files of
  each site (`/etc/nginx/celikpanel-managed.d/<domain>/`) and the PHP-FPM pools
  are written `0640` now (root and the Agent's group, `celikpanel`), no longer
  `0644`. nginx's and PHP-FPM's master processes read their configuration as
  root. systemd units stay `0644`: systemd tells every local user a unit's
  settings over D-Bus anyway.
- **The hosting base.** `/var/www/celikpanel` and its `sites` folder are
  `0711`: every account passes through them, only root lists them. A site's
  home is `sites/<domain>` (D-053), so an account outside a sandbox can tell
  whether a folder for a given domain name exists by trying to enter it. That
  reveals nothing the name service does not already publish (every hosted
  domain answers in DNS) and nothing `/etc/passwd` does not already list (the
  site account's name is made from the domain); the home itself stays
  `<site account>:<web group> 0750`.
- **Additional logins (FTP/SFTP).** A name that is in use gets one answer,
  "the name … cannot be used on this server", whatever holds it (another
  subscription's login, a system account or group).

**Existing servers.** The Agent corrects modes once, at its first start after
the update, before it serves anything: CelikPanel's own unchanged files still
at `0644` become `0640`; the hosting base at `0755` becomes `0711`. The `sites`
folder is made `root:root 0711` whenever a site is laid out and never was
`0755`. Any other mode is the owner's choice and is kept, and the
Agent's journal says so (`tenant file modes: kept …`). A receipt
(`/var/lib/celikpanel-agent-private/tenant-file-modes-v1.done`) records that
it ran, so a mode the owner sets later is never changed back. Undo for an
owner who wants the old modes: `chmod 0644` on the files, `chmod 0755` on the
hosting base; CelikPanel keeps a file's mode on every later rewrite.

**Still visible, and why.** `/etc/passwd` lists every site account, and the
account name is made from the domain; directory names in `/etc/nginx` and
`/var/log/nginx`, and every process with its command line in `/proc`. These
need the changes in section 4.

**From a site's own units (R4b, 16 December 2026).** Inside every unit that
runs a site's code (programs, Python apps, service apps, Node.js sites, a
site's own PHP service, their build, install and tool steps, and scheduled
tasks) `/etc/passwd` and `/etc/group` are a filtered copy with the system's
accounts and the site's own only, and nginx's files, the logs, the mail maps,
the zone files, the unit files and the system bus are hidden; a scheduled
task sees only its own account's processes
([SITE-SANDBOX.md](SITE-SANDBOX.md) §2.3). The site's SSH, SFTP and FTP
sessions and a site's PHP in the shared pool of earlier releases are not
such units and keep the view described above.

**The mount table (R4c, 17 December 2026).** The folders below which sites'
folders are bound (`/run/celikpanel-sandbox`, one bind per running site unit;
`/run/celikpanel-ftp`, the logins' jails; `/var/www/celikpanel/access`, the
file-access views, only on a server with file access) are each a mount point of its
own, shared in a peer group of its own, made so by the sandbox helper before
every bind and by the Agent, and every unit above hides all three, which
unmounts its copy of each folder's mount, so a bind made later has nothing to
land on in it. A site's unit therefore reads from the kernel's mount table
(`/proc/self/mountinfo`) its own folder and no other site's folder name
(domain), neither of a site whose program or PHP started before it nor of one
that started after; the owner's own mounts and unmounts still reach every
unit, and a site's bind leaves every other service when the site stops
([SITE-SANDBOX.md](SITE-SANDBOX.md) §1a, §2.3). A scheduled task cannot list
or read the other sites' folders, as before (the sites' folder is `0711`).

**After an account change (R7, 17 December 2026).** Making or removing any
account replaces `/etc/passwd` and `/etc/group` by rename, which took the
filtered copy away from every running site unit: from then until its next
start a site's code read every customer's account name and folder again.
Now the Agent binds each running unit's copy back inside that unit, read-only,
and reads it back: at once after its own account and package commands,
before the operation answers; when its watch on `/etc` sees the files
replaced by anyone; and at its start and every ten minutes. It never enters
the server's own mount namespace (a unit's root helpers run there while it
starts or stops), never a process still running as root, and never a
namespace where the mount the file lies on is still a peer of the
server's, so that the repair cannot reach the server's own files by mount
propagation either; a repair is refused when any of this cannot be told.
Should a mount of the repair's own ever lie on the server's own files all
the same (told by its file system and its source below the views' folder,
or by being systemd's node for hidden files, not by when it appeared), the Agent takes it off as soon as a pass looks:
at once during a repair, or at the next pass's start when a check after a
repair could not be made or the Agent started again; it then switches the
repair off and names it as critical in Problems now. A mount that is not
CelikPanel's (the owner's) is never taken off, also not one above the
repair's; the journal names it once in each of the server's two mount
tables. A bind of systemd's hidden-file node, or of a file from inside the
views' folder, on one of those files is taken for the repair's, whoever
made it (see SITE-SANDBOX.md §2.4). What remains
is the instant between the rename and the repair: tens of milliseconds with
the watch, measured with one to four site accounts; it grows with the
number of sites when every view changes, because each pass first writes the
views again. It is not a rare accident: a site's own panel user can cause
it at will (FTP or SFTP logins added and removed, SSH switched on and off),
and a process of that site reading in a loop can read the whole real
`/etc/passwd` during it (every account's name, uid and home folder, never
their files). While the Agent is stopped, a running unit reads the real
files until its next start ([SITE-SANDBOX.md](SITE-SANDBOX.md) §2.4).

## 3a. What a new PHP site's PHP can reach (2 December 2026)

*Tested as components only, not yet proven on a real system; the check on Debian 13 and
Ubuntu 24.04 has not been made yet.* A PHP site created from this release on runs its PHP in a
service of its own, `celikphp-<id>`, as the site's account, in the site's slice and the site
sandbox ([SITE-SANDBOX.md](SITE-SANDBOX.md) §10). Existing sites keep the shared pool; this
release does not move them.

**It can no longer:**

- see other sites' files: the hosting tree is an empty read-only tmpfs with only the site's own
  home bound back in;
- read another site's PHP configuration (`/etc/celikpanel-php/<id>.conf` is `root:<site
  group> 0640`, readable by that site's group only; the folder is `root:root 0711`, so it can be
  passed and not listed);
- connect to another site's PHP socket: `/run/celikphp/<id>/php.sock` is `0660` with an access
  rule for the web server's account only, its folder cannot be listed, and the shared
  `/run/php` and `/run/php-fpm` are hidden;
- replace its own socket with a link to another pool's socket (webmail's, the database tools',
  an earlier-form site's) so that nginx, which follows the path, runs the site's file as another
  account: the master listens in the account's folder `/run/celikphp/<id>/fpm`, which nginx
  never uses. Before each start a root step of the unit makes that folder, empties what was left
  there without following links and gives it to the account. Once the master listens, the unit's root step gives that folder to `root:root
  0711` (so the site's account cannot change what is there between the check and the
  publication; what the boundary rests on is the published name in root's folder, which the
  account can neither rename nor replace), checks it without
  following links (exactly one entry, `php.sock`, a socket of the site's account whose listener
  is the service's main process) and only then publishes that same socket as a hard link
  `/run/celikphp/<id>/php.sock` in root's folder, the path nginx uses; a refused step publishes
  nothing, and every stop removes the published name. Root's own readers check the published
  path before they connect ([SITE-SANDBOX.md](SITE-SANDBOX.md) §10);
- read the properties of the server's units (a tool step's command line among them) through
  the system bus: `/run/dbus` is hidden from it and from its tool steps;
- reach the panel's folders, `/root` or the mail spool;
- gain privileges or capabilities, or use the debug, mount and raw I/O system calls;
- listen on a port (`SocketBindDeny=any`, where the kernel enforces it);
- send mail on port 25 (the SMTP block of SITE-SANDBOX.md §3);
- reach the cloud metadata addresses.

**It still can:** connect to services on this server itself and to their sockets that are not hidden: the
web server, the databases, the mail sign-in ports, DNS, the site's own programs, what the server's owner
has opened and local sockets its account may open, each asking for its own sign-in where it has one;
while websites are not yet limited in what they may reach on this server (Problems now says so to the server's administrator, from the panel's first step a few minutes after the update), also
everything else that listens there, Redis or Memcached if installed, other sites' programs and CelikPanel's
own port included (the reach table, "What a site may reach on its own server" below). It reaches outside
addresses too (mail through an outside provider on 587 or 465 included). Not this server's own ports 465
and 587: traffic to an address configured on one of this server's interfaces leaves through the loopback
interface, where those two ports are refused to a site's code unless the exception for CelikPanel's own
mail submission services is written (the mail rule of SITE-SANDBOX.md §3). Since R4b its `/etc/passwd` and
`/etc/group` hold only the system's accounts and its own, and `/etc/nginx` and `/var/log` are hidden from it
(section 3); other accounts' processes are hidden from it (`ProtectProc=invisible`, systemd 247 and later).

**The panel's own steps for such a site** (2 December 2026, tested as components only): an application
catalogue's installer, the steps after it and its removal, and the WordPress tools' inventory,
file copies, database step and maintenance switch run as `celiktool-<id>` with exactly this
sandbox, in the site's slice, plus an empty read-only view of the panel's tool folders with only
the named files bound back ([SITE-SANDBOX.md](SITE-SANDBOX.md) §10.1). Before, they ran as the
site's account outside any sandbox, so an installer or WordPress's own database step ran code
the site controls with more reach than the site's PHP has. A site in the earlier form (its PHP
in the shared pool) runs these steps with the earlier runners, as its account outside any
sandbox.

What else holds for those steps (corrected after two independent reviews, 3 December 2026):

- the database user and the administrator's e-mail address of a catalogue installer travel on
  standard input with the passwords, not on the command line every local account can read;
- the folders of a step's fixed files are checked (root's, not writable by others, no link)
  before a file of theirs is written or used;
- a step keeps its account's supplementary groups (systemd offers no way to drop them): the only
  one CelikPanel gives a site account is `celikpanel-site`, sshd's marker, which opens no file;
  a group the owner adds to a site's account by hand carries over into the site's steps and its
  PHP service;
- a site's deletion stops its running step first, and no step of a site being deleted starts;
- the MariaDB client that loads a dump (restore, copy, import) runs with `--sandbox
  --local-infile=0`, so a `LOAD DATA LOCAL INFILE` line cannot read a file the account can
  read.

## 3b. A site's folder is named after its domain (13 December 2026)

*In source with component tests; the check on Debian 13 and Ubuntu 24.04 is open
([DECISIONS.md](DECISIONS.md) D-053).* A site's home is `/var/www/celikpanel/sites/<domain>`,
no longer `subscriptions/<subscription number>/sites/<domain number>`.

- **Where the name comes from.** The Panel reads the name from its own database row for the
  domain that passed the request's ownership check; the text of a request never names a folder.
  The Agent accepts a name only when it already equals its own canonical form and refuses
  anything else with a typed answer; it never repairs a name. A request that acts on a site's
  folder and carries no name is refused.
- **Why the name is safe as a folder name.** Canonical: lower case, no trailing dot, only
  letters, digits, hyphens and dots, so it has no `/`, no `..` and no leading dot, and it cannot
  meet the WordPress staging folders (`.wordpress-stage-*`, root's, `0700`). Unique: the Panel's
  database holds one row per name, case ignored. Never renamed: nothing in CelikPanel renames a
  domain, so a site moved to another account keeps its folder.
- **The walls.** Every check that compared a path with the two numbers now compares it with the
  home derived from the name, and each has a test that fails when the check is removed or
  loosened: a stored or sent document root must equal `sites/<name>/public_html`; an account's
  home must be exactly `sites/<name>` (site account names are not one-to-one: `my-shop.com` and
  `my.shop.com` give the same account name, so the home is the proof); "is this a site's
  account" accepts exactly `sites/<valid canonical name>`, nothing below or beside it; the
  sandbox helper's walk is the hosting base (root's) → `sites` (root's) → the home (the site's
  account), without links; file access, the additional logins' folders, the File manager's and
  the import's roots, the WordPress folders, the site's usage count and creation's refusal of an
  existing home all start at that same home.
- **One root-owned level fewer.** The earlier path had two root-owned folders between the base
  and the home (`subscriptions` and `subscriptions/<n>/sites`); now `sites` is the only one. It
  is `root:root 0711`, and the walk refuses it otherwise, so no account can create, rename or
  replace a folder in it. The second level separated nothing by itself: the walk proves every
  step, and the sites of one subscription shared it anyway.
- **What still uses numbers.** The certificate check folder, the backup store and its records,
  unit names, sockets, the traffic log, database names and the `subscription=` key of the file
  access record. None of them is a site's home.
- **A folder left by an earlier site.** A domain deleted and added again meets the same folder.
  Adding the name is refused while that folder or the site's account is still there: the
  administrator reads the folder and what to do; a customer or a reseller reads that the provider
  puts it right, without a path.
- **The disk count.** A subscription's use is the sum over the homes of the sites the Panel names.
  A home that is missing is reported, the measurement is then partial, and a partial measurement
  under the limit lifts nothing.
- **Servers with the earlier layout.** None is converted: an update stops, unchanged, while
  `/var/www/celikpanel/subscriptions` has any entry.
- **The home's mark (14 December 2026).** A name-keyed folder could let a request meant for one
  site reach a later site of the same name. CreateSite marks the home right after making it with
  the root-only extended attribute `trusted.celikpanel.site` (the domain's id and the creation
  request's identity); the site's account owns the home but cannot read, set, change or remove
  the mark (a test plays the account on one thread of the test and gets "no such attribute" and
  "operation not permitted"). Every removal of a home proves the mark: a creation's compensation
  removes only a home that carries its own creation identity, never anything of the name when
  there is no home; a person's deletion removes only a home that carries the domain's id. A home
  marked for another site is left, and the administrator reads it. A person's deletion of a site
  whose folder exists without the mark, or whose mark cannot be read, is refused before anything
  of the site is closed or removed: the Panel asks the Agent to check it before the deletion
  starts, the site still answers and the administrator reads which folder to move out of the sites
  folder before deleting again (last fix round). File access and the
  queued database-password change compare the request's domain id with the mark; the Panel reads
  the domain's row again by id before every queued, retried or resumed step that sends a name.
  Each check has a test that fails when it is removed (D-053, amendment of 14 December 2026).
- **Every step of a site proves the mark (14 December 2026, last fix round).** Every Agent step
  that reads or writes in a site's home, its logs or its staging, or changes the site's account,
  services or scheduled tasks, and is given the site's name, first proves that the home carries
  the mark of the request's domain id; a home that is absent, unmarked, unreadable or marked for
  another id is refused with a typed answer before anything is read or written, and an id of 0 or
  less is refused too. A step and a deletion of the same site exclude each other (one lock per
  domain id). A deletion never waits behind a running step: the check before it tries once, the
  deletion itself for a few seconds, and when a step of the site still runs nothing is changed and
  the person reads that another task of the site runs and to wait; inside a started deletion that
  is the website stage's own stop and "Retry this deletion" goes on. Later steps of the site never
  queue behind a deletion that waits. The few steps that do not prove it are listed in `cmd/agent/site_step_proof_linux_test.go`
  with their reasons, and a test fails when a new step of a site is in neither list. The Panel
  reads the domain's row by id right before such a step and sends nothing when the row no longer
  has the name and the subscription the operation started with. Domain ids are never reused
  (`domains.id` is `AUTOINCREMENT`); the one case in which an id could come back is the Panel's
  database restored from an older copy, and then the Agent's mark still holds the id of the site
  that made the folder.
- **A deletion closes sign-in first (14 December 2026, last fix round).** Before anything of the
  account is removed, its sign-in is closed (the account locked and expired, its file access line
  and its additional logins' passwords taken away), then every process of the account is ended
  through a descriptor of it and proved gone; the access folder, the account and the home go only
  after that. Right before the account is removed, the home's top folder is made root's and closed,
  so a home that stays is never reachable by a later account that gets the same uid; the home goes
  only when the account is gone, and one that cannot be removed stays root's and closed. A process
  that cannot be ended stops the deletion with its own reason, and the administrator reads the
  account and how to see and end what still runs. Since the lab fix round of 15 December 2026 (a
  new SFTP session was accepted 0.66 s after a deletion began) the closing of sign-in is the first
  step after the proof of the site's folder and the closing of its tool steps, before the web
  server file and every slower step.
- **No depth at which removal or counting gives up; a count that cannot finish restricts.** A
  removal or a disk count of a tree an account can write to walks it by descriptor with a verified
  chain of the folders it is in; a tree larger than one pass is removed over several. A start
  folder's temporary folder is counted with the site's disk use; one that holds too many entries to
  count keeps the subscription's uploads restricted until what is not needed there is deleted. A
  count made while the account moves files about in that folder can miss them (review SF1, 14
  December 2026).
- **A file system that cannot hold the mark** refuses the site's creation with its own answer:
  the administrator reads that the sites folder must be on a file system that keeps extended
  attributes (ext4, XFS or Btrfs); a customer or a reseller reads that the provider puts the
  server right. "Nothing was created" is said only after the take-back was confirmed.

## 4. Open (proposals, not built)

- The database tool's instance keeps its own hidden-paths list: it shows
  in its mount table the sites' binds and the logins' jails, those that
  existed at its start and later ones (R4c). A site unit written by
  alpha.170 that the site view step has not brought to this release's form
  yet, or one the owner changed, shows the binds that existed at its start
  and later ones, as under alpha.170 (SITE-SANDBOX.md §2.3).
- A scheduled task's `/dev/shm` is the server's shared one (SITE-SANDBOX.md
  §9.2).

- One group per site for nginx instead of the web server's group on every
  home, so a link is not the only thing between sites.
- `/proc` mounted with `hidepid`, with a group for monitoring.
- Each existing site's PHP in the same systemd sandbox as programs. New PHP
  sites have it since 2 December 2026 (section 3a); existing sites stay in
  the shared PHP-FPM pool. Scheduled tasks have it
  since S4 R2b.
- Site accounts named by id rather than by domain.
- Postfix's maps `vmailbox`, `virtual` and `vmailbox_domains` and their
  index are `root:postfix 0640` since R4b (16 December 2026): the Agent
  writes them so and corrects existing ones at its start; Postfix's
  processes open them when they start (before they give up root) and start
  over to open a changed one; the group `postfix` reads them either way.
  Still open: the
  autoresponder's transport map (`/etc/postfix/celikpanel_transport`) stays
  `0644` and names the mailboxes with an autoresponder; delivery,
  forwarding and sign-in with the new modes need the real-system check of
  SITE-SANDBOX.md §2.3.

Closed by R4c3 (17 December 2026): what CelikPanel itself runs with a
site's account outside a unit (a database load, an application's install
steps, the mkdir, rm and mv of an app's folder, a service app's shell steps,
a WordPress tool of a site in the earlier PHP form) runs in a mount
namespace of its own in which nothing is mounted below
`/run/celikpanel-sandbox`, `/run/celikpanel-ftp` and
`/var/www/celikpanel/access`, each that exists made a mount point of its
own, shared in a peer group of its own, before the start (the views' folder
only on a server with file access), so a site's PHP or task that reads such a
process's mount table finds no other site there, neither a bind made before
the command started nor one made while it runs; where the kernel refuses
that namespace, or a folder cannot be made a mount point of its own, nothing
is run (SITE-SANDBOX.md §2.3).

Closed by R4c6 (17 December 2026): such a step's view of the files is never
wider than a scheduled task's view of the same site (its limits, network and
ports were, until R4c8: below). A site's PHP or task runs with the
same account and could follow `/proc/<pid>/root` of the step's command out of
its own sandbox (the server's `/proc/1/mountinfo`, the whole `/etc/passwd`,
what its unit hides, a write into the server's `/var/tmp`; the R4c5
re-read's N1 and N2, N2 already in alpha.170). Now the step builds the
task's view in its own namespace before it changes to the account, from the
one source (`sitesandbox.TaskDirectives`): the one hidden-paths list closed,
the account's own copy of `/etc/passwd` and `/etc/group`, `/tmp` and
`/var/tmp` its own, a `/proc` of its own that shows only the account's
processes; it reads that back and runs nothing where a part is missing, and
before the command starts it is not visible to the account at all
(SITE-SANDBOX.md §2.3, measured). Where a server refuses the step, these
stop on that server with the server's whole line as the administrator's
prerequisite, in English and Turkish: database imports, restores and moves;
application installs and removals; new sites whose PHP runs in a service of
their own; a site's PHP settings and the PHP version switch; a WordPress tool
of a site in the earlier PHP form. Sites that run keep running and nothing
is changed.

Closed by R4c8 (17 December 2026): a file loaded into a database starts no
program, and a step is never more than a task in limits and network either.
The R4c7 re-read found that MariaDB's `--sandbox` still allows `edit`
(`\e`), which started an editor that read the rest of the customer's file as
keystrokes (`:!<command>` ran as the site's account). The client's
environment now always has `TMPDIR=/nonexistent`, `EDITOR=/bin/false` and
`VISUAL=/bin/false`, so `\e` ends with an error (every client command
measured with the Debian 13 client: no other starts a program or writes a
file; `connect <db> <host>` opens a connection to port 3306 of a host). On a
server that holds a site's limits every step runs in a transient scope of its
own that the step joins and proves itself: in the site's slice (its memory,
CPU and process limits), or for an account without one in a fixed scope with
limits of its own, with no IP network and, where systemd enforces it, no
port, NoNewPrivileges set, and nothing left behind after the step
(SITE-SANDBOX.md §2.3). Since R4c10 (17 December 2026) the step's command
also has a scheduled task's address-family rule on every server (a `socket()`
call of a family outside `AF_UNIX`, `AF_INET`, `AF_INET6` and `AF_NETLINK`
fails as in a task; the R4c9 re-read's N1), so the step is no longer wider
than a task in the kinds of socket it may open. Since R4c12 (17 December 2026)
a task's unit carries `SystemCallArchitectures=native` and the step's filter
ends a call the same way (SIGSYS): a 32-bit x86 call, through which a 64-bit
process opened those families in a task and in the step alike, no longer goes
around the rule, and a task cannot run a 32-bit program. An io_uring socket
request (`IORING_OP_SOCKET`) is no `socket()` call and the rule does not see
it; since R5a (17 December 2026) io_uring is closed in every unit that runs a site's code and in the step: every
such unit (its programs, its own PHP service, its tool steps, builds
and installs, and its tasks) and the step's filter answer `io_uring_setup`,
`io_uring_enter` and `io_uring_register` with "Operation not permitted", so
that way round is closed too (measured, families 0 to 46). On a server that cannot hold a site's limits the
step runs without a scope, as before. Still open: such a server; the other
doors the R4c7 re-read named (F4, F5, F8) and a load that a site's small
memory limit now stops, which needs the real-system check.

## 5. Lab steps (Debian 13 and Ubuntu 24.04, two customers A and B)

1. Before the update: A adds a scheduled task
   `ln -s <B's home>/public_html/<a file> <A's document root>/x.txt`;
   `curl https://a.test/x.txt` serves B's file. Note `stat -c '%a %n'` of
   `/etc/nginx/sites-available/*.conf`, `/etc/php/*/fpm/pool.d/*.conf`,
   `/var/www/celikpanel` and `/var/www/celikpanel/sites`.
2. The owner updates the panel from its own update screen.
3. `curl https://a.test/x.txt` is refused (404); A's error log shows the
   line and the Logs screen the sentence. A link to A's own file is served.
4. A replaces its `public_html` with a link to B's `public_html`: refused.
5. Sites, PHP, webmail, phpMyAdmin/phpPgAdmin, a password-protected folder,
   a custom error page and `certbot renew --dry-run` still work.
6. The modes from step 1 are now `640`/`711`; a mode the owner had changed
   before the update is unchanged; the Agent's journal lists both.
7. A, with the directives right: `location /x/ { disable_symlinks off; }`,
   `autoindex on;`, `fastcgi_param PHP_ADMIN_VALUE "memory_limit=-1";` and an
   `auth_basic_user_file` that is a link are each refused with a plain reason.
8. A adds an additional login named like one of B's: the answer does not say
   whose it is.

## 6. Mail is signed only for the sender's own domain

*20 November 2026, corrected 21 November 2026 after the independent review of
the release candidate · In source and component-tested; the distribution
configuration matrix checks CelikPanel's `opendkim.conf` with each release's
own OpenDKIM, asks it (with `miltertest`, Debian and Ubuntu) which domain it
signs each test message for, and runs CelikPanel's own decisions against each
release's real `postconf` and `opendkim -n`. The lab round is open (steps
below).*

**The problem.** OpenDKIM signed every message whose `From:` named a hosted
domain, when the client was authenticated or connected from the server
itself, and it was on every smtpd, port 25 included. A mailbox could send
mail with another customer's address in `From:`, and a website's code could
hand a message to port 25 over loopback; either left this server with that
customer's DKIM signature, so receivers took it as genuine.

**What CelikPanel sets now.**

- `SenderMacro {auth_authen}` in `opendkim.conf`: OpenDKIM chooses the signing
  key by the SASL login, not by the `From:` header. Sources: opendkim.conf(5)
  "SenderMacro: Use the milter macro string to determine the sender of the
  message"; `opendkim.c` (2.11.0, `mlfi_eoh`): a non-empty macro value is the
  address looked up in the signing table, an empty one falls back to `From:`;
  Postfix sends `{auth_authen}` with MAIL FROM (`postconf -d
  milter_mail_macros`). Submission (587/465) requires a login, and on this
  server a login is the mailbox's full address, so submitted mail is signed
  for the login's own domain or not at all. The envelope sender
  (`{mail_addr}`) was not used: Postfix skips `reject_sender_login_mismatch`
  for the null sender (`smtpd_check.c`), and an empty value would fall back
  to `From:`.
- The smtpd that receives mail on port 25 (`smtp/inet`, or `smtpd/pass`
  behind postscreen) gets its own `-o smtpd_milters=`: `main.cf`'s list as it
  is at every Panel start, the server owner's own filters included, with only
  OpenDKIM left out (joined by commas: `master.cf` takes no spaces there).
  Nothing that arrives on port 25, from outside or from a site over loopback,
  is signed by this server. The setting is removed again at the next Panel
  start or mail filter step (a component installed or removed) after
  OpenDKIM is no longer set up (its unit or its `opendkim.conf` gone) or
  `main.cf`'s list names no OpenDKIM; no component or button removes
  OpenDKIM by itself. CelikPanel recognises its own value by a record of what
  it wrote (`/var/lib/celikpanel-agent-private/mail-port25-milters.json`);
  without that record (22 November 2026), by its content: a value equal to
  `main.cf`'s list without OpenDKIM, or one made only of entries a CelikPanel
  release writes. A value written for an earlier list is then kept as the
  owner's (it leaves OpenDKIM out; a filter added later does not reach port
  25 until the owner removes it with `postconf -PX smtp/inet/smtpd_milters`
  and restarts the panel). `main.cf` keeps OpenDKIM, so submission, smtps and
  any smtpd the owner added keep it.
- OpenDKIM's address is recognised in `main.cf`'s list in every spelling
  Postfix accepts for the same endpoint (22 November 2026). Postfix takes the
  transport `inet` by exact comparison (`src/milter/milter8.c`,
  `milter8_connect`) and parses the rest with `host_port(buf, &host,
  "localhost", &port, NULL)` (`src/util/inet_connect.c`, `src/util/host_port.c`):
  `[host]:port` (host may be `IPv6:addr`), `host:port` split at the last
  colon, an empty host meaning `localhost`, or a bare port; names and
  addresses are resolved. Accepted: `inet:127.0.0.1:8891`,
  `inet:[127.0.0.1]:8891`, `inet:localhost:8891`, `inet:[localhost]:8891`,
  `inet::8891`, `inet:8891`, `inet:[IPv6:::ffff:127.0.0.1]:8891`,
  `inet:::ffff:127.0.0.1:8891`, any case of the host name, leading zeros of
  the port. Not taken for OpenDKIM: another address (`::1` is another
  endpoint), a service name instead of the number, a `unix:` socket.
- Where `main.cf`'s list names its filters through a `$variable` or a `{ }`
  group, CelikPanel cannot read it entry by entry, so it changes nothing on
  port 25 (22 November 2026). Where its own earlier value is on a port-25
  entry, that value stays in force: it leaves OpenDKIM out, but also every
  filter added to the list since; it is not removed, because port 25 would
  then follow a list that may name OpenDKIM. The state is
  `port25_variable_own`. Where there is no such value, port 25 follows the
  list and may still be signed: `port25_variable`. Problems now words each
  with the step (write the filters into `smtpd_milters` by name and restart
  the panel), never with the words of an entry the owner changed by hand.

**What keeps being signed, and by which identity.**

| Mail | Who hands it over | Signed for |
|---|---|---|
| A mail program or webmail over 587/465; a site's code or plugin with a mailbox login | the SASL login | the login's own domain |
| Out-of-office replies | Dovecot's Sieve, as `vmail`, through `sendmail` | its `From:`: the mailbox's own address, or an additional address forwarded to the mailbox from a domain of the same account, checked when the reply is saved, at every start, every hour, and right after every change of who holds a name or where an address goes (below); for the seconds between such a change and the rewrite, or while a rewrite cannot be made (Problems now), the earlier reply can still answer |
| The panel's notices (invitations, password mail) | the Agent, as `root`, through `sendmail` | `no-reply@` of the owner's main domain |
| Cron and system mail of the server | `root`, through `sendmail` | their `From:` domain (the server's own name) |
| Forwarders, catch-alls, "keep a copy and forward" | Postfix's virtual aliases, inside the queue of the message that arrived on port 25 | not signed; the original signature passes through untouched |
| A site's `mail()` or `sendmail` | refused (`authorized_submit_users = root, vmail`, alpha.125) | — |
| Mail a site hands to port 25 without a login | — | not signed |

Mail handed over on the server without a login has no login, so OpenDKIM
signs it by its `From:`. Who can make the server do that (21 November 2026):

- Customers cannot supply a Sieve script of their own: no ManageSieve listener
  is installed (Debian's and Ubuntu's `dovecot-managesieved` is not one of the
  packages CelikPanel installs), webmail has no filter plugin, the maildirs
  belong to `vmail`, and the reply's settings are fields the Agent renders,
  never script text. The only script CelikPanel writes is the out-of-office
  reply (Sieve `vacation`, `date`, `relational`).
- The reply's `From:` is the mailbox's address or the additional address the
  incoming message named (Pigeonhole's `vacation :addresses`). Since this
  correction an additional address must be forwarded to the mailbox from a
  domain of the same account; the Panel checks it from its records and the
  Agent again from the server's own alias map, and the refusal says only that
  the address is not one of the mailbox's own. Pigeonhole's
  `sieve_vacation_use_original_recipient` stays off, so the original
  recipient of a forwarded copy never becomes the `From:`. Replies saved
  before are rendered again without other addresses at the first start after
  the update; the reply's window says once which addresses were removed, and
  it is audited.
- 22 November 2026 (second review): the same check and rewrite runs right
  after, and inside, every operation that changes who holds a name or where
  an address delivers: a subscription transfer, a domain deletion (after its
  mail step), a domain added (also by an import), a forwarder or catch-all
  added, changed or removed (also by an import), a mailbox added (also by an
  import); and every hour, as a net for anything else. Each mailbox is
  checked under the Panel's mail lock with its row read again, so a
  customer's save of the same reply and the rewrite never overwrite each
  other. A rewrite the Agent cannot make (no answer, another build, Dovecot
  stopped, a refusal) turns the reply off where that can be applied (turning
  a reply off needs neither Dovecot running nor the addresses checked); the
  window then says it was turned off and that saving it turns it back on.
  Where even that cannot be applied, the foreign address stays active:
  Problems now shows one line per mailbox (`mail_autoresponder_foreign`,
  administrator, with the step: the Agent does not answer, is another
  version, or refused), the window says so, and it is tried again at every
  start and every hour until done. After a normal update the Agent is never
  the earlier build at the Panel's first start: `update.sh` installs and
  verifies both binaries, starts the Agent and waits for it before it starts
  the Panel.
- Forwarders never pass `sendmail` or OpenDKIM again: an outside message with
  a forged `From:` sent to a forwarding address is not signed here.
- Where `authorized_submit_users` is not limited to `root` and `vmail` (the
  owner's own value, or the change put back), programs of sites can send mail
  signed for any hosted domain. Signing is then not reported as in place:
  Problems now says so with the line to set, and nothing is changed in the
  owner's file.

A mailbox cannot send as an alias domain today (its envelope sender must be
its own address), so nothing of that changes.

**Arriving mail.** OpenDKIM still runs in sign-and-verify mode, but it is no
longer on port 25, so it no longer checks the signatures of arriving mail or
adds its `Authentication-Results` line to it. Rspamd, where installed, keeps
checking DKIM (and DMARC) of arriving mail for its spam score; spamass-milter
scores signatures only where SpamAssassin's DKIM plugin runs; with no spam
filter nothing on this server checks them. Nothing of CelikPanel reads the
`Authentication-Results` line.

**OpenDKIM without the option.** `SenderMacro` is compiled in only when a
distribution enables it. Measured in the packages on 20 November 2026:
Debian 11, 12 and 13 and Ubuntu's 2.11.0 builds (24.04: `2.11.0~beta2-9build4`)
have it; Arch Linux's `opendkim 2.11.0beta2-2` has neither it nor Lua. The
Agent asks the installed OpenDKIM first (`opendkim -n` on a file with only that
line); where it does not know it, CelikPanel keeps the earlier configuration,
port 25 is still closed to signing, and Problems now says that mail sent with
a mailbox's password is still signed by its `From:` there (a known limit).
An owner's `opendkim.conf` on such a system is kept and nothing is put beside
it: the server owner is never told to add a line his OpenDKIM refuses.

**Existing servers.** At every Panel start (the same mail repair step as the
Dovecot drop-in and the submission chroot), in this order:

1. The milter lists: `main.cf` first (where the lists are CelikPanel's,
   `milter_default_action = accept` with them), then the port-25 entries
   (`postconf -P`, or `-PX` to remove), then `postfix check` and a reload
   Postfix must verifiably take. If it does not, every setting written is put
   back exactly (a setting that was at Postfix's default is removed again, not
   written out) and Postfix reloaded with the earlier ones.
2. `opendkim.conf`: when it is exactly what an earlier release wrote,
   CelikPanel's new text is written beside it and checked with
   `opendkim -n`; the restart is recorded as owed; only then is the text
   renamed over the file and OpenDKIM restarted and verified. If OpenDKIM
   does not run with it, the earlier file is put back and OpenDKIM restarted
   with that. A restart recorded as owed by a start that was interrupted is
   made at the next start, even when the file is already CelikPanel's, and
   signing is not reported as in place until OpenDKIM is verified running.
   Setting up a domain's signing (`ConfigureDKIMSigning`) takes the same
   order since 22 November 2026: the tables first, then the new text beside
   the file and `opendkim -n`, the owed restart, the rename, and a restart
   that puts the earlier text back when OpenDKIM does not run with it.
   While OpenDKIM restarts, Postfix passes mail on unsigned where both lists
   are CelikPanel's (`milter_default_action = accept`, step 1). Where either
   list is the owner's, `accept` is not written, so his
   `milter_default_action` applies, or Postfix's default `tempfail`, and the
   panel's note says what it does: a sending mail server gets a temporary
   error and tries again by itself; a mail program on 587 shows its user an
   error and the person sends again.

**The owner's own settings (D-022).** An `opendkim.conf` the owner changed is
kept as he wrote it; CelikPanel's text is put beside it as
`opendkim.conf.celikpanel-pending`. Read as OpenDKIM reads it (one `Name
value` per line, names in any case, `#` a comment), a file of his that has
`SenderMacro {auth_authen}`, no other `SenderMacro` value and no `Include`
is in place: signing counts as bound, the other states are decided
normally, and the pending text is removed (alpha.143 lab, 22 November
2026). A milter list the owner wrote in `main.cf`
is kept, and port 25 follows it without OpenDKIM. His own `-o smtpd_milters`
on a port-25 entry is kept and, when it names OpenDKIM, reported. Every step
that can change OpenDKIM or the milters (the start, a component's install or
removal, the mail setup, DKIM signing) records the signing state, and an
answer that did not arrive is recorded as unknown. Problems now names the
file or setting and the server owner's concrete step; the line goes away when
a later step finds everything in place.

**The package's own file is not the owner's (bag 1, 16 December 2026).** A
newly installed server gets OpenDKIM from the distribution, and the package
ships its own `/etc/opendkim.conf`. From alpha.143 that file counted as the
owner's change and was kept, so a new server's mail left unsigned: on Debian
13 the package's file has OpenDKIM listen on a local socket, not where
Postfix hands it mail, and names no key. CelikPanel now asks the package
manager. A file whose bytes have the checksum the package manager recorded
for the package that owns it is the package's original: `dpkg-query -S` and
that package's `Conffiles` on Debian and Ubuntu, the package's `%BACKUP%`
record in pacman's local database on Arch. It is replaced the same way as
CelikPanel's earlier text: `opendkim -n`, the owed restart, the rename, and
a restart that puts the package's file back when OpenDKIM does not run with
CelikPanel's. Before the rename the package's bytes are copied once to
`/etc/opendkim.conf.package-original`, which is never overwritten. The owner
who wants the package's file in use copies it over `/etc/opendkim.conf`,
changes it in at least one place (an unchanged copy is the package's again
and the next panel start replaces it) and restarts OpenDKIM. When the package manager cannot say (the query fails,
there is no record, the file is diverted, the record is obsolete, another
package manager), the file is kept and reported as before. A pending text
goes when the file is replaced or already is CelikPanel's text. An owner's
file that does not have OpenDKIM listen at `inet:8891@127.0.0.1` with a
`KeyTable` and a `SigningTable` is reported as mail leaving unsigned, with
the server owner's step, not as mail that may still be signed for another
customer's domain.

Correction round after the independent review (16 December 2026): "mail
leaves unsigned" is said only when Postfix's `smtpd_milters`, the list
submission uses, names CelikPanel's OpenDKIM at `127.0.0.1:8891`. An owner who
runs OpenDKIM on his own socket with his own milter list naming it, or whose
lists cannot be read, keeps the earlier words, and a file with a `Mode`
without `s` is not judged. The package's file is replaced only while both
milter lists are CelikPanel's own (an empty list counts) or name
`127.0.0.1:8891`; when one is the owner's own and points elsewhere, the file is
kept and the note says it is the package's file. When a file named
`/etc/opendkim.conf.package-original` with other content is already there, it
is left as it is and the journal line says so.

**Lab steps** (the pair's main server hosts mail, on Debian 13 and on Ubuntu
24.04; a receiver inside the lab shows the `From:` and `DKIM-Signature: d=` of
each message):

1. Before the update, path a: with mailbox `anna@a.test`,
   `swaks --server <main>:587 --tls --auth-user anna@a.test --from anna@a.test --header 'From: ceo@b.test' --to <receiver>`:
   the receiver shows `d=b.test`. Path b: from a site of `a.test`, connect to
   127.0.0.1:25 and send `MAIL FROM:<x@b.test>`, `From: x@b.test` to a
   forwarder of `a.test` that points to the receiver: `d=b.test`. Out-of-office
   reply on `anna@a.test` with additional address `ceo@b.test` (customer B's
   domain): send in from outside with `To: ceo@b.test`: the reply shows
   `From: ceo@b.test`, `d=b.test`.
2. The owner updates the panel from its own update screen.
3. `/etc/opendkim.conf` has the SenderMacro line; `postconf -P smtp/inet/smtpd_milters`
   names only the spam filter (or nothing); `ls /var/lib/celikpanel-agent-private/opendkim-restart-owed`
   finds nothing.
4. Path a again: `d=a.test`. A login of a domain with no DKIM key: no
   signature (not the `From:` domain). The null sender with a login: `d=a.test`.
   Path b again, to 127.0.0.1:25 and to the public address: no signature.
5. Webmail with an identity of another domain: `d=` of the login's domain. A
   panel notice: `d=` of the owner's main domain. A message forwarded from
   outside with a forged `From:` of a hosted domain: delivered, no signature
   added.
6. The reply of step 1: the reply's window says once that `ceo@b.test` was
   removed; the audit log has the row; the same message again gets a reply
   from `anna@a.test` (or none, when it does not name the mailbox). Saving
   `ceo@b.test` again is refused with the neutral sentence.
7. `postconf -e 'authorized_submit_users = static:anyone'`, restart the panel:
   Problems now shows the line to set; `mail()` from a site with
   `From: ceo@b.test` leaves with `d=b.test` (what the line says). Set it back
   to `root, vmail`, restart: the line is gone.
8. The owner adds a filter to `main.cf` `smtpd_milters` (for example
   `inet:127.0.0.1:7777`), restart the panel: `postconf -P
   smtp/inet/smtpd_milters` names the spam filter and that filter, not
   OpenDKIM; Problems now shows no port-25 line. There is no component that
   removes OpenDKIM: as root, `systemctl disable --now opendkim` and move
   `/etc/opendkim.conf` aside (`mv /etc/opendkim.conf /root/`), then restart
   the panel: no CelikPanel `-o smtpd_milters` remains. Put the file back and
   restart the panel before the next steps.
9. Kill test: stop the Agent between the `opendkim.conf` rename and the
   restart (for example `systemctl kill -s KILL celikpanel-agent` while the
   start runs, with `strace` or a breakpoint), restart the panel: OpenDKIM is
   restarted, runs with SenderMacro (`/proc/<pid>` start time after the file's
   modification time), the record is gone.
10. With an owner-kept milter list and no `milter_default_action`, send mail
    over 587 during the reconcile restart: the mail program gets a temporary
    error and the person sends again; the panel's log of that start says so.
11. On a copy of the main server: edit `/etc/opendkim.conf` by hand, restart
    the panel: the file is unchanged, `opendkim.conf.celikpanel-pending` is
    beside it and starts under `opendkim -n -x`, Problems now names the file
    and the line, mail flows. Add `SenderMacro {auth_authen}` to the owner's
    file, `systemctl restart opendkim`, restart the panel: the line goes,
    `opendkim.conf.celikpanel-pending` is gone, the owner's file is
    unchanged (`sha256sum`), and with `authorized_submit_users =
    static:anyone` set, Problems now shows that state instead.

Added 22 November 2026 (second review of alpha.143):

12. Customer A holds `a.test` and `a2.test` in two subscriptions; forwarder
    `x@a2.test` → `anna@a.test`; reply on `anna@a.test` with additional
    address `x@a2.test`. Transfer the subscription of `a2.test` to customer
    B: before the transfer answers, the reply's window says `x@a2.test` was
    removed and the audit log has the row with `subscription_transfer`; a
    message from outside to `anna@a.test` with `To: x@a2.test` gets a reply
    from `anna@a.test`, never `From: x@a2.test`.
13. The same with the `a2.test` domain deleted instead (row with
    `domain_deleted`), and with the forwarder removed (row with
    `forwarding_changed`).
14. Stop Dovecot (`systemctl stop dovecot`), set a reply on `anna@a.test`
    naming `x@a2.test` again in the database (`email_autoresponders`), restart
    the panel: the reply is turned off, its window says so and that saving
    turns it back on. Then stop the Agent (`systemctl stop celikpanel-agent`)
    with the same row, restart the panel: Problems now shows "anna@a.test:
    the out-of-office reply still answers from a foreign address" with the
    Agent step; the reply's window names `x@a2.test`. Start the
    Agent and Dovecot, wait for the hourly round (or restart the panel): the
    line goes.
15. `postconf -e 'owner_milters = inet:127.0.0.1:8891, inet:127.0.0.1:11332, inet:127.0.0.1:7777'`
    and `postconf -e 'smtpd_milters = $owner_milters'`, restart the panel:
    `postconf -P smtp/inet/smtpd_milters` still shows CelikPanel's earlier
    value; Problems now says "Port 25 skips the filters added to main.cf
    since", never "changed by hand". On a copy without an earlier value:
    nothing is written for port 25 and Problems now says arriving mail may
    still be signed. Put the list back by name, restart: the line goes.
16. `postconf -e 'smtpd_milters = inet:[127.0.0.1]:8891, inet:127.0.0.1:7777'`,
    restart the panel: `postconf -P smtp/inet/smtpd_milters` names only
    `inet:127.0.0.1:7777`; port 25 mail of path b is not signed.
17. `sha256sum /etc/opendkim.conf`; hold port 8891 (`systemctl stop opendkim`,
    then `python3 -m http.server 8891 --bind 127.0.0.1`) and add a domain
    that gets a DKIM key: the domain's signing step reports OpenDKIM not
    running, `sha256sum` is unchanged, Problems now shows the signing
    failure line. Stop the program and restart the panel: the line goes.

Added 16 December 2026 (bag 1), on a newly installed server of each system
that hosts mail:

- `/etc/opendkim.conf` has `SenderMacro {auth_authen}`; `md5sum
  /etc/opendkim.conf.package-original` equals the checksum that `dpkg-query
  -W -f '${Conffiles}' opendkim` gives for `/etc/opendkim.conf`;
  `/etc/opendkim.conf.celikpanel-pending` does not exist; `ss -ltn` shows
  `127.0.0.1:8891`; a message from a mailbox of a hosted domain reaches the
  receiver with `DKIM-Signature: d=` of that domain; Problems now shows no
  signing line.
- `cp /etc/opendkim.conf.package-original /etc/opendkim.conf`, restart the
  panel: the file is CelikPanel's text again and the copy is unchanged
  (`sha256sum`).
- Replace `/etc/opendkim.conf` with the package's file plus one line of the
  owner's (for example `LogWhy yes`), restart OpenDKIM and the panel:
  the file is unchanged, the pending text is beside it, Problems now shows
  "Outgoing mail leaves without a DKIM signature" with the owner's step.
  Copy the pending text over the file, restart OpenDKIM and the panel: the
  line goes and `opendkim.conf.celikpanel-pending` is gone.
- Added in the correction round: the owner's own setup, OpenDKIM on
  `Socket local:/var/spool/postfix/opendkim/opendkim.sock` with CelikPanel's
  tables and `SenderMacro {auth_authen}`, and `postconf -e
  smtpd_milters=unix:opendkim/opendkim.sock
  non_smtpd_milters=unix:opendkim/opendkim.sock`; restart OpenDKIM, Postfix
  and the panel: a message from a mailbox arrives signed, Problems now shows
  no "Outgoing mail leaves without a DKIM signature" line.

The PostgreSQL databases made before alpha.141 (`docs/DATABASE-USERS.md`,
second review of the fix round), on the same servers, with customer A's
old database `a_shop` (owner `a_owner`, recorded reader `a_reader`) made by
alpha.140 or earlier and watched for a day:

18. A holds the database's row: `psql -U a_owner a_shop` then `BEGIN; GRANT
    CONNECT ON DATABASE a_shop TO a_reader;` and leaves the session open.
    The administrator presses Close: the answer comes within about 30
    seconds and says the database server did not close it, or its result
    is not known; the page never shows it closed without its Undo, and
    nothing is closed while the session is open
    (`SELECT datacl FROM pg_database WHERE datname = 'a_shop'` unchanged).
    `ps -ef | grep celikpanel-pgpublic` shows no client after the answer.
    A ends the session (`ROLLBACK;`); Read again: the page says what holds
    (open, with the failure and its time); Close again: closed, with Undo.
19. Undo, then repeat step 18 with the panel's own close: wait for the
    hourly round with the session open. The PostgreSQL page shows the
    database as open with "a close was sent and its result is not confirmed
    yet" or as a failed close, never as watched again, and no second close
    is sent at the next round (`journalctl -u celikpanel` shows one).
20. As `a_owner`: `ALTER DATABASE a_shop SET default_transaction_read_only =
    on; ALTER DATABASE a_shop SET role = 'a_owner'; ALTER DATABASE a_shop SET
    lock_timeout = '1ms';`. Read again: the database is read; Close: closed;
    Undo: open again. A backup and restore of `a_shop` from the domain page
    still works.
21. Stop the cluster for four hours (or, on a copy, make `a_shop` refuse
    every connection with `ALTER DATABASE a_shop ALLOW_CONNECTIONS false`,
    undone afterwards with `true`): the
    page shows "Could not be read now" with the reason; after the fourth
    hourly round Problems now and the alert mail list it as not readable,
    with the reason and the step. Start the cluster, Read again: the line
    goes.
22. Delete a database that has a record (`SELECT key FROM panel_settings
    WHERE key LIKE 'postgresql_public_v1:%'` before and after, read with
    python3's sqlite3 module): its record goes with it.
23. (alpha.143 lab corrections) After a round closed `a_shop` by itself,
    open the PostgreSQL page without pressing Read again: it shows the close
    (by CelikPanel, its time, Undo), never the database as open, and no
    finding ends in an empty colon.
24. As the administrator, `DROP ROLE a_reader` by hand (after `REASSIGN
    OWNED`/`DROP OWNED` in `a_shop`), then press Close on the Turkish page:
    the window says nothing was changed, why in Turkish, and the database
    server's own message quoted; never "not known"; the list's failed line
    says the same.
25. Undo a close: `datacl` is the default written out
    (`{=Tc/a_owner,a_owner=CTc/a_owner}` in some order); the database is
    listed under "Opened again by an administrator" without "changed
    outside CelikPanel".
26. A reply that named one foreign address says it in the singular, one
    with two in the plural (Turkish and English).

## 7. Side doors: the database tools, webmail, the stock PHP-FPM pool, `at` and site crontabs

*23 November 2026 · In source and component-tested; the access-control
list on webmail's tree was checked with real files, owners and access checks
on the test guest's ext4. The lab round on Debian 13 and Ubuntu 24.04 is
open (steps in the pull request).*

**The problem.** phpMyAdmin, phpPgAdmin and webmail (Roundcube) ran in the
distribution's stock PHP-FPM pool as the web server's account, whose group
reads every site's home; a fault in any of them read every site. The stock
pool stayed on even where nothing used it. A site's own code could plant
`at` jobs and crontab lines that run outside its limits, and nothing showed
them.

**What CelikPanel does once after each Panel start (the side doors step);
it then reads the states again, without changing anything, every hour and
after every move in a tool's Manage window:**

1. *Each tool on its own account.* `celikpanel-webmail`,
   `celikpanel-phpmyadmin` and `celikpanel-phppgadmin` (no login, no home, in
   no other group), each with its own pool on the PHP version it is bound to
   (`/etc/php/<v>/fpm/pool.d/celikpanel-<tool>.conf`; the socket is the web
   server's account's, 0660). The move is the verified step of the Manage
   window: own pool, nginx checked and reloaded, the tool must answer as
   itself, otherwise everything comes back. A configuration the owner
   changed is kept (D-022).
2. *Webmail's tree.* The root of `/var/lib/celikpanel-webmail` stays
   `root:<web group> 0750`, closed to others, as the install leaves it.
   Webmail's account alone gets through it, by one access-control-list
   entry, `user:celikpanel-webmail:--x`, set with `fsetxattr` on a
   descriptor opened without following any link (no dependency on the `acl`
   package). The web server reaches `public_html` (whose `plugins`, `skins`
   and `program/js` are links inside the tree) through the root's group.
   `db/`, `temp/` and `logs/` become the account's; `config/` becomes
   `root:<account> 0750`; a plugin configuration the web group read gets the
   account's group. No website account enters the tree on the file system,
   and webmail's local server answers only CelikPanel's own checks (see
   below). A file
   system that refuses access-control lists stops the move before anything
   changes: webmail stays on the web server's account, and Problems now says
   why and what the owner can do. Webmail's updates put the entry on the new
   tree before it is published.
3. *The stock pool* (`www.conf`) of each PHP version is turned off when it is
   the package's untouched file (dpkg's own MD5), no web server
   configuration that is loaded names its socket, and another pool remains.
   "Loaded" is nginx's effective configuration (`nginx -T`) and, only when
   the Apache program is installed, the Apache files Apache loads: every
   file under `/etc/apache2` outside the `*-available` folders, the enabled
   links, and what any of them includes. The PHP-FPM package's own
   `/etc/apache2/conf-available/php<v>-fpm.conf`, which nothing enables on a
   standard server, is not a user; an Apache include that cannot be followed
   (a variable, a continued line) is itself a user, named by its line. In
   what is loaded, any line outside a
   full-line comment that names the socket, a `unix:` path that reaches the
   same socket by another spelling or link (compared by device and inode) or
   cannot be followed at all, or a `*_pass` whose address is a variable,
   keeps the pool on. The one exception is CelikPanel's own reverse-proxy
   line `proxy_pass $celikpanel_upstream;` in a site file that carries
   CelikPanel's seal and is unchanged: that variable only ever holds
   `http(s)://host[:port]`. The pool is also kept, with the unit or line
   named, when an enabled or active Apache (`apache2`, or an `apache2@<name>`
   instance, whose `/etc/apache2-<name>` is read the same way) lets
   `.htaccess` files override anything in what it loads (`AllowOverride` or
   `AllowOverrideList` other than `None`); when an `httpd`, `lighttpd`,
   Caddy or OpenLiteSpeed unit is enabled or active (their configuration is
   not read); and when the units cannot be listed. Not looked at: programs
   that talk to the socket directly (a cron job that resets the opcode
   cache, a monitoring agent reading the pool's status page), a web server
   started outside systemd, and code `nginx -T` does not print (a Lua
   file). Where one of those uses the pool, the owner renames it back (see
   below); CelikPanel then leaves it on. So on a standard Debian 13 or Ubuntu
   24.04 server with nginx alone the pool is turned off once nothing of what
   is read points at it and a site or tool pool runs beside it. Turning off is a
   rename to `www.conf.off-by-celikpanel`, checked with `php-fpm -t` and a
   reload; a refusal puts it back. A version is
   never left without a pool: before its last other pool goes (a site
   deleted or moved, a tool moved or removed) the stock pool is put back.
   One host-wide lock covers every keep, write, remove, test and reload of
   a version's pools.
4. *`at`* is closed to website accounts: where the at package is installed
   and no `/etc/at.allow` exists, CelikPanel writes one listing every account
   that may use at today minus the website accounts (and every account that
   shares a website account's id). Pending at jobs of site accounts are
   listed (number, account, time), never removed.
5. *Site crontabs.* Lines not made in CelikPanel are marked on the site's
   Scheduled tasks list (Delete only; the administrator may Keep one) and
   counted in Problems now. The Agent refuses to edit or enable such a line
   until it is kept.

**What is kept on disk** (all root's, in `/var/lib/celikpanel-agent-private/`):

| File | Holds | Removed when |
|---|---|---|
| `php-tool-accounts.json` | a tool's failed move (version, reason) | the move succeeds |
| `php-tool-files-<tool>.json` | each changed path's owner, group, mode (special bits included), the root's access-control list, and what CelikPanel set | the tool answers on its own pool, or the undo is done |
| `stock-pools-off.json` | the versions CelikPanel turned off, and a turn-off begun and not finished | never as a file; a version's entry goes when it is put back |
| `at-allow.sha256` | the digest of CelikPanel's `/etc/at.allow`, or `pending <new> <earlier>` while it writes | never (it is how the owner's deletion is recognised) |
| `site-crontabs/<account>.json`, `site-crontabs/baseline-v1` | the digests of the crontab lines CelikPanel accounts for | the site account is deleted |

The Panel keeps its own records in its database: the side doors' last
answer, and the administrator's last "close it again" with its time (a run
a Panel restart cut is said as not known).

**How each step recovers.** Wherever the other order would make a power
loss look like the owner's doing, a record is written before the change it
describes: a tool's files before they change, the "turning off" mark of a
stock pool before its rename, the pending record of `at.allow` before the
file. A power loss in between then reads at the next start as CelikPanel's
unfinished step. The finished records come after the change they confirm
(a stock pool recorded off, `at.allow` recorded as CelikPanel's), and a
crontab change that adds a line writes the crontab first and its record
after, by design: a power loss in between shows the new line as not made in
CelikPanel, never hides one. A tool move cut
before nginx was switched is tried again, and its failure puts back what the
first attempt recorded; one cut after is reloaded once and asked again; a
tool that still does not answer is a Problems line (who acts, what to do).
The undo puts a path back only while it is exactly as CelikPanel set it; a
file the move itself created (phpMyAdmin's
`conf.d/celikpanel-own-account.php`) is removed while it still holds what
the move wrote; a path already gone has nothing to put back and is said so;
a path changed since is kept and named. A stock pool marked "turning off" is
finished (check and reload) or decided again; a refused turn-off renames the
pool back before the mark goes; a pool found renamed under CelikPanel's
name without its record is checked (`php-fpm -t` and a reload) before it is
recorded off. `at.allow` with a pending record is finished or written again.
A crontab change that removes a line writes the record without it first.
The hourly read takes the step's lock,
never replaces a newer answer, and calls a tool down only after two probes
in a row failed.

**How the owner undoes each thing without the panel (D-022).**

- The stock pool: rename `www.conf.off-by-celikpanel` back to `www.conf` and
  reload PHP-FPM. CelikPanel leaves it on and lists it; only the
  administrator's explicit "Turn it off again" (that one pool only) turns it
  off again.
- `at`: delete `/etc/at.allow`; `/etc/at.deny` applies again. CelikPanel does
  not write it again by itself; "Close again" (that file only) writes it
  anew.
- A crontab line: edit the crontab as root. Lines CelikPanel did not write
  are listed, never removed by it.
- Webmail's entry alone: `setfacl -x u:celikpanel-webmail /var/lib/celikpanel-webmail`
  (`getfacl` reads it). Webmail then cannot read its files; CelikPanel does
  not put the entry back by itself and says so; choosing webmail's PHP
  version in its Manage window puts it back.
- The tools back on the web server's account. The panel has no action for
  this (choosing a tool's PHP version keeps its own account); by hand, in
  this order, as root (`www-data` is the web server's group on Debian and
  Ubuntu; `<v>` each PHP version a tool runs on):
  1. Every switched-off stock pool back first, so the socket the tools go
     back to exists:
     `mv /etc/php/<v>/fpm/pool.d/www.conf.off-by-celikpanel /etc/php/<v>/fpm/pool.d/www.conf && systemctl reload php<v>-fpm`.
  2. The files back to the web server's group, as the install sets them
     (`applyRoundcubePermissions`; phpMyAdmin's two package files as the
     package leaves them):
     `chown -R root:www-data /var/lib/celikpanel-webmail`,
     `chmod 0750 /var/lib/celikpanel-webmail`,
     `chmod 0770 /var/lib/celikpanel-webmail/db /var/lib/celikpanel-webmail/temp /var/lib/celikpanel-webmail/logs`,
     `chmod -R g+rwX /var/lib/celikpanel-webmail/db /var/lib/celikpanel-webmail/temp /var/lib/celikpanel-webmail/logs`,
     `chmod 0640 /var/lib/celikpanel-webmail/config/config.inc.php`,
     `setfacl -x u:celikpanel-webmail /var/lib/celikpanel-webmail`;
     `rm /etc/phpmyadmin/conf.d/celikpanel-own-account.php`,
     `chgrp www-data /etc/phpmyadmin/config-db.php /var/lib/phpmyadmin/blowfish_secret.inc.php`.
  3. The web server back on the stock sockets, then checked and reloaded:
     `sed -i 's#php\([0-9.]*\)-fpm-celikpanel-[a-z]*\.sock#php\1-fpm.sock#g' /etc/nginx/conf.d/celikpanel-webmail.conf /etc/nginx/conf.d/celikpanel-dbtools.conf /etc/nginx/conf.d/celikpanel-webmail-*.conf`,
     then `nginx -t && systemctl reload nginx`.
  4. The tools' own pools removed: `rm /etc/php/<v>/fpm/pool.d/celikpanel-*.conf && systemctl reload php<v>-fpm`.
  5. Last, the accounts and their data folder:
     `userdel celikpanel-webmail; userdel celikpanel-phpmyadmin; userdel celikpanel-phppgadmin; rm -r /var/lib/celikpanel-php-tools`.
- **What is no longer kept up to date once the panel is gone:** `/etc/at.allow`
  stays as it was last written, so an account made later cannot use `at`
  until the owner adds it; and nothing keeps a PHP version from losing its
  last pool: with the stock pool switched off, removing a version's last
  other pool makes PHP-FPM refuse to start (rename the stock pool back
  first).

**Going back to the release before (alpha.146).** The automatic rollback of a
failed update happens only before the new panel is started (the new panel's
start check is within that time); none of these changes exist then, because
the side doors step runs about three minutes after the new panel's start.
From the new panel's start on, the update is carried to its end, not rolled
back. A completed update is not taken back by the product: the update writes
recovery material for its snapshot, and the release's `rollback.sh` refuses
such a snapshot before it stops anything, before the step as after it, with:
`!! a new rollback cannot reuse an earlier transaction's recovery material; preserve the snapshot and use a supported recovery plan`.
`sudo /usr/libexec/celikpanel/recovery recover` only finishes an interrupted
operation. What the administrator has instead is this release's own undo: a
switched-off stock pool goes back on by renaming it (above; CelikPanel then
leaves it on) and `at` is reopened by deleting `/etc/at.allow`; no panel
action puts the tools back on the web server's account (the hand steps above
have not been run in the lab).

For completeness only, what alpha.146 (as alpha.144 and alpha.145) would not
guard if it ran on a server where this change ran: it does not know a
tool's own socket, so it would not refuse removing the PHP version a tool
runs on, and the tools' Manage windows would show no PHP version; webmail's
own update would fail and put the old tree back (its new tree does not get
the account's entry and folders); deleting or moving the last site of a PHP
version whose stock pool is off would be refused (alpha.146 does not put the
stock pool back); the side doors' Problems now lines would not be shown.

**What a site account can still reach.** On the file system, nothing under
webmail's tree. The tools' sockets are the web server's (0660), and a site
account is not in that group; customers cannot write any `*_pass`
directive. A customer who names the stock socket in a harmless directive
keeps that pool on and gains nothing by it.

Webmail's server on the panel's local socket (`/run/celikpanel-webmail.sock`;
nginx creates a Unix listening socket with mode 0666, so every local account
can connect) answers, since alpha.145, only what CelikPanel itself asks:
`/webmail/` (Roundcube's entry point, the only PHP that runs there), the style
sheets under `/webmail/skins/` and CelikPanel's PHP check; everything else is
not found. With this change that PHP runs in webmail's own pool, under
webmail's own account. The database tools'
server on `127.0.0.1:8306` was reachable the same way by every local account
until slice C2 (below: since then it answers only the panel's key; a site's
account is refused there by the reach table as well, "What a site may reach
on its own server" below) and is,
through the tools' own door on port 1924 (since slice B1, below), by
every signed-in panel user who is not a team member: it gives
out the packages' own files (code, documentation, SQL samples; no secret)
and runs their `.php` files under the tools' own accounts; the tools' own
logins guard the databases.

## The sign-in proof is required (1 December 2026)

A browser sends the panel's cookies to every website or service on the
panel's host name, whatever its port. Since this change every request the
panel's port admits with the session cookie must also carry that session's
sign-in proof (`X-CelikPanel-Session-Proof`), a value only the panel's own
page keeps (its local storage, which belongs to the panel's exact scheme,
host and port) and that the panel hands out only with a new session
(`cmd/panel/signin_proof.go`, `proofRequired`). A request without it is
refused before anything is done or written.

**What a website or service on the panel's host name can no longer do.**
It receives the panel's cookies, but it cannot act in the panel with them:
every panel request with the cookie alone is refused, writes nothing (no
use is recorded, so it cannot keep a session from going idle; no session is
ended) and gets no proof. It cannot obtain a database tools pass (minted by
an `/api/` request that needs the proof). It cannot replace the person's
sign-in: a cookie it plants does not belong to the proof the person's page
holds and is refused (`SIGNIN_PROOF_MISMATCH`), so the person never works
inside another account.

**What it can still do.** Sign the person out: the sign-out is the one
request accepted without the proof (ending a session gains nothing), and
planting or flooding cookies evicts the panel's cookie. While a database
tool is open, reuse that tool's sign-in with the panel cookie and the tools
cookie together, only from the person's own network address (above). After
a direct jump from a release before alpha.152, the administrator sessions
that existed when the panel process whose own start wrote
`auth.signin_proof_since` started are carried, for one hour of that
process's running time (a suspended machine does not count the time it was
suspended; see `docs/RESILIENCE-CONTRACT.md`): within that hour such an
administrator's cookie alone can do anything that administrator can,
including creating lasting credentials (an API token, another
administrator account). A script running on the panel's own pages is not
defended against.

**Who is affected.** A page of this release always sends the proof. A
script that signs in with a password and then calls `/api/` with the cookie
must read `X-CelikPanel-Session-Proof` from the sign-in's answer and send it
with every request (`deploy/e2e/dns-pair-acceptance/panel_api.py` does). API
tokens and the remote DNS machine requests are not affected. Something
between the browser and the panel that removes the header on the way, from
the panel's answers or from the page's requests (a proxy or a security
program in front of the server, or one on the person's own network or
computer), stops the panel from being used through it, licence entry and
the panel's own update included: the page ends that sign-in and the
sign-in page says that whoever runs that thing lets the header through in
both directions, or the panel is opened directly, not through it.

## The database tools on their own door (30 November 2026)

**Before.** The panel served phpMyAdmin and phpPgAdmin on its own origin
through a proxy (`/dbtool/<tool>/`), under the panel's page policy. They
never rendered there (phpMyAdmin needs inline script, phpPgAdmin frames),
and a tool's content sat on the panel's origin.

**Now** (`cmd/panel/dbtool_gate.go`, `dbtool_pass.go`, `dbtool_listener.go`,
`dbtool_firewall.go`; the page's `web/src/lib/dbToolsOpen.ts` and
`components/DatabaseWebTools.tsx`):

- The panel process opens a second listener on port 1924 of its own listen
  address, with a handler of its own and the panel's certificate, once its
  startup gate is open (never in `--check-startup-readiness`). A port it
  cannot take is a Problems now line with one action: the panel itself on
  1924 (change the panel port), a Node.js site on 1924 (save that site's
  port again), another program (the server owner frees it, then Try again,
  which binds again inside the panel and changes nothing on the server). It
  never stops the panel, an update or its automatic return. A Node.js site
  whose recorded port is 1924 keeps it even while its program is stopped (a
  server start, its own restart or deploy, a crash): the panel asks for such
  a site before every bind and never takes the port; a check it cannot read
  (a busy database at the start) is a line of its own (Try again asks
  again), never a bind. What the panel cannot
  detect is a program it does not know about that uses 1924 and is stopped
  at that moment.
- **Open** asks `POST /api/v1/dbtools/<tool>/pass` (every gate of an `/api/`
  request; team members refused; the tool must be installed). The pass is 32
  random bytes, kept hashed in memory, single use, valid 60 seconds, bound
  to the panel session, the account, the tool and the host name; at most 5
  open per session. The page opens an empty window in the click, cuts its
  opener and sends it to `https://<host>:1924/.celikpanel/enter?t=…`.
- The door redeems a pass only with the panel session cookie of the same
  session, after the same admission as the panel's own requests (one
  function, `admitSessionCookie`), gives a tools session in its own cookie
  (`__Host-celikpanel_dbtool`, Secure, HttpOnly, SameSite=Strict, ends with
  the browser) and answers 303 to `/dbtool/<tool>/`. Every later request
  needs exactly one tools cookie and one panel session cookie of the
  session the tools session was made for, the client address of the
  redemption (IPv6 by /64), and passes the full admission again: a revoked,
  idle, suspended, unlicensed or refused session, an ended "Log in as" or a
  removed tool closes the tool at the next request. Which tool request is
  use of the panel session is said in the section on the idle setting below:
  before it every `POST` of a tool counted, and an open phpMyAdmin window kept a
  panel session alive past the idle setting (lab of alpha.153, 1 December
  2026). From
  another origin of the same site (a sibling
  host name, another port of this one) only a top-level navigation is
  taken; a path that path cleaning would change, or that carries an encoded
  dot, slash or backslash, is refused (404) before anything reaches a
  tool.
- No cookie crosses the door. Towards the tool the door drops the browser's
  whole `Cookie` header, `Authorization`, every `X-CelikPanel-*` header and
  the client's `X-Forwarded-*` and `Forwarded`, and sets
  `X-Forwarded-Proto: https` and one `X-Forwarded-For`; the tool receives
  only the cookies of its jar. From the tool no `Set-Cookie` reaches the
  browser: each goes into a jar the panel keeps in memory for that panel
  session and that tool (`dbtool_jar.go`; Path as RFC 6265 gives it, a
  deletion by `Max-Age=0`, a past `Expires` without `Max-Age` or an empty
  value honoured, a `Max-Age` above 0 winning over a past `Expires`; an
  answer that only deletes makes no jar; `Set-Cookie2` removed like
  `Set-Cookie`; at most 32 cookies and 16 KiB per jar, the oldest cookie
  going first, a cookie above 4 KiB not kept, 10 jars per account, that
  account's own least recently used going first, so one account cannot push
  other people's tool sign-ins out, and 1000 jars in all, the least
  recently used going first; never logged). Pressing Open again finds the same jar. A jar
  ends with its panel session however it ends (sign-out, password or
  two-step change, "Log in as" and Return, the 24-hour end, idle), when the
  tool is removed, and with the panel process. From the tool the door also
  removes `Clear-Site-Data`, `X-CelikPanel-*` and `Service-Worker-Allowed`,
  and adds its own policy (a second `Content-Security-Policy`, frames and
  forms only from the tools' origin, `X-Frame-Options: SAMEORIGIN`, COOP and
  CORP `same-origin`, `nosniff`, `no-referrer`, HSTS). `/api/` there is 404,
  another host name 421, and anything without a tools session gets one small
  page that says where to open the tools from.
- On the panel's own port `/dbtool/` is a redirect to the Databases page that
  reads no cookie; the panel's pages carry `Cross-Origin-Opener-Policy:
  same-origin`.
- Both tools ask CelikPanel's firewall for TCP 1924 while one is installed
  and the door can use the port: not while the panel itself, a Node.js
  site or another program holds it, the site check cannot be read or the
  panel runs without HTTPS - otherwise whatever holds the port would be
  reachable from the internet directly, past a site's web server, its
  certificate and its suspension. When such a conflict is recorded and the
  firewall still lets 1924 in, the conflict's own line says so and offers
  Close port 1924 (the same firewall update, which now leaves 1924 out).
  A server that had a tool before gets one sync at least three minutes after
  the panel's start, on a quiet server, when the firewall is on, 1924 is not
  applied and everything else in the firewall is CelikPanel's own rules, so
  the sync changes that one port; it happens at most once per installation
  (the `panel_settings` row `dbtools.firewall_opened`), and from then on a
  missing 1924 is the owner's to open. When anything else differs, or after
  that once, or on a failure, Problems now has one line with Open the port
  (the same firewall update an install makes); when the row could not be
  read or written the line says that the panel could not record an opening
  and so did not open the port by itself. The line goes as soon as a read
  of the firewall (Problems now's own, the card's, the Firewall page's)
  shows 1924 let in, whoever let it in. With the
  firewall off nothing is touched; the card checks the port from the
  person's browser (answers, does not answer, could not be checked). Port
  1924 is refused where a port is newly chosen: as the panel port and as a
  Node.js site's new port.

**What is written.** No schema change. One `panel_settings` row,
`dbtools.firewall_opened`, when the firewall step opens 1924 by itself (or
first finds it applied); the existing `monitoring_alerts` rows and alert
mail of the door's Problems now kinds (`dbtools_port_*`,
`dbtools_firewall`); and `sessions.last_seen_at` when a tool request is use
of the panel session as defined in the section on the idle setting below. Passes,
tools sessions and the tools' cookie jars live in memory only.

**A Node.js site on port 1924.** The panel assigns Node.js sites ports
from 3001 upwards (3001 to 3999), never 1924, and since the security release of 20 November 2026
a named port must lie in that range, so a site holds 1924 only by its
owner's choice before then. Such a site loses nothing through this release:
its program keeps its port (the door never binds while the site is
recorded), and its web server configuration, its certificate renewal,
suspension, SSL, alias and mail-TLS changes and the move into its limits
work as before - 1924 is refused only where a port is newly chosen (a
Node.js site's new port, the panel port), not for a site that already
holds it. What stays closed until its port is moved are the database tools
(phpMyAdmin, phpPgAdmin); Problems now and the tools card name the site and
how to move it. The owner moves it by saving the site's Node.js settings
again: it gets a free port from 3001 to 3999, its program must then listen
on that port, and Try again opens the tools.

**What stays.**

- A script on the tools' port (a flaw in a tool) can do whatever the
  database login open in either tool can (both tools share one origin), can
  sign the person out of the panel by planting or flooding cookies, and can
  show a look-alike page in its own window. It cannot act in the panel: the
  panel's storage is another origin's, its same-site `/api/` requests are
  refused, its POSTs fail the origin check, it cannot frame the panel, and
  the panel's window is cut from it (opener, COOP).
- A website or service on the panel's host name receives the tools cookie
  and the panel cookie (cookies go by host name, not by port). An open tools
  session answers them only from the person's own network address (the same
  NAT, a VPN exit, the same IPv6 /64), and there the door gives such a
  request the person's open tool sign-in; from elsewhere the tools cookie is
  refused. Since the sign-in proof is required (the section above) the panel
  cookie alone does nothing in the panel and cannot get a pass; on port 1924
  it opens nothing either (a redemption needs a pass, a tool request the
  tools cookie). What such a service can still do with both cookies, from
  the person's own network address and only while a tool is open there (the
  tools session ends with the panel session, when it is unused for the
  panel's idle time, or after 24 hours), is reuse that tool's sign-in; and
  by sending the door's activity report there itself (the section on the
  idle setting, below) it can keep that panel session from going idle while
  it repeats it.
- Also closed: a tool's own cookies never reach the
  browser, so such a site can no longer read a live tool sign-in and replay
  it to the tools' local server, nor plant a tool session of its own (from
  the panel's host name or, with `Domain=`, from a sibling host name) so
  that the person types into the attacker's database sign-in.
- Closed by slice C2 (below) once the side doors step has run after a
  start: the tools' local server answers only requests that carry the
  panel's key, so a local account gets 403 there before any PHP of the
  tools runs. Until then, and before this change, it was reachable on
  `127.0.0.1:8306` by every local account, a program of a hosted site
  included (the reach table, "What a site may reach on its own server"
  below, refuses a site's account there in any case). Without a cookie of a live tool session (which
  no longer leaves the panel) such a program has only what it had in
  alpha.152: the tools' sign-in pages, the packages' own files and their
  PHP under the tools' own accounts; it signs in only with database
  credentials it already holds. Uploads through phpMyAdmin stay limited by
  the tools' local web server (nginx's default of 1 MiB until slice C2,
  8 MiB since where the server's owner set no value at nginx's http level,
  and the owner's own value where one is set; the door adds no limit of
  its own) and by the PHP the tools run on. The card sends larger imports to the panel's own Import; since
  slice C1 the door answers that server's refusal of a document with its own
  page.
- A page on another origin of the same site can still send the person, as a
  top-level navigation (a link, a form's GET, a window it opens), to an
  address of an open tool; it cannot read the answer, and what such a
  request may change rests on the tools' own tokens.
- A browser that sends no `Sec-Fetch-*` headers at all (an old or unusual
  one) can still use the tools: the door admits a request without fetch
  metadata, so its same-site requests from another origin are not told
  apart from its own, and since 1 December 2026 nothing it sends counts as use of
  the panel session on the tools' door (it cannot mark a navigation as the
  person's, and the activity report needs `Sec-Fetch-Site: same-origin`): it
  is signed out after the idle setting while it works in a tool.
- Passes and tools sessions live in memory only: a panel restart ends them,
  and the person opens the tool again.

## The idle setting holds against an open tool window; the door says what happened (1 December 2026)

**Idle.** Using a tool counts as using the panel: a click, a key or a scroll
in the tool's window keeps your panel sign-in, at most once a minute. A tool
page that refreshes or checks by itself does not, so a tool window left open
ends with the panel's idle setting.

In detail (`cmd/panel/dbtool_activity.go`, `dbtool_activity.js`):

- No request a tool sends counts as use by itself, whatever its method
  (phpMyAdmin sends `POST` requests by itself after every page, as a
  keep-alive and on auto refresh). Use on the tools' door is only a
  navigation the person started (`Sec-Fetch-Mode: navigate` with
  `Sec-Fetch-User: ?1`, in a window or a frame) and the door's own activity
  report, `POST /.celikpanel/activity`. A use moves the panel session's last
  use and the tools session's only once every check of the request passed;
  a refused request writes nothing.
- The report is sent by one small script of the door's own,
  `/.celikpanel/activity.js`, after the person's own pointer, key, wheel or
  touch event in a tool's page (an event a page's script makes is not
  counted), at most once a minute, as the panel's own pages do. After a 409
  (the tool is being removed or is not installed: the door has ended every
  window of it) that page sends no more reports. After a 401 or a 403 it
  waits the full minute, the same wait as after a 204, so a page whose tools
  session came back counts again by itself and a page whose session is gone
  sends at most one refused report a minute. A 401 means that the window's
  sign-in has ended (the tools session's 24 hours or idle time, no panel
  sign-in cookie came, the panel sign-in itself ended: the tools session
  ends with it), or that two panel sign-in cookies (or two "Log in as"
  cookies) came, which ends nothing. A 403 means one of these: the report
  did not say it comes from the tools' own origin; no tools cookie came, or
  it names a tools session that has already ended; two tools cookies came;
  the request comes from another client address than the one the tools
  session was opened from (a browser that alternates between IPv4 and IPv6
  or changes network); the tools cookie belongs to another sign-in (the door
  removes it); the panel sign-in now names another account (the tools
  session ends); or the panel's own admission refused it: the licence is
  missing, the account or its subscription is suspended, a team member's
  scope, the panel's address list, or another refusal of that admission.
  Two tools cookies, another address, a report without the tools' origin
  and the panel admission's refusals leave the tools session alive, and it
  is usable again once the cause clears. A report that fails otherwise (no network, any answer other
  than 204, 401, 403 or 409) does not start that minute, so the next event
  may report again after ten seconds. It never
  throws into the tool's page and touches nothing of it. The door adds it to
  the tools' pages as one constant tag before the first `</head>` of a 200
  `text/html` answer to a document, frame or iframe request that is not
  encoded; it asks the tool for such documents with `Accept-Encoding:
  identity`. It finds that place on the document's own bytes as the HTML
  standard's tokenizer reads them (comments, scripts with their escaped
  states, styles, titles and the like, attribute values), and adds nothing
  where it is not sure. It reads only the document's first 256 KiB (the head
  of phpMyAdmin's pages is about 10 KiB) and streams the rest untouched, at
  most 32 documents at once and at most 4 of them for one client address
  (so a client that opens documents and does not read them holds only its
  own share). People who reach the panel from one shared address share
  those four, and an IPv6 client counts by its /64. A client that does not
  read its answers holds its places until the write fails, so several such
  addresses, each with a rightful tools session of its own, can still take
  all the places for a while, and pages then pass without the tag (that
  window counts less, never more). Finding that place costs at most a few times the bytes read,
  whatever the document. A download (`Content-Disposition` other than
  inline) gets no tag. Every other answer passes byte for byte. The
  tools' own policies let the same-origin
  file run (phpMyAdmin 5.2.1 and 5.2.2: `script-src 'self' 'unsafe-inline'
  'unsafe-eval'`; phpPgAdmin 7.14.7 sends none; the door's own
  `default-src 'self' ...`).
- Both paths exist only on port 1924 and are answered by the door, never by
  a tool. The script holds no secret, reads no cookie and is the same for
  everybody (so it never tells whether a tools session exists); it answers
  only under the panel's host name and never to another site. The report
  must say it comes from the tools' own origin (`Sec-Fetch-Site:
  same-origin`, present), passes the same admission as a tool request (one
  tools cookie and one panel cookie of that session, the client address,
  the full admission of the panel session), is limited to 10 a minute per
  tools session and answers 204 without a body. The limit is asked only once
  the tools session, its client address and its own panel cookie matched,
  so a refused report spends nobody's limit.
- Someone who only reads with their eyes for longer than the idle setting is
  signed out, as on the panel's own pages.

What a script on a tool's page (a flaw in a tool) can still do: send the
report itself, and so keep its own person's panel and tools sessions alive
while that window is open; it can already act as that person inside the
tool. It cannot make a navigation with the user mark without a real user
gesture. A website on the panel's host name cannot make a browser send the
report (its requests are same-site, the report needs same-origin); with both
cookies, from the person's own network address, it can send it from a server
and keep those sessions alive, as it can reach the open tool there (what
stays of the tools' door, above).

**The window says the one cause** (`dbtool_ended.go`; it said "idle, the
panel restarted, or another sign-in" at once). Every place that ends a tools
session records why: the person signed out, "Log in as" (the operator's own
windows), "Return to my account" (the windows opened inside the account
left), idle (with the idle setting's minutes), a newer window pushing the
longest unused one out, the tool being removed or no longer installed, a
request of the window that came without the panel's sign-in cookie (the
tools session ends; the window says the cookie did not come, not that the
person signed out), the panel sign-in ended otherwise (password or two-step
change, revoked, its 24-hour end). A restart cannot be remembered in memory,
so the tools cookie begins with a non-secret name of the panel process that
gave it. The record keeps at most 2000 causes for 24 hours, is read by the
hash of the whole cookie and is told only to a request from the client
address the tools session was bound to (the record keeps a hash of that
address), so only the cookie's holder there learns the cause. A planted,
made-up or foreign cookie is shown "the panel was restarted" when it names
another panel process (made-up or not), "another sign-in" when it is a live
tools cookie of another sign-in sent from that session's own address, and
"not known" otherwise, as is the cookie of an ended session sent from
another address. From any other address a live tools cookie, alone or with
its panel cookie, for a tool or for the activity report, is told only that
the address is not the one it was opened from: the door checks the address
right after the host name, before the session's tool, life and idle time,
so such a request learns none of them, ends no session, moves no clock and
writes no record.

**A tool being removed** (`dbtool_removal.go`). From the moment the Agent's
removal call starts - the Components page's Remove, a removal together with
another component (PostgreSQL takes phpPgAdmin), the security emergency's
removal; these are the panel's only removals of a component - until that
call ended, its windows show the door's page (409), no pass is made and none
is redeemed; once removed the door knows it at once, and a failed removal
lets the tool open again. The mark is set inside the admitted change, right
before the call: a removal refused before it (another change running, the
host busy) leaves every window as it was; a request that stops waiting does
not end the mark while the Agent may still be removing.

**A file above what the tools take** (`dbtool_upload.go`). The door sets no
limit of its own: it streams a request's body to the tools' local web
server, whose limit is nginx's (its default of 1 MiB, or a larger value the
server's owner set at nginx's http level), as before. When that
server refuses a body as too large, a document request (an import form)
gets the door's own page (413), which says that nothing was imported or
changed and names the panel's own Import; a script's request gets the
tool's own answer, so the tool can show its error. An upload the browser
stops before it is whole gets a page of its own instead of "the tools' web
server did not answer".

**The first minutes after a start.** Every role's tools status says
`opening` while the step that lets 1924 into CelikPanel's firewall has not
ended and the firewall does not let it in yet (read at most once a minute):
a customer's or a reseller's card then says that the panel opens the port by
itself within minutes. After the step ended without letting it in, the
status says `not_let_in` and their card says that the administrator lets it
in from Problems now; the administrator's own firewall line is unchanged.
The step tries again after five minutes, as before, and its first wait of
three minutes stays: an attempt holds the panel's lock for server changes
while it reads the Agent, and an administrator's install or removal started
in that moment is told that another operation is in progress, so attempts
stay rare.

**One tool at a time** in a browser stays: the browser holds one tools
cookie, so opening one tool closes the other's window (this also keeps a
flaw in one tool from using the other tool's open sign-in). The card says so
beside the Open buttons and the door's page says what happened.

**phpPgAdmin's list of databases.** phpPgAdmin shows every database user the
names and owners of all databases on the server, because PostgreSQL shows
that list to every user; hiding it in phpPgAdmin would hide nothing. A user
sees the size of, and can open, only the databases it may connect to.

**What is written.** Nothing new: no schema step, no settings row.
`sessions.last_seen_at` only for the two kinds of use above. The record of
causes, the removal mark and the limits live in the panel's memory.

**What stays.** A browser that sends no fetch metadata is signed out after
the idle setting even while it works in a tool (above). A tool's page gets
no script, and that window counts less, never more, when its head does not
end within the first 256 KiB, when the door is not sure where the head ends
(a script's double-escaped state, svg or math, plaintext, a select,
frameset or template before the head's end, an element left open), when 32
documents are already being read or 4 from the same client address (shared
by everybody who reaches the panel from that address; an IPv6 client by its
/64; a client that does not read its answers holds its places until the
write fails, so several such addresses with tools sessions of their own can
take all the places for a while), when
the answer is a download (`Content-Disposition` other than inline), and
when it is encoded or not HTML; the page itself then arrives byte for byte.
After a 409 to its report (the tool is being removed or is not installed) a
page sends no more reports; after a 401 or a 403 it reports again a minute
later at the earliest, so a window whose tools session came back counts
again by itself. The tools'
local server, its body limit (nginx's) and its 60-second limit are
unchanged until the Agent's slice.

## The database tools' local server answers only the panel (security lane A2, slice C2, 1 December 2026)

Until this slice the tools' local nginx server on `127.0.0.1:8306` answered
every account of the server: a hosted site's program, a PHP site or a
scheduled task reached phpMyAdmin's and phpPgAdmin's sign-in pages with no
panel sign-in, licence, suspension or limit in front. Now:

- **A key only the panel holds.** The Agent makes it (32 random bytes)
  in `/etc/celikpanel/dbtools-upstream.key`, mode 0640, owner root, group
  `celikpanel`: root and the panel read it, no site account does. A key
  lives only as long as the keyed form it was written for: a new key is
  made whenever a file that does not ask for one (an earlier form, or no
  file) becomes the keyed form, and again when the side doors step puts an
  earlier form back after nginx had loaded the keyed one; a keyed form that
  is only rewritten (a tool installed, removed or moved) keeps its key. A
  key file that is there and not exactly so (another mode, owner or group,
  empty, not a key) is never used and never replaced by itself; Problems
  now tells the server owner to delete it, and Try again makes a new one.
- **The tools' server asks for it first.** Once the side doors step has
  run after a panel start (three minutes on, when the server is quiet,
  never inside an update), CelikPanel's own form of
  `/etc/nginx/conf.d/celikpanel-dbtools.conf` becomes a file only root reads
  (0600) that refuses with 403 every request whose `X-CelikPanel-Tools`
  header is not the key. It is written 0600 and root's even where the
  earlier file was 0644 (its temporary file too, from its first byte), and
  read back after each write: a file that is not so is put back before
  nginx reads it. A tool installed on a server that had no tools' file gets
  the keyed form at once (the key is made then). The check is the server
  block's own rewrite directive, which nginx runs before it looks for a
  location, so no static file, no PHP check and no PHP of the tools is
  reached without it. The tools' PHP never receives the header: each
  location that hands a request to PHP sets that parameter empty, and nginx
  then leaves the header out. Every answer of the keyed form, its 403 too,
  carries the mark `X-CelikPanel-Tools-Keyed`.
- **The panel's door sends it, and only to the server's own nginx.**
  Immediately before every new connection to `127.0.0.1:8306` the door
  reads the kernel's table of listening sockets, with no answer kept: the
  listener there must be root's (nginx opens its listening sockets as
  root). A request goes on such a new connection or on one kept open from
  an earlier request, which was checked the same way when it was made (a
  TCP connection cannot change the program at its other end). Another
  account's listener, or a table that cannot be read, gets the door's own
  page and nothing is sent: no connection, no request, no cookie, no
  sign-in, no key; nothing listening gets the "tool down" page. The door
  sends the key only after the tools' server refused a request with its
  refusal text (it then reads the key from its file, keeps it in memory and
  reads it again at the next refusal), and only while each answer to a
  request with the key carries the mark; an answer without the mark stops
  it, and a server that marks its answers but never refuses never receives
  it. It removes every `X-CelikPanel-*` header a browser sends (also with
  `_` for `-`) and nothing of it, the mark included, goes outward. A refusal
  it cannot answer with the key gets the door's own page: the tools' server
  and the panel do not agree yet, and the administrator reads Problems now.
  The Agent's own check of the tools asks without the key first and sends
  it only after the refusal text; each of its requests, with the key or
  without, goes on a new connection checked the same way, and it never
  follows a redirect. When the keyed form is taken back, the door's
  requests sent before the earlier form's first answer came back (usually
  one) still carry the key to that form's PHP: after the step's own
  put-back that key has just been replaced and opens nothing; when the
  server owner replaces the keyed file with one that does not check the
  key, it is the key file's key, which nothing checks any more, until the
  next keying makes a new one.
- **The server owner's file stays the owner's.** A tools' file that is not
  exactly one of CelikPanel's own forms is the server owner's, whatever it
  holds: CelikPanel never writes it, makes no key for it, never puts its
  key in it, and its own check of the tools asks it without a key only.
  CelikPanel keys only the file it wrote itself. Problems now shows one
  warning for the server's owner: the file was changed outside CelikPanel;
  CelikPanel does not manage it and does not put its key in it, so whether
  other accounts on the server reach the tools' local server is as that
  file makes it; the tools keep opening through the panel while that file
  lets the panel in: without a key, or with CelikPanel's key where the file
  still asks for it as CelikPanel's own form does. (The door sends the key
  after the refusal text and keeps sending it while the answers carry the
  mark; without the mark a page load is sent again with the key, but a
  form gets the door's own page. No new key is made while the file is the
  owner's.) The two ways on: delete the file and choose each tool's PHP
  version again in its Manage window (CelikPanel then writes its own form,
  which answers only the panel) and press Try again; or keep the file as it
  is. When nginx refuses its configuration
  for another file's reason, nothing is changed and nginx's first line is
  quoted.
- **Current means loaded.** A file already in CelikPanel's current keyed
  form is not written again, and it counts as current only when the tools'
  server refuses a request without the key, i.e. nginx has loaded it (after
  a crash between a write and its reload nginx would still serve the
  earlier, open form). Otherwise nginx's configuration is checked
  (`nginx -t`), nginx is reloaded gracefully once, and the question is
  asked again; a server that still does not refuse is shown in Problems
  now as not answering only the panel.
- **Uploads and time.** The keyed form lets phpMyAdmin take files up to
  8 MiB and wait 300 seconds for PHP, only where the server's owner set no
  such value at nginx's http level (where one is set, it keeps applying;
  a configuration dump CelikPanel cannot read with certainty counts as set,
  and so does a dump in which the text of any file is not that file's
  content on disk, which is what an owner's comment shaped like the dump's
  own file header produces).
  PHP's own limits, set by the PHP version's `php.ini`, are not changed.
  The two lines are written by the side doors step only: a keyed form
  written where there was no tools' file (a tool installed on a server that
  then had none, or a tool's PHP version chosen after the file was deleted)
  has neither until the step runs again at the next panel start (or by Try
  again on one of its lines in Problems now, where one is shown); until
  then nginx's own defaults apply (1 MiB, 60 seconds), and a larger file
  gets the door's own page. Installs, removals and moves keep the lines a
  keyed form has.

What a local account can still do: ask `127.0.0.1:8306` and get 403 before
any PHP of the tools runs; nginx compares the header with the key in full
after comparing their lengths, with the C library's string comparison,
which compares many bytes at once, so its time tells nothing usable over
the loopback address, and guessing the key (256 bits) is not practical.
The key is in two files only root and the panel read, never in a log, a
Problems line, an answer of the Agent or a page; nginx's own configuration
dump (`nginx -T`) needs root. A process of nginx's worker account could read
it from a worker's memory where the kernel allows it, as it could read the
TLS keys every worker holds; the side doors step turns the distribution's
own PHP pool of that account off where nothing uses it. The panel's own
port only redirects `/dbtool/` to the Databases page; webmail's local
server does not serve the tools. If nginx stops, any account can still
listen on 8306 in its place, but it receives nothing from the panel or the
Agent: each new connection is checked immediately before it is made and
none is made to a listener that is not root's, and a connection already
open when nginx stops belongs to nginx and dies with it (before the first
fix round such a listener received the door's requests with the tools'
cookies of open windows; before the second, for up to a second after nginx
stopped). What remains is the moment between reading the kernel's table
and making the connection, in which nginx would have to stop and the other
program take the port. One older residual this slice does not close: while
nginx is stopped, another account on the server can take the tools' local
port, and nginx then cannot start until that program is stopped (the
panel's page for a listener that is not the server's own and the Agent's
check name the port). Another older gap this slice does not
close: the tools' PHP-FPM sockets belong to the web server's account (mode
0660, `listen.owner` and `listen.group` in `cmd/agent/php_tool_pool.go`),
so a process running as that account can talk FastCGI to the tools' PHP
directly, past nginx and its key check. The side doors step turns the
distribution's own PHP pool of that account off where nothing uses it;
where it stays on because something uses it, the PHP that runs in it can
do this. One residual of the server owner's own doing: the door answers the
tools' server's refusal text with the key, so an owner who writes
CelikPanel's refusal text into a tools' file of their own will be sent the
key by the door; CelikPanel does not check what that file does with it.

Going back: an update that returns before the step leaves nothing of this
slice. If the earlier release runs again after the step, its door sends no
key and the tools answer 403; its Agent reads the keyed file as changed
outside CelikPanel and refuses installs, removals and moves of the tools
with its own words; at each start it reloads nginx gracefully once per tool
on its own account while it tries the tools, which do not answer it (this release reloads once
per write of the file). The one action: delete
`/etc/nginx/conf.d/celikpanel-dbtools.conf`, then choose the tool's PHP
version again in its Manage window. Removing CelikPanel leaves a file that
needs nothing of CelikPanel's: nginx starts and answers 403 on the loopback
address.

## A site's account and a PostgreSQL user never share a name (security slice R4a, 3 December 2026)

**The gap.** On Debian and Ubuntu every PostgreSQL cluster's `pg_hba.conf`
gives local socket connections the `peer` rule (`local all all peer`,
`pg_createcluster`'s default; the lab read it on both systems): a system
account named X signs in over the socket as the PostgreSQL user X without a
password. A site's account is its domain with `.` and `-` as `_`, cut at 32
characters, and a domain needs no known top-level name. CelikPanel names
PostgreSQL users `<domain as a name>_<database>_user` (the user made with a
database), `<database>_<name>` (an added user) and `s<subscription>_<name>`
(an account-level user). So a customer could add `shop-com-main.user`, whose
site account `shop_com_main_user` is the user of the database `main` of
another customer's `shop.com`: the site's PHP, its scheduled tasks or its
SFTP shell then ran `psql -U shop_com_main_user shop_com_main` and could
read and change that database. `shop-com-main.rw` reached an added user
`rw`, `s5.app` an account-level user of subscription 5, and a domain cut at
32 characters any role of 32 characters that begins like it
(`cmd/panel/pg_peer_names_test.go` builds these from the product's own
naming functions). The one name rule did not stop them: the names use
dashes, not subdomains. MariaDB is not concerned: its socket sign-in is for
`root` and `mysql` only (lab, both systems); every other user needs its
password.

**What is refused, before anything is written** (the panel checks, and the
Agent checks again; `cmd/panel/pg_peer_names.go`,
`cmd/agent/pg_role_names.go`):

- **A new site whose account is a PostgreSQL user's name** - a domain added
  by the administrator, a reseller or a customer, or an import - when the
  account is the name of a user CelikPanel records on a PostgreSQL of this
  server, or of a role of any cluster on this server: a running cluster is
  asked, a stopped one is read from its own files, a role the server's owner
  made by hand included. A customer or reseller reads the one name rule's
  answer, which says nothing of other accounts ("{name} cannot be added
  here: this name, a name above it or a name under it is already in use on
  this server or reserved by it. ..."); the administrator reads why, where
  the user is (the cluster; for a user CelikPanel records, "PostgreSQL, port
  N" and the domain it belongs to) and one action: "Nothing was changed.
  Choose another name for the site." No refusal tells anyone to remove a
  database user. When PostgreSQL is installed but its users cannot be read
  (the Agent does not answer, or a cluster neither answers nor can be read
  from its files), the site is refused with that reason: a customer reads
  "{name} cannot be added just now: CelikPanel could not check its name
  against this server's database users. Nothing was changed. Try again in a
  few minutes; if it keeps happening, ask the server's administrator."; the
  administrator reads which cluster and why, and both ways out: "If that was
  a passing fault, try again in a few minutes. Otherwise the server's
  administrator acts: start that PostgreSQL (Components), or, if it is a
  cluster that is no longer used, remove it with Archive and remove under
  PostgreSQL clusters; then add the site again." A server without
  PostgreSQL has no users to meet. A domain added for DNS only is refused
  in the same way, as the rule for account names already did.
- **A new PostgreSQL user named like a system account** - the user made with
  a database, an added user, an account-level user or a copy's user, on a
  PostgreSQL of this server - when its name is any account's of the server
  or a site's account. A customer reads "The name {name} cannot be used for
  a database user on this server. Choose another name; nothing was
  changed."; the administrator reads that it is a system account's name and
  why it is refused. Where the server's accounts cannot be read, the Agent
  refuses too and says so.
- **A site whose account would be the name of CelikPanel's own PostgreSQL
  account** (`celikpanel_admin`, the account of the domain
  `celikpanel.admin`), whether PostgreSQL is installed or not. That account
  is made when PostgreSQL is installed, which can be after the site, and it
  can make and change every customer's database users. The panel and the
  Agent each refuse the name before the server's accounts and PostgreSQL's
  roles are read and before anything is made. It is the only
  fixed role name CelikPanel makes in PostgreSQL that a site's account can
  equal; every other role CelikPanel makes there is named by a person or
  after a domain or a database, and is checked against the roles that
  exist. A customer or reseller reads the one name rule's answer; the
  administrator reads "A site of {name} would run as the system account
  celikpanel_admin, and that name is kept for CelikPanel's own PostgreSQL
  account: PostgreSQL would let the site sign in as that account over the
  local socket without a password. Nothing was changed. Choose another name
  for the site."
- **CelikPanel's own PostgreSQL account while a system account has its
  name.** A site of that name added before the name was kept, or a system
  account of that name made on the server, stays as it is; while it exists,
  CelikPanel neither makes its PostgreSQL account nor gives it a new
  password (the Agent looks the name up, under the same lock as a new
  site's account, before anything is sent). Hosted databases and sites keep
  running; only the panel's own management of that PostgreSQL (adding
  databases and users from the panel) waits. The administrator reads why on
  that PostgreSQL's account card and when pressing "Open CelikPanel's
  account": the site whose account it is, then "Take a backup of {domain},
  remove it, and add it again under another name." and "Then press “Open
  CelikPanel’s account”." For a system account that is no site's, the
  server's owner removes it on the server or gives it another name. The
  panel asks by itself only for a PostgreSQL record it has just made, once
  per record, and logs the reason; no loop asks again. Where CelikPanel's
  account and such a site both exist already, nothing is made or changed,
  and the hourly check lists the pair. Nor does a move of a database to
  another PostgreSQL cluster of this server spread such a pair: a move that
  would create there a database user named like any system account of this
  server is refused (the Agent looks the names up under the same lock,
  before the role definitions are read), nothing is created or copied, the
  source is unchanged, and the administrator reads which database users,
  why, that the pair is resolved first (where Problems now lists it, its
  line says how) and that the database is then moved again.
- **Between a check and its write** neither name can be taken by the
  other. In the Agent one lock covers a new site, the user made with a
  database, an added user, CelikPanel's own account and the users a
  database move makes on another cluster. Account-level users are made by the panel
  through its own engine account, not by the Agent; for them the panel keeps
  a list of the names being made at this moment: a new site (a domain added,
  or an import) puts its account's name in before its check, once the
  caller's right to add a domain to that subscription has been checked, and
  takes it out when its creation has ended, whether it was made or not; a new
  account-level user of a PostgreSQL of this server puts its name in before
  its check and takes it out when the user has been made or refused. When
  the other side holds the name, the answer is "try again in a moment", not
  "the name is taken": a customer reads "{name} cannot be added just now:
  its name could not be checked at this moment. Nothing was changed. Try
  again in a moment; if it keeps happening, ask the server's administrator."
  or "The name {name} could not be checked for a database user just now.
  Nothing was changed. Try again in a moment."; the administrator reads
  which name is being made.

**What existing installations are shown.** Problems now lists, read only at
the panel's start and every hour (five minutes after a read that could not
be made), one line for the administrator per site whose account is the name
of a PostgreSQL role that can sign in, on any cluster of this server, except
where every record of that name is the site's own subscription's (nothing
crosses a boundary there). Three kinds:

- **Another subscription's PostgreSQL user** (critical): the site's
  programs can read and change that user's databases. The server's
  administrator decides which of the two leaves, normally the one made
  later: the site (take a backup of it, remove it, add it again under
  another name), or the database user (on the Databases page of the domain
  that has it, add another user to that database, switch the application to
  the new user, then remove the old user; a database user an application
  still signs in with is never removed). The link opens Databases.
- **CelikPanel's own PostgreSQL account** (critical): that account can make
  and change database users, so the site is what must leave (backup, remove,
  add again under another name). The link opens Domains, where the site is
  removed.
- **A role CelikPanel has no record of** (a warning) on this server's own
  PostgreSQL: it was made on the server, was left behind by an earlier
  removal, or belongs to a PostgreSQL registered in CelikPanel under another
  address of this server; the line says to find out which before removing
  anything, and that a database user an application still signs in with is
  never removed first. The site leaves in the same way, or the server's
  owner removes that role on the server when it is not needed; a role the
  owner made on purpose for that site may stay. The link opens Domains.
  This kind is not given to the alert check, so it never becomes an alert
  or an alert mail by itself.

The check judges a name, not a role on one cluster: a role of the name on
any cluster counts, and a name every record of which is the site's own
subscription's is not listed, whichever cluster its role is on. Each line
goes away at the first hourly check after the site or the role is gone. The check changes nothing and writes no setting; roles that cannot be
read are said in the list's "not checked" line, never as fine. A site whose
account is not only letters, digits and underscores is left out of this
read (no role CelikPanel makes has such a name), and a server with more
than 20,000 sites is read in parts. A critical line is given to the alert check like any other Problems now line: once it
lasts past the alert delay it is kept as an alert (a row of kind
`postgresql_role_account` in the existing alerts table, whether alert mail
is on or not) and, with alert mail on, mailed in those words.

**What stays.** CelikPanel does not change `pg_hba.conf` (it is the owner's
file, D-022, and the Agent's own access as the cluster's owner relies on
`peer`), and it renames or removes no existing account or user. The read
changes nothing: the Agent sends one constant `SELECT` into which no name is
put, and opens a stopped cluster's role file read only; a test pins both on
the code itself (`TestPGRoleNamesRunsOnlyItsOneConstantStatement`). A role
that can sign in, made by hand later with an existing site's account name,
is listed at the
next hourly check as a role CelikPanel has no record of. Moving a database
to another cluster makes its existing users there again (no new name);
where a user it would make there has the name of a system account of this
server, the move is refused (above); a user the other cluster already has
is kept as it is. The move is refused in the same way for a database whose
user has the name of a site's account of its own subscription (a pair the
hourly check does not list).

**What is not covered.**

- Only the accounts in `/etc/passwd` are compared (CelikPanel's programs do
  not use the system's account lookup). PostgreSQL's `peer` rule asks the
  system's whole account lookup, so accounts that come from LDAP, sssd or
  systemd's own users are not compared.
- A role that exists only in the write-ahead log of a cluster stopped
  without a clean shutdown (made just before a crash) is not yet in its role
  file: a stopped cluster read from its files misses it until the cluster
  runs again, when the hourly check lists it.
- Maps the owner adds to `pg_ident.conf` are the owner's doing and are not
  read.
- A customer can tell that a guessed name is in use from a refusal against
  an acceptance, as account names already answered, and can tell a name
  being made at this moment (the "try again in a moment" answer) from one
  that is taken; the answer says nothing of whose it is.
- The panel's own calls to a PostgreSQL of this server have no time limit:
  while such an engine hangs during an account-level user's creation, that
  user's name stays in the list of names being made, and a new site of that
  account name is answered "try again in a moment" for as long as it hangs.
- A stopped cluster whose role table was rewritten (`VACUUM FULL
  pg_authid`) no longer has its roles in the file CelikPanel reads: that
  cluster is read as unread, and a new site is refused with "try again"
  until the cluster runs.
- A PostgreSQL of this server recorded by hand under the server's own
  address or name, not as a local one, is treated as another server by the
  panel's check of a new account-level user. A new site whose account is a
  role there is still refused (the Agent reads every cluster of the
  server), and the hourly check lists such an existing pair (as a role
  CelikPanel has no record of).
- If the panel stops waiting for the Agent while the Agent still makes a
  site, the panel's list of names being made has already let the account's
  name go; the Agent's own lock still holds on its paths.

**Going back.** An earlier release stops refusing and shows no line; it
again accepts a site whose account is `celikpanel_admin`, and makes
CelikPanel's own PostgreSQL account while a system account has that name.
Nothing else changes. The only thing kept is alert rows of kind
`postgresql_role_account` in the alerts table. Version alpha.157 does not
know this kind: a waiting row is deleted at its first minute, an open one
is marked ended ten minutes later, and ended rows stay in the table until
the 30-day clean-up removes them. alpha.157 does not show them: Monitoring's
alert list leaves out a kind it does not know and does not count it as
unseen. A mail of such a row not sent yet goes with the general words "A
monitored problem lasts. Open Monitoring for details."

## The copy of a PostgreSQL database to another cluster is closed (security, 5 December 2026, candidate alpha.158)

**What is refused and why.** CelikPanel no longer copies a PostgreSQL
database to another cluster of the same server: the copy read and loaded the
database with the rights of PostgreSQL's administrator. The PostgreSQL page
no longer offers the copy; where it could be started, one line says why and
what is done instead. A request that still arrives (an older page left open,
an API token) is refused by the panel with `PG_COPY_CLOSED` before any change
begins and before the Agent is asked, and the Agent refuses it with
`COPY_CLOSED` before it reads anything. Nothing is read from or written to
any database; the audit trail records the refused request with the database
and the two clusters' ports. The words, the same on the panel and the Agent:
"CelikPanel does not copy a PostgreSQL database to another cluster: the copy
would read and load the database with the rights of PostgreSQL's
administrator. Nothing was changed. The server's administrator can move one
on the server: make its user and the database on the other cluster and load
a dump of it there signed in as that user, not as postgres. CelikPanel keeps
managing the database on the cluster it is on; the one made by hand is
managed on the server." The page's line says the same without "Nothing was
changed." (nothing was asked there).

That next action is the server's, not a screen's: no screen of this release
lets an administrator or a customer choose the cluster a new database is
made on (a new PostgreSQL database goes to the subscription's record of a
running cluster), so the database tools' Export and Import cannot carry a
database to the cluster of one's choice. Roles belong to a cluster, so the
database's user is made on the other cluster first. CelikPanel's record of
the database stays with the cluster it is on: the panel keeps managing the
database there, and a database made by hand on another cluster is managed on
the server.

**What a move made earlier can still do.** A move an earlier release made
keeps its card and its actions: switch CelikPanel's record to the copy,
switch back, remove the source after the switch, remove the copy. The checks
before a switch and before the source is removed now compare only what
PostgreSQL's catalogue and statistics say: the source's write counters (the
rows inserted, updated and deleted in its tables, and when its statistics
were last reset) and its list of ordinary tables (as many tables as the copy
had, and every table the copy's proof listed still there). The rows are not
counted again, so no table of the database is read with the administrator's
rights. A source written after the copy, a table gone or added, or statistics
reset since the copy are refused as before. A proof whose stored write
counters are all zero proves nothing (PostgreSQL discards its statistics
after an unclean stop, so "nothing written" cannot be told from "statistics
lost") and is refused as unprovable before anything is read. Each refusal
names the way on of the step that asked. Before a switch (CelikPanel's
record still uses the source): remove the copy, then the server's
administrator can move the database on the server as above. Before the
source is removed (the copy may already be in use, CelikPanel's record using
it after a switch, and hold what was written since): neither is removed; the
server's administrator compares the source with the copy on the server and
carries over what only the source has, removes the database there when
nothing on the source is needed any more, keeping its cluster running until
Remove the source has recorded it, and Remove the source then records it
(the Agent checks exactly that the copy exists and that the source is gone;
a proof without write counters is sent to it as an empty expectation, which
never removes a source that still exists). The removal of the copy is
unchanged.

**What that does not prove.** The write counters are statistics, not the
data. The comparison does not see:

- a change the counters do not count, such as a table emptied with
  `TRUNCATE`, where the earlier count of rows would have seen it;
- an unclean stop of PostgreSQL between writes, which discards the
  statistics, so writes before it may no longer be counted;
- large objects, which are not ordinary tables;
- a table rewritten in place under the same name;
- changes of structure only (a column, an index, a function), which write
  no rows;
- sequence values, which are not rows of a table.

Before removing the source, the administrator makes sure nothing writes to
it any more.

The refusal of a move for a database user named like a system account
(previous section) is no longer reached: no copy is made.

**Going back to alpha.157.** The copy is offered again on the PostgreSQL
page and through the API, and it reads and loads the database with the
administrator's rights again; the checks before a switch and before the
source is removed count every table's rows again as the administrator.
Nothing is stored by this change: no schema step, no setting.

## What a site may reach on its own server (2 December 2026)

A site's code (its programs, its tasks, its PHP in the shared service or its own, and an SSH
session) reaches on this server only what it needs: the web server, DNS at the resolvers
`/etc/resolv.conf` names, the database engines, the mail sign-in ports (at most four connections
at a time), its own programs' ports and what the server's owner allows. Everything else on the
server is refused at once. One native nftables table does it, by the account a connection comes
from; it loads at boot without CelikPanel, its own guard loads it again after
`nft flush ruleset`, and it stays when the panel is removed. How it works, its files, how the
server's owner opens a port to a site and **what stops working at its first load and what to
do**: [SITE-SANDBOX.md](SITE-SANDBOX.md) §11.0–§11.6.

What this closes, each in product words:

- **Redis and Memcached** have no password; any site could read and change every site's keys
  (sessions, cached pages, carts) or empty them. Now no site reaches them; the server's owner can
  let one site in with an exact entry for that site's account (every site let in to one cache
  shares its keys). Redis, Memcached and SSH are the only closed ports such an entry opens;
  nothing opens the others, FTP included.
- **Another site's program.** A site could call another site's Node.js program or app straight on
  its port, around that site's password-protected folders, IP rules and suspension page. Now only
  the web server reaches a site's program; a site calls another site by its public name.
- **The panel's sign-in from 127.0.0.1**, where the administrator's address list does not apply:
  a site could try administrator passwords past that list and lock the owner's SSH-tunnel sign-in
  out. Now refused (1923, the panel's configured port, 2083, the recovery view 2084, and the
  tools' door 1924).
- **The mail signing service (OpenDKIM, 8891)**: a site could ask it to sign mail as another
  customer's mailbox. Now refused.
- **Unsigned mail through port 25 on this server**: a site's code could hand mail to the local
  mail server without signing in. Now refused; a site sends through 587 with a mailbox's name and
  password (its card says so when it tried).
- **The outgoing mail limits (postfwd, 10040)**: a site could raise another mailbox's counters and
  get its real mail refused. Now refused.
- **The mail system's content filter (10024, 10025)**: a site could hand mail to the filter, or
  to the mail server's way back in after it, without signing in. Now refused.
- **Rspamd** (11332–11334): on Debian the controller needs no password from 127.0.0.1 (scan
  history, training, thresholds). Now refused.
- **The DNS servers' control channels (953, 8953) and the PowerDNS API (8081)**, **the database
  tools' local server (8306)**, **FTP (21) and SSH (22) to its own server**: refused.
- **A zone transfer of every hosted zone** through the server's own address: a site asks DNS only
  at the resolvers `/etc/resolv.conf` names, and over UDP only where the product's own DNS server
  holds that address.
- **The cloud provider's metadata addresses** (credentials of the server's cloud account): refused
  to sites unless the server's owner lets one in.
- **Taking a port while its service restarts and receiving what this server's programs send
  there**: a site's program can no longer complete a TCP connection with them on any port that is
  not its own.
- **A connection opened while the table was gone** (a flush, a reload of the server's firewall)
  to a closed service: cut when the table is back.
- **Mailbox password guessing** on this server's sign-in ports: at most four connections at a time
  per site.

The administrator is told, per site and port, what a site's code was refused in the last 24
hours and what the port is (one line each in Problems now; no line carries a command built from
what a site did); a customer reads only the port-25 block on their own site's card. A program's
start that could not be given its entry is refused with one plain sentence to whoever pressed
Start or saved the site's hosting settings (the previous setting stays in force); the
administrator's line says why.

What still holds (said in full in SITE-SANDBOX.md §11.6):

1. On Ubuntu 24.04 (and wherever systemd lacks BPF) a site's program can hold a port of this
   server or of CelikPanel while that service restarts, so the service cannot start until the
   program lets go; over TCP it receives nothing from programs here. The panel does not name that
   program (`sudo ss -ltnp` does).
2. Toward clients outside this server a site's program can still answer on a free port at or
   above the unprivileged start through SYN cookies (while that port is flooded, or always with
   `net.ipv4.tcp_syncookies=2`); the server's firewall decides whether such a port is reachable at
   all.
3. While a port is under a connection flood, programs on this server that reach its service over
   TCP are refused too; the service's local socket file keeps working.
4. With `net.ipv4.tcp_syncookies=2` a site's program on a free port that is not its own can
   receive what a program of this server sends first there (a password, a request with
   credentials). Problems now tells the server's owner, with the command that sets it back to 1.
5. The port guard is TCP only: a site's program can hold a UDP port and receive what is sent
   there. Where the server's owner turned TCP Fast Open on for servers, data sent with a SYN
   reaches a program on a port that is not its own.
6. Mailbox passwords on this server can still be tried slowly from a site, four at a time.
7. A connection a site opened from one of its own ports while the table was gone, toward a port
   inside the server's local port range (from 32768 by default) that is not closed, can survive
   the table's return. Every closed service below that range is cut.
8. On a server whose DNS resolver is the product's own DNS server, a site's DNS answers that need
   TCP fail. On a server whose owner lowered `ip_local_port_range` below a closed port, that port
   is closed in ordinary states only (Problems now says so), and until CelikPanel writes the table
   again after the range is lowered a site's program can refuse some local clients. Containers and
   virtual machines on this server count as other servers.
9. An `owner_any` entry of the server's owner opens every port in it, other sites' programs
   included, to every site — never a closed port, wherever it lies. An exact entry for one site
   opens only Redis 6379, Memcached 11211 and SSH 22 of the closed ports to that site; nothing
   in the owner's file opens any other closed port (FTP 21 included), not toward a broadcast or
   multicast address either, and an `owner_listen` entry on such a port gives nothing.
10. A Node.js program made by an earlier version that still runs as the shared web server account
    is limited by neither the table nor the port guard until it is moved (Problems now names it).
11. Sites still in the shared PHP service are inside the table, but their PHP still sees other
    customers' names and processes on this server until it is moved into its own PHP service.
12. An account given the SSH right runs uploaded programs in its sign-in sessions. They carry the
    site's three limits as a budget of their own beside the site's slice, not added to it
    ([SITE-SANDBOX.md](SITE-SANDBOX.md) §9.6), but they are not the site's units: outside the
    units' narrow view and their system-call rules (never outside its reach).
13. A site's own PostgreSQL role over the local socket and names other customers can list are not
    part of this table; unix sockets are decided by their file modes.
14. **A proxy-type site whose target is a host name** lets its customer reach this server's own
    ports through the web server (the panel's sign-in past the address list among them). This
    table cannot see it, and the panel still treats 127.0.0.1 as inside the administrator's
    address list.
