package sitesandbox

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
)

// TestTheGuardIsTheNextReleasesByteForByte (S4 R2a third fix round; alpha.150):
// alpha.148 and alpha.149 wrote R2b's guard (SHA-256
// e19ce9461d7c4a274746843990ef3de43f552e3758b1b920d4c2ed8e6077877e, branch
// security/s4-r2b-site-tasks at 6534c01f1), so that their guard already puts
// sites' tasks (their own helper path) and what a finished task left running
// back under the SMTP block after an "nft flush ruleset". alpha.150 changes
// only its readings, which now fail towards keeping a cgroup blocked
// (egress_a150_test.go); its text is pinned here, and a return to alpha.149
// writes that release's guard back, which still takes every task.
//
// R3a (2 Dec 2026) adds one name to the guard's list, celikphp-*.service (a
// site's own PHP service), and nothing else; alpha.150's text was sha256
// ad775de890b7312e6536da6cfc22e69530ede70466baadd8dd4668c1760129d3. A return
// to an earlier release writes that release's guard back: it then re-adds no
// celikphp-* cgroup after an "nft flush ruleset" (the service's own
// ExecStartPre adds it again at its next start).
//
// R3a's second part (2 Dec 2026) adds one more name, celiktool-*.service (a
// site's tool step), and nothing else; R3a's first part's text was sha256
// 127dd3bf41c3497034154df21c899fe66aa8fa5475094d11b868c8a6ec6b83f6. A step
// lasts minutes and its own ExecStartPre adds it; a guard of an earlier
// release does not re-add a step's cgroup after an "nft flush ruleset" made
// while that step runs.
//
// R3a fix round (3 Dec 2026, L-B2) adds one more helper path to the guard's
// reading of a unit's ExecStartPre, SiteHelperPath (the copy a site's own PHP
// service and its tool steps call), and nothing else; R3a second part's text
// was sha256 aab4998a6ca5c53a633aa3d0c0c244fc93fc1a1b4b4a2d60f4b6704515bd1f34.
// The branch sandbox/r4a-reach-table changes one guard line too: whichever
// joins second computes this hash again.
//
// Part D of the database tool's join (11 December 2026) adds the tool's
// instances in three parts (guardToolList, guardToolName, guardToolPlace) and
// nothing else; R3a fix round's text was sha256
// 32f7fadf588c0629c196acd81c0e7ad7bfb0ec5b9ae24109a5d3e33211666777. A return
// to an earlier release writes that release's guard back: it then re-adds no
// instance's cgroup after an "nft flush ruleset" (the instance's own
// ExecStartPre adds it again at its next start).
func TestTheGuardIsTheNextReleasesByteForByte(t *testing.T) {
	partD := EgressGuardScriptText()
	sum := sha256.Sum256([]byte(partD))
	if got := hex.EncodeToString(sum[:]); got != "2ae64fff2448286b5c9dd2b0275e08d78f19c9ea96468ea89b29c0ba5742356f" {
		t.Errorf("the guard's text is not part D's (sha256 %s)", got)
	}
	fixRound := partD
	for _, part := range []string{guardToolList, guardToolName, guardToolPlace} {
		if strings.Count(fixRound, part) != 1 {
			t.Fatalf("the guard does not carry the tool's part once: %q", part)
		}
		fixRound = strings.Replace(fixRound, part, "", 1)
	}
	fixSum := sha256.Sum256([]byte(fixRound))
	if got := hex.EncodeToString(fixSum[:]); got != "32f7fadf588c0629c196acd81c0e7ad7bfb0ec5b9ae24109a5d3e33211666777" {
		t.Errorf("without the tool's parts the guard is not R3a fix round's (sha256 %s)", got)
	}
	siteHelper := ` -e 'argv[]=` + SiteHelperPath + ` egress-add '`
	if strings.Count(fixRound, siteHelper) != 1 {
		t.Fatalf("the guard does not read the sites' helper path once")
	}
	text := strings.Replace(fixRound, siteHelper, "", 1)
	secondSum := sha256.Sum256([]byte(text))
	if got := hex.EncodeToString(secondSum[:]); got != "aab4998a6ca5c53a633aa3d0c0c244fc93fc1a1b4b4a2d60f4b6704515bd1f34" {
		t.Errorf("without the sites' helper path the guard is not R3a second part's (sha256 %s)", got)
	}
	firstPart := strings.NewReplacer(" 'celiktool-*.service'", "", "|celiktool-[0-9]*.service", "").Replace(text)
	firstSum := sha256.Sum256([]byte(firstPart))
	if got := hex.EncodeToString(firstSum[:]); got != "127dd3bf41c3497034154df21c899fe66aa8fa5475094d11b868c8a6ec6b83f6" {
		t.Errorf("without its tool steps the guard is not R3a first part's (sha256 %s)", got)
	}
	earlier := strings.NewReplacer(" 'celikphp-*.service'", "", "|celikphp-[0-9]*.service", "").Replace(firstPart)
	earlierSum := sha256.Sum256([]byte(earlier))
	if got := hex.EncodeToString(earlierSum[:]); got != "ad775de890b7312e6536da6cfc22e69530ede70466baadd8dd4668c1760129d3" {
		t.Errorf("without its PHP services the guard is not alpha.150's (sha256 %s)", got)
	}
	for _, want := range []string{
		`'celikcron-*.service'`,
		`celikcron-[0-9]*-[0-9]*.service) ;;`,
		`-e 'argv[]=` + TaskHelperPath + ` egress-add '`,
		`for dir in /sys/fs/cgroup/celiksite_*.slice/celikcron-*-*.service; do`,
		`if ! procs=$(cat "$dir/cgroup.procs" 2>/dev/null); then`,
		`procs=unreadable`,
		`if pre=$(systemctl show -P ExecStartPre "$unit"); then`,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the guard lacks %q", want)
		}
	}
	if TaskHelperPath != "/usr/lib/celikpanel-sandbox/sandbox-task-helper" {
		t.Errorf("the tasks' helper path is %s", TaskHelperPath)
	}
}
