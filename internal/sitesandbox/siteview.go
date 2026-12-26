package sitesandbox

import (
	"errors"
	"path"
	"strings"
)

// The site view for units written before R4b (16 December 2026).
//
// A long-running unit of a site (a program, a Python app, a service app, a
// Node.js site, a site's own PHP service) is written again only by an
// operation on it. The Agent's site view step (cmd/agent/site_view_step.go)
// brings the units an earlier release wrote to this release's form in place,
// with SiteViewForm: their one InaccessiblePaths= line becomes the one list
// (SiteHiddenPathsLine), and the account's filtered /etc/passwd and /etc/group
// (AccountViewLine) are bound right before it, where this release renders
// them. R5a (17 December 2026): the line that refuses io_uring
// (NoIOURingLine) is put right after the family's call deny line, where render
// writes it, in the same write, also in a unit that already had the view.
// Nothing else of the text changes (its Description keeps the domain
// until the unit is next written by an operation on it). A unit started after
// the change carries it from that start. H1 (19 December 2026): the list grew
// by Apache's and Exim's folders, so a unit with the one line beta.1 and
// beta.2 wrote is brought to this release's line by the same write, in place,
// exactly as alpha.170's are (publishedHiddenLines).

// The InaccessiblePaths= lines published releases wrote into site units (H1,
// 19 December 2026). They are frozen text, never computed from the lists in
// directives.go: a list that grows must not change what the step recognises
// as a line CelikPanel wrote, or every unit of the release before it would be
// named "not one CelikPanel wrote" and left with the narrower line.
//
//   - v0.1.0-alpha.170 rendered two lines for the site kinds: every kind but a
//     site's own PHP service, and that service with the system bus, each
//     ending with the logins' folders (13 Dec 2026; units written before that
//     were brought to it by that release's generation rules or are of an
//     earlier generation, which the step names). Frozen as
//     earlierHiddenLines() rendered them on main 402d7a9c3, from the family
//     list (InaccessiblePaths), which is unchanged since.
//   - v0.1.0-beta.1 (release commit 82ea7e35c) and v0.1.0-beta.2 (2436d0b1c)
//     rendered one line for every kind that runs a site's code (R4b and R4c:
//     the family, NameHiddenPaths of that time, the logins' folders): the
//     same text in both, taken from SiteHiddenPathsLine() built at each tag,
//     and the line in every site unit those releases wrote (programs, Python
//     apps, service apps, Node.js sites, a site's own PHP service, scheduled
//     tasks, the steps).
//   - v0.1.0-beta.3 (release commit 425b5fbec) rendered one line for every
//     kind that runs a site's code and for scheduled tasks: beta's line with
//     H1's folders of Apache and Exim, taken from SiteHiddenPathsLine(),
//     render() and TaskDirectives() built at the tag (its release record, 20
//     December 2026).
//   - v0.1.0-beta.4 (release commit bc5a57ec9) rendered the same line as
//     beta.3 for every kind and for scheduled tasks, taken from
//     SiteHiddenPathsLine(), render() and TaskDirectives() built at the tag
//     (its release record, 20 December 2026).
//   - v0.1.0-beta.5 (release commit 366bf79d6) rendered the same line as
//     beta.3 for every kind and for scheduled tasks, taken from
//     SiteHiddenPathsLine(), render() and TaskDirectives() built at the tag
//     (its release record, 21 December 2026).
//   - v0.1.0-beta.6 (release commit 5432fb6eb) rendered the same line as
//     beta.3 for every kind and for scheduled tasks, taken from
//     SiteHiddenPathsLine(), render() and TaskDirectives() built at the tag
//     (its release record, 23 December 2026).
//   - v0.1.0-beta.7 (release commit 32b965d9b) rendered the same line as
//     beta.3 for every kind and for scheduled tasks, taken from
//     SiteHiddenPathsLine(), render() and TaskDirectives() built at the tag
//     (its release record, 24 December 2026).
//   - v0.1.0-beta.8 (release commit d7502e189) rendered the same line as
//     beta.3 for every kind and for scheduled tasks, taken from
//     SiteHiddenPathsLine(), render() and TaskDirectives() built at the tag
//     (its release record, 24 December 2026).
//   - v0.1.0-beta.9 (release commit b60e7f5f5) rendered the same line as
//     beta.3 for every kind and for scheduled tasks, taken from
//     SiteHiddenPathsLine(), render() and TaskDirectives() built at the tag
//     (its release record, 24 December 2026).
//   - v0.1.0-beta.10 (release commit 369986718) rendered the same line as
//     beta.3 for every kind and for scheduled tasks, taken from
//     SiteHiddenPathsLine(), render() and TaskDirectives() built at the tag
//     (its release record, 25 December 2026).
//   - v0.1.0-beta.11 (release commit 7c80264e4) rendered the same line as
//     beta.3 for every kind and for scheduled tasks, taken from
//     SiteHiddenPathsLine(), render() and TaskDirectives() built at the tag
//     (its release record, 26 December 2026).
//
// The R4b forms of the branch before beta.1 without the sandbox helper's root
// were never published, so no other line exists on servers.
const (
	hiddenLineAlpha170 = "InaccessiblePaths=-/run/celikpanel -/run/php -/run/php-fpm -/etc/celikpanel -/var/lib/celikpanel " +
		"-/var/lib/celikpanel-agent -/var/lib/celikpanel-agent-private -/var/log/celikpanel -/root -/opt/celikpanel/toolchains " +
		"-/var/spool/postfix -/run/celikpanel-ftp"
	hiddenLineAlpha170PHP = "InaccessiblePaths=-/run/celikpanel -/run/php -/run/php-fpm -/etc/celikpanel -/var/lib/celikpanel " +
		"-/var/lib/celikpanel-agent -/var/lib/celikpanel-agent-private -/var/log/celikpanel -/root -/opt/celikpanel/toolchains " +
		"-/var/spool/postfix -/run/dbus -/run/celikpanel-ftp"
	hiddenLineBeta1 = "InaccessiblePaths=-/run/celikpanel -/run/php -/run/php-fpm -/etc/celikpanel -/var/lib/celikpanel " +
		"-/var/lib/celikpanel-agent -/var/lib/celikpanel-agent-private -/var/log/celikpanel -/root -/opt/celikpanel/toolchains " +
		"-/var/spool/postfix -/etc/nginx -/var/log -/etc/postfix -/etc/postfwd -/etc/dovecot -/etc/opendkim -/var/mail " +
		"-/etc/letsencrypt -/etc/bind -/var/cache/bind -/etc/named.conf -/var/named -/etc/powerdns -/var/lib/powerdns " +
		"-/etc/systemd/system -/run/systemd/transient -/run/systemd/userdb -/run/dbus -/etc/ssh/sshd_config.d -/etc/vsftpd " +
		"-/etc/cron.allow -/etc/at.allow -/etc/passwd- -/etc/group- -/var/backups -/etc/subuid -/etc/subuid- -/etc/subgid " +
		"-/etc/subgid- -/etc/celikpanel-reach -/run/celikpanel-reach -/var/cache/celikpanel -/var/lib/celikpanel-dkim " +
		"-/var/lib/celikpanel-site-certificates -/var/lib/celikpanel-acme -/var/lib/celikpanel-postfwd " +
		"-/var/lib/celikpanel-quota-warning -/var/lib/celikpanel-mail-renewal -/var/lib/celikpanel-imports " +
		"-/var/lib/celikpanel-webmail -/run/systemd/units -/run/systemd/sessions -/run/systemd/users -/run/utmp " +
		"-/etc/ssl/celikpanel -/var/www/celikpanel/access -/run/celikpanel-sandbox -/run/celikpanel-ftp"
	hiddenLineBeta3 = "InaccessiblePaths=-/run/celikpanel -/run/php -/run/php-fpm -/etc/celikpanel -/var/lib/celikpanel " +
		"-/var/lib/celikpanel-agent -/var/lib/celikpanel-agent-private -/var/log/celikpanel -/root -/opt/celikpanel/toolchains " +
		"-/var/spool/postfix -/etc/nginx -/etc/apache2 -/etc/httpd -/var/log -/etc/postfix -/etc/exim4 -/var/spool/exim4 " +
		"-/var/lib/exim4 -/etc/exim -/etc/mail -/var/spool/exim -/etc/postfwd -/etc/dovecot -/etc/opendkim -/var/mail " +
		"-/etc/letsencrypt -/etc/bind -/var/cache/bind -/etc/named.conf -/var/named -/etc/powerdns -/var/lib/powerdns " +
		"-/etc/systemd/system -/run/systemd/transient -/run/systemd/userdb -/run/dbus -/etc/ssh/sshd_config.d -/etc/vsftpd " +
		"-/etc/cron.allow -/etc/at.allow -/etc/passwd- -/etc/group- -/var/backups -/etc/subuid -/etc/subuid- -/etc/subgid " +
		"-/etc/subgid- -/etc/celikpanel-reach -/run/celikpanel-reach -/var/cache/celikpanel -/var/lib/celikpanel-dkim " +
		"-/var/lib/celikpanel-site-certificates -/var/lib/celikpanel-acme -/var/lib/celikpanel-postfwd " +
		"-/var/lib/celikpanel-quota-warning -/var/lib/celikpanel-mail-renewal -/var/lib/celikpanel-imports " +
		"-/var/lib/celikpanel-webmail -/run/systemd/units -/run/systemd/sessions -/run/systemd/users -/run/utmp " +
		"-/etc/ssl/celikpanel -/var/www/celikpanel/access -/run/celikpanel-sandbox -/run/celikpanel-ftp"
)

