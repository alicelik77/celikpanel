# Remote backups

*alpha.118 · owner request "uzak yedek" · [Türkçe](REMOTE-BACKUPS.tr.md)*

A backup on the server's own disk does not survive losing the server. A **destination** is
storage you control somewhere else. CelikPanel can send backups there, encrypted with a
passphrase that only you keep, and bring them back.

**What is built.** It supports two kinds of destination:

- **S3-compatible object storage.** This covers AWS S3, Backblaze B2 (S3 API), Wasabi, MinIO and
  Cloudflare R2.
- **SFTP servers.**

On top of these you get the following:

- A connection test that writes, reads and deletes a small object before a destination is saved.
- Sending a backup by hand ("Also send to…").
- Schedules per site, plus every-site schedules for the administrator, with a simple daily and
  weekly retention.
- A list of the backups held at the destination.
- Restore through the existing restore path.

The site backups described here are native Go inside the panel. CelikPanel runs no external tool
for them. The **remote copies of the mail** (23 December 2026) are the exception: they are made by
`restic` from the system's own packages, see [Remote copies of the mail](#remote-copies-of-the-mail).

**What is not built.**

- **Incremental site backups.** Every remote copy of a site is a full package.
- **Resuming an interrupted upload part-way after a panel restart.** The operation runs again
  under the same id and sends the package again.
- **Restoring onto a different server or into another site through the panel.** For that, use
  the steps in [Restore without CelikPanel](#restore-without-celikpanel).

## Owner independence

- **Your local backups are not changed.** They and their schedules work exactly as before.
  Remote copies are an addition.
- **Scheduled sending is panel automation.** If the panel is removed, nothing more is sent. What
  was already sent stays at your destination and opens without CelikPanel: it is an OpenPGP file
  and the distribution's own `gpg` opens it.
- **CelikPanel never deletes a remote copy except under the retention you set.** The retention of
  a schedule removes only that schedule's own older copies. It never touches copies you sent by
  hand or copies made by another schedule. Removing a destination from the panel leaves
  everything stored there.

## Who can use it

| Who | What they can do |
|---|---|
| Administrator | Adds **server-wide** destinations. Uses them for any site. May **offer** each one to accounts. Sets every-site schedules. |
| Reseller, customer | Adds **own** destinations only with the permission **Own remote backup destinations** (`remote_backup_destinations`, D-042). Can always choose a destination the administrator offers. |
| Additional users (team) | Do not manage destinations. |

- **The server enforces every rule.** The screens only hide what is not allowed.
- **Removing a right does not stop running schedules (D-042 P5).** Only new choices are refused.
- **After a subscription transfer, the previous owner's destination stops holding the site's
  backups.** The next run stops with "destination not available", so the new owner's data never
  goes to someone else's storage.
- **A reseller's or customer's own destination must be a public address of another machine**
  (9 December 2026). The panel refuses, with the code `REMOTE_DESTINATION_NOT_ALLOWED`:
  - this server's addresses that the panel can see: the addresses on its network cards, the
    server address settings in the Panel's environment (`CELIKPANEL_SERVER_IP`,
    `CELIKPANEL_SERVER_IPV6`) or, without them, the main addresses it detects, and the address
    server setup recorded;
  - loopback, private, shared, link-local, cloud metadata and reserved ranges, including one
    cloud provider's platform address in public space (`168.63.129.16`);
  - the IPv6 forms that carry such an IPv4 address (IPv4-mapped, IPv4-translated, NAT64
    `64:ff9b::/96` and 6to4), and all of `::/96`;
  - a name that points to any of these.

  It judges the address as written before anything is sent, and again the address really
  connected to, so a name that starts pointing inside later is refused too. The rule is the one
  a proxy site's upstream follows (`internal/netguard`). The administrator's destinations,
  server-wide or offered to accounts, may be on the private network; for storage there, the
  administrator adds it and offers it to accounts.
