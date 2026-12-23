package main

// The site's truth rules, checked mechanically (owner, 19–23 November 2026):
// every number has a source in the repository; no other control panel's
// product name appears anywhere in the site; titles and headings say "Linux
// servers", never two distributions; an optional feature is always called
// optional; and nothing of the rejected decorative design comes back.

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var digit = regexp.MustCompile(`[0-9]`)

// Every catalogue text that holds a number, in either language, names where
// the repository proves it (site/sources.json). Each citation of a line also
// quotes a phrase from that line, and the phrase is the proof (sources.go):
// on the cited line, or exactly once elsewhere in the file (the line moved;
// `go run ./site -fix-sources` brings the number up to date). A phrase the
// file no longer has, or one that occurs several times and not on the cited
// line, fails here. A placeholder the portal builder fills is not a number of
// ours.
func TestEveryNumberHasASource(t *testing.T) {
	raw, err := os.ReadFile("sources.json")
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		About   string                `json:"about"`
		Sources map[string][]citation `json:"sources"`
	}
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&file); err != nil {
		t.Fatalf("sources.json: %v", err)
	}
	text, err := loadCatalogues()
	if err != nil {
		t.Fatal(err)
	}
	for key := range text["en"] {
		numbered := false
		for _, lang := range languages {
			if digit.MatchString(placeholder.ReplaceAllString(text[lang][key], "")) {
				numbered = true
			}
		}
		if numbered && len(file.Sources[key]) == 0 {
			t.Errorf("%q holds a number but sources.json gives no source for it", key)
		}
	}
	files := newRepoFiles("..")
	for key, refs := range file.Sources {
		if _, ok := text["en"][key]; !ok {
			t.Errorf("sources.json names %q, which no catalogue has", key)
		}
		for _, ref := range refs {
			_, line := ref.split()
			if line > 0 && strings.TrimSpace(ref.Says) == "" {
				t.Errorf("%s: source %s quotes no phrase from its line", key, ref.Cite)
				continue
			}
			at, err := files.check(ref)
			switch {
			case err != nil:
				t.Errorf("%s: source %s: %v", key, ref.Cite, err)
			case at != line:
				t.Logf("%s: source %s: the phrase is now on line %d; `go run ./site -fix-sources` updates the number", key, ref.Cite, at)
			}
		}
	}
}

// Other control panels' product names, matched as whole words, any case.
var competitors = regexp.MustCompile(`(?i)\b(cpanel|plesk|directadmin|aapanel|cyberpanel|hestia(cp)?|vestacp|webmin|virtualmin|cloudpanel|cloudron|fastpanel|ispconfig|ispmanager|webuzo|1panel|cloudlinux|coolify|dokploy|easypanel|tinycp|kusanagi|serverkit|froxlor|ajenti|interworx|runcloud|ploi|forge)\b`)

