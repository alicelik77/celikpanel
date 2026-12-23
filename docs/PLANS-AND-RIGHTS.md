# Plans, rights and the room to play

*Design document · [Türkçe](PLANS-AND-RIGHTS.tr.md)*

*November 2, 2026 · Status: **APPROVED** (owner, November 2, 2026: "Onay veriyorum" - "I approve"). Not yet
implemented; implementation follows the order in Section 13. This document does not describe
anything that has been built.*

This document gathers the direction and decisions the owner gave on November 2, 2026 in one
place. It extends, but does not change, two decisions taken in July: D-014 ("the administrator
installs, the reseller offers, the customer uses; the unit is the version") and D-017 (every
choice flows through one offering-ID space). It follows the version principle (D-038: what is in
use is not removed, nobody is moved silently), owner independence (D-022) and the actionable
guidance rule (D-024).

---

## 1. The owner's words (November 2, 2026)

- "The administrator must decide what a reseller or a customer can be offered or can use. The
  reseller must also be able to choose what their customer can use." (Turkish original: "Reseller
  ya da müşteriye neleri sunabileceğini veya kullanabileceğini admin belirlemeli. Reseller da
  müşterisinin neleri kullanabileceğini seçebilmeli.")
- "The administrator installing the Node.js component on the server does not mean a reseller or a
  customer can use it. Resellers and customers can play in the playground the administrator
  prepared."
- "A customer defines Node.js for one of their domains, defines PHP 8.5. Or does not give the
  Node.js right and gives PHP 8.3."
- "Having everything unlimited is also a plan. Perhaps it is the basic plan."
- "A plan is really a template. Not everyone has to be on a plan. You can also choose and set
  things one by one without choosing a plan."
- "If even one thing is made different from the plan it is bound to, it leaves the plan and
  becomes its own, custom. It is not 'plan + something'."
- "A reseller can define their own plans within the rights I give them."
- "Design this very carefully and precisely. Do not start work without approving everything."

---

## 2. What exists today, and what does not (from the code, November 2, 2026)

**Exists:**
- Plans (`service_plans`): numbers only. Domain, database, mailbox and disk limits. There is also
  a traffic field but it is not measured. 0 means unlimited. (Measured from alpha.118, section 14.)
- Subscription (`subscriptions`): copies the plan's numbers.
- Reseller pool (`reseller_pools`): totals the reseller can hand out.
- A reseller can make their own plans, but only as numbers.
- The administrator has one "versions shown to customers" list for the whole server; only for PHP
  and Node.js.
- Two product permissions: VPN and the app installer.
- A detailed permission model for additional users; this draft does not touch it.

**Does not exist:**
- Which jobs (DNS editing, scheduled tasks, backups...) are open in a plan.
- Which software and version is open in a plan.
- Transfer of a subscription.
- Hiding a feature from the menu when it is not installed or not permitted.

**Defects found during this work** (to be fixed in a separate small release, not tied to this
draft):
1. A reseller is created unlimited without being asked.
2. Creating a database from the domain page has no quota check.
3. Editing a plan has no check for going below current usage.
4. The target address of a proxy site is unrestricted. This is a security hole: services of the
   server that are open only internally could be exposed outward through a customer's domain.
5. The VPN page is shown wrongly to the reseller and the customer.

---

## 3. Principles

**P1 - Installed does not grant.** When the administrator installs a component, it only becomes
*grantable*. For an account to use something, it must be open in the account's **rights set**.

**P2 - The administrator draws the field, the reseller only narrows.** Everything a customer can
use is the intersection of four layers:

```
installed  ∩  offered by the administrator  ∩  the reseller's rights set  ∩  the subscription's rights set
```

A reseller cannot give any customer a right the reseller does not have. Not by a plan, not by a
custom setting, not by a transfer.

**P3 - Every account's rights either come from a plan or are chosen for that account.** (Owner,
November 2, 2026; replaces the ROLES.md rule "no hand-made permission sets for resellers and
customers".) There are three states, and every screen names them:
- **Unlimited:** If no plan is chosen and nothing is set specially, the account is on the
  Unlimited plan. Owner: "Those not bound to a plan are included in the Unlimited plan."
- **Bound to a plan:** The rights set is exactly the same as the plan's. When the plan changes,
  the account changes.
- **Custom:** The rights set belongs to the account. Either it was chosen item by item without a
  plan, or even a single thing was changed while it was bound to a plan. At that moment the
  account leaves the plan and becomes "Custom". There is no in-between state "plan + extra".

**The purpose of a plan is speed.** Owner: "Choosing a plan is to paste the rights onto the
reseller or customer quickly as a template. Otherwise everything would have to be chosen one by
one for every reseller or customer." A plan is not a requirement; it is a ready-made template.

**P4 - "Unlimited" is also a plan, and its name describes its behavior.** The panel comes with
two ready-made plans: **Unlimited** for customers and **Unlimited reseller** for resellers. An
Unlimited plan opens everything the administrator offers and sets no numeric limit. When the
administrator offers something new (a new PHP version, a new right, a new piece of software), the
Unlimited plan takes it **automatically**. Owner, November 2, 2026: "If a new thing or feature
comes and is not added to this plan, its name is not Unlimited; it is plan A." Therefore the items
of an Unlimited plan cannot be chosen one by one. If someone wants to narrow it, the plan stops
being Unlimited: the administrator derives a new, differently named plan from it. The Unlimited
plan appears in the form by name; it is not a hidden default.

