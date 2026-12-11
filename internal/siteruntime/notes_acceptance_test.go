package siteruntime

import (
	"testing"

	"github.com/alicelik/celikpanel/internal/serviceapps"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// TestTheNotesChangeNoDigestAndNoAcceptance (fix round 2, decision 1): the
// two notes (a resolver inside the refused addresses, a container) change
// neither a risk summary's digest nor what an acceptance covers. The digests
// are pinned at the values of the tree before this round (edd51c64c, measured
// on 11 Dec 2026): an offer recorded before it is not made stale by it. An
// acceptance of bpf_missing recorded before still covers Ubuntu 24.04 with
// both notes standing, and a note is never something to accept.
func TestTheNotesChangeNoDigestAndNoAcceptance(t *testing.T) {
	for name, c := range map[string]struct{ got, want string }{
		"program":               {RiskDigestFor(KindProgram, false), "59e2a81bfd128529"},
		"python":                {RiskDigestFor(KindPython, false), "b3699109937b11d3"},
		"python, source builds": {RiskDigestFor(KindPython, true), "0d832754e3d9c0cd"},
	} {
		if c.got != c.want {
			t.Errorf("%s: risk digest %s, want %s (an offer recorded before would go stale)", name, c.got, c.want)
		}
	}
	apps := map[string]string{
		"n8n": "1bfed07adcd4e4af", "open-webui": "ee76aed5a9911e28", "openclaw": "0c8c7d917bda1b2c",
		"hermes-agent": "a42d78983c6c62c3", "paperclip": "560018137e36f99e",
	}
	for _, app := range serviceapps.Catalog() {
		if want, ok := apps[app.ID]; ok && app.RiskDigest() != want {
			t.Errorf("%s: risk digest %s, want %s", app.ID, app.RiskDigest(), want)
		}
	}

	ubuntu := sitesandbox.Caps{SystemdVersion: 255, CgroupV2: true, NFTSocketCgroup: true, ResolverInBlock: "169.254.169.254", Container: "lxc"}
	a := sitesandbox.Assess(ubuntu)
	if !GapsCovered(a.Gaps, []string{"bpf_missing"}) || a.Level != sitesandbox.LevelReduced || len(a.Notes) != 2 {
		t.Fatalf("an acceptance of bpf_missing no longer covers the host: %+v", a)
	}
	debian := sitesandbox.Caps{SystemdVersion: 257, BPFFramework: true, CgroupV2: true, NFTSocketCgroup: true, ResolverInBlock: "fe80::1", Container: "lxc"}
	if a := sitesandbox.Assess(debian); a.Level != sitesandbox.LevelFull || !GapsCovered(a.Gaps, nil) {
		t.Fatalf("a full host with only the notes = %+v", a)
	}
	for _, note := range []string{string(sitesandbox.NoteResolverInBlock), string(sitesandbox.NoteContainer)} {
		if _, err := NormalizeGaps([]string{"bpf_missing", note}); err == nil {
			t.Errorf("%s was accepted as a gap", note)
		}
	}
}