// No other control panel's name appears in the generated site or in the
// site's own sources (texts, templates, styles, scripts, the generator).
func TestNoCompetitorNames(t *testing.T) {
	files, _ := rendered(t)
	for name, body := range files {
		if found := competitors.FindString(string(body)); found != "" {
			t.Errorf("%s names %q", name, found)
		}
	}
	err := filepath.WalkDir(".", func(p string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || strings.HasSuffix(p, "_test.go") {
			return err
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if found := competitors.FindString(string(raw)); found != "" {
			t.Errorf("site/%s names %q", filepath.ToSlash(p), found)
		}
		if found := competitors.FindString(p); found != "" {
			t.Errorf("site/%s: the file name names %q", filepath.ToSlash(p), found)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

var (
	twoDistributions = regexp.MustCompile(`(?i)debian\s*(and|or|&|/|,|ve|ya da|veya|ile)\s*ubuntu`)
	headline         = regexp.MustCompile(`(?s)<(title|h1|h2|h3|caption|figcaption)\b[^>]*>(.*?)</(title|h1|h2|h3|caption|figcaption)>|<meta name="description" content="([^"]*)">`)
)

// Titles, descriptions, headings and captions never tie the product to two
// distributions: CelikPanel is a panel for Linux servers (owner, 23 November
// 2026). The home page says so in its title and in the line above its first
// heading, in both languages.
func TestHeadlinesSayLinuxServers(t *testing.T) {
	files, _ := rendered(t)
	for _, name := range pageNames(files) {
		for _, match := range headline.FindAllStringSubmatch(string(files[name]), -1) {
			if twoDistributions.MatchString(match[0]) {
				t.Errorf("%s: %q ties the product to two distributions", name, match[0])
			}
		}
	}
	text, err := loadCatalogues()
	if err != nil {
		t.Fatal(err)
	}
	for _, lang := range languages {
		for key, value := range text[lang] {
			product := strings.HasSuffix(key, ".title") || strings.HasSuffix(key, ".description") ||
				strings.HasSuffix(key, ".h1") || strings.HasSuffix(key, ".def") || key == "footer.tagline"
			if product && twoDistributions.MatchString(value) {
				t.Errorf("%s.json %q ties the product to two distributions: %q", lang, key, value)
			}
		}
	}
	for page, wants := range map[string][]string{
		"index.html":    {"<title>CelikPanel · Hosting control panel for Linux servers</title>", `<p class="kind">A hosting control panel for Linux servers</p>`},
		"tr/index.html": {"<title>CelikPanel · Linux sunucular için hosting kontrol paneli</title>", `<p class="kind">Linux sunucular için hosting kontrol paneli</p>`},
	} {
		for _, want := range wants {
			if !strings.Contains(string(files[page]), want) {
				t.Errorf("%s lacks %s", page, want)
			}
		}
	}
}

var (
	optionalFeature = regexp.MustCompile(`(?i)second server|two servers|backup dns server|wireguard|\bvpn\b|remote (copy|backup|destination)|outgoing mail limits|ikinci sunucu|iki sunucu|yedek dns sunucu|uzak (kopya|yedek|hedef)|giden posta sınır`)
	optionalWord    = regexp.MustCompile(`(?i)optional|isteğe bağlı`)
	textBlock       = regexp.MustCompile(`(?s)<(tr|li|dd|p|h1|h2|h3|figcaption)\b[^>]*>(.*?)</(tr|li|dd|p|h1|h2|h3|figcaption)>`)
	anyTag          = regexp.MustCompile(`<[^>]+>`)
)

// A feature that a server does not need (a second server, the VPN, remote
// backups, outgoing mail limits) is called optional wherever it is named: in
// the same table row, list item, definition or paragraph.
func TestOptionalFeaturesSayOptional(t *testing.T) {
	files, _ := rendered(t)
	for _, name := range pageNames(files) {
		for _, match := range textBlock.FindAllStringSubmatch(string(files[name]), -1) {
			plain := anyTag.ReplaceAllString(match[2], "")
			if optionalFeature.MatchString(plain) && !optionalWord.MatchString(plain) {
				t.Errorf("%s: %q names an optional feature without saying it is optional", name, strings.TrimSpace(plain))
			}
		}
	}
}

// Nothing of the rejected design comes back: no gradients, glows, blur,
// shadows, transforms or animation in the styles, and no emoji in the texts.
func TestNoDecoration(t *testing.T) {
	files, _ := rendered(t)
	forbidden := regexp.MustCompile(`(?i)gradient|backdrop-filter|box-shadow|text-shadow|[{;]filter:|@keyframes|animation|[{;]transform:|transition`)
	for _, name := range assetFiles {
		if !strings.HasSuffix(name, ".css") {
			continue
		}
		if found := forbidden.FindString(string(files["assets/"+name])); found != "" {
			t.Errorf("assets/%s uses %q", name, found)
		}
	}
	emoji := regexp.MustCompile(`[\x{1F300}-\x{1FAFF}\x{2600}-\x{27BF}]`)
	text, err := loadCatalogues()
	if err != nil {
		t.Fatal(err)
	}
	for _, lang := range languages {
		for key, value := range text[lang] {
			if emoji.MatchString(value) {
				t.Errorf("%s.json %q carries an emoji", lang, key)
			}
		}
	}
}

// What the portal's own contract checks (deploy/test-download-portal-contract.sh
// and deploy/test-download-command-contract.sh) is on the pages, so a text
// change is caught here before the release build refuses it.
func TestPagesCarryWhatTheDeployContractChecks(t *testing.T) {
	files, _ := rendered(t)
	want := map[string][]string{
		"index.html":        {"A hosting control panel for Linux servers", `href="systems.html"`, `href="guide/en/"`, "root terminal", `<code id="cmd-home">`},
		"tr/index.html":     {"Linux sunucular için hosting kontrol paneli", `href="sistemler.html"`, `href="../guide/tr/"`, "root terminalinde", `<code id="cmd-home">`},
		"download.html":     {`href="systems.html"`, `href="guide/en/"`, "root terminal", `<code id="cmd-download">`, `id="how"`},
		"tr/indir.html":     {"root terminalinde", `<code id="cmd-download">`, `id="nasil"`},
		"pricing.html":      {"CelikPanel is free", `href="systems.html"`, `href="guide/en/"`},
		"tr/fiyat.html":     {"CelikPanel ücretsiz"},
		"releases.html":     {`href="systems.html"`, `href="guide/en/"`},
		"systems.html":      {`Debian 13 <span class="code-name">trixie`, `Debian 12 <span class="code-name">bookworm`, `Ubuntu 24.04 LTS <span class="code-name">noble`, `Ubuntu 26.04 LTS <span class="code-name">resolute`, `Ubuntu 22.04 LTS <span class="code-name">jammy`, "Arch Linux", "sudo pacman -Syu", "archlinux.org/news", "phpPgAdmin", "SpamAssassin", "Valkey", "unattended-upgrades", "Supported operating systems", "How updates work", "is a separate program and not an update", "on every apt system, Ubuntu 26.04 included", `href="guide/en/"`},
		"tr/sistemler.html": {"Desteklenen işletim sistemleri", "Güncellemeler nasıl işler", "ayrı bir programdır, güncelleme değildir", "sudo pacman -Syu", "Ubuntu 26.04 dahil her apt sisteminde"},
	}
	for page, needles := range want {
		for _, needle := range needles {
			if !strings.Contains(string(files[page]), needle) {
				t.Errorf("%s lacks %q, which the deploy contract checks", page, needle)
			}
		}
	}
	for _, page := range []string{"index.html", "tr/index.html"} {
		lang := map[string]string{"index.html": "en", "tr/index.html": "tr"}[page]
		for _, needle := range []string{
			"alicelik77/celikpanel-feedback/issues/new?template=bug_" + lang + ".yml",
			"alicelik77/celikpanel-feedback/issues/new?template=feature_" + lang + ".yml",
			"alicelik77/celikpanel-feedback/security/advisories/new",
			"account/?action=register&amp;lang=" + lang,
			"account/?action=login&amp;lang=" + lang,
		} {
			if !strings.Contains(string(files[page]), needle) {
				t.Errorf("%s lacks %q", page, needle)
			}
		}
	}
	purchase := regexp.MustCompile(`(?i)<(a|button)[^>]*>[^<]*(buy|satın al|start a (30-day )?trial|denemeyi başlat|deneme başlat)`)
	for _, page := range []string{"index.html", "pricing.html", "tr/index.html", "tr/fiyat.html"} {
		if purchase.MatchString(string(files[page])) {
			t.Errorf("%s offers a purchase or a trial that does not exist yet", page)
		}
	}
	command := regexp.MustCompile(`(?s)<code id="(cmd-[a-z]+)">(.*?)</code>`)
	var seen string
	for _, page := range []string{"index.html", "download.html", "tr/index.html", "tr/indir.html"} {
		found := command.FindAllStringSubmatch(string(files[page]), -1)
		if len(found) == 0 {
			t.Errorf("%s shows no install command", page)
		}
		for _, match := range found {
			if strings.Count(string(files[page]), `data-copy="`+match[1]+`"`) != 1 {
				t.Errorf("%s: the command %s has no single Copy button", page, match[1])
			}
			body := anyTag.ReplaceAllString(match[2], "")
			if seen == "" {
				seen = body
			} else if body != seen {
				t.Errorf("%s shows a different install command", page)
			}
			if lines := strings.Split(body, "\n"); len(lines) != 3 || lines[0] != "timedatectl set-ntp true" {
				t.Errorf("%s: the install command is not the three lines starting with the clock line", page)
			}
		}
	}
}

// Talk of what we have not decided, or of our own pending work, in either
// language. A public page states what the product is and what it does; it
// never lists the company's open questions (owner, 23 November 2026). A
// capability the product lacks is stated as a plain fact ("No", "Not
// included", "not supported"), never as "not yet".
var undecidedTalk = regexp.MustCompile(`(?i)\bundecided\b|\b(not|yet|to be|are|is|once they are|once it is) decided\b|\bnot (yet )?(chosen|settled|determined|final)\b|\bto be (determined|announced|confirmed)\b|\byet\b|\bfor now\b|\bawaiting\b|\bTBD\b|\bTBA\b|\bopen questions?\b|\bwe plan to\b|\bwill say (them|it)\b|henüz|belirlenme|belirlenecek|kararlaştırılma|kararlaştırılacak|karar(a bağlan| veril)(ma|me|acak|ecek)|şimdilik|netleşme|netleşecek`)

// No generated page tells a visitor what is undecided or still to come.
func TestNoUndecidedTalk(t *testing.T) {
	files, _ := rendered(t)
	for _, name := range pageNames(files) {
		plain := anyTag.ReplaceAllString(string(files[name]), " ")
		if found := undecidedTalk.FindString(plain); found != "" {
			t.Errorf("%s says %q: state the fact, or leave out what is not settled", name, found)
		}
	}
	for _, sample := range []string{"Not decided yet", "the payment provider is not decided", "not offered yet", "Henüz belirlenmeyenler", "henüz desteklenmiyor", "şimdilik reddeder", "karara bağlanmadı"} {
		if !undecidedTalk.MatchString(sample) {
			t.Errorf("the guard misses %q", sample)
		}
	}
}

// Prices and payment, words that make the reader expect a price later, and
// promises without an end, in either language.
var moneyTalk = regexp.MustCompile(`(?i)\bUSD\b|\bEUR\b|[0-9]\s*TL\b|[$€₺£]\s*[0-9]|[0-9]\s*[$€₺£]|\bdollars?\b|\bdolar|\bpric(e|es|ed|ing)\b|fiyat|\bstripe\b|\brefund|[iİ]ade|\b30[- ]day (free )?trial|30 günlük deneme|\bfirst year\b|[iİ]lk yıl|\bcharg(e|ed|es|ing)\b|ücretlendirme|ücret alın|(from|when) version 1\.0|1\.0 sürümü(nden| çık)|(always|forever) free|always stays free|free forever|(her zaman|sonsuza (dek|kadar)|ömür boyu) ücretsiz|free (during|while in) (the )?beta|(currently|for now) free|beta (süresince|boyunca) ücretsiz|(şu an|şimdilik) ücretsiz|hidden cost|gizli (ücret|maliyet)`)

// The public site names no price. It says that CelikPanel is
// free, and nothing more about it (owner, 23 December 2026). The changelog is
// history and keeps the words of its releases. The words "free of charge" stay.
func TestNoMoneyTalk(t *testing.T) {
	files, _ := rendered(t)
	head := regexp.MustCompile(`<meta name="description" content="([^"]*)">`)
	for _, name := range pageNames(files) {
		if strings.HasSuffix(name, "changelog.html") || strings.HasSuffix(name, "degisiklikler.html") {
			continue
		}
		body := string(files[name])
		plain := anyTag.ReplaceAllString(body, " ")
		if match := head.FindStringSubmatch(body); match != nil {
			plain += " " + match[1]
		}
		plain = strings.ReplaceAll(plain, "free of charge", "")
		if found := moneyTalk.FindString(plain); found != "" {
			t.Errorf("%s says %q: the site says that CelikPanel is free, and hints at no price", name, found)
		}
	}
	for _, sample := range []string{"99 USD per server", "$99", "Sunucu başına yılda 99 USD", "Licence and pricing", "Bir sunucu, bir fiyat", "Your first year is still free", "İlk yılınız yine ücretsiz", "Charging starts with version 1.0", "Ücretlendirme 1.0 sürümüyle başlar", "By card, through Stripe", "free forever", "her zaman ücretsiz", "Free during the beta", "Beta süresince ücretsiz"} {
		if !moneyTalk.MatchString(sample) {
			t.Errorf("the guard misses %q", sample)
		}
	}
}

// First-day corrections (16 December 2026): the pages said that phpMyAdmin and
// phpPgAdmin run under their own accounts and that PostgreSQL is managed with
// psql on Arch Linux, while a new server installs neither tool and carries the
// database tool. The pages say what a new server gets today.
func TestPagesSayTheDatabaseToolReplacedThePHPTools(t *testing.T) {
	files, _ := rendered(t)
	for page, gone := range map[string][]string{
		"technical-details.html":  {"phpMyAdmin, phpPgAdmin and webmail run under their own"},
		"tr/teknik-bilgiler.html": {"phpMyAdmin, phpPgAdmin ve web postası"},
		"systems.html":            {"Manage PostgreSQL with psql"},
		"tr/sistemler.html":       {"PostgreSQL’i psql ile yönetin"},
	} {
		for _, needle := range gone {
			if strings.Contains(string(files[page]), needle) {
				t.Errorf("%s still says %q", page, needle)
			}
		}
	}
	for page, want := range map[string][]string{
		"technical-details.html":  {"phpMyAdmin and phpPgAdmin are no longer installed: CelikDBManager, which comes with CelikPanel, takes their place", "its removal is offered in Components and never done silently", "alpha.169"},
		"tr/teknik-bilgiler.html": {"phpMyAdmin ve phpPgAdmin artık kurulmaz: yerlerini CelikPanel ile gelen CelikDBManager alır", "hiçbir zaman sessizce yapılmaz"},
		"systems.html":            {"phpMyAdmin and phpPgAdmin are no longer installed on any system: CelikDBManager, which comes with CelikPanel, manages MariaDB and PostgreSQL."},
		"tr/sistemler.html":       {"phpMyAdmin ve phpPgAdmin artık hiçbir sistemde kurulmaz: MariaDB ve PostgreSQL’i CelikPanel ile gelen CelikDBManager yönetir."},
	} {
		for _, needle := range want {
			if !strings.Contains(string(files[page]), needle) {
				t.Errorf("%s lacks %q", page, needle)
			}
		}
	}
}
