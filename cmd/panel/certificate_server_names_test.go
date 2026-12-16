package main

import (
	"context"
	"net/http"
	"testing"
	"time"
)

// A name another certificate of this server is responsible for (the server's
// own mail name, the panel's name, web mail's address) is never put in a
// site's certificate: nginx answers its challenges from the panel's own
// folder, so the whole request failed (16 Dec 2026, a one-server setup whose
// mail name is mail.<main domain>).

func TestASiteCertificateLeavesTheServersOwnNamesOut(t *testing.T) {
	for _, tc := range []struct {
		name, key, value string
		want             []string
	}{
		{"the server's mail name is mail.<domain>", settingMailHostname, "mail.example.test", []string{"www.example.test"}},
		{"web mail's address is mail.<domain>", settingWebmailAddress, `{"host":"mail.example.test","enabled_at":"2026-12-16T11:00:00Z"}`, []string{"www.example.test"}},
		// A customer's domain beside the server's own mail name on the main
		// domain: its own mail.<domain> stays as today.
		{"the server's mail name is another domain's", settingMailHostname, "mail.main.test", []string{"www.example.test", "mail.example.test"}},
		{"the server's mail name is not mail.<anything>", "", "", []string{"www.example.test", "mail.example.test"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, domainID, agent := newCoverMailFixture(t, certificateNameHere)
			if tc.key != "" {
				if err := p.setSetting(context.Background(), tc.key, tc.value); err != nil {
					t.Fatal(err)
				}
			}
			code, answer := issueCertificateForTest(t, p, domainID, `{"email":"admin@example.test","auto_renew":true}`)
			if code != http.StatusOK {
				t.Fatalf("issue = %d %v", code, answer)
			}
			// Retry: the same request again, as Reissue sends it.
			code, answer = issueCertificateForTest(t, p, domainID, `{"email":"admin@example.test","auto_renew":true,"reissue":true}`)
			if code != http.StatusOK {
				t.Fatalf("request again = %d %v", code, answer)
			}
			if len(agent.issueAliases) != 2 {
				t.Fatalf("requests = %v", agent.issueAliases)
			}
			for i, got := range agent.issueAliases {
				if !equalStringSlices(got, tc.want) {
					t.Fatalf("request %d asked for %v, want %v", i+1, got, tc.want)
				}
			}
			left := len(tc.want) == 1
			if _, secure := secureMailOf(t, p, domainID); left && (secure != 0 || answer["mail_served"] != false || answer["mail_name"] != nil) {
				t.Fatalf("mail serves a certificate without the name: secure=%d %v", secure, answer)
			}
		})
	}
}

func TestAskingForTheServersOwnMailNameIsRefusedBeforeAnythingIsRequested(t *testing.T) {
	p, domainID, agent := newCoverMailFixture(t, certificateNameHere)
	if err := p.setSetting(context.Background(), settingMailHostname, "mail.example.test"); err != nil {
		t.Fatal(err)
	}
	code, answer := issueCertificateForTest(t, p, domainID, `{"email":"admin@example.test","auto_renew":true,"include_mail":true}`)
	if code != http.StatusConflict {
		t.Fatalf("include_mail of the server's own name = %d %v", code, answer)
	}
	if len(agent.issueAliases) != 0 || agent.siteWrites() != 0 {
		t.Fatalf("something was requested or written: requests=%v writes=%d", agent.issueAliases, agent.siteWrites())
	}
}

// At its renewal, an earlier release's certificate moves to the operating
// system's renewal with a new request: the server's own mail name is left out
// of it unless mail serves this certificate for that name.
func TestAMoveAtRenewalLeavesTheServersOwnMailNameOut(t *testing.T) {
	for _, tc := range []struct {
		name     string
		mailHost string
		want     []string
	}{
		{"the server's mail name", "mail.ssl-state.example", []string{"www.ssl-state.example"}},
		{"another name", "mail.panel.example", []string{"www.ssl-state.example", "mail.ssl-state.example"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, domainID, oldID, agent := newLegacyMoveFixture(t, "letsencrypt", "Let's Encrypt", time.Now().Add(20*24*time.Hour), "")
			agent.mailInCertificate = true
			agent.movedDropsMail = len(tc.want) == 1
			if err := p.setSetting(context.Background(), settingMailHostname, tc.mailHost); err != nil {
				t.Fatal(err)
			}
			p.runDueCertRenewals()
			agent.mu.Lock()
			moves := append([]ValidationRestoreIssueRequest(nil), agent.moveCalls...)
			agent.mu.Unlock()
			if len(moves) != 1 || !equalStringSlices(moves[0].Aliases, tc.want) {
				t.Fatalf("moves = %+v, want aliases %v", moves, tc.want)
			}
			if row := activeLegacyMoveRow(t, p, domainID); row.id == oldID || row.renewalStatus != "renewed" {
				t.Fatalf("the certificate did not move: %+v", row)
			}
		})
	}
}

// The SSL page's list never says the server's own mail name is missing from
// the domain's certificate: it says the server's mail certificate's state.
func TestCoverageSaysTheServersMailCertificateForTheServersOwnMailName(t *testing.T) {
	until := time.Date(2027, time.March, 1, 0, 0, 0, 0, time.UTC)
	in := coverageInput{
		Domain: "example.test", CertificateKnown: true, MailHere: true,
		Certificate:    &coverageCertificate{Names: []string{"example.test", "www.example.test"}, WebUsable: true, Trusted: true, ExpiresAt: until},
		ServerMailHost: "mail.example.test", ToldHost: "mail.other.test",
		ServerMail: coverageServerMail{State: "ready", ExpiresAt: until},
		DNS:        map[string]certificateNameCheck{"mail.example.test": {Name: "mail.example.test", State: certificateNameHere}},
	}
	line, shown := in.mailNameLine("mail.example.test")
	if !shown || line.State != coverageProtected || line.By != coverageByServerMail || line.Action != "" {
		t.Fatalf("line = %+v shown=%t", line, shown)
	}
	in.ServerMail = coverageServerMail{State: "pending"}
	if line, _ := in.mailNameLine("mail.example.test"); line.Reason != coverageReasonServerMailNotReady || line.Action != "" {
		t.Fatalf("pending line = %+v", line)
	}
	// Web mail's own address: its own line says it; no mail-name line.
	in.ServerMailHost = "mail.other.test"
	in.ServerNames = map[string]bool{"mail.example.test": true}
	if _, shown := in.mailNameLine("mail.example.test"); shown {
		t.Fatal("web mail's own address is listed as a name missing from the domain's certificate")
	}
	// A customer's own mail.<domain>: as today.
	in.ServerNames = nil
	if line, _ := in.mailNameLine("mail.example.test"); line.Reason != coverageReasonNotInCertificate || line.Action != coverageActionCoverMail {
		t.Fatalf("customer line = %+v", line)
	}
}
