package main

import (
	"errors"
	"strings"

	"github.com/alicelik/celikpanel/internal/transport"
)

// siteAccountRefusal (R4c6, 17 December 2026; the re-read's N3) is a command
// the Agent was to run with a site's account that was never started: the
// run-as-site step refused it (its exit status 125 with this start's marked
// line, site_account_exec_linux.go), or the Agent could not prepare what the
// step needs (the account's own copy of the account files). Line is the
// step's whole line: the reason, who acts (the server's administrator) and
// the next action. It is a prerequisite of the server, never the customer's
// file or password: every caller hands it on as it is (its text is
// transport.SiteStepRefusedText, which the Panel and the screens read), and
// no caller tries again in a loop or reports success.
//
// Adım reddedildi: sitenin hesabıyla hiçbir şey çalıştırılmadı; satırın tamamı
// sunucunun yöneticisinindir.
type siteAccountRefusal struct {
	Line string
}

func (r *siteAccountRefusal) Error() string { return transport.SiteStepRefusedText(r.Line) }

// siteAccountRefusalLimit bounds a line (the step's own lines are far shorter).
const siteAccountRefusalLimit = 4000

func newSiteAccountRefusal(line string) *siteAccountRefusal {
	line = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return ' '
		}
		return r
	}, strings.TrimSpace(line))
	if len(line) > siteAccountRefusalLimit {
		line = line[:siteAccountRefusalLimit]
	}
	return &siteAccountRefusal{Line: line}
}

// siteAccountAnswer is an answer's error text: a refused step's typed text,
// whole and first (the Panel reads it by its first word), or prefix and the
// error, bounded to limit as before.
func siteAccountAnswer(prefix string, err error, limit int) string {
	if refusal, ok := siteAccountRefusalOf(err); ok {
		return refusal.Error()
	}
	return prefix + boundedText(err.Error(), limit)
}

// siteAccountRefusalOf finds the refusal in err.
func siteAccountRefusalOf(err error) (*siteAccountRefusal, bool) {
	var refusal *siteAccountRefusal
	if errors.As(err, &refusal) && refusal != nil {
		return refusal, true
	}
	return nil, false
}
