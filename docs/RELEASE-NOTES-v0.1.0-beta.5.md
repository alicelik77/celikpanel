# v0.1.0-beta.5

[Türkçe](RELEASE-NOTES-v0.1.0-beta.5.tr.md)

> **Published** on 2026-12-21 (UTC): release commit `366bf79d6`, GitHub pre-release at 04:39:23Z, download portal at about 04:45Z (public check 27/27).

**Forward an address to several addresses, search inside messages, and mailbox sizes in GB.**
A forwarded address can go to several addresses, and a mailbox's mail can
be forwarded while it stays in the mailbox too. Searching in the text of
messages can answer at once, also in large mailboxes. A mailbox's size is
typed and shown in GB, with "No limit", and the copy tool guards the disk
for every mailbox. A catch-all no longer takes the mail of its domain's
mailboxes. The panel's database layout changes in two steps (schema 84 to
86). It carries CelikDBManager v0.1.0-beta.4. **Only the owner updates
installed panels, from the panel's own update screen.**

## Installed like beta.4

- **This version is installed on a newly installed server** with the
  installation command, or by the owner from the update screen of a server
  that runs beta.4.
- **A server set up by a version before alpha.169 is still not updated to
  this one** once websites were made on it; the update is refused before
  anything starts, as with beta.4.

## What this release gives

### Forwarding to several addresses

- **Where:** in a domain's Mail section, on the Forwarding tab; or on a
  mailbox's row, in its More menu, "Forward…". A mailbox that is already
  forwarded opens its forwarding there, to be changed.
- **Several addresses:** under "Forward to", type one or more addresses, one
  per line or separated by spaces, commas or semicolons; a pasted list
  works. One address can be forwarded to at most 20 addresses. An address
  that should reach two people is one forwarder with two addresses.
- **"Keep it in the mailbox too"** is offered when the forwarded address is
  a mailbox here, and it is ticked for a new forwarder. Before Save, the form
  says in one sentence what happens to the mail:
  - ticked: "Mail to … stays in its mailbox and also goes to: …";
  - not ticked: "Mail to … goes only to: …. The mailbox … no longer receives
    mail.";
  - for an address that is not a mailbox: "Mail to … goes to: …".
