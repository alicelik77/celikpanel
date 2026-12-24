# v0.1.0-beta.8

[Türkçe](RELEASE-NOTES-v0.1.0-beta.8.tr.md)

**Mail health checks every address your server sends from,** IPv4 and IPv6
each by itself, and the panel adds a missing IPv6 record of the mail server.
Six ready plans for customers and resellers are there from the start. And the
copy of your mail in another place recovers better when that place loses its
connection or its power. The panel's database layout changes (schema 88 to
89). **Only the owner updates installed panels, from the panel's own update
screen.**

## Installed like beta.7

- **This version is installed on a newly installed server** with the
  installation command, or by the owner from the update screen of a server
  that runs beta.7.
- **A server set up by a version before alpha.169 is still not updated to
  this one** once websites were made on it; the update is refused before
  anything starts, as with beta.7.

## What this release gives

### Mail health for every address

- **A server can send mail over IPv4 and over IPv6.** Until now only the IPv4
  address was checked, so a server could look healthy while Gmail refused the
  mail it sent over IPv6.
- **Each address now has its own answer** under "Deliverability health" on a
  domain's mail page: what is there now, what it must be, who changes it, and
  the values with copy buttons. A server without a public IPv6 address hears
  nothing about IPv6.
- **The reverse name of an address** can be changed only by the company you
  rent the server from. The page says when another record has to come first,
  because some of these companies accept the name only then.
- **A missing IPv6 record (AAAA) of the mail server** is added by the panel
  itself, once, where the first setup prepared the DNS zone on this server.
  Where the zone is on this server but the panel did not add it, the
  administrator presses "Add the AAAA record". Where the DNS is elsewhere, the
  page gives the record to copy.
- **The panel never changes or removes a record that is there,** and does not
  put back one you removed.
- **A new server gets the IPv6 record in its first setup.** The setup's last
  page lists the reverse names you still have to set at your provider.
- **An SPF record that leaves out the IPv6 address** is named too, with the
  new value.

### The mail records' buttons change only their own record

- **"Add to DNS" for SPF could replace other TXT records.** Until beta.7 this
  button on a domain's mail page overwrote every TXT record at the domain's
  own name, a website or mail provider's verification record too. **If you
  ever pressed it, look in the domain's DNS records whether a verification
  record is missing,** and add it again; its value is on the page of the
  service that asked for it.
- **Now the buttons change only the record they are for.** An SPF record of
  yours is completed: what it allows and how it ends stay, and only this
  server's missing addresses are added. A new DMARC policy keeps the rest of
  the record, for example your report address. A different DKIM record of
  yours stays.
- **The card shows the present and the new value** before you press. It no
  longer calls an SPF record missing or wrong when it already covers this
  server.
- **Where the panel cannot do it safely,** for example with two SPF records at
  one name, it changes nothing and says why, who acts, and what this server
  needs.

### Ready plans

- **Six plans come with the panel:** Starter, Standard and Pro for customers,
  and Reseller Starter, Reseller Standard and Reseller Pro for resellers.
- **Their numbers:**

| Plan | Customers | Domains | Databases | Mailboxes | Disk |
|---|---|---|---|---|---|
| Starter | - | 1 | 2 | 10 | 5 GB |
| Standard | - | 5 | 10 | 50 | 20 GB |
| Pro | - | 20 | 40 | 200 | 50 GB |
| Reseller Starter | 10 | 20 | 40 | 100 | 50 GB |
| Reseller Standard | 25 | 50 | 100 | 250 | 100 GB |
| Reseller Pro | 50 | 100 | 200 | 500 | 200 GB |

- **Monthly traffic has no limit in them.** Outgoing mail is limited to 100
  recipients an hour for a mailbox, 200 for a domain and 500 for a hosting
  account.
- **They are plans like any other:** you edit, rename or delete them. A deleted
  one does not come back.
- **What they leave out:** SSH, VPN, proxy sites, Python applications, the
  account's own programs, and the AI and automation applications. They give
  everything else that is offered on the server, also what you install later.
- **After your first "Save"** such a plan gives exactly what is ticked on the
  form, like every other plan. What you install later is then no longer added
  by itself.
- **The plan form is clearer:** an empty limit says in full what it means, for
  example "no limit" or "Empty: up to 512 MB", and a new reseller plan starts
  with the numbers of Reseller Standard.

### Corrections to the copy of mail in another place

- **After a broken connection** the copies there are checked before a mailbox
  counts as up to date again, and a newest copy that was lost there is sent
  once more.
- **When the other place stops answering,** the page says so within about a
  minute, and since when. Sending goes on by itself when it answers again.
- **When the settings file of a mailbox's store there is empty,** as a power
  cut there can leave it, nobody can open those copies. "Delete there and
  start again…" now deletes that one store, after you confirm it, and the
  mailbox is sent again.
- **A lock this server left there** and that came back with a power cut goes
  away by itself.
- **When only the clearing of older copies fails,** the page says that the
  newest copy was sent and names the clearing by itself.
- **The check after a broken connection** opens a new one. Until now it could go
  over the broken one, fail, and wait ten minutes although the place was back.
- **"Send now"** also sends a newer night's copy right after the last send.

