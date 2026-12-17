# Owner-controlled service operation

*September 12, 2026 ? [Türkçe](OWNER-INDEPENDENCE.tr.md) ? D-022 implementation audit*

## Current boundary

The source change separates secondary DNS replication from optional remote
record-management automation. It does **not** certify removing CelikPanel and
all its directories from an installed hosting server. The audit below records
remaining dependencies; no installed server was changed by this work.

## DNS behavior

When a local secondary also hosts websites, applications or mail, the wizard
now offers two record-management choices:

- **I will manage records on the primary DNS server.** No remote panel URL,
  enrollment or credentials. BIND/PowerDNS retains its native secondary role.
  New hosted domains use external DNS instructions and verification; the owner
  creates their records on the primary through their preferred native tools.
- **Manage records through a CelikPanel connection.** The existing explicitly
  authorized connector publishes records on the primary. Its HTTPS endpoint
  belongs to management automation, not AXFR/IXFR/NOTIFY.

The manual choice is explicit in the reviewed draft and plan identity. Editing
it invalidates the previous review. A missing field in an already stored plan
keeps the Alpha71 connector behavior. The new editor defaults to manual when
no prior publisher endpoint exists; saved endpoints retain automatic selection.
Existing domain ownership is not rewritten. A pure DNS purpose keeps its local
DNS default. Manual secondary hosting still requires native pair and public
nameserver proof before hosting steps can continue.

The shipped replication implementation uses standard RFC 9432 version 2 catalog
zones to provision secondary members. A peer configured outside CelikPanel must
provide or consume the matching catalog and allow the peer's transfers. Merely
running BIND with unrelated zones is not sufficient. The expected catalog is
`catalog-<primary IPv4 bytes in lower-case hex>.celikpanel.invalid`; member labels
are lower-case SHA-224 of canonical zone names. See
[`internal/binddns/pairing.go`](../internal/binddns/pairing.go).
The generated transfer ACL is restricted to the reviewed peer. This change does
not add arbitrary catalog names, general zone adoption, TSIG enrollment or
reciprocal per-zone primary roles.

### Catalog producer and removing an engine yourself (2026-09-30)

Source state, component and native kill-matrix evidence as recorded in the
[DNS recovery acceptance register](DNS-RECOVERY-ACCEPTANCE.md); not yet part
of a published release.

A CelikPanel secondary now accepts the primary's catalog from either known
producer: the BIND catalog format described above, or the catalog a PowerDNS
primary publishes natively (its own member labels and TTLs). It detects the
format from the transfer itself, with the same strict checks for each, so the
owner of a secondary does not have to know or declare which engine the
primary runs. Native runs showed a BIND secondary and a PowerDNS secondary
each loading the member zone from a panel-free BIND primary and from a
panel-free PowerDNS primary, and serving after a reboot with management
stopped and disabled.

If you remove BIND yourself on a server that an earlier CelikPanel release
set up, also run `dpkg-statoverride --remove /var/cache/bind`. Earlier
releases registered that permission override by group name; once the package
removal deletes the `bind` group, dpkg refuses every package operation on the
server until the override is removed. CelikPanel no longer adds the override
on new installations, leaves an existing one in place so that a rollback to
an earlier release keeps working, and repairs its own entry before it
installs packages. It never changes an override it did not create; it names
the entry and the command instead.

### BIND control key (rndc.key) (2026-10-01)

Source state with component tests; native re-run pending; not yet part of a
published release.

When CelikPanel installs BIND and the package did not create an rndc key (the
Arch `bind` package creates none; Debian's `bind9` creates
`/etc/bind/rndc.key`), it creates `/etc/rndc.key` with the standard
`rndc-confgen -a` before named first starts, owned `root:named` with mode 0640.
It does nothing when a key, an `rndc.conf` or a `controls` statement of yours
already exists. You may replace the key at any time (`rndc-confgen -a` and a
restart of named); CelikPanel never rewrites it. Removing the panel leaves it in
place. If you delete it, DNS keeps serving; only `rndc` stops working, which
means the panel can no longer prove zone state and its zone deletions wait
until a key exists again. A rolled-back installation removes the key only if
CelikPanel created it and it is unchanged.

### Catalog transfer from loopback on a BIND secondary (2026-10-01)

Source state with component tests; native re-run pending; not yet part of a
published release.

A BIND secondary that CelikPanel sets up now lets the primary's catalog zone be
transferred from loopback as well as from the primary:
`allow-transfer { <primary>/32; 127.0.0.1; ::1; };` on that one zone. Your
optional read-only deletion inspector (`bind-peer-inspect`) needs exactly this
local transfer; nothing else changes and no key is involved. On a secondary you
run without CelikPanel, add that statement to the catalog zone yourself and
reload named.

## Scheduled tasks and native cron (2026-10-01)

Source state with component tests; the native re-run is pending; not yet part
of a published release.