**P5 - Narrowing does not break what runs** (D-038). When an item is closed, a site or service
that uses it keeps running. Only new use is refused. The screen says who must do what. No site is
silently moved to another version.

**P6 - The rule is enforced on the server; the screen only shows.** Everything hidden on screen
is also refused on the server. The cPanel defect "the PHP version is restricted on screen but can
be bypassed with a file" is not repeated.

**P7 - No silent change.** Changing a plan, turning a subscription custom, binding it to a plan
and transferring it are each a change. Each first shows what will change, then asks for approval,
and is written to the audit log.

---

## 4. Contents of the rights set

The rights set has three parts. A plan and a custom rights set are made of the same three parts.

### 4.1 Quantities

| Item | Note |
|---|---|
| Number of domains | Subdomains count too (as today) |
| Number of databases | Checked on every creation path (today one path is missing) |
| Number of mailboxes | |
| Disk | Real use of site files, mail and databases (alpha.118, D-044): at 100% nothing new and no upload; 7 days over suspends. No OS quota |
| Traffic | Website traffic per calendar month (alpha.118, D-044): at 100% only the websites close until the 1st |
| Number of customers | Only in a reseller's rights set |

An item left at 0 or empty means **unlimited**, and the screen says "unlimited".

### 4.2 Permissions (which jobs)

| Permission | If closed |
|---|---|
| Editing DNS records | Records are visible, cannot be changed |
| DNSSEC | The section is not visible |
| Mail (mailboxes, forwarding, auto-reply) | The Mail tab is not visible |
| Database | The Databases menu and tab are not visible |
| Scheduled tasks | The tab is not visible |
| File manager | The tab is not visible |
| Backup | The tab is not visible |
| Certificate: free (ACME) | A certificate cannot be obtained |
| Certificate: uploading your own | The upload tab is not visible |
| Protected folders, redirects | The tabs are not visible |
| Site type: proxy | The option is not in the list |
| App installer (WordPress) | Replaces today's product permission |
| VPN | The menu is not visible; replaces today's product permission |
| Additional users (team) | The menu is not visible |
| File access (FTP and SFTP) | The Access tab is not visible; files are uploaded only through the panel's file manager |
| SSH (command line) | The command line cannot be entered; file access is not affected |
| WordPress tools (alpha.118, `wordpress_tools`) | The WordPress tools section is not visible; status, updates, the automatic minor-release switch and staging copies are refused. A site that already runs, and switches already on, are not changed (an automatic update is skipped while the right is closed) |
| Malware scan results (alpha.118, `malware_scan`) | The Malware scan section is not visible; the customer cannot start scans or act on findings. The administrator can still scan every site, and the administrator's weekly scan still covers it |
| Own remote backup destinations (alpha.118) | The account cannot add its own S3 or SFTP destination; it can still choose a destination the administrator offers. Schedules already set keep running ([REMOTE-BACKUPS.md](REMOTE-BACKUPS.md)) |
| Python apps (alpha.119, `python_apps`) | A Python app cannot be created, changed or deployed on the Programs tab. One that runs keeps running and can still be stopped, started, given environment values, read in the log and removed ([RUNTIME-APPS.md §18](RUNTIME-APPS.md)) |
| Uploaded programs (alpha.119, `program_apps`) | A program cannot be created, changed or deployed on the domain's Programs tab. A program that already runs keeps running; it can still be stopped, started, given new environment values, read in the log and removed ([RUNTIME-APPS.md](RUNTIME-APPS.md)) |
| Uploaded programs that compile code while they run (D-049, `program_jit`) | "This program compiles code while it runs" cannot be turned on, when a program is created or in its Settings, and a program whose setting is on cannot be deployed (`jit_not_granted`, naming the grantor). It keeps running and can still be started, stopped, restarted, given environment values, read in the log and removed; its other settings can still be saved with the setting kept on; clearing the setting and deploying works. The deploy checks the permission against the record it renders. An administrator acting on a customer's program is not limited by plans, as for every other permission: they can turn the setting on and deploy the program although the plan leaves the permission out or it is hidden server-wide. The deploy's own check decides the same way: when the account that pressed Deploy is an administrator at the time of the check, plans do not limit it; for anyone else the subscription's rights decide. Migration 082 added it to every set that lists permissions one by one and includes uploaded programs; Unlimited sets have it. It counts only where uploaded programs are included ([RUNTIME-APPS.md §7a](RUNTIME-APPS.md)) |

**File access does not exist today.** On November 2, 2026 the owner looked for the FTP and SSH
settings of a domain and could not find them. Verified from the code: there is no path in the
panel that creates an FTP, SFTP or SSH account; installation of the FTP component is closed
("per-subscription access is not wired yet"). This will be built as a separate feature.

Owner: "FTP and SSH are the most basic connection methods; how will files be uploaded? SSH may be
closed for security, access may not be allowed; this is subject to permission. Security is
important. They should be able to play only in their own sandbox; they must not connect and haunt
the server." (Turkish original: "FTP ve SSH en temel bağlantı şekli; dosya nasıl yüklenecek? SSH
güvenlik gereği kapalı olabilir, erişime izin verilmeyebilir; bu izne tabi. Güvenlik önemli.
Sadece kendi kumunda oynayabilmeli; bağlanıp sunucuya musallat olmamalı.")

Proposed form:
- Every subscription gets an **Access** tab: user name, password or SSH key, connection address
  and port, a short connection recipe for programs like FileZilla.
