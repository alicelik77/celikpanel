package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/alicelik/celikpanel/internal/sandboxbind"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The site sandbox's helper (alpha.119, docs/SITE-SANDBOX.md §1a). Every
// sandboxed unit requires its bind unit celikpanel-sandbox@<unit>, which
// runs the helper to bind the app folder by descriptor onto a root-owned
// mount point; the unit's own ExecStartPre=+ runs it to load the SMTP block
// (sitesandbox/helper.go, internal/sandboxbind).
//
// The helper is this binary started under the name "sandbox-helper". The
// Agent copies itself to /usr/lib/celikpanel-sandbox/sandbox-helper beside
// the egress table, so that the units keep starting when CelikPanel is
// removed (D-022). The copy follows the D-031 rule for a binary: an absent
// file is written, the Agent's own earlier copy is replaced, and a file the
// owner put there instead is kept and used as it is.
//
// Sandbox yardımcısı bu programın "sandbox-helper" adıyla başlatılmış
// hâlidir; Agent kendini egress tablosunun yanına kopyalar, böylece birimler
// CelikPanel kaldırılsa da başlar.

// sandboxHelperMode reports whether this process was started as the helper
// (under either of its names: the programs' copy or the tasks' copy).
func sandboxHelperMode() bool {
	if len(os.Args) == 0 {
		return false
	}
	name := filepath.Base(os.Args[0])
	return name == sitesandbox.HelperName || name == sitesandbox.TaskHelperName || name == sitesandbox.SiteHelperName
}

// sandboxHelperCopies are the helper's copies and their ledger kinds (S4 R2b
// second fix round). Sites' scheduled tasks call the second one: a release
// before R2b replaces the first with its own copy, which refuses the task
// units' names, and never touches the second, so going back to such a
// release does not stop the tasks (docs/SITE-SANDBOX.md section 9.4). A
// site's own PHP service and its tool steps call the third (R3a fix round,
// L-B2), for the same reason: alpha.155 replaces the first two with its own
// copy, which refuses celikphp-* and celiktool-*, and never touches the
// third. All are installed, checked and repaired by the same code; none is
// removed (units name them, and they keep working without CelikPanel).
var sandboxHelperCopies = []struct{ name, kind string }{
	{sitesandbox.HelperName, "sandbox_helper"},
	{sitesandbox.TaskHelperName, "sandbox_task_helper"},
	{sitesandbox.SiteHelperName, "sandbox_site_helper"},
}

// sandboxBindTemplates are the bind templates and their ledger kinds: every
// sandboxed unit's, and the one a site's own PHP service and its tool steps
// use, which calls the third copy (R3a fix round, L-B2).
var sandboxBindTemplates = []struct{ name, kind, body string }{
	{sitesandbox.BindTemplate, "sandbox_bind_template", sitesandbox.BindTemplateText()},
	{sitesandbox.SiteBindTemplate, "sandbox_site_bind_template", sitesandbox.SiteBindTemplateText()},
}

// sandboxHelperSource is the running binary (the open inode, even after an
// update replaced the file); tests swap it.
var sandboxHelperSource = "/proc/self/exe"

var (
	sandboxHelperMu      sync.Mutex
	sandboxHelperSelfSum string
)

// ensureSandboxHelper puts the helper and the bind unit's template in place.
// It runs only inside a mutation (writing or starting a sandboxed unit),
// never from a read.
func ensureSandboxHelper() error {
	sandboxHelperMu.Lock()
	defer sandboxHelperMu.Unlock()
	if err := ensureSandboxHelperBinary(); err != nil {
		return err
	}
	return ensureSandboxBindTemplate()
}