- **Who sees a refusal, and where.** On a test or a save, the person adding the destination sees
  it at once; nothing is saved and nothing is sent. A destination saved earlier is not changed or
  removed. When one of its runs (a send, a scheduled run or a restore) is refused, the site's
  Backups tab shows it on that operation, and the destination's owner also sees it on their own
  destinations screen (My account, "Last check did not pass"), in place of an earlier passed
  test. A refused scheduled run sends nothing and leaves the site without that schedule's remote
  copy; the local copy made for that run is removed, and the site's own local backups and their
  schedule are untouched. A refused restore downloads nothing and leaves the site as it was. The
  administrator does not see accounts' destinations; the activity log has one entry per refused
  run.
- **Technical details are the administrator's.** Everyone reads the refusal in their own
  language. The server's own English text (the host as written, what was refused) is in the
  answers to the administrator only; a reseller, a customer, a team member and the administrator
  in "Log in as" get the code's sentences and no Technical details.
- **When this server's addresses cannot be read**, an account's destination is not connected to
  (code `REMOTE_ADDRESS_UNCHECKED`, an unmet prerequisite for the administrator): nothing is
  sent, trying again later is the way on, and the Panel's log names the cause once. The
  administrator's destinations do not depend on it.
- **Such a destination uses no proxy.** An account's S3 destination is connected to directly, so
  on a server that reaches the internet only through a proxy, it fails as unreachable.
- **Not covered by the rule.** These cannot be known from this server, and are not refused:
  - an address that reaches this server but is on none of its network cards, unless the owner
    names it in the server address setting in the Panel's environment (`CELIKPANEL_SERVER_IP` or
    `CELIKPANEL_SERVER_IPV6`, one address each);
  - a provider's private network that uses public address space;
  - a network's own NAT64 prefix (only the well-known and local-use prefixes are known);
  - other machines that trust this server by its address.

  The refusal also tells a name that points inside apart from a name that does not resolve; it
  never tells whether anything listens at the address.

## Encryption and the passphrase

Every object is encrypted on this server before it is sent. The format is OpenPGP symmetric
encryption (RFC 4880):

- AES-256 cipher.
- Iterated and salted SHA-256 key derivation.
- An integrity-protected data packet (MDC).

This is exactly what `gpg --symmetric --cipher-algo AES256` writes. `gpg` is in the official
repositories of every supported system: package `gnupg` in Debian 12/13, Ubuntu 22.04/24.04 main
and Arch core. It is normally already installed.

- **You choose the passphrase when you add the destination.** It must be at least 12 characters.
  The screen can also generate one. **Write it down and keep it away from this server.** Without
  it nobody can open these backups, and CelikPanel cannot recover it if the server is lost.
- **The panel stores the passphrase sealed** (AES-256-GCM under the panel's secret key, like
  other panel credentials), so it can encrypt scheduled backups and decrypt during a restore. It
  is never written to logs. Who manages the destination can see it again under Mail backups, after
  entering the password of their own account (and the code, with two-step sign-in); each time is in
  the activity log. In "Log in as" the password asked for is that of the account itself.
- **The passphrase of a destination cannot be changed,** because the backups already there need
  it. For a new passphrase, add a new destination.
- **Each destination shows a short check tag,** for example `3F2A-91C0`. The same tag is written
  into every backup's side file. It tells you which passphrase opens a file without revealing
  the passphrase.

The storage credentials are sealed the same way: access key secret, SFTP password or private key.
The screens show only the start and end of an access key ID.

## SFTP: the server's key

**The first connection needs a person.** The panel shows the SFTP server's key fingerprint, for
example `SHA256:…`. Compare it with the server's own fingerprint before you confirm. On the SFTP
server, run:

```sh
ssh-keygen -lf /etc/ssh/ssh_host_ed25519_key.pub
```

Confirm only if the fingerprints match. CelikPanel then pins that key.

**If the server later shows a different key, nothing is sent and the operation stops.** It stops
with "The SFTP server shows a different key". Ask the server's owner whether the key really
changed. Confirm the new fingerprint in the destination only if it did.

## Where things are stored

Paths are relative to the bucket folder (prefix) or the SFTP folder:

