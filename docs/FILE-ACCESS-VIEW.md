# File access shows the site under its domain name

*Design note, 13 December 2026. D-052 (the owner's order), D-022 (owner
independence), D-024 (operation guidance), D-025 (resilience contract).
In source with component tests; the real-system checks of section 9 are
open.*

Every account with file access (SFTP, FTP and the command line) is closed into
a root of its own that holds one folder, the site's, named after the domain:
the person sees `/peptamino.net`. This is the only layout of file access. The
site's real home and the account's passwd home are `/var/www/celikpanel/sites/<domain>`
(D-053, the same day); file access binds that folder and changes nothing in it.
The `subscription=` and `domain=` numbers of the record below are keys of the
record only and never name a folder.

## 1. Layout

| Path | Owner and mode | What it is |
|---|---|---|
| `/var/www/celikpanel/access` | root:root 0711 | Passable, not listable. Holds a short `README` (English, then Turkish) for the server's owner. |
| `/var/www/celikpanel/access/<account>` | root:<the account's own group> 0750 | The account's root: the `ChrootDirectory` of SFTP and the command line, vsftpd's `local_root`. Nothing directly in it can be created, renamed or removed by the account. |
| `…/<account>/<domain>` | root:root 0000 while nothing is attached | The mount point. The site's home is bound onto it with `nosuid,nodev`; while it is not attached it answers "Permission denied" and shows nothing. |
| `…/<account>/bin`, `dev`, `etc`, `lib*`, `usr`, … | root's 0755 | Only for an account with the command line: the jail's tools. |
| `…/<account>/tmp` | root:root 1777 | Only for an account with the command line: the jail's temporary folder. **The account can create files and folders here** (sticky: only its own can be renamed or removed). What it puts here counts in its subscription's disk use (section 7). |

Every root-side step that walks, changes modes in or removes anything under
`access/<account>` treats the tree as the account's (it can write in the
jail's `tmp`, and replace a folder of its own there by a link between two
steps): see section 6, "Removal by descriptor".

The account's group is its own (`useradd`'s private group). The Agent proves
it (`sandboxbind.LocalGroupPrivate`) before it gives an account a root.

Every sandboxed program of a site already has the whole hosting tree hidden
(`TemporaryFileSystem=/var/www/celikpanel:ro`, `internal/sitesandbox/directives.go`),
so the roots are not visible to programs; another site's account and the web
server's group cannot enter a root (0750, the account's own group).

## 2. The unit

One sealed unit per account, `/etc/systemd/system/celikpanel-files-<account>.service`,
plain systemd and util-linux, nothing of CelikPanel at boot:

```
[Unit]
Description=Site folder of <account> for file access
RequiresMountsFor=<site home> /var/www/celikpanel/access/<account>
Before=ssh.service sshd.service vsftpd.service
AssertPathIsDirectory=/var/www/celikpanel/access

[Service]
Type=oneshot
RemainAfterExit=yes
ExecStart=/usr/bin/flock /var/www/celikpanel/access /usr/bin/mount --bind -o nosuid,nodev <site home> <mount point>
ExecStart=/usr/bin/flock /var/www/celikpanel/access /usr/bin/mount -o remount,bind,nosuid,nodev <mount point>
ExecStop=/usr/bin/flock /var/www/celikpanel/access /usr/bin/umount <mount point>
ExecStopPost=-/usr/bin/flock /var/www/celikpanel/access /usr/bin/umount -q <mount point>

[Install]
WantedBy=multi-user.target
```

The second `ExecStart` applies the flags to the bind itself (older util-linux
ignores them on the first call). Each mount and unmount line runs under
util-linux `flock` of the access folder (R4c, 17 December 2026): the lock the
sandbox helper and the Agent hold while they make that folder a mount point of
its own (below), so a view never lands on a layer that is being replaced.
`flock` is part of util-linux, which every supported system installs (Debian,
Ubuntu and Arch: `/usr/bin/flock`); it takes the lock on the folder itself and
makes no file. The site's home is taken in one function,
`fileaccess.SiteFolder`, for the unit and for the proof. A unit the owner
changed is detected by its seal, kept, named on the administrator's screen and
never overwritten.

