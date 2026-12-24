package hostcmd

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// A helper is only advice. Someone will call exec directly six months from
// now, read err.Error(), and ship "exit status 1" to an operator again - that
// is exactly how R-053 and R-054 happened after R-046 had already been fixed.
// This file is the part that is not advice.
//
// What it can honestly detect is a source fact, not a semantic one: where a
// process is launched, where the hidden stderr is read, and whether a call
// site that repeats a command's own words wrote down why. It cannot prove that
// a failure was reported well. So it freezes the surface instead: every place
// that launches a privileged process is named here with a reason, and a new
// one fails this test until somebody adds it and says what it is for. That is
// a smaller claim than "no reason is ever discarded", and it is a claim that
// is actually true.
//
// Bir yardimci yalnizca ogutur. Alti ay sonra biri dogrudan exec cagirip
// err.Error() okuyacak ve operatore yine "exit status 1" gonderecek - R-053 ve
// R-054 tam olarak boyle oldu. Bu dosya ogut olmayan kisimdir. Durustce tespit
// edebildigi sey anlamsal degil kaynak duzeyinde bir olgudur; bu yuzden yuzeyi
// dondurur: ayricalikli bir surec baslatan her yer burada bir gerekceyle
// adlandirilir ve yenisi, biri ekleyip ne icin oldugunu yazana kadar bu testi
// dusurur.

// scannedTrees are the trees that run privileged commands on an operator's
// server. web/ is not Go, artifacts/ and .attic/ are frozen copies of older
// trees kept for evidence, and neither ships.
// scannedTrees, bir operatorun sunucusunda ayricalikli komut calistiran
// agaclardir.
var scannedTrees = []string{"cmd", "internal", "deploy"}

var skippedDirectories = map[string]bool{
	".git": true, "node_modules": true, "testdata": true, "vendor": true,
	"artifacts": true, ".attic": true, "web": true, ".worktrees": true,
}

