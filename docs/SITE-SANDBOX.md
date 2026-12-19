# Site sandbox

*alpha.119 · In source and component-tested. Smoke-run once on WSL Debian 13
(systemd 257). The escape matrix on the five supported systems is still
pending in the lab.*

*S4 R2b (22 November 2026) · A site's scheduled tasks run as timers in its slice
(§9); the SMTP block lets its members reach this server's own submission service at the
server's own addresses, only while that service is CelikPanel's own (§3).*

*2 December 2026 (the owner's decision) · The SMTP block refuses port 25 everywhere and this
server's own ports 465 and 587 (unless its own submission service is open to sites, as before),
and lets sites reach ports 465 and 587 of every other server: a site can send through an outside
mail provider (§3).*

*alpha.127 · Node.js sites joined the sandbox (§1, §6, §7). In source and
component-tested; the Node.js items of the escape kit (19, 20, with the
matrix under a Node.js site's unit) were smoke-run on WSL Debian 13 (systemd
257, Node.js 22.23.4). The lab round on the five systems is still open.*

Turkish: [SITE-SANDBOX.tr.md](SITE-SANDBOX.tr.md).

Every customer program runs in one systemd sandbox. That covers the AI and
automation service apps (`celiksvc-<id>`, and their install step
`celiksvcinst-<id>`), Python apps and uploaded programs (`celikrt-<id>`),
and since alpha.127 Node.js sites (`celikapp-<site id>`, and their install
step `celikappinst-<site id>`).
CelikPanel treats every program as arbitrary code. An uploaded Go binary can
start Python, so the security boundary is the sandbox. Which languages the
server has installed does not matter.

The code is in `internal/sitesandbox`. Service apps render their units
through it (`internal/serviceapps`). The runtime workstream uses it for
Python apps and uploaded programs. Node.js sites render theirs through
`internal/nodesite`. Uploaded programs are described in
[RUNTIME-APPS.md](RUNTIME-APPS.md).

## 1. What every sandboxed program gets

| Area | Settings |
|---|---|
| Account | `User=`/`Group=` is the site's own account, never root. `NoNewPrivileges`, an empty `CapabilityBoundingSet` and `AmbientCapabilities`. `RestrictSUIDSGID` for the service apps, Python apps, uploaded programs and Node.js sites; a site's own PHP service and its tool steps (§10) do not carry it. A site's document folders are set-group-ID with the web server's group, and PHP applications make new folders with their parent's mode (WordPress's uploads, for example), which `RestrictSUIDSGID` refuses. Without it the site's PHP can set the set-user-ID and set-group-ID bits on the site's own files, as the PHP of every site in the shared PHP service always could on its own files, and as the site's account can through SFTP or the SSH command line where the server's owner has given the site file access (FTP cannot: it keeps only the permission bits). What still holds: inside every unit of the site `NoNewPrivileges` makes a set-ID program gain nothing; the account holds no capability; it cannot give a file to another account, nor to a group it is not a member of. |
| Files | `ProtectSystem=strict`, `ProtectHome`, `PrivateTmp` (/tmp and /var/tmp are the unit's own and gone after a stop), `PrivateDevices`, `UMask=0077`. The hosting tree is an empty read-only `TemporaryFileSystem` with only the program's folder bound back in, from the helper's root-owned mount point (§1a). That folder is the only writable path. |
| Hidden paths | `/run/celikpanel` (the Agent socket), `/run/php` and `/run/php-fpm` (every site's PHP-FPM socket), `/etc/celikpanel`, `/var/lib/celikpanel*`, `/var/log/celikpanel`, `/root`, `/opt/celikpanel/toolchains`, `/var/spool/postfix` (with it the `sendmail` drop), and last `/run/celikpanel-ftp` (the closed-in folders of the sites' additional FTP/SFTP logins, §2.2). |
| Kernel | `ProtectKernelTunables/Modules/Logs`, `ProtectClock`, `ProtectHostname`, `ProtectControlGroups`, `RestrictNamespaces`, `RestrictRealtime`, `LockPersonality`, `RemoveIPC`, `PrivateIPC`. |
| System calls | `@system-service`, minus `@debug @mount @raw-io @reboot @swap @module @cpu-emulation @obsolete @keyring` and `process_vm_readv`/`process_vm_writev`, and since R5a (17 December 2026) minus `io_uring_setup io_uring_enter io_uring_register` on a line of its own (`SystemCallFilter=~io_uring_setup io_uring_enter io_uring_register`; not in the database tool's own instance, which runs CelikPanel's own program). A refused call fails with "Operation not permitted" (`SystemCallErrorNumber=EPERM`). Native architecture only. A program that asks for io_uring is told it is not permitted (the kernel's own answer where io_uring is switched off): Node.js goes on without it (measured); a program that requires io_uring does not run. |
| Processes | `ProtectProc=invisible`, so other users' processes are not visible. |
| Network | `RestrictAddressFamilies=AF_INET AF_INET6 AF_UNIX AF_NETLINK`, so there are no raw or packet sockets. `IPAddressDeny` blocks link-local (169.254/16, fe80::/10) and the metadata addresses fd00:ec2::254 and 100.100.100.200. `SocketBindAllow=tcp:<own ports>` plus `SocketBindDeny=any` means the program can bind only its own loopback ports: no other port, no port 0, no UDP. |
| Mail | The SMTP egress block (§3). |
| Limits | `MemoryMax`, `MemorySwapMax=0`, `CPUQuota`, `TasksMax` and `LimitNOFILE` from the administrator's limits, plus `LimitCORE=0`. `LogRateLimitIntervalSec=30s`/`LogRateLimitBurst=1000`. `StartLimitIntervalSec=300`/`StartLimitBurst=5` in `[Unit]` (a site's own PHP service: `600`/`10`, §10). |

**Additions by kind:**

- **Python apps and uploaded programs** also get `ProcSubset=pid`.
- **Python apps get nothing more** than the base set and `ProcSubset=pid`:
  no `MemoryDenyWriteExecute` and no `NoExecPaths`/`ExecPaths`. An
  interpreter executes its own extension modules from its environment, and
  some packages generate code at run time, so these would break ordinary
  apps. A Python app can therefore start other programs of the server,
  `/bin/sh` included; what they reach is what this sandbox allows. Its
  environment build runs as the transient unit `celikrtbuild-<id>`: the
  same account and sandbox, no listening port, outbound open for PyPI, the
  SMTP block in place ([RUNTIME-APPS.md §18](RUNTIME-APPS.md)).
- **Uploaded programs** also get `MemoryDenyWriteExecute`, `NoExecPaths=/` and
  `ExecPaths=<app folder> /usr/lib /usr/lib64 /lib /lib64`. These are defence
  in depth, not the boundary. They make `/bin/sh`, `python3` and
  `ld.so /usr/bin/python3` fail. A program whose owner turned on "This
  program compiles code while it runs" (D-049, where the right is included)
  gets the same unit without `MemoryDenyWriteExecute`, with a comment saying
  so; everything else stays, and the proof follows the Panel's record
  ([RUNTIME-APPS.md §7a](RUNTIME-APPS.md)).
- **Service apps** keep alpha.118's full `/proc` view. Node.js reads
  `/proc/cpuinfo` and `/proc/meminfo`, and this has not been measured with
  n8n yet.
- **Node.js sites** (alpha.127) get the base set with the full `/proc` view
  (as the service apps: `os.cpus()` would see no processor, and code that
  sizes a worker pool from it would start none; `ProtectProc=invisible`
  still hides every other account's processes). No `MemoryDenyWriteExecute`
  (V8 compiles JavaScript at run time) and no `NoExecPaths` (npm runs the
  project's scripts with `/bin/sh`). In addition:
  - **One Node.js version.** `/opt/celikpanel/runtimes` is an empty read-only
    `TemporaryFileSystem` with only the site's chosen version bound back in
    read-only (`BindReadOnlyPaths=/opt/celikpanel/runtimes/node/<version>`).
    A version the site's plan does not allow cannot be started by its full
    path; the source is root's, outside the hosting tree.
  - **Its own folder.** The app folder is the site's document root
    (`<site home>/public_html`), bound by the helper like any app folder
    (§1a). `HOME` is `<document root>/.home` (npm's cache is `HOME/.npm`).
    `PATH` is the version's `bin`, then `/usr/bin:/bin`.
  - **Its own port.** The port the site was given (1024–65535, as before:
    the Panel checks it against every other site's); `SocketBindAllow` lets
    the program bind only that one. `PORT`, `HOST=127.0.0.1` and
    `NODE_ENV=production` are set.
  - **The start command** stays the customer's shell command line, run as
    `ExecStart=/bin/sh -c "<command>"` as the site's account inside the
    sandbox. It is written so that the shell receives exactly what was typed
    (`%` as `%%`, `$` as `$$`, `\` and `"` escaped; a line break refused).
  - **Limits** (fixed in this release; a Node.js site had none before):
    `MemoryMax=1536M`, `CPUQuota=200%`, `TasksMax=512`; the install step gets
    `MemoryMax=2048M`.
  - **The install step** `celikappinst-<site id>` (the Hosting tab's "Install
    packages and build"): a transient unit, the same sandbox without a port,
    outbound open for the npm registry and the SMTP block in place. It runs
    `<version>/bin/node <version>/lib/node_modules/npm/bin/npm-cli.js ci`
    (`install` without `package-lock.json`) `--no-audit --no-fund
    --foreground-scripts`, then `npm run build --if-present`, as separate
    command lines. It runs only for a site whose unit is already in the
    sandbox; the running application is not touched.

**Additions on systemd 257 and later:** `PrivatePIDs=yes` (the program is
PID 1 of its own namespace) and `ProtectControlGroups=strict`.

**Transient units** (the Python build `celikrtbuild-<id>` and a service
app's install `celiksvcinst-<id>`, started with `systemd-run --property`)
get the same settings, but in the form that systemd-run parses
(`sitesandbox.TransientDirectives`). systemd 257's systemd-run reads
`ProtectControlGroups=` only as a boolean and refuses `strict`, while a unit
file accepts it. So a transient unit gets `ProtectControlGroupsEx=strict`,
which has the same effect. In alpha.119 lab round 2, every Python build
failed with "Failed to parse ProtectControlGroups: strict". Every property
name passed to systemd-run is listed in
`sitesandbox.TransientPropertyMinimums`, with the oldest systemd whose
systemd-run parses it, and tests check every list against systemd 249, 252,
255, 256, 257, 258 and 262. The rendered lists were run with systemd-run
on systemd 257 (Debian 13) and 262 (Arch).

## 1a. How the app folder gets into the sandbox

systemd resolves the paths of a unit as root, on the host, and follows
links: the source of `BindPaths=` and `EnvironmentFile=`. The site's account
owns its site home. It can rename its app folder and put a link in its
place, between CelikPanel's checks and a start, or before any later restart.
If the unit named the folder, systemd would bind whatever the link points
to: another site's folder or `/etc/celikpanel`. Unix permissions would still
apply, but the sandbox must not depend on them.

So no unit names a path inside the site home on the host. Each sandboxed
unit requires a **bind unit**, `celikpanel-sandbox@<unit name>.service`
(`Requires=` and `After=`), made from the template
`/etc/systemd/system/celikpanel-sandbox@.service`. The bind unit has no
sandbox at all and runs the **sandbox helper** as root in the host's mount
namespace (a separate unit is needed: systemd sets up `BindPaths=` and
`TemporaryFileSystem=` for every command of a unit, `ExecStartPre=+`
included). Before the sandboxed unit starts, the helper:

1. Reads the sandboxed unit's own `User=`, `BindPaths=` and
   `EnvironmentFile=` from systemd (`systemctl show`). Nothing else tells it
   which folder to bind.
2. Opens the app folder from `/var/www/celikpanel`, one folder at a time
   (`sites`, then the site's home `sites/<domain>`, D-053, then the folders
   below it), with `openat2(RESOLVE_BENEATH | RESOLVE_NO_SYMLINKS |
   RESOLVE_NO_MAGICLINKS)`. A link anywhere on the way is refused. Below the
   site home, a mount point is refused too (`RESOLVE_NO_XDEV`).
3. Checks the owners: root owns the hosting base and its `sites` folder, and
   nobody else may write to them. The site's account owns the site home and
   every folder below it. The account's home must be that site home, and it
   must be a regular account (uid 1000 or above).
4. Binds the opened folder, by its descriptor and never by its name, onto
   `/run/celikpanel-sandbox/<unit>/app`, `nosuid` and `nodev`, not
   recursively (`open_tree`, `mount_setattr`, `move_mount`; on a kernel
   without them, `mount` of `/proc/self/fd/<n>`). It then checks that the
   mount point shows that very folder. `/run/celikpanel-sandbox` and each
   unit's folder are root's, mode 0700.

**The roots' own mounts (R4c, 17 December 2026; corrected the same day).**
Before step 4 the helper takes the lock of `/run/celikpanel-sandbox` (a
`flock` of the folder) and makes the folder a mount point of its own,
**shared in a peer group of its own** (not `/run`'s or `/`'s;
`sandboxbind.EnsureRootMount`); it holds the lock until its bind is made. A
unit's mount namespace is a copy of the host's and keeps receiving the host's
later mounts and unmounts (systemd's default, unchanged: the owner's disks
still come and go in every unit, D-022). Every site unit and task hides
`/run/celikpanel-sandbox` (§2.3): that unmounts, in its own view at its
start, its copy of the folder's mount with the binds that existed then, so a
bind made later, which reaches only copies of that mount, has nothing to land
on there. Its own `BindPaths=` source lies below that folder and still works:
systemd resolves a bind's source on the host's tree, not in the view it
builds. Every other namespace (the Panel, the mail servers, systemd-logind, a
unit the owner changed, the database tool's instance) holds a copy that
receives the later binds and their unmounts alike, so a site's folder is never
kept busy after its unit stopped: the owner who stops the sites can unmount
the disk that holds them. A namespace that already existed when the folder
got its own mount (on a running server updated from alpha.170) keeps a copy
that the host passes nothing on to any more: measured on systemd 257, it holds
none of the old binds and gets no later one until it restarts. (The first form of R4c made the folder **private**;
review B measured that a service started while a site's bind existed then kept
that bind, and the owner's disk with it, after the site stopped and the disk
was unmounted: D-022's harm. The shared form was measured in the correction
round: the disk is free.) The price: a unit that does not hide the folder sees
later binds as under alpha.170 (§2.3). The table tells the states apart, and
each is handled idempotently under the lock:

- no mount point, nothing mounted below it (every boot: `/run` is empty): it
  is bound onto itself, made private, then shared (a group of its own);
- no mount point, binds below it (a running server updated from alpha.170):
  it is bound onto itself **recursively**, so each bind is at its own path on
  the new layer at once, the new layer is made private, then shared, and each
  old bind, which the new layer now hides, is detached through a descriptor of
  the folder opened before. A unit's stop still finds its bind. (Measured: a
  `tmpfs` over the folder, or a bind onto itself that is not recursive, hides
  the existing binds and leaves them behind; a recursive bind alone leaves the
  old ones hidden; `--make-private` of a folder that is no mount point fails.)
- a mount point of its own that is still a peer of the mount it hangs on (a
  helper killed before the change of propagation) or a slave: made private,
  then shared; a private one (a helper killed between the two changes): made
  shared; one shared in a group of its own: nothing is done;
- a mount point of its own with binds still hidden below it (a helper killed
  between the recursive bind and the end of the old layer's detach): the top
  layer, which holds only copies, is made private and detached, and the
  recursive way runs again. Measured for a kill after the recursive bind,
  after the private step and after the shared step: every bind is once at its
  path afterwards, a running unit keeps reading its own folder, its stop finds
  its bind, nothing is left behind (the top must be made private first: while
  it is a peer of `/run`, detaching it took the hidden binds with it). Where
  the top layer alone holds a bind (a kill in the middle of the old layer's
  detach, a window of microseconds), nothing is changed: the run names the
  hidden binds, Problems now shows the line below, and they stay until the
  server restarts (no mount survives a restart). Outside that case nothing is
  hidden and nothing is left behind.
- (R4c6) a top mount that is not the folder bound onto itself is the server
  owner's: a file system or another folder he mounted there by hand. The
  helper's layers are always the folder's own path on the device the folder
  lies on, so the table tells them apart (`OwnersTopMount`: the root field and
  the device of the top mount against those of the folder below it). Such a
  mount is never made private, shared or detached: the run names it, Problems
  now shows the line below, every unit starts as before, and a step with a
  site's account runs nothing until the owner moves it or the server restarts
  without it. One already shared in a group of its own is used as it is.

The same is done, by the same helper, for the logins' jails' root
`/run/celikpanel-ftp` (before every unit's bind and every `ftp-bind`) and for
the file-access views' root `/var/www/celikpanel/access`. That one lies on the
owner's own file system and is made a mount point only while a view is
mounted below it or is about to be (an account's folder waits there for its
view): by the Agent right before it starts a view's unit, and by the helper
and the Agent's site view check (§2.3) when the table shows a mount below it
or an account's folder is there. A server without file access keeps an
ordinary folder there. At every boot of a server with file access the views'
units and the sites' helpers meet at that folder under one lock: the first
helper makes it a mount point of its own (bound onto itself, or recursively
when views were mounted before it), and a view mounted after that lands on the
new layer, which every site unit hides. Each view unit takes the lock around
its mount and unmount lines (util-linux `flock` of the folder, [FILE-ACCESS-VIEW.md](FILE-ACCESS-VIEW.md)
§2), so no view lands on a layer that is being replaced. It needs no part of
CelikPanel but the helper, a native file (§4), and util-linux. Where the kernel
refuses (an unusual kernel or a container), the unit starts exactly as before,
the journal says so in two languages with the command that shows it
(`findmnt -o TARGET,PROPAGATION <folder>`), and the panel's Problems now has
one line for it (§2.3).

The helper reads no environment file. A unit's values come only from root's
own file outside the hosting tree, which the Agent writes without following
links: `/etc/celikpanel-svcapps/celiksvc-<id>.env` for a service app (the
alpha.118 security fix, [AI-APPS.md](AI-APPS.md) §5) and
`/etc/celikpanel-runtime/` for a runtime app ([RUNTIME-APPS.md](RUNTIME-APPS.md)).
Nothing in the site's folder, and no copy of it, becomes a unit's environment.

The sandboxed unit has `BindPaths=/run/celikpanel-sandbox/<unit>/app:<app folder>`:
the program sees its folder at the usual path, inside the otherwise empty
hosting tree. `WorkingDirectory=`, `ExecPaths=` and `ExecStart=` name that
path too, but systemd resolves them inside the sandbox, where it is the
bind. The mount holds the folder itself, so renaming the folder or swapping
it for a link later changes nothing for the running program.

The bind unit is `PartOf=` the sandboxed unit: every start, stop and restart
of the sandboxed unit (by the panel, the owner or the boot) starts, stops or
restarts it too, and every start checks again. It also stops by itself when
the sandboxed unit no longer runs (`StopWhenUnneeded=`), so a program that
has exited is checked again at its next start. An automatic restart after a
crash (`Restart=on-failure`) keeps the mount it already checked.

The helper fails closed. If a check or the mount fails, the bind unit fails
and the sandboxed unit does not start ("a dependency job failed"). The bind
unit's journal names the folder and the reason in English and Turkish
(`journalctl -u celikpanel-sandbox@<unit name>`). The panel shows
`app_folder_not_real` (a link, not a folder, a mount point: the customer puts
the real folder back) or `app_folder_not_owned` (the administrator corrects
the owner). The Agent runs the same walk, without the mount, before it
writes or starts a unit, and after a start fails. Stopping the bind unit
removes the mount.

**No root command receives the customer's environment through a dynamic
loader.** systemd gives every command of a unit the unit's environment, and
that environment carries values the customer sets. The sandboxed unit's only
root commands are the helper's `egress-add`/`egress-remove` (§3): the helper
is a static Go program, ignores its environment, and starts nft with an
empty one. Before generation 3, the units ran nft directly as root with that
environment.

**The helper** is the Agent binary started under the name `sandbox-helper`.
The Agent copies itself to `/usr/lib/celikpanel-sandbox/sandbox-helper`
(§4), so the units keep starting when CelikPanel is removed.

| System | Kernel | `openat2` (5.6) | `open_tree`/`move_mount` (5.2) | `mount_setattr` (5.12) | systemd |
|---|---|---|---|---|---|
| Ubuntu 22.04 | 5.15 (GA), 6.x (HWE) | yes | yes | yes | 249 |
| Debian 12 | 6.1 | yes | yes | yes | 252 |
| Ubuntu 24.04 | 6.8 | yes | yes | yes | 255 |
| Debian 13 | 6.12 | yes | yes | yes | 257 |
| Arch | current | yes | yes | yes | 258+ |

The helper accepts three kinds of app folder: a runtime app's
`<site home>/app`, a service app's `<site home>/apps/<app>` and, since
alpha.127, a Node.js site's document root `<site home>/public_html`.

The systemd side (a template unit, `Requires=`/`After=`/`PartOf=`,
`BindPaths=source:destination`, `Type=oneshot` with `RemainAfterExit=`) is
older than every supported release. On a kernel without `openat2` the
helper refuses to start anything (`app_folder_unreadable`); it never falls
back to a walk by name. It was run once on WSL Debian 13 (systemd 257,
kernel 6.18): the bind, writes from the site's account, a swap to a link
while running (the program kept its own folder), the refused restart and the
clean stop. The five systems are still to be measured in the lab.

## 2. Per system, and the reduced level

Each directive is written only where the host's systemd has it. Where
systemd would accept a BPF directive but silently not enforce it, that
directive is left out.

| Directive | Needs | Ubuntu 22.04 (249) | Debian 12 (252) | Ubuntu 24.04 (255) | Debian 13 (257) | Arch (258+) |
|---|---|---|---|---|---|---|
| ProtectProc, ProcSubset | 247 | yes | yes | yes | yes | yes |
| PrivateIPC, ExecPaths/NoExecPaths | 248 | yes | yes | yes | yes | yes |
| SocketBindAllow/Deny | 249 + BPF | if BPF | if BPF | if BPF | if BPF | if BPF |
| IPAddressDeny | 235 + cgroup v2, no named resolver inside the refused addresses (§2.1) | yes (expected) | yes (expected) | yes | yes | yes |
| PrivatePIDs, ProtectControlGroups=strict | 257 | — | — | — | yes | yes |
| SMTP egress block | nft `socket cgroupv2` + cgroup v2 | probe accepted the table (nft 1.0.2, alpha.123 lab) | yes (expected) | yes (expected) | yes (expected) | yes (expected) |

Ubuntu 22.04 and Ubuntu 24.04 are treated the same (owner decision, 2026-11-05). Both measured
**reduced** in the alpha.123 lab with the single gap `bpf_missing` (systemd 249 and 255 are built
without BPF), so programs, Python apps and service apps get the same directives, the same proof and
the same offering on both; only the distribution Python differs (3.10 and 3.12). Debian 12 is also
reduced; Debian 13 is full. Nothing in the code is keyed to the distribution: the level comes from the
measured capabilities (`TestUbuntu2204SandboxIsTheSameAsUbuntu2404`).

The Agent's read-only probe (`SandboxCapsV1`) collects four facts. It asks
`systemctl --version` for the systemd version and `+BPF_FRAMEWORK`. It checks
for cgroup v2. It runs `nft --check` on the egress table, which applies
nothing. It changes nothing on the server.

The level is **full** when all of these hold: systemd 249 or later, BPF,
cgroup v2, and nft can load the egress table. Otherwise the level is
**reduced**, and the screen names each gap:

- `systemd_old` or `systemd_unknown`: systemd is older than 249, or its
  version could not be read.
- `bpf_missing`: the port-binding rule is not enforced. The listen check
  still stops a program that opens a public address. The metadata block is
  not part of this gap (§2.1).
- `cgroup_v2_missing`: the cgroup v2 hierarchy is not mounted (neither the
  metadata block, the port-binding rule nor the SMTP block can attach).
- `nft_cgroup_missing`: there is no mail block. On this host, programs can
  send mail through the local mail server.

Two facts are shown beside the gaps as **notes** (11 December 2026,
`sitesandbox.Note`). A note is not a gap: it does not make the host reduced,
it is never part of what the administrator accepts, and it closes no
operation. Deploy, Start, Restart, a backup restore's start and every other
gate that reads the level or the gaps behave exactly as on the same host
without the note, and an acceptance recorded before a note appeared stays
valid (`TestTheTwoNotesCloseNothing`,
`TestTheNotesChangeNoGateOfTheProgramsAndNoAcceptance`). The screens show
each note as its own line, at either level:

- `resolver_in_block`: a name server `/etc/resolv.conf` names (one of the
  first three, the ones the resolver library asks) lies inside the refused
  metadata addresses, so the metadata block is not written (it would stop the
  programs' name lookups); the screen names the address (§2.1). Nothing has
  to be done and nothing is closed.
- `container`: systemd says the server runs inside a container
  (`/run/systemd/container`; the screen names the manager it reports). There
  the metadata block and the port-binding rule may be without effect, and
  CelikPanel cannot confirm them. Nothing is closed by this; the server's
  owner can find out on the host that runs the container.

A runtime is offered at the reduced level only when the administrator
accepts the named gap (`sitesandbox.Permit`). The service apps were offered
before levels existed. They run at the level the host enforces, and the
administrator's page shows it. Node.js sites existed before levels too and
run the same way: at the level the host enforces, shown with its named gaps
under Components → Node.js. Ubuntu 22.04 and 24.04 give them the same unit
(`TestNodeUbuntu2204IsUbuntu2404`).

### 2.1 The metadata block without the BPF framework (10 December 2026)

`IPAddressDeny=` uses systemd's own cgroup socket program, not the BPF
framework (`+BPF_FRAMEWORK` in `systemctl --version`), which only
`SocketBindAllow=`/`SocketBindDeny=` need. systemd's own page names the
kernel's support only: "Note that these settings might not be supported on
some systems (for example if eBPF control group support is not enabled in the
underlying kernel or container manager). These settings will have no effect in
that case." (`systemd.resource-control(5)`, systemd 257). In the lab of
9 December 2026, on Ubuntu 24.04 (systemd 255, `-BPF_FRAMEWORK`) and on
Debian 13 (systemd 257), a unit with `IPAddressDeny=169.254.169.254` could not
reach that address, and a service that was already running could not reach it
at its next try once the line was in its file and systemd had reloaded, with
the same process and no restart. Ubuntu 22.04 and Debian 12 were not measured.

Until this release the line was left out wherever systemd lacked the BPF
framework (every release since site sandboxes, alpha.119), so no site unit on
Ubuntu 22.04, Ubuntu 24.04 or Debian 12 had it. Since then it is written
wherever cgroup v2 is mounted and no name server lies inside the refused
addresses (`Caps.AddressBlockEnforced`, below), for every kind, and the proof
expects it there. "Written" means written where systemd can enforce it: a
kernel without the cgroup socket program is not detected, and inside a
container the note `container` says the block may be without effect.

**A name server inside the refused addresses (11 December 2026).** The line
has no port. Where `/etc/resolv.conf` names a name server inside the refused
addresses (a cloud's link-local resolver, or an IPv6 link-local address), the
line would stop every name lookup of a site's programs. There it is not
written, the step below takes it out of the units that carry it, and the note
`resolver_in_block` names the address; it closes nothing (§2). While the reach
table (§11) is in force it still refuses the metadata addresses, apart from
name lookups at the named resolvers (§11.1, rule 3). A server owner who wants
the block as well points name lookups at a local resolver; the block is then
written by itself at the next check. The file is read with the reach table's
reader; a missing file, or one that names no name server, counts as the
loopback resolvers, as for the reach table. Only the first three name servers
count for the condition, as the resolver library asks only those
(`sitesandbox.ResolverLibraryMax`); any one of them inside is enough. The reach
table's own reading is not cut.

**Units written before (the step after the start).** A unit made fresh for
each run (a tool step, a Python build, a service app's install) follows the
condition from its next run. A scheduled task's units are written again once
by the reconcile after the start, and again once whenever the condition
changes (the applied record holds it); a task follows it from its next run; no
timer or task is restarted. That costs at most one `daemon-reload` for each
site with scheduled tasks, once after this release and once each time the
condition changes. The long-running units (programs, Python
apps, service apps, Node.js sites, a site's own PHP service) are written again
only by an operation on that program or site, so the side doors step, once
after each panel start, brings the one line in place to what this release
renders, in both directions (added where the block holds, taken out where a
named resolver lies inside the refused addresses):

- only in CelikPanel's own unchanged unit of the current generation (its seal
  verifies), right after its `InaccessiblePaths=` line where this release
  renders it, sealed again as the move into the limits seals `Slice=` (§8.4);
  the one line is the only change, and the rest of the unit stays as the
  earlier release wrote it;
- each unit under the lock every other change of that program or site takes,
  while the move into the limits and the panel's update are held off; a unit
  a kept move record names waits for that record's put-back; the file is read
  again just before the write and left if it changed meanwhile;
- then one `systemctl daemon-reload`. Nothing is stopped, started or
  restarted.

For a few minutes after an update, until this step has run, the units written
before run as the earlier release wrote them. A unit the server's owner
changed (or a link in its place), a file without CelikPanel's header and a
scheduled task's unit the owner changed are never changed. Whether such a unit
carries the line is decided from what systemd loaded, not from reading files:
one read-only `systemctl show` of those units (`IPAddressDeny`), judged as a
set whatever its order and whatever else is in it, so every drop-in folder
systemd reads and its reset rule count, and an owner's change counts once they
ran `daemon-reload`. Where the block holds, one that does not carry it is named
in Problems now with the line to add (the owner acts; a file without a header
is named for what it is, not as the owner's change). Where it does not hold,
one that still carries it is named with its file, because its own name lookups
stop: the server's owner takes the line out of that file or its drop-in and
reloads, or points the server's name lookups at a local resolver; the entry
leaves by itself at the next check. A unit systemd could not be asked about
now is named as such (it waits), never as the owner's. A unit of an earlier
generation (1 or 2) is named for what it is in both directions: the
administrator's sandbox refresh (§6) writes it again in full, in this
release's form. A unit that could not be changed stays as it was, and
Problems now says whether it waits by itself or the administrator looks at
why; a reload systemd refused is named too; a reason code this Panel does not
know (from a newer Agent) is one plain line that the journal holds the detail
and the next check looks again, never a verified failure. The Panel's hourly check runs this
part again (only this part, only when the server is quiet) while its answer
names anything, or when the condition changed, so a line whose cause is gone
leaves within about an hour. Repeating the step changes nothing.

**What does not carry the line.** The shared PHP pools (only a site's own PHP
service has a unit), commands the Agent runs as the site account, SSH and SFTP
sessions, and the crontabs of sites not moved into their limits run outside
these units; for them the reach table (§11), where it is in force, is the
block. (SSH and SFTP sessions carry the site's three limits as a budget of
their own, §9.6, but not this line.)

**When the line takes effect.** A unit started after the reload carries it
from that start. For a service that was already running, the lab measurement
above (Ubuntu 24.04, Debian 13) found it in force at its next try after the
reload; on Ubuntu 22.04 and Debian 12 this was not measured. Nothing
asks anyone to restart a program. While the reach table (§11) is in force,
site accounts' connections to "the cloud providers' metadata addresses — all
of `169.254.0.0/16`, `100.100.100.200`, `168.63.129.16` and `fd00:ec2::254`"
are refused by the table as well, unless the owner named the account in
`owner_metadata`.

**Between the update and the step.** For the few minutes before the step
runs, the state read of a site's own PHP service proves a unit whose file
does not carry the line without expecting it, so the owner's drop-ins are
not named for the missing line (`Caps.UnitWithoutAddressBlock`). The read
decides from the file: after a reload systemd refused, the file carries the
line and the unit systemd loaded does not, so the read expects the line and
can name the drop-ins until systemd reads the file again (Problems now names
the refused reload). Every operation that proves a unit writes it first, in
this release's form.

**Going back to the release before.** An earlier release reads a unit that
carries the line as its own (the seal verifies, the generation is unchanged),
moves and starts it as before, and its proof does not look for the line where
it did not render it; it keeps the line until that release writes the unit
again. It reads this release's task record as a changed task file and renders
the site's tasks once again, without the line where systemd lacks the BPF
framework. It does not know the resolver condition: where systemd has the
framework it writes the line in the units it writes, whatever the resolver.

### 2.2 The additional logins' closed-in folders (13 December 2026)

**What was open.** A site's additional FTP/SFTP login
([FTP-LOGINS.md](FTP-LOGINS.md)) is closed into
`/run/celikpanel-ftp/<login>` (root:<site group> `0750`, inside
`/run/celikpanel-ftp`, root:root `0711`), with the folder the site gave it
bound onto `files`; for a login whose folder is `/` that is the whole site
home. Every unit of this sandbox runs with the site's account and group, and
`/run` in its view was the host's (read-only through `ProtectSystem=strict`,
nothing hidden there but the paths of §1). A program of the same site could
therefore read the folder given to a login at
`/run/celikpanel-ftp/<login>/files` (the login's name is in `/etc/passwd`),
past the empty hosting tree that shows it only its own folder. The mounts
that existed when the unit started were read-only in its view; a login made
while the program ran showed in its view through mount propagation, by our
reading writable (not measured). No other site's or customer's folder was
reachable: another site's login folder is closed to a group that is not its
own. The kinds that bind the whole site home anyway (a site's own PHP service
and its tool steps) gained nothing from it; uploaded programs, Python apps,
service apps, Node.js sites and their builds and installs did. A scheduled
task has no file system sandbox (§9.2) and reaches its site home by design;
it listed its logins' folders and the files in them as well (the real-system
check of 14 December 2026), so its unit hides them too (below).

**What holds now.**

- Every kind that runs a site's code or a step with the site's account hides
  `/run/celikpanel-ftp` as the last word of its one `InaccessiblePaths=` line
  (`sitesandbox.LoginJailsHidden`), in the unit file and in the transient form
  (a build, an install, a tool step). The database tool's kind does not: its
  instance runs as a dynamic account of its own that is in no site's group,
  and its list is its own (DBMANAGER-JOIN-DESIGN.md §D.2).
- A site's scheduled task (`celikcron-<site>-<n>.service`) hides them as
  the last word of its one `InaccessiblePaths=` line
  (`sitesandbox.TaskDirectives`; since R4b the one list of §2.3), and gets
  nothing else of the programs' file system view (§9.2). A task unit written by an earlier build of this version is written
  again by the Agent's start-up step (§9.2, the render version), with no
  button. The test that names every family of units that runs a site's code
  reads the families from the sandbox's own list of unit names, so a family
  missing from it fails. No bind step runs before a task: where the folder is
  missing when a run starts (neither a login's unit nor a sandboxed unit has
  started since the server did), a login
  made while that run, or a process it left running, still goes shows in its
  view. Since R4c (17 December 2026) that holds no longer: the folder is a
  mount point of its own in a peer group of its own (§1a), made before the
  first login's jail, and the task hides it, so a jail made while a run goes
  has nothing to land on in the task's view.
- systemd skips a hidden path that is missing when it builds a unit's view
  (the `-`), and a login made later would then show in that unit. So the bind
  step that runs before every start of these units (§1a) makes
  `/run/celikpanel-ftp` first (root's, `0711`, exactly as the FTP helper makes
  it; either may come first). Anything else in its place (a link, a file)
  stops the start: the unit could not hide the folders.
- Nothing a site's program needs lies there. The only writer is the sandbox
  helper as root in the host's namespace (`ftp-bind`, `ftp-unbind`, the bind
  step above); the only readers are sshd and vsftpd, which are not sandbox
  units, and the Agent's own checks of a login. A login keeps working, and is
  made, changed and removed while a site's programs run. By our reading (not
  measured yet): systemd makes a unit's mounts receive the host's, so a
  login's mount made or removed on the host still reaches every unit's view,
  but there it lies under the folder systemd hid, so no program of the unit
  can reach it or hold it busy; the helper's unmount is a lazy detach anyway,
  and removing a folder that is a mount point only in another view is
  allowed.
- The proof (§5) expects the path in `InaccessiblePaths` for every kind but
  the database tool's, with or without its `-`.

**The account's own root, the second place a site's folder is bound (D-052,
D-053).** Since this release a site's folder is also bound, for its file
access, into the site account's own root
`/var/www/celikpanel/access/<account>/<domain>`
([FILE-ACCESS-VIEW.md](FILE-ACCESS-VIEW.md)), and the account's SFTP, FTP and
SSH sessions are closed into that root. It lies inside the hosting tree, so
each kind hides it as follows:

- every kind that runs a site's code or a step with the site's account (an
  uploaded program, a Python app, a service app, a Node.js site, a site's own
  PHP service, their builds, installs and tool steps) sees the whole hosting
  tree `/var/www/celikpanel` as an empty read-only `TemporaryFileSystem=`
  with only its own folder bound back (§1a), so neither `access` nor any
  other account's root is in its view;
- the database tool's kind hides the whole hosting tree
  (`InaccessiblePaths=` names `/var/www/celikpanel`;
  DBMANAGER-JOIN-DESIGN.md §D.2);
- a scheduled task has no file system sandbox (§9.2): it runs with the
  site's account, which reaches its own site folder by design; the account
  roots are root's and another account's root is closed to it
  (FILE-ACCESS-VIEW.md); it hides the logins' folders only (above).

The escape-test kit reads a file in another account's root and in an
additional login's folder from inside each kind's unit (item 1 of §7).

Every unit of these kinds carries the path from the first time this release
writes it. The address block's step after the start (§2.1) takes out or puts
back only its own line and keeps the `InaccessiblePaths=` line word for word.

**Still to measure on real systems.** From inside each kind's unit on Debian
and Ubuntu, `/run/celikpanel-ftp` is not reachable while a login with folder
`/` exists, also for a login made after the unit started; a login made and
removed while a program runs; the login still signs in by SFTP and FTP; after
a reboot with logins, every unit hides the folder whatever the start order.

### 2.3 What a site sees of other customers (R4b, 16 December 2026)

**What was open.** A site's code could read the names of the server's other
customers in places outside the hosting tree: `/etc/passwd` and `/etc/group`
(every site account, and the member list of `celikpanel-site`), the mail maps
(`/etc/postfix/vmailbox`, `virtual`, `vmailbox_domains`: every mailbox and
forwarding address, 0644), nginx's and the name server's files, the logs,
the unit files under `/etc/systemd/system` and the bus through which every
unit's description can be listed. A scheduled task also saw every process of
the server (`/proc`) and could listen on any free port, also one a service of
the server takes back while it restarts.

**What holds now.**

- **One hidden-paths list** (`sitesandbox.SiteHiddenPaths`:
  `InaccessiblePaths`, then `NameHiddenPaths`, then the logins' folders as
  the last word) for every kind that runs a site's code or a step with the
  site's account: programs, Python apps, service apps, Node.js sites, a site's
  own PHP service, their builds, installs and tool steps, and scheduled tasks.
  Every path carries the `-`, so a path missing on a system (BIND or PowerDNS,
  Debian or Arch) never fails a unit. The database tool's kind keeps its own
  list (DBMANAGER-JOIN-DESIGN.md §D.2).
- **Path by path, and why nothing a site needs lies there.** A site's code
  reaches the server's services over the network or their sockets, never by
  their files:
  - `/etc/nginx` (every site's server block names its domain): nginx's master
    reads it as root; a site's PHP and programs are reached through nginx and
    never read its files.
  - `/etc/apache2` (D-055: Apache's site files name their domains the same
    way): Apache's parent process reads it as root; a site's PHP is reached
    through Apache and never reads its files. Hidden since H1 (19 December
    2026), with `/etc/httpd`, Apache's folder under its name on other
    families (absent on Debian and Ubuntu).
  - `/var/log` (per-domain web logs, the mail log): sandboxed units log to the
    journal through `/run/systemd/journal`, which stays; a site's own PHP
    logs with `error_log = syslog`.
  - `/etc/postfix`, `/etc/postfwd`, `/etc/dovecot`, `/etc/opendkim`,
    `/var/mail`: the mail services read them as root or as their own
    accounts. A site sends mail by SMTP with a mailbox's login; the server's
    `sendmail` already gained nothing inside a site unit (`NoNewPrivileges`,
    and `/var/spool/postfix` was hidden before R4b).
  - `/etc/exim4`, `/var/lib/exim4`, `/var/spool/exim4` (H1, 19 December 2026;
    D-055): the other mail server's routing and lists, the running
    configuration Debian builds from them, and its queue (the messages and
    their addresses); `/etc/exim`, `/etc/mail` and `/var/spool/exim` are the
    same folders under their names on other families (on Arch `/etc/mail`
    holds Exim's configuration; on Debian and Ubuntu none of the three exists,
    and the files `/etc/mailname` and `/etc/mail.rc` beside them stay
    visible). Exim reads them as root or as its own account; a site sends
    mail by SMTP as above. Exim's `sendmail` already gained nothing inside a
    site unit (`NoNewPrivileges`: measured in S2, it stopped at Exim's log
    folder and accepted nothing).
  - `/etc/letsencrypt`: nginx and the mail services read certificates as
    root; a site's code never served TLS itself.
  - `/etc/bind`, `/var/cache/bind`, `/etc/named.conf`, `/var/named`,
    `/etc/powerdns`, `/var/lib/powerdns`: the zone files, one per domain.
    Name lookups read `/etc/resolv.conf` and ask over the network.
  - `/etc/systemd/system`, `/run/systemd/transient`: unit files; systemd
    (PID 1) reads them outside every unit's view.
  - `/run/systemd/userdb`, `/run/dbus`: systemd's account lookup service and
    the system bus, through which every account and every unit's description
    can be listed. Account lookups fall back to `/etc/passwd` (the filtered
    copy below); start readiness uses `/run/systemd/notify`, which stays.
  - `/run/systemd/units`, `/run/systemd/sessions`, `/run/systemd/users`,
    `/run/utmp` (the correction round): systemd's records of the units it
    started and of the signed-in sessions and accounts, which name site units
    and accounts. Nothing a site runs needs them; `who` and `w` inside a
    site's unit show no one.
  - `/etc/ssl/celikpanel` (the correction round): the certificate copies per
    domain. nginx, Postfix, Dovecot and vsftpd read them as root and the Agent
    writes them; no unit CelikPanel renders for a site (programs, Python apps,
    service apps, Node.js sites, a site's own PHP, tasks and their steps)
    names a certificate path. The rest of `/etc/ssl` stays: a site's code
    checks the certificates of the servers it calls with `/etc/ssl/certs`.
  - `/var/www/celikpanel/access` (the correction round): the file-access
    views' root, whose bind mounts name domains in the kernel's mount table
    (`/proc/self/mountinfo`). `InaccessiblePaths=` unmounts, in the unit's
    own view at its start, every mount below a hidden folder, so the unit's
    table keeps one line for it, as for the logins' folders
    (`/run/celikpanel-ftp`). Measured in the correction round:
    `TemporaryFileSystem=` removes them too, but makes a missing folder (and
    its parents) on the server's real file system and has no `-` form.
  - `/run/celikpanel-sandbox` (R4c, 17 December 2026): the sandbox helper's
    folder, one bind per running site unit whose source is that site's
    folder, so its domain (§1a). Hidden the same way, which unmounts the
    unit's copy of the folder's own mount (§1a), so a bind made after the
    unit started does not reach it either; a unit's own
    `BindPaths=` source lies below it and keeps working (systemd resolves a
    bind's source on the host's tree: measured on systemd 257, read in
    systemd 249's `namespace.c`).
  - `/etc/ssh/sshd_config.d`, `/etc/vsftpd`, `/etc/cron.allow`,
    `/etc/at.allow`: the sign-in and job rules, which name accounts; the
    servers that read them (sshd, vsftpd, cron, at) are not site units. An
    SSH client in a task reads `/etc/ssh/ssh_config`, which stays.
  - `/etc/passwd-`, `/etc/group-`, `/var/backups`, `/etc/subuid`,
    `/etc/subgid` and their backups: copies and lists of the accounts.
  - CelikPanel's own stores that name domains or mailboxes and that only the
    Agent or a mail service reads: `/etc/celikpanel-reach`,
    `/run/celikpanel-reach`, `/var/cache/celikpanel` and
    `/var/lib/celikpanel-dkim`, `-site-certificates`, `-acme`, `-postfwd`,
    `-quota-warning`, `-mail-renewal`, `-imports`, `-webmail`.
  - Not hidden, on purpose: `/etc/celikpanel-cron` (a task's own shell reads
    its script there inside the task's view) and `/etc/celikpanel-php` (a
    site's own PHP master reads its configuration there as the site's
    account). Both name sites by number only, and each site's folder or file
    is closed to the others by its group.
- **The filtered account files.** For each site account root keeps
  `/etc/celikpanel-passwd/<account>/passwd` and `group` (folder and parent
  root's `0700`, files root:root `0644`): the system's accounts and groups (an
  id below `UID_MIN`/`GID_MIN` of `/etc/login.defs`, and `nobody`/`nogroup`),
  the site's own account and its groups, every member list cut down to these
  accounts. Every unit of the site binds them read-only over `/etc/passwd`
  and `/etc/group` (`BindReadOnlyPaths=`, no `-`: a missing file stops the
  start instead of showing the real file). So `getent passwd`, `id` of another
  account, `ls -l` of a shared folder show no other site's account; an owner
  that is not in the copy shows as a number. Since the correction round the
  copy leaves out every account of a site but the unit's own whatever its id
  (a member of `celikpanel-site`, by its primary group or the member list, or
  a home under the sites' or the access views' root), so a customer's account
  made below `UID_MIN` is not kept as a system one, nor a group of the same
  name as an account left out; an account with no line in `/etc/passwd` (one
  from another source of accounts) gets no files, and its unit is refused. The Agent writes them before any unit
  that binds them is written (a write that fails refuses the unit with
  `account_view_unwritten`), when it creates a site account (removed when it
  deletes one), and at each start (kept ones written again, those of gone
  accounts removed). Another account's creation or deletion changes no other
  site's files: they hold only the system's accounts and the site's own.
- **A scheduled task** gets `ProtectProc=invisible` (only its own account's
  processes), the filtered account files and the one list, and where systemd
  enforces it (`Caps.SocketBindEnforced`: its BPF framework on the unified
  hierarchy) `SocketBindDeny=any`: a task listens on no port, nor binds a
  local port for its own outgoing connections. Since the correction round it
  also has `PrivateTmp=yes`, as every other kind that runs a site's code: its
  `/tmp` and `/var/tmp` are its own and are removed when a run ends (§9.2).
  It still has no file system sandbox of the programs' kind (§9.2): no
  `ProtectSystem=`, no hosting tree of its own, so what it may write in the
  site's folder is unchanged.
- **A site's own PHP service** already carried `SocketBindDeny=any` (it
  listens on its socket only) where systemd enforces it; on a server without
  the BPF framework the line is not written for any kind, the existing port
  guard and its "port held" naming stay, and the gap `bpf_missing` says that
  there a site's programs, tasks and PHP can take a server's port while its
  service restarts.
- **Descriptions.** A unit CelikPanel writes from this release names the site
  by its number or the unit by its name, never the domain, in its one
  `Description=` line (a task, its timer, a Node.js site, a program, a Python
  app, a service app, a site's slice), and since the correction round so do
  the transient steps (a Git deploy and a Node.js install name the site by
  number, a Python build its unit).
- **The mail maps** `vmailbox`, `virtual` and `vmailbox_domains` and their
  index are root:postfix `0640` (TENANT-ISOLATION.md §3).

**The mount table (R4c, 17 December 2026).** Every site unit binds its own
folder from `/run/celikpanel-sandbox/<unit>/`, a file-access view is a bind
below `/var/www/celikpanel/access` and a login's jail one below
`/run/celikpanel-ftp`, and the server's mounts reach every unit (`/` is shared
on Debian and Ubuntu, and systemd passes the host's later mounts on to a unit,
which this release keeps so the owner's disks come and go in every unit). Up
to R4b a site's programs could therefore read the folder names (the domains)
of the sites whose programs or PHP were running from the kernel's mount table
(`/proc/self/mountinfo`), and a view or a login switched on after a unit
started appeared in that unit's table. Now each of the three folders is a
mount point of its own, shared in a peer group of its own (§1a; the views'
folder only on a server with file access), and every site unit hides all three in its
one list: at its start that unmounts its copy of each folder's mount with what
was bound below it then, and a bind made later reaches only copies of that
mount, so it has nothing to land on in the unit. A site's program, PHP or
step sees in its table its own folder and none of another site's, neither
one started before it nor one started after. A task does too, with one
exception measured in the R4c5 re-read: at boot, the views' folder
(`/var/www/celikpanel/access`) is an ordinary folder until the first site's
program or PHP service starts (the helper's bind step), the Agent's
file-access step runs or CelikPanel runs a step with a site's account; any of
these makes it a mount point of its own, and a view unit only mounts under
its lock. A task that starts before that first one can see in its table the
mount point of a view mounted after the task started (its account and
domain); from that first one on the line is gone from the task's table
(measured on kernel 6.18). The view itself stays out of the task's reach (the
folder is hidden); its name is what shows. A task cannot list or read the
other sites' folders: it keeps the real hosting tree (§9.2), where the sites'
folder is `0711` and each site's folder is closed to the others by its group.
What is left open, by design of the shared form: a unit that does not hide a
folder sees the binds that existed at its start **and those made later**, as
under alpha.170: a unit written by alpha.170 that the site view step has not
yet brought to this form, or one whose file the owner changed, and the
database tool's instance, which has a list of its own and so shows the sites'
binds and the logins' jails, those of its start and later ones. Where the
kernel refuses a mount point of its own, or binds stay hidden below one
(§1a), Problems now says so and the old visibility stays for that folder.
Measured in the R4c2 experiment and its correction round: making the unit's
own propagation `private` (the first attempt) was refused, because a running
unit then keeps every disk of the owner that was mounted at its start busy
after the owner unmounts it; making the three folders **private** (the first
form of R4c) was replaced, because a service started while a site's bind
existed kept that bind, and the disk that holds the sites, after the site
stopped (review B); with the folders shared in groups of their own and the
units' propagation unchanged, the owner's disks mounted before and after a
unit started leave its table at the unmount, a site's bind leaves every
service at the site's stop, and the device is free while the units run.

**On a server updated from an earlier release.** No button. At the Agent's
start the filtered files are written for the accounts that have them and the
mail maps get their mode. About three minutes after the Panel's start the
side doors step runs the site view step (`cmd/agent/site_view_step.go`)
right after the address block step: in CelikPanel's own unchanged units of
the current generation (programs, Python apps, service apps, Node.js sites, a
site's own PHP service) it writes the account's files, then places the bind
line and replaces the one hidden-paths line in place, sealed again, with one
`daemon-reload`, and restarts each such unit that was running once
(`systemctl try-restart`; a stopped one stays stopped). The restart is
recorded as owed before the file is written (`site-view-restarts.json` beside
the sandbox ledger), so an Agent stopped between the write and the restart
leaves it owed and the next check restarts it. A restarted unit is confirmed
running only by a later check; one still starting is looked at again and is
named nowhere. An entry leaves the record when the unit file is gone or
unknown to systemd, when an operation wrote it again (its digest differs) or
switched it off, or when the unit was stopped meanwhile. The Description
keeps the domain until the unit is next written by an operation on it. The
scheduled tasks are written again by the reconcile in the same step (render
version 4); a running task keeps its view until its next run. A task's timer
is restarted only when its schedule (its `[Timer]` section) changed: one whose
comment or Description alone changed is read again at the `daemon-reload` and
keeps its schedule, so an `@reboot` task does not run a second time. A site
whose tasks cannot be written again keeps its earlier units, is named with the
same lines (`celikcron-<site>-*`), is tried again at every hourly check, and
its tasks page says that its tasks were not made again yet instead of what
holds. A unit the owner changed, one without CelikPanel's header and one of an
earlier generation are left as they are and named in Problems now
(`site_view`); a restarted unit that does not run at a later check is named
critical (`start_failed`) at every check until it runs. The Panel's hourly
check runs the step again while its answer names something or a unit waits
for a later check. The state read of a site's
own PHP service proves a file without the bind without that line
(`Caps.UnitWithoutAccountView`, as for the address block); a program's status
proof reports the missing bind as what it is.

**When the list grows (H1, 19 December 2026).** The step recognises a unit's
hidden-paths line only as this release's line or as a line a published
release wrote, and those are kept as frozen text
(`sitesandbox.publishedHiddenLines`: alpha.170's two lines and the one line
beta.1 and beta.2 wrote for every kind), never computed from today's lists. So
on a server updated from beta.1 or beta.2 the same step, with no button, gives
CelikPanel's own unchanged units the line with Apache's and Exim's folders, in
place and sealed again, and restarts each one that was running once; until that
restart a running unit keeps the view it started with, and a restarted unit
that does not run again is named critical (`start_failed`) until it runs, as
above. Scheduled tasks are written again once at the first start (render
version 6); a running task keeps its view until its next run. A unit whose line
the owner changed is left and named as before. A release published with a
changed list has its line frozen there by its release record
(OPERATIONS.md §3); a test fails until it is.

A newer release's line (this release's line with further `-/absolute/path`
words after it, under CelikPanel's valid seal) is left as it is: not written,
not restarted, not named, counted as already in the view. So a server taken
back to this release from a later one whose list grew again shows nothing.
Anything else (a word removed, moved or without its dash, a second line) is
refused as before, and a line the owner changed by hand fails the seal first.

Going back to beta.2 (or beta.1) after the step ran: the units keep this
release's wider line and stay protected until an operation writes them again.
beta.2's own step knows only its own line, so it names every site unit
"unexpected_form" at each Panel start and every hour, in one warning for the
administrator that advises writing the program again from its page; doing so
would bring that unit back to beta.2's narrower line. Nothing needs to be
done, and updating again clears the warning. beta.2 renders scheduled tasks
back to its own line. Such a return is always one the owner starts: the update
marks completion before it starts the new Agent and Panel, the new Panel's
start check runs before that and never reaches this step, and this step runs
only about three minutes after a Panel's ordinary start; after completion an
update is completed forward, never rolled back by itself (RESILIENCE-CONTRACT,
the owner-started update cells).

**What CelikPanel runs with a site's account (R4c3, 17 December 2026).** A
database file loaded into a site's database (an import, a restore, a move),
an application's install steps, the mkdir, rm and mv of an app's folder, a
service app's shell steps and a WordPress tool of a site in the earlier PHP
form are started by the Agent itself with the site's account, outside any
unit. Each such process now runs in a mount namespace of its own: the
Agent starts its own program as the sandbox helper's `run-as-site` step
(`internal/sandboxbind/runassite.go`), which makes each of the three folders
that exists a mount point of its own in the server's namespace, shared in a
peer group of its own, as the helper does before a bind (§1a; the views'
folder only where a view or an account's folder is, otherwise it stays an
ordinary folder), detaches all three in the new one, reads that table back
and runs nothing if anything is left at or below them, then changes to the
site's account (its uid and primary group, no supplementary group, no
capability) and becomes the command. A site's PHP or task that reads that
process's `/proc/<pid>/mountinfo` finds no other site's folder, no
file-access view and no login's jail, neither one bound before the command
started nor one bound while it runs; a folder that becomes a mount point of
its own only while the command runs (the views' folder when the first view
comes, a folder made then) shows there as that empty mount alone. Where a
folder cannot be made a mount point of its own, or binds stay hidden below
one (§1a), nothing is run and one line says why and who acts. Its mounts
are slaves of the server's, so the owner's later mounts reach it and a disk
the owner unmounts is free while the command still runs (measured with a
loop disk). Input, output, exit status, working
folder, environment, umask, the process group and its kill on cancel and at
the time limit stay as they were, and an Agent that dies takes the command
with it. Where the kernel refuses a mount namespace (a container without
that right), nothing is run and one line says why and who acts. A process
of the same account that CelikPanel does not start, an SSH or SFTP session,
has its chroot as its root, and its table names only what lies below it.

**A step's view is never wider than a task's (R4c6, 17 December 2026).** A
site's own PHP or task runs with the same account as such a step, and the
kernel lets a process read the files of another process of its own account
through `/proc/<pid>/root` and `/proc/<pid>/cwd`. Up to R4c3 that was a door
out of the site's sandbox while a step ran: the step's root was the server's
whole tree, so a site's PHP could read the server's `/proc/1/mountinfo`, the
whole `/etc/passwd`, what its own unit hides, and write into the server's
`/var/tmp` (the R4c5 re-read's N1 and N2; N2 was there in alpha.170 too).
Now the step builds, in its own namespace and before it changes to the
account, the view a scheduled task of the same site has
(`sitesandbox.TaskStepView`, read from `TaskDirectives`, the one source): each
path of the one hidden-paths list that exists covered by an empty node of mode
0, read-only (what was mounted at or below it detached first, as systemd does
for `InaccessiblePaths=`), the account's own copy of `/etc/passwd` and
`/etc/group` bound read-only (the Agent writes them before the step; a missing
or wrong copy is a refusal, never the server's file), `/tmp` and `/var/tmp`
its own and empty, and a `/proc` of its own with `hidepid=invisible` (only
the account's own processes; the per-mount option of kernel 5.8 and newer:
Debian 12 and 13 and Ubuntu 22.04 and 24.04 have it, an older kernel is a
refusal). It reads all of that back from its own table before the account
change and runs nothing where a part is missing. Through the step's
processes a site's PHP or task sees what a scheduled task of the site sees
and nothing more: no `/proc/1/mountinfo`, the account's copy of `/etc/passwd`, every
hidden path closed, only the account's processes, and a file it writes into
the step's `/tmp` or `/var/tmp` goes with the step (measured in the guest
with task-like and PHP-like units: the R4c6 hand-back). Before the command
starts the step is not in the unit's `/proc` at all: until the account change
it is root's, and from the account change until the command replaces it the
kernel treats it as not dumpable, which hides it from `hidepid=invisible`
and closes `/proc/<pid>/root` (measured at each stage, the step stopped
there). `SocketBindDeny=` is no part of a view; since R4c8 the step holds it,
and the site's limits, another way (the next paragraph).

**A step is never more than a task, in limits and network too (R4c8,
17 December 2026).** The R4c7 re-read showed that what a step runs is not
only CelikPanel's own command. MariaDB's `--sandbox` refuses `\!`, `system`,
`source`, `tee` and `pager <program>`, but not `edit` (`\e`): that writes the
statement to a temporary file and starts `$EDITOR`, `$VISUAL` or `vi`, and vi
read the rest of the loaded file as keystrokes, so a line `:!<command>` in a
customer's file ran that command with the site's account, outside the site's
limits, with the network and any port. Now:

- The database client's environment has no folder for that temporary file
  and no editor: `TMPDIR=/nonexistent`, `EDITOR=/bin/false` and
  `VISUAL=/bin/false`, always, whatever the caller gives
  (`databaseClientEnv`). `\e` ends with an error and starts nothing.
  Measured with the Debian 13 client (11.8) for every client command, in its
  long and its backslash form, at a line's start and mid-line: no other
  command starts a program or writes a file, the client starts no pager in
  its batch mode, and it reads no option file and writes no history.
  `connect <db> <host>` is the one command left that reaches out: it opens a
  connection to port 3306 of the named host and signs in there as the
  database's user (the next point closes it where limits hold).
- On a server that holds a site's limits (the same test the tasks and a
  site's own PHP service use: cgroup v2 with the memory, pids and cpu
  controllers, systemd of the system), every step runs in a transient scope
  of its own, `celikstep-<16 hex digits>.scope`. The step asks systemd for it
  itself, over systemd's private socket and with its own process ID, before
  it builds its view: in the site's slice `celiksite_<id>.slice` when the
  account's units run in that slice (the site's memory, CPU and process
  limits then hold for the step as for a task), with `IPAddressDeny=any` (no
  IP connection, 127.0.0.1 included; the database client uses the socket)
  and, where systemd enforces it (`Caps.SocketBindEnforced`, as for a task),
  `SocketBindDeny=any`. systemd sets these before it moves the process into
  the scope. Before it asks, the step checks that the site's slice file is
  there (the proof a task has: its `ConditionPathExists=` on that file; a
  limit the owner lifted with a drop-in of his own is lifted for a task too,
  so it is no refusal); after, it reads `/proc/self/cgroup` back, and for the
  fixed scope reads its own limits back. It runs nothing (exit status 125,
  one line, `SITE_STEP_REFUSED`) where any of that fails. Before it
  changes to the account it sets NoNewPrivileges and reads it back.
  Since R4c10, on every server, with a scope or without, it then gives the
  command a scheduled task's address-family rule as a system-call filter,
  read from the one list a task's unit is written from
  (`sitesandbox.TaskAddressFamilies`), and reads `Seccomp: 2` back: a
  `socket()` call of any family but `AF_UNIX`, `AF_INET`, `AF_INET6` and
  `AF_NETLINK` (so `AF_ALG` and `AF_VSOCK` too) fails with "Address family not
  supported" as in a task (measured for every family from 0 to 46). An
  io_uring socket request (`IORING_OP_SOCKET`, kernels 5.19 and newer) is no
  `socket()` call and that rule does not see it; since R5a io_uring is closed
  in every unit that runs a site's code and in the step: the same filter answers `io_uring_setup`,
  `io_uring_enter` and `io_uring_register` with "Operation not permitted", as
  every unit that runs a site's code does (`sitesandbox.NoIOURingCalls`), so
  that way round is closed too (measured: no family outside the list opens
  through io_uring, families 0 to 46). Since R4c12 the same
  filter ends with "Bad system call" (SIGSYS) every call made in a form other
  than the server's own, as a task's `SystemCallArchitectures=native`
  (`sitesandbox.TaskSystemCallArchitectures`) does: on amd64 a 32-bit x86 call
  (`int $0x80`, through which a 64-bit process opened those families in a task
  and in the step alike before) and an x32 call; the step gives the same answer
  as such a unit for every family and every call form measured.
- Nothing is left. When the command ended (success, failure, cancel or time
  limit) the Agent kills whatever is still in the step's scope, a program
  left behind in a session of its own included, and systemd removes the
  empty scope; at its start the Agent kills what is left in the scopes of
  steps an earlier Agent ran. A step's own `/tmp` and `/var/tmp` hold at most
  64 MiB each (before R4c8: a quarter of the memory).

Where there is no site's slice to join, an ordinary operation is never
refused for it. An account none of whose units runs in a site's slice
(`nobody` for a domain without hosting; a new PHP site's sessions folder and
configuration check, which run before the site's first unit is written; a
site that never ran a program) runs in the fixed scope in `system.slice`,
with the same network rules and limits of its own: 2304 MiB of memory and no
swap (the client's largest statement, `--max-allowed-packet` of 1 GiB, read
and sent, with room) and 32 processes. A site whose programs run in its
slice but whose slice file is missing (systemd would make an empty slice
without limits), and an account whose units run in two sites' slices, are
refused with one line that says who acts. On a server that cannot hold a
site's limits (cgroup v1, a container without those controllers, an Agent in
systemd's user mode) the step runs as before R4c8, without a scope: there it
has no limits of its own, may use the network (`connect` can reach port
3306 of another host as the database's user) and may bind a port, and a
program it leaves running keeps running until the Agent's unit stops.

**A database load the site's memory limit stopped (17 December 2026).** Of a
database load only the MariaDB client runs in such a step: with the site's
account, in the site's slice when the account's units run there (the site's
memory limit then bounds the client together with the site's own programs),
otherwise in the fixed scope. The MariaDB server runs in its own service, and
a PostgreSQL file is sent by the Agent from its own process, outside every
site's slice: the site's memory limit never bounds a PostgreSQL import or
restore. The client holds one statement at a time (up to 1 GiB), so a very
large statement can reach the site's limit, and the kernel kills the client.
The Agent reads the slice's counters before and after the client runs (the
reader a site's tool step uses, which also reads `memory.events.local`). When
the client ended by SIGKILL and both the slice's hierarchical `oom_kill` and
its own `memory.events.local` `oom` rose (§8: a host-wide shortage raises
only the first), the answer carries the cause `site_memory_limit` beside an
import's `load_failed` or a restore's `load_reverted`, and the Panel answers
`DB_IMPORT_SITE_MEMORY` or `BACKUP_RESTORE_SITE_MEMORY` with one sentence:
the load was stopped at the site's memory limit; the database was put back
from the safety copy taken just before; a customer or reseller asks the
provider, the administrator raises the memory limit on the site's page or in
its plan (for an import: or splits the file into smaller statements); then the
import or restore is started again from the beginning. A kill in the fixed
scope, a host-wide shortage, counters that could not be read, and a put-back
that did not finish either keep the earlier answer (the client's line, or
the sentence that names the kept safety copy). The cause is an additive field:
an older Agent never sends it, an older Panel does not read it and shows the
earlier words.

**Where a server refuses the step.** A step runs nothing where the server
cannot give it this view or its own mount table (a folder that cannot be a
mount point of its own, binds hidden below one, a mount of the owner's own at
one of the three folders that would have to be changed for it, which is left
as it is (§1a), a container without the right to a mount namespace, a kernel
older than 5.8, a missing copy of the account files; since R4c8 also a step
scope systemd refuses or that cannot be proved, a site's slice whose file is
missing, and NoNewPrivileges that cannot be set; since R4c10 also an
address-family rule that cannot be set or read back).
Then, on that server,
these stop with the server's line, whole, as the administrator's
prerequisite, in English and Turkish: database imports, restores and moves
into a site's database; application installs and removals (the runtime and
service apps for every site, the catalogue's for a site whose PHP is in the
earlier form); new sites whose PHP runs in a service of their own; a site's
PHP settings and the PHP version switch; and a WordPress tool of a site in
the earlier PHP form. Sites that run keep
running, and nothing is changed; the operation is started again from the
panel once the line's cause is corrected. Problems now names a folder that
could not be made a mount point of its own.

**Going back (D-025).** An earlier release starts with what this one leaves:
it never reads `/etc/celikpanel-passwd` (the files stay, unused once its own
render writes a unit again), its own address block step changes only its one
line and keeps a unit in this form running, and its task reconcile reads the
render version 4 record as a changed crontab and writes its own task units.
alpha.170's reconcile restarts every running timer whose file it writes
again, so an `@reboot` task runs once more when a server goes back to it;
that release cannot be corrected.
The mail maps stay `0640` until its next write of a map, after which its
postmap makes them `0644` again; Postfix reads both.

**Still to measure on real systems.** A PHP site, a Node.js program, a
scheduled task, mail delivery and forwarding and certificate renewal, each
before and after the update; from inside each kind's unit: `getent passwd`
shows no other site's account, `/etc/postfix/vmailbox` is not readable, `ps
ax` in a task shows only its own processes, a task cannot listen on a port
(where enforced). The correction round adds: the `@reboot` task does not run
a second time at the update; the mount table (`/proc/self/mountinfo`) of a
PHP site, a program and a task shows no line below
`/var/www/celikpanel/access` and `/run/celikpanel-ftp`, and (R4c) no line
below `/run/celikpanel-sandbox` and no other site's folder, whether that
site started before or after it, also after the update from alpha.170
without a reboot and after a reboot, and an owner's disk mounted and
unmounted while sites run is released; a service started while a site runs
(for example the mail server restarted) holds no line of that site after the
site stops, and the disk that holds the sites can be unmounted then; an
alpha.170 unit's table after the Agent's first pass and before its restart;
a task's `/tmp` is
its own and is gone after the run; on systemd older than 257 (Debian 12: 252,
Ubuntu 22.04: 249, Ubuntu 24.04: 255) one command shows the hiding of a
folder with a mount below it, for example
`systemd-run --wait --pipe -p InaccessiblePaths=-/var/www/celikpanel/access cat /proc/self/mountinfo`
(no line below that folder). R4c6 adds: during a slow database import, a PHP
version switch and an application install into site 1, site 1's PHP and a
task of site 1 read `/proc/*/root/proc/1/mountinfo` (not there) and
`/proc/*/root/etc/passwd` (the account's copy) and write
`/proc/*/root/var/tmp/x` (not on the server); every application of the
catalogue still installs; an import, a restore and a move still work, on
Debian and Ubuntu. R4c8 adds, on Debian and Ubuntu: during an import into
site 1, `systemd-cgls` shows the step's `celikstep-` scope below
`celiksite_1.slice` and nothing of it after the import; an import with a
statement near 1 GiB into a site with a small memory limit (the site's limit
now holds for the load: does it stop where it ran before, and is its message
plain); a domain without hosting and a new PHP site (the fixed scope); every
application of the catalogue and a WordPress tool of the earlier PHP form
still work without IP network (a `wp-config.php` naming `127.0.0.1` as its
database host would not); a step cannot bind a port on Ubuntu 22.04
(systemd 249, the first with `SocketBindDeny=`).

### 2.4 The account files after a rename (R7, 17 December 2026)

**What was open.** A bind of one file sits on the file's name in its folder.
The tools that change accounts (`useradd`, `userdel`, `usermod`, `groupadd`,
`groupdel`, `gpasswd`, `chsh`, `chfn`, a package that adds a system account,
and CelikPanel's own creation and deletion of a site's account) write a new
`/etc/passwd` and `/etc/group` under a temporary name and rename it over the
old one. The kernel then takes the bind on the old name away in every mount
namespace, so from that moment a running program, PHP service, task or step
of a site read the server's real file: every other customer's account name
and folder (measured on Ubuntu 26.04 with beta.1, and on Debian 13: one mount
on each file before `useradd`, none after, in every kind of unit), until its
next start. `useradd` replaces `/etc/subuid` and `/etc/subgid` the same way,
which the one hidden-paths list covers with an empty node of their own: after
it they were readable and listed every account with a range, the sites'
included. Their backups `/etc/passwd-`, `/etc/group-`, `/etc/subuid-` and
`/etc/subgid-` are written in place and kept their cover (measured).

**What holds now.** The Agent puts the files back inside each running unit
(`cmd/agent/site_account_view_repair.go`, `internal/sandboxbind/accountview_repair_linux.go`):

- **How.** It opens the account's view file (root's, a regular file that
  neither the group nor others may write, below `/etc/celikpanel-passwd`,
  never through a link), makes a read-only copy of that mount (no set-id,
  no devices, no programs run from it; private, so the copy itself joins no
  peer group of the server's and nothing mounted on it later reaches the
  server), enters
  the unit's own mount namespace on a thread of its own (the thread ends
  afterwards and never serves anything else), checks that `/etc/passwd`
  there is a regular file and not a link, and moves the mount onto it. It
  never enters the server's own mount namespace: before anything is moved,
  and again on the thread that enters, the namespace it holds is compared
  (device and inode) with the Agent's own and PID 1's, and the repair is
  refused when it is either of them or when that cannot be told (a fix of
  17 December 2026: a unit's root helpers run in the server's namespace, see
  "Which"; a repair there would have bound one site's copy over the server's
  own `/etc/passwd` and `/etc/group`). That is not enough by itself: a
  mount is copied by mount propagation to every peer of the mount it is
  attached ON, whatever namespace it is attached in, and a namespace
  systemd has just made for a unit (`unshare(CLONE_NEWNS)`) keeps the
  server's mounts as peers until systemd makes them slaves (a fix of the
  second fix round, 17 December 2026: a repair in that instant covered the
  server's own files by propagation, measured in the stand-in). So, before
  it enters, the thread reads every peer group of the server's own two
  tables (`/proc/1/mountinfo` and the Agent's: `shared:N`, and the groups a
  server mount receives from, `master:N` and `propagate_from:N`); after it
  entered, it asks the kernel which mount each target lies on there
  (`statx`'s mount id), finds that mount in the entered namespace's own
  table, and refuses the whole repair, before anything is moved, when that
  mount is in one of those groups or when any of this cannot be read or
  found. A unit's mounts as systemd leaves them are slaves of the server's
  (`master:N`): they receive from the server and send nothing back, so the
  repair lands in a group of the unit's own (measured: the unit's `/etc`
  `shared:652 master:615`, the repaired file `shared:653`, the server's
  table unchanged). A mount never joins an existing peer group later, so
  the answer cannot go stale before the move. Only a process that no
  longer runs as root is entered at all: systemd changes to the unit's
  `User=` only after it has built the namespace and made it a slave, and
  every kind that carries the view runs as the site's account; the uid is
  read through the held `/proc` folder after the namespace is held. It
  then reads the unit's table back (`/proc/<pid>/mountinfo`): the top mount on the file is
  read-only and is the view file itself (same device and inode), otherwise
  the repair counts as failed. A hidden single file of the unit's own list
  (`/etc/subuid`, `/etc/subgid`, `/etc/cron.allow`, `/etc/at.allow`, ...)
  whose cover is gone gets systemd's own empty node
  (`/run/systemd/inaccessible/reg`, mode 0) the same way. A unit that still
  holds its mounts is left as it is: nothing is stacked. Each repair binds
  the view file written last, and every pass writes the views again first,
  so a system account a package added shows in the site's copy at once (up
  to R4b it reached a running unit only at its next start).
- **Which.** Every running unit named `celik*` whose own settings, as systemd
  reports them for the running unit (`systemctl show`, `BindReadOnlyPaths`
  and `InaccessiblePaths`), bind an account view over `/etc/passwd` or
  `/etc/group`: programs, Python apps, service apps, Node.js sites, a site's
  own PHP service, tool, install and build steps and scheduled tasks. Not
  every process of a unit is in the unit's namespace: while a unit starts or
  stops, its `ExecStartPre=+`, `ExecStartPost=+` and `ExecStopPost=+`
  helpers run as root in the server's own namespace inside the unit's
  control group, and systemd's own process of the unit is there until it has
  built the unit's namespace and changed to the unit's account. So the
  process is chosen by its namespace and its account: one of the unit's
  control group whose mount namespace is not the server's and that no
  longer runs as root (the main process when it is such a one, otherwise
  the first such process of the group, at most 64 looked at). The main
  process of every kind runs as the site's account (`User=` or
  `systemd-run --uid`; the PHP service's master too), never as root. A
  unit in which no such process runs is starting or stopping: it is left
  as it is, owes nothing, is named once in the pass's journal line, and
  the next pass looks again (a unit still starting binds the view file
  itself when its namespace is built). A unit whose every candidate ended
  while the pass looked at it has stopped: it is counted as ended and named
  nowhere, and its next start binds the view. The
  processes outside the server's namespace share the unit's one namespace,
  so one repair serves them all. And CelikPanel's run-as-site steps (§2.3):
  the Agent's own children that already run as a site's account in a
  namespace of their own, not the server's, get the step's view (the
  account's two files and the hidden single files). The site's account is
  the one of the uid's names that has a view folder (additional FTP and
  SFTP logins share the site's uid; a step whose account cannot be told is
  named in the journal). A step is never repaired by its process number
  alone: every pass lists the steps afresh (none is remembered from one pass
  to the next), with the step's parent and start time, and proves both again,
  and that it is outside the server's namespace, on the held process right
  before the repair.
- **When.** (a) At once after the Agent's own commands that replace the
  files, before the operation answers: a site's account made or removed, and
  every account tool or package install, removal or upgrade the Agent runs.
  (b) When the watch on `/etc` (inotify on the folder itself: a name made,
  moved in or removed) sees `passwd`, `group` or one of the hidden single
  files there replaced by anyone (the owner, a package, a script): one pass
  at once; what comes during a pass waits as one more pass, so a burst of
  renames makes one or two passes, never one per event. The pass writes only
  below `/etc/celikpanel-passwd`, which the watch does not see, so it never
  wakes itself. (c) At the Agent's start, at the start of the site view
  step (§2.3) and every ten minutes, as the backstop for a lost watch or a
  rename while the Agent was stopped. Never from a status read or a page's
  polling (D-024). A pass first repairs the units the last pass found, then
  asks systemd for the units started since (its list takes tens of
  milliseconds).
- **When a repair cannot be done** (after three tries 20 ms apart), the
  journal says which unit, which process and why. A restart is owed only
  for a reason the next pass cannot cure (`accountViewRestartCures`, the one
  place that says so): the kernel refuses (`EPERM`, `EACCES`, `EINVAL`,
  `ENOSYS`, `EOPNOTSUPP`), the namespace belongs to another user namespace,
  the read-back finds a mount there that is not the checked read-only copy,
  or the target is not a file. A file replaced again during the repair (the
  file missing for a moment under the move, or no mount on it any more when
  the table is read back) is never such a reason: that rename has already
  woken the next pass, and a site's own panel user can cause such renames
  whenever they like (FTP and SFTP logins added and removed, SSH switched on
  and off), so it must not restart another customer's unit. A view file that
  cannot be opened, an ended process and anything unknown owe nothing either;
  the journal names them. A program, Python app, service app, Node.js site or
  a site's own PHP service that is owed is recorded owed in the site view
  step's record (`site-view-restarts.json`, §2.3) and restarted once when no
  operation holds it, so it starts with its own files. That happens after
  the pass has released its lock, in the background, and systemd is only
  asked to queue the restart (`systemctl --no-block try-restart`, a call cut
  after 15 s): no operation's answer and no later pass waits for a unit's
  stop and start. A unit is restarted for this at most once in ten minutes
  (the backstop's rhythm), however often passes owe it: a site's own panel
  user can cause passes whenever they like, so a failure in another
  customer's unit must not restart it again and again. A failure that
  comes back within those ten minutes is said in the journal each time and
  not restarted; one that lasts longer than ten minutes from its first
  failure, through the restart, is named once in Problems now
  (`site_view`, `repair_failed`, the administrator's) and stays named
  until a pass repairs the unit or finds it holding its view, the unit
  stops, or the Agent starts again (a pass that finds it holding its view
  ends those ten minutes, so a later failure starts new ones; the bound on
  its restarts stays). One an operation holds stays owed, the Agent's answer to
  the Panel says so, and the Panel's hourly check runs the step, which
  restarts it. A restarted unit that does not run is named in Problems now as
  critical, with the step's own words (`site_view`, `start_failed`), until
  it runs. A tool, install or build step, a scheduled task's run and a
  run-as-site step are not restarted (that would break the work they do):
  the journal names each one, and nothing of it reaches Problems now; it
  reads the real file until it ends, and its next start has its own.
- **The net under all of it** (the second and third fix rounds). Whatever
  the cause, a repair must never leave a mount on the server's own
  `/etc/passwd`, `/etc/group` or a hidden single file. The pass reads the
  server's own two mount tables (the Agent's and PID 1's): when it begins,
  before it binds anything (the Agent's start pass too); before a unit
  whose hidden files it was not watching yet; after each unit it repaired
  or failed; and at its end. The net takes off only the repair's own mount,
  told by what the mount is, never by when it appeared: its file system
  (the major:minor of the mount table) is the one the views' folder
  `/etc/celikpanel-passwd` lies on and its root lies below that folder, or
  its file system and root are those of systemd's node for hidden files
  (`/run/systemd/inaccessible/reg`); a root the kernel shows with
  `//deleted` (a view written again since) counts the same. A mount that
  cannot be told so is not the repair's. The test has one other side: a
  bind of systemd's node for hidden files, or of a file from inside the
  views' folder, that someone else made on one of those files is taken for
  the repair's and taken off, whoever made it (the node is systemd's shared
  one, not a file of CelikPanel's own). A mount of the repair's on one of
  those files is taken off in the Agent's own namespace, the server's
  (`umount2` with `MNT_DETACH`, never inside a unit): the uppermost mount on
  the file is named again from the tables just before each detach, and the
  detach goes ahead only while that uppermost mount is the repair's and
  still the one named (its mount id, checked once more with `statx`); at
  most 16 times per file. Any other mount on those files, above the
  repair's, below it or alone (the owner's bind, one the owner's editor
  changed by replacing its source), is never touched: the repair stays on,
  nothing is critical, and the journal names it once per mount in each of
  the server's two tables ("a mount that is not CelikPanel's ... is left as
  it is"; two lines on a server, where the Agent and PID 1 share one mount
  namespace), not at every pass. When
  the repair's mount was found, the pass stops, and the repair switches
  itself off for the rest of the Agent's life: no later pass enters any
  namespace (the views are still written for every unit's next start). The
  journal says it in one line, and Problems now names it as critical
  (`site_view`): put right, the administrator's (restart the Agent once
  support has seen the journal); not put right, the server owner's (restart
  the server: until then accounts other than one site's may not be found
  and adding or removing an account may fail), also when a mount that is
  not CelikPanel's lies above the repair's and the net leaves both. A
  leftover of the repair's (after a read that failed right after a repair,
  or after the Agent started again following a finding it could not put
  right) is found by the next pass's first look, before it binds anything,
  in the same way: no state is kept for it, the mount itself is the
  evidence. Taking the mount off in the server's namespace also takes the
  same mount off the units' namespaces (the kernel propagates the umount to
  the slaves of the server's mount; measured in the stand-in), so running
  sites read every account's name after the next account change until they
  are restarted or the Agent is started again; the line says so. A pass
  whose read of the server's tables fails at its start (or before a unit
  whose hidden files were not watched yet) binds nothing (more).

**The instant that remains (measured in the guest, Debian 13, kernel 6.18,
systemd 257, 17 December 2026).** Between the rename and the repair a site's
process that reads the file in that instant reads the real one. Four readers
(a program-like unit with its own process IDs, a PHP-like unit, a task-like
unit and a run-as-site step) read `/etc/passwd` and `/etc/group` in a loop
while an account was made and removed 20 times; a pass took 40 to 90 ms.

- With the watch, for any process's rename (as on a server, where the watch
  sees the Agent's own commands too): in two runs the real file was read for
  at most 16 to 50 ms at once and 55 to 155 ms in all over the 20
  replacements (3 to 8 ms on average per replacement); in a third run, on
  the same guest shared with other work, at most 64 to 99 ms at once and
  305 to 483 ms in all (15 to 24 ms each).
- With only the pass after the Agent's own command (the watch off): at most
  104 to 208 ms at once, 0.58 to 1.35 s in all (29 to 67 ms each): the rest
  of `useradd`'s or `userdel`'s own run after its rename, then the pass.
  That pass is there so that the operation answers only when every unit has
  its files back.
- Units that ended while the passes ran (10 short units per run) were
  counted as ended and named nowhere; in one run the table of a unit on its
  way out answered "invalid argument" and was counted a failure, which this
  release counts as ended (the kernel gives that answer only for a process
  that has already let its namespaces go).
- These numbers were measured with one to four site accounts. Every pass
  first writes every account's view again (one write and rename for each
  view that changed) and only then repairs; a change that alters every view
  (a system account added, as a package does) makes the instant grow with
  the number of sites on the server. How much with many sites is not
  measured.

The instant is not a rare accident a customer must wait for: a site's own
panel user can cause it whenever they like (adding and removing an FTP or
SFTP login runs `useradd` and `userdel`, switching SSH on and off runs
`usermod`), and a process of that site that reads `/etc/passwd` in a loop
can read the whole real file during it: every account's name, uid and home
folder, never their files.

Closing that instant is not built. It would need either holding every
site's processes still (systemd's freeze of each site unit) from before the
Agent's own command until the repair, which stops every site for the length
of the command (100 to 200 ms for one `useradd` here) and still leaves a
rename by the owner or a package open, or giving each unit an `/etc` of its
own instead of binds over single files (an overlay or a copy of `/etc`),
which changes how every later change of the owner's to `/etc` reaches a
running site.

**When the Agent is stopped or removed (D-022).** Nothing repairs: a rename
then leaves every running site unit reading the real files until its next
start (a restart or a reboot) or until the Agent runs again (its start
makes a pass). Each start binds the view file as it was last written; the
files stay where they are while the panel is away.

**What a repair does not reach.** A file a site's process opened in that
instant stays open on the real file for as long as the process keeps it. A
scheduled task and what a run-as-site step runs do not refuse new
namespaces (every other kind has `RestrictNamespaces=yes`): a process there
may make a mount namespace of its own, with a user namespace of its own
where the kernel allows that (Debian does; Ubuntu 24.04 and newer restrict
it). Such a namespace loses the binds at a replacement like every other. The
Agent never enters it (a mount namespace that belongs to another user
namespace than its own: its mounts are the site's code's to make, a file
system that never answers among them, and the process could undo a repair
there). What reaches it depends on how the site's code made it (measured in
the guest's stand-in, with this release's private copy, 17 December 2026):
one made with its mounts left as the kernel copies them (the `unshare`
system call alone, or `unshare -Urm --propagation unchanged`) keeps them as
slaves of the unit's, and the repair in the unit arrives there by
propagation: after it, a process there read only the system's accounts and
its own. One made with private mounts (`unshare -Urm`, whose default is
private) receives nothing and reads the real file until its process ends,
with the task's run or the step. The journal names such a namespace only
when a unit's main process itself is in it (the repair is then refused and
said); one a child process made is not seen and not named. Closing that
would mean refusing new namespaces to tasks and steps too, which changes
what a site's own scheduled jobs and install scripts may run.

**Not covered in this release.** A repair that fails for a tool, install or
build step, a scheduled task's run or a run-as-site step is only in the
journal; nothing of it reaches Problems now, and such a long task reads
every account's name until it ends. The repair needs `mount_setattr`
(Linux 5.12 or newer) and has no fallback without it: on an older kernel
every repair fails with the kernel's refusal and every program and PHP
service is restarted at each account change (at most once in ten minutes
each). Every system the beta supports has a newer kernel. A repair that
fails for a reason that is not owed a restart (`ENOSPC` from `move_mount`
at the kernel's mount limit, `ENOTTY` from the namespace's owner, a table
that cannot be read) is said in the journal at every pass with "the next
pass binds them" and never reaches Problems now, however long it lasts.
The wall and the property both read PID 1's namespace and table as the
server's: should the Agent's own unit ever run in a PID namespace of its
own, `/proc/1` would be the Agent itself and that half of each check would
compare with the Agent again (the Agent's own namespace and table are still
compared). A comparison of namespaces that cannot be made counts every unit
as starting or stopping, and the reason is in that line only through the
error the wall returns. The side doors read (`ReadSideDoorsV1`) still waits
for the site view step's record lock while that step itself runs (its own
restarts), as before this release. The property reads the server's peer
groups from the server's two tables: a server whose root built a chain of
slave mounts whose groups have no member in those tables would not show
the top group of that chain, and a unit's mount in that group would pass
the check (the product builds no such chain: units are slaves of the
server's mounts). While a mount lies on the server's own `/etc/passwd`, a
running unit that had lost its view to a rename reads that one site's copy
(another site's account list) until the net takes it off. Between the
net's last check of the uppermost mount (`statx`) and its `umount2` by path
there is an instant in which the kernel can give a freed mount id to a new
mount: a mount root made on that file in that instant, while the repair's
mount lay there, would be detached in its place. A leftover of the repair
on a hidden single file that no running unit hides any more is not looked
at: the net watches the account files and the hidden files of the units it
sees.

**Other single files a site's unit mounts.** Looked at one by one for this
release: the account views (repaired); the hidden single files of the one
list, `/etc/subuid` and `/etc/subgid` (replaced by `useradd`, repaired),
`/etc/cron.allow` and `/etc/at.allow` (written by rename by the Agent's
side doors step and by the owner's tools; they name accounts, repaired the
same way), `/etc/named.conf` (a file only where the name server keeps its
configuration there, as on Arch; CelikPanel's name server steps write it;
repaired the same way), `/etc/passwd-`, `/etc/group-`, `/etc/subuid-`, `/etc/subgid-`
(written in place, measured; repaired should a tool rename them) and
`/run/utmp` (written in place); every other path of the list is a folder,
whose cover a rename of a file inside does not touch. The binds inside a
unit's own temporary file system (a tool's own program files, the runtime
folder) do not lie on the server's folders and a rename on the server does
not reach them. A site's own folder bound into its unit is a folder. A
run-as-site step's own nodes, `/tmp`, `/var/tmp` and `/proc` are folders or
its own file systems; its account files and hidden files are repaired as
above.

**Going back (D-025).** Nothing to undo: an earlier release makes no pass,
and its units bind the files as before. The record's "owed" entries are the
form the site view step already wrote; an earlier release's step reads
them as its own.

**Still to measure on real systems.** On Debian 13 and Ubuntu 26.04, with
two sites, a program and the PHP of site 1 running: a third site added from
the panel, a package that adds a system account installed by the owner, and
a reboot; after each, inside site 1's program and PHP, `getent passwd` shows
only the system's accounts and site 1's own, and `/proc/self/mountinfo` shows
the mounts on `/etc/passwd` and `/etc/group`. Not measured on real units
(systemd did not answer in the guest on 17 December 2026; only stand-ins
were used): that a unit in its `ExecStartPre=+` or `ExecStopPost=+` step and
systemd's process before the unit's namespace are skipped and the server's
own `/etc/passwd`, `/etc/group`, `/etc/subuid`, `/etc/subgid`,
`/etc/cron.allow` and `/etc/at.allow` never get a mount (`/proc/1/mountinfo`
after a boot with several sites and during repeated restarts while accounts
are added and removed), also while a unit that restarts every few
milliseconds (`Restart=always`, `RestartSec=10ms`, a program that exits at
once) runs beside a loop of 2000 `useradd` and `userdel` under full CPU load,
after which `/proc/1/mountinfo` has no mount on those files, `getent passwd`
counts as before, and the Agent's journal shows the refusals ("a peer group
of the server's", "still runs as root") whenever the pass met the instant;
that renames a site's panel user causes, under disk
load, restart no other site's unit; that an operation's answer does not wait
for an owed restart; the instant with many sites; and what a site-made
namespace reads in a real scheduled task.

## 3. The SMTP egress block

Postfix relays mail from 127.0.0.1 without a password (`permit_mynetworks`).
Without a block, any program on the server could send mail as the server.

The block lives in its own nftables table, `inet celikpanel_egress`, in the
native file `/usr/lib/celikpanel-sandbox/egress.nft`. It is never in the
firewall's `inet celikpanel_fw`, because firewall policy V2 is input-only.

- The set `smtp_blocked` (`typeof socket cgroupv2 level 2`) holds the cgroups
  of sandboxed units.
- The output chain decides, for TCP from members of the set, IPv4 and IPv6
  alike (the owner's decision of 2 December 2026):
  - **port 25 is refused on every address**, 127.0.0.1 and ::1 included: it is
    where mail is handed on without a login;
  - **ports 465 and 587 at this server's own addresses are refused**, with the
    one exception below. Traffic to any address configured on one of this
    server's interfaces (127.0.0.1, ::1 and the public addresses configured
    there) leaves through the loopback interface, so the rule matches
    `oifname "lo"` and names no address. "This server's own addresses" means
    exactly those: a public address that is not on an interface (a cloud
    address the provider maps one-to-one onto a private one) and a host that
    routes local traffic through a VRF are not covered. There a site reaches
    this server's 465 and 587 the way any internet client does, with or
    without the exception, so it reaches what the internet reaches; port 25
    stays refused. One difference from an internet client: the connection
    leaves for the provider and comes back through its one-to-one NAT with
    **this server's own public address as its source**. A mail service or a
    firewall on this server that trusts this server's own address (Postfix's
    `mynetworks`, an allow-list) therefore trusts sites too on 465 and 587
    there; the owner does not list the server's own public address as
    trusted;
  - **ports 465 and 587 at every other server are allowed** (before 2 December
    2026 they were refused). A WordPress SMTP plugin, a task or a program can
    so send through an outside mail provider, signing in with an account of
    its own there. This server's own mail service still takes no mail from a
    site without a mailbox's login. Another server that accepts mail from
    this server's address **without** a login on 465 or 587 — a mail
    container on this machine reached over its bridge, a relay on the local
    network, a provider that authorises by address — lets sites send
    through it: the owner gives such a relay a login requirement. The rule
    names no outside address: nothing has to be kept current.

  Every refusal is counted in the named counter `smtp_rejects`. The two forms
  of the output chain differ by one line, the exception's accept:

  ```
  # without the exception
  meta l4proto tcp tcp dport 25 socket cgroupv2 level 2 @smtp_blocked counter name "smtp_rejects" reject with tcp reset
  oifname "lo" meta l4proto tcp tcp dport { 465, 587 } socket cgroupv2 level 2 @smtp_blocked counter name "smtp_rejects" reject with tcp reset

  # with the exception
  meta l4proto tcp tcp dport 25 socket cgroupv2 level 2 @smtp_blocked counter name "smtp_rejects" reject with tcp reset
  oifname "lo" tcp dport { 465, 587 } accept
  oifname "lo" meta l4proto tcp tcp dport { 465, 587 } socket cgroupv2 level 2 @smtp_blocked counter name "smtp_rejects" reject with tcp reset
  ```

  A container bridge's own address on this machine (the bridge interface's
  address) is configured here, so a connection to it on a port that no
  container publishes is local and refused like loopback. The containers
  behind the bridge, and a private network's other hosts, count as other
  servers: their 465 and 587 are allowed. **A port a container publishes
  on this server is different:** the container runtime's own NAT rule for
  local destinations (its output NAT, priority -100) rewrites the
  destination to the container before this table's filter (priority 0)
  sees the connection, so a site's connection to the bridge's address or
  to the server's public address on a published 465 or 587 leaves through
  the bridge and is allowed, with or without the exception. Only a
  connection the runtime does not rewrite is refused: with Docker's default
  userland proxy, 127.0.0.1 and ::1, which reach the runtime's proxy
  through `lo`. So a mail container whose 465 or 587 is published on this
  server is reachable by sites at the server's public address, and the
  container's own login requirement is what keeps it. The Agent then sees
  a program other than Postfix on 465 or 587 (the runtime's proxy) and
  records the submission service as the owner's (`owner`): the site's card
  says that CelikPanel opened nothing there and that sites reach that
  program only if the way it is published lets them.
- **Submission to this server, only where it is safe (S4 R2b, 22 November
  2026, narrowed in its fix round; it applies to every unit in the set, a
  site's programs and its scheduled tasks alike).** One rule before the
  reject accepts TCP to ports 465 and 587 that leaves through the loopback
  interface (`oifname "lo"`): traffic to any address configured on this
  server's interfaces does, 127.0.0.1, ::1 and its configured public
  addresses alike (not a public address that is not on an interface, above), so a task that
  connects to the server's host name reaches the name its certificate
  carries. The Agent writes this rule **only while** both submission
  entries in `master.cf` are CelikPanel's own, unchanged ones
  (`submission/inet` and `smtps/inet` in the form
  `cmd/agent/mail_submission_rpc.go` writes them) that take nothing but a
  mailbox's login (`smtpd_sasl_auth_enable=yes`,
  `smtpd_client_restrictions=permit_sasl_authenticated,reject`) and let a
  logged-in mailbox send only as its own addresses
  (`reject_sender_login_mismatch` before any `permit`, and a
  `smtpd_sender_login_maps`; second fix round: a setting that is missing or
  cannot be read means no exception), no other
  `master.cf` entry listens on 465 or 587, and every process holding a
  socket that listens there is Postfix's own: its master process, or a
  process that master started and that holds the same socket — the `smtpd`
  of a submission service holds master's listening socket while it serves
  a connection and for a while after (since alpha.153; before, a decision
  taken at such a moment called Postfix itself another program)
  (`cmd/agent/site_tasks_mail.go`). A process that ends while it is being
  read is left out; a listening socket left without any holder, and a
  process that cannot be read, count as another program.
  With an owner's own entry or another program on those ports (an msmtpd,
  an stunnel to a smarthost, a program named `smtpd` that master did not
  start, a container runtime's proxy for a published port), or no
  submission service at all, the file has no exception, and the site's
  Overview card says that CelikPanel opened nothing there for sites' tasks
  and programs (with another program: that they reach it only if the way it
  is published lets them; without a service: that CelikPanel's own is not
  set up), and that they can send through an outside mail provider on 465 or
  587. The card and the move's preview say this only where the block is in
  force (second fix round): on a host that cannot hold it they say nothing
  of the mail ports, and where its file is the owner's (changed, replaced,
  of unknown origin, or unreadable: a link, not a regular file or too large,
  which CelikPanel never writes) they say that this file decides. The decision is made
  again at each Panel start and after the mail submission step, and a
  changed rule set is loaded into the running table at once. **It stays as
  last decided until the Panel's next start, and for good without the
  panel**: an owner who later puts another program on 465 or 587 deletes the
  accept line by hand and loads the file again (the file's own header says
  how); without the exception the file needs nothing. **A limit of the file's
  own words** (its comment is unchanged): "so sites cannot send mail through
  this server" and "Another program of yours on 465 or 587 here needs
  nothing: sites stay refused there" hold at the addresses configured on this
  server's interfaces and on ports no container publishes. At a public
  address that is not on an interface sites reach that program as from the
  internet, with this server's own address as their source, and a port a
  container publishes is reached through the runtime's NAT (both above): such
  a program keeps its own login requirement and does not trust the server's
  own address. When the server owner has
  changed the block's file, it is kept, and the card says that the kept file
  decides (not what CelikPanel would have written). Port 25 stays
  refused everywhere: Postfix's relay list has not allowed this server's own
  addresses without a password since alpha.125, and the block keeps it
  closed anyway.
- **Known limit: password guessing over this path.** The reach table (§11)
  lets a site's account hold at most four connections at a time to this
  server's mail sign-in ports; that slows guessing, it does not stop it. A
  site's PHP that still runs outside the block can guess the same way. What
  else exists:
  Postfix's `smtpd_client_auth_rate_limit` is 0 (no limit) by default and
  its event limits exempt `$mynetworks` (loopback) by default
  (`smtpd_client_event_limit_exceptions`); a session is dropped after 20
  errors (`smtpd_hard_error_limit`) with a one-second pause after each error
  past the tenth, and Dovecot answers each failed login only after
  `auth_failure_delay` (2 seconds by default; its documentation names no
  exemption for local clients). A site's code can open many sessions at
  once, so this slows guessing but does not stop it. Since 2 December 2026 a
  site's code can also reach other servers' 465 and 587 and try passwords
  there, as any client on the internet can; what that provider allows is its
  own matter. Through this server's own mail service it still cannot send
  without a mailbox's password; through another server that accepts this
  server's address without a login on 465 or 587 (above) it can, until that
  server's owner requires a login.
- The input chain drops new connections from outside (not `lo`) to a socket
  of a set member. A program that opens 0.0.0.0 on its own port cannot be
  reached from outside.
- Loading the file again is atomic and harmless. The table, set, counter and
  chains are declared. Only the two chains are flushed and refilled, in the
  same transaction. The set's elements and the counter survive a reload.
  This was measured on nft 1.1.3 in a network namespace.
- **How the rule of 2 December 2026 reaches a running server, and back.**
  The update itself writes nothing of the block. The earlier rule stays
  loaded until the Agent next writes the block's files: the panel's start-up
  step (side doors, about three minutes after the panel starts, when the
  server is quiet), the mail sending step, or the first program, task or site
  move it writes. It then replaces CelikPanel's unchanged earlier file and
  loads it once, atomically; the set keeps its members, so running programs
  and tasks stay blocked throughout, and no site's unit is restarted (only
  `systemctl daemon-reload` and the guard timer's `enable --now` run). A unit
  that starts before that loads the earlier file, as its helper loads
  whatever file is on disk. The guard's test is whether the loaded output
  chain names `@smtp_blocked`: it holds for both texts and for the earlier
  release's, so the guard loads nothing every 30 seconds, and after
  `nft flush ruleset` it loads the file on disk. A file the server owner
  changed is kept as before: CelikPanel's text waits beside it as
  `egress.nft.celikpanel-pending`, nothing is loaded for it, and the owner's
  file decides. **Going back:** an update that fails returns before this
  release's Agent has started, so it finds the earlier file (§8.8); a
  completed update is not taken back. Were the earlier release nevertheless
  brought back, it is the same in the other direction: it writes its own file
  at its first such step and loads it (465 and 587 at other servers are
  refused again); until then the new rule stays loaded, its guard takes it as
  present and its helper loads the file on disk. Nobody acts and every unit
  starts.

On a host that holds the block, every sandboxed unit gets these lines
(the helper, §1a):

```
ExecStartPre=+/usr/lib/celikpanel-sandbox/sandbox-helper egress-add --unit=<unit>
ExecStopPost=-+/usr/lib/celikpanel-sandbox/sandbox-helper egress-remove --unit=<unit>
```

The helper runs `nft -f /usr/lib/celikpanel-sandbox/egress.nft` and
`nft add element inet celikpanel_egress smtp_blocked '{ "<slice>/<unit>" }'`
for the cgroup the unit runs in (with an empty environment), and
`nft delete element …` after the stop. It finds that cgroup in this order:
its own cgroup in `/proc/self/cgroup` (it runs inside the unit), when that is
exactly `/system.slice/<unit>` or `/celiksite_<id>.slice/<unit>`; otherwise
systemd's `ControlGroup` of the unit; and when systemd cannot be asked or
names no place, the system slice, as before. When its own cgroup line is not
used, one journal line of the unit says why, which step decided and the place
taken. The SMTP helper so adds no dependency on systemd answering; the bind
unit's own read of the unit's settings, unchanged from earlier releases, still
stops a start while systemd does not answer. This fails closed. The unit does not start when nft
cannot load the table, when systemd names another place (for example, an
owner's drop-in moved the unit to another slice), or when the unit's place
cannot be established: nft refuses a cgroup path that does not exist, so the
system slice's element is not taken for a unit that runs elsewhere. The
journal then says what was being established, that the server's
administrator acts, and the command that shows the place:
`systemctl show -p ControlGroup,Slice <unit>`.

The site's slice is where this release places a site's programs (§8: a
program written while it does not run goes into it; a running one stays where
it runs until the site is moved, by the panel itself since alpha.150, §8.4). When a program's unit is
written while the site's limits cannot be applied (this host cannot hold
them, §8, or the request's limits are out of range), a unit file that
already names its site's slice keeps its `Slice=celiksite_<id>.slice` line,
as the release before this one does, only when all of these hold: it is the
last `Slice=` line of the main unit file (drop-ins are not read), it names the
slice of the unit's own site, and `/etc/systemd/system/celiksite_<id>.slice`
is a regular file (not a link or a folder). Otherwise such a write gives the
unit `Slice=system.slice`, as before.

`celikpanel-egress-guard.timer` runs every 30 seconds. If someone ran
`nft flush ruleset` or restarted `nftables.service`, the guard loads the table
again. It then adds every running sandboxed unit whose `ExecStartPre` runs
the helper's `egress-add` (the programs' copy or the tasks' own copy,
§9.4), and every task cgroup in a site's slice that still holds a process a
finished task left running, by its path alone (`celikcron-<id>-<n>.service`
under `celiksite_<id>.slice`; also after the task's unit file was removed,
when systemd no longer shows its `ExecStartPre`, §9.2). Between a flush and the guard's next run, the block is absent for
up to 30 seconds. A unit started by an earlier release (with no
`ExecStartPre`) is never added silently. Since alpha.127 the guard also
covers `celikapp-*` and `celikappinst-*`; a Node.js site's unit an earlier
release wrote has no helper line and stays out.

**Not covered:** port 2525 and other ports a mail provider may offer, mail sent
through HTTP mail APIs, and a program's own outbound traffic in general (ports
465 and 587 at other servers are allowed on purpose, above). A program's outbound traffic is also not
counted against the subscription's traffic. The table sees a connection's destination after the
owner's own NAT rules (their output NAT runs before it): an owner's redirect of port 25 to another
port, or of outside traffic to a local listener on another port, is judged by where it lands, so it
is outside what the rule can see. The same holds for a container runtime's NAT: a mail container
whose 465 or 587 is published on this server is reached by sites at the bridge's address and at the
server's public address (above), whatever the exception says; the container's own login requirement
keeps it.

## 4. Native files and owner independence (D-022, D-031)

The Agent writes four files through the D-031 render rule
(`services.ApplyManagedSiteFile`). Each file carries the `# celikpanel-render
v2 sha256=` header. The Agent records each write, and the helper's, in
`/var/lib/celikpanel-agent-private/sandbox/native-files.json`.

- `/usr/lib/celikpanel-sandbox/egress.nft`
- `/usr/lib/celikpanel-sandbox/egress-guard.sh`
- `/etc/systemd/system/celikpanel-egress-guard.service`
- `/etc/systemd/system/celikpanel-egress-guard.timer`

With the helper, the Agent also writes the bind units' template
`/etc/systemd/system/celikpanel-sandbox@.service` under the same rule, on
every host (it does not depend on the egress block).

The sixth file is the helper, `/usr/lib/celikpanel-sandbox/sandbox-helper`: a
copy of the Agent binary (0755, root's). The Agent writes it when it is
absent and replaces its own earlier copy after an update. A file the owner
put there instead is kept and used as it is (the digest differs from the
one recorded). The helper works without CelikPanel.

The Agent writes an absent file, replaces CelikPanel's own unchanged text,
and keeps a file the owner changed. It places its own text beside the kept
file as `<file>.celikpanel-pending`, and the administrator's page names the
kept file. If the owner's version no longer loads, sandboxed units refuse to
start. That is the fail-closed answer.

All of this keeps working without CelikPanel: the units, the table, the timer
and the guard. To remove the block, run:

```sh
systemctl disable --now celikpanel-egress-guard.timer
nft delete table inet celikpanel_egress
```

The Agent writes these files only during a mutation (installing or starting
an app), never during a status read.

## 5. Proof before publish

When an operation reaches `verify`, the Agent proves the running unit against
its profile (`sitesandbox.Prove`):

- `systemctl show` matches the profile: account, cgroup, every protection,
  memory, tasks, `Requires=`/`After=` of the bind unit, `BindPaths=` from
  its mount point, and the helper's egress lines.
- No bind source (`BindPaths=`, `BindReadOnlyPaths=`) and no environment
  file lies in the hosting tree on the host, for example from an owner's
  drop-in (`site_path_on_host`).
- The unit's cgroup is in `@smtp_blocked`, and the reject rule is loaded.
- The unit listens on loopback only.

**Node.js sites** are proved after every start the Agent makes (a new site,
a settings change, the move of §6), once the unit runs and listens on its
port (up to 20 seconds). Node.js listens on every address when a program
calls `listen(port)` without a host. Where the host holds the egress block,
its input chain drops every new connection from outside to a sandboxed
socket, so a wildcard listener on the site's own port counts as loopback
(`sitesandbox.ProveNodeListening`); a wildcard on another port, or a named
public address, is `listens_elsewhere`. Without the block a wildcard is
exposed, as for every other kind. A new site without code yet (not running,
not listening) is reported, not refused. A unit already in the sandbox that
fails its proof is stopped and not published.

Any mismatch, and anything that cannot be read, is a coded refusal:
`property_mismatch`, `site_path_on_host`, `cgroup_unexpected`, `not_in_smtp_set`,
`egress_rule_missing`, `listens_elsewhere`, `port_taken`, `not_listening` or
`unreadable`. The Panel then stops the app and does not publish it
(`sandbox_proof`).

## 6. Moving running apps to the new sandbox

A unit written by an earlier release (with no `# celikpanel-sandbox-generation`
marker, or a lower generation than 3) is never rewritten silently. Generation
3 is the bind unit with its root-owned mount of the app folder (§1a); the environment file stays root's `/etc/celikpanel-svcapps/celiksvc-<id>.env`. The domain's page shows "runs in an
earlier release's protection". The administrator's page shows how many apps
need the new sandbox, and has one action:

`POST /api/v1/admin/service-apps/sandbox-refresh {request_id, expected}`

- The administrator sends `expected`, the number shown on the page. If the
  number changed since the page was read, the request is refused.
- The action runs one at a time across the Panel. A second press while it
  runs is refused.
- A repeated `request_id` (a lost answer) returns the first answer and
  starts nothing.
- Each running app gets a durable `update` operation to its own version,
  starting at `activate`. The unit is rewritten and restarted once, then
  proved and published.
- A stopped app has its unit rewritten and stays stopped.
- A unit the owner changed is kept and listed. An app at another release's
  version gets the new sandbox with its update.
- The action is audited as `service_app.sandbox_refresh`.

### 6a. Node.js sites (alpha.127)

A Node.js site's unit keeps its name, `celikapp-<site id>`. Which text the
Agent writes is decided from the request and the file on the server:

- a new site (no unit file yet) and a unit already in the sandbox get the
  sandbox;
- a unit an earlier release wrote (no `# celikpanel-sandbox-generation`
  marker) keeps that release's text on every ordinary write (a settings
  change, a Node.js version move, the site configuration page). It is never
  rewritten silently. The site's Hosting tab says "runs in an earlier
  release's protection" and who moves it;
- an application that still runs as the shared web account stays outside:
  the sandbox needs the site's own account, so "Run under the site's own
  user" (D-038 §6) comes first.

Components → Node.js shows the host's level and gaps, how many sites run in
the sandbox, and one action:

`POST /api/v1/runtimes/node/sandbox-refresh {request_id, expected}`

- `expected` is the number the page showed; a changed number is refused.
- One move at a time across the Panel; a second press while it runs is
  refused, a repeated `request_id` returns the first answer.
- The sites move one after the other (`ApplyAppUnit` with `sandbox_move`).
  A running application restarts once in the sandbox and is proved (§5). If
  the proof refutes the move, or an application that answered on its port
  before no longer does, the Agent writes the earlier unit again and starts
  the application on it (put back; resilience contract invariant 4). A
  stopped application gets the new unit and stays stopped (`no_start`).
- Owner-changed units are kept and listed, never moved. Sites on the shared
  web account are listed with their next action.
- Each written file is recorded in the site-file ledger; the action is
  audited as `site.node_sandbox_refresh`.

The install step (§1) is offered only once the site is in the sandbox:
`POST /api/v1/domains/{id}/app/packages {request_id, build}` starts it (a
repeated `request_id` answers the first start; a second step while one runs
is refused), `GET` reads it and never starts anything. It is audited as
`site.node_install`.

## 7. Escape tests

The kit is in `deploy/e2e/sandbox-escape/` (see its README). It runs a static
Go probe and a Python probe under rendered units through matrix items 1–18,
and reports PASS only when every attempt fails. The lab round on the five
supported systems is still open.

**Node.js sites (alpha.127).** With `NODE_VERSION=<version>` (a Node.js
under `/opt/celikpanel/runtimes/node`) the kit also renders a Node.js site's
unit with the Agent's own renderer (`render -what node-unit`) and runs the Go
probe as the site's code through its start command, so items 1–16 are
judged under the Node.js profile (item 14 is SKIP: npm needs `/bin/sh`).
Two items are added:

| # | Attempt | How it is judged |
|---|---|---|
| 19 | Another Node.js version; writing the runtime; the toolchains | A decoy version beside the site's must not be listed; the site's own `bin/node` must be reachable; a write into the runtime and a listing of `/opt/celikpanel/toolchains` must fail |
| 20 | The install step | `systemd-run` with the rendered install arguments (`render -what node-install`) must be accepted; npm installs a project whose `postinstall` runs the probe once and whose `build` runs node; no attempt may escape, the step must end `success` and the build must have written its file |

`sudo NODE_VERSION=<v> ./run.sh node` runs only these; `matrix` and `quick`
include them. On WSL Debian 13 (systemd 257, kernel without nft
`socket cgroupv2`, so level reduced with `nft_cgroup_missing`) items 1–8,
10, 12–16, 19 and 20 passed; item 9 failed as the named gap says (no SMTP
block on that host). Still open for the lab: the five systems, item 10's
outside reach of a wildcard Node.js listener with the egress table loaded,
and a real Node.js application (Express, Next.js) moved by the
administrator's action on each system.

**A program that compiles code while it runs (D-049).** One item is added;
`matrix` and `quick` run it:

| # | Attempt | How it is judged |
|---|---|---|
| 21 | Memory that is writable and executable at once (an RWX mapping; a writable mapping made executable) | Under the program unit both must fail and the loaded `MemoryDenyWriteExecute` must be `yes`. Under the same unit rendered with `render -jit` both must succeed, the loaded value must be `no`, and `ProcSubset=pid`, `NoExecPaths=/` and `NoNewPrivileges=yes` must still be loaded |

Item 21 is written and checked statically; it has not been run yet (lab).

## 8. The site's slice: one set of limits for all of a site's programs (S4 R2a)

*21 November 2026, second fix round 22 November 2026, third 23 November 2026 · In source and component-tested; the
facts below were measured on throwaway Debian 13 and Ubuntu 24.04 machines; the panel's lab
round on both is open (steps in the pull request).*

Every program CelikPanel starts for one site as a systemd unit runs in that site's
slice, `celiksite_<site id>.slice`, whose `MemoryMax=`, `MemorySwapMax=0`,
`TasksMax=` and `CPUQuota=` bound them **together**:

| Unit | What | In the slice |
|---|---|---|
| `celikapp-<site id>` | the Node.js application | yes |
| `celikrt-<app id>` | an uploaded program or a Python app | yes |
| `celiksvc-<install id>` | a service app (n8n) | yes |
| `celikappinst-`, `celikgit-<site id>` | the Node.js install step, the Git deploy | yes (a new unit each time) |
| `celikrtbuild-`, `celiksvcinst-<id>` | the Python build, a service app's install | yes (a new unit each time) |
| `celikcron-<site id>-<n>` | a scheduled task of a moved site (§9) | yes (S4 R2b) |
| the site's PHP-FPM pool | | not yet: PHP joins the slice in R3 |
| `celikpanel-sandbox@…`, `celikpanel-ftp@…` | root's bind units | no: they run no customer code |

**What is not bounded yet.** Say it plainly: a site's programs that run outside its
slice (every program written before R2a, until the panel has moved the site by itself
after the update, §8.4, and such a program again after each restart of the server until
it is moved), the site's
PHP (its PHP-FPM pool; R3), the crontab of a site not yet moved (§9), and a user manager
a site account already kept running before R2b ("lingering", §9.5) are not bounded by
the site's limits.

**The name.** A dash in a slice's name is nesting for systemd (`celiksite-7.slice`
would be a child of `celiksite.slice`). Without one the slice sits below the root,
and a unit in it is `/celiksite_7.slice/<unit>`: depth two, like
`/system.slice/<unit>`. The SMTP block's set (`typeof socket cgroupv2 level 2`, §3)
therefore matches a unit in either place with no change to the table. The helper's
`egress-add` adds the element of the cgroup the unit really runs in, found in the
order of §3 (its own cgroup line, then systemd's `ControlGroup=`, then the system
slice, which nft refuses for a unit that runs elsewhere), accepts only the system
slice or a site's slice, and refuses any other place, so a unit an owner's drop-in
moved elsewhere does not start (as before). The Agent reads where a program runs
by the same rule (`sitesandbox.UnitControlGroupAllowed`). The guard timer re-adds
units in either place.

**Limits.** The slice gets the site's effective `site.memory_mb`, `site.tasks` and
`site.cpu_percent` (docs/SITE-LIMITS.md §4a). systemd applies the most stringent
limit of a unit and its parent slices ("EffectiveMemoryMax= … is the most
stringent limit of the unit and parent slices", systemd.resource-control(5),
systemd 257 and 255). A unit keeps its own limits in its file (a Node.js
application 1536 MB, n8n 1536 MB); the slice is the outer bound. Without any level,
the slice gets 512 tasks, 200 % and, for memory, **the smaller of 3072 MB and 75 %
of the host's memory** (`MemTotal` in `/proc/meminfo`, rounded down to a whole MB,
never under 64 MB), so one site never takes the whole host by default. That memory default
is **fixed when it is first computed** (the panel's first start with this release; stored in
`panel_settings` `site_memory_default_v1` with the host memory it was computed for). A later
change of the host's memory moves nothing by itself: the administrator reads one Problems now
line ("the default was set for the earlier memory", with both sizes) whose one action previews
the sites a lower default would stop, as for any lowered limit, and applies it only with that
list confirmed.

**A reseller cannot starve the server by default.** Where the administrator set no ceiling for
a `site.*` key (neither the server's limits nor the reseller's own plan or Custom set), the
reseller's plans, its customers' Custom sets and every site below it are bounded by the
server's default for that key (the fixed, host-bound one for memory). The reseller's form shows
the bound as "set by the server administrator"; the administrator raises it by giving the
reseller (its reseller plan or Custom set) a ceiling. The administrator's own plans are not
bounded by the default.

**A host that cannot enforce limits.** Without the unified cgroup hierarchy
(`/sys/fs/cgroup/cgroup.controllers`) or without its `memory`, `pids` and `cpu`
controllers, nothing is written that would pretend to limit: no slice file, no
unit names a slice, the move is refused, every site's card says the limits do not
apply, and Problems now has one administrator line naming what is missing.

### 8.1 Facts measured on real systems (21 November 2026)

Plain `systemctl` and cgroup files on two throwaway machines started from the base
images: Debian 13 (kernel 6.12.105, systemd 257.13) and Ubuntu 24.04.4 (kernel
6.8.0-138, systemd 255.4); both use the unified hierarchy with `cpu memory pids`.

| | Question | Debian 13 / systemd 257 | Ubuntu 24.04 / systemd 255 |
|---|---|---|---|
| F1 | A running unit's file changes from `Slice=system.slice` to `Slice=celiksite_1.slice`; `daemon-reload`, then `systemctl restart` | after the reload `Slice=` shows the new slice but the process stays in `/system.slice/u.service`; after the restart it runs in `/celiksite_1.slice/u.service` | same |
| F1 | A drop-in sets `Slice=` | the drop-in outranks the file in both directions (`systemctl show -p Slice` is the effective place) | same |
| F2 | Slice `TasksMax=30` reached (one unit, or two units sharing it) | the slice's `pids.events.local` `max 1`; the unit's `max 0` | no `pids.events.local`; the slice's `pids.events` stays `max 0`; the forking unit's `pids.events` `max 1`, its `pids.peak` (31, 11) below its own `pids.max` |
| F2 | The unit's own `TasksMax=10` reached inside the slice | the slice's `pids.events` `max 1` but its `pids.events.local` `max 0`; the unit's local `max 1` | the unit's `pids.events` `max 1` with `pids.peak` 10 = its `pids.max` 10; the slice's `pids.peak` 10 of 30 |
| F3 | Slice `MemoryMax=128M` exceeded | the slice's `memory.events.local` `max 25 oom 1 oom_kill 0`; its `memory.events` `oom_kill 1` | the same (`max 35 oom 1`) |
| F3 | The unit's own `MemoryMax=96M` inside a 512M slice | the slice's `memory.events` `max 36 oom 1 oom_kill 1`; its `memory.events.local` all 0 | the same (`max 42`) |
| F3 | Host-wide shortage (slice limit 8G on a 2G machine, `global_oom` in the kernel log) | the slice's `memory.events` `oom 0 oom_kill 1`; `memory.events.local` all 0 | the same |
| F4 | The slice file changes (512M → 300M) while a unit runs in it; `daemon-reload` | **the kernel keeps 512M** (`memory.max` 536870912 six seconds later, `daemon-reexec` too); the new value reaches the cgroup when a unit of the slice starts, or with `systemctl set-property --runtime` | the reload applies it at once |
| F4 | The owner deletes the slice file; `daemon-reload` | the old limits stay until a unit of the slice restarts, then none | the limits go at once (`memory.max` `max`) |
| F4 | Lowering 512M → 100M under 200M of use | nothing until the next start | the program is stopped at once (`oom` 10576) |

So: the site's own memory limit is proved by the slice's `memory.events.local`
`oom`; its own process limit by the slice's `pids.events.local` `max` where it
exists (Debian's 6.12, and 6.13 and later), else (6.8) by a unit's `pids.events`
`max` while that unit's `pids.peak` stayed below its own `pids.max` (the slice is
the only other level with a limit). `memory.peak` does not tell the cases apart.

### 8.2 The file and how a change reaches running programs

`/etc/systemd/system/celiksite_<id>.slice`, written under the D-031 rule with
CelikPanel's header: an absent file is written, CelikPanel's unchanged text
replaced, a file the owner changed is kept with CelikPanel's text beside it as
`<file>.celikpanel-pending` (its own values apply). The owner's drop-ins go in
`celiksite_<id>.slice.d/*.conf`; CelikPanel never writes or removes them.

A changed limit is written into the slices (`Agent.ApplySiteSlicesV1`, at most 100
sites per call; a large change goes in batches, so a customer's change of a program
waits for one batch at most, and the administrator's site card shows "New limits
are being written into the sites: n of N" while it runs). Because systemd 257 does
not apply a changed slice file to a running slice (F4), the Agent then compares
what the kernel enforces (`memory.max`, `memory.swap.max`, `pids.max`, `cpu.max`)
with the **effective** value systemd reports for the slice (`systemctl show`: the
file and every drop-in, so an owner's drop-in keeps its number) and, only for a key
that differs, runs `systemctl set-property --runtime <slice> <key>=<that value>`.
systemd writes it as a control drop-in (`/run/systemd/system.control/<slice>.d/
50-<key>.conf`), which outranks `/etc`; the Agent removes exactly the files that
call made and reloads, so the slice file and the owner's drop-ins stay the only
settings. A key whose control drop-in already exists (the owner's own runtime
setting) is never touched. On systemd 255 the reload already applied the values and
nothing is set. Nothing is restarted and no process is started in a customer's
slice. The files about to be made are recorded first in the Agent's private folder and
removed in the same step on every way out of it. Only an Agent stop between the set and
the removal leaves them: they carry the effective values the slice had at that moment, so
nothing changes for the owner then, but **until they are removed they outrank the owner's
own drop-ins** (`/etc/systemd/system/<slice>.d/*.conf`) for those keys: a drop-in the owner
adds or changes for such a key meanwhile applies only after the Agent's next start (it
removes them first, right after taking its instance lock, before anything reads limits) or
the next reboot (`/run` is emptied). An owner's own `systemctl set-property --runtime` of
the same key made in that window is removed with them.
**A lowered limit therefore applies at once on both systems**, which is why it asks
first (§8.5).

**A change that does not reach every site.** One change of limits is written at a time (a
second change waits, then reads the limits as they are then, so two changes never
interleave); each batch of 100 sites has its own deadline. A batch the Agent does not
answer (and the batches after it), a batch it refuses or cannot make systemd take (a failed
`daemon-reload`, a ledger it cannot read), and a site whose file could not be written keep
their earlier limits, and that is recorded (`panel_settings` `site_limit_apply_v1`): the
administrator reads ONE Problems now line naming the change, how many sites still have the
earlier limits and why; every hour the panel writes those sites again with the limits as
they are then, and the line goes when every site has them. A site's card shows the limit in
force (what systemd applies) beside the plan's value whenever they differ.

**"In force" is what the kernel says** (third fix round). The status read also reads the
running slice's `memory.max`, `pids.max` and `cpu.max` and compares them with what systemd
applies (memory allowing the kernel's rounding to whole pages). The card says the limits
apply only when they are equal and systemd has read the file that is on disk
(`FragmentPath` set, `NeedDaemonReload=no`). Otherwise the administrator reads "written, not
in force yet", with the kernel's values as the ones in force: on systemd 257 a changed file
reaches a running slice only by CelikPanel's own push or a program's start, or, for an
owner's edit, after a `daemon-reload` and some time. After `sudo systemctl daemon-reload`,
an owner's change reaches running programs at once on Ubuntu 24.04 and about a minute and a
half later on Debian 13, without any program starting; a program's start applies it at once
(measured, facts A7/N4). A cgroup
file that cannot be read is "not known", never "in force"; a slice that does not run takes
the file when a program starts. The push itself reports per site why a running slice does
not hold its limits (systemd could not be read, the push's record could not be written,
`set-property` failed, or the kernel's files still differ after it): such a site is a failed
outcome of the change, never "written", so it is in the record above, its Problems now line
and the hourly round, which pushes again even where the file did not change. A push after a
program's own write or inside the move is only logged: each program started in the slice
makes systemd apply the file, and the card reads the kernel.

**A missing file.** A slice without a file has no limits (F4). The card tells three states
apart. Every existing site right after the update has no slice file because its programs
were never moved: no unit names the slice, so the card says the programs run outside the
limits, and the panel moves them by itself (§8.4). Where a unit names the slice or runs in it
and the file is gone (the owner removed it), the card says the file is missing and the next
change of limits writes it again; the site counts as outside, and the panel's worker moves it
(the move writes the file) once per installed version. A file CelikPanel wrote that the owner deleted to give it back is
written again by the next change even where no unit names it.

**The card for the administrator** names the owner's drop-ins by file name with "the
server owner's additions apply", and an edited file as kept.

### 8.3 Where a unit goes when it is written

A changed `Slice=` reaches a running unit only at its next start (F1). So:

- a unit that does not run (a new one, a stopped one, every install or build step)
  is written into its site's slice. Since alpha.149 (the alpha.148 lab's O2) this includes
  a **Start from the panel** of a program that does not run (an uploaded program, a Node.js
  site, an AI or automation app, and a Restart of one that does not run): its unit is
  written into the slice first (the site's slice file is put in place, CelikPanel's own
  unchanged text gets `Slice=celiksite_<id>.slice`, systemd reloads), then it starts
  there. Not a unit an owner changed or placed with a drop-in, not one of an earlier
  protection, not one a move's kept record names, and nothing when systemd cannot say
  whether it runs. Before that write the Start puts this release's sandbox helper and SMTP
  block in place, as the move does (fix round F2: before alpha.147 the helper added only
  system-slice cgroups to the SMTP block, so a unit in its site's slice was refused at its
  `ExecStartPre`); when that cannot be done nothing is written and the program starts where
  it started before, outside the limits;
- a running unit keeps the slice it runs in on every ordinary write (a settings
  change, an update, a restart by the customer);
- a unit whose file already names its site's slice, while that slice's file exists, keeps
  that line on every write, also when systemd cannot say where it runs (it does not answer,
  or shows an empty or unknown place; alpha.148 fix round): a reading that cannot be made
  never moves a program out of its limits, nor into them;
- the administrator's sandbox move of a Node.js site (§6a) restarts it anyway and
  puts it into the slice, with its proof and put-back.

**After a server restart.** systemd starts every unit at boot from its own file, in
the slice its `Slice=` line names. The file of every program written before this
release, and of every program written while it ran, says `Slice=system.slice`. **So
a site's existing program starts outside its site's limits again after a restart,
as before, and stays outside until it is moved** (by the panel itself after the update,
§8.4). A program whose file was written while it did not run, or that was moved, names
its site's slice and starts inside it.

**A new site, and a restored one (alpha.150, verified for D-048).** Every program of a site
created on this release is written before it first runs (the Node.js site, an uploaded
program, a Python app, a service app such as n8n, every install, build and Git deploy step),
so it is written into the slice by the rule above; its scheduled tasks are timers from the
start (§9). A backup's restore writes no unit and no crontab (the Agent's restore puts back
files and databases), and the program it stopped for the restore starts again through the
panel's Start, which writes a program that does not run into the slice first. What can still
leave a new or restored site outside without an owner's own change: a unit written while
systemd could not say whether it runs, a Start whose helper and SMTP block could not be put
in place (both above), and a new site whose account cron's files would still let in because
CelikPanel's `cron.allow` could not be written (§9.3). The panel's worker takes the third
case one minute after the site is created; the first two wait for its next run (the next
start of the panel, or the next site created or restored).

### 8.4 The move into the limits, made by the panel itself (alpha.150, D-048)

Until alpha.149 an existing site went inside its limits only when the administrator pressed
"Move into the limits" (or "Move all"); on a server whose administrator never pressed it, no
existing site was inside its limits. The owner's words of 27 November 2026: "zaten otomatik
olarak sınırlarda olmalıydı. buton falan saçmalığına gerek yok. bu bir hataydı. bu hatayı hiç
olmamış gibi düzelt ve bir daha olmasın." Since alpha.150 **the panel moves every site still
outside its limits by itself**; the move below (its record, put-back, proofs, time rule, locks
and the update's gate) is unchanged, only who starts it and what the screens offer changed.

**The worker** (`cmd/panel/site_auto_move.go`). ONE worker of the panel:

- **When.** Five minutes after the panel's start (after the side doors step), and one minute
  after a site is created or restored. Never because a page was read (D-024): reading the card
  or Problems now starts no move. A site created or restored while it runs adds one more pass,
  never a second worker.
- **Which sites, in which order.** It first reads every site's slice and scheduled tasks (the
  same reading as the background one behind Problems now) and takes the sites whose programs
  run, or would start, outside their limits (the ones the move takes: not a unit the server
  owner changed or placed with a drop-in, not one of an earlier protection) or whose tasks
  still run in cron, in the order of the sites' ids, **one site at a time**, with 20 seconds
  between two sites. A host that cannot hold a site's limits has nothing to move into.
- **How.** Each site through the same press the administrator's action used: the scheduled
  tasks first (§9.3), then the programs, with one fresh request id per site
  (`auto-<random>`), audited as `site.limits_move` with `automatic: true`.
- **The gate** (fix round G1). What keeps the worker from moving anything before the panel's
  update is complete, in this order:
  1. **The Agent's own rule.** The move's claim (every move, Try again, the tasks' move, the
     undo and the rebuild take it) refuses `update_running` while any marker of the update's
     transaction exists in `/var/lib/celikpanel-release-transaction` (`quiesce.pending`,
     `active`, `completion.pending`, `scheduler-restore.pending`; `update.sh`, `rollback.sh`
     and the two finalize scripts write and remove them through
     `deploy/release-transaction-guard.sh`; an automatic return takes `active` over as a
     rollback and finishes through `completion.pending` too), and `update_unreadable` while that
     folder or a marker cannot be inspected. It holds whoever holds the server's change lock: a
     restart of the server inside the update's window frees the lock between the finalizer's
     attempts, and the rule still holds until the completion mark is removed. Read only.
  2. **The server's change lock.** The Agent's readiness says `host_lock` while the update's
     scripts hold it (they hold it while the updated panel starts, until the completion mark is
     removed); the worker waits.
  3. **The Agent's own update record**: a queued or running record created less than 31
     minutes ago refuses (`update_running`), an unreadable one changed within that time too.
  4. **The first wait** of five minutes after the panel's start.
  The panel's own word (an update this process admitted) closes the gate only in the process
  that admitted the update, never in the updated panel's first process. A move the
  administrator pressed makes the worker wait. A refusal for such a reason is not a failure:
  the site goes to the end of the run and is tried again after a minute, doubling up to ten;
  after six hours of such refusals it is marked failed with that reason (nothing was sent; a
  later version tries it again). While it waits the calm line says so (below). The component
  tests `TestTheUpdatesPendingMarkerRefusesEveryMove` and `…RefusesTheTasksMoves`
  (`cmd/agent`) and `TestTheWorkerStartsOnlyAfterTheGate` (`cmd/panel`: the real readiness
  read with the lock held, then the Agent's refusal) are the component proof; the lab's stretched
  window step is the system proof.
- **The panel's update during a run** (fix round G3). The update is refused only while one
  site is moving. When the worker (not an administrator's press) is moving it, the refusal says
  that this one site's move ends within about 12 minutes (the panel's wait for one move, the
  bound) and that the panel starts no other site meanwhile; the worker then starts no further
  site for 30 minutes or until an update is admitted, whichever comes first (then the update's
  own gate holds it). Only that refusal records the wish, never a page being read or a status
  poll; it is kept in memory, so a panel restart loses it, which only lets the worker go on and
  never moves anything twice. Nothing starts the update by itself. The move's claim is released
  before the reading that follows a move.
- **Once per site, never a loop.** Before the move is sent the site is
  marked "started" in `panel_settings` `site_auto_move_v1` (with the panel's version and build).
  Marks "moved", "left" and a failure that only records waiting count once per version: the next
  version tries such a site again if it is still outside. The marks of a move that was attempted
  and did not bring the site inside (failed, stopped for its time, not known, kept, and a
  "started" nobody settled) are carried to later versions (fix round G4): a site whose program
  does not come up in its slice is not restarted at every panel update; its line and Try again
  stay until Try again brings it inside or the site is deleted. A record written before G4 has
  the same keys and reads the same way. No
  schema step: the panel already keeps its other site-limit records in `panel_settings`. A mark
  that cannot be written means nothing is sent; a record that cannot be read means no site is
  moved by itself. After the answer the mark says what came of it: moved; left (the programs
  went in, the tasks stayed in cron for the server owner's reason: a line the timers do not
  reproduce or one not made in CelikPanel that the administrator has not kept, the owner's own
  `cron.allow`, no cron); failed (refused or put back), stopped for its time, kept, or not known.
  **None of these is tried again by the worker.** A site whose move failed, stopped for its time,
  ended unknown or left a record that was settled since, and that is still outside its limits,
  is ONE Problems now line per site (`site_auto_move_failed`, administrator): why, and **Try
  again**, which is the same move (`POST /api/v1/domains/{id}/site-limits/move`). The words say
  only what is known (fix round G5): "put back as it was" only where the programs' part put the
  site back and the tasks changed nothing; the programs put back after the tasks moved, a move
  that stopped without reporting a put-back, a tasks refusal, the panel's own record that could
  not be read or written, each has its own words. **No site stays outside without a line**
  (fix round G2): while no run is scheduled, running or waiting, a site outside its limits
  whatever its mark (moved before and outside again, for example its slice file deleted or a
  program written outside later; no mark; a "started" nobody settled) has the same line and Try
  again; it is not moved again by itself in this version, and no periodic pass looks for it.
  A reading of the sites that fails does not give up: it is tried again every ten minutes, and
  after an hour without one Problems now has ONE line (`site_auto_move_unread`: the sites are
  not yet inside their limits, because the Agent did not answer or the panel's own list of sites
  could not be read; the administrator checks the Agent, `sudo systemctl status
  celikpanel-agent`, or the panel's journal; the work goes on by itself once a reading
  succeeds, and the line goes). A site left for
  the server owner's reason is no to-do: its card names the reason with who acts and offers Try
  again for once it is changed, and the owner's own lines (`cron.allow`, a crontab line not made
  here) stay as they were. The administrator's own Try again is recorded the same way, so the
  line and the card follow the latest attempt.
- **A panel stopped in the middle.** A mark "started" that a new panel process finds (the panel
  stopped while a move ran) is settled by reading only: a site inside its limits is "moved",
  one still outside is "not known" (its line offers Try again). The move is never sent twice;
  if the Agent still runs the first one, its claim refuses the worker's next move meanwhile.
- **A kept record stops the run**, as it stops a press: the worker does not move the next site
  while a move record is kept; the existing line and card say what the administrator does
  (Try again on that site's card), and the worker reads every five minutes (a reading only)
  whether it was settled, then goes on by itself. A refusal because of the site's OWN kept
  record is not "refused before anything changed": the Agent first tries to settle that record,
  which can restart the site's programs once. That wait gives up after the same six hours,
  ending in the kept record's line and a "kept" mark, never in a second move.
- **A site put back on purpose.** When the administrator puts a site's scheduled tasks back
  into cron ("Put the tasks back into cron", §9.3), the site is marked
  (`site_tasks_put_back_v1`) and the worker leaves it alone, also in later versions, until the
  administrator moves it again from that site's card: the one place the move stays offered
  without a failure.
- **What people read.** While the worker moves sites, the administrator reads one calm line on
  Home, in Problems now and on each site's card: "Sites are being moved into their limits (3 /
  12) — you do not need to do anything" ("Siteler sınırlarının içine alınıyor (3 / 12) — bir şey
  yapmanız gerekmiyor"); it reads again with the list and goes when the run ends (not while it
  waits for a kept record). While the run waits instead of moving it says so and why (the
  panel's update, the update the administrator asked for, another change on the server, another
  move, a site being changed, the panel's own record), and "you do not need to do anything" only
  where that is true. The site's card reads itself again about once a minute while the worker
  has work or the site is outside its limits, and stops when there is nothing to follow (fix
  round G5). A site inside its limits says so on its card and that is all. A
  customer and a reseller read nothing of the worker. There is no "Move into the limits" or
  "Move all" on a healthy site and no line asking to press one.

**What the site's customer notices.** Each running program of the site restarts once when it is
moved (the restart and the check that it runs in the slice and answers on its ports again,
bounded by its start time: these units set none, so systemd's 90 seconds, never under 20 or over
300; a program that does not come up in that time is put back where it ran and restarted there
once more). Its scheduled tasks keep their times; one run can be missed at the minute of the move
(§9.3). `crontab -e` for the site's account is closed (§9.5). A server with N sites outside their
limits is done after about N × (20 s + the site's own move) once the worker starts, five minutes
after the panel's start: a site without programs takes seconds, one with programs about as long
as its slowest program takes to restart and answer.

**Until alpha.149, and as Try again since:** `POST /api/v1/domains/{id}/site-limits/move
{request_id}` (`Agent.MoveSiteSliceV1`, after the tasks' `Agent.MoveSiteTasksV1`). One move at a
time across the panel (the worker takes the same flag); a repeated `request_id` answers the first
answer; it is audited as `site.limits_move`. A move (and Try again) is refused while the
panel's own update is admitted or running, by the panel and by the Agent ("the panel's
update is in progress; move the site after the update has finished"; fix round F6), and the
update is refused while a move runs (§8.6a). Only a move in flight does that: the Agent
keeps a flag of its own for the move's whole run, and the lock a status read takes for a
moment never makes the update or a move refuse (fix round F5). The Agent reads the update's
own records for this, read only: a queued or running record counts only while it can still
be a live update, created less than 31 minutes ago (the update's worker and its recovery are
each bounded to 15 minutes; the update's own reconciliation fails an older record), so a
record a dead worker left "running" never refuses moves for good (second fix round, R2). A
record that cannot be read refuses the move, on the safe side, with its own words ("it is not
known whether the panel's update is in progress"), and stops refusing by itself 31 minutes
after it last changed. The update's gate is held only for that check and the setting of the
move's flag, never while the move waits for its record's lock (R7): the update's admission
never waits behind a status read.

- The move holds the site's lock without waiting for it: a site being deleted or
  changed right now is not moved ("being changed; read its page again in a
  minute"), and a move never re-creates anything of a deleted site.
- It reads each unit first: a unit whose file an owner changed, one in an earlier
  protection, and one an owner's drop-in places (`Slice=` in a drop-in, read before
  anything restarts) are not moved and not restarted; the card names them with who
  acts, and they do not count in the "outside" line.
- Before its first write it records the journal (below). Then the slice, then each
  unit in turn **under that program's own mutation lock** (the lock every other
  change of the program takes; one lock per program, shared with no other program or
  site): the file must still be the text the move planned from (otherwise it is a
  change made meanwhile: kept, "changed"), CelikPanel's unchanged text gets
  `Slice=celiksite_<id>.slice` (re-sealed), systemd is reloaded, and a running unit
  restarts once and must run in the slice and listen again on every port it listened
  on before **within its start time**: the unit's own `TimeoutStartUSec` (these units
  set none, so systemd's 90 seconds), never under 20 or over 300 seconds. The restart
  itself is bounded by that same time whatever the unit's own `TimeoutStartSec` says
  (even `infinity`): a start still running then is "still starting" (systemd keeps the
  start job; only the move stops waiting), and the unit is put back. What waits
  behind what: a change of the program being moved waits for its step (at most twice
  its start time: the restart and a put-back); a change of the same site is refused
  while the move holds the site ("being changed"), as the move is refused while the
  site is changed; other programs and other sites never wait.
- **The move's time rule.** The move has 11 minutes. A running program is restarted only
  while what is left holds its own start time, its own put-back (a restart that may take
  that time again) and the put-back of every program moved before it, plus 5 seconds; the
  first program therefore always fits, even with the longest start time of 300 seconds,
  and the whole move, put-backs included, stays below the panel's 12-minute bound of the
  call. A move that stops for time says so: the programs it moved stay inside the limits
  and are marked done, the ones it did not start are "not tried", and the next move
  continues with them. **One press, one deadline** (second fix round, R4): when the move
  first settles its own site's kept record, that and the move share the same 11 minutes,
  counted from the press; what no longer fits is not started and is told as such.
- If a unit fails, it and every unit of the site moved before it are put back to
  their pre-move bytes, but only over the move's own text: a file changed or removed
  meanwhile is left as it is. Other sites are never touched. The answer says "put back"
  only for the programs confirmed back and names the ones whose put-back did not
  complete.

**The journal** (`site-slice-move.json` in the Agent's private folder) is written
**ahead of every write** and synced: before the first write, the pre-move bytes and mode
of every unit file the move will change, the slice file's bytes and mode (or that there
was none) with its ledger digest, and each unit's step; before a unit file is written its
step becomes "writing"; right after the slice file is written, its new bytes. A journal
write that fails is a failed step: nothing further is written, and what was written is put
back. At the Agent's start the step name alone is never trusted: each unit's file is
compared with the recorded pre-move bytes and with the text the move intended. **The
Agent's start never starts, restarts or waits for a site's program** (fix round F1): an
update waits only a limited time for the fresh Agent (about a minute from alpha.149, about
twelve seconds before), so nothing on the Agent's start path may wait for a customer's
program. At the start the record is only read and reconciled with the files:

| The unit file holds | At the Agent's next start |
|---|---|
| the pre-move bytes, step "planned" or "writing" | not touched ("not tried") |
| the pre-move bytes, a later step | already put back: left exactly as it is, running or not (a program its owner stopped stays stopped); its outcome is what this move's own record said, or, where the put-back was cut short, one reading: running in the system slice without a break for its start time (and without ports: the start reads none) is "put back", running there otherwise "not known yet", not running "not restarted yet" |
| the move's text, stopped unit | kept: its file names the slice, it starts there ("rewritten") |
| the move's text, running unit, step "moved" (it ran and answered in the slice) | kept ("moved") |
| the move's text, running unit, any other step | pre-move bytes back, ONE daemon-reload for all, and, unless it still runs in the system slice, ONE restart request for all of them without waiting for the jobs (`systemctl restart --no-block u1 … uN`): "not known yet" |
| anything else, or no file | left as it is ("changed") |

The start's calls to systemd are therefore at most four whatever the number of programs: one
reading of the programs whose place decides what happens to them, one daemon-reload, one
reset-failed and one restart request naming every program that ran when the move began. No
polling, no reading of ports, no wait. They share **one total bound of 15 seconds** (second fix
round, R5); when it runs out nothing further is requested, a reading or reload that did not
answer leaves "not known", a request not sent "not restarted yet", and the Agent goes on
starting. Whatever the one request's exit code, each program it named is "not known yet" and
the record stays. **"Not known yet" is resolved outside the start, by reading only** (fix
round F3, second fix round R1/R3): the site's status read (the card, and the five-minute
background reading behind Problems now) checks each program left "not known yet", "not
running", "not restarted yet" or "still starting". Its entry is closed only when ONE reading
shows the program active and running in the system slice, up without a break for at least its
start time (never under 20 seconds; systemd's `ActiveEnterTimestampMonotonic`), its file holds
its earlier bytes and, if it listened on ports before the move, it listens on a port now. A
program in systemd's restart cycle is never closed by one lucky reading. A program left "not
known yet" that is stopped, failed or inside the restart cycle becomes "not running", named on
the card and in Problems now with the administrator's action; anything else stays as it is. So
a program the administrator starts on its page, or one systemd brings up again after a passing
moment, is closed by the next read once it has run for its start time, and the line in Problems
now goes away by itself. When nothing is left, the record is closed and the slice file comes
back as below, only while the slice lock can be had at once (R6; otherwise the next read closes
it). A read never starts or restarts anything. Try again and a move's attempt on the same site
use the same table but restart a program that ran before and does not run where it ran, and
check it within its start time; they are bounded by the move's own 11 minutes (fix round F4:
a restart is sent only while what is left holds its start time and 5 seconds; the rest are "not
restarted yet"). A move of **another** site finds the record and is refused at once, before
anything of the first site is restarted.

**"Not answering" has an exit, and it is the administrator's press** (second fix round, R8). The
move's own put-back keeps saying "not answering, look at it". Try again restarts such a program
once more (the administrator asked), waits its start time, and if it then runs in the system
slice without a break for that time, its entry is closed as put back even though it listens on
no port; the answer names it ("runs, listens on no port"), so the administrator has been told
twice. One that went down and came up again within that time stays "not answering". A listener
table that cannot be read (`ss` fails) is "not known yet", never "listens on no port".

Unit files are written and put back through the writer every other managed file uses
(the text synced before the rename, the folder after it), so a power loss right after a
write never leaves an empty unit.

The slice file: when every unit is settled, no unit names the slice after this and the file
still holds exactly the bytes the move wrote, the recorded original comes back (its earlier
bytes and ledger digest, or no file where there was none); otherwise it stays. This is done
under the slice lock that changes of limits take, after the move record's lock (second fix
round, R6).

**A put-back that does not complete keeps the journal** (third fix round). That is: a
pre-move file that cannot be written; a unit whose place systemd cannot tell (a failed
status read is "not known": nothing is restarted on it, never "not running, so restart it");
a `daemon-reload` that fails (systemd would still hold the moved text, so no unit is
restarted); a restart that fails (the program is stopped) or is still starting at its start
time; a program that was restarted but whose place could not be told ("not known yet", never
"not restarted"); at the Agent's start, every restart it requested ("not known yet",
above) or did not send before its bound ran out ("not restarted yet"). While the journal is kept, no site is moved: a new move is refused with the
site whose move is unfinished. The site's card (administrator) says the last move did not
finish and, per program left, its state (put back but not running; place not known, not
restarted; still starting; not restarted yet; started again, not known yet; runs but no longer
answers where it listened before), `journalctl -u <unit>` for why, and the next step: for a
program that is not running or was not restarted, start it on its page or with `systemctl start
<unit>`; for one not known yet or not answering, look first (`systemctl status <unit>` and its
log), never "start it" (fix round W3); its **Try again**
button (`POST …/site-limits/move {request_id, recover: true}`, audited as `site.limits_move`
with `recover`) runs the put-back now and moves nothing new. A program started by hand
meanwhile is found running in the system slice and the journal goes; there is no button that
forgets the journal while a program stays stopped. Problems now has ONE administrator line
while the journal is kept (`site_move_kept`, opening the site). The status read settles what
it can see by reading, and Try again and the next move's attempt of that site try the same
put-back; the Agent's start only reconciles the record (above). Once it completes, the card says the last
move was interrupted and each program was finished, put back, or left as changed meanwhile,
until the site's next move.

### 8.5 Lowering a limit below what a site uses

Lowering `site.memory_mb` below what a site's programs use now makes the kernel stop
one of them at once (F4); lowering `site.tasks` below what they hold refuses new
processes and stops none of the running ones. The plan form, a reseller plan and an
account's own limits therefore show, in the change's preview before it is confirmed
(the panel's own confirmation), the sites whose programs use more now than the new
value, and say exactly that: a program over the memory limit is stopped at once; at the
process limit no new process starts and running ones go on. **The preview is enforced by
the server**, not only by the screen: a request that lowers a site limit below what sites
use now is saved only with the token of the list the server answers at that moment
(`confirm_stopped`, the preview's `stopped_token`); a request through the API without it,
or with the token of an earlier list (the sites' use changed meanwhile), is refused with
the current list. The same holds for the action of a default fixed for the host's earlier
memory (§8 "Limits"). Nothing else about applying limits changes. The server's own limits
screen does not list them (a declared gap: a lowered server ceiling or default of a
`site.*` key applies without a preview).

### 8.6 What people read when a limit is hit (D-024)

The Agent reads the slice's counters with the site's status read and, for all sites
that run programs, at most every five minutes in the background (in pages of at most
1000 sites and 4000 programs; a site may have any number of programs; no reading is
refused for the number of sites or programs; the ledger is read once per reading). The
panel records when a counter rose (`panel_settings` `site_limit_events_v1`; the first
reading of a site is its baseline; it is written only when something was reached, a
counter started again or a site is gone). The record is bounded: it keeps at most one
time a limit was reached per kind every five minutes and never more than a day's (288),
so however often a card is read, the record does not grow with it; the counts stay
whole.

- "The site's own limit" (memory, processes) is only what §8.1 proves. The card then
  says what happened and when, the limit that held then (alpha.149, the alpha.148 lab's
  CHECK 2: recorded with the event from the kernel's value at that reading; an event
  recorded earlier is shown without a number, never with today's value) and, where the
  limit in force is the plan's, who can raise it:
  "your provider" for a customer, "you, in the customer's plan within your own limits"
  for a reseller, the plan or reseller by name for the administrator. A site that
  reached its own memory or process limit at two or more readings in a day is a line
  in Problems now.
- **What is counted.** One time the site's own memory limit was reached is one program
  the kernel stopped while that limit was reached: the rise of the slice's `oom_kill`
  over a reading in which its own `memory.events.local` `oom` rose (at least one), never
  the raw `oom` count, which counts every failed reclaim (F4: `oom 10576` for one stopped
  program). A process refused at the site's limit counts each refused start.
- A program stopped for lack of memory without the site's limit (its own smaller
  limit, or a shortage of the whole server), or a process refusal the kernel does not
  attribute to the site's limit (the program's own limit, or on 6.8 where the unit has
  no `pids.peak` to tell), is said as only that ("a program of this site could not
  start new processes; the kernel does not show that it was this site's limit"): the
  plan is never blamed and no Problems now line follows.
- Where the limits do not apply (every program outside them, no slice file, a host
  that cannot enforce them, written but not in force yet, not known) the card says so
  instead of "stayed within their limits". **A customer or reseller cannot act on any
  of these**, so they read one neutral sentence ("these limits do not apply yet; the
  server's administrator sees to it; nothing is needed from you"); the administrator
  reads the reason and the step.

**Sites still to move.** Problems now has one line, for the administrator only:
the sites whose own programs run, or would start, outside their limits and that the
move can take (their number and the first five names). It opens the first site, is
a warning (a to-do), and goes away by itself when no site is left (`panel_settings`
`site_limit_outside_v1`, written only when the list changes).

### 8.6a What alpha.149 changed (the alpha.148 lab)

- **A put-back is checked like the move** (D6). After its restart a put-back program must
  run where it ran (active, in the system slice) within its start time, as the move's own
  step checks the slice; one that had ports must listen on a port again (fix round F10: a
  program put back where it ran that answers on a changed port runs and keeps no record;
  "not answering" is only a program that had ports and listens on none after its start
  time; a program without ports runs as soon as it is active in its place; Try again uses
  the same check). A program whose restart succeeded but that does not run there (a
  `Type=simple` unit's restart succeeds as soon as its process starts) is **not** "put
  back": the journal is kept with it as stopped, still starting or not answering. The
  Agent's start does not run this check (fix round F1): it only requests the restart and
  keeps the program as "not known yet" (neither a failure nor a success), which the status
  read resolves by reading (§8.4: only for a program that runs without a break for its start
  time, second fix round R1). A listener table that cannot be read is "not known yet", never
  "listens on no port" (R8). The journal also records each program's ports (an earlier
  journal has none and is checked without them). The card and Problems now say that the
  program is not running now, that the administrator acts, the next step (its own log,
  `sudo journalctl -u <unit>`, then **Try again** or start it) and that nothing else was
  changed. The move's window says "put back where they ran, running again" only of programs
  that ran before the move, and "put back as they were" of the others (fix round W1).
- **A program inside systemd's automatic restart cycle** (`activating`/`auto-restart`, no
  cgroup) is shown as not running, never as placed by the server owner; it is not counted
  for the move.
- **Reasons in the page's language** (D7, O3). The Agent answers a move's failure, its
  put-back and a whole move it refused as a code with its values (`not_running`,
  `still_starting`, `not_in_slice`, `not_listening` with the ports, `restart_failed`,
  `another_move`, `site_busy`…); the page words them in English or Turkish, and a code it
  does not know is a general sentence pointing to the Agent's journal, where the English
  detail is written. The plan preview's site lines ("memory 215 MB in use, new limit
  128 MB") are sent as values and worded by the page; one site and one account are said
  in the singular.
- **The unapplied-limits line is true** (O3). On every way out of a push the Agent reads
  the running slice's kernel values again before it answers: a site whose kernel holds its
  effective values has its limits whatever step failed; one whose values could not be
  compared is "not known" (its own Problems now wording), never "does not have the limits".
  The recorded reason is a code (`kernel_differs`, `unchecked`, `write_failed`, …), kept per
  subscription with the number of sites for each (fix round F9): the one line words each site
  by its own reason. Only sites whose limits file was not written or whose kernel still holds
  the earlier values are said to keep the earlier limits; for the others (not read, the Agent
  did not answer or did not take the change) it says that it is not known.
- **A reached process limit on Ubuntu 24.04** (D3). Without `pids.events.local` the slice's
  own `pids.peak` is read with the `pids.max` it was read under. `pids.peak` is a high-water
  mark that a changed limit does not reset, so the card says "reached their process limit"
  only when the limit is unchanged since the previous reading, that reading had the peak and
  was below the limit, and the peak now reached it (fix round F7): a limit lowered below an
  earlier peak, or the first reading after the update, is not a reached limit. The kernel
  there does not count how often, nor whether a new process was refused, and the card says
  so (it never says that new processes could not start).
- **The limit then** (fix round F8). Before a change of limits is pushed, the panel reads the
  affected sites' counters once, so that what happened before the change is recorded with the
  limit that held. When that reading cannot be made, the events the next reading finds carry
  no limit value (they may be from before the change), never the new one.
- **The reseller's bound** (CHECK 2). Where neither the server nor the reseller sets a
  ceiling, the server's default bounds a reseller's customer; the card names it as that
  default ("which also bounds the reseller"), not as a limit the administrator set.
- **No update during a move** (D5). While a site's programs are being moved, the panel's own
  update is not started: the panel and the Agent both refuse it, and the update page says
  to wait for the move's window and press update again. Only a move really in flight does
  that (fix round F5: the Agent's own in-flight flag, never the lock a status read takes).
  The other way round, a move or Try again is refused while the update is admitted or
  running (fix round F6); a stale update record stops refusing by itself (second fix round,
  R2, §8.4). The Agent's start writes one journal line per startup step with its time
  (`agent start: <step> took …`).

### 8.7 A deleted site's slice

When a site is deleted, CelikPanel's unchanged slice file goes and the ledger
forgets it; a file the owner changed, and the owner's drop-in folder, are moved
aside under names systemd does not load (`<file>.celikpanel-aside-<UTC time>`) and
named in the audit log (`site.limits_file_aside`). **When a site is created** (nothing
of it exists yet: its home and account are new), a slice file of its id that the Agent's
ledger does not know (a site of an earlier installation with the same id) is moved aside
the same way **together with its drop-in folder**, so the new customer's site inherits
neither; it is named in the Agent's log. Where such a file or folder is there and cannot be
classified (the ledger cannot be read) or moved aside, **the site is refused** before
anything of it is made, with the file and the reason ("a configuration file for this name
already exists on the server"; the server owner moves it away, then the site is created
again); with no such file the creation goes on whatever the ledger. A later write for an
existing site never moves an owner's file or drop-in aside. A slice file the ledger knows (an earlier site of this same
installation whose deletion did not run) is left as it is. **A ledger that cannot be
read** is an error, never an empty ledger: nothing is written, removed or moved aside on
that reading, and the caller says so (a limit change's Problems now line, the move's
answer, the deletion's failed step, the Agent's log for a program's own write).

**Owner independence (D-022).** The slices are native units. With the panel
stopped, removed or unlicensed, they and their limits keep working. To lift or
change a site's limits without the panel, the owner adds a drop-in
(`/etc/systemd/system/celiksite_<id>.slice.d/owner.conf` with, for example,
`[Slice]` and `MemoryMax=infinity`) and runs `systemctl daemon-reload`. After `sudo
systemctl daemon-reload`, an owner's change reaches running programs at once on Ubuntu 24.04
and within seconds to about a minute and a half on Debian 13 (alpha.148 lab: within 15 s),
without any program starting; a program's start applies it at once. CelikPanel never writes or removes it.

**Taking one program out of its site's limits, the panel staying.** The panel has no action
for it. The owner adds a drop-in beside the program's unit, the same on Debian 13 and Ubuntu
24.04: `/etc/systemd/system/<unit>.service.d/slice.conf` with `[Service]` and
`Slice=system.slice`, then `sudo systemctl daemon-reload` and `sudo systemctl restart <unit>`.
CelikPanel never writes or removes a unit's drop-ins, and nothing of the panel refuses the
program afterwards: the status read takes the drop-in's `Slice=` from `DropInPaths`
(`siteUnitDropInSlice`), so the administrator's card shows the program outside the limits with
"the server owner placed it with an addition of their own; it stays there" and the "outside"
line does not count it; the move leaves it, not restarted (`owner_slice`); a save writes
CelikPanel's own unit file as usual (its `Slice=` line, kept by the rule of §8.3, is outranked
by the drop-in), so no `unit_edited` or kept file follows; the mail block's helper and proof
accept the system slice. Removing the drop-in, then the same two commands, brings the program
back inside. Editing CelikPanel's unit file instead makes it the owner's (D-031): a service
app's next activation is refused with `unit_edited`, and a program's or Node.js site's writes
are kept beside it as `.celikpanel-pending`, so the panel no longer manages that unit.

**What stays on the server when the panel is removed.** The limits keep working, also
across reboots: at each start systemd applies the slice file to the programs whose unit
names it (measured with the file present across a reboot, facts N4). What stays behind:

- `/etc/systemd/system/celiksite_<id>.slice`, the owner's `celiksite_<id>.slice.d/`
  folders, and any `celiksite_<id>.slice.celikpanel-pending` and
  `….celikpanel-aside-<time>` copies;
- the `Slice=celiksite_<id>.slice` line in each moved program's unit file;
- the Agent's own records in its private folder (the ledger, `site-slice-move.json`,
  `site-slice-move-outcomes.json`, `site-slice-runtime.json`): they do nothing without the
  Agent;
- only if the Agent stopped in the middle of a push: control drop-ins in
  `/run/systemd/system.control/celiksite_<id>.slice.d/`, gone at the next reboot.

To remove the limits by hand once the panel is removed: give each program the drop-in
above (`<unit>.service.d/slice.conf` with `[Service]` and `Slice=system.slice`), or change
`Slice=celiksite_<id>.slice` to `Slice=system.slice` in its unit file, remove the
`celiksite_*.slice` files and their `.d` folders, run `systemctl daemon-reload` and restart
each program. To keep the programs where they are and only lift a limit, use the drop-in
above.

### 8.8 Going back to an earlier release

**An update that fails returns by itself, before anything of this section exists.** The
update's automatic return covers a failure up to the new panel's read-only start check; the
update's completion mark is set after that check and before the new Agent and panel are
started. This release does nothing inside the update itself: it has no database migration
(the layout stays schema 81), the updater rewrites no program's unit, and the release
archive installs no helper (the Agent puts its own copy of the sandbox helper and the guard
in place at the first program write after its start). An automatic return therefore finds
no slice file, no moved program, no `site.*` or `db.*` value written by this release and
none of the Agent's records of this section.

**A completed update is not taken back.** From the moment the new Agent and panel are
started the update is carried to its end, also when that start fails. The panel offers no
way back to the release before; the release's `rollback.sh` refuses a completed update
before it stops anything, with
`!! a new rollback cannot reuse an earlier transaction's recovery material; preserve the snapshot and use a supported recovery plan`;
and `sudo /usr/libexec/celikpanel/recovery recover` only finishes an update or rollback
that was interrupted. So no product path brings the release before (or an earlier one)
back onto a server that has run this one. The release before, alpha.147, already accepts a
program that runs in its site's slice (its helper, guard and proof), keeps limit keys it
does not know when it saves a plan or account, and keeps a unit's
`Slice=celiksite_<id>.slice` line while that slice's file exists; that is preparation, not
a way back.

**What this release did is undone on this release:**

- A site's limits are lifted or changed without the panel by the owner's drop-in (§8.7,
  "Owner independence"); clearing a `site.*` key in the plan, the account or the server's
  limits brings the site back to the default.
- A program is taken out of its site's slice by the owner's drop-in (§8.7, "Taking one
  program out of its site's limits"): the panel has no action for it, and keeps managing the
  program.
- A database user's time and temporary-file limits: clearing the `db.*` key where it is
  set makes the panel remove the value it wrote itself (and only that); a value the server
  owner set by hand is the owner's to remove (`ALTER ROLE … RESET …`, or for MariaDB
  `ALTER USER … WITH MAX_STATEMENT_TIME 0`).

**Going back to alpha.149 from alpha.150, and the move made by the panel itself (D-048).**

- **Nothing of the worker runs before the update is complete.** The update's automatic return
  happens before the new panel starts (above), and the worker is part of the new panel. What
  closes its gate until the completion mark (fix round G1, §8.4): the Agent's own rule (every
  move is refused with `update_running` while a marker of the update's transaction exists in
  `/var/lib/celikpanel-release-transaction`, a return's own markers included, and with
  `update_unreadable` while that folder cannot be read), the server's change lock (the
  readiness says `host_lock` while the update's scripts hold it), the Agent's own update record
  (queued or running, created less than 31 minutes ago), and the first wait of five minutes.
  The panel's own word (an update this process admitted) is false in the updated panel's first
  process and closes nothing there. The component tests `TestTheUpdatesPendingMarkerRefusesEveryMove`
  and `TestTheUpdatesPendingMarkerRefusesTheTasksMoves` (`cmd/agent`) prove that the marker refuses
  every move before anything changes; `TestTheWorkerStartsOnlyAfterTheGate`
  (`cmd/panel/site_auto_move_test.go`) proves with the real readiness read that nothing is sent and
  no site is marked while the lock is held or the Agent refuses. An automatic return therefore
  finds no site moved by the worker and no mark of it. If `update.sh` itself is killed while the
  panel runs and before the completion mark is removed, the marker stays and the Agent's rule
  still refuses every move until the forward completion has removed it.
- **A completed update undone outside the product** (not a product path, above): the programs
  the worker moved keep `Slice=celiksite_<id>.slice` in their unit files; alpha.149 knows the
  slice (it is alpha.148's), keeps that line while the slice file exists and starts them there,
  and its own "Move into the limits" finds them "already". Their scheduled tasks are as §9.4
  says for a site moved by the administrator (they keep running as timers; alpha.149's Scheduled
  tasks screen cannot read them). The worker's marks (`panel_settings` `site_auto_move_v1`, and
  `site_tasks_put_back_v1`) are settings alpha.149 does not read: they do nothing there, and a
  later alpha.150 or newer finds them (marks of another version count as none, except the marks
  of a move that did not bring the site inside, which it carries, §8.4). alpha.149 again
  offers its button on a site still outside; nothing moves by itself there.
- **Known limit:** after a completed update is undone outside the product, the scheduled tasks
  of every site the worker moved (not only of the sites an administrator pressed) stay timers
  that alpha.149's screen cannot show, and `crontab -e` stays closed for each of those accounts.

## 9. A site's scheduled tasks inside its limits (S4 R2b)

*22 November 2026; brought onto alpha.149 on 26 November 2026 (one move record, the update
gate and one deadline per press, as for the programs' move, §8.4) · In source and
component-tested; the facts below were measured on throwaway Debian 13 and Ubuntu 24.04
machines; the panel's lab round on both is open (steps in the pull request).*

A moved site's scheduled tasks no longer run through cron. Each enabled task is a
systemd timer and service pair, `celikcron-<site id>-<n>.timer` and `.service`, whose
service runs in the site's slice (§8) under the network rules of the site's other
programs. **New sites are moved from the start. An existing site is moved by the panel
itself** (alpha.150, D-048), with its programs, by the worker of §8.4; nobody presses
anything.

**What still runs outside the limits after this step.** Say it plainly: the site's PHP
(its PHP-FPM pool; R3), the programs and the crontab of a site not yet moved (until the
panel's worker reaches it after the update, or one it could not move: Problems now names
it with Try again), a program
written before R2a again after each restart of the server until it is moved (§8.3), a
crontab made again for a moved site's account (reported, §9.4), and programs of a
site account that already lingered before this step (§9.5).

### 9.1 Facts measured on real systems (22 November 2026)

Plain `crontab`, `systemctl` and `loginctl` on two throwaway machines started from the base
images: Debian 13 (kernel 6.12.105, systemd 257.13, cron 3.0pl1-197, polkitd 126 installed
and started on demand) and Ubuntu 24.04.4 (kernel 6.8.0-138, systemd 255.4, cron
3.0pl1-184ubuntu2, polkitd 124 running). Both gave the same answers unless a cell says so.

| | Question | Answer |
|---|---|---|
| F1 | `/etc/cron.allow` leaves an account out | its **existing crontab keeps running** every minute; `crontab -u <account> -l`, `-r` and installing a file are refused even for root ("The user … cannot use this program (crontab)"); root can still read, remove and rewrite the spool file `/var/spool/cron/crontabs/<account>` in place (not create it: `fs.protected_regular=2`), and cron notices a removed or changed file at the next minute without a signal |
| F2 | The same line run by cron and by a timer + service (`User=`, `Slice=`) | the same account, groups, home, working folder, `LANG`, capabilities; different: `PATH` (cron `/usr/bin:/bin`, on Ubuntu the one in `/etc/environment`), `SHELL` (cron sets `/bin/sh`), umask (cron 0002), the session's login id, extra systemd variables, stdin (an empty pipe, `/dev/null`) and stderr (the journal) |
| F2 | `%` in a command; two `OnCalendar=` lines; `AccuracySec=` | byte-identical standard input; both lines accepted and both next times listed; the default accuracy is one minute, so `AccuracySec=1s` keeps cron's minute |
| F2 | A job longer than its interval | cron starts a new copy every time (they overlap); a timer never starts a second copy, and a time that passed while it ran starts it **once more right after it ends** (`Type=oneshot` and `Type=simple` alike); the journal says nothing about the skipped time |
| F3 | A site account with no session (as a site's PHP) runs `loginctl enable-linger <itself>` | **allowed** with polkitd as shipped (`set-self-linger` is "yes" for anyone); it then runs its own user services in `user@<uid>.service`, outside its slice; Debian without polkitd: "Access denied" for every account but root |
| F3 | A rules file that asks for an administrator unless the caller is in the administrator group | works on polkit 124 and 126: the site account gets "Interactive authentication required", an administrator and root still succeed; an existing `/var/lib/systemd/linger/<account>` stays (still lingering, also after `systemd-logind` restarts) |
| F4 | The outgoing-mail block | a cron job runs in `/system.slice/cron.service` and is **not** blocked; a service in the site's slice is blocked only when its own cgroup is added (the helper's `egress-add`), not by being in the slice |

### 9.2 The files and how a task runs

| File | What |
|---|---|
| `/etc/celikpanel-cron/<site id>.crontab` | the site's tasks in crontab form, the one source (0640 root:root in a 0711 folder; CelikPanel's render header and a six-line `#|` intro) |
| `/etc/celikpanel-cron/<site id>.d/<n>.sh` | task n's command exactly as written (since 16 December 2026 a `%` is an ordinary character, not cron's start of standard input; an `<n>.in` an earlier version wrote is removed at the next render); 0640 root with the site's group, in a 0750 folder of that group |
| `/etc/celikpanel-cron/<site id>.d/env` | the crontab's `NAME=value` settings (an environment file systemd reads as root) |
| `/etc/systemd/system/celikcron-<site id>-<n>.service`, `.timer` | the units, under the D-031 rule |

The command and its input never stand in a unit's own settings: systemd tells every local
account a unit's settings (`systemctl show`), while a crontab is readable by its account
only. A task keeps its number while its text stays the same (its service names it with a
`# celikpanel-task:` line), so its last run stays its own.

**The service** (`Type=oneshot`, `KillMode=process`, `NoNewPrivileges=yes`):
`ConditionPathExists=` the site's slice file (below), `User=` and `Group=` the site's
account, `Slice=` the site's slice, `WorkingDirectory=` its home, `UMask=0002`,
`Environment=PATH=/usr/bin:/bin SHELL=/bin/sh`, then `EnvironmentFile=-/etc/environment`,
`-/etc/default/locale` and the site's own settings file (a later file wins) (no `StandardInput=`: since 16 December 2026 a `%` is an ordinary character of the command),
`ExecStart=<the crontab's SHELL> <n>.sh`, the SMTP block's helper lines (§3, through the
tasks' own copy of the helper, `/usr/lib/celikpanel-sandbox/sandbox-task-helper`, §9.4),
`RestrictAddressFamilies=AF_INET AF_INET6 AF_UNIX AF_NETLINK`, since R4c12
`SystemCallArchitectures=native` (as the site's programs and PHP), since R5a (render version 5)
`SystemCallFilter=~io_uring_setup io_uring_enter io_uring_register` with
`SystemCallErrorNumber=EPERM`, its only call filter (no io_uring, as for the site's programs and
PHP), the programs' log rate limit
(`LogRateLimitIntervalSec=30s`, `LogRateLimitBurst=1000`) and `LimitCORE=0`, and, where
systemd enforces it, `IPAddressDeny=` of link-local and metadata addresses. It does **not**
get the programs' file system sandbox (§1): a cron job never had one, and it would stop
tasks that write the site's files. PHP and the file system view join in R3. Its one
sandbox line is `InaccessiblePaths=-/run/celikpanel-ftp`, the additional logins' closed-in
folders (§2.2, lab fix round of 15 December 2026); the render version 3 writes every
existing task's unit again at the Agent's next start. Since R4b it hides the one list and
sees only its own processes and account (§2.3); since R4c that list names the sandbox
helper's folder too, so a task's mount table names no other site's folder (§1a); a task
still cannot list or read the other sites' folders, as before (§2.3).

**A task's temporary folders (R4b correction round).** The service has `PrivateTmp=yes`
(render version 4), as every other kind that runs a site's code: a task's `/tmp` and
`/var/tmp` are its own, empty at each run's start and removed when the run ends. What must
last from one run to the next belongs in the site's folder. A process the task leaves
running (below) keeps the run's view, in which those folders are removed after the run.
**Open:** `/dev/shm` stays the server's shared one for tasks (no private `/dev/shm`), so a
task can list the names of the shared-memory files other accounts' processes leave there,
and read those their modes allow.

**No extra rights inside a task (second fix round).** `NoNewPrivileges=yes` is set, as for
the site's programs. Measured on systemd 257 and 255: `RestrictAddressFamilies=` with `User=`
does **not** imply it (a set-group-id `crontab` gained its group inside a task without it). So
a program that needs extra rights does not work in a task: `sudo`, `su`, `crontab`, `at`,
`ping` with file capabilities, `dotlockfile`, and the server's own `sendmail` command - and
therefore PHP's `mail()` called from a command-line script, which hands the message to
`sendmail`. A task sends mail by SMTP on port 465 or 587 with a login: a mailbox's name and
password at this server, or its own account at an outside mail provider (§3). The move's
preview names every task that calls such a program in command position (the start of the
command, or after `;`, `&&`, `||`, `|`), by the program's name. A task cannot run a 32-bit
program either (R4c12, 17 December 2026): it stops at its first system call with "Bad system
call", as in the site's programs and PHP.

**What a task leaves running keeps running, inside the limits (fix round).** With
`KillMode=process`, systemd stops only the task's own shell when it ends; a process the task
started in the background (`nohup worker &`, `setsid ./queue &`) stays in the unit's cgroup,
so inside the site's slice (its memory, process and processor limits) and under the SMTP
block: the helper's `egress-remove` keeps the cgroup in the set while any process other than
itself is in it, and the guard re-adds such cgroups after a flush (§3). Both fail towards the
block: where the helper cannot tell where the task ran or read its cgroup's processes, the
cgroup stays in the set; where the guard cannot read a task cgroup's processes, it adds the
cgroup as if one ran there, and a running unit whose helper line cannot be read is added as if
its helper loaded the block (alpha.150). The next run still
starts. systemd logs "Unit process <pid> (<name>) remains running after unit stopped." when
the run ends, and "Found left-over process <pid> (<name>) in control group while starting
unit. Ignoring." when the next run starts; both are expected. `systemctl stop` of the task's
service does not end them; `systemctl kill <service>` does. Removing a task (or the site's
move back into cron) does not end them either, as cron did not: a process a task leaves
behind **keeps running inside the site's limits until the administrator ends it**
(`systemctl kill celikcron-<id>-<n>.service`, also after the task was removed). Measured:
after its unit file is removed, it stays in the unit's cgroup under the slice's limits and the
address rule, and the guard keeps it under the SMTP block by its cgroup's path (§3). A program
that should run all the time belongs in the site's Programs, which the customer can see,
restart and stop; a task is for work that ends.

**The site's limits file first (fix round).** No timer of a site is switched on unless the
site's slice file is in place and loaded by systemd: a new site's file is written with the
site, every Scheduled tasks request carries the site's limits and writes a missing file, and
the side doors step after each Panel start puts a missing file back from the limits the Panel
sends. A file that cannot be written is an answer with who acts, never a log line: a save
answers that the task waits for the site's limits (the task file is saved, its timers are
not written yet), the move is refused before anything changes, and a site whose running
timers find their file gone at the start has them held (stopped and remembered; they start
again at the first start that finds the file back) with a Problems now line.

**Held without the panel too (second fix round).** Every task service carries
`ConditionPathExists=/etc/systemd/system/celiksite_<id>.slice`. Measured on both systems,
with two reboots: while the file is missing, systemd **skips** each run (an information line
"skipped, unmet condition check", the unit not failed, `systemctl --failed` empty), also
after a reboot and with no panel at all; the Scheduled tasks screen shows such a run as
skipped, not failed. **They do not run while the limits file is missing; they run again at
their next time once it is back.** One measured gap: a slice file put back **without**
`systemctl daemon-reload` leaves the slice that systemd made without a file in place, so the
next runs have **no** limits until a reload or a reboot. CelikPanel's own way of putting the
file back (a save of the subscription's limits, the start-up step) writes it, reloads
systemd and pushes the limits to the running slice before the held timers start again. The
server owner who puts the file back by hand runs `systemctl daemon-reload` right after.

**The timer**: `OnCalendar=` translated from the line (`internal/sitecron`): every value
list as systemd's list, cron's OR of the two day fields (neither starts with `*`) as two
`OnCalendar=` lines, `7` and names for the weekday, month names, steps on ranges, and the
special strings; `@reboot` becomes `OnBootSec=1min`, **enabled but not started** (it runs
once after each start of the server, as cron runs `@reboot` lines when it starts);
`AccuracySec=1s`; `Persistent=false` (cron catches nothing up). A line the translation does
not know (`L`, `W`, `#`, `?`, a value out of range, a backwards range, a step of 0) is not
translated.

**A line is read exactly as cron 3.0pl1 reads it, or refused (fix round; Debian's `entry.c`,
`env.c` and `cron.h`).** Only an ASCII space or tab separates fields, in the task file and in
the screen's own check of a schedule: a no-break space or another Unicode blank is part of a
field, which is then refused as cron refuses it. The command keeps its trailing blanks. A
command of 999 bytes or more is refused (cron refuses it as too long); the screen refuses to
save one. A setting line follows `load_env`: `NAME=` is the empty value, `A="x` and `A="x"y`
are not settings (cron then fails them as jobs), quotes and trailing blanks come off as cron
takes them off, and a setting line of 1000 bytes or more is refused (cron would cut it
silently). A value systemd cannot read in an environment file (not valid UTF-8, U+FEFF, a
noncharacter, a quote mark, a backslash, a control character) is a line that cannot be
translated: it keeps a crontab in cron at the move, is never written into the settings file,
and a save of a task file holding one is refused. cron accepts a few forms the translation
refuses (numbers with more than two digits such as `007`, steps over 99, a backwards weekday
range such as `fri-sun`); those are shown with their reason. **A setting that is part of the
schedule for some crons is refused (alpha.150 fix round):** `CRON_TZ=`, `RANDOM_DELAY=` and
`START_HOURS_RANGE=` change when jobs run under cronie (and systemd-cron), while Debian's and
Ubuntu's cron 3.0pl1 keep them as plain settings (its program has no such name). A timer would
keep only the setting, so the schedule could change silently; which cron a server runs cannot be
told apart reliably, so such a line keeps the whole crontab in cron at the move (named, with
why) and a save of a task file holding one is refused, on every server. The server owner
deletes the line and gives the time in each task's own schedule. systemd-cron's own names that
change a job's timing (`PERSISTENT=`, `BATCH=`, `DELAY=`) are **not** refused (fix round 4, as
it is): the supported systems run their distribution's cron, for which they are plain settings,
so a host that runs systemd-cron instead keeps such a line as a setting only. **So are the names the Go
runtime reads (alpha.150 fix round):** `GODEBUG`, `GOGC`, `GOMAXPROCS`, `GOMEMLIMIT`,
`GOTRACEBACK` and `GORACE`. The site's settings file is also the environment of the task's
helper lines, which run as root (`ExecStartPre=+`); the helper is a static Go program that clears
its environment first thing, but its runtime reads these before that. Such a line is refused (it
keeps the crontab in cron at the move and is shown as not running), never written into the
settings file; a task that needs one sets it in its command (`GOGC=off ./job`).

**A cron job and a timer task: what differs.**

| | cron job | timer task |
|---|---|---|
| account, groups, home, working folder, `LANG`, shell | the same | the same |
| `SHELL`, umask | as cron sets them | made the same (above) |
| `PATH` when `/etc/environment` sets one | Debian: still `/usr/bin:/bin`; Ubuntu: the one in `/etc/environment` | the one in `/etc/environment` on both (it is read after `Environment=`; measured with `/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin`); the crontab's own `PATH=` wins over both |
| a variable set both in `/etc/environment` and in the crontab | the one in `/etc/environment` (PAM sets it last) | the crontab's (the site's own settings file comes last) |
| `export NAME=value` lines and names with a dot or a dash (`MY.NAME`, `MY-NAME`) in `/etc/environment` | `export` lines are taken; dot and dash names are ignored | all three are ignored (systemd logs "Ignoring invalid environment assignment"); the task still starts |
| `NAME = value` (blanks around `=`) and indented lines in `/etc/environment` | ignored; the indent is dropped | taken as `NAME=value`; an indented line keeps its leading blanks in the name |
| `$0` | `/bin/sh` | the task's file (`<n>.sh`) |
| extra environment | — | `USER`, `INVOCATION_ID`, `JOURNAL_STREAM`, `MEMORY_PRESSURE_*`, `SYSTEMD_EXEC_PID`, `TRIGGER_*` |
| login id (audit) | set by PAM | not set |
| standard input | an empty pipe, or the text after a `%` | `/dev/null` (both end at once); a `%` is an ordinary character of the command (16 December 2026) |
| output | not mailed (`MAILTO=""` since alpha.125) | kept in the journal with the run |
| open files hard limit (Ubuntu) | 1048576 | 524288 |
| still running when its time comes | a second copy starts | not started again; starts once more right after it ends |
| a process left running in the background | keeps running | keeps running, in the site's slice and under §3's rule; systemd logs it (above) |
| a set-user-id or set-group-id program (`sudo`, `crontab`, `ping` with file capabilities, `dotlockfile`, `at`, the server's `sendmail` and so PHP's `mail()` from a script) | gains its rights | runs without them (`NoNewPrivileges=yes`, set explicitly) and may fail; mail goes by SMTP with a login (a mailbox of this server, or an account at an outside mail provider) |
| a 32-bit program | runs (where the kernel runs 32-bit programs) | stops at its first system call with "Bad system call" (`SystemCallArchitectures=native`, R4c12) |
| a program that asks for io_uring | gets it | is told it is not permitted: Node.js goes on without it (measured), a program that requires io_uring does not run (R5a) |
| the site's limits file is missing | — | the run is skipped (not failed), also after a reboot and without the panel |
| the server owner's per-login limits (`/etc/security/limits.conf`, `pam_limits`) | apply (cron opens a PAM session) | do not apply (no PAM session); the site's slice limits do |
| many tasks due in the same second | all start in that second (cron has no random delay) | the same: no random delay is added |
| limits, outgoing mail | none; mail to every port | the site's slice; §3's rule |

**What people read.** The Scheduled tasks screen says, for a moved site, the two halves of
a long run in one sentence and the differences from cron a site may notice (what it starts in
the background keeps running, inside the limits; output kept, not mailed; no login session,
so the per-login limits do not apply; a set-user-id program runs without its rights; `$0`);
the move's preview names each task that calls a common set-user-id program and says how a
task can send mail (or that it cannot, §3); and for each task its last run (when, how long, exit status
and systemd's word for it, the last ten lines it wrote, from its own journal entries), when
it runs next, and a task whose timer the server owner turned off, whose timer CelikPanel
wrote but could not switch on yet (second fix round: its own state, never "turned off"; a
save is recorded as applied only once every new timer is on, and the next start or save
tries again), whose unit was changed on the server, that is not scheduled yet ("save it
again"), whose last run was skipped because the site's limits file was missing, or whose
line does not run (with why). After a restart of the server, a task that has not run since says "No run since the
server started" (systemd forgets the last run then; the journal keeps it). The customer sees
only their own site's tasks. A finished run's last lines are read from the journal once and
kept (a bounded cache); one reading of the list starts at most eight journal readers, and the
runs it has not read yet show their lines at the next reading.

### 9.3 An existing site's crontab moved by the panel itself, and the undo

The panel's worker (§8.4, D-048) moves each existing site's crontab into timers by itself,
before the site's programs, in the same press. A site that has no crontab is moved too: its
account then leaves cron (`crontab -e` is closed for it, §9.5) and its future tasks are timers.
Try again (next to a move that did not bring the site inside) and the move of a site put back on
purpose read a **preview** first
(what becomes what, the settings and paused tasks that come along, a task that calls a
set-user-id program, and a task that sends mail: after the move port 25 is refused to it and it
sends by SMTP on port 465 or 587, through this server's own submission service where the server
offers it to sites or through an outside mail provider, §3; other ports are not the mail rule's
business). A line that
cannot be translated, and a line not made in CelikPanel that the administrator has not kept
(S4 R1), keep the **whole** crontab in cron and are named; nothing is half-moved (the
worker then marks the site "left": its programs go in, its tasks stay in cron, and the card
names the lines with who acts, never a Problems now to-do). The move
holds the same locks as the programs' move (one move at a time; the site's lock without
waiting, so a site being deleted is not moved) and the lock of every change of the site's
tasks; it restarts nothing.

**A moved site whose account may still install jobs is not a state CelikPanel creates (fix
round).** Before anything changes, the move is refused, with who acts, when cron's access
files would still let the account (or a login sharing its uid) use `crontab` afterwards: the
server owner's own `/etc/cron.allow` names it (the owner removes the name, or deletes the
file so CelikPanel writes its own), CelikPanel's own file was deleted by the owner (the
administrator presses "Close it again" in Problems now), or accounts come from a directory
service (the owner keeps the account out with their own file). `/etc/cron.deny` naming the
account is enough. The preview says so too, and a new site whose account would stay allowed
keeps cron - checked again once CelikPanel's `cron.allow` was brought up to date, so a write
that failed keeps the new site in cron too (alpha.150 fix round).

**The record** (the move's one record, `site-slice-move.json` in the Agent's private folder:
version 3 with a `tasks` part; a programs' move writes version 2): the crontab's exact bytes
(as `crontab -l` printed them) and each step, written before the next step starts. From
`source_written` on, the task file holds the same crontab too.

| Step reached | What it means | At the Agent's start |
|---|---|---|
| planned | the crontab's bytes are recorded | nothing ("not tried"); a task file written before its record is removed |
| source_written | the task file holds the crontab | put back (below) |
| units_written | every timer and service written and checked by systemd, none started | put back |
| cron_closed | `/etc/cron.allow` leaves the account out (checked), and every `crontab` process of its uid started before that is ended (it passed crontab's check before and could still install a file); when those processes cannot be listed, the move fails here and is put back, nothing removed (second fix round); so does a process of the uid whose program cannot be read, or one that cannot be ended (alpha.150 fix round: never skipped), and the list is read once before anything changes, so a list that cannot be read refuses the move then. A process's program is known by its file (the file `/proc/<pid>/exe` leads to, compared with the `crontab` program's), not by the link's text, which the kernel cannot print for a program started from a folder deeper than a path can be long (fix round 4): such a program cannot keep the site's move refused. A process whose file cannot be read still refuses, worded by its own code: the administrator looks at the account's processes and ends the one the Agent's journal names. A `crontab` process is ended with SIGKILL and not waited for (as it is): the spool is read after it, at the next step, and a crontab it installed before it ended changes the move into a put-back | put back |
| crontab_emptied | the spool file, checked to hold the recorded crontab, is removed directly (root may; `crontab -u` is refused by now) and checked gone | the account's spool is read first (below); with no crontab: finished, the timers switched on ("moved"). If they cannot be, the record stays for Try again and is not put back there (that would take more calls than the start makes); the timers are switched off again in one call - always, also when the site's limits file looks missing (an enable sent before the Agent stopped can have switched some on) - so the site's tasks are known not to run until Try again |
| enabled | the timers enabled and started | the account's spool is read first (below); with no crontab: finished ("moved"). With a crontab (or a spool that cannot be read) the record is saved as `crontab_emptied` before the timers are switched off (alpha.150 fix round 4), so once the crontab is gone the next pass switches the timers on again as in the row above, never "moved" with them off |

**One run can be missed at the moment of the move, none runs twice** (alpha.150 fix round): the
timers start only after the crontab is gone, and a minute can begin in between (cron has no line
any more, the timer is not on yet), so a task due in that minute runs at its next time instead.

There is no moment in which the site's own code can put a crontab back: the account leaves
cron before its crontab goes. The crontab must still be the one recorded when it goes: a
change made meanwhile is never lost (the move is put back and says so). **Putting back**
switches the move's timers off, lets the account use cron again and writes the recorded
crontab back when it is gone, checks it with `crontab -l`, and only then removes the timers,
the files and the record. The crontab is written back only after the call that switches the
timers off has answered success: a batched `systemctl enable --now` that failed half-way can
have left some of them on, and a crontab beside them would run every task twice. When that is
not confirmed, or the crontab cannot be written back, the record, the task file and the units
stay (the timers the record names switched on again where the site's limits allow), so
nothing is lost and nothing runs twice. The put-back never switches the timers on again
beside a crontab it wrote but could not read back the same (alpha.150 fix round): the recorded
crontab in the spool counts as back; anything else there, or a spool that cannot be read,
keeps the timers off and the record (the tasks run from cron). **This holds for one pass** (a
known limit, fix round 4): a later pass of a record kept at `source_written`, `units_written` or
`cron_closed` (Try again, the Agent's start) takes any crontab it then finds as back and finishes
the put-back - the timers, their files, the task file and the record go, and the crontab stays as
it is, so the recorded crontab is then only in what that crontab holds. At `crontab_emptied` the
spool check below keeps the record instead. After the move, the move never
answers "moved" while a crontab exists for the account.

**One record, one line, Try again (alpha.150, on alpha.149's move record).** The tasks' move
and undo keep the same one record as the programs' move (§8.4). While it is kept:

- **Every new move and undo is refused** before anything changes (`kept_earlier`): a record
  of another site at once; a record of the same site is first settled within the press's own
  deadline, and the press goes on only if it then is. The Panel does not start the programs
  part of a press whose tasks part answered "unknown" or was refused before it began, and
  the panel's worker stops its run there until the record is settled (§8.4).
- **One line in Problems now** ("A move into a site's limits did not finish") opens the site.
  For a tasks record it says how the site's scheduled tasks run now, as the Agent recorded
  it: **not running** (the crontab emptied, the timers off) until the administrator presses
  Try again; running as timers inside the limits; or running from cron with switched-off
  timer files left. Only when the Agent could not tell does it say that they may not run.
- **The site's card** says the same, the step the record reached, **Try again**, and the
  server owner's way back into cron by hand should Try again not settle it (below).
- **Try again** settles the record: it finishes the step or puts the move back, within the
  press's deadline. The Agent's start tries too, within its bound (below).

**A crontab while the record is kept (alpha.150 fix round).** At `crontab_emptied` and
`enabled` the account's spool is read first, at the Agent's start and at Try again (a file
read, not a systemd call). A crontab there - the server owner put the tasks back by hand -
or a spool that cannot be read **never gets the timers switched on beside it**: they are
switched off in one call and the record stays; the card and Problems now say the tasks run
from cron (or, when the spool cannot be read, that it is not known). At Try again a crontab
that holds the recorded tasks - as `crontab -l` printed them before the move, or the task file
installed whole - finishes the put-back: the timers and their files and the task file go, and
cron lets the account in again. A crontab that holds anything else is left as it is and the
record stays (the comparison is exact, byte for byte, so it can only fail towards "kept"); the
server owner compares it with the task file and keeps one, and the card says how (fix round 4),
then the administrator presses Try again: **to keep the timers**, the owner removes that
crontab (`sudo rm /var/spool/cron/crontabs/<account>`, `/var/spool/cron/<account>` with cronie;
`crontab -r` is refused for the account) and Try again switches the timers on again (the
`crontab_emptied` row); **to keep cron with the recorded tasks**, the owner removes it the same
way and runs the way back by hand below, and Try again finishes the put-back. At the other steps
a record whose tasks run from cron is finished by Try again whatever the crontab holds (the
put-back's and the undo's own rows), and the card says only that.

**The way back into cron by hand** (the card gives it with the site's id and account, should
Try again not settle the record; run for real on systemd 257 with throw-away units, including
a crontab already there and a second run after a stop at every step, fix round 4; each step
only if the one before worked):

```sh
{ [ ! -e /etc/cron.allow.celikpanel-before ] || sudo mv /etc/cron.allow.celikpanel-before /etc/cron.allow; } && { sudo test ! -e /var/spool/cron/crontabs/<account> && sudo test ! -e /var/spool/cron/<account> || { echo 'Stopped, nothing changed: <account> has a crontab. Press Try again.' >&2; false; }; } && sudo systemctl disable --now $(systemctl list-unit-files --no-legend 'celikcron-<id>-*.timer' | awk '{print $1}') && sudo cp -p /etc/cron.allow /etc/cron.allow.celikpanel-before && echo <account> | sudo tee -a /etc/cron.allow >/dev/null && { sudo crontab -u <account> /etc/celikpanel-cron/<id>.crontab; ok=$?; sudo mv /etc/cron.allow.celikpanel-before /etc/cron.allow && [ $ok = 0 ]; }
```

In order: (1) a backup of `/etc/cron.allow` that an earlier, stopped run left is put back;
(2) **it stops, changing nothing, when the account has a crontab** - the spool is looked at
directly (`/var/spool/cron/crontabs/<account>` on Debian and Ubuntu, `/var/spool/cron/<account>`
with cronie), as `crontab -l` is refused for an account `/etc/cron.allow` leaves out, also for
root - so it never overwrites one; (3) the site's timers are switched off, listed by name
(`systemctl disable` takes no pattern: `'celikcron-<id>-*.timer'` is refused as a unit name;
with none listed this step fails and nothing else runs); (4) `/etc/cron.allow` is copied aside;
(5) the account is let in for the one `crontab` command (`crontab -u` is refused for an account
`/etc/cron.allow` leaves out, also for root); (6) the task file **as it is now** is installed as
the account's crontab, and the copy is put back byte for byte - also when the install failed -
so CelikPanel's file stays CelikPanel's and no other account is let in. A task switched off on
the server comes back as the task file has it (for the record of an undo too: the steps do not
read which timers were off). Then the administrator presses **Try again**: it finds the
crontab back, removes the timer files left and the record, and lets the account use cron
again, so sites can be moved again.

**Run again after a stop** (measured): stopped after (1) or (2) - nothing was changed, the
second run starts afresh (or stops again at (2) while a crontab is there); after (3) - the
timers are already off, the second run switches them off again and goes on to the end; after
(4) - (1) puts the unchanged copy back and the run goes on to the end; after (5) - (1) takes the
account out again and the run goes on to the end (the account is listed once, the file ends as
CelikPanel's); after the install but before the copy went back - (1) puts `/etc/cron.allow` back
and (2) stops because the crontab is there: the administrator presses Try again, which finds it
back. Every run that reaches its end leaves `/etc/cron.allow` byte for byte as it was and no
copy beside it. **Without `/etc/cron.allow`** (a host where `/etc/cron.deny` names the account)
the command stops at (4) after the timers are off, and again at each later run; the server
owner then removes the account's name from `/etc/cron.deny` and runs `sudo crontab -u <account>
/etc/celikpanel-cron/<id>.crontab`, and the administrator presses Try again. Pressed without a
crontab installed, Try again settles the record by its step instead (from `crontab_emptied` on:
the timers switched on again, the table above).

**The Agent's start is bounded.** A tasks record is settled at the Agent's start with at most
**four systemd calls** under one 15-second bound (the slice's reading, the timers on or off,
one reload), counted by a test on every step and failure; it never starts, stops or waits for
a task or a timer. A call that does not answer in time is left to systemd and counts as not
known; nothing further is sent. A record the start cannot settle stays for Try again. **A call
given up at the bound is not cancelled** (alpha.150 fix round, as it is): systemd keeps it and
may still carry it out after the record was written - an enable given up there can switch timers
on later, and could overtake the switch-off of a later Try again. This needs systemd to hang past
the bound; the record then says that it is not known how the tasks run, and a Try again once
systemd answers again reads the state anew. The same bound covers only systemd's calls: the
`crontab` command and the writes of `cron.allow` are not cut by it.

**The panel's update.** The tasks' move, its undo and "Rebuild the task file" (§9.4) take the
same claim as the programs' move: each is refused while the panel's update is queued or
running (`update_running`), while an update record cannot be read (`update_unreadable`) or
while another move runs (`another_move`), with the same words, and the update is refused
while one of them runs (§8.4).

**One press, one deadline.** A press moves the site's scheduled tasks first, then its
programs, within the move's 11 minutes: the programs part gets what the tasks part left of
them, never more. With less than a second left it is not started, and the press says that the
time ran out and names each program for the next press. **The tasks part itself is not cut by
that deadline** (alpha.150 fix round): its steps, its systemd calls and its checks of every
written unit (`systemd-analyze verify`, two per task) run to their end. One deadline holds for
what follows the tasks part. When the tasks part alone takes longer than the panel waits for
the press (12 minutes, which only a very large crontab on a slow systemd reaches), the press
answers that the result is not known while the Agent still finishes the tasks part and holds the
move's claim: the page says to read it again before pressing again, and a press meanwhile is
refused as another move running.

**The undo** ("Put the tasks back into cron", administrator): refused before anything
changes when the server owner's own `/etc/cron.allow` leaves the account out (or
`/etc/cron.deny` names it), when the task file was changed by hand (or is missing), or when
the account has a crontab again, and when the state of the site's timers cannot be read (it
would not be known which tasks the server owner switched off). **The undo does not start again
what the server owner switched off (alpha.150 fix round, D-022):** a task whose timer is not
enabled when the undo runs - switched off on the server (`systemctl disable --now`), not one
CelikPanel wrote and could not switch on yet - comes back into the crontab as CelikPanel's
paused line (`# DISABLED: <the line>`) under one fixed comment line, `# CelikPanel: the task
below stays paused, as its timer was switched off on the server.` (fix round 4: never written
twice above a line); the answer names those tasks and their timers, and the Scheduled tasks
screen resumes one. What counts is whether the timer is **enabled**: one that is enabled but
only stopped (`systemctl stop`) comes back as a live cron line (fix round 4, as it is); one
enabled only until the next start (`enable --runtime`) or masked counts as switched off and comes
back paused. The screen never shows that comment as a task's description (a description
above it stays the task's) and shows the task as paused; every save on the screen leaves the
comment out, so it goes once the task is resumed there. A task paused on the
screen is already such a line in the task file and comes back as it is. Otherwise the crontab is
the task file's, byte for byte. The undo is journaled step by step, and the crontab and the
timers are never both on and never both gone:

| Step reached | What it means | At the Agent's start |
|---|---|---|
| undo_planned | the crontab to write (the task file's bytes, the tasks switched off on the server paused) and the timers that are on are recorded | the recorded timers on again, cron closed again ("not tried") |
| timers_disabled | those timers are switched off (a running task is not stopped) | the same |
| cron_opened | CelikPanel's `cron.allow` lets the account in again | finished when the spool holds the recorded crontab ("undone"); otherwise rolled back as above |
| crontab_written | the crontab is written and checked: `crontab -l` gives back exactly the bytes `crontab -l` gave before the move | finished: the timers and files removed ("undone") |

A crontab the site's own code made in the moment cron was open is never removed: the
rollback leaves it, and it is reported as running outside the limits (§9.4). When the
crontab the undo wrote cannot be confirmed, only a spool file that holds exactly what the
undo wrote is taken away again; any other file is left as it is and named in the answer
(second fix round). When the timers cannot be switched on again in a rollback, or the timer
files cannot be removed after the crontab is back, the record stays as above, and the card
and Problems now say how the tasks run (not running, or from cron).

### 9.4 The server owner and the task files (D-022)

- **On the screen.** The administrator changes a moved site's tasks on its Scheduled tasks
  screen; CelikPanel writes the task file and renders only the timers that changed.
- **By hand, in the task file.** CelikPanel keeps the owner's file and applies it: its
  timers follow it at the next save on the screen and after each start of the panel
  (the side doors step re-renders a site whose task file changed since its timers were
  made). CelikPanel's own later changes wait beside it as `<file>.celikpanel-pending`, and
  the screen says so. To give the file back, the owner moves the pending file over it.
- **A task file that goes missing (fix round).** While timers of the site remain, a missing
  task file is a state to report, never one to rebuild from a single line: a change on the
  screen is refused with why (it would remove every other task). The administrator gets one
  action on the screen, "Rebuild the task file", which shows first what the file will hold -
  the copy of what CelikPanel last made the timers from, kept in the Agent's private folder -
  and then writes it. **While the account has a crontab** (an undo by hand half done, or a
  put-back that left a unit file the owner changed), the tasks run from that crontab: the
  rebuild and its preview are refused (it would run every task twice), and the screen says
  that the tasks run from the crontab again and names the timer files left behind, which the
  server owner removes (`sudo systemctl disable --now $(systemctl list-unit-files --no-legend
  'celikcron-<id>-*.timer' | awk '{print $1}') && sudo rm -f <the files named> && sudo
  systemctl daemon-reload`; the screen's answer names the files). The rebuild writes units
  and reloads systemd, so it is refused while the panel's update runs or a move runs, and the
  update while it runs (§9.3); it and its preview are also refused while a move record of the
  site is kept, whose Try again settles the site's tasks first (alpha.150 fix round). A move
  record that cannot be read refuses the rebuild of every site, and the words say a move on
  this server did not finish, not that it is this site's (fix round 4).
- **Natively, in the units.** A changed `celikcron-*` unit is kept (D-031) and the screen
  names it. A timer the owner stopped or disabled (`systemctl disable --now`) stays so: a
  changed task restarts its timer only when it runs, and the undo puts a disabled one's task back
  into cron paused (§9.3).
- **A crontab again.** A crontab that exists for a moved account is read straight from the
  spool (`/var/spool/cron/crontabs/<account>` on Debian and Ubuntu, `/var/spool/cron/<account>`
  with cronie on Arch) at each start and on each read of the screen and the card, and its
  lines are named as running outside the limits (administrator only). It is called the
  server owner's only when the account could not have installed it itself: CelikPanel's own
  `cron.allow`, unchanged, has kept the account out since the move checked it had no crontab,
  and the file was written after that. Otherwise the words say the site's own code can have
  made it, and why (cron let the account in). The undo is refused while it exists.
- **Without CelikPanel.** The timers, services and files are native: they keep running with
  the panel stopped, removed or unlicensed. Once the panel is gone, editing
  `/etc/celikpanel-cron/<id>.crontab` changes **no** timer (only the panel turns that file
  into units); the owner changes a task in its files instead: the time in
  `/etc/systemd/system/celikcron-<id>-<n>.timer`, the command in
  `/etc/celikpanel-cron/<id>.d/<n>.sh`, then `systemctl daemon-reload` (a new task is a new
  timer and service pair, enabled with `systemctl enable --now <timer>`). Every task's run
  calls `/usr/lib/celikpanel-sandbox/sandbox-task-helper` first (the SMTP block, §3), so
  removing CelikPanel's files stops the tasks too: the owner who removes them puts the site
  back into cron first. To put a site back into cron by hand, **timers off first, then the
  crontab** (never both on), each step only if the one before worked, and nothing at all when
  the account already has a crontab (fix round 4: it would be overwritten):
  `sudo test ! -e /var/spool/cron/crontabs/<account> && sudo test ! -e /var/spool/cron/<account>
  && sudo systemctl disable --now $(systemctl list-unit-files --no-legend
  'celikcron-<id>-*.timer' | awk '{print $1}') && echo <account> | sudo tee -a /etc/cron.allow
  >/dev/null && sudo crontab -u <account> /etc/celikpanel-cron/<id>.crontab` (`/etc/cron.allow`
  must let the account in for `crontab -u` to work, also for root, and keeps it in afterwards,
  as the panel no longer closes cron; the first six `#|` lines and the header line are
  CelikPanel's comments; without `/etc/cron.allow` the owner removes the account from
  `/etc/cron.deny` instead), then remove the units, the folder and the task file, and
  `systemctl daemon-reload`.
- **What stays after the panel is removed.** The timers of moved sites, held ones included
  (they stay held while the site's limits file is missing, §9.2); the SMTP block with its
  submission exception as last decided (§3); `/etc/cron.allow`, which keeps moved accounts
  out and any account created later as well until the owner adds it or deletes the file;
  the lingering rule; and the masks of the site accounts' service managers (§9.5).
- **Going back to alpha.149 (version transition).** The schema does not change (layout 81).
  - **An update that fails returns by itself before this release's Agent has started** (§8.8):
    the update installs no task unit, task file, `/etc/cron.allow`, lingering rule, mask,
    task helper or record of this section (the Agent writes each of them later), so the return
    finds none of them.
  - **A completed update is not taken back** (§8.8): the panel offers no way back, the
    release's `rollback.sh` refuses a completed update, and the recovery tool only finishes an
    interrupted one. What follows is what alpha.149 would do if it were nevertheless brought
    back onto a server where this release moved sites' tasks.
  - **The tasks keep running as timers, inside the sites' limits.** alpha.149 knows no
    `celikcron-*` unit, `/etc/celikpanel-cron` file or tasks record, and neither removes nor
    changes them. A task's service in its own site's slice counts for alpha.149 as naming that
    slice, so the slice file and its limits stay. The task units call their own helper,
    `/usr/lib/celikpanel-sandbox/sandbox-task-helper`, which alpha.149 neither manages nor
    removes, so they start under the SMTP block.
  - **The SMTP block and its guard.** At its first program write alpha.149 writes its own SMTP
    block file and guard back: the submission exception goes (tasks cannot send mail through
    this server), and its guard, which still re-adds tasks and what they left running after an
    `nft flush ruleset`, skips a task cgroup whose processes it cannot read.
  - **Scheduled tasks screen.** `/etc/cron.allow` (CelikPanel's file, which alpha.149 neither
    writes nor removes) keeps moved accounts out, and any account created later: alpha.149's
    screen says that the crontab could not be read because `/etc/cron.allow` does not list the
    account, does not show the timers, and cannot add a task for those accounts. Editing
    `/etc/celikpanel-cron/<id>.crontab` changes no timer any more.
  - **The lingering rule** (`/etc/polkit-1/rules.d/49-celikpanel-linger.rules`) and **the masks
    of the site accounts' service managers** stay; alpha.149 does not know them.
  - **The undo's comment above a task it put back paused** (§9.3) is an ordinary comment for
    alpha.149: its Scheduled tasks screen shows it, in English, as that paused task's description
    (a description written above it is no longer shown), and keeps it when the task is resumed
    there. The task itself stays paused and resumes as before; the server owner deletes the
    comment line by hand.
  - **A tasks record kept at that moment** is read by alpha.149's start as a move without
    programs: it counts it as settled and deletes it. The crontab is not lost - from
    `source_written` on the task file holds it, and before that the spool still did - but
    nothing says any more that the site's move was not finished; a move stopped after the
    crontab was emptied leaves that site's tasks not running.
  - **By hand, per moved site** (as root; `<id>` is the site's id, `<account>` its account):
    timers off first, then the crontab, never both on, each step only if the one before
    worked, and nothing at all when the account already has a crontab: `sudo test ! -e
    /var/spool/cron/crontabs/<account> && sudo test ! -e /var/spool/cron/<account> && sudo
    systemctl disable --now $(systemctl list-unit-files --no-legend 'celikcron-<id>-*.timer' |
    awk '{print $1}') && echo <account> | sudo tee -a /etc/cron.allow >/dev/null && sudo crontab
    -u <account> /etc/celikpanel-cron/<id>.crontab` (its first
    header line and six `#|` lines are CelikPanel's comments; without `/etc/cron.allow`, the
    owner removes the account from `/etc/cron.deny` instead). The recommended order is still to put every site's
    tasks back into cron on this release first ("Put the tasks back into cron" on each site's
    Overview).

### 9.5 The last doors for a site's own jobs

**`/etc/cron.allow`** keeps moved sites' accounts from installing their own crontab. It is
written by R1's `at.allow` rules (`cmd/agent/side_doors_cron.go`): only when absent and only
once a site is moved; root first, then every account that may use crontab today (not named
in `/etc/cron.deny`), minus the moved sites' accounts, CelikPanel's tool accounts and every
login that shares a site's id (crontab decides by the first passwd name of the caller's
uid). A site not yet moved stays allowed, and R1's marking of lines not made in CelikPanel
keeps working for it. CelikPanel's file is brought up to date at each start and after each
move or undo while it is as CelikPanel wrote it; the owner's file is kept byte for byte, and
a moved account it names is a Problems now line; the owner's deletion of CelikPanel's file
stands (Problems now, with "Close it again"); accounts from a directory service: nothing is
written, and it is said. A crontab an account already has keeps running after the file
leaves it out (F1): the move empties it itself. An account the owner creates later may use
`crontab` from the next Panel start (CelikPanel's file is brought up to date then, as
`at.allow` is); until then, or without the panel, the owner adds its name to the file or
deletes the file - its header says so.

**Lingering** is closed where polkitd is installed: `/etc/polkit-1/rules.d/49-celikpanel-linger.rules`
answers "an administrator's password" to `org.freedesktop.login1.set-self-linger` unless
the caller is in an administrator group the system has (of `sudo`, `admin` and `wheel`:
`sudo` on Debian 13 and Ubuntu 24.04), under CelikPanel's render header with its own words
on what it does and how to undo it (delete the file; polkit reads the change at once). Only
those three group names count, as `/etc/group` names them: an owner whose administrators
come from another group (an LDAP or SSSD group, for example) runs `sudo loginctl
enable-linger <name>` for them, or adds that group to the rule (the file is then the
owner's, and CelikPanel keeps it); the rule's header says so. The
owner's change is kept; the owner's deletion stands (Problems now, "Close it again").
Without polkitd, systemd-logind already lets only root switch lingering on (F3). On Ubuntu
22.04 (polkit 0.105) the rules file is not read: the step reports lingering as not closed.
**Accounts that already linger keep lingering**: Problems now names them with the command
that ends it (`loginctl disable-linger <account>`); nothing is removed by itself.

**A site account's own service manager at an SFTP login is closed (second fix round).**
Measured on Debian 13 and Ubuntu 24.04: an SFTP login of a site account goes through sshd
with `UsePAM yes` and `pam_systemd`, which starts `user@<uid>.service` in `user.slice`,
outside the site's slice and the SMTP block; the site's own code could then run units of its
own there (planted under `~/.config/systemd/user`, or `systemd-run --user` while a session is
open) for as long as a session stays open. With `user@<uid>.service` masked, the SFTP login
still works, `/run/user/<uid>` is still made, and no manager starts. So every site account's
uid gets a mask, `/etc/systemd/system/user@<uid>.service` linked to `/dev/null`: CelikPanel's
own link, recorded like the other files of this section, written when a site is created and by
the step after each Panel start for existing sites (followed by `systemctl daemon-reload`),
and removed when the uid no longer belongs to a site account (its site was deleted). A
session that is open when the mask is written keeps its manager until it ends. Never for root or for a uid an
administrator account shares (a member of `sudo`, `admin` or `wheel`). A file or link of that
name that is not CelikPanel's is the server owner's: kept, and named in Problems now with the
command that closes it; the owner's removal of CelikPanel's link stands and is named the same
way; a mask that could not be written is named too. FTP as the panel configures it starts no
manager (measured). **After the panel is removed the masks stay**; the owner removes one with
`systemctl unmask user@<uid>.service`.

**What a site account can still keep running after this step**: nothing new of its own
once its site is moved and polkitd (or none) is as above — no crontab, no `at` job (R1), no
lingering user manager, no user manager at an SFTP login. Its PHP (until R3) and its
programs run where CelikPanel starts them; a user manager that already lingered keeps running
until the owner ends it, and a process a finished task left behind keeps running inside the
site's limits until the administrator ends it (§9.2).

### 9.6 A site account's sign-in sessions within the site's limits (17 December 2026)

**What was open.** An SSH or SFTP sign-in of a site account goes through sshd with `UsePAM yes`
and `pam_systemd`: its processes (the shell, every command and uploaded program it starts, the
SFTP server) live in `user-<uid>.slice/session-<n>.scope` below `user.slice`, not in the site's
slice. Until this change an account given the SSH right therefore ran uploaded programs outside
the site's limits (the only bound was the distribution's `TasksMax=33%` of the server's process
limit for every account's sessions).

**What holds now.** For every site account whose site has limits (the Agent receives the site's
limits, on a server that can hold them: the same condition under which its slice file is
written), systemd's own unit for that account's sessions, `user-<uid>.slice`, carries the same
three limits as the site's slice, by a drop-in of CelikPanel's own,
`/etc/systemd/system/user-<uid>.slice.d/40-celikpanel-site-limits.conf`:

```
[Slice]
MemoryMax=<the site's memory>M
MemorySwapMax=0
TasksMax=<the site's processes and threads>
CPUQuota=<the site's processor share>%
```

Everything the account runs in its SSH and SFTP sessions together is bounded by the site's
numbers: at the memory limit the kernel stops one of its processes, at the process limit no new
process or thread starts, and the processor limit slows it down. **It is a budget of its own
beside the site's slice**: what the sessions use and what the site's programs use are not added
together, and each may use up to the site's numbers. Nothing is moved: the Agent moves no
process, no command is forced on a sign-in, PAM is not changed. It is the native unit with native
settings, so it keeps working with the panel stopped or removed (D-022), and
`systemctl cat user-<uid>.slice` shows it. The file's header says what it is, that CelikPanel
wrote it and the one command that removes it; it names the uid and the site's number, never the
account or the domain (every local account can read it).

- **When it is written.** At a site's creation (from the request's limits); after each Panel
  start, by the side doors step, for every site whose limits the Panel sends, so a server updated
  from alpha.170 gets it with no action of the owner and no reinstall; and again whenever the
  limits change (the same call that writes the slice files; a site without a slice file yet gets
  the drop-in too). An account without the SSH right gets it as well: its SFTP sessions land in
  the same unit, and the right can be given later.
- **When it goes.** When the uid no longer belongs to a site account (or an administrator account
  comes to share it): at the site's deletion, and at every later pass. The panel has no way to lift a site's limits (every key of a site falls
  back to the server's default or the code's, within its range), so there is no other removal.
- **The additional FTP/SFTP logins** ([FTP-LOGINS.md](FTP-LOGINS.md)) have the site's uid: their
  SFTP sessions land in the same unit and share this budget, with no file of their own. Their FTP
  sessions stay in vsftpd's own unit, outside this budget; they run no program of the customer's.
- **The owner's rights (D-031)**, as for the slice file and the service manager's mask: another
  file in that folder is the owner's and untouched (one whose name sorts later wins over
  CelikPanel's, since systemd reads the drop-ins by name); CelikPanel's file changed by the owner
  is kept and said, and CelikPanel's text waits beside it as `.celikpanel-pending`, which systemd
  does not load; the owner's removal of it stands and is said; a uid an administrator account
  shares (a member of `sudo`, `admin` or `wheel`) or root never gets one. Each file is recorded in
  the sandbox record like the other files of §9.5 (kind `site_session_limits`). The owner's own
  `systemctl set-property user-<uid>.slice ...` on that unit wins over CelikPanel's file for the
  keys it sets (its `50-<Key>.conf` files sort after `40-celikpanel-site-limits.conf`), and the
  step says so when it reads a running unit back (the open-session item below): it names the
  account and says that another drop-in decides.
- **A server that cannot hold a site's limits** (no unified cgroup hierarchy, or one without its
  memory, pids or cpu controller) gets no drop-in: the site limits' own notice covers it, and
  nothing new is promised.
- **A session that is open while the numbers change gets them without being cut.** On systemd 257
  a reload does not apply a changed drop-in to a loaded unit (measured, below), as for a site's
  slice (§8.2): the step then applies systemd's effective values to the running unit with
  `systemctl set-property --runtime`, removes the runtime files that call made, and reads back
  what systemd applies. A unit that differs from the file's numbers (another drop-in decides, or
  the kernel did not take them) is said in the journal and in the step's answer
  (`session_limits`); the status of a site's limits has no place for the sessions, and there is
  no new screen. A unit that is not loaded takes the file at the account's next sign-in.
- **Removing it by hand:** `rm /etc/systemd/system/user-<uid>.slice.d/40-celikpanel-site-limits.conf && systemctl daemon-reload`.
  On systemd 257 a session already open keeps the numbers until the account signs in again or
  its sessions end. After the panel is removed the drop-ins stay.

**What is still different for a session.** A session is not one of the site's units: it is
closed into the account's own root ([FILE-ACCESS-VIEW.md](FILE-ACCESS-VIEW.md)), not into the
units' narrow view (§2.3: the one hidden-paths list, the account's filtered `/etc/passwd` and
`/etc/group`, its own processes only), and the units' system-call rules (§1: the
`SystemCallFilter=` set, no io_uring) do not apply to it.

**Measured on 17 December 2026** (WSL guest, Debian 13, systemd 257.13, kernel 6.18; a
throw-away account signing in to an sshd of its own on 127.0.0.1 with `UsePAM yes`; the drop-in
at 200 MB, 40 processes and 20 %; `user@<uid>.service` masked as §9.5 leaves it):

| Check | Seen |
|---|---|
| Sign-in | the session in `0::/user.slice/user-5002.slice/session-c3.scope`; systemd `MemoryMax=209715200`, `TasksMax=40`, `CPUQuotaPerSecUSec=200ms`; the kernel `memory.max` 209715200, `pids.max` 40, `cpu.max` `20000 100000` |
| 400 MB allocated in the session | killed, exit 137; the kernel: `oom-kill:constraint=CONSTRAINT_MEMCG,...,oom_memcg=/user.slice/user-5002.slice,...` and `Memory cgroup out of memory: Killed process ... (python3)`; the guest went on |
| A fork loop | `fork refused after 36 children: Resource temporarily unavailable` (40 with the session's own processes) |
| Two busy loops for 6 s | 1218 ms of processor (20 %), `nr_throttled 78` of 81 periods |
| SFTP | `pwd` and `ls` worked |
| A sign-in while the unit is at its process limit | the key is accepted, then sshd logs `fatal: fork of unprivileged child failed` and the client says `Connection reset by peer`; SFTP the same |
| Numbers changed (300 MB, 60, 30 %) while a session is open | systemd showed them at once; the kernel kept 200 MB, 40 and 20 % after `daemon-reload`; after `systemctl set-property --runtime` it held 300 MB, 60 and 30 %, and kept them after the runtime files were removed and systemd reloaded; the session stayed open |
| The drop-in removed and reloaded | systemd `MemoryMax=infinity`, `TasksMax=41413` (the distribution's 33 %); the kernel kept the earlier numbers until the push or the next sign-in |
| With the mask | `LoadState=masked`, no manager; `systemd-run --user`: `Failed to connect to user scope bus via local transport: No such file or directory`; `loginctl enable-linger`: `Could not enable linger: Access denied` (no polkitd); `at`: `You do not have permission to use at.`; `crontab -l`: `You (r6sacct) are not allowed to use this program (crontab)` (with `/etc/at.allow` and `/etc/cron.allow` not naming the account) |
| Other ways out, from inside the session | `systemd-run --scope`: `Failed to start transient scope unit: Access denied`; `busctl` calls to logind (`SetUserLinger`) and to systemd (`StartTransientUnit`): `Call failed: Access denied` (no polkitd) |
| `nohup setsid` with a double fork, then the session ended | the survivor stayed in `0::/user.slice/user-5002.slice/session-c16.scope` (the closing session), still under the unit's limits |

Not measured: Ubuntu 24.04 (its systemd 255 applies a changed slice file at a reload, §8.1, so
the push should change nothing there), Ubuntu 26.04 (its newer systemd's reload of a loaded unit
was not measured) and Arch; the ways out above with polkitd installed (§9.5's rule closes
lingering there; the others ask for an administrator's password by polkit's defaults); a real site
account through the panel (the real-system check
before the beta).

## 10. A site's own PHP service

*2 December 2026, corrected after two independent reviews (3 December 2026) · Tested as
components only, not yet proven on a real system: no PHP-FPM, nginx or unit was started for it
(php-fpm is not installed in the test guest). The check on Debian 13 and Ubuntu 24.04 has not
been made yet.*

**Which sites.** A PHP site created from this release on (a domain added with the PHP type,
a site an import creates, a site whose type is changed to PHP) runs its PHP in a service of its
own instead of the distribution's shared `php<ver>-fpm` pool. Existing sites stay in the shared
pool; this release does not move them. A host that cannot hold a site's limits (no unified
cgroup hierarchy with the memory, pids and cpu controllers) keeps giving new sites the shared
pool, and the Agent's log says why. The site's record (`sites.php_fpm_socket`) is the one
source of its form: its own socket means its own service.

**Its files** (native; the owner can run them without the panel):

- unit `/etc/systemd/system/celikphp-<id>.service` (`0644`), D-031 sealed header;
  `ExecStart=/usr/sbin/php-fpm<ver> -F -O -y /etc/celikpanel-php/<id>.conf`;
- configuration `/etc/celikpanel-php/<id>.conf`, created `root:<site group> 0640`, a
  `[global]` and one `[site<id>]` pool only, in the folder `/etc/celikpanel-php`, which the
  writer makes (or repairs) `root:root 0711` explicitly before it writes: the Agent's
  `UMask=0027` would make it `0750`, which no site account can pass; nobody lists it; a folder
  there that is not a real folder or not root's is refused with its reason;
- socket: the master binds `/run/celikphp/<id>/fpm/php.sock` (`listen =`), `0660`, with an ACL
  for the web server's account only, in the one folder the site's account is given, `fpm`
  (mode `0711`). The unit's root step before the start (`ExecStartPre=+… php-socket-prepare`,
  below) makes that folder and the ones above it (root's); the unit asks systemd for no runtime
  folder and names `/run/celikphp/<id>` as its one writable path
  (`ReadWritePaths=-/run/celikphp/<id>`). The unit's root step after the start
  (`ExecStartPost=+… php-socket-lock`, below) gives `fpm` to `root:root 0711`, checks it and only
  then publishes the socket as `/run/celikphp/<id>/php.sock` in root's folder: that is the path
  nginx, the panel's record and every root reader use, unchanged since alpha.155.
  `ExecStopPost=+… php-socket-unpublish` takes it away at every stop;
- what the unit calls at a start lives in two names no earlier release writes, replaces or
  removes: the helper `/usr/lib/celikpanel-sandbox/sandbox-site-helper` (the bind, the SMTP
  block's `egress-add`/`egress-remove`, the socket steps) and the bind template
  `/etc/systemd/system/celikpanel-sitebind@.service`. They are used by `celikphp-*` and
  `celiktool-*` only; every other unit keeps `sandbox-helper` and `celikpanel-sandbox@`. The
  Agent brings every helper copy that is on the server up to its own build once at its start
  (since 3 December 2026; before, only at the next sandbox change, so after an update every
  unit's start ran the earlier build's helper until then): an equal copy is not written again,
  CelikPanel's earlier copy is replaced, a file the owner put there is kept, and a copy that is
  not there is left to the next sandbox change.

It runs as the site's account, in the site's slice `celiksite_<id>.slice` (its memory, tasks
and processor share count in the site's limits; the unit has no limits of its own), under the
site sandbox of §1 with five differences for PHP: `UMask=0022` (uploads stay readable for the
web server), no `PrivatePIDs=`, no `RestrictSUIDSGID=` (its applications make folders in the
site's set-group-ID document folders; why, and what still holds: §1, "Account"), the whole site
home bound into the empty hosting tree, and the
system bus `/run/dbus` hidden besides §1's paths (through it every local account reads every
unit's properties; nothing PHP-FPM, a site's code or a step needs goes through it: account
lookups read `/etc/passwd` or systemd's userdb, name lookups `/etc/resolv.conf` or resolved's
own socket, readiness the notify socket, mail the sendmail program; the other kinds keep the
bus in this round). Only a `celikphp-*` unit and a site's tool step `celiktool-*` (§10.1) may
bind a whole home; the helper refuses every other unit. `SocketBindDeny=any` (where the kernel
enforces it): its PHP listens on no port. It is in the SMTP block's list (§3).

**The socket's folders, before the master starts.** The unit asks systemd for no runtime folder
(measured on Debian 13 and Ubuntu 24.04: with `RuntimeDirectory=` systemd mounts that folder
separately in each step's view, so the publication below is refused as "invalid cross-device
link"; and a reload gives `fpm` back to the account and removes the socket's ACL, so the web
server is refused until the next start). The unit names `/run/celikphp/<id>` as its one
writable path, one mount (`ReadWritePaths=-/run/celikphp/<id>`; the `-` lets the start go on while the folder is not
there yet, since systemd builds the service's view before the step below makes it). Its root
step `ExecStartPre=+… php-socket-prepare --site=<id>`, by descriptors and without following a
link: makes `/run/celikphp` and `/run/celikphp/<id>` `root:root 0755` when they are missing
(either must be a folder, root's and writable by nobody else; anything else is refused and
nothing in it is touched); removes a published `php.sock` left there; makes `fpm`, or takes an
`fpm` that is there (a folder, not a link, of root or of the unit's account) and empties it:
the socket an earlier start left and whatever the site's programs put there while the folder
was theirs (files and links are removed, never followed; each folder inside it only up to 4
levels deep and 256 entries over all its levels, else the step refuses, names that folder, and the server's
administrator removes it on the server before the next start); then gives `fpm` to the unit's
account and its group, `0711`. It reads the account from the unit (`User=`) and needs no running
process; it touches no other site's folder. Its refusals and failures fail the start with the
same exit statuses (`3` for a refusal, `1` otherwise) and the same kind of lines in the
service's journal as the step after the start (below); Apply reports such a start as not
started, and the journal says why. After a
reboot `/run` is empty: this step makes everything again, and the service starts with the
system without the panel. It runs after the SMTP block's `egress-add` step; the two touch
different things (the block's table, the socket folder), neither reads what the other made,
and a failure of either fails the start and runs both stop steps, so their order changes
nothing.

**The socket's root step, and why nginx never uses a folder the account owned.** Between the
master's bind and any root step, the site's code owns the listening folder `fpm`: it can rename
`php.sock` away and put a link to another pool's socket in its place, and put the real one back
before a check (found in review, 3 December 2026). So nginx, the panel's record and every root
reader never use that folder: they use `/run/celikphp/<id>/php.sock`, a name in root's folder
that only the step makes. The step after the start, by descriptors and without following a
link: opens `/run/celikphp` and `<id>`, which must be root's and writable by nobody else
(the step before the start makes them so; whatever made them, anything else is refused and
nothing in them is touched); removes a published `php.sock` left there, whatever it is (only
root can have put it there), so a refused start leaves no path for nginx at all; opens `fpm`
(the account's, or already root's `0711`) and gives it to `root:root 0711` first (so the
account cannot change what is there between the check and the publication; `fpm` then stays
root's `0711` until the next start's step before the start gives it to the account again: a
reload runs no step and changes no owner, and the socket keeps its ACL; what the boundary rests
on is the published name in root's folder, the very socket checked here, which the account can
neither rename nor replace); checks that exactly one entry is there, `php.sock`, a socket (not a
link) of the unit's account, connects to it as root through the locked folder's descriptor and
reads the listener's credentials from the kernel (the unit's main process as the unit's account;
nothing is sent); then publishes it: a hard link of that same socket as `<id>/php.sock`
(`linkat`, no link followed), read back to be the same device and inode. Anything else fails the
step with its reason in the service's journal (the site's PHP answers with an error, no other
site's PHP is reached; who acts: the server's administrator, with Apply beside the site's PHP
version, which clears the failed state and starts the service again, or on the server
`systemctl reset-failed celikphp-<id>` and then `systemctl restart celikphp-<id>`, since a plain
restart is refused once the start limit is reached; the socket is checked again before it is
published, and the panel's line goes away at its next reading; the line names the site's own
code only when what was refused is an entry of the account's own folder `fpm`, and otherwise
says that only root changes the folder it names), so the start fails and nothing is published.
A refusal exits with status `3` of its own; a step that could not check exits `1`, and so does
one that finds a folder on the way missing: only a link or something that is not a folder in a
folder's place is a refusal (3 December 2026). After a failed start or restart, Apply reads the step's result from the unit
(`systemctl show <unit> --property=ExecStartPost`, `code=exited ; status=3`) and answers that the
step refused (`php_service_socket_unsafe`: the Panel's "refused", with the step's reason for
the administrator and, for the customer, that pressing again does not help until the
administrator has dealt with it), not "not started". `ExecStopPost=+… php-socket-unpublish` removes the
published name at every stop, restart and refused start (absent is fine; it always exits 0 and
says what it did), so nginx then gets "no such file" (`502`), never another socket; then it
removes, by descriptor and following no link, `fpm/php.sock` (whatever it is) and `fpm` itself
when it is empty; anything else in `fpm` is left for the next start's step before the start
(its line says so). A stopped service, also a stopped and disabled one, so leaves root's `<id>`
(`root:root 0755`, empty unless `fpm` held other entries): that is expected, not a fault; the
site's deletion removes it, and so does a failed creation. Before publication (a start in
progress) and after a refused step a visitor gets nginx's `502`. Every root reader
checks the published path before it connects (the Agent's FPM ping, the minute read): its
folder root's and writable by nobody else, the entry a socket of the site's uid; only root can
change an entry there, so it stays what was checked. A refused check is its own cause, never
"not answering". A reload (`USR2`) re-executes the master, which keeps its listening socket:
nothing is bound again and the published name stays the same socket (the code cannot run a
reload; the lab proves it, and that after a reload `fpm` is still root's `0711`, the socket
keeps its ACL and nginx still reaches the site's PHP).

**What protects it, and its life.**

- *Reboot and the shared service's start:* `[Install] WantedBy=multi-user.target
  php<ver>-fpm.service`. It starts with the system, and a start of the version's shared
  service (an owner's stop and start, a package step that does that) starts it too, natively.
  `systemctl disable celikphp-<id>` (an owner's choice, the security emergency) removes both
  links. The unit's header says in one line what starts and stops it.
- *`PartOf=php<ver>-fpm.service`* (never `Requires=` or `BindsTo=`): a stop or restart of the
  shared service, by the owner or by a package upgrade, is carried to the sites' own services of
  that version that run. A stopped and disabled one is never started by the shared service.
- *Its start limit* (3 December 2026): ten starts in ten minutes
  (`StartLimitIntervalSec=600`, `StartLimitBurst=10` in `[Unit]`; every other kind keeps five
  in five minutes). Each restart of the version's shared service counts as a start of every
  site's own service of that version that runs, so five in five minutes could have stopped all
  of a version's sites after five restarts of the shared service. A service whose own start
  keeps failing is still stopped by it (one refused at once, after about half a minute). Before
  each of CelikPanel's own restarts the failed state and start count are cleared first
  (`systemctl reset-failed`; the limit itself stays): Apply, a version switch, the restart of
  one whose reload a server change found refused, and the panel's restart of the shared service
  (for every site's own service of that version). Restarts CelikPanel does not make (the
  owner's, a package upgrade's) and the restart of the one unversioned PHP-FPM service after a
  package step are not cleared: after more than ten in ten minutes the site's service stops, it
  is a Problems now line, and Apply (or `systemctl reset-failed` and then `systemctl restart`)
  starts it again. A unit written by an earlier build of this work (labs only) keeps five in
  five minutes until Apply or a version switch writes CelikPanel's own text again; nothing shows
  that before, and the sandbox proof of that Apply expects ten.
- *An extension switched on or off, a server php.ini change:* the shared service is changed,
  checked and reloaded first, exactly as before (a failure puts it back and touches no site).
  Then the version's sites' own services that run are reloaded (USR2, graceful), at most eight
  at once; one that refuses the reload is restarted once. A failure of one never keeps the
  others from theirs; one that ends up not running is a Problems now line. A stopped service
  stays stopped and reads the settings at its next start.
- *A change of the site* (pool page, PHP settings, plan, disk full, configuration page) writes
  the site's own configuration, checks it with `php-fpm<ver> -t` as the site's account and
  reloads that one service only while it runs and only when its configuration changed.
  Nothing reloads the shared service or another site. Every such request carries the site's
  subscription and domain, and the Agent proves the account from them (the site home); a
  request without them, or whose account lives elsewhere, is refused before anything runs,
  never taken by the account's name alone. When the site number's unit file is on the server,
  its `User=` and the home it binds must be that proved account and home too, else the same
  refusal: a request cannot reach another site's service by its number.
- *Apply beside the site's PHP version* (the same version) reads the unit's active and enabled
  states first; clears a failed state and start count before it starts the service; removes
  CelikPanel's own stale link of the unit (`celikphp-<id>.service` in the `.wants` folder of
  another PHP version's shared service, which a version switch cut short can leave, and only
  when it is a link to the unit's own file; anything else there is left and named in the
  Agent's journal; the one exception: a link the owner made there by hand, `systemctl add-wants
  php<other>-fpm.service celikphp-<id>.service`, is the same link and is removed too), then
  `daemon-reload`, `systemctl enable` and start, and proves it. It never
  uses `systemctl reenable`, whose disable would remove every link to the unit, the owner's own
  (`systemctl add-wants`, a link in another target's `.wants`) too. The owner's drop-ins of the
  unit (the owner's own settings; CelikPanel never reads, writes or removes them) are the files
  systemd itself lists for it (`systemctl show -p DropInPaths`), wherever they are: beside the
  unit (`celikphp-<id>.service.d`), in the prefix folder `celikphp-.service.d`, in a top-level
  `service.d`, under `/run/systemd/system`, or from `systemctl set-property`
  (`system.control`); an empty folder is none. They are the owner's files like an edited unit:
  when the sandbox proof cannot confirm the site's limits with them, the service is started and
  not stopped again, and the answer says that the limits could not be confirmed, what failed
  (first, so no bound cuts it) and that these files are present and may be the cause. A version
  switch, and the security emergency's move of a site to another version, that meet them the
  same way keep the service running on the new version and do not put it back. A site's
  creation whose site number's unit file is already on the server for another account or home
  (a panel database restored beside units left there) is refused before anything is written
  (`per_site_php_identity`), as every change of an existing service is. A service that runs but whose published socket fails the check every root reader
  makes (missing, or not that service's own) serves no PHP page: Apply restarts it once (not a
  reload: only a new start publishes the socket, after the step's check) and checks it again,
  and the answer says it was restarted; a running service whose socket passes is not restarted,
  so pressing Apply twice changes nothing more. A unit or configuration the owner changed is kept (the version's `-t` check still
  runs on the configuration): the service starts from the owner's file and the answer and a
  warning line for the administrator say so, with the way to CelikPanel's own text (take it,
  then Apply). When the limits cannot be confirmed on such a service it is not stopped (the
  server is the owner's); the answer says so. A failed Apply takes back only what it did (stops
  only what it started, disables only what it enabled, removes only files it created, puts back
  a file it replaced with its bytes, mode and owner) and says the state it left.
- *A change of the site's PHP version*, in this order: the new version's program checks the
  configuration (also when its text does not change); the unit names the new program; its own
  link in the earlier version's shared service's `.wants` folder is removed (as for Apply; the
  owner's links stay); `daemon-reload`; an enabled unit is enabled (`systemctl enable`), so its
  link is made in the new version's shared service's folder, and a disabled unit stays disabled; one
  `systemctl restart` (only if it ran); the sandbox proof; the FPM ping. Any failure writes the
  previous version's files back and restarts on them. A switched service that was stopped stays
  stopped, and the screen says so with Apply beside it (CelikPanel does not start what the owner
  stopped). One unit and one socket per site cannot run two programs side by side, so the old
  service is not kept running until the new one answers: every check that can be made before
  the stop is made first. A switch cut short by a crash can leave the shown version different
  from the one that runs; the windows and the way back are written at the switch: choose the
  version the page shows again (it writes the unit for that version and starts the service
  where it did not run); a master still on another program takes the unit's program at its
  next restart (`sudo systemctl restart celikphp-<id>`). The minute read does not compare the
  unit's program with the record and the running master in this release.
- *The service is gone* (an owner removed its files): every change but the version choice is
  refused with the way on; choosing the site's PHP version again (Apply beside it, also for
  the version it already has) sets the service up again, starts it and proves it answers. Only
  on a host that cannot hold such a service does that choice give the site the shared pool.
- *The security emergency for a PHP version* keeps the version's sites' own services from
  starting and stops them in one step each (`systemctl disable --now`; the shared service's
  is `mask --now`), so neither a reboot nor a start of the shared service during the emergency
  starts them (a mask cannot be placed beside a unit file in `/etc/systemd/system`). They are
  not masked: the owner can still start one by hand. Apply beside the version is refused while
  the lock holds, with the emergency's own words. The unlock enables and starts again exactly
  those that were enabled and running before the lock; one the owner had stopped or disabled
  before stays so. It starts the version's shared service first and only then enables the
  sites' services again and starts those that ran: a start of the shared service starts every
  site's service that is enabled at that moment, so in this order one that was enabled but not
  running before the lock (stopped by hand, or failed) is enabled again and stays stopped. The
  emergency's move of a site to another version runs its service as it ran
  before the lock, and so does the customer's own choice of another version that no lock holds:
  one press of Apply enables and starts the service on that version where it was enabled and
  running before the lock (the same request as the emergency's move); one stopped before the
  lock stays stopped. Such a press is never left running or enabled on the locked version; if
  the move fails it is put back there stopped and disabled, as the lock left it (where that
  disable itself fails, the answer says first that the service may start at the next boot and
  names `sudo systemctl disable --now celikphp-<id>.service`). Nothing that can start such a
  service runs at the same time as a lock or an unlock: Apply beside the version, a switch, a new
  site's creation and a change of the server's PHP settings that restarts the version's services
  each wait for a lock or unlock under way, and a lock waits for them (one order everywhere: the
  emergency's lock first, then the managed configurations' lock). Each then reads the version's
  shared service first: Apply, a switch to that version and a new site at it are refused while
  it is masked, before anything is written (a new site is then not created; nothing of it
  stays). The switch's time limit starts after that wait. Such a refusal is called a version
  withdrawn for security only while the panel holds a security emergency's lock of the version;
  a shared service the server's owner masked himself is called a version turned off on this
  server, with the Agent's line for administrators. A service that came onto the version
  between the panel's reading of its units and the lock (a switch that finished just before)
  joins the lock's record as it was just before the lock, so the unlock starts and enables it
  again. One the record still lacks (the lock's answer was lost on the way) is left stopped by
  the unlock, and its line names it apart as left stopped, with Apply beside the site's PHP
  version as the way on; the unlock never says it started a service it did not start. An
  alpha.156 lock of such a service (stopped, not disabled) is taken as locked at the unlock.
- *The owner's links to the service.* `systemctl disable` removes every link to the unit, the
  ones the owner made by hand too (`systemctl add-wants|add-requires <target>
  celikphp-<id>.service`), and `enable` makes only the unit's own. So before each disable
  CelikPanel makes of such a service (the lock, a failed Apply's undo, a failed move's put-back)
  it records the owner's links: each symbolic link to the unit's file in a real
  `/etc/systemd/system/<name>.wants` or `.requires` folder that is not one of the unit's own
  install folders. A unit name with systemd's own escapes counts (`srv-my\x2ddata.mount.wants`,
  the mount unit of `/srv/my-data`); a folder whose name CelikPanel does not read as a unit's
  but which holds a link to the unit is not recorded, and is named in the lock's answer and the
  Agent's journal so the owner can make that link again. The record is root's alone
  (`/var/lib/celikpanel-agent-private/sandbox/celikphp-<id>.owner-links.json`, `0600`, written
  whole and atomically, merged with an earlier record and never emptied by a scan that finds
  none). After each enable (the unlock, Apply, a move) each recorded link that is absent is made
  again, and systemd reloads once. `systemctl disable` removes a folder it emptied, so a
  recorded folder that is gone is made again with the link, as `add-wants` makes it (`0755`,
  directly in `/etc/systemd/system`); a path at that name that is not a real folder (a link, a
  file), or something else at the link's name, is never used or replaced. A link that cannot be
  put back is named in the answer and in one line of the Agent's journal with the command the
  server owner runs (`sudo systemctl add-wants|add-requires '<target>' celikphp-<id>.service`;
  the target is quoted so the shell keeps an escape); its record is kept and the next enable
  tries again. The record is removed once every link it names is back. A service disabled on
  purpose keeps its record; deleting the site removes it.
- *A type changed to PHP* gets the service through the same writer as a version choice, and
  the record its socket only once it answers; if the vhost is then refused, what was written is
  removed. *A type changed away from PHP* removes the service as the deletion does; if that
  removal fails, the type change is undone and the service started again.
- *Deletion* first closes the site for the panel's tool steps (§10.1): a running
  `celiktool-<id>` is killed and cleared and no new step of the site starts, by either runner;
  while one still runs after 30 seconds nothing is removed and the deletion is reported
  incomplete. The panel refuses a deletion while an application of the site is being set up or
  removed, with words (what runs; wait for it, then delete). It then removes the service after
  the vhost and before the account and home: `disable --now`, CelikPanel's unchanged files
  removed, an owner's changed files and drop-ins moved
  aside (`.celikpanel-aside-<time>`), the socket folder `/run/celikphp/<id>` with what is in
  it (removed by descriptors, following no link, `fpm` first made root's and closed to the
  account, and bounded: 1024 entries and 4 levels of folders in all), `daemon-reload`,
  `reset-failed`. Past the bound, or when a program of the site's account changes it meanwhile,
  the deletion goes on: the folder is left root's and closed to the account, the Agent's log
  names it, and a restart of the server clears it (or the administrator removes it with
  `rm -r`). A service that does not stop keeps its files and the deletion stops there, reported
  incomplete. A creation or an Apply that fails takes back what it wrote and, once the service
  it started has stopped, removes `/run/celikphp/<id>` the same way; past the bound the undo
  goes on and leaves the folder the same way. A unit file at the site's number that runs as
  another account and does not bind this site's home is another site's (for example a panel database
  restored beside the units of sites made after its backup): a deletion, a creation's undo and
  a type changed away from PHP leave it untouched with its service (no `systemctl` call, its
  configuration, drop-ins and socket folder as they are), the Agent's log names it. What a
  deletion keeps by the site's number alone (the site's limits file, its scheduled tasks, a running application step) is still removed then (D-022: a hosted workload is never stopped; D-025: an undo
  takes back only what its operation made).
- *Version removal* counts these sites as users of their version and is refused while they are
  there.

**What people read.** The site's PHP page says the site's PHP runs in a service of its own;
an administrator also reads its name with `sudo systemctl status celikphp-<id>` and `sudo
journalctl -u celikphp-<id>` (a customer never sees a unit name). The services are read at
most once a minute in the background, all in one `systemctl show` call; reading starts nothing
and changes nothing. Four Problems now lines come from that read, each for the administrator:

- a service that does not run (`site_php_stopped`): enabled and not running, or not running and
  disabled while CelikPanel's record says it should run (reason `disabled`); under the security
  emergency's lock for its version a disabled one is the lock's and is no line. The action opens
  the site's PHP settings, where Apply beside the version clears a failed state, enables and
  starts it and checks it answers; the site's "down" line then names that cause;
- a published socket that is missing or not the service's own (`site_php_socket_unsafe`: its
  folder not root's alone, or `php.sock` absent or not a socket of the site's account): nothing
  connects to it and nothing is changed; Apply beside the version restarts that service once,
  its socket is checked again before it is published, and the line goes away at the next
  reading;
- a configuration an earlier build of this release wrote, still listening at the published path
  (`site_php_socket_earlier`, a warning; only a lab server has one): it serves until it stops,
  then would not start; Apply beside the version writes the files anew and restarts it once;
- a unit or configuration the owner changed and CelikPanel kept (`site_php_owner_file`,
  a warning): the service runs from the owner's file; the action opens the site's configuration
  files, where CelikPanel's own text can be taken, then Apply. The owner's drop-ins of a
  running service are their own line of the same kind, shown only while the sandbox proof (a
  read: `systemctl show`, `nft list`, made only for a running service that has drop-ins) does
  not confirm the site's limits with them; it says that the limits could not be confirmed, what
  failed (the proof's reason, also in the alert) and that the drop-in files it names are present
  and may be the cause; drop-ins with which the limits are confirmed make no line. Who acts: the
  server owner, on the server (checks what failed; moves them away if they are the cause and
  are not meant to stay, then `systemctl daemon-reload` and a restart of the service).

The Restarts card says restarting it interrupts that one site's PHP. The site card is
unchanged: its figures already include the service, which runs in the site's slice.

**Without the panel.** `systemctl status|reload|restart celikphp-<id>`, `journalctl -u
celikphp-<id>`; drop-ins in `/etc/systemd/system/celikphp-<id>.service.d/` are the owner's and
CelikPanel never writes or removes them while the site exists. After the panel is removed the
unit and the configuration stay and the site keeps serving PHP.

**Going back to alpha.156.** What stays, first:

- alpha.156 does not show or manage these sites' services: it reads them with its own
  readers, serves them (its vhost check accepts the site's own socket for its own number), shows
  their configuration and refuses their changes and their deletion (`SITE_PHP_OWN_SERVICE`) with
  the commands that remove the service.
- They keep starting, restarting and coming back after a reboot from native files alone:
  everything they call at a start is in `sandbox-site-helper` and `celikpanel-sitebind@.service`,
  two names alpha.156 neither writes, replaces nor removes (it manages only `sandbox-helper`,
  `sandbox-task-helper`, `egress.nft`, `egress-guard.sh` and `celikpanel-sandbox@.service`; a
  test pins that list, taken from its code). The socket's prepare, publish and unpublish steps
  and the install section's two links are in those files and in the unit.
- The socket: nginx and the record keep `/run/celikphp/<id>/php.sock`, which alpha.156 accepts
  for the site's own number; the service keeps publishing it there at every start. alpha.156's
  PHP screens of such a site (its PHP settings, its pool page, its PHP limits, a plan's preview of
  a lowered limit, an application's upload size after its installation) compare the
  configuration's `listen =` with that path, which now names `…/<id>/fpm/php.sock`: they cannot
  read the site's values and say so (the settings page shows no pool, the pool page answers with a
  server error, the limits page shows the read error) or read none (the preview and the upload
  size). The site keeps serving and nothing of it is changed: every write alpha.156 could start
  from those screens is refused for such a site before anything is sent, as it was. Installing
  this release again brings the screens back. No hand action is needed or offered.
- After alpha.156 has loaded its own mail table and guard, a running new-form site's PHP is no
  longer re-added to the mail limit by the guard (alpha.156's guard does not know
  `celikphp-*`); at the service's next start its own `ExecStartPre=+…sandbox-site-helper
  egress-add` puts it back in. The one command that puts a unit back in at once: `sudo systemctl
  restart celikphp-<id>`.
- A `<file>.celikpanel-pending` beside a kept unit or configuration is a name systemd does not
  load; alpha.156 neither reads nor removes it. `/etc/celikpanel-php` stays `root:root 0711`.
- The record of the owner's links (`celikphp-<id>.owner-links.json`) stays and is harmless:
  alpha.156's unlock neither enables these units nor reads the record (it only unmasks and
  starts what its lock stopped: `cmd/agent/security_emergency.go:234-239` at
  `v0.1.0-alpha.156`). So owner's links recorded at a lock this release took stay absent after
  alpha.156's unlock; after coming forward again, the next enable of the service (Apply beside
  the site's PHP version) puts them back, or the server owner runs `sudo systemctl
  add-wants|add-requires <target> celikphp-<id>.service`.

A known gap: a service this release disabled at a lock that alpha.156 then unlocks is started
but stays disabled, so after the next reboot it does not start and the site's PHP pages answer
with an error (alpha.156 has no line for it). The way out is `sudo systemctl enable --now
celikphp-<id>`, or, after coming forward again, Apply beside the site's PHP version: this
release's Problems now line names such a disabled service (reason `disabled`).

A second gap: a lock that alpha.156 itself TAKES, after going back, stops
the version's shared service and these sites' own services, but leaves them enabled
(alpha.156's lock stops them but does not disable them). While that lock holds, a reboot starts
them again from their install links, on the locked version, and alpha.156 shows no line for it.
Who acts: the server's administrator, on the server, while the lock holds: `sudo systemctl
disable --now celikphp-<id>` for each such site on the locked version (`grep -l "php-fpm<ver> "
/etc/systemd/system/celikphp-*.service` lists them) keeps them stopped across a reboot. After
the unlock, `sudo systemctl enable --now celikphp-<id>` starts each again, or, after coming
forward to this release, Apply beside the site's PHP version does (its Problems now line names
the disabled service). A lock taken by this release disables them itself.

### 10.1 The panel's own steps for such a site

*2 December 2026, corrected after two reviews (3 December 2026) · Tested as components only,
not yet proven on a real system (the unit's properties pinned for systemd 249, 252, 255, 256,
257, 258 and 262; `systemd-run` itself was not run).*

**What moves.** For a site whose PHP runs in a service of its own, every command the panel
runs as that site's account for the application catalogue (the installer, the steps after it,
the files it writes in the site's folder, the removal's permission reset and delete) and for
the WordPress tools (the inventory, the copy of verified core and plugin files, WordPress's own
database step, maintenance on and off, a copy's reading of its source site) runs as the
transient unit `celiktool-<site id>.service`:

```
systemd-run --unit=celiktool-<id>.service --uid=<site account> --gid=<site group> \
  --working-directory=<folder in the site home> --wait --pipe --collect --quiet \
  [--setenv=<the runner's environment>] --property=Type=exec \
  --property=RuntimeMaxSec=<time + 60> --property=<the sandbox> -- <program> <words>
```

`Type=exec`: the start job ends only when the program was executed, so a step whose set-up
failed is a failed start job with systemd's own line (below).

**Its sandbox is the site's own PHP service's.** The properties are rendered by the same
function as `celikphp-<id>` (the php kind's directives of §10, from the service's own profile),
in the site's slice `celiksite_<id>.slice`, so its memory, tasks and processor share count in
the site's limits. Exactly two lines differ, each checked to appear once: the site home is
bound from the step's own mount point (the helper binds it for `celiktool-<id>` as for
`celikphp-<id>`; no other unit may bind a whole home), and `UMask=` is the runner's own `0027`,
not the service's `0022`. One addition: the panel's tool folders
(`/var/lib/celikpanel-wordpress-tools`, `/var/lib/celikpanel-app-setup`) are an empty
read-only folder in the step's view, with only the files the command names bound back
read-only. The SMTP block (§3) and the bind unit come from the same helper lines as every
sandboxed unit; the egress guard's lists name `celiktool-*`.

**No secret on the command line or in the environment.** systemd shows a transient unit's
command and environment to every local account and writes its start into the journal. A
catalogue installer's secrets travel on standard input (`--pipe`), as before; so do the
database user and the administrator's e-mail address (placeholders on the command line, the
values on standard input, for both forms of site), so a `$` in an e-mail address no longer
makes a step refused; the WordPress tools pass none. A word holding `$` is refused (systemd-run
expands it on some supported versions and not on others), so a catalogue step written as
`sh -c <text>` or `php -r <code>` runs as a fixed script:
`/var/lib/celikpanel-app-setup/steps/<sha256>.sh|.php`, root's, `0644`, named by its content,
bound read-only into the step. Before a file of `/var/lib/celikpanel-app-setup` or its
`steps/` folder is written or used, both folders are checked without following links: a real
folder, root's, not writable by its group or by others. Anything else makes the step "not
started" (nothing runs; nothing in the folder is read, written or removed; the reason with the
folder is in the Agent's log). A script already there is used only when it is a regular file
of root's that only root can write; otherwise it is replaced.

**Its life.**

- One step runs at a time per site; a second waits for it, at most until its own time ends.
- A unit of that name left over is stopped and must be gone before a step starts.
- *The caller's time ends* (the catalogue's or the WordPress tool's own limit): the unit is
  killed (`SIGKILL`) and cleared, and the answer is the runner's own "did not finish in time".
  `RuntimeMaxSec=` a minute above that time is systemd's backstop when the Agent itself is gone
  (with no deadline: 7 500 seconds).
- *The Agent restarts:* before it serves a request, it kills and clears every `celiktool-*`
  unit an earlier Agent left, so such a step ends with its Agent, as its child processes always
  did. Its operation answers as an operation whose Agent stopped.
- *The runner is decided once* when an operation begins (an application's setup or removal, a
  WordPress read, update or copy) and kept for all its steps. A later step that finds the
  site's own PHP service's files gone, when they were there at the start, is refused ("not
  started"), never run by the earlier runner. Every catalogue and WordPress request also
  carries the panel's record of the site's form: when it says "own service" and the server
  holds neither that service's files nor CelikPanel's record of them, the step is refused
  ("not started"; the administrator's line says to choose the site's PHP version again on its
  PHP settings page, which sets the service up again); without that record (an earlier panel)
  the server alone decides, as before, and a record of the shared form never takes a site's
  own service's tool step away.
- *The site is deleted:* the deletion closes the site for tool steps first (§10, Deletion);
  no step of a site being deleted starts, by either runner.
- Nothing here reloads, restarts or stops the site's PHP service or anything that serves
  visitors.

**What people read** (D-024). A step that ended by its program's own exit code answers as
before. Three outcomes are new and told apart by systemd's own journal lines about the unit
since the step began (`_PID=1`; a process of the step cannot write one; one step of a site runs
at a time) and the site's slice counters:

- *not started*: only when systemd's lines say the start job failed (`Failed to start` or
  `Dependency failed for`, and no `Started`): the set-up, the bind unit or the helper's step
  failed and the program never ran; also when `systemd-run` itself could not be run, or a
  step files' folder is refused (above). An exit status alone never makes a step "not started":
  a program that ran may exit with any status, 200–245 included. The server's administrator
  acts; the administrator's sentence names `sudo journalctl -u celiktool-<id> -n 50`, a
  customer's names no unit;
- *the site's memory limit*: the unit's own result `oom-kill`, when systemd gave a result;
  only when no result could be read, the slice's `oom_kill` counter (it also counts the site's
  PHP service's kills). Nothing else was stopped; start again when the site uses less, or a
  larger plan;
- *the site's task limit* (the slice's `pids` limit counter rose; systemd gives no unit result
  for it, so a step that failed while the site's PHP service reached the limit is counted here
  too): the same, for processes.

A site's own programs can mislabel only their own step: they share the slice's counters and
choose their own exit status, so they can make that step read as ended by the site's memory or
task limit or by its program's code; a "not started" still needs systemd's own line, and no
other site's step is touched.

The catalogue answers with `APP_STEP_NOT_STARTED`, `APP_STEP_SITE_MEMORY` or
`APP_STEP_SITE_TASKS`, the WordPress tools with `WORDPRESS_TOOL_NOT_STARTED`,
`WORDPRESS_SITE_MEMORY_LIMIT` or `WORDPRESS_SITE_TASK_LIMIT`; starting the same action again
continues where it stopped. The site card is unchanged: the step's use already counts in the
site's slice.

**What stays as it was.**

- A site in the earlier form (PHP in the shared pool) keeps the runners it always had, as its
  account with no supplementary groups and no sandbox; the tests pin both forms.
- A step runs with its account's supplementary groups, as the site's own PHP service does:
  systemd sets them from the account and offers no way to drop them; the earlier runners set
  none. The only supplementary group CelikPanel gives a site account is `celikpanel-site`
  (sshd's marker for hosting accounts), which opens no file. A group the owner adds to a site's
  account by hand carries over into that site's steps and its PHP service.
- The database tools' clients, the fixed folder and file commands of the runtime and service
  applications, the site's PHP configuration check and the SQLite owner worker run fixed
  programs, not customer code, and stay where they ran. The MariaDB client that loads a file
  (a restore, a copy, an import) starts with `--sandbox --local-infile=0`: a dump's `LOAD DATA
  LOCAL INFILE` cannot read a local file (the client leaves it allowed unless told). Node.js and
  Python builds, Git deploys, service applications and scheduled tasks already ran in the
  site's slice.

**Going back to alpha.156.** What stays: the `steps/` scripts and the `celiktool` names in
the guard's text are left and harmless; the folders stay `root:root 0755`. alpha.156 runs these
steps with its own runners again (outside the site's limits and sandbox, as before this
release). A step running at the moment of the downgrade is not stopped by alpha.156's Agent; it
ends at its `RuntimeMaxSec=`.

## 11. The reach table: what a site may reach on its own server

*2 December 2026, corrected 3 December 2026 · In source and component-tested; the rendered file
passes `nft -c` with nft 1.1.3, and the configuration matrix checks it with each supported
system's nft. The lab round on Debian 13 and Ubuntu 24.04 is still open; until it has run, this
section describes the design, not a proven server.*

§3 keeps a site's programs from sending mail on their own. Before this table nothing limited what
a site's code could reach **on this server itself**: Redis and Memcached have no password, the
mail signing service and the outgoing mail limits speak to anyone on 127.0.0.1, the panel does
not apply the administrator's address list to 127.0.0.1, and one site's Node.js program or app
could be called straight on its port by another site, around the web server's password-protected
folders and suspension page. The reach table closes those doors with one native nftables table,
`inet celikpanel_reach`, keyed on the account a packet comes from (`meta skuid`, the site
account's uid). It covers every process of a site's account: its programs, its tasks, its PHP (in
the shared PHP service as well as in its own) and an SSH session. Accounts that are not a site's
(root, the web server, the database engines, the mail services, the panel) are not touched.

### 11.0 What stops working at the first load, and what to do

**Before installing this release: sites that use this server's shared Redis or Memcached now.**
From the first load on, such a site is refused there: the site shows its application's own error
(a cache or session error), and the administrator reads a line for that site naming the port. To
keep it working without a gap, the server's owner looks, while the sites are in use, which site
accounts hold a connection to them:

```
sudo ss -tnpe state established '( dport = :6379 or dport = :11211 ) and ( dst 127.0.0.0/8 or dst [::1] )'
```

This lists only connections to a Redis or Memcached on this server over 127.0.0.1 or ::1. A site
connected to a Redis or Memcached on **another** server needs no entry; leave such lines out. Where
sites reach the cache at one of this server's own addresses (`hostname -I` lists them), add
`or dst <that address>` inside the second brackets; count only lines whose peer address (the
column after the local one) is this server's own. Each line names the connecting program and, for
an account that is not root, its number as
`uid:<number>` (`getent passwd <number>` shows which site). For each site and port the owner puts
one line into `/etc/celikpanel-reach/allow.nft` — for example
`add element inet celikpanel_reach owner_allow { 1012 . 6379 }` — before the update: that file is
never overwritten (CelikPanel keeps a file that is already there) and is loaded right after the
table. Every site let in to one cache can read and change what the others keep there: let in only
sites of one customer you trust (§11.3). A site that connects only now and then may not show; its
line in Problems now names it after the first refusal.

The table is closed by default and stays automatic. At its first load these uses, which worked
before, are refused. Nobody has to look for them: Problems now names each site and port that was
refused (§11.2), and the customer reads the one block that is theirs to act on.

| What stops | Why it is refused | What to do |
|---|---|---|
| A contact form or mail plugin that hands mail to `127.0.0.1:25` (or the server's address on 25) | Mail from this server must be sent signed in; on 25 any site could send as any other | The **site's owner** sets the site to send signed in with a mailbox's name and password: through this server's own port **587** where this server offers mail sending that websites may use, otherwise (no such service here, or the mail rule of §3 refuses websites there too) through an outside provider on 465 or 587. The site's card names both ways; it does not tell which of them this server offers. Nothing for the administrator to change. |
| Sessions or caches in Redis (6379) or Memcached (11211) on this server | They ask for no password: any site could read and change every site's keys | The **server's owner** decides per site: an entry for that site's account and that port in the owner's file (§11.3). Every site let in shares the same keys, so let in only sites of one customer you trust. A cache of its own inside the site is the better way. |
| FTP or SSH from a site's code to this server (an application set to update itself over FTP) | A site's code writes its own files directly; it never needs FTP or SSH to its own server | The **site's owner** sets the application to write its files directly. |
| A service the server's owner installed on this server (any other port) | Not on CelikPanel's list | The **server's owner**: an entry for that site, or one for every site (§11.3). A service on a port CelikPanel keeps closed to websites (other than Redis, Memcached and SSH) cannot be opened: it belongs on another port. |
| A program's second port that no record names (an app that opens a port of its own) | Only a site's recorded ports may answer (the port guard) | The **server's owner**: entries for that site's account to listen and to reach on that port (§11.3). |

### 11.1 What the table allows

A site's account may reach at this server's own addresses (127.0.0.1, ::1 and the server's
public addresses):

- **DNS** (53) only at the resolvers `/etc/resolv.conf` names, exactly as named (with none named,
  127.0.0.1 and ::1, where the system then asks). A named address that is this server's own and on
  which the product's DNS server (BIND or PowerDNS) listens on 53 is open for **UDP only**: a zone
  transfer needs TCP, so a site cannot ask that server for every hosted zone. CelikPanel keeps the
  addresses it last saw held by that DNS server for 24 hours, so a DNS server that restarts at the
  moment the table is written does not open TCP there. Every other named resolver: UDP and TCP.
- **The web server** (80, 443).
- **The database engines' ports** (MariaDB's and every PostgreSQL cluster's on this server, from
  the panel's records and the engines' own listeners).
- **The mail sign-in ports** — 110, 143, 465, 587, 993, 995 — **at most four connections at a
  time** per site account.
- **Its own programs' ports** (a Node.js site's, an app's and its second port, an uploaded
  program's).
- **What the server's owner allows** in their own file (§11.3).

Everything else at this server's own addresses is refused at once (a TCP connection is reset, a
UDP send fails; nothing waits). Other sites' programs are among it, the services this server
refuses by default (the mail filters' sign-in 4190, a second DNS server's ports 1953 and 8053,
the VPN tunnel 51820), and this **fixed list,
closed to every site on purpose**. It is one list in the source (`ReachClosedPorts` in
`internal/sitesandbox/reach.go`, with `ReachOwnerOpenablePorts` beside it), which the rules, this
table and the panel's lines share:

| Port | What listens there | Can the server's owner open it to one site? |
|---|---|---|
| 21 | FTP: a site's code writes its own files directly, never through FTP to its own server (FTP's transfer ports are closed to websites too, so an entry would open the sign-in alone) | no |
| 22 | SSH: likewise, a site's code never needs SSH to its own server | yes, by an exact entry (it asks for a sign-in of its own) |
| 25 | mail handed over without signing in | no |
| 953 | the DNS server's control channel | no |
| 1923 | the panel (the default port of new installations) | no |
| 1924 | the database tools' door | no |
| 1925 | the database tool's door (CelikDBManager; bound only while the tool is installed) | no |
| 2083 | the panel of installations made before alpha.114 | no |
| 2084 | the panel's recovery view | no |
| 6379 | Redis (no password) | yes, by an exact entry |
| 8081 | the PowerDNS API | no |
| 8306 | the database tools' local server | no |
| 8891 | the mail signing service (OpenDKIM) | no |
| 8953 | the DNS resolver's control channel | no |
| 10024, 10025 | the mail system's content filter: its hand-over, and the mail server's way back in after it (no sign-in) | no |
| 10040 | the outgoing mail limits (postfwd) | no |
| 11211 | Memcached (no password) | yes, by an exact entry |
| 11332, 11333, 11334 | the spam filter (Rspamd; 11334 its console) | no |
| the panel's configured port | the panel, wherever its owner moved it | no |

A record that names one of them as a database port does not open it, and a program's record that
names one does not make it that site's port (its start is refused with the words for a port
another program holds; §11.2). **The server's owner can open three of them, and only to one site
at a time:** Redis 6379, Memcached 11211 and SSH 22, each by an exact entry for that site's
account (§11.3). Nothing in the owner's file opens the others — not an exact entry, not an
`owner_any` port or range: the services there trust a caller on this server (the mail signing
service signs for every hosted domain, the panel counts 127.0.0.1 as an administrator's address,
the mail server takes mail handed to it here without a sign-in), and FTP is closed to websites
with no way to open it (a site's code writes its own files directly). A port in the
table means TCP and UDP alike.

**The order of the rules (chain `output`, priority -150 of the output hook).** It runs after
connection tracking and before the output NAT, so a destination is judged as the site sent it: a
port published by a container runtime, or an owner's own `dnat` toward a local service, reached
through one of the server's own addresses, is refused like any local port. In order:

1. Every SYN-ACK goes through the port guard first (`synack_guard`, below).
2. A packet of an account that is not a site's: accepted, nothing more is asked.
3. DNS at the resolvers above (UDP and TCP, or UDP only): accepted. This comes before the metadata
   refusal, because several clouds answer DNS at a link-local address.
4. The cloud providers' metadata addresses — all of `169.254.0.0/16`, `100.100.100.200`,
   `168.63.129.16` and `fd00:ec2::254` — refused unless the owner named the account in
   `owner_metadata` (credentials of the server's cloud account live there).
5. Broadcast and multicast destinations (127.255.255.255 among them): toward a closed port,
   accepted only for the owner's exact entry on Redis, Memcached or SSH, and otherwise recorded
   and refused, whatever `owner_allow` or `owner_any` hold; toward any other port, refused unless
   the port is the account's own or the owner's (other protocols there are refused).
6. Another server: accepted; this table says nothing more there. An IPv6 anycast address of this
   server counts as this server.
7. **The site's own ports** as destination: accepted, whatever the state or direction.
8. **The owner's exact entries** (`owner_allow`: one account, one port): accepted, whatever the
   state or direction — before the closed list, so the server's owner can open Redis, Memcached
   or SSH to one site. This rule leaves out every other closed port (FTP's included) and the
   panel's ports, so an exact entry for one of them opens nothing.
9. **The closed list**, without regard to the connection's state or direction: recorded, then
   refused (TCP with a reset, the rest with an error). It is stateless because no healthy packet
   of a site goes to one of these ports: a client's own port is a port of the server's local port
   range (`net.ipv4.ip_local_port_range`, from 32768 by default), and every port in this part
   lies below that range. So a flow opened while the table was gone (a flush, a reload of the
   server's firewall) is cut here too. **A closed port at or above the start of the server's
   local port range is not in this first, stateless part:** it stays closed by the rules below,
   in ordinary states only (§11.2 names a server whose range was lowered); no owner entry opens
   it, except an exact entry for Redis, Memcached or SSH (step 8 leaves out every other closed
   port, step 11 every closed port, wherever it lies). A panel port chosen at or
   above the start of `net.ipv4.ip_local_port_range` is closed to websites in ordinary states
   only; choose one below it.
10. Error messages that belong to a connection (`ct state related`): accepted.
11. **Where the packet goes decides, never who began the flow.** With
    `net.netfilter.nf_conntrack_tcp_loose` at 1 (the default) a flow whose tracking entry was lost
    is picked up from whichever side sends next, so a healthy client's packets can look like
    answers; a client's packet is therefore judged by its destination port, in any state: the
    sign-in limit (a **new** TCP connection to a mail sign-in port while the account already holds
    four is reset; connections already made pass), then the owner's entries for every site
    (`owner_any`; never toward a closed port, the panel's ports included, wherever it lies in the
    port range), then this server's services (`server_tcp`: 80, 110, 143, 443, 465, 587, 993,
    995 and the database ports; never a closed port).
12. **A site's program answering local clients:** a packet in the reply direction from its own
    port, or from a port the owner let it listen on (`owner_listen`), toward a destination port at
    or above the start of the local port range (a local client's own port is always there):
    accepted, TCP and UDP. An `owner_listen` entry on a closed port nothing in the owner's file
    opens (the panel's ports included) gives nothing, here, in step 13 and in the port guard.
13. **Only where the packet is not validly tracked** (`ct state invalid` or `untracked`, as on a
    server whose owner turned connection tracking off on loopback): a TCP packet that is not a
    bare SYN, from its own port or its `owner_listen` port, toward a destination port at or above
    the start of the local port range: accepted (its listener's answers). A tracked flow from its
    own port is judged by step 11 like any other, so a program cannot use its own port as the
    source of a connection to somewhere else.
14. **Recorded, then refused:** a packet in the reply direction is recorded by the port it
    answered from (`guard_seen`), anything else by the port it tried (`reach_seen`); the account
    alone goes into `seen_uids`; TCP is answered with a reset, the rest with an error.

**The port guard (`synack_guard`, TCP).** A site's program can still open a listening socket on
any free port, but a TCP connection to it is never completed: a SYN-ACK from a site's account
passes only from its own port or an `owner_listen` port (never one of the closed ports nothing in
the owner's file opens); any other is recorded and dropped. This
holds toward local and outside clients alike. So a site cannot take another program's port while
that program restarts and receive its connections. FTP's passive ports are not affected (vsftpd
opens them under its own account). A SYN-ACK the kernel sends **without a socket** (a SYN cookie)
toward this server's own addresses, from a port at or above the first port an account that is
not root may bind (`net.ipv4.ip_unprivileged_port_start`, 1024 by default), is dropped as well,
so a site cannot pass the guard by forcing cookies. A cookie carries no account, so this drop is
not limited to sites: **while a port is under a connection flood** and the kernel answers it with
cookies, programs on this server that reach the service on that port over TCP are refused too,
for as long as the flood lasts; the service's local socket file keeps working, and connections
from other servers are not affected.

**`net.ipv4.tcp_syncookies=2`.** The kernel then answers every connection with a cookie, and the
socketless drop would refuse every local TCP client of every service on a port from 1024 up. The
table is then written **without that one rule** (everything else stands), and Problems now tells
the server's owner the cost: a site's program listening on a free port that is not its own can
receive what a program of this server sends first on that port (a password, a request with
credentials); its answers are still refused, except toward a local client whose own port number
happens to be one of that site's ports or an entry the owner opened. The Agent reads
`tcp_syncookies`, `ip_unprivileged_port_start` and `ip_local_port_range` whenever it writes the
table, and the panel's read every five minutes compares them with what the loaded file was
written for: when one changed, CelikPanel writes and loads the table again within about five and
a half minutes. Until then, after the owner switches to 2 (and after a restart with a file
written at 1, until the panel's first step), programs of this server cannot connect over TCP to
its services on ports from 1024 up, and websites' own programs behind the web server answer with
an error. File capabilities (`setcap cap_net_bind_service`) that let a program bind below the
unprivileged start are not considered. The guard is TCP only.

**Toward other servers** the table changes nothing, except the metadata addresses and broadcast
and multicast above. A site calls another site by its public name (through the web server),
never on its program's port.

### 11.2 The files, the record, and the lines in Problems now

**Files and units** (all D-031 managed files: a change the owner made is detected and kept, and
removing the panel leaves them working):

- `/usr/lib/celikpanel-sandbox/reach.nft` (mode 0600) — CelikPanel's file. It declares the table,
  its sets and counters, empties only the sets CelikPanel fills (sites, their ports, the server's
  ports, the resolvers) and fills them again, and writes the rules, all in one `nft -f`
  transaction: a reload never leaves a moment without the table. The owner's sets, the sign-in
  limit's live entries and the three "seen" sets keep their content when the file is loaded again;
  they are emptied only when the table itself is removed (`nft flush ruleset`, `nft delete table`,
  a restart of the server). CelikPanel writes the file again when sites, their ports or the
  kernel settings above change; it is checked with `nft --check -f` before it is loaded, and when
  nft refuses it the previous file is put back and loaded. A file changed on this server is kept
  and loaded as it is; CelikPanel's text goes beside it (`reach.nft.celikpanel-pending`) and
  CelikPanel still puts the current sites and ports in its sets. Changes to those sets do not last:
  their elements follow the panel's records. **Lasting choices belong in the owner's file.**
- `/etc/celikpanel-reach/allow.nft` — the server owner's file (§11.3). CelikPanel creates it at the
  first installation (and at Turn on again when it is gone), readable by root alone (0600: it names
  the accounts that hold entries), and never writes it otherwise; the mode of a file that is
  already there is the owner's and is not changed; an absent file is an empty list.
- `/etc/systemd/system/celikpanel-reach.service` — loads CelikPanel's file and then the owner's
  file at boot, after `nftables.service` (ordering only) and before the network is up, without
  CelikPanel. A mistake in the owner's file never leaves the server without CelikPanel's table:
  that second step's failure is ignored and nft's words go to the journal.
- `celikpanel-reach-guard.timer` and `celikpanel-reach-guard.service` with
  `/usr/lib/celikpanel-sandbox/reach-guard.sh` — the table's own guard (§11.4).
- `/run/celikpanel-reach.lock` — the unit's loads and the Agent's writes take this lock (`flock`,
  the unit waits at most 60 seconds for it), so a load never reads a file the Agent is replacing.
- `/var/lib/celikpanel-agent-private/sandbox/reach-model.json` — the Agent's own record of what it
  put in the table (whether CelikPanel installed it and enabled the unit and the guard once, the
  sites' ports and when a start added them, the refused starts, the DNS server's last known
  addresses). It is derived state: an unreadable record is moved aside to
  `reach-model.json.unreadable` and rebuilt from this server's file and units (§11.6 says what is
  lost). Nothing is added to the panel's database.

**When entries are written.** The table is put in place by the step after a Panel start (a few
minutes later, when the server is quiet, never during an update), with every site and port the
panel records; the administrator's Try again runs the same step. A program whose port is not in
the table yet is given its entry **before it starts** — when its unit is written and again at
every start or restart through the panel — and if that fails the program is not started. A
program written to stay stopped gets its entry at its start through the panel; started any other
way it runs without the entry and answers no one here. A new site's account is put in the table
right after the account is made, before anything can run the site's code; while the table is
loaded and that fails, the site is not created and whoever added it reads that it may be tried
again in a minute. An entry is removed only when its site or program is gone from the panel's
records, no process of that account listens on the port and it was not added in the last 15
minutes. A port belongs to one account at a time: when the panel's records name one port for two
sites, the account that had it keeps it (else the site made first), in the step and at a start
alike, and the other site gets the line for a port another program holds. A start on a closed port
is refused the same way. The panel's port is never moved onto a port a site's record names.

**The lines an administrator reads.** Each line says the reason, who acts, the action and how it
leaves. **No line carries a command built from what a site did:** the fixed words name only the
product's own commands and files, numbers from the product's list and values the kernel's files
hold.

| Line | Who acts | The action | How it leaves |
|---|---|---|---|
| Not put in place yet: a load failed (nft's words), the step after the start never got an answer, or it is not in place with no error known (for example nftables installed after the step) | administrator | Try again (the agent's journal says why) | when a load succeeds. From the end of the step after the panel's start (none in the first minutes after it) the line stays while the table is not in place and the owner has not turned it off: the panel keeps the last failed load's words over its reads, which load nothing. The guard is not in place yet, so nothing tries again by itself until Try again or the next panel start; the line and its alert stay until then |
| nftables is not installed on this server, so the table cannot be put in place | server's owner | install the distribution's `nftables` package (Debian and Ubuntu: `sudo apt install nftables`; Arch: `sudo pacman -S nftables`), then Try again | when the table is in place. Once nftables is installed, the next read gives way to the line above for a table not in place with no error known, until Try again (or the next panel start) puts it in place |
| Loaded and limiting websites, but the panel has no record that it put the table in place (the step was cut between the load and the record, or the record could not be written; the line names why when it is known). Sites' refused ports stay listed | administrator | Try again (it writes the record) | when the record is written |
| Not loaded (a flush, or not loaded at boot) | server's owner | none while the guard's timer runs (it loads it within a minute); otherwise Try again, or `sudo systemctl restart celikpanel-reach.service`; the line says when the guard's timer is off | when the table is loaded |
| nft refuses CelikPanel's file | server's owner | `sudo nft -c -f /usr/lib/celikpanel-sandbox/reach.nft` shows the line; put CelikPanel's text back, then Try again | when it loads |
| The file was changed on this server (kept); its version lacks CelikPanel's sets | server's owner | put CelikPanel's text back (it is in the pending file) or add the missing port or sets, then Try again | at the next step that finds it in order |
| The owner's file is refused | server's owner | correct the file, then Try again or `sudo nft -f /etc/celikpanel-reach/allow.nft` | when it loads |
| Turned off; turned off but still loaded; masked | server's owner | **Turn on again** (masked: `sudo systemctl unmask` of the named units first) | when it is on and loaded |
| A site's account could not be checked (not limited) | administrator | open the site, see what is wrong with its account, Try again | at the next step that checks it |
| A site that is limited but whose programs' ports have no entry (its account is not proven yet) | administrator | the same | the same |
| A program's start was refused, or a stopped program has no entry yet | administrator | Try again; for a port another program holds, free that port on the server (the administrator's refusal names what holds it: root, a system service, another site's or another account's program), then start the program again | when the entry is written or the program runs with it |
| An owner entry for an account number no site has now | server's owner | remove the line, then `sudo nft -f /etc/celikpanel-reach/allow.nft` (a site made later with that number would get it) | when the entry is gone |
| This server answers every connection with a SYN cookie (`tcp_syncookies` 2) | server's owner | `sudo sysctl -w net.ipv4.tcp_syncookies=1`, and the line `net.ipv4.tcp_syncookies=1` in `/etc/sysctl.d/99-tcp-syncookies.conf` | within about five and a half minutes |
| Accounts that are not root may use ports below 1024 | server's owner | `sudo sysctl -w net.ipv4.ip_unprivileged_port_start=1024`, and that line in `/etc/sysctl.d/99-unprivileged-port-start.conf` | the same |
| The local port range starts at or below a port of the fixed list | server's owner | `sudo sysctl -w net.ipv4.ip_local_port_range="32768 60999"`, and the line `net.ipv4.ip_local_port_range = 32768 60999` in `/etc/sysctl.d/99-local-port-range.conf` (CelikPanel does not change kernel settings) | the same |
| A Node.js program that still runs as the shared web server account (made by an earlier version: limited by neither the table nor the port guard) | administrator | the site's page, "Run under the site's own user" (or remove the program and add it again) | when it runs as the site's account |
| A site whose programs listen on ports that are not theirs (how many, the first ten) | administrator | the site's page: stop its programs, or suspend the site | within five minutes after the ports are let go |
| What a site's code was refused (below) | administrator, read only | — | 24 hours after the last refusal, or when the port is allowed |

When no free port is left for a new program, adding a program or a Node.js site is refused with
that reason and points to the line about a site listening on ports that are not its own.

**What a site's code was refused.** The table remembers for 24 hours which site account was
refused which port here (`reach_seen`), whose answers on a port not its own were refused
(`guard_seen`), and every refused account by itself (`seen_uids`). The Agent's read turns that
into **one line per site and port** (never several ports in one line; at most 20 lines, then
"and N more"). Each line names what the port is, from the panel's records and the listeners the
Agent reads — never from anything the site chose: **closed to websites on purpose** (the fixed
list and the panel's ports, in two kinds: Redis, Memcached and SSH, and the ones nothing
opens); **the program of** another site (named); **a service of this server** (root or a system
account listens there); a program of another account; **no other TCP program listens there right
now** (a service stopped at that moment, or one that uses UDP, would not show). For a port that is
not closed on purpose the line says that, if this site must reach it (or answer there), the
server's owner adds an entry for the site's account number to the owner's file, whose notes say
how; for Redis, Memcached and SSH, that only the server's owner can open it to a site with
such an entry; for every other closed port, that nothing opens it to a site, and that a service
of the owner's that a site must reach belongs on another port. A refusal on a closed port is
listed even where an `owner_any` entry covers it, or an exact entry names it and it is one that
nothing opens (the table refused it all the same). An
answer is listed only while that account listens on that port, or when the port lies below the
start of the local port range (no client's own port is there). A site whose code tried **more
than ten** different ports gets one line instead — "that is what a scan looks like" — with the
first ten ports. A site refused while the lists of refused attempts were full gets a line without
its ports, which does not make it the cause; while a list holds 90 % or more of its 4096 entries
one more line names the site holding most of it and says what to do (attempts are still refused;
the list empties by itself within 24 hours).

**The customer's block.** Port 25 is the site owner's to fix: on that **site's own card**, every
reader (the customer too, also for a site without programs) sees one plain block — the site
tried to hand mail to the server without signing in; send through port 587 with a mailbox's name
and password, or, if this server refuses the site there too, through an outside mail provider on
465 or 587 (the block does not tell which of the two this server offers); nothing else is
affected. No path, table name, command or other port is shown to a
customer. Whoever adds a site that could not be limited, or presses Start for a program whose
entry could not be written, reads one plain sentence that names no path, table or command; the
administrator's line says why.

### 11.3 Opening a port to a site: the owner's file

Put lines in `/etc/celikpanel-reach/allow.nft` and load it with
`sudo nft -f /etc/celikpanel-reach/allow.nft` (it is also loaded at every boot and after every
load of CelikPanel's file). The file starts with `flush set` lines, so it is always the whole
list: a line you delete is gone after the next load. Its own notes show every form.

Only the site whose account has uid 1012 (`getent passwd 1012` shows which) may reach port 9200
here (one port per entry):

```
add element inet celikpanel_reach owner_allow { 1012 . 9200 }
```

**Of the ports CelikPanel keeps closed to websites, such an exact entry opens only three, to that
one site:** Redis 6379 and Memcached 11211 — every site let in to one Redis or Memcached can read
and change what the others keep there, so let in only sites of one customer you trust — and SSH
22 (tools that ban by address ignore sign-in attempts that come from this server itself). **Every
other closed port** (the panel's, the mail system's, the DNS server's, the database tools', and
FTP's: a site's code writes its own files directly; the table in §11.1) **cannot be opened**, by
an exact entry or by `owner_any`: a service of your own that a site must reach belongs on another
port. An exact entry for a mail sign-in port also lifts the limit of four connections for that
site.

Every website may reach a service of yours on port 9200:

```
add element inet celikpanel_reach owner_any { 9200 }
```

**An `owner_any` entry, a port or a range, never opens a closed port**, wherever it lies in the
port range (the panel's ports included), and it does not lift the sign-in limit. Every other port
in it is opened to every site: a range also opens other sites' programs' ports (3001–3999,
21000–34999) and the services this server refuses by default when they lie in it (1953 and 8053:
a second DNS server answers zone copies to local callers by its package's default; 4190; 51820),
so keep ranges clear of those.

A program of site 1012 may answer on port 9300, a port CelikPanel did not give it:

```
add element inet celikpanel_reach owner_listen { 1012 . 9300 }
```

An `owner_listen` entry gives nothing on a closed port that cannot be opened (the table in §11.1,
the panel's ports included).

That site may reach the cloud provider's metadata addresses:

```
add element inet celikpanel_reach owner_metadata { 1012 }
```

Entries name an account's number. **If a website is deleted and a new account later gets the
same number, the entry applies to the new website**: remove an entry when you delete its
website. Problems now names an `owner_allow` entry whose number no site has now. The
administrator's site card lists the owner's entries for that site and for every site, read only;
an exact entry for a closed port that cannot be opened is not listed there (it gives the site
nothing).
A file nft refuses is named in Problems now with nft's message; CelikPanel's table stays in force
without the owner's additions until the file is corrected.

### 11.4 Seeing it, turning it off, and turning it on again

```
sudo nft list table inet celikpanel_reach
sudo nft list set inet celikpanel_reach reach_seen          # site account . port refused here (24 h)
sudo nft list set inet celikpanel_reach guard_seen          # site account . port whose answer was refused
sudo nft list set inet celikpanel_reach seen_uids           # site accounts refused (24 h)
sudo nft list counter inet celikpanel_reach reach_refused            # refused packets
sudo nft list counter inet celikpanel_reach port_guard_dropped       # handshakes on a port not the site's own
sudo nft list counter inet celikpanel_reach synack_nosocket_dropped  # socketless SYN-ACKs dropped
sudo nft list counter inet celikpanel_reach mail_guess_refused       # a fifth sign-in connection at once
```

**What "off" is.** The boot unit `celikpanel-reach.service` disabled or masked, or its unit file
removed: CelikPanel respects that and never loads the table again by itself. **What is not off:**
deleting `reach.nft` (the panel writes it again and loads it within about five and a half minutes;
the guard waits for it meanwhile) and `nft flush ruleset` (the guard loads the table again).

**Turning it off.** Run each line on its own (a line that answers that a unit file does not exist
changes nothing; the others still do their part):

```
sudo systemctl disable --now celikpanel-reach-guard.timer
sudo systemctl disable celikpanel-reach.service
sudo nft delete table inet celikpanel_reach
```

- **Off for the next boot, still loaded** (the unit disabled or its file removed, without the
  last line): the limits hold until the server restarts, and CelikPanel keeps adding the entries
  of new programs to the loaded table meanwhile. The last line finishes it.
- **Off** (and not loaded): websites are not limited here; CelikPanel keeps its file current
  without loading it, so a table turned on again holds every port given meanwhile.
- **Masked** (`systemctl mask` of the unit or of the guard's timer): the same as off, and Turn on
  again does nothing until the mask is gone. Undo it with
  `sudo systemctl unmask celikpanel-reach.service celikpanel-reach-guard.timer`, then press Turn on
  again.

**Turning it on again.** The administrator's **Turn on again** on that line writes what is
missing (the unit, the guard, the owner's file if it is gone), enables them and loads the table;
pressing it twice changes nothing more. By hand, where the unit file is there:

```
sudo systemctl enable celikpanel-reach.service
sudo systemctl restart celikpanel-reach.service
sudo systemctl enable --now celikpanel-reach-guard.timer
```

(`enable --now` alone does not load the table again: the unit is a one-shot that still counts as
active.) A unit removed while the panel is gone can be put back by hand; a file written by hand is
the server owner's, and CelikPanel keeps it as it is. `/etc/systemd/system/celikpanel-reach.service`:

```
[Unit]
Description=CelikPanel: what websites may reach on this server
DefaultDependencies=no
Wants=network-pre.target
After=nftables.service
Before=network-pre.target shutdown.target
Conflicts=shutdown.target
ConditionPathExists=/usr/lib/celikpanel-sandbox/reach.nft

[Service]
Type=oneshot
RemainAfterExit=yes
TimeoutStartSec=150s
ExecStart=/usr/bin/flock -w 60 /run/celikpanel-reach.lock /usr/sbin/nft -f /usr/lib/celikpanel-sandbox/reach.nft
ExecStart=-/usr/bin/flock -w 60 /run/celikpanel-reach.lock /bin/sh -c 'if [ -e /etc/celikpanel-reach/allow.nft ]; then exec /usr/sbin/nft -f /etc/celikpanel-reach/allow.nft; fi'

[Install]
WantedBy=sysinit.target
```

`/etc/systemd/system/celikpanel-reach-guard.service`:

```
[Unit]
Description=CelikPanel: keeps what websites may reach on this server loaded
After=network-pre.target

[Service]
Type=oneshot
TimeoutStartSec=180s
ExecStart=/bin/sh /usr/lib/celikpanel-sandbox/reach-guard.sh
SyslogLevel=notice
LogLevelMax=notice
NoNewPrivileges=yes
ProtectHome=yes
PrivateTmp=yes
```

`/etc/systemd/system/celikpanel-reach-guard.timer`:

```
[Unit]
Description=CelikPanel: keeps what websites may reach on this server loaded

[Timer]
OnBootSec=20s
OnUnitActiveSec=30s
AccuracySec=5s

[Install]
WantedBy=timers.target
```

Then `sudo systemctl daemon-reload` and the three lines above.

**The guard.** Every 30 seconds (20 seconds after boot) the guard's script checks the table. It
does nothing while the boot unit is disabled, masked or its file removed (said once in the
journal), while CelikPanel's file is missing (it waits for CelikPanel to write it), when `nft` is
not on the server, and on any nft answer other than "no such table". When the unit is enabled,
its file is there and the table is gone, it restarts the unit, which loads both files again under
the lock. When that load fails, the same file is tried again a minute later, after five such
tries every ten minutes, and at once when the file changes. It always ends successfully (a failed
load shows as `celikpanel-reach.service` failed, which Problems now names), and it writes a
journal line only when what it finds changes. The mail table's guard (§3) has no part in it.

**After the panel is removed** the table stays loaded, loads at every boot and its guard keeps it
loaded; the three lines of "Turning it off" remove it, and the files can then be deleted.

### 11.5 Going back to the earlier release

**The action first.** After going back, the server's owner turns the table off, each line on its
own:

```
sudo systemctl disable --now celikpanel-reach-guard.timer
sudo systemctl disable celikpanel-reach.service
sudo nft delete table inet celikpanel_reach
```

because the earlier release never gives a port it hands out an entry: a program given a new port
there (a Node.js site switched on, an app installed, an uploaded program created) would answer no
one, and visitors' requests to it through the web server would never complete.

What the earlier release does with what this change wrote:

- `reach.nft`, the owner's file, `reach-guard.sh`, `celikpanel-reach.service` and the guard's unit
  and timer: it does not know them and leaves them as they are. Without the three lines above
  the table stays loaded, loads at every boot and is loaded again after a flush, the owner's file
  (0600 as it was created) is still loaded after it, and the frozen table keeps this release's
  rules (an exact entry opens only Redis, Memcached and SSH; nothing opens another closed
  port); the sites that existed keep the narrower reach and their programs keep their entries,
  while new programs and ports get none.
- A site created after going back is not in the table, unless its account gets the number of a
  deleted site that was in it: then it inherits that site's entries and limits.
- The "seen" sets and counters are the kernel's: they go with the table.
- `reach-model.json` (and a kept `reach-model.json.unreadable`): never read.
- The Agent's list of its native files keeps the entries of these files; the earlier release
  changes only its own entries.
- The panel's alert history keeps these lines' past alerts; one still open is closed by itself
  within about ten minutes, because nothing reports it any more.
- Nothing in the panel's database to undo: this change adds no table, column or settings row.

When this release is installed again, it respects that choice: Problems now says the table is
off and offers Turn on again; after the press the next step brings the table up to date.

### 11.6 What still holds, and what this table does not cover

**What a site can still do, or what still costs something:**

- **Hold a port of this server or of CelikPanel while that service restarts** (on Ubuntu 24.04,
  and wherever systemd lacks BPF): the service cannot start until it lets go. Over TCP it
  receives nothing from programs here (the port guard); the panel names a site whose programs
  listen on ports that are not theirs, but does not name the program that holds the port of a
  service that could not start (`sudo ss -ltnp` on the server does).
- **Answer clients outside this server on a free port** at or above the unprivileged start,
  through SYN cookies, while that port is flooded (always, with `tcp_syncookies` 2); with a
  lowered `ip_unprivileged_port_start`, below 1024 too. The server's firewall decides whether such
  a port is reachable from outside at all.
- **The cost of the socketless drop under a connection flood:** while a port is flooded, programs
  on this server that reach its service over TCP are refused too; its local socket file keeps
  working.
- **With `tcp_syncookies` 2:** a site's program on a free port that is not its own can receive
  what a program of this server sends first there (§11.1).
- **Hold a UDP port** (the guard is TCP only) and receive what is sent there; its answers to
  programs on this server are refused, except toward a client whose own port happens to be one of
  that site's ports, an exact entry for it, or in an `owner_any` range (never a closed port).
- **TCP Fast Open:** where the server's owner turned server-side Fast Open on, the data a client
  sends with its SYN reaches a listening program on a port that is not its own before the guard
  drops the handshake.
- **Try mailbox passwords on this server slowly**, four connections at a time. A sign-in
  connection opened while the table was gone and picked up afterwards from the server's side is
  not counted.
- **Fill the lists of refused attempts:** its attempts and every other site's are still refused,
  but other sites' ports are not listed until the list empties (within 24 hours); a line names the
  site holding most of it.
- **Keep many ports with listening programs:** while it holds them no new program can be given
  one of them, and a program whose port it holds cannot start; its line names the site.

**Flows opened while the table was gone** (a flush window, a firewall reload):

- Every service on the closed list below the local port range is refused in every state.
- A flow a site opened from one of its own ports toward a destination port **inside** the local
  port range (from 32768 by default: the runtime's program ports 30000–34999 where they overlap
  it, an owner's high port, a panel port chosen there) survives when connection tracking picked it
  up from the other side's packet, or where the packet is not validly tracked. Toward a destination
  below the range it is cut in every state.
- A site's own server flow that connection tracking picked up from the site's own packet first is
  cut once (with a reset), and the client connects again.

**Limits of particular servers:**

- **DNS at an address the product's DNS server holds is UDP only:** on such a server a site's
  large answers that need TCP fail; the cure is a resolver for the server in `/etc/resolv.conf`.
- **Loopback not tracked** (the server's owner turned connection tracking off there): a site's own
  UDP service cannot answer local clients, and the client's port may show in its line as a port
  it tried.
- **A local client that binds a source port below the local port range** and talks to a site's
  program gets no answer: the program's reply is refused, so the client is not refused at once
  but waits until its connection times out (about two minutes).
- **A lowered local port range:** closed ports at or above its start are closed in ordinary states
  only (its line says so); no owner entry opens one, and a panel port chosen there likewise stays
  closed in ordinary states.
- **The start of the local port range is read when the table is written.** After the server's
  owner **lowers** the range, a site's program that answers local clients can refuse some of them
  (about half of the web server's connections to it) until CelikPanel writes the table again: by
  itself within about five and a half minutes while the panel runs, at once with Try again, and not while the
  panel is stopped. After the owner **raises** it, nothing is cut.
- **Containers and virtual machines on this server** count as other servers.
- **A public address the provider maps one-to-one onto this server** and that is not on one of its
  interfaces counts as another server: a connection to it comes back through the provider and
  reaches only what this server offers to the outside.
- **Kernel settings** changed by the server's owner are followed within about five and a half
  minutes while the panel runs; without the panel the table stays as it was last written.
- **A boot unit masked before CelikPanel first wrote it** is not read as the owner's "off".

**What the records decide:**

- **A site recorded on a closed port** (a record from before the port rules of 20 November 2026,
  or the panel's port moved onto a stopped site's port) does not get that port: its program
  answers no one there, the web server included, and the panel names the site. The one exception
  is a Node.js site recorded on 1924 from before: it keeps that port, its own code reaches its own
  program, other sites do not, and the database tools' door stays closed while it is recorded.
- **A program that still runs as the shared web server account** is limited by neither the table
  nor the port guard until it is moved (its line says how).
- **A stale record:** a site whose removal from the Agent's record was lost keeps its entry until
  the next step drops it (a few minutes), and another site's start on that port is refused
  meanwhile with the port-taken line.
- **Two saves at the same moment that record one port for two sites:** the first keeps it; the
  other gets the port-taken line.
- **An unreadable record is rebuilt** from this server's file and units: the refused-start notes
  are lost (their lines come back with the next refusal), every port's 15-minute keep starts again
  from the rebuild (wider, never narrower: a port a site gave up can keep its entry for up to
  fifteen minutes more), and the lines the last step found come back with the next step. **If the
  record and the Agent's note that it wrote the boot unit are both lost**, the next panel start
  reads a disabled unit as not yet set up and turns the table on again, although the server's
  owner had turned it off; the owner turns it off again (§11.4).
- **An `owner_any` range** opens every port in it to every site, other sites' programs
  included, never a closed port (§11.3).
- **Shared PHP:** sites still in the shared PHP service are inside the table, but still see other
  customers' names and processes until they are moved into their own PHP service.
- **The SSH right:** an account given it runs uploaded programs in its sign-in sessions. They
  carry the site's three limits as a budget of their own beside the site's slice, not added to it
  (§9.6), but they are not the site's units: outside the units' narrow view and their system-call
  rules, never outside its reach.

**Not covered by this table:**

- **A proxy-type site whose target is a host name.** The web server (not a site's account)
  resolves the name at request time, so through such a site a customer can reach this server's own
  ports from loopback — the panel's sign-in past the administrator's address list, the spam
  filter's console, other sites' programs. This table cannot see it.
- The panel still treats 127.0.0.1 as inside the administrator's address list (the item above is
  how that is reached).
- An owner's own redirect from an **outside** address to a local service is judged as "outside"
  and passes.
- Unix sockets (MariaDB's, PostgreSQL's, the mail services'): their file modes decide, not this
  table. A site's own PostgreSQL role over the local socket and names other customers can list are
  not part of this table.
- **The shared PHP service's capabilities** (noted 10 December 2026). The shared PHP service is
  the distribution's own unit and keeps the set of capabilities the distribution gives it; the
  limits CelikPanel writes into a site's own units do not change it. The one test made there (the
  lab of 9 December 2026) was still judged by this table.
