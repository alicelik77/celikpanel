---
id: backups
title: Backups, remote copies and scheduled tasks
roles: [admin, reseller, customer]
topics: [domain.backups#backups, mail-backups#nightly, domain.advanced#cron-logs]
keywords: [backup, restore, remote, s3, sftp, backblaze, wasabi, gpg, passphrase, cron, scheduled task, logs, nightly copy, deleted message, bring back, restore mail]
---

A domain's backups are in its **Backups** section. **Scheduled tasks** and **Logs** are in its **Advanced** section, and the malware scan is in **Security** (see [Malware scan](guide:apps-wordpress#malware)).

## Taking a backup {#backups}

Under **Create a new backup**, choose:

- **Files backup**: the website's files only;
- **Database backup**: one database linked to the domain;
- **Full backup**: the files and every linked database.

Then press **Create backup**. **Existing backups** lists them with **Restore**, **Download** and **Delete**. They are kept in a protected area of this server and do not count against your disk limit.

Mail is not in these backups: every mailbox has nightly copies of its own, see [Nightly copies of the mail](guide:backups#nightly).

**Automatic backups** takes a backup by itself: choose **How often** (**Daily** or **Weekly**), **What to back up** and **Copies to keep**, then **Turn on**. Older copies beyond that number are removed.

## Restoring {#restore}

Press **Restore** beside a backup and confirm. The current files and data are replaced. Before that, CelikPanel keeps a safety backup of the current state, which appears in the list; if the result is not what you wanted, restore that one. A restore that does not fit within your disk limit is refused before anything is replaced.

## Remote copies {#remote}

A backup on this server does not survive losing the server. A remote destination is storage you control elsewhere: S3-compatible storage (AWS, Backblaze B2, Wasabi, MinIO, Cloudflare R2) or an SFTP server.

**Adding a destination.** Customers and resellers do this under **My account**, **Remote backup destinations**, if their plan includes it; the administrator, under **Settings**, and can offer a destination to every account.

1. Press **Add a destination**, give it a **Name** and choose the **Type**.
2. Enter the storage's address and credentials.
3. Choose a **Passphrase** of at least 12 characters, or **Generate a strong passphrase**. Every copy is encrypted with it before it leaves the server.
4. Tick that you wrote it down, and save. The panel first tests the connection by writing, reading and deleting a small file. For SFTP, confirm the server's key fingerprint only if it matches the one on that server.

:::warning
Keep the passphrase somewhere safe, away from this server. Without it nobody can open these backups, and CelikPanel cannot give it back if the server is lost. It cannot be changed later; for a new one, add a new destination.
:::

**Using it.** On **Backups**, the **Remote copies** section shows the destinations this site can use:

- **Also send to…** beside a backup sends that backup. The local backup stays.
- **Add a schedule** sends a new backup daily or weekly and keeps the daily and weekly copies you set. It removes only its own older copies.
- **Show backups at the destination** lists what is stored there; **Restore** brings one back into this site.

Removing a destination stops sending to it; what is stored there stays.

## Opening a remote copy without the panel {#gpg}

A remote copy is a standard encrypted file (`.cpbak.gpg`), with a plain `.json` description beside it. On any computer with `gpg` and `tar`:

```
gpg --output site.cpbak --decrypt backup.cpbak.gpg
mkdir restore && tar -xzf site.cpbak -C restore
```

`gpg` asks for the passphrase. The site's files are then in `restore/payload/files.tar.gz`, and each database dump in `restore/payload/databases/`.

## Nightly copies of the mail {#nightly}

Every mailbox is copied once a night by itself, from about 02:30 server time, one mailbox after the other. There is nothing to turn on. The last 14 nights are kept; the administrator can choose from 3 to 60 on **Mail backups** in the Server menu. Mail goes on arriving while a copy is made.

:::warning
The copies are on the same server and the same disk as the mail. A deleted message can be brought back; when the disk is lost, the mail and these copies are lost together.
:::

A copy holds every message in every folder, the filters, the mailbox's settings here (password as a hash, size, forwarding, out-of-office reply) and, when webmail is installed, its contacts and settings. The copies do not count against the plan. A message still in the mailbox takes no room twice; the room of a deleted message is freed only when the last copy that has it goes.

On the domain's **Mail** section, **Mail backups** shows for each mailbox how many copies there are, the newest and the oldest, and how much room they take. **Back up now** makes one more copy of every mailbox of the domain at once. The newest three made this way are kept beside the nights. A mailbox copied this way can be copied by the button again after an hour.

When a mailbox could not be copied, its row says why, who acts and when it is tried again; the earlier copies stay. Below 2 GB of free disk, or when the disk has almost no file numbers left, no copy is made, because mail would stop: the oldest copies are deleted first, and the newest three of each mailbox stay. The disk is looked at every hour. If that is not enough, the administrator finds the button **Delete all copies but the newest…** on **Mail backups** while the disk is nearly full. Deleting mail alone frees no room while a copy still holds it.

When a mailbox or a domain is deleted, its nightly copies are kept 30 days like its mail, on **Maintenance**, **What deletions left**.

## Bring mail back {#bring-back}

On the domain's **Mail** section, **Mail backups**, press **Bring mail back…**.

1. Choose the mailbox, or every mailbox of the domain, and a copy from a day on which the message was still there.
2. Press **Show what is missing**. The page compares the copy with the mailbox and lists, folder by folder, the messages that are in the copy and no longer in the mailbox, with sender, subject and date. The text of a message is not shown, and each look is written to the activity log.
3. Tick messages, whole folders or everything, and press **Put back**.

A message goes back to the folder it was in, with its date and its marks; a folder that was deleted is made again. Nothing that is in the mailbox is changed, replaced or deleted, and a message that is there already is not brought a second time, so the same press twice adds nothing twice. A message counts as there when it is in any folder of the mailbox, also in **Trash**: look there first when the list does not show it.

You can leave the page while mail comes back, or stop it; what came back stays. The messages must fit below the mailbox's size limit, with a small part kept free for new mail, and 2 GB of the disk stay free. A mail program shows them the next time it reads the mailbox.

Who may manage the domain's mail and its backups can bring mail back; a team member needs both permissions to manage.

How the server's administrator gets a message out of a copy without the panel is in [Running the server without CelikPanel](guide:without-panel#mail-copies).

## Scheduled tasks and logs {#cron-logs}

**Scheduled tasks** runs a command at set times, as the site's own account. **Add task**, write the **Schedule** in the usual five fields (minute, hour, day of month, month, day of week) and the **Command**, and save.

**Logs** shows the site's **Access log**, **Error log** and **PHP error log**, with a filter and a download.