// privilegedCommandAllowlist is the explicit, named list of places that launch
// a process directly instead of going through a launcher whose failures are
// read by this package. Each key is "<path>:<command>", where the command is
// the literal argv[0] when there is one, "<computed>" when the name is a
// variable - which is what a launcher looks like - and "<reference>" when
// exec.Command is taken as a function value rather than called.
//
// Each value says why. A reason of the "not yet" kind is debt, is written down
// as debt, and is the list a later change works from.
//
// privilegedCommandAllowlist, bir sureci dogrudan baslatan yerlerin acik ve
// adlandirilmis listesidir. Her deger nedenini soyler; "henuz" turunden bir
// gerekce borctur ve borc olarak yazilmistir.
var privilegedCommandAllowlist = map[string]string{
	"internal/dnspeerenrollowner/secondary_linux.go:/usr/bin/getent":             "local owner enrollment must distinguish the reserved account's absence (exit 2) from an unavailable lookup before useradd; fixed account and path, clean environment and 15-second deadline; no lookup output is exposed",
	"internal/dnspeerenrollowner/secondary_linux.go:<computed>":                  "explicit panel-independent owner enrollment uses only nativePath's fixed SSH/account/service utilities; 15-second deadline and clean environment; account data including shadow is never forwarded on failure, and callers preserve staged files with owner resume guidance; cannot depend on the remote Panel or Agent launcher",
	"cmd/recovery/dns_switch_pdns_fresh_version_v3_linux.go:/usr/bin/dpkg-query": "independent read-only recovery checks exact status and versions of two fixed PowerDNS packages under the recovery context; clean environment, no package changes or raw output forwarding; unknown or changed provenance keeps the target pending",
	"cmd/dns-kill-matrix-trigger/pdns_peer_v3_trial.go:systemctl":                "disposable exact-cell DNS fixture checks only named.service active state before the test request; the fixture marker and journal preflight reject non-fixture hosts, and this probe changes no service",
	"cmd/recovery/dns_bind_adoption_native_linux.go:<computed>":                  "independent owner recovery observes only trusted named-checkconf, rndc and ss paths for BIND adoption; each tool identity is checked before and after execution, environment is clean, deadline ten seconds and caller bounds output",
	"cmd/recovery/dns_switch_bind_native_linux.go:<computed>":                    "independent owner DNS inverse uses only /usr/bin/systemctl through validated native unit restore with a 15-second deadline and 4096-byte output bound; caller proves protected mask parent before mutation and reconciles saved DNS units",
	"internal/bindpeerinspector/native_linux.go:<computed>":                      "panel-independent BIND peer reader invokes fixed systemctl, ss, named-checkconf, rndc and dig read-only observations for a validated request; clean environment, four-second deadline and bounded output; uncertainty cannot authorize deletion",
	"internal/pdnspeerinspector/native_linux.go:<computed>":                      "panel-independent PowerDNS peer reader invokes fixed systemctl and ss read-only observations for an owner-authorized request; clean environment, four-second deadline and bounded output; uncertainty cannot authorize deletion",
	"internal/recoveryruntime/bind_source_support_linux.go:/proc/self/fd/3":      "independent BIND inverse capability probe executes only the pinned selected recovery image with a fixed command via inherited fd3; revalidates before and after, clean environment, five-second deadline, parent-death SIGKILL, bounded marker output and no DNS mutation",
	"cmd/agent/mail_enrollment_worker_linux.go:/proc/self/fd/3":                  "one-shot independent enrollment worker re-executes its own pinned image only; exact root owner tuple, clean environment, fixed release then host locks inherited as fd9/fd8, bounded process and parent-death SIGKILL; no general Agent/update dispatch",
	"cmd/agent/mail_store_copy.go:<computed>":                                    "mail copy, the mail store's one place (D-056): read-only /usr/bin/doveadm user, quota get, fetch hdr.message-id and mailbox status for one managed address with fixed arguments under the caller's deadline; clean environment and parent-death SIGKILL; only stdout is parsed, so the mail launcher's combined output cannot serve; a failure carries one stderr line bounded by boundedNativeDetail",
	"cmd/agent/mail_copy_rpc.go:<computed>":                                      "mail copy run: the mail store's copy command built by mail_store_copy.go (/usr/bin/doveadm sync -1 -R into one managed mailbox, its old-server side only through the read-only copy guard), no shell and no secret in its arguments, clean environment and parent-death SIGKILL; it runs up to six hours under the run's own context (Stop = SIGTERM, then kill after a grace time), which no launcher's fixed deadline allows; stderr bounded to 64 KiB and only its last line, the run's key removed, is kept",
	"cmd/agent/mail_store_search.go:<computed>":                                  "search inside messages, the mail store's one place (D-056): /usr/bin/doveadm -c <its own root-only settings file under the Agent state folder> index or fts flatcurve remove for one managed address with fixed arguments behind /usr/bin/nice -n 19, /usr/bin/ionice -c 3 and /usr/bin/prlimit --as; no shell and no secret in its arguments, clean environment and parent-death SIGKILL; one mailbox runs up to six hours under the run's own context (Stop = SIGTERM, then kill after a grace time), which no launcher's fixed deadline allows; stderr bounded to 64 KiB and only its last non-Info line is kept",
	"cmd/agent/mail_enrollment_native_linux.go:<computed>":                       "independent enrollment command adapter uses only trusted /usr/bin/systemctl, two fixed unit observations, daemon-reload and the renewal timer start/stop; durable reservation and inherited locks are checked by the composite executor, clean environment, ten-second deadline, parent-death SIGKILL, bounded output and classified same-operation guidance",
	"internal/firewallboot/native_linux.go:<computed>":                           "independent native boot consumer cannot require Agent; fixed trusted nft/systemctl/sshd paths and closed arguments, clean environment, 20-second operation deadline, bounded combined output and hostcmd.Reason failures; only the canonical owned nft table may be applied",
	// alpha.108: PostgreSQL clusters side by side.
	"cmd/agent/php_tool_binding.go:systemctl":                          "alpha.108 (Boston): read-only systemctl is-active of one versioned PHP-FPM unit whose version is validated first; 3-second deadline; only the first word of stdout is read and mapped to a known state, everything else is unknown; no failure text is forwarded",
	"cmd/agent/removal_traces.go:<computed>":                           "alpha.108 (D-038 §13): read-only ss (resolved with LookPath) with fixed flags to list connected local programs before a removal; bounded deadline; stdout is parsed for socket paths, ports and process names only, and a failure marks the source unread without forwarding its words",
	"cmd/agent/pg_exec_linux.go:<computed>":                            "PostgreSQL clients (psql, pg_dump, pg_restore, pg_dumpall) of the newest installed major under /usr/lib/postgresql, run directly as the cluster's own owner for peer authentication (the shared launchers cannot change credentials); fixed environment, own process group killed whole at its deadline, statements on stdin, stdout to a root-only file or a bounded buffer; a failure carries at most three bounded stderr lines and the role-definition script's failure carries none",
	"deploy/e2e/release-recovery/waltrace/fixture_child.go:<computed>": "disposable WAL feasibility child launches only its own executable with fixed --helper; output is captured by its parent tracer, not an installed service launcher",
	// alpha.118: launches that change credentials to the site's own account
	// (the shared launchers run as root) or run read-only at idle priority.
	// Recorded at integration; the items marked debt forward raw output.
	"cmd/agent/disk_usage_rpc.go:nice":        "alpha.118 disk limits: read-only du -s -x -B1 of one validated site folder at nice 19 / idle I/O class, one measurement at a time, 9-minute deadline; only the first number of stdout is read, a failure text is never forwarded",
	"cmd/agent/malware_scan.go:<reference>":   "alpha.118 malware scan: exec.CommandContext taken as a value so tests substitute the scanner; runs only the distribution's clamscan/clamdscan found in fixed directories, read-only over one document root, fixed environment, 2-hour deadline, stdout bounded at 16 MiB and parsed for FOUND lines, stderr bounded at 4 KiB",
	"cmd/agent/service_apps.go:<computed>":    "alpha.118 service apps: serviceAppRun is the package's seam for fixed root tools (node --version, python -I probe, systemd-run of the sandboxed install unit, ss -Htlnp, journalctl -u of the app's own unit) under the caller's deadline. Debt: not the tracked mutation launcher, and systemd-run's combined output is shown in the install step's failure",
	"cmd/agent/site_tool_step.go:systemd-run": "R3a: a site's tool step (a catalogue installer step, a WordPress tool) as the transient unit celiktool-<id>: argv built only by sitesandbox.ToolRunArgs (the php kind's sandbox, the site's slice, account and home), a fixed PATH/LC_ALL environment, the caller's deadline (the unit is killed and cleared when it ends, and by a site's deletion), stdin from the step, stdout and stderr bounded by the caller; the exit code is classified with systemd's own journal lines, no failure text of systemd-run is forwarded to a customer",
	// 23 Dec 2026: the remote copy of the mail copies, the engine's one place (D-056).
	"cmd/agent/mail_engine_restic_linux.go:<computed>":         "remote copy of a mailbox: /usr/bin/systemd-run of restic as the transient unit celikpanel-mail-engine-<id>, no network, only its own cache, the copy (read-only) and the panel's socket inside; fixed argument lists built in this file, fixed PATH/LC_ALL environment, the passphrase only on standard input, the job's deadline and the unit's own; cancelling stops the unit; stdout is streamed to a reader with bounds, stderr keeps its last bytes and only the engine's own error words reach the administrator, cut to a length",
	"cmd/agent/mail_engine_restic_linux.go:/usr/bin/systemctl": "stops only the units celikpanel-mail-engine-* this file starts, when a job is cancelled (its own context is over, so no job's launcher can carry it) and at the Agent's start; 35-second deadline; no output is read",
	// alpha.119: the site sandbox and runtime apps. Recorded at integration.
	"internal/sitesandbox/probe.go:<computed>":                    "alpha.119 site sandbox: HostRunner is the Agent's read-only probe seam (systemctl --version, nft --check -f - of the egress table, nft list of its chain, set and counter) under the caller's deadline; nothing is applied. Debt: the Agent's own environment is inherited and the combined output is returned",
	"internal/sandboxbind/main_linux.go:<computed>":               "alpha.119 sandbox helper (a static copy of the Agent run by the bind unit and by a sandboxed unit's ExecStartPre=+/ExecStopPost=-+): runs only /usr/bin/systemctl show <unit> --property=User,BindPaths and nft -f/add element/delete element on the egress table, after os.Clearenv, with a fixed PATH/LC_ALL environment, \"/\" as working folder and a one-minute deadline, so a unit's customer-set environment never reaches a root program",
	"deploy/e2e/sandbox-escape/probes/goprobe/main.go:<computed>": "alpha.119 escape-test kit: the probe runs INSIDE a sandboxed unit as the site's account and tries forbidden launches (sh, python3, ld.so, setuid tools) to prove they fail; lab-only, never installed or run by the Panel or Agent",
	// Independent recovery cannot depend on the Agent mutation launcher or RPC.
	// These commands only observe fixed local identities; arbitrary child output
	// is deliberately not forwarded as operator-visible recovery evidence.
	"cmd/recovery/compatibility_linux.go:<computed>":                         "runs only the selected hash-verified kit's named offline readers before quiescence under the inherited native release lock; closed mode, clean environment, no Agent startup; reader output may contain private state so failure is a typed unavailable compatibility result",
	"internal/recoveryruntime/promotion_linux.go:<computed>":                 "runs only the target hash-verified kit's fixed offline checker tuples under the native release lock with no application transaction; closed modes, clean environment, 45-second per-reader deadline and revalidation before and after; private reader output is discarded and failure remains a typed unsupported compatibility result",
	"internal/recoverycheckpoint/publish_linux.go:/usr/bin/systemctl":        "read-only fixed recovery-unit identity probe with a two-second deadline; parsed properties corroborate the checkpoint and cannot authorize recovery; unavailable output remains unavailable",
	"internal/recoverypublication/publication_linux.go:/usr/bin/systemctl":   "read-only fixed coordinator-state proof inside the independent publication boundary; native transaction lock and exact properties are checked before filesystem mutation; no service start/stop or raw output forwarding",
	"internal/bindroot/package_linux.go:<computed>":                          "read-only package ownership probe for a closed set of trusted BIND package executables; clean environment, bounded output and deadline; no package mutation",
	"internal/pdnsvendor/vendor_linux.go:<computed>":                         "read-only dpkg ownership probe for the fixed PowerDNS unit path after identity validation; clean environment, bounded output and deadline; no package mutation",
	"internal/dnsenginerecovery/cgroup_linux.go:/usr/bin/systemctl":          "independent read-only cgroup identity probe for fixed DNS units and properties; bounded output and deadline; no unit mutation",
	"internal/dnsenginerecovery/listener_linux.go:<computed>":                "independent read-only port 53 listener probe using fixed ss arguments; bounded output and deadline; no listener mutation",
	"internal/dnsenginerecovery/native_units_linux.go:/usr/bin/systemctl":    "independent read-only native DNS unit state probe for allowlisted names and properties; bounded output and deadline; no unit mutation",
	"internal/dnsenginerecovery/pdns_runtime_linux.go:/usr/bin/systemctl":    "independent read-only PowerDNS runtime probe for fixed units and properties; bounded output and deadline; no unit mutation",
	"internal/dnsenginerecovery/vendor_identity_linux.go:/usr/bin/systemctl": "independent read-only DNS vendor unit identity probe for fixed names and properties; bounded output and deadline; no unit mutation",
	"internal/dnsenginerecovery/vendor_runtime_linux.go:/usr/bin/systemctl":  "independent read-only BIND runtime probe for fixed units and properties; bounded output and deadline; no unit mutation",

	// This independent recovery action also publishes/restores a database; it
	// cannot use the unavailable Agent launcher. Its checker emits bounded local
	// diagnostics directly to stderr, and the parent adds same-operation guidance.
	// Bağımsız kurtarma yalnız sabit veritabanı eylemlerini yürütür; Agent'a
	// bağımlı değildir. Hata aynı işlemin korunması ve kurtarılmasıyla açıklanır.
	"cmd/recovery/database_entry_linux.go:<computed>": "runs only the selected hash-verified panel-checker with one of four fixed database actions and an existing snapshot; clean environment, inherited native FD9 lock, stopped-writer and authority checks inside checker, three-minute deadline and parent-death SIGKILL; bounded stdout is an exact work path or empty, local checker stderr is preserved and failure adds owner guidance without a duplicate mutation",

	// The launchers. A direct exec here is the point of the file: each one
	// exists for a reason the others do not share, which is why this package
	// is a failure value and not a runner.
	// Calistiricilar. Buradaki dogrudan exec, dosyanin varlik nedenidir.
	"cmd/agent/mutation_command.go:<computed>":                         "the agent's tracked launcher: this is the exec the durable service mutation ledger owns, so a lost lease can kill the child",
	"cmd/agent/service_mutation_supervisor_linux.go:<computed>":        "the supervisor that re-executes the agent as its own mutation worker; it is the process boundary the ledger is built on",
	"cmd/agent/system_update_worker_linux.go:<computed>":               "the update worker's launcher, which must survive the panel it is replacing",
	"cmd/agent/mail_command.go:<computed>":                             "the mail launcher: gives a dispatched net/rpc handler an agent-owned deadline, which no shared runner could supply",
	"cmd/agent/panel_cert_command.go:<computed>":                       "the certificate launcher, with its own much longer deadline for certbot",
	"cmd/agent/backup_db.go:<reference>":                               "exec.CommandContext taken as a value so a test can substitute the launcher; the backup path's own seam",
	"cmd/panel/service_operation_services_stopped_linux.go:<computed>": "the panel's own systemd probe, which runs in the panel process and has no agent ledger to attach to",
	"internal/services/nginx_command.go:<computed>":                    "the nginx launcher: an agent-owned deadline for validation and reload",
	"internal/binddns/filesystem.go:<computed>":                        "the BIND launcher, in a package that cannot import cmd/agent",
	"internal/hostplatform/detect_linux.go:<computed>":                 "the platform probe's launcher; it runs before anything is installed",
	"internal/systemsqlite/owner_worker_linux.go:/proc/self/exe":       "re-executes this binary as the SQLite owner worker; not a host tool at all",

	// Read-only probes. A failure here means "this tool is not installed" or
	// "this setting is not set", the answer is the output, and there is no
	// operator instruction beyond what the caller already gives.
	// Salt-okunur yoklamalar. Buradaki basarisizlik "bu arac kurulu degil"
	// demektir; yanit ciktinin kendisidir.
	"cmd/agent/ssl_rpc.go:which":                      "presence probe for certbot",
	"cmd/agent/system_check_rpc.go:which":             "presence probes for nginx, apache, mysql, psql and php",
	"cmd/agent/runtime_rpc.go:node":                   "reads the installed node version",
	"cmd/agent/instance_rpc.go:node":                  "reads the installed node version",
	"cmd/agent/mail_rpc.go:doveconf":                  "reads a dovecot setting",
	"cmd/agent/mail_health_rpc.go:postconf":           "reads a postfix setting",
	"cmd/agent/smtp_server.go:postconf":               "reads which addresses mail leaves from (postconf -x -h of three fixed setting names, 5-second deadline); a failure answers no address and nothing of the output is forwarded",
	"cmd/agent/mail_stack_rpc.go:postconf":            "reads postfix settings",
	"cmd/agent/introspect_rpc.go:postqueue":           "reads the mail queue",
	"cmd/agent/introspect_rpc.go:doveadm":             "reads dovecot state",
	"cmd/agent/introspect_rpc.go:nginx":               "reads the nginx configuration test result",
	"cmd/agent/service_journal_rpc.go:journalctl":     "reads a unit's log for the operator, who is shown it whole",
	"cmd/agent/app_rpc.go:journalctl":                 "reads an application's log for the operator",
	"cmd/agent/usage_rpc.go:du":                       "measures a home directory",
	"cmd/agent/instance_rpc.go:du":                    "measures a home directory",
	"cmd/agent/vpn_rpc.go:ip":                         "reads the default route",
	"internal/services/service_scanner.go:systemctl":  "reads a unit's ExecStart",
	"internal/services/php_manager.go:<computed>":     "reads or lists PHP extensions",
	"internal/services/user_manager.go:id":            "asks whether a system user exists",
	"cmd/agent/instance_rpc.go:<computed>":            "reads a runtime binary's version string",
	"cmd/agent/package_versions_runner.go:<computed>": "the installed package version read (alpha.97, D-036): only the host profile's verified dpkg-query or pacman, fixed read-only argv, fixed environment (LC_ALL=C, fixed PATH), its own process group killed at the 10-second deadline or the moment its output passes the 8 MiB ceiling (the tracked launcher keeps writing past its limit), standard error discarded and never returned",

	// Privileged mutations that are not read through this package yet. Each
	// one is the same shape the three fixes found, and each is written down as
	// debt rather than quietly allowed.
	// Bu paket uzerinden okunmayan ayricalikli mutasyonlar. Her biri borctur.
	"cmd/agent/database_rpc.go:sudo":                "psql as the postgres role; its failures ARE read through hostcmd.Fail, but the launch is still direct - it predates the tracked launcher",
	"cmd/agent/pg_public_access.go:sudo":            "psql as the postgres role for closing old PostgreSQL databases to other accounts (alpha.143 second review, B1): pgAdminPSQLArgsFor's fixed options and named client, CelikPanel's own statements on stdin, its own process group ended at a deadline; only the server's ERROR lines are kept (bounded) as a quoted detail - the shared launchers cannot give it a process group and a cancel signal",
	"cmd/agent/database_remote_host.go:<computed>":  "alpha.129 remote database access (docs/DATABASE-REMOTE-ACCESS.md): nft at its resolved path, systemctl and fail2ban-client with fixed arguments the Agent chooses, no shell, 30-second deadline; a failure forwards at most the first line of the tool's own output (filter, unit and jail messages, never a password) - not yet through hostcmd.Fail, debt",
	"cmd/agent/database_remote_linux.go:<computed>": "alpha.129 remote database access: the MariaDB client (mariadb, else mysql) as root over the socket, statement on stdin, 30-second deadline, bounded stdout and stderr; a failure keeps only the first stderr line cut before \" near \" (which can quote a password hash) - not yet through hostcmd.Fail, debt",
	"cmd/agent/database_rpc.go:<computed>":          "the MariaDB client (alpha.129: mariadb resolved with LookPath, mysql as the fallback - MariaDB 11+ prints a deprecation line for the old name); the caller replaces each failure with a fixed sentence of its own, so no client text escapes, but no reason survives either - debt",
	"cmd/agent/vpn_rpc.go:wg":                       "reads the live WireGuard interface; its dump carries private keys, so its failure must never be forwarded - debt tracked with R-055",
	"cmd/agent/cron_rpc.go:crontab":                 "reads and writes a user crontab; a failed read is read through hostcmd.Stderr, logged and answered as the fixed unknown state, with only the exact no-crontab answer accepted as empty; the write's failure still returns the command's own line, which the Panel logs and masks - debt",
	"cmd/agent/site_tasks_move.go:crontab":          "S4 R2b: crontab -u <user> -r (LC_ALL=C), the one launch of cronRemoveCrontab: empties a site crontab after its tasks became timers, and removes a deleted site account's crontab while the account still exists (site_delete_cleanup.go); the exact no-crontab answer counts as nothing to remove, the refusal for an account /etc/cron.allow leaves out sends a deletion to remove the spool file by path, and any other answer is one line bounded to 220 characters in the typed failure the Panel keeps",
	"cmd/agent/site_tasks.go:journalctl":            "S4 R2b: read-only journalctl of one task run's own lines (_SYSTEMD_INVOCATION_ID read from systemd, -o cat, at most 10 lines, 10-second deadline, LC_ALL=C); each line is bounded to 300 bytes and shown on that site's Scheduled tasks screen only; a failure shows no output and forwards nothing",
	"cmd/agent/host_platform_rpc.go:journalctl":     "alpha.151 boot ordering: read-only journalctl -b -q --no-pager -o cat -p warning _PID=1 + _TRANSPORT=kernel SYSLOG_IDENTIFIER=systemd SYSLOG_PID=1 (PID 1's own lines, and the kernel transport's copy of what PID 1 wrote to /dev/kmsg before journald ran; neither can be written by an unprivileged user), only while HostPlatform already refuses because systemd reports the host as starting; 3-second deadline, at most 256 KiB of stdout read (the shared launchers read all of it), stderr not read; only systemd's \"Job <unit>/start deleted to break ordering cycle\" lines are parsed, into unit names safe in a shell command (at most four); a failure names nothing and the refusal stays as it was",
	"cmd/agent/sandbox_probe.go:/usr/sbin/nft":      "S4 R2b: nft -f of the SMTP block's own fixed file (an empty environment) right after the Agent rewrote it, so a changed rule set reaches the running table; the load is atomic and keeps the set's members; its failure is returned with nft's own line to the Agent's caller and logged",
	"cmd/agent/site_reach.go:/usr/sbin/nft":         "R4a reach table: nft with fixed argument forms only - --check -f and -f of its own fixed file or the owner's fixed file, -f - with element lines CelikPanel rendered from numbers, list chain/set of its own table - an empty environment and a one-minute deadline; each load is atomic; a failure is reduced to nft's first line (sitesandbox.NFTFirstLine), which names the file and line and carries no secret, and is shown to the administrator in Problems now and logged",
	"cmd/agent/site_tasks_mail.go:postconf":         "S4 R2b fix round: read-only postconf -M, -P and -F (fixed flags, fixed PATH/LC_ALL environment, 10-second deadline) to decide whether 465/587 are CelikPanel's own submission entries before the SMTP block lets sites reach them; a failure counts as not CelikPanel's (the exception is not written) and nothing of the output is forwarded",
	"cmd/agent/hosting_layout.go:chown":             "sets ownership of a new hosting tree - debt",
	"cmd/agent/ssl_rpc.go:certbot":                  "issues certificates; failures go through certbotFirstError, which reads the output but only from stdout - debt",
	"cmd/agent/mail_rpc.go:doveadm":                 "creates mail credentials; its stdin carries a password - debt",
	"cmd/agent/mail_policy_rpc.go:postconf":         "reads and writes postfix policy; every failure is read through hostcmd.Diagnostic into the Agent log and answered with a fixed sentence and code, never the command's words - launch is still direct, debt. The reload after a write no longer launches anything from this file (10 Oct 2026): postfix check, postfix status, postfix reload and postconf -h queue_directory run through the mail launcher (mail_command.go) from mail_service_verify.go",
	"cmd/agent/mail_stack_rpc.go:systemctl":         "reads and drives mail units - debt",
	"cmd/agent/app_rpc.go:systemctl":                "drives an application's unit - debt",
	"cmd/agent/instance_rpc.go:systemctl":           "drives an instance's unit - debt",
	"cmd/agent/introspect_rpc.go:systemctl":         "drives units from the introspection RPC - debt",
	"cmd/agent/introspect_rpc.go:postsuper":         "deletes queued mail - debt",
	"cmd/membership/site.go:<computed>":             "no privileged command and nothing of the panel's: the program of the project's own website, hosted as one site's program under that site's account, starts its own running file (os.Executable) again for its two parts, with fixed arguments (serve, form) and an environment built for each; both live as long as it does and write their log lines straight to its own standard error, so no failure is hidden: how each ended is logged and it is started again; the panel's launchers belong to the panel and the Agent, which this program is no part of",
	"cmd/agent/introspect_rpc.go:fail2ban-client":   "unbans an address - debt",
	"cmd/agent/main.go:<computed>":                  "the legacy configuration validator's runner, which predates every launcher above - debt",
	// The database configuration editor (9 Oct 2026). Each of these needs what
	// the tracked launcher does not give: the program's standard error apart
	// from its output, its exit status apart from a failure to start, a chosen
	// working directory and an environment without PGDATA or a locale.
	// Veritabani yapilandirma duzenleyicisi (9 Eki 2026).
	"cmd/agent/db_config.go:<computed>":              "runs the installed postgres (-C first, the read-only form it allows root) or mariadbd (--help --verbose with a private empty data directory) on a copy of the new file; fixed arguments, 30-second deadline, no shell; one line of its standard error is shown to the administrator who wrote the file, with the copy's name replaced, password assignments blanked and 300 characters at most",
	"cmd/agent/db_config.go:systemctl":               "reads LoadState and ActiveState of the one unit that owns the file (systemctl show, 10-second deadline); changes nothing and none of its output leaves the Agent",
	"cmd/agent/site_slices_move.go:systemctl":        "S4 R2a third fix round: systemctl restart of one site program (its name checked against the site unit pattern) during the administrator's move into the site's limits and its put-back, with a deadline of the program's start wait (20-300 s) so the unit's own start timeout never holds the move longer; fixed arguments, no shell; a failure is the step's detail in the administrator's answer",
	"cmd/agent/db_config.go:journalctl":              "after a reload that failed, reads the unit's last 40 journal lines since the reload began to find the first line that names a failure; that one line is blanked of password assignments and bounded to 300 characters",
	"cmd/agent/mail_outgoing_activity.go:journalctl": "read-only outgoing mail activity (alpha.128, G1): streams Postfix's submission/smtps and qmgr journal lines since a time at most eight days back, with fixed arguments under a 45-second deadline and line/bucket caps (the same streaming need as the passwordless report); only per-mailbox hourly counts leave the Agent, and a failure is one stderr line bounded by boundedNativeDetail",
	"cmd/agent/database_tools.go:sudo":               "database tools (alpha.128, G7): psql as the postgres account over the local socket for the size, tables and connection reads of one database, a fixed statement on stdin, the cluster's own port when it has one; 60-second deadline; a failure is answered as one line bounded to 300 characters, never as the database's data",
	"cmd/agent/database_tools.go:<computed>":         "database tools (alpha.128, G7): the distribution's mariadb/mysql client found on PATH, run once with --no-defaults --sandbox --version to learn whether it can refuse system commands (10-second deadline, nothing read or written), and mariadb-check/mysqlcheck with --check or --repair on one named database over the local socket (the load deadline); the report is parsed into table problems",
	// R4c3 (17 December 2026): the one place that starts a process with a
	// site's account outside a unit. It replaces the five launches of the
	// database import, the application catalogue, the runtime and service
	// apps and the earlier-form WordPress tools.
	"cmd/agent/site_account_exec_linux.go:<computed>": "R4c3: the Agent's own running program (/proc/self/exe as sandbox-helper run-as-site, never a file on disk) with argv built only by sandboxbind.RunAsSiteArgs (uid >= 1000 and not nobody, gid not root, clean absolute folder and program, strict -- parsing); the step makes the three hiding roots mount points of their own shared in groups of their own (the views' root only when wanted), takes a mount namespace of its own with slave propagation, detaches them, checks its own table and runs nothing if anything is left, then becomes the site's uid and primary group with no supplementary groups and no capabilities and execs the command; the caller's fixed environment, stdin, bounded output and deadline; parent-death SIGKILL, and for the import, the catalogue and WordPress its own process group killed whole on cancel; the shared launchers cannot change credentials",

	"cmd/agent/database_password_check_linux.go:<computed>": "Enter current password (14 December 2026): the MariaDB client (--no-defaults, --sandbox where it has it, the socket, SELECT CURRENT_USER() on stdin) runs as the panel's own service account (uid 1-999, group not root, no supplementary groups), so no hosted program can read the tried password in MYSQL_PWD; minimal environment, \"/\" as working folder, its own process group killed at the check's deadline, parent-death SIGKILL; the shared launchers cannot change credentials. The first 64 KiB of its output are read only for the account that answered and fixed error numbers, and only an outcome name leaves the Agent",

	"cmd/agent/ip_addresses.go:ip":                      "the server's IP addresses (alpha.128, G14, read only): iproute2's ip -j addr show with fixed arguments under the caller's deadline; only global addresses with interface, family and prefix leave the Agent, and nothing is changed",
	"cmd/agent/server_reboot_linux.go:<computed>":       "server restart (alpha.128 ops, G29): the verified systemctl (resolveVerifiedSystemctlExecutable) with the fixed argument reboot, under the host mutation lock with the ledger and the package manager proved idle; systemctl only queues the job and returns within a 30-second deadline; a failure is one line bounded to 300 characters",
	"cmd/agent/mail_delivery_lookup.go:journalctl":      "read-only mail delivery lookup (alpha.128, G9): streams Postfix's journal lines of at most seven days with fixed arguments under a 45-second deadline and line/entry caps; only the asked domain's own messages leave the Agent (the scan filters by domain), and a failure is one stderr line bounded by boundedNativeDetail",
	"cmd/agent/mail_passwordless.go:journalctl":         "read-only report of mail sent without a password (D-046 phase 1): streams Postfix's own journal lines of the last 30 days with fixed arguments under a 45-second deadline and line/group caps, which a launcher that buffers the whole output cannot do; only counts per Unix account and sender domain leave the Agent, and a failure is one stderr line bounded by boundedNativeDetail",
	"cmd/agent/mail_passwordless.go:<computed>":         "read-only state of mail without a password for the Postfix page (D-046 phase 2): runs only postconf with fixed read flags (-h mail_version, -n -h / -x -h of two fixed setting names) under a 10-second deadline; nothing is written (the closing itself runs through serviceMutationCommand in mail_stack_rpc.go), and an unreadable value is reported as the failed state with a bounded detail",
	"cmd/agent/account_mail_send.go:<computed>":         "the panel's own account mail after passwordless mail is closed (D-046 phase 2): the distribution's sendmail (one of three fixed paths) as root with fixed arguments -i -f <from> -- <to>, both addresses validated as one plain address and never starting with '-'; message on stdin, at most 512 KiB, 30-second deadline; a failure is one line bounded by boundedNativeDetail. The mail launcher has no stdin, and the panel cannot run the setgid sendmail itself (NoNewPrivileges)",
	"cmd/agent/db_config.go:sudo":                       "psql as the postgres account over the local socket with two fixed read-only statements (pg_hba_file_rules, pg_file_settings and pending_restart); 15-second deadline; a failure is logged through hostcmd.Stderr and answered as \"not checked\", and one bounded line of the server's own verdict about the file is shown",
	"cmd/agent/cpmove_rpc.go:<computed>":                "account transfer archives - debt",
	"cmd/agent/dnssec_rpc.go:<computed>":                "pdnsutil, whose failures the DNS paths read themselves - debt",
	"internal/services/config_validation.go:<computed>": "validates a service configuration file - debt",
	"internal/services/config_validation.go:systemctl":  "restarts mariadb after a validated write - debt",
	"internal/services/mariadb_driver.go:mysql":         "the MariaDB client; its failure IS read, by WrapDatabaseEngineFailure, but it writes its own defaults-extra-file and so keeps its own launcher",
	"internal/services/php_utils.go:systemctl":          "reloads a PHP-FPM pool - debt",
	// set12 cell RP1 (2026-10-11): what follows a put-back of a site file.
	"internal/services/site_file_service.go:systemctl": "reads whether a site file's service runs (systemctl is-active, 5-second deadline) before a write and after a put-back; changes nothing; only its one-word state is read, mapped to true/false/unknown",
	"cmd/agent/app_rpc.go:<computed>":                  "systemd-analyze verify on a put-back application unit before the application is restarted (15-second deadline, read-only); its first line is shown to the administrator; absent systemd-analyze means no restart, said as such",
	"internal/services/user_manager.go:groupadd":       "creates the site users' system group (alpha.117 file access, -r -f: no change when it exists) - debt",
	"internal/services/user_manager.go:useradd":        "creates a system user - debt",
	"internal/services/user_manager.go:userdel":        "deletes a system user - debt",
	"internal/services/user_manager.go:chown":          "sets ownership of a user's tree - debt",
	"internal/systemd/manager.go:systemctl":            "the systemd manager - debt",
	"internal/systemd/state.go:systemctl":              "reads and sets unit state - debt",

	// Database tool, slice S1 (docs/DBMANAGER-JOIN-DESIGN.md §D.3 and §D.4).
	"cmd/agent/dbmanager_probe.go:systemd-run": "S1 address-rule probe: two transient units (celikpanel-dbm-probe-<random>.service, --wait --collect) of one fixed bash text built only by sitesandbox.DBManagerProbeScript and fixed properties from DBManagerProbeProperties, under the tool lock at Install and Render; fixed LC_ALL/PATH environment, 30-second deadline per run; a failure is read through hostcmd.Fail and only its cause is kept in the probe's evidence, which can only make the verdict unknown",
	"cmd/agent/dbmanager_units.go:<computed>":  "S1 Prepare: read-only my_print_defaults --mysqld (resolved with LookPath) to find MariaDB's configured socket; fixed LC_ALL/PATH environment, 10-second deadline; only --socket= lines of stdout are read, a failure is read through hostcmd.Fail and answered as the engine being unreadable",
}