// publishedHiddenLine is one frozen line and the published releases that
// wrote it, oldest first.
type publishedHiddenLine struct {
	Releases []string
	Line     string
}

// publishedHiddenLines are the lines the site view step brings to this
// release's line, oldest first. When a release is published with a changed
// list, its release record adds its line here as text, named by the release
// (or adds the release to the entry whose line it kept);
// TestTheNewestPublishedHiddenLineIsFrozen fails until it does.
var publishedHiddenLines = []publishedHiddenLine{
	{Releases: []string{"v0.1.0-alpha.170"}, Line: hiddenLineAlpha170},
	{Releases: []string{"v0.1.0-alpha.170"}, Line: hiddenLineAlpha170PHP},
	{Releases: []string{"v0.1.0-beta.1", "v0.1.0-beta.2"}, Line: hiddenLineBeta1},
	{Releases: []string{"v0.1.0-beta.3", "v0.1.0-beta.4", "v0.1.0-beta.5", "v0.1.0-beta.6", "v0.1.0-beta.7", "v0.1.0-beta.8", "v0.1.0-beta.9", "v0.1.0-beta.10", "v0.1.0-beta.11"}, Line: hiddenLineBeta3},
}

// earlierHiddenLines are the frozen lines: the forms of the one
// InaccessiblePaths= line SiteViewForm replaces with this release's.
func earlierHiddenLines() []string {
	out := make([]string, 0, len(publishedHiddenLines))
	for _, p := range publishedHiddenLines {
		out = append(out, p.Line)
	}
	return out
}

