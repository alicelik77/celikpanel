package sitesandbox

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// H1 (19 December 2026): the lines published releases wrote are frozen text,
// the three paths of Apache and Exim join the one list, and a guard keeps a
// published release's line from being forgotten.

// h1Paths are the paths H1 adds to NameHiddenPaths, written out here.
var h1Paths = []string{"/etc/apache2", "/etc/exim4", "/var/spool/exim4"}

// TestThePublishedHiddenLinesAreTheTagsRenders: every frozen line is a line
// its releases rendered, and every line a release rendered for the kinds that
// run a site's code is frozen under its name (testdata/published-hidden-lines:
// render() and TaskDirectives built at each tag, every kind, systemd 249 to
// 257, unit and transient forms). beta.1 and beta.2 wrote one and the same
// line for every kind, a site's own PHP service and a scheduled task included.
func TestThePublishedHiddenLinesAreTheTagsRenders(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("testdata", "published-hidden-lines", "*.txt"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no rendered lines of the tags: %v", err)
	}
	seen := map[string]bool{}
	for _, file := range files {
		release := strings.TrimSuffix(filepath.Base(file), ".txt")
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		rendered := map[string]bool{}
		for _, l := range strings.Split(string(raw), "\n") {
			if strings.HasPrefix(l, "InaccessiblePaths=") {
				rendered[l] = true
			}
		}
		frozen := map[string]bool{}
		for _, p := range publishedHiddenLines {
			for _, r := range p.Releases {
				if r == release {
					frozen[p.Line] = true
				}
			}
		}
		if len(rendered) == 0 || len(rendered) != len(frozen) {
			t.Fatalf("%s rendered %d lines, %d are frozen under its name", release, len(rendered), len(frozen))
		}
		for l := range rendered {
			if !frozen[l] {
				t.Errorf("%s rendered a line that is not frozen under its name:\n%s", release, l)
			}
		}
		seen[release] = true
	}
	for _, p := range publishedHiddenLines {
		for _, r := range p.Releases {
			if !seen[r] {
				t.Errorf("%s is frozen without its tag's rendered lines in testdata/published-hidden-lines", r)
			}
		}
	}
	if hiddenLineBeta1 == SiteHiddenPathsLine() {
		t.Fatal("this release's line is still beta.1's and beta.2's")
	}
}

// TestAlpha170sLinesAreTheFamilysAndBetasTheListWithoutH1sPaths: alpha.170's
// two lines are what earlierHiddenLines() rendered on main before H1 (the
// family list, unchanged, written out here); this release's line is beta's
// with exactly the three paths of H1 at their places, and nothing else
// changed in any list.
func TestAlpha170sLinesAreTheFamilysAndBetasTheListWithoutH1sPaths(t *testing.T) {
	family := []string{"/run/celikpanel", "/run/php", "/run/php-fpm", "/etc/celikpanel", "/var/lib/celikpanel",
		"/var/lib/celikpanel-agent", "/var/lib/celikpanel-agent-private", "/var/log/celikpanel", "/root",
		"/opt/celikpanel/toolchains", "/var/spool/postfix"}
	if strings.Join(InaccessiblePaths, " ") != strings.Join(family, " ") {
		t.Fatalf("the family list changed: %v", InaccessiblePaths)
	}
	if hiddenLineAlpha170 != "InaccessiblePaths="+withOptional(append(append([]string{}, family...), LoginJailsHidden)) ||
		hiddenLineAlpha170PHP != "InaccessiblePaths="+withOptional(append(append([]string{}, family...), PHPHiddenBus, LoginJailsHidden)) {
		t.Fatal("alpha.170's lines are not the ones earlierHiddenLines() rendered")
	}
	var without []string
	for _, w := range strings.Fields(strings.TrimPrefix(SiteHiddenPathsLine(), "InaccessiblePaths=")) {
		h1 := false
		for _, p := range h1Paths {
			h1 = h1 || w == "-"+p
		}
		if !h1 {
			without = append(without, w)
		}
	}
	if "InaccessiblePaths="+strings.Join(without, " ") != hiddenLineBeta1 {
		t.Fatalf("this release's line without H1's paths is not beta's line:\n%s", strings.Join(without, " "))
	}
	if got := strings.Count(SiteHiddenPathsLine(), " ") - strings.Count(hiddenLineBeta1, " "); got != len(h1Paths) {
		t.Fatalf("this release's line has %d words more than beta's", got)
	}
}