### More corrections

- **The result of bringing mail back** is still on the page after you reload
  it.
- **The mail backup page left open while the panel restarts,** for example
  during an update, reads again by itself.
- **"Download snapshot" of the system databases** no longer refuses to make the
  snapshot of a small database on a server with a small `/tmp`. The file itself
  still does not reach the browser; see "Known limits".

## What the update does by itself

- **It may add one DNS record.** About three minutes after the panel starts, it
  adds the mail server's missing AAAA record, once, only when all of this
  holds: the first setup prepared that zone on this server, the name has
  exactly this server's IPv4 address and no other address, mail leaves over the
  server's own public IPv6 address, and the mail services listen on IPv6.
  "Deliverability health" then says that CelikPanel added it.
- **It adds the six ready plans and puts nobody on one.** Existing plans,
  accounts and rights stay as they are.
- **A mailbox whose last send to another place broke off** has its copies there
  checked once.

## What this release does not change

- **Hosted workloads, DNS, mail, databases, scheduled jobs and certificate
  renewal run without the panel, as before.**
- **Your own DNS records stay.** Apart from the one record above, the update
  writes no DNS record.
- **Existing data stays.** The update adds one column and the ready plans to
  the panel's database and changes no existing plan or account.

## Going back to beta.7

**A completed update is not taken back.** The panel offers no way back, and the
release's `rollback.sh` refuses a completed update before it stops anything. A
server returns to beta.7 only by restoring a snapshot or backup of the whole
server taken before the update.

## Known limits

- **The known limits of the earlier betas remain;** they are listed in the
  notes of [beta.1](RELEASE-NOTES-v0.1.0-beta.1.md#known-limits),
  [beta.3](RELEASE-NOTES-v0.1.0-beta.3.md#known-limits),
  [beta.4](RELEASE-NOTES-v0.1.0-beta.4.md#known-limits),
  [beta.5](RELEASE-NOTES-v0.1.0-beta.5.md#known-limits),
  [beta.6](RELEASE-NOTES-v0.1.0-beta.6.md#known-limits) and
  [beta.7](RELEASE-NOTES-v0.1.0-beta.7.md#known-limits). Two of beta.7's no
  longer hold as written there: a place that goes away during a send is named
  within about a minute, not half an hour, and a lock this server left there
  goes away by itself, except in the case below.
- **Mail health does not check that a firewall lets mail through** over IPv6,
  and does not take into account mail you send through another company's mail
  server.
- **When the check of an IPv6 address gets no answer,** the short health line
  above a domain can still say that its mail is complete; "Deliverability
  health" says that the address could not be looked up.
- **The file of "Download snapshot" of a system database is still refused** by
  the panel's own sign-in check, after the snapshot was made. The databases are
  not touched, and "Check integrity" and "Optimize" work.
- **An SPF record that cannot be worked out** (a part that depends on the sender
  or the recipient, or a DNS question without an answer) is left as it is and
  is not called wrong.
- **With a second DNS server,** that server's own names still get only their
  IPv4 record.
- **A ready plan you changed without renaming it** loses the mark "Ready" but
  keeps its name, so it can look the same as a plan of yours with that name.
- **Changing only a ready plan's outgoing mail limits** on the mail server's
  page is not a save of the plan: it stays marked "Ready".
- **A lock that came back at the other place** goes away by itself only when
  this server had removed it in the last 24 hours, with this version.
  Otherwise it stays until you remove it with the guide's `restic unlock`.
- **A store with an empty settings file that another entry or another server
  also uses** is not deleted from the page; "Start a new store…" goes on
  without it.
- **While mail is fetched from the other place or a store there is deleted,**
  the page does not say that the place has stopped answering.
- **Arch Linux is experimental:** this release was not tried on it.

## Checked by tests

The checks of the addresses, the added record, the ready plans and the plan
form were tried with automated tests, and their pages were looked at in a real
browser with sample data. The corrections of the remote copy were also tried
with the real `restic`: an empty settings file, a wrong passphrase, a lost copy
and a lock that came back were told apart and handled as written above. The
storage there was a stand-in, not a real provider. The mail records' buttons
were tried with automated tests, and their cards were looked at in a real
browser with sample data; they were not pressed on a real server.

## Checked on real systems

- On Ubuntu 26.04 a server was updated from beta.7 to this version from its
  own update screen. Mail, websites, webmail and DNS kept answering, and
  plans, accounts and mailboxes were the same afterwards.
- A customer put on a ready plan before PHP was installed could use PHP as
  soon as it was added. An edited plan stayed edited and a deleted one stayed
  deleted after a restart of the panel.
- The mail server's missing IPv6 record was added once, about three minutes
  after the start. Removed by hand, it did not come back after a restart of
  the panel.
- The other place lost its power in the middle of a send. The page said so
  within a minute, sending went on by itself, and the newest copy could then
  be restored completely from there.
- After a restart of the whole server all services came back by themselves and
  the next night was planned.
- These were tried before the corrections of the mail records' buttons, of the
  check after a broken connection and of the mail backup page left open; those
  three were not tried on a real system.
- Not tried with this version: Debian 13 and a real S3 provider.