// Errors of SiteViewForm: the text is not a form the step changes, and is left
// as it is.
var (
	ErrSiteViewNoUser       = errors.New("the unit has no single User= line")
	ErrSiteViewHiddenLine   = errors.New("the unit has no single InaccessiblePaths= line")
	ErrSiteViewHiddenOther  = errors.New("the unit's InaccessiblePaths= line is not one CelikPanel wrote")
	ErrSiteViewAccountOther = errors.New("the unit binds something else over /etc/passwd or /etc/group")
)

// SiteViewAccount is the account of a unit's text: its one User= line.
func SiteViewAccount(body string) (string, error) {
	account := ""
	for _, l := range strings.Split(body, "\n") {
		if v, ok := strings.CutPrefix(l, "User="); ok {
			if account != "" {
				return "", ErrSiteViewNoUser
			}
			account = v
		}
	}
	if account == "" || CheckValue(account) != nil || strings.ContainsAny(account, "/ ") {
		return "", ErrSiteViewNoUser
	}
	return account, nil
}

// SiteViewForm is body in this release's site view form, and whether that
// changed anything. A body already in it comes back unchanged (false). A body
// that is not CelikPanel's form of a site unit comes back with an error and is
// left as it is.
func SiteViewForm(body string) (string, bool, error) {
	account, err := SiteViewAccount(body)
	if err != nil {
		return "", false, err
	}
	view := AccountViewLine(account)
	want := SiteHiddenPathsLine()
	lines := strings.Split(body, "\n")
	hidden, bound := -1, -1
	for i, l := range lines {
		switch {
		case strings.HasPrefix(l, "InaccessiblePaths="):
			if hidden >= 0 {
				return "", false, ErrSiteViewHiddenLine
			}
			hidden = i
		case l == view:
			if bound >= 0 {
				return "", false, ErrSiteViewAccountOther
			}
			bound = i
		case strings.HasPrefix(l, "BindReadOnlyPaths=") && (strings.Contains(l, ":/etc/passwd") || strings.Contains(l, ":/etc/group")):
			return "", false, ErrSiteViewAccountOther
		}
	}
	if hidden < 0 {
		return "", false, ErrSiteViewHiddenLine
	}
	deny, uring, err := siteViewCallLines(lines)
	if err != nil {
		return "", false, err
	}
	if lines[hidden] == want && bound == hidden-1 && uring >= 0 {
		return body, false, nil
	}
	// A newer release's form (H1 fix round, 19 December 2026): this
	// release's line with further paths after it, the account files bound
	// and io_uring refused where this release writes them. It hides more,
	// never less, and only CelikPanel's own text reaches here (the step
	// checks the seal first), so a server taken back to this release leaves
	// it as it is: unchanged, not restarted, not named.
	if newerHiddenLine(lines[hidden], want) && bound == hidden-1 && uring >= 0 {
		return body, false, nil
	}
	known := lines[hidden] == want
	for _, earlier := range earlierHiddenLines() {
		if lines[hidden] == earlier {
			known = true
		}
	}
	if !known || (bound >= 0 && bound != hidden-1) {
		return "", false, ErrSiteViewHiddenOther
	}
	out := make([]string, 0, len(lines)+2)
	for i, l := range lines {
		switch i {
		case hidden:
			if bound < 0 {
				out = append(out, view)
			}
			out = append(out, want)
		case deny:
			out = append(out, l)
			if uring < 0 {
				out = append(out, NoIOURingLine)
			}
		default:
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n"), true, nil
}

// newerHiddenLine says whether line is want followed by one or more further
// words, each an optional absolute path ("-/a/b": a dash, a clean absolute
// path, no space, quote, backslash, control character or "%", and not "/"
// itself) that want does not already name. Anything else (a word of want
// removed, moved or without its dash, a word in the middle, a second space)
// is not this shape.
func newerHiddenLine(line, want string) bool {
	rest, ok := strings.CutPrefix(line, want+" ")
	if !ok || rest == "" {
		return false
	}
	known := map[string]bool{}
	for _, w := range strings.Split(strings.TrimPrefix(want, "InaccessiblePaths="), " ") {
		known[w] = true
	}
	for _, w := range strings.Split(rest, " ") {
		p, ok := strings.CutPrefix(w, "-")
		if !ok || len(p) < 2 || p[0] != '/' || path.Clean(p) != p || known[w] || CheckValue(p) != nil {
			return false
		}
		known[w] = true
	}
	return true
}

// ErrSiteViewCallLine: the unit has not exactly one line of the family's call
// deny list, or its io_uring line is not right after it.
var ErrSiteViewCallLine = errors.New("the unit's call filter lines are not the ones CelikPanel wrote")

// siteViewCallLines finds the family's one call deny line (SyscallDeny) and
// the io_uring line right after it (R5a, 17 December 2026; -1 when the unit
// does not carry it yet, as alpha.170's units do not). Every unit of the
// current generation CelikPanel wrote for a site has the deny line.
func siteViewCallLines(lines []string) (deny, uring int, err error) {
	deny, uring = -1, -1
	for i, l := range lines {
		switch l {
		case "SystemCallFilter=" + SyscallDeny:
			if deny >= 0 {
				return -1, -1, ErrSiteViewCallLine
			}
			deny = i
		case NoIOURingLine:
			if uring >= 0 {
				return -1, -1, ErrSiteViewCallLine
			}
			uring = i
		}
	}
	if deny < 0 || (uring >= 0 && uring != deny+1) {
		return -1, -1, ErrSiteViewCallLine
	}
	return deny, uring, nil
}
