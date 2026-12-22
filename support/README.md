# support: write to us about CelikPanel

One small program inside our own site: a public form (Problem, Question or Suggestion) that needs no account,
at `/support/` in English and `/tr/destek/` in Turkish, a private status page for each sender, and one page,
the desk, where the operator reads and answers.

It is not part of the panel. No program of the panel's release imports it, it imports nothing of the panel, no
release archive carries it (`apart_test.go` proves these), and no installed panel sends anything to it. It
uses the Go standard library only and keeps files, no database.

## Where the code came from

Started from the enquiry program of another project of the same owner (`akkimglobal-site`,
`enquiry-handler`, December 2026). Adapted from it: the settings, the one-time ticket with the silent
computation, the limits, the mail sender with its test server, the page's worker. New here: the pictures, the status page
and its key, the kinds and states, the check for secrets, the draft for the public problem list, the total
size limit. The fonts are byte copies of `download-portal/assets/fonts/` (a test compares them).

## Pages

With `SUPPORT_PATH=/support/` and `SUPPORT_PATH_TR=/tr/destek/`:

| Address | What it is |
|---|---|
| `/support/`, `/tr/destek/` | the form; `?kind=`, `?version=`, `?system=`, `?page=` may fill in fields, each checked against what it may hold |
| `/support/status`, `/tr/destek/status` | a message's own page; its key stands behind `#`, so it reaches no log and no referrer |
| `/support/privacy`, `/tr/destek/gizlilik` | what is kept, for how long, how to delete it |
| `/support/desk` | the operator's page, behind one password; linked nowhere |
| `/support/health` | always answers while the program runs |

Styles, pictures, the ticket and the sending are under `/support/` too, for both languages. Every other path
gets a bare 404. Without the two settings the program answers at the root (`/`, `/tr/`, `/desk`), for tests
and a trial.

Everything works without scripts too, except that pictures cannot be made smaller in the browser then, and
that a message sent so waits among the suspicious ones until the operator takes it into the list.

## Settings (environment values)

A missing or wrong socket, port or path stops the program. Every other missing or wrong value closes the part
that needs it, and the desk and the log name it.

| Name | Secret | What it is |
|---|---|---|
| `SUPPORT_SOCKET` | no | the whole path of a Unix socket to listen on; no port is opened then |
| `HOST`, `PORT` | no | else: where to listen, `HOST` is `127.0.0.1` when missing |
| `SUPPORT_PATH`, `SUPPORT_PATH_TR` | no | `/support/` and `/tr/destek/`: always both, with both slashes, neither inside the other |
| `SUPPORT_ADDRESS` | no | the site's own address without a path, `https://example.test`: used for the links in notices |
| `SMTP_USER` | no | the mailbox the program signs in as; also the From address |
| `SMTP_PASSWORD` | **yes** | that mailbox's password |
| `SMTP_TLS_NAME` | no | the name on the mail server's certificate; the password is sent only over TLS to that name |
| `SMTP_ADDR` | no | the mail server, default `127.0.0.1:587`; port 465 means TLS from the first byte. Any server that takes a signed-in sender will do |
| `SUPPORT_TO` | no | where the notices of new messages go |
| `DESK_PASSWORD` | **yes** | the desk's password: at least 7 characters here, at least 8 where the panel stores it as a secret |
| `DESK_LANGUAGE` | no | `en` or `tr`: the desk until a language is picked there, and the notices; default `en` |
| `KEEP_CLOSED_DAYS` | no | a closed message is deleted after this many days; default 365 |
| `KEEP_SUSPICIOUS_DAYS` | no | a suspicious one after this many; default 90 |
| `DATA_LIMIT_MB` | no | the most all messages and pictures together may take; default 1024 |
| `REQUEST_LIMIT_KB` | no | the largest request the web server in front lets through; default 1024, which is Nginx's own default; at most 8192 |
| `DATA_DIR` | no | the program's one folder; default `data` beside `bin` |

The form and the privacy page say the two periods from these settings, so the words stay true.

## Socket or port, and what stands in front

