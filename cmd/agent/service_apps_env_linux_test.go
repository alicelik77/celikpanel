//go:build linux

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/serviceapps"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The alpha.118 security fix: systemd reads a unit's EnvironmentFile= as
// root and follows links, so the file must not be one the site's user can
// replace. These tests prove root's file is used, links are refused, an
// owner's edit is kept and nothing in the site's folder is read for it.

func prepareN8N(t *testing.T) *serviceAppHost {
	t.Helper()
	host := useServiceAppHost(t)
	var resp transport.ServiceAppStepResponse
	if err := (&Agent{}).ServiceAppPrepareV1(n8nPrepareRequest("op-env-0001"), &resp); err != nil || !resp.Done {
		t.Fatalf("prepare: %v %+v", err, resp)
	}
	host.installUnit = "succeeded"
	return host
}

func n8nSecrets(t *testing.T) transport.ServiceAppStepResponse {
	t.Helper()
	var resp transport.ServiceAppStepResponse
	_ = (&Agent{}).ServiceAppSecretsV1(&transport.ServiceAppSecretsRequest{Target: n8nPrepareRequest("x").Target, Port: 21010, AuxPort: 21011,
		OwnerSecret: "$2a$12$zyxwvutsrqponmlkjihgfeJ0123456789abcdefghijklmnopqrstu"}, &resp)
	return resp
}

func TestServiceAppEnvFileIsRootsOutsideTheSite(t *testing.T) {
	host := prepareN8N(t)
	path := filepath.Join(host.envDir, "celiksvc-5.env")
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0o600 {
		t.Fatalf("root's environment file: %v %v", info, err)
	}
	dir, err := os.Lstat(host.envDir)
	if err != nil || dir.Mode().Perm() != 0o700 {
		t.Fatalf("environment folder: %v %v", dir, err)
	}
	if serviceapps.UnitTextState(host.rootEnv(5)) != "ours" {
		t.Fatal("the environment file must carry CelikPanel's header")
	}
	// Nothing secret went to a process of the site's user.
	for _, stdin := range host.userStdin {
		if strings.Contains(stdin, "N8N_ENCRYPTION_KEY") || strings.Contains(stdin, "$2a$12$") {
			t.Fatalf("the environment reached the site's user: %q", stdin)
		}
	}
}

func TestServiceAppEnvWriteRefusesLinks(t *testing.T) {
	host := prepareN8N(t)
	path := filepath.Join(host.envDir, "celiksvc-5.env")
	secret := filepath.Join(t.TempDir(), "root-only.cnf")
	if err := os.WriteFile(secret, []byte("PANEL_SECRET=do-not-leak\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	// The file itself is a link: never read, never written through.
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(secret, path); err != nil {
		t.Fatal(err)
	}
	if resp := n8nSecrets(t); resp.Done {
		t.Fatalf("a write through a link must be refused: %+v", resp)
	}
	if raw, _ := os.ReadFile(secret); string(raw) != "PANEL_SECRET=do-not-leak\n" {
		t.Fatalf("the link's target was changed: %q", raw)
	}
	var logs transport.ServiceAppLogsResponse
	host.journal = "2026-11-04T10:00:00 n8n[1]: started\n"
	_ = (&Agent{}).ServiceAppLogsV1(&transport.ServiceAppLogsRequest{Target: n8nPrepareRequest("x").Target}, &logs)
	if strings.Contains(strings.Join(logs.Lines, "\n"), "do-not-leak") {
		t.Fatal("a link's target was read")
	}
	// The folder is a link: refused too.
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	moved := host.envDir + ".real"
	if err := os.Rename(host.envDir, moved); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(moved, host.envDir); err != nil {
		t.Fatal(err)
	}
	if resp := n8nSecrets(t); resp.Done {
		t.Fatalf("a linked environment folder must be refused: %+v", resp)
	}
	if entries, _ := os.ReadDir(moved); len(entries) != 0 {
		t.Fatalf("something was written through the linked folder: %v", entries)
	}
}

func TestServiceAppEnvOwnerEditIsKept(t *testing.T) {
	host := prepareN8N(t)
	path := filepath.Join(host.envDir, "celiksvc-5.env")
	edited := host.rootEnv(5) + "OWNER_SETTING=\"mine\"\n"
	if err := os.WriteFile(path, []byte(edited), 0o600); err != nil {
		t.Fatal(err)
	}
	resp := n8nSecrets(t)
	if resp.Done || resp.Reason != "env_edited" || resp.Class != transport.ServiceAppPrerequisite || !strings.Contains(resp.Error, ".service.d") {
		t.Fatalf("owner's edit: %+v", resp)
	}
	if host.rootEnv(5) != edited {
		t.Fatal("the owner's edit was overwritten")
	}
	// Removal keeps a copy of the edited file and deletes the file.
	var removed transport.ServiceAppRemoveResponse
	_ = (&Agent{}).ServiceAppRemoveV1(&transport.ServiceAppRemoveRequest{Target: n8nPrepareRequest("x").Target}, &removed)
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("the environment file must be removed: %v", err)
	}
	if removed.KeptEnvCopy == "" {
		t.Fatalf("no copy of the edited file: %+v", removed)
	}
	if raw, err := os.ReadFile(removed.KeptEnvCopy); err != nil || string(raw) != edited {
		t.Fatalf("copy: %q %v", raw, err)
	}
}

func TestServiceAppRemoveDeletesTheEnvFile(t *testing.T) {
	host := prepareN8N(t)
	var removed transport.ServiceAppRemoveResponse
	_ = (&Agent{}).ServiceAppRemoveV1(&transport.ServiceAppRemoveRequest{Target: n8nPrepareRequest("x").Target}, &removed)
	if host.rootEnv(5) != "" || removed.KeptEnvCopy != "" {
		t.Fatalf("remove: %+v", removed)
	}
}

// Review A-S4: a config/app.env the site's account made in its own folder is
// never read, moved or taken as the application's settings: no step runs a
// command over it, and without root's file the application has no values yet.
func TestServiceAppNeverReadsAnEnvFileInTheSitesFolder(t *testing.T) {
	host := prepareN8N(t)
	_ = n8nSecrets(t)
	var logs transport.ServiceAppLogsResponse
	_ = (&Agent{}).ServiceAppLogsV1(&transport.ServiceAppLogsRequest{Target: n8nPrepareRequest("x").Target}, &logs)
	var activate transport.ServiceAppStepResponse
	_ = (&Agent{}).ServiceAppActivateV1(&transport.ServiceAppActivateRequest{Target: n8nPrepareRequest("x").Target,
		Version: "2.46.4", Port: 21010, AuxPort: 21011}, &activate)
	for _, script := range host.userScripts {
		if strings.Contains(script, "app.env") {
			t.Fatalf("a command as the site's user touched config/app.env: %q", script)
		}
	}
	if err := os.Remove(filepath.Join(host.envDir, "celiksvc-5.env")); err != nil {
		t.Fatal(err)
	}
	unlock := lockServiceApp(5)
	sc, ok := resolveServiceApp(n8nPrepareRequest("x").Target, &transport.ServiceAppStepResponse{})
	unlock()
	if !ok {
		t.Fatal("the install could not be resolved")
	}
	values, err := readServiceAppEnv(sc)
	if err != nil || len(values) != 0 {
		t.Fatalf("without root's file the application has no values yet: %v %v", values, err)
	}
	for _, script := range host.userScripts {
		if strings.Contains(script, "app.env") {
			t.Fatalf("reading the settings touched config/app.env: %q", script)
		}
	}
}
