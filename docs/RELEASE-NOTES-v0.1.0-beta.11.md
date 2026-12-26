# v0.1.0-beta.11

[Türkçe](RELEASE-NOTES-v0.1.0-beta.11.tr.md)

> **Published** on 2026-12-26 (UTC): release commit `7c80264e4`, GitHub pre-release at 00:15:38Z, download portal at about 00:20Z (public check 27/27).

**This is a release of corrections, with some improvements.** WireGuard can be
installed on Ubuntu 26.04 and its users can be changed. Many wrong sign-in
tries for one account are slowed, wherever they come from, and the browser you
use every day is not shut out by them. The list of domains shows each subdomain
under its domain. The panel's database layout does not change (schema 91).
**Only the owner updates installed panels, from the panel's own update
screen.**

## Installed like beta.10

- **This version is installed on a newly installed server** with the
  installation command, or by the owner from the update screen of a server
  that runs beta.10.
- **A server set up by a version before alpha.169 is still not updated to
  this one** once websites were made on it; the update is refused before
  anything starts, as with beta.10.

### Before the update: a server that refuses every change since WireGuard

On Ubuntu 26.04, installing WireGuard with an earlier version could fail and
leave the server refusing every change. The update is refused then too. On the
server, run these two commands first:

```
sudo systemctl disable --now wg-quick@wg0
sudo systemctl restart celikpanel-agent
```

They turn the VPN off and restart only the panel's agent. Websites, mail and
DNS keep running. Then update from the panel's update screen, and afterwards
press **Repair and start** on WireGuard's row in Components and confirm: it
starts the VPN and lets it start with the server again. A server without this
problem needs none of this.

## What this release gives

### The list of domains

- **A subdomain stands under its domain,** and the server's own name stands
  first. A search that finds a subdomain also shows the domain it belongs to.
- **The list shows the day a domain was added.** A click on a heading sorts by
  name, type, disk, traffic or that day; on a phone one field does the same.
  Subdomains stay under their domain in every order.
- **A mark for the certificate** appears beside a name only when something is
  wrong: the certificate ends within 14 days or has ended. If its renewal
  failed, the mark says so. Point at the lock in front of a name to read its
  last day.
- **"Infrastructure zone" is now called "This server's own name"** on every
  screen and in the guide.

### Plans

- **"Service plans" are now called "Customer plans",** so that they are not
  mistaken for reseller plans. Each of the two tabs begins with a sentence that
  says whom it is for. The plans themselves have not changed.

### Sign-in to the panel

- **Wrong tries are counted for each user name, wherever they come from.**
  After ten wrong ones within 15 minutes, a browser that the account does not
  know has to wait 15 minutes. Wrong codes of the second step count too. The
  wait ends by itself; nobody has to unlock anything.
- **A browser that signed in before has a count of its own,** with the same
  limit. Wrong tries made elsewhere do not shut it out. It is still asked for
  everything, as always: the password, the second step and an address you
  allowed. The panel knows it
  for 180 days after a sign-in. A new password ends that, except in the
  browser in which you set it yourself.
- **The page says why and in how many minutes to try again.** With a new
  device you do not have to wait if the server can send mail and your account
  has a confirmed address: reset the password with the link in the mail and
  sign in from that browser. A new password set by the administrator or by the
  server command also lets a new browser try again at once.
- **The limit for each address stays,** and an IPv6 connection now counts as
  one address. The audit log notes once when a wait for an account begins.

### Corrections

- **WireGuard works on Ubuntu 26.04.** Installing it and adding, changing or
  removing its users failed there, because the system lets WireGuard's tools
  read their settings only from their own folder. The panel now uses that
  folder; the system's protection is not changed.
- **A failed change of the VPN that touched nothing no longer holds the
  server.** It ends with its reason, and everything else can be changed as
  before.
- **After an installation of WireGuard that did not finish, the window says
  what is left:** that WireGuard is installed, which step is open, why, and who
  does what next. It does not have to be installed again.
- **Starting WireGuard from Components also brings the VPN back after a restart
  of the server.** Until now a VPN that had been switched off for good ran only
  until the next restart.
- **Adding or deleting a domain on a slow server** no longer ends with
  "internal error" because the check of the DNS program took longer than ten
  seconds. The check now has 40 seconds. If that is not enough, the screen says
  so and when to try again, and that nothing was changed where the check comes
  before the change.
- **A component's page opens faster and has one scroll bar.** It asked the
  server for the same list three times, one after the other.
- **An installation is no longer refused because the panel itself was reading
  the list of packages.** If another program is installing something, for
  example the system's own updates, the installation waits up to 30 seconds and
  says so.

### Licence

- **The licence text now says plainly that licences are free of charge.**

## What the update does by itself

- **It changes no website, message, DNS record, plan, account or password.**
- **No browser is known to the panel yet.** Each becomes known at its next
  complete sign-in.