Use the socket, in a folder that only this account can enter. A port on this machine can be reached by every
program on the server, and such a program could name any visitor's address in the header and so step around the
limits; the socket (0600) is open to this account alone. The program removes a socket that was left over, and
touches nothing else in its place.

What stands in front must:

- send only `/support/` and `/tr/destek/` here, and answer `/support` and `/tr/destek` with a redirect to them;
- hand on the `Host` header, and put the visitor's address last in `X-Forwarded-For`. Only that last value is
  read, and only on the socket or from a connection on this machine. A Go `ReverseProxy` appends the address of
  *its* caller: one behind another web server must pass that server's last value on instead;
- let a request of `REQUEST_LIMIT_KB` through, and wait 75 seconds for the answer to one with pictures;
- keep `robots.txt` for the whole site. The desk and the status pages carry `noindex` themselves.

The form and the desk share their origin with the rest of the site. A script on any other page of the site could
act on the desk in the browser of an operator who is signed in, so the site must stay free of foreign scripts.

## Limits

- One address: 5 messages and 10 additions in an hour. Everybody: 30 messages in an hour, 100 in a day, 5000
  in the list; 200 additions in an hour, 20 to one message.
- Suspicious ones: 3 from one address and 20 in all in an hour, 50 in a day, 300 kept, a fifth of the space.
- Pictures: 3 to a message, PNG or JPEG, up to 5 MB and 16 megapixels each. Each is decoded and drawn again,
  one at a time, so nothing of the sent file is kept. The form's page makes them small enough for one request of
  `REQUEST_LIMIT_KB`. 30 looked at in an hour for one address, 300 for everybody.
- Work on pictures: a JPEG is walked through before it is decoded; more than 20 scans, or anything a decoder might
  read in another way, is refused. Decoding ends after 10 seconds for a picture and 20 for a message, and may take
  88 MB of memory.
- Space: past 90 % of `DATA_LIMIT_MB` no more pictures are taken, past 100 % no more messages.
- Desk: 5 wrong passwords from one address in 15 minutes; 10 in an hour and 30 in a day from everybody, except a
  browser that has signed in before. The count for everybody survives a restart; the count for one address and
  the sign-ins themselves do not. A sign-in lasts 12 hours. 20 answers by e-mail in a day.

## Kinds and states

| Kind | States | Closed by |
|---|---|---|
| Problem | received, being looked at, accepted, fixed in version N, not a fault | the last two |
| Question | received, being looked at, answered | answered |
| Suggestion | received, being looked at, noted, planned, done in version N, not planned | the last two |

The time to deletion runs from the day a message is closed. Only an accepted problem gets the draft for
`site/problems.json`; the draft is written by the operator in our own words and is not stored.

## Data

    DATA_DIR/reports/R-2026-0001/           one folder per message: report.json and its pictures
    DATA_DIR/form.key, numbers.json, notice.json

The program writes nowhere else. It reads nothing else of its own accord; for sending mail Go reads the system's
list of certificate authorities and its name settings.

Files are 0600 and folders 0700. A message is on the disk before its sender is told that it was received. The
log holds the time, fixed words and counts: no text, no address, no message number, no key.

## Build, test, run

    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -buildvcs=false -ldflags "-s -w" -o support-form ./support/cmd/support
    go test ./support/...
    PORT=18099 SUPPORT_ADDRESS=http://127.0.0.1:18099 DESK_PASSWORD=... DATA_DIR=/tmp/support-data ./support-form

Another program can start it as a process of its own, without this `main`:

    debug.SetMemoryLimit(support.MemoryLimit)
    cfg, err := support.Load(get)      // get gives a setting's value by its name
    ln, err := support.Listen(cfg)     // or any listener
    err = support.Run(ctx, cfg, ln, os.Stderr)   // until ctx ends, then up to 25 seconds more

It is made for a hard limit of 300 MB of memory. With eight senders at once, each with three of the heaviest
pictures it takes, its peak was 214 MB (22 December 2026, Linux, the limit set by the system).