Site scheduled tasks are ordinary user crontabs. Each hosted site's own system
account holds its jobs (`crontab -u <site user>`; the cron implementation stores
them, for example in `/var/spool/cron/crontabs/<user>` on Debian/Ubuntu and
`/var/spool/cron/<user>` on Arch). The account name comes from the domain with
dots and hyphens replaced by underscores (`example.com` → `example_com`), which is
how you recognise these jobs. A job disabled in the panel stays in that crontab as
a `# DISABLED:` comment line. CelikPanel writes no files in `/etc/cron.d`,
`/etc/cron.hourly` or `/etc/cron.daily`, and its configuration editor refuses
those paths.

Server setup for profiles that host sites (Web, Web + mail, Application, or a
custom selection that includes the web server) now prepares the platform's own
cron through the ordinary component step: the `cron` package on Debian/Ubuntu or
`cronie` on Arch, enabled and started like the other components. It does this
only when the server has no cron at all. If a cron unit (`cron`, `cronie`,
`crond`, `fcron`, `dcron`, `bcron`, `systemd-cron`) or a `crontab` command already
exists, setup keeps it and changes no package, unit enablement or configuration.
A unit you stopped or disabled stays that way. Your cron configuration and your
crontabs are never rewritten. A DNS-only profile makes no cron change.

CelikPanel does not remove cron. The Components page refuses it
(`NATIVE_CRON_REMOVAL_REFUSED`) because cron runs every job on the server,
including jobs created outside the panel. If you intend to remove it, use the
package manager yourself.

Removing CelikPanel leaves cron, its enablement and every crontab in place. The
jobs keep running as the site users. If a job's own command calls panel tooling,
that is your dependency to review (see the audit table below).

If cron is missing on a server set up before this change, or removed later, the
Scheduled tasks screen now says so instead of showing an internal error
(`CRON_NOT_INSTALLED`). Install "Scheduled tasks (cron)" from Components, or run
`sudo apt-get install cron` (Debian/Ubuntu) or `sudo pacman -S cronie` followed by
`sudo systemctl enable --now cronie` (Arch). Then repeat the change.

## Plan limits: traffic logs, disk measurement and mailbox quotas (alpha.118, D-044)

Source state with component tests; the native lab round is pending.

Every part is plain configuration of the service it belongs to, with
CelikPanel's render header. CelikPanel writes a file only while it is absent or
still CelikPanel's unchanged text; a file you changed is kept and named on the
administrator's screen.

| File | What it does | Without CelikPanel |
|---|---|---|
| `/etc/nginx/conf.d/celikpanel-traffic.conf` | The log format `celikpanel_traffic` (`$msec $bytes_sent $request_length`) and a map that leaves certificate validation out | nginx keeps loading it; the per-site logs keep being written |
| `/etc/nginx/celikpanel-managed.d/<domain>/access-log.traffic` | One `access_log /var/log/celikpanel/traffic/<domain id>.log celikpanel_traffic buffer=64k flush=1m` line, read through the site file's `include .../*.traffic;` line, which is only in the blocks that log to the site's own access log (a block that only redirects to HTTPS keeps logging where it did). While the site shows a CelikPanel page (suspended, maintenance, traffic limit) it holds only a comment | Same |
| `/var/log/celikpanel/traffic/*.log` | The small per-site traffic logs (about 30 bytes per request). Your own `/var/log/nginx/<domain>-access.log` is unchanged | Rotated by logrotate (next row) |
| `/etc/logrotate.d/celikpanel-traffic` | Daily, three days kept, at most 100 MB before a rotation, compressed; nginx reopens its logs with `systemctl kill --kill-who=main --signal=USR1 nginx.service` | The operating system's logrotate keeps the logs small. If logrotate is not installed (possible on Arch) the administrator's screen says so |
| `/etc/dovecot/conf.d/90-celikpanel-quota.conf` | Dovecot's quota plugin (driver `count`) and its `quota-status` service, in the dialect of the installed Dovecot (2.3 or 2.4). Validated with `doveconf -n`; the previous file is put back when Dovecot refuses it | Mailbox sizes stay enforced |
| `/etc/dovecot/users` | Each mailbox line carries its size in both dialects: `userdb_quota_rule=*:storage=<n>M userdb_quota_storage_size=<n>M` | Same |
| `smtpd_recipient_restrictions` in `/etc/postfix/main.cf` | One element after `reject_unauth_destination`: `check_policy_service { unix:private/celikpanel-quota-status, default_action=DUNNO }`. Mail to a full mailbox is refused with 552; when Dovecot does not answer, mail is accepted as before | Same |
| `/usr/local/libexec/celikpanel-quota-warning`, `/etc/systemd/system/celikpanel-quota-warning.{service,timer}`, `/var/lib/celikpanel-quota-warning` | The 90% mailbox warning: Dovecot's quota warning runs the script on a save through Dovecot; the hourly timer runs it (`scan`) for mail Postfix wrote straight into the maildir. One message per crossing (a marker per mailbox, removed under 85%), delivered with dovecot-lda | Keeps warning |
| `/etc/ssh/sshd_config.d/` file access drop-in and `/etc/vsftpd/` per-account files | While a subscription's disk is full its accounts carry `readonly=1`: `ForceCommand internal-sftp -R ...` and `write_enable=NO`. An SSH (command line) account cannot be made read-only | Stays as last set; reopened by CelikPanel when under the limit |
| The site's PHP-FPM pool | `php_admin_flag[file_uploads] = off` while the disk is full, removed when under the limit | Stays as last set |

