//go:build linux

package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// The quota_status_toolarge line reaches a server that already has the
// earlier drop-in the same way every change to this file does: the Panel's
// quota check (at its start and hourly) finds CelikPanel's own unchanged text,
// writes the new one through Dovecot's validation and reloads; a file the
// server owner changed is kept and named.

// earlierDovecotQuotaDigests are the first-line digests of the drop-in that
// v0.1.0-beta.2 writes (main 6fae98359), before quota_status_toolarge.
var earlierDovecotQuotaDigests = map[bool]string{
	false: "e8b8bfbac0276514de0fccc6c13d463c9563b72d7cb9978489234a986195d444",
	true:  "53c2648b5cc9acbc6004225a3e7358261373ce3e9b1c080acb0b832534fdd2bf",
}

// earlierDovecotQuotaConf is this release's text without the toolarge line,
// sealed the way CelikPanel seals it. It is built before the test host moves
// the warning script's path, which the text names.
func earlierDovecotQuotaConf(t *testing.T, is24 bool) string {
	t.Helper()
	line := `quota_status_toolarge = "` + mailQuotaFullReply + `"` + "\n"
	if !is24 {
		line = "  " + line
	}
	body := dovecotQuotaBody(is24)
	if strings.Count(body, line) != 1 {
		t.Fatalf("2.4=%v: the toolarge line is not in the body once", is24)
	}
	body = strings.Replace(body, line, "", 1)
	sum := sha256.Sum256([]byte(body))
	digest := hex.EncodeToString(sum[:])
	if digest != earlierDovecotQuotaDigests[is24] {
		t.Fatalf("2.4=%v: the earlier text is not the one beta.2 writes (digest %s)", is24, digest)
	}
	return dovecotQuotaHeaderStart + digest + "\n" + body
}

type quotaReconcileHost struct {
	dropIn  string
	applied int
	reloads int
}

func newQuotaReconcileHost(t *testing.T, is24 bool) *quotaReconcileHost {
	t.Helper()
	dir := t.TempDir()
	host := &quotaReconcileHost{dropIn: filepath.Join(dir, "90-celikpanel-quota.conf")}
	virtual := filepath.Join(dir, "99-celikpanel.conf")
	if err := os.WriteFile(virtual, []byte(buildDovecotVirtualConf(is24)), 0o644); err != nil {
		t.Fatal(err)
	}
	prev := struct {
		dropIn, virtual, users, script, service, timer, state string
		installed                                             func() bool
		dialect                                               func() (bool, error)
		apply                                                 func(string, string) error
		reload                                                func(context.Context) (string, error)
		systemctl                                             func(context.Context, ...string) ([]byte, error)
		postconf                                              func(...string) ([]byte, error)
		postfixReload                                         func() (string, error)
	}{dovecotQuotaDropInPath, dovecotVirtualDropInPath, dovecotUsersPath, quotaWarningScriptPath, quotaWarningServicePath,
		quotaWarningTimerPath, quotaWarningStateDir, dovecotInstalledForRepair, mailQuotaDialect, mailQuotaApplyDovecot,
		mailQuotaReloadDovecot, quotaWarningSystemctl, mailPolicyPostconf, mailPolicyReload}
	t.Cleanup(func() {
		dovecotQuotaDropInPath, dovecotVirtualDropInPath, dovecotUsersPath = prev.dropIn, prev.virtual, prev.users
		quotaWarningScriptPath, quotaWarningServicePath, quotaWarningTimerPath, quotaWarningStateDir = prev.script, prev.service, prev.timer, prev.state
		dovecotInstalledForRepair, mailQuotaDialect, mailQuotaApplyDovecot = prev.installed, prev.dialect, prev.apply
		mailQuotaReloadDovecot, quotaWarningSystemctl, mailPolicyPostconf, mailPolicyReload = prev.reload, prev.systemctl, prev.postconf, prev.postfixReload
	})
	dovecotQuotaDropInPath, dovecotVirtualDropInPath = host.dropIn, virtual
	dovecotUsersPath = filepath.Join(dir, "users")
	quotaWarningScriptPath = filepath.Join(dir, "quota-warning")
	quotaWarningServicePath = filepath.Join(dir, "quota-warning.service")
	quotaWarningTimerPath = filepath.Join(dir, "quota-warning.timer")
	quotaWarningStateDir = filepath.Join(dir, "state")
	dovecotInstalledForRepair = func() bool { return true }
	mailQuotaDialect = func() (bool, error) { return is24, nil }
	mailQuotaApplyDovecot = func(path, content string) error {
		host.applied++
		return secureWriteConfig(path, []byte(content), 0o644)
	}
	mailQuotaReloadDovecot = func(context.Context) (string, error) { host.reloads++; return mailServiceReloaded, nil }
	quotaWarningSystemctl = func(context.Context, ...string) ([]byte, error) { return []byte("enabled\n"), nil }
	mailPolicyPostconf = func(args ...string) ([]byte, error) {
		if len(args) > 0 && args[0] == "-h" {
			return []byte(mailQuotaPolicyElement() + "\n"), nil
		}
		t.Fatalf("postconf %v: the Postfix element is already in place", args)
		return nil, nil
	}
	mailPolicyReload = func() (string, error) { return mailServiceReloaded, nil }
	// The warning's own files are this release's, so only the drop-in moves.
	if changed, _ := reconcileQuotaWarning(context.Background(), is24); !changed {
		t.Log("warning files were already in place")
	}
	return host
}

