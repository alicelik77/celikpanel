# support: write to us about CelikPanel

One small program for `support.<our domain>`: a public form (Problem, Question or Suggestion) that needs no
account, a private status page for each sender, and one page, `/desk`, where the operator reads and answers.

It is not part of the panel. Nothing imports it, no release archive carries it (`apart_test.go` proves both),
and no installed panel sends anything to it. It uses the Go standard library only and keeps files, no
database.

## Where the code came from

Started from the enquiry program of another project of the same owner (`akkimglobal-site`,
`enquiry-handler`, December 2026). Adapted from it: the settings, the one-time ticket with the silent
computation, the limits, the mail sender with its test server, the page's worker. New here: the pictures, the status page
and its key, the kinds and states, the check for secrets, the draft for the public problem list, the total
size limit. The fonts are byte copies of `download-portal/assets/fonts/` (a test compares them).

## Pages

| Address | What it is |
|---|---|
| `/`, `/tr/` | the form; `?kind=`, `?version=`, `?system=`, `?page=` may fill in fields, each checked against what it may hold |
| `/status`, `/tr/status` | a message's own page; its key stands behind `#`, so it reaches no log and no referrer |
| `/privacy`, `/tr/gizlilik` | what is kept, for how long, how to delete it |
| `/desk` | the operator's page, behind one password; linked nowhere |
| `/health` | always answers while the program runs |

Everything works without scripts too, except that pictures cannot be made smaller in the browser then, and
that a message sent so waits among the suspicious ones until the operator takes it into the list.

## Settings (environment values)

Only a missing or wrong `PORT` stops the program. Every other missing or wrong value closes the part that needs
it, and the desk and the log name it.

| Name | Secret | What it is |
|---|---|---|
| `HOST`, `PORT` | no | where to listen; the panel gives both |
| `SUPPORT_ADDRESS` | no | this site's own address, `https://support.example.test`: used for the link in notices |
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
| `REQUEST_LIMIT_KB` | no | the largest request the web server in front lets through; default 1024, which is Nginx's own default |
| `DATA_DIR` | no | the data folder; default `data` beside `bin` |

The form and the privacy page say the two periods from these settings, so the words stay true.

## Limits

- One address: 5 messages and 10 additions in an hour. Everybody: 30 messages in an hour, 100 in a day, 5000
  in the list; 200 additions in an hour, 20 to one message.
- Suspicious ones: 3 from one address and 20 in all in an hour, 50 in a day, 300 kept, a fifth of the space.
- Pictures: 3 to a message, PNG or JPEG, up to 5 MB and 30 megapixels each. Each is decoded and drawn again,
  one at a time, so nothing of the sent file is kept. The form's page makes them small enough for one request of
  `REQUEST_LIMIT_KB`. 30 looked at in an hour for one address, 300 for everybody.
- Space: past 90 % of `DATA_LIMIT_MB` no more pictures are taken, past 100 % no more messages.
- Desk: 5 wrong passwords from one address in 15 minutes; 10 in an hour and 30 in a day from everybody, except a
  browser that has signed in before. A sign-in lasts 12 hours. 20 answers by e-mail in a day.

## Kinds and states

| Kind | States | Closed by |
|---|---|---|
| Problem | received, being looked at, accepted, fixed in version N, not a fault | the last two |
| Question | received, being looked at, answered | answered |
| Suggestion | received, being looked at, noted, planned, done in version N, not planned | the last two |

The time to deletion runs from the day a message is closed. Only an accepted problem gets the draft for
`site/problems.json`; the draft is written by the operator in our own words and is not stored.

## Data

    app/bin/support                         the program
    app/data/reports/R-2026-0001/           one folder per message: report.json and its pictures
    app/data/form.key, numbers.json, notice.json

Files are 0600 and folders 0700. A message is on the disk before its sender is told that it was received. The
log holds the time, fixed words and counts: no text, no address, no message number, no key.

## Build, test, run

    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -buildvcs=false -ldflags "-s -w" -o support ./support
    go test ./support
    PORT=18099 SUPPORT_ADDRESS=http://127.0.0.1:18099 DESK_PASSWORD=... DATA_DIR=/tmp/support-data ./support

It runs as an uploaded program of CelikPanel: program file `support`, health path `/health`. It needs no
further right, writes only its data folder, and stays under the panel's 512 MB.
