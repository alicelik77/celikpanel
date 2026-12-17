package sitesandbox

import (
	"errors"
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
// the change carries it from that start.

// earlierHiddenLines are the InaccessiblePaths= lines a release before R4b
// rendered for the site kinds: every kind but PHP, and a site's own PHP
// service (with the system bus), each ending with the logins' folders (13 Dec
// 2026; units written before that were brought to it by that release's
// generation rules or are of an earlier generation, which the step names).
// They are alpha.170's, and stay exactly these: R4c (17 December 2026) adds
// the sandbox helper's root to this release's one list (NameHiddenPaths), and
// the R4b forms of this branch without it were never published, so only
// alpha.170's lines and this release's line exist on servers.
func earlierHiddenLines() []string {
	family := append([]string{}, InaccessiblePaths...)
	return []string{
		"InaccessiblePaths=" + withOptional(append(append([]string{}, family...), LoginJailsHidden)),
		"InaccessiblePaths=" + withOptional(append(append([]string{}, family...), PHPHiddenBus, LoginJailsHidden)),
	}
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
