# What is offered on which package ecosystem?

<!-- THIS FILE IS GENERATED — do not edit by hand. -->
<!-- Source: internal/core/managed_services.go · Regenerate: make distro-matrix -->
<!-- Guard: internal/core/distro_matrix_test.go (the test fails when the catalogue changes without regenerating) -->

This list is not written by hand; it is generated from the component catalogue.
The panel's Components page reads the same catalogue — this document and the
screen cannot drift apart.

Rules:

- **A populated cell is a package mapping, not an installation guarantee for
  the whole ecosystem.** Mutation additionally requires a verified manager/systemd
  capability, service-specific lifecycle authorization and, where applicable, an
  exact vendor-artifact or repository-recipe proof. Those final gates inspect real
  host bytes and capabilities, not a distribution-name allowlist.
- **An empty cell (—) is a promise, not a gap:** when the catalogue has no safe
  mapping for that package manager, the row is deliberately closed. A half-install
  is broken.
- **Seat:** components in the same seat do the same job; only one can be
  installed at a time (two web servers cannot share port 80). Choosing the
  other one is a swap, not an addition.
- **Needs** names a ROLE, not a product: a row that needs "an SMTP server" is
  satisfied by any installed member of that seat.

## Installed from distro packages

### Web

| Component | Kind | APT package mapping | pacman package mapping | Seat | Needs |
|---|---|---|---|---|---|
| 🐘 PHP-FPM | Runtime | `php-fpm` · version choice: Sury PHP (packages.sury.org) | `php-fpm` | — | — |
| 🐍 Python | Runtime | `python3` `python3-venv` | `python` | — | web server |
| 🔄 Nginx | Service | `nginx` | `nginx` | web server | — |
| 🪶 Apache | Service | — | — | web server | — |

### Database

| Component | Kind | APT package mapping | pacman package mapping | Seat | Needs |
|---|---|---|---|---|---|
| 🐘 PostgreSQL | Service | `postgresql` · version choice: PostgreSQL Global Development Group (PGDG) | `postgresql` | — | — |
| 🦭 MariaDB | Service | `mariadb-server` | `mariadb` | — | — |
| 🐬 phpMyAdmin | Tool | — | — | — | MariaDB, web server, PHP-FPM |
| 🐘 phpPgAdmin | Tool | — | — | — | PostgreSQL, web server, PHP-FPM |

### E-mail

| Component | Kind | APT package mapping | pacman package mapping | Seat | Needs |
|---|---|---|---|---|---|
| 📧 Postfix | Service | `postfix` | `postfix` | SMTP server | — |
| 📮 Exim | Service | — | — | SMTP server | — |
| 🧹 Rspamd | Service | `rspamd` | `rspamd` | spam filter | SMTP server |
| 📬 Dovecot | Service | `dovecot-imapd` `dovecot-pop3d` `dovecot-lmtpd` | `dovecot` `pigeonhole` | IMAP server | — |
| 🛡️ SpamAssassin | Service | `spamassassin` `spamd` `spamass-milter` | — | spam filter | SMTP server |
| 📤 Outgoing mail limits (postfwd) | Service | `postfwd` | `postfwd` | — | SMTP server |

### Security

| Component | Kind | APT package mapping | pacman package mapping | Seat | Needs |
|---|---|---|---|---|---|
| 🔐 WireGuard VPN | Service | `wireguard` | `wireguard-tools` | — | — |

### Web

| Component | Kind | APT package mapping | pacman package mapping | Seat | Needs |
|---|---|---|---|---|---|
| 🌿 Git | Tool | `git` | `git` | — | — |

### Security

| Component | Kind | APT package mapping | pacman package mapping | Seat | Needs |
|---|---|---|---|---|---|
| 🔐 Let's Encrypt client (certbot) | Tool | `certbot` | `certbot` | — | — |
| 🚫 Fail2ban | Service | `fail2ban` | `fail2ban` | — | Firewall engine |
| 🧱 Firewall engine | Tool | `nftables` | `nftables` | — | — |
| 🦠 ClamAV | Service | `clamav` `clamav-daemon` | `clamav` | antivirus | — |

### DNS

| Component | Kind | APT package mapping | pacman package mapping | Seat | Needs |
|---|---|---|---|---|---|
| 🌐 BIND | Service | `bind9` | `bind` | DNS server | — |
| ⚡ PowerDNS | Service | `pdns-server` `pdns-backend-sqlite3` | `powerdns` | DNS server | — |