```
<server>/sites/<domain>-d<domain id>/manual/<backup>.cpbak.gpg
<server>/sites/<domain>-d<domain id>/manual/<backup>.cpbak.gpg.json
<server>/sites/<domain>-d<domain id>/schedule-<n>/<backup>.cpbak.gpg
```

- `<server>` is this server's name, fixed the first time a remote backup is made. Several
  servers can share one bucket.
- The **`.json` side file** is plain text. It holds:
  - the site, the backup type and the creation time;
  - the sizes and SHA-256 of the encrypted file and of the decrypted file;
  - the passphrase check tag;
  - the decryption command.

  It holds no secret.

## Checks

- **Upload to S3.** Each request carries the SHA-256 and MD5 of its data, and the storage itself
  refuses damaged data. Large backups go up in parts of 16 MiB or more. A failed part is sent
  again from memory. A failed upload is cancelled, so no partial object is left. After the
  upload, the panel reads back the size and compares the storage's checksum (ETag) with the MD5
  of what was sent, where the storage reports one.
- **Upload to SFTP.** The file is written under a temporary hidden name and read back in full. It
  is compared by size and SHA-256, and only then renamed into place.
- **Restore.** The whole object is downloaded and checked:
  - against the SHA-256 in the side file;
  - by the integrity check inside the OpenPGP file;
  - against the decrypted SHA-256.

  The Agent then checks the package again before anything is restored: its size and SHA-256, that
  it belongs to this site and subscription, and every payload's SHA-256. The restore then uses
  the same path as a local restore: a safety backup of the current state is kept first, and the
  disk quota applies.

  These checks prove that the file is intact, not who wrote it: whoever holds the destination
  and its passphrase can change a package. So a package never gets more than its site's own
  rights (20 November 2026): its database dumps are loaded with each database's own user, never
  as the database server's administrator (see "SQL from a file" in
  [DATABASE-USERS.md](DATABASE-USERS.md)).

## Operations and what they tell you

- **One operation at a time.** Every send and every restore is an operation with a lasting id
  (`rb-…`), and the panel runs them one after another.
- **Watching never starts anything.** A page that follows an operation only reads it, so it can
  never start a second upload. The same request sent twice gets the same operation.
- **A restart continues the same operation.** If the panel restarts during an operation, the same
  operation is checked and continued.
- **Each operation shows the reason, who acts, the next action and how work resumes (D-024).**
  Every failure falls into one of these classes:

  - **Unmet prerequisite.** Something must be corrected first, for example:
    - credentials refused;
    - no permission in the bucket;
    - bucket or folder missing;
    - host key changed;
    - storage full;
    - server clock wrong;
    - disk quota reached;
    - destination removed or not available for this site;
    - an account's own destination at an address that is not a public address of another
      machine, or this server's own addresses could not be read to check it.
  - **Verified failure.** For example:
    - the integrity check failed;
    - the passphrase does not open the file;
    - the package was refused by this server.
  - **Result unknown.** The storage could not be reached, or the panel restarted. CelikPanel tries
    again by itself, at most 3 attempts with growing waits. The last failure is kept and shown
    while it retries.

## Schedules and retention

- **What a schedule sets:** daily or weekly, files or full backup, and how many copies to keep.
  - **Keep N daily:** the newest copy of each of the newest N days.
  - **Keep M weekly:** the newest copy of each of the newest M calendar weeks.
- **What is never removed:** the newest copy is always kept, and a copy whose time cannot be read
  is never removed.
- **Separate local copy.** A schedule makes its own local backup for each run, sends it, checks
  it, then removes that local copy. Your local backups and their own schedule are not touched.
- **Every-site schedules (administrator):** these run the same way for every site on the server.

## Restore without CelikPanel

You need the `.cpbak.gpg` file, its `.json` side file (optional, for checking), the passphrase,
and `gpg` and `tar`. These come from the distribution's official packages (`gnupg`, `tar`).

A local backup on the server (`/var/backups/celikpanel/subscriptions/<subscription>/domains/<domain id>/*.cpbak`,
root only) is not encrypted: start at step 4. This is also the way back for a site that was
deleted and created again under the same name: the new site has a new domain id, so the
panel lists only its own backups and refuses the earlier site's package as another site's.

