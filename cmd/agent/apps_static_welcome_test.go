//go:build linux

package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// A site created for static files has CelikPanel's static welcome page,
// index.html; changed to PHP it keeps that page (13 Dec 2026, the owner's
// failed WordPress install). The installer accepts it byte for byte as the
// only entry, a bounded regular file reached without following a link, and
// refuses everything else as today.
// Statik olarak açılan sitenin index.html karşılama sayfası bayt bayt kabul
// edilir; geri kalan her şey bugünkü gibi reddedilir.

const staticWelcomeDomain = "shop.example"

func staticWelcomeRoot(t *testing.T) string {
	t.Helper()
	documentRoot := filepath.Join(t.TempDir(), "site", "public_html")
	if err := os.MkdirAll(documentRoot, 0o750); err != nil {
		t.Fatal(err)
	}
	return documentRoot
}

func writeStaticWelcome(t *testing.T, documentRoot string, content []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(documentRoot, "index.html"), content, 0o640); err != nil {
		t.Fatal(err)
	}
}

func requireContentRefusal(t *testing.T, documentRoot, what string) {
	t.Helper()
	_, err := inspectInstallableDocumentRoot(documentRoot, staticWelcomeDomain)
	if err == nil {
		t.Fatalf("%s was accepted", what)
	}
	if kind := documentRootFailureKind(err); kind != transport.AppFailContent {
		t.Fatalf("%s: refusal kind %q, want %q (err %v)", what, kind, transport.AppFailContent, err)
	}
}

func TestInspectInstallableDocumentRootAcceptsEveryStaticWelcomePage(t *testing.T) {
	name, page := celikPanelSitePlaceholder(staticWelcomeDomain, "static")
	versions := append([][]byte{page}, earlierSitePlaceholders(staticWelcomeDomain, "static")...)
	if name != "index.html" || len(versions) != 3 {
		t.Fatalf("static welcome pages = %q, %d versions", name, len(versions))
	}
	for index, content := range versions {
		documentRoot := staticWelcomeRoot(t)
		writeStaticWelcome(t, documentRoot, content)
		snapshot, err := inspectInstallableDocumentRoot(documentRoot, staticWelcomeDomain)
		if err != nil {
			t.Fatalf("static welcome page version %d was refused: %v", index, err)
		}
		if snapshot.placeholderName != "index.html" || snapshot.placeholderInfo == nil {
			t.Fatalf("version %d snapshot = %+v", index, snapshot)
		}
	}
}

func TestInspectInstallableDocumentRootRefusesStaticWelcomePageChangedByOneByte(t *testing.T) {
	_, page := celikPanelSitePlaceholder(staticWelcomeDomain, "static")
	changed := append([]byte(nil), page...)
	changed[len(changed)/2] ^= 0x01
	documentRoot := staticWelcomeRoot(t)
	writeStaticWelcome(t, documentRoot, changed)
	requireContentRefusal(t, documentRoot, "a static welcome page changed by one byte")

	documentRoot = staticWelcomeRoot(t)
	writeStaticWelcome(t, documentRoot, append(append([]byte(nil), page...), '\n'))
	requireContentRefusal(t, documentRoot, "a static welcome page one byte longer")

	// Another domain's page is not this site's own.
	documentRoot = staticWelcomeRoot(t)
	_, other := celikPanelSitePlaceholder("other.example", "static")
	writeStaticWelcome(t, documentRoot, other)
	requireContentRefusal(t, documentRoot, "another domain's welcome page")
}

func TestInspectInstallableDocumentRootRefusesStaticWelcomePageWithAnotherFile(t *testing.T) {
	_, page := celikPanelSitePlaceholder(staticWelcomeDomain, "static")
	documentRoot := staticWelcomeRoot(t)
	writeStaticWelcome(t, documentRoot, page)
	if err := os.WriteFile(filepath.Join(documentRoot, "about.html"), []byte("mine"), 0o640); err != nil {
		t.Fatal(err)
	}
	requireContentRefusal(t, documentRoot, "the static welcome page beside the site's own file")

	documentRoot = staticWelcomeRoot(t)
	writeStaticWelcome(t, documentRoot, page)
	if err := os.Mkdir(filepath.Join(documentRoot, "images"), 0o750); err != nil {
		t.Fatal(err)
	}
	requireContentRefusal(t, documentRoot, "the static welcome page beside a folder")
}

func TestInspectInstallableDocumentRootRefusesBothWelcomePages(t *testing.T) {
	_, static := celikPanelSitePlaceholder(staticWelcomeDomain, "static")
	phpName, php := celikPanelSitePlaceholder(staticWelcomeDomain, "php")
	documentRoot := staticWelcomeRoot(t)
	writeStaticWelcome(t, documentRoot, static)
	if err := os.WriteFile(filepath.Join(documentRoot, phpName), php, 0o640); err != nil {
		t.Fatal(err)
	}
	requireContentRefusal(t, documentRoot, "both welcome pages together")
}

func TestInspectInstallableDocumentRootRefusesStaticWelcomeLink(t *testing.T) {
	_, page := celikPanelSitePlaceholder(staticWelcomeDomain, "static")
	documentRoot := staticWelcomeRoot(t)
	target := filepath.Join(filepath.Dir(documentRoot), "welcome.html")
	if err := os.WriteFile(target, page, 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(documentRoot, "index.html")); err != nil {
		t.Fatal(err)
	}
	requireContentRefusal(t, documentRoot, "a link named index.html to the exact page")

	// A folder named like the page is not the page either.
	documentRoot = staticWelcomeRoot(t)
	if err := os.Mkdir(filepath.Join(documentRoot, "index.html"), 0o750); err != nil {
		t.Fatal(err)
	}
	requireContentRefusal(t, documentRoot, "a folder named index.html")
}