## What this release does not change

- **Hosted workloads, DNS, mail, databases, scheduled jobs and certificate
  renewal run without the panel, as before.**
- **Existing data stays,** and the panel's database layout stays as it is.
- **Sign-in to webmail, mail programs, FTP, SFTP and SSH** is as it was; the
  new wait is only at the panel's own sign-in.

## Going back to beta.10

**A completed update is not taken back.** The panel offers no way back, and the
release's `rollback.sh` refuses a completed update before it stops anything. A
server returns to beta.10 only by restoring a snapshot or backup of the whole
server taken before the update.

## Known limits

- **The known limits of the earlier betas remain,** except the "internal error"
  on a slow server in beta.10's notes, which is corrected here. They are listed
  in the notes of [beta.1](RELEASE-NOTES-v0.1.0-beta.1.md#known-limits),
  [beta.3](RELEASE-NOTES-v0.1.0-beta.3.md#known-limits),
  [beta.4](RELEASE-NOTES-v0.1.0-beta.4.md#known-limits),
  [beta.5](RELEASE-NOTES-v0.1.0-beta.5.md#known-limits),
  [beta.6](RELEASE-NOTES-v0.1.0-beta.6.md#known-limits),
  [beta.7](RELEASE-NOTES-v0.1.0-beta.7.md#known-limits),
  [beta.8](RELEASE-NOTES-v0.1.0-beta.8.md#known-limits),
  [beta.9](RELEASE-NOTES-v0.1.0-beta.9.md#known-limits) and
  [beta.10](RELEASE-NOTES-v0.1.0-beta.10.md#known-limits).
- **While somebody keeps guessing at your account,** a new browser may have to
  wait again and again. The browser you signed in with before, or the password
  reset by mail, gets you in. An account without a confirmed address, or a
  server that cannot send mail, has no reset by mail.
- **A browser that deletes its cookies,** or a private window, is a new browser
  for the panel.
- **Restarting the panel** ends every wait at the sign-in and starts the counts
  anew.
- **If a change of the VPN's users fails after it began to reach the running
  VPN** and cannot be put back, the server's agent still refuses every change
  until it has checked. `sudo systemctl restart celikpanel-agent` starts that
  check. The installation window says this; the VPN page itself says only in
  general that an unfinished change is holding the server.
- **On a slow server the Components page and the dashboard still open slowly;**
  only the page of a single component became faster.
- **The installation window can say for a moment that the package manager is
  busy** although only the panel is reading. It looks again by itself.
- **The list of domains can say "BIND is not running" for a moment** when it is
  opened in the seconds in which BIND takes in a new domain, and then keeps
  "Add domain" closed. BIND is running; reload the page.
- **An account created under a user name that somebody had just been guessing
  at** starts with that wait: its first new browser waits up to 15 minutes.
  Setting its password once more ends the wait.
- **The Security section of a domain with an uploaded certificate may not
  open** and say "This section could not be loaded". The certificate keeps
  serving the site. Found after this release was built; it is in the panel
  since the alpha releases and is corrected in the next release.
- **On a server with a slow disk the panel itself can be away for a few minutes
  during the update,** longer than the update screen says. Websites, mail and
  DNS keep running meanwhile.
- **On Ubuntu 26.04 the system log shows a few AppArmor "DENIED" lines each time
  the VPN starts.** They come from Ubuntu's own WireGuard service and have no
  effect on the VPN.
- **Arch Linux is experimental:** this release was not tried on it.

## Checked by tests

Automated tests run WireGuard's changes with stand-in tools that, like Ubuntu
26.04, refuse every settings file outside their own folder: a change is
applied, a failure before the running VPN is touched holds nothing, one after
it still holds, and a server held by an earlier version is released when the
agent starts. For the sign-in they try one account from many addresses, wrong
passwords and wrong codes, many tries at once, a name that does not exist, and
marks of known browsers that are forged, ended or belong to another account.
They also check the order of the list of domains, the certificate's mark, a DNS
check that does not answer in time, and an installation while packages are
being read.

## Checked on real systems

- On beta.10 the installation of WireGuard failed and the server refused
  changes. After the two commands above, the update to a build of this version
  ran from the update screen. Websites, mail and DNS were asked once a second
  and answered every time; accounts, mailboxes and messages were the same
  afterwards.
- With this version WireGuard started; VPN users were added and removed, and a
  device connected with the configuration the panel gave. WireGuard was removed
  and installed again. After a restart of the server the VPN came back by
  itself.
- After ten wrong passwords from ten addresses, a new browser had to wait even
  with the right password; a browser that had signed in before got in. A new
  password by the mailed link, by the administrator or by the command on the
  server let a new browser in at once. The wait ended by itself after 15
  minutes.
- Four domains were deleted one straight after the other without an error.
- Ubuntu 26.04 only; this release was not tried on Debian. Internet traffic
  through the VPN was not tried.
