package main

import "testing"

// Security release (20 November 2026): nginx passes a Node.js site's public
// visitors to its application port on this server. The Agent does not trust
// the Panel's value: a port of this server's own services (the database web
// tools on 8306, the mail filter's controller, the panel itself) or of the
// service apps' and programs' range is refused before any vhost is written.
func TestNodeVhostRefusesAPortOfTheServersOwnServices(t *testing.T) {
	for _, port := range []int{8306, 11334, 1923, 2083, 3306, 5432, 8891, 21010, 30010} {
		req := validApplyVhostRequest(t)
		req.ProjectType = "node"
		req.AppPort = port
		if _, err := validatedVhostData(&req); err == nil {
			t.Fatalf("a Node.js vhost was accepted for port %d", port)
		}
	}
	req := validApplyVhostRequest(t)
	req.ProjectType = "node"
	req.AppPort = 3001
	if _, err := validatedVhostData(&req); err != nil {
		t.Fatalf("an ordinary Node.js port was refused: %v", err)
	}
}

// Slice B1, second fix round, point 1: a Node.js site recorded on 1924 (the
// panel's tools' door since B1; a port an owner could choose before the port
// lists existed) keeps everything it had: its vhost is rendered, and so is a
// certificate operation's rewrite of it (the validation names and the
// probe). Only a NEW choice of 1924 is refused, by the Panel.
func TestNodeVhostKeepsASiteOnTheToolsPort(t *testing.T) {
	req := validApplyVhostRequest(t)
	req.ProjectType = "node"
	req.AppPort = 1924
	if data, err := validatedVhostData(&req); err != nil || data.AppPort != 1924 {
		t.Fatalf("the vhost of a site on 1924 was refused: %v", err)
	}
	req.ACMEChallengeNames = []string{"mail.example.test"}
	req.ProbeValidation = true
	if _, err := validatedVhostData(&req); err != nil {
		t.Fatalf("a certificate operation's rewrite of a site on 1924 was refused: %v", err)
	}
}