func (h *quotaReconcileHost) run(t *testing.T) transport.MailQuotaReconcileResponse {
	t.Helper()
	h.applied, h.reloads = 0, 0
	var resp transport.MailQuotaReconcileResponse
	reconcileMailQuota(context.Background(), &resp)
	return resp
}

func (h *quotaReconcileHost) read(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(h.dropIn)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func quotaDialectName(is24 bool) string {
	if is24 {
		return "dovecot-2.4"
	}
	return "dovecot-2.3"
}

func TestQuotaReconcileReplacesTheEarlierDropInWithTheToolargeLine(t *testing.T) {
	for _, is24 := range []bool{false, true} {
		t.Run(quotaDialectName(is24), func(t *testing.T) {
			earlier := earlierDovecotQuotaConf(t, is24)
			host := newQuotaReconcileHost(t, is24)
			if !dovecotQuotaManagedIntact([]byte(earlier)) {
				t.Fatal("the earlier text is not recognised as CelikPanel's")
			}
			if err := os.WriteFile(host.dropIn, []byte(earlier), 0o644); err != nil {
				t.Fatal(err)
			}
			resp := host.run(t)
			if resp.State != transport.MailQuotaEnforced || !resp.Changed || resp.Error != "" {
				t.Fatalf("%+v", resp)
			}
			if got := host.read(t); got != buildDovecotQuotaConf(is24) {
				t.Fatalf("the drop-in is not this release's text:\n%s", got)
			}
			if host.applied != 1 || host.reloads != 1 {
				t.Fatalf("validated writes %d, reloads %d; want 1 and 1", host.applied, host.reloads)
			}
			// A second check changes nothing.
			resp = host.run(t)
			if resp.State != transport.MailQuotaEnforced || resp.Changed || host.applied != 0 || host.reloads != 0 {
				t.Fatalf("second check %+v, writes %d, reloads %d", resp, host.applied, host.reloads)
			}
		})
	}
}

func TestQuotaReconcileKeepsAnOwnerEditedEarlierDropIn(t *testing.T) {
	for _, is24 := range []bool{false, true} {
		t.Run(quotaDialectName(is24), func(t *testing.T) {
			edited := strings.Replace(earlierDovecotQuotaConf(t, is24), mailQuotaFullReply, "552 5.2.2 Mailbox full, call us", 1)
			host := newQuotaReconcileHost(t, is24)
			if err := os.WriteFile(host.dropIn, []byte(edited), 0o644); err != nil {
				t.Fatal(err)
			}
			resp := host.run(t)
			if resp.State != transport.MailQuotaKept || !strings.Contains(resp.Detail, "changed outside CelikPanel") {
				t.Fatalf("%+v", resp)
			}
			if got := host.read(t); got != edited {
				t.Fatalf("the owner's file was changed:\n%s", got)
			}
			if host.applied != 0 || host.reloads != 0 {
				t.Fatalf("writes %d, reloads %d; want none", host.applied, host.reloads)
			}
		})
	}
}
