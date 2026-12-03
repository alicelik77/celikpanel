package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// egressFileAlpha155Closed is the SMTP block's file as alpha.155 writes it
// without the submission exception (rendered from the release commit
// 1eddcbeeb): port 25, 465 and 587 refused on every address.
const egressFileAlpha155Closed = `# CelikPanel site sandbox: SMTP egress block (docs/SITE-SANDBOX.md).
# Members of @smtp_blocked are the cgroups of sandboxed programs (celiksvc-*,
# celiksvcinst-*, celikrt-*, celikrtbuild-*, celikapp-*, celikappinst-*, celikgit-*) and of
# sites' scheduled tasks (celikcron-*).
# They cannot connect to port 25, 465 or 587 on any address, 127.0.0.1 included.
# (Sites cannot send mail through this server: CelikPanel opens 465 and 587 to them only
# while those ports are its own submission services that take a mailbox's password.)
# Nothing outside reaches a port they opened on another address than loopback. Each unit
# adds its own cgroup before it starts and removes it after it stops (a task's cgroup stays
# while processes it left run in it); celikpanel-egress-guard.timer loads this file again
# and re-adds running units every 30 seconds.
# It works without CelikPanel. Removing it: nft delete table inet celikpanel_egress
#
# CelikPanel site korumasi: korumadaki programlar 25, 465 ve 587 numarali portlara
# hicbir adrese (127.0.0.1 dahil) baglanamaz.
table inet celikpanel_egress {
	set smtp_blocked {
		typeof socket cgroupv2 level 2
	}
	counter smtp_rejects {
	}
	chain output {
		type filter hook output priority filter; policy accept;
	}
	chain input {
		type filter hook input priority filter; policy accept;
	}
}
flush chain inet celikpanel_egress output
flush chain inet celikpanel_egress input
table inet celikpanel_egress {
	chain output {
		meta l4proto tcp tcp dport { 25, 465, 587 } socket cgroupv2 level 2 @smtp_blocked counter name "smtp_rejects" reject with tcp reset
	}
	chain input {
		iifname != "lo" tcp flags & (fin | syn | rst | ack) == syn socket cgroupv2 level 2 @smtp_blocked drop
	}
}
`

// putEarlierEgressFile writes the earlier release's text as that release
// leaves it: CelikPanel's sealed file, recorded in the Agent's ledger.
func putEarlierEgressFile(t *testing.T, egress string) {
	t.Helper()
	f := sandboxNativeFile{Kind: "sandbox_egress", Path: egress, Body: egressFileAlpha155Closed}
	result, err := services.ApplyManagedSiteFile(f.managed(readSandboxLedger()[egress].RenderSHA256), nil, nil)
	if err != nil || !services.SiteFileApplied(result.Outcome) {
		t.Fatalf("the earlier release's file: %v %+v", err, result)
	}
	if err := setSandboxLedgerEntry(egress, f.Kind, result.RenderSHA256); err != nil {
		t.Fatal(err)
	}
}

// TestUpdatedServerGetsTheNewMailRuleWithoutARestart (2 December 2026): on a
// server the earlier release left with its own SMTP block file, the panel's
// start-up step (the side doors step calls refreshSandboxEgressIfPresent, as
// does the mail sending step) replaces the file with this release's text and
// loads it once into the running table - atomically, keeping the set's
// members - and restarts, stops or starts no site's unit: the only systemctl
// calls are daemon-reload and the guard timer's enable --now. A second run
// changes nothing and loads nothing. A file the server owner changed is kept,
// as before, and nothing is loaded for it.
func TestUpdatedServerGetsTheNewMailRuleWithoutARestart(t *testing.T) {
	useSandboxHost(t, true)
	var ctl []string
	old := appUnitSystemctl
	t.Cleanup(func() { appUnitSystemctl = old })
	appUnitSystemctl = func(args ...string) ([]byte, error) {
		ctl = append(ctl, strings.Join(args, " "))
		return nil, nil
	}
	reloads := 0
	sandboxReloadEgress = func() error { reloads++; return nil }
	ctx := context.Background()
	egress := filepath.Join(sandboxEgressDir, filepath.Base(sitesandbox.EgressFile))

	// Nothing of the block on this server: the start-up step writes nothing.
	refreshSandboxEgressIfPresent(ctx)
	if _, err := os.Stat(sandboxEgressDir); !os.IsNotExist(err) || reloads != 0 || len(ctl) != 0 {
		t.Fatalf("a server without the block got it at the start: %v, reloads %d, systemctl %v", err, reloads, ctl)
	}

	// A server where the earlier release wrote its block (its guard files are
	// the same text as this release's).
	if err := ensureSandboxEgress(sandboxCaps(ctx)); err != nil {
		t.Fatal(err)
	}
	putEarlierEgressFile(t, egress)
	ctl, reloads = nil, 0

	refreshSandboxEgressIfPresent(ctx)
	if got := readTaskFile(t, egress); !strings.HasSuffix(got, sitesandbox.EgressRulesetWith(false)) || strings.Contains(got, "dport { 25, 465, 587 }") {
		t.Fatalf("the earlier release's file was not replaced:\n%s", got)
	}
	if reloads != 1 {
		t.Fatalf("the new rule was loaded %d times, want once", reloads)
	}
	for _, call := range ctl {
		if !strings.HasSuffix(call, "daemon-reload") && !strings.HasSuffix(call, "enable --now "+sitesandbox.EgressGuardTimer) {
			t.Fatalf("the update ran systemctl %q (no site's unit may be restarted, stopped or started)", call)
		}
	}

	// Nothing changed since: nothing is written or loaded again.
	ctl, reloads = nil, 0
	refreshSandboxEgressIfPresent(ctx)
	if reloads != 0 {
		t.Fatalf("an unchanged rule was loaded again (%d)", reloads)
	}
	for _, call := range ctl {
		if strings.HasSuffix(call, "daemon-reload") {
			t.Fatalf("an unchanged block reloaded systemd: %v", ctl)
		}
	}

	// The server owner's own edit of the earlier file is kept, as before: no
	// write, no load, CelikPanel's text beside it, and the record says the
	// kept file decides.
	putEarlierEgressFile(t, egress)
	edited := readTaskFile(t, egress) + "# the owner's own line\n"
	writeTaskFile(t, egress, edited)
	siteSubmissionStateNow = func() (string, string) { return transport.MailSubmissionOurs, "" }
	ctl, reloads = nil, 0
	refreshSandboxEgressIfPresent(ctx)
	if readTaskFile(t, egress) != edited || reloads != 0 {
		t.Fatalf("the owner's file was replaced or loaded (reloads %d)", reloads)
	}
	if pending := readTaskFile(t, egress+".celikpanel-pending"); !strings.HasSuffix(pending, sitesandbox.EgressRulesetWith(true)) {
		t.Fatalf("CelikPanel's text is not beside the owner's file:\n%s", pending)
	}
	if recordedMailSubmission() != transport.MailSubmissionOwnerFile {
		t.Fatalf("recorded %q", recordedMailSubmission())
	}
}