// refreshSandboxHelpersAtStartup brings the helper's copies that are on the
// server up to date with this Agent, once at its start (R3a third fix round,
// M3). Before it, a copy was refreshed only inside a sandbox change, so after
// an update of the panel every start of a sandboxed unit (a site's own PHP
// service's socket step among them) ran the previous build's helper until
// the first such change. It runs where this release's other helper copy is
// put in place at the start (the DNS check tool), before the RPC service, and
// never from a read. Each copy follows ensureSandboxHelperCopy's D-031 rule:
// an equal copy is not rewritten, CelikPanel's own earlier copy is replaced,
// a file the owner put there is kept. A copy that is not there is left to the
// next sandbox change (a server without sandboxed units gets nothing new).
// A failure is logged and never stops the Agent's start.
func refreshSandboxHelpersAtStartup() {
	sandboxHelperMu.Lock()
	defer sandboxHelperMu.Unlock()
	for _, c := range sandboxHelperCopies {
		dst := filepath.Join(sandboxEgressDir, c.name)
		if _, err := os.Lstat(dst); err != nil {
			continue
		}
		if sandboxHelperSelfSum == "" {
			sum, err := fileSHA256(sandboxHelperSource)
			if err != nil {
				log.Printf("site sandbox: the helper's copies were not refreshed at the start: read the Agent's own program: %v", err)
				return
			}
			sandboxHelperSelfSum = sum
		}
		if err := ensureSandboxHelperCopy(dst, c.kind); err != nil {
			log.Printf("site sandbox: %s was not refreshed at the start: %v; the next sandbox change tries again", dst, err)
		}
	}
}

// sandboxDaemonReload makes systemd read a changed template; tests swap it.
var sandboxDaemonReload = hostDaemonReload

