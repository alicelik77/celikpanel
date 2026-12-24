---
id: mail-backups
title: Mail backups
roles: [admin, reseller, customer]
topics: [mail-backups#nightly]
keywords: [nightly copy, deleted message, bring back, restore mail, restic, mail remote copy]
---

A mailbox's backups are apart from the site's: nightly copies on this server, and, once you turn it on, a copy at a place outside it. Both are in the domain's **Mail** section, under **Mail backups**.

## Nightly copies of the mail {#nightly}

Every mailbox is copied once a night by itself, from about 02:30 server time, one mailbox after the other. There is nothing to turn on. The last 14 nights are kept; the administrator can choose from 3 to 60 on **Mail backups** in the Server menu. Mail goes on arriving while a copy is made.

:::warning
The copies are on the same server and the same disk as the mail. A deleted message can be brought back; when the disk is lost, the mail and these copies are lost together. Against that, [send a copy to another place](#mail-remote) as well.
:::

A copy holds every message in every folder, the filters, the mailbox's settings here (password as a hash, size, forwarding, out-of-office reply) and, when webmail is installed, its contacts and settings. The copies do not count against the plan. A message still in the mailbox takes no room twice; the room of a deleted message is freed only when the last copy that has it goes.

On the domain's **Mail** section, **Mail backups** shows for each mailbox how many copies there are, the newest and the oldest, and how much room they take. **Back up now** makes one more copy of every mailbox of the domain at once. The newest three made this way are kept beside the nights. A mailbox copied this way can be copied by the button again after an hour.

When a mailbox could not be copied, its row says why, who acts and when it is tried again; the earlier copies stay. Below 2 GB of free disk, or when the disk has almost no file numbers left, no copy is made, because mail would stop: the oldest copies are deleted first, and the newest three of each mailbox stay. The disk is looked at every hour. If that is not enough, the administrator finds the button **Delete all copies but the newest…** on **Mail backups** while the disk is nearly full. Deleting mail alone frees no room while a copy still holds it.

When a mailbox or a domain is deleted, its nightly copies are kept 30 days like its mail, on **Maintenance**, **What deletions left**.

## A remote copy of the mail {#mail-remote}

On **Mail backups**, press **Add a remote place…**, tick **Send a copy of this domain’s mail to a remote place**, choose the place and how many copies to keep, and save. The places are the same as for [the site's backups](guide:backups#remote). The administrator can turn it on for every domain, on **Mail backups** in the Server menu.

Once a day, after the night, the newest nightly copy of each mailbox is sent, one mailbox after the other. The first time everything is sent, later only what is new. **Send now** does it at once.

:::warning
The copies are encrypted with the passphrase of the place before they leave this server. Without it nobody can open them, and neither can we. Press **Show the passphrase…** before the first copy, and write it down outside this server.
:::

- **What does the work.** The program `restic`, from the system's own packages. It is installed when the remote copy is first turned on, and needs Debian 13, Ubuntu 26.04 or later. If it is removed, only the remote copy stops until the administrator presses **Install again**.
- **What is kept.** The daily and weekly copies you set. An older copy is deleted only after a newer one has arrived and the copies were found sound. Once a week a part of the copies is read back as a check. When the administrator sends this mail to the same place too, the larger number of each kind counts.
- **A schedule that was there before** does not start sending mail by itself: **Mail backups** asks once, with the size.
- **When something is wrong.** The mailbox's row gives the reason and the next step. When the connection broke during a send, the copies there are checked before the mailbox counts as up to date again. A mailbox without a new copy there for two days is also under **Problems now**.
- **A store that is gone or damaged.** CelikPanel never starts a new one by itself: put it back, or press **Start a new store…**. When only its settings file is empty, which happens when the place loses its power while writing, the button is **Delete there and start again…**: that store is deleted after your confirmation, and the mailbox is sent once more.
- **A cloned server.** A copy of this server sends to the same store as this one. CelikPanel sees copies there that this server did not send, deletes no older copy and says so, while sending goes on. The administrator then presses **This server goes on there…** when the other one no longer sends, or **Start a new store…** when both go on. The same line can appear after the server was put back to an earlier state.
- **Copies that stay there.** When a mailbox is deleted, or its mail goes to another place, its copies stay until you press **Delete there…**. When another entered place leads to the same storage, or another server sent some of them, the button is **Take off the list…**: only the line goes, nothing is deleted there.

## Bring mail back {#bring-back}

On the domain's **Mail** section, **Mail backups**, press **Bring mail back…**.

1. Choose the mailbox, or every mailbox of the domain, and a copy from a day on which the message was still there. When there is a remote copy too, choose under **Where the copies are** whether it comes from this server or from the remote place.
2. Press **Show what is missing**. The page compares the copy with the mailbox and lists, folder by folder, the messages that are in the copy and no longer in the mailbox, with sender, subject and date. The text of a message is not shown, and each look is written to the activity log.
3. Tick messages, whole folders or everything, and press **Put back**.

A message goes back to the folder it was in, with its date and its marks; a folder that was deleted is made again. Nothing that is in the mailbox is changed, replaced or deleted, and a message that is there already is not brought a second time, so the same press twice adds nothing twice. From a remote place only what the mailbox lacks is fetched, and only while about 3 GB of the disk stay free. A message counts as there when it is in any folder of the mailbox, also in **Trash**: look there first when the list does not show it.

You can leave the page while mail comes back, or stop it; what came back stays. The messages must fit below the mailbox's size limit, with a small part kept free for new mail, and 2 GB of the disk stay free. A mail program shows them the next time it reads the mailbox.

Who may manage the domain's mail and its backups can bring mail back; a team member needs both permissions to manage. The server needs Dovecot 2.4 (Debian 13, Ubuntu 26.04 or later). On an older system the nightly copies are still made, and the administrator takes messages out of a copy with [commands](guide:without-panel#mail-copies).

How the server's administrator gets a message out of a copy without the panel is in [Running the server without CelikPanel](guide:without-panel#mail-copies).