// stderrReaderAllowlist names every file allowed to touch the stderr os/exec
// hides inside *exec.ExitError. There is one reader and one writer, and the
// writer has to be named too: the tracked runner fills the field precisely so
// the reader can find it.
//
// stderrReaderAllowlist, os/exec'in *exec.ExitError icinde sakladigi stderr'e
// dokunabilecek her dosyayi adlandirir: bir okuyucu ve bir yazici.
var stderrReaderAllowlist = map[string]string{
	"internal/hostcmd/hostcmd.go":          "the reader: hostcmd.Stderr, which is the whole point of this package",
	"cmd/agent/service_mutation_worker.go": "the writer: the tracked runner copies the child's stderr into the exit error so the reader above can find it",
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	directory, err := os.Getwd()
	if err != nil {
		t.Fatalf("working directory: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(directory, "go.mod")); err == nil {
			return directory
		}
		parent := filepath.Dir(directory)
		if parent == directory {
			t.Fatal("no go.mod above the test's working directory")
		}
		directory = parent
	}
}

type sourceFile struct {
	relativePath string
	file         *ast.File
	fileSet      *token.FileSet
}

func releaseSourceFiles(t *testing.T, root string) []sourceFile {
	t.Helper()
	var files []sourceFile
	for _, tree := range scannedTrees {
		base := filepath.Join(root, tree)
		if _, err := os.Stat(base); err != nil {
			continue
		}
		walkErr := filepath.WalkDir(base, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				if skippedDirectories[entry.Name()] {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			fileSet := token.NewFileSet()
			parsed, parseErr := parser.ParseFile(fileSet, path, nil, 0)
			if parseErr != nil {
				return parseErr
			}
			relative, relErr := filepath.Rel(root, path)
			if relErr != nil {
				return relErr
			}
			files = append(files, sourceFile{
				relativePath: filepath.ToSlash(relative),
				file:         parsed,
				fileSet:      fileSet,
			})
			return nil
		})
		if walkErr != nil {
			t.Fatalf("walk %s: %v", tree, walkErr)
		}
	}
	if len(files) == 0 {
		t.Fatal("the guard scanned nothing, which would make it pass by accident")
	}
	return files
}