**Proof.** Before anything names the root, the Agent reads
`/proc/self/mountinfo`: the mount point must be there with `nosuid` and
`nodev`, and it must be the site's home (same device and inode). A unit that
stays active after its mount was taken away by hand is restarted once.

**The access folder is a mount point of its own while views exist (R4c, 17
December 2026).** While a view is mounted below it, or is about to be (an
account's folder waits there for its view), `/var/www/celikpanel/access` is
bound onto itself and shared in a peer group of its own (docs/SITE-SANDBOX.md
§1a): by the Agent right before it starts a view's unit, and by the sandbox
helper before a site's unit starts and by the Agent's site view check when the
mount table shows a view below it or an account's folder is there. A server
without file access keeps an ordinary folder there. Every site unit hides the
folder, which unmounts its copy of that mount, so a view mounted while a
site's program, PHP or task runs has nothing to land on in that unit. sshd and
vsftpd, which run in the server's own namespace, see every view as before. At
boot the views' units (they need nothing of CelikPanel) and the sites' helpers
meet at the folder under the same lock: the first helper makes it a mount point
of its own, carrying onto the new layer any view mounted before it, and a view
mounted after it lands on the new layer. `findmnt -o TARGET,PROPAGATION /var/www/celikpanel/access` shows it.
The mount is harmless and is gone at the next restart. An owner who unmounts
`/var/www`, or removes `/var/www/celikpanel`, first stops the views' units
(`systemctl stop 'celikpanel-files-*'`) and then runs
`umount -R /var/www/celikpanel/access`, the same order as for the views
below it. A view unit written by an earlier release (without `flock`) is
written again in this form at the account's next file-access save; until
then it mounts at boot without the folder's lock, so its mount can land in
the moment a helper replaces the folder's layer (the window the lock closes
for this release's units), and on a server updated from alpha.170 that holds
until each such account's file access is saved again; one the
owner changed is detected by its seal and left as it is; an earlier release
that writes the unit again writes its own form, and until then this form keeps
working with util-linux alone.

## 3. The record

The sshd drop-in's record line names the domain:

```
# celikpanel-entry user=<account> subscription=<id> domain=<id> ssh=0|1 [readonly=1] name=<domain>
```

`name` is required and validated: lower-case letters, digits, hyphens and
dots, at least one dot, labels of 1 to 63 characters, 253 at most. A line
without a valid `name` is not read: the drop-in counts as unreadable, exactly
like any other line the Agent cannot read, and nothing is opened or saved
until it is put right. No database table and no other file records the
layout.

| Way in | Written |
|---|---|
| SFTP only | `ChrootDirectory …/access/<account>`, `ForceCommand internal-sftp -d /<domain> -u 0027` (`-R` while the disk is full) |
| Command line | jail in the root, the jail's `passwd` home and profile `HOME=/<domain>` |
| FTP | `local_root=…/access/<account>` |

No `Subsystem` line inside a `Match` block: SFTP of a command-line account
uses the server's own subsystem.

## 4. What each way starts in and lists

| Way in | Starts in | `/` lists |
|---|---|---|
| SFTP, account without the command line | `/<domain>` | the domain's folder |
| SFTP, account with the command line | `/` (the server's own subsystem has no start folder; the account's passwd home is not inside the root) | as below |
| Command line | `/<domain>` (the jail's profile changes there) | the domain's folder and the jail's folders |
| FTP | `/` (vsftpd starts at `local_root`) | the domain's folder, and for a command-line account the jail's folders |

vsftpd's `hide_file` is not written. It matches a name in every folder, not
only in the root, so hiding `bin` or `lib` would also hide a site's own
`app/bin`; and the Agent cannot prove that the installed vsftpd accepts it in
a per-user file. The names in `/` belong to the account itself and lead to
nothing outside its root.

The start folder the screen shows is the Agent's (`/<domain>`); without the
Agent's answer the screen shows no start folder and never builds one. For an
account with the command line the screen shows `/` as the start folder and
names `/<domain>` as the site's folder in it: its SFTP and FTP start in `/`,
and so does a command given to SSH without a login shell (the jail's profile
is read only by a login shell; the check on real systems of 14 December 2026
saw `/` for both).

**What a customer or a reseller reads** (reviews A-M1 and B-S4, 14 December
2026). The Panel names each planned change's sentence itself (`say` and its
values, `cmd/panel/file_access_sentences.go`). Its answers to a caller who is
not the administrator leave out the account's root (`chroot_dir`), every
change's `target` and `detail`, the review's `detail`, the state's `error` and
the Agent's words in a refusal; the screen never renders a server message for
them and gives the refusal's sentence and who acts. The administrator gets
everything. `GET /domains/{id}/hosting` gives the document root on the server
to the administrator only and to everyone else as the logins see it
(`/<domain>/public_html`); a site's log answers name the log file to the
administrator only.

## 5. Order, refusals and put-back

Before anything changes, opening or saving access is refused, and nothing is
made, when the root cannot be the account's own:

| Refusal | Cause | Who acts, next action |
|---|---|---|
| `view_name_invalid` | the site's domain name cannot name a folder | a fault in CelikPanel; reported with the site's name |
| `view_group_shared` | the account's group has other members | the administrator takes them out of the group, then saves again |
| `view_unit_owner` | the account's unit was changed by hand | the administrator removes it or puts CelikPanel's version back, then saves again |
| `account_mismatch` | the account's home is not this site's folder, the site's folder does not carry this site's mark (`trusted.celikpanel.site`, `docs/TENANT-ISOLATION.md` §3b), or the record names the account for another site | CelikPanel opens, changes and closes nothing of it, turning access off included; the administrator reads the server's own words, compares the account, the folder and the record on the server and closes the other access by hand (`docs/OWNER-INDEPENDENCE.md`) |
| `view_failed` | the unit cannot be read, or a later step fails | the administrator reads the server's own words (and `sudo systemctl status celikpanel-files-<account>`) |

The administrator reads the cause and the fix; a customer and a reseller read
that their provider puts it right, without a path, a unit or a number. The
review before a change says the same as the change.

For one account:

1. The root and the mount point are made.
2. The unit is written (or found unchanged), enabled and started; the mount is
   proved.
3. For a command-line account, the jail is prepared in the root.
4. The drop-in names the root: written, `sshd -t`, `sshd -T -C user=…`
   compared with what it must apply, ssh reloaded.
5. The FTP folder file `local_root=<root>` (where vsftpd's configuration is
   CelikPanel's).

A failure at 1–3 takes the new root and unit away again and opens nothing,
not even the empty root. A failure at 4 puts the previous drop-in back and
takes the new root away. An FTP failure keeps today's meaning: FTP is put back
and the screen warns; SFTP stays open.

**A refusal at 1–4 leaves the account as it was (lab fix round, 15 December
2026; the real-system check of 14 December found an SSH configuration that
`sshd -t` refused leaving the account with the no-login shell while every page
said "Access is open").** What closes a way in runs before the drop-in (the
login shell, the lock); a refusal of any later step up to the drop-in's proof
puts them back in reverse (the shell the account had, `usermod -U` for the
lock), takes away command-line tools this change made in a root that stays,
and says so in the administrator's detail. Two closing steps stay, as they only
close: the site group (SSH refuses its members outside their own block) and an
empty password replaced by no password (or a transfer's revocation). The
Agent remembers the reason of the account's last refused change until a later
change of it goes through or the Agent starts again; the state answer carries
it (`last_refused`) and the administrator's page shows it as a note, also when
the customer pressed. Not put back: a failure after the drop-in's reload (the
password step that opens, FTP, Fail2ban), where the new drop-in is already in
force.

## 6. The ends

Access turned off, the site deleted, the subscription transferred (which turns
access off): after the drop-in no longer names the root, **the account's open
sign-in sessions are ended first** (below), then the unit is stopped, disabled
and removed, everything attached below the root is taken off (lazily if
something still holds it; repeated, at most eight rounds, until the mount
table shows nothing under the root), and the root is removed with the jail in
it, by descriptor (below). On a site's deletion this happens before the site's
account is removed; if it fails, the account is kept and the deletion reports
the step. An owner-changed unit file is kept; on a site's deletion the site's
folder is detached and the root removed all the same, and the administrator
reads that the unit file was kept and can be removed.

The command line turned off with access kept ends the open sessions, then
takes the jail's folders out of the root. If an earlier turning off was
stopped by a session, the next save takes them out.

**What ends.** Ended, and proved gone before anything is detached or removed:
the account's SSH and SFTP sessions and the FTP server's processes that run as
the account. A process is told apart by its control group, never by the
account alone: a sign-in session's own scope (`session-<n>.scope`), the SSH
server's unit (`ssh.service`, `sshd.service`, or an instance of a
socket-started server) or the FTP server's unit (`vsftpd.service`). **Not
ended**: the site's own programs, which run as the same account: its PHP
service, its Node.js and service applications, its scheduled tasks, and the
account's own service manager. Every step that closes NEW sign-ins runs
before the sessions are ended (14 December 2026): the account's lock and
shell, the keys file, the SSH drop-in and its reload, FTP's own files, and on
a transfer the additional FTP logins' passwords. So when the session step is
reached, no new SSH, SFTP or FTP session can start in any of the three ways.
The additional FTP logins of the site run as the account's own uid, so their
open sessions end together with the account's. A session that cannot be ended
makes the change **incomplete** (`incomplete: sessions_open`, not a refusal:
something was changed), with the closing that applies (`sign_in`: access off;
`command_line`: the command line off; `credentials`: a transfer's revocation of
the earlier owner's password and keys); nothing is detached or removed, and a
repeated save goes on. The state the screen reads says the same, from the
server itself (`closing`: the account has no access but its root is still
there, or has no command line but its folders are still in its root), so
access is shown neither as open nor as fully closed.

**A site's deletion** (14 December 2026, review S6) ends every process of the
account, not only its sessions, since the site is going, in this order:
(1) sign-in is closed: the account is locked and expired (`usermod -L -e 1`:
no password, key or FTP sign-in passes the system's account check), its line
leaves the record (keys file, FTP file, SSH line, FTP user list) and its
additional FTP logins lose their passwords; since the lab fix round of 15
December 2026 (a new SFTP session was accepted 0.66 s after a deletion
began) this is the first thing the deletion does after the proof of the
site's folder and the closing of its tool steps, before the web server file,
the programs, the PHP service, the limits and the tasks; (2) every process of the
account's uid, its sessions and its FTP logins' sessions included, is ended
through a descriptor of it (pidfd), read again first, SIGTERM and after two
seconds SIGKILL, and the process list is read again until none of the uid is
left (bounded at twenty seconds; an ended process waiting for its parent holds
nothing and is not counted, but a process whose first thread ended while
another still runs is not ended and gets the signal); (3) only then are the
folder detached and the root removed; the home's top folder is made root's and
closed (0700, on a descriptor opened beneath the sites folder) and then the
account is removed, so a home that stays for any reason is never reachable by
a later account that gets the same uid. The site's home is removed, by
descriptor and never into a mount, only when the account is gone: its removal
succeeded, there was no account, or the removal reported a failure and the
account is gone all the same (`userdel -r` refuses a home it does not own). A
home that cannot be removed stays root's and closed. A process that cannot be
ended stops the deletion there (`processes_left`): sign-in is closed, the web
server file went at the start of the deletion so the site no longer answers,
and the account, its files and its access folder are kept; the next deletion
goes on from there.

| State | Cause | Who acts, next action |
|---|---|---|
| `sessions_open` (incomplete) | an open sign-in of the account could not be ended | the administrator reads the account and the command that ends it (`sudo loginctl terminate-user <account>`), then saves again; a customer or a reseller reads that new sign-ins are closed and that their provider ends the session, then they save again |
| `closing`, `root_left` | a program of the account still uses the access folder (an open session, or the site's own PHP, applications or scheduled tasks), or the folder is larger than one pass | the administrator reads the account and the command that ends every program of it (`sudo pkill -KILL -u <account>`; the site's programs start again by themselves), then saves again at once; a customer or a reseller reads that their provider finishes it, then they save again |
| site deletion `site_processes_left` | a process of the site's account could not be ended | the administrator reads the account, the command that shows what still runs (`ps -o pid,stat,args -u <account>`) and the one that ends it, then retries the deletion; a customer or a reseller reads that the deletion stopped and that their provider finishes it |

A site being deleted refuses every access change for its account
(`site_being_deleted`: everyone reads that the site is being deleted and that
nothing was changed) from the moment its folder is taken away until the
account and its records are gone, so no access change makes its root again in
between. An access change for a site whose folder is missing or does not carry
CelikPanel's mark of this site is refused as `home_not_proved` (nothing was
changed); a transfer's revocation stopped by it names that case: the earlier
owner's password and keys still work until the administrator puts the site's
folder right or deletes the site, then the step is retried. An account list
the server cannot read is never taken as "no account": the state says that
the account's existence is not known (`unreadable`), a change is refused as
`account_unreadable` (nothing was changed), a transfer's revocation is an
unknown result that CelikPanel tries again by itself, and a site's deletion
keeps the home of an account it cannot read. A transfer's revocation refused
for any other reason names the reason in fixed plain words (why, who acts, how
the step goes on); the server's own answer, which can name server paths or
another site, goes to the Audit log only, never to the new owner.

**Removal by descriptor.** The root is removed by `removeTreeBeneath`
(`cmd/agent/tree_walk_linux.go`): the parent (`/var/www/celikpanel/access`) is
reached by a walk from `/` in which every folder is root's and not writable by
others; each folder below is opened with `openat2` relative to its parent's
descriptor, beneath it, following no link and crossing no mount; what was
listed and what was opened are compared (device, inode, type); a folder that is
the root of a mount (statx), or on another device, is never entered and never
removed (`a mount`), and one that changed between listing and opening (a link
swapped in) is not entered (`changed`): the rest of the tree is removed and
that name stays for the next attempt. A mode is changed only on an open
descriptor (`fchmod`), never by path; entries are removed with `unlinkat`
relative to the parent's descriptor. There is no depth at which the removal
stops: the walk keeps a verified chain of the folders it is in (each one's
name, device and inode) with at most 16 of them open at once; a folder whose
descriptor was closed is opened again from the nearest open folder above it,
one folder at a time beneath the one above, and compared with what it was
(never a path, never `..`). The deepest folder is emptied a batch of names at
a time and then removed beneath the folder above. One walk looks at no more
than 250 000 entries and removes every entry it looked at, so a larger tree is
removed over several saves, each going on from where the last stopped, once
nothing keeps filling it. A jail's top folders (command line off) go the same
way. Turning the command line or sign-in off does not end the site's own
programs (above), and those that are not in a sandbox of their own reach the
jail's `tmp` as the account; one that keeps creating names there or moving
them about keeps every save from finishing until it is stopped (review SF7,
14 December 2026). The mount table is
still checked first, and a root that still has something attached is left.

What a person reads when the removal stops (`root_left`), or when a closing
is not finished (`closing`): sign-in is already closed. The administrator
reads the account (and its access folder), what can keep it busy (an open
session, or the site's own PHP, applications or scheduled tasks) and the
action: end every program of the account (`sudo pkill -KILL -u <account>`;
the site's units restart by themselves, `Restart=on-failure`, its PHP-FPM
workers are started again by their pool, and its scheduled tasks run at their
next time, so the site may not answer for a few seconds), then save again at
once (or delete the site again); the removal goes on from where it stopped.
If it stays, `ps -u <account>` shows which program of the site holds the
folder, and that is put right in the site. Ending a sign-in
session (`loginctl terminate-user`) does not stop the site's own programs, so
it is not the action here. A customer and a reseller read that
sign-in is closed, that their provider finishes the removal and that saving
again goes on with it.

**Other root-side steps over account-writable trees** (review A-B1, 14
December 2026), and why each is safe:

| Step | Where | Why it is safe |
|---|---|---|
| Removing an account's root, a jail's top folders | `access/<account>` | by descriptor, above |
| Making the root and the mount point | `access/<account>`, `…/<domain>` | made by root in `access` (root's 0711), before any way in is opened; the root itself is root's 0750 and nothing in it is the account's |
| Preparing the jail | `access/<account>/bin`, `etc`, `lib*`, `usr`, `dev`, `tmp` | every folder root's 0755 except `tmp` (1777, made empty by root); nothing is written below `tmp`, and the jail's files are copied into root's folders only |
| An additional login's jail | `/run/celikpanel-ftp/<login>`, `…/files` | made, changed (owner, mode) and removed by root (`internal/sandboxbind/ftp_linux.go`) only where every folder on the way is root's and writable by root alone (`/run` root's, `/run/celikpanel-ftp` root's 0711, the jail root:<site group> 0750, `files` root's 0700 until the bind); each is checked to be a real folder of root's before it is changed; removal is `rmdir` of empty folders after every mount is taken off |
| Taking mounts off | `…/<domain>` | `umount` of the mount point by path; the account cannot replace the mount point (the root is root's 0750) |
| A site's home | `sites/<domain>` | Go's `os.RemoveAll` works by descriptor on Linux (`openat` with `O_NOFOLLOW`, `unlinkat` on the open parent), after sign-in was closed, every process of the account was proved ended and the account was removed (or there was none); the sites root is root's |
| A site's staging folders | `sites/.wordpress-stage-<id>-*`, `.app-stage-<id>-*` | by descriptor (`removeTreeBeneath`), only names of the deleted domain's id |
| Counting the disk use of `access/<account>` | the jail's `tmp` | by descriptor, never following a link and never crossing the bind (section 7) |

An account that no longer exists leaves the record at the next save of any
site's access; its unit and its own root are taken away by the same rule,
after the drop-in no longer names it (review A-M2 a). An account of that name
that exists with another home is not the record's, and nothing of it is
touched. "No longer exists" means the system's account list was read and does
not have it: when the list cannot be read, the line stays as it is and the
change list says that it is not known whether the account still exists. When a
site is added, a record line of its account's name left by an earlier site
(with its keys and FTP files) is taken out before the account is made, so the
new account never inherits it.

A suspended subscription keeps the root: the account is closed by its expiry
date as before, and nothing has to be rebuilt when it resumes.

Two sites of one subscription have two roots and do not see each other.

**A site moved to another subscription** is not a feature of CelikPanel. If it
is built, it must, for an account with access: rewrite the record line's
`subscription` and `domain`, the unit's `RequiresMountsFor` and the bind's
source, restart the unit and prove it, then re-render the drop-in. The
account's root and its name do not depend on the subscription.

## 7. The owner's own backups

The roots are views of the sites' folders, not copies. A `tar`, `rsync` or
`rm -r` of `/var/www` crosses into them (a bind of the same file system):
leave `/var/www/celikpanel/access` out of your own backups, and never delete
inside it. The `README` there says the same. CelikPanel's own disk count walks
the sites' folders, and in each account's root only the jail's `tmp` (what the
account can store there), by descriptor: it never follows a link and never
crosses the bind, so a site's files are counted once (review A-S1, 14 December
2026). The count has no depth at which it gives up: it uses the same verified
chain as the removal (section 6) and never renames or changes anything. The
`tmp` is counted with the site's disk use. A count made while the account
moves files about in `tmp` can miss what was moved during it, and the count
does not notice that (review SF1, 14 December 2026; counting by owner through
the file system would settle it). One count looks at no more than 250 000
entries; when the `tmp` holds more, the
answer keeps the bytes counted so far and names the site as "too large to
count". A subscription with a disk limit is then treated as over its limit
for uploads until a whole count succeeds (no countdown starts, since the number
is not known): the customer reads that the temporary folder of the site's
command-line access holds too many files to count and that uploads are
restricted until they delete what they do not need there; the administrator
reads the same with the site's name. Without a disk limit nothing is
restricted, and only the administrator reads it.

On Ubuntu, `ssh.socket` starts `ssh.service` on the first connection. The
unit is ordered before `ssh.service` and `sshd.service`, so a service start
queued at boot waits for it; a connection that arrives before the unit has
attached would meet the closed mount point ("Permission denied"), never
another folder. The reboot check of section 9 confirms the order.

## 8. Other accounts of the subscription

Saving one site's access still checks the subscription's other site accounts
(the request's `Reconcile`): each is in the group of site accounts that the
drop-in's deny block relies on, has the no-login shell unless it has the
command line, and has no empty password. None of this depends on a shared
root; it keeps an account without its own block from signing in.

## 9. Real-system checks (open)

On a newly installed Debian 13 and Ubuntu 24.04, with OpenSSH `sftp` and
`ssh`, `lftp` with forced TLS, and FileZilla (SFTP and FTP over TLS, a new
entry without a folder):

- SFTP-only account: `pwd` shows `/peptamino.net`; FileZilla's path bar too;
  `cd ..` lists only `peptamino.net`.
- FTP: lands in `/`, lists the domain's folder; after `cd peptamino.net`,
  `PWD` shows `/peptamino.net`.
- Command-line account: `pwd`, `realpath .`, `readlink -f .` show
  `/peptamino.net`; `ls /` shows the jail's folders and the domain only; its
  SFTP start.
- `sshd -T -C user=<account>,host=localhost,addr=127.0.0.1` shows the root and
  `internal-sftp -d /peptamino.net -u 0027`.
- Refused: creating, renaming or removing anything in `/`; removing or
  replacing the mount point; `umount`; any path of another site; another
  site's account and `www-data` entering the root from the host; a sandboxed
  program of the same site seeing `/var/www/celikpanel/access`.
- Reboot with the Agent and the Panel stopped: the unit attaches before sshd
  and vsftpd; all three ways work. Reboot with several views and sites: after
  the first site starts, `findmnt -o TARGET,PROPAGATION` shows
  `/var/www/celikpanel/access` once, shared, and each view once below it.
- The unit masked: sign-in works, `/peptamino.net` answers "Permission denied";
  the screen shows the reason and, to the administrator, the command.
- An owner-changed unit and a shared group: access is refused with the reason,
  nothing is left under `/var/www/celikpanel/access/<account>`.
- Site deletion leaves no unit, root, mount (`findmnt`) or account; two sites
  of one subscription each see only their own folder; a full disk still
  applies `-R` and `write_enable=NO`; suspension and transfer still close the
  account.
- Side effects: the subscription's disk count unchanged; a WordPress install
  and publication on a site with access; a backup restored into a site with
  access; additional logins still start in `/files`.