func TestInspectInstallableDocumentRootNamesAnUnreadableFolder(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "site", "public_html")
	_, err := inspectInstallableDocumentRoot(missing, staticWelcomeDomain)
	if kind := documentRootFailureKind(err); err == nil || kind != transport.AppFailUnavailable {
		t.Fatalf("a missing public folder: kind %q err %v, want %q", kind, err, transport.AppFailUnavailable)
	}
	site := catalogSite{docRoot: missing, domain: staticWelcomeDomain}
	if state := catalogDocRootState(site); state != transport.AppDocRootUnavailable {
		t.Fatalf("readiness of a missing folder = %q, want %q", state, transport.AppDocRootUnavailable)
	}
	// The readiness the Panel shows is the installer's own answer.
	documentRoot := staticWelcomeRoot(t)
	_, page := celikPanelSitePlaceholder(staticWelcomeDomain, "static")
	writeStaticWelcome(t, documentRoot, page)
	if state := catalogDocRootState(catalogSite{docRoot: documentRoot, domain: staticWelcomeDomain}); state != transport.AppDocRootPlaceholder {
		t.Fatalf("readiness of the static welcome page = %q, want %q", state, transport.AppDocRootPlaceholder)
	}
	if err := os.WriteFile(filepath.Join(documentRoot, "index.php"), []byte("<?php echo 1;"), 0o640); err != nil {
		t.Fatal(err)
	}
	if state := catalogDocRootState(catalogSite{docRoot: documentRoot, domain: staticWelcomeDomain}); state != transport.AppDocRootContent {
		t.Fatalf("readiness beside the site's own file = %q, want %q", state, transport.AppDocRootContent)
	}
}

// The page recognised is the page that leaves with the previous root: the
// published tree has no index.html, and the previous root, holding nothing
// but that exact page, is removed (alpha.169 fix round, A2: nothing stays
// beside the sites).
func TestPublishWordPressStageOverStaticWelcomePage(t *testing.T) {
	useCurrentUserWordPressPathExchange(t)
	sitesDir := t.TempDir()
	documentRoot := filepath.Join(sitesDir, "site", "public_html")
	if err := os.MkdirAll(documentRoot, 0o750); err != nil {
		t.Fatal(err)
	}
	_, page := celikPanelSitePlaceholder(staticWelcomeDomain, "static")
	writeStaticWelcome(t, documentRoot, page)
	stageDir, err := os.MkdirTemp(sitesDir, ".wordpress-stage-")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stageDir, "wp-settings.php"), []byte("new"), 0o640); err != nil {
		t.Fatal(err)
	}
	snapshot, err := inspectInstallableDocumentRoot(documentRoot, staticWelcomeDomain)
	if err != nil {
		t.Fatal(err)
	}
	warning, preserve, safe, err := publishWordPressStage(stageDir, documentRoot, sitesDir, staticWelcomeDomain, snapshot, nil)
	if err != nil || warning != "" || preserve || safe {
		t.Fatalf("publish result warning=%q preserve=%v safe=%v err=%v", warning, preserve, safe, err)
	}
	if _, statErr := os.Lstat(filepath.Join(documentRoot, "index.html")); !os.IsNotExist(statErr) {
		t.Fatalf("the welcome page is still in the published root: %v", statErr)
	}
	if _, statErr := os.Stat(filepath.Join(documentRoot, "wp-settings.php")); statErr != nil {
		t.Fatalf("the staged tree was not published: %v", statErr)
	}
	if _, statErr := os.Lstat(stageDir); !os.IsNotExist(statErr) {
		t.Fatalf("the previous root with only the welcome page stayed beside the sites: %v", statErr)
	}
}

// The welcome page replaced by an identical copy between the check and the
// exchange is no longer the page recognised: the exchange is undone and the
// site's folder is back as it was.
func TestPublishWordPressStageRefusesAReplacedWelcomePage(t *testing.T) {
	useCurrentUserWordPressPathExchange(t)
	sitesDir := t.TempDir()
	documentRoot := filepath.Join(sitesDir, "site", "public_html")
	if err := os.MkdirAll(documentRoot, 0o750); err != nil {
		t.Fatal(err)
	}
	_, page := celikPanelSitePlaceholder(staticWelcomeDomain, "static")
	writeStaticWelcome(t, documentRoot, page)
	stageDir, err := os.MkdirTemp(sitesDir, ".wordpress-stage-")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stageDir, "wp-settings.php"), []byte("new"), 0o640); err != nil {
		t.Fatal(err)
	}
	snapshot, err := inspectInstallableDocumentRoot(documentRoot, staticWelcomeDomain)
	if err != nil {
		t.Fatal(err)
	}
	replacement := filepath.Join(documentRoot, ".replacement")
	if err := os.WriteFile(replacement, page, 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(replacement, filepath.Join(documentRoot, "index.html")); err != nil {
		t.Fatal(err)
	}
	_, _, safe, err := publishWordPressStage(stageDir, documentRoot, sitesDir, staticWelcomeDomain, snapshot, nil)
	if err == nil || !safe {
		t.Fatalf("replaced page result err=%v safe=%v, want a safely restored refusal", err, safe)
	}
	content, readErr := os.ReadFile(filepath.Join(documentRoot, "index.html"))
	if readErr != nil || string(content) != string(page) {
		t.Fatalf("the site's folder was not restored: err=%v", readErr)
	}
	if _, statErr := os.Stat(filepath.Join(documentRoot, "wp-settings.php")); !os.IsNotExist(statErr) {
		t.Fatalf("the staged tree stayed published: %v", statErr)
	}
}
