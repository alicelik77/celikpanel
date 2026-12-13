# File access shows the site under its domain name

*Design note, 13 December 2026. D-052 (the owner's order), D-022 (owner
independence), D-024 (operation guidance), D-025 (resilience contract).
In source with component tests; the real-system checks of section 10 are
open.*

A person who connects to a site's files with SFTP, FTP or the command line
used to land in `/7`, the site's number, inside the subscription's `sites`
folder. Now every account with file access is closed into a root of its own
that holds one folder, the site's, named after the domain: the person sees
`/peptamino.net`. The site's real home, the account's passwd home and every
path on the host stay as they were (`internal/hostingpath` is unchanged).

## 1. Layout

| Path | Owner and mode | What it is |
|---|---|---|
| `/var/www/celikpanel/access` | root:root 0711 | Passable, not listable. Holds a short `README` (English, then Turkish) for the server's owner. |
| `/var/www/celikpanel/access/<account>` | root:<the account's own group> 0750 | The account's root: the `ChrootDirectory` of SFTP and the command line, vsftpd's `local_root`. Nothing in it can be created, renamed or removed by the account. |
| `…/<account>/<domain>` | root:root 0000 while nothing is attached | The mount point. The site's home is bound onto it with `nosuid,nodev`; while it is not attached it answers "Permission denied" and shows nothing. |
| `…/<account>/<domain id>` | link, root's | Only for an account that had access before this release: `<domain id> -> <domain>`, so an address saved as `/7` in a program keeps working. A new account has no link. |
| `…/<account>/bin`, `dev`, `etc`, `lib*`, `usr`, … | root's | Only for an account with the command line: the jail's tools, as they were in `sites/` before. |

The account's group is its own (`useradd`'s private group). The Agent proves
it (`sandboxbind.LocalGroupPrivate`) before it gives an account a root; an
account whose group has other members keeps the earlier layout and the screen
says why (`group_shared`).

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

[Service]
Type=oneshot
RemainAfterExit=yes
ExecStart=/usr/bin/mount --bind -o nosuid,nodev <site home> <mount point>
ExecStart=/usr/bin/mount -o remount,bind,nosuid,nodev <mount point>
ExecStop=/usr/bin/umount <mount point>
ExecStopPost=-/usr/bin/umount -q <mount point>