### FTP

| Component | Kind | APT package mapping | pacman package mapping | Seat | Needs |
|---|---|---|---|---|---|
| 📂 vsftpd | Service | `vsftpd` | `vsftpd` | — | — |

### Cache

| Component | Kind | APT package mapping | pacman package mapping | Seat | Needs |
|---|---|---|---|---|---|
| ⚡ Redis | Service | `redis-server` | — | kv-store | — |
| 🗝️ Valkey | Service | `valkey-server` | `valkey` | kv-store | — |
| 💾 Memcached | Service | `memcached` | `memcached` | — | — |

### Monitoring

| Component | Kind | APT package mapping | pacman package mapping | Seat | Needs |
|---|---|---|---|---|---|
| 📈 Netdata | Service | `netdata` · version choice: Netdata (repository.netdata.cloud) | `netdata` | — | — |

### System

| Component | Kind | APT package mapping | pacman package mapping | Seat | Needs |
|---|---|---|---|---|---|
| ⏰ Scheduled tasks (cron) | Service | `cron` | `cronie` | — | — |

### Developer tools (administrator only)

| Component | Kind | APT package mapping | pacman package mapping | Seat | Needs |
|---|---|---|---|---|---|
| 🐹 Go | Tool | `golang-go` | `go` | — | — |
| 🦀 Rust | Tool | `rustc` `cargo` | `rust` | — | — |

## Closed cells and their reasons

The Components page and the Agent give the same reason.

| Component | Ecosystem | Reason |
|---|---|---|
| 🪶 Apache | apt | Apache virtual-host integration is not available in CelikPanel yet; use Nginx. |
| 🪶 Apache | pacman | Apache virtual-host integration is not available in CelikPanel yet; use Nginx. |
| 🐬 phpMyAdmin | apt | CelikDBManager, which comes with CelikPanel, replaces this tool: it is no longer installed new. A copy already installed stays listed and works as before; the server administrator removes it in Components when it is no longer used. |
| 🐬 phpMyAdmin | pacman | CelikDBManager, which comes with CelikPanel, replaces this tool: it is no longer installed new. A copy already installed stays listed and works as before; the server administrator removes it in Components when it is no longer used. |
| 🐘 phpPgAdmin | apt | CelikDBManager, which comes with CelikPanel, replaces this tool: it is no longer installed new. A copy already installed stays listed and works as before; the server administrator removes it in Components when it is no longer used. |
| 🐘 phpPgAdmin | pacman | CelikDBManager, which comes with CelikPanel, replaces this tool: it is no longer installed new. A copy already installed stays listed and works as before; the server administrator removes it in Components when it is no longer used. |
| 📮 Exim | apt | Exim mailbox, TLS and submission integration is not available in CelikPanel yet; use Postfix. |
| 📮 Exim | pacman | Exim mailbox, TLS and submission integration is not available in CelikPanel yet; use Postfix. |
| 🛡️ SpamAssassin | pacman | SpamAssassin is not offered on Arch Linux: its Postfix bridge, spamass-milter, is not in the official repositories (only in the AUR, which CelikPanel does not use), so SpamAssassin would filter no mail. The server administrator installs Rspamd, the spam filter in the same seat, from the Components page. |
| ⚡ Redis | pacman | Redis is not offered on Arch Linux: its official repositories ship Valkey instead (extra/valkey, which provides redis), and CelikPanel installs official distribution packages only. The server administrator installs Valkey, the compatible cache in the same seat, from the Components page. |

## Installed from the official release (identical on every distro)

These components never bind to a distro package: the panel downloads the
vendor's release, verifies its SHA-256 and installs it the same way on every
Linux (D-018). There is no distro column because the answer is the same in
every column: yes.

| Component | Kind | Seat | Needs |
|---|---|---|---|
| 🟩 Node.js | Runtime | — | web server |
| ✉️ Roundcube | Tool | — | SMTP server, IMAP server, web server, PHP-FPM |

## Comes with the panel (identical on every distro)

These components' program comes inside the panel's own release archive;
nothing is downloaded. The administrator turns it on and off in Components.

| Component | Kind |
|---|---|
| 🗄️ CelikDBManager | Tool |