func hostDaemonReload() error {
	if out, err := appUnitSystemctl(systemctlArgs("daemon-reload")...); err != nil {
		return fmt.Errorf("systemctl daemon-reload: %v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// ensureSandboxBindTemplate writes celikpanel-sandbox@.service under the
// D-031 rule (an owner's change is kept, CelikPanel's text goes beside it)
// and reloads systemd when it changed.
func ensureSandboxBindTemplate() error {
	dir, err := sandboxUnitDir()
	if err != nil {
		return err
	}
	for _, t := range sandboxBindTemplates {
		if err := ensureSandboxBindTemplateFile(sandboxNativeFile{Kind: t.kind, Path: filepath.Join(dir, t.name), Body: t.body}); err != nil {
			return err
		}
	}
	return nil
}

// ensureSandboxBindTemplateFile writes one bind template (D-031).
func ensureSandboxBindTemplateFile(file sandboxNativeFile) error {
	ledger := readSandboxLedger()
	result, err := services.ApplyManagedSiteFile(file.managed(ledger[file.Path].RenderSHA256), nil, nil)
	if err != nil {
		return fmt.Errorf("%s: %v", file.Path, err)
	}
	switch result.Outcome {
	case transport.SiteFileOutcomeWritten, transport.SiteFileOutcomeRecreated, transport.SiteFileOutcomeTaken:
		if err := setSandboxLedgerEntry(file.Path, file.Kind, result.RenderSHA256); err != nil {
			log.Printf("site sandbox: record the bind unit: %v", err)
		}
		if err := sandboxDaemonReload(); err != nil {
			return err
		}
	case transport.SiteFileOutcomeUnchanged:
		if ledger[file.Path].RenderSHA256 != result.RenderSHA256 {
			if err := setSandboxLedgerEntry(file.Path, file.Kind, result.RenderSHA256); err != nil {
				log.Printf("site sandbox: record the bind unit: %v", err)
			}
		}
	case transport.SiteFileOutcomeKept:
		log.Printf("site sandbox: %s was changed on this server and is kept (%s); CelikPanel's text is in %s", file.Path, result.State, result.PendingPath)
	default:
		return fmt.Errorf("%s could not be written (%s %s): %s", file.Path, result.Outcome, result.Reason, result.Detail)
	}
	return nil
}

// ensureSandboxHelperBinary copies the running Agent to the helper's places.
func ensureSandboxHelperBinary() error {
	if sandboxHelperSelfSum == "" {
		sum, err := fileSHA256(sandboxHelperSource)
		if err != nil {
			return fmt.Errorf("read the Agent's own program: %v", err)
		}
		sandboxHelperSelfSum = sum
	}
	if err := os.MkdirAll(sandboxEgressDir, 0o755); err != nil {
		return fmt.Errorf("the sandbox folder %s: %v", sandboxEgressDir, err)
	}
	for _, c := range sandboxHelperCopies {
		if err := ensureSandboxHelperCopy(filepath.Join(sandboxEgressDir, c.name), c.kind); err != nil {
			return err
		}
	}
	return nil
}

// ensureSandboxHelperCopy puts one copy of the helper in place under the
// D-031 rule for a binary.
func ensureSandboxHelperCopy(dst, kind string) error {
	ledger := readSandboxLedger()
	fi, err := os.Lstat(dst)
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return fmt.Errorf("%s: %v", dst, err)
	case !fi.Mode().IsRegular():
		return fmt.Errorf("%s is not a regular file; remove it, then try again", dst)
	default:
		current, err := fileSHA256(dst)
		if err != nil {
			return fmt.Errorf("%s: %v", dst, err)
		}
		if current == sandboxHelperSelfSum {
			if fi.Mode().Perm() != 0o755 {
				if err := os.Chmod(dst, 0o755); err != nil {
					return err
				}
			}
			if ledger[dst].RenderSHA256 != current {
				if err := setSandboxLedgerEntry(dst, kind, current); err != nil {
					log.Printf("site sandbox: record the helper: %v", err)
				}
			}
			return nil
		}
		if recorded := ledger[dst].RenderSHA256; recorded == "" || recorded != current {
			// Not the Agent's earlier copy: the owner's, kept and used.
			log.Printf("site sandbox: %s is not CelikPanel's copy and is kept as it is; the units run it before every start", dst)
			return nil
		}
	}
	if err := copySandboxHelper(dst); err != nil {
		return fmt.Errorf("install %s: %v", dst, err)
	}
	if err := setSandboxLedgerEntry(dst, kind, sandboxHelperSelfSum); err != nil {
		log.Printf("site sandbox: record the helper: %v", err)
	}
	return nil
}

// copySandboxHelper writes the running binary to dst atomically and checks
// that what was written is the binary.
func copySandboxHelper(dst string) error {
	src, err := os.Open(sandboxHelperSource)
	if err != nil {
		return err
	}
	defer src.Close()
	tmp := dst + ".partial"
	_ = os.Remove(tmp)
	out, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o755)
	if err != nil {
		return err
	}
	h := sha256.New()
	_, err = io.Copy(io.MultiWriter(out, h), src)
	if err == nil {
		err = out.Sync()
	}
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	if err == nil && hex.EncodeToString(h.Sum(nil)) != sandboxHelperSelfSum {
		err = errors.New("the copy differs from the running program")
	}
	if err == nil {
		err = os.Chmod(tmp, 0o755)
	}
	if err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dst)
}

// sandboxFolderRefusal checks an app folder as the helper will before the
// next start: "" when it may start, a code and the reason otherwise
// (sandboxbind.CodeNotReal, CodeNotOwned, CodeUnreadable).
var sandboxFolderRefusal = hostSandboxFolderRefusal

func hostSandboxFolderRefusal(appDir string, uid int) (string, string) {
	if uid < 0 {
		return sandboxbind.CodeNotOwned, "the site's account is unknown"
	}
	err := sandboxbind.CheckAppFolder(appDir, uint32(uid))
	if err == nil {
		return "", ""
	}
	if r, ok := sandboxbind.AsRefusal(err); ok {
		return r.Code, sandboxFolderAdvice(r)
	}
	return sandboxbind.CodeUnreadable, err.Error()
}

func sandboxFolderAdvice(r *sandboxbind.Refusal) string {
	switch r.Code {
	case sandboxbind.CodeNotReal:
		return r.Error() + ". The app folder must be a real folder of this site, with no link on its way; put the real folder back, then try again"
	case sandboxbind.CodeNotOwned:
		return r.Error() + ". The administrator gives the folder back to the site's account (or removes the others' write permission), then try again"
	}
	return r.Error()
}