[Install]
WantedBy=multi-user.target
```

The second `ExecStart` applies the flags to the bind itself (older util-linux
ignores them on the first call). A unit the owner changed is detected by its
seal, kept, named on the administrator's screen and never overwritten.

**Proof.** Before anything names the root, the Agent reads
`/proc/self/mountinfo`: the mount point must be there with `nosuid` and
`nodev`, and it must be the site's home (same device and inode). A unit that
stays active after its mount was taken away by hand is restarted once.

## 3. The record

The sshd drop-in's record line gains optional keys:

```
# celikpanel-entry user=<account> subscription=<id> domain=<id> ssh=0|1 [readonly=1] [name=<domain> view=1 [old=1]]
```

`view=1` means the account is in its own root; `name` is the domain (validated:
lower-case letters, digits, hyphens and dots, at least one dot, labels of 1 to
63 characters, 253 at most); `old=1` means the link from the number exists. A
line without them renders exactly as before. The previous release's reader
ignores keys it does not know, so it reads a new line as the earlier layout
(section 8). No database table and no other file records the layout.

| Way in | Earlier layout | Own root |
|---|---|---|
| SFTP only | `ChrootDirectory …/subscriptions/<id>/sites`, `ForceCommand internal-sftp -d /<domain id> -u 0027` | `ChrootDirectory …/access/<account>`, `ForceCommand internal-sftp -d /<domain> -u 0027` (`-R` while the disk is full) |
| Command line | jail in `sites/`, home `/<domain id>` | jail in the root, the jail's `passwd` home and profile `HOME=/<domain>` |
| FTP | `local_root=…/sites` | `local_root=…/access/<account>` |

No `Subsystem` line inside a `Match` block: SFTP of a command-line account
uses the server's own subsystem, as before.

## 4. What each way starts in and lists

| Way in | Starts in | `/` lists |
|---|---|---|
| SFTP, account without the command line | `/<domain>` | the domain's folder, and the number's link for an account that had access before |
| SFTP, account with the command line | `/` (the server's own subsystem has no start folder; the account's passwd home is not inside the root) | as below |
| Command line | `/<domain>` (the jail's profile changes there) | the domain's folder, the link if any, and the jail's folders |
| FTP | `/` (vsftpd starts at `local_root`) | the domain's folder, the link if any, and for a command-line account the jail's folders |

vsftpd's `hide_file` is not written. It matches a name in every folder, not
only in the root, so hiding `bin` or `lib` would also hide a site's own
`app/bin`; and the Agent cannot prove that the installed vsftpd accepts it in
a per-user file. The names in `/` belong to the account itself and lead to
nothing outside its root.

## 5. Order and put-back

For one account (opening access, or the move of section 6):

1. The root, the mount point and, for a moved account, the link are made.
2. The unit is written (or found unchanged), enabled and started; the mount is
   proved.
3. For a command-line account, the jail is prepared in the root.
4. The drop-in names the root: written, `sshd -t`, `sshd -T -C user=…`
   compared with what it must apply, ssh reloaded.
5. The FTP folder file `local_root=<root>` (where vsftpd's configuration is
   CelikPanel's).

A failure at 1–3 takes the new root and unit away again and opens nothing. A
failure at 4 puts the previous drop-in back (the existing path) and takes the
new root away. In the move, a failure at 5 puts the previous drop-in back,
checks it with `sshd -t`, reloads ssh and takes the new root away; the account
keeps the layout it had and is tried again at the next start. When access is
opened, an FTP failure keeps today's meaning: FTP is put back and the screen
warns; SFTP stays open.

The screen gives the reason, who acts and the next action. Only the
administrator reads the unit and `sudo systemctl status celikpanel-files-<account>`.

## 6. The move of existing accounts

After the owner installs this release, the Panel asks the Agent to move every
account that has access in the earlier layout (`Agent.MoveFileAccessViewsV1`,
capability `file_access_view_v1`), some minutes after its start, in its own
job (`file_access_view`), with the background mutation lease, never while an
update is being admitted or installed (the Panel's check and the Agent's own
check of the update records). The Panel sends each hosting site with its
domain; the Agent decides from the drop-in's record.

- An account whose record says `view=1` is left as it is, so the move can run
  at every start.
- An account is kept in the earlier layout, and its access page says why, when
  vsftpd's configuration or its FTP folder file was changed by hand
  (`ftp_owner`), when its unit was changed by hand (`unit_owner`), or when its
  group has other members (`group_shared`). A drop-in the owner changed stops
  the move for the whole server; the access page already says so.
- A moved account gets the link from its number (`old=1`).
- Sessions already open keep their earlier root until they reconnect.
- The earlier command-line jail in a subscription's `sites` folder goes only
  when no account of that subscription is still in the earlier layout and no
  running process has its root there; otherwise a later start removes it.

Each account's outcome is in the audit trail (`file_access.view_moved`,
`view_kept`, `view_failed`). An Agent older than the Panel does not offer the
capability and nothing is asked.

## 7. The ends

Access turned off, the site deleted, the subscription transferred (which turns
access off): after the drop-in no longer names the root, the unit is stopped,
disabled and removed, everything attached below the root is taken off (lazily
if an open session holds it), the mount table is read again, and the root is
removed. The removal never crosses a mount: it checks the mount table first,
and it refuses any folder that is the root of a mount (statx), because a bind
of the same file system has the same device number. On a site's deletion this
happens before the site's account is removed; if it fails, the account is
kept and the deletion reports the step. An owner-changed unit is kept and
logged; the deletion goes on.

A suspended subscription keeps the root: the account is closed by its expiry
date as before, and nothing has to be rebuilt when it resumes.

Creating the same domain again gives a new root without the number's link. Two
sites of one subscription have two roots and no longer see each other's
numbers.

**A site moved to another subscription** is not a feature of CelikPanel. If it
is built, it must, for an account with access: rewrite the record line's
`subscription` and `domain`, the unit's `RequiresMountsFor` and the bind's
source, restart the unit and prove it, then re-render the drop-in. The account's
root and its name do not depend on the subscription.

## 8. Rollback to the previous release

The previous Agent reads a `view=1` line as the earlier layout. Until it
writes the drop-in again, sshd and vsftpd keep using the account's root, which
stays attached by its unit. At its next save of any site's access it renders
every account in the earlier layout, prepares the jail in `sites/` again for
command-line accounts and writes `local_root=…/sites`. The roots and units
stay behind, attached and harmless; installing this release again finds them
and moves the accounts again without changing them.

## 9. The owner's own backups

The roots are views of the sites' folders, not copies. A `tar`, `rsync` or
`rm -r` of `/var/www` crosses into them (a bind of the same file system):
leave `/var/www/celikpanel/access` out of your own backups, and never delete
inside it. The `README` there says the same. CelikPanel's own disk count walks
`subscriptions/<id>` only and is not affected.

On Ubuntu, `ssh.socket` starts `ssh.service` on the first connection. The
unit is ordered before `ssh.service` and `sshd.service`, so a service start
queued at boot waits for it; a connection that arrives before the unit has
attached would meet the closed mount point ("Permission denied"), never
another folder. The reboot check of section 10 confirms the order.

## 10. Real-system checks (open)

Debian 13 and Ubuntu 24.04, with OpenSSH `sftp` and `ssh`, `lftp` with forced
TLS, and FileZilla (SFTP and FTP over TLS; one new entry without a folder, one
saved entry with `/7`):

- SFTP-only account, new entry: `pwd` shows `/peptamino.net`; FileZilla's path
  bar too; `cd ..` lists only `peptamino.net` (and `7` for an older account).
- FTP: lands in `/`, lists the domain's folder; after `cd peptamino.net`,
  `PWD` shows `/peptamino.net`.
- A saved `/7` (SFTP and FTP) opens; the path bar then shows `/peptamino.net`.
- Command-line account: `pwd`, `realpath .`, `readlink -f .` show
  `/peptamino.net`; `ls /` shows the jail's folders and the domain only; its
  SFTP start.
- `sshd -T -C user=<account>,host=localhost,addr=127.0.0.1` shows the root and
  `internal-sftp -d /peptamino.net -u 0027`.
- Refused: creating, renaming or removing anything in `/`; removing or replacing
  the link or the mount point; `umount`; any path of another site; another
  site's account and `www-data` entering the root from the host; a sandboxed
  program of the same site seeing `/var/www/celikpanel/access`.
- Reboot with the Agent and the Panel stopped: the unit attaches before sshd
  and vsftpd; all three ways work.
- The unit masked: sign-in works, `/peptamino.net` answers "Permission denied";
  the screen shows the reason and, to the administrator, the command.
- Site deletion leaves no unit, root, mount (`findmnt`) or account; the same
  domain again gives a root without the link; two sites of one subscription
  each see only their own folder; a full disk still applies `-R` and
  `write_enable=NO`; suspension and transfer still close the account.
- Update from the previous release with accounts that have access: the move
  runs by itself; saved `/7` entries work; an owner-changed drop-in or FTP
  configuration is left alone and the access page says why.
- Rollback to the previous release: the earlier layout at the next save;
  connections work.
- Side effects: the subscription's disk count unchanged; a WordPress install
  and publication on a site with access; a backup restored into a site with
  access; additional logins still start in `/files`.