// TestTheThreePathsAreInTheLineOnceWithTheirDash: Apache's and Exim's folders
// are each once in the one list, with the "-" of a path that may be missing,
// in every kind that runs a site's code and in a task; the database tool's
// own list (§D.2) does not change.
func TestTheThreePathsAreInTheLineOnceWithTheirDash(t *testing.T) {
	count := func(line, path string) (dashed, bare int) {
		for _, w := range strings.Fields(strings.TrimPrefix(line, "InaccessiblePaths=")) {
			switch w {
			case "-" + path:
				dashed++
			case path:
				bare++
			}
		}
		return dashed, bare
	}
	lines := []string{SiteHiddenPathsLine()}
	for _, socket := range []bool{false, true} {
		for _, l := range TaskDirectives("shop_example_com", socket) {
			if strings.HasPrefix(l, "InaccessiblePaths=") {
				lines = append(lines, l)
			}
		}
	}
	c := Caps{SystemdVersion: 257, BPFFramework: true, CgroupV2: true, NFTSocketCgroup: true}
	for _, kind := range []Kind{KindProgram, KindPython, KindServiceApp, KindNode, KindPHP} {
		p := programProfile()
		if kind == KindPHP {
			p = phpKindProfile()
		}
		p.Kind = kind
		if kind == KindNode {
			p.Port = 3000
		}
		p.Level = Assess(c).Level
		for _, transient := range []bool{false, true} {
			rendered, err := render(p, c, transient)
			if err != nil {
				t.Fatalf("%v: %v", kind, err)
			}
			for _, l := range rendered {
				if strings.HasPrefix(l, "InaccessiblePaths=") {
					lines = append(lines, l)
				}
			}
		}
	}
	if len(lines) != 13 {
		t.Fatalf("%d lines read", len(lines))
	}
	for _, l := range lines {
		if l != SiteHiddenPathsLine() {
			t.Fatalf("a kind carries another line: %s", l)
		}
		for _, p := range h1Paths {
			if dashed, bare := count(l, p); dashed != 1 || bare != 0 {
				t.Fatalf("%s: %d with its dash, %d without", p, dashed, bare)
			}
		}
	}
	for _, l := range dbmLines(t, fullCaps(257), DBManagerNetwork{}) {
		if strings.HasPrefix(l, "InaccessiblePaths=") {
			if l != "InaccessiblePaths="+withOptional(dbManagerHiddenPaths()) {
				t.Fatalf("the database tool's line: %s", l)
			}
			for _, p := range h1Paths {
				if strings.Contains(l, p) {
					t.Fatalf("the database tool's own list changed: %s", l)
				}
			}
		}
	}
}

// betaBody is a site unit's body as beta.1 and beta.2 wrote it: the account's
// files right before the one line, the io_uring line after the deny line.
func betaBody(line string) string {
	return "[Unit]\nDescription=x\n\n[Service]\nUser=shop_example_com\n" + thisReleasesCallLines +
		"BindPaths=/run/celikpanel-sandbox/celikrt-5.service/app:/var/www/x\n" +
		AccountViewLine("shop_example_com") + "\n" + line + "\n" + AddressBlockLine() + "\nSocketBindDeny=any\n"
}