- **File access (FTP and SFTP)** is one permission; it is open in the Unlimited plan.
  - **FTP:** The connection is encrypted (FTP over TLS). Programs like FileZilla use this
    automatically; for the customer there is no difference. The old plain FTP, where the password
    travels unencrypted, is not used.
  - **SFTP:** File transfer over an SSH connection with the same user name and password. It does
    not open a command line.
- **SSH (command line)** is a separate permission and is subject to permission. The administrator
  can also turn it off for the whole server.
- **It stays in its own sandbox.** A user who connects with FTP, SFTP or SSH sees only their own
  subscription's folder. They cannot see the rest of the server, other customers' files or system
  files; they cannot run administrator commands. Even when SSH is open, the user is in an
  environment closed to their own folder (chroot), and only the permitted basic tools are in it.
  Everything that could harm the server (other users' processes, system settings, network
  settings) is outside this environment.
- **Against brute force:** Failed logins are blocked with fail2ban; password rules are the same as
  the panel's account passwords; an SSH key is recommended.
- On a suspended subscription all access is closed (Section 9A).
- Today site users are created on the server with the `/bin/bash` shell
  (`internal/services/user_manager.go`). They cannot log in today because they have no password,
  but before the Access feature this default will be made safe: a user without the SSH permission
  has no command-line shell.

### 4.3 Software (which component, which version)

The offering IDs of D-017 are used. The unit is the version (D-014).

| Item | Example ID |
|---|---|
| PHP versions | `component:php-fpm:8.3`, `component:php-fpm:8.5` |
| Node.js versions | `component:node:22` |
| Database engines | `component:mariadb`, `component:postgresql:16` |
| Webmail | `component:roundcube` |
| Certificate providers | `integration:acme:letsencrypt` |

An item can be added to a rights set only if it is installed on the server and offered by the
administrator. If a software item is not chosen, that software is closed. For example, if no
Node.js version is chosen, the "Node.js" site type does not appear in the list. The Unlimited plan
automatically covers every item the administrator offers; when a new PHP version is installed and
offered on the server, those on the Unlimited plan see it at once.

**Two example plans:**

| | Basic | Developer |
|---|---|---|
| PHP | 8.3 | 8.3, 8.5 |
| Node.js | none | 20, 22 |
| Database | MariaDB | MariaDB, PostgreSQL 16 |
| DNS editing | none | yes |
| Scheduled tasks | yes | yes |

### 4.4 Third-party software (later)

Owner, November 2, 2026: "Later we will allow third-party software too; these will also be in or
out of these rights. Security is important, let us be careful." (Turkish original: "Daha sonra
üçüncü parti yazılımlara da izin vereceğiz; bunlar da bu haklarda olacak veya olmayacak. Güvenlik
önemli, dikkat edelim.")

Every piece of software that comes from a store or from a vendor is a separate item in the rights
set. The same intersection rule applies; no separate permission system is built for third-party
software (D-017: one offering-ID space). Example ID: `extension:<vendor>:<name>`. Extra rules for
security:

- **Installed is not offered.** When third-party software is installed, it is open to no account.
  The administrator first moves it into the **offered** layer; in doing so they see and approve
  the permissions the software asks for. At the moment it is offered, the Unlimited plan takes it
  automatically (P4); the administrator or the reseller adds it to other plans and custom rights
  sets knowingly. The security gate is thus at the "offering" step, and the name of the Unlimited
  plan stays true.
- **It states in advance what it will touch.** Third-party software lists the permissions it needs
  openly in a manifest; for example "reads the customer's files", "creates databases", "makes
  outside connections". The administrator sees and approves this list before installing. It
  cannot do anything that is not in the list.
- **It cannot go outside the rights set.** While third-party software works on behalf of a
  customer, it is limited by that customer's rights set. It cannot grant rights, widen rights or
  change plans on its own.
- **The gate is in the panel.** The permission check is made by the panel, not by the third-party
  software. Even if the software's own screen says "allowed", nothing happens if the panel
  refuses.
- **Signed and recorded.** Only packages whose signature is verified can be installed (the same
  as the current release-signature arrangement). The installation, the permission approval and
  every plan change are written to the audit log.
- **Removal does not break what runs, but security comes first.** Third-party software in use
  normally cannot be removed (D-038). But when a security problem is reported, the administrator
  can **stop** it at once; what will be affected is written on the screen.

This section sets a principle; the store and the third-party package arrangement are a separate
design.

### 4.5 Application catalog (alpha.118)

The applications CelikPanel installs into a site (WordPress, PrestaShop, Nextcloud, Drupal,
Joomla, MediaWiki, phpBB) are software items with the offering ID `app:<id>`, for example
`app:nextcloud`. Using any of them needs two things: the **App installer** permission (the
Applications tab) and the application's offering in every layer (installed ∩ offered ∩ reseller ∩
subscription). An application is *offered only when the administrator ticks it* under Plans and
rights → Offered (third-party software is gated at the offer step, 4.4); before the administrator
ever chose, only `app:wordpress` is offered, so nothing that worked before alpha.118 stops. The
Unlimited plans take what is offered (P4); other plans and Custom sets name `app:<id>` items.
Withdrawing an application removes nothing: sites keep it, only new installations are refused
(P5). Installing also needs the database engine (`component:mariadb`) and room in the database
and disk limits. How an application is added and pinned: [APP-CATALOG.md](APP-CATALOG.md).

### 4.6 AI and automation apps (alpha.118)

