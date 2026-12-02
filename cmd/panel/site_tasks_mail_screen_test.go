package main

import (
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// The tasks card and the move's preview say what the Agent's record of the
// mail block says only where that file is in force (second fix round of the
// mail rule, 2 Dec 2026). Fails without the host's condition: a host that
// cannot hold the block would be told that sites "cannot send mail through
// this server" under a gap line that says they can; and without the kept
// file's condition: a record made before the file became unreadable would be
// said as if CelikPanel's file were loaded.
func TestTasksMailSentenceFollowsTheHostsMailBlock(t *testing.T) {
	noBlock := transport.SandboxCapsResponse{Level: "reduced", Gaps: []string{"nft_cgroup_missing"}}
	noCgroup := transport.SandboxCapsResponse{Level: "reduced", Gaps: []string{"cgroup_v2_missing", "bpf_missing", "nft_cgroup_missing"}}
	onlyCgroup := transport.SandboxCapsResponse{Level: "reduced", Gaps: []string{"cgroup_v2_missing"}}
	full := transport.SandboxCapsResponse{Level: "full", Gaps: []string{}, EgressFile: transport.SiteFileManagedUnchanged}
	reduced := transport.SandboxCapsResponse{Level: "reduced", Gaps: []string{"bpf_missing"}, EgressFile: transport.SiteFileAbsent}
	withFile := func(state string) transport.SandboxCapsResponse {
		return transport.SandboxCapsResponse{Level: "full", Gaps: []string{}, EgressFile: state}
	}
	for _, c := range []struct {
		name     string
		recorded string
		caps     transport.SandboxCapsResponse
		known    bool
		want     string
	}{
		{"no block on this host: nothing of the ports", transport.MailSubmissionOwner, noBlock, true, ""},
		{"no block, ours recorded earlier", transport.MailSubmissionOurs, noBlock, true, ""},
		{"no block, absent recorded", transport.MailSubmissionAbsent, noBlock, true, ""},
		{"no cgroup v2", transport.MailSubmissionOurs, noCgroup, true, ""},
		{"no cgroup v2 named alone", transport.MailSubmissionOwner, onlyCgroup, true, ""},
		{"block in force: the record", transport.MailSubmissionOurs, full, true, transport.MailSubmissionOurs},
		{"another gap: the record", transport.MailSubmissionOwner, reduced, true, transport.MailSubmissionOwner},
		{"the host level not read: the record", transport.MailSubmissionOwner, transport.SandboxCapsResponse{}, false, transport.MailSubmissionOwner},
		{"no record: nothing", "", full, true, ""},
		// The block's file is the owner's: that file decides, whatever the
		// Agent last recorded. An unreadable file (a link, not a regular
		// file, too large) stops the Agent before it records anything, so
		// its record may be an earlier file's ("ours" here would claim this
		// server's 465 and 587 for sites).
		{"unreadable file, ours recorded earlier", transport.MailSubmissionOurs, withFile(transport.SiteFileUnreadable), true, transport.MailSubmissionOwnerFile},
		{"unreadable file, owner recorded earlier", transport.MailSubmissionOwner, withFile(transport.SiteFileUnreadable), true, transport.MailSubmissionOwnerFile},
		{"owner-edited file", transport.MailSubmissionOwnerFile, withFile(transport.SiteFileOwnerEdited), true, transport.MailSubmissionOwnerFile},
		{"foreign file, ours recorded earlier", transport.MailSubmissionOurs, withFile(transport.SiteFileForeign), true, transport.MailSubmissionOwnerFile},
		{"file of unknown origin", transport.MailSubmissionAbsent, withFile(transport.SiteFileUnknownOrigin), true, transport.MailSubmissionOwnerFile},
		{"no block wins over a kept file", transport.MailSubmissionOurs, transport.SandboxCapsResponse{Gaps: []string{"nft_cgroup_missing"}, EgressFile: transport.SiteFileOwnerEdited}, true, ""},
		{"CelikPanel's file absent yet: the record", transport.MailSubmissionOwner, withFile(transport.SiteFileAbsent), true, transport.MailSubmissionOwner},
	} {
		if got := mailSubmissionForHost(c.recorded, c.caps, c.known); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}