1. **Download** both files from the bucket or SFTP folder with any tool you like: the provider's
   web console, `sftp`, `scp`, or the AWS CLI if you already use it.
2. **Optional: check the download.** Compare the output with `encrypted_sha256` in the `.json`
   file:

   ```sh
   sha256sum full-20261103T020000.000000000Z-0123456789abcdef.cpbak.gpg
   ```

3. **Decrypt.** Put the passphrase in a file only you can read, then:

   ```sh
   install -m 600 /dev/null pass.txt && nano pass.txt
   gpg --batch --pinentry-mode loopback --passphrase-file pass.txt \
       --output site.cpbak --decrypt full-20261103T020000.000000000Z-0123456789abcdef.cpbak.gpg
   shred -u pass.txt
   ```

   A wrong passphrase, or a damaged or altered file, makes `gpg` stop with an error. Optionally
   compare `sha256sum site.cpbak` with `plain_sha256`.
4. **Unpack the package:**

   ```sh
   mkdir restore && tar -xzf site.cpbak -C restore
   ```

   You get:
   - `manifest.json`: what the package holds, with the SHA-256 of each part.
   - `payload/files.tar.gz`: the site's files (files and full backups).
   - `payload/databases/<id>.sql.gz`: one compressed dump per database (database and full
     backups).
   - `payload/home.tar.gz` (only when `manifest.json` says `"version": 3`): the site home's
     program or Python app folder `app` and each service app's folder `apps/<app>`, as
     `manifest.json` lists them under `areas` (files and full backups).
5. **Put the files back** into the site's document root (example path):

   ```sh
   tar -xzf restore/payload/files.tar.gz -C /var/www/celikpanel/sites/example.com/public_html
   ```

   **Program and app folders** (version 3 only): stop the program or app first and move its
   current folder aside, then unpack into the site home (the folder that holds
   `public_html`) and give the files to the site's own account and that account's own group,
   because the archive stores no owners (do the same for each `apps/<app>` folder). Never
   give them the site home's group: that is the web server's group, and the web server must
   not reach the program's folder. `chown "$owner:"` with the colon takes the account's own
   group. Example path:

   ```sh
   site=/var/www/celikpanel/sites/example.com
   tar -xzf restore/payload/home.tar.gz -C "$site"
   owner=$(stat -c %U "$site")
   chown -hR "$owner:" "$site/app"
   ```

   Environment files (secret values) are never in a backup: enter them again where the
   program reads them.

6. **Load each database** as the database's own user, not as root or postgres: a package that
   was kept where someone else can write may hold more than data.
   - MariaDB or MySQL (`--sandbox` refuses the client's shell and file commands,
     `--local-infile=0` stops a `LOAD DATA LOCAL INFILE` line of the file from reading a local
     file; MariaDB 10.5.25, 10.6.18, 10.11.8 or later):

     ```sh
     gunzip -c restore/payload/databases/12.sql.gz | mariadb --sandbox --local-infile=0 -u dbuser -p dbname
     ```

   - PostgreSQL: first check that the only lines starting with a backslash are `\restrict`,
     `\unrestrict` and the `\.` that ends a table's data (any other is a psql command); then load the dump in one
     transaction, the user's own objects dropped first:

     ```sh
     gunzip -c restore/payload/databases/12.sql.gz | grep -n '^\\' | grep -v -e 'restrict ' -e ':\\\.$'
     gunzip -c restore/payload/databases/12.sql.gz | psql -X -v ON_ERROR_STOP=1 --single-transaction \
         -h 127.0.0.1 -U dbuser -c 'DROP OWNED BY CURRENT_USER' -f - dbname
     ```

   The database name for each id is in `manifest.json`.

These steps work on any server with `gpg` and `tar`, with or without CelikPanel.

## Remote copies of the mail

Mail is not in the site backups. Every mailbox has nightly copies on the server; a destination can
also receive the newest of them, once a day after the night. The guide describes the use
(`docs/guide/en/19-mail-backups.md`) and the way without the panel (`docs/guide/en/31-without-panel.md`).

