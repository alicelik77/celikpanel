# Strategic Decisions

*Project record · [Türkçe](DECISIONS.tr.md)*

Durable record of the **why** behind big directional choices — the reasoning
we do not want to re-derive from scratch each time the question resurfaces.
Code decisions live in git; this file is for strategy. Newest first.

> **Erratum on dates (recorded 2026-10-09).** The date line of D-029 ("October 10, 2026")
> and the reference in it to the "entry of 2026-10-10" are not calendar dates. D-029 was
> committed on 2026-10-09 at 05:57 (`faa5ef085`, local time, UTC+3). Work rounds were
> labelled 2026-10-10, 2026-10-11 and 2026-10-12 by raising the label once per round
> instead of reading the clock; the rounds were committed on 2026-10-09 (2026-10-10:
> 00:45-05:57; 2026-10-11: 08:05-09:12; 2026-10-12: 09:12-13:06). The labels stay, because
> entries cite each other by them. The mapping, the commits and the three evidence
> directories named with the same labels (`set1-20261010`, `set2-20261011`,
> `set3-20261012`, run on 2026-10-08 and 2026-10-09) are in the erratum at the top of
> [OPERATION-GUIDANCE.md](OPERATION-GUIDANCE.md). This file has one affected entry,
> D-029. Entries written after this note use the clock date; a dated entry from 10, 11 or
> 12 October 2026 other than D-029 is genuine.

## D-058 · A site's program asks the virus scanner through a door of its own, never the scanner itself

*2026-12-24 · Owner's direction of 24 December 2026 · schema 91; comes with v0.1.0-beta.10; no installed panel changed*

**The owner's words**: "panelden herkesin yapabileceği bir çözüm olmalı." (there must be a solution anyone can
use from the panel). Until now a program run by a site could reach the scanner only after a root command.

**Decision.**

1. While mail is scanned, the scanner's own socket is closed to every site, and no site's account ever joins
   the scanner's group: whoever connects there can stop an older clamd, have it read other files or keep it
   busy. Where mail is not scanned, the socket is as the scanner's package sets it, and a site can reach it
   past the door; the switch then says only whom CelikPanel lets through.
2. Programs get a door instead: a small filter with a socket of its own that passes `PING`, `VERSION` and
   `INSTREAM` and refuses everything else before the scanner. It limits size, connections, uploads and time,
   has one scan at a time for an account, and in all scans one file for every two processors at once, at least
   one and never more than four. When every place is taken, an account that has none gets one from the account
   that holds most, and a scan goes to the account that scanned least recently. The limits count accounts, not
   customers: many sites get more turns than one, but cannot hold every place.
3. Who may pass is told by the kernel (the account of the connecting process), against one list the server's
   owner can read and edit, `/etc/celikpanel-virus-door/list/accounts`. An account that is not on it is refused
   by the kernel before it reaches the door. The list and the files that name a program are closed to every
   site, for they tell who else is on the server. The right belongs to the site's account, because its
   programs, its PHP and its tasks run with that one account.
4. The permission is a switch on the program's page, off until somebody turns it on. The site's own customer
   may; one line in the code makes it the administrator's alone (`virusDoorMayChange`).
5. The door is a native service with its own program file and list, and goes on without the panel and the
   Agent (D-022). A missing scanner never keeps a program from starting. A door its owner disabled stays off;
   a change of CelikPanel's own that was cut short is finished by the next one (D-025).
6. It belongs to the antivirus role, not to ClamAV (D-056): the scanner's half is `clamAVDoorScanner`; another
   antivirus brings only that half.

**Not chosen.** Adding the account to the group `clamav`: it opens every command. Scanning by the Agent for
the program: it would end with the panel. systemd socket activation: without a scanner every question would
start a service that fails instead of being refused at once.

**Unchanged.** Mail's scanning, clamd's settings and its socket's mode. The panel does not scan a site's
uploads by itself.

**Not a statement of shipped capability.** The release notes say what a version carries. This entry
authorizes no live configuration or assistant-side update of an installed panel.

## D-057 · The panel speaks nine languages before 1.0, from one list and through one script

*2026-12-24 · Owner's decision of 24 December 2026 · the ground, Spanish and German come with v0.1.0-beta.9; no installed panel changed*

**Decision.**

1. The panel itself speaks the nine languages of its website before version 1.0. Turkish and English
   are there; Spanish and German come in beta.9. French, Portuguese, Russian, Chinese and Arabic, which
   is written from right to left, come after beta.10, one at a time.
   *Changed on 25 December 2026 by the owner:* the panel is offered in English and Turkish for now.
   Spanish and German leave its language menu, their files stay, and the further languages wait; a
   kept choice of Spanish or German reads English and counts again when the language returns.
2. There is one list of languages: `web/src/i18n/languages.ts`, with the same list for the server in
   `internal/languages`; a test holds the two together. Whatever depends on the language asks it. No
   screen, letter or page names languages of its own.
3. English and Turkish are written by hand. Every other language comes only through
   `web/scripts/translations.mjs`, from the words of `docs/languages/GLOSSARY.md`. Nobody edits its
   files by hand. A text a person reads has a key and does not stand in the code.
4. A language is offered only when it is complete: a test refuses one with a missing sentence or one
   made from an older English sentence.
5. A letter to an account is in the language its owner chose in the menu; without a kept language it
   stays in English and Turkish together. The kept language decides nothing else: rights, sessions and
   sign-in do not read it.

**Why.** The panel is made for the whole world. With two languages written beside each other in the
code, every further one would have been a change of every screen; with one list and one script it is
a translation.

**Unchanged.** The documents in this repository stay in English and Turkish. What still speaks only
those two stands in the release notes' known limits.

**Not a statement of shipped capability.** The release notes say what a version carries. This entry
authorizes no live configuration or assistant-side update of an installed panel.

## D-056 · Every service is a role that more than one program can fill

*2026-12-19 · Owner's direction of 19 December 2026 · a rule for new code; nothing a person can see changes with this entry; no installed panel changed*

**The owner's words** (19 December 2026): "Sistemdeki her servisin alternatifi olabilir. hiçbirşey
vazgeçilmez değildir. postfix gibi bir servise bağlı sistem kurman hata idi. her zaman alternatifler
gelebilir. Bunu unutma."

**The owner's reason**, the same day: "bizim felsefemiz özgürlük." (our philosophy is freedom): the
server's owner chooses the program for each job and is never tied to one program, one provider or to
CelikPanel itself (D-022). A choice that stays closed has a real reason shown on the screen.

**Decision.**

1. Every service the panel manages is a role, not a program: delivering mail, mailboxes, the web
   server, DNS, file transfer, spam filtering, mail signing, webmail, the firewall, blocking of
   attackers, certificates, databases, the PHP runtime, scheduled jobs. No program is indispensable.
2. A feature says what the panel wants in the panel's own terms. Exactly one place per role turns
   that into the installed program's native configuration. A feature's own code does not write a
   program's files or run its commands.
3. New code never adds a direct dependence on one program. A slice that touches a role either goes
   through that role's one place or builds it for the part it touches; the reviewer checks this.
4. A second program for a role pays only for its own half, and the first program's tests are its
   acceptance cases.
5. What exists is not rewritten at once. A role gets its one place when a second program is wanted
   or when the role is next touched. The owner confirmed this on 19 December 2026 ("bu yapısal
   sorunu zamanla çözmemiz lazım"): the dependence on single programs is a structural debt that is
   closed over time, role by role, and is not dropped.

**Why.** The panel was written against Postfix and Nginx alone, and making Exim and Apache real
choices (D-055) cost the splitting of every mail and web feature in two.

**Unchanged.** The one place writes the program's native configuration and the service runs without
the panel (D-022); official distribution packages and security come first; there is no Components
row for a program the panel cannot install and manage, and no row is opened as a package-only install
(D-055).

**Not a statement of shipped capability.** On 19 December 2026 the mail server has its one place
that answers which program is managed and the web server's is being built (D-055's slices); DNS has
two programs; every other role has one program and no such place yet. This entry authorizes no live
configuration or assistant-side update of an installed panel.

## D-055 · Every program listed in Components can be installed; Exim and Apache become real choices

*2026-12-19 · Owner's decision of 19 December 2026 · direction and plan; nothing a person can see changes with this entry; both rows stay closed until their work is complete; no installed panel changed*

**Context.** On 23 July 2026 Exim and Apache entered the catalogue with an Install button that
installed the package and nothing else. On 28 July 2026 (`50b14b365`) four rows were closed with a
stated reason (Apache, Exim, BIND, vsftpd), because the package alone gave no working sites or mail.
BIND and vsftpd were opened again when their work was written; Apache and Exim were not. On 18 and
19 December 2026 the owner met Exim twice: Debian 13 brought it, which closed Email in the first setup
of one of his servers, and the other server's Components page listed it as "Conflicts with Postfix"
although the panel could not install it in any state.

**The owner's words** (19 December 2026): "componentsler de olupta kuramayacağım şey ne demek.
saçmalık. hepsini kurabilmeliyim. çakışan bir durumda kuramam sadece. postfix yoksa eximi kurarum.
ngix yoksa veya başka engelleyici bir sunucu yoksa apache yi kurarım." and "exim ve apache yi
kurulabilir yap".

**Decision.**

- A program listed in Components, or in the first setup's list of components, can be installed from
  the panel. The only reason a person sees for a closed row is a real conflict: the same place is
  already taken by an installed program. "Panel integration pending" is no longer a state a person
  sees.
- **Exim becomes a real second mail server.** When Postfix is not installed, Install gives working
  mail on Exim: domains, mailboxes, sending with a password, TLS, signing, spam filtering and limits,
  under the same rules as on Postfix (D-046 included).
- **Apache becomes a real second web server.** When no other web server is installed, Install gives
  working sites on Apache, with the isolation between customers that sites on Nginx have.
- "Installed means working" stands. Neither row is opened as a package-only install. Each stays
  closed in the code until its work is complete and checked on real systems; the work reaches `main`
  in slices behind that closure.
- Until then, and by the same rule wherever a distribution cannot carry a program, a program the
  panel cannot install is not listed while it is not installed. Installed, it is listed, says that
  CelikPanel does not manage it and names what it blocks.
- A slice that touches authentication, relaying, TLS, the isolation between customers or anything
  reachable from the internet is a security lane: two independent reviews and a short check on a real
  system. Everything is checked together on Debian and Ubuntu before it is published (the owner's
  rule of 13 December 2026).

**Open, the owner's.** (1) What a site's own `.htaccess` files may change on Apache; the isolation
between customers depends on it, and it is decided after the facts are measured on a real system.
(2) On a system that brings Exim itself, what the first setup preselects, and whether choosing Postfix
there lets the panel remove Exim on the owner's confirmation on the screen (today the panel only
writes the command; D-022).

**What it supersedes.** The closure of 28 July 2026 as a lasting state for Apache and Exim. D-050
(the PHP database tools are replaced by CelikDBManager) and D-051 (Arch Linux is experimental) are
unchanged.

**Why.** A row that is listed and cannot be installed reads as a broken product, and "conflicts
with" on such a row says something untrue: removing the other program would not make it installable.
The owner asked for the second mail server in July; the place was kept and the work was not done.

**What this does not do.** It opens nothing by itself, changes no installed server and authorizes no
live configuration or assistant-side update of an installed panel. D-022, D-024, D-025 and the
user-only update rule remain binding.

**Amendment, 19 December 2026 (the owner's answers).** (1) "ilk kurulum sorsun, postfix önerilen
olsun": on a server that came with Exim, the first setup asks which mail server the server uses,
and Postfix is the recommended answer. Choosing Postfix removes Exim as the owner's confirmed
action on the screen, after the screen has shown what is deleted (its packages, its configuration
folder with the place where his added files are kept) and how many messages wait in its queue,
which are never delivered and whose files stay in `/var/spool/exim4` until he deletes them (measured
on Debian 13). Only the package `bsd-mailx` goes along with Exim, on Debian and Ubuntu, and only on
the owner's confirmation, which names it (measured on Debian 13: it needs a mail server, so the
package manager removes it with Exim). Every other package the package manager removes with Exim as
no longer needed is named in the same confirmation. Any other package that would go with Exim stops
the removal. Keeping Exim leaves it untouched and e-mail not set up by the panel. Exim as a choice
of its own appears
only when its row opens. This narrows D-022's "the panel never removes" for this one case: the
removal is never silent and never the panel's own decision. (2) On `.htaccess` the owner left the
decision to the builder ("Dikkatli olarak doğrusunu yap"): Apache under CelikPanel never reads
`.htaccess`, on any server. Measured: a rewrite rule in `.htaccess` runs a request through another
site's PHP and reaches services on the loopback address; a safe subset of directives is not known.
What sites need from it comes from the panel instead (its own rules for known applications,
screens for redirects and protected folders, a notice naming a site's `.htaccess` files whose
rules do not apply). (3) The owner then asked for a safe way to give `.htaccess` and approved it
the same day ("evet ekle"): the panel itself reads a site's `.htaccess`, checks every line, writes
the harmless ones into the site's own configuration and shows on the site's page each line it did
not take, with the reason; Apache still never opens the file. A rule that restricts access and
cannot be carried over closes its folder instead of leaving it open. This work must be in `main`
and checked before Apache's row opens. (4) The owner changed the row rule for Apache the same day
("evet apache'yi önce siteler için aç"): Apache's row opens first for websites. It opens when static
and PHP sites, the site settings (redirects, protected folders, web settings), the panel's reading
of `.htaccess`, certificates with their renewal, and everything the reviews listed as to be closed
before the row opens are in `main` and checked on real systems. Applications that run behind the web
server (Node.js, Python and the like, and proxied sites) and webmail follow on Apache servers in
later releases; until then the screen says on such a server that this is not available on Apache
yet, with the reason and what the owner can do. "Installed means working" stands for everything the
row offers: nothing is offered that does not work. Exim is unchanged: its row opens when its whole
work is in `main` and checked. This is not a statement of shipped capability; Apache's row stays
closed.

## D-054 · A Node.js download is installed only when the publisher's signature verifies

*2026-12-16 · Security lane before the first beta (the owner's rule: no known security hole) · in source with component tests; the real-system check is open; no installed panel changed*

**Context.** The Agent installed Node.js from `nodejs.org/dist/` and checked the archive only
against `SHASUMS256.txt` fetched from the same origin over TLS. Whoever could serve that origin
(a compromised mirror, an intercepted TLS session) could serve both the archive and the sum.

**Decision.** `SHASUMS256.txt` is used only when its detached signature, `SHASUMS256.txt.sig`
from the same folder, verifies against a Node.js releaser's public key pinned in
`cmd/agent/node_release_keys.go`; the archive is then checked against that signed list. Every
Node.js install goes through this one verifier: a first install, another line, a newer patch and
the setup wizard's choice. The detached binary signature was chosen over the clear-signed
`SHASUMS256.txt.asc` because it covers the file's exact bytes and needs no clear-text
canonicalisation. The webmail's verifier could not be reused: `golang.org/x/crypto/openpgp`
cannot read EdDSA keys, and most current releasers sign with Ed25519. The new verifier reads only
what Node.js uses (version 4 keys and signatures, RSA of at least 2048 bits and Ed25519,
SHA-256/384/512, a binary-document signature) on x/crypto's packet framing; no new dependency.

**What is pinned.** Only the eight current releasers the README of `nodejs/node` lists on 16
December 2026 (Antoine du Hamel, Juan José Arboleda, Marco Ippolito, Rafael Gonzaga, Richard Lau,
Ruy Adorno, Stewart X Addison, Ulises Gascón, the last with his signing subkey). Each key is the
file `nodejs/release-keys` publishes, with the releaser's name, the full fingerprint written
beside it, its source and the date; a test fails when the material does not give that
fingerprint, or when a key Node.js reported revoked is pinned. Marco Ippolito's new key came from
that repository's open pull request #61, its fingerprint checked against the README. His previous
key `CC68F5A3106FF448322E48ED27F5E38D5B0A215F` is not pinned: its private key was on a machine
where malware ran on 9 December 2026 and Node.js revoked it as compromised (`nodejs/node` commit
ad642ad, `nodejs/release-keys` pull request #60). Line 20 is therefore no longer installable: its
newest release, v20.20.2 (signed on 24 March 2026), is signed only with that key, and the line has
been past its end of life since 30 April 2026. The panel offers the three newest LTS lines (26, 24
and 22 on 16 December 2026, each newest release signed by Antoine du Hamel); a Node.js 20 runtime
already installed on a server is shown as before and keeps running, and it is offered no newer
patch.

**How a releaser change reaches servers.** Nothing is fetched at run time. The pinned list is the
panel's own trust decision: a key enters it and leaves it only by a CelikPanel release that
changes the list, installed by the server's owner from the panel's own update screen. Key expiry
and revocation are not read at run time, and the published key files cannot be relied on for
them: the file of `CC68…215F` still carried no revocation when Node.js had revoked it.

**What is refused.** A signature that cannot be fetched, does not verify, is not a version 4
binary-document signature with a creation time and an accepted hash, carries an unknown critical
subpacket, has expired, or was made by a key that is not pinned; a list that does not name the
archive or names it twice differently; an archive that differs from the signed sum. Nothing is
installed, and the screen tells three cases apart: could not be fetched (try again); wrong
signature or unknown key (never from another source; a panel update brings new keys); archive
not matching the signed list. A refused download installs nothing: no other release is tried in
its place, so the release the D-043 withdrawal list was checked for is always the one installed.
The signed document must consist of checksum lines only (a lower-case SHA-256, two spaces, a file
name); any other line refuses it as a wrong signature, so a releaser's signature over some other
text cannot pass for a release. The archive download stops at 256 MiB (the checksum list at
64 KiB, the signature at 16 KiB); a larger file is refused with the archive sentence and nothing
is left on disk. A release whose signature was refused is not downloaded again, and the runtime
drawer does not call it available, for a day (held in memory; a panel update clears it).

**Not in this decision.** WordPress, the catalogue applications and Python wheels have their own
download paths; they are separate work. `install.sh` builds with a Node.js archive whose checksum
is pinned in the script itself and is not affected.

**Evidence.** `cmd/agent/node_release_signature_test.go` (the real signatures of v26.15.0,
v24.24.0 and v22.24.0 verify; the real v20.20.2 signature by the revoked key is refused; keys made
in the test for every refusal; nothing else is tried after a refusal; the archive limit; a signed
document that is not a checksum list; an RSA key below 2048 bits; the day's hold),
`cmd/agent/node_patches_test.go` (a line no longer offered is offered no newer patch),
`cmd/panel/node_release_signature_test.go`, `web/tests/node-signature.test.mjs`. A real install
of one Node.js line and a refused one on a real system are still open.

## D-053 · A site's folder is named after its domain: `/var/www/celikpanel/sites/<domain>`

*2026-12-13 · Owner's order of 13 December 2026 · in source with component tests; the real-system checks are open; no installed panel changed*

**Context.** A site's real folder was `/var/www/celikpanel/subscriptions/<subscription
number>/sites/<domain number>`. The numbers reached what people read: the host path on the
General settings page, unit files, logs, and the folder that file access binds. The rule written
at the top of `internal/hostingpath` was "Paths are derived from database identities, never from
tenant-controlled text."

**The owner's words** (13 December 2026):

- "betaya sıkıştır. /7 görünmesi saçma sapan birşey." ("Squeeze it into the beta. Showing /7 is
  nonsense.")
- "/var/www/celikpanel/sites/peptamino.net daha doğru gibi" ("/var/www/celikpanel/sites/peptamino.net
  seems more correct.")
- "zaten tüm sunucuları silip tekrar yükleyeceğiz. eskiye dair bir istisna kalmasın" ("We are
  going to wipe all the servers and install them again anyway. No exception for the old may
  remain.")
- "her site her zaman birbirinden izole olmalıydı zaten. bir site bir hesaptan başka bir hesaba
  devredilebilir de olmalı." ("Every site should always have been isolated from the others anyway.
  A site must also be transferable from one account to another.")

**Decision.**

- A site's home is `/var/www/celikpanel/sites/<domain>`. The `sites` folder is `root:root 0711`;
  the home keeps its owner, group and mode (`<site account>:<web group> 0750`); the WordPress
  staging folders in `sites` are root's, `0700`. No subscription folder is made any more.
- The name is the canonical domain name the Panel reads from its own database row for the domain
  that passed the request's ownership check. Every request that acts on a site's folder carries
  it, and the Agent refuses a request without it. The Agent accepts a name only when
  `CanonicalFQDN(name) == name` and answers anything else with a typed refusal; it never repairs
  a name.
- Every wall that was keyed by the two numbers is keyed by the name, each with a test that fails
  when its check is removed or loosened ([TENANT-ISOLATION.md](TENANT-ISOLATION.md) §3b).
- Still keyed by numbers: the certificate check folder, the backup store and its records, unit
  names, sockets, the traffic log, database names and the `subscription=` key of the file access
  record.
- A subscription's disk use is the sum over the homes of the sites the Panel names. A missing home
  is reported and makes the measurement partial; a partial measurement under the limit lifts
  nothing (D-044). The domain's health line names the missing site folder: the administrator
  reads it with what to do (put the folder back from a backup, or delete the site if it is no
  longer used), the customer and the reseller read whom to contact, and My plan names it too.
- A domain deleted and added again meets the same folder. Adding it is refused while the folder
  or the site's account is still there; the administrator reads the folder and what to do, a
  customer or reseller reads that the provider puts it right, without a path.
- No screen shows `subscriptions/…` or a site's number as a folder. The host path of the document
  root is shown to the administrator only; a customer or reseller reads the folder as the logins
  see it.
- Nothing is converted. An update stops in its first check, with nothing changed, while
  `/var/www/celikpanel/subscriptions` has any entry; the update screen and the recovery tool say
  that nothing changed, the websites keep running on the current version and the version is
  installed on a newly installed server.
- No database change: the column that holds a site's document root holds the new shape.

**What it reverses.** The rule "paths are derived from database identities, never from
tenant-controlled text" is replaced by: a site's paths are derived from its canonical, unique,
never-renamed domain name, read from the Panel's own row. D-052's sentence "This decision does not
change the site's real home or the account's passwd home" is superseded: both are now
`sites/<domain>`, file access binds that folder, and nothing else of D-052's layout changes.

**Why the name is safe.** Canonical: lower case, no trailing dot, only letters, digits, hyphens
and dots, so it has no `/`, no `..` and no leading dot and cannot climb out of `sites` or meet a
staging folder. Unique: the Panel's database holds one row per name, case ignored. Never renamed:
nothing in CelikPanel renames a domain, so a site moved to another account keeps its folder, which
is what the owner asked for. It is read from the Panel's own row, never from a request. What an
account outside a sandbox learns, whether a folder for a domain exists, is what the name service
already publishes.

**Why an update is refused rather than converted.** The owner wipes and installs every server
again; code that converts would serve one moment and stay as an exception for the old. A refusal
before anything is stopped keeps the server exactly as it was.

**Amendment of 14 December 2026: the home's mark** (fix round after the two reviews of this
lane). A name-keyed folder lets a request meant for one site reach a later site of the same name
(a domain deleted and added again by someone else). So:

- CreateSite writes a root-only mark on the home right after making it, before anything else:
  the extended attribute `trusted.celikpanel.site` holding the domain's id and the creation
  request's identity (128 random bits the Panel draws for each creation). Only a process with
  `CAP_SYS_ADMIN` reads, writes or removes it; the site's account, which owns its home, sees no
  such attribute and cannot set one. A file system that refuses it refuses the site, typed, and
  the just-made empty home is removed.
- Every removal of a home proves the mark. A creation's compensation (the Panel's answer lost, a
  refusal, a later failure) sends the creation's identity and removes the home, its account, its
  vhost and its logs only when the mark holds that identity; with no home it acts on nothing of
  the name. A person's deletion removes them only when the mark holds the domain's id (or the
  home is already gone). A home without the mark, or with another, is left; the Panel's records
  go, the audit log names the folder, and the administrator reads the folder kept and why. What
  is keyed by the site's own ids (its application unit, PHP pool, limits, tasks, staging
  folders, certificate check folder) goes in every case.
- File access opens, changes, closes and revokes only when the home's mark holds the request's
  domain id, and only a record whose ids name that site; anything else is refused and changes
  nothing. A queued database-password change writes an application's configuration only when the
  mark holds the application's domain id.
- Every queued, retried or resumed step that sends a site's name reads the domain's row again by
  its id right before it is sent (transfer rotation: the site account and the database user's
  application; suspension: the site account and the mail domain); a row gone or holding another
  name or subscription ends the step as for a site that no longer exists.

**Amendment of 14 December 2026, later: the last fix round** (after the independent re-read of
the first fix round). The mark is not enough when a step only names the site. So:

- The Agent proves the site for every step that is given a site's name: the step is sent with
  the domain's id, and the Agent reads the home's mark under a lock of that id before it reads
  or writes anything of the site (backups and their restore, file access and its state, the
  site's settings, tools and applications). A home that is missing, has no mark, holds another
  site's id or cannot be read refuses the step, typed; nothing was read or written. The
  administrator reads the folder and what to do; a customer or reseller reads that the provider
  acts. A step and the site's deletion exclude each other on the domain's id.
- A folder without the mark is not half deleted: before a person's deletion places its marker
  or changes anything, the Panel asks the Agent to check the site; a home that exists without
  the mark, or whose mark cannot be read, refuses the deletion and nothing is changed. The
  administrator reads that the folder must be moved out of the sites folder first.
- A deletion closes sign-in first: the account is locked and expired, its line leaves the file
  access record and its additional logins lose their passwords; then every process of the
  account is ended through a descriptor of it (SIGTERM, then SIGKILL) and proved gone; only then
  are the access folder, the account and the home removed, and the home only when the account's
  removal succeeded or there was none. A process that cannot be ended stops the deletion with
  its own reason; the next deletion goes on from there.
- Removal and counting have no depth at which they give up: both walk by descriptor with a
  verified chain of the folders they are in, and a tree larger than one pass is removed over
  several passes.
- A count that cannot finish restricts: a start folder's temporary folder that holds too many
  entries to count keeps uploads restricted until what is not needed there is deleted, as for a
  site over its disk limit.
- A file system that does not keep the mark refuses the site's creation with its own answer;
  "nothing was created" is said only after the take-back was confirmed.

## D-052 · File access shows the site under its domain name, in a root of its own

*2026-12-13 · Owner's order of 13 December 2026 · in source with component tests; the real-system checks are open; no installed panel changed*

**Context.** A person who connected to a site's files with SFTP, FTP or the command line landed
in `/7`, the site's number, inside the subscription's `sites` folder. FTP programs opened `/`
first, which answered "Permission denied", so the panel asked for a default remote folder
"/7" as a required step. Two sites of one subscription shared that root.

**The owner's words** (13 December 2026): "/7 görünmesi saçma sapan bir şey." ("Showing /7 is
nonsense.") He approved the design in plain words: every site account enters a closed folder
of its own that holds only its own site under the domain name; the person sees
`/peptamino.net`; the number is nowhere; addresses saved in people's programs with the old
`/7` keep working; "her site her zaman birbirinden izole olmalıydı zaten" ("every site should
always have been isolated from the others anyway"); and a site must remain transferable from
one account to another.

**The owner's words later on 13 December 2026**, after the first build:

- About the shortcut under the old number that kept a saved folder working: "bu olmasın."
  ("There should not be this.")
- "zaten tüm sunucuları silip tekrar yükleyeceğiz. eskiye dair bir istisna kalmasın" ("We are
  going to wipe all the servers and install them again anyway. No exception for the old may
  remain.")

What follows for file access: it has one layout, the account's own root with the site under its
domain's name. There is no shortcut under a number, and nothing keeps, moves or converts an
earlier layout; an address saved with a number is not kept working. When the own root cannot be
made, opening or saving access is refused and nothing is left behind.

**Decision.**

- Every account with file access is closed into `/var/www/celikpanel/access/<account>` (root and
  the account's own group, 0750), where the site's home is bound, `nosuid,nodev`, onto a folder
  named after the domain. SFTP and the command line start there; FTP starts in the root, where
  it is the only folder of the site.
- The binding is one plain systemd unit per account running util-linux `mount`, ordered before
  sshd and vsftpd; nothing of CelikPanel runs at boot for file access (D-022). The mount is
  proved before anything names the root.
- This decision does not change the site's real home or the account's passwd home; the domain
  name is validated before it is used as a folder name. (Later the same day D-053 moved both to
  `/var/www/celikpanel/sites/<domain>`.)
- The sshd drop-in's record line names the domain (`name=<domain>`, required); a line without a
  valid name is not read, like any other line that cannot be read. No database change.
- Opening or saving access is refused, with the reason, who acts and the next action, when the
  account's group has other members, the domain's name cannot name a folder, the folder cannot
  be attached, or the account's unit was changed by hand; nothing is opened and nothing is left
  behind.
- A customer or a reseller never reads a host path, a unit or a number; the folder in programs
  is optional.

**What it supersedes.** D-042's sentence "every user is jailed to their own subscription folder"
for FTP, SFTP and SSH: each account is now jailed to a root of its own that holds only its own
site. The required "default remote directory /<domain id>" step and the start folder
`/<domain id>` of earlier releases. Additional logins (docs/FTP-LOGINS.md) are unchanged. The design and its checks are in [FILE-ACCESS-VIEW.md](FILE-ACCESS-VIEW.md).

**Why.** A number means nothing to a person and made every program need a manual step; a root of
one's own isolates the sites of one subscription from each other as well. Placing the roots
under the hosting base keeps them hidden from every sandboxed program (they hide the whole
hosting tree) and keeps file access working at boot without CelikPanel.

## D-051 · Arch Linux is experimental in the first beta; release candidates are tried on Debian and Ubuntu

*2026-12-06 · Owner's decision of 6 December 2026 · words only (the site's systems table, the installer's line on Arch Linux, the panel's system description); no code path changes; no installed panel changed*

**Context.** CelikPanel installs on Debian, Ubuntu and Arch Linux. Each release's lab ran on the
Debian and Ubuntu pair, and work that concerned Arch Linux alone took a lab of its own. No installed
Arch Linux server is known, and that work was delaying the first beta.

**The owner's words** (6 December 2026), asked whether Arch Linux is needed when its trials take
time: "arch deneysel" ("Arch is experimental").

**Decision.**

- In the first beta Debian and Ubuntu are the fully supported systems; Arch Linux is
  **experimental** ("deneysel"): CelikPanel installs and runs on it as it is today.
- Release candidates are tried on Debian and Ubuntu only. A problem that exists only on Arch
  Linux does not hold a release back. A security hole on Arch Linux is still closed.
- The installer still installs on Arch Linux; no code path changes, nothing is refused.
- The wider direction, more Linux systems later, is unchanged.

**What it supersedes.** Nothing. D-004 (its amendments: Arch as a development target, the agent's
pacman layer), D-020 (pacman as a proven package family), D-028's amendment of 30 October 2026
(PowerDNS on Arch), D-038 §17 (Arch rolling, "development" in the supported-release list), D-040's
amendment of 30 October 2026 (certificates measured on Arch) and D-044 (its lab trial on Arch)
name Arch Linux as a system; their technical content stands. Only what a release is tried on
changes, and the word a person reads for Arch Linux's status.

**Why.** The owner wants the first beta out soon; the servers in use run Debian and Ubuntu. Calling
Arch Linux experimental says plainly what is tried and what is not, without removing it.

## D-050 · CelikDBManager replaces phpMyAdmin and phpPgAdmin, inside the first beta

*2026-12-06 · Owner's decision of 5 December 2026 · design in [DBMANAGER-JOIN-DESIGN.md](DBMANAGER-JOIN-DESIGN.md); released in v0.1.0-alpha.169 (status of 16 December 2026): every release carries the database tool, a new server's first setup that installs MariaDB or PostgreSQL turns it on, phpMyAdmin and phpPgAdmin are no longer installed new, and on a server that has one of them its removal is offered in Components and never done silently; the combined check of the first beta on real systems is open; no installed panel changed*

**Context.** CelikPanel offers two PHP programs for working with databases in the browser,
phpMyAdmin for MariaDB and phpPgAdmin for PostgreSQL, behind its own door on port 1924. The
owner's separate Go program CelikDBManager handles both engines in one static program and has a
way built for running behind a panel.

**The owner's words** (5 December 2026): "iki PHP veritabanı aracının yerine CelikDBManager'ı
koy" ("put CelikDBManager in place of the two PHP database tools") and, asked whether inside the
first beta or right after it, "betanın içine koy" ("put it inside the beta").

**Decision.**

- The first beta carries CelikDBManager as the panel's database tool for MariaDB and PostgreSQL,
  delivered inside CelikPanel's own signed release archive (one pinned, signature-checked version
  per release), opened through the panel's own door on a port of its own, which serves the tool's
  screens itself and passes only its API to one instance per subscription under systemd's sandbox.
- A database is opened from its own card as its user; when the panel stores that user's password,
  nobody types it. The engine administrator's credentials are never used.
- phpMyAdmin and phpPgAdmin are no longer offered for a new install from the slice that ends their
  offer; on a server that has them nothing is removed silently: their removal is offered on the
  screen, and their door keeps working until they are removed. When their door and code leave
  the repository is the owner's own decision, not fixed here.
- An update never turns the tool on by itself where that would open a port; the administrator
  turns it on with one action.
- The design, its slices and the owner's open choices (the name on screens, on by default for new
  installs, the carried copy's licence (before the screens are built in), when the PHP tools'
  door and code leave) are in [DBMANAGER-JOIN-DESIGN.md](DBMANAGER-JOIN-DESIGN.md).

**What it replaces.** D-034's bundles `db.mariadb` (MariaDB, Nginx, PHP-FPM, phpMyAdmin) and
`db.postgresql` (PostgreSQL, Nginx, PHP-FPM, phpPgAdmin) become MariaDB and PostgreSQL each with
the database tool; Nginx and PHP-FPM were there only for the PHP tools and leave them. ROADMAP's
"For MariaDB, phpMyAdmin … is enough" (the PostgreSQL management tool section) no longer holds;
its "every change is logged" stays the tool's own goal, while the panel records each Open.

**Why.** One tool for both engines, written by the owner in Go, with a strict page policy and no
PHP runtime to keep patched for the panel's own use; it opens as the database's user, so the
person no longer copies a password from one screen into another.

**What it does not authorize.** No change to the live portal or the live licence service; no
update of an installed panel by the assistant (the owner updates from the panel's own update
screen); nothing removed from an installed server without the owner's or the administrator's own
action; no build or release before its slices are reviewed and tested.

**Amendment of 8 December 2026.**

- *The carried copy's licence is settled.* CelikDBManager is no longer under the GPL: its
  `LICENSE` is the "CELIKBROS FREE-USE LICENSE", version 1.3, copyright CELIKBROS (free use;
  complete unmodified copies may be passed on free of charge, also beside a paid product; no
  sale, no modification, no use of its code elsewhere). Both works are CELIKBROS's own, so the
  design's Path B stands with no grant between parties: the panel carries the tool unmodified
  with its `LICENSE` and third-party notices and charges nothing for the tool by itself. Path A
  and the GPL text remain in the design only as considered and no longer applying.
- *The stop under `PrivatePIDs=yes`.* The other project proved on Debian 13 (systemd 257) that
  the tool's panel way takes the handed sockets under `PrivatePIDs=yes` with
  `ProtectControlGroups=strict`, and that `systemctl stop` of such a one-process unit sends
  SIGTERM and SIGKILL at once. The tool's unit keeps `PrivatePIDs=yes` on 257 and the kill at a
  stop is accepted; `SendSIGKILL=no` is refused (a hung program must not survive a stop),
  because a unit stop is never the first way a person's work ends (design §C.5). The Agent reads
  a service that ends with `Result=signal` after its own stop as stopped, not as a failure, when
  it saw that service running before the stop; a unit it found already failed is reported as
  found, with its result, and is stopped too (design §D.10, amendment of 9 December 2026).
- *The tool need not be complete in the first beta.* On 8 December 2026 the owner said:
  "celikdbmanager betada tam ve eksiksiz olarak bitmemiş olarak çalışsa da olur. celikdbmanager
  güncellemeleri ile tamamlanır." ("It is fine if celikdbmanager works in the beta without being
  fully and completely finished. It is completed with celikdbmanager's updates.") A newer
  release of the tool reaches a server with the CelikPanel release that pins it. This relaxes
  features inside the tool, not the join: the door's and the units' security conditions (S0
  items 1 to 12) and the two independent reviews and the check on real systems for every slice
  stay as written. The owner also said "phpmyadmin ve phppgadmin i kaldıralım. gerek kalmayacak
  zaten" ("let us remove phpMyAdmin and phpPgAdmin; they will not be needed anyway"): the two PHP
  database tools are no longer offered once the tool is; on a server that has them nothing is
  removed silently, the removal is offered on the screen and is the server owner's action.

**Amendment of 13 December 2026.** Changed by the owner on 13 December 2026 ("az bir düzeltme
tamamlayıp uzun denemeler çok vakit kaybettiriyor. bence betaya kadarki her işi tamamlayıp
deneme yapalım"): the slices that remain are no longer released one at a time, each after its
own long check on real systems. Each still gets its two independent reviews, and a short check
in a real browser on one system when it is built; all work up to the first beta is then checked
together, once, on Debian and Ubuntu, and none of it is published before that check passes.
This changes the "check on real systems for every slice" of the amendment of 8 December 2026
above for the slices that remain; the security conditions and the two reviews stay as written.

**Amendment of 13 December 2026: on by default on new servers.** The owner decided the design's
open choice J.2 on 13 December 2026: "yeni kurulan sunucularda veritabanı aracı kendiliğinden
açık gelsin." ("On newly installed servers the database tool comes on by itself.") As built in
slice S4 (design §F, amendment of the same date):

- A new server is told by records that already exist: the panel's database was empty when the
  installation first opened it (`server_setup_state.origin` is `fresh`) and its first setup has
  not finished (`completed_at` is empty). When such a server's reviewed setup installs MariaDB or
  PostgreSQL, the setup turns the tool on after the engine, through the same operation as "Turn
  on" in Components; the review names that step and port 1925. When the tool cannot be turned on,
  the engine stays installed and the setup finishes, saying that the tool is off, why, and that
  it is turned on in Components.
- An update, a restart, a recovery, an import, an extension of a finished setup, or an engine
  installed later never turns the tool on; this decision's "an update never turns the tool on by
  itself" stands. Port 1925 is let in only by the turn-on's own firewall sync while the tool's
  door listens, or by the administrator's own action.
- The bundles `db.mariadb` and `db.postgresql` are MariaDB or PostgreSQL with the database tool,
  as "What it replaces" above says; installing one is the administrator's action on any server.
- phpMyAdmin and phpPgAdmin are no longer installed new (listed as replaced in Components); where
  one is installed it stays manageable and removable, its door on 1924 keeps working, an update
  changes nothing, and the administrator's Databases card names it with the way to its removal in
  Components.

**Status, 13 December 2026.** Released through v0.1.0-alpha.168, with nothing offered or turned on:
the agent's side of the tool, port 1925 kept for it, and the tool's program carried in every
release and checked when the release is built. Built but not released (one draft pull request,
to be checked together with all work up to the first beta, per the amendment above): the screens
and turning the tool on (slice S3), "Enter current password", and slice S4 (this amendment). No
installed panel has the tool turned on.

**Amendment of 18 December 2026: the name on screens.** Changed by the owner on 18 December 2026
("her ekranda CelikDBManager yazsın", "every screen shall say CelikDBManager"): the design's open
choice J.1 is decided, and its recommendation ("Veritabanı aracı / Database tool" on screens) no
longer holds. Every screen of the panel, in English and in Turkish, names the tool
"CelikDBManager" where it said "the database tool" / "veritabanı aracı": the database card, Open
and its window's progress, the door's own pages, the tool's states and their fixes, Components
and the ready bundles ("MariaDB + CelikDBManager", "PostgreSQL + CelikDBManager"), the first
setup, the guide and the public site's pages. Where a screen introduces the tool, one short
sentence still says what it is. Keys, codes, routes, unit names and log lines keep their words;
"database tools" in the plural and phpMyAdmin and phpPgAdmin keep theirs. A wording change only:
no behaviour changes, and no installed panel changed.

## D-049 · A program that compiles code while it runs can be allowed per program

*2026-12-05 · Owner's decision of 5 December 2026 · in source and component-tested (migration 082, `internal/sitesandbox`, `internal/siteruntime`, `cmd/panel/runtime_apps_jit.go`, [RUNTIME-APPS.md](RUNTIME-APPS.md) §7a); a real start with the setting on, Java, and an update and going back with such a program running are the lab's; no installed panel changed*

**Context.** An uploaded program (Programs, D-042's `runtime:program`) runs with
`MemoryDenyWriteExecute=yes`, without exception. Node.js (V8) and other runtimes that compile
code while they run stop at start under it: tried on 5 December 2026 with Node.js 22.23.4 in a
transient unit. The only ways out were `--jitless` (slower) or a Node.js site.

**The owner's words** (5 December 2026): "Node gibi ortamlar betada olmalı." ("Runtimes like
Node must be in the beta.")

**Decision.**

- **A permission of its own**, `program_jit`, "Uploaded programs that compile code while they
  run". Migration 082 adds it to every rights set that lists permissions one by one and includes
  uploaded programs (`program_apps`), so it is open by default where uploaded programs are;
  Unlimited sets take it by themselves. The administrator can leave it out of a plan; a reseller
  can only narrow. An administrator acting on a customer's program is not limited by plans, as for
  every other permission: they can turn the setting on and deploy such a program although the plan
  leaves the permission out or it is hidden server-wide. The deploy and its operation decide alike:
  an administrator at the time of the check is not limited; for anyone else the subscription's rights decide.
- **The risk summary of uploaded programs gains one line** (`jit_memory`), so its digest
  changes and the administrator offers uploaded programs again once after the update
  (`offer_stale`). No default limit changes.
- **Everything else of the protection stays.** With the setting on, the unit is the unit
  without it minus the one line `MemoryDenyWriteExecute=yes`, plus a comment and a marker line.
  `ProcSubset=pid`, `NoExecPaths=/`/`ExecPaths=`, the system-call filter, the network rules and
  the limits stay. The sandbox generation stays 3: no existing unit is rewritten.
- **The setting is per program**, in its Settings, program kind only, off by default, saved
  with Save and applied at the next Deploy the person presses. The proof follows the Panel's
  record: with the setting on it accepts `no` and an owner's own `yes`; with it off it refuses
  `no`.
- **A right closed later** never stops what runs: Start, Stop, Restart, the environment, the
  log and removal stay open; only Deploy is refused (`jit_not_granted`, naming the grantor), and
  a Deploy never quietly puts the line back. The deploy checks the permission against the record
  it renders, and a late settings save can no longer write the setting. No automatic re-render,
  no proof on Start or on a timer.

**Why.** The owner wants such runtimes in the first beta at full speed. The restriction is one
line of defence in depth among many; leaving only that line out, only for the program whose
owner asks for it, and only where the provider's plan includes it, keeps the rest of the
boundary and leaves the choice with the provider (the right) and the customer (the setting). A
separate permission and a changed risk summary make the administrator see the change once,
instead of it arriving silently with an update.

**What this changes for the future.** A later exception to a program's protection follows the
same shape: a named right, a line in the risk summary, a per-program setting applied only by a
Deploy, a proof that follows the record, and nothing running stopped by a narrowed right.

## D-048 · A protection reaches every existing site by itself; an action is offered only next to a failure

*2026-11-28 · Owner's order of 27 November 2026 · in source and component-tested for alpha.150 (`cmd/panel/site_auto_move.go`, [SITE-SANDBOX.md](SITE-SANDBOX.md) §8.4 and §9.3); its lab round is open; no installed panel changed*

**Context.** alpha.148 put every new program of a site into that site's limits (its slice)
and gave the administrator a button for the existing ones, "Sınırların içine taşı / Move into
the limits"; alpha.150's first round added the site's scheduled tasks to the same button and
"Move all" for every site outside. The owner never pressed it on his own servers, so every
existing site there was still outside its limits. An opt-in protection is a protection nobody
has.

**The owner's words** (27 November 2026), about the button and the press for scheduled tasks:
"neye basacağım. zaten otomatik olarak sınırlarda olmalıydı. buton falan saçmalığına gerek
yok. bu bir hataydı. bu hatayı hiç olmamış gibi düzelt ve bir daha olmasın." ("What would I
press? They should have been inside the limits automatically. There is no need for this button
nonsense. This was a mistake. Fix it as if it had never happened, and never again.")

**Decision.** The rule for the future: **a protection reaches every existing site by itself;
an action is offered only next to a failure.** For the site's limits (alpha.150):

- The panel's own worker moves every site still outside its limits, one at a time, with the
  same move the button made (its record, put-back, proofs, time rule and locks unchanged), some
  minutes after the panel's start and again after a site is created or restored; never during
  the panel's update and never because a page was read (D-024).
- Each site is tried once per installed panel version, never in a loop; the mark lives in
  `panel_settings` (no schema step). A move that was refused, put back, stopped for its time or
  whose end is not known is not tried again by itself, in that version or a later one (fix round
  G4): one Problems now line says why, who acts and offers Try again (the same move). A site
  outside its limits that no run is moving has the same line (G2). A reason that clears by itself
  (the site being changed, the panel's update, another move) is not a failure. A kept move
  record stops the run until it is settled, as it stops a press. Nothing is moved before the
  update's completion mark: the Agent refuses every move while a marker of the update's
  transaction exists (G1).
- What is the server owner's stays the owner's (D-022): a unit the owner changed or placed, an
  earlier protection, a crontab with a line the timers do not reproduce, the owner's own
  `cron.allow`. They are detected and named with who acts, never overwritten and never shown as
  a to-do on a healthy site.
- A site whose tasks the administrator put back into cron on purpose is left alone until the
  administrator moves it again from that site's card: the one place a move is offered without a
  failure.
- The screens: no "Move into the limits" and no "Move all" in any healthy state, no line asking
  for a press; while the worker runs, one calm line ("Siteler sınırlarının içine alınıyor (3 /
  12) — bir şey yapmanız gerekmiyor"); a customer and a reseller read nothing of it.

**Why.** A protection that waits for a press is not a protection: the server whose
administrator did not know of the button, or had no time, keeps every site outside, and nothing
tells them so in a way that feels urgent. The move was already safe to run without anyone
watching (one site at a time, proof before keeping it, put-back on failure, never during the
update), so asking for a press added risk (it never happened) and no safety. Where a press is
still needed, it is because something failed, and then the press stands next to the reason.

**What this changes for the future.** A new protection of existing sites (R3's PHP inside the
limits, or any later one) ships with its own move made by the panel itself, under the same
rules: one at a time, once per version, the gate of the update, the owner's changes detected
and kept, and an action only next to a failure. A button that a healthy server would need to
press to be protected is a defect.

## D-047 · Paid yearly licences: one price per server per year; a licence that runs out never stops the server, only growth closes

*2026-11-14 · Owner's approval of the licence, subscription and payment direction (14 November 2026) · direction and [technical design](LICENCE-SUBSCRIPTION-DESIGN.md) only; nothing implemented, no installed panel and no live service changed*

**Context.** Every licence is free today and already lasts one year: the membership
service on celikpanel.net (`portal-membership/`, PHP and SQLite) signs a receipt whose
`expires_at` is one calendar year after the licence was created, and renewal is a free
self-service action in the account. When a licence is missing, has ended or cannot be
verified for seven days (D-039), the panel locks almost every screen and API route for
every role, security actions included; sites, mail, DNS, databases and scheduled work keep
running because nothing on the server consults the licence (D-022). A main DNS server whose
own licence is not active refuses DNS publication from its paired server. No price, order,
payment, invoice or reminder exists anywhere.

**Decision (the owner's eight points).**

1. One flat price per server per year. Nothing is counted: accounts, domains and sites are
   unlimited. One edition with every feature. List price 99 USD per year.
2. Price lock: the price a customer pays does not rise while they renew without
   interruption.
3. When a licence runs out: warnings 30, 7 and 1 day before, in the panel and by e-mail;
   30 days of grace after expiry with everything working and a notice on top; after that a
   protection state. In the protection state hosted sites, mail, DNS, databases, scheduled
   backups, certificate renewal, panel updates and operating-system security updates, the
   firewall, the security emergency and downloading backups stay available; only growth
   actions (creating a domain, an account, a mailbox and the like) are closed.
4. If CelikPanel's own licence service cannot be reached, the panel keeps working fully for
   30 days on its last successful check (seven days today, D-039). One server's licence
   never blocks another server's work.
5. Moving a licence to another server: self-service from the account page, free, as often
   as needed; one active server per licence.
6. A 30-day trial without a card; a 30-day unconditional refund after buying; automatic
   renewal only by the customer's explicit choice, with a reminder 7 days before.
7. No lifetime licences.
8. Free during the beta. The payment system is built and tested during the beta; charging
   starts with 1.0. Beta participants get their first year free and a permanent founder
   price (amount not decided).

CelikPanel's own service keeps issuing and signing licences; a payment provider only
reports "paid", "refunded" or "cancelled".

**Not decided (open).** The payment provider: abroad a merchant of record (Polar and Creem
document payouts to Turkey; Paddle is to be asked), in Turkey later iyzico or PayTR. This
waits for the owner's accountant: VAT on exported software licences, e-arşiv invoices,
selling through a foreign merchant of record. The founder price. Any multi-server discount.
Currencies other than USD. The design's own questions for the owner are in its section k.

**What it supersedes or amends.**

- **D-039.** The title's "up to seven days offline" and the decision bullets
  "`offline_until = min(now + 7 days, annual expiry)`" and "the panel honours
  `min(offline_until, issued_at + 7 days, expiry)`": the offline window becomes 30 days and
  is no longer cut at the annual expiry, because grace follows the expiry. Until a release
  implements this, D-039's seven days remain what panels and the service do. D-039's hourly
  check, single shared refresh, 3-second wait, clock safety and the immediate effect of an
  explicit rejection stay; a rejection leads to the protection state instead of a lock.
- **D-039 and docs/MEMBERSHIP_LICENSING.md**, "Missing/expired/rejected/unverifiable
  entitlement: Normal management is denied": for a licence that ran out, could not be
  verified or was not paid, point 3 replaces the lock; security actions are never refused
  for a licence reason. Whether a server that never had a licence gets the same protection
  state is the design's open question 4.
- **D-037**, the bullet "The licence gate is unchanged … While the panel is licence-locked,
  the email change is refused like the other routes": it describes the lock this decision
  replaces; one's own account stays usable in every licence state.
- **D-027.** Its context sentence that the panel "re-verifies an active license against the
  license service about every minute" was already out of date after D-039 (a note is added
  there). Its rules stand: the fixture never reaches a release, and a fixture run proves
  nothing about the live service. The design proposes that a fixture run may show how the
  panel sorts actions in each licence state; that would amend D-027's sentence "A run made
  with the fixture never counts as evidence about license behaviour" and needs the owner's
  yes when that lab stage is prepared.
- **D-022** is not amended. What changes is that its optional remote record management no
  longer depends on the receiving server's licence (point 4).
- **ROADMAP**, "Licence and business model: the proposal is open core": replaced by point 1,
  one edition with every feature.
- **LICENSE §1** ("free of charge for one calendar year from first activation"), the terms
  ("no automatic charges are made") and the "free" copy: rewritten in the texts stage; until
  then they stay true for the beta. The LICENSE sentence was replaced on 25 December 2026
  (version 1.2, owner's yes): "Licenses are free of charge. Each license is issued on the terms
  shown when it is obtained."

**What stays unchanged.** D-022: hosted services never depend on the licence. No licence
state, lapse, refund or unreachable service stops, removes or changes a hosted workload,
DNS, mail, database, scheduled job or certificate renewal. The installed-panel update rule:
only the owner updates an installed panel, from the panel's own update screen; panel
updates stay available in every licence state. D-024: every licence state names its reason,
who acts, the next action and how it continues. OPERATION-GUIDANCE's "an action to obtain
or renew a license must not purchase one … automatically": automatic renewal exists only as
the customer's own choice in their account, never as a side effect of a panel action.

**Consequences.**

- For a licence that ran out, could not be verified or was not paid, the full-screen lock
  goes away: the panel works at full level or at the protection level, which refuses only
  growth. The design sorts every route.
- The signed licence file gets a second payload beside today's `celikpanel-license-v1`.
  Installed panels keep reading the format they know and are never locked by the change; a
  rollback to an older panel meets the old format and its old rules.
- The membership service gains orders, payments, refunds, renewals, reminders, an operator
  tool and audit, first against a fake payment provider.
- Small releases, panel safety first: (1) security actions and the pair never blocked,
  expiry warnings; (2) grace, protection, the 30-day offline window; (3) the service with a
  fake provider; (4) the real provider once chosen; (5) texts and terms.
- A longer offline window lets a server that blocks celikpanel.net keep full use for up to
  30 days after its licence was moved away. The design accepts this as the cost of point 4,
  detects it and limits it; it does not prevent it.

**Resilience (D-025).** Affected: the access gate (constitution §2, "recovery must remain
usable when … the license verifier fails"; P0.2 typed access), persisted licence evidence
(`license.json`), the signed format and the membership database. Each stage names its
schema or format transition, recovery and evidence in its PR. This record changes no code,
no installed panel and no live service. It does not authorize contacting the live licence
service, changing the live portal or updating installed panels.

**Amendment, 23 November 2026 (the owner).** His answers of that day change four things;
the points above were his approval of 14 November 2026.

- **Payment.** "kullanıcılarım hesaplarını aboneliklerini yönetelim. öncelikle stripe ödeme
  yöntemine bağlayacağız." ("Let my users manage their accounts and subscriptions; first
  we will connect the Stripe payment method.") Payment by card through Stripe is the first
  payment method. CelikPanel's own service still issues and signs every licence.
- **No grace period.** "ek süre diye birşey yok. 1 ay öncesinden uyarı yapalım. uzatsın yada
  sonucuna katlansın." ("There is no extra time. Let us warn one month before; renew, or
  bear the result.") Point 3's 30 days of grace are withdrawn. Reminders start one month
  before the end date: 30, 7 and 1 day before, in the panel and by e-mail.
- **When a licence ends.** "lisansın bittiği gün biter. yeni lisans alması gerekir." and
  "lisans yoksa panel çalışmaz. sunucu çalışır bizi ilgilendirmez" ("A licence ends on its
  day; a new licence is needed." "Without a licence the panel does not work. The server
  works; that is not our concern.") A licence ends on its end date; point 4's offline window
  does not carry it past that date (a reading of his first sentence, not his own words).
  Point 3's protection state ("only growth actions are
  closed") is withdrawn: without a licence the panel's management screens, security screens
  included, are closed until a licence is entered again, and the server's owner does such
  work on the server itself. Two things stay possible in a panel without a licence, because
  they are the way out: entering or renewing a licence, and installing the panel's own
  updates. The server keeps working: hosted sites, mail, DNS, databases, scheduled jobs and
  certificate renewal go on, because they never depended on the panel (D-022, unchanged).
- **No refunds.** "hiçbir zaman iade yok. ilk seferde 30 gün trial var isterse. ödeme iadesi
  yok." ("Never a refund. The first time, a 30-day trial if wanted. No payment refunds.")
  Point 6's 30-day refund is withdrawn; the 30-day trial, the first time, stays.

Wherever this record speaks of grace, the protection state, a refund or security actions
that are never refused for a licence reason, this amendment prevails. It changes no code, no
installed panel and no live service.

**Amendment, 15 December 2026 (the owner): the operator licence for CelikPanel's own
servers.** On 23 November 2026 the owner asked how the server that hosts the licence service
gets its own licence ("ilk sunucu lisans için başka sunucuya bağlanamayacağı için kendi
kendinin lisans işini nasıl çözeceğiz" — "the first server cannot connect to another server
for its licence; how do we solve its own licence?") and proposed "sabit kullanımlı key ...
o keyleri bir yerden valide etmez" ("a fixed-use key ... not validated anywhere"). He accepted
("önerin mantıklı. devam" — "your proposal makes sense; go on") that there is NO exemption by
name: a server called celikpanel.net gets no licence from its name, because a name is a claim
anyone can make on their own machine; only a signature made with our key cannot be claimed.
On 15 December 2026 he decided that celikpanel.net will be hosted on his own server and that
the panel he installs there must open without asking the licence service, and chose to wait
for the release that does it (v0.1.0-alpha.170).

- **What it is.** An operator licence is a file, `/etc/celikpanel/operator-license.json`,
  signed offline on the owner's own computer with a second Ed25519 key that is not the
  licence service's key, for ONE server (its server id, derived from `/etc/machine-id`), with
  an end date at most 366 days after its issue date. Root places it; the panel only reads it.
  While it verifies and has not ended, the panel is open for that server and never contacts
  the licence service for it: no check, no retry, "Check again" answers from the file, and a
  licence key cannot be entered. It is renewed by signing a new file with the same command.
  It is never obtainable from a website or an account.
- **Its key.** The public half is pinned in the panel as one constant beside the licence
  service's key. A release is not built while that constant is empty or unusable. The
  private half lives only in a passphrase-sealed file on the owner's computer, never on a
  server; the signing tool refuses to run on a CelikPanel server and never reaches a release.
- **A file that does not verify opens nothing and closes nothing:** the panel then judges
  the licence exactly as before, and only the administrator sees one sentence naming the
  reason, who acts and the next step. Removing the file restores the earlier behaviour at
  the next request. A file that ended leaves the panel closed like an ended licence, unless
  an ordinary licence on the server opens it; a licence key can then be entered.
- **Customers' licences do not change.** Every other server's licence is issued, signed,
  checked online and judged exactly as before (the points above and the amendment of 23
  November 2026). Nothing hosted depends on either licence (D-022, unchanged).
- **Not built.** The two-level keys (an offline root key signing a short-lived service key),
  the panels' list of licence service addresses and the movable licence service of 23
  November 2026 are not part of this amendment and are not built.

**Resilience (D-025).** Affected: the access gate (constitution §2; P0.2 typed access) and
persisted licence evidence: a new root-placed file the panel only reads; `license.json` is
neither read for the decision nor written while the operator licence opens the panel. No
schema transition (the panel database stays at 82) and no change to `license.json`. Recovery:
removing the file, or a rollback to a release that ignores it, returns the server to the
ordinary licence path at the next request. Evidence: tests only; the owner's own installation
of his servers is the first run on real systems. This amendment does not authorize contacting
the live licence service, changing the live portal or updating installed panels.

**Amendment, 22 December 2026 (the owner): the member service runs on PostgreSQL, beside the
website.** Changed by the owner on 22 December 2026: celikpanel.net is served by a server that runs
CelikPanel, none of his sites uses PHP, and a database, where one is needed, is PostgreSQL.

- **What is built.** `cmd/membership` with `internal/membership`: accounts, e-mail confirmation,
  sign-in, password reset, licences, activation, refresh and release from a server, with the pages
  and the panel API of `portal-membership/`. It is one program with its tables in a PostgreSQL
  database of its own; no payment, order or renewal by payment is in it. It answers at `/account/`
  of celikpanel.net itself; there is no second name for it.
- **Added to what the pages did before:** mail that waits for a mail server that is away, a limit on
  wrong passwords for one account from everywhere, a password change while signed in, signing out
  everywhere, and a mail after a password change. A password has at least 8 characters with a letter
  and a digit (the owner, 22 December 2026; before, 12 characters of any kind).
  [MEMBERSHIP_LICENSING.md](MEMBERSHIP_LICENSING.md) holds its settings and its safeguards.
- **Robots.** Nearly every account of the earlier service was made by one and never confirmed, and each
  sign-up mails a stranger. Signing up therefore requires a computation in the browser, has a total
  limit, and forgets unconfirmed accounts; without scripts nobody can sign up.
- **It starts empty.** Member accounts and licences of the earlier service are not carried over
  (nobody but the owner had one). The signing key is the same: panels pin its public half, and the
  program refuses to start with any other. Its schema is version 1 of a new database, so there is
  no migration and nothing to convert.
- **What an installed panel meets.** Until the new database holds a licence, and afterwards for a
  licence it does not know, a panel that shows a token made by our key is answered 503, not a
  rejection: it keeps its receipt for its seven days. Its administrator then enters a new key.
  Hosted sites are not touched at any point (D-022).
- **The store comes later, on this base.** The payment work keeps the same packages; its tables
  become schema version 2 of this database, made by an explicit command, and its SQL is written for
  PostgreSQL. This amendment sells nothing and changes no price or term.

**Resilience (D-025).** Affected: the availability of the licence service (never of hosted
workloads) and the persisted record of accounts and licences. Schema: a new database at version 1;
a database with another version is answered 503 and never altered. Recovery: the program keeps
running while its database is away and answers again when it returns; after a restart of the machine
it starts by itself. Evidence: tests on PostgreSQL that race the deciding changes, the page and API
flow test, and one check on Ubuntu 26.04 with a panel that had been activated at the earlier
service. Open: tables made by a later version need their own explicit step; no copy of the database
outside the server's own backups. This amendment does not authorize contacting the live licence
service, changing the live portal or updating installed panels.

**Amendment, 23 December 2026 (the owner): no price on the public site.** The owner had the
price and the terms after the beta taken off celikpanel.net, because the model after the beta
is open again.

- **What the site says.** CelikPanel is free during the beta, with every feature and without a
  card. It promises nothing about the time after the beta. Today's conditions of a licence stay
  on it: one year, renewed free of charge; the panel's screens closed without a licence while
  the server keeps working; seven days when the licence service cannot be reached.
- **What is open again.** The price, the trial and the other terms after the beta in the points
  above are no longer the settled model. The rule that no licence state stops hosted services
  (D-022) is not touched.
- **What stays owed.** The promise published on 22 December 2026, a first free year after 1.0
  for servers that started during the beta, stays owed to whoever started while it was shown.

This amendment changes the public pages only: no licence, no licence code, no member-service
text, no installed panel and no live service.

**Second amendment, 23 December 2026 (the owner): the site says "free".** "Free during the beta"
read as a warning that payment follows. The site, the guide and the member service say that
CelikPanel is free, without tying it to the beta. They name no price and make no promise about
later terms; the yearly renewal of a licence is free of charge.

## D-046 · No mail without a password: sites send only through authenticated submission

*2026-11-04 (owner's decision: "parolasız posta kesinlikle yasak. spam sorunu olabilir.") · phase 1 (read-only report and sending mailboxes) for alpha.124, phase 2 (closing) for alpha.125; lab check of phase 2 recorded on lab/alpha114-acceptance (a125-mail)*

**Why.** A stock Postfix lets anything running on the server send mail to the
whole Internet without a password, two ways: SMTP to port 25 on the server
itself (loopback is in `mynetworks`, and `permit_mynetworks` allows relaying)
and the `sendmail` command, which PHP `mail()`, cron and scripts use
(`postdrop` → `pickup`). A hacked site then sends spam in the server's name and
the whole server's address ends up on block lists.

**Decision.** Sites send mail only with a mailbox's user name and password,
through submission (587 STARTTLS or 465 TLS). Both passwordless ways are closed
(phase 2, alpha.125 — not yet in alpha.124) with two native Postfix settings,
for every site, PHP version and pool at once:

- `authorized_submit_users = root, vmail`: the `sendmail` command and `postdrop`
  refuse every other Unix account ("User x(uid) is not allowed to submit mail",
  in the mail log; PHP `mail()` returns false). root keeps it for cron,
  unattended-upgrades, fail2ban and every other system notice; `vmail` keeps it
  for Dovecot's Sieve out-of-office replies. CelikPanel's own account mail is
  handed to `sendmail` by the Agent as root.
- `smtpd_relay_restrictions` without `permit_mynetworks`: SMTP from the server
  itself may still deliver into this server's own mailboxes (what any server on
  the Internet may do) but relaying elsewhere needs SASL ("Relay access denied").
  `mynetworks` and `smtpd_recipient_restrictions` are not changed.

A PHP-level `sendmail_path` override was not used: it would need a CelikPanel
helper on every PHP version's path that stays behind if the panel is removed,
and it closes nothing the Postfix list does not close. Roundcube already sends
through 587 with the user's password; the mailbox 90% warning is delivered by
Dovecot's own delivery agent, not by `sendmail`.

**Site cron output.** Cron mails a job's output through `sendmail` as the job's
user, which is now refused for site users. A site crontab the panel writes therefore
starts with `MAILTO=""`: site cron output is no longer mailed, and the panel does not
record it elsewhere either (a job that needs its output writes it to a file). A
crontab that already sets `MAILTO` is the owner's and is left as it is; root's
crontab is never changed. Existing site crontabs with a job get the line once, in the
same step that closes the `sendmail` command (before/after versions recorded beside the
Postfix change; a crontab that cannot be read is left and retried at the next start).
Owners' crontabs with their own `MAILTO` are kept and named in the step's note.

**Two phases.** Phase 1 (alpha.124) changes nothing on the server: the Postfix
page says that mail without a password closes in the next release and lists the
sites that used it in the last 30 days, read from Postfix's own log (`pickup`
uid lines mapped to the site's system user; unauthenticated loopback SMTP
relayed elsewhere, mapped by the sender's domain). Each site gets one button,
"Create a sending mailbox", which makes `noreply@<domain>` and shows the server,
port, user name and the password once. Phase 2 (alpha.125) closes it on the
first panel start after the update (the Agent's mail filter step), with a
verified Postfix reload; if Postfix does not take the change the earlier values
are written back and the failure is shown.

**Owner independence (D-022).** Ordinary `main.cf` settings that keep working
with the panel removed. CelikPanel changes a setting only while it holds
Postfix's default or the value CelikPanel itself wrote (its before/after record
in `/var/lib/celikpanel-agent-private/mail-passwordless.json`); a value the
owner set is kept and shown with CelikPanel's form beside it.

**Resilience (D-025).** Affected invariant: native service ownership and
owner-change detection; no schema change. Recovery: rollback of the two
settings on a failed check or reload, recorded and retried at the next start.
Evidence: phase 1 (alpha.124): Go tests of the log reading and the placing on
sites. Phase 2 (alpha.125): Go tests of the plan, the rollback and the owner's
values, and a lab check on Debian 13.

**Amendment, 23 December 2026: PHP `mail()` answers false.** The sentence above that says PHP
`mail()` returns false was wrong. Postfix's `sendmail` ends with status 75 when it refuses a site,
and PHP counts 75 as sent: `mail()` returned true, the visitor read "sent" and the message was
lost. What sites may send does not change. CelikPanel's text of a site's PHP pool, in both forms,
now carries one `sendmail_path` line that runs the server's own `sendmail` and turns every failure
into status 1, which `mail()` answers with false. An accepted message is handed over as before.

- This is not the `sendmail_path` helper this decision turned down. That one would have closed
  sending with a program of CelikPanel's own. This line refuses nothing, starts only the
  distribution's `perl` and the server's `sendmail`, and keeps working when the panel is removed
  (D-022). A server without `/usr/bin/perl` gets no line.
- Existing sites get it from the panel itself, some minutes after its start and then in an hourly
  check. PHP-FPM checks the file first, a reload follows, and the previous file is put back when
  either fails. A pool file the owner changed is kept (D-031). While `sendmail_path` is set in the
  version's `php.ini` or its `conf.d` folder, CelikPanel writes no line and takes its own away.
- The mail page now also counts the attempts of sites inside their limits, whose `sendmail` ends
  with "open /etc/postfix/main.cf: Permission denied". Whose attempt it was comes from the account
  the journal recorded, not from the line's text.
- Not covered: PHP on the command line (a site's scheduled tasks) reads no pool, so `mail()` there
  still answers true for a refused message.

## D-045 · Component dependency rule: Linux's package rule at component level; removal asks what requires it

*2026-11-04 (owner's decision) · Applies D-038 point 2 ("nothing in use is removed") and D-042 (offerings) to every component; implemented in alpha.123, lab trial pending*

**Why.** Each component carried its own removal rule, in several places: some
refused, some only warned (Certbot, nftables, WireGuard), some said nothing
(Fail2ban, ClamAV), Apache refused for every site and Exim for none, and
removing a Node.js version silently broke the n8n running on it. Removing a
database engine with its admin tool ran in the browser, so a closed tab left
the tool behind.

**Decision.** Linux's package rule, applied to components. Every component
declares what it **requires** (another component, or a role such as "web
server" that any provider fills), the role it **provides** (two providers of one
role **conflict**: Nginx and Apache, Postfix and Exim, BIND and PowerDNS) and
what besides components can require it (sites, databases, mailboxes, zones,
apps, certificates, VPN peers, quarantined files, the panel firewall). One map,
in one place (`internal/core/component_rules.go`), read by install, removal, the
screens and the bundles.

**Removal asks one question: what requires the thing being removed?**
- **Customer data, or a component that is itself in use:** refused. Every
  dependent is named with a link to where it is moved or removed. There is no
  "force".
- **A leaf component nothing else uses** (phpMyAdmin, phpPgAdmin, Roundcube,
  Rspamd, SpamAssassin) and settings (ClamAV's scan schedule): offered "remove
  together", ticked. It runs on the server as one durable operation,
  dependents first, each step checked, resumable. Unticked, the component
  cannot be removed.
- **Nothing requires it:** a plain confirmation that says what stops and what
  keeps working (webmail, spam filtering, ban protection, FTP while SFTP keeps
  working). There is no separate "feature loss" category.
- The panel itself requires nftables while its firewall is on; Fail2ban
  requires nftables. Runtimes and protection are never removed together.
- Shared packages are never removed (the Agent's package simulation, unchanged).

**Offerings.** The offerings of a removed component or version are withdrawn
automatically as part of the removal: plans, reseller narrowings and custom
sets lose the entry. A site using it already blocked the removal, so nothing
breaks.

**Security emergency (D-043).** Keeps its speed: not blocked by this rule, but
it shows the same dependents before its removal step. The Agent still refuses
to delete a Node.js version a service app runs on.

**Install.** The same map checks requirements and conflicts. A missing
requirement is offered as "Install … first"; a conflict refuses with its reason.

**Install, alpha.124 (owner, 4 November 2026: "when we install a component its
dependencies are listed; versions are listed as choosable or fixed; then
Install installs it", and "knowing that installing postgresql-server also
installs postgresql-common does not concern me").** The install window asks
the mirror question, *what does this component need?*, and answers per
requirement at component level (`GET /api/v1/service/install-plan`):
installed (with its version), installed together with it first, or missing
and not installable from this window, with the reason and where it is done
(mail engines come with the mail setup; a component not offered on this
system; another component holding the same role; runtimes and DNS engines
from their own place). Install is off while one is missing and not
installable, and the window says who acts and what next.
- **Install together** runs on the server as one durable operation
  (`service_install_together`): one Agent lease whose qualifier is the member
  list (`core.ParseInstallTogetherQualifier`: plain distribution components
  the target requires - Nginx, PHP-FPM, MariaDB, PostgreSQL, nftables), the
  plan read again with a fresh scan before any step and on resume, a member
  already installed skipped, a member nobody confirmed refusing the run, every
  install the ordinary one (preflight, Agent, configuration, scan). A failure
  leaves the earlier installs in place and its message names them. The global
  operation lock follows it and re-attaches after a reload or restart; a
  browser marker never starts one.
- **Versions.** A requirement installed together comes at the distribution's
  version (fixed); choosing another version is that component's own install.
  phpMyAdmin, phpPgAdmin and Roundcube choose here the installed PHP-FPM
  version they run on (the distribution's own when installed, otherwise the
  newest); a version the owner chose is never moved by the proof's fallback.
- **Packages.** The install window names no package. What else an install
  brings is said by component (another PHP, Apache, another component, a
  database server, "N installed system packages updated"); the names stay in
  what is confirmed and checked on the server. The one exception is a
  repository change the owner consents to, which names its packages and the
  repository plainly ("PostgreSQL (PGDG)", never "vendor": the Agent now
  names the repository of a shared package it installs fresh).
- **PHP versions.** A version that sites still use is refused, and the refusal
  names the PHP tools on it too, each linked to its own page; tools alone
  never refuse (they move with the removal).

**Not claimed.** Python apps' versions and per-major PostgreSQL removal are
later work; ready bundles still install in a row from the browser. alpha.123
and alpha.124 still need their lab round (D-025).

---

## D-044 · Plan limits are real: website traffic per calendar month closes only the websites, a disk full for seven days suspends, Dovecot enforces mailbox sizes

*2026-11-03 (owner's decisions of 3 November 2026) · Amends PLANS-AND-RIGHTS.md section 4.1 ("Traffic: not shown until measured", "Disk: a soft gate") and section 5 ("the traffic pool is not applied"); implemented in alpha.118, lab trial pending*

**Why.** alpha.117 shipped plans whose traffic was never measured and whose
disk limit read a number only the domain page refreshed. The panel's own
traffic reading summed a log the distribution rotates daily, so "this month"
was one or two days. A limit that is shown but not applied is a false
statement on screen (D-024).

**Traffic.** What the websites send to their visitors (outgoing bytes,
headers included), per calendar month in server time; it starts again on the
1st. At 100% only the subscription's websites show "this site has used its
monthly traffic" (503); mail, databases and file access keep working. The
websites open again by themselves on the 1st or within minutes after the
limit is raised. Notices at 80% and 100% go to the customer, its reseller and
the administrator. The reseller pool (K2) limits the real total of all its
customers this month; when it is full, every customer of that reseller gets
the 100% action. Traffic is collected every few minutes, so a site can go
over its limit by what it sends in one interval; the screens say so.

**Disk.** The real use of a subscription: site files, mail and databases,
measured by the Agent at the lowest CPU and I/O priority (every 6 hours, every
hour while the hosting file system has less than 10% free, and soon after a
restore, an import or an app install). At 100% nothing new that grows the
subscription is accepted (domains, mailboxes, databases, app installs, manual
backups and restores) and new uploads close at once: the file manager
refuses them, FTP and SFTP become read-only (`write_enable=NO`,
`internal-sftp -R`; an account with a command line keeps it) and the
subscription's PHP pools get `php_admin_flag[file_uploads] = off`. The sites
keep running, and everything opens again by itself after a measurement under
the limit. Seven days over the limit suspend the subscription with the
alpha.117 suspension, cause "disk". It resumes by itself when a measurement is
under the limit; an operator's resume clears the disk cause and starts a new
7-day period. A disk cause never clears a manual, reseller or expiry cause.
Notices at 80% and 100% and two days before the suspension.

**Operating-system quotas.** CelikPanel never edits fstab, the kernel command
line or file system flags (tune2fs). It only detects that the owner mounted
the hosting file system with project quotas, and says so; it measures by
walking the folders. Hard operating-system limits are an open item.

**Mail.** Each mailbox's limit, already in /etc/dovecot/users, is enforced by
Dovecot's own quota plugin ("count" driver, which also sees mail Postfix's
virtual(8) delivered directly; measured on Dovecot 2.4.1), in the dialect of
the installed Dovecot (2.3 and 2.4). Postfix asks Dovecot's quota-status
service before it accepts mail, so mail to a full mailbox is refused with
"552 5.2.2 Mailbox is full"; if the service does not answer, Postfix accepts
the mail as before (fail-open). Mail clients that read the IMAP quota
(Roundcube does) show how full a mailbox is; the panel's disk notices at 80%
and 100% go to the customer. At 90% the mailbox user gets one plain message in
English and Turkish, once per crossing: Dovecot's own quota warning runs
CelikPanel's script when a save through Dovecot crosses 90%, and an hourly
systemd timer runs the same script for mail Postfix delivered straight into
the maildir (which never goes through Dovecot; measured on 2.4.1).

**Owner independence (D-022).** Every part is native configuration with
CelikPanel's render header, written only while absent or still CelikPanel's
unchanged text: the nginx log format (conf.d/celikpanel-traffic.conf), each
site's traffic log line (celikpanel-managed.d/<domain>/access-log.traffic), the
logrotate file (/etc/logrotate.d/celikpanel-traffic), the Dovecot quota
drop-in (conf.d/90-celikpanel-quota.conf), the 90% warning script and timer
(/usr/local/libexec/celikpanel-quota-warning,
/etc/systemd/system/celikpanel-quota-warning.{service,timer}), the read-only
marks in the file access drop-in and vsftpd's per-account files, the PHP pool
line, and one Postfix restriction element.
Without the Panel nothing is measured or limited, the sites keep working, the
traffic logs stay small, and the mailbox sizes stay enforced.

**Migration.** The traffic limits stored before (mostly the 102400 MB column
default) were never shown or applied; migration 057 sets them to unlimited
and tells the administrator once, so no website closes on a number nobody
chose.

**Not claimed.** An SSH account (command line) cannot be made read-only.
Backups are stored outside the subscription and are not counted in its disk,
and scheduled backups keep running when the disk is full (they protect the
customer). Hard operating-system disk limits are not set. The release still
needs its lab round (D-025): a real update, rollback and a traffic/disk/mail
trial on Debian, Ubuntu and Arch.

---

## D-043 · A security emergency may stop or remove a component that is in use: withdraw, stop, move, remove — never delete data

*2026-11-02 (owner's approval: "ok. hepsi uygun") · Amends D-038 point 2 ("nothing in use is removed") for security emergencies only; a principle, implementation planned in alpha.117*

**Why.** The owner: "A program has a security hole, say PHP 8.5, and no patch is
published. I must be able to shut this service down urgently. If shutting it
down does not remove the risk, I must be able to remove it. Whatever happens to
the sites, but it must go through a serious confirmation. If needed we send the
customers who use it a warning: use another service." D-038 point 2 refused any
removal of something in use; that tied the administrator's hands exactly when
the server is at risk.

**Decision.** Outside an emergency, D-038 point 2 stands unchanged. In a
security emergency the administrator has four steps, each separate, lightest
first:

1. **Withdraw:** the version or component is marked "withdrawn for security";
   nobody can choose it for anything new (the offered layer of D-042). Sites
   keep running.
2. **Emergency stop:** the service is stopped and locked so it cannot start
   again; the affected sites show "This site is temporarily under maintenance".
3. **Bulk move (optional):** the administrator deliberately moves the affected
   sites to another version (for example PHP 8.4); sites that cannot be moved
   are listed. This is the one exception to "nothing is moved silently": it is
   an explicit, confirmed, audited action, never automatic.
4. **Emergency remove:** if stopping does not remove the risk, the package is
   removed. Sites stay on the maintenance page.

**Confirmation.** Every affected site, customer, reseller and plan is listed
first; the administrator writes a reason (for example the CVE), types the
component's name and enters the password again. Every step is in the audit log
with reason and person.

**Notice.** Each affected customer and its reseller get an e-mail and a banner
in the panel: what happened, why, what happened to the site, what to do, with a
one-click switch to the recommended alternative. A reseller sees the list of
its affected customers.

**Return.** When a patch is published the administrator re-enables the
component; sites on the maintenance page come back and a "resolved" notice is
sent.

**Unchanged.** Even in an emergency no customer data is deleted (D-038 point
8): files, mailboxes and databases stay; deleting data is always a separate,
explicitly requested operation. Every step follows D-025 (preview, durable
checkpoints, resume, terminal proof) and D-024 (reason, who acts, next action).

---

## D-042 · Rights come from a plan or are chosen for the account: installed is not granted, the administrator draws the field, a reseller only narrows

*2026-11-02 (owner's approval: "Onay veriyorum") · A principle, not shipped capability; implementation is planned in one release (alpha.117), nothing is built yet*

**Decision.** The owner approved [PLANS-AND-RIGHTS.md](PLANS-AND-RIGHTS.md)
([Türkçe](PLANS-AND-RIGHTS.tr.md)). It extends D-014 and D-017 and follows
D-038 (what is in use is not removed), D-022 and D-024. It supersedes two
earlier rules: the ROLES.md non-goal "custom roles with hand-built permission
sets for customers/resellers", and the alpha.114 rule that the reseller pool
"limits allocation".

**Principles (P1-P7).**
- **P1** Installed does not grant: installing makes a thing only *grantable*;
  an account uses it only if it is in the account's rights set.
- **P2** The administrator draws the field, a reseller only narrows. What a
  customer can use is: installed, offered by the administrator, in the
  reseller's rights set, in the subscription's rights set. A reseller cannot
  hand out what the reseller does not have.
- **P3** Every account's rights come from a plan or are chosen for that account.
  Three states, named on every screen: **Unlimited** (no plan and nothing set),
  **bound to a plan** (identical to the plan) and **Custom**. Changing even one
  thing on a plan-bound account makes it Custom; there is no "plan + extra".
  A plan is a template for speed, not a requirement.
- **P4** Unlimited is a plan too (Unlimited, Unlimited reseller). It takes
  everything the administrator newly offers; a plan that does not is not
  Unlimited.
- **P5** Narrowing does not break what runs; only new use is refused (D-038).
- **P6** The server enforces; the screen only shows.
- **P7** No silent change: plan change, turning Custom, binding and transfer
  are previewed, approved and audited.

**Rights set.** Quantities, permissions (jobs such as DNS editing, mail,
scheduled tasks, backup, VPN, app installer) and software by offering ID
(D-017; the unit is the version). Third-party software is a separate item in
the same space and is gated at "offering": installed is not offered, and the
administrator sees and approves the permissions it asks for when offering it.

**File access.** FTP over TLS and SFTP are one permission, SSH is a separate
permission, and every user is jailed to their own subscription folder. Plain
FTP is not used. There is no FTP/SFTP/SSH account creation in the panel today.

**Reseller pool (K2).** The pool limits real total usage, not the sum of what
is allocated; a reseller may allocate more than the pool, but the real usage
of all customers cannot pass it. This replaces the alpha.114 allocation rule.

**Transfer (K3).** The unit is a subscription. A customer sends a request; the
reseller or the administrator approves. A pre-check of the receiving side's
pool and rights set runs before anything changes.

**Subscription end (9A, K6, K7).** When a subscription ends, every service
(sites, mail, databases, VPN, scheduled tasks, file access) is suspended and
nothing is deleted. A suspended subscription is at once on the deletable list;
deletion is always manual, with a preview. Every subscription carries a start
date and an end date that may be empty (infinite), ready for billing; price,
period and payment are not added until a payment system exists.

**Not claimed.** Nothing here is implemented. Migration keeps every existing
site, mail, database and service unchanged and adds tables without deleting
columns. The release must prove a rollback (D-025) and a real-server trial.

## D-041 · A fresh install listens on panel port 1923; an existing install keeps its port until the owner changes it

*2026-10-31 (owner's decision) · Source change on `feat/panel-port-1923`, in the v0.1.0-alpha.114 candidate; not published, no installed panel updated*

**Why.** 2083 is cPanel's port. A server that people may also know as a cPanel
host should not share the number, and a new CelikPanel owner should not have
to change it first.

**Decision.**
- A fresh install listens on **1923**. A server installed before alpha.114 keeps
  the address in `/etc/celikpanel/panel.env`. That file is the single source of
  truth: `install.sh` writes it once and an update never rewrites it
  (`update.sh` reads the kept address from it first). The owner's Frankfurt and
  Boston stay on 2083.
- The owner changes the port from Settings, Panel, Panel port. The panel first
  binds the new port, opens it in the firewall and answers on both. The owner
  confirms from the new address. Only then does the Agent rewrite the single
  `CELIKPANEL_LISTEN` line, over the exact file it saw at the start, and the
  old port closes. A timeout (10 minutes), a cancel or a restart keeps the old
  port. If the owner edited the file in the meantime, that is reported and the
  file is never overwritten.
- A peer's port always comes from its declared address, never from this
  server's default; a join address must carry its port.
- A server that is part of a pair, or has a server joined to it, refuses the
  change (`PANEL_PORT_PAIRED`). The other server stores this server's address,
  and there is no way yet to tell it the new one. The owner's pair stays on
  2083 until a peer endpoint update exists (planned for alpha.115).

**Resilience contract (D-025).** Affected: persisted configuration evidence
(`panel.env`), an access gate (the listen address) and a privileged Agent
claim (`Agent.SetPanelListenPortV1`). Schema: `047_panel_port_change.sql`
(numbered 047 to 051 across the alpha.114 packages; this one is 047), one
additive table. Recovery: any step before the owner's confirmation from the new
address leaves the old port in place; the single file write is the commit
point. Evidence: component tests and lab runs 1 and 2 (port change, the pair
refusal, a mixed pair with an alpha.113 first server on 2083 and a candidate
joined server on 1923). Remaining gaps: a restart during the trial and port
rollback were not run in the lab, and nothing was measured on an installed
server.

---

## D-040 · A website certificate is renewed by the operating system's certbot, not by the Panel

*2026-10-30 (clock date) · Correction of an invariant violation found in source; in source on branch `fix/site-cert-native-renewal`, component-tested and one disposable chroot run against a local test CA; not published, nothing measured on an installed server*

**What was wrong.** D-022 and the constitution (§2) require that panel outage,
license loss or removal never stops certificate renewal. Every ACME website
certificate was kept in CelikPanel's isolated certbot store
(`/etc/celikpanel/certbot`, `/var/lib/celikpanel/certbot`,
`/var/log/celikpanel/certbot`), copied into an immutable snapshot under
`/etc/ssl/celikpanel/<domain>/sha256-…/` that nginx named, and renewed only by a
goroutine in the running Panel every 12 hours. The operating system's
`certbot.timer` never saw those lineages, and a renewed one could only be served
after the Panel re-rendered the vhost. With the Panel stopped or removed every site
certificate expired within 90 days. A failed renewal only wrote
`renewal_status = 'failed'`; nothing told anyone.

**Decision (planner's, on the owner's standing direction of D-022 and D-025).**

1. **Native store, fresh lineage.** Every website certificate this release issues,
   first or replacement, is a certbot lineage in the standard store
   `/etc/letsencrypt`, named `celikpanel-site-<domain id>-<24 hex>`
   (`transport.IsNativeSiteLineage`). The authenticator is `webroot` with the site's
   own root-owned challenge root
   (`/var/lib/celikpanel-agent/acme-http-01/subscriptions/<s>/domains/<d>`), served
   by the plain nginx file `/etc/nginx/celikpanel-managed.d/<domain>/acme-http-01.conf`
   that every server block of the site includes. certbot itself writes the renewal
   configuration (authenticator, `[[webroot_map]]`, ACME server, account). A failed
   replacement never touches the lineage being served.
2. **nginx names certbot's live files** (`/etc/letsencrypt/live/<lineage>/fullchain.pem`,
   `privkey.pem`), so a renewal needs no re-render. The Agent accepts such paths only
   for the lineage of the same domain identity, only when every live link resolves
   into that lineage's own `archive/` directory and the key matches.
3. **Renewal is the operating system's.** `certbot.timer` (Debian, Ubuntu),
   `certbot-renew.timer`, `snap.certbot.renew.timer` or `/etc/cron.d/certbot` runs
   `certbot renew`. Issuance enables the timer when it can and says so when it
   cannot (`renewal_warning`). The Agent refuses to renew a native lineage
   (`ErrNativeSiteRenewal`), so two renewers never race on one lineage.
4. **One deploy hook, plain sh, no CelikPanel program:**
   `/etc/letsencrypt/renewal-hooks/deploy/celikpanel-site-certificates` (root 0755,
   first line `# celikpanel-site-deploy-hook v1`). For `celikpanel-site-*` lineages
   only, it runs `nginx -t` and reloads nginx when the test passes; when CelikPanel's
   Postfix SNI map names the lineage and Postfix still uses that map, it rebuilds the
   map as it is on disk (`postmap -F`, which embeds the certificate files) and
   reloads Postfix; when CelikPanel's Dovecot TLS drop-in names it, it reloads
   Dovecot. It writes no configuration file. It writes one record
   `/var/lib/celikpanel-site-certificates/<lineage>` (`format=celikpanel-site-deploy-v1`,
   time, `nginx`, `mail`, `dovecot` outcomes) and exits non-zero when one of them
   could not load the certificate
   (certbot 4.0 logs that as a hook warning and still exits 0, measured; the record
   is what tells the Panel). It is written only when absent;
   a file the owner changed or removed is kept and named on the page (D-031 style:
   detected, never overwritten).
5. **EAB never leaves the issuing run.** ZeroSSL and Google Trust Services
   credentials go to certbot through a 0600 `--config` file in a 0700 temporary
   directory removed after the run; they are not on certbot's command line (which
   certbot logs) and certbot does not copy them into the renewal configuration. The
   account certbot registers with them stays in `/etc/letsencrypt/accounts`.
6. **The Panel observes, records and tells.** The 12-hour job (and every opening of
   the certificate page) reads `Agent.SiteCertificateRenewalStateV1` (read only):
   certbot's renewal configuration, the certificate the live files name, the deploy
   record, certbot's own newest "Failed to renew certificate <lineage>" log line, and
   the scheduler. One state comes out: `scheduled`, `renewed`, `failed`, `overdue`,
   `expired`, `scheduler_missing`, `disabled`, `deploy_incomplete`, `hook_missing`,
   `hook_changed`, `owner_configured` (renewal settings changed outside CelikPanel;
   kept), `lineage_missing`, `unknown`. A later expiry than the ledger's is recorded
   as a renewal; unknown records nothing and never replaces a known failure; an
   activation outbox state is never overwritten. The certificate card shows the
   reason, who acts (the server administrator), the concrete next action
   (`sudo certbot renew --cert-name <lineage>`, `sudo systemctl enable
   --now certbot.timer`, `sudo nginx -t` and `sudo systemctl reload nginx`, Reissue)
   and how it resumes; the Dashboard lists every problem state whatever the days.
7. **"Renew automatically"** writes certbot's own `autorenew = True|False` line in
   the lineage's `[renewalparams]`; nothing else in the file changes.
8. **Mail SNI** (a site certificate that also secures `mail.<domain>`): an SNI entry
   may name an OS-renewed lineage's live files (`fullchain.pem`, `privkey.pem`), so
   Postfix's map `/etc/postfix/celikpanel_sni` and Dovecot's
   `/etc/dovecot/conf.d/98-celikpanel-tls.conf` name stable paths and a renewal needs
   no new plan: the deploy hook (point 4) rebuilds the map and reloads both, with no
   CelikPanel program. The mail TLS plan (v1, `mutationpayload.CanonicalMailTLSSync`)
   accepts such an entry when its names are one domain and its `mail.` name
   (`NativeMailSNIDomain`; the lineage name carries no domain), and the Agent checks
   that the lineage's files resolve into its own archive and that its certificate
   covers every name. Immutable snapshots (uploaded certificates, earlier releases)
   are unchanged. The mail host certificate keeps its own independent renewal runtime
   (lineages `celikpanel-mail-*`, its own hook); the two hooks act on disjoint
   lineages and the site hook never writes main.cf or the default certificate. A map
   or reload failure is read as `deploy_incomplete` with its own guidance. An owner
   who points `tls_server_sni_maps` at another map is left alone (`map_not_used`).
9. **Certificates of earlier releases** (lineage named after the domain or
   `cp-site-…`, snapshot paths) are **kept renewing by the running Panel exactly as
   before, until they are reissued**. They are not migrated automatically: a
   migration would have to issue a new certificate (a certbot lineage cannot be
   moved between stores without rewriting certbot's own files) and change the
   served vhost on every site at once; the owner reinstalls the test servers anyway,
   and the card says on each such certificate that only the running Panel renews it
   and that one Reissue moves it to the operating system. Reissuing creates the
   native lineage; the earlier lineage stays in the isolated store as the rollback
   record its ledger row is (nothing renews a replaced row). ~~A replaced *native*
   lineage keeps its files for the same reason, and the Panel writes
   `autorenew = False` into it, so the operating system does not keep renewing a
   certificate nothing serves.~~ **Amended (alpha.134), superseding the struck
   sentence:** A replaced native lineage is removed with `certbot delete` once
   nothing names it (/etc files and links, a site row, a retained update
   snapshot), after the update is verified; its ledger row stays as the record
   (alpha.134).

**Contracts.** No schema change (46). `ssl_certificates.renewal_status` gains the
additive values `os_<state>`; `cert_path` of a native row is certbot's live full
chain, `lineage_name` the native lineage. New Agent RPCs
`SiteCertificateRenewalStateV1` (read) and `SetSiteCertificateAutoRenewV1`
(certificate mutation, build-gated); the mail TLS plan v1 reader also accepts a
native lineage's live files in an SNI entry (an additive reader change, same
version);
`IssueLetsEncryptCertificate` now always issues into the native store;
`DeleteCertLineage` and `ReconcileSiteCertLineages` accept native names. New on-disk
artifacts: the deploy hook v1 and the deploy record v1.

**Going back to an earlier release.** The native files keep serving and renewing.
That release's Agent refuses the live path when it re-renders the site's vhost (the
file on disk stays as it is and keeps serving), its renewal job records the native
certificate as failed (it cannot renew it; the OS still does), and its lineage
cleanup never names a native lineage. A committed mail TLS plan whose SNI entry names
a native lineage is refused by that release's plan reader: Postfix and Dovecot keep
their files and keep serving, but that release cannot change mail TLS until it is
brought forward again or the domain's mail certificate is switched off and on.
Forward again, everything is read as it is.

**Removal of the Panel.** Retain `/etc/letsencrypt`, the deploy hook, the site's
nginx files including `/etc/nginx/celikpanel-managed.d/<domain>/` and the challenge
roots under `/var/lib/celikpanel-agent/acme-http-01/` (no uninstaller exists yet; any
future one must keep them). The record directory is optional.

**Evidence and limits.** Component tests (Agent, Panel, web). One real-system run in
a disposable Debian 13 chroot with Debian's certbot 4.0.0, nginx 1.26 and Pebble
2.6.0 as the CA, EAB required ([deploy/e2e/d040](../deploy/e2e/d040/README.md)):
the Agent's own code issued; certbot's dry run, then the timer's own command
renewed, nginx served the new certificate and Postfix (STARTTLS, map type `hash`)
and Dovecot 2.4 (IMAPS) offered it for `mail.<domain>` with no CelikPanel program
present, their configuration files byte-identical; a failed renewal and an nginx that
could not load the renewed certificate were read as `failed` and `deploy_incomplete`
(mail still took it). **Not shown:** a systemd-driven timer firing on a booted
system, Ubuntu (snap certbot), Arch and Dovecot 2.3's `ssl_cert = <` form, a real
CA, the Panel's observer against a real Agent, reboot; the distro config matrix
has the new cases but was not run on its five releases for this change. P0.5 is
advanced for websites only; it stays partial and every open acceptance item stays
open. The update pause of `deploy/panel-tls-snapshot.sh` also holds the website
renewal for the length of an update, as it already did for webmail and mail.

### Amendment (2026-10-30, clock date): certificates of earlier releases move at their next renewal; Dovecot 2.3, Ubuntu 24.04 and Arch measured

*Branch `fix/cert-mail-known-gaps` from `release/alpha113`; not published; nothing
measured on an installed server.* Owner's direction for alpha.113: no known problem
may remain.

1. **Point 9 changes.** A certificate of an earlier release (isolated store, or a
   lineage named after the domain) is no longer only kept renewing by the running
   Panel until a person reissues it: at its next renewal (the 12-hour job, within 30
   days of expiry) the Panel replaces it with a native lineage
   (`cmd/panel/site_cert_legacy_move.go`) through the same Agent issuance a Reissue
   uses, with the same names (the mail name when the old certificate covered it),
   automatic renewal and secure mail. The earlier certificate serves until the new
   row is active and nginx's tested configuration names its live files; a later
   failure is the renewal outbox's (`activation_pending`, `dependents_pending`,
   waiting for the owner). A failed move records `move_failed_<kind>` (additive
   `renewal_status` values; the row stays active and serving) and is retried every
   run; from 14 days before expiry the earlier renewal runs instead and the move
   failure is kept on the card. An answer that never arrived records nothing
   (unknown); a lineage issued but never recorded is removed by the startup lineage
   reconcile. The card says "nothing needs to be done", or the failure, who acts,
   the next action and how it resumes (`legacy_move` additive field). **Not moved by
   itself:** a certificate from an authority that requires EAB (ZeroSSL, Google Trust
   Services), because CelikPanel does not keep those credentials; its card keeps
   "Reissue it once". A replaced earlier-release lineage that lived in
   `/etc/letsencrypt` itself (releases before the isolated store) is left as it is,
   as after a manual Reissue.
2. **Distro config matrix.** The native SNI fixture is certbot's real layout
   (archive versions, live links); the matrix starts the real Dovecot and Postfix,
   checks every SNI name's certificate (IMAPS 993, SMTP STARTTLS 25) and the no-SNI
   default, then switches the live links to the next version as `certbot renew`
   does, runs the site deploy hook (a stand-in `systemctl` maps reload to each
   program's own command; containers have no systemd) and checks the renewed
   certificate is served. Arch's Dovecot is rendered with CelikPanel's Arch main
   file and MariaDB with Arch's `/etc/my.cnf.d/server.cnf`; the earlier N/A labels
   for both were outdated.
3. **Real boot.** `deploy/e2e/cert-mail-boot` boots Ubuntu 24.04 and Arch cloud images
   under QEMU (packages from the release's mirrors, then no route out), issues with
   the Agent's own code against a local Pebble, lets the release's own timer fire
   (a runtime drop-in under `/run` moves only its schedule), then reboots.

**Evidence** ([cert-mail-20261030](../deploy/e2e/dns-pair-acceptance/evidence/cert-mail-20261030/)).
Matrix on Debian 12, Debian 13, Ubuntu 22.04, Ubuntu 24.04 and Arch: 0 FAIL; Dovecot
2.3.19/2.3.16/2.3.21 (`ssl_cert = <`) and 2.4.1/2.4.5 serve each SNI name's
certificate on IMAPS, Postfix on STARTTLS, and the renewed one after the site hook;
no-SNI clients get the default certificate. Real boot, no CelikPanel program present:
Ubuntu 24.04 (certbot 2.9.0 deb, `certbot.timer`, Dovecot 2.3.21, Postfix map `hash`)
and Arch (certbot 5.8.0, `certbot-renew.timer` disabled before and enabled by the
issuance, Dovecot 2.4.5 with CelikPanel's main file, Postfix map `lmdb`): the timer
started the package's service, certbot renewed, the hook record read `nginx=reloaded
mail=reloaded dovecot=reloaded`, https, SMTP and IMAPS served the renewed certificate,
mail configuration byte-identical; after a reboot the timer is enabled and active and
the renewed certificate is still served; the Agent reads `scheduled`, hook
`installed`. Lab notes: Pebble keeps accounts in memory (a renewal across a reboot of
the lab CA fails `accountDoesNotExist`), and certbot 5 renews at a third of the
lifetime, so the lab issues ten-minute certificates (Ubuntu ran with one-day ones).
Panel move: component tests only. **Not shown:** an installed server, a real CA, the
move against a real Agent and CA, snap certbot, the remaining WARNs of the matrix
(systemd 252/249 ignore two unit keys; nginx 1.24 "protocol options redefined" in the
all-files-together case on Ubuntu 24.04). P0.5 stays partial.

---

### Amendment (2026-10-26, clock date): webmail on its own address, served by the server's own web server; implemented in source for the v0.1.0-alpha.110 candidate

The owner approved on 2026-10-26: webmail must not run on the panel's origin, where
a script running in Roundcube (its past XSS CVEs 2023-5631, 2024-37383,
2024-42009) could call `/api/v1` as the signed-in administrator. alpha.109 kept
`/webmail/` behind the panel's strict policy, so Roundcube's interface could not
start there. Webmail gets its own address, served by the server's own nginx, so it
also answers while the panel is stopped (D-022). On the names, in the owner's
words: "https://mail.celikhost.com/ diyeyim … frankfurt ya da boston diye
prefixleri kullanmak istemiyorsam" (say https://mail.celikhost.com/ … if I do not
want to use prefixes like frankfurt or boston). In source for the v0.1.0-alpha.110
candidate (not published; nothing measured on an installed server).

1. **Address per server, chosen by the administrator.** Any host name (default
   suggestion: the mail host name from Server setup, never the panel's own name,
   because a browser sends the panel's sign-in cookie to every port of a name).
   Recorded in `panel_settings` (`webmail_address`); no schema change.
2. **Read-only check first.** Public DNS (the fixed public resolvers, every one of
   them) must answer only this server's addresses. Not yet: the exact record to
   add, and when this panel hosts the zone, adding it through the zone's own
   record editor after confirmation. Pointing elsewhere: refused with expected and
   actual addresses, naming the other DNS server when it is that one. Not known
   when DNS could not be asked. Ports 80 and 443 closed in the firewall: said with
   where to open them; CelikPanel never opens ports by itself.
3. **One confirmed operation** (`webmail_address`, durable, the server checks
   again): certbot's certificate for the name (HTTP-01 on port 80 through nginx
   with the panel's challenge root, the same rules as the mail certificate;
   renewed by the operating system's certbot timer, nginx reloaded by certbot's own
   deploy hook); one native file
   `/etc/nginx/conf.d/celikpanel-webmail-origin-<name>.conf` (port 80: the check
   and a redirect to HTTPS; port 443: Roundcube's public tree through webmail's
   bound PHP-FPM socket, its own policy `frame-ancestors 'self'`, HSTS, nosniff,
   Roundcube's inline start-up script allowed on that origin; CelikPanel's PHP
   check only from this server); `nginx -t`, reload, proof over HTTPS on the name
   (served certificate, PHP version and extensions, the login page with its
   policy, its stylesheet as text/css). Any failure puts the file back as it was
   and keeps the certificate. Another server block that already answers the name,
   or listens on an explicit public address on port 80 or 443, is refused with the
   file; the mail certificate's own port-80 server may be shared (alpha.113: that
   server then redirects to `https://` while the address is enabled and answers
   404 again when it is removed, the check staying reachable over http; one the
   owner changed is left as it is, said). Files the owner changed are never
   overwritten or removed.
4. **Roundcube's own settings** for the origin (`use_https`, `session_samesite`
   Strict) are added only to its configuration in CelikPanel's form; an
   owner-edited configuration is left as it is and said. IMAP and SMTP stay local.
5. **The panel's `/webmail/`** redirects (302) to `https://<address>/`; without an
   address it is a short page under the panel's strict policy saying where the
   address is set. The Roundcube proxy is removed from the panel's origin. Links
   come back only to the address; mailbox users need no panel account.
6. **Change and removal.** Changing the name enables the new one and removes the
   old file only after the new one proved. Removal is its own confirmed operation;
   the certificate stays unless the administrator asks. Removing Roundcube removes
   its address files too (certificates stay).

**Not built (next steps, recorded).** One address for mailboxes on several servers
(Roundcube's per-domain IMAP host routing); customers' own `webmail.<domain>`
names. A peer server's own enabled address is not read (no remote API is called for
it); the DNS answer and the known peer address are what the check compares.

**Evidence.** Component and mounted tests (Agent, Panel, web); one real-system run
on a disposable Debian 13 virtual machine from the kept base image, with a
disposable test CA instead of Let's Encrypt
([deploy/e2e/d038/alpha110-debian13-20261026](../deploy/e2e/d038/alpha110-debian13-20261026/README.md)).
Not measured on an installed server. This amendment closes no P0 item.

---

## D-039 · One successful license check keeps management open for up to seven days offline; panels in use check about hourly

*October 30, 2026 (clock date) · Owner approval of 2026-10-29 ("ok" to: license verification valid about 7 days offline, checked about hourly) · Source change on `feat/license-offline-grace`; not deployed, no installed panel updated*

**Why.** Since #134 (v0.1.0-alpha.64) the service signed a one-minute window and
the panel capped every receipt at `issued_at + 60 s`. One central outage of
celikpanel.net longer than a minute therefore closed the management screens of
every installed panel at once (sites, mail and DNS kept running). That is a
single point of failure across all customers, at odds with D-022's owner
independence.

**Decision.**
- The membership service signs `refresh_after = now + 3600` and
  `offline_until = min(now + 7 days, annual expiry)`; the v1 format already
  permitted seven days, so no format change.
- The panel honours `min(offline_until, issued_at + 7 days, expiry)` and checks at
  the earlier of `refresh_after` and one hour, minus up to a fifth as
  deterministic per-server jitter. Failures back off 1→30 minutes (also jittered),
  never past the lapse; after a lapse, 30 seconds on use. Only authenticated use
  or "Check again" contacts the service; an idle server has no timer.
- A due check waits at most 3 s while the receipt is still valid (single shared
  refresh), so a reachable service's explicit rejection (`invalid_activation` after
  remove, release or key replacement; `invalid_license`, `license_in_use`,
  `license_expired`) still closes management on the very request that discovered
  it; an unreachable service costs one request at most 3 s per retry delay.
- Clock safety: the window is anchored on the service's `issued_at`; a clock more
  than 5 minutes before it, more than 5 minutes below the persisted local
  high-water mark `seen_at`, or set back while running (wall vs. monotonic) gives
  `verification_unavailable` / `clock_behind` until a check succeeds.
- D-024 guidance: the license page and Dashboard say "the license service cannot
  be reached; nothing to do; works until …", warn in the last 48 hours with who
  acts (the server administrator: allow outbound HTTPS to celikpanel.net, then
  Check again), and a lapse names its cause on the recovery screen.

**Compatibility.** Old panels (alpha.64 … this release) accept seven-day receipts
and keep their own 60-second cap and 45-second refresh; new panels receiving the
old service's 60-second receipt honour exactly that minute. Panels before
alpha.64 already honoured the signed window. The local `seen_at` field is ignored
by older panels on downgrade.

**Resilience contract (D-025).** Affected: access gate and persisted license
evidence (`license.json` gains the optional local `seen_at`; signed payload
unchanged). Recovery: a lapse or clock fault recovers by the next successful
check, on use or "Check again"; nothing is rewritten without a verified answer.
Evidence: component tests (licensing, cmd/panel, web, PHP service and HTTP flow,
PHP↔Go interop, an unchanged alpha.112 licensing package against a new-service
receipt). Remaining gaps: no native multi-day outage run on a real installation;
root on the server can still defeat any local check (restore an old file and set
the clock back), as before; the membership service change must be deployed by
the owner.

*Amendment (2026-11-14, D-047):* the owner approved a 30-day offline window, no
longer cut at the annual expiry, and a protection state instead of the lock. Until a
release implements D-047, the seven days above remain what panels and the service do.

## D-038 · Versions, use and security follow one principle for every component: the owner chooses, the panel recommends and warns, nothing in use is removed, nothing is moved silently, and patches are the operating system's job

*October 24, 2026 (clock date) · Owner direction of 2026-10-24, approved the same day ("onaylıyorum") · A principle, not a statement of shipped capability: see "What exists today" at the end*

On 2026-10-24, looking at the removal dialog for PHP-FPM 8.4 on Frankfurt
(v0.1.0-alpha.106), the owner wrote: "müşterilerin websiteleri de farklı
versiyonlarda php kullanıyor olabilirler. Bunu da kontrol etmelisin. belki de
müşteri illa o sürümü kullanacaktır. php 8.4 zorunlu iken php 8.5'e zorlamak
olmaz. fakat güvenlik yamalarını zorlamalı mıyız. tüm sunucuyu riske sokar mı"
(In English: customers' websites may run on different PHP versions too; you
must check that as well; perhaps a customer needs exactly that version; forcing
PHP 8.5 while 8.4 is required is not acceptable; but should we force security
patches; does it put the whole server at risk?) And then: "php dışında da diğer
componentler için de geçerli bu düşünceler, planlar. program özgü çalışmıyoruz.
prensip oluşturmaya çalışıyoruz." (In English: these thoughts and plans apply
to the other components too, not only PHP; we are not working per program; we
are trying to form a principle.) The owner approved the seventeen points below
after a second review for gaps.

This entry turns what was decided for PHP and the panel's own PHP tools in the
alpha.100 and alpha.104–alpha.106 work (the D-037 amendments) into one principle
for every component: web servers, PHP, Node.js, databases, caches, mail, DNS,
security tools and the panel's own tools alike. It extends D-002 (honest
versions), D-022 (owner-controlled infrastructure), D-024 (actionable guidance),
D-034 (bundles recommend, never impose) and D-036 (a version shown is the package
database's answer).

**The principle.**

1. **The owner of a thing chooses its version.** Which version a site, a
   database or an application runs on is decided by whoever owns it. The panel
   recommends and warns; it never imposes a version and never moves anyone's
   work to another version by itself.
2. **Nothing in use is removed.** Before a component or a version is removed,
   the panel names everything that uses it: sites, databases, mailboxes, other
   components and the panel's own tools. If anything uses it, the removal is
   refused. A move is offered only where it can be verified safely and only when
   the person asks for it; a customer's site or data is never moved by itself.
3. **Show first, prove after, roll back otherwise.** Before every install,
   removal or move, the panel shows exactly what will change on the server;
   anything unexpected needs the person's confirmation. After the operation the
   panel proves that the result works; if it does not, it restores the previous
   state and says so. Every operation that restarts a shared service says so,
   with the expected interruption, before it starts; no operation restarts
   another service as a side effect without saying it.
4. **Security patches within a version are the operating system's job.** They
   do not change a version and they must be applied. The operating system's own
   automatic update applies them, independently of the panel: the server keeps
   being patched when the panel is absent. The panel shows the state in one
   place — whether automatic updates are on, whether security updates are
   waiting, when they last ran — and treats automatic updates being off as a
   warning. The panel never switches that setting off silently.
5. **An unsupported version is marked plainly, never forced.** A version that no
   longer receives security fixes is marked visibly wherever it appears, and the
   places that use it get a warning. Installing or choosing such a version asks
   for confirmation. The decision to move stays with the owner.
6. **Every workload runs in its own space.** Every site, database and mail
   domain runs under its own user, separated from the others, so that one
   workload on an old version does not endanger the rest. Where that separation
   is missing, the panel says so.
7. **A version change that converts data is irreversible and is never a side
   effect.** A major database upgrade (PostgreSQL 16 to 17, a MariaDB major
   step) converts the data on disk and there is usually no way back; on Debian a
   new PostgreSQL package does not take over the old cluster but opens an empty
   one beside it. Such a change is never done as part of another operation: the
   panel first shows whether a backup exists, says plainly that there is no way
   back, and asks for confirmation.
8. **Removing a component is not deleting its data.** When a component is
   removed, its databases, mailboxes and site files stay, and the panel says
   where they are. Deleting data is a separate, explicitly requested operation.
   System configuration files do go with a purge; if the owner edited one, the
   panel says so beforehand. When a reinstall finds old data, it asks what to do.
9. **What the package manager did not install, the operating system does not
   patch.** Roundcube is installed by the panel from its own package; the
   operating system never updates it. For such components, reporting a security
   update and applying it with the person's confirmation is the panel's job,
   through the same show-and-confirm flow. The panel lists plainly which
   components lie outside the operating system's updates.
10. **Patched is not restarted.** When a library such as OpenSSL is patched,
    the services that use it keep running the old code until they are
    restarted; a kernel update needs a reboot. The panel shows "services waiting
    for a restart" and "server waiting for a reboot", says the expected
    interruption, and leaves the timing to the owner.
11. **"Unsupported" is defined correctly.** PHP 8.1 on Ubuntu 22.04 is out of
    its upstream's support but is patched by Ubuntu until 2027. A false warning
    pushes people into needless moves. The definition is: whoever provides this
    package no longer ships security fixes for it. That information comes from a
    dated source; when it is unknown, the panel says "unknown" and does not
    guess.
12. **Third-party repositories are confined.** The repository that brings PHP
    8.5 and 8.6 was, on Frankfurt, a candidate to replace the system's base PHP
    packages with its own. A third-party repository is enabled only for the
    component that needs it, pinned so that it cannot replace the
    distribution's other packages, and the panel shows which repository was
    enabled, by whom, when, and the state of its signing key. When a key
    expires, updates do not stop silently; the panel says so.
13. **The panel counts only what it knows, and says so.** The owner may install
    things outside the panel; that is part of the design (D-022). Instead of
    "nothing uses it", the panel says "nothing CelikPanel knows of uses it".
    Before a removal it also looks, as far as it can, at the system's own
    traces: web-server configuration that points at the socket, dependent
    services, open connections.
14. **A customer chooses among what is offered; what they chose is never changed
    silently.** The administrator may decide which versions are offered to
    customers (for example, hide unsupported ones). A version a customer already
    chose is never changed by itself; the customer sees the warning on their own
    page.
15. **The panel separates "tested" from "allowed".** Versions the panel was
    tested with are marked; the others are offered as "installable, not
    tested". Again no block, only information.
16. **Every decision is recorded.** A version choice, a confirmation of
    unexpected packages, a confirmation of an unsupported version, a move: who
    confirmed what, and when, goes to the audit log.
17. **An operating-system release upgrade belongs to the owner.** Moving from
    Debian 13 to 14 changes every component version at once. The panel never
    starts it; the owner does. The panel states which operating-system releases
    it supports, lists what would change before the upgrade, and stays up after
    it (D-001: never re-image the server).

**What exists today (2026-10-24).** Points 2 and 3 are largely in place for PHP
versions, the panel's PHP tools and component removal (alpha.100, alpha.104,
alpha.105, alpha.106): removal simulation and refusal by name, install
simulation with confirmation of notable packages, per-tool PHP binding with
proof and rollback, "who uses it" on PHP versions, the verdict-first removal
dialog. Points 1, 5 and 14 exist for sites' PHP versions. Points 4, 6 (as a
fact of the pool and account design, not as a check), 7, 8 (partly, in the
alpha.100 removal texts), 9, 10, 11, 12, 13 (partly), 15, 16 (partly, through
the existing audit log) and 17 are not implemented across components. A
read-only audit of every component against these seventeen points follows this
entry; the gaps it finds are closed in one release, not piecemeal (owner rule of
2026-10-23: leave nothing for the next release).

**What this does not authorize.** No live configuration of installed servers,
no panel-initiated operating-system upgrade, no change to the licence policy,
and no assistant-initiated installed-panel update: the owner starts every
installed-panel update from the panel's own update screen (AGENTS.md).

### Amendment (2026-10-24, clock date): implemented in source for the v0.1.0-alpha.107 candidate

The owner approved the twelve gap items of the read-only audit of `main`
(703f386da) on 2026-10-24 ("ok") for one release. In source for the
v0.1.0-alpha.107 candidate (not published; nothing measured on an installed
server). Per point, what now exists and what remains:

1. **The owner chooses.** With a vendor repository enabled (Sury PHP, PGDG), a
   plain install takes the exact package the distribution's default brings
   (`php8.4-fpm`, `postgresql-17`), never the moving default package; moving
   default packages already installed are reported on the repository card with
   the owner's optional command, never removed. A site's Node.js version moves
   only on request (below, point 9). *Remains:* nothing for these components.
2. **Nothing in use is removed.** Unchanged from alpha.104–alpha.106; the wording
   is now "nothing CelikPanel knows of uses it" (point 13).
3. **Show, prove, roll back.** The install simulation classifies upgrades
   (`Inst name [old] (new)`) apart from new installs, names them for
   confirmation, and refuses by name — whatever was confirmed — a step that
   would replace a distribution package with a vendor repository's version.
   A dependency's distribution security update (on Debian 13, `postgresql-17`
   needs `perl-base`'s) is named and waits for confirmation. Webmail updates, Node.js moves and an application's account move are proved
   and put back otherwise. Every restart offered here says what it interrupts
   before it starts; the webmail update says that no service is restarted.
4. **Patches are the operating system's job.** Security → Security updates reads
   the operating system's own state: automatic updates on or off
   (unattended-upgrades on apt; on pacman and DNF what is true), the last run,
   waiting updates and security updates, the vendor origins the automatic
   updates do not cover, and what CelikPanel installed outside the package
   manager (Roundcube, Node.js). Off is a warning with the owner's command. With
   confirmation it writes one separate drop-in,
   `/etc/apt/apt.conf.d/52celikpanel-vendor-origins`, adding the confined vendor
   origins; the owner's files are never edited, and an edited drop-in is kept as
   it is. The Panel never switches automatic updates off.
5. **Unsupported is marked, never forced.** The dated support table (point 11)
   marks versions on component rows, version lists, the bundle strip and the
   site PHP and Node.js pickers, including the customer's own page. Choosing a
   site PHP version that no longer receives security fixes, or installing one,
   asks for confirmation (`SUPPORT_CONFIRMATION_REQUIRED`), recorded in the
   audit details.
6. **Every workload in its own space.** A new Node.js application runs under its
   site's own user (schema 45, `sites.app_run_as`). An application made before
   keeps the shared web user and says so, with an explicit "Run under the site's
   own user" that stops the application, changes the files' owner inside its
   directory only (through the directory opened as a root, never following a
   link out of it, each path re-checked when changed), rewrites the unit,
   requires an answer and otherwise puts both back. Shared
   isolation is said as a fact: webmail, phpMyAdmin and phpPgAdmin share
   PHP-FPM's default pool; all mailboxes live under one vmail user.
   *Remains:* those shared spaces are said, not separated.
7. **A data-converting change is never a side effect.** With PGDG enabled, a
   plain PostgreSQL install no longer follows PGDG's moving default to a new
   major, and the confinement keeps a manual `apt upgrade` from doing so. A new
   cluster after an operating-system upgrade is reported (point 17). *Remains:*
   CelikPanel offers no major-upgrade flow (with backup check and confirmation);
   a major upgrade stays the owner's own step.
8. **Removing is not deleting.** PostgreSQL and MariaDB are removed with
   `apt-get remove`, not purge; the dialog says where the data stays
   (`/var/lib/postgresql/<version>/<cluster>`, `/etc/postgresql`,
   `/var/lib/mysql`), and an install that finds such data says it will use it
   as it is. The real-system run recorded both with an existing cluster: after
   `remove` the cluster stayed and a reinstall started it with its database;
   Debian's own `purge` of `postgresql-17`, run by hand, deleted the cluster's
   data and configuration. CelikPanel therefore keeps `remove`. *Remains:* a reinstall says what it found
   but does not offer a choice; a purge's configuration-file warning for other
   components is not built.
9. **What the package manager did not install.** Roundcube: the update check
   reads Roundcube's official releases, the row says "Update available", and
   the update (confirmed) downloads the release, verifies its signature with
   Roundcube's pinned signing key, carries configuration, plugins, skins and
   the SQLite database, runs Roundcube's own database update, archives the
   current tree, swaps atomically, proves webmail through its socket and puts
   the previous tree back byte for byte otherwise. Node.js: each installed line
   says its newer patch; installing it is the existing verified install; the
   sites on the old patch are listed and each moves only on request, proved or
   put back. *Remains:* moving Roundcube to another line (1.6 to 1.7) is not
   offered.
10. **Patched is not restarted.** Maintenance → Restarts and reboot lists the
    services still running replaced code (needrestart where installed, the
    processes' own memory maps otherwise, bounded) and whether the server waits
    for a reboot, each with its interruption; a component restarts through its
    own restart action on request, anything else gets the command. It says when
    the operating system's needrestart restarts services by itself.
11. **"Unsupported" is defined correctly.** `internal/supportdata/support-table.json`
    (checked 2026-10-24, with its sources) gives PHP, PostgreSQL, MariaDB and
    Node.js upstream end dates and, per supported distribution release, which
    version it ships and patches. A distribution version is patched as long as
    its release; a vendor or official version follows its upstream; ends soon is
    90 days; unknown stays unknown; a date is stored as precisely as its source
    gives it (Ubuntu's are months). The hard-coded PHP threshold is gone.
12. **Vendor repositories can be confined, by the owner.** Confinement is the
    owner's action from the repository card, never automatic (not at enable,
    not when the Panel starts; review of 2026-10-24): **Confine…** shows the
    plan first — the exact `/etc/apt/preferences.d/celikpanel-<id>.pref` text
    and its SHA-256, the installed packages that keep following the vendor, and
    how `apt-get -s upgrade` differs with and without it — and only that text,
    confirmed by its SHA-256, is written. The origin then provides only what the
    distribution does not ship; every package whose installed version came from
    the vendor keeps following it (the list is sticky while the package is
    installed, so nothing from the vendor is left without its updates). A file
    the owner deleted reads "removed by the owner" and is never written again
    unless asked; an edited file, or any owner rule naming the repository (by
    origin host or by `o=`, `l=`, `n=`, `a=`, `c=`), is kept and named. A version
    only the vendor ships (no distribution candidate) takes the vendor's shared
    package it needs (Sury's `php-common`, PGDG's `libpq5`) only as a named,
    confirmed item with its versions; otherwise never. The repository card says who enabled it
    and when, the signing key's fingerprint and expiry (warning at 60 days),
    the list's validity and apt's errors and warnings from the Agent's list
    refreshes.
13. **Counts only what it knows.** Removal dialogs say "Nothing CelikPanel knows
    of …". *Remains:* looking at the system's own traces (configuration pointing
    at a socket, open connections) beyond the PHP tools' nginx lines is not built.
14. **The customer's choice.** Marks and the confirmation reach the customer's
    own PHP picker. *Remains:* the administrator cannot yet hide versions from
    customers.
15. **Tested and allowed.** The supported operating-system list separates tested
    releases from accepted ones. *Remains:* per-component "tested" marks beyond
    alpha.105's PHP warning.
16. **Every decision is recorded.** Schema 45 adds `audit_logs.details` (bounded
    JSON): component, package, version from and to, confirmed notable packages,
    an unsupported version's confirmation, moves and outcomes; site PHP and
    Node.js version changes, application account moves, repository confinement,
    the updates drop-in and an operating-system change marked reviewed are
    audited. The audit page shows the details.
17. **The operating-system release belongs to the owner.**
    `internal/supportdata/os-releases.json` lists the supported releases
    (Debian 13 and Ubuntu 24.04 tested; Debian 12 and Ubuntu 22.04 accepted, not
    tested; Arch rolling for development; the RHEL 9 family a preview that
    refuses installation); Server setup shows this server's place in it and its
    patch date. The Panel records the release and what an upgrade changes
    underneath it; when the release differs, a read-only comparison says what
    changed (a repository naming the old codename, a new PostgreSQL cluster, PHP
    lines, MariaDB's version) with the next action, until the administrator
    marks it reviewed. CelikPanel never starts an upgrade. *Remains:* the
    changes are listed after the upgrade, not predicted before it.

**Schema and recovery.** Migration 045 adds two nullable columns
(`audit_logs.details`, `sites.app_run_as`); rows written before keep NULL and
read as before. An older release refuses ledger 45 by design, so going back is
the pre-update snapshot restore (D-025), not a downgrade in place. The
confinement files, the drop-in and the Agent's records are additive files; the
owner removes them with `rm` and `apt-get update`, and CelikPanel keeps an edited
one as it is.

**Evidence.** Component and mounted tests for every point above; real-system
runs on disposable Debian 13 virtual machines, the second after the review for
the owner's confinement
([deploy/e2e/d038/alpha107-debian13-20261024](../deploy/e2e/d038/alpha107-debian13-20261024/README.md)).
Not measured on an installed server. This amendment closes no P0 item.

### Amendment (2026-10-25, clock date): two lanes, PostgreSQL majors side by side, and the remaining items; implemented in source for the v0.1.0-alpha.108 candidate

The owner approved two directions on 2026-10-25. On repositories: "güvenlik ve
stabilite her zaman daha önemli. özgürlük vereceğiz diye sistemi ölüme
göndermeyelim" (security and stability always come first; let us not send the
system to its death in the name of freedom). On PostgreSQL: "postgresql 16 başka
17 başka 18 başka; farklı portlara kurulmalı; portlar düzenlenebilmeli; 16 varken
17'yi başka porta kurar, veritabanlarını taşır, sonra 16'yı kaldırır" (16, 17 and
18 are different things; each on its own port; ports editable; with 16 in place,
install 17 on another port, move the databases, then remove 16). In source for the
v0.1.0-alpha.108 candidate (not published; nothing measured on an installed server).

**Two lanes (refines points 1, 4 and 12).**

1. **The default lane is the operating system's own packages.** On a server where
   no vendor repository is enabled, PHP-FPM's and PostgreSQL's pages say so ("the
   operating system's packages"); the version lists name the maintained versions
   only a vendor repository ships as locked, with "comes from <repository>, not
   from <operating system>" and who builds and patches them (from the dated
   support table: a version whose provider is upstream on this release).
2. **The vendor lane is the administrator's informed choice, per component,** from
   a short known list: Sury for PHP and PGDG for PostgreSQL, each with its Release
   origin in the catalogue; Node.js keeps its official, checksum-verified builds,
   which the panel already patches (point 9). Enabling a vendor repository is one
   shown-and-confirmed operation (Agent.VendorLanePlanV1, Agent.EnableVendorLaneV1
   in its own `vendor_lane` job): the source line and its pinned key, CelikPanel's
   confinement rule (the alpha.107 text) and the repository's origin in the
   automatic-updates drop-in (the alpha.107 file), each with its file, exact text
   and SHA-256, confirmed by one plan digest. They are written confinement first,
   origin second and the source last, so the source never exists unconfined or
   unpatched; a failed first enable takes back what it wrote. With the operating
   system's automatic updates off or not installed, a first enable is refused with
   the administrator's command. A plain enable of a vendor lane is refused
   (`REPO_LANE_REQUIRED`), except as "Fetch its current key" for one already
   enabled. On a server where the repository is already enabled (both owner
   servers), nothing is switched off or rewritten: the repository card names the
   missing steps with one **Complete…** that writes only those; the owner's own
   preferences rule, an edited CelikPanel file or an edited drop-in is kept and
   named, and a step it blocks says the line the administrator adds. The security
   updates card offers the same action for an uncovered or unconfined vendor
   repository.
3. **The panel's own tools stay on the distribution's PHP by default.** A tool's
   PHP choice preselects a distribution version; a version only the vendor ships is
   marked "meant for sites" with a note. Defaults of a tool's install are
   unchanged.
4. **Customers never enable repositories** (`/api/v1/repo` and the lane are
   administrator routes; tests prove a customer is refused). **Disabling removes
   nothing:** the Agent records which installed packages came from the repository,
   and the version list and the component's page mark them "no longer updated"
   with the date.

**PostgreSQL majors side by side (replaces point 7's "major-upgrade flow").** No
in-place conversion is built. On Debian and Ubuntu (postgresql-common), another
major is installed as its own cluster on its own port: the clusters card on the
PostgreSQL page shows every cluster (version, port, status, data directory, user
databases, the panel's records on it) and offers the majors that have a package
candidate with the port the new cluster will get (the first free one from 5432 up,
read from every cluster's configuration and the listening ports), through the
install preview; the result says the port the cluster really got. A cluster's port
is edited after showing the one changed line and its SHA-256, who is connected now,
the panel's records and the restart's interruption; the cluster restarts, the new
port is proved, and otherwise the old file is written back, restarted and proved.
The firewall stays local-only. A database is moved by copy: pg_dump to a root-only
file, the missing roles created from the source's own definitions (passwords
carried, never printed), pg_restore, then the row count of every table compared on
both sides; the source stays. Switching the panel's record and a site's stored
host and port, switching back, and dropping the source are separate confirmed
steps; dropping the source is refused while anything is connected. Removing a
major is refused while its cluster holds user databases (named), or when they
cannot be read; it is still `apt-get remove`, never purge. **Schema 45 to 46:**
`database_servers.cluster` (NULL in every old row: the cluster on that record's
port, filled on the first clusters read) and the table `postgresql_database_moves`
(the proof and the switch state). **MariaDB:** side by side is not possible from
packages, and its page says so; its in-place major change stays behind point 7 and
is not built.

**The remaining items of the alpha.107 amendment.**

- **Point 14, the customer's choice:** the administrator chooses, per PHP and
  Node.js version line, whether it is offered to customers (a `panel_settings` row;
  default: all offered). A customer's choice of a hidden version is refused
  (`VERSION_NOT_OFFERED`) with the next action (ask the administrator); an
  administrator is never restricted; a site already on a hidden version keeps it
  (a Node.js site may still move to another patch of its own line), and its owner
  sees that it is no longer offered for new choices.
- **Point 15, tested and allowed:** `internal/supportdata/tested-versions.json`
  names, per distribution release, the versions this release's real-system evidence
  exercised (Debian 13: PHP 8.4 and 8.5, PostgreSQL 17 and 18); version lists mark
  "tested" or "installable, not tested". Information, never a block.
- **Point 13, the system's own traces:** before a removal, bounded and read-only,
  the Agent reads web-server configuration (nginx and Apache) naming the
  component's socket or a loopback port, units in /etc/systemd/system that depend
  on its unit, and local programs connected to it now; each is named in the removal
  dialog as a warning (CelikPanel's own files, units and sites excluded, since they
  are named already); otherwise "Nothing CelikPanel knows of …".

**The owner's alpha.107 findings, corrected.** Every install path shows the install
preview and confirmation (the version list and Repair did not; the refusal now says
to press Install again). Sury's key read "expired on 17 March 2021" because the
openpgp package kept the oldest of four self-signatures; the newest valid one now
decides, as apt and gpg read it, and "apt no longer accepts" is said only when apt
reported it. phpPgAdmin's first-install proof on Boston failed because the Agent
runs with `UMask=0027`, so CelikPanel's check file was unreadable to PHP-FPM
(0750/0640): it is now written 0755/0644 and repaired by a proof (new cause
`check_unreadable`); "not running" is said only when the socket is missing or the
unit stopped; a same-version "Use PHP x" only proves; a lost answer is reconciled
by reading. Layout: the install refusal's text no longer splits into columns, the
Components rows keep their names whole at medium widths, the sidebar collapses to
icons (remembered per browser), Roundcube's row has a direct Update, owner commands
start with `sudo` with "if you are root, leave out sudo", and the key line's words
are apart.

**What remains.** Nothing measured on an installed server. The DNF and pacman
families have no vendor lane (apt only) and their paths are covered by component
tests. Node.js has no distribution lane. A vendor repository disabled does not
remove its origin from the drop-in (harmless; the source is gone). PostgreSQL's
move carries role memberships only for roles the copy creates; an existing role on
the target keeps its own password (the proof says so). The shared PHP-FPM pool and
the one vmail user (point 6) are still said, not separated. A purge's
configuration-file warning (point 8) and moving Roundcube to another line (point 9)
are not built. An operating-system upgrade's changes are listed after it, not
predicted (point 17).

**Corrections from the release review (2026-10-25).** A move's copy proves the
rows at copy time only: the source's write counters (its user tables' rows
inserted, updated and deleted, and when its statistics were reset) are kept with the
proof, read again before a switch and before the source is dropped, and either is
refused when the source was written after the copy (copy again, or point the application at the copy first; since alpha.158, 5 December 2026,
the copy is closed; before a switch the way on is to remove the copy, then the server's administrator can move the database on the server, loading a dump as its own user; before the source is removed (the copy may already be in use) neither is removed and the administrator carries over on the server what only the source has, see [tenant isolation](TENANT-ISOLATION.md); the checks compare the write counters and the catalogue's list of tables, without counting rows again) or when that cannot be proved; a source written while
it is copied makes the copy fail. An owner's own source for a vendor address
(sources.list, `*.list` or `*.sources`) gets no second source from CelikPanel: the
lane names it as the owner's and offers only its confinement and automatic updates;
with both, the duplicate is named and blocks; a first enable validates the staged
source together with every existing source. The lane also reads the automatic
updates' timer (disabled or masked is off, unreadable is unknown), and its refusal
says the owner may add the repository themselves instead. A removal is refused as
unknown when pg_lsclusters fails for any reason but its absence; user tables in a
cluster's `postgres` database count as data it holds. A customer's site switched
back to PHP is held to the offered PHP versions. Evidence: unit and mounted tests,
and a short second real-system run of the PostgreSQL and vendor-lane tests on the
same base image ([evidence](../deploy/e2e/d038/alpha108-debian13-20261025/README.md)).

**Schema and recovery.** Migration 046 is additive (one nullable column and one new
table). An alpha.107 Panel refuses ledger 46, so going back is the pre-update
snapshot restore (D-025); the release-recovery harness pins migration 46 (ledger
`6ae06313…`, schema `b5b65789…`). The lane's files are the alpha.107 files; the
owner removes them with `rm` and `apt-get update`.

**Evidence.** Component and mounted tests for every item above; one real-system run
on a disposable Debian 13 virtual machine from the kept base image
([deploy/e2e/d038/alpha108-debian13-20261025](../deploy/e2e/d038/alpha108-debian13-20261025/README.md)).
Not measured on an installed server. This amendment closes no P0 item.

### Amendment (16 December 2026): a fresh webmail install takes the newest signed release on the pinned line

On 15 December 2026 a newly installed server installed the pinned Roundcube
1.6.20 and offered "Update to 1.6.22" the same minute; the owner called it
nonsense, and Roundcube's point releases are mostly security fixes. Point 9
now covers the first install as well: a fresh install takes the newest stable
release on the pinned line, chosen by the update's rule (no draft, no
pre-release, no other line) and verified by the update's own signature check
with the pinned key. The pinned release (now 1.6.22) is the floor and the only
fallback: when the list, the newer archive or its signature cannot be fetched,
or the signature does not verify, the pinned archive is installed with its
pinned checksum and the reason goes to the Agent's log; the update notice then
says that a newer release exists. An installed webmail is unchanged. No schema,
version or sequence change. *Remains:* the other things CelikPanel installs
from outside the distribution's packages were studied in the same round; what
they need is the planner's decision. Evidence: component tests with the release
list and archives served by the tests' own fake, each security check seen
failing with the check removed; the real 1.6.22 archive verified with the
pinned key. Not run on a real server.

## D-037 · Every page is where its name says it is: Settings holds settings; tools, security and maintenance live under Server; the person's own account lives in the personal menu

*October 22, 2026 (clock date) · Owner request of 2026-10-21 and approval of 2026-10-22; in source for the v0.1.0-alpha.98 candidate, published 2026-10-22; on 2026-10-22 the owner's screens showed the new menu on both installed servers after the owner's own update · Amended 2026-10-22: changing one's own email, in source for the v0.1.0-alpha.99 candidate; nothing of the amendment measured on an installed server · Amended again 2026-10-22: Server setup moves under Server, the removal dialog says what is affected, the first visit opens the installed view; in source for the v0.1.0-alpha.100 candidate · Amended 2026-10-23: a removal never removes anything it did not name, and each PHP tool runs on a PHP version the owner chooses; in source for the v0.1.0-alpha.104 candidate; nothing measured on an installed server*

On 2026-10-21 the owner asked: "ayarlardaki bu alt
menüdeki her şey ayarlar ile mi ilgili?" (In English: is everything in this
submenu of Settings really about settings?) and went on: "her işlemin yeri doğru
olmalı. saçma sapan alakasız yerlerde olmamalılar. user friendly yaklaşım önemli.
herkes aradığını kolayca bulsun." (In English: every operation's place must be
right; they must not sit in senseless, unrelated places; a user-friendly approach
matters; everyone should find what they look for easily.) A mockup of the new
layout was shown, then revised after a second thought (below), and on 2026-10-22
the owner answered: "menu düzeni taslağı ok." (In English: the menu layout draft
is OK.)

The question was fair. Settings had eight sections: Server setup, Account
security, Panel HTTPS, License, CelikPanel updates, Server security, DNS
infrastructure and System databases. Four of them were not settings of the panel:
the exposed-services audit is about the server's safety, DNS infrastructure is the
server's DNS role and its peer, System databases is maintenance of SQLite files,
and Account security is the signed-in person's own two-factor panel. A reseller or
a customer, who has no panel to set, saw a Settings whose only section was their
own account. D-019 already says empty management pages are forbidden; a Settings
that exists only to hold someone's own account is the same fault seen from the
menu.

The rules adopted:

1. **A page goes where its name says.** Settings is for choices made once that
   decide how the panel behaves. Tools, the server's security and its maintenance
   belong under Server. What belongs to the person and not to the server (their
   password and their two-factor authentication) belongs in the personal menu.
2. **The final layout (administrator).**
   - Panel (the Dashboard), unchanged.
   - **Hosting:** Domains, Databases, Users, Store, VPN, unchanged.
   - **Server:** Components · **DNS and peer servers** (moved from Settings → DNS
     infrastructure) · Monitoring · **Security** (new page) · **Maintenance** (new
     page) · Import · Audit log.
   - **Settings** (last in the rail) keeps four things: **Panel address and HTTPS**
     (the item was labelled "Panel HTTPS"), License, CelikPanel updates and Server
     setup.
   - **Personal menu** (the user name at the top right): **My account** first, the
     language switcher on a phone (as before), Sign out. Theme and language stay in
     the top bar.
3. **What each moved thing is, and why it is there.**
   - *DNS and peer servers* (`/dns-infrastructure`): today's DNS infrastructure
     content, unchanged: the shared nameservers, this server's role, its peer
     server and DNS replication. It is the server's DNS role, not a panel choice.
   - *Security* (`/security`): answers "is this server safe?" in one place. (1) The
     firewall with its settings (turn on or off, save for reboot, open ports, the
     SSH line), the full box that used to open from the Components page's one-line
     firewall bar. (2) Fail2ban's state, read from the stored component record
     (running; installed but not running; installed, running state not read yet;
     not installed; not checked yet; a failed read is "could not be read" with
     Retry), with a link "Manage Fail2ban" to its component page, or "Open
     Components" when it is not installed. (3) The read-only exposed-services audit
     that was Settings → Server security, moved as is.
   - *Maintenance* (`/maintenance`): Settings → System databases, moved as is
     (inspect and safely maintain the SQLite files CelikPanel and installed
     services keep). The page promises no future feature, such as backup.
   - *My account* (`/account`): the two-factor authentication panel that was
     Settings → Account security, moved as is, and a Password card that opens the
     same password dialog the menu used to open. Roles: administrator, reseller and
     customer, exactly the roles that had Settings → Account security.
   - *Settings* keeps what decides how the panel behaves and is changed rarely:
     the address and HTTPS certificate it is served on, its licence, its own
     updates, and the server's purpose with its setup.
4. **Second thoughts taken before the approval.** The first draft moved Import to
   Hosting and Server setup out of Settings; both were reversed. *Import* stays
   under Server: it is a tool used rarely, and it is looked for among server tools.
   *Server setup* stays in Settings: it is run once and then rarely, for "extend";
   the server's purpose is a configuration choice; a thing done about once a year
   deserves no permanent place of its own in the rail. *Store* and *VPN* stay under
   Hosting because resellers and customers use them.
5. **Old addresses keep working.** Every old `/settings?section=` address is
   replaced (a replace-redirect, so no extra history entry) by its new page:
   `?section=account` to `/account`, `?section=security` to `/security`,
   `?section=dns` to `/dns-infrastructure`, `?section=system-databases` to
   `/maintenance`. `/settings` for a reseller or a customer, whose Settings would
   be empty, goes to `/account` whatever section the address names (as Settings
   used to open their account section for any section it could not show them), and
   they no longer see Settings in the rail. An additional user (team member) never
   had Settings or the account section: the route guard still sends them home, and
   they keep "Change password" in the personal menu. Bookmarks, old guidance links
   and the links of an older Panel (which the browser redirects) therefore reach
   the right place.
6. **Roles do not change.** The role that could see a page or call an API before
   can still; only the place moved. No API, Agent, updater, schema, polling or
   component behaviour changed. Nothing hosted depends on where a page is (D-022).

Implementation decisions taken while building this (stated so they are not
mistaken for owner decisions):

- **Settings has four sections.** The brief allowed a fifth, administrator security
  rules, only if all-administrator policy settings existed. None exist (Settings →
  Account security held only the signed-in person's own two-factor panel), so none
  was invented.
- **The password change moved into My account**, opening the same dialog. The menu
  no longer repeats it for roles that have My account; additional users keep it in
  the menu. The dialog is fetched when it is opened, not on every page load; its
  words stay in the shell catalogue (`profile.*`), so it never shows raw keys.
- **Icons** come from the lucide set: DNS and peer servers a network, Security a
  shield with a check, Maintenance a wrench, My account a person with a check
  (UserCheck, already in the boot bundle).
- **The firewall box still shows on Components when it needs attention** (off,
  unreadable, no engine, an SSH note, persistence), because that is where the owner
  is when it matters; only the healthy state is the one calm line, whose link
  opens `/security#firewall` and says so ("Manage on Security"; it said
  "Settings" before, which now names a place that holds no firewall setting).
  Browser batch 23 found that label, and a running Fail2ban drawn as "installed
  but not running" because the stored record says systemd's "active (running)";
  both were corrected before this was recorded, and an optional Fail2ban that is
  not installed is drawn calm, not amber.
- **The Security page reads Fail2ban from the stored record only**; managing it
  stays on its component page. It reads host-mutation readiness every 5 seconds
  while open, as Components does, and shows the same "changes are held" line ("Server changes are temporarily
  unavailable.") when the server is busy (D-024; D-033).
- **Every in-product link points to the new place directly:** the Dashboard start
  guide and account card, Domains' "DNS needed", the Add domain dialog, Components'
  DNS buttons and firewall line, the server setup's next step ("Open DNS and peer
  servers"), the setup recovery links and the start guide. Guidance texts that
  named "Settings > DNS infrastructure", "Settings > Server security" or "in
  Settings" for the DNS pair now say "Server → DNS and peer servers" or "Server →
  Security". On the server side, every guidance action that pointed at
  `/settings?section=dns` (DNS engine workflow, DNSSEC, DNS-only children, import,
  remote DNS authority, DNS setup) now points at `/dns-infrastructure`; the panel
  certificate's missing contact email carries no action (see the review corrections
  below; from the v0.1.0-alpha.99 candidate it points at `/account#email`, see the
  amendment at the end).
- **The setup gate keeps the four addresses reachable** while setup is required
  (`/account`, `/security`, `/dns-infrastructure`, `/maintenance`), as `/settings`
  was, and the offline recovery shell's route list includes them.
- **The personal menu is a disclosure:** `aria-expanded`, Escape closes it and
  returns focus to its button.

What this does not authorise: no new feature, no change of who may see or do what,
no policy setting invented for the sake of filling a page, and no claim about
installed servers before the owner sees them there. Installed panels are still
updated only by their owners from the panel's own update screen.

Relation to the rest. D-019 (empty management pages are forbidden): a Settings
with nothing for a reseller or a customer is gone. D-022 (the owner's
infrastructure does not depend on the panel): only the place of a screen moved;
nothing the server runs depends on it. D-024 (every operation explains the current
state and next action): the Security page's Fail2ban states and its "changes are
held" line follow it, and the guidance texts and action links name the new place.
D-033 (a screen that makes the owner wait says so): the Security page's readiness
read is the visible, bounded one Components already has. D-035: CelikPanel updates
stays in Settings, where the update card and its dot in the navigation are.

**Review corrections (2026-10-22, before any publication).** An independent review
of the candidate asked for these; they are in source:

- **The boot path.** The coded refusals that only screens show (126 per language:
  DNS, mail, domains, sites, components, repositories, quotas, the firewall) moved
  from the shell catalogue into a screen part "errors", loaded with the other parts
  before any screen renders. The codes the shell can show before then (sign-in and
  access, the licence, the update tracker, the operation overlay, request identity)
  stay in the shell. A refusal whose words have not arrived shows the server's own
  sentence or the generic error, never its key. The critical boot path went from
  360.75 to 329.16 of 361 KiB; the new part has its own ceiling with at least 25%
  headroom. The password dialog's words stay in the shell (`profile.*`), so the
  dialog the menu opens for an additional user never shows raw keys.
- **The firewall box has its own module** (`FirewallPanel.tsx`): the Security page no
  longer loads the Components page to draw it. The remote-state ratchet records the
  move; its totals did not change.
- **One running rule** (`lib/serviceStatus.ts`) for the Dashboard, Components, a
  component's page and Security: "running", or a status that says "(running)".
  "active (exited)" is a finished one-shot unit, not running; before, the Dashboard
  and a copy's row counted every "active ..." as running. A known component list
  without a Fail2ban record says "not installed".
- **Old place names in the remaining texts** now name the new place: a domain's
  nameserver step, a managed DNS record, the start guide's DNS step, the setup
  migration blocker, "Connect to the DNS server", "Panel address and HTTPS" in the
  setup recovery link and renewal blocker, and two setup messages of the Panel.
- **The certificate's contact email.** The refusal pointed at Settings → Account
  security, and in the first draft of this release at My account; neither can
  change it. No screen edits the administrator's own email (the administrator is
  managed only when created on the server), so the refusal has no action now and
  says there is no screen for it yet. **Open item** (open in alpha.98): a way to
  change one's own email from My account. *Now built in source for the
  v0.1.0-alpha.99 candidate* (amendment below); it was open when alpha.98 was
  published.
- **"Open sessions"**, named in the mockup's description of My account, is not
  built: the product has no session list (the roadmap keeps "Active sessions" as a
  later item). As with the administrator rules, nothing was invented.
- The personal menu closes when focus leaves it and names its panel only while it
  is open; Maintenance keeps one subtitle (its card's); the settings catalogue
  part's block markers are fixed; two browser-inspection scripts use addresses that
  still exist.

Not done in alpha.98: nothing was measured on an installed server when it was
written (on 2026-10-22, after the owner updated them, the owner's screens of Boston
and Frankfurt showed the new menu); no screen changed the administrator's own email
(open item above, open in alpha.98 and built in source for the v0.1.0-alpha.99
candidate by the amendment below); open sessions are not built.

### Amendment (2026-10-22, clock date): changing one's own email is built in source for the v0.1.0-alpha.99 candidate

*Owner approval of 2026-10-22 ("ok") of the open item alpha.98 left; in source for the v0.1.0-alpha.99 candidate; nothing measured on an installed server*

Why. The panel certificate gives the signed-in administrator's email address to the
certificate authority as its contact. Until alpha.99 that address was set only when
the administrator was created on the server, and no screen changed it, so an
administrator without a usable address could only read, since alpha.98, that there
was no screen for it yet. alpha.98 recorded "a way to change one's own email from
My account" as an open item. On 2026-10-22, after the alpha.98 publication, the
owner approved building it ("ok").

The rules adopted:

1. **Only one's own address, by every role that has a session.** The signed-in
   person changes their own email address, nobody else's. The route is `PUT
   /api/v1/auth/email`, beside `POST /api/v1/auth/password`, and it is open to
   exactly the roles that may change their own password: administrator, reseller,
   customer and additional user (team member). It is neither administrator-only
   nor in the list of routes refused to additional users.
2. **The current password is asked again.** The request carries the new address
   and the current password; a body with any other field, or with more than one
   JSON object, is refused; the keys must be spelled exactly so. Every attempt
   counts against one re-authentication limit shared with the password change
   (`reauth`, per account and client address). A wrong or missing password is `403
   account_email_wrong_password`; too many attempts are `429
   account_email_too_many_attempts`.
3. **One identity per action; a replay never changes twice (D-029).** The
   request-identity guard now protects this route; it is the first `PUT` it
   guards (it guarded `POST` routes only). The request carries
   `X-CelikPanel-Request-Id` (32 lowercase hexadecimal characters). The same
   identity is answered from the first arrival's stored answer (with
   `X-CelikPanel-Request-Replayed: 1`) and never changes the address a second
   time; the same identity with another address is `409 REQUEST_ID_REUSED`; a
   request without one is `428 REQUEST_ID_REQUIRED`. The route's time limit is
   30 seconds. The digest the guard stores is of the new address alone,
   re-encoded (a digest hook per route), and the stored answer carries no address,
   so the `request_identities` table holds neither the password nor the address. The handler refuses to run if it is reached without the guard.
4. **One validator.** An address is accepted only by
   `mutationpayload.CanonicalContactEmail`, which is the panel certificate's
   existing contact check, exported and reused: surrounding spaces removed;
   printable ASCII only; exactly one `@`; a local part of at most 64 bytes and a
   whole of at most 254; a domain that is a fully qualified DNS name, stored in
   lower case; no display name. An address accepted here is therefore always one
   the certificate request accepts. Anything else is `400 account_email_invalid`;
   an unreadable request is `400 account_email_request_invalid`.
5. **One account per address.** An address another account uses is `409
   account_email_taken`, compared without regard to letter case. The `UNIQUE`
   constraint on `users.email`, in the schema since `001_full_schema.sql`, stays
   the last word. No schema change, no new index. Whether the address is already
   the person's own (`409 account_email_unchanged`) or another account's is told
   only after the password has been proven, so the route does not reveal who
   uses an address.
6. **A change made elsewhere is reported, never overwritten.** The write is a
   compare-and-set on the address and password hash that were verified. If either
   changed in between, nothing is written and the answer is `409
   account_email_changed_elsewhere`.
7. **Sessions stay.** Signing in uses the user name; the address is not a
   credential, so open sessions are not ended.
8. **The audit trail names the account, not the address.** One entry
   `account.email.changed` on the user, without the old or the new address (the
   trail names accounts, never addresses). The Dashboard's "Recent activity" says
   "changed their own email address" ("kendi e-posta adresini değiştirdi").
9. **No automatic certificate action.** Changing an address requests, renews or
   retries nothing about any certificate. The panel certificate request reads the
   signed-in administrator's address from the database when it is made (no
   cache). Its refusal `panel_certificate_contact_email_invalid` now carries the
   action `/account#email` and says to set the email on My account (top-right
   menu) and then request the certificate again. The server setup plan keeps the
   contact address it was reviewed with as part of the plan's identity: after an
   email change, starting an already-reviewed plan is refused as "requirements
   changed, review the current plan", and the new review picks up the new
   address; a setup that is already running keeps the address of the plan it
   started with.

Implementation decisions taken while building this (stated so they are not
mistaken for owner decisions):

- **The licence gate is unchanged.** The email change is *not* added to the routes
  a licence-locked panel still accepts (the password change is one of them). While
  the panel is licence-locked, the email change is refused like the other routes.
  What a licence-locked panel accepts is licence policy, which this release has no
  authority to change.
- **Where it is.** My account gets a third card, "My email" ("E-posta adresim",
  anchor `id="email"`, so `/account#email` scrolls to it), between Password and
  Two-step sign-in. It shows the current address read from `/api/v1/auth/me`
  ("checking" while it reads; "could not be read" with Retry when the read fails).
  "Change email" opens a small dialog with the new address and the current password.
  Additional users, who have no My account page, get "Change email" beside "Change
  password" in the personal menu, opening the same dialog.
- **The wait is visible and bounded (D-033).** While saving, the button shows a
  spinner, the fields and buttons are locked, and a line says the change is being
  saved and nothing else is needed. After 20 seconds the dialog says it is not
  known whether the change was saved, that this is not a failure, and the card
  reads the address again.
- **A lost answer is asked again once.** One identity per click; when the
  connection failed or a gateway answered, the dialog asks once more with the same
  identity. A refusal the Panel itself sent is not a lost answer.
- **Refusals in the D-024 order.** Each code above is shown in the dialog as what
  happened, that nothing was changed, and what to do next. Success shows "Your
  email address was changed." and the card shows the new address.
- **The setup plan's contact blocker and the panel certificate refusal** say "Set
  your email on My account (top-right menu)" and show an "Open My account" button
  to `/account#email`.
- **No message is sent to the old or the new address.** The panel sends no mail to
  confirm the new address; the person proves who they are with their password.

What this does not authorise: changing another account's address from this route;
signing in with an email address; any certificate request, renewal or retry; any
licence-policy, schema, Agent or updater change; and any claim about installed
servers before the owner sees it there. Installed panels are still updated only by
their owners from the panel's own update screen.

Relation to the rest. D-024: every refusal says what happened, who acts and what
to do; an unknown result is not called a failure. D-029: the first `PUT` under the
request-identity guard, with a digest of the new address alone. D-033: the
dialog's wait is visible and bounded. D-022: the change writes only the panel's
own user record; no hosted service is reconfigured, and the panel certificate
reads the address only when someone requests a certificate.

**Security review corrections (2026-10-22, before any publication).** An
independent security review of the candidate asked for these; they are in source:

- **Both contact gates use the one validator.** The panel certificate request and
  the setup plan's contact blocker checked the administrator's address with Go's
  `mail.ParseAddress`, which accepts `admin@localhost`, `root@myhost` or a
  non-ASCII address that the certificate request's own check refuses. Such an
  address (possible, because `--create-admin` does not check the address it is
  given) passed the gate and failed later without the My account guidance. Both
  gates now use `CanonicalContactEmail`: every address the certificate would
  refuse gets the coded refusal with `/account#email`, and the setup blocker.
- **The stored digest holds the new address alone.** Go's JSON decoding matches
  keys without regard to letter case (and folds `ſ` to `s`), so a body with
  `"Current_Password"` reached the password field while the digest removed only the
  exact key `current_password`. The body's keys must now be exactly `email` and
  `current_password`; any other key (`Current_Password`, `user_id`, `id`, …) is
  `400 account_email_request_invalid`. The digest is the new address alone,
  re-encoded; an unreadable body digests to a constant.
- **The success answer carries no address** (the guard keeps answers for 24
  hours); the page reads the address again.
- **One re-authentication limit.** The email change and the password change share
  one limiter key (`reauth`) per user and client address, so a stolen session gets
  one budget of guesses across both (10 per 5 minutes), not one per route.
- **After an unknown result, the next Save of the same address carries the same
  identity** until a definite answer arrives (not after the Panel's `REQUEST_OUTCOME_UNKNOWN`, which is final for that identity: the next Save is then a new action); another address is
  a new action. A key given twice in the body keeps its last value, in the handler
  and the digest alike.
- **The refusal for an unusable address** says that a domain with letters outside
  English goes in its ASCII form (`xn--…`).
- Tests added: both gates with `admin@localhost`, `root@myhost` and a non-ASCII
  address; bodies with `Current_Password`, `current_paſsword`, `user_id` and `id`;
  a wrong password told before "taken" and "already yours"; an administrator
  impersonating a customer refused without the customer's password; one identity
  with another password answered from the stored answer; the limit shared by both
  routes; the same identity after an unknown result (web).

Known limits, recorded: two simultaneous changes to addresses that differ only in
letter case can both pass the case-insensitive check, because the schema's `UNIQUE`
constraint compares exactly; no case-insensitive index is added in this release.
The certificate authority may still refuse an address at a domain that is not
public (`.test`, `.local`, `.internal`, `example.com`): the panel checks the form,
the authority judges the domain. `--create-admin` still does not check the address
it is given; the panel's gates now catch it.

Not done: nothing is measured on an installed server; the new address is not
confirmed by a message; open sessions are still not built.

### Amendment (2026-10-22, clock date): Server setup moves under Server; the removal dialog says what is affected; the broad Components redesign is withdrawn

*Owner decisions of 2026-10-22 ("1 evet, 2 b, 3 evet"); in source for the v0.1.0-alpha.100 candidate; nothing measured on an installed server*

Why. After alpha.99 was published the owner looked at a proposed redesign of the
Components page (a mockup with a "⋯" menu on every row, a single action column and
Server setup as one line at the head of the catalogue) and asked why it would be
better. The honest answer was that most of it would not be: the page already
remembers the view the owner chose (installed or catalogue) and folds the
catalogue when switching to it, so the broad redesign was **withdrawn**. Three
things from that review were kept, and the owner approved exactly those three: the
removal dialog of the mockup, which names what a removal affects on this server
(1, "evet"); the first visit opening the installed view, which D-010 already
promised (2, option b); and Server setup leaving Settings (3, "evet").

The rules adopted:

1. **Server setup is an operation and lives under Server.** It reverses the
   second thought of rule 4 above ("Server setup stays in Settings"). The owner's
   reading: choosing and extending what the server does is work done on the
   server, like installing components, not a setting of how the panel behaves. It
   is its own item in the Server group, **directly under Components**, labelled
   "Server setup" / "Sunucu kurulumu", at `/server-setup`. It shows what Settings →
   Server setup showed: the setup's state, the server's purpose, the "Extend this
   server's setup" button and the link to the setup wizard (`/setup`, which is
   unchanged). The Dashboard's "Server purpose" card links to it.
   `/settings?section=setup` is replaced (no extra history entry) by
   `/server-setup`, as the alpha.98 moves were; every in-product link to the old
   section, and the Panel's guidance action for a record managed by server setup,
   point to the new page. **Settings keeps three sections:** Panel address and
   HTTPS, License, CelikPanel updates. **Roles do not change:** administrators
   only, as before.
2. **The first visit opens the installed view (D-010).** With nothing stored the
   Components page opened the full catalogue. Now only a remembered "catalogue"
   choice opens the catalogue; a missing, unknown or unreadable choice opens the
   installed view, and a stored choice is still honoured. Nothing else on the
   page changes: the rows, their buttons (restart, stop, Manage and remove stay
   visible; no "⋯" menu), the bundle strips, the badges and the folding are as
   they were.
3. **The removal dialog says what is affected, by name, and what is kept.** It is
   the only part of the mockup that was approved. Rules for it:
   - **Truth first.** Every sentence about what is removed or kept follows the
     uninstall path in the code, not the mockup (the mockup's "configuration
     files stay in place" was wrong: the purge removes them). The Panel answers
     from the same small conditions its uninstall uses, so the dialog cannot
     promise what the removal does not do.
   - **From what the Panel already holds.** `GET /api/v1/service/removal-impact`
     (administrators only, read-only: no new Agent call and no mutation; the host
     profile may come from cached Agent facts, and for the firewall engine the
     firewall's state is read through the existing read, bounded) reads the
     catalogue, the stored component record, the Panel's database and the panel
     certificate file. It names: what the Panel hosts on the component (sites for
     the web server; PHP or Node.js sites for a runtime; databases for an engine;
     mail addresses and forwardings for Postfix and Dovecot; mail domains for a
     spam filter; mailboxes for Roundcube; for certbot the certificates the Panel
     renews with it — the panel's unless the owner serves their own, the mail
     host certificates server setup recorded as issued, and every Let's Encrypt
     site certificate with automatic renewal on — whose renewal stops; for the
     firewall engine the panel firewall's state (on with N open ports, off, or
     not known) and that CelikPanel can no longer apply, change or restore it,
     while rules already loaded may stay until the server restarts; for WireGuard
     the VPN peers the Panel keeps active, which can no longer connect; for
     vsftpd the FTP accounts it records; for Redis, Valkey and Memcached only
     that CelikPanel does not record which sites use them), that server setup
     requires certbot and the
     firewall engine on every server it prepares, the installed components that
     need it, the ready bundles it leaves incomplete and the firewall ports it
     asked for; only with none of these, "CelikPanel records nothing else on this server that depends on X". Hosted names are shown up to five, then "+N more".
   - **Read once, visibly, and never in the way.** The dialog reads when it opens,
     shows that it reads, and after 10 seconds, on a refusal or on an answer it
     cannot read, says that the effects could not be read, that nothing was
     changed, that removal is still allowed and where to look first (Retry reads
     again). A failed read never holds the removal, and the read never starts a
     change.
   - **Existing safeguards stay.** The Panel still refuses to remove a component
     while sites, databases or mail addresses it knows of depend on it, and the
     dialog says so beside those names; conflict and requirement refusals, the DNS
     engines' own workflow (BIND and PowerDNS are not in this dialog) and the
     operation guidance after Remove are unchanged. The Remove button stays the
     outlined danger button.

What the uninstall path does, as the dialog says it (from the code of this
candidate):

| Component class | Removed | Kept |
| --- | --- | --- |
| A package component (services and tools) | Its units, when the catalogue names any, are stopped and disabled (`systemctl disable --now`); a tool without units (certbot, nftables, phpMyAdmin, phpPgAdmin) has nothing to stop. Then its catalogue packages are removed. **apt** (`apt-get purge -y --auto-remove`): the packages, their configuration files, and any automatically installed package that nothing needs any more — system-wide, not only those installed for this component. **pacman** (`pacman -Rns --noconfirm`): the packages, their configuration files and their dependencies that nothing else needs. Ports only it asked for close when the firewall is on (the firewall is set again from what stays installed). | CelikPanel deletes nothing else itself (site files, mailboxes, database files). A package's own removal script, which runs without questions, may delete data that package created; which data is the distribution package's decision, not CelikPanel's, and is not claimed. |
| PHP-FPM and PostgreSQL on apt | As above, plus every installed versioned package matching the catalogue's vendor pattern (`php8.3-fpm`, `postgresql-17`, …) and its companions. On pacman only the catalogue packages. | As above. For a database engine the dialog says, as its own warning line under what is removed, that the database files may be deleted by the package's removal script and to back them up first. |
| A spam filter (Rspamd, SpamAssassin) | As a package component, and Postfix's filter chain is composed again without it. | As above; mail stays, it is no longer checked for spam. |
| phpMyAdmin, phpPgAdmin | As a package component, and the database tools' server is set again without it. | As above. |
| certbot | As a package component (no units). The certificates the Panel renews with it (the panel's unless the owner serves their own, the recorded mail host certificates, the sites' with automatic renewal) stop being renewed. | As above. |
| The firewall engine (nftables) | As a package component (no units). CelikPanel can no longer apply, change or restore the panel firewall; rules already loaded may stay until the server restarts. | As above. |
| A component without catalogue packages for this package manager (Redis, SpamAssassin, phpPgAdmin on pacman) | Nothing: the Agent refuses ("cannot be removed automatically on this system yet"), and the dialog says so instead of a purge. | Everything. |
| Roundcube | Not a package: its application tree under `/var/lib/celikpanel-webmail` (its settings and address-book database included) and the web server entry that served `/webmail/`. | Mailboxes and Maildir data, other sites, and the Nginx and PHP-FPM packages. |
| A refused removal (sites, databases or mail addresses the Panel knows of) | Nothing: the Panel refuses with the names. | Everything. |

Implementation decisions taken while building this (stated so they are not
mistaken for owner decisions):

- **Roundcube's leftovers offer stays in sight.** That offer sits on a
  not-installed Roundcube row. With the installed view as the first view it
  would have been hidden behind the switch, so the installed view also shows the
  Roundcube row while the Panel's record of an unfinished install or removal makes
  the offer.
- **The blocking hosted kinds are the existing guard's own answer**
  (`serviceDependents`); mail domains for a spam filter and mailboxes for Roundcube
  are counted only for the dialog and never block. No guard was added or relaxed.
- **The Remove button is not disabled by a read that says the removal will be
  refused:** the Panel is the authority, the facts can change between the read and
  the press, and its refusal is shown in the dialog as before.
- **The package manager's command is named** under the removed sentence (for apt
  and pacman only), so an owner can recognise what runs.

**Review corrections (2026-10-22, before any publication).** An independent review of
the candidate found the removal behaviour unchanged and asked for these; they are in
source:

- "Nothing else on this server depends on X" was false for certbot and the firewall
  engine, which server setup requires and through which the Panel renews every
  certificate and enforces its firewall; the dialog now names those certificates
  and the firewall's state, and says that server setup requires both. For Redis,
  Valkey and Memcached it says only that CelikPanel does not record which sites
  use them.
- apt's `--auto-remove` is system-wide; the dialog says so per package family.
- The database warning is its own line under what is removed, not "what stays".
- A tool without units is not said to be stopped.
- A package family without catalogue packages is said to be refused, as the Agent
  refuses it, with no purge and no command.
- Roundcube's kept sentence names the Nginx and PHP-FPM packages (its `/webmail/`
  entry is removed), and a failed read for Roundcube shows what its removal
  deletes, not the package purge.
- The Agent package's own tests (in a clean mount namespace) are run
  and recorded, since the Agent's uninstall and update tests changed.

**Second review round (2026-10-22, before any publication).** A re-check asked for
these; they are in source: a firewall answer that carries its own error or error
code, or an engine that cannot be read, is "not known", never a state; the firewall
engine's sentence says what is true of a ruleset loaded with `nft -f` (CelikPanel
can no longer apply, change or restore the panel firewall; rules already loaded may
stay until the server restarts); WireGuard names the VPN peers the Panel keeps
active, which can no longer connect, and vsftpd the FTP accounts it records;
certbot's list counts only the site certificates the renewal job renews
(`letsencrypt`, `auto_renew = 1`, `status = 'active'`), leaves out the panel
certificate when the owner serves their own (`CELIKPANEL_TLS_CERT`/`KEY` or an
unmanaged TLS directory), and names a mail host certificate only when server setup
recorded its certificate step as succeeded; the firewall read never waits for a
firewall change (it answers "not known" at once while one holds the lock); and the
empty case is narrowed to what CelikPanel records: "CelikPanel records nothing else
on this server that depends on X".

What this does not authorise: no other change to the Components page (the rows,
buttons, strips, badges and folding stay as they are), no "⋯" menu, no new Agent
call, no change of who may see or do what, no claim about installed servers before
the owner sees them there. Installed panels are still updated only by their owners
from the panel's own update screen.

Relation to the rest. D-010 (installed-first) is now what a first visit does.
D-024: the dialog says what will happen and who acts, and keeps a verified refusal,
an unmet prerequisite and an unknown read apart. D-033: the read is visible and
bounded. D-034: a ready bundle a removal leaves incomplete is named. D-022: the
removal sentences say what the package manager and CelikPanel do and nothing the
owner's own configuration does.

Not done: nothing is measured on an installed server; what a distribution
package's own removal script deletes is not read or claimed.

### Amendment (2026-10-23, clock date): a removal never removes anything it did not name; each PHP tool runs on a PHP version the owner chooses

*Owner decisions of 2026-10-23 after the Frankfurt incident ("Tüm düzeltmeleri 104'te yap. 105'e bir şey bırakma."); in source for the v0.1.0-alpha.104 candidate; nothing measured on an installed server*

What happened. On 2026-10-23 Frankfurt (Debian 13, alpha.103, PHP-FPM 8.6, 8.5
and 8.4 installed; 8.4 is Debian 13's own PHP) showed phpMyAdmin, phpPgAdmin,
Roundcube and the Webmail bundle as installed. The owner removed PHP-FPM 8.4 from
the versions list. The dialog said only: "Removes this version and its companion
packages from the server. If any site still runs on it, the panel refuses and lists
them." Two minutes later phpMyAdmin was "Not installed" and webmail was "not
verified — Roundcube is installed, but its Unix-socket runtime is not ready".
Nothing else had been done. The server's own apt history showed why: the Agent ran
`apt-get purge -y --auto-remove` on PHP 8.4's packages, and apt, without asking,
also purged phpmyadmin, the distribution's php-fpm, php-mysql, php-mbstring,
php-pgsql and php-xml packages, php8.4-readline, dbconfig-common, dbconfig-mysql and
about 35 libraries — everything that depended on what was purged, and what only
those had needed. Roundcube, phpMyAdmin and phpPgAdmin had all been served from
`php8.4-fpm.sock` (the configuration CelikPanel writes for them names one PHP-FPM
socket); with 8.4 gone, webmail and phpPgAdmin stopped answering although
phpPgAdmin still read "Installed". The removal had taken another component and
broken two more without a word, against rule 3 of the alpha.100 amendment above
("truth first; affected, by name") and against D-022.

The rules adopted:

1. **A removal never removes anything it did not name; the package manager's own
   simulation decides, and anything outside the expected set refuses the removal.**
   Before any package removal (every component, every version, apt and pacman; the
   DNF preview stays unreachable), the Agent asks the package manager what the
   removal would do, without changing anything. The expected set is: the packages
   the removal names; the packages of the same runtime version, which cannot work
   without it ("php8.4-…" beside php8.4-common, "postgresql-17-…" beside
   postgresql-17); and the automatically installed packages that only this removal
   leaves unused. Anything else the package manager would remove — a package of
   another catalogue component (phpMyAdmin), the removed component's own
   distribution package (php-fpm, which means this version is the system's
   default), any other package that depends on what is removed (php-mysql), or
   anything it would install — refuses the removal with the names, and nothing
   changes: no service is stopped. Packages that were already unused before the
   removal (an old kernel) are left alone. The real removal names the exact list
   that was simulated, runs with the same arguments as the last simulation, which is
   repeated right before it, and runs under the same package lock; when the answer
   changed in between (another package operation ran), it is refused.
2. **Each PHP tool runs on one PHP version, and the owner chooses it.** Webmail
   (Roundcube), phpMyAdmin and phpPgAdmin are each bound to an installed PHP-FPM
   version. The binding is what the tool's generated nginx configuration names (an
   owner's own edit of that line is respected), remembered by the Agent so that a
   tool removed and installed again returns to it. A reconfiguration keeps a tool
   on its version while that version is installed and makes sure the tool's PHP
   extensions exist for it; it never moves a tool to the newest version again (the
   old choice was the alphabetically last socket, which also put 8.9 after 8.10).
   A tool with nothing bound yet gets the distribution's default PHP (the version
   its installed php-* packages depend on, then the system's php-fpm and php
   alternatives), else the newest version that has its extensions. The owner moves
   a tool in **the tool's own Manage window** ("PHP version"), like a site's PHP
   version in its settings; only installed versions are offered. A move installs
   the tool's extensions for that version when they are missing, asks that PHP for
   them, writes the tool's nginx configuration, checks it, reloads nginx and then
   requires the tool to answer as itself through its own socket (its real page, not
   a gateway error, a raw PHP file or its own "extension missing" page); otherwise
   the previous configuration is put back and the window says so: the reason, that
   the tool runs on its previous version again, and what to do. One change at a
   time, administrators only, visible waiting, and a repeated request is answered,
   not run twice (D-029).
3. **The PHP-FPM versions list says who uses each version**: "Used by 2 sites,
   phpPgAdmin, Roundcube", or that nothing uses it, from the Panel's site records
   and the Agent's bindings.
4. **Removing a PHP version that sites or tools use names them and is refused
   before anything changes.** Sites are moved in each site's settings (the dialog
   names them and links to Domains). For tools the dialog offers "Move them to
   [version], then remove": each tool is moved and proved there, one by one, and
   the version is removed only when every move worked (and the package manager's
   simulation still accepts the removal); at the first failed move nothing is
   removed, and the dialog says exactly which tools now run on the new version,
   which one was put back where, and which were not tried.
5. **Every removal dialog says the package manager's answer before the button:**
   the exact packages it would remove; what it would also take, by package and
   component, with the next action ("remove phpMyAdmin first, or keep PHP-FPM
   8.4"); when the version is the system's default; and when the check could not
   run (another package operation was running, or no answer in 30 seconds) that
   the removal is checked again when pressed and refused if it would take anything
   else. A removal the Panel already knows it would refuse is not offered; a read
   that failed never holds the removal.
6. **A PHP tool whose PHP version is missing is not shown as plainly installed**:
   the Components row says "Not ready" with the reason (the version is not running,
   or no longer installed) and the fix (choose a PHP version in Manage).

This replaces, for removals, the alpha.100 statement that apt's purge takes "any
automatically installed package that nothing needs any more (system-wide)"; it also
replaces that amendment's implementation note that the Remove button is never
disabled by the read: a refusal the simulation already shows makes Remove
unavailable, a failed or unknown read still never does. The other rules of the
alpha.100 amendment stand.

What this does not authorise: no automatic move of a tool to another PHP version
(only the owner's explicit choice moves one), no change to how sites pick their PHP
version, no installation of a PHP version the owner did not install, no change to
the updater, no claim about installed servers before the owner sees them there.
Installed panels are still updated only by their owners from the panel's own update
screen.

Relation to the rest. D-022: the native configuration stays the truth and an owner's
edit wins. D-024: refusals name the reason, who acts and the next action, and a
verified refusal, an unmet prerequisite and an unknown answer are kept apart. D-025:
a changed removal path in the Agent, so its evidence is recorded (RESILIENCE-CONTRACT,
alpha.104). D-029: the move route carries a request identity. D-036: Debian 13's
phpMyAdmin version `4:5.2.2-really+dfsg-1+deb13u1` now reads 5.2.2 (the alpha.101
rule required a digit after "really").

Review corrections (2026-10-23, same candidate, after an independent review; the
owner's rule: everything in alpha.104). They sharpen the rules above: (a) before
"move them, then remove" moves any tool, the package manager must already accept
the removal with nothing else to take, otherwise nothing moves; once tools moved,
the answer names them with the refusal or with "not known"; (b) a removal leaves
alone PHP extension packages of other PHP versions and packages that were already
unused, and is checked again before and after its services stop, starting them
again when the answer changed; (c) an install never removes a package; (d) a
tool's configuration changed outside CelikPanel beyond its own generated form is
not regenerated (D-022), and a remembered version that is gone is not used; (e) a
tool whose PHP extension packages are missing for its version is "Not ready"
(package presence, not proof of load); (f) another tool's PHP problem after an
install is a warning, not a failed install; (g) a failed move's reason is said in
the reader's language, an unexpected one quoted; (h) the removal route carries a
request identity (D-029).

Not done: nothing is measured on an installed server; the real-system evidence is two
disposable Debian 13 machines (RESILIENCE-CONTRACT, alpha.104); pacman's path is
covered by component tests only; the DNF path stays unreachable.

### Amendment (2026-10-24, clock date): a removal says which version, and the dialog leads with the answer

*Owner observation on Frankfurt (alpha.105) of 2026-10-24; in source for the v0.1.0-alpha.106 candidate; web only, nothing measured on an installed server*

The owner pressed the remove button on the PHP-FPM row (8.6, 8.5 and 8.4 installed)
and asked which version it would remove: the title said "Uninstall PHP-FPM?" and
only a sentence in the middle said every version goes. The Panel rightly refused
(phpPgAdmin and Roundcube run on PHP-FPM; apt would also take phppgadmin), but the
refusal sat mid-list, the dialog still said what the removal "takes", said the
same tools twice, used package-manager words and showed a Remove button that did
not look unavailable. Rules: (1) a runtime with several versions first asks
"Which version do you want to remove?", one choice per version with who uses it
and "All versions (8.6, 8.5, 8.4)" set apart below; a version continues into its
own removal, All versions into the whole one; with one version there is no
question and the title names it; every title names what goes. (2) Every removal
dialog says the answer first (D-024): can it be removed now, the causes once each
in plain words, then what the owner can do with the way to do it (remove the
named components, move the sites, keep it); the package list, what apt or pacman
does and the package manager's explanation are under a folded Details, and a
refused removal is never said to "take" anything. (3) A refused removal offers
Close; the danger button reads "Can't remove", visibly unavailable. This includes
the refusal for what a component hosts (sites, databases), which the alpha.100
amendment had left to the Panel's answer. Node.js versions are removed from the
versions list only; PostgreSQL has no per-version removal in the Panel.

---


## D-036 · A version shown is the package database's own answer; unknown stays unknown

*October 21, 2026 (clock date) · Follows the owner's alpha.94 screens of 2026-10-17 and the open item of the D-034 amendment; in source for the v0.1.0-alpha.97 candidate; nothing measured on an installed server*

The owner's alpha.94 screenshots showed a version column of dashes on the
Components page for every component with a single version (Nginx, PostgreSQL,
MariaDB, Postfix, Dovecot, Certbot, Redis…). alpha.95 removed the column and
recorded "read installed package versions for every component" as an open item
(D-034 amendment): the Panel knew versions only for the multi-version runtimes
(PHP-FPM, Node.js), the Agent's per-unit binary probe is not a package version and
is unreliable, and tools such as Certbot have no unit at all.

The rules adopted:

1. **The source is the system package database, asked read-only.** A new Agent
   read, `Agent.InstalledPackageVersionsV1`, runs during the existing component
   scan, once per scan, one query for the whole catalogue: `dpkg-query -W` with a
   fixed format (package, state, version) on Debian and Ubuntu, `pacman -Q` on Arch.
   Fixed argv, no shell, no network, a 10-second timeout and an 8 MiB output
   ceiling. Which packages count is the Agent's own compiled catalogue (the
   component's packages for this family; for a component with a versioned
   repository pattern such as PostgreSQL's `postgresql-17`, the versioned packages
   when any is installed, because the catalogue name is then a meta-package whose
   version is not the server's). The read takes no package-manager lock.
2. **Never while a package operation runs.** Before the query the Agent reads the
   process table (pacman and the apt/dpkg tools among it) and the kernel's lock
   table for the apt/dpkg lock files; it never takes a lock itself, not even for a
   moment. A pacman lock file left behind by a killed pacman, with no pacman
   process alive, does not count, or the versions would never be read again. A busy
   host, or one whose state cannot be read, answers "busy": nothing is queried, and
   the Panel keeps the previous scan's versions, marked as kept, with the time they
   were read.
3. **Unknown stays unknown.** A component with no installed catalogue package is
   not listed. Only a package the database reports as installed counts: in dpkg,
   current state "i" with a blank error flag, whatever the wanted action ("ii",
   "hi" held, "ri"/"pi" marked for removal or purge); a package flagged "reinstall
   required" ("iiR"), half-installed, unpacked or with only its configuration
   left ("rc") has no version. A version text that
   is longer than 64 characters or carries characters a package database does not
   print is dropped, never shortened, and the whole component's version is then
   unknown. A component whose packages report different versions is "several
   versions", never one of them. A failed or unsupported read leaves every version
   unknown. No guessed version, no dash, no "default".
4. **What is shown.** The full version exactly as printed, epoch and revision kept
   (`1:11.8.3-0+deb13u1`), on the component's own page with its source ("Read from
   the system package database."; for a kept reading, when it was read and that the
   package manager was busy at the last check), in the header shared by every
   component page. On the Components rows the Panel's short form, the upstream part
   (`11.8.3`: the epoch, the packaging revision after the last hyphen and a
   `+dfsg`/`~deb` style suffix removed), in mono, with the full version and its
   source in the tooltip. The desktop version column comes back only when at least
   one installed component on the page has a known package version; otherwise
   alpha.95's line under the description stays. On a phone the version is under the
   description. PHP-FPM and Node.js keep their per-copy versions and are not given
   a package version.
5. **Authorisation and storage follow the existing scan.** The Panel admits the
   method as a read (quick read timeout, no host capability), like the other scan
   reads; it calls it once per scan and a failure never fails the scan. The answer
   travels with the existing scan cache as an additive JSON field of each
   observation; a cache row written before alpha.97 has none and reads as unknown.
   No schema change (44).

What this does not authorise: no package operation of any kind, no version read
outside the scan, no network read for versions, no "latest available" or update
offer from these versions, and no claim about installed servers before the owner
sees them there. Installed panels are still updated only by their owner from the
panel's own update screen.

Relation to the rest. D-024 (unknown is not absent; say who acts and how it
resumes): a kept reading says so, and nothing is said where nothing is known.
D-032 (the panel looks by itself): the read rides the existing conditional and
manual scans and adds no timer. D-034 amendment: its open item "read installed
package versions for every component" is implemented in source by this decision;
it is not measured on an installed server.

*Corrected the same day after an independent review of the candidate:* the first
form counted only dpkg's "ii" (rule 3 now counts every installed state); an answer
over the output ceiling was reported as a generic failure and the query kept
running (now the query's process group is killed at the ceiling and the answer is
"larger than the read ceiling"); the query inherited the Agent's environment (now
`LC_ALL=C`, `LANG=C` and a fixed `PATH`, nothing else); the lock-table read was
unbounded and refused a lock without an inode (now at most 1 MiB, and such a line
is skipped); a stale pacman lock file meant busy for ever (now it needs a live
pacman process); a reading kept for more than a day had no guidance (now the page
adds: "The package manager has been busy at every check for more than a day. If no
installation or update is running on the server, the server administrator checks
whether a package operation is stuck."); and the page's own scan held the Panel's
mutation lease while the package database answered (now it reads the versions
before taking the lease; the fresh scan at the end of an operation still reads
them inside that operation's lease).

*Note of 2026-10-22 (alpha.101 candidate), after the owner's Frankfurt screen on
alpha.100:* the phpMyAdmin row read "5.2.2-really…". A Debian "really" version
belongs to a package that had to go back to an older upstream: it keeps a higher
number before "really" so the package manager still sees an upgrade, and the
version actually shipped follows "really". The short form of rule 4 removed the
epoch and the packaging revision and then cut only at "+" or "~", so
"-really5.2.x" stayed in it, and the narrow column clipped it. The short form is
now the real version after "really", when "really" follows a version separator
("+", "-", "~" or ".") and is followed by a digit, after the epoch and the
revision are removed as before (`5.2.2-really5.2.1-1` reads 5.2.1,
`2:4.1.0+really4.0.9-2` reads 4.0.9; `4:5.2.2+dfsg-1` still reads 5.2.2 and
`3:7.2` reads 7.2). The full version, in the tooltip and on the component page, is
unchanged. The short form is derived when the Panel builds its answer, so a stored
scan reads correctly at once; the Agent and what it reports are unchanged. A
single runtime version on a row now also ends in an ellipsis with its full text as
the tooltip, so no version cell is clipped silently. Nothing measured on an
installed server.

---

## D-035 · The panel looks for updates by itself and says so calmly; only an administrator starts an update

*October 17, 2026 (clock date) · Owner request while updating to v0.1.0-alpha.95; in source for the v0.1.0-alpha.96 candidate; nothing measured on an installed server*

While updating the installed servers to v0.1.0-alpha.95 the owner found two
things in the update screen. The panel learned that a newer release existed only
when someone pressed "Check for updates", so a server could stay on an old
version without anyone being told. And the update card itself was hard to read:
two amber boxes (the alpha warning and "An earlier update to this version
stopped…"), a green "A signed update is available." and a second identical row
below the Start button. In the owner's words: "belirli periodlarda güncellemeleri
kontrol etmeli ve güncelleme var diye uyarmalı. güncelleme konusunda yardımcı
olmalı." In English: it should check for updates at regular intervals and warn
that an update exists; it should help with the update.

The rules adopted:

1. **The panel itself looks, on a schedule, and only reads.** A loop in the
   Panel process (not in the browser) makes the same read-only discovery as the
   "Check for updates" button, through one shared function: the Agent's
   availability and build pair, the host's own authority for starting an update,
   the Agent's check of the signed release at celikpanel.net, the identity match
   and the validation of the target. The first check runs about 2 minutes after
   the Panel starts (plus or minus 30 seconds), then every 12 hours (plus or
   minus 30 minutes). One check is bounded at 40 seconds. It changes nothing
   on the host and writes no update record. Its readiness read is the readiness
   endpoint's: it takes the Panel's own mutation lease with `TryLock` only for
   the in-process check of an active operation and releases it before its
   advisory Agent read.
2. **A failed check backs off, it does not retry in a storm.** After a failure
   the next try is in 1 hour, then in 3 hours, then the 12-hour period again. A
   successful check resets this.
3. **Some conditions skip the check; a skip is not a failure.** The check is not
   run, and tried again in 1 hour, while the Panel admitted an update start in
   the last hour, while the Agent's advisory readiness read reports a change in
   progress or a state it cannot verify, while a server setup run is changing
   the server (a run waiting for a DNS record does not hold it), and when the
   Agent does not answer. A busy package manager does not skip it, because the
   release read does not touch packages. A skip is kept in memory only: it is
   never written and never replaces a known result; the card says it beside
   that result. The check never runs while the Panel shuts down; an interrupted
   check keeps nothing. Turned on again, the schedule continues 12 hours after
   the last completed check, not two minutes later.
4. **The owner can switch it off.** Settings → CelikPanel updates has "Check for
   updates automatically", on by default, with the text "Once every 12 hours the
   panel asks celikpanel.net whether a newer signed release exists. Nothing is
   installed by itself." Off means no network read by the schedule at all; the
   manual check still works.
5. **The result is stored and cleared by rule; never during an update.** The
   latest completed result (outcome, time, whether it was automatic, a reason
   code for a failure, and the release found with the time it was found) is kept
   in the Panel's settings table; no schema change. A failed check keeps the
   release found before it, so a passing outage does not hide an update that is
   still waiting. **The scheduled check never writes while an update is
   admitted or running**, and neither does the button: right before a write the
   Panel reads the Agent's readiness with no lock held, then takes its mutation
   lease with `TryLock` only to read again the facts it holds itself (no update
   admitted, no Panel operation active) and to write the setting; otherwise the
   result is kept in memory, shown, and written on the next idle pass. (A write to the
   Panel's database during the updater's pinned read-only preflight makes that
   preflight stop.) A rebuild with the same version and another commit is what
   the Agent's signed answer says it is. At start, before management opens, a
   record made by another build, or naming a release this build already is or
   is older than this build, is cleared; after an update the notice disappears.
6. **Where the owner sees it, and where not.** Administrators only: a small link
   under the version line in the sidebar ("Update available · v0.1.0-alpha.96");
   one quiet row at the top of the Dashboard content, not inside "Needs
   attention", because an update is not a problem, with "Review and update" and
   "Remind me later" (hidden for 24 hours in this browser for that version);
   a small dot and the same words in the Settings navigation. The update card
   opens already knowing the stored result. A failed or unknown automatic check
   shows nothing outside the update card.
7. **Never an alarm.** An available update has no signal colour: no amber, no
   red, no badge colour. A failed check is calm, says what is and is not known,
   who acts (nobody, or the owner may check now), when the next check runs and
   that the panel and the hosted services work as before.
8. **An update never starts by itself.** Only an administrator starts an
   update, from the panel's own update screen, with the one filled button
   "Update to <version>". Start re-runs discovery and requires the exact same
   target. The card tells the owner what happens before they press (one restart
   of about N seconds, hosted websites, mail, DNS and databases keep running, a
   current backup is recommended for an alpha release, nothing starts by
   itself).

Consequences. A new read, `GET /api/v1/panel/update/discovery` (administrators
only; no Agent call and no network read), returns the stored result, the switch,
the wait to the next scheduled check and ages measured on the server's clock; the
switch is saved with `PUT` on the same path. The first plan named
`/api/v1/panel/update/status` for this read, but that path already answers one
update request's status by its request id, so a separate path was used. The
existing `/update/check`, `/update/start` and `/update/status` keep their shape;
the check now also records its result. No Agent change, no schema change (44),
no migration. The updater's mutation path is unchanged. The browser reads the
stored result when its copy is older than 5 minutes, again every 30 minutes and
when the tab is shown after that long, only while visible. The wording, the
states and how a failed check resumes are in
[OPERATION-GUIDANCE](OPERATION-GUIDANCE.md), "Update discovery and the update
screen".

What this does not authorise:

- No automatic update. The panel finds and says; it never installs, and no
  schedule, poll or notice starts an update.
- No polling that starts a mutation. The scheduled check and every browser
  re-read are reads; a read never starts a second change.
- No alarm colour for an available update, and no badge colour on its link.
- No notice for a failed check outside the update card. A failed or unknown
  check is not shown on the Dashboard, in the sidebar or in the Settings
  navigation.
- No claim measured on an installed server. The scheduled check has not run
  against a real Agent or the real release server; Go tests fake the Agent and
  the browser batch uses a loopback mock.
- No P0 item is closed or advanced.
- No change to who updates installed panels: only their owner, from the panel's
  own update screen.

Relation to the rest. D-022 (the panel works without the portal; nothing
depends on the check) is why a failed check is calm and never blocks anything.
D-024 requires the reason, who acts, the next action and how work resumes, and a
distinction between a verified failure, an unmet prerequisite and an unknown
result: the status line keeps a failure (no verified answer), an unknown result
(a timeout) and a skip (an unmet condition) apart. D-032 said that the panel
looks by itself and that no background timer runs when nobody is looking, which
it applied to the component scan; D-035 is the owner's explicit, narrow exception
for update discovery: one read-only release read every 12 hours on the server,
bounded, switchable, never a mutation. D-032's clock rule is kept: the browser
never compares clocks, the server states the ages. D-033: the card's waiting
states are visible (a checking line with motion while the button's check runs)
or say that nothing needs to be done.

*Corrected the same day after an independent review of the candidate:* the
first form of rule 5 wrote a skip and could write a result while an update was
being admitted; a setup run waiting for a DNS record held the check; the
admission window was 6 minutes. The rules above are the corrected ones.

### Amendment (2026-10-23, clock date): opening the update screen checks again; a stopped update keeps the offer and says why

*Owner observations of 2026-10-23 on Frankfurt and Boston (both on alpha.100); in
source for the v0.1.0-alpha.103 candidate; nothing measured on an installed server*

Why. Frankfurt's sidebar said "Update available · v0.1.0-alpha.101"; the update
screen it opened offered "Update to v0.1.0-alpha.101" although alpha.102 had
been on celikpanel.net since about 10:02Z, and only "Check for updates" showed
alpha.102. In the owner's words: "güncellemede her zaman en son versiyonu
göstermedi … sol alt kısımda 101 nolu güncellemeyi gösterdiğinde ve onu
tıkladığımda güncelleme ekranında en son güncelleme görünmesi gerekmez miydi"
(the update screen did not always show the newest version; when the bottom left
showed update 101 and he clicked it, should the update screen not have shown the
newest one?). He is right: the card showed the stored result of the 12-hour
schedule, and opening the screen did not look again. Start would have refused
the changed target (PANEL_UPDATE_TARGET_CHANGED), so nothing unsafe could happen,
but the owner would have met an error instead of the newest version. On Boston
the update to alpha.102 stopped unchanged because the package manager was busy;
while that notice was open, the update card showed only the installed version,
"Technical details" and the switch, while the sidebar and the Settings item said
"Güncelleme var · v0.1.0-alpha.102", and the notice itself promised that the
card would say when the package manager was free. The cause: the card hid its
status line, the offer, the earlier attempt and its readiness read whenever the
browser's update lock was held, and a failed outcome waiting to be acknowledged
holds that lock.

The rules added:

1. **Opening the update screen checks again when the known result is older than
   ten minutes, only with automatic checks on.** One read,
   `GET /api/v1/panel/update/discovery/refresh` (administrators only), made once
   per opening of the card after the stored result was read. The Panel decides
   again: it runs the same discovery as the button and the schedule, under the
   schedule's skip rules (no check while it admitted an update start in the last
   hour, while the server reports a change in progress, while setup is changing
   the server, or when the Agent does not answer) and its write rules, bounded at
   50 seconds for the whole request (the check itself at 40); the check and its
   save run on even when the browser leaves, so a completed read is kept. Ten
   minutes, so that a person who opens the screen several times in one sitting
   does not ask celikpanel.net each time (screen openings make at most one
   completed release read per ten minutes, whoever opens them; a check that is
   skipped or does not finish within its bound keeps nothing, so the next
   opening may try again), while the screen no longer offers a 12-hour-old
   result when a newer release is out and the check can run.
2. **One release check at a time.** The schedule, the button and the opening
   wait for each other through one gate. An opening that waited for a check that
   completed within the last ten minutes uses that result instead of reading
   again; the schedule, after waiting, does not read again when a check completed
   within the last ten minutes, and skips when a start was admitted meanwhile.
   The button always makes its own read, after any check it waited for; it is
   bounded at 40 seconds like the schedule's.
3. **Waiting is visible and keeps what is known.** "Checking celikpanel.net for
   the newest release…" with motion, "Known before this check: …", and "The
   update button waits for this answer, at most about a minute. Nothing starts
   by itself."; the offer stays in view and Start waits. A failed check keeps the
   offer with its age and the existing failure line; a skipped one, one that did
   not answer in time (result not known) and one whose answer could not be read
   (the Panel answered with an error or an unreadable reply) each say so and how
   old what is shown is.
4. **Automatic checks off: no contact.** Opening the screen asks nothing; an
   offer says "Last checked …", and the next-check line points to "Check for
   updates".
5. **A stopped update keeps the offer and says why.** While the notice of an
   update that ended unchanged (or verified back) is open, the card shows the
   status line, the offer, the earlier attempt with its cause ("The server's
   package manager was busy …"), the package-manager state from its own readiness
   read and its quiet re-read ("still busy" / "has finished"), and at the top:
   "Close the notice about the stopped update first ("Close notification"); this
   button then starts the update to v0.1.0-alpha.102. Nothing starts by itself."
   Start waits for the notice to be closed; the update lock itself is unchanged.
   No check is made on opening while the notice holds the lock; once it is
   closed the card checks if the known result is older than ten minutes (a newer
   release may have been published while the notice stayed open). Within an hour
   of the start the Panel answers that check as skipped, because it admitted an
   update start; the offer then stays with its age and that reason, and "Check
   for updates" reads the release at once.
6. **The sidebar, the Settings item and the Dashboard row follow** the answer of
   the opening check: they read the same shared copy, which the answer replaces.

Unchanged: rules 1 to 8 above (calm notice, nothing installs by itself, only an
administrator starts an update), the start handler's re-check of the exact
target, the Agent, the updater's mutation path and the schema (44). No native
record, by the owner's instruction of 2026-10-16. The browser inspection batch 26
uses a loopback mock; nothing was measured on an installed server.

---

## D-034 · Ready bundles are shortcuts, not products: a general registry, shown at the head of each Components category, one door on the Dashboard

*October 17, 2026 (clock date) · Owner decision after the design review of the Components page (alpha.92 source, 2026-10-16) and the owner's mockup of 2026-10-16; in source for the v0.1.0-alpha.94 candidate; nothing measured on an installed server · Amended 2026-10-17: the same list on every server (alpha.95) · Amended 2026-10-22: a bundle is a service with its companion tools (alpha.101) · Amended 2026-10-24: bundles show and let the owner choose versions, tools are proved on first install, unexpected installs are shown first; in source for the v0.1.0-alpha.105 candidate; nothing measured on an installed server*

The three "One-click mail stacks" cards stood at the top of Components, above
every component row. On a phone the first row came after about 1,300 px of
cards; the cards drew a verified Webmail as "Partially installed" in amber; and
the idea behind them, installing a known-good group of components in one go,
existed only for mail. The owner asked for the same thing to be general: like
the one-click stacks, but for mail, databases and web alike, and in the place
where the components themselves are. WordPress and other site applications are
a separate, later topic. The Store stays the place for what is acquired or
licensed (D-015 item 2 is upheld: the catalogue is the single install address).

The rules adopted:

1. **A ready bundle is a shortcut over existing catalogue components.** It is
   not a store product, not a component of its own and not a page. A general
   registry in the Panel (`cmd/panel/bundles.go`) names each bundle, its
   category, its components in install order and the bundles offered after it.
   The first entries: Core mail, Webmail and Spam-protected mail (through the
   existing mail profiles); a PostgreSQL bundle and a MariaDB bundle, each with
   one optional add-on (phpPgAdmin, phpMyAdmin, with the Nginx and PHP-FPM they
   need); Nginx + PHP-FPM.
2. **Where.** Each Components category draws one line, "Ready bundles",
   between its header and its rows. An installed and verified bundle collapses
   to "… installed and verified" (Repair, where it exists, is a text link);
   installed but not verified reads "installed, not verified" in grey with
   Repair (mail) or Verify (database and web); a bundle installed contains the
   smaller ones it covers (Webmail covers Core Mail), and at most one more
   offer follows (the registry's add-on first). A blocked bundle says why, in
   grey, with no button; a host-wide mail refusal (the DNS identity) is one
   line for the category, and an installed mail bundle stays visible beside it.
   A mail bundle's last failed or running attempt and the Panel's warning are
   said again under it (D-024). Mail bundles carry the product's own mail
   profile names. The Dashboard has one calm "Ready bundles" card, always
   shown, that lists what is installed, how many bundles can be installed and
   any failed or running mail attempt with its reason, says "not checked",
   "could not check", "held" and "not recent" each in its own words (with the
   check itself on a host never checked), and is a door to
   `/services#bundles`; it installs nothing.
3. **States and actions are the Panel's.** Unknown (no fresh scan), available,
   partial, installed and not verified, installed and verified, blocked, with
   the mail profiles' typed reasons. Actions: install, continue, verify, repair,
   none. Mail bundles take their state from the mail profiles; a mail profile
   whose components are all present but whose proof is missing is "installed,
   not verified", not partial. **Repair and Verify mean different things per
   route.** There is no read-only verification of a mail setup: for a mail
   bundle the action is Repair, which runs the profile install; it completes
   what is missing and verifies the setup, and nothing installed is removed
   (the dialogue says so before it is pressed). For a database or web bundle
   Verify only reads the components again and changes nothing, so it stays
   usable while the page holds its changes. A database or web bundle is never
   partial: it is verified when all its components are ready on a fresh scan,
   and otherwise offered with Install, which installs only the missing parts
   (the parts present are listed as kept, and a part whose role is already
   filled, such as Nginx where Apache serves the web, as not needed).
4. **How it installs.** A mail bundle opens the existing mail install dialogue
   and runs exactly today's route (setup extension or the profile install). A
   database or web bundle asks once and then sends one ordinary component
   install per missing component, in order, each only after the previous
   operation, this step's own component install, has ended with a fresh scan
   (one active operation per host), and only after the page's change gate (an
   unverified page state, a host not ready for changes) has been read again.
   The first failure, an operation that was not this step's, or a closed gate
   stops the sequence with its reason and a Continue that installs only what
   is missing; a failed component's own guidance (D-024) stays on screen. That
   Continue lives in the page: a poll never sends an install, and after a
   reload the bundle is simply offered again. No schema change (schema 44) and
   no new Agent job kind.

Consequences. The Components colour corrections of the same review are applied
as existing DESIGN.md rules, not new ones: row action icons are neutral at rest
and take their tone only under the pointer or focus (State Colour Rule,
No-Adjacency Rule); the status dot has four tones, so a stopped service is red
with its word and "not installed" is a hollow ring (State Colour Rule); the
amber Layers tile and the amber "partial" sentences went with the cards, and
the strip uses Amber Ink only for a webmail runtime that is installed but not
ready (Two Yellows Rule); "Repair webmail" stays neutral unless the server
reports a webmail problem; a healthy firewall is one line; component icons come
from one map of line icons instead of emoji; the row is a fixed-column grid,
and on a phone row actions are 44 px with their names written.

What this does not authorise: no installed-server change, no new store item,
no licence-policy change, and no WordPress or site-application bundle. Installed
panels are still updated only by their owner from the panel's own update
screen.

### Amendment 2026-10-17 (alpha.95): the same list on every server, with the state on each item

*Owner decision of 2026-10-17 after looking at Components and the Dashboard on Boston and Frankfurt (alpha.94): "ok. sorunları tekrar değerlendir ve düzelt" ("ok, evaluate the problems again and fix them"); in source for the v0.1.0-alpha.95 candidate; nothing measured on an installed server*

What the owner saw. On Boston the MariaDB bundle was not drawn at all although it
could be installed, and the Dashboard still counted it ("5 more bundles can be
installed") while it did not count the phpPgAdmin add-on that was visible. Core
Mail was an item on Boston and absent on Frankfurt. Two servers showed two
different lists, and the number on the Dashboard did not match the list below it.
The cause was rule 2 above: "installed line plus at most one more offer" hid
sibling bundles. That rule is **withdrawn**. It was the release preparer's
mistake, not an owner requirement.

The rule that replaces it:

1. **One list.** Every Components category shows the same ready bundles in the
   same registry order on every server. Only the state on each chip changes. The
   strip is a left-aligned, wrapping row of chips, not an installed line plus an
   offer. Add-ons always appear.
2. **State in words and in form, never by colour alone.** Installed and verified
   is a check mark and the name (accessible name "…, installed and verified");
   "Core Mail · included" when a verified mail bundle contains it and the contained
   bundle is itself installed and verified with no failed or running attempt of its
   own (otherwise it reads "not verified" with its reason); a grey dot and
   "not verified"; an outlined "Name · Install" (add-ons: "· Add"); mail with an
   attempt "n of m installed · Continue"; blocked is muted text with a short reason
   ("phpMyAdmin · needs MariaDB") on a quiet button: pressing it, by keyboard or
   touch, says the full reason on a line under the chips (the tooltip stays but is
   no longer the only way); a running bundle is "2/3 · installing PHP-FPM" with a
   moving indicator and the other chips disabled. A stale scan is one muted line.
3. **One counting rule.** The Dashboard card and the chips count the same way:
   every registry entry, add-ons included; "can be installed" means available or
   partial (blocked is excluded); "included" counts as installed and verified.
   The card is one summary line ("7 installed and verified · 1 can be installed"),
   then only the problem lines (a failed or running mail attempt with its reason,
   a bundle installed but not verified; a bundle that is both is one line, with the
   reason), then "Open in Components". A bundle whose own last attempt failed or
   runs is never counted as installed and verified. The never-checked, checking,
   held, could-not-check and not-recent sentences are kept.
4. **The installed chip holds Repair and Verify.** Pressing an installed chip
   opens a dialogue: Repair for a mail bundle (the profile install; it completes
   what is missing and verifies the setup, nothing installed is removed), Verify
   for a component bundle (it reads the components again and changes nothing).
   The strip carries no Repair links and no hint sentence. Roundcube's "Repair
   webmail" stays on the component row only when the server reports a webmail
   problem; otherwise repair lives in the Webmail chip's dialogue.
5. **Three review items of alpha.94 are closed.** The gate between a bundle's
   steps reads the state-unverified flag through a reference set at the moment it
   changes, before and after the readiness read. Verify of a component bundle is
   held, with its reason, while a component operation runs (a locked tracker, an
   active bundle sequence, or the host reporting `panel_operation_active` or
   `agent_mutation_active`); it stays usable when changes are held for other
   reasons, because it only reads (`host_lock_busy` and `package_manager_active`
   among them: the rescan endpoint refuses only for a running server setup, an
   active service operation or an active Agent mutation). The chip says "Checking the server before
   installing X…" until the install request is accepted, and "installing X" only
   afterwards.

No schema change (44), no Agent change, no new Agent job kind. The rest of D-034
(shortcuts over catalogue components, one sequence at a time, Continue only on the
owner's action, no continuation after a reload) stands.

**Versions: no new Agent RPC in this release.** The owner's screens showed a
version column of dashes. Investigation: the Panel fills `Versions` of a managed
service only from runtime instances (`Agent.ListServiceInstances`, so only PHP-FPM
and Node.js). `Agent.GetServices` returns a binary-probe `Version` per systemd
unit (`internal/services/version_detector.go`) that the Panel ignores. It is not a
package version, it is unreliable for several units (Apache, `named` and
PostgreSQL run the unit name as a binary) and it does not cover tools without a
unit (Certbot). Real package versions would need a new Agent RPC or extended
`dpkg`/`pacman` queries, which this release does not add. Decision: the desktop
version column is removed; a version is shown as small monospaced text under the
description only where it is known; the browser mock no longer invents versions.
**Open roadmap item:** read installed package versions for every component.

**Stop icon.** The stop button was an empty square, which read as a checkbox. It is
Lucide `StopCircle` (a stop sign in a circle) on the Components rows, the component
page and the hosting type panel, and restart, stop, start, repair and delete share
one outlined icon button. The visuals are in DESIGN.md, "Ready bundle chips, row
actions and versions (alpha.95)".

Owner-requested cleanups of the same review, no new rule: sidebar counts
(Components, Domains) are plain muted numbers, not filled pills (a count nobody took
is still a dash, never 0); the Dashboard's "nothing needs your attention" sentence
is plain language and still requires every read answered and a fresh components
scan; the Dashboard's Domains count adds the standalone infrastructure DNS zones
the Domains page lists (the alpha.91 owner decision of 2026-10-16); the Dashboard
tile, the sidebar Domains badge and the Domains page now agree, because the tile
and the badge use one helper (`domainsCount`, `web/src/lib/infrastructureZones.ts`):
domains plus the DNS-only infrastructure zones the Domains page lists (a zone that
became a website counts once, as that website); a number only when both reads
answered; the loading mark while either is read; unknown, never "domains + 0",
when one could not be read (an earlier number is kept only when both reads had
one); non-administrators, who have no zone read, count domains alone.

**Independent review of the candidate (2026-10-17).** An independent review found
ten problems; they are fixed in the candidate, and this
amendment was corrected to match. (1) Roundcube leftovers: the Components row shows
the muted note and the neutral "Clean up leftovers…" button only when the Panel's
own record shows an unfinished Roundcube install or removal (the newest Roundcube
install or removal entry in the Panel's audit log is a failed install or a partial
or failed removal, sent as the additive payload field `webmail_cleanup`) or when
the webmail profile's last attempt failed; a later clean install or removal ends
the offer, and without a record the row says nothing. Roundcube's own component
page always has a "Clean up leftovers…" link that opens the same confirmation
(`/services?cleanup=roundcube`). The confirmation is unchanged. Known gap that
remains: the Panel still cannot see whether files are left on disk (no Agent
read); it relies on its own record. (2) The installed bundle dialogue describes the
bundle ("PostgreSQL for your sites' databases.") instead of "Installs …". (3) Under
the chips: only attempts that failed or run, and typed warnings on chips that are
not verified or only partly installed; never the "some parts are already present"
note. (4) "included" only for a contained bundle that is itself installed and
verified with no failed or running attempt of its own; otherwise "not verified"
with its reason, and the Dashboard does not count it. (5) One Domains count for
tile and badge (above). (6) A bundle that is not verified and has a failed or
running attempt is one Dashboard line. (7) A blocked chip is a quiet button that
shows the full reason under the chips. (8) Verify stays usable on
`host_lock_busy` and `package_manager_active` (above). (9) Wording: "2/3 ·
installing PHP-FPM"; "n of m installed" (Turkish "2/3 bileşen kurulu"). (10) A mail
chip that says "Install" (Spam-Protected Mail beside an installed Webmail, which
the Panel calls partial only because the parts are shared) opens the mail
dialogue in its install form, not "continue". No schema change (44), no Agent
change, no native record: the new payload field is additive JSON read from the
existing audit log.

What this does not authorise: no installed-server change and no licence-policy
change. Installed panels are still updated only by their owner from the panel's own
update screen.

### Amendment 2026-10-22 (alpha.101): a bundle is a service with its companion tools

*Owner decision of 2026-10-22 after looking at Frankfurt on v0.1.0-alpha.100; in source for the v0.1.0-alpha.101 candidate (the code on 2026-10-22, this record on 2026-10-23, clock dates); nothing measured on an installed server*

What the owner saw. On Frankfurt, on alpha.100, the database category offered a
"PostgreSQL" bundle and a "MariaDB" bundle that were each one component, the same
component that has its own row right under the strip, and the browser tools
phpPgAdmin and phpMyAdmin as separate add-ons. The owner's words: "bundle diyip
tek servisi kurmak nedir. saçmalık. postgresql ve phpPgAdmin bundle dır mariadb ve
phpMyAdmin bundle dır. Diğer tüm bundle lar da böyle dir." (In English: what is
calling it a bundle and installing a single service? Nonsense. PostgreSQL and
phpPgAdmin is a bundle, MariaDB and phpMyAdmin is a bundle. All the other bundles
are like this too.) Rule 1 above had listed "a PostgreSQL bundle and a MariaDB
bundle, each with one optional add-on"; the tool is now part of the bundle.

The rules adopted:

1. **A bundle is a service together with its companion tools.** A one-component
   bundle only repeats its component's row, so there is none any more. Every
   component bundle holds at least two components, and at least one of them is
   there for itself, not only as a prerequisite of another; a mail bundle is
   exactly its mail profile. A Go registry contract test refuses a registry that
   breaks this, and refuses the retired ids and name codes.
2. **The registry, in order.** Names are the same in English and Turkish except
   where a Turkish name is shown.

   | Id | Category | Name | Components, in install order | Notes |
   | --- | --- | --- | --- | --- |
   | `mail.core` | email | Core Mail (Temel Posta) | Postfix, Dovecot | mail profile `core-mail`; offers Spam-Protected Mail after it |
   | `mail.webmail` | email | Webmail | Postfix, Dovecot, Nginx, PHP-FPM, Roundcube | mail profile `webmail`; offers Spam-Protected Mail after it |
   | `mail.protected` | email | Spam-Protected Mail (Spam Korumalı Posta) | Postfix, Dovecot, Rspamd | mail profile `protected-mail` |
   | `db.postgresql` | database | PostgreSQL + phpPgAdmin | PostgreSQL, Nginx, PHP-FPM, phpPgAdmin | Nginx and PHP-FPM are prerequisites (rule 4) |
   | `db.mariadb` | database | MariaDB + phpMyAdmin | MariaDB, Nginx, PHP-FPM, phpMyAdmin | Nginx and PHP-FPM are prerequisites (rule 4) |
   | `web.nginx_php` | web | Nginx + PHP-FPM | Nginx, PHP-FPM | |

   The add-on bundles `db.postgresql.admin` and `db.mariadb.admin` are gone;
   what they installed is inside the database bundles. The mail bundles, their
   Spam-Protected Mail add-on and Nginx + PHP-FPM are unchanged. Every registry
   entry is drawn and counted as before (alpha.95 amendment, rules 1 and 3); there
   are six now.
3. **Ids kept, names changed.** `db.postgresql` and `db.mariadb` keep their ids, so
   a link to them still lands on the same bundle. Their name codes changed
   (`db_postgresql_phppgadmin`, `db_mariadb_phpmyadmin`), so a page never names an
   older Panel's one-component bundle as one with a tool: the page has no words
   for the retired codes and names such an answer by its components.
4. **Prerequisites fill a role.** The web server and PHP-FPM a database tool runs
   on are in the bundle for the role they fill, not for themselves. Where another
   installed component fills that role (Apache instead of Nginx), it serves, and
   the dialogue lists Nginx as "not needed", not as a conflict. Nginx + PHP-FPM
   names Nginx itself and stays blocked beside Apache, as before.
5. **A part the system does not offer blocks the whole bundle.** It is blocked with
   the existing typed reason, and a subset is never installed. phpPgAdmin has no
   pacman package, so on Arch "PostgreSQL + phpPgAdmin" is blocked and its chip
   says "phpPgAdmin is not available on this system" ("phpPgAdmin bu sistemde
   kullanılamıyor"); MariaDB + phpMyAdmin stays installable there.
6. **The installed bundle's dialogue says each part's own state; Verify is
   withdrawn.** This amends rules 3 and 4 above and rule 4 of the alpha.95
   amendment ("The installed chip holds Repair and Verify"). Each part says its
   row's own state and version ("Running · 1.26.3", "Installed · 5.2.1",
   "Stopped"; "Çalışıyor · …", "Kurulu · …", "Durdu"), from the same data the rows
   use, with the full package version as its tooltip, instead of "Already
   installed". The Verify button and its sentence are gone: it only read the
   components again, which the page's Rescan does. Close stays. Mail bundles keep
   Repair, which does real work (the profile install). An installed component
   bundle that is not verified shows the part that is not running in the row's red
   and says, in words, to start it from its row or to use Rescan at the top of the
   page, and that the window changes nothing on the server; it has no button of
   its own. The Panel no longer sends the `verify` action (it sends `none`); the
   page still accepts `verify` from an older Panel and draws no button for it.
   The page's reading of the answer now leaves out an id the answer does not
   carry (an add-on reference to an unknown bundle is dropped, and an add-on of a
   bundle that is not present is not drawn) instead of refusing the whole list.
7. **How a bundle installs is unchanged** (rule 4 above): one ordinary component
   install per missing part, in order, each after the previous one has ended with
   a fresh scan; the first failure stops the sequence with its reason and a
   Continue that installs only what is missing; nothing installed is removed.

What the owner's servers show, as the Panel derives it (from their alpha.100
screens; not measured on alpha.101). **Boston** (PostgreSQL and Nginx installed,
no PHP-FPM, no phpPgAdmin): "PostgreSQL + phpPgAdmin · Install"; its dialogue
keeps PostgreSQL and Nginx and installs PHP-FPM, then phpPgAdmin, one at a time.
The Dashboard's "Ready bundles" card counts the same chips: "None installed yet ·
6 can be installed". **Frankfurt** (everything installed): both database bundles
are installed and verified, and the card says "6 installed and verified".

**Where the bundles are defined.** In code, in `bundleDefinitions` in
`cmd/panel/bundles.go`, compiled into the Panel. They are not read from a file or
from the database and cannot be changed while the panel runs; changing a bundle is
a code change and needs a release. Moving them to a data catalogue later is
possible if the owner wants it; that is not decided here.

No schema change (44), no Agent change, no new Agent job kind or RPC, no change to
the updater or release recovery, so no native record.

What this does not authorise: no installed-server change, no licence-policy
change, no new store item, no WordPress or site-application bundle and no
run-time editing of bundles. Installed panels are still updated only by their
owner from the panel's own update screen.

Relation to the rest. D-015 item 2 stands: the catalogue is still the single
install address and a bundle installs catalogue components only. D-024: a bundle
that is not verified says which part, who acts (the administrator), the next
action (start the part from its row, or Rescan) and how it resumes. D-033: the
install sequence and its visible waiting are unchanged. D-036: the dialogue's
versions are the rows' versions. The removal dialog of the D-037 amendment names
the merged bundles (removing Nginx now leaves both database bundles incomplete).

Not done: nothing is measured on an installed server; whether bundles should move
to a data catalogue is left to the owner.

### Amendment (2026-10-24, clock date): bundles show and let you choose versions; tools are proved on first install; unexpected installs are shown first

*Owner decisions of 2026-10-24 ("ok"); in source for the v0.1.0-alpha.105 candidate; nothing measured on an installed server*

What the owner asked. How does a bundle choose the versions it installs, and should
it force compatible ones? The owner recalled CelikPanel's principle that the owner
installs what he wants: **recommend, warn, never impose**.

The rules adopted (as built):

1. **The bundle dialogue shows each version and lets the owner change it.** For
   each component it installs, the dialogue says the version that will come
   ("8.4 · the distribution’s version · recommended"); **Change** lists the
   versions that component's own install already offers (its managed repository:
   PHP-FPM through the vendor PHP repository, "8.3: from Sury PHP
   (packages.sury.org)"; PostgreSQL through PGDG; no new repository). A part
   already installed says its version ("PostgreSQL 16.15 · already installed") and
   is not changed. The recommended version is the distribution's own; it is marked,
   never forced. When PHP-FPM gets a chosen version, the bundle's database tool is
   installed for that PHP and bound to it ("Runs on PHP 8.3"). Node.js is in no
   bundle.
2. **Warn on a known incompatibility; refuse only what cannot work.** A chosen PHP
   version for which a tool's extension package (or the FPM package) has no
   installation candidate is refused before anything changes, naming the packages
   and the next action: "phpPgAdmin cannot run on PHP 8.6 here: php8.6-pgsql is not
   available from this server’s repositories. Choose another PHP version for
   PHP-FPM." A distribution tool put on a PHP other than the distribution's, and a
   PHP past security support (below 8.2), are plain warnings ("… PHP 8.5 usually
   works, but the distribution does not test it. You may go ahead."); the owner may
   go ahead.
3. **Tools are proved on first install.** After phpMyAdmin, phpPgAdmin or Roundcube
   is installed and configured, it gets the same proof as a move in alpha.104
   (CelikPanel's PHP check through the tool's own socket, then the tool's own page,
   with a bounded retry). If a first install fails its proof, the other installed
   PHP versions that already have the tool's extension packages are tried in order
   (the distribution's default first, then the newest), each through the verified
   move that puts the previous configuration back when it fails. If none works, the
   tool stays installed and reads "Not ready" with the cause (for example which
   extension PHP lacks) and the next action (choose a PHP version in Manage). A tool
   that was already installed (a repair) is proved but never moved; the alpha.104
   rule stands. A later proof that passes (a move in Manage) clears "Not ready".
4. **Unexpected installs are shown before anything changes.** The package manager's
   own simulation of the install (APT `-s`; pacman `--print`; for a bundle, all its
   steps together) names what it would install beyond the requested packages.
   Expected: the requested packages, packages of a PHP version the install names or
   that is present, ordinary libraries, and anything of a component already on the
   server. Notable: a new PHP version's packages, Apache (apache2, apache2-bin,
   libapache2-mod-php*), another catalogue component's package, a database server.
   Notable packages are listed by name with a plain reason ("This also installs
   packages you did not choose:") in the bundle dialogue and in a component's own
   install dialogue, and hold Install until the owner ticks "I have read this;
   install these packages as well." The read is shown while it runs. A read that
   fails or finds the package manager busy says "could not be checked" and does not
   hold Install, because each install is checked again on the server right before it
   runs, under the package lock, and is refused (nothing installed) if it would
   bring a notable package the owner did not confirm.
5. **Continuous integration.** The "Panel race — Server setup" job was split into
   "(1/2)" and "(2/2)" by test name (54 and 70 tests); its time limit was not
   raised.

Implementation notes (not owner decisions). New read-only
`Agent.ServiceInstallPreviewV1` (no step; never waits for the package lock) and
`Agent.ProvePHPToolV1` (inside the tool's own install job);
`GET /api/v1/service/install-preview`; install request fields `php_version`,
`check_installs` and `confirmed_installs`. Review correction (same day): the Panel
asks for the check on every install, whatever the browser sends (a component's own
page, Server setup, mail profiles, a version added, Repair, an older tab); the
browser only supplies what was confirmed. The PHP version and the confirmed names
are kept in the install's operation record and restored when an interrupted
install resumes. A failed proof also reads not ready in the Manage window, so the
same version can be chosen again. The real-system run showed that a bundle with PHP 8.3
chosen brings no other PHP (the tool's 8.3 extensions satisfy its dependencies),
while phpMyAdmin alone on a bare PHP 8.3 would pull the default PHP 8.4's packages;
that was said, and refused while unconfirmed.

What this does not authorise: no installed-server change. Installed panels are
still updated only by their owners from the panel's own update screen. Where no
window lists the packages (Server setup, mail profiles, a PHP version added from
the PHP-FPM versions list, Repair), a notable install is refused with nothing
installed and its guidance names the packages and points to Components.

Relation to the rest. D-022: the native configuration stays the truth and the
choice is the owner's. D-024: each refusal says the reason, who acts and the next
action; a verified refusal and an unknown read are kept apart. D-025: the Agent's
install path changed, so its evidence is recorded (RESILIENCE-CONTRACT, alpha.105).
D-029: install requests keep their identity. D-033: the read is shown while it
waits. D-036: the versions offered are the package database's answer.

Not done: nothing is measured on an installed server; pacman's preview is covered
by component tests only, and it is not the real `-Syu` transaction; the Apache rule
knows Debian's and Ubuntu's package names only; DNF stays unreachable. If branch protection requires the
old check name "Panel race — Server setup", the owner must replace it with the two
new names.


---

## D-033 · A screen that makes the owner wait shows that it waits, or says that nothing needs to be done

*October 14, 2026 (clock date) · Owner decision after the final setup step on the second installed server (Frankfurt, v0.1.0-alpha.84); applied in source to every waiting state found by a read of the web interface (37 states), with mounted tests and a mock browser (2026-10-14); partly measured in the eighteenth native record (set16, 2026-10-14 UTC: the Dashboard's Mail stacks card and the sidebar build id on Debian 13 and Ubuntu 24.04; the Components firewall banner and the "Needs attention" box with the Agent stopped on Debian 13 only); setup finishing and the update card's busy state not reached natively; nothing measured on an installed server*

On 2026-10-13 and 2026-10-14 the owner worked through the last step of setup,
"Verify the prepared server", on the second installed server. The final check
waited for the reverse DNS (PTR) name of the server's address. The owner had
already changed it at the VPS provider; the provider was still spreading the
change, and the public resolver asked still answered the old name from its
cache. The step read "Waiting for you", although the owner's part was done, and
nothing said that a change at the provider takes time to reach public DNS or
that nothing more was needed in CelikPanel. After "Check requirements again"
passed every check, the step read "Waiting for requirements" under a still
sentence ("These checks passed. Waiting for the server to confirm setup
completion."), with the buttons enabled and no motion; the run completed only on
its next 20-second pass. In substance, the owner's words: this confuses people;
they will not know what to do and will press things impatiently; if they must
wait, make them wait or tell them clearly to wait; nobody waits two minutes
while nothing seems to happen. The owner then set the rule for every screen.

The rules adopted:

1. A screen that makes the user wait either visibly waits (motion, with the
   controls that would interfere disabled) or says plainly that nothing needs
   to be done and that the page updates by itself. Where it can, it does both.
2. It finishes promptly. A wait that the owner's own action can end (a passing
   check) ends on that action, not on the next timer.
3. A wait has a bound. After it, the screen stops its motion and says honestly
   that the result is not known yet, that this is not a failure, who acts and
   what to check, and how work resumes; a known failure keeps its own wording.
4. A static waiting sentence beside enabled buttons is a defect.
5. A screen never says "Waiting for you" when the owner's part is already done,
   for example while a change made at a provider spreads. It names what it
   waits for (for instance "Waiting for reverse DNS") and how long that can
   take.
6. A screen that waits for a state it can read reads it again by itself while
   it is visible (reads only), instead of asking the owner to press a button.

Consequences. The web interface was read from source for every state in which
a page waits for the server, a background operation, a poll, a provider, the
licence or an external check: 37 states. 18 already met the rule, 16 were
changed on 2026-10-14, and 3 (the component operation lock after a lost
connection, the panel update card's readiness and a domain's spreading DNS
change) were decided by the owner the same day and changed after that. The
bounds chosen: 60 seconds for setup finishing, setup reconnecting and the
component lock; readiness re-read every 5 seconds while the update card says
the server is busy; a spreading domain checked every 30 seconds for at most 60
checks. The last step of setup now finishes on the owner's passing check. The
rows, the commits and the tests are in
[OPERATION-GUIDANCE](OPERATION-GUIDANCE.md), the two entries of 2026-10-14; the
release notes of v0.1.0-alpha.85 say which check rests on which code.

What this does not authorise:

- No polling that starts or admits a mutation. Every automatic re-read added by
  this decision is a read (GET); a re-read never starts a second change. The
  update card's and the spreading domain's re-reads run one at a time and only
  while the page is visible; the component install dialog's 5-second re-read
  and the setup page's reads do not check visibility (open; see the release
  notes).
- No new timer that runs when nobody is looking, and no unbounded wait shown as
  motion: the bound ends the motion and the notice says the result is not known
  (setup's and the component lock's reads go on after it). The install dialog's
  re-read runs while the dialog is open whatever the tab's visibility; that is
  a gap, not an authorisation.
- No "not known yet" in place of a verified failure or an unmet prerequisite:
  the three stay apart (D-024).
- No claim that every screen was measured. The audit was read from code; the
  native record reached part of it; nothing was measured on an installed
  server.
- No change to installed panels. Panel updates remain the owner's, from the
  panel's own update screen; no P0 item is closed or advanced.

Relation to the rest. D-024 requires every operation to show the current
reason, who acts, the next action and how work resumes, and to distinguish a
verified failure, an unmet prerequisite and an unknown result; this decision
applies it to waiting, and adds that a wait must look like a wait and end. D-032
(the panel looks by itself and does not ask the owner to press a button to learn
a state it can read) is why rule 6 reads again instead of asking. The
known-state rule is why the bound ends in "not known yet" and not in a negative
state. D-022 (the owner operates the server) is why the bounded notices say how
the owner checks the panel on the server rather than restarting anything.

Status. In source on the branch of the v0.1.0-alpha.85 candidate (written
before its publication on 2026-10-15), with mounted tests. The Components firewall banner, the Dashboard's
attention notice and Mail stacks card and the sidebar build id were measured in
the eighteenth native record. Setup finishing, the update card's busy state,
the component lock's reconnect and the spreading-domain checks were not reached
natively. Open for a native run, for an installed server and for the
visibility gating of the install dialog's and setup's reads.

*Note of 2026-10-15 (clock date): applied in v0.1.0-alpha.86 (written while it
was a candidate; published 2026-10-15).* No new decision is recorded for that candidate; what it does
follows this decision and D-032, and the text above is unchanged.

- Rules 1 and 3, after the owner's observation of 2026-10-15 during the real
  update of the second installed server to alpha.85: the update's own planned
  restart is shown as progress ("The panel is restarting as part of the
  update…", a spinner, the T+ counter), and the warning and "not known" wording
  come only after a bound (6 minutes from the update's start and at least 2
  minutes from the first lost read) or with a verified failure, which keeps its
  own wording. The update card and the corner notice no longer say the same
  thing twice. The bound rests on two lab updates (set16) and that one owner
  observation.
- Rules 1 and 3 after the native records set17 and set17b: inside the same
  bound neither the licence gate nor the session gate replaces that progress
  with its own hold (set17 D1), and the update's navigation lock covers the
  restart while its restart signal is active, at the latest 6 minutes from
  the start (set17b F1; the release preparer's decision of 2026-10-15, under the
  owner's standing instruction of 2026-10-13, an application of this rule; not
  an owner decision and not a new decision).
- The gap named under "What this does not authorise" is closed in source: the
  component install dialog's re-read and the setup page's reads now run only
  while the tab is visible (`web/src/lib/visibleReads.ts`), and the two re-reads
  of this decision that already stopped while the tab was hidden, the update
  card's readiness re-read and the spreading domain's re-check, now read once at
  once when the tab is shown again (rule 6); the other re-reads of this decision
  were not audited for this.
- With D-032: no server or page sentence asks the owner to rescan; a stored
  component record that cannot be verified is checked by the Dashboard, the
  Components page and a component's own page themselves, and a check held by a
  change resumes by itself while the tab is visible (reads only, one follow-up,
  no loop).
- Not a decision of its own: the username `system` is reserved
  (`USERNAME_RESERVED`), because the audit log now says that actor as "System"
  and a person must not be shown as the system (D-024: a screen says what is
  true). It is a validation rule, not a policy change; an existing row is not
  touched.

Status of the note: in source with component tests and a mock browser
(browser-inspection batches 13 to 15). Native records set17 (at `313f3eea2`)
and set17b (at `ecd2a5f08`) under `deploy/e2e/release-recovery/evidence/`
measured the calm restart; the lock change made after them (`7265d3c99`) and
the session gate's `PANEL_STARTING` path were not measured natively, and
nothing was measured on an installed server. The
[alpha.86 release notes](RELEASE-NOTES-v0.1.0-alpha.86.md) say which check rests
on which code. No P0 item is closed or advanced.

*Note of 2026-10-16 (clock date): applied in the v0.1.0-alpha.87 candidate (not
published).* No new decision is recorded for that candidate; the text above is
unchanged.

- Rule 1 and D-024 for the setup extension: the ready screen and Settings say
  what "Extend this server's setup" does and does not do before anything is
  pressed, and nothing starts before the review; while an extension runs, the
  Dashboard and Settings link to its progress ("Show its progress") instead of
  saying "nothing needs to be done" beside "Continue extending".
- Rules 1 and 4 after the native record set18: a started setup run names its
  own first step and says that the page updates by itself (O1); a pressed
  "Continue recorded operation" stays disabled as "Checking the same
  operation" until a read shows the operation moved on, at most 15 s (O3; reads
  only, the server answers a repeat of the same request without a second
  operation); an extension in draft is no longer shown as the completed run's
  "Completion could not be verified" (D1, a false alarm on a server that was
  ready).
- Rule 5 for a DNS secondary: the mail box names what it waits for (the record
  on the primary or at the DNS provider, with the exact record) instead of
  sending the owner to a DNS page that cannot create it, and the profile cards
  say "Waiting for the mail DNS record". The answer to "Check requirements
  again" says the same typed reason as the guidance.
- The Components mail dialog is locked while setup is asked (no silent exit,
  rule 1) and keeps a refusal in view.

Status of the note: in source with component tests and a mock browser (batch
16); set18b (at `6b363ac46`) observed D1, O1 and O3 fixed in a lab; the
secondary-DNS boxes were not reached natively; nothing measured on an installed
server. No P0 item is closed or advanced.

---

## D-032 · The panel looks by itself; it never asks the owner to press a button to learn a state it can read

*October 12, 2026 (clock date) · Owner decision after the update to v0.1.0-alpha.83; in source with component tests and a mock browser; the first step measured in the fourteenth native record (Debian 13, Ubuntu 24.04, 2026-10-12 UTC); the scan-age clock rule and the typed Agent answer at the scan and the admission check measured in the fifteenth record (Debian 13, 2026-10-13 UTC); the licence check's time left, the Agent answer in the shared error writer and the read banner (2026-10-13) component-tested, then measured on Debian 13 in the sixteenth record (set14c, 2026-10-13 UTC), where the licence-check defect found in the fifteenth record is gone*

The Dashboard's "System services" card said "Unknown. Component status is
outdated. Open Components to rescan." whenever the stored scan was older than
five minutes. The Components page already ran the cached, conditional scan the
Panel offers (`POST /api/v1/managed-services/scan?max_age_seconds=N`: one scan
at a time, cached, refused while a change holds the server's lock); the
Dashboard did not, so the owner had to carry out, by hand, a read the Panel
could make itself. After the update to v0.1.0-alpha.83 the owner decided on
2026-10-12: the Dashboard should check by itself, without wasting resources.

The rules adopted:

1. After a successful read, if the stored scan is missing or older than 300
   seconds, the Dashboard runs the conditional scan, at most once per
   five-minute window whatever the answer was.
2. Only while the tab is visible. A hidden tab runs nothing; a tab shown again
   checks once if a check is due.
3. Never with another check in flight. No interval timer that scans
   regardless; no retry loop after a refusal.
4. A refusal because a change is in progress (`server_setup_busy`,
   `service_operation_busy`) is shown as "a change is in progress" and sends
   nothing more. One follow-up runs when the existing readiness poll sees the
   server go from busy to ready (package operations only; after a setup
   refusal the next check waits for the window).
5. A failed check says "Could not check: <reason>" with the in-place button.
   The owner's press stays unconditional.
6. The card draws four distinct states (checking, the result, could not check,
   held) and the "Needs attention" sentence follows them.

The resource bound is part of the decision, not an afterthought: at most one
conditional scan per five minutes for a Dashboard someone is looking at, none
for one nobody looks at. Measured on two lab guests (fourteenth record, first
step): a stale load sent exactly one scan, a fresh load none, a page kept
visible one more not before 300 seconds, a hidden tab none for five minutes
and one when shown, and one check cost the Agent about 0.2 to 0.4 seconds of
CPU (an estimate from two 47-second windows).

The clock rule. The server states a scan's age (`scan_age_seconds`, on the three
managed-services answers, measured on the server's clock when the answer is
written); the page dates the scan as the moment it received the answer minus
that age. The browser never compares its own clock with the server's. The rule
has two steps because the lab found the defect in the first version: with the
guest's clock one to two seconds ahead, the card showed "Not checked in the last
5 minutes" for 20 to 29 seconds after every check. The first step (the earlier
of the stamp and the moment of receipt) removed it for a server ahead; the
second (the server's age) also removes it for a server more than five minutes
behind. An older server without the field keeps the first rule. A negative age,
or one that is not a finite number, is not taken as fresh. Measured (fifteenth
record, Debian 13, guest 1.5 s ahead): one conditional scan on a stale load and
the card going straight to the result, with no "Not checked in the last 5
minutes" frame. The case of a server clock behind was measured later, in the
sixteenth record (set14c, Debian 13, 2026-10-13, clock seven minutes behind):
one conditional scan, then the result to the end of 90 s.

The same rule holds for the licence check, which the lab showed breaking it.
`/api/v1/license/access` gave the end of access (`valid_until`) as a time on
the server's clock, and the page refused a positive answer whose end was not
after the browser's clock; with the server's clock more than about a minute
behind, no Panel page loaded (fifteenth record, defect D2: 418 s behind, the
check read 19 times in 90 s). The server now states the time left
(`valid_for_seconds`: `valid_until` minus the server's clock when the answer is
written, never below zero; `valid_until` stays for older pages), and the
browser takes the end as the moment it sent the request plus that time, so it
never compares the two clocks and never ends later than the server allows.
Without the field the absolute rule applies. The fix was measured on Debian 13
in the sixteenth record (2026-10-13): with the guest clock seven minutes behind
and seven minutes ahead of the browser's, the page mounted and read the access
four times in 90 s, as with a correct clock.

The typed-error rule. A Panel that cannot open its own Agent's local socket
answers `503 AGENT_UNREACHABLE`: the reason, that nothing was changed, who acts,
the next action and how work resumes (D-024). The answer is written once, in the
shared server-error writer, so it applies to every handler that reaches that
writer with a failed dial of the Agent's socket as the only cause (the scan, the
admission check (`beginServiceMutation`) of the mutation handlers (nine call
sites besides the scan handler at commit 68b79b372), the firewall read, the
system check), not handler by handler. It is for a failed dial only. A
connection that broke after a request was sent is an unknown result and keeps
the generic path; an unknown result is never rewritten into a verified failure.
Neither is a joined error, such as a failure together with its compensation: an
earlier part may have changed something, and "nothing was changed" would be
false. The one join accepted is the platform-identity sentinel with its cause,
because that read runs before the call it guards. The DNSSEC status, the update
status and start, domain deletion and mail password rotation stay on their own
typed paths. An ordinary failure still answers `500`. Measured at the scan and
at the admission check (fifteenth record) and at the firewall read, the system
check and a restart request (sixteenth record, `503` with only `code` and
`error`, nginx unchanged). Open: a handler that changes something and later
fails on a separate dial that is not joined to the earlier outcome would still
claim that nothing was changed.

The read-banner rule. A failed read never claims an action. A screen that
could not read a state says that it could not read it and why, with the next
action; it does not say that an action may have completed unless one was sent.
The cause is kept: an action that was sent and not confirmed keeps its "may
have completed" wording, and a later failed read never replaces it. Found in
the lab on the Components page with the Agent stopped (fifteenth record,
observation O2) and applied there; measured in the sixteenth record (the read
banner in English and Turkish, the action wording absent, gone after one press
of Rescan once the Agent was back). No other screen is converted by this rule.

What this does not authorise:

- No background timer that runs when nobody is looking. This decision adds no
  scan on a schedule for the sake of a fresh card; the Dashboard looks when a
  person has it open and visible.
- No polling that starts a mutation. The check is the read-only scan the
  Components page already offers; a poll that sees a state never starts a
  change, and the readiness poll's one follow-up is that same scan.
- No other card, page or screen is converted by this decision. The mail-stack
  card on the Dashboard keeps its own stale text and its "Open Components to
  rescan" button until a change of its own; screens that still read the server
  the old way stay on the list in the release notes.
- No claim that the foundation is finished: no P0 item is closed or advanced.

Relation to the rest. D-024 requires every operation to show its reason, who
acts, the next action and how work resumes, and to distinguish a verified
failure, an unmet prerequisite and an unknown result; this decision applies it
to the component check and to the unreachable Agent. The known-state rule (a
failed or missing read is not drawn as an empty or negative state) is why the
card has "could not check" and "held" as states of their own and why the stale
state is not collapsed into "Unknown". D-022 (the owner operates the server;
the Panel detects and reports) is why the Panel says how the owner checks the
Agent instead of restarting it. Panel updates remain the owner's, from the
panel's own update screen.

---

## D-031 · A site configuration file the owner changed is kept and named, never overwritten by a render

*October 10, 2026 (clock date) · Owner decision on a finding of the read-only audit [SITE-CONFIG-OWNER-EDITS-2026-10-10](audit/SITE-CONFIG-OWNER-EDITS-2026-10-10.md); design decided; first step measured in the tenth native record (two findings corrected 2026-10-11); the apply action and the one precedence (2026-10-11) and the second step (pool, application unit; 2026-10-11) component-tested and mock browser, native measurement pending*

The audit read, from source only, that the Panel's start renders every hosted
site's nginx configuration again and writes it with no comparison, no digest
and no backup (`cmd/panel/cert_startup_reconcile.go`, `internal/services/
nginx_generator.go`); every other render path (certificate, settings, hosting
type, PHP version, import) does the same. By that reading an owner's added
`location`, changed directive, own include or replaced file is overwritten
without a word, and a removed site file is recreated at the next start. The
published v0.1.0-alpha.81 and v0.1.0-alpha.82 both do this. This is the
behaviour D-022 forbids: the Panel must detect the owner's change, not
overwrite it. Nothing of this was measured on a real system when the decision
was taken; the eighth native record measures the published behaviour first.

The owner decided on 2026-10-10 that the correction enters the next release:

1. Every file the Panel writes for a site carries a header with the digest of
   its body, and the Panel keeps a ledger row per file (schema transition 43 →
   44, migration 044, table `managed_site_files`; D-025 names it).
2. Before every render the Agent classifies the file on disk: absent, managed
   and unchanged, owner-edited, foreign, unreadable, unknown origin. Only an
   absent or managed-and-unchanged file is written; identical bytes are not
   rewritten and nginx is not reloaded for them.
3. Any other file is kept. The site is shown as "configuration edited by the
   owner" with the difference; the Panel's pending text is held beside the
   file; the owner chooses "keep mine", "take CelikPanel's" (with a dated
   backup) or merges by hand. A site file the owner removed is not recreated
   at start; the Panel offers to recreate it.
4. The template gains a per-site include directory as the supported place for
   the owner's additions, so a later render never has to touch them. (Step 1b,
   2026-10-10, planner's decision:) it also gains a second, Panel-owned
   include directory (`/etc/nginx/celikpanel-managed.d/<domain>/`) that holds
   the ACME HTTP-01 location instead of the vhost. Whether a kept file lets
   the validation run is measured, not read from its text (second round, same
   day): the Agent puts a probe file with a random name and body in the
   challenge root, asks nginx on 127.0.0.1 port 80 (since 2026-10-11: on each address the
   kept file's port-80 blocks of the name listen on) for it under every name
   the certificate validates, and removes it; ready means every name served it.
   On a ready kept file (with an unchanged challenge file) a certificate is
   issued or renewed without touching the file, and the
   certificate the file names, if any, is served until the owner takes
   CelikPanel's text or updates the certificate lines (`waiting_for_owner`);
   on a kept file that is not ready, issuance stops with a typed refusal
   before anything is requested, and renewal waits for the owner instead of
   failing; a probe nginx does not answer is unknown, never "not ready". The
   alias-certificate path follows the same two paths.
5. Writes preserve mode and owner, refuse symlinks, and one site's failure
   does not fail the others; the start line counts written, unchanged, kept,
   foreign and unreadable separately.
6. Files written by alpha.81 and alpha.82 carry no digest. The migration
   renders each site in memory with the frozen templates of those releases
   and compares: a byte-equal file is adopted, any other file is "unknown
   origin" and is never overwritten. The honest first state after the update
   is "N adopted, M left alone because they differ from every known
   CelikPanel text", and the Panel shows it. (Tenth native record, 2026-10-11,
   planner's decision:) an adopted file is rendered again as this release's
   text and gets the header — it is not the old bytes plus a header; the
   owner's additions could not have been in it, because it was byte-equal to
   CelikPanel's own text. `adopted_from` names the newest release whose text
   matches (alpha.82 when both match). Measured in the tenth native record.
7. An automatic return to an older release loses the protection; the release
   notes say so.
8. (Second step, 2026-10-11; in source, component-tested and mock browser;
   not measured on a real system.) The site's PHP-FPM pool file (kind
   `php_pool`) and its application unit (kind `app_unit`) follow points 1-7.
   The pool is INI, so its header is a `;` comment line
   (`; celikpanel-render v2 sha256=…`); the unit's is
   `# celikpanel-render v2 sha256=…`. Each is classified before every write
   (pool: save, PHP version switch, creation, deletion; unit: hosting change
   and its compensation, removal; both: the page's choices); identical bytes
   are not rewritten and nothing is reloaded for them; a kept file gets
   CelikPanel's text beside it and the operation answers
   `409 SITE_CONFIG_OWNER_EDITED` with `reason` the kind and `detail` the
   state. Writes go through a temporary file and one rename, keep mode, owner
   and group, and refuse a symlink. PHP-FPM has no include for a pool, so the
   owner's directives are supported in place: a pool with CelikPanel's header
   and lines CelikPanel does not render is owner-edited and kept, and no save
   or switch drops them. The unit's owner extension point is its systemd
   drop-in directory (`<unit>.service.d/*.conf`), which CelikPanel never
   writes or removes. No database column holds a pool's process-manager
   values: CelikPanel's pool text takes them from the save, else from its own
   held text beside the file, else from the file's values for those keys,
   else the defaults; the identity lines are always the site's. Adoption: a
   headerless pool byte-equal to the frozen alpha.81/82 form for the site's
   identity and the values it carries, or a headerless unit byte-equal to
   the alpha.81/82 unit for the same request, is adopted (`adopted_from` the
   newest matching release) and written as this release's text at its next
   write; any other is unknown origin. Pools and units are not rendered at
   the Panel's start (no new start-time write); the start line counts vhosts
   only. No schema change: migration 044's `kind` column already names
   `php_pool` and `app_unit`. The Configuration file page lists every file of
   the site with its own actions; the Domains row shows the worst state
   across the files (the vhost first on a tie).
   Limits, stated plainly (2026-10-11): the Panel's two pool calls are bound
   to the Panel's own build, and an Agent that does not have them gives an
   error with nothing written (no fallback to the older pool calls;
   `MigratePHPPool` is gone from the Panel's policy); the unit's two calls
   are bound to the Panel's build the same way (corrected 2026-10-11). Site
   creation writes no pool or unit ledger row: a row begins at the page's
   first read or at the first save, switch or unit change, so a pool nobody
   has read is not in the Domains list. Corrected 2026-10-11 (component-tested
   and mock browser; not measured on a real system): a file the Agent did not
   read (`unknown`) outranks CelikPanel's unchanged text in the worst-state
   rule (every observed problem still outranks it), so the Domains row says a
   configuration file could not be read; a service refusal answers `restore:
   confirmed | unconfirmed`, and unconfirmed (the Agent's "rollback
   incomplete", or no restore fact) says the server administrator checks the
   file on the server instead of saying it was put back. The two adoption bases differ: the pool of alpha.81 listened
   on `/var/run/php/php<v>-fpm-<pool>.sock` owned by `www-data`, alpha.82 on
   this host's socket owned by the web server's account; the unit of alpha.81
   wrote `User=` as asked, alpha.82 the web server's account that exists on
   the host.

Not done until measured natively on Debian 13, Ubuntu 24.04 and Arch: the
audit's §9 cells (owner edit kept and named at start and at every render path;
immutable file does not stop other sites; update, return and forward again;
database restore from before the header; keep-mine then certificate issue;
take-CelikPanel's with its backup; owner include directory survives renewals
and switches; removed file not recreated; pool directives survive). The PHP
pool and the application unit follow in a second step under the same rule
(point 8, in source 2026-10-11; its cells are in set10's harness as sections
m, n and o, not yet run on a guest).
Tenth native record (set10, 2026-10-10, `cd46ca595`, Debian 13, Ubuntu 24.04,
Arch): every cell held but two. Corrected 2026-10-11 (component-tested; not
measured): the owner include directory is created 0755 explicitly (measured
`root:celikpanel 0750` under the Agent's `UMask=0027`), and so is CelikPanel's
own; a locked file (`chattr +i`, EPERM) is answered `unwritable` by the
domain's page, its list row and badge alike, with the system error, the
protection measured read-only, the text CelikPanel wanted to write and "check
again" (the page answered `managed_unchanged` with no reason). The ledger keeps
migration 044's state set (`unreadable` + `write_refused`); no schema change.
New and recreated vhosts are `root:celikpanel 0644`; kept and taken files keep
the owner's mode, owner and group (measured).
Second correction (2026-10-11; component-tested and mock browser; not measured
on a real system): the page's read is the "check again" and records what it
found on a refused replacement's ledger row. The same bytes with no protection
measured: CelikPanel's own text is `managed_unchanged` with the reason
`protection_removed`, and the page offers "Write CelikPanel's text now"
(`POST …/site-config/apply`, both digests, request identity, administrator
only). It writes this one site's held text, keeps no dated copy (the file is
CelikPanel's own earlier text; nothing of the owner's is in it), and an nginx
refusal puts the previous bytes back. Still protected: `unwritable` stays; other
bytes: the file is recorded as it is and never written. One order decides what
the row, the badge and the page show when two facts hold for the same bytes:
unreadable, unwritable, missing, kept (owner-edited, foreign, unknown origin),
then CelikPanel's unchanged text (`services.SiteFileShownState`). An
owner-edited file whose "take" was refused shows both facts, and "take" is
answered `409 SITE_CONFIG_UNWRITABLE` before anything is written while the
protection stands, and a refused "take" leaves no dated copy (the Agent
measures the protection before the copy and removes the copy if the
replacement is refused anyway; vhost and pool tested, the unit shares the
pool's code, set11 cell B4; component-tested; not measured on a real system).
No schema change.
Open in the probe of the second round (2026-10-10), the first answered: (1)
a port-80 block bound to one address was not reached from the loopback —
answered 2026-10-11 (set11 cell A6; component-tested; not measured on a real
system): the probe asks the addresses the kept file's port-80 blocks of each
name listen on (`internal/services/managed_vhost_listen.go`); an address that
is not this server's is unknown and the certificate request goes ahead,
`validation_probe` `not_run`, journal only, no schema change, the 503 stays
for local causes; the rest are still open and none is fixed: a failed
`nginx -t` or reload at the Configuration file page's read is reported as
`challenge_failed`; a missing or unreadable file writes no reason, so a
renewal it stopped waits until the next completed renewal; (fixed 2026-10-11:
the SSL tab says "expired N days ago" instead of negative days); no real
hosting-customer session was
drawn; a ready probe does not show that DNS or the firewall lets the
certificate authority in. The probe has never asked a real nginx.

Corrections from the twelfth native record (set12, 2026-10-11; two findings
measured in the twelfth record, corrected in commit `816b8dd60`, the new code
component-tested; not measured on a real system): a pool or unit the Agent did not answer for is recorded on its
ledger row as an observation (`unknown`, `not_read` or `agent_does_not_report`
with the error class, no digest changed), so the Domains row says it could not
be read, until the next answered read; a row with a known problem keeps it.
After a put-back, a service that was not running before is left alone
(`service: not_running`), and otherwise the service's own check (`php-fpm -t`,
`nginx -t`, `systemd-analyze verify` for a unit) runs on the put-back
configuration first: refused, the service is not reloaded and keeps the
configuration it loaded before (`restore: confirmed`, `service: not_reloaded`,
`config_refused_elsewhere`, the line for an administrator); passed, it is
reloaded; every such answer carries `service_active`. The application unit's
start command no longer depends on a login shell (`/bin/sh -c` with an explicit
`Environment=PATH=` naming the Panel's Node directory; observed: a bare `node`
exited 127 under `/bin/sh -lc` although the PATH line was there, the login
profile resetting it is an inference, and the new unit has not run on a real
system); the earlier releases' unit texts stay frozen for adoption. The PHP
version switch's removal of the source pool and its clean-up still reload
without the check. The page's answer to a choice scrolls into view. No schema
change.

---

## D-030 · The Panel's secure-connection rule covers the Panel's own host name only

*October 10, 2026 (clock date) · Owner decision; in source with a component test; read on the running Panel on three platforms and, as reported, on two installed servers (2026-10-11 note below); the browser's replacement of the old rule not measured*

Over HTTPS the Panel sent `Strict-Transport-Security: max-age=31536000;
includeSubDomains`. A browser that had opened the Panel at a name therefore
refused plain HTTP on every name under that name for a year. Those names are
not the Panel's: the owner may serve them elsewhere, without a certificate, or
not through CelikPanel at all (D-022). Hosted sites never carried
`includeSubDomains` or `preload`; a test already forbade it there. No decision
record covered the Panel's own header.

The owner decided on 2026-10-10 that the rule is limited to the Panel's own
host name and that the change enters v0.1.0-alpha.82. The Panel now sends
`Strict-Transport-Security: max-age=31536000` over HTTPS and nothing over plain
HTTP. `preload` stays out.

What an owner sees: nothing on the Panel itself. A browser replaces the rule it
holds for the Panel's host with the one it reads on its next visit to the
Panel, so the wider rule ends for that browser at that visit; a browser that
does not open the Panel again keeps the old rule until its year runs out, and
the owner can clear it in that browser's own settings. This was not measured in
a browser; it is how the header is specified (RFC 6797, section 8.1).

Not changed: the header's duration, the Panel's other security headers, hosted
sites' headers.

*Note, 2026-10-11 (what has been read since).* (1) The sixth native record
(`deploy/e2e/release-recovery/evidence/set6-20261009/README.md` and
`part-b-headers.md`) read the header from the running Panel on Debian 13,
Ubuntu 24.04 and Arch: the candidate answered exactly `max-age=31536000` on
every HTTPS answer read (pages, assets, public and signed-in API answers,
401/403/404 answers, the preflight), and the published v0.1.0-alpha.81 before
the update answered `max-age=31536000; includeSubDomains`; guest-local reads on
disposable lab guests. (2) After the owner updated the two installed servers on
2026-10-10, an external read of each showed the narrowed header; this is
reported by the planner's own read and is observed on installed servers, not
recorded in a file here (see the entry in `docs/RESILIENCE-CONTRACT.md`,
"Publication of v0.1.0-alpha.82 …"). **Not measured:** a browser replacing the
rule it holds with the narrowed one on its next visit (the paragraph above is
still the header's specification, RFC 6797 section 8.1, not an observation);
a browser that keeps the old rule; a phone or other browser; a third-party
client of the Panel. No decision, code or schema changed with this note.

---

## D-029 · Every state-changing request carries one identity; a replay never runs twice

*October 10, 2026 · Planner decision on the owner's standing direction (D-024: a lost reply never starts a duplicate mutation; D-025 invariant 4); batch 1 in source with component tests, native cell pending*

A real-browser inspection measured that when a connection is reset while a
state-changing request is being sent, Chrome sends the POST again by itself:
one click reached the Panel three times. A read-only inventory of the source at
`7a64bda91` then classified about 115 state-changing routes: 12 are harmful when
they run twice, 7 could not be classified, about 38 leave the state right but
report it wrongly, and about 58 are safe. The subsystems that already carry a
request identity in the body and keep an operation row (component install, mail
profile install, panel certificate, server setup, DNS engine switch, panel
update) were safe.

A second hazard sat under the first. Most handlers passed the connection's
context to the Agent call and to the database writes after it. A reset cancels
that context: the Panel returned while the Agent kept working, so the host was
changed and the Panel never recorded it, and the replay then ran against that
torn first attempt.

**Decision.** One mechanism for every state-changing request that does not
already name itself.

- *Identity.* The header `X-CelikPanel-Request-Id`: 32 lowercase hexadecimal
  characters, the product's existing operation-id format. The web interface's
  one fetch interceptor adds it to every non-GET `/api/` call whose body does
  not already carry `request_id`; one identity per user action, a new click is
  a new identity. It is never sent to another origin.
- *The guard.* Inside the authenticated chain, in front of the router, backed
  by the table `request_identities` (migration 43). A row holds the identity,
  the acting user, the method and route pattern, the SHA-256 of method, path,
  query and body (never the body itself), the status `running`, `done` or
  `interrupted`, the answer's status code and, when it is kept, its content
  type and body, and its creation and expiry times. Rows live 24 hours and are
  removed by the hourly sweep.
- *First arrival.* The row is written as `running`, and the handler runs on a
  context the connection cannot cancel, bounded by the route's own time limit.
  Its answer is stored, then sent. A handler never starts without its row.
- *Replay.* The same identity with the same actor and the same hash is answered
  from the row, byte for byte. While the first arrival is still running the
  replay waits up to 20 seconds for it, then is answered `409
  REQUEST_IN_PROGRESS` with the same identity.
- *Reuse.* The same identity with another body, path, query or actor is `409
  REQUEST_ID_REUSED`; nothing runs and the first answer is not shown.
- *Interrupted.* A row found `running` when the Panel starts, or whose handler
  failed unexpectedly, becomes `interrupted`. Its replay is `409
  REQUEST_OUTCOME_UNKNOWN` with the next step (check the current state); the
  request is never executed again under that identity.
- *Secrets.* An answer that carries a one-time secret, and any answer larger
  than 64 KiB, is not kept: only its status code is. Its replay is `409
  REQUEST_COMPLETED_RESULT_NOT_RETAINED` (the change was made; its one-time
  result was shown only once), or the same code with the reason `failed` when
  the first attempt ended with an error.
- *Not wrapped.* Routes that carry `request_id` in the body and keep an
  operation row; routes that carry a settings version, in this batch.

**Scope of batch 1.** Exactly eight of the harmful routes, each with its
confirmed outcome:

| Route (POST) | Running twice, or cut by a reset | Time limit |
|---|---|---|
| `domains/{id}/backups/restore` | the Agent had no lock: two or three restores extracted into the same document root and imported the same database side by side | 40 min |
| `import/cpanel/apply` | the first import stopped between two steps with the site half imported (the domain created; files, mail, DNS or databases not), and the replay was then refused as "domain already exists" | 2 h |
| `domains/{id}/ssl/letsencrypt` with reissue | every arrival forced another issuance against the certificate authority's duplicate-certificate allowance | 25 min |
| `domains/{id}/backups` | no job key was sent, so the Agent took no job lock and built one archive per arrival | 35 min |
| `database-servers/{id}/admin-account` | a new password per arrival; two arrivals interleaving, or a reset between the engine and the record, left the engine on one password and the Panel holding another | 12 min |
| `vpn/peers` | new keys and a new address per arrival | 10 min |
| `database-servers/{id}/databases` | MariaDB accepts the second `CREATE DATABASE IF NOT EXISTS`; the replay then failed on the existing record and its compensation dropped the database the first request had created and recorded | 15 min |
| `domains/{id}/databases` | a reset between the Agent's create and the Panel's record left a database on the engine that the Panel does not list | 15 min |

Beside the guard: the Agent refuses a second restore of a domain while one is
running, before it reads or writes anything (`409 BACKUP_RESTORE_IN_PROGRESS`),
so two restores cannot interleave even without the header; a manual backup
carries its request identity as the Agent's job key; changes of one database
server's own account run one at a time. The admin-account and VPN peer answers
are never stored; the database route's answer is not stored when it carries a
password minted by that request.

On these eight routes a request without the header is refused with `428
REQUEST_ID_REQUIRED` before the handler: a page opened before the update must
not be able to run them unprotected. On these eight the web interface asks once
more for a lost answer, after a short delay and with the same identity, and
uses that answer. A refusal the Panel itself sent is not a lost answer,
whatever its status. When the second asking brings no answer either, the screen
says that the result is not known and that the answer was asked for again,
reads the state again and keeps its changing controls off until that read
answers. Every other route behaves as before, with or without the header.

**Not covered yet, deliberately.** The other harmful routes found by the
inventory (service and application restart, plans, enrollments); the about 38
routes that leave the state right and report it wrongly; the 7 routes the
inventory could not classify; the version-token routes. The guard is general;
each of these is a later batch with its own verification of the bad outcome.

**Consequences.**

- A page that was open during the update is refused on the eight routes until
  it is reloaded. Release notes say so. A client that is not the web interface
  sends the header itself.
- Leaving or closing the page no longer cancels these eight changes: once
  accepted, a restore, import, issuance, backup or database change runs to its
  end or to its time limit.
- One-time secrets are not retained, so a lost answer that carried one cannot
  be shown again: a VPN peer whose configuration did not arrive is revoked by
  its existing delivery receipt and a new peer is created; a minted database
  password is set again. The screens say so in place. The Panel has no control
  that sets a database user's password yet, so that one is done on the engine.
- The table is not owner data. An older Panel refuses to start on a ledger that
  carries entry 43; rollback is the pre-update snapshot restore, as for every
  earlier migration, and losing the table at restore is harmless: a replay of a
  forgotten identity is then a first arrival.
- A manual backup now reads the manifests of the domain's existing archives to
  find one this job already published, as a scheduled backup always has.

**Evidence state.** Component tests of the guard, of each of the eight routes
through the product's dispatcher with a fake Agent (three sends in a row and
three at once: one effect, the same answer), of the detached context, of the
Agent's restore lock and of the backup job key; web tests of the header, the
second asking and the texts. A real Chrome against a loopback mock that keeps
the guard's contract: with the connection really reset, one click arrived up to
10 times under one identity and each change was made once (resilience contract,
entry of 2026-10-10). Not yet measured: a real browser re-sending a request
against a real Panel, a Panel restart in the middle of one of the eight, and
the real services. Installed servers were not touched; the decision
does not authorise updating them.

---

## D-028 · The fresh paired PowerDNS primary is offered, within the measured envelope

*October 1, 2026 · Planner decision on the owner's standing direction (D-026 addendum: open the gate when row 6 has native evidence)*

Until today the Panel and the Agent refused the first install of PowerDNS
as the paired primary on a server with no DNS engine
(`pdns_primary_switch_paused`), because its V3 journal had no native
recovery evidence. Every acceptance run since 2026-09-30 was made on a
branch that flipped the two gate constants; the main line stayed closed.

**Evidence.** Kill-matrix batches 8r, 9 and 12 (cuts before and after the
first start, with one zone and with zero zones, forward recovery, pre-start
rollback, owner edits held, a parentless deletion resumed after the owner
enrollment, management-disabled reboots) and pair runs 5 and 7 (the whole
product flow on two CelikPanel servers: setup, zone add, record edit, zone
delete with the product's proof after the owner enrollment, re-add, reboot
with the panel off, management return) passed on the acceptance branch with
no harness workaround. The same runs found and closed eleven product defects
along the way; each is in the acceptance register with its evidence.

**Decision.** The two gate constants are `true` on the main line. What is
offered is exactly what was measured: PowerDNS as the paired primary on a
server with no DNS engine, Debian 13 amd64, the measured PowerDNS package
version, enforced by the Agent's host-profile and package-version
preflights. Every other PowerDNS paired-primary manifest stays refused; a
serving BIND source keeps the D-026 refusal
(`bind_source_pdns_switch_unsupported`); nothing changes for BIND or for a
PowerDNS secondary.

**Limits stated.** One run per cell or topology, disposable guests, orderly
reboots, a test-only license build (D-027), a laptop host. The daemon
re-stamp admission, the proof time-out code and the composite owner-edit
code are in source with component tests and did not occur natively. The
step-time bounds of the native proof are single samples. Installed servers
were not touched; the decision does not authorise updating them (the owner
starts every panel update from the panel's own update screen).

**Amendment, October 29, 2026 (owner decision after the Beta-1 VM run).** The
gate pinned the exact measured build (4.9.17-0+deb13u1 and its daemon
digest) so that what is offered is what was measured. On a fresh Debian 13
the distribution's candidate had moved to 4.9.18-0+deb13u1, a security
point release: the wizard offered PowerDNS as the main DNS server and the
DNS step refused it and rolled back. The gate now holds the tested
**series** (major.minor, 4.9) of **Debian's own archive build**, not the
patch. One shared rule decides what the wizard offers, what the review
accepts, what the Agent's preflight installs (`name=version` for the one
candidate), what its post-install check accepts and what the independent
recovery attestation accepts: a version with no epoch and a Debian archive
revision (a backport, a repo.powerdns.com or a vendor build is refused by
version everywhere), both packages at one 4.9 release. Provenance is the
archive check: before the install, every archive APT names for the
candidate must be Debian's own released suite or its security/updates
pocket; an unreadable index is refused. After the install the source can no
longer be read, so the post-install check and recovery rely on the version
rule. The daemon is compared with the digest dpkg recorded for the installed
package (md5sums): an integrity check that finds an on-disk change or
corruption, not provenance. Neither check covers root on the host (who can
change the files and the records together) or a compromised mirror that
serves a validly signed archive. A candidate outside the rule is not
offered, with its reason, and is refused at review. Host profile, topology
and every other limit above are unchanged; a new major or minor release
needs new measurement. Patch releases inside the series are accepted
without a new native run, so a later point release that changes behaviour
is a known limit.

**Amendment, October 30, 2026 (owner decision: "Arch'ta PowerDNS
kullanacağım").** The tested series is held **per package family**. Debian
and Ubuntu keep everything above (Debian's archive build of 4.9, dpkg
md5sums). Arch Linux x86_64 gets its own measured build: `powerdns` 5.1 from
Arch's official `extra` repository only (never the AUR or a third-party
repository), daemon `/usr/bin/pdns_server`, user and group `powerdns`,
`pdns.conf` 0644 root:root. The same one rule decides what the wizard offers,
what the review accepts, what the Agent installs and what its post-install
check and the independent recovery attestation accept: a pacman version with
no epoch, a numeric patch and pkgrel, in 5.1. Provenance is the repository
pacman names for the candidate (`extra`), read from the current databases
before any effect and read again from the refreshed databases under the
package lock immediately before the one `pacman -Su` transaction; nothing is
installed when it is another series or another repository. File identity
comes from pacman's own local database: the daemon and the vendor unit must
equal the SHA-256 the installed package recorded (mtree), so a legitimate
`pacman -Syu` inside 5.1 changes file and record together and is accepted,
like a Debian point release; a changed file is not. The same limits as above
apply (root on the host, a compromised mirror). Journals and state documents
of an Arch tenure carry their own marker
(`pdns-fresh-paired-primary/arch-5.1/v1`); a state must carry its own
journal's marker, and a reader older than this release refuses an Arch
document rather than misreading it. Measured on a lab guest: the 5.1.5
producer's start-up SQL change and the 5.1.5 consumer's member rows are
those 4.9 makes.

On Arch, PowerDNS is installed only as a **first install on a server with no
DNS software**: one server keeping its own DNS, the paired primary, or the
paired secondary (`pdns_arch_setup_only` and the Agent refuse anything else
before any effect: switching an existing DNS server to PowerDNS,
reinstalling, reconfiguring, adopting an owner-installed PowerDNS). Arch is
rolling and the owner runs `pacman -Syu` (CelikPanel never upgrades Arch on
its own). When the candidate leaves 5.1, the wizard stops offering PowerDNS
as the main DNS server with the reason. When an installed PowerDNS leaves its
tested series through the owner's update, PowerDNS keeps answering from its
native configuration (D-022); CelikPanel holds DNS changes into it (they are
refused before any effect with the reason), shows
`engine_series_untested` on the DNS screens with who acts and what next
(D-024), and continues by itself once the installed release is in a tested
series again, for example after a CelikPanel release that names it. The
first-install recovery contract of D-026 is unchanged. Evidence:
[arch-powerdns-20261030](../deploy/e2e/dns-pair-acceptance/evidence/arch-powerdns-20261030/).

**Amendment, December 17, 2026 (owner decision: "betaya girsin, baştan
powerdns ile kurmak istiyorum").** On Ubuntu 26.04 amd64 the first setup
offers PowerDNS as the **own DNS server of one server** (one server keeping
its own DNS, no second server). It is not the fresh paired primary above:
the setup's one-server DNS step runs Server → DNS's own PowerDNS install
(topology standalone, the ordinary install with its install-ownership
receipt, the unit identity check of `internal/pdnsvendor`, no native catalog
marker), the very operation Debian 13's one-server setup runs, and the one
measured on a real Ubuntu 26.04 machine on 17 December 2026 from Server → DNS
(`pdns-server` and `pdns-backend-sqlite3` 5.0.2-1build1, the unit byte-equal
to Debian 13's certified one, a zone with records, a reboot). The setup
offers it when the build the server would install is Ubuntu's own archive
build of the 5.0 series: a version with no epoch, an Ubuntu archive
revision (`1build1`, `1ubuntu0.1`, `0ubuntu0.26.04.1`) and every archive APT
names for it Ubuntu's own (`-proposed`, `-backports`, a PPA or the vendor's
repository are refused, naming the build found). As for Debian 13's
one-server choice, that rule is applied by the setup's catalogue and review
to the Agent's read-only read of the candidate; the install itself takes the
distribution's candidate. As the **main DNS server of a pair**, PowerDNS
stays refused on Ubuntu 26.04 with its own sentence
(`server_setup_pdns_pair_main_untested_system`); Ubuntu 24.04 keeps its
refusal for both and Ubuntu 22.04 and Debian 12 stay refused for every
PowerDNS role. Debian 13 and Arch are unchanged. **Not yet measured:** the
first setup itself choosing PowerDNS on Ubuntu 26.04 (and the APT archive
names its candidate read gives there); it is measured on a real Ubuntu 26.04
machine in the check before the release, and nothing of it is called measured
before then.

---

## D-027 · Acceptance runs use a test-only fixture license; license policy is unchanged

*September 30, 2026 · Owner decision*

Product-flow acceptance on disposable guests must drive the real Panel: setup
wizard, domain screens, both servers running CelikPanel. The Panel refuses
almost every authenticated route until a license is active and re-verifies an
active license against the license service about every minute; the
disposable guests are offline. The owner chose a test-only build over using a
real key on the experiments or skipping the product flow.

**Decision.** A build tag, `acceptance_license`, compiles a seam that accepts
exactly one fixture license labelled "ACCEPTANCE FIXTURE — NOT FOR
PRODUCTION", only on a guest that carries the e2e fixture marker, verified
locally, with every connection attempt to the license service refused and
counted. Ordinary builds compile a stub with no fixture, no alternate
verifier and no environment or file lookup, so an ordinary binary cannot be
switched into acceptance mode at run time; tests prove this from the sources
and from the built binaries. Release packaging refuses any artifact built
with the tag or containing the fixture text. The acceptance archive is
produced only by an explicitly named script and is marked not a release.

This does not change license policy, the verification window, or any
behaviour of a customer build. A run made with the fixture never counts as
evidence about license behaviour. Known limit: the License screen shows state
and expiry only, so on screen the fixture is not distinguishable without a
web change; the API payload, the logs, the evidence and the panel version
are.

*Note (2026-11-14):* "about every minute" above describes the policy of September
2026. Since D-039 a panel in use checks about hourly and one successful check lasts up
to seven days offline; D-047 approves thirty. The fixture itself still re-verifies every
minute (`acceptance_fixture.go`). The rules of this decision are unchanged.

---

## D-026 · DNS engine recovery: refuse the unrecoverable switch, accept same-operation recovery for first installs

*September 29, 2026 · Owner decision on the handoff's item 1 (DNS recovery contract)*

A read-only audit of the source at `e9d1019d` bound every DNS engine mutation
the product can start to one of three states: passed with native evidence,
named gap, or unsupported. One path fell into a fourth, unacceptable state:
switching a **serving BIND** source to a **PowerDNS** target on a standalone
host or a paired secondary was still reachable from the engine card. It wrote
the legacy V1 journal, its only recovery was the Agent's own inverse, the V4
pre-start inverse and its owner CLI had no producer wired to them, and no
native interruption trial existed. The existing gate covered only the paired
primary.

**Decision 1.** The BIND→PowerDNS engine switch is unsupported in this
release, for every topology. Panel preview/commit, server setup and the Agent
RPC refuse it before any mutation with the blocker
`bind_source_pdns_switch_unsupported`, and the screen states the reason, that
BIND keeps serving, and the next action (install PowerDNS on a host without a
DNS engine, or wait for a release that names the switch as supported).
Fresh PowerDNS installs, PowerDNS→BIND switches, PowerDNS adoption and
reconfiguration, BIND reinstall and every installed server are unchanged.
Reopening the gate requires a wired producer, a pre-start and post-start
Agent-independent inverse, and native interruption evidence — not removing the
check.

**Decision 2.** For a first engine install (BIND or PowerDNS, any role) the
prior state is "no DNS engine"; there is no owner data to restore. Recovery
through the Agent on the same operation identity at the next start, with the
read-only status command and the screen naming the owner's next action, is the
accepted contract for this release. An Agent-independent owner CLI is not
required for first installs. What remains for item 1 is evidence, not code:
native interruption cells for fresh standalone PowerDNS, fresh paired
secondary (BIND and PowerDNS), and the post-start cut on fresh BIND.

**Addendum, same day.** Native cells found two product defects that
component tests had not (a first-install rollback and the V2 BIND switch
inverse both rejected a target that had never started) and one recovery dead
end (owner inverse commands refused the Agent's own deliberate release).
All three were fixed and re-run natively. The owner chose to run the
post-stop PowerDNS→BIND cells before closing; they passed, and roadmap item 1
is closed with the limits named in the
[acceptance register](DNS-RECOVERY-ACCEPTANCE.md). For a released job the
owner command does not rewrite the finished ledger entry; what the owner is
shown is computed at read time. Closing item 1 does not close P0.4.

Decision 1 narrows promised scope and is stated in release notes as an
explicit unsupported operation, not silently. Neither decision changes an
installed server, the license policy, owner-operated recovery or user-only
installed-panel updates.

---

## D-025 · Resilience is a core contract, not an incident patch

*September 14, 2026 · Owner-requested constitutional audit; required direction, implementation open*

The owner requested examination of the system's constitution after repeated
Frankfurt failures. The source audit found coupled failure boundaries, ambiguous
evidence roles, incompatible artifact readers and recovery dependent on the
candidate it must recover. Similar failures had already been documented on
August 26. A passing reproducer did not establish whole-lifecycle reliability.

**Direction.** Preserve the Panel/Agent privilege split, while separating normal
mutation authority, state observation and recovery availability. Stop unsafe
actions at their affected boundary; preserve working native services and a narrow
authenticated recovery path within the supported host fault model. Unknown status
must not become false license expiry, missing service or completed work.

Every durable artifact needs one versioned producer/reader/restore contract.
Every mutation, including metadata normalization, needs read-only discovery,
explicit durable checkpoints, bounded continuation/compensation and terminal
proof. Recovery must be able to outlive ordinary Agent and candidate startup.
A separately versioned minimal executor and manifest protocol are proposed;
existing exact retained-release rollback rules continue until that replacement
is implemented and verified. No unrestricted shell or AI-based evidence repair.

The [resilience contract](RESILIENCE-CONTRACT.md) contains source evidence,
invariants, the open P0 acceptance register and implementation sequence. The
[constitution](../ROADMAP.md) now makes survival, truthful state and fault evidence
mandatory. PR review must name affected contracts, migration/recovery behavior
and exact test evidence. Full support requires disposable native upgrade and
automatic-restore drills, including failure during recovery itself. An emergency
incident correction may ship with explicit scope and limitations; it does not
close the architectural work or justify unrelated feature expansion.

This decision changes no installed server and does not implement the new
executor, recovery UI, schema split or independent workload renewal. Alpha80 is a
scoped BIND/recovery correction. D-021, D-022, D-024, owner-operated recovery and
user-only installed-panel updates remain binding. Older one-binary, only-panel
and historical bootstrap wording cannot override these boundaries.

---

## D-024 · Every operation explains the current state and next action

*September 13, 2026 · User-approved requirement; product-wide implementation and audit incomplete*

Progress, waiting, failure and recovery guidance apply to every managed program,
service, runtime and integration. The user must see the current reason, who needs
to act, the concrete next action and how the operation will resume before a long
list of steps. DNS topology, license, credentials, permissions and provider access
are examples of dependencies that require specific guidance, not silent waiting.

Separate verified failures, unmet prerequisites and unknown results. Preserve
known failures while checking their outcome, retain the accepted plan and exact
operation identity, never expose secrets and never start a duplicate mutation
because a page refreshed or a reply was lost. Every supported adapter must supply
stable state/error codes and actionable translated messages for its own cases.

The current source work provides setup DNS role context, panel-license guidance
and generic service-error handling. Third-party license adapters and an exhaustive
review of all operation screens are not implemented by this decision. The
[operation guidance contract](OPERATION-GUIDANCE.md) defines acceptance and limits.
D-021 and D-022 remain binding; installed panels are still updated only by the user.

---

## D-022 · Owner-controlled infrastructure independent of CelikPanel

*September 12, 2026 · User-approved requirement; first audit recorded, removal not certified*

CelikPanel is an operator acting for the server owner. Owners must be able to
configure and operate services without it and remove it while retaining workloads.
Service operation must not depend on panel availability, licensing, or retaining
its management agent. Native configuration and standard protocols must support
independent DNS, websites, mail, databases, scheduled jobs and certificate renewal.

Removing management software must preserve service packages, data, identities,
configuration and necessary renewal/scheduling mechanisms. Audit existing
dependencies and separate them safely before claiming removal is supported.
Direct owner administration must be accommodated: detect configuration conflicts
and reconcile explicitly rather than silently overwrite owner changes.

Standard primary/secondary DNS transfer must be configurable through the panel
without requiring a remote CelikPanel or its HTTPS endpoint. Remote record
creation/editing is a separate optional authorized automation feature. The current
central publication connector is an implementation choice, not a DNS prerequisite.
Preserve installed configurations when evolving this architecture.

This direction does not authorize assistant-side live changes, panel removal or
installed-panel updates. The user-only update rule remains binding.

[Source implementation and remaining dependencies](OWNER-INDEPENDENCE.md).

*Amendment (2026-10-26, alpha.110 candidate):* webmail runs on its own address
served by the server's own nginx and PHP-FPM, its certificate renewed by the
operating system's certbot timer; it answers while the panel is stopped (D-038,
amendment of 2026-10-26).

---

## D-021 · Purpose-led, resumable server setup with explicit DNS ownership

*September 10, 2026 · Approved direction; [working-tree implementation status](SERVER-SETUP-STATUS.md)*

**Decision.** A confirmed new server enters an administrator-only setup guide
following license activation. Incomplete setup resumes; prepared servers return
to the Dashboard. Licensing, setup history and current health are independent.
Web hosting is the recommended default, with mail explicitly selected rather
than installed automatically. Other purposes cover web-and-mail hosting,
application servers and DNS infrastructure.

Hosting chooses local DNS, an authorized existing CelikPanel DNS infrastructure,
or externally managed DNS with verifiable manual records and optional API
automation. This supersedes D-009's blanket requirement for a local DNS engine.
It does not relax local DNS ownership, topology or recovery invariants, and it
must not be implemented by merely deleting current guards. Existing DNS ownership
is preserved until an explicit supported migration.

Initial public setup requires a panel FQDN with trusted renewable HTTPS and a
firewall policy that preserves management access. Further readiness gates apply
to the corresponding feature. The user reviews and starts a concrete, durable
plan; read-only discovery performs no configuration changes. Existing workloads
are preserved. Installed-panel updates remain user-initiated inside the panel.

**September 11 follow-up (source implementation).** On first use, fresh and
unassessed legacy administrators explicitly choose guided or manual setup.
The server remembers manual mode and offers re-entry under Settings → Server
setup. This changes navigation only: readiness, license enforcement, persisted
drafts and active-operation recovery remain independent. See
[guidance preference](SERVER-SETUP-GUIDANCE.md).

**September 11 customization follow-up (Alpha67 release source).** Profiles can be
customized and an explicit Custom setup choice keeps component selection inside
the wizard. Dependencies and conflicts use the managed-service policy; clearing
a selection never removes an installed service. The final review and readiness
checks follow the selected components. See [scope and local
evidence](SERVER-SETUP-CUSTOMIZATION.md).

**Scope and proof.** The approved sequence, current implementation gaps,
acceptance cases and implementation order are in
[Guided server setup](SERVER-SETUP-PLAN.md). This decision records product intent,
not a claim that the new wizard or external DNS mode is already available.

*Note of 2026-10-16 (clock date): applied in the v0.1.0-alpha.87 candidate (not
published).* No new decision is recorded for that candidate; the text above is
unchanged. A completed setup can now be extended
(`POST /api/v1/setup/extend`): the wizard reopens with the completed values,
the review says what changes, what is installed and what is kept, and the run
is the existing reviewed runner. This applies the decision's own rules:

- **Existing workloads are preserved.** An extension installs and configures
  only what is added; it never removes, stops or replaces an installed
  component (the customization rule that clearing a selection never removes an
  installed service holds for an extension), and "Stop extending" restores the
  completed draft without removing anything a partly run extension installed.
- **Setup history and current health stay independent.** An extension keeps the
  completion record (`completed_at`) and is not required, so a prepared server
  is never routed back into setup; the Dashboard says that the server is being
  extended and keeps working.
- **Mail is explicitly selected, with setup's checks.** On a server whose setup
  has finished, adding a mail profile from the Components page reuses setup: the
  profile is added to an extension and goes through setup's review and steps
  (public DNS of the mail host name, trusted certificate and renewal, reverse
  DNS, port 25). A server without a finished setup keeps the direct install,
  which says that it ends with a temporary self-signed certificate.
- **DNS ownership is not changed.** On the secondary of a DNS pair the panel
  says that the mail host name's record is made on the primary or at the DNS
  provider and shows the exact record; it creates none. Whether the primary
  should publish a peer's records itself, an editor for the infrastructure zone
  and automatic transfer of host records over the remote DNS connection were
  three open owner decisions (OPERATION-GUIDANCE, entry of 2026-10-16). The
  owner decided all three the same day ("as proposed"): the primary's plan
  can carry the peer's mail host name, the infrastructure zone is a DNS-only
  entry of Domains with the existing editor, and the secondary asks the
  primary for its host records over the authorized connection, with manual
  entry still possible; replication stays the native zone transfer (D-022).
  In source on branch `feat/alpha91-second-server-part2`, not measured
  natively by the owner's instruction (OPERATION-GUIDANCE, part 2).

Status of the note: in source with component tests and a mock browser (batch
16); measured in a lab with its own DNS and ACME in the native records set18
(at `5d54aba1e`, where the extension opened on the completed run, D1) and
set18b (at `6b363ac46`, D1 observed fixed, the extension reached ready) under
`deploy/e2e/release-recovery/evidence/`; Debian 13 only; nothing measured on an
installed server. The [alpha.87 release notes](RELEASE-NOTES-v0.1.0-alpha.87.md)
say which check rests on which code. No P0 item is closed or advanced.

### Amendment (2026-10-23): the administrator's email stays mandatory and is checked when the administrator is created

*Owner decisions of 2026-10-23; in source for the v0.1.0-alpha.102 candidate (not
published); nothing measured on an installed server*

Why. Since alpha.99 an open item said that the setup plan's contact-email blocker
applies to every plan. The owner decided: "iletişim epostası zorunlu olarak
gerekiyor ise zorunlu olmalı. kurulumda eposta belirtiyoruz" (if the contact email
is genuinely required it must be mandatory; an email is already given during
installation). It is genuinely required: initial public setup requires trusted
renewable HTTPS for the panel's name (above), so the first setup always requests
the panel's certificate, and the certificate authority takes the administrator's
address as its contact. The only plan without a certificate step is one for a
server that already has a valid certificate, and then the address is already on
file. The blocker therefore stays for every plan. The owner then approved ("ok.
yap") checking the address where it is first given, so that a typo is caught at
install time and not later on the Server setup screen.

Decision.

- **One rule.** The installer checks the first administrator's email with the
  validator the setup plan, the panel certificate request and the own-email change
  already use (`mutationpayload.CanonicalContactEmail`): printable ASCII, exactly
  one `@`, a local part of at most 64 bytes, a fully qualified domain name (not
  `localhost`, not an IP address, no trailing dot) and at most 254 bytes in all.
  `ali`, `ali@`, `@x.com`, `a b@x.com` and `ali@localhost` are refused.
- **Interactive prompt.** On a refused address the installer prints "That is not a
  valid email address (example: you@example.com). The certificate authority needs
  it as a contact. Please try again. / Bu geçerli bir e-posta adresi değil (örnek:
  siz@ornek.com). Sertifika yetkilisi bunu iletişim adresi olarak ister. Lütfen
  yeniden deneyin." and asks again. The typed value is never printed. The prompt
  still comes where it always came, after the packages are installed; it asks
  again rather than stopping, so a typo there does not stop the installation.
- **Credentials file.** A file given with `CELIKPANEL_ADMIN_CREDENTIALS_FILE` is
  checked by the candidate panel's validate-only mode before anything is
  installed, as before; that check now applies the same rule. The installer then
  says that the input file was left untouched and nothing was installed, and what
  to correct: a username the panel accepts, a real email address such as
  you@example.com (the certificate authority needs it as a contact) and a password
  of at least 8 characters. The panel's own refusal names the email field and
  never a value. The signed entry script's own form check is unchanged; the
  downloaded panel remains the authority.
- **Stored form.** The address is stored in the validator's canonical form (the
  domain in lower case), as the own-email change stores it.
- **The existing-administrator path.** Running the create-administrator command
  again for an existing user name is held to the same rule; a refused address
  changes neither the address nor the password.
- **Existing installations are unaffected.** No migration and no re-validation of
  stored addresses. An older invalid address is still caught by the Server setup
  blocker, whose "Open My account" link leads to the own-email change.
- **No other path makes an administrator.** The account API refuses to create or
  manage administrator-role accounts; team members are customer-role additional
  users and cannot open server setup; a control-plane restore brings the
  archive's administrators unchanged; demo mode's accounts are demo-only. The
  team-member address check is therefore not changed.

Not changed. The certificate authority may still refuse an address at a domain
that is not public (`.test`, `.invalid`, `example.com`): the panel checks the form
and the authority judges the domain. This closes the limit recorded with D-037's
alpha.99 amendment that the create-administrator command did not check the
address; it does in source for alpha.102.

Upcoming acceptance, not a claim. At Beta 1 the owner will wipe and reinstall both
servers for a clean first-install test; that run is where this check will first be
seen on a real installation. Installed panels are still updated only by their
owners from the panel's own update screen.


### Amendment (2026-10-26): the main domain is the setup's zone, and the wizard says what this release cannot do

*Owner-approved setup wizard v2, phase 1; in source for the v0.1.0-alpha.111
candidate (not published); nothing measured on an installed server*

The owner approved the redesigned wizard on 2026-10-26 ([Guided server
setup](SERVER-SETUP-PLAN.md), entry of that date). Two product rules change:

- **The main domain is the explicit intent for the infrastructure zone.** It
  is asked once, first. When this server is the local main DNS server, the
  setup prepares that zone's server-address records (the review shows them);
  the earlier unticked "prepare these records here" option is gone. A backup
  DNS server and an external or remote DNS home prepare no zone. The rule
  that setup never creates a tenant, website, mailbox, MX, SPF or apex record
  is unchanged.
- **The wizard's component list comes from the catalogue.** Every catalogue
  component appears with what the wizard does with it; one it cannot install
  through setup says why and where it is installed instead.

The release also states its limits on screen: one server cannot keep its own
DNS yet, and with two servers the second server's IP address is still typed.
Existing DNS ownership, topology and recovery invariants are unchanged.


### Amendment (2026-10-28): setup writes the records the owner imports and the main domain's mail records

*Owner-approved setup wizard v2, phase 2; in source for the v0.1.0-alpha.112
candidate (not published); nothing measured on an installed server*

The earlier rule that setup never creates an apex, `www`, MX, SPF or DMARC
record changes for the main domain only, and only by the owner's explicit
choices in the wizard: the existing public records the owner imports are
written into the main domain's zone, and with email its MX, SPF, DMARC and
DKIM are written. MX never moves without the owner (an imported old MX stays
until the owner chooses "now"), SPF is merged, an old DMARC is kept unless
replaced. These are the owner's records (editable in Domains); setup's own
server addresses stay locked. Setup still creates no tenant, website or
mailbox. Reverse DNS stays the server provider's: setup shows the exact rows
for IPv4 and, when present, IPv6, and keeps a wrong or missing PTR as an open
task it does not wait for (owner decision 2026-10-28; mail works without it but
may be marked as spam). This changes the earlier final check, which waited
for the IPv4 reverse DNS; a wrong mail name or address still blocks.

### Amendment (2026-10-28): the second server joins by code; one server may keep its own DNS

*Owner-approved setup wizard v2, phase 4 (Q1, Q4, Q5, Q7 of the 2026-10-26
plan); in source for the v0.1.0-alpha.114 candidate (not published); nothing
measured on an installed server*

The earlier limits stated on screen are gone. One server may keep its own DNS
as a standalone server (both nameserver names on it; no claim that a backup
can be added later for BIND). With two servers the second server's address is
never typed: it joins the first by a single-use code carrying the first
panel's key fingerprint and a secret, and its names, address and main-domain
mail choice come over that link and are bound to the first server's
execution once. The join is the main administrator's consent to the second
server's names and publishing connection (Q5). Either server may be the main
DNS server (Q1, Option A): the first then installs no DNS software until the
second joined and hands its prepared list over. ns1 is the main DNS server at
setup time (Q2). The DNS pair is still the native primary/secondary transfer;
the link only carries setup answers and the backup's records, and no hosted
workload depends on it. Existing DNS ownership, topology and recovery
invariants are unchanged; no schema change.

---

## D-020 · Managed-server support follows proven capabilities, not distribution names

*August 11, 2026*

**Decision.** The CelikPanel Agent targets managed Linux servers only. Platform
selection is based on proven host capabilities, not an allowlist of distribution
names, versions, or codenames. The current package adapters are `apt`, `dnf`, and
`pacman`; a narrow layout override exists only where a package, repository,
service, security policy, or path genuinely differs.

**Detection and trust boundary.** `ID`, `ID_LIKE`, and `VERSION_ID` from
`/etc/os-release` are parsed as inert metadata and never sourced. A single
unambiguous `ID`/`ID_LIKE` family hint may choose which complete toolchain to
verify, so an unrelated package manager installed by an operator cannot redirect
bootstrap. With no usable hint, or with conflicting hints, exactly one complete
trusted toolchain must exist. APT means the fixed `apt-get` + `apt-cache` +
`dpkg-query` set, pacman means fixed `pacman`, and DNF means fixed `dnf` + `rpm`.
Fixed `systemctl` and `timeout` are always required, together with a root-owned,
non-writable `/run/systemd` chain, a direct root:root `/run/systemd/private` Unix
socket (owner-only writable, or the plain 0777 that systemd before v252 creates,
as on Ubuntu 22.04; systemd itself refuses every non-root peer of that socket),
and a bounded `systemctl is-system-running` proof of `running` or `degraded`.
Every present candidate tool, its target, and its directory chain must satisfy
the root-owned, non-writable fixed-path contract. Missing, incomplete, ambiguous,
symbolic outside a pinned vendor alternative, unsafe, or non-live capabilities
fail before mutation. Names and versions therefore describe the host; verified
capabilities authorize the adapter.

**Certification boundary.** Selecting a package adapter is not a blanket feature
claim. The UI exposes only capabilities whose package, path, security-policy,
lifecycle, and readiness recipes prove their own preconditions. A distribution
may use any name or version and reuse a proven adapter; an unsupported package
ecosystem or an unproven feature remains blocked because the required capability
proof is missing, not because the distribution label is absent from a list.

**Current DNF preview gate.** The test-covered DNF transaction, RPM inventory,
host-identity, and external-package-lock primitives may be developed and tested
before any DNF capability is exposed. Every host whose verified toolchain selects
DNF still stops before its first bootstrap mutation because the
SELinux-Enforcing panel/agent lifecycle is not implemented. This blocker follows
the missing security capability, independent of distribution name or version.
The same live SELinux probe runs before every APT or pacman bootstrap and
rollback mutation. Those adapters proceed only when SELinux is inactive; an
active permissive or enforcing state fails closed until its label lifecycle is
implemented. Package-manager capability never implies a security-policy
capability.

**Default-deny exact-method prefilter.** For every DNF preview host, the panel
carries the complete verified host identity into a prefilter keyed by the exact
Agent RPC method immediately before the sole raw dispatcher. This is a
fail-closed foundation, explicitly not an activation surface, and exact method
plus host identity is insufficient to authorize a parameterized RPC: the same
method can carry different service, package, or target arguments. No DNF grant
entry may be added until the RPC arguments are bound to the durable lease's
exact `Kind`, `Target`, and `PackageName`, and that complete lifecycle has
passed live-machine end-to-end certification. The DNF grant set remains empty,
so every DNF host mutation remains denied. Detection, identity
resolution, cross-compilation, and smoke coverage are neither a support claim
nor a capability claim.

**Out of scope.** A package ecosystem without an implemented adapter does not
become supported by imitating APT, DNF, or pacman. Proven demand may add distinct
adapters later. Linux distributions are never rejected merely for their name;
they fail closed when no unique complete trusted toolchain and feature-specific
layout/security proof exists. Windows and FreeBSD are not managed-server targets.
`!linux` files preserve build portability and a no-mutation, fail-closed contract
only; they do not promise product support.

**Install-source policy is unchanged.** A package adapter enforces D-018:
system services are distro packages installed through `apt`/`dnf`/`pacman`,
while portable applications and runtimes use verified official releases. A
truly necessary source build happens in central CI, not on a customer's
server, and is distributed as a signed native package for that ecosystem. Security
updates, file ownership, uninstall, and rollback therefore remain integrated
with the package manager as capability coverage grows.

**Why.** One installer copied per distribution multiplies code while dividing
quality. Building everything from source only unifies binary production; it
does not unify systemd/SELinux/AppArmor, users, paths, firewall, or update
integration. A package-capability adapter is the correct reuse boundary.

---

## D-019 · The panel does not scare: every management page carries its own help; empty pages are forbidden

*25 July 2026*

**Decision.** The operator asked for it directly: user-friendly, reassuring
pages with a help button that explains the page itself. Three rules are
permanent:

1. **Every management page has a Help button.** It comes from the single
   shell (ServiceShell), so nobody writing a new page has to remember help
   separately. Content has three sections: *What is this?* (2-3 plain
   sentences), *Tips* (practical panel-first tasks), *Something looks
   wrong?* (symptom → fix). The language is deliberately non-technical:
   "background process", "databases have no trash bin", "reading is always
   safe".
2. **Help content is CONTENT, not chrome.** It is not smeared over hundreds
   of `help.x.tip3` i18n keys; both locales sit side by side in one entry
   per component (`web/src/help/serviceHelp.ts`), so updating one language
   and silently forgetting the other is structurally impossible. A component
   without a specific entry gets its kind's generic one — a page without
   help cannot exist.
3. **Empty management pages are forbidden.** The panel already knows a
   component's status, unit, versions, packages, ports, config files and
   journal; a "coming soon" page is a refusal to show what is known. The
   derived panels (ComponentPanels) are every page's floor; specialised
   pages build ON TOP of it, never instead of it.

**Why.** A page that scares goes unused, and an unused panel is untrusted.
The help button must be there at exactly the moment a page frightens its
reader — so it shows on not-installed, failed and half-configured services
too. Hand-written page lists (the nine-page switch) rotted the same way the
scanner's hand-written unit list did; the derived floor closes that class.

---

## D-018 · The install source is fixed by kind: system service = distro package, app/runtime = official release, Docker is not the base

*July 24, 2026*

**Decision.** The operator asked: "wouldn't it be better to always pull from
git and build for our system, or use Docker?" The answer is not "one method
for everything" — chaos comes from having no rule, not from this one. The
source is chosen by the item's KIND, and each kind's rule is fixed:

1. **System service** (nginx, PostgreSQL, MariaDB, Postfix, Dovecot, Redis…)
   → the **distro's package repo** (apt/pacman/dnf). Why: the distro's
   security team owns the patching (`apt upgrade` fixes it); systemd
   integration and config paths come ready. Building from source puts CVE
   tracking on us; Dockerizing breaks start/stop/status-read over systemd.
2. **Runtime + portable app** (Node.js, Roundcube, later Python/Ruby, webmail
   alternatives) → the **vendor's official release** (download + verify a
   pinned SHA-256 + unpack). Why: the distro freezes one version, we want
   many + current; and the distro package is distro-specific (live proof in
   Roundcube: apt `roundcube` / pacman `roundcubemail` differ in layout →
   worked on Debian, not Arch). The official release is one path on every
   Linux (D-004). This is NOT "pull from git + build" but "signed/frozen
   release" — none of the composer/build-step fragility.
3. **Docker is NOT the base.** The shared-hosting model runs in-system
   directly (nginx vhost + per-site FPM pool); 100 sites = 100 containers of
   waste + port/network/volume chaos + loss of systemd integration. Docker
   may later be a KIND (a project type for a customer's own container, or a
   store option for an isolated/heavy stack) but never the substrate — in
   Plesk too it is an add-on, not the model.
4. **Building from source**: only when genuinely required (not in the distro
   AND no official binary — rare); then build tools are installed
   temporarily and removed after (clean-server).

**Honest limit (proven in the same slice).** The "one path on every Linux"
ideal is not free: even a portable tarball touches distro reality in its
SUB-dependencies — Roundcube's SQLite needed PHP's pdo_sqlite (a separate
package on each distro, and on Arch manually enabled), the FPM socket path
differed, the nginx conf layout was Debian-only (A10). The right architecture
is not pure but HYBRID: a portable body + distro-aware sub-details (package
name, socket path, extension enable) — and that distro-specific truth lives
in the agent; the panel/catalog knows no distro.

**Rejected alternatives.**
- **Build everything from source:** most things (PHP/scripts) don't compile;
  taking on CVE-patching for system services; build tools clutter the "clean
  server".
- **Put everything in Docker:** clashes with shared-hosting DNA; every
  systemd-based mechanism (status read, start/stop) breaks.
- **Install everything via distro package:** single-version prison for
  runtimes; distro-specific layout for portable apps (the Roundcube trap).
- **"Decide case by case" (no written rule):** the same debate on every new
  item; plus a class-slip risk (packaging an app like a system service).

---

## D-017 · Offering is universal: everything choosable — component, version, integration, product — flows through the chain in one offering-ID space

*July 24, 2026*

**Decision.** The operator's sentence reads like a statute: *"when a customer
picks an SSL provider, or a reseller decides which SSL providers their
customers may pick, they in fact move within the options WE offer them."*

1. **The chain's subject generalizes.** D-014's `installed ⊇ offered ⊇ used`
   applies not only to installed components but to EVERYTHING choosable —
   including integrations that install nothing on the server (SSL CAs;
   later Cloudflare, backup targets). To a customer, "which CA" is an
   offering exactly like "which PHP version".
2. **One offering-ID space.** Every offerable item carries a canonical id:
   `component:<id>` (whole) · `component:<id>:<version>` (D-014: the unit
   is the version) · `integration:acme:<id>` · `product:<id>` (D-012's
   `subscription_entitlements.product_id` is this space's first resident).
   There is NO separate table/model per offering type — that would be the
   "two owners of one fact" disease at the offering layer.
3. **Three layers, three questions; effective set = intersection.**
   *Available* (admin): installed components + registry entries left ON
   server-wide — the admin must be able to disable a CA panel-wide.
   *Offered* (reseller): plan contents — D-014's "missing link" is born
   here as `plan_offerings` (plan ↔ offering-id).
   *Used* (customer): the choice at use time (version per site, CA per
   certificate).
4. **One enforcement pattern at every chooser.** Listing endpoints (ssl
   providers, php versions, node versions…) filter to the caller's
   effective set; acting endpoints re-verify server-side and refuse with a
   coded error (the `NOT_OFFERED` family). The UI draws only what is
   offered — the general form of D-012 #7 ("visibility follows the right").
5. **Generous by default, narrowing deliberate.** A plan that declares no
   restriction offers everything (today's behavior, unchanged). The
   mechanism breaks nothing retroactively; a reseller narrows WHEN they
   choose to — D-014's "right to simplify" made real.
6. **Timing honesty.** The full mechanism ships with the v0.3 tenant/plan
   slice (a behaviorless skeleton without a plan UI would be theater). The
   one obligation effective today: every NEW chooser endpoint is written to
   this pattern, and offering ids are named canonically from now on.

**Why.** Three choosers were born in two days (PHP version, Node version,
SSL CA) and all three had no answer to "who narrows this list?". The
operator saw the answer must be the SAME for all three. Three separate
narrowing mechanisms would mean maintaining three authorization models.

**Rejected alternatives.**
- **Keeping integrations outside the chain** ("nothing gets installed"): to
  the customer a CA pick is an offering; excluding it births a second
  authorization model.
- **A table per offering type:** one space, one offering ledger; the D-012
  lesson.
- **Full implementation now:** a skeleton that changes no behavior while
  the plan UI does not exist — a recorded decision beats half-built code.

---

## D-016 · The page is named Components; the glossary is pinned; the service definition is refined

*July 23, 2026 — 5-consultant panel (market, TR-UX, information architecture, devil's advocate, global/localization) + judge synthesis; operator approved*

**Decision.**
1. **The page is renamed NOW:** EN **Components** · TR **Bileşenler**. The
   `/services` route stays. Four of five consultants independently concluded
   the current name is already false (industry-wide, Services = daemons; the
   page holds PHP, phpMyAdmin, nftables) and the rename cost only grows as
   users and docs accumulate.
2. **Glossary** (the store is born into these words; the umbrella is never
   re-litigated): umbrella **component/bileşen** · kinds: **Service/Servis** ·
   **Runtime/Çalışma Ortamı** (short badge form "Ortam") · **Tool/Araç** ·
   future **Module/Modül**, **Task/Görev**, **Integration/Entegrasyon** ·
   store: EN **Store**, TR **Mağaza** (page title "Bileşen Mağazası").
   "Service" lives on as the default kind filter — support language ("restart
   the service") keeps working.
3. **The service definition is refined** (the operator's "start/stop-able =
   service" test is directionally right, not literal): *a service is a
   component that owns a resident process whose being down is an incident in
   itself.* Two counterexamples from our own catalog: nftables accepts
   start/stop via a oneshot unit yet leaves no resident process (correctly a
   tool; oneshots deserve an "applied/not applied" state, never a running
   dot), and php-fpm ships real daemons yet is a runtime because its primary
   job is per-site version choice. "Has a controllable unit" is an ORTHOGONAL
   capability, not a kind: start/stop buttons draw from that capability on
   any row, including inside the version drawer.
4. **Recorded dissent** (the global consultant, stated fairly): no major
   panel uses "Components" in its nav (cPanel's umbrella is "Software",
   aaPanel's is "App Store"); Components is the most abstract candidate for
   ESL-heavy growth markets and collides with Joomla's
   Components/Modules/Plugins. Its alternative was "Software". The judge
   rejected it because "Software" goes false on a known schedule — the day
   the integration kind (a Cloudflare connection, not software on the
   server) is born, the exact disease that broke "Services" — and it offers
   no countable row/doc noun. IF findability or ticket-language problems
   surface, the fallback candidate is Software; this sentence exists for
   that day.

**Why now.** The item count only grows (module/task/integration are mapped,
the store is coming); letting habit and docs pile onto a wrong name does
nothing but make the correction day more expensive. That was the devil's
advocate's own collapse condition: "I concede once non-service rows
multiply" — the roadmap promises exactly that.

*Amendment (2026-11-04, alpha.120 candidate):* the address follows the name.
The screen route is `/components` and `/components/<id>`; the old
`/services` and `/services/<id>` addresses (bookmarks, outside links, guidance
links and stored Store paths of earlier releases) are replaced client-side by
the same address under `/components`, path tail, query and hash kept. The API
paths (`/api/v1/service/...`, `/api/v1/managed-services`) do not change.

---

## D-015 · An extension is a package, a kind is a nature: the store grants but never installs, the core catalog's boundary is responsibility not price, and the kind list is open

*July 23, 2026*

**Decision.** Six linked decisions, prompted by the operator's car analogy
(standard vs optional equipment, engine swap) and the consultant's breakdown
of the Plesk/cPanel extension world:

1. **The two axes are final and never mix.** An *item/extension* is the unit
   of acquisition and distribution (free/paid, first/third party — D-012's
   axis). A *kind* is the mechanical nature of what gets installed
   (service/runtime/tool — D-010's axis). The consultant's summary IS the
   model: *"extensions usually manage services; they are not services
   themselves."* One extension may bring 0..N parts (Plesk Email Security:
   one extension → manages postfix+dovecot+clamav); every part shows up
   under ITS OWN kind — the extension itself is not a kind.
2. **The store grants, it never installs.** Purchase / license key / seat
   pool live in the store; an acquired item appears in the Services
   catalogue and is installed from there. The catalogue is the single
   install address — a second Install button would repeat the two-address
   mistake B3b just deleted (AdminNodeInstall).
3. **The core-catalogue/store boundary is RESPONSIBILITY, not price.** The
   core catalogue is the small curated set the panel vouches for (package
   names on both distro families, firewall ports, uninstall, tests — all
   our debt). Rarely-used FREE items (a niche database, say) would mean
   bloat plus a warranty we cannot honor — they come through the store
   too. (This corrects the Jul 22 statement "free items never enter the
   store": the criterion is the warranty boundary, not the price tag.)
4. **The kind list is open, but a kind is born with its FIRST item.** Three
   kinds carry three real item families today. The remaining shapes in the
   consultant's breakdown map cleanly and join as explicit kinds when their
   day comes: *module* (lives inside a host service, no unit of its own —
   ModSecurity, Brotli; needs a "host service" field) · *task/timer* (runs
   and exits — backups, certificate renewal) · *integration* (nothing
   installed on the server; its state is "connected?", its secret a sealed
   API key — Cloudflare, S3 backup targets, UptimeRobot). An *agent* is NOT
   a separate kind: mechanically it is a service (you start/stop the
   Imunify/Acronis agent); the difference is commercial.
5. **A compiled language needs nothing installed.** Go/Rust "support"
   cannot be a catalogue item because the multiplication test (D-011) says
   N: the runtime ships INSIDE the customer's binary. App mode (reverse
   proxy + unit) already runs any binary today — Go/Rust support exists in
   fact, no row needed. Interpreted languages (Python, Ruby) are Node's
   class: runtime items when their day comes. (If "pull from Git + build
   on server" ever ships, the toolchain becomes a *tool* item — if.)
6. **Two pages, two questions.** Services (possibly renamed "Components"
   later) = "what is on my server and how is it doing?" Store = "what can
   I acquire, from whom, under which right?" The same product may appear
   on both; that is two moments, not a contradiction.

**Why.** The operator stress-tested the model with three concrete questions
(where do rare-free items go; what about Go/Rust; the consultant counts 7
working shapes) and the model answered all three with its existing axes —
only the core/store boundary had been justified wrongly (price instead of
responsibility). The consultant's "verify on a real server" section
(list-unit-files, ss -lntup) is exactly what the scan already does —
recorded as external validation.

**Addendum (Jul 24 — on the operator's boundary-keeping): the core's measure.**
The operator asked: "wasn't everything except vital services supposed to sit
in the store first and enter the catalog on demand? won't hundreds of
programs in Components be chaos?" They remember correctly, and the boundary
now gets a number:
- **Core = one default + 1-2 named alternatives per role.** (web:
  nginx+Apache · DNS: PowerDNS+BIND · SMTP: Postfix+Exim · spam:
  SpamAssassin+Rspamd · webmail: Roundcube …) Target: TENS of items; never
  hundreds. The Jul 23-24 additions (rspamd, exim) are of this class — seat
  members, not long tail.
- **The long tail lives in the store** (free items acquired with one click
  and then appearing in the catalog — clause 2 already said so; the size
  discipline is now explicit). Large groupware like SOGo does NOT enter the
  core and waits for the store; netdata is borderline (the monitoring role
  is covered by the panel's own page) and is a candidate to move there.
- Today's chaos brake stays on record too: the default view shows installed
  items only (D-010, installed-first); the catalog sits behind a button.
  But the scale insurance is the store gate, not the view.

**Rejected alternatives.**
- **Making the consultant's 7 shapes 7 kinds today:** with zero module,
  timer or integration ITEMS on hand the schema would be speculative; a
  kind is born with its first item, otherwise we recreate the inverse of
  the problem D-010 solved (empty categories).
- **A "support row" for Go/Rust:** conceptual error — the same "a Go row
  would be a category mistake" already rejected in D-011; where there is
  nothing to install, a row lies.
- **Drawing the boundary at free/paid:** a rare free item is a warranty
  burden in the core but finds natural distribution in the store; price is
  the wrong axis.
- **A page per kind:** would split "everything installed, one list" across
  seven pages; kind changes how a row is DRAWN, not where it lives.

---

## D-014 · The authority chain is a narrowing filter: admin installs, reseller offers, customer uses — and the unit is the version

*July 21, 2026*

**Decision.** Who gets a capability is settled by three separate decisions, and
each layer can only **narrow**, never widen:

    installed (admin)  ⊇  offered (reseller)  ⊇  used (customer)

- **Admin** decides one thing only: does this service/extension **exist on the
  server**. Having installed it does not mean having given it to anyone.
- **Reseller** decides one thing only: which of the admin's installed items do I
  **offer to my customers**.
- **Customer** decides one thing only: which of the reseller's offered items do I
  **use** — and that decision is per site, not per account.

**The unit of the chain is the version, not the service.** "I offer PHP" means
nothing; a reseller offers **PHP 8.3** or does not, and a customer picks a
version per site. This does not contradict D-010; it adds a second axis to it:
in the catalog the **display** unit is the runtime (one row, versions in a
drawer), while the **entitlement** unit is the version itself.

**Settings run through the same chain**, not just presence: the admin sets the
server default and the ceiling, the reseller decides which knobs a customer may
touch, and the customer adjusts within those bounds.

**Why.** The operator's concrete case: the admin installed only PHP 8.4; a site
owner may need 8.3 and will never touch 8.4. A single "is it installed" flag
cannot answer those three different questions at once. Today the code has one
grant layer (`hasEntitlement`: does the subscription hold the product); there is
no admin→reseller vs reseller→customer distinction, so a reseller's right to say
"I do not offer that" cannot be represented.

**Where the layers live in code** (two of the three already exist):
- Admin layer = the installed set (`InstalledServiceIDs` + catalog). ✅ exists
- **Reseller layer = service plans** (`plan_handlers.go`, `004_accounts.sql`).
  No new structure is needed: "I offer it" is the plan's content — *"this plan
  includes PHP 8.2 and 8.3, not 8.4"*. Plesk does the same (Service Plans).
  ⬜ this is the missing link
- Customer layer = the per-site choice (`site.php_version`, `CreatePool(siteID,
  username, phpVersion)`). ✅ exists

**Consequences.**
- **Removal is a chain-wide event.** If an admin wants to delete a version, the
  plans offering it and the sites using it must block that. D-010's
  `RUNTIME_IN_USE` refusal must not stop at "in use" — it must count *who*
  blocks (how many plans, how many sites), or the admin decides without seeing
  what they are about to break.
- **Server-wide PHP settings are incompatible with this model.** Today's PHP-FPM
  page keeps extension toggles and php.ini values server-wide:
  `disable_functions` is a security control, so one customer's need becomes
  everyone's policy; a server-wide `memory_limit` lets one heavy site set the
  ceiling for all; `ffi` cannot be on for one customer and off for another. The
  page should name itself the **server default**, and a per-site layer must
  exist alongside it. The plumbing is ready: every site already gets its own FPM
  pool, and a pool can carry its own `php_admin_value` directives.

**Precondition (honesty note).** For PHP this model is currently **vacuous**:
without the Sury repo the admin could not install a second version even if they
wanted to (see the D-002 correction, D-010). Debating "who offers what" while
there is only one thing to give is theory. So B3c (Sury + multi-version) moves
to the front of the queue — not as polish, but as what makes the chain mean
anything.

**Rejected alternatives.**
- **A separate "offering" table for the reseller layer**: plans already answer
  exactly this question; a second structure would give the same fact two owners
  (the very mistake B3 exists to close).
- **Auto-offering everything the admin installs**: least code and wrong — it
  erases the reseller's right to simplify (a reseller may deliberately offer
  only 8.3 to cut their support load).
- **Keeping the entitlement unit at service level** ("has PHP / has no PHP"):
  solves none of the operator's case; it would tell a customer who needs 8.3
  that they "have PHP" because 8.4 is installed.
- **Treating server-wide settings as sufficient**: in a multi-tenant panel that
  means imposing one customer's `disable_functions` need on everyone.

---

## D-013 · Creating a domain is not picking a runtime: PHP is a site toggle, not an installation decision

*July 21, 2026*

**Decision.** The "Add domain" screen stops asking **"what will run here?"**. It
asks one thing — purpose: **website · mail only · DNS only**. The runtime (PHP
on/off + version, Node/proxy mode, port, startup file) becomes a **setting on
the site** after creation: a property that can be flipped and flipped back.

A direct consequence: **`static` and `php` are not separate project types.**
They are the same thing with PHP off and on; the template difference is three
lines (does `index.php` count as an index · does an unmatched URL fall through
to `/index.php` or 404 · does `.php` go to fastcgi). `node`/`proxy` genuinely is
a separate mode — no document root is served, everything goes to the proxy.

**PHP-FPM stays optional** (operator's call, Jul 21). The constitution's "nothing
is installed at setup; what isn't installed is invisible" applies to PHP too: a
DNS-only or Node-only machine carries no PHP. When PHP is absent the toggle on
the site says so honestly and shows an admin the way to install it — but it does
that in its own place, **not on the creation screen**.

**Why.** The operator asked: "why are we forcing PHP on someone who will never
use it — isn't that unnecessary and confusing? Not everyone has to install
WordPress." They were right, and the diagnosis was: the screen advertised an
uninstalled capability with an orange call to action — the exact opposite of the
"not installed = invisible" rule we had just enforced on the Services page. It
made someone building a static site feel their server was deficient. The server
was not deficient; that person did not want PHP.

Plesk's real flow was examined (9 operator screenshots of a live install) and it
showed this: **Plesk's creation dialog is not a runtime picker.** Its first
screen asks how the content will arrive (blank page · upload files · WordPress ·
deploy from Git · Node.js · mail only). The second screen never mentions a
runtime. The third runs "Configuring PHP" as an **unconditional** step. PHP is
afterwards a checkbox on the site's settings page (version list + per-site
php.ini). The telling detail: **the "Node.js" option does not change creation at
all** — the form is identical to "Blank website", and when creation finishes Node
is **still not enabled**; you must press "Enable Node.js". So even in Plesk that
first screen is a routing menu; the real decision is made in the site's settings.

**We take Plesk's shape, not its bundling.** In Plesk the question never arises
because it ships PHP itself (`/opt/plesk/php/8.3`); PHP can never be "not
installed". For us it can. So "PHP on by default for every site" cannot be
copied directly — copying it would violate D-003 and the constitution.

**Side finding (closed).** This discussion surfaced a real hole: the static vhost
had no PHP handler but also no deny rule for `.php`, so nginx served the file as
`application/octet-stream` and the browser **downloaded the source**. Same family
as A6. Measured against live nginx and closed (`b1a6aac`). The lesson goes on
record: *"X does not run here" must not mean "X's source is published here".*

**Rejected alternatives.**
- **Make PHP-FPM part of the base install** (the Plesk model): it would end the
  question outright and match market expectation exactly, but it means giving up
  "not installed = invisible" for PHP. The operator chose optional.
- **Ask the operator at install time** ("will this server serve PHP?"): one
  decision per machine was tempting, but it adds a permanent branch to
  install.sh and strands anyone who changes their mind later.
- **One option per language** ("Node.js site", "Python site", "Go site"): to
  nginx and to the panel all three are the same thing — reverse proxy to
  `127.0.0.1:PORT` + a unit. Same reasoning as D-010's "a Go row would be a
  conceptual error". Application mode is **one** option; the runtime is a field
  inside it.
- **Soften or shorten the orange warning on the creation screen**: treats the
  symptom. The problem was not the warning's tone but that the question did not
  belong there.
- **Treat mismatch detection as sufficient on its own** (warn when a static site
  contains `.php`): a good feature and it will be built, but alone it would keep
  asking the wrong question and clean up afterwards. The question gets fixed
  first; detection is the safety net.

**Implementation order.** (1) ✅ the static `.php` leak is closed — security,
independent of the design debate · (2) Add Domain drops to "what is this for?",
the orange nag goes, copy moves from brands to behaviour ("WordPress, Laravel…"
goes) · (3) a PHP toggle + version on the site's settings; `static`/`php` merge
into one mode · (4) mismatch detection + one-click fix · (5) Application mode
(Node/proxy) becomes visible in post-creation settings — the backend
(`hosting_handlers.go`, the template's proxy branch, `HostingTypePanel`) is
already there; only the shared language is missing.

---

## D-012 · Licensed products and the resale chain: an entitlement is a pool; compliance is between the operator and the vendor

*July 20, 2026*

**Decision.** The operator's model ("everything is an item; some free, some paid;
the admin buys and sells to resellers or directly to customers") is met by the
following — and **third-party commercial products are in scope from the start**
(operator's decision):

1. **"The thing" and "the right to use it" are separated.** The product itself is
   installed once on the server (multiplication test = 1 → catalog item, D-011).
   The **entitlement** is per subscription and flows down the tree. These are
   independent axes: installation is a binary state, an entitlement is a countable
   resource.
2. **An entitlement is a pool, like disk/domains.** No new mechanism: v0.3's
   `reseller_pools` pattern extends to products. The admin's quota → allocated to a
   reseller → allocated to a customer; on overflow, a coded 409 + remaining pool.
   The admin may also sell **directly to a customer** (the subscription ownership
   tree already supports this).
3. **The license model enters the product definition:** `license_model ∈ {server,
   seat}`. *server* → one price, unlimited users; the admin's pool is infinite and
   resale is pure margin. *seat* → the admin pays the vendor per unit, so
   **over-allocation is real money and a licence breach** — the pool is enforced
   hard (a refusal, not a warning).
4. **`seat_unit` is mandatory** (`mailbox | site | subscription | server`). Vendors
   count different things; without the unit we count the wrong one and the panel's
   number will not match the vendor's invoice — the subtlest trap here.
5. **The licence key is stored as a secret** — A4's `enc:v1` mechanism (sealed at
   rest, opened at use). Most commercial products need the key at install time; an
   install without it is half an install.
6. **A price is not one number.** The chain has three: vendor→admin (cost),
   admin→reseller, reseller→customer. Today's single `MonthlyPriceCents` is not
   enough; the pattern matches v0.3's reseller-owned plans (`service_plans.owner_id`).
7. **Visibility follows entitlement.** If a reseller has not bought the product,
   their customers **never see it** ("what isn't installed is invisible", applied to
   entitlements). Subtlety: a reseller may switch on a "buy" prompt — visibility is
   the reseller's call, hidden by default.
8. **A product that is not installed cannot be sold.** Selling an entitlement for a
   product absent from the server sells the customer nothing → coded refusal.
9. **Revocation follows the SAME rule as subscription suspension.** When a reseller
   stops paying: new allocations in their tree are 403, existing usage lives until
   the end of grace, no data is deleted. There are not two different "cut off"
   behaviours.

**Why this burden was accepted.** Opening the chain to third parties later would
mean rewriting the allocation and pricing model; adding `license_model`/`seat_unit`
up front costs two fields. The operator deliberately chose the harder path.

**THE HONESTY LIMIT — what the panel does NOT guarantee.** The panel enforces only
**its own allocation records**; it does **not** guarantee compliance with a
vendor's licence terms:
- The vendor may count differently (e.g. domains instead of mailboxes); the panel
  shows a reconciliation view ("vendor: 50 · allocated: 47 · free: 3"), but **the
  invoice is the vendor's truth**, not the panel's.
- **The right to sublicense a third-party product (to a reseller or customer) is
  between the operator and the vendor**; most vendors bind it to a partner
  agreement. The panel cannot verify that right and does not claim to. This is
  written plainly in the UI and the docs — otherwise we would ship a feature that
  encourages licence violations.

**Rejected alternatives.** Silent over-allocation (warn and continue — under the
*seat* model it runs up a debt for the operator) · putting per-vendor API
integrations in the core (each vendor is a separate integration, against the
no-dependency rule and simplicity; we start with a **manual key + manual quota**,
and automate only if real demand appears for one specific vendor) · burying
entitlements inside plans (a plan change would silently drop rights; an entitlement
is its own record, a plan only supplies defaults) · deferring third parties (the
operator refused: opening the chain later means rewriting the allocation model).

---

## D-011 · A framework is not a service: the multiplication test, a preset budget, and the limit of version ownership

*July 20, 2026*

**Decision.** Four linked decisions in one record:

1. **The boundary rule becomes countable — the multiplication test.** One question
   decides whether something is a catalog item or site-internal: *when N sites are
   created on the server, does the number of copies of this thing on disk stay at
   1, or become N?* 1 → catalog item (its version is managed by the distro/vendor
   repo); N → site-internal (its version is managed by the customer's lock file or
   the application's own updater). **The catalog = L1 (services) + L2 (multi-version
   runtimes), nothing else.** Laravel, Symfony, Django and Next.js are **not in the
   catalog and never will be**; Composer, Node and certbot are catalog items (a
   single copy). The class is set by **deployment shape**, not by the software:
   the very same phpMyAdmin, if copied into every customer's docroot, would become
   N and fall out of the catalog. The test is not arguable because it is numeric.

2. **The panel never owns the version of anything that exists N times.** The panel
   does not **write** an updater; it **triggers** the application's own updater as
   the site user. It does not pin versions, patch files, write `DISALLOW_FILE_MODS`
   or display a "supported version". This binds the roadmap's "WordPress Toolkit
   depth (updates, hardening)": no hardening preset may disable automatic updates
   by default.

3. **Framework support = site primitives (L3) + a preset; never a type, never an
   installer.** The only thing the panel may own about Laravel is a *set of
   defaults* (a `public` docroot suggestion, the cron line text, a queue command
   builder) — not an installer. Provisioning contains not one `if type == laravel`
   branch.

4. **`appCatalog` is not a type axis but a reversible install action.** The site
   type is PHP; WordPress is **not** an option in the domain-creation flow — it is
   an action run afterwards and **removable**.

**Why.** The operator asked: "Is Laravel a service, does it belong in the catalog —
and if we open that door, does it go on forever?" Five competing panels' real
record was examined:

- **The engine of drift is not the catalog, it is presets.** A catalog entry is
  expensive (package name, two distro families, a removal path, an init step); a
  preset costs three strings and has no argument against it. "Symfony comes for
  free" also holds for Django, Ghost and Strapi; by the eighth preset the screen is
  a framework picker. **cPAddons, too, began as "just a configuration recipe", not
  a one-click installer.**
- **The second engine of drift is version ownership.** What killed cPAddons was not
  installation: the panel took ownership of N-instance WordPress versions, patched
  `update.php`, and users were stranded on WP 3.9. The same pattern repeated at
  aaPanel (a one-click frozen on Laravel 5.4/PHP 7.4; their own staff say "delete
  the files we generated") and Plesk (the skeleton generator broke on an upstream
  change; the APS catalog was **removed entirely** in 18.0.77). The industry
  retreated from this model.

**Three mechanisms that make breaking the rule expensive** (a rule that lives only
in Markdown will not survive two years — unlike D-003/D-010, this decision needs
enforcement in code):

- **The structural purity test.** A preset is accepted only if it can be expressed
  as *pre-filled values of already existing generic fields*. If it needs one new
  field or one `if framework ==` branch, the preset is **rejected**. Presets live
  as pure data in one file; in the UI they are not a selectable "type" but a "fill
  the form" button above the form. Passing 3 presets is not a code change but a
  **strategy change**.
- **A framework-name ban + a CI gate.** A framework name may not appear in any enum
  constant, DB column, API field value or systemd unit name — only in i18n strings.
  The docroot dropdown lists **path values**, not framework names
  (`(root) | public | public_html`). `validProjectTypes`
  (php/static/node/proxy/forwarding) defines the *transport shape*, not the
  application — it is **considered locked**. In CI, grepping Go sources for
  `laravel|symfony|django|nextjs|ghost` must return zero matches (i18n excluded).
- **Every entry's exit is written first.** `appCatalog` entries carry a mandatory
  decision-record ID, maintainer and source checksum — "adding an entry in three
  lines" becomes impossible. Each admission is written together with its removal
  path and the answer to "what happens to sites already installed" (always: **the
  files belong to the customer; the panel only removes the button**).

**Commercial pressure is closed too.** The `app_installer` entry today says
"One-click installs for WordPress **and other apps**" — selling a one-entry list as
a plural plan feature. Two harms: sales sees an empty bucket to fill (**the
strongest engine of drift is a promise already sold**, not engineering), and once
the list is bound to a plan feature, deleting an entry becomes a contract breach.
The product is brought back to reality: "One-click WordPress install".

**Positioning (sales and product use the same sentence).**
*"CelikPanel does not install your application; it manages the server underneath
it. Your code's version is yours — and we give you that not as a limit but as a
guarantee."* For the technical buyer: *"Everything the panel owns exists exactly
once on the server; we never touch the version of anything that sits in your site
as N copies."* A competitor cannot make that promise honestly. **Note:** "we have
one-click too, it's called `composer create-project`" may only be used once the
run-as-site-user command endpoint **ships**; it does not exist today.

**The real work is not in the catalog.** This decision fixes what we will not do;
the gap is at L3 — today we cannot host Laravel even without a catalog entry:
- the docroot is pinned to `public_html` in `site_orchestrator.go` (Laravel needs `public/`)
- ~~the vhost served `.env` in plain text~~ → **closed** (commit `0088c67`, same day;
  the same fix also repaired ACME for static sites)
- `composer`/`artisan` appear zero times in the codebase (no endpoint runs a command as the site user)
- a queue worker is impossible behind three independent blocks (the `RunAsUser: "www-data"`
  constant, the `req.Port <= 0` rejection, the `project_type == "node"` lock)

**Rejected alternatives.** A "Laravel" project type (once an enum carries a
framework name the catalog is implicitly born, and it is irreversible because it
persists in the DB) · a panel-generated skeleton/tarball (aaPanel frozen on an old
version, Plesk broken by an upstream change) · a Softaculous-style "Frameworks"
category (15 entries: Bootstrap is a CSS framework, Kohana dead since 2016,
Symfony 2.3.42 EOL 2017 — still installable) · schematizing `.env` field by field
(it silently corrupts the customer's file on multi-line values; Forge and Ploi both
keep an opaque blob — the only legitimate "smartness" is to look at what is on
disk: copy `.env.example` if it exists) · making the scheduler a first-class
concept (it is an ordinary crontab line) · applying a preset automatically
(consent belongs to the user; otherwise ghost crons/units appear).

---

## D-010 · Catalog kinds (service/runtime/tool) + an "installed-first" default; real multi-PHP via Sury

*July 20, 2026*

**Decision.** Three linked decisions in one record:

1. **One catalog, but `ManagedService` gains a `Kind`:** `service` (a systemd
   daemon), `runtime` (a versioned interpreter), `tool` (a daemonless web tool).
   PHP-FPM and Node.js become two members of the same kind; phpMyAdmin/phpPgAdmin
   stop being "services". Row rendering branches on `Kind`, and today's
   `Daemonless = len(SystemNames)==0` heuristic is deleted — that one flag marks
   three different things today. **Versions are not rows; they live inside the
   row** (a version drawer). No separate `/runtimes` or `/apps` page.
2. **The Services page becomes "installed-first":** "hide not installed" defaults
   to ON. The catalog is the same list with the filter off (no second screen, no
   second search box). *Implementation correction (Jul 20, same day): collapsing
   is not a fixed default, it follows the view* — categories are EXPANDED in the
   installed view (the list is already short; folding it meant three clicks to
   see three services) and COLLAPSED once the catalog is shown (a long list wants
   folding). ✅ shipped: commit `312e378`.
3. **Real multi-PHP via the Sury vendor repo** (applying D-007 to PHP): on
   Debian/Ubuntu, side-by-side `php8.x-fpm` packages become installable from the
   panel. Arch has no clean path (AUR only) — there we honestly say "the distro's
   single version" (D-004: apt first-class, pacman dev-test).

**Why.** The operator's question was: "there is no Node.js/Go option; should it
go here, and won't the page get very long?" Five competing panels were studied
from their real documentation, and two things came out:

- **Page length is not a taxonomy problem, it is a default problem.** Length must
  be measured by **installed count**, not catalog size; with the filter on by
  default a clean server shows 3-4 rows whether the catalog holds 19 items or 40.
  This turns the constitution's "a service that isn't installed is invisible" from
  a checkbox into product mechanics.
- **List explosion comes from making versions into rows.** Plesk's "PHP
  interpreter versions (2 of 12 selected)" tree is the proof. One row per
  language with a version manager inside cuts the explosion at its source.

Concrete mistakes we avoid: **cPanel**'s Service Manager / Application Manager
split (the user memorizes which screen answers which question); **Plesk**'s
inconsistent runtime model (Node is an extension on Linux but a component on
Windows; Ruby lives in the CLI; Python is a checkbox); **HestiaCP**'s bug #5050
(the Edit of N version rows all lands on one version-less page — our version
endpoints are parameterized); **aaPanel**'s PM2 duplication (one capability, two
entry points — our equivalent is `AdminNodeInstall`, which is deleted: the single
address for runtime installation is Services).

**Go/Java are out of scope as runtimes.** Go compiles to a single binary; there is
no runtime to install, and the correct support already exists as the `proxy`
project type + a systemd unit. A "Go" row in the catalog would be a conceptual
error. Java/Tomcat additionally clashes with the rest of the panel through its WAR
deployment model. Ruby, PM2, Supervisor, Docker, Elasticsearch and
MongoDB/RabbitMQ/Varnish also stay out of scope.

**Three linked sub-decisions** (fixed here because the pattern will repeat across
five languages):
- **The "system interpreter" escape hatch is removed:** the panel runs only the
  runtime it installed itself (the same discipline as PHP). Accepting the `node`
  on PATH — which the panel neither installs, updates, nor removes — creates an
  invisible dependency.
- **A Node project without a web server is refused** (symmetric with php/static,
  as a coded refusal + action button under the B1 contract): today the unit comes
  up but the domain does not answer without a reverse proxy — the user sees a
  green status and a broken site at the same time.
- **A version/service in use cannot be removed:** a coded refusal + the list of
  blocking sites (`RUNTIME_IN_USE`, `SERVICE_HAS_DEPENDENTS`). Bulk version
  migration is separate work (v0.3).

**Correction to D-002.** D-002 claimed "PHP — side-by-side packages, chosen
per-site ✅ built"; the code delivers only half of that: **detection and per-site
selection were built, multi-version INSTALLATION was not** — the `php-fpm` catalog
entry has no `Repo`, and there is not one line mentioning `sury`/`ondrej` in the
codebase. The panel carries a multi-PHP interface while being able to offer a
single version: "a picker with nothing to pick". This decision closes that gap.

**Implementation corrections (Jul 21).** Writing the code sharpened two points
of this decision; both go on the record:

- **`Kind` decides CONTROL, not status.** "Row rendering branches on Kind" read,
  at first pass, as "a runtime has no running/stopped state either". Wrong:
  `php-fpm` has real units (`php8.3-fpm`…) and the scan aggregates them. A dead
  php-fpm breaks every PHP site; removing its alarm from the dashboard would be
  blindness. The right split is twofold: **only a `tool` is exempt from status**
  (it has no daemon of ours); **inline start/stop belongs to `service` alone** —
  a runtime has one unit per version, so a single "Stop" button would lie about
  "which PHP?"; its control lives in the version drawer. Field evidence:
  `nftables` (a tool) reads "inactive (dead)" while the firewall is on with 12
  rules loaded on both servers — the old behaviour raised a "1 service stopped"
  false alarm about a working firewall.
- **Catalog truth is never cached** (A7). The kind separation shipped as
  `kind:""` on the first attempt: `service_scan_cache` stored whole API
  responses, catalog fields included. The rule is now explicit: **the cache
  stores only what the scan discovered** (installed / unit up / versions /
  config files); name, description, icon, category, package names and `Kind` are
  joined from code on every read. This is the runtime counterpart of D-010's
  "the catalog stays single" — single ownership cannot coexist with a stored
  copy.

**Rejected alternatives.** A separate `/runtimes` page (a second screen = cPanel's
split) · a separate `/apps` page (the counter+list under the Node row suffices;
revisit past 30 apps) · a server-role/profile UI (the `Role` field enters the data
model now, but the filter is weighed only past 25 catalog items) · a batch-commit
planner (not written until the dependency chain runs deeper than 2 items) ·
**"just press Scan once after the kind separation"** (it would have papered over
A7 instead of fixing it: the bug was not specific to `kind` and would return on
every catalog edit).

---

## D-009 · No DNS server, no domains: the panel is authoritative for its domains

*July 9, 2026*

**Decision.** A domain can only be added when a DNS server (PowerDNS/BIND) is
installed, and the DNS server cannot be uninstalled while domains exist. Every
domain on a CelikPanel server is served by that server's own DNS — there is no
"or manage DNS at your external provider" branch.

**Why.** The operator's verdict after living with the either/or messaging:
"dns yoksa domain de olmamalı — kafa karıştırıyor." A record list that nothing
serves is a trap dressed as a feature; two valid-but-different mental models in
one dialog is one too many. One rule reads instantly: install DNS first, then
domains. This consciously supersedes the earlier "DNS can be external" stance
in D-008's first-day notes — external DNS can return later as an explicit
advanced mode if a real user needs it; the alpha optimises for coherence.

**How it holds up.** Preflight blocks creation of every domain type with an
actionable 409 (and the dialog disables all choices with one clear banner);
the mirror guard refuses uninstalling the dns-server group member while any
domain exists — otherwise every domain would silently go dark, the exact trap
the rule prevents. All "or manage externally" copy removed. Proven live:
creation without DNS → 409.

**Addendum (July 26, 2026; superseded August 18 — two-server authority).** The
old PowerDNS-only, per-zone dual-writer model is rejected because a mixed
BIND/PowerDNS pair cannot make a zone created on the directional secondary
converge back to the primary. **Paired** is now machine-directional: one primary
owns every panel-local DNS mutation and publishes an engine-neutral Catalog Zone
v2; one secondary consumes that catalog and is locally read-only. Both
nameservers remain authoritative for the resulting zones. Both panels carry the
same shared name pair; exactly one name resolves to the local IP and the other to
the peer IP. Glue is registered once under the domain that owns those names; no
child nameservers are created under customer domains. The exact NS names,
addresses and directional roles are staged before either engine is installed and
become immutable when the first engine is activated.

**Addendum (August 18, 2026 — direct directional DNS engine ownership).** PowerDNS
and BIND are alternatives behind one panel-owned DNS-engine lifecycle, not
ordinary component rows that an operator starts, stops or removes independently.
Exactly one engine owns TCP and UDP port 53. The inactive alternative may remain
installed, but it stays stopped as a rollback standby.

Selecting an engine is deliberately two-step. The first action obtains a
read-only preview containing the exact action, topology, zone and DNSSEC counts,
expected interruption, impacts and coded blockers. A separate confirmation
must present the same one-use preview authority, source, target and state
revision; a stale or blocked preview cannot mutate the server. A live-engine
cutover also requires a meaningful interruption acknowledgement, never a typed
version or product-name phrase.

PowerDNS↔BIND switching is bidirectional in both **Standalone** and verified
**Paired** topology. Topology and engine selection are independent: the primary
and secondary may use PowerDNS/PowerDNS, BIND/BIND, BIND/PowerDNS, or
PowerDNS/BIND, and either engine may be the first engine activated on either
role. No PowerDNS-first bootstrap and no temporary-engine hop is allowed. The
saved nameserver identity deterministically selects the immutable primary and
secondary roles. The primary publishes an engine-neutral Catalog Zone v2; the
secondary transfers the exact catalog and every member zone using standard
AXFR/NOTIFY.

Initial primary activation is permitted before the peer exists, but ownership
and publication readiness are separate facts: the engine remains exactly
managed and running in **pair-pending**, while every panel-local zone write is
blocked. PairReady opens publication only after all of these independent
authorities agree:

- a local catalog AXFR exactly matches the durable serial and sorted membership;
- a peer catalog AXFR, bound to the configured local paired address as its
  source, returns the same serial and membership;
- the peer catalog returns that authoritative SOA serial over both UDP and TCP;
  and
- every member zone returns its durable expected authoritative SOA serial
  locally and on the peer over UDP and TCP.

This proof is non-vacuous even with zero member zones. A deletion is complete
only when the peer zone AXFR is absent; if transfer still succeeds, the peer is
serving a stale copy and PairReady fails. The secondary never receives
panel-local write authority.

Managed BIND global options default to `allow-transfer { none; };`. A
directional BIND primary's generated catalog and member zones permit AXFR only
from exact self `LocalIP` for trusted local proof plus the exact peer, and notify
only that peer. A BIND secondary permits only its exact primary `/32`.
Directional PowerDNS primary uses exact `allow-axfr-ips=LocalIP,PeerIP` and
`also-notify=PeerIP`; directional secondary uses peer-only AXFR and omits
`also-notify`. Released legacy paired policy is accepted only as byte-exact
peer-only-plus-notify compatibility under its narrow proof. The first successful
BIND V3 publication migrates that policy transactionally with generation pointer
and state rollback. Legacy PowerDNS is not silently migrated; it stays on the
compatibility proof until an explicit reviewed switch or reconfiguration.
Legacy V2 mutation entrypoints are restricted to exact tuple-less
producer/standalone compatibility. Directional receipts and tuple-less
consumers are read-only and require the reviewed V3 switch/reconfiguration path.
A released populated consumer may leave PowerDNS only after its exact
catalog-bound member set and local/peer SOA serials are proven.
A fixed dedicated peer IPv4 is required. TSIG is not implemented; shared or
dynamic NAT endpoints are unsupported.

The catalog serial is topology authority, not engine-local state. A primary
BIND↔PowerDNS switch preserves it exactly. A membership add, delete or re-add
advances it once; a record-only update does not. Advancing the maximum serial
would wrap stale state into an apparently current value, so overflow fails
closed before publication. A released `v0.1.0-alpha.27` source receipt predates
the serial field. Such a receipt can be upgraded only when exact durable state
and the live source backend independently yield the same positive catalog
serial and membership; the derived value is then bound into the new switch
journal and target receipt. Missing or divergent evidence blocks the switch.

DNSSEC zones, pending zone publication, unmanaged DNS, a port-53 conflict, a
degraded source or another operation block a switch or reconfiguration. The
transaction freezes the complete engine-and-epoch-bound zone snapshot, stages
and validates the target before stopping the source, verifies every applicable
zone over both UDP and TCP, and retains the old package as the stopped standby.

An unresolved host left by an older release still has the narrow
**registration-only adoption of an existing panel-managed PowerDNS authority**.
Adoption verifies exact config bytes and modes, unit state, SQLite data, owned
zones, topology and TCP/UDP authority without changing them; there is no BIND
adoption shortcut. The frozen Boston path then reviews its existing **empty,
managed Standalone PowerDNS** and reconfigures that same engine directly as the
directional secondary. It takes an exact database/config/unit snapshot, writes
the catalog-consumer target, performs the bounded restart, proves the target and
commits, or restores and proves the snapshot. It never installs or activates a
temporary BIND authority. Non-empty, DNSSEC-bearing, unmanaged or divergent
legacy state fails closed instead of being silently repurposed.

Both the panel ledger and an agent-owned host journal carry the operation
identity, immutable pair identity, snapshot and phase. After interruption,
recovery proves the exact target and commits it or restores and proves the exact
pre-operation files, database, generation pointer and unit state. If neither can
be proved, DNS mutations remain locked for recovery; the panel never guesses
which daemon owns authority.

---

## D-008 · Alpha: the operator drives the panel; every gap becomes a product feature

*July 9, 2026*

**September 14 clarification.** The panel-first rule is a product acceptance
discipline, not a restriction on the owner's native administration (D-022).
For installed-server recovery, the September 13 user-operated recovery rule
applies: prefer the panel, then short verified owner-run commands when the panel
cannot recover. This does not authorize silent assistant-side configuration or
installed-panel updates. Manual recovery is not evidence that the corresponding
product flow is complete. Read the original decision below in that historical
context and subject to this clarification.

**Decision.** From the Debian 13 reinstall onward, the operator uses CelikPanel
exactly like a real customer: every install, every setting, every domain goes
through the panel, by their hand. The developer never configures the server —
not even with permission. When the operator hits a wall, the wall is the
product's fault: the missing capability is built into the panel (or the broken
one fixed) and shipped as a product update. Diagnosis over SSH stays read-only.

**Why.** Hand-fixing a server over SSH makes the product look more finished
than it is — the gap disappears from view instead of from the product. This is
the final escalation of a line that started with D-005 (install nothing) and
sharpened through "never install unasked": now the developer installs and
configures *nothing at all*. Alpha quality comes from walking into the walls.

**How it held up on day one.** One afternoon of real operator use surfaced and
fixed, in order: a domain wrongly requiring PHP (creation predated the type
system) → role-aware Add Domain with php/static/**DNS-only** types (Plesk's
"no web hosting" equivalent) and live prerequisite checks; ghost settings
pages for services that are not installed → every tab, engine list and version
dropdown now reads the server's real capability set (one endpoint,
`/api/v1/hosting/capabilities`); dead phpMyAdmin/pgAdmin links → a general
`Requires` catalogue concept (the inverse of conflict groups): dependent tools
are locked until their parent service exists, and once installed are served
loopback-only behind an admin-gated panel proxy; no way to get the panel a
real certificate → one-click Let's Encrypt in Settings with automatic renewal;
and the quietest, biggest one — the panel served `index.html` with no cache
headers, so browsers kept showing the OLD interface after every update. The
operator saw ghosts that had already been fixed; now the entry point is
`no-cache` and fingerprinted assets are immutable.

---

## D-007 · Version choice via managed vendor repositories, not a fork of the distro

*July 9, 2026*

**Decision.** A service may declare an official upstream repository (PostgreSQL
→ PGDG). Enabling it is a first-class panel action that unlocks a version pick
at install time: instead of the single major the distro froze, the admin
chooses from every current major the vendor ships. It is opt-in, curated,
signed and reversible — never on by default.

**Why.** A distro release pins one major of each database/runtime (Ubuntu noble
ships only PostgreSQL 16; Debian bookworm only 15). Customers need to land on a
specific version and stay there — this was the operator's open worry ("PG has
many versions; which one does install pick, and does it lock us to one?"). The
two bad answers are *fork the distro* (own the whole package tree forever) or
*let the OS decide* (no choice at all). The industry-standard middle path is the
vendor's own signed apt repo, which carries all current majors side by side.

**Why it stays consistent with minimal-install (D-005/D-006).** A third-party
repo widens the trust boundary, so it gets the same discipline as installing a
service: only catalog-declared repos can be enabled (the UI never passes a URL);
the signing key is pinned per-repo with apt's `signed-by=` (no global `apt-key`
trust); and disabling removes the source + key cleanly. The armoured key is used
directly, so **no `gpg` is pulled in** — the minimal footprint holds. A version
pick is bounded by the repo's package pattern, so it can never become an
arbitrary package install.

**How it holds up.**
- Catalog: `ManagedRepo` (id, name, key URL, source template with `{codename}`,
  package pattern); `postgresql` carries PGDG. Agent `EnableRepo`/`DisableRepo`/
  `RepoStatus`/`RepoPackages`; the repo — not our code — is the source of truth
  for which versions exist (discovered via `apt-cache`, newest major first).
- Panel `GET/POST /api/v1/repo` (admin-only, audited); the allowlist lives here
  (resolve repo from catalog by service id). Install accepts a version package
  only when it matches that service's repo pattern.
- Proven on the production VPS: baseline offered **only `postgresql-16`**;
  enabling PGDG unlocked **9 majors (10–18)**, and picking `postgresql-17`
  resolved to `17.10-1.pgdg24.04+1` from PGDG; disabling returned to baseline.
- Bug caught in testing: the agent runs with `UMask=0027`, so a `0644` keyring
  landed as `0640 root:celikpanel` — unreadable by apt's unprivileged `_apt`
  verifier, failing as "not signed". Fixed by `chmod 0644` after write.

**Correction (Jul 21) — the second vendor exposed the single-vendor assumptions.**
This decision was written and implemented against exactly one repo (PGDG); when
Sury was added for PHP, three of its assumptions turned out to be PGDG-specific.
The general rule: *a mechanism validated against a single example mistakes what
is specific to that example for what is general.*

1. **"KeyURL is ASCII-armoured" was wrong.** The text above states it as fact
   ("The armoured key is used directly"). PGDG publishes armoured; **Sury
   publishes a binary keyring** (`0x99` = OpenPGP public-key packet, measured on
   the server) and has no `.asc` variant (418). `fetchArmoredKey` would have
   rejected it — the decision locked out the second vendor inside its own scope.
   Both forms are now accepted and the file is named for **what it contains**
   (`.asc`/`.gpg`); apt reads both directly, so no gpg dependency is pulled in.
   Acceptance is bounded by checking the packet tag (tag 6) — an HTML error page
   cannot become a trusted keyring.
2. **Version ordering read the trailing integer.** That yields 17 for
   `postgresql-17` and 0 for `php8.3-fpm` ("fpm" is not a number). Code that
   looked correct against one vendor left every PHP version tied, so the drawer's
   order was whatever apt-cache happened to print. It now reads `(major, minor)`.
3. **The "already installed" wall.** Install asked whether the SERVICE was
   present before looking at the version pick. Harmless for PostgreSQL (one
   cluster); fatal for PHP: with 8.4 present, a request for 8.3 was refused with
   "PHP-FPM is already installed". For a plain install the question is "is this
   service here"; for a version pick it is "is **this version** here" — this was
   what actually blocked D-014's chain.

**`VersionCompanions`** was also added: a version pick installs bare
(`php8.3-fpm` alone has no database driver, mbstring or curl), so the panel would
report success for a runtime that cannot serve a site. PGDG never needed this
because `postgresql-17` works alone — the fourth face of the same single-vendor
blindness. Companions are best-effort and anything skipped is **reported** (Sury
publishes no `php8.5-opcache`; a strict install would refuse PHP 8.5 entirely
over one optional extension).

---

## D-006 · Attack-surface management: every install is reversible

*July 8, 2026*

**Decision.** Whatever the panel can install, it can uninstall. Service
removal (stop + disable + `apt purge --auto-remove`) is a first-class action
next to install, not a manual SSH chore. This is the first of a three-part
"attack-surface" line: **reversible installs**, automatic security patching,
and a firewall that only opens ports in use.

**Why.** The operator's principle, stated plainly: *every installed service or
package is a security risk — a CVE waiting, a port open.* Minimalism is not
tidiness, it is a smaller attack surface. But minimalism is only real if the
surface can shrink as well as grow: if you can add nginx but never remove it,
a mistaken or outgrown install is permanent risk. So install has a mirror.

**How it holds up.**
- `Agent.UninstallService`: stops + disables every unit, then `removePackages`
  purges (config gone, `--auto-remove` drops orphaned deps). Mirror of
  `InstallService`; same whitelist, same honest "not on this distro yet".
- Panel `POST /service/uninstall` (admin-only, audited); UI shows a
  destructive-confirm dialog listing the exact packages and warning that
  dependent sites/mail will stop.
- Proven on the production VPS: SpamAssassin installed (dpkg present) then
  uninstalled (dpkg absent, unit gone) — the surface measurably shrank.

**This line's progress (complete):** reversible installs ✅ · auto security
updates ✅ · firewall ✅. The firewall is default-deny inbound; the panel
opens exactly the panel port + each installed service's declared ports, and
the agent always keeps SSH (auto-detected from live listeners) + loopback +
established open, so a rule can never lock the operator out. Install/uninstall
re-syncs it, so the open-port set always equals the running-service set.
Proven on the VPS: enabling it left SSH, panel, web and DNS reachable while
the policy dropped everything else.

---

## D-005 · Install installs nothing but the panel; a server can be panel-only

*July 8, 2026*

**Decision.** `install.sh` installs only the panel + agent (self-contained Go
binaries + SQLite) and four tiny fetch tools (tar, xz, curl, ca-certificates)
— **nothing** for hosting. nginx, PHP, MariaDB, Postfix, PowerDNS, mail: every
one is added later from the panel, on demand. A server may stay panel-only
(e.g. someone who wants only the built-in VPN) and be managed over its IP with
no domain at all.

**Why.** The constitution: "what isn't installed is invisible." A freshly
installed server carries zero attack surface and zero cruft beyond the panel.
The operator composes exactly the server they want — a full hosting box, or
just a VPN endpoint, or just DNS. Nothing unwanted is ever present.

**How it holds up.**
- Verified: `install.sh` runs only `apt-get install tar xz-utils curl
  ca-certificates`. On the production VPS, nginx/PHP/etc. exist only because
  they were installed *from the panel* to prove the golden path — a bare
  install has none.
- Domain-less access works by design: the panel's self-signed certificate puts
  the machine's IPs in its SAN (`tmpl.IPAddresses = hostIPs()`), so IP access
  presents a matching cert (self-signed warning only, never a name mismatch).
  A domain + Let's Encrypt is an upgrade, never a requirement.

---

## D-004 · Operating system: Ubuntu LTS first, BSD option preserved (never a fork)

*July 8, 2026*

**Decision.** Ubuntu 24.04 LTS is the first-class, only-tested target. BSD is
a deliberate non-goal **for now** — but the option to support it later is
preserved by architecture, and it will **never** be a separate product.

**Why Ubuntu, not BSD.**
- The whole product sits on Linux-specific pieces: systemd (the agent's core —
  services, `celikapp-*`, `wg-quick@`), apt + package whitelists, nftables
  (VPN NAT), and the Ubuntu layout of postfix/dovecot/opendkim. Switching OS
  = rewriting the agent's "hands," months of work for zero user-visible gain.
- The stability the user admired ("versions locked, stable") **is Ubuntu LTS
  itself**: 5 years of security-only patches. BSD would not add stability we
  don't already have.
- Market reality: no competitor is on BSD (cPanel = RHEL family, Plesk =
  Linux+Windows, aaPanel = Linux). VPS images, customer habits, the
  WordPress/PHP ecosystem, Let's Encrypt tooling are all Linux-first. The
  customer asks "does my WordPress work, does my mail avoid spam?" — not
  "are you on BSD?"

**Why the option is still cheap to keep — and why NOT a fork.**
- The panel↔agent RPC split (built for security) is also OS-independence. The
  **panel** (HTTP, SQLite, UI, business logic) is portable Go; the **agent**
  is the only OS-touching layer. The panel says *what* ("create site"); only
  the agent knows *how* (systemctl/apt/nftables).
- Proven, not claimed: as of this date `make freebsd-cross` compiles **both**
  panel and agent. One portability fix was needed (Statfs_t field types differ
  Linux vs BSD — explicit `uint64` casts in `cmd/panel/system_stats_disk_unix.go`) and is
  done. The whole codebase cross-compiles to FreeBSD today.
- Two CelikPanels would be the exact bloat the user feared: every feature
  twice, every bug twice, two mediocre products. Instead, a hypothetical BSD
  future = a **BSD agent backend behind the same RPC surface** (rc.d, pkg, pf).
  Estimate: weeks, not years — the whole stack (nginx, postfix, dovecot,
  opendkim, PowerDNS, MariaDB, WireGuard) exists in FreeBSD ports; only the
  "hands" change. Panel, UI, DB, business logic: zero change.

**What we do today.** Almost nothing — and that's the point. The only cost is
discipline: new agent features keep *what* (RPC surface) separate from *how*
(exec calls), which is how the code is written anyway. No speculative
abstraction layer, no "might need it" code. The decision is made when real
demand appears (e.g. a Linux trust/security crisis pushing hosts to BSD).

**Other distros.** `detectPkgFamily` recognises apt / dnf / pacman. Today only
apt (Ubuntu/Debian) is fully supported and tested; dnf/pacman are recognised
but installs honestly say "not automatable on this distro yet" rather than
guess. Note: dnf module streams (`postgresql:16` vs `:18`) would make a real
version picker meaningful there — the UI is ready for it if we add dnf support.

*Amendment (Jul 16, operator decision):* Arch is now a **dev-test target** —
we keep a second test server on Arch precisely to keep the portability promise
honest. `install.sh` supports pacman (prerequisites, toolchain arch via
`uname -m`, honest "no security-only channel" note).

*Amendment 2 (Jul 16, widened the same day):* Testing actively on both servers,
the operator hit the "apt-only catalog" wall three times (certbot install, bind
removal, a confirm dialog showing the package name `bind9`). Decision: **the
agent's package layer now drives pacman too** (install `-S --needed`, remove
`-Rns`, presence `-Q`; never `-Syu` — no surprise system upgrade). Catalog
pacman package names are filled only where the mapping is certain AND no
distro-specific init step is needed; MariaDB/PostgreSQL (need initdb),
phpPgAdmin (AUR-only) and Redis (Valkey fork on Arch) stay deliberately empty —
they keep saying an honest "not supported yet". The UI shows package names for
the family the agent reports (`Agent.PkgFamily`).

*Amendment 3 (Aug 3, 2026):* Debian 13 joins Ubuntu 24.04 as an explicit apt
acceptance target. This does not declare an unrun test successful: a tagged,
prebuilt release must pass a clean Debian 13 installation through the exact
documented operator workflow before the release is accepted. Source checkouts,
developer-only bundles and post-install SSH fixes do not count as evidence.

*Amendment 4 (Aug 23, 2026):* D-020 supersedes the distribution/version gate in
this older decision. Ubuntu 24.04 and Debian 13 remain acceptance fixtures, not
an authorization allowlist. Any Linux name/version may select APT or pacman when
the complete fixed-path capability contract is proven; DNF remains preview-only
because its SELinux lifecycle capability is incomplete.

---

## D-003 · Service catalogue: show everything, block by conflict — not by "unmanaged"

*July 8, 2026*

**Decision.** The Services page (admin-only) lists the whole catalogue,
installed or not, with a one-click Install. We do **not** hide services we
don't deeply manage, and we do **not** clutter them with "unmanaged" labels.
The only thing that blocks an install is a **real conflict**.

**Why.** The user's insight: gating on "do we manage it?" is needless
complexity. The real constraint is whether two services can coexist.
- **Conflict groups** (`ConflictGroup` in the catalogue): services that hold
  the same role/port are mutually exclusive — a web server on :80 (Nginx ↔
  Apache), an active DNS authority on :53 (BIND ↔ PowerDNS). Generic component
  installation still refuses this conflict. The dedicated DNS-engine flow is
  the narrow exception: it may install the alternative under a no-start guard
  and keep it stopped as a verified rollback standby; it never lets both serve
  port 53.
- **No group = coexists**: MariaDB + PostgreSQL run side by side (different
  ports), so both are installable. Redis + Memcached likewise.

**Consequences.** Every install is the admin's explicit, single-click consent
(honouring the "install only with permission" principle). The catalogue is
grouped by category with an accordion (expand/collapse all) so it stays
scannable as it grows toward dozens of services.

DNS-engine installation and switching are intentionally stronger than this
generic rule: the first click is read-only review and a separate explicit
confirmation starts the durable operation. See D-009.

---

## D-002 · Service versions: honest single version, real multi-version only where it exists

*July 8, 2026*

**Decision.** The install modal shows the **real** version apt would install
(read live via `apt-cache policy`), not a version *picker*. A picker is only
offered where multiple versions genuinely exist.

**Why.** A Debian/Ubuntu release ships exactly one version of each package and
freezes it (security patches only) — that is the stability model, by design.
A dropdown with one option is a lie that misleads the user. So:
- **Single-version services** (PostgreSQL, MariaDB, nginx…): show what will
  land ("Version to install: 16"), no picker.
- **Genuinely multi-version, hosting-critical** → solved outside the distro,
  with a real picker:
  - **PHP** — side-by-side packages (`php8.1-fpm`…`php8.4-fpm`), chosen
    per-site under runtimes. ⚠️ *Correction (Jul 20, see D-010): only HALF was
    built.* Detection (`DetectInstalledPHPVersions`) and per-site selection
    work; but with no `Repo` defined for `php-fpm` in the catalog the panel
    **cannot install** multiple versions — it is limited to the distro's single
    one. The Sury vendor repo is added by D-010.
  - **Node.js** — official tarballs independent of the distro, chosen
    per-project. ✅ built.
- **Future option**: a customer wanting e.g. PostgreSQL 18 on Ubuntu 24.04
  would mean adding the vendor's own apt repo (PGDG) as a deliberate feature —
  real repo management, never a fake picker. In backlog, not built.

Pattern: **the distro's single version = safe baseline; real multi-version
(PHP, Node) via our own mechanism, independent of the distro.** Same as
cPanel/Plesk (they compile PHP themselves, leave the rest to the distro).

---

## D-001 · Update & rollback: never re-image the server

*July 8, 2026 · amended July 28, 2026*

**Current installed-panel boundary — September 14 clarification.** The
bootstrap commands below document internal/historical release mechanics; they
do not authorize updating an installed panel through SSH. Since September 10,
the user initiates every installed-panel update through CelikPanel's update UI.
Publishing and installing are separate. Exact retained-release rollback remains
the supported owner-operated recovery path until D-025's replacement executor
is implemented and verified; another release's rollback must not be substituted.

**Decision.** Production updates start only with
`sudo /bin/bash ./bootstrap-update.sh --normal`, or the one-time
`sudo /bin/bash ./bootstrap-update.sh --bootstrap-pre-ledger` transition. The
bootstrap exports the clean reviewed commit and publishes an immutable,
root-owned release below
`/var/backups/celikpanel/releases/<commit>-<nonce>/`; only that release's
`update.sh`, invoked with the explicit mode, may perform the update. A privileged
update never runs `git pull` and never executes an updater or installer from the
mutable checkout.

Every update first takes and verifies a rollback snapshot. Recovery uses only
the exact command and `VERIFIED_SNAPSHOT` printed by the update:
`sudo /bin/bash /var/backups/celikpanel/releases/<commit>-<nonce>/rollback.sh "$VERIFIED_SNAPSHOT"`.
A checkout `rollback.sh` or a rollback script from
another release is not a recovery path. The service-mutation ledger is never
created, edited, truncated, or migrated by hand; only the product's controlled
one-shot initializer may create it during the pre-ledger install flow.

**Why.** Customers on the box mean data must survive every update. Customer
data (SQLite DB, site files, mail, DNS, certs, DKIM keys) lives outside the
replaced paths (`bin/`, `web/`). After the snapshot, updates run schema
migrations offline through the staged panel's `--migrate-only` mode while both
coordinators are stopped; neither unit may restart before that step completes. The snapshot
(panel DB + binaries + unit files + source commit) makes "an update made it
worse" a recoverable event, not a disaster. Fix flow: reproduce on the dev
box (the VPS's mirror) → prove → push → stage and verify the immutable release
with [`bootstrap-update.sh`](../bootstrap-update.sh) on the VPS → use only the
printed root-trusted rollback command if needed. See
[`update.sh`](../update.sh) and [`rollback.sh`](../rollback.sh) for the internal
release and snapshot contracts.