Nothing else changes: CelikPanel never edits fstab, the kernel command line or
file system flags. The disk measurement only reads (`nice -n 19 ionice -c3 du
-sx -B1`, MariaDB `information_schema`, PostgreSQL `pg_database_size`). The
Agent's own counting state is `/var/lib/celikpanel-agent-private/traffic/state.json`
(root only); removing the Agent removes only the counting, never a site.

To stop measuring traffic yourself: replace the contents of
`conf.d/celikpanel-traffic.conf` with a comment of your own and reload nginx;
CelikPanel then writes the per-site files without a log line and shows the
traffic as "not known" (no website is limited on an unknown number). To stop
the mailbox quota: move `90-celikpanel-quota.conf` aside and remove the
`check_policy_service` element, then reload Dovecot and Postfix.

## Customer separation R1: the tools' accounts, the shared PHP pool, `at` (alpha.147)

Source state with component tests; the native lab round is pending. Debian and
Ubuntu (on Arch Linux the tools and the pool stay as they were).

| What | What it does | Without CelikPanel |
|---|---|---|
| `/etc/php/<v>/fpm/pool.d/celikpanel-<tool>.conf` and the accounts `celikpanel-webmail`, `celikpanel-phpmyadmin`, `celikpanel-phppgadmin` | Each tool's own PHP-FPM pool under its own system account; data in `/var/lib/celikpanel-php-tools/<tool>/` | Keeps running; PHP-FPM reads the pool as any other |
| `/etc/nginx/conf.d/celikpanel-webmail.conf`, `celikpanel-dbtools.conf`, `celikpanel-webmail-origin-*.conf` | Hand each tool's PHP to its own pool's socket | Same |
| The access-control-list entry `user:celikpanel-webmail:--x` on `/var/lib/celikpanel-webmail` | Lets webmail's own account through the tree's closed root | Stays; `getfacl` reads it, `setfacl -x` removes it |
| `/etc/php/<v>/fpm/pool.d/www.conf.off-by-celikpanel` | The distribution's pool, switched off by a rename (dpkg keeps it so on upgrades) | Stays off; rename it back to `www.conf` to turn it on |
| `/etc/at.allow` | `at` for every account except the website accounts | Stays as last written: an account made later cannot use `at` until the owner adds it |

What goes with the panel: the rule that a PHP version never loses its last
pool. With the stock pool switched off, removing a version's last other pool
makes PHP-FPM refuse to start; rename the stock pool back first. Putting the
tools back on the web server's account by hand, in the right order (stock
pool first, the files back to the web group, the web server files back to the
stock sockets, the own pools removed, the accounts last), is in
[TENANT-ISOLATION.md §7](TENANT-ISOLATION.md).

## The database tool's units (slice S1, 9 December 2026)

Source state with component tests; no release offers the tool yet, and the
real-system step is pending ([DBMANAGER-JOIN-DESIGN.md](DBMANAGER-JOIN-DESIGN.md)
§D.9). The tool is panel automation: no website, mail, DNS, database,
scheduled job or certificate depends on it, and the owner keeps full access to
the databases with the engines' own clients.

| What | What it does | Without CelikPanel |
|---|---|---|
| `/etc/systemd/system/celikpanel-dbmanager@.service`, `celikpanel-dbmanager-http@.socket`, `celikpanel-dbmanager-control@.socket`, `celikpanel_dbmanager.slice` | Templates of one tool instance per subscription and the slice that bounds them all; no `[Install]` section, so nothing starts at boot | Sockets and instances already started keep running after the panel or the Agent stops, until they are stopped (the command below) or the server restarts; after a restart nothing starts them. `systemctl list-units 'celikpanel-dbmanager*' 'celikpanel_dbmanager.slice'` lists what runs |
| `/opt/celikpanel/bin/celikdbmanager`, where a release carries it | The carried program | Runs only behind a started socket above, until that is stopped or the server restarts |
| `/var/lib/celikpanel-agent-private/sandbox/dbmanager.json` (beside the sandbox ledger) | The Agent's seal and probe record: which unit texts CelikPanel wrote, the work a change still owes (a reload, stops), and the address-rule probe's verdict | Read by nothing but the Agent |
| TCP 1925 in the saved firewall rule set, where a release opens the tool's door | The tool's door | The saved rule set still lets 1925 in until the owner removes it; nothing listens behind it once the panel is stopped |