- **The program.** `restic`, 0.18 or later, from the distribution's official packages only: Debian
  13, Ubuntu 26.04 and later. It is installed when somebody turns the remote copy on. Older systems
  are refused with the reason. Another program can take its place in one spot (`mailBackupEngine` in
  `cmd/agent/mail_engine.go`).
- **Its box.** The Agent runs it as a temporary unit with a file system of its own: the one nightly
  copy (read only), its cache and one socket. It has no network. The Panel answers the socket and
  carries the parts to and from the S3 or SFTP destination, so `restic` never has the
  destination's credentials. It gets the passphrase on its standard input: never in an argument,
  an environment or a file.
- **One store for each mailbox**, below the destination's folder:
  `<server>/mail-<number>/<domain>-d<domain id>/box-<name>-m<mailbox id>`, in `restic`'s own layout.
  The number keeps two servers with the same name apart. A cloned machine has the same number; see
  "Another server's copies".
- **Keeping.** Old copies are removed only after the newest one was found there and the store passed
  a check. Once a week a part of the data is read back. When the administrator and the domain send to
  one destination, the larger number of each kind counts.
- **Another server's copies.** Nothing is deleted from a store while it lists a copy that this server
  did not send, which is seen from what the Panel wrote down and from the nights on this server.
  Sending goes on, and the administrator says whether this server goes on there or a new store is
  started. The same is seen after a panel database was put back from an older day. "Delete there" then
  takes only the entry away, as it does when two destinations lead to one storage.
- **Turns.** One mailbox after the other; the turn goes to the customer served longest ago.
- **Bounds.** A destination that stops answering is given up after five minutes without a single byte;
  a slow one goes on. What it answers is held to the length asked for or announced, a listing to a
  number of pages. A store's cache may take 2 GB on this server, those not in use 4 GB together, and
  the work stops when less than 2 GB of the disk are free.
- **Nothing silent.** A store that is gone, damaged, of another passphrase or of another mailbox stops the
  mailbox's remote copy with the reason; a new store is started only by a button. A lock is removed
  only when it is one of this server's own whose run has ended, also when a power cut at the
  destination brought it back within a day.
- **After a broken connection** `restic` checks the store anew, without its cache and without reading
  the mail, before the mailbox counts as up to date; that the check is due survives a restart of the
  panel. A destination that lost its power can have lost what it had confirmed.
- **An empty settings file** (`config`, known by its content and its size as the destination gives
  them) opens for no passphrase. The store is then deleted and begun again only by the button and
  its confirmation.
- **Bringing back** uses the same path as the nightly copies: only what is missing is fetched, and
  only while about 3 GB of the disk stay free, so that no nightly copy has to give way.

Not built: bringing mail from a destination into a new server through the panel. The guide's commands do it.

## Settings reference

- **S3:**
  - endpoint, for example:
    - `https://s3.eu-central-1.amazonaws.com`
    - `https://s3.us-west-004.backblazeb2.com`
    - `https://s3.eu-central-1.wasabisys.com`
    - `https://<account>.r2.cloudflarestorage.com`
    - your MinIO address
  - region: `us-east-1` when empty, `auto` for R2.
  - bucket.
  - folder (prefix).
  - access key ID and secret.
  - path-style addressing by default, or virtual-hosted.

  Only `https://` is accepted. The key needs permission to put, get, list and delete objects in
  the bucket, and to create, complete and abort multipart uploads. A lifecycle rule at the
  provider that removes unfinished multipart uploads after a few days is a good extra safety net.
- **SFTP:**
  - host and port.
  - user.
  - password or private key (unencrypted PEM).
  - an existing absolute folder.

  The panel creates sub-folders inside it.

## Open points

The following are not built:

- incremental or deduplicated site backups;
- resuming an upload part-way after a restart;
- restoring through the panel onto a rebuilt server or into a different site;
- an administrator's choice of which accounts see an offered destination (today: all accounts);
- a reseller offering its own destination to its customers;
- plain `http://` endpoints and private certificate authorities for MinIO on a LAN.