Beside the application catalog (4.5), third-party software built on 4.4 includes the AI and
automation app catalog ([AI-APPS.md](AI-APPS.md)). Both catalogs share the one `app:<id>` offering
namespace (their ids never overlap); each keeps its own offer rule below. Each app is one offering, `app:<id>` (for example `app:n8n`),
and using any of them also needs the permission **AI and automation apps**
(`service_apps`).

- **Closed until offered.** Unlike PHP and Node.js versions, an app is not offered by default: the
  administrator offers it on the Add-ons page after reading its risk summary (what it can do, what
  CelikPanel turns off, network needs, resource limits, licence). The offer records the summary's
  digest; a release that changes the version, licence, limits or risks closes it again until the
  administrator reads and offers it once more. What runs keeps running.
- **The chain narrows.** Unlimited plans take an offered app automatically (P4); a reseller or a
  plan can only leave it out. The server checks all layers on install and update; stopping,
  logs and removal stay open (P5).
- **Security hold.** The administrator can hold an app: every install is stopped and kept from
  starting, and nobody installs, updates or starts it until the hold is lifted. Data is never
  removed. This is the app's own emergency stop; the full D-043 workflow (notices, password
  re-entry, per-version withdrawal) is not yet wired to apps.
- **Not offerable.** Apps that run commands on the server on their own (OpenClaw, Hermes Agent,
  Paperclip) cannot be offered in this release; see AI-APPS.md.

### 4.7 Developer toolchains (alpha.119): never offered

Go and Rust (Components, category "Developer tools (administrator only)") are the server
administrator's own tools, installed from the operating system's official packages only
(`golang-go`; `rustc` and `cargo`; on Arch `go` and `rust`). The version is the distribution's own and can
be older than the newest release (Debian 12 Go 1.19, Ubuntu 22.04 Go 1.18); the screen says so.
Upstream tarballs are a later release.

- **No offering id.** `validOfferingID` refuses `component:go` and `component:rust` (any version
  suffix), so no plan, reseller set, hidden-offering list or store product can name them, and the
  rights screens never list them. Customers' programs are uploaded already built and run in a
  sandbox, so a compiler is never part of what a customer receives.
- **Administrator-only on the server.** Their install and removal ride the ordinary component
  install and uninstall routes (single-flight, audited as `service.install:<id>` and
  `service.install.failed:<id>`, lost-answer guard) behind the administrator-only path rule, and
  both handlers refuse any other caller again. The setup wizard does not list them.
- **Never in the file-access jail.** Their commands and packages are not in the SSH/SFTP jail
  (`internal/fileaccess`); a test pins it.
### 4.8 Uploaded programs (alpha.119)

A customer's own compiled program (Go, Rust or any other program for the server's processor),
run as the site's service in the site sandbox ([RUNTIME-APPS.md](RUNTIME-APPS.md)). It is one
offering, **`runtime:program`**, and using it also needs the permission **Uploaded programs**
(`program_apps`). Python web apps are a separate kind with their own permission and offering (4.9).

- **Closed until offered.** Like the AI and automation apps (4.6), and unlike PHP and Node.js
  versions, it is not offered by default. The administrator offers it on the Add-ons page after
  reading its risk summary (what a program can do, what the sandbox blocks, network, what
  remains a risk), together with the memory, CPU and process limits written into every
  program's unit. The offer records the summary's digest; a release that changes the summary,
  the default limits or the sandbox generation closes it again until the administrator reads
  and offers it once more.
- **Reduced sandbox level.** On a server that enforces less than the full sandbox, the offer
  is accepted only when the administrator accepts each named gap. A gap that appears later and
  was not accepted refuses deploys and starts until it is accepted or fixed. A reduced level
  never passes silently.
- **The chain narrows.** Unlimited plans take the offered `runtime:program` automatically (P4);
  a reseller or a plan can only leave it out. The server checks every layer when a program is
  created, changed or deployed. Stopping, the log, the environment and removal are never
  refused (P5); withdrawing the offer stops new use only, and what runs keeps running.
- **Security hold.** The administrator can hold uploaded programs: every deployed program is
  stopped and kept from starting, and nobody creates, deploys or starts one until the hold is
  lifted. Lifting starts nothing. Files are never removed.

### 4.9 Python apps (alpha.119)

A customer's Python web app (Django, Flask, FastAPI) built into its own environment from PyPI
with the server's own Python ([RUNTIME-APPS.md §18](RUNTIME-APPS.md)). Using it needs the
permission **Python apps** (`python_apps`) and the offering **`component:python:<minor>`** of the
server's Python (for example `component:python:3.13`).

- **Installed before offered.** The administrator installs Python under Components first.
- **Closed until offered.** Unlike other component versions, the Python line is offered only on
  the Add-ons page after reading its risk summary, as in 4.7. Source builds are a separate,
  named choice of the offer (off by default); choosing them changes the summary and its digest.
- **The chain narrows**, P5 holds, and a security hold of Python apps stops every Python app,
  whatever Python line it was made for, as in 4.7.
- A whole-component item `component:python` in a plan or a reseller's set covers the server's
  Python line, as for PHP and Node.js versions.

---

## 5. Roles and the room to play

**Administrator**
- Chooses what will be installed on the server.
- Chooses which of the installed things are **offered**. Today's "versions shown to customers"
  list becomes this layer and also covers items other than PHP/Node.js.
- Makes customer and reseller plans. Binds a plan to every account or gives it a custom rights
  set.
- Their own working area is unlimited (as today).

**Reseller**
- Their own rights set comes from the reseller plan the administrator bound to them or from the
  custom rights set the administrator gave them. A reseller's rights set holds today's pool
  (totals and number of customers) and the permission and software items the reseller can hand
  out, together.