// TestEveryPublishedLineIsBroughtToThisReleasesLine: a unit with each frozen
// line is CelikPanel's form and is given this release's line in place, and
// only that changes (for alpha.170's also the account's files and the io_uring
// line, as before); a second pass changes nothing.
func TestEveryPublishedLineIsBroughtToThisReleasesLine(t *testing.T) {
	for _, p := range publishedHiddenLines {
		body := betaBody(p.Line)
		if p.Releases[0] == "v0.1.0-alpha.170" {
			body = alpha170Body(p.Line == hiddenLineAlpha170PHP)
			if strings.Count(body, "\n"+p.Line+"\n") != 1 {
				t.Fatalf("%v: the fixture does not carry the line", p.Releases)
			}
		}
		want := betaBody(SiteHiddenPathsLine())
		next, changed, err := SiteViewForm(body)
		if err != nil || !changed || next != want {
			t.Fatalf("%v: changed %v err %v:\n%s\n--- want\n%s", p.Releases, changed, err, next, want)
		}
		again, changed, err := SiteViewForm(next)
		if err != nil || changed || again != next {
			t.Fatalf("%v: a second pass changed it: %v %v", p.Releases, changed, err)
		}
	}
	if _, changed, err := SiteViewForm(betaBody(SiteHiddenPathsLine())); err != nil || changed {
		t.Fatalf("this release's form: %v %v", changed, err)
	}
}

// TestTheFrozenLinesDidNotWidenWhatIsCelikPanels (D-022): the lines the step
// takes are exactly the ones it took before H1 (alpha.170's two and the line
// beta.1 and beta.2 rendered, which was "this release's line" then) and this
// release's line; a line the owner changed by hand, in any way, is still not
// CelikPanel's and is left as it is.
func TestTheFrozenLinesDidNotWidenWhatIsCelikPanels(t *testing.T) {
	taken := map[string]bool{SiteHiddenPathsLine(): true}
	for _, l := range earlierHiddenLines() {
		taken[l] = true
	}
	before := map[string]bool{hiddenLineAlpha170: true, hiddenLineAlpha170PHP: true, hiddenLineBeta1: true}
	if len(taken) != len(before)+1 {
		t.Fatalf("%d lines taken, want the %d of before H1 and this release's", len(taken), len(before))
	}
	for l := range before {
		if !taken[l] {
			t.Fatalf("a line taken before H1 is not taken now: %s", l)
		}
	}
	words := func(l string) []string { return strings.Fields(strings.TrimPrefix(l, "InaccessiblePaths=")) }
	line := func(w []string) string { return "InaccessiblePaths=" + strings.Join(w, " ") }
	var changedByHand []string
	for _, base := range []string{hiddenLineBeta1, SiteHiddenPathsLine()} {
		w := words(base)
		// One path less, one more, two swapped, a dash removed, a space added.
		changedByHand = append(changedByHand,
			line(w[1:]),
			line(append(append([]string{}, w...), "-/srv/mine")),
			line(append([]string{w[1], w[0]}, w[2:]...)),
			strings.Replace(base, "-/etc/nginx", "/etc/nginx", 1),
			base+" ",
		)
	}
	// The owner added Apache's or Exim's folders himself to beta's line, or
	// took one of them out of this release's.
	for _, p := range h1Paths {
		changedByHand = append(changedByHand, hiddenLineBeta1+" -"+p, strings.Replace(SiteHiddenPathsLine(), " -"+p, "", 1))
	}
	for _, l := range changedByHand {
		if taken[l] {
			t.Fatalf("a changed line is taken: %s", l)
		}
		if _, _, err := SiteViewForm(betaBody(l)); !errors.Is(err, ErrSiteViewHiddenOther) {
			t.Errorf("a line changed by hand is not refused as not CelikPanel's (%v):\n%s", err, l)
		}
	}
}

// publishedRow is the release record's "Published" row in ROADMAP.md (the
// same row internal/recoveryruntime's declarations test reads).
var publishedRow = regexp.MustCompile("Release review of `(v0\\.1\\.0-(alpha|beta|rc)\\.([0-9]+))`[^|]*?\\*\\*Published [0-9]{4}-[0-9]{2}-[0-9]{2} \\(release commit `([0-9a-f]{7,40})`")

// newestPublished is the newest "Published" release of a ROADMAP text (an rc
// is newer than every beta, a beta than every alpha).
func newestPublished(roadmap string) string {
	stages := map[string]int{"alpha": 0, "beta": 1, "rc": 2}
	newest, stage, number := "", -1, -1
	for _, m := range publishedRow.FindAllStringSubmatch(roadmap, -1) {
		n, err := strconv.Atoi(m[3])
		if err != nil {
			continue
		}
		if s := stages[m[2]]; s > stage || (s == stage && n > number) {
			newest, stage, number = m[1], s, n
		}
	}
	return newest
}

