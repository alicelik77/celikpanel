# v0.1.0-alpha.170

[Türkçe](RELEASE-NOTES-v0.1.0-alpha.170.tr.md)

> **Published** on 2026-12-15 (UTC): release commit `e396b5219`, GitHub pre-release at 14:42:29Z, download portal at about 16:43Z (public check 27/27).

**A server can run on a licence file signed for it, never checked online.**
This release is for CelikPanel's own servers: a server, the one that runs
the licence service included, can run on a licence file that the holder of
CelikPanel's operator key signs for that one server on his own computer. The
panel reads the file and never asks the licence service about it. Customers'
licences do not change. The panel's database layout does not change (it stays
schema 82). **Only the owner updates installed panels, from the panel's own
update screen.**

## Installed like alpha.169

- **This version is installed on a newly installed server** with the
  installation command, or by the owner from the update screen of a server
  that runs alpha.169.
- **A server set up by a version before alpha.169 is still not updated to
  this one** once websites were made on it; the update is refused before
  anything starts, as with alpha.169.

## What this release gives

### A licence file signed for one server

- **The file is `/etc/celikpanel/operator-license.json`.** Root places it;
  the panel only reads it. It is signed for one server, named by that
  server's machine ID, and ends on its end date, at most one year after it
  was signed. It is renewed by signing a new file and placing it again.
- **While it is valid, the panel is open and never contacts the licence
  service:** no check, no retry, and Check again answers from the file. The
  licence page says that the server runs on a licence signed for it, names
  its holder and its end date, and says that it is not checked online. It
  shows no licence key form, no Check again and no link to an account.
- **Thirty days before the end,** the licence page and the dashboard say on
  which day the file ends and that the server's owner signs a new file and
  places it on the server.
- **After the end,** the panel is closed like a licence that ended, unless an
  ordinary licence on the server opens it. A licence key can be entered.
- **A file that is not accepted opens nothing and closes nothing.** The
  server's licence is judged exactly as without it, and the administrator
  sees one sentence that names the reason (for example signed for another
  server, or writable by users other than root) and what the server's owner
  does next. Customers and resellers see nothing of it.
- **Removing the file** brings back the ordinary licence at the next request.
- **A file signed with any other key is never accepted,** and a licence
  receipt of the licence service is never read as such a file, nor the other
  way round.

### The signing tool

- **`operator-licence` runs on the key holder's own computer** (Windows
  first) and never on a server: on a CelikPanel server it refuses to start,
  and a release that holds it is refused when the release is built.
- **`new-key`** makes the key pair once and seals the private half with a
  passphrase of at least 12 characters, using only English letters, digits
  and signs. It never overwrites a key.
- **`sign`** signs a file for one server from its machine ID, its holder and
  the number of days (365 when not given, at most 366), writes it beside the
  key and prints one block that the server's owner pastes into the server's
  root terminal to place the file with the right owner and mode. The file is
  valid from five minutes before the moment it is signed, so a computer whose
  clock runs up to ten minutes ahead of the server's does not close the panel.
- **`public`** prints the public half of the key.
- **`--show`** lets the passphrase be seen while it is typed, on the screen
  only.

## What an update does NOT do

- **It places no licence file.** Without the file, the panel works exactly as
  alpha.169.
- **It changes no licence:** the licence key and the licence service's answers
  are kept as they are.

## What this release does not change

- **Customers' licences:** every server without such a file gets, checks and
  keeps its licence exactly as before.
- **Hosted workloads, DNS, mail, databases, scheduled jobs and certificate
  renewal run without the panel, as before.**
- **No right changes.** A customer's and a reseller's rights are the same.

## Known limits

- **A file is bound to the server's machine ID.** A system installed anew, or
  any change of `/etc/machine-id`, needs a new file.
- **A clock set back while the panel was stopped** is noticed only when it
  lies more than ten minutes before the time the file was signed (the file is
  valid from five minutes before that time, and the panel allows five minutes
  more); a clock set back while the panel runs is noticed at once.
- **Arch Linux is experimental:** this release was not tried on it.

## Checked by tests

The file's format, every refusal of it (damaged, other key, other server, a
link, a file not owned by root or writable by others, too large, dates out of
order or longer than 366 days), the end to the second, the clock, the panel
never contacting the licence service across many requests, a forced check and
an activation, removal of the file, the licence page and the dashboard, the
signing tool's commands, the refusal to build a release without the key or
with the signing tool, on Linux and for the tool also on Windows. The checks
of the file's format, its refusals, the end, the clock and the rule that the
licence service is never contacted were each seen failing with their part of
the code taken away. The signing tool's terminal prompt was checked in a
Windows console by a harness, not by an automatic test.

Not checked: this release was not run on real systems before publication.
