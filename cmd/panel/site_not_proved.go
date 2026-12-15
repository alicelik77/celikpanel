package main

import (
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/transport"
)

// A step the Agent refused because the site's home was not proved to be the
// site of the request (14 December 2026, D-053's last fix round;
// cmd/agent/site_step_proof.go). The Agent's answer is a typed line
// "SITE_NOT_PROVED(<reason>): the folder named after "<domain>" ...", which
// reaches the Panel as an RPC error or as an answer's error text. Nothing was
// read or written. A customer or reseller reads that the site's files could
// not be confirmed and that the provider acts; the administrator reads the
// reason, the folder and the next action.
//
// Agent'ın sitenin evini isteğin sitesi olarak kanıtlayamadığı için reddettiği
// adım: hiçbir şey okunmadı ve yazılmadı. Müşteri ya da bayi dosyaların
// doğrulanamadığını ve sağlayıcının işlem yapacağını okur; yönetici nedeni,
// klasörü ve sonraki adımı okur.

const errCodeSiteNotProved = transport.SiteNotProved

// siteNotProvedAgentReason is the reason word of an Agent answer that
// carries a reason field of its own (cmd/agent/site_step_proof.go).
const siteNotProvedAgentReason = "site_not_proved"

const siteNotProvedMessage = "This was not done, and nothing was read or written: the site's files on the server " +
	"could not be confirmed as this site's own. Read the page again; if it stays, ask your provider."

var siteNotProvedLine = regexp.MustCompile(`SITE_NOT_PROVED\(([a-z_]+)\): the folder named after "([^"]*)"`)

// siteNotProvedAdminReasons: the administrator's reason for each of the
// Agent's (the two that name a fault of the request share one).
var siteNotProvedAdminReasons = map[string]string{
	transport.SiteNotProvedAbsent:     "absent_admin",
	transport.SiteNotProvedNoMark:     "no_mark_admin",
	transport.SiteNotProvedOtherSite:  "other_site_admin",
	transport.SiteNotProvedLaterSite:  "later_site_admin",
	transport.SiteNotProvedUnreadable: "unreadable_admin",
	transport.SiteNotProvedName:       "incomplete_admin",
	transport.SiteNotProvedNoIdentity: "incomplete_admin",
}

var siteNotProvedAdminMessages = map[string]string{
	"absent_admin": "Nothing was read or written: the folder of {name} ({folder}) is missing on this server. " +
		"Delete the site and add it again, then restore its backup if it has one.",
	"no_mark_admin": "Nothing was read or written: the folder {folder} does not carry CelikPanel's mark of this site " +
		"(it was made or replaced outside CelikPanel). Check it on the server; to start again, move it aside, " +
		"delete the site and add it again, then put its files back.",
	"other_site_admin": "Nothing was read or written: the folder {folder} belongs to an earlier site named {name}. " +
		"Move it aside on the server, then delete this site and add it again.",
	"later_site_admin": "Nothing was read or written: this request was for an earlier site named {name}, and the folder " +
		"{folder} now belongs to a later site of that name. Nothing on the server is to be moved: read the page again.",
	"unreadable_admin": "Nothing was read or written: CelikPanel could not read the mark of the folder {folder}. " +
		"Check the folder and its file system on the server, then try again.",
	"incomplete_admin": "Nothing was read or written: the request did not name the site {name} completely. " +
		"This is a fault in CelikPanel: try again; if it stays, report it.",
}

// siteNotProvedFromText finds the Agent's typed line in an error's or an
// answer's text.
func siteNotProvedFromText(text string) (reason, domain string, ok bool) {
	m := siteNotProvedLine.FindStringSubmatch(text)
	if m == nil {
		return "", "", false
	}
	return m[1], m[2], true
}

// siteChangedMessage covers each case the re-read catches (domainRowStill
// compares the name and the subscription): the site deleted, renamed or
// moved to another subscription, or its name now another site's.
const siteChangedMessage = "This was not done, and nothing was changed: while it waited, the site was deleted, " +
	"renamed or moved to another subscription, or its name went to another site. Read the page again to see the site as it is now."

// classifySiteNotProved is the classification of the Agent's typed refusal,
// and of the Panel's own (errSiteChanged, domain_still.go).
func classifySiteNotProved(err error) (agentRPCPlatformErrorClassification, bool) {
	if err == nil {
		return agentRPCPlatformErrorClassification{}, false
	}
	if errors.Is(err, errSiteChanged) {
		return agentRPCPlatformErrorClassification{
			Status: http.StatusConflict, Code: errCodeSiteChanged, Message: siteChangedMessage,
		}, true
	}
	reason, domain, ok := siteNotProvedFromText(err.Error())
	if !ok {
		return agentRPCPlatformErrorClassification{}, false
	}
	adminReason := siteNotProvedAdminReasons[reason]
	if adminReason == "" {
		adminReason = "incomplete_admin"
	}
	folder := ""
	if home, homeErr := hostingpath.SiteHome(domain); homeErr == nil {
		folder = home
	}
	vars := map[string]string{"name": domain, "folder": folder}
	message := strings.NewReplacer("{name}", domain, "{folder}", folder).Replace(siteNotProvedAdminMessages[adminReason])
	return agentRPCPlatformErrorClassification{
		Status:       http.StatusConflict,
		Code:         errCodeSiteNotProved,
		Message:      siteNotProvedMessage,
		AdminReason:  adminReason,
		AdminVars:    vars,
		AdminMessage: message,
	}, true
}