// hiddenLineGuard is the guard of H1: this release's line may differ from the
// newest frozen line only while the newest published release is frozen (its
// line is one of the frozen ones, so the change is this unpublished release's
// own). Otherwise a published release's line would be unknown to the step
// after the next update.
func hiddenLineGuard(current string, frozen []publishedHiddenLine, newest string) error {
	if newest == "" {
		return errors.New("no published release row was found in ROADMAP.md")
	}
	if len(frozen) > 0 && current == frozen[len(frozen)-1].Line {
		return nil
	}
	for _, p := range frozen {
		for _, r := range p.Releases {
			if r == newest {
				return nil
			}
		}
	}
	return errors.New(newest + " is the newest published release, its InaccessiblePaths= line is not frozen, and this " +
		"release's line differs from the newest frozen one: render SiteHiddenPathsLine() at the tag " + newest +
		" and add that line as text to publishedHiddenLines (internal/sitesandbox/siteview.go) named by " + newest +
		" (or add " + newest + " to the entry that already has its line), with the tag's rendered lines in " +
		"testdata/published-hidden-lines/" + newest + ".txt; otherwise the site view step names every unit " + newest +
		" wrote \"not one CelikPanel wrote\" after the update and leaves it with the narrower line (docs/OPERATIONS.md §3)")
}

// TestTheNewestPublishedHiddenLineIsFrozen is the guard: it fails when this
// release's line differs from the newest frozen line and the newest published
// release (ROADMAP.md's release record) is not frozen.
func TestTheNewestPublishedHiddenLineIsFrozen(t *testing.T) {
	roadmap, err := os.ReadFile("../../ROADMAP.md")
	if err != nil {
		t.Fatal(err)
	}
	newest := newestPublished(string(roadmap))
	if err := hiddenLineGuard(SiteHiddenPathsLine(), publishedHiddenLines, newest); err != nil {
		t.Fatal(err)
	}
	// The guard itself: a release published with a changed line and not
	// frozen fails; frozen, or with an unchanged line, it passes.
	frozen := []publishedHiddenLine{{Releases: []string{"v0.1.0-beta.2"}, Line: "InaccessiblePaths=-/a"}}
	for _, c := range []struct {
		current, newest string
		ok              bool
	}{
		{"InaccessiblePaths=-/a -/b", "v0.1.0-beta.2", true},
		{"InaccessiblePaths=-/a -/b", "v0.1.0-beta.3", false},
		{"InaccessiblePaths=-/a", "v0.1.0-beta.3", true},
		{"InaccessiblePaths=-/a -/b", "", false},
	} {
		err := hiddenLineGuard(c.current, frozen, c.newest)
		if (err == nil) != c.ok {
			t.Errorf("%q with %q newest: %v", c.current, c.newest, err)
		}
		if err != nil && c.newest != "" && !strings.Contains(err.Error(), "render SiteHiddenPathsLine() at the tag "+c.newest) {
			t.Errorf("the guard does not say what to do: %v", err)
		}
	}
	rows := "| 1 | Release review of `v0.1.0-beta.2`. **Published 2026-12-18 (release commit `2436d0b1c`; x).** |\n" +
		"| 2 | Release review of `v0.1.0-beta.10`. **Published 2026-12-30 (release commit `1234567`; x).** |\n" +
		"| 3 | Release review of `v0.1.0-alpha.170`. **Published 2026-12-16 (release commit `e396b5219`; x).** |\n"
	if got := newestPublished(rows); got != "v0.1.0-beta.10" {
		t.Fatalf("the newest published row: %s", got)
	}
	var names []string
	for _, p := range publishedHiddenLines {
		names = append(names, p.Releases...)
	}
	sort.Strings(names)
	if strings.Join(names, " ") != "v0.1.0-alpha.170 v0.1.0-alpha.170 v0.1.0-beta.1 v0.1.0-beta.2" {
		t.Fatalf("the frozen releases: %v", names)
	}
}