To stop and remove them by hand:
`systemctl stop 'celikpanel-dbmanager@*.service' 'celikpanel-dbmanager-http@*.socket' 'celikpanel-dbmanager-control@*.socket'`,
then remove the four files and `systemctl daemon-reload`; remove the program
and the record file; remove 1925 from the saved rule set with the firewall's
own tools.

## File access under the domain name (13 December 2026, D-052)

Source state with component tests; the real-system checks are open
([FILE-ACCESS-VIEW.md](FILE-ACCESS-VIEW.md) §9). Basic SFTP, FTP and the
command line keep working with the Panel and the Agent stopped or removed:
nothing of CelikPanel runs at boot for them.

| What | What it does | Without CelikPanel |
|---|---|---|
| `/etc/systemd/system/celikpanel-files-<account>.service`, one per account with file access | At boot, before sshd and vsftpd, binds the site's folder onto `/var/www/celikpanel/access/<account>/<domain>` with util-linux `mount --bind -o nosuid,nodev`, each mount and unmount under util-linux `flock` of `/var/www/celikpanel/access`; enabled for `multi-user.target` | Keeps attaching the folder at every boot. A unit you change is kept and named on the administrator's screen |
| `/var/www/celikpanel/access/` (root 0711), `access/<account>/` (root:<the account's group> 0750), the mount point, the command-line jail's folders, a `README` | Each account's closed-in root | Stays as it is |
| Three folders bound onto themselves, each shared in a peer group of its own (R4c, 17 December 2026): `/run/celikpanel-sandbox`, `/run/celikpanel-ftp` and, where an account has file access, `/var/www/celikpanel/access` ([SITE-SANDBOX.md](SITE-SANDBOX.md) §1a) | Made by the sandbox helper before a site's unit starts and by the Agent, so that a bind made below them after a site's program started does not reach that program's mount table | Harmless; gone at the next restart and made again at the next start of a site's program (the views' folder only where an account has file access). Before you unmount `/var/www` or remove `/var/www/celikpanel`, stop the views' units and run `umount -R /var/www/celikpanel/access` |
| The sshd drop-in's `ChrootDirectory`, `ForceCommand internal-sftp -d /<domain>` and record key `name=<domain>`; vsftpd's per-account `local_root` | Point SFTP, the command line and FTP at the account's root | Stays as last written |

To close one account's file access by hand: remove its `Match User` block and
its record line from the drop-in, `sshd -t`, reload ssh; remove it from
vsftpd's user list and its per-account file; then
`systemctl disable --now celikpanel-files-<account>`, remove the unit file,
`systemctl daemon-reload`, check with `findmnt` that nothing is attached under
`access/<account>`, and only then remove that folder. When it was the last
account with file access, `/var/www/celikpanel/access` may still be a bind
of itself (the row above): `umount /var/www/celikpanel/access` takes it away,
or it goes at the next restart. A drop-in you edited is yours: CelikPanel then changes no
account's access on this server, and its screen says so, until you remove the
file or put CelikPanel's version back. Leave
`/var/www/celikpanel/access` out of your own backups of `/var/www`: its
folders are views of the sites, not copies, and deleting inside them deletes
the sites' files.

## A site's folder is named after its domain (13 December 2026, D-053)

Each site's files are in `/var/www/celikpanel/sites/<domain>` (`public_html` and
the site's other folders inside it), in a `sites` folder that is root's, `0711`.
nginx's `root`, PHP's pool, units and the account's passwd home name that folder
in plain text, so the folder you find on the server is the one the name service
publishes. Nothing of CelikPanel is needed to read, back up or serve it. A
backup of `/var/www/celikpanel/sites` holds every site's files; it does not hold
the databases, mail or the certificate check folders, which stay where they were.

## Evidence

[Local validation](validation/native-dns-independence-20260912/README.md) covers
manual/automatic draft paths and a BIND-primary/PowerDNS-secondary pair. In two
disposable Debian 13 guests, both management services were stopped and their
standard binary paths removed by moving the binaries to a fixture evidence
directory. The primary was changed to a plain owner-written BIND configuration
with no CelikPanel include. Native catalog addition, record change, daemon
restarts were observed in PowerDNS without a panel API; catalog removal was not verified.
This establishes DNS operation for that tested pair, not full hosting removal
or whole-host reboot independence.

**Evidence correction (September 25, 2026):** The historical secondary catalog-removal response was `REFUSED` without an authoritative answer. It does not prove that PowerDNS unloaded the member zone. The native add/update/transfer/restart observations remain valid; zone removal and management-absent reboot of the pair remain open. See the [corrected fixture record](validation/native-dns-independence-20260912/README.md).

## Dependency audit and required follow-up

| Area | Observed dependency | Required resolution before removal support |
|---|---|---|
| DNS serving and transfer | Native named/pdns, native files/database and catalog; no panel process needed for tested replication | Retain DNS files/database, service accounts and daemon units. Detect owner edits before later panel writes. |
| Remote record automation | Requires the opted-in primary panel connector to create/change records | Optional; disable/remove credentials on explicit handover. Native existing DNS serving continues. |
| Mail host certificate renewal | Certbot deploy hook invokes `/opt/celikpanel/bin/agent --deploy-mail-host-certificate`; renewal is queued and deployed by the agent worker | Native Certbot deployment and service reload independent of the management agent, preserving atomic certificate publication, approved lineage and concurrent-change protections. |
| Firewall after host reboot | `celikpanel-firewall-restore.service` invokes the agent; persisted `firewall.nft` may be versioned JSON, not directly loadable nft syntax | Migrate to a native persisted ruleset and independent boot restore. Preserve other tables and reviewed SSH access; prove reboot and failed-restore behavior on supported platforms. |
| Node runtimes | Executables live below `/opt/celikpanel/runtimes` | Retain workload runtimes or migrate unit executable paths. Removing `/opt/celikpanel` recursively is not supported. |
| Website certificate renewal (D-040, 2026-10-30, in source) | Certificates issued from this change on: a lineage in `/etc/letsencrypt`, renewed by the operating system's certbot timer, nginx reloaded by the plain-sh hook `/etc/letsencrypt/renewal-hooks/deploy/celikpanel-site-certificates`; no Panel or Agent involved (renewal with no CelikPanel program measured in a disposable chroot against a local test CA). Certificates of earlier releases stay in the isolated store `/etc/celikpanel/certbot` and are renewed only by the running Panel until reissued. Mail SNI of a native site certificate names its live files; the same hook rebuilds `/etc/postfix/celikpanel_sni` (`postmap -F`) and reloads Postfix and Dovecot (measured) | A removal keeps `/etc/letsencrypt`, the hook, the site's nginx files including `/etc/nginx/celikpanel-managed.d/<domain>/` and the challenge roots under `/var/lib/celikpanel-agent/acme-http-01/`. Earlier-release certificates are reissued once before removal. A booted systemd timer, Ubuntu/Arch, Dovecot 2.3 and reboot remain open. |
| ACME challenge paths | `internal/hostingpath` uses `/var/lib/celikpanel-agent/acme-http-01`; earlier-release website Certbot work is `/var/lib/celikpanel/certbot` | Retain the challenge roots: native website renewals (D-040) validate through them with no CelikPanel program. Directory names do not alone imply a running-agent dependency. |
| Panel HTTPS renewal | Its deploy hook invokes the agent for panel certificate material | Panel-only lineage/hook cleanup must be separate from shared website/mail renewal; do not disable Certbot globally. |
| Website/mail/database data and configurations | Native services exist, but not every generated path, mail map, auth source or scheduled deployment has been certified for removal | Produce an exact retention manifest and prove web requests, DB transactions, mail delivery/authentication, cron and renewal with both management binaries absent. |
| Tenant cron | `cmd/agent/cron_rpc.go` writes native user crontabs. Since 2026-10-01, setup installs native cron only when it is absent and the panel never removes it | Preserve users/homes/crontabs and inspect the job commands for owner-selected panel dependencies. Native cron must remain enabled. Management-absent job execution is not yet natively proven. |

Relevant source: `cmd/agent/mail_host_certificate_linux.go`,
`cmd/agent/mail_host_certificate_renewal.go`,
`deploy/systemd/celikpanel-firewall-restore.service`,
`cmd/agent/firewall_rpc.go`, `cmd/agent/runtime_rpc.go`,
`cmd/agent/ssl_rpc.go`, `internal/hostingpath/path.go`.

Changing renewal or boot persistence is a separate migration with durability,
rollback and native acceptance requirements; replacing those paths with unchecked
shell copies would not meet D-022. No removal command is offered or certified by
this change. Panel removal must eventually be an owner-reviewed operation that
preserves all workload state and leaves a documented native administration path.


## Shared firewall policy contract (source stage)

D-025 invariants 1, 3, 6 / P0.5. The persisted firewall producer, reader and boot
ruleset preparation now share `internal/firewallpolicy`. The package imports only
the Go standard library and has no Agent, application database, license, host
command or filesystem dependency. The management Agent uses this same package
for v2 writing, exact legacy/v2 reading and restoring the reviewed TCP/UDP policy
with the current verified SSH ports and the saved SSH transition guard.

The stored v2 JSON, null/empty representation, size limit, canonical comparison
and exact legacy nft format stay unchanged. No schema migration or on-disk
normalization is performed. Unsupported versions, injected nft text, duplicate
JSON fields, altered canonical bytes and invalid configured SSH ports are refused.
The generated batch touches only `inet celikpanel_fw`, never the host ruleset.
Authority, secure file reads, SSH discovery, nft preflight, atomic application and
rollback still belong to the existing caller; a rendered plan is not kernel proof.

Race-enabled package tests and existing Agent firewall/port-reader tests pass.
This is the shared contract needed by the independent boot consumer, not its
activation. The installed boot unit still invokes Agent. Native consumer packaging,
owner-reviewed persistence/boot migration, failed-restore recovery and real
Agent-absent reboot acceptance remain open. Existing installations are unchanged.


## Independent firewall consumer: bounded native evidence

The source `cmd/firewall-restore` now reads the shared legacy/v2 policy without
Agent, application DB or licensing. [Debian AR evidence](../deploy/e2e/release-recovery/FIREWALL-BOOT.md)
proves an orderly reboot with both management binaries absent, fresh SSH access
and a retained unrelated nft table. The fixture uses the existing root-owned,
non-writable `celikpanel` group layout. There is no stored-schema transition.

The installed unit still uses Agent. Packaging, shared mutation exclusion,
upgrade/rollback retention, failed-boot recovery and the remaining native workload
matrix stay open; this result does not close P0.5 or certify panel removal.

The subsequent [shared exclusion source and native contention proof](../deploy/e2e/release-recovery/FIREWALL-BOOT.md#shared-process-exclusion-next-source-stage)
cover both the independent consumer and Agent entry points. Busy state preserves
unverified/ambiguous outcomes; the kernel releases exclusion after process death.
This closes the source-level shared-lock gap, not production activation or the
whole native concurrency/upgrade matrix.


## Versioned firewall artifact (not yet activated)

The build now packages `firewall-runtime/` separately from the application bin
resource. `celikpanel-firewall-runtime/v1` binds policy-reader version 2, exact
binary bytes, a native systemd unit and a generation derived from the binary and
frozen v1 unit template. The unit refers to an immutable path below
`/usr/libexec/celikpanel/firewall/<generation>/restore`. The same contract builds
and verifies the payload; unknown versions, noncanonical manifests, substituted
binaries and edited units are refused. Existing legacy/v2 policy bytes do not change.

The offline builder preserves unrecognized output and retains the previous known
build during atomic replacement. Normal archives and the source bootstrap carry
the same independent payload; the outer release checksum/signature covers it.
A checksummed artifact is not installation authority. The current installer and
installed boot unit remain unchanged until durable publication, unit transition
and rollback retention are implemented and proved.

Validation: race-enabled contract/builder tests, refusal of linked input and
owner-edited output, and two real Go 1.26.5 builds on WSL's Linux filesystem under
022/077 umasks produced identical payload bytes and 0755/0644 modes. The Windows
mount's synthetic 0777 modes were refused; no permission check was weakened.
This establishes artifact reproducibility, not full release/native activation.


## Durable firewall preparation (unit activation still pending)

The candidate recovery entry now supports `prepare-firewall-runtime --source
<absolute reviewed firewall-runtime directory> --transaction-fd 9`. It requires
root and the existing exclusive release-lock descriptor with no active transaction
markers. The caller must first admit the outer release; this internal command
cannot initiate an update, install a unit, apply firewall rules or start a service.
It is not dispatched to an older selected recovery executable.

Preparation shares recovery's pinned root-owned directory/file validation and
publishes only a complete verified generation below the fixed independent root.
Each file and its directory are synced before no-replace rename; the parent is
synced before reporting success. An existing generation is reverified and synced
on retry, never overwritten. Partial stages and old generations are retained.
Owner edits, substituted paths, unexpected files and changed source evidence stop
preparation before any unit transition. No policy or installed-unit format changes.

Root child-process tests pass for inherited-lock enforcement, active transaction
refusal, unsafe source metadata, late source/destination changes, collisions and
retained predecessors. Actual SIGKILL at first-file, durable-stage, published and
parent-durable boundaries is followed by successful idempotent preparation.
These are local Linux filesystem/process tests, not power-loss or native service
activation acceptance. The full runtime/CLI race suite and vet also pass. Automatic
installer/update wiring, exact unit transition, rollback helper retention proofs
and the remaining workload matrix are still open under P0.5.


The subsequent preflight wiring invokes preparation for releases carrying the
artifact: the normal updater does so before runtime promotion/coordinator
quiescence, and the fresh installer before foundation-intent publication.
Historical archives without the artifact keep their existing path. A refused
preparation halts that flow; incomplete preparation has its own
`firewall_runtime_preparation_unconfirmed` outcome instead of false unchanged
state. Real inherited-FD shell tests and the real extracted fresh-installer
function cover successful preparation and corrupt-payload refusal. This wiring
still does not switch the installed firewall unit to the prepared helper.


[Debian AR generation acceptance](../deploy/e2e/release-recovery/FIREWALL-GENERATIONS.md)
now proves the actual bundled native unit across three A/B/A boots with Panel
and Agent binaries absent. Both helper generations, saved policy and unrelated
native table remain intact. A preliminary incomplete table fixture is retained.
The generations are two builds of the same audited reader; this is not semantic
version migration or a normal application-update/rollback proof. P0.5 stays open.


## Packaged native unit transition (source stage)

D-025 invariants 1, 3, 4 / P0.3, P0.5. Offline distributions and source-bootstrap
releases now copy the exact bundled firewall unit into their reviewed systemd
payload. The source checkout's historical unit is retained for compatibility;
this does not certify direct source-checkout installation or panel removal.
The helper is prepared before coordinator downtime, and the candidate reader
then verifies the intended unit against its retained generation. Fresh packaged
installation performs the same proof before foundation intent is published.

The existing atomic old/candidate unit transition now also verifies the helper
required by its intended destination. A damaged candidate blocks publication,
including an otherwise idempotent retry, but cannot prevent rollback to a valid
legacy unit. An old independent unit requires its own retained helper to verify.
Unknown templates, owner edits, read errors, missing or changed helpers retain
evidence and stop the affected transition. Only the intended unit changes; both
helper generations remain outside application payload replacement. Policy
legacy/v2, artifact v1 and complete snapshot v6 formats stay unchanged.

Validation: full runtime/CLI race tests; root-owned read-only unit/helper proof
with changed, linked and unsafe evidence; real extracted fresh-install and update
preflights; atomic shell transition with destination-only helper refusal and old
rollback. These are source/component checks. Previous native A/B/A evidence uses
the exact bundled unit but not the normal application update body. Full signed
update/automatic rollback, failed-boot console recovery, Arch and the remaining
workload/renewal matrix remain open. No installed owner server is changed.


The subsequent [Debian AS/AT native update acceptance](../deploy/e2e/release-recovery/FIREWALL-UPDATE.md)
now covers the actual Agent signed worker with isolated fixture trust: a normal
update publishes the independent unit; a second worker is killed after candidate
unit/helper publication and native recovery automatically restores the old unit.
Both branches retain policy, the unrelated table, the helper and working HTTPS
across orderly boots. AS explicitly enabled boot after preserving its previously
disabled state; AT preserved its already enabled baseline. Production UI/trust,
Arch, failed-helper boot/console recovery and the rest of P0.5 remain open.

Arch AU now passes the same exact candidate-unit publication cut and automatic
rollback, followed by a distinct boot with policy, unrelated table, enablement and
HTTPS preserved. [Native evidence](../deploy/e2e/release-recovery/FIREWALL-UPDATE.md#arch-automatic-rollback-and-boot-au)
retains the preliminary baseline platform-cache refusal; it is not silently
counted as automatic recovery. Successful Arch forward update remains open.

[Shared mail certificate artifact v1](MAIL-CERTIFICATE-ARTIFACT.md) now removes
Agent coupling from receipt/pending/lineage parsing and certificate verification.
Actual Alpha81 producer bytes remain exact in the new shared and Agent readers.
This advances P0.4/P0.5 groundwork only; the native renewal consumer, hook migration
and management-absent renewal acceptance remain open.

The [shared descriptor reader](MAIL-CERTIFICATE-ARTIFACT.md#shared-descriptor-reader)
now serves actual Agent mail certificate reads without an Agent dependency. It
preserves historical file trust and rejects observed concurrent owner selection
changes without rewriting them. Native deployment/reload and renewal absence
acceptance remain open; no new artifact version or installed migration is claimed.

[Arch AV forward update and boot](../deploy/e2e/release-recovery/PLATFORM-UPDATE-AV.md)
now passes with the exact candidate helper/unit, retained owner enablement, policy,
unrelated table and HTTPS. The corrected Agent also changes from a native starting
refusal to a ready update check in the same PID/start/invocation after boot. This
supersedes the scoped open Arch-forward/same-process items above, not the remaining
P0.2/P0.3/P0.5 matrix, production UI/trust or independent renewal acceptance.

[Shared certificate publication exclusion](MAIL-CERTIFICATE-ARTIFACT.md#shared-publication-exclusion)
now uses the historical fixed flock identity outside Agent code, supports bounded
waiting and refuses replaced/owner-modified locks without normalization. Actual
Agent calls use it; root cross-process death/exclusion tests pass. This advances
P0.4/P0.5 shared-contract groundwork; native renewal publication, outer mutation
exclusion, hook migration and management-absent acceptance remain open.

[Shared native Certbot reader](MAIL-CERTIFICATE-ARTIFACT.md#shared-native-certbot-source-reader)
now supplies both actual Agent source paths from the same confined live/archive
implementation. Existing chain/lifetime/purpose checks remain in the caller, and
its adversarial source tests pass. This removes another P0.4/P0.5 duplication risk;
it does not activate a native renewal hook or close management-absent acceptance.


[AX mail acceptance](../deploy/e2e/release-recovery/MAIL-CONTRACT-AX.md) now proves
real shared-contract renewal, retained native TLS after an orderly Debian reboot,
and preservation of an owner-selected certificate plus pending work after replay
of a completed renewal. P0.4/P0.5 evidence is partial: renewal still invokes Agent
code; independent helper enrollment, retries, hook migration and removal remain
open. No installed owner panel was changed.


The [accepted mail TLS plan](MAIL-CERTIFICATE-ARTIFACT.md#shared-accepted-mail-tls-plan)
now has one v1 contract shared by actual Agent production and recovery readers.
Actual Alpha81 empty/SNI producer bytes are preserved exactly. Parsing accepted
intent does not establish current health or authorize native helper mutations;
the independent renewal transaction and its native acceptance remain open.


[Shared immutable mail publication](MAIL-CERTIFICATE-ARTIFACT.md#shared-immutable-publication)
now serves the actual Agent producer and preserves observed owner changes to
staged material/current selection. The [AY native trial](../deploy/e2e/release-recovery/MAIL-CONTRACT-AY.md)
passes real renewed TLS, orderly boot and owner-drift replay with this producer
and the shared accepted-plan reader. No schema migration or independent renewal
helper is claimed; Agent commit/recovery and service convergence remain required.


[Mail recovery cleanup](MAIL-CERTIFICATE-ARTIFACT.md#recovery-cleanup-shares-the-artifact-contract)
now uses the shared complete-generation validator rather than receipt-only
removal. Observed owner changes, selected generations and extra files remain
intact. Component/race evidence advances P0.4; no new native interrupted-recovery
or independent renewal claim is made.


[Retained AY owner-reviewed cleanup](../deploy/e2e/release-recovery/MAIL-CLEANUP-AY.md)
adds real native evidence for the shared cleanup path: refusal preserves owner
files, explicit owner resolution allows exact cleanup, and native mail/queued
renewal remain intact. This controlled uncommitted stage does not establish
crash/startup recovery or full P0.4/P0.5 completion.


[Shared host exclusion](HOST-MUTATION-EXCLUSION.md) now serves actual Agent
observation and the independently built recovery checker. It refuses replaced
or malformed lock evidence without normalization or FIFO waits, preserves the
existing outer flock identity, and proves inherited exclusion without releasing
it. Native-filesystem component/process and standalone-checker tests pass. Native
renewal enrollment/runtime initialization and the full P0.3-P0.5 matrix remain open.


[Native mail configuration sharing](MAIL-CERTIFICATE-ARTIFACT.md#shared-native-mail-configuration-contract)
now gives actual Agent producers and retained-plan comparison one tested contract,
with historical Alpha81 byte fixtures and owner-change/missing-observation tests.
This advances P0.4; configuration comparison is not renewal authority or service
health. Agent-independent renewal and the full P0.5 absence matrix remain open.


The shared Dovecot dialect observation now accepts the implemented 2.3/2.4
syntax only after a successful version command. Missing, malformed and failed
observations are unknown; an observed unimplemented version is unsupported.
Neither becomes an assumed 2.4 host. Actual TLS preflight stops before snapshot,
map preparation or configuration mutation; direct TLS and virtual-mail writers
also require verified dialects. Retained-plan readback cannot certify an unknown
dialect. Native configuration bytes and on-disk schemas are unchanged. Component
race tests cover nonzero exit with plausible output, empty/malformed/unsupported
observations, preserved untouched outcome, no later command, no raw-output leak,
and successful 2.3/2.4 parsing; existing mail tests and vet pass. Native acceptance
is still pending at this source stage. Other version probes and the full
independent renewal transaction remain open.


[Subsequent AY native dialect acceptance](../deploy/e2e/release-recovery/MAIL-DIALECT-AY.md)
now verifies the shared host lock and native retained-plan readback on the exact
current source. A real failing version executable prevents configuration work;
configuration, ledger, queued renewal and trusted SMTP/IMAP leaf stay unchanged.
This closes the bounded native observation check, not independent renewal,
complete effective native configuration verification or crash recovery.


[Shared service mutation ledger](SERVICE-MUTATION-LEDGER.md) now puts actual
Agent producers and independent recovery readers behind one v1 artifact contract,
including every direct-publication receipt and active-pointer invariant. Old
producer bytes are retained as compatibility fixtures; unreadable oversized
writes are refused before staging. This advances P0.3/P0.4. It does not establish
host idleness by itself or complete native independent renewal and fault acceptance.

### Mail renewal pre-publication observation (2026-09-22)

The [current-configuration barrier](MAIL-RENEWAL-OBSERVATION.md) connects the
shared native observation to actual initial issuance and queued renewal. Owner
configuration disagreement/unknown observation now stops before certificate
staging; pending source and existing native settings are retained. No persisted
schema migration. Post-publication owner-safe recovery and independent renewal
remain open; this bounded change does not close P0.4/P0.5.

The [disposable management-absent PowerDNS reboot trial](../deploy/e2e/dns-kill-matrix/NATIVE-PDNS-MANAGEMENT-ABSENT-BOOT-20260925.md) passed one native serving slice: after corrected-Agent same-request adoption recovery, the active parent and deleted child answered the required authoritative UDP/TCP SOA probes before and after an orderly Debian reboot. Panel and Agent units were disabled/stopped and their standard executable paths absent during reboot; native pdns.service remained enabled and active. Other CelikPanel files were retained. This is not complete removal, pair transfer, owner-edit or other-workload proof, and P0.5 remains open.