- **Changing a forwarder:** "Change…" on its row on the Forwarding tab adds
  or removes addresses and changes "Keep it in the mailbox too". Each row
  says where the mail goes, and a forwarded mailbox's row says so under the
  address ("Also goes to …" or "Goes only to …; it does not reach this
  mailbox.").
- **What is refused, and why** (nothing is saved, and the form says what to
  do):
  - no address to forward to;
  - something that is not a mail address, or an address listed twice;
  - more than 20 addresses;
  - an address forwarded to itself, because the mail would go round and
    reach nobody;
  - a mailbox forwarded to its own address: "Keep it in the mailbox too"
    keeps its mail there;
  - "Keep it in the mailbox too" for an address that is not a mailbox here;
  - a second forwarder for an address that has one: that one is changed
    instead ("Change that forwarding");
  - a change made from a form that is out of date, because someone saved the
    same forwarder meanwhile: "Show the saved addresses" loads what is saved.
- **Existing forwarders keep their meaning after the update.** Each still
  goes to its one address. One made before on a mailbox's own address still
  takes that mailbox's mail away, as before; its row now says so ("Goes only
  to: …. It no longer reaches the mailbox."). To keep the mail in the
  mailbox too, change it and tick the box.
- **Deleting a mailbox keeps its forwarder,** and the confirmation says
  where mail to that address keeps going.
- **Aliases are unchanged:** "Add an alias" under a mailbox opens the same
  form with the mailbox already filled in as the address to forward to.

### Correction: the catch-all took the mail of mailboxes

- **What was wrong:** on a domain with a catch-all address, mail sent to a
  mailbox of that domain went to the catch-all's address instead of the
  mailbox, unless the mailbox had a forwarder of its own. The catch-all is
  meant only for mail to addresses that are not mailboxes, as its setting
  says.
- **Since when:** in every release that had the catch-all; it was already
  in v0.1.0-alpha.1.
- **The correction:** each mailbox of a domain with a catch-all now has its
  own line in the mail server's forwarding map, kept in step when mailboxes
  are created and deleted. A server that already has a catch-all is
  corrected by the update itself: when the panel starts, it writes the map
  again.
- **Mail that already went to the catch-all's address is there, not lost.**
  The update does not bring it back into the mailboxes.

### Mailbox sizes in GB

- **A mailbox's largest size is typed and shown in GB:** when a mailbox is
  created, in "Change the largest size" in the list, in the "Largest size"
  and "In use" columns, and for the new mailboxes of the copy window. A new
  mailbox still gets 1 GB.
- **The form for a new mailbox starts at 1 GB every time.** A "No limit"
  chosen for one mailbox is not kept for the next one.
- **"No limit"** sits beside the field. Choosing it says: "Without a limit
  the mailbox can grow until the server's disk is full, and a full disk
  stops mail for every domain." Such a mailbox shows "No limit", and its
  "In use" column the amount with "no limit".
- **An existing mailbox keeps its size,** now shown in GB (below 1 GB in MB,
  for example "512 MB").
- **A hosting plan's largest mailbox still applies.** On the mail server's
  page, "Mail limits of hosting plans" takes it in GB too. Under a plan with
  such a limit, "No limit" is refused: "This hosting plan allows mailboxes
  of at most …, so a mailbox without a size limit cannot be chosen and
  nothing was changed." The administrator may always choose it.

### The copy tool guards the disk

- **The disk is guarded for every mailbox, with a size limit or without.**
  A copy always leaves 2 GB of the disk free. Check says when a mailbox does
  not fit on the server's disk ("Does not fit on the server's disk: … to
  copy, the disk can take …"), and Start copying refuses mailboxes that do
  not fit on the disk together: "Together the mailboxes do not fit on the
  server's disk". A copy that runs stops when the space runs low: "This
  server's disk cannot take this copy, or is nearly full: the copy always
  leaves 2 GB free so mail keeps working for every domain. Mail copied so
  far stays."
- **Progress is shown while the old mailbox is still being read:** first
  "First the messages' headers are read: with a large mailbox this takes
  long, and the message counter starts after it. You do not need to do
  anything.", then the folder, the messages and how much was read from the
  old server.
- **A mailbox's row has "Copy its mail…"** in its More menu: it opens the
  copy window for that one mailbox. The window also says that mailboxes
  need not be created first.

### Search inside messages

- **Searching in the text of messages answers at once in every mail program
  and in webmail, also in large mailboxes.** The mail server keeps an index
  of the text of every message. Attachments are not read. The first 512 KB
  of a message's text is indexed (about the length of a long book); the
  rest of a longer message is not, the mailbox's other messages are.
- **Where:** on the mail server's page (Postfix, opened from Components),
  the part "Search inside messages". Only the administrator sees it and
  turns it on or off.
- **A new server gets it by itself** at the mail setup that installs its
  mail server, while it has no mailbox yet. A server that already has mail
  gets it with one press on "Turn on". An update never turns it on.
- **What happens after the press:** the index is built first, then switched
  on. The panel first writes the mail server's search settings in their
  off form, then installs the index's package from the system's own package
  sources if it is missing. The confirmation says: "Installing it can
  restart the mail server: mail programs are disconnected for a moment and
  connect again by themselves." On Ubuntu 26.04 the lab saw the
  installation restart the mail server once. Then the mail already in the
  mailboxes is prepared in the background, one mailbox at a time, at the
  lowest priority. Meanwhile searches work exactly as before: they read the
  messages. The part shows how far it is ("Being prepared: 12 / 40
  mailboxes"). When every mailbox is done, the panel switches the settings
  on, checked by the mail server and reloaded. Stop makes the preparation
  wait, and Continue goes on from where it stopped, also after a restart.
- **After it is on:** mail saved through the mail server (for example to
  Sent) is indexed at once; mail the mail server delivers is indexed at the
  mailbox's first search, and every mailbox is looked at again once a day
  and after every copy from another server. The mail server indexes with at
  most two processes, so one large mailbox does not make another person's
  search wait. A search that has to wait more than two minutes for a
  mailbox's index (for example right after a large copy) is answered "try
  again shortly" in the mail program; trying again a little later works.
- **What changes for searches:** whole words and their beginnings are
  found, and other forms of a word too (English by default; Turkish too
  where the system has its language data): payment also finds payments. A
  piece from the middle of a word, such as part of an order number, is no
  longer found. The confirmation before Turn on says so.
- **What it costs is disk.** The index is not counted in a mailbox's size
  limit. Measured on the lab's machine (Debian 13, Dovecot 2.4.1): 15,000
  ordinary messages (125 MB) were prepared in about 25 seconds and gave
  28 MB of index, about a fifth of the mail. Mail made of random words,
  which has no repeated words, takes the most and can take several times
  its own size: 150 such messages of about 2 MB each (305 MB) gave 336 MB
  of index. The index is written out every ten messages, so an indexing
  process stays small: at most 96 MiB of memory for that mail.
- **How fast, measured on the same machine:** in a mailbox of 20,000
  messages (167 MB), a search took 1.4 seconds by reading the messages and
  0.04 to 0.06 seconds from the index.
- **When the disk runs low:** the preparation stops when 2 GB are left on
  the disk that keeps the mail. If the search is on and that disk comes
  that near full, the panel switches the search off within a minute, going
  by the settings the mail server really holds, and keeps the index files.
  Mail itself is not affected: messages arrive and are read as before, and
  searches read the messages. The part says that the administrator frees
  space on that disk and then presses Continue; the search does not switch
  on again by itself, and Turn on and Continue are refused while the disk
  has 2 GB or less free.
- **Turn off asks first.** Searches then read the messages again, and a
  piece from the middle of a word is found again. Only the index files of
  every mailbox are deleted; no message is touched. The package stays
  installed.
- **When it cannot be turned on, nothing is changed and mail works as
  before:** when the system's package sources offer no package for the
  index (on Ubuntu it is in the "universe" part of the sources: the server
  administrator turns that part on with `sudo add-apt-repository universe`),
  or offer it at another version than the mail server's (install the
  server's pending updates first, on System updates); then press Turn on
  again. If the mail server refuses the settings, or does not take them at
  its reload, the off settings are put back and the part says why.

## What the update does by itself

- **The panel's database layout changes in two steps** (schema 84 to 86).
  Step 85 gives every forwarder the setting "Keep it in the mailbox too",
  off for every existing forwarder, so each delivers as before. Step 86 adds
  one new table that holds the search index's setting, off. No forwarder's
  addresses and no other row change.
- **On a server where a domain has a catch-all,** the panel writes the mail
  server's forwarding map once again when it starts, so that the domain's
  mailboxes keep their own mail. If the agent does not answer yet, it tries
  a few times; otherwise the next change of a forwarder or a catch-all
  writes the same map. Without a catch-all nothing is written.
- **Search inside messages is not turned on,** and no package is installed
  for it.
- **Mailbox sizes and forwarders are not changed;** sizes are only shown in
  GB.
- **The copy tool does nothing by itself.**

## What an update does NOT do

- **It turns nothing on or off, and it installs and removes no program.**
- **It changes no mailbox's size and no forwarder's addresses.**
- **It changes no user name, no licence and no right.**

## What this release does not change

- **Hosted workloads, DNS, mail, databases, scheduled jobs and certificate
  renewal run without the panel, as before.** The forwarding map and the
  search settings are the mail server's own files.
- **No right changes.** Forwarding and copying mail belong to the domain's
  mail right, as before. Search inside messages is the administrator's
  alone; no new right is added.
- **The database tool and how it works:** CelikDBManager stays v0.1.0-beta.4,
  with its port (1925), its units, its sandbox, and who may open it and for
  how long, as in beta.4.
- **A configuration file the server's owner changed is kept,** and the
  panel says so; this includes the search settings file.

## Going back to beta.4

- **A completed update is not taken back.** The panel offers no way back,
  and the release's `rollback.sh` refuses a completed update before it stops
  anything. beta.4 does not open the panel's database in this release's
  layout (schema 86). A server returns to beta.4 only by restoring a
  snapshot or backup of the whole server taken before the update.

## Known limits

- **The known limits of beta.1 remain;** they are listed in
  [its notes](RELEASE-NOTES-v0.1.0-beta.1.md#known-limits), and those of
  beta.3 and beta.4 in [beta.3's notes](RELEASE-NOTES-v0.1.0-beta.3.md#known-limits)
  and [beta.4's notes](RELEASE-NOTES-v0.1.0-beta.4.md#known-limits). The
  copy tool's limits listed there still hold: the two places for copies are
  shared by the whole server, an old server that separates folders with "/"
  and has a folder name with "." is refused, the copy needs Dovecot 2.4
  here, and it was tried against the lab's own old server.
- **Start copying adds up only the mailboxes of one start** against the
  disk. Copies started separately are not added together at Start; each
  stops at the 2 GB that stay free.
- **Mail that the mail transfer program delivers is added to the search
  index at the mailbox's next search, or by the daily look,** not at the
  moment it arrives.
- **Not tried for search inside messages:** how a real mail program handles
  "try again shortly", a mailbox deleted while it is prepared, and the
  switch-off on a disk that is really full.
- **The rights editor of hosting plans still shows a plan's largest mailbox
  in MB;** the mail server page's "Mail limits of hosting plans" shows it in
  GB.
- **Mailboxes are not part of the panel's backups.** A site's backup holds
  its files and its databases, not its mail. Until the panel offers one, the
  server's own snapshot or another copy of the mail is the owner's
  protection for mail.
- **Arch Linux is experimental:** this release was not tried on it.

## Checked by tests

Every change carries its own tests on Linux: forwarding to several
addresses, keeping the mail in the mailbox, each refusal, the forwarding map
the mail server reads with and without a catch-all, and existing forwarders
after the update step; mailbox sizes in GB and "No limit", the plan's
refusal, a new mailbox's form starting at 1 GB, and the copy tool's disk
guard; search inside messages with a real Dovecot 2.4.1 (the index built
while the settings say off, then switched on and searched, random-word mail
and a long message indexed within the memory limit, a refused setting
leaving the off settings, turning off), the disk look, and the background
pass with Stop and Continue.

## Checked on real systems

On 21 December 2026, on virtual machines with Ubuntu 26.04 (2 GB of memory
each; mail store Dovecot 2.4.2), in a real browser with the Turkish interface
and the owner's way. The lab's own licence and certificate authority stood in
for the real ones, and a lab mail server stood in for an old provider. Every
delivery was a real delivery to the server's port 25, read afterwards in the
mailbox (one exception is named below). **This release was checked on Ubuntu 26.04 only; Debian 13 was not
run.** The update and everything below up to and including the search were
run on this release's code as it was before its last small corrections (the
search's disk look and memory bounds, the new-mailbox form, and which servers
get the search at their mail setup); the fresh installations and a short
repeat were then run on this release's final code.

- **The update.** A server on v0.1.0-beta.4 with mail, forwarders, a
  catch-all and copied mailboxes was updated from the panel's own update
  screen in under two minutes; schema 84 to 86; one panel and one agent ran,
  the site and the panel answered, the mail programs ran.
- **Catch-all, corrected by the update itself.** Before the update a message
  to a mailbox of the domain arrived at the catch-all's destination, not in
  the mailbox. After the update, with nothing pressed, a message to that
  mailbox arrived in the mailbox, and a message to an address that does not
  exist arrived at the catch-all's destination.
- **Forwarding.** The two forwarders from before the update delivered exactly
  as before. A new forwarder to two addresses reached both. A mailbox
  forwarded with "Keep it in the mailbox too" received its message and so did
  the destination; with the box cleared only the destination received it;
  set back, both again. An address forwarded to itself was refused with its
  sentence. After a mailbox's forwarder was deleted its mail arrived in the
  mailbox again.
- **Mailbox sizes.** A mailbox made before the update with 2048 MB showed
  2 GB. A mailbox with "No limit" received mail; one of 0.5 GB showed 512 MB.
- **The copy tool.** A mailbox row's "Copy its mail…" opened the window for
  that mailbox. A mailbox of 10,000 messages (about 1 GB) was copied in three
  and a half minutes with the progress moving while it was read; compared
  with the old server nothing was missing and nothing was extra, and the old
  server's log showed only reading commands.
- **Search inside messages.** After the update the search was off. Turn on
  wrote the settings in their off form first, installed the package (the mail
  store restarted once) and prepared 15 mailboxes in the background; for the
  whole preparation the mail store's own settings said off and searches
  answered by reading; Stop held it and Continue went on; then the search
  switched on by itself. In the mailbox of 10,000 messages a search took
  about 6 seconds by reading and 0.06 seconds from the index; Turkish word
  forms were found; a message delivered afterwards was found; a piece from
  the middle of a word was not found, its beginning was. While a mailbox of
  5,000 messages that was not in the index yet (written straight into its
  folder, the way the mail transfer program delivers) was searched for the
  first time (52 seconds), 52 searches by two other people answered in 0.01
  seconds each. Turn off asked first, deleted the index files of every mailbox and
  left every message count unchanged; the mail store kept running, and
  delivery and sign-in worked after every step.
- **A freshly installed server.** A server installed with the installation
  command and set up with mail and webmail: the mail setup completed and the
  search was on right after it, its package installed during the mail step;
  three delivered messages arrived and a search answered from the index in
  0.01 seconds; Turn off left the mail store running, and delivery and
  sign-in worked. A first such installation, before the last correction, had
  left the search off after a setup with webmail; that was corrected and the
  installation repeated. On it the search was turned on, off and on again
  from the screen, a forwarder reached two mailboxes, a catch-all left the
  other mailbox its mail, and the form for a new mailbox showed 1 GB again
  after a mailbox without a limit.

Not run: Debian 13; a first setup with mail but without webmail; a real mail
program's answer when a search waits longer than two minutes (no search here
took that long); a mailbox deleted while it is prepared; the disk look
against a disk that is really full; a copy from another provider's server.