// execImportName reports the local name os/exec is imported under, if it is.
// execImportName, os/exec'in hangi yerel adla ice aktarildigini bildirir.
func execImportName(file *ast.File) string {
	for _, imported := range file.Imports {
		path, err := strconv.Unquote(imported.Path.Value)
		if err != nil || path != "os/exec" {
			continue
		}
		if imported.Name != nil {
			return imported.Name.Name
		}
		return "exec"
	}
	return ""
}

func stringLiteral(expression ast.Expr) (string, bool) {
	literal, ok := expression.(*ast.BasicLit)
	if !ok || literal.Kind != token.STRING {
		return "", false
	}
	value, err := strconv.Unquote(literal.Value)
	if err != nil {
		return "", false
	}
	return value, true
}

// TestEveryPrivilegedLaunchIsNamedAndJustified is the guard. It fails when a
// process is launched from a place this list does not name.
//
// TestEveryPrivilegedLaunchIsNamedAndJustified muhafizdir.
func TestEveryPrivilegedLaunchIsNamedAndJustified(t *testing.T) {
	root := repositoryRoot(t)
	found := map[string]bool{}

	for _, source := range releaseSourceFiles(t, root) {
		alias := execImportName(source.file)
		if alias == "" {
			continue
		}
		ast.Inspect(source.file, func(node ast.Node) bool {
			selector, ok := node.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			receiver, ok := selector.X.(*ast.Ident)
			if !ok || receiver.Name != alias {
				return true
			}
			nameArgument := -1
			switch selector.Sel.Name {
			case "Command":
				nameArgument = 0
			case "CommandContext":
				nameArgument = 1
			default:
				return true
			}
			// A call names its command; a bare reference hands the launcher
			// itself to somebody else, which is a launch too.
			// Bir cagri komutunu adlandirir; ciplak bir referans ise
			// calistiricinin kendisini baskasina verir.
			command := "<reference>"
			if call := enclosingCall(source.file, selector); call != nil {
				command = "<computed>"
				if nameArgument < len(call.Args) {
					if literal, ok := stringLiteral(call.Args[nameArgument]); ok {
						command = literal
					}
				}
			}
			found[source.relativePath+":"+command] = true
			return true
		})
	}

	var unnamed []string
	for key := range found {
		if _, ok := privilegedCommandAllowlist[key]; !ok {
			unnamed = append(unnamed, key)
		}
	}
	sort.Strings(unnamed)
	if len(unnamed) > 0 {
		t.Fatalf("these launch a process from a place nothing accounts for:\n  %s\n\n"+
			"Run it through the launcher its package already has, and read its failure with "+
			"hostcmd.Fail (safe) or hostcmd.FailVerbatim (which makes you say why the words "+
			"may be repeated). If it genuinely cannot use either, add it to "+
			"privilegedCommandAllowlist in this file with the reason.",
			strings.Join(unnamed, "\n  "))
	}

	var stale []string
	for key := range privilegedCommandAllowlist {
		if !found[key] {
			stale = append(stale, key)
		}
	}
	sort.Strings(stale)
	if len(stale) > 0 {
		t.Fatalf("privilegedCommandAllowlist names launches that are no longer there; "+
			"delete them so the list keeps meaning something:\n  %s",
			strings.Join(stale, "\n  "))
	}
}