- Makes their own plans. A reseller plan cannot go outside the reseller's own rights set.
- Binds to their customers one of their own plans or one of the general plans the administrator
  opened to the reseller, or gives a custom rights set.
- **The pool limits real usage, not distribution.** Owner: "You give a reseller a 1 TB data
  transfer allowance, the reseller gives 500 GB each to 10 customers. In theory the total passes
  but in practice it must not be able to pass." (Turkish original: "Bayiye 1 TB veri transferi
  izni verirsin, bayi 10 müşterisine her biri için 500 GB verir. Toplam teoride geçer ama
  pratikte geçememeli.") That is, the reseller may distribute more than the pool to their
  customers; but the **real** total usage of all their customers cannot exceed the pool. When the
  total reaches the pool, none of that reseller's customers can use more; new use is refused, with
  who must do what written on the screen. At 80% and at 100% a warning goes to the reseller and
  the administrator. This is the opposite of today's rule: today the distributed total is
  limited.
- For the count items (domain, database, mailbox, customer) real usage is already a number: what
  has been created is counted.
- Traffic (alpha.118, D-044) is pooled by the month's real total of all customers' websites;
  when the pool is full every customer's websites show "traffic limit reached" until the 1st
  or until the pool is raised (section 14).

**Customer**
- Sees and uses only what is open in their own rights set.
- In the "My plan" card they see the name of their plan or the word "Custom", its limits and
  their usage. It also says whom to contact for more.

