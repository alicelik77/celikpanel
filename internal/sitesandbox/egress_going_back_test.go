package sitesandbox

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Going back to the earlier release after the rule of 2 December 2026
// (docs/SITE-SANDBOX.md section 3): the earlier guard must take the new table
// as present, and this release's guard the earlier table, so neither reloads
// every 30 seconds nor misses a flushed ruleset. The earlier helper loads
// whatever file is on disk before it adds a member (sandboxbind's
// TestEgressRunsNFTOnly); the earlier release writes its own file again at
// its first sandbox step.

// The earlier release's output chains (alpha.155, rendered from its release
// commit 1eddcbeeb; the same since alpha.150): every mail port refused on
// every address, with this server's own 465 and 587 accepted when the
// exception is written.
const (
	alpha155ClosedRules = `		meta l4proto tcp tcp dport { 25, 465, 587 } socket cgroupv2 level 2 @smtp_blocked counter name "smtp_rejects" reject with tcp reset
`
	alpha155OpenRules = `		oifname "lo" tcp dport { 465, 587 } accept
		meta l4proto tcp tcp dport { 25, 465, 587 } socket cgroupv2 level 2 @smtp_blocked counter name "smtp_rejects" reject with tcp reset
`
)

// alpha155GuardCheck is the earlier release's guard, the part that decides
// whether the table's rule is still there (alpha.155's EgressGuardScriptText,
// verbatim, constants filled in): it loads the file again only when nft cannot
// list the output chain or the chain names no @smtp_blocked.
const alpha155GuardCheck = `set -u
nft=/usr/sbin/nft
if ! "$nft" list chain inet celikpanel_egress output 2>/dev/null | grep -q '@smtp_blocked'; then
	echo "celikpanel-egress: the SMTP block was missing; loading /usr/lib/celikpanel-sandbox/egress.nft again"
	"$nft" -f /usr/lib/celikpanel-sandbox/egress.nft || { echo "celikpanel-egress: nft could not load the SMTP block"; exit 1; }
fi
`

// outputRuleLines are the rule lines of the last "chain output" block of a
// file (the one after the flush), or of a listing.
func outputRuleLines(t *testing.T, text string) []string {
	t.Helper()
	start := strings.LastIndex(text, "\tchain output {\n")
	if start < 0 {
		t.Fatalf("no output chain in:\n%s", text)
	}
	var out []string
	for _, line := range strings.Split(text[start+len("\tchain output {\n"):], "\n") {
		if strings.TrimSpace(line) == "}" {
			return out
		}
		if strings.Contains(line, "type filter hook") || strings.TrimSpace(line) == "" {
			continue
		}
		out = append(out, line)
	}
	t.Fatalf("the output chain does not end:\n%s", text)
	return nil
}

// egressListing is what "nft list chain inet celikpanel_egress output"
// prints for a loaded output chain with these rule lines.
func egressListing(rules []string) string {
	return "table inet celikpanel_egress {\n\tchain output {\n\t\ttype filter hook output priority filter; policy accept;\n" +
		strings.Join(rules, "\n") + "\n\t}\n}\n"
}

// runGuardWithChain runs a guard script with a fake nft whose "list chain"
// prints listing (an empty listing: nft cannot list it, as after "nft flush
// ruleset") and a fake systemctl with no running unit. It answers whether the
// guard loaded the file again.
func runGuardWithChain(t *testing.T, script, listing string) bool {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	log := filepath.Join(dir, "nft.log")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	chain := filepath.Join(dir, "chain.txt")
	listCmd := "exit 1"
	if listing != "" {
		if err := os.WriteFile(chain, []byte(listing), 0o644); err != nil {
			t.Fatal(err)
		}
		listCmd = "cat " + chain + "; exit 0"
	}
	fakes := map[string]string{
		"systemctl": "#!/bin/sh\nexit 0\n",
		"nft":       "#!/bin/sh\nif [ \"$1\" = list ]; then " + listCmd + "; fi\necho \"$*\" >> " + log + "\n",
	}
	for name, body := range fakes {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	script = strings.ReplaceAll(script, "/sys/fs/cgroup", filepath.Join(dir, "no-cgroups"))
	script = strings.Replace(script, "nft="+NFT, "nft="+filepath.Join(bin, "nft"), 1)
	cmd := exec.Command("/bin/sh", "-c", script)
	cmd.Env = []string{"PATH=" + bin + ":/usr/bin:/bin"}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("guard: %v\n%s", err, out)
	}
	raw, _ := os.ReadFile(log)
	return strings.Contains(string(raw), "-f "+EgressFile)
}

// TestEgressGuardRecognisesTheNewAndTheEarlierTable: the guard of this
// release and of the earlier one (alpha.155) take both new texts and both
// earlier ones as "the rule is there" and load nothing every 30 seconds; a
// chain without the rule (flushed) or a table nft cannot list (after "nft
// flush ruleset") is loaded again.
func TestEgressGuardRecognisesTheNewAndTheEarlierTable(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("runs the guard with /bin/sh")
	}
	if !strings.Contains(EgressGuardScriptText(), alpha155GuardCheck) {
		t.Fatalf("this release's guard no longer has the earlier release's check; keep a test of that check against the new texts:\n%s", EgressGuardScriptText())
	}
	loaded := map[string]string{
		"this release, exception":    egressListing(outputRuleLines(t, EgressRulesetWith(true))),
		"this release, no exception": egressListing(outputRuleLines(t, EgressRulesetWith(false))),
		"alpha.155, exception":       egressListing(strings.Split(strings.TrimSuffix(alpha155OpenRules, "\n"), "\n")),
		"alpha.155, no exception":    egressListing(strings.Split(strings.TrimSuffix(alpha155ClosedRules, "\n"), "\n")),
	}
	guards := map[string]string{"this release's guard": EgressGuardScriptText(), "alpha.155's guard": alpha155GuardCheck}
	for guardName, guard := range guards {
		for name, listing := range loaded {
			if runGuardWithChain(t, guard, listing) {
				t.Errorf("%s reloaded a present table (%s)", guardName, name)
			}
		}
		if !runGuardWithChain(t, guard, egressListing(nil)) {
			t.Errorf("%s did not load a flushed chain again", guardName)
		}
		if !runGuardWithChain(t, guard, "") {
			t.Errorf("%s did not load the table again after nft flush ruleset", guardName)
		}
	}
}