// enclosingCall returns the call expression a selector is the function of.
// enclosingCall, bir seciciyi islevi olarak kullanan cagriyi dondurur.
func enclosingCall(file *ast.File, selector *ast.SelectorExpr) *ast.CallExpr {
	var found *ast.CallExpr
	ast.Inspect(file, func(node ast.Node) bool {
		if found != nil {
			return false
		}
		call, ok := node.(*ast.CallExpr)
		if ok && call.Fun == ast.Expr(selector) {
			found = call
			return false
		}
		return true
	})
	return found
}

// TestTheHiddenStderrIsReadInOnePlace: R-054's whole lesson was that os/exec
// hides a command's explanation inside the exit error. A second reader of that
// field is a second copy of this package's reason to exist, and copies stop
// being maintained - which is how the same defect reached three paths.
//
// TestTheHiddenStderrIsReadInOnePlace: R-054'un dersi, os/exec'in bir komutun
// aciklamasini cikis hatasi icinde sakladigiydi. O alanin ikinci bir okuyucusu
// bu paketin varlik nedeninin ikinci bir kopyasidir.
func TestTheHiddenStderrIsReadInOnePlace(t *testing.T) {
	root := repositoryRoot(t)
	var offenders []string

	for _, source := range releaseSourceFiles(t, root) {
		alias := execImportName(source.file)
		if alias == "" {
			continue
		}
		exitErrorNames := map[string]bool{}
		ast.Inspect(source.file, func(node ast.Node) bool {
			star, ok := node.(*ast.StarExpr)
			if !ok {
				return true
			}
			selector, ok := star.X.(*ast.SelectorExpr)
			if !ok || selector.Sel.Name != "ExitError" {
				return true
			}
			receiver, ok := selector.X.(*ast.Ident)
			if !ok || receiver.Name != alias {
				return true
			}
			// The name bound to this type in the declaration that owns it.
			// Bu turu sahiplenen bildirimde ona baglanan ad.
			for _, name := range declaredNames(source.file, star) {
				exitErrorNames[name] = true
			}
			return true
		})
		if len(exitErrorNames) == 0 {
			continue
		}
		ast.Inspect(source.file, func(node ast.Node) bool {
			selector, ok := node.(*ast.SelectorExpr)
			if !ok || selector.Sel.Name != "Stderr" {
				return true
			}
			receiver, ok := selector.X.(*ast.Ident)
			if !ok || !exitErrorNames[receiver.Name] {
				return true
			}
			if _, allowed := stderrReaderAllowlist[source.relativePath]; allowed {
				return true
			}
			offenders = append(offenders,
				source.relativePath+":"+strconv.Itoa(source.fileSet.Position(selector.Pos()).Line))
			return true
		})
	}

	sort.Strings(offenders)
	if len(offenders) > 0 {
		t.Fatalf("these touch the stderr os/exec hides inside *exec.ExitError:\n  %s\n\n"+
			"Read it through hostcmd.Stderr, hostcmd.Diagnostic or hostcmd.Reason instead, "+
			"so the recovery has one home. If this really is a second home, name it in "+
			"stderrReaderAllowlist with the reason.",
			strings.Join(offenders, "\n  "))
	}

	for path := range stderrReaderAllowlist {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(path))); err != nil {
			t.Fatalf("stderrReaderAllowlist names %s, which is not there: %v", path, err)
		}
	}
}