**Additional user** (today's model): Gets a subset of the customer's rights set. An additional
user can never get a permission the customer does not have.

---

## 6. Plan and subscription behavior

**6.1 Creating an account.** The "Rights" section of the form is always visible. There are three
ways:
- **Unlimited:** It comes selected, by name. If nothing is changed, the account becomes
  Unlimited. This is a choice that is seen on purpose; it is not silent as today.
- **Choose a plan:** The list shows the plans the creator can give.
- **Set custom:** The three parts are filled in one by one. Only items in the creator's own rights
  set can be chosen.

The same section appears when creating a reseller: Unlimited reseller, a reseller plan, or a
custom reseller rights set. For a customer created by a reseller, "Unlimited" means the whole of
that reseller's own rights set; it does not go outside the reseller's field.

**6.2 Going from plan to custom.** When a single item is changed on a subscription bound to a
plan, this is asked before saving:

> With this change the account leaves the "Basic" plan and becomes "Custom". Later changes to the
> plan will not reach this account. Continue?

**6.3 Going from custom back to a plan.** A custom subscription can be bound to a plan. The
differences are shown first; if there are items where usage is larger than the plan, today's
"usage is above the plan" rule applies. Nothing is deleted; only new use is blocked.

**6.4 Editing a plan.** Before saving, this is shown:
- How many subscriptions are bound to this plan.
- In which subscriptions the narrowed items are in use. For example: "PHP 8.5 is being removed;
  it is used in 3 sites in this plan. The sites will keep running; it cannot be chosen in a new
  site."
- The subscriptions whose quantity falls below usage.

Custom subscriptions do not appear on this screen, because they have left the plan.

**6.5 Deleting a plan.** It is refused if a subscription is bound to the plan (as today). The two
ready-made Unlimited plans cannot be deleted or edited: they are fixed rows that follow what is
offered (P4). To narrow one, the administrator creates a new plan with another name.

**6.5a Ready plans** (23 December 2026). The panel also comes with six ordinary plans, written once
by migration 089: Starter, Standard and Pro for customers and for resellers. They are edited, renamed
and deleted like any other; the panel never writes them again. Until its first save, such a plan's
rights are a rule worked out when they are read (`rights_sets.ready_rule`): everything offered on this
server except SSH, VPN, proxy sites, Python applications, uploaded programs (and compiling code while
running) and the AI and automation applications. The first save writes the rights the form showed as an
ordinary list. The closed list is `cmd/panel/ready_plans.go`; the names shown are
`web/src/lib/readyPlans.ts`.

**6.6 If a reseller's rights set narrows.** If the administrator removes an item from a reseller's
rights set, the reseller's plans and customers may keep using that item (P5). But none of them can
choose that item again. On the reseller's screen, the affected plans and customers are listed.

---

## 7. Removal from the server

Today removing a PHP or Node.js version is refused if sites use it. This rule widens: the removal
screen also lists the **plans and custom rights sets** that keep that item open. They do not
block the removal; it is only shown as "this item will drop from these plans too". The only thing
that blocks is still real use: the sites that use that version.

---

## 8. Transfer

**Unit.** What is transferred is a **subscription**: the domains, sites, mailboxes, databases,
certificates and scheduled tasks in it go together. Moving a single domain to another subscription
is a separate job and is outside this draft.

**Who can transfer.**
- Administrator: from anyone to anyone.
- Reseller: only among their own customers.
- Customer: cannot transfer on their own (see Decision K3).
- Transfer between customers of two different resellers is done only by the administrator.

**Pre-check** (before anything changes):
1. **The ceiling of the receiving side:** The subscription goes with its rights set. If the
   receiving side is bound to a reseller, that reseller's pool must have free room for the
   quantities this subscription gives. Every permission and software item the subscription keeps
   open must be in the reseller's rights set.
2. **If it does not fit, the transfer does not start.** The screen writes each missing item and
   the ways out:
   - The administrator widens the reseller's rights set.
   - Or the subscription is narrowed first. This is possible only if real usage fits the narrowed
     rights set.
   - Or the subscription stays where it is.
3. **Additional users:** The permissions of the old owner's additional users in this subscription
   are removed in the transfer. It is written on the screen in advance.
4. **Preview:** What passes to whom, which permissions will be removed and what will change in the
   pools is shown, then approval is asked.

**Server side.** Whether the transfer needs to change files, system users or service
configuration on the server will be verified in the implementation design (see Section 11). If it
does, the transfer becomes an operation that follows the change rules of D-025: preview, durable
checkpoints, rollback.

*Verified in the implementation (alpha.117):* the owner change itself changes nothing on the
server; everything there is keyed by subscription and domain ids (`cmd/panel/transfer.go`).

**Passwords and keys (owner decision, November 2, 2026).** The confirmation shows "Change all
passwords and keys", checked. The previous owner must not be able to use any credential after the
transfer; the new owner sets new ones in the panel. The approver may untick it; the screen then
warns that every password, key and VPN device keeps working for the previous owner.

- The preview lists each credential: the site accounts (file access), VPN devices, mailboxes,
  database users (a WordPress CelikPanel installed is named; a user on another server or recorded
  by an older version is marked "change it there"), protected folder users; what the new owner does
  after; and what CelikPanel does not hold (accounts inside apps, secrets in the site's own files).
- Order: the owner change commits first. In the same transaction the change of credentials is
  written as a durable operation and the VPN devices are revoked in the panel. The worker then
  changes the server step by step: file access closed with the password removed and every SSH key
  removed (first, because a shell could read the new passwords); the devices leave WireGuard; each
  mailbox and each database user on this server gets a random password nobody is shown and its
  open sessions end; the wp-config.php of a WordPress CelikPanel installed gets the database
  password when it still names that database and user (otherwise the step stops, the site keeps
  working and the screen says what to do); protected folder users get random passwords.
- A crash continues the same operation; a step that cannot be confirmed is retried three times; a
  stopped step is shown to the approver and the new owner as "still to do" with a Retry. A
  credential the new owner sets first is theirs: the step is never run over it. Opening file access
  waits until its step is finished. No password is stored outside the sealed database user record.
- The new owner sets passwords where they already do (Mail, file access, VPN, protected folders);
  a database user has "New password" under Databases (shown once).

---

## 9. Migration of existing installations

No site, mail, database or service changes. Only the panel's records change.

| Today | After migration |
|---|---|
| Subscription bound to a plan | Bound to the same plan. The plan keeps today's numbers; the permission and software parts are filled as "everything the administrator offers". Behavior does not change. |
| Subscription without a plan (numbers by hand) | Custom. Today's numbers are kept; permissions and software are "everything offered". |
| Customer without a subscription | Unlimited (P3: one not bound to a plan is on Unlimited). Today this account cannot create anything; after migration it can. **This is a behavior change;** after migration the administrator is shown the list of these accounts. |
| Reseller without a pool | Unlimited reseller. Behavior does not change. |
| Reseller with a pool | Custom reseller rights set: today's pool numbers; permissions and software "everything offered". |
| VPN and app-installer product permissions | As permissions in the subscription's rights set. Closed for those without the permission. |
| "Versions shown to customers" list | The administrator's "offered" layer. |

After migration the administrator finds everything as it is today, but now sees which account is
on which plan or custom, and can start narrowing.

**Going back.** New tables are added; old columns are not deleted. If one goes back to the
previous release, the old panel does not see the new tables and works as it does today. In the
implementation phase this is proven by a rollback trial, as D-025 requires.

---

## 9A. When a subscription ends: suspension

Owner, November 2, 2026: "If a customer's or a reseller's subscription ends, all the related
sites must be suspended. If something is suspended, it says 'this site has been suspended'. No
service, whether VPN or database, serves. Maybe they are not using it as hosting but only as a
database; we must not allow that." (Turkish original: "Müşterinin ya da bayinin aboneliği biterse
ilgili tüm siteler askıya alınmalı. Bir şey askıya alındıysa 'bu site askıya alınmıştır' denir.
Hiçbir servis, VPN olsun veritabanı olsun, hizmet vermez. Belki hosting değil sadece veritabanı
olarak kullanıyor olabilir; izin vermemek lazım.") Earlier answer: "After a certain time it is
deleted by hand."

**When.** When the subscription's end date has passed, or when the administrator or the reseller
ends the subscription. When a reseller's subscription ends, the subscriptions of all of that
reseller's customers are also suspended.

**What happens.** No service of the suspended subscription works:

| Service | While suspended |
|---|---|
| Websites | The visitor sees the "This site has been suspended" page |
| Mail | Incoming mail is not accepted; mailboxes cannot be logged in to |
| Databases | Database users cannot connect |
| VPN | Devices cannot connect |
| Scheduled tasks | Do not run |
| File access (FTP/SFTP) | Login is not possible |
| Panel | When the account owner logs in, they see only the "Your subscription is suspended; contact this person" screen |

**Nothing is deleted.** Files, mailboxes, databases and configuration stay as they are. When the
subscription is restarted, everything comes back exactly.

**Warning before the end date (alpha.128).** The owner, the reseller who manages the account and
the administrators are told a set number of days before the end date (administrator's choice:
3, 7, 10, 14 or 30 days; default 10) and again within the last 24 hours. The owner is told whom to
contact; the reseller (or the administrator, when no reseller is between) is the one who acts and
gets the button to the account's rights, where the end date is changed. Each stage is sent once
per end date; a moved or cleared end date retires the old notices, and a new date inside the
window gives fresh ones. Email follows each person's own choice (My account → Notifications).

**Deletion is by hand.** A suspended subscription appears at once in the administrator's or the
reseller's "deletable" list (K6). Only a person starts a deletion; the panel never deletes on its
own. Before deleting, what will be deleted (sites, mailboxes, databases, backups) is shown and
approval is asked.

**Safety and resilience.**
- Suspending and resuming are changes (D-025): what will change is shown first, it is done on the
  server with checkpoints, and if interrupted the same operation continues where it stopped.
- Suspension is done with each service's own standard configuration (D-022). Even if the panel is
  removed, a suspended site stays suspended and an open site stays open.
- In today's panel there is no suspending of a site; an account can be frozen, but the sites keep
  running. This section is a new part.

---

## 10. Lessons from Plesk and cPanel

Sources: Plesk Obsidian and cPanel/WHM documentation and support articles (research of November
2, 2026). Points that could not be verified stayed uncertain.

| Problem seen there | The counterpart in this design |
|---|---|
| Plesk: a subscription detached from its plan stays detached silently, plan changes do not reach it and this goes unnoticed | There are only two states and every screen names them: "Plan: Basic" or "Custom". Detaching happens with a confirmation question. |
| Plesk: the plan sync error comes late and without guidance ("limitations exceeded") | Editing a plan shows those affected before saving; the refusal message says who does what (D-024). |
| Plesk: sites using a removed PHP version give 503; old references stay in plans | A version in use cannot be removed; the removal screen shows plans too. |
| cPanel: the PHP version restriction is only on screen and is bypassed with `.htaccess` | The rule is enforced on the server (P6). |
| cPanel: an account can detach from its package, and it is unclear whether a package change reaches the accounts | An account bound to a plan is always the same as the plan; a custom account is never affected. There is no in-between state. |
| cPanel: reseller limits are off by default and invisible | Every reseller's state is written by name: Unlimited reseller, a plan or Custom. Unlimitedness is a visible choice. |
| Plesk: on transfer the receiving reseller's capacity is checked (a good example) | The same, with permission and software items added. |

---

## 11. To be verified in the implementation

This draft was prepared by reading the code. Before implementation starts, the following will be
verified:
- With which system user do a subscription's sites run on the server; does file ownership need to
  change on transfer?
- How will the additional-user triggers (`029_additional_users.sql`) allow the owner to change on
  transfer?
- Does every create and change path go through a single check? Today one database path skips the
  quota check; such paths will be listed one by one.
- How will the Unlimited plan "automatically covering newly installed versions" and the custom
  rights sets "covering only what is chosen" be stored under the same intersection rule?

---

## 12. Decisions the owner had to give

- **K1 - Role rule. DECIDED:** "Every account's rights either come from a plan or are chosen for
  that account." ROLES.md will be updated accordingly (P3).
- **K2 - Overselling. DECIDED:** The distribution may exceed the pool; the real total usage may
  not (Section 5, Reseller).
- **K3 - A customer's transfer request. DECIDED:** The customer sends a request; their reseller or
  the administrator approves.
- **K4 - Accounts without a plan. DECIDED:** An account not bound to a plan and without custom
  rights is on Unlimited (P3). When the subscription ends it is suspended, and after a certain
  time it is deleted by hand (Section 9A).
- **K5 - The Unlimited plan and new arrivals. DECIDED (owner, November 2, 2026):** The Unlimited
  plan automatically takes everything new that the administrator offers; if it does not, its name
  cannot be Unlimited. For third-party software the security gate is the "offering" step (Section
  4.4).
- **K6 - The deletable list. DECIDED:** Owner: "Let the suspended account go straight onto the
  deletable list; we will delete by hand anyway." (Turkish original: "Askıya alınan hesap hemen
  silinebilir listesine düşsün; zaten elle sileceğiz.") There is no waiting period; deletion is
  always by hand and with a preview.
- **K7 - End date. DECIDED:** Owner: "In the future there will be a payment and subscription
  system, prepare for it. The end date can be infinite for now, but when the subscription system
  comes there will be an end date." (Turkish original: "İleride ödeme ve abonelik sistemi olacak,
  ona göre hazırlık yap. Bitiş tarihi şimdilik sonsuz olabilir, ama abonelik sistemi gelince
  bitiş tarihi olacak.") Today every subscription has a start date and an end date that **may be
  empty**; if empty, the subscription is infinite and is ended only by hand. The administrator and
  the reseller can enter an end date. When the payment system comes, it will manage the end date;
  suspension (Section 9A) uses the same path. As preparation, the subscription record carries
  these fields from the start: start, end (may be empty), status (active, suspended, ended),
  suspension reason (expired, manual, payment) and suspension time. Price, period and payment
  fields come with the payment system; they are not added now as empty fields (honesty rule).

---

## 13. Implementation (owner, November 2, 2026: "hepsini yap" - "do all of it")

All the parts ship in **one release** (alpha.117); the parts are written at the same time and
tried once at the end of the release:
1. **Data model and migration:** rights set tables, the two Unlimited plans, migration of existing
   records, subscription dates and status.
2. **Server-side gates:** every choice and creation path applies the intersection rule; refusal
   messages say who does what; the reseller pool limits real usage.
3. **Screens:** the account creation form, the plan editing preview, the subscription page, menu
   and tab hiding, the "My plan" card.
4. **Suspension:** with each service's own configuration, reversible.
5. **Transfer:** pre-check, preview, request and approval.
6. **File access:** FTP (TLS), SFTP, permission-bound SSH; closed to its own folder.

Trial: tests of the changed parts, GitHub checks, and once at the end of the release an update, a
rollback, a suspension and an SSH sandbox trial on a real server.

**Out of scope:** price, period and payment; OS disk quota; moving a single domain between
subscriptions. Traffic measurement followed in alpha.118 (section 14).

---

## 14. Limits made real (alpha.118, D-044; owner, November 3, 2026)

**Traffic.** What the websites send to their visitors, per calendar month (server time), reset
on the 1st. Measured from a small second access log per website that nginx writes for
CelikPanel; the owner's own logs are untouched. Collected every 5 minutes, so a site can pass
its limit by what it sends in one interval; the screens say so.

| Level | What happens | Who is told |
|---|---|---|
| 80% | Nothing closes | Customer, its reseller, administrator |
| 100% | Only the websites show "traffic limit reached" (503). Mail, databases, file access keep working | Customer, its reseller, administrator |
| 1st of the month, or limit raised | The websites open again by themselves within minutes | - |
| Reseller pool full (K2) | Every customer of the reseller gets the 100% action | Reseller, administrator, each customer |

**Disk.** The real use of a subscription: site files, mail and databases, measured at the lowest
priority every 6 hours (every hour when the hosting file system has less than 10% free, and
soon after a restore, an import or an app install).

| Level | What happens |
|---|---|
| 80% | Notice to the customer, its reseller and the administrator |
| 100% | No new domain, mailbox, database, app install, manual backup or restore; new uploads close at once (file manager, FTP and SFTP read-only, PHP `file_uploads` off); the sites keep running. Notice with the suspension date |
| 5 days over | Notice: suspension in 2 days |
| 7 days over | The subscription is suspended (alpha.117 suspension, cause "disk") |
| Under the limit again | The disk cause clears by itself; other causes (manual, reseller, end date) stay |
| Operator resumes | The disk cause clears and a new 7-day period starts |

CelikPanel never changes fstab, the kernel command line or file system flags; project quotas set
up by the owner are only detected. Hard OS limits are an open item. An SSH account keeps its
command line (it cannot be made read-only). Backups are stored outside the subscription and are
not counted; scheduled backups keep running on a full disk.

**Mail.** Each mailbox's size is enforced by Dovecot's own quota plugin (both dialects); Postfix
asks Dovecot before accepting mail, so mail to a full mailbox is refused (552). This keeps working
without CelikPanel. At 90% the mailbox user gets one message (English and Turkish) per crossing,
from Dovecot's own quota warning and an hourly systemd timer running the same script.

**Migration.** The traffic limits stored before were never shown or applied; they became
unlimited (migration 057) and the administrator is told once.

## 15. One store per offer, no silent ticks (alpha.130; owner, November 8, 2026)

The administrator could not tick "Remote access to databases" in Users → Offered: the tab wrote
every item into the hidden list (`admin_hidden_offerings`), but an opt-in permission is offered
only in `admin_offered_permissions` (the store its own switch writes). The server answered 200,
nothing changed, and the tick fell back without a word. The same happened to uploaded programs and
Python lines (offered with their risk summary in Store → Catalog management) and to a PHP or
Node.js version withdrawn for security.

What changed:

- **Every item has one store, and the Offered tab writes it.** `permission:<opt-in>` goes to the
  opt-in store with the same audit and effect as its switch (withdrawing remote database access
  closes what is open). The remote database switch, the nginx directives card and the Offered tab
  read the same value in both directions.
- **What the tab cannot change, it does not pretend to.** Uploaded programs, Python lines and AI
  apps are shown with their state and a link to Catalog management; the server refuses a change
  of them there with `OFFERED_IN_CATALOG` (409) and the action path. A withdrawn version is
  refused with `VERSION_WITHDRAWN` (reason `offer`, a link to the component's page); hiding it is
  still recorded, so it stays hidden after the emergency.
- **Every answer carries the item's state as the gates read it** (`item: {id, offered}`); a
  screen that sees another state than the one asked for says so beside the list.
- **Entries an earlier release wrote into the wrong store are folded on the first read.** Every
  read treats such an entry as "not offered" (what it did); the first read moves it into its own
  store as a withdrawn offer in one transaction and records `offering.stale_entries_moved`.
  Nothing is opened by the fold. In the rare case where remote database access was on at its
  switch but hidden in the tab, the switch now reads off, matching what customers already had;
  the administrator turns it on again in one click.
- **Hints name the right screen** (Users → Offered, or Store → Catalog management, or the security
  withdrawal); an item a subscription's reseller lacks says so with the reseller's name, beside
  the item and on the account's current state. The remote API row says when the server switch is
  off.
- **Permissions stand under the same topics on every rights screen** (Domains and DNS, Mail,
  Databases, Sites and PHP, Files and access, Applications, Security and certificates, Backups,
  Account, team and API), sorted inside a topic by the label in the reader's language
  (`Intl.Collator`, Turkish rules in Turkish).
- **Limits of site settings:** "Customers may change it" is offered only for keys whose value a
  customer chooses (the PHP settings); the other keys are limits only (a stored "fixed" for them
  had no effect and now reads as editable; the server refuses it with
  `SETTING_NOT_CUSTOMER_CHOSEN`). The section has one Save that names the rows it will save and
  keeps a row's error beside the row.

No migration: the fold is a data move inside existing `panel_settings`, `runtime_offerings` and
`service_app_offerings` rows.
