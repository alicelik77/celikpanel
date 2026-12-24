package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/languages"
)

// The alpha.112-and-earlier page is on installed sites; its bytes are pinned
// by the digests of the original function (computed from main at alpha.112).
// Eski sayfa kurulu sitelerde duruyor; baytları özgün işlevin özetiyle sabit.
func TestSitePlaceholderV1BytesNeverChange(t *testing.T) {
	for projectType, want := range map[string]string{
		"static": "a732fc90c2321c89ee9c928a8e50c9c3e1cf4f81a99208d13e2335486440b7e8",
		"php":    "53636d7bb43c0c3b4a29771cdcd979d6f674ede3db8e0d68cd25b91d7b4e3f6c",
	} {
		sum := sha256.Sum256(sitePlaceholderV1("wordpress.example", projectType))
		if got := hex.EncodeToString(sum[:]); got != want {
			t.Fatalf("%s v1 placeholder digest = %s, want %s", projectType, got, want)
		}
	}
}

// The page of alpha.113 to beta.8 is on installed sites as well.
func TestSitePlaceholderV2BytesNeverChange(t *testing.T) {
	for projectType, want := range map[string]string{
		"static": "4294ae6e8e7618514831e2efafe1b3d05fe939027b263738e06bd0a4bbb81890",
		"php":    "d0f0752a030549c523514798237114915a8a0cf564c54ce6e7372b355c8947a4",
	} {
		sum := sha256.Sum256(sitePlaceholderV2("wordpress.example", projectType))
		if got := hex.EncodeToString(sum[:]); got != want {
			t.Fatalf("%s v2 placeholder digest = %s, want %s", projectType, got, want)
		}
	}
}

func TestSitePlaceholderSaysItInEveryLanguage(t *testing.T) {
	name, page := celikPanelSitePlaceholder("shop.example.com", "static")
	text := string(page)
	for _, language := range languages.All {
		if language.Ready != strings.Contains(text, "<div "+languages.HTML(language.Code)) {
			t.Fatalf("%s: ready %v, but not so in the page", language.Code, language.Ready)
		}
	}
	// Without the script the page is in English.
	if !strings.Contains(text, `<div lang="en">`) || !strings.Contains(text, `<div lang="tr" hidden>`) || strings.Count(text, "<script>") != 1 {
		t.Fatalf("the page does not start in English:\n%s", text)
	}
	for _, words := range []string{
		"This address works. The site has not been published yet.", "Bu adres çalışıyor. Site henüz yayımlanmadı.",
		"This page is the file <code>index.html</code>. When your own site is ready, delete it or overwrite it.",
		"Bu sayfa <code>index.html</code> dosyasıdır. Kendi siteniz hazır olunca bu dosyayı silin ya da üzerine yazın.",
		"from this site&#39;s <b>Files</b> section in the panel.", "Panelde bu sitenin <b>Dosyalar</b> bölümünden sitenizin dosyalarını yükleyin.",
	} {
		if !strings.Contains(text, words) {
			t.Fatalf("the page lacks %q:\n%s", words, text)
		}
	}
	if name != "index.html" || !strings.Contains(text, `<h1 dir="ltr">shop.example.com</h1>`) ||
		!strings.Contains(text, "<code>index.html</code>") || strings.Contains(text, "<?php") {
		t.Fatalf("static page is not the welcome page:\n%s", text)
	}
	// Only PHP sites have the panel's Applications section.
	if strings.Contains(text, "Uygulamalar") || strings.Contains(text, "Applications") {
		t.Fatal("static page sends the owner to an Applications section it does not have")
	}
	for _, leak := range []string{"PHP_VERSION", "phpinfo", "/var/www", "http://", "https://", "src=", "**", "<link"} {
		if strings.Contains(text, leak) {
			t.Fatalf("static page contains %q", leak)
		}
	}
	name, page = celikPanelSitePlaceholder("shop.example.com", "php")
	text = string(page)
	if name != "index.php" || !strings.Contains(text, "<code>index.php</code>") ||
		!strings.Contains(text, "<b>Uygulamalar</b>") || !strings.Contains(text, "<b>Applications</b>") {
		t.Fatalf("php page is not the welcome page:\n%s", text)
	}
	// Visitors learn nothing about the server's software, not even that PHP runs.
	for _, leak := range []string{"<?", "PHP", "src=", "**", "<link", "http://", "https://"} {
		if strings.Contains(text, leak) {
			t.Fatalf("php page contains %q", leak)
		}
	}
	_, page = celikPanelSitePlaceholder(`a<b>.example`, "static")
	if strings.Contains(string(page), "<b>.example") {
		t.Fatal("domain is not HTML-escaped")
	}
}

// A site created by alpha.112 keeps its old page; the one-click installer must
// still recognise it as CelikPanel's own, and still refuse anything else.
func TestInspectInstallableDocumentRootAcceptsEarlierPlaceholder(t *testing.T) {
	const domain = "wordpress.example"
	for _, content := range [][]byte{sitePlaceholderV1(domain, "php"), sitePlaceholderV2(domain, "php"), sitePlaceholderV3(domain, "php")} {
		documentRoot := t.TempDir()
		if err := os.WriteFile(filepath.Join(documentRoot, "index.php"), content, 0o640); err != nil {
			t.Fatal(err)
		}
		if _, err := inspectInstallableDocumentRoot(documentRoot, domain); err != nil {
			t.Fatalf("CelikPanel placeholder was rejected: %v", err)
		}
	}
	documentRoot := t.TempDir()
	if err := os.WriteFile(filepath.Join(documentRoot, "index.php"), sitePlaceholderV1("other.example", "php"), 0o640); err != nil {
		t.Fatal(err)
	}
	if _, err := inspectInstallableDocumentRoot(documentRoot, domain); err == nil {
		t.Fatal("another domain's placeholder was accepted")
	}
}

// The seal tells CelikPanel's own page from any other: a page written by
// another release (other texts, other languages) is known, a changed page,
// another domain's page and another kind of site's page are not.
func TestSitePlaceholderIsKnownByItsSeal(t *testing.T) {
	const domain = "shop.example.com"
	_, page := celikPanelSitePlaceholder(domain, "static")
	if len(page) > sitePlaceholderMaxBytes {
		t.Fatalf("the page is %d bytes, more than is read", len(page))
	}
	if !isCelikPanelSitePlaceholder(page, domain, "static") {
		t.Fatal("the page is not known")
	}
	another := []byte("<!doctype html>\n<p>Der Text einer anderen Ausgabe</p>\n")
	another = append(another, sitePlaceholderSeal(another, domain, "static")...)
	if !isCelikPanelSitePlaceholder(another, domain, "static") {
		t.Fatal("the page of another release is not known")
	}
	changed := []byte(strings.Replace(string(page), "Own this site?", "Own this shop?", 1))
	bare := page[:strings.LastIndex(string(page), sitePlaceholderSealHead)]
	for what, content := range map[string][]byte{
		"a changed page": changed, "a page without its seal": bare, "a page with a line after its seal": append(append([]byte{}, page...), '\n'),
		"the seal alone": page[len(bare):], "an empty file": nil,
	} {
		if isCelikPanelSitePlaceholder(content, domain, "static") {
			t.Fatalf("%s is taken for CelikPanel's own", what)
		}
	}
	if isCelikPanelSitePlaceholder(page, "other.example", "static") || isCelikPanelSitePlaceholder(page, domain, "php") {
		t.Fatal("another domain's or another kind of site's page is taken for this one")
	}
}