// declaredNames finds the identifiers a var declaration binds to a type.
// declaredNames, bir var bildiriminin bir ture bagladigi tanimlayicilari bulur.
func declaredNames(file *ast.File, typeExpression ast.Expr) []string {
	var names []string
	ast.Inspect(file, func(node ast.Node) bool {
		spec, ok := node.(*ast.ValueSpec)
		if !ok || spec.Type != typeExpression {
			return true
		}
		for _, name := range spec.Names {
			names = append(names, name.Name)
		}
		return true
	})
	return names
}

// TestRepeatingACommandsOwnWordsAlwaysStatesWhy: the raw-forwarding path is
// the one that has to be asked for, and asking means saying why. A call site
// that passes an empty reason has not asked; it has only typed. hostcmd fails
// that closed at run time, and this fails it at build time, where it is
// cheaper to notice.
//
// TestRepeatingACommandsOwnWordsAlwaysStatesWhy: ham iletim yolu istenmesi
// gereken yoldur ve istemek nedenini soylemektir.
func TestRepeatingACommandsOwnWordsAlwaysStatesWhy(t *testing.T) {
	root := repositoryRoot(t)
	reasonArgument := map[string]int{"Verbatim": 2, "FailVerbatim": 3}
	var offenders []string

	for _, source := range releaseSourceFiles(t, root) {
		if strings.HasPrefix(source.relativePath, "internal/hostcmd/") {
			continue
		}
		ast.Inspect(source.file, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			selector, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			receiver, ok := selector.X.(*ast.Ident)
			if !ok || receiver.Name != "hostcmd" {
				return true
			}
			index, watched := reasonArgument[selector.Sel.Name]
			if !watched || index >= len(call.Args) {
				return true
			}
			position := source.relativePath + ":" +
				strconv.Itoa(source.fileSet.Position(call.Pos()).Line)
			switch reason := call.Args[index].(type) {
			case *ast.BasicLit:
				if text, ok := stringLiteral(reason); !ok || strings.TrimSpace(text) == "" {
					offenders = append(offenders, position+" (an empty reason)")
				}
			case *ast.Ident:
				// A named constant is the preferred form: it puts the reason
				// somewhere a reviewer reads it once and everyone reuses it.
				// Adlandirilmis bir sabit tercih edilen bicimdir.
			case *ast.BinaryExpr:
				// A reason assembled from string literals.
			default:
				offenders = append(offenders,
					position+" (a reason that is not a literal or a named constant)")
			}
			return true
		})
	}

	sort.Strings(offenders)
	if len(offenders) > 0 {
		t.Fatalf("these repeat a command's own words without saying why it is safe:\n  %s",
			strings.Join(offenders, "\n  "))
	}
}